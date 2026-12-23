package ddlcorpus

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/bytebase/omni/enginetest/ddlcorpus"
)

// The kinds of difference between neighboring releases (design §8.2).
const (
	KindBaseline       = "baseline"       // a row in only one release's baseline, or a case's line about one
	KindReal           = "real"           // the outcome, the SQLSTATE, the rows that change, a value, or what an expression references
	KindRendering      = "rendering"      // deparsed text differs, and the objects it references don't
	KindWording        = "wording"        // the same SQLSTATE and precondition, worded otherwise
	KindRepresentation = "representation" // a value pair representations.tsv declares equal
	KindNewColumn      = "new column"     // a column the older release's catalog lacks
	KindRenamedColumn  = "renamed column" // a column renamed.tsv renames or removes
	KindRelease        = "release change" // rows changes.tsv says a release stores otherwise for every object of a kind
	KindSetup          = "setup"          // a case's line about a row its setup left on only one of the two releases
)

// listedKinds are the kinds whose lines the difference file lists; the
// others it counts.
var listedKinds = []string{KindReal, KindRendering, KindBaseline}

// A Difference is one line that differs between two neighboring releases.
type Difference struct {
	Case     string // "" for the baselines
	From, To int
	Kind     string
	Line     string
	Change   int // for a release change, its line in changes.tsv
}

// A ReleaseChange is a row of changes.tsv (design §8.2): from a release on,
// PostgreSQL stores rows of some shape otherwise for every object of a kind,
// so every case that makes or drops such an object shows the difference.
type ReleaseChange struct {
	From    int            // the first release that stores them the new way
	Catalog string         // the catalog the rows are in
	Header  *regexp.Regexp // the row's header, less its catalog
	Where   string         // a column the row must show, matching where; "" for none
	where   *regexp.Regexp
	Column  string // "" for the row itself, shown on one release only; else this column of a row both show
	Note    string
	Line    int
}

// accounts reports whether the change accounts for a line of a row between
// two neighboring releases: the row, or its column col ("" for the row).
func (c ReleaseChange) accounts(header string, row *shownRow, col string, from, to int) bool {
	if from >= c.From || to < c.From || col != c.Column {
		return false
	}
	cat, rest, ok := strings.Cut(timesSuffix.ReplaceAllString(header, ""), "  ")
	if !ok || cat != c.Catalog || !c.Header.MatchString(rest) {
		return false
	}
	return c.where == nil || c.where.MatchString(row.cols[c.Where])
}

// Equivalences are the reviewed tables the classification reads, in the
// corpus directory: representations.tsv (a column, an older value and a
// newer value that mean the same), renamed.tsv (an older column and its
// newer name, empty when it was removed) and aliases.tsv (a site on an
// older release and the site that checks the same precondition on a newer
// one from the release it names, where the function that raises it
// changed) and changes.tsv (ReleaseChange). Each is optional, and each row
// has a note.
type Equivalences struct {
	values  map[string]map[[2]string]bool // catalog.column -> {older, newer}
	renamed map[string]string             // older catalog.column -> newer, "" when removed
	newer   map[string]string             // newer catalog.column -> older
	aliases map[[2]string]int             // {older site, newer site} -> the first release of the newer
	changes []ReleaseChange               // changes.tsv
}

// ReadEquivalences reads the corpus's equivalence tables.
func ReadEquivalences(dir string) (*Equivalences, error) {
	eq := &Equivalences{values: map[string]map[[2]string]bool{}, renamed: map[string]string{},
		newer: map[string]string{}, aliases: map[[2]string]int{}}
	read := func(name string, fn func(c []string) error) error {
		err := ddlcorpus.ReadTSV(filepath.Join(dir, name), 4, func(_ int, c []string) error { return fn(c) })
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if err := read("representations.tsv", func(c []string) error {
		if eq.values[c[0]] == nil {
			eq.values[c[0]] = map[[2]string]bool{}
		}
		eq.values[c[0]][[2]string{c[1], c[2]}] = true
		return nil
	}); err != nil {
		return nil, err
	}
	if err := read("renamed.tsv", func(c []string) error {
		eq.renamed[c[0]] = c[1]
		if c[1] != "" {
			eq.newer[c[1]] = c[0]
		}
		return nil
	}); err != nil {
		return nil, err
	}
	if err := read("aliases.tsv", func(c []string) error {
		r, err := strconv.Atoi(c[2])
		if err != nil {
			return fmt.Errorf("first release %q", c[2])
		}
		eq.aliases[[2]string{c[0], c[1]}] = r
		return nil
	}); err != nil {
		return nil, err
	}
	err := ddlcorpus.ReadTSV(filepath.Join(dir, "changes.tsv"), 6, func(line int, c []string) error {
		r, err := strconv.Atoi(c[0])
		if err != nil {
			return fmt.Errorf("first release %q", c[0])
		}
		h, err := regexp.Compile(c[2])
		if err != nil {
			return err
		}
		ch := ReleaseChange{From: r, Catalog: c[1], Header: h, Column: c[4], Note: c[5], Line: line}
		if c[3] != "" {
			col, expr, ok := strings.Cut(c[3], " ~ ")
			if !ok {
				return fmt.Errorf("where %q: want a column, \" ~ \" and a regular expression", c[3])
			}
			if ch.where, err = regexp.Compile(expr); err != nil {
				return err
			}
			ch.Where = col
		}
		eq.changes = append(eq.changes, ch)
		return nil
	})
	if os.IsNotExist(err) {
		err = nil
	}
	return eq, err
}

// StaleChanges lists the rows of changes.tsv that account for no line of
// ds: a change that no answer or baseline shows any more.
func (eq *Equivalences) StaleChanges(ds []Difference) []string {
	used := map[int]bool{}
	for _, d := range ds {
		used[d.Change] = true
	}
	var out []string
	for _, c := range eq.changes {
		if !used[c.Line] {
			out = append(out, fmt.Sprintf("changes.tsv:%d accounts for no line of the answers or baselines", c.Line))
		}
	}
	return out
}

// change returns the line in changes.tsv of the release change that
// accounts for a line of a row, or 0. setups are the rows the case's setup
// changed on from and on to, nil for none.
func (cl *classifier) change(header string, row *shownRow, col string, from, to int, setups [2]map[string]*shownRow) int {
	// A removed row shows no columns; its columns are the baseline's, where
	// the baseline holds it, or the setup's that added it. Otherwise a
	// change with a where condition cannot tell, and leaves the line real.
	if row.mark == "-" && len(row.cols) == 0 {
		var cols map[string]string
		for i, r := range []int{from, to} {
			if b := cl.baselines[r][header]; b != nil {
				cols = b.cols
				break
			}
			if s := setups[i][header]; s != nil && s.mark == "+" {
				cols = s.cols
				break
			}
		}
		if cols != nil {
			row = &shownRow{mark: row.mark, cols: cols}
		}
	}
	for _, c := range cl.eq.changes {
		if c.accounts(header, row, col, from, to) {
			return c.Line
		}
	}
	return 0
}

// A parsedAnswer is an answer's text read back into its parts.
type parsedAnswer struct {
	result  string            // "ok", or "ERROR " and the SQLSTATE
	site    string            // the error's site name
	message string            // the error's message
	fields  map[string]string // the error's other fields: detail, hint, position, ...
	notices []string          // each notice's first line
	nsites  []string          // each notice's other lines, which say where it came from
	rows    map[string]*shownRow
}

// A shownRow is a row of an answer's changes or of a baseline.
type shownRow struct {
	mark string            // +, -, ~ or ≈; "" in a baseline
	cols map[string]string // column -> value, or "old → new" in a ~ or ≈ row
}

// parseAnswer reads an answer's text. Lines it does not know are kept as
// fields, so a difference in them still shows.
func parseAnswer(text string) *parsedAnswer {
	a := &parsedAnswer{fields: map[string]string{}, rows: map[string]*shownRow{}}
	lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	i := 0
	for i < len(lines) && !strings.HasPrefix(lines[i], "result: ") {
		i++
	}
	var extend func(string) // what a continuation line extends
	for ; i < len(lines); i++ {
		line := lines[i]
		switch {
		case strings.HasPrefix(line, "result: "):
			a.result = strings.TrimPrefix(line, "result: ")
		case strings.HasPrefix(line, "changes: "):
			a.rows = parseRows(lines[i+1:], true)
			return a
		case strings.HasPrefix(line, "site: "):
			a.site, _, _ = strings.Cut(strings.TrimPrefix(line, "site: "), " (")
		case strings.HasPrefix(line, "message: "):
			a.message = strings.TrimPrefix(line, "message: ")
			extend = func(s string) { a.message += "\n" + s }
		case strings.HasPrefix(line, "notice: "), strings.HasPrefix(line, "warning: "):
			a.notices = append(a.notices, line)
			a.nsites = append(a.nsites, "")
			n := len(a.notices) - 1
			extend = func(s string) { a.notices[n] += "\n" + s }
		case strings.HasPrefix(line, "  ") && !strings.HasPrefix(line, "   ") && len(a.notices) > 0:
			a.nsites[len(a.nsites)-1] += strings.TrimSpace(line) + "\n"
			extend = nil
		case strings.HasPrefix(line, " ") && extend != nil:
			extend(strings.TrimSpace(line))
		default:
			label, val, _ := strings.Cut(line, ": ")
			a.fields[label] = val
			extend = func(s string) { a.fields[label] += "\n" + s }
		}
	}
	return a
}

// parseRows reads the rows of an answer's changes (marked) or of a
// baseline.
func parseRows(lines []string, marked bool) map[string]*shownRow {
	rows := map[string]*shownRow{}
	var row *shownRow
	var extend func(string)
	for _, line := range lines {
		switch {
		case line == "" || strings.HasPrefix(line, "#"):
		case strings.HasPrefix(line, "        ") && extend != nil:
			extend(strings.TrimSpace(line))
		case strings.HasPrefix(line, "      ") && row != nil:
			col, val := cutColumn(strings.TrimPrefix(line, "      "), row.mark)
			row.cols[col] = val
			r := row
			extend = func(s string) { r.cols[col] += "\n" + s }
		default:
			row = &shownRow{cols: map[string]string{}}
			header := line
			if marked {
				row.mark, header, _ = strings.Cut(line, " ")
			}
			rows[header] = row
			extend = nil
		}
	}
	return rows
}

// cutColumn splits a column line of a row: "col = value" in an added row or
// a baseline, "col: old → new" in a changed one, and a bare flag such as
// "rewritten".
func cutColumn(line, mark string) (string, string) {
	sep := ": "
	if mark == "+" || mark == "" {
		sep = " = "
	}
	if col, val, ok := strings.Cut(line, sep); ok {
		return col, val
	}
	return line, ""
}

var timesSuffix = regexp.MustCompile(` ×[0-9]+$`)

// classifier holds what classifying a pair of releases reads.
type classifier struct {
	eq        *Equivalences
	tables    map[int]*Tables
	baselines map[int]map[string]*shownRow
	columns   map[int]map[string]map[string]bool // release -> catalog -> columns any row shows
	single    map[int]map[string]bool            // release -> function+SQLSTATE with one site
}

// Classify compares each case's answers between the neighboring releases of
// its range, and each pair of neighboring baselines, and returns every line
// that differs with its kind.
func Classify(dir string, tables map[int]*Tables, eq *Equivalences) ([]Difference, error) {
	answers, err := ReadAnswers(dir)
	if err != nil {
		return nil, err
	}
	cl := &classifier{eq: eq, tables: tables, baselines: map[int]map[string]*shownRow{},
		columns: map[int]map[string]map[string]bool{}, single: map[int]map[string]bool{}}
	for _, r := range Releases {
		b := ReadBaseline(dir, r)
		if b == "" {
			continue
		}
		cl.baselines[r] = parseRows(strings.Split(b, "\n"), false)
		cl.columns[r] = map[string]map[string]bool{}
		for header, row := range cl.baselines[r] {
			cl.noteColumns(r, header, row)
		}
	}
	parsed := map[string]map[int]*parsedAnswer{}
	ids := make([]string, 0, len(answers.Text))
	for id, byRelease := range answers.Text {
		ids = append(ids, id)
		parsed[id] = map[int]*parsedAnswer{}
		for _, r := range Releases {
			text, ok := byRelease[targetName(r)]
			if !ok {
				continue
			}
			a := parseAnswer(text)
			parsed[id][r] = a
			for header, row := range a.rows {
				if row.mark == "+" && cl.columns[r] != nil {
					cl.noteColumns(r, header, row)
				}
			}
		}
	}
	sort.Strings(ids)
	// what each setup changed, by its lines in an answer's head; one setup
	// changes the same rows whichever family's cases run it
	setups := map[string]map[int]*parsedAnswer{}
	for _, fam := range sortedKeys(answers.Setups) {
		for key, byRelease := range answers.Setups[fam] {
			if setups[key] == nil {
				setups[key] = map[int]*parsedAnswer{}
			}
			for _, r := range Releases {
				if text, ok := byRelease[targetName(r)]; ok && setups[key][r] == nil {
					setups[key][r] = parseSetup(text)
				}
			}
		}
	}
	for r, t := range tables {
		count := map[string]int{}
		for name, refs := range t.Sites {
			for _, s := range refs {
				count[function(name)+" "+s.SQLState]++
			}
		}
		cl.single[r] = map[string]bool{}
		for k, n := range count {
			if n == 1 {
				cl.single[r][k] = true
			}
		}
	}

	var out []Difference
	for i := 1; i < len(Releases); i++ {
		from, to := Releases[i-1], Releases[i]
		if cl.baselines[from] != nil && cl.baselines[to] != nil {
			out = append(out, cl.baselineDifferences(from, to)...)
		}
	}
	// A setup's own differences are listed once, under the setup.
	for _, key := range sortedKeys(setups) {
		var rs []int
		for _, r := range Releases {
			if _, ok := setups[key][r]; ok {
				rs = append(rs, r)
			}
		}
		for i := 1; i < len(rs); i++ {
			from, to := rs[i-1], rs[i]
			for _, d := range cl.answerDifferences(setups[key][from], setups[key][to], from, to, [2]map[string]*shownRow{}) {
				d.Case = setupName(key)
				out = append(out, d)
			}
		}
	}
	for _, id := range ids {
		var rs []int
		for _, r := range Releases {
			if _, ok := answers.Text[id][targetName(r)]; ok {
				rs = append(rs, r)
			}
		}
		for i := 1; i < len(rs); i++ {
			from, to := rs[i-1], rs[i]
			if answers.Text[id][targetName(from)] == answers.Text[id][targetName(to)] {
				continue
			}
			var sr [2]map[string]*shownRow
			for j, r := range []int{from, to} {
				if s := setups[ddlcorpus.SetupKeyOf(answers.Text[id][targetName(r)])][r]; s != nil {
					sr[j] = s.rows
				}
			}
			for _, d := range cl.answerDifferences(parsed[id][from], parsed[id][to], from, to, sr) {
				d.Case = id
				out = append(out, d)
			}
		}
	}
	return out, nil
}

// parseSetup reads a setup's changes as an answer that succeeded.
func parseSetup(text string) *parsedAnswer {
	_, rows, _ := strings.Cut(text, "\n")
	return &parsedAnswer{result: "ok", fields: map[string]string{}, rows: parseRows(strings.Split(rows, "\n"), true)}
}

// setupName names a setup in the difference file: its statements, each
// on one line.
func setupName(key string) string {
	var stmts []string
	for _, l := range strings.Split(strings.TrimSuffix(key, "\n"), "\n") {
		if s, ok := strings.CutPrefix(l, ddlcorpus.SetupPrefix); ok {
			stmts = append(stmts, s)
		} else if len(stmts) > 0 {
			stmts[len(stmts)-1] += " " + strings.TrimSpace(l)
		}
	}
	return "(setup) " + strings.Join(stmts, "; ")
}

func (cl *classifier) noteColumns(r int, header string, row *shownRow) {
	cat, _, _ := strings.Cut(header, "  ")
	if cl.columns[r][cat] == nil {
		cl.columns[r][cat] = map[string]bool{}
	}
	for col := range row.cols {
		cl.columns[r][cat][col] = true
	}
}

// function is a site name's function: the name less its ordinal.
func function(site string) string {
	f, _, _ := strings.Cut(site, "#")
	return f
}

// baselineDifferences lists the rows in only one baseline and classifies
// the columns of the rows in both.
func (cl *classifier) baselineDifferences(from, to int) []Difference {
	a, b := cl.baselines[from], cl.baselines[to]
	var out []Difference
	for _, h := range sortedKeys(a) {
		if _, ok := b[h]; !ok {
			out = append(out, Difference{From: from, To: to, Kind: KindBaseline, Line: "- " + h})
		}
	}
	for _, h := range sortedKeys(b) {
		if _, ok := a[h]; !ok {
			out = append(out, Difference{From: from, To: to, Kind: KindBaseline, Line: "+ " + h})
			continue
		}
		for _, d := range cl.rowDifferences(h, a[h], b[h], from, to, [2]map[string]*shownRow{}) {
			out = append(out, d)
		}
	}
	return out
}

// answerDifferences classifies the lines that differ between a case's
// answers on two neighboring releases.
// setups are the rows the case's setup changed on from and on to.
func (cl *classifier) answerDifferences(a, b *parsedAnswer, from, to int, setups [2]map[string]*shownRow) []Difference {
	var out []Difference
	add := func(kind, format string, args ...any) {
		out = append(out, Difference{From: from, To: to, Kind: kind, Line: fmt.Sprintf(format, args...)})
	}
	if a.result != b.result {
		add(KindReal, "result: %s → %s", describe(a), describe(b))
		if a.result == "ok" || b.result == "ok" {
			return out // the rows follow from the outcome
		}
	} else if a.result != "ok" {
		if a.site != b.site && !cl.samePrecondition(a, b, from, to) {
			add(KindReal, "site: %s → %s", a.site, b.site)
		} else {
			if a.site != b.site {
				add(KindWording, "site: %s → %s", a.site, b.site)
			}
			if a.message != b.message {
				add(KindWording, "message: %s → %s", a.message, b.message)
			}
			for _, f := range unionKeys(a.fields, b.fields) {
				if a.fields[f] != b.fields[f] {
					add(KindWording, "%s: %s → %s", f, orNone(a.fields[f]), orNone(b.fields[f]))
				}
			}
		}
	}
	// notices: the first lines must agree; where each came from is wording
	if strings.Join(a.notices, "\n") != strings.Join(b.notices, "\n") {
		add(KindReal, "notices: %s → %s", orNone(strings.Join(a.notices, "; ")), orNone(strings.Join(b.notices, "; ")))
	} else if strings.Join(a.nsites, "") != strings.Join(b.nsites, "") {
		add(KindWording, "notice sites differ")
	}
	for _, h := range unionKeys(a.rows, b.rows) {
		ra, okA := a.rows[h]
		rb, okB := b.rows[h]
		switch {
		case okA && okB && ra.mark == rb.mark:
			out = append(out, cl.rowDifferences(h, ra, rb, from, to, setups)...)
		case okA && okB:
			add(KindReal, "%s %s → %s %s", ra.mark, h, rb.mark, h)
		case okA:
			if setupOnOne(h, setups) {
				add(KindSetup, "%s %s (only on %d)", ra.mark, h, from)
				continue
			}
			if n := cl.change(h, ra, "", from, to, setups); n > 0 {
				out = append(out, Difference{From: from, To: to, Kind: KindRelease, Change: n, Line: fmt.Sprintf("%s %s (only on %d)", ra.mark, h, from)})
				continue
			}
			add(cl.rowKind(h, from, to), "%s %s (only on %d)", ra.mark, h, from)
		default:
			if setupOnOne(h, setups) {
				add(KindSetup, "%s %s (only on %d)", rb.mark, h, to)
				continue
			}
			if n := cl.change(h, rb, "", from, to, setups); n > 0 {
				out = append(out, Difference{From: from, To: to, Kind: KindRelease, Change: n, Line: fmt.Sprintf("%s %s (only on %d)", rb.mark, h, to)})
				continue
			}
			add(cl.rowKind(h, from, to), "%s %s (only on %d)", rb.mark, h, to)
		}
	}
	return out
}

// setupOnOne reports whether a case's setup changed a row on only one of
// the two releases (design §8.2): the case's line about it is the setup's
// difference, which the setup's own entry in the difference file lists.
func setupOnOne(header string, setups [2]map[string]*shownRow) bool {
	_, a := setups[0][header]
	_, b := setups[1][header]
	return a != b
}

// rowKind is the kind of a row that only one release's answer shows: a
// baseline difference when the row is in only one of the two baselines,
// and real otherwise.
func (cl *classifier) rowKind(header string, from, to int) string {
	h := timesSuffix.ReplaceAllString(header, "")
	inA := cl.inBaseline(from, header, h)
	inB := cl.inBaseline(to, header, h)
	if inA != inB {
		return KindBaseline
	}
	return KindReal
}

func (cl *classifier) inBaseline(r int, header, bare string) bool {
	if _, ok := cl.baselines[r][header]; ok {
		return true
	}
	_, ok := cl.baselines[r][bare]
	return ok
}

// rowDifferences classifies the columns of a row both releases show.
func (cl *classifier) rowDifferences(header string, a, b *shownRow, from, to int, setups [2]map[string]*shownRow) []Difference {
	var out []Difference
	add := func(kind, format string, args ...any) {
		out = append(out, Difference{From: from, To: to, Kind: kind, Line: header + ": " + fmt.Sprintf(format, args...)})
	}
	cat, _, _ := strings.Cut(header, "  ")
	seen := map[string]bool{}
	for _, col := range unionKeys(a.cols, b.cols) {
		if seen[col] {
			continue
		}
		seen[col] = true
		va, okA := a.cols[col]
		vb, okB := b.cols[col]
		switch {
		case okA && okB:
			if va == vb {
				continue
			}
			switch {
			case cl.change(header, b, col, from, to, setups) > 0:
				out = append(out, Difference{From: from, To: to, Kind: KindRelease, Change: cl.change(header, b, col, from, to, setups),
					Line: header + ": " + fmt.Sprintf("%s: %s → %s", col, va, vb)})
			case cl.equivalent(cat+"."+col, va, vb):
				add(KindRepresentation, "%s: %s ↔ %s", col, va, vb)
			case strings.HasSuffix(col, "_text") && refsEqual(a, b):
				add(KindRendering, "%s: %s → %s", col, va, vb)
			default:
				add(KindReal, "%s: %s → %s", col, va, vb)
			}
		case okB:
			if old, ok := cl.eq.newer[cat+"."+col]; ok {
				_, oc, _ := strings.Cut(old, ".")
				seen[oc] = true
				if a.cols[oc] == vb {
					add(KindRenamedColumn, "%s → %s", oc, col)
				} else {
					add(KindReal, "%s: %s → %s: %s", oc, orNone(a.cols[oc]), col, vb)
				}
				continue
			}
			if !cl.columns[from][cat][col] {
				add(KindNewColumn, "%s", col)
			} else {
				add(KindReal, "%s: shown only on %d: %s", col, to, vb)
			}
		default:
			if n, ok := cl.eq.renamed[cat+"."+col]; ok {
				_, nc, _ := strings.Cut(n, ".")
				seen[nc] = true
				if n == "" || b.cols[nc] == va {
					add(KindRenamedColumn, "%s → %s", col, orNone(nc))
				} else {
					add(KindReal, "%s: %s → %s: %s", col, va, nc, orNone(b.cols[nc]))
				}
				continue
			}
			add(KindReal, "%s: shown only on %d: %s", col, from, va)
		}
	}
	return out
}

// equivalent reports whether representations.tsv declares two values of a
// column, or each side of two changes, equal.
func (cl *classifier) equivalent(col, a, b string) bool {
	pairs := cl.eq.values[col]
	if pairs == nil {
		return false
	}
	same := func(x, y string) bool { return x == y || pairs[[2]string{x, y}] }
	oa, na, okA := strings.Cut(a, " → ")
	ob, nb, okB := strings.Cut(b, " → ")
	if okA && okB {
		return same(oa, ob) && same(na, nb)
	}
	return same(a, b)
}

// refsEqual reports whether two rows reference the same objects in every
// stored expression they show.
func refsEqual(a, b *shownRow) bool {
	for _, col := range unionKeys(a.cols, b.cols) {
		if strings.HasSuffix(col, " refs") && a.cols[col] != b.cols[col] {
			return false
		}
	}
	return true
}

// samePrecondition reports whether two errors with one SQLSTATE come from
// one check: aliases.tsv pairs their sites, or one function raises both
// with the same message, or their sites raise the same formats, or each is
// its function's only site of that SQLSTATE on its release.
func (cl *classifier) samePrecondition(a, b *parsedAnswer, from, to int) bool {
	if r, ok := cl.eq.aliases[[2]string{a.site, b.site}]; ok && from < r && r <= to {
		return true
	}
	if function(a.site) == function(b.site) && a.message == b.message {
		return true // the function's sites were numbered again
	}
	ta, tb := cl.tables[from], cl.tables[to]
	if ta == nil || tb == nil {
		return false
	}
	for _, sa := range ta.Sites[a.site] {
		for _, sb := range tb.Sites[b.site] {
			if strings.Join(sa.Formats, "\t") == strings.Join(sb.Formats, "\t") {
				return true
			}
		}
	}
	code := strings.TrimPrefix(a.result, "ERROR ")
	return function(a.site) == function(b.site) &&
		cl.single[from][function(a.site)+" "+code] && cl.single[to][function(b.site)+" "+code]
}

func describe(a *parsedAnswer) string {
	if a.result == "ok" {
		return "ok"
	}
	return a.result + " at " + a.site
}

func orNone(s string) string {
	if s == "" {
		return "∅"
	}
	return s
}

func unionKeys[V any](a, b map[string]V) []string {
	set := map[string]bool{}
	for k := range a {
		set[k] = true
	}
	for k := range b {
		set[k] = true
	}
	return sortedKeys(set)
}

// DifferencesText writes the difference file: the counted kinds' totals per
// pair of releases, then the listed kinds' lines, the baselines' first and
// then each case's, under the case and its pair of releases.
func DifferencesText(ds []Difference) string {
	var b strings.Builder
	b.WriteString("# The differences between neighboring releases (design §8.2), from the answers and baselines.\n")
	b.WriteString("# Generated by TestDDLCorpus (-update-differences); edit representations.tsv, renamed.tsv,\n")
	b.WriteString("# aliases.tsv or changes.tsv, never this file. Real, rendering and baseline lines are listed; the\n")
	b.WriteString("# rest counted, release changes under their row of changes.tsv.\n")
	type pair struct{ from, to int }
	counts := map[pair]map[string]int{}
	var pairs []pair
	for _, d := range ds {
		p := pair{d.From, d.To}
		if counts[p] == nil {
			counts[p] = map[string]int{}
			pairs = append(pairs, p)
		}
		counts[p][d.Kind]++
	}
	sort.Slice(pairs, func(i, j int) bool {
		return pairs[i].from < pairs[j].from || pairs[i].from == pairs[j].from && pairs[i].to < pairs[j].to
	})
	b.WriteString("#\n# releases  " + strings.Join([]string{KindReal, KindRendering, KindBaseline, KindWording, KindRepresentation, KindNewColumn, KindRenamedColumn, KindRelease, KindSetup}, " | ") + "\n")
	for _, p := range pairs {
		c := counts[p]
		fmt.Fprintf(&b, "# %d → %d  %d | %d | %d | %d | %d | %d | %d | %d | %d\n", p.from, p.to, c[KindReal], c[KindRendering], c[KindBaseline],
			c[KindWording], c[KindRepresentation], c[KindNewColumn], c[KindRenamedColumn], c[KindRelease], c[KindSetup])
	}
	type use struct {
		p    pair
		line int
	}
	uses := map[use]int{}
	for _, d := range ds {
		if d.Kind == KindRelease {
			uses[use{pair{d.From, d.To}, d.Change}]++
		}
	}
	if len(uses) > 0 {
		keys := make([]use, 0, len(uses))
		for k := range uses {
			keys = append(keys, k)
		}
		sort.Slice(keys, func(i, j int) bool {
			if keys[i].p != keys[j].p {
				return keys[i].p.from < keys[j].p.from
			}
			return keys[i].line < keys[j].line
		})
		b.WriteString("#\n# release changes\n")
		for _, k := range keys {
			fmt.Fprintf(&b, "# %d → %d  changes.tsv:%d  %d lines\n", k.p.from, k.p.to, k.line, uses[k])
		}
	}
	listed := map[string]bool{}
	for _, k := range listedKinds {
		listed[k] = true
	}
	var group string
	for _, d := range ds {
		if !listed[d.Kind] {
			continue
		}
		name := d.Case
		if name == "" {
			name = "(baseline)"
		}
		if g := fmt.Sprintf("== %s  %d → %d", name, d.From, d.To); g != group {
			group = g
			b.WriteString("\n" + g + "\n")
		}
		fmt.Fprintf(&b, "%s: %s\n", d.Kind, indentLines(d.Line, "    "))
	}
	return b.String()
}
