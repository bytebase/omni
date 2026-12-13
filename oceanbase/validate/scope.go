package validate

import (
	"strings"
	"unicode/utf8"

	nodes "github.com/bytebase/omni/oceanbase/ast"
)

// valScope is one ObPLBlockNS, the names a block of a stored program declares. Variables,
// cursors, conditions and labels are each a namespace of their own.
type valScope struct {
	parent *valScope
	// handler is set on the scope of a handler's statement, past which no label is looked
	// up: a handler can't leave or iterate a block or loop around it.
	handler    bool
	isFunction bool
	vars       map[string]bool // the parameters in the program's scope, lowercased
	readsVars  bool            // a DECLARE's DEFAULT may read a variable
	cursors    map[string]bool // lowercased
	conditions []*nodes.DeclareConditionStmt
	// handled holds the condition values the block's handlers take.
	handled map[nodes.HandlerCondValue]bool
	labels  []*label
}

// label is the label of a block or a loop. It stays in the scope around the statement
// after its end: LEAVE still finds it there, and another statement may reuse the name.
type label struct {
	name  string
	loop  bool
	ended bool
}

func newScope(parent *valScope, handler bool) *valScope {
	s := &valScope{
		parent:  parent,
		handler: handler,
		vars:    map[string]bool{},
		cursors: map[string]bool{},
		handled: map[nodes.HandlerCondValue]bool{},
	}
	if parent != nil {
		s.isFunction = parent.isFunction
	}
	return s
}

// hasVar reports whether a name resolves to a parameter or a local variable.
func (s *valScope) hasVar(name string) bool {
	for ; s != nil; s = s.parent {
		if mayHold(s.vars, name) {
			return true
		}
	}
	return false
}

// declares reports whether a parameter or a local variable is declared under the name
// itself, which hasVar may only guess at.
func (s *valScope) declares(name string) bool {
	for ; s != nil; s = s.parent {
		if s.vars[lower(name)] {
			return true
		}
	}
	return false
}

// hasCursorVar reports whether a name resolves to a cursor, which OceanBase keeps among the
// variables.
func (s *valScope) hasCursorVar(name string) bool {
	for ; s != nil; s = s.parent {
		if mayHold(s.cursors, name) {
			return true
		}
	}
	return false
}

// mayHold reports whether names holds the name. OceanBase looks a variable up under a
// collation that folds accents, so with é declared, SET e is accepted. A name past ASCII is
// taken to match any other, so that what is refused here is refused there.
func mayHold(names map[string]bool, name string) bool {
	if names[lower(name)] {
		return true
	}
	for declared := range names {
		if !isASCII(name) || !isASCII(declared) {
			return true
		}
	}
	return false
}

func (s *valScope) hasCursor(name string) bool {
	for ; s != nil; s = s.parent {
		if s.cursors[lower(name)] {
			return true
		}
	}
	return false
}

// findCondition returns the condition a handler names, the last of those in the innermost
// block that match without case, or nil.
func (s *valScope) findCondition(name string) *nodes.DeclareConditionStmt {
	for ; s != nil; s = s.parent {
		for i := len(s.conditions) - 1; i >= 0; i-- {
			if lower(s.conditions[i].Name) == lower(name) {
				return s.conditions[i]
			}
		}
	}
	return nil
}

// hasLabel reports whether LEAVE finds the label, or ITERATE, which takes a loop's only.
// Each scope answers with its first label of the name, ignoring case, so a block's hides
// a later loop's from ITERATE.
func (s *valScope) hasLabel(name string, iterate bool) bool {
	for ; s != nil; s = s.parent {
		for _, l := range s.labels {
			if lower(l.name) == lower(name) {
				if !iterate || l.loop {
					return true
				}
				break
			}
		}
		if s.handler {
			return false
		}
	}
	return false
}

// redefinesLabel reports whether a block or loop inside which s stands has the label.
// Unlike LEAVE, OceanBase compares it with case here.
func (s *valScope) redefinesLabel(name string) bool {
	for ; s != nil; s = s.parent {
		for _, l := range s.labels {
			if l.name == name && !l.ended {
				return true
			}
		}
		if s.handler {
			return false
		}
	}
	return false
}

// lower folds a name as OceanBase's ObString::case_compare does: ASCII letters alone.
func lower(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'A' && r <= 'Z' {
			return r + 'a' - 'A'
		}
		return r
	}, s)
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}
