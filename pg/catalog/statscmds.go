package catalog

import (
	"fmt"
	"slices"

	nodes "github.com/bytebase/omni/pg/ast"
)

// statsMaxDimensions is the most columns and expressions a statistics object
// may be defined on.
//
// pg: src/include/statistics/statistics.h — STATS_MAX_DIMENSIONS
const statsMaxDimensions = 8

// CreateStatistics checks a CREATE STATISTICS statement as PostgreSQL does:
// its one table, the expressions read against it, and the columns and
// expressions the object is defined on, a virtual generated column or a
// system column among them. The catalog keeps no statistics object, so it
// cannot find the name taken (42710), and under IF NOT EXISTS, where a taken
// name skips the statement, it makes none of the checks that follow that
// lookup. Before 14 it takes simple column references alone
// (createColumnStatistics).
//
// pg: src/backend/tcop/utility.c:1878 (REL_18_7) — ProcessUtilitySlow (T_CreateStatsStmt)
// pg: src/backend/parser/parse_utilcmd.c:3163 (REL_18_7) — transformStatsStmt
// pg: src/backend/commands/statscmds.c:69 (REL_18_7) — CreateStatistics
func (c *Catalog) CreateStatistics(stmt *nodes.CreateStatsStmt) error {
	if stmt.Relations == nil || len(stmt.Relations.Items) != 1 {
		return &Error{Code: CodeFeatureNotSupported, Message: "only a single relation is allowed in CREATE STATISTICS"}
	}
	rv, ok := stmt.Relations.Items[0].(*nodes.RangeVar)
	if !ok {
		return &Error{Code: CodeFeatureNotSupported, Message: "CREATE STATISTICS only supports relation names in the FROM clause"}
	}
	// PostgreSQL analyzes the statistics' expressions on the catalog first,
	// so an expression it refuses there is refused with its own code; the
	// catalog keeps no columns of a system catalog to analyze them on.
	// pg: src/backend/commands/statscmds.c — CreateStatistics
	if c.protectedSystemCatalog(rv.Schemaname, rv.Relname) {
		return errSystemCatalog(rv.Relname)
	}
	_, rel, err := c.findRelation(rv.Schemaname, rv.Relname)
	if err != nil {
		return err
	}

	var elems []*nodes.StatsElem
	if stmt.Exprs != nil {
		for _, item := range stmt.Exprs.Items {
			if elem, ok := item.(*nodes.StatsElem); ok {
				elems = append(elems, elem)
			}
		}
	}
	// An expression naming what a snapshot may not hold counts as one, of
	// no type the catalog knows.
	analyzed := make([]AnalyzedExpr, len(elems))
	written := make([][]AnalyzedExpr, len(elems)) // what an expression kept as written reads
	unknown := 0
	for i, elem := range elems {
		if elem.Expr == nil || !c.release.statisticsExpressions {
			continue
		}
		if analyzed[i], err = c.analyzeStatsExpr(elem.Expr, rel); err != nil {
			if !c.unknownOnSnapshot(err) {
				return err
			}
			if written[i], err = c.writtenReads(elem.Expr, func(n nodes.Node) (AnalyzedExpr, error) {
				return c.analyzeStatsExpr(n, rel)
			}); err != nil {
				return err
			}
			unknown++
		}
	}

	switch rel.RelKind {
	case 'r', 'm', 'f', 'p':
	default:
		return &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf("cannot define statistics for relation %q", rel.Name)}
	}
	if stmt.Defnames != nil {
		if schemaName, _ := qualifiedName(stmt.Defnames); schemaName != "" {
			if _, err := c.creationSchema(schemaName); err != nil {
				return err
			}
		}
	}
	if stmt.IfNotExists {
		return nil
	}
	if !c.release.statisticsExpressions {
		return c.createColumnStatistics(stmt, rel, elems)
	}

	if len(elems) > statsMaxDimensions {
		return &Error{Code: CodeTooManyColumns, Message: fmt.Sprintf("cannot have more than %d columns in statistics", statsMaxDimensions)}
	}
	systemRefusal := &Error{Code: CodeFeatureNotSupported, Message: "statistics creation on system columns is not supported"}
	virtualRefusal := &Error{Code: CodeFeatureNotSupported, Message: "statistics creation on virtual generated columns is not supported"}
	isVirtual := func(attnum int16) bool {
		ci := indexOfAttNum(rel, attnum)
		return ci >= 0 && rel.Columns[ci].Generated == 'v'
	}
	var attnums []int16
	var exprs []AnalyzedExpr
	for i, elem := range elems {
		if elem.Expr == nil {
			ci, ok := rel.colByName[elem.Name]
			switch {
			case !ok && hasSystemColumn(rel, elem.Name):
				return systemRefusal
			case !ok:
				return errUndefinedColumn(elem.Name)
			case rel.Columns[ci].Generated == 'v':
				return virtualRefusal
			}
			if err := c.checkStatisticsColumnType(rel.Columns[ci]); err != nil {
				return err
			}
			attnums = append(attnums, rel.Columns[ci].AttNum)
			continue
		}
		if analyzed[i] == nil {
			// Two expressions kept as written alike are one expression twice.
			for j := range i {
				if elems[j].Expr != nil && analyzed[j] == nil && c.writtenText(elems[j].Expr) == c.writtenText(elem.Expr) {
					return &Error{Code: CodeDuplicateColumn, Message: "duplicate expression in statistics definition"}
				}
			}
			for _, e := range writtenVars(written[i]) {
				if v, ok := e.(*VarExpr); ok && v.LevelsUp == 0 {
					switch {
					case v.AttNum <= 0:
						return systemRefusal
					case isVirtual(v.AttNum):
						return virtualRefusal
					}
				}
			}
			continue
		}
		if v, ok := analyzed[i].(*VarExpr); ok && v.LevelsUp == 0 {
			switch {
			case v.AttNum <= 0:
				return systemRefusal
			case isVirtual(v.AttNum):
				return virtualRefusal
			}
			if ci := indexOfAttNum(rel, v.AttNum); ci >= 0 {
				if err := c.checkStatisticsColumnType(rel.Columns[ci]); err != nil {
					return err
				}
			}
			attnums = append(attnums, v.AttNum)
			continue
		}
		// pull_varattnos reads the expression's columns in attribute number
		// order, so a system column or the whole row is found first.
		read := make(map[int16]bool)
		system := false
		WalkAnalyzedExpr(analyzed[i], func(e AnalyzedExpr) bool {
			if v, ok := e.(*VarExpr); ok && v.LevelsUp == 0 {
				read[v.AttNum] = true
				system = system || v.AttNum <= 0
			}
			return true
		})
		if system {
			return systemRefusal
		}
		for _, col := range rel.Columns {
			if read[col.AttNum] && col.Generated == 'v' {
				return virtualRefusal
			}
		}
		// The expression's type must be one the statistics can store: not an
		// anonymous record, and a collatable one only with a collation.
		// pg: src/backend/commands/statscmds.c:350 (REL_18_7) — CreateStatistics
		typeOID := analyzed[i].exprType()
		if err := c.checkAttributeType("", typeOID, c.typeCollation(typeOID) != 0 && c.collationConflicts(analyzed[i]), nil, false); err != nil {
			return err
		}
		// Statistics on one expression are the plain ones, which need no
		// ordering.
		if len(elems) > 1 && !c.statisticsSortable(typeOID) {
			return &Error{Code: CodeFeatureNotSupported, Message: fmt.Sprintf("expression cannot be used in multivariate statistics because its type %s has no default btree operator class", c.typeName(typeOID))}
		}
		exprs = append(exprs, analyzed[i])
	}

	if len(elems) == 1 && len(exprs)+unknown == 1 && stmt.StatTypes != nil && len(stmt.StatTypes.Items) > 0 {
		return &Error{Code: CodeFeatureNotSupported, Message: "when building statistics on a single expression, statistics kinds may not be specified"}
	}
	if err := checkStatisticsKinds(stmt.StatTypes); err != nil {
		return err
	}
	if len(elems) < 2 && len(exprs)+unknown != 1 {
		return errStatisticsTooFewColumns()
	}
	if err := checkStatisticsDuplicateColumns(attnums); err != nil {
		return err
	}
	for i, e := range exprs {
		if slices.ContainsFunc(exprs[i+1:], func(o AnalyzedExpr) bool { return exprEqual(e, o) }) {
			return &Error{Code: CodeDuplicateColumn, Message: "duplicate expression in statistics definition"}
		}
	}
	// pg: src/backend/commands/statscmds.c — CreateStatistics (recordDependencyOnSingleRelExpr)
	for _, e := range analyzed {
		if err := c.checkExprReferences(e); err != nil {
			return err
		}
	}
	return nil
}

// createColumnStatistics checks the columns a statistics object is defined
// on before 14, when they must be simple column references: each is read in
// turn, refused unread when it is anything else (0A000), and must exist, not
// be a system column, and have a type with a default btree operator class,
// before it is counted; then come the number of columns, their duplicates
// and the statistics kinds.
//
// pg: src/backend/commands/statscmds.c:200 (REL_12_22) — CreateStatistics
func (c *Catalog) createColumnStatistics(stmt *nodes.CreateStatsStmt, rel *Relation, elems []*nodes.StatsElem) error {
	var attnums []int16
	for _, elem := range elems {
		name := elem.Name
		if name == "" {
			// A column in parentheses is the same column reference.
			ref, _ := elem.Expr.(*nodes.ColumnRef)
			if ref == nil || ref.Fields == nil || len(ref.Fields.Items) != 1 {
				return &Error{Code: CodeFeatureNotSupported, Message: "only simple column references are allowed in CREATE STATISTICS"}
			}
			field, _ := ref.Fields.Items[0].(*nodes.String)
			if field == nil {
				return &Error{Code: CodeFeatureNotSupported, Message: "only simple column references are allowed in CREATE STATISTICS"}
			}
			name = field.Str
		}
		ci, ok := rel.colByName[name]
		switch {
		case !ok && hasSystemColumn(rel, name):
			return &Error{Code: CodeFeatureNotSupported, Message: "statistics creation on system columns is not supported"}
		case !ok:
			return errUndefinedColumn(name)
		}
		if err := c.checkStatisticsColumnType(rel.Columns[ci]); err != nil {
			return err
		}
		if len(attnums) >= statsMaxDimensions {
			return &Error{Code: CodeTooManyColumns, Message: fmt.Sprintf("cannot have more than %d columns in statistics", statsMaxDimensions)}
		}
		attnums = append(attnums, rel.Columns[ci].AttNum)
	}
	if len(attnums) < 2 {
		return errStatisticsTooFewColumns()
	}
	if err := checkStatisticsDuplicateColumns(attnums); err != nil {
		return err
	}
	return checkStatisticsKinds(stmt.StatTypes)
}

// statisticsSortable reports whether multivariate statistics can sort values
// of type typ: it has a default btree operator class. A snapshot holds no
// operator classes, so there any type is taken.
//
// pg: src/backend/commands/statscmds.c — CreateStatistics (lookup_type_cache TYPECACHE_LT_OPR)
func (c *Catalog) statisticsSortable(typ uint32) bool {
	return c.snapshot || c.hasOrderingOp(typ, "<")
}

// checkStatisticsColumnType refuses a column whose type has no default
// btree operator class.
//
// pg: src/backend/commands/statscmds.c — CreateStatistics
func (c *Catalog) checkStatisticsColumnType(col *Column) error {
	if c.statisticsSortable(col.TypeOID) {
		return nil
	}
	return &Error{Code: CodeFeatureNotSupported, Message: fmt.Sprintf("column %q cannot be used in statistics because its type %s has no default btree operator class", col.Name, c.typeName(col.TypeOID))}
}

// checkStatisticsKinds refuses a statistics kind PostgreSQL does not know.
//
// pg: src/backend/commands/statscmds.c — CreateStatistics
func checkStatisticsKinds(kinds *nodes.List) error {
	if kinds == nil {
		return nil
	}
	for _, item := range kinds.Items {
		kind, _ := item.(*nodes.String)
		if kind == nil {
			continue
		}
		switch kind.Str {
		case "ndistinct", "dependencies", "mcv":
		default:
			return &Error{Code: CodeSyntaxError, Message: fmt.Sprintf("unrecognized statistics kind %q", kind.Str)}
		}
	}
	return nil
}

func errStatisticsTooFewColumns() error {
	return errInvalidObjectDefinition("extended statistics require at least 2 columns")
}

// checkStatisticsDuplicateColumns refuses a column named twice.
//
// pg: src/backend/commands/statscmds.c — CreateStatistics
func checkStatisticsDuplicateColumns(attnums []int16) error {
	seen := make(map[int16]bool, len(attnums))
	for _, attnum := range attnums {
		if seen[attnum] {
			return &Error{Code: CodeDuplicateColumn, Message: "duplicate column name in statistics definition"}
		}
		seen[attnum] = true
	}
	return nil
}

// analyzeStatsExpr analyzes an expression a statistics object is defined on
// against rel, whose system columns it may read, under
// EXPR_KIND_STATS_EXPRESSION: no subqueries, aggregates, window functions or
// set-returning functions.
//
// pg: src/backend/parser/parse_utilcmd.c:3199 (REL_18_7) — transformStatsStmt
// pg: src/backend/parser/parse_agg.c — check_agglevels_and_constraints
func (c *Catalog) analyzeStatsExpr(expr nodes.Node, rel *Relation) (AnalyzedExpr, error) {
	analyzed, err := c.utilityExprCtx(clauseStats, rel, true).transformExpr(expr)
	if err != nil {
		return nil, err
	}
	var refusal error
	WalkAnalyzedExpr(analyzed, func(e AnalyzedExpr) bool {
		switch v := e.(type) {
		case *SubLinkExpr:
			refusal = &Error{Code: CodeFeatureNotSupported, Message: "cannot use subquery in statistics expression"}
		case *AggExpr:
			refusal = &Error{Code: CodeGroupingError, Message: "aggregate functions are not allowed in statistics expressions"}
		case *WindowFuncExpr:
			refusal = &Error{Code: CodeWindowingError, Message: "window functions are not allowed in statistics expressions"}
		case *FuncCallExpr:
			if proc := c.procByOID[v.FuncOID]; proc != nil && proc.RetSet {
				refusal = &Error{Code: CodeFeatureNotSupported, Message: "set-returning functions are not allowed in statistics expressions"}
			}
		}
		return refusal == nil
	})
	if refusal != nil {
		return nil, refusal
	}
	return analyzed, nil
}

// alterStatistics checks ALTER STATISTICS ... SET STATISTICS. The catalog
// keeps no statistics object, so it checks what PostgreSQL checks before
// it looks one up, the target, then the schema the name gives; IF EXISTS
// lets the schema be missing, as it lets the object be.
//
// pg: src/backend/commands/statscmds.c — AlterStatistics
func (c *Catalog) alterStatistics(stmt *nodes.AlterStatsStmt) error {
	// -1 is the default setting, and DEFAULT parses as 0; anything lower
	// is refused.
	if stmt.Stxstattarget < -1 {
		return &Error{Code: CodeInvalidParameterValue, Message: fmt.Sprintf("statistics target %d is too low", stmt.Stxstattarget)}
	}
	if err := c.checkUnkeptObjectSchema(stmt.Defnames); err != nil {
		if stmt.MissingOk && missingObject(err) {
			schemaName, name := qualifiedName(stmt.Defnames)
			c.addWarning(CodeWarningSkip, fmt.Sprintf("statistics object \"%s.%s\" does not exist, skipping", schemaName, name))
			return nil
		}
		return err
	}
	return nil
}
