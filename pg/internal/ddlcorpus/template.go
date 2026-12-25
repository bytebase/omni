package ddlcorpus

import (
	"fmt"
	"strings"

	"github.com/bytebase/omni/enginetest/ddlcorpus"
)

// A template's markers name the fixture's objects (ddlcorpus.Template):
//
//	{rel.t_plain}        a top-level object, written qualified
//	{srv_plain}          a schema, or an object of a kind with no schema
//	{rel.t_plain.b}      a column, constraint, trigger, rule or policy, by name
//	{fn.f_plain:sig}     a function, written with its signature
//
// and its clauses are Clauses.
func parseTemplate(s string) ddlcorpus.Template { return ddlcorpus.ParseTemplate(s, Clauses, nil) }

// writeTemplate writes a template, resolving each marker against the
// fixture's objects.
func writeTemplate(t ddlcorpus.Template, objs *Objects, r ddlcorpus.Rendering) (string, error) {
	return t.Write(resolver{objs}, r)
}

// A resolver resolves a template's markers against the fixture's objects.
type resolver struct{ objs *Objects }

func (r resolver) Object(path string) error {
	_, err := r.objs.Top(path)
	return err
}

func (r resolver) Child(path string) error {
	_, err := r.objs.Child(path)
	return err
}

func (r resolver) Signature(path string) (string, error) { return signature(r.objs, path) }

// SpellSignature writes a routine of no arguments after AGGREGATE as (*),
// as the grammar does (aggr_args), so that one swapped in keeps parsing.
func (resolver) SpellSignature(sig, before string) string {
	if strings.HasSuffix(sig, "()") && strings.HasSuffix(strings.ToUpper(strings.TrimRight(before, " ")), "AGGREGATE") {
		return strings.TrimSuffix(sig, "()") + "(*)"
	}
	return sig
}

// signature is a function's path written with its argument types.
func signature(objs *Objects, path string) (string, error) {
	var sigs []string
	for _, x := range objs.byPath[path] {
		if x.Kind == "function" {
			_, sig, _ := strings.Cut(x.Detail, " ")
			sigs = append(sigs, sig)
		}
	}
	switch len(sigs) {
	case 0:
		return "", fmt.Errorf("the fixture has no function %s", path)
	case 1:
		return sigs[0], nil
	default:
		return "", fmt.Errorf("%s names %d functions; a marker needs one", path, len(sigs))
	}
}

func schemaOf(path string) string {
	s, _, _ := strings.Cut(path, ".")
	return s
}
