package driver

import (
	"context"
	"flag"
	"fmt"
	"maps"
	"os"
	"slices"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/proto"

	"github.com/bytebase/omni/analysis"
	chanalysis "github.com/bytebase/omni/clickhouse/analysis"
	"github.com/bytebase/omni/clickhouse/internal/testcontainer"
	"github.com/bytebase/omni/driver"
	metadatapb "github.com/bytebase/omni/metadata"
)

// The tests in this file run what omni writes for ClickHouse on the oldest
// release Bytebase supports, 21.3 (the clickhouse21 pin), and hold every
// output that release does not run, or runs into another schema, to
// ch21Gaps. Each output is a case, a subtest: a sync, a definition of a
// database or of each of its objects, a dump, a plan in each format the
// driver offers, a query bounded by the editor's result limit, a CREATE
// DATABASE, and an identifier, string or bytes literal.
//
// The driver cannot sync 21.3 (ch21Gaps holds why), so a definition is
// written from what the same schema syncs to on the default pin, 26.8. 21.3
// states the objects of these schemas in the text 26.8 does but for those
// ch21Restated names, and a definition repeats that text, so the definitions
// are the ones a sync of 21.3 would give. For the same reason a restored
// database is read back with what 21.3 does have: each object's statement in
// system.tables, each column's name and type in system.columns, and the
// database's row policies. It must read as the schema created on 21.3
// directly does.

// A ch21Refusal is a statement ClickHouse 21.3 refused, and its answer.
type ch21Refusal struct {
	statement string
	// err is the server's answer. In ch21Gaps it is a phrase of it: the code
	// and the start of the message.
	err string
}

// A ch21Gap is a case whose output ClickHouse 21.3 does not run as written,
// and why.
type ch21Gap struct {
	// kind is the output: sync, definition, dump, explain, result limit,
	// create database or literal.
	kind string
	// refused are the statements of the output 21.3 refuses, in order.
	refused []ch21Refusal
	// failure is a phrase of a failure that is no statement's refusal: a
	// driver call's error.
	failure string
	// differs is a phrase of how the database 21.3 holds after the output
	// differs from the schema created there directly.
	differs string
	cause   string
}

// ch21Outcome is what one case came to on 21.3.
type ch21Outcome struct {
	refused []ch21Refusal
	failure string
	differs string
}

func (o ch21Outcome) ok() bool {
	return len(o.refused) == 0 && o.failure == "" && o.differs == ""
}

// entry writes o as the ch21Gaps entry that would record it, for a failure
// message: its cause is written by hand.
func (o ch21Outcome) entry(name string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%q: {\n\tkind: \"?\",\n", name)
	if len(o.refused) > 0 {
		b.WriteString("\trefused: []ch21Refusal{\n")
		for _, r := range o.refused {
			fmt.Fprintf(&b, "\t\t{%q, %q},\n", r.statement, r.err)
		}
		b.WriteString("\t},\n")
	}
	if o.failure != "" {
		fmt.Fprintf(&b, "\tfailure: %q,\n", o.failure)
	}
	if o.differs != "" {
		fmt.Fprintf(&b, "\tdiffers: %q,\n", o.differs)
	}
	b.WriteString("\tcause: \"?\",\n},")
	return b.String()
}

// mismatch says why o is not what g records, or "" when it is: the same
// statements refused in the same order, each answer holding the recorded
// phrase, and the failure and difference holding theirs.
func (g ch21Gap) mismatch(o ch21Outcome) string {
	matches := len(o.refused) == len(g.refused) &&
		(g.failure == "") == (o.failure == "") && strings.Contains(o.failure, g.failure) &&
		(g.differs == "") == (o.differs == "") && strings.Contains(o.differs, g.differs)
	for i := 0; matches && i < len(g.refused); i++ {
		matches = o.refused[i].statement == g.refused[i].statement && strings.Contains(o.refused[i].err, g.refused[i].err)
	}
	if matches {
		return ""
	}
	return "the case no longer fails as recorded (" + g.cause + ")"
}

var ch21Seen sync.Map

// checkCh21 holds case t's outcome to ch21Gaps: a case it does not list must
// run, and one it lists must fail exactly as recorded, so an entry cannot
// hide another failure and cannot outlive its gap.
func checkCh21(t *testing.T, o ch21Outcome) {
	t.Helper()
	ch21Seen.Store(t.Name(), true)
	g, listed := ch21Gaps[t.Name()]
	switch {
	case !listed && o.ok():
	case !listed:
		t.Errorf("ClickHouse 21.3 does not run this output. If that is a gap, record it in ch21Gaps:\n%s", o.entry(t.Name()))
	case o.ok():
		t.Errorf("ch21Gaps lists this case (%s), but 21.3 runs it: the gap is closed, remove the entry", g.cause)
	default:
		if wrong := g.mismatch(o); wrong != "" {
			t.Errorf("%s. It now records:\n%s", wrong, o.entry(t.Name()))
		} else {
			t.Logf("known gap (%s): %s", g.kind, g.cause)
		}
	}
}

// checkCh21Visited fails, when top ends, each ch21Gaps entry under top that no
// case visited. A run of chosen subtests leaves the others unvisited.
func checkCh21Visited(t *testing.T) {
	top := t.Name()
	t.Cleanup(func() {
		if t.Failed() || strings.Contains(testRunFlag(), "/") {
			return
		}
		for _, name := range slices.Sorted(maps.Keys(ch21Gaps)) {
			if _, seen := ch21Seen.Load(name); !seen && strings.HasPrefix(name, top+"/") {
				t.Errorf("ch21Gaps lists %s, but no such case ran: remove the entry", name)
			}
		}
	})
}

func testRunFlag() string {
	if f := flag.Lookup("test.run"); f != nil {
		return f.Value.String()
	}
	return ""
}

// openCh21Driver returns a driver on t's database on the clickhouse21 server.
func openCh21Driver(t *testing.T) *Driver {
	t.Helper()
	db := testcontainer.OpenRole(t, testcontainer.ClickHouse21)
	t.Cleanup(func() { _ = db.Close() })
	return &Driver{db: db, databaseName: testcontainer.Database(t)}
}

// ch21Corpus is a schema of testdata/clickhouse21, with $database standing for
// the test's database.
func ch21Corpus(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile("testdata/clickhouse21/" + name + ".sql")
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(b), "$database", testcontainer.Database(t))
}

// ch21Corpora are the schemas of testdata/clickhouse21.
var ch21Corpora = []string{"schema", "dump"}

// ch21Apply runs script on d one statement at a time, past a refusal, and
// returns the statements the server refused.
func ch21Apply(t *testing.T, d *Driver, script string) []ch21Refusal {
	t.Helper()
	statements, err := chanalysis.Engine.Split(script)
	if err != nil {
		t.Fatal(err)
	}
	var refused []ch21Refusal
	for _, statement := range filterEmptyStatements(statements) {
		if _, err := d.db.ExecContext(context.Background(), statement.Text); err != nil {
			refused = append(refused, ch21Refusal{statement: bareStatement(statement.Text), err: err.Error()})
		}
	}
	return refused
}

// bareStatement is a statement without the comment lines before it and the
// semicolon after it.
func bareStatement(text string) string {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	for len(lines) > 1 && strings.HasPrefix(strings.TrimSpace(lines[0]), "--") {
		lines = lines[1:]
	}
	return strings.TrimSuffix(strings.TrimSpace(strings.Join(lines, "\n")), ";")
}

// ch21Schema is what 21.3 states the connection's database holds: each
// object's statement and columns by name, and its row policies.
type ch21Schema struct {
	Objects  map[string]string
	Columns  map[string][]string
	Policies []string
}

func readCh21Schema(t *testing.T, d *Driver) ch21Schema {
	t.Helper()
	s := ch21Schema{Objects: map[string]string{}, Columns: map[string][]string{}}
	for _, row := range ch21Rows(t, d, "SELECT name, create_table_query FROM system.tables WHERE database = currentDatabase() AND NOT match(name, '"+dumpStorageTablePattern+"') ORDER BY name") {
		s.Objects[row[0]] = row[1]
	}
	for _, row := range ch21Rows(t, d, "SELECT table, name, type FROM system.columns WHERE database = currentDatabase() AND NOT match(table, '"+dumpStorageTablePattern+"') ORDER BY table, position") {
		s.Columns[row[0]] = append(s.Columns[row[0]], row[1]+" "+row[2])
	}
	for _, row := range ch21Rows(t, d, `SELECT short_name, table, ifNull(select_filter, ''), toString(is_restrictive), toString(apply_to_all), arrayStringConcat(apply_to_list, ','), arrayStringConcat(apply_to_except, ',')
		FROM system.row_policies WHERE database = currentDatabase() ORDER BY table, short_name`) {
		s.Policies = append(s.Policies, strings.Join(row, " | "))
	}
	return s
}

// ch21Differences names, one per line, what got holds that want does not
// hold the same way: an object missing, added or stated otherwise, a table's
// columns, and the row policies. It logs the whole difference.
func ch21Differences(t *testing.T, want, got ch21Schema) string {
	t.Helper()
	diff := cmp.Diff(want, got)
	if diff == "" {
		return ""
	}
	t.Logf("21.3 holds another schema (-created +restored):\n%s", diff)
	var lines []string
	for _, name := range slices.Sorted(maps.Keys(want.Objects)) {
		stated, ok := got.Objects[name]
		switch {
		case !ok:
			lines = append(lines, name+": missing")
		case stated != want.Objects[name]:
			lines = append(lines, name+": stated as "+stated)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(got.Objects)) {
		if _, ok := want.Objects[name]; !ok {
			lines = append(lines, name+": not in the schema")
		}
	}
	for _, name := range slices.Sorted(maps.Keys(want.Columns)) {
		_, stated := want.Objects[name]
		_, restated := got.Objects[name]
		columns, ok := got.Columns[name]
		switch {
		case stated && !restated:
			// Reported missing above.
		case !ok:
			lines = append(lines, name+": missing")
		case !slices.Equal(want.Columns[name], columns):
			lines = append(lines, name+": columns "+strings.Join(columns, ", "))
		}
	}
	if !slices.Equal(want.Policies, got.Policies) {
		lines = append(lines, "row policies: "+strings.Join(got.Policies, "; "))
	}
	return strings.Join(lines, "\n")
}

// ch21Rows answers a query whose columns are all strings.
func ch21Rows(t *testing.T, d *Driver, query string) [][]string {
	t.Helper()
	rows, err := d.db.QueryContext(context.Background(), query)
	if err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	defer rows.Close()
	columns, err := rows.Columns()
	if err != nil {
		t.Fatal(err)
	}
	var out [][]string
	for rows.Next() {
		row := make([]string, len(columns))
		dest := make([]any, len(columns))
		for i := range row {
			dest[i] = &row[i]
		}
		if err := rows.Scan(dest...); err != nil {
			t.Fatal(err)
		}
		out = append(out, row)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// TestClickHouse21Sync syncs a database of 21.3 and the instance holding it.
func TestClickHouse21Sync(t *testing.T) {
	checkCh21Visited(t)
	ctx := context.Background()
	d := openCh21Driver(t)
	execCorpus(t, d.db, ch21Corpus(t, "schema"))
	t.Run("instance", func(t *testing.T) {
		var o ch21Outcome
		if _, err := d.SyncInstance(ctx); err != nil {
			o.failure = err.Error()
		}
		checkCh21(t, o)
	})
	t.Run("database", func(t *testing.T) {
		var o ch21Outcome
		if _, err := d.SyncDatabase(ctx); err != nil {
			o.failure = err.Error()
		}
		checkCh21(t, o)
	})
}

// structuredTables are the tables of the schema corpus whose engine takes no
// argument a definition cannot write, which the structured form writes from
// their columns, keys and indexes instead of their statement. Its views are
// written from their queries, which viewQueries holds as the corpus states
// them, $database standing for the test's database.
var (
	structuredTables = []string{"events", "measures", "odd-name space", "scratch", "logs", "totals", "agg"}
	viewQueries      = map[string]string{
		"a_reads_mv":  "SELECT k FROM a_totals_mv",
		"event_names": "SELECT id, name FROM events WHERE level = 'info'",
		"joined":      "SELECT e.id, t.c FROM $database.events AS e INNER JOIN $database.totals AS t ON e.retries = t.k",
	}
)

// structured returns m without the statements a sync records, for the tables
// structuredTables names and every view, which a definition then writes from
// their parts: the form metadata that did not come from a sync takes.
func structured(t *testing.T, m *metadatapb.DatabaseSchemaMetadata) *metadatapb.DatabaseSchemaMetadata {
	t.Helper()
	m = proto.CloneOf(m)
	for _, schema := range m.Schemas {
		for _, table := range schema.Tables {
			if slices.Contains(structuredTables, table.Name) {
				table.CreateOptions = ""
			}
		}
		for _, view := range schema.Views {
			query, ok := viewQueries[view.Name]
			if !ok {
				t.Fatalf("no query for view %s", view.Name)
			}
			view.Definition = strings.ReplaceAll(query, "$database", testcontainer.Database(t))
		}
	}
	return m
}

// TestClickHouse21Definitions runs each definition of a database on 21.3: the
// database's, every object's in the order the database's writes them, and,
// for the schema corpus, the database's written from the parts of its tables
// and views rather than their statements. Each is run in the database emptied,
// and 21.3 must then hold what the corpus created there directly does: the
// same statements, or, for the structured form, which states no codec, TTL,
// partition, setting or computed column, the same columns.
func TestClickHouse21Definitions(t *testing.T) {
	checkCh21Visited(t)
	ctx := context.Background()
	database := testcontainer.Database(t)
	source := openTestDriver(t)
	old := openCh21Driver(t)
	definitions := chanalysis.Engine.Definitions()
	for _, corpus := range ch21Corpora {
		t.Run(corpus, func(t *testing.T) {
			recreateDatabase(t, source, database)
			execCorpus(t, source.db, ch21Corpus(t, corpus))
			synced, err := source.SyncDatabase(ctx)
			if err != nil {
				t.Fatal(err)
			}
			recreateDatabase(t, old, database)
			execCorpus(t, old.db, ch21Corpus(t, corpus))
			native := readCh21Schema(t, old)
			if restated := restatedObjects(synced, native); !slices.Equal(restated, ch21Restated[corpus]) {
				t.Errorf("21.3 states %v otherwise than 26.8, not %v", restated, ch21Restated[corpus])
			}

			forms := []definitionForm{
				{name: "database", render: func() (string, error) {
					return definitions.Database(synced, analysis.DefinitionOptions{})
				}},
				{name: "objects", render: func() (string, error) {
					return eachObjectDefinition(definitions, synced)
				}},
			}
			if corpus == "schema" {
				forms = append(forms, definitionForm{name: "structured", columns: true, render: func() (string, error) {
					return definitions.Database(structured(t, synced), analysis.DefinitionOptions{})
				}})
			}
			for _, form := range forms {
				t.Run(form.name, func(t *testing.T) {
					text, err := form.render()
					if err != nil {
						checkCh21(t, ch21Outcome{failure: "omni: " + err.Error()})
						return
					}
					recreateDatabase(t, old, database)
					o := ch21Outcome{refused: ch21Apply(t, old, text)}
					restored := readCh21Schema(t, old)
					want, got := native, restored
					if form.columns {
						want = ch21Schema{Columns: native.Columns, Objects: withoutTables(native.Objects, structuredTables)}
						got = ch21Schema{Columns: restored.Columns, Objects: withoutTables(restored.Objects, structuredTables)}
					}
					want.Policies, got.Policies = nil, nil
					o.differs = ch21Differences(t, want, got)
					if !o.ok() {
						t.Logf("the %s definition:\n%s", form.name, text)
					}
					checkCh21(t, o)
				})
			}
		})
	}
}

// A definitionForm is one of the forms a definition of a database comes in.
type definitionForm struct {
	name string
	// columns marks a form that states its tables' columns, not their
	// statements.
	columns bool
	render  func() (string, error)
}

// ch21Restated names, by corpus, the objects whose statement 21.3 writes
// otherwise than 26.8 does, which a definition repeats from 26.8's sync: a
// SummingMergeTree's column list, which 26.8 keeps in the parentheses it was
// given ((c)) and 21.3 writes bare. 21.3 creates the same table from either.
var ch21Restated = map[string][]string{"schema": {"totals"}}

// restatedObjects names, in order, the objects of synced whose statement is
// not the one native holds.
func restatedObjects(synced *metadatapb.DatabaseSchemaMetadata, native ch21Schema) []string {
	var names []string
	for _, schema := range synced.Schemas {
		for _, table := range schema.Tables {
			if !table.SkipDump && table.CreateOptions != native.Objects[table.Name] {
				names = append(names, table.Name)
			}
		}
		for _, view := range schema.Views {
			if view.Definition != native.Objects[view.Name] {
				names = append(names, view.Name)
			}
		}
	}
	slices.Sort(names)
	return names
}

// withoutTables returns objects without tables.
func withoutTables(objects map[string]string, tables []string) map[string]string {
	out := maps.Clone(objects)
	for _, name := range tables {
		delete(out, name)
	}
	return out
}

// eachObjectDefinition writes the definition of every object of m a database
// definition writes, each on its own, in the order the database's writes them,
// which is an order 21.3 can create them in.
func eachObjectDefinition(definitions analysis.Definitions, m *metadatapb.DatabaseSchemaMetadata) (string, error) {
	whole, err := definitions.Database(m, analysis.DefinitionOptions{})
	if err != nil {
		return "", err
	}
	type object struct {
		at   int
		text string
	}
	var objects []object
	add := func(name, text string) error {
		// An object's definition is its section of the database's: a banner
		// and its statement, which the database's holds once.
		_, statement, ok := strings.Cut(strings.TrimPrefix(text, "\n"), "--\n")
		if ok {
			_, statement, ok = strings.Cut(statement, "--\n")
		}
		if !ok {
			return fmt.Errorf("the definition of %s has no banner:\n%s", name, text)
		}
		at := strings.Index(whole, statement)
		if at < 0 {
			return fmt.Errorf("the database definition does not hold %s's statement:\n%s", name, statement)
		}
		objects = append(objects, object{at: at, text: text})
		return nil
	}
	for _, schema := range m.Schemas {
		for _, table := range schema.Tables {
			if table.SkipDump {
				continue
			}
			text, err := definitions.Table(schema.Name, table, nil)
			if err != nil {
				return "", err
			}
			if err := add(table.Name, text); err != nil {
				return "", err
			}
		}
		for _, view := range schema.Views {
			text, err := definitions.View(schema.Name, view)
			if err != nil {
				return "", err
			}
			if err := add(view.Name, text); err != nil {
				return "", err
			}
		}
	}
	sort.SliceStable(objects, func(i, j int) bool { return objects[i].at < objects[j].at })
	var b strings.Builder
	for _, o := range objects {
		b.WriteString(o.text)
	}
	return b.String(), nil
}

// TestClickHouse21Dump dumps each corpus on 21.3 and runs the dump in the
// database emptied, where 21.3 must then hold what the corpus created: the
// same statements and the same row policies.
func TestClickHouse21Dump(t *testing.T) {
	checkCh21Visited(t)
	ctx := context.Background()
	database := testcontainer.Database(t)
	d := openCh21Driver(t)
	for _, corpus := range ch21Corpora {
		t.Run(corpus, func(t *testing.T) {
			recreateDatabase(t, d, database)
			execCorpus(t, d.db, ch21Corpus(t, corpus))
			native := readCh21Schema(t, d)
			var dump strings.Builder
			if err := d.Dump(ctx, &dump, nil); err != nil {
				checkCh21(t, ch21Outcome{failure: err.Error()})
				return
			}
			recreateDatabase(t, d, database)
			o := ch21Outcome{refused: ch21Apply(t, d, dump.String())}
			o.differs = ch21Differences(t, native, readCh21Schema(t, d))
			if !o.ok() {
				t.Logf("the dump:\n%s", dump.String())
			}
			checkCh21(t, o)
		})
	}
}

// ch21Inserts are rows of the schema corpus for TestClickHouse21Queries to read.
// Every value is stated, so a recording reads the same rows as the last.
const ch21Inserts = `
INSERT INTO events (id, name, at, amount, tags, fixed, level, seen, ref, price, point, matrix, retries) VALUES
  (1, 'a', '2026-01-02 03:04:05.678', 1.25, ['x', 'y'], 'abcd', 'warn', '2026-01-02', '0f9a2d7e-5b1c-4e3a-9d8f-7a6b5c4d3e2f', 2.5, (1, NULL), [[1.5, NULL]], 3),
  (2, 'b', '2026-02-03 00:00:00', NULL, [], 'efgh', 'info', '2026-02-03', '00000000-0000-0000-0000-000000000001', 1.5, (0, 2), [], 0);
INSERT INTO measures (id, day, version, label, pair, ` + "`nest.k`, `nest.v`" + `, note) VALUES (1, '2026-01-02', 1, 'l', (1, 'p'), ['k'], [7], 'n');
INSERT INTO signs VALUES (3, 1), (3, 1);
`

// ch21Queries are queries of the SQL editor on the schema corpus, each with
// the name of its cases. Each orders its rows, so a recording reads the same
// rows as the last.
var ch21Queries = []struct{ name, query string }{
	{"select_star", "SELECT * FROM events ORDER BY id"},
	{"primary_key", "SELECT id, name FROM events WHERE id = 1"},
	{"group_by", "SELECT level, count() AS n FROM events GROUP BY level ORDER BY n DESC, level"},
	{"join", "SELECT e.id, t.c FROM events AS e INNER JOIN totals AS t ON e.retries = t.k"},
	{"in_subquery", "SELECT id FROM events WHERE name IN (SELECT name FROM event_names) ORDER BY id"},
	{"final", "SELECT id, label FROM measures FINAL WHERE day >= '2026-01-01'"},
	{"sample", "SELECT id FROM measures SAMPLE 1 / 2"},
	{"prewhere", "SELECT id FROM events PREWHERE name = 'a' WHERE retries > 0"},
	{"array_join", "SELECT id, tag FROM events ARRAY JOIN tags AS tag ORDER BY id, tag"},
	{"union_all", "SELECT k FROM (SELECT k FROM signs UNION ALL SELECT k FROM totals) ORDER BY k"},
	{"with_alias", "WITH 2 AS two SELECT id * two AS twice FROM events ORDER BY twice"},
	{"with_subquery", "WITH ids AS (SELECT id FROM events) SELECT count() AS n FROM ids"},
	{"settings", "SELECT id FROM events ORDER BY id LIMIT 1 SETTINGS max_threads = 1"},
	{"view_over_mv", "SELECT * FROM a_reads_mv ORDER BY k"},
	{"skip_index", "SELECT name FROM events WHERE has(tags, 'x')"},
	{"aggregate_state", "SELECT k, sumMerge(s) AS total FROM agg GROUP BY k ORDER BY k"},
	{"table_function", "SELECT number FROM numbers(3)"},
	{"nested_tuple", "SELECT id, `nest.k`, pair FROM measures"},
	{"view_join", "SELECT * FROM joined"},
	{"merge_table", "SELECT count() AS n FROM merged"},
	{"buffer_table", "SELECT k, c FROM buffered ORDER BY k"},
}

// TestClickHouse21Queries runs each of ch21Queries on 21.3 through the
// driver's session as the SQL editor does: planned in each format the driver
// offers, and bounded by a result limit. Each runs on 21.3 as written, so a
// refusal is the plan's or the bound's.
func TestClickHouse21Queries(t *testing.T) {
	checkCh21Visited(t)
	ctx := context.Background()
	d := openCh21Driver(t)
	execCorpus(t, d.db, ch21Corpus(t, "schema")+ch21Inserts)
	session, err := d.Session(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = session.Close() }()
	run := func(t *testing.T, query string, opts driver.QueryOptions) ch21Outcome {
		t.Helper()
		results, err := session.Query(ctx, query, opts)
		if err != nil {
			return ch21Outcome{failure: err.Error()}
		}
		var o ch21Outcome
		for _, result := range results {
			if result.Err != nil {
				o.refused = append(o.refused, ch21Refusal{statement: result.Statement, err: result.Err.Error()})
			}
		}
		return o
	}
	for _, q := range ch21Queries {
		if o := run(t, q.query, driver.QueryOptions{}); !o.ok() {
			t.Fatalf("21.3 does not run %s as written: %+v", q.name, o)
		}
		for _, format := range ExplainFormats() {
			t.Run("explain_"+strings.ToLower(format.String())+"/"+q.name, func(t *testing.T) {
				checkCh21(t, run(t, q.query, driver.QueryOptions{Explain: true, ExplainFormat: format}))
			})
		}
		t.Run("result_limit/"+q.name, func(t *testing.T) {
			checkCh21(t, run(t, q.query, driver.QueryOptions{Limit: 100}))
		})
	}
}

// TestClickHouse21CreateDatabase runs the script that creates a database on
// 21.3 for names that need quoting, and 21.3 must then hold a database of
// each name. ON CLUSTER is not run: it needs a cluster and ZooKeeper.
func TestClickHouse21CreateDatabase(t *testing.T) {
	checkCh21Visited(t)
	ctx := context.Background()
	d := openCh21Driver(t)
	for _, tc := range []struct{ name, database string }{
		{"plain", "omni_ch21_plain"},
		{"space", "omni ch21 space"},
		{"backquote", "omni`ch21`tick"},
		{"backslash", `omni\ch21\backslash`},
		{"quote", "omni'ch21\"quote"},
		{"dash_and_dot", "omni-ch21.dot"},
		{"unicode", "omni_ch21_ünïcode"},
		{"keyword", "select"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			name, script, err := chanalysis.Engine.CreateDatabase(analysis.CreateDatabaseRequest{Name: tc.database})
			if err != nil {
				checkCh21(t, ch21Outcome{failure: "omni: " + err.Error()})
				return
			}
			var o ch21Outcome
			if _, err := d.Execute(ctx, script, driver.ExecuteOptions{}); err != nil {
				o.refused = append(o.refused, ch21Refusal{statement: script, err: err.Error()})
			}
			found := ch21Rows(t, d, "SELECT name FROM system.databases WHERE name = "+quoteString(name))
			if len(found) != 1 {
				o.differs = fmt.Sprintf("21.3 holds no database %q", name)
			} else if _, err := d.db.ExecContext(ctx, "DROP DATABASE "+dumpIdentifier(name)); err != nil {
				t.Fatal(err)
			}
			checkCh21(t, o)
		})
	}
}

// TestClickHouse21Literals reads back on 21.3 each literal the engine writes,
// as the SQL Bytebase composes with them does (an exported result's INSERT):
// a string literal and a bytes literal must evaluate to their value, under an
// identifier that must name the column it quotes. The values are those
// clickhouse/analysis's TestLiteralWriterOnEngine reads on the default pin.
func TestClickHouse21Literals(t *testing.T) {
	checkCh21Visited(t)
	d := openCh21Driver(t)
	const column = "a`b\\c'\""
	read := func(t *testing.T, literal string, want []byte) {
		t.Helper()
		query := "SELECT " + literal + " AS " + chanalysis.Engine.QuoteIdentifier(column)
		var o ch21Outcome
		rows, err := d.db.QueryContext(context.Background(), query)
		if err != nil {
			checkCh21(t, ch21Outcome{refused: []ch21Refusal{{query, err.Error()}}})
			return
		}
		defer rows.Close()
		columns, err := rows.Columns()
		if err != nil {
			t.Fatal(err)
		}
		if !rows.Next() {
			t.Fatalf("%s: no row: %v", query, rows.Err())
		}
		var got []byte
		if err := rows.Scan(&got); err != nil {
			t.Fatal(err)
		}
		if columns[0] != column || string(got) != string(want) {
			o.differs = fmt.Sprintf("21.3 reads column %q value %q", columns[0], got)
		}
		checkCh21(t, o)
	}
	for i, value := range []string{"it's \"q\"", `back\slash \n \0 \x41 \Z`, "line\nbreak\r\nend\r", "a\\\nb", "a\\\r\nb", "trailing\\", "é😀​", "a\x00b", "\xff\xfe'"} {
		t.Run(fmt.Sprintf("string/%d", i), func(t *testing.T) {
			literal, err := chanalysis.Engine.StringLiteral(value)
			if err != nil {
				checkCh21(t, ch21Outcome{failure: "omni: " + err.Error()})
				return
			}
			read(t, literal, []byte(value))
		})
	}
	for i, value := range [][]byte{{0x00, 0x27, 0x5c, 0xff, 0x0a}, {}} {
		t.Run(fmt.Sprintf("bytes/%d", i), func(t *testing.T) {
			read(t, chanalysis.Engine.BytesLiteral(value), value)
		})
	}
}

// quoteString writes s as a ClickHouse string literal.
func quoteString(s string) string {
	return "'" + strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(s) + "'"
}

// ch21Gaps lists, by case, the outputs ClickHouse 21.3 does not run as
// written, or runs into another schema than the one it was written from: what
// omni writes that the oldest release Bytebase supports does not take. Each
// entry's case passes only while it fails exactly as recorded, so an entry
// cannot hide another failure and cannot outlive its gap: a fix fails the
// case until the entry is removed, and so does an entry no case visits.
//
// This is the work list. An entry is not a way to make a new failure pass.
//
// An entry's cause says what 21.3 lacks, read on 21.3.2.5, and the release
// read to have it: 21.8.15.7, 21.11.2.2 for information_schema (21.10.2.15
// has none), or the pinned 26.8.
var ch21Gaps = map[string]ch21Gap{
	// The sync is the first gap: every definition is written from a synced
	// schema, so on 21.3 Bytebase has none to write.
	"TestClickHouse21Sync/instance": {
		kind:    "sync",
		failure: `failed to execute query "SELECT VERSION()": code: 46, message: Unknown function VERSION`,
		cause: "the version query calls VERSION(), which 21.3 knows only as version() (21.8 takes both). " +
			"Past it, SyncInstance lists databases from information_schema.schemata, which ClickHouse has from 21.11",
	},
	"TestClickHouse21Sync/database": {
		kind:    "sync",
		failure: "not found: Database information_schema doesn't exist",
		cause: "SyncDatabase reads columns from information_schema.columns, which ClickHouse has from 21.11, and reports 21.3's " +
			"UNKNOWN_DATABASE (81) for it as driver.ErrNotFound, as if the synced database were missing. " +
			"Past it, 21.3 has no system.tables.comment and no system.data_skipping_indices, which the sync reads too (21.8 has both)",
	},

	// A definition written from a table's parts rather than its statement, as
	// for metadata no sync recorded.
	"TestClickHouse21Definitions/schema/structured": {
		kind: "definition",
		refused: []ch21Refusal{
			{"CREATE TABLE `measures` (\n  `id` UInt64,\n  `day` Date,\n  `version` UInt32,\n  `label` LowCardinality(String),\n  `pair` Tuple(a Int32, b String),\n  `nest.k` Array(String),\n  `nest.v` Array(UInt32),\n  `note` String,\n  INDEX `id_minmax` id TYPE minmax GRANULARITY 1,\n  INDEX `label_set` label TYPE set GRANULARITY 2\n)\nENGINE = ReplacingMergeTree\nORDER BY (id, day)\nPRIMARY KEY id",
				"code: 80, message: Set index must have exactly one argument"},
		},
		differs: "measures: missing",
		cause: "the sync records a data-skipping index's type without its arguments (system.data_skipping_indices.type: set, not " +
			"type_full's set(100)), so the definition states TYPE set, which every release refuses, 26.8 too; not a 21.3 gap, " +
			"found here because 26.8's round trip keeps each table's statement",
	},

	// The JSON plan: 21.3's EXPLAIN PLAN takes the settings optimize, actions,
	// description and header; 21.8 takes json and indexes too.
	"TestClickHouse21Queries/explain_json/select_star":     explainJSONGap("SELECT * FROM events ORDER BY id"),
	"TestClickHouse21Queries/explain_json/primary_key":     explainJSONGap("SELECT id, name FROM events WHERE id = 1"),
	"TestClickHouse21Queries/explain_json/group_by":        explainJSONGap("SELECT level, count() AS n FROM events GROUP BY level ORDER BY n DESC, level"),
	"TestClickHouse21Queries/explain_json/join":            explainJSONGap("SELECT e.id, t.c FROM events AS e INNER JOIN totals AS t ON e.retries = t.k"),
	"TestClickHouse21Queries/explain_json/in_subquery":     explainJSONGap("SELECT id FROM events WHERE name IN (SELECT name FROM event_names) ORDER BY id"),
	"TestClickHouse21Queries/explain_json/final":           explainJSONGap("SELECT id, label FROM measures FINAL WHERE day >= '2026-01-01'"),
	"TestClickHouse21Queries/explain_json/sample":          explainJSONGap("SELECT id FROM measures SAMPLE 1 / 2"),
	"TestClickHouse21Queries/explain_json/prewhere":        explainJSONGap("SELECT id FROM events PREWHERE name = 'a' WHERE retries > 0"),
	"TestClickHouse21Queries/explain_json/array_join":      explainJSONGap("SELECT id, tag FROM events ARRAY JOIN tags AS tag ORDER BY id, tag"),
	"TestClickHouse21Queries/explain_json/union_all":       explainJSONGap("SELECT k FROM (SELECT k FROM signs UNION ALL SELECT k FROM totals) ORDER BY k"),
	"TestClickHouse21Queries/explain_json/with_alias":      explainJSONGap("WITH 2 AS two SELECT id * two AS twice FROM events ORDER BY twice"),
	"TestClickHouse21Queries/explain_json/with_subquery":   explainJSONGap("WITH ids AS (SELECT id FROM events) SELECT count() AS n FROM ids"),
	"TestClickHouse21Queries/explain_json/settings":        explainJSONGap("SELECT id FROM events ORDER BY id LIMIT 1 SETTINGS max_threads = 1"),
	"TestClickHouse21Queries/explain_json/view_over_mv":    explainJSONGap("SELECT * FROM a_reads_mv ORDER BY k"),
	"TestClickHouse21Queries/explain_json/skip_index":      explainJSONGap("SELECT name FROM events WHERE has(tags, 'x')"),
	"TestClickHouse21Queries/explain_json/aggregate_state": explainJSONGap("SELECT k, sumMerge(s) AS total FROM agg GROUP BY k ORDER BY k"),
	"TestClickHouse21Queries/explain_json/table_function":  explainJSONGap("SELECT number FROM numbers(3)"),
	"TestClickHouse21Queries/explain_json/nested_tuple":    explainJSONGap("SELECT id, `nest.k`, pair FROM measures"),
	"TestClickHouse21Queries/explain_json/view_join":       explainJSONGap("SELECT * FROM joined"),
	"TestClickHouse21Queries/explain_json/merge_table":     explainJSONGap("SELECT count() AS n FROM merged"),
	"TestClickHouse21Queries/explain_json/buffer_table":    explainJSONGap("SELECT k, c FROM buffered ORDER BY k"),
}

// explainJSONGap is the gap of query's JSON plan, which Explain writes as
// EXPLAIN json = 1, indexes = 1 and 21.3 refuses.
func explainJSONGap(query string) ch21Gap {
	return ch21Gap{
		kind:    "explain",
		refused: []ch21Refusal{{"EXPLAIN json = 1, indexes = 1 " + query, `code: 115, message: Unknown setting "json" for EXPLAIN PLAN query`}},
		cause:   "Explain writes the JSON plan with the EXPLAIN settings json and indexes, which 21.8 takes and 21.3 does not; Explain is told no release",
	}
}
