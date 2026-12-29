package deparse

import (
	"slices"
	"strings"

	metadatapb "github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/spanner/parser"
)

func sequenceStatement(schema string, sequence *metadatapb.SequenceMetadata) string {
	return "CREATE SEQUENCE " + path(schema, sequence.GetName()) + optionList(sequence.GetOptions())
}

func tableStatement(schema string, table *metadatapb.TableMetadata) string {
	var b strings.Builder
	b.WriteString("CREATE TABLE " + path(schema, table.GetName()) + " (\n")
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
	if interleave := table.GetInterleave(); interleave != nil {
		b.WriteString(",\n  INTERLEAVE IN ")
		if interleave.GetInParent() {
			b.WriteString("PARENT ")
		}
		b.WriteString(path(schema, interleave.GetTable()))
		if interleave.GetInParent() && interleave.GetOnDelete() != "" {
			b.WriteString(" ON DELETE " + interleave.GetOnDelete())
		}
	}
	if policy := table.GetRowDeletionPolicy(); policy != "" {
		b.WriteString(",\n  ROW DELETION POLICY (" + policy + ")")
	}
	if options := table.GetOptions(); len(options) > 0 {
		b.WriteString(",\n " + optionList(options))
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
		if sequence := column.GetIdentitySequence(); sequence != "" {
			b.WriteString(" (" + sequence + ")")
		}
	}
	if column.GetIsInvisible() {
		b.WriteString(" HIDDEN")
	}
	b.WriteString(optionList(column.GetOptions()))
	return b.String()
}

func foreignKey(key *metadatapb.ForeignKeyMetadata) string {
	s := "CONSTRAINT " + QuoteIdentifier(key.GetName()) + " FOREIGN KEY (" + nameList(key.GetColumns()) + ") REFERENCES " +
		path(key.GetReferencedSchema(), key.GetReferencedTable()) + " (" + nameList(key.GetReferencedColumns()) + ")"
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
	if index.GetNullFiltered() {
		b.WriteString("NULL_FILTERED ")
	}
	if kind := index.GetType(); kind == SearchIndex || kind == VectorIndex {
		b.WriteString(kind + " ")
	}
	b.WriteString("INDEX " + path(schema, index.GetName()) + " ON " + path(schema, table) + " (" + keyList(index) + ")")
	if columns := index.GetStoringColumns(); len(columns) > 0 {
		b.WriteString(" STORING (" + nameList(columns) + ")")
	}
	if columns := index.GetSearchPartitionBy(); len(columns) > 0 {
		b.WriteString(" PARTITION BY " + nameList(columns))
	}
	if columns := index.GetSearchOrderBy(); len(columns) > 0 {
		b.WriteString(" ORDER BY " + strings.Join(columns, ", "))
	}
	if index.GetPredicate() != "" {
		b.WriteString(" WHERE " + index.GetPredicate())
	}
	if parent := index.GetInterleaveIn(); parent != "" {
		b.WriteString(", INTERLEAVE IN " + path(schema, parent))
	}
	b.WriteString(optionList(index.GetOptions()))
	return b.String()
}

func viewStatement(schema string, view *metadatapb.ViewMetadata) string {
	security := view.GetSqlSecurity()
	if security == "" {
		// The emulator states none. It has no other.
		security = "INVOKER"
	}
	return "CREATE VIEW " + path(schema, view.GetName()) + " SQL SECURITY " + security + " AS " + view.GetDefinition()
}

func modelStatement(schema string, model *metadatapb.ModelMetadata) string {
	s := "CREATE MODEL " + path(schema, model.GetName())
	if len(model.GetInputs()) > 0 || len(model.GetOutputs()) > 0 {
		s += " INPUT (" + modelColumns(model.GetInputs()) + ") OUTPUT (" + modelColumns(model.GetOutputs()) + ")"
	}
	return s + " REMOTE" + optionList(model.GetOptions())
}

func modelColumns(columns []*metadatapb.ColumnMetadata) string {
	return join(columns, func(column *metadatapb.ColumnMetadata) string {
		return QuoteIdentifier(column.GetName()) + " " + column.GetType() + optionList(column.GetOptions())
	})
}

func graphStatement(schema string, graph *metadatapb.PropertyGraphMetadata) string {
	s := "CREATE PROPERTY GRAPH " + path(schema, graph.GetName()) + "\n  NODE TABLES (" + join(graph.GetNodes(), graphElement) + ")"
	if len(graph.GetEdges()) > 0 {
		s += "\n  EDGE TABLES (" + join(graph.GetEdges(), graphElement) + ")"
	}
	return s
}

func graphElement(element *metadatapb.GraphElementMetadata) string {
	var b strings.Builder
	b.WriteString("\n    " + path(element.GetSchema(), element.GetTable()))
	if element.GetName() != element.GetTable() {
		b.WriteString(" AS " + QuoteIdentifier(element.GetName()))
	}
	b.WriteString(" KEY (" + nameList(element.GetKeyColumns()) + ")")
	if source := element.GetSource(); source != nil {
		b.WriteString(" SOURCE" + nodeReference(source))
	}
	if destination := element.GetDestination(); destination != nil {
		b.WriteString(" DESTINATION" + nodeReference(destination))
	}
	for _, label := range element.GetLabels() {
		b.WriteString(" LABEL " + QuoteIdentifier(label.GetName()))
		if len(label.GetProperties()) == 0 {
			b.WriteString(" NO PROPERTIES")
			continue
		}
		b.WriteString(" PROPERTIES (" + join(label.GetProperties(), func(property *metadatapb.GraphPropertyMetadata) string {
			name := QuoteIdentifier(property.GetName())
			if property.GetExpression() == name {
				return name
			}
			return property.GetExpression() + " AS " + name
		}) + ")")
	}
	if element.GetDynamicLabel() != "" {
		b.WriteString(" DYNAMIC LABEL (" + element.GetDynamicLabel() + ")")
	}
	if element.GetDynamicProperties() != "" {
		b.WriteString(" DYNAMIC PROPERTIES (" + element.GetDynamicProperties() + ")")
	}
	return b.String()
}

func nodeReference(reference *metadatapb.GraphNodeReferenceMetadata) string {
	return " KEY (" + nameList(reference.GetColumns()) + ") REFERENCES " + QuoteIdentifier(reference.GetNode()) + " (" + nameList(reference.GetNodeColumns()) + ")"
}

func changeStreamStatement(schema string, stream *metadatapb.ChangeStreamMetadata) string {
	s := "CREATE CHANGE STREAM " + path(schema, stream.GetName())
	switch {
	case stream.GetAll():
		s += " FOR ALL"
	case len(stream.GetTables()) > 0:
		s += " FOR " + join(stream.GetTables(), func(table *metadatapb.ChangeStreamTableMetadata) string {
			name := path(table.GetSchema(), table.GetTable())
			if table.GetAllColumns() {
				return name
			}
			return name + "(" + nameList(table.GetColumns()) + ")"
		})
	}
	return s + optionList(stream.GetOptions())
}

func grantStatement(grant *metadatapb.GrantMetadata) string {
	if grant.GetObjectType() == "ROLE" {
		return "GRANT ROLE " + QuoteIdentifier(grant.GetName()) + " TO ROLE " + QuoteIdentifier(grant.GetRole())
	}
	s := "GRANT " + grant.GetPrivilege()
	if columns := grant.GetColumns(); len(columns) > 0 {
		s += "(" + nameList(columns) + ")"
	}
	return s + " ON " + grant.GetObjectType() + " " + path(grant.GetSchema(), grant.GetName()) + " TO ROLE " + QuoteIdentifier(grant.GetRole())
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
	s := "CREATE FUNCTION " + path(function.Schema, function.Name) + "(" + join(function.Parameters, func(parameter Parameter) string {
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

func optionList(options []string) string {
	if len(options) == 0 {
		return ""
	}
	return " OPTIONS (" + strings.Join(options, ", ") + ")"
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

func nameList(names []string) string { return join(names, QuoteIdentifier) }

func join[T any](items []T, text func(T) string) string {
	texts := make([]string, 0, len(items))
	for _, item := range items {
		texts = append(texts, text(item))
	}
	return strings.Join(texts, ", ")
}

func path(schema, name string) string {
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
