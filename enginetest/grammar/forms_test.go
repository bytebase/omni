package grammar

import (
	"slices"
	"testing"
)

func TestForms(t *testing.T) {
	src := "%token IDENT\n%%\nstart: table_ident | %empty ;\ntable_ident: IDENT | IDENT '.' IDENT ;\n%%\n"
	g, err := ReadBison(src, tokens(map[string]string{"IDENT": "a"}))
	if err != nil {
		t.Fatal(err)
	}
	forms, ok := g.Forms("start")
	if !ok {
		t.Fatal("no rule start")
	}
	var got []string
	for _, f := range forms {
		got = append(got, f.String())
	}
	if want := []string{"start: table_ident", "start: %empty"}; !slices.Equal(got, want) {
		t.Errorf("start: got %q, want %q", got, want)
	}
	if !slices.Equal(forms[0].Rules, []string{"table_ident"}) {
		t.Errorf("start's rules: got %q", forms[0].Rules)
	}
	forms, _ = g.Forms("table_ident")
	if got := forms[1].String(); got != "table_ident: IDENT '.' IDENT" {
		t.Errorf("table_ident: got %q", got)
	}
	if _, ok := g.Forms("missing"); ok {
		t.Error("a rule the grammar lacks has forms")
	}
}

func TestReadBisonRules(t *testing.T) {
	// A terminal with no sample is no error when only the rules are read.
	g, err := ReadBisonRules("%token IDENT NEW_SYM\n%%\nstart: IDENT | NEW_SYM table ;\ntable: IDENT ;\n%%\n")
	if err != nil {
		t.Fatal(err)
	}
	forms, _ := g.Forms("start")
	if len(forms) != 2 || forms[1].String() != "start: NEW_SYM table" || !slices.Equal(forms[1].Rules, []string{"table"}) {
		t.Errorf("start: got %+v", forms)
	}
}
