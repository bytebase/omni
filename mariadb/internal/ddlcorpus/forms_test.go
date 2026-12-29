package ddlcorpus

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/bytebase/omni/enginetest/ddlcorpus"
)

// yaccSrc holds what numbers a rule in sql_yacc.yy: two grammars in one
// file, an action in the middle of an alternative, two in a row, an empty
// alternative, %prec, named symbols, and quotes and braces inside an action.
const yaccSrc = `%{
int x; /* not the grammar */
%}
%token A B
%%
query:
          A[first] { if (c == '}') f("}"); /* } */ } B[second]
        | A B { one(); }
        ;
%ifdef MARIADB
only_mariadb:
          %empty { $$= 0; } %prec LOW
        | 'x' "<=" <num>{ $$= 1; } // : | ;
        ;
%endif
%ifdef ORACLE
only_oracle: A { a(); } { b(); } B ;
%endif
last: A | ;
%%
int after;
`

func TestYaccRules(t *testing.T) {
	for parser, want := range map[string][]yaccRule{
		"MYSQLparse": {
			{"", 0}, {"query: A B", 3}, {"query: A B", 2},
			{"only_mariadb: %empty", 0}, {`only_mariadb: 'x' "<="`, 2},
			{"last: A", 1}, {"last: %empty", 0},
		},
		"ORAparse": {
			{"", 0}, {"query: A B", 3}, {"query: A B", 2},
			{"", 0}, {"", 0}, {"only_oracle: A B", 4},
			{"last: A", 1}, {"last: %empty", 0},
		},
	} {
		got, err := yaccRules(yaccSrc, parser)
		if err != nil {
			t.Fatal(err)
		}
		if d := cmp.Diff(want, got, cmp.AllowUnexported(yaccRule{})); d != "" {
			t.Errorf("%s (-want +got):\n%s", parser, d)
		}
	}
}

func TestYaccRulesOfABrokenFile(t *testing.T) {
	for name, src := range map[string]string{
		"no grammar":     "a: B;",
		"open action":    "\n%%\na: B { if (x) { }\n%%\n",
		"open type":      "\n%%\na: <num B\n%%\n",
		"another %ifdef": "\n%%\n%ifdef MARIADB\na: B;\n",
	} {
		if rules, err := yaccRules(src, "MYSQLparse"); err == nil {
			t.Errorf("%s: read as %v", name, rules)
		}
	}
}

func TestCheckLengths(t *testing.T) {
	rules := []yaccRule{{"a: B", 1}, {"a: B C", 2}}
	if err := checkLengths(rules, []int{0, 2, 1, 2}); err != nil {
		t.Error(err)
	}
	for want, yyr2 := range map[string][]int{
		"rule 2 (a: B C) has 2 symbols": {0, 2, 1, 3},
		"the server's parser has 1":     {0, 2, 1},
	} {
		if err := checkLengths(rules, yyr2); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%v: %v, want %q", yyr2, err, want)
		}
	}
}

// TestFormsText: a recording of one family leaves the forms the others
// reached, and takes away those the family no longer reaches.
func TestFormsText(t *testing.T) {
	old := "a: b\tseq.one tbl.one\nc: d\ttbl.one\ne: f\tseq.two\n"
	rec := &ddlcorpus.Recording{
		Cases: []ddlcorpus.Generated{{ID: "seq.one", Family: "sequence"}, {ID: "seq.three", Family: "sequence"}},
		Forms: map[string][]string{"seq.one": {"c: d"}, "seq.three": {"c: d", "g: h"}},
	}
	got := FormsText(old, rec, func(id string) bool { return strings.HasPrefix(id, "tbl.") })
	if want := "a: b\ttbl.one\nc: d\tseq.one tbl.one\ng: h\tseq.three\n"; got != want {
		t.Errorf("got\n%swant\n%s", got, want)
	}
}
