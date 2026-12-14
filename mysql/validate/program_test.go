package validate

import (
	"testing"

	"github.com/bytebase/omni/mysql/parser"
)

// TestUnknownSystemVariable pins the name each SET of a stored program is
// refused for, or none. mysql/catalog's programs/simulate.tsv holds the
// servers' answers.
func TestUnknownSystemVariable(t *testing.T) {
	for _, tc := range []struct{ sql, want string }{
		{"CREATE PROCEDURE p() SET ZZZ = 1", "ZZZ"},
		{"CREATE PROCEDURE p() BEGIN SET a = 1; SET b = 1; END", "a"},
		{"CREATE PROCEDURE p() SET PERSIST zzz = 1", "zzz"},
		{"CREATE PROCEDURE p() SET @@local.zzz = 1", "zzz"},
		{"CREATE PROCEDURE p() BEGIN DECLARE x INT; SET GLOBAL sql_mode = '', x = 1, zzz = 1; END", "zzz"},
		{"CREATE PROCEDURE p(é INT) SET SESSION zzz = 1", "zzz"},
		{"CREATE PROCEDURE p() REPEAT SET zzz = 1; UNTIL 1 END REPEAT", "zzz"},
		{"CREATE PROCEDURE p() CASE WHEN 1 THEN SET zzz = 1; END CASE", "zzz"},
		{"CREATE EVENT e ON SCHEDULE EVERY 1 DAY DO SET zzz = 1", "zzz"},
		{"ALTER EVENT e DO SET zzz = 1", "zzz"},

		{"CREATE PROCEDURE p(zzz INT) SET ZZZ = 1", ""},
		{"CREATE TRIGGER tr BEFORE INSERT ON t FOR EACH ROW SET NEW.zzz = 1", ""},
		{"CREATE PROCEDURE p(é INT) SET SESSION sql_mode = ''", ""},
		{"CREATE PROCEDURE p() SET @zzz = 1", ""},
		{"CREATE PROCEDURE p() SET SQL_MODE = '', NAMES utf8mb4, CHARACTER SET utf8mb4", ""},
		{"CREATE PROCEDURE p() UPDATE t SET zzz = 1", ""},

		// A name the server may hold: another release's, a plugin's, a vendor's, a
		// component's or a key cache's, and one compared without its accents.
		{"CREATE PROCEDURE p() SET tx_isolation = 'READ-COMMITTED'", ""},
		{"CREATE PROCEDURE p() SET restrict_fk_on_non_standard_key = 1", ""},
		{"CREATE PROCEDURE p() SET GLOBAL rpl_semi_sync_source_enabled = 1", ""},
		{"CREATE PROCEDURE p() SET aurora_replica_read_consistency = 'session'", ""},
		{"CREATE PROCEDURE p() SET GLOBAL validate_password.policy = 1", ""},
		{"CREATE PROCEDURE p() SET @@GLOBAL.hot.key_buffer_size = 1", ""},
		{"CREATE PROCEDURE p() SET autocommít = 1", ""},

		// Outside a stored program.
		{"SET zzz = 1", ""},
		{"UPDATE t SET zzz = 1", ""},
	} {
		list, err := parser.Parse(tc.sql)
		if err != nil {
			t.Fatalf("%s: %v", tc.sql, err)
		}
		got := ""
		if a := UnknownSystemVariable(list); a != nil {
			got = a.SystemVariable
		}
		if got != tc.want {
			t.Errorf("%s: unknown system variable %q, want %q", tc.sql, got, tc.want)
		}
	}
}
