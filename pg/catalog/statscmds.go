package catalog

import (
	"fmt"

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
// lookup. A column type with no default btree operator class and two equal
// expressions are not refused.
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
	analyzed := make([]AnalyzedExpr, len(elems))
	for i, elem := range elems {
		if elem.Expr == nil {
			continue
		}
		if analyzed[i], err = c.analyzeStatsExpr(elem.Expr, rel); err != nil {
			return err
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
	exprs := 0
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
			attnums = append(attnums, rel.Columns[ci].AttNum)
			continue
		}
		if v, ok := analyzed[i].(*VarExpr); ok && v.LevelsUp == 0 {
			switch {
			case v.AttNum <= 0:
				return systemRefusal
			case isVirtual(v.AttNum):
				return virtualRefusal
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
		exprs++
	}

	if len(elems) == 1 && exprs == 1 && stmt.StatTypes != nil && len(stmt.StatTypes.Items) > 0 {
		return &Error{Code: CodeFeatureNotSupported, Message: "when building statistics on a single expression, statistics kinds may not be specified"}
	}
	if stmt.StatTypes != nil {
		for _, item := range stmt.StatTypes.Items {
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
	}
	if len(elems) < 2 && exprs != 1 {
		return errInvalidObjectDefinition("extended statistics require at least 2 columns")
	}
	seen := make(map[int16]bool, len(attnums))
	for _, attnum := range attnums {
		if seen[attnum] {
			return &Error{Code: CodeDuplicateColumn, Message: "duplicate column name in statistics definition"}
		}
		seen[attnum] = true
	}
	// pg: src/backend/commands/statscmds.c — CreateStatistics (recordDependencyOnSingleRelExpr)
	for _, e := range analyzed {
		if err := c.checkExprReferences(e); err != nil {
			return err
		}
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
	ac := &analyzeCtx{
		catalog:       c,
		query:         &Query{RangeTable: []*RangeTableEntry{c.buildRelationRTE(rel)}},
		systemColumns: true,
		opts:          AnalyzeOptions{DisallowParams: true},
	}
	analyzed, err := ac.transformExpr(expr)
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
