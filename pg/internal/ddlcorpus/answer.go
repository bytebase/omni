package ddlcorpus

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/bytebase/omni/enginetest/ddlcorpus"
)

// An Answer is what one release did with one case: the shared answer, its
// Site the site's name or the routine when the site is not known, and what
// a PostgreSQL error says besides.
type Answer struct {
	ddlcorpus.Answer
	Routine string // the function that raised the error
	Line    int
	Tree    string // the statement's parse tree, from FirstTreeRelease on; not written
}

// FirstTreeRelease is the first release that prints every field of a parse
// tree: outfuncs.c is generated from the node headers from 16 on, and 12
// prints ALTER TABLE as a bare ?.
const FirstTreeRelease = 16

// indentLines indents every line of s after its first, less a final
// newline, so that no line of an answer file starts a case or a release
// group.
func indentLines(s, indent string) string {
	return strings.ReplaceAll(strings.TrimRight(s, "\n"), "\n", "\n"+indent)
}

// errorFields are the fields of an error an answer writes after its message.
func errorLines(e *pgconn.PgError) []string {
	var ls []string
	add := func(name, v string) {
		if v != "" {
			ls = append(ls, name+": "+indentLines(v, "        "))
		}
	}
	add("detail", e.Detail)
	add("hint", e.Hint)
	if e.Position != 0 {
		ls = append(ls, fmt.Sprintf("position: %d", e.Position))
	}
	add("where", e.Where)
	add("internal query", e.InternalQuery)
	if e.InternalPosition != 0 {
		ls = append(ls, fmt.Sprintf("internal position: %d", e.InternalPosition))
	}
	add("schema", e.SchemaName)
	add("table", e.TableName)
	add("column", e.ColumnName)
	add("data type", e.DataTypeName)
	add("constraint", e.ConstraintName)
	return ls
}

// A Namer names the site of an error from its file, line, routine and
// message. A recording without one writes the routine.
type Namer func(file string, line int, routine, message string) (string, bool)

// noticeText writes a notice. Its site is its routine: sites are the checks
// that refuse (design §3.1), and a notice refuses nothing.
func noticeText(n *pgconn.Notice) string {
	s := fmt.Sprintf("%s: %s %s", strings.ToLower(n.SeverityUnlocalized), n.Code, indentLines(n.Message, "          "))
	if n.Detail != "" {
		s += "\n  detail: " + indentLines(n.Detail, "          ")
	}
	s += fmt.Sprintf("\n  site: %s (%s)", n.Routine, n.File)
	return s
}

func siteName(name Namer, file string, line int, routine, message string) (string, error) {
	if name == nil {
		return routine, nil
	}
	if s, ok := name(file, line, routine, message); ok {
		return s, nil
	}
	return "", fmt.Errorf("no site in the pin's source raises at %s:%d in %s", file, line, routine)
}

// renderer writes the difference between two snapshots.
type renderer struct {
	cats map[string]*catalog
}

var seqCatalog = &catalog{name: sequenceCatalog, cols: []column{{name: "last_value", typ: 20}, {name: "is_called", typ: 16}}}

func newRenderer(cats []*catalog) *renderer {
	r := &renderer{cats: map[string]*catalog{sequenceCatalog: seqCatalog}}
	for _, c := range cats {
		r.cats[c.name] = c
	}
	return r
}

// shown lists the columns a row shows, in order: what it stores, less its
// key OID, the columns written as one object reference, the excluded and
// flag columns, and stored parse trees, which show as what they reference;
// and its renderings.
func (r *renderer) shown(c *catalog) []string {
	var cols []string
	for _, col := range c.cols {
		switch {
		case col.name == "oid", excludedColumns[c.name+"."+col.name], refPart(c.name, col.name),
			flagColumns[c.name+"."+col.name] != "":
		case col.tree:
			cols = append(cols, col.name+" refs")
		default:
			cols = append(cols, col.name)
		}
	}
	sort.Strings(cols)
	return cols
}

// refPart reports a column an objectRef writes as the object it names.
func refPart(cat, col string) bool {
	for _, ref := range objectRefs[cat] {
		if col == ref.class || col == ref.obj || col == ref.sub {
			return true
		}
	}
	return false
}

// value writes one shown column of a row.
// A value that runs over lines (a rule's or a function's deparse) has its
// later lines indented, so that no line of an answer file starts a case or
// a release group.
func (r *renderer) value(c *catalog, rw *row, names map[string]string, col string) string {
	if tree, ok := strings.CutSuffix(col, " refs"); ok {
		return treeRefs(rw.raw[tree], names)
	}
	return indentLines(showValue(names, c, rw, col), "        ")
}

// delta renders the rows that differ between before and after. It fails
// when two rows read alike, since a header must name one row.
func (r *renderer) delta(before, after *snapshot) ([]string, error) {
	var out []string
	headers := map[string]bool{}
	for _, name := range sortedKeys(r.cats) {
		c := r.cats[name]
		b, a := before.rows[name], after.rows[name]
		var entries []string
		add := func(header, body string) error {
			if headers[header] {
				return fmt.Errorf("two rows read alike: %q; its header leaves out a key column", header)
			}
			headers[header] = true
			entries = append(entries, header+"\n"+body)
			return nil
		}
		for k, ar := range a {
			br, ok := b[k]
			if ok && br == ar {
				// A row fastReadout carried over from before: a built-in
				// row that did not move and names no user object, so it
				// renders as it did.
				continue
			}
			if !ok {
				if before.has(name, k) {
					return nil, fmt.Errorf("%s row %q was not read before the statement", name, ar.name)
				}
				var s strings.Builder
				for _, col := range r.shown(c) {
					fmt.Fprintf(&s, "      %s = %s\n", col, r.value(c, ar, after.names, col))
				}
				if err := add(fmt.Sprintf("+ %s  %s%s", name, ar.name, times(ar.count)), s.String()); err != nil {
					return nil, err
				}
				continue
			}
			// A row is changed when what it stores changed (~), and only
			// shows a change when the names it refers to did (≈).
			stored := br.count != ar.count
			for _, col := range c.cols {
				if !col.virtual && !excludedColumns[name+"."+col.name] && br.raw[col.name] != ar.raw[col.name] {
					stored = true
				}
			}
			var changed []string
			for col, flag := range flagColumns {
				if cat, field, _ := strings.Cut(col, "."); cat == name && br.raw[field] != ar.raw[field] {
					changed = append(changed, fmt.Sprintf("      %s\n", flag))
				}
			}
			if br.count != ar.count {
				changed = append(changed, fmt.Sprintf("      count: %d → %d\n", br.count, ar.count))
			}
			for _, col := range r.shown(c) {
				if bv, av := r.value(c, br, before.names, col), r.value(c, ar, after.names, col); bv != av {
					changed = append(changed, fmt.Sprintf("      %s: %s → %s\n", col, bv, av))
				}
			}
			sort.Strings(changed)
			mark := "~"
			if !stored {
				mark = "≈"
			}
			if len(changed) == 0 && stored {
				changed = append(changed, "      (a stored parse tree changed, and what it reads as did not)\n")
			}
			if len(changed) > 0 {
				if err := add(fmt.Sprintf("%s %s  %s", mark, name, br.name), strings.Join(changed, "")); err != nil {
					return nil, err
				}
			}
		}
		for k, br := range b {
			if !after.has(name, k) {
				if err := add(fmt.Sprintf("- %s  %s%s", name, br.name, times(br.count)), ""); err != nil {
					return nil, err
				}
			}
		}
		sort.Strings(entries)
		out = append(out, entries...)
	}
	return out, nil
}

func times(n int) string {
	if n > 1 {
		return fmt.Sprintf(" ×%d", n)
	}
	return ""
}

// baseline renders every row that names a user object.
func (r *renderer) baseline(s *snapshot) (string, error) {
	var b strings.Builder
	headers := map[string]bool{}
	for _, name := range sortedKeys(r.cats) {
		c := r.cats[name]
		var entries []string
		for _, rw := range s.rows[name] {
			if !rw.ref && atoi(rw.raw["oid"]) < firstUserOID {
				continue
			}
			header := fmt.Sprintf("%s  %s%s", name, rw.name, times(rw.count))
			if headers[header] {
				return "", fmt.Errorf("two rows of the baseline read alike: %q; its header leaves out a key column", header)
			}
			headers[header] = true
			var e strings.Builder
			e.WriteString(header + "\n")
			for _, col := range r.shown(c) {
				fmt.Fprintf(&e, "      %s = %s\n", col, r.value(c, rw, s.names, col))
			}
			entries = append(entries, e.String())
		}
		sort.Strings(entries)
		for _, e := range entries {
			b.WriteString(e)
		}
	}
	return b.String(), nil
}

// treeFields are the fields of a stored parse tree that hold a function, an
// operator, a type or a collation, from primnodes.h and parsenodes.h. The
// tree's deparse can hide a change of function (extract() is stored as
// date_part on 12 and as EXTRACT from 14, and no pg_depend row records it),
// so a tree is shown as the objects it references.
var treeFields = func() map[string]string {
	m := map[string]string{}
	for cat, fields := range map[string][]string{
		"pg_proc":     {"funcid", "aggfnoid", "winfnoid", "opfuncid", "hashfuncid", "negfuncid", "startInRangeFunc", "endInRangeFunc"},
		"pg_operator": {"opno", "opnos", "eqop", "sortop"},
		"pg_type": {"vartype", "consttype", "paramtype", "aggtype", "aggtranstype", "aggargtypes", "wintype", "refcontainertype",
			"refelemtype", "refrestype", "funcresulttype", "opresulttype", "resulttype", "casetype", "typeId", "array_typeid",
			"element_typeid", "row_typeid", "coalescetype", "minmaxtype", "type", "typid", "coltypes", "funccoltypes",
			"ctecoltypes", "colTypes"},
		"pg_collation": {"varcollid", "constcollid", "paramcollid", "aggcollid", "inputcollid", "wincollid", "refcollid", "funccollid",
			"opcollid", "resultcollid", "collOid", "casecollid", "collation", "array_collid", "coalescecollid",
			"minmaxcollid", "inputcollids", "colcollations", "funccolcollations", "ctecolcollations", "colCollations",
			"inRangeColl"},
	} {
		for _, f := range fields {
			m[f] = cat
		}
	}
	return m
}()

var treeField = regexp.MustCompile(`:([A-Za-z_]+) (\(o(?: [0-9]+)*\)|[0-9]+)`)

// treeRefs writes the objects a stored tree references, by name, sorted.
func treeRefs(tree string, names map[string]string) string {
	if tree == "∅" {
		return "∅"
	}
	seen := map[string]bool{}
	for _, m := range treeField.FindAllStringSubmatch(tree, -1) {
		cat, ok := treeFields[m[1]]
		if !ok {
			continue
		}
		for _, o := range oidsIn(m[2]) {
			if o != "0" {
				seen[nameIn(names, cat, o)] = true
			}
		}
	}
	if len(seen) == 0 {
		return "none"
	}
	return strings.Join(sortedKeys(seen), "; ")
}
