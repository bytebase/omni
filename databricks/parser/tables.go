package parser

import (
	"strings"

	"github.com/bytebase/omni/databricks/ast"
)

// What Databricks adds to Spark's tables and views: constraints, masks, row
// filters, schedules, clones, temporary tables, materialized views, streaming
// tables and their flows. Each function names its page of
// https://docs.databricks.com/aws/en/sql/language-manual/.

// columnListKind says which statement a column list belongs to; each takes
// its own columns and constraints.
type columnListKind int

const (
	tableColumnList columnListKind = iota
	streamingColumnList
	materializedColumnList
)

// parseColumnList parses the parenthesized columns and constraints of CREATE
// TABLE (sql-ref-syntax-ddl-create-table-using), CREATE STREAMING TABLE and
// CREATE MATERIALIZED VIEW. It reports whether an expectation is among them.
func (p *Parser) parseColumnList(kind columnListKind) (bool, error) {
	if _, err := p.expect(tokLParen); err != nil {
		return false, err
	}
	if kind == materializedColumnList && p.match(tokRParen) {
		return false, nil
	}
	columns, keys, expectations := 0, 0, 0
	for {
		switch {
		case p.atTableConstraint():
			expectation, err := p.parseTableConstraint(kind)
			if err != nil {
				return false, err
			}
			if !expectation {
				keys++
			} else if expectations++; keys > 0 {
				return false, p.errorf("an expectation must come before the table's key constraints")
			}
		default:
			columns++
			if err := p.parseTableColumn(kind); err != nil {
				return false, err
			}
		}
		if !p.match(tokComma) {
			break
		}
	}
	if columns+expectations == 0 && kind == tableColumnList {
		return false, p.errorf("a table needs at least one column beside its constraints")
	}
	_, err := p.expect(tokRParen)
	return expectations > 0, err
}

func (p *Parser) atTableConstraint() bool {
	switch p.cur().Kind {
	case kwCONSTRAINT:
		return isWord(p.peek(2), "PRIMARY") || isWord(p.peek(2), "FOREIGN") || isWord(p.peek(2), "UNIQUE") ||
			isWord(p.peek(2), "CHECK") || isWord(p.peek(2), "EXPECT")
	case kwPRIMARY, kwFOREIGN:
		return isWord(p.peek(1), "KEY")
	case kwUNIQUE, kwCHECK:
		return p.peek(1).Kind == tokLParen
	}
	return false
}

// parseConstraintName parses [CONSTRAINT name].
func (p *Parser) parseConstraintName() (bool, error) {
	if !p.match(kwCONSTRAINT) {
		return false, nil
	}
	_, err := p.parseErrorCapturingIdentifier()
	return true, err
}

// parseTableConstraint parses a constraint in a column list
// (sql-ref-syntax-ddl-create-table-constraint). It reports whether the
// constraint is an expectation. A table's CHECK can only be added by ALTER
// TABLE.
func (p *Parser) parseTableConstraint(kind columnListKind) (bool, error) {
	named, err := p.parseConstraintName()
	if err != nil {
		return false, err
	}
	switch {
	case p.atWords("EXPECT"):
		if !named {
			return false, p.errorf("an expectation needs a name")
		}
		return true, p.parseExpectation()
	case p.cur().Kind == kwCHECK:
		return false, p.errorf("CHECK is not supported in a column list; add it with ALTER TABLE")
	case p.cur().Kind == kwUNIQUE && kind != tableColumnList:
		return false, p.errorf("UNIQUE is not supported on a streaming table or materialized view")
	}
	return false, p.parseKeyConstraint()
}

// parseKeyConstraint parses PRIMARY KEY, UNIQUE or FOREIGN KEY over a list of
// columns.
func (p *Parser) parseKeyConstraint() error {
	options := primaryKeyOptions
	switch {
	case p.matchWords("PRIMARY", "KEY"):
		if err := p.parseKeyColumns(true); err != nil {
			return err
		}
	case p.match(kwUNIQUE):
		options = checkOptions
		if _, err := p.parseIdentifierList(); err != nil {
			return err
		}
	case p.matchWords("FOREIGN", "KEY"):
		if _, err := p.parseIdentifierList(); err != nil {
			return err
		}
		return p.parseReferences()
	default:
		return p.errorf("expected PRIMARY KEY, UNIQUE or FOREIGN KEY, got %q", p.cur().Text)
	}
	return p.parseKeyOptions(options)
}

func (p *Parser) parseKeyColumns(allowTimeseries bool) error {
	if _, err := p.expect(tokLParen); err != nil {
		return err
	}
	for {
		if _, err := p.parseErrorCapturingIdentifier(); err != nil {
			return err
		}
		if allowTimeseries {
			p.matchWords("TIMESERIES")
		}
		if !p.match(tokComma) {
			break
		}
	}
	_, err := p.expect(tokRParen)
	return err
}

// parseReferences parses REFERENCES table [(columns)] and its options.
func (p *Parser) parseReferences() error {
	if _, err := p.expect(kwREFERENCES); err != nil {
		return err
	}
	if _, err := p.parseMultipartIdentifier(); err != nil {
		return err
	}
	if p.cur().Kind == tokLParen {
		if _, err := p.parseIdentifierList(); err != nil {
			return err
		}
	}
	return p.parseKeyOptions(foreignKeyOptions)
}

// keyOptions says which options a constraint takes.
type keyOptions int

const (
	checkOptions keyOptions = iota // UNIQUE and CHECK
	primaryKeyOptions
	foreignKeyOptions
)

// parseKeyOptions parses constraint_option and foreign_key_option
// (sql-ref-syntax-ddl-create-table-constraint). The workspace takes only the
// options that leave a key informational: ENFORCED, NOT DEFERRABLE,
// INITIALLY IMMEDIATE, VALIDATE, DISABLE and CASCADE are refused.
func (p *Parser) parseKeyOptions(options keyOptions) error {
	rely := ""
	for {
		switch {
		case p.matchWords("NOT", "ENFORCED"):
		case options != checkOptions && (p.matchWords("DEFERRABLE") || p.matchWords("INITIALLY", "DEFERRED") ||
			p.matchWords("ENABLE") || p.matchWords("NOVALIDATE")):
		case p.atWords("RELY"), p.atWords("NORELY"):
			word := strings.ToUpper(p.advance().Text)
			if rely != "" && rely != word {
				return p.errorf("RELY and NORELY cannot be combined")
			}
			rely = word
		case options == foreignKeyOptions && (p.matchWords("MATCH", "FULL") ||
			p.matchWords("ON", "UPDATE", "NO", "ACTION") || p.matchWords("ON", "DELETE", "NO", "ACTION")):
		default:
			return nil
		}
	}
}

// parseExpectation parses EXPECT (condition) [ON VIOLATION (FAIL UPDATE | DROP
// ROW)] (sql-ref-syntax-ddl-create-streaming-table).
func (p *Parser) parseExpectation() error {
	if err := p.expectWords("EXPECT"); err != nil {
		return err
	}
	if err := p.parseParenthesizedCondition(); err != nil {
		return err
	}
	if p.matchWords("ON", "VIOLATION") {
		if !p.matchWords("FAIL", "UPDATE") && !p.matchWords("DROP", "ROW") {
			return p.errorf("expected FAIL UPDATE or DROP ROW, got %q", p.cur().Text)
		}
	}
	return nil
}

func (p *Parser) parseParenthesizedCondition() error {
	if _, err := p.expect(tokLParen); err != nil {
		return err
	}
	if _, err := p.parseBooleanExpression(); err != nil {
		return err
	}
	_, err := p.expect(tokRParen)
	return err
}

// parseTableColumn parses one column of a column list. A materialized view's
// column may leave its type out.
func (p *Parser) parseTableColumn(kind columnListKind) error {
	if _, err := p.nameOf(p.parseIdentifier); err != nil {
		return err
	}
	typeKind := tokEOF
	if kind != materializedColumnList || !p.atColumnPropertyOrEnd() {
		var err error
		if typeKind, err = p.parseDataTypeWithKind(); err != nil {
			return err
		}
	}
	return p.parseColumnProperties(typeKind, kind)
}

func (p *Parser) atColumnPropertyOrEnd() bool {
	switch p.cur().Kind {
	case tokComma, tokRParen, kwNOT, kwDEFAULT, kwGENERATED, kwCOMMENT:
		return true
	}
	return p.atWords("MASK") || p.atColumnConstraint()
}

func (p *Parser) atColumnConstraint() bool {
	switch p.cur().Kind {
	case kwCONSTRAINT, kwPRIMARY, kwFOREIGN, kwUNIQUE, kwCHECK, kwREFERENCES:
		return true
	}
	return false
}

func (p *Parser) parseColumnProperties(typeKind TokenKind, kind columnListKind) error {
	seen := clauseSet{}
	for {
		var clause string
		var parse func() error
		switch {
		case p.cur().Kind == kwNOT && p.peek(1).Kind == kwNULL:
			clause = "NOT NULL"
			parse = func() error { return p.expectWords("NOT", "NULL") }
		case p.cur().Kind == kwDEFAULT:
			clause, parse = "DEFAULT", p.parseDefaultExpression
		case p.cur().Kind == kwGENERATED:
			clause = "GENERATED"
			parse = func() error { return p.parseGenerationExpression(typeKind) }
		case p.cur().Kind == kwCOMMENT:
			clause, parse = "COMMENT", p.parseCommentSpec
		case p.atWords("MASK"):
			clause, parse = "MASK", p.parseColumnMask
		case p.atColumnConstraint():
			clause = "column constraint"
			parse = func() error { return p.parseColumnConstraint(kind) }
		default:
			return nil
		}
		if err := p.once(seen, clause); err != nil {
			return err
		}
		if err := parse(); err != nil {
			return err
		}
	}
}

// parseColumnConstraint parses a constraint written on a column
// (sql-ref-syntax-ddl-create-table-constraint).
func (p *Parser) parseColumnConstraint(kind columnListKind) error {
	named, err := p.parseConstraintName()
	if err != nil {
		return err
	}
	switch {
	case p.matchWords("PRIMARY", "KEY"):
		return p.parseKeyOptions(primaryKeyOptions)
	case p.cur().Kind == kwUNIQUE:
		if kind != tableColumnList {
			return p.errorf("UNIQUE is not supported on a streaming table or materialized view")
		}
		p.advance()
		return p.parseKeyOptions(checkOptions)
	case p.match(kwCHECK):
		if err := p.parseParenthesizedCondition(); err != nil {
			return err
		}
		return p.parseKeyOptions(checkOptions)
	case p.cur().Kind == kwFOREIGN || p.cur().Kind == kwREFERENCES:
		if p.cur().Kind == kwFOREIGN {
			if err := p.expectWords("FOREIGN", "KEY"); err != nil {
				return err
			}
		}
		return p.parseReferences()
	case named && kind != tableColumnList && p.atWords("EXPECT"):
		return p.parseExpectation()
	}
	return p.errorf("expected a column constraint, got %q", p.cur().Text)
}

// parseColumnMask parses MASK function [USING COLUMNS (...)]
// (sql-ref-syntax-ddl-column-mask).
func (p *Parser) parseColumnMask() error {
	if err := p.expectWords("MASK"); err != nil {
		return err
	}
	if _, err := p.parseMultipartIdentifier(); err != nil {
		return err
	}
	if p.atWords("USING", "COLUMNS") {
		return p.parseUsingColumns()
	}
	return nil
}

// parseRowFilter parses ROW FILTER function [ON (...)]
// (sql-ref-syntax-ddl-row-filter). The page requires ON; the workspace takes
// the clause without it.
func (p *Parser) parseRowFilter() error {
	if err := p.expectWords("ROW", "FILTER"); err != nil {
		return err
	}
	if _, err := p.parseMultipartIdentifier(); err != nil {
		return err
	}
	if p.match(kwON) {
		return p.parseFilterArguments(true)
	}
	return nil
}

func (p *Parser) parseWithRowFilter() error {
	if err := p.expectWords("WITH"); err != nil {
		return err
	}
	return p.parseRowFilter()
}

// atSchedule reports whether SCHEDULE or TRIGGER starts a refresh schedule at
// offset, rather than naming a column.
func (p *Parser) atSchedule(offset int) bool {
	next := p.peek(offset + 1)
	switch {
	case isWord(p.peek(offset), "SCHEDULE"):
		return isWord(next, "REFRESH") || isWord(next, "EVERY") || isWord(next, "CRON")
	case isWord(p.peek(offset), "TRIGGER"):
		return next.Kind == kwON
	}
	return false
}

// parseSchedule parses SCHEDULE [REFRESH] (EVERY n unit | CRON ...) and
// TRIGGER ON UPDATE [AT MOST EVERY interval]
// (sql-ref-syntax-ddl-alter-materialized-view).
func (p *Parser) parseSchedule() error {
	if p.matchWords("TRIGGER") {
		if err := p.expectWords("ON", "UPDATE"); err != nil {
			return err
		}
		if !p.matchWords("AT") {
			return nil
		}
		if err := p.expectWords("MOST", "EVERY"); err != nil {
			return err
		}
		return p.parseInterval()
	}
	if err := p.expectWords("SCHEDULE"); err != nil {
		return err
	}
	p.match(kwREFRESH)
	if p.matchWords("EVERY") {
		if err := p.parseIntegerLit(); err != nil {
			return err
		}
		return p.parseRetentionUnit()
	}
	if err := p.expectWords("CRON"); err != nil {
		return err
	}
	if err := p.parseStringLit(); err != nil {
		return err
	}
	if p.matchWords("AT", "TIME", "ZONE") {
		return p.parseStringLit()
	}
	return nil
}

// parseClusterBy parses CLUSTER BY ((columns) | AUTO)
// (sql-ref-syntax-ddl-cluster-by).
func (p *Parser) parseClusterBy() error {
	if p.peek(1).Kind == kwBY && isWord(p.peek(2), "AUTO") {
		return p.expectWords("CLUSTER", "BY", "AUTO")
	}
	return p.parseClusterBySpec()
}

// parseDollarQuoted parses a body between $$ or $tag$ quotes.
func (p *Parser) parseDollarQuoted() error {
	_, err := p.expect(tokDollarQuoted)
	return err
}

// matchTableVersion consumes the @v1, @v 1 or @20200101000000000 after a table name
// (delta-history).
func (p *Parser) matchTableVersion() bool {
	if p.cur().Text != "@" {
		return false
	}
	next := p.peek(1)
	if isWord(next, "V") && p.peek(2).Kind == tokInt {
		p.advance()
	} else if next.Kind != tokInt {
		if next.Kind != tokIdent || len(next.Text) < 2 || (next.Text[0] != 'v' && next.Text[0] != 'V') {
			return false
		}
		for _, c := range next.Text[1:] {
			if c < '0' || c > '9' {
				return false
			}
		}
	}
	p.advance()
	p.advance()
	return true
}

func (p *Parser) atClone() bool {
	return p.atWords("CLONE") || p.atWords("SHALLOW", "CLONE") || p.atWords("DEEP", "CLONE")
}

// parseClone parses [SHALLOW | DEEP] CLONE source and its clauses
// (delta-clone), which come in this order.
func (p *Parser) parseClone() error {
	p.matchAnyWord("SHALLOW", "DEEP")
	if err := p.expectWords("CLONE"); err != nil {
		return err
	}
	if _, err := p.parseNamedTable(); err != nil {
		return err
	}
	if !p.matchTableVersion() && p.isTemporalClauseStart() {
		if err := p.parseTemporalClause(); err != nil {
			return err
		}
	}
	if p.match(kwTBLPROPERTIES) {
		if err := p.parseTablePropertyList(); err != nil {
			return err
		}
	}
	if p.cur().Kind == kwLOCATION {
		return p.parseLocationSpec()
	}
	return nil
}

// parseCreateTempTable parses [CREATE] [OR] [REPLACE] TEMPORARY TABLE from
// TEMPORARY on (sql-ref-syntax-ddl-create-table-using). A temporary table
// takes none of the storage clauses.
func (p *Parser) parseCreateTempTable(start int, kind StmtKind) (Statement, error) {
	if _, err := p.expect(kwTEMPORARY); err != nil {
		return nil, err
	}
	if _, err := p.expect(kwTABLE); err != nil {
		return nil, err
	}
	target, err := p.parseErrorCapturingIdentifier()
	if err != nil {
		return nil, err
	}
	hasColumns := false
	if p.cur().Kind == tokLParen {
		cp := p.save()
		if hasExpectation, err := p.parseColumnList(tableColumnList); err == nil {
			if hasExpectation {
				return nil, p.errorf("a temporary table takes no expectations")
			}
			hasColumns = true
		} else {
			p.restore(cp)
			if !p.looksLikeQueryStart() {
				return nil, err
			}
		}
	}
	seen := clauseSet{}
	for p.cur().Kind == kwCOMMENT || p.cur().Kind == kwTBLPROPERTIES || (kind == StmtReplaceTable && p.atCopyClause()) {
		if p.atCopyClause() {
			if err := p.parseCopyClause(); err != nil {
				return nil, err
			}
			continue
		}
		clause, parse := "COMMENT", p.parseCommentSpec
		if p.cur().Kind == kwTBLPROPERTIES {
			clause = "TBLPROPERTIES"
			parse = func() error {
				p.advance()
				return p.parseTablePropertyList()
			}
		}
		if err := p.once(seen, clause); err != nil {
			return nil, err
		}
		if err := parse(); err != nil {
			return nil, err
		}
	}
	if p.match(kwAS) || !p.isStatementEnd() {
		if hasColumns {
			return nil, p.errorf("CREATE TABLE AS SELECT cannot specify a column list")
		}
		if _, err := p.parseQuery(); err != nil {
			return nil, err
		}
	}
	return p.stmtFrom(start, kind, "TEMPORARY TABLE", target), nil
}

// refreshedObject is one of the objects a pipeline refreshes.
type refreshedObject struct {
	words   string
	columns columnListKind
	kind    StmtKind
}

var refreshedObjects = []refreshedObject{
	{"MATERIALIZED VIEW", materializedColumnList, StmtCreateView},
	{"STREAMING TABLE", streamingColumnList, StmtCreateTable},
	{"LIVE TABLE", materializedColumnList, StmtCreateTable},
}

// atCreateRefreshed returns the pipeline object CREATE makes here, or nil.
func (p *Parser) atCreateRefreshed() *refreshedObject {
	i := 1
	if p.peek(i).Kind == kwOR && (p.peek(i+1).Kind == kwREPLACE || p.peek(i+1).Kind == kwREFRESH) {
		i += 2
	}
	if isWord(p.peek(i), "PRIVATE") || p.peek(i).Kind == kwTEMPORARY {
		i++
	}
	for n := range refreshedObjects {
		words := strings.Fields(refreshedObjects[n].words)
		if isWord(p.peek(i), words[0]) && isWord(p.peek(i+1), words[1]) {
			return &refreshedObjects[n]
		}
	}
	return nil
}

// parseCreateRefreshed parses CREATE MATERIALIZED VIEW
// (sql-ref-syntax-ddl-create-materialized-view) and CREATE STREAMING TABLE
// (sql-ref-syntax-ddl-create-streaming-table), whose clauses come in any
// order, each once.
func (p *Parser) parseCreateRefreshed(object *refreshedObject) (Statement, error) {
	start := p.cur().Start
	if _, err := p.expect(kwCREATE); err != nil {
		return nil, err
	}
	orReplace := false
	if p.match(kwOR) {
		orReplace = true
		if !p.match(kwREPLACE, kwREFRESH) {
			return nil, p.errorf("expected REPLACE or REFRESH, got %q", p.cur().Text)
		}
	}
	if !p.matchWords("PRIVATE") {
		p.match(kwTEMPORARY)
	}
	if err := p.expectWords(strings.Fields(object.words)...); err != nil {
		return nil, err
	}
	if p.matchIfNotExists() && orReplace {
		return nil, p.errorf("CREATE OR REPLACE %s cannot specify IF NOT EXISTS", object.words)
	}
	target, _, targetLoc, _, err := p.parseIdentifierReferenceParts()
	if err != nil {
		return nil, err
	}
	if p.cur().Kind == tokLParen && !p.startsWithCompleteParenQuery() {
		if _, err := p.parseColumnList(object.columns); err != nil {
			return nil, err
		}
	}
	if err := p.parseRefreshedClauses(object, orReplace); err != nil {
		return nil, err
	}
	p.resetQueryMeta()
	isView := object.kind == StmtCreateView
	switch {
	case !isView && p.isStatementEnd():
	case !isView && p.atWords("FLOW"):
		if err := p.parseTableFlow(); err != nil {
			return nil, err
		}
	default:
		p.match(kwAS)
		if _, err := p.parseQuery(); err != nil {
			return nil, err
		}
	}
	stmt := p.stmtFrom(start, object.kind, object.words, target)
	stmt.TargetLoc = targetLoc
	stmt.Materialized = object.words == "MATERIALIZED VIEW"
	stmt.TableRefs = p.takeTableRefs()
	return stmt, nil
}

func (p *Parser) parseRefreshedClauses(object *refreshedObject, replaces bool) error {
	seen := clauseSet{}
	for {
		if replaces && p.atCopyClause() {
			if err := p.parseCopyClause(); err != nil {
				return err
			}
			continue
		}
		var clause string
		var parse func() error
		switch {
		case p.cur().Kind == kwUSING:
			clause = "USING"
			parse = func() error {
				p.advance()
				if !p.matchAnyWord("DELTA", "ICEBERG") {
					return p.errorf("expected DELTA or ICEBERG, got %q", p.cur().Text)
				}
				return nil
			}
		case p.cur().Kind == kwPARTITIONED:
			clause = "partitioning"
			parse = func() error {
				if err := p.expectWords("PARTITIONED", "BY"); err != nil {
					return err
				}
				_, err := p.parsePartitionFieldList()
				return err
			}
		case p.cur().Kind == kwCLUSTER:
			clause, parse = "partitioning", p.parseClusterBy
		case p.cur().Kind == kwCOMMENT:
			clause, parse = "COMMENT", p.parseCommentSpec
		case p.cur().Kind == kwLOCATION:
			clause, parse = "LOCATION", p.parseLocationSpec
		case p.atWords("DEFAULT", "COLLATION"):
			clause = "DEFAULT COLLATION"
			parse = func() error {
				if object.columns == streamingColumnList {
					return p.errorf("DEFAULT COLLATION is not supported for a streaming table")
				}
				p.matchWords("DEFAULT", "COLLATION")
				_, err := p.parseIdentifier()
				return err
			}
		case p.cur().Kind == kwTBLPROPERTIES:
			clause = "TBLPROPERTIES"
			parse = func() error {
				p.advance()
				return p.parseTablePropertyList()
			}
		case p.atWords("REFRESH", "POLICY") && object.kind == StmtCreateView:
			clause, parse = "REFRESH POLICY", p.parseRefreshPolicy
		case p.atSchedule(0):
			clause, parse = "SCHEDULE", p.parseSchedule
		case p.atWords("WITH", "ROW"):
			clause, parse = "WITH ROW FILTER", p.parseWithRowFilter
		default:
			return nil
		}
		if err := p.once(seen, clause); err != nil {
			return err
		}
		if err := parse(); err != nil {
			return err
		}
	}
}

// atCopyClause reports whether COPY or NOCOPY starts a clause, which a
// statement takes where it replaces the object
// (sql-ref-syntax-ddl-create-table-using).
func (p *Parser) atCopyClause() bool {
	return p.atWords("COPY") || p.atWords("NOCOPY")
}

// parseCopyClause parses COPY or NOCOPY and the property of the replaced
// object it names, or * for them all. The workspace takes the clause any number
// of times.
func (p *Parser) parseCopyClause() error {
	p.advance()
	if p.match(tokAsterisk) || p.matchAnyWord("GRANTS", "TAGS", "COMMENT", "TBLPROPERTIES", "CONSTRAINTS") {
		return nil
	}
	for _, words := range [][]string{
		{"ROW", "FILTER"}, {"CLUSTER", "BY"}, {"PRIMARY", "KEY"},
		{"COLUMN", "MASKS"}, {"COLUMN", "TAGS"}, {"COLUMN", "COMMENTS"},
	} {
		if p.matchWords(words...) {
			return nil
		}
	}
	return p.errorf("unexpected token %q after COPY or NOCOPY", p.cur().Text)
}

// parseRefreshPolicy: sql-ref-syntax-ddl-create-materialized-view-refresh-policy.
func (p *Parser) parseRefreshPolicy() error {
	if err := p.expectWords("REFRESH", "POLICY"); err != nil {
		return err
	}
	if p.matchWords("INCREMENTAL") {
		p.matchWords("STRICT")
		return nil
	}
	if !p.matchAnyWord("AUTO", "FULL") {
		return p.errorf("expected AUTO, INCREMENTAL or FULL, got %q", p.cur().Text)
	}
	return nil
}

// parseTableFlow parses the FLOW clause of a streaming table
// (sql-ref-syntax-ddl-create-streaming-table-flow).
func (p *Parser) parseTableFlow() error {
	if err := p.expectWords("FLOW"); err != nil {
		return err
	}
	switch {
	case p.matchWords("INSERT"):
	case p.matchWords("REPLACE", "WHERE"):
		if _, err := p.parseBooleanExpression(); err != nil {
			return err
		}
	case p.matchWords("REPLACE", "USING"):
		if _, err := p.parseIdentifierList(); err != nil {
			return err
		}
		if err := p.parseSequenceBy(); err != nil {
			return err
		}
	case p.matchWords("AUTO", "CDC"):
		if p.matchWords("ONCE") && !p.atSnapshotQuery() {
			return p.errorf("AUTO CDC ONCE reads FROM SNAPSHOT (query) here")
		}
		return p.parseAutoCDC()
	default:
		return p.errorf("expected INSERT, REPLACE or AUTO CDC after FLOW, got %q", p.cur().Text)
	}
	if err := p.expectWords("BY", "NAME"); err != nil {
		return err
	}
	_, err := p.parseQuery()
	return err
}

func (p *Parser) parseSequenceBy() error {
	if err := p.expectWords("SEQUENCE", "BY"); err != nil {
		return err
	}
	_, err := p.parseExpression()
	return err
}

// parseAutoCDC parses what follows AUTO CDC [INTO table]: the source and the
// clauses, which come in this order
// (sql-ref-syntax-ddl-create-streaming-table-auto-cdc).
func (p *Parser) parseAutoCDC() error {
	if p.atSnapshotQuery() {
		p.matchWords("FROM", "SNAPSHOT", "(")
		if _, err := p.parseQuery(); err != nil {
			return err
		}
		if _, err := p.expect(tokRParen); err != nil {
			return err
		}
		if err := p.parseCDCKeys(); err != nil {
			return err
		}
		return p.parseCDCStorage()
	}
	if _, err := p.expect(kwFROM); err != nil {
		return err
	}
	prev := p.keysClause
	p.keysClause = p.findKeysClause()
	_, err := p.parseRelation(p.cur().Start, nil, false)
	p.keysClause = prev
	if err != nil {
		return err
	}
	if err := p.parseCDCKeys(); err != nil {
		return err
	}
	p.matchWords("IGNORE", "NULL", "UPDATES")
	for _, what := range []string{"DELETE", "TRUNCATE"} {
		if p.matchWords("APPLY", "AS", what, "WHEN") {
			if _, err := p.parseBooleanExpression(); err != nil {
				return err
			}
		}
	}
	if err := p.parseSequenceBy(); err != nil {
		return err
	}
	if p.matchWords("COLUMNS") {
		if err := p.parseCDCColumns(); err != nil {
			return err
		}
	}
	return p.parseCDCStorage()
}

// atSnapshotQuery reports whether FROM SNAPSHOT (query) comes next. Without a
// query in the parentheses, SNAPSHOT is a relation's name.
func (p *Parser) atSnapshotQuery() bool {
	cp := p.save()
	defer p.restore(cp)
	return p.matchWords("FROM", "SNAPSHOT", "(") && p.startsWithCompleteParenQuery()
}

// findKeysClause returns the token KEYS that ends AUTO CDC's source, which
// reads as an alias with a list of columns otherwise.
func (p *Parser) findKeysClause() int {
	for i := 0; !p.isStatementEndAt(i); i++ {
		if isWord(p.peek(i), "KEYS") && p.peek(i+1).Kind == tokLParen {
			return p.pos + i
		}
		if p.peek(i).Kind == tokLParen {
			if i = p.matchingCloseOffset(i); i < 0 {
				return 0
			}
		}
	}
	return 0
}

func (p *Parser) parseCDCKeys() error {
	if err := p.expectWords("KEYS"); err != nil {
		return err
	}
	_, err := p.parseMultipartIdentifierParenList()
	return err
}

// parseCDCStorage parses [STORED AS SCD TYPE 1 | 2 [TRACK HISTORY ON columns]].
func (p *Parser) parseCDCStorage() error {
	if p.matchWords("STORED") {
		if err := p.expectWords("AS", "SCD", "TYPE"); err != nil {
			return err
		}
		if !p.matchAnyWord("1", "2") {
			return p.errorf("SCD TYPE must be 1 or 2, got %q", p.cur().Text)
		}
	}
	if p.matchWords("TRACK") {
		if err := p.expectWords("HISTORY", "ON"); err != nil {
			return err
		}
		return p.parseCDCColumns()
	}
	return nil
}

// parseCDCColumns parses columns, in parentheses or not, or * EXCEPT (columns).
func (p *Parser) parseCDCColumns() error {
	if p.match(tokAsterisk) {
		_, err := p.parseExceptClause()
		return err
	}
	if p.cur().Kind == tokLParen {
		_, err := p.parseMultipartIdentifierParenList()
		return err
	}
	_, err := p.parseMultipartIdentifierList()
	return err
}

func (p *Parser) parseMultipartIdentifierParenList() ([]*ast.ColumnRef, error) {
	if _, err := p.expect(tokLParen); err != nil {
		return nil, err
	}
	columns, err := p.parseMultipartIdentifierList()
	if err != nil {
		return nil, err
	}
	_, err = p.expect(tokRParen)
	return columns, err
}

// parseCreateFlow parses CREATE FLOW name AS (INSERT ... | MERGE INTO ... |
// AUTO CDC INTO ...), a statement of a pipeline's source
// (https://docs.databricks.com/aws/en/ldp/developer/ldp-sql-ref-create-flow).
func (p *Parser) parseCreateFlow(start int) (Statement, error) {
	if err := p.expectWords("FLOW"); err != nil {
		return nil, err
	}
	p.matchIfNotExists()
	target, err := p.parseMultipartIdentifier()
	if err != nil {
		return nil, err
	}
	if err := p.parseOptionalComment(); err != nil {
		return nil, err
	}
	if _, err := p.expect(kwAS); err != nil {
		return nil, err
	}
	p.resetQueryMeta()
	insert := func(once flowInsert) func() error {
		return func() error {
			p.flowInsert = once
			_, err := p.parseSingleInsertQuery()
			p.flowInsert = notFlowInsert
			return err
		}
	}
	switch {
	case p.matchWords("AUTO", "CDC"):
		p.matchWords("ONCE")
		if err := p.parseChangesInto(); err != nil {
			return nil, err
		}
	case p.cur().Kind == kwMERGE:
		if _, err := p.parseMergeIntoTable(); err != nil {
			return nil, err
		}
	default:
		if err := p.firstComplete(insert(flowInsertOnce), insert(flowInsertNamedOnce)); err != nil {
			return nil, err
		}
	}
	return p.stmtFrom(start, StmtCreateObject, "FLOW", target), nil
}

// flowInsert says how the INSERT of a flow reads ONCE, which may stand before
// or after INTO: as the option, or after INTO as the table's name.
type flowInsert int

const (
	notFlowInsert flowInsert = iota
	flowInsertOnce
	flowInsertNamedOnce
)

func (p *Parser) parseChangesInto() error {
	if _, err := p.expect(kwINTO); err != nil {
		return err
	}
	return p.parseChangesTarget(true)
}

// parseChangesTarget parses the table changes go into, and what they come
// from. Only a flow reads a snapshot's query.
func (p *Parser) parseChangesTarget(snapshot bool) error {
	if _, err := p.parseMultipartIdentifier(); err != nil {
		return err
	}
	if !snapshot && p.atSnapshotQuery() {
		return p.errorf("APPLY CHANGES INTO reads no snapshot")
	}
	return p.parseAutoCDC()
}

// parseApplyChanges parses APPLY CHANGES INTO, AUTO CDC's earlier name
// (https://docs.databricks.com/aws/en/ldp/developer/ldp-sql-ref-apply-changes-into).
func (p *Parser) parseApplyChanges() (Statement, error) {
	start := p.cur().Start
	if err := p.expectWords("APPLY", "CHANGES"); err != nil {
		return nil, err
	}
	if p.matchWords("INTO", "ONCE") {
		if p.cur().Kind == kwFROM || p.cur().Kind == tokDot {
			p.pos-- // the target's own name
		}
	} else {
		p.matchWords("ONCE")
		if _, err := p.expect(kwINTO); err != nil {
			return nil, err
		}
	}
	if err := p.parseChangesTarget(false); err != nil {
		return nil, err
	}
	return p.stmtFrom(start, StmtCreateObject, "FLOW", ""), nil
}

// parseAlterRefreshed parses ALTER MATERIALIZED VIEW and ALTER STREAMING TABLE
// (sql-ref-syntax-ddl-alter-materialized-view, alter-streaming-table).
func (p *Parser) parseAlterRefreshed() (Statement, error) {
	start := p.cur().Start
	if _, err := p.expect(kwALTER); err != nil {
		return nil, err
	}
	materialized := p.matchWords("MATERIALIZED", "VIEW")
	if !materialized {
		if err := p.expectWords("STREAMING", "TABLE"); err != nil {
			return nil, err
		}
	}
	target, _, targetLoc, _, err := p.parseIdentifierReferenceParts()
	if err != nil {
		return nil, err
	}
	kind, object := StmtAlterTable, "STREAMING TABLE"
	if materialized {
		kind, object = StmtAlterView, "MATERIALIZED VIEW"
	}
	p.resetQueryMeta()
	var renamed string
	if err := p.parseAlterRefreshedAction(&renamed); err != nil {
		return nil, err
	}
	stmt := p.stmtFrom(start, kind, object, target)
	stmt.TargetLoc = targetLoc
	stmt.Materialized = materialized
	stmt.RenamedTo = renamed
	stmt.TableRefs = p.takeTableRefs()
	return stmt, nil
}

// parseAlterRefreshedAction stores the name RENAME TO gives in renamed.
func (p *Parser) parseAlterRefreshedAction(renamed *string) (err error) {
	if ok, err := p.parseAlterGovernance(); ok {
		return err
	}
	switch {
	case p.matchWords("SET", "TBLPROPERTIES"):
		return p.parseTablePropertyList()
	case p.matchWords("RENAME", "TO"):
		*renamed, err = p.parseMultipartIdentifier()
		return err
	case p.match(kwAS):
		_, err := p.parseQuery()
		return err
	case p.match(kwALTER):
		column := func(tags bool) error {
			if _, err := p.parseMultipartIdentifier(); err != nil {
				return err
			}
			if p.cur().Kind == kwCOMMENT {
				return p.parseCommentSpec()
			}
			return p.parseColumnGovernance(tags)
		}
		return p.firstComplete(func() error {
			if _, err := p.expect(kwCOLUMN); err != nil {
				return err
			}
			return column(true)
		}, func() error { return column(false) })
	}
	return p.errorf("unexpected token %q", p.cur().Text)
}

// parseAlterGovernance parses the actions tables, materialized views and
// streaming tables share. It reports false when none of them comes next.
func (p *Parser) parseAlterGovernance() (bool, error) {
	switch {
	case p.atOwnerTo():
		return true, p.parseOwnerTo()
	case p.atTagsClause():
		return true, p.parseTagsClause()
	case p.atWords("SET", "ROW", "FILTER"):
		p.advance()
		return true, p.parseRowFilter()
	case p.matchWords("DROP", "ROW", "FILTER"), p.matchWords("DROP", "SCHEDULE"):
		return true, nil
	case (p.cur().Kind == kwADD || p.cur().Kind == kwALTER) && p.atSchedule(1):
		p.advance()
		return true, p.parseSchedule()
	}
	return false, nil
}

// parseColumnGovernance parses the mask and tag actions of ALTER COLUMN, which
// apply to one column. Only ALTER COLUMN, with both words, takes tags.
func (p *Parser) parseColumnGovernance(tags bool) error {
	switch {
	case p.atWords("SET", "MASK"):
		p.advance()
		return p.parseColumnMask()
	case p.matchWords("DROP", "MASK"):
		return nil
	case tags && p.atTagsClause():
		return p.parseTagsClause()
	}
	return p.errorf("unexpected token %q after column name", p.cur().Text)
}

// parseAlterTableDatabricks parses the ALTER TABLE actions Spark's grammar
// does not have (sql-ref-syntax-ddl-alter-table). It reports false when none
// of them comes next.
func (p *Parser) parseAlterTableDatabricks() (bool, error) {
	if ok, err := p.parseAlterGovernance(); ok {
		return true, err
	}
	switch {
	case p.atPredictiveOptimization():
		return true, p.parsePredictiveOptimization()
	case p.matchWords("SET", "EXTERNAL"):
		p.matchWords("DRY", "RUN")
		return true, nil
	case p.matchWords("UNSET", "MANAGED"):
		return true, nil
	case p.matchWords("SET", "MANAGED"):
		if !p.matchAnyWord("COPY", "MOVE") {
			p.matchWords("TRUNCATE", "UNIFORM", "HISTORY")
		}
		return true, nil
	case p.matchWords("REPLACE", "PARTITIONED"):
		// sql-ref-syntax-ddl-alter-table: REPLACE PARTITIONED BY WITH CLUSTER BY
		if err := p.expectWords("BY", "WITH"); err != nil {
			return true, err
		}
		if p.atWords("CLUSTER", "BY") && p.isStatementEndAt(2) {
			return true, p.expectWords("CLUSTER", "BY")
		}
		return true, p.parseClusterBy()
	case p.cur().Kind == kwCLUSTER && isWord(p.peek(2), "AUTO"):
		return true, p.parseClusterBy()
	case p.cur().Kind == kwADD && (p.peek(1).Kind == kwCONSTRAINT || p.peek(1).Kind == kwPRIMARY ||
		p.peek(1).Kind == kwFOREIGN || p.peek(1).Kind == kwUNIQUE):
		p.advance()
		return true, p.parseAddConstraint()
	case p.matchWords("DROP", "PRIMARY", "KEY"):
		p.matchIfExists()
		p.match(kwRESTRICT, kwCASCADE)
		return true, nil
	case p.matchWords("DROP", "FOREIGN", "KEY"):
		p.matchIfExists()
		_, err := p.parseIdentifierList()
		return true, err
	case p.matchWords("DROP", "CONSTRAINT"):
		p.matchIfExists()
		if _, err := p.parseErrorCapturingIdentifier(); err != nil {
			return true, err
		}
		p.match(kwRESTRICT, kwCASCADE)
		return true, nil
	case p.matchWords("DROP", "FEATURE"):
		if p.atStringLit() {
			if err := p.parseStringLit(); err != nil {
				return true, err
			}
		} else if _, err := p.parseErrorCapturingIdentifier(); err != nil {
			return true, err
		}
		p.matchWords("TRUNCATE", "HISTORY")
		return true, nil
	case p.cur().Kind == kwALTER || p.cur().Kind == kwCHANGE:
		cp := p.save()
		err := p.parseAlterOneColumn()
		if err == nil && p.isStatementEnd() {
			return true, nil
		}
		p.restore(cp)
	}
	return false, nil
}

// parseAddConstraint: sql-ref-syntax-ddl-alter-table-add-constraint. A CHECK
// constraint must be named.
func (p *Parser) parseAddConstraint() error {
	named, err := p.parseConstraintName()
	if err != nil {
		return err
	}
	if named && p.match(kwCHECK) {
		if err := p.parseParenthesizedCondition(); err != nil {
			return err
		}
		if !p.matchWords("NOT", "ENFORCED") {
			p.matchWords("ENFORCED")
		}
		return nil
	}
	return p.parseKeyConstraint()
}

func (p *Parser) parseAlterOneColumn() error {
	alter := p.cur().Kind == kwALTER
	if !p.match(kwALTER, kwCHANGE) {
		return p.errorf("expected ALTER or CHANGE")
	}
	column := func(tags bool) error {
		if _, err := p.parseErrorCapturingIdentifier(); err != nil {
			return err
		}
		return p.parseColumnGovernance(tags)
	}
	return p.firstComplete(func() error {
		if _, err := p.expect(kwCOLUMN); err != nil {
			return err
		}
		return column(alter)
	}, func() error { return column(false) })
}

// parseAlterViewDatabricks parses the ALTER VIEW actions Spark's grammar does
// not have (sql-ref-syntax-ddl-alter-view). It reports false when none of them
// comes next.
func (p *Parser) parseAlterViewDatabricks() (bool, error) {
	switch {
	case p.atOwnerTo():
		return true, p.parseOwnerTo()
	case p.atTagsClause():
		return true, p.parseTagsClause()
	case p.cur().Kind == tokDollarQuoted, p.cur().Kind == kwAS && p.peek(1).Kind == tokDollarQuoted:
		p.match(kwAS)
		return true, p.parseDollarQuoted()
	case p.matchWords("DROP", "CONSTRAINT"):
		p.matchIfExists()
		_, err := p.parseErrorCapturingIdentifier()
		return true, err
	case p.cur().Kind == kwADD && (p.peek(1).Kind == kwCONSTRAINT || isWord(p.peek(1), "MANY") || isWord(p.peek(1), "ONE")):
		p.advance()
		return true, p.parseRelationship()
	case p.match(kwALTER):
		if _, err := p.expect(kwCOLUMN); err != nil {
			return true, err
		}
		if _, err := p.parseErrorCapturingIdentifier(); err != nil {
			return true, err
		}
		return true, p.parseTagsClause()
	}
	return false, nil
}

// parseRelationship parses [CONSTRAINT name] (MANY | ONE) TO (MANY | ONE)
// RELATIONSHIP TO table (sql-ref-syntax-ddl-alter-view-add-constraint).
func (p *Parser) parseRelationship() error {
	if _, err := p.parseConstraintName(); err != nil {
		return err
	}
	for i := 0; i < 2; i++ {
		if !p.matchAnyWord("MANY", "ONE") {
			return p.errorf("expected MANY or ONE, got %q", p.cur().Text)
		}
		if i == 0 {
			if _, err := p.expect(kwTO); err != nil {
				return err
			}
		}
	}
	if err := p.expectWords("RELATIONSHIP", "TO"); err != nil {
		return err
	}
	if _, err := p.parseMultipartIdentifier(); err != nil {
		return err
	}
	if p.match(kwAS) || (p.cur().Kind != kwON && p.cur().Kind != kwUSING) {
		if _, err := p.parseErrorCapturingIdentifier(); err != nil {
			return err
		}
	}
	if p.match(kwON) {
		_, err := p.parseBooleanExpression()
		return err
	}
	if _, err := p.expect(kwUSING); err != nil {
		return err
	}
	_, err := p.parseIdentifierList()
	return err
}
