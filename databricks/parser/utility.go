package parser

import (
	"slices"
	"strings"

	"github.com/bytebase/omni/databricks/ast"
)

func (p *Parser) parseUse() (Statement, error) {
	start := p.cur().Start
	if _, err := p.expect(kwUSE); err != nil {
		return nil, err
	}
	if (p.isNamespace() || p.cur().Kind == kwCATALOG) && !p.isStatementEndAt(1) {
		cp := p.save()
		object := ""
		if p.advance().Kind == kwCATALOG {
			object = "CATALOG"
		}
		if target, err := p.parseIdentifierReference(); err == nil && p.isStatementEnd() {
			return p.stmtFrom(start, StmtUse, object, target), nil
		}
		p.restore(cp)
	}
	if p.cur().Kind == kwCATALOG && !p.isStatementEndAt(1) {
		p.advance()
		target, err := p.parseCatalogToUse()
		if err != nil {
			return nil, err
		}
		return p.stmtFrom(start, StmtUse, "CATALOG", target), nil
	}
	target, err := p.parseIdentifierReference()
	if err != nil {
		return nil, err
	}
	return &ParsedStmt{Kind: StmtUse, Target: target, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
}

func (p *Parser) isStatementEndAt(offset int) bool {
	k := p.peek(offset).Kind
	return k == tokEOF || k == tokSemicolon
}

func (p *Parser) parseSetCatalog() (Statement, error) {
	start := p.cur().Start
	if _, err := p.expect(kwSET); err != nil {
		return nil, err
	}
	if _, err := p.expect(kwCATALOG); err != nil {
		return nil, err
	}
	target, err := p.parseCatalogToUse()
	if err != nil {
		return nil, err
	}
	return &ParsedStmt{Kind: StmtSetCatalog, Target: target, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
}

// parseCatalogToUse parses what USE CATALOG and SET CATALOG name: a catalog,
// or an expression, whose target is empty (sql-ref-syntax-ddl-use-catalog,
// sql-ref-syntax-aux-conf-mgmt-set-catalog).
func (p *Parser) parseCatalogToUse() (string, error) {
	var target string
	err := p.firstComplete(func() (err error) {
		target, err = p.parseCatalogIdentifierReference()
		return err
	}, func() error {
		target = ""
		_, err := p.parseExpression()
		return err
	})
	return target, err
}

// parseSetResetStatement implements setResetStatement from SqlBaseParser.g4:
//
//	setResetStatement
//	    : SET ROLE .*?
//	    | SET TIME ZONE interval
//	    | SET TIME ZONE timezone
//	    | SET TIME ZONE .*?
//	    | SET variable assignmentList
//	    | SET variable ( multipartIdentifierList ) = ( query )
//	    | SET configKey = configValue
//	    | SET configKey (= .*?)?
//	    | SET .*? = configValue
//	    | SET .*?
//	    | RESET configKey
//	    | RESET .*?
//	    ;
func (p *Parser) parseSetResetStatement() (Statement, error) {
	start := p.cur().Start
	if p.match(kwRESET) {
		afterResetPos := p.prevEnd()
		if p.isStatementEnd() {
			return &ParsedStmt{Kind: StmtReset, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
		}
		for !p.isStatementEnd() {
			p.advanceName()
		}
		endPos := p.prevEnd()
		raw := strings.TrimSpace(p.src[afterResetPos:endPos])
		if !isValidSparkSetKey(raw) {
			return nil, p.errorf("invalid configuration key %q in RESET statement", raw)
		}
		return &ParsedStmt{Kind: StmtReset, Loc: ast.Loc{Start: start, End: endPos}}, nil
	}

	if _, err := p.expect(kwSET); err != nil {
		return nil, err
	}
	afterSetPos := p.prevEnd()
	if p.isStatementEnd() {
		return &ParsedStmt{Kind: StmtSet, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
	}

	// SET ROLE ... is rejected by Spark v4.0.5 (INVALID_STATEMENT_OR_CLAUSE).
	if p.cur().Kind == kwROLE {
		return nil, p.errorf("SET ROLE is not valid")
	}

	// SET TIME ZONE (interval | stringLit | LOCAL)
	if p.cur().Kind == kwTIME && p.peek(1).Kind == kwZONE {
		p.advance()
		p.advance()
		if p.isStatementEnd() {
			return nil, p.errorf("expected timezone or interval after SET TIME ZONE")
		}
		if p.cur().Kind == kwINTERVAL {
			months, micros, err := p.parseIntervalWithDuration()
			if err != nil {
				return nil, err
			}
			const maxOffsetUS int64 = 18 * 3600 * 1_000_000
			if months != 0 || micros%1_000_000 != 0 || micros < -maxOffsetUS || micros > maxOffsetUS {
				return nil, p.errorf("timezone interval offset must be a whole number of seconds in [-18:00, +18:00]")
			}
			return &ParsedStmt{Kind: StmtSet, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
		}
		if p.match(kwLOCAL) || p.parseStringLit() == nil {
			return &ParsedStmt{Kind: StmtSet, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
		}
		return nil, p.errorf("invalid timezone in SET TIME ZONE")
	}

	// SET (VARIABLE | VAR) (assignmentList | (multipartIdentifierList) = (query))
	// Only `SET VARIABLE` / `SET VAR` (bare) or `SET VARIABLE = ...` / `SET VAR = ...`
	// fall through to general SET configuration; any other `SET VARIABLE ...` or
	// `SET VAR ...` commits to the SQL variable assignment form.
	if (p.cur().Kind == kwVARIABLE || p.cur().Kind == kwVAR) &&
		p.peek(1).Kind != tokEq && !p.isStatementEndAt(1) {
		p.advance()
		if p.match(tokLParen) {
			if _, err := p.parseMultipartIdentifierList(); err != nil {
				return nil, err
			}
			if _, err := p.expect(tokRParen); err != nil {
				return nil, err
			}
			if _, err := p.expect(tokEq); err != nil {
				return nil, err
			}
			if _, err := p.expect(tokLParen); err != nil {
				return nil, err
			}
			if _, err := p.parseQuery(); err != nil {
				return nil, err
			}
			if _, err := p.expect(tokRParen); err != nil {
				return nil, err
			}
			return &ParsedStmt{Kind: StmtSet, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
		}
		if err := p.parseAssignmentList(); err != nil {
			return nil, err
		}
		return &ParsedStmt{Kind: StmtSet, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
	}

	if ok, err := p.parseSetSession(); err != nil {
		return nil, err
	} else if ok {
		return p.stmtFrom(start, StmtSet, "", ""), nil
	}

	// General Spark SET configuration:
	//   SET                 (already handled)
	//   SET -v
	//   SET key             (single quoted key or unquoted text without whitespace)
	//   SET key = value     (non-empty key without unquoted whitespace; value may be arbitrary)
	for !p.isStatementEnd() {
		p.advanceName()
	}
	endPos := p.prevEnd()
	raw := strings.TrimSpace(p.src[afterSetPos:endPos])
	if raw == "" || raw == "-v" {
		return &ParsedStmt{Kind: StmtSet, Loc: ast.Loc{Start: start, End: endPos}}, nil
	}
	if !isValidSparkSetTail(raw) {
		return nil, p.errorf("invalid SET syntax %q; expected 'SET', 'SET key', or 'SET key=value'", raw)
	}
	return &ParsedStmt{Kind: StmtSet, Loc: ast.Loc{Start: start, End: endPos}}, nil
}

// parseSetSession parses the SET statements Databricks adds: COLLATION,
// RECIPIENT, QUERY_TAGS and PATH (sql-ref-syntax-aux-conf-mgmt-set-*). It
// reports false when SET reads or writes a configuration key.
func (p *Parser) parseSetSession() (bool, error) {
	switch {
	case p.atWords("QUERY_TAGS", "="):
		return false, p.errorf("expected QUERY_TAGS['key'] = 'value'")
	case p.atWords("QUERY_TAGS", "["):
		for {
			if err := p.expectWords("QUERY_TAGS", "["); err != nil {
				return true, err
			}
			if err := p.parseStringLit(); err != nil {
				return true, err
			}
			if err := p.expectWords("]", "="); err != nil {
				return true, err
			}
			if !p.matchAnyWord("UNSET", "NULL") {
				if err := p.parseStringLit(); err != nil {
					return true, err
				}
			}
			if !p.match(tokComma) {
				return true, nil
			}
		}
	case p.atWords("PATH", "="):
		return p.parseSetPath()
	case p.cur().Kind == tokEOF || p.isStatementEndAt(1) || p.peek(1).Kind == tokEq:
		return false, nil
	case p.matchWords("COLLATION"):
		name, err := p.parseErrorCapturingIdentifier()
		if err == nil && !isValidSparkCollation(name) {
			err = p.errorf("invalid collation name %q", name)
		}
		return true, err
	case p.matchWords("RECIPIENT"):
		_, err := p.parseErrorCapturingIdentifier()
		return true, err
	}
	return false, nil
}

// pathWords are the schemas SET PATH names by one word
// (sql-ref-syntax-aux-conf-mgmt-set-path).
var pathWords = []string{"DEFAULT_PATH", "SYSTEM_PATH", "CURRENT_SCHEMA", "CURRENT_DATABASE", "PATH"}

// parseSetPath parses SET PATH = schema, .... It reports false for any other
// value, which sets a configuration key of the name PATH.
func (p *Parser) parseSetPath() (bool, error) {
	cp := p.save()
	p.matchWords("PATH", "=")
	var bare string
	for {
		name, err := p.parseMultipartIdentifier()
		if err != nil {
			p.restore(cp)
			return false, nil
		}
		if isPartCount(name, 1) && !strings.Contains(name, "(") &&
			!slices.ContainsFunc(pathWords, func(w string) bool { return strings.EqualFold(w, name) }) {
			bare = name
		}
		if !p.match(tokComma) {
			break
		}
	}
	if !p.isStatementEnd() {
		p.restore(cp)
		return false, nil
	}
	if bare != "" {
		return true, p.errorf("a schema of SET PATH needs at least two name parts, got %q", bare)
	}
	return true, nil
}

// isValidSparkSetTail validates the trimmed text after SET for either
// `key` or `key = value`, parsing backtick-quoted keys as whole tokens so
// `=` inside a quoted key is not mistaken for the assignment separator.
func isValidSparkSetTail(raw string) bool {
	if raw == "" {
		return false
	}
	if raw[0] == '`' {
		end := -1
		for i := 1; i < len(raw); i++ {
			if raw[i] == '`' {
				if i+1 < len(raw) && raw[i+1] == '`' {
					i++
					continue
				}
				end = i
				break
			}
		}
		if end < 0 {
			return false
		}
		rest := strings.TrimSpace(raw[end+1:])
		return rest == "" || rest[0] == '='
	}
	if eqIdx := strings.IndexByte(raw, '='); eqIdx >= 0 {
		key := strings.TrimSpace(raw[:eqIdx])
		return isValidSparkSetKey(key)
	}
	return isValidSparkSetKey(raw)
}

func isValidSparkSetKey(key string) bool {
	if key == "" {
		return false
	}
	if key[0] == '`' {
		if len(key) < 2 || key[len(key)-1] != '`' {
			return false
		}
		for i := 1; i < len(key)-1; i++ {
			if key[i] == '`' {
				if i+1 < len(key)-1 && key[i+1] == '`' {
					i++
					continue
				}
				return false
			}
		}
		return true
	}
	for i := 0; i < len(key); i++ {
		c := key[i]
		ok := (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') ||
			c == '_' || c == '.' || c == ':'
		if !ok {
			return false
		}
	}
	return true
}

func (p *Parser) parseAnalyze() (Statement, error) {
	start := p.cur().Start
	if _, err := p.expect(kwANALYZE); err != nil {
		return nil, err
	}
	if p.match(kwTABLES) {
		if p.match(kwFROM, kwIN) {
			if _, err := p.parseIdentifierReference(); err != nil {
				return nil, err
			}
		}
		if _, err := p.expect(kwCOMPUTE); err != nil {
			return nil, err
		}
		if _, err := p.expect(kwSTATISTICS); err != nil {
			return nil, err
		}
		if !p.isStatementEnd() {
			if p.cur().Kind == tokIdent && isWord(p.cur(), "NOSCAN") {
				p.advance()
			} else {
				return nil, p.errorf("expected NOSCAN after COMPUTE STATISTICS, got %q", p.cur().Text)
			}
		}
		return &ParsedStmt{Kind: StmtAnalyze, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
	}
	if _, err := p.expect(kwTABLE); err != nil {
		return nil, err
	}
	target, err := p.parseIdentifierReference()
	if err != nil {
		return nil, err
	}
	if ok, err := p.parseAnalyzeDatabricks(); ok {
		if err != nil {
			return nil, err
		}
		return p.stmtFrom(start, StmtAnalyze, "", target), nil
	}
	if p.cur().Kind == kwPARTITION {
		if err := p.parsePartitionSpec(false); err != nil {
			return nil, err
		}
	}
	if _, err := p.expect(kwCOMPUTE); err != nil {
		return nil, err
	}
	if _, err := p.expect(kwSTATISTICS); err != nil {
		return nil, err
	}
	if p.cur().Kind == kwFOR {
		cp := p.save()
		p.advance()
		if p.match(kwALL) {
			if _, err := p.expect(kwCOLUMNS); err == nil {
				return &ParsedStmt{Kind: StmtAnalyze, Target: target, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
			}
		} else if p.match(kwCOLUMNS) {
			if _, err := p.parseIdentifierSeq(); err == nil {
				return &ParsedStmt{Kind: StmtAnalyze, Target: target, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
			}
		}
		p.restore(cp)
	}
	if !p.isStatementEnd() {
		if p.cur().Kind == tokIdent && isWord(p.cur(), "NOSCAN") {
			p.advance()
		} else {
			return nil, p.errorf("expected NOSCAN after COMPUTE STATISTICS, got %q", p.cur().Text)
		}
	}
	return &ParsedStmt{Kind: StmtAnalyze, Target: target, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
}

func (p *Parser) parseExplain() (Statement, error) {
	start := p.cur().Start
	if _, err := p.expect(kwEXPLAIN); err != nil {
		return nil, err
	}
	if p.cur().Kind == kwLOGICAL {
		return nil, p.errorf("EXPLAIN LOGICAL is not valid")
	}
	mode := ""
	switch p.cur().Kind {
	case kwFORMATTED, kwEXTENDED, kwCODEGEN, kwCOST:
		mode = strings.ToUpper(p.advance().Text)
	}
	inner, err := p.parseStatementOrSetReset()
	if err != nil {
		return nil, err
	}
	return &ParsedStmt{
		Kind:        StmtExplain,
		ExplainMode: mode,
		Inner:       inner,
		Loc:         ast.Loc{Start: start, End: p.prevEnd()},
	}, nil
}

func (p *Parser) parseShow() (Statement, error) {
	start := p.cur().Start
	if _, err := p.expect(kwSHOW); err != nil {
		return nil, err
	}
	if ok, err := p.parseShowDatabricks(); ok {
		if err != nil {
			return nil, err
		}
		return p.stmtFrom(start, StmtShow, "", ""), nil
	}
	switch p.cur().Kind {
	case kwNAMESPACES, kwDATABASES, kwSCHEMAS:
		p.advance()
		if p.match(kwFROM, kwIN) {
			if _, err := p.parseMultipartIdentifier(); err != nil {
				return nil, err
			}
		}
		if err := p.parseLikePattern(); err != nil {
			return nil, err
		}

	case kwTABLES:
		p.advance()
		if p.match(kwFROM, kwIN) {
			if _, err := p.parseIdentifierReference(); err != nil {
				return nil, err
			}
		}
		if err := p.parseLikePattern(); err != nil {
			return nil, err
		}
		p.matchWords("AS", "JSON")

	case kwTABLE:
		p.advance()
		if _, err := p.expect(kwEXTENDED); err != nil {
			return nil, err
		}
		if p.match(kwFROM, kwIN) {
			if _, err := p.parseIdentifierReference(); err != nil {
				return nil, err
			}
		}
		if _, err := p.expect(kwLIKE); err != nil {
			return nil, err
		}
		if err := p.parseStringLit(); err != nil {
			return nil, err
		}
		if p.cur().Kind == kwPARTITION {
			if err := p.parsePartitionSpec(true); err != nil {
				return nil, err
			}
		} else {
			p.matchWords("AS", "JSON")
		}

	case kwTBLPROPERTIES:
		p.advance()
		if _, err := p.parseNamedTable(); err != nil {
			return nil, err
		}
		if p.match(tokLParen) {
			if _, err := p.parsePropertyKey(); err != nil {
				return nil, err
			}
			if _, err := p.expect(tokRParen); err != nil {
				return nil, err
			}
		}

	case kwCOLUMNS:
		p.advance()
		if !p.match(kwFROM, kwIN) {
			return nil, p.errorf("expected FROM or IN after SHOW COLUMNS")
		}
		if _, err := p.parseNamedTable(); err != nil {
			return nil, err
		}
		if p.match(kwFROM, kwIN) {
			schema := p.pos
			if _, err := p.parseMultipartIdentifier(); err != nil {
				return nil, err
			}
			table := &p.names[len(p.names)-1]
			if in := p.literalName(schema, p.pos); in == nil {
				table.Parts = nil
			} else if len(table.Parts) == 1 {
				table.Parts = append(in, table.Parts...)
				table.Loc.End = p.prevEnd()
			}
		}

	case kwVIEWS:
		p.advance()
		if p.match(kwFROM, kwIN) {
			if _, err := p.parseIdentifierReference(); err != nil {
				return nil, err
			}
		}
		if err := p.parseLikePattern(); err != nil {
			return nil, err
		}

	case kwPARTITIONS:
		p.advance()
		if _, err := p.parseNamedTable(); err != nil {
			return nil, err
		}
		if p.cur().Kind == kwPARTITION {
			if err := p.parsePartitionSpec(true); err != nil {
				return nil, err
			}
		}
		p.matchWords("AS", "JSON")

	case kwCREATE:
		p.advance()
		if _, err := p.expect(kwTABLE); err != nil {
			return nil, err
		}
		if _, err := p.parseNamedTable(); err != nil {
			return nil, err
		}
		if p.match(kwAS) {
			if _, err := p.expect(kwSERDE); err != nil {
				return nil, err
			}
		}

	case kwCURRENT:
		p.advance()
		if !p.matchNamespace() {
			return nil, p.errorf("expected NAMESPACE, DATABASE or SCHEMA after SHOW CURRENT")
		}

	case kwCATALOGS:
		p.advance()
		if err := p.parseLikePattern(); err != nil {
			return nil, err
		}

	case kwFUNCTIONS:
		return p.parseShowFunctionsTail(start)

	default:
		// SHOW (USER | SYSTEM | ALL) FUNCTIONS ...
		if p.cur().Kind.isIdentifier() && p.peek(1).Kind == kwFUNCTIONS {
			scope := p.advance().Text
			if !isValidShowFunctionsScope(scope) {
				return nil, p.errorf("SHOW %s FUNCTIONS is not supported; expected USER, SYSTEM, or ALL", scope)
			}
			return p.parseShowFunctionsTail(start)
		}
		return nil, p.errorf("unexpected token %q after SHOW", p.cur().Text)
	}

	return &ParsedStmt{Kind: StmtShow, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
}

func (p *Parser) parseShowFunctionsTail(start int) (Statement, error) {
	if _, err := p.expect(kwFUNCTIONS); err != nil {
		return nil, err
	}
	// SHOW [kind] FUNCTIONS [{FROM | IN} schema] [[LIKE] {function | 'pattern'}]
	// (sql-ref-syntax-aux-show-functions). A lone FROM, IN or LIKE at the end
	// is the function's name, and after a schema only a pattern may come.
	scoped := (p.cur().Kind == kwFROM || p.cur().Kind == kwIN) && !p.isStatementEndAt(1)
	if scoped {
		p.advance()
		if _, err := p.parseIdentifierReference(); err != nil {
			return nil, err
		}
	}
	if p.cur().Kind == kwLIKE && !p.isStatementEndAt(1) {
		p.advance()
	}
	switch {
	case p.isStatementEnd():
	case p.atStringLit():
		if err := p.parseStringLit(); err != nil {
			return nil, err
		}
	case scoped:
		return nil, p.errorf("the pattern of SHOW FUNCTIONS must be a string, got %q", p.cur().Text)
	default:
		if _, err := p.parseMultipartIdentifier(); err != nil {
			return nil, err
		}
	}
	return &ParsedStmt{Kind: StmtShow, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
}

func (p *Parser) parseDescribe() (Statement, error) {
	start := p.cur().Start
	if !p.match(kwDESC, kwDESCRIBE) {
		return nil, p.errorf("expected DESC or DESCRIBE")
	}
	cp := p.save()

	// 1. DESCRIBE FUNCTION EXTENDED? describeFuncName
	if p.cur().Kind == kwFUNCTION {
		p.advance()
		if p.cur().Kind == kwEXTENDED && !p.isStatementEndAt(1) {
			p.advance()
		}
		if err := p.parseDescribeFuncName(); err == nil && p.isStatementEnd() {
			return &ParsedStmt{Kind: StmtDescribe, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
		}
		p.restore(cp)
	}

	// 2. DESCRIBE namespace EXTENDED? identifierReference
	if p.isNamespace() && !p.isStatementEndAt(1) {
		p.advance()
		if p.cur().Kind == kwEXTENDED && !p.isStatementEndAt(1) {
			p.advance()
		}
		if target, err := p.parseIdentifierReference(); err == nil && p.isStatementEnd() {
			return &ParsedStmt{Kind: StmtDescribe, Target: target, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
		}
		p.restore(cp)
	}

	// 2b. The forms of Unity Catalog and Delta.
	var target string
	if forms := p.describeDatabricksForms(&target); len(forms) > 0 {
		err := p.firstComplete(forms...)
		if err == nil {
			return p.stmtFrom(start, StmtDescribe, "", target), nil
		}
		// DESCRIBE CATALOG a.b is refused, not read as a table and its column.
		if p.restore(cp); p.matchAnyWord("CATALOG", "DETAIL", "HISTORY") && p.cur().Kind.isIdentifier() && (p.peek(1).Kind == tokDot || p.peek(1).Kind == tokLParen) {
			return nil, err
		}
		p.restore(cp)
	}

	// 3. DESCRIBE QUERY? query
	if p.cur().Kind == kwQUERY {
		p.advance()
		if _, err := p.parseQuery(); err == nil && p.isStatementEnd() {
			return &ParsedStmt{Kind: StmtDescribe, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
		}
		p.restore(cp)
	}
	if p.looksLikeQueryStart() && p.cur().Kind != kwTABLE &&
		!(p.peek(1).Kind == kwPARTITION && p.peek(2).Kind == tokLParen) {
		if _, err := p.parseQuery(); err == nil && p.isStatementEnd() {
			return &ParsedStmt{Kind: StmtDescribe, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
		}
		p.restore(cp)
	}

	// 4. DESCRIBE TABLE? (EXTENDED | FORMATTED)? identifierReference partitionSpec? describeColName? (AS JSON)?
	hasTable := p.cur().Kind == kwTABLE
	if hasTable && !p.isStatementEndAt(1) && p.peek(1).Kind != tokDot &&
		!(p.peek(1).Kind == kwAS && p.peek(2).Kind == kwJSON && p.isStatementEndAt(3)) &&
		!(p.peek(1).Kind == kwPARTITION && p.peek(2).Kind == tokLParen) {
		p.advance()
		if target, ok := p.tryParseDescribeRelationBody(); ok {
			return &ParsedStmt{Kind: StmtDescribe, Target: target, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
		}
		p.restore(cp)
	}
	if target, ok := p.tryParseDescribeRelationBody(); ok {
		return &ParsedStmt{Kind: StmtDescribe, Target: target, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
	}
	p.restore(cp)

	// Fallback: DESCRIBE TABLE identRef ... as query (`TABLE identRef` with set/pipe/organization clauses).
	if hasTable {
		if _, err := p.parseQuery(); err == nil && p.isStatementEnd() {
			return &ParsedStmt{Kind: StmtDescribe, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
		}
		p.restore(cp)
	}

	return nil, p.errorf("unexpected token %q after DESCRIBE", p.cur().Text)
}

func (p *Parser) tryParseDescribeRelationBody() (string, bool) {
	if (p.cur().Kind == kwEXTENDED || p.cur().Kind == kwFORMATTED) && !p.isStatementEndAt(1) {
		cpOpt := p.save()
		p.advance()
		if target, err := p.parseDescribeRelationTail(true); err == nil && p.isStatementEnd() {
			return target, true
		}
		p.restore(cpOpt)
	}
	if target, err := p.parseDescribeRelationTail(false); err == nil && p.isStatementEnd() {
		return target, true
	}
	return "", false
}

func (p *Parser) parseDescribeRelationTail(isExtended bool) (string, error) {
	target, err := p.parseNamedTable()
	if err != nil {
		return "", err
	}
	hasPartition := false
	if p.cur().Kind == kwPARTITION {
		if p.peek(1).Kind == tokLParen {
			if err := p.parsePartitionSpec(true); err != nil {
				return "", err
			}
			hasPartition = true
		}
	}
	if p.cur().Kind == kwAS && p.peek(1).Kind == kwJSON && p.isStatementEndAt(2) {
		if !isExtended {
			return "", p.errorf("DESCRIBE TABLE ... AS JSON requires EXTENDED or FORMATTED")
		}
		p.advance()
		p.advance()
		return target, nil
	}
	hasCol := false
	if !p.isStatementEnd() {
		if hasPartition {
			return "", p.errorf("DESCRIBE TABLE column for a specific partition is not supported")
		}
		if _, err := p.parseMultipartIdentifier(); err != nil {
			return "", err
		}
		hasCol = true
	}
	if p.cur().Kind == kwAS && p.peek(1).Kind == kwJSON {
		if hasCol {
			return "", p.errorf("DESCRIBE TABLE column AS JSON is not supported")
		}
		if !isExtended {
			return "", p.errorf("DESCRIBE TABLE ... AS JSON requires EXTENDED or FORMATTED")
		}
		p.advance()
		p.advance()
	}
	return target, nil
}

func (p *Parser) parseDescribeFuncName() error {
	if p.atStringLit() {
		return p.parseStringLit()
	}
	if slices.Contains(comparisonOps, p.cur().Kind) || p.isDescribeOp() {
		p.advance()
		return nil
	}
	_, err := p.parseIdentifierReference()
	return err
}

func (p *Parser) isDescribeOp() bool {
	switch p.cur().Kind {
	case tokPlus, tokMinus, tokAsterisk, tokSlash, tokPercent, kwDIV,
		tokTilde, tokAmpersand, tokPipe, tokConcatPipe, tokHat,
		kwOR, kwAND, kwIN, kwNOT,
		tokShiftLeft, tokShiftRight, tokShiftRightU, tokBang:
		return true
	}
	return false
}

func (p *Parser) parseRefresh() (Statement, error) {
	start := p.cur().Start
	if _, err := p.expect(kwREFRESH); err != nil {
		return nil, err
	}
	var target string
	if forms := p.refreshDatabricksForms(&target); len(forms) > 0 {
		object := strings.ToUpper(p.cur().Text)
		if object != "TABLE" && object != "FLOW" {
			object += " " + strings.ToUpper(p.peek(1).Text)
		}
		cp := p.save()
		if err := p.firstComplete(forms...); err == nil {
			return p.stmtFrom(start, StmtRefresh, object, target), nil
		}
		p.restore(cp)
	}
	// SqlBaseParser.g4:323-325: REFRESH TABLE identifierReference, REFRESH
	// FUNCTION identifierReference, or REFRESH (stringLit | .*?). Text after
	// TABLE or FUNCTION that is no identifierReference to the end, as in
	// REFRESH TABLE(a), is the .*? resource path Spark falls back to.
	if (p.cur().Kind == kwTABLE || p.cur().Kind == kwFUNCTION) && !p.isStatementEndAt(1) {
		cp := p.save()
		p.advance()
		target, err := p.parseIdentifierReference()
		if err == nil && p.isStatementEnd() {
			return &ParsedStmt{Kind: StmtRefresh, Target: target, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
		}
		p.restore(cp)
		if p.inCompound {
			if err == nil {
				err = p.errorf("unexpected token after REFRESH target")
			}
			return nil, err
		}
	}
	if p.atStringLit() {
		if err := p.parseStringLit(); err != nil {
			return nil, err
		}
		return &ParsedStmt{Kind: StmtRefresh, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
	}
	// Spark v4.0.5 `REFRESH .*?` accepts trailing top-level `;` (e.g. `REFRESH;`,
	// `REFRESH;;`) by capturing `;` as the resource path, while rejecting bare
	// `REFRESH` at EOF and unquoted paths containing whitespace (including inside
	// BEGIN ... END compound bodies).
	if !p.inCompound && p.cur().Kind == tokSemicolon {
		p.advance()
		return &ParsedStmt{Kind: StmtRefresh, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
	}
	if p.isStatementEnd() {
		return nil, p.errorf("resource path cannot be empty in REFRESH statement")
	}
	if p.inCompound {
		return nil, p.errorf("unquoted REFRESH resource path is not allowed inside compound block")
	}
	pathStart := p.cur().Start
	for !p.isStatementEnd() {
		p.advance()
	}
	endPos := p.prevEnd()
	rawPath := strings.TrimSpace(p.src[pathStart:endPos])
	if rawPath == "" || strings.ContainsAny(rawPath, " \t\n\r") {
		return nil, p.errorf("unquoted REFRESH resource path %q cannot contain whitespace", rawPath)
	}
	return &ParsedStmt{Kind: StmtRefresh, Loc: ast.Loc{Start: start, End: endPos}}, nil
}

func (p *Parser) parseCacheTable() (Statement, error) {
	start := p.cur().Start
	if _, err := p.expect(kwCACHE); err != nil {
		return nil, err
	}
	p.match(kwLAZY)
	if _, err := p.expect(kwTABLE); err != nil {
		return nil, err
	}
	target, err := p.parseIdentifierReference()
	if err != nil {
		return nil, err
	}
	if p.match(kwOPTIONS) {
		if err := p.parsePropertyList(); err != nil {
			return nil, err
		}
	}
	if p.match(kwAS) || !p.isStatementEnd() {
		if isQualifiedIdent(target) {
			return nil, p.errorf("CACHE TABLE AS SELECT cannot specify a qualified table name %q", target)
		}
		if _, err := p.parseQuery(); err != nil {
			return nil, err
		}
	}
	return &ParsedStmt{Kind: StmtCache, Target: target, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
}

func (p *Parser) parseUncacheTable() (Statement, error) {
	start := p.cur().Start
	if _, err := p.expect(kwUNCACHE); err != nil {
		return nil, err
	}
	if _, err := p.expect(kwTABLE); err != nil {
		return nil, err
	}
	p.matchIfExists()
	target, err := p.parseIdentifierReference()
	if err != nil {
		return nil, err
	}
	return &ParsedStmt{Kind: StmtUncache, Target: target, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
}

func (p *Parser) parseClearCache() (Statement, error) {
	start := p.cur().Start
	if _, err := p.expect(kwCLEAR); err != nil {
		return nil, err
	}
	if _, err := p.expect(kwCACHE); err != nil {
		return nil, err
	}
	return &ParsedStmt{Kind: StmtClearCache, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
}

func (p *Parser) parseManageResource() (Statement, error) {
	start := p.cur().Start
	if !p.match(kwADD, kwLIST) {
		return nil, p.errorf("expected ADD or LIST")
	}
	resType, err := p.parseIdentifier()
	if err != nil {
		return nil, err
	}
	if !isValidManageResourceType(resType) {
		return nil, p.errorf("unsupported resource type %q; expected JAR, FILE, or ARCHIVE", resType)
	}
	for !p.isStatementEnd() {
		p.advance()
	}
	return &ParsedStmt{Kind: StmtManageResource, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
}

func (p *Parser) parseCall() (Statement, error) {
	start := p.cur().Start
	if _, err := p.expect(kwCALL); err != nil {
		return nil, err
	}
	target, parts, loc, _, err := p.parseIdentifierReferenceParts()
	if err != nil {
		return nil, err
	}
	p.recordRoutineRef(NameProcedure, parts, loc)
	if target == dynamicIdentifier && p.isStatementEnd() {
		// The workspace reads CALL IDENTIFIER(1) as a call of its own.
		return p.stmtFrom(start, StmtCall, "", target), nil
	}
	if _, err := p.expect(tokLParen); err != nil {
		return nil, err
	}
	if !p.match(tokRParen) {
		if _, err := p.parseFunctionArgument(); err != nil {
			return nil, err
		}
		for p.match(tokComma) {
			if _, err := p.parseFunctionArgument(); err != nil {
				return nil, err
			}
		}
		if _, err := p.expect(tokRParen); err != nil {
			return nil, err
		}
	}
	return &ParsedStmt{Kind: StmtCall, Target: target, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
}

func (p *Parser) parseExecuteImmediate() (Statement, error) {
	start := p.cur().Start
	if _, err := p.expect(kwEXECUTE); err != nil {
		return nil, err
	}
	if _, err := p.expect(kwIMMEDIATE); err != nil {
		return nil, err
	}
	// The statement is any expression (sql-ref-syntax-aux-execute-immediate).
	if _, err := p.parseExpression(); err != nil {
		return nil, err
	}
	if p.match(kwINTO) {
		if _, err := p.parseMultipartIdentifierList(); err != nil {
			return nil, err
		}
	}
	if p.match(kwUSING) {
		cp := p.save()
		if p.match(tokLParen) {
			dupErr, err := p.parseExecuteImmediateArgs()
			if dupErr != nil {
				return nil, dupErr
			}
			if err == nil && p.match(tokRParen) && p.isStatementEnd() {
				return &ParsedStmt{Kind: StmtExecuteImmediate, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
			}
			p.restore(cp)
		}
		if dupErr, err := p.parseExecuteImmediateArgs(); dupErr != nil {
			return nil, dupErr
		} else if err != nil {
			return nil, err
		}
	}
	return &ParsedStmt{Kind: StmtExecuteImmediate, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
}

// parseExecuteImmediateArgs parses a comma-separated list of named expressions
// for EXECUTE IMMEDIATE ... USING and rejects duplicate argument aliases
// (case-sensitively), matching Spark v4.0.5 validateExecImmediateArguments.
func (p *Parser) parseExecuteImmediateArgs() (dupErr error, parseErr error) {
	seen := make(map[string]struct{})
	for {
		arg, err := p.parseNamedExpression()
		if err != nil {
			return nil, err
		}
		if arg.Alias != "" {
			if _, dup := seen[arg.Alias]; dup {
				return p.errorf("duplicate argument alias %q in EXECUTE IMMEDIATE USING", arg.Alias), nil
			}
			seen[arg.Alias] = struct{}{}
		}
		if !p.match(tokComma) {
			break
		}
	}
	return nil, nil
}
