package parser

import (
	"strings"

	"github.com/bytebase/omni/snowflake/ast"
)

// ---------------------------------------------------------------------------
// Utility / introspection — SHOW + DESCRIBE / DESC (T6.3)
// ---------------------------------------------------------------------------
//
// show_classes.go lists the classes SHOW reads and what each takes.

// ---------------------------------------------------------------------------
// SHOW
// ---------------------------------------------------------------------------

// parseShowStmt parses a SHOW statement:
//
//	SHOW [ AS RESOURCE ] [ TERSE | FULL ] <class> [ HISTORY ] [ LIKE '<pat>' ] [ OF TYPE <type> [ , ... ] ]
//	     [ IN <scope> ] [ STARTS WITH '<s>' ] [ ROOT ONLY ] [ LIMIT <n> [ FROM '<s>' ] ]
//	     [ <filter> = <value> ... ] [ WITH PRIVILEGES <priv> [ , ... ] ] [ ->> <query> ]
//	SHOW [ TERSE | FULL ] [ CALLER ] GRANTS [ ON <target> | TO <grantee> | OF <grantee> ]
//	SHOW [ TERSE | FULL ] FUTURE GRANTS IN { DATABASE <db> | SCHEMA <schema> }
//
// The SHOW keyword has NOT yet been consumed when this function is called.
func (p *Parser) parseShowStmt() (ast.Node, error) {
	stmt := &ast.ShowStmt{Loc: ast.Loc{Start: p.advance().Loc.Start}}

	// The clauses read, to hold against what the class takes in its scope.
	type use struct {
		clause showClauses
		loc    ast.Loc
	}
	var used []use
	read := func(clause showClauses, words ...string) bool {
		loc := p.cur.Loc
		if !p.acceptWords(words...) {
			return false
		}
		used = append(used, use{clause, loc})
		return true
	}

	stmt.AsResource = read(showTerse, "AS", "RESOURCE")
	switch {
	case read(showTerse, "TERSE"):
		stmt.Terse = true
	case read(showTerse, "FULL"):
		stmt.Full = true
	}
	if grants, err := p.parseShowGrants(stmt); grants {
		return stmt, err
	}
	class, err := p.parseShowClass(stmt)
	if err != nil {
		return nil, err
	}

	if read(showHistory, "HISTORY") {
		stmt.History = true
	} else if read(showInstances, "INSTANCES") {
		stmt.ObjectClass += " INSTANCES"
	}
	if read(showLike, "LIKE") {
		pat, err := p.expect(tokString)
		if err != nil {
			return nil, err
		}
		stmt.Like, stmt.HasLike = pat.Str, true
	}
	if read(showOfType, "OF", "TYPE") {
		if stmt.OfTypes, err = p.parseShowTypes(); err != nil {
			return nil, err
		}
	}

	if err := p.parseShowQualifier(stmt); err != nil {
		return nil, err
	}
	allowed := class.clauses
	switch {
	case stmt.Qualifier != "" || stmt.Scope != ast.ShowScopeNone:
	case p.curIs(kwIN), p.curIs(kwFOR), p.curIs(kwON) && class.clauses&(showOn|showAttached) != 0:
		if allowed, err = p.parseShowScope(stmt, class); err != nil {
			return nil, err
		}
		if err := p.parseShowQualifier(stmt); err != nil {
			return nil, err
		}
	case class.clauses&showBare == 0:
		return nil, p.syntaxErrorAtCur()
	}

	if read(showStarts, "STARTS", "WITH") {
		s, err := p.expect(tokString)
		if err != nil {
			return nil, err
		}
		stmt.StartsWith, stmt.HasStarts = s.Str, true
	}
	// https://docs.snowflake.com/en/sql-reference/sql/show-tasks
	if stmt.ObjectClass == "TASKS" && p.acceptWords("ROOT", "ONLY") {
		stmt.RootOnly = true
	}
	if read(showLimit, "LIMIT") {
		if err := p.parseShowRows(stmt); err != nil {
			return nil, err
		}
		if read(showFrom, "FROM") {
			from, err := p.expect(tokString)
			if err != nil {
				return nil, err
			}
			stmt.LimitFrom = from.Str
		}
	}
	// IS_IMPORTED = TRUE and so on
	// (https://docs.snowflake.com/en/sql-reference/sql/show-available-listings);
	// the server reads any property there.
	if class.clauses&showFilters != 0 {
		if stmt.Options, err = p.parseProperties(); err != nil {
			return nil, err
		}
	}
	if read(showPrivileges, "WITH", "PRIVILEGES") {
		if stmt.Privileges, err = p.parseShowPrivilegeList(); err != nil {
			return nil, err
		}
	}

	for _, u := range used {
		if u.clause&^allowed != 0 {
			return nil, &ParseError{
				Position: u.loc.Start, End: u.loc.End,
				Message: "syntax error: SHOW " + stmt.ObjectClass + " takes no " + strings.ToUpper(p.srcSlice(u.loc.Start, u.loc.End)) + " here",
			}
		}
	}
	return stmt, p.finishShow(stmt)
}

// finishShow reads the query a SHOW may be piped to, and ends the statement.
func (p *Parser) finishShow(stmt *ast.ShowStmt) error {
	if err := p.parseShowPipe(stmt); err != nil {
		return err
	}
	stmt.Loc.End = p.prev.Loc.End
	return nil
}

// parseShowTypes parses SHOW SERVICES' OF TYPE <workload_type> [ , ... ].
// https://docs.snowflake.com/en/sql-reference/sql/show-services
func (p *Parser) parseShowTypes() ([]ast.Ident, error) {
	var types []ast.Ident
	for {
		id, err := p.parseIdent()
		if err != nil {
			return nil, err
		}
		types = append(types, id)
		if !p.curIs(',') {
			return types, nil
		}
		p.advance() // consume ','
	}
}

// parseShowPrivilegeList parses the WITH PRIVILEGES <priv> [, ...] list.
func (p *Parser) parseShowPrivilegeList() ([]*ast.Privilege, error) {
	var privs []*ast.Privilege
	for {
		start := p.cur.Loc.Start
		name, err := p.parsePrivilege(func() bool {
			return p.curIs(',') || p.curIs(tokFlow) || p.curIs(tokEOF) || p.curIs(';')
		})
		if err != nil {
			return nil, err
		}
		privs = append(privs, &ast.Privilege{Name: name, Loc: ast.Loc{Start: start, End: p.prev.Loc.End}})
		if !p.curIs(',') {
			return privs, nil
		}
		p.advance() // consume ','
	}
}

// parseShowPipe parses an optional trailing result pipe: ->> <query>. The piped
// statement is parsed as a full top-level statement (typically a SELECT).
func (p *Parser) parseShowPipe(stmt *ast.ShowStmt) error {
	if !p.curIs(tokFlow) {
		return nil
	}
	p.advance() // consume ->>
	node, err := p.parseStmt()
	if err != nil {
		return err
	}
	stmt.Pipe = node
	return nil
}

// ---------------------------------------------------------------------------
// SHOW GRANTS
// ---------------------------------------------------------------------------

// parseShowGrants parses SHOW [ CALLER | FUTURE ] GRANTS from there on, and
// reports whether cur was at one.
func (p *Parser) parseShowGrants(stmt *ast.ShowStmt) (bool, error) {
	var err error
	switch {
	case p.acceptWords("GRANTS"):
		err = p.parseShowGrantsOpts(stmt)
	case p.acceptWords("CALLER", "GRANTS"):
		stmt.Caller = true
		err = p.parseShowGrantsOpts(stmt)
	case p.acceptWords("FUTURE", "GRANTS"):
		stmt.IsGrants, stmt.Future = true, true
		err = p.parseShowFutureGrants(stmt)
	default:
		return false, nil
	}
	if err != nil {
		return true, err
	}
	if err := p.parseShowLimit(stmt); err != nil {
		return true, err
	}
	return true, p.finishShow(stmt)
}

// parseShowGrantsOpts parses the optional tail of SHOW [ CALLER ] GRANTS:
//
//	ON ACCOUNT
//	ON [ <object_type> ] <name>
//	TO <grantee>
//	OF { ROLE | DATABASE ROLE | APPLICATION ROLE | SHARE | <class> ROLE } <name>
//
// https://docs.snowflake.com/en/sql-reference/sql/show-grants
// https://docs.snowflake.com/en/sql-reference/sql/show-caller-grants
//
// On entry GRANTS has already been consumed. stmt.IsGrants is set here.
func (p *Parser) parseShowGrantsOpts(stmt *ast.ShowStmt) error {
	stmt.IsGrants = true

	var err error
	switch {
	case p.curIs(kwON):
		p.advance() // consume ON
		stmt.GrantsOn, err = p.parseShowGrantsTarget()
		return err
	case p.curIs(kwTO):
		p.advance() // consume TO
		// The page's INCLUDE HIERARCHY forms name ROLE, DATABASE ROLE or
		// USER, so a bare role name takes no clause.
		explicit := p.curIs(kwROLE) || p.curIs(kwDATABASE) || p.curIs(kwUSER)
		if stmt.GrantsTo, err = p.parseGrantee(); err != nil {
			return err
		}
		if explicit {
			p.parseShowGrantsIncludeHierarchy(stmt)
		}
		return p.parseShowGrantsToShareIn(stmt)
	case p.curIs(kwOF):
		p.advance() // consume OF
		if stmt.GrantsTo, err = p.parseGrantee(); err != nil {
			return err
		}
		switch g := stmt.GrantsTo; g.Kind {
		case ast.GranteeUser, ast.GranteeApplication, ast.GranteeDatabase:
			return &ParseError{
				Position: g.Loc.Start, End: g.Loc.End,
				Message: "syntax error: " + g.Kind.String() + " is granted to no one",
			}
		}
		return nil
	case p.curIs(kwIN) && !stmt.Caller:
		// https://docs.snowflake.com/en/sql-reference/sql/show-grants-in-dcm-project
		if err := p.expectWords("IN", "DCM", "PROJECT"); err != nil {
			return err
		}
		return p.parseShowScopeName(stmt, "DCM PROJECT")
	}
	// Bare SHOW GRANTS — no options.
	return nil
}

// parseShowGrantsTarget reads what follows SHOW GRANTS ON: ACCOUNT, or an object.
// No class's name is a type here, and a name alone is a table's.
func (p *Parser) parseShowGrantsTarget() (*ast.GrantTarget, error) {
	start := p.cur.Loc
	if p.curIs(kwACCOUNT) && !p.nameFollows("ACCOUNT") {
		p.advance() // consume ACCOUNT
		return &ast.GrantTarget{Kind: ast.GrantTargetAccount, Loc: start}, nil
	}
	objectType, name, err := p.parseTypedName(false, objectTypes, shownObjectTypes)
	if err != nil {
		return nil, err
	}
	if objectType == "" && !name.Name.Quoted && name.Schema.IsEmpty() {
		switch name.Normalize() {
		case "SCHEMA", "DATABASE", "VIEW":
			return nil, p.syntaxErrorAtCur()
		}
	}
	return p.finishTargetObject(objectType, name, start)
}

// parseShowFutureGrants parses the tail of SHOW FUTURE GRANTS:
//
//	IN { DATABASE <db> | SCHEMA <schema> }
//	TO { ROLE <name> | DATABASE ROLE <name> }
//
// On entry FUTURE GRANTS has been consumed. The IN container is modeled as a
// GrantTarget of kind GrantTargetAllIn (the future-grants scope is a
// container); the TO grantee reuses the GRANT/REVOKE grantee grammar. Documented
// by Snowflake (the legacy grammar only had the IN forms).
func (p *Parser) parseShowFutureGrants(stmt *ast.ShowStmt) error {
	switch {
	case p.curIs(kwIN):
		p.advance() // consume IN
		// https://docs.snowflake.com/en/sql-reference/sql/show-grants-in-dcm-project
		if p.acceptWords("DCM", "PROJECT") {
			return p.parseShowScopeName(stmt, "DCM PROJECT")
		}
		target := &ast.GrantTarget{Kind: ast.GrantTargetAllIn}
		switch {
		case p.curIs(kwDATABASE):
			p.advance() // consume DATABASE
			target.Container = ast.GrantContainerDatabase
		case p.curIs(kwSCHEMA):
			p.advance() // consume SCHEMA
			target.Container = ast.GrantContainerSchema
		default:
			return p.syntaxErrorAtCur()
		}
		name, err := p.parseObjectName()
		if err != nil {
			return err
		}
		target.ContainerName = name
		target.Loc = name.Loc
		stmt.GrantsOn = target
		return nil

	case p.curIs(kwTO):
		p.advance() // consume TO
		if !p.nameFollows("ROLE") && !p.nameFollows("DATABASE", "ROLE") {
			return p.syntaxErrorAtCur()
		}
		grantee, err := p.parseGrantee()
		if err != nil {
			return err
		}
		stmt.GrantsTo = grantee
		p.parseShowGrantsIncludeHierarchy(stmt)
		return nil

	default:
		return p.syntaxErrorAtCur()
	}
}

// parseShowGrantsIncludeHierarchy reads the optional INCLUDE HIERARCHY of
// SHOW GRANTS and SHOW FUTURE GRANTS TO. The page writes it after a role, a
// database role or a user grantee and before LIMIT, and for a future grant
// only after a role or a database role; no other target or grantee takes it:
// https://docs.snowflake.com/en/sql-reference/sql/show-grants
func (p *Parser) parseShowGrantsIncludeHierarchy(stmt *ast.ShowStmt) {
	if stmt.GrantsTo == nil {
		return
	}
	switch stmt.GrantsTo.Kind {
	case ast.GranteeRole, ast.GranteeDatabaseRole:
	case ast.GranteeUser:
		if stmt.Future {
			return
		}
	default:
		return
	}
	if p.acceptWords("INCLUDE", "HIERARCHY") {
		stmt.IncludeHierarchy = true
	}
}

// parseShowLimit parses an optional trailing LIMIT <rows> clause on a SHOW
// GRANTS / SHOW FUTURE GRANTS statement. (Documented by Snowflake; absent from
// the legacy grammar's show_grants rule.) Reuses the ShowStmt.Limit fields.
func (p *Parser) parseShowLimit(stmt *ast.ShowStmt) error {
	if !p.curIs(kwLIMIT) {
		return nil
	}
	p.advance() // consume LIMIT
	return p.parseShowRows(stmt)
}

// parseShowRows parses the count of a SHOW's LIMIT, an integer or a bind.
func (p *Parser) parseShowRows(stmt *ast.ShowStmt) error {
	start := p.cur.Loc.Start
	if p.curIs(':') || p.curIs('?') {
		if _, err := p.parseBind(); err != nil {
			return err
		}
	} else if _, err := p.expect(tokInt); err != nil {
		return err
	}
	stmt.Limit = p.srcSlice(start, p.prev.Loc.End)
	stmt.HasLimit = true
	return nil
}

// ---------------------------------------------------------------------------
// DESCRIBE / DESC
// ---------------------------------------------------------------------------

// describeTypes are the types DESCRIBE reads, asked of an account. One without
// the feature refuses the JOIN POLICY and PRIVACY POLICY of the pages:
//
//	https://docs.snowflake.com/en/sql-reference/sql/desc
var describeTypes = phraseSet(`
	ACCOUNT, AGENT, AGENT TASK, AGGREGATION POLICY, AI GATEWAY, ALERT, API INTEGRATION,
	APPLICATION, APPLICATION PACKAGE, APPLICATION ROLE, APPLICATION SERVICE, ARTIFACT,
	ARTIFACT REPOSITORY, AUTHENTICATION POLICY, AVAILABLE LISTING,
	AVAILABLE ORGANIZATION PROFILE, BACKUP POLICY, BACKUP SET, CATALOG INTEGRATION, CLASS,
	CODE BUNDLE, COMMITTED TASK, COMPUTE POOL, CONFIGURATION, CONNECTION, CONTACT, CORTEX AGENT,
	CORTEX EXTENSION, CORTEX SEARCH SERVICE, DATA EXCHANGE, DATA MOVEMENT POLICY,
	DATA MOVEMENT RULE, DATABASE, DATABASE ROLE, DATASET, DBT PROJECT, DCM PROJECT, DEPLOYMENT,
	DIRECTORY TABLE, DYNAMIC TABLE, EVENT TABLE, EXPERIMENT, EXTERNAL ACCESS INTEGRATION,
	EXTERNAL AGENT, EXTERNAL CONSUMER, EXTERNAL TABLE, EXTERNAL VOLUME, FAILOVER GROUP,
	FEATURE POLICY, FILE FORMAT, FUNCTION, GATEWAY, GIT REPOSITORY, ICEBERG TABLE,
	IMAGE REPOSITORY, INGRESS POLICY, INSTANCE, INTEGRATION, INTERACTIVE TABLE, JOIN POLICY,
	LISTING, MAINTENANCE POLICY, MANAGED ACCOUNT, MASKING POLICY, MATERIALIZED TABLE,
	MATERIALIZED VIEW, MCP SERVER, MODEL, MODEL MONITOR, MULTI PARTY APPROVAL POLICY,
	NETWORK POLICY, NETWORK RULE, NOTEBOOK, NOTEBOOK PROJECT, NOTIFICATION INTEGRATION, OFFER,
	ONLINE FEATURE TABLE, OPENFLOW CONNECTOR, OPENFLOW DATA PLANE INTEGRATION,
	OPENFLOW DEPLOYMENT, OPENFLOW RUNTIME, ORGANIZATION, ORGANIZATION PROFILE, PACKAGES POLICY,
	PASSWORD POLICY, PIPE, POLARIS INTEGRATION, POSTGRES INSTANCE, PRIVACY POLICY, PROCEDURE,
	PROFILE, PROJECTION POLICY, PROVISIONED THROUGHPUT, REPLICATION GROUP, RESOURCE MONITOR,
	RESTRICTED SESSION SCOPE, ROLE, ROW ACCESS POLICY, RSS, SCHEMA, SECRET,
	SECURITY INTEGRATION, SEMANTIC VIEW, SEQUENCE, SERVER, SERVICE, SERVICE CLASS,
	SESSION POLICY, SHARE, SNAPSHOT, SNAPSHOT POLICY, SNAPSHOT SET, SPECIFICATION, STAGE,
	STORAGE INTEGRATION, STORAGE LIFECYCLE POLICY, STREAM, STREAMLIT, TABLE, TAG, TASK,
	TASK GRAPH, TEST TAG, TYPE, USER, VARIABLE, VIEW, VOLUME, WAREHOUSE, WORKSPACE
`)

// parseDescribeStmt parses a DESCRIBE or DESC statement:
//
//	{ DESCRIBE | DESC } [ AS RESOURCE ] <object_type> <name> [ ( <signature> ) ] [ <property> ... ]
//	{ DESCRIBE | DESC } { CONFIGURATION | SPECIFICATION } <name> [ IN APPLICATION <name> ]
//	{ DESCRIBE | DESC } SEARCH OPTIMIZATION ON <name>
//	{ DESCRIBE | DESC } RESULT { '<query_id>' | LAST_QUERY_ID() }
//	{ DESCRIBE | DESC } TRANSACTION [ <id> ]
//
// short reports whether the keyword was DESC (true) or DESCRIBE (false). The
// keyword has NOT yet been consumed when this function is called.
func (p *Parser) parseDescribeStmt(short bool) (ast.Node, error) {
	stmt := &ast.DescribeStmt{Short: short, Loc: ast.Loc{Start: p.advance().Loc.Start}}
	if err := p.parseDescribed(stmt); err != nil {
		return nil, err
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// parseDescribed parses what follows DESCRIBE.
func (p *Parser) parseDescribed(stmt *ast.DescribeStmt) error {
	var err error
	// https://docs.snowflake.com/en/sql-reference/sql/desc-agent
	stmt.AsResource = p.acceptWords("AS", "RESOURCE")
	switch {
	case stmt.AsResource:
	case p.acceptWords("RESULT"):
		stmt.ObjectType = "RESULT"
		stmt.Result, err = p.parseDescribeResult()
		return err
	case p.acceptWords("TRANSACTION"):
		stmt.ObjectType = "TRANSACTION"
		if p.curIs(tokInt) {
			stmt.Result, err = p.parsePrimaryExpr()
		}
		return err
	case p.acceptWords("SEARCH", "OPTIMIZATION"):
		stmt.ObjectType = "SEARCH OPTIMIZATION"
		if _, err := p.expect(kwON); err != nil {
			return err
		}
		if stmt.Name, err = p.parseObjectName(); err != nil {
			return err
		}
		stmt.Options, err = p.parseProperties()
		return err
	}

	stmt.ObjectType = p.acceptPhrase(p.startsName, describeTypes)
	if stmt.ObjectType == "" {
		// The name of a class, which has one part here.
		class, err := p.parseObjectSimpleName()
		if err != nil {
			return err
		}
		if class.Name.Quoted || !isClassName(class) {
			return &ParseError{
				Position: class.Loc.Start, End: class.Loc.End,
				Message: "syntax error: DESCRIBE " + strings.ToUpper(class.String()) + " names no object type",
			}
		}
		stmt.ObjectType = class.Normalize()
	}
	if stmt.Name, err = p.parseObjectName(); err != nil {
		return err
	}
	switch stmt.ObjectType {
	case "FUNCTION", "PROCEDURE":
		if p.curIs('(') {
			if stmt.Signature, err = p.parseSignature(); err != nil {
				return err
			}
		}
	case "CONFIGURATION", "SPECIFICATION":
		// https://docs.snowflake.com/en/sql-reference/sql/desc-configuration
		if p.acceptWords("IN", "APPLICATION") {
			stmt.Application, err = p.parseObjectName()
		}
		return err
	}
	// The pages write a table's and a stage's TYPE = <kw> and a listing's
	// REVISION = <kw>; the server reads any property on any object.
	stmt.Options, err = p.parseProperties()
	return err
}

// parseDescribeResult parses the query DESCRIBE RESULT names: its ID, a variable,
// or LAST_QUERY_ID().
func (p *Parser) parseDescribeResult() (ast.Node, error) {
	switch {
	case p.curIs(tokString), p.curIs(tokInt), p.curIs(tokVariable), p.curIs(':'), p.curIs('?'), p.startsName():
		return p.parsePrimaryExpr()
	}
	return nil, p.syntaxErrorAtCur()
}
