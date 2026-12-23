package ddlcorpus

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/bytebase/omni/enginetest/ddlcorpus"
)

// placeholder is a name a dependent's or a long name's setup leaves for the
// generator to fill.
var placeholder = regexp.MustCompile(`\{(rel|col|other|schema|obj|name)\}`)

// A Generated case is one statement a release runs: a case as written, or
// a mutation of a success case.
type Generated struct {
	ID        string
	Family    string
	Op        string
	Intent    string // what the case means to show on this release; "" for a mutation, which is a question
	Setup     []string
	Statement string
	Mutation  bool
	Added     bool // a mutation turned a clause on, so a syntax error is an answer about the release
}

func (g Generated) key() string { return strings.Join(g.Setup, "\x00") + "\x01" + g.Statement }

// Generate writes every case a release runs, in order: each family's cases
// as written, then the mutations of its success cases. A mutation that
// writes what a case as written already does is dropped, since the case as
// written carries an intent.
func (c *Corpus) Generate(release int, objs *Objects) ([]Generated, error) {
	var written, mutations []Generated
	for _, fam := range c.Families {
		for _, cs := range fam.Cases {
			if !cs.Releases.Has(versionOf(release)) {
				continue
			}
			t := parseTemplate(cs.Statement)
			stmt, err := writeTemplate(t, objs, ddlcorpus.Rendering{})
			if err != nil {
				return nil, fmt.Errorf("%s: %w", cs.ID, err)
			}
			setup, err := writeSetup(cs.Setup, objs)
			if err != nil {
				return nil, fmt.Errorf("%s: setup: %w", cs.ID, err)
			}
			intent := cs.Intent.At(ddlcorpus.Target{Release: versionOf(release)})
			written = append(written, Generated{ID: cs.ID, Family: fam.Name, Op: cs.Op, Intent: intent, Setup: setup, Statement: stmt})
			// Only what is marked varies: a success case written without
			// markers is fixed text, and has no mutations.
			if intent != "success" || !t.Marked() {
				continue
			}
			ms, err := c.mutate(release, objs, fam.Name, cs, t, setup)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", cs.ID, err)
			}
			mutations = append(mutations, ms...)
		}
	}
	seen := map[string]string{}
	ids := map[string]int{}
	var out []Generated
	for _, g := range append(written, mutations...) {
		if prev, ok := seen[g.key()]; ok {
			if !g.Mutation {
				return nil, fmt.Errorf("cases %s and %s run the same statements", prev, g.ID)
			}
			continue
		}
		// Two markers of one kind in a template draw the same mutations,
		// which would share an id and one answer: the later ones are
		// numbered in the template's order.
		ids[g.ID]++
		if n := ids[g.ID]; n > 1 {
			if !g.Mutation {
				return nil, fmt.Errorf("two cases are named %s", g.ID)
			}
			g.ID = fmt.Sprintf("%s#%d", g.ID, n)
		}
		seen[g.key()] = g.ID
		out = append(out, g)
	}
	return out, nil
}

func writeSetup(setup string, objs *Objects) ([]string, error) {
	if strings.TrimSpace(setup) == "" {
		return nil, nil
	}
	s, err := writeTemplate(parseTemplate(setup), objs, ddlcorpus.Rendering{})
	if err != nil {
		return nil, err
	}
	return []string{s}, nil
}

// mutate derives the mutations of one success case (design §5.3).
func (c *Corpus) mutate(release int, objs *Objects, family string, cs ddlcorpus.Case, t ddlcorpus.Template, setup []string) ([]Generated, error) {
	var out []Generated
	add := func(id string, r ddlcorpus.Rendering, extra ...string) error {
		stmt, err := writeTemplate(t, objs, r)
		if err != nil {
			return fmt.Errorf("mutation %s: %w", id, err)
		}
		for _, e := range extra {
			if p := placeholder.FindString(e); p != "" {
				return fmt.Errorf("mutation %s: setup leaves %s unfilled: %s", id, p, e)
			}
		}
		s := append(append([]string(nil), setup...), extra...)
		out = append(out, Generated{ID: cs.ID + "/" + id, Family: family, Op: cs.Op, Setup: s, Statement: stmt, Mutation: true, Added: r.Added})
		return nil
	}
	base := ddlcorpus.Rendering{}
	ifExists := t.ClauseIndexes("IF EXISTS")
	ifNotExists := t.ClauseIndexes("IF NOT EXISTS")
	orReplace := t.ClauseIndexes("OR REPLACE")
	cascade := t.ClauseIndexes("CASCADE")
	only := t.ClauseIndexes("ONLY")

	// eachOn calls fn with the rendering as it is, then with each clause
	// of idx turned on alone.
	eachOn := func(r ddlcorpus.Rendering, name string, idx []int, fn func(ddlcorpus.Rendering, string) error) error {
		if err := fn(r, ""); err != nil {
			return err
		}
		for n, i := range idx {
			suffix := "+" + name
			if len(idx) > 1 {
				suffix += fmt.Sprintf("@%d", n+1)
			}
			if err := fn(r.On(i), suffix); err != nil {
				return err
			}
		}
		return nil
	}
	allOn := func(r ddlcorpus.Rendering, name string, idx []int, fn func(ddlcorpus.Rendering, string) error) error {
		if err := fn(r, ""); err != nil {
			return err
		}
		if len(idx) == 0 {
			return nil
		}
		return fn(r.On(idx...), "+"+name)
	}

	tops := t.Distinct(ddlcorpus.Object)
	children := t.Distinct(ddlcorpus.Child)
	funcs := t.Distinct(ddlcorpus.Func)

	// Missing: the object missing, and its schema; each with and without
	// each IF EXISTS.
	for _, p := range tops {
		variants := []struct{ id, to string }{
			{"missing:" + p, schemaOf(p) + ".missing"},
			{"missing_schema:" + p, "no_such_schema." + ddlcorpus.LastPart(p)},
		}
		if !strings.Contains(p, ".") {
			// a schema, or an object of a kind with no schema
			variants = variants[:1]
			variants[0].to = "missing"
		}
		for _, v := range variants {
			if err := eachOn(base.With("obj:"+p, v.to), "if_exists", ifExists, func(r ddlcorpus.Rendering, s string) error {
				return add(v.id+s, r)
			}); err != nil {
				return nil, err
			}
		}
	}
	for _, p := range children {
		if err := eachOn(base.With("child:"+p, "missing"), "if_exists", ifExists, func(r ddlcorpus.Rendering, s string) error {
			return add("missing:"+p+s, r)
		}); err != nil {
			return nil, err
		}
	}
	for _, p := range funcs {
		sig, _ := signature(objs, p)
		args := sig[strings.Index(sig, "("):]
		if err := eachOn(base.With("func:"+p, schemaOf(p)+".missing"+args), "if_exists", ifExists, func(r ddlcorpus.Rendering, s string) error {
			return add("missing:"+p+s, r)
		}); err != nil {
			return nil, err
		}
	}

	// Clauses on: the success case with every IF EXISTS, IF NOT EXISTS and
	// CASCADE turned on and its objects present. It asks whether a clause
	// changes a success, and sets the forms the clauses write, which no
	// other case can (design §7): a missing object turns IF EXISTS on only
	// where the statement then does nothing.
	if on := append(append(append([]int{}, ifExists...), ifNotExists...), cascade...); len(on) > 0 {
		if err := add("clauses_on", base.On(on...)); err != nil {
			return nil, err
		}
	}

	// Kind: each other representative of every family the object
	// represents (a composite type is a relation and a type); for a parent,
	// with and without ONLY.
	for _, p := range append(append([]string(nil), tops...), funcs...) {
		fams := c.familiesOf(p)
		if len(fams) == 0 {
			continue
		}
		key := "obj:" + p
		if strings.Contains(strings.Join(funcs, "\x00"), p) {
			key = "func:" + p
		}
		swapped := map[string]bool{}
		for _, k := range c.Kinds {
			if !fams[k.Family] || k.Object == p || !k.Releases.Has(versionOf(release)) || swapped[k.Object] {
				continue
			}
			swapped[k.Object] = true
			to := k.Object
			if key == "func:"+p {
				sig, err := signature(objs, k.Object)
				if err != nil {
					return nil, err
				}
				to = sig
			} else if _, err := objs.Top(k.Object); err != nil {
				return nil, fmt.Errorf("kinds.tsv: %w", err)
			}
			r := base.With(key, to)
			id := "kind:" + p + "=" + k.Object
			if err := add(id, r); err != nil {
				return nil, err
			}
			if k.Parent && len(only) > 0 {
				if err := add(id+"+only", r.On(only...)); err != nil {
					return nil, err
				}
			}
		}
	}

	// Dependent: each way something can depend on the object, built in
	// setup; with and without CASCADE.
	type target struct {
		typ, marker string
		relkind     string // the relation's kind letter; "" for no relation
		vars        map[string]string
	}
	relkind := func(p string) string {
		if x, err := objs.Top(p); err == nil && x.Kind == "relation" && x.Detail != "" {
			return x.Detail[:1]
		}
		return ""
	}
	var targets []target
	for _, p := range children {
		x, _ := objs.Child(p)
		if x.Kind != "column" {
			continue
		}
		rel := p[:strings.LastIndex(p, ".")]
		targets = append(targets, target{"column", p, relkind(rel), map[string]string{
			"{rel}": rel, "{col}": ddlcorpus.LastPart(p), "{other}": siblingColumn(objs, p), "{schema}": schemaOf(p)}})
	}
	for _, p := range tops {
		x, _ := objs.Top(p)
		typ := ""
		switch {
		case x.Kind == "relation" && (strings.HasPrefix(x.Detail, "r") || strings.HasPrefix(x.Detail, "p")):
			typ = "relation"
		case x.Kind == "relation" && strings.HasPrefix(x.Detail, "v"):
			typ = "view"
		case x.Kind == "relation" && strings.HasPrefix(x.Detail, "S"):
			typ = "sequence"
		case x.Kind == "type", x.Kind == "relation" && strings.HasPrefix(x.Detail, "c"):
			// A composite type is listed as its relation.
			typ = "type"
		}
		if typ != "" {
			targets = append(targets, target{typ, p, relkind(p), map[string]string{"{rel}": p, "{obj}": p, "{schema}": schemaOf(p)}})
		}
	}
	for _, p := range funcs {
		sig, _ := signature(objs, p)
		// A routine's kind letter (pg_proc.prokind) stands in for a
		// relation's: a view can call a function or an aggregate, not a
		// procedure.
		targets = append(targets, target{"function", p, prokind(objs, p), map[string]string{
			"{obj}": sig, "{call}": callOf(sig), "{schema}": schemaOf(p)}})
	}
	for _, tg := range targets {
		for _, d := range c.Dependents {
			if d.Type != tg.typ || !d.Releases.Has(versionOf(release)) || !d.builds(tg.relkind) {
				continue
			}
			s := d.Setup
			for k, v := range tg.vars {
				s = strings.ReplaceAll(s, k, v)
			}
			id := "dependent:" + tg.marker + ":" + d.Label
			if err := allOn(base, "cascade", cascade, func(r ddlcorpus.Rendering, sfx string) error {
				return add(id+sfx, r, s)
			}); err != nil {
				return nil, err
			}
		}
	}

	// System: a built-in of the object's family.
	for _, p := range tops {
		fam := c.familyOf(p)
		if fam == "" {
			if x, _ := objs.Top(p); x.Kind == "schema" {
				fam = "schema"
			}
		}
		for _, s := range c.swaps("system", fam, release) {
			if err := add("system:"+p+"="+s.Value, base.With("obj:"+p, s.Value)); err != nil {
				return nil, err
			}
		}
	}
	for _, p := range children {
		x, _ := objs.Child(p)
		for _, s := range c.swaps("system", x.Kind, release) {
			if err := add("system:"+p+"="+s.Value, base.With("child:"+p, s.Value)); err != nil {
				return nil, err
			}
		}
	}
	for _, p := range funcs {
		for _, s := range c.swaps("system", "function", release) {
			if err := add("system:"+p+"="+s.Value, base.With("func:"+p, s.Value)); err != nil {
				return nil, err
			}
		}
	}

	// Collision: each name a statement creates, written as one that is
	// taken; with and without each IF NOT EXISTS and OR REPLACE.
	for _, tok := range t.Toks {
		if tok.Kind != ddlcorpus.New {
			continue
		}
		for _, s := range c.swaps("collision", tok.Path, release) {
			// {own} is the name of the column the template names, and
			// {sibling} another column of its relation; with no column
			// marker, {sibling} is the first column of the template's
			// relation, and {own} does not apply.
			// The column a statement creates or renames is the first
			// relation's: {own} is the name of that relation's column the
			// template names, and {sibling} another of its columns.
			to := s.Value
			own := ""
			if len(tops) > 0 {
				for _, ch := range children {
					if strings.HasPrefix(ch, tops[0]+".") {
						own = ch
						break
					}
				}
			}
			switch {
			case to == "{own}" && own == "":
				continue
			case to == "{own}":
				to = ddlcorpus.LastPart(own)
			case to == "{sibling}" && own != "":
				to = siblingColumn(objs, own)
			case to == "{sibling}":
				to = firstColumn(objs, tops[:min(1, len(tops))])
				if to == "" {
					return nil, fmt.Errorf("collision {sibling} needs a relation with a column to take it from")
				}
			}
			r := base.With("new:"+tok.Text, to)
			id := "collision:" + tok.Text + "=" + s.Label
			if err := eachOn(r, "if_not_exists", ifNotExists, func(r ddlcorpus.Rendering, sfx string) error {
				return eachOn(r, "or_replace", orReplace, func(r ddlcorpus.Rendering, sfx2 string) error {
					if sfx != "" && sfx2 != "" {
						return nil
					}
					return add(id+sfx+sfx2, r)
				})
			}); err != nil {
				return nil, err
			}
		}
	}

	// Name resolution: the object written unqualified, with search_path
	// set in setup, or qualified by another database.
	for _, p := range tops {
		x, _ := objs.Top(p)
		if !strings.Contains(p, ".") {
			continue // a schema, or an object of a kind with no schema
		}
		name, schema := ddlcorpus.LastPart(p), schemaOf(p)
		// cross_database names another database: every lookup of a
		// qualified name refuses that before it looks.
		variants := []struct{ id, path, write string }{
			{"found", schema, name},
			{"not_found", "public", name},
			{"cross_database", schema, "ddl_other_db." + p},
		}
		if objs.Has(x.Kind, "shadow."+name) {
			variants = append(variants, struct{ id, path, write string }{"shadowed", "shadow, " + schema, name})
		}
		for _, s := range c.swaps("nameres", c.familyOf(p), release) {
			variants = append(variants, struct{ id, path, write string }{"catalog_" + s.Label, schemaOf(s.Value), ddlcorpus.LastPart(s.Value)})
		}
		for _, v := range variants {
			if err := add("nameres:"+p+"="+v.id, base.With("obj:"+p, v.write), "SET search_path = "+v.path); err != nil {
				return nil, err
			}
		}
	}

	// Long name: over 63 bytes; and two long names equal once truncated.
	for _, tok := range t.Toks {
		if tok.Kind != ddlcorpus.New {
			continue
		}
		long := tok.Text + "_" + strings.Repeat("x", 64)
		if err := add("long:"+tok.Text, base.With("new:"+tok.Text, long)); err != nil {
			return nil, err
		}
		rel := ""
		switch {
		case len(children) > 0:
			rel = children[0][:strings.LastIndex(children[0], ".")]
		case len(tops) > 0:
			rel = tops[0]
		}
		kind := tok.Path
		if kind == "column" && relkind(rel) == "c" {
			// a composite type's columns are attributes, added by ALTER TYPE
			kind = "attribute"
		}
		for _, s := range c.swaps("long", kind, release) {
			first, second := long+"1", long+"2"
			st := strings.ReplaceAll(s.Value, "{name}", first)
			if rel != "" {
				st = strings.ReplaceAll(st, "{rel}", rel)
			}
			if len(tops) > 0 {
				st = strings.ReplaceAll(st, "{obj}", tops[0])
			}
			if err := add("long:"+tok.Text+"=truncated_equal", base.With("new:"+tok.Text, second), st); err != nil {
				return nil, err
			}
		}
	}

	// Values: each swap of a value marker.
	for i, tok := range t.Toks {
		if tok.Kind != ddlcorpus.Value {
			continue
		}
		for _, s := range c.swaps(tok.Path, "*", release) {
			if err := add(fmt.Sprintf("%s:%s", tok.Path, s.Label), base.With(fmt.Sprintf("value:%d", i), s.Value)); err != nil {
				return nil, err
			}
		}
	}
	return out, nil
}

// prokind is a routine's kind letter, from the fixture's objects: f, p, a
// or w.
func prokind(objs *Objects, path string) string {
	for _, x := range objs.byPath[path] {
		if x.Kind == "function" && x.Detail != "" {
			return x.Detail[:1]
		}
	}
	return ""
}

// callOf writes a call of a routine from its signature, with a typed NULL
// for each argument: fn.f(integer, text) is called as
// fn.f(NULL::integer, NULL::text).
func callOf(sig string) string {
	name, args, ok := strings.Cut(sig, "(")
	args = strings.TrimSuffix(args, ")")
	if !ok || args == "" {
		return sig
	}
	var out []string
	for _, a := range strings.Split(args, ", ") {
		out = append(out, "NULL::"+a)
	}
	return name + "(" + strings.Join(out, ", ") + ")"
}

// familiesOf are the kind families whose representatives include the
// object.
func (c *Corpus) familiesOf(path string) map[string]bool {
	fams := map[string]bool{}
	for _, k := range c.Kinds {
		if k.Object == path {
			fams[k.Family] = true
		}
	}
	return fams
}

// familyOf is the first kind family whose representatives include the
// object: the one its system built-in and name resolution are drawn for.
func (c *Corpus) familyOf(path string) string {
	for _, k := range c.Kinds {
		if k.Object == path {
			return k.Family
		}
	}
	return ""
}

func (c *Corpus) swaps(mutation, of string, release int) []Swap {
	var out []Swap
	for _, s := range c.Swaps {
		if s.Mutation == mutation && (s.For == of || s.For == "*") && s.Releases.Has(versionOf(release)) {
			out = append(out, s)
		}
	}
	return out
}

// siblingColumn is another column of the column's relation: the first of
// its others, in name order.
func siblingColumn(objs *Objects, col string) string {
	rel := col[:strings.LastIndex(col, ".")]
	for _, x := range objs.List {
		if x.Kind == "column" && x.Path != col && strings.HasPrefix(x.Path, rel+".") && strings.Count(x.Path, ".") == 2 {
			return ddlcorpus.LastPart(x.Path)
		}
	}
	return "missing"
}

// firstColumn is the first column, in name order, of the first relation
// among paths that has one.
func firstColumn(objs *Objects, paths []string) string {
	for _, p := range paths {
		for _, x := range objs.List {
			if x.Kind == "column" && strings.HasPrefix(x.Path, p+".") && strings.Count(x.Path, ".") == 2 {
				return ddlcorpus.LastPart(x.Path)
			}
		}
	}
	return ""
}
