// Package validate finds what OceanBase refuses of a stored program once it has parsed:
// the names and labels its PL resolver can't resolve or finds declared twice, RETURN
// outside a function, and a function without one. OceanBase raises them when it creates
// the program, as oceanbase/catalog and oceanbase/review do with what is found here.
//
// OceanBase stops at the first error, and creates the program all the same when that error
// is not among those ObPLRouter::check_error_in_resolve lists: after SET x = LEFT(a, b) it
// creates a procedure whose next statement leaves a label that isn't there. So the walk
// follows the resolver's order and gives up, reporting nothing, at whatever it doesn't know
// the resolver to pass (see resolves.go).
//
// It reports only what OceanBase 4.3.5.6 refuses, as measured on it
// (TestRoutineValidationOracleAlignment), and not all of that: a variable SELECT ... INTO,
// GET DIAGNOSTICS or CALL names is not looked up, nor the condition SIGNAL names.
//
// Ref: src/pl/ob_pl_resolver.cpp, ob_pl_stmt.cpp and ob_pl_router.cpp, v4.3.5_CE_BP6.
package validate

import (
	"strings"

	nodes "github.com/bytebase/omni/oceanbase/ast"
)

// Options tunes which validators run. Reserved for future strictness toggles.
type Options struct{}

// Validate returns the error OceanBase refuses each procedure, function and trigger the
// list creates with, where it refuses it. An event's body holds SQL statements alone, which
// OceanBase doesn't resolve when it creates the event.
func Validate(list *nodes.List, _ Options) []Diagnostic {
	if list == nil {
		return nil
	}
	v := &validator{}
	for _, stmt := range list.Items {
		v.done = false
		switch s := stmt.(type) {
		case *nodes.CreateFunctionStmt:
			v.walkRoutine(s)
		case *nodes.CreateTriggerStmt:
			v.push(false)
			v.walk(s.Body)
			v.pop()
		}
	}
	return v.diagnostics
}

type validator struct {
	scope       *valScope
	diagnostics []Diagnostic
	plainReturn bool // the function's type is plain, so a RETURN casts to it
	// done is set once the program's verdict is in: OceanBase stops at its first error,
	// and the walk at what OceanBase may stop at without refusing the program.
	done bool
}

func (v *validator) push(handler bool) {
	v.scope = newScope(v.scope, handler)
}

func (v *validator) pop() {
	v.scope = v.scope.parent
}

func (v *validator) emit(code string, errno int, msg, name string, loc nodes.Loc) {
	if v.done {
		return
	}
	v.done = true
	v.diagnostics = append(v.diagnostics, Diagnostic{Code: code, Errno: errno, Message: msg, Name: name, Loc: loc})
}

func (v *validator) walkRoutine(s *nodes.CreateFunctionStmt) {
	if s.Body == nil {
		return
	}
	v.push(false)
	v.scope.isFunction = !s.IsProcedure
	for _, p := range s.Params {
		if v.scope.vars[lower(p.Name)] {
			v.emit("duplicate_parameter", 1330, "Duplicate parameter", p.Name, p.Loc)
		}
		v.scope.vars[lower(p.Name)] = true
	}
	v.plainReturn = isPlainType(s.Returns)
	// An expression over a parameter of another type may not resolve.
	for _, p := range s.Params {
		v.giveUpUnless(isPlainType(p.TypeName))
	}
	v.walk(s.Body)
	v.pop()

	// A RETURN anywhere in the body will do, on a path that is taken or not.
	if !s.IsProcedure && !containsReturn(s.Body) {
		v.emit("function_missing_return", 1320, "No RETURN found in FUNCTION", s.Name.Name, s.Loc)
	}
}

// giveUpUnless ends the walk where OceanBase may have stopped without refusing the program.
func (v *validator) giveUpUnless(ok bool) {
	if !ok {
		v.done = true
	}
}

// walk checks one statement of a body.
func (v *validator) walk(n nodes.Node) {
	if v.done {
		return
	}
	switch s := n.(type) {
	case *nodes.BeginEndBlock:
		v.walkLabeled(s.Label, s.EndLabel, false, s.Stmts, s.Loc)
	case *nodes.WhileStmt:
		v.walkLabeled(s.Label, s.EndLabel, true, s.Stmts, s.Loc, s.Cond)
	case *nodes.RepeatStmt:
		v.walkLabeled(s.Label, s.EndLabel, true, s.Stmts, s.Loc, s.Cond)
	case *nodes.LoopStmt:
		v.walkLabeled(s.Label, s.EndLabel, true, s.Stmts, s.Loc)
	case *nodes.IfStmt:
		v.walkBlock(s.ThenList, s.Cond)
		for _, ei := range s.ElseIfs {
			v.walkBlock(ei.ThenList, ei.Cond)
		}
		v.walkBlock(s.ElseList)
	case *nodes.CaseStmtNode:
		if s.Operand != nil {
			v.checkExpr(s.Operand)
		}
		for _, w := range s.Whens {
			v.walkBlock(w.ThenList, w.Cond)
		}
		v.walkBlock(s.ElseList)
	case *nodes.DeclareVarStmt:
		v.giveUpUnless(isPlainType(s.TypeName))
		if s.Default != nil {
			v.checkExpr(s.Default)
			v.scope.readsVars = v.scope.readsVars || !isLiteral(s.Default)
		}
		for _, name := range s.Names {
			if v.scope.vars[lower(name)] {
				// The resolver stops at a second declaration of a variable a DEFAULT reads.
				v.giveUpUnless(!v.scope.readsVars)
				v.emit("duplicate_variable", 1331, "Duplicate variable", name, s.Loc)
			}
			v.scope.vars[lower(name)] = true
		}
	case *nodes.DeclareConditionStmt:
		// Compared with case, though a handler finds the condition without.
		for _, c := range v.scope.conditions {
			if c.Name == s.Name {
				v.emit("duplicate_condition", 1332, "Duplicate condition", s.Name, s.Loc)
				break
			}
		}
		v.scope.conditions = append(v.scope.conditions, s)
	case *nodes.DeclareCursorStmt:
		v.giveUpUnless(v.limitsResolve(s.Select))
		if v.scope.cursors[lower(s.Name)] {
			v.emit("duplicate_cursor", 1333, "Duplicate cursor", s.Name, s.Loc)
		}
		v.scope.cursors[lower(s.Name)] = true
	case *nodes.DeclareHandlerStmt:
		v.walkDeclareHandler(s)
	case *nodes.LeaveStmt:
		if !v.scope.hasLabel(s.Label, false) {
			v.emit("undeclared_label", 1308, "LEAVE with no matching label", s.Label, s.Loc)
		}
	case *nodes.IterateStmt:
		if !v.scope.hasLabel(s.Label, true) {
			v.emit("undeclared_loop_label", 1308, "ITERATE with no matching label", s.Label, s.Loc)
		}
	case *nodes.OpenCursorStmt:
		v.checkCursor(s.Name, s.Loc)
	case *nodes.CloseCursorStmt:
		v.checkCursor(s.Name, s.Loc)
	case *nodes.FetchCursorStmt:
		v.checkCursor(s.Name, s.Loc)
		for _, c := range s.Into {
			// The resolver passes NEW.col, or refuses the program for another qualified name.
			v.giveUpUnless(!c.Star)
			if c.Table == "" {
				v.checkVariable(c.Column, c.Loc)
			}
		}
	case *nodes.ReturnStmt:
		if !v.scope.isFunction {
			v.emit("return_outside_function", 1313, "RETURN is only allowed in a FUNCTION", "", s.Loc)
		}
		v.checkExpr(s.Expr)
		v.giveUpUnless(v.plainReturn)
	case *nodes.SetStmt:
		for _, a := range s.Assignments {
			v.walkAssignment(a)
		}
	default:
		v.giveUpUnless(passes(n) && v.limitsResolve(n))
	}
}

// walkBlock checks a statement list, which has a scope of its own: a block's, a loop's or
// a branch's. The loop's or branch's condition is read before it, REPEAT's too.
func (v *validator) walkBlock(stmts []nodes.Node, cond ...nodes.ExprNode) {
	for _, c := range cond {
		v.checkExpr(c)
	}
	v.push(false)
	for _, s := range stmts {
		v.walk(s)
	}
	v.pop()
}

// walkLabeled checks a block or a loop. Its label belongs to the scope around it.
func (v *validator) walkLabeled(begin, end string, loop bool, stmts []nodes.Node, loc nodes.Loc, cond ...nodes.ExprNode) {
	// An end label without a begin label is a syntax error (oceanbase/parser's checkLabelMatch).
	if begin != "" && end != "" && lower(begin) != lower(end) {
		v.emit("label_mismatch", 1308, "End label with no matching label", end, loc)
	}
	if begin == "" {
		v.walkBlock(stmts, cond...)
		return
	}
	if v.scope.redefinesLabel(begin) {
		v.emit("duplicate_label", 1309, "Redefining label", begin, loc)
	}
	l := &label{name: begin, loop: loop}
	v.scope.labels = append(v.scope.labels, l)
	v.walkBlock(stmts, cond...)
	l.ended = true
}

// walkDeclareHandler checks the handler's statement before its conditions, as OceanBase
// does. The block's handlers may take a condition value once among them, a named condition
// standing for its value.
func (v *validator) walkDeclareHandler(s *nodes.DeclareHandlerStmt) {
	v.push(true)
	v.walk(s.Stmt)
	v.pop()
	for _, c := range s.Conditions {
		if c.Kind == nodes.HandlerCondName {
			named := v.scope.findCondition(c.Value)
			if named == nil {
				v.emit("undeclared_condition", 1319, "Undefined CONDITION", c.Value, s.Loc)
				continue
			}
			c = named.ConditionValue
		}
		if c.Kind == nodes.HandlerCondErrorCode {
			c.Value = strings.TrimLeft(c.Value, "0")
		}
		if v.scope.handled[c] {
			v.emit("duplicate_handler_condition", 1413, "Duplicate handler declared in the same block", "", s.Loc)
		}
		v.scope.handled[c] = true
	}
}

func (v *validator) checkCursor(name string, loc nodes.Loc) {
	if !v.scope.hasCursor(name) {
		v.emit("undeclared_cursor", 1324, "Undefined CURSOR", name, loc)
	}
}

// checkVariable holds an unscoped target to the variables and cursors in reach and the
// system variables.
func (v *validator) checkVariable(name string, loc nodes.Loc) {
	if !v.scope.hasVar(name) && !v.scope.hasCursorVar(name) {
		v.checkSystemVariable(name, loc)
	}
}

func (v *validator) checkSystemVariable(name string, loc nodes.Loc) {
	if !systemVariables[lower(name)] {
		v.emit("undeclared_variable", 1327, "Undeclared variable", name, loc)
	}
}

// walkAssignment checks one assignment of a SET: its target, then its value.
func (v *validator) walkAssignment(a *nodes.Assignment) {
	// SET NAMES and the charset forms hold their word on the Column field and name no
	// variable.
	if a.CharsetForm {
		return
	}
	name, loc := a.Column.Column, a.Column.Loc
	system, isSystem := strings.CutPrefix(name, "@@")
	if i := strings.LastIndexByte(system, '.'); isSystem && i >= 0 {
		system = system[i+1:]
	}
	switch {
	case a.Column.Table != "":
		// NEW.col, whose column isn't looked up. The resolver may stop at the cast to its type.
		v.checkExpr(a.Value)
		v.giveUpUnless(false)
		return
	case strings.HasPrefix(name, "@") && !isSystem:
		// A user variable needs no declaration.
	case isSystem || a.Scope != "":
		v.checkSystemVariable(system, loc)
		// Its value may be a word, as in SET @@autocommit = a.
		v.undeclaredIn(a.Value)
		return
	default:
		// The resolver stops at a SET of a cursor, which it takes for a variable.
		v.giveUpUnless(!v.scope.hasCursorVar(name))
		v.checkVariable(name, loc)
	}
	v.checkExpr(a.Value)
}

func isLiteral(expr nodes.ExprNode) bool {
	switch expr.(type) {
	case *nodes.IntLit, *nodes.FloatLit, *nodes.StringLit, *nodes.BoolLit, *nodes.NullLit:
		return true
	}
	return false
}

// containsReturn reports whether a function's body holds a RETURN anywhere.
func containsReturn(body nodes.Node) bool {
	found := false
	nodes.Inspect(body, func(n nodes.Node) bool {
		if _, ok := n.(*nodes.ReturnStmt); ok {
			found = true
		}
		return !found
	})
	return found
}
