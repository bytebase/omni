// Package deparse renders Snowflake database metadata back into Snowflake DDL.
//
// A schema, a table of any kind, a view, a sequence, a stream and most other
// objects are written from their parts. A routine, a task, and the few kinds whose parts
// Snowflake's catalog does not state are written as the statement GET_DDL states.
// Either way the database's name is taken off, and the statements are ordered so
// that they restore.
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

var (
	errNoStatement = errors.New("its statement is not in the metadata")
	errNotSynced   = errors.New("the metadata does not say what kind it is: sync the database again")
	errWhole       = errors.New("the metadata holds its whole statement, as an earlier omni synced it: sync the database again")
	errNotRead     = errors.New("the sync could not read its statement")
)

// object is one object a definition writes.
type object struct {
	kind, schema, name string
	stmt               string
	reads              []reference
	// parameters are those of a routine, or nil where they are not known.
	parameters []parameter
}

// definition is a database being rendered.
type definition struct {
	database *metadatapb.DatabaseSchemaMetadata
	schemas  strings.Builder
	objects  []*object
	// keys are the statements that add a primary or unique key, which a foreign
	// key in last can reference.
	keys []string
	// last are the statements that follow every object: a foreign key, a tag or
	// a policy can name an object the one it is set on comes before.
	last []string
	// sequences are the database's sequences as a default names them, once one
	// does.
	sequences map[string]string
	err       error
}

// DatabaseDefinition renders a synced database as the statements that create
// its objects in an empty database of any name: the schemas, then every object
// after the ones its statement reads, then what is set on them. The database
// itself is the caller's to create.
func DatabaseDefinition(metadata *metadatapb.DatabaseSchemaMetadata) (string, error) {
	d := &definition{database: metadata}
	for _, schema := range metadata.GetSchemas() {
		if !schema.GetSkipDump() {
			d.addSchema(schema)
		}
	}
	for _, set := range metadata.GetSnowflake().GetAttachments() {
		d.last = append(d.last, currentDatabase(unqualify(metadata.GetName(), "alter database X "+set, false).text))
	}
	if d.err != nil {
		return "", d.err
	}
	var b strings.Builder
	b.WriteString(d.schemas.String())
	for _, o := range order(d.objects) {
		write(&b, o.stmt)
	}
	for _, stmt := range slices.Concat(d.keys, d.last) {
		write(&b, stmt)
	}
	return b.String(), nil
}

// addSchema adds a schema and its objects.
func (d *definition) addSchema(schema *metadatapb.SchemaMetadata) {
	name := schema.GetName()
	options := schema.GetSnowflake().GetClauses()
	managed := slices.Contains(options, "WITH MANAGED ACCESS")
	switch {
	case name != publicSchema:
		stmt := "create " + kindOf(schema.GetSnowflake(), "schema ") + QuoteIdentifier(name)
		if managed {
			stmt += " with managed access"
		}
		write(&d.schemas, stmt)
	case managed:
		write(&d.schemas, "alter schema PUBLIC enable managed access")
	}
	// The parameters are set last: DEFAULT_DDL_COLLATION applies to the tables
	// created after it.
	set := slices.DeleteFunc(slices.Clone(options), func(option string) bool { return option == "WITH MANAGED ACCESS" })
	if schema.GetComment() != "" {
		set = append(set, "COMMENT="+quoteLiteral(schema.GetComment()))
	}
	if len(set) > 0 {
		d.last = append(d.last, "alter schema "+QuoteIdentifier(name)+" set "+strings.Join(set, " "))
	}
	d.attach("schema", QuoteIdentifier(name), schema.GetSnowflake().GetAttachments())

	for _, o := range schema.GetTables() {
		if !o.GetSkipDump() {
			d.addTable(name, o)
		}
	}
	for _, o := range schema.GetExternalTables() {
		if !o.GetSkipDump() {
			d.addTable(name, externalTable{o})
		}
	}
	for _, o := range schema.GetViews() {
		if !o.GetSkipDump() {
			d.addView("VIEW", name, o)
		}
	}
	for _, o := range schema.GetMaterializedViews() {
		if !o.GetSkipDump() {
			d.addView("MATERIALIZED VIEW", name, o)
		}
	}
	for _, o := range schema.GetSequences() {
		if !o.GetSkipDump() {
			d.add("SEQUENCE", name, o.GetName(), sequence(name, o))
		}
	}
	for _, o := range schema.GetFunctions() {
		if !o.GetSkipDump() {
			d.add("FUNCTION", name, o.GetName(), o.GetDefinition())
			d.attach("function", qualified(name, o.GetName())+strings.TrimPrefix(o.GetSignature(), o.GetName()), o.GetSnowflake().GetAttachments())
		}
	}
	for _, o := range schema.GetProcedures() {
		if !o.GetSkipDump() {
			d.add("PROCEDURE", name, o.GetName(), o.GetDefinition())
			d.attach("procedure", qualified(name, o.GetName())+strings.TrimPrefix(o.GetSignature(), o.GetName()), o.GetSnowflake().GetAttachments())
		}
	}
	for _, o := range schema.GetStreams() {
		d.addStream(name, o)
	}
	for _, o := range schema.GetTasks() {
		d.add("TASK", name, o.GetName(), task(name, o))
	}
	for _, o := range schema.GetOtherObjects() {
		if o.GetSkipDump() {
			continue
		}
		stmt := o.GetDefinition()
		if len(o.GetClauses()) > 0 {
			stmt = "create " + strings.ToLower(o.GetType()) + " " + qualified(name, o.GetName()) + "\n\t" + strings.Join(o.GetClauses(), "\n\t")
		} else if stmt == "" && slices.Contains(clausesOnly, o.GetType()) {
			stmt = "create " + strings.ToLower(o.GetType()) + " " + qualified(name, o.GetName())
		}
		d.add(o.GetType(), name, o.GetName(), stmt)
		d.attach(strings.ToLower(o.GetType()), qualified(name, o.GetName()), o.GetAttachments())
	}
}

// clausesOnly are the kinds whose CREATE can end at the name.
var clausesOnly = []string{"TAG", "STAGE", "CONTACT"}

// add adds the object stmt creates. An object whose statement the metadata lacks
// fails the definition, so that none is lost.
func (d *definition) add(kind, schema, name, stmt string) {
	if stmt == "" {
		d.fail(kind, schema, name, errNoStatement)
		return
	}
	o := &object{kind: kind, schema: schema, name: name}
	routine := kind == "FUNCTION" || kind == "PROCEDURE"
	stmt = unterminated(stmt)
	r := unqualify(d.database.GetName(), stmt, routine && inSQL(tokenize(stmt)))
	o.stmt = createOnly(r.text)
	o.parameters = r.parameters
	if kind != "PROCEDURE" {
		// The server looks up what a procedure reads when it is called.
		o.reads = r.reads
		// The first name is that of the object itself, which another overload of
		// a routine shares.
		if i := slices.IndexFunc(o.reads, func(r reference) bool { return slices.Equal(r.parts, []string{schema, name}) }); i >= 0 {
			o.reads = slices.Delete(o.reads, i, i+1)
		}
	}
	d.objects = append(d.objects, o)
}

func (d *definition) fail(kind, schema, name string, err error) {
	if d.err == nil {
		d.err = fmt.Errorf("%s %s: %w", strings.ToLower(kind), qualified(schema, name), err)
	}
}

// attach adds the statements that set tags and policies on an object.
func (d *definition) attach(kind, name string, attachments []string) {
	for _, set := range attachments {
		d.last = append(d.last, unqualify(d.database.GetName(), "alter "+kind+" "+name+" "+set, false).text)
	}
}

// attachToColumns is attach for the columns of a table or view.
func (d *definition) attachToColumns(kind, name string, columns []*metadatapb.ColumnMetadata) {
	for _, column := range columns {
		for _, set := range column.GetSnowflake().GetAttachments() {
			d.attach(kind, name, []string{"modify column " + QuoteIdentifier(column.GetName()) + " " + set})
		}
	}
}

// table is a table or an external table.
type table interface {
	GetName() string
	GetComment() string
	GetColumns() []*metadatapb.ColumnMetadata
	GetIndexes() []*metadatapb.IndexMetadata
	GetCheckConstraints() []*metadatapb.CheckConstraintMetadata
	GetForeignKeys() []*metadatapb.ForeignKeyMetadata
	GetCreateOptions() string
	GetSnowflake() *metadatapb.SnowflakeMetadata
}

// externalTable is an external table, whose columns are those its CREATE states.
type externalTable struct {
	*metadatapb.ExternalTableMetadata
}

// GetColumns leaves out VALUE, the row of the file, which every external table
// has and no statement creates.
//
// https://docs.snowflake.com/en/user-guide/tables-external-intro#schema-on-read
func (t externalTable) GetColumns() []*metadatapb.ColumnMetadata {
	return slices.DeleteFunc(slices.Clone(t.ExternalTableMetadata.GetColumns()), func(column *metadatapb.ColumnMetadata) bool {
		return column.GetName() == "VALUE" && column.GetGeneration().GetExpression() == ""
	})
}

// addTable adds a table and what is set on it.
func (d *definition) addTable(schema string, table table) {
	name := qualified(schema, table.GetName())
	object := "TABLE"
	external, isExternal := table.(externalTable)
	if isExternal {
		object = "EXTERNAL TABLE"
	}
	kind := table.GetSnowflake().GetKind()
	switch {
	case table.GetCreateOptions() != "":
		d.fail(object, schema, table.GetName(), errWhole)
		return
	case table.GetSnowflake() == nil:
		d.fail(object, schema, table.GetName(), errNotSynced)
		return
	case d.missing(strings.TrimSpace(kind+" "+object), schema, table.GetName(), table.GetSnowflake()):
		return
	}
	stmt := "create " + kindOf(table.GetSnowflake(), strings.ToLower(object)+" ") + name
	// ALTER TABLE does not alter an Iceberg table, unless it is a dynamic one.
	alter := "table"
	if strings.HasSuffix(kind, "ICEBERG") && !strings.Contains(kind, "DYNAMIC") {
		alter = "iceberg table"
	}
	query := table.GetSnowflake().GetQuery()
	// ALTER TABLE adds no key to these.
	inline := strings.HasSuffix(kind, "HYBRID") || strings.HasSuffix(kind, "INTERACTIVE")
	if !strings.HasSuffix(kind, "EVENT") && !table.GetSnowflake().GetColumnsOmitted() {
		var elements []string
		for _, column := range table.GetColumns() {
			if query != "" && !slices.Contains(table.GetSnowflake().GetTypedColumns(), column.GetName()) {
				elements = append(elements, named(column))
			} else {
				elements = append(elements, d.column(column))
			}
		}
		for _, index := range table.GetIndexes() {
			if query != "" {
				// A CREATE with a query states no key.
				d.keys = append(d.keys, "alter "+alter+" "+name+" add "+tableIndex(index))
			} else {
				elements = append(elements, tableIndex(index))
			}
		}
		for _, check := range table.GetCheckConstraints() {
			elements = append(elements, constraint(check.GetName())+"check ("+check.GetExpression()+")")
		}
		for _, key := range table.GetForeignKeys() {
			if inline {
				elements = append(elements, foreignKey(key))
			} else {
				d.last = append(d.last, "alter "+alter+" "+name+" add "+foreignKey(key))
			}
		}
		if len(elements) > 0 {
			stmt += " (\n\t" + strings.Join(elements, ",\n\t") + "\n)"
		}
	}
	for _, clause := range table.GetSnowflake().GetClauses() {
		stmt += "\n" + clause
	}
	if table.GetComment() != "" {
		stmt += "\nCOMMENT=" + quoteLiteral(table.GetComment())
	}
	if query != "" {
		stmt += "\nas " + query
	}
	d.add(object, schema, table.GetName(), stmt)
	d.attach(alter, name, table.GetSnowflake().GetAttachments())
	columns := table.GetColumns()
	if isExternal {
		columns = external.ExternalTableMetadata.GetColumns()
	}
	d.attachToColumns(alter, name, columns)
}

// missing reports whether the metadata does not hold the whole object. A dump
// holds a comment in place of one Snowflake does not state to the role that read
// it, and fails for one the sync did not read.
func (d *definition) missing(kind, schema, name string, snowflake *metadatapb.SnowflakeMetadata) bool {
	switch snowflake.GetMissing() {
	case metadatapb.SnowflakeMetadata_MISSING_NOT_VISIBLE:
		d.add(kind, schema, name, NotStated(kind, schema, name, ""))
	case metadatapb.SnowflakeMetadata_MISSING_NOT_READ:
		d.fail(kind, schema, name, errNotRead)
	default:
		return false
	}
	return true
}

// named writes a column whose type its table's or view's query gives.
func named(column *metadatapb.ColumnMetadata) string {
	s := QuoteIdentifier(column.GetName())
	if column.GetComment() != "" {
		s += " comment " + quoteLiteral(column.GetComment())
	}
	return s
}

// column writes a table's column.
func (d *definition) column(column *metadatapb.ColumnMetadata) string {
	s := QuoteIdentifier(column.GetName()) + " " + column.GetType()
	if column.GetGeneration().GetExpression() != "" {
		s += " as (" + column.GetGeneration().GetExpression() + ")"
	}
	if column.GetCollation() != "" {
		s += " collate " + quoteLiteral(column.GetCollation())
	}
	if !column.GetNullable() {
		s += " not null"
	}
	if column.GetIsIdentity() {
		s += fmt.Sprintf(" autoincrement start %d increment %d %s", column.GetIdentitySeed(), column.GetIdentityIncrement(), ordered(column.GetIdentityOrder()))
	} else if column.GetDefault() != "" {
		s += " default " + d.defaultOf(column.GetDefault())
	}
	if column.GetComment() != "" {
		s += " comment " + quoteLiteral(column.GetComment())
	}
	return s
}

// defaultOf writes a column's default. INFORMATION_SCHEMA states the name of a
// sequence without the quotes it needs. A default that draws from one holds
// nothing else.
//
// https://docs.snowflake.com/en/sql-reference/sql/create-table#optional-parameters
func (d *definition) defaultOf(value string) string {
	path, ok := strings.CutSuffix(value, ".NEXTVAL")
	if !ok || strings.HasPrefix(value, "'") {
		return value
	}
	if d.sequences == nil {
		d.sequences = map[string]string{}
		for _, schema := range d.database.GetSchemas() {
			for _, sequence := range schema.GetSequences() {
				d.sequences[d.database.GetName()+"."+schema.GetName()+"."+sequence.GetName()] = qualified(schema.GetName(), sequence.GetName())
			}
		}
	}
	if sequence, ok := d.sequences[path]; ok {
		return sequence + ".NEXTVAL"
	}
	// The sequence of another database, or one the metadata was narrowed of.
	parts := strings.Split(path, ".")
	for i, part := range parts {
		parts[i] = QuoteIdentifier(part)
	}
	return strings.Join(parts, ".") + ".NEXTVAL"
}

func ordered(order bool) string {
	if order {
		return "order"
	}
	return "noorder"
}

// tableIndex writes a table's primary or unique key, or an index of a hybrid
// table.
func tableIndex(index *metadatapb.IndexMetadata) string {
	switch {
	case index.GetPrimary():
		return constraint(index.GetName()) + "primary key " + columnList(index.GetExpressions()) + keyOptions(index.GetRely(), index.GetComment())
	case index.GetUnique():
		return constraint(index.GetName()) + "unique " + columnList(index.GetExpressions()) + keyOptions(index.GetRely(), index.GetComment())
	}
	s := "index " + QuoteIdentifier(index.GetName()) + " " + columnList(index.GetExpressions())
	if len(index.GetStoringColumns()) > 0 {
		s += " include " + columnList(index.GetStoringColumns())
	}
	return s
}

func foreignKey(key *metadatapb.ForeignKeyMetadata) string {
	table := qualified(key.GetReferencedSchema(), key.GetReferencedTable())
	if key.GetReferencedDatabase() != "" {
		table = QuoteIdentifier(key.GetReferencedDatabase()) + "." + table
	}
	return constraint(key.GetName()) + "foreign key " + columnList(key.GetColumns()) + " references " + table + " " +
		columnList(key.GetReferencedColumns()) + keyOptions(key.GetRely(), key.GetComment())
}

// constraint writes the name of a constraint, unless Snowflake made it up.
func constraint(name string) string {
	if name == "" || strings.HasPrefix(name, "SYS_CONSTRAINT_") {
		return ""
	}
	return "constraint " + QuoteIdentifier(name) + " "
}

func keyOptions(rely bool, comment string) string {
	var s string
	if rely {
		s = " rely"
	}
	if comment != "" {
		s += " comment " + quoteLiteral(comment)
	}
	return s
}

func columnList(names []string) string {
	quoted := make([]string, 0, len(names))
	for _, name := range names {
		quoted = append(quoted, QuoteIdentifier(name))
	}
	return "(" + strings.Join(quoted, ", ") + ")"
}

// view is a view or a materialized view.
type view interface {
	GetName() string
	GetDefinition() string
	GetComment() string
	GetColumns() []*metadatapb.ColumnMetadata
	GetSnowflake() *metadatapb.SnowflakeMetadata
}

// addView adds a view and what is set on it.
func (d *definition) addView(kind, schema string, v view) {
	name := qualified(schema, v.GetName())
	if d.missing(kind, schema, v.GetName(), v.GetSnowflake()) {
		return
	}
	query := v.GetDefinition()
	switch {
	case query == "":
		d.fail(kind, schema, v.GetName(), errNoStatement)
		return
	case word(tokenize(query), 0, "CREATE"):
		d.fail(kind, schema, v.GetName(), errWhole)
		return
	}
	stmt := "create " + kindOf(v.GetSnowflake(), strings.ToLower(kind)+" ") + name
	columns := make([]string, 0, len(v.GetColumns()))
	for _, column := range v.GetColumns() {
		columns = append(columns, named(column))
	}
	if len(columns) > 0 {
		stmt += " (\n\t" + strings.Join(columns, ",\n\t") + "\n)"
	}
	for _, clause := range v.GetSnowflake().GetClauses() {
		stmt += "\n" + clause
	}
	if v.GetComment() != "" {
		stmt += "\nCOMMENT=" + quoteLiteral(v.GetComment())
	}
	d.add(kind, schema, v.GetName(), stmt+"\nas "+query)
	d.attach("view", name, v.GetSnowflake().GetAttachments())
	d.attachToColumns("view", name, v.GetColumns())
}

// NotStated is the comment a dump holds in place of an object whose definition
// Snowflake does not state to the role that read it. arguments are the types of
// a routine's, in parentheses.
func NotStated(kind, schema, name, arguments string) string {
	return oneLine(comment("Snowflake does not state the definition of this object to the role that read it", kind, schema, name) + arguments)
}

// comment writes why an object is not in a dump, on one line whatever its name
// holds.
func comment(reason, kind, schema, name string) string {
	return oneLine("-- " + reason + ": " + strings.ToLower(kind) + " " + qualified(schema, name))
}

func oneLine(text string) string { return strings.NewReplacer("\n", " ", "\r", " ").Replace(text) }

// ViewQuery returns the query a CREATE VIEW states, and whether it states that
// the view is recursive. The query is empty for another statement.
func ViewQuery(stmt string) (query string, recursive bool) {
	tokens := tokenize(stmt)
	object := slices.IndexFunc(tokens, func(t token) bool { return t.is("VIEW") })
	if object < 0 || !word(tokens, 0, "CREATE") {
		return "", false
	}
	recursive = slices.ContainsFunc(tokens[:object], func(t token) bool { return t.is("RECURSIVE") })
	for _, i := range outerAs(tokens) {
		if i > object+1 {
			return queryAfter(stmt, tokens[i]), recursive
		}
	}
	return "", recursive
}

// QueryAt returns the query of a CREATE that holds the byte at, with the
// parentheses and the comments its author wrote around it.
func QueryAt(stmt string, at int) string {
	tokens := tokenize(stmt)
	for _, i := range slices.Backward(outerAs(tokens)) {
		if tokens[i].end <= at {
			return queryAfter(stmt, tokens[i])
		}
	}
	return ""
}

// outerAs returns the tokens that are an AS outside of parentheses.
func outerAs(tokens []token) []int {
	var found []int
	depth := 0
	for i, t := range tokens {
		switch {
		case t.text == "(":
			depth++
		case t.text == ")":
			depth--
		case depth == 0 && t.is("AS"):
			found = append(found, i)
		}
	}
	return found
}

func queryAfter(stmt string, as token) string {
	return strings.TrimSpace(unterminated(stmt[as.end:]))
}

func sequence(schema string, s *metadatapb.SequenceMetadata) string {
	stmt := fmt.Sprintf("create sequence %s start with %s increment by %s %s", qualified(schema, s.GetName()), cmp.Or(s.GetStart(), "1"), cmp.Or(s.GetIncrement(), "1"), ordered(s.GetOrder()))
	if s.GetComment() != "" {
		stmt += " COMMENT=" + quoteLiteral(s.GetComment())
	}
	return stmt
}

// addStream adds a stream and what is set on it.
func (d *definition) addStream(schema string, stream *metadatapb.StreamMetadata) {
	if stream.GetSourceType() == "" {
		d.fail("STREAM", schema, stream.GetName(), errNotSynced)
		return
	}
	name := qualified(schema, stream.GetName())
	source := tokenize(stream.GetTableName())
	if parts, end := readName(source, 0); len(parts) != 3 || end != len(source) {
		// SHOW STREAMS states a sentence in place of the name.
		d.add("STREAM", schema, stream.GetName(), comment("What this object reads is dropped, or not visible to the role that read it", "STREAM", schema, stream.GetName()))
		return
	}
	stmt := "create stream " + name + " on " + strings.ToLower(stream.GetSourceType()) + " " + stream.GetTableName()
	switch stream.GetMode() {
	case metadatapb.StreamMetadata_MODE_APPEND_ONLY:
		stmt += " append_only = true"
	case metadatapb.StreamMetadata_MODE_INSERT_ONLY:
		stmt += " insert_only = true"
	default:
	}
	if stream.GetComment() != "" {
		stmt += " COMMENT=" + quoteLiteral(stream.GetComment())
	}
	d.add("STREAM", schema, stream.GetName(), stmt)
	d.attach("stream", name, stream.GetSnowflake().GetAttachments())
}

// task writes a task's CREATE as GET_DDL does. The definition is the statement an
// older sync stored. A task with neither it nor a body is one the sync could not
// read, which a dump holds a comment in place of.
func task(schema string, task *metadatapb.TaskMetadata) string {
	if task.GetBody() == "" {
		if task.GetDefinition() != "" {
			return task.GetDefinition()
		}
		return comment("The metadata does not hold the SQL this object runs", "TASK", schema, task.GetName())
	}
	var attached, options, runAs string
	for _, option := range task.GetClauses() {
		switch upper := strings.ToUpper(option); {
		case strings.HasPrefix(upper, "WITH "):
			attached = "\n " + option
		case strings.HasPrefix(upper, "EXECUTE AS "):
			runAs = "\n\t" + option
		default:
			options += "\n\t" + option
		}
	}
	stmt := "create task " + qualified(schema, task.GetName()) + attached
	if task.GetWarehouse() != "" {
		stmt += "\n\twarehouse=" + QuoteIdentifier(task.GetWarehouse())
	}
	if task.GetSchedule() != "" {
		stmt += "\n\tschedule=" + quoteLiteral(task.GetSchedule())
	}
	stmt += options
	if task.GetComment() != "" {
		stmt += "\n\tCOMMENT=" + quoteLiteral(task.GetComment())
	}
	if len(task.GetPredecessors()) > 0 {
		stmt += "\n\tafter " + strings.Join(task.GetPredecessors(), ", ")
	}
	stmt += runAs // The server reads it only after AFTER.
	if task.GetCondition() != "" {
		stmt += "\n\twhen " + task.GetCondition()
	}
	return stmt + "\n\tas " + task.GetBody()
}

// kindOf writes the words a CREATE states before noun.
func kindOf(snowflake *metadatapb.SnowflakeMetadata, noun string) string {
	if snowflake.GetKind() == "" {
		return noun
	}
	return strings.ToLower(snowflake.GetKind()) + " " + noun
}

func qualified(schema, name string) string {
	return QuoteIdentifier(schema) + "." + QuoteIdentifier(name)
}

// inSQL reports whether a routine is written in SQL, the default language. Its
// LANGUAGE clause follows the list of its arguments; the names before and in the
// list can be that word too.
func inSQL(tokens []token) bool {
	depth, listed := 0, false
	for i, t := range tokens {
		switch {
		case t.text == "(":
			depth++
		case t.text == ")":
			depth--
			listed = true
		case listed && depth == 0 && t.is("LANGUAGE") && !word(tokens, i-1, "."):
			return word(tokens, i+1, "SQL")
		}
	}
	return true
}

// unterminated cuts the semicolon that ends a statement.
func unterminated(stmt string) string {
	if strings.Contains(stmt, ";") {
		tokens := tokenize(stmt)
		for i := len(tokens) - 1; i >= 0 && tokens[i].text == ";"; i-- {
			stmt = stmt[:tokens[i].start]
		}
	}
	return strings.TrimRight(stmt, " \t\r\n")
}

// createOnly turns a CREATE OR REPLACE into a CREATE: a dump restores into a
// database that may hold the object, and replacing it would drop what it holds.
func createOnly(stmt string) string {
	lexer := parser.NewLexer(stmt)
	var starts [4]int
	for i := range starts {
		loc := lexer.NextToken().Loc
		if i < 3 && !strings.EqualFold(stmt[loc.Start:loc.End], []string{"CREATE", "OR", "REPLACE"}[i]) || loc.Start == loc.End {
			return stmt
		}
		starts[i] = loc.Start
	}
	return stmt[:starts[1]] + stmt[starts[3]:]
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
		for _, name := range o.reads {
			for _, read := range resolve(named, o.schema, name) {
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

// resolve returns the objects a statement of schema can name by read. A name
// alone is in the statement's schema, or else in PUBLIC.
//
// https://docs.snowflake.com/en/sql-reference/name-resolution
func resolve(named map[[2]string][]*object, schema string, read reference) []*object {
	in := func(schema, name string) []*object {
		var objects []*object
		for _, o := range named[[2]string{schema, name}] {
			if read.canBe(o) {
				objects = append(objects, o)
			}
		}
		return called(objects, read.call)
	}
	switch parts := read.parts; len(parts) {
	case 1:
		if objects := in(schema, parts[0]); len(objects) > 0 {
			return objects
		}
		return in(publicSchema, parts[0])
	case 2:
		return in(parts[0], parts[1])
	}
	return nil
}

// write writes a statement and its terminator, on a line of its own after a
// statement that ends in a comment.
func write(b *strings.Builder, stmt string) {
	b.WriteString(stmt)
	if strings.Contains(stmt, "--") || strings.Contains(stmt, "//") || strings.Contains(stmt, "/*") {
		tokens := tokenize(stmt)
		if len(tokens) == 0 {
			// A comment, which a sync stores where the server states no statement.
			b.WriteString("\n")
			return
		}
		if strings.TrimSpace(stmt[tokens[len(tokens)-1].end:]) != "" {
			b.WriteString("\n")
		}
	}
	b.WriteString(";\n")
}

// QuoteIdentifier quotes a name unless it reads as itself without quotes.
func QuoteIdentifier(name string) string {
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
