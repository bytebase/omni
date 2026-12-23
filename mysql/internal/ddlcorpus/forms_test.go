package ddlcorpus

import (
	"slices"
	"strings"
	"testing"

	"github.com/bytebase/omni/enginetest/ddlcorpus"
	"github.com/bytebase/omni/enginetest/grammar"
)

const formsGrammar = `%token CREATE TABLE USER IDENT NUM X
%%
stmt:
          CREATE TABLE ident opt_x
        | CREATE USER ident
        ;
opt_x:
          %empty
        | X expr
        ;
expr:
          NUM
        | expr '+' expr
        ;
ident:
          IDENT { $$ = $1; }
        ;
user_only:
          USER
        ;
%%
`

func TestScopeForms(t *testing.T) {
	g, err := grammar.ReadBisonRules(formsGrammar)
	if err != nil {
		t.Fatal(err)
	}
	s := &Scope{
		Roots:  []string{"stmt", "missing_root"},
		Stops:  map[string]string{"expr": "an expression", "ident": "a name", "never": "unused"},
		Exempt: map[string]string{"stmt: CREATE USER ident": "an account", "user_only: USER": "unused"},
	}
	forms, used := s.Forms(g)
	want := []string{"stmt: CREATE TABLE ident opt_x", "opt_x: %empty", "opt_x: X expr"}
	if !slices.Equal(forms, want) {
		t.Errorf("forms: got %q, want %q", forms, want)
	}
	for _, n := range []string{"stmt", "opt_x", "expr", "ident", "stmt: CREATE USER ident"} {
		if !used[n] {
			t.Errorf("%s not used", n)
		}
	}
	unused := UnusedScope(s, used)
	wantUnused := []string{
		"grammar.tsv: no release's grammar has the root missing_root",
		"grammar.tsv: never is in no release's scope",
		"grammar.tsv: user_only: USER is in no release's scope",
	}
	if !slices.Equal(unused, wantUnused) {
		t.Errorf("unused: got %q, want %q", unused, wantUnused)
	}

	v := ddlcorpus.MustVersion("8.0.46")
	reached := map[string]bool{"stmt: CREATE TABLE ident opt_x": true, "opt_x: %empty": true, "ident: IDENT": true}
	problems := CheckForms(v, s, g, reached)
	if len(problems) != 1 || !strings.Contains(problems[0], "no case reaches 1 forms") || !strings.Contains(problems[0], "opt_x: X expr") {
		t.Errorf("a form in scope no case reaches: got %q", problems)
	}
	reached["opt_x: X expr"] = true
	reached["opt_x: Y"] = true
	problems = CheckForms(v, s, g, reached)
	if len(problems) != 1 || !strings.Contains(problems[0], "reduced 1 forms its grammar has not") || !strings.Contains(problems[0], "opt_x: Y") {
		t.Errorf("a form the grammar has not: got %q", problems)
	}
}

func TestFormsText(t *testing.T) {
	rec := &Recording{
		Cases: []Generated{{ID: "b"}, {ID: "a"}},
		Forms: map[string][]string{"a": {"x: Y", "z: %empty"}, "b": {"x: Y"}},
	}
	got := FormsText(rec)
	want := "x: Y\tb\nz: %empty\ta\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	parsed := ParseForms("# header\n" + got)
	if len(parsed) != 2 || !parsed["x: Y"] || !parsed["z: %empty"] {
		t.Errorf("parsed %v", parsed)
	}
}
