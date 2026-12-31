package parser

import (
	"strings"

	"github.com/bytebase/omni/snowflake/ast"
)

// ---------------------------------------------------------------------------
// TASK GRAPH, read as an ast.ObjectStmt
// ---------------------------------------------------------------------------
//
// A task graph is named after TASK GRAPH, and a task may itself be named
// GRAPH (EXECUTE TASK graph RETRY LAST). So the form is not in the registry,
// whose match on TASK GRAPH would take every such task: the TASK cases of ALTER,
// DROP and EXECUTE ask parseEither, which reads the statement as a task
// graph's and, when that does not read to the statement's end, as a task's. The
// server reads CREATE TASK GRAPH as a task graph's alone.

// taskGraphForm is TASK GRAPH. It is not registered (see above), and no variable,
// whose readers would refer to it as they are initialized.
func taskGraphForm() *objectForm {
	return &objectForm{
		words:  []string{"TASK", "GRAPH"},
		kind:   "TASK GRAPH",
		create: parseCreateTaskGraph,
		alter:  parseAlterTaskGraph,
		// https://docs.snowflake.com/en/sql-reference/sql/create-task-graph
		mods: modsObject | modOrAlterIfNotExists,
		// https://docs.snowflake.com/en/sql-reference/sql/drop-task-graph
		drop: true,
	}
}

// startsTaskGraph reports whether cur, TASK, is followed by the word GRAPH.
func (p *Parser) startsTaskGraph() bool {
	return p.curIs(kwTASK) && p.nextWord("GRAPH")
}

// parseCreateTaskOrGraph parses CREATE TASK or CREATE TASK GRAPH. cur is TASK. OR
// ALTER takes IF NOT EXISTS for a graph only.
func (p *Parser) parseCreateTaskOrGraph(start ast.Loc, m createMods) (ast.Node, error) {
	if p.startsTaskGraph() {
		return p.parseCreateObjectStmt(taskGraphForm(), start, m)
	}
	if m.has(modOrAlter) && p.atWords("TASK", "IF", "NOT", "EXISTS") {
		return p.unsupported("CREATE")
	}
	return p.parseCreateTaskStmt(start, m.has(modOrReplace), m.has(modOrAlter))
}

// parseCreateTaskGraph reads what follows the name of
//
//	CREATE [ OR REPLACE ] TASK GRAPH [ IF NOT EXISTS ] <name>
//	  [ [ WITH ] TAG ( <tag_name> = '<tag_value>' [ , ... ] ) ]
//	  [ WITH CONTACT ( <purpose> = <contact_name> [ , ... ] ) ]
//	  [ SCHEDULE = '...' ] [ ROOTS = ( <root_task_name> ) ] [ FINALIZER = <task_name> ]
//	  [ OVERLAP_POLICY = { NO_OVERLAP | ALLOW_CHILD_OVERLAP | ALLOW_ALL_OVERLAP } ]
//	  [ ERROR_INTEGRATION = <integration_name> ] [ SUCCESS_INTEGRATION = <integration_name> ]
//	  [ CONFIG = <configuration_string> ] [ TASK_AUTO_RETRY_ATTEMPTS = <num> ]
//	  [ SUSPEND_TASK_AFTER_NUM_FAILURES = <num> ] [ COMMENT = '<string>' ]
//	  [ TASK_DEFAULTS ( <default_property> = <value> [ , ... ] ) ]
//	  [ WHEN <condition> ]
//
// in that order. https://docs.snowflake.com/en/sql-reference/sql/create-task-graph
func parseCreateTaskGraph(p *Parser, s *ast.ObjectStmt) error {
	if err := p.parseObjectTags(s); err != nil {
		return err
	}
	start := p.cur.Loc.Start
	if p.startsWithContacts() {
		contact, err := p.parseWithContacts()
		if err != nil {
			return err
		}
		p.addObjectKeywordsClause(s, "WITH CONTACT", start).Options = contact.Group
	}
	if _, err := p.parseObjectProperties(s, "", false); err != nil {
		return err
	}
	start = p.cur.Loc.Start
	if p.curWord("TASK_DEFAULTS") && p.nextIs('(') {
		p.advance() // consume TASK_DEFAULTS
		group, err := p.parseTaskDefaults(false)
		if err != nil {
			return err
		}
		p.addObjectKeywordsClause(s, "TASK_DEFAULTS", start).Options = []*ast.CopyOption{group}
	}
	start = p.cur.Loc.Start
	if p.curIs(kwWHEN) {
		p.advance() // consume WHEN
		cond, err := p.parseExpr()
		if err != nil {
			return err
		}
		p.addObjectKeywordsClause(s, "WHEN", start).Query = cond
	}
	return nil
}

// parseAlterTaskGraph reads what follows the name of
//
//	ALTER TASK GRAPH [ IF EXISTS ] <name> SET <property> = <value> [ , ... ]
//	ALTER TASK GRAPH [ IF EXISTS ] <name> UNSET <property> [ , ... ]
//	ALTER TASK GRAPH [ IF EXISTS ] <name> SET TASK_DEFAULTS ( <default_property> = <value> [ , ... ] )
//	ALTER TASK GRAPH [ IF EXISTS ] <name> UNSET TASK_DEFAULTS ( <default_property> [ , ... ] )
//	ALTER TASK GRAPH [ IF EXISTS ] <name> MODIFY WHEN <boolean_expr>
//	ALTER TASK GRAPH [ IF EXISTS ] <name> REMOVE WHEN
//	ALTER TASK GRAPH [ IF EXISTS ] <name> SET TAG <tag_name> = '<tag_value>' [ , ... ]
//	ALTER TASK GRAPH [ IF EXISTS ] <name> UNSET TAG <tag_name> [ , ... ]
//	ALTER TASK GRAPH [ IF EXISTS ] <name> SET CONTACT <purpose> = <contact_name> [ , ... ]
//	ALTER TASK GRAPH [ IF EXISTS ] <name> UNSET CONTACT <purpose> [ , ... ]
//	ALTER TASK GRAPH [ IF EXISTS ] <name> { COMMIT | REVERT | RESUME | SUSPEND }
//
// https://docs.snowflake.com/en/sql-reference/sql/alter-task-graph
func parseAlterTaskGraph(p *Parser, s *ast.ObjectStmt) error {
	start := p.cur.Loc.Start
	for _, w := range []string{"COMMIT", "REVERT", "RESUME", "SUSPEND"} {
		if p.acceptWords(w) {
			p.addObjectKeywordsClause(s, w, start)
			return nil
		}
	}
	switch {
	case p.acceptWords("MODIFY", "WHEN"):
		cond, err := p.parseExpr()
		if err != nil {
			return err
		}
		s.Clauses = append(s.Clauses, &ast.ObjectClause{Keywords: "MODIFY WHEN", Query: cond, Loc: ast.Loc{Start: start, End: p.prev.Loc.End}})
		return nil
	case p.acceptWords("REMOVE", "WHEN"):
		p.addObjectKeywordsClause(s, "REMOVE WHEN", start)
		return nil
	case p.curIs(kwSET) && p.nextWord("TASK_DEFAULTS") && !p.atSetProperty():
		p.advance() // consume SET
		p.advance() // consume TASK_DEFAULTS
		group, err := p.parseTaskDefaults(false)
		if err != nil {
			return err
		}
		p.addObjectKeywordsClause(s, "SET TASK_DEFAULTS", start).Options = []*ast.CopyOption{group}
		return nil
	case p.curIs(kwUNSET) && p.nextWord("TASK_DEFAULTS"):
		snap := p.snapshot()
		p.advance() // consume UNSET
		p.advance() // consume TASK_DEFAULTS
		if !p.curIs('(') {
			p.restore(snap)
			break // UNSET TASK_DEFAULTS clears them all, as any property
		}
		group, err := p.parseTaskDefaults(true)
		if err != nil {
			return err
		}
		p.addObjectKeywordsClause(s, "UNSET TASK_DEFAULTS", start).Options = []*ast.CopyOption{group}
		return nil
	case p.curIs(kwSET) && p.nextWord("CONTACT"):
		p.advance() // consume SET
		contact, err := p.parseSetContacts()
		if err != nil {
			return err
		}
		p.addObjectKeywordsClause(s, "SET CONTACT", start).Options = contact.Group
		return nil
	case p.curIs(kwUNSET) && p.nextWord("CONTACT"):
		p.advance() // consume UNSET
		keys, err := p.parseUnsetContacts()
		if err != nil {
			return err
		}
		p.addObjectKeywordsClause(s, "UNSET", start).Keys = keys
		return nil
	}
	return p.parseAlterObjectActions(s, actSet|actUnset|actTags)
}

// parseTaskDefaults reads the ( <entry> [ [ , ] ... ] ) of TASK_DEFAULTS, or with
// names the ( <name> [ , ... ] ) of UNSET, into a nameless option whose Group
// holds the entries. cur is '('.
func (p *Parser) parseTaskDefaults(names bool) (*ast.CopyOption, error) {
	open, err := p.expect('(')
	if err != nil {
		return nil, err
	}
	group := &ast.CopyOption{Loc: ast.Loc{Start: open.Loc.Start}}
	for {
		e, err := p.parseTaskDefault(names)
		if err != nil {
			return nil, err
		}
		group.Group = append(group.Group, e)
		if p.curIs(',') {
			p.advance()
		} else if names || p.curIs(')') {
			break
		}
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	group.Loc.End = p.prev.Loc.End
	return group, nil
}

// parseTaskDefault reads one <name> = <value> entry, or with names a bare
// <name>. The name is an unquoted identifier or keyword. An entry may be EXECUTE
// AS USER <user_name> (with names, EXECUTE AS USER alone): the option "EXECUTE AS
// USER" whose Words is the user.
func (p *Parser) parseTaskDefault(names bool) (*ast.CopyOption, error) {
	if start := p.cur.Loc.Start; p.acceptWords("EXECUTE", "AS", "USER") {
		e := &ast.CopyOption{Name: "EXECUTE AS USER", Bare: names}
		if !names {
			user, err := p.parsePropertyWord()
			if err != nil {
				return nil, err
			}
			e.Words = user
		}
		e.Loc = ast.Loc{Start: start, End: p.prev.Loc.End}
		return e, nil
	}
	if !isNameWordTok(p.cur) {
		return nil, p.syntaxErrorAtCur()
	}
	if names {
		key := p.advance()
		return &ast.CopyOption{Name: strings.ToUpper(key.Str), Bare: true, Loc: key.Loc}, nil
	}
	if !p.nextIs('=') {
		p.advance()
		return nil, p.syntaxErrorAtCur()
	}
	return p.parseProperty()
}
