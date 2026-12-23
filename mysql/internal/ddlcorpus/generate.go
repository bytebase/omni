package ddlcorpus

import (
	"fmt"
	"strings"

	"github.com/bytebase/omni/enginetest/ddlcorpus"
)

// A Generated case is one statement a target runs: a case as written, or a
// mutation of a success case.
type Generated struct {
	ID        string
	Family    string
	Op        string
	Intent    string // what the case means to show on this target; "" for a mutation, which is a question
	Setup     []string
	Statement string
	Mutation  bool
}

func (g Generated) key() string { return strings.Join(g.Setup, "\x00") + "\x01" + g.Statement }

// Generate writes every case a target runs, in order: each family's cases
// as written, then the mutations of its success cases. A mutation that
// writes what a case as written already does is dropped, since the case as
// written carries an intent.
func (c *Corpus) Generate(t ddlcorpus.Target, objs *Objects) ([]Generated, error) {
	var written, mutations []Generated
	for _, fam := range c.Families {
		for _, cs := range fam.Cases {
			if !cs.Releases.Has(t.Release) {
				continue
			}
			tpl := ddlcorpus.ParseTemplate(cs.Statement, Clauses)
			stmt, err := tpl.Write(objs, ddlcorpus.Rendering{})
			if err != nil {
				return nil, fmt.Errorf("%s: %w", cs.ID, err)
			}
			var setup []string
			if strings.TrimSpace(cs.Setup) != "" {
				s, err := ddlcorpus.ParseTemplate(cs.Setup, Clauses).Write(objs, ddlcorpus.Rendering{})
				if err != nil {
					return nil, fmt.Errorf("%s: setup: %w", cs.ID, err)
				}
				setup = []string{s}
			}
			intent := cs.Intent.At(t)
			written = append(written, Generated{ID: cs.ID, Family: fam.Name, Op: cs.Op, Intent: intent, Setup: setup, Statement: stmt})
			// Only what is marked varies: a success case written without
			// markers is fixed text, and has no mutations.
			if intent != "success" || !tpl.Marked() {
				continue
			}
			ms, err := c.mutate(t, objs, fam.Name, cs, tpl, setup)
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

// algorithms are the ALGORITHM and LOCK clauses a mutation adds to an
// ALTER TABLE, CREATE INDEX or DROP INDEX: whether the server can make the
// change in place, without a copy, or without blocking writes is what they
// ask.
var algorithms = []string{"ALGORITHM=INSTANT", "ALGORITHM=INPLACE", "ALGORITHM=COPY", "LOCK=NONE", "LOCK=SHARED", "LOCK=EXCLUSIVE"}

// maxName is the longest identifier MySQL takes (NAME_CHAR_LEN).
const maxName = 64

// missingName is the name a missing: mutation writes for an object of a
// kind: one the fixture does not hold.
var missingName = map[string]string{
	"database": "db_missing", "table": "t_missing", "trigger": "trg_missing",
	"procedure": "p_missing", "function": "f_missing", "event": "ev_missing",
}

// caseFolded are the kinds of a new name the case: mutation writes in upper
// case: those lower_case_table_names, or the data dictionary's collation,
// decides how they are stored and found.
var caseFolded = map[string]bool{"database": true, "table": true, "view": true, "trigger": true,
	"procedure": true, "function": true, "event": true}

// mutate derives the mutations of one success case:
//
//   - algorithm: each ALGORITHM and LOCK clause, after an ALTER TABLE's
//     table and at the end of a CREATE or DROP INDEX;
//   - case, case-db: an object's name, and its database's, in upper case;
//   - missing, missing-db: an object, a part or a database the fixture does
//     not hold; with every IF EXISTS on too;
//   - kind: each table of kinds.tsv in place of a table or view, when it has
//     the columns the case names;
//   - clauses-on: every clause marker on;
//   - collision: a name the statement creates written as one that is taken;
//     with every IF NOT EXISTS, or OR REPLACE, on too;
//   - case: a name the statement creates in upper case, for the kinds whose
//     names fold;
//   - long64, long65: a name the statement creates as long as the server
//     takes, and one past it.
func (c *Corpus) mutate(t ddlcorpus.Target, objs *Objects, family string, cs ddlcorpus.Case, tpl ddlcorpus.Template, setup []string) ([]Generated, error) {
	var out []Generated
	add := func(id string, r ddlcorpus.Rendering) error {
		stmt, err := tpl.Write(objs, r)
		if err != nil {
			return fmt.Errorf("mutation %s: %w", id, err)
		}
		out = append(out, Generated{ID: cs.ID + "/" + id, Family: family, Op: cs.Op, Setup: setup, Statement: stmt, Mutation: true})
		return nil
	}
	ifExists := tpl.ClauseIndexes("IF EXISTS")
	ifNotExists := tpl.ClauseIndexes("IF NOT EXISTS")
	orReplace := tpl.ClauseIndexes("OR REPLACE")
	// withClause adds a mutation, then the same with the clauses on.
	withClause := func(id string, r ddlcorpus.Rendering, name string, idx []int) error {
		if err := add(id, r); err != nil {
			return err
		}
		if len(idx) == 0 {
			return nil
		}
		return add(id+"+"+name, r.On(idx...))
	}
	base := ddlcorpus.Rendering{}

	if err := c.algorithmMutations(cs, tpl, objs, &out, family, setup); err != nil {
		return nil, err
	}

	objects := tpl.Distinct(ddlcorpus.Object)
	for _, path := range objects {
		kind := objs.kindOf(path)
		key := "obj:" + path
		db, name, qualified := strings.Cut(path, ".")
		if !qualified {
			// a database
			if err := add("case:"+path, base.With(key, strings.ToUpper(path))); err != nil {
				return nil, err
			}
			if err := withClause("missing:"+path, base.With(key, missingName["database"]), "if-exists", ifExists); err != nil {
				return nil, err
			}
			continue
		}
		if err := add("case:"+path, base.With(key, db+"."+strings.ToUpper(name))); err != nil {
			return nil, err
		}
		if err := add("case-db:"+path, base.With(key, strings.ToUpper(db)+"."+name)); err != nil {
			return nil, err
		}
		if err := withClause("missing:"+path, base.With(key, db+"."+missingName[kind]), "if-exists", ifExists); err != nil {
			return nil, err
		}
		if err := withClause("missing-db:"+path, base.With(key, missingName["database"]+"."+name), "if-exists", ifExists); err != nil {
			return nil, err
		}
		if kind != "table" {
			continue
		}
		for _, k := range c.Kinds {
			if !k.Releases.Has(t.Release) || strings.EqualFold(k.Object, path) || !hasColumns(objs, k.Object, tpl, path) {
				continue
			}
			x := objs.get(k.Object)
			if x == nil {
				return nil, fmt.Errorf("kinds.tsv names %s, which the fixture lacks", k.Object)
			}
			if err := add("kind:"+path+"="+k.Label, base.With(key, x.Path)); err != nil {
				return nil, err
			}
		}
	}
	for _, path := range tpl.Distinct(ddlcorpus.Child) {
		key := "child:" + path
		if err := add("case:"+path, base.With(key, strings.ToUpper(ddlcorpus.LastPart(path)))); err != nil {
			return nil, err
		}
		if err := withClause("missing:"+path, base.With(key, "zz_missing"), "if-exists", ifExists); err != nil {
			return nil, err
		}
	}
	if all := append(append(append([]int(nil), ifExists...), ifNotExists...), orReplace...); len(all) > 0 {
		if err := add("clauses-on", base.On(all...)); err != nil {
			return nil, err
		}
	}
	for i, tok := range tpl.Toks {
		if tok.Kind != ddlcorpus.New || i != firstNew(tpl, tok.Text) {
			continue
		}
		name, kind, key := tok.Text, tok.Path, "new:"+tok.Text
		for _, taken := range collisions(tpl, i, objs, objects) {
			r := base.With(key, taken)
			id := "collision:" + name + "=" + taken
			if err := withClause(id, r, "if-not-exists", ifNotExists); err != nil {
				return nil, err
			}
			if len(orReplace) > 0 {
				if err := add(id+"+or-replace", r.On(orReplace...)); err != nil {
					return nil, err
				}
			}
		}
		if caseFolded[kind] {
			if err := add("case:"+name, base.With(key, strings.ToUpper(name))); err != nil {
				return nil, err
			}
		}
		for _, n := range []int{maxName, maxName + 1} {
			long := name + strings.Repeat("x", n-len(name))
			if err := add(fmt.Sprintf("long%d:%s", n, name), base.With(key, long)); err != nil {
				return nil, err
			}
		}
	}
	return out, nil
}

// algorithmMutations adds the ALGORITHM and LOCK mutations of an ALTER
// TABLE, CREATE INDEX or DROP INDEX. ALTER TABLE takes them before its
// other clauses, a list's first items, which every form of the statement
// accepts (alter_commands_modifier_list in sql_yacc.yy): a partitioning
// clause takes no comma after them, and a statement with no clause takes
// them alone. The index statements take them last
// (opt_index_lock_and_algorithm).
func (c *Corpus) algorithmMutations(cs ddlcorpus.Case, tpl ddlcorpus.Template, objs *Objects, out *[]Generated, family string, setup []string) error {
	upper := strings.ToUpper(strings.TrimSpace(cs.Statement))
	isIndex := strings.HasPrefix(upper, "CREATE INDEX ") || strings.HasPrefix(upper, "CREATE UNIQUE INDEX ") ||
		strings.HasPrefix(upper, "CREATE FULLTEXT INDEX ") || strings.HasPrefix(upper, "CREATE SPATIAL INDEX ") ||
		strings.HasPrefix(upper, "DROP INDEX ")
	if !strings.HasPrefix(upper, "ALTER TABLE ") && !isIndex {
		return nil
	}
	stmt, err := tpl.Write(objs, ddlcorpus.Rendering{})
	if err != nil {
		return err
	}
	for _, a := range algorithms {
		var s string
		if isIndex {
			s = stmt + " " + a
		} else {
			head, rest, err := alterTableHead(tpl, objs)
			if err != nil {
				return fmt.Errorf("mutation %s: %w", strings.ToLower(a), err)
			}
			r := strings.ToUpper(strings.TrimSpace(rest))
			switch {
			case r == "":
				s = head + " " + a
			case strings.HasPrefix(r, "PARTITION BY") || strings.HasPrefix(r, "REMOVE PARTITIONING"):
				s = head + " " + a + rest
			default:
				s = head + " " + a + "," + rest
			}
		}
		*out = append(*out, Generated{ID: cs.ID + "/" + strings.ToLower(a), Family: family, Op: cs.Op, Setup: setup, Statement: s, Mutation: true})
	}
	return nil
}

// alterTableHead splits an ALTER TABLE as written into "ALTER TABLE
// <table>" and the rest.
func alterTableHead(tpl ddlcorpus.Template, objs *Objects) (head, rest string, err error) {
	for i, tok := range tpl.Toks {
		if tok.Kind != ddlcorpus.Object {
			continue
		}
		h, err := ddlcorpus.Template{Toks: tpl.Toks[:i+1]}.Write(objs, ddlcorpus.Rendering{})
		if err != nil {
			return "", "", err
		}
		r, err := ddlcorpus.Template{Toks: tpl.Toks[i+1:]}.Write(objs, ddlcorpus.Rendering{})
		return h, r, err
	}
	return "", "", fmt.Errorf("an ALTER TABLE mutated by ALGORITHM and LOCK names its table with a marker")
}

// firstNew is the index of the first token writing a new name.
func firstNew(tpl ddlcorpus.Template, name string) int {
	for i, tok := range tpl.Toks {
		if tok.Kind == ddlcorpus.New && tok.Text == name {
			return i
		}
	}
	return -1
}

// collisions are the names a new name at token i is written as to collide:
// a part of the case's first table of the new name's kind, or an object of
// its kind in the database it is created in. A constraint collides with a
// CHECK and with a FOREIGN KEY, which MySQL names in one space each.
func collisions(tpl ddlcorpus.Template, i int, objs *Objects, objects []string) []string {
	kind := tpl.Toks[i].Path
	firstTable := ""
	for _, p := range objects {
		if objs.kindOf(p) == "table" {
			firstTable = p
			break
		}
	}
	first := func(xs []string) []string {
		for _, x := range xs {
			if x != "PRIMARY" {
				return []string{x}
			}
		}
		return nil
	}
	switch kind {
	case "column", "index", "partition":
		if firstTable == "" {
			return nil
		}
		return first(objs.parts(firstTable, kind))
	case "constraint":
		// The fixture's CHECK and FOREIGN KEY, where the release keeps the
		// CHECK (8.0.16).
		var out []string
		for _, p := range []string{"rel.t_check.chk_b", "rel.t_child.fk_child"} {
			if x := objs.get(p); x != nil {
				out = append(out, ddlcorpus.LastPart(x.Path))
			}
		}
		return out
	case "database":
		return []string{"rel"}
	case "table", "view":
		// t_plain where the database has it: the plainest table.
		db := newNameDatabase(tpl, i, objs)
		if x := objs.get(db + ".t_plain"); x != nil {
			return []string{ddlcorpus.LastPart(x.Path)}
		}
		return first(objs.named(db, "table"))
	case "trigger", "procedure", "function", "event":
		return first(objs.named(newNameDatabase(tpl, i, objs), kind))
	}
	return nil
}

// newNameDatabase is the database a new name at token i is created in: the
// database marker or name written before it and a dot, else rel.
func newNameDatabase(tpl ddlcorpus.Template, i int, objs *Objects) string {
	if i >= 1 {
		prev := tpl.Toks[i-1]
		if prev.Kind == ddlcorpus.Text && strings.HasSuffix(prev.Text, ".") {
			if prev.Text == "." && i >= 2 && tpl.Toks[i-2].Kind == ddlcorpus.Object {
				return tpl.Toks[i-2].Path
			}
			f := strings.FieldsFunc(strings.TrimSuffix(prev.Text, "."), func(r rune) bool {
				return r == ' ' || r == '(' || r == ',' || r == '`'
			})
			if len(f) > 0 && objs.kindOf(f[len(f)-1]) == "database" {
				return f[len(f)-1]
			}
		}
	}
	return "rel"
}

// hasColumns reports whether a table has every part the template names on
// the table at path.
func hasColumns(objs *Objects, table string, tpl ddlcorpus.Template, path string) bool {
	for _, child := range tpl.Distinct(ddlcorpus.Child) {
		if strings.EqualFold(ddlcorpus.ParentOf(child), path) && objs.get(table+"."+ddlcorpus.LastPart(child)) == nil {
			return false
		}
	}
	return true
}
