// Package analysis provides query analysis for PartiQL statements.
// It mirrors bytebase's query validation requirements: rejecting
// DDL/DML/EXEC and extracting basic query structure from SELECT.
package analysis

import "github.com/bytebase/omni/dynamodb/ast"

// QueryAnalysis is the result of analyzing a parsed PartiQL SELECT statement.
type QueryAnalysis struct {
	Projections []Projection
	SelectStar  bool
	Tables      []string // table names from FROM clause
}

// Projection represents one item in the SELECT list.
type Projection struct {
	Name string // output alias; empty if none
	Expr string // string representation of the expression
}

// Analyze extracts basic structure from a PartiQL SELECT statement.
func Analyze(stmt *ast.SelectStmt) *QueryAnalysis {
	qa := &QueryAnalysis{}
	switch {
	case stmt.Star:
		qa.SelectStar = true
	case stmt.Value != nil:
		// SELECT VALUE expr
		qa.Projections = append(qa.Projections, Projection{
			Expr: ast.NodeToString(stmt.Value),
		})
	case stmt.Pivot != nil:
		// SELECT PIVOT v AT k — represent as a single unnamed projection
		qa.Projections = append(qa.Projections, Projection{
			Expr: ast.NodeToString(stmt.Pivot),
		})
	default:
		for _, te := range stmt.Targets {
			p := Projection{Expr: ast.NodeToString(te.Expr)}
			if te.Alias != nil {
				p.Name = *te.Alias
			}
			qa.Projections = append(qa.Projections, p)
		}
	}
	qa.Tables = extractTables(stmt.From)
	return qa
}

// extractTables walks a TableExpr and collects bare table/relation names.
func extractTables(te ast.TableExpr) []string {
	if te == nil {
		return nil
	}
	switch v := te.(type) {
	case *ast.TableRef:
		return []string{v.Name}
	case *ast.AliasedSource:
		return extractTables(v.Source)
	case *ast.VarRef:
		return []string{v.Name}
	case *ast.PathExpr:
		if vr, ok := v.Root.(*ast.VarRef); ok {
			return []string{vr.Name}
		}
	case *ast.JoinExpr:
		left := extractTables(v.Left)
		right := extractTables(v.Right)
		return append(left, right...)
	case *ast.MatchExpr:
		// FROM-position graph match: `FROM <source> MATCH <pattern>`. The
		// relation being matched is MatchExpr.Expr (the left-hand FROM source the
		// MATCH is applied to), e.g. `g` in `SELECT * FROM g MATCH (n)`. The parser
		// binds that source to the same node an ordinary FROM source would (a
		// VarRef for `g`, a PathExpr for `s.g`), both of which satisfy TableExpr,
		// so recurse to collect it exactly like a plain FROM source. The graph
		// pattern itself binds no base relations, so only Expr is walked.
		if src, ok := v.Expr.(ast.TableExpr); ok {
			return extractTables(src)
		}
		return nil
	case *ast.SubLink:
		// subquery in FROM — no simple table name
		return nil
	case *ast.ExprSource:
		// An expression that is not a path or a name, such as `f(x)` in
		// `FROM f(x) AS y` or a collection literal, is a value, not a
		// relation, so it names no table.
		return nil
	case *ast.UnpivotExpr:
		return nil
	}
	return nil
}
