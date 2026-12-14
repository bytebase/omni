package driver

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	gomysql "github.com/go-sql-driver/mysql"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"gopkg.in/yaml.v3"

	"github.com/bytebase/omni/analysis"
	mariadbanalysis "github.com/bytebase/omni/mariadb/analysis"
	"github.com/bytebase/omni/mariadb/internal/testcontainer"
	metadatapb "github.com/bytebase/omni/metadata"
)

// The oldest-release tests run every form omni writes a synced MariaDB
// database in on mariadb:10.7.8 (pins.tsv role mariadb107), the oldest release
// Bytebase supports (docs.bytebase.com/introduction/supported-databases). Each
// schema of the corpus is created and synced there with this driver; each form
// of the snapshot then runs in the emptied database, on a connection of its
// own as Execute runs a script, and must restore what the server held.
// oldestGaps lists every form of a case that does not today.

// oldestPair is two versions of a schema, each in a form 10.7.8 takes. A
// side may be empty.
type oldestPair struct {
	name     string
	old, new string
	// chunked marks text written as execCorpus runs it, a request per
	// paragraph, which a package body's semicolons need.
	chunked bool
}

// oldestSnapshotCase is a schema pair of
// mariadb/catalog/testdata/metadata_migration, which Bytebase synced on the
// release the file is named for.
type oldestSnapshotCase struct {
	Description string `yaml:"description"`
	OldSchema   string `yaml:"oldSchema"`
	NewSchema   string `yaml:"newSchema"`
}

func readOldestCases(t *testing.T, release string) []oldestSnapshotCase {
	t.Helper()
	content, err := os.ReadFile(filepath.Join("..", "catalog", "testdata", "metadata_migration", release+".yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []oldestSnapshotCase
	if err := yaml.Unmarshal(content, &cases); err != nil {
		t.Fatal(err)
	}
	return cases
}

// oldestTrims rewrite a schema of the 11.8.8 fixture into one 10.7.8 takes,
// each for a feature 10.7 lacks.
var oldestTrims = []struct {
	re   *regexp.Regexp
	with string
}{
	// MariaDB has MySQL's utf8mb4_0900_ai_ci, as an alias, from 11.4.5.
	{regexp.MustCompile(`utf8mb4_0900_ai_ci`), "utf8mb4_general_ci"},
	// INET4 is 10.10's.
	{regexp.MustCompile(`\bINET4\b`), "INET6"},
	// A sequence's AS type is 11.5's.
	{regexp.MustCompile(`\bAS INT UNSIGNED `), ""},
	// 10.7 keeps comments in utf8mb3, which has no 4-byte character (1300).
	{regexp.MustCompile(`[\x{10000}-\x{10FFFF}]`), ""},
}

// oldestSkipped are the 11.8.8 fixture's pairs no trim gives 10.7.8.
var oldestSkipped = map[string]string{
	"MariaDB vector index": "VECTOR is 11.7's",
}

// oldestExtraPairs are pairs written for this test: the features a release
// after 10.7 changed or added nearby, in the form 10.7.8 takes them, and the
// driver's own round-trip schemas that its other tests run on later releases
// only.
var oldestExtraPairs = []oldestPair{
	{
		name: "oldest character sets and collations",
		old: "CREATE TABLE cs_tbl (id INT PRIMARY KEY, a VARCHAR(10), b TEXT) DEFAULT CHARSET=latin1;\n" +
			"CREATE TABLE cs_mixed (id INT PRIMARY KEY, a VARCHAR(10) CHARACTER SET utf8mb3, b VARCHAR(10) CHARACTER SET ucs2,\n" +
			"  c VARCHAR(10) CHARACTER SET utf16, d VARCHAR(10) CHARACTER SET utf32, e VARCHAR(10) CHARACTER SET ascii, f VARBINARY(10),\n" +
			"  g VARCHAR(10) CHARACTER SET binary, h CHAR(4) COLLATE utf8mb4_unicode_520_ci, i VARCHAR(10) COLLATE utf8mb4_nopad_bin,\n" +
			"  j ENUM('x', 'y') CHARACTER SET latin1, k SET('p', 'q') COLLATE utf8mb4_bin) DEFAULT CHARSET=utf8mb4;\n" +
			"CREATE TABLE cs_gone (id INT PRIMARY KEY, a VARCHAR(10)) DEFAULT CHARSET=utf8mb3;\n" +
			"CREATE FUNCTION f_cs(p VARCHAR(10) CHARSET latin1) RETURNS VARCHAR(10) CHARSET utf8mb3 DETERMINISTIC RETURN p;\n" +
			"CREATE VIEW v_cs AS SELECT CONCAT(a, _latin1'x') AS c FROM cs_tbl;",
		new: "CREATE TABLE cs_tbl (id INT PRIMARY KEY, a VARCHAR(10), b TEXT, c VARCHAR(5) CHARACTER SET latin1) DEFAULT CHARSET=utf8mb4;\n" +
			"CREATE TABLE cs_mixed (id INT PRIMARY KEY, a VARCHAR(20) CHARACTER SET utf8mb4, b VARCHAR(10) CHARACTER SET utf16,\n" +
			"  c VARCHAR(10) CHARACTER SET utf16 COLLATE utf16_bin, d VARCHAR(10) CHARACTER SET utf32, e VARCHAR(10) CHARACTER SET latin1,\n" +
			"  f VARBINARY(20), g VARCHAR(10) CHARACTER SET binary, h CHAR(4) COLLATE utf8mb4_unicode_ci, i VARCHAR(10),\n" +
			"  j ENUM('x', 'y', 'z') CHARACTER SET latin1, k SET('p', 'q') COLLATE utf8mb4_bin) DEFAULT CHARSET=utf8mb3;\n" +
			"CREATE TABLE cs_new (id INT PRIMARY KEY, a VARCHAR(10), b VARCHAR(10) CHARACTER SET ucs2) DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;\n" +
			"CREATE FUNCTION f_cs(p VARCHAR(10) CHARSET utf8mb4) RETURNS VARCHAR(20) CHARSET utf8mb4 COLLATE utf8mb4_bin DETERMINISTIC RETURN p;\n" +
			"CREATE VIEW v_cs AS SELECT CONCAT(a, _utf8mb4'x') AS c FROM cs_tbl;",
	},
	{
		name: "oldest uuid and inet6",
		old:  "CREATE TABLE hosts (id UUID PRIMARY KEY, addr INET6);",
		new:  "CREATE TABLE hosts (id UUID PRIMARY KEY DEFAULT uuid(), addr INET6 NOT NULL, other UUID, UNIQUE KEY uk_addr (addr));",
	},
	{
		name: "oldest key forms, compressed columns and timestamps",
		old: "CREATE TABLE keys_t (id INT PRIMARY KEY, a INT, b VARCHAR(100), c BLOB, d TEXT, g POINT NOT NULL,\n" +
			"  KEY kd (a DESC, b), KEY ki (a) IGNORED, UNIQUE KEY ku (c), KEY kp (b(10)), FULLTEXT KEY kf (d), SPATIAL KEY ks (g));\n" +
			"CREATE TABLE comp (id INT PRIMARY KEY, a TEXT COMPRESSED, b VARCHAR(100) COMPRESSED);\n" +
			"CREATE TABLE ts (id INT PRIMARY KEY, t1 TIMESTAMP, t2 TIMESTAMP, t3 TIMESTAMP NULL,\n" +
			"  d DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3));",
		new: "CREATE TABLE keys_t (id INT PRIMARY KEY, a INT, b VARCHAR(100), c BLOB, d TEXT, g POINT NOT NULL, e INT,\n" +
			"  KEY kd (b, a DESC), KEY ki (a), UNIQUE KEY ku (c, d), KEY kp (b(20)) IGNORED, KEY ke (e DESC), SPATIAL KEY ks (g));\n" +
			"CREATE TABLE comp (id INT PRIMARY KEY, a MEDIUMTEXT COMPRESSED, b VARCHAR(200) COMPRESSED, c BLOB COMPRESSED);\n" +
			"CREATE TABLE ts (id INT PRIMARY KEY, t1 TIMESTAMP, t2 TIMESTAMP, t3 TIMESTAMP NULL, t4 TIMESTAMP,\n" +
			"  d DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3));",
	},
	{
		name: "oldest system versioning and periods",
		old: "CREATE TABLE sv (id INT PRIMARY KEY, a INT, b INT);\n" +
			"CREATE TABLE stay (id INT NOT NULL, ds DATE NOT NULL, de DATE NOT NULL, v INT, CONSTRAINT own CHECK (ds < de));\n" +
			"CREATE TABLE hist (id INT) WITH SYSTEM VERSIONING;\n" +
			"CREATE TABLE lim (id INT NOT NULL) WITH SYSTEM VERSIONING PARTITION BY SYSTEM_TIME LIMIT 10;",
		new: "CREATE TABLE sv (id INT, a INT INVISIBLE WITHOUT SYSTEM VERSIONING, b INT,\n" +
			"  rs TIMESTAMP(6) GENERATED ALWAYS AS ROW START, re TIMESTAMP(6) GENERATED ALWAYS AS ROW END,\n" +
			"  PERIOD FOR SYSTEM_TIME (rs, re), PRIMARY KEY (id)) WITH SYSTEM VERSIONING;\n" +
			"CREATE TABLE stay (id INT, ds DATE, de DATE, v INT, CONSTRAINT own CHECK (ds < de), PERIOD FOR app (ds, de),\n" +
			"  PRIMARY KEY (id, app WITHOUT OVERLAPS), UNIQUE KEY uk (v, app WITHOUT OVERLAPS), UNIQUE KEY plain (v, de, ds));\n" +
			"CREATE TABLE hist (id INT) WITH SYSTEM VERSIONING PARTITION BY SYSTEM_TIME INTERVAL 1 MONTH STARTS '2024-01-01 00:00:00' PARTITIONS 3;\n" +
			"CREATE TABLE lim (id INT NOT NULL) WITH SYSTEM VERSIONING PARTITION BY SYSTEM_TIME LIMIT 100\n" +
			"  SUBPARTITION BY KEY (id) SUBPARTITIONS 2 (PARTITION ph HISTORY, PARTITION pc CURRENT);",
	},
	{name: "oldest trigger order, reversed", old: triggerOrderFrom, new: triggerOrderTargets["reversed"], chunked: true},
	{name: "oldest trigger order, added, changed and dropped", old: triggerOrderFrom, new: triggerOrderTargets["added-changed-dropped"], chunked: true},
	{
		// TestPackagesMigrate's, without the package written outside sql_mode
		// ORACLE, which is 11.4's.
		name: "oldest Oracle-mode packages",
		old: "SET sql_mode = ORACLE;\n\n" +
			"CREATE FUNCTION fo(a INT) RETURN INT AS BEGIN RETURN a; END;\n\n" +
			"CREATE PACKAGE pkg AS\n  FUNCTION f1(a INT) RETURN INT;\nEND;\n\n" +
			"CREATE PACKAGE BODY pkg AS\n  FUNCTION f1(a INT) RETURN INT AS BEGIN RETURN a; END;\nEND;\n\n" +
			"CREATE PACKAGE gone AS\n  PROCEDURE p;\nEND;\n\n" +
			"SET sql_mode = DEFAULT;",
		new: "SET sql_mode = ORACLE;\n\n" +
			"CREATE FUNCTION fo(a INT) RETURN INT AS BEGIN RETURN a + 1; END;\n\n" +
			"CREATE PROCEDURE po(a INT) AS n INT := a; BEGIN n := n + 1; END;\n\n" +
			"CREATE PACKAGE pkg AS\n  FUNCTION f1(a INT) RETURN INT;\n  PROCEDURE p1;\nEND;\n\n" +
			"CREATE PACKAGE BODY pkg AS\n  cnt INT := 0;\n  FUNCTION f1(a INT) RETURN INT AS BEGIN RETURN a + cnt; END;\n" +
			"  PROCEDURE p1 AS BEGIN cnt := cnt + 1; END;\nEND;\n\n" +
			"SET sql_mode = DEFAULT;",
		chunked: true,
	},
	{name: "oldest Oracle-mode triggers and events", old: oracleProgramsFrom, new: oracleProgramsTo, chunked: true},
}

// oldestPairs is the corpus of schema pairs: every pair of the catalog's
// 10.7.8 fixture, the pairs its 11.8.8 fixture adds, trimmed by oldestTrims,
// and oldestExtraPairs.
func oldestPairs(t *testing.T) []oldestPair {
	t.Helper()
	var pairs []oldestPair
	seen := map[string]bool{}
	for _, c := range readOldestCases(t, "10.7.8") {
		pairs = append(pairs, oldestPair{name: c.Description, old: c.OldSchema, new: c.NewSchema})
		seen[c.Description] = true
	}
	skipped := map[string]bool{}
	for _, c := range readOldestCases(t, "11.8.8") {
		if seen[c.Description] {
			continue
		}
		if _, ok := oldestSkipped[c.Description]; ok {
			skipped[c.Description] = true
			continue
		}
		trim := func(s string) string {
			for _, tr := range oldestTrims {
				s = tr.re.ReplaceAllString(s, tr.with)
			}
			return s
		}
		pairs = append(pairs, oldestPair{name: c.Description, old: trim(c.OldSchema), new: trim(c.NewSchema)})
	}
	for name := range oldestSkipped {
		if !skipped[name] {
			t.Errorf("oldestSkipped names %q, which the 11.8.8 fixture adds no longer: remove the entry", name)
		}
	}
	return append(pairs, oldestExtraPairs...)
}

// oldestSchema is a schema of the corpus.
type oldestSchema struct {
	name, text string
	chunked    bool
}

// oldestSchemas is every schema the definitions are written for: this
// driver's sync corpus and each side of every pair, once each.
func oldestSchemas(t *testing.T) []oldestSchema {
	t.Helper()
	corpus, err := os.ReadFile(filepath.Join("testdata", "corpus.sql"))
	if err != nil {
		t.Fatal(err)
	}
	schemas := []oldestSchema{{"corpus", string(corpus), true}}
	seen := map[string]bool{string(corpus): true}
	for _, p := range oldestPairs(t) {
		for _, side := range []struct{ name, text string }{{"old", p.old}, {"new", p.new}} {
			if strings.TrimSpace(side.text) == "" || seen[side.text] {
				continue
			}
			seen[side.text] = true
			schemas = append(schemas, oldestSchema{p.name + "/" + side.name, side.text, p.chunked})
		}
	}
	return schemas
}

// oldestServer is the database a test works in on 10.7.8.
type oldestServer struct {
	t    *testing.T
	d    *Driver
	name string
}

// oldestRole is the server these tests run on.
const oldestRole = testcontainer.MariaDB107

func openOldest(t *testing.T, name string) *oldestServer {
	t.Helper()
	return &oldestServer{t: t, d: openTestDriver(t, oldestRole, name), name: name}
}

// reset empties the database.
func (s *oldestServer) reset() {
	s.t.Helper()
	for _, stmt := range []string{"DROP DATABASE " + quoteBacktick(s.name), "CREATE DATABASE " + quoteBacktick(s.name), "USE " + quoteBacktick(s.name)} {
		if _, err := s.d.db.ExecContext(context.Background(), stmt); err != nil {
			s.t.Fatalf("%s: %v", stmt, err)
		}
	}
}

// create runs a schema of the corpus with foreign key checks off, which must
// all run: a statement that fails runs again after the rest, as long as a
// pass runs one.
func (s *oldestServer) create(schema string, chunked bool) {
	s.t.Helper()
	var statements []string
	if chunked {
		for _, chunk := range strings.Split(schema, "\n\n") {
			if stmt := strings.TrimSpace(chunk); stmt != "" {
				statements = append(statements, stmt)
			}
		}
	} else {
		for _, c := range splitCommands(schema) {
			statements = append(statements, c.Text)
		}
	}
	if refused := s.run(append([]string{"SET foreign_key_checks = 0"}, statements...), true); len(refused) > 0 {
		s.t.Fatalf("10.7.8 refuses the corpus:%s", formatOldestRefusals(refused))
	}
}

// oldestRefusal is a statement 10.7.8 refused, with its answer.
type oldestRefusal struct {
	statement string
	errno     uint16
	message   string
}

// key is the refusal as oldestGaps lists it: the error number and the
// statement's first 120 bytes, from its first line that is not a comment,
// with its white space collapsed.
func (r oldestRefusal) key() string {
	lines := strings.Split(r.statement, "\n")
	for len(lines) > 1 && (strings.HasPrefix(strings.TrimSpace(lines[0]), "--") || strings.TrimSpace(lines[0]) == "") {
		lines = lines[1:]
	}
	text := strings.Join(strings.Fields(strings.Join(lines, " ")), " ")
	if len(text) > 120 {
		text = text[:120]
	}
	return fmt.Sprintf("%d %s", r.errno, text)
}

// apply runs text as Execute splits it, statement by statement, and returns
// each statement the server refused. A set runs after foreign key checks are
// turned off, in whatever order the server takes its statements.
func (s *oldestServer) apply(text string, set bool) []oldestRefusal {
	s.t.Helper()
	var statements []string
	if set {
		statements = append(statements, "SET foreign_key_checks = 0")
	}
	for _, c := range splitCommands(text) {
		statements = append(statements, c.Text)
	}
	return s.run(statements, set)
}

// run runs statements on a connection of their own, at session defaults with
// the database selected, and returns each statement the server refused.
// unordered runs the refused statements again while one more of them runs.
func (s *oldestServer) run(statements []string, unordered bool) []oldestRefusal {
	s.t.Helper()
	db := testcontainer.OpenWith(s.t, testcontainer.Options{Role: oldestRole, Database: s.name, MultiStatements: true})
	defer db.Close()
	for {
		var refused []oldestRefusal
		var again []string
		for _, statement := range statements {
			_, err := db.ExecContext(context.Background(), statement)
			if err == nil {
				continue
			}
			var my *gomysql.MySQLError
			if !errors.As(err, &my) {
				s.t.Fatalf("%s: %v", statement, err)
			}
			refused = append(refused, oldestRefusal{statement: strings.TrimSpace(statement), errno: my.Number, message: my.Message})
			again = append(again, statement)
		}
		if !unordered || len(again) == 0 || len(again) == len(statements) {
			return refused
		}
		statements = again
	}
}

// version is the server's version as this driver records it, which Bytebase
// passes to a migration as its EngineVersion.
func (s *oldestServer) version() string {
	s.t.Helper()
	var raw string
	if err := s.d.db.QueryRowContext(context.Background(), "SELECT VERSION()").Scan(&raw); err != nil {
		s.t.Fatal(err)
	}
	version, _, err := parseVersion(raw)
	if err != nil {
		s.t.Fatal(err)
	}
	return version
}

func (s *oldestServer) sync() *metadatapb.DatabaseSchemaMetadata {
	s.t.Helper()
	m, err := s.d.SyncDatabase(context.Background())
	if err != nil {
		s.t.Fatal(err)
	}
	return m
}

func formatOldestRefusals(refused []oldestRefusal) string {
	var b strings.Builder
	for _, r := range refused {
		fmt.Fprintf(&b, "\n  [%d] %s\n    %s", r.errno, r.message, r.statement)
	}
	return b.String()
}

// oldestForm is a form omni writes a synced database in, as text a server
// runs in an empty database.
type oldestForm struct {
	name string
	// set marks a form whose statements are a set, which runs with foreign
	// key checks off in whatever order the server takes them, as the files
	// of an SDL or the objects a user copies one by one.
	set bool
	// view returns the snapshot as far as the form writes it.
	view   func(*metadatapb.DatabaseSchemaMetadata) *metadatapb.DatabaseSchemaMetadata
	render func(in oldestInput) (string, error)
}

// oldestInput is what a form is written from: the snapshot of the schema
// as the server created it, the snapshot of the emptied database, and the
// schema's text.
type oldestInput struct {
	source, empty *metadatapb.DatabaseSchemaMetadata
	text          string
}

// oldestVersions are the releases a migration is asked for: version, the
// release as this driver records it, and an unknown one.
func oldestVersions(version string) []struct{ name, version string } {
	return []struct{ name, version string }{{version, version}, {"unknown", ""}}
}

// oldestMigration writes the migration from a synced snapshot to a target:
// to's snapshot ("metadata_migration"), or, as Bytebase's DiffSchema does
// for a target given as text, the metadata ExtractMetadata reads from to's
// text ("text_migration").
func oldestMigration(kind string, from *metadatapb.DatabaseSchemaMetadata, to oldestInput, version string) (string, error) {
	ctx := context.Background()
	target := to.source
	if kind == "text_migration" {
		var err error
		if target, err = mariadbanalysis.Engine.ExtractMetadata(ctx, to.text); err != nil {
			return "", err
		}
	}
	return mariadbanalysis.Engine.MetadataMigration(ctx, analysis.MetadataMigrationRequest{
		From:          &analysis.Database{Metadata: from},
		To:            &analysis.Database{Metadata: target},
		EngineVersion: version,
	})
}

// oldestMigrationKinds are the ways oldestMigration reads its target.
var oldestMigrationKinds = []string{"metadata_migration", "text_migration"}

// oldestForms are the forms of a database: the dump Driver.Dump writes, the
// SDL, each object's definition, and the migrations from an empty database
// asked for each of oldestVersions. The database definition
// Definitions().Database writes without SDLFormat is the dump without its
// header, so the dump stands for it.
func oldestForms(version string) []oldestForm {
	definitions := mariadbanalysis.Engine.Definitions()
	forms := []oldestForm{
		{name: "dump", render: func(in oldestInput) (string, error) {
			var b strings.Builder
			err := (&Driver{}).Dump(context.Background(), &b, in.source)
			return b.String(), err
		}},
		{name: "sdl", set: true, render: func(in oldestInput) (string, error) {
			return definitions.Database(in.source, analysis.DefinitionOptions{SDLFormat: true})
		}},
		{name: "objects", set: true, view: withoutTriggersEventsAndPackages, render: func(in oldestInput) (string, error) {
			return eachObjectDefinition(definitions, in.source)
		}},
	}
	for _, kind := range oldestMigrationKinds {
		for _, v := range oldestVersions(version) {
			forms = append(forms, oldestForm{name: kind + "_" + v.name, render: func(in oldestInput) (string, error) {
				return oldestMigration(kind, in.empty, in, v.version)
			}})
		}
	}
	return forms
}

// eachObjectDefinition writes every sequence, table, function, procedure and
// view of the snapshot with its own writer: what a user copies object by
// object. It writes no trigger, event or package, which have no writer of
// their own.
func eachObjectDefinition(definitions analysis.Definitions, m *metadatapb.DatabaseSchemaMetadata) (string, error) {
	var b strings.Builder
	write := func(text string, err error) error {
		b.WriteString(text)
		b.WriteString("\n")
		return err
	}
	for _, s := range m.GetSchemas() {
		for _, seq := range s.GetSequences() {
			if err := write(definitions.Sequence(s.GetName(), seq)); err != nil {
				return "", err
			}
		}
		for _, table := range s.GetTables() {
			if err := write(definitions.Table(s.GetName(), table, nil)); err != nil {
				return "", err
			}
		}
		for _, f := range s.GetFunctions() {
			if err := write(definitions.Function(s.GetName(), f)); err != nil {
				return "", err
			}
		}
		for _, p := range s.GetProcedures() {
			if err := write(definitions.Procedure(s.GetName(), p)); err != nil {
				return "", err
			}
		}
		for _, v := range s.GetViews() {
			if err := write(definitions.View(s.GetName(), v)); err != nil {
				return "", err
			}
		}
	}
	return b.String(), nil
}

// withoutTriggersEventsAndPackages returns m without its triggers, events
// and packages.
func withoutTriggersEventsAndPackages(m *metadatapb.DatabaseSchemaMetadata) *metadatapb.DatabaseSchemaMetadata {
	m = proto.CloneOf(m)
	for _, s := range m.Schemas {
		s.Events, s.Packages = nil, nil
		for _, table := range s.Tables {
			table.Triggers = nil
		}
	}
	return m
}

// differingObjects names each object a and b hold otherwise, as "<kind>
// <name>", and "database" for the database's own attributes. A table's
// statistics do not count.
func differingObjects(a, b *metadatapb.DatabaseSchemaMetadata) []string {
	a, b = proto.CloneOf(a), proto.CloneOf(b)
	for _, m := range []*metadatapb.DatabaseSchemaMetadata{a, b} {
		for _, s := range m.Schemas {
			for _, table := range s.Tables {
				table.RowCount, table.DataSize, table.IndexSize, table.DataFree = 0, 0, 0, 0
			}
		}
	}
	var out []string
	sa, sb := a.Schemas, b.Schemas
	a.Schemas, b.Schemas = nil, nil
	if !proto.Equal(a, b) {
		out = append(out, "database")
	}
	if len(sa) != 1 || len(sb) != 1 {
		if len(sa) != len(sb) {
			out = append(out, "schemas")
		}
		return out
	}
	ra, rb := sa[0].ProtoReflect(), sb[0].ProtoReflect()
	fields := ra.Descriptor().Fields()
	for i := 0; i < fields.Len(); i++ {
		f := fields.Get(i)
		if !f.IsList() || f.Message() == nil {
			if !ra.Get(f).Equal(rb.Get(f)) {
				out = append(out, "schema "+string(f.Name()))
			}
			continue
		}
		byName := func(list protoreflect.List) map[string]proto.Message {
			objects := map[string]proto.Message{}
			for j := 0; j < list.Len(); j++ {
				m := list.Get(j).Message()
				objects[m.Get(m.Descriptor().Fields().ByName("name")).String()] = m.Interface()
			}
			return objects
		}
		oa, ob := byName(ra.Get(f).List()), byName(rb.Get(f).List())
		names := map[string]bool{}
		for name := range oa {
			names[name] = true
		}
		for name := range ob {
			names[name] = true
		}
		kind := strings.TrimSuffix(string(f.Name()), "s")
		for _, name := range slices.Sorted(maps.Keys(names)) {
			if !proto.Equal(oa[name], ob[name]) {
				out = append(out, kind+" "+name)
			}
		}
	}
	return out
}

// oldestOutcome is how a form of a case fares on 10.7.8: omni's error, the
// statements the server refused, and the objects the restored database holds
// otherwise than the server held them.
type oldestOutcome struct {
	omni    string
	refused []oldestRefusal
	differs []string
	diff    string
}

func (o oldestOutcome) failed() bool { return o.omni != "" || len(o.refused) > 0 || len(o.differs) > 0 }

func (o oldestOutcome) refusalKeys() []string {
	var keys []string
	for _, r := range o.refused {
		keys = append(keys, r.key())
	}
	return keys
}

// restore runs text in the emptied database and compares what the server
// then holds with want, as view shows both.
func (s *oldestServer) restore(form oldestForm, text string, want *metadatapb.DatabaseSchemaMetadata) oldestOutcome {
	s.t.Helper()
	s.reset()
	return s.migrate(text, form.set, want, form.view)
}

// migrate runs text in the database as it is and compares what the server
// then holds with want, as view shows both.
func (s *oldestServer) migrate(text string, set bool, want *metadatapb.DatabaseSchemaMetadata, view func(*metadatapb.DatabaseSchemaMetadata) *metadatapb.DatabaseSchemaMetadata) oldestOutcome {
	s.t.Helper()
	o := oldestOutcome{refused: s.apply(text, set)}
	got := s.sync()
	if view != nil {
		want, got = view(want), view(got)
	}
	o.differs = differingObjects(want, got)
	if len(o.differs) > 0 {
		o.diff = restoreDiff(want, got)
	}
	return o
}

// TestOldestReleaseDefinitions runs each form of every schema of the corpus
// in an emptied database on 10.7.8, and requires the server to take every
// statement and to hold, synced again, what it held for the schema.
func TestOldestReleaseDefinitions(t *testing.T) {
	s := openOldest(t, "omni_oldest_definitions")
	version := s.version()
	s.reset()
	empty := s.sync()
	forms := oldestForms(version)
	c := newOldestCheck()
	for _, schema := range oldestSchemas(t) {
		t.Run(schema.name, func(t *testing.T) {
			s.t = t
			s.reset()
			s.create(schema.text, schema.chunked)
			source := s.sync()
			for _, form := range forms {
				text, err := form.render(oldestInput{source: source, empty: empty, text: schema.text})
				o := oldestOutcome{}
				if err != nil {
					o.omni = err.Error()
				} else {
					o = s.restore(form, text, source)
				}
				c.check(t, form.name, schema.name, o, text)
			}
		})
	}
	s.t = t
	c.finish(t, func(key string) bool { return !isMigrationCase(key) })
}

// TestOldestReleaseMigrations runs the metadata migration between both sides
// of every pair of the corpus, in both directions, asked for 10.7.8 and for
// an unknown release, on a database that holds the first side, and requires
// the server to take every statement and to hold, synced again, what it holds
// for the second side.
func TestOldestReleaseMigrations(t *testing.T) {
	s := openOldest(t, "omni_oldest_migrations")
	version := s.version()
	c := newOldestCheck()
	for _, p := range oldestPairs(t) {
		for _, m := range []struct{ name, from, to string }{
			{p.name + "/forward", p.old, p.new},
			{p.name + "/backward", p.new, p.old},
		} {
			t.Run(m.name, func(t *testing.T) {
				s.t = t
				s.reset()
				s.create(m.to, p.chunked)
				target := s.sync()
				s.reset()
				s.create(m.from, p.chunked)
				current := s.sync()
				applied := map[string]oldestOutcome{}
				for _, kind := range oldestMigrationKinds {
					for _, v := range oldestVersions(version) {
						text, err := oldestMigration(kind, current, oldestInput{source: target, text: m.to}, v.version)
						o := oldestOutcome{}
						switch prior, ok := applied[text]; {
						case err != nil:
							o.omni = err.Error()
						case ok:
							// The same text fares as it did before.
							o = prior
						default:
							if len(applied) > 0 {
								s.reset()
								s.create(m.from, p.chunked)
							}
							o = s.migrate(text, false, target, nil)
							applied[text] = o
						}
						c.check(t, kind+"_"+v.name, m.name, o, text)
					}
				}
			})
		}
	}
	s.t = t
	c.finish(t, isMigrationCase)
}

// oldestGap is how a form of a case fails on 10.7.8 today: the statements
// the server refuses, as oldestRefusal.key gives them, and the objects the
// restored database holds otherwise, as differingObjects names them.
type oldestGap struct {
	cause   string
	refused []string
	differs []string
	// omni is the error omni answers instead of writing the form.
	omni string
}

// oldestGapFor looks the gap of a form of a case up: under "<form>/<case>",
// and for a migration, which omni writes the same for every release today,
// under "<kind>/<case>" too.
func oldestGapFor(form, name string) (string, oldestGap, bool) {
	key := form + "/" + name
	if g, ok := oldestGaps[key]; ok {
		return key, g, true
	}
	for _, kind := range oldestMigrationKinds {
		if strings.HasPrefix(form, kind+"_") {
			key = kind + "/" + name
			g, ok := oldestGaps[key]
			return key, g, ok
		}
	}
	return key, oldestGap{}, false
}

// oldestCheck holds a test's outcomes to oldestGaps: the entries it looked
// up, and the cases it ran and saw fail per form.
type oldestCheck struct {
	seen        map[string]bool
	ran, failed map[string]int
}

func newOldestCheck() *oldestCheck {
	return &oldestCheck{seen: map[string]bool{}, ran: map[string]int{}, failed: map[string]int{}}
}

// check holds the outcome of a form of a case to oldestGaps: a failure must
// be listed as it fails, and a listed case must fail as listed.
func (c *oldestCheck) check(t *testing.T, form, name string, o oldestOutcome, text string) {
	t.Helper()
	c.ran[form]++
	if o.failed() {
		c.failed[form]++
	}
	key, g, listed := oldestGapFor(form, name)
	if listed {
		c.seen[key] = true
	}
	switch {
	case o.omni != "" && (!listed || g.omni != o.omni):
		t.Errorf("%s/%s: omni writes nothing: %s\nList it in oldestGaps:\n\t%q: {cause: cause, omni: %q},", form, name, o.omni, form+"/"+name, o.omni)
	case o.omni != "":
	case !o.failed() && listed:
		t.Errorf("oldestGaps lists %s (%s), but 10.7.8 takes it and restores the schema: remove the entry", key, g.cause)
	case o.failed() && !listed:
		t.Errorf("%s/%s fails on 10.7.8:%s\n  differs: %q\n%s\n--- output\n%s\nList it in oldestGaps:\n%s", form, name, formatOldestRefusals(o.refused), o.differs, o.diff, text, formatOldestGap(form+"/"+name, o))
	case o.failed() && (!slices.Equal(g.refused, o.refusalKeys()) || !slices.Equal(g.differs, o.differs)):
		t.Errorf("%s/%s fails on 10.7.8 otherwise than oldestGaps lists it (%s):%s\n  differs: %q\n%s\n--- output\n%s\nThe entry is now:\n%s", form, name, g.cause, formatOldestRefusals(o.refused), o.differs, o.diff, text, formatOldestGap(key, o))
	}
}

func formatOldestGap(key string, o oldestOutcome) string {
	var b strings.Builder
	fmt.Fprintf(&b, "\t%q: {cause, []string{", key)
	for i, r := range o.refusalKeys() {
		if i > 0 {
			b.WriteString(", ")
		}
		fmt.Fprintf(&b, "%q", r)
	}
	b.WriteString("}, []string{")
	for i, d := range o.differs {
		if i > 0 {
			b.WriteString(", ")
		}
		fmt.Fprintf(&b, "%q", d)
	}
	b.WriteString("}},")
	return b.String()
}

// isMigrationCase reports whether a key of oldestGaps names a case of
// TestOldestReleaseMigrations, a pair in one direction.
func isMigrationCase(key string) bool {
	return strings.HasSuffix(key, "/forward") || strings.HasSuffix(key, "/backward")
}

// finish fails each entry of oldestGaps that is ours and that no case looked
// up, and logs the tally the audit reports.
func (c *oldestCheck) finish(t *testing.T, ours func(key string) bool) {
	t.Helper()
	for _, key := range slices.Sorted(maps.Keys(oldestGaps)) {
		if ours(key) && !c.seen[key] {
			t.Errorf("oldestGaps lists %s, which no case of %s looks up: remove the entry", key, t.Name())
		}
	}
	for _, form := range slices.Sorted(maps.Keys(c.ran)) {
		t.Logf("%s: %d cases, %d fail on 10.7.8", form, c.ran[form], c.failed[form])
	}
}
