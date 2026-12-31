package parser

import (
	"strings"

	"github.com/bytebase/omni/snowflake/ast"
)

// ---------------------------------------------------------------------------
// The clauses of a table or a view
// ---------------------------------------------------------------------------
//
// The server reads every kind of table and view by one shape, asked of it form
// by form:
//
//	CREATE <kind> <name> [ <clauses> ] [ ( <items> ) ] [ PARTITION BY ( ... ) ]
//	  [ <clauses> ] [ AS <query> ]
//
// where <clauses> are properties (properties.go), which WITH may start and a
// comma may follow, and the clauses below, in any order and more than once. Only
// which of the clauses a kind takes differs.

// tableClause is a set of the clauses a kind of table or view takes. Every kind
// takes properties, [ WITH ] TAG ( ... ), WITH DATA METRIC FUNCTION ( ... ) and, where
// no page has it, IF NOT EXISTS.
type tableClause uint16

const (
	// CLUSTER BY [ LINEAR ] ( <expr> [ , ... ] )
	clauseCluster tableClause = 1 << iota
	// { COPY | IGNORE } GRANTS
	clauseGrants
	// COPY TAGS
	clauseCopyTags
	// PARTITION BY ( <expr> [ , ... ] ), once
	clausePartition
	// [ WITH ] ROW ACCESS POLICY <name> ON ( [ <col> [ , ... ] ] )
	clauseRowAccess
	// [ WITH ] AGGREGATION POLICY <name> [ ENTITY KEY ( <col> [ , ... ] ) ... ]
	clauseAggregation
	// [ WITH ] JOIN POLICY <name> [ ALLOWED JOIN KEYS ( <col> [ , ... ] ) ]
	clauseJoin
	// [ WITH ] STORAGE LIFECYCLE POLICY <name> ON ( <col> [ , ... ] )
	clauseStorageLifecycle
	// [ WITH ] CONTACT ( <purpose> = <contact> [ , ... ] )
	clauseContact
	// EXECUTE AS USER <user> [ USE SECONDARY ROLES ... ]
	clauseExecuteAsUser
	// REQUIRE USER
	clauseRequireUser
	// { IMMUTABLE | FROZEN } WHERE ( ... ), START { AT | BEFORE } ( ... ) and
	// BACKFILL FROM <source> [ { AT | BEFORE } ( ... ) ]
	clauseBackfill
	// ON COMMIT { DELETE | PRESERVE } ROWS
	clauseOnCommit

	clausesTable = clauseCluster | clauseGrants | clauseCopyTags | clauseRowAccess | clauseAggregation |
		clauseJoin | clauseStorageLifecycle | clauseContact | clauseOnCommit
	clausesInteractiveTable = clauseCluster | clauseGrants | clauseStorageLifecycle | clauseBackfill
	clausesExternalTable    = clauseGrants | clauseCopyTags | clauseRowAccess
	clausesEventTable       = clauseCluster | clauseGrants | clauseCopyTags | clauseRowAccess | clauseStorageLifecycle
	clausesDynamicTable     = clauseCluster | clauseGrants | clauseCopyTags | clauseRowAccess | clauseAggregation |
		clauseStorageLifecycle | clauseExecuteAsUser | clauseRequireUser | clauseBackfill
	clausesDynamicClone     = clauseCluster | clauseRowAccess | clauseAggregation | clauseExecuteAsUser
	clausesView             = clauseGrants | clauseCopyTags | clauseRowAccess | clauseAggregation | clauseJoin | clauseContact
	clausesMaterializedView = clauseCluster | clauseRowAccess | clauseAggregation | clauseContact
)

// tableClauses is what parseTableClauses has read. A join policy, a storage
// lifecycle policy, an aggregation policy's keys, the data metric functions, ON
// COMMIT, IGNORE GRANTS and the backfill of an interactive table are read and not
// kept.
type tableClauses struct {
	IfNotExists       bool
	Options           []*ast.CopyOption
	Tags              []*ast.TagAssignment
	Contacts          []*ast.CopyOption
	ClusterBy         []ast.Node
	Linear            bool
	PartitionBy       []ast.Node
	CopyGrants        bool // COPY GRANTS or COPY = ( ... GRANTS ... )
	CopyTags          bool
	RowPolicy         *ast.RowAccessPolicy
	AggregationPolicy *ast.ObjectName
	ExecuteAs         *ast.ExecuteAsUser
	RequireUser       bool
	ImmutableKind     string // "IMMUTABLE" or "FROZEN"
	ImmutableWhere    ast.Node
	StartAt           *ast.CloneSource
	Backfill          *ast.CloneSource
}

// takeComment removes COMMENT = '<string>' from the options and returns its text,
// the last one's where there are several.
func (c *tableClauses) takeComment() *string {
	var comment *string
	var rest []*ast.CopyOption
	for _, o := range c.Options {
		if o.Name == "COMMENT" && o.Lit != nil && o.Lit.Kind == ast.LitString {
			comment = &o.Lit.Value
		} else {
			rest = append(rest, o)
		}
	}
	c.Options = rest
	return comment
}

// parseTableClauses reads the clauses at cur into c, which may hold some already.
func (p *Parser) parseTableClauses(allowed tableClause, c *tableClauses) error {
	for {
		if c.PartitionBy != nil {
			allowed &^= clausePartition
		}
		p.acceptWithProperties()
		var err error
		if clause := p.startsTableClause(allowed); clause != 0 {
			err = p.parseTableClause(clause, c)
		} else if p.startsWithTags() {
			var tags []*ast.TagAssignment
			tags, err = p.parseWithTags()
			c.Tags = append(c.Tags, tags...)
		} else if p.atWords("WITH", "DATA", "METRIC") {
			err = p.parseWithDataMetrics()
		} else if p.atWords("IF", "NOT", "EXISTS") {
			err = p.parseIfNotExists(&c.IfNotExists)
		} else if p.startsProperty() {
			var opt *ast.CopyOption
			if opt, err = p.parseProperty(); err != nil {
				return err
			}
			c.Options = append(c.Options, opt)
			c.CopyGrants = c.CopyGrants || copiesGrants(opt)
			p.match(',')
		} else {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

// copiesGrants reports whether opt is COPY = ( ... GRANTS ... ).
func copiesGrants(opt *ast.CopyOption) bool {
	if opt.Name != "COPY" {
		return false
	}
	for _, what := range opt.Group {
		if what.Bare && what.Name == "GRANTS" {
			return true
		}
	}
	return false
}

// startsTableClause reports which of the allowed clauses begins at cur, or 0.
func (p *Parser) startsTableClause(allowed tableClause) tableClause {
	var c tableClause
	switch {
	case p.curIs(kwCLUSTER) && p.nextIs(kwBY):
		c = clauseCluster
	case p.startsGrants():
		c = clauseGrants
	case p.curIs(kwCOPY) && p.nextIs(kwTAGS):
		c = clauseCopyTags
	case p.curIs(kwPARTITION) && p.nextIs(kwBY):
		c = clausePartition
	case p.curIs(kwROW) && p.nextIs(kwACCESS), p.curIs(kwWITH) && p.nextIs(kwROW):
		c = clauseRowAccess
	case p.curWord("AGGREGATION") && p.nextIs(kwPOLICY), p.curIs(kwWITH) && p.nextWord("AGGREGATION"):
		c = clauseAggregation
	case p.curIs(kwJOIN) && p.nextIs(kwPOLICY), p.curIs(kwWITH) && p.nextIs(kwJOIN):
		c = clauseJoin
	case p.curIs(kwSTORAGE) && p.nextWord("LIFECYCLE"), p.curIs(kwWITH) && p.nextIs(kwSTORAGE):
		c = clauseStorageLifecycle
	case p.startsWithContacts():
		c = clauseContact
	case p.curWord("EXECUTE") && p.nextIs(kwAS):
		c = clauseExecuteAsUser
	case p.curWord("REQUIRE") && p.nextIs(kwUSER):
		c = clauseRequireUser
	case p.curIs(kwON) && p.nextWord("COMMIT"):
		c = clauseOnCommit
	case p.startsImmutableWhere(), p.curIs(kwSTART) && (p.nextIs(kwAT) || p.nextIs(kwBEFORE)), p.curWord("BACKFILL") && p.nextIs(kwFROM):
		c = clauseBackfill
	}
	return c & allowed
}

// parseTableClause reads the clause startsTableClause reported.
func (p *Parser) parseTableClause(clause tableClause, c *tableClauses) error {
	if clause == clauseContact {
		contact, err := p.parseWithContacts()
		if err != nil {
			return err
		}
		c.Contacts = append(c.Contacts, contact.Group...)
		return nil
	}
	p.match(kwWITH)
	var err error
	switch clause {
	case clauseCluster:
		c.Linear = false
		err = p.parseClusterByInto(&c.ClusterBy, &c.Linear)
	case clauseGrants:
		c.CopyGrants = p.acceptGrants() || c.CopyGrants
	case clauseCopyTags:
		p.advance() // consume COPY
		p.advance() // consume TAGS
		c.CopyTags = true
	case clausePartition:
		c.PartitionBy, err = p.parsePartitionBy()
	case clauseRowAccess:
		c.RowPolicy, err = p.parseRowAccessPolicyClause()
	case clauseAggregation:
		p.advance() // consume AGGREGATION
		if c.AggregationPolicy, err = p.parsePolicyName(); err != nil {
			return err
		}
		for p.acceptWords("ENTITY", "KEY") {
			if _, err := p.parseIdentListInParens(); err != nil {
				return err
			}
		}
	case clauseJoin:
		p.advance() // consume JOIN
		if _, err = p.parsePolicyName(); err == nil && p.acceptWords("ALLOWED", "JOIN", "KEYS") {
			_, err = p.parseIdentListInParens()
		}
	case clauseStorageLifecycle:
		if err = p.expectWords("STORAGE", "LIFECYCLE"); err != nil {
			return err
		}
		if _, err = p.parsePolicyName(); err != nil {
			return err
		}
		if _, err = p.expect(kwON); err == nil {
			_, err = p.parseIdentListInParens()
		}
	case clauseExecuteAsUser:
		c.ExecuteAs, err = p.parseExecuteAsUser()
	case clauseRequireUser:
		p.advance() // consume REQUIRE
		p.advance() // consume USER
		c.RequireUser = true
	case clauseOnCommit:
		p.advance() // consume ON
		p.advance() // consume COMMIT
		if !p.acceptWords("DELETE", "ROWS") {
			err = p.expectWords("PRESERVE", "ROWS")
		}
	case clauseBackfill:
		switch {
		case p.acceptWords("BACKFILL", "FROM"):
			c.Backfill, err = p.parseTimeTravelSource()
		case p.acceptWords("START"):
			c.StartAt = &ast.CloneSource{}
			err = p.parseTimeTravel(c.StartAt)
		default:
			c.ImmutableKind, c.ImmutableWhere, err = p.parseImmutableWhere()
		}
	}
	return err
}

// startsGrants reports whether cur starts { COPY | IGNORE } GRANTS. IGNORE GRANTS,
// which no page has, asks for what an account does without either.
func (p *Parser) startsGrants() bool {
	return p.atWords("COPY", "GRANTS") || p.atWords("IGNORE", "GRANTS")
}

// acceptGrants consumes { COPY | IGNORE } GRANTS if it starts at cur, and reports
// whether it is COPY GRANTS.
func (p *Parser) acceptGrants() bool {
	return !p.acceptWords("IGNORE", "GRANTS") && p.acceptWords("COPY", "GRANTS")
}

// parseWithDataMetrics reads the metrics a new table or view has:
//
//	WITH DATA METRIC FUNCTION ( <metric> ON ( <args> ) [ <options> ] [ , ... ] )
//
// https://docs.snowflake.com/en/sql-reference/sql/create-table
func (p *Parser) parseWithDataMetrics() error {
	if err := p.expectWords("WITH", "DATA", "METRIC", "FUNCTION"); err != nil {
		return err
	}
	if _, err := p.expect('('); err != nil {
		return err
	}
	for {
		f := &ast.DataMetricFunctionClause{}
		if _, err := p.parseObjectName(); err != nil {
			return err
		}
		if err := p.parseDataMetricArgs(f); err != nil {
			return err
		}
		if err := p.parseDataMetricOptions(f); err != nil {
			return err
		}
		if _, ok := p.match(','); !ok {
			_, err := p.expect(')')
			return err
		}
	}
}

// parsePolicyName parses POLICY <name> and returns the name.
func (p *Parser) parsePolicyName() (*ast.ObjectName, error) {
	if _, err := p.expect(kwPOLICY); err != nil {
		return nil, err
	}
	return p.parseObjectName()
}

// parseRowAccessPolicyClause reads ROW ACCESS POLICY <name> ON ( [ <col> [ , ... ] ] ).
func (p *Parser) parseRowAccessPolicyClause() (*ast.RowAccessPolicy, error) {
	if err := p.expectWords("ROW", "ACCESS"); err != nil {
		return nil, err
	}
	name, err := p.parsePolicyName()
	if err != nil {
		return nil, err
	}
	rp := &ast.RowAccessPolicy{PolicyName: name}
	if _, err := p.expect(kwON); err != nil {
		return nil, err
	}
	if p.curIs('(') && p.nextIs(')') {
		p.advance() // consume '('
		p.advance() // consume ')'
		return rp, nil
	}
	rp.Columns, err = p.parseIdentListInParens()
	return rp, err
}

// parseClusterByInto parses CLUSTER BY [ LINEAR ] ( <expr> [, ...] ) into *exprs
// and *linear. cur is CLUSTER.
func (p *Parser) parseClusterByInto(exprs *[]ast.Node, linear *bool) error {
	p.advance() // consume CLUSTER
	if _, err := p.expect(kwBY); err != nil {
		return err
	}
	if _, ok := p.match(kwLINEAR); ok {
		*linear = true
	}
	list, err := p.parseExprListInParens()
	*exprs = list
	return err
}

// startsPartitionBy reports whether cur begins PARTITION BY.
func (p *Parser) startsPartitionBy() bool {
	return p.curIs(kwPARTITION) && p.nextIs(kwBY)
}

// parsePartitionBy reads PARTITION BY ( <expr> [ , ... ] ). A page names the
// transforms of an Iceberg partition, BUCKET ( 4 , c ) and the like; the server
// takes any expression.
func (p *Parser) parsePartitionBy() ([]ast.Node, error) {
	p.advance() // consume PARTITION
	p.advance() // consume BY
	return p.parseExprListInParens()
}

// parseExprListInParens reads ( <expr> [ , ... ] ).
func (p *Parser) parseExprListInParens() ([]ast.Node, error) {
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	exprs, err := p.parseExprList()
	if err != nil {
		return nil, err
	}
	_, err = p.expect(')')
	return exprs, err
}

// parseUsingTemplate reads USING TEMPLATE ( <query> ). cur is USING.
func (p *Parser) parseUsingTemplate() (ast.Node, error) {
	if err := p.expectWords("USING", "TEMPLATE"); err != nil {
		return nil, err
	}
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	query, err := p.parseQueryExpr()
	if err != nil {
		return nil, err
	}
	_, err = p.expect(')')
	return query, err
}

// ---------------------------------------------------------------------------
// The items of a table or a view
// ---------------------------------------------------------------------------

// tableItems is what stands between the parentheses of a table or a view.
type tableItems struct {
	Columns     []*ast.ColumnDef
	Constraints []*ast.TableConstraint
	Indexes     []*ast.TableIndex
}

// columnKind says which of the options below a column takes.
type columnKind int

const (
	columnOfTable        columnKind = iota
	columnOfDynamicTable            // may have no type, and then the constraints of a view's
	columnOfExternalTable
	columnOfView             // has no type
	columnOfMaterializedView // no type and no projection policy
)

func (k columnKind) ofView() bool {
	return k == columnOfView || k == columnOfMaterializedView
}

// parseTableItems reads ( <item> [ , ... ] ), each a column, a constraint or,
// but in a view, an index. A view's constraints come after its columns.
func (p *Parser) parseTableItems(kind columnKind) (*tableItems, error) {
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	items := &tableItems{}
	for {
		var idx *ast.TableIndex
		var err error
		if !kind.ofView() {
			if idx, err = p.tryParseTableIndex(kind != columnOfExternalTable); err != nil {
				return nil, err
			}
		}
		switch {
		case idx != nil:
			items.Indexes = append(items.Indexes, idx)
		case p.isOutOfLineConstraintStart():
			con, err := p.parseOutOfLineConstraint()
			if err != nil {
				return nil, err
			}
			items.Constraints = append(items.Constraints, con)
		case kind.ofView() && len(items.Constraints) > 0:
			return nil, p.syntaxErrorAtCur()
		default:
			col, err := p.parseColumnDef(kind)
			if err != nil {
				return nil, err
			}
			items.Columns = append(items.Columns, col)
		}
		if _, ok := p.match(','); !ok {
			break
		}
	}
	_, err := p.expect(')')
	return items, err
}

// parseColumnDef reads one column:
//
//	<name> [ <type> ] [ <constraint> ... ] [ <policy clauses> ]
//
// The constraints, in any order, follow a type; an external table's column takes
// them without one. A column with no type takes only the policy clauses
// (parseColumnPolicies), and a view's or a dynamic table's then constraints.
func (p *Parser) parseColumnDef(kind columnKind) (*ast.ColumnDef, error) {
	name, err := p.parseColumnName()
	if err != nil {
		return nil, err
	}
	col := &ast.ColumnDef{Name: name, Loc: ast.Loc{Start: name.Loc.Start}}
	if !kind.ofView() && !p.startsColumnOption() {
		if col.DataType, err = p.parseDataType(); err != nil {
			return nil, err
		}
	}
	if col.DataType != nil || kind == columnOfExternalTable {
		if err := p.parseColumnConstraints(col, kind); err != nil {
			return nil, err
		}
	}
	if err := p.parseColumnPolicies(col, kind != columnOfExternalTable && kind != columnOfMaterializedView); err != nil {
		return nil, err
	}
	if kind.ofView() || kind == columnOfDynamicTable && col.DataType == nil {
		if err := p.parseViewColumnConstraints(col); err != nil {
			return nil, err
		}
	}
	col.Loc.End = p.prev.Loc.End
	return col, nil
}

// startsColumnOption reports whether cur, after a column's name, begins what a
// type does not.
func (p *Parser) startsColumnOption() bool {
	switch {
	case p.curIs(','), p.curIs(')'), p.curIs(tokEOF), p.curIs(kwAS),
		p.curIs(kwNOT), p.curIs(kwNULL), p.curIs(kwDEFAULT), p.curIs(kwIDENTITY), p.curIs(kwAUTOINCREMENT),
		p.curIs(kwCOLLATE), p.curIs(kwCONSTRAINT), p.curIs(kwPRIMARY), p.curIs(kwUNIQUE), p.curIs(kwFOREIGN),
		p.curIs(kwREFERENCES), p.curIs(kwCHECK), p.curIs(kwCOMMENT), p.curIs(kwWITH), p.curIs(kwMASKING), p.curIs(kwTAG):
		return true
	}
	return p.startsProjectionPolicy() || p.startsGeneratedAlways()
}

// startsProjectionPolicy reports whether cur begins PROJECTION POLICY.
func (p *Parser) startsProjectionPolicy() bool {
	return p.curWord("PROJECTION") && p.nextIs(kwPOLICY)
}

// startsGeneratedAlways reports whether cur begins GENERATED ALWAYS.
func (p *Parser) startsGeneratedAlways() bool {
	return p.curWord("GENERATED") && p.nextWord("ALWAYS")
}

// parseColumnConstraints reads, in any order and more than once:
//
//	[ NOT ] NULL | COLLATE '<string>' | <inline constraint>
//	| DEFAULT <expr> | { IDENTITY | AUTOINCREMENT } ...     but in an external table
//	| [ GENERATED ALWAYS ] AS <expr> [ VIRTUAL | STORED | MATERIALIZED ]
func (p *Parser) parseColumnConstraints(col *ast.ColumnDef, kind columnKind) error {
	for {
		var err error
		switch {
		case p.curIs(kwNOT) && p.nextIs(kwNULL):
			p.advance() // consume NOT
			p.advance() // consume NULL
			col.NotNull = true
		case p.curIs(kwNULL):
			p.advance()
			col.Nullable = true
		case p.curIs(kwDEFAULT) && kind != columnOfExternalTable:
			p.advance()
			col.Default, err = p.parseExpr()
		case (p.curIs(kwIDENTITY) || p.curIs(kwAUTOINCREMENT)) && kind != columnOfExternalTable:
			col.Identity, err = p.parseIdentitySpec()
		case p.curIs(kwCOLLATE):
			p.advance()
			var tok Token
			tok, err = p.expect(tokString)
			col.Collate = tok.Str
		case p.curIs(kwCONSTRAINT), p.curIs(kwPRIMARY), p.curIs(kwUNIQUE), p.curIs(kwFOREIGN), p.curIs(kwREFERENCES), p.curIs(kwCHECK):
			col.InlineConstraint, err = p.parseInlineConstraint()
		case p.curIs(kwAS), p.startsGeneratedAlways():
			p.acceptWords("GENERATED", "ALWAYS")
			col.VirtualExpr, err = p.parseVirtualColumnExpr()
		default:
			return nil
		}
		if err != nil {
			return err
		}
	}
}

// parseVirtualColumnExpr reads AS <expr> [ VIRTUAL | STORED | MATERIALIZED ],
// where <expr> is in parentheses or is one that needs none: a name, a literal or
// a call. What stores the column is not kept.
func (p *Parser) parseVirtualColumnExpr() (ast.Node, error) {
	if _, err := p.expect(kwAS); err != nil {
		return nil, err
	}
	expr, err := p.parsePrimaryExpr()
	if err != nil {
		return nil, err
	}
	if paren, ok := expr.(*ast.ParenExpr); ok {
		expr = paren.Expr
	}
	if !p.acceptWords("VIRTUAL") && !p.acceptWords("STORED") {
		p.acceptWords("MATERIALIZED")
	}
	return expr, nil
}

// parseColumnPolicies reads the clauses that end a column, each once and in this
// order only, whatever order a page lists them in:
//
//	[ [ WITH ] PROJECTION POLICY <name> ]
//	[ [ WITH ] MASKING POLICY <name> [ USING ( <col> [ , ... ] ) ] ]
//	[ [ WITH ] TAG ( <tag> = <value> [ , ... ] ) ]
//	[ COMMENT '<string>' ]
func (p *Parser) parseColumnPolicies(col *ast.ColumnDef, projection bool) error {
	var err error
	if projection && (p.startsProjectionPolicy() || p.curIs(kwWITH) && p.nextWord("PROJECTION")) {
		p.match(kwWITH)
		p.advance() // consume PROJECTION
		if col.ProjectionPolicy, err = p.parsePolicyName(); err != nil {
			return err
		}
	}
	if p.curIs(kwMASKING) || p.curIs(kwWITH) && p.nextIs(kwMASKING) {
		p.match(kwWITH)
		p.advance() // consume MASKING
		if col.MaskingPolicy, err = p.parsePolicyName(); err != nil {
			return err
		}
		if _, ok := p.match(kwUSING); ok {
			if col.MaskingUsing, err = p.parseIdentListInParens(); err != nil {
				return err
			}
		}
	}
	if p.startsWithTags() {
		if col.Tags, err = p.parseWithTags(); err != nil {
			return err
		}
	}
	if _, ok := p.match(kwCOMMENT); ok {
		tok, err := p.expect(tokString)
		if err != nil {
			return err
		}
		col.Comment = &tok.Str
	}
	return nil
}

// parseViewColumnConstraints reads the constraints of a column that has no type:
//
//	[ CONSTRAINT <name> ] { PRIMARY KEY | UNIQUE | REFERENCES <table> [ ( <col> [ , ... ] ) ] }
//	  [ NOT ENFORCED | DISABLE ]
func (p *Parser) parseViewColumnConstraints(col *ast.ColumnDef) error {
	for p.curIs(kwCONSTRAINT) || p.curIs(kwPRIMARY) || p.curIs(kwUNIQUE) || p.curIs(kwREFERENCES) {
		ic := &ast.InlineConstraint{Loc: ast.Loc{Start: p.cur.Loc.Start}}
		var err error
		if _, ok := p.match(kwCONSTRAINT); ok {
			if ic.Name, err = p.parseIdent(); err != nil {
				return err
			}
		}
		switch {
		case p.acceptWords("PRIMARY", "KEY"):
			ic.Type = ast.ConstrPrimaryKey
		case p.acceptWords("UNIQUE"):
			ic.Type = ast.ConstrUnique
		case p.acceptWords("REFERENCES"):
			ic.Type, ic.References = ast.ConstrForeignKey, &ast.ForeignKeyRef{}
			if ic.References.Table, err = p.parseObjectName(); err != nil {
				return err
			}
			if p.curIs('(') {
				if ic.References.Columns, err = p.parseIdentListInParens(); err != nil {
					return err
				}
			}
		default:
			return p.syntaxErrorAtCur()
		}
		if !p.acceptWords("NOT", "ENFORCED") {
			p.acceptWords("DISABLE")
		}
		ic.Loc.End = p.prev.Loc.End
		col.InlineConstraint = ic
	}
	return nil
}

// isOutOfLineConstraintStart returns true if the current token starts an
// out-of-line (table-level) constraint definition.
func (p *Parser) isOutOfLineConstraintStart() bool {
	return p.curIs(kwCONSTRAINT) || p.curIs(kwPRIMARY) || p.curIs(kwUNIQUE) || p.curIs(kwFOREIGN) || p.curIs(kwCHECK)
}

// tryParseTableIndex reads an index among a table's items, or returns nil and
// consumes nothing:
//
//	{ INDEX | INDEXES } <name> ( <col> [ , ... ] ) { [ INCLUDE ( <col> [ , ... ] ) ] | [ COMMENT '<string>' ] }
//
// The index of an external table, and one an ALTER adds, take the comment and no
// other columns; include says that this one takes the columns.
//
// INDEX may name a column too, as in `index NUMBER(38, 0)`, so the words are an
// index only when names stand in the parentheses. A page gives INCLUDE for a
// hybrid table (https://docs.snowflake.com/en/sql-reference/sql/create-hybrid-table).
func (p *Parser) tryParseTableIndex(include bool) (*ast.TableIndex, error) {
	if !p.curIs(kwINDEX) && !p.curWord("INDEXES") {
		return nil, nil
	}
	snap := p.snapshot()
	idx := &ast.TableIndex{Loc: ast.Loc{Start: p.advance().Loc.Start}}
	var err error
	if idx.Name, err = p.parseIdent(); err == nil {
		idx.Columns, err = p.parseIndexColumns()
	}
	if err != nil {
		p.restore(snap)
		return nil, nil
	}
	switch {
	case include && p.acceptWords("INCLUDE"):
		if idx.Include, err = p.parseIdentListInParens(); err != nil {
			return nil, err
		}
	case !include && p.acceptWords("COMMENT"):
		comment, err := p.expect(tokString)
		if err != nil {
			return nil, err
		}
		idx.Comment = &comment.Str
	}
	idx.Loc.End = p.prev.Loc.End
	return idx, nil
}

// parseIndexColumns reads ( <col> [ , ... ] ). The server lets the table qualify
// a column, which says nothing more, so only the column is kept.
func (p *Parser) parseIndexColumns() ([]ast.Ident, error) {
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	var cols []ast.Ident
	for {
		name, err := p.parseObjectName()
		if err != nil {
			return nil, err
		}
		cols = append(cols, name.Name)
		if _, ok := p.match(','); !ok {
			break
		}
	}
	_, err := p.expect(')')
	return cols, err
}

// needTypes reports the first column with no type, which only a query can give it.
func needTypes(cols []*ast.ColumnDef) error {
	for _, col := range cols {
		if col.DataType == nil {
			return &ParseError{Position: col.Loc.Start, End: col.Loc.End, Message: "syntax error: column " + col.Name.String() + " needs a data type"}
		}
	}
	return nil
}

// stageOf returns the stage a property's value names, or nil.
func stageOf(opt *ast.CopyOption) *ast.StageLocation {
	if !strings.HasPrefix(opt.Words, "@") {
		return nil
	}
	return &ast.StageLocation{Kind: ast.StageRef, Raw: opt.Words, Loc: ast.Loc{Start: opt.Loc.End - len(opt.Words), End: opt.Loc.End}}
}
