package analysis

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/tidb/ast"
	"github.com/bytebase/omni/tidb/catalog"
	"github.com/bytebase/omni/tidb/parser"
)

// TableRef is a database-qualified table or object reference.
type TableRef struct {
	Schema string
	Name   string
}

// RenamePair captures the source and destination tables of a rename statement.
type RenamePair struct {
	Old TableRef
	New TableRef
}

// WalkThroughStatementKind classifies a statement for DDL walk-through precheck.
type WalkThroughStatementKind int

const (
	// WalkThroughStatementOther is any statement not needing walk-through precheck.
	WalkThroughStatementOther WalkThroughStatementKind = iota
	// WalkThroughStatementCreateDatabase is a CREATE DATABASE / CREATE SCHEMA statement.
	WalkThroughStatementCreateDatabase
	// WalkThroughStatementAlterDatabase is an ALTER DATABASE / ALTER SCHEMA statement.
	WalkThroughStatementAlterDatabase
	// WalkThroughStatementDropDatabase is a DROP DATABASE / DROP SCHEMA statement.
	WalkThroughStatementDropDatabase
	// WalkThroughStatementCreateTable is a CREATE TABLE statement.
	WalkThroughStatementCreateTable
	// WalkThroughStatementDropTable is a DROP TABLE statement.
	WalkThroughStatementDropTable
	// WalkThroughStatementTableRefCheck is a DDL statement whose table or object
	// references must belong to the current database.
	WalkThroughStatementTableRefCheck
	// WalkThroughStatementRenameTable is a RENAME TABLE statement.
	WalkThroughStatementRenameTable
)

// String returns the canonical name of the walk-through statement kind.
func (k WalkThroughStatementKind) String() string {
	switch k {
	case WalkThroughStatementCreateDatabase:
		return "CREATE_DATABASE"
	case WalkThroughStatementAlterDatabase:
		return "ALTER_DATABASE"
	case WalkThroughStatementDropDatabase:
		return "DROP_DATABASE"
	case WalkThroughStatementCreateTable:
		return "CREATE_TABLE"
	case WalkThroughStatementDropTable:
		return "DROP_TABLE"
	case WalkThroughStatementTableRefCheck:
		return "TABLE_REF_CHECK"
	case WalkThroughStatementRenameTable:
		return "RENAME_TABLE"
	default:
		return "OTHER"
	}
}

// WalkThroughStatement holds the fields extracted from a TiDB AST statement
// for DDL walk-through precheck and cross-database rename target discovery.
// Source is the statement's text, for diagnostic formatting.
type WalkThroughStatement struct {
	Kind        WalkThroughStatementKind
	Source      string
	Database    string
	IfNotExists bool
	IsCTAS      bool
	TableRefs   []TableRef
	RenamePairs []RenamePair
}

// ClassifyWalkThroughStatement inspects a parsed TiDB AST node and extracts
// its engine-neutral walk-through classification and referenced objects.
func ClassifyWalkThroughStatement(node ast.Node) WalkThroughStatement {
	toRef := func(t *ast.TableRef) TableRef {
		if t == nil {
			return TableRef{}
		}
		return TableRef{Schema: t.Schema, Name: t.Name}
	}
	toRefs := func(tables []*ast.TableRef) []TableRef {
		refs := make([]TableRef, 0, len(tables))
		for _, t := range tables {
			if t != nil {
				refs = append(refs, toRef(t))
			}
		}
		return refs
	}

	var info WalkThroughStatement
	switch n := node.(type) {
	case *ast.CreateDatabaseStmt:
		if n == nil {
			return info
		}
		info.Kind = WalkThroughStatementCreateDatabase
		info.Database = n.Name
	case *ast.AlterDatabaseStmt:
		if n == nil {
			return info
		}
		info.Kind = WalkThroughStatementAlterDatabase
		info.Database = n.Name
	case *ast.DropDatabaseStmt:
		if n == nil {
			return info
		}
		info.Kind = WalkThroughStatementDropDatabase
		info.Database = n.Name
	case *ast.CreateTableStmt:
		if n == nil {
			return info
		}
		info.Kind = WalkThroughStatementCreateTable
		info.IfNotExists = n.IfNotExists
		info.IsCTAS = n.Select != nil
		if n.Table != nil {
			info.TableRefs = []TableRef{toRef(n.Table)}
		}
	case *ast.AlterTableStmt:
		if n == nil {
			return info
		}
		info.Kind = WalkThroughStatementTableRefCheck
		if n.Table != nil {
			info.TableRefs = []TableRef{toRef(n.Table)}
		}
		for _, cmd := range n.Commands {
			if cmd != nil && cmd.Type == ast.ATRenameTable && n.Table != nil && cmd.NewTable != nil {
				info.RenamePairs = append(info.RenamePairs, RenamePair{
					Old: toRef(n.Table),
					New: toRef(cmd.NewTable),
				})
			}
		}
	case *ast.DropTableStmt:
		if n == nil {
			return info
		}
		info.Kind = WalkThroughStatementDropTable
		info.TableRefs = toRefs(n.Tables)
	case *ast.CreateIndexStmt:
		if n == nil {
			return info
		}
		info.Kind = WalkThroughStatementTableRefCheck
		if n.Table != nil {
			info.TableRefs = []TableRef{toRef(n.Table)}
		}
	case *ast.DropIndexStmt:
		if n == nil {
			return info
		}
		info.Kind = WalkThroughStatementTableRefCheck
		if n.Table != nil {
			info.TableRefs = []TableRef{toRef(n.Table)}
		}
	case *ast.TruncateStmt:
		if n == nil {
			return info
		}
		info.Kind = WalkThroughStatementTableRefCheck
		info.TableRefs = toRefs(n.Tables)
	case *ast.RenameTableStmt:
		if n == nil {
			return info
		}
		info.Kind = WalkThroughStatementRenameTable
		for _, pair := range n.Pairs {
			if pair == nil {
				continue
			}
			oldRef := toRef(pair.Old)
			if pair.Old != nil {
				info.TableRefs = append(info.TableRefs, oldRef)
			}
			if pair.Old != nil && pair.New != nil {
				info.RenamePairs = append(info.RenamePairs, RenamePair{
					Old: oldRef,
					New: toRef(pair.New),
				})
			}
		}
	case *ast.CreateViewStmt:
		if n == nil {
			return info
		}
		info.Kind = WalkThroughStatementTableRefCheck
		if n.Name != nil {
			info.TableRefs = []TableRef{toRef(n.Name)}
		}
	case *ast.CreateSequenceStmt:
		if n == nil {
			return info
		}
		info.Kind = WalkThroughStatementTableRefCheck
		if n.Name != nil {
			info.TableRefs = []TableRef{toRef(n.Name)}
		}
	case *ast.AlterSequenceStmt:
		if n == nil {
			return info
		}
		info.Kind = WalkThroughStatementTableRefCheck
		if n.Name != nil {
			info.TableRefs = []TableRef{toRef(n.Name)}
		}
	case *ast.DropSequenceStmt:
		if n == nil {
			return info
		}
		info.Kind = WalkThroughStatementTableRefCheck
		info.TableRefs = toRefs(n.Sequences)
	default:
	}
	return info
}

var (
	ctasTokCreate    = parser.NewLexer("CREATE").NextToken().Type
	ctasTokGlobal    = parser.NewLexer("GLOBAL").NextToken().Type
	ctasTokTemporary = parser.NewLexer("TEMPORARY").NextToken().Type
	ctasTokTable     = parser.NewLexer("TABLE").NextToken().Type
	ctasTokSelect    = parser.NewLexer("SELECT").NextToken().Type
	ctasTokValues    = parser.NewLexer("VALUES").NextToken().Type
	ctasTokWith      = parser.NewLexer("WITH").NextToken().Type
)

// IsCreateTableAs reports whether statement is a CREATE [[GLOBAL] TEMPORARY]
// TABLE ... query_expression (SELECT, TABLE, VALUES, or parenthesized query)
// statement by scanning its TiDB token stream. It provides a lexer-backed
// fallback for CTAS forms that do not produce a CreateTableStmt AST.
func IsCreateTableAs(statement string) bool {
	lex := parser.NewLexer(statement)
	if lex.NextToken().Type != ctasTokCreate {
		return false
	}
	tok := lex.NextToken()
	if tok.Type == ctasTokGlobal {
		if lex.NextToken().Type != ctasTokTemporary {
			return false
		}
		tok = lex.NextToken()
	} else if tok.Type == ctasTokTemporary {
		tok = lex.NextToken()
	}
	if tok.Type != ctasTokTable {
		return false
	}
	parenDepth := 0
	atParenStart := false
	for {
		tok = lex.NextToken()
		switch tok.Type {
		case 0, ';':
			return false
		case '(':
			if parenDepth == 0 {
				atParenStart = true
			}
			parenDepth++
		case ')':
			if parenDepth > 0 {
				parenDepth--
			}
			atParenStart = false
		case ctasTokSelect:
			return true
		case ctasTokTable, ctasTokValues:
			if parenDepth == 0 || atParenStart {
				return true
			}
			atParenStart = false
		case ctasTokWith:
			if atParenStart {
				return true
			}
			atParenStart = false
		default:
			atParenStart = false
		}
	}
}

var _ analysis.WalkThrougher = Engine

var walkThrough = walkThroughSimulation{
	newCatalog: func() simulationCatalog { return walkThroughCatalog{catalog.New()} },
}

// WalkThrough runs the statements on a catalog loaded with the database's
// schema, after the checks walkThroughSimulation.walkThrough documents.
func (engine) WalkThrough(ctx context.Context, request analysis.WalkThroughRequest, statements []analysis.ParsedStatement) analysis.WalkThroughResult {
	return walkThrough.walkThrough(ctx, request, statements)
}

// walkThroughScript joins the texts of the TiDB statements, each ended by one
// ";", and returns the index of the statement each executed one came from.
func walkThroughScript(statements []analysis.ParsedStatement) (string, []int) {
	var b strings.Builder
	indexes := make([]int, 0, len(statements))
	for i, statement := range statements {
		text := strings.TrimSpace(statement.Text)
		if _, ok := statement.Node.(ast.Node); !ok || text == "" {
			continue
		}
		b.WriteString(strings.TrimRight(text, ";"))
		b.WriteString(";\n")
		indexes = append(indexes, i)
	}
	return b.String(), indexes
}

// walkThroughSimulation runs a walk-through on the catalog newCatalog returns.
type walkThroughSimulation struct {
	newCatalog func() simulationCatalog
}

// simulationCatalog is the catalog a walk-through runs on.
type simulationCatalog interface {
	Load(ctx context.Context, database *metadata.DatabaseSchemaMetadata) error
	// Run executes a script, continuing past a statement that fails.
	Run(script string) ([]catalogResult, error)
	DatabaseMetadata(database string) *metadata.DatabaseSchemaMetadata
}

// catalogResult is the outcome of one statement a catalog ran.
type catalogResult struct {
	// Index is the statement's index in the script.
	Index int
	// Line is the 1-based line the statement starts on.
	Line  int
	Error error
}

// orderedFinding is a finding with the statement index it sorts by, -1 when
// it has none.
type orderedFinding struct {
	order   int
	finding *analysis.WalkThroughFinding
}

// beforeOrSame reports whether f wins over g: the earlier statement, then the
// error over the warning, then f. A finding with no statement index sorts last.
func (f orderedFinding) beforeOrSame(g orderedFinding) bool {
	if f.finding == nil {
		return false
	}
	if g.finding == nil {
		return true
	}
	if f.order < 0 || g.order < 0 {
		return f.order >= 0 || g.order < 0
	}
	if f.order != g.order {
		return f.order < g.order
	}
	if f.finding.Error != g.finding.Error {
		return f.finding.Error
	}
	return true
}

// walkThrough prechecks what the catalog would accept silently, then runs the
// TiDB statements on a catalog loaded with the database's schema. A catalog
// failure is placed at its statement.
func (w walkThroughSimulation) walkThrough(ctx context.Context, request analysis.WalkThroughRequest, statements []analysis.ParsedStatement) analysis.WalkThroughResult {
	script, execStatements := walkThroughScript(statements)
	if strings.TrimSpace(script) == "" {
		return analysis.WalkThroughResult{}
	}
	db := walkThroughDatabase{request.Database}
	infos := make([]*WalkThroughStatement, len(statements))
	for i, statement := range statements {
		if n, ok := statement.Node.(ast.Node); ok {
			info := ClassifyWalkThroughStatement(n)
			info.Source = strings.TrimSpace(statement.Text)
			infos[i] = &info
		}
	}

	precheck := db.precheck(infos)

	c := w.newCatalog()
	setup := "SET foreign_key_checks = 0;"
	for _, target := range db.renameTargetDatabases(infos) {
		setup += fmt.Sprintf("\nCREATE DATABASE IF NOT EXISTS `%s`;", strings.ReplaceAll(target, "`", "``"))
	}
	if _, err := c.Run(setup); err != nil {
		return walkThroughFailure("Failed to initialize catalog", err)
	}
	if err := c.Load(ctx, db.Metadata); err != nil {
		return walkThroughFailure("Failed to load schema", err)
	}

	results, err := c.Run(script)
	var failure orderedFinding
	if err != nil {
		failure = db.catalogFailure(-1, -1, err)
	}
	for _, r := range results {
		if r.Error == nil {
			continue
		}
		statement := -1
		if r.Index >= 0 && r.Index < len(execStatements) {
			statement = execStatements[r.Index]
		}
		failure = db.catalogFailure(r.Index, statement, r.Error)
		break
	}
	if precheck.beforeOrSame(failure) {
		return analysis.WalkThroughResult{Finding: precheck.finding}
	}
	if failure.finding != nil {
		return analysis.WalkThroughResult{Finding: failure.finding}
	}
	return analysis.WalkThroughResult{Database: &analysis.Database{
		Name:                db.Name,
		Metadata:            c.DatabaseMetadata(db.Name),
		ObjectCaseSensitive: db.ObjectCaseSensitive,
	}}
}

func walkThroughFailure(title string, err error) analysis.WalkThroughResult {
	return analysis.WalkThroughResult{Finding: &analysis.WalkThroughFinding{
		Code:      analysis.WalkThroughDDLSimulationFailed,
		Error:     true,
		Title:     title,
		Content:   err.Error(),
		Statement: -1,
	}}
}

func walkThroughWarning(code analysis.WalkThroughCode, content string) *analysis.WalkThroughFinding {
	return &analysis.WalkThroughFinding{Code: code, Title: content, Content: content, Statement: -1}
}

// walkThroughDatabase is the reviewed database of a walk-through.
type walkThroughDatabase struct{ *analysis.Database }

func (db walkThroughDatabase) isCurrent(database string) bool {
	if !db.ObjectCaseSensitive {
		return strings.EqualFold(db.Name, database)
	}
	return db.Name == database
}

// inCurrent reports whether table names a table of the reviewed database.
func (db walkThroughDatabase) inCurrent(table TableRef) bool {
	return table.Name != "" && (table.Schema == "" || db.isCurrent(table.Schema))
}

func (db walkThroughDatabase) tableKey(name string) string {
	if !db.ObjectCaseSensitive {
		return strings.ToLower(name)
	}
	return name
}

func (db walkThroughDatabase) tableExists(table TableRef) bool {
	return db.inCurrent(table) && db.Lookup(false).Schema("").Table(table.Name) != nil
}

// renameTargetDatabases lists, once each, the other databases that a rename of
// a table of the reviewed database moves it into.
func (db walkThroughDatabase) renameTargetDatabases(infos []*WalkThroughStatement) []string {
	seen := make(map[string]bool)
	var targets []string
	for _, info := range infos {
		if info == nil {
			continue
		}
		for _, pair := range info.RenamePairs {
			if pair.Old.Schema != "" && !db.isCurrent(pair.Old.Schema) {
				continue
			}
			if pair.New.Schema == "" || db.isCurrent(pair.New.Schema) || seen[pair.New.Schema] {
				continue
			}
			seen[pair.New.Schema] = true
			targets = append(targets, pair.New.Schema)
		}
	}
	return targets
}

// precheck reports the first statement the catalog would accept silently but
// a review warns on: a reference to another database, a dropped database, or a
// CREATE TABLE ... AS SELECT. A CREATE TABLE IF NOT EXISTS ... AS of a table
// an earlier statement created is not one.
func (db walkThroughDatabase) precheck(infos []*WalkThroughStatement) orderedFinding {
	created := make(map[string]bool)
	for i, info := range infos {
		if info == nil {
			continue
		}
		if finding := db.precheckStatement(*info, created); finding != nil {
			finding.Statement = i
			return orderedFinding{order: i, finding: finding}
		}
		switch info.Kind {
		case WalkThroughStatementCreateTable:
			if len(info.TableRefs) > 0 && db.inCurrent(info.TableRefs[0]) {
				created[db.tableKey(info.TableRefs[0].Name)] = true
			}
		case WalkThroughStatementDropTable:
			for _, t := range info.TableRefs {
				if db.inCurrent(t) {
					delete(created, db.tableKey(t.Name))
				}
			}
		default:
		}
	}
	return orderedFinding{}
}

func (db walkThroughDatabase) precheckStatement(info WalkThroughStatement, created map[string]bool) *analysis.WalkThroughFinding {
	switch info.Kind {
	case WalkThroughStatementCreateDatabase, WalkThroughStatementAlterDatabase:
		if info.Database != "" && !db.isCurrent(info.Database) {
			return db.notCurrent(info.Database)
		}
	case WalkThroughStatementDropDatabase:
		if info.Database != "" && !db.isCurrent(info.Database) {
			return db.notCurrent(info.Database)
		}
		if info.Database != "" {
			return walkThroughWarning(analysis.WalkThroughDatabaseIsDeleted, fmt.Sprintf("Database `%s` is deleted", info.Database))
		}
	case WalkThroughStatementCreateTable:
		if len(info.TableRefs) > 0 {
			table := info.TableRefs[0]
			if table.Schema != "" && !db.isCurrent(table.Schema) {
				return db.notCurrent(table.Schema)
			}
			if info.IfNotExists && (db.tableExists(table) || (db.inCurrent(table) && created[db.tableKey(table.Name)])) {
				return nil
			}
		}
		if info.IsCTAS {
			return walkThroughWarning(analysis.WalkThroughCreateTableAs, fmt.Sprintf("CREATE TABLE AS statement is used in \"%s\"", info.Source))
		}
	case WalkThroughStatementDropTable, WalkThroughStatementTableRefCheck, WalkThroughStatementRenameTable:
		for _, ref := range info.TableRefs {
			if ref.Schema != "" && !db.isCurrent(ref.Schema) {
				return db.notCurrent(ref.Schema)
			}
		}
	default:
	}
	return nil
}

func (db walkThroughDatabase) notCurrent(database string) *analysis.WalkThroughFinding {
	return walkThroughWarning(analysis.WalkThroughNotCurrentDatabase, fmt.Sprintf("Database `%s` is not the current database `%s`", database, db.Name))
}

// MySQL error numbers the walk-through maps to a code.
const (
	errUnknownDatabase          = 1049
	errDupTable                 = 1050
	errUnknownTable             = 1051
	errNoSuchColumn             = 1054
	errDupColumn                = 1060
	errDupKeyName               = 1061
	errDupEntry                 = 1062
	errInvalidDefault           = 1067
	errMultiplePriKey           = 1068
	errKeyColumnDoesNotExist    = 1072
	errIncorrectTableDefinition = 1075
	errCantDropKey              = 1091
	errBlobCantHaveDefault      = 1101
	errNoSuchTable              = 1146
	errInvalidOnUpdate          = 1294
	errDupIndex                 = 1831
)

// catalogFailure is the error finding for a statement the catalog refused,
// sorting by order.
func (db walkThroughDatabase) catalogFailure(order, statement int, err error) orderedFinding {
	code, content := analysis.WalkThroughDDLSimulationFailed, err.Error()
	if number, message, ok := catalogErrorNumber(err); ok {
		code, content = db.mapErrorNumber(number, message)
	}
	return orderedFinding{order: order, finding: &analysis.WalkThroughFinding{
		Code:      code,
		Error:     true,
		Title:     content,
		Content:   content,
		Statement: statement,
	}}
}

// mapErrorNumber words a catalog error as TiDB does.
func (db walkThroughDatabase) mapErrorNumber(number int, message string) (analysis.WalkThroughCode, string) {
	name := quotedName(message)
	switch number {
	case errUnknownDatabase:
		return analysis.WalkThroughNotCurrentDatabase, fmt.Sprintf("Database `%s` is not the current database `%s`", name, db.Name)
	case errDupTable:
		return analysis.WalkThroughTableExists, fmt.Sprintf("Table `%s` already exists", unqualifiedName(name))
	case errUnknownTable, errNoSuchTable:
		return analysis.WalkThroughTableNotExists, fmt.Sprintf("Table `%s` does not exist", unqualifiedName(name))
	case errDupColumn:
		return analysis.WalkThroughColumnExists, fmt.Sprintf("Column `%s` already exists", unqualifiedName(name))
	case errNoSuchColumn:
		return analysis.WalkThroughColumnNotExists, fmt.Sprintf("Column `%s` does not exist", unqualifiedName(name))
	case errKeyColumnDoesNotExist:
		return analysis.WalkThroughColumnNotExists, fmt.Sprintf("Column `%s` does not exist", strings.TrimPrefix(message, "column does not exist: "))
	case errInvalidDefault:
		return analysis.WalkThroughInvalidColumnDefault, fmt.Sprintf("Invalid default value for column `%s`", unqualifiedName(name))
	case errBlobCantHaveDefault:
		return analysis.WalkThroughInvalidColumnDefault, fmt.Sprintf("BLOB, TEXT or JSON column `%s` can't have a default value", unqualifiedName(name))
	case errDupKeyName, errDupIndex, errDupEntry:
		return analysis.WalkThroughIndexExists, fmt.Sprintf("Index `%s` already exists", unqualifiedName(name))
	case errMultiplePriKey:
		return analysis.WalkThroughPrimaryKeyExists, "Multiple primary key defined"
	case errCantDropKey:
		if strings.HasPrefix(message, "Can't DROP") {
			return analysis.WalkThroughColumnNotExists, fmt.Sprintf("Column `%s` does not exist", cantDropName(message))
		}
		return analysis.WalkThroughIndexNotExists, fmt.Sprintf("Index `%s` does not exist", strings.TrimSuffix(strings.TrimPrefix(message, "index "), " doesn't exist"))
	case errIncorrectTableDefinition:
		return analysis.WalkThroughAutoIncrementExists, "There can be only one auto column and it must be defined as a key"
	case errInvalidOnUpdate:
		return analysis.WalkThroughOnUpdateColumnNotDatetimeOrTimestamp, fmt.Sprintf("Column `%s` use ON UPDATE but is not DATETIME or TIMESTAMP", unqualifiedName(name))
	default:
	}
	return analysis.WalkThroughDDLSimulationFailed, message
}

// quotedName returns the first '...' quoted text of a message, or the message.
func quotedName(message string) string {
	start := strings.Index(message, "'")
	if start < 0 {
		return message
	}
	end := strings.Index(message[start+1:], "'")
	if end < 0 {
		return message[start+1:]
	}
	return message[start+1 : start+1+end]
}

func unqualifiedName(name string) string {
	if i := strings.LastIndex(name, "."); i >= 0 {
		return name[i+1:]
	}
	return name
}

// cantDropName extracts <col> from "Can't DROP '<col>'; check that ...".
func cantDropName(message string) string {
	rest, ok := strings.CutPrefix(message, "Can't DROP '")
	if !ok {
		return message
	}
	if i := strings.IndexByte(rest, '\''); i >= 0 {
		return rest[:i]
	}
	return rest
}

type walkThroughCatalog struct{ *catalog.Catalog }

func (c walkThroughCatalog) Load(ctx context.Context, database *metadata.DatabaseSchemaMetadata) error {
	_, err := c.LoadMetadata(ctx, database)
	return err
}

func (c walkThroughCatalog) Run(script string) ([]catalogResult, error) {
	results, err := c.Exec(script, &catalog.ExecOptions{ContinueOnError: true})
	if err != nil {
		return nil, err
	}
	out := make([]catalogResult, len(results))
	for i, r := range results {
		out[i] = catalogResult{Index: r.Index, Line: r.Line, Error: r.Error}
	}
	return out, nil
}

func catalogErrorNumber(err error) (int, string, bool) {
	var catalogErr *catalog.Error
	if !errors.As(err, &catalogErr) {
		return 0, "", false
	}
	return catalogErr.Code, catalogErr.Message, true
}
