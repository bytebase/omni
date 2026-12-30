package parser

import (
	"strings"

	"github.com/bytebase/omni/snowflake/ast"
)

// ---------------------------------------------------------------------------
// DBT PROJECT, DCM PROJECT and CODE BUNDLE, read as an ast.ObjectStmt
// ---------------------------------------------------------------------------
//
// CREATE, ALTER and DROP go through the object registry (object.go). EXECUTE
// DBT PROJECT, EXECUTE DCM PROJECT and EXECUTE CODE BUNDLE run the object, so
// they are read as an ObjectStmt with Verb "EXECUTE" (parseExecuteStmt sends
// them here), where IMPORTS, ENV_VARS and ARGUMENTS hold more than a property's
// generic value does.

func init() {
	registerObject(&objectForm{
		words:  []string{"DBT", "PROJECT"},
		create: parseCreateDbtProject,
		alter:  parseAlterDbtProject,
		mods:   modOrReplace,
		// https://docs.snowflake.com/en/sql-reference/sql/drop-dbt-project
		drop: true,
	})
	registerObject(&objectForm{
		words:  []string{"DCM", "PROJECT"},
		create: parseCreateDcmProject,
		alter:  parseAlterDcmProject,
		mods:   modOrReplace,
		// https://docs.snowflake.com/en/sql-reference/sql/drop-dcm-project
		drop: true,
	})
	// CODE BUNDLE documents no ALTER; the server takes one.
	registerObject(&objectForm{
		words:  []string{"CODE", "BUNDLE"},
		create: parseCreateCodeBundle,
		alter:  parseAlterVersionedObject,
		mods:   modOrReplace,
		drop:   true,
	})
}

// parseCreateDbtProject reads what follows the name of
//
//	CREATE [ OR REPLACE ] DBT PROJECT [ IF NOT EXISTS ] <name>
//	  FROM '<source_location>'
//	  [ DBT_VERSION = '<version>' ] [ DEFAULT_TARGET = '<target>' ]
//	  [ DEFAULT_ENVIRONMENT = '<environment_name>' ]
//	  [ EXTERNAL_ACCESS_INTEGRATIONS = ( <integration_name> [ , ... ] ) ]
//	  [ AUTO_COMPILE = { TRUE | FALSE } ] [ DEFAULT_WRITEBACK = { TRUE | FALSE } ]
//	  [ COMMENT = '<string_literal>' ]
//
// https://docs.snowflake.com/en/sql-reference/sql/create-dbt-project
func parseCreateDbtProject(p *Parser, s *ast.ObjectStmt) error {
	if err := p.parseObjectOptionalSource(s); err != nil {
		return err
	}
	return p.parseObjectPropertiesAndTags(s)
}

// parseAlterDbtProject reads what follows the name of
//
//	ALTER DBT PROJECT [ IF EXISTS ] <name> RENAME TO <new_name>
//	ALTER DBT PROJECT <name> DEPLOY FROM '<source_location>'
//	ALTER DBT PROJECT [ IF EXISTS ] <name> SET <property> [ ... ]
//	ALTER DBT PROJECT [ IF EXISTS ] <name> UNSET <property> [ , ... ]
//
// https://docs.snowflake.com/en/sql-reference/sql/alter-dbt-project
func parseAlterDbtProject(p *Parser, s *ast.ObjectStmt) error {
	if p.atWords("DEPLOY") {
		if s.IfExists {
			return p.syntaxErrorAtCur()
		}
		p.advance() // consume DEPLOY
		return p.parseObjectSource(s, "DEPLOY FROM")
	}
	return p.parseAlterObjectActions(s, actSet|actUnset|actRename|actVersions)
}

// parseCreateDcmProject reads what follows the name of
//
//	CREATE [ OR REPLACE ] DCM PROJECT [ IF NOT EXISTS ] <name>
//	  [ LOG_LEVEL = { DEBUG | INFO | WARN | ERROR } ] [ COMMENT = '<string_literal>' ]
//
// https://docs.snowflake.com/en/sql-reference/sql/create-dcm-project
func parseCreateDcmProject(p *Parser, s *ast.ObjectStmt) error {
	_, err := p.parseObjectProperties(s, "", false)
	return err
}

// parseAlterDcmProject reads what follows the name of
//
//	ALTER DCM PROJECT [ IF EXISTS ] <name> SET [ LOG_LEVEL = <log_level> ] [ COMMENT = '<string_literal>' ]
//	ALTER DCM PROJECT [ IF EXISTS ] <name> UNSET { LOG_LEVEL | COMMENT } [ , ... ]
//	ALTER DCM PROJECT <name> DROP DEPLOYMENT <deployment_name>
//
// https://docs.snowflake.com/en/sql-reference/sql/alter-dcm-project
func parseAlterDcmProject(p *Parser, s *ast.ObjectStmt) error {
	if p.atWords("DROP", "VERSION") {
		return p.parseObjectDropVersion(s)
	}
	if p.atWords("DROP", "DEPLOYMENT") {
		if s.IfExists {
			return p.syntaxErrorAtCur()
		}
		start := p.cur.Loc.Start
		p.advance() // consume DROP
		p.advance() // consume DEPLOYMENT
		name, err := p.parseObjectSimpleName()
		if err != nil {
			return err
		}
		p.addObjectKeywordsClause(s, "DROP DEPLOYMENT", start).Names = []*ast.ObjectName{name}
		return nil
	}
	return p.parseAlterObjectActions(s, actSet|actUnset|actRename|actVersions)
}

// parseCreateCodeBundle reads what follows the name of
//
//	CREATE [ OR REPLACE ] CODE BUNDLE [ IF NOT EXISTS ] <database_name>.<schema_name>.<bundle_name>
//	  FROM '<source>' [ COMMENT = '<string_literal>' ]
//
// https://docs.snowflake.com/en/sql-reference/sql/create-code-bundle
func parseCreateCodeBundle(p *Parser, s *ast.ObjectStmt) error {
	if err := p.parseObjectOptionalSource(s); err != nil {
		return err
	}
	return p.parseObjectPropertiesAndTags(s)
}

// parseObjectStringValue reads a '<string>' as a nameless option.
func (p *Parser) parseObjectStringValue() (*ast.CopyOption, error) {
	if !p.curIs(tokString) {
		return nil, p.syntaxErrorAtCur()
	}
	lit, err := p.parseCopyLiteral()
	if err != nil {
		return nil, err
	}
	return &ast.CopyOption{Lit: lit, Loc: lit.Loc}, nil
}

// ---------------------------------------------------------------------------
// EXECUTE DBT PROJECT | DCM PROJECT | CODE BUNDLE
// ---------------------------------------------------------------------------

// startsExecuteProject reports whether cur, after EXECUTE, starts EXECUTE DBT
// PROJECT, EXECUTE DCM PROJECT or EXECUTE CODE BUNDLE. It consumes nothing.
func (p *Parser) startsExecuteProject() bool {
	return p.atWords("DBT", "PROJECT") || p.atWords("DCM", "PROJECT") || p.atWords("CODE", "BUNDLE")
}

// parseExecuteProject reads an EXECUTE of a dbt project, a DCM project or a
// code bundle. cur is the object's first keyword; start is EXECUTE's Loc.
func (p *Parser) parseExecuteProject(start ast.Loc) (ast.Node, error) {
	s := &ast.ObjectStmt{Verb: "EXECUTE", Loc: ast.Loc{Start: start.Start}}
	var err error
	switch {
	case p.acceptWords("DBT", "PROJECT"):
		s.Kind = "DBT PROJECT"
		err = p.parseExecuteDbtProject(s)
	case p.acceptWords("DCM", "PROJECT"):
		s.Kind = "DCM PROJECT"
		err = p.parseExecuteDcmProject(s)
	case p.acceptWords("CODE", "BUNDLE"):
		s.Kind = "CODE BUNDLE"
		err = p.parseExecuteCodeBundle(s)
	default:
		return nil, p.syntaxErrorAtCur()
	}
	if err != nil {
		return nil, err
	}
	s.Loc.End = p.prev.Loc.End
	return s, nil
}

// parseExecuteDbtProject reads what follows EXECUTE DBT PROJECT in
//
//	EXECUTE DBT PROJECT [ IF EXISTS ] <name>
//	  [ ARGS = '<string>' ] [ DBT_VERSION = '<version>' ]
//	  [ EXTERNAL_ACCESS_INTEGRATIONS = ( <integration_name> [ , ... ] ) ]
//	  [ ENVIRONMENT = '<environment_name>' ]
//	  [ ENV_VARS = ( '<key>' = <value> [ , ... ] ) ]
//	  [ IMPORTS = ( { '<source_location>' | <system_function> } [ AS '<alias>' ] [ , ... ] ) ]
//	  [ WRITEBACK = { TRUE | FALSE } ]
//	EXECUTE DBT PROJECT [ IF EXISTS ] [ FROM WORKSPACE <name> ]
//	  [ ARGS = ... ] [ DBT_VERSION = ... ] [ EXTERNAL_ACCESS_INTEGRATIONS = ... ]
//	  [ ENVIRONMENT = ... ] [ ENV_VARS = ... ]
//	  [ IMPORTS = ( ... ) ] [ PROJECT_ROOT = '<subdirectory_path>' ]
//
// https://docs.snowflake.com/en/sql-reference/sql/execute-dbt-project
func (p *Parser) parseExecuteDbtProject(s *ast.ObjectStmt) error {
	if err := p.parseIfExists(&s.IfExists); err != nil {
		return err
	}
	switch {
	case p.atWords("FROM", "WORKSPACE"):
		start := p.cur.Loc.Start
		p.advance() // consume FROM
		p.advance() // consume WORKSPACE
		name, err := p.parseObjectName()
		if err != nil {
			return err
		}
		p.addObjectKeywordsClause(s, "FROM WORKSPACE", start).Names = []*ast.ObjectName{name}
	case p.curIs(kwFROM):
		// The server takes a source where the page writes a workspace.
		if err := p.parseObjectSource(s, "FROM"); err != nil {
			return err
		}
	case p.startsProperty(), p.curIs(';'), p.curIs(tokEOF):
		// The page brackets FROM WORKSPACE, so a statement may name neither.
	default:
		name, err := p.parseObjectName()
		if err != nil {
			return err
		}
		s.Name = name
	}
	bare := s.Name == nil && len(s.Clauses) == 0
	c := &ast.ObjectClause{Loc: ast.Loc{Start: p.cur.Loc.Start}}
	for p.startsProperty() {
		read := p.parseProperty
		switch {
		case p.curWord("IMPORTS"):
			read = p.parseDbtImports
		case p.curWord("ENV_VARS"):
			read = p.parseDbtEnvVars
			if bare {
				read = p.parseDbtEnvVarExprs
			}
		}
		opt, err := read()
		if err != nil {
			return err
		}
		if bare && !isDbtProperty(opt) {
			return propertyError(opt)
		}
		c.Options = append(c.Options, opt)
		p.acceptPropertyComma()
	}
	if len(c.Options) > 0 {
		c.Loc.End = p.prev.Loc.End
		s.Clauses = append(s.Clauses, c)
	}
	return nil
}

// isDbtProperty reports whether o is a property the page lists, with a value of
// its shape. It judges the statement that names neither a project nor a
// workspace: the page documents it and the account refuses it, so no answer of
// the account's says what else it may hold.
func isDbtProperty(o *ast.CopyOption) bool {
	switch o.Name {
	case "ARGS", "DBT_VERSION", "ENVIRONMENT", "PROJECT_ROOT":
		return o.Lit != nil
	case "WRITEBACK":
		return o.Words == "TRUE" || o.Words == "FALSE"
	case "EXTERNAL_ACCESS_INTEGRATIONS", "ENV_VARS", "IMPORTS":
		for _, e := range o.Group {
			if call, ok := e.Expr.(*ast.FuncCallExpr); ok && o.Name == "IMPORTS" && len(call.Args) == 0 {
				return false
			}
		}
		return len(o.Group) > 0
	}
	return false
}

// parseDbtEnvVars reads ENV_VARS as any property, or as parseDbtEnvVarExprs
// does. cur is ENV_VARS.
func (p *Parser) parseDbtEnvVars() (*ast.CopyOption, error) {
	snap := p.snapshot()
	if opt, err := p.parseProperty(); err == nil {
		return opt, nil
	}
	p.restore(snap)
	return p.parseDbtEnvVarExprs()
}

// parseDbtEnvVarExprs reads ENV_VARS with values that are SQL expressions, which
// the page documents and the account refuses:
//
//	ENV_VARS = ( '<key>' = <expr> [ , ... ] )
//
// cur is ENV_VARS.
func (p *Parser) parseDbtEnvVarExprs() (*ast.CopyOption, error) {
	opt := &ast.CopyOption{Name: "ENV_VARS", Loc: ast.Loc{Start: p.advance().Loc.Start}}
	p.advance() // consume '='
	err := p.parseExecList(opt, func(e *ast.CopyOption) error {
		key, err := p.expect(tokString)
		if err != nil {
			return err
		}
		e.Name = p.srcSlice(key.Loc.Start, key.Loc.End)
		if _, err := p.expect('='); err != nil {
			return err
		}
		e.Expr, err = p.parseExpr()
		return err
	})
	if err != nil {
		return nil, err
	}
	opt.Loc.End = p.prev.Loc.End
	return opt, nil
}

// parseDbtImports reads
//
//	IMPORTS = ( { <item> | <function>( [ <literal> [ , ... ] ] ) } [ AS '<alias>' ] [ , ... ] )
//
// or IMPORTS with any other property value. cur is IMPORTS.
func (p *Parser) parseDbtImports() (*ast.CopyOption, error) {
	snap := p.snapshot()
	opt := &ast.CopyOption{Name: "IMPORTS", Loc: ast.Loc{Start: p.advance().Loc.Start}}
	p.advance() // consume '='
	list := p.curIs('(') && !p.nextIs(')') && !p.nextIs('(')
	if list {
		inside := p.snapshot()
		p.advance() // consume '('
		list = !p.startsPropertyEntry()
		p.restore(inside)
	}
	if !list {
		p.restore(snap)
		return p.parseProperty()
	}
	err := p.parseExecList(opt, func(e *ast.CopyOption) error {
		start := p.snapshot()
		if err := p.parsePropertyItem(e); err != nil {
			return err
		}
		if p.curIs('(') && e.Words != "" {
			p.restore(start)
			call, err := p.parseExpr()
			if err != nil {
				return err
			}
			if f, ok := call.(*ast.FuncCallExpr); !ok || !literalArgs(f) {
				return &ParseError{Position: e.Loc.Start, End: p.prev.Loc.End, Message: "syntax error: a function in IMPORTS takes literals"}
			}
			e.Words, e.Expr = "", call
		}
		if p.curIs(kwAS) {
			p.advance() // consume AS
			v, err := p.parseObjectStringValue()
			if err != nil {
				return err
			}
			e.Alias = v.Lit
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	opt.Loc.End = p.prev.Loc.End
	return opt, nil
}

// literalArgs reports whether f is a plain call of literals.
func literalArgs(f *ast.FuncCallExpr) bool {
	if f.Star || f.Distinct || len(f.OrderBy) > 0 || f.Over != nil {
		return false
	}
	for _, arg := range f.Args {
		if _, ok := arg.(*ast.Literal); !ok {
			return false
		}
	}
	return true
}

// parseColonVariable reads a SQL variable reference :<name> and returns it
// verbatim.
func (p *Parser) parseColonVariable() (string, error) {
	v, err := p.parseBindVariable()
	if err != nil {
		return "", err
	}
	return p.srcSlice(v.Loc.Start, v.Loc.End), nil
}

// parseBindVariable reads a Snowflake Scripting variable reference :<name>,
// the colon written against the name.
func (p *Parser) parseBindVariable() (*ast.BindVariable, error) {
	if !p.curIs(':') {
		return nil, p.syntaxErrorAtCur()
	}
	colon := p.advance()
	if p.cur.Loc.Start != colon.Loc.End || (!p.curIs(tokIdent) && !p.curIs(tokQuotedIdent) && p.cur.Type < 700) {
		return nil, p.syntaxErrorAtCur()
	}
	tok := p.advance()
	return &ast.BindVariable{
		Name: ast.Ident{Name: tok.Str, Quoted: tok.Type == tokQuotedIdent, Loc: tok.Loc},
		Loc:  ast.Loc{Start: colon.Loc.Start, End: tok.Loc.End},
	}, nil
}

// parseExecList reads ( <element> [ , ... ] ) into opt.Group, reading each
// element with read. cur is '('.
func (p *Parser) parseExecList(opt *ast.CopyOption, read func(e *ast.CopyOption) error) error {
	if _, err := p.expect('('); err != nil {
		return err
	}
	for {
		e := &ast.CopyOption{Loc: ast.Loc{Start: p.cur.Loc.Start}}
		if err := read(e); err != nil {
			return err
		}
		e.Loc.End = p.prev.Loc.End
		opt.Group = append(opt.Group, e)
		if !p.curIs(',') {
			break
		}
		p.advance() // consume ','
	}
	_, err := p.expect(')')
	return err
}

// parseExecuteCodeBundle reads what follows EXECUTE CODE BUNDLE in
//
//	EXECUTE CODE BUNDLE { <name> | FROM { '<source>' | @<stage>[/<path>] } }
//	  [ <property> = <value> ... ]
//	  [ WITH SPECIFICATION $$ <yaml_spec> $$ ]
//
// The page names the properties ENTRYPOINT and ARGUMENTS, and no FROM.
//
// https://docs.snowflake.com/en/sql-reference/sql/execute-code-bundle
func (p *Parser) parseExecuteCodeBundle(s *ast.ObjectStmt) error {
	var err error
	if p.curIs(kwFROM) {
		err = p.parseObjectSource(s, "FROM")
	} else {
		s.Name, err = p.parseObjectName()
	}
	if err != nil {
		return err
	}
	if _, err := p.parseObjectProperties(s, "", false); err != nil {
		return err
	}
	if start := p.cur.Loc.Start; p.acceptWords("WITH", "SPECIFICATION") {
		spec, err := p.parseObjectStringValue()
		if err != nil {
			return err
		}
		p.addObjectKeywordsClause(s, "WITH SPECIFICATION", start).Options = []*ast.CopyOption{spec}
	}
	return nil
}

// parseExecuteDcmProject reads what follows EXECUTE DCM PROJECT in
//
//	EXECUTE DCM PROJECT <name> PLAN [ DELTA ] <source> [ OUTPUT_PATH '<output_path>' ]
//	EXECUTE DCM PROJECT <name> DEPLOY [ AS <alias> ] <source>
//	EXECUTE DCM PROJECT <name> TEST ALL
//	EXECUTE DCM PROJECT <name> PREVIEW <object_name> USING CONFIGURATION <config_name>
//	  [ ENVIRONMENT ( <bind_variable> ) ] FROM '<source_path>' [ LIMIT <rows> ]
//	EXECUTE DCM PROJECT <name> PURGE [ AS <alias> ]
//
// https://docs.snowflake.com/en/sql-reference/sql/execute-dcm-project
func (p *Parser) parseExecuteDcmProject(s *ast.ObjectStmt) error {
	name, err := p.parseObjectName()
	if err != nil {
		return err
	}
	s.Name = name
	start := p.cur.Loc.Start
	switch {
	case p.acceptWords("PLAN"):
		c := p.addObjectKeywordsClause(s, "PLAN", start)
		if p.acceptWords("DELTA") {
			c.Keywords = "PLAN DELTA"
			c.Loc.End = p.prev.Loc.End
		}
		if err := p.parseDcmSource(s); err != nil {
			return err
		}
		if start := p.cur.Loc.Start; p.acceptWords("OUTPUT_PATH") {
			path, err := p.parseObjectStringValue()
			if err != nil {
				return err
			}
			p.addObjectKeywordsClause(s, "OUTPUT_PATH", start).Options = []*ast.CopyOption{path}
		}
		return nil
	case p.acceptWords("DEPLOY"):
		if err := p.parseDcmAlias(s, "DEPLOY", start); err != nil {
			return err
		}
		return p.parseDcmSource(s)
	case p.acceptWords("REFRESH", "ALL"): // no page writes it
		p.addObjectKeywordsClause(s, "REFRESH ALL", start)
		return nil
	case p.acceptWords("TEST", "ALL"):
		p.addObjectKeywordsClause(s, "TEST ALL", start)
		return nil
	case p.acceptWords("PREVIEW"):
		target, err := p.parseObjectName()
		if err != nil {
			return err
		}
		p.addObjectKeywordsClause(s, "PREVIEW", start).Names = []*ast.ObjectName{target}
		if err := p.parseDcmConfiguredSource(s); err != nil {
			return err
		}
		if start := p.cur.Loc.Start; p.curIs(kwLIMIT) {
			p.advance() // consume LIMIT
			if !p.curIs(tokInt) {
				return p.syntaxErrorAtCur()
			}
			lit, err := p.parseCopyLiteral()
			if err != nil {
				return err
			}
			p.addObjectKeywordsClause(s, "LIMIT", start).Options = []*ast.CopyOption{{Lit: lit, Loc: lit.Loc}}
		}
		return nil
	case p.acceptWords("PURGE"):
		return p.parseDcmAlias(s, "PURGE", start)
	}
	return p.syntaxErrorAtCur()
}

// parseDcmAlias adds the clause of keywords, which the caller consumed from
// start, and reads its optional AS <alias> into it.
func (p *Parser) parseDcmAlias(s *ast.ObjectStmt, keywords string, start int) error {
	c := p.addObjectKeywordsClause(s, keywords, start)
	if !p.curIs(kwAS) {
		return nil
	}
	p.advance() // consume AS
	alias, err := p.parseObjectSimpleName()
	if err != nil {
		return err
	}
	c.Keywords = keywords + " AS"
	c.Names = []*ast.ObjectName{alias}
	c.Loc.End = p.prev.Loc.End
	return nil
}

// parseDcmSource reads where PLAN and DEPLOY take their definitions from:
//
//	[ USING [ CONFIGURATION <config_name> ] [ ( <name> => <value> [ , ... ] ) ] ]
//	  [ ENVIRONMENT ( <bind_variable> ) ] FROM '<source_path>'
//	| FROM DEPLOYMENT { <deployment_name> | LAST | LATEST }
func (p *Parser) parseDcmSource(s *ast.ObjectStmt) error {
	start := p.cur.Loc.Start
	if p.curIs(kwFROM) && p.nextWord("DEPLOYMENT") {
		p.advance() // consume FROM
		p.advance() // consume DEPLOYMENT
		ref, err := p.parseObjectSimpleName()
		if err != nil {
			return err
		}
		p.addObjectKeywordsClause(s, "FROM DEPLOYMENT", start).Names = []*ast.ObjectName{ref}
		return nil
	}
	return p.parseDcmConfiguredSource(s)
}

// parseDcmConfiguredSource reads the first of parseDcmSource's forms, which
// PREVIEW takes too. A USING clause holds a configuration, template values or
// both: the page writes both optional, but a bare USING says nothing.
func (p *Parser) parseDcmConfiguredSource(s *ast.ObjectStmt) error {
	start := p.cur.Loc.Start
	if p.curIs(kwUSING) {
		p.advance() // consume USING
		c := &ast.ObjectClause{Keywords: "USING", Loc: ast.Loc{Start: start}}
		if p.acceptWords("CONFIGURATION") {
			config, err := p.parseObjectSimpleName()
			if err != nil {
				return err
			}
			c.Keywords = "USING CONFIGURATION"
			c.Names = []*ast.ObjectName{config}
		}
		if p.curIs('(') {
			args, err := p.parseNamedArgList()
			if err != nil {
				return err
			}
			c.Args = args
		}
		if c.Names == nil && c.Args == nil {
			return p.syntaxErrorAtCur()
		}
		c.Loc.End = p.prev.Loc.End
		s.Clauses = append(s.Clauses, c)
	}
	if err := p.parseDcmEnvironment(s); err != nil {
		return err
	}
	return p.parseObjectSource(s, "FROM")
}

// parseDcmEnvironment reads an optional ENVIRONMENT ( <bind_variable> ),
// where the variable is a client placeholder (?), a session variable ($name)
// or a Snowflake Scripting variable (:name), kept verbatim as the one bare
// element of a list.
func (p *Parser) parseDcmEnvironment(s *ast.ObjectStmt) error {
	start := p.cur.Loc.Start
	if !p.acceptWords("ENVIRONMENT") {
		return nil
	}
	opt := &ast.CopyOption{Loc: ast.Loc{Start: p.cur.Loc.Start}}
	err := p.parseExecList(opt, func(e *ast.CopyOption) error {
		if p.curIs(tokVariable) || p.curIs('?') {
			tok := p.advance()
			e.Name = p.srcSlice(tok.Loc.Start, tok.Loc.End)
		} else {
			ref, err := p.parseColonVariable()
			if err != nil {
				return err
			}
			e.Name = ref
		}
		e.Bare = true
		return nil
	})
	if err != nil {
		return err
	}
	if len(opt.Group) != 1 {
		return &ParseError{
			Position: opt.Group[1].Loc.Start, End: opt.Group[1].Loc.End,
			Message: "syntax error: ENVIRONMENT takes one bind variable",
		}
	}
	opt.Loc.End = p.prev.Loc.End
	p.addObjectKeywordsClause(s, "ENVIRONMENT", start).Options = []*ast.CopyOption{opt}
	return nil
}

// parseNamedArgList reads ( <name> => <value> [ , ... ] ). A name is any word,
// as the page's template variables are (desc => '...'); a value is an
// expression or a variable reference :<name>, as a stored procedure passes
// its arguments. cur is '('.
func (p *Parser) parseNamedArgList() ([]*ast.CallArg, error) {
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	var args []*ast.CallArg
	for {
		if (!p.curIs(tokIdent) && !p.curIs(tokQuotedIdent) && p.cur.Type < 700) || !p.nextIs(tokAssoc) {
			return nil, p.syntaxErrorAtCur()
		}
		tok := p.advance()
		p.advance() // consume '=>'
		var value ast.Node
		var err error
		if p.curIs(':') {
			value, err = p.parseBindVariable()
		} else {
			value, err = p.parseExpr()
		}
		if err != nil {
			return nil, err
		}
		args = append(args, &ast.CallArg{
			Name:  ast.Ident{Name: tok.Str, Quoted: tok.Type == tokQuotedIdent, Loc: tok.Loc},
			Value: value,
			Loc:   ast.Loc{Start: tok.Loc.Start, End: p.prev.Loc.End},
		})
		if !p.curIs(',') {
			break
		}
		p.advance() // consume ','
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	return args, nil
}

// showProjectScopes are the SHOW classes a project's scope serves:
// IN DBT PROJECT and IN DCM PROJECT.
var showProjectScopes = map[string][]string{
	"DBT PROJECT": {"VERSIONS"},
	"DCM PROJECT": {"DEPLOYMENTS", "ENTITIES", "GRANTS"},
}

// startsShowProjectScope reports whether cur, after SHOW <class> IN, is DBT
// PROJECT or DCM PROJECT for a class it serves, and returns the keywords. It
// consumes nothing.
func (p *Parser) startsShowProjectScope(class string) []string {
	for _, words := range [][]string{{"DBT", "PROJECT"}, {"DCM", "PROJECT"}} {
		if !p.atWords(words...) {
			continue
		}
		for _, c := range showProjectScopes[strings.Join(words, " ")] {
			if c == class {
				return words
			}
		}
	}
	return nil
}

// checkShowProjectScope fails a SHOW in a project's scope that carries a
// filter its page does not write: only SHOW ENTITIES filters by LIKE,
// STARTS WITH and LIMIT ... FROM.
func checkShowProjectScope(stmt *ast.ShowStmt) error {
	if stmt.Scope != ast.ShowScopeOther || showProjectScopes[stmt.ScopeText] == nil {
		return nil
	}
	entities := stmt.ObjectClass == "ENTITIES"
	if stmt.Terse || stmt.History || stmt.Privileges != nil ||
		(!entities && (stmt.HasLike || stmt.HasStarts || stmt.LimitFrom != "")) {
		return &ParseError{
			Position: stmt.Loc.Start, End: stmt.Loc.End,
			Message: "syntax error: SHOW " + stmt.ObjectClass + " IN " + stmt.ScopeText + " takes no such filter",
		}
	}
	return nil
}

// parseShowProjectScope reads the { DBT | DCM } PROJECT <name> after IN of
//
//	SHOW VERSIONS IN DBT PROJECT <name> [ LIMIT <rows> ]
//	SHOW DEPLOYMENTS IN DCM PROJECT <name> [ LIMIT <rows> ]
//	SHOW ENTITIES [ LIKE '<pattern>' ] IN DCM PROJECT <name> [ STARTS WITH '<s>' ] [ LIMIT <rows> [ FROM '<s>' ] ]
//	SHOW [ FUTURE ] GRANTS IN DCM PROJECT <name> [ LIMIT <rows> ]
//
// as a ShowScopeOther. words is what startsShowProjectScope matched.
//
// https://docs.snowflake.com/en/sql-reference/sql/show-versions-in-dbt-project
// https://docs.snowflake.com/en/sql-reference/sql/show-deployments-in-dcm-project
// https://docs.snowflake.com/en/sql-reference/sql/show-entities-in-dcm-project
// https://docs.snowflake.com/en/sql-reference/sql/show-grants-in-dcm-project
func (p *Parser) parseShowProjectScope(stmt *ast.ShowStmt, words []string) error {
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
