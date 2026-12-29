// Package deparse renders Databricks catalog metadata back into Databricks SQL
// DDL.
package deparse

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/bytebase/omni/databricks/parser"
	metadatapb "github.com/bytebase/omni/metadata"
)

const (
	// systemCatalog is the catalog Databricks owns, which nobody creates.
	systemCatalog = "system"
	// informationSchema is the schema Databricks keeps in every catalog.
	informationSchema = "information_schema"
	// defaultSchema is the schema a new catalog already has.
	defaultSchema = "default"
)

// object is one table or view a definition writes.
type object struct {
	kind, schema, name string
	stmt               string
	reads              []*metadatapb.DependencyColumn
}

// key identifies an object among a catalog's: Databricks ignores the case of a
// name.
func key(schema, name string) string { return strings.ToLower(schema + "." + name) }

// HasStatements reports whether a definition writes the objects of a schema, so
// a sync stores the statements that create them.
func HasStatements(catalog, schema string) bool {
	return !strings.EqualFold(catalog, systemCatalog) && !strings.EqualFold(schema, informationSchema)
}

// DatabaseDefinition renders a synced catalog as the statements that create it:
// the catalog, its schemas, their tables, the tables' foreign keys, and then the
// views and materialized views, each after the ones it reads. The statement of a
// table or view is the one the server states, which a sync stores because the
// metadata has no field for a table's format, clustering or properties.
func DatabaseDefinition(metadata *metadatapb.DatabaseSchemaMetadata) (string, error) {
	catalog := metadata.GetName()
	var tables, views []*object
	var b strings.Builder
	if !strings.EqualFold(catalog, systemCatalog) {
		fmt.Fprintf(&b, "CREATE CATALOG %s;\n", QuoteIdentifier(catalog))
	}
	schemas := slices.SortedStableFunc(slices.Values(metadata.GetSchemas()), func(a, b *metadatapb.SchemaMetadata) int {
		return cmp.Compare(a.GetName(), b.GetName())
	})
	for _, schema := range schemas {
		name := schema.GetName()
		if schema.GetSkipDump() || !HasStatements(catalog, name) {
			continue
		}
		if !strings.EqualFold(name, defaultSchema) {
			fmt.Fprintf(&b, "CREATE SCHEMA %s;\n", QualifiedName(catalog, name))
		}
		for _, table := range schema.GetTables() {
			if !table.GetSkipDump() {
				tables = append(tables, &object{kind: "MANAGED TABLE", schema: name, name: table.GetName(), stmt: table.GetCreateOptions()})
			}
		}
		for _, table := range schema.GetExternalTables() {
			if !table.GetSkipDump() {
				tables = append(tables, &object{kind: "EXTERNAL TABLE", schema: name, name: table.GetName(), stmt: table.GetCreateOptions()})
			}
		}
		for _, view := range schema.GetViews() {
			if !view.GetSkipDump() {
				views = append(views, &object{kind: "VIEW", schema: name, name: view.GetName(), stmt: view.GetDefinition(), reads: view.GetDependencyColumns()})
			}
		}
		for _, view := range schema.GetMaterializedViews() {
			if !view.GetSkipDump() {
				views = append(views, &object{kind: "MATERIALIZED VIEW", schema: name, name: view.GetName(), stmt: view.GetDefinition(), reads: view.GetDependencyColumns()})
			}
		}
	}

	var foreignKeys strings.Builder
	for _, o := range slices.Concat(sortObjects(tables), orderViews(views)) {
		name := QualifiedName(catalog, o.schema, o.name)
		if o.stmt == "" {
			return "", fmt.Errorf("%s %s: %w", strings.ToLower(o.kind), name, errNoStatement)
		}
		if strings.HasSuffix(o.kind, "VIEW") {
			// Every table is written: the foreign keys go before the views.
			b.WriteString(foreignKeys.String())
			foreignKeys.Reset()
		}
		stmt, keys := splitForeignKeys(o.stmt)
		if len(keys) > 0 {
			fmt.Fprintf(&foreignKeys, "--\n-- FOREIGN KEYS of %s\n--\n", name)
			for _, foreignKey := range keys {
				fmt.Fprintf(&foreignKeys, "ALTER TABLE %s ADD %s;\n", name, foreignKey)
			}
		}
		fmt.Fprintf(&b, "--\n-- %s structure for %s\n--\n%s;\n", o.kind, name, stmt)
	}
	b.WriteString(foreignKeys.String())
	return b.String(), nil
}

var errNoStatement = errors.New("its statement is not in the metadata")

// splitForeignKeys cuts the foreign keys out of a CREATE TABLE, which can name a
// table the script has not created yet. Any other statement is returned whole.
func splitForeignKeys(stmt string) (create string, foreignKeys []string) {
	tokens, err := parser.Tokenize(stmt)
	if err != nil {
		return stmt, nil
	}
	word := func(i int, want string) bool {
		return i < len(tokens) && strings.EqualFold(stmt[tokens[i].Start:tokens[i].End], want)
	}
	if !word(0, "CREATE") || word(1, "VIEW") || word(1, "MATERIALIZED") {
		return stmt, nil
	}
	var b strings.Builder
	// first is the first token of the element of the table's list being read,
	// and kept is the end of the text already cut or written.
	depth, first, kept := 0, 0, 0
	for i, token := range tokens {
		switch token.Kind {
		case parser.TokLParen:
			if depth++; depth == 1 {
				first = i + 1
			}
			continue
		case parser.TokRParen:
			if depth--; depth > 0 {
				continue
			}
		case parser.TokComma:
			if depth != 1 {
				continue
			}
		default:
			continue
		}
		clause := first
		if word(clause, "CONSTRAINT") {
			clause += 2
		}
		if word(clause, "FOREIGN") && word(clause+1, "KEY") {
			end := tokens[i-1].End
			foreignKeys = append(foreignKeys, stmt[tokens[first].Start:end])
			// It goes with the comma before it: a table states a column before
			// its first constraint.
			b.WriteString(stmt[kept:tokens[first-1].Start])
			kept = end
		}
		if depth == 0 {
			break
		}
		first = i + 1
	}
	b.WriteString(stmt[kept:])
	return b.String(), foreignKeys
}

// orderViews orders views so that each follows the ones it reads, and otherwise
// by name. A cycle, which the server refuses to create, loses no view.
func orderViews(views []*object) []*object {
	views = sortObjects(views)
	unwritten := make(map[string]*object, len(views))
	for _, o := range views {
		unwritten[key(o.schema, o.name)] = o
	}
	ordered := make([]*object, 0, len(views))
	var write func(string)
	write = func(name string) {
		o, ok := unwritten[name]
		if !ok {
			return
		}
		delete(unwritten, name)
		for _, read := range o.reads {
			write(key(read.GetSchema(), read.GetTable()))
		}
		ordered = append(ordered, o)
	}
	for _, o := range views {
		write(key(o.schema, o.name))
	}
	return ordered
}

func sortObjects(objects []*object) []*object {
	return slices.SortedStableFunc(slices.Values(objects), func(a, b *object) int {
		return cmp.Or(cmp.Compare(a.schema, b.schema), cmp.Compare(a.name, b.name))
	})
}

// QualifiedName quotes the parts of a name and joins them with dots.
func QualifiedName(parts ...string) string {
	quoted := make([]string, len(parts))
	for i, part := range parts {
		quoted[i] = QuoteIdentifier(part)
	}
	return strings.Join(quoted, ".")
}

// QuoteIdentifier quotes one identifier. Databricks escapes a backtick inside
// one by doubling it.
func QuoteIdentifier(name string) string {
	return "`" + strings.ReplaceAll(name, "`", "``") + "`"
}
