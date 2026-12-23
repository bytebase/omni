package ddlcorpus

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/bytebase/omni/enginetest/ddlcorpus"
)

// The coverage check (design §3.4, §7): every (entry group, site) pair of an
// operation the cases run, at every depth of the release's reach, is seen in
// an answer of a case of an operation in that group, or waived. A guard
// removes a pair from the reach itself (§3.5). The check reads only
// committed files, so it needs no server.

// Tables is one release's operation table, as pg/internal/pgsource writes
// it under pg/testdata/ddl/<tag>.
type Tables struct {
	Release int
	Tag     string
	Group   map[string]string    // operation -> its entry group
	InScope map[string]bool      // operation -> in scope
	Guarded map[string][]string  // operation -> the guards that cut code it cannot run
	Reach   map[string][]Reached // entry group -> the sites it reaches
	Sites   map[string][]SiteRef // site name -> the sites of that name
	All     map[string]bool      // every site key of the release
	byKey   map[string]SiteRef   // site key -> the site
}

// A SiteRef is a site as the tables name it: its name and its formats.
type SiteRef struct {
	Name     string
	SQLState string // "" where a reach row names the site
	Via      string // how it raises (pgsource.Site.Via); "" where a reach row names it
	Formats  []string
	formats  []*regexp.Regexp
}

// Key is the site's identity within a release, as pgsource.Site.Key writes it.
func (s SiteRef) Key() string { return s.Name + "\t" + strings.Join(s.Formats, "\t") }

// A Reached is a site an entry group reaches, at the fewest calls.
type Reached struct {
	Site  SiteRef
	Depth int
}

// ReadTables reads every release's table under opsDir.
func ReadTables(opsDir string) (map[int]*Tables, *Guards, error) {
	dirs, err := os.ReadDir(opsDir)
	if err != nil {
		return nil, nil, err
	}
	guards, err := readGuards(filepath.Join(opsDir, "guards.tsv"))
	if err != nil {
		return nil, nil, err
	}
	out := map[int]*Tables{}
	for _, d := range dirs {
		var major, minor int
		if _, err := fmt.Sscanf(d.Name(), "REL_%d_%d", &major, &minor); err != nil {
			continue
		}
		t, err := readTables(filepath.Join(opsDir, d.Name()), major, d.Name())
		if err != nil {
			return nil, nil, err
		}
		for op, ids := range t.Guarded {
			for _, id := range ids {
				if _, ok := guards.Observable[id]; !ok {
					return nil, nil, fmt.Errorf("%s: %s names guard %q, which guards.tsv lacks", d.Name(), op, id)
				}
			}
		}
		out[major] = t
	}
	return out, guards, nil
}

// Guards are the guards of guards.tsv as the coverage check reads them.
type Guards struct {
	// Observable maps a guard to the line an answer's changes hold when
	// the code it cuts ran ("rewritten"), or to "" when no answer shows it.
	Observable map[string]string
}

// readGuards reads guards.tsv's identities and observables; pgsource reads
// the rest of it.
func readGuards(path string) (*Guards, error) {
	g := &Guards{Observable: map[string]string{}}
	err := readRows(path, 8, func(c []string) error {
		g.Observable[c[0]] = c[5]
		return nil
	})
	return g, err
}

// shows reports whether an answer's text holds an observable as a line of
// its own. A sequence's row does not count: the guards cut code that
// rewrites tables and their indexes (ATRewriteTables), and a sequence gets
// a new relfilenode from ALTER SEQUENCE's RESTART (ResetSequence), which an
// identity subcommand queues.
func shows(text, observable string) bool {
	sequence := false
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "~ ") || strings.HasPrefix(line, "≈ ") || strings.HasPrefix(line, "+ ") || strings.HasPrefix(line, "- ") {
			_, object, _ := strings.Cut(line, "  ")
			sequence = strings.HasPrefix(object, "sequence ")
			continue
		}
		if !sequence && strings.TrimSpace(line) == observable {
			return true
		}
	}
	return false
}

func readTables(dir string, release int, tag string) (*Tables, error) {
	t := &Tables{Release: release, Tag: tag, Group: map[string]string{}, InScope: map[string]bool{}, Guarded: map[string][]string{},
		Reach: map[string][]Reached{}, Sites: map[string][]SiteRef{}, All: map[string]bool{}, byKey: map[string]SiteRef{}}
	if err := ddlcorpus.ReadTSV(filepath.Join(dir, "operations.tsv"), 13, func(_ int, c []string) error {
		t.Group[c[0]] = c[4]
		t.InScope[c[0]] = c[5] == "yes"
		if c[10] != "" && c[10] != "-" {
			t.Guarded[c[0]] = strings.Split(c[10], ",")
		}
		return nil
	}); err != nil {
		return nil, err
	}
	if err := readRows(filepath.Join(dir, "sites.tsv"), 6, func(c []string) error {
		s := newSiteRef(c[0], c[6:])
		s.SQLState, s.Via = c[1], c[2]
		t.Sites[s.Name] = append(t.Sites[s.Name], s)
		t.All[s.Key()] = true
		t.byKey[s.Key()] = s
		return nil
	}); err != nil {
		return nil, err
	}
	if err := readRows(filepath.Join(dir, "reach.tsv"), 3, func(c []string) error {
		d, err := strconv.Atoi(c[1])
		if err != nil {
			return err
		}
		s := newSiteRef(c[2], c[3:])
		if known, ok := t.byKey[s.Key()]; ok {
			s = known
		}
		t.Reach[c[0]] = append(t.Reach[c[0]], Reached{Site: s, Depth: d})
		return nil
	}); err != nil {
		return nil, err
	}
	return t, nil
}

// readRows reads a table file of pg/testdata/ddl, whose rows have at least
// min cells, each unescaped.
func readRows(path string, min int, fn func(cells []string) error) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	for i, line := range strings.Split(string(b), "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		cells := strings.Split(line, "\t")
		if len(cells) < min {
			return fmt.Errorf("%s:%d: want at least %d cells, got %d", path, i+1, min, len(cells))
		}
		for j := range cells {
			cells[j] = unescapeCell(cells[j])
		}
		if err := fn(cells); err != nil {
			return fmt.Errorf("%s:%d: %w", path, i+1, err)
		}
	}
	return nil
}

func unescapeCell(s string) string {
	if !strings.Contains(s, `\`) {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] != '\\' || i+1 == len(s) {
			b.WriteByte(s[i])
			continue
		}
		i++
		switch s[i] {
		case 't':
			b.WriteByte('\t')
		case 'n':
			b.WriteByte('\n')
		case 'r':
			b.WriteByte('\r')
		default:
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

func newSiteRef(name string, formats []string) SiteRef {
	s := SiteRef{Name: name, Formats: formats}
	for _, f := range formats {
		s.formats = append(s.formats, formatRegexp(f))
	}
	return s
}

// raises reports whether the site can raise message.
func (s SiteRef) raises(message string) bool {
	if len(s.formats) == 0 {
		return true // a message computed at run time
	}
	for _, re := range s.formats {
		if re.MatchString(message) {
			return true
		}
	}
	return false
}

// answerSite reads the site and message of an answer's error; ok is false
// for an answer that succeeded.
func answerSite(text string) (name, message string, ok bool) {
	lines := strings.Split(text, "\n")
	for i, l := range lines {
		if v, found := strings.CutPrefix(l, "site: "); found {
			if j := strings.LastIndex(v, " ("); j >= 0 {
				v = v[:j]
			}
			name, ok = v, true
		}
		if v, found := strings.CutPrefix(l, "message: "); found {
			msg := []string{v}
			for _, c := range lines[i+1:] {
				cont, more := strings.CutPrefix(c, "         ")
				if !more {
					break
				}
				msg = append(msg, cont)
			}
			message = strings.Join(msg, "\n")
		}
	}
	return name, message, ok
}

// siteLine is an answer's site line, less its label.
func siteLine(text string) string {
	for _, l := range strings.Split(text, "\n") {
		if v, ok := strings.CutPrefix(l, "site: "); ok {
			return v
		}
	}
	return ""
}

// sitesOf returns the keys of the sites an answer's error came from: the
// sites of its name that can raise its message.
// Credits says, for a trial's report, what an answer's site would cover
// for a case of op: a pair of op's entry group, a site of a shared group the
// group enters, or nothing (another group's site, or a site outside the
// inventory). site is the name the answer gives.
func (t *Tables) Credits(op, site string) string {
	if Interaction(op) {
		var parts []string
		for _, o := range operationsOf(op) {
			parts = append(parts, t.Credits(o, site))
		}
		return strings.Join(parts, "; ") + "; credited when one group alone reaches it"
	}
	group, ok := t.Group[op]
	if !ok {
		return "no entry group"
	}
	if len(t.Sites[site]) == 0 {
		return "outside the inventory"
	}
	for _, rs := range t.Reach[group] {
		if rs.Site.Name == site {
			return fmt.Sprintf("%s's own, depth %d", group, rs.Depth)
		}
	}
	for _, rs := range t.Reach[group] {
		if !strings.HasPrefix(rs.Site.Name, "@") {
			continue
		}
		for _, p := range t.Reach[rs.Site.Name] {
			if p.Site.Name == site {
				return rs.Site.Name + "'s"
			}
		}
	}
	return "not in " + group + "'s reach"
}

func (t *Tables) sitesOf(text string) []string {
	name, message, ok := answerSite(text)
	if !ok {
		return nil
	}
	var keys []string
	for _, s := range t.Sites[name] {
		if s.raises(message) {
			keys = append(keys, s.Key())
		}
	}
	return keys
}

// A Waiver takes a pair out of coverage, for a reason (design §7).
type Waiver struct {
	// Group is an entry group, * for every group, or "~" and a regular
	// expression the groups it takes match (~^AlterTable for every ALTER
	// TABLE subcommand).
	Group string
	// Site is a site's name, "via:" and a way of raising ("via:elog") for
	// every site that raises that way, or * for every site; a pattern then
	// narrows the last two.
	Site string
	// Format is one of the site's formats, "" for all of them, or "~" and
	// a regular expression one of them matches.
	Format string
	// Releases are the releases it takes, every one when written empty: a
	// site one release reaches and another cannot (the persistence 15 gave
	// an identity column's sequence) is waived only where it cannot.
	Releases ddlcorpus.Range
	Reason   string
	Note     string
	Line     int
	pattern  *regexp.Regexp
	groups   *regexp.Regexp
}

// waiverReasons are the reasons a pair may be waived for (design §7):
// internal is an elog(ERROR) check of what PostgreSQL itself keeps true,
// such as a syscache lookup of an OID it has just resolved.
var waiverReasons = map[string]bool{
	"session": true, "permissions": true, "data": true, "out-of-scope": true, "unreachable": true, "outside": true,
	"internal": true,
}

// ReadWaivers reads waivers.tsv in a corpus directory; none is no waivers.
func ReadWaivers(dir string) ([]Waiver, error) {
	path := filepath.Join(dir, "waivers.tsv")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil, nil
	}
	var out []Waiver
	err := ddlcorpus.ReadTSV(path, 6, func(line int, c []string) error {
		if !waiverReasons[c[4]] {
			return fmt.Errorf("reason %q is not one of session, permissions, data, out-of-scope, unreachable, outside, internal", c[4])
		}
		rs, err := ddlcorpus.ParseRange(c[3])
		if err != nil {
			return err
		}
		w := Waiver{Group: c[0], Site: c[1], Format: c[2], Releases: rs, Reason: c[4], Note: c[5], Line: line}
		if expr, ok := strings.CutPrefix(w.Format, "~"); ok {
			re, err := regexp.Compile(expr)
			if err != nil {
				return err
			}
			w.pattern = re
		}
		if expr, ok := strings.CutPrefix(w.Group, "~"); ok {
			re, err := regexp.Compile(expr)
			if err != nil {
				return err
			}
			w.groups = re
		}
		if strings.HasPrefix(w.Site, "via:") && w.Group != "*" {
			return fmt.Errorf("a waiver of every site raised %s takes every group (*)", w.Site)
		}
		if (w.Site == "*" || strings.HasPrefix(w.Site, "via:")) && w.pattern == nil {
			return fmt.Errorf("a waiver of %s names a pattern (~regexp) of the formats it takes", w.Site)
		}
		out = append(out, w)
		return nil
	})
	return out, err
}

func (w Waiver) covers(release int, group string, s SiteRef) bool {
	return w.Releases.Has(versionOf(release)) && w.takesGroup(group) && w.takesSite(s)
}

func (w Waiver) takesGroup(group string) bool {
	switch {
	case w.Group == "*":
		return true
	case w.groups != nil:
		return w.groups.MatchString(group)
	}
	return w.Group == group
}

func (w Waiver) takesSite(s SiteRef) bool {
	if via, ok := strings.CutPrefix(w.Site, "via:"); ok {
		if s.Via != via {
			return false
		}
	} else if w.Site != "*" && w.Site != s.Name && w.Site != function(s.Name) {
		// A function's name takes each of its sites, those named with
		// an ordinal (coerce_record_to_complex#2) included.
		return false
	}
	if w.Format == "" {
		return true
	}
	formats := s.Formats
	if len(formats) == 0 {
		// A site whose message is no literal has no format, and an empty
		// format takes every site of the function: ~^$ takes it alone.
		formats = []string{""}
	}
	for _, f := range formats {
		if w.pattern != nil && w.pattern.MatchString(f) || f == w.Format {
			return true
		}
	}
	return false
}

// An OutsideSite is a site outside the inventory that an answer may show
// (design §3.1): a check of the rows a case's setup wrote, which runs in
// code no DDL operation's reach walks, such as a foreign key's trigger.
type OutsideSite struct {
	Function string // the raising function, without an ordinal
	File     string // its file's base name, as an answer's site line writes it
	Reason   string
	Note     string
	Line     int
}

// ReadOutside reads outside.tsv in a corpus directory; none is no entry.
func ReadOutside(dir string) ([]OutsideSite, error) {
	path := filepath.Join(dir, "outside.tsv")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil, nil
	}
	var out []OutsideSite
	err := ddlcorpus.ReadTSV(path, 4, func(line int, c []string) error {
		if c[2] != "data" && c[2] != "catalog-key" {
			return fmt.Errorf("reason %q: a site outside the inventory is listed only as a check of rows (data) or a catalog's unique index (catalog-key); an input check's file joins pgsource's ddlFiles", c[2])
		}
		out = append(out, OutsideSite{Function: c[0], File: c[1], Reason: c[2], Note: c[3], Line: line})
		return nil
	})
	return out, err
}

// outsideSite reads an answer's site line, "name (file)", as the function
// and file an OutsideSite names.
func outsideSite(text string) (fn, file string) {
	v := siteLine(text)
	if i := strings.LastIndex(v, " ("); i >= 0 && strings.HasSuffix(v, ")") {
		return function(v[:i]), v[i+2 : len(v)-1]
	}
	return function(v), ""
}

// Coverage is what the coverage check found.
type Coverage struct {
	// Problems fail the check: a stale waiver, a case whose operation has
	// no entry group.
	Problems []string
	// Uncovered lists, per release and entry group the cases run, each
	// pair no answer shows and no waiver takes.
	Uncovered []GroupCoverage
}

// GroupCoverage is one entry group's coverage on one release.
type GroupCoverage struct {
	Release int
	Group   string
	Pairs   int // the pairs its reach holds
	Seen    int
	Waived  int
	Missing []Reached
}

// CheckCoverage checks the committed answers against each release's reach
// and the waivers. It is also the inventory check (design §3.1, §7): an
// answer whose site is in no file of the release's sites table fails it,
// unless outside lists the site as a check of rows, and an entry of outside
// that no answer shows fails it too.
func CheckCoverage(c *Corpus, dir string, tables map[int]*Tables, guards *Guards, waivers []Waiver, outsideSites []OutsideSite) (*Coverage, error) {
	answers, err := ReadAnswers(dir)
	if err != nil {
		return nil, err
	}
	cases := map[int][]Generated{}
	for _, r := range Releases {
		path := objectsPath(dir, r)
		if tables[r] == nil {
			continue
		}
		if _, err := os.Stat(path); err != nil {
			continue
		}
		objs, err := ReadObjects(path)
		if err != nil {
			return nil, err
		}
		if cases[r], err = c.Generate(r, objs); err != nil {
			return nil, err
		}
	}
	return coverage(answers.Text, cases, tables, guards, waivers, outsideSites), nil
}

// TryCoverage is the coverage of the groups a trial's cases run (design
// §6.3), on the releases it ran, from its answers alone: what a recording
// of every case would leave uncovered in those groups if their other cases
// were dropped. A trial of all of a group's cases reads its real state.
func TryCoverage(recs []*Recording, tables map[int]*Tables, guards *Guards, waivers []Waiver, outsideSites []OutsideSite) *Coverage {
	text := map[string]map[string]string{}
	cases := map[int][]Generated{}
	for _, rec := range recs {
		cases[rec.Release] = rec.Cases
		for id, a := range rec.Answers {
			if text[id] == nil {
				text[id] = map[string]string{}
			}
			text[id][targetName(rec.Release)] = a.Text()
		}
	}
	cov := coverage(text, cases, tables, guards, waivers, outsideSites)
	// Only the waivers an answer contradicts speak of the trial; one that no
	// group reaches is the full replay's to report.
	var problems []string
	for _, p := range cov.Problems {
		if !strings.Contains(p, ": no release has the site") && !strings.Contains(p, ": no group ") && !strings.Contains(p, ": no answer shows ") {
			problems = append(problems, p)
		}
	}
	cov.Problems = problems
	return cov
}

// coverage is the check of CheckCoverage over each release's generated
// cases and their answers (case id -> release -> text).
func coverage(answers map[string]map[string]string, casesBy map[int][]Generated, tables map[int]*Tables, guards *Guards, waivers []Waiver, outsideSites []OutsideSite) *Coverage {
	cov := &Coverage{}
	outside := map[string][]string{}               // release and unlisted site -> the cases
	shown := map[int]bool{}                        // outside.tsv entries an answer shows
	used := map[int]bool{}                         // waivers that took a pair
	seenBy := map[int]map[string]map[string]bool{} // release -> group -> site keys
	for _, r := range Releases {
		t := tables[r]
		cases, ok := casesBy[r]
		if t == nil || !ok {
			continue
		}
		seen := map[string]map[string]bool{}
		seenBy[r] = map[string]map[string]bool{}
		credit := func(group, k string) {
			if seen[group] == nil {
				seen[group] = map[string]bool{}
			}
			if seenBy[r][group] == nil {
				seenBy[r][group] = map[string]bool{}
			}
			seen[group][k] = true
			seenBy[r][group][k] = true
		}
		reachKeys := map[string]map[string]bool{}
		reaches := func(group, k string) bool {
			if reachKeys[group] == nil {
				reachKeys[group] = map[string]bool{}
				for _, rs := range t.Reach[group] {
					reachKeys[group][rs.Site.Key()] = true
				}
			}
			return reachKeys[group][k]
		}
		interactions := map[string]bool{} // sites interaction cases show, which shared groups count
		for _, g := range cases {
			text := answers[g.ID][targetName(r)]
			if name, _, ok := answerSite(text); ok && len(t.Sites[name]) == 0 {
				fn, file := outsideSite(text)
				listed := false
				for i, o := range outsideSites {
					if o.Function == fn && o.File == file {
						listed = true
						shown[i] = true
					}
				}
				if !listed {
					k := fmt.Sprintf("PostgreSQL %d: %s", r, siteLine(text))
					outside[k] = append(outside[k], g.ID)
				}
			}
			if Interaction(g.Op) {
				// A site is credited to the one operation named whose group
				// reaches it, and to none when more do (design §5.1): only
				// then can the case's answer come from another subcommand.
				var groups []string
				for _, op := range operationsOf(g.Op) {
					group, ok := t.Group[op]
					if !ok {
						cov.Problems = append(cov.Problems, fmt.Sprintf("PostgreSQL %d: %s's operation %q has no entry group", r, g.ID, op))
						continue
					}
					if !slices.Contains(groups, group) {
						groups = append(groups, group)
					}
				}
				for _, k := range t.sitesOf(text) {
					interactions[k] = true
					var reaching []string
					for _, group := range groups {
						if reaches(group, k) {
							reaching = append(reaching, group)
						}
					}
					if len(reaching) == 1 {
						credit(reaching[0], k)
					}
				}
				continue
			}
			group, ok := t.Group[g.Op]
			if !ok {
				cov.Problems = append(cov.Problems, fmt.Sprintf("PostgreSQL %d: %s's operation %q has no entry group", r, g.ID, g.Op))
				continue
			}
			if seen[group] == nil {
				seen[group] = map[string]bool{}
			}
			if seenBy[r][group] == nil {
				seenBy[r][group] = map[string]bool{}
			}
			for _, k := range t.sitesOf(text) {
				seen[group][k] = true
				seenBy[r][group][k] = true
			}
			for _, id := range t.Guarded[g.Op] {
				if o := guards.Observable[id]; o != "" && shows(text, o) {
					cov.Problems = append(cov.Problems, fmt.Sprintf("PostgreSQL %d: %s shows %q, the code guard %s cuts from %s", r, g.ID, o, id, g.Op))
				}
			}
		}
		// A shared group (design §3.4) is covered by every case's answers,
		// and a group enters it when one of its own shows a site of it.
		all := map[string]bool{}
		for k := range interactions {
			all[k] = true
		}
		for _, keys := range seen {
			for k := range keys {
				all[k] = true
			}
		}
		groups := make([]string, 0, len(seen))
		for g := range seen {
			groups = append(groups, g)
		}
		for _, g := range groups {
			for _, rs := range t.Reach[g] {
				if shared := rs.Site.Name; strings.HasPrefix(shared, "@") && seen[shared] == nil {
					seen[shared] = all
					groups = append(groups, shared)
				}
			}
		}
		sort.Strings(groups)
		pools := map[string]map[string]bool{}
		shows := func(g string, rs Reached) bool {
			if !strings.HasPrefix(rs.Site.Name, "@") {
				return seen[g][rs.Site.Key()]
			}
			pool := pools[rs.Site.Name]
			if pool == nil {
				pool = map[string]bool{}
				for _, p := range t.Reach[rs.Site.Name] {
					pool[p.Site.Key()] = true
				}
				pools[rs.Site.Name] = pool
			}
			for k := range seen[g] {
				if pool[k] {
					return true
				}
			}
			return false
		}
		for _, g := range groups {
			gc := GroupCoverage{Release: r, Group: g, Pairs: len(t.Reach[g])}
			for _, rs := range t.Reach[g] {
				if shows(g, rs) {
					gc.Seen++
					continue
				}
				waived := false
				for i, w := range waivers {
					if w.covers(r, g, rs.Site) {
						waived = true
						used[i] = true
					}
				}
				if waived {
					gc.Waived++
				} else {
					gc.Missing = append(gc.Missing, rs)
				}
			}
			cov.Uncovered = append(cov.Uncovered, gc)
		}
	}
	// A waiver goes stale when an answer of its group on a release it
	// takes shows its site, or when no release it takes has the site (for
	// a waiver of every group) or no group it takes reaches it. An answer
	// showing a site an internal waiver takes is a statement that reached a
	// check PostgreSQL meant no statement to reach, which a person reads.
	for _, w := range waivers {
		known := false
		for r, t := range tables {
			if !w.Releases.Has(versionOf(r)) {
				continue
			}
			if w.Group == "*" {
				for _, refs := range t.Sites {
					for _, s := range refs {
						known = known || w.takesSite(s)
					}
				}
				continue
			}
			for g, rows := range t.Reach {
				for _, rs := range rows {
					known = known || w.covers(r, g, rs.Site)
				}
			}
		}
		if !known && w.Group == "*" {
			cov.Problems = append(cov.Problems, fmt.Sprintf("waivers.tsv:%d: no release has the site %s %q", w.Line, w.Site, w.Format))
		} else if !known {
			cov.Problems = append(cov.Problems, fmt.Sprintf("waivers.tsv:%d: no group %s reaches the site %s %q", w.Line, w.Group, w.Site, w.Format))
		}
		for r, groups := range seenBy {
			for group, keys := range groups {
				for k := range keys {
					if s, ok := tables[r].byKey[k]; ok && w.covers(r, group, s) {
						cov.Problems = append(cov.Problems, fmt.Sprintf("waivers.tsv:%d: waives %s for %s, and an answer of that group on PostgreSQL %d shows it", w.Line, s.Name, group, r))
					}
				}
			}
		}
	}
	for _, k := range sortedKeys(outside) {
		ids := outside[k]
		cov.Problems = append(cov.Problems, fmt.Sprintf("%s, in %d cases (%s): the site is in no file of the inventory; add its file to pgsource's ddlFiles if it checks the statement's input, or list it in outside.tsv if it checks rows", k, len(ids), ids[0]))
	}
	for i, o := range outsideSites {
		if !shown[i] {
			cov.Problems = append(cov.Problems, fmt.Sprintf("outside.tsv:%d: no answer shows %s (%s)", o.Line, o.Function, o.File))
		}
	}
	cov.Problems = dedupeStrings(cov.Problems)
	return cov
}

// Report writes the uncovered pairs, deepest last.
func (gc GroupCoverage) Report() string {
	missing := append([]Reached(nil), gc.Missing...)
	sort.SliceStable(missing, func(i, j int) bool { return missing[i].Depth < missing[j].Depth })
	var b strings.Builder
	fmt.Fprintf(&b, "PostgreSQL %d, %s: %d pairs, %d seen, %d waived, %d uncovered", gc.Release, gc.Group, gc.Pairs, gc.Seen, gc.Waived, len(missing))
	for _, m := range missing {
		fmt.Fprintf(&b, "\n  %d %s: %s", m.Depth, m.Site.Name, strings.Join(m.Site.Formats, " | "))
	}
	return b.String()
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
