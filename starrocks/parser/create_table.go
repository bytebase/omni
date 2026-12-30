package parser

import (
	"fmt"
	"strings"

	"github.com/bytebase/omni/starrocks/ast"
)

// parseCreateTable parses a CREATE TABLE statement. The CREATE keyword has
// already been consumed by the caller. cur may be kwEXTERNAL, kwTEMPORARY,
// or kwTABLE on entry.
//
// Syntax:
//
//	CREATE [EXTERNAL] [TEMPORARY] TABLE [IF NOT EXISTS] name
//	    (column_defs [, index_defs]) | LIKE other_table
//	    [ENGINE = name]
//	    [AGGREGATE|UNIQUE|DUPLICATE KEY (cols) [CLUSTER BY (cols)]]
//	    [COMMENT 'text']
//	    [PARTITION BY ...]
//	    [DISTRIBUTED BY HASH(cols)|RANDOM [BUCKETS n|AUTO]]
//	    [ROLLUP (...)]
//	    [PROPERTIES (...)]
//	    [BROKER ext_properties]
//	    [AS query]
func (p *Parser) parseCreateTable() (ast.Node, error) {
	startLoc := p.prev.Loc // loc of CREATE token

	stmt := &ast.CreateTableStmt{}

	// Optional EXTERNAL
	if p.cur.Kind == kwEXTERNAL {
		stmt.External = true
		p.advance()
	}

	// Optional TEMPORARY
	if p.cur.Kind == kwTEMPORARY {
		stmt.Temporary = true
		p.advance()
	}

	// TABLE keyword
	if _, err := p.expect(kwTABLE); err != nil {
		return nil, err
	}

	// Optional IF NOT EXISTS
	if p.cur.Kind == kwIF {
		p.advance() // consume IF
		if _, err := p.expect(kwNOT); err != nil {
			return nil, err
		}
		if _, err := p.expect(kwEXISTS); err != nil {
			return nil, err
		}
		stmt.IfNotExists = true
	}

	// Table name
	name, err := p.parseMultipartIdentifier()
	if err != nil {
		return nil, err
	}
	stmt.Name = name

	// Check for LIKE (CREATE TABLE ... LIKE other_table)
	if p.cur.Kind == kwLIKE {
		p.advance() // consume LIKE
		likeName, err := p.parseMultipartIdentifier()
		if err != nil {
			return nil, err
		}
		stmt.Like = likeName
		stmt.Loc = startLoc.Merge(ast.NodeLoc(likeName))
		return stmt, nil
	}

	// Check for CTAS without column defs: CREATE TABLE t [PROPERTIES(...)] AS SELECT ...
	// or CREATE TABLE t (col_list) ...
	if p.cur.Kind == int('(') {
		// Column definitions
		if err := p.parseColumnDefsBlock(stmt); err != nil {
			return nil, err
		}
	}

	// Parse optional trailing clauses in any order.
	if err := p.parseCreateTableClauses(stmt); err != nil {
		return nil, err
	}

	// A column-name list (no column types) is valid ONLY as CTAS — it requires
	// an AS <query>. Without it the statement is invalid (StarRocks rejects it).
	// So does a table with no columns, no query and no LIKE: CREATE TABLE a.
	if (len(stmt.CTASColumns) > 0 || len(stmt.Indexes) > 0 && stmt.Columns == nil ||
		stmt.Columns == nil && stmt.Like == nil) && stmt.AsSelect == nil {
		return nil, &ParseError{
			Position: p.cur.Loc.Start, End: p.cur.Loc.End,
			Message: "column-name list requires AS <query> (CTAS)",
		}
	}

	// Compute location.
	stmt.Loc = startLoc.Merge(p.prev.Loc)
	return stmt, nil
}

// parseColumnDefsBlock parses the parenthesized column definitions block,
// including inline index definitions and trailing commas.
//
//	'(' column_def [, column_def]* [, index_def]* ')'
func (p *Parser) parseColumnDefsBlock(stmt *ast.CreateTableStmt) error {
	if _, err := p.expect(int('(')); err != nil {
		return err
	}

	// createTableAsSelectStatement's list may also hold indexes alone.
	if p.cur.Kind == kwINDEX {
		return p.parseCTASColumnNames(stmt)
	}

	// StarRocks CTAS column-name list: ( ident (, ident)* (, indexDesc)* ) AS query.
	// A CTAS column carries NO type/attributes, so its name is followed by `,`
	// or `)`; a full-def column name is followed by a type. The token sets are
	// disjoint, so a 2-token peek (first ident + the token after it) classifies
	// the whole block — no backtracking needed.
	if isIdentifierToken(p.cur.Kind) {
		if nx := p.peekNext().Kind; nx == int(',') || nx == int(')') {
			return p.parseCTASColumnNames(stmt)
		}
	}

	// '(' columnDesc (',' columnDesc)* (',' indexDesc)* ')' (StarRocks.g4:382):
	// at least one column, commas between items, indexes last. Table
	// constraints are read among the columns, as before.
	for {
		if p.cur.Kind == kwINDEX && len(stmt.Columns) > 0 {
			idx, err := p.parseInlineIndexDef()
			if err != nil {
				return err
			}
			stmt.Indexes = append(stmt.Indexes, idx)
		} else if len(stmt.Indexes) > 0 {
			return p.syntaxErrorAtCur()
		} else if p.cur.Kind == kwCONSTRAINT || p.cur.Kind == kwPRIMARY || p.cur.Kind == kwUNIQUE {
			// Table-level constraint
			constraint, err := p.parseTableConstraint()
			if err != nil {
				return err
			}
			stmt.Constraints = append(stmt.Constraints, constraint)
		} else {
			col, err := p.parseColumnDef()
			if err != nil {
				return err
			}
			stmt.Columns = append(stmt.Columns, col)
		}
		if p.cur.Kind != int(',') {
			break
		}
		p.advance() // consume ','
	}
	if len(stmt.Columns) == 0 {
		return p.syntaxErrorAtCur()
	}
	_, err := p.expect(int(')'))
	return err
}

// parseCTASColumnNames parses a StarRocks CTAS column-name list, with cur at the
// first identifier inside the already-consumed '(':
//
//	ident (, ident)* (, indexDesc)* ')'
//
// Names go to stmt.CTASColumns; trailing INDEX entries reuse the inline-index
// parser. The AS query tail is parsed later by parseCreateTableClauses.
func (p *Parser) parseCTASColumnNames(stmt *ast.CreateTableStmt) error {
	// identifier (',' identifier)* (',' indexDesc)* | indexDesc (',' indexDesc)*
	// (StarRocks.g4:490), comma-separated, indexes last.
	for {
		if p.cur.Kind == kwINDEX {
			idx, err := p.parseInlineIndexDef()
			if err != nil {
				return err
			}
			stmt.Indexes = append(stmt.Indexes, idx)
		} else if len(stmt.Indexes) > 0 {
			return p.syntaxErrorAtCur()
		} else {
			name, _, err := p.parseIdentifier()
			if err != nil {
				return err
			}
			stmt.CTASColumns = append(stmt.CTASColumns, name)
		}
		if p.cur.Kind != int(',') {
			break
		}
		p.advance() // consume ','
	}
	_, err := p.expect(int(')'))
	return err
}

// parseColumnDef parses a single column definition.
//
//	col_name data_type [KEY] [agg_type]
//	    [AS expr | NOT NULL | NULL] [AUTO_INCREMENT]
//	    [DEFAULT value] [ON UPDATE CURRENT_TIMESTAMP]
//	    [COMMENT 'str']
func (p *Parser) parseColumnDef() (*ast.ColumnDef, error) {
	startLoc := p.cur.Loc

	// Column name
	colName, _, err := p.parseIdentifier()
	if err != nil {
		return nil, err
	}

	// Data type
	colType, err := p.parseDataType()
	if err != nil {
		return nil, err
	}

	col := &ast.ColumnDef{
		Name: colName,
		Type: colType,
		Loc:  ast.Loc{Start: startLoc.Start, End: colType.Loc.End},
	}

	// Parse optional column attributes in flexible order.
	// Each attribute can appear at most once, and they can appear in various orders
	// based on the grammar.
	for {
		switch p.cur.Kind {
		case kwKEY:
			col.IsKey = true
			col.Loc.End = p.cur.Loc.End
			p.advance()
			continue

		case kwMAX, kwMIN, kwSUM, kwREPLACE, kwREPLACE_IF_NOT_NULL,
			kwHLL_UNION, kwBITMAP_UNION, kwQUANTILE_UNION, kwPERCENTILE_UNION, kwGENERIC:
			col.AggType = strings.ToUpper(p.cur.Str)
			col.Loc.End = p.cur.Loc.End
			p.advance()
			continue

		case kwAS:
			// generatedColumnDesc (StarRocks.g4:412) is AS expression, the only
			// generated-column form the grammar has: Doris's `GENERATED ALWAYS
			// AS (expr)` is not derived, and the pinned server refuses it. The
			// expression may be parenthesized — AS (a+b) — or not — AS abs(a) /
			// AS a + b; parseExpr handles both, so don't mandate outer parens.
			p.advance() // consume AS
			expr, err := p.parseExpr()
			if err != nil {
				return nil, err
			}
			col.Generated = expr
			col.Loc.End = ast.NodeLoc(expr).End
			continue

		case kwNOT:
			// NOT NULL
			p.advance()
			if _, err := p.expect(kwNULL); err != nil {
				return nil, err
			}
			b := false
			col.Nullable = &b
			col.Loc.End = p.prev.Loc.End
			continue

		case kwNULL:
			b := true
			col.Nullable = &b
			col.Loc.End = p.cur.Loc.End
			p.advance()
			continue

		case kwAUTO_INCREMENT:
			col.AutoInc = true
			col.Loc.End = p.cur.Loc.End
			p.advance()
			// Optional (initial_value)
			if p.cur.Kind == int('(') {
				p.advance()
				if p.cur.Kind == tokInt {
					p.advance()
				}
				if _, err := p.expect(int(')')); err != nil {
					return nil, err
				}
				col.Loc.End = p.prev.Loc.End
			}
			continue

		case kwDEFAULT:
			p.advance() // consume DEFAULT
			def, err := p.parseDefaultValue()
			if err != nil {
				return nil, err
			}
			col.Default = def
			col.Loc.End = ast.NodeLoc(def).End
			continue

		case kwON:
			// ON UPDATE CURRENT_TIMESTAMP
			p.advance() // consume ON
			if _, err := p.expect(kwUPDATE); err != nil {
				return nil, err
			}
			if p.cur.Kind != kwCURRENT_TIMESTAMP {
				return nil, p.syntaxErrorAtCur()
			}
			col.OnUpdate = "CURRENT_TIMESTAMP"
			col.Loc.End = p.cur.Loc.End
			p.advance()
			// Optional precision: (n)
			if p.cur.Kind == int('(') {
				p.advance()
				if p.cur.Kind == tokInt {
					p.advance()
				}
				closeTok, err := p.expect(int(')'))
				if err != nil {
					return nil, err
				}
				col.Loc.End = closeTok.Loc.End
			}
			continue

		case kwCOMMENT:
			p.advance()
			if p.cur.Kind != tokString {
				return nil, p.syntaxErrorAtCur()
			}
			col.Comment = p.cur.Str
			col.Loc.End = p.cur.Loc.End
			p.advance()
			continue
		}
		break
	}

	return col, nil
}

// parseDefaultValue parses the value after DEFAULT keyword.
// Supports: NULL, integers, decimals, string literals, CURRENT_DATE,
// CURRENT_TIMESTAMP with optional precision, and a parenthesized expression.
// Doris also takes PI, E and BITMAP_EMPTY() here; StarRocksLex.g4 has no token
// for any of the three and the 3.4.10 server answers DEFAULT PI with a syntax
// error at PI, so they are not read.
func (p *Parser) parseDefaultValue() (ast.Node, error) {
	switch p.cur.Kind {
	case kwNULL:
		tok := p.advance()
		return &ast.Literal{Kind: ast.LitNull, Value: "NULL", Loc: tok.Loc}, nil

	case kwCURRENT_DATE:
		tok := p.advance()
		return &ast.FuncCallExpr{
			Name: &ast.ObjectName{Parts: []string{"CURRENT_DATE"}, Loc: tok.Loc},
			Loc:  tok.Loc,
		}, nil

	case kwCURRENT_TIMESTAMP:
		tok := p.advance()
		fc := &ast.FuncCallExpr{
			Name: &ast.ObjectName{Parts: []string{"CURRENT_TIMESTAMP"}, Loc: tok.Loc},
			Loc:  tok.Loc,
		}
		// Optional precision: (n)
		if p.cur.Kind == int('(') {
			p.advance()
			if p.cur.Kind == tokInt {
				fc.Args = append(fc.Args, &ast.Literal{
					Kind: ast.LitInt, Value: p.cur.Str, Loc: p.cur.Loc,
				})
				p.advance()
			}
			closeTok, err := p.expect(int(')'))
			if err != nil {
				return nil, err
			}
			fc.Loc.End = closeTok.Loc.End
		}
		return fc, nil

	case int('-'):
		// Negative number: -INTEGER_VALUE or -DECIMAL_VALUE
		minusTok := p.advance()
		if p.cur.Kind == tokInt {
			valTok := p.advance()
			return &ast.Literal{
				Kind:  ast.LitInt,
				Value: "-" + valTok.Str,
				Loc:   ast.Loc{Start: minusTok.Loc.Start, End: valTok.Loc.End},
			}, nil
		}
		if p.cur.Kind == tokFloat {
			valTok := p.advance()
			return &ast.Literal{
				Kind:  ast.LitFloat,
				Value: "-" + valTok.Str,
				Loc:   ast.Loc{Start: minusTok.Loc.Start, End: valTok.Loc.End},
			}, nil
		}
		return nil, p.syntaxErrorAtCur()

	case tokInt:
		tok := p.advance()
		return &ast.Literal{Kind: ast.LitInt, Value: tok.Str, Loc: tok.Loc}, nil

	case tokFloat:
		tok := p.advance()
		return &ast.Literal{Kind: ast.LitFloat, Value: tok.Str, Loc: tok.Loc}, nil

	case tokString:
		tok := p.advance()
		return &ast.Literal{Kind: ast.LitString, Value: tok.Str, Loc: tok.Loc}, nil

	case int('('):
		// StarRocks parenthesized expression default: DEFAULT (uuid()), DEFAULT (expr).
		p.advance() // consume (
		expr, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(int(')')); err != nil {
			return nil, err
		}
		return expr, nil

	default:
		return nil, &ParseError{
			Position: p.cur.Loc.Start, End: p.cur.Loc.End,
			Message: fmt.Sprintf("expected DEFAULT value, got %q", p.cur.Str),
		}
	}
}

// parseInlineIndexDef parses an inline INDEX definition in CREATE TABLE.
//
//	INDEX [IF NOT EXISTS] name (col1, col2, ...) [USING type] [PROPERTIES(...)] [COMMENT 'str']
func (p *Parser) parseInlineIndexDef() (*ast.IndexDef, error) {
	startLoc := p.cur.Loc
	p.advance() // consume INDEX

	idx := &ast.IndexDef{
		Loc: startLoc,
	}

	// Optional IF NOT EXISTS
	if p.cur.Kind == kwIF {
		p.advance()
		if _, err := p.expect(kwNOT); err != nil {
			return nil, err
		}
		if _, err := p.expect(kwEXISTS); err != nil {
			return nil, err
		}
		idx.IfNotExists = true
	}

	// Index name
	name, _, err := p.parseIdentifier()
	if err != nil {
		return nil, err
	}
	idx.Name = name

	// Column list: (col1, col2, ...)
	if _, err := p.expect(int('(')); err != nil {
		return nil, err
	}
	cols, err := p.parseIdentifierList()
	if err != nil {
		return nil, err
	}
	closeTok, err := p.expect(int(')'))
	if err != nil {
		return nil, err
	}
	idx.Columns = cols
	idx.Loc.End = closeTok.Loc.End

	// Optional USING index_type
	if p.cur.Kind == kwUSING {
		p.advance()
		if !isIndexTypeToken(p.cur.Kind) {
			return nil, p.syntaxErrorAtCur()
		}
		idx.IndexType = strings.ToLower(p.cur.Str)
		idx.Loc.End = p.cur.Loc.End
		p.advance()
	}

	// Optional index property list: PROPERTIES("k"="v", ...) or the StarRocks
	// bare form ("k"="v", ...) immediately after the index type.
	if p.cur.Kind == kwPROPERTIES {
		props, err := p.parseProperties()
		if err != nil {
			return nil, err
		}
		idx.Properties = props
		idx.Loc.End = p.prev.Loc.End
	} else if idx.IndexType != "" && p.cur.Kind == int('(') {
		// The bare property list is only valid AFTER an index type
		// (grammar: indexType propertyList?) — not on its own.
		props, err := p.parsePropertyList()
		if err != nil {
			return nil, err
		}
		idx.Properties = props
		idx.Loc.End = p.prev.Loc.End
	}

	// Optional COMMENT
	if p.cur.Kind == kwCOMMENT {
		p.advance()
		if p.cur.Kind != tokString {
			return nil, p.syntaxErrorAtCur()
		}
		idx.Comment = p.cur.Str
		idx.Loc.End = p.cur.Loc.End
		p.advance()
	}

	return idx, nil
}

// parseTableConstraint parses a table-level constraint.
//
//	[CONSTRAINT name] PRIMARY KEY (col1, col2, ...)
//	[CONSTRAINT name] UNIQUE [KEY] (col1, col2, ...)
func (p *Parser) parseTableConstraint() (*ast.TableConstraint, error) {
	startLoc := p.cur.Loc
	tc := &ast.TableConstraint{Loc: startLoc}

	// Optional CONSTRAINT name
	if p.cur.Kind == kwCONSTRAINT {
		p.advance()
		name, _, err := p.parseIdentifier()
		if err != nil {
			return nil, err
		}
		tc.Name = name
	}

	switch p.cur.Kind {
	case kwPRIMARY:
		p.advance() // consume PRIMARY
		if _, err := p.expect(kwKEY); err != nil {
			return nil, err
		}
		tc.Type = ast.ConstraintPrimaryKey
	case kwUNIQUE:
		p.advance()    // consume UNIQUE
		p.match(kwKEY) // optional KEY
		tc.Type = ast.ConstraintUnique
	default:
		return nil, p.syntaxErrorAtCur()
	}

	// Column list
	if _, err := p.expect(int('(')); err != nil {
		return nil, err
	}
	cols, err := p.parseIdentifierList()
	if err != nil {
		return nil, err
	}
	closeTok, err := p.expect(int(')'))
	if err != nil {
		return nil, err
	}
	tc.Columns = cols
	tc.Loc.End = closeTok.Loc.End

	return tc, nil
}

// isCreateTableLikeShape reports whether what stmt holds so far is what
// createTableLikeStatement (StarRocks.g4:565) takes before LIKE: at most a
// partition, a distribution and properties.
func isCreateTableLikeShape(stmt *ast.CreateTableStmt) bool {
	return stmt.Columns == nil && stmt.CTASColumns == nil && stmt.Indexes == nil &&
		stmt.Constraints == nil && stmt.KeyDesc == nil && stmt.Rollup == nil &&
		stmt.Engine == "" && stmt.Comment == "" && stmt.OrderBy == nil
}

// parseCreateTableClauses parses the optional trailing clauses of CREATE TABLE
// in flexible order.
// ctasClauseRank orders createTableAsSelectStatement's clauses
// (StarRocks.g4:488-497): keyDesc, comment, partition, distribution, orderBy,
// properties, AS. A rank of 0 is a clause the production does not take.
func ctasClauseRank(kind TokenKind) int {
	switch kind {
	case kwAGGREGATE, kwUNIQUE, kwDUPLICATE, kwPRIMARY:
		return 1
	case kwCOMMENT:
		return 2
	case kwPARTITION:
		return 3
	case kwDISTRIBUTED:
		return 4
	case kwORDER:
		return 5
	case kwPROPERTIES:
		return 6
	case kwAS:
		return 7
	}
	return 0
}

func (p *Parser) parseCreateTableClauses(stmt *ast.CreateTableStmt) error {
	lastRank := 0
	for {
		if p.strictCTAS {
			rank := ctasClauseRank(p.cur.Kind)
			if rank == 0 {
				switch p.cur.Kind {
				case kwENGINE, kwROLLUP, kwBROKER, kwLIKE, kwAUTO:
					return p.syntaxErrorAtCur()
				}
			} else if rank <= lastRank {
				return p.syntaxErrorAtCur()
			} else {
				lastRank = rank
			}
		}
		switch p.cur.Kind {
		case kwENGINE:
			p.advance() // consume ENGINE
			if _, err := p.expect(int('=')); err != nil {
				return err
			}
			engineName, _, err := p.parseIdentifier()
			if err != nil {
				return err
			}
			stmt.Engine = engineName
			continue

		case kwAGGREGATE, kwUNIQUE, kwDUPLICATE, kwPRIMARY:
			keyDesc, err := p.parseKeyDesc()
			if err != nil {
				return err
			}
			stmt.KeyDesc = keyDesc
			// Optional CLUSTER BY (cols) -- skip for now. CTAS's keyDesc ends
			// at its identifier list, so strictCTAS refuses the suffix.
			if p.cur.Kind == kwCLUSTER {
				if p.strictCTAS {
					return p.syntaxErrorAtCur()
				}
				p.advance()
				if _, err := p.expect(kwBY); err != nil {
					return err
				}
				if _, err := p.expect(int('(')); err != nil {
					return err
				}
				if _, err := p.parseIdentifierList(); err != nil {
					return err
				}
				if _, err := p.expect(int(')')); err != nil {
					return err
				}
			}
			continue

		case kwCOMMENT:
			p.advance()
			if p.cur.Kind != tokString {
				return p.syntaxErrorAtCur()
			}
			stmt.Comment = p.cur.Str
			p.advance()
			continue

		case kwAUTO:
			// AUTO PARTITION BY ...
			partDesc, err := p.parsePartitionBy()
			if err != nil {
				return err
			}
			stmt.PartitionBy = partDesc
			continue

		case kwPARTITION:
			partDesc, err := p.parsePartitionBy()
			if err != nil {
				return err
			}
			if p.strictCTAS {
				for _, item := range partDesc.Partitions {
					switch partDesc.Type {
					case "RANGE":
						if item.FromStep || len(item.InValues) > 0 ||
							(item.ValuesChecked && !item.ValuesValid) ||
							(!item.IsMaxValue && len(item.Values) == 0 && !item.IsStep) {
							return p.syntaxErrorAtCur()
						}
					case "LIST":
						if len(item.InValues) == 0 || !item.InValuesValid ||
							item.IsMaxValue || len(item.Values) > 0 || item.IsStep {
							return p.syntaxErrorAtCur()
						}
					}
					if item.IsStep && !item.FromStep && item.IntervalUnit != "" &&
						!isTaskIntervalUnit(item.IntervalUnit) {
						return p.syntaxErrorAtCur()
					}
				}
			}
			stmt.PartitionBy = partDesc
			continue

		case kwDISTRIBUTED:
			distDesc, err := p.parseDistributedBy()
			if err != nil {
				return err
			}
			stmt.DistributedBy = distDesc
			continue

		case kwROLLUP:
			rollups, err := p.parseRollup()
			if err != nil {
				return err
			}
			stmt.Rollup = rollups
			continue

		case kwPROPERTIES:
			props, err := p.parseProperties()
			if err != nil {
				return err
			}
			stmt.Properties = props
			continue

		case kwBROKER:
			// BROKER ext_properties (StarRocks.g4:2703), where extProperties
			// is BROKER properties: a bare BROKER is incomplete.
			p.advance() // consume BROKER
			if p.cur.Kind != kwPROPERTIES {
				return p.syntaxErrorAtCur()
			}
			props, err := p.parseProperties()
			if err != nil {
				return err
			}
			stmt.BrokerProperties = props
			continue

		case kwAS:
			// AS query (CTAS)
			p.advance() // consume AS
			rawQuery, err := p.parseRawQuery()
			if err != nil {
				return err
			}
			stmt.AsSelect = rawQuery
			continue
		}

		// orderByDesc (StarRocks.g4:436): ORDER BY identifierList
		if p.cur.Kind == kwORDER {
			p.advance() // consume ORDER
			if _, err := p.expect(kwBY); err != nil {
				return err
			}
			if _, err := p.expect(int('(')); err != nil {
				return err
			}
			cols, err := p.parseIdentifierList()
			if err != nil {
				return err
			}
			if _, err := p.expect(int(')')); err != nil {
				return err
			}
			stmt.OrderBy = cols
			continue
		}

		// createTableLikeStatement (StarRocks.g4:565): partitionDesc?
		// distributionDesc? properties? LIKE qualifiedName, ending it.
		if p.cur.Kind == kwLIKE && isCreateTableLikeShape(stmt) {
			p.advance() // consume LIKE
			likeName, err := p.parseMultipartIdentifier()
			if err != nil {
				return err
			}
			stmt.Like = likeName
			return nil
		}

		// StarRocks's CTAS needs AS (StarRocks.g4:497): CREATE TABLE a SELECT
		// ... is refused.
		break
	}
	return nil
}

// parseKeyDesc parses: AGGREGATE|UNIQUE|DUPLICATE KEY (col1, col2, ...)
func (p *Parser) parseKeyDesc() (*ast.KeyDesc, error) {
	startLoc := p.cur.Loc
	keyType := strings.ToUpper(p.cur.Str)
	p.advance() // consume AGGREGATE/UNIQUE/DUPLICATE

	if _, err := p.expect(kwKEY); err != nil {
		return nil, err
	}

	if _, err := p.expect(int('(')); err != nil {
		return nil, err
	}
	cols, err := p.parseIdentifierList()
	if err != nil {
		return nil, err
	}
	closeTok, err := p.expect(int(')'))
	if err != nil {
		return nil, err
	}

	return &ast.KeyDesc{
		Type:    keyType,
		Columns: cols,
		Loc:     ast.Loc{Start: startLoc.Start, End: closeTok.Loc.End},
	}, nil
}

// parsePartitionBy parses:
//
//	[AUTO] PARTITION BY [RANGE|LIST] (col_or_func, ...) (partition_defs...)
func (p *Parser) parsePartitionBy() (*ast.PartitionDesc, error) {
	startLoc := p.cur.Loc
	pd := &ast.PartitionDesc{
		Loc: startLoc,
	}

	// Optional AUTO
	if p.cur.Kind == kwAUTO {
		pd.Auto = true
		p.advance()
	}

	// PARTITION BY
	if _, err := p.expect(kwPARTITION); err != nil {
		return nil, err
	}
	if _, err := p.expect(kwBY); err != nil {
		return nil, err
	}

	// Optional RANGE or LIST
	explicitType := false
	switch p.cur.Kind {
	case kwRANGE:
		pd.Type = "RANGE"
		pd.RangeExplicit = true
		explicitType = true
		p.advance()
	case kwLIST:
		pd.Type = "LIST"
		explicitType = true
		p.advance()
	default:
		// Type may be inferred from context (AUTO partition can omit it)
		pd.Type = "RANGE" // default for AUTO and function forms
	}

	// partitionDesc (StarRocks.g4:2593) names its columns after BY; the
	// parenthesized list is the form omni reads, so PARTITION BY with
	// nothing after it is refused.
	if p.cur.Kind != int('(') {
		// LIST takes identifierList only; RANGE may take a primary expression,
		// and a keywordless clause may take a partitionExpr.
		if explicitType && pd.Type == "LIST" {
			return nil, p.syntaxErrorAtCur()
		}
		// FUNCTION call or partition expression: PARTITION BY functionCall
		// or PARTITION BY partitionExpr (',' partitionExpr)*. RANGE takes
		// any primaryExpression (StarRocks.g4:2595), CURRENT_USER among them.
		if !isPartitionExprStart(p.cur.Kind) && !(explicitType && isNilaryFunctionKeyword(p.cur.Kind)) {
			return nil, p.syntaxErrorAtCur()
		}
		for {
			start := p.cur.Loc.Start
			var expr ast.Node
			var err error
			if explicitType && p.rangeScalarBeforeDefinitions() {
				// RANGE c (definitions): c is a column, not a function call.
				name, loc, idErr := p.parseIdentifier()
				if idErr != nil {
					return nil, idErr
				}
				expr = &ast.ColumnRef{Name: &ast.ObjectName{Parts: []string{name}, Loc: loc}, Loc: loc}
			} else if explicitType && p.nilaryBeforeDefinitions() {
				// RANGE CURRENT_USER () with nothing after: the () is the
				// definition list, as the parentheses after CURRENT_USER are
				// optional (StarRocks.g4:2482).
				tok := p.advance()
				expr = &ast.FuncCallExpr{Name: &ast.ObjectName{Parts: []string{strings.ToUpper(tok.Str)}, Loc: tok.Loc}, Loc: tok.Loc}
			} else {
				// RANGE takes a primaryExpression, and partitionExpr is an
				// identifier or a functionCall (StarRocks.g4:2588), so no
				// operator follows: `PARTITION BY a LIKE b` is
				// createTableLikeStatement's LIKE.
				expr, err = p.parsePrimaryExpr()
			}
			if err != nil {
				return nil, err
			}
			if explicitType {
				if _, ok := expr.(*ast.ColumnRef); ok {
					pd.RangeScalar = true
				}
			} else {
				// partitionExpr is only a single identifier or a function call.
				switch v := expr.(type) {
				case *ast.ColumnRef:
					if v.Name == nil || len(v.Name.Parts) != 1 {
						return nil, p.syntaxErrorAtCur()
					}
				case *ast.FuncCallExpr:
				default:
					return nil, p.syntaxErrorAtCur()
				}
			}
			end := p.prev.Loc.End
			pd.FuncExprs = append(pd.FuncExprs, strings.TrimSpace(p.input[start-p.baseOffset:end-p.baseOffset]))
			if explicitType || p.cur.Kind != int(',') {
				break
			}
			p.advance() // consume ','
		}
		pd.Loc.End = p.prev.Loc.End
	} else {
		// Parse partition column/function list: (col1, func(col2), ...)
		cols, funcs, err := p.parseIdentityOrFunctionList()
		if err != nil {
			return nil, err
		}
		if !explicitType && len(funcs) > 0 {
			return nil, p.syntaxErrorAtCur()
		}
		pd.Columns = cols
		pd.FuncExprs = funcs
		pd.Loc.End = p.prev.Loc.End
		if !explicitType && !pd.Auto {
			// A keywordless identifier list is the grammar's LIST alternative.
			pd.Type = "LIST"
		}
	}

	// Parse partition definitions: (...)
	if p.cur.Kind == int('(') {
		pd.HasDefinitions = true
		p.advance() // consume '('
		for p.cur.Kind != int(')') && p.cur.Kind != tokEOF {
			item, err := p.parsePartitionItem()
			if err != nil {
				return nil, err
			}
			pd.Partitions = append(pd.Partitions, item)

			if p.cur.Kind == int(',') {
				p.advance()
				if p.strictCTAS && (p.cur.Kind == int(')') || p.cur.Kind == tokEOF) {
					return nil, p.syntaxErrorAtCur()
				}
				continue
			}
			if p.strictCTAS && p.cur.Kind != int(')') && p.cur.Kind != tokEOF {
				return nil, p.syntaxErrorAtCur()
			}
			break
		}
		closeTok, err := p.expect(int(')'))
		if err != nil {
			return nil, err
		}
		pd.Loc.End = closeTok.Loc.End
	} else if pd.RangeExplicit {
		// PARTITION BY RANGE takes its definition list, empty or not
		// (StarRocks.g4:2594-2595).
		return nil, p.syntaxErrorAtCur()
	}

	return pd, nil
}

// isNilaryFunctionKeyword reports whether kind is a function word whose
// parentheses are optional (StarRocks.g4:2482-2491).
func isNilaryFunctionKeyword(kind TokenKind) bool {
	switch kind {
	case kwCURRENT_DATE, kwCURRENT_TIME, kwCURRENT_TIMESTAMP,
		kwCURRENT_USER, kwCURRENT_ROLE, kwLOCALTIME, kwLOCALTIMESTAMP:
		return true
	}
	return false
}

// nilaryBeforeDefinitions reports whether cur is such a word followed by
// () and no further '(': the () can then only be the definition list.
func (p *Parser) nilaryBeforeDefinitions() bool {
	if !isNilaryFunctionKeyword(p.cur.Kind) || p.peekNext().Kind != int('(') {
		return false
	}
	mark := p.save()
	defer p.restore(mark)
	p.advance() // consume the word
	p.advance() // consume '('
	if p.cur.Kind != int(')') {
		return false
	}
	p.advance() // consume ')'
	return p.cur.Kind != int('(')
}

// rangeScalarBeforeDefinitions reports whether an identifier at cur is the
// scalar RANGE expression and the following '(' opens the definition list,
// rather than the identifier's function-call arguments.
func (p *Parser) rangeScalarBeforeDefinitions() bool {
	if !isIdentifierToken(p.cur.Kind) || p.peekNext().Kind != int('(') {
		return false
	}
	mark := p.save()
	p.advance() // consume identifier
	p.advance() // consume '('
	next := p.cur.Kind
	p.restore(mark)
	return next == kwPARTITION || next == kwSTART || next == int(')')
}

// isTaskIntervalUnit reports whether unit is one of StarRocks's unitIdentifier
// values.
func isTaskIntervalUnit(unit string) bool {
	switch strings.ToUpper(unit) {
	case "YEAR", "MONTH", "WEEK", "DAY", "HOUR", "MINUTE", "SECOND",
		"QUARTER", "MILLISECOND", "MICROSECOND":
		return true
	}
	return false
}

// isPartitionExprStart reports whether kind can start a functionCall or
// partitionExpr.
func isPartitionExprStart(kind TokenKind) bool {
	return isIdentifierToken(kind) || kind == int('(') || kind == int('+') ||
		kind == int('-') || kind == tokString || kind == tokInt || kind == tokFloat
}

// parseIdentityOrFunctionList parses a parenthesized list of identifiers or
// function calls used in PARTITION BY clauses.
// Returns (columns, funcExprs) where funcExprs contains raw function text.
func (p *Parser) parseIdentityOrFunctionList() ([]string, []string, error) {
	if _, err := p.expect(int('(')); err != nil {
		return nil, nil, err
	}

	var cols []string
	var funcs []string

	for {
		// Check if it's a function call: identifier followed by '('
		if isIdentifierToken(p.cur.Kind) {
			next := p.peekNext()
			if next.Kind == int('(') {
				// Function call -- capture raw text
				funcStart := p.cur.Loc.Start
				p.advance() // consume function name
				p.advance() // consume '('
				depth := 1
				for depth > 0 && p.cur.Kind != tokEOF {
					if p.cur.Kind == int('(') {
						depth++
					} else if p.cur.Kind == int(')') {
						depth--
						if depth == 0 {
							break
						}
					}
					p.advance()
				}
				funcEnd := p.cur.Loc.End
				p.advance() // consume closing ')'
				// Loc values are absolute (shifted by baseOffset); subtract to index into local p.input.
				funcText := p.input[funcStart-p.baseOffset : funcEnd-p.baseOffset]
				funcs = append(funcs, strings.TrimSpace(funcText))
			} else {
				// Simple identifier
				ident, _, err := p.parseIdentifier()
				if err != nil {
					return nil, nil, err
				}
				cols = append(cols, ident)
			}
		} else {
			return nil, nil, p.syntaxErrorAtCur()
		}

		if p.cur.Kind != int(',') {
			break
		}
		p.advance() // consume ','
	}

	if _, err := p.expect(int(')')); err != nil {
		return nil, nil, err
	}

	return cols, funcs, nil
}

// parsePartitionItem parses a single partition definition.
func (p *Parser) parsePartitionItem() (*ast.PartitionItem, error) {
	startLoc := p.cur.Loc

	// Step partition: FROM (...) TO (...) INTERVAL n [unit]
	if p.cur.Kind == kwFROM {
		return p.parseStepPartition(startLoc)
	}

	// StarRocks batch range: START (...) END (...) EVERY (INTERVAL n [unit] | n)
	if p.cur.Kind == kwSTART {
		return p.parseBatchRangePartition(startLoc)
	}

	// Named partition: PARTITION [IF NOT EXISTS] name ...
	if p.cur.Kind != kwPARTITION {
		return nil, p.syntaxErrorAtCur()
	}
	p.advance() // consume PARTITION

	// Optional IF NOT EXISTS
	if p.cur.Kind == kwIF {
		p.advance()
		if _, err := p.expect(kwNOT); err != nil {
			return nil, err
		}
		if _, err := p.expect(kwEXISTS); err != nil {
			return nil, err
		}
	}

	// Partition name
	partName, _, err := p.parseIdentifier()
	if err != nil {
		return nil, err
	}

	item := &ast.PartitionItem{
		Name: partName,
		Loc:  startLoc,
	}

	// VALUES clause
	if p.cur.Kind == kwVALUES {
		p.advance() // consume VALUES

		switch p.cur.Kind {
		case kwLESS:
			// LESS THAN (values) | MAXVALUE
			p.advance() // consume LESS
			if _, err := p.expect(kwTHAN); err != nil {
				return nil, err
			}

			item.ValuesChecked = true
			if p.cur.Kind == kwMAXVALUE {
				item.IsMaxValue = true
				item.ValuesValid = true
				item.Loc.End = p.cur.Loc.End
				p.advance()
			} else {
				vals, endLoc, valid, err := p.parsePartitionValueListKind()
				if err != nil {
					return nil, err
				}
				item.Values = vals
				item.ValuesValid = valid
				item.Loc.End = endLoc
			}

		case kwIN:
			// IN ((val1, val2), (val3, val4)) or IN (val1, val2)
			p.advance() // consume IN
			inVals, endLoc, valid, err := p.parseInPartitionValues()
			if err != nil {
				return nil, err
			}
			item.InValues = inVals
			item.InValuesValid = valid
			item.Loc.End = endLoc

		case int('['):
			// Fixed range: [lower, upper)
			vals, endLoc, err := p.parseFixedRangePartition()
			if err != nil {
				return nil, err
			}
			item.Values = vals
			item.Loc.End = endLoc

		default:
			return nil, p.syntaxErrorAtCur()
		}

		// Optional partition properties: the grammar's
		//
		//	singleRangePartition : PARTITION (IF NOT EXISTS)? identifier VALUES partitionKeyDesc propertyList?
		//	propertyList         : '(' property (',' property)* ')'
		//	property             : key=string '=' value=string
		//
		// and the same propertyList? after a list partition's values. These
		// used to be skipped to the next ')' unread, so (), ("k"="v",) and
		// anything else at all parsed, and the properties never reached the
		// tree.
		if p.cur.Kind == int('(') {
			props, err := p.parsePropertyList()
			if err != nil {
				return nil, err
			}
			item.Properties = props
			item.Loc.End = p.prev.Loc.End
		}
	}

	// A property list belongs to the VALUES form. Without VALUES a '(' here
	// opens nothing the grammar has, and is left for the partition list to
	// reject: PARTITION p1 ("1") and PARTITION p1 ("k"="v") are engine
	// rejects (container-verified). Doris differs, since its list partitions
	// may leave VALUES IN out.
	return item, nil
}

// parseStepPartition parses: FROM (values) TO (values) INTERVAL n [unit]
func (p *Parser) parseStepPartition(startLoc ast.Loc) (*ast.PartitionItem, error) {
	p.advance() // consume FROM

	fromVals, _, err := p.parsePartitionValueList()
	if err != nil {
		return nil, err
	}

	if _, err := p.expect(kwTO); err != nil {
		return nil, err
	}

	toVals, _, err := p.parsePartitionValueList()
	if err != nil {
		return nil, err
	}

	item := &ast.PartitionItem{
		IsStep:     true,
		FromStep:   true,
		FromValues: fromVals,
		ToValues:   toVals,
		Loc:        startLoc,
	}

	if _, err := p.expect(kwINTERVAL); err != nil {
		return nil, err
	}

	// Interval amount
	if p.cur.Kind != tokInt {
		return nil, &ParseError{
			Position: p.cur.Loc.Start, End: p.cur.Loc.End,
			Message: fmt.Sprintf("expected integer interval amount, got %q", p.cur.Str),
		}
	}
	item.Interval = p.cur.Str
	item.Loc.End = p.cur.Loc.End
	p.advance()

	// Optional interval unit
	if p.cur.Kind == kwDAY || p.cur.Kind == kwWEEK || p.cur.Kind == kwMONTH ||
		p.cur.Kind == kwYEAR || p.cur.Kind == kwHOUR || p.cur.Kind == kwMINUTE ||
		p.cur.Kind == kwSECOND || p.cur.Kind == tokIdent {
		item.IntervalUnit = strings.ToUpper(p.cur.Str)
		item.Loc.End = p.cur.Loc.End
		p.advance()
	}

	return item, nil
}

// parseBatchRangePartition parses StarRocks batch range partitioning:
//
//	START (value) END (value) EVERY (INTERVAL n [unit] | n)
//
// This is the StarRocks spelling of doris's FROM..TO..INTERVAL stepped range,
// so it populates the same IsStep PartitionItem fields. The EVERY amount is
// parenthesized (unlike doris's bare INTERVAL).
func (p *Parser) parseBatchRangePartition(startLoc ast.Loc) (*ast.PartitionItem, error) {
	p.advance() // consume START

	fromVals, _, err := p.parsePartitionValueList()
	if err != nil {
		return nil, err
	}

	if _, err := p.expect(kwEND); err != nil {
		return nil, err
	}

	toVals, _, err := p.parsePartitionValueList()
	if err != nil {
		return nil, err
	}

	item := &ast.PartitionItem{
		IsStep:     true,
		FromValues: fromVals,
		ToValues:   toVals,
		Loc:        startLoc,
	}

	if _, err := p.expect(kwEVERY); err != nil {
		return nil, err
	}
	if _, err := p.expect(int('(')); err != nil {
		return nil, err
	}

	// EVERY (INTERVAL n [unit]) for date ranges, or EVERY (n) for numeric ranges.
	if p.cur.Kind == kwINTERVAL {
		p.advance()
	}
	if p.cur.Kind != tokInt {
		return nil, &ParseError{
			Position: p.cur.Loc.Start, End: p.cur.Loc.End,
			Message: fmt.Sprintf("expected integer interval amount, got %q", p.cur.Str),
		}
	}
	item.Interval = p.cur.Str
	item.Loc.End = p.cur.Loc.End
	p.advance()

	// Optional interval unit (date ranges).
	if p.cur.Kind == kwDAY || p.cur.Kind == kwWEEK || p.cur.Kind == kwMONTH ||
		p.cur.Kind == kwQUARTER || p.cur.Kind == kwYEAR || p.cur.Kind == kwHOUR ||
		p.cur.Kind == kwMINUTE || p.cur.Kind == kwSECOND || p.cur.Kind == tokIdent {
		item.IntervalUnit = strings.ToUpper(p.cur.Str)
		item.Loc.End = p.cur.Loc.End
		p.advance()
	}

	closeTok, err := p.expect(int(')'))
	if err != nil {
		return nil, err
	}
	item.Loc.End = closeTok.Loc.End

	return item, nil
}

// parsePartitionValueList parses: '(' value [, value]* ')'
// Returns the values as strings and the end byte offset.
func (p *Parser) parsePartitionValueList() ([]string, int, error) {
	vals, end, _, err := p.parsePartitionValueListKind()
	return vals, end, err
}

func (p *Parser) parsePartitionValueListKind() ([]string, int, bool, error) {
	if _, err := p.expect(int('(')); err != nil {
		return nil, 0, false, err
	}

	var vals []string
	valid := true
	for p.cur.Kind != int(')') && p.cur.Kind != tokEOF {
		if p.cur.Kind != tokString && p.cur.Kind != kwMAXVALUE {
			valid = false
		}
		val, err := p.parsePartitionValueDef()
		if err != nil {
			return nil, 0, false, err
		}
		vals = append(vals, val)

		if p.cur.Kind == int(',') {
			p.advance()
			if p.strictCTAS && p.cur.Kind == int(')') {
				return nil, 0, false, p.syntaxErrorAtCur()
			}
			continue
		}
		if p.strictCTAS && p.cur.Kind != int(')') && p.cur.Kind != tokEOF {
			return nil, 0, false, p.syntaxErrorAtCur()
		}
		break
	}

	closeTok, err := p.expect(int(')'))
	if err != nil {
		return nil, 0, false, err
	}

	return vals, closeTok.Loc.End, valid, nil
}

// parsePartitionValueDef parses a single partition value:
// [-] INTEGER | STRING | MAXVALUE | NULL
func (p *Parser) parsePartitionValueDef() (string, error) {
	switch p.cur.Kind {
	case kwMAXVALUE:
		tok := p.advance()
		return strings.ToUpper(tok.Str), nil
	case kwNULL:
		tok := p.advance()
		return strings.ToUpper(tok.Str), nil
	case tokString:
		tok := p.advance()
		return tok.Str, nil
	case tokInt:
		tok := p.advance()
		return tok.Str, nil
	case int('-'):
		p.advance() // consume '-'
		if p.cur.Kind == tokInt {
			tok := p.advance()
			return "-" + tok.Str, nil
		}
		if p.cur.Kind == tokFloat {
			tok := p.advance()
			return "-" + tok.Str, nil
		}
		return "", p.syntaxErrorAtCur()
	default:
		return "", &ParseError{
			Position: p.cur.Loc.Start, End: p.cur.Loc.End,
			Message: fmt.Sprintf("expected partition value, got %q", p.cur.Str),
		}
	}
}

// parseInPartitionValues parses IN partition values:
// '(' (value_list) [, (value_list)]* ')' or '(' value [, value]* ')'
func (p *Parser) parseInPartitionValues() ([][]string, int, bool, error) {
	if _, err := p.expect(int('(')); err != nil {
		return nil, 0, false, err
	}

	var result [][]string
	valid := true

	for p.cur.Kind != int(')') && p.cur.Kind != tokEOF {
		if p.cur.Kind == int('(') {
			// Parenthesized value list
			vals, _, listValid, err := p.parseListValueList()
			if err != nil {
				return nil, 0, false, err
			}
			valid = valid && listValid
			result = append(result, vals)
		} else {
			// Single value
			if p.cur.Kind != tokString && p.cur.Kind != kwNULL {
				valid = false
			}
			val, err := p.parsePartitionValueDef()
			if err != nil {
				return nil, 0, false, err
			}
			result = append(result, []string{val})
		}

		if p.cur.Kind == int(',') {
			p.advance()
			if p.strictCTAS && p.cur.Kind == int(')') {
				return nil, 0, false, p.syntaxErrorAtCur()
			}
			continue
		}
		if p.strictCTAS && p.cur.Kind != int(')') && p.cur.Kind != tokEOF {
			return nil, 0, false, p.syntaxErrorAtCur()
		}
		break
	}

	closeTok, err := p.expect(int(')'))
	if err != nil {
		return nil, 0, false, err
	}

	return result, closeTok.Loc.End, valid, nil
}

// parseListValueList parses a parenthesized list partition value list, whose
// entries are NULL or quoted strings.
func (p *Parser) parseListValueList() ([]string, int, bool, error) {
	if _, err := p.expect(int('(')); err != nil {
		return nil, 0, false, err
	}
	var vals []string
	valid := true
	for p.cur.Kind != int(')') && p.cur.Kind != tokEOF {
		if p.cur.Kind != tokString && p.cur.Kind != kwNULL {
			valid = false
		}
		val, err := p.parsePartitionValueDef()
		if err != nil {
			return nil, 0, false, err
		}
		vals = append(vals, val)
		if p.cur.Kind != int(',') {
			break
		}
		p.advance()
		if p.strictCTAS && p.cur.Kind == int(')') {
			return nil, 0, false, p.syntaxErrorAtCur()
		}
	}
	if len(vals) == 0 {
		return nil, 0, false, p.syntaxErrorAtCur()
	}
	closeTok, err := p.expect(int(')'))
	if err != nil {
		return nil, 0, false, err
	}
	return vals, closeTok.Loc.End, valid, nil
}

// parseFixedRangePartition parses: '[' lower_values ',' upper_values ')'
// This is for fixed range partition syntax like: VALUES [("2020-01-01"), ("2020-02-01"))
func (p *Parser) parseFixedRangePartition() ([]string, int, error) {
	// Consume '['
	p.advance()

	// Parse lower bound
	lowerVals, _, err := p.parsePartitionValueList()
	if err != nil {
		return nil, 0, err
	}

	if _, err := p.expect(int(',')); err != nil {
		return nil, 0, err
	}

	// Parse upper bound
	upperVals, _, err := p.parsePartitionValueList()
	if err != nil {
		return nil, 0, err
	}

	// Expect ')' (half-open interval)
	closeTok, err := p.expect(int(')'))
	if err != nil {
		return nil, 0, err
	}

	// Combine: store as lower1, lower2, ..., upper1, upper2, ...
	all := append(lowerVals, upperVals...)
	return all, closeTok.Loc.End, nil
}

// parseDistributedBy parses:
//
//	DISTRIBUTED BY HASH(col1, col2, ...) [BUCKETS n | BUCKETS AUTO]
//	DISTRIBUTED BY RANDOM [BUCKETS n | BUCKETS AUTO]
func (p *Parser) parseDistributedBy() (*ast.DistributionDesc, error) {
	startLoc := p.cur.Loc
	p.advance() // consume DISTRIBUTED

	if _, err := p.expect(kwBY); err != nil {
		return nil, err
	}

	dd := &ast.DistributionDesc{
		Loc: startLoc,
	}

	switch p.cur.Kind {
	case kwHASH:
		dd.Type = "HASH"
		p.advance() // consume HASH

		// Column list: (col1, col2, ...)
		if _, err := p.expect(int('(')); err != nil {
			return nil, err
		}
		cols, err := p.parseIdentifierList()
		if err != nil {
			return nil, err
		}
		closeTok, err := p.expect(int(')'))
		if err != nil {
			return nil, err
		}
		dd.Columns = cols
		dd.Loc.End = closeTok.Loc.End

	case kwRANDOM:
		dd.Type = "RANDOM"
		dd.Loc.End = p.cur.Loc.End
		p.advance()

	default:
		return nil, &ParseError{
			Position: p.cur.Loc.Start, End: p.cur.Loc.End,
			Message: fmt.Sprintf("expected HASH or RANDOM after DISTRIBUTED BY, got %q", p.cur.Str),
		}
	}

	// Optional BUCKETS n. distributionDesc (StarRocks.g4:2681) counts buckets
	// with INTEGER_VALUE; Doris's BUCKETS AUTO is not derived, and the pinned
	// server refuses it.
	if p.cur.Kind == kwBUCKETS {
		p.advance() // consume BUCKETS
		if p.cur.Kind != tokInt || p.strictCTAS && !isDecimalInteger(p.cur.Str) {
			return nil, &ParseError{
				Position: p.cur.Loc.Start, End: p.cur.Loc.End,
				Message: fmt.Sprintf("expected a decimal integer after BUCKETS, got %q", p.cur.Str),
			}
		}
		dd.Buckets = int(p.cur.Ival)
		dd.Loc.End = p.cur.Loc.End
		p.advance()
	}

	return dd, nil
}

// parseRollup parses:
//
//	ROLLUP '(' rollup_def [, rollup_def]* ')'
//
// where rollup_def is: name (col1, col2, ...) [DUPLICATE KEY (key_cols)] [PROPERTIES(...)]
func (p *Parser) parseRollup() ([]*ast.RollupDef, error) {
	p.advance() // consume ROLLUP

	if _, err := p.expect(int('(')); err != nil {
		return nil, err
	}

	var rollups []*ast.RollupDef
	for p.cur.Kind != int(')') && p.cur.Kind != tokEOF {
		rd, err := p.parseRollupDef()
		if err != nil {
			return nil, err
		}
		rollups = append(rollups, rd)

		if p.cur.Kind == int(',') {
			p.advance()
		}
	}

	if _, err := p.expect(int(')')); err != nil {
		return nil, err
	}

	return rollups, nil
}

// parseRollupDef parses a single rollup definition:
//
//	name (col1, col2, ...) [DUPLICATE KEY (key_cols)] [PROPERTIES(...)]
func (p *Parser) parseRollupDef() (*ast.RollupDef, error) {
	startLoc := p.cur.Loc

	name, _, err := p.parseIdentifier()
	if err != nil {
		return nil, err
	}

	// Column list
	if _, err := p.expect(int('(')); err != nil {
		return nil, err
	}
	cols, err := p.parseIdentifierList()
	if err != nil {
		return nil, err
	}
	closeTok, err := p.expect(int(')'))
	if err != nil {
		return nil, err
	}

	rd := &ast.RollupDef{
		Name:    name,
		Columns: cols,
		Loc:     ast.Loc{Start: startLoc.Start, End: closeTok.Loc.End},
	}

	// Optional DUPLICATE KEY (key_cols)
	if p.cur.Kind == kwDUPLICATE {
		p.advance() // consume DUPLICATE
		if _, err := p.expect(kwKEY); err != nil {
			return nil, err
		}
		if _, err := p.expect(int('(')); err != nil {
			return nil, err
		}
		keys, err := p.parseIdentifierList()
		if err != nil {
			return nil, err
		}
		closeTok, err := p.expect(int(')'))
		if err != nil {
			return nil, err
		}
		rd.DupKeys = keys
		rd.Loc.End = closeTok.Loc.End
	}

	// Optional FROM <base_rollup> (StarRocks: build this rollup from another).
	if p.cur.Kind == kwFROM {
		p.advance() // consume FROM
		base, _, err := p.parseIdentifier()
		if err != nil {
			return nil, err
		}
		rd.FromRollup = base
		rd.Loc.End = p.prev.Loc.End
	}

	// Optional PROPERTIES
	if p.cur.Kind == kwPROPERTIES {
		props, err := p.parseProperties()
		if err != nil {
			return nil, err
		}
		rd.Properties = props
		rd.Loc.End = p.prev.Loc.End
	}

	return rd, nil
}

// parseRawQuery consumes remaining tokens as a raw SQL query (for CTAS).
// The AS keyword has already been consumed if present.
func (p *Parser) parseRawQuery() (*ast.RawQuery, error) {
	if p.cur.Kind == tokEOF || p.cur.Kind == int(';') {
		// `CREATE TABLE t AS ` with nothing after AS: the EOF token starts
		// after the trailing whitespace while prev still ends at AS, so the
		// slice below would run backwards. The engine requires a query here.
		return nil, &ParseError{Position: p.cur.Loc.Start, End: p.cur.Loc.End, Message: "syntax error: expected a query after AS"}
	}
	startLoc := p.cur.Loc
	start := p.cur.Loc.Start

	// Consume all remaining tokens until EOF or semicolon at depth 0.
	depth := 0
	for p.cur.Kind != tokEOF {
		switch p.cur.Kind {
		case int('('):
			depth++
		case int(')'):
			if depth > 0 {
				depth--
			}
		case int(';'):
			if depth == 0 {
				goto done
			}
		}
		p.advance()
	}
done:
	end := p.prev.Loc.End
	sliced := p.input[start-p.baseOffset : end-p.baseOffset]
	rawText := strings.TrimSpace(sliced)
	trimmedFromStart := len(sliced) - len(strings.TrimLeft(sliced, " \t\r\n"))

	rq := &ast.RawQuery{
		RawText:   rawText,
		TextStart: start + trimmedFromStart,
		Loc:       ast.Loc{Start: startLoc.Start, End: end},
	}
	p.rawQueries = append(p.rawQueries, rawQuery{text: rawText, start: start + trimmedFromStart, depth: p.depth, allowTrace: true, raw: rq})
	return rq, nil
}
