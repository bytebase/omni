package parser

import (
	"strings"

	"github.com/bytebase/omni/databricks/ast"
)

func (p *Parser) parseCreateStatement() (Statement, error) {
	start := p.cur().Start
	cp := p.save()

	if object := p.atCreateRefreshed(); object != nil {
		return p.parseCreateRefreshed(object)
	}

	// The objects a single word after CREATE names.
	created := func(parse func(int) (Statement, error)) (Statement, error) {
		p.advance()
		return parse(start)
	}
	switch strings.ToUpper(p.peek(1).Text) {
	case "BLOOMFILTER":
		p.advance()
		return p.parseBloomFilterIndex(start, StmtCreateIndex)
	case "CATALOG":
		return created(p.parseCreateCatalog)
	case "CONNECTION", "SERVER":
		return created(p.parseCreateConnection)
	case "FOREIGN":
		return created(p.parseCreateForeignCatalog)
	case "GROUP":
		return created(p.parseCreateGroup)
	case "RECIPIENT":
		return created(p.parseCreateRecipient)
	case "SHARE":
		return created(p.parseCreateShare)
	case "VOLUME":
		return created(p.parseCreateVolume)
	case "EXTERNAL":
		if isWord(p.peek(2), "VOLUME") {
			return created(p.parseCreateVolume)
		}
		if isWord(p.peek(2), "LOCATION") {
			return created(p.parseCreateExternalLocation)
		}
	case "NAMESPACE", "DATABASE", "SCHEMA":
		return p.parseCreateNamespace()
	case "INDEX":
		return p.parseCreateIndex()
	}

	// Look past CREATE [OR REPLACE] [GLOBAL] [TEMPORARY] [EXTERNAL].
	i := 1
	orReplace := p.peek(i).Kind == kwOR && p.peek(i+1).Kind == kwREPLACE
	if orReplace {
		i += 2
	}
	if isWord(p.peek(i), "FLOW") || isWord(p.peek(i), "POLICY") || isWord(p.peek(i), "PROCEDURE") {
		for ; i > 0; i-- {
			p.advance()
		}
		switch {
		case p.atWords("FLOW"):
			return p.parseCreateFlow(start)
		case p.atWords("POLICY"):
			return p.parseCreatePolicy(start)
		}
		return p.parseCreateProcedure(start, orReplace)
	}
	if p.peek(i).Kind == kwTEMPORARY && p.peek(i+1).Kind == kwTABLE {
		for ; i > 0; i-- {
			p.advance()
		}
		if orReplace {
			return p.parseCreateTempTable(start, StmtReplaceTable)
		}
		return p.parseCreateTempTable(start, StmtCreateTable)
	}
	if orReplace && p.peek(i).Kind == kwTABLE {
		return p.parseReplaceTable()
	}
	if p.peek(i).Kind == kwGLOBAL {
		i++
	}
	temporary := p.peek(i).Kind == kwTEMPORARY
	if temporary {
		i++
	}
	if p.peek(i).Kind == kwEXTERNAL {
		i++
	}

	switch p.peek(i).Kind {
	case kwTABLE:
		// Try CREATE TABLE ... LIKE first if LIKE appears after table name, else regular CREATE TABLE.
		stmt, err := p.parseCreateTableLike()
		if err == nil && p.isStatementEnd() {
			return stmt, nil
		}
		p.restore(cp)
		return p.parseCreateTable()
	case kwVIEW:
		var stmt Statement
		err := p.firstComplete(func() (err error) {
			stmt, err = p.parseCreateView()
			return err
		}, func() (err error) {
			stmt, err = p.parseCreateTempViewUsing()
			return err
		})
		if err == nil && temporary {
			stmt.(*ParsedStmt).ObjectType = "TEMPORARY VIEW"
		}
		return stmt, err
	case kwFUNCTION:
		stmt, err := p.parseCreateFunction()
		if err == nil && temporary {
			stmt.(*ParsedStmt).ObjectType = "TEMPORARY FUNCTION"
		}
		return stmt, err
	}

	return nil, p.errorAt(p.peek(i), "unexpected token %q after CREATE", p.peek(i).Text)
}

func (p *Parser) matchIfNotExists() bool {
	if p.cur().Kind == kwIF && p.peek(1).Kind == kwNOT && p.peek(2).Kind == kwEXISTS {
		p.advance()
		p.advance()
		p.advance()
		return true
	}
	return false
}

// matchIfErrorCapturingNotExists matches IF NOT EXISTS, or IF ! EXISTS
// (errorCapturingNot, SqlBaseParser.g4:1127), where Spark v4.0.5's visitor
// does not call blockBang: CREATE TABLE LIKE, CREATE VIEW and CREATE
// FUNCTION. CREATE NAMESPACE, CREATE TABLE, CREATE INDEX, ALTER TABLE ADD
// PARTITION and INSERT refuse `!` (SYNTAX_DISCONTINUED.BANG_EQUALS_NOT) and
// use matchIfNotExists.
func (p *Parser) matchIfErrorCapturingNotExists() bool {
	if p.cur().Kind == kwIF && (p.peek(1).Kind == kwNOT || p.peek(1).Kind == tokBang) && p.peek(2).Kind == kwEXISTS {
		p.advance()
		p.advance()
		p.advance()
		return true
	}
	return false
}

func (p *Parser) matchIfExists() bool {
	if p.cur().Kind == kwIF && p.peek(1).Kind == kwEXISTS {
		p.advance()
		p.advance()
		return true
	}
	return false
}

func (p *Parser) parseCreateNamespace() (Statement, error) {
	start := p.cur().Start
	if _, err := p.expect(kwCREATE); err != nil {
		return nil, err
	}
	if !p.matchNamespace() {
		return nil, p.errorf("expected NAMESPACE, DATABASE, or SCHEMA")
	}
	p.matchIfNotExists()
	target, err := p.parseIdentifierReference()
	if err != nil {
		return nil, err
	}
	var seenComment, seenLocation, seenProps, seenCollation, seenRetain bool
	for {
		switch p.cur().Kind {
		case kwCOMMENT:
			if seenComment {
				return nil, p.errorf("duplicate COMMENT clause in CREATE NAMESPACE")
			}
			seenComment = true
			if err := p.parseCommentSpec(); err != nil {
				return nil, err
			}
		case kwLOCATION:
			if seenLocation {
				return nil, p.errorf("duplicate LOCATION clause in CREATE NAMESPACE")
			}
			seenLocation = true
			if err := p.parseLocationSpec(); err != nil {
				return nil, err
			}
		case kwWITH:
			if seenProps {
				return nil, p.errorf("duplicate PROPERTIES clause in CREATE NAMESPACE")
			}
			seenProps = true
			p.advance()
			if !p.match(kwDBPROPERTIES, kwPROPERTIES) {
				return nil, p.errorf("expected DBPROPERTIES or PROPERTIES after WITH")
			}
			if err := p.parseNamespacePropertyList(); err != nil {
				return nil, err
			}
		case kwDEFAULT:
			if seenCollation {
				return nil, p.errorf("duplicate DEFAULT COLLATION clause in CREATE NAMESPACE")
			}
			seenCollation = true
			if err := p.parseCollationSpec(); err != nil {
				return nil, err
			}
		default:
			if p.atWords("MANAGED", "LOCATION") {
				if seenLocation {
					return nil, p.errorf("duplicate LOCATION clause in CREATE NAMESPACE")
				}
				seenLocation = true
				if err := p.parseManagedLocation(); err != nil {
					return nil, err
				}
				continue
			}
			if p.atWords("RETAIN", "DROPPED") {
				if seenRetain {
					return nil, p.errorf("duplicate RETAIN DROPPED clause in CREATE NAMESPACE")
				}
				seenRetain = true
				if err := p.parseRetainDropped("FOR"); err != nil {
					return nil, err
				}
				continue
			}
			return &ParsedStmt{Kind: StmtCreateNamespace, Target: target, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
		}
	}
}

func (p *Parser) parseCreateTable() (Statement, error) {
	start := p.cur().Start
	if _, err := p.expect(kwCREATE); err != nil {
		return nil, err
	}
	form := createTable
	if p.match(kwEXTERNAL) {
		form = createExternalTable
	}
	if _, err := p.expect(kwTABLE); err != nil {
		return nil, err
	}
	p.matchIfNotExists()
	target, err := p.parseIdentifierReference()
	if err != nil {
		return nil, err
	}
	if err := p.parseCreateOrReplaceTableBody(form); err != nil {
		return nil, err
	}
	return &ParsedStmt{Kind: StmtCreateTable, Target: target, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
}

func (p *Parser) parseReplaceTable() (Statement, error) {
	start := p.cur().Start
	if p.match(kwCREATE) {
		if _, err := p.expect(kwOR); err != nil {
			return nil, err
		}
	}
	if _, err := p.expect(kwREPLACE); err != nil {
		return nil, err
	}
	if p.cur().Kind == kwTEMPORARY {
		return p.parseCreateTempTable(start, StmtReplaceTable)
	}
	if _, err := p.expect(kwTABLE); err != nil {
		return nil, err
	}
	target, err := p.parseIdentifierReference()
	if err != nil {
		return nil, err
	}
	if err := p.parseCreateOrReplaceTableBody(replaceTable); err != nil {
		return nil, err
	}
	return &ParsedStmt{Kind: StmtReplaceTable, Target: target, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
}

// tableForm says which statement a table's body belongs to.
type tableForm int

const (
	createTable tableForm = iota
	createExternalTable
	replaceTable
)

func (p *Parser) parseCreateOrReplaceTableBody(form tableForm) error {
	if p.atClone() {
		return p.parseClone()
	}
	// Optional column list, careful not to mistake (query) for one.
	hasColDefs, hasExpectation := false, false
	if p.cur().Kind == tokLParen {
		cp := p.save()
		var err error
		hasExpectation, err = p.parseColumnList(tableColumnList)
		if err == nil {
			hasColDefs = true
		} else {
			p.restore(cp)
			if !p.looksLikeQueryStart() {
				return err
			}
		}
	}
	hasUsing := false
	if p.cur().Kind == kwUSING {
		hasUsing = true
		if err := p.parseTableProvider(); err != nil {
			return err
		}
	}
	hasTypedPartitionCols, err := p.parseCreateTableClauses(hasUsing, form == replaceTable)
	if err != nil {
		return err
	}
	if form == createTable && p.atWords("FLOW") {
		return p.parseTableFlow()
	}
	if hasExpectation && form != replaceTable {
		return p.errorf("CREATE TABLE takes expectations with a FLOW only")
	}
	if p.match(kwAS) {
		if hasColDefs {
			return p.errorf("CREATE/REPLACE TABLE AS SELECT cannot specify a column list")
		}
		if hasTypedPartitionCols {
			return p.errorf("CREATE/REPLACE TABLE AS SELECT cannot specify partition column types")
		}
		if _, err := p.parseQuery(); err != nil {
			return err
		}
	} else if p.looksLikeQueryStart() {
		if hasColDefs {
			return p.errorf("CREATE/REPLACE TABLE AS SELECT cannot specify a column list")
		}
		if hasTypedPartitionCols {
			return p.errorf("CREATE/REPLACE TABLE AS SELECT cannot specify partition column types")
		}
		if _, err := p.parseQuery(); err != nil {
			return err
		}
	}
	return nil
}

func (p *Parser) parseCreateTableClauses(hasUsing, replace bool) (bool, error) {
	var (
		hasOptions            bool
		hasOptionsPath        bool
		hasPartitionedBy      bool
		hasTypedPartitionCols bool
		hasClusterBy          bool
		hasClusteredBy        bool
		hasRowFormat          bool
		rowFmt                rowFormatKind
		hasStoredAs           bool
		storedAsFormat        string
		hasLocation           bool
		hasComment            bool
		hasCollation          bool
		hasTblProps           bool
		hasRowFilter          bool
	)
	for {
		switch p.cur().Kind {
		case kwOPTIONS:
			if hasOptions {
				return false, p.errorf("duplicate OPTIONS clause in CREATE TABLE")
			}
			hasOptions = true
			p.advance()
			optPath, err := p.parseExpressionPropertyList()
			if err != nil {
				return false, err
			}
			if optPath {
				hasOptionsPath = true
			}
		case kwPARTITIONED:
			if hasPartitionedBy {
				return false, p.errorf("duplicate PARTITIONED BY clause in CREATE TABLE")
			}
			if hasClusterBy {
				return false, p.errorf("PARTITIONED BY cannot be combined with CLUSTER BY")
			}
			hasPartitionedBy = true
			p.advance()
			if _, err := p.expect(kwBY); err != nil {
				return false, err
			}
			typed, err := p.parsePartitionFieldList()
			if err != nil {
				return false, err
			}
			if typed {
				hasTypedPartitionCols = true
			}
		case kwSKEWED:
			return false, p.errorf("CREATE TABLE ... SKEWED BY is not valid")
		case kwCLUSTER:
			if hasClusterBy {
				return false, p.errorf("duplicate CLUSTER BY clause in CREATE TABLE")
			}
			if hasPartitionedBy {
				return false, p.errorf("CLUSTER BY cannot be combined with PARTITIONED BY")
			}
			if hasClusteredBy {
				return false, p.errorf("CLUSTER BY cannot be combined with CLUSTERED BY")
			}
			hasClusterBy = true
			if err := p.parseClusterBy(); err != nil {
				return false, err
			}
		case kwCLUSTERED:
			if hasClusteredBy {
				return false, p.errorf("duplicate CLUSTERED BY clause in CREATE TABLE")
			}
			if hasClusterBy {
				return false, p.errorf("CLUSTERED BY cannot be combined with CLUSTER BY")
			}
			hasClusteredBy = true
			if err := p.parseBucketSpec(); err != nil {
				return false, err
			}
		case kwROW:
			if hasUsing {
				return false, p.errorf("ROW FORMAT cannot be combined with USING")
			}
			if hasRowFormat {
				return false, p.errorf("duplicate ROW FORMAT clause in CREATE TABLE")
			}
			hasRowFormat = true
			rf, err := p.parseRowFormatKind()
			if err != nil {
				return false, err
			}
			rowFmt = rf
		case kwSTORED:
			if hasUsing {
				return false, p.errorf("STORED AS cannot be combined with USING")
			}
			if hasStoredAs {
				return false, p.errorf("duplicate STORED AS clause in CREATE TABLE")
			}
			hasStoredAs = true
			ff, err := p.parseCreateFileFormat(false)
			if err != nil {
				return false, err
			}
			storedAsFormat = ff
		case kwLOCATION:
			if hasLocation {
				return false, p.errorf("duplicate LOCATION clause in CREATE TABLE")
			}
			hasLocation = true
			if err := p.parseLocationSpec(); err != nil {
				return false, err
			}
			if p.cur().Kind == kwWITH && p.peek(1).Kind == tokLParen {
				if replace {
					return false, p.errorf("REPLACE TABLE ... WITH CREDENTIAL is not valid")
				}
				if err := p.parseCredentialClause(false); err != nil {
					return false, err
				}
			}
		case kwCOMMENT:
			if hasComment {
				return false, p.errorf("duplicate COMMENT clause in CREATE TABLE")
			}
			hasComment = true
			if err := p.parseCommentSpec(); err != nil {
				return false, err
			}
		case kwDEFAULT:
			if hasCollation {
				return false, p.errorf("duplicate DEFAULT COLLATION clause in CREATE TABLE")
			}
			hasCollation = true
			if err := p.parseCollationSpec(); err != nil {
				return false, err
			}
		case kwTBLPROPERTIES:
			if hasTblProps {
				return false, p.errorf("duplicate TBLPROPERTIES clause in CREATE TABLE")
			}
			hasTblProps = true
			p.advance()
			if err := p.parseTablePropertyList(); err != nil {
				return false, err
			}
		default:
			if p.atWords("WITH", "ROW", "FILTER") {
				if hasRowFilter {
					return false, p.errorf("duplicate WITH ROW FILTER clause in CREATE TABLE")
				}
				hasRowFilter = true
				if err := p.parseWithRowFilter(); err != nil {
					return false, err
				}
				continue
			}
			if replace && p.atCopyClause() {
				if err := p.parseCopyClause(); err != nil {
					return false, err
				}
				continue
			}
			if hasOptionsPath && hasLocation {
				return false, p.errorf("duplicated table paths: LOCATION and OPTIONS path cannot both be specified")
			}
			if msg := validateRowAndFileFormat(rowFmt, storedAsFormat); msg != "" {
				return false, p.errorf("%s", msg)
			}
			return hasTypedPartitionCols, nil
		}
	}
}

func (p *Parser) parseCreateTableLike() (Statement, error) {
	start := p.cur().Start
	if _, err := p.expect(kwCREATE); err != nil {
		return nil, err
	}
	if _, err := p.expect(kwTABLE); err != nil {
		return nil, err
	}
	p.matchIfErrorCapturingNotExists()
	target, err := p.parseMultipartIdentifier()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(kwLIKE); err != nil {
		return nil, err
	}
	if _, err := p.parseNamedTable(); err != nil {
		return nil, err
	}
	var hasUsing, hasRowFormat, hasStoredAs, hasLocation, hasTblProps bool
	var rowFmt rowFormatKind
	var storedAsFormat string
	for {
		switch p.cur().Kind {
		case kwUSING:
			if hasUsing {
				return nil, p.errorf("duplicate USING clause in CREATE TABLE LIKE")
			}
			hasUsing = true
			if err := p.parseTableProvider(); err != nil {
				return nil, err
			}
		case kwROW:
			if hasRowFormat {
				return nil, p.errorf("duplicate ROW FORMAT clause in CREATE TABLE LIKE")
			}
			hasRowFormat = true
			rf, err := p.parseRowFormatKind()
			if err != nil {
				return nil, err
			}
			rowFmt = rf
		case kwSTORED:
			if hasStoredAs {
				return nil, p.errorf("duplicate STORED AS clause in CREATE TABLE LIKE")
			}
			hasStoredAs = true
			ff, err := p.parseCreateFileFormat(false)
			if err != nil {
				return nil, err
			}
			storedAsFormat = ff
		case kwLOCATION:
			if hasLocation {
				return nil, p.errorf("duplicate LOCATION clause in CREATE TABLE LIKE")
			}
			hasLocation = true
			if err := p.parseLocationSpec(); err != nil {
				return nil, err
			}
		case kwTBLPROPERTIES:
			if hasTblProps {
				return nil, p.errorf("duplicate TBLPROPERTIES clause in CREATE TABLE LIKE")
			}
			hasTblProps = true
			p.advance()
			if err := p.parseTablePropertyList(); err != nil {
				return nil, err
			}
		default:
			if hasUsing && (hasRowFormat || hasStoredAs) {
				return nil, p.errorf("CREATE TABLE LIKE cannot combine USING with ROW FORMAT or STORED AS")
			}
			if msg := validateRowAndFileFormat(rowFmt, storedAsFormat); msg != "" {
				return nil, p.errorf("%s", msg)
			}
			// SparkSqlAstBuilder.visitCreateTableLike requires a file format
			// beside ROW FORMAT SERDE (_LEGACY_ERROR_TEMP_0047: 'ROW FORMAT'
			// must be used with 'STORED AS').
			if rowFmt == rowFormatSerde && !hasStoredAs {
				return nil, p.errorf("CREATE TABLE LIKE: ROW FORMAT SERDE must be used with STORED AS")
			}
			return &ParsedStmt{Kind: StmtCreateTableLike, Target: target, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
		}
	}
}

func (p *Parser) parseCreateView() (Statement, error) {
	start := p.cur().Start
	if _, err := p.expect(kwCREATE); err != nil {
		return nil, err
	}
	isReplace := false
	if p.match(kwOR) {
		if _, err := p.expect(kwREPLACE); err != nil {
			return nil, err
		}
		isReplace = true
	}
	isGlobal := p.match(kwGLOBAL)
	isTemp := p.match(kwTEMPORARY)
	if isGlobal && !isTemp {
		return nil, p.errorf("expected TEMPORARY, got %q", p.cur().Text)
	}
	if _, err := p.expect(kwVIEW); err != nil {
		return nil, err
	}
	ifNotExists := p.matchIfErrorCapturingNotExists()
	if isReplace && ifNotExists {
		return nil, p.errorf("CREATE OR REPLACE VIEW cannot specify IF NOT EXISTS")
	}
	if isTemp && ifNotExists {
		return nil, p.errorf("CREATE TEMPORARY VIEW cannot specify IF NOT EXISTS")
	}
	first := p.pos
	target, _, targetLoc, _, err := p.parseIdentifierReferenceParts()
	if err != nil {
		return nil, err
	}
	if isTemp && !isGlobal {
		if err := p.checkTemporaryName(first); err != nil {
			return nil, err
		}
	}
	if p.cur().Kind == tokLParen {
		if p.peek(1).Kind == tokRParen {
			p.advance()
			p.advance()
		} else if err := p.parseIdentifierCommentList(); err != nil {
			return nil, err
		}
	}
	var seenComment, seenBinding, seenCollation, seenTblProps, seenMetrics, seenYAML, seenCopy bool
	for {
		// A metric view (sql-ref-syntax-ddl-create-view): WITH METRICS and
		// LANGUAGE YAML, both or neither.
		if !seenMetrics && p.matchWords("WITH", "METRICS") {
			seenMetrics = true
			continue
		}
		if !seenYAML && p.matchWords("LANGUAGE", "YAML") {
			seenYAML = true
			continue
		}
		// The workspace knows the other properties parseCopyClause reads and
		// answers that a view does not take them yet.
		if isReplace && !isTemp && !seenCopy && p.atCopyClause() && p.peek(1).Kind == tokAsterisk {
			seenCopy = true
			if err := p.parseCopyClause(); err != nil {
				return nil, err
			}
			continue
		}
		switch p.cur().Kind {
		case kwCOMMENT:
			if seenComment {
				return nil, p.errorf("duplicate COMMENT clause in CREATE VIEW")
			}
			seenComment = true
			if err := p.parseCommentSpec(); err != nil {
				return nil, err
			}
		case kwWITH:
			if isTemp {
				return nil, p.errorf("WITH SCHEMA clause is not supported on TEMPORARY VIEW")
			}
			if seenBinding {
				return nil, p.errorf("duplicate WITH SCHEMA clause in CREATE VIEW")
			}
			seenBinding = true
			if err := p.parseSchemaBinding(); err != nil {
				return nil, err
			}
		case kwDEFAULT:
			if seenCollation {
				return nil, p.errorf("duplicate DEFAULT COLLATION clause in CREATE VIEW")
			}
			seenCollation = true
			if err := p.parseCollationSpec(); err != nil {
				return nil, err
			}
		case kwPARTITIONED:
			return nil, p.errorf("CREATE VIEW ... PARTITIONED ON is not valid")
		case kwTBLPROPERTIES:
			if seenTblProps {
				return nil, p.errorf("duplicate TBLPROPERTIES clause in CREATE VIEW")
			}
			seenTblProps = true
			p.advance()
			if err := p.parsePropertyList(); err != nil {
				return nil, err
			}
		default:
			goto expectAs
		}
	}
expectAs:
	if isTemp && seenTblProps && !seenMetrics {
		return nil, p.errorf("TBLPROPERTIES is not allowed on CREATE TEMPORARY VIEW")
	}
	if _, err := p.expect(kwAS); err != nil {
		return nil, err
	}
	if seenMetrics || seenYAML {
		if !seenMetrics || !seenYAML || seenCopy {
			return nil, p.errorf("a metric view needs both WITH METRICS and LANGUAGE YAML")
		}
		if err := p.parseDollarQuoted(); err != nil {
			return nil, err
		}
		stmt := p.stmtFrom(start, StmtCreateView, "", target)
		stmt.TargetLoc = targetLoc
		return stmt, nil
	}
	p.resetQueryMeta()
	if _, err := p.parseQuery(); err != nil {
		return nil, err
	}
	return &ParsedStmt{
		Kind:      StmtCreateView,
		Target:    target,
		TargetLoc: targetLoc,
		TableRefs: p.takeTableRefs(),
		Loc:       ast.Loc{Start: start, End: p.prevEnd()},
	}, nil
}

func (p *Parser) parseCreateTempViewUsing() (Statement, error) {
	start := p.cur().Start
	if _, err := p.expect(kwCREATE); err != nil {
		return nil, err
	}
	if p.match(kwOR) {
		if _, err := p.expect(kwREPLACE); err != nil {
			return nil, err
		}
	}
	isGlobal := p.match(kwGLOBAL)
	if _, err := p.expect(kwTEMPORARY); err != nil {
		return nil, err
	}
	if _, err := p.expect(kwVIEW); err != nil {
		return nil, err
	}
	first := p.pos
	target, err := p.parseTableIdentifier()
	if err != nil {
		return nil, err
	}
	if !isGlobal {
		if err := p.checkTemporaryName(first); err != nil {
			return nil, err
		}
	}
	if p.match(tokLParen) {
		if _, err := p.parseColTypeList(); err != nil {
			return nil, err
		}
		if _, err := p.expect(tokRParen); err != nil {
			return nil, err
		}
	}
	if err := p.parseTableProvider(); err != nil {
		return nil, err
	}
	if p.match(kwOPTIONS) {
		if err := p.parsePropertyList(); err != nil {
			return nil, err
		}
	}
	return &ParsedStmt{Kind: StmtCreateView, Target: target, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
}

func (p *Parser) parseCreateFunction() (Statement, error) {
	start := p.cur().Start
	if _, err := p.expect(kwCREATE); err != nil {
		return nil, err
	}
	isReplace := false
	if p.match(kwOR) {
		if _, err := p.expect(kwREPLACE); err != nil {
			return nil, err
		}
		isReplace = true
	}
	isTemp := p.match(kwTEMPORARY)
	if _, err := p.expect(kwFUNCTION); err != nil {
		return nil, err
	}
	ifNotExists := p.matchIfErrorCapturingNotExists()
	if isReplace && ifNotExists {
		return nil, p.errorf("CREATE OR REPLACE FUNCTION cannot specify IF NOT EXISTS")
	}
	if isTemp && ifNotExists {
		return nil, p.errorf("CREATE TEMPORARY FUNCTION cannot specify IF NOT EXISTS")
	}
	first := p.pos
	target, err := p.parseIdentifierReference()
	if err != nil {
		return nil, err
	}
	if isTemp {
		if err := p.checkTemporaryName(first); err != nil {
			return nil, err
		}
	}

	// A function with parameters is written in SQL, or in another language with
	// a dollar-quoted body.
	if p.match(tokLParen) {
		if !p.match(tokRParen) {
			for {
				if err := p.parseRoutineParameter(true); err != nil {
					return nil, err
				}
				if !p.match(tokComma) {
					break
				}
			}
			if _, err := p.expect(tokRParen); err != nil {
				return nil, err
			}
		}
		if err := p.firstComplete(p.parseSQLFunctionTail, p.parseExternalFunctionTail); err != nil {
			return nil, err
		}
		return p.stmtFrom(start, StmtCreateFunction, "", target), nil
	}

	// Class-based function: AS stringLit (USING resource (, resource)*)?
	if _, err := p.expect(kwAS); err != nil {
		return nil, err
	}
	if err := p.parseStringLit(); err != nil {
		return nil, err
	}
	if p.match(kwUSING) {
		for {
			resType, err := p.parseIdentifier()
			if err != nil {
				return nil, err
			}
			if !isValidFunctionResourceType(resType) {
				return nil, p.errorf("unsupported function resource type %q; expected JAR, FILE, or ARCHIVE", resType)
			}
			if err := p.parseStringLit(); err != nil {
				return nil, err
			}
			if !p.match(tokComma) {
				break
			}
		}
	}
	return &ParsedStmt{Kind: StmtCreateFunction, Target: target, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
}

// parseSQLFunctionTail parses [RETURNS type | RETURNS TABLE [(columns)]], the
// routine characteristics and the body of a SQL function
// (sql-ref-syntax-ddl-create-sql-function).
func (p *Parser) parseSQLFunctionTail() error {
	if p.cur().Kind == kwRETURNS && p.peek(1).Kind != kwNULL {
		p.advance()
		if p.match(kwTABLE) {
			if p.match(tokLParen) {
				if _, err := p.parseColTypeList(); err != nil {
					return err
				}
				if _, err := p.expect(tokRParen); err != nil {
					return err
				}
			}
		} else if err := p.parseDataType(); err != nil {
			return err
		}
	}
	if err := p.parseRoutineCharacteristics(); err != nil {
		return err
	}
	if _, err := p.expect(kwRETURN); err != nil {
		return err
	}
	p.inFunctionBody = true
	defer func() { p.inFunctionBody = false }()
	return p.firstComplete(func() error {
		_, err := p.parseQuery()
		return err
	}, func() error {
		_, err := p.parseExpression()
		return err
	})
}

func (p *Parser) parseCreateIndex() (Statement, error) {
	start := p.cur().Start
	if _, err := p.expect(kwCREATE); err != nil {
		return nil, err
	}
	if _, err := p.expect(kwINDEX); err != nil {
		return nil, err
	}
	p.matchIfNotExists()
	target, err := p.parseIdentifier()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(kwON); err != nil {
		return nil, err
	}
	if p.cur().Kind == kwTABLE && p.peek(1).Kind != tokDot && p.peek(1).Kind != tokLParen && p.peek(1).Kind != kwUSING && p.peek(1).Kind != tokEOF && p.peek(1).Kind != tokSemicolon {
		p.advance()
	}
	if p.cur().Kind == kwIDENTIFIER && p.peek(1).Kind == tokLParen {
		closeOff := p.matchingCloseOffset(1)
		if closeOff > 0 && p.peek(closeOff+1).Kind != tokLParen && p.peek(closeOff+1).Kind != kwUSING {
			// The workspace reads ON identifier (a) as a table and its column.
			if _, err := p.parseIdentifierReference(); err != nil {
				return nil, err
			}
			return p.stmtFrom(start, StmtCreateIndex, "", target), nil
		} else if _, err := p.parseIdentifierReference(); err != nil {
			return nil, err
		}
	} else if _, err := p.parseIdentifierReference(); err != nil {
		return nil, err
	}
	if p.match(kwUSING) {
		if _, err := p.parseIdentifier(); err != nil {
			return nil, err
		}
	}
	if _, err := p.expect(tokLParen); err != nil {
		return nil, err
	}
	for {
		if _, err := p.parseMultipartIdentifier(); err != nil {
			return nil, err
		}
		if p.match(kwOPTIONS) {
			if err := p.parsePropertyList(); err != nil {
				return nil, err
			}
		}
		if !p.match(tokComma) {
			break
		}
	}
	if _, err := p.expect(tokRParen); err != nil {
		return nil, err
	}
	if p.match(kwOPTIONS) {
		if err := p.parsePropertyList(); err != nil {
			return nil, err
		}
	}
	return &ParsedStmt{Kind: StmtCreateIndex, Target: target, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
}

func (p *Parser) parseAlterStatement() (Statement, error) {
	start := p.cur().Start
	if p.atWords("ALTER", "MATERIALIZED", "VIEW") || p.atWords("ALTER", "STREAMING", "TABLE") {
		return p.parseAlterRefreshed()
	}
	parse := p.parseAlterNamespace
	switch p.peek(1).Kind {
	case kwNAMESPACE, kwDATABASE, kwSCHEMA:
	case kwTABLE:
		parse = p.parseAlterTable
	case kwVIEW:
		parse = p.parseAlterView
	default:
		p.advance()
		return p.parseAlterObject(start)
	}
	var stmt Statement
	err := p.firstComplete(func() (err error) {
		stmt, err = parse()
		return err
	}, func() (err error) {
		// ALTER TABLE OWNER TO a: a table named table.
		p.advance()
		stmt, err = p.parseAlterObject(start)
		return err
	})
	return stmt, err
}

func (p *Parser) parseAlterNamespace() (Statement, error) {
	start := p.cur().Start
	if _, err := p.expect(kwALTER); err != nil {
		return nil, err
	}
	if !p.matchNamespace() {
		return nil, p.errorf("expected NAMESPACE, DATABASE, or SCHEMA")
	}
	target, err := p.parseIdentifierReference()
	if err != nil {
		return nil, err
	}
	if ok, err := p.parseAlterContainerAction(); ok {
		if err != nil {
			return nil, err
		}
		return p.stmtFrom(start, StmtAlterNamespace, "", target), nil
	}
	if p.match(kwSET) {
		if p.cur().Kind == kwLOCATION {
			if err := p.parseLocationSpec(); err != nil {
				return nil, err
			}
			return &ParsedStmt{Kind: StmtAlterNamespace, Target: target, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
		}
		if !p.match(kwDBPROPERTIES, kwPROPERTIES) {
			return nil, p.errorf("expected DBPROPERTIES, PROPERTIES, or LOCATION")
		}
		if err := p.parseNamespacePropertyList(); err != nil {
			return nil, err
		}
		return &ParsedStmt{Kind: StmtAlterNamespace, Target: target, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
	}
	if p.match(kwUNSET) {
		if !p.match(kwDBPROPERTIES, kwPROPERTIES) {
			return nil, p.errorf("expected DBPROPERTIES or PROPERTIES")
		}
		if err := p.parseNamespacePropertyKeyList(); err != nil {
			return nil, err
		}
		return &ParsedStmt{Kind: StmtAlterNamespace, Target: target, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
	}
	return nil, p.errorf("expected SET or UNSET in ALTER NAMESPACE")
}

func (p *Parser) parseAlterView() (Statement, error) {
	start := p.cur().Start
	if _, err := p.expect(kwALTER); err != nil {
		return nil, err
	}
	if _, err := p.expect(kwVIEW); err != nil {
		return nil, err
	}
	target, _, targetLoc, _, err := p.parseIdentifierReferenceParts()
	if err != nil {
		return nil, err
	}
	if ok, err := p.parseAlterViewDatabricks(); ok {
		if err != nil {
			return nil, err
		}
		stmt := p.stmtFrom(start, StmtAlterView, "", target)
		stmt.TargetLoc = targetLoc
		return stmt, nil
	}
	switch p.cur().Kind {
	case kwRENAME:
		p.advance()
		if _, err := p.expect(kwTO); err != nil {
			return nil, err
		}
		if _, err := p.parseMultipartIdentifier(); err != nil {
			return nil, err
		}
	case kwSET:
		p.advance()
		if _, err := p.expect(kwTBLPROPERTIES); err != nil {
			return nil, err
		}
		if err := p.parsePropertyList(); err != nil {
			return nil, err
		}
	case kwUNSET:
		p.advance()
		if _, err := p.expect(kwTBLPROPERTIES); err != nil {
			return nil, err
		}
		if p.match(kwIF) {
			if _, err := p.expect(kwEXISTS); err != nil {
				return nil, err
			}
		}
		if err := p.parsePropertyKeyList(); err != nil {
			return nil, err
		}
	case kwADD:
		p.advance()
		if p.match(kwIF) {
			if !p.matchNot() {
				return nil, p.errorf("expected NOT after IF")
			}
			if _, err := p.expect(kwEXISTS); err != nil {
				return nil, err
			}
		}
		if err := p.parsePartitionSpecLocation(); err != nil {
			return nil, err
		}
		for p.cur().Kind == kwPARTITION {
			if err := p.parsePartitionSpecLocation(); err != nil {
				return nil, err
			}
		}
	case kwDROP:
		p.advance()
		if p.match(kwIF) {
			if _, err := p.expect(kwEXISTS); err != nil {
				return nil, err
			}
		}
		if err := p.parsePartitionSpec(true); err != nil {
			return nil, err
		}
		for p.match(tokComma) {
			if err := p.parsePartitionSpec(true); err != nil {
				return nil, err
			}
		}
		p.match(kwPURGE)
	case kwWITH:
		// Could be WITH SCHEMA ... (schemaBinding) or WITH cte ... (alterViewQuery)!
		cp := p.save()
		if err := p.parseSchemaBinding(); err == nil && p.isStatementEnd() {
			return &ParsedStmt{Kind: StmtAlterView, Target: target, TargetLoc: targetLoc, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
		}
		p.restore(cp)
		p.resetQueryMeta()
		if _, err := p.parseQuery(); err != nil {
			return nil, err
		}
		return &ParsedStmt{Kind: StmtAlterView, Target: target, TargetLoc: targetLoc, TableRefs: p.takeTableRefs(), Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
	case kwAS:
		p.advance()
		p.resetQueryMeta()
		if _, err := p.parseQuery(); err != nil {
			return nil, err
		}
		return &ParsedStmt{Kind: StmtAlterView, Target: target, TargetLoc: targetLoc, TableRefs: p.takeTableRefs(), Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
	default:
		p.resetQueryMeta()
		if _, err := p.parseQuery(); err != nil {
			return nil, err
		}
		return &ParsedStmt{Kind: StmtAlterView, Target: target, TargetLoc: targetLoc, TableRefs: p.takeTableRefs(), Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
	}
	return &ParsedStmt{Kind: StmtAlterView, Target: target, TargetLoc: targetLoc, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
}

func (p *Parser) parseAlterTable() (Statement, error) {
	start := p.cur().Start

	if _, err := p.expect(kwALTER); err != nil {
		return nil, err
	}
	if _, err := p.expect(kwTABLE); err != nil {
		return nil, err
	}
	target, err := p.parseIdentifierReference()
	if err != nil {
		return nil, err
	}

	if ok, err := p.parseAlterTableDatabricks(); ok {
		if err != nil {
			return nil, err
		}
		return p.stmtFrom(start, StmtAlterTable, "", target), nil
	}

	// Optional leading partitionSpec (used by hiveChangeColumn, hiveReplaceColumns,
	// setTableSerDe, renameTablePartition, setTableLocation).
	if p.cur().Kind == kwPARTITION {
		if err := p.parsePartitionSpec(true); err != nil {
			return nil, err
		}
		switch p.cur().Kind {
		case kwRENAME:
			p.advance()
			if _, err := p.expect(kwTO); err != nil {
				return nil, err
			}
			if err := p.parsePartitionSpec(true); err != nil {
				return nil, err
			}
			return &ParsedStmt{Kind: StmtAlterTable, Target: target, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
		case kwCHANGE:
			if err := p.parseHiveChangeColumnTail(); err != nil {
				return nil, err
			}
			return &ParsedStmt{Kind: StmtAlterTable, Target: target, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
		case kwREPLACE:
			if err := p.parseHiveReplaceColumnsTail(); err != nil {
				return nil, err
			}
			return &ParsedStmt{Kind: StmtAlterTable, Target: target, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
		case kwSET:
			if err := p.parseAlterTableSetWithOptionalPart(true); err != nil {
				return nil, err
			}
			return &ParsedStmt{Kind: StmtAlterTable, Target: target, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
		default:
			return nil, p.errorf("unexpected token %q after PARTITION in ALTER TABLE", p.cur().Text)
		}
	}

	var renamed string
	switch p.cur().Kind {
	case kwADD:
		p.advance()
		if p.match(kwCOLUMN, kwCOLUMNS) {
			if p.match(tokLParen) {
				if err := p.parseQualifiedColTypeWithPositionList(); err != nil {
					return nil, err
				}
				if _, err := p.expect(tokRParen); err != nil {
					return nil, err
				}
			} else {
				if err := p.parseQualifiedColTypeWithPositionList(); err != nil {
					return nil, err
				}
			}
			return &ParsedStmt{Kind: StmtAlterTable, Target: target, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
		}
		if p.match(kwIF) {
			if _, err := p.expect(kwNOT); err != nil {
				return nil, err
			}
			if _, err := p.expect(kwEXISTS); err != nil {
				return nil, err
			}
		}
		if err := p.parsePartitionSpecLocation(); err != nil {
			return nil, err
		}
		for p.cur().Kind == kwPARTITION {
			if err := p.parsePartitionSpecLocation(); err != nil {
				return nil, err
			}
		}

	case kwRENAME:
		p.advance()
		if p.match(kwCOLUMN) {
			if _, err := p.parseMultipartIdentifier(); err != nil {
				return nil, err
			}
			if _, err := p.expect(kwTO); err != nil {
				return nil, err
			}
			if _, err := p.parseErrorCapturingIdentifier(); err != nil {
				return nil, err
			}
		} else {
			if _, err := p.expect(kwTO); err != nil {
				return nil, err
			}
			if renamed, err = p.parseMultipartIdentifier(); err != nil {
				return nil, err
			}
		}

	case kwDROP:
		p.advance()
		if p.match(kwCOLUMN, kwCOLUMNS) {
			p.matchIfExists()
			if p.match(tokLParen) {
				if _, err := p.parseMultipartIdentifierList(); err != nil {
					return nil, err
				}
				if _, err := p.expect(tokRParen); err != nil {
					return nil, err
				}
			} else {
				if _, err := p.parseMultipartIdentifierList(); err != nil {
					return nil, err
				}
			}
			return &ParsedStmt{Kind: StmtAlterTable, Target: target, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
		}
		if p.match(kwIF) {
			if _, err := p.expect(kwEXISTS); err != nil {
				return nil, err
			}
		}
		if err := p.parsePartitionSpec(true); err != nil {
			return nil, err
		}
		for p.match(tokComma) {
			if err := p.parsePartitionSpec(true); err != nil {
				return nil, err
			}
		}
		p.match(kwPURGE)

	case kwSET:
		if err := p.parseAlterTableSetWithOptionalPart(false); err != nil {
			return nil, err
		}

	case kwUNSET:
		p.advance()
		if _, err := p.expect(kwTBLPROPERTIES); err != nil {
			return nil, err
		}
		if p.match(kwIF) {
			if _, err := p.expect(kwEXISTS); err != nil {
				return nil, err
			}
		}
		if err := p.parseTablePropertyKeyList(); err != nil {
			return nil, err
		}

	case kwALTER, kwCHANGE:
		cpCol := p.save()
		// Try alterTableAlterColumn first, then hiveChangeColumn (if CHANGE).
		if err := p.parseAlterColumnSpecListTail(); err == nil && p.isStatementEnd() {
			return &ParsedStmt{Kind: StmtAlterTable, Target: target, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
		}
		p.restore(cpCol)
		if p.cur().Kind == kwCHANGE {
			if err := p.parseHiveChangeColumnTail(); err != nil {
				return nil, err
			}
			return &ParsedStmt{Kind: StmtAlterTable, Target: target, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
		}
		return nil, p.errorf("invalid ALTER TABLE ALTER COLUMN clause")

	case kwREPLACE:
		if err := p.parseHiveReplaceColumnsTail(); err != nil {
			return nil, err
		}
		return &ParsedStmt{Kind: StmtAlterTable, Target: target, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil

	case kwRECOVER:
		p.advance()
		if _, err := p.expect(kwPARTITIONS); err != nil {
			return nil, err
		}

	case kwCLUSTER:
		if p.peek(1).Kind == kwBY && p.peek(2).Kind == kwNONE {
			p.advance()
			p.advance()
			p.advance()
		} else {
			if err := p.parseClusterBySpec(); err != nil {
				return nil, err
			}
		}

	case kwDEFAULT:
		if err := p.parseCollationSpec(); err != nil {
			return nil, err
		}

	default:
		return nil, p.errorf("unexpected token %q in ALTER TABLE", p.cur().Text)
	}

	return &ParsedStmt{Kind: StmtAlterTable, Target: target, RenamedTo: renamed, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
}

func (p *Parser) parseAlterTableSetWithOptionalPart(hasPartition bool) error {
	if _, err := p.expect(kwSET); err != nil {
		return err
	}
	switch p.cur().Kind {
	case kwTBLPROPERTIES:
		if hasPartition {
			return p.errorf("SET TBLPROPERTIES is not allowed after PARTITION in ALTER TABLE")
		}
		p.advance()
		return p.parseTablePropertyList()
	case kwSERDE:
		p.advance()
		if err := p.parseStringLit(); err != nil {
			return err
		}
		if p.match(kwWITH) {
			if _, err := p.expect(kwSERDEPROPERTIES); err != nil {
				return err
			}
			return p.parsePropertyList()
		}
		return nil
	case kwSERDEPROPERTIES:
		p.advance()
		return p.parsePropertyList()
	case kwLOCATION:
		return p.parseLocationSpec()
	default:
		return p.errorf("unexpected token %q after ALTER TABLE ... SET", p.cur().Text)
	}
}

func (p *Parser) parseAlterColumnSpecListTail() error {
	if !p.match(kwALTER, kwCHANGE) {
		return p.errorf("expected ALTER or CHANGE")
	}
	if p.cur().Kind == kwCOLUMN {
		cp := p.save()
		p.advance()
		if err := p.parseAlterColumnSpecs(); err == nil && p.isStatementEnd() {
			return nil
		}
		p.restore(cp)
	}
	return p.parseAlterColumnSpecs()
}

func (p *Parser) parseAlterColumnSpecs() error {
	if err := p.parseAlterColumnSpec(); err != nil {
		return err
	}
	for p.match(tokComma) {
		if err := p.parseAlterColumnSpec(); err != nil {
			return err
		}
	}
	return nil
}

func (p *Parser) parseAlterColumnSpec() error {
	if _, err := p.parseMultipartIdentifier(); err != nil {
		return err
	}
	switch p.cur().Kind {
	case kwTYPE:
		p.advance()
		return p.parseDataType()
	case kwCOMMENT:
		return p.parseCommentSpec()
	case kwFIRST, kwAFTER:
		return p.parseColPosition()
	case kwSYNC:
		return p.expectWords("SYNC", "IDENTITY")
	case kwSET:
		p.advance()
		if p.cur().Kind == kwDEFAULT {
			return p.parseDefaultExpression()
		}
		if !p.matchErrorCapturingNot() {
			return p.errorf("expected NOT NULL or DEFAULT after SET")
		}
		_, err := p.expect(kwNULL)
		return err
	case kwDROP:
		p.advance()
		if p.match(kwDEFAULT) {
			return nil
		}
		if !p.matchErrorCapturingNot() {
			return p.errorf("expected NOT NULL or DEFAULT after DROP")
		}
		_, err := p.expect(kwNULL)
		return err
	}
	return p.errorf("expected TYPE, COMMENT, FIRST, AFTER, SET, or DROP in ALTER COLUMN specification, got %q", p.cur().Text)
}

func (p *Parser) parseHiveChangeColumnTail() error {
	if _, err := p.expect(kwCHANGE); err != nil {
		return err
	}
	if p.cur().Kind == kwCOLUMN {
		cp := p.save()
		p.advance()
		if err := p.parseHiveChangeColumnBody(); err == nil && p.isStatementEnd() {
			return nil
		}
		p.restore(cp)
	}
	return p.parseHiveChangeColumnBody()
}

func (p *Parser) parseHiveChangeColumnBody() error {
	oldCol, err := p.parseMultipartIdentifier()
	if err != nil {
		return err
	}
	newCol, err := p.parseErrorCapturingIdentifier()
	if err != nil {
		return err
	}
	// Spark v4.0.5 AstBuilder.visitHiveChangeColumn rejects column renaming
	// (newCol must match the leaf name of oldCol, ignoring dots inside backticks).
	parts := splitMultipartIdent(oldCol)
	leaf := parts[len(parts)-1]
	if exactIdentName(leaf) != exactIdentName(newCol) {
		return p.errorf("ALTER TABLE CHANGE COLUMN cannot rename column %q to %q", oldCol, newCol)
	}
	if err := p.parseDataType(); err != nil {
		return err
	}
	if p.cur().Kind == kwNOT && p.peek(1).Kind == kwNULL {
		p.advance()
		p.advance()
	}
	if p.cur().Kind == kwCOMMENT {
		if err := p.parseCommentSpec(); err != nil {
			return err
		}
	}
	if p.cur().Kind == kwFIRST || p.cur().Kind == kwAFTER {
		return p.parseColPosition()
	}
	return nil
}

func (p *Parser) parseHiveReplaceColumnsTail() error {
	if _, err := p.expect(kwREPLACE); err != nil {
		return err
	}
	if _, err := p.expect(kwCOLUMNS); err != nil {
		return err
	}
	if _, err := p.expect(tokLParen); err != nil {
		return err
	}
	// Spark v4.0.5 AstBuilder.visitHiveReplaceColumns rejects nested column
	// names, NOT NULL, DEFAULT, and column positions (FIRST/AFTER), accepting
	// only simple column name + dataType + optional COMMENT.
	for {
		if _, err := p.parseErrorCapturingIdentifier(); err != nil {
			return err
		}
		if p.cur().Kind == tokDot {
			return p.errorf("nested column names are not supported in REPLACE COLUMNS")
		}
		if err := p.parseTableSchemaDataType(); err != nil {
			return err
		}
		if p.cur().Kind == kwCOMMENT {
			if err := p.parseCommentSpec(); err != nil {
				return err
			}
		}
		if !p.match(tokComma) {
			break
		}
	}
	_, err := p.expect(tokRParen)
	return err
}

// droppable is one form of DROP. Its keyword names the kind of object, and
// options are what may follow the object's name.
type droppable struct {
	words    string
	kind     StmtKind
	name     nameParts
	ifExists bool
	options  []string
}

var droppables = []droppable{
	{"NAMESPACE", StmtDropNamespace, anyName, true, []string{"RESTRICT", "CASCADE"}},
	{"DATABASE", StmtDropNamespace, anyName, true, []string{"RESTRICT", "CASCADE"}},
	{"SCHEMA", StmtDropNamespace, anyName, true, []string{"RESTRICT", "CASCADE"}},
	{"TABLE", StmtDropTable, anyName, true, []string{"PURGE", "FORCE"}},
	{"TEMPORARY TABLE", StmtDropTable, anyName, true, nil},
	{"TEMP TABLE", StmtDropTable, anyName, true, nil},
	{"VIEW", StmtDropView, anyName, true, nil},
	{"MATERIALIZED VIEW", StmtDropView, anyName, true, nil},
	{"FUNCTION", StmtDropFunction, anyName, true, nil},
	{"TEMPORARY FUNCTION", StmtDropFunction, anyName, true, nil},
	{"TEMP FUNCTION", StmtDropFunction, anyName, true, nil},
	{"TEMPORARY VARIABLE", StmtDropVariable, anyName, true, nil},
	{"TEMP VARIABLE", StmtDropVariable, anyName, true, nil},
	{"TEMPORARY VAR", StmtDropVariable, anyName, true, nil},
	{"TEMP VAR", StmtDropVariable, anyName, true, nil},
	{"PROCEDURE", StmtDropProcedure, anyName, true, nil},
	{"CATALOG", StmtDropObject, stringOrName, true, []string{"RESTRICT", "CASCADE"}},
	{"CONNECTION", StmtDropObject, oneName, true, nil},
	{"SERVER", StmtDropObject, oneName, true, nil},
	{"CREDENTIAL", StmtDropObject, oneName, true, []string{"FORCE"}},
	{"STORAGE CREDENTIAL", StmtDropObject, oneName, true, []string{"FORCE"}},
	{"SERVICE CREDENTIAL", StmtDropObject, oneName, true, []string{"FORCE"}},
	{"EXTERNAL LOCATION", StmtDropObject, oneName, true, []string{"FORCE"}},
	{"GROUP", StmtDropObject, oneName, false, nil},
	{"PROVIDER", StmtDropObject, oneName, true, nil},
	{"RECIPIENT", StmtDropObject, oneName, true, nil},
	{"SHARE", StmtDropObject, oneName, true, nil},
	{"VOLUME", StmtDropObject, anyName, true, nil},
}

// parseDropStatement parses DROP (sql-ref-syntax-ddl-drop-table and its
// siblings).
func (p *Parser) parseDropStatement() (Statement, error) {
	start := p.cur().Start
	if _, err := p.expect(kwDROP); err != nil {
		return nil, err
	}
	switch {
	case p.atWords("POLICY"):
		p.advance()
		target, err := p.parseErrorCapturingIdentifier()
		if err != nil {
			return nil, err
		}
		if err := p.parsePolicyScopeToEnd(); err != nil {
			return nil, err
		}
		return p.stmtFrom(start, StmtDropObject, "POLICY", target), nil
	case p.atWords("BLOOMFILTER"):
		return p.parseBloomFilterIndex(start, StmtDropIndex)
	case p.cur().Kind == kwINDEX:
		return p.parseDropIndex(start)
	}
	for _, d := range droppables {
		if !p.matchWords(strings.Fields(d.words)...) {
			continue
		}
		var target string
		form := func(ifExists bool) func() error {
			return func() (err error) {
				if ifExists {
					if err := p.expectWords("IF", "EXISTS"); err != nil {
						return err
					}
				}
				if target, err = p.parseNameOf(d.name); err != nil {
					return err
				}
				if len(d.options) > 0 {
					p.matchAnyWord(d.options...)
				}
				return nil
			}
		}
		forms := []func() error{form(false)}
		if d.ifExists {
			forms = []func() error{form(true), form(false)}
		}
		if err := p.firstComplete(forms...); err != nil {
			return nil, err
		}
		objectType := ""
		switch d.words {
		case "TEMPORARY TABLE", "TEMP TABLE":
			objectType = "TEMPORARY TABLE"
		default:
			if d.kind == StmtDropObject {
				objectType = d.words
			}
		}
		return p.stmtFrom(start, d.kind, objectType, target), nil
	}
	return nil, p.errorf("unexpected token %q after DROP", p.cur().Text)
}

// checkTemporaryName refuses the name, from the token first on, of a temporary
// view or function in a schema other than SESSION or SYSTEM.SESSION
// (INVALID_TEMP_OBJ_QUALIFIER).
func (p *Parser) checkTemporaryName(first int) error {
	parts := p.literalName(first, p.pos)
	if len(parts) < 2 {
		return nil
	}
	switch strings.ToUpper(strings.Join(parts[:len(parts)-1], ".")) {
	case "SESSION", "SYSTEM.SESSION":
		return nil
	}
	return p.errorAt(p.toks[first], "the name of a temporary object can only be qualified with SESSION")
}

// parseDropIndex parses DROP INDEX [IF EXISTS] name [ON [TABLE] table]. The
// workspace takes the statement without its ON.
func (p *Parser) parseDropIndex(start int) (Statement, error) {
	if _, err := p.expect(kwINDEX); err != nil {
		return nil, err
	}
	p.matchIfExists()
	target, err := p.parseMultipartIdentifier()
	if err != nil {
		return nil, err
	}
	if !isQualifiedIdent(target) && p.match(kwON) {
		if p.cur().Kind == kwTABLE && p.peek(1).Kind != tokDot && p.peek(1).Kind != tokEOF && p.peek(1).Kind != tokSemicolon {
			p.advance()
		}
		if _, err := p.parseIdentifierReference(); err != nil {
			return nil, err
		}
	}
	return p.stmtFrom(start, StmtDropIndex, "", target), nil
}

func (p *Parser) parseCreateVariable() (Statement, error) {
	start := p.cur().Start
	if _, err := p.expect(kwDECLARE); err != nil {
		return nil, err
	}
	if p.cur().Kind == kwOR && p.peek(1).Kind == kwREPLACE {
		p.advance()
		p.advance()
	}
	if p.cur().Kind == kwVARIABLE || p.cur().Kind == kwVAR {
		// Match Spark ANTLR's greedy `variable?` consumption: VAR/VARIABLE acts
		// as the variable name only when the next token forces it (e.g. `=`,
		// `.`, `DEFAULT <literal/expr that reads as no dataType>`, or a
		// parameterized/complex dataType like `VARCHAR(10)` or `ARRAY<INT>`).
		next := p.peek(1).Kind
		after := p.peek(2).Kind
		afterIsCall := after.isIdentifier() && p.peek(3).Kind == tokLParen && p.peek(4).Kind != tokInt
		isVarAsName := next == tokEq || next == tokDot || next == tokComma ||
			(next == kwDEFAULT && !p.isStatementEndAt(2) && (!after.isIdentifier() || afterIsCall) && after != tokLParen && after != tokEq && after != tokDot) ||
			(next.isIdentifier() && (after == tokLParen || after == tokLT))
		if !isVarAsName {
			p.advance()
		}
	}
	target, err := p.parseCreateVariableBody()
	if err != nil {
		return nil, err
	}
	return &ParsedStmt{Kind: StmtDeclare, Target: target, Loc: ast.Loc{Start: start, End: p.prevEnd()}}, nil
}

func (p *Parser) parseCreateVariableBody() (string, error) {
	target, err := p.parseIdentifierReference()
	if err != nil {
		return "", err
	}
	// One DECLARE may name several variables (sql-ref-syntax-ddl-declare-variable).
	for p.match(tokComma) {
		if _, err := p.parseIdentifierReference(); err != nil {
			return "", err
		}
	}
	// Spark requires either a dataType or a DEFAULT/= initializer (or both).
	if p.isStatementEnd() {
		return "", p.errorf("variable %q requires a data type or DEFAULT expression", target)
	}
	if p.cur().Kind == tokEq {
		p.advance()
		if _, err := p.parseExpression(); err != nil {
			return "", err
		}
		return target, nil
	}
	if p.cur().Kind == kwDEFAULT && !p.isStatementEndAt(1) {
		p.advance()
		if _, err := p.parseExpression(); err != nil {
			return "", err
		}
		return target, nil
	}
	if err := p.parseDataType(); err != nil {
		return "", err
	}
	if p.match(kwDEFAULT, tokEq) {
		if _, err := p.parseExpression(); err != nil {
			return "", err
		}
	}
	return target, nil
}
