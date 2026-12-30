package driver

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	catalogapi "github.com/databricks/databricks-sdk-go/service/catalog"
	"google.golang.org/protobuf/proto"

	dbxanalysis "github.com/bytebase/omni/databricks/analysis"
	"github.com/bytebase/omni/databricks/deparse"
	"github.com/bytebase/omni/databricks/parser"
	metadatapb "github.com/bytebase/omni/metadata"
)

// parameter is a parameter of a routine, or a column a table function returns.
type parameter struct {
	name, mode, typeText, defaultValue, comment string
}

// parameterList is what a listing of routines leaves out of one.
type parameterList struct {
	parameters, columns []parameter
}

// readParameters reads the parameters of every routine of the catalog, and the
// columns the table functions return, in one statement.
func (d *Driver) readParameters(ctx context.Context) (map[string]*parameterList, error) {
	table := func(name string) string { return deparse.QualifiedName(d.catalog, "information_schema", name) }
	result, err := d.queryStatement(ctx, "SELECT specific_schema, specific_name, parameter_mode, ordinal_position, parameter_name, full_data_type, parameter_default, comment FROM "+table("parameters")+
		" UNION ALL SELECT specific_schema, specific_name, 'COLUMN', ordinal_position, column_name, full_data_type, NULL, comment FROM "+table("routine_columns")+
		" ORDER BY specific_schema, specific_name, ordinal_position")
	if err != nil {
		return nil, fmt.Errorf("failed to list parameters: %w", err)
	}
	lists := map[string]*parameterList{}
	for _, row := range result.Rows {
		key := tableKey(row[0].String, row[1].String)
		if lists[key] == nil {
			lists[key] = &parameterList{}
		}
		list := &lists[key].parameters
		if row[2].String == "COLUMN" {
			list = &lists[key].columns
		}
		*list = append(*list, parameter{
			name: row[4].String, mode: row[2].String, typeText: upperType(row[5].String),
			defaultValue: row[6].String, comment: row[7].String,
		})
	}
	return lists, nil
}

// readRoutineNames adds what a sync knows of a catalog's routines when it reads
// one of its objects. A catalog without any costs nothing.
func (d *Driver) readRoutineNames(ctx context.Context, routinesInfo []catalogapi.FunctionInfo, listed *listedCatalog) error {
	if len(routinesInfo) == 0 {
		return nil
	}
	for i := range routinesInfo {
		name := strings.ToLower(routinesInfo[i].Name)
		listed.routineSchemas[name] = append(listed.routineSchemas[name], routinesInfo[i].SchemaName)
	}
	var err error
	if listed.parameters, err = d.readParameters(ctx); err != nil {
		return err
	}
	builtins, err := d.queryStatement(ctx, "SHOW SYSTEM FUNCTIONS")
	if err != nil {
		return fmt.Errorf("failed to list system functions: %w", err)
	}
	listed.builtins = make(map[string]bool, len(builtins.Rows))
	for _, row := range builtins.Rows {
		listed.builtins[strings.ToLower(row[0].String)] = true
	}
	return nil
}

// routineName returns the full name of a routine of catalog own that a statement
// calls, written in a session on catalog and schema, or none for a name that
// reaches no such routine. The routines of another catalog are not known, so of
// those only a name with a schema is completed. anySchema looks in every schema, for a statement whose
// session is not known, and takes a name only one of them has. A function of the
// system comes before a schema's, but CALL runs none.
func (l *listedCatalog) routineName(own, catalog, schema string, anySchema bool, kind parser.NameKind, parts []string) []string {
	name := parts[len(parts)-1]
	schemas := l.routineSchemas[strings.ToLower(name)]
	switch {
	case catalog == "":
		return nil
	case !strings.EqualFold(catalog, own):
		// The two schemas that hold what is no catalog's.
		if len(parts) != 2 || strings.EqualFold(parts[0], "builtin") || strings.EqualFold(parts[0], "session") {
			return nil
		}
		return []string{catalog, parts[0], name}
	case len(parts) == 2:
		schema = parts[0]
	case kind == parser.NameFunction && l.builtins[strings.ToLower(name)]:
		return nil
	case anySchema:
		if len(schemas) != 1 {
			return nil
		}
		schema = schemas[0]
	default:
	}
	if !slices.ContainsFunc(schemas, func(s string) bool { return strings.EqualFold(s, schema) }) {
		return nil
	}
	return []string{own, schema, name}
}

// routineResolver returns how the names in a routine resolve, in the session
// that wrote it. A name alone that no object has is left, since a procedure can
// create a temporary table.
func (l *listedCatalog) routineResolver(own string, properties map[string]string) resolver {
	catalog, schema := properties["catalogAndNamespace.part.0"], properties["catalogAndNamespace.part.1"]
	return func(parts []string, kind parser.NameKind) []string {
		switch {
		case kind != parser.NameTable:
			return l.routineName(own, catalog, schema, false, kind, parts)
		case catalog == "":
			return nil
		case len(parts) == 2:
			return []string{catalog, parts[0], parts[1]}
		case strings.EqualFold(catalog, own) && slices.ContainsFunc(l.schemas[strings.ToLower(parts[0])], func(s string) bool { return strings.EqualFold(s, schema) }):
			return []string{catalog, schema, parts[0]}
		default:
			return nil
		}
	}
}

// upperType writes a type's name as the rest of the metadata does. The name of a
// collation, or of a struct's field, stays as it is.
func upperType(text string) string {
	if strings.Contains(text, "struct<") {
		return text
	}
	parts := strings.Split(text, " collate ")
	for i, part := range parts {
		end := 0
		if i > 0 {
			if end = strings.IndexAny(part, ",>"); end < 0 {
				end = len(part)
			}
		}
		parts[i] = part[:end] + strings.ToUpper(part[end:])
	}
	return strings.Join(parts, " COLLATE ")
}

// hasStruct reports whether a type holds a struct. information_schema does not
// quote the names of its fields, nor state their comments.
func hasStruct(p parameter) bool { return strings.Contains(p.typeText, "struct<") }

// readParameterTypes reads the parameters of one routine from the service's own
// record of it, which states a struct whole.
func (d *Driver) readParameterTypes(ctx context.Context, info *catalogapi.FunctionInfo) (*parameterList, error) {
	whole, err := d.client.Functions.GetByName(ctx, strings.Join([]string{info.CatalogName, info.SchemaName, info.Name}, "."))
	if err != nil {
		return nil, wrapError("failed to read function "+info.Name, err)
	}
	read := func(infos *catalogapi.FunctionParameterInfos) ([]parameter, error) {
		if infos == nil {
			return nil, nil
		}
		parameters := make([]parameter, 0, len(infos.Parameters))
		for _, p := range slices.SortedStableFunc(slices.Values(infos.Parameters), func(a, b catalogapi.FunctionParameterInfo) int { return cmp.Compare(a.Position, b.Position) }) {
			field, err := parseField(p.Name, p.TypeJson)
			if err != nil {
				return nil, err
			}
			typeText, err := field.typeText(true)
			if err != nil {
				return nil, err
			}
			parameters = append(parameters, parameter{
				name: p.Name, mode: field.Metadata.Mode, typeText: typeText, defaultValue: p.ParameterDefault, comment: p.Comment,
			})
		}
		return parameters, nil
	}
	list := &parameterList{}
	if list.parameters, err = read(whole.InputParams); err != nil {
		return nil, err
	}
	list.columns, err = read(whole.ReturnParams)
	return list, err
}

// readRoutine reads one function or procedure of a listing, with the statement
// that creates it, which the server has no statement to ask for.
func (d *Driver) readRoutine(ctx context.Context, info *catalogapi.FunctionInfo, listed *listedCatalog) (proto.Message, error) {
	list := listed.parameters[tableKey(info.SchemaName, info.Name)]
	if list == nil {
		list = &parameterList{}
	}
	if slices.ContainsFunc(list.parameters, hasStruct) || slices.ContainsFunc(list.columns, hasStruct) {
		var err error
		if list, err = d.readParameterTypes(ctx, info); err != nil {
			return nil, err
		}
	}
	properties := map[string]string{}
	if info.Properties != "" {
		if err := json.Unmarshal([]byte(info.Properties), &properties); err != nil {
			return nil, fmt.Errorf("invalid properties of function %s.%s: %w", info.SchemaName, info.Name, err)
		}
	}
	types := make([]string, len(list.parameters))
	for i, p := range list.parameters {
		types[i] = p.typeText
	}
	signature := info.Name + "(" + strings.Join(types, ", ") + ")"
	resolve := listed.routineResolver(info.CatalogName, properties)
	write := functionDefinition
	if isProcedure(info) {
		write = procedureDefinition
	}
	// An account that may only browse a routine is not told its body.
	var stmt string
	if info.RoutineDefinition != "" {
		stmt = write(info, list, properties, resolve)
	}
	if isProcedure(info) {
		return &metadatapb.ProcedureMetadata{Name: info.Name, Signature: signature, Comment: info.Comment, Definition: stmt}, nil
	}
	return &metadatapb.FunctionMetadata{Name: info.Name, Signature: signature, Comment: info.Comment, Definition: stmt}, nil
}

// isProcedure tells a procedure from a function: both are listed as functions,
// and only a function returns something.
func isProcedure(info *catalogapi.FunctionInfo) bool { return info.FullDataType == "VOID" }

// resolver returns the full name of a table, view or routine a statement names,
// or none to leave the name as written.
type resolver = func(parts []string, kind parser.NameKind) []string

// functionDefinition writes the statement that creates a function, or none for
// one it would lose a part of: one in a language other than SQL and Python, or
// with an environment, credentials or secrets in a property not known here. The
// pinned workspace can create none of these, nor an ENVIRONMENT, whose two
// properties are named here as the clause names them.
func functionDefinition(info *catalogapi.FunctionInfo, list *parameterList, properties map[string]string, resolve resolver) string {
	var b strings.Builder
	fmt.Fprintf(&b, "CREATE FUNCTION %s%s", deparse.QualifiedName(info.CatalogName, info.SchemaName, info.Name), parameterText(list.parameters, resolve))
	isTable := info.DataType == catalogapi.ColumnTypeNameTableType
	if isTable {
		fmt.Fprintf(&b, "\nRETURNS TABLE %s", parameterText(list.columns, resolve))
	} else {
		fmt.Fprintf(&b, "\nRETURNS %s", info.FullDataType)
	}
	external := info.RoutineBody == catalogapi.FunctionInfoRoutineBodyExternal
	var environment []string
	if external {
		if !strings.EqualFold(info.ExternalLanguage, "PYTHON") {
			return ""
		}
		for _, name := range slices.Sorted(maps.Keys(properties)) {
			clause, ok := strings.CutPrefix(name, "environment.")
			switch {
			case ok && (clause == "dependencies" || clause == "environment_version"):
				environment = append(environment, clause+" = "+quoteString(properties[name]))
			case ok && clause != "internal_environment_version", strings.Contains(name, "redential"), strings.Contains(name, "ecret"):
				return ""
			default:
			}
		}
		b.WriteString("\nLANGUAGE PYTHON")
		if info.ParameterStyle == "P" {
			b.WriteString("\nPARAMETER STYLE PANDAS")
		}
		if handler := properties["pythonUDF.handler"]; handler != "" {
			fmt.Fprintf(&b, "\nHANDLER %s", quoteString(handler))
		}
	}
	// Always written: without it the service decides by the body.
	if info.IsDeterministic {
		b.WriteString("\nDETERMINISTIC")
	} else {
		b.WriteString("\nNOT DETERMINISTIC")
	}
	writeRoutineClauses(&b, info, properties)
	if len(environment) > 0 {
		fmt.Fprintf(&b, "\nENVIRONMENT (%s)", strings.Join(environment, ", "))
	}
	switch {
	case external:
		quote := dollarQuote(info.RoutineDefinition)
		fmt.Fprintf(&b, "\nAS %s%s%s", quote, info.RoutineDefinition, quote)
	default:
		body, isQuery := info.RoutineDefinition, isTable
		if !isTable {
			body, isQuery = scalarBody(body)
		}
		if isQuery {
			body, _ = dbxanalysis.QualifyReads(body, resolve)
		} else {
			body = dbxanalysis.QualifyExpression(body, resolve)
		}
		fmt.Fprintf(&b, "\nRETURN %s", body)
	}
	return b.String()
}

func procedureDefinition(info *catalogapi.FunctionInfo, list *parameterList, properties map[string]string, resolve resolver) string {
	body := info.RoutineDefinition
	// The names in a procedure that runs as its invoker resolve in the
	// invoker's session, and stay as they are.
	if info.SecurityType == catalogapi.FunctionInfoSecurityTypeDefiner {
		body, _ = dbxanalysis.QualifyReads(body, resolve)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "CREATE PROCEDURE %s%s", deparse.QualifiedName(info.CatalogName, info.SchemaName, info.Name), parameterText(list.parameters, resolve))
	fmt.Fprintf(&b, "\nLANGUAGE %s\nSQL SECURITY %s", cmp.Or(strings.ToUpper(info.ExternalLanguage), "SQL"), cmp.Or(string(info.SecurityType), "INVOKER"))
	if info.IsDeterministic {
		b.WriteString("\nDETERMINISTIC")
	}
	writeRoutineClauses(&b, info, properties)
	fmt.Fprintf(&b, "\nAS %s", body)
	return b.String()
}

func writeRoutineClauses(b *strings.Builder, info *catalogapi.FunctionInfo, properties map[string]string) {
	if info.Comment != "" {
		fmt.Fprintf(b, "\nCOMMENT %s", quoteString(info.Comment))
	}
	if collation := properties["collation"]; collation != "" {
		fmt.Fprintf(b, "\nDEFAULT COLLATION %s", collation)
	}
}

func parameterText(parameters []parameter, resolve resolver) string {
	if len(parameters) == 0 {
		return "()"
	}
	texts := make([]string, len(parameters))
	for i, p := range parameters {
		text := deparse.QuoteIdentifier(p.name) + " " + p.typeText
		if p.mode == "OUT" || p.mode == "INOUT" {
			text = p.mode + " " + text
		}
		if p.defaultValue != "" {
			text += " DEFAULT " + dbxanalysis.QualifyExpression(p.defaultValue, resolve)
		}
		if p.comment != "" {
			text += " COMMENT " + quoteString(p.comment)
		}
		texts[i] = text
	}
	return "(\n  " + strings.Join(texts, ",\n  ") + ")"
}

// scalarBody returns the body of a scalar function as it was written, and
// whether it is a query. The service states a query inside parentheses of its
// own, which would otherwise grow with each restore.
func scalarBody(definition string) (body string, isQuery bool) {
	inner, opened := strings.CutPrefix(definition, "(")
	inner, closed := strings.CutSuffix(inner, ")")
	if opened && closed && dbxanalysis.IsQuery(inner) {
		return inner, true
	}
	return definition, false
}

// dollarQuote returns the first of $$, $body$, $bodyy$ and so on that ends a body
// where the body does: not in it, nor with the last of it, as $body does before
// $body$. The tag takes letters only.
func dollarQuote(body string) string {
	quote := "$$"
	for next := "$body$"; strings.Index(body+quote, quote) < len(body); next = next[:len(next)-1] + "y$" {
		quote = next
	}
	return quote
}
