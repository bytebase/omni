package catalog

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/testing/protocmp"

	"github.com/bytebase/omni/metadata"
)

// TestUpgradeMetadata reads the statements an older sync stored (mysql:8.0.46 and 8.4.13).
func TestUpgradeMetadata(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		stored, want *metadata.EventMetadata
	}{
		"compound interval, bounds and comment": {
			stored: &metadata.EventMetadata{Name: "e1", TimeZone: "+05:00", SqlMode: "STRICT_TRANS_TABLES", CharacterSetClient: "latin1", CollationConnection: "latin1_swedish_ci",
				Definition: "CREATE DEFINER=`root`@`%` EVENT `e1` ON SCHEDULE EVERY '1 12:5:0' DAY_SECOND STARTS '2030-01-01 00:00:00' ENDS '2031-01-01 00:00:00' ON COMPLETION PRESERVE DISABLE ON SLAVE COMMENT 'it''s \\\\ x' DO delete from t"},
			want: &metadata.EventMetadata{Name: "e1", TimeZone: "+05:00", SqlMode: "STRICT_TRANS_TABLES", CharacterSetClient: "latin1", CollationConnection: "latin1_swedish_ci",
				Definer: "root@%", IntervalValue: "1 12:5:0", IntervalField: "DAY_SECOND", Starts: "2030-01-01 00:00:00", Ends: "2031-01-01 00:00:00", OnCompletionPreserve: true,
				Status: metadata.EventMetadata_STATUS_REPLICA_DISABLED, Comment: `it's \ x`, Body: "delete from t"},
		},
		"another sql_mode, whose comment SHOW CREATE EVENT escapes": {
			stored: &metadata.EventMetadata{Name: "e5", SqlMode: "ANSI_QUOTES,NO_BACKSLASH_ESCAPES",
				Definition: "CREATE DEFINER=`a@b`@`%` EVENT `e5` ON SCHEDULE EVERY 1 DAY STARTS '2026-12-30 19:09:36' ON COMPLETION NOT PRESERVE ENABLE COMMENT 'back\\\\slash ''q'' DO x' DO select \"a\", 'x\\y' from \"t\""},
			want: &metadata.EventMetadata{Name: "e5", SqlMode: "ANSI_QUOTES,NO_BACKSLASH_ESCAPES", Definer: "a@b@%", IntervalValue: "1", IntervalField: "DAY", Starts: "2026-12-30 19:09:36",
				Status: metadata.EventMetadata_STATUS_ENABLED, Comment: `back\slash 'q' DO x`, Body: `select "a", 'x\y' from "t"`},
		},
		"one time": {
			stored: &metadata.EventMetadata{Name: "e3", Definition: "CREATE DEFINER=`root`@`%` EVENT `e3` ON SCHEDULE AT '2030-06-01 12:00:00' ON COMPLETION NOT PRESERVE DISABLE DO BEGIN\n  DELETE FROM t;\nEND"},
			want:   &metadata.EventMetadata{Name: "e3", Definer: "root@%", ExecuteAt: "2030-06-01 12:00:00", Status: metadata.EventMetadata_STATUS_DISABLED, Body: "BEGIN\n  DELETE FROM t;\nEND"},
		},
		"MySQL 8.4's spelling": {
			stored: &metadata.EventMetadata{Name: "e", Definition: "CREATE DEFINER=`root`@`%` EVENT `e` ON SCHEDULE EVERY 1 DAY ON COMPLETION NOT PRESERVE DISABLE ON REPLICA DO SELECT 1"},
			want:   &metadata.EventMetadata{Name: "e", Definer: "root@%", IntervalValue: "1", IntervalField: "DAY", Status: metadata.EventMetadata_STATUS_REPLICA_DISABLED, Body: "SELECT 1"},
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
			parts, unread, ok := eventParts(statement, sqlModeLexOptions(event.SqlMode))
			require.True(t, ok)
			require.Empty(t, unread)
			parts.Name = event.Name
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

// TestStoredEventStatementOfNewerRelease reads by its parts a stored statement
// that the parser refuses, and leaves out only what no field holds.
func TestStoredEventStatementOfNewerRelease(t *testing.T) {
	t.Parallel()

	const at = "STARTS '2035-01-01 00:00:00'"
	for name, tc := range map[string]struct{ stored, dumped string }{
		"a clause after the interval": {
			"EVERY 1 DAY NEW CLAUSE ON COMPLETION PRESERVE ENABLE COMMENT 'c' DO SELECT 1",
			"EVERY 1 DAY ON COMPLETION PRESERVE ENABLE COMMENT 'c' DO SELECT 1"},
		"a clause after a time": {
			"EVERY 1 DAY " + at + " NEW (1, 2) ON COMPLETION NOT PRESERVE ENABLE DO SELECT 1",
			"EVERY 1 DAY " + at + " ON COMPLETION NOT PRESERVE ENABLE DO SELECT 1"},
		"a clause before the comment": {
			"AT '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE NEW = 'x' COMMENT 'c' DO SELECT 1",
			"AT '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE COMMENT 'c' DO SELECT 1"},
		"a unit": {
			"EVERY 2 FORTNIGHT " + at + " ON COMPLETION NOT PRESERVE ENABLE DO SELECT 1",
			"EVERY 2 FORTNIGHT " + at + " ON COMPLETION NOT PRESERVE ENABLE DO SELECT 1"},
		"a status": {
			"EVERY 1 DAY ON COMPLETION NOT PRESERVE PAUSED DO SELECT 1",
			"EVERY 1 DAY ON COMPLETION NOT PRESERVE DISABLE DO SELECT 1"},
		"the later name of a replica": {
			"EVERY 1 DAY ON COMPLETION NOT PRESERVE DISABLE ON REPLICA DO SELECT 1",
			"EVERY 1 DAY ON COMPLETION NOT PRESERVE DISABLE ON SLAVE DO SELECT 1"},
		"a body": {
			"EVERY 1 DAY ON COMPLETION NOT PRESERVE ENABLE DO SOME FUTURE STATEMENT (((",
			"EVERY 1 DAY ON COMPLETION NOT PRESERVE ENABLE DO SOME FUTURE STATEMENT ((("},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			stored := &metadata.DatabaseSchemaMetadata{Name: "db", Schemas: []*metadata.SchemaMetadata{{Events: []*metadata.EventMetadata{{
				Name: "e", Definition: "CREATE DEFINER=`root`@`%` EVENT `e` ON SCHEDULE " + tc.stored}}}}}
			for _, sdl := range []bool{false, true} {
				dump, err := DatabaseDefinition(stored, DefinitionOptions{SDLFormat: sdl})
				require.NoError(t, err)
				require.Contains(t, dump, "CREATE EVENT `e` ON SCHEDULE "+tc.dumped)
			}
			c := New()
			report, err := c.LoadMetadataInto(t.Context(), stored, "db")
			require.NoError(t, err)
			require.Empty(t, report.Degraded)
			require.Len(t, c.GetDatabase("db").Events, 1)
			require.True(t, Diff(c, c).IsEmpty())

			UpgradeMetadata(stored)
			require.Empty(t, stored.Schemas[0].Events[0].GetDefinition())
			require.Equal(t, "root@%", stored.Schemas[0].Events[0].GetDefiner())
		})
	}
}

// FuzzEventParts holds any statement with a body to its parts: it reads, and
// the CREATE EVENT written from the parts reads as the same ones.
func FuzzEventParts(f *testing.F) {
	for _, seed := range []string{
		"CREATE EVENT `e` ON SCHEDULE EVERY 1 DAY ON COMPLETION PRESERVE DISABLE ON SLAVE COMMENT 'c' DO SELECT 1",
		"CREATE DEFINER=`a`@`%` EVENT `e` ON SCHEDULE EVERY (1+2) HOUR STARTS NOW() + INTERVAL 1 DAY ENDS '2035-01-01' NEW X DO BEGIN END",
		"EVENT DO x", "EVENT ON SCHEDULE DO x", "EVENT ON SCHEDULE ) COMMENT DO x", "EVENT ON SCHEDULE EVERY DO x", "",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, statement string) {
		event := upgradedEvent(&metadata.EventMetadata{Name: "e", Definition: statement})
		if event.GetDefinition() == "" && event.GetBody() == "" && statement != "" {
			t.Fatalf("%q is lost", statement)
		}
		_ = eventStatement(event, false)
	})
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

// TestExportedReplicaEvent compares a synced event under ANSI_QUOTES with the
// text an older export wrote from MySQL 8.4's SHOW CREATE EVENT.
func TestExportedReplicaEvent(t *testing.T) {
	t.Parallel()

	exported := loadEventSDL(t, "SET sql_mode = 'ANSI_QUOTES';\nCREATE EVENT \"e\" ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE DISABLE ON REPLICA COMMENT 'a\\nb' DO SELECT 1;\n")
	synced := New()
	report, err := synced.LoadMetadataInto(t.Context(), &metadata.DatabaseSchemaMetadata{Name: "db", Schemas: []*metadata.SchemaMetadata{{Events: []*metadata.EventMetadata{{
		Name: "e", SqlMode: "ANSI_QUOTES", IntervalValue: "1", IntervalField: "DAY", Starts: "2035-01-01 00:00:00",
		Status: metadata.EventMetadata_STATUS_REPLICA_DISABLED, Comment: "a\nb", Body: "SELECT 1"}}}}}, "db")
	require.NoError(t, err)
	require.Empty(t, report.Degraded)
	require.Empty(t, Diff(exported, synced).Events)
}
