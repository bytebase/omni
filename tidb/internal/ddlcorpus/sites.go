package ddlcorpus

import (
	"regexp"
	"strconv"
	"strings"
)

// A logged error is one the server's log holds: a statement's, or a DDL
// job's, with the Go stack it was made on.
type loggedError struct {
	job    bool
	text   string  // "[ddl:1060]Duplicate column name 'b'"
	frames []frame // innermost first; none for an error made with no stack
}

// A frame is one of a Go stack.
type frame struct {
	fn   string // the function, less TiDB's module path: "ddl.checkAddColumn"
	file string // its file, less the source tree's path: "ddl/add_column.go"
	line int
}

func (f frame) String() string { return f.fn + " (" + f.file + ":" + strconv.Itoa(f.line) + ")" }

// loggedErrors reads the errors in lines of a log written with
// enable-error-stack, as
//
//	[2026/12/25 ...] [INFO] [conn.go:1180] ["command dispatched failed"] [conn=2097154] ... [err="[ddl:1060]...\n<stack>"]
//	[2026/12/25 ...] [WARN] [ddl_worker.go:1056] ["run DDL job error"] ... [error="[ddl:8200]..."] [errorVerbose="[ddl:8200]...\n<stack>"]
//
// conn is the connection whose statement failed. A job's line names a
// connection from 7.5.8 on; before, every job's line is the statement's, since
// a server runs one session at a time. 6.5's messages of a job begin "[ddl] ".
func loggedErrors(log string, conn int64) []loggedError {
	id := "[conn=" + strconv.FormatInt(conn, 10) + "]"
	var out []loggedError
	for _, line := range strings.Split(log, "\n") {
		ofConn := strings.Contains(line, id) || !strings.Contains(line, "[conn=")
		switch {
		case strings.Contains(line, `["command dispatched failed"]`) && strings.Contains(line, id):
			if v, ok := field(line, "err"); ok {
				out = append(out, readError(v, false))
			}
		case ofConn && (strings.Contains(line, `run DDL job error"]`) || strings.Contains(line, `DDL job is cancelled normally"]`)):
			v, ok := field(line, "errorVerbose")
			if !ok {
				if v, ok = field(line, "error"); !ok {
					continue
				}
			}
			out = append(out, readError(v, true))
		}
	}
	return out
}

// field is the value of a field of a log line: name=value, or
// name="value" with the quotes and backslashes in it escaped.
func field(line, name string) (string, bool) {
	_, rest, ok := strings.Cut(line, " ["+name+"=")
	if !ok {
		return "", false
	}
	if !strings.HasPrefix(rest, `"`) {
		v, _, ok := strings.Cut(rest, "]")
		return v, ok
	}
	for i := 1; i < len(rest); i++ {
		switch rest[i] {
		case '\\':
			i++
		case '"':
			if v, err := strconv.Unquote(rest[:i+1]); err == nil {
				return v, true
			}
			return rest[1:i], true
		}
	}
	return "", false
}

var sourceTree = regexp.MustCompile(`^.*/tidb/(?:pkg/)?`)

// readError reads an error as %+v writes it: its text, then a function and
// the file and line of its call for each frame. A text that wraps another
// error's holds several stacks, of which the first is the innermost error's.
func readError(v string, job bool) loggedError {
	// The log escapes what a stack within a message holds a second time.
	v = strings.NewReplacer(`\n`, "\n", `\t`, "\t").Replace(v)
	lines := strings.Split(v, "\n")
	e := loggedError{job: job, text: lines[0]}
	for i := 0; i+1 < len(lines); i++ {
		at, ok := strings.CutPrefix(lines[i+1], "\t")
		if !ok {
			if len(e.frames) > 0 && i > 0 && !strings.HasPrefix(lines[i], "\t") {
				break // the end of the first stack
			}
			continue
		}
		fn := strings.TrimSpace(lines[i])
		i++
		if strings.HasPrefix(fn, "github.com/pingcap/errors.") {
			continue
		}
		j := strings.LastIndex(at, ":")
		if j < 0 {
			continue
		}
		n, _ := strconv.Atoi(at[j+1:])
		file := sourceTree.ReplaceAllString(at[:j], "")
		if _, mod, ok := strings.Cut(file, "/pkg/mod/"); ok {
			file = mod
		}
		fn = strings.TrimPrefix(strings.TrimPrefix(fn, "github.com/pingcap/tidb/"), "pkg/")
		e.frames = append(e.frames, frame{fn: fn, file: file, line: n})
	}
	return e
}

// code is an error's number: 1060 of "[ddl:1060]Duplicate column name 'b'".
func (e loggedError) code() string {
	if m := errorNumber.FindStringSubmatch(e.text); m != nil {
		return m[1]
	}
	return ""
}

var errorNumber = regexp.MustCompile(`^\[[a-zA-Z_]*:([0-9]+)\]`)

// waiters are the functions a session waits for its DDL job in: the stack of
// a statement whose job failed names them and not the check that refused.
var waiters = regexp.MustCompile(`^ddl\.\([^)]*\)\.(?:DoDDLJob|DoDDLJobWrapper|doDDLJob2?)$`)

// siteOf is where an error the client got was raised, given the errors its
// statement logged: the innermost frame of its job's error, else of its own,
// and the whole stack, outermost first. ok is false when no stack names it.
func siteOf(errs []loggedError, code string) (at frame, stack []string, ok bool) {
	var found *loggedError
	for i := range errs {
		// A job's error that reaches the client keeps its number, unless it
		// has none (1105).
		if e := &errs[i]; e.job && len(e.frames) > 0 && (e.code() == code || e.code() == "" && code == "1105") {
			found = e
			break
		}
	}
	if found == nil {
		for i := range errs {
			if e := &errs[i]; !e.job && len(e.frames) > 0 && !waiters.MatchString(e.frames[0].fn) {
				found = e
			}
		}
	}
	if found == nil {
		return frame{}, nil, false
	}
	for i := len(found.frames) - 1; i >= 0; i-- {
		stack = append(stack, found.frames[i].String())
	}
	return found.frames[0], stack, true
}
