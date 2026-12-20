package pgsource

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// A Guard says that some code of a function runs only under a condition,
// and how an operation meets it (design §3.5). The call graph does not see
// conditions, so without guards an operation reaches whatever any path
// reaches: every ALTER TABLE subcommand reaches the table rewrite, though
// only a few ask for one.
//
// The guarded code is the body of each if statement whose condition is the
// guard's or begins with it, or one call, named by its callee. Setter must
// make the whole condition true, every disjunct of it: the guard
// "tab->newvals != NIL ||" names a condition that a rewrite meets too. An operation meets the guard when code its
// walk runs matches Setter, the assignment that makes the condition true;
// an empty Setter is met by none, for code whose condition no statement can
// meet (a toast index's fixed arguments). A Setter "node:" and node names
// joined by | is met by the operations of those statement nodes instead:
// the condition tests which statement the shared code is running for
// (IsA(stmt, AlterObjectSchemaStmt)), or a field only those statements'
// grammar sets (a CreateStmt's partbound, which DefineSequence's own
// CreateStmt never holds). "node:!" and node names is met by the operations
// of every other node: the guarded code checks what those statements
// build themselves with fixed values (DefineSequence's three columns). The walk skips the guarded code of
// an operation that does not meet the guard, and walks again when it meets
// one, until nothing changes.
type Guard struct {
	ID        string
	Function  string
	Condition string // the if statement's condition, as written; or ""
	Call      string // the callee of the guarded call; or ""
	Setter    string // a regular expression over code, "node:" and a statement node, or "" for none
	// Observable names how an answer shows the condition met, so that the
	// recording can check the guard: "rewritten" for a relation whose
	// relfilenode changed. "" when no answer shows it.
	Observable string
	// Releases are the major releases whose code the guard reads: "" for
	// every release, "15+" from 15 on, "12-14", or one release ("16").
	// A release outside them has no such code to guard (SET LOGGED on a
	// sequence came in 15).
	Releases string
	Note     string

	from, to int // Releases' bounds, 0 for none
	setter   *regexp.Regexp
	nodes    []string // the statement nodes of a "node:" setter, as T_<node>
	notNodes bool     // a "node:!" setter: met by every other statement node
}

// meetsByNode reports whether an operation meets a guard by its statement
// node.
func (g Guard) meetsByNode(op *Operation) bool {
	for _, n := range g.nodes {
		if op.Node == n {
			return !g.notNodes
		}
	}
	return g.notNodes
}

// ReadGuards reads pg/testdata/ddl/guards.tsv.
func ReadGuards(path string) ([]Guard, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var out []Guard
	ids := map[string]bool{}
	for i, line := range strings.Split(string(b), "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		c := strings.Split(line, "\t")
		if len(c) != 8 {
			return nil, fmt.Errorf("%s:%d: want 8 cells, got %d", path, i+1, len(c))
		}
		g := Guard{ID: c[0], Function: c[1], Condition: c[2], Call: c[3], Setter: c[4], Observable: c[5], Releases: c[6], Note: c[7]}
		if g.from, g.to, err = releaseRange(g.Releases); err != nil {
			return nil, fmt.Errorf("%s:%d: %w", path, i+1, err)
		}
		if (g.Condition == "") == (g.Call == "") {
			return nil, fmt.Errorf("%s:%d: a guard names a condition or a call, not both or neither", path, i+1)
		}
		if ids[g.ID] {
			return nil, fmt.Errorf("%s:%d: guard %s again", path, i+1, g.ID)
		}
		ids[g.ID] = true
		if nodes, ok := strings.CutPrefix(g.Setter, "node:"); ok {
			nodes, g.notNodes = strings.CutPrefix(nodes, "!")
			for _, n := range strings.Split(nodes, "|") {
				g.nodes = append(g.nodes, "T_"+n)
			}
		} else if g.Setter != "" {
			if g.setter, err = regexp.Compile(g.Setter); err != nil {
				return nil, fmt.Errorf("%s:%d: %w", path, i+1, err)
			}
		}
		out = append(out, g)
	}
	return out, nil
}

// releaseRange reads "", "N", "N+" or "N-M".
func releaseRange(s string) (from, to int, err error) {
	if s == "" {
		return 0, 0, nil
	}
	lo, hi, dash := strings.Cut(s, "-")
	if !dash {
		lo = strings.TrimSuffix(s, "+")
	}
	if from, err = strconv.Atoi(lo); err != nil {
		return 0, 0, fmt.Errorf("releases %q: want N, N+ or N-M", s)
	}
	switch {
	case dash:
		if to, err = strconv.Atoi(hi); err != nil || to < from {
			return 0, 0, fmt.Errorf("releases %q: want N, N+ or N-M", s)
		}
	case !strings.HasSuffix(s, "+"):
		to = from
	}
	return from, to, nil
}

// in reports whether the guard reads a major release's code.
func (g Guard) in(major int) bool {
	return (g.from == 0 || major >= g.from) && (g.to == 0 || major <= g.to)
}

var configureVersionRE = regexp.MustCompile(`(?m)^PACKAGE_VERSION='(\d+)\.`)

// treeMajor reads the major release of the tree at root from its configure
// script, which every release ships.
func treeMajor(root string) (int, error) {
	b, err := os.ReadFile(filepath.Join(root, "configure"))
	if err != nil {
		return 0, err
	}
	m := configureVersionRE.FindSubmatch(b)
	if m == nil {
		return 0, fmt.Errorf("%s/configure names no PACKAGE_VERSION", root)
	}
	return strconv.Atoi(string(m[1]))
}

var (
	spaceRE   = regexp.MustCompile(`\s+`)
	guardIfRE = regexp.MustCompile(`\bif\s*\(`)
)

// normalizeC writes C code with each run of white space as one space.
func normalizeC(s string) string { return strings.TrimSpace(spaceRE.ReplaceAllString(s, " ")) }

// guardRanges finds each guard's code in the functions of the tree, and
// fails a guard of the tree's release whose function the tree has but whose
// code it does not: a release that rewrote the condition needs the guard
// looked at again.
func (b *builder) guardRanges() error {
	b.ranges = map[*fnode]map[int][][2]int{}
	var stale []string
	for i, g := range b.guards {
		n := b.g.node(g.Function)
		if n == nil || !n.ddl || !g.in(b.major) {
			continue
		}
		code := n.file.code
		body := string(code[n.fn.open:n.fn.close])
		var found [][2]int
		if g.Condition != "" {
			// The if statements whose condition is the guard's, or begins
			// with it: releases add conjuncts (15 adds the relation's kind
			// to the rewrite's), so the guard names what they share.
			want := normalizeC(g.Condition)
			for _, m := range guardIfRE.FindAllStringIndex(body, -1) {
				open := n.fn.open + m[1] - 1
				close := matchForward(code, open)
				if close < 0 {
					continue
				}
				cond := normalizeC(string(code[open+1 : close]))
				if cond != want && !strings.HasPrefix(cond, want+" ") {
					continue
				}
				at := close + 1
				for at < n.fn.close && isSpace(code[at]) {
					at++
				}
				end := -1
				if code[at] == '{' {
					end = matchForward(code, at)
				} else {
					end = statementEnd(code, at, n.fn.close)
				}
				if end > at {
					found = append(found, [2]int{at, end + 1})
				}
			}
		} else {
			for _, open := range calls(code, n.fn.open, n.fn.close, g.Call) {
				start := open - 1
				for start > n.fn.open && isSpace(code[start]) {
					start--
				}
				start -= len(g.Call) - 1
				if close := matchForward(code, open); close > open {
					found = append(found, [2]int{start, close + 1})
				}
			}
		}
		if len(found) == 0 {
			what := "if (" + g.Condition + ")"
			if g.Call != "" {
				what = "a call to " + g.Call
			}
			stale = append(stale, fmt.Sprintf("guard %s: %s has no %s", g.ID, n, what))
			continue
		}
		if b.ranges[n] == nil {
			b.ranges[n] = map[int][][2]int{}
		}
		b.ranges[n][i] = found
	}
	if len(stale) > 0 {
		return fmt.Errorf("%s", strings.Join(stale, "\n"))
	}
	return nil
}

// statementEnd returns the offset of the ';' that ends the statement at
// from, outside any parentheses or braces.
func statementEnd(code []byte, from, to int) int {
	d := 0
	for i := from; i < to; i++ {
		switch code[i] {
		case '(', '[', '{':
			d++
		case ')', ']', '}':
			d--
		case ';':
			if d == 0 {
				return i
			}
		}
	}
	return -1
}

// cutRanges returns the code of n that the guards in cut leave out, and the
// indexes of those guards, for the expansion cache's key.
func (b *builder) cutRanges(n *fnode, cut map[int]bool) ([][2]int, []int) {
	var out [][2]int
	var ids []int
	for i, rs := range b.ranges[n] {
		if cut[i] {
			out = append(out, rs...)
			ids = append(ids, i)
		}
	}
	sort.Ints(ids)
	return out, ids
}

// cutSet is the guards an operation that meets met leaves cut.
func (b *builder) cutSet(met map[int]bool) map[int]bool {
	cut := map[int]bool{}
	for i := range b.guards {
		if !met[i] {
			cut[i] = true
		}
	}
	return cut
}

// setters returns the guards whose setter the code of n in [from, to),
// less skip, matches.
func (b *builder) setters(n *fnode, skip [][2]int) []int {
	var out []int
	code := n.file.code
	for i, g := range b.guards {
		if g.setter == nil {
			continue
		}
		for _, m := range g.setter.FindAllIndex(code[n.fn.open:n.fn.close], -1) {
			if !inAny(n.fn.open+m[0], skip) {
				out = append(out, i)
				break
			}
		}
	}
	return out
}
