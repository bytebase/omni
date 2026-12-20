package pgsource

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite pg/testdata/ddl from the source trees")

// ddlDir holds the committed operation tables, one directory per tag.
const ddlDir = "../../testdata/ddl"

// testGuards reads the committed guards, which shape every table.
func testGuards(t testing.TB) []Guard {
	t.Helper()
	g, err := ReadGuards(filepath.Join(ddlDir, "guards.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	return g
}

// TestOperationTable builds each release's operation table and compares it
// with pg/testdata/ddl/<tag>; -update rewrites the files instead.
func TestOperationTable(t *testing.T) {
	for _, tag := range tags(t) {
		t.Run(tag, func(t *testing.T) {
			t.Parallel()
			tb, err := ReadTable(Tree(t, tag), testGuards(t))
			if err != nil {
				t.Fatal(err)
			}
			checkTable(t, tag, tb)
			files := render(tag, tb)
			dir := filepath.Join(ddlDir, tag)
			if *update {
				if err := os.MkdirAll(dir, 0o755); err != nil {
					t.Fatal(err)
				}
				for name, b := range files {
					if err := os.WriteFile(filepath.Join(dir, name), b, 0o644); err != nil {
						t.Fatal(err)
					}
				}
			} else {
				var names []string
				for name := range files {
					names = append(names, name)
				}
				sort.Strings(names)
				for _, name := range names {
					old, err := os.ReadFile(filepath.Join(dir, name))
					if err != nil {
						t.Errorf("%v (run with -update)", err)
						continue
					}
					if !bytes.Equal(old, files[name]) {
						t.Errorf("%s/%s differs from the source tree at line %d (run with -update)", tag, name, firstDiff(old, files[name]))
					}
				}
			}
			t.Logf("%s: %s", tag, counts(tb))
		})
	}
}

// checkTable holds a table to what the source says of a few operations.
func checkTable(t *testing.T, tag string, tb *Table) {
	t.Helper()
	if len(tb.Unresolved) > 0 {
		t.Errorf("unresolved: %v", tb.Unresolved)
	}
	major, _ := strconv.Atoi(strings.Split(strings.TrimPrefix(tag, "REL_"), "_")[0])
	ops := map[string]Operation{}
	for _, op := range tb.Operations {
		if _, dup := ops[op.Name]; dup {
			t.Errorf("operation %s twice", op.Name)
		}
		ops[op.Name] = op
	}
	internal := func(name string, want ...string) {
		t.Helper()
		op, ok := ops[name]
		if !ok {
			t.Errorf("no operation %s", name)
			return
		}
		for _, w := range want {
			if !contains(op.Internal, w) {
				t.Errorf("%s queues %v, missing %s", name, op.Internal, w)
			}
		}
	}
	internal("AlterTable TABLE AT_AlterColumnType", "AT_ReAddIndex", "AT_ReAddConstraint")
	if major >= 17 {
		internal("AlterTable TABLE AT_SetExpression", "AT_ReAddIndex", "AT_ReAddConstraint")
	}
	if major <= 17 {
		internal("AlterTable TABLE AT_SetNotNull", "AT_CheckNotNull")
	}
	// a subcommand that builds no index does not queue one
	if op := ops["AlterTable TABLE AT_DisableTrig"]; contains(op.Internal, "AT_AddIndex") {
		t.Errorf("AlterTable TABLE AT_DisableTrig queues %v", op.Internal)
	}
	statements := func(name string, want ...string) {
		t.Helper()
		op := ops[name]
		for _, w := range want {
			if !contains(op.Statements, w) {
				t.Errorf("%s makes statements %v, missing %s", name, op.Statements, w)
			}
		}
	}
	// An identity column's sequence is made by CREATE SEQUENCE and tied to
	// its column by ALTER SEQUENCE (design §3.2)
	statements("AlterTable TABLE AT_AddColumn", "CreateSeq", "AlterSeq")
	statements("AlterTable TABLE AT_AddIdentity", "CreateSeq", "AlterSeq")
	statements("AlterTable TABLE AT_SetIdentity", "AlterSeq")
	statements("Create", "CreateSeq", "Index")
	// transformAlterTableStmt turns the index and constraint statements of
	// ADD COLUMN into subcommands; they are not statements of its own
	if op := ops["AlterTable TABLE AT_AddColumn"]; contains(op.Statements, "Index") {
		t.Errorf("AlterTable TABLE AT_AddColumn makes statements %v", op.Statements)
	}
	if op := ops["AlterTable TABLE AT_DisableTrig"]; len(op.Statements) > 0 {
		t.Errorf("AlterTable TABLE AT_DisableTrig makes statements %v", op.Statements)
	}
	targets := map[string]string{
		"AlterTable TABLE AT_DropColumn":    "yes",
		"AlterTable SEQUENCE AT_DropColumn": "no",
		"AlterTable VIEW AT_ColumnDefault":  "yes",
	}
	if major >= 13 {
		// 12 checks SET STATISTICS's relation kind in ATPrepSetStatistics
		targets["AlterTable VIEW AT_SetStatistics"] = "no"
		targets["AlterTable INDEX AT_SetStatistics"] = "yes"
		targets["AlterTable MATVIEW AT_SetStatistics"] = "yes"
	}
	for name, want := range targets {
		if got := ops[name].Targets; got != want {
			t.Errorf("%s targets %q, want %q", name, got, want)
		}
	}
	for name, want := range map[string]string{
		"AlterTable TABLE AT_DropColumn": "yes",
		"Drop TABLE":                     "yes",
		"CreateRole":                     "no:cluster",
		"Grant":                          "no:privileges",
		"SecLabel":                       "no:security-label",
	} {
		if got := ops[name].Scope; got != want {
			t.Errorf("%s scope %q, want %q", name, got, want)
		}
	}
	// the keyword operations name the gram.y alternatives they come from
	for _, op := range tb.Operations {
		if op.Keyword == "" {
			continue
		}
		if op.Grammar == "" {
			t.Errorf("%s has no grammar alternative", op.Name)
		}
		for _, ref := range strings.Split(op.Grammar, ",") {
			rule, i, _ := strings.Cut(ref, ":")
			n, err := strconv.Atoi(i)
			if r := tb.gr.Rules[rule]; err != nil || r == nil || n >= len(r.Alts) {
				t.Errorf("%s: no alternative %s", op.Name, ref)
			}
		}
	}
	groups := map[string]Group{}
	for _, g := range tb.Groups {
		groups[g.Name] = g
	}
	keys := map[string]Site{}
	for _, s := range tb.Sites {
		keys[s.Key()] = s
	}
	depth := map[string]map[string]int{} // group -> site function -> least depth
	for _, r := range tb.Reach {
		if name, _, _ := strings.Cut(r.Site, "\t"); strings.HasPrefix(name, "@") {
			if !groups[name].InScope {
				t.Errorf("%s enters %s, which has no pool", r.Group, name)
			}
			continue
		}
		s, ok := keys[r.Site]
		if !ok {
			t.Errorf("%s reaches %q, not a DDL site", r.Group, r.Site)
			continue
		}
		if !groups[r.Group].InScope {
			t.Errorf("reach of %s, a group out of scope", r.Group)
		}
		m := depth[r.Group]
		if m == nil {
			m = map[string]int{}
			depth[r.Group] = m
		}
		if d, ok := m[s.Function]; !ok || r.Depth < d {
			m[s.Function] = r.Depth
		}
	}
	reaches := func(op, function string, max int) {
		t.Helper()
		d, ok := depth[ops[op].Group][function]
		switch {
		case max < 0 && ok:
			t.Errorf("%s reaches %s at depth %d", op, function, d)
		case max >= 0 && (!ok || d > max):
			t.Errorf("%s reaches %s at %d (%v), want at most %d", op, function, d, ok, max)
		}
	}
	reaches("AlterTable TABLE AT_DropColumn", "ATExecDropColumn", 1)
	reaches("AlterTable TABLE AT_AlterColumnType", "ATPrepAlterColumnType", 1)
	reaches("AlterTable TABLE AT_AttachPartition", "ATExecAttachPartitionIdx", 3)
	reaches("Rename TABLE COLUMN", "renameatt_check", 2)
	reaches("Create", "ATExecDropColumn", -1)
	reaches("AlterTable TABLE AT_DisableTrig", "ATExecDropColumn", -1)
}

// render writes a table as the files of pg/testdata/ddl/<tag>.
func render(tag string, tb *Table) map[string][]byte {
	head := func(b *bytes.Buffer, what string, columns ...string) {
		fmt.Fprintf(b, "# PostgreSQL %s: %s. Generated by TestOperationTable in pg/internal/pgsource\n", tag, what)
		fmt.Fprintf(b, "# (go test ./pg/internal/pgsource -run '^TestOperationTable$' -update); see ../README.md.\n")
		fmt.Fprintf(b, "# %s\n", strings.Join(columns, "\t"))
	}
	row := func(b *bytes.Buffer, cells ...string) {
		for i, c := range cells {
			if i > 0 {
				b.WriteByte('\t')
			}
			b.WriteString(escape(c))
		}
		b.WriteByte('\n')
	}
	files := map[string][]byte{}

	var b bytes.Buffer
	head(&b, "the DDL error sites", "name", "sqlstate", "via", "file", "start", "end", "format...")
	sites := append([]Site(nil), tb.Sites...)
	sort.Slice(sites, func(i, j int) bool { return sites[i].Key() < sites[j].Key() })
	for _, s := range sites {
		row(&b, append([]string{s.Name, s.SQLSTATE, s.Via, s.File, strconv.Itoa(s.StartLine), strconv.Itoa(s.EndLine)}, s.Formats...)...)
	}
	files["sites.tsv"] = bytes.Clone(b.Bytes())

	b.Reset()
	head(&b, "the DDL operations", "operation", "keyword", "node", "subkind", "group", "scope", "targets", "internal", "grammar", "types", "guarded", "kinds", "statements")
	for _, op := range tb.Operations {
		row(&b, op.Name, op.Keyword, op.Node, op.Subkind, op.Group, op.Scope, op.Targets,
			strings.Join(op.Internal, ","), op.Grammar, strings.Join(op.Types, ","), strings.Join(op.Guarded, ","),
			strings.Join(op.Kinds, ","), strings.Join(op.Statements, ","))
	}
	files["operations.tsv"] = bytes.Clone(b.Bytes())

	b.Reset()
	head(&b, "the entry groups", "group", "in scope", "operations", "entries")
	for _, g := range tb.Groups {
		in := "no"
		if g.InScope {
			in = "yes"
		}
		row(&b, g.Name, in, strconv.Itoa(len(g.Operations)), strings.Join(g.Entries, ","))
	}
	files["groups.tsv"] = bytes.Clone(b.Bytes())

	b.Reset()
	head(&b, "the DDL sites each in-scope entry group reaches", "group", "depth", "site", "format...")
	for _, r := range tb.Reach {
		name, formats, _ := strings.Cut(r.Site, "\t")
		cells := []string{r.Group, strconv.Itoa(r.Depth), name}
		if formats != "" {
			cells = append(cells, strings.Split(formats, "\t")...)
		}
		row(&b, cells...)
	}
	files["reach.tsv"] = bytes.Clone(b.Bytes())
	return files
}

// escape writes a cell on one line: backslash, tab, newline and carriage
// return as \\, \t, \n and \r.
func escape(s string) string {
	if !strings.ContainsAny(s, "\\\t\n\r") {
		return s
	}
	return strings.NewReplacer(`\`, `\\`, "\t", `\t`, "\n", `\n`, "\r", `\r`).Replace(s)
}

func firstDiff(a, b []byte) int {
	al, bl := bytes.Split(a, []byte("\n")), bytes.Split(b, []byte("\n"))
	for i := range al {
		if i >= len(bl) || !bytes.Equal(al[i], bl[i]) {
			return i + 1
		}
	}
	return len(al) + 1
}

// tableCounts are the numbers a release's table is summed up by.
type tableCounts struct {
	ops, keywordOps, inScope, groups, inScopeGroups int
	sites, ereport, sameFormat, sameFormatSites     int
	near, specific, pairsNear, pairs                int
}

func (c tableCounts) String() string {
	return fmt.Sprintf("operations %d (keyword %d, in scope %d), groups %d (in scope %d), DDL sites %d (ereport %d; %d function-format groups hold %d), "+
		"sites within two calls %d (specific %d), pairs within two calls %d, at any depth %d",
		c.ops, c.keywordOps, c.inScope, c.groups, c.inScopeGroups, c.sites, c.ereport, c.sameFormat, c.sameFormatSites,
		c.near, c.specific, c.pairsNear, c.pairs)
}

// counts sums up a table. A site is specific when at most three in-scope
// operations reach it within two calls.
func counts(tb *Table) tableCounts {
	var c tableCounts
	c.ops = len(tb.Operations)
	opsOf := map[string]int{}
	for _, op := range tb.Operations {
		if op.Keyword != "" {
			c.keywordOps++
		}
		if op.Scope == "yes" {
			c.inScope++
			opsOf[op.Group]++
		}
	}
	c.groups = len(tb.Groups)
	for _, g := range tb.Groups {
		if g.InScope {
			c.inScopeGroups++
		}
	}
	c.sites = len(tb.Sites)
	same := map[string]int{}
	for _, s := range tb.Sites {
		if s.Via == "ereport" || s.Via == "ereport-elevel" {
			c.ereport++
		}
		same[s.Function+"\t"+strings.Join(s.Formats, "\t")]++
	}
	for _, n := range same {
		if n > 1 {
			c.sameFormat++
			c.sameFormatSites += n
		}
	}
	near := map[string]int{}
	for _, r := range tb.Reach {
		c.pairs++
		if r.Depth <= 2 {
			c.pairsNear++
			near[r.Site] += opsOf[r.Group]
		}
	}
	c.near = len(near)
	for _, n := range near {
		if n <= 3 {
			c.specific++
		}
	}
	return c
}
