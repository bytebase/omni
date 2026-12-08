package parser

import (
	"fmt"
	goast "go/ast"
	goparser "go/parser"
	gotoken "go/token"
	"maps"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// TestKeywordsMatchKwlist holds the keyword table to pg/testdata/kwlist.h,
// the parser pin's src/include/parser/kwlist.h. omni mirrors every column of
// a PG_KEYWORD entry, and each is checked:
//
//   - the name: Keywords holds exactly kwlist.h's keywords, in its ASCII
//     order, which gen_keywordlist.pl requires of kwlist.h and Keywords
//     promises for a binary search by name;
//   - the token: an entry's Token is the tokens.go constant kwlist.h's second
//     column names, and tokens.go declares no constant that is neither a
//     kwlist.h token nor a terminal gram.y declares, so a removed keyword
//     leaves no constant behind;
//   - the category: UNRESERVED, COL_NAME, TYPE_FUNC_NAME and RESERVED are
//     UnreservedKeyword, ColNameKeyword, TypeFuncNameKeyword and
//     ReservedKeyword;
//   - the label: asLabelOnlyKeywords, the complement isBareColLabelStart
//     reads, holds exactly the entries marked AS_LABEL.
//
// A keyword listed in kwlistGaps is excused, and only while it differs.
func TestKeywordsMatchKwlist(t *testing.T) {
	kwlist := readKwlist(t)
	consts := readTokenConstants(t)
	constName := make(map[int]string, len(consts))
	for _, name := range slices.Sorted(maps.Keys(consts)) {
		v := consts[name]
		if other, ok := constName[v]; ok {
			t.Errorf("tokens.go gives %s and %s the same value %d", other, name, v)
		}
		constName[v] = name
	}
	tokenName := func(v int) string {
		if name, ok := constName[v]; ok {
			return name
		}
		return strconv.Itoa(v)
	}

	for i := 1; i < len(kwlist); i++ {
		if kwlist[i-1].name >= kwlist[i].name {
			t.Errorf("kwlist.h: %q is not after %q", kwlist[i].name, kwlist[i-1].name)
		}
	}
	for i := 1; i < len(Keywords); i++ {
		if Keywords[i-1].Name >= Keywords[i].Name {
			t.Errorf("Keywords[%d] %q is not after Keywords[%d] %q", i, Keywords[i].Name, i-1, Keywords[i-1].Name)
		}
	}

	// diffs holds each keyword's differences, so that kwlistGaps can excuse
	// them by keyword.
	diffs := make(map[string][]string)
	differ := func(name, format string, args ...any) {
		diffs[name] = append(diffs[name], fmt.Sprintf(format, args...))
	}
	// keywordOf names the keyword a token belongs to: kwlist.h's where it has
	// one, and otherwise the Keywords entry's.
	keywordOf := make(map[int]string)
	for _, kw := range Keywords {
		keywordOf[kw.Token] = kw.Name
	}

	inKwlist := make(map[string]bool, len(kwlist))
	for _, e := range kwlist {
		inKwlist[e.name] = true
		v, declared := consts[e.token]
		if declared {
			keywordOf[v] = e.name
		} else {
			differ(e.name, "tokens.go declares no %s, the token kwlist.h names it by", e.token)
		}
		kw := LookupKeyword(e.name)
		if kw == nil {
			differ(e.name, "kwlist.h has it (%s, %s_KEYWORD) and Keywords does not", e.token, e.category)
		} else {
			if want := kwlistCategories[e.category]; kw.Category != want {
				differ(e.name, "Keywords has %s, kwlist.h %s_KEYWORD", categoryNames[kw.Category], e.category)
			}
			if declared && kw.Token != v {
				differ(e.name, "Keywords has token %s, kwlist.h names it %s", tokenName(kw.Token), e.token)
			}
		}
		if !declared {
			continue
		}
		switch {
		case e.label == "AS_LABEL" && !asLabelOnlySet[v]:
			differ(e.name, "kwlist.h marks it AS_LABEL and asLabelOnlyKeywords does not hold %s", e.token)
		case e.label == "BARE_LABEL" && asLabelOnlySet[v]:
			differ(e.name, "kwlist.h marks it BARE_LABEL and asLabelOnlyKeywords holds %s", e.token)
		}
	}
	for _, kw := range Keywords {
		if !inKwlist[kw.Name] {
			differ(kw.Name, "Keywords has it (%s) and kwlist.h does not", tokenName(kw.Token))
		}
	}

	var unowned []string
	declared := readGramTerminals(t)
	for _, e := range kwlist {
		declared[e.token] = true
	}
	// pgPrivate is the private token number goyacc wrote, which no grammar
	// names.
	declared["pgPrivate"] = true
	for _, name := range slices.Sorted(maps.Keys(consts)) {
		if declared[name] {
			continue
		}
		msg := fmt.Sprintf("tokens.go declares %s, which is neither a kwlist.h token nor a terminal gram.y declares", name)
		if kw, ok := keywordOf[consts[name]]; ok {
			differ(kw, "%s", msg)
		} else {
			unowned = append(unowned, msg)
		}
	}
	if len(asLabelOnlySet) != len(asLabelOnlyKeywords) {
		unowned = append(unowned, "asLabelOnlyKeywords lists a token twice")
	}
	for _, v := range asLabelOnlyKeywords {
		if inKwlist[keywordOf[v]] {
			continue
		}
		msg := fmt.Sprintf("asLabelOnlyKeywords holds %s, which is no kwlist.h keyword", tokenName(v))
		if kw, ok := keywordOf[v]; ok {
			differ(kw, "%s", msg)
		} else {
			unowned = append(unowned, msg)
		}
	}

	for _, msg := range unowned {
		t.Error(msg)
	}
	for _, name := range slices.Sorted(maps.Keys(diffs)) {
		if change, ok := kwlistGaps[name]; ok {
			for _, msg := range diffs[name] {
				t.Logf("known gap %q (%s): %s", name, change, msg)
			}
			continue
		}
		for _, msg := range diffs[name] {
			t.Errorf("%q: %s", name, msg)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(kwlistGaps)) {
		if len(diffs[name]) == 0 {
			t.Errorf("kwlistGaps lists %q (%s), and the keyword table follows kwlist.h for it: remove the entry", name, kwlistGaps[name])
		}
	}
}

// kwlistGaps lists, by keyword, the kwlist.h entries the keyword table does
// not follow yet, each with the change that will make it. A pin bump
// replaces kwlist.h and changes no non-test Go code, so a keyword the new
// release adds, removes, recategorizes or relabels waits here for the PR that
// teaches the parser its syntax; that PR makes keywords.go, tokens.go and
// asLabelOnlyKeywords follow kwlist.h and removes the entry. An entry excuses
// only its own keyword's differences, and the test fails one whose keyword
// no longer differs. It is empty: the table follows PostgreSQL 18.7.
//
// This is the work list. An entry is not a way to make a new failure pass.
var kwlistGaps = map[string]string{}

// kwlistEntry is one PG_KEYWORD line of kwlist.h.
type kwlistEntry struct {
	name     string // the keyword, lower case
	token    string // the token gram.y names it by
	category string // UNRESERVED, COL_NAME, TYPE_FUNC_NAME or RESERVED
	label    string // BARE_LABEL or AS_LABEL
}

var kwlistLine = regexp.MustCompile(`^PG_KEYWORD\("([a-z0-9_]+)", ([A-Za-z0-9_]+), (UNRESERVED|COL_NAME|TYPE_FUNC_NAME|RESERVED)_KEYWORD, (BARE_LABEL|AS_LABEL)\)\s*(?:/\*.*\*/)?$`)

var kwlistCategories = map[string]KeywordCategory{
	"UNRESERVED":     UnreservedKeyword,
	"COL_NAME":       ColNameKeyword,
	"TYPE_FUNC_NAME": TypeFuncNameKeyword,
	"RESERVED":       ReservedKeyword,
}

var categoryNames = map[KeywordCategory]string{
	UnreservedKeyword:   "UnreservedKeyword",
	ColNameKeyword:      "ColNameKeyword",
	TypeFuncNameKeyword: "TypeFuncNameKeyword",
	ReservedKeyword:     "ReservedKeyword",
}

// readKwlist reads every PG_KEYWORD entry of pg/testdata/kwlist.h and fails
// on one it cannot read, so a change of format cannot drop entries silently.
func readKwlist(t *testing.T) []kwlistEntry {
	t.Helper()
	data, err := os.ReadFile("../testdata/kwlist.h")
	if err != nil {
		t.Fatal(err)
	}
	var entries []kwlistEntry
	for i, line := range strings.Split(string(data), "\n") {
		if !strings.HasPrefix(line, "PG_KEYWORD(") {
			continue
		}
		m := kwlistLine.FindStringSubmatch(line)
		if m == nil {
			t.Fatalf("kwlist.h:%d: cannot read %q", i+1, line)
		}
		entries = append(entries, kwlistEntry{name: m[1], token: m[2], category: m[3], label: m[4]})
	}
	if len(entries) == 0 {
		t.Fatal("kwlist.h: no PG_KEYWORD entries")
	}
	return entries
}

// readTokenConstants reads the token constants tokens.go declares, by name.
func readTokenConstants(t *testing.T) map[string]int {
	t.Helper()
	f, err := goparser.ParseFile(gotoken.NewFileSet(), "tokens.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	consts := make(map[string]int)
	for _, decl := range f.Decls {
		gd, ok := decl.(*goast.GenDecl)
		if !ok || gd.Tok != gotoken.CONST {
			continue
		}
		for _, spec := range gd.Specs {
			vs := spec.(*goast.ValueSpec)
			for i, name := range vs.Names {
				var lit *goast.BasicLit
				if i < len(vs.Values) {
					lit, _ = vs.Values[i].(*goast.BasicLit)
				}
				if lit == nil || lit.Kind != gotoken.INT {
					t.Fatalf("tokens.go: %s is not an integer literal", name.Name)
				}
				v, err := strconv.Atoi(lit.Value)
				if err != nil {
					t.Fatalf("tokens.go: %s: %v", name.Name, err)
				}
				consts[name.Name] = v
			}
		}
	}
	if len(consts) == 0 {
		t.Fatal("tokens.go: no constants")
	}
	return consts
}

var (
	gramComment  = regexp.MustCompile(`(?s)/\*.*?\*/`)
	gramTypeTag  = regexp.MustCompile(`<[^>]*>`)
	gramTerminal = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
)

// readGramTerminals reads the terminals pg/testdata/gram.y declares: every
// name a %token, %left, %right or %nonassoc directive of its declarations
// lists. As bison reads them, a directive's list runs to the next directive,
// blank lines included.
func readGramTerminals(t *testing.T) map[string]bool {
	t.Helper()
	data, err := os.ReadFile("../testdata/gram.y")
	if err != nil {
		t.Fatal(err)
	}
	decls, _, ok := strings.Cut(string(data), "\n%%\n")
	if !ok {
		t.Fatal("gram.y: no %% after the declarations")
	}
	terminals := make(map[string]bool)
	inTerminals := false
	for _, line := range strings.Split(gramComment.ReplaceAllString(decls, ""), "\n") {
		words := strings.Fields(gramTypeTag.ReplaceAllString(line, " "))
		if strings.HasPrefix(line, "%") {
			switch words[0] {
			case "%token", "%left", "%right", "%nonassoc":
				inTerminals = true
			default:
				inTerminals = false
			}
			words = words[1:]
		}
		if !inTerminals {
			continue
		}
		for _, word := range words {
			if gramTerminal.MatchString(word) {
				terminals[word] = true
			}
		}
	}
	if len(terminals) == 0 {
		t.Fatal("gram.y: no terminals declared")
	}
	return terminals
}
