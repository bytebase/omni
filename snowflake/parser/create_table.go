package parser

import (
	"strings"

	"github.com/bytebase/omni/snowflake/ast"
)

// ---------------------------------------------------------------------------
// CREATE TABLE
// ---------------------------------------------------------------------------

// parseCreateTableStmt parses CREATE TABLE and CREATE ICEBERG TABLE from the name
// on, into a statement whose modifiers the caller has set. An Iceberg table is a
// table: Snowflake has a page per catalog, and their clauses are those of any
// table.
//
//	<name> [ IF NOT EXISTS ] [ <clauses> ] {
//	    [ ( <items> ) ] [ PARTITION BY ( ... ) ] [ <clauses> ] [ AS <query> ]
//	  | LIKE <table> [ <clauses> ]
//	  | CLONE <table> [ { AT | BEFORE } ( ... ) ] [ <clauses> ]
//	  | USING TEMPLATE ( <query> ) [ <clauses> ]
//	  | FROM ARCHIVE OF <table> [ [ AS ] <alias> ] WHERE <expr> [ <clauses> ]
//	  | FROM BACKUP SET <backup_set> IDENTIFIER '<backup_id>' [ <clauses> ] }
//
// An interactive table takes the first form only.
//
//	https://docs.snowflake.com/en/sql-reference/sql/create-table
//	https://docs.snowflake.com/en/sql-reference/sql/create-iceberg-table
//	https://docs.snowflake.com/en/sql-reference/sql/create-interactive-table
func (p *Parser) parseCreateTableStmt(stmt *ast.CreateTableStmt) (ast.Node, error) {
	allowed := clausesTable
	switch {
	case stmt.Interactive:
		allowed = clausesInteractiveTable
	case stmt.Iceberg:
		allowed |= clausePartition
	}
	scoped := stmt.Transient || stmt.Temporary || stmt.Volatile
	if stmt.OrAlter && scoped && p.atWords("IF", "NOT", "EXISTS") { // as a live account answers
		return nil, p.syntaxErrorAtCur()
	}
	if err := p.parseIfNotExists(&stmt.IfNotExists); err != nil {
		return nil, err
	}
	var err error
	if stmt.Name, err = p.parseObjectName(); err != nil {
		return nil, err
	}
	var c tableClauses
	partitioned := p.startsPartitionBy() && !stmt.Interactive
	if partitioned { // which nothing but clauses and AS may follow
		if c.PartitionBy, err = p.parsePartitionBy(); err != nil {
			return nil, err
		}
	}
	if err := p.parseTableClauses(allowed, &c); err != nil {
		return nil, err
	}
	partitioned = c.PartitionBy != nil
	hasBody := false
	switch {
	case !stmt.Interactive && !partitioned && (p.curIs(kwLIKE) || p.curIs(kwCLONE) || p.curIs(kwUSING) || p.curIs(kwFROM)):
		hasBody = true
		allowed &^= clausePartition
		if err := p.parseTableSource(stmt); err != nil {
			return nil, err
		}
	case p.curIs('(') && !partitioned:
		hasBody = true
		items, err := p.parseTableItems(columnOfTable)
		if err != nil {
			return nil, err
		}
		stmt.Columns, stmt.Constraints, stmt.Indexes = items.Columns, items.Constraints, items.Indexes
		if p.startsPartitionBy() && !stmt.Interactive {
			if c.PartitionBy, err = p.parsePartitionBy(); err != nil {
				return nil, err
			}
		}
	}
	if err := p.parseTableClauses(allowed, &c); err != nil {
		return nil, err
	}
	fromSource := stmt.Like != nil || stmt.Clone != nil || stmt.UsingTemplate != nil || stmt.FromArchive != nil || stmt.FromBackup != nil
	if p.curIs(kwAS) && !fromSource {
		hasBody = true
		p.advance() // consume AS
		if stmt.AsSelect, err = p.parseQueryExpr(); err != nil {
			return nil, err
		}
		if clause := p.startsTableClause(allowed & clauseOnCommit); clause != 0 { // after the query too
			if err := p.parseTableClause(clause, &c); err != nil {
				return nil, err
			}
		}
	}
	// An interactive table and an Iceberg table with no partitions need none.
	if !hasBody && !stmt.Interactive && (!stmt.Iceberg || c.PartitionBy != nil) {
		return nil, p.syntaxErrorAtCur()
	}
	// The column of a CTAS takes its type from the query, and an interactive
	// table's needs none.
	if stmt.AsSelect == nil && !stmt.Interactive {
		if err := needTypes(stmt.Columns); err != nil {
			return nil, err
		}
	}

	stmt.IfNotExists = stmt.IfNotExists || c.IfNotExists
	stmt.Comment, stmt.Options = c.takeComment(), c.Options
	stmt.Tags, stmt.Contacts = c.Tags, c.Contacts
	stmt.ClusterBy, stmt.Linear, stmt.PartitionBy = c.ClusterBy, c.Linear, c.PartitionBy
	stmt.CopyGrants, stmt.CopyTags = c.CopyGrants, c.CopyTags
	stmt.RowPolicy, stmt.AggregationPolicy = c.RowPolicy, c.AggregationPolicy
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// parseTableSource reads what a table is made from: LIKE, CLONE, USING TEMPLATE
// or FROM.
func (p *Parser) parseTableSource(stmt *ast.CreateTableStmt) error {
	var err error
	switch {
	case p.acceptWords("LIKE"):
		stmt.Like, err = p.parseObjectName()
	case p.curIs(kwCLONE):
		stmt.Clone, err = p.parseCloneSource()
	case p.curIs(kwUSING):
		stmt.UsingTemplate, err = p.parseUsingTemplate()
	default:
		p.advance() // consume FROM
		if stmt.Iceberg || !p.acceptWords("ARCHIVE") {
			stmt.FromBackup, err = p.parseBackupSource()
			break
		}
		if _, err = p.expect(kwOF); err != nil {
			return err
		}
		src := &ast.ArchiveSource{}
		if src.Table, err = p.parseObjectName(); err != nil {
			return err
		}
		if _, ok := p.match(kwAS); ok || !p.curIs(kwWHERE) {
			if src.Alias, err = p.parseIdent(); err != nil {
				return err
			}
		}
		if _, err = p.expect(kwWHERE); err != nil {
			return err
		}
		src.Where, err = p.parseExpr()
		stmt.FromArchive = src
	}
	return err
}

// parseBackupSource parses BACKUP SET <backup_set> IDENTIFIER '<backup_id>',
// which follows FROM in CREATE [ DYNAMIC [ ICEBERG ] ] TABLE. On entry cur is
// BACKUP, which is not a keyword token.
func (p *Parser) parseBackupSource() (*ast.BackupSource, error) {
	if !p.curWord("BACKUP") {
		return nil, p.syntaxErrorAtCur()
	}
	p.advance() // consume BACKUP
	if _, err := p.expect(kwSET); err != nil {
		return nil, err
	}
	set, err := p.parseObjectName()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(kwIDENTIFIER); err != nil {
		return nil, err
	}
	id, err := p.expect(tokString)
	if err != nil {
		return nil, err
	}
	return &ast.BackupSource{BackupSet: set, ID: id.Str}, nil
}

// ---------------------------------------------------------------------------
// Out-of-line (table-level) constraint
// ---------------------------------------------------------------------------

// parseInlineConstraint parses a column-level (inline) constraint
// (https://docs.snowflake.com/en/sql-reference/sql/create-table-constraint):
//
//	[ CONSTRAINT <name> ] { PRIMARY KEY | UNIQUE | [ FOREIGN KEY ] REFERENCES ... | CHECK ( <expr> ) }
//	  [ <constraint properties> ]
func (p *Parser) parseInlineConstraint() (*ast.InlineConstraint, error) {
	ic := &ast.InlineConstraint{Loc: ast.Loc{Start: p.cur.Loc.Start}}
	var err error
	if _, ok := p.match(kwCONSTRAINT); ok {
		if ic.Name, err = p.parseIdent(); err != nil {
			return nil, err
		}
	}
	switch {
	case p.acceptWords("PRIMARY", "KEY"):
		ic.Type = ast.ConstrPrimaryKey
	case p.acceptWords("UNIQUE"):
		ic.Type = ast.ConstrUnique
	case p.acceptWords("FOREIGN", "KEY"), p.curIs(kwREFERENCES):
		ic.Type = ast.ConstrForeignKey
		ic.References, err = p.parseForeignKeyRef()
	case p.curIs(kwCHECK):
		ic.Type = ast.ConstrCheck
		ic.Check, err = p.parseCheckExpr()
	default:
		return nil, p.syntaxErrorAtCur()
	}
	if err != nil {
		return nil, err
	}
	if err := p.parseConstraintProperties(); err != nil {
		return nil, err
	}
	ic.Loc.End = p.prev.Loc.End
	return ic, nil
}

// parseOutOfLineConstraint parses a table-level (out-of-line) constraint
// (https://docs.snowflake.com/en/sql-reference/sql/create-table-constraint):
//
//	[ CONSTRAINT <name> ] { PRIMARY KEY ( <cols> ) | UNIQUE ( <cols> )
//	  | FOREIGN KEY ( <cols> ) REFERENCES ... | CHECK ( <expr> ) }
//	  { <constraint property> | COMMENT '<string>' } ...
func (p *Parser) parseOutOfLineConstraint() (*ast.TableConstraint, error) {
	con := &ast.TableConstraint{Loc: ast.Loc{Start: p.cur.Loc.Start}}
	var err error
	if _, ok := p.match(kwCONSTRAINT); ok {
		if con.Name, err = p.parseIdent(); err != nil {
			return nil, err
		}
	}
	switch {
	case p.acceptWords("PRIMARY", "KEY"):
		con.Type = ast.ConstrPrimaryKey
		con.Columns, err = p.parseIdentListInParens()
	case p.acceptWords("UNIQUE"):
		con.Type = ast.ConstrUnique
		con.Columns, err = p.parseIdentListInParens()
	case p.acceptWords("FOREIGN", "KEY"):
		con.Type = ast.ConstrForeignKey
		if con.Columns, err = p.parseIdentListInParens(); err != nil {
			return nil, err
		}
		con.References, err = p.parseForeignKeyRef()
	case p.curIs(kwCHECK):
		con.Type = ast.ConstrCheck
		con.Check, err = p.parseCheckExpr()
	default:
		return nil, p.syntaxErrorAtCur()
	}
	if err != nil {
		return nil, err
	}
	for {
		if err := p.parseConstraintProperties(); err != nil {
			return nil, err
		}
		if _, ok := p.match(kwCOMMENT); !ok {
			con.Loc.End = p.prev.Loc.End
			return con, nil
		}
		tok, err := p.expect(tokString)
		if err != nil {
			return nil, err
		}
		con.Comment = &tok.Str
	}
}

// parseCheckExpr parses CHECK ( <expr> ) and returns the expression. On entry
// cur is CHECK.
func (p *Parser) parseCheckExpr() (ast.Node, error) {
	p.advance() // consume CHECK
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	expr, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	return expr, nil
}

// ---------------------------------------------------------------------------
// Identifier list helpers
// ---------------------------------------------------------------------------

// parseIdentListInParens parses ( ident, ident, ... ).
func (p *Parser) parseIdentListInParens() ([]ast.Ident, error) {
	if _, err := p.expect('('); err != nil {
		return nil, err
	}

	var idents []ast.Ident
	id, err := p.parseIdent()
	if err != nil {
		return nil, err
	}
	idents = append(idents, id)

	for p.curIs(',') {
		p.advance() // consume ','
		id, err = p.parseIdent()
		if err != nil {
			return nil, err
		}
		idents = append(idents, id)
	}

	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	return idents, nil
}

// ---------------------------------------------------------------------------
// Foreign key reference
// ---------------------------------------------------------------------------

// parseForeignKeyRef parses
//
//	REFERENCES <table> [ ( <col> [ , ... ] ) ] [ MATCH { FULL | PARTIAL | SIMPLE } ]
//	  [ ON DELETE <action> ] [ ON UPDATE <action> ]
//
// with the actions in either order, each once. The page writes them under one ON
// (https://docs.snowflake.com/en/sql-reference/sql/create-table-constraint), which
// the server refuses.
func (p *Parser) parseForeignKeyRef() (*ast.ForeignKeyRef, error) {
	if _, err := p.expect(kwREFERENCES); err != nil {
		return nil, err
	}
	ref := &ast.ForeignKeyRef{}
	var err error
	if ref.Table, err = p.parseObjectName(); err != nil {
		return nil, err
	}
	if p.curIs('(') {
		if ref.Columns, err = p.parseIdentListInParens(); err != nil {
			return nil, err
		}
	}
	if _, ok := p.match(kwMATCH); ok {
		if !p.curIs(kwFULL) && !p.curIs(kwPARTIAL) && !p.curIs(kwSIMPLE) {
			return nil, p.syntaxErrorAtCur()
		}
		ref.Match = strings.ToUpper(p.advance().Str)
	}
	var onDelete, onUpdate bool
	for {
		switch {
		case !onDelete && p.acceptWords("ON", "DELETE"):
			onDelete = true
			ref.OnDelete, err = p.parseReferenceAction()
		case !onUpdate && p.acceptWords("ON", "UPDATE"):
			onUpdate = true
			ref.OnUpdate, err = p.parseReferenceAction()
		default:
			return ref, nil
		}
		if err != nil {
			return nil, err
		}
	}
}

// parseReferenceAction parses a referential action keyword:
//
//	CASCADE | SET NULL | SET DEFAULT | RESTRICT | NO ACTION
func (p *Parser) parseReferenceAction() (ast.ReferenceAction, error) {
	switch {
	case p.curIs(kwCASCADE):
		p.advance()
		return ast.RefActCascade, nil
	case p.curIs(kwSET):
		p.advance() // consume SET
		switch {
		case p.curIs(kwNULL):
			p.advance()
			return ast.RefActSetNull, nil
		case p.curIs(kwDEFAULT):
			p.advance()
			return ast.RefActSetDefault, nil
		default:
			return ast.RefActNone, p.syntaxErrorAtCur()
		}
	case p.curIs(kwRESTRICT):
		p.advance()
		return ast.RefActRestrict, nil
	case p.curIs(kwNO):
		p.advance() // consume NO
		if _, err := p.expect(kwACTION); err != nil {
			return ast.RefActNone, err
		}
		return ast.RefActNoAction, nil
	default:
		return ast.RefActNone, p.syntaxErrorAtCur()
	}
}

// parseConstraintProperties reads the properties of a constraint, in any order,
// none of which is kept.
func (p *Parser) parseConstraintProperties() error {
	for {
		switch {
		case p.acceptConstraintState():
		case p.acceptWords("NOT", "DEFERRABLE"), p.acceptWords("DEFERRABLE"), p.acceptWords("RELY"), p.acceptWords("NORELY"):
		case p.acceptWords("INITIALLY"):
			if !p.acceptWords("DEFERRED") && !p.acceptWords("IMMEDIATE") {
				return p.syntaxErrorAtCur()
			}
		default:
			return nil
		}
	}
}

// acceptConstraintState consumes { [ NOT ] ENFORCED | ENABLE | DISABLE }
// [ VALIDATE | NOVALIDATE ] if it starts at cur, and reports whether it did.
func (p *Parser) acceptConstraintState() bool {
	if !p.acceptWords("NOT", "ENFORCED") && !p.acceptWords("ENFORCED") && !p.acceptWords("ENABLE") && !p.acceptWords("DISABLE") {
		return false
	}
	if !p.acceptWords("VALIDATE") {
		p.acceptWords("NOVALIDATE")
	}
	return true
}

// parseIdentitySpec parses
//
//	{ IDENTITY | AUTOINCREMENT } [ ( <start> , <increment> ) ]
//	  [ START [ WITH ] [ = ] <n> | INCREMENT [ BY ] [ = ] <n> | ORDER | NOORDER ] ...
func (p *Parser) parseIdentitySpec() (*ast.IdentitySpec, error) {
	p.advance() // consume IDENTITY or AUTOINCREMENT
	spec := &ast.IdentitySpec{}
	var err error
	if _, ok := p.match('('); ok {
		if spec.Start, err = p.parseSignedInt(); err != nil {
			return nil, err
		}
		if _, err := p.expect(','); err != nil {
			return nil, err
		}
		if spec.Increment, err = p.parseSignedInt(); err != nil {
			return nil, err
		}
		if _, err := p.expect(')'); err != nil {
			return nil, err
		}
	}
	for {
		switch {
		case p.acceptWords("START"):
			p.match(kwWITH)
			p.match('=')
			spec.Start, err = p.parseSignedInt()
		case p.acceptWords("INCREMENT"):
			p.match(kwBY)
			p.match('=')
			spec.Increment, err = p.parseSignedInt()
		case p.curIs(kwORDER), p.curIs(kwNOORDER):
			order := p.advance().Type == kwORDER
			spec.Order = &order
		default:
			return spec, nil
		}
		if err != nil {
			return nil, err
		}
	}
}

// parseSignedInt reads [ - ] <integer>.
func (p *Parser) parseSignedInt() (*int64, error) {
	_, negative := p.match('-')
	tok, err := p.expect(tokInt)
	if err != nil {
		return nil, err
	}
	if negative {
		tok.Ival = -tok.Ival
	}
	return &tok.Ival, nil
}

// ---------------------------------------------------------------------------
// CLONE source
// ---------------------------------------------------------------------------

// parseCloneSource parses CLONE <source> [ { AT | BEFORE } ( <kind> => <value> ) ].
func (p *Parser) parseCloneSource() (*ast.CloneSource, error) {
	if _, err := p.expect(kwCLONE); err != nil {
		return nil, err
	}
	return p.parseTimeTravelSource()
}

// parseTimeTravelSource reads <source> [ { AT | BEFORE } ( <kind> => <value> ) ].
func (p *Parser) parseTimeTravelSource() (*ast.CloneSource, error) {
	name, err := p.parseObjectName()
	if err != nil {
		return nil, err
	}
	src := &ast.CloneSource{Source: name}
	if p.curIs(kwAT) || p.curIs(kwBEFORE) {
		if err := p.parseTimeTravel(src); err != nil {
			return nil, err
		}
	}
	return src, nil
}

// parseTimeTravel reads { AT | BEFORE } ( <kind> => <value> ) into src, the value
// any expression.
func (p *Parser) parseTimeTravel(src *ast.CloneSource) error {
	if !p.curIs(kwAT) && !p.curIs(kwBEFORE) {
		return p.syntaxErrorAtCur()
	}
	src.AtBefore = strings.ToUpper(p.advance().Str)
	if _, err := p.expect('('); err != nil {
		return err
	}
	if !p.curIs(kwTIMESTAMP) && !p.curIs(kwOFFSET) && !p.curIs(kwSTATEMENT) && !p.curIs(kwSTREAM) && !p.curIs(kwVERSION) {
		return p.syntaxErrorAtCur()
	}
	src.Kind = strings.ToUpper(p.advance().Str)
	if _, err := p.expect(tokAssoc); err != nil {
		return err
	}
	var err error
	if src.Value, err = p.parseExpr(); err != nil {
		return err
	}
	_, err = p.expect(')')
	return err
}
