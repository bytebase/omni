package catalog_test

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	omnianalysis "github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/cockroachdb/analysis"
	"github.com/bytebase/omni/cockroachdb/catalog"
	"github.com/bytebase/omni/cockroachdb/driver"
	"github.com/bytebase/omni/cockroachdb/internal/testcontainer"
	"github.com/bytebase/omni/metadata"
)

// TestOutputOnOldestRelease runs every form omni writes a CockroachDB
// database in on 24.1.0, the oldest release Bytebase supports, and holds
// each to what that release does: it must take every statement, and the
// database it leaves must sync as the one the corpus creates there directly.
//
// The corpus is TestDefinitionFidelity's and TestMigrationFidelity's cases.
// Each is created and synced on 24.1 (v241Refuses lists the statements 24.1
// takes none of) and on the pinned 25.2, and every form is written from both
// snapshots: from 24.1's, as Bytebase writes a database's own output, and
// from 25.2's, since a definition does not know the release it runs on and a
// migration's target may come from a newer server than its source. The
// forms are the database definition, its SDL and multi-file SDL, every
// schema's and every object's definition, and the metadata and SDL
// migrations from an empty database and between a migration case's source
// and target, asked for 24.1 and for an unknown release.
//
// v241Gaps lists every refusal and every difference it finds. It is the
// audit's result, not a way to pass: a gap that is not listed fails, and so
// does a listed one that no longer holds.
func TestOutputOnOldestRelease(t *testing.T) {
	ctx := context.Background()
	version := testcontainer.ServerVersion(t, testcontainer.V241)
	admin := testcontainer.OpenRole(t, testcontainer.V241)
	check := newGapCheck(t)
	refusesSeen := map[string]bool{}

	// The definitions of each fidelity case, written from either snapshot.
	t.Run("definitions", func(t *testing.T) {
		for _, tc := range fidelityCases() {
			t.Run(tc.name, func(t *testing.T) {
				base := databaseName(tc.name)
				newest := createAndSync(t, testcontainer.Default, base, tc.sql, refusesSeen)
				native := createAndSync(t, testcontainer.V241, base, tc.sql, refusesSeen)
				for _, snapshot := range []struct {
					label string
					meta  *metadata.DatabaseSchemaMetadata
				}{{"v24.1", native}, {"v25.2", newest}} {
					t.Run(snapshot.label, func(t *testing.T) {
						texts := map[string]string{}
						for _, form := range definitionForms(version) {
							t.Run(form.name, func(t *testing.T) {
								text, err := form.render(snapshot.meta)
								texts[form.name] = text
								if err == nil && form.sameAs != "" && text == texts[form.sameAs] {
									t.Logf("writes what %s writes, which is judged there", form.sameAs)
									return
								}
								if err != nil {
									check.judge(t, nil, nil, nil, err)
									return
								}
								name := base + "_" + databaseName(snapshot.label+"_"+form.name)
								if form.inPlace {
									// The form keeps the names the snapshot stores,
									// which a view qualifies with its database, so it
									// runs in an empty database of the snapshot's name.
									name = snapshot.meta.Name
									for _, stmt := range []string{"DROP DATABASE IF EXISTS " + quoteIdent(name) + " CASCADE", "CREATE DATABASE " + quoteIdent(name)} {
										if _, err := admin.ExecContext(ctx, stmt); err != nil {
											t.Fatalf("%s: %v", stmt, err)
										}
									}
								}
								db := testcontainer.OpenDatabase(t, testcontainer.V241, name)
								if form.declarative {
									if _, err := db.ExecContext(ctx, "SET experimental_enable_unique_without_index_constraints = true"); err != nil {
										t.Fatal(err)
									}
								}
								refused := applyOutput(t, db, text, form.unordered)
								restored := syncCase(t, db, name)
								check.judge(t, refused, native, restored, nil)
							})
						}
					})
				}
			})
		}
	})

	// The migrations of each migration case, to a target synced on either
	// release or given as SDL text.
	t.Run("migrations", func(t *testing.T) {
		for _, tc := range migrationCases() {
			t.Run(tc.name, func(t *testing.T) {
				base := databaseName(tc.name)
				target := createAndSync(t, testcontainer.V241, base+"_target", tc.target, refusesSeen)
				newestTarget := createAndSync(t, testcontainer.Default, base+"_target", tc.target, refusesSeen)
				source := createAndSync(t, testcontainer.V241, base+"_source", tc.source, refusesSeen)
				sourceSDL := sdlOf(t, source)
				sourceScript := v241Takes(tc.source)
				migrations := []struct {
					label string
					forms []migrationForm
				}{
					{"to-v24.1", migrationForms(ctx, version, source, sourceSDL, target, sdlOf(t, target))},
					{"to-v25.2", migrationForms(ctx, version, source, sourceSDL, newestTarget, sdlOf(t, newestTarget))},
					{"to-sdl-text", migrationForms(ctx, version, source, sourceSDL, nil, v241Takes(tc.target))},
				}
				for _, m := range migrations {
					t.Run(m.label, func(t *testing.T) {
						texts := map[string]string{}
						for _, form := range m.forms {
							t.Run(form.name, func(t *testing.T) {
								text, err := form.render()
								texts[form.name] = text
								if err == nil && form.sameAs != "" && text == texts[form.sameAs] {
									t.Logf("writes what %s writes, which is judged there", form.sameAs)
									return
								}
								if err != nil {
									check.judge(t, nil, nil, nil, err)
									return
								}
								name := base + "_" + databaseName(m.label+"_"+form.name)
								db := testcontainer.OpenDatabase(t, testcontainer.V241, name)
								execScript(t, db, sourceScript)
								refused := applyOutput(t, db, text, false)
								migrated := syncCase(t, db, name)
								check.judge(t, refused, target, migrated, nil)
							})
						}
					})
				}
			})
		}
	})

	if partialRun() {
		return
	}
	for _, r := range v241Refuses {
		if !refusesSeen[r.statement] {
			t.Errorf("v241Refuses lists %q, but 24.1 took every statement it names: remove the entry", r.statement)
		}
	}
	check.done(t)
}

// definitionForm is one form omni writes a synced database in.
type definitionForm struct {
	name string
	// unordered marks a form whose statements are a set, which the server
	// runs in whatever order it takes them: SDL and per-object definitions.
	unordered bool
	// declarative marks SDL text, which Bytebase reads rather than runs, so it
	// states none of the session settings its statements need.
	declarative bool
	// inPlace marks a form that keeps the database names a view stores.
	inPlace bool
	// sameAs names the form whose text, when this form writes the same, is
	// judged in its place: a migration asked for an unknown release that
	// writes what one asked for 24.1 does.
	sameAs string
	render func(*metadata.DatabaseSchemaMetadata) (string, error)
}

func definitionForms(version string) []definitionForm {
	ctx := context.Background()
	definitions := catalog.Engine.Definitions()
	forms := []definitionForm{
		{name: "database", render: func(m *metadata.DatabaseSchemaMetadata) (string, error) {
			return definitions.Database(m, omnianalysis.DefinitionOptions{})
		}},
		{name: "sdl", unordered: true, declarative: true, render: func(m *metadata.DatabaseSchemaMetadata) (string, error) {
			return definitions.Database(m, omnianalysis.DefinitionOptions{SDLFormat: true})
		}},
		{name: "multi_file", unordered: true, declarative: true, render: func(m *metadata.DatabaseSchemaMetadata) (string, error) {
			files, err := definitions.MultiFile(m)
			var b strings.Builder
			for _, file := range files {
				b.WriteString(file.Text)
				b.WriteString("\n")
			}
			return b.String(), err
		}},
		{name: "schemas", unordered: true, inPlace: true, render: func(m *metadata.DatabaseSchemaMetadata) (string, error) {
			var b strings.Builder
			for _, schema := range m.Schemas {
				text, err := definitions.Schema(schema)
				if err != nil {
					return "", err
				}
				b.WriteString(text)
			}
			return b.String(), nil
		}},
		{name: "objects", unordered: true, inPlace: true, render: objectDefinitions},
	}
	for _, v := range []struct{ name, version, sameAs string }{
		{"24.1", version, ""},
		{"unknown", "", "24.1"},
	} {
		sameAs := func(kind string) string {
			if v.sameAs == "" {
				return ""
			}
			return kind + "_" + v.sameAs
		}
		forms = append(forms,
			definitionForm{name: "metadata_migration_" + v.name, sameAs: sameAs("metadata_migration"), render: func(m *metadata.DatabaseSchemaMetadata) (string, error) {
				return catalog.Engine.MetadataMigration(ctx, omnianalysis.MetadataMigrationRequest{
					To:            &omnianalysis.Database{Metadata: m},
					EngineVersion: v.version,
				})
			}},
			definitionForm{name: "sdl_migration_" + v.name, sameAs: sameAs("sdl_migration"), render: func(m *metadata.DatabaseSchemaMetadata) (string, error) {
				target, err := catalog.DatabaseDefinition(m, catalog.DefinitionOptions{SDLFormat: true})
				if err != nil {
					return "", err
				}
				return catalog.Engine.SDLMigration(ctx, omnianalysis.SDLMigrationRequest{Target: target, EngineVersion: v.version})
			}},
		)
	}
	return forms
}

// objectDefinitions writes every sequence, table, view, materialized view
// and routine of m by its own definition. omni writes no type and no schema
// alone but in its schema's definition, so the schemas, their comments and
// the types come first, as the database definition writes them.
func objectDefinitions(m *metadata.DatabaseSchemaMetadata) (string, error) {
	definitions := catalog.Engine.Definitions()
	database, err := definitions.Database(m, omnianalysis.DefinitionOptions{})
	if err != nil {
		return "", err
	}
	var b strings.Builder
	for _, stmt := range analysis.Split(database) {
		if prelude.MatchString(stmt) {
			b.WriteString(stmt)
			b.WriteString("\n")
		}
	}
	write := func(text string, err error) error {
		b.WriteString(text)
		return err
	}
	for _, schema := range m.Schemas {
		identities := map[string]bool{}
		for _, table := range schema.Tables {
			for _, column := range table.Columns {
				if column.IdentityGeneration != metadata.ColumnMetadata_IDENTITY_GENERATION_UNSPECIFIED {
					identities[table.Name+"."+column.Name] = true
				}
			}
		}
		for _, sequence := range schema.Sequences {
			if identities[sequence.OwnerTable+"."+sequence.OwnerColumn] {
				continue
			}
			if err := write(definitions.Sequence(schema.Name, sequence)); err != nil {
				return "", err
			}
		}
		for _, table := range schema.Tables {
			if err := write(definitions.Table(schema.Name, table, schema.Sequences)); err != nil {
				return "", err
			}
		}
		for _, view := range schema.Views {
			if err := write(definitions.View(schema.Name, view)); err != nil {
				return "", err
			}
		}
		for _, view := range schema.MaterializedViews {
			if err := write(definitions.MaterializedView(schema.Name, view)); err != nil {
				return "", err
			}
		}
		for _, function := range schema.Functions {
			if err := write(definitions.Function(schema.Name, function)); err != nil {
				return "", err
			}
		}
	}
	return b.String(), nil
}

// prelude matches the statements of a database definition that create a
// schema or a type, or comment on one.
var prelude = regexp.MustCompile(`^(?:CREATE SCHEMA|COMMENT ON SCHEMA|ALTER SCHEMA|CREATE TYPE|COMMENT ON TYPE|CREATE EXTENSION) `)

// migrationForm is one migration from a case's source to its target.
type migrationForm struct {
	name   string
	sameAs string
	render func() (string, error)
}

// migrationForms are the metadata migration from source to target and the
// SDL migration from source's SDL to targetSDL, each asked for version and
// for an unknown release. A nil target has no metadata migration.
func migrationForms(ctx context.Context, version string, source *metadata.DatabaseSchemaMetadata, sourceSDL string, target *metadata.DatabaseSchemaMetadata, targetSDL string) []migrationForm {
	var forms []migrationForm
	for _, v := range []struct{ name, version, sameAs string }{
		{"24.1", version, ""},
		{"unknown", "", "24.1"},
	} {
		sameAs := func(kind string) string {
			if v.sameAs == "" {
				return ""
			}
			return kind + "_" + v.sameAs
		}
		if target != nil {
			forms = append(forms, migrationForm{name: "metadata_migration_" + v.name, sameAs: sameAs("metadata_migration"), render: func() (string, error) {
				return catalog.Engine.MetadataMigration(ctx, omnianalysis.MetadataMigrationRequest{
					From:          &omnianalysis.Database{Metadata: source},
					To:            &omnianalysis.Database{Metadata: target},
					EngineVersion: v.version,
				})
			}})
		}
		forms = append(forms, migrationForm{name: "sdl_migration_" + v.name, sameAs: sameAs("sdl_migration"), render: func() (string, error) {
			return catalog.Engine.SDLMigration(ctx, omnianalysis.SDLMigrationRequest{
				Source:        sourceSDL,
				Target:        targetSDL,
				Current:       &omnianalysis.Database{Metadata: source},
				EngineVersion: v.version,
			})
		}})
	}
	return forms
}

func sdlOf(t *testing.T, m *metadata.DatabaseSchemaMetadata) string {
	t.Helper()
	text, err := catalog.DatabaseDefinition(m, catalog.DefinitionOptions{SDLFormat: true})
	if err != nil {
		t.Fatal(err)
	}
	return text
}

// databaseName is a database name made of label.
func databaseName(label string) string {
	return strings.NewReplacer("-", "_", ".", "_").Replace(label)
}

func quoteIdent(name string) string { return `"` + strings.ReplaceAll(name, `"`, `""`) + `"` }

// createAndSync creates script in an empty database name on the server of
// role and syncs it. 25.2 must take every statement; 24.1 every one but those
// v241Refuses lists, each with the code it records.
func createAndSync(t *testing.T, role, name, script string, refusesSeen map[string]bool) *metadata.DatabaseSchemaMetadata {
	t.Helper()
	db := testcontainer.OpenDatabase(t, role, name)
	for _, stmt := range analysis.Split(script) {
		if strings.TrimSpace(stmt) == "" {
			continue
		}
		_, err := db.ExecContext(context.Background(), stmt)
		refusal, listed := v241Refusal(stmt)
		switch {
		case role != testcontainer.V241 && err != nil:
			t.Fatalf("%s refuses %s: %v", role, stmt, err)
		case role != testcontainer.V241:
		case listed && err == nil:
			t.Errorf("24.1 takes %s, which v241Refuses lists: remove the entry", stmt)
		case listed:
			var pgErr *pgconn.PgError
			if !errors.As(err, &pgErr) || pgErr.Code != refusal.code {
				t.Errorf("24.1 refuses %s with %v, but v241Refuses records %s", stmt, err, refusal.code)
			}
			refusesSeen[refusal.statement] = true
		case err != nil:
			t.Fatalf("24.1 refuses %s: %v; list it in v241Refuses if the release has no such fact", stmt, err)
		}
	}
	return syncCase(t, db, name)
}

// v241Takes is script without the statements v241Refuses lists.
func v241Takes(script string) string {
	var b strings.Builder
	for _, stmt := range analysis.Split(script) {
		if _, listed := v241Refusal(stmt); strings.TrimSpace(stmt) != "" && !listed {
			b.WriteString(stmt)
			b.WriteString("\n")
		}
	}
	return b.String()
}

// corpusRefusal is a statement of the corpus 24.1 refuses: a fact the
// release cannot hold, or one it holds only with an enterprise license.
type corpusRefusal struct {
	statement string // the statement's start
	code      string
	why       string
}

// v241Refuses lists the corpus statements 24.1.0 refuses. The corpus on 24.1
// holds the rest; the same case on 25.2 holds them too, so the forms written
// from 25.2's snapshot state facts 24.1 cannot hold, and v241Gaps lists those.
var v241Refuses = []corpusRefusal{
	{"COMMENT ON TYPE ", "42601", "24.1's grammar has no COMMENT ON TYPE"},
	{"CREATE FUNCTION fid_routines.touch() RETURNS INT8 LANGUAGE PLPGSQL", "XXC02", "PL/pgSQL needs an enterprise license on 24.1.0"},
	{"CREATE FUNCTION fid_v.touch() RETURNS INT8 LANGUAGE PLPGSQL", "XXC02", "PL/pgSQL needs an enterprise license on 24.1.0"},
	{`CREATE FUNCTION fid_guard."Log It"() RETURNS TRIGGER`, "XXC02", "PL/pgSQL needs an enterprise license on 24.1.0"},
	{`CREATE FUNCTION fid_g.log_it() RETURNS TRIGGER`, "XXC02", "PL/pgSQL needs an enterprise license on 24.1.0"},
	{`CREATE FUNCTION fid_g.replaced() RETURNS TRIGGER`, "XXC02", "PL/pgSQL needs an enterprise license on 24.1.0"},
	{`CREATE FUNCTION fid_g.gone() RETURNS TRIGGER`, "XXC02", "PL/pgSQL needs an enterprise license on 24.1.0"},
	{"CREATE TRIGGER ", "0A000", "24.1 has no trigger"},
	{"CREATE POLICY ", "42601", "24.1 has no row-level security"},
	{`ALTER TABLE fid_guard."Doc s" ENABLE ROW LEVEL SECURITY`, "42601", "24.1 has no row-level security"},
	{`ALTER TABLE fid_guard.forced FORCE ROW LEVEL SECURITY`, "42601", "24.1 has no row-level security"},
	{`ALTER TABLE fid_g.docs ENABLE ROW LEVEL SECURITY`, "42601", "24.1 has no row-level security"},
	{`ALTER TABLE fid_g.notes ENABLE ROW LEVEL SECURITY`, "42601", "24.1 has no row-level security"},
	{`ALTER TABLE fid_g.notes FORCE ROW LEVEL SECURITY`, "42601", "24.1 has no row-level security"},
	{`ALTER TABLE fid_g.new_table ENABLE ROW LEVEL SECURITY`, "42601", "24.1 has no row-level security"},
}

func v241Refusal(stmt string) (corpusRefusal, bool) {
	stmt = strings.TrimSpace(stmt)
	for _, r := range v241Refuses {
		if strings.HasPrefix(stmt, r.statement) {
			return r, true
		}
	}
	return corpusRefusal{}, false
}

// syncCase syncs the database name through db, on the case's schemas.
func syncCase(t *testing.T, db *sql.DB, name string) *metadata.DatabaseSchemaMetadata {
	t.Helper()
	synced, err := driver.SyncDatabase(context.Background(), db, name)
	if err != nil {
		t.Fatalf("sync %s: %v", name, err)
	}
	return filterTo(synced, caseSchemas(synced))
}

// refusal is a statement the server refused, with what it answered.
type refusal struct {
	statement, code, message string
}

// applyOutput runs text one statement at a time, as Bytebase's change runs
// it, returning each statement the server refused. unordered runs the
// refused statements again while one more of them runs.
func applyOutput(t *testing.T, db *sql.DB, text string, unordered bool) []refusal {
	t.Helper()
	var statements []string
	for _, stmt := range analysis.Split(text) {
		if strings.TrimSpace(stmt) != "" {
			statements = append(statements, stmt)
		}
	}
	for {
		var refused []refusal
		var again []string
		for _, stmt := range statements {
			_, err := db.ExecContext(context.Background(), stmt)
			if err == nil {
				continue
			}
			r := refusal{statement: strings.TrimSpace(stmt), message: err.Error()}
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) {
				r.code, r.message = pgErr.Code, pgErr.Message
			}
			refused = append(refused, r)
			again = append(again, stmt)
		}
		if !unordered || len(again) == 0 || len(again) == len(statements) {
			return refused
		}
		statements = again
	}
}

// definitionDiff compares the database definitions of want and got
// statement by statement. A statement only want's holds is "- " and its
// first line, one only got's "+ " and its first line, and a statement both
// hold differently, paired by first line, gives its first line, " | ", and
// "- " or "+ " and each line only one of them holds. A statement a refusal
// accounts for (lost) goes to accounted instead, whole.
func definitionDiff(t *testing.T, want, got *metadata.DatabaseSchemaMetadata, lost func(string) bool) (diff, accounted []string) {
	t.Helper()
	statements := func(m *metadata.DatabaseSchemaMetadata) []string {
		text, err := catalog.DatabaseDefinition(m, catalog.DefinitionOptions{})
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, stmt := range analysis.Split(text) {
			if stmt = strings.TrimSpace(stmt); stmt != "" {
				out = append(out, stmt)
			}
		}
		return out
	}
	wantOnly, gotOnly := multisetMinus(statements(want), statements(got)), multisetMinus(statements(got), statements(want))
	firstLine := func(stmt string) string {
		line, _, _ := strings.Cut(stmt, "\n")
		return line
	}
	paired := map[string][]string{}
	for _, stmt := range gotOnly {
		paired[firstLine(stmt)] = append(paired[firstLine(stmt)], stmt)
	}
	for _, stmt := range wantOnly {
		key := firstLine(stmt)
		if others := paired[key]; len(others) > 0 {
			other := others[0]
			paired[key] = others[1:]
			if lost(stmt) || lost(other) {
				accounted = append(accounted, "~ "+key)
				continue
			}
			wantLines, gotLines := strings.Split(stmt, "\n"), strings.Split(other, "\n")
			for _, line := range multisetMinus(wantLines, gotLines) {
				diff = append(diff, key+" | - "+line)
			}
			for _, line := range multisetMinus(gotLines, wantLines) {
				diff = append(diff, key+" | + "+line)
			}
			continue
		}
		if lost(stmt) {
			accounted = append(accounted, "- "+key)
		} else {
			diff = append(diff, "- "+key)
		}
	}
	for _, key := range slices.Sorted(maps.Keys(paired)) {
		for _, stmt := range paired[key] {
			if lost(stmt) {
				accounted = append(accounted, "+ "+key)
			} else {
				diff = append(diff, "+ "+key)
			}
		}
	}
	slices.Sort(diff)
	return diff, accounted
}

// multisetMinus returns the items of a that b does not hold as often.
func multisetMinus(a, b []string) []string {
	counts := map[string]int{}
	for _, item := range b {
		counts[item]++
	}
	var out []string
	for _, item := range a {
		if counts[item] > 0 {
			counts[item]--
			continue
		}
		out = append(out, item)
	}
	return out
}

// A v241Gap is one way an output fails on 24.1.0: a statement it refuses
// (refused, a regular expression its text matches, with code the SQLSTATE
// and message a regular expression of what the server answers), a line by
// which the database the output leaves differs from the one the corpus
// creates (difference, a regular expression of an entry of
// definitionDiff), or omni's own refusal to write the output (err).
type v241Gap struct {
	refused    string
	code       string
	message    string
	difference string
	err        string
	cause      string
}

// v241Gaps lists, by subtest under TestOutputOnOldestRelease (definitions or
// migrations, case, snapshot or target, form), the ways each output fails on
// 24.1.0. A refusal for a missing object that a refused CREATE would have
// made follows from that refusal and is not listed (rootRefusals), nor is a
// statement of the definition that differs because of a refusal
// (lostWith). Every other refusal and difference must match an entry of
// its subtest, and every entry must match one.
var v241Gaps = gapsAt(
	// SDL text, from either snapshot.
	gaps("definitions/constraints-sequences/v24.1", sdlForms, notValidWas, notValidIs),
	gaps("definitions/constraints-sequences/v25.2", sdlForms, notValidWas, notValidIs),

	// Every form written from 24.1's own snapshot.
	gaps("definitions/views-routines-sequences/v24.1", everyForm, quotedRoutineDefault),

	// Every form written from 25.2's snapshot.
	gaps("definitions/views-routines-sequences/v25.2", everyForm, securityInvoker),
	gaps("definitions/cross-schema/v25.2", everyForm, securityInvoker),
	gaps("definitions/columns-keys-indexes/v25.2", everyForm, commentOnType, collatedDefaultWas, collatedDefaultIs),
	gaps("definitions/policies-triggers/v25.2", everyForm, append([]v241Gap{commentOnType, securityInvoker}, policiesTriggers...)...),

	// The migrations between a case's source and target.
	gaps("migrations/tables/to-v24.1", everyMigration, alterColumnType...),
	gaps("migrations/tables/to-v25.2", everyMigration, alterColumnType...),
	gaps("migrations/tables/to-v25.2", everyMigration, securityInvoker),
	gaps("migrations/tables/to-sdl-text", []string{"sdl_migration_24.1"}, alterColumnType...),
	gaps("migrations/views-routines/to-v25.2", everyMigration, securityInvoker),
	gaps("migrations/views-routines/to-v25.2", everyMigration, nullWithoutRoutine...),
	gaps("migrations/policies-triggers/to-v25.2", everyMigration, append([]v241Gap{securityInvoker}, policiesTriggers...)...),
)

// everyForm is every form a fidelity snapshot is written in, but the forms
// for an unknown release, which write what the forms for 24.1 write.
var everyForm = []string{"database", "sdl", "multi_file", "schemas", "objects", "metadata_migration_24.1", "sdl_migration_24.1"}

// sdlForms is every form that writes SDL text or migrates to it.
var sdlForms = []string{"sdl", "multi_file", "sdl_migration_24.1"}

// everyMigration is every form a migration case's target is written in,
// but the forms for an unknown release, which write what the forms for 24.1
// write.
var everyMigration = []string{"metadata_migration_24.1", "sdl_migration_24.1"}

// The causes, by category.
const (
	causeSecurityInvoker = "syntax the release lacks: 25.2 states a routine's SECURITY INVOKER, the default, " +
		"and omni writes it; 24.1's grammar has no SECURITY clause"
	causeCommentOnType   = "a fact the release cannot hold: 24.1's grammar has no COMMENT ON TYPE"
	causeAlterColumnType = "a setting the release needs: 24.1 rewrites a column in ALTER COLUMN TYPE only under " +
		"SET enable_experimental_alter_column_type_general = true, which omni does not write"
	causeQuotedRoutineDefault = "a catalog answer the release gives differently: 24.1 states a default calling " +
		"fid_routines.\"Quoted\"() as fid_routines.Quoted(), unquoted, which names no routine"
	causeCollatedDefault = "a catalog answer the release gives differently: 25.2 states a collated column's " +
		"default 'anon' as 'anon' COLLATE en_US, which 24.1 then keeps as written; the meaning is the same"
	causeNotValid = "not the release: SDL text states the constraints a table has, not that one was left NOT VALID, " +
		"on every release"
	causePolicies = "a fact the release cannot hold: 24.1 has no row-level security"
	causeTriggers = "a fact the release cannot hold: 24.1 has no trigger"
)

var (
	securityInvoker = v241Gap{
		refused: `(?m)^\s*SECURITY INVOKER$`,
		code:    "0A000",
		message: `^at or near "invoker": syntax error: unimplemented: this syntax$`,
		cause:   causeSecurityInvoker,
	}
	commentOnType = v241Gap{
		refused: `^COMMENT ON TYPE "fid_\w+"\."\w+" IS `,
		code:    "42601",
		message: `^at or near "type": syntax error$`,
		cause:   causeCommentOnType,
	}
	quotedRoutineDefault = v241Gap{
		refused: `(?s)^CREATE TABLE "fid_routines"\."t3" \(\n.*DEFAULT fid_routines\.(Quoted|quoted)\(\)`,
		code:    "42883",
		message: `^unknown function: fid_routines\.quoted\(\)$`,
		cause:   causeQuotedRoutineDefault,
	}
	collatedDefaultWas = v241Gap{
		difference: `^CREATE TABLE "fid_cols"\."customers" \( \| -\s+"name" character varying\(50\) COLLATE "en_US" DEFAULT 'anon' NOT NULL,$`,
		cause:      causeCollatedDefault,
	}
	collatedDefaultIs = v241Gap{
		difference: `^CREATE TABLE "fid_cols"\."customers" \( \| \+\s+"name" character varying\(50\) COLLATE "en_US" DEFAULT \('anon' COLLATE en_US\) NOT NULL,$`,
		cause:      causeCollatedDefault,
	}
	notValidWas = v241Gap{
		difference: `^- ALTER TABLE "fid_uniq"\."members" ADD CONSTRAINT "one_active" UNIQUE WITHOUT INDEX \("active"\) NOT VALID;$`,
		cause:      causeNotValid,
	}
	notValidIs = v241Gap{
		difference: `^CREATE TABLE "fid_uniq"\."members" \( \| \+\s+CONSTRAINT "one_active" UNIQUE WITHOUT INDEX \("active"\),$`,
		cause:      causeNotValid,
	}
	policiesTriggers = []v241Gap{
		{
			refused: `^CREATE POLICY `,
			code:    "42601",
			message: `^at or near "policy": syntax error$`,
			cause:   causePolicies,
		},
		{
			refused: `^ALTER TABLE "fid_\w+"\."[\w ]+" (ENABLE|FORCE) ROW LEVEL SECURITY`,
			code:    "42601",
			message: `^at or near "(enable|force)": syntax error$`,
			cause:   causePolicies,
		},
		{
			refused: `^CREATE TRIGGER `,
			code:    "0A000",
			message: `^at or near "[^"]+": syntax error: unimplemented: this syntax$`,
			cause:   causeTriggers,
		},
	}
	alterColumnType = []v241Gap{
		{
			refused: `^ALTER TABLE "fid_m"\."amounts" ALTER COLUMN "amount" SET DATA TYPE (STRING|text);$`,
			code:    "XCEXF",
			message: `^ALTER COLUMN TYPE from decimal to string is only supported experimentally$`,
			cause:   causeAlterColumnType,
		},
		{
			refused: `^ALTER TABLE "fid_m"\."prices" ALTER COLUMN "price" SET DATA TYPE (FLOAT8|double precision);$`,
			code:    "XCEXF",
			message: `^ALTER COLUMN TYPE from decimal to float is only supported experimentally$`,
			cause:   causeAlterColumnType,
		},
		{
			refused: `^ALTER TABLE "fid_m"\."paints" ALTER COLUMN "shade" SET DATA TYPE (STRING|text);$`,
			code:    "XCEXF",
			message: `^ALTER COLUMN TYPE from shade to string is only supported experimentally$`,
			cause:   causeAlterColumnType,
		},
		{
			refused: `^DROP TYPE "fid_m"\."shade";$`,
			code:    "2BP01",
			message: `^cannot drop type "shade" because other objects \(\[\w+\.fid_m\.paints\]\) still depend on it$`,
			cause:   "follows from the refused ALTER COLUMN TYPE of fid_m.paints.shade: " + causeAlterColumnType,
		},
	}
	nullWithoutRoutine = []v241Gap{
		{
			refused: `^ALTER TABLE "fid_v"\."grow" ALTER COLUMN "e" SET NOT NULL;$`,
			code:    "23502",
			message: `^validation of column "e" NOT NULL failed on row: id=1, s=7, e=NULL, z=NULL$`,
			cause:   "follows from the refused CREATE FUNCTION fid_v.eight(), so no backfill: " + causeSecurityInvoker,
		},
		{
			refused: `^ALTER TABLE "fid_v"\."grow" ALTER COLUMN "z" SET NOT NULL;$`,
			code:    "23502",
			message: `^validation of column "z" NOT NULL failed on row: id=1, s=7, e=NULL, z=NULL$`,
			cause:   "follows from the refused CREATE OR REPLACE FUNCTION fid_v.nine(), which still returns NULL: " + causeSecurityInvoker,
		},
		{
			refused: `^ALTER TABLE "fid_v"\."keyed" ALTER COLUMN "n" SET NOT NULL;$`,
			code:    "23502",
			message: `^validation of column "n" NOT NULL failed on row: id=1, n=NULL$`,
			cause:   "follows from the refused CREATE FUNCTION fid_v.next_id(), so no backfill: " + causeSecurityInvoker,
		},
		{
			refused: `^ALTER TABLE "fid_v"\."keyed" DROP CONSTRAINT "keyed_pkey", ADD CONSTRAINT "keyed_pkey" PRIMARY KEY \(n ASC\);$`,
			code:    "42P15",
			message: `^cannot use nullable column "n" in primary key$`,
			cause:   "follows from the refused SET NOT NULL of fid_v.keyed.n: " + causeSecurityInvoker,
		},
	}
)

// gapsAt builds v241Gaps from entries, each naming the subtests it holds
// for by the case and snapshot or target and the forms under it.
func gapsAt(entries ...gapEntry) map[string][]v241Gap {
	out := map[string][]v241Gap{}
	for _, e := range entries {
		for _, form := range e.forms {
			key := e.at + "/" + form
			out[key] = append(out[key], e.gaps...)
		}
	}
	return out
}

type gapEntry struct {
	at    string
	forms []string
	gaps  []v241Gap
}

func gaps(at string, forms []string, gaps ...v241Gap) gapEntry {
	return gapEntry{at: at, forms: forms, gaps: gaps}
}

// gapCheck holds each output to v241Gaps.
type gapCheck struct {
	top    string
	judged map[string]bool
}

func newGapCheck(t *testing.T) *gapCheck {
	return &gapCheck{top: t.Name(), judged: map[string]bool{}}
}

func (g *gapCheck) key(t *testing.T) string {
	return strings.TrimPrefix(t.Name(), g.top+"/")
}

// judge holds one output's result to its subtest's entries.
func (g *gapCheck) judge(t *testing.T, refused []refusal, want, got *metadata.DatabaseSchemaMetadata, renderErr error) {
	t.Helper()
	key := g.key(t)
	gaps := v241Gaps[key]
	matched := map[int]bool{}
	match := func(what string, ok func(v241Gap) bool) bool {
		for i, gap := range gaps {
			if ok(gap) {
				matched[i] = true
				return true
			}
		}
		t.Errorf("%s: v241Gaps does not list %s", key, what)
		return false
	}
	switch {
	case renderErr != nil:
		match(fmt.Sprintf("omni's error: %v", renderErr), func(gap v241Gap) bool {
			return gap.err != "" && regexp.MustCompile(gap.err).MatchString(renderErr.Error())
		})
	default:
		roots, follows := rootRefusals(refused)
		for _, r := range roots {
			match(fmt.Sprintf("the refusal [%s] %s of\n%s", r.code, r.message, r.statement), func(gap v241Gap) bool {
				return gap.refused != "" && gap.code == r.code &&
					regexp.MustCompile(gap.refused).MatchString(r.statement) &&
					regexp.MustCompile(gap.message).MatchString(r.message)
			})
		}
		for _, r := range follows {
			t.Logf("follows from a refused CREATE: [%s] %s\n%s", r.code, r.message, r.statement)
		}
		diff, accounted := definitionDiff(t, want, got, lostWith(refused))
		for _, line := range accounted {
			t.Logf("follows from a refused statement: %s", line)
		}
		for _, line := range diff {
			match("the difference "+line, func(gap v241Gap) bool {
				return gap.difference != "" && regexp.MustCompile(gap.difference).MatchString(line)
			})
		}
	}
	g.judged[key] = true
	for i, gap := range gaps {
		if !matched[i] {
			t.Errorf("%s: v241Gaps lists %+v, which no longer holds: remove the entry", key, gap)
		}
	}
}

// done fails an entry of a subtest that did not run to judge.
func (g *gapCheck) done(t *testing.T) {
	t.Helper()
	for _, key := range slices.Sorted(maps.Keys(v241Gaps)) {
		if !g.judged[key] {
			t.Errorf("v241Gaps lists entries for %s, but no output there was judged: remove them", key)
		}
	}
}

// lostWith reports whether a refusal accounts for a statement of a
// definition that differs: the statement is one the server refused, it
// names an object a refused CREATE would have made (or remade), or it
// creates the object a refused ALTER or DROP would have changed. Until the
// refusal is fixed it hides whatever else differs in such a statement.
func lostWith(refused []refusal) func(string) bool {
	var lost, altered []string
	statements := map[string]bool{}
	for _, r := range refused {
		statements[normalizeStatement(r.statement)] = true
		if m := createdObject.FindStringSubmatch(r.statement); m != nil {
			lost = append(lost, normalizeName(m[1]))
		}
		if m := alteredObject.FindStringSubmatch(r.statement); m != nil {
			altered = append(altered, normalizeName(m[1]))
		}
	}
	return func(stmt string) bool {
		if statements[normalizeStatement(stmt)] {
			return true
		}
		if m := createdObject.FindStringSubmatch(stmt); m != nil && slices.Contains(altered, normalizeName(m[1])) {
			return true
		}
		text := normalizeName(stmt)
		return slices.ContainsFunc(lost, func(name string) bool { return mentions(text, name) })
	}
}

// normalizeStatement is stmt without quotes, case, a final semicolon or
// the spacing between its words.
func normalizeStatement(stmt string) string {
	return strings.Join(strings.Fields(strings.TrimSuffix(strings.TrimSpace(normalizeName(stmt)), ";")), " ")
}

// rootRefusals splits refused into the refusals of their own and those
// that follow from another: a refusal for a missing object (missingCodes)
// whose statement names an object another refused CREATE would have made.
// A refusal for any other reason is its own, even when it names such an
// object, so that two refused statements naming each other (overloads, a
// function and the table it reads) cannot hide each other.
func rootRefusals(refused []refusal) (roots, follows []refusal) {
	lost := map[string]int{}
	for i, r := range refused {
		if m := createdObject.FindStringSubmatch(r.statement); m != nil {
			lost[normalizeName(m[1])] = i
		}
	}
	for i, r := range refused {
		text := normalizeName(r.statement)
		follow := false
		for name, j := range lost {
			if j != i && missingCodes[r.code] && mentions(text, name) {
				follow = true
				break
			}
		}
		if follow {
			follows = append(follows, r)
		} else {
			roots = append(roots, r)
		}
	}
	return roots, follows
}

// missingCodes are the SQLSTATEs of a reference to an object that does not
// exist.
var missingCodes = map[string]bool{
	"3F000": true, // invalid_schema_name
	"42703": true, // undefined_column
	"42704": true, // undefined_object
	"42883": true, // undefined_function
	"42P01": true, // undefined_table
}

var alteredObject = regexp.MustCompile(`^(?:ALTER|DROP) (?:TABLE|VIEW|MATERIALIZED VIEW|FUNCTION|PROCEDURE|SEQUENCE|TYPE) (?:IF EXISTS )?((?:"(?:[^"]|"")+"|\w+)\.(?:"(?:[^"]|"")+"|\w+))`)

var createdObject = regexp.MustCompile(`^CREATE (?:OR REPLACE )?(?:TABLE|VIEW|MATERIALIZED VIEW|FUNCTION|PROCEDURE|SEQUENCE|TYPE) (?:IF NOT EXISTS )?((?:"(?:[^"]|"")+"|\w+)\.(?:"(?:[^"]|"")+"|\w+))`)

func normalizeName(s string) string {
	return strings.ToLower(strings.ReplaceAll(s, `"`, ""))
}

// mentions reports whether text names name, ending where a name ends.
func mentions(text, name string) bool {
	for i := 0; ; {
		j := strings.Index(text[i:], name)
		if j < 0 {
			return false
		}
		end := i + j + len(name)
		if end == len(text) || !isNameByte(text[end]) {
			return true
		}
		i = end
	}
}

func isNameByte(c byte) bool {
	return c == '_' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9'
}

// partialRun reports whether -run selects a subtest, which leaves entries of
// the others unjudged.
func partialRun() bool {
	f := flag.Lookup("test.run")
	return f != nil && strings.Contains(f.Value.String(), "/")
}
