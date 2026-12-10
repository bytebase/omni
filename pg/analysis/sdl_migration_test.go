package analysis

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/bytebase/omni/v1review/code"

	"github.com/bytebase/omni/analysis"
)

func TestPGSDLMigrationSkipsSchemas(t *testing.T) {
	request := analysis.SDLMigrationRequest{
		Source:      "CREATE TABLE public.t (id integer);",
		Target:      "CREATE TABLE public.t (id integer, note text);\nCREATE SCHEMA archive;\nCREATE TABLE archive.t (id integer);",
		SkipSchemas: []string{"archive"},
	}
	sql, err := Engine.SDLMigration(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(sql, "ADD COLUMN") || strings.Contains(sql, "archive") {
		t.Fatalf("migration = %q", sql)
	}
	sql, err = Engine.SDLMigration(context.Background(), analysis.SDLMigrationRequest{Source: request.Source, Target: request.Source})
	if err != nil || sql != "" {
		t.Fatalf("unchanged schema: %q, %v", sql, err)
	}
	if _, err := Engine.SDLMigration(context.Background(), analysis.SDLMigrationRequest{Source: "CREATE TABLE ("}); err == nil || !strings.Contains(err.Error(), "failed to load source schema") {
		t.Fatalf("broken source: %v", err)
	}
}

func TestPGSDLChanges(t *testing.T) {
	source := `CREATE TABLE public.users (id integer NOT NULL, bio text, CONSTRAINT bio_check CHECK (bio <> ''));
CREATE TABLE public.legacy (id integer NOT NULL);
CREATE FUNCTION public.calc() RETURNS integer LANGUAGE sql AS $$ SELECT 1 $$;
CREATE TABLE public.audit (id integer NOT NULL);
CREATE FUNCTION public.audit_fn() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RETURN NEW; END $$;
CREATE TRIGGER audit_tr BEFORE INSERT ON public.audit FOR EACH ROW EXECUTE FUNCTION public.audit_fn();
CREATE FUNCTION public.old_fn(a integer) RETURNS integer LANGUAGE sql AS $$ SELECT a $$;
`
	target := `CREATE TABLE public.users (id integer NOT NULL);
CREATE FUNCTION public.calc() RETURNS integer LANGUAGE sql AS $$ SELECT 2 $$;
CREATE TABLE public.audit (id integer NOT NULL);
CREATE FUNCTION public.audit_fn() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RETURN NEW; END $$;
`
	findings, err := Engine.SDLChanges(context.Background(), analysis.SDLMigrationRequest{Source: source, Target: target})
	if err != nil {
		t.Fatal(err)
	}
	var drops, replaces []string
	for _, finding := range findings {
		switch finding.Code {
		case code.SDLDropOperation:
			drops = append(drops, finding.Content)
		case code.SDLReplaceOperation:
			replaces = append(replaces, finding.Content)
		default:
			t.Fatalf("unexpected finding %+v", finding)
		}
	}
	slices.Sort(drops)
	want := []string{
		"Dropping column from table 'public.users' will result in data loss.",
		"Dropping constraint from table 'public.users'.",
		"Dropping function 'public.old_fn(integer)' will affect dependent objects.",
		"Dropping table 'public.legacy' will result in data loss.",
		"Dropping trigger 'audit_tr' on 'public.audit'.",
	}
	if !slices.Equal(drops, want) {
		t.Fatalf("drops = %q", drops)
	}
	if want := []string{"Function 'public.calc()' definition will be replaced."}; !slices.Equal(replaces, want) {
		t.Fatalf("replaces = %q", replaces)
	}

	findings, err = Engine.SDLChanges(context.Background(), analysis.SDLMigrationRequest{Source: source, Target: source})
	if err != nil || len(findings) != 0 {
		t.Fatalf("unchanged schema: %+v, %v", findings, err)
	}
}

func TestPGSDLChangesReportIndexPolicyExtensionAndViewChanges(t *testing.T) {
	source := `CREATE EXTENSION IF NOT EXISTS citext;
CREATE TABLE public.t (id integer NOT NULL, name text, note text);
CREATE UNIQUE INDEX t_name_key ON public.t (name);
CREATE INDEX t_note_idx ON public.t (note);
CREATE VIEW public.v AS SELECT id FROM public.t;
ALTER TABLE public.t ENABLE ROW LEVEL SECURITY;
CREATE POLICY p ON public.t USING (id > 0);
`
	target := `CREATE TABLE public.t (id integer NOT NULL, name text, note text);
CREATE INDEX t_note_idx ON public.t (lower(note));
CREATE VIEW public.v AS SELECT id FROM public.t WHERE id > 1;
ALTER TABLE public.t ENABLE ROW LEVEL SECURITY;
`
	findings, err := Engine.SDLChanges(context.Background(), analysis.SDLMigrationRequest{Source: source, Target: target})
	if err != nil {
		t.Fatal(err)
	}
	var drops, replaces []string
	for _, finding := range findings {
		switch finding.Code {
		case code.SDLDropOperation:
			drops = append(drops, finding.Content)
		case code.SDLReplaceOperation:
			replaces = append(replaces, finding.Content)
		default:
			t.Fatalf("unexpected finding %+v", finding)
		}
	}
	slices.Sort(drops)
	want := []string{
		"Dropping extension 'citext' will affect objects that use it.",
		"Dropping index 'public.t_name_key'.",
		"Dropping policy 'p' on 'public.t'.",
	}
	if !slices.Equal(drops, want) {
		t.Fatalf("drops = %q", drops)
	}
	if want := []string{"View 'public.v' definition will be replaced."}; !slices.Equal(replaces, want) {
		t.Fatalf("replaces = %q", replaces)
	}
}

func TestPGSDLChangesNameForeignWrapperAndServerDrops(t *testing.T) {
	source := `CREATE FOREIGN DATA WRAPPER plain;
CREATE SERVER remote FOREIGN DATA WRAPPER plain;
CREATE FOREIGN TABLE public.ft (id integer) SERVER remote;
`
	// The target declares a wrapper, a server and a foreign table, so the SDL
	// manages those kinds. Its schema shifts the catalog's OIDs, which the diff
	// would otherwise match as renames.
	target := `CREATE SCHEMA other;
CREATE FOREIGN DATA WRAPPER other;
CREATE SERVER other_srv FOREIGN DATA WRAPPER other;
CREATE FOREIGN TABLE public.ft2 (id integer) SERVER other_srv;
`
	findings, err := Engine.SDLChanges(context.Background(), analysis.SDLMigrationRequest{Source: source, Target: target})
	if err != nil {
		t.Fatal(err)
	}
	var drops []string
	for _, finding := range findings {
		drops = append(drops, finding.Content)
	}
	slices.Sort(drops)
	want := []string{
		"Dropping foreign data wrapper 'plain' will drop the servers that use it.",
		"Dropping server 'remote' will drop the foreign tables and user mappings that use it.",
		"Dropping table 'public.ft' will result in data loss.",
	}
	if !slices.Equal(drops, want) {
		t.Fatalf("drops = %q", drops)
	}
}
