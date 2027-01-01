package deparse

import (
	"slices"
	"strings"

	metadatapb "github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/spanner/parser"
)

func sequenceStatement(schema string, sequence *metadatapb.SequenceMetadata) string {
	return strings.Join(append([]string{"CREATE SEQUENCE " + Path(schema, sequence.GetName())}, sequence.GetClauses()...), " ")
}

func tableStatement(schema string, table *metadatapb.TableMetadata) string {
	var b strings.Builder
	b.WriteString("CREATE TABLE " + Path(schema, table.GetName()) + " (\n")
	for _, column := range table.GetColumns() {
		b.WriteString("  " + columnDefinition(column) + ",\n")
	}
	for _, check := range table.GetCheckConstraints() {
		b.WriteString("  CONSTRAINT " + QuoteIdentifier(check.GetName()) + " CHECK (" + check.GetExpression() + "),\n")
	}
	b.WriteString(") PRIMARY KEY (")
	for _, index := range table.GetIndexes() {
		if index.GetPrimary() {
			b.WriteString(keyList(index))
		}
	}
	b.WriteString(")")
	for _, clause := range table.GetClauses() {
		b.WriteString(",\n  " + clause)
	}
	return b.String()
}

func columnDefinition(column *metadatapb.ColumnMetadata) string {
	var b strings.Builder
	b.WriteString(QuoteIdentifier(column.GetName()) + " " + column.GetType())
	if !column.GetNullable() {
		b.WriteString(" NOT NULL")
	}
	if generation := column.GetGeneration(); generation != nil {
		b.WriteString(" AS (" + generation.GetExpression() + ")")
		if generation.GetType() == metadatapb.GenerationMetadata_TYPE_STORED {
			b.WriteString(" STORED")
		}
	}
	if column.GetDefault() != "" {
		b.WriteString(" DEFAULT (" + column.GetDefault() + ")")
	}
	if column.GetOnUpdate() != "" {
		b.WriteString(" ON UPDATE (" + column.GetOnUpdate() + ")")
	}
	if column.GetIsIdentity() {
		b.WriteString(" GENERATED ")
		if column.GetIdentityGeneration() == metadatapb.ColumnMetadata_ALWAYS {
			b.WriteString("ALWAYS")
		} else {
			b.WriteString("BY DEFAULT")
		}
		b.WriteString(" AS IDENTITY")
		if len(column.GetClauses()) > 0 {
			b.WriteString(" (" + strings.Join(column.GetClauses(), " ") + ")")
		}
	}
	if column.GetIsInvisible() {
		b.WriteString(" HIDDEN")
	}
	b.WriteString(optionList(column.GetOptions()))
	return b.String()
}

func foreignKey(key *metadatapb.ForeignKeyMetadata) string {
	s := "CONSTRAINT " + QuoteIdentifier(key.GetName()) + " FOREIGN KEY (" + NameList(key.GetColumns()) + ") REFERENCES " +
		Path(key.GetReferencedSchema(), key.GetReferencedTable()) + " (" + NameList(key.GetReferencedColumns()) + ")"
	if action := key.GetOnDelete(); action != "" && action != "NO ACTION" {
		s += " ON DELETE " + action
	}
	if key.GetNotEnforced() {
		s += " NOT ENFORCED"
	}
	return s
}

func indexStatement(schema, table string, index *metadatapb.IndexMetadata) string {
	var b strings.Builder
	b.WriteString("CREATE ")
	// The server states a search index as unique, which its DDL cannot say.
	if index.GetUnique() && index.GetType() != SearchIndex {
		b.WriteString("UNIQUE ")
	}
	if slices.Contains(index.GetClauses(), NullFiltered) {
		b.WriteString(NullFiltered + " ")
	}
	if kind := index.GetType(); kind == SearchIndex || kind == VectorIndex {
		b.WriteString(kind + " ")
	}
	b.WriteString("INDEX " + Path(schema, index.GetName()) + " ON " + Path(schema, table) + " (" + keyList(index) + ")")
	if columns := index.GetStoringColumns(); len(columns) > 0 {
		b.WriteString(" STORING (" + NameList(columns) + ")")
	}
	var interleave string
	for _, clause := range index.GetClauses() {
		switch {
		case clause == NullFiltered:
		case strings.HasPrefix(clause, interleaveIn):
			interleave = ", " + clause
		default:
			b.WriteString(" " + clause)
		}
	}
	if index.GetPredicate() != "" {
		b.WriteString(" WHERE " + index.GetPredicate())
	}
	b.WriteString(interleave)
	b.WriteString(optionList(index.GetOptions()))
	return b.String()
}

func viewStatement(schema string, view *metadatapb.ViewMetadata) string {
	security := view.GetSqlSecurity()
	if security == "" {
		// The emulator states none. It has no other.
		security = "INVOKER"
	}
	return "CREATE VIEW " + Path(schema, view.GetName()) + " SQL SECURITY " + security + " AS " + view.GetDefinition()
}

// objectStatements renders an object that has no message of its own.
func objectStatements(schema string, object *metadatapb.ObjectMetadata) []string {
	on := object.GetType() + " " + Path(schema, object.GetName())
	var statements []string
	if object.GetType() != LocalityGroup || object.GetName() != DefaultLocalityGroup {
		separator := " "
		if object.GetType() == PropertyGraph {
			separator = "\n  "
		}
		statements = append(statements, strings.Join(append([]string{"CREATE " + on}, object.GetClauses()...), separator))
	}
	for _, alter := range object.GetAlters() {
		statements = append(statements, "ALTER "+on+" "+alter)
	}
	return statements
}

// Function is a function as INFORMATION_SCHEMA states it.
type Function struct {
	Schema, Name string
	Parameters   []Parameter
	ReturnType   string
	// Body is the expression of a SQL function, and empty for a remote one.
	Body string
	// Options are a remote function's, each "name=value".
	Options []string
}

// Parameter is a parameter of a Function.
type Parameter struct {
	Name, Type, Default string
}

// Statement renders the statement that creates the function, which is what
// FunctionMetadata.definition holds.
func (function Function) Statement() string {
	s := "CREATE FUNCTION " + Path(function.Schema, function.Name) + "(" + join(function.Parameters, func(parameter Parameter) string {
		p := QuoteIdentifier(parameter.Name) + " " + parameter.Type
		if parameter.Default != "" {
			p += " DEFAULT " + parameter.Default
		}
		return p
	}) + ")"
	if function.ReturnType != "" {
		s += " RETURNS " + function.ReturnType
	}
	if function.Body == "" {
		return s + " NOT DETERMINISTIC LANGUAGE REMOTE" + optionList(function.Options)
	}
	// A body that reads a table must state it, and it is the only one there is.
	return s + " SQL SECURITY INVOKER AS (" + function.Body + ")"
}

// Options renders an OPTIONS clause, or nothing for no options.
func Options(options []string) string {
	if len(options) == 0 {
		return ""
	}
	return "OPTIONS (" + strings.Join(options, ", ") + ")"
}

func optionList(options []string) string {
	if len(options) == 0 {
		return ""
	}
	return " " + Options(options)
}

func keyList(index *metadatapb.IndexMetadata) string {
	columns := make([]string, 0, len(index.GetExpressions()))
	for i, name := range index.GetExpressions() {
		column := QuoteIdentifier(name)
		if i < len(index.GetDescending()) && index.GetDescending()[i] {
			column += " DESC"
		}
		columns = append(columns, column)
	}
	return strings.Join(columns, ", ")
}

// NameList renders the names of columns.
func NameList(names []string) string { return join(names, QuoteIdentifier) }

func join[T any](items []T, text func(T) string) string {
	texts := make([]string, 0, len(items))
	for _, item := range items {
		texts = append(texts, text(item))
	}
	return strings.Join(texts, ", ")
}

// Path renders the name of an object in a schema.
func Path(schema, name string) string {
	if schema == "" {
		return QuoteIdentifier(name)
	}
	return QuoteIdentifier(schema) + "." + QuoteIdentifier(name)
}

// ddlReserved are the words Spanner's DDL reserves that GoogleSQL's grammar does
// not have as keywords.
// https://github.com/GoogleCloudPlatform/cloud-spanner-emulator/blob/v1.5.54/backend/schema/parser/ddl_reserved_words.cc
var ddlReserved = []string{"AT", "CONTAINS", "ESCAPE", "FETCH", "GROUPS", "LATERAL", "TREAT", "WITHIN"}

// QuoteIdentifier returns a name as DDL takes it, in backquotes when it is a
// keyword or holds a character a bare name cannot.
func QuoteIdentifier(name string) string {
	bare := name != ""
	for i, c := range name {
		if c != '_' && (c < 'a' || c > 'z') && (c < 'A' || c > 'Z') && (i == 0 || c < '0' || c > '9') {
			bare = false
		}
	}
	if _, keyword := parser.KeywordToken(name); bare && !keyword && !slices.Contains(ddlReserved, strings.ToUpper(name)) {
		return name
	}
	return "`" + strings.NewReplacer(`\`, `\\`, "`", "\\`").Replace(name) + "`"
}
