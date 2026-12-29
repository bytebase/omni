package ddlcorpus

import (
	"bufio"
	"context"
	"embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/bytebase/omni/enginetest"
	"github.com/bytebase/omni/mariadb/internal/testcontainer"
)

// MariaDB's images hold a release build, which says neither where it raised
// an error nor how it read a statement. gdb does, attached to that same
// build: it stops where the diagnostics area takes an error (gdb/sites.py)
// and where the parser reduces by a rule (gdb/forms.py), writes what it finds
// and lets the server go on.

//go:embed gdb/*.py
var gdbScripts embed.FS

// scriptFiles are the scripts by their paths in a container.
func scriptFiles() map[string]string {
	out := map[string]string{}
	entries, err := gdbScripts.ReadDir("gdb")
	if err != nil {
		panic(err)
	}
	for _, e := range entries {
		b, err := gdbScripts.ReadFile("gdb/" + e.Name())
		if err != nil {
			panic(err)
		}
		out["/omni/"+e.Name()] = string(b)
	}
	return out
}

// awaitReady waits for a script's gdb.ready in dir; ended has gdb's end, if
// it comes first.
func awaitReady(ctx context.Context, dir, log string, ended <-chan error) error {
	deadline := time.After(90 * time.Second)
	for {
		if _, err := os.Stat(filepath.Join(dir, "gdb.ready")); err == nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case err := <-ended:
			b, _ := os.ReadFile(filepath.Join(dir, log))
			return fmt.Errorf("gdb ended before it was ready: %v\n%s", err, b)
		case <-deadline:
			b, _ := os.ReadFile(filepath.Join(dir, log))
			return fmt.Errorf("gdb is not ready:\n%s", b)
		case <-time.After(20 * time.Millisecond):
		}
	}
}

// A tracer is gdb attached to a server, running one script.
type tracer struct {
	srv    *testcontainer.Fresh
	script string
	ended  chan error
}

// attach runs a script in gdb, attached to srv.
func attach(ctx context.Context, srv *testcontainer.Fresh, script string) (*tracer, error) {
	t := &tracer{srv: srv, script: script, ended: make(chan error, 1)}
	if err := os.Remove(filepath.Join(srv.LogDir, "gdb.ready")); err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	log := "gdb-" + script + ".log"
	go func() {
		_, err := srv.Exec(context.WithoutCancel(ctx), "sh", "-c",
			"exec gdb -nx -q -batch -iex 'set debug-file-directory /nowhere' -p 1 -x /omni/"+script+".py >/trace/"+log+" 2>&1")
		t.ended <- err
	}()
	return t, awaitReady(ctx, srv.LogDir, log, t.ended)
}

// detach has gdb take its breakpoints out and leave the server running. The
// script leaves at the next statement the server parses once /trace/stop is
// there, which parse makes it do: the server keeps the signal an interrupt
// would stop it with blocked.
func (t *tracer) detach(parse func() error) error {
	stop := filepath.Join(t.srv.LogDir, "stop")
	if err := os.WriteFile(stop, nil, 0o644); err != nil {
		return err
	}
	if err := parse(); err != nil {
		return err
	}
	select {
	case err := <-t.ended:
		return errors.Join(err, os.Remove(stop))
	case <-time.After(30 * time.Second):
		return fmt.Errorf("gdb does not leave the server after %s.py", t.script)
	}
}

// A frame is a function on a stack, with the file it is written in.
type frame struct {
	fn, file string
	line     int // where it stands, for the innermost at an address; else 0
}

// A raised error is one a diagnostics area took, or one kept back, which is
// raised again later: its number, and the addresses of the stack, innermost
// first.
type raised struct {
	code int
	kept bool
	pcs  []uint64
}

// parseRaised reads what sites.py wrote.
func parseRaised(text string) ([]raised, error) {
	var out []raised
	for _, line := range strings.Split(strings.TrimSuffix(text, "\n"), "\n") {
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		number, kept := strings.CutPrefix(f[0], "-")
		code, err := strconv.Atoi(number)
		if err != nil {
			return nil, fmt.Errorf("sites.py wrote %q", line)
		}
		r := raised{code: code, kept: kept}
		for _, x := range f[1:] {
			// An address below the binary's is a library's, and names nothing.
			pc, err := strconv.ParseUint(x, 16, 64)
			if err != nil {
				pc = 0
			}
			r.pcs = append(r.pcs, pc)
		}
		out = append(out, r)
	}
	return out, nil
}

// machinery are the functions an error passes through on its way to the
// client, which name no check.
var machinery = map[string]bool{
	"Diagnostics_area::set_error_status":        true,
	"Postponed_error_handler::handle_condition": true,
	"THD::handle_condition":                     true,
	"THD::raise_condition":                      true,
	"THD::raise_error":                          true,
	"THD::raise_error_printf":                   true,
	"my_message_sql":                            true,
	"my_error":                                  true,
	"my_printf_error":                           true,
	"my_printv_error":                           true,
	"my_message":                                true,
	"THD::parse_error":                          true,
	"MYSQLerror":                                true,
	"ORAerror":                                  true,
	"push_warning":                              true,
	"push_warning_printf":                       true,
}

// siteOf is the site of the error a statement answered: the innermost
// function that is not the error machinery, its file and line, and the stack
// above it, outermost first, at the last time a diagnostics area took an
// error, which is the error the client reads.
//
// The last time may be a copy rather than a raise: a stored function's or a
// trigger's error reaches its caller's diagnostics area from one of its own,
// and RENAME TABLE raises an error it kept back again
// (Postponed_error_handler::emit_errors). The site is then the last raise of
// the same number.
func siteOf(all []raised, code int, name func([]uint64) ([]frame, error)) (site frame, stack []string, err error) {
	var stacks [][]frame
	for _, r := range all {
		fs, err := name(r.pcs)
		if err != nil {
			return frame{}, nil, err
		}
		stacks = append(stacks, fs)
	}
	raises := func(fs []frame) bool {
		raised := false
		for _, f := range fs {
			switch f.fn {
			case "Postponed_error_handler::emit_errors":
				return false
			case "THD::raise_condition":
				raised = true
			}
		}
		return raised
	}
	at := len(stacks) - 1
	for at >= 0 && all[at].kept {
		at-- // no answer: the statement dropped it
	}
	if at >= 0 && !raises(stacks[at]) {
		for i := at - 1; i >= 0; i-- {
			if raises(stacks[i]) && all[i].code == code {
				at = i
				break
			}
		}
	}
	if at < 0 {
		return frame{}, nil, nil
	}
	fs := stacks[at]
	for len(fs) > 0 && machinery[fs[0].fn] {
		fs = fs[1:]
	}
	if len(fs) == 0 {
		return frame{}, nil, nil
	}
	for i := len(fs) - 1; i >= 0; i-- {
		if stack == nil && fs[i].fn != "dispatch_command" {
			continue // what runs a connection
		}
		stack = append(stack, fs[i].fn+" ("+fs[i].file+")")
	}
	return fs[0], stack, nil
}

// A symbolizer names the server's addresses, for every server of a
// recording: gdb with the symbols and no process (gdb/symbols.py), in a
// container of its own.
type symbolizer struct {
	mu    sync.Mutex
	srv   *testcontainer.Fresh
	ask   *os.File
	names *bufio.Reader
	known map[uint64]*address
	next  int
}

// An address is what the symbols say of one: the functions it is in,
// innermost first, the inlined ones among them, and the function the call
// that ends there calls, if the instruction names it.
type address struct {
	in    []frame
	calls frame
}

func startSymbolizer(ctx context.Context, pin enginetest.Pin, o testcontainer.FreshOptions) (*symbolizer, error) {
	if err := os.MkdirAll(o.LogDir, 0o777); err != nil {
		return nil, err
	}
	ask, err := os.Create(filepath.Join(o.LogDir, "ask.txt"))
	if err != nil {
		return nil, err
	}
	srv, err := testcontainer.StartSymbols(ctx, pin, o, "gdb", "-nx", "-q", "-batch", "-iex", "set debuginfod enabled off", "-x", "/omni/symbols.py")
	if err != nil {
		return nil, err
	}
	s := &symbolizer{srv: srv, ask: ask, known: map[uint64]*address{}}
	if err := awaitReady(ctx, o.LogDir, "", nil); err != nil {
		srv.Terminate()
		return nil, err
	}
	f, err := os.Open(filepath.Join(o.LogDir, "names.txt"))
	if err != nil {
		srv.Terminate()
		return nil, err
	}
	s.names = bufio.NewReader(f)
	return s, nil
}

// name are the frames of a stack's addresses, innermost first, the inlined
// functions among them. An address nothing names gives no frame.
func (s *symbolizer) name(pcs []uint64) ([]frame, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	asked := map[string]uint64{}
	var b strings.Builder
	for _, pc := range pcs {
		if _, ok := s.known[pc]; ok || pc == 0 {
			continue
		}
		s.next++
		s.known[pc] = &address{}
		asked[strconv.Itoa(s.next)] = pc
		fmt.Fprintf(&b, "%d %x\n", s.next, pc)
	}
	if _, err := s.ask.WriteString(b.String()); err != nil {
		return nil, err
	}
	line, idle := "", time.Now()
	for len(asked) > 0 {
		part, err := s.names.ReadString('\n')
		line += part
		if err != nil {
			if time.Since(idle) > 2*time.Minute {
				return nil, fmt.Errorf("the symbols name nothing for %d addresses", len(asked))
			}
			time.Sleep(time.Millisecond)
			continue
		}
		idle = time.Now()
		f := strings.Split(strings.TrimSuffix(line, "\n"), "\t")
		line = ""
		a := s.known[asked[f[0]]]
		switch len(f) {
		case 4:
			n, _ := strconv.Atoi(f[3])
			a.in = append(a.in, frame{fn: bareName(f[1]), file: sourceFile(f[2]), line: n})
		case 3:
			a.calls = frame{fn: bareName(f[1]), file: sourceFile(f[2])}
		default:
			delete(asked, f[0])
		}
	}
	var stack []*address
	for _, pc := range pcs {
		if a := s.known[pc]; a != nil {
			stack = append(stack, a)
		} else {
			stack = append(stack, &address{})
		}
	}
	return framesOf(stack), nil
}

// framesOf are the frames of a stack, innermost first. Where an address
// calls another function than the one on the stack below it, that function
// jumped to the one there as its last act, which took it off the stack: it is
// put back.
func framesOf(stack []*address) []frame {
	var out []frame
	for i, a := range stack {
		if i > 0 && a.calls.fn != "" {
			if in := stack[i-1].in; len(in) > 0 && in[len(in)-1].fn != a.calls.fn {
				out = append(out, a.calls)
			}
		}
		out = append(out, a.in...)
	}
	return out
}

// bareName is a function's name less its parameters, which a release's
// symbols may give it: "ha_innobase::create(char const*, TABLE*)".
func bareName(s string) string {
	depth := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '<':
			depth++
		case '>':
			depth--
		case '(':
			if depth > 0 || strings.HasSuffix(s[:i], "operator") {
				continue
			}
			if strings.HasPrefix(s[i:], "(anonymous namespace)") {
				i += len("(anonymous namespace)") - 1
				continue
			}
			return s[:i]
		}
	}
	return s
}

var (
	// buildRoot is what a release's symbols write before a source file's path
	// in the tree: "./", or "/usr/src/mariadb-1:11.8.10+maria~ubu2404/".
	buildRoot = regexp.MustCompile(`^(?:\./|/usr/src/[^/]+/)`)
	// parserFile is what bison makes of sql_yacc.yy for one of its two
	// grammars.
	parserFile = regexp.MustCompile(`^(?:builddir/)?sql/yy_(?:mariadb|oracle)\.(?:cc|hh)$`)
)

// sourceFile is a source file's path in the release's tree.
func sourceFile(path string) string {
	path = buildRoot.ReplaceAllString(path, "")
	if parserFile.MatchString(path) {
		return "sql/sql_yacc.yy"
	}
	return path
}

// readForms reads the forms of the statement a PREPARE parsed, from what
// forms.py wrote: the PREPARE's own parse comes first, then the
// statement's, then those of the views and routines that opening its tables
// reads.
func (s *server) readForms(text string) ([]string, error) {
	parses := strings.Split(text, "PARSE ")
	if len(parses) < 3 {
		return nil, fmt.Errorf("gdb saw %d parses, want at least 2", len(parses)-1)
	}
	lines := strings.Split(strings.TrimSuffix(parses[2], "\n"), "\n")
	parser := lines[0]
	rules := s.engine.rules[parser]
	if rules == nil {
		return nil, fmt.Errorf("gdb saw a parse by %q", parser)
	}
	if !s.checked[parser] {
		b, err := os.ReadFile(filepath.Join(s.srv.LogDir, "lengths-"+parser+".txt"))
		if err != nil {
			return nil, err
		}
		var lengths []int
		for _, f := range strings.Fields(string(b)) {
			n, err := strconv.Atoi(f)
			if err != nil {
				return nil, err
			}
			lengths = append(lengths, n)
		}
		if err := checkLengths(rules, lengths); err != nil {
			return nil, fmt.Errorf("%s: %w", parser, err)
		}
		s.checked[parser] = true
	}
	var out []string
	for _, l := range lines[1:] {
		n, err := strconv.Atoi(l)
		if err != nil || n < 2 || n-2 >= len(rules) {
			return nil, fmt.Errorf("%s reduces by rule %q", parser, l)
		}
		if f := rules[n-2].form; f != "" {
			out = append(out, f)
		}
	}
	return dedupe(out), nil
}
