package parser

import (
	"strings"

	"github.com/bytebase/omni/snowflake/ast"
)

// ---------------------------------------------------------------------------
// Utility / introspection — SHOW + DESCRIBE / DESC (T6.3)
// ---------------------------------------------------------------------------
//
// Snowflake documents 50+ SHOW object classes and 30+ DESCRIBE object types and
// adds new ones over time. Rather than enumerate them (as the legacy ANTLR
// grammar does with ~68 show_* and ~32 describe_* rules), the object class/type
// is parsed as an open-ended uppercased token run. Structural keywords (TERSE,
// HISTORY, LIKE, IN, FOR, STARTS WITH, LIMIT, WITH, the ->> result pipe, and —
// for DESCRIBE — TYPE) anchor the grammar; the catalog/semantic layer, not the
// parser, validates that a class/type is real. New object classes therefore
// parse without code changes.

// ---------------------------------------------------------------------------
// SHOW
// ---------------------------------------------------------------------------

// parseShowStmt parses a SHOW statement:
//
//	SHOW [TERSE] <object_class> [HISTORY] [LIKE '<pat>']
//	     [IN <scope>] [STARTS WITH '<s>'] [LIMIT <n> [FROM '<s>']]
//	     [WITH PRIVILEGES <priv> [, ...]] [ ->> <query> ]
//	SHOW GRANTS [ON <target> | TO <grantee> | OF <grantee>]
//	SHOW FUTURE GRANTS IN { DATABASE <db> | SCHEMA <schema> }
//
// The SHOW keyword has NOT yet been consumed when this function is called.
func (p *Parser) parseShowStmt() (ast.Node, error) {
	showTok := p.advance() // consume SHOW
	start := showTok.Loc

	stmt := &ast.ShowStmt{Loc: ast.Loc{Start: start.Start}}

	// SHOW GRANTS ... and SHOW FUTURE GRANTS ... are handled specially.
	if p.atWords("CALLER", "GRANTS") {
		p.advance() // consume CALLER
		stmt.Caller = true
	}
	if p.curIs(kwGRANTS) {
		p.advance() // consume GRANTS
		if err := p.parseShowGrantsOpts(stmt); err != nil {
			return nil, err
		}
		if err := p.parseShowLimit(stmt); err != nil {
			return nil, err
		}
		if err := p.parseShowPipe(stmt); err != nil {
			return nil, err
		}
		stmt.Loc.End = p.prev.Loc.End
		return stmt, nil
	}
	if p.curIs(kwFUTURE) && p.nextIs(kwGRANTS) {
		p.advance() // consume FUTURE
		p.advance() // consume GRANTS
		stmt.IsGrants = true
		stmt.Future = true
		if err := p.parseShowFutureGrants(stmt); err != nil {
			return nil, err
		}
		if err := p.parseShowLimit(stmt); err != nil {
			return nil, err
		}
		if err := p.parseShowPipe(stmt); err != nil {
			return nil, err
		}
		stmt.Loc.End = p.prev.Loc.End
		return stmt, nil
	}

	// Optional TERSE.
	if p.curIs(kwTERSE) {
		p.advance()
		stmt.Terse = true
	}

	// Object class — an open-ended run of name words.
	class, err := p.parseShowObjectClass()
	if err != nil {
		return nil, err
	}
	stmt.ObjectClass = class

	// Optional HISTORY.
	if p.curIs(kwHISTORY) {
		p.advance()
		stmt.History = true
	}

	// Optional LIKE '<pat>'.
	if p.curIs(kwLIKE) {
		p.advance() // consume LIKE
		pat, err := p.expect(tokString)
		if err != nil {
			return nil, err
		}
		stmt.Like = pat.Str
		stmt.HasLike = true
	}

	// Optional IN/FOR <scope>, then the clause a class writes after it.
	bareScope := false
	if p.curIs(kwIN) || p.curIs(kwFOR) {
		afterIn := p.peekNext().Loc.Start
		if err := p.parseShowScope(stmt); err != nil {
			return nil, err
		}
		bareScope = stmt.Scope == ast.ShowScopeSchema && stmt.ScopeName != nil && stmt.ScopeName.Loc.Start == afterIn
	}
	if err := p.parseShowClassClause(stmt, bareScope); err != nil {
		return nil, err
	}

	// SHOW NODES IN COMPUTE POOL <name> [ LIKE '<pattern>' ] writes LIKE after
	// its scope (https://docs.snowflake.com/en/sql-reference/sql/show-nodes-compute-pool).
	if stmt.ObjectClass == "NODES" && !stmt.HasLike && p.curIs(kwLIKE) {
		p.advance() // consume LIKE
		pat, err := p.expect(tokString)
		if err != nil {
			return nil, err
		}
		stmt.Like = pat.Str
		stmt.HasLike = true
	}

	// Optional STARTS WITH '<s>'.
	if p.curIs(kwSTARTS) {
		p.advance() // consume STARTS
		if _, err := p.expect(kwWITH); err != nil {
			return nil, err
		}
		s, err := p.expect(tokString)
		if err != nil {
			return nil, err
		}
		stmt.StartsWith = s.Str
		stmt.HasStarts = true
	}

	// Optional LIMIT <n> [FROM '<s>'].
	if p.curIs(kwLIMIT) {
		p.advance() // consume LIMIT
		if err := p.parseShowRows(stmt); err != nil {
			return nil, err
		}
		if p.curIs(kwFROM) {
			p.advance() // consume FROM
			from, err := p.expect(tokString)
			if err != nil {
				return nil, err
			}
			stmt.LimitFrom = from.Str
		}
	}
	if err := p.parseShowOfType(stmt); err != nil {
		return nil, err
	}

	// Listings take filters, IS_IMPORTED = TRUE and so on
	// (https://docs.snowflake.com/en/sql-reference/sql/show-available-listings);
	// the server reads any property there.
	if stmt.ObjectClass == "LISTINGS" || stmt.ObjectClass == "AVAILABLE LISTINGS" {
		if stmt.Options, err = p.parseProperties(); err != nil {
			return nil, err
		}
	}

	// Optional WITH PRIVILEGES <priv> [, ...].
	if p.curIs(kwWITH) && p.nextIs(kwPRIVILEGES) {
		p.advance() // consume WITH
		p.advance() // consume PRIVILEGES
		privs, err := p.parseShowPrivilegeList()
		if err != nil {
			return nil, err
		}
		stmt.Privileges = privs
	}

	// Optional result pipe: ->> <query>.
	if err := p.parseShowPipe(stmt); err != nil {
		return nil, err
	}

	stmt.Loc.End = p.prev.Loc.End
	if err := checkShowProjectScope(stmt); err != nil {
		return nil, err
	}
	if err := checkShowConnectorOrRoutingScope(stmt); err != nil {
		return nil, err
	}
	return stmt, nil
}

// parseShowObjectClass parses the open-ended object-class word run after
// SHOW [TERSE]. It collects uppercased name words until a structural keyword
// (HISTORY, LIKE, IN, FOR, STARTS, LIMIT, WITH, the ->> pipe) or EOF. Requires
// at least one word.
func (p *Parser) parseShowObjectClass() (string, error) {
	if !p.startsShowClassWord() {
		return "", p.syntaxErrorAtCur()
	}
	var words []string
	for p.startsShowClassWord() {
		tok := p.advance()
		words = append(words, strings.ToUpper(tok.Str))
	}
	return strings.Join(words, " "), nil
}

// startsShowClassWord reports whether the current token continues the object
// class run — i.e. it is a name word and not one of the structural keywords that
// terminate the class.
func (p *Parser) startsShowClassWord() bool {
	switch {
	case p.curIs(kwHISTORY), p.curIs(kwLIKE), p.curIs(kwIN), p.curIs(kwFOR), p.curIs(kwSTARTS), p.curIs(kwLIMIT), p.curIs(kwWITH), p.curIs(kwOF), p.curIs(tokFlow), p.curIs(tokEOF):
		return false
	}
	if p.nextIs('=') {
		// A filter's name (SHOW AVAILABLE LISTINGS IS_IMPORTED = TRUE).
		return false
	}
	return p.isObjectTypeWord(p.cur.Type)
}

// parseShowScope parses the IN/FOR scope qualifier of a generic SHOW:
//
//	IN ACCOUNT
//	IN DATABASE [<name>]
//	IN SCHEMA [<name>]
//	IN TABLE [<name>] | IN VIEW [<name>]
//	{IN|FOR} { SESSION | USER [<name>] | WAREHOUSE [<name>] | TASK [<name>]
//	          | APPLICATION [<name>] | CONNECTION [<name>] }   (ShowScopeOther)
//	IN <schema-name>                 (bare name → schema scope)
//
// The IN/FOR keyword is the current token on entry. The SESSION/USER/WAREHOUSE/
// TASK/... scopes come from SHOW PARAMETERS and friends; they are captured as
// ShowScopeOther with the scope keyword in ScopeText (rather than mis-modeled as
// a bare schema name).
func (p *Parser) parseShowScope(stmt *ast.ShowStmt) error {
	p.advance() // consume IN/FOR

	if ok, err := p.parseShowOrganizationScope(stmt); ok {
		return err
	}
	if ok, err := p.parseShowClassScope(stmt); ok {
		return err
	}

	// SHOW BACKUPS IN BACKUP SET <name> and SHOW SNAPSHOTS IN SNAPSHOT SET
	// <name> (https://docs.snowflake.com/en/sql-reference/sql/show-backups-in-backup-set,
	// https://docs.snowflake.com/en/sql-reference/sql/show-snapshots-in-snapshot-set).
	if (stmt.ObjectClass == "BACKUPS" && p.atWords("BACKUP", "SET")) ||
		(stmt.ObjectClass == "SNAPSHOTS" && p.atWords("SNAPSHOT", "SET")) {
		stmt.Scope = ast.ShowScopeOther
		stmt.ScopeText = strings.ToUpper(p.advance().Str) + " SET"
		p.advance() // consume SET
		name, err := p.parseObjectName()
		if err != nil {
			return err
		}
		stmt.ScopeName = name
		return nil
	}

	// SHOW VERSIONS IN OPENFLOW CONNECTOR <name> and SHOW RULES IN EVENT
	// ROUTING TABLE ( <name> ) (openflow_connector.go).
	if ok, err := p.parseShowConnectorOrRoutingScope(stmt); ok {
		return err
	}

	// IN { MODEL | DATASET | EXPERIMENT | GATEWAY } <name> (model.go).
	if word := p.startsShowModelScope(); word != "" {
		return p.parseShowModelScope(stmt, word)
	}

	switch {
	case p.curIs(kwACCOUNT):
		p.advance()
		stmt.Scope = ast.ShowScopeAccount
		return nil
	case p.curIs(kwDATABASE):
		p.advance()
		stmt.Scope = ast.ShowScopeDatabase
		return p.parseOptionalScopeName(stmt)
	case p.curIs(kwSCHEMA):
		p.advance()
		stmt.Scope = ast.ShowScopeSchema
		return p.parseOptionalScopeName(stmt)
	case p.curIs(kwTABLE):
		p.advance()
		stmt.Scope = ast.ShowScopeTable
		return p.parseOptionalScopeName(stmt)
	case p.curIs(kwVIEW):
		p.advance()
		stmt.Scope = ast.ShowScopeView
		return p.parseOptionalScopeName(stmt)
	case p.curIs(kwEXTERNAL):
		// FOR EXTERNAL CONSUMER <name> (sharing.go); otherwise a schema
		// named EXTERNAL.
		if p.nextWord("CONSUMER") {
			return p.parseShowExternalConsumerScope(stmt)
		}
	case p.curIs(kwSESSION), p.curIs(kwUSER), p.curIs(kwWAREHOUSE), p.curIs(kwTASK), p.curIs(kwAPPLICATION), p.curIs(kwCONNECTION):
		// Non-container scope keyword (SHOW PARAMETERS / SHOW ... contexts).
		tok := p.advance()
		stmt.Scope = ast.ShowScopeOther
		stmt.ScopeText = strings.ToUpper(tok.Str)
		// IN APPLICATION PACKAGE <name> (SHOW VERSIONS, SHOW RELEASE
		// DIRECTIVES, SHOW RELEASE CHANNELS), where PACKAGE is followed by
		// the package's name rather than being the application's.
		// https://docs.snowflake.com/en/sql-reference/sql/show-versions
		if tok.Type == kwAPPLICATION && p.startsShowApplicationPackageScope() {
			p.advance() // consume PACKAGE
			stmt.ScopeText = "APPLICATION PACKAGE"
		}
		// SESSION takes no name; the others take an optional name.
		if tok.Type != kwSESSION {
			return p.parseOptionalScopeName(stmt)
		}
		return nil
	case p.curIs(kwFAILOVER), p.curIs(kwREPLICATION):
		// IN FAILOVER GROUP <name> | IN REPLICATION GROUP <name>
		// (SHOW DATABASES / SHOW SHARES scopes). Without this case the
		// bare-name fallback below consumed FAILOVER/REPLICATION as a schema
		// name and left `GROUP <name>` behind as silently-dropped trailing
		// tokens.
		tok := p.advance()
		if _, err := p.expect(kwGROUP); err != nil {
			return err
		}
		stmt.Scope = ast.ShowScopeOther
		stmt.ScopeText = strings.ToUpper(tok.Str) + " GROUP"
		return p.parseOptionalScopeName(stmt)
	}

	// IN { DBT | DCM } PROJECT <name> (project.go).
	if words := p.startsShowProjectScope(stmt.ObjectClass); words != nil {
		return p.parseShowProjectScope(stmt, words)
	}

	// SHOW COMMITTED TASKS ... IN GRAPH <graph_name>
	// https://docs.snowflake.com/en/sql-reference/sql/show-committed-tasks
	// (IN GRAPH alone, or before STARTS WITH or LIMIT, is the schema GRAPH.)
	if next := p.peekNext(); stmt.ObjectClass == "COMMITTED TASKS" && p.curWord("GRAPH") &&
		(isNameWordTok(next) || p.nextIs(tokQuotedIdent)) &&
		!p.nextIs(kwSTARTS) && !p.nextIs(kwLIMIT) && !p.nextIs(kwWITH) {
		p.advance() // consume GRAPH
		name, err := p.parseObjectSimpleName()
		if err != nil {
			return err
		}
		stmt.Scope = ast.ShowScopeOther
		stmt.ScopeText = "GRAPH"
		stmt.ScopeName = name
		return nil
	}

	// IN LISTING <name> (SHOW RELEASE CHANNELS); a bare LISTING is a schema.
	// https://docs.snowflake.com/en/sql-reference/sql/show-release-channels
	if p.startsShowListingScope() {
		p.advance() // consume LISTING
		stmt.Scope = ast.ShowScopeOther
		stmt.ScopeText = "LISTING"
		return p.parseOptionalScopeName(stmt)
	}

	// IN SERVICE | COMPUTE POOL | IMAGE REPOSITORY | ARTIFACT REPOSITORY <name>
	// (SHOW ENDPOINTS / ROLES / SERVICE CONTAINERS IN SERVICE, SHOW NODES /
	// SERVICES IN COMPUTE POOL, SHOW IMAGES, SHOW FILES / PACKAGES).
	if words := p.startsShowServiceScope(); words != nil {
		p.acceptWords(words...)
		stmt.Scope = ast.ShowScopeOther
		stmt.ScopeText = strings.Join(words, " ")
		name, err := p.parseObjectName()
		if err != nil {
			return err
		}
		stmt.ScopeName = name
		return nil
	}

	// Bare name → schema scope (e.g. SHOW TABLES IN tpch_sf1).
	if p.startsScopeName() {
		name, err := p.parseObjectName()
		if err != nil {
			return err
		}
		stmt.Scope = ast.ShowScopeSchema
		stmt.ScopeName = name
		return nil
	}

	return p.syntaxErrorAtCur()
}

// startsShowServiceScope reports the Snowpark Container Services scope
// keywords at cur (after IN), or nil. SERVICE counts only when a name word
// follows, so SHOW ... IN service still reads a schema named SERVICE. It
// consumes nothing.
func (p *Parser) startsShowServiceScope() []string {
	for _, words := range [][]string{{"COMPUTE", "POOL"}, {"IMAGE", "REPOSITORY"}, {"ARTIFACT", "REPOSITORY"}} {
		if p.atWords(words...) {
			return words
		}
	}
	if p.curIsWord("SERVICE") {
		switch next := p.peekNext().Type; next {
		case kwSTARTS, kwLIMIT, kwWITH, kwLIKE, kwFOR, tokFlow, tokEOF, ';':
		default:
			if p.isObjectTypeWord(next) {
				return []string{"SERVICE"}
			}
		}
	}
	return nil
}

// parseOptionalScopeName reads an optional object name following a scope keyword
// (DATABASE/SCHEMA/TABLE/VIEW), storing it in stmt.ScopeName if present.
func (p *Parser) parseOptionalScopeName(stmt *ast.ShowStmt) error {
	if p.startsScopeName() {
		name, err := p.parseObjectName()
		if err != nil {
			return err
		}
		stmt.ScopeName = name
	}
	return nil
}

// startsScopeName reports whether the current token can begin a scope object
// name. It excludes the structural keywords that may follow a scope clause
// (STARTS, LIMIT, the pipe, EOF) so an absent name is handled gracefully.
func (p *Parser) startsScopeName() bool {
	switch {
	case p.curIs(kwSTARTS), p.curIs(kwLIMIT), p.curIs(kwWITH), p.curIs(tokFlow), p.curIs(tokEOF), p.curIs(';'):
		return false
	}
	return p.isObjectTypeWord(p.cur.Type)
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
		// IN DCM PROJECT <name> (project.go).
		p.advance() // consume IN
		words := p.startsShowProjectScope("GRANTS")
		if words == nil {
			return p.syntaxErrorAtCur()
		}
		return p.parseShowProjectScope(stmt, words)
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
		// IN DCM PROJECT <name> (project.go).
		if words := p.startsShowProjectScope("GRANTS"); words != nil {
			return p.parseShowProjectScope(stmt, words)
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

// parseDescribeStmt parses a DESCRIBE or DESC statement:
//
//	{ DESCRIBE | DESC } <object_type> <name> [ ( <signature> ) ] [ <property> ... ]
//	{ DESCRIBE | DESC } SEARCH OPTIMIZATION ON <name>
//	{ DESCRIBE | DESC } RESULT { '<query_id>' | LAST_QUERY_ID() }
//
// short reports whether the keyword was DESC (true) or DESCRIBE (false). The
// keyword has NOT yet been consumed when this function is called.
func (p *Parser) parseDescribeStmt(short bool) (ast.Node, error) {
	descTok := p.advance() // consume DESCRIBE/DESC
	start := descTok.Loc

	stmt := &ast.DescribeStmt{Short: short, Loc: ast.Loc{Start: start.Start}}

	if !p.isObjectTypeWord(p.cur.Type) {
		return nil, p.syntaxErrorAtCur()
	}
	objectType, unit, err := p.parseLooseTypedName(p.startsDescribeNameUnit)
	if err != nil {
		return nil, err
	}

	// Decide whether the final `unit` is the object name or the tail of the type.
	switch {
	case p.curIs(kwON):
		// SEARCH OPTIMIZATION ON <name>: the whole unit run is the type; the name
		// is introduced by ON.
		stmt.ObjectType = strings.TrimSpace(objectType + " " + strings.ToUpper(unit.String()))
		p.advance() // consume ON
		name, err := p.parseObjectName()
		if err != nil {
			return nil, err
		}
		stmt.Name = name
		stmt.Loc.End = p.prev.Loc.End
		return stmt, nil

	case p.curIs(tokString), p.curIs(tokInt), p.curIs(tokFloat):
		// RESULT '<id>' / TRANSACTION <n>: the whole unit run is the type; the
		// name is a literal.
		stmt.ObjectType = strings.TrimSpace(objectType + " " + strings.ToUpper(unit.String()))
		lit, err := p.parseDescribeNameLiteral()
		if err != nil {
			return nil, err
		}
		stmt.NameLiteral = lit
		stmt.Loc.End = p.prev.Loc.End
		return stmt, nil
	}

	// Standard form: the final unit is the object name.
	if objectType == "" {
		return nil, &ParseError{
			Position: start.Start, End: start.End,
			Message: "expected object type before object name in DESCRIBE",
		}
	}
	stmt.ObjectType = objectType
	stmt.Name = unit

	// A function's or procedure's signature, or the () of RESULT LAST_QUERY_ID().
	if p.curIs('(') {
		switch objectType {
		case "FUNCTION", "PROCEDURE", "RESULT":
		default:
			return nil, p.syntaxErrorAtCur()
		}
		if stmt.Signature, err = p.parseSignature(); err != nil {
			return nil, err
		}
	}

	// The pages write a table's and a stage's TYPE = <kw> and a listing's
	// REVISION = <kw>; the server reads any property on any object.
	if stmt.Options, err = p.parseProperties(); err != nil {
		return nil, err
	}

	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// startsDescribeNameUnit reports whether the current token can begin another
// space-separated name unit inside the DESCRIBE type/name run — i.e. it is a
// name word and not a terminator. Terminators: '(' (signature), a property, ON
// (SEARCH OPTIMIZATION ON), a literal (RESULT/TRANSACTION), and EOF.
func (p *Parser) startsDescribeNameUnit() bool {
	switch {
	case p.curIs('('), p.startsProperty(), p.curIs(kwTYPE), p.curIs(kwON), p.curIs(tokString), p.curIs(tokInt), p.curIs(tokFloat), p.curIs(tokEOF), p.curIs(';'):
		return false
	}
	return p.isObjectTypeWord(p.cur.Type)
}

// parseDescribeNameLiteral parses a literal name for DESCRIBE RESULT '<id>' or
// DESCRIBE TRANSACTION <num>.
func (p *Parser) parseDescribeNameLiteral() (*ast.Literal, error) {
	switch {
	case p.curIs(tokString):
		tok := p.advance()
		return &ast.Literal{Kind: ast.LitString, Value: tok.Str, Loc: tok.Loc}, nil
	case p.curIs(tokInt):
		tok := p.advance()
		return &ast.Literal{Kind: ast.LitInt, Value: tok.Str, Ival: tok.Ival, Loc: tok.Loc}, nil
	case p.curIs(tokFloat):
		tok := p.advance()
		return &ast.Literal{Kind: ast.LitFloat, Value: tok.Str, Loc: tok.Loc}, nil
	}
	return nil, p.syntaxErrorAtCur()
}
