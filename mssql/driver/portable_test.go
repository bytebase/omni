package driver

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/google/go-cmp/cmp"
	gomssqldb "github.com/microsoft/go-mssqldb"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/testing/protocmp"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/driver"
	metadatapb "github.com/bytebase/omni/metadata"
	mssqlanalysis "github.com/bytebase/omni/mssql/analysis"
	"github.com/bytebase/omni/mssql/catalog"
	"github.com/bytebase/omni/mssql/internal/testcontainer"
)

// The tests in this file run what omni writes for SQL Server on SQL Server
// 2019, the oldest release Bytebase supports, and on the pinned 2022 one: a
// database's definitions, each object's, metadata migrations, prior backups
// and their restores, CREATE DATABASE and EXPLAIN. What the servers refuse or
// restore differently is portableGaps, the work list.

// The two releases: the oldest Bytebase supports and the pinned one.
const (
	oldRelease = testcontainer.MSSQL2019
	newRelease = testcontainer.Default
)

// release is how a case's name spells a pin role.
func release(role string) string {
	if role == oldRelease {
		return "2019"
	}
	return "2022"
}

// portableCorpus is the schema the outputs write: the sync corpus, the dump
// corpus and testdata/portable/corpus.sql, which use only what SQL Server
// 2019 has.
func portableCorpus(t *testing.T) string {
	t.Helper()
	var parts []string
	for _, path := range []string{
		filepath.Join("testdata", "corpus.sql"),
		filepath.Join("testdata", "dump", "corpus.sql"),
		filepath.Join("testdata", "portable", "corpus.sql"),
	} {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		parts = append(parts, string(b))
	}
	return strings.Join(parts, "\nGO\n")
}

// portableChanges is the second version of portableCorpus.
func portableChanges(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "portable", "changes.sql"))
	if err != nil {
		t.Fatal(err)
	}
	return portableCorpus(t) + "\nGO\n" + string(b)
}

// buildDatabase creates the database name on the server of role, runs script
// in it, and returns its sync.
func buildDatabase(t *testing.T, role, name, script string) *metadatapb.DatabaseSchemaMetadata {
	t.Helper()
	db := testcontainer.OpenDatabase(t, role, name)
	execCorpus(t, db, script)
	m, err := SyncDatabase(context.Background(), db, name)
	if err != nil {
		t.Fatalf("sync %s on %s: %v", name, role, err)
	}
	return m
}

// serverVersion is the version SyncInstance records for the server of role,
// which Bytebase passes on as EngineVersion and BackupRequest.Version.
func serverVersion(t *testing.T, role string) string {
	t.Helper()
	instance, err := (&Driver{db: testcontainer.OpenRole(t, role)}).SyncInstance(context.Background())
	if err != nil {
		t.Fatalf("sync the instance of %s: %v", role, err)
	}
	return instance.Version
}

// A portableServer is one release's version and its sync of the corpus's
// two versions, and of checkedColumn.
type portableServer struct {
	version string
	v1, v2  *metadatapb.DatabaseSchemaMetadata
	// checked is checkedColumn's schema.
	checked *metadatapb.DatabaseSchemaMetadata
}

// uncheckedTable and checkedColumn are a table, and the table with a column
// added under a CHECK, the smallest migration whose statements one batch
// cannot hold: SQL Server compiles a batch before it runs any of it, and the
// CHECK names a column the table does not have yet.
const (
	uncheckedTable = "CREATE TABLE dbo.t (id INT NOT NULL CONSTRAINT PK_t PRIMARY KEY);"
	checkedColumn  = uncheckedTable + "\nGO\nALTER TABLE dbo.t ADD note NVARCHAR(10) NULL CONSTRAINT CK_t_note CHECK (note <> N'');"
)

// A portableForm is one output omni writes of a source server's schema, run
// on a database of the target server.
type portableForm struct {
	name string
	// start builds the database the output runs in; "" leaves it empty.
	start string
	// want is the target server's own sync of the schema the output states.
	want *metadatapb.DatabaseSchemaMetadata
	// objects marks the writers of one object each, which write no trigger,
	// no comment of a view or routine and no index of a view.
	objects bool
	// migration marks a metadata migration, which starts from the sync of
	// the database it runs in and is asked for a server version.
	migration bool
	// render writes the output; a migration's from the sync from, for the
	// server version.
	render func(from *metadatapb.DatabaseSchemaMetadata, version string) (string, error)
}

// portableForms are the outputs of src's schema for a database of tgt: the
// dump, the database definition Definitions writes, every object's
// definition, and the metadata migrations from an empty database, from the
// first version to the second and back, and to checkedColumn.
func portableForms(t *testing.T, src, tgt *portableServer) []portableForm {
	ctx := context.Background()
	definitions := catalog.Engine.Definitions()
	migration := func(to *metadatapb.DatabaseSchemaMetadata) func(*metadatapb.DatabaseSchemaMetadata, string) (string, error) {
		return func(from *metadatapb.DatabaseSchemaMetadata, version string) (string, error) {
			to := withMadeUpNamesOf(to, from)
			return catalog.Engine.MetadataMigration(ctx, analysis.MetadataMigrationRequest{
				From:          &analysis.Database{Name: from.Name, Metadata: from},
				To:            &analysis.Database{Name: to.Name, Metadata: to},
				EngineVersion: version,
			})
		}
	}
	return []portableForm{
		{name: "dump", want: tgt.v1, render: func(*metadatapb.DatabaseSchemaMetadata, string) (string, error) {
			var b strings.Builder
			err := (&Driver{}).Dump(ctx, &b, src.v1)
			return b.String(), err
		}},
		{name: "definition", want: tgt.v1, render: func(*metadatapb.DatabaseSchemaMetadata, string) (string, error) {
			return definitions.Database(src.v1, analysis.DefinitionOptions{})
		}},
		{name: "objects", want: tgt.v1, objects: true, render: func(*metadatapb.DatabaseSchemaMetadata, string) (string, error) {
			return objectDefinitions(src.v1)
		}},
		{name: "migration_from_empty", migration: true, want: tgt.v1, render: migration(src.v1)},
		{name: "migration_up", migration: true, start: portableCorpus(t), want: tgt.v2, render: migration(src.v2)},
		{name: "migration_down", migration: true, start: portableChanges(t), want: tgt.v1, render: migration(src.v1)},
		{name: "migration_check_on_added_column", migration: true, start: uncheckedTable, want: tgt.checked, render: migration(src.checked)},
	}
}

// objectDefinitions writes every table, view, function and procedure with
// the writer Definitions has for it, in the order the database definition
// writes them, a system-versioned table after its history table, after what
// Definitions has no writer for: schemas, types, synonyms and sequences, as
// the database definition writes them.
func objectDefinitions(m *metadatapb.DatabaseSchemaMetadata) (string, error) {
	definitions := catalog.Engine.Definitions()
	whole, err := definitions.Database(m, analysis.DefinitionOptions{})
	if err != nil {
		return "", err
	}
	rest := proto.CloneOf(m)
	for _, schema := range rest.Schemas {
		schema.Tables, schema.Views, schema.Functions, schema.Procedures = nil, nil, nil, nil
	}
	prerequisites, err := definitions.Database(rest, analysis.DefinitionOptions{})
	if err != nil {
		return "", err
	}
	type piece struct {
		at      int
		id      string
		history string // the history table a table's definition names
		text    string
	}
	var pieces []piece
	add := func(id, history, needle string, text string, err error) error {
		if err != nil {
			return fmt.Errorf("%s: %w", id, err)
		}
		at := strings.Index(whole, needle)
		if at < 0 {
			return fmt.Errorf("%s is not in the database definition", id)
		}
		pieces = append(pieces, piece{at: at, id: id, history: history, text: text})
		return nil
	}
	for _, schema := range m.Schemas {
		for _, table := range schema.Tables {
			history := ""
			if period := table.GetSystemTime(); period.GetSystemVersioning() && period.GetHistoryTable() != "" {
				history = period.GetHistorySchema() + "." + period.GetHistoryTable()
			}
			text, err := definitions.Table(schema.Name, table, nil)
			if err := add(schema.Name+"."+table.Name, history, "CREATE TABLE "+bracket(schema.Name)+"."+bracket(table.Name)+" (", text, err); err != nil {
				return "", err
			}
		}
		for _, view := range schema.Views {
			text, err := definitions.View(schema.Name, view)
			if err := add(schema.Name+"."+view.Name, "", view.Definition, text, err); err != nil {
				return "", err
			}
		}
		for _, function := range schema.Functions {
			text, err := definitions.Function(schema.Name, function)
			if err := add(schema.Name+"."+function.Name, "", function.Definition, text, err); err != nil {
				return "", err
			}
		}
		for _, procedure := range schema.Procedures {
			text, err := definitions.Procedure(schema.Name, procedure)
			if err := add(schema.Name+"."+procedure.Name, "", procedure.Definition, text, err); err != nil {
				return "", err
			}
		}
	}
	slices.SortStableFunc(pieces, func(a, b piece) int { return a.at - b.at })
	// A table's definition turns its versioning on, which needs its history
	// table: the table moves after it.
	for i := 0; i < len(pieces); i++ {
		if pieces[i].history == "" {
			continue
		}
		j := slices.IndexFunc(pieces, func(p piece) bool { return p.id == pieces[i].history })
		if j > i {
			moved := pieces[i]
			pieces = slices.Insert(slices.Delete(pieces, i, i+1), j, moved)
			i--
		}
	}
	var b strings.Builder
	b.WriteString(prerequisites)
	for _, p := range pieces {
		if b.Len() > 0 && !strings.HasSuffix(b.String(), "GO\n\n") {
			b.WriteString("\nGO\n\n")
		}
		b.WriteString(p.text)
	}
	return b.String(), nil
}

// withMadeUpNamesOf returns to with each constraint name the server made
// up as from names the same constraint: the one name from holds with the
// same kind, table and column. SQL Server makes a name up of the object's
// id, so two databases of one schema name such a constraint apart, and a
// migration from one to the other renames it, dropping and adding it. A
// migration Bytebase plans for a schema edited from the database's own sync
// keeps the name, and so does one here: it changes what the versions change.
func withMadeUpNamesOf(to, from *metadatapb.DatabaseSchemaMetadata) *metadatapb.DatabaseSchemaMetadata {
	names := func(m *metadatapb.DatabaseSchemaMetadata) map[string][]string {
		out := map[string][]string{}
		replaceStrings(proto.CloneOf(m).ProtoReflect(), func(s string) string {
			if match := madeUpName.FindStringSubmatch(s); match != nil && !slices.Contains(out[match[1]], s) {
				out[match[1]] = append(out[match[1]], s)
			}
			return s
		})
		return out
	}
	theirs, ours := names(from), names(to)
	rename := map[string]string{}
	for prefix, own := range ours {
		if other := theirs[prefix]; len(own) == 1 && len(other) == 1 {
			rename[own[0]] = other[0]
		}
	}
	to = proto.CloneOf(to)
	replaceStrings(to.ProtoReflect(), func(s string) string {
		if name, ok := rename[s]; ok {
			return name
		}
		return s
	})
	return to
}

// madeUpName is a constraint name the server made up, as the tape stands it
// in: its kind, table and column, then the stand-in's number.
var madeUpName = regexp.MustCompile(`^((?:PK|UQ|DF|CK|FK)__.+__)standin[0-9]+$`)

// TestPortableDefinitions runs every form omni writes a database in on SQL
// Server 2019 and 2022. The corpus is created on both and synced; each form
// of one release's sync runs in a database of the other or the same release,
// batch by batch, and the database must sync as the corpus created there
// directly does. A migration runs in a database that release built in the
// migration's starting version, from that database's sync, and must leave it
// syncing as the target version built there; it is asked for the release's
// version as SyncInstance records it and for an unknown one. The sources are
// 2019's on 2019 and on 2022, and 2022's on 2019: omni writes a definition
// knowing no version, and Bytebase migrates a 2019 database to a schema
// synced on 2022.
func TestPortableDefinitions(t *testing.T) {
	trackPortableGaps(t)
	servers := map[string]*portableServer{}
	for _, role := range []string{oldRelease, newRelease} {
		servers[role] = &portableServer{
			version: serverVersion(t, role),
			v1:      buildDatabase(t, role, "pt_v1", portableCorpus(t)),
			v2:      buildDatabase(t, role, "pt_v2", portableChanges(t)),
			checked: buildDatabase(t, role, "pt_checked", checkedColumn),
		}
	}
	for _, c := range []struct{ source, target string }{{oldRelease, oldRelease}, {oldRelease, newRelease}, {newRelease, oldRelease}} {
		src, tgt := servers[c.source], servers[c.target]
		t.Run(release(c.source)+"_on_"+release(c.target), func(t *testing.T) {
			runForms(t, c.source, c.target, tgt.version, portableForms(t, src, tgt), checkPortableGaps, nil)
		})
	}
}

// TestPortable2022OnlyDefinitions runs the forms of a schema only SQL Server
// 2022 holds, testdata/portable/only2022.sql created and synced on it: on
// 2022, where the database must sync as the schema created there does, and
// on 2019, which must refuse only statements in the syntax 2022 added
// (only2022Syntax) and what depends on the objects they create. What 2019
// holds then is not compared: it cannot hold the schema.
func TestPortable2022OnlyDefinitions(t *testing.T) {
	trackPortableGaps(t)
	b, err := os.ReadFile(filepath.Join("testdata", "portable", "only2022.sql"))
	if err != nil {
		t.Fatal(err)
	}
	src := &portableServer{v1: buildDatabase(t, newRelease, "pt_only2022", string(b))}
	facts := unsyncedFacts(t, testcontainer.OpenDatabase(t, newRelease, "pt_only2022"))
	for _, target := range []string{oldRelease, newRelease} {
		t.Run("2022_on_"+release(target), func(t *testing.T) {
			tgt := &portableServer{version: serverVersion(t, target), v1: src.v1}
			var forms []portableForm
			for _, form := range portableForms(t, src, tgt) {
				if form.start == "" {
					forms = append(forms, form)
				}
			}
			if target == oldRelease {
				runForms(t, newRelease, target, tgt.version, forms, check2022Only, nil)
				return
			}
			runForms(t, newRelease, target, tgt.version, forms, checkPortableGaps, func(t *testing.T, db *sql.DB) []portableFailure {
				var out []portableFailure
				restored := unsyncedFacts(t, db)
				for _, fact := range facts {
					if !slices.Contains(restored, fact) {
						out = append(out, failures("loses "+fact)...)
					}
				}
				return out
			})
		})
	}
}

// unsyncedFacts lists what SQL Server 2022 keeps of only2022.sql that a
// sync does not read: a ledger table, XML compression, and a clustered
// columnstore index's ORDER columns.
func unsyncedFacts(t *testing.T, db *sql.DB) []string {
	t.Helper()
	rows, err := db.QueryContext(context.Background(), `SELECT 'ledger table ' + SCHEMA_NAME(schema_id) + '.' + name FROM sys.tables WHERE ledger_type <> 0
UNION ALL SELECT DISTINCT 'XML compression of ' + OBJECT_SCHEMA_NAME(object_id) + '.' + OBJECT_NAME(object_id) FROM sys.partitions WHERE xml_compression <> 0
UNION ALL SELECT 'columnstore order ' + OBJECT_SCHEMA_NAME(object_id) + '.' + OBJECT_NAME(object_id) + '.' + COL_NAME(object_id, column_id) FROM sys.index_columns WHERE column_store_order_ordinal > 0
ORDER BY 1`)
	if err != nil {
		t.Fatalf("read what the sync does not: %v", err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var fact string
		if err := rows.Scan(&fact); err != nil {
			t.Fatal(err)
		}
		out = append(out, fact)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if len(out) == 0 && strings.HasSuffix(t.Name(), "TestPortable2022OnlyDefinitions") {
		t.Fatal("only2022.sql holds none of what the sync does not read")
	}
	return out
}

// only2022Syntax matches what SQL Server 2022 added that only2022.sql
// states: GREATEST and LEAST, IS [NOT] DISTINCT FROM, DATETRUNC, a WINDOW
// clause, JSON_OBJECT, GENERATE_SERIES, LEDGER, XML_COMPRESSION and a
// columnstore index's ORDER.
var only2022Syntax = regexp.MustCompile(`(?is)\b(?:GREATEST|LEAST|DATETRUNC|JSON_OBJECT|GENERATE_SERIES)\s*\(|\bIS\s+(?:NOT\s+)?DISTINCT\s+FROM\b|\bWINDOW\s+\w+\s+AS\s*\(|\bLEDGER\s*=|\bXML_COMPRESSION\b|\bCOLUMNSTORE\s+INDEX\b.*\bORDER\s*\(`)

// createdObjects matches the name each CREATE statement of a batch gives
// its object.
var createdObjects = regexp.MustCompile(`(?im)^\s*CREATE\s+(?:TABLE|VIEW|FUNCTION|PROCEDURE|TRIGGER|TYPE|SEQUENCE|SYNONYM)\s+(?:\[?\w+\]?\.)?\[?(\w+)\]?`)

// check2022Only holds a case of TestPortable2022OnlyDefinitions on 2019 to
// portableGaps after the refusals 2019 owes the schema: a statement in
// only2022Syntax, and one naming an object the batch of such a statement
// creates, since SQL Server runs none of a batch it cannot compile. It
// requires one at least. What 2019 then holds is not compared. A migration
// asked for 2019 owes none: it should refuse what 2019 cannot hold, as
// PostgreSQL's does, so every refusal of one is a gap.
func check2022Only(t *testing.T, cases []portableFailure) {
	t.Helper()
	var rest, refused []portableFailure
	var lost []string
	owed := 0
	for _, f := range cases {
		if f.statement == "" {
			continue
		}
		refused = append(refused, f)
		if !only2022Syntax.MatchString(f.statement) && !slices.ContainsFunc(lost, func(name string) bool { return strings.Contains(f.statement, name) }) {
			rest = append(rest, f)
			continue
		}
		owed++
		for _, name := range createdObjects.FindAllStringSubmatch(f.batch, -1) {
			lost = append(lost, name[1])
		}
		t.Logf("2019 refuses what needs 2022: %s", f.text)
	}
	if owed == 0 {
		t.Errorf("2019 takes every statement of a schema only 2022 holds")
	}
	if strings.HasSuffix(t.Name(), "/for_"+release(oldRelease)) {
		checkPortableGaps(t, refused)
		return
	}
	checkPortableGaps(t, rest)
}

// runForms runs each form of the source server's schema on the target
// server, whose version SyncInstance records as version, and hands each
// case's failures to check. A migration asked for an unknown version runs
// in a database of its own only where its text differs from the one asked
// for version.
func runForms(t *testing.T, source, target, version string, forms []portableForm, check func(*testing.T, []portableFailure), more func(*testing.T, *sql.DB) []portableFailure) {
	t.Helper()
	for _, form := range forms {
		name := "pt_" + release(source) + "_" + form.name
		if !form.migration {
			t.Run(form.name, func(t *testing.T) {
				db := testcontainer.OpenDatabase(t, target, name)
				text, err := form.render(nil, "")
				failures := runOutput(t, db, name, text, err, form.want, func(m *metadatapb.DatabaseSchemaMetadata) *metadatapb.DatabaseSchemaMetadata {
					return comparable(m, form.objects, source != target)
				})
				if more != nil {
					failures = append(failures, more(t, db)...)
				}
				check(t, failures)
			})
			continue
		}
		t.Run(form.name, func(t *testing.T) {
			var first struct {
				from     *metadatapb.DatabaseSchemaMetadata
				text     string
				failures []portableFailure
			}
			for i, v := range []struct{ name, version string }{{"for_" + release(target), version}, {"for_unknown_version", ""}} {
				t.Run(v.name, func(t *testing.T) {
					if i > 0 && first.from != nil {
						if text, err := form.render(first.from, v.version); err == nil && text == first.text {
							check(t, first.failures)
							return
						}
					}
					name := fmt.Sprintf("%s_%d", name, i)
					db := testcontainer.OpenDatabase(t, target, name)
					execCorpus(t, db, form.start)
					from, err := SyncDatabase(context.Background(), db, name)
					if err != nil {
						t.Fatalf("sync the database the %s starts from: %v", form.name, err)
					}
					text, err := form.render(from, v.version)
					// A migration keeps the names the database made up,
					// which the target release's own build of the version
					// names apart.
					failures := runOutput(t, db, name, text, err, form.want, func(m *metadatapb.DatabaseSchemaMetadata) *metadatapb.DatabaseSchemaMetadata {
						return comparable(m, false, true)
					})
					if more != nil {
						failures = append(failures, more(t, db)...)
					}
					if i == 0 && err == nil {
						first.from, first.text, first.failures = from, text, failures
					}
					check(t, failures)
				})
			}
		})
	}
}

// A portableFailure is one failure of a case.
type portableFailure struct {
	// statement is the statement the server refused, "" for any other
	// failure, and batch the batch it was in.
	statement, batch string
	// text is the failure as portableGaps phrases it.
	text string
}

// failures are failures that refuse no statement.
func failures(texts ...string) []portableFailure {
	out := make([]portableFailure, len(texts))
	for i, text := range texts {
		out[i] = portableFailure{text: text}
	}
	return out
}

// runOutput runs text, an output or the error rendering it returned, in db,
// the database name, and returns its failures: each statement the server
// refused, then each object the database then holds differently from want,
// as view shows both.
func runOutput(t *testing.T, db *sql.DB, name, text string, err error, want *metadatapb.DatabaseSchemaMetadata, view func(*metadatapb.DatabaseSchemaMetadata) *metadatapb.DatabaseSchemaMetadata) []portableFailure {
	t.Helper()
	if err != nil {
		return failures("render: " + err.Error())
	}
	out := applyScript(t, db, text)
	restored, err := SyncDatabase(context.Background(), db, name)
	if err != nil {
		t.Fatalf("sync the database the output ran in: %v", err)
	}
	out = append(out, failures(schemaDifferences(t, view(want), view(restored))...)...)
	if len(out) > 0 {
		t.Logf("the output:\n%s", text)
	}
	return out
}

// applyScript runs script in db batch by batch, as Driver.Execute splits it,
// on past a batch the server refuses, and returns a failure for each refused
// statement: the statement of the batch the error's line names, or the batch.
// A batch is sent without the space around it, as execCorpus sends the
// corpus, so a module keeps the text the corpus stored.
func applyScript(t *testing.T, db *sql.DB, script string) []portableFailure {
	t.Helper()
	var failures []portableFailure
	if err := forEachBatch(script, func(command driver.Command) error {
		batch := strings.TrimSpace(command.Text)
		if batch == "" {
			return nil
		}
		if _, err := db.ExecContext(context.Background(), batch); err != nil {
			statement, ok := failingStatement(batch, err)
			if !ok {
				statement = batch
			}
			f := refusal(t, statement, err)
			f.batch = batch
			failures = append(failures, f)
		}
		return nil
	}); err != nil {
		t.Fatalf("split the output: %v", err)
	}
	return failures
}

// refusal is the failure a statement the server refused reports: the error
// number, the statement on one line, cut short, and the message.
func refusal(t *testing.T, statement string, err error) portableFailure {
	t.Helper()
	var e gomssqldb.Error
	if !errors.As(err, &e) {
		t.Fatalf("%s: %v, and not as SQL Server's error", statement, err)
	}
	first := e
	if len(e.All) > 0 {
		first = e.All[0]
	}
	return portableFailure{statement: statement, text: fmt.Sprintf("refused %d %s | %s", first.Number, oneLine(statement), first.Message)}
}

var spaces = regexp.MustCompile(`\s+`)

// oneLine is text with its runs of space as one space, cut to 160 bytes.
func oneLine(text string) string {
	text = strings.TrimSpace(spaces.ReplaceAllString(text, " "))
	if len(text) > 160 {
		text = text[:160] + "..."
	}
	return text
}

// comparable is m as a restore is compared: without its name and sizes,
// without what a writer of one object does not write where objects is set,
// and with every made-up constraint name's stand-in the same where the
// output came from another server, whose made-up names it restores.
func comparable(m *metadatapb.DatabaseSchemaMetadata, objects, otherServer bool) *metadatapb.DatabaseSchemaMetadata {
	m = proto.CloneOf(m)
	m.Name = ""
	for _, schema := range m.Schemas {
		for _, table := range schema.Tables {
			table.RowCount, table.DataSize, table.IndexSize, table.DataFree = 0, 0, 0, 0
			if objects {
				table.Triggers = nil
			}
		}
		if !objects {
			continue
		}
		for _, view := range schema.Views {
			view.Comment, view.Indexes, view.Triggers = "", nil, nil
		}
		for _, function := range schema.Functions {
			function.Comment = ""
		}
		for _, procedure := range schema.Procedures {
			procedure.Comment = ""
		}
	}
	if otherServer {
		replaceStrings(m.ProtoReflect(), func(s string) string { return standInNumber.ReplaceAllString(s, "__standin") })
	}
	return m
}

// standInNumber is the number the tape gives a constraint name the server
// made up (testcontainer.Codec), which differs between two servers' names
// for one constraint.
var standInNumber = regexp.MustCompile(`__standin[0-9]+\b`)

// replaceStrings applies f to every string m holds, at any depth.
func replaceStrings(m protoreflect.Message, f func(string) string) {
	m.Range(func(fd protoreflect.FieldDescriptor, v protoreflect.Value) bool {
		switch {
		case fd.IsList() && fd.Kind() == protoreflect.StringKind:
			list := v.List()
			for i := 0; i < list.Len(); i++ {
				list.Set(i, protoreflect.ValueOfString(f(list.Get(i).String())))
			}
		case fd.IsList() && fd.Message() != nil:
			list := v.List()
			for i := 0; i < list.Len(); i++ {
				replaceStrings(list.Get(i).Message(), f)
			}
		case fd.IsMap():
		case fd.Message() != nil:
			replaceStrings(v.Message(), f)
		case fd.Kind() == protoreflect.StringKind:
			m.Set(fd, protoreflect.ValueOfString(f(v.String())))
		}
		return true
	})
}

// schemaObjects maps every named object of m, at any depth, to the object
// without its named children, by its path: "schemas app / tables accounts /
// columns bio".
func schemaObjects(m proto.Message) map[string]proto.Message {
	out := map[string]proto.Message{}
	var walk func(path string, msg protoreflect.Message)
	walk = func(path string, msg protoreflect.Message) {
		own := proto.Clone(msg.Interface()).ProtoReflect()
		fields := msg.Descriptor().Fields()
		for i := 0; i < fields.Len(); i++ {
			fd := fields.Get(i)
			if !fd.IsList() || fd.Message() == nil {
				continue
			}
			nameField := fd.Message().Fields().ByName("name")
			if nameField == nil || nameField.Kind() != protoreflect.StringKind {
				continue
			}
			own.Clear(fd)
			list := msg.Get(fd).List()
			for j := 0; j < list.Len(); j++ {
				child := list.Get(j).Message()
				name := child.Get(nameField).String()
				if name == "" {
					name = fmt.Sprintf("#%d", j)
				}
				prefix := ""
				if path != "" {
					prefix = path + " / "
				}
				walk(prefix+string(fd.Name())+" "+name, child)
			}
		}
		out[path] = own.Interface()
	}
	walk("", m.ProtoReflect())
	return out
}

// schemaDifferences lists what got holds differently from want, object by
// object: "missing", "extra" or "differs" and the object's path, an object
// that is missing or extra standing for its children.
func schemaDifferences(t *testing.T, want, got *metadatapb.DatabaseSchemaMetadata) []string {
	t.Helper()
	w, g := schemaObjects(want), schemaObjects(got)
	var out, gone []string
	for _, path := range slices.Sorted(maps.Keys(w)) {
		if slices.ContainsFunc(gone, func(p string) bool { return strings.HasPrefix(path, p+" / ") }) {
			continue
		}
		other, ok := g[path]
		switch {
		case !ok:
			out = append(out, "missing "+path)
			gone = append(gone, path)
		case !proto.Equal(w[path], other):
			out = append(out, "differs "+path)
			t.Logf("%s differs (-want +restored):\n%s", path, cmp.Diff(w[path], other, protocmp.Transform()))
		}
	}
	gone = nil
	for _, path := range slices.Sorted(maps.Keys(g)) {
		if _, ok := w[path]; ok || slices.ContainsFunc(gone, func(p string) bool { return strings.HasPrefix(path, p+" / ") }) {
			continue
		}
		out = append(out, "extra "+path)
		gone = append(gone, path)
	}
	return out
}

// TestPortableStatements runs the statements omni writes for a session on
// SQL Server 2019 and 2022: the prior backup of each DML statement of a
// corpus, the comment on its backup table and the restore of its rows, with
// the version SyncInstance records; the CREATE DATABASE of a few names; and
// the EXPLAIN of a few queries in every format the driver offers. Each must
// run, and a restore must leave the rows as they were before the DML.
func TestPortableStatements(t *testing.T) {
	trackPortableGaps(t)
	corpus := portableCorpus(t) + "\nGO\n" + portableRows
	for _, role := range []string{oldRelease, newRelease} {
		t.Run(release(role), func(t *testing.T) {
			version := serverVersion(t, role)
			source := buildDatabase(t, role, "pt_source", corpus)
			testcontainer.OpenDatabase(t, role, "pt_backup")
			t.Run("backup", func(t *testing.T) {
				for i, c := range portableDML {
					t.Run(c.name, func(t *testing.T) {
						checkPortableGaps(t, backupAndRestore(t, role, source, version, fmt.Sprintf("bb%d", i), c.script))
					})
				}
			})
			t.Run("create_database", func(t *testing.T) {
				for _, c := range []struct{ name, database string }{
					{"plain", "pt_created"},
					{"double_quote", `pt "quoted"`},
					{"bracket", "pt]bracket"},
					{"space_and_unicode", "pt ünïcode"},
				} {
					t.Run(c.name, func(t *testing.T) {
						checkPortableGaps(t, createDatabase(t, role, c.database))
					})
				}
			})
		})
	}
	// The explains run last: the tape stands in for each figure of a
	// showplan that varies by run, and numbers a stand-in by how many it has
	// given out, so a constraint name SQL Server made up must have its
	// stand-in before the first showplan.
	t.Run("explain", func(t *testing.T) {
		for _, role := range []string{oldRelease, newRelease} {
			t.Run(release(role), func(t *testing.T) {
				for _, format := range ExplainFormats() {
					t.Run(format.String(), func(t *testing.T) {
						for _, c := range portableQueries {
							t.Run(c.name, func(t *testing.T) {
								checkPortableGaps(t, explain(t, role, format, c.script))
							})
						}
					})
				}
			})
		}
	})
}

// portableRows are the rows portableDML changes. They state each column a
// clock would default, so a recording replays.
const portableRows = `INSERT INTO dump.parents (name, status, created_at, balance) VALUES (N'a', 'open', '2026-01-01', 1), (N'b', 'open', '2026-01-02', 2), (N'c', 'held', '2026-01-03', 3);
INSERT INTO dump.children (id, parent_id, status, note) VALUES (1, 1, 'new', N'x'), (2, 2, 'new', NULL), (3, 2, 'old', N'z');
INSERT INTO app.accounts (email, status, created_at, balance) VALUES (N'a@x', 'open', '2026-01-01', 1), (N'b@x', 'open', '2026-01-02', 2), (N'c@x', 'shut', '2026-01-03', 3);
INSERT INTO app.orders (account_id, total, note) VALUES (1, 5, N'n1'), (1, 20, N'n2'), (2, 30, N'n3');
INSERT INTO app.prices (id, amount) VALUES (1, 1.00), (2, 2.00);
INSERT INTO fid_a.parents (id) VALUES (1), (2);
INSERT INTO fid_b.children (id, parent_id) VALUES (1, 1), (2, 2);
`

// portableDML are the scripts whose statements a prior backup saves.
var portableDML = []struct{ name, script string }{
	{"update", "UPDATE dump.parents SET status = 'closed', balance = balance + 1 WHERE name = N'a';"},
	{"delete", "DELETE FROM dump.children WHERE parent_id = 2;"},
	{"update_join", "UPDATE c SET c.status = 'moved' FROM dump.children AS c JOIN dump.parents AS p ON p.id = c.parent_id WHERE p.name = N'a';"},
	{"delete_identity_with_trigger", "DELETE FROM app.orders WHERE total > 10;"},
	{"update_computed_and_xml_index", "UPDATE app.accounts SET balance = balance + 1, bio = N'b' WHERE status = 'open';"},
	{"two_updates", "UPDATE dump.children SET status = 'a' WHERE id = 1;\nUPDATE dump.children SET note = N'q' WHERE id = 3;"},
	{"update_temporal", "UPDATE app.prices SET amount = amount * 2 WHERE id = 1;"},
	{"delete_other_schema", "DELETE FROM fid_b.children WHERE parent_id = 1;"},
}

// backupAndRestore takes the prior backups of script in the database
// pt_source of role, comments each backup table, runs script, restores
// each backup, and reports what the server refused and each table whose
// rows the restore left different.
func backupAndRestore(t *testing.T, role string, source *metadatapb.DatabaseSchemaMetadata, version, prefix, script string) []portableFailure {
	ctx := context.Background()
	const database, backupDatabase = "pt_source", "pt_backup"
	db := testcontainer.OpenDatabase(t, role, database)
	cat := analysis.Catalog{
		ListDatabaseNames: func(context.Context) ([]string, error) { return []string{backupDatabase, database}, nil },
		GetDatabase: func(_ context.Context, name string) (*analysis.Database, error) {
			if name == database {
				return &analysis.Database{Name: database, Metadata: source}, nil
			}
			return nil, nil
		},
	}
	backups, err := mssqlanalysis.Engine.Backups(ctx, analysis.BackupRequest{
		DefaultDatabase: database,
		SourceDatabase:  database,
		BackupDatabase:  backupDatabase,
		TablePrefix:     prefix,
		Version:         version,
		Catalog:         cat,
	}, script)
	if err != nil {
		return failures("render: " + err.Error())
	}
	if len(backups) == 0 {
		t.Fatalf("no backup of %q", script)
	}
	var out []portableFailure
	before := map[string][][]string{}
	for _, backup := range backups {
		table := bracket(backup.SourceSchema) + "." + bracket(backup.SourceTable)
		before[table] = tableRows(t, db, table)
		statements := []string{backup.Statement}
		comment, err := mssqlanalysis.Engine.BackupComment(analysis.BackupCommentRequest{
			BackupDatabase: backupDatabase,
			BackupTable:    backup.BackupTable,
			Label:          "task 1",
			SourceDatabase: database,
			SourceSchema:   backup.SourceSchema,
			SourceTable:    backup.SourceTable,
		})
		if err != nil {
			out = append(out, failures("render: "+err.Error())...)
		} else {
			statements = append(statements, comment)
		}
		for _, statement := range statements {
			if _, err := db.ExecContext(ctx, statement); err != nil {
				out = append(out, refusal(t, statement, err))
			}
		}
	}
	if _, err := db.ExecContext(ctx, script); err != nil {
		t.Fatalf("%s: %v", script, err)
	}
	for _, backup := range backups {
		restore, err := mssqlanalysis.Engine.RestoreSQL(ctx, analysis.RestoreRequest{
			Script:         script,
			SourceDatabase: database,
			SourceSchema:   backup.SourceSchema,
			SourceTable:    backup.SourceTable,
			BackupDatabase: backupDatabase,
			BackupSchema:   "dbo",
			BackupTable:    backup.BackupTable,
			Start:          backup.Start,
			End:            backup.End,
			Catalog:        cat,
		})
		if err != nil {
			out = append(out, failures("render restore: "+err.Error())...)
			continue
		}
		if _, err := db.ExecContext(ctx, restore); err != nil {
			out = append(out, refusal(t, restore, err))
		}
	}
	for _, table := range slices.Sorted(maps.Keys(before)) {
		if after := tableRows(t, db, table); !slices.EqualFunc(before[table], after, slices.Equal) {
			out = append(out, failures("restores rows differently "+table)...)
			t.Logf("%s before %v, after the restore %v", table, before[table], after)
		}
	}
	return out
}

// tableRows reads a table's rows as text, in the order of its first column.
func tableRows(t *testing.T, db *sql.DB, table string) [][]string {
	t.Helper()
	rows, err := db.QueryContext(context.Background(), "SELECT * FROM "+table+" ORDER BY 1")
	if err != nil {
		t.Fatalf("read %s: %v", table, err)
	}
	defer rows.Close()
	columns, err := rows.Columns()
	if err != nil {
		t.Fatal(err)
	}
	var out [][]string
	for rows.Next() {
		cells := make([]sql.NullString, len(columns))
		dest := make([]any, len(cells))
		for i := range cells {
			dest[i] = &cells[i]
		}
		if err := rows.Scan(dest...); err != nil {
			t.Fatalf("read %s: %v", table, err)
		}
		row := make([]string, len(cells))
		for i, cell := range cells {
			row[i] = "NULL"
			if cell.Valid {
				row[i] = cell.String
			}
		}
		out = append(out, row)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("read %s: %v", table, err)
	}
	return out
}

// createDatabase runs the script CreateDatabase writes for name on the
// server of role and reports whether the server refused it or created a
// database of another name.
func createDatabase(t *testing.T, role, name string) []portableFailure {
	ctx := context.Background()
	stored, script, err := mssqlanalysis.Engine.CreateDatabase(analysis.CreateDatabaseRequest{Name: name})
	if err != nil {
		return failures("render: " + err.Error())
	}
	db := testcontainer.OpenRole(t, role)
	if _, err := db.ExecContext(ctx, script); err != nil {
		return []portableFailure{refusal(t, script, err)}
	}
	var found int
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM sys.databases WHERE name = @p1", stored).Scan(&found); err != nil {
		t.Fatal(err)
	}
	if found != 1 {
		return failures("creates no database named " + stored)
	}
	return nil
}

// portableQueries are the statements EXPLAIN plans.
var portableQueries = []struct{ name, script string }{
	{"select", "SELECT id, email FROM app.accounts WHERE status = 'open';"},
	{"join_group", "SELECT a.id, COUNT(*) AS n FROM app.accounts AS a JOIN app.orders AS o ON o.account_id = a.id GROUP BY a.id;"},
	{"temporal", "SELECT id, amount FROM fid_tmp.prices FOR SYSTEM_TIME ALL WHERE id = 1;"},
	{"cte_top", "WITH c AS (SELECT id, name FROM dump.parents) SELECT TOP (5) id FROM c ORDER BY name;"},
	{"indexed_view", "SELECT customer_id, order_count FROM fid_iv.customer_totals WITH (NOEXPAND);"},
	{"update", "UPDATE dump.children SET status = 'x' WHERE id = 1;"},
}

// explain plans script in format in the database pt_source of role through
// the driver's session, and reports a plan the server refused or did not
// give.
func explain(t *testing.T, role string, format analysis.ExplainFormat, script string) []portableFailure {
	ctx := context.Background()
	d := &Driver{db: testcontainer.OpenDatabase(t, role, "pt_source"), databaseName: "pt_source"}
	session, err := d.Session(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	results, err := session.Query(ctx, script, driver.QueryOptions{Explain: true, ExplainFormat: format})
	if err != nil {
		return []portableFailure{refusal(t, script, err)}
	}
	var out []portableFailure
	for _, result := range results {
		switch {
		case result.Err != nil:
			out = append(out, refusal(t, result.Statement, result.Err))
		case result.Plan == nil || len(result.Rows) == 0:
			out = append(out, failures("gives no plan for "+oneLine(result.Statement))...)
		}
	}
	return out
}

// A portableGap is a case whose output a server refuses or restores
// differently today.
type portableGap struct {
	cause string   // why, one line
	fails []string // a phrase of each failure the case reports, in order
}

// The causes of portableGaps.
const (
	gapViewSemicolon                 = "every release: Definitions writes a view's stored text and appends \";\" (mssql/catalog/definition.go writeView, viewDefinition), but the text already ends in one, so the restored view's text gains \";;\""
	gapCheckOnAddedColumn            = "every release: MetadataMigration adds a column and a CHECK constraint naming it in one batch, and SQL Server compiles a batch before it runs any of it, so it refuses the batch (207) and neither lands"
	gapMigrationIgnoresVersion       = "MetadataMigration ignores EngineVersion: asked for 2019, it writes the 2022-only syntax 2019 refuses (DATETRUNC, WINDOW, GENERATE_SERIES, JSON_OBJECT) where PostgreSQL's refuses the migration"
	gapUnsyncedFacts                 = "2022 only: the sync reads no ledger table, XML compression or ordered columnstore index, so the restore silently makes events a plain table with its ledger columns visible and drops the other two"
	gapUnsyncedFactsAndViewSemicolon = "2022 only: the sync reads no ledger table, XML compression or ordered columnstore index, which the restore drops silently; and, every release, a view's stored text gains \";;\" as in gapViewSemicolon"
	gapRestoreComputed               = "every release: RestoreSQL leaves out a column with Generation, but the sync states a computed column as its Type (\"AS …\") with no Generation, so the restore's MERGE inserts into it and SQL Server refuses (271)"
	gapRestoreHiddenPeriod           = "every release: the backup's SELECT * leaves out a HIDDEN period column, which RestoreSQL's MERGE names (207); a GENERATED ALWAYS column takes no value from an INSERT either"
)

// portableGaps lists the cases of TestPortableDefinitions,
// TestPortable2022OnlyDefinitions and TestPortableStatements that fail
// today, by subtest name: the source and target releases or the release,
// the output kind and the case. A case's failures are, in order, each
// statement the server refused ("refused", SQL Server's error number, the
// statement on one line, "|" and the message) and then each object the
// restored database holds differently from the one the release built
// ("missing", "extra" or "differs" and the object's path), each fact the
// sync does not read that the restore lost ("loses"), or a table whose rows
// a restore left different. A listed case passes only while it fails
// exactly as recorded, so an entry cannot hide anything else and cannot
// outlive its gap: a fix fails the case until the entry is removed.
//
// This is the work list. An entry is not a way to make a new failure pass.
var portableGaps = map[string]portableGap{
	// Definitions append a semicolon to a view's stored text.
	"TestPortableDefinitions/2019_on_2019/definition": {
		cause: gapViewSemicolon,
		fails: []string{
			"differs schemas app / views v_open_accounts",
			"differs schemas dump / views new_view",
			"differs schemas dump / views v_parents",
			"differs schemas fid_iv / views customer_totals",
			"differs schemas fid_tmp / views prices_all",
		},
	},
	"TestPortableDefinitions/2019_on_2019/objects": {
		cause: gapViewSemicolon,
		fails: []string{
			"differs schemas app / views v_open_accounts",
			"differs schemas dump / views new_view",
			"differs schemas dump / views v_parents",
			"differs schemas fid_iv / views customer_totals",
			"differs schemas fid_tmp / views prices_all",
		},
	},
	"TestPortableDefinitions/2019_on_2022/definition": {
		cause: gapViewSemicolon,
		fails: []string{
			"differs schemas app / views v_open_accounts",
			"differs schemas dump / views new_view",
			"differs schemas dump / views v_parents",
			"differs schemas fid_iv / views customer_totals",
			"differs schemas fid_tmp / views prices_all",
		},
	},
	"TestPortableDefinitions/2019_on_2022/objects": {
		cause: gapViewSemicolon,
		fails: []string{
			"differs schemas app / views v_open_accounts",
			"differs schemas dump / views new_view",
			"differs schemas dump / views v_parents",
			"differs schemas fid_iv / views customer_totals",
			"differs schemas fid_tmp / views prices_all",
		},
	},
	"TestPortableDefinitions/2022_on_2019/definition": {
		cause: gapViewSemicolon,
		fails: []string{
			"differs schemas app / views v_open_accounts",
			"differs schemas dump / views new_view",
			"differs schemas dump / views v_parents",
			"differs schemas fid_iv / views customer_totals",
			"differs schemas fid_tmp / views prices_all",
		},
	},
	"TestPortableDefinitions/2022_on_2019/objects": {
		cause: gapViewSemicolon,
		fails: []string{
			"differs schemas app / views v_open_accounts",
			"differs schemas dump / views new_view",
			"differs schemas dump / views v_parents",
			"differs schemas fid_iv / views customer_totals",
			"differs schemas fid_tmp / views prices_all",
		},
	},
	// A metadata migration adds a column and a CHECK constraint on it in one batch.
	"TestPortableDefinitions/2019_on_2019/migration_check_on_added_column/for_2019": {
		cause: gapCheckOnAddedColumn,
		fails: []string{
			"refused 207 ALTER TABLE [dbo].[t] ADD CONSTRAINT [CK_t_note] CHECK ([note]<>N''); | Invalid column name 'note'.",
			"missing schemas dbo / tables t / check_constraints CK_t_note",
			"missing schemas dbo / tables t / columns note",
		},
	},
	"TestPortableDefinitions/2019_on_2019/migration_check_on_added_column/for_unknown_version": {
		cause: gapCheckOnAddedColumn,
		fails: []string{
			"refused 207 ALTER TABLE [dbo].[t] ADD CONSTRAINT [CK_t_note] CHECK ([note]<>N''); | Invalid column name 'note'.",
			"missing schemas dbo / tables t / check_constraints CK_t_note",
			"missing schemas dbo / tables t / columns note",
		},
	},
	"TestPortableDefinitions/2019_on_2022/migration_check_on_added_column/for_2022": {
		cause: gapCheckOnAddedColumn,
		fails: []string{
			"refused 207 ALTER TABLE [dbo].[t] ADD CONSTRAINT [CK_t_note] CHECK ([note]<>N''); | Invalid column name 'note'.",
			"missing schemas dbo / tables t / check_constraints CK_t_note",
			"missing schemas dbo / tables t / columns note",
		},
	},
	"TestPortableDefinitions/2019_on_2022/migration_check_on_added_column/for_unknown_version": {
		cause: gapCheckOnAddedColumn,
		fails: []string{
			"refused 207 ALTER TABLE [dbo].[t] ADD CONSTRAINT [CK_t_note] CHECK ([note]<>N''); | Invalid column name 'note'.",
			"missing schemas dbo / tables t / check_constraints CK_t_note",
			"missing schemas dbo / tables t / columns note",
		},
	},
	"TestPortableDefinitions/2022_on_2019/migration_check_on_added_column/for_2019": {
		cause: gapCheckOnAddedColumn,
		fails: []string{
			"refused 207 ALTER TABLE [dbo].[t] ADD CONSTRAINT [CK_t_note] CHECK ([note]<>N''); | Invalid column name 'note'.",
			"missing schemas dbo / tables t / check_constraints CK_t_note",
			"missing schemas dbo / tables t / columns note",
		},
	},
	"TestPortableDefinitions/2022_on_2019/migration_check_on_added_column/for_unknown_version": {
		cause: gapCheckOnAddedColumn,
		fails: []string{
			"refused 207 ALTER TABLE [dbo].[t] ADD CONSTRAINT [CK_t_note] CHECK ([note]<>N''); | Invalid column name 'note'.",
			"missing schemas dbo / tables t / check_constraints CK_t_note",
			"missing schemas dbo / tables t / columns note",
		},
	},
	// A metadata migration asked for 2019 writes what only 2022 takes.
	"TestPortable2022OnlyDefinitions/2022_on_2019/migration_from_empty/for_2019": {
		cause: gapMigrationIgnoresVersion,
		fails: []string{
			"refused 128 CREATE TABLE [only2022].[scores] ( [id] int NOT NULL, [a] int NULL, [b] int NULL, [day] datetime2(0) NOT NULL CONSTRAINT [DF_scores_day] DEFAULT (datetrunc(day,... | The name \"day\" is not permitted in this context. Valid expressions are constants, constant expressions, and (in some contexts) variables. Column names are not permitted.",
			"refused 208 CREATE VIEW [only2022].[events_Ledger] AS SELECT [id], [note], [ledger_start_transaction_id] AS [ledger_transaction_id], [ledger_start_sequence_number] AS [ledg... | Invalid object name 'only2022.events'.",
			"refused 102 CREATE VIEW [only2022].[running] AS SELECT [id], SUM([a]) OVER w AS [running_a] FROM [only2022].[scores] WINDOW w AS (ORDER BY [id]); | Incorrect syntax near 'w'.",
			"refused 208 CREATE VIEW [only2022].[series] AS SELECT [value] FROM GENERATE_SERIES(1, 10); | Invalid object name 'GENERATE_SERIES'.",
			"refused 102 CREATE FUNCTION [only2022].[as_json] (@id INT) RETURNS NVARCHAR(200) AS BEGIN RETURN JSON_OBJECT('id': @id, 'capped': LEAST(@id, 10)); END; | Incorrect syntax near ':'.",
		},
	},
	// What 2022 added and the sync does not read.
	"TestPortable2022OnlyDefinitions/2022_on_2022/dump": {
		cause: gapUnsyncedFacts,
		fails: []string{
			"differs schemas only2022 / tables events / columns ledger_start_sequence_number",
			"differs schemas only2022 / tables events / columns ledger_start_transaction_id",
			"loses columnstore order only2022.facts.id",
			"loses ledger table only2022.events",
			"loses XML compression of only2022.docs",
		},
	},
	"TestPortable2022OnlyDefinitions/2022_on_2022/migration_from_empty/for_2022": {
		cause: gapUnsyncedFacts,
		fails: []string{
			"differs schemas only2022 / tables events / columns ledger_start_sequence_number",
			"differs schemas only2022 / tables events / columns ledger_start_transaction_id",
			"loses columnstore order only2022.facts.id",
			"loses ledger table only2022.events",
			"loses XML compression of only2022.docs",
		},
	},
	"TestPortable2022OnlyDefinitions/2022_on_2022/migration_from_empty/for_unknown_version": {
		cause: gapUnsyncedFacts,
		fails: []string{
			"differs schemas only2022 / tables events / columns ledger_start_sequence_number",
			"differs schemas only2022 / tables events / columns ledger_start_transaction_id",
			"loses columnstore order only2022.facts.id",
			"loses ledger table only2022.events",
			"loses XML compression of only2022.docs",
		},
	},
	// Both of the above.
	"TestPortable2022OnlyDefinitions/2022_on_2022/definition": {
		cause: gapUnsyncedFactsAndViewSemicolon,
		fails: []string{
			"differs schemas only2022 / tables events / columns ledger_start_sequence_number",
			"differs schemas only2022 / tables events / columns ledger_start_transaction_id",
			"differs schemas only2022 / views events_Ledger",
			"differs schemas only2022 / views running",
			"differs schemas only2022 / views series",
			"loses columnstore order only2022.facts.id",
			"loses ledger table only2022.events",
			"loses XML compression of only2022.docs",
		},
	},
	"TestPortable2022OnlyDefinitions/2022_on_2022/objects": {
		cause: gapUnsyncedFactsAndViewSemicolon,
		fails: []string{
			"differs schemas only2022 / tables events / columns ledger_start_sequence_number",
			"differs schemas only2022 / tables events / columns ledger_start_transaction_id",
			"differs schemas only2022 / views events_Ledger",
			"differs schemas only2022 / views running",
			"differs schemas only2022 / views series",
			"loses columnstore order only2022.facts.id",
			"loses ledger table only2022.events",
			"loses XML compression of only2022.docs",
		},
	},
	// A restore writes to a computed column.
	"TestPortableStatements/2019/backup/update": {
		cause: gapRestoreComputed,
		fails: []string{
			"refused 271 /* Original SQL: UPDATE dump.parents SET status = 'closed', balance = balance + 1 WHERE name = N'a'; */ SET IDENTITY_INSERT [pt_source].[dump].[parents] ON; MER... | The column \"computed\" cannot be modified because it is either a computed column or is the result of a UNION operator.",
			"restores rows differently [dump].[parents]",
		},
	},
	"TestPortableStatements/2019/backup/update_computed_and_xml_index": {
		cause: gapRestoreComputed,
		fails: []string{
			"refused 271 /* Original SQL: UPDATE app.accounts SET balance = balance + 1, bio = N'b' WHERE status = 'open'; */ SET IDENTITY_INSERT [pt_source].[app].[accounts] ON; MERGE ... | The column \"email_lower\" cannot be modified because it is either a computed column or is the result of a UNION operator.",
			"restores rows differently [app].[accounts]",
		},
	},
	"TestPortableStatements/2022/backup/update": {
		cause: gapRestoreComputed,
		fails: []string{
			"refused 271 /* Original SQL: UPDATE dump.parents SET status = 'closed', balance = balance + 1 WHERE name = N'a'; */ SET IDENTITY_INSERT [pt_source].[dump].[parents] ON; MER... | The column \"computed\" cannot be modified because it is either a computed column or is the result of a UNION operator.",
			"restores rows differently [dump].[parents]",
		},
	},
	"TestPortableStatements/2022/backup/update_computed_and_xml_index": {
		cause: gapRestoreComputed,
		fails: []string{
			"refused 271 /* Original SQL: UPDATE app.accounts SET balance = balance + 1, bio = N'b' WHERE status = 'open'; */ SET IDENTITY_INSERT [pt_source].[app].[accounts] ON; MERGE ... | The column \"email_lower\" cannot be modified because it is either a computed column or is the result of a UNION operator.",
			"restores rows differently [app].[accounts]",
		},
	},
	// A restore names a hidden period column the backup left out.
	"TestPortableStatements/2019/backup/update_temporal": {
		cause: gapRestoreHiddenPeriod,
		fails: []string{
			"refused 207 /* Original SQL: UPDATE app.prices SET amount = amount * 2 WHERE id = 1; */ MERGE INTO [pt_source].[app].[prices] AS t USING [pt_backup].[dbo].[bb6_prices_pt_so... | Invalid column name 'valid_from'.",
			"restores rows differently [app].[prices]",
		},
	},
	"TestPortableStatements/2022/backup/update_temporal": {
		cause: gapRestoreHiddenPeriod,
		fails: []string{
			"refused 207 /* Original SQL: UPDATE app.prices SET amount = amount * 2 WHERE id = 1; */ MERGE INTO [pt_source].[app].[prices] AS t USING [pt_backup].[dbo].[bb6_prices_pt_so... | Invalid column name 'valid_from'.",
			"restores rows differently [app].[prices]",
		},
	},
}

var portableGapsSeen sync.Map

// trackPortableGaps fails t, a top-level test, for each entry of
// portableGaps under it that no case checked.
func trackPortableGaps(t *testing.T) {
	top := t.Name()
	t.Cleanup(func() {
		// A run of chosen subtests leaves the others' entries unvisited.
		if t.Failed() || strings.Contains(testRun(), "/") {
			return
		}
		for _, name := range slices.Sorted(maps.Keys(portableGaps)) {
			if _, seen := portableGapsSeen.Load(name); !seen && strings.HasPrefix(name, top+"/") {
				t.Errorf("portableGaps lists %s (%s), but no such case ran: remove the entry", name, portableGaps[name].cause)
			}
		}
	})
}

func testRun() string {
	if f := flag.Lookup("test.run"); f != nil {
		return f.Value.String()
	}
	return ""
}

// checkPortableGaps holds the case t to portableGaps: failures must be the
// ones its entry records, and a case without one must have none.
func checkPortableGaps(t *testing.T, cases []portableFailure) {
	t.Helper()
	failures := make([]string, len(cases))
	for i, f := range cases {
		failures[i] = f.text
	}
	g, known := portableGaps[t.Name()]
	if known {
		portableGapsSeen.Store(t.Name(), true)
	}
	switch {
	case !known && len(failures) == 0:
		return
	case !known:
		var b strings.Builder
		fmt.Fprintf(&b, "%q: {\n\tcause: \"\",\n\tfails: []string{\n", t.Name())
		for _, f := range failures {
			fmt.Fprintf(&b, "\t\t%q,\n", f)
		}
		b.WriteString("\t},\n},")
		t.Errorf("the case fails, and portableGaps does not list it:\n%s\n\nIts entry would be:\n%s", strings.Join(failures, "\n"), b.String())
	case len(failures) == 0:
		t.Errorf("portableGaps lists this case (%s), but it passes: the gap is closed, remove the entry", g.cause)
	default:
		matches := len(failures) == len(g.fails)
		for i := 0; matches && i < len(g.fails); i++ {
			matches = strings.Contains(failures[i], g.fails[i])
		}
		if !matches {
			t.Errorf("portableGaps records %d failures for this case (%s):\n%s\nIt now fails %d times:\n%s",
				len(g.fails), g.cause, strings.Join(g.fails, "\n"), len(failures), strings.Join(failures, "\n"))
			return
		}
		t.Logf("known gap: %s", g.cause)
	}
}
