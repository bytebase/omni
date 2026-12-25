package catalog

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	nodes "github.com/bytebase/omni/pg/ast"
)

// ExecCreateTableAs creates a table or materialized view from a query
// (CREATE TABLE ... AS SELECT or CREATE MATERIALIZED VIEW ... AS SELECT).
//
// pg: src/backend/commands/createas.c — ExecCreateTableAs
func (c *Catalog) ExecCreateTableAs(stmt *nodes.CreateTableAsStmt) error {
	into := stmt.Into
	if into == nil || into.Rel == nil {
		return errInvalidParameterValue("CREATE MATERIALIZED VIEW requires a target name")
	}

	rv := into.Rel
	mvName := rv.Relname

	// Parse analysis reads the query, and refuses what a materialized view
	// may not be, before the target's schema is looked up; a prepared
	// statement is run only after it is.
	// pg: src/backend/parser/analyze.c — transformCreateTableAsStmt
	// pg: src/backend/commands/createas.c — ExecCreateTableAs
	var schema *Schema
	lookupSchema := func() error {
		if schema != nil {
			return nil
		}
		var err error
		schema, err = c.relationCreationSchema(rv)
		return err
	}

	// Analyze the query to infer column types (same approach as DefineView).
	var analyzeOpts AnalyzeOptions
	var execPrep *preparedStmt
	selStmt, ok := stmt.Query.(*nodes.SelectStmt)
	if !ok {
		if err := lookupSchema(); err != nil {
			return err
		}
		// A prepared statement is run only after the target relation name is checked.
		if _, exists := schema.Relations[mvName]; exists {
			if stmt.IfNotExists {
				c.addWarning(CodeWarningSkip, fmt.Sprintf("relation %q already exists, skipping", mvName))
				return nil
			}
			return errDuplicateTable(mvName)
		}
		if _, held := relationNamespaceKind(schema, mvName); held {
			if stmt.IfNotExists {
				c.addWarning(CodeWarningSkip, fmt.Sprintf("relation %q already exists, skipping", mvName))
				return nil
			}
			return errDuplicateTable(mvName)
		}
		if execStmt, isExec := stmt.Query.(*nodes.ExecuteStmt); isExec {
			prep, err := c.checkExecuteStmt(execStmt)
			if err != nil {
				return err
			}
			execPrep = prep
			paramTypes := slices.Clone(prep.argTypes)
			analyzeOpts.ParamTypes = paramTypes
			if prepSel, isSel := prep.query.(*nodes.SelectStmt); isSel {
				selStmt = prepSel
				ok = true
			} else if !c.snapshot {
				// pg: src/backend/commands/prepare.c — ExecuteQuery refuses a
				// prepared INSERT/UPDATE/DELETE/MERGE as a CTAS source, even
				// with RETURNING.
				return &Error{Code: CodeWrongObjectType, Message: "prepared statement is not a SELECT"}
			}
		}
		if !ok {
			return errInvalidParameterValue("CREATE MATERIALIZED VIEW requires a SELECT query")
		}
	}

	// Analyze the query — single pipeline.
	// pg: src/backend/commands/createas.c — ExecCreateTableAs
	analyzedQuery, err := c.analyzeSelectStmtWithOptions(selStmt, analyzeOpts)
	if err != nil {
		return err
	}
	// pg: src/backend/parser/analyze.c — transformCreateTableAsStmt
	if nodes.ObjectType(stmt.Objtype) == nodes.OBJECT_MATVIEW && analyzedQuery.hasModifyingCTE() {
		return &Error{
			Code:    CodeFeatureNotSupported,
			Message: "materialized views must not use data-modifying statements in WITH",
		}
	}
	if nodes.ObjectType(stmt.Objtype) == nodes.OBJECT_MATVIEW && queryReferencesTempRelation(c, analyzedQuery) {
		return &Error{
			Code:    CodeFeatureNotSupported,
			Message: "materialized views must not use temporary tables or views",
		}
	}
	if nodes.ObjectType(stmt.Objtype) == nodes.OBJECT_MATVIEW && rv.Relpersistence == 'u' {
		return &Error{
			Code:    CodeFeatureNotSupported,
			Message: "materialized views cannot be unlogged",
		}
	}
	if err := lookupSchema(); err != nil {
		return err
	}
	if execPrep != nil && execPrep.hasResultCols && analyzedQuery != nil && !c.snapshot {
		outEntries := nonJunkTargetEntries(analyzedQuery.TargetList)
		if len(outEntries) != len(execPrep.resultCols) {
			return &Error{
				Code:    CodeFeatureNotSupported,
				Message: "cached plan must not change result type",
			}
		}
		for i, te := range outEntries {
			want := execPrep.resultCols[i]
			if te.Expr.exprType() != want.TypeOID || te.Expr.exprTypMod() != want.TypeMod {
				return &Error{
					Code:    CodeFeatureNotSupported,
					Message: "cached plan must not change result type",
				}
			}
		}
	}

	// pg: src/backend/commands/tablecmds.c — DefineRelation (temporary
	// relation in a security-restricted operation)
	if c.release.matviewCreatedRestricted && nodes.ObjectType(stmt.Objtype) == nodes.OBJECT_MATVIEW && rv.Relpersistence == 't' {
		return &Error{
			Code:    CodeInsufficientPrivilege,
			Message: "cannot create temporary table within security-restricted operation",
		}
	}

	// Before 14 a name another relation holds is found only when the
	// relation is created, after each column's collation is checked; IF NOT
	// EXISTS looks first.
	// pg: src/backend/commands/createas.c (REL_13_23) — ExecCreateTableAs (if_not_exists)
	// A CREATE TABLE AS with data, and before 17 a materialized view with
	// data, checks the planned query's columns.
	// pg: src/backend/commands/createas.c — ExecCreateTableAs (intorel_startup, create_ctas_nodata)
	planned := !into.SkipData && (nodes.ObjectType(stmt.Objtype) == nodes.OBJECT_TABLE || c.release.matviewCreatedRestricted)
	if !c.release.ctasNameCheckedFirst && !stmt.IfNotExists {
		if err := c.checkCreateAsCollations(analyzedQuery, into, planned); err != nil {
			return err
		}
	}

	// The query is read before the target name is checked: CREATE TABLE a AS
	// SELECT zzz names a column that does not exist even when a does. Only
	// then is a name another relation holds a duplicate (42P07), whether that
	// relation is a table or an index.
	// pg: src/backend/commands/createas.c — ExecCreateTableAs (CreateTableAsRelExists)
	if _, exists := schema.Relations[mvName]; exists {
		if stmt.IfNotExists {
			c.addWarning(CodeWarningSkip, fmt.Sprintf("relation %q already exists, skipping", mvName))
			return nil
		}
		return errDuplicateTable(mvName)
	}
	if _, ok := relationNamespaceKind(schema, mvName); ok {
		if stmt.IfNotExists {
			c.addWarning(CodeWarningSkip, fmt.Sprintf("relation %q already exists, skipping", mvName))
			return nil
		}
		return errDuplicateTable(mvName)
	}
	// Unless WITH NO DATA leaves it unrun, the query is rewritten once the
	// target name is found free, before the relation it fills is made.
	// pg: src/backend/commands/createas.c — ExecCreateTableAs (CreateTableAsRelExists, QueryRewrite)
	if !into.SkipData {
		if err := c.checkSearchCycleRewrite(analyzedQuery); err != nil {
			return err
		}
		if err := c.checkViewRewrite(analyzedQuery); err != nil {
			return err
		}
	}

	relkind := byte('m')
	if nodes.ObjectType(stmt.Objtype) == nodes.OBJECT_TABLE {
		relkind = 'r'
	}
	if into.OnCommit != nodes.ONCOMMIT_NOOP && rv.Relpersistence != 't' {
		return &Error{
			Code:    CodeInvalidTableDefinition,
			Message: "ON COMMIT can only be used on temporary tables",
		}
	}

	effectiveTablespace := c.effectiveTablespace(into.TableSpaceName)
	if into.TableSpaceName == "" && rv.Relpersistence == 't' {
		effectiveTablespace = ""
	}
	if err := c.checkRelationTablespace(effectiveTablespace); err != nil {
		return err
	}
	ctasAccessMethod := into.AccessMethod
	if ctasAccessMethod == "" {
		ctasAccessMethod = c.defaultTableAccessMethod
	}
	if err := c.checkTableAccessMethod(ctasAccessMethod); err != nil {
		return err
	}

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

	if err := c.checkCreateAsCollations(analyzedQuery, into, planned); err != nil {
		return err
	}

	// Apply explicit column names from INTO clause if provided: too few name
	// the first columns, and too many are refused.
	// pg: src/backend/commands/createas.c:208 (REL_18_7) — create_ctas_nodata
	if into.ColNames != nil {
		columnNames := stringListItems(into.ColNames)
		if len(columnNames) > len(cols) {
			return &Error{Code: CodeSyntaxError, Message: "too many column names were specified"}
		}
		for i, name := range columnNames {
			cols[i].Name = name
		}
	}

	// DefineRelation's MergeAttributes counts the columns before it looks
	// for a name given twice.
	// pg: src/backend/commands/tablecmds.c — MergeAttributes (MaxHeapAttributeNumber)
	if len(cols) > MaxHeapAttributeNumber {
		return &Error{Code: CodeTooManyColumns, Message: fmt.Sprintf("tables can have at most %d columns", MaxHeapAttributeNumber)}
	}

	// Build Column objects.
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

	// DefineRelation, which CREATE TABLE AS and CREATE MATERIALIZED VIEW
	// create their relation with, takes WITH (oids = false) off the storage
	// parameters before validating them, and refuses oids = true.
	// pg: src/backend/commands/createas.c:114 (REL_18_7) — create_ctas_internal
	// pg: src/backend/commands/tablecmds.c:947 (REL_18_7) — DefineRelation
	options, err := withoutOids(into.Options)
	if err != nil {
		return err
	}
	if err := c.validateRelOptions(options, relkind, ""); err != nil {
		return err
	}
	// pg: src/backend/catalog/heap.c:1479 (REL_18_7) — heap_create_with_catalog
	if err := c.checkAttributeNamesTypes(columns, relkind, nil); err != nil {
		return err
	}

	// A type of the same name conflicts with the row type (42710), unless it
	// is an array type its element made, which moves out of the way, or a
	// shell, which the row type fills.
	// pg: src/backend/catalog/heap.c — heap_create_with_catalog (moveArrayTypeName)
	shell, err := c.claimTypeName(schema.OID, mvName)
	if err != nil {
		return err
	}
	// pg: src/backend/catalog/heap.c — heap_create_with_catalog (heap_create)
	if err := c.checkRelationCreatable(schema, mvName); err != nil {
		return err
	}
	if err := c.checkShellOwner(shell); err != nil {
		return err
	}
	// pg: src/backend/catalog/heap.c — heap_create_with_catalog (makeArrayTypeName)
	arrayName, err := c.newArrayTypeName(mvName, schema.OID, createdTypeName(mvName, shell)...)
	if err != nil {
		return err
	}
	// A materialized view's query is its rule's, whose dependencies are
	// recorded; a table's is run once and kept by nothing.
	// pg: src/backend/rewrite/rewriteDefine.c — InsertRule (recordDependencyOnExpr)
	if relkind == 'm' {
		if err := c.checkQueryReferences(analyzedQuery); err != nil {
			return err
		}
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

	persistence := rv.Relpersistence
	if persistence == 0 {
		persistence = 'p'
	}
	if ctasAccessMethod != "" {
		if am := c.accessMethodByName[ctasAccessMethod]; am != nil {
			c.recordDependency('r', relOID, 0, 'm', am.OID, 0, DepNormal)
		}
	}
	rel := &Relation{
		OID:           relOID,
		Name:          mvName,
		Schema:        schema,
		RelKind:       relkind,
		Persistence:   persistence,
		Tablespace:    normalizeTablespace(effectiveTablespace),
		AccessMethod:  ctasAccessMethod,
		OwnerName:     c.currentOwner(),
		Columns:       columns,
		colByName:     colByName,
		RowTypeOID:    rowTypeOID,
		ArrayOID:      arrayOID,
		AnalyzedQuery: analyzedQuery,
		IsPopulated:   relkind == 'm' && !into.SkipData,
		Options:       setRelOptions(nil, options, false, columnsNeedToastTable(columns)),
	}

	schema.Relations[mvName] = rel
	c.relationByOID[relOID] = rel

	// Register composite row type.
	rowType := &BuiltinType{
		OID:       rowTypeOID,
		TypeName:  mvName,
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
	c.typeByName[typeKey{ns: schema.OID, name: mvName}] = rowType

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

	// A materialized view depends on what its query reads, through its
	// rule. A table CREATE TABLE AS makes keeps only the rows, and depends
	// on nothing the query read, but each of its columns depends on its
	// collation, as every table's do. A materialized view's columns take
	// theirs from what the query reads, which its rule depends on.
	// pg: src/backend/commands/createas.c — create_ctas_internal (StoreViewQuery for a matview)
	// pg: src/backend/catalog/heap.c — AddNewAttributeTuples
	if relkind == 'm' {
		c.recordQueryDeps('r', relOID, analyzedQuery)
	} else {
		for _, col := range columns {
			if col.Collation >= FirstNormalObjectId {
				c.recordDependency('r', relOID, int32(col.AttNum), 'L', col.Collation, 0, DepNormal)
			}
		}
	}

	return nil
}

// ExecRefreshMatView refreshes a materialized view.
// For pgddl, this is a no-op (no physical data to refresh) — just verifies the matview exists.
//
// pg: src/backend/commands/matview.c — ExecRefreshMatView
func (c *Catalog) ExecRefreshMatView(stmt *nodes.RefreshMatViewStmt) error {
	if stmt.Relation == nil {
		return errInvalidParameterValue("REFRESH MATERIALIZED VIEW requires a target name")
	}
	_, rel, err := c.findRelation(stmt.Relation.Schemaname, stmt.Relation.Relname)
	if err != nil {
		return err
	}
	if rel.RelKind == 'm' {
		if stmt.Concurrent {
			if stmt.SkipData {
				return &Error{
					Code:    CodeSyntaxError,
					Message: "CONCURRENTLY and WITH NO DATA options cannot be used together",
				}
			}
			if !rel.IsPopulated {
				return &Error{
					Code:    CodeFeatureNotSupported,
					Message: "CONCURRENTLY cannot be used when the materialized view is not populated",
				}
			}
			hasUniqueIdx := false
			for _, idx := range c.indexesByRel[rel.OID] {
				if !idx.IsUnique || idx.WhereClause != "" || len(idx.Exprs) > 0 {
					continue
				}
				nKey := idx.NKeyColumns
				if nKey <= 0 || nKey > len(idx.Columns) {
					nKey = len(idx.Columns)
				}
				if nKey == 0 {
					continue
				}
				allCols := true
				for k := 0; k < nKey; k++ {
					if idx.Columns[k] <= 0 {
						allCols = false
						break
					}
				}
				if allCols {
					hasUniqueIdx = true
					break
				}
			}
			if !hasUniqueIdx {
				return &Error{
					Code:    CodeObjectNotInPrerequisiteState,
					Message: fmt.Sprintf("cannot refresh materialized view %q concurrently", rel.Name),
				}
			}
		}
		// The refresh runs the view's query, which is rewritten.
		// pg: src/backend/commands/matview.c — refresh_matview_datafill (QueryRewrite)
		if !stmt.SkipData {
			if err := c.checkSearchCycleRewrite(rel.AnalyzedQuery); err != nil {
				return err
			}
			if err := c.checkViewRewrite(rel.AnalyzedQuery); err != nil {
				return err
			}
		}
		rel.IsPopulated = !stmt.SkipData
		return nil
	}
	if rel.RelKind == 'r' || rel.RelKind == 'p' {
		return &Error{
			Code:    CodeFeatureNotSupported,
			Message: fmt.Sprintf("%q is not a materialized view", rel.Name),
		}
	}
	return errWrongObjectType(rel.Name, "a materialized view")
}

// boolLiteral reads a literal validateLiteralForType takes as a boolean: a
// prefix of true or yes, on, or 1 is true.
//
// pg: src/backend/utils/adt/bool.c — parse_bool_with_len
func boolLiteral(val string) bool {
	switch v := strings.ToLower(strings.TrimSpace(val)); v {
	case "":
		return false
	case "on", "1":
		return true
	default:
		return strings.HasPrefix("true", v) || strings.HasPrefix("yes", v)
	}
}

func (c *Catalog) validateLiteralForType(val string, targetType uint32) error {
	for dt := c.domainTypes[targetType]; dt != nil; dt = c.domainTypes[targetType] {
		targetType = dt.BaseTypeOID
	}
	trimmed := strings.TrimSpace(val)
	switch targetType {
	case INT2OID:
		v, err := parsePGInteger(trimmed)
		if err != nil {
			if errors.Is(err, strconv.ErrRange) {
				return &Error{Code: CodeNumericValueOutOfRange, Message: fmt.Sprintf("value %q is out of range for type smallint", val)}
			}
			return &Error{Code: CodeInvalidTextRepresentation, Message: fmt.Sprintf("invalid input syntax for type smallint: %q", val)}
		}
		if v < -32768 || v > 32767 {
			return &Error{Code: CodeNumericValueOutOfRange, Message: fmt.Sprintf("value %q is out of range for type smallint", val)}
		}
	case INT4OID, OIDOID, XIDOID, CIDOID:
		if targetType != INT4OID && strings.ContainsRune(trimmed, '_') {
			return &Error{Code: CodeInvalidTextRepresentation, Message: fmt.Sprintf("invalid input syntax for type %s: %q", c.typeName(targetType), val)}
		}
		v, err := parsePGInteger(trimmed)
		if err != nil {
			if errors.Is(err, strconv.ErrRange) {
				return &Error{Code: CodeNumericValueOutOfRange, Message: fmt.Sprintf("value %q is out of range for type %s", val, c.typeName(targetType))}
			}
			return &Error{Code: CodeInvalidTextRepresentation, Message: fmt.Sprintf("invalid input syntax for type %s: %q", c.typeName(targetType), val)}
		}
		if targetType == INT4OID {
			if v < -2147483648 || v > 2147483647 {
				return &Error{Code: CodeNumericValueOutOfRange, Message: fmt.Sprintf("value %q is out of range for type integer", val)}
			}
		} else if v < -2147483648 || v > 4294967295 {
			// pg: src/backend/utils/adt/numutils.c — uint32in_subr accepts signed
			// inputs down to PG_INT32_MIN for backwards compatibility (e.g. '-1'::oid).
			return &Error{Code: CodeNumericValueOutOfRange, Message: fmt.Sprintf("value %q is out of range for type %s", val, c.typeName(targetType))}
		}
	case INT8OID:
		if _, err := parsePGInteger(trimmed); err != nil {
			if errors.Is(err, strconv.ErrRange) {
				return &Error{Code: CodeNumericValueOutOfRange, Message: fmt.Sprintf("value %q is out of range for type bigint", val)}
			}
			return &Error{Code: CodeInvalidTextRepresentation, Message: fmt.Sprintf("invalid input syntax for type bigint: %q", val)}
		}
	case FLOAT4OID, FLOAT8OID:
		switch strings.ToLower(trimmed) {
		case "nan", "infinity", "+infinity", "-infinity", "inf", "+inf", "-inf":
			return nil
		}
		bitSize := 64
		if targetType == FLOAT4OID {
			bitSize = 32
		}
		if hex := strings.ToLower(trimmed); strings.Contains(hex, "0x") && !strings.Contains(hex, "p") {
			trimmed += "p0" // strtod takes a hexadecimal number without the exponent Go requires
		}
		if _, err := strconv.ParseFloat(trimmed, bitSize); err != nil {
			if errors.Is(err, strconv.ErrRange) {
				return &Error{Code: CodeNumericValueOutOfRange, Message: fmt.Sprintf("value %q is out of range for type %s", val, c.typeName(targetType))}
			}
			return &Error{Code: CodeInvalidTextRepresentation, Message: fmt.Sprintf("invalid input syntax for type %s: %q", c.typeName(targetType), val)}
		}
	case NUMERICOID:
		return validateNumericLiteral(val, trimmed)
	case BOOLOID:
		switch strings.ToLower(trimmed) {
		case "t", "tr", "tru", "true", "f", "fa", "fal", "fals", "false",
			"y", "ye", "yes", "n", "no", "on", "of", "off", "1", "0":
			return nil
		default:
			return &Error{Code: CodeInvalidTextRepresentation, Message: fmt.Sprintf("invalid input syntax for type boolean: %q", val)}
		}
	case BITOID, VARBITOID:
		if len(val) > 0 && (val[0] == 'b' || val[0] == 'B' || val[0] == 'x' || val[0] == 'X') {
			if _, err := parseBitStringLiteral(val); err != nil {
				return err
			}
			return nil
		}
		for i := 0; i < len(val); i++ {
			if val[i] != '0' && val[i] != '1' {
				return &Error{Code: CodeInvalidTextRepresentation, Message: fmt.Sprintf("%q is not a valid binary digit", string(val[i]))}
			}
		}
	case JSONOID, JSONBOID:
		if !json.Valid([]byte(val)) {
			return &Error{Code: CodeInvalidTextRepresentation, Message: fmt.Sprintf("invalid input syntax for type %s", c.typeName(targetType))}
		}
	case TIMESTAMPOID, TIMESTAMPTZOID:
		switch strings.ToLower(trimmed) {
		case "now", "epoch", "infinity", "+infinity", "-infinity", "today", "tomorrow", "yesterday", "allballs":
			return nil
		}
		if !strings.ContainsAny(trimmed, "0123456789") {
			return &Error{Code: CodeInvalidDatetimeFormat, Message: fmt.Sprintf("invalid input syntax for type %s: %q", c.typeName(targetType), val)}
		}
	case INTERVALOID:
		switch strings.ToLower(trimmed) {
		case "infinity", "+infinity", "-infinity":
			return nil
		}
		if !strings.ContainsAny(trimmed, "0123456789") {
			return &Error{Code: CodeInvalidDatetimeFormat, Message: fmt.Sprintf("invalid input syntax for type interval: %q", val)}
		}
	default:
		if et := c.enumTypes[targetType]; et != nil {
			if et.labelMap[val] == nil {
				return &Error{Code: CodeInvalidTextRepresentation, Message: fmt.Sprintf("invalid input value for enum %s: %q", c.typeName(targetType), val)}
			}
		} else if bt := c.typeByOID[targetType]; bt != nil && bt.Type == 'c' {
			if len(trimmed) < 2 || trimmed[0] != '(' || trimmed[len(trimmed)-1] != ')' {
				return &Error{Code: CodeInvalidTextRepresentation, Message: fmt.Sprintf("malformed record literal: %q", val)}
			}
		}
	}
	return nil
}

// parsePGInteger parses an integer literal using PostgreSQL 17 input syntax:
// optional +/- sign, optional 0x/0o/0b base prefix, and underscore digit
// separators (matching src/backend/utils/adt/numutils.c pg_strtoint64_safe).
func parsePGInteger(s string) (int64, error) {
	if s == "" {
		return 0, strconv.ErrSyntax
	}
	neg := false
	if s[0] == '+' || s[0] == '-' {
		neg = s[0] == '-'
		s = s[1:]
	}
	if s == "" {
		return 0, strconv.ErrSyntax
	}

	base := 10
	allowLeadingUnderscore := false
	if len(s) >= 2 && s[0] == '0' {
		switch s[1] {
		case 'x', 'X':
			base = 16
			s = s[2:]
			allowLeadingUnderscore = true
		case 'o', 'O':
			base = 8
			s = s[2:]
			allowLeadingUnderscore = true
		case 'b', 'B':
			base = 2
			s = s[2:]
			allowLeadingUnderscore = true
		}
	}
	if s == "" {
		return 0, strconv.ErrSyntax
	}

	isDigit := func(ch byte) bool {
		switch base {
		case 2:
			return ch == '0' || ch == '1'
		case 8:
			return ch >= '0' && ch <= '7'
		case 10:
			return ch >= '0' && ch <= '9'
		case 16:
			return (ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'f') || (ch >= 'A' && ch <= 'F')
		}
		return false
	}

	var buf strings.Builder
	buf.Grow(len(s) + 1)
	if neg {
		buf.WriteByte('-')
	}
	digits := 0
	prevUnderscore := false
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if ch == '_' {
			if prevUnderscore || (digits == 0 && !allowLeadingUnderscore) {
				return 0, strconv.ErrSyntax
			}
			prevUnderscore = true
			continue
		}
		if !isDigit(ch) {
			return 0, strconv.ErrSyntax
		}
		buf.WriteByte(ch)
		digits++
		prevUnderscore = false
	}
	if digits == 0 || prevUnderscore {
		return 0, strconv.ErrSyntax
	}
	return strconv.ParseInt(buf.String(), base, 64)
}

// validateNumericLiteral validates a numeric input literal using PostgreSQL 17
// rules (src/backend/utils/adt/numeric.c set_var_from_str /
// set_var_from_non_decimal_integer_str): special values (NaN/Inf), optional
// +/- sign, 0x/0o/0b non-decimal integers, and underscore digit separators.
func validateNumericLiteral(raw, trimmed string) error {
	switch strings.ToLower(trimmed) {
	case "nan", "infinity", "+infinity", "-infinity", "inf", "+inf", "-inf":
		return nil
	}
	s := trimmed
	if len(s) > 0 && (s[0] == '+' || s[0] == '-') {
		s = s[1:]
	}
	if s == "" {
		return &Error{Code: CodeInvalidTextRepresentation, Message: fmt.Sprintf("invalid input syntax for type numeric: %q", raw)}
	}
	// Non-decimal integer forms: 0x/0o/0b with optional underscore separators.
	if len(s) >= 2 && s[0] == '0' && (s[1] == 'x' || s[1] == 'X' || s[1] == 'o' || s[1] == 'O' || s[1] == 'b' || s[1] == 'B') {
		base := 16
		switch s[1] {
		case 'o', 'O':
			base = 8
		case 'b', 'B':
			base = 2
		}
		rest := s[2:]
		if rest == "" {
			return &Error{Code: CodeInvalidTextRepresentation, Message: fmt.Sprintf("invalid input syntax for type numeric: %q", raw)}
		}
		digits := 0
		prevUnderscore := false
		for i := 0; i < len(rest); i++ {
			ch := rest[i]
			if ch == '_' {
				if prevUnderscore {
					return &Error{Code: CodeInvalidTextRepresentation, Message: fmt.Sprintf("invalid input syntax for type numeric: %q", raw)}
				}
				prevUnderscore = true
				continue
			}
			valid := false
			switch base {
			case 2:
				valid = ch == '0' || ch == '1'
			case 8:
				valid = ch >= '0' && ch <= '7'
			case 16:
				valid = (ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'f') || (ch >= 'A' && ch <= 'F')
			}
			if !valid {
				return &Error{Code: CodeInvalidTextRepresentation, Message: fmt.Sprintf("invalid input syntax for type numeric: %q", raw)}
			}
			digits++
			prevUnderscore = false
		}
		if digits == 0 || prevUnderscore {
			return &Error{Code: CodeInvalidTextRepresentation, Message: fmt.Sprintf("invalid input syntax for type numeric: %q", raw)}
		}
		return nil
	}

	mantissa := s
	expStr := ""
	if idx := strings.IndexAny(s, "eE"); idx >= 0 {
		mantissa = s[:idx]
		expStr = s[idx+1:]
		if expStr == "" {
			return &Error{Code: CodeInvalidTextRepresentation, Message: fmt.Sprintf("invalid input syntax for type numeric: %q", raw)}
		}
	}
	digitsBefore := 0
	digitsAfter := 0
	seenDot := false
	prevDigit := false
	prevUnderscore := false
	for i := 0; i < len(mantissa); i++ {
		ch := mantissa[i]
		if ch == '.' {
			if seenDot || prevUnderscore {
				return &Error{Code: CodeInvalidTextRepresentation, Message: fmt.Sprintf("invalid input syntax for type numeric: %q", raw)}
			}
			seenDot = true
			prevDigit = false
			continue
		}
		if ch == '_' {
			if !prevDigit || prevUnderscore {
				return &Error{Code: CodeInvalidTextRepresentation, Message: fmt.Sprintf("invalid input syntax for type numeric: %q", raw)}
			}
			prevUnderscore = true
			prevDigit = false
			continue
		}
		if ch < '0' || ch > '9' {
			return &Error{Code: CodeInvalidTextRepresentation, Message: fmt.Sprintf("invalid input syntax for type numeric: %q", raw)}
		}
		if seenDot {
			digitsAfter++
		} else {
			digitsBefore++
		}
		prevDigit = true
		prevUnderscore = false
	}
	if digitsBefore+digitsAfter == 0 || prevUnderscore {
		return &Error{Code: CodeInvalidTextRepresentation, Message: fmt.Sprintf("invalid input syntax for type numeric: %q", raw)}
	}
	if expStr != "" {
		es := expStr
		expNeg := false
		if es[0] == '+' || es[0] == '-' {
			expNeg = es[0] == '-'
			es = es[1:]
		}
		if es == "" {
			return &Error{Code: CodeInvalidTextRepresentation, Message: fmt.Sprintf("invalid input syntax for type numeric: %q", raw)}
		}
		var cleaned strings.Builder
		if expNeg {
			cleaned.WriteByte('-')
		}
		expDigits := 0
		expPrevUnderscore := false
		for i := 0; i < len(es); i++ {
			ch := es[i]
			if ch == '_' {
				if expDigits == 0 || expPrevUnderscore {
					return &Error{Code: CodeInvalidTextRepresentation, Message: fmt.Sprintf("invalid input syntax for type numeric: %q", raw)}
				}
				expPrevUnderscore = true
				continue
			}
			if ch < '0' || ch > '9' {
				return &Error{Code: CodeInvalidTextRepresentation, Message: fmt.Sprintf("invalid input syntax for type numeric: %q", raw)}
			}
			cleaned.WriteByte(ch)
			expDigits++
			expPrevUnderscore = false
		}
		if expDigits == 0 || expPrevUnderscore {
			return &Error{Code: CodeInvalidTextRepresentation, Message: fmt.Sprintf("invalid input syntax for type numeric: %q", raw)}
		}
		exp, err := strconv.ParseInt(cleaned.String(), 10, 64)
		if err != nil {
			if errors.Is(err, strconv.ErrRange) {
				return &Error{Code: CodeNumericValueOutOfRange, Message: "value overflows numeric format"}
			}
			return &Error{Code: CodeInvalidTextRepresentation, Message: fmt.Sprintf("invalid input syntax for type numeric: %q", raw)}
		}
		if exp > 131072 || exp < -16383 {
			return &Error{Code: CodeNumericValueOutOfRange, Message: "value overflows numeric format"}
		}
	}
	return nil
}

// isPlainNonNegNumeric reports whether s can be printed bare as a numeric
// constant without quoting (plain non-negative decimal/scientific notation
// without underscores, base prefixes, or special tokens like NaN/Infinity).
func isPlainNonNegNumeric(s string) bool {
	if s == "" || (s[0] != '.' && (s[0] < '0' || s[0] > '9')) {
		return false
	}
	hasDigit := false
	seenDot := false
	seenExp := false
	for i := 0; i < len(s); i++ {
		ch := s[i]
		switch {
		case ch >= '0' && ch <= '9':
			hasDigit = true
		case ch == '.':
			if seenDot || seenExp {
				return false
			}
			seenDot = true
		case ch == 'e' || ch == 'E':
			if seenExp || !hasDigit || i+1 >= len(s) {
				return false
			}
			seenExp = true
			if s[i+1] == '+' || s[i+1] == '-' {
				i++
				if i+1 >= len(s) {
					return false
				}
			}
		default:
			return false
		}
	}
	return hasDigit
}

// checkExecuteStmt validates an EXECUTE against the session's prepared
// statements: the statement exists, and its arguments match the parameter
// count and coerce to the parameter types.
func (c *Catalog) checkExecuteStmt(execStmt *nodes.ExecuteStmt) (*preparedStmt, error) {
	prep, exists := c.preparedStmts[execStmt.Name]
	if !exists || prep == nil {
		return nil, &Error{
			Code:    CodeInvalidSQLStatementName,
			Message: fmt.Sprintf("prepared statement %q does not exist", execStmt.Name),
		}
	}
	// pg: src/backend/commands/prepare.c — ExecuteQuery wraps EvaluateParams
	// inside `if (entry->plansource->num_params > 0)`, so PostgreSQL 17 ignores
	// trailing EXECUTE arguments when a prepared statement has 0 parameters
	// (verified against PostgreSQL 17 in TestSimulationCausesOracle.tape:1959-1961).
	if prep.numParams == 0 {
		return prep, nil
	}
	gotParams := 0
	if execStmt.Params != nil {
		gotParams = len(execStmt.Params.Items)
	}
	if gotParams != prep.numParams {
		return nil, &Error{
			Code:    CodeSyntaxError,
			Message: fmt.Sprintf("wrong number of parameters for prepared statement %q", execStmt.Name),
		}
	}
	if execStmt.Params == nil {
		return prep, nil
	}
	for i, item := range execStmt.Params.Items {
		pExpr, perr := c.analyzeUtilityExpr(item, clauseExecuteParam, nil, false)
		if perr != nil {
			if c.unknownOnSnapshot(perr) {
				if err := c.writtenArgs(item, func(n nodes.Node) (AnalyzedExpr, error) {
					return c.analyzeUtilityExpr(n, clauseExecuteParam, nil, false)
				}); err != nil {
					return nil, err
				}
				continue
			}
			return nil, perr
		}
		if i < len(prep.argTypes) && prep.argTypes[i] != 0 && pExpr != nil {
			if pExpr.exprType() == UNKNOWNOID {
				if ce, isConst := pExpr.(*ConstExpr); isConst && !ce.IsNull {
					if lerr := c.validateLiteralForType(ce.Value, prep.argTypes[i]); lerr != nil {
						return nil, lerr
					}
				}
			}
			if _, cerr := c.coerceToTargetType(pExpr, pExpr.exprType(), prep.argTypes[i], 'a'); cerr != nil {
				return nil, cerr
			}
		}
	}
	return prep, nil
}

// checkCreateAsCollations refuses a column of a collatable type that has no
// collation, as one whose inputs' implicit collations conflict (a UNION of
// two collations, c || d) has none, under the name the INTO list gives it.
// A statement that runs its query with data (planned) checks the columns
// the planner produces, which may simplify a CASE, a COALESCE or a SQL
// function call down to one input and its collation; a query holding any of
// those is not judged then.
//
// pg: src/backend/commands/createas.c — intorel_startup, create_ctas_nodata
// pg: src/backend/optimizer/util/clauses.c — eval_const_expressions, inline_function
func (c *Catalog) checkCreateAsCollations(q *Query, into *nodes.IntoClause, planned bool) error {
	if q == nil || planned && c.queryMaySimplify(q) {
		return nil
	}
	var names []string
	if into.ColNames != nil {
		names = stringListItems(into.ColNames)
	}
	for i, te := range nonJunkTargetEntries(q.TargetList) {
		if !c.lacksCollation(&queryLevels{query: q}, te.Expr) {
			continue
		}
		name := te.ResName
		if i < len(names) {
			name = names[i]
		}
		return &Error{Code: CodeIndeterminateCollation,
			Message: fmt.Sprintf("no collation was derived for column %q with collatable type %s", name, c.formatType(te.Expr.exprType(), te.Expr.exprTypMod()))}
	}
	return nil
}

// checkSearchCycleRewrite refuses a query the rewriter cannot expand: a
// recursive WITH query with SEARCH or CYCLE whose right-hand SELECT reads it
// below its top level, in a subquery. The rewriter expands every WITH of the
// query, of its subqueries and of the views it reads.
//
// pg: src/backend/rewrite/rewriteSearchCycle.c:407 (REL_18_7) — rewriteSearchAndCycle
// pg: src/backend/rewrite/rewriteHandler.c — fireRIRrules
func (c *Catalog) checkSearchCycleRewrite(q *Query) error {
	var err error
	views := map[uint32]bool{}
	var visit func(q *Query)
	visit = func(q *Query) {
		if q == nil || err != nil {
			return
		}
		for _, cte := range q.CTEList {
			if (cte.Search != nil || cte.Cycle != nil) && cte.Query != nil && cte.Query.RArg != nil &&
				!slices.ContainsFunc(cte.Query.RArg.RangeTable, func(r *RangeTableEntry) bool {
					return r.Kind == RTECTE && r.selfReference && r.CTEName == cte.Name
				}) {
				err = &Error{Code: CodeFeatureNotSupported, Message: fmt.Sprintf("with a SEARCH or CYCLE clause, the recursive reference to WITH query %q must be at the top level of its right-hand SELECT", cte.Name)}
				return
			}
		}
		walkQueryParts(q, func(r *RangeTableEntry) {
			if r.Kind != RTERelation || views[r.RelOID] {
				return
			}
			if rel := c.relationByOID[r.RelOID]; rel != nil && rel.RelKind == 'v' {
				views[r.RelOID] = true
				visit(rel.AnalyzedQuery)
			}
		}, func(e AnalyzedExpr) {
			WalkAnalyzedExpr(e, func(x AnalyzedExpr) bool {
				if sl, ok := x.(*SubLinkExpr); ok {
					visit(sl.SubQuery)
				}
				return true
			})
		}, visit)
	}
	visit(q)
	return err
}

// checkViewRewrite refuses a query the rewriter cannot expand for its views:
// one whose views lead back to a view being expanded (42P17), or, while
// restrict_nonsystem_relation_kind names view, one that reads a view a user
// made (55000). Each view of the range table is expanded in turn, then the
// WITH queries and the subqueries of expressions; a view's query is expanded
// with the view on the stack.
//
// pg: src/backend/rewrite/rewriteHandler.c — fireRIRrules, ApplyRetrieveRule
func (c *Catalog) checkViewRewrite(q *Query) error {
	restricted := c.viewsRestricted()
	done := map[uint32]bool{}
	var active []uint32
	var expand func(q *Query) error
	expandExprs := func(q *Query) error {
		var err error
		walkQueryParts(q, nil, func(e AnalyzedExpr) {
			WalkAnalyzedExpr(e, func(x AnalyzedExpr) bool {
				if sl, ok := x.(*SubLinkExpr); ok && err == nil {
					err = expand(sl.SubQuery)
					return false
				}
				return err == nil
			})
		}, func(*Query) {})
		return err
	}
	expand = func(q *Query) error {
		if q == nil {
			return nil
		}
		for _, r := range q.RangeTable {
			if r.Kind == RTESubquery {
				if err := expand(r.Subquery); err != nil {
					return err
				}
				continue
			}
			if r.Kind != RTERelation {
				continue
			}
			rel := c.relationByOID[r.RelOID]
			if rel == nil || rel.RelKind != 'v' || done[rel.OID] {
				if rel != nil && rel.RelKind == 'v' && restricted {
					return errRestrictedView(rel.Name)
				}
				continue
			}
			if slices.Contains(active, rel.OID) {
				return &Error{Code: CodeInvalidObjectDefinition, Message: fmt.Sprintf("infinite recursion detected in rules for relation %q", rel.Name)}
			}
			if restricted {
				return errRestrictedView(rel.Name)
			}
			active = append(active, rel.OID)
			err := expand(rel.AnalyzedQuery)
			active = active[:len(active)-1]
			if err != nil {
				return err
			}
			done[rel.OID] = true
		}
		for _, side := range []*Query{q.LArg, q.RArg} {
			if err := expand(side); err != nil {
				return err
			}
		}
		for _, cte := range q.CTEList {
			if err := expand(cte.Query); err != nil {
				return err
			}
		}
		return expandExprs(q)
	}
	return expand(q)
}

// viewsRestricted reports whether the session's
// restrict_nonsystem_relation_kind names view.
//
// pg: src/backend/tcop/postgres.c — check_restrict_nonsystem_relation_kind
func (c *Catalog) viewsRestricted() bool {
	v, ok := c.sessionSettings[gucKey("restrict_nonsystem_relation_kind")]
	if !ok || v == untrackedSetting {
		return false
	}
	for _, kind := range strings.Split(strings.Trim(v, "'\""), ",") {
		if strings.EqualFold(strings.TrimSpace(kind), "view") {
			return true
		}
	}
	return false
}

// errRestrictedView refuses to read a view a user made while
// restrict_nonsystem_relation_kind names view.
//
// pg: src/backend/rewrite/rewriteHandler.c — ApplyRetrieveRule
func errRestrictedView(name string) error {
	return &Error{Code: CodeObjectNotInPrerequisiteState, Message: fmt.Sprintf("access to non-system view %q is restricted", name)}
}

// queryMaySimplify reports whether q, or a query under it, holds an
// expression the planner may reduce to one of its inputs: a CASE whose test
// or operand, or a COALESCE one of whose arguments, folds to a constant, or
// a call of a SQL function, which it may inline. LEAST and GREATEST fold
// only when every argument does.
//
// pg: src/backend/optimizer/util/clauses.c — eval_const_expressions, inline_function
func (c *Catalog) queryMaySimplify(q *Query) bool {
	found := false
	sqlRoutine := func(oid uint32) bool {
		if up := c.userProcs[oid]; up != nil {
			return up.Language == "sql"
		}
		p := c.procByOID[oid]
		return p != nil && p.Lang == sqlLanguageOID
	}
	var visit func(q *Query)
	visit = func(q *Query) {
		if q == nil || found {
			return
		}
		walk := func(e AnalyzedExpr) {
			WalkAnalyzedExpr(e, func(x AnalyzedExpr) bool {
				switch v := x.(type) {
				case *CaseExprQ:
					// A test the planner folds to a constant picks a branch.
					for _, w := range v.When {
						if w != nil && foldsToConstant(w.Condition) {
							found = true
						}
					}
					found = found || v.Arg != nil && foldsToConstant(v.Arg)
				case *CoalesceExprQ:
					found = found || slices.ContainsFunc(v.Args, foldsToConstant)
				case *FuncCallExpr:
					found = found || sqlRoutine(v.FuncOID)
				case *OpExpr:
					if op := c.operByOID[v.OpOID]; op != nil {
						found = found || sqlRoutine(op.Code)
					}
				case *SubLinkExpr:
					visit(v.SubQuery)
				}
				return !found
			})
		}
		// walkQueryParts reaches the target list, the WITH queries and both
		// sides of a set operation once each.
		walkQueryParts(q, nil, walk, visit)
	}
	visit(q)
	return found
}

// foldsToConstant reports whether e reads no column, parameter or
// subquery, so that eval_const_expressions may fold it to a constant.
func foldsToConstant(e AnalyzedExpr) bool {
	if e == nil {
		return false
	}
	folds := true
	WalkAnalyzedExpr(e, func(x AnalyzedExpr) bool {
		switch x.(type) {
		case *VarExpr, *ParamExpr, *SubLinkExpr, *AggExpr, *WindowFuncExpr:
			folds = false
		}
		return folds
	})
	return folds
}
