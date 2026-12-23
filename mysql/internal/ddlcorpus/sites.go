package ddlcorpus

import (
	"fmt"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/bytebase/omni/enginetest/ddlcorpus"
	"github.com/bytebase/omni/mysql/internal/mysqlsource"
)

// A SiteRow is a row of sites/<release>.tsv: the places in one function
// of a release's source that raise one error.
type SiteRow struct {
	File string
	// Func is the function, or rule:<name> for the actions of a grammar
	// rule.
	Func  string
	Errno int    // 0 when the code is no constant
	Error string // the error's name, or for 0 the code's expression
	Count int    // how many places raise it
	// Frames are the trace frames an answer names the places by, or
	// mysqlsource.AnyFrame alone.
	Frames []string
	warns  bool
}

func (r SiteRow) key() string {
	return r.File + "\t" + r.Func + "\t" + strconv.Itoa(r.Errno) + "\t" + strconv.FormatBool(r.warns)
}

// An Answered is a refusal a case's answer names the site of.
type Answered struct {
	Case   string
	Target string
	Errno  int
	Frame  string // as mysqlsource.FrameKey writes it
}

// AnsweredSites reads the refusals the answers name a site for, on a
// release's targets. A debug build's crash is no raise, and is left out.
func AnsweredSites(old *ddlcorpus.Answers, release ddlcorpus.Version) []Answered {
	var out []Answered
	for id, byTarget := range old.Text {
		for target, text := range byTarget {
			tg, err := ddlcorpus.ParseTarget(target)
			if err != nil || tg.Release.Compare(release) != 0 {
				continue
			}
			var errno int
			for _, l := range strings.Split(text, "\n") {
				if r, ok := strings.CutPrefix(l, "result: ERROR "); ok {
					errno, _ = strconv.Atoi(r)
				}
				site, ok := strings.CutPrefix(l, "site: ")
				if !ok || errno == 0 {
					continue
				}
				if strings.HasPrefix(site, crashSite) {
					continue
				}
				out = append(out, Answered{Case: id, Target: target, Errno: errno, Frame: mysqlsource.FrameKey(site)})
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Case != out[j].Case {
			return out[i].Case < out[j].Case
		}
		return out[i].Target < out[j].Target
	})
	return out
}

// explains says whether a row is a site an answered refusal names.
func (r SiteRow) explains(a Answered) bool {
	if r.Errno != a.Errno && r.Errno != 0 {
		return false
	}
	return slices.Contains(r.Frames, a.Frame) || r.Errno != 0 && slices.Equal(r.Frames, []string{mysqlsource.AnyFrame})
}

// An Inventory is inventory.tsv: the source the corpus answers for, whose
// every site a case reaches or waivers.tsv waives.
type Inventory struct {
	rows []inventoryRow
}

type inventoryRow struct {
	line  int
	file  string // a path, or a directory ending in /
	funcs *regexp.Regexp
}

// LoadInventory reads dir's inventory.tsv.
func LoadInventory(dir string) (*Inventory, error) {
	inv := &Inventory{}
	err := ddlcorpus.ReadTSV(filepath.Join(dir, "inventory.tsv"), 3, func(line int, cells []string) error {
		re, err := regexp.Compile("^(?:" + cells[1] + ")$")
		if err != nil {
			return fmt.Errorf("inventory.tsv:%d: %v", line, err)
		}
		if cells[2] == "" {
			return fmt.Errorf("inventory.tsv:%d: say why the source is DDL's", line)
		}
		inv.rows = append(inv.rows, inventoryRow{line, cells[0], re})
		return nil
	})
	return inv, err
}

func (r inventoryRow) has(file, fn string) bool {
	if strings.HasSuffix(r.file, "/") {
		if !strings.HasPrefix(file, r.file) {
			return false
		}
	} else if file != r.file {
		return false
	}
	return r.funcs.MatchString(fn)
}

// GrammarFile is the grammar's path in the source, whose rules
// grammar.tsv's scope holds.
const GrammarFile = "sql/sql_yacc.yy"

// SiteRows are the rows of a release's sites file: the sites of the
// functions inventory.tsv names, of the grammar rules in grammar.tsv's
// scope, and of each function whose site an answer names, so that what a
// case reaches outside the inventory brings its function's other errors in,
// and each warning a strict sql_mode made the error an answer names.
// A site no answer could name, with neither a constant code nor a frame
// that places it, is left out; dropped counts them.
func SiteRows(sites []mysqlsource.Site, inv *Inventory, rules map[string]bool, answered []Answered) (rows []SiteRow, dropped int, used map[int]bool) {
	used = map[int]bool{}
	byKey := map[string]*SiteRow{}
	var all []*SiteRow
	for _, s := range sites {
		fn := s.Func
		if s.Rule != "" {
			fn = "rule:" + s.Rule
		}
		r := SiteRow{File: s.File, Func: fn, Errno: s.Errno, Error: s.Name, Frames: s.Frames, warns: s.Warns}
		if s.Errno == 0 {
			r.Error = s.Code
		}
		if prev, ok := byKey[r.key()]; ok {
			prev.Count++
			continue
		}
		r.Count = 1
		byKey[r.key()] = &r
		all = append(all, &r)
	}
	in := map[string]bool{} // file and function in scope
	for _, r := range all {
		for _, ir := range inv.rows {
			if ir.has(r.File, r.Func) {
				in[r.File+"\t"+r.Func] = true
				used[ir.line] = true
			}
		}
		if r.File == GrammarFile && rules[strings.TrimPrefix(r.Func, "rule:")] {
			in[r.File+"\t"+r.Func] = true
		}
	}
	// A refusal brings in the function its site names; one only a site
	// that could be anywhere explains brings in such sites alone.
	anywhere := map[*SiteRow]bool{}
	for _, a := range answered {
		placed := false
		for _, r := range all {
			if r.explains(a) && !slices.Equal(r.Frames, []string{mysqlsource.AnyFrame}) {
				in[r.File+"\t"+r.Func] = true
				anywhere[r] = true
				placed = true
			}
		}
		if placed {
			continue
		}
		for _, r := range all {
			if r.explains(a) {
				anywhere[r] = true
			}
		}
	}
	// A warning is in scope where an answer names it alone: most are
	// never errors.
	for _, r := range all {
		if (!in[r.File+"\t"+r.Func] || r.warns) && !anywhere[r] {
			continue
		}
		if r.Errno == 0 && (len(r.Frames) == 0 || slices.Equal(r.Frames, []string{mysqlsource.AnyFrame})) {
			dropped++
			continue
		}
		rows = append(rows, *r)
	}
	sort.Slice(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		if a.File != b.File {
			return a.File < b.File
		}
		if a.Func != b.Func {
			return a.Func < b.Func
		}
		return a.Errno < b.Errno
	})
	return rows, dropped, used
}

// UnusedInventory are the problems of inventory.tsv rows that name no
// function of any release's source: used holds the lines each release's
// SiteRows used.
func UnusedInventory(inv *Inventory, used ...map[int]bool) []string {
	var out []string
	for _, r := range inv.rows {
		if !slices.ContainsFunc(used, func(u map[int]bool) bool { return u[r.line] }) {
			out = append(out, fmt.Sprintf("inventory.tsv:%d: %s holds no site in any release's source", r.line, r.file))
		}
	}
	return out
}

// SitesText is a sites file.
func SitesText(release string, rows []SiteRow, dropped int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# The sites of MySQL %s's source in scope (inventory.tsv, grammar.tsv's rules, and the\n", release)
	fmt.Fprintf(&b, "# functions answers reach): file, function, errno, error, places, frames (%s: any).\n", mysqlsource.AnyFrame)
	fmt.Fprintf(&b, "# %d sites with neither a constant code nor a frame are left out.\n", dropped)
	for _, r := range rows {
		fmt.Fprintf(&b, "%s\t%s\t%d\t%s\t%d\t%s\n", r.File, r.Func, r.Errno, r.Error, r.Count, strings.Join(r.Frames, ", "))
	}
	return b.String()
}

// ParseSites reads a sites file.
func ParseSites(text string) ([]SiteRow, error) {
	var out []SiteRow
	for i, l := range strings.Split(text, "\n") {
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		c := strings.Split(l, "\t")
		if len(c) != 6 {
			return nil, fmt.Errorf("line %d: %d cells, want 6", i+1, len(c))
		}
		errno, err := strconv.Atoi(c[2])
		if err != nil {
			return nil, fmt.Errorf("line %d: errno %q", i+1, c[2])
		}
		count, err := strconv.Atoi(c[4])
		if err != nil {
			return nil, fmt.Errorf("line %d: places %q", i+1, c[4])
		}
		r := SiteRow{File: c[0], Func: c[1], Errno: errno, Error: c[3], Count: count}
		if c[5] != "" {
			r.Frames = strings.Split(c[5], ", ")
		}
		out = append(out, r)
	}
	return out, nil
}

// WaiverClasses are why a site may go unreached, the class a waiver names.
var WaiverClasses = map[string]string{
	"privilege":   "refuses a user without a privilege; the corpus runs as root",
	"setting":     "needs a server setting or option no target starts with",
	"engine":      "needs a storage engine, plugin or component the image lacks",
	"fault":       "needs a failure: memory, I/O, a lost or corrupt dictionary",
	"concurrency": "needs another session: a lock, a wait, a kill",
	"scope":       "raised for an object or statement outside the corpus",
	"internal":    "guards an invariant the server's own callers keep",
	"upgrade":     "needs data an older release wrote",
	"gap":         "a case could reach it; none does yet",
	"crash":       "a case reaches it, and the debug build dies there, so no trace names it",
}

// A Waiver is a waivers.tsv row: sites no case need reach.
type Waiver struct {
	Line     int
	File     string
	Func     string // "*" for any
	Errno    string // "*" for any
	Releases ddlcorpus.Range
	Class    string
	Note     string
}

func (w Waiver) exact() bool { return w.Func != "*" && w.Errno != "*" }

func (w Waiver) waives(release ddlcorpus.Version, r SiteRow) bool {
	return w.Releases.Has(release) && w.File == r.File && (w.Func == "*" || w.Func == r.Func) &&
		(w.Errno == "*" || w.Errno == strconv.Itoa(r.Errno))
}

// LoadWaivers reads dir's waivers.tsv.
func LoadWaivers(dir string) ([]Waiver, error) {
	var out []Waiver
	err := ddlcorpus.ReadTSV(filepath.Join(dir, "waivers.tsv"), 6, func(line int, c []string) error {
		rng, err := ddlcorpus.ParseRange(c[3])
		if err != nil {
			return fmt.Errorf("waivers.tsv:%d: %v", line, err)
		}
		if _, ok := WaiverClasses[c[4]]; !ok {
			return fmt.Errorf("waivers.tsv:%d: class %q is none of WaiverClasses", line, c[4])
		}
		if c[2] != "*" {
			if _, err := strconv.Atoi(c[2]); err != nil {
				return fmt.Errorf("waivers.tsv:%d: errno %q", line, c[2])
			}
		}
		if c[5] == "" && c[4] != "gap" {
			return fmt.Errorf("waivers.tsv:%d: say why", line)
		}
		out = append(out, Waiver{Line: line, File: c[0], Func: c[1], Errno: c[2], Releases: rng, Class: c[4], Note: c[5]})
		return nil
	})
	return out, err
}

// CheckSites holds a release's sites to its answers and the waivers: an
// answer names a site the file lists, and every site is reached or waived,
// but not both. took records, by waiver line, whether it waived a site.
func CheckSites(release ddlcorpus.Version, rows []SiteRow, answered []Answered, waivers []Waiver, took map[int]bool) []string {
	var out []string
	file := "sites/" + release.String() + ".tsv"
	reached := make([]string, len(rows)) // a case that reaches each row
	for _, a := range answered {
		explained := false
		for i, r := range rows {
			if r.explains(a) {
				explained = true
				if reached[i] == "" {
					reached[i] = a.Case + " on " + a.Target
				}
			}
		}
		if !explained {
			out = append(out, fmt.Sprintf("%s: %s's error %d at %s is no site %s lists: record the sites again", a.Target, a.Case, a.Errno, a.Frame, file))
		}
	}
	var gaps []string
	for i, r := range rows {
		waived := false
		for _, w := range waivers {
			if !w.waives(release, r) {
				continue
			}
			waived = true
			if reached[i] != "" {
				if w.exact() {
					out = append(out, fmt.Sprintf("waivers.tsv:%d: %s reaches %s %s %d", w.Line, reached[i], r.File, r.Func, r.Errno))
				}
				continue
			}
			took[w.Line] = true
		}
		if reached[i] == "" && !waived {
			gaps = append(gaps, fmt.Sprintf("\t%s\t%s\t%d\t%s", r.File, r.Func, r.Errno, r.Error))
		}
	}
	if len(gaps) > 0 {
		out = append(out, fmt.Sprintf("%s: no case reaches %d sites and waivers.tsv waives none of them:\n%s", file, len(gaps), strings.Join(gaps, "\n")))
	}
	return out
}

// UnusedWaivers are the problems of waivers that waived no site on any
// release.
func UnusedWaivers(waivers []Waiver, took map[int]bool) []string {
	var out []string
	for _, w := range waivers {
		if !took[w.Line] {
			out = append(out, fmt.Sprintf("waivers.tsv:%d: waives no unreached site (%s %s %s)", w.Line, w.File, w.Func, w.Errno))
		}
	}
	return out
}

// SitesFile is a release's sites file in the corpus.
func SitesFile(dir string, release ddlcorpus.Version) string {
	return filepath.Join(dir, "sites", release.String()+".tsv")
}

// FrameFile is the file part of a frame key: sql_table.cc.
func FrameFile(frame string) string {
	_, file, _ := strings.Cut(frame, " (")
	return path.Base(strings.TrimSuffix(file, ")"))
}
