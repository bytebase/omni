package parser

import (
	"slices"
	"strings"

	"github.com/bytebase/omni/databricks/ast"
)

// maxConstantDepth is how deep a cell of VALUES may be for checkInlineTable to
// read it, which comes before the check of a tree's height.
const maxConstantDepth = 100

// checkInlineTable refuses the VALUES that the workspace refuses. It evaluates a
// VALUES of constants alone as it parses it: the rows and the list of names are
// as long as each other, and the values of a column have a type in common. One
// with anything else in it waits for the analysis, and so does one in the body of
// a function.
func (p *Parser) checkInlineTable(values *ast.Values) error {
	if p.inFunctionBody {
		return nil
	}
	var wrong error
	var types []string
	for n, row := range values.Rows {
		cells := []ast.Expr{row}
		if items := rowItems(row); items != nil {
			cells = items
		}
		if n == 0 {
			types = make([]string, len(cells))
		} else if len(cells) != len(types) && wrong == nil {
			wrong = p.valuesError(row, "expected %d values in a row of VALUES, got %d", len(types), len(cells))
		}
		for i, cell := range cells {
			typ := p.constantType(cell, 0)
			if typ == "" {
				return nil
			}
			if i >= len(types) || typ == "NULL" {
				continue
			}
			if types[i] != "" && kindOf(types[i]) != kindOf(typ) && wrong == nil {
				wrong = p.valuesError(cell, "a column of VALUES cannot hold both %s and %s", types[i], typ)
			}
			types[i] = typ
		}
	}
	if names := values.Alias; wrong == nil && names != nil && len(names.Columns) > 0 && len(names.Columns) != len(types) {
		wrong = p.valuesError(names, "expected %d names for the columns of VALUES, got %d", len(types), len(names.Columns))
	}
	return wrong
}

func (p *Parser) valuesError(at ast.Node, format string, args ...any) error {
	return p.errorAt(Token{Start: at.GetLoc().Start, End: at.GetLoc().End}, format, args...)
}

// rowItems returns the values of (a, b) or STRUCT(a, b), and nil for others.
func rowItems(e ast.Expr) []ast.Expr {
	switch n := e.(type) {
	case *ast.Row:
		return slices.Concat([]ast.Expr{}, n.Items)
	case *ast.Call:
		if len(n.Name) == 1 && strings.EqualFold(n.Name[0], "STRUCT") {
			return n.Args
		}
	}
	return nil
}

// constantType returns the type of a constant, without its parameters, and an
// empty one where e is no constant or the workspace has yet to convert a part of
// it to another type.
func (p *Parser) constantType(e ast.Expr, depth int) string {
	if depth > maxConstantDepth {
		return ""
	}
	// common returns the type that all have, if they do.
	common := func(exprs ...ast.Expr) string {
		first := ""
		for i, expr := range exprs {
			typ := p.constantType(expr, depth+1)
			if i == 0 {
				first = typ
			}
			if typ == "" || typ != first {
				return ""
			}
		}
		return first
	}
	if items := rowItems(e); items != nil {
		for _, item := range items {
			if p.constantType(item, depth+1) == "" {
				return ""
			}
		}
		return "STRUCT"
	}
	switch n := e.(type) {
	case *ast.Literal:
		typ := literalType(p.src[n.Start:n.End])
		if typ == "STRING" && p.inCreate {
			return "" // until the collation of what is created is known
		}
		return typ
	case *ast.NamedExpr:
		return p.constantType(n.Expr, depth+1)
	case *ast.Cast:
		from, to := kindOf(p.constantType(n.Expr, depth+1)), typeName(n.Type)
		if from != "" && (from == "NULL" || from == "STRING" || from == kindOf(to) || kindOf(to) == "STRING") {
			return to
		}
	case *ast.Case:
		var conditions, results []ast.Expr
		if n.Operand != nil {
			conditions = append(conditions, n.Operand)
		}
		for _, when := range n.Whens {
			conditions, results = append(conditions, when.Cond), append(results, when.Result)
		}
		if n.Else != nil {
			results = append(results, n.Else)
		}
		if typ := common(conditions...); typ != "" && (n.Operand != nil || typ == "BOOLEAN") {
			return common(results...)
		}
	case *ast.Operation:
		typ := common(n.Args...)
		if typ == "" {
			return ""
		}
		switch n.Op {
		case "+", "-", "*", "%":
			if kindOf(typ) == "number" && typ != "DECIMAL" {
				return typ
			}
		case "=", "==", "<>", "!=", "<", "<=", ">", ">=", "<=>", "IN", "NOT IN", "IS NULL", "IS NOT NULL":
			return "BOOLEAN"
		case "AND", "OR", "NOT":
			if typ == "BOOLEAN" {
				return typ
			}
		case "||", "LIKE", "NOT LIKE":
			if typ == "STRING" && n.Op != "||" {
				return "BOOLEAN"
			} else if typ == "STRING" {
				return typ
			}
		}
	}
	return ""
}

// literalType returns the type of a literal, and an empty one for a parameter.
func literalType(text string) string {
	switch c := text[0]; {
	case c == '?' || c == ':':
		return ""
	case c == '\'' || c == '"':
		return "STRING"
	case c >= '0' && c <= '9', c == '.', c == '-', c == '+':
		return numberType(strings.ToUpper(text))
	}
	switch word := typeName(text); word {
	case "TRUE", "FALSE":
		return "BOOLEAN"
	case "X":
		return "BINARY"
	case "R":
		return "STRING"
	default:
		return word // NULL, or the type that the literal starts with
	}
}

func numberType(text string) string {
	switch {
	case strings.HasSuffix(text, "BD"):
		return "DECIMAL"
	case strings.HasSuffix(text, "L"):
		return "BIGINT"
	case strings.HasSuffix(text, "S"):
		return "SMALLINT"
	case strings.HasSuffix(text, "Y"):
		return "TINYINT"
	case strings.HasSuffix(text, "F"):
		return "FLOAT"
	case strings.HasSuffix(text, "D"), strings.Contains(text, "E"):
		return "DOUBLE"
	case strings.Contains(text, "."):
		return "DECIMAL"
	default:
		return "INT"
	}
}

// typeName returns the name of a type without its parameters. An interval is of
// months, or else of time.
func typeName(typ string) string {
	typ = strings.ToUpper(typ)
	name := typ
	if at := strings.IndexFunc(typ, func(r rune) bool { return (r < 'A' || r > 'Z') && r != '_' }); at >= 0 {
		name = typ[:at]
	}
	if name == "INTERVAL" && (strings.Contains(typ, "YEAR") || strings.Contains(typ, "MONTH")) {
		return "INTERVAL MONTH"
	}
	return name
}

// kindOf returns what stands for the types that a column of VALUES can mix.
func kindOf(typ string) string {
	switch typ {
	case "TINYINT", "BYTE", "SMALLINT", "SHORT", "INT", "INTEGER", "BIGINT", "LONG", "FLOAT", "REAL", "DOUBLE", "DECIMAL", "DEC", "NUMERIC":
		return "number"
	case "CHAR", "CHARACTER", "VARCHAR":
		return "STRING"
	case "TIMESTAMP", "TIMESTAMP_NTZ", "TIMESTAMP_LTZ":
		return "DATE"
	default:
		return typ
	}
}
