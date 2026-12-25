package ddlcorpus

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
)

// The kinds of difference between neighboring targets (the PostgreSQL
// corpus's design, §8.2).
const (
	KindBaseline       = "baseline"       // a row in only one target's baseline, or a case's line about one
	KindReal           = "real"           // the outcome, the code, the rows that change, a value, or what an expression references
	KindRendering      = "rendering"      // rendered text differs, and what the engine says it references doesn't
	KindWording        = "wording"        // the same code and precondition, worded otherwise
	KindRepresentation = "representation" // a value pair representations.tsv declares equal
	KindNewColumn      = "new column"     // a column the older target's readout lacks
	KindRenamedColumn  = "renamed column" // a column renamed.tsv renames or removes
	KindRelease        = "release change" // rows changes.tsv says a release stores otherwise for every object of a kind, or values rewrites.tsv says it writes otherwise
	KindSetup          = "setup"          // a case's line about a row its setup left on only one of the two targets
)

// listedKinds are the kinds whose lines the difference file lists; the
// others it counts.
var listedKinds = []string{KindReal, KindRendering, KindBaseline}

// A Difference is one line that differs between two neighboring targets.
type Difference struct {
	Case     string // "" for the baselines
	From, To string // the targets
	Kind     string
	Line     string
	Rule     Rule   // for a release change, the row of changes.tsv or rewrites.tsv that accounts for it
	more     []Rule // the other rows that account for it, with Rule, as for notices one at a time
}

// A Rule is a row of an equivalence table.
type Rule struct {
	File string
	Line int
}

func (r Rule) String() string { return fmt.Sprintf("%s:%d", r.File, r.Line) }

// A ReleaseChange is a row of changes.tsv: from a release on, the engine
// stores rows of some shape otherwise for every object of a kind, so every
// case that makes or drops such an object shows the difference.
type ReleaseChange struct {
	From     Version        // the first release that stores them the new way
	Relation string         // the relation the rows are in
	Header   *regexp.Regexp // the row's header, less its relation
	Where    string         // a column the row must show, matching where; "" for none
	where    *regexp.Regexp
	Column   string // "" for the row itself, shown on one target only; else this column of a row both show
	Note     string
	Line     int
}

// spans reports whether a release lies after one target and no later than
// the other: whether the pair crosses it.
func spans(r Version, from, to string) bool {
	f, t := releaseOf(from), releaseOf(to)
	return f.Compare(r) < 0 && r.Compare(t) <= 0
}

func releaseOf(target string) Version {
	t, err := ParseTarget(target)
	if err != nil {
		return nil
	}
	return t.Release
}

// accounts reports whether the change accounts for a line of a row between
// two neighboring targets: the row, or its column col ("" for the row).
func (c ReleaseChange) accounts(header string, row *shownRow, col, from, to string) bool {
	if !spans(c.From, from, to) || col != c.Column {
		return false
	}
	rel, rest, ok := strings.Cut(timesSuffix.ReplaceAllString(header, ""), "  ")
	if !ok || rel != c.Relation || !c.Header.MatchString(rest) {
		return false
	}
	return c.where == nil || c.where.MatchString(row.cols[c.Where])
}

// A Rewrite is a row of rewrites.tsv: from a release on, the engine writes
// values of a column otherwise, or names rows of a relation otherwise, as a
// regular expression rewrites an older value or row name (the header less
// its relation) into the newer.
type Rewrite struct {
	From    Version
	Column  string // relation.column, or a relation for its rows' names
	Pattern *regexp.Regexp
	Replace string
	Line    int
}

// Equivalences are the reviewed tables the classification reads, in the
// corpus directory:
//   - representations.tsv: a relation's column, an older value and a newer
//     value that mean the same;
//   - rewrites.tsv: a first release, a relation's column (or a relation
//     alone, for its rows' names), a regular expression and its
//     replacement, which rewrites a value or name an older release writes
//     into the one a newer writes;
//   - renamed.tsv: an older column, its newer name (empty when it was
//     removed) and the first release that names it so, on the pairs that
//     cross it;
//   - aliases.tsv: a site on an older release and the site that checks the
//     same precondition on a newer one from the release it names, where
//     the function that raises it changed;
//   - changes.tsv: ReleaseChange. A row whose relation is "result" or a
//     label Classification.Reported names accounts for a change of that
//     line of an answer: its header matches "older → newer", as the line
//     writes them. A row of "notices" accounts for one notice that one
//     target raises and the other does not: its header matches "∅ →
//     notice" or "notice → ∅", and rows must account for each such notice
//     of an answer.
//
// Each is optional, and each row has a note.
type Equivalences struct {
	values   map[string]map[[2]string]bool // relation.column -> {older, newer}
	rewrites map[string][]Rewrite          // relation.column -> rewrites
	renames  map[string][]Rewrite          // relation -> rewrites of its rows' names
	renamed  map[string]string             // older relation.column -> newer, "" when removed
	newer    map[string]string             // newer relation.column -> older
	since    map[string]Version            // older relation.column -> the first release that renames it
	aliases  map[[2]string]Version         // {older site, newer site} -> the first release of the newer
	changes  []ReleaseChange               // changes.tsv
}

// ReadEquivalences reads a corpus's equivalence tables.
func ReadEquivalences(dir string) (*Equivalences, error) {
	eq := &Equivalences{values: map[string]map[[2]string]bool{}, rewrites: map[string][]Rewrite{}, renames: map[string][]Rewrite{}, renamed: map[string]string{},
		newer: map[string]string{}, since: map[string]Version{}, aliases: map[[2]string]Version{}}
	read := func(name string, n int, fn func(line int, c []string) error) error {
		err := ReadTSV(filepath.Join(dir, name), n, fn)
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if err := read("representations.tsv", 4, func(_ int, c []string) error {
		if eq.values[c[0]] == nil {
			eq.values[c[0]] = map[[2]string]bool{}
		}
		eq.values[c[0]][[2]string{c[1], c[2]}] = true
		return nil
	}); err != nil {
		return nil, err
	}
	if err := read("rewrites.tsv", 5, func(line int, c []string) error {
		r, err := ParseVersion(c[0])
		if err != nil {
			return fmt.Errorf("first release %q", c[0])
		}
		re, err := regexp.Compile(c[2])
		if err != nil {
			return err
		}
		rw := Rewrite{From: r, Column: c[1], Pattern: re, Replace: c[3], Line: line}
		if strings.Contains(c[1], ".") {
			eq.rewrites[c[1]] = append(eq.rewrites[c[1]], rw)
		} else {
			eq.renames[c[1]] = append(eq.renames[c[1]], rw)
		}
		return nil
	}); err != nil {
		return nil, err
	}
	if err := read("renamed.tsv", 4, func(_ int, c []string) error {
		r, err := ParseVersion(c[2])
		if err != nil {
			return fmt.Errorf("first release %q", c[2])
		}
		eq.since[c[0]] = r
		eq.renamed[c[0]] = c[1]
		if c[1] != "" {
			eq.newer[c[1]] = c[0]
		}
		return nil
	}); err != nil {
		return nil, err
	}
	if err := read("aliases.tsv", 4, func(_ int, c []string) error {
		r, err := ParseVersion(c[2])
		if err != nil {
			return fmt.Errorf("first release %q", c[2])
		}
		eq.aliases[[2]string{c[0], c[1]}] = r
		return nil
	}); err != nil {
		return nil, err
	}
	if err := read("changes.tsv", 6, func(line int, c []string) error {
		r, err := ParseVersion(c[0])
		if err != nil {
			return fmt.Errorf("first release %q", c[0])
		}
		h, err := regexp.Compile(c[2])
		if err != nil {
			return err
		}
		ch := ReleaseChange{From: r, Relation: c[1], Header: h, Column: c[4], Note: c[5], Line: line}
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
	}); err != nil {
		return nil, err
	}
	return eq, nil
}

// Stale lists the rows of changes.tsv and rewrites.tsv that account for no
// line of ds: a change that no answer or baseline shows any more.
func (eq *Equivalences) Stale(ds []Difference) []string {
	used := map[Rule]bool{}
	for _, d := range ds {
		used[d.Rule] = true
		for _, r := range d.more {
			used[r] = true
		}
	}
	var rules []Rule
	for _, c := range eq.changes {
		rules = append(rules, Rule{"changes.tsv", c.Line})
	}
	var rws []Rule
	for _, m := range []map[string][]Rewrite{eq.rewrites, eq.renames} {
		for _, rs := range m {
			for _, r := range rs {
				rws = append(rws, Rule{"rewrites.tsv", r.Line})
			}
		}
	}
	sort.Slice(rws, func(i, j int) bool { return rws[i].Line < rws[j].Line })
	var out []string
	for _, r := range append(rules, rws...) {
		if !used[r] {
			out = append(out, r.String()+" accounts for no line of the answers or baselines")
		}
	}
	return out
}

// A Classification is what classifying a corpus's answers reads.
type Classification struct {
	Answers *Answers
	// Chain is the targets whose neighbors are compared, in order: each
	// case's answers on consecutive targets of the chain that answered it.
	Chain     []string
	Baselines map[string]string // target -> its baseline's rows, as BaselineText writes them
	Eq        *Equivalences
	// Notices are the prefixes of the lines of an answer that are its
	// notices or warnings ("notice: "); a line under one indented two
	// spaces says where it came from.
	Notices []string
	// NoticeKey is the part of a notice that must agree between two targets
	// for the rest to be wording, such as its code; nil for all of it.
	NoticeKey func(notice string) string
	// Reported are the labels of the lines an answer that succeeded writes
	// beside its rows ("rows affected"), which must agree between two
	// targets.
	Reported []string
	// Rendering reports whether a difference in a column both rows show is
	// rendered text whose meaning the rows show equal; nil for none.
	Rendering func(relation, column string, a, b map[string]string) bool
	// SameCheck reports whether errors of one code from two sites on two
	// targets come from one check, beyond what aliases.tsv and the sites'
	// function say; nil for nothing more.
	SameCheck func(code, siteA, siteB, from, to string) bool
	// ChangedOnOne lets a row of changes.tsv account for a column that one
	// target's row shows changed and the other's does not ("shown only
	// on"), as it does for a column both show; off, such a line is real.
	ChangedOnOne bool
}

// A parsedAnswer is an answer's text read back into its parts.
type parsedAnswer struct {
	// result is "ok", or "ERROR " and the code of each error, with
	// ", transaction ended" where the refusal ended it.
	result  string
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
func (c *Classification) parseAnswer(text string) *parsedAnswer {
	a := &parsedAnswer{fields: map[string]string{}, rows: map[string]*shownRow{}}
	lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	i := 0
	for i < len(lines) && !strings.HasPrefix(lines[i], "result: ") {
		i++
	}
	notice := func(line string) bool {
		for _, p := range c.Notices {
			if strings.HasPrefix(line, p) {
				return true
			}
		}
		return false
	}
	thens := 0              // the errors after the first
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
		case strings.HasPrefix(line, thenPrefix):
			// An error after the first: its code is the result's, and its
			// site, message and fields are one field of the answer.
			a.result += ", " + strings.TrimPrefix(line, thenPrefix)
			var rest []string
			for i+1 < len(lines) && strings.HasPrefix(lines[i+1], " ") {
				i++
				rest = append(rest, strings.TrimSpace(lines[i]))
			}
			thens++
			a.fields[fmt.Sprintf("then %d", thens)] = strings.Join(rest, "\n")
			extend = nil
		case line == endedLine:
			a.result += ", transaction ended"
			extend = nil
		case strings.HasPrefix(line, "message: "):
			a.message = strings.TrimPrefix(line, "message: ")
			extend = func(s string) { a.message += "\n" + s }
		case notice(line):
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

// classifier holds what classifying a pair of targets reads.
type classifier struct {
	*Classification
	baselines map[string]map[string]*shownRow
	columns   map[string]map[string]map[string]bool // target -> relation -> columns any row shows
}

// Classify compares each case's answers between the neighboring targets of
// the chain that answered it, each setup's changes the same way, and each
// pair of neighboring baselines, and returns every line that differs with
// its kind.
func Classify(c *Classification) ([]Difference, error) {
	answers := c.Answers
	cl := &classifier{Classification: c, baselines: map[string]map[string]*shownRow{},
		columns: map[string]map[string]map[string]bool{}}
	for _, t := range c.Chain {
		b := c.Baselines[t]
		if b == "" {
			continue
		}
		cl.baselines[t] = parseRows(strings.Split(b, "\n"), false)
		cl.columns[t] = map[string]map[string]bool{}
		for header, row := range cl.baselines[t] {
			cl.noteColumns(t, header, row)
		}
	}
	parsed := map[string]map[string]*parsedAnswer{}
	ids := make([]string, 0, len(answers.Text))
	for id, byTarget := range answers.Text {
		ids = append(ids, id)
		parsed[id] = map[string]*parsedAnswer{}
		for _, t := range c.Chain {
			text, ok := byTarget[t]
			if !ok {
				continue
			}
			a := c.parseAnswer(text)
			parsed[id][t] = a
			for header, row := range a.rows {
				if row.mark == "+" && cl.columns[t] != nil {
					cl.noteColumns(t, header, row)
				}
			}
		}
	}
	sort.Strings(ids)
	// what each setup changed, by its lines in an answer's head; one setup
	// changes the same rows whichever family's cases run it
	setups := map[string]map[string]*parsedAnswer{}
	for _, fam := range sortedKeys(answers.Setups) {
		for key, byTarget := range answers.Setups[fam] {
			if setups[key] == nil {
				setups[key] = map[string]*parsedAnswer{}
			}
			for _, t := range c.Chain {
				if text, ok := byTarget[t]; ok && setups[key][t] == nil {
					setups[key][t] = parseSetup(text)
				}
			}
		}
	}

	var out []Difference
	for i := 1; i < len(c.Chain); i++ {
		from, to := c.Chain[i-1], c.Chain[i]
		if cl.baselines[from] != nil && cl.baselines[to] != nil {
			out = append(out, cl.baselineDifferences(from, to)...)
		}
	}
	// A setup's own differences are listed once, under the setup.
	for _, key := range sortedKeys(setups) {
		var ts []string
		for _, t := range c.Chain {
			if _, ok := setups[key][t]; ok {
				ts = append(ts, t)
			}
		}
		for i := 1; i < len(ts); i++ {
			from, to := ts[i-1], ts[i]
			for _, d := range cl.answerDifferences(setups[key][from], setups[key][to], from, to, [2]map[string]*shownRow{}) {
				d.Case = setupName(key)
				out = append(out, d)
			}
		}
	}
	for _, id := range ids {
		var ts []string
		for _, t := range c.Chain {
			if _, ok := answers.Text[id][t]; ok {
				ts = append(ts, t)
			}
		}
		for i := 1; i < len(ts); i++ {
			from, to := ts[i-1], ts[i]
			if answers.Text[id][from] == answers.Text[id][to] {
				continue
			}
			var sr [2]map[string]*shownRow
			for j, t := range []string{from, to} {
				if s := setups[SetupKeyOf(answers.Text[id][t])][t]; s != nil {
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
		if s, ok := strings.CutPrefix(l, SetupPrefix); ok {
			stmts = append(stmts, s)
		} else if len(stmts) > 0 {
			stmts[len(stmts)-1] += " " + strings.TrimSpace(l)
		}
	}
	return "(setup) " + strings.Join(stmts, "; ")
}

func (cl *classifier) noteColumns(t, header string, row *shownRow) {
	rel, _, _ := strings.Cut(header, "  ")
	if cl.columns[t][rel] == nil {
		cl.columns[t][rel] = map[string]bool{}
	}
	for col := range row.cols {
		cl.columns[t][rel][col] = true
	}
}

// function is a site name's function: the name less its ordinal.
func function(site string) string {
	f, _, _ := strings.Cut(site, "#")
	return f
}

// change returns the row of changes.tsv that accounts for a line of a row,
// or the zero Rule. setups are the rows the case's setup
// changed on from and on to, nil for none.
func (cl *classifier) change(header string, row *shownRow, col, from, to string, setups [2]map[string]*shownRow) Rule {
	// A removed row shows no columns; its columns are the baseline's, where
	// the baseline holds it, or the setup's that added it. Otherwise a
	// change with a where condition cannot tell, and leaves the line real.
	if row.mark == "-" && len(row.cols) == 0 {
		var cols map[string]string
		for i, t := range []string{from, to} {
			if b := cl.baselines[t][header]; b != nil {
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
	for _, c := range cl.Eq.changes {
		if c.accounts(header, row, col, from, to) {
			return Rule{"changes.tsv", c.Line}
		}
	}
	return Rule{}
}

// lineChange returns the row of changes.tsv that accounts for a change of
// an answer's own line, its result, notices or a line Reported names: a
// row whose relation is the line's label and whose header matches "older →
// newer". It returns the zero Rule when none does.
func (cl *classifier) lineChange(label, change, from, to string) Rule {
	for _, c := range cl.Eq.changes {
		if c.Relation == label && c.Column == "" && c.where == nil && spans(c.From, from, to) && c.Header.MatchString(change) {
			return Rule{"changes.tsv", c.Line}
		}
	}
	return Rule{}
}

// noticeChange returns the rows of changes.tsv that account for the
// notices one of two answers raises and the other does not, taken one at a
// time as "∅ → notice" or "notice → ∅", the first row first; none unless
// rows account for each.
func (cl *classifier) noticeChange(a, b *parsedAnswer, from, to string) []Rule {
	onlyA, onlyB := cl.unmatchedNotices(a.notices, b.notices)
	var lines []string
	for _, n := range onlyA {
		lines = append(lines, n+" → ∅")
	}
	for _, n := range onlyB {
		lines = append(lines, "∅ → "+n)
	}
	var rs []Rule
	for _, l := range lines {
		r := cl.lineChange("notices", l, from, to)
		if r.Line == 0 {
			return nil
		}
		if !slices.Contains(rs, r) {
			rs = append(rs, r)
		}
	}
	return rs
}

// unmatchedNotices returns the notices of a and of b that the other's do
// not match: first by their text, then by their key.
func (cl *classifier) unmatchedNotices(a, b []string) (onlyA, onlyB []string) {
	onlyA, onlyB = a, slices.Clone(b)
	for _, same := range []func(x, y string) bool{
		func(x, y string) bool { return x == y },
		func(x, y string) bool { return cl.noticeKey(x) == cl.noticeKey(y) },
	} {
		var rest []string
		for _, x := range onlyA {
			if i := slices.IndexFunc(onlyB, func(y string) bool { return same(x, y) }); i >= 0 {
				onlyB = slices.Delete(onlyB, i, i+1)
				continue
			}
			rest = append(rest, x)
		}
		onlyA = rest
	}
	return onlyA, onlyB
}

// renameRows names the rows of the older of two targets as the newer names
// them: each row the row rewrites of rewrites.tsv that the pair crosses,
// applied in turn, rename to a row the newer shows takes that name, unless
// two rows would then share one. It returns them with a release change for
// each row it renamed, filed under the first rewrite that applied.
func (cl *classifier) renameRows(older, newer map[string]*shownRow, from, to string) (map[string]*shownRow, []Difference) {
	if len(cl.Eq.renames) == 0 || older == nil {
		return older, nil
	}
	name := map[string]string{} // older header -> its new name
	rule := map[string]Rule{}
	for h := range older {
		rel, rest, ok := strings.Cut(h, "  ")
		if !ok {
			continue
		}
		var first Rule
		for _, r := range cl.Eq.renames[rel] {
			if v := r.Pattern.ReplaceAllString(rest, r.Replace); spans(r.From, from, to) && v != rest {
				rest = v
				if first.Line == 0 {
					first = Rule{"rewrites.tsv", r.Line}
				}
			}
		}
		if nh := rel + "  " + rest; first.Line > 0 {
			if _, ok := newer[nh]; ok {
				name[h], rule[h] = nh, first
			}
		}
	}
	if len(name) == 0 {
		return older, nil
	}
	taken := map[string]int{}
	for h := range older {
		if nh, ok := name[h]; ok {
			taken[nh]++
		} else {
			taken[h]++
		}
	}
	renamed := map[string]*shownRow{}
	var out []Difference
	for _, h := range sortedKeys(older) {
		nh, ok := name[h]
		if !ok || taken[nh] > 1 {
			nh = h
		}
		renamed[nh] = older[h]
		if nh != h {
			out = append(out, Difference{From: from, To: to, Kind: KindRelease, Rule: rule[h], Line: h + " → " + nh})
		}
	}
	if len(renamed) != len(older) {
		return older, nil // a row kept its name where another took it
	}
	return renamed, out
}

// baselineDifferences lists the rows in only one baseline and classifies
// the columns of the rows in both.
func (cl *classifier) baselineDifferences(from, to string) []Difference {
	a, out := cl.renameRows(cl.baselines[from], cl.baselines[to], from, to)
	b := cl.baselines[to]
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
		out = append(out, cl.rowDifferences(h, a[h], b[h], from, to, [2]map[string]*shownRow{})...)
	}
	return out
}

// answerDifferences classifies the lines that differ between a case's
// answers on two neighboring targets.
// setups are the rows the case's setup changed on from and on to.
func (cl *classifier) answerDifferences(a, b *parsedAnswer, from, to string, setups [2]map[string]*shownRow) []Difference {
	var out []Difference
	add := func(kind, format string, args ...any) {
		out = append(out, Difference{From: from, To: to, Kind: kind, Line: fmt.Sprintf(format, args...)})
	}
	// outcome is the release change the result's line was filed under: the
	// older release refused the statement at another step, so the notices
	// it raised before it did follow from that change too.
	var outcome Rule
	// a line of the answer's own, which a release change may account for
	line := func(label, older, newer string) {
		d := Difference{From: from, To: to, Kind: KindReal, Line: label + ": " + older + " → " + newer}
		var rs []Rule
		switch {
		case label != "notices":
			if r := cl.lineChange(label, older+" → "+newer, from, to); r.Line > 0 {
				rs = []Rule{r}
			}
		case outcome.Line > 0:
			rs = []Rule{outcome}
		default:
			rs = cl.noticeChange(a, b, from, to)
		}
		if len(rs) > 0 {
			d.Kind, d.Rule, d.more = KindRelease, rs[0], rs[1:]
		}
		out = append(out, d)
		if label == "result" {
			outcome = d.Rule
		}
	}
	if a.result != b.result {
		line("result", describe(a), describe(b))
		if a.result == "ok" || b.result == "ok" {
			return out // the rows follow from the outcome
		}
	} else if a.result != "ok" {
		// A target that names no site (a release build) says nothing of
		// the precondition: the code alone stands for it.
		if a.site != b.site && a.site != "" && b.site != "" && !cl.samePrecondition(a, b, from, to) {
			add(KindReal, "site: %s → %s", a.site, b.site)
		} else {
			if a.site != b.site && a.site != "" && b.site != "" {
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
	} else {
		for _, f := range cl.Reported {
			if a.fields[f] != b.fields[f] {
				line(f, orNone(a.fields[f]), orNone(b.fields[f]))
			}
		}
	}
	// notices: their keys must agree; the rest of them, and where each came
	// from, is wording
	notices := func(a *parsedAnswer) string { return orNone(strings.Join(a.notices, "; ")) }
	switch {
	case cl.noticeKeys(a) != cl.noticeKeys(b):
		line("notices", notices(a), notices(b))
	case strings.Join(a.notices, "\n") != strings.Join(b.notices, "\n"):
		add(KindWording, "notices: %s → %s", notices(a), notices(b))
	case strings.Join(a.nsites, "") != strings.Join(b.nsites, ""):
		add(KindWording, "notice sites differ")
	}
	older, renamed := cl.renameRows(a.rows, b.rows, from, to)
	out = append(out, renamed...)
	setups[0], _ = cl.renameRows(setups[0], setups[1], from, to)
	for _, h := range unionKeys(older, b.rows) {
		ra, okA := older[h]
		rb, okB := b.rows[h]
		switch {
		case okA && okB && ra.mark == rb.mark:
			out = append(out, cl.rowDifferences(h, ra, rb, from, to, setups)...)
		case okA && okB:
			add(KindReal, "%s %s → %s %s", ra.mark, h, rb.mark, h)
		case okA:
			if setupOnOne(h, setups) {
				add(KindSetup, "%s %s (only on %s)", ra.mark, h, from)
				continue
			}
			if r := cl.change(h, ra, "", from, to, setups); r.Line > 0 {
				out = append(out, Difference{From: from, To: to, Kind: KindRelease, Rule: r, Line: fmt.Sprintf("%s %s (only on %s)", ra.mark, h, from)})
				continue
			}
			add(cl.rowKind(h, from, to), "%s %s (only on %s)", ra.mark, h, from)
		default:
			if setupOnOne(h, setups) {
				add(KindSetup, "%s %s (only on %s)", rb.mark, h, to)
				continue
			}
			if r := cl.change(h, rb, "", from, to, setups); r.Line > 0 {
				out = append(out, Difference{From: from, To: to, Kind: KindRelease, Rule: r, Line: fmt.Sprintf("%s %s (only on %s)", rb.mark, h, to)})
				continue
			}
			add(cl.rowKind(h, from, to), "%s %s (only on %s)", rb.mark, h, to)
		}
	}
	return out
}

// noticeKeys are the keys of an answer's notices, one a line.
func (cl *classifier) noticeKeys(a *parsedAnswer) string {
	keys := make([]string, len(a.notices))
	for i, n := range a.notices {
		keys[i] = cl.noticeKey(n)
	}
	return strings.Join(keys, "\n")
}

// noticeKey is the part of a notice that must agree: Classification's
// NoticeKey, or all of it.
func (cl *classifier) noticeKey(n string) string {
	if cl.NoticeKey == nil {
		return n
	}
	return cl.NoticeKey(n)
}

// setupOnOne reports whether a case's setup changed a row on only one of
// the two targets: the case's line about it is the setup's difference,
// which the setup's own entry in the difference file lists.
func setupOnOne(header string, setups [2]map[string]*shownRow) bool {
	_, a := setups[0][header]
	_, b := setups[1][header]
	return a != b
}

// rowKind is the kind of a row that only one target's answer shows: a
// baseline difference when the row is in only one of the two baselines,
// and real otherwise.
func (cl *classifier) rowKind(header, from, to string) string {
	h := timesSuffix.ReplaceAllString(header, "")
	inA := cl.inBaseline(from, header, h)
	inB := cl.inBaseline(to, header, h)
	if inA != inB {
		return KindBaseline
	}
	return KindReal
}

func (cl *classifier) inBaseline(t, header, bare string) bool {
	if _, ok := cl.baselines[t][header]; ok {
		return true
	}
	_, ok := cl.baselines[t][bare]
	return ok
}

// rowDifferences classifies the columns of a row both targets show.
func (cl *classifier) rowDifferences(header string, a, b *shownRow, from, to string, setups [2]map[string]*shownRow) []Difference {
	var out []Difference
	add := func(kind, format string, args ...any) {
		out = append(out, Difference{From: from, To: to, Kind: kind, Line: header + ": " + fmt.Sprintf(format, args...)})
	}
	// a column one target's row shows changed and the other's does not
	oneSide := func(row *shownRow, col, t, v string) {
		line := fmt.Sprintf("%s: shown only on %s: %s", col, t, v)
		if cl.ChangedOnOne {
			if r := cl.change(header, row, col, from, to, setups); r.Line > 0 {
				out = append(out, Difference{From: from, To: to, Kind: KindRelease, Rule: r, Line: header + ": " + line})
				return
			}
		}
		add(KindReal, "%s", line)
	}
	rel, _, _ := strings.Cut(header, "  ")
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
			r := cl.change(header, b, col, from, to, setups)
			same := false
			if r.Line == 0 {
				same, r = cl.equivalent(rel+"."+col, va, vb, from, to)
			}
			switch {
			case r.Line > 0:
				out = append(out, Difference{From: from, To: to, Kind: KindRelease, Rule: r,
					Line: header + ": " + fmt.Sprintf("%s: %s → %s", col, va, vb)})
			case same:
				add(KindRepresentation, "%s: %s ↔ %s", col, va, vb)
			case cl.Rendering != nil && cl.Rendering(rel, col, a.cols, b.cols):
				add(KindRendering, "%s: %s → %s", col, va, vb)
			default:
				add(KindReal, "%s: %s → %s", col, va, vb)
			}
		case okB:
			if old, ok := cl.Eq.newer[rel+"."+col]; ok && spans(cl.Eq.since[old], from, to) {
				_, oc, _ := strings.Cut(old, ".")
				seen[oc] = true
				if a.cols[oc] == vb {
					add(KindRenamedColumn, "%s → %s", oc, col)
				} else {
					add(KindReal, "%s: %s → %s: %s", oc, orNone(a.cols[oc]), col, vb)
				}
				continue
			}
			if !cl.columns[from][rel][col] {
				add(KindNewColumn, "%s", col)
			} else {
				oneSide(b, col, to, vb)
			}
		default:
			if n, ok := cl.Eq.renamed[rel+"."+col]; ok && spans(cl.Eq.since[rel+"."+col], from, to) {
				_, nc, _ := strings.Cut(n, ".")
				seen[nc] = true
				if n == "" || b.cols[nc] == va {
					add(KindRenamedColumn, "%s → %s", col, orNone(nc))
				} else {
					add(KindReal, "%s: %s → %s: %s", col, va, nc, orNone(b.cols[nc]))
				}
				continue
			}
			oneSide(a, col, from, va)
		}
	}
	return out
}

// equivalent reports whether representations.tsv declares two values of a
// column, or each side of two changes, equal, or whether rewrites.tsv
// rewrites the older into the newer on a pair that crosses its release:
// then it returns the first rewrite that did, a release change.
func (cl *classifier) equivalent(col, a, b, from, to string) (bool, Rule) {
	pairs := cl.Eq.values[col]
	var rws []Rewrite
	for _, r := range cl.Eq.rewrites[col] {
		if spans(r.From, from, to) {
			rws = append(rws, r)
		}
	}
	if pairs == nil && rws == nil {
		return false, Rule{}
	}
	var used []Rule
	same := func(x, y string) bool {
		if x == y || pairs[[2]string{x, y}] {
			return true
		}
		w := x
		for _, r := range rws {
			if v := r.Pattern.ReplaceAllString(w, r.Replace); v != w {
				w = v
				used = append(used, Rule{"rewrites.tsv", r.Line})
			}
		}
		return w == y
	}
	oa, na, okA := strings.Cut(a, " → ")
	ob, nb, okB := strings.Cut(b, " → ")
	ok := false
	if okA && okB {
		ok = same(oa, ob) && same(na, nb)
	} else {
		ok = same(a, b)
	}
	if !ok || len(used) == 0 {
		return ok, Rule{}
	}
	return true, used[0]
}

// samePrecondition reports whether two errors with one code come from one
// check: aliases.tsv pairs their sites, or one function raises both with
// the same message, or the engine says they do.
func (cl *classifier) samePrecondition(a, b *parsedAnswer, from, to string) bool {
	if r, ok := cl.Eq.aliases[[2]string{a.site, b.site}]; ok && spans(r, from, to) {
		return true
	}
	if function(a.site) == function(b.site) && a.message == b.message {
		return true // the function's sites were numbered again
	}
	code, _, _ := strings.Cut(strings.TrimPrefix(a.result, "ERROR "), ", ")
	return cl.SameCheck != nil && cl.SameCheck(code, a.site, b.site, from, to)
}

func describe(a *parsedAnswer) string {
	if a.result == "ok" || a.site == "" {
		return a.result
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

// DifferencesText writes the difference file: header, then the counted
// kinds' totals per pair of targets, in the chain's order, then the listed
// kinds' lines, the baselines' first and then each case's, under the case
// and its pair of targets.
func DifferencesText(header string, chain []string, ds []Difference) string {
	var b strings.Builder
	b.WriteString(header)
	pos := map[string]int{}
	for i, t := range chain {
		pos[t] = i
	}
	type pair struct{ from, to string }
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
	before := func(x, y pair) bool {
		return pos[x.from] < pos[y.from] || pos[x.from] == pos[y.from] && pos[x.to] < pos[y.to]
	}
	sort.Slice(pairs, func(i, j int) bool { return before(pairs[i], pairs[j]) })
	b.WriteString("#\n# releases  " + strings.Join([]string{KindReal, KindRendering, KindBaseline, KindWording, KindRepresentation, KindNewColumn, KindRenamedColumn, KindRelease, KindSetup}, " | ") + "\n")
	for _, p := range pairs {
		c := counts[p]
		fmt.Fprintf(&b, "# %s → %s  %d | %d | %d | %d | %d | %d | %d | %d | %d\n", p.from, p.to, c[KindReal], c[KindRendering], c[KindBaseline],
			c[KindWording], c[KindRepresentation], c[KindNewColumn], c[KindRenamedColumn], c[KindRelease], c[KindSetup])
	}
	type use struct {
		p    pair
		rule Rule
	}
	uses := map[use]int{}
	for _, d := range ds {
		if d.Kind == KindRelease {
			uses[use{pair{d.From, d.To}, d.Rule}]++
		}
	}
	if len(uses) > 0 {
		keys := make([]use, 0, len(uses))
		for k := range uses {
			keys = append(keys, k)
		}
		sort.Slice(keys, func(i, j int) bool {
			if keys[i].p != keys[j].p {
				return before(keys[i].p, keys[j].p)
			}
			if keys[i].rule.File != keys[j].rule.File {
				return keys[i].rule.File < keys[j].rule.File
			}
			return keys[i].rule.Line < keys[j].rule.Line
		})
		b.WriteString("#\n# release changes\n")
		for _, k := range keys {
			fmt.Fprintf(&b, "# %s → %s  %s  %d lines\n", k.p.from, k.p.to, k.rule, uses[k])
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
		if g := fmt.Sprintf("== %s  %s → %s", name, d.From, d.To); g != group {
			group = g
			b.WriteString("\n" + g + "\n")
		}
		fmt.Fprintf(&b, "%s: %s\n", d.Kind, strings.ReplaceAll(strings.TrimRight(d.Line, "\n"), "\n", "\n    "))
	}
	return b.String()
}
