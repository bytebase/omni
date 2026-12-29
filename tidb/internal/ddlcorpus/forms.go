package ddlcorpus

import (
	"archive/tar"
	"bufio"
	"compress/gzip"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/bytebase/omni/enginetest/ddlcorpus"
	"github.com/bytebase/omni/enginetest/grammar"
)

// A formReader reads the grammar forms a statement takes, with no server: a
// program of its own, built from the release's parser, parses the statement
// and prints the rules it reduces (formreader.go.txt).
type formReader struct {
	dir string
	cmd *exec.Cmd
	in  io.WriteCloser
	out *bufio.Reader
	// forms are the grammar's alternatives, by the numbers the generated
	// parser gives them.
	forms map[int]string

	mu sync.Mutex
}

// readerSource is the program; its name keeps it out of this package.
//
//go:embed formreader.go.txt
var readerSource string

// exported is a file added to the parser's package, which keeps what the
// program needs to itself.
const exported = `package parser

// OmniDebug sets how much the generated parser prints: 2 prints each rule it
// reduces.
func OmniDebug(n int) { yyDebug = n }

// OmniRules calls fn with each rule of the generated parser: its number, the
// name of what it makes, and how many symbols it is made of.
func OmniRules(fn func(n int, name string, symbols int)) {
	for i, r := range yyReductions {
		fn(i, yySymNames[r.xsym], r.components)
	}
}
`

// newFormReader builds the program from a release's source tarball, which
// holds the parser's module at module, and starts it.
func newFormReader(ctx context.Context, tarball, module string) (r *formReader, err error) {
	dir, err := os.MkdirTemp("", "omni-tidb-forms-")
	if err != nil {
		return nil, err
	}
	r = &formReader{dir: dir}
	// A return of nil clears r before the deferred call runs.
	made := r
	defer func() {
		if err != nil {
			made.Close()
			r = nil
		}
	}()
	src := filepath.Join(dir, "parser")
	if err := extract(tarball, module, src); err != nil {
		return nil, fmt.Errorf("%s: %w", tarball, err)
	}
	if err := os.WriteFile(filepath.Join(src, "omni.go"), []byte(exported), 0o644); err != nil {
		return nil, err
	}
	mod, err := os.ReadFile(filepath.Join(src, "go.mod"))
	if err != nil {
		return nil, err
	}
	m := modulePath.FindSubmatch(mod)
	if m == nil {
		return nil, fmt.Errorf("%s: its parser's go.mod names no module", tarball)
	}
	path := string(m[1])
	// The program is a package of the parser's own module, whose go.mod and
	// go.sum pin all it needs.
	prog := filepath.Join(src, "omniforms")
	if err := os.MkdirAll(prog, 0o755); err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(prog, "main.go"), []byte(strings.ReplaceAll(readerSource, "PARSER", path)), 0o644); err != nil {
		return nil, err
	}
	bin := filepath.Join(dir, "omniforms")
	// -trimpath lets the next reader, in another directory, find the build in
	// Go's cache.
	build := exec.CommandContext(ctx, filepath.Join(runtime.GOROOT(), "bin", "go"), "build", "-trimpath", "-o", bin, "./omniforms")
	build.Dir = src
	build.Env = append(os.Environ(), "GOFLAGS=-mod=mod", "GOWORK=off")
	if out, err := build.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("build a program with the parser of %s: %w\n%s", tarball, err, out)
	}
	r.cmd = exec.CommandContext(ctx, bin)
	r.cmd.Stderr = os.Stderr
	if r.in, err = r.cmd.StdinPipe(); err != nil {
		return nil, err
	}
	out, err := r.cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	r.out = bufio.NewReader(out)
	if err := r.cmd.Start(); err != nil {
		return nil, err
	}
	y, err := os.ReadFile(filepath.Join(src, "parser.y"))
	if err != nil {
		return nil, err
	}
	rules, err := r.lines()
	if err != nil {
		return nil, err
	}
	r.forms, err = numberForms(string(y), rules)
	return r, err
}

var modulePath = regexp.MustCompile(`(?m)^module\s+(\S+)`)

// Close stops the program and removes it.
func (r *formReader) Close() {
	if r.cmd != nil && r.cmd.Process != nil {
		_ = r.in.Close()
		_ = r.cmd.Wait()
	}
	_ = os.RemoveAll(r.dir)
}

// endOfAnswer is the line the program ends each of its answers with.
const endOfAnswer = "== end"

// lines reads one answer of the program.
func (r *formReader) lines() ([]string, error) {
	var out []string
	for {
		line, err := r.out.ReadString('\n')
		if err != nil {
			return nil, fmt.Errorf("the program that reads forms: %w", err)
		}
		line = strings.TrimSuffix(line, "\n")
		if line == endOfAnswer {
			return out, nil
		}
		out = append(out, line)
	}
}

// numberForms gives each alternative of a grammar the number the generated
// parser prints: rules are the parser's, "<number> <symbols> <name>" each. The
// generator numbers a rule's alternatives in the order the grammar writes
// them, so the k-th number of a name is the k-th alternative; that a rule has
// as many alternatives as numbers, and each as many symbols, is checked.
func numberForms(y string, rules []string) (map[int]string, error) {
	g, err := grammar.ReadBisonRules(y)
	if err != nil {
		return nil, err
	}
	type rule struct{ number, symbols int }
	byName := map[string][]rule{}
	for _, l := range rules {
		f := strings.SplitN(l, " ", 3)
		if len(f) != 3 {
			return nil, fmt.Errorf("the generated parser's rule %q", l)
		}
		n, err1 := strconv.Atoi(f[0])
		symbols, err2 := strconv.Atoi(f[1])
		if err := errors.Join(err1, err2); err != nil {
			return nil, err
		}
		if n > 0 { // 0 accepts the whole
			byName[f[2]] = append(byName[f[2]], rule{n, symbols})
		}
	}
	out := map[int]string{}
	var problems []string
	for _, name := range sortedKeys(byName) {
		numbers := byName[name]
		slices.SortFunc(numbers, func(a, b rule) int { return a.number - b.number })
		forms, _ := g.Forms(name)
		if len(forms) != len(numbers) {
			problems = append(problems, fmt.Sprintf("%s has %d alternatives in parser.y and %d in the generated parser", name, len(forms), len(numbers)))
			continue
		}
		for i, f := range forms {
			if len(f.Symbols) != numbers[i].symbols {
				problems = append(problems, fmt.Sprintf("%s: rule %d has %d symbols in the generated parser", f, numbers[i].number, numbers[i].symbols))
			}
			out[numbers[i].number] = f.String()
		}
	}
	if len(problems) > 0 {
		return nil, fmt.Errorf("parser.y and the generated parser do not agree:\n%s", strings.Join(problems, "\n"))
	}
	return out, nil
}

var reduction = regexp.MustCompile(`^reduce using rule ([0-9]+) \(`)

// Forms parses a case's statement under the sql_mode its setup sets, and
// returns the forms it takes (ddlcorpus.FormReader). A statement the grammar
// refuses has the forms reduced before the error.
func (r *formReader) Forms(_ context.Context, g ddlcorpus.Generated) ([]string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	req := struct {
		SQL  string
		Mode *string // nil for the server's default
	}{SQL: g.Statement}
	for _, s := range g.Setup {
		for _, m := range setsMode.FindAllStringSubmatch(s, -1) {
			req.Mode = &m[1]
		}
	}
	b, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	if _, err := r.in.Write(append(b, '\n')); err != nil {
		return nil, err
	}
	lines, err := r.lines()
	if err != nil {
		return nil, err
	}
	var out []string
	for _, l := range lines {
		m := reduction.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		n, _ := strconv.Atoi(m[1])
		if form, ok := r.forms[n]; ok && !slices.Contains(out, form) {
			out = append(out, form)
		}
	}
	slices.Sort(out)
	return out, nil
}

// setsMode finds a SET of the session's sql_mode to a string.
var setsMode = regexp.MustCompile(`(?i)\bSET\s+(?:SESSION\s+|@@(?:SESSION\.)?)?sql_mode\s*=\s*'([^']*)'`)

// extract writes the files under dir in a source tarball's one directory to
// a new directory at to.
func extract(tarball, dir, to string) error {
	f, err := os.Open(tarball)
	if err != nil {
		return err
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	prefix := dir + "/"
	if dir == "" {
		prefix = ""
	}
	found := false
	for t := tar.NewReader(z); ; {
		h, err := t.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return err
		}
		_, name, _ := strings.Cut(h.Name, "/")
		rel, ok := strings.CutPrefix(name, prefix)
		if !ok || h.Typeflag != tar.TypeReg {
			continue
		}
		if !filepath.IsLocal(rel) {
			return fmt.Errorf("%s is outside the directory it is extracted to", h.Name)
		}
		found = true
		path := filepath.Join(to, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		w, err := os.Create(path)
		if err != nil {
			return err
		}
		if _, err := io.Copy(w, t); err != nil {
			w.Close()
			return err
		}
		if err := w.Close(); err != nil {
			return err
		}
	}
	if !found {
		return fmt.Errorf("it holds no %s", dir)
	}
	return nil
}
