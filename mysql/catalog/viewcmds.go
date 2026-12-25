package catalog

import (
	"errors"
	"fmt"
	"strings"

	nodes "github.com/bytebase/omni/mysql/ast"
	"github.com/bytebase/omni/mysql/deparse"
)

// createView applies CREATE VIEW. source is the text the statement was parsed
// from, or "" when there is none (see deparseViewSelect). checkBody refuses a
// view body the engine rejects (a `?` parameter marker); it is true on the
// CREATE VIEW path (Exec) and false on a DefineView sync, whose body the engine
// already accepted.
func (c *Catalog) createView(stmt *nodes.CreateViewStmt, source string, checkBody bool) error {
	db, err := c.resolveDatabase(stmt.Name.Schema)
	if err != nil {
		return err
	}
	// A view body is judged before the view's name is looked up on the Exec
	// path: mysql:8.0.46 answers 1054 for a SELECT naming a column no relation
	// of the body has, even when the name already belongs to a table (1050) or
	// a view. A synced view's body is the engine's already, so it is not judged
	// here.
	analyzedQuery, bodyErr := c.analyzeViewBodyFor(stmt.Select, source, db, stmt.Name.Name)
	if checkBody && bodyErr != nil {
		return bodyErr
	}
	key := db.relationKey(stmt.Name.Name)
	// Tables and views share the same namespace in MySQL.
	if _, exists := db.Tables[key]; exists {
		return errDupTable(stmt.Name.Name)
	}
	if _, exists := db.Views[key]; exists {
		if !stmt.OrReplace {
			return errDupTable(stmt.Name.Name)
		}
	}

	// A `?` parameter marker is not allowed in a view body; MySQL rejects
	// CREATE VIEW with one. The grammar permits it (it is a LIMIT operand), so
	// the rejection lives here, not in the parser, and must fail Exec rather
	// than be swallowed as the analyzer's other failures are.
	if checkBody && stmt.Select != nil && containsParamMarker(stmt.Select) {
		return &Error{
			Code:     1351,
			SQLState: "HY000",
			Message:  "View's SELECT contains a '?' (parameter marker)",
		}
	}

	// MySQL always sets a definer. Default to `root`@`%` when not specified.
	definer := stmt.Definer
	if definer == "" {
		definer = "`root`@`%`"
	}

	// Resolve, rewrite, and deparse the SELECT to produce canonical definition.
	definition, ownBody, derivedCols := c.deparseViewSelect(stmt.Select, stmt.SelectText, source, db)

	// Use explicit column list if provided, otherwise derive from SELECT target list.
	hasExplicit := len(stmt.Columns) > 0
	viewCols := stmt.Columns
	if !hasExplicit {
		viewCols = derivedCols
	}
	if checkBody {
		if err := checkDuplicateViewColumns(viewCols); err != nil {
			return err
		}
	}
	columnMetadata, err := inferViewColumnMetadata(c, stmt.Select, viewCols, db, analyzedQuery)
	if err != nil {
		return err
	}

	algorithm := stmt.Algorithm
	if algorithm == "" {
		algorithm = "UNDEFINED"
	}
	sqlSecurity := stmt.SqlSecurity
	if sqlSecurity == "" {
		sqlSecurity = "DEFINER"
	}

	db.Views[key] = &View{
		Name:            c.storedName(stmt.Name.Name),
		Database:        db,
		Definition:      definition,
		ownBody:         ownBody,
		Algorithm:       algorithm,
		Definer:         definer,
		SqlSecurity:     sqlSecurity,
		CheckOption:     stmt.CheckOption,
		Columns:         viewCols,
		ColumnMetadata:  columnMetadata,
		ExplicitColumns: hasExplicit,
		AnalyzedQuery:   analyzedQuery,
		IsUpdatable:     inferViewUpdatable(stmt.Select, algorithm),
	}
	return nil
}

// analyzeViewBody analyzes a view body for the semantic IR lineage and SDL
// diff use, and reports the semantic failures MySQL's CREATE VIEW reports too.
// Failures in alias-bearing clauses (GROUP BY, HAVING, ORDER BY) and
// unsupported analyzer expressions leave the view without AnalyzedQuery rather
// than refusing a view the engine accepts.
func (c *Catalog) analyzeViewBody(sel *nodes.SelectStmt, source string) (*Query, error) {
	return c.analyzeViewBodyFor(sel, source, nil, "")
}

func (c *Catalog) analyzeViewBodyFor(sel *nodes.SelectStmt, source string, viewDB *Database, viewName string) (*Query, error) {
	if sel == nil {
		return nil, nil
	}
	body := collectViewBody(sel, source, c.queryNames())
	blocks := body.reachableBlocks()
	if err := c.validateViewBodyPreAnalysis(blocks, viewDB); err != nil {
		return nil, err
	}
	for _, block := range blocks {
		if err := viewBlockStar(block, source, c.queryNames()); err != nil {
			return nil, err
		}
	}
	savedValidating := c.validatingViewBody
	c.validatingViewBody = true
	q, err := c.analyzeSelectStmtIn(sel, nil, nil, body.reads, source)
	c.validatingViewBody = savedValidating
	if err != nil {
		var refusal *Error
		if errors.As(err, &refusal) {
			if refusal.Code == ErrNoSuchTable && !isSystemDatabaseTableErr(refusal) {
				return nil, refusal
			}
			// A relation of a database this session dropped: mysql:8.0.46
			// answers 1049 for CREATE VIEW, and a view reading one is
			// invalid. One the catalog never held may be one it was not
			// loaded with, so it is not taken for missing.
			if refusal.Code == ErrUnknownDatabase && c.droppedDatabase(refusal) {
				return nil, refusal
			}
			// A stored function's arguments are columns of the query, as a
			// builtin's are: mysql:8.0.46 answers 1054 for
			// SELECT db.f(nosuch) FROM t, and a view whose function reads a
			// dropped column is invalid.
			if refusal.Code == ErrNoSuchColumn && !isAliasBearingColumnErr(refusal) {
				return nil, refusal
			}
			switch refusal.Code {
			case ErrNoDefaultForField, ErrIllegalValueForType, ErrInvalidTypeForJSON, ErrInvalidCastToTimestampWithTimeZone, 1298:
				return nil, refusal
			}
		}
	}
	if postErr := validateViewBodyPostAnalysis(sel, blocks, viewName); postErr != nil {
		return nil, postErr
	}
	if err != nil {
		return nil, nil
	}
	return q, nil
}

// isAliasBearingColumnErr reports a column missing from a clause that may name
// a select-list alias instead.
func isAliasBearingColumnErr(ce *Error) bool {
	return strings.HasSuffix(ce.Message, "in 'group statement'") ||
		strings.HasSuffix(ce.Message, "in 'having clause'") ||
		strings.HasSuffix(ce.Message, "in 'order clause'")
}

// droppedDatabase reports whether an unknown database error names a database
// this session dropped (droppedDatabases).
func (c *Catalog) droppedDatabase(ce *Error) bool {
	rest, ok := strings.CutPrefix(ce.Message, "Unknown database '")
	if !ok {
		return false
	}
	name, ok := strings.CutSuffix(rest, "'")
	if !ok {
		return false
	}
	_, dropped := c.droppedDatabases[c.databaseKey(name)]
	return dropped
}

func isSystemDatabaseTableErr(ce *Error) bool {
	for _, sysDB := range []string{"'information_schema.", "'performance_schema.", "'mysql.", "'sys."} {
		if strings.Contains(strings.ToLower(ce.Message), sysDB) {
			return true
		}
	}
	return false
}

func checkDuplicateViewColumns(cols []string) error {
	seen := make(map[string]bool, len(cols))
	for _, col := range cols {
		key := toLower(col)
		if seen[key] {
			return errDupColumn(col)
		}
		seen[key] = true
	}
	return nil
}

// collectViewBody walks sel and computes the CTEs reachable from the view body.
func collectViewBody(sel *nodes.SelectStmt, source string, names queryNames) *viewBody {
	body := &viewBody{names: names, edges: map[*nodes.CommonTableExpr]map[*nodes.CommonTableExpr]bool{}}
	body.walk(sel, nil, nil, source)
	body.reach()
	return body
}

// reachableBlocks returns the query blocks MySQL resolves for this view body:
// the body's own blocks plus any CTEs reached from it.
func (v *viewBody) reachableBlocks() []*nodes.SelectStmt {
	out := make([]*nodes.SelectStmt, 0, len(v.blocks))
	for _, b := range v.blocks {
		if b.owner != nil && !v.reads[b.owner] {
			continue
		}
		out = append(out, b.block)
	}
	return out
}

// inspectBlockOwnNodes visits nodes belonging directly to block without
// descending into nested SelectStmt query blocks or CTE definitions.
func inspectBlockOwnNodes(block *nodes.SelectStmt, fn func(nodes.Node) bool) {
	nodes.Inspect(block, func(n nodes.Node) bool {
		switch e := n.(type) {
		case *nodes.SelectStmt:
			if e != block {
				return false
			}
		case *nodes.CommonTableExpr:
			return false
		}
		return fn(n)
	})
}

// validateViewBodyPreAnalysis checks view body restrictions that mysql:8.0.46
// enforces ahead of column/table resolution (INTO clause, VALUES row errors,
// LIMIT/NTILE variables, user variables, temporal literals, unknown functions,
// locking-clause table names).
func (c *Catalog) validateViewBodyPreAnalysis(blocks []*nodes.SelectStmt, viewDB *Database) error {
	currentDB := c.CurrentDatabase()
	for _, block := range blocks {
		if block.Into != nil {
			return errViewSelectClause("INTO")
		}
		if block.ValuesSource != nil {
			for _, row := range block.ValuesSource.Rows {
				if len(row) == 0 {
					return errEmptyRowInTVC()
				}
			}
			// The server fixes the values in order, so a column, which VALUES
			// has no table to resolve against (1054), before a DEFAULT answers
			// first.
		rows:
			for _, row := range block.ValuesSource.Rows {
				for _, item := range row {
					switch d := item.(type) {
					case *nodes.ColumnRef:
						break rows
					case *nodes.DefaultExpr:
						if d.Column == "" {
							return errDefaultAsValInTVC()
						}
					}
				}
			}
		}
		if block.Limit != nil {
			for _, op := range []nodes.ExprNode{block.Limit.Count, block.Limit.Offset} {
				switch e := op.(type) {
				case *nodes.ColumnRef:
					return errSPUndeclaredVar(e.Column)
				case *nodes.VariableRef:
					if !e.System {
						return errViewSelectVariable()
					}
				}
			}
		}
		var blockErr error
		inspectBlockOwnNodes(block, func(n nodes.Node) bool {
			if blockErr != nil {
				return false
			}
			switch e := n.(type) {
			case *nodes.VariableRef:
				if !e.System {
					blockErr = errViewSelectVariable()
					return false
				}
			case *nodes.TemporalLit:
				if err := validateTemporalLiteral(e); err != nil {
					blockErr = err
					return false
				}
			case *nodes.FuncCallExpr:
				if err := c.validateViewFuncExists(e, viewDB); err != nil {
					blockErr = err
					return false
				}
				if strings.EqualFold(e.Name, "ntile") && !e.SpacedParen && e.Schema == "" && len(e.Args) >= 1 {
					switch arg := e.Args[0].(type) {
					case *nodes.ColumnRef:
						blockErr = errSPUndeclaredVar(arg.Column)
						return false
					case *nodes.VariableRef:
						if !arg.System {
							blockErr = errViewSelectVariable()
							return false
						}
					}
				}
			}
			return true
		})
		if blockErr != nil {
			return blockErr
		}
		if err := validateBlockLocking(block, currentDB); err != nil {
			return err
		}
	}
	return nil
}

func (c *Catalog) validateViewFuncExists(fc *nodes.FuncCallExpr, viewDB *Database) error {
	if fc == nil || fc.Name == "" || c.loadingSDL {
		return nil
	}
	lower := toLower(fc.Name)
	if fc.Schema != "" {
		if isSystemDatabaseName(fc.Schema) {
			return nil
		}
		targetDB := c.GetDatabase(fc.Schema)
		if targetDB == nil || targetDB.Functions[lower] == nil {
			return errNoSuchFunction(fc.Schema + "." + fc.Name)
		}
		return nil
	}
	if fc.SpacedParen {
		return nil
	}
	if isBuiltinMySQLFunction(lower) {
		return nil
	}
	curDB := c.GetDatabase(c.CurrentDatabase())
	if curDB == nil {
		curDB = viewDB
	}
	if curDB != nil && curDB.Functions[lower] != nil {
		return nil
	}
	qualName := fc.Name
	if curDB != nil && curDB.Name != "" {
		qualName = curDB.Name + "." + fc.Name
	}
	return errNoSuchFunction(qualName)
}

func isSystemDatabaseName(name string) bool {
	switch toLower(name) {
	case "information_schema", "performance_schema", "mysql", "sys":
		return true
	default:
		return false
	}
}

func validateTemporalLiteral(lit *nodes.TemporalLit) error {
	if lit == nil {
		return nil
	}
	switch strings.ToUpper(lit.Type) {
	case "DATE":
		s := strings.TrimSpace(lit.Value)
		if s == "" || strings.ContainsAny(s, " \t\n\rTt") {
			return errWrongValue("DATE", lit.Value)
		}
		runs := countDigitRuns(s)
		if (runs == 1 && len(s) > 8) || runs > 3 {
			return errWrongValue("DATE", lit.Value)
		}
		p, ok := parseMySQLStringDateTime("date", 0, s, false)
		if !ok || p.allZero || p.month < 1 || p.day < 1 || p.day > daysInMonth(p.year, p.month) {
			return errWrongValue("DATE", lit.Value)
		}
	case "TIME":
		if _, _, _, _, _, ok := parseTimeValue(6, lit.Value, false, false); !ok {
			return errWrongValue("TIME", lit.Value)
		}
	case "TIMESTAMP":
		s := strings.TrimSpace(lit.Value)
		if s == "" || !hasDateTimeTimePart(s) {
			return errWrongValue("DATETIME", lit.Value)
		}
		p, ok := parseMySQLStringDateTime("datetime", 6, s, false)
		if !ok || p.allZero || p.month < 1 || p.day < 1 || p.day > daysInMonth(p.year, p.month) {
			return errWrongValue("DATETIME", lit.Value)
		}
	}
	return nil
}

func hasDateTimeTimePart(s string) bool {
	if strings.ContainsAny(s, " \t\n\rTt") {
		return true
	}
	runs := countDigitRuns(s)
	if runs <= 2 {
		// Compact digit string with optional fractional seconds:
		// YYYYMMDDhhmmss[.frac] or YYMMDDhhmmss[.frac].
		head := s
		if dot := strings.IndexByte(head, '.'); dot >= 0 {
			head = head[:dot]
		}
		return countDigitRuns(head) == 1 && len(head) >= 12
	}
	// Delimited without whitespace/T: a date-only value has at most 3 digit runs.
	return runs > 3
}

func validateBlockLocking(block *nodes.SelectStmt, currentDB string) error {
	clauses := make([]*nodes.ForUpdate, 0, 1+len(block.MoreLocking))
	if block.ForUpdate != nil {
		clauses = append(clauses, block.ForUpdate)
	}
	clauses = append(clauses, block.MoreLocking...)
	if len(clauses) == 0 {
		return nil
	}
	var relations map[string]bool
	for _, fu := range clauses {
		if fu == nil || len(fu.Tables) == 0 {
			continue
		}
		if relations == nil {
			relations = blockRelationNames(block)
		}
		for _, tbl := range fu.Tables {
			name := tbl.Name
			if tbl.Schema != "" {
				name = tbl.Schema + "." + tbl.Name
			}
			matched := relations[name]
			if !matched && tbl.Schema != "" && currentDB != "" && strings.EqualFold(tbl.Schema, currentDB) {
				matched = relations[tbl.Name]
			}
			if !matched {
				return errUnresolvedTableLock(tbl.Name)
			}
		}
	}
	return nil
}

// validateViewBodyPostAnalysis checks view body restrictions enforced after
// column/table resolution: window names & frames, top-level ROW() in target
// list, top-level DEFAULT(col) in view SELECT list, GROUPING() without WITH
// ROLLUP, and non-constant ESCAPE / AGAINST args.
func validateViewBodyPostAnalysis(sel *nodes.SelectStmt, blocks []*nodes.SelectStmt, viewName string) error {
	if viewName != "" {
		for _, outer := range viewOuterSelectBlocks(sel) {
			for _, item := range outer.TargetList {
				expr := item
				alias := ""
				if rt, ok := item.(*nodes.ResTarget); ok {
					expr = rt.Val
					alias = rt.Name
				}
				for {
					p, ok := expr.(*nodes.ParenExpr)
					if !ok {
						break
					}
					expr = p.Expr
				}
				if d, ok := expr.(*nodes.DefaultExpr); ok && d.Column != "" {
					if alias == "" {
						alias = "DEFAULT(" + d.Column + ")"
					}
					return errColumnAccessDenied("create view", alias, viewName)
				}
			}
		}
	}
	for _, block := range blocks {
		if err := validateBlockWindows(block); err != nil {
			return err
		}
		for _, item := range block.TargetList {
			expr := item
			if rt, ok := item.(*nodes.ResTarget); ok {
				expr = rt.Val
			}
			for {
				p, ok := expr.(*nodes.ParenExpr)
				if !ok {
					break
				}
				expr = p.Expr
			}
			if row, ok := expr.(*nodes.RowExpr); ok && len(row.Items) != 1 {
				return errOperandColumns(1)
			}
		}
		var blockErr error
		inspectBlockOwnNodes(block, func(n nodes.Node) bool {
			if blockErr != nil {
				return false
			}
			switch e := n.(type) {
			case *nodes.FuncCallExpr:
				if !block.WithRollup && strings.EqualFold(e.Name, "grouping") && !e.SpacedParen && e.Schema == "" {
					blockErr = errInvalidGroupFuncUse()
					return false
				}
			case *nodes.LikeExpr:
				if e.Escape != nil && exprNamesColumn(e.Escape) {
					blockErr = errWrongArguments("ESCAPE")
					return false
				}
			case *nodes.MatchExpr:
				if e.Against != nil && exprNamesColumn(e.Against) {
					blockErr = errWrongArguments("AGAINST")
					return false
				}
			}
			return true
		})
		if blockErr != nil {
			return blockErr
		}
	}
	return nil
}

// viewOuterSelectBlocks returns the top-level SELECT blocks of a view body,
// unwrapping ParenSource and walking set-operation arms.
func viewOuterSelectBlocks(sel *nodes.SelectStmt) []*nodes.SelectStmt {
	if sel == nil {
		return nil
	}
	if sel.ParenSource != nil {
		return viewOuterSelectBlocks(sel.ParenSource)
	}
	if sel.SetOp != nodes.SetOpNone {
		return append(viewOuterSelectBlocks(sel.Left), viewOuterSelectBlocks(sel.Right)...)
	}
	return []*nodes.SelectStmt{sel}
}

func validateBlockWindows(block *nodes.SelectStmt) error {
	defined := make(map[string]bool, len(block.WindowClause))
	for _, wd := range block.WindowClause {
		if wd != nil && wd.Name != "" {
			defined[toLower(wd.Name)] = true
		}
	}
	var checkWin func(wd *nodes.WindowDef) error
	checkWin = func(wd *nodes.WindowDef) error {
		if wd == nil {
			return nil
		}
		if wd.RefName != "" && !defined[toLower(wd.RefName)] {
			return errWindowNoSuchWindow(wd.RefName)
		}
		if wd.Frame != nil {
			if wd.Frame.Type == nodes.FrameGroups {
				return errNotSupportedYet("GROUPS")
			}
			if wd.Frame.Exclude != "" {
				return errNotSupportedYet("EXCLUDE")
			}
			if wd.Frame.Type == nodes.FrameRows {
				if (wd.Frame.Start != nil && isIntervalExpr(wd.Frame.Start.Offset)) ||
					(wd.Frame.End != nil && isIntervalExpr(wd.Frame.End.Offset)) {
					return errWindowRangeFrameNumericType()
				}
			}
			if wd.Frame.Start != nil && wd.Frame.Start.Type == nodes.BoundUnboundedFollowing {
				return errWindowFrameStartIllegal()
			}
			if wd.Frame.End != nil && wd.Frame.End.Type == nodes.BoundUnboundedPreceding {
				return errWindowFrameEndIllegal()
			}
			// The bounds' types are declared from the first row to the last.
			if start, end := wd.Frame.Start, wd.Frame.End; start != nil && end != nil && end.Type < start.Type {
				return &Error{Code: 3586, SQLState: "HY000", Message: "Window '<unnamed window>': frame start or end is negative, NULL or of non-integral type"}
			}
		}
		return nil
	}
	for _, wd := range block.WindowClause {
		if err := checkWin(wd); err != nil {
			return err
		}
	}
	var winErr error
	inspectBlockOwnNodes(block, func(n nodes.Node) bool {
		if winErr != nil {
			return false
		}
		if fc, ok := n.(*nodes.FuncCallExpr); ok && fc.Over != nil {
			if err := checkWin(fc.Over); err != nil {
				winErr = err
				return false
			}
		}
		return true
	})
	return winErr
}

func isIntervalExpr(expr nodes.ExprNode) bool {
	for {
		p, ok := expr.(*nodes.ParenExpr)
		if !ok {
			break
		}
		expr = p.Expr
	}
	_, ok := expr.(*nodes.IntervalExpr)
	return ok
}

// viewBody is a view body's query blocks and what its CTEs read. Every query
// block MySQL resolves is judged: the blocks of the body itself, of a set
// operation, of a parenthesis, of a derived table and of a subquery expression,
// and the body of a CTE the body reaches. MySQL resolves a CTE only where it is
// read, and only through the declarations its own scope holds — one declared
// later in the same WITH is not visible, and a nearer one hides an outer one —
// so the walk resolves each reference against the block's own scope and follows
// the reads from the body rather than from every CTE.
type viewBody struct {
	names  queryNames // how the body compares CTE names
	blocks []viewBlock
	// roots are the CTEs the body itself reads, which is where resolution
	// starts.
	roots map[*nodes.CommonTableExpr]bool
	// edges holds, for a CTE, the CTEs its own body reads.
	edges map[*nodes.CommonTableExpr]map[*nodes.CommonTableExpr]bool
	// reads is the set of CTEs the body reaches, filled by reach.
	reads map[*nodes.CommonTableExpr]bool
}

// viewBlock is one query block, with the CTE whose body holds it: nil for the
// blocks of the view body itself.
type viewBlock struct {
	block *nodes.SelectStmt
	owner *nodes.CommonTableExpr
}

// walk records block and the CTEs it reads, then the blocks nested in it. ctes
// are the declarations visible from the enclosing blocks, outermost first.
func (v *viewBody) walk(block *nodes.SelectStmt, ctes []*nodes.CommonTableExpr, owner *nodes.CommonTableExpr, source string) {
	if block == nil {
		return
	}
	visible := append(append([]*nodes.CommonTableExpr{}, ctes...), block.CTEs...)
	v.blocks = append(v.blocks, viewBlock{block: block, owner: owner})
	var children []*nodes.SelectStmt
	var names []string
	nodes.Inspect(block, func(n nodes.Node) bool {
		switch e := n.(type) {
		case *nodes.SelectStmt:
			if e == block {
				return true
			}
			// A nested block reads through its own scope: walked below.
			children = append(children, e)
			return false
		case *nodes.CommonTableExpr:
			// Walked below, with the CTE as the body's owner.
			return false
		case *nodes.TableRef:
			// The dummy DUAL reads no CTE, whatever a CTE of that name is.
			if e.Schema == "" && e.Name != "" && !isDualRef(e, source) {
				names = append(names, e.Name)
			}
		}
		return true
	})
	for _, name := range names {
		cte := visibleCte(visible, name, v.names)
		if cte == nil {
			continue
		}
		if owner == nil {
			if v.roots == nil {
				v.roots = map[*nodes.CommonTableExpr]bool{}
			}
			v.roots[cte] = true
			continue
		}
		if v.edges[owner] == nil {
			v.edges[owner] = map[*nodes.CommonTableExpr]bool{}
		}
		v.edges[owner][cte] = true
	}
	for i, cte := range block.CTEs {
		// A CTE reads the declarations of the enclosing blocks and the siblings
		// written before it, not the ones after it, and not itself unless the
		// WITH says RECURSIVE (mysql:8.0.46).
		mine := append(append([]*nodes.CommonTableExpr{}, ctes...), block.CTEs[:i]...)
		if cte.Recursive {
			mine = append(mine, cte)
		}
		v.walk(cte.Select, mine, cte, source)
	}
	for _, child := range children {
		v.walk(child, visible, owner, source)
	}
}

// reach fills reads with the CTEs the body reads, and the CTEs those read, and
// so on: a CTE nothing in the body reaches is one MySQL never resolves.
func (v *viewBody) reach() {
	v.reads = map[*nodes.CommonTableExpr]bool{}
	queue := make([]*nodes.CommonTableExpr, 0, len(v.roots))
	for cte := range v.roots {
		queue = append(queue, cte)
	}
	for len(queue) > 0 {
		cte := queue[0]
		queue = queue[1:]
		if v.reads[cte] {
			continue
		}
		v.reads[cte] = true
		for next := range v.edges[cte] {
			if !v.reads[next] {
				queue = append(queue, next)
			}
		}
	}
}

// visibleCte is the CTE a name reads: the innermost declaration of it wins.
func visibleCte(ctes []*nodes.CommonTableExpr, name string, names queryNames) *nodes.CommonTableExpr {
	for i := len(ctes) - 1; i >= 0; i-- {
		if names.same(ctes[i].Name, name) {
			return ctes[i]
		}
	}
	return nil
}

// viewBlockStar reports the star of one query block that names no relation it
// can expand from: a block with no table, or a qualified star whose qualifier is
// not one of the block's relations.
func viewBlockStar(sel *nodes.SelectStmt, source string, names queryNames) error {
	if readsOnlyNoTable(sel, source) {
		for _, item := range sel.TargetList {
			expr := item
			if target, ok := item.(*nodes.ResTarget); ok {
				expr = target.Val
			}
			switch e := expr.(type) {
			case *nodes.StarExpr:
				return errNoTablesUsed()
			case *nodes.ColumnRef:
				if e.Star {
					return errUnknownTableName(e.Table)
				}
			}
		}
		return nil
	}
	relations := map[string]bool{}
	for name := range blockRelationNames(sel) {
		relations[names.key(name)] = true
	}
	for _, item := range sel.TargetList {
		expr := item
		if target, ok := item.(*nodes.ResTarget); ok {
			expr = target.Val
		}
		if e, ok := expr.(*nodes.ColumnRef); ok && e.Star {
			if qualifier := starQualifier(e); !relations[names.key(qualifier)] {
				return errUnknownTableName(qualifier)
			}
		}
	}
	return nil
}

// starQualifier is the name a qualified star asks for: its table, qualified by
// its schema when the star wrote one. It is compared as the query compares
// its relations' names: under lower_case_table_names=0 `SELECT T.* FROM a AS
// t` is 1051, under 1 `SELECT X.* FROM t AS x` is taken (mysql:8.0.46).
func starQualifier(e *nodes.ColumnRef) string {
	if e.Schema == "" {
		return e.Table
	}
	return e.Schema + "." + e.Table
}

// blockRelationNames is the names a qualified star may carry in the block: each
// relation's alias, or its own name when the statement gave it none.
func blockRelationNames(sel *nodes.SelectStmt) map[string]bool {
	names := make(map[string]bool, len(sel.From))
	var add func(nodes.TableExpr)
	add = func(te nodes.TableExpr) {
		switch e := te.(type) {
		case *nodes.TableRef:
			// An alias hides the name; without one the reference answers to its
			// table name, and to the schema-qualified name too.
			if e.Alias != "" {
				names[e.Alias] = true
				return
			}
			if e.Name != "" {
				names[e.Name] = true
			}
			if e.Schema != "" && e.Name != "" {
				names[e.Schema+"."+e.Name] = true
			}
		case *nodes.SubqueryExpr:
			if e.Alias != "" {
				names[e.Alias] = true
			}
		case *nodes.JsonTableExpr:
			if e.Alias != "" {
				names[e.Alias] = true
			}
		case *nodes.JoinClause:
			add(e.Left)
			add(e.Right)
		}
	}
	for _, te := range sel.From {
		add(te)
	}
	return names
}

// readsOnlyNoTable reports whether the block reads no relation at all, or only
// the dummy DUAL. MySQL expands a star over DUAL from nothing, so
// `CREATE VIEW v AS SELECT * FROM DUAL` is 1096 like a block with no FROM while
// `CREATE VIEW v AS SELECT 1 FROM DUAL` is a view it takes (read on
// mysql:8.0.46). A table really named dual is written quoted and is not the
// dummy: the same server takes the view over a backtick-quoted dual table.
func readsOnlyNoTable(sel *nodes.SelectStmt, source string) bool {
	if len(sel.From) > 1 {
		return false
	}
	if len(sel.From) == 0 {
		return true
	}
	return isDualRef(sel.From[0], source)
}

// isDualRef reports whether a FROM entry is the dummy DUAL. The parser reads the
// DUAL keyword and the quoted table name into the same TableRef, so the text the
// reference starts at decides: a backtick opens a quoted identifier, which names
// a real table. Without the statement's text (a synced definition) the reference
// is read as that table, which can only over-accept.
func isDualRef(expr nodes.TableExpr, source string) bool {
	ref, ok := expr.(*nodes.TableRef)
	if !ok || ref.Schema != "" || !strings.EqualFold(ref.Name, "dual") {
		return false
	}
	start := ref.Loc.Start
	if start < 0 || start >= len(source) {
		return false
	}
	return source[start] != '`'
}

// exprNamesColumn reports whether expr reads a column of this scope. A nested
// query has a scope of its own, and a schema-qualified call may name a stored
// function's column.
func exprNamesColumn(expr nodes.ExprNode) bool {
	if expr == nil {
		return false
	}
	found := false
	nodes.Inspect(expr, func(n nodes.Node) bool {
		switch e := n.(type) {
		case *nodes.ColumnRef:
			if !e.Star {
				found = true
			}
			return false
		case *nodes.SubqueryExpr, *nodes.ExistsExpr:
			return false
		case *nodes.FuncCallExpr:
			if e.Schema != "" {
				return false
			}
		}
		return !found
	})
	return found
}

// containsParamMarker reports whether the subtree holds a `?` parameter
// marker, at any depth including nested subqueries.
func containsParamMarker(n nodes.Node) bool {
	return findParamMarker(n) != nil
}

// findParamMarker returns the first `?` parameter marker in the subtree, or nil.
func findParamMarker(n nodes.Node) *nodes.ParamMarkerExpr {
	var first *nodes.ParamMarkerExpr
	nodes.Inspect(n, func(x nodes.Node) bool {
		if marker, ok := x.(*nodes.ParamMarkerExpr); ok && (first == nil || marker.Loc.Start < first.Loc.Start) {
			first = marker
		}
		return true
	})
	return first
}

// alterView applies ALTER VIEW; source is as for createView.
func (c *Catalog) alterView(stmt *nodes.AlterViewStmt, source string) error {
	db, err := c.resolveDatabase(stmt.Name.Schema)
	if err != nil {
		return err
	}
	key := db.relationKey(stmt.Name.Name)
	// ALTER VIEW requires the view to exist, and answers by what holds the name:
	// mysql:8.0.46 says 1347 "'db.a' is not VIEW" for a table and 1146 "Table
	// 'db.a' doesn't exist" for nothing.
	if _, exists := db.Views[key]; !exists {
		if db.Tables[key] != nil {
			return errWrongObject(db.Name, stmt.Name.Name, "VIEW")
		}
		return errNoSuchTable(db.Name, stmt.Name.Name)
	}

	// A `?` parameter marker is not allowed in a view body; the engine rejects
	// ALTER VIEW with one just as it rejects CREATE VIEW. ALTER VIEW comes only
	// from Exec, so its body is always checked.
	if stmt.Select != nil && containsParamMarker(stmt.Select) {
		return &Error{
			Code:     1351,
			SQLState: "HY000",
			Message:  "View's SELECT contains a '?' (parameter marker)",
		}
	}

	// MySQL always sets a definer. Default to `root`@`%` when not specified.
	definer := stmt.Definer
	if definer == "" {
		definer = "`root`@`%`"
	}

	// The body is analyzed for semantic IR (used by lineage, SDL diff) and for
	// the one failure MySQL's ALTER VIEW reports too.
	analyzedQuery, err := c.analyzeViewBodyFor(stmt.Select, source, db, stmt.Name.Name)
	if err != nil {
		return err
	}

	// Resolve, rewrite, and deparse the SELECT to produce canonical definition.
	definition, ownBody, derivedCols := c.deparseViewSelect(stmt.Select, stmt.SelectText, source, db)

	// Use explicit column list if provided, otherwise derive from SELECT target list.
	hasExplicit := len(stmt.Columns) > 0
	viewCols := stmt.Columns
	if !hasExplicit {
		viewCols = derivedCols
	}
	if err := checkDuplicateViewColumns(viewCols); err != nil {
		return err
	}
	columnMetadata, err := inferViewColumnMetadata(c, stmt.Select, viewCols, db, analyzedQuery)
	if err != nil {
		return err
	}

	algorithm := stmt.Algorithm
	if algorithm == "" {
		algorithm = "UNDEFINED"
	}
	sqlSecurity := stmt.SqlSecurity
	if sqlSecurity == "" {
		sqlSecurity = "DEFINER"
	}

	db.Views[key] = &View{
		Name:            c.storedName(stmt.Name.Name),
		Database:        db,
		Definition:      definition,
		ownBody:         ownBody,
		Algorithm:       algorithm,
		Definer:         definer,
		SqlSecurity:     sqlSecurity,
		CheckOption:     stmt.CheckOption,
		Columns:         viewCols,
		ColumnMetadata:  columnMetadata,
		ExplicitColumns: hasExplicit,
		AnalyzedQuery:   analyzedQuery,
		IsUpdatable:     inferViewUpdatable(stmt.Select, algorithm),
	}
	return nil
}

type viewRelationInfo struct {
	table *Table
	// view is a view the query reads in place of a table. Only the
	// collations of its columns are read.
	view     *View
	optional bool
}

// columnCollation returns the collation of the relation's column of a name,
// a view's as its body gives it now.
func (r viewRelationInfo) columnCollation(cols *viewColumnCollations, name string) viewCollationInfo {
	if r.table != nil {
		return viewColumnCollation(r.table.GetColumn(name))
	}
	for i, col := range r.view.ColumnMetadata {
		if strings.EqualFold(col.Name, name) {
			return cols.column(r.view.Database, r.view.AnalyzedQuery, i)
		}
	}
	return viewCollationInfo{}
}

// viewRelations is the base tables and views a view's select list reads, by
// the name the query gives each, compared as the query compares them.
type viewRelations struct {
	// catalog holds the databases a qualified name reads its relation from.
	catalog *Catalog
	names   queryNames
	byName  map[string]viewRelationInfo
	// literal is the collation of a string literal written without a
	// character set introducer.
	literal viewCollationInfo
	// collations resolves the collations of the views the query reads.
	collations *viewColumnCollations
}

// get returns the relation a select list's qualifier names.
func (r viewRelations) get(name string) (viewRelationInfo, bool) {
	rel, ok := r.byName[r.names.key(name)]
	return rel, ok
}

type viewCollationDerivation int

const (
	viewDerivationExplicit viewCollationDerivation = iota
	viewDerivationImplicit
	// viewDerivationSysconst is a system constant's, such as USER()'s:
	// weaker than a column's, stronger than a literal's.
	viewDerivationSysconst
	viewDerivationCoercible
)

type viewCollationInfo struct {
	charset    string
	collation  string
	derivation viewCollationDerivation
	valid      bool
}

// inferViewColumnMetadata infers the nullability and collations of the
// columns of a view body that db holds, in c's session. analyzed is the body
// analyzed, or nil: a column it types as a number or a time has no collation.
func inferViewColumnMetadata(c *Catalog, sel *nodes.SelectStmt, columns []string, db *Database, analyzed *Query) ([]ViewColumn, error) {
	cols := make([]ViewColumn, len(columns))
	for i, name := range columns {
		cols[i].Name = name
	}
	if sel == nil {
		return cols, nil
	}
	relations := viewRelations{catalog: c, names: c.queryNames(), byName: map[string]viewRelationInfo{}, literal: c.literalCollation(), collations: newViewColumnCollations(c)}
	for _, from := range sel.From {
		collectViewRelations(from, db, false, relations)
	}
	for i, target := range sel.TargetList {
		if i >= len(cols) {
			break
		}
		rt, ok := target.(*nodes.ResTarget)
		if !ok {
			continue
		}
		cols[i].Nullable = inferViewExprNullable(rt.Val, relations)
		if ci, err := inferViewExprCollation(rt.Val, relations); err != nil {
			return nil, err
		} else if ci.valid && !isNonStringViewColumn(c, db, analyzed, i) {
			cols[i].Charset = ci.charset
			cols[i].Collation = ci.collation
		}
	}
	if err := validateViewSelectCollations(sel, relations); err != nil {
		return nil, err
	}
	return cols, nil
}

func collectViewRelations(te nodes.TableExpr, db *Database, optional bool, out viewRelations) {
	switch n := te.(type) {
	case *nodes.TableRef:
		if n.Schema != "" {
			db = out.catalog.GetDatabase(n.Schema)
		}
		if db == nil {
			return
		}
		rel := viewRelationInfo{table: db.GetTable(n.Name), optional: optional}
		if rel.table == nil {
			rel.view = db.Views[db.relationKey(n.Name)]
			if rel.view == nil {
				return
			}
		}
		key := n.Name
		if n.Alias != "" {
			key = n.Alias
		}
		out.byName[out.names.key(key)] = rel
	case *nodes.JoinClause:
		leftOptional := optional
		rightOptional := optional
		switch n.Type {
		case nodes.JoinLeft, nodes.JoinNaturalLeft:
			rightOptional = true
		case nodes.JoinRight, nodes.JoinNaturalRight:
			leftOptional = true
		}
		collectViewRelations(n.Left, db, leftOptional, out)
		collectViewRelations(n.Right, db, rightOptional, out)
	}
}

func inferViewExprNullable(expr nodes.ExprNode, relations viewRelations) bool {
	switch e := expr.(type) {
	case *nodes.ColumnRef:
		return inferViewColumnRefNullable(e, relations)
	case *nodes.CaseExpr:
		if e.Default == nil || inferViewExprNullable(e.Default, relations) {
			return true
		}
		for _, w := range e.Whens {
			if w != nil && inferViewExprNullable(w.Result, relations) {
				return true
			}
		}
		return false
	case *nodes.FuncCallExpr:
		switch strings.ToLower(e.Name) {
		case "nullif", "mod",
			"date_add", "date_sub", "adddate", "subdate",
			"timestampadd", "timestampdiff", "datediff", "timediff", "addtime", "subtime":
			return true
		}
		if (strings.EqualFold(e.Name, "coalesce") || strings.EqualFold(e.Name, "ifnull")) && len(e.Args) > 0 {
			for _, arg := range e.Args {
				if !inferViewExprNullable(arg, relations) {
					return false
				}
			}
			return true
		}
		if strings.EqualFold(e.Name, "if") && len(e.Args) == 3 {
			return inferViewExprNullable(e.Args[1], relations) || inferViewExprNullable(e.Args[2], relations)
		}
		if isViewStringMetadataNullableFunc(e.Name) || isViewNullableAggregateFunc(e.Name) {
			return true
		}
		for _, arg := range e.Args {
			if inferViewExprNullable(arg, relations) {
				return true
			}
		}
		return false
	case *nodes.ParenExpr:
		return inferViewExprNullable(e.Expr, relations)
	case *nodes.BinaryExpr:
		if _, ok := e.Left.(*nodes.IntervalExpr); ok {
			return true
		}
		if _, ok := e.Right.(*nodes.IntervalExpr); ok {
			return true
		}
		if e.Op == nodes.BinOpNullSafeEq {
			return false
		}
		// Division and modulo are NULL for a zero divisor (see
		// isAnalyzedExprNullable).
		if e.Op == nodes.BinOpDiv || e.Op == nodes.BinOpDivInt || e.Op == nodes.BinOpMod {
			return true
		}
		return inferViewExprNullable(e.Left, relations) || inferViewExprNullable(e.Right, relations)
	case *nodes.BetweenExpr:
		return inferViewExprNullable(e.Expr, relations) ||
			inferViewExprNullable(e.Low, relations) ||
			inferViewExprNullable(e.High, relations)
	case *nodes.LikeExpr:
		return inferViewExprNullable(e.Expr, relations) ||
			inferViewExprNullable(e.Pattern, relations) ||
			(e.Escape != nil && inferViewExprNullable(e.Escape, relations))
	case *nodes.IsExpr:
		return false
	case *nodes.SubqueryExpr:
		return true
	case *nodes.InExpr:
		if e.Select != nil || inferViewExprNullable(e.Expr, relations) {
			return true
		}
		for _, item := range e.List {
			if inferViewExprNullable(item, relations) {
				return true
			}
		}
		return false
	case *nodes.UnaryExpr:
		return inferViewExprNullable(e.Operand, relations)
	case *nodes.WeightStringExpr:
		// Propagate like the plain WEIGHT_STRING(expr) function-call path.
		return inferViewExprNullable(e.Expr, relations)
	case *nodes.ExtractExpr:
		return inferViewExprNullable(e.Expr, relations)
	case *nodes.IntervalExpr:
		return inferViewExprNullable(e.Value, relations)
	case *nodes.CollateExpr:
		// Nullable whatever its operand, as the engine reports it (see
		// isAnalyzedExprNullable).
		return true
	case *nodes.CastExpr:
		// Covers plain casts and the WEIGHT_STRING(... AS BINARY(n)) desugar,
		// whose WeightStringExpr.Expr is a CastExpr (oracle 8.0.32:
		// IS_NULLABLE=YES for both over a nullable column).
		return inferViewExprNullable(e.Expr, relations)
	case *nodes.PositionExpr:
		// mysql:8.0: IS_NULLABLE is YES for position('x' in s) over a
		// nullable s and for position('x' in NULL), NO over a NOT NULL column.
		return inferViewExprNullable(e.Substr, relations) ||
			inferViewExprNullable(e.Str, relations)
	case *nodes.NullLit:
		return true
	default:
		return false
	}
}

func inferViewColumnRefNullable(cr *nodes.ColumnRef, relations viewRelations) bool {
	if cr == nil || cr.Star {
		return true
	}
	if cr.Table != "" {
		if rel, ok := relations.get(cr.Table); ok && rel.table != nil {
			if col := rel.table.GetColumn(cr.Column); col != nil {
				return rel.optional || col.Nullable
			}
		}
		return true
	}
	found := false
	nullable := true
	for _, rel := range relations.byName {
		if rel.table == nil {
			continue
		}
		col := rel.table.GetColumn(cr.Column)
		if col == nil {
			continue
		}
		if found {
			return true
		}
		found = true
		nullable = rel.optional || col.Nullable
	}
	return nullable
}

func validateViewSelectCollations(sel *nodes.SelectStmt, relations viewRelations) error {
	if sel == nil {
		return nil
	}
	for _, expr := range []nodes.ExprNode{sel.Where, sel.Having} {
		if expr == nil {
			continue
		}
		if _, err := inferViewExprCollation(expr, relations); err != nil {
			return err
		}
	}
	for _, expr := range sel.GroupBy {
		if _, err := inferViewExprCollation(expr, relations); err != nil {
			return err
		}
	}
	for _, item := range sel.OrderBy {
		if item == nil {
			continue
		}
		if _, err := inferViewExprCollation(item.Expr, relations); err != nil {
			return err
		}
	}
	return nil
}

func inferViewExprCollation(expr nodes.ExprNode, relations viewRelations) (viewCollationInfo, error) {
	switch e := expr.(type) {
	case *nodes.ColumnRef:
		return inferViewColumnRefCollation(e, relations), nil
	case *nodes.StringLit:
		if e.National {
			return nationalLiteralCollation(), nil
		}
		charset := normalizeCharsetName(strings.TrimPrefix(toLower(e.Charset), "_"))
		if charset == "" && relations.literal.valid {
			return relations.literal, nil
		}
		if charset == "" && relations.catalog != nil && relations.catalog.installingSyncedView {
			return viewCollationInfo{}, nil
		}
		if charset == "" {
			charset = "utf8mb4"
		}
		return newViewCollation(charset, "", viewDerivationCoercible), nil
	case *nodes.CollateExpr:
		child, err := inferViewExprCollation(e.Expr, relations)
		if err != nil {
			return viewCollationInfo{}, err
		}
		collation := toLower(e.Collation)
		charset := normalizeCharsetName(charsetForCollation(collation))
		if charset == "" && child.valid {
			charset = child.charset
		}
		return newViewCollation(charset, collation, viewDerivationExplicit), nil
	case *nodes.ConvertExpr:
		if e.Charset != "" {
			return newViewCollation(normalizeCharsetName(e.Charset), "", viewDerivationImplicit), nil
		}
		return inferViewExprCollation(e.Expr, relations)
	case *nodes.FuncCallExpr:
		return inferViewFuncCollation(e, relations)
	case *nodes.ParenExpr:
		return inferViewExprCollation(e.Expr, relations)
	case *nodes.BinaryExpr:
		return inferViewBinaryCollation(e, relations)
	case *nodes.UnaryExpr:
		child, err := inferViewExprCollation(e.Operand, relations)
		if err != nil {
			return viewCollationInfo{}, err
		}
		// -x, ~x and NOT x are numbers and BINARY x a binary string, none
		// with a collation: mysql:8.0.46 accepts -c = '1' COLLATE
		// utf8mb4_general_ci over a utf8mb4_bin c, and types BINARY c
		// varbinary with no collation.
		switch e.Op {
		case nodes.UnaryMinus, nodes.UnaryBitNot, nodes.UnaryNot, nodes.UnaryBinary:
			return viewCollationInfo{}, nil
		}
		return child, nil
	default:
		return viewCollationInfo{}, nil
	}
}

func inferViewFuncCollation(fn *nodes.FuncCallExpr, relations viewRelations) (viewCollationInfo, error) {
	if fn.JSONValueArm {
		for _, arg := range fn.Args {
			if _, err := inferViewExprCollation(arg, relations); err != nil {
				return viewCollationInfo{}, err
			}
		}
		return viewCollationInfo{}, nil
	}
	name := strings.ToLower(fn.Name)
	switch name {
	case "concat", "concat_ws":
		var out viewCollationInfo
		for _, arg := range fn.Args {
			ci, err := inferViewExprCollation(arg, relations)
			if err != nil {
				return viewCollationInfo{}, err
			}
			agg, err := aggregateViewCollations(out, ci, name)
			if err != nil {
				return viewCollationInfo{}, err
			}
			out = agg
		}
		return out, nil
	case "repeat", "lpad", "rpad", "substring", "substr", "mid", "left", "right", "substring_index", "insert", "replace":
		// These take the collation of the string they work on, and convert
		// their other arguments to it: mysql:8.0.46 types SUBSTRING(c, '1'
		// COLLATE utf8mb4_general_ci) and REPLACE(c, 'b' COLLATE
		// utf8mb4_general_ci, 'z') with a utf8mb4_bin c's collation.
		var first viewCollationInfo
		for i, arg := range fn.Args {
			ci, err := inferViewExprCollation(arg, relations)
			if err != nil {
				return viewCollationInfo{}, err
			}
			if i == 0 {
				first = ci
			}
		}
		return first, nil
	default:
		var out viewCollationInfo
		selectors := viewFuncSelectorArgs(name)
		// A function that reads its arguments as numbers compares none of
		// their collations: mysql:8.0.46 accepts MOD(c, '2' COLLATE
		// utf8mb4_general_ci) over a utf8mb4_bin c, and LOCATE, INSTR and
		// FIELD alike, but refuses STRCMP, FIND_IN_SET and REGEXP_LIKE.
		numeric := viewFuncReturnsNoCollation(name) && !viewFuncComparesStrings(name)
		for i, arg := range fn.Args {
			ci, err := inferViewExprCollation(arg, relations)
			if err != nil {
				return viewCollationInfo{}, err
			}
			if i < selectors || numeric {
				continue
			}
			agg, err := aggregateViewCollations(out, ci, name)
			if err != nil {
				return viewCollationInfo{}, err
			}
			out = agg
		}
		if viewFuncReturnsNoCollation(name) {
			return viewCollationInfo{}, nil
		}
		if ci, ok := viewFuncFixedCollation(name); ok {
			return ci, nil
		}
		return out, nil
	}
}

// viewFuncTakesFirstArgCollation reports whether a string function takes the
// collation of its first argument, the string it works on, whatever its
// others have.
func viewFuncTakesFirstArgCollation(name string) bool {
	switch strings.ToLower(name) {
	case "repeat", "lpad", "rpad", "substring", "substr", "mid", "left", "right", "substring_index", "insert", "replace":
		return true
	}
	return false
}

// viewFuncComparesStrings reports whether a function that returns a number
// compares its string arguments, and so needs their collations to agree.
func viewFuncComparesStrings(name string) bool {
	switch strings.ToLower(name) {
	case "strcmp", "find_in_set", "regexp_instr", "regexp_like":
		return true
	}
	return false
}

// viewFuncSelectorArgs is how many leading arguments of a function choose its
// result rather than make it, and give it no collation: IF's condition, ELT's
// index and MAKE_SET's bits. mysql:8.0.46 types IF(c, 'a', 'b') with the
// literals' collation over an explicitly utf8mb4_bin c.
func viewFuncSelectorArgs(name string) int {
	switch strings.ToLower(name) {
	case "if", "elt", "make_set":
		return 1
	}
	return 0
}

// viewFuncFixedCollation is the collation of a function whose string result
// takes none from its arguments: mysql:8.0.46 types CHARSET(c), COLLATION(c),
// USER(), DATABASE() and VERSION() utf8mb3_general_ci whatever c is, CHARSET
// and COLLATION coercible and the others a system constant's.
func viewFuncFixedCollation(name string) (viewCollationInfo, bool) {
	switch strings.ToLower(name) {
	case "charset", "collation":
		return newViewCollation("utf8mb3", "utf8mb3_general_ci", viewDerivationCoercible), true
	case "user", "current_user", "session_user", "system_user", "database", "schema", "version":
		return newViewCollation("utf8mb3", "utf8mb3_general_ci", viewDerivationSysconst), true
	}
	return viewCollationInfo{}, false
}

// viewFuncReturnsNoCollation reports whether a function returns a number or
// a time, which carries no collation whatever its arguments carry:
// mysql:8.0.46 creates a view comparing LENGTH(c) = '1' COLLATE
// utf8mb4_general_ci over a column explicitly utf8mb4_bin, and HAVING
// COUNT(c) likewise.
func viewFuncReturnsNoCollation(name string) bool {
	switch strings.ToLower(name) {
	case "ascii", "ord", "crc32", "bit_count", "sign", "field", "find_in_set", "strcmp", "interval",
		"inet_aton", "is_ipv4", "is_ipv6", "is_ipv4_compat", "is_ipv4_mapped", "is_uuid", "isnull",
		"json_contains", "json_contains_path", "json_overlaps", "regexp_instr", "regexp_like",
		"weekofyear", "microsecond", "to_days", "to_seconds", "period_add", "period_diff", "time_to_sec",
		"std", "stddev", "stddev_pop", "stddev_samp", "variance", "var_pop", "var_samp",
		"pow", "power", "sqrt", "exp", "ln", "log", "log2", "log10", "sin", "cos", "tan", "cot",
		"asin", "acos", "atan", "atan2", "degrees", "radians", "pi", "unix_timestamp":
		return true
	}
	rt := functionReturnType(name, nil)
	if rt == nil {
		return false
	}
	switch rt.BaseType {
	case BaseTypeTinyInt, BaseTypeTinyIntBool, BaseTypeSmallInt, BaseTypeMediumInt, BaseTypeInt, BaseTypeBigInt,
		BaseTypeDecimal, BaseTypeFloat, BaseTypeDouble, BaseTypeBit,
		BaseTypeDate, BaseTypeDateTime, BaseTypeTimestamp, BaseTypeTime, BaseTypeYear:
		return true
	}
	return false
}

func inferViewBinaryCollation(expr *nodes.BinaryExpr, relations viewRelations) (viewCollationInfo, error) {
	left, err := inferViewExprCollation(expr.Left, relations)
	if err != nil {
		return viewCollationInfo{}, err
	}
	right, err := inferViewExprCollation(expr.Right, relations)
	if err != nil {
		return viewCollationInfo{}, err
	}
	op := binaryOpToString(expr.Op)
	if isViewCollationComparisonOp(expr.Op) {
		if _, err := aggregateViewCollationsForComparison(left, right, op); err != nil {
			return viewCollationInfo{}, err
		}
		return viewCollationInfo{}, nil
	}
	switch expr.Op {
	// Arithmetic, bit and logical operators read their operands as numbers:
	// they compare no collations and give their result none. mysql:8.0.46
	// accepts (c + 0) = '1' COLLATE utf8mb4_general_ci and c - 'a' COLLATE
	// utf8mb4_general_ci over a utf8mb4_bin c.
	case nodes.BinOpAdd, nodes.BinOpSub, nodes.BinOpMul, nodes.BinOpDiv, nodes.BinOpMod, nodes.BinOpDivInt,
		nodes.BinOpBitAnd, nodes.BinOpBitOr, nodes.BinOpBitXor, nodes.BinOpShiftLeft, nodes.BinOpShiftRight,
		nodes.BinOpAnd, nodes.BinOpOr, nodes.BinOpXor:
		return viewCollationInfo{}, nil
	// These compare their operands' collations, and their result is a number.
	case nodes.BinOpRegexp, nodes.BinOpSoundsLike:
		if _, err := aggregateViewCollations(left, right, op); err != nil {
			return viewCollationInfo{}, err
		}
		return viewCollationInfo{}, nil
	}
	return aggregateViewCollations(left, right, op)
}

func inferViewColumnRefCollation(cr *nodes.ColumnRef, relations viewRelations) viewCollationInfo {
	if cr == nil || cr.Star {
		return viewCollationInfo{}
	}
	if cr.Table != "" {
		if rel, ok := relations.get(cr.Table); ok {
			return rel.columnCollation(relations.collations, cr.Column)
		}
		return viewCollationInfo{}
	}
	var out viewCollationInfo
	found := false
	for _, rel := range relations.byName {
		ci := rel.columnCollation(relations.collations, cr.Column)
		if !ci.valid {
			continue
		}
		if found {
			return viewCollationInfo{}
		}
		found = true
		out = ci
	}
	return out
}

// isNonStringViewColumn reports whether the analyzed view body types its i-th
// column as a number, a time or a binary string, which has no collation
// whatever its operands have: mysql:8.0.46 reports none for
// LENGTH('x' COLLATE utf8mb4_bin) or BINARY c, and a view over the first
// compares the column as a number.
func isNonStringViewColumn(c *Catalog, db *Database, analyzed *Query, i int) bool {
	if analyzed == nil {
		return false
	}
	meta, ok := resolveQueryTargetShape(c, db, analyzed, i, true)
	if !ok {
		return false
	}
	switch parseSetOpColType(meta.colType).cat {
	case "int", "float", "double", "decimal", "date", "time", "datetime", "timestamp", "year", "bit", "binary", "blob":
		return true
	}
	return false
}

// nationalLiteralCollation is the collation of N'...': utf8mb3's default,
// coercible, whatever the session's collation_connection, as mysql:8.0.46
// types N'x' under SET NAMES latin1.
func nationalLiteralCollation() viewCollationInfo {
	return newViewCollation("utf8mb3", "", viewDerivationCoercible)
}

// literalCollation is the collation a string literal without a character set
// introducer takes: the session's collation_connection, as mysql:8.0.46 types
// `SELECT 'x'` under SET NAMES utf8mb4 COLLATE utf8mb4_general_ci.
//
// A synced view's literal takes none: ViewMetadata does not hold the session
// that created the view, so its columns keep the collations the snapshot
// reports rather than ones taken from the session loading it.
func (c *Catalog) literalCollation() viewCollationInfo {
	if c.installingSyncedView {
		return viewCollationInfo{}
	}
	return newViewCollation(c.effectiveConnCharset(), c.effectiveSessionCollationConn(), viewDerivationCoercible)
}

func viewColumnCollation(col *Column) viewCollationInfo {
	if col == nil || col.Charset == "" || !isStringType(col.DataType) {
		return viewCollationInfo{}
	}
	return newViewCollation(col.Charset, col.Collation, viewDerivationImplicit)
}

func newViewCollation(charset, collation string, derivation viewCollationDerivation) viewCollationInfo {
	charset = normalizeCharsetName(charset)
	collation = toLower(collation)
	if charset == "" && collation != "" {
		charset = normalizeCharsetName(charsetForCollation(collation))
	}
	if collation == "" && charset != "" {
		collation = defaultCollationForCharset[toLower(charset)]
	}
	if charset == "" || collation == "" {
		return viewCollationInfo{}
	}
	return viewCollationInfo{
		charset:    charset,
		collation:  collation,
		derivation: derivation,
		valid:      true,
	}
}

func aggregateViewCollations(left, right viewCollationInfo, op string) (viewCollationInfo, error) {
	if !left.valid {
		return right, nil
	}
	if !right.valid {
		return left, nil
	}
	if strings.EqualFold(left.collation, right.collation) {
		// The stronger derivation stays: CONCAT('x', c) over a column of the
		// literal's collation is implicit, as DTCollation::aggregate keeps it.
		if right.derivation < left.derivation {
			return right, nil
		}
		return left, nil
	}
	if left.derivation == viewDerivationExplicit && right.derivation == viewDerivationExplicit {
		return viewCollationInfo{}, errIllegalMixCollations(left, right, op)
	}
	if left.derivation != right.derivation {
		if left.derivation < right.derivation {
			return left, nil
		}
		return right, nil
	}
	if strings.EqualFold(left.charset, "binary") {
		return left, nil
	}
	if strings.EqualFold(right.charset, "binary") {
		return right, nil
	}
	if isCharsetSuperset(left.charset, right.charset) {
		return left, nil
	}
	if isCharsetSuperset(right.charset, left.charset) {
		return right, nil
	}
	// MySQL 8.0 permits several same-charset string function mixes that the
	// comparison path rejects. Preserve the left side for view metadata.
	if strings.EqualFold(left.charset, right.charset) {
		return left, nil
	}
	return viewCollationInfo{}, errIllegalMixCollations(left, right, op)
}

func aggregateViewCollationsForComparison(left, right viewCollationInfo, op string) (viewCollationInfo, error) {
	if !left.valid || !right.valid || strings.EqualFold(left.collation, right.collation) {
		if left.valid {
			return left, nil
		}
		return right, nil
	}
	if left.derivation == viewDerivationExplicit && right.derivation == viewDerivationExplicit {
		return viewCollationInfo{}, errIllegalMixCollations(left, right, op)
	}
	if left.derivation == right.derivation && strings.EqualFold(left.charset, right.charset) {
		return viewCollationInfo{}, errIllegalMixCollations(left, right, op)
	}
	return aggregateViewCollations(left, right, op)
}

func isViewCollationComparisonOp(op nodes.BinaryOp) bool {
	switch op {
	case nodes.BinOpEq, nodes.BinOpNe, nodes.BinOpLt, nodes.BinOpGt, nodes.BinOpLe, nodes.BinOpGe, nodes.BinOpNullSafeEq:
		return true
	default:
		return false
	}
}

func isCharsetSuperset(charset, other string) bool {
	charset = normalizeCharsetName(charset)
	other = normalizeCharsetName(other)
	if charset == other {
		return true
	}
	// A Unicode character set holds every other one, and utf8mb4 holds
	// utf8mb3, as left_is_superset (sql/item.cc) converts two operands of one
	// derivation: mysql:8.0.46 types CONCAT(N'x', 'y') under SET NAMES latin1
	// as utf8mb3, and CONCAT(_utf8mb4'x', 'y') under SET NAMES greek as
	// utf8mb4.
	switch charset {
	case "utf8mb4":
		return other == "utf8mb3" || other == "utf8" || !isUnicodeCharset(other)
	case "utf8mb3", "utf8":
		return !isUnicodeCharset(other)
	case "latin1":
		return other == "ascii"
	default:
		return false
	}
}

// isUnicodeCharset reports whether a character set is one of MySQL's Unicode
// sets (MY_CS_UNICODE).
func isUnicodeCharset(charset string) bool {
	switch normalizeCharsetName(charset) {
	case "utf8mb4", "utf8mb3", "utf8", "ucs2", "utf16", "utf16le", "utf32":
		return true
	}
	return false
}

func errIllegalMixCollations(left, right viewCollationInfo, op string) error {
	return &Error{
		Code:     1267,
		SQLState: "HY000",
		Message: fmt.Sprintf("Illegal mix of collations (%s,%s) and (%s,%s) for operation '%s'",
			left.collation, viewDerivationName(left.derivation),
			right.collation, viewDerivationName(right.derivation), op),
	}
}

func viewDerivationName(derivation viewCollationDerivation) string {
	switch derivation {
	case viewDerivationExplicit:
		return "EXPLICIT"
	case viewDerivationImplicit:
		return "IMPLICIT"
	case viewDerivationSysconst:
		return "SYSCONST"
	case viewDerivationCoercible:
		return "COERCIBLE"
	default:
		return "NONE"
	}
}

func isViewStringMetadataNullableFunc(name string) bool {
	switch strings.ToLower(name) {
	case "concat", "concat_ws", "ifnull", "coalesce":
		return true
	default:
		return false
	}
}

func isViewNullableAggregateFunc(name string) bool {
	switch strings.ToLower(name) {
	case "sum", "avg", "min", "max", "group_concat":
		return true
	default:
		return false
	}
}

func inferViewUpdatable(sel *nodes.SelectStmt, algorithm string) bool {
	if sel == nil || strings.EqualFold(algorithm, "TEMPTABLE") {
		return false
	}
	if sel.DistinctKind != nodes.DistinctNone && sel.DistinctKind != nodes.DistinctAll {
		return false
	}
	if sel.SetOp != nodes.SetOpNone || len(sel.GroupBy) > 0 || sel.Having != nil {
		return false
	}
	hasAgg := false
	nodes.Inspect(sel, func(n nodes.Node) bool {
		if hasAgg {
			return false
		}
		// A spaced gated keyword is a generic scalar call, not the aggregate, so
		// it does not make the view non-updatable (see analyzeFuncCall).
		if fn, ok := n.(*nodes.FuncCallExpr); ok && isAggregateFunc(fn.Name) && !fn.SpacedParen {
			hasAgg = true
			return false
		}
		return true
	})
	return !hasAgg
}

func (c *Catalog) dropView(stmt *nodes.DropViewStmt) error {
	for _, ref := range stmt.Views {
		db, err := c.resolveDatabase(ref.Schema)
		if err != nil {
			if stmt.IfExists {
				continue
			}
			return err
		}
		key := db.relationKey(ref.Name)
		if _, exists := db.Views[key]; !exists {
			if stmt.IfExists {
				continue
			}
			// A name no view holds is 1347 when a table holds it, and 1051
			// "Unknown table" otherwise (mysql:8.0.46).
			if db.Tables[key] != nil {
				return errWrongObject(db.Name, ref.Name, "VIEW")
			}
			return errUnknownTable(db.Name, ref.Name)
		}
		delete(db.Views, key)
	}
	return nil
}

// deparseViewSelect resolves, rewrites, and deparses the SELECT AST for a view.
// If the AST is nil (parser didn't produce one), falls back to the raw SelectText.
// Returns the deparsed definition as MySQL stores it (View.Definition), the
// same body as SHOW CREATE VIEW prints it in a session in the view's database
// (View.ownBody), and the derived column names from the resolved SELECT target
// list (used when no explicit column list is specified).
//
// source is the text the statement was parsed from, which the AST's Loc
// offsets index into. An unaliased select item is named after its text in
// source, as the engine names it; with no source ("" from DefineView), the
// name is rebuilt from the AST.
func (c *Catalog) deparseViewSelect(sel *nodes.SelectStmt, rawText, source string, db *Database) (string, string, []string) {
	if sel == nil {
		return rawText, rawText, nil
	}

	// Build lookups for table/view metadata: Lookup resolves unqualified names
	// from the database, while SchemaLookup resolves schema-qualified names
	// against their named schema in the catalog.
	lookup := tableLookupForDB(db)
	schemaLookup := c.schemaTableLookup(db)

	// Determine the database charset for CAST resolution.
	charset := db.Charset
	if charset == "" {
		charset = c.defaultCharset
	}

	// Resolve: qualify columns, expand *, normalize JOINs.
	resolver := &deparse.Resolver{
		Lookup:              lookup,
		SchemaLookup:        schemaLookup,
		DefaultCharset:      charset,
		DefaultWeekFormat:   c.session.DefaultWeekFormat,
		NormalizeCastAsYear: !c.hasStoredFunction(db, "cast_as_year"),
		Source:              source,
		DefaultSchema:       db.Name,
		ExactNames:          c.queryNames().exact,
	}
	resolver.Resolve(sel)

	// Extract column names from the resolved target list.
	derivedCols := extractViewColumns(sel, lookup, schemaLookup)

	// Rewrite: NOT folding, boolean context wrapping.
	deparse.RewriteSelectStmt(sel)

	// Deparse: AST → canonical SQL text.
	return resolver.DeparseStored(sel), deparse.DeparseSelect(sel), derivedCols
}

// extractViewColumns extracts column names from a resolved SELECT target list.
// This produces the column list that MySQL would derive for a view. lookup and
// schemaLookup resolve the table of a TABLE query primary, which has no target
// list to read.
func extractViewColumns(sel *nodes.SelectStmt, lookup deparse.TableLookup, schemaLookup deparse.SchemaTableLookup) []string {
	if sel == nil {
		return nil
	}
	// The result columns live on the leftmost output SELECT. Unwrap any
	// parenthesized-query wrappers and walk set-operation left arms to reach it,
	// so a parenthesized or set-op view body (CREATE VIEW v AS (SELECT a, b) or
	// (SELECT 1 AS a) UNION (SELECT 2 AS a)) derives columns from that SELECT.
	// A TABLE query primary is SELECT * FROM t and a VALUES primary a row
	// constructor, so neither has a target list to read. Their columns are
	// derived by the same code the resolver uses for a CTE or derived table
	// over one, which searches the query's own CTE scope before lookup's
	// tables (container-verified: CREATE VIEW v AS TABLE t declares the
	// columns of t, CREATE VIEW v AS VALUES ROW(1,2) declares column_0 and
	// column_1, and WITH x AS (SELECT 1 AS a) TABLE x declares a).
	if primary := deparse.PrimaryOutputColumnsWithSchema(sel, lookup, schemaLookup); primary != nil {
		cols := make([]string, 0, len(primary))
		for _, c := range primary {
			cols = append(cols, c.Name)
		}
		return cols
	}
	sel = nodes.LeftmostQueryLeaf(sel)
	var cols []string
	for _, target := range sel.TargetList {
		if rt, ok := target.(*nodes.ResTarget); ok {
			if rt.Name != "" {
				cols = append(cols, rt.Name)
			} else if cr, ok := rt.Val.(*nodes.ColumnRef); ok {
				cols = append(cols, cr.Column)
			} else {
				cols = append(cols, nodeToSQL(rt.Val))
			}
		} else if cr, ok := target.(*nodes.ColumnRef); ok {
			cols = append(cols, cr.Column)
		} else {
			cols = append(cols, nodeToSQL(target))
		}
	}
	return cols
}

// tableLookupForDB returns a deparse.TableLookup function that resolves table
// and view names from the given database's Tables and Views maps.
func tableLookupForDB(db *Database) deparse.TableLookup {
	return func(tableName string) *deparse.ResolverTable {
		key := db.relationKey(tableName)
		// Try tables first (excluding system-hidden columns such as functional-index backing columns).
		tbl := db.Tables[key]
		if tbl != nil {
			visible := tbl.VisibleColumns()
			cols := make([]deparse.ResolverColumn, len(visible))
			for i, c := range visible {
				cols[i] = deparse.ResolverColumn{
					Name:      c.Name,
					Position:  c.Position,
					DataType:  toLower(c.DataType),
					Scale:     columnDeparseScale(c),
					Invisible: c.Invisible,
				}
			}
			return &deparse.ResolverTable{
				Name:    tbl.Name,
				Columns: cols,
			}
		}
		// Fall back to views.
		v := db.Views[key]
		if v != nil {
			cols := make([]deparse.ResolverColumn, len(v.Columns))
			for i, colName := range v.Columns {
				cols[i] = deparse.ResolverColumn{
					Name:     colName,
					Position: i + 1,
				}
			}
			return &deparse.ResolverTable{
				Name:    v.Name,
				Columns: cols,
				View:    true,
			}
		}
		return nil
	}
}

// schemaTableLookup returns a deparse.SchemaTableLookup that resolves
// schema-qualified table/view names in the catalog (or falls back to defaultDB
// when schema is empty).
func (c *Catalog) schemaTableLookup(defaultDB *Database) deparse.SchemaTableLookup {
	return func(schema, tableName string) *deparse.ResolverTable {
		targetDB := defaultDB
		if schema != "" {
			targetDB = c.GetDatabase(schema)
		}
		if targetDB == nil {
			return nil
		}
		return tableLookupForDB(targetDB)(tableName)
	}
}

func (c *Catalog) hasStoredFunction(viewDB *Database, lowerName string) bool {
	if c != nil {
		if curDB := c.GetDatabase(c.CurrentDatabase()); curDB != nil && curDB.Functions[lowerName] != nil {
			return true
		}
	}
	return viewDB != nil && viewDB.Functions[lowerName] != nil
}

// columnDeparseScale returns a column's fractional seconds precision (for
// TIME/DATETIME/TIMESTAMP) or decimal scale (for DECIMAL/NUMERIC) for view
// deparsing.
func columnDeparseScale(col *Column) int {
	if col == nil {
		return 0
	}
	switch toLower(col.DataType) {
	case "datetime", "timestamp", "time":
		return columnTemporalFSP(col)
	case "decimal", "numeric":
		if pt := parseColumnType(col.ColumnType); pt.scale > 0 {
			return pt.scale
		}
	}
	return 0
}

// ShowCreateView produces MySQL 8.0-compatible SHOW CREATE VIEW output, as a
// session in the catalog's current database reads it (showCreateView).
// Returns "" if the database or view does not exist.
func (c *Catalog) ShowCreateView(database, name string) string {
	db := c.GetDatabase(database)
	if db == nil {
		return ""
	}
	v := db.Views[db.relationKey(name)]
	if v == nil {
		return ""
	}
	session := c.CurrentDatabase()
	if session != "" && c.sameDatabase(session, db.Name) {
		session = db.Name
	}
	return showCreateView(v, session)
}

// bodyInSession is the view's body as SHOW CREATE VIEW prints it in a session
// whose current database is session ("" for none): as stored, or with the
// session database's qualifier left out of its table and column references.
// In the view's own database that is the body as the resolver wrote it
// (ownBody), which keeps the qualifier where a CTE or a nearer table of the
// name would otherwise take the reference.
func (v *View) bodyInSession(session string) string {
	switch {
	case session == "":
		return v.Definition
	case session == v.databaseName() && v.ownBody != "":
		return v.ownBody
	}
	return stripViewBodyDatabaseQualifier(v.Definition, session)
}

// formatDefiner ensures the definer string is backtick-quoted per MySQL 8.0 format.
// Input can be: `root`@`%`, root@%, 'root'@'%', etc.
// Output: `root`@`%`
func formatDefiner(definer string) string {
	// If already formatted with backticks, return as-is.
	if strings.HasPrefix(definer, "`") && strings.Contains(definer, "@") {
		return definer
	}
	// Split on @
	parts := strings.SplitN(definer, "@", 2)
	if len(parts) == 1 {
		// No @ — just backtick-quote the whole thing.
		return "`" + strings.Trim(parts[0], "`'") + "`"
	}
	user := strings.Trim(parts[0], "`'")
	host := strings.Trim(parts[1], "`'")
	return fmt.Sprintf("`%s`@`%s`", user, host)
}

// showCreateView produces the SHOW CREATE VIEW output for a view, as a session
// whose current database is session ("" for none) reads it. MySQL 8.0 format:
//
//	CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `view_name` AS select_statement
//	WITH CASCADED CHECK OPTION
//
// SHOW CREATE VIEW prints the stored body again with QT_NO_DEFAULT_DB, which
// leaves out the qualifier of the session's database, and names the view
// without its database when the view is in that database (mysql:8.0.46
// sql/sql_show.cc view_store_create_info).
func showCreateView(v *View, session string) string {
	var b strings.Builder

	b.WriteString("CREATE")

	// ALGORITHM — MySQL 8.0 always shows ALGORITHM, defaults to UNDEFINED.
	algorithm := v.Algorithm
	if algorithm == "" {
		algorithm = "UNDEFINED"
	}
	b.WriteString(fmt.Sprintf(" ALGORITHM=%s", strings.ToUpper(algorithm)))

	// DEFINER — MySQL 8.0 always shows DEFINER with backtick-quoted user@host.
	if v.Definer != "" {
		b.WriteString(fmt.Sprintf(" DEFINER=%s", formatDefiner(v.Definer)))
	}

	// SQL SECURITY — MySQL 8.0 always shows SQL SECURITY, defaults to DEFINER.
	sqlSecurity := v.SqlSecurity
	if sqlSecurity == "" {
		sqlSecurity = "DEFINER"
	}
	b.WriteString(fmt.Sprintf(" SQL SECURITY %s", strings.ToUpper(sqlSecurity)))

	// VIEW name
	b.WriteString(" VIEW ")
	if db := v.databaseName(); db != "" && db != session {
		b.WriteString(quoteIdent(db) + ".")
	}
	b.WriteString(quoteIdent(v.Name))

	// Column list (only if explicitly specified by user in CREATE VIEW).
	if v.ExplicitColumns && len(v.Columns) > 0 {
		cols := make([]string, len(v.Columns))
		for i, c := range v.Columns {
			cols[i] = quoteIdent(c)
		}
		b.WriteString(fmt.Sprintf(" (%s)", strings.Join(cols, ",")))
	}

	// AS select_statement
	b.WriteString(" AS ")
	b.WriteString(v.bodyInSession(session))

	// WITH CHECK OPTION
	if v.CheckOption != "" {
		b.WriteString(fmt.Sprintf(" WITH %s CHECK OPTION", strings.ToUpper(v.CheckOption)))
	}

	return b.String()
}
