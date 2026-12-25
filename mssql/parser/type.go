// Package parser - type.go implements T-SQL data type parsing.
package parser

import (
	"strings"

	nodes "github.com/bytebase/omni/mssql/ast"
)

// parseDataType parses a T-SQL data type reference.
//
// Ref: https://learn.microsoft.com/en-us/sql/t-sql/data-types/data-types-transact-sql
//
//	data_type = [ schema_name '.' ] type_name [ '(' length ')' | '(' precision ',' scale ')' | '(' MAX ')'
//	            | '(' [ CONTENT | DOCUMENT ] xml_schema_collection ')' ]
//	type_name = INT | BIGINT | SMALLINT | TINYINT | BIT
//	          | FLOAT | REAL | DECIMAL | NUMERIC | MONEY | SMALLMONEY
//	          | CHAR | VARCHAR | NCHAR | NVARCHAR | TEXT | NTEXT
//	          | BINARY | VARBINARY | IMAGE
//	          | DATE | DATETIME | DATETIME2 | SMALLDATETIME | DATETIMEOFFSET | TIME
//	          | UNIQUEIDENTIFIER | XML | SQL_VARIANT | GEOGRAPHY | GEOMETRY | HIERARCHYID
//	          | user_defined_type
func (p *Parser) parseDataType() (*nodes.DataType, error) {
	loc := p.pos()
	if p.collectMode() {
		p.addRuleCandidate("type_name")
		return nil, errCollecting
	}

	national := false
	// A type name is an identifier, which a reserved word is not unless
	// quoted (scalarDataType, TSql160.g:30159): SQL Server reads
	// `ADD a NULL` as a column with no type (Msg 173). DOUBLE PRECISION and
	// NATIONAL { CHAR | CHARACTER | TEXT } [ VARYING ] start with reserved
	// words (doubleDataType, TSql160.g:30283; sqlDataTypeWithNational,
	// TSql160.g:30192).
	switch {
	case p.cur.Type == kwDOUBLE:
		return p.parseDoublePrecisionType(loc)
	case p.cur.Type == kwNATIONAL:
		p.advance() // NATIONAL
		if !p.isIdentLike() {
			return nil, p.syntaxErrorAtCur()
		}
		national = true
	case !p.isIdentLike():
		return nil, nil
	}
	name := p.cur.Str
	p.advance()

	dt := &nodes.DataType{
		Name: name,
		Loc:  nodes.Loc{Start: loc, End: -1},
	}

	// Check for schema-qualified type: schema.typename, whose second name is
	// required: DECLARE @a a. is Msg 102 (measured).
	if p.cur.Type == '.' {
		p.advance()
		dt.Schema = name
		if !p.isIdentLike() {
			return nil, p.syntaxErrorAtCur()
		}
		dt.Name = p.cur.Str
		p.advance()
	}

	// NATIONAL takes CHAR, CHARACTER and TEXT, and VARYING follows CHAR,
	// CHARACTER, NCHAR and BINARY; SQL Server refuses NATIONAL VARCHAR and
	// VARCHAR VARYING (Msg 102). The actions of sqlDataTypeWithNational and
	// sqlDataTypeWithoutNational (TSql160.g:30192, TSql160.g:30224) check
	// the name.
	base := strings.ToUpper(dt.Name)
	if national {
		if base != "CHAR" && base != "CHARACTER" && base != "TEXT" {
			return nil, p.syntaxErrorAtCur()
		}
		dt.Name = "NATIONAL " + dt.Name
	}
	if p.cur.Type == kwVARYING {
		if base != "CHAR" && base != "CHARACTER" && (national || base != "NCHAR" && base != "BINARY") {
			return nil, p.syntaxErrorAtCur()
		}
		p.advance()
		dt.Name += " VARYING"
	}

	// SQL Server reads XML(1) as a type with a length, which it refuses once
	// it runs, and dbo.XML(a) as it does XML(a) (measured, compat.tsv).
	if next := p.peekNext().Type; p.cur.Type == '(' && base == "XML" && next != tokICONST {
		if err := p.parseXMLSchemaCollection(dt); err != nil {
			return nil, err
		}
		dt.Loc.End = p.prevEnd()
		return dt, nil
	}

	// Check for (precision[, scale]) or (MAX) or (length). The parameters are
	// dataTypeParametersOpt's MAX or integer [, integer]: SQL Server refuses
	// DECLARE @a a(a), a(), a(MAXDOP) and a(1,) with Msg 102 (measured).
	if p.cur.Type == '(' {
		p.advance()
		if p.cur.Type == kwMAX {
			dt.MaxLength = true
			p.advance()
		} else {
			length, err := p.parseTypeParameter()
			if err != nil {
				return nil, err
			}
			dt.Length = length
			if _, ok := p.match(','); ok {
				scale, err := p.parseTypeParameter()
				if err != nil {
					return nil, err
				}
				dt.Scale = scale
				dt.Precision = dt.Length
				dt.Length = nil
			}
		}
		if _, err := p.expect(')'); err != nil {
			return nil, err
		}
	}

	dt.Loc.End = p.prevEnd()
	return dt, nil
}

// parseXMLSchemaCollection parses ( [ CONTENT | DOCUMENT ] [ schema. ] name )
// after XML (xmlDataType, TSql160.g:30131), with ( the current token. CONTENT
// and DOCUMENT are the option unless a period follows: SQL Server refuses
// XML(DOCUMENT), and XML(DOCUMENT.a) names a schema (measured, compat.tsv).
func (p *Parser) parseXMLSchemaCollection(dt *nodes.DataType) error {
	p.advance() // (
	if p.peekNext().Type != '.' {
		if word := p.tableWordIn("CONTENT", "DOCUMENT"); word != "" {
			dt.XMLDocument = word == "DOCUMENT"
			p.advance()
		}
	}
	name, ok := p.parseIdentifier()
	if !ok {
		return p.syntaxErrorAtCur()
	}
	dt.XMLCollection = name
	if _, ok := p.match('.'); ok {
		if name, ok = p.parseIdentifier(); !ok {
			return p.syntaxErrorAtCur()
		}
		dt.XMLCollectionSchema, dt.XMLCollection = dt.XMLCollection, name
	}
	_, err := p.expect(')')
	return err
}

// parseTypeParameter parses one integer parameter of a data type, the
// integer of dataTypeParametersOpt (TSql160.g:30301).
func (p *Parser) parseTypeParameter() (nodes.ExprNode, error) {
	if p.cur.Type != tokICONST {
		return nil, p.syntaxErrorAtCur()
	}
	tok := p.advance()
	return &nodes.Literal{
		Type: nodes.LitInteger,
		Ival: tok.Ival,
		Str:  tok.Str,
		Loc:  nodes.Loc{Start: tok.Loc, End: p.prevEnd()},
	}, nil
}

// parseDoublePrecisionType parses DOUBLE PRECISION [ ( { MAX | integer } ) ]
// (doubleDataType, TSql160.g:30283), with DOUBLE the current token.
func (p *Parser) parseDoublePrecisionType(loc int) (*nodes.DataType, error) {
	p.advance() // DOUBLE
	if p.cur.Type != kwPRECISION {
		return nil, p.syntaxErrorAtCur()
	}
	p.advance() // PRECISION
	dt := &nodes.DataType{Name: "DOUBLE PRECISION", Loc: nodes.Loc{Start: loc, End: -1}}
	if p.cur.Type == '(' {
		p.advance()
		switch p.cur.Type {
		case kwMAX:
			dt.MaxLength = true
			p.advance()
		case tokICONST:
			dt.Length = &nodes.Literal{Type: nodes.LitInteger, Ival: p.cur.Ival, Str: p.cur.Str, Loc: nodes.Loc{Start: p.cur.Loc, End: p.cur.End}}
			p.advance()
		default:
			return nil, p.syntaxErrorAtCur()
		}
		if _, err := p.expect(')'); err != nil {
			return nil, err
		}
	}
	dt.Loc.End = p.prevEnd()
	return dt, nil
}
