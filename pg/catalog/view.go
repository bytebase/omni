package catalog

import (
	"fmt"
	"strings"

	nodes "github.com/bytebase/omni/pg/ast"
)

// DefineView creates a new view in the catalog.
//
// pg: src/backend/commands/view.c — DefineView
func (c *Catalog) DefineView(stmt *nodes.ViewStmt) error {
	rv := stmt.View
	schemaName := ""
	viewName := ""
	if rv != nil {
		schemaName = rv.Schemaname
		viewName = rv.Relname
	}

	// Convert column aliases.
	columnNames := stringListItems(stmt.Aliases)

	selStmt, _ := stmt.Query.(*nodes.SelectStmt)

	// pg: src/backend/commands/view.c — DefineView (SELECT INTO check)
	if selStmt != nil && selStmt.IntoClause != nil {
		return &Error{
			Code:    CodeFeatureNotSupported,
			Message: "views must not contain SELECT INTO",
		}
	}

	schema, err := c.creationSchema(schemaName)
	if err != nil {
		return err
	}

	// Analyze the query — single pipeline.
	// pg: src/backend/commands/view.c — DefineView → DefineVirtualRelation
	// PG loops over Query.targetList calling exprType/exprTypmod/exprCollation.
	var analyzedQuery *Query
	if selStmt != nil {
		analyzedQuery, err = c.analyzeSelectStmtWithOptions(selStmt, AnalyzeOptions{DisallowParams: true})
		if err != nil {
			return err
		}
		// pg: src/backend/commands/view.c — DefineView (hasModifyingCTE check)
		if analyzedQuery.hasModifyingCTE() {
			return &Error{
				Code:    CodeFeatureNotSupported,
				Message: "views must not contain data-modifying statements in WITH",
			}
		}
	}

	// pg: src/backend/commands/view.c — DefineVirtualRelation
	// Extract column types from analyzed query target entries.
	var cols []*ResultColumn
	if analyzedQuery != nil {
		for _, te := range analyzedQuery.TargetList {
			if te.ResJunk {
				continue
			}
			cols = append(cols, &ResultColumn{
				Name:      te.ResName,
				TypeOID:   te.Expr.exprType(),
				TypeMod:   te.Expr.exprTypMod(),
				Collation: te.Expr.exprCollation(),
			})
		}
	}

	// Apply explicit column names if provided.
	if len(columnNames) > 0 {
		if len(columnNames) > len(cols) {
			return &Error{
				Code:    CodeSyntaxError,
				Message: fmt.Sprintf("CREATE VIEW specifies %d column names, but query produces %d columns", len(columnNames), len(cols)),
			}
		}
		for i, name := range columnNames {
			cols[i].Name = name
		}
	}

	var checkOption byte
	switch stmt.WithCheckOption {
	case 1: // LOCAL
		checkOption = 'l'
	case 2: // CASCADED
		checkOption = 'c'
	}
	// DefineView checks that the view is automatically updatable when any
	// of its options is named check_option, toast.check_option too; only
	// one of the main namespace is kept.
	// pg: src/backend/commands/view.c — DefineView
	checkUpdatable := checkOption != 0
	if stmt.Options != nil {
		for _, opt := range stmt.Options.Items {
			de, ok := opt.(*nodes.DefElem)
			if !ok || !strings.EqualFold(de.Defname, "check_option") {
				continue
			}
			checkUpdatable = true
			if checkOption != 0 || de.Defnamespace != "" {
				continue
			}
			switch strings.ToLower(defElemString(de)) {
			case "local":
				checkOption = 'l'
			case "cascaded":
				checkOption = 'c'
			}
		}
	}
	if checkUpdatable {
		if err := c.checkViewAutoUpdatable(analyzedQuery, true); err != nil {
			return err
		}
	}

	// UNLOGGED is refused once the query is analyzed and checked.
	// pg: src/backend/commands/view.c — DefineView (RELPERSISTENCE_UNLOGGED)
	if rv != nil && rv.Relpersistence == 'u' {
		return &Error{
			Code:    CodeSyntaxError,
			Message: "views cannot be unlogged because they do not have storage",
		}
	}

	// A UNION ALL column whose inputs' collations conflict has none, which
	// a view column of a collatable type cannot take.
	// pg: src/backend/commands/view.c — DefineVirtualRelation
	if analyzedQuery != nil {
		for i, te := range nonJunkTargetEntries(analyzedQuery.TargetList) {
			if i < len(cols) && c.lacksCollation(&queryLevels{query: analyzedQuery}, te.Expr) {
				return &Error{
					Code:    CodeIndeterminateCollation,
					Message: fmt.Sprintf("could not determine which collation to use for view column %q", cols[i].Name),
				}
			}
		}
	}

	// A view is temporary when TEMP is written, when it reads a temporary
	// relation, or when it is created in the temporary schema itself, named
	// or reached first on the search path.
	// pg: src/backend/catalog/namespace.c — RangeVarAdjustRelationPersistence
	isTempView := (rv != nil && rv.Relpersistence == 't') || queryReferencesTempRelation(c, analyzedQuery) ||
		(schemaName != "" && isTempSchemaName(schemaName)) || c.isTempSchema(schema)
	if isTempView {
		if schemaName != "" && !isTempSchemaName(schemaName) {
			return &Error{
				Code:    CodeInvalidTableDefinition,
				Message: "cannot create temporary relation in non-temporary schema",
			}
		}
		// An unqualified temporary view lives in pg_temp, apart from the
		// relations of the default schema (namespace.c
		// RangeVarGetCreationNamespace).
		if schemaName == "" {
			schema = c.ensureTempSchema()
		}
	}

	// A new view's storage parameters are validated in DefineRelation, before
	// heap_create_with_catalog finds the name taken or checks the columns. OR
	// REPLACE of an existing relation first refuses one that is not a view
	// and checks the columns, and validates the parameters only in the
	// AT_ReplaceRelOptions that follows: CREATE OR REPLACE VIEW a WITH (a) on
	// a table a is 42809, not 22023.
	// pg: src/backend/commands/view.c:111 (REL_17_12) — DefineVirtualRelation
	// pg: src/backend/commands/view.c:194 (REL_17_12) — DefineVirtualRelation
	_, held := relationNamespaceKind(schema, viewName)
	// OR REPLACE finds a relation PostgreSQL defines under the name in the
	// creation schema, and refuses one that is not a view.
	// pg: src/backend/commands/view.c — DefineVirtualRelation (relkind != RELKIND_VIEW)
	if stmt.Replace && !held {
		if sys := c.systemRelations().byName[[2]string{schema.Name, viewName}]; sys != nil && sys.RelKind != 'v' {
			return errWrongObjectType(viewName, "a view")
		}
	}
	replacing := stmt.Replace && held
	if !replacing {
		// pg: src/backend/commands/tablecmds.c — DefineRelation (pg_global)
		persistence := byte('p')
		if isTempView {
			persistence = 't'
		}
		if err := c.checkDefaultRelationTablespace(persistence); err != nil {
			return err
		}
		// DefineRelation takes WITH (oids = false) off a new view's
		// parameters and refuses oids = true; AT_ReplaceRelOptions does not.
		// pg: src/backend/commands/view.c:246 (REL_18_7) — DefineVirtualRelation
		// pg: src/backend/commands/tablecmds.c:947 (REL_18_7) — DefineRelation
		options, err := withoutOids(stmt.Options)
		if err != nil {
			return err
		}
		if err := c.validateRelOptions(options, 'v', ""); err != nil {
			return err
		}
	}

	// DefineRelation's MergeAttributes counts a new view's columns before it
	// looks for a name given twice.
	// pg: src/backend/commands/tablecmds.c — MergeAttributes (MaxHeapAttributeNumber)
	if !replacing && len(cols) > MaxHeapAttributeNumber {
		return &Error{Code: CodeTooManyColumns, Message: fmt.Sprintf("tables can have at most %d columns", MaxHeapAttributeNumber)}
	}

	// Build Column objects and check for duplicate column names before any view replacement mutation.
	columns := make([]*Column, len(cols))
	colByName := make(map[string]int, len(cols))
	for i, rc := range cols {
		if _, dup := colByName[rc.Name]; dup {
			return errDuplicateColumn(rc.Name)
		}
		colByName[rc.Name] = i

		typ := c.typeByOID[rc.TypeOID]
		coll := rc.Collation
		if coll == 0 {
			coll = c.typeCollation(rc.TypeOID)
		}
		col := &Column{
			AttNum:    int16(i + 1),
			Name:      rc.Name,
			TypeOID:   rc.TypeOID,
			TypeMod:   rc.TypeMod,
			IsLocal:   true,
			Collation: coll,
		}
		if typ != nil {
			col.Len = typ.Len
			col.ByVal = typ.ByVal
			col.Align = typ.Align
			col.Storage = typ.Storage
		}
		columns[i] = col
	}

	// A new view's columns are checked before heap_create_with_catalog
	// finds the name taken; such as a record, which SELECT ROW() yields, no
	// view column can have.
	// pg: src/backend/catalog/heap.c:1479 (REL_18_7) — heap_create_with_catalog
	if !replacing {
		if err := c.checkAttributeNamesTypes(columns, 'v', nil); err != nil {
			return err
		}
	}

	// Check for existing relation with the same name.
	if existing, exists := schema.Relations[viewName]; exists {
		if !stmt.Replace {
			return errDuplicateTable(viewName)
		}
		// OR REPLACE: must be a view.
		if existing.RelKind != 'v' {
			return errWrongObjectType(viewName, "a view")
		}
		// checkViewColumns: validate column compatibility before mutating view options.
		if err := c.checkViewColumns(cols, existing); err != nil {
			return err
		}
		// The columns it adds are added as ALTER TABLE adds a column, which
		// may not make the view's row type a member of itself.
		// pg: src/backend/commands/view.c:166 (REL_18_7) — DefineVirtualRelation
		// pg: src/backend/commands/tablecmds.c:7963 (REL_18_7) — ATExecAddColumn
		for _, col := range columns[len(existing.Columns):] {
			// pg: src/backend/commands/tablecmds.c — ATExecAddColumn (MaxHeapAttributeNumber)
			if int(col.AttNum) > MaxHeapAttributeNumber {
				return &Error{Code: CodeTooManyColumns, Message: fmt.Sprintf("tables can have at most %d columns", MaxHeapAttributeNumber)}
			}
			if err := c.checkAttributeType(col.Name, col.TypeOID, false, []uint32{existing.RowTypeOID}, false); err != nil {
				return err
			}
		}
		if err := c.validateRelOptions(stmt.Options, 'v', ""); err != nil {
			return err
		}
		// pg: src/backend/rewrite/rewriteDefine.c — InsertRule (recordDependencyOnExpr)
		if err := c.checkQueryReferences(analyzedQuery); err != nil {
			return err
		}
		if err := c.replaceView(schema, existing, cols, analyzedQuery); err != nil {
			return err
		}
		if isTempView {
			existing.Persistence = 't'
		}
		existing.CheckOption = checkOption
		// CREATE OR REPLACE VIEW replaces the view's options outright.
		existing.SecurityBarrier, existing.SecurityInvoker = viewSecurityOptions(stmt.Options, false, false)
		return nil
	}

	// An index or sequence holds the name in the relation namespace.
	if held {
		if stmt.Replace {
			return errWrongObjectType(viewName, "a view")
		}
		return errDuplicateTable(viewName)
	}

	// A type of the same name conflicts with the row type (42710), unless it
	// is an array type its element made, which moves out of the way, or a
	// shell, which the row type fills.
	// pg: src/backend/catalog/heap.c — heap_create_with_catalog (moveArrayTypeName)
	shell, err := c.claimTypeName(schema.OID, viewName)
	if err != nil {
		return err
	}
	// pg: src/backend/catalog/heap.c — heap_create_with_catalog (heap_create)
	if err := c.checkRelationCreatable(schema, viewName); err != nil {
		return err
	}
	if err := c.checkShellOwner(shell); err != nil {
		return err
	}
	// pg: src/backend/catalog/heap.c — heap_create_with_catalog (makeArrayTypeName)
	arrayName, err := c.newArrayTypeName(viewName, schema.OID, createdTypeName(viewName, shell)...)
	if err != nil {
		return err
	}
	// pg: src/backend/rewrite/rewriteDefine.c — InsertRule (recordDependencyOnExpr)
	if err := c.checkQueryReferences(analyzedQuery); err != nil {
		return err
	}

	// Allocate OIDs.
	relOID := c.oidGen.Next()
	rowTypeOID := c.newTypeOID(shell)
	arrayOID := c.oidGen.Next()

	// Apply column names to analyzed query target list.
	if analyzedQuery != nil {
		for i, te := range analyzedQuery.TargetList {
			if i < len(cols) {
				te.ResName = cols[i].Name
			}
		}
	}

	persistence := byte('p')
	if rv != nil && rv.Relpersistence != 0 {
		persistence = rv.Relpersistence
	}
	if isTempView {
		persistence = 't'
	}

	rel := &Relation{
		OID:           relOID,
		Name:          viewName,
		Schema:        schema,
		RelKind:       'v',
		Persistence:   persistence,
		OwnerName:     c.currentOwner(),
		Columns:       columns,
		colByName:     colByName,
		RowTypeOID:    rowTypeOID,
		ArrayOID:      arrayOID,
		AnalyzedQuery: analyzedQuery,
		CheckOption:   checkOption,
	}
	rel.SecurityBarrier, rel.SecurityInvoker = viewSecurityOptions(stmt.Options, false, false)

	schema.Relations[viewName] = rel
	c.relationByOID[relOID] = rel

	// Register composite row type.
	rowType := &BuiltinType{
		OID:       rowTypeOID,
		TypeName:  viewName,
		Namespace: schema.OID,
		Len:       -1,
		ByVal:     false,
		Type:      'c',
		Category:  'C',
		IsDefined: true,
		Delim:     ',',
		RelID:     relOID,
		Array:     arrayOID,
		Align:     'd',
		Storage:   'x',
		TypeMod:   -1,
	}
	c.typeByOID[rowTypeOID] = rowType
	c.typeByName[typeKey{ns: schema.OID, name: viewName}] = rowType

	// Register array type.
	arrayType := &BuiltinType{
		OID:       arrayOID,
		TypeName:  arrayName,
		Namespace: schema.OID,
		Len:       -1,
		ByVal:     false,
		Type:      'b',
		Category:  'A',
		IsDefined: true,
		Delim:     ',',
		Elem:      rowTypeOID,
		Align:     'd',
		Storage:   'x',
		TypeMod:   -1,
	}
	c.typeByOID[arrayOID] = arrayType
	c.typeByName[typeKey{ns: schema.OID, name: arrayType.TypeName}] = arrayType

	// Record dependencies on source tables/views.
	// pg: src/backend/catalog/dependency.c — recordDependencyOnExpr
	c.recordQueryDeps('r', relOID, analyzedQuery)

	return nil
}

// checkViewColumns validates that new view columns are compatible with old view columns.
// PG rules (view.c:checkViewColumns):
// 1. New column count >= old column count (cannot drop columns).
// 2. For each existing column: name, type OID, typmod must match exactly.
// 3. Collation must match (PG also checks this).
//
// pg: src/backend/commands/view.c — checkViewColumns
func (c *Catalog) checkViewColumns(newCols []*ResultColumn, existing *Relation) error {
	if len(newCols) < len(existing.Columns) {
		return &Error{
			Code:    CodeInvalidTableDefinition,
			Message: "cannot drop columns from view",
		}
	}
	for i, oldCol := range existing.Columns {
		nc := newCols[i]
		if nc.Name != oldCol.Name {
			return &Error{
				Code:    CodeInvalidTableDefinition,
				Message: fmt.Sprintf("cannot change name of view column %q to %q", oldCol.Name, nc.Name),
			}
		}
		if nc.TypeOID != oldCol.TypeOID {
			return &Error{
				Code:    CodeInvalidTableDefinition,
				Message: fmt.Sprintf("cannot change data type of view column %q", oldCol.Name),
			}
		}
		if nc.TypeMod != oldCol.TypeMod {
			return &Error{
				Code:    CodeInvalidTableDefinition,
				Message: fmt.Sprintf("cannot change data type of view column %q", oldCol.Name),
			}
		}
		// Before 15 the column keeps its collation, whatever the query's.
		// pg: src/backend/commands/view.c:320 (REL_15_20) — checkViewTupleDesc
		if c.release.viewColumnCollationChecked && nc.Collation != oldCol.Collation {
			return &Error{
				Code: CodeInvalidTableDefinition,
				Message: fmt.Sprintf("cannot change collation of view column %q from %q to %q",
					oldCol.Name, c.collationName(oldCol.Collation), c.collationName(nc.Collation)),
			}
		}
	}
	return nil
}

// replaceView updates an existing view with new columns and query.
//
// (pgddl helper — PG does this inline in DefineVirtualRelation)
func (c *Catalog) replaceView(schema *Schema, rel *Relation, newCols []*ResultColumn, analyzedQuery *Query) error {
	// Remove old view dependencies.
	c.removeDepsOf('r', rel.OID)

	// Add new columns if any.
	for i := len(rel.Columns); i < len(newCols); i++ {
		rc := newCols[i]
		typ := c.typeByOID[rc.TypeOID]
		coll := rc.Collation
		if coll == 0 {
			coll = c.typeCollation(rc.TypeOID)
		}
		col := &Column{
			AttNum:    int16(i + 1),
			Name:      rc.Name,
			TypeOID:   rc.TypeOID,
			TypeMod:   rc.TypeMod,
			IsLocal:   true,
			Collation: coll,
		}
		if typ != nil {
			col.Len = typ.Len
			col.ByVal = typ.ByVal
			col.Align = typ.Align
			col.Storage = typ.Storage
		}
		rel.Columns = append(rel.Columns, col)
		rel.colByName[col.Name] = i
	}

	// Update the query.
	rel.AnalyzedQuery = analyzedQuery
	if queryReferencesTempRelation(c, analyzedQuery) {
		rel.Persistence = 't'
	}

	// Re-record dependencies on source tables/views.
	// pg: src/backend/catalog/dependency.c — recordDependencyOnExpr
	c.recordQueryDeps('r', rel.OID, analyzedQuery)

	return nil
}

// queryReferencesTempRelation reports whether a query reads a temporary table
// or sequence, at any depth.
func queryReferencesTempRelation(c *Catalog, q *Query) bool {
	found := false
	walkQueryParts(q, func(rte *RangeTableEntry) {
		if rte.Kind != RTERelation || rte.RelOID == 0 {
			return
		}
		if r := c.relationByOID[rte.RelOID]; r != nil && r.Persistence == 't' {
			found = true
		}
		if seq := c.sequenceByOID[rte.RelOID]; seq != nil && seq.Persistence == 't' {
			found = true
		}
	}, func(e AnalyzedExpr) {
		WalkAnalyzedExpr(e, func(e AnalyzedExpr) bool {
			if sl, ok := e.(*SubLinkExpr); ok {
				found = found || queryReferencesTempRelation(c, sl.SubQuery)
			}
			return !found
		})
	}, func(sub *Query) { found = found || queryReferencesTempRelation(c, sub) })
	return found
}

// checkViewAutoUpdatable verifies that a view query satisfies PostgreSQL's
// view_query_is_auto_updatable rules required for WITH CHECK OPTION, and with
// needColumn that a column of it can be set.
//
// pg: src/backend/rewrite/rewriteHandler.c — view_query_is_auto_updatable
func (c *Catalog) checkViewAutoUpdatable(q *Query, needColumn bool) error {
	notUpdatable := func(detail string) error {
		return &Error{
			Code:    CodeFeatureNotSupported,
			Message: "WITH CHECK OPTION is supported only on automatically updatable views\nDetail: " + detail,
		}
	}
	if q == nil {
		return notUpdatable("Views that do not select from a single table or view are not automatically updatable.")
	}
	if q.SetOp != SetOpNone {
		return notUpdatable("Views containing UNION, INTERSECT, or EXCEPT are not automatically updatable.")
	}
	if len(q.CTEList) > 0 {
		return notUpdatable("Views containing WITH are not automatically updatable.")
	}
	if q.Distinct {
		return notUpdatable("Views containing DISTINCT are not automatically updatable.")
	}
	if len(q.GroupClause) > 0 || len(q.GroupingSets) > 0 || q.HavingQual != nil || q.HasAggs {
		return notUpdatable("Views containing GROUP BY, HAVING, or aggregates are not automatically updatable.")
	}
	if len(q.WindowClause) > 0 || targetListHasWindowFunc(q.TargetList) {
		return notUpdatable("Views containing window functions are not automatically updatable.")
	}
	if q.LimitCount != nil || q.LimitOffset != nil {
		return notUpdatable("Views containing LIMIT or OFFSET are not automatically updatable.")
	}
	if q.JoinTree == nil || len(q.JoinTree.FromList) != 1 {
		return notUpdatable("Views that do not select from a single table or view are not automatically updatable.")
	}
	rtr, ok := q.JoinTree.FromList[0].(*RangeTableRef)
	if !ok || rtr.RTIndex < 0 || rtr.RTIndex >= len(q.RangeTable) {
		return notUpdatable("Views that do not select from a single table or view are not automatically updatable.")
	}
	rte := q.RangeTable[rtr.RTIndex]
	if rte.Kind != RTERelation || rte.Tablesample != nil {
		return notUpdatable("Views that do not select from a single table or view are not automatically updatable.")
	}
	baseRel := c.relationByOID[rte.RelOID]
	if baseRel == nil {
		return notUpdatable("Views that do not select from a single table or view are not automatically updatable.")
	}
	switch baseRel.RelKind {
	case 'r', 'p', 'f', 'v':
	default:
		return notUpdatable("Views that do not select from a single table or view are not automatically updatable.")
	}

	// pg: src/backend/rewrite/rewriteHandler.c — view_col_is_auto_updatable
	// It takes any column of the base relation but a system one, a generated
	// column and one a base view computes included.
	hasUpdatableCol := false
	for _, te := range q.TargetList {
		if te.ResJunk {
			continue
		}
		if exprContainsSRF(c, te.Expr) {
			return notUpdatable("Views that return set-returning functions are not automatically updatable.")
		}
		v, ok := te.Expr.(*VarExpr)
		if !ok || v.LevelsUp != 0 || v.RangeIdx != rtr.RTIndex || v.AttNum <= 0 {
			continue
		}
		hasUpdatableCol = true
	}
	if needColumn && !hasUpdatableCol {
		return notUpdatable("Views that do not select at least one updatable column are not automatically updatable.")
	}
	return nil
}

func exprContainsSRF(c *Catalog, expr AnalyzedExpr) bool {
	if expr == nil {
		return false
	}
	found := false
	WalkAnalyzedExpr(expr, func(e AnalyzedExpr) bool {
		if found {
			return false
		}
		if fc, ok := e.(*FuncCallExpr); ok {
			if bp := c.procByOID[fc.FuncOID]; bp != nil && bp.RetSet {
				found = true
				return false
			}
		}
		return true
	})
	return found
}

func targetListHasWindowFunc(tlist []*TargetEntry) bool {
	found := false
	for _, te := range tlist {
		if te == nil || te.Expr == nil {
			continue
		}
		WalkAnalyzedExpr(te.Expr, func(e AnalyzedExpr) bool {
			if found {
				return false
			}
			if _, ok := e.(*WindowFuncExpr); ok {
				found = true
				return false
			}
			if jc, ok := e.(*JsonConstructorExprQ); ok && jc.HasOver {
				found = true
				return false
			}
			return true
		})
		if found {
			return true
		}
	}
	return false
}

// recordQueryDeps records what a query of an object uses: a view's, or a
// statement of a rule or a routine's body.
//
// pg: src/backend/catalog/dependency.c — recordDependencyOnExpr
func (c *Catalog) recordQueryDeps(objType byte, objOID uint32, q *Query) {
	w := &queryDepWalker{c: c, objType: objType, objOID: objOID}
	w.query(q)
}

// queryDepWalker records the dependencies of one object's query. levels holds
// the query levels enclosing the part being walked, innermost last, to
// resolve Vars with LevelsUp > 0. The walk pushes a level on entering a query
// and pops it on leaving, never copying the stack: the analyzer nests each
// set operation of a left-deep UNION one level inside the next, and a copy
// per level made a 30,000-arm UNION ALL allocate 9 GB.
type queryDepWalker struct {
	c       *Catalog
	objType byte
	objOID  uint32
	levels  []*Query
}

// query records the dependencies of one query level of a view: the
// relations in its range table, and what every expression of the level
// references, including the columns its Vars read.
//
// pg: src/backend/catalog/dependency.c — find_expr_references_walker, which
// reaches every part of a Query through query_tree_walker
func (w *queryDepWalker) query(q *Query) {
	if q == nil {
		return
	}
	w.levels = append(w.levels, q)
	defer func() { w.levels = w.levels[:len(w.levels)-1] }()

	walkQueryParts(q, func(rte *RangeTableEntry) {
		if rte.Kind == RTERelation && rte.RelOID != 0 {
			w.relation(rte.RelOID, 0)
		}
		if rte.TableFunc != nil {
			for _, col := range rte.TableFunc.Columns {
				if col.TypeOID >= FirstNormalObjectId {
					w.add('t', col.TypeOID)
				}
			}
		}
	}, w.expr, w.query)
	w.sort(q.SortClause)
	for _, wc := range q.WindowClause {
		w.sort(wc.OrderBy)
	}
	if q.DML != nil {
		w.changes(q)
	}
}

// sort records the operators ORDER BY ... USING names.
func (w *queryDepWalker) sort(list []*SortGroupClause) {
	for _, item := range list {
		w.add('O', item.UsingOp)
	}
}

func (w *queryDepWalker) add(refType byte, oid uint32) {
	if oid >= FirstNormalObjectId {
		w.c.recordDependency(w.objType, w.objOID, 0, refType, oid, 0, DepNormal)
	}
}

// relation records a dependency on a relation, or on its column attNum. A
// rule already has one on the relation it is on.
func (w *queryDepWalker) relation(oid uint32, attNum int16) {
	if oid < FirstNormalObjectId || attNum == 0 && w.objType == 'R' && w.c.rules[w.objOID].OwnerRelOID == oid {
		return
	}
	w.c.recordDependency(w.objType, w.objOID, 0, w.c.relationRefType(oid), oid, int32(attNum), DepNormal)
}

// changes records what a statement that changes data names outside its
// expressions: the columns it sets, and what ON CONFLICT infers an index by.
func (w *queryDepWalker) changes(q *Query) {
	target := q.RangeTable[q.DML.Target].RelOID
	set := func(list []*AssignmentQ) {
		for _, a := range list {
			w.relation(target, a.AttNum)
		}
	}
	set(q.DML.Assignments)
	for _, m := range q.DML.MergeActions {
		set(m.Assignments)
	}
	if oc := q.DML.OnConflict; oc != nil {
		set(oc.Set)
		w.add('c', oc.ConstraintOID)
		for _, el := range oc.Elems {
			w.add('q', el.OpClassOID)
		}
	}
}

// lacksCollation reports whether expr is of a collatable type with no
// collation: an output column of a UNION ALL whose inputs' collations
// conflict, a plain reference to one through a subquery, CTE, or join, or a
// scalar subquery returning one. A column reference with no collation gives
// an expression over it its type's default collation, but a scalar subquery
// passes its missing collation on, as in PostgreSQL, so an expression over
// it lacks one too unless a COLLATE settles it. levels holds the query expr
// belongs to, and through it the queries enclosing it.
//
// pg: src/backend/parser/parse_collate.c — assign_collations_walker (Var, SubLink)
func (c *Catalog) lacksCollation(levels *queryLevels, expr AnalyzedExpr) bool {
	return c.lacksCollationAt(levels, expr, &collationScan{explicit: collationMemo{}, lacks: map[AnalyzedExpr]bool{}})
}

// collationScan keeps lacksCollation's answers: explicitCollation's for each
// expression, and whether each output column it has judged has none.
type collationScan struct {
	explicit collationMemo
	lacks    map[AnalyzedExpr]bool
}

// lacksCollationAt is lacksCollationIn for an output column: an expression
// whose inputs' implicit collations conflict has none, which the conflict
// passes up to every expression above it that COLLATE does not settle, so
// it is judged once for the column, not again for each input.
//
// pg: src/backend/parser/parse_collate.c — assign_collations_walker (COLLATE_CONFLICT)
func (c *Catalog) lacksCollationAt(levels *queryLevels, expr AnalyzedExpr, scan *collationScan) bool {
	if r, done := scan.lacks[expr]; done {
		return r
	}
	r := false
	if expr != nil && isComputedExpr(expr) && c.typeCollation(expr.exprType()) != 0 {
		if _, strength := c.derivedCollationIn(levels, expr, scan); strength == collateConflict {
			_, explicit := scan.explicit.explicit(expr)
			r = !explicit
		}
	}
	if !r {
		r = c.lacksCollationIn(levels, expr, scan)
	}
	if expr != nil {
		scan.lacks[expr] = r
	}
	return r
}

// queryLevels is a query and, through outer, the queries enclosing it. A
// level shares the levels above it with every level built on them, so
// following a column down through nested subqueries adds one node per
// subquery; copying a slice of all the levels instead made a column of a
// deeply nested view cost time quadratic in the nesting.
type queryLevels struct {
	query *Query
	outer *queryLevels
}

// up returns the level n above l, or nil when there are not that many.
func (l *queryLevels) up(n int) *queryLevels {
	for ; l != nil && n > 0; n-- {
		l = l.outer
	}
	return l
}

// lacksCollationIn is lacksCollation, keeping in memo the answers of
// explicitCollation for expr and the expressions under it.
func (c *Catalog) lacksCollationIn(levels *queryLevels, expr AnalyzedExpr, scan *collationScan) bool {
	switch v := expr.(type) {
	case *SetOpColumnExpr:
		return v.Collation == 0 && c.typeCollation(v.TypeOID) != 0
	case *VarExpr:
		// An outer reference reads a column of an enclosing query.
		if v.LevelsUp < 0 || v.AttNum <= 0 {
			return false
		}
		owner := levels.up(v.LevelsUp)
		if owner == nil {
			return false
		}
		q := owner.query
		if q == nil || v.RangeIdx < 0 || v.RangeIdx >= len(q.RangeTable) {
			return false
		}
		rte := q.RangeTable[v.RangeIdx]
		var sub *Query
		switch rte.Kind {
		case RTESubquery:
			sub = rte.Subquery
		case RTECTE:
			// The CTE may belong to an enclosing query; find it by name,
			// innermost first, as the analyzer resolved it.
			for l := owner; l != nil && sub == nil; l = l.outer {
				for _, cte := range l.query.CTEList {
					if cte.Name == rte.CTEName {
						sub = cte.Query
					}
				}
			}
		case RTEJoin:
			if int(v.AttNum) <= len(rte.JoinAliasVars) {
				return c.lacksCollationAt(owner, rte.JoinAliasVars[v.AttNum-1], scan)
			}
			return false
		}
		if sub == nil {
			return false
		}
		te := nonJunkTargetEntry(sub.TargetList, int(v.AttNum))
		if te == nil {
			return false
		}
		return c.lacksCollationAt(&queryLevels{query: sub, outer: owner}, te.Expr, scan)
	case *SubLinkExpr:
		if (v.SubLinkType != SubLinkExprType && v.SubLinkType != SubLinkArrayType) || v.SubQuery == nil {
			return false
		}
		te := nonJunkTargetEntry(v.SubQuery.TargetList, 1)
		return te != nil && c.lacksCollationAt(&queryLevels{query: v.SubQuery, outer: levels}, te.Expr, scan)
	case *ConstExpr, *ParamExpr, *CollateExprQ:
		return false
	}
	if c.typeCollation(expr.exprType()) == 0 {
		return false
	}
	if _, ok := scan.explicit.explicit(expr); ok {
		return false
	}
	for _, child := range AnalyzedExprChildren(expr) {
		if _, ok := child.(*SubLinkExpr); !ok && !isComputedExpr(child) {
			continue
		}
		if c.lacksCollationIn(levels, child, scan) {
			return true
		}
	}
	return false
}

// isComputedExpr reports whether e is computed from other expressions, as
// opposed to a column reference, constant, or parameter.
func isComputedExpr(e AnalyzedExpr) bool {
	switch e.(type) {
	case *VarExpr, *ConstExpr, *ParamExpr, *SetOpColumnExpr:
		return false
	}
	return true
}

// expr records what one expression of a view references: the functions and
// types it uses, and the columns it reads.
func (w *queryDepWalker) expr(expr AnalyzedExpr) {
	if expr == nil {
		return
	}
	w.c.recordDependencyOnExpr(w.objType, w.objOID, expr, DepNormal)
	w.varDeps(expr)
}

// varDeps records a column dependency for each Var in expr, and the
// dependencies of the subqueries it contains.
func (w *queryDepWalker) varDeps(expr AnalyzedExpr) {
	WalkAnalyzedExpr(expr, func(e AnalyzedExpr) bool {
		switch v := e.(type) {
		case *VarExpr:
			w.varDep(v)
		case *SubLinkExpr:
			w.varDeps(v.TestExpr)
			w.query(v.SubQuery)
			return false
		}
		return true
	})
}

// varDep records the view's dependency on the table column a Var reads. A
// Var of a join's output resolves through the join's alias expression, which
// for a FULL JOIN USING column reads both inputs. A Var of a subquery or CTE
// needs nothing here: query walks every target entry of both. A whole-row
// Var (AttNum 0) adds no column dependency.
//
// pg: src/backend/catalog/dependency.c — find_expr_references_walker (Var,
// including the RTE_JOIN case through joinaliasvars)
func (w *queryDepWalker) varDep(v *VarExpr) {
	if v == nil || v.AttNum <= 0 || v.LevelsUp < 0 || v.LevelsUp >= len(w.levels) {
		return
	}
	q := w.levels[len(w.levels)-1-v.LevelsUp]
	if v.RangeIdx < 0 || v.RangeIdx >= len(q.RangeTable) {
		return
	}
	switch rte := q.RangeTable[v.RangeIdx]; rte.Kind {
	case RTERelation:
		if rte.RelOID != 0 {
			w.relation(rte.RelOID, v.AttNum)
		}
	case RTEJoin:
		if int(v.AttNum) > len(rte.JoinAliasVars) {
			return
		}
		WalkAnalyzedExpr(rte.JoinAliasVars[v.AttNum-1], func(e AnalyzedExpr) bool {
			if av, ok := e.(*VarExpr); ok {
				w.varDep(&VarExpr{RangeIdx: av.RangeIdx, AttNum: av.AttNum, LevelsUp: v.LevelsUp + av.LevelsUp})
			}
			return true
		})
	}
}

// viewSecurityOptions applies the security_barrier and security_invoker
// entries of a view option list to the given values.
func viewSecurityOptions(opts *nodes.List, barrier, invoker bool) (bool, bool) {
	if opts == nil {
		return barrier, invoker
	}
	for _, item := range opts.Items {
		de, ok := item.(*nodes.DefElem)
		if !ok || de == nil || de.Defnamespace != "" {
			continue
		}
		switch strings.ToLower(de.Defname) {
		case "security_barrier":
			barrier = relOptionBool(de)
		case "security_invoker":
			invoker = relOptionBool(de)
		}
	}
	return barrier, invoker
}

// relOptionBool reads a boolean relation option as parse_bool does: a bare
// name is true, and true/false, on/off, yes/no, 1/0 and their unambiguous
// prefixes are accepted (validation has already refused anything else).
func relOptionBool(de *nodes.DefElem) bool {
	if de.Arg == nil {
		return true
	}
	if b, ok := de.Arg.(*nodes.Boolean); ok {
		return b.Boolval
	}
	if i, ok := de.Arg.(*nodes.Integer); ok {
		return i.Ival != 0
	}
	b, _ := parsePGBool(defElemString(de))
	return b
}
