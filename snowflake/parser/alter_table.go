package parser

import "github.com/bytebase/omni/snowflake/ast"

// ---------------------------------------------------------------------------
// ALTER of a table or a view
// ---------------------------------------------------------------------------
//
// The server reads every ALTER of a table or a view as one action on one object,
// and differs by the kind of the object only in which actions it takes. The pages
// list more than one action in places, and the server refuses them.
//
//	https://docs.snowflake.com/en/sql-reference/sql/alter-table
//	https://docs.snowflake.com/en/sql-reference/sql/alter-iceberg-table
//	https://docs.snowflake.com/en/sql-reference/sql/alter-dynamic-table
//	https://docs.snowflake.com/en/sql-reference/sql/alter-external-table
//	https://docs.snowflake.com/en/sql-reference/sql/alter-view
//	https://docs.snowflake.com/en/sql-reference/sql/alter-materialized-view

// tableAction is a set of the actions an ALTER of a kind of table or view takes.
type tableAction uint64

const (
	actionRename           tableAction = 1 << iota // RENAME TO
	actionSwap                                     // SWAP WITH
	actionSuspend                                  // SUSPEND, RESUME
	actionCluster                                  // CLUSTER BY, DROP CLUSTERING KEY, SUSPEND / RESUME RECLUSTER
	actionRecluster                                // RECLUSTER
	actionUnset                                    // UNSET <property>; every kind takes SET <property> = <value>
	actionTag                                      // SET / UNSET TAG
	actionContact                                  // SET / UNSET CONTACT
	actionProject                                  // UNSET DCM PROJECT
	actionSecure                                   // SET / UNSET SECURE
	actionRowAccess                                // ADD / DROP ROW ACCESS POLICY
	actionAggregation                              // SET / UNSET AGGREGATION POLICY
	actionJoin                                     // SET / UNSET JOIN POLICY
	actionLifecycle                                // ADD / DROP STORAGE LIFECYCLE POLICY
	actionSearch                                   // ADD / DROP / SUSPEND / RESUME SEARCH OPTIMIZATION
	actionDataMetric                               // ADD / DROP / MODIFY DATA METRIC FUNCTION
	actionRefresh                                  // REFRESH
	actionRefreshPath                              // REFRESH '<path>'
	actionRefreshSession                           // REFRESH COPY SESSION
	actionAddFiles                                 // ADD FILES
	actionExternal                                 // REMOVE FILES, ADD / DROP PARTITION
	actionAddColumn                                // ADD [ COLUMN ], ADD INDEX
	actionDropColumn                               // DROP [ COLUMN ], RENAME COLUMN
	actionConstraint                               // ADD / DROP / ALTER of a constraint
	actionRenameConstraint                         // RENAME CONSTRAINT
	actionColumnChange                             // ALTER [ COLUMN ] of a type, a default or NOT NULL
	actionColumnMasking                            // ALTER [ COLUMN ] of a comment or a masking policy
	actionColumnProjection                         // ALTER [ COLUMN ] of a projection policy
	actionColumnTag                                // ALTER [ COLUMN ] of tags
	actionDynamic                                  // SET / UNSET EXECUTE AS USER and { IMMUTABLE | FROZEN } WHERE
	actionIceberg                                  // CONVERT, OPTIMIZE, PARTITION BY, VERSION_TAG and UPGRADE

	actionsColumn = actionColumnMasking | actionColumnProjection | actionColumnTag

	actionsTable = actionRename | actionSwap | actionCluster | actionRecluster | actionUnset | actionTag | actionContact |
		actionProject | actionRowAccess | actionAggregation | actionJoin | actionLifecycle | actionSearch | actionDataMetric |
		actionAddColumn | actionDropColumn | actionConstraint | actionRenameConstraint | actionColumnChange | actionsColumn
	actionsIcebergTable = actionsTable&^(actionRecluster|actionProject) | actionRefresh | actionRefreshPath | actionAddFiles | actionIceberg
	actionsDynamicTable = actionRename | actionSwap | actionSuspend | actionCluster | actionUnset | actionTag | actionProject |
		actionRowAccess | actionAggregation | actionLifecycle | actionSearch | actionDataMetric | actionRefresh | actionRefreshSession |
		actionConstraint | actionRenameConstraint | actionsColumn | actionDynamic
	actionsExternalTable    = actionRename | actionUnset | actionRefresh | actionRefreshPath | actionAddFiles | actionExternal
	actionsEventTable       = tableAction(0)
	actionsInteractiveTable = actionSuspend | actionUnset | actionTag | actionLifecycle | actionRefresh | actionAddColumn |
		actionColumnChange | actionColumnMasking
	actionsView = actionRename | actionUnset | actionTag | actionContact | actionProject | actionSecure | actionRowAccess |
		actionAggregation | actionJoin | actionDataMetric | actionConstraint | actionsColumn
	actionsMaterializedView = actionRename | actionSuspend | actionCluster | actionRecluster | actionUnset | actionSecure
)

// startsAlterTable reports whether cur begins [ ICEBERG | EVENT | INTERACTIVE ]
// TABLE.
func (p *Parser) startsAlterTable() bool {
	return p.curIs(kwTABLE) || p.atWords("ICEBERG", "TABLE") || p.atWords("EVENT", "TABLE") || p.atWords("INTERACTIVE", "TABLE")
}

// parseAlterTableStmt parses what startsAlterTable reported, after ALTER.
func (p *Parser) parseAlterTableStmt() (ast.Node, error) {
	stmt := &ast.AlterTableStmt{Loc: ast.Loc{Start: p.cur.Loc.Start}}
	allowed := actionsTable
	switch {
	case p.acceptWords("ICEBERG"):
		stmt.Iceberg, allowed = true, actionsIcebergTable
	case p.acceptWords("EVENT"):
		stmt.Event, allowed = true, actionsEventTable
	case p.acceptWords("INTERACTIVE"):
		stmt.Interactive, allowed = true, actionsInteractiveTable
	}
	p.advance() // consume TABLE
	var err error
	if stmt.Name, err = p.parseAlteredName(&stmt.IfExists); err != nil {
		return nil, err
	}
	if stmt.Actions, err = p.parseTableAction(allowed); err != nil {
		return nil, err
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// parseAlterDynamicTableStmt parses ALTER DYNAMIC TABLE, whose REFRESH takes a
// list of tables. cur is DYNAMIC.
func (p *Parser) parseAlterDynamicTableStmt() (ast.Node, error) {
	stmt := &ast.AlterDynamicTableStmt{Loc: ast.Loc{Start: p.cur.Loc.Start}}
	err := p.expectWords("DYNAMIC", "TABLE")
	if err != nil {
		return nil, err
	}
	if stmt.Name, err = p.parseAlteredName(&stmt.IfExists); err != nil {
		return nil, err
	}
	allowed := actionsDynamicTable
	for p.curIs(',') {
		p.advance() // consume ','
		name, err := p.parseObjectName()
		if err != nil {
			return nil, err
		}
		stmt.MoreNames = append(stmt.MoreNames, name)
		allowed = actionRefresh | actionRefreshSession
		if !p.curIs(',') && !p.curIs(kwREFRESH) {
			return nil, p.syntaxErrorAtCur()
		}
	}
	if stmt.Actions, err = p.parseTableAction(allowed); err != nil {
		return nil, err
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// parseAlterExternalTableStmt parses ALTER EXTERNAL TABLE. cur is EXTERNAL.
func (p *Parser) parseAlterExternalTableStmt() (ast.Node, error) {
	stmt := &ast.AlterExternalTableStmt{Loc: ast.Loc{Start: p.cur.Loc.Start}}
	err := p.expectWords("EXTERNAL", "TABLE")
	if err != nil {
		return nil, err
	}
	if stmt.Name, err = p.parseAlteredName(&stmt.IfExists); err != nil {
		return nil, err
	}
	if stmt.Actions, err = p.parseTableAction(actionsExternalTable); err != nil {
		return nil, err
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// parseAlterViewStmt parses ALTER VIEW. cur is VIEW.
func (p *Parser) parseAlterViewStmt() (ast.Node, error) {
	stmt := &ast.AlterViewStmt{Loc: ast.Loc{Start: p.advance().Loc.Start}}
	var err error
	if stmt.Name, err = p.parseAlteredName(&stmt.IfExists); err != nil {
		return nil, err
	}
	if stmt.Actions, err = p.parseTableAction(actionsView); err != nil {
		return nil, err
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// parseAlterMaterializedViewStmt parses ALTER MATERIALIZED VIEW. cur is
// MATERIALIZED.
func (p *Parser) parseAlterMaterializedViewStmt() (ast.Node, error) {
	stmt := &ast.AlterMaterializedViewStmt{Loc: ast.Loc{Start: p.cur.Loc.Start}}
	err := p.expectWords("MATERIALIZED", "VIEW")
	if err != nil {
		return nil, err
	}
	if stmt.Name, err = p.parseAlteredName(&stmt.IfExists); err != nil {
		return nil, err
	}
	if stmt.Actions, err = p.parseTableAction(actionsMaterializedView); err != nil {
		return nil, err
	}
	stmt.Loc.End = p.prev.Loc.End
	return stmt, nil
}

// parseAlteredName reads [ IF EXISTS ] <name>.
func (p *Parser) parseAlteredName(ifExists *bool) (*ast.ObjectName, error) {
	if err := p.parseIfExists(ifExists); err != nil {
		return nil, err
	}
	return p.parseObjectName()
}

// parseTableAction reads the one action of an ALTER, of those allowed. The
// policies or tags of several columns, and a row access policy dropped for
// another, come back as an action each.
func (p *Parser) parseTableAction(allowed tableAction) ([]*ast.AlterTableAction, error) {
	a := &ast.AlterTableAction{Loc: ast.Loc{Start: p.cur.Loc.Start}}
	var err error
	switch {
	case p.curIs(kwALTER), p.curWord("MODIFY"):
		return p.parseAlterAction(allowed)
	case p.curIs(kwDROP):
		return p.parseDropAction(allowed)
	case p.curIs(kwADD):
		err = p.parseAddAction(a, allowed)
	case p.curIs(kwSET):
		err = p.parseSetAction(a, allowed)
	case allowed&actionUnset != 0 && p.curIs(kwUNSET):
		err = p.parseUnsetAction(a, allowed)
	case p.curWord("RENAME"):
		err = p.parseRenameAction(a, allowed)
	case p.curWord("SUSPEND"), p.curWord("RESUME"):
		err = p.parseSuspendAction(a, allowed)
	case allowed&actionSwap != 0 && p.acceptWords("SWAP", "WITH"):
		a.Kind = ast.AlterTableSwapWith
		a.NewName, err = p.parseObjectName()
	case allowed&actionCluster != 0 && p.atWords("CLUSTER", "BY"):
		a.Kind = ast.AlterTableClusterBy
		err = p.parseClusterByInto(&a.ClusterBy, &a.Linear)
	case allowed&actionRecluster != 0 && p.acceptWords("RECLUSTER"):
		a.Kind = ast.AlterTableRecluster
		if a.Options, err = p.parseProperties(); err != nil {
			return nil, err
		}
		if _, ok := p.match(kwWHERE); ok {
			a.Where, err = p.parseExpr()
		}
	case allowed&actionRefresh != 0 && p.acceptWords("REFRESH"):
		a.Kind = ast.AlterTableRefresh
		if allowed&actionRefreshPath != 0 && p.curIs(tokString) {
			path := p.advance().Str
			a.RefreshPath = &path
		} else if allowed&actionRefreshSession != 0 {
			a.CopySession = p.acceptWords("COPY", "SESSION")
		}
	case allowed&actionExternal != 0 && p.acceptWords("REMOVE", "FILES"):
		a.Kind = ast.AlterTableRemoveFiles
		a.Files, err = p.parseFilesList()
	case allowed&actionIceberg != 0:
		err = p.parseIcebergAction(a)
	default:
		return nil, p.syntaxErrorAtCur()
	}
	if err != nil {
		return nil, err
	}
	a.Loc.End = p.prev.Loc.End
	return []*ast.AlterTableAction{a}, nil
}

// parseRenameAction reads what an ALTER renames. cur is RENAME.
func (p *Parser) parseRenameAction(a *ast.AlterTableAction, allowed tableAction) error {
	p.advance() // consume RENAME
	var err error
	switch {
	case allowed&actionRename != 0 && p.acceptWords("TO"):
		a.Kind = ast.AlterTableRename
		a.NewName, err = p.parseObjectName()
	case allowed&actionDropColumn != 0 && p.acceptWords("COLUMN"):
		a.Kind = ast.AlterTableRenameColumn
		a.OldName, a.NewColName, err = p.parseRenamed(a)
	case allowed&actionRenameConstraint != 0 && p.acceptWords("CONSTRAINT"):
		a.Kind = ast.AlterTableRenameConstraint
		a.ConstraintName, a.NewConstraintName, err = p.parseRenamed(a)
	default:
		return p.syntaxErrorAtCur()
	}
	return err
}

// parseRenamed reads [ IF EXISTS ] <old> TO <new>.
func (p *Parser) parseRenamed(a *ast.AlterTableAction) (from, to ast.Ident, err error) {
	if err = p.parseIfExists(&a.IfExists); err != nil {
		return from, to, err
	}
	if from, err = p.parseIdent(); err != nil {
		return from, to, err
	}
	if _, err = p.expect(kwTO); err != nil {
		return from, to, err
	}
	to, err = p.parseIdent()
	return from, to, err
}

// parseSuspendAction reads { SUSPEND | RESUME } [ RECLUSTER | SEARCH OPTIMIZATION ].
func (p *Parser) parseSuspendAction(a *ast.AlterTableAction, allowed tableAction) error {
	suspend := p.acceptWords("SUSPEND")
	if !suspend {
		p.advance() // consume RESUME
	}
	kind := func(whenSuspend, whenResume ast.AlterTableActionKind) ast.AlterTableActionKind {
		if suspend {
			return whenSuspend
		}
		return whenResume
	}
	switch {
	case allowed&actionCluster != 0 && p.acceptWords("RECLUSTER"):
		a.Kind = kind(ast.AlterTableSuspendRecluster, ast.AlterTableResumeRecluster)
	case allowed&actionSearch != 0 && p.acceptWords("SEARCH", "OPTIMIZATION"):
		a.Kind = kind(ast.AlterTableSuspendSearchOpt, ast.AlterTableResumeSearchOpt)
	case allowed&actionSuspend != 0:
		a.Kind = kind(ast.AlterTableSuspend, ast.AlterTableResume)
	default:
		return p.syntaxErrorAtCur()
	}
	return nil
}

// ---------------------------------------------------------------------------
// SET and UNSET
// ---------------------------------------------------------------------------

// parseSetAction reads what follows SET: properties, or one of the few things
// with words of its own. cur is SET.
func (p *Parser) parseSetAction(a *ast.AlterTableAction, allowed tableAction) error {
	p.advance() // consume SET
	var err error
	switch {
	case p.startsProperty():
		// TAG = 1 and the like set a property of that name.
		a.Kind = ast.AlterTableSet
		a.Options, err = p.parseSetProperties()
	case allowed&actionTag != 0 && p.startsTag():
		a.Kind = ast.AlterTableSetTag
		a.Tags, err = p.parseSetTags()
	case allowed&actionContact != 0 && p.startsContact():
		a.Kind = ast.AlterTableSet
		var contact *ast.CopyOption
		contact, err = p.parseSetContacts()
		a.Options = []*ast.CopyOption{contact}
	case allowed&actionSecure != 0 && p.acceptWords("SECURE"):
		a.Kind = ast.AlterTableSetSecure
	case allowed&actionAggregation != 0 && p.acceptWords("AGGREGATION"):
		a.Kind = ast.AlterTableSetAggregationPolicy
		if a.PolicyName, err = p.parsePolicyName(); err != nil {
			return err
		}
		if p.acceptWords("ENTITY", "KEY") {
			if a.PolicyKeys, err = p.parseIdentListInParens(); err != nil {
				return err
			}
		}
		a.PolicyForce = p.acceptWords("FORCE")
	case allowed&actionJoin != 0 && p.acceptWords("JOIN"):
		a.Kind = ast.AlterTableSetJoinPolicy
		if a.PolicyName, err = p.parsePolicyName(); err != nil {
			return err
		}
		a.PolicyForce = p.acceptWords("FORCE")
		if p.acceptWords("ALLOWED", "JOIN", "KEYS") {
			a.PolicyKeys, err = p.parseIdentListInParens()
		}
	case allowed&actionDynamic != 0 && p.atWords("EXECUTE", "AS"):
		a.Kind = ast.AlterTableSetExecuteAsUser
		a.ExecuteAs, err = p.parseExecuteAsUser()
	case allowed&actionDynamic != 0 && p.startsImmutableWhere():
		a.Kind = ast.AlterTableSetImmutableWhere
		_, a.Where, err = p.parseImmutableWhere()
	default:
		return p.syntaxErrorAtCur()
	}
	return err
}

// parseUnsetAction reads what follows UNSET: names of properties, or one of the
// few things with words of its own. cur is UNSET.
func (p *Parser) parseUnsetAction(a *ast.AlterTableAction, allowed tableAction) error {
	p.advance() // consume UNSET
	var err error
	switch {
	case allowed&actionTag != 0 && p.startsTag():
		a.Kind = ast.AlterTableUnsetTag
		a.UnsetTags, err = p.parseUnsetTags()
	case allowed&actionContact != 0 && p.startsContact():
		a.Kind = ast.AlterTableUnset
		a.UnsetProps, err = p.parseUnsetContacts()
	case allowed&actionProject != 0 && p.acceptWords("DCM", "PROJECT"):
		a.Kind = ast.AlterTableUnset
		a.UnsetProps = []string{"DCM PROJECT"}
	case allowed&actionSecure != 0 && p.acceptWords("SECURE"):
		a.Kind = ast.AlterTableUnsetSecure
	case allowed&actionAggregation != 0 && p.acceptWords("AGGREGATION", "POLICY"):
		a.Kind = ast.AlterTableUnsetAggregationPolicy
	case allowed&actionJoin != 0 && p.acceptWords("JOIN", "POLICY"):
		a.Kind = ast.AlterTableUnsetJoinPolicy
	case allowed&actionDynamic != 0 && p.acceptWords("EXECUTE", "AS", "USER"):
		a.Kind = ast.AlterTableUnsetExecuteAsUser
	case allowed&actionDynamic != 0 && p.startsImmutableWhere():
		p.advance() // consume IMMUTABLE or FROZEN
		p.advance() // consume WHERE
		a.Kind = ast.AlterTableUnsetImmutableWhere
	default:
		a.Kind = ast.AlterTableUnset
		a.UnsetProps, err = p.parseUnsetProperties()
	}
	return err
}

// ---------------------------------------------------------------------------
// ADD and DROP
// ---------------------------------------------------------------------------

// parseAddAction reads what an ALTER adds. The words that name what is added are
// also names of columns, so they count only with what follows them. cur is ADD.
func (p *Parser) parseAddAction(a *ast.AlterTableAction, allowed tableAction) error {
	p.advance() // consume ADD
	var err error
	switch {
	case allowed&actionRowAccess != 0 && p.atWords("ROW", "ACCESS"):
		a.Kind = ast.AlterTableAddRowAccessPolicy
		return p.parseAddedRowAccessPolicy(a)
	case allowed&actionLifecycle != 0 && p.acceptWords("STORAGE", "LIFECYCLE"):
		a.Kind = ast.AlterTableAddStorageLifecyclePolicy
		if a.PolicyName, err = p.parsePolicyName(); err != nil {
			return err
		}
		if _, err = p.expect(kwON); err != nil {
			return err
		}
		a.PolicyCols, err = p.parseIdentListInParens()
		return err
	case allowed&actionSearch != 0 && p.acceptWords("SEARCH", "OPTIMIZATION"):
		a.Kind = ast.AlterTableAddSearchOpt
		a.SearchOptOn, err = p.parseSearchOptTargets()
		return err
	case allowed&actionDataMetric != 0 && p.atWords("DATA", "METRIC"):
		a.Kind = ast.AlterTableDataMetric
		a.DataMetric, err = p.parseDataMetricAction(ast.DataMetricAdd)
		return err
	case allowed&actionAddFiles != 0 && p.curWord("FILES") && p.nextIs('('):
		p.advance() // consume FILES
		a.Kind = ast.AlterTableAddFiles
		a.Files, err = p.parseFilesList()
		return err
	case allowed&actionExternal != 0 && p.acceptWords("PARTITION"):
		a.Kind = ast.AlterTableAddPartition
		return p.parseAddPartition(a)
	case allowed&actionIceberg != 0 && p.acceptWords("PARTITION", "BY"):
		a.Kind = ast.AlterTableAddPartitionBy
		a.Partition, err = p.parseParenCondition()
		return err
	case allowed&actionConstraint != 0 && p.startsConstraint():
		a.Kind = ast.AlterTableAddConstraint
		a.Constraint, err = p.parseOutOfLineConstraint()
		return err
	case allowed&actionAddColumn == 0:
		return p.syntaxErrorAtCur()
	}
	if a.Index, err = p.tryParseTableIndex(false); err != nil {
		return err
	}
	if a.Index != nil {
		a.Kind = ast.AlterTableAddIndex
		return nil
	}
	a.Kind = ast.AlterTableAddColumn
	_, paren := p.match('(')
	for {
		p.match(kwCOLUMN)
		if err := p.parseIfNotExists(&a.IfNotExists); err != nil {
			return err
		}
		col, err := p.parseColumnDef(columnOfTable)
		if err != nil {
			return err
		}
		a.Columns = append(a.Columns, col)
		if _, ok := p.match(','); !ok {
			break
		}
	}
	if paren {
		if _, err := p.expect(')'); err != nil {
			return err
		}
	}
	return needTypes(a.Columns)
}

// startsConstraint reports whether cur begins a constraint rather than a column
// named PRIMARY or FOREIGN.
func (p *Parser) startsConstraint() bool {
	return p.curIs(kwCONSTRAINT) || p.curIs(kwUNIQUE) || p.curIs(kwCHECK) || p.atWords("PRIMARY", "KEY") || p.atWords("FOREIGN", "KEY")
}

// parseAddedRowAccessPolicy reads ROW ACCESS POLICY <name> ON ( ... ) into a.
func (p *Parser) parseAddedRowAccessPolicy(a *ast.AlterTableAction) error {
	policy, err := p.parseRowAccessPolicyClause()
	if err != nil {
		return err
	}
	a.PolicyName, a.PolicyCols = policy.PolicyName, policy.Columns
	return nil
}

// parseAddPartition reads ( <col> = <value> [ , ... ] ) LOCATION { '<path>' | @<stage> }.
func (p *Parser) parseAddPartition(a *ast.AlterTableAction) error {
	if _, err := p.expect('('); err != nil {
		return err
	}
	for {
		if !p.startsProperty() {
			return p.syntaxErrorAtCur()
		}
		value, err := p.parseProperty()
		if err != nil {
			return err
		}
		a.Partitions = append(a.Partitions, value)
		if _, ok := p.match(','); !ok {
			break
		}
	}
	if _, err := p.expect(')'); err != nil {
		return err
	}
	return p.parsePartitionLocation(a)
}

// parsePartitionLocation reads LOCATION { '<path>' | @<stage> }.
func (p *Parser) parsePartitionLocation(a *ast.AlterTableAction) error {
	if err := p.expectWords("LOCATION"); err != nil {
		return err
	}
	var err error
	if p.curIs(tokString) {
		path := p.advance()
		a.Location = &ast.StageLocation{Kind: ast.StageExternal, Raw: path.Str, Loc: path.Loc}
	} else {
		a.Location, err = p.parseStageRef()
	}
	return err
}

// parseFilesList reads ( '<file>' [ , ... ] ).
func (p *Parser) parseFilesList() ([]*ast.Literal, error) {
	if _, err := p.expect('('); err != nil {
		return nil, err
	}
	var files []*ast.Literal
	for {
		tok, err := p.expect(tokString)
		if err != nil {
			return nil, err
		}
		files = append(files, &ast.Literal{Kind: ast.LitString, Value: tok.Str, Loc: tok.Loc})
		if _, ok := p.match(','); !ok {
			break
		}
	}
	_, err := p.expect(')')
	return files, err
}

// parseSearchOptTargets reads the optional ON <expr> [ , ... ] of a search
// optimization. A page writes a method and its columns, EQUALITY(c); the server
// takes any expressions.
func (p *Parser) parseSearchOptTargets() ([]ast.Node, error) {
	if _, ok := p.match(kwON); !ok {
		return nil, nil
	}
	if p.curIs('*') {
		return nil, p.syntaxErrorAtCur()
	}
	return p.parseExprList()
}

// parseDropAction reads what an ALTER drops, whose words are names of columns too
// (parseAddAction). cur is DROP.
func (p *Parser) parseDropAction(allowed tableAction) ([]*ast.AlterTableAction, error) {
	a := &ast.AlterTableAction{Loc: ast.Loc{Start: p.advance().Loc.Start}}
	actions := []*ast.AlterTableAction{a}
	var err error
	switch {
	case allowed&actionRowAccess != 0 && p.acceptWords("ROW", "ACCESS"):
		a.Kind = ast.AlterTableDropRowAccessPolicy
		if a.PolicyName, err = p.parsePolicyName(); err != nil {
			return nil, err
		}
		a.Loc.End = p.prev.Loc.End
		if _, ok := p.match(','); ok {
			add := &ast.AlterTableAction{Kind: ast.AlterTableAddRowAccessPolicy, Loc: ast.Loc{Start: p.cur.Loc.Start}}
			if _, err := p.expect(kwADD); err != nil {
				return nil, err
			}
			if err := p.parseAddedRowAccessPolicy(add); err != nil {
				return nil, err
			}
			add.Loc.End = p.prev.Loc.End
			actions = append(actions, add)
		}
		return actions, nil
	case allowed&actionRowAccess != 0 && p.acceptWords("ALL", "ROW", "ACCESS", "POLICIES"):
		a.Kind = ast.AlterTableDropAllRowAccessPolicies
	case allowed&actionLifecycle != 0 && p.acceptWords("STORAGE", "LIFECYCLE", "POLICY"):
		a.Kind = ast.AlterTableDropStorageLifecyclePolicy
	case allowed&actionSearch != 0 && p.acceptWords("SEARCH", "OPTIMIZATION"):
		a.Kind = ast.AlterTableDropSearchOpt
		a.SearchOptOn, err = p.parseSearchOptTargets()
	case allowed&actionDataMetric != 0 && p.atWords("DATA", "METRIC"):
		a.Kind = ast.AlterTableDataMetric
		a.DataMetric, err = p.parseDataMetricAction(ast.DataMetricDrop)
	case allowed&actionCluster != 0 && p.acceptWords("CLUSTERING", "KEY"):
		a.Kind = ast.AlterTableDropClusterKey
	case allowed&actionExternal != 0 && p.acceptWords("PARTITION"):
		a.Kind = ast.AlterTableDropPartition
		err = p.parsePartitionLocation(a)
	case allowed&actionIceberg != 0 && p.acceptWords("PARTITION", "BY"):
		a.Kind = ast.AlterTableDropPartitionBy
		a.Partition, err = p.parseParenCondition()
	case allowed&actionIceberg != 0 && p.startsDropVersionTag():
		p.advance() // consume VERSION_TAG
		a.Kind = ast.AlterTableDropVersionTag
		if err = p.parseIfExists(&a.IfExists); err == nil {
			a.VersionTag, err = p.parseIdent()
		}
	case allowed&actionConstraint != 0 && p.startsConstraint():
		a.Kind = ast.AlterTableDropConstraint
		switch {
		case p.acceptWords("PRIMARY", "KEY"):
			a.IsPrimaryKey = true
		case p.acceptWords("UNIQUE"):
			a.DropUnique = true
			a.ConstraintCols, err = p.parseIdentListInParens()
		case p.acceptWords("FOREIGN", "KEY"):
			a.DropForeignKey = true
			a.ConstraintCols, err = p.parseIdentListInParens()
		case p.acceptWords("CONSTRAINT"):
			a.ConstraintName, err = p.parseIdent()
		default:
			return nil, p.syntaxErrorAtCur()
		}
		p.parseCascade(a)
	case allowed&actionDropColumn != 0:
		a.Kind = ast.AlterTableDropColumn
		err = p.parseDroppedColumns(a)
		p.parseCascade(a)
	default:
		return nil, p.syntaxErrorAtCur()
	}
	if err != nil {
		return nil, err
	}
	a.Loc.End = p.prev.Loc.End
	return actions, nil
}

// parseDroppedColumns reads [ COLUMN ] [ IF EXISTS ] <col> [ , ... ], all of which
// parentheses may enclose.
func (p *Parser) parseDroppedColumns(a *ast.AlterTableAction) error {
	_, paren := p.match('(')
	for {
		p.match(kwCOLUMN)
		if err := p.parseIfExists(&a.IfExists); err != nil {
			return err
		}
		col, err := p.parseColumnName()
		if err != nil {
			return err
		}
		a.DropColumnNames = append(a.DropColumnNames, col)
		if _, ok := p.match(','); !ok {
			break
		}
	}
	if paren {
		_, err := p.expect(')')
		return err
	}
	return nil
}

// parseCascade reads [ CASCADE | RESTRICT ].
func (p *Parser) parseCascade(a *ast.AlterTableAction) {
	if a.Cascade = p.acceptWords("CASCADE"); !a.Cascade {
		a.Restrict = p.acceptWords("RESTRICT")
	}
}

// ---------------------------------------------------------------------------
// ALTER and MODIFY
// ---------------------------------------------------------------------------

// parseAlterAction reads { ALTER | MODIFY } of a constraint or of columns. cur is
// the verb.
func (p *Parser) parseAlterAction(allowed tableAction) ([]*ast.AlterTableAction, error) {
	a := &ast.AlterTableAction{Loc: ast.Loc{Start: p.cur.Loc.Start}}
	metric := allowed&actionDataMetric != 0 && p.atWords("MODIFY", "DATA", "METRIC")
	versionTag := allowed&actionIceberg != 0 && p.startsAlterVersionTag()
	p.advance() // consume ALTER or MODIFY
	var err error
	switch {
	case metric:
		a.Kind = ast.AlterTableDataMetric
		a.DataMetric, err = p.parseDataMetricAction(ast.DataMetricModify)
	case versionTag:
		a.Kind = ast.AlterTableAlterVersionTag
		err = p.parseAlterVersionTag(a)
	case allowed&actionConstraint != 0 && p.startsConstraint():
		err = p.parseAlterConstraint(a)
	case allowed&(actionColumnChange|actionsColumn) != 0:
		return p.parseColumnChanges(a.Loc.Start, allowed)
	default:
		return nil, p.syntaxErrorAtCur()
	}
	if err != nil {
		return nil, err
	}
	a.Loc.End = p.prev.Loc.End
	return []*ast.AlterTableAction{a}, nil
}

// parseAlterConstraint reads which constraint changes, and one or more of its
// properties:
//
//	{ CONSTRAINT <name> | PRIMARY KEY | UNIQUE ( <cols> ) | FOREIGN KEY ( <cols> ) } <property> ...
//	<property> ::= [ NOT ] ENFORCED | { ENABLE | DISABLE } [ VALIDATE | NOVALIDATE ] | RELY | NORELY | COMMENT '<string>'
func (p *Parser) parseAlterConstraint(a *ast.AlterTableAction) error {
	a.Kind = ast.AlterTableAlterConstraint
	var err error
	switch {
	case p.acceptWords("CONSTRAINT"):
		a.ConstraintName, err = p.parseIdent()
	case p.acceptWords("PRIMARY", "KEY"):
		a.ConstraintTarget = "PRIMARY KEY"
	case p.acceptWords("UNIQUE"):
		a.ConstraintTarget = "UNIQUE"
		a.ConstraintCols, err = p.parseIdentListInParens()
	case p.acceptWords("FOREIGN", "KEY"):
		a.ConstraintTarget = "FOREIGN KEY"
		a.ConstraintCols, err = p.parseIdentListInParens()
	default:
		return p.syntaxErrorAtCur()
	}
	if err != nil {
		return err
	}
	start := p.cur.Loc.Start
	for {
		switch {
		case p.acceptWords("NOT", "ENFORCED"), p.acceptWords("ENFORCED"), p.acceptWords("RELY"), p.acceptWords("NORELY"):
		case p.acceptWords("ENABLE"), p.acceptWords("DISABLE"):
			if !p.acceptWords("VALIDATE") {
				p.acceptWords("NOVALIDATE")
			}
		case p.acceptWords("COMMENT"):
			if _, err := p.expect(tokString); err != nil {
				return err
			}
		case p.cur.Loc.Start == start:
			return p.syntaxErrorAtCur()
		default:
			a.ConstraintProps = p.srcSlice(start, p.prev.Loc.End)
			return nil
		}
	}
}

// parseColumnChanges reads what changes in one or more columns, which
// parentheses may enclose:
//
//	[ COLUMN ] <col> <change> [ , [ COLUMN ] <col> <change> ... ]
//
// One ALTER makes one sort of change: the types, defaults, constraints and
// comments of its columns, or their policies or tags of one kind.
func (p *Parser) parseColumnChanges(start int, allowed tableAction) ([]*ast.AlterTableAction, error) {
	_, paren := p.match('(')
	if paren {
		allowed &^= actionColumnProjection
	}
	var actions []*ast.AlterTableAction
	for {
		at := p.cur
		_, column := p.match(kwCOLUMN)
		col, err := p.parseColumnName()
		if err != nil {
			return nil, err
		}
		a := &ast.AlterTableAction{Loc: ast.Loc{Start: at.Loc.Start}}
		if len(actions) == 0 {
			a.Loc.Start = start
		}
		if err := p.parseColumnChange(a, col, column, allowed); err != nil {
			return nil, err
		}
		if len(actions) > 0 && actions[0].Kind != a.Kind {
			return nil, &ParseError{Position: at.Loc.Start, End: at.Loc.End, Message: "syntax error: one ALTER makes one sort of change to columns"}
		}
		if len(actions) > 0 && a.Kind == ast.AlterTableAlterColumn {
			actions[0].ColumnAlters = append(actions[0].ColumnAlters, a.ColumnAlters...)
		} else {
			actions = append(actions, a)
		}
		actions[len(actions)-1].Loc.End = p.prev.Loc.End
		if _, ok := p.match(','); !ok {
			break
		}
	}
	if paren {
		if _, err := p.expect(')'); err != nil {
			return nil, err
		}
		actions[len(actions)-1].Loc.End = p.prev.Loc.End
	}
	return actions, nil
}

// parseColumnChange reads what follows the column's name. column says that the
// word COLUMN came before it, which UNSET of a masking policy or a tag needs.
func (p *Parser) parseColumnChange(a *ast.AlterTableAction, col ast.Ident, column bool, allowed tableAction) error {
	a.Column = col
	var err error
	switch {
	case p.curIs(kwSET) && p.nextIs(kwMASKING):
		p.advance() // consume SET
		p.advance() // consume MASKING
		a.Kind = ast.AlterTableSetMaskingPolicy
		if a.PolicyName, err = p.parsePolicyName(); err != nil {
			return err
		}
		if _, ok := p.match(kwUSING); ok {
			if a.PolicyCols, err = p.parseIdentListInParens(); err != nil {
				return err
			}
		}
		a.PolicyForce = p.acceptWords("FORCE")
		return nil
	case column && p.acceptWords("UNSET", "MASKING", "POLICY"):
		a.Kind = ast.AlterTableUnsetMaskingPolicy
		return nil
	case allowed&actionColumnProjection != 0 && p.acceptWords("SET", "PROJECTION"):
		a.Kind = ast.AlterTableSetProjectionPolicy
		if a.PolicyName, err = p.parsePolicyName(); err != nil {
			return err
		}
		a.PolicyForce = p.acceptWords("FORCE")
		return nil
	case allowed&actionColumnProjection != 0 && p.acceptWords("UNSET", "PROJECTION", "POLICY"):
		a.Kind = ast.AlterTableUnsetProjectionPolicy
		return nil
	case allowed&actionColumnTag != 0 && p.curIs(kwSET) && p.nextIs(kwTAG):
		p.advance() // consume SET
		a.Kind = ast.AlterTableSetColumnTag
		a.Tags, err = p.parseSetTags()
		return err
	case column && allowed&actionColumnTag != 0 && p.curIs(kwUNSET) && p.nextIs(kwTAG):
		p.advance() // consume UNSET
		a.Kind = ast.AlterTableUnsetColumnTag
		a.UnsetTags, err = p.parseUnsetTags()
		return err
	}
	a.Kind, a.Column = ast.AlterTableAlterColumn, ast.Ident{}
	change := &ast.ColumnAlter{Column: col}
	a.ColumnAlters = []*ast.ColumnAlter{change}
	return p.parsePlainColumnChange(change, allowed)
}

// parsePlainColumnChange reads a change that is no policy's and no tag's:
//
//	COMMENT '<string>' | UNSET COMMENT
//	[ SET ] NOT NULL | DROP NOT NULL
//	[ SET ] [ WRITE ] DEFAULT <expr> | DROP [ WRITE ] DEFAULT
//	[ [ SET DATA ] TYPE ] <type> [ COLLATE '<collation>' ] [ RENAME FIELDS ]
func (p *Parser) parsePlainColumnChange(c *ast.ColumnAlter, allowed tableAction) error {
	switch {
	case p.curIs(kwCOMMENT) && p.nextIs(tokString):
		p.advance() // consume COMMENT
		comment := p.advance().Str
		c.Kind, c.Comment = ast.ColumnAlterSetComment, &comment
		return nil
	case p.acceptWords("UNSET", "COMMENT"):
		c.Kind = ast.ColumnAlterUnsetComment
		return nil
	case allowed&actionColumnChange == 0:
		return p.syntaxErrorAtCur()
	case p.acceptWords("DROP", "NOT", "NULL"):
		c.Kind = ast.ColumnAlterDropNotNull
		return nil
	case p.acceptWords("DROP", "DEFAULT"):
		c.Kind = ast.ColumnAlterDropDefault
		return nil
	case p.acceptWords("DROP", "WRITE", "DEFAULT"):
		c.Kind = ast.ColumnAlterDropWriteDefault
		return nil
	}
	_, set := p.match(kwSET)
	var err error
	switch {
	case p.acceptWords("NOT", "NULL"):
		c.Kind = ast.ColumnAlterSetNotNull
		return nil
	case p.acceptWords("DEFAULT"):
		c.Kind = ast.ColumnAlterSetDefault
		c.DefaultExpr, err = p.parseExpr()
		return err
	case p.acceptWords("WRITE", "DEFAULT"):
		c.Kind = ast.ColumnAlterSetWriteDefault
		c.DefaultExpr, err = p.parseExpr()
		return err
	case set:
		if err := p.expectWords("DATA", "TYPE"); err != nil {
			return err
		}
	default:
		p.acceptWords("TYPE")
	}
	c.Kind = ast.ColumnAlterSetDataType
	if c.DataType, err = p.parseDataType(); err != nil {
		return err
	}
	if _, ok := p.match(kwCOLLATE); ok {
		tok, err := p.expect(tokString)
		if err != nil {
			return err
		}
		c.Collate = tok.Str
	}
	c.RenameFields = p.acceptWords("RENAME", "FIELDS")
	return nil
}

// parseColumnName reads the name of a table's column. CONSTRAINT names one only
// in quotes.
func (p *Parser) parseColumnName() (ast.Ident, error) {
	if p.curIs(kwCONSTRAINT) {
		return ast.Ident{}, p.syntaxErrorAtCur()
	}
	return p.parseIdent()
}
