// Package deparse renders Snowflake database metadata back into Snowflake DDL.
//
// Every statement is the one GET_DDL states, which a sync splits off the
// database's script with Split and stores as the server wrote it. Rendering
// takes the database's name off it, and orders the statements so that they
// restore.
package deparse

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"

	metadatapb "github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/snowflake/parser"
)

// publicSchema is the schema a new database already has.
const publicSchema = "PUBLIC"

var errNoStatement = errors.New("its statement is not in the metadata")

// object is one object a definition writes.
type object struct {
	kind, schema, name string
	stmt               string
	// foreignKeys are the statements that add the object's foreign keys, once
	// every table is there.
	foreignKeys []string
	reads       [][]string
}

// DatabaseDefinition renders a synced database as the statements that create
// its objects in an empty database of any name: the schemas, then every object
// after the ones its statement reads, then the tables' foreign keys. The
// database itself is the caller's to create.
func DatabaseDefinition(metadata *metadatapb.DatabaseSchemaMetadata) (string, error) {
	database := metadata.GetName()
	var b strings.Builder
	var objects []*object
	var missing error
	for _, schema := range metadata.GetSchemas() {
		if schema.GetSkipDump() {
			continue
		}
		if schema.GetDefinition() == "" {
			return "", fmt.Errorf("schema %s: %w", quoteIdentifier(schema.GetName()), errNoStatement)
		}
		add := func(kind, name, definition string, skip bool) {
			if skip {
				return
			}
			if definition == "" && missing == nil {
				missing = fmt.Errorf("%s %s.%s: %w", strings.ToLower(kind), quoteIdentifier(schema.GetName()), quoteIdentifier(name), errNoStatement)
			}
			objects = append(objects, newObject(database, kind, schema.GetName(), name, definition))
		}
		if schema.GetName() != publicSchema {
			write(&b, createOnly(unqualifySchema(database, schema.GetDefinition())))
		} else {
			alterPublic(&b, schema.GetDefinition())
		}
		for _, o := range schema.GetTables() {
			add("TABLE", o.GetName(), o.GetCreateOptions(), o.GetSkipDump())
		}
		for _, o := range schema.GetExternalTables() {
			add("EXTERNAL TABLE", o.GetName(), o.GetCreateOptions(), o.GetSkipDump())
		}
		for _, o := range schema.GetViews() {
			add("VIEW", o.GetName(), o.GetDefinition(), o.GetSkipDump())
		}
		for _, o := range schema.GetMaterializedViews() {
			add("MATERIALIZED VIEW", o.GetName(), o.GetDefinition(), o.GetSkipDump())
		}
		for _, o := range schema.GetSequences() {
			add("SEQUENCE", o.GetName(), o.GetDefinition(), o.GetSkipDump())
		}
		for _, o := range schema.GetFunctions() {
			add("FUNCTION", o.GetName(), o.GetDefinition(), o.GetSkipDump())
		}
		for _, o := range schema.GetProcedures() {
			add("PROCEDURE", o.GetName(), o.GetDefinition(), o.GetSkipDump())
		}
		for _, o := range schema.GetStreams() {
			add("STREAM", o.GetName(), completeStream(o), false)
		}
		for _, o := range schema.GetTasks() {
			add("TASK", o.GetName(), o.GetDefinition(), false)
		}
		for _, o := range schema.GetOtherObjects() {
			add(o.GetType(), o.GetName(), o.GetDefinition(), o.GetSkipDump())
		}
	}
	for _, o := range metadata.GetOtherObjects() {
		if !o.GetSkipDump() {
			objects = append(objects, newObject(database, o.GetType(), "", o.GetName(), o.GetDefinition()))
		}
	}
	if missing != nil {
		return "", missing
	}
	objects = order(objects)
	for _, o := range objects {
		write(&b, o.stmt)
	}
	for _, o := range objects {
		for _, foreignKey := range o.foreignKeys {
			write(&b, foreignKey)
		}
	}
	return b.String(), nil
}

// newObject returns the object a statement creates.
func newObject(database, kind, schema, name, definition string) *object {
	o := &object{kind: kind, schema: schema, name: name}
	tokens := tokenize(definition)
	if strings.HasSuffix(kind, "TABLE") && !slices.ContainsFunc(tokens[:min(len(tokens), 6)], func(t token) bool { return t.is("HYBRID") }) {
		var foreignKeys []string
		definition, foreignKeys = splitForeignKeys(definition)
		for _, foreignKey := range foreignKeys {
			o.foreignKeys = append(o.foreignKeys, "alter table "+quoteIdentifier(schema)+"."+quoteIdentifier(name)+" add "+unqualify(database, foreignKey, false).text)
		}
	}
	routine := strings.HasSuffix(kind, "FUNCTION") || strings.HasSuffix(kind, "PROCEDURE")
	r := unqualify(database, definition, routine && inSQL(tokens))
	o.stmt = createOnly(r.text)
	switch kind {
	case "ALTER SCHEMA":
		o.stmt = unqualifySchema(database, definition)
	case "ALTER DATABASE":
		o.stmt = currentDatabase(r.text)
	}
	if !strings.HasSuffix(kind, "PROCEDURE") {
		// The server looks up what a procedure reads when it is called.
		o.reads = r.reads
	}
	return o
}

// inSQL reports whether a routine is written in SQL, the default language.
func inSQL(tokens []token) bool {
	for i, t := range tokens {
		if t.is("LANGUAGE") {
			return word(tokens, i+1, "SQL")
		}
	}
	return true
}

// splitForeignKeys cuts the foreign keys out of a CREATE TABLE, which can name a
// table the script has not created yet. A hybrid table takes a foreign key
// nowhere else, so its statement stays whole.
//
// https://docs.snowflake.com/en/sql-reference/sql/create-hybrid-table
func splitForeignKeys(stmt string) (create string, foreignKeys []string) {
	tokens := tokenize(stmt)
	var b strings.Builder
	// first is the first token of the element being read of a list, which is the
	// table's or that of its clustering key,
	// and kept is the end of the text already cut or written.
	depth, first, kept := 0, 0, 0
	for i, t := range tokens {
		switch t.text {
		case "(":
			if depth++; depth == 1 {
				first = i + 1
			}
			continue
		case ")":
			if depth--; depth > 0 {
				continue
			}
		case ",":
			if depth != 1 {
				continue
			}
		default:
			continue
		}
		clause := first
		if word(tokens, clause, "CONSTRAINT") {
			clause += 2
		}
		if word(tokens, clause, "FOREIGN") && word(tokens, clause+1, "KEY") {
			// It goes with the comma before it: a table states a column before
			// its first constraint.
			foreignKeys = append(foreignKeys, stmt[tokens[first].start:tokens[i-1].end])
			b.WriteString(stmt[kept:tokens[first-1].start])
			kept = tokens[i-1].end
		}
		first = i + 1
	}
	b.WriteString(stmt[kept:])
	return b.String(), foreignKeys
}

// createOnly turns a CREATE OR REPLACE into a CREATE: a dump restores into a
// database that may hold the object, and replacing it would drop what it holds.
func createOnly(stmt string) string {
	tokens := tokenize(stmt)
	if !word(tokens, 0, "CREATE") || !word(tokens, 1, "OR") || !word(tokens, 2, "REPLACE") || len(tokens) < 4 {
		return stmt
	}
	return stmt[:tokens[1].start] + stmt[tokens[3].start:]
}

// unqualifySchema is unqualify for the statement of a schema, whose own name is
// the only one of two parts that the database qualifies.
func unqualifySchema(database, stmt string) string {
	stmt = unqualify(database, stmt, false).text
	tokens := tokenize(stmt)
	for i := range tokens {
		if parts, _ := readName(tokens, i); len(parts) == 2 && parts[0] == database {
			return stmt[:tokens[i].start] + stmt[tokens[i+2].start:]
		}
	}
	return stmt
}

// currentDatabase makes an ALTER DATABASE alter the database it runs in,
// whatever its name. SET TAG does not let the statement leave the name out.
func currentDatabase(stmt string) string {
	tokens := tokenize(stmt)
	if len(tokens) < 4 {
		return stmt
	}
	return "execute immediate " + quoteLiteral(`begin
	let name := '"' || replace(current_database(), '"', '""') || '"';
	alter database identifier(:name) `+stmt[tokens[3].start:]+`;
end`)
}

// alterPublic writes what the statement of the PUBLIC schema states after its
// name, for the schema a new database already has.
func alterPublic(b *strings.Builder, stmt string) {
	tokens := tokenize(stmt)
	for i := range tokens {
		parts, end := readName(tokens, i)
		if len(parts) != 2 {
			continue
		}
		if word(tokens, end, "WITH") && word(tokens, end+1, "MANAGED") && word(tokens, end+2, "ACCESS") {
			write(b, "alter schema PUBLIC enable managed access")
			end += 3
		}
		if end < len(tokens) {
			write(b, "alter schema PUBLIC set "+stmt[tokens[end].start:])
		}
		return
	}
}

// completeStream returns a stream's statement with what GET_DDL leaves out of
// it: the schema of what the stream reads, which need not be the stream's own or
// even of its database, and the stream's comment.
func completeStream(stream *metadatapb.StreamMetadata) string {
	stmt := stream.GetDefinition()
	tokens := tokenize(stmt)
	if len(tokens) == 0 {
		return stmt
	}
	if stream.GetComment() != "" && !slices.ContainsFunc(tokens, func(t token) bool { return t.is("COMMENT") }) {
		stmt += " comment = " + quoteLiteral(stream.GetComment())
	}
	// The name is not one when the stream's source is dropped or not visible.
	source := tokenize(stream.GetTableName())
	if parts, end := readName(source, 0); len(parts) != 3 || end != len(source) {
		return stmt
	}
	on := slices.IndexFunc(tokens, func(t token) bool { return t.is("ON") })
	for i := on + 1; on > 0 && i < len(tokens)-1; i++ {
		if tokens[i].is("TABLE") || tokens[i].is("VIEW") || tokens[i].is("STAGE") || tokens[i].is("@") {
			_, end := readName(tokens, i+1)
			return stmt[:tokens[i+1].start] + stream.GetTableName() + stmt[tokens[end-1].end:]
		}
	}
	return stmt
}

// ranks orders the kinds that do not read each other, by the last word of the
// kind. Any other kind is written before the tasks.
var ranks = []string{"TYPE", "TAG", "FORMAT", "STAGE", "SEQUENCE", "POLICY", "FUNCTION", "PROCEDURE", "TABLE", "VIEW", "STREAM"}

func (o *object) rank() int {
	if i := slices.IndexFunc(ranks, func(kind string) bool { return strings.HasSuffix(o.kind, kind) }); i >= 0 {
		return i
	}
	if o.kind == "TASK" {
		return len(ranks) + 1
	}
	return len(ranks)
}

// order orders objects so that each follows the ones it reads, and otherwise by
// kind and name. A cycle, which only a name that is not an object's can close,
// loses no object.
func order(objects []*object) []*object {
	objects = slices.SortedStableFunc(slices.Values(objects), func(a, b *object) int {
		return cmp.Or(cmp.Compare(a.rank(), b.rank()), cmp.Compare(a.schema, b.schema), cmp.Compare(a.name, b.name))
	})
	named := make(map[[2]string][]*object, len(objects))
	for _, o := range objects {
		named[[2]string{o.schema, o.name}] = append(named[[2]string{o.schema, o.name}], o)
	}
	ordered := make([]*object, 0, len(objects))
	seen := make(map[*object]bool, len(objects))
	var visit func(*object)
	visit = func(o *object) {
		if seen[o] {
			return
		}
		seen[o] = true
		for _, parts := range o.reads {
			for _, read := range resolve(named, o.schema, parts) {
				visit(read)
			}
		}
		ordered = append(ordered, o)
	}
	for _, o := range objects {
		visit(o)
	}
	return ordered
}

// resolve returns the objects a statement of schema can name by parts. A name
// alone is in the statement's schema, or else in PUBLIC.
//
// https://docs.snowflake.com/en/sql-reference/name-resolution
func resolve(named map[[2]string][]*object, schema string, parts []string) []*object {
	switch len(parts) {
	case 1:
		if objects := named[[2]string{schema, parts[0]}]; len(objects) > 0 {
			return objects
		}
		return named[[2]string{publicSchema, parts[0]}]
	case 2:
		return named[[2]string{parts[0], parts[1]}]
	}
	return nil
}

// write writes a statement and its terminator, on a line of its own after a
// statement that ends in a comment.
func write(b *strings.Builder, stmt string) {
	b.WriteString(stmt)
	tokens := tokenize(stmt)
	if len(tokens) == 0 {
		// A comment, which a sync stores where the server states no statement.
		b.WriteString("\n")
		return
	}
	if strings.TrimSpace(stmt[tokens[len(tokens)-1].end:]) != "" {
		b.WriteString("\n")
	}
	b.WriteString(";\n")
}

// quoteIdentifier quotes a name unless it reads as itself without quotes.
func quoteIdentifier(name string) string {
	plain := name != "" && (name[0] == '_' || name[0] >= 'A' && name[0] <= 'Z') && !parser.IsReservedKeyword(name)
	for _, c := range name {
		plain = plain && (c == '_' || c == '$' || c >= '0' && c <= '9' || c >= 'A' && c <= 'Z')
	}
	if plain {
		return name
	}
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

func quoteLiteral(text string) string {
	return "'" + strings.NewReplacer(`\`, `\\`, "'", "''").Replace(text) + "'"
}
