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
	"testing"

	"github.com/bytebase/omni/enginetest"
)

// Sites holds a corpus's answers to the places in each release's source that
// raise an error, which sites/<release>.tsv lists: every site in scope is one
// a case's answer names, or waivers.tsv waives it, and every site an answer
// names is one the file lists. In scope are the functions inventory.tsv
// names, those whose site an answer names, and those the engine says are
// (SiteRow.InScope).
type Sites struct {
	Dir      string
	Releases []Version // those whose source is read
	Engine   string    // the engine as the files' headers name it
	// Scope is what InScope says is in scope, as the headers name it; "" for
	// an engine that sets it on no row.
	Scope string
	// Read reads the places in a release's source that raise an error, a row
	// for each.
	Read func(t testing.TB, release Version) ([]SiteRow, error)
	// Frame is what an answer's site names, as the rows' Frames write it, and
	// false for a site that is no raise, as a crash's.
	Frame func(site string) (string, bool)
	// Waivers are the classes a row of waivers.tsv names, as LoadWaivers takes
	// them.
	Waivers map[string]string
}

// A SiteRow is a row of sites/<release>.tsv: the places in one function
// of a release's source that raise one error.
type SiteRow struct {
	File string
	// Func is the function, or what stands for one, as rule:<name> for the
	// actions of a grammar rule.
	Func  string
	Errno int    // 0 when the code is no constant
	Error string // the error's name, or for 0 the code's expression
	Count int    // how many places raise it; a row Read returns is one
	// Frames are what an answer names the places by: a function and its file,
	// as "open_table (sql_base.cc)", of each frame that can; NoFrame among them
	// where the error can come with none; or AnyFrame alone.
	Frames []string
	// Warns says the places push a warning, which some setting makes an error.
	// Such a row is listed only where an answer names it. InScope puts the
	// function in scope with no row of inventory.tsv. A file holds neither.
	Warns, InScope bool
}

const (
	// AnyFrame stands for every frame: the row's places are ones no reader of
	// the source can tell the frame of.
	AnyFrame = "*"
	// NoFrame is the site of a refusal for which the server names no place. It
	// says that some row of its error with NoFrame, or AnyFrame, was reached.
	NoFrame = "none"
)

func (r SiteRow) key() string {
	return r.File + "\t" + r.Func + "\t" + strconv.Itoa(r.Errno) + "\t" + strconv.FormatBool(r.Warns)
}

// function is the function in its file.
func (r SiteRow) function() string { return r.File + "\t" + r.Func }

// anywhere reports whether an answer can name the row's places by any frame.
func (r SiteRow) anywhere() bool { return slices.Equal(r.Frames, []string{AnyFrame}) }

// An answered is a refusal a case's answer names the site of.
type answered struct {
	Case   string
	Target string
	Errno  int
	Frame  string // as Sites.Frame writes it
}

// answered reads the refusals the answers name a site for, on a release's
// targets.
func (s *Sites) answered(old *Answers, release Version) []answered {
	var out []answered
	for id, byTarget := range old.Text {
		for target, text := range byTarget {
			tg, err := ParseTarget(target)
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
				if frame, ok := s.Frame(site); ok {
					out = append(out, answered{Case: id, Target: target, Errno: errno, Frame: frame})
				}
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
func (r SiteRow) explains(a answered) bool {
	if r.Errno != a.Errno && (r.Errno != 0 || a.Frame == NoFrame) {
		return false
	}
	return slices.Contains(r.Frames, a.Frame) || r.Errno != 0 && r.anywhere()
}

// An inventoryRow is a row of inventory.tsv: source the corpus answers for,
// whose every site a case reaches or waivers.tsv waives.
type inventoryRow struct {
	line  int
	file  string // a path, or a directory ending in /
	funcs *regexp.Regexp
}

// loadInventory reads dir's inventory.tsv.
func loadInventory(dir string) ([]inventoryRow, error) {
	var inv []inventoryRow
	err := ReadTSV(filepath.Join(dir, "inventory.tsv"), 3, func(line int, cells []string) error {
		re, err := regexp.Compile("^(?:" + cells[1] + ")$")
		if err != nil {
			return fmt.Errorf("inventory.tsv:%d: %v", line, err)
		}
		if cells[2] == "" {
			return fmt.Errorf("inventory.tsv:%d: say why the source is DDL's", line)
		}
		inv = append(inv, inventoryRow{line, cells[0], re})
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

// siteRows are the rows of a release's sites file, of the places in its
// source: the sites of the functions inventory.tsv names, of those InScope
// marks, and of each function whose site an answer names, so that what a
// case reaches outside the inventory brings its function's other errors in,
// and each warning a setting made the error an answer names. A site no
// answer could name, with neither a constant code nor a frame that places
// it, is left out; dropped counts them. used holds the lines of
// inventory.tsv that name a function of the source.
func siteRows(places []SiteRow, inv []inventoryRow, refusals []answered) (rows []SiteRow, dropped int, used map[int]bool) {
	used = map[int]bool{}
	byKey := map[string]*SiteRow{}
	in := map[string]bool{} // the functions in scope
	var all []*SiteRow
	for _, r := range places {
		if r.InScope {
			in[r.function()] = true
		}
		if prev, ok := byKey[r.key()]; ok {
			prev.Count++
			prev.Frames = eitherFrame(prev.Frames, r.Frames)
			continue
		}
		r.Count = 1
		byKey[r.key()] = &r
		all = append(all, &r)
	}
	for _, r := range all {
		for _, ir := range inv {
			if ir.has(r.File, r.Func) {
				in[r.function()] = true
				used[ir.line] = true
			}
		}
	}
	// A refusal brings in the function its site names; one that names none,
	// or that only a site that could be anywhere explains, brings in the
	// sites that explain it alone.
	anywhere := map[*SiteRow]bool{}
	for _, a := range refusals {
		placed := false
		for _, r := range all {
			if a.Frame != NoFrame && r.explains(a) && !r.anywhere() {
				in[r.function()] = true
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
		if (!in[r.function()] || r.Warns) && !anywhere[r] {
			continue
		}
		if r.Errno == 0 && !slices.ContainsFunc(r.Frames, func(f string) bool { return f != AnyFrame && f != NoFrame }) {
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

// eitherFrame are the frames of two places of one row.
func eitherFrame(a, b []string) []string {
	if slices.Contains(a, AnyFrame) || slices.Contains(b, AnyFrame) {
		return []string{AnyFrame}
	}
	out := slices.Clone(a)
	for _, f := range b {
		if !slices.Contains(out, f) {
			out = append(out, f)
		}
	}
	return out
}

// unusedInventory are the problems of inventory.tsv rows that name no
// function of any release's source: used holds the lines each release's
// siteRows used.
func unusedInventory(inv []inventoryRow, used []map[int]bool) []string {
	var out []string
	for _, r := range inv {
		if !slices.ContainsFunc(used, func(u map[int]bool) bool { return u[r.line] }) {
			out = append(out, fmt.Sprintf("inventory.tsv:%d: %s holds no site in any release's source", r.line, r.file))
		}
	}
	return out
}

// text is a release's sites file.
func (s *Sites) text(release Version, rows []SiteRow, dropped int) string {
	scope := "inventory.tsv and the"
	if s.Scope != "" {
		scope = "inventory.tsv, " + s.Scope + ", and the"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# The sites of %s %s's source in scope (%s\n", s.Engine, release, scope)
	fmt.Fprintf(&b, "# functions answers reach): file, function, errno, error, places, frames (%s: any).\n", AnyFrame)
	fmt.Fprintf(&b, "# %d sites with neither a constant code nor a frame are left out.\n", dropped)
	for _, r := range rows {
		fmt.Fprintf(&b, "%s\t%s\t%d\t%s\t%d\t%s\n", r.File, r.Func, r.Errno, r.Error, r.Count, strings.Join(r.Frames, ", "))
	}
	return b.String()
}

// parseSites reads a sites file.
func parseSites(text string) ([]SiteRow, error) {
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

// checkSites holds a release's sites to its answers and the waivers: an
// answer names a site the file lists, and every site is reached or waived,
// but not both. took records, by waiver line, whether it waived a site.
func checkSites(release Version, rows []SiteRow, refusals []answered, waivers []Waiver, took map[int]bool) []string {
	var out []string
	file := "sites/" + release.String() + ".tsv"
	sites := make([]Site, len(rows))
	for i, r := range rows {
		sites[i] = Site{File: r.File, Func: r.Func, Errno: r.Errno, Error: r.Error}
	}
	for _, a := range refusals {
		explained := false
		for i, r := range rows {
			if r.explains(a) {
				explained = true
				if sites[i].Reached == "" {
					sites[i].Reached = a.Case + " on " + a.Target
				}
			}
		}
		if !explained {
			out = append(out, fmt.Sprintf("%s: %s's error %d at %s is no site %s lists: record the sites again", a.Target, a.Case, a.Errno, a.Frame, file))
		}
	}
	return append(out, CheckWaivers(file, release, sites, waivers, took)...)
}

// path is a release's sites file.
func (s *Sites) path(release Version) string {
	return filepath.Join(s.Dir, "sites", release.String()+".tsv")
}

// Check holds the answers to the sites files. A recording (OMNI_RECORD=1)
// reads each release's source again and writes its file; a verify run
// (OMNI_RECORD=verify) reads it, fails where the committed file differs, and
// then checks as a replay does.
func (s *Sites) Check(t testing.TB, answers *Answers) {
	t.Helper()
	inv, err := loadInventory(s.Dir)
	if err != nil {
		t.Fatal(err)
	}
	if enginetest.Recording(t) {
		s.record(t, inv, answers)
		if !enginetest.Verifying(t) {
			return
		}
	}
	waivers, err := LoadWaivers(s.Dir, s.Waivers)
	if err != nil {
		t.Fatal(err)
	}
	took := map[int]bool{}
	checked := 0
	for _, release := range s.Releases {
		refusals := s.answered(answers, release)
		b, err := os.ReadFile(s.path(release))
		if os.IsNotExist(err) {
			if len(refusals) > 0 {
				t.Errorf("%s: no sites file; record it", release)
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		rows, err := parseSites(string(b))
		if err != nil {
			t.Fatalf("sites/%s.tsv: %v", release, err)
		}
		checked++
		for _, p := range checkSites(release, rows, refusals, waivers, took) {
			t.Error(p)
		}
	}
	if checked == len(s.Releases) {
		for _, p := range UnusedWaivers(waivers, took) {
			t.Error(p)
		}
	}
}

// record reads each release's source and writes its sites file, or in a
// verify run holds the committed one to it.
func (s *Sites) record(t testing.TB, inv []inventoryRow, answers *Answers) {
	t.Helper()
	var used []map[int]bool
	for _, release := range s.Releases {
		places, err := s.Read(t, release)
		if err != nil {
			t.Fatalf("%s: %v", release, err)
		}
		rows, dropped, u := siteRows(places, inv, s.answered(answers, release))
		used = append(used, u)
		text := s.text(release, rows, dropped)
		if enginetest.Verifying(t) {
			// A verify run writes nothing: the committed file must be
			// what the source gives now, and the replay below then
			// holds the answers to it.
			b, err := os.ReadFile(s.path(release))
			switch {
			case err != nil:
				t.Errorf("%s: %v: record it", release, err)
			case string(b) != text:
				t.Errorf("sites/%s.tsv is not what the source gives now: record it again\n%s", release, LineDiff(string(b), text))
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(s.path(release)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(s.path(release), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Logf("%s: %d sites in scope", release, len(rows))
	}
	for _, p := range unusedInventory(inv, used) {
		t.Error(p)
	}
}
