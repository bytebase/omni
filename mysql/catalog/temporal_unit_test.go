package catalog

import (
	"context"
	"errors"
	"strings"
	"testing"

	gomysql "github.com/go-sql-driver/mysql"

	"github.com/bytebase/omni/mysql/internal/testcontainer"
)

// Stored-form fidelity for temporal-unit / keyword-argument positions.
//
// Every case's `stored` string is a live-engine SHOW CREATE VIEW readback
// (oracle 8.0.32 :13306 + 5.7.25 :13307 — the two agree on every form
// here). LoadSDL of the stored form must regenerate EXACTLY the stored
// form: any drift (a backtick-quoted unit, a lost keyword form) produces
// CREATE VIEW DDL the engine rejects with error 1064 — the sys-schema
// dogfood bug this file pins: timestampdiff(`SECOND`,...) fails to apply
// while the engine stores timestampdiff(SECOND,...) bare.
func TestTemporalUnitStoredFormRoundTrip(t *testing.T) {
	cases := []struct{ id, stored string }{
		// TIMESTAMPDIFF: unit stays bare UPPERCASE, args joined without spaces.
		{"tsdiff-microsecond", "select timestampdiff(MICROSECOND,'2020-01-01','2021-01-01') AS `x`"},
		{"tsdiff-second", "select timestampdiff(SECOND,'2020-01-01','2021-01-01') AS `x`"},
		{"tsdiff-minute", "select timestampdiff(MINUTE,'2020-01-01','2021-01-01') AS `x`"},
		{"tsdiff-hour", "select timestampdiff(HOUR,'2020-01-01','2021-01-01') AS `x`"},
		{"tsdiff-day", "select timestampdiff(DAY,'2020-01-01','2021-01-01') AS `x`"},
		{"tsdiff-week", "select timestampdiff(WEEK,'2020-01-01','2021-01-01') AS `x`"},
		{"tsdiff-month", "select timestampdiff(MONTH,'2020-01-01','2021-01-01') AS `x`"},
		{"tsdiff-quarter", "select timestampdiff(QUARTER,'2020-01-01','2021-01-01') AS `x`"},
		{"tsdiff-year", "select timestampdiff(YEAR,'2020-01-01','2021-01-01') AS `x`"},
		// The sys.innodb_lock_waits shape: column refs + now() as arguments.
		{"tsdiff-column-args", "select timestampdiff(SECOND,`t`.`created`,now()) AS `x` from `t`"},
		// Nested interval arithmetic inside a timestampdiff argument.
		{"tsdiff-nested-interval", "select timestampdiff(SECOND,(now() - interval 1 day),now()) AS `x`"},
		// INTERVAL arithmetic: lowercase unit, value parenthesized when non-literal.
		{"interval-plus", "select ('2020-01-01' + interval 1 second) AS `x`"},
		{"interval-minus", "select ('2020-01-01' - interval 1 day) AS `x`"},
		{"interval-compound", "select ('2020-01-01' + interval '1:1' day_hour) AS `x`"},
		{"interval-expr-value", "select (now() + interval (1 + 1) day) AS `x`"},
		{"interval-neg-value", "select ('2020-01-01' + interval -(5) day) AS `x`"},
		// EXTRACT: lowercase unit, simple and compound.
		{"extract-microsecond", "select extract(microsecond from '2020-01-01 10:20:30') AS `x`"},
		{"extract-second", "select extract(second from '2020-01-01 10:20:30') AS `x`"},
		{"extract-minute", "select extract(minute from '2020-01-01 10:20:30') AS `x`"},
		{"extract-hour", "select extract(hour from '2020-01-01 10:20:30') AS `x`"},
		{"extract-day", "select extract(day from '2020-01-01 10:20:30') AS `x`"},
		{"extract-week", "select extract(week from '2020-01-01 10:20:30') AS `x`"},
		{"extract-month", "select extract(month from '2020-01-01 10:20:30') AS `x`"},
		{"extract-quarter", "select extract(quarter from '2020-01-01 10:20:30') AS `x`"},
		{"extract-year", "select extract(year from '2020-01-01 10:20:30') AS `x`"},
		{"extract-second-microsecond", "select extract(second_microsecond from '2020-01-01 10:20:30') AS `x`"},
		{"extract-minute-microsecond", "select extract(minute_microsecond from '2020-01-01 10:20:30') AS `x`"},
		{"extract-minute-second", "select extract(minute_second from '2020-01-01 10:20:30') AS `x`"},
		{"extract-hour-microsecond", "select extract(hour_microsecond from '2020-01-01 10:20:30') AS `x`"},
		{"extract-hour-second", "select extract(hour_second from '2020-01-01 10:20:30') AS `x`"},
		{"extract-hour-minute", "select extract(hour_minute from '2020-01-01 10:20:30') AS `x`"},
		{"extract-day-microsecond", "select extract(day_microsecond from '2020-01-01 10:20:30') AS `x`"},
		{"extract-day-second", "select extract(day_second from '2020-01-01 10:20:30') AS `x`"},
		{"extract-day-minute", "select extract(day_minute from '2020-01-01 10:20:30') AS `x`"},
		{"extract-day-hour", "select extract(day_hour from '2020-01-01 10:20:30') AS `x`"},
		{"extract-year-month", "select extract(year_month from '2020-01-01 10:20:30') AS `x`"},
		// GET_FORMAT: bare UPPERCASE type, and a space after its comma.
		{"get-format-date", "select get_format(DATE, 'USA') AS `x`"},
		{"get-format-time", "select get_format(TIME, 'USA') AS `x`"},
		{"get-format-datetime", "select get_format(DATETIME, 'USA') AS `x`"},
		// WEIGHT_STRING: plain, AS CHAR(n), and the desugared AS BINARY cast
		// form.
		{"weight-string-plain", "select weight_string('ab') AS `x`"},
		{"weight-string-as-char", "select weight_string('ab' as char(4)) AS `x`"},
		{"weight-string-cast-binary", "select weight_string(cast('ab' as char(4) charset binary)) AS `x`"},
		// TRIM: directional and the direction-less remstr FROM form.
		{"trim-both", "select trim(both 'x' from 'xax') AS `x`"},
		{"trim-leading", "select trim(leading 'x' from 'xax') AS `x`"},
		{"trim-trailing", "select trim(trailing 'x' from 'xax') AS `x`"},
		{"trim-remstr-from", "select trim(' x' from 'axa') AS `x`"},
		{"trim-plain", "select trim(' a ') AS `x`"},
		// SUBSTRING: engine stores the comma form under the substr name.
		{"substr-comma", "select substr('abcd',2,2) AS `x`"},
	}
	for _, tc := range cases {
		t.Run(tc.id, func(t *testing.T) {
			sdl := "CREATE DATABASE d;\nUSE d;\n" +
				"CREATE TABLE `t` (`id` int NOT NULL, `created` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP, PRIMARY KEY (`id`)) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;\n" +
				"CREATE OR REPLACE VIEW `v` AS " + tc.stored + ";\n"
			cat, err := LoadSDL(sdl)
			if err != nil {
				t.Fatalf("LoadSDL(stored form) failed: %v", err)
			}
			v := cat.GetDatabase("d").Views["v"]
			if v == nil {
				t.Fatal("view not loaded")
			}
			// tc.stored is what SHOW CREATE VIEW writes in a session in d.
			if got := v.bodyInSession("d"); got != tc.stored {
				t.Errorf("stored form not a fixed point:\n  stored: %s\n  omni:   %s", tc.stored, got)
			}
		})
	}
}

// User-declared forms must canonicalize to the engine's stored form, so a
// no-op SDL diff against a live readback stays empty. Every `want` string is
// an oracle readback (8.0.32 + 5.7.25 agree): the date-arithmetic function
// family is stored as INTERVAL arithmetic, units are case-folded, SQL_TSI_
// synonyms are folded, and GET_FORMAT(TIMESTAMP,...) stores as DATETIME.
func TestTemporalUnitUserFormCanonicalization(t *testing.T) {
	cases := []struct{ id, user, want string }{
		{"timestampadd", "select TIMESTAMPADD(HOUR, 1, '2020-01-01') AS `x`", "select ('2020-01-01' + interval 1 hour) AS `x`"},
		{"timestampadd-sql-tsi", "select TIMESTAMPADD(SQL_TSI_HOUR, 1, '2020-01-01') AS `x`", "select ('2020-01-01' + interval 1 hour) AS `x`"},
		{"date-add", "select DATE_ADD('2020-01-01', INTERVAL 1 DAY) AS `x`", "select ('2020-01-01' + interval 1 day) AS `x`"},
		{"date-sub", "select DATE_SUB('2020-01-01', INTERVAL 1 DAY) AS `x`", "select ('2020-01-01' - interval 1 day) AS `x`"},
		{"date-add-compound", "select DATE_ADD('2020-01-01', INTERVAL '1:1' DAY_HOUR) AS `x`", "select ('2020-01-01' + interval '1:1' day_hour) AS `x`"},
		{"date-add-expr-count", "select DATE_ADD('2020-01-01', INTERVAL 2*3 HOUR) AS `x`", "select ('2020-01-01' + interval (2 * 3) hour) AS `x`"},
		{"adddate-interval", "select ADDDATE('2020-01-01', INTERVAL 1 DAY) AS `x`", "select ('2020-01-01' + interval 1 day) AS `x`"},
		{"adddate-days", "select ADDDATE('2020-01-01', 31) AS `x`", "select ('2020-01-01' + interval 31 day) AS `x`"},
		{"adddate-negative-days", "select ADDDATE('2020-01-01', -5) AS `x`", "select ('2020-01-01' + interval -(5) day) AS `x`"},
		{"subdate-interval", "select SUBDATE('2020-01-01', INTERVAL 1 DAY) AS `x`", "select ('2020-01-01' - interval 1 day) AS `x`"},
		{"subdate-days", "select SUBDATE('2020-01-01', 31) AS `x`", "select ('2020-01-01' - interval 31 day) AS `x`"},
		{"nested-date-add", "select DATE_ADD(DATE_ADD('2020-01-01', INTERVAL 1 DAY), INTERVAL 1 HOUR) AS `x`", "select (('2020-01-01' + interval 1 day) + interval 1 hour) AS `x`"},
		{"bare-interval", "select NOW() + INTERVAL 1 DAY AS `x`", "select (now() + interval 1 day) AS `x`"},
		{"interval-first-commutes", "select INTERVAL 1 DAY + NOW() AS `x`", "select (now() + interval 1 day) AS `x`"},
		{"interval-sql-tsi", "select NOW() + INTERVAL 1 SQL_TSI_DAY AS `x`", "select (now() + interval 1 day) AS `x`"},
		{"tsdiff-lowercase-unit", "select timestampdiff(second,'2020-01-01','2021-01-01') AS `x`", "select timestampdiff(SECOND,'2020-01-01','2021-01-01') AS `x`"},
		{"tsdiff-sql-tsi", "select timestampdiff(SQL_TSI_SECOND,'2020-01-01','2021-01-01') AS `x`", "select timestampdiff(SECOND,'2020-01-01','2021-01-01') AS `x`"},
		{"get-format-lowercase", "select get_format(date,'USA') AS `x`", "select get_format(DATE, 'USA') AS `x`"},
		{"get-format-timestamp", "select GET_FORMAT(TIMESTAMP,'USA') AS `x`", "select get_format(DATETIME, 'USA') AS `x`"},
		{"extract-uppercase-unit", "select EXTRACT(DAY_HOUR FROM '2020-01-01 10:20:30') AS `x`", "select extract(day_hour from '2020-01-01 10:20:30') AS `x`"},
		{"extract-sql-tsi", "select EXTRACT(SQL_TSI_DAY FROM '2020-01-01') AS `x`", "select extract(day from '2020-01-01') AS `x`"},
		{"weight-string-as-binary", "select WEIGHT_STRING('ab' AS BINARY(4)) AS `x`", "select weight_string(cast('ab' as char(4) charset binary)) AS `x`"},
		// CAST/CONVERT to BINARY(n) desugar to the engine-stored
		// char-charset-binary form in every expression position
		// (oracle 8.0.32 + 5.7.25).
		{"cast-as-binary", "select CAST('ab' AS BINARY(4)) AS `x`", "select cast('ab' as char(4) charset binary) AS `x`"},
		{"cast-as-binary-nolen", "select CAST('ab' AS BINARY) AS `x`", "select cast('ab' as char charset binary) AS `x`"},
		{"convert-binary", "select CONVERT('ab', BINARY(4)) AS `x`", "select cast('ab' as char(4) charset binary) AS `x`"},
		{"substring-from-for", "select SUBSTRING('abcd' FROM 2 FOR 2) AS `x`", "select substr('abcd',2,2) AS `x`"},
		// A schema-qualified name is a stored function, not the builtin: its
		// arguments are ordinary expressions and the qualifier must survive
		// deparse (regression: the GET_FORMAT deparse special case must not
		// swallow `mydb`.). The unquoted qualified rendering below is omni's
		// long-standing form for ALL qualified functions — the engine stores
		// them backticked (oracle 8.0.32), a separate pre-existing gap.
		{"qualified-get-format", "select `mydb`.`get_format`('a','b') AS `x`", "select mydb.get_format('a','b') AS `x`"},
		{"qualified-timestampdiff", "select `mydb`.`timestampdiff`(`c`,'a','b') AS `x` from (select 1 AS `c`) `d`", "select mydb.timestampdiff(`d`.`c`,'a','b') AS `x` from (select 1 AS `c`) `d`"},
	}
	for _, tc := range cases {
		t.Run(tc.id, func(t *testing.T) {
			sdl := "CREATE DATABASE d;\nUSE d;\nCREATE OR REPLACE VIEW `v` AS " + tc.user + ";\n"
			cat, err := LoadSDL(sdl)
			if err != nil {
				t.Fatalf("LoadSDL(user form) failed: %v", err)
			}
			v := cat.GetDatabase("d").Views["v"]
			if v == nil {
				t.Fatal("view not loaded")
			}
			if v.Definition != tc.want {
				t.Errorf("user form not canonicalized to the stored form:\n  user: %s\n  want: %s\n  omni: %s", tc.user, tc.want, v.Definition)
			}
		})
	}
}

// Generated-column bodies and functional indexes are rendered by their own
// printers (nodeToSQLGenerated / the index-expression path), which must emit
// the same engine-stored forms as view bodies. Every `stored` fragment below
// is a live SHOW CREATE TABLE readback (oracle 8.0.32): a lost case there
// renders `(?)` and the CREATE TABLE fails to apply.
func TestTemporalUnitGeneratedColumnRoundTrip(t *testing.T) {
	sdl := "CREATE DATABASE d;\nUSE d;\n" +
		"CREATE TABLE `fi` (\n" +
		"  `a` datetime DEFAULT NULL,\n" +
		"  `b` datetime DEFAULT NULL,\n" +
		"  KEY `idx` ((timestampdiff(SECOND,`a`,`b`)))\n" +
		") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;\n" +
		"CREATE TABLE `g` (\n" +
		"  `a` datetime DEFAULT NULL,\n" +
		"  `s` varchar(10) DEFAULT NULL,\n" +
		"  `c1` int GENERATED ALWAYS AS (timestampdiff(SECOND,`a`,`a`)) VIRTUAL,\n" +
		"  `c2` int GENERATED ALWAYS AS (extract(day_hour from `a`)) VIRTUAL,\n" +
		"  `c3` datetime GENERATED ALWAYS AS ((`a` + interval 1 day)) VIRTUAL,\n" +
		"  `c4` int GENERATED ALWAYS AS (abs(-(5))) VIRTUAL,\n" +
		"  `c5` varbinary(16) GENERATED ALWAYS AS (weight_string(`s` as char(4))) VIRTUAL,\n" +
		"  `c6` varbinary(16) GENERATED ALWAYS AS (weight_string(cast(`s` as char(4) charset binary))) VIRTUAL,\n" +
		"  `c7` char(4) GENERATED ALWAYS AS (cast(`a` as char(4) charset latin1)) VIRTUAL,\n" +
		"  `c8` int GENERATED ALWAYS AS (cast(`s` as signed)) VIRTUAL\n" +
		") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;\n"
	cat, err := LoadSDL(sdl)
	if err != nil {
		t.Fatalf("LoadSDL failed: %v", err)
	}
	cat2, err := LoadSDL(sdl)
	if err != nil {
		t.Fatalf("LoadSDL (second) failed: %v", err)
	}
	if d := Diff(cat, cat2); !d.IsEmpty() {
		t.Errorf("self-diff not empty")
	}
	plan := GenerateMigration(New(), cat, Diff(New(), cat))
	sql := plan.SQL()
	if strings.Contains(sql, "(?)") {
		t.Errorf("generated plan contains the (?) placeholder — an expression node is missing from the generated-column renderer:\n%s", sql)
	}
	for _, want := range []string{
		"(timestampdiff(SECOND,`a`,`a`))",
		"(extract(day_hour from `a`))",
		"((`a` + interval 1 day))",
		"(abs(-(5)))",
		"(weight_string(`s` as char(4)))",
		"(weight_string(cast(`s` as char(4) charset binary)))",
		"(cast(`a` as char(4) charset latin1))",
		"(cast(`s` as signed))",
		"((timestampdiff(SECOND,`a`,`b`)))",
	} {
		if !strings.Contains(sql, want) {
			t.Errorf("generated plan missing the engine-stored fragment %q:\n%s", want, sql)
		}
	}
}

// View-column nullability must propagate through the new expression nodes the
// same way it does through the plain function-call path: WEIGHT_STRING(nc AS
// CHAR(4)) over a nullable column is a nullable view column (oracle 8.0.32:
// IS_NULLABLE=YES). (The engine additionally reports YES for most functions
// even over NOT NULL columns — upper(nn) included — a long-standing,
// platform-wide inference divergence that predates these nodes.)
func TestTemporalUnitViewColumnNullability(t *testing.T) {
	sdl := "CREATE DATABASE d;\nUSE d;\n" +
		"CREATE TABLE `t` (`nc` varchar(10) DEFAULT NULL, `nn` varchar(10) NOT NULL, `dt` datetime DEFAULT NULL);\n" +
		"CREATE VIEW `v` AS select weight_string(`nc` as char(4)) AS `w1`, weight_string(`nn` as char(4)) AS `w2`, weight_string(`nc` as binary(4)) AS `w3`, cast(`nc` as char(4)) AS `c1`, extract(day from `dt`) AS `e1`, (`dt` + interval 1 day) AS `i1` from `t`;\n"
	cat, err := LoadSDL(sdl)
	if err != nil {
		t.Fatalf("LoadSDL failed: %v", err)
	}
	v := cat.GetDatabase("d").Views["v"]
	if v == nil {
		t.Fatal("view not loaded")
	}
	want := map[string]bool{
		"w1": true,  // nullable column through WEIGHT_STRING AS CHAR
		"w2": false, // arg-propagation parity with the plain function path
		"w3": true,  // nullable column through the AS BINARY cast desugar
		"c1": true,  // nullable column through a plain CAST
		"e1": true,  // nullable column through EXTRACT
		"i1": true,  // nullable column through INTERVAL arithmetic
	}
	seen := 0
	for _, col := range v.ColumnMetadata {
		expect, ok := want[col.Name]
		if !ok {
			continue
		}
		seen++
		if col.Nullable != expect {
			t.Errorf("view column %s: Nullable = %v, want %v", col.Name, col.Nullable, expect)
		}
	}
	if seen != len(want) {
		t.Errorf("only %d of %d expected view columns had metadata", seen, len(want))
	}
}

// Functional-index validation must see through the new expression nodes: the
// engine rejects a nondeterministic function anywhere in the index expression
// with error 3758 (oracle 8.0.32), including wrapped in WEIGHT_STRING/EXTRACT/
// INTERVAL forms, while the deterministic column-based forms are accepted.
func TestTemporalUnitFunctionalIndexValidation(t *testing.T) {
	hdr := "CREATE DATABASE d;\nUSE d;\n"
	rejected := []struct{ id, ddl string }{
		{"weight-string-now", hdr + "CREATE TABLE t (s VARCHAR(10), KEY ((weight_string(now() as char(4)))));"},
		{"extract-now", hdr + "CREATE TABLE t (a DATETIME, KEY ((extract(day from now()))));"},
		{"interval-now", hdr + "CREATE TABLE t (a DATETIME, KEY ((a + interval (day(now())) day)));"},
	}
	for _, tc := range rejected {
		t.Run(tc.id, func(t *testing.T) {
			if _, err := LoadSDL(tc.ddl); err == nil {
				t.Errorf("expected functional-index rejection (engine: error 3758), got success")
			}
		})
	}
	// extract over a column is deterministic and accepted by the engine.
	if _, err := LoadSDL(hdr + "CREATE TABLE t (a DATETIME, KEY ((extract(day from a))));"); err != nil {
		t.Errorf("extract-over-column functional index should load (engine accepts): %v", err)
	}
}

// The engine rejects malformed keyword arguments with error 1064; the parser
// must reject them too rather than mis-parse them as identifiers. The
// quoted-unit case is the inverse of the dogfood bug: timestampdiff(`SECOND`,...)
// is NOT valid MySQL (oracle 8.0.32 + 5.7.25).
func TestTemporalUnitParserRejections(t *testing.T) {
	cases := []struct{ id, body string }{
		{"tsdiff-quoted-unit", "select timestampdiff(`SECOND`,'2020-01-01','2021-01-01') AS `x`"},
		{"tsdiff-string-unit", "select timestampdiff('SECOND','2020-01-01','2021-01-01') AS `x`"},
		{"tsdiff-compound-unit", "select timestampdiff(DAY_HOUR,'2020-01-01','2021-01-01') AS `x`"},
		{"tsdiff-sql-tsi-microsecond", "select timestampdiff(SQL_TSI_MICROSECOND,'2020-01-01','2021-01-01') AS `x`"},
		{"get-format-year", "select get_format(YEAR,'USA') AS `x`"},
		{"get-format-string", "select get_format('DATE','USA') AS `x`"},
		{"extract-quoted-unit", "select extract(`day` from '2020-01-01') AS `x`"},
		// WEIGHT_STRING grammar edges the engine rejects with 1064
		// (oracle 8.0.32 + 5.7.25): a zero AS length.
		{"weight-string-as-char-0", "select weight_string('ab' as char(0)) AS `x`"},
		{"weight-string-as-binary-0", "select weight_string('ab' as binary(0)) AS `x`"},
	}
	cases = append(cases, weightStringLevelBodies...)
	for _, tc := range cases {
		t.Run(tc.id, func(t *testing.T) {
			sdl := "CREATE DATABASE d;\nUSE d;\nCREATE VIEW `v` AS " + tc.body + ";\n"
			if _, err := LoadSDL(sdl); err == nil {
				t.Errorf("expected parse error (engine rejects with 1064), got success for: %s", tc.body)
			} else if !strings.Contains(err.Error(), "line") {
				t.Logf("rejected (as expected): %v", err)
			}
		})
	}
}

// weightStringLevelBodies are view bodies that use WEIGHT_STRING's LEVEL
// clause. MySQL 5.7 took the clause and stored a level list; MySQL 8.0
// removed it from the grammar (the WEIGHT_STRING_SYM arms of
// function_call_conflict in sql_yacc.yy), so each body is a 1064 on the engine
// and a parse error here. TestWeightStringLevelRejectedByMySQL holds the list
// to the server.
var weightStringLevelBodies = []struct{ id, body string }{
	{"weight-string-level", "select weight_string('ab' level 1) AS `x`"},
	{"weight-string-level-0", "select weight_string('ab' level 0) AS `x`"},
	{"weight-string-level-asc", "select weight_string('ab' level 1 asc) AS `x`"},
	{"weight-string-level-desc", "select weight_string('ab' level 1 desc) AS `x`"},
	{"weight-string-level-reverse", "select weight_string('ab' level 1 reverse) AS `x`"},
	{"weight-string-level-desc-reverse", "select weight_string('ab' level 1 desc reverse) AS `x`"},
	{"weight-string-level-reverse-desc", "select weight_string('ab' level 1 reverse desc) AS `x`"},
	{"weight-string-level-list", "select weight_string('ab' level 1, 2) AS `x`"},
	{"weight-string-level-range", "select weight_string('ab' level 1 - 2) AS `x`"},
	{"weight-string-as-char-level", "select weight_string('ab' as char(4) level 1) AS `x`"},
	{"weight-string-as-binary-level", "select weight_string('ab' as binary(4) level 1) AS `x`"},
}

// TestWeightStringLevelRejectedByMySQL runs each LEVEL body on MySQL 8.0 as
// the CREATE VIEW the catalog would load, and requires a 1064 from the server
// and an error from LoadSDL. The same view without LEVEL is the control: the
// server creates it and LoadSDL loads it.
func TestWeightStringLevelRejectedByMySQL(t *testing.T) {
	ctx := context.Background()
	d := testcontainer.OpenDatabase(t, "mysql_catalog_weight_string_level")
	createView := func(body string) string { return "CREATE OR REPLACE VIEW `v` AS " + body }
	load := func(body string) error {
		_, err := LoadSDL("CREATE DATABASE d;\nUSE d;\n" + createView(body) + ";\n")
		return err
	}

	t.Run("control", func(t *testing.T) {
		const body = "select weight_string('ab' as char(4)) AS `x`"
		if _, err := d.ExecContext(ctx, createView(body)); err != nil {
			t.Errorf("server refused the view without LEVEL: %v", err)
		}
		if err := load(body); err != nil {
			t.Errorf("LoadSDL refused the view without LEVEL: %v", err)
		}
	})
	for _, tc := range weightStringLevelBodies {
		t.Run(tc.id, func(t *testing.T) {
			_, err := d.ExecContext(ctx, createView(tc.body))
			var myErr *gomysql.MySQLError
			if !errors.As(err, &myErr) || myErr.Number != 1064 {
				t.Errorf("server answered %v, want 1064 for: %s", err, tc.body)
			}
			if err := load(tc.body); err == nil {
				t.Errorf("LoadSDL accepts: %s", tc.body)
			}
		})
	}
}

// The charset the engine stores for a charset-less CHAR cast is the
// CONNECTION charset of the creating session, while an EXPLICIT CHARACTER SET
// survives readback distinctly (oracle 8.0.32: explicit latin1 under a
// utf8mb4 session reads back charset latin1, and the same charset-less cast
// stores latin1 or utf8mb4 depending only on the session). The comparison
// therefore uses WILDCARD semantics: a charset-less user cast matches any
// stored connection charset (no phantom diff), but an explicit
// latin1 -> utf8mb4 change stays a REAL diff (hiding it would suppress a real
// migration), and "charset binary" (the AS BINARY desugar) stays a distinct
// type in every direction.
func TestGeneratedCastCharsetComparison(t *testing.T) {
	hdr := "CREATE DATABASE d;\nUSE d;\n"
	mk := func(expr string) string {
		return hdr + "CREATE TABLE `g` (`s` varchar(10), `c` char(4) GENERATED ALWAYS AS (" + expr + ") VIRTUAL);\n"
	}
	omitted := mk("CAST(`s` AS CHAR(4))")
	expLatin := mk("cast(`s` as char(4) charset latin1)")
	expUtf := mk("cast(`s` as char(4) charset utf8mb4)")
	binform := mk("cast(`s` as char(4) charset binary)")
	load := func(sdl string) *Catalog {
		c, err := LoadSDL(sdl)
		if err != nil {
			t.Fatalf("LoadSDL failed: %v", err)
		}
		return c
	}
	cases := []struct {
		id    string
		a, b  string
		empty bool
	}{
		{"omitted-vs-stored-utf8mb4", omitted, expUtf, true},
		{"omitted-vs-stored-latin1", omitted, expLatin, true},
		{"stored-utf8mb4-vs-omitted", expUtf, omitted, true},
		{"explicit-latin1-vs-explicit-utf8mb4", expLatin, expUtf, false},
		{"omitted-vs-binary", omitted, binform, false},
		{"explicit-utf8mb4-vs-binary", expUtf, binform, false},
	}
	for _, tc := range cases {
		t.Run(tc.id, func(t *testing.T) {
			d := Diff(load(tc.a), load(tc.b))
			if d.IsEmpty() != tc.empty {
				t.Errorf("diff empty = %v, want %v", d.IsEmpty(), tc.empty)
			}
		})
	}
}

// Generated expressions are stored by the engine in resolver-rewritten form,
// identical to view bodies (oracle 8.0.32: AS (TIMESTAMPADD(HOUR,1,a)) stores
// as ((`a` + interval 1 hour)), AS (NOT a) as ((0 = `a`)), AS (CAST(s AS
// BINARY(4))) as (cast(`s` as char(4) charset binary))). User-declared SDL
// must canonicalize to those stored forms, and the stored forms must be
// fixed points.
func TestGeneratedColumnRewriteCanonicalization(t *testing.T) {
	hdr := "CREATE DATABASE d;\nUSE d;\n"
	user := hdr + "CREATE TABLE `t` (`a` datetime, `n` int, `s` varchar(10)," +
		" `c1` datetime GENERATED ALWAYS AS (TIMESTAMPADD(HOUR, 1, `a`)) VIRTUAL," +
		" `c2` datetime GENERATED ALWAYS AS (DATE_ADD(`a`, INTERVAL 1 DAY)) VIRTUAL," +
		" `c3` int GENERATED ALWAYS AS (NOT `n`) VIRTUAL," +
		" `c4` varbinary(8) GENERATED ALWAYS AS (CAST(`s` AS BINARY(4))) VIRTUAL," +
		" `c5` varbinary(20) GENERATED ALWAYS AS (CAST(`s` AS BINARY)) VIRTUAL);\n"
	stored := hdr + "CREATE TABLE `t` (`a` datetime DEFAULT NULL, `n` int DEFAULT NULL, `s` varchar(10) DEFAULT NULL," +
		" `c1` datetime GENERATED ALWAYS AS ((`a` + interval 1 hour)) VIRTUAL," +
		" `c2` datetime GENERATED ALWAYS AS ((`a` + interval 1 day)) VIRTUAL," +
		" `c3` int GENERATED ALWAYS AS ((0 = `n`)) VIRTUAL," +
		" `c4` varbinary(8) GENERATED ALWAYS AS (cast(`s` as char(4) charset binary)) VIRTUAL," +
		" `c5` varbinary(20) GENERATED ALWAYS AS (cast(`s` as char charset binary)) VIRTUAL);\n"
	cu, err := LoadSDL(user)
	if err != nil {
		t.Fatalf("LoadSDL(user) failed: %v", err)
	}
	cs, err := LoadSDL(stored)
	if err != nil {
		t.Fatalf("LoadSDL(stored) failed: %v", err)
	}
	if d := Diff(cu, cs); !d.IsEmpty() {
		t.Errorf("user forms must canonicalize to the engine-stored rewritten forms (diff not empty)")
	}
	if d := Diff(cs, cu); !d.IsEmpty() {
		t.Errorf("reverse direction not empty")
	}
	plan := GenerateMigration(New(), cu, Diff(New(), cu))
	sql := plan.SQL()
	for _, want := range []string{
		"((`a` + interval 1 hour))",
		"((`a` + interval 1 day))",
		"((0 = `n`))",
		"(cast(`s` as char(4) charset binary))",
		"(cast(`s` as char charset binary))",
	} {
		if !strings.Contains(sql, want) {
			t.Errorf("generated plan missing engine-stored fragment %q:\n%s", want, sql)
		}
	}
}
