package validate

import (
	"strings"

	nodes "github.com/bytebase/omni/oceanbase/ast"
)

// What OceanBase's PL resolver is known to pass, whatever tables, routines and session the
// statement meets. Each entry was measured on 4.3.5.6 by creating a procedure that holds it
// before an error the server raises: the server raised it every time
// (TestResolverPasses). An expression, type or statement not listed may be one at which
// the resolver stops without refusing the program.

// plainTypes are the types that resolve, cast to each other and compare in any expression.
// The resolver stops at some casts and comparisons of the others, such as a SET of a
// LONGTEXT to a number or of a YEAR to a FLOAT.
var plainTypes = map[string]bool{
	"tinyint": true, "smallint": true, "mediumint": true, "int": true, "integer": true, "bigint": true,
	"bool": true, "boolean": true, "decimal": true, "numeric": true, "float": true, "double": true, "real": true,
	"char": true, "varchar": true, "tinytext": true, "text": true, "mediumtext": true,
	"date": true, "time": true, "datetime": true, "timestamp": true,
}

// isPlainType reports whether the type is one of plainTypes, in the database's collation:
// an unknown character set, and a comparison of two collations, stop the resolver.
func isPlainType(t *nodes.DataType) bool {
	return t != nil && plainTypes[strings.ToLower(t.Name)] && t.Charset == "" && t.Collate == "" && !t.Binary && t.Scale <= t.Length
}

// plainFunctions are builtins that resolve over plain arguments, with the fewest and most
// arguments they take. One argument too few or many stops the resolver.
var plainFunctions = map[string][2]int{
	"ABS": {1, 1}, "CEIL": {1, 1}, "CEILING": {1, 1}, "FLOOR": {1, 1}, "MOD": {2, 2}, "ROUND": {1, 2}, "RAND": {0, 1},
	"GREATEST": {2, 3}, "LEAST": {2, 3},
	"IF": {3, 3}, "IFNULL": {2, 2}, "ISNULL": {1, 1}, "NULLIF": {2, 2},
	"CONCAT": {1, 3}, "CONCAT_WS": {2, 3}, "CHAR_LENGTH": {1, 1}, "LENGTH": {1, 1}, "LOWER": {1, 1}, "UPPER": {1, 1},
	"LTRIM": {1, 1}, "RTRIM": {1, 1}, "SUBSTR": {2, 3}, "SUBSTRING": {2, 3}, "SUBSTRING_INDEX": {3, 3}, "REPLACE": {3, 3},
	"LOCATE": {2, 3}, "INSTR": {2, 2}, "LPAD": {3, 3}, "RPAD": {3, 3}, "FIND_IN_SET": {2, 2},
	"NOW": {0, 0}, "CURRENT_TIMESTAMP": {0, 0}, "CURDATE": {0, 0}, "CURRENT_DATE": {0, 0}, "CURTIME": {0, 0}, "SYSDATE": {0, 0},
	"DATE": {1, 1}, "YEAR": {1, 1}, "MONTH": {1, 1}, "DAY": {1, 1}, "DATEDIFF": {2, 2}, "DATE_FORMAT": {2, 2}, "UNIX_TIMESTAMP": {0, 1},
	"LAST_INSERT_ID": {0, 1}, "ROW_COUNT": {0, 0}, "FOUND_ROWS": {0, 0}, "CONNECTION_ID": {0, 0}, "DATABASE": {0, 0}, "UUID": {0, 0},
}

// pseudoVariables are the names an expression may hold with no declaration.
var pseudoVariables = map[string]bool{"sqlcode": true, "sqlerrm": true, "nextval": true, "currval": true}

// checkExpr holds an expression of a program's own statement to the variables in reach.
func (v *validator) checkExpr(expr nodes.ExprNode) {
	if c := v.undeclaredIn(expr); c != nil {
		v.emit("undeclared_variable", 1327, "Undeclared variable", c.Column, c.Loc)
	}
}

// undeclaredIn returns the first variable of an expression that isn't declared, for which
// the resolver refuses the program. It ends the walk at an expression that isn't one of
// plain variables, literals, operators and functions, at which the resolver may stop. One
// with a subquery or an @ variable is SQL, which is resolved when the program runs.
func (v *validator) undeclaredIn(expr nodes.ExprNode) *nodes.ColumnRef {
	// NEW.col and OLD.col have the column's type and collation, so they pass alone.
	if c, ok := expr.(*nodes.ColumnRef); ok && c.Table != "" && !c.Star {
		return nil
	}
	ok, isSQL := true, false
	var undeclared *nodes.ColumnRef
	nodes.Inspect(expr, func(n nodes.Node) bool {
		if !ok {
			return false
		}
		switch n := n.(type) {
		case nil, *nodes.IntLit, *nodes.BoolLit, *nodes.NullLit, *nodes.ParenExpr,
			*nodes.IsExpr, *nodes.LikeExpr, *nodes.BetweenExpr, *nodes.CaseExpr, *nodes.CaseWhen:
		case *nodes.SubqueryExpr, *nodes.ExistsExpr:
			isSQL = true
			ok = v.limitsResolve(n)
			return false
		case *nodes.InExpr:
			ok = n.Select == nil
		case *nodes.FloatLit:
			// 1e400 is out of range.
			ok = !strings.ContainsAny(n.Value, "eE")
		case *nodes.StringLit:
			ok = n.Charset == "" && !n.National
		case *nodes.VariableRef:
			isSQL = true
			ok = !n.System || systemVariables[lower(n.Name)]
		case *nodes.ColumnRef:
			ok = n.Table == "" && !v.scope.hasCursorVar(n.Column)
			if name := lower(n.Column); undeclared == nil && !v.scope.hasVar(name) && !systemVariables[name] && !pseudoVariables[name] {
				undeclared = n
			}
		case *nodes.UnaryExpr:
			ok = n.Op != nodes.UnaryBinary
		case *nodes.BinaryExpr:
			switch n.Op {
			case nodes.BinOpRegexp, nodes.BinOpLikeEscape, nodes.BinOpAssign, nodes.BinOpJsonExtract, nodes.BinOpJsonUnquote, nodes.BinOpSoundsLike:
				ok = false
			}
		case *nodes.FuncCallExpr:
			arity, known := plainFunctions[strings.ToUpper(n.Name)]
			ok = known && n.Schema == "" && n.Over == nil && len(n.Args) >= arity[0] && len(n.Args) <= arity[1]
		default:
			ok = false
		}
		return ok
	})
	v.giveUpUnless(ok)
	if isSQL {
		return nil
	}
	return undeclared
}

// limitsResolve reports whether every variable a statement's LIMITs name is declared. The
// resolver stops at one that isn't.
func (v *validator) limitsResolve(stmt nodes.Node) bool {
	ok := true
	// Inspect doesn't reach the rows of VALUES.
	inRows := func(rows [][]nodes.ExprNode) {
		for _, row := range rows {
			for _, e := range row {
				ok = ok && v.limitsResolve(e)
			}
		}
	}
	nodes.Inspect(stmt, func(n nodes.Node) bool {
		switch n := n.(type) {
		case *nodes.InsertStmt:
			inRows(n.Values)
		case *nodes.ValuesStmt:
			inRows(n.Rows)
		case *nodes.Limit:
			for _, e := range []nodes.ExprNode{n.Count, n.Offset} {
				if c, isVar := e.(*nodes.ColumnRef); isVar && (c.Table != "" || !v.scope.declares(c.Column)) {
					ok = false
				}
			}
		}
		return ok
	})
	return ok
}

// passes reports whether the resolver is known to pass a statement whatever it names, or
// to refuse the program at it. A SQL statement is resolved again when the program runs, so
// a missing table doesn't stop the resolver. The DDL of a trigger or an event does.
func passes(stmt nodes.Node) bool {
	switch s := stmt.(type) {
	case *nodes.SelectStmt, *nodes.InsertStmt, *nodes.UpdateStmt, *nodes.DeleteStmt,
		*nodes.CreateTableStmt, *nodes.AlterTableStmt, *nodes.DropTableStmt, *nodes.TruncateStmt, *nodes.RenameTableStmt,
		*nodes.CreateIndexStmt, *nodes.DropIndexStmt, *nodes.CreateViewStmt, *nodes.DropViewStmt,
		*nodes.BeginStmt, *nodes.CommitStmt, *nodes.RollbackStmt, *nodes.SavepointStmt, *nodes.SetTransactionStmt,
		*nodes.PrepareStmt, *nodes.ExecuteStmt, *nodes.DeallocateStmt,
		*nodes.SignalStmt, *nodes.ResignalStmt, *nodes.GetDiagnosticsStmt:
		return true
	case *nodes.CallStmt:
		// CALL stops the resolver where the database is missing, and where a procedure's
		// OUT parameter gets no variable.
		if s.Name.Schema != "" {
			return false
		}
		for _, arg := range s.Args {
			switch a := arg.(type) {
			case *nodes.ColumnRef:
			case *nodes.VariableRef:
				if a.System {
					return false
				}
			default:
				return false
			}
		}
		return true
	}
	return false
}
