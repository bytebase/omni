package ddlcorpus

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// The debug build names the check that refused a statement. MySQL's wire
// protocol carries an error's number, SQLSTATE and message and no place, and
// one number is raised at many places (sql_table.cc raises 249 errors from
// 77 numbers). A debug server traces every function it enters and leaves
// (DBUG's t flag, with F for the file), and prints each error it raises
// from my_message_sql (the "error" keyword); the stack at that print is
// where the error came from.

// debugSetting is the session's debug variable during a case's statement:
// the error prints, the parser's reductions (parser_debug, which bison
// writes to the error log), and the call trace to file.
func debugSetting(file string) string {
	return "d,error,parser_debug:t:F:O," + file
}

// A frame is a function on the stack.
type frame struct {
	fn   string
	file string
}

// A raised error is an error the trace shows raised, with its stack,
// innermost last; code is 0 for an error whose number the trace does not
// print.
type raised struct {
	code  int
	stack []frame
	set   bool // the stack entered Diagnostics_area::set_error_status: the client's error
	raise bool // set through THD::raise_condition, not copied from another diagnostics area
}

var raisedLine = regexp.MustCompile(`^error: error: (\d+)  message:`)

// readTrace reads the errors a DBUG trace shows raised: each error
// my_message_sql prints, and each time the statement's diagnostics area
// took an error, which a warning the session's strict mode turns into an
// error does without passing my_message_sql.
func readTrace(text string) []raised {
	var out []raised
	var stack []frame
	for _, line := range strings.Split(text, "\n") {
		file, rest, ok := strings.Cut(line, ": ")
		if !ok {
			continue
		}
		depth := 0
		for strings.HasPrefix(rest, "| ") {
			depth++
			rest = rest[2:]
		}
		switch {
		case strings.HasPrefix(rest, ">"):
			if depth < len(stack) {
				stack = stack[:depth]
			}
			stack = append(stack, frame{fn: rest[1:], file: strings.TrimSpace(file)})
			if setErrorStatus[rest[1:]] {
				r := raised{stack: append([]frame(nil), stack...), set: true}
				for _, f := range stack {
					r.raise = r.raise || f.fn == "THD::raise_condition"
				}
				// The number my_message_sql printed on the way to this
				// raise, if it did.
				if n := len(out); r.raise && n > 0 && !out[n-1].set && within(out[n-1].stack, r.stack) {
					r.code = out[n-1].code
				}
				out = append(out, r)
			}
		case strings.HasPrefix(rest, "<"):
			if depth < len(stack) {
				stack = stack[:depth]
			}
		default:
			if m := raisedLine.FindStringSubmatch(rest); m != nil {
				code, _ := strconv.Atoi(m[1])
				out = append(out, raised{code: code, stack: append([]frame(nil), stack...)})
			}
		}
	}
	return out
}

// setErrorStatus are the names the trace gives Diagnostics_area's
// set_error_status, which 5.7 enters as its bare name.
var setErrorStatus = map[string]bool{
	"Diagnostics_area::set_error_status": true,
	"set_error_status":                   true,
}

// machinery are the functions an error passes through on its way to the
// client, which name no check.
var machinery = map[string]bool{
	"Diagnostics_area::set_error_status": true,
	"set_error_status":                   true,
	"THD::raise_condition":               true,
	"my_message_sql":                     true,
	"my_error":                           true,
	"my_printf_error":                    true,
	"my_message":                         true,
	"my_message_local":                   true,
	"push_warning":                       true,
	"push_warning_printf":                true,
}

// within says whether a stack is the start of another: a call the other
// made from inside it.
func within(outer, inner []frame) bool {
	return len(outer) <= len(inner) && slices.Equal(outer, inner[:len(outer)])
}

// siteOf is the site of the error a statement answered: the innermost
// function that is not the error machinery, its file, and the stack above
// it, outermost first, at the last time the diagnostics area took an error,
// which is the error the client reads; or, in a trace with none, at the
// first error of the code my_message_sql printed. ok is false when the
// trace shows neither.
//
// The last time may be a copy rather than a raise: a stored function's or
// trigger's error reaches its caller's diagnostics area through
// sp_head::execute, and an error of the parse through parse_sql, each
// copying it from a diagnostics area of its own. The site is then the
// last raise of the same number, where the error came from.
func siteOf(trace []raised, code int) (fn, file string, stack []string, ok bool) {
	var at *raised
	for i := range trace {
		if trace[i].set {
			at = &trace[i]
		}
	}
	if at != nil && !at.raise {
		for i := range trace {
			if trace[i].set && trace[i].raise && trace[i].code == code {
				at = &trace[i]
			}
		}
	}
	for i := range trace {
		if at == nil && trace[i].code == code {
			at = &trace[i]
		}
	}
	if at == nil {
		return "", "", nil, false
	}
	i := len(at.stack) - 1
	for i >= 0 && machinery[at.stack[i].fn] {
		i--
	}
	if i < 0 {
		return "", "", nil, false
	}
	for _, f := range at.stack[:i+1] {
		stack = append(stack, f.fn+" ("+f.file+")")
	}
	return at.stack[i].fn, at.stack[i].file, stack, true
}

// reductions reads the grammar rules a statement's parse reduced, from
// what bison wrote to the error log:
//
//	Reducing stack by rule 2300 (line 14881):
//	   $1 = nterm ident (: )
//	   $2 = token '.' (: )
//	   $3 = nterm ident (: )
//	-> $$ = nterm table_ident (: )
//
// Each is written "table_ident: ident '.' ident", "%empty" for none.
func reductions(log string) []string {
	var out []string
	var rhs []string
	in := false
	for _, line := range strings.Split(log, "\n") {
		switch {
		case strings.HasPrefix(line, "Reducing stack by rule "):
			in, rhs = true, nil
		case in && strings.HasPrefix(line, "   $"):
			// A mid-rule action is a symbol of its own ($@12, @3) to
			// bison, and no symbol of the grammar as written.
			if sym := symbolOf(line[strings.Index(line, "=")+2:]); !midRule(sym) {
				rhs = append(rhs, sym)
			}
		case in && strings.HasPrefix(line, "-> $$ = "):
			in = false
			lhs := symbolOf(strings.TrimPrefix(line, "-> $$ = "))
			if midRule(lhs) {
				continue
			}
			if len(rhs) == 0 {
				rhs = []string{"%empty"}
			}
			out = append(out, lhs+": "+strings.Join(rhs, " "))
		}
	}
	return out
}

// midRule says whether a symbol is the one bison makes of a mid-rule
// action.
func midRule(sym string) bool {
	return strings.HasPrefix(sym, "$@") || strings.HasPrefix(sym, "@")
}

// symbolOf reads "nterm ident (: )" or "token '.' (: )" as the symbol.
func symbolOf(s string) string {
	s = strings.TrimPrefix(strings.TrimPrefix(s, "nterm "), "token ")
	if i := strings.LastIndex(s, " ("); i >= 0 {
		s = s[:i]
	}
	return s
}
