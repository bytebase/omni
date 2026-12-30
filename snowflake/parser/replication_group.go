package parser

import (
	"strings"

	"github.com/bytebase/omni/snowflake/ast"
)

// ---------------------------------------------------------------------------
// Replication DDL — CREATE / ALTER FAILOVER GROUP and REPLICATION GROUP
// ---------------------------------------------------------------------------
//
// The two groups share a grammar. The server reads their clauses by keyword and
// knows no other property on CREATE. Several take a list without parentheses,
// kept as an option whose Group holds one bare entry for each item.

// groupObjectTypes are the kinds of object OBJECT_TYPES may list.
var groupObjectTypes = []string{
	"ACCOUNT PARAMETERS", "COMPUTE POOLS", "DATABASES", "EXTERNAL VOLUMES", "INTEGRATIONS", "LISTINGS",
	"NETWORK POLICIES", "NETWORK RULES", "PROFILES", "REPLICATION GROUPS", "RESOURCE MONITORS", "ROLES", "SHARES", "USERS",
	"WAREHOUSES",
}

// groupIntegrationTypes are the kinds of integration ALLOWED_INTEGRATION_TYPES
// may list.
var groupIntegrationTypes = []string{
	"API INTEGRATIONS", "CATALOG INTEGRATIONS", "EXTERNAL ACCESS INTEGRATIONS", "NOTIFICATION INTEGRATIONS",
	"SECURITY INTEGRATIONS", "STORAGE INTEGRATIONS",
}

// groupLists maps each clause that takes a list to the words an item may be. A
// clause with none lists names.
var groupLists = map[string][]string{
	"OBJECT_TYPES":              groupObjectTypes,
	"ALLOWED_DATABASES":         nil,
	"ALLOWED_EXTERNAL_VOLUMES":  nil,
	"ALLOWED_SHARES":            nil,
	"ALLOWED_INTEGRATION_TYPES": groupIntegrationTypes,
	"ALLOWED_ACCOUNTS":          nil,
}

// groupValues holds the clauses of CREATE that take one value of a fixed shape.
// COMMENT takes any.
var groupValues = map[string]objectValue{
	"REPLICATION_SCHEDULE": propString,
	"OPTIMIZED_REFRESH":    propBool,
	"ERROR_INTEGRATION":    propQName,
}

// parseCreateReplicationGroupStmt parses
//
//	CREATE [ OR REPLACE ] { FAILOVER | REPLICATION } GROUP [ IF NOT EXISTS ] <name>
//	  { AS REPLICA OF <group> [ <properties> ] | <clause> ... }
//
// start is the Loc of the CREATE token and cur is FAILOVER or REPLICATION.
//
// https://docs.snowflake.com/en/sql-reference/sql/create-failover-group
// https://docs.snowflake.com/en/sql-reference/sql/create-replication-group
func (p *Parser) parseCreateReplicationGroupStmt(start ast.Loc, orReplace, _ bool) (ast.Node, error) {
	stmt := &ast.CreateReplicationGroupStmt{Failover: p.curIs(kwFAILOVER), OrReplace: orReplace, Loc: ast.Loc{Start: start.Start}}
	p.advance() // consume FAILOVER or REPLICATION
	p.advance() // consume GROUP
	if err := p.parseIfNotExists(&stmt.IfNotExists); err != nil {
		return nil, err
	}
	var err error
	if stmt.Name, err = p.parseObjectName(); err != nil {
		return nil, err
	}
	if p.acceptWords("AS", "REPLICA", "OF") {
		if stmt.Replica, err = p.parseObjectName(); err != nil {
			return nil, err
		}
		p.acceptWithProperties()
		if stmt.Options, err = p.parseProperties(); err != nil {
			return nil, err
		}
		stmt.Loc.End = p.prev.Loc.End
		return stmt, nil
	}
	if p.curIs(kwWITH) && p.nextIs(kwCOMMENT) {
		p.advance() // consume WITH
	}
	for first := true; ; first = false {
		switch {
		case p.startsWithTags():
			tags, err := p.parseWithTags()
			if err != nil {
				return nil, err
			}
			stmt.Tags = append(stmt.Tags, tags...)
		case p.acceptWords("IGNORE", "EDITION", "CHECK"):
			stmt.IgnoreEditionCheck = true
		case p.startsProperty():
			opt, err := p.parseGroupClause()
			if err != nil {
				return nil, err
			}
			stmt.Options = append(stmt.Options, opt)
		case first:
			return nil, p.syntaxErrorAtCur()
		default:
			stmt.Loc.End = p.prev.Loc.End
			return stmt, nil
		}
	}
}

// parseGroupClause reads one KEY = <value> clause of a CREATE.
func (p *Parser) parseGroupClause() (*ast.CopyOption, error) {
	key := strings.ToUpper(p.cur.Str)
	if _, ok := groupLists[key]; ok && !p.curIs(tokQuotedIdent) {
		return p.parseGroupList()
	}
	if key == "COMMENT" {
		return p.parseProperty()
	}
	shape, ok := groupValues[key]
	if !ok {
		return nil, p.syntaxErrorAtCur()
	}
	return p.parseNamedProperty(key, shape)
}

// parseGroupList reads KEY = <item> [ , ... ]. cur is a key of groupLists.
func (p *Parser) parseGroupList() (*ast.CopyOption, error) {
	key := p.advance()
	p.advance() // consume '='
	opt := &ast.CopyOption{Name: strings.ToUpper(key.Str), Loc: ast.Loc{Start: key.Loc.Start}}
	words := groupLists[opt.Name]
	for {
		item := &ast.CopyOption{Bare: true, Loc: ast.Loc{Start: p.cur.Loc.Start}}
		if words == nil {
			name, err := p.parseDottedName()
			if err != nil {
				return nil, err
			}
			item.Name = name
		} else if item.Name = p.acceptOneOf(words); item.Name == "" {
			return nil, p.syntaxErrorAtCur()
		}
		item.Loc.End = p.prev.Loc.End
		opt.Group = append(opt.Group, item)
		if !p.curIs(',') {
			opt.Loc.End = p.prev.Loc.End
			return opt, nil
		}
		p.advance() // consume ','
	}
}

// acceptOneOf consumes the first of phrases that cur begins and returns it, or ""
// when cur begins none.
func (p *Parser) acceptOneOf(phrases []string) string {
	for _, phrase := range phrases {
		if p.acceptWords(strings.Fields(phrase)...) {
			return phrase
		}
	}
	return ""
}

// parseAlterReplicationGroupStmt parses
// ALTER { FAILOVER | REPLICATION } GROUP [ IF EXISTS ] <name> <action>. cur is
// FAILOVER or REPLICATION.
//
//	RENAME TO <new_name>
//	SET { TAG ... | [ OBJECT_TYPES = ... ] [ ALLOWED_... = ... ] ... | <properties> }
//	UNSET { TAG ... | <property> [ , ... ] }
//	ADD <name> [ , ... ] TO ALLOWED_... [ IGNORE EDITION CHECK ]
//	REMOVE <name> [ , ... ] FROM ALLOWED_... [ IGNORE EDITION CHECK ]
//	MOVE { DATABASES | EXTERNAL VOLUMES | SHARES } <name> [ , ... ] TO { FAILOVER | REPLICATION } GROUP <group>
//	REFRESH [ FORCE ] | PRIMARY | SUSPEND [ IMMEDIATE ] | RESUME
//
// https://docs.snowflake.com/en/sql-reference/sql/alter-failover-group
// https://docs.snowflake.com/en/sql-reference/sql/alter-replication-group
func (p *Parser) parseAlterReplicationGroupStmt() (ast.Node, error) {
	stmt := &ast.AlterReplicationGroupStmt{Failover: p.curIs(kwFAILOVER), Loc: ast.Loc{Start: p.cur.Loc.Start}}
	p.advance() // consume FAILOVER or REPLICATION
	if _, err := p.expect(kwGROUP); err != nil {
		return nil, err
	}
	if err := p.parseIfExists(&stmt.IfExists); err != nil {
		return nil, err
	}
	var err error
	if stmt.Name, err = p.parseObjectName(); err != nil {
		return nil, err
	}
	switch {
	case p.acceptWords("RENAME", "TO"):
		stmt.Action = ast.AlterGroupRename
		stmt.NewName, err = p.parseObjectName()
	case p.curIs(kwSET):
		stmt.Action = ast.AlterGroupSet
		if stmt.Options, err = p.parseGroupSetLists(); stmt.Options != nil || err != nil {
			break
		}
		if stmt.Options, stmt.Tags, err = p.parseSet(false); stmt.Tags != nil {
			stmt.Action = ast.AlterGroupSetTag
		}
	case p.curIs(kwUNSET):
		stmt.Action = ast.AlterGroupUnset
		if stmt.UnsetProps, stmt.UnsetTags, err = p.parseUnset(false, false); stmt.UnsetTags != nil {
			stmt.Action = ast.AlterGroupUnsetTag
		}
	case p.acceptWords("ADD"):
		stmt.Action = ast.AlterGroupAdd
		err = p.parseGroupMembers(stmt, kwTO)
	case p.acceptWords("REMOVE"):
		stmt.Action = ast.AlterGroupRemove
		err = p.parseGroupMembers(stmt, kwFROM)
	case p.acceptWords("MOVE"):
		stmt.Action = ast.AlterGroupMove
		err = p.parseGroupMove(stmt)
	case p.acceptWords("REFRESH"):
		stmt.Action = ast.AlterGroupRefresh
		_, stmt.Force = p.match(kwFORCE)
	case p.acceptWords("PRIMARY"):
		stmt.Action = ast.AlterGroupPrimary
	case p.acceptWords("SUSPEND"):
		stmt.Action = ast.AlterGroupSuspend
		_, stmt.Immediate = p.match(kwIMMEDIATE)
	case p.acceptWords("RESUME"):
		stmt.Action = ast.AlterGroupResume
	default:
		return nil, p.syntaxErrorAtCur()
	}
	if err != nil {
		return nil, err
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// parseGroupSetLists reads the lists SET takes: OBJECT_TYPES, which comes first,
// and then the ALLOWED_ clauses, of which ALLOWED_INTEGRATION_TYPES needs
// OBJECT_TYPES. No other property goes with them. It consumes nothing and returns
// nil when what follows SET, which cur is, begins no list: the key is then a
// property like any other.
func (p *Parser) parseGroupSetLists() ([]*ast.CopyOption, error) {
	snap := p.snapshot()
	p.advance() // consume SET
	keys := []string{"ALLOWED_DATABASES", "ALLOWED_EXTERNAL_VOLUMES", "ALLOWED_SHARES"}
	if p.startsGroupList("OBJECT_TYPES") {
		keys = append(keys, "OBJECT_TYPES", "ALLOWED_INTEGRATION_TYPES")
	}
	var opts []*ast.CopyOption
	for {
		found := false
		for _, key := range keys {
			if key == "OBJECT_TYPES" && opts != nil || !p.startsGroupList(key) {
				continue
			}
			opt, err := p.parseGroupList()
			if err != nil {
				return nil, err
			}
			opts, found = append(opts, opt), true
		}
		if !found && len(keys) > 3 && p.curWord("ALLOWED_INTEGRATION_TYPES") && p.startsProperty() {
			// Besides the types, the server takes any value here.
			opt, err := p.parseProperty()
			if err != nil {
				return nil, err
			}
			opts, found = append(opts, opt), true
		}
		if !found {
			break
		}
	}
	if opts == nil {
		p.restore(snap)
	}
	return opts, nil
}

// startsGroupList reports whether cur begins key = <item>.
func (p *Parser) startsGroupList(key string) bool {
	if !p.curWord(key) || !p.nextIs('=') {
		return false
	}
	snap := p.snapshot()
	defer p.restore(snap)
	p.advance() // consume the key
	p.advance() // consume '='
	if words := groupLists[key]; words != nil {
		return p.acceptOneOf(words) != ""
	}
	return isNameToken(p.cur.Type)
}

// parseGroupMembers reads what follows ADD or REMOVE; connector is TO or FROM.
func (p *Parser) parseGroupMembers(stmt *ast.AlterReplicationGroupStmt, connector int) error {
	var err error
	if stmt.Names, err = p.parseObjectNameList(); err != nil {
		return err
	}
	if _, err := p.expect(connector); err != nil {
		return err
	}
	stmt.ListTarget = p.acceptOneOf([]string{"ALLOWED_DATABASES", "ALLOWED_EXTERNAL_VOLUMES", "ALLOWED_SHARES", "ALLOWED_ACCOUNTS"})
	if stmt.ListTarget == "" {
		return p.syntaxErrorAtCur()
	}
	stmt.IgnoreEditionCheck = stmt.ListTarget == "ALLOWED_ACCOUNTS" && p.acceptWords("IGNORE", "EDITION", "CHECK")
	return nil
}

// parseGroupMove reads what follows MOVE.
func (p *Parser) parseGroupMove(stmt *ast.AlterReplicationGroupStmt) error {
	stmt.MoveKind = p.acceptOneOf([]string{"DATABASES", "EXTERNAL VOLUMES", "SHARES"})
	if stmt.MoveKind == "" {
		return p.syntaxErrorAtCur()
	}
	var err error
	if stmt.Names, err = p.parseObjectNameList(); err != nil {
		return err
	}
	if _, err := p.expect(kwTO); err != nil {
		return err
	}
	if p.acceptOneOf([]string{"FAILOVER GROUP", "REPLICATION GROUP"}) == "" {
		return p.syntaxErrorAtCur()
	}
	stmt.MoveTo, err = p.parseObjectName()
	return err
}

// parseObjectNameList reads <name> [ , ... ].
func (p *Parser) parseObjectNameList() ([]*ast.ObjectName, error) {
	var names []*ast.ObjectName
	for {
		name, err := p.parseObjectName()
		if err != nil {
			return nil, err
		}
		names = append(names, name)
		if !p.curIs(',') {
			return names, nil
		}
		p.advance() // consume ','
	}
}
