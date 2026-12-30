package catalog

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/stretchr/testify/require"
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

			statement, err := eventStatement(event, noBackslashEscapes(event.SqlMode))
			require.NoError(t, err)
			parts, err := eventParts(statement, noBackslashEscapes(event.SqlMode))
			require.NoError(t, err)
			parts.Definer, parts.SqlMode = event.Definer, event.SqlMode
			if diff := cmp.Diff(event, parts, protocmp.Transform()); diff != "" {
				t.Errorf("through %s (-want +got):\n%s", statement, diff)
			}
		})
	}
}

// TestStoredEventStatementFailsTheDump holds a dump to failing on an event that
// was not upgraded, rather than leaving it out.
func TestStoredEventStatementFailsTheDump(t *testing.T) {
	t.Parallel()

	meta := &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{Events: []*metadata.EventMetadata{{Name: "e", Definition: "CREATE EVENT `e` ON SCHEDULE EVERY 1 DAY DO SELECT 1"}}}}}
	for _, sdl := range []bool{false, true} {
		_, err := DatabaseDefinition(meta, DefinitionOptions{SDLFormat: sdl})
		require.ErrorContains(t, err, "event e ")
	}
}
