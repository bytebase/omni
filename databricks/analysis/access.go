package analysis

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/databricks/ast"
	"github.com/bytebase/omni/databricks/parser"
)

var _ analysis.AccessResolver = Engine

const (
	defaultSchema     = "default"
	informationSchema = "information_schema"
	systemCatalog     = "system"
)

// Accesses reads every statement in the default catalog and schema: the driver
// runs each statement of a query in a session of its own, so a USE changes
// nothing for the next one.
//
// A Unity Catalog catalog is a database, and so is system: its tables, and
// those of an information_schema, are named like any other. A volume is named
// like a table. A file elsewhere is named by its path, and a source outside the
// workspace by the function that reads it, both in no database.
//
// A statement is refused when it computes the name of a table by more than
// string literals, IDENTIFIER(:name), since it may read any.
func (engine) Accesses(ctx context.Context, request analysis.QuerySpanRequest, statements []analysis.QuerySpanStatement) ([]*analysis.StatementAccess, error) {
	r := newRelations(ctx, request.Catalog)
	return eachStatement(r, request, statements, func(text string, in namespace) (*analysis.StatementAccess, error) {
		access, _, err := r.access(text, in)
		return access, err
	})
}

// eachStatement resolves the statements in the namespace the request names.
func eachStatement[T any](r *relations, request analysis.QuerySpanRequest, statements []analysis.QuerySpanStatement, resolve func(text string, in namespace) (T, error)) ([]T, error) {
	current := namespace{catalog: r.catalogName(request.DefaultDatabase), schema: strings.ToLower(cmp.Or(request.DefaultSchema, defaultSchema))}
	out := make([]T, 0, len(statements))
	for _, statement := range statements {
		resolved, err := resolve(statement.Text, current)
		if syntaxErr, ok := syntaxError(statement.Text, err).(*analysis.SyntaxError); ok {
			syntaxErr.Position = syntaxErr.Position.Shift(statement.Start)
			return nil, syntaxErr
		}
		if err != nil {
			return nil, err
		}
		out = append(out, resolved)
	}
	return out, nil
}

// query is the tree of a query, nil for another statement, and its text.
type query struct {
	tree *ast.Query
	text string
}

// access returns what the one statement in text accesses in the namespace in,
// and its tree when it is a query, or runs one to return its plan too.
func (r *relations) access(text string, in namespace) (*analysis.StatementAccess, query, error) {
	access := &analysis.StatementAccess{Type: analysis.Select, Tables: analysis.ColumnSet{}, TablesBehindViews: analysis.ColumnSet{}, Unexpanded: analysis.ColumnSet{}}
	if err := firstLexError(text); err != nil {
		return nil, query{}, err
	}
	seg, ok := singleNonEmptySegment(text)
	if !ok {
		if !slices.ContainsFunc(parser.Split(text), func(seg parser.Segment) bool { return !seg.Empty() }) {
			return access, query{}, nil
		}
		return nil, query{}, fmt.Errorf("expected one statement")
	}
	text = seg.Text
	base := seg.ByteStart
	if body, offset, ok := explainAnalyzeBody(text); ok {
		access.ExplainAnalyze = true
		text, base = body, base+offset
	}
	result, err := parser.Parse(text)
	if err != nil {
		return nil, query{}, offsetParseError(err, base)
	}
	statement, ok := result.Statements[0].(*parser.ParsedStmt)
	if !ok || len(result.Statements) != 1 {
		return nil, query{}, fmt.Errorf("expected one statement")
	}
	access.Type = queryTypeOf(statement, text)
	read := statement
	if inner, ok := statement.Inner.(*parser.ParsedStmt); ok {
		read = inner
	}
	access.HasConditions = read.Kind == parser.StmtQuery && (read.HasConditions || callsFunction(read.Query))

	reads, err := readsOf(text, result.Names)
	if err != nil {
		return nil, query{}, err
	}
	r.resolve(reads, in, access)
	return access, query{tree: statement.Query, text: text}, nil
}

// callsFunction reports whether a query calls a function that is not built in,
// whose body may compare what it is given.
func callsFunction(q *ast.Query) bool {
	if q == nil {
		return false
	}
	found := false
	ast.Inspect(q, func(n ast.Node) bool {
		var name []string
		switch n := n.(type) {
		case *ast.Call:
			name = n.Name
		case *ast.TableFunction:
			name = n.Name
		default:
			return !found
		}
		if _, builtin := isBuiltin(name); !builtin {
			found = true
		}
		return !found
	})
	return found
}

// queryTypeOf classifies a statement. A session's own state, which USE, SET and
// DECLARE change, is no data. A script does what its statements do, and one with
// a USE names tables that this package cannot place.
func queryTypeOf(statement *parser.ParsedStmt, text string) analysis.QueryType {
	switch statement.Kind {
	case parser.StmtQuery, parser.StmtUse, parser.StmtSetCatalog, parser.StmtSet, parser.StmtReset,
		parser.StmtDeclare, parser.StmtDropVariable:
		return analysis.Select
	case parser.StmtShow, parser.StmtDescribe, parser.StmtList:
		return analysis.SelectInfoSchema
	case parser.StmtExplain:
		return analysis.Explain
	case parser.StmtInsert, parser.StmtMultiInsert, parser.StmtUpdate, parser.StmtDelete, parser.StmtMerge,
		parser.StmtTruncate, parser.StmtLoadData, parser.StmtFileTransfer, parser.StmtManageResource,
		parser.StmtTransaction, parser.StmtCursor, parser.StmtCall, parser.StmtExecuteImmediate:
		return analysis.DML
	case parser.StmtCompound:
		if holdsWord(text, "USE") {
			return analysis.QueryTypeUnknown
		}
		return analysis.DML
	default:
		return analysis.DDL
	}
}

func holdsWord(text, word string) bool {
	l := parser.NewLexer(text)
	for {
		token := l.NextToken()
		if l.Err() != nil || token.Kind == parser.TokEOF {
			return false
		}
		if strings.EqualFold(token.Text, word) {
			return true
		}
	}
}

// namespace is where a name that is not qualified is looked up.
type namespace struct{ catalog, schema string }

// read is one thing a statement names as a source of rows or a target.
type read struct {
	// parts name a table, a view or, if function is set, a table function.
	parts    []string
	function bool
	// resource is what is in no namespace, when parts is empty.
	resource analysis.ColumnResource
	// unknown says that what resource reads is not known.
	unknown bool
}

// readsOf returns what names, the names in text, read.
func readsOf(text string, names []parser.NameRef) ([]read, error) {
	var reads []read
	for _, ref := range names {
		switch {
		case ref.Parts != nil && (ref.Kind == parser.NamePath || ref.Kind == parser.NameTable && !isName(ref.Parts)):
			reads = append(reads, read{resource: fileResource(ref.Parts[len(ref.Parts)-1])})
		case ref.Parts == nil:
			return nil, fmt.Errorf("%s names what the statement reads by a value that its text does not hold", text[ref.Loc.Start:ref.Loc.End])
		case ref.Kind == parser.NameTable:
			reads = append(reads, read{parts: ref.Parts})
		case ref.Rows:
			found, err := functionReads(ref.Parts, text[ref.Loc.End:])
			if err != nil {
				return nil, err
			}
			reads = append(reads, found...)
		}
	}
	return reads, nil
}

// The built-in table functions
// (https://docs.databricks.com/aws/en/sql/language-manual/sql-ref-functions-builtin).
// A built-in function hides one of the same name in the current schema.
var (
	// rowlessFunctions return no rows of their own: they read their arguments,
	// and a table among those is named as TABLE(name).
	rowlessFunctions = wordSet(`ai_causal_inference ai_detect_anomalies ai_forecast ai_predict_class ai_predict_value
		ai_top_drivers collations explode explode_outer inline inline_outer json_table json_tuple posexplode posexplode_outer range
		sql_keywords stack unnest variant_explode variant_explode_outer`)
	// tableFunctions name what they read in a string, their first argument or
	// the one of this name.
	tableFunctions = map[string]string{"table_changes": "table_str", "vector_search": "index"}
	// fileFunctions read the files of a path, their first argument or the one
	// of this name.
	fileFunctions = map[string]string{
		"cloud_files": "path", "list_files": "path", "parquet_metadata": "path", "parquet_page_metadata": "path", "read_files": "path",
		"read_state_metadata": "path", "read_statestore": "path", "read_streaming_checkpoint": "path", "table_changes_by_path": "path",
	}
	// otherFunctions read something else, unless their argument is TABLE(name):
	// another system, or what the service keeps.
	otherFunctions = wordSet(`cloud_files_state data_skipping_summary event_log export_to_ossie get_authorized_user_privileges
		get_warmup_tracing ingestion_describe_table ingestion_list_catalogs ingestion_list_schemas ingestion_list_tables
		ingestion_read_data list_secrets metric_store python_worker_logs read_kafka read_kinesis read_pubsub read_pulsar read_sqs
		remote_query table_files`)
)

func wordSet(words string) map[string]bool {
	set := map[string]bool{}
	for _, word := range strings.Fields(words) {
		set[word] = true
	}
	return set
}

// functionReads returns what a call of the table function parts name reads,
// beside the tables its arguments name as TABLE(name). call is the text from
// its parenthesis on.
func functionReads(parts []string, call string) ([]read, error) {
	name := strings.ToLower(parts[len(parts)-1])
	qualifier := strings.ToLower(strings.Join(parts[:len(parts)-1], "."))
	if qualifier != "" && qualifier != "builtin" && qualifier != "system.builtin" {
		return []read{{parts: parts, function: true}}, nil
	}
	if argument, ok := tableFunctions[name]; ok {
		table, ok := literalArgument(call, argument)
		if !ok {
			return nil, fmt.Errorf("%s reads a table that the statement's text does not name", name)
		}
		query := "TABLE " + table
		named, err := parser.Parse(query)
		if err != nil || len(named.Names) != 1 {
			return nil, fmt.Errorf("%s reads %q, which is not a table's name", name, table)
		}
		return readsOf(query, named.Names)
	}
	other := []read{{resource: analysis.ColumnResource{Table: name}, unknown: true}}
	if argument, ok := fileFunctions[name]; ok {
		if path, ok := literalArgument(call, argument); ok {
			return []read{{resource: fileResource(path)}}, nil
		}
		return other, nil
	}
	switch {
	case rowlessFunctions[name]:
		return nil, nil
	case otherFunctions[name]:
		if l := parser.NewLexer(call); l.NextToken().Kind == parser.TokLParen && l.NextToken().Kind == parser.KwTable {
			return nil, nil
		}
		return other, nil
	default:
		return []read{{parts: parts, function: true}}, nil
	}
}

// literalArgument returns the string that a call has for the argument called
// name, or else for its first one. An argument that is more than one string
// literal has none.
func literalArgument(call, name string) (string, bool) {
	l := parser.NewLexer(call)
	depth := 0
	var argument []parser.Token
	first := ""
	for n := 0; ; {
		token := l.NextToken()
		if l.Err() != nil || token.Kind == parser.TokEOF {
			return "", false
		}
		if depth == 1 && (token.Kind == parser.TokComma || token.Kind == parser.TokRParen) {
			value := argument
			named := len(argument) > 2 && argument[1].Text == "=>"
			if named {
				value = argument[2:]
			}
			literal := ""
			if len(value) == 1 && (value[0].Kind == parser.TokString || value[0].Kind == parser.TokDoubleQuoted) {
				literal = parser.StringValue(value[0].Text)
			}
			if named && strings.EqualFold(argument[0].Text, name) {
				return literal, literal != ""
			}
			if n == 0 && !named {
				first = literal
			}
			n++
			argument = nil
			if token.Kind == parser.TokRParen {
				return first, first != ""
			}
			continue
		}
		if token.Kind == parser.TokRParen {
			depth--
		}
		if depth > 0 {
			argument = append(argument, token)
		}
		if token.Kind == parser.TokLParen {
			depth++
		}
	}
}

// fileResource names what a path leads to: a volume, whose path starts with
// /Volumes/catalog/schema/volume
// (https://docs.databricks.com/aws/en/volumes/paths), or else the path itself.
func fileResource(path string) analysis.ColumnResource {
	rest := path
	if scheme := "dbfs:"; len(rest) > len(scheme) && strings.EqualFold(rest[:len(scheme)], scheme) {
		rest = rest[len(scheme):]
	}
	segments := strings.Split(strings.ToLower(rest), "/")
	if len(segments) > 4 && segments[0] == "" && segments[1] == "volumes" &&
		!slices.Contains(segments, "..") && !slices.Contains(segments[2:5], "") &&
		!strings.ContainsAny(strings.Join(segments[2:5], ""), `*?[]{}\,%`) && !strings.Contains(rest, ",") {
		return analysis.ColumnResource{Database: segments[2], Schema: segments[3], Table: segments[4]}
	}
	return analysis.ColumnResource{Table: path}
}

// relations looks relations up in the catalog.
type relations struct {
	ctx     context.Context
	catalog analysis.Catalog
	names   []string
	listed  bool
	// loaded holds the catalogs looked up by their name, nil for one that is not
	// synced.
	loaded map[string]*analysis.Lookup
	// traced and functions hold the lineage of the relations and functions read
	// so far.
	traced    map[analysis.ColumnResource]*tracedRelation
	functions map[analysis.ColumnResource]*tracedFunction
}

func newRelations(ctx context.Context, catalog analysis.Catalog) *relations {
	return &relations{
		ctx: ctx, catalog: catalog, loaded: map[string]*analysis.Lookup{},
		traced: map[analysis.ColumnResource]*tracedRelation{}, functions: map[analysis.ColumnResource]*tracedFunction{},
	}
}

// catalogName returns name as the instance spells it. Unity Catalog compares
// names without regard to case, and keeps them in lower case.
func (r *relations) catalogName(name string) string {
	if !r.listed && r.catalog.ListDatabaseNames != nil {
		// Without a list the names keep the spelling Unity Catalog gives them.
		r.names, _ = r.catalog.ListDatabaseNames(r.ctx)
	}
	r.listed = true
	for _, known := range r.names {
		if strings.EqualFold(known, name) {
			return known
		}
	}
	return strings.ToLower(name)
}

// lookup returns what is synced of the catalog called name. A catalog that
// cannot be read says as little of a table as one that is not synced.
func (r *relations) lookup(name string) *analysis.Lookup {
	if found, ok := r.loaded[name]; ok {
		return found
	}
	var found *analysis.Lookup
	if load := r.catalog.MetadataLoader(); load != nil && (len(r.names) == 0 || slices.Contains(r.names, name)) {
		if database, err := load(r.ctx, name); err == nil && database != nil {
			found = analysis.NewLookup(database, false, false)
		}
	}
	r.loaded[name] = found
	return found
}

// resourceOf returns the resource that a name of one to three parts names. A
// name with more parts, which the workspace refuses, starts with a table's.
func (r *relations) resourceOf(parts []string, in namespace) analysis.ColumnResource {
	lower := make([]string, len(parts))
	for i, part := range parts {
		lower[i] = strings.ToLower(part)
	}
	switch len(parts) {
	case 1:
		return analysis.ColumnResource{Database: in.catalog, Schema: in.schema, Table: lower[0]}
	case 2:
		return analysis.ColumnResource{Database: in.catalog, Schema: lower[0], Table: lower[1]}
	default:
		return analysis.ColumnResource{Database: r.catalogName(parts[0]), Schema: lower[1], Table: lower[2]}
	}
}

// resolve adds what a statement in the namespace in reads to access, with what
// the views among that read, through views over views.
func (r *relations) resolve(reads []read, in namespace, access *analysis.StatementAccess) {
	type view struct {
		analysis.ColumnResource
		definition string
	}
	var views []view
	seen := analysis.ColumnSet{}
	add := func(reads []read, in namespace, into analysis.ColumnSet) {
		for _, read := range reads {
			resource := read.resource
			if read.parts != nil {
				resource = r.resourceOf(read.parts, in)
			}
			into[resource] = true
			if read.unknown || read.function {
				access.Unexpanded[resource] = true
			}
			if read.parts == nil || read.function || resource.Schema == informationSchema || resource.Database == systemCatalog || seen[resource] {
				continue
			}
			seen[resource] = true
			switch definition, isView, found := r.definition(resource); {
			case !found:
				access.Unexpanded[resource] = true
			case isView:
				views = append(views, view{resource, definition})
			}
		}
	}
	add(reads, in, access.Tables)
	for len(views) > 0 {
		v := views[0]
		views = views[1:]
		reads, err := definitionReads(v.definition)
		if err != nil {
			access.Unexpanded[v.ColumnResource] = true
		}
		add(reads, namespace{catalog: v.Database, schema: v.Schema}, access.TablesBehindViews)
	}
	for resource := range access.Tables {
		delete(access.TablesBehindViews, resource)
	}
}

// definition returns the query of the view resource names, whether it is one,
// and whether the catalog has it. A materialized view and a streaming table hold
// rows of their own, which a query made of others'.
func (r *relations) definition(resource analysis.ColumnResource) (definition string, isView, found bool) {
	schema := r.lookup(resource.Database).Schema(resource.Schema)
	if schema == nil {
		return "", false, false
	}
	if schema.Table(resource.Table) != nil || schema.ExternalTable(resource.Table) != nil {
		return "", false, true
	}
	if view := schema.View(resource.Table); view != nil {
		return view.GetDefinition(), true, true
	}
	if view := schema.MaterializedView(resource.Table); view != nil {
		return view.GetDefinition(), true, true
	}
	return "", false, false
}

// definitionReads returns what the query of a view reads. Its names are full
// where the sync knew what they stand for (QualifyReads). The definition of a
// metric view is YAML, which this does not read.
func definitionReads(definition string) ([]read, error) {
	result, err := parser.Parse(definition)
	if err != nil {
		return nil, err
	}
	return readsOf(definition, result.Names)
}
