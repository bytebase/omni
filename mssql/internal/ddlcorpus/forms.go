package ddlcorpus

import (
	"context"
	"crypto/sha256"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/bytebase/omni/enginetest"
	"github.com/bytebase/omni/enginetest/ddlcorpus"
	"github.com/bytebase/omni/mssql/internal/testcontainer"
)

// Forms reads the grammar forms of a statement from the syntax tree of
// ScriptDOM, Microsoft's T-SQL parser (mssql/scriptdom/Forms.cs says what a
// form is). The roots and stops of grammar.tsv are classes of the tree: the
// statements it reads, and what is a value of a form and no form of its own.
type Forms struct {
	dom *testcontainer.Forms
}

// NewForms starts ScriptDOM on a scope.
func NewForms(ctx context.Context, scope *ddlcorpus.Scope) (*Forms, error) {
	dom, err := testcontainer.StartForms(ctx)
	if err != nil {
		return nil, err
	}
	f := &Forms{dom: dom}
	for _, ask := range []string{
		"roots " + strings.Join(scope.Roots, " "),
		"stops " + strings.Join(slices.Sorted(maps.Keys(scope.Stops)), " "),
	} {
		if _, _, err := dom.Ask(ask); err != nil {
			f.Close()
			return nil, err
		}
	}
	return f, nil
}

func (f *Forms) Close() { f.dom.Close() }

// All lists the forms of the trees of the roots, a line each.
func (f *Forms) All() (string, error) {
	forms, _, err := f.dom.Ask("all")
	return strings.Join(forms, "\n") + "\n", err
}

// Of lists the forms a release's cases take, each with the first case that
// takes it (ddlcorpus.FormsText). A statement the release's parser refuses
// takes none.
func (f *Forms) Of(v ddlcorpus.Version, cases []ddlcorpus.Generated) (string, error) {
	r, err := releaseOf(v)
	if err != nil {
		return "", err
	}
	rec := &ddlcorpus.Recording{Cases: cases, Forms: map[string][]string{}}
	for _, g := range cases {
		if g.Mode != "" {
			continue // the case's own statement again
		}
		forms, refused, err := f.dom.Forms(r.parser, quotedIdentifiers(g.Setup), g.Statement)
		if err != nil {
			return "", fmt.Errorf("%s: %w", g.ID, err)
		}
		if len(refused) == 0 {
			rec.Forms[g.ID] = forms
		}
	}
	return ddlcorpus.FormsText(rec), nil
}

// ScopeHash is a hash of what the forms of a scope are read from: the version
// of ScriptDOM, the roots and the stops.
func ScopeHash(scope *ddlcorpus.Scope) (string, error) {
	pin, err := enginetest.LoadPin(testcontainer.Pins, testcontainer.ScriptDOM)
	if err != nil {
		return "", err
	}
	return hash(append([]string{pin.Tag, strings.Join(scope.Roots, " ")}, slices.Sorted(maps.Keys(scope.Stops))...)), nil
}

// FormsHash is a hash of what the forms a release's cases take are read from:
// the scope's, and each statement with its QUOTED_IDENTIFIER.
func FormsHash(scope *ddlcorpus.Scope, cases []ddlcorpus.Generated) (string, error) {
	h, err := ScopeHash(scope)
	if err != nil {
		return "", err
	}
	from := []string{h}
	for _, g := range cases {
		from = append(from, fmt.Sprint(g.ID, quotedIdentifiers(g.Setup), g.Statement))
	}
	return hash(from), nil
}

func hash(texts []string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(strings.Join(texts, "\x00"))))[:16]
}

// quotedIdentifiers is the session's QUOTED_IDENTIFIER after a setup.
func quotedIdentifiers(setup []string) bool {
	on := true
	for _, s := range setup {
		ws := words(s)
		for i, w := range ws {
			if w == "QUOTED_IDENTIFIER" && i > 0 && slices.Contains([]string{"SET", ","}, ws[i-1]) && i+1 < len(ws) {
				on = ws[i+1] == "ON"
			}
		}
	}
	return on
}
