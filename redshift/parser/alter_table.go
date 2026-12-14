package parser

import (
	"strings"

	nodes "github.com/bytebase/omni/redshift/ast"
)

// parseAlterTableStmt parses ALTER TABLE, ALTER VIEW and ALTER MATERIALIZED
// VIEW. ALTER has been consumed. TABLE takes a relation_expr, the views a
// qualified_name; AWS's commands differ by relation, and one list of actions
// is read for all three.
//
//	ALTER { TABLE | [MATERIALIZED] VIEW } [IF EXISTS] name { RENAME ... | alter_table_cmds }
func (p *Parser) parseAlterTableStmt() (nodes.Node, error) {
	alterLoc := p.prev.Loc
	objType := nodes.OBJECT_TABLE
	switch p.cur.Type {
	case TABLE:
		p.advance()
	case VIEW:
		p.advance()
		objType = nodes.OBJECT_VIEW
	case MATERIALIZED:
		p.advance()
		if _, err := p.expect(VIEW); err != nil {
			return nil, err
		}
		objType = nodes.OBJECT_MATVIEW
	// exhaustive: gram.y:2081 AlterTableStmt — caller handles nil via outer error
	default:
		return nil, nil
	}

	missingOk := false
	if p.cur.Type == IF_P {
		p.advance()
		if _, err := p.expect(EXISTS); err != nil {
			return nil, err
		}
		missingOk = true
	}

	var rel *nodes.RangeVar
	var err error
	if objType == nodes.OBJECT_TABLE {
		if rel, err = p.parseRelationExpr(); err != nil {
			return nil, err
		}
	} else {
		nameStart := p.pos()
		names, err := p.parseQualifiedName()
		if err != nil {
			return nil, err
		}
		rel = makeRangeVarFromAnyName(names, nodes.Loc{Start: nameStart, End: p.prev.End})
	}

	// RENAME produces a RenameStmt, not an AlterTableStmt.
	if p.cur.Type == RENAME {
		return p.parseAlterTableRename(rel, objType, missingOk, alterLoc)
	}
	cmds, err := p.parseAlterTableCmds()
	if err != nil {
		return nil, err
	}
	return &nodes.AlterTableStmt{
		Relation:   rel,
		Cmds:       cmds,
		ObjType:    int(objType),
		Missing_ok: missingOk,
		Loc:        nodes.Loc{Start: alterLoc, End: p.prev.End},
	}, nil
}

// parseAlterTableRename parses the RENAME forms of ALTER TABLE, ALTER VIEW
// and ALTER MATERIALIZED VIEW. relType is the relation's object type.
//
//	RENAME TO name
//	RENAME opt_column name TO name
func (p *Parser) parseAlterTableRename(rel *nodes.RangeVar, relType nodes.ObjectType, missingOk bool, alterLoc int) (nodes.Node, error) {
	p.advance() // consume RENAME

	if p.collectMode() {
		p.addTokenCandidate(TO)
		p.addTokenCandidate(COLUMN)
		// Also valid: column name directly (RENAME col_name TO ...)
		p.addRuleCandidate("columnref")
		return nil, errCollecting
	}

	stmt := &nodes.RenameStmt{RenameType: relType, Relation: rel, MissingOk: missingOk}
	var err error
	if p.cur.Type != TO {
		if p.cur.Type == COLUMN {
			p.advance()
			if p.collectMode() {
				p.addRuleCandidate("columnref")
				return nil, errCollecting
			}
		}
		stmt.RenameType, stmt.RelationType = nodes.OBJECT_COLUMN, relType
		if stmt.Subname, err = p.parseName(); err != nil {
			return nil, err
		}
	}
	if _, err := p.expect(TO); err != nil {
		return nil, err
	}
	if stmt.Newname, err = p.parseName(); err != nil {
		return nil, err
	}
	stmt.Loc = nodes.Loc{Start: alterLoc, End: p.prev.End}
	return stmt, nil
}

// parseAlterTableCmds parses a comma-separated list of alter_table_cmd.
//
//	alter_table_cmds: alter_table_cmd | alter_table_cmds ',' alter_table_cmd
func (p *Parser) parseAlterTableCmds() (*nodes.List, error) {
	cmd, err := p.parseAlterTableCmd()
	if err != nil {
		return nil, err
	}
	items := []nodes.Node{cmd}
	for p.cur.Type == ',' {
		p.advance()
		cmd, err = p.parseAlterTableCmd()
		if err != nil {
			return nil, err
		}
		items = append(items, cmd)
	}
	return &nodes.List{Items: items}, nil
}

// parseAlterTableCmd parses a single alter_table_cmd.
func (p *Parser) parseAlterTableCmd() (*nodes.AlterTableCmd, error) {
	if p.collectMode() {
		p.cachedCollect("parseAlterTableCmd", func() {
			for _, t := range []int{
				ADD_P, DROP, ALTER, OWNER, SET,
				RENAME, IDENT, PARTITION,
			} {
				p.addTokenCandidate(t)
			}
		})
		return nil, nil
	}
	cmdLoc := p.pos()
	var cmd *nodes.AlterTableCmd
	var err error
	switch p.cur.Type {
	case ADD_P:
		cmd, err = p.parseAlterTableAdd()
	case DROP:
		cmd, err = p.parseAlterTableDrop()
	case ALTER:
		cmd, err = p.parseAlterTableAlter()
	case OWNER:
		cmd, err = p.parseAlterTableOwner()
	case SET:
		cmd, err = p.parseAlterTableSet()
	default:
		if p.redshiftWordEqual("append") {
			cmd, err = p.parseRedshiftAlterTableAppend()
			break
		}
		if p.redshiftWordEqual("auto") {
			cmd, err = p.parseRedshiftAutoRefresh()
			break
		}
		if p.cur.Type == ROW || p.redshiftWordEqual("row") {
			cmd, err = p.parseRedshiftRowLevelSecurity()
			break
		}
		if p.redshiftWordEqual("masking") {
			cmd, err = p.parseRedshiftMaskingForDatashares()
			break
		}
		if p.cur.Type == PARTITION {
			cmd, err = p.parseRedshiftAlterTablePartitionLocation()
			break
		}
		// exhaustive-gap fix: unknown alter_table_cmd lead keyword.
		// Previously returned a zero-value AlterTableCmd (Subtype=0 == AT_AddColumn),
		// injecting a phantom AddColumn command into the Cmds list.
		return nil, p.syntaxErrorAtCur()
	}
	if cmd != nil {
		cmd.Loc = nodes.Loc{Start: cmdLoc, End: p.prev.End}
	}
	return cmd, err
}

// parseRedshiftAlterTableAppend parses Redshift's
// ALTER TABLE target APPEND FROM source [IGNOREEXTRA | FILLTARGET].
func (p *Parser) parseRedshiftAlterTableAppend() (*nodes.AlterTableCmd, error) {
	p.advance() // consume APPEND
	if _, err := p.expect(FROM); err != nil {
		return nil, err
	}
	source, err := p.parseRelationExpr()
	if err != nil {
		return nil, err
	}
	option := ""
	if p.redshiftWordEqual("ignoreextra") || p.redshiftWordEqual("filltarget") {
		option = strings.ToLower(p.advance().Str)
	}
	return &nodes.AlterTableCmd{
		Subtype: int(nodes.AT_RedshiftAppend),
		Name:    option,
		Def:     source,
	}, nil
}

// parseRedshiftAutoRefresh parses ALTER MATERIALIZED VIEW's
// AUTO REFRESH { YES [ INTERVAL <number> ] | NO }.
//
// Grammar reference: alterMaterializedView in RedshiftDocs.g4.
func (p *Parser) parseRedshiftAutoRefresh() (*nodes.AlterTableCmd, error) {
	p.advance() // consume AUTO
	if _, err := p.expect(REFRESH); err != nil {
		return nil, err
	}
	enabled, interval, err := p.parseRedshiftAutoRefreshSettings()
	if err != nil {
		return nil, err
	}
	opts := []nodes.Node{makeDefElem("enabled", &nodes.Boolean{Boolval: enabled})}
	if interval != nil {
		opts = append(opts, makeDefElem("interval", interval))
	}
	return makeRedshiftAlterOptionCmd("auto_refresh", opts), nil
}

// parseRedshiftAutoRefreshSettings parses the words after AUTO REFRESH: YES
// with the INTERVAL minutes the docs make optional there, or NO. It returns
// whether automatic refresh is on and the interval, nil when the clause
// carries none.
//
// Grammar reference: alterMaterializedView and materializedViewCreateSqlCommand
// in RedshiftDocs.g4 both write AUTO REFRESH ( YES ( INTERVAL NUMBER )? | NO ).
func (p *Parser) parseRedshiftAutoRefreshSettings() (bool, *nodes.Integer, error) {
	// YES and NO are the keywords, not names a quoted spelling may stand for.
	enabled, err := p.redshiftKeywordYesNo()
	if err != nil {
		return false, nil, err
	}
	if !enabled {
		return enabled, nil, nil
	}
	if p.collectMode() && p.cur.Type != INTERVAL {
		// YES takes the optional INTERVAL, and the cursor is after it.
		p.addTokenCandidate(INTERVAL)
		return enabled, nil, nil
	}
	if p.cur.Type != INTERVAL {
		return enabled, nil, nil
	}
	p.advance() // consume INTERVAL
	if !p.isRedshiftNumberStart() {
		return false, nil, p.syntaxErrorAtCur()
	}
	return enabled, &nodes.Integer{Ival: p.parseSignedIconst()}, nil
}

func (p *Parser) parseRedshiftRowLevelSecurity() (*nodes.AlterTableCmd, error) {
	p.advance() // consume ROW
	if _, err := p.expect(LEVEL); err != nil {
		return nil, err
	}
	if _, err := p.expect(SECURITY); err != nil {
		return nil, err
	}
	enabled, err := p.parseRedshiftOnOff()
	if err != nil {
		return nil, err
	}
	opts := []nodes.Node{makeDefElem("enabled", &nodes.Boolean{Boolval: enabled})}
	if p.redshiftWordEqual("conjunction") {
		p.advance()
		if _, err := p.expect(TYPE_P); err != nil {
			return nil, err
		}
		switch p.cur.Type {
		case AND:
			p.advance()
			opts = append(opts, makeDefElem("conjunction_type", &nodes.String{Str: "and"}))
		case OR:
			p.advance()
			opts = append(opts, makeDefElem("conjunction_type", &nodes.String{Str: "or"}))
		default:
			return nil, p.syntaxErrorAtCur()
		}
	}
	if p.cur.Type == FOR {
		p.advance()
		if !p.consumeRedshiftWord("datashares") {
			return nil, p.syntaxErrorAtCur()
		}
		opts = append(opts, makeDefElem("for_datashares", &nodes.Boolean{Boolval: true}))
	}
	return makeRedshiftAlterOptionCmd("row_level_security", opts), nil
}

func (p *Parser) parseRedshiftMaskingForDatashares() (*nodes.AlterTableCmd, error) {
	p.advance() // consume MASKING
	enabled, err := p.parseRedshiftOnOff()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(FOR); err != nil {
		return nil, err
	}
	if !p.consumeRedshiftWord("datashares") {
		return nil, p.syntaxErrorAtCur()
	}
	return makeRedshiftAlterOptionCmd("masking", []nodes.Node{
		makeDefElem("enabled", &nodes.Boolean{Boolval: enabled}),
		makeDefElem("for_datashares", &nodes.Boolean{Boolval: true}),
	}), nil
}

func (p *Parser) parseRedshiftAlterTableAddPartition(missingOk bool) (*nodes.AlterTableCmd, error) {
	p.advance() // consume PARTITION
	spec, err := p.parseRedshiftPartitionSpec()
	if err != nil {
		return nil, err
	}
	opts := []nodes.Node{makeDefElem("partition", spec)}
	if missingOk {
		opts = append(opts, makeDefElem("missing_ok", &nodes.Boolean{Boolval: true}))
	}
	opts, err = p.parseRedshiftAlterTableLocationsInto(opts)
	if err != nil {
		return nil, err
	}
	return makeRedshiftAlterOptionCmd("add_partition", opts), nil
}

func (p *Parser) parseRedshiftAlterTableDropPartition() (*nodes.AlterTableCmd, error) {
	p.advance() // consume PARTITION
	spec, err := p.parseRedshiftPartitionSpec()
	if err != nil {
		return nil, err
	}
	return makeRedshiftAlterOptionCmd("drop_partition", []nodes.Node{
		makeDefElem("partition", spec),
	}), nil
}

func (p *Parser) parseRedshiftPartitionSpec() (*nodes.List, error) {
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	spec, err := p.parseDefList()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	return spec, nil
}

// parseRedshiftAlterTableLocationsInto parses ADD PARTITION's tail, which the
// docs write as LOCATION 's3://...' [, ...]: one location per string, so each
// string gets its own DefElem and a reader takes the first as the partition's
// location.
func (p *Parser) parseRedshiftAlterTableLocationsInto(opts []nodes.Node) ([]nodes.Node, error) {
	if p.cur.Type != LOCATION {
		return opts, nil
	}
	p.advance()
	locations, err := p.parseRedshiftAlterTableLocations()
	if err != nil {
		return nil, err
	}
	return append(opts, locations...), nil
}

// parseRedshiftAlterTableLocations parses LOCATION's strings, the first and
// then one per comma, as a location DefElem each.
func (p *Parser) parseRedshiftAlterTableLocations() ([]nodes.Node, error) {
	var locations []nodes.Node
	for {
		location, err := p.parseRedshiftStringLiteral()
		if err != nil {
			return nil, err
		}
		locations = append(locations, makeDefElem("location", &nodes.String{Str: location}))
		if p.cur.Type != ',' {
			return locations, nil
		}
		p.advance()
	}
}

// parseRedshiftAlterTablePartitionLocation parses the external-table action
// ALTER TABLE a PARTITION ( partition_spec ) SET LOCATION 's3://...', whose
// location is one string.
//
// Grammar reference: alterTable_external_table_action in RedshiftDocs.g4.
func (p *Parser) parseRedshiftAlterTablePartitionLocation() (*nodes.AlterTableCmd, error) {
	p.advance() // consume PARTITION
	spec, err := p.parseRedshiftPartitionSpec()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(SET); err != nil {
		return nil, err
	}
	if _, err := p.expect(LOCATION); err != nil {
		return nil, err
	}
	location, err := p.parseRedshiftStringLiteral()
	if err != nil {
		return nil, err
	}
	return makeRedshiftAlterOptionCmd("set_partition_location", []nodes.Node{
		makeDefElem("partition", spec),
		makeDefElem("location", &nodes.String{Str: location}),
	}), nil
}

func (p *Parser) parseRedshiftStringLiteral() (string, error) {
	if p.cur.Type != SCONST {
		return "", p.syntaxErrorAtCur()
	}
	value := p.cur.Str
	p.advance()
	return value, nil
}

func (p *Parser) parseRedshiftStringOptionList() (*nodes.List, error) {
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	var items []nodes.Node
	for {
		name, err := p.parseRedshiftStringLiteral()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect('='); err != nil {
			return nil, err
		}
		value, err := p.parseRedshiftStringLiteral()
		if err != nil {
			return nil, err
		}
		items = append(items, makeDefElem(name, &nodes.String{Str: value}))
		if p.cur.Type != ',' {
			break
		}
		p.advance()
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	return &nodes.List{Items: items}, nil
}

// redshiftKeywordYesNo reads the unquoted words YES and NO.
func (p *Parser) redshiftKeywordYesNo() (bool, error) {
	switch {
	case p.redshiftKeywordIs("yes"):
		p.advance()
		return true, nil
	case p.redshiftKeywordIs("no"):
		p.advance()
		return false, nil
	default:
		return false, p.syntaxErrorAtCur()
	}
}

func (p *Parser) parseRedshiftOnOff() (bool, error) {
	switch {
	case p.cur.Type == ON || p.redshiftWordEqual("on"):
		p.advance()
		return true, nil
	case p.cur.Type == OFF || p.redshiftWordEqual("off"):
		p.advance()
		return false, nil
	default:
		return false, p.syntaxErrorAtCur()
	}
}

func makeRedshiftAlterOptionCmd(name string, opts []nodes.Node) *nodes.AlterTableCmd {
	return &nodes.AlterTableCmd{
		Subtype: int(nodes.AT_RedshiftAlterOption),
		Name:    name,
		Def:     &nodes.List{Items: opts},
	}
}

// parseAlterTableAdd handles ADD ... subcommands.
func (p *Parser) parseAlterTableAdd() (*nodes.AlterTableCmd, error) {
	p.advance() // consume ADD

	if p.collectMode() {
		p.cachedCollect("parseAlterTableAdd", func() {
			for _, t := range []int{
				COLUMN, IF_P, CONSTRAINT,
				UNIQUE, PRIMARY, FOREIGN,
			} {
				p.addTokenCandidate(t)
			}
			// Also valid: column name (for ADD column_def without COLUMN keyword)
			p.addRuleCandidate("columnref")
		})
		return nil, nil
	}

	if p.cur.Type == PARTITION {
		return p.parseRedshiftAlterTableAddPartition(false)
	}

	if p.isTableConstraintStart() {
		// ADD TableConstraint
		constr, err := p.parseTableConstraint()
		if err != nil {
			return nil, err
		}
		return &nodes.AlterTableCmd{
			Subtype: int(nodes.AT_AddConstraint),
			Def:     constr,
		}, nil
	}
	switch p.cur.Type {
	case COLUMN:
		p.advance() // consume COLUMN
		// IF NOT EXISTS
		missingOk := false
		if p.cur.Type == IF_P {
			p.advance()
			if err := p.expectNotExists(); err != nil {
				return nil, err
			}
			missingOk = true
		}
		coldef, err := p.parseColumnDef()
		if err != nil {
			return nil, err
		}
		return &nodes.AlterTableCmd{
			Subtype:    int(nodes.AT_AddColumn),
			Def:        coldef,
			Missing_ok: missingOk,
		}, nil
	case IF_P:
		p.advance()
		if err := p.expectNotExists(); err != nil {
			return nil, err
		}
		if p.cur.Type == PARTITION {
			return p.parseRedshiftAlterTableAddPartition(true)
		}
		// ADD IF NOT EXISTS columnDef (without COLUMN keyword)
		coldef, err := p.parseColumnDef()
		if err != nil {
			return nil, err
		}
		return &nodes.AlterTableCmd{
			Subtype:    int(nodes.AT_AddColumn),
			Def:        coldef,
			Missing_ok: true,
		}, nil
	default:
		// ADD columnDef (without COLUMN keyword)
		// Try to distinguish between column def and constraint.
		// If current token looks like a column name followed by a type, it's a column def.
		coldef, err := p.parseColumnDef()
		if err != nil {
			return nil, err
		}
		return &nodes.AlterTableCmd{
			Subtype: int(nodes.AT_AddColumn),
			Def:     coldef,
		}, nil
	}
}

// parseAlterTableDrop handles DROP ... subcommands.
//
//	DROP opt_column IF_P EXISTS ColId opt_drop_behavior
//	DROP opt_column ColId opt_drop_behavior
//	DROP CONSTRAINT IF_P EXISTS name opt_drop_behavior
//	DROP CONSTRAINT name opt_drop_behavior
func (p *Parser) parseAlterTableDrop() (*nodes.AlterTableCmd, error) {
	p.advance() // consume DROP

	if p.collectMode() {
		p.cachedCollect("parseAlterTableDrop", func() {
			for _, t := range []int{COLUMN, CONSTRAINT, IF_P} {
				p.addTokenCandidate(t)
			}
			// Also valid: column name directly (DROP col_name)
			p.addRuleCandidate("columnref")
		})
		return nil, nil
	}

	if p.cur.Type == PARTITION {
		return p.parseRedshiftAlterTableDropPartition()
	}

	subtype := nodes.AT_DropColumn
	switch p.cur.Type {
	case COLUMN:
		p.advance() // consume COLUMN
		if p.collectMode() {
			p.addRuleCandidate("columnref")
			p.addTokenCandidate(IF_P)
			return nil, nil
		}
	case CONSTRAINT:
		p.advance() // consume CONSTRAINT
		if p.collectMode() {
			p.addRuleCandidate("qualified_name")
			p.addTokenCandidate(IF_P)
			return nil, nil
		}
		subtype = nodes.AT_DropConstraint
	}

	missingOk := false
	if p.cur.Type == IF_P {
		p.advance()
		if _, err := p.expect(EXISTS); err != nil {
			return nil, err
		}
		missingOk = true
	}
	// ColId and name are the same production.
	name, err := p.parseColId()
	if err != nil {
		return nil, err
	}
	return &nodes.AlterTableCmd{
		Subtype:    int(subtype),
		Name:       name,
		Behavior:   p.parseOptDropBehavior(),
		Missing_ok: missingOk,
	}, nil
}

// parseAlterTableAlter handles ALTER [COLUMN] ... subcommands.
func (p *Parser) parseAlterTableAlter() (*nodes.AlterTableCmd, error) {
	p.advance() // consume ALTER

	if cmd, err := p.parseRedshiftAlterTableStorageOption(); cmd != nil || err != nil {
		return cmd, err
	}

	if p.collectMode() {
		p.addTokenCandidate(COLUMN)
		p.addRuleCandidate("columnref")
		return nil, nil
	}

	if p.cur.Type == COLUMN {
		p.advance()
		if p.collectMode() {
			p.addRuleCandidate("columnref")
			return nil, nil
		}
	}

	colname, err := p.parseColId()
	if err != nil {
		return nil, err
	}

	return p.parseAlterColumnAction(colname)
}

func (p *Parser) parseRedshiftAlterTableStorageOption() (*nodes.AlterTableCmd, error) {
	switch {
	case p.redshiftWordEqual("distkey"):
		p.advance()
		column, err := p.parseColId()
		if err != nil {
			return nil, err
		}
		return makeRedshiftAlterOptionCmd("distkey", []nodes.Node{
			makeDefElem("column", &nodes.String{Str: column}),
		}), nil
	case p.redshiftWordEqual("diststyle"):
		p.advance()
		style, err := p.parseRedshiftOptionWord()
		if err != nil {
			return nil, err
		}
		style = strings.ToLower(style)
		opts := []nodes.Node{makeDefElem("style", &nodes.String{Str: style})}
		if style == "key" && p.consumeRedshiftWord("distkey") {
			column, err := p.parseColId()
			if err != nil {
				return nil, err
			}
			opts = append(opts, makeDefElem("distkey", &nodes.String{Str: column}))
		}
		return makeRedshiftAlterOptionCmd("diststyle", opts), nil
	case p.redshiftWordEqual("encode"):
		p.advance()
		value, err := p.parseRedshiftOptionWord()
		if err != nil {
			return nil, err
		}
		return makeRedshiftAlterOptionCmd("encode", []nodes.Node{
			makeDefElem("value", &nodes.String{Str: strings.ToLower(value)}),
		}), nil
	case p.redshiftWordEqual("compound"), p.redshiftWordEqual("interleaved"), p.redshiftWordEqual("sortkey"):
		return p.parseRedshiftAlterSortkey()
	// optional-probe: Redshift ALTER TABLE storage options are optional before ALTER [COLUMN] fallback.
	default:
		return nil, nil
	}
}

func (p *Parser) parseRedshiftAlterSortkey() (*nodes.AlterTableCmd, error) {
	opts := []nodes.Node{}
	if p.redshiftWordEqual("compound") || p.redshiftWordEqual("interleaved") {
		style := strings.ToLower(p.advance().Str)
		opts = append(opts, makeDefElem("style", &nodes.String{Str: style}))
	}
	if !p.consumeRedshiftWord("sortkey") {
		return nil, p.syntaxErrorAtCur()
	}
	if p.redshiftWordEqual("auto") || p.redshiftWordEqual("none") {
		value := strings.ToLower(p.advance().Str)
		opts = append(opts, makeDefElem("value", &nodes.String{Str: value}))
		return makeRedshiftAlterOptionCmd("sortkey", opts), nil
	}
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	cols, err := p.parseColumnList()
	if err != nil {
		return nil, err
	}
	if cols == nil {
		return nil, p.syntaxErrorAtCur()
	}
	if _, err := p.expect(')'); err != nil {
		return nil, err
	}
	opts = append(opts, makeDefElem("columns", cols))
	return makeRedshiftAlterOptionCmd("sortkey", opts), nil
}

// parseAlterColumnAction parses the action after ALTER [COLUMN] colname.
func (p *Parser) parseAlterColumnAction(colname string) (*nodes.AlterTableCmd, error) {
	switch p.cur.Type {
	case SET:
		p.advance() // consume SET
		return p.parseAlterColumnSet(colname)
	case DROP:
		p.advance() // consume DROP
		return p.parseAlterColumnDrop(colname)
	case TYPE_P:
		p.advance() // consume TYPE
		return p.parseAlterColumnType(colname)
	default:
		if p.consumeRedshiftWord("encode") {
			encoding, err := p.parseRedshiftOptionWord()
			if err != nil {
				return nil, err
			}
			return &nodes.AlterTableCmd{
				Subtype: int(nodes.AT_SetCompression),
				Name:    colname,
				Def:     &nodes.String{Str: strings.ToLower(encoding)},
			}, nil
		}
		return nil, p.syntaxErrorAtCur()
	}
}

// parseAlterColumnSet handles ALTER COLUMN colname SET ...
func (p *Parser) parseAlterColumnSet(colname string) (*nodes.AlterTableCmd, error) {
	switch p.cur.Type {
	case DEFAULT:
		// SET DEFAULT a_expr
		p.advance()
		expr, err := p.parseAExpr(0)
		if err != nil {
			return nil, err
		}
		if expr == nil {
			return nil, p.syntaxErrorAtCur()
		}
		return &nodes.AlterTableCmd{
			Subtype: int(nodes.AT_ColumnDefault),
			Name:    colname,
			Def:     expr,
		}, nil
	case NOT:
		// SET NOT NULL
		p.advance() // NOT
		if _, err := p.expect(NULL_P); err != nil {
			return nil, err
		}
		return &nodes.AlterTableCmd{
			Subtype: int(nodes.AT_SetNotNull),
			Name:    colname,
		}, nil
	case DATA_P:
		// SET DATA TYPE Typename ...
		p.advance() // DATA
		if _, err := p.expect(TYPE_P); err != nil {
			return nil, err
		}
		return p.parseAlterColumnType(colname)
	case STATISTICS:
		// SET STATISTICS set_statistics_value
		p.advance()
		val, err := p.parseSetStatisticsValue()
		if err != nil {
			return nil, err
		}
		return &nodes.AlterTableCmd{
			Subtype: int(nodes.AT_SetStatistics),
			Name:    colname,
			Def:     val,
		}, nil
	case STORAGE:
		// SET STORAGE ColId
		p.advance()
		storageVal, err := p.parseColId()
		if err != nil {
			return nil, err
		}
		return &nodes.AlterTableCmd{
			Subtype: int(nodes.AT_SetStorage),
			Name:    colname,
			Def:     &nodes.String{Str: storageVal},
		}, nil
	default:
		// exhaustive-gap fix: unknown keyword after ALTER [COLUMN] name SET.
		// Previously returned a zero-value AlterTableCmd (AT_AddColumn ghost).
		return nil, p.syntaxErrorAtCur()
	}
}

// parseAlterColumnDrop handles ALTER COLUMN colname DROP ...
//
//	ALTER opt_column ColId DROP DEFAULT
//	ALTER opt_column ColId DROP NOT NULL_P
func (p *Parser) parseAlterColumnDrop(colname string) (*nodes.AlterTableCmd, error) {
	switch p.cur.Type {
	case DEFAULT:
		p.advance()
		return &nodes.AlterTableCmd{
			Subtype: int(nodes.AT_ColumnDefault),
			Name:    colname,
		}, nil
	case NOT:
		p.advance() // NOT
		if _, err := p.expect(NULL_P); err != nil {
			return nil, err
		}
		return &nodes.AlterTableCmd{
			Subtype: int(nodes.AT_DropNotNull),
			Name:    colname,
		}, nil
	default:
		return nil, p.syntaxErrorAtCur()
	}
}

// parseAlterColumnType parses what follows ALTER COLUMN colname TYPE:
// Typename [USING a_expr]. The expression is read and not stored.
func (p *Parser) parseAlterColumnType(colname string) (*nodes.AlterTableCmd, error) {
	tn, err := p.parseTypename()
	if err != nil {
		return nil, err
	}
	if tn == nil {
		return nil, p.syntaxErrorAtCur()
	}
	if p.cur.Type == USING {
		p.advance()
		if _, err = p.parseRequiredAExpr(0); err != nil {
			return nil, err
		}
	}
	return &nodes.AlterTableCmd{
		Subtype: int(nodes.AT_AlterColumnType),
		Name:    colname,
		Def:     &nodes.ColumnDef{TypeName: tn},
	}, nil
}

// parseAlterTableOwner handles OWNER TO RoleSpec.
func (p *Parser) parseAlterTableOwner() (*nodes.AlterTableCmd, error) {
	p.advance() // consume OWNER
	if _, err := p.expect(TO); err != nil {
		return nil, err
	}
	roleSpec, err := p.parseRoleSpec()
	if err != nil {
		return nil, err
	}
	return &nodes.AlterTableCmd{
		Subtype:  int(nodes.AT_ChangeOwner),
		Newowner: roleSpec,
	}, nil
}

// parseAlterTableSet handles SET ... subcommands at the table level.
func (p *Parser) parseAlterTableSet() (*nodes.AlterTableCmd, error) {
	p.advance() // consume SET

	switch p.cur.Type {
	case TABLE:
		p.advance()
		if !p.consumeRedshiftWord("properties") {
			return nil, p.syntaxErrorAtCur()
		}
		props, err := p.parseRedshiftStringOptionList()
		if err != nil {
			return nil, err
		}
		return makeRedshiftAlterOptionCmd("table_properties", []nodes.Node{
			makeDefElem("properties", props),
		}), nil
	case LOCATION:
		p.advance()
		location, err := p.parseRedshiftStringLiteral()
		if err != nil {
			return nil, err
		}
		return makeRedshiftAlterOptionCmd("location", []nodes.Node{
			makeDefElem("location", &nodes.String{Str: location}),
		}), nil
	case WITHOUT:
		p.advance() // consume WITHOUT
		if _, err := p.expect(OIDS); err != nil {
			return nil, err
		}
		return &nodes.AlterTableCmd{Subtype: int(nodes.AT_DropOids)}, nil
	default:
		if p.consumeRedshiftWord("file") {
			if _, err := p.expect(FORMAT); err != nil {
				return nil, err
			}
			format, err := p.parseRedshiftOptionWord()
			if err != nil {
				return nil, err
			}
			return makeRedshiftAlterOptionCmd("file_format", []nodes.Node{
				makeDefElem("format", &nodes.String{Str: strings.ToLower(format)}),
			}), nil
		}
		// exhaustive-gap fix: SET <unknown>. No legal SET alternative matched.
		return nil, p.syntaxErrorAtCur()
	}
}

// ---------------------------------------------------------------------------
// Helper parsers
// ---------------------------------------------------------------------------

// parseOptDropBehavior parses opt_drop_behavior.
//
//	opt_drop_behavior: CASCADE | RESTRICT | /* EMPTY */
func (p *Parser) parseOptDropBehavior() int {
	switch p.cur.Type {
	case CASCADE:
		p.advance()
		return int(nodes.DROP_CASCADE)
	case RESTRICT:
		p.advance()
		return int(nodes.DROP_RESTRICT)
	default:
		return int(nodes.DROP_RESTRICT)
	}
}

// parseRoleSpec parses a RoleSpec.
//
//	RoleSpec: NonReservedWord | CURRENT_ROLE | CURRENT_USER | SESSION_USER
func (p *Parser) parseRoleSpec() (*nodes.RoleSpec, error) {
	loc := p.pos()
	var rs *nodes.RoleSpec
	switch p.cur.Type {
	case CURRENT_ROLE:
		p.advance()
		rs = &nodes.RoleSpec{Roletype: int(nodes.ROLESPEC_CURRENT_ROLE)}
	case CURRENT_USER:
		p.advance()
		rs = &nodes.RoleSpec{Roletype: int(nodes.ROLESPEC_CURRENT_USER)}
	case SESSION_USER:
		p.advance()
		rs = &nodes.RoleSpec{Roletype: int(nodes.ROLESPEC_SESSION_USER)}
	default:
		name, err := p.parseNonReservedWord()
		if err != nil {
			return nil, err
		}
		rs = &nodes.RoleSpec{
			Roletype: int(nodes.ROLESPEC_CSTRING),
			Rolename: name,
		}
	}
	rs.Loc = nodes.Loc{Start: loc, End: p.prev.End}
	return rs, nil
}

// parseRoleList parses role_list: RoleSpec [, RoleSpec ...]
func (p *Parser) parseRoleList() (*nodes.List, error) {
	rs, err := p.parseRoleSpec()
	if err != nil {
		return nil, err
	}
	items := []nodes.Node{rs}
	for p.cur.Type == ',' {
		if p.inCreateGroup && p.cursorAfterComma() {
			// r_CREATE_GROUP repeats its WITH clause after this comma, beside
			// the users the list may still name.
			p.addTokenCandidate(WITH)
		}
		if !isRedshiftRoleSpecStart(p.peekNext()) && !p.cursorAfterComma() {
			// The comma ends the list: r_CREATE_GROUP repeats its WITH clause
			// after a comma (CREATE GROUP g WITH USER u, WITH USER v), and WITH
			// begins no RoleSpec.
			break
		}
		p.advance()
		rs, err = p.parseRoleSpec()
		if err != nil {
			return nil, err
		}
		items = append(items, rs)
	}
	return &nodes.List{Items: items}, nil
}

// parseSignedIconst parses SignedIconst: Iconst | '+' Iconst | '-' Iconst
func (p *Parser) parseSignedIconst() int64 {
	neg := false
	if p.cur.Type == '+' {
		p.advance()
	} else if p.cur.Type == '-' {
		p.advance()
		neg = true
	}
	val := p.cur.Ival
	p.advance()
	if neg {
		return -val
	}
	return val
}

// parseSetStatisticsValue parses SET STATISTICS' number.
func (p *Parser) parseSetStatisticsValue() (nodes.Node, error) {
	// SignedIconst: Iconst | '+' Iconst | '-' Iconst
	sign := p.cur.Type
	if sign == '+' || sign == '-' {
		p.advance()
	}
	num, err := p.expect(ICONST)
	if err != nil {
		return nil, err
	}
	if sign == '-' {
		return makeIntConst(-num.Ival), nil
	}
	return makeIntConst(num.Ival), nil
}

// expectNotExists consumes NOT EXISTS, the rest of IF NOT EXISTS after IF.
func (p *Parser) expectNotExists() error {
	if _, err := p.expect(NOT); err != nil {
		return err
	}
	_, err := p.expect(EXISTS)
	return err
}
