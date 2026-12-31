package parser

import (
	"strings"

	"github.com/bytebase/omni/snowflake/ast"
)

// ---------------------------------------------------------------------------
// The instances of a class, read as an ast.ObjectStmt whose Kind is the class
// ---------------------------------------------------------------------------
//
//	CREATE [ OR REPLACE ] <class> [ IF NOT EXISTS ] <name> ( [ <arg> [ , ... ] ] )
//	  [ [ WITH ] TAG ( ... ) ] [ <properties> ]
//	ALTER <class> [ IF EXISTS ] <name>
//	  { RENAME TO <new_name> | SET <properties> | UNSET <property> [ , ... ]
//	  | SET TAG <tag> = <value> [ , ... ] | UNSET TAG <tag> [ , ... ] }
//	DROP <class> [ IF EXISTS ] <name>
//
// https://docs.snowflake.com/en/sql-reference/classes/forecast/commands/create-forecast
// https://docs.snowflake.com/en/sql-reference/snowflake-db-classes

// snowflakeClasses are the classes Snowflake ships, which alone may stand without
// their schema: any other word is no object CREATE, ALTER or DROP knows.
var snowflakeClasses = wordSet(`
	ANOMALY_DETECTION BUDGET CLASSIFICATION CLASSIFICATION_PROFILE CUSTOM_CLASSIFIER
	DOCUMENT_INTELLIGENCE FORECAST TOP_INSIGHTS
`)

// startsClass reports whether cur is the name of a class.
func (p *Parser) startsClass() bool {
	return p.nextIs('.') && isNameToken(p.cur.Type) ||
		snowflakeClasses[strings.ToUpper(p.cur.Str)] && !p.curIs(tokQuotedIdent) && !p.curIs(tokString)
}

// parseClassInstance reads the class at cur into the Kind of a new statement.
func (p *Parser) parseClassInstance(verb string, start int) (*ast.ObjectStmt, error) {
	class, err := p.parseObjectName()
	if err != nil {
		return nil, err
	}
	return &ast.ObjectStmt{Verb: verb, Kind: strings.ToUpper(class.String()), Loc: ast.Loc{Start: start}}, nil
}

// parseCreateClassInstance parses what follows CREATE [ OR REPLACE ]. cur is the
// class; start is where CREATE is.
func (p *Parser) parseCreateClassInstance(start int, orReplace bool) (ast.Node, error) {
	s, err := p.parseClassInstance("CREATE", start)
	if err != nil {
		return nil, err
	}
	s.OrReplace = orReplace
	if err := p.parseIfNotExists(&s.IfNotExists); err != nil {
		return nil, err
	}
	if s.Name, err = p.parseObjectName(); err != nil {
		return nil, err
	}
	args := &ast.ObjectClause{Loc: ast.Loc{Start: p.cur.Loc.Start}}
	if args.Args, err = p.parseCallArgList(); err != nil {
		return nil, err
	}
	args.Loc.End = p.prev.Loc.End
	s.Clauses = append(s.Clauses, args)
	for {
		clauses := len(s.Clauses)
		if err := p.parseObjectPropertiesAndTags(s); err != nil {
			return nil, err
		}
		if len(s.Clauses) == clauses {
			s.Loc.End = p.prev.Loc.End
			return s, nil
		}
	}
}

// parseAlterClassInstance parses what follows ALTER. cur is the class.
func (p *Parser) parseAlterClassInstance(start int) (ast.Node, error) {
	s, err := p.parseClassInstance("ALTER", start)
	if err != nil {
		return nil, err
	}
	if err := p.parseIfExists(&s.IfExists); err != nil {
		return nil, err
	}
	if s.Name, err = p.parseObjectName(); err != nil {
		return nil, err
	}
	if err := p.parseAlterObjectActions(s, actSet|actUnset|actTags|actRename); err != nil {
		return nil, err
	}
	s.Loc.End = p.prev.Loc.End
	return s, nil
}

// parseDropClassInstance parses what follows DROP. cur is the class.
func (p *Parser) parseDropClassInstance(start int) (ast.Node, error) {
	class, err := p.parseObjectName()
	if err != nil {
		return nil, err
	}
	stmt := &ast.DropStmt{Kind: ast.DropObject, Object: strings.ToUpper(class.String()), Loc: ast.Loc{Start: start}}
	if err := p.parseIfExists(&stmt.IfExists); err != nil {
		return nil, err
	}
	if stmt.Name, err = p.parseObjectName(); err != nil {
		return nil, err
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}
