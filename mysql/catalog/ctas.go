package catalog

import (
	"fmt"
	"strings"
	"unicode/utf8"

	nodes "github.com/bytebase/omni/mysql/ast"
	"github.com/bytebase/omni/mysql/deparse"
)

// A CREATE TABLE ... SELECT makes a column of each of its query's result
// columns, after the columns the statement declares (create_table_from_items,
// sql/sql_insert.cc). A result column that a declared column names is the
// declared column, at the result column's place, with the result column's
// comment; the declared columns no result column names come first
// (mysql_prepare_create_table, sql/sql_table.cc). What a result column keeps
// depends on what it reads (generate_create_field, sql/field.cc; the
// Create_field it builds, sql/create_field.cc), as mysql:8.0.46 stores it:
//
//   - a column the query reads from its table keeps the column's type,
//     character set and collation, comment, default and ON UPDATE, and its
//     nullability unless an outer join makes it nullable. It loses its
//     AUTO_INCREMENT, and a generated column is a plain one;
//   - a column the query reads through a view, a derived table or a CTE keeps
//     the column's type, comment and default expression, and its lack of a
//     default where it is NOT NULL with none, and loses a constant or
//     CURRENT_TIMESTAMP default and its ON UPDATE;
//   - any other result, an expression or a set operation's column, has the
//     expression's type and no comment.
//
// A NOT NULL column that keeps no default takes its type's zero, which the
// empty record MySQL makes the table from holds, as its default. A date, or
// a time with a date, in strict mode, a spatial column, and a BLOB, TEXT or
// JSON column take none.

// A selectColumn is what a column of a CREATE TABLE ... SELECT takes from the
// query's result column besides its definition.
type selectColumn struct {
	// source is the table column the result column reads as it is, or nil
	// for a result the query computes.
	source *Column
	// direct is whether the query reads source from its table itself rather
	// than through a view, a derived table or a CTE.
	direct bool
	// declared is whether a declared column redefines the result column.
	declared bool
	comment  string
}

// selectTableColumns returns the column definitions of a CREATE TABLE ...
// SELECT, the declared columns merged with the query's result columns, and
// what each result column takes besides (applySelectColumn). db is the
// table's database, q is the analyzed query, and charset and collation are
// the table's. ok is false when a result column's type is unknown: the
// catalog then makes no column of the query.
//
// It resolves stmt.Select in place, as CREATE VIEW does its body.
func (c *Catalog) selectTableColumns(db *Database, stmt *nodes.CreateTableStmt, q *Query, source, charset, collation string) (defs []*nodes.ColumnDef, taken map[*nodes.ColumnDef]*selectColumn, ok bool, err error) {
	if err := checkSelectColumnNames(stmt.Select, source); err != nil {
		return nil, nil, false, err
	}
	// The query reads its unqualified names in the session's database, as
	// analyzeViewBody read them, not in the table's, and reads the session's
	// tables, a temporary table before one of the database's.
	qdb := c.GetDatabase(c.CurrentDatabase())
	if qdb == nil {
		qdb = db
	}
	reading := c.readingSessionQuery
	c.readingSessionQuery = true
	defer func() { c.readingSessionQuery = reading }()
	_, _, names := c.deparseViewSelect(stmt.Select, "", source, qdb)
	// The query's columns are read as a view's, through one memo
	// (withTargetMemo) for both.
	reader := c.withTargetMemo()
	meta, err := inferViewColumnMetadata(reader, stmt.Select, names, qdb, q)
	if err != nil {
		return nil, nil, false, err
	}
	results := reader.viewColumnsToProto(qdb, &View{Database: qdb, Columns: names, ColumnMetadata: meta, AnalyzedQuery: q})
	if len(results) != len(names) {
		return nil, nil, false, nil
	}

	declared := make(map[string]*nodes.ColumnDef, len(stmt.Columns))
	for _, def := range stmt.Columns {
		if key := toLower(def.Name); declared[key] == nil {
			declared[key] = def
		}
	}
	taken = make(map[*nodes.ColumnDef]*selectColumn, len(results))
	var redefined []*nodes.ColumnDef
	resultDefs := make([]*nodes.ColumnDef, 0, len(results))
	seen := make(map[string]bool, len(results))
	for i, r := range results {
		// A star takes the names of the columns it expands, which a table's
		// columns cannot take either when they are invalid.
		if err := checkColumnName(r.Name); err != nil {
			return nil, nil, false, err
		}
		key := toLower(r.Name)
		if seen[key] {
			return nil, nil, false, errDupColumn(r.Name)
		}
		seen[key] = true
		sc := &selectColumn{}
		if q.SetOp == SetOpNone {
			sc.source, sc.direct = c.selectSourceColumn(qdb, q, nthNonJunkTarget(q, i), 0)
		}
		if sc.source != nil {
			sc.comment = sc.source.Comment
		}
		if def := declared[key]; def != nil {
			sc.declared = true
			redefined = append(redefined, def)
			resultDefs = append(resultDefs, def)
			taken[def] = sc
			continue
		}
		colType := r.Type
		if sc.direct {
			colType = sc.source.ColumnType
		}
		if colType == "" {
			return nil, nil, false, nil
		}
		typeName, err := parseTypeName(colType)
		if err != nil {
			return nil, nil, false, nil
		}
		cs, coll := r.CharacterSet, r.Collation
		if sc.direct {
			cs, coll = sc.source.Charset, sc.source.Collation
		}
		// A character column of the binary character set reads as a binary
		// type, which carries it, but an ENUM or a SET keeps CHARACTER SET
		// binary, as mysql:8.0.46 keeps it on a column it reads directly or
		// through a view or a derived table.
		keepsBinary := eqFoldStr(typeName.Name, "enum") || eqFoldStr(typeName.Name, "set")
		if cs != "" && (keepsBinary || !strings.EqualFold(cs, "binary")) && (!eqFoldStr(cs, charset) || coll != "" && !eqFoldStr(coll, collation)) {
			typeName.Charset = cs
			typeName.Collate = coll
		}
		if sc.source != nil && sc.source.HasSRID {
			typeName.SRID = sc.source.SRID
			typeName.HasSRID = true
		}
		def := &nodes.ColumnDef{Name: r.Name, TypeName: typeName, Comment: sc.comment}
		if !r.Nullable {
			def.Constraints = append(def.Constraints, &nodes.ColumnConstraint{Type: nodes.ColConstrNotNull})
		}
		if sc.source != nil && sc.source.NotSecondary {
			def.Constraints = append(def.Constraints, &nodes.ColumnConstraint{Type: nodes.ColConstrNotSecondary})
		}
		resultDefs = append(resultDefs, def)
		taken[def] = sc
	}
	defs = make([]*nodes.ColumnDef, 0, len(stmt.Columns)+len(resultDefs))
	for _, def := range stmt.Columns {
		if !containsColumnDef(redefined, def) {
			defs = append(defs, def)
		}
	}
	return append(defs, resultDefs...), taken, true, nil
}

func containsColumnDef(defs []*nodes.ColumnDef, def *nodes.ColumnDef) bool {
	for _, d := range defs {
		if d == def {
			return true
		}
	}
	return false
}

// selectSourceColumn returns the table column a result column reads as it
// is, and whether the query reads it from its table itself: through a view,
// a derived table or a CTE, MySQL reads it by reference. The query and its
// derived tables and CTEs read a temporary table where one shadows the
// database's; a view reads its base tables (relationTable).
func (c *Catalog) selectSourceColumn(db *Database, q *Query, te *TargetEntryQ, depth int) (*Column, bool) {
	if q == nil || te == nil || depth > 16 {
		return nil, false
	}
	ve, ok := te.Expr.(*VarExprQ)
	if !ok || ve.LevelsUp != 0 || ve.RangeIdx < 0 || ve.RangeIdx >= len(q.RangeTable) {
		return nil, false
	}
	rte := q.RangeTable[ve.RangeIdx]
	if ve.AttNum < 1 || ve.AttNum > len(rte.ColNames) {
		return nil, false
	}
	switch rte.Kind {
	case RTERelation:
		rdb := db
		if rte.DBName != "" {
			rdb = c.GetDatabase(rte.DBName)
		}
		if rdb == nil {
			return nil, false
		}
		if t := relationTable(rdb, rte); t != nil {
			col := t.GetColumn(rte.ColNames[ve.AttNum-1])
			return col, col != nil && depth == 0
		}
		if v := rdb.Views[rdb.relationKey(rte.TableName)]; v != nil && v.AnalyzedQuery != nil && v.AnalyzedQuery.SetOp == SetOpNone {
			col, _ := c.selectSourceColumn(rdb, v.AnalyzedQuery, nthNonJunkTarget(v.AnalyzedQuery, ve.AttNum-1), depth+1)
			return col, false
		}
	case RTESubquery, RTECTE:
		if sq := rte.Subquery; sq != nil && sq.SetOp == SetOpNone {
			col, _ := c.selectSourceColumn(db, sq, nthNonJunkTarget(sq, ve.AttNum-1), depth+1)
			return col, false
		}
	}
	return nil, false
}

// applySelectColumn gives a column a CREATE TABLE ... SELECT made what it
// takes from its result column besides its definition: the result column's
// comment, and, unless a declared column redefines it, its default and ON
// UPDATE.
func (c *Catalog) applySelectColumn(col *Column, sc *selectColumn) {
	col.Comment = sc.comment
	if sc.declared {
		return
	}
	if src := sc.source; src != nil {
		if sc.direct {
			col.OnUpdate, col.OnUpdateKind = src.OnUpdate, src.OnUpdateKind
		}
		// A NOT NULL column with no default keeps having none
		// (NO_DEFAULT_VALUE_FLAG), wherever the query reads it.
		if src.Default == nil && !src.Nullable && !src.AutoIncrement {
			return
		}
		if src.Default != nil && (sc.direct || src.DefaultIsExpr) {
			v := *src.Default
			col.Default = &v
			col.DefaultKind = src.DefaultKind
			col.DefaultIsExpr = src.DefaultIsExpr
			col.DefaultExprNode = src.DefaultExprNode
			col.DefaultTimestampUTC = src.DefaultTimestampUTC
			col.DefaultDropped = false
			return
		}
	}
	if col.Nullable {
		return
	}
	if zero := c.zeroDefault(col); zero != nil {
		c.setColumnDefaultFromExpr(col, zero)
	}
}

// zeroDefault is the default a NOT NULL column of a CREATE TABLE ... SELECT
// that keeps none of its own shows: its type's zero, or nil for a type that
// takes none.
func (c *Catalog) zeroDefault(col *Column) nodes.ExprNode {
	switch dt := toLower(col.DataType); dt {
	case "tinyint", "smallint", "mediumint", "int", "integer", "bigint", "decimal", "float", "double", "year", "time":
		return &nodes.IntLit{Value: 0}
	case "bit":
		if expr, err := parseExpr("b'0'"); err == nil {
			return expr
		}
	case "char", "varchar", "varbinary", "set":
		return &nodes.StringLit{Value: ""}
	case "binary":
		if col.ColumnType == "binary(0)" {
			return &nodes.StringLit{Value: ""}
		}
	case "date", "datetime", "timestamp":
		if c.isStrictSQLMode() {
			return nil
		}
		zero := "0000-00-00"
		if dt != "date" {
			zero += " 00:00:00"
			if fsp := temporalTypeFsp(col.ColumnType); fsp > 0 {
				zero += "." + strings.Repeat("0", fsp)
			}
		}
		return &nodes.StringLit{Value: zero}
	}
	return nil
}

// temporalTypeFsp is the fractional seconds precision a time type names, as
// in datetime(3).
func temporalTypeFsp(columnType string) int {
	open := strings.IndexByte(columnType, '(')
	end := strings.IndexByte(columnType, ')')
	if open < 0 || end < open {
		return 0
	}
	n := 0
	for _, r := range columnType[open+1 : end] {
		if r < '0' || r > '9' {
			return 0
		}
		n = n*10 + int(r-'0')
	}
	return n
}

// checkSelectColumnNames refuses a result column named what a table's column
// cannot be, as MySQL refuses a CREATE TABLE ... SELECT that makes one (1166,
// check_column_name in sql/table.cc): an empty name, one longer than 64
// characters, or one that ends in a space. A view names such an unaliased
// item Name_exp_N; a table keeps the item's text, and so does a derived table
// or a CTE whose columns a star expands into the table's: mysql:8.0.46
// refuses `CREATE TABLE t AS SELECT * FROM (SELECT 'b ') d` with 1166.
func checkSelectColumnNames(sel *nodes.SelectStmt, source string) error {
	return checkQueryColumnNames(sel, source, nil, 0)
}

// checkQueryColumnNames checks the names sel's result columns take
// (checkSelectColumnNames), with ctes the CTEs its FROM can name.
func checkQueryColumnNames(sel *nodes.SelectStmt, source string, ctes []*nodes.CommonTableExpr, depth int) error {
	leaf := nodes.LeftmostQueryLeaf(sel)
	if leaf == nil || depth > 16 {
		return nil
	}
	if sel != leaf {
		ctes = append(ctes[:len(ctes):len(ctes)], sel.CTEs...)
	}
	ctes = append(ctes[:len(ctes):len(ctes)], leaf.CTEs...)
	for _, target := range leaf.TargetList {
		name, expr := "", target
		if rt, ok := target.(*nodes.ResTarget); ok {
			name, expr = rt.Name, rt.Val
		}
		if name == "" {
			if cr, ok := expr.(*nodes.ColumnRef); ok && cr.Star {
				if cr.Schema != "" {
					continue
				}
				for _, from := range leaf.From {
					if err := checkStarColumnNames(from, cr.Table, source, ctes, depth); err != nil {
						return err
					}
				}
				continue
			}
			if _, ok := expr.(*nodes.StarExpr); ok {
				for _, from := range leaf.From {
					if err := checkStarColumnNames(from, "", source, ctes, depth); err != nil {
						return err
					}
				}
				continue
			}
			n, ok := deparse.ItemName(source, expr)
			if !ok {
				continue
			}
			name = n
		}
		if err := checkColumnName(name); err != nil {
			return err
		}
	}
	return nil
}

// checkStarColumnNames checks the names of the columns a star expands from
// te, a derived table's or a CTE's that names them by its items; qualifier
// is the star's table, or "" for every table. A name that matches a CTE or
// an alias only when case folds is left alone.
func checkStarColumnNames(te nodes.TableExpr, qualifier, source string, ctes []*nodes.CommonTableExpr, depth int) error {
	switch n := te.(type) {
	case *nodes.JoinClause:
		if err := checkStarColumnNames(n.Left, qualifier, source, ctes, depth); err != nil {
			return err
		}
		return checkStarColumnNames(n.Right, qualifier, source, ctes, depth)
	case *nodes.SubqueryExpr:
		if len(n.Columns) > 0 || qualifier != "" && n.Alias != qualifier {
			return nil
		}
		return checkQueryColumnNames(n.Select, source, ctes, depth+1)
	case *nodes.TableRef:
		if n.Schema != "" {
			return nil
		}
		ref := n.Name
		if n.Alias != "" {
			ref = n.Alias
		}
		if qualifier != "" && qualifier != ref {
			return nil
		}
		for i := len(ctes) - 1; i >= 0; i-- {
			if ctes[i].Name == n.Name {
				if len(ctes[i].Columns) > 0 {
					return nil
				}
				return checkQueryColumnNames(ctes[i].Select, source, ctes[:i], depth+1)
			}
		}
	}
	return nil
}

// checkColumnName refuses a name a table's column cannot take (1166).
func checkColumnName(name string) error {
	if name == "" || utf8.RuneCountInString(name) > 64 || strings.HasSuffix(name, " ") {
		return &Error{Code: 1166, SQLState: "42000", Message: fmt.Sprintf("Incorrect column name '%s'", name)}
	}
	return nil
}
