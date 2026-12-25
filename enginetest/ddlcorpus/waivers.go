package ddlcorpus

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
)

// A Site is a place in an engine's source that raises an error, or what
// stands for one, which a case reaches or waivers.tsv waives.
type Site struct {
	File  string
	Func  string
	Errno int
	Error string // the error's name
	// Reached is a case whose answer names the site, and its target, as
	// problems write it; "" for none.
	Reached string
}

// A Waiver is a waivers.tsv row: sites no case need reach.
type Waiver struct {
	Line     int
	File     string
	Func     string // "*" for any
	Errno    string // "*" for any
	Releases Range
	Class    string
	Note     string
}

func (w Waiver) exact() bool { return w.Func != "*" && w.Errno != "*" }

func (w Waiver) waives(release Version, s Site) bool {
	return w.Releases.Has(release) && w.File == s.File && (w.Func == "*" || w.Func == s.Func) &&
		(w.Errno == "*" || w.Errno == strconv.Itoa(s.Errno))
}

// LoadWaivers reads dir's waivers.tsv. classes are why a site may go
// unreached, the class a row names; a "gap", which owns that a case could
// reach the site and none does yet, needs no note.
func LoadWaivers(dir string, classes map[string]string) ([]Waiver, error) {
	var out []Waiver
	err := ReadTSV(filepath.Join(dir, "waivers.tsv"), 6, func(line int, c []string) error {
		rng, err := ParseRange(c[3])
		if err != nil {
			return fmt.Errorf("waivers.tsv:%d: %v", line, err)
		}
		if _, ok := classes[c[4]]; !ok {
			return fmt.Errorf("waivers.tsv:%d: class %q is none of the corpus's", line, c[4])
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

// CheckWaivers holds a release's sites, which file lists, to the waivers:
// every site is reached or waived, but not both. took records, by waiver
// line, whether it waived a site.
func CheckWaivers(file string, release Version, sites []Site, waivers []Waiver, took map[int]bool) []string {
	var out, gaps []string
	for _, s := range sites {
		waived := false
		for _, w := range waivers {
			if !w.waives(release, s) {
				continue
			}
			waived = true
			if s.Reached != "" {
				if w.exact() {
					out = append(out, fmt.Sprintf("waivers.tsv:%d: %s reaches %s %s %d", w.Line, s.Reached, s.File, s.Func, s.Errno))
				}
				continue
			}
			took[w.Line] = true
		}
		if s.Reached == "" && !waived {
			gaps = append(gaps, fmt.Sprintf("\t%s\t%s\t%d\t%s", s.File, s.Func, s.Errno, s.Error))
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
