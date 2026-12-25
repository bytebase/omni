package ddlcorpus

import (
	"fmt"
	"strings"
)

// A Generated case is one statement a target runs: a case as written, or a
// mutation of one.
type Generated struct {
	ID        string
	Family    string
	Op        string
	Intent    string // what the case means to show on this target; "" for a mutation, which is a question
	Setup     []string
	Statement string
	Mutation  bool
	// Mode is how the engine runs the case, for a mutation that asks the
	// same statement run another way; "" for as the engine runs a case.
	Mode string
}

func (g Generated) key() string {
	return strings.Join(g.Setup, "\x00") + "\x01" + g.Statement + "\x01" + g.Mode
}

// A Subject is a case as written on a target, which mutations start from.
type Subject struct {
	Target   Target
	Objects  *Objects
	Template Template // the statement's
	// Written is the case as the target runs it, with its intent there.
	Written Generated
}

// Mutable reports whether the generator varies the case: only a success
// asks what a change of one marker does, and only what is marked varies, so
// that a success case written without markers is fixed text.
func (s *Subject) Mutable() bool {
	outcome, _, _ := splitIntent(s.Written.Intent)
	return outcome == "success" && s.Template.Marked()
}

// Mutation is the subject running another statement, with an id of its own
// under the subject's.
func (s *Subject) Mutation(id, statement string) Generated {
	w := s.Written
	return Generated{ID: w.ID + "/" + id, Family: w.Family, Op: w.Op, Setup: w.Setup, Statement: statement, Mutation: true}
}

// Generate writes every case a target runs, in order: each family's cases
// as written, then their mutations. A mutation that writes what a case as
// written already does is dropped, since the case as written carries an
// intent.
func (c *Corpus) Generate(t Target, objs *Objects) ([]Generated, error) {
	d := c.Dialect(t)
	part := c.Against[t.String()] != ""
	var written, mutations []Generated
	for _, fam := range c.Families {
		for _, cs := range fam.Cases {
			if !cs.Releases.Has(t.Release) {
				continue
			}
			tpl, err := d.template(cs.Statement)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", cs.ID, err)
			}
			stmt, err := tpl.Write(objs, Rendering{})
			if err != nil {
				return nil, fmt.Errorf("%s: %w", cs.ID, err)
			}
			var setup []string
			if strings.TrimSpace(cs.Setup) != "" {
				tpl, err := d.template(cs.Setup)
				if err != nil {
					return nil, fmt.Errorf("%s: setup: %w", cs.ID, err)
				}
				s, err := tpl.Write(objs, Rendering{})
				if err != nil {
					return nil, fmt.Errorf("%s: setup: %w", cs.ID, err)
				}
				setup = []string{s}
				if d.SplitSetup != nil {
					setup = d.SplitSetup(s)
				}
			}
			s := &Subject{Target: t, Objects: objs, Template: tpl,
				Written: Generated{ID: cs.ID, Family: fam.Name, Op: cs.Op, Intent: cs.Intent.At(t), Setup: setup, Statement: stmt}}
			written = append(written, s.Written)
			if part {
				continue
			}
			if d.Mutate != nil {
				ms, err := d.Mutate(s)
				if err != nil {
					return nil, fmt.Errorf("%s: %w", cs.ID, err)
				}
				mutations = append(mutations, ms...)
			}
			if !s.Mutable() {
				continue
			}
			ms, err := c.mutate(d, s)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", cs.ID, err)
			}
			mutations = append(mutations, ms...)
		}
	}
	seen := map[string]string{}
	ids := map[string]bool{}
	var out []Generated
	for _, g := range append(written, mutations...) {
		if prev, ok := seen[g.key()]; ok {
			if !g.Mutation {
				return nil, fmt.Errorf("cases %s and %s run the same statements", prev, g.ID)
			}
			continue
		}
		if ids[g.ID] {
			return nil, fmt.Errorf("two cases are named %s", g.ID)
		}
		ids[g.ID] = true
		seen[g.key()] = g.ID
		out = append(out, g)
	}
	return out, nil
}

// mutate derives the mutations every engine has of one success case:
//
//   - case, case-<container>: an object's name, and its container's, in
//     upper case;
//   - missing, missing-<container>: an object, a part or a container the
//     fixture does not hold; with the clause that excuses it on too;
//   - kind: each object of kinds.tsv in place of one with parts, when it has
//     the parts the case names;
//   - clauses-on: every clause marker on;
//   - collision: a name the statement creates written as one that is taken;
//     with each clause that excuses it on too;
//   - case: a name the statement creates in upper case, for the kinds whose
//     names fold;
//   - long<n>, long<n+1>: a name the statement creates as long as the target
//     takes, and one past it.
func (c *Corpus) mutate(d *Dialect, s *Subject) ([]Generated, error) {
	tpl, objs := s.Template, s.Objects
	var out []Generated
	add := func(id string, r Rendering) error {
		stmt, err := tpl.Write(objs, r)
		if err != nil {
			return fmt.Errorf("mutation %s: %w", id, err)
		}
		out = append(out, s.Mutation(id, stmt))
		return nil
	}
	// withClauses adds a mutation of a name, then the same with each of
	// clauses that is written before the name on: the nearest, since an
	// ALTER may hold one at each of its items.
	withClauses := func(id string, r Rendering, clauses []string, kind TokKind, name string) error {
		if err := add(id, r); err != nil {
			return err
		}
		for _, clause := range clauses {
			if idx := tpl.clausesOf(clause, kind, name); len(idx) > 0 {
				if err := add(id+"+"+strings.ToLower(strings.ReplaceAll(clause, " ", "-")), r.On(idx...)); err != nil {
					return err
				}
			}
		}
		return nil
	}
	base := Rendering{}
	container, err := d.kind(d.Container)
	if err != nil {
		return nil, err
	}

	firstWithParts := ""
	for _, path := range tpl.Distinct(Object) {
		kind, err := d.kind(objs.KindOf(path))
		if err != nil {
			return nil, err
		}
		if kind.Missing == "" {
			return nil, fmt.Errorf("the dialect names no missing %s", kind.Name)
		}
		key := "obj:" + path
		holder, name, held := strings.Cut(path, ".")
		if !held {
			// a container, or an object that stands alone
			if err := add("case:"+path, base.With(key, strings.ToUpper(path))); err != nil {
				return nil, err
			}
			if err := withClauses("missing:"+path, base.With(key, kind.Missing), d.IfMissing, Object, path); err != nil {
				return nil, err
			}
			continue
		}
		if err := add("case:"+path, base.With(key, holder+"."+strings.ToUpper(name))); err != nil {
			return nil, err
		}
		if err := add("case-"+d.ContainerID+":"+path, base.With(key, strings.ToUpper(holder)+"."+name)); err != nil {
			return nil, err
		}
		if err := withClauses("missing:"+path, base.With(key, holder+"."+kind.Missing), d.IfMissing, Object, path); err != nil {
			return nil, err
		}
		if err := withClauses("missing-"+d.ContainerID+":"+path, base.With(key, container.Missing+"."+name), d.IfMissing, Object, path); err != nil {
			return nil, err
		}
		if !kind.HasParts {
			continue
		}
		if firstWithParts == "" {
			firstWithParts = path
		}
		for _, k := range c.Kinds {
			if !k.Releases.Has(s.Target.Release) || strings.EqualFold(k.Object, path) || !hasParts(objs, k.Object, tpl, path) {
				continue
			}
			x := objs.Get(k.Object)
			if x == nil {
				return nil, fmt.Errorf("kinds.tsv names %s, which the fixture lacks", k.Object)
			}
			if err := add("kind:"+path+"="+k.Label, base.With(key, x.Path)); err != nil {
				return nil, err
			}
		}
	}
	for _, path := range tpl.Distinct(Child) {
		kind, err := d.kind(objs.KindOf(path))
		if err != nil {
			return nil, err
		}
		if kind.Missing == "" {
			return nil, fmt.Errorf("the dialect names no missing %s", kind.Name)
		}
		key := "child:" + path
		if err := add("case:"+path, base.With(key, strings.ToUpper(LastPart(path)))); err != nil {
			return nil, err
		}
		if err := withClauses("missing:"+path, base.With(key, kind.Missing), d.IfMissing, Child, path); err != nil {
			return nil, err
		}
	}
	var all []int
	for i, tok := range tpl.Toks {
		if tok.Kind == Clause {
			all = append(all, i)
		}
	}
	if len(all) > 0 {
		if err := add("clauses-on", base.On(all...)); err != nil {
			return nil, err
		}
	}
	for i, tok := range tpl.Toks {
		if tok.Kind != New || i != firstNew(tpl, tok.Text) {
			continue
		}
		kind, err := d.kind(tok.Path)
		if err != nil {
			return nil, err
		}
		name, key := tok.Text, "new:"+tok.Text
		in := ""
		if kind.Holder != Alone {
			in = newNameContainer(d, tpl, i, objs)
		}
		for _, taken := range d.Taken(objs, kind.Name, in, firstWithParts) {
			if err := withClauses("collision:"+name+"="+taken, base.With(key, taken), d.IfTaken, New, name); err != nil {
				return nil, err
			}
		}
		if kind.CaseFolded {
			if err := add("case:"+name, base.With(key, strings.ToUpper(name))); err != nil {
				return nil, err
			}
		}
		most := d.MaxName
		if kind.MaxName > 0 {
			most = kind.MaxName
		}
		for _, n := range []int{most, most + 1} {
			long := name + strings.Repeat("x", n-len(name))
			if err := add(fmt.Sprintf("long%d:%s", n, name), base.With(key, long)); err != nil {
				return nil, err
			}
		}
	}
	return out, nil
}

// AlgorithmMutations is the mutation MySQL and its forks have beside every
// engine's: each of the ALGORITHM and LOCK clauses given, in an ALTER TABLE, a
// CREATE INDEX or a DROP INDEX, which asks how the engine makes the change.
// ALTER TABLE takes them before its other clauses, a list's first items, which
// every form of the statement accepts (alter_commands_modifier_list in MySQL's
// sql_yacc.yy): a partitioning clause takes no comma after them, and a
// statement with no clause takes them alone. The index statements take them
// last (opt_index_lock_and_algorithm).
func AlgorithmMutations(s *Subject, clauses []string) ([]Generated, error) {
	upper := strings.ToUpper(strings.TrimSpace(s.Written.Statement))
	isIndex := strings.HasPrefix(upper, "CREATE INDEX ") || strings.HasPrefix(upper, "CREATE UNIQUE INDEX ") ||
		strings.HasPrefix(upper, "CREATE FULLTEXT INDEX ") || strings.HasPrefix(upper, "CREATE SPATIAL INDEX ") ||
		strings.HasPrefix(upper, "DROP INDEX ")
	if !s.Mutable() || !strings.HasPrefix(upper, "ALTER TABLE ") && !isIndex {
		return nil, nil
	}
	var out []Generated
	for _, a := range clauses {
		stmt := s.Written.Statement + " " + a
		if !isIndex {
			head, rest, err := alterTableHead(s.Template, s.Objects)
			if err != nil {
				return nil, fmt.Errorf("mutation %s: %w", strings.ToLower(a), err)
			}
			r := strings.ToUpper(strings.TrimSpace(rest))
			switch {
			case r == "":
				stmt = head + " " + a
			case strings.HasPrefix(r, "PARTITION BY") || strings.HasPrefix(r, "REMOVE PARTITIONING"):
				stmt = head + " " + a + rest
			default:
				stmt = head + " " + a + "," + rest
			}
		}
		out = append(out, s.Mutation(strings.ToLower(a), stmt))
	}
	return out, nil
}

// alterTableHead splits an ALTER TABLE as written into "ALTER TABLE
// <table>" and the rest.
func alterTableHead(tpl Template, objs *Objects) (head, rest string, err error) {
	for i, tok := range tpl.Toks {
		if tok.Kind != Object {
			continue
		}
		h, err := Template{Toks: tpl.Toks[:i+1]}.Write(objs, Rendering{})
		if err != nil {
			return "", "", err
		}
		r, err := Template{Toks: tpl.Toks[i+1:]}.Write(objs, Rendering{})
		return h, r, err
	}
	return "", "", fmt.Errorf("an ALTER TABLE mutated by ALGORITHM and LOCK names its table with a marker")
}

// firstNew is the index of the first token writing a new name.
func firstNew(tpl Template, name string) int {
	for i, tok := range tpl.Toks {
		if tok.Kind == New && tok.Text == name {
			return i
		}
	}
	return -1
}

// newNameContainer is the container a new name at token i is created in: the
// container's marker or name written before it and a dot, else the
// dialect's Home.
func newNameContainer(d *Dialect, tpl Template, i int, objs *Objects) string {
	if i >= 1 {
		prev := tpl.Toks[i-1]
		if prev.Kind == Text && strings.HasSuffix(prev.Text, ".") {
			if prev.Text == "." && i >= 2 && tpl.Toks[i-2].Kind == Object {
				return tpl.Toks[i-2].Path
			}
			f := strings.FieldsFunc(strings.TrimSuffix(prev.Text, "."), func(r rune) bool {
				return r == ' ' || r == '(' || r == ',' || r == '`'
			})
			if len(f) > 0 && objs.KindOf(f[len(f)-1]) == d.Container {
				return f[len(f)-1]
			}
		}
	}
	return d.Home
}

// hasParts reports whether an object has every part the template names on
// the object at path.
func hasParts(objs *Objects, object string, tpl Template, path string) bool {
	for _, child := range tpl.Distinct(Child) {
		if strings.EqualFold(ParentOf(child), path) && objs.Get(object+"."+LastPart(child)) == nil {
			return false
		}
	}
	return true
}
