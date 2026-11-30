package parser

import (
	"strings"

	nodes "github.com/bytebase/omni/oceanbase/ast"
)

// parseLoadDataStmt parses a LOAD DATA statement (load_data_stmt,
// sql_parser_mysql_mode.y:5196). OceanBase has none of MySQL's LOAD XML, ROWS
// IDENTIFIED BY or Aurora's S3 source: OceanBase CE 4.3.5.6 answers 1064 for
// each.
//
//	LOAD DATA
//	    [LOW_PRIORITY | CONCURRENT] [LOCAL | REMOTE_OSS]
//	    INFILE 'file_name'
//	    [REPLACE | IGNORE]
//	    INTO TABLE tbl_name
//	    [PARTITION (partition_name [, partition_name] ...)]
//	    [CHARACTER SET charset_name]
//	    [{FIELDS | COLUMNS} field_item ...]
//	    [LINES line_item ...]
//	    [IGNORE number {LINES | ROWS}]
//	    [(col_name_or_user_var [, col_name_or_user_var] ...)]
//	    [SET col_name={expr | DEFAULT} [, col_name={expr | DEFAULT}] ...]
func (p *Parser) parseLoadDataStmt(start int) (*nodes.LoadDataStmt, error) {
	if p.cur.Type != kwDATA {
		return nil, p.syntaxErrorAtCur()
	}
	p.advance() // consume DATA

	stmt := &nodes.LoadDataStmt{Loc: nodes.Loc{Start: start}}

	// [LOW_PRIORITY | CONCURRENT]
	if p.cur.Type == kwLOW_PRIORITY {
		stmt.LowPriority = true
		p.advance()
	} else if p.cur.Type == kwCONCURRENT {
		stmt.Concurrent = true
		p.advance()
	}

	// [LOCAL] or OceanBase's REMOTE_OSS, which names an OSS endpoint in the
	// file position instead of a local one.
	if p.cur.Type == kwLOCAL {
		stmt.Local = true
		p.advance()
	} else if p.isBareWord("REMOTE_OSS") {
		stmt.RemoteOSS = true
		p.advance()
	}

	// OceanBase's second load_data_stmt alternative, which reads from a location
	// rather than an INFILE:
	//
	//	LOAD DATA [REPLACE | IGNORE] FROM url_spec INTO TABLE relation_factor
	//	    [PARTITION (name, ...)] [(fields_or_vars)] [LOG ERRORS [REJECT LIMIT {n | UNLIMITED}]]
	//
	// The url_spec alternative takes opt_duplicate and nothing else: no LOCAL,
	// no LOW_PRIORITY and no CONCURRENT.
	urlSource := !stmt.Local && !stmt.RemoteOSS && !stmt.LowPriority && !stmt.Concurrent
	if urlSource && p.atLoadDataURLSource() {
		return p.parseLoadDataURL(stmt)
	}

	// INFILE 'file_name', or a FROM that no url_spec token follows yet, where
	// completion offers one.
	p.checkCursor()
	if p.collectMode() {
		p.addTokenCandidate(kwINFILE)
		if urlSource {
			p.addTokenCandidate(kwFROM)
		}
		return nil, &ParseError{Message: "collecting"}
	}
	if urlSource && p.cur.Type == kwFROM {
		p.advance()
		p.checkCursor()
		if p.collectMode() {
			p.addTokenCandidate(kwSOURCE)
			p.addTokenCandidate(kwFILES)
			p.addTokenCandidate('(')
			return nil, &ParseError{Message: "collecting"}
		}
		return nil, p.syntaxErrorAtCur()
	}
	if _, err := p.expect(kwINFILE); err != nil {
		return nil, err
	}
	// infile_string is a STRING_VALUE: the file name is not optional, and
	// `LOAD DATA INFILE INTO TABLE a` is a 1064.
	if p.cur.Type != tokSCONST {
		return nil, p.syntaxErrorAtCur()
	}
	stmt.Infile = p.cur.Str
	p.advance()

	// [REPLACE | IGNORE]
	if _, ok := p.match(kwREPLACE); ok {
		stmt.Replace = true
	} else if _, ok := p.match(kwIGNORE); ok {
		stmt.Ignore = true
	}

	// INTO TABLE tbl_name. Both words are required: `LOAD DATA INFILE 's'
	// TABLE a` and `LOAD DATA INFILE 's' INTO a` are 1064s.
	if _, err := p.expect(kwINTO); err != nil {
		return nil, err
	}
	if _, err := p.expect(kwTABLE); err != nil {
		return nil, err
	}

	// Completion: after INTO TABLE, offer table_ref candidates.
	p.checkCursor()
	if p.collectMode() {
		p.addRuleCandidate("table_ref")
		p.addRuleCandidate("database_ref")
		return nil, &ParseError{Message: "collecting"}
	}

	ref, err := p.parseRelationFactor()
	if err != nil {
		return nil, err
	}
	stmt.Table = ref

	// [PARTITION (partition_name, ...)]
	if p.cur.Type == kwPARTITION {
		p.advance()
		parts, err := p.parseParenIdentList()
		if err != nil {
			return nil, err
		}
		stmt.Partitions = parts
	}

	// opt_compression: COMPRESSION [=] compression_name. OceanBase reads it
	// after the partition clause and before the character set.
	if p.cur.Type == kwCOMPRESSION {
		p.advance()
		p.match('=')
		name, err := p.parseCompressionName()
		if err != nil {
			return nil, err
		}
		stmt.Compression = name
	}

	// [CHARACTER SET charset_name_or_default] (sql_parser_mysql_mode.y:7483).
	// The name is a charset_name, which carries the reserved word BINARY beside
	// ident_or_text, so `CHARACTER SET BINARY` and a quoted name parse where a
	// plain identifier would turn them away, and DEFAULT stands for one.
	// Unlike MySQL 8.0 and MariaDB, OceanBase CE 4.3.5.6 takes only the two-
	// word CHARACTER SET here and answers 1064 for the short CHARSET on LOAD
	// DATA, CHARSET utf8mb4 included (measured 2026-11-07 and 2026-11-26).
	if p.cur.Type == kwCHARACTER {
		p.advance()
		if _, err := p.expect(kwSET); err != nil {
			return nil, err
		}
		if p.cur.Type == kwDEFAULT {
			stmt.CharacterSet = p.advance().Str
		} else {
			name, err := p.parseCharsetName()
			if err != nil {
				return nil, err
			}
			stmt.CharacterSet = name
		}
	}

	// [{FIELDS | COLUMNS} ...]
	if p.cur.Type == kwFIELDS || p.cur.Type == kwCOLUMNS {
		p.advance()
		if err := p.parseFieldsClause(stmt); err != nil {
			return nil, err
		}
	}

	// [LINES ...]
	if p.cur.Type == kwLINES {
		p.advance()
		if err := p.parseLinesClause(stmt); err != nil {
			return nil, err
		}
	}

	// opt_load_ignore_rows: IGNORE INTNUM lines_or_rows, or OceanBase's
	// GENERATED INTNUM lines_or_rows. The number and the word after it are
	// both required: `IGNORE 1` and `IGNORE LINES` are 1064s.
	if p.cur.Type == kwIGNORE {
		p.advance()
		if p.cur.Type != tokICONST {
			return nil, p.syntaxErrorAtCur()
		}
		stmt.IgnoreRows = int(p.cur.Ival)
		p.advance()
		if _, ok := p.match(kwLINES, kwROWS); !ok {
			return nil, p.syntaxErrorAtCur()
		}
	} else if p.cur.Type == kwGENERATED {
		p.advance()
		if p.cur.Type != tokICONST {
			return nil, p.syntaxErrorAtCur()
		}
		stmt.IgnoreRows = int(p.cur.Ival)
		stmt.IgnoreGenerated = true
		p.advance()
		if _, ok := p.match(kwLINES, kwROWS); !ok {
			return nil, p.syntaxErrorAtCur()
		}
	}

	// [(col_name_or_user_var, ...)]. opt_field_or_var_spec carries the empty
	// list `()` as an arm of its own.
	cols, err := p.parseColumnOrUserVarList()
	if err != nil {
		return nil, err
	}
	stmt.Columns = cols

	// [SET ...]
	if p.cur.Type == kwSET {
		p.advance()
		for {
			col, err := p.parseNamedColumn()
			if err != nil {
				return nil, err
			}
			if _, err := p.expect('='); err != nil {
				return nil, err
			}
			val, err := p.parseExprOrDefault()
			if err != nil {
				return nil, err
			}
			if val == nil {
				return nil, p.syntaxErrorAtCur()
			}
			stmt.SetList = append(stmt.SetList, &nodes.Assignment{
				Loc:    nodes.Loc{Start: col.Loc.Start, End: p.prev.End},
				Column: col,
				Value:  val,
			})
			if p.cur.Type != ',' {
				break
			}
			p.advance()
		}
	}

	// opt_load_data_extended_option_list: LOGFILE, REJECT LIMIT and BADFILE,
	// space-separated, in any order and each at most once.
	if err := p.parseLoadDataExtendedOptions(stmt); err != nil {
		return nil, err
	}

	stmt.Loc.End = p.prev.End
	return stmt, nil
}

// parseLoadDataExtendedOptions reads OceanBase's
// load_data_extended_option_list: LOGFILE [=] 'file', REJECT LIMIT [=] n and
// BADFILE [=] 'file', one after another with no comma between them.
//
// Ref: load_data_extended_option in sql_parser_mysql_mode.y (v4.3.5_CE_BP6,
// lines 5455-5472).
func (p *Parser) parseLoadDataExtendedOptions(stmt *nodes.LoadDataStmt) error {
	for {
		switch {
		case p.cur.Type == kwLOGFILE:
			start := p.pos()
			p.advance()
			p.match('=')
			// STRING_VALUE, which the lexer folds adjacent quoted strings into:
			// `LOGFILE 'a' 'b'` is one name.
			value, err := p.parseIntoString()
			if err != nil {
				return err
			}
			stmt.LogFile, stmt.HasLogFile = value, true
			stmt.ExtendedOptions = append(stmt.ExtendedOptions, &nodes.LoadDataExtendedOption{
				Loc:   nodes.Loc{Start: start, End: p.prev.End},
				Kind:  "LOGFILE",
				Value: value,
			})
		case p.isBareWord("REJECT") && p.peekNext().Type == kwLIMIT:
			start := p.pos()
			p.advance() // consume REJECT
			p.advance() // consume LIMIT
			p.match('=')
			if p.cur.Type != tokICONST {
				return p.syntaxErrorAtCur()
			}
			stmt.RejectLimit = int(p.cur.Ival)
			stmt.HasRejectLimit = true
			limit := p.cur.Str
			p.advance()
			stmt.ExtendedOptions = append(stmt.ExtendedOptions, &nodes.LoadDataExtendedOption{
				Loc:   nodes.Loc{Start: start, End: p.prev.End},
				Kind:  "REJECT LIMIT",
				Value: limit,
			})
		case p.isBareWord("BADFILE"):
			start := p.pos()
			p.advance()
			p.match('=')
			value, err := p.parseIntoString()
			if err != nil {
				return err
			}
			stmt.BadFile, stmt.HasBadFile = value, true
			stmt.ExtendedOptions = append(stmt.ExtendedOptions, &nodes.LoadDataExtendedOption{
				Loc:   nodes.Loc{Start: start, End: p.prev.End},
				Kind:  "BADFILE",
				Value: value,
			})
		default:
			return nil
		}
	}
}

// parseFieldsClause parses the one-or-more items of a FIELDS/COLUMNS clause.
//
// The list is never empty -- `FIELDS` with nothing after it is a 1064 on
// mysql:8.0.46, mariadb:11.8.8, OceanBase 4.3.5 and pingcap/tidb:v8.5.5
// alike -- its items come in any order, and a repeat is allowed, the last one
// winning as it does in the server's own AST.
//
//	field_item:
//	    TERMINATED BY terminator
//	  | [OPTIONALLY] ENCLOSED BY terminator
//	  | ESCAPED BY terminator
//
// ENCLOSED BY is not optional after OPTIONALLY: `FIELDS OPTIONALLY ENCLOSED
// IGNORE 1 LINES` is a 1064 on all four servers, where this used to read
// OPTIONALLY on its own (read on 2026-11-04).
//
// Ref: field_term in sql_yacc.yy.
func (p *Parser) parseFieldsClause(stmt *nodes.LoadDataStmt) error {
	for n := 0; ; n++ {
		switch p.cur.Type {
		case kwTERMINATED:
			p.advance()
			if _, err := p.expect(kwBY); err != nil {
				return err
			}
			v, err := p.parseTextString()
			if err != nil {
				return err
			}
			stmt.FieldsTerminatedBy = v

		case kwOPTIONALLY:
			p.advance()
			if _, err := p.expect(kwENCLOSED); err != nil {
				return err
			}
			if _, err := p.expect(kwBY); err != nil {
				return err
			}
			v, err := p.parseTextString()
			if err != nil {
				return err
			}
			stmt.FieldsOptionalEncl = true
			stmt.FieldsEnclosedBy = v

		case kwENCLOSED:
			p.advance()
			if _, err := p.expect(kwBY); err != nil {
				return err
			}
			v, err := p.parseTextString()
			if err != nil {
				return err
			}
			stmt.FieldsEnclosedBy = v

		case kwESCAPED:
			p.advance()
			if _, err := p.expect(kwBY); err != nil {
				return err
			}
			v, err := p.parseTextString()
			if err != nil {
				return err
			}
			stmt.FieldsEscapedBy = v

		default:
			if n == 0 {
				return p.syntaxErrorAtCur()
			}
			return nil
		}
	}
}

// parseLinesClause parses the one-or-more items of a LINES clause. As in a
// FIELDS clause the list is never empty -- a bare `LINES` is a 1064 on
// mysql:8.0.46, mariadb:11.8.8 and OceanBase 4.3.5, though TiDB v8.5.5 takes
// one -- and its two items come in any order and may repeat.
//
// Ref: line_term in sql_yacc.yy.
func (p *Parser) parseLinesClause(stmt *nodes.LoadDataStmt) error {
	for n := 0; ; n++ {
		switch p.cur.Type {
		case kwTERMINATED:
			p.advance()
			if _, err := p.expect(kwBY); err != nil {
				return err
			}
			v, err := p.parseTextString()
			if err != nil {
				return err
			}
			stmt.LinesTerminatedBy = v

		case kwSTARTING:
			p.advance()
			if _, err := p.expect(kwBY); err != nil {
				return err
			}
			v, err := p.parseTextString()
			if err != nil {
				return err
			}
			stmt.LinesStartingBy = v

		default:
			if n == 0 {
				return p.syntaxErrorAtCur()
			}
			return nil
		}
	}
}

// parseTextString parses a text_string, the value a FIELDS or LINES option
// and PREPARE's FROM take: a string literal, a hex literal, or a bit literal,
// the last two decoded to the bytes they stand for. So `TERMINATED BY X'6B6B'` and `TERMINATED BY
// B'110101101101011'` both read as "kk". mysql:8.0.46, mariadb:11.8.8,
// OceanBase 4.3.5 and pingcap/tidb:v8.5.5 take the same three spellings
// (read on 2026-11-04).
//
// Ref: text_string in sql_yacc.yy, which field_term and line_term both take.
func (p *Parser) parseTextString() (string, error) {
	switch p.cur.Type {
	case tokSCONST:
		tok := p.advance()
		return tok.Str, nil
	case tokXCONST, tokBCONST:
		tok := p.cur
		v, err := p.decodeByteLiteral(tok)
		if err != nil {
			return "", err
		}
		p.advance()
		return v, nil
	default:
		return "", p.syntaxErrorAtCur()
	}
}

// parseColumnOrUserVarList parses an optional parenthesized
// column-and-user-variable list. A user variable is kept as a VariableRef and
// not as a column whose name begins with '@': `(a, @v)` names one column and
// one variable.
func (p *Parser) parseColumnOrUserVarList() ([]nodes.ExprNode, error) {
	if p.cur.Type != '(' {
		return nil, nil
	}
	p.advance()
	out := make([]nodes.ExprNode, 0, 4)
	// opt_field_or_var_spec carries the empty list `()` as an arm of its own, so
	// the slice is non-nil: `LOAD DATA ... INTO TABLE t()` keeps the clause
	// apart from the statement that writes none.
	if p.cur.Type == ')' {
		p.advance()
		return out, nil
	}
	for {
		if p.isUserVariable() {
			v, err := p.parseVariableRef()
			if err != nil {
				return nil, err
			}
			out = append(out, v)
		} else {
			col, err := p.parseColumnRef()
			if err != nil {
				return nil, err
			}
			out = append(out, col)
		}
		if p.cur.Type != ',' {
			break
		}
		p.advance()
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	return out, nil
}

// isUserVariable reports whether p.cur is a user variable (@name).
//
// The lexer emits one as tokIDENT carrying the '@', and it emits a
// backquoted name with its quotes stripped, so a column named `@v` arrives
// as the same token string. The source text tells them apart: a user
// variable's starts at the '@' and a quoted name's at the backquote. Without
// that check `(`@v`)` -- a column every one of these servers takes -- would
// read as a variable.
func (p *Parser) isUserVariable() bool {
	if p.atQuotedUserVar() {
		return true
	}
	if p.cur.Type != tokIDENT || len(p.cur.Str) < 2 || p.cur.Str[0] != '@' {
		return false
	}
	return strings.HasPrefix(p.inputText(p.cur.Loc, p.cur.End), "@")
}

// atLoadDataURLSource reports whether the statement reads from a url_spec: a
// FROM that one of url_spec's own tokens follows, or a REPLACE or IGNORE that
// such a FROM follows. A FROM at the cursor with nothing after it is neither;
// the caller offers url_spec's tokens there.
func (p *Parser) atLoadDataURLSource() bool {
	if p.cur.Type == kwFROM {
		return atURLSpecStart(p.peekNext())
	}
	if p.cur.Type == kwREPLACE || p.cur.Type == kwIGNORE {
		s := p.saveScan()
		p.advance()
		url := p.cur.Type == kwFROM && atURLSpecStart(p.peekNext())
		p.restoreScan(s)
		return url
	}
	return false
}

// atURLSpecStart reports whether tok opens url_spec: SOURCE(...), FILES(...) or
// the '(' of the query form.
func atURLSpecStart(tok Token) bool {
	switch tok.Type {
	case kwSOURCE, kwFILES, '(':
		return true
	}
	return false
}

// parseLoadDataURL parses the FROM url_spec form of LOAD DATA, at its REPLACE,
// IGNORE or FROM. The duplicates come before FROM here, where the INFILE form
// takes them after the source.
func (p *Parser) parseLoadDataURL(stmt *nodes.LoadDataStmt) (*nodes.LoadDataStmt, error) {
	if _, ok := p.match(kwREPLACE); ok {
		stmt.Replace = true
	} else if _, ok := p.match(kwIGNORE); ok {
		stmt.Ignore = true
	}
	if _, err := p.expect(kwFROM); err != nil {
		return nil, err
	}
	source, query, err := p.parseURLSpec()
	if err != nil {
		return nil, err
	}
	stmt.Source, stmt.SourceQuery = source, query

	if _, err := p.expect(kwINTO); err != nil {
		return nil, err
	}
	if _, err := p.expect(kwTABLE); err != nil {
		return nil, err
	}
	table, err := p.parseRelationFactor()
	if err != nil {
		return nil, err
	}
	stmt.Table = table

	// opt_use_partition.
	if p.cur.Type == kwPARTITION {
		p.advance()
		parts, err := p.parseParenIdentList()
		if err != nil {
			return nil, err
		}
		stmt.Partitions = parts
	}

	// opt_field_or_var_spec: '(' fields_or_vars ')'.
	cols, err := p.parseColumnOrUserVarList()
	if err != nil {
		return nil, err
	}
	stmt.Columns = cols

	// opt_on_error: LOG ERRORS [REJECT LIMIT {INTNUM | UNLIMITED}].
	if p.isBareWord("LOG") {
		p.advance()
		if !p.isBareWord("ERRORS") {
			return nil, p.syntaxErrorAtCur()
		}
		p.advance()
		onError := "LOG ERRORS"
		if p.isBareWord("REJECT") {
			p.advance()
			if !p.isBareWord("LIMIT") {
				return nil, p.syntaxErrorAtCur()
			}
			p.advance()
			switch {
			case p.cur.Type == tokICONST:
				onError += " REJECT LIMIT " + p.advance().Str
			case p.isBareWord("UNLIMITED"):
				p.advance()
				onError += " REJECT LIMIT UNLIMITED"
			default:
				return nil, p.syntaxErrorAtCur()
			}
		}
		stmt.OnError = onError
	}

	stmt.Loc.End = p.prev.End
	return stmt, nil
}
