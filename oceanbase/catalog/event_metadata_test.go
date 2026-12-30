package catalog

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/testing/protocmp"

	"github.com/bytebase/omni/metadata"
)

// TestUpgradeMetadata reads the statements an older sync stored for OceanBase.
func TestUpgradeMetadata(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		stored, want *metadata.EventMetadata
	}{
		"recurring": {
			stored: &metadata.EventMetadata{Name: "ev_cleanup", TimeZone: "SYSTEM", Definition: "CREATE EVENT `ev_cleanup` ON SCHEDULE EVERY 1 DAY STARTS '2030-01-01 00:00:00' ON COMPLETION NOT PRESERVE DISABLE DO BEGIN DELETE FROM t; DELETE FROM u; END"},
			want: &metadata.EventMetadata{Name: "ev_cleanup", TimeZone: "SYSTEM", IntervalValue: "1", IntervalField: "DAY", Starts: "2030-01-01 00:00:00", Status: metadata.EventMetadata_STATUS_DISABLED,
				Body: "BEGIN DELETE FROM t; DELETE FROM u; END"},
		},
		"one time, with a comment": {
			stored: &metadata.EventMetadata{Name: "ev_once", Comment: `owner's \new once`, Definition: "CREATE EVENT `ev_once` ON SCHEDULE AT '2030-06-01 12:00:00' ON COMPLETION PRESERVE COMMENT 'owner''s \\\\new once' DO DELETE FROM orders"},
			want:   &metadata.EventMetadata{Name: "ev_once", Comment: `owner's \new once`, ExecuteAt: "2030-06-01 12:00:00", OnCompletionPreserve: true, Status: metadata.EventMetadata_STATUS_ENABLED, Body: "DELETE FROM orders"},
		},
		"a comment written for NO_BACKSLASH_ESCAPES": {
			stored: &metadata.EventMetadata{Name: "e", SqlMode: "NO_BACKSLASH_ESCAPES", Definition: "CREATE EVENT `e` ON SCHEDULE EVERY 1 DAY ON COMPLETION NOT PRESERVE COMMENT 'C:\\new\\' DO DELETE FROM t"},
			want:   &metadata.EventMetadata{Name: "e", SqlMode: "NO_BACKSLASH_ESCAPES", Comment: `C:\new\`, IntervalValue: "1", IntervalField: "DAY", Status: metadata.EventMetadata_STATUS_ENABLED, Body: "DELETE FROM t"},
		},
		"a definition that is no statement stays": {
			stored: &metadata.EventMetadata{Name: "e", Definition: "not an event"},
			want:   &metadata.EventMetadata{Name: "e", Definition: "not an event"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			meta := &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{Events: []*metadata.EventMetadata{tc.stored}}}}
			for range 2 { // The second finds nothing to do.
				UpgradeMetadata(meta)
				if diff := cmp.Diff(tc.want, meta.Schemas[0].Events[0], protocmp.Transform()); diff != "" {
					t.Fatalf("(-want +got):\n%s", diff)
				}
			}
		})
	}
}

// TestEventMetadataRoundTrip loads an event stated by its parts and states it
// again, and reads the CREATE EVENT that a dump writes for it.
func TestEventMetadataRoundTrip(t *testing.T) {
	t.Parallel()

	for name, event := range map[string]*metadata.EventMetadata{
		"one time":                         {ExecuteAt: "2035-06-01 12:00:00", OnCompletionPreserve: true, Status: metadata.EventMetadata_STATUS_ENABLED, Body: "BEGIN DELETE FROM t; DELETE FROM u; END"},
		"compound interval":                {Definer: "a@b@%", IntervalValue: "1 12:5:0", IntervalField: "DAY_SECOND", Starts: "2035-01-01 00:00:00", Ends: "2036-01-01 00:00:00", Status: metadata.EventMetadata_STATUS_REPLICA_DISABLED, Comment: `it's \ x`, Body: "DELETE FROM t"},
		"ANSI_QUOTES":                      {Definer: "root@localhost", IntervalValue: "90", IntervalField: "MINUTE", Status: metadata.EventMetadata_STATUS_DISABLED, Comment: `back\slash 'q' DO x`, SqlMode: "ANSI_QUOTES", Body: `DELETE FROM "t" WHERE "a" = 'x'`},
		"ANSI_QUOTES,NO_BACKSLASH_ESCAPES": {IntervalValue: "1", IntervalField: "DAY", Status: metadata.EventMetadata_STATUS_ENABLED, Comment: `back\slash 'q' DO x\`, SqlMode: "ANSI_QUOTES,NO_BACKSLASH_ESCAPES", Body: `DELETE FROM "t" WHERE "a" = 'x\y'`},
		"NO_BACKSLASH_ESCAPES":             {IntervalValue: "1", IntervalField: "DAY", Status: metadata.EventMetadata_STATUS_ENABLED, Comment: `a\b`, SqlMode: "NO_BACKSLASH_ESCAPES", Body: "DELETE FROM t"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			event.Name = "e`v"
			c := New()
			report, err := c.LoadMetadataInto(t.Context(), &metadata.DatabaseSchemaMetadata{Name: "db", Schemas: []*metadata.SchemaMetadata{{Events: []*metadata.EventMetadata{event}}}}, "db")
			require.NoError(t, err)
			require.Empty(t, report.Degraded)
			got := c.DatabaseMetadata("db").GetSchemas()[0].GetEvents()
			require.Len(t, got, 1)
			if diff := cmp.Diff(event, got[0], protocmp.Transform()); diff != "" {
				t.Errorf("through the catalog (-want +got):\n%s", diff)
			}

			statement := eventStatement(event, noBackslashEscapes(event.SqlMode))
			parts, err := eventParts(statement, sqlModeLexOptions(event.SqlMode))
			require.NoError(t, err)
			parts.Definer, parts.SqlMode = event.Definer, event.SqlMode
			if diff := cmp.Diff(event, parts, protocmp.Transform()); diff != "" {
				t.Errorf("through %s (-want +got):\n%s", statement, diff)
			}
		})
	}
}

// TestStoredEventStatement dumps, loads and compares an event that an older
// sync stored as its CREATE EVENT as it does the same event by its parts.
func TestStoredEventStatement(t *testing.T) {
	t.Parallel()

	for _, mode := range []string{"", "ANSI_QUOTES"} {
		stored := &metadata.DatabaseSchemaMetadata{Name: "db", Schemas: []*metadata.SchemaMetadata{{Events: []*metadata.EventMetadata{{
			Name: "e", SqlMode: mode, TimeZone: "SYSTEM", CharacterSetClient: "utf8mb4", CollationConnection: "utf8mb4_general_ci",
			Definition: "CREATE DEFINER=`a@b`@`%` EVENT `e` ON SCHEDULE EVERY '1:30' HOUR_MINUTE STARTS '2035-01-01 00:00:00' ON COMPLETION PRESERVE DISABLE COMMENT 'it''s \\\\ x' DO DELETE FROM t"}}}}}
		parts := proto.CloneOf(stored)
		UpgradeMetadata(parts)
		require.Empty(t, parts.Schemas[0].Events[0].GetDefinition())

		for _, sdl := range []bool{false, true} {
			want, err := DatabaseDefinition(parts, DefinitionOptions{SDLFormat: sdl})
			require.NoError(t, err)
			require.Contains(t, want, "CREATE EVENT `e` ON SCHEDULE EVERY '1:30' HOUR_MINUTE STARTS '2035-01-01 00:00:00' ON COMPLETION PRESERVE DISABLE COMMENT 'it''s \\\\ x' DO DELETE FROM t;")
			got, err := DatabaseDefinition(stored, DefinitionOptions{SDLFormat: sdl})
			require.NoError(t, err)
			require.Equal(t, want, got)
		}

		load := func(meta *metadata.DatabaseSchemaMetadata) *Catalog {
			c := New()
			report, err := c.LoadMetadataInto(t.Context(), meta, "db")
			require.NoError(t, err)
			require.Empty(t, report.Degraded)
			return c
		}
		fromStored, fromParts := load(stored), load(parts)
		require.True(t, Diff(fromStored, fromParts).IsEmpty())
		require.Empty(t, cmp.Diff(fromParts.DatabaseMetadata("db"), fromStored.DatabaseMetadata("db"), protocmp.Transform()))
	}
}

// TestStoredEventStatementNoPartHolds dumps a stored statement as it is where
// no field holds one of its clauses, and does not lose it.
func TestStoredEventStatementNoPartHolds(t *testing.T) {
	t.Parallel()

	dump, err := DatabaseDefinition(&metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{Events: []*metadata.EventMetadata{{
		Name: "e", Definition: "CREATE DEFINER=`root`@`%` EVENT `e` ON SCHEDULE EVERY 1 DAY NEW CLAUSE DO SELECT 1"}}}}}, DefinitionOptions{})
	require.NoError(t, err)
	require.Contains(t, dump, "CREATE EVENT `e` ON SCHEDULE EVERY 1 DAY NEW CLAUSE DO SELECT 1;")
}

// TestUpgradedDefiner reads the accounts a stored statement quotes.
func TestUpgradedDefiner(t *testing.T) {
	t.Parallel()

	for written, want := range map[string]string{
		"`a``b@c`@`%`":     "a`b@c@%",
		"`event`@`do`":     "event@do",
		"'it''s'@'10.0.%'": "it's@10.0.%",
		"CURRENT_USER()":   "CURRENT_USER()",
	} {
		meta := &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{Events: []*metadata.EventMetadata{
			{Name: "e", Definition: "CREATE DEFINER=" + written + " EVENT `e` ON SCHEDULE EVERY 1 DAY DO SELECT 1"}}}}}
		UpgradeMetadata(meta)
		require.Equal(t, want, meta.Schemas[0].Events[0].GetDefiner(), written)
	}
}

// TestScriptEventMetadata states by its parts an event that a script defines,
// and holds the catalog, the metadata and the SDL written from it to the same
// event.
func TestScriptEventMetadata(t *testing.T) {
	t.Parallel()

	const body = " DO SELECT 1"
	for name, tc := range map[string]struct {
		mode, schedule, comment string
		want                    *metadata.EventMetadata
	}{
		"a string in double quotes": {schedule: `EVERY 1 DAY STARTS TIMESTAMP "2035-01-01 00:00:00"`,
			want: &metadata.EventMetadata{IntervalValue: "1", IntervalField: "DAY", Starts: `TIMESTAMP "2035-01-01 00:00:00"`}},
		"line comments": {schedule: "EVERY 1 -- hourly\n HOUR STARTS '2035-01-01 00:00:00' # from\n ENDS '2036-01-01 00:00:00'",
			want: &metadata.EventMetadata{IntervalValue: "1", IntervalField: "HOUR", Starts: "2035-01-01 00:00:00", Ends: "2036-01-01 00:00:00"}},
		"a comment before DO under ANSI_QUOTES": {mode: "ANSI_QUOTES", schedule: "EVERY 1 HOUR -- hourly\n",
			want: &metadata.EventMetadata{IntervalValue: "1", IntervalField: "HOUR"}},
		"digits and an operator": {schedule: "EVERY 60-30 MINUTE",
			want: &metadata.EventMetadata{IntervalValue: "(60-30)", IntervalField: "MINUTE"}},
		"a decimal": {schedule: "EVERY 1.5 HOUR",
			want: &metadata.EventMetadata{IntervalValue: "(1.5)", IntervalField: "HOUR"}},
		"a backslash before the quote that ends a comment": {mode: "ANSI_QUOTES,NO_BACKSLASH_ESCAPES", schedule: "EVERY 1 DAY", comment: `C:\`,
			want: &metadata.EventMetadata{IntervalValue: "1", IntervalField: "DAY", Comment: `C:\`}},
		"a backslash in a comment": {mode: "ANSI_QUOTES,NO_BACKSLASH_ESCAPES", schedule: "EVERY 1 DAY", comment: `C:\new; x`,
			want: &metadata.EventMetadata{IntervalValue: "1", IntervalField: "DAY", Comment: `C:\new; x`}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			script := "CREATE EVENT e ON SCHEDULE " + tc.schedule
			if tc.comment != "" {
				script += " COMMENT '" + tc.comment + "'"
			}
			script += body + ";\n"
			if tc.mode != "" {
				script = "SET sql_mode = '" + tc.mode + "';\n" + script + "SET sql_mode = DEFAULT;\n"
			}
			fromScript := loadEventSDL(t, script)
			meta := fromScript.DatabaseMetadata("db")
			got := meta.GetSchemas()[0].GetEvents()
			require.Len(t, got, 1)
			tc.want.Name, tc.want.Body, tc.want.Status = "e", "SELECT 1", metadata.EventMetadata_STATUS_ENABLED
			for _, e := range got {
				tc.want.Definer, tc.want.SqlMode = e.Definer, e.SqlMode
				tc.want.CharacterSetClient, tc.want.CollationConnection, tc.want.TimeZone = e.CharacterSetClient, e.CollationConnection, e.TimeZone
			}
			if diff := cmp.Diff(tc.want, got[0], protocmp.Transform()); diff != "" {
				t.Errorf("metadata (-want +got):\n%s", diff)
			}

			loaded := New()
			report, err := loaded.LoadMetadataInto(t.Context(), meta, "db")
			require.NoError(t, err)
			require.Empty(t, report.Degraded)
			require.Empty(t, Diff(fromScript, loaded).Events, "through the metadata")

			sdl, err := DatabaseDefinition(meta, DefinitionOptions{SDLFormat: true})
			require.NoError(t, err)
			require.Empty(t, Diff(fromScript, loadEventSDL(t, sdl)).Events, "through %s", sdl)
		})
	}
}

func loadEventSDL(t *testing.T, sql string) *Catalog {
	t.Helper()
	c, err := LoadSDL("CREATE DATABASE db;\nUSE db;\n" + sql)
	require.NoError(t, err, sql)
	return c
}
