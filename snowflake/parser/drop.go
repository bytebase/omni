package parser

import (
	"math"
	"strings"

	"github.com/bytebase/omni/snowflake/ast"
)

// ---------------------------------------------------------------------------
// DROP and UNDROP
// ---------------------------------------------------------------------------
//
// The server reads DROP and UNDROP alike for nearly every kind of object,
// whatever the kind's own page writes:
//
//	DROP <kind> [ IF EXISTS ] <name> [ CASCADE | RESTRICT | FORCE | PURGE | NOPURGE ]
//	UNDROP <kind> <name> [ RENAME TO <new_name> ]

// dropKind is one kind of object DROP takes.
type dropKind struct {
	words []string // the kind's keywords, uppercased
	kind  ast.DropObjectKind
	// orName is as objectForm has it: DROP TASK graph.
	orName bool
	// strict is set where the server takes neither UNDROP nor an option after
	// DROP's name, and noIfExists where it takes no DROP ... IF EXISTS.
	strict, noIfExists bool
}

// dropKinds holds the kinds below and, from registerObject, the registered
// objects.
var dropKinds = []*dropKind{
	{words: []string{"TABLE"}, kind: ast.DropTable},
	{words: []string{"ICEBERG", "TABLE"}, kind: ast.DropTable},
	{words: []string{"DYNAMIC", "TABLE"}, kind: ast.DropDynamicTable},
	{words: []string{"EXTERNAL", "TABLE"}, kind: ast.DropExternalTable},
	{words: []string{"EVENT", "TABLE"}, kind: ast.DropObject},
	{words: []string{"INTERACTIVE", "TABLE"}, kind: ast.DropObject},
	{words: []string{"VIEW"}, kind: ast.DropView},
	{words: []string{"MATERIALIZED", "VIEW"}, kind: ast.DropMaterializedView},
	{words: []string{"SEMANTIC", "VIEW"}, kind: ast.DropObject},
	{words: []string{"DATABASE"}, kind: ast.DropObject}, // an ast.DropDatabaseStmt
	{words: []string{"SCHEMA"}, kind: ast.DropObject},   // an ast.DropSchemaStmt
	{words: []string{"DATASET"}, kind: ast.DropObject},
	{words: []string{"SEQUENCE"}, kind: ast.DropSequence},
	{words: []string{"STREAM"}, kind: ast.DropStream},
	{words: []string{"TASK"}, kind: ast.DropTask},
	{words: []string{"TASK", "GRAPH"}, kind: ast.DropObject, orName: true},
	{words: []string{"ALERT"}, kind: ast.DropAlert},
	{words: []string{"PIPE"}, kind: ast.DropPipe},
	{words: []string{"STAGE"}, kind: ast.DropStage},
	{words: []string{"FILE", "FORMAT"}, kind: ast.DropFileFormat},
	{words: []string{"FILE_FORMAT"}, kind: ast.DropFileFormat},
	{words: []string{"FUNCTION"}, kind: ast.DropFunction},
	{words: []string{"PROCEDURE"}, kind: ast.DropProcedure},
	{words: []string{"TAG"}, kind: ast.DropTag},
	{words: []string{"SECRET"}, kind: ast.DropObject},
	{words: []string{"GIT", "REPOSITORY"}, kind: ast.DropObject},
	{words: []string{"ROLE"}, kind: ast.DropRole},
	{words: []string{"DATABASE", "ROLE"}, kind: ast.DropObject},
	{words: []string{"USER"}, kind: ast.DropUser},
	{words: []string{"WAREHOUSE"}, kind: ast.DropWarehouse},
	{words: []string{"RESOURCE", "MONITOR"}, kind: ast.DropResourceMonitor},
	{words: []string{"SHARE"}, kind: ast.DropShare},
	{words: []string{"ACCOUNT"}, kind: ast.DropObject},
	{words: []string{"MANAGED", "ACCOUNT"}, kind: ast.DropManagedAccount},
	{words: []string{"CONNECTION"}, kind: ast.DropConnection},
	{words: []string{"FAILOVER", "GROUP"}, kind: ast.DropFailoverGroup},
	{words: []string{"REPLICATION", "GROUP"}, kind: ast.DropReplicationGroup},
	{words: []string{"EXTERNAL", "VOLUME"}, kind: ast.DropObject},
	{words: []string{"NETWORK", "RULE"}, kind: ast.DropNetworkRule},
	{words: []string{"NETWORK", "POLICY"}, kind: ast.DropNetworkPolicy},
	{words: []string{"MASKING", "POLICY"}, kind: ast.DropMaskingPolicy},
	{words: []string{"ROW", "ACCESS", "POLICY"}, kind: ast.DropRowAccessPolicy},
	{words: []string{"SESSION", "POLICY"}, kind: ast.DropSessionPolicy},
	{words: []string{"PASSWORD", "POLICY"}, kind: ast.DropObject},
	{words: []string{"AUTHENTICATION", "POLICY"}, kind: ast.DropObject},
	{words: []string{"AGGREGATION", "POLICY"}, kind: ast.DropObject},
	{words: []string{"PROJECTION", "POLICY"}, kind: ast.DropObject},
	{words: []string{"JOIN", "POLICY"}, kind: ast.DropObject},
	{words: []string{"PRIVACY", "POLICY"}, kind: ast.DropObject},
	{words: []string{"PACKAGES", "POLICY"}, kind: ast.DropObject},
	{words: []string{"FEATURE", "POLICY"}, kind: ast.DropObject},
	{words: []string{"MAINTENANCE", "POLICY"}, kind: ast.DropObject},
	{words: []string{"INGRESS", "POLICY"}, kind: ast.DropObject},
	{words: []string{"INTEGRATION"}, kind: ast.DropIntegration},
	{words: []string{"API", "INTEGRATION"}, kind: ast.DropIntegration},
	{words: []string{"CATALOG", "INTEGRATION"}, kind: ast.DropIntegration},
	{words: []string{"EXTERNAL", "ACCESS", "INTEGRATION"}, kind: ast.DropIntegration},
	{words: []string{"NOTIFICATION", "INTEGRATION"}, kind: ast.DropIntegration},
	{words: []string{"SECURITY", "INTEGRATION"}, kind: ast.DropIntegration},
	{words: []string{"STORAGE", "INTEGRATION"}, kind: ast.DropIntegration},
}

func (d *dropKind) object() string { return strings.Join(d.words, " ") }

// matchDropKind reports the kind of at most max keywords whose keywords start at
// cur, preferring the longest, or nil. It consumes nothing.
func (p *Parser) matchDropKind(max int) *dropKind {
	var best *dropKind
	for _, d := range dropKinds {
		if len(d.words) <= max && (best == nil || len(d.words) > len(best.words)) && p.atWords(d.words...) {
			best = d
		}
	}
	return best
}

// parseDropKind reads the object of a DROP or an UNDROP by read, which parses
// what follows it for a given kind.
func (p *Parser) parseDropKind(d *dropKind, start int, read func(d *dropKind, start int) (ast.Node, error)) (ast.Node, error) {
	if !d.orName {
		return read(d, start)
	}
	return p.parseEither(func() (ast.Node, error) {
		return read(d, start)
	}, func() (ast.Node, error) {
		return read(p.matchDropKind(len(d.words)-1), start)
	})
}

// parseDropStmt parses a DROP statement. cur is DROP.
func (p *Parser) parseDropStmt() (ast.Node, error) {
	start := p.advance().Loc.Start // consume DROP

	if p.curIs(kwINDEX) {
		p.advance() // consume INDEX
		return p.parseDropIndexStmt(start)
	}
	d := p.matchDropKind(math.MaxInt)
	if d == nil && p.startsClass() {
		return p.parseDropClassInstance(start)
	}
	if d == nil {
		return nil, p.syntaxErrorAtCur()
	}
	return p.parseDropKind(d, start, p.parseDropOf)
}

// parseDropOf parses what follows DROP, whose offset is start, for an object
// of kind d. cur is d's first keyword.
func (p *Parser) parseDropOf(d *dropKind, start int) (ast.Node, error) {
	kindStart := p.cur.Loc.Start
	for range d.words {
		p.advance()
	}
	stmt := &ast.DropStmt{Kind: d.kind, Iceberg: d.words[0] == "ICEBERG", Loc: ast.Loc{Start: start}}
	if d.kind == ast.DropObject {
		stmt.Object = d.object()
	}
	if !d.noIfExists {
		if err := p.parseIfExists(&stmt.IfExists); err != nil {
			return nil, err
		}
	}
	var err error
	if stmt.Name, err = p.parseObjectName(); err != nil {
		return nil, err
	}
	if d.kind == ast.DropFunction || d.kind == ast.DropProcedure {
		if p.curIs('(') {
			if stmt.ArgTypes, err = p.parseSignature(); err != nil {
				return nil, err
			}
			stmt.HasArgs = true
		}
	}
	switch {
	case d.strict:
	case p.acceptWords("CASCADE"):
		stmt.Cascade = true
	case p.acceptWords("RESTRICT"):
		stmt.Restrict = true
	case p.acceptWords("FORCE"):
		stmt.Force = true
	case p.acceptWords("PURGE"):
		stmt.Purge = true
	case p.acceptWords("NOPURGE"):
		stmt.NoPurge = true
	case stmt.Object == "ACCOUNT" && p.acceptWords("GRACE_PERIOD_IN_DAYS"):
		// https://docs.snowflake.com/en/sql-reference/sql/drop-account
		if _, err := p.expect('='); err != nil {
			return nil, err
		}
		tok, err := p.expect(tokInt)
		if err != nil {
			return nil, err
		}
		stmt.GracePeriodInDays = &ast.Literal{Kind: ast.LitInt, Value: tok.Str, Ival: tok.Ival, Loc: tok.Loc}
	}
	stmt.Loc.End = p.prev.Loc.End

	// Bytebase reports these two at the object keyword.
	switch stmt.Object {
	case "DATABASE":
		return &ast.DropDatabaseStmt{
			IfExists: stmt.IfExists, Name: stmt.Name, Cascade: stmt.Cascade, Restrict: stmt.Restrict,
			Force: stmt.Force, Purge: stmt.Purge, NoPurge: stmt.NoPurge, Loc: ast.Loc{Start: kindStart, End: stmt.Loc.End},
		}, nil
	case "SCHEMA":
		return &ast.DropSchemaStmt{
			IfExists: stmt.IfExists, Name: stmt.Name, Cascade: stmt.Cascade, Restrict: stmt.Restrict,
			Force: stmt.Force, Purge: stmt.Purge, NoPurge: stmt.NoPurge, Loc: ast.Loc{Start: kindStart, End: stmt.Loc.End},
		}, nil
	}
	return stmt, nil
}

// parseUndropStmt parses an UNDROP statement. cur is UNDROP.
func (p *Parser) parseUndropStmt() (ast.Node, error) {
	start := p.advance().Loc.Start // consume UNDROP

	d := p.matchDropKind(math.MaxInt)
	if d == nil || d.strict {
		return nil, p.syntaxErrorAtCur()
	}
	return p.parseDropKind(d, start, p.parseUndropOf)
}

// parseUndropOf parses what follows UNDROP, whose offset is start, for an
// object of kind d. cur is d's first keyword.
func (p *Parser) parseUndropOf(d *dropKind, start int) (ast.Node, error) {
	for range d.words {
		p.advance()
	}
	stmt := &ast.UndropStmt{Iceberg: d.words[0] == "ICEBERG", Loc: ast.Loc{Start: start}}
	switch d.kind {
	case ast.DropTable:
		stmt.Kind = ast.UndropTable
	case ast.DropDynamicTable:
		stmt.Kind = ast.UndropDynamicTable
	case ast.DropTag:
		stmt.Kind = ast.UndropTag
	default:
		stmt.Kind = ast.UndropObject
		stmt.Object = d.object()
	}
	var err error
	if stmt.Name, err = p.parseObjectName(); err != nil {
		return nil, err
	}
	if p.curIs(kwRENAME) && d.kind != ast.DropStage {
		if stmt.NewName, err = p.parseRenameTo(); err != nil {
			return nil, err
		}
	}
	stmt.Loc.End = p.prev.Loc.End

	switch stmt.Object {
	case "DATABASE":
		return &ast.UndropDatabaseStmt{Name: stmt.Name, NewName: stmt.NewName, Loc: stmt.Loc}, nil
	case "SCHEMA":
		return &ast.UndropSchemaStmt{Name: stmt.Name, NewName: stmt.NewName, Loc: stmt.Loc}, nil
	}
	return stmt, nil
}
