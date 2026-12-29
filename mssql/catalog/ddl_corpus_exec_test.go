package catalog

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/bytebase/omni/enginetest/astdump"
	enginecorpus "github.com/bytebase/omni/enginetest/ddlcorpus"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/mssql/ast"
	"github.com/bytebase/omni/mssql/internal/ddlcorpus"
	mssqlparser "github.com/bytebase/omni/mssql/parser"
)

// TestDDLCorpusExec holds catalog.Exec, on each target of the DDL corpus, to
// what that target did with each case: whether it took the statement or the
// error number it refused it with, and the rows of its catalog the statement
// changed. Each case loads the fixture its release builds into a new catalog
// and runs the case's setup and statement on it.
//
// omni.tsv keeps both results of every case, and omni_changes.tsv where the
// changed rows differ (enginecorpus.Judge says how, and what writes them).
// omni's result is "ok", an error number, "syntax" for a statement omni's
// parser refuses without one, "skip", "panic", or "setup:" and one of those.
// A case that runs outside a transaction too is judged by that twin alone,
// since the catalog models no transaction, and one the server refuses for the
// rows of a table is not judged where omni takes it, since it holds no rows.
func TestDDLCorpusExec(t *testing.T) {
	c, err := ddlcorpus.Load(ddlCorpus)
	if err != nil {
		t.Fatal(err)
	}
	answers, err := enginecorpus.ReadAnswers(ddlCorpus, ddlcorpus.TargetNames(), ddlCorpusBy)
	if err != nil {
		t.Fatal(err)
	}
	var targets []enginecorpus.Target
	for _, tg := range ddlcorpus.Targets {
		if _, ok := answers.On[tg.String()]; ok {
			targets = append(targets, tg)
		}
	}
	read, err := newCorpusReader(answers, targets)
	if err != nil {
		t.Fatal(err)
	}
	judge := &enginecorpus.Judge{Dir: ddlCorpus, Answers: answers, Targets: targets, Engine: "SQL Server", Name: "mssql",
		Agrees:  func(engine, omni string) bool { return omni == "syntax" && syntaxCodes[engine] },
		Compare: read.comparison()}
	judge.Check(t, func() ([]*enginecorpus.Judged, error) { return judgeCorpus(c, judge, targets) })
}

// syntaxCodes are the numbers SQL Server's parser gives a statement it cannot
// read, for which omni's parser gives none.
var syntaxCodes = map[string]bool{"102": true, "156": true, "319": true, "111": true, "1018": true, "1035": true}

// rowCodes are the numbers SQL Server refuses a statement with for the rows a
// table holds, which the catalog does not: NULLs, duplicates, a constraint
// they break, a value a type does not take, a row that does not fit.
var rowCodes = func() map[string]bool {
	out := map[string]bool{}
	for _, code := range strings.Fields("515 547 1505 4901 220 232 235 236 241 242 244 245 248 295 511 576 1946 2628 8114 8115 8134 8152 8169 9400 9420") {
		out[code] = true
	}
	return out
}()

// judgeCorpus returns what omni does with each target's cases, and with each
// statement of its fixture it refuses.
func judgeCorpus(c *ddlcorpus.Corpus, judge *enginecorpus.Judge, targets []enginecorpus.Target) ([]*enginecorpus.Judged, error) {
	otherSQL, err := os.ReadFile(filepath.Join(ddlCorpus, "other.sql"))
	if err != nil {
		return nil, err
	}
	other := New()
	if _, err := other.Exec(string(otherSQL), nil); err != nil {
		return nil, fmt.Errorf("other.sql: %w", err)
	}
	var out []*enginecorpus.Judged
	for _, tg := range targets {
		cases, err := c.TargetCases(tg)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", tg, err)
		}
		fixture := batchesOf(enginecorpus.FixtureFor(c.Fixture, tg.Release))
		j := judge.Target(tg)
		cat, refused := newCorpusCatalog(tg, fixture, other)
		for stmt, v := range refused {
			j.Refused(stmt, v)
		}
		base := cat.Read()
		j.Fixture(base)
		// Of two cases with one text the corpus keeps one, so a twin may go by
		// the id of another case.
		does := func(g enginecorpus.Generated) string {
			return strings.Join(g.Setup, "\x00") + "\x01" + g.Statement
		}
		twins := map[string]bool{}
		for _, g := range cases {
			twins[does(g)] = twins[does(g)] || g.Mode != ""
		}
		twin := func(g enginecorpus.Generated) bool { return g.Mode == "" && twins[does(g)] }
		did := make([]enginecorpus.Did, len(cases))
		var wg sync.WaitGroup
		next := make(chan int)
		for range runtime.GOMAXPROCS(0) {
			wg.Go(func() {
				for i := range next {
					cat, _ := newCorpusCatalog(tg, fixture, other)
					did[i] = judge.Run(cat, cases[i].Setup, cases[i].Statement, base)
				}
			})
		}
		for i := range cases {
			if !twin(cases[i]) {
				next <- i
			}
		}
		close(next)
		wg.Wait()
		for i, g := range cases {
			text, _ := judge.Answers.Answer(g.ID, tg.String())
			if twin(g) || did[i].Result == "ok" && rowCodes[enginecorpus.ResultOf(text)] {
				j.Unjudged(g.ID)
				continue
			}
			j.Case(g.ID, did[i])
		}
		out = append(out, j)
	}
	return out, nil
}

// A corpusFixture is what builds the fixture, split once for all the cases of
// a target.
type corpusFixture struct {
	batches []corpusBatch
	text    string // in lower case, for corpusCatalog
}

// A corpusBatch is a batch of a fixture's file, the unit the server takes: one
// that omni cannot read is one refusal, and the others build what they build.
type corpusBatch struct {
	sql, file string
	line      int
}

func batchesOf(files []enginecorpus.FixtureFile) *corpusFixture {
	var out corpusFixture
	for _, f := range files {
		out.text += strings.ToLower(f.Text) + "\n"
		at := 0
		for _, batch := range ddlcorpus.SplitBatches(f.Text) {
			at += strings.Index(f.Text[at:], batch)
			out.batches = append(out.batches, corpusBatch{batch, f.Name, 1 + strings.Count(f.Text[:at], "\n")})
			at += len(batch)
		}
	}
	return &out
}

// A corpusCatalog is the catalog a case runs on, with the text of what ran on
// it, which tells a constraint's name that was written from one Exec made.
type corpusCatalog struct {
	c         *Catalog
	text      strings.Builder
	collation string // the database's
}

// newCorpusCatalog is a catalog of the database the cases run in, beside the
// other one the server holds, with the fixture run on it, and omni's result
// for each of the fixture's statements it refuses, by file and line.
func newCorpusCatalog(t enginecorpus.Target, fixture *corpusFixture, other *Catalog) (*corpusCatalog, map[string]string) {
	cat := &corpusCatalog{c: New()}
	empty := cat.c.Metadata()
	empty.Name = ddlcorpus.DatabaseName
	empty.Collation, _ = ddlcorpus.Collation(t.Profile)
	cat.collation = empty.Collation
	ctx := context.Background()
	if err := cat.c.LoadMetadata(ctx, empty); err != nil {
		return cat, map[string]string{"(load)": err.Error()}
	}
	if err := cat.c.LoadMetadataInto(ctx, other.Metadata(), "other"); err != nil {
		return cat, map[string]string{"(load)": err.Error()}
	}
	refused := map[string]string{}
	cat.text.WriteString(fixture.text)
	for _, b := range fixture.batches {
		res, err := cat.c.Exec(b.sql, &ExecOptions{ContinueOnError: true})
		if err != nil {
			refused[fmt.Sprintf("%s:%d", b.file, b.line)] = errorVerdict(err)
		}
		for _, x := range res {
			if x.Error != nil {
				refused[fmt.Sprintf("%s:%d", b.file, b.line+x.Line-1)] = errorVerdict(x.Error)
			}
		}
	}
	return cat, refused
}

// Exec runs every statement of a batch, as the server goes on after most
// refusals, and returns the first refusal.
func (x *corpusCatalog) Exec(sql string) (v string) {
	defer func() {
		if recover() != nil {
			v = "panic"
		}
	}()
	x.text.WriteString(strings.ToLower(sql) + "\n")
	res, err := x.c.Exec(sql, &ExecOptions{ContinueOnError: true})
	if err != nil {
		return errorVerdict(err)
	}
	v = "skip"
	for _, r := range res {
		if r.Error != nil {
			return errorVerdict(r.Error)
		}
		if !r.Skipped {
			v = "ok"
		}
	}
	return v
}

func errorVerdict(err error) string {
	var refusal *Error
	var syntax *mssqlparser.ParseError
	switch {
	case errors.As(err, &refusal) && refusal.Code > 0:
		return strconv.Itoa(refusal.Code)
	case errors.As(err, &syntax):
		if syntax.Code > 0 {
			return strconv.Itoa(syntax.Code)
		}
		return "syntax"
	}
	return "error"
}

const (
	corpusHeap      = "<heap>"
	corpusGenerated = "<generated>"
)

// Read is the catalog's state in the readout's relations.
func (x *corpusCatalog) Read() *enginecorpus.Snapshot {
	s := enginecorpus.NewSnapshot()
	text := x.text.String()
	count := map[string]int{}
	// made is a constraint's name as an answer writes it: the server's own
	// form of one that no statement wrote. The server cuts the table's name
	// after 9 characters, or the column's after 5 and the table's after 9.
	made := func(schema, name, kind, table, column string) string {
		if strings.Contains(text, strings.ToLower(name)) {
			return schema + "." + name
		}
		cut := func(s string, n int) string { return s[:min(n, len(s))] }
		stand := kind + "__" + cut(table, 9) + "__"
		if column != "" {
			stand += cut(column, 5) + "__"
		}
		stand = schema + "." + stand + corpusGenerated
		count[stand]++
		if n := count[stand]; n > 1 {
			stand += "#" + strconv.Itoa(n)
		}
		return stand
	}
	add := func(relation, name string, cols ...string) {
		row := &enginecorpus.Row{Name: name, Cols: map[string]string{}}
		for i := 0; i < len(cols); i += 2 {
			row.Cols[cols[i]] = cols[i+1]
		}
		key := name
		for n := 2; s.Add(relation, key, row) != nil; n++ {
			key = fmt.Sprintf("%s (%d)", name, n) // the catalog holds two of one name
			row.Name = key
		}
	}
	flag := strconv.FormatBool
	// The catalog says a constraint is not validated only where nothing else
	// says that the server does not trust it.
	untrusted := func(disabled, notValidated, notForReplication bool) bool {
		return disabled || notValidated || notForReplication
	}
	comment := func(on, text string) {
		if text != "" {
			add("extended_properties", on+".MS_Description", "value", text)
		}
	}
	types := map[string]string{} // the user's types, each with its base
	for _, sc := range x.c.schemas {
		for _, ty := range sc.UserDefinedTypes {
			types[strings.ToLower(sc.Name+"."+ty.Name)] = ty.BaseType
		}
	}
	indexes := func(schema, object string, list []*metadata.IndexMetadata, stored []string, heapCompression string) {
		on := schema + "." + object
		clustered := false
		for _, ix := range list {
			name := on + "." + ix.Name
			desc := ix.Type
			if desc == "" { // what the catalog leaves unsaid, as indexTypesEqual reads it
				desc = "NONCLUSTERED"
				if ix.IsConstraint && ix.Primary {
					desc = "CLUSTERED"
				}
			}
			if ix.IsConstraint {
				kind := "UQ"
				if ix.Primary {
					kind = "PK"
				}
				key := made(schema, ix.Name, kind, object, "")
				constraint := "UNIQUE_CONSTRAINT"
				if ix.Primary {
					constraint = "PRIMARY_KEY_CONSTRAINT"
				}
				add("objects", key, "type_desc", constraint, "parent_object", on)
				add("key_constraints", key)
				name = on + "." + strings.TrimPrefix(key, schema+".")
				comment(key, ix.Comment)
			} else {
				comment(name, ix.Comment)
			}
			clustered = clustered || strings.HasPrefix(desc, "CLUSTERED")
			filter := enginecorpus.Null
			if _, f, ok := strings.Cut(ix.Definition, "WHERE "); ok {
				filter = f
			}
			add("indexes", name, "type_desc", desc, "is_unique", flag(ix.Unique), "is_primary_key", flag(ix.Primary),
				"is_unique_constraint", flag(ix.IsConstraint && !ix.Primary), "filter_definition", filter)
			compression := ix.DataCompression
			if compression == "" {
				compression = "NONE"
				if strings.HasSuffix(desc, "COLUMNSTORE") {
					compression = "COLUMNSTORE"
				}
			}
			if desc == "SPATIAL" || strings.Contains(desc, "XML") {
				continue // the server keeps its rows, and lists its column with no place in a key
			}
			add("partitions", name+".1", "data_compression_desc", compression)
			if strings.HasSuffix(desc, "COLUMNSTORE") {
				// It has no key: the server lists its columns, of a clustered
				// one all that the table stores, as included.
				cols := ix.Expressions
				if desc == "CLUSTERED COLUMNSTORE" {
					cols = stored
				}
				for _, col := range cols {
					add("index_columns", name+"."+col, "key_ordinal", "0", "is_descending_key", "false", "is_included_column", "true")
				}
				continue
			}
			for i, col := range ix.Expressions {
				add("index_columns", name+"."+col, "key_ordinal", strconv.Itoa(i+1),
					"is_descending_key", flag(i < len(ix.Descending) && ix.Descending[i]), "is_included_column", "false")
			}
			for _, col := range indexIncludeColumns(ix.Definition) {
				add("index_columns", name+"."+col, "key_ordinal", "0", "is_descending_key", "false", "is_included_column", "true")
			}
		}
		if !clustered && heapCompression != "no heap" {
			add("indexes", on+"."+corpusHeap, "type_desc", "HEAP", "is_unique", "false", "is_primary_key", "false",
				"is_unique_constraint", "false", "filter_definition", enginecorpus.Null)
			if heapCompression == "" {
				heapCompression = "NONE"
			}
			add("partitions", on+"."+corpusHeap+".1", "data_compression_desc", heapCompression)
		}
	}
	triggers := func(schema, object string, list []*metadata.TriggerMetadata) {
		for _, tr := range list {
			n := schema + "." + tr.Name
			add("objects", n, "type_desc", "SQL_TRIGGER", "parent_object", schema+"."+object)
			add("triggers", n, "parent", schema+"."+object, "is_disabled", flag(tr.Disabled))
			comment(n, tr.Comment)
		}
	}
	for _, sc := range x.c.schemas {
		add("schemas", sc.Name)
		comment(sc.Name, sc.Comment)
		for _, tb := range sc.Tables {
			if strings.HasPrefix(tb.Name, "#") {
				continue // a temporary table, which the server keeps in another database
			}
			on := sc.Name + "." + tb.Name
			add("objects", on, "type_desc", "USER_TABLE", "parent_object", enginecorpus.Null)
			comment(on, tb.Comment)
			temporal, history := "NON_TEMPORAL_TABLE", enginecorpus.Null
			if p := tb.SystemTime; p != nil {
				add("periods", on+".SYSTEM_TIME", "start_column", p.StartColumn, "end_column", p.EndColumn)
				if p.SystemVersioning {
					temporal, history = "SYSTEM_VERSIONED_TEMPORAL_TABLE", p.HistorySchema+"."+p.HistoryTable
				}
			}
			add("tables", on, "temporal_type_desc", temporal, "history_table", history)
			var columns, stored []string
			for _, col := range tb.Columns {
				n := on + "." + col.Name
				columns = append(columns, col.Name)
				if !strings.HasPrefix(col.Type, "AS ") {
					stored = append(stored, col.Name)
				}
				comment(n, col.Comment)
				row := []string{"is_nullable", flag(col.Nullable), "is_identity", flag(col.IsIdentity), "is_sparse", flag(col.IsSparse),
					"is_rowguidcol", flag(col.IsRowguidcol), "is_hidden", flag(col.IsInvisible)}
				if def, ok := strings.CutPrefix(col.Type, "AS "); ok {
					persisted := strings.HasSuffix(def, " PERSISTED")
					add("computed_columns", n, "definition", strings.TrimSuffix(def, " PERSISTED"), "is_persisted", flag(persisted))
					row = append(row, "is_computed", "true")
				} else {
					row = append(row, "is_computed", "false")
					row = append(row, typeColumns(col.Type, types)...)
					collation := col.Collation
					switch {
					case collation == "" && !typeHasCollation(col.Type, types):
						collation = enginecorpus.Null
					case collation == "", strings.EqualFold(collation, x.collation):
						collation = ddlcorpus.OwnCollation
					}
					row = append(row, "collation_name", collation)
				}
				add("columns", n, row...)
				if col.IsIdentity {
					add("identity_columns", n, "seed_value", strconv.FormatInt(col.IdentitySeed, 10), "increment_value", strconv.FormatInt(col.IdentityIncrement, 10))
				}
				if col.Default != "" {
					df := made(sc.Name, col.DefaultConstraintName, "DF", tb.Name, col.Name)
					add("objects", df, "type_desc", "DEFAULT_CONSTRAINT", "parent_object", on)
					add("default_constraints", df, "definition", col.Default, "parent_column", col.Name)
				}
			}
			for _, ck := range tb.CheckConstraints {
				n := made(sc.Name, ck.Name, "CK", tb.Name, onlyColumn(ck.Expression, columns))
				comment(n, ck.Comment)
				add("objects", n, "type_desc", "CHECK_CONSTRAINT", "parent_object", on)
				add("check_constraints", n, "definition", ck.Expression, "is_disabled", flag(ck.NotEnforced), "is_not_trusted", flag(untrusted(ck.NotEnforced, ck.NotValidated, ck.NotForReplication)),
					"is_not_for_replication", flag(ck.NotForReplication))
			}
			for _, fk := range tb.ForeignKeys {
				n := made(sc.Name, fk.Name, "FK", tb.Name, strings.Join(fk.Columns[:min(1, len(fk.Columns))], ""))
				comment(n, fk.Comment)
				add("objects", n, "type_desc", "FOREIGN_KEY_CONSTRAINT", "parent_object", on)
				add("foreign_keys", n, "referenced_object", fk.ReferencedSchema+"."+fk.ReferencedTable,
					"delete_referential_action_desc", strings.ReplaceAll(fk.OnDelete, " ", "_"), "update_referential_action_desc", strings.ReplaceAll(fk.OnUpdate, " ", "_"),
					"is_disabled", flag(fk.NotEnforced), "is_not_trusted", flag(untrusted(fk.NotEnforced, fk.NotValidated, fk.NotForReplication)), "is_not_for_replication", flag(fk.NotForReplication))
				for i, col := range fk.Columns {
					ref := ""
					if i < len(fk.ReferencedColumns) {
						ref = fk.ReferencedColumns[i]
					}
					add("foreign_key_columns", n+"."+strconv.Itoa(i+1), "parent_column", col, "referenced_column", ref)
				}
			}
			indexes(sc.Name, tb.Name, tb.Indexes, stored, tb.DataCompression)
			triggers(sc.Name, tb.Name, tb.Triggers)
		}
		for _, v := range sc.Views {
			add("objects", sc.Name+"."+v.Name, "type_desc", "VIEW", "parent_object", enginecorpus.Null)
			comment(sc.Name+"."+v.Name, v.Comment)
			indexes(sc.Name, v.Name, v.Indexes, nil, "no heap")
			triggers(sc.Name, v.Name, v.Triggers)
		}
		for _, p := range sc.Procedures {
			add("objects", sc.Name+"."+p.Name, "type_desc", "SQL_STORED_PROCEDURE", "parent_object", enginecorpus.Null)
			comment(sc.Name+"."+p.Name, p.Comment)
		}
		for _, f := range sc.Functions {
			add("objects", sc.Name+"."+f.Name, "type_desc", "FUNCTION", "parent_object", enginecorpus.Null)
			comment(sc.Name+"."+f.Name, f.Comment)
		}
		for _, q := range sc.Sequences {
			add("objects", sc.Name+"."+q.Name, "type_desc", "SEQUENCE_OBJECT", "parent_object", enginecorpus.Null)
			comment(sc.Name+"."+q.Name, q.Comment)
		}
		for _, y := range sc.Synonyms {
			add("objects", sc.Name+"."+y.Name, "type_desc", "SYNONYM", "parent_object", enginecorpus.Null)
		}
	}
	return s
}

// A corpusReader brings a row of either side to the form both are compared
// in.
type corpusReader struct {
	columnsOf map[string]bool // the views and functions, whose columns follow from their text
}

var tableLess = regexp.MustCompile(`(?m)^(?:\+ )?objects  (.*)\n(?:      .*\n)*?      type_desc = (?:VIEW|SQL_\w*FUNCTION)$`)

func newCorpusReader(answers *enginecorpus.Answers, targets []enginecorpus.Target) (*corpusReader, error) {
	r := &corpusReader{columnsOf: map[string]bool{}}
	read := func(text string) {
		for _, m := range tableLess.FindAllStringSubmatch(text, -1) {
			r.columnsOf[m[1]] = true
		}
	}
	for _, tg := range targets {
		read(enginecorpus.ReadTargetFile(ddlCorpus, "baseline", tg.String()))
	}
	files, err := filepath.Glob(filepath.Join(ddlCorpus, "setups", "*"))
	if err != nil {
		return nil, err
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		read(strings.ReplaceAll(string(b), "\n| ", "\n"))
	}
	return r, nil
}

func (r *corpusReader) comparison() *enginecorpus.Comparison {
	f := strings.Fields
	return &enginecorpus.Comparison{
		Refusals: true, Fixture: true, Unjudged: true, Rewrite: r.rewrite,
		Relations: map[string][]string{
			"schemas":             nil,
			"objects":             f("type_desc parent_object"),
			"columns":             f("type max_length precision scale is_nullable collation_name is_identity is_computed is_sparse is_rowguidcol is_hidden"),
			"computed_columns":    f("definition is_persisted"),
			"identity_columns":    f("seed_value increment_value"),
			"default_constraints": f("definition parent_column"),
			"check_constraints":   f("definition is_disabled is_not_trusted is_not_for_replication"),
			"key_constraints":     nil,
			"foreign_keys":        f("referenced_object delete_referential_action_desc update_referential_action_desc is_disabled is_not_trusted is_not_for_replication"),
			"foreign_key_columns": f("parent_column referenced_column"),
			"indexes":             f("type_desc is_unique is_primary_key is_unique_constraint filter_definition"),
			"index_columns":       f("key_ordinal is_descending_key is_included_column"),
			"partitions":          f("data_compression_desc"),
			"periods":             f("start_column end_column"),
			"tables":              f("temporal_type_desc history_table"),
			"triggers":            f("parent is_disabled"),
			"extended_properties": f("value"),
		},
	}
}

func (r *corpusReader) rewrite(t enginecorpus.Target, c *enginecorpus.Change) bool {
	if strings.HasPrefix(c.Name, "type:") {
		return false // a table type, which no statement so far changes
	}
	if strings.HasPrefix(c.Name, "sys.") {
		return false // the table under an XML or spatial index, and a table type's key
	}
	switch c.Relation {
	case "columns":
		if parts := strings.SplitN(c.Name, ".", 3); len(parts) == 3 && r.columnsOf[parts[0]+"."+parts[1]] {
			return false
		}
		for _, vals := range []map[string]string{c.Old, c.New} {
			if vals["is_computed"] == "true" {
				// The server derives them from the expression.
				for _, col := range strings.Fields("type max_length precision scale collation_name") {
					delete(vals, col)
				}
			}
		}
	case "indexes":
		if on, ok := strings.CutSuffix(c.Name, "."+corpusHeap); ok && r.columnsOf[on] {
			return false // the table a function returns
		}
	case "index_columns":
		if strings.Contains(c.Name, "."+corpusHeap+".") {
			return false // a heap's partitioning column
		}
		for _, vals := range []map[string]string{c.Old, c.New} {
			if vals["key_ordinal"] == "0" && vals["is_included_column"] == "false" {
				return false // the partitioning column, which the server adds
			}
		}
	case "partitions":
		return strings.HasSuffix(c.Name, ".1")
	case "objects":
		for _, vals := range []map[string]string{c.Old, c.New} {
			if strings.HasSuffix(vals["type_desc"], "FUNCTION") {
				vals["type_desc"] = "FUNCTION"
			}
			if ty := vals["type_desc"]; ty == "RULE" || ty == "DEFAULT_CONSTRAINT" && vals["parent_object"] == enginecorpus.Null {
				return false // CREATE RULE's and CREATE DEFAULT's, which the catalog does not keep
			}
		}
	case "extended_properties":
		return strings.HasSuffix(c.Name, ".MS_Description")
	}
	for _, vals := range []map[string]string{c.Old, c.New} {
		for _, col := range []string{"definition", "filter_definition"} {
			if v, ok := vals[col]; ok {
				vals[col] = plainExpression(v)
			}
		}
	}
	return true
}

var identifier = regexp.MustCompile(`[\w@#$]+`)

// onlyColumn is the one column an expression names, which the server writes
// into the name it makes for a check; "" for several and for none.
func onlyColumn(expression string, columns []string) string {
	found := ""
	for _, w := range identifier.FindAllString(expression, -1) {
		for _, col := range columns {
			if strings.EqualFold(w, col) && col != found {
				if found != "" {
					return ""
				}
				found = col
			}
		}
	}
	return found
}

// plainExpression is an expression less what the server's rewriting of it adds
// or drops: the brackets around a name, letter case outside strings, blanks, and
// the parentheses that group nothing.
func plainExpression(s string) string {
	if v, ok := plainExpressions.Load(s); ok {
		return v.(string)
	}
	toks := mssqlparser.Tokenize(s)
	text := func(less ...int) string {
		var b strings.Builder
		for i, tok := range toks {
			if !slices.Contains(less, i) {
				b.WriteString(s[tok.Loc:tok.End] + " ")
			}
		}
		return b.String()
	}
	// A pair groups nothing where the expression reads the same without it.
	var open, less []int
	want := shapeOf(text())
	for i, tok := range toks {
		switch s[tok.Loc:tok.End] {
		case "(":
			open = append(open, i)
		case ")":
			if len(open) == 0 {
				continue
			}
			pair := append(slices.Clone(less), open[len(open)-1], i)
			open = open[:len(open)-1]
			if want != "" && shapeOf(text(pair...)) == want {
				less = pair
			}
		}
	}
	var b strings.Builder
	last := "("
	for i, tok := range toks {
		if slices.Contains(less, i) {
			continue
		}
		w := s[tok.Loc:tok.End]
		switch {
		case w[0] == '[' || w[0] == '"':
			w = strings.ToLower(tok.Str)
		case !strings.HasSuffix(w, "'"):
			w = strings.ToLower(w)
		}
		if !strings.Contains("(.", last) && !strings.Contains("),.", w) && (w != "(" || beforeGroup.MatchString(last)) {
			b.WriteString(" ")
		}
		b.WriteString(w)
		last = w
	}
	plainExpressions.Store(s, b.String())
	return b.String()
}

var plainExpressions sync.Map

// beforeGroup is what stands before a parenthesis that opens no function's
// arguments.
var beforeGroup = regexp.MustCompile(`^(?:\W+|and|or|not|in|like|between|when|then|else)$`)

// shapeOf is the tree of a scalar expression or a predicate, less its
// parentheses, "" for what omni's parser cannot read.
func shapeOf(expression string) string {
	for _, before := range []string{"SELECT ", "SELECT 1 WHERE "} {
		if tree, err := mssqlparser.Parse(before + expression); err == nil {
			ungroup(reflect.ValueOf(tree))
			return astdump.Shape(tree)
		}
	}
	return ""
}

// ungroup puts what a ParenExpr holds in its place, everywhere under v.
func ungroup(v reflect.Value) {
	switch v.Kind() {
	case reflect.Interface:
		for v.CanSet() {
			p, ok := v.Interface().(*ast.ParenExpr)
			if !ok {
				break
			}
			v.Set(reflect.ValueOf(p.Expr))
		}
		if !v.IsNil() {
			ungroup(v.Elem())
		}
	case reflect.Pointer:
		if !v.IsNil() {
			ungroup(v.Elem())
		}
	case reflect.Struct:
		for i := range v.NumField() {
			ungroup(v.Field(i))
		}
	case reflect.Slice:
		for i := range v.Len() {
			ungroup(v.Index(i))
		}
	}
}

// TestPlainExpression keeps what an expression means: its strings, and the
// parentheses that group.
func TestPlainExpression(t *testing.T) {
	for in, want := range map[string]string{
		"([a]>(0) AND [b]<>'x  (Y)')": "a > 0 and b <> 'x  (Y)'",
		"(([a]+[b])*(2))":             "(a + b) * 2",
		"([a]+[b]*(2))":               "a + b * 2",
		"(getdate())":                 "getdate()",
		"CONVERT([bigint],[t].[a])":   "convert(bigint, t.a)",
		"('longer than ten')":         "'longer than ten'",
		"([a]=(1) OR [a]=(2))":        "a = 1 or a = 2",
		"[a]=1 AND ([b]=2 OR [c]=3)":  "a = 1 and (b = 2 or c = 3)",
	} {
		if got := plainExpression(in); got != want {
			t.Errorf("%s: %s, want %s", in, got, want)
		}
	}
}

// unquoted writes a type's name as the readout does.
var unquoted = strings.NewReplacer("[", "", "]", "")

// typeBase is a type's name and arguments, of the user's alias types their
// base's.
func typeBase(ty string, types map[string]string) (base string, args []string) {
	base = strings.ToLower(unquoted.Replace(ty))
	if b, ok := types[base]; ok {
		base = strings.ToLower(b)
	}
	base, rest, ok := strings.Cut(base, "(")
	if ok {
		for _, a := range strings.Split(strings.TrimSuffix(strings.TrimSpace(rest), ")"), ",") {
			args = append(args, strings.TrimSpace(a))
		}
	}
	return strings.TrimSpace(base), args
}

func typeHasCollation(ty string, types map[string]string) bool {
	base, _ := typeBase(ty, types)
	return slices.Contains(strings.Fields("char varchar text nchar nvarchar ntext sysname"), base)
}

// typeColumns are a type's columns of sys.columns.
func typeColumns(ty string, types map[string]string) []string {
	base, args := typeBase(ty, types)
	arg := func(i, def int) int {
		if i >= len(args) {
			return def
		}
		if args[i] == "max" {
			return -1
		}
		n, err := strconv.Atoi(args[i])
		if err != nil {
			return -2
		}
		return n
	}
	name := base
	length, precision, scale := 0, 0, 0
	fixed := map[string][3]int{"bit": {1, 1, 0}, "tinyint": {1, 3, 0}, "smallint": {2, 5, 0}, "int": {4, 10, 0}, "bigint": {8, 19, 0},
		"money": {8, 19, 4}, "smallmoney": {4, 10, 4}, "real": {4, 24, 0}, "date": {3, 10, 0}, "smalldatetime": {4, 16, 0}, "datetime": {8, 23, 3},
		"text": {16, 0, 0}, "ntext": {16, 0, 0}, "image": {16, 0, 0}, "uniqueidentifier": {16, 0, 0}, "xml": {-1, 0, 0}, "sql_variant": {8016, 0, 0},
		"hierarchyid": {892, 0, 0}, "geometry": {-1, 0, 0}, "geography": {-1, 0, 0}, "timestamp": {8, 0, 0}, "sysname": {256, 0, 0}, "json": {-1, 0, 0}}
	fraction := func(s int) int { // the digits a fraction of a second adds
		if s == 0 {
			return 0
		}
		return s + 1
	}
	switch base {
	case "char", "varchar", "binary", "varbinary":
		length = arg(0, 1)
	case "nchar", "nvarchar":
		if length = arg(0, 1); length > 0 {
			length *= 2
		}
	case "decimal", "numeric":
		precision, scale = arg(0, 18), arg(1, 0)
		switch {
		case precision <= 9:
			length = 5
		case precision <= 19:
			length = 9
		case precision <= 28:
			length = 13
		default:
			length = 17
		}
	case "float":
		length, precision = 8, 53
		if arg(0, 53) <= 24 {
			name, length, precision = "real", 4, 24
		}
	case "time", "datetime2", "datetimeoffset":
		scale = arg(0, 7)
		length = 3 + min(2, max(0, (scale-1)/2))
		precision = 8 + fraction(scale)
		if base != "time" {
			length += 3
			precision += 11
		}
		if base == "datetimeoffset" {
			length += 2
			precision += 7
		}
	case "vector":
		length = arg(0, 1)*4 + 8
	case "rowversion":
		name, length = "timestamp", 8
	default:
		if f, ok := fixed[base]; ok {
			length, precision, scale = f[0], f[1], f[2]
		} else {
			length = -2
		}
	}
	if n := unquoted.Replace(ty); types[strings.ToLower(n)] != "" {
		name = n
	}
	return []string{"type", name, "max_length", strconv.Itoa(length), "precision", strconv.Itoa(precision), "scale", strconv.Itoa(scale)}
}
