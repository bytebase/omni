package parser

import (
	"strings"
	"unicode/utf8"

	nodes "github.com/bytebase/omni/mariadb/ast"
)

// The name checks MariaDB's parser runs. A database or table name that is empty, ends in a
// space or runs past 64 characters is 1102 or 1103 from check_db_name and
// check_table_name, and a routine, trigger or event name is 1458 from check_routine_name, or
// 1059 from its check_ident_length when it runs past 64 characters. The
// action for table_ident calls the first two for a table named anywhere, in a query as well
// as DDL, so the answer does not change with a syntax error after the statement.
//
// Ref: table_ident, sp_name and st_select_lex::add_table_to_list in MariaDB 11.8
// sql/sql_yacc.yy and sql/sql_parse.cc; check_db_name and check_table_name in sql/table.cc.

const maxIdentifierChars = 64

func identifierNameRefused(name string) bool {
	return name == "" || strings.HasSuffix(name, " ") || utf8.RuneCountInString(name) > maxIdentifierChars
}

func refuseDatabaseName(name string, pos int) error {
	if identifierNameRefused(name) {
		return wrongDatabaseName(name, pos)
	}
	return nil
}

func refuseTableName(name string, pos int) error {
	if identifierNameRefused(name) {
		return wrongTableName(name, pos)
	}
	return nil
}

func wrongDatabaseName(name string, pos int) error {
	return &ParseError{Message: "Incorrect database name '" + name + "'", Position: pos, Code: 1102}
}

func wrongTableName(name string, pos int) error {
	return &ParseError{Message: "Incorrect table name '" + name + "'", Position: pos, Code: 1103}
}

func tooLongName(name string, pos int) error {
	return &ParseError{Message: "Identifier name '" + name + "' is too long", Position: pos, Code: 1059}
}

func refuseRoutineName(name string, pos int) error {
	if utf8.RuneCountInString(name) > maxIdentifierChars && !strings.HasSuffix(name, " ") {
		return tooLongName(name, pos)
	}
	if identifierNameRefused(name) {
		return &ParseError{Message: "Incorrect routine name '" + name + "'", Position: pos, Code: 1458}
	}
	return nil
}

// refuseTableRefName holds a table reference to check_db_name and check_table_name.
// qualified says whether it wrote a database, which an empty ref.Schema can't tell.
func refuseTableRefName(ref *nodes.TableRef, qualified bool, pos int) error {
	if qualified {
		if err := refuseDatabaseName(ref.Schema, pos); err != nil {
			return err
		}
	}
	return refuseTableName(ref.Name, pos)
}

// parseNamedRoutineRef reads sp_name into a TableRef, the way routines hold their name.
func (p *Parser) parseNamedRoutineRef() (*nodes.TableRef, error) {
	start := p.pos()
	qualified := p.peekNext().Type == '.'
	ref, err := p.parseUncheckedTableRef()
	if err != nil {
		return nil, err
	}
	if qualified {
		if err := refuseDatabaseName(ref.Schema, start); err != nil {
			return nil, err
		}
	}
	return ref, refuseRoutineName(ref.Name, start)
}

// parseSpName reads sp_name, [db.]name, for the statements that hold the two apart. A
// trigger and an event take a database as a routine does: `CREATE TRIGGER d.tr` and
// `DROP EVENT d.e` both parse.
func (p *Parser) parseSpName() (schema, name string, err error) {
	ref, err := p.parseNamedRoutineRef()
	if err != nil {
		return "", "", err
	}
	return ref.Schema, ref.Name, nil
}
