// Package ddlcorpus holds what every engine's DDL corpus shares: the
// releases and profiles a corpus answers for, its case files and statement
// templates, the generator that writes a target's cases from them, the loop
// that records them on the engine's servers, the answer an engine gave to a
// case, the answer files and their index, the rows a readout reads and the
// changes between two readouts, and the checks that hold cases, answers,
// grammar forms and error sites to each other.
//
// An engine supplies its Dialect, which the cases are written with, and its
// Engine, which starts its servers, resets and reads the fixture and runs a
// case (mysql/internal/ddlcorpus). PostgreSQL's corpus has a generator and a
// recorder of its own (pg/internal/ddlcorpus). The design is
// docs/specs/2026-12-17-pg-ddl-behavior-across-releases-design.md;
// mysql/catalog/testdata/exec/README.md says how MySQL's corpus uses it.
package ddlcorpus

import (
	"fmt"
	"strconv"
	"strings"
)

// A Version is a release, written as its dotted number: "8.0.46", "5.7.16",
// "18".
type Version []int

// ParseVersion reads a dotted release number.
func ParseVersion(s string) (Version, error) {
	if s == "" {
		return nil, fmt.Errorf("an empty release")
	}
	var v Version
	for _, f := range strings.Split(s, ".") {
		n, err := strconv.Atoi(f)
		if err != nil || n < 0 || f != strconv.Itoa(n) {
			return nil, fmt.Errorf("release %q: want numbers separated by dots", s)
		}
		v = append(v, n)
	}
	return v, nil
}

// MustVersion is ParseVersion for a release written in the code.
func MustVersion(s string) Version {
	v, err := ParseVersion(s)
	if err != nil {
		panic(err)
	}
	return v
}

func (v Version) String() string {
	parts := make([]string, len(v))
	for i, n := range v {
		parts[i] = strconv.Itoa(n)
	}
	return strings.Join(parts, ".")
}

// Compare orders two releases; a release that is a prefix of another comes
// first.
func (v Version) Compare(w Version) int {
	for i := 0; i < len(v) && i < len(w); i++ {
		if v[i] != w[i] {
			return sign(v[i] - w[i])
		}
	}
	return sign(len(v) - len(w))
}

// against compares v with a bound on the bound's components only, so that
// a bound written "8.0" stands for every 8.0 release.
func (v Version) against(bound Version) int {
	for i, b := range bound {
		if i >= len(v) {
			return -1
		}
		if v[i] != b {
			return sign(v[i] - b)
		}
	}
	return 0
}

func sign(n int) int {
	switch {
	case n < 0:
		return -1
	case n > 0:
		return 1
	}
	return 0
}

// A Range is a set of releases, as spans separated by commas: "8.0.16+",
// "5.7-8.0.28", "8.0" (every 8.0 release), "8.0.46", or "" for every release.
// A fix that lands in each release line by date takes a span for each:
// "10.11.12-10.11, 11.4.6-11.4, 11.8.2+", where "10.11.12-10.11" is 10.11.12
// and every 10.11 release after it.
type Range []Span

// A Span is the releases from one to another. A nil bound is open, and a
// bound holds the releases it is a prefix of.
type Span struct{ From, To Version }

// Has reports whether the range holds a release.
func (r Range) Has(v Version) bool {
	for _, s := range r {
		if (s.From == nil || v.against(s.From) >= 0) && (s.To == nil || v.against(s.To) <= 0) {
			return true
		}
	}
	return len(r) == 0
}

func (r Range) String() string {
	parts := make([]string, len(r))
	for i, s := range r {
		parts[i] = s.String()
	}
	return strings.Join(parts, ", ")
}

func (s Span) String() string {
	switch {
	case s.From == nil:
		return "-" + s.To.String()
	case s.To == nil:
		return s.From.String() + "+"
	case s.From.Compare(s.To) == 0:
		return s.From.String()
	default:
		return s.From.String() + "-" + s.To.String()
	}
}

// ParseRange reads a release range.
func ParseRange(s string) (Range, error) {
	if strings.TrimSpace(s) == "" {
		return nil, nil
	}
	var r Range
	for _, part := range strings.Split(s, ",") {
		span, err := parseSpan(strings.TrimSpace(part))
		if err != nil {
			return nil, fmt.Errorf("release range %q: %w", s, err)
		}
		r = append(r, span)
	}
	return r, nil
}

func parseSpan(s string) (Span, error) {
	var span Span
	var err error
	if from, ok := strings.CutSuffix(s, "+"); ok {
		span.From, err = ParseVersion(from)
		return span, err
	}
	from, to, ok := strings.Cut(s, "-")
	if !ok {
		span.From, err = ParseVersion(s)
		span.To = span.From
		return span, err
	}
	if from != "" {
		if span.From, err = ParseVersion(from); err != nil {
			return span, err
		}
	}
	if span.To, err = ParseVersion(to); err != nil {
		return span, err
	}
	if span.From != nil && span.From.against(span.To) > 0 {
		return span, fmt.Errorf("%q runs backwards", s)
	}
	return span, nil
}

// A Target is what a recording answers for: a release, and the profile of
// server settings it ran under ("" when an engine has one profile). Its name
// is the release, then the profile after a slash: "8.0.46/lctn1".
type Target struct {
	Release Version
	Profile string
}

func (t Target) String() string {
	if t.Profile == "" {
		return t.Release.String()
	}
	return t.Release.String() + "/" + t.Profile
}

// ParseTarget reads a target's name.
func ParseTarget(s string) (Target, error) {
	rel, profile, _ := strings.Cut(s, "/")
	v, err := ParseVersion(rel)
	if err != nil {
		return Target{}, fmt.Errorf("target %q: %w", s, err)
	}
	return Target{Release: v, Profile: profile}, nil
}
