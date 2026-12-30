package deparse

import (
	"slices"

	"github.com/bytebase/omni/snowflake/ast"
)

// parameter is one parameter of a routine.
type parameter struct {
	name     string
	kind     ast.TypeKind
	optional bool
}

// argument is what a call passes for a parameter. name is empty for one passed
// by position, and kind TypeUnknown for one whose text does not tell its type.
type argument struct {
	name string
	kind ast.TypeKind
}

// called returns the routines of one name that a call can be of. The one whose
// parameters are of the very types the call passes is the one the server picks.
// Where a type is not known, any routine that takes the arguments can be.
//
// https://docs.snowflake.com/en/developer-guide/udf-stored-procedure-naming-conventions#overloading-procedures-and-functions
func called(objects []*object, call []argument) []*object {
	if call == nil || len(objects) < 2 {
		return objects
	}
	var fit []*object
	for _, o := range objects {
		if o.parameters == nil {
			fit = append(fit, o)
			continue
		}
		switch takes, exact := match(o.parameters, call); {
		case exact:
			return []*object{o}
		case takes:
			fit = append(fit, o)
		}
	}
	if fit == nil {
		return objects
	}
	return fit
}

// match reports whether a routine takes the arguments of a call, and whether
// they are of the types of its parameters.
func match(parameters []parameter, call []argument) (takes, exact bool) {
	passed := make([]bool, len(parameters))
	exact = true
	for i, a := range call {
		if a.name != "" {
			i = slices.IndexFunc(parameters, func(p parameter) bool { return p.name == a.name })
		}
		if i < 0 || i >= len(parameters) {
			return false, false
		}
		passed[i] = true
		exact = exact && a.kind != ast.TypeUnknown && a.kind == parameters[i].kind
	}
	for i, p := range parameters {
		if !passed[i] && !p.optional {
			return false, false
		}
	}
	return true, exact
}

func parametersOf(routine *ast.CreateRoutineStmt) []parameter {
	parameters := make([]parameter, 0, len(routine.Args))
	for _, arg := range routine.Args {
		parameters = append(parameters, parameter{name: arg.Name.Normalize(), kind: kindOfType(arg.Type), optional: arg.Default != nil})
	}
	return parameters
}

// argumentsOf returns what a call in text, the body of a routine that has
// parameters, passes. It is nil for F(*) and F(** X), which pass any number of
// arguments.
func argumentsOf(call *ast.FuncCallExpr, text string, parameters []parameter) []argument {
	arguments := make([]argument, 0, len(call.Args))
	for _, arg := range call.Args {
		var a argument
		if named, ok := arg.(*ast.CallArg); ok {
			a.name, arg = named.Name.Normalize(), named.Value
		}
		star := arg
		if spread, ok := arg.(*ast.BinaryExpr); ok {
			// The parser reads ** X as a product of a star.
			star = spread.Left
		}
		if _, ok := star.(*ast.StarExpr); ok {
			return nil
		}
		a.kind = kindOfValue(arg, text, parameters)
		arguments = append(arguments, a)
	}
	return arguments
}

// kindOfValue returns the type of an expression of text that tells it.
func kindOfValue(value ast.Node, text string, parameters []parameter) ast.TypeKind {
	switch value := value.(type) {
	case *ast.ParenExpr:
		return kindOfValue(value.Expr, text, parameters)
	case *ast.CastExpr:
		return kindOfType(value.TypeName)
	case *ast.UnaryExpr:
		kind := kindOfValue(value.Expr, text, parameters)
		if value.Op == ast.UnaryNot {
			return ast.TypeBoolean
		} else if kind == ast.TypeNumber || kind == ast.TypeFloat {
			return kind
		}
	case *ast.ColumnRef:
		// A parameter hides a column of its name.
		if len(value.Parts) == 1 {
			for _, p := range parameters {
				if p.name == value.Parts[0].Normalize() {
					return p.kind
				}
			}
		}
	case *ast.Literal:
		switch value.Kind {
		case ast.LitInt, ast.LitFloat:
			return ast.TypeNumber
		case ast.LitBool:
			return ast.TypeBoolean
		case ast.LitString:
			if c := text[value.Loc.Start]; c == 'X' || c == 'x' {
				return ast.TypeBinary
			}
			return ast.TypeVarchar
		default:
		}
	default:
	}
	return ast.TypeUnknown
}

// kindOfType returns the type a type's name stands for, or TypeUnknown for one
// that its kind does not tell apart from another: a TIMESTAMP is what a parameter
// of the session says, a structured type has parts, and a user-defined type has a
// name.
func kindOfType(t *ast.TypeName) ast.TypeKind {
	if t == nil {
		return ast.TypeUnknown
	}
	switch t.Kind {
	case ast.TypeInt:
		return ast.TypeNumber
	case ast.TypeChar:
		return ast.TypeVarchar
	case ast.TypeVarbinary:
		return ast.TypeBinary
	case ast.TypeDateTime:
		return ast.TypeTimestampNTZ
	case ast.TypeTimestamp, ast.TypeObject, ast.TypeArray, ast.TypeVector,
		ast.TypeMap, ast.TypePeriod, ast.TypeInterval, ast.TypeUserDefined:
		return ast.TypeUnknown
	default:
		return t.Kind
	}
}
