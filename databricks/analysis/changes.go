package analysis

import (
	"cmp"
	"fmt"
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/databricks/ast"
	"github.com/bytebase/omni/databricks/deparse"
	"github.com/bytebase/omni/databricks/parser"
)

var _ analysis.ChangeExtractor = Engine

// ExtractChanges reads a script whose USE and SET CATALOG change where the names
// after them are looked up. Names come in lower case, as Unity Catalog keeps
// them.
//
// It leaves out a table that is temporary, that is files at a path, or that an
// IDENTIFIER clause names, and it does not look into GRANT, into the routines CALL
// runs, or into EXECUTE IMMEDIATE. After a USE that only a branch, a loop or a
// handler runs, it leaves out names that lack a catalog or a schema. A
// multi-insert, COPY INTO, LOAD DATA and what may read a variable or a temporary
// object of the script count as DML without a statement to estimate.
func (engine) ExtractChanges(request analysis.ChangeRequest, statements []analysis.ParsedStatement) (*analysis.Changes, error) {
	home := namespace{catalog: request.DefaultDatabase, schema: defaultSchema}
	r := &changeReader{
		home:      home,
		in:        namespace{catalog: home.catalog, schema: strings.ToLower(cmp.Or(request.DefaultSchema, defaultSchema))},
		temporary: map[temporaryObject]bool{},
		changes:   &analysis.Changes{},
	}
	for _, statement := range statements {
		if node, ok := statement.Node.(*parser.ParsedStmt); ok {
			r.read(node, statement.Text)
		}
	}
	return r.changes, nil
}

type changeReader struct {
	// home is where a statement of its own runs, and in where the next one of
	// the script does. A part of in that the script computes is empty.
	home, in namespace
	// temporary holds the temporary objects the script creates.
	temporary map[temporaryObject]bool
	// variables says that the script has declared a variable of the session.
	variables bool
	changes   *analysis.Changes
}

// temporaryObject is an object of the session: its kind in the words of
// ParsedStmt.ObjectType, and its name in lower case.
type temporaryObject struct{ kind, name string }

func (r *changeReader) read(node *parser.ParsedStmt, text string) {
	switch node.Kind {
	case parser.StmtCompound:
		for _, inner := range node.Body {
			r.read(inner, text)
		}
		return
	case parser.StmtMultiInsert:
		// The text of one INSERT lacks the FROM clause they share.
		for _, insert := range node.Body {
			if insert.Target != "" { // not INSERT OVERWRITE DIRECTORY
				r.addTable(nameParts(insert.Target), false)
				r.changes.DMLCount++
			}
		}
		return
	case parser.StmtUse, parser.StmtSetCatalog:
		r.in = r.use(node)
		if node.Conditional {
			r.in = namespace{}
		}
		return
	case parser.StmtDeclare:
		r.variables = true
		return
	case parser.StmtInsert, parser.StmtUpdate, parser.StmtDelete, parser.StmtMerge, parser.StmtLoadData:
		if node.Target == "" { // INSERT OVERWRITE DIRECTORY
			return
		}
		r.addTable(nameParts(node.Target), false)
		r.addRows(node, text)
		return
	}
	object, affectsData := changedObject(node)
	parts := nameParts(node.Target)
	switch object {
	case "TABLE":
		r.addTable(parts, affectsData)
		r.addTable(nameParts(node.RenamedTo), false)
	case "COLUMN":
		if len(parts) > 1 {
			r.addTable(parts[:len(parts)-1], affectsData)
		}
	case "TEMPORARY TABLE", "TEMPORARY VIEW", "TEMPORARY FUNCTION":
		if len(parts) != 1 {
			return
		}
		drops := node.Kind == parser.StmtDropTable
		if drops && node.Conditional { // it may not run
			return
		}
		r.temporary[temporaryObject{object, strings.ToLower(parts[0])}] = !drops
	default:
		r.addDatabase(parts, objectDepth[object])
	}
}

// changedObject returns the kind of object a statement changes, and whether it
// changes the rows or the definition a table has.
func changedObject(node *parser.ParsedStmt) (object string, affectsData bool) {
	switch node.Kind {
	case parser.StmtCreateTable, parser.StmtCreateTableLike, parser.StmtReplaceTable, parser.StmtAlterTable,
		parser.StmtDropTable, parser.StmtTruncate:
		if node.ObjectType == "TEMPORARY TABLE" {
			return node.ObjectType, false
		}
		return "TABLE", node.Kind != parser.StmtCreateTable && node.Kind != parser.StmtCreateTableLike
	case parser.StmtCreateIndex, parser.StmtDropIndex:
		if node.ObjectType == "BLOOMFILTER INDEX" {
			return "TABLE", false
		}
		return "", false
	case parser.StmtCreateNamespace, parser.StmtAlterNamespace, parser.StmtDropNamespace:
		return "SCHEMA", false
	case parser.StmtCreateView, parser.StmtAlterView, parser.StmtDropView, parser.StmtCreateFunction,
		parser.StmtDropFunction, parser.StmtCreateProcedure, parser.StmtDropProcedure:
		if strings.HasPrefix(node.ObjectType, "TEMPORARY ") {
			return node.ObjectType, false
		}
		return "VIEW", false
	case parser.StmtRepair, parser.StmtTag:
		return cmp.Or(node.ObjectType, "TABLE"), false
	case parser.StmtRefresh:
		// REFRESH TABLE takes a streaming table too.
		object := strings.TrimPrefix(node.ObjectType, "FOREIGN ")
		if object == "STREAMING TABLE" {
			object = "TABLE"
		}
		return object, false
	case parser.StmtCreateObject, parser.StmtAlterObject, parser.StmtDropObject, parser.StmtUndrop,
		parser.StmtComment, parser.StmtSync:
		return node.ObjectType, false
	default:
		return "", false
	}
}

// objectDepth is how many parts the whole name of an object in a catalog has.
var objectDepth = map[string]int{
	"CATALOG": 1, "SCHEMA": 2, "DATABASE": 2, "NAMESPACE": 2,
	"VIEW": 3, "MATERIALIZED VIEW": 3, "FUNCTION": 3, "PROCEDURE": 3, "VOLUME": 3,
}

// nameParts returns the parts of a statement's target, or nil when it is no name
// of a catalog's object. The parser writes an IDENTIFIER clause as
// IDENTIFIER(...).
func nameParts(target string) []string {
	if target == "" || strings.Contains(target, "IDENTIFIER(...)") {
		return nil
	}
	result, err := parser.Parse("TABLE " + target)
	if err != nil || len(result.Names) != 1 || !isName(result.Names[0].Parts) {
		return nil
	}
	return result.Names[0].Parts
}

// use returns where names are looked up after a USE or a SET CATALOG.
func (r *changeReader) use(node *parser.ParsedStmt) namespace {
	parts := nameParts(node.Target)
	switch {
	case node.Kind == parser.StmtSetCatalog || node.ObjectType == "CATALOG":
		if len(parts) != 1 {
			return namespace{}
		}
		return namespace{catalog: r.catalog(parts[0]), schema: defaultSchema}
	case len(parts) == 1:
		return namespace{catalog: r.in.catalog, schema: strings.ToLower(parts[0])}
	case len(parts) == 2:
		return namespace{catalog: r.catalog(parts[0]), schema: strings.ToLower(parts[1])}
	default:
		return namespace{}
	}
}

// catalog returns name as the request spells it, or in lower case.
func (r *changeReader) catalog(name string) string {
	if strings.EqualFold(name, r.home.catalog) {
		return r.home.catalog
	}
	return strings.ToLower(name)
}

func (r *changeReader) addTable(parts []string, affectsData bool) {
	table := analysis.ChangedResource{Database: r.in.catalog, Schema: r.in.schema, AffectsData: affectsData}
	switch len(parts) {
	case 1:
		if r.temporary[temporaryObject{"TEMPORARY TABLE", strings.ToLower(parts[0])}] {
			return
		}
	case 2:
		table.Schema = strings.ToLower(parts[0])
	case 3:
		table.Database, table.Schema = r.catalog(parts[0]), strings.ToLower(parts[1])
	default:
		return
	}
	if table.Database == "" || table.Schema == "" {
		return
	}
	table.Table = strings.ToLower(parts[len(parts)-1])
	r.changes.Resources = append(r.changes.Resources, table)
}

// addDatabase adds the catalog of an object that is no table, if the script names
// it: in the object's name, whose whole form has depth parts, or in a USE.
func (r *changeReader) addDatabase(parts []string, depth int) {
	catalog := r.in.catalog
	switch {
	case len(parts) == 0 || depth == 0:
		return
	case len(parts) == depth:
		catalog = r.catalog(parts[0])
	case catalog == "" || catalog == r.home.catalog:
		return
	}
	r.changes.Resources = append(r.changes.Resources, analysis.ChangedResource{Database: catalog, DatabaseOnly: true})
}

// addRows counts the rows a DML statement writes, or keeps it to be estimated.
func (r *changeReader) addRows(node *parser.ParsedStmt, text string) {
	replaces := node.Replaced != ast.Loc{}
	if node.ValueRows > 0 && !replaces {
		r.changes.InsertCount += node.ValueRows
		return
	}
	r.changes.DMLCount++
	if !replaces && node.Source == (ast.Loc{}) || r.in.catalog == "" || node.SeesLocals || r.variables {
		return
	}
	statement := text[node.Loc.Start:node.Loc.End]
	if r.namesTemporary(statement) {
		return
	}
	if r.in != r.home {
		statement = "USE " + deparse.QuoteIdentifier(r.in.catalog) + "." + deparse.QuoteIdentifier(r.in.schema) + ";\n" + statement
	}
	r.changes.DMLStatements = append(r.changes.DMLStatements, analysis.DMLStatement{Text: statement, Shape: statementShape(statement)})
}

// namesTemporary reports whether a word of the statement is the name of a
// temporary object, which the session of an estimate lacks.
func (r *changeReader) namesTemporary(statement string) bool {
	if len(r.temporary) == 0 {
		return false
	}
	for lexer := parser.NewLexer(statement); ; {
		token := lexer.NextToken()
		if token.Kind == parser.TokEOF {
			return false
		}
		name := token.Text
		if len(name) > 1 && name[0] == '`' {
			name = strings.ReplaceAll(name[1:len(name)-1], "``", "`")
		}
		for _, kind := range []string{"TEMPORARY TABLE", "TEMPORARY VIEW", "TEMPORARY FUNCTION"} {
			if r.temporary[temporaryObject{kind, strings.ToLower(name)}] {
				return true
			}
		}
	}
}

func statementShape(text string) string {
	var tokens []analysis.ShapeToken
	for lexer := parser.NewLexer(text); ; {
		token := lexer.NextToken()
		if lexer.Err() != nil {
			return text
		}
		if token.Kind == parser.TokEOF {
			return analysis.StatementShape(text, tokens)
		}
		tokens = append(tokens, analysis.ShapeToken{Start: token.Start, End: token.End, Literal: isLiteral(token.Kind)})
	}
}

func isLiteral(kind parser.TokenKind) bool {
	switch kind {
	case parser.TokString, parser.TokDoubleQuoted, parser.TokInt, parser.TokDecimal, parser.TokExponent, parser.TokBigInt,
		parser.TokSmallInt, parser.TokTinyInt, parser.TokFloat, parser.TokDouble, parser.TokBigDecimal:
		return true
	default:
		return false
	}
}

// AffectedRows is a query of as many rows as a DML statement changes at most.
type AffectedRows struct {
	// Catalog and Schema are where Query looks names up, empty for the session's.
	Catalog, Schema string
	Query           string
}

// AffectedRowsQuery returns the query to estimate a statement that ExtractChanges
// gave as DMLStatement.Text by, since EXPLAIN states no number of rows for a
// change. It reads the rows the statement writes and those it changes or
// removes. For a MERGE these are every row of its source if it inserts, and the
// rows of the table that match one, whatever the conditions of its clauses keep.
//
// It leaves out the rows that INSERT OVERWRITE of a partition, REPLACE USING and
// REPLACE ON remove.
func AffectedRowsQuery(statement string) (AffectedRows, error) {
	var rows AffectedRows
	parsed, err := Engine.Parse(statement)
	if err != nil {
		return rows, err
	}
	if len(parsed) == 2 {
		if use, ok := parsed[0].Node.(*parser.ParsedStmt); ok && use.Kind == parser.StmtUse {
			if parts := nameParts(use.Target); len(parts) == 2 {
				rows.Catalog, rows.Schema = parts[0], parts[1]
				parsed = parsed[1:]
			}
		}
	}
	if len(parsed) != 1 {
		return rows, fmt.Errorf("expected one statement, got %d", len(parsed))
	}
	node, ok := parsed[0].Node.(*parser.ParsedStmt)
	if !ok {
		return rows, fmt.Errorf("unexpected node %T", parsed[0].Node)
	}
	textOf := func(loc ast.Loc) string { return parsed[0].Text[loc.Start:loc.End] }
	var arms []string
	if node.Source != (ast.Loc{}) {
		source := textOf(node.Source)
		if node.Kind == parser.StmtInsert {
			source = "(" + source + ")"
		}
		arms = append(arms, "SELECT 1 FROM "+source)
	}
	if node.Replaced != (ast.Loc{}) {
		rows := "SELECT 1 FROM " + textOf(node.Replaced)
		if node.Matching != (ast.Loc{}) {
			// The planner bounds a semi-join by the table, but an inner join on a
			// computed key by the product of both sides.
			rows += " LEFT SEMI JOIN " + textOf(node.Matching)
		}
		arms = append(arms, strings.TrimSpace(rows+" "+textOf(node.Where)))
	}
	if len(arms) == 0 {
		return rows, fmt.Errorf("the rows of %s cannot be estimated", node.Kind)
	}
	rows.Query = strings.TrimSpace(textOf(node.With) + " " + strings.Join(arms, " UNION ALL "))
	return rows, nil
}
