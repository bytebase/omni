package catalog

import (
	"database/sql"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/bytebase/omni/enginetest"
	"github.com/bytebase/omni/pg/internal/testcontainer"
)

// gucReleases are the pin roles of the releases guc_settings.tsv holds.
var gucReleases = []struct {
	role    string
	release int
}{{"pg12", 12}, {"pg13", 13}, {"pg14", 14}, {"pg15", 15}, {"pg16", 16}, {"pg17", 17}, {"pg18", 18}}

// gucProbeFunctions are what gucSettingsQuery calls, in the session's
// temporary schema. guc_set sets a parameter to a value for the rest of a
// subtransaction it then rolls back, and returns what SHOW wrote, or NULL
// when the SET failed. guc_fn sets it on a function, as ALTER FUNCTION ...
// SET does, and returns the function's configuration item or the error.
var gucProbeFunctions = []string{
	`CREATE FUNCTION pg_temp.guc_set(n text, v text) RETURNS text LANGUAGE plpgsql AS $f$
DECLARE r text;
BEGIN
  BEGIN
    EXECUTE format('SET LOCAL %I = %s', n, v);
    r := current_setting(n);
    RAISE EXCEPTION USING ERRCODE = 'OMNI0';
  EXCEPTION WHEN SQLSTATE 'OMNI0' THEN NULL;
    WHEN OTHERS THEN r := NULL;
  END;
  RETURN r;
END $f$`,
	`CREATE FUNCTION pg_temp.guc_dummy() RETURNS int LANGUAGE sql AS 'SELECT 1'`,
	`CREATE FUNCTION pg_temp.guc_fn(n text, v text) RETURNS text LANGUAGE plpgsql AS $f$
DECLARE r text;
BEGIN
  BEGIN
    EXECUTE format('ALTER FUNCTION pg_temp.guc_dummy() SET %I = %s', n, v);
    SELECT proconfig[1] INTO r FROM pg_proc WHERE oid = 'pg_temp.guc_dummy'::regproc;
    RAISE EXCEPTION USING ERRCODE = 'OMNI0';
  EXCEPTION WHEN SQLSTATE 'OMNI0' THEN NULL;
    WHEN OTHERS THEN r := SQLSTATE || ' ' || SQLERRM;
  END;
  RETURN r;
END $f$`,
}

// gucSettingsQuery reads a line of guc_settings.tsv for each parameter of
// the server, less a loaded module's (a name with a dot). pg_settings leaves
// out the six that GUC_NO_SHOW_ALL hides, which the query names with their
// type, context and bounds as guc_tables.c (guc.c before 16) defines them.
//
//   - list: a parameter SET takes a list for (GUC_LIST_INPUT) is one whose
//     function setting of two values is not refused for taking only one
//     argument; quote is one that writes them quoted (GUC_LIST_QUOTE).
//   - The spellings of an enum a superuser may set are its values and the
//     other spellings PostgreSQL's tables take for any (on, true, debug and
//     the like, from config_enum_entry), each as SET LOCAL takes it and SHOW
//     writes it. A value a check hook refuses here is kept as written.
//   - The stock value is SHOW's, but where the client set it when it
//     connected (statement_timeout, which the test's connection sets), the
//     value of the setting at boot.
const gucSettingsQuery = `WITH s AS (
  SELECT name, vartype, coalesce(unit, '') AS unit, context, coalesce(min_val, '') AS min_val, coalesce(max_val, '') AS max_val, enumvals, source, boot_val
  FROM pg_settings WHERE name NOT LIKE '%.%'
  UNION ALL
  SELECT * FROM (VALUES
    ('is_superuser', 'bool', '', 'internal', '', '', NULL::text[], 'default', 'off'),
    ('default_with_oids', 'bool', '', 'user', '', '', NULL, 'default', 'off'),
    ('ssl_renegotiation_limit', 'integer', '', 'user', '0', '0', NULL, 'default', '0'),
    ('seed', 'real', '', 'user', '-1', '1', NULL, 'default', '0'),
    ('role', 'string', '', 'user', '', '', NULL, 'default', 'none'),
    ('session_authorization', 'string', '', 'user', '', '', NULL, 'default', '')) AS hidden
), spellings AS (
  SELECT s.name, c, min(o) AS o FROM s,
    unnest(s.enumvals || ARRAY['on', 'off', 'true', 'false', 'yes', 'no', '1', '0', 'debug', 'info', 'hot_standby', 'archive']) WITH ORDINALITY AS u(c, o)
  WHERE s.vartype = 'enum' AND s.context IN ('user', 'superuser')
  GROUP BY s.name, c
), shown AS (
  SELECT p.name, p.c, p.o, pg_temp.guc_set(p.name, quote_literal(p.c)) AS d, p.c = ANY(s.enumvals) AS listed
  FROM spellings p JOIN s USING (name)
)
SELECT s.name, s.vartype, s.context, s.unit, s.min_val, s.max_val,
  CASE WHEN pg_temp.guc_fn(s.name, $$'A b', 'c'$$) ~ '^22023 SET .* takes only one argument$' THEN ''
    WHEN pg_temp.guc_fn(s.name, $$'A b', 'c'$$) LIKE '%="A b", c' THEN 'quote' ELSE 'list' END,
  CASE WHEN s.vartype <> 'enum' THEN ''
    WHEN s.context IN ('user', 'superuser') THEN
      (SELECT string_agg(CASE WHEN d IS NULL OR d = c THEN c ELSE c || '>' || d END, ',' ORDER BY o)
       FROM shown WHERE shown.name = s.name AND (d IS NOT NULL OR listed))
    ELSE array_to_string(s.enumvals, ',') END,
  CASE WHEN s.source = 'client' THEN pg_temp.guc_set(s.name, quote_literal(s.boot_val)) ELSE current_setting(s.name) END
FROM s ORDER BY lower(s.name)`

// TestConfigurationParameters holds guc_settings.tsv to what each release's
// pinned server says of its configuration parameters (gucSettingsQuery). A
// recording writes the file.
func TestConfigurationParameters(t *testing.T) {
	type line struct {
		release int
		fields  string // every field but the releases
	}
	byName := map[string][]line{}
	for _, r := range gucReleases {
		db := testcontainer.OpenRole(t, r.role)
		for _, f := range gucProbeFunctions {
			if _, err := db.Exec(f); err != nil {
				t.Fatalf("%s: %v", r.role, err)
			}
		}
		rows, err := db.Query(gucSettingsQuery)
		if err != nil {
			t.Fatalf("%s: %v", r.role, err)
		}
		for rows.Next() {
			var f [9]sql.NullString
			if err := rows.Scan(&f[0], &f[1], &f[2], &f[3], &f[4], &f[5], &f[6], &f[7], &f[8]); err != nil {
				t.Fatalf("%s: %v", r.role, err)
			}
			fields := make([]string, len(f))
			for i, v := range f {
				if strings.ContainsAny(v.String, "\t\n") {
					t.Fatalf("%s: %s holds a tab or a newline: %q", r.role, f[0].String, v.String)
				}
				fields[i] = v.String
			}
			byName[f[0].String] = append(byName[f[0].String], line{r.release, strings.Join(fields, "\t")})
		}
		if err := rows.Err(); err != nil {
			t.Fatalf("%s: %v", r.role, err)
		}
		rows.Close()
	}
	names := make([]string, 0, len(byName))
	for name := range byName {
		names = append(names, name)
	}
	slices.SortFunc(names, func(a, b string) int { return strings.Compare(gucKey(a), gucKey(b)) })
	var b strings.Builder
	for _, name := range names {
		lines := byName[name]
		for i := 0; i < len(lines); {
			j := i
			for j+1 < len(lines) && lines[j+1].release == lines[j].release+1 && lines[j+1].fields == lines[i].fields {
				j++
			}
			releases := fmt.Sprint(lines[i].release)
			if j > i {
				releases += fmt.Sprintf("-%d", lines[j].release)
			}
			fmt.Fprintf(&b, "%s\t%s\n", releases, lines[i].fields)
			i = j + 1
		}
	}
	got := b.String()
	if got == gucSettingsTSV {
		return
	}
	if mode, err := enginetest.RunMode(); err == nil && mode == enginetest.ModeRecord {
		if err := os.WriteFile("guc_settings.tsv", []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	t.Errorf("guc_settings.tsv is not what the servers answer; record it with OMNI_RECORD=1 go test ./pg/catalog/ -run '^TestConfigurationParameters$'")
}

// gucValueProbeFunctions are what TestConfigurationParameterValues calls:
// guc_try sets a parameter for the rest of a subtransaction it then rolls
// back and returns ok: and what SHOW writes, or err: and the SQLSTATE;
// guc_func sets it on a function (ALTER FUNCTION ... SET) and returns the
// function's configuration item or the error; and guc_current runs a
// statement and sets the parameter in the session first, when it is given
// them, then freezes it on a function with SET ... FROM CURRENT.
var gucValueProbeFunctions = []string{
	`CREATE FUNCTION pg_temp.guc_dummy() RETURNS int LANGUAGE sql AS 'SELECT 1'`,
	`CREATE FUNCTION pg_temp.guc_try(n text, v text) RETURNS text LANGUAGE plpgsql AS $f$
DECLARE r text;
BEGIN
  BEGIN
    EXECUTE format('SET LOCAL %I = %s', n, v);
    r := 'ok:' || current_setting(n);
    RAISE EXCEPTION USING ERRCODE = 'OMNI0';
  EXCEPTION WHEN SQLSTATE 'OMNI0' THEN NULL;
    WHEN OTHERS THEN r := 'err:' || SQLSTATE;
  END;
  RETURN r;
END $f$`,
	`CREATE FUNCTION pg_temp.guc_func(n text, v text) RETURNS text LANGUAGE plpgsql AS $f$
DECLARE r text;
BEGIN
  BEGIN
    EXECUTE format('ALTER FUNCTION pg_temp.guc_dummy() SET %I = %s', n, v);
    SELECT 'ok:' || proconfig[1] INTO r FROM pg_proc WHERE oid = 'pg_temp.guc_dummy'::regproc;
    RAISE EXCEPTION USING ERRCODE = 'OMNI0';
  EXCEPTION WHEN SQLSTATE 'OMNI0' THEN NULL;
    WHEN OTHERS THEN r := 'err:' || SQLSTATE;
  END;
  RETURN r;
END $f$`,
	`CREATE FUNCTION pg_temp.guc_current(n text, v text, pre text) RETURNS text LANGUAGE plpgsql AS $f$
DECLARE r text;
BEGIN
  BEGIN
    IF pre IS NOT NULL THEN
      EXECUTE pre;
    END IF;
    IF v IS NOT NULL THEN
      EXECUTE format('SET LOCAL %I = %s', n, v);
    END IF;
    EXECUTE format('ALTER FUNCTION pg_temp.guc_dummy() SET %I FROM CURRENT', n);
    SELECT 'ok:' || proconfig[1] INTO r FROM pg_proc WHERE oid = 'pg_temp.guc_dummy'::regproc;
    RAISE EXCEPTION USING ERRCODE = 'OMNI0';
  EXCEPTION WHEN SQLSTATE 'OMNI0' THEN NULL;
    WHEN OTHERS THEN r := 'err:' || SQLSTATE;
  END;
  RETURN r;
END $f$`,
}

// gucProbe is a parameter and a value, written as SET's argument list, that
// TestConfigurationParameterValues sends PostgreSQL and the catalog, after
// the statement pre where one is given. gap, where set, is what the catalog
// answers instead of PostgreSQL's, and why.
type gucProbe struct {
	name, value string
	pre         string
	gap         string
}

// TestConfigurationParameterValues holds what the catalog does with SET,
// with a routine's SET clause and with SET ... FROM CURRENT to what each
// release does: which names, contexts and values it refuses with which
// SQLSTATE, what SHOW writes for a value it takes, and the value FROM
// CURRENT freezes on a server as it starts. The answers are the pinned
// servers', from its tape.
func TestConfigurationParameterValues(t *testing.T) {
	session := []gucProbe{
		// Booleans: parse_bool's prefixes.
		{name: "enable_seqscan", value: "'of'"}, {name: "enable_seqscan", value: "'o'"}, {name: "enable_seqscan", value: "'TRU'"},
		{name: "enable_seqscan", value: "'0'"}, {name: "enable_seqscan", value: "'yes '"}, {name: "enable_seqscan", value: "'2'"},
		{name: "enable_seqscan", value: "on"}, {name: "enable_seqscan", value: "true"}, {name: "enable_seqscan", value: "'NO'"},
		{name: "enable_seqscan", value: "1"}, {name: "default_with_oids", value: "false"},
		// Integers: C's notations, fractions, units and the range.
		{name: "work_mem", value: "65536"}, {name: "work_mem", value: "'64MB'"}, {name: "work_mem", value: "'1.5MB'"},
		{name: "work_mem", value: "'0x10'"}, {name: "work_mem", value: "'010'"}, {name: "work_mem", value: "' 128 kB '"},
		{name: "work_mem", value: "'128kb'"}, {name: "work_mem", value: "'63'"}, {name: "work_mem", value: "100.5"},
		{name: "work_mem", value: "101.5"}, {name: "work_mem", value: "'1e3'"}, {name: "work_mem", value: "'abc'"},
		{name: "work_mem", value: "'1TB'"}, {name: "work_mem", value: "'1 GB x'"}, {name: "work_mem", value: "'nan'"},
		{name: "work_mem", value: "'inf'"}, {name: "work_mem", value: "'2147483648'"}, {name: "work_mem", value: "'99999999999999999999'"},
		{name: "work_mem", value: "'.5MB'"}, {name: "work_mem", value: "' .5MB'"}, {name: "work_mem", value: "'0x'"},
		{name: "work_mem", value: "'1e3kB'"}, {name: "work_mem", value: "'3000kB'"}, {name: "work_mem", value: "'65537B'"},
		{name: "work_mem", value: "'65535B'"}, {name: "work_mem", value: "'1', '2'"}, {name: "work_mem", value: "''"},
		{name: "statement_timeout", value: "'1min'"}, {name: "statement_timeout", value: "'90s'"}, {name: "statement_timeout", value: "'1.5s'"},
		{name: "statement_timeout", value: "'100us'"}, {name: "statement_timeout", value: "'1500us'"}, {name: "statement_timeout", value: "'1d'"},
		{name: "statement_timeout", value: "-1"}, {name: "statement_timeout", value: "'1.5'"}, {name: "statement_timeout", value: "'1MIN'"},
		{name: "statement_timeout", value: "'1mins'"}, {name: "statement_timeout", value: "'0.5ms'"}, {name: "statement_timeout", value: "'3600000'"},
		{name: "effective_cache_size", value: "'1GB'"}, {name: "effective_cache_size", value: "1000"}, {name: "effective_cache_size", value: "'4kB'"},
		{name: "effective_cache_size", value: "'12kB'"}, {name: "temp_buffers", value: "'1MB'"}, {name: "temp_buffers", value: "'1000kB'"},
		{name: "log_parameter_max_length_on_error", value: "'1kB'"}, {name: "log_parameter_max_length_on_error", value: "'1.5kB'"},
		{name: "idle_in_transaction_session_timeout", value: "'1h'"}, {name: "log_min_duration_sample", value: "-1"},
		{name: "ssl_renegotiation_limit", value: "0"}, {name: "ssl_renegotiation_limit", value: "1"},
		// Reals: strtod and %g.
		{name: "vacuum_cost_delay", value: "'1.5ms'"}, {name: "vacuum_cost_delay", value: "'1500us'"}, {name: "vacuum_cost_delay", value: "'0.1s'"},
		{name: "vacuum_cost_delay", value: "2"}, {name: "vacuum_cost_delay", value: "'101'"}, {name: "vacuum_cost_delay", value: "'0.5us'"},
		{name: "seq_page_cost", value: "'1e-400'"}, {name: "seq_page_cost", value: "'1e-310'"}, {name: "seq_page_cost", value: "'0x1.8p1'"},
		{name: "seq_page_cost", value: "'0x10'"}, {name: "seq_page_cost", value: "1.25"}, {name: "seq_page_cost", value: "-1"},
		{name: "seq_page_cost", value: "'1e400'"}, {name: "seq_page_cost", value: "'1 kB'"}, {name: "seq_page_cost", value: "'nan'"},
		{name: "seq_page_cost", value: "'infinity'"}, {name: "seq_page_cost", value: "'1e308'"}, {name: "seq_page_cost", value: "'123456789'"},
		{name: "cursor_tuple_fraction", value: "0.12345678"}, {name: "cursor_tuple_fraction", value: "1.5"}, {name: "geqo_selection_bias", value: "1.75"},
		{name: "seed", value: "0.5"}, {name: "seed", value: "2"},
		// Enums: their spellings in any case, and the hidden ones.
		{name: "synchronous_commit", value: "'TRUE'"}, {name: "synchronous_commit", value: "'Local'"}, {name: "synchronous_commit", value: "'x'"},
		{name: "client_min_messages", value: "'debug'"}, {name: "client_min_messages", value: "'info'"}, {name: "IntervalStyle", value: "'ISO_8601'"},
		{name: "xmloption", value: "'DOCUMENT'"}, {name: "wal_compression", value: "'lz4'"}, {name: "wal_compression", value: "'on'"},
		{name: "password_encryption", value: "'on'"}, {name: "constraint_exclusion", value: "'1'"},
		// Contexts.
		{name: "allow_system_table_mods", value: "on"}, {name: "shared_buffers", value: "'1GB'"}, {name: "max_connections", value: "10"},
		{name: "log_destination", value: "'stderr'"}, {name: "log_connections", value: "on"}, {name: "server_version", value: "'1'"},
		{name: "is_superuser", value: "off"}, {name: "log_checkpoints", value: "on"},
		// Names: unknown, a placeholder, old names, and one release added.
		{name: "no_such_param", value: "1"}, {name: "no_such.param", value: "1"}, {name: "no_such_param", value: "1, 2"},
		{name: "sort_mem", value: "'1MB'"}, {name: "vacuum_mem", value: "'1MB'"}, {name: "ssl_ecdh_curve", value: "'x'"},
		{name: "extension_control_path", value: "'$system'"}, {name: "restrict_nonsystem_relation_kind", value: "'view'"},
		// Lists.
		{name: "DateStyle", value: "'ISO', 'DMY'"}, {name: "local_preload_libraries", value: "'a b', 'c'"},
		{name: "session_preload_libraries", value: "x"},
	}
	routine := []gucProbe{
		{name: "work_mem", value: "65536"}, {name: "work_mem", value: "'abc'"}, {name: "work_mem", value: "'1', '2'"},
		{name: "work_mem", value: "'63'"}, {name: "shared_buffers", value: "'1GB'"}, {name: "log_connections", value: "on"},
		{name: "allow_system_table_mods", value: "on"}, {name: "no_such_param", value: "1"}, {name: "no_such.param", value: "1"},
		{name: "enable_seqscan", value: "'maybe'"}, {name: "synchronous_commit", value: "'x'"}, {name: "seed", value: "2"},
		{name: "server_version", value: "'1'"}, {name: "statement_timeout", value: "'1min'"},
		{name: "default_with_oids", value: "true", gap: "ok: check_default_with_oids refuses true (0A000), and no check hook is modeled"},
	}
	current := []gucProbe{
		{name: "work_mem"}, {name: "work_mem", value: "65536"}, {name: "enable_seqscan", value: "0"},
		{name: "synchronous_commit", value: "'TRUE'"}, {name: "DateStyle"}, {name: "TimeZone"}, {name: "lc_messages"},
		{name: "default_text_search_config"}, {name: "IntervalStyle"}, {name: "xmloption"}, {name: "extra_float_digits"},
		{name: "shared_buffers"}, {name: "is_superuser"}, {name: "server_version"}, {name: "seed"}, {name: "seed", value: "0.5"},
		{name: "no_such_param"}, {name: "password_encryption"}, {name: "transaction_isolation"}, {name: "effective_io_concurrency"},
		{name: "allow_system_table_mods"}, {name: "temp_tablespaces"}, {name: "idle_in_transaction_session_timeout"},
		{name: "sort_mem"}, {name: "no_such.param", value: "'abc'"},
		{name: "default_transaction_isolation", pre: "SET SESSION CHARACTERISTICS AS TRANSACTION ISOLATION LEVEL SERIALIZABLE"},
		{name: "default_transaction_read_only", pre: "SET SESSION CHARACTERISTICS AS TRANSACTION READ ONLY"},
		{name: "default_transaction_deferrable", pre: "SET SESSION CHARACTERISTICS AS TRANSACTION DEFERRABLE"},
		{name: "transaction_isolation", pre: "SET SESSION CHARACTERISTICS AS TRANSACTION ISOLATION LEVEL SERIALIZABLE",
			gap: "err:0A000: the default holds from the next transaction, whose start the catalog does not see"},
		{name: "work_mem", pre: "SELECT set_config('work_mem', '8MB', false)", gap: "err:0A000: whether a query runs set_config depends on its rows, which the catalog does not see"},
		{name: "no_such.param", gap: "err:0A000: a module may define a parameter whose name has a dot, so the catalog takes none it did not see set"},
		{name: "application_name", gap: "err:0A000: the client sets it when it connects (gucConnectionSettings)"},
	}
	for _, r := range gucReleases {
		v := Version(r.release)
		db := testcontainer.OpenRole(t, r.role)
		for _, f := range gucValueProbeFunctions {
			if _, err := db.Exec(f); err != nil {
				t.Fatalf("%s: %v", r.role, err)
			}
		}
		for _, kind := range []struct {
			name   string
			fn     string
			probes []gucProbe
			omni   func(Version, gucProbe) string
		}{
			{"SET", "guc_try", session, omniSessionSetting},
			{"routine SET", "guc_func", routine, omniRoutineSetting},
			{"SET FROM CURRENT", "guc_current", current, omniCurrentSetting},
		} {
			values := make([]string, len(kind.probes))
			for i, p := range kind.probes {
				arg, pre := "NULL", "NULL"
				if p.value != "" {
					arg = quoteLiteral(p.value)
				}
				if p.pre != "" {
					pre = quoteLiteral(p.pre)
				}
				values[i] = fmt.Sprintf("(%d, %s, %s, %s)", i, quoteLiteral(p.name), arg, pre)
			}
			args := "n, v"
			if kind.fn == "guc_current" {
				args = "n, v, pre"
			}
			rows, err := db.Query(fmt.Sprintf("SELECT pg_temp.%s(%s) FROM (VALUES %s) AS p(i, n, v, pre) ORDER BY i", kind.fn, args, strings.Join(values, ", ")))
			if err != nil {
				t.Fatalf("%s: %v", r.role, err)
			}
			var answers []string
			for rows.Next() {
				var a string
				if err := rows.Scan(&a); err != nil {
					t.Fatalf("%s: %v", r.role, err)
				}
				answers = append(answers, a)
			}
			if err := rows.Err(); err != nil {
				t.Fatalf("%s: %v", r.role, err)
			}
			rows.Close()
			for i, p := range kind.probes {
				want := answers[i]
				if kind.fn == "guc_func" && strings.HasPrefix(want, "ok:") {
					want = "ok" // the routine keeps the value as written
				}
				if kind.fn == "guc_current" && strings.HasPrefix(want, "ok:") {
					_, value, _ := strings.Cut(want, "=")
					want = "ok:" + fmt.Sprintf("SET %s = %s", quoteIdentAlways(p.name), gucValueSQL(newRelease(v).gucSettings().lookup(p.name), value))
				}
				got := kind.omni(v, p)
				if p.gap != "" {
					gap, _, _ := strings.Cut(p.gap, ": ")
					if got != gap || want == gap {
						t.Errorf("%d %s %s = %s: PostgreSQL answers %s, the catalog %s; the gap says it answers %s", r.release, kind.name, p.name, p.value, want, got, gap)
					}
					continue
				}
				if got != want {
					t.Errorf("%d %s %s = %s: PostgreSQL answers %s, the catalog %s", r.release, kind.name, p.name, p.value, want, got)
				}
			}
		}
	}
}

// TestSessionSettingsFollowStatements holds what FROM CURRENT freezes after
// statements that change a session's settings, each its own transaction, to
// what each release's pinned server does on one session. gap, where set,
// is what the catalog answers instead, and why.
func TestSessionSettingsFollowStatements(t *testing.T) {
	scripts := []struct {
		stmts []string
		name  string
		gap   string
	}{
		{[]string{"SET work_mem = '8MB'", "DISCARD ALL"}, "work_mem", ""},
		{[]string{"SET work_mem = '8MB'", "RESET ALL"}, "work_mem", ""},
		{[]string{"SET work_mem = '8MB'", "RESET work_mem"}, "work_mem", ""},
		{[]string{"SET SESSION CHARACTERISTICS AS TRANSACTION ISOLATION LEVEL REPEATABLE READ"}, "default_transaction_isolation", ""},
		{[]string{"SET SESSION CHARACTERISTICS AS TRANSACTION ISOLATION LEVEL REPEATABLE READ"}, "transaction_isolation",
			"err:0A000: the default holds from the next transaction, whose start the catalog does not see"},
		{[]string{"SELECT set_config('work_mem', '8MB', false)"}, "work_mem",
			"err:0A000: whether a query runs set_config depends on its rows, which the catalog does not see"},
		{[]string{"SELECT set_config(name, '8MB', false) FROM pg_settings WHERE name = 'work_mem'"}, "maintenance_work_mem",
			"err:0A000: a name set_config computes leaves every parameter unknown"},
		{[]string{"SET TIME ZONE INTERVAL '+05:30' HOUR TO MINUTE"}, "TimeZone",
			"err:0A000: SHOW writes the interval as a time zone the catalog does not compute"},
		// Code the catalog does not run leaves the stock value unknown.
		{[]string{"DO $$ BEGIN PERFORM set_config('work_mem', '8MB', false); END $$"}, "work_mem",
			"err:0A000: the catalog does not run a block whose path depends on data"},
		{[]string{"DO $$ BEGIN CREATE TABLE guc_d AS SELECT 1 AS a; UPDATE guc_d SET a = length(set_config('work_mem', '8MB', false)); DROP TABLE guc_d; END $$"}, "work_mem",
			"err:0A000: whether a query runs set_config depends on its rows, which the catalog does not see"},
		{[]string{
			"CREATE PROCEDURE guc_p(x int) LANGUAGE plpgsql AS $$ BEGIN PERFORM set_config('work_mem', '8MB', false); END $$",
			"CALL guc_p(1)",
			"DROP PROCEDURE guc_p(int)",
		}, "work_mem", "err:0A000: the catalog does not run a procedure that takes arguments"},
		{[]string{
			"CREATE FUNCTION guc_f() RETURNS text LANGUAGE sql AS $$ SELECT set_config('work_mem', '8MB', false) $$",
			"SELECT guc_f()",
			"DROP FUNCTION guc_f()",
		}, "work_mem", "err:0A000: the catalog does not run a function a query calls"},
		{[]string{
			"CREATE TABLE guc_t (a int)",
			"CREATE FUNCTION guc_trg() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN PERFORM set_config('work_mem', '8MB', false); RETURN NEW; END $$",
			"CREATE TRIGGER guc_trg BEFORE INSERT ON guc_t FOR EACH ROW EXECUTE FUNCTION guc_trg()",
			"INSERT INTO guc_t VALUES (1)",
			"DROP TABLE guc_t",
			"DROP FUNCTION guc_trg()",
		}, "work_mem", "err:0A000: the catalog does not run a trigger"},
		{[]string{
			"CREATE VIEW guc_v AS SELECT set_config('work_mem', '8MB', false) AS v",
			"SELECT * FROM guc_v",
			"DROP VIEW guc_v",
		}, "work_mem", "err:0A000: the catalog does not run a view's query"},
		// Code that runs no set_config, or is not run, leaves it stock.
		{[]string{"DO $$ BEGIN CREATE TABLE guc_d (a int); DROP TABLE guc_d; END $$"}, "work_mem", ""},
		{[]string{
			"CREATE FUNCTION guc_one() RETURNS int LANGUAGE plpgsql AS $$ BEGIN RETURN 1; END $$",
			"SELECT guc_one()",
			"DROP FUNCTION guc_one()",
		}, "work_mem", ""},
		{[]string{
			"CREATE FUNCTION guc_h() RETURNS language_handler LANGUAGE c AS '$libdir/plpgsql', 'plpgsql_call_handler'",
			"SELECT 1",
			"DROP FUNCTION guc_h()",
		}, "work_mem", ""},
		{[]string{"CREATE OR REPLACE FUNCTION guc_set() RETURNS void LANGUAGE plpgsql AS $$ BEGIN PERFORM set_config('work_mem', '8MB', false); END $$"}, "work_mem", ""},
		{[]string{
			"CREATE OR REPLACE FUNCTION guc_set() RETURNS void LANGUAGE plpgsql AS $$ BEGIN PERFORM set_config('work_mem', '8MB', false); END $$",
			"SELECT 1",
		}, "work_mem", "err:0A000: the catalog does not see which routines a statement runs, so once one may set a parameter any statement may"},
	}
	const create = `CREATE FUNCTION guc_seq() RETURNS int LANGUAGE sql AS 'SELECT 1'`
	for _, r := range gucReleases {
		v := Version(r.release)
		db := testcontainer.OpenRole(t, r.role)
		if _, err := db.Exec(create); err != nil {
			t.Fatalf("%s: %v", r.role, err)
		}
		for _, sc := range scripts {
			from := fmt.Sprintf("ALTER FUNCTION guc_seq() SET %s FROM CURRENT", quoteIdentAlways(sc.name))
			want := ""
			for _, stmt := range append(slices.Clone(sc.stmts), from) {
				if _, err := db.Exec(stmt); err != nil {
					want = "err:" + sqlState(t, err)
					break
				}
			}
			if want == "" {
				var item string
				if err := db.QueryRow("SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'").Scan(&item); err != nil {
					t.Fatalf("%s: %v", r.role, err)
				}
				_, value, _ := strings.Cut(item, "=")
				want = "ok:" + fmt.Sprintf("SET %s = %s", quoteIdentAlways(sc.name), gucValueSQL(newRelease(v).gucSettings().lookup(sc.name), value))
			}
			for _, stmt := range []string{"RESET ALL", "ALTER FUNCTION guc_seq() RESET ALL"} {
				if _, err := db.Exec(stmt); err != nil {
					t.Fatalf("%s: %v", r.role, err)
				}
			}
			got := omniCurrentSetting(v, gucProbe{name: sc.name, pre: strings.Join(sc.stmts, "; ")})
			if sc.gap != "" {
				gap, _, _ := strings.Cut(sc.gap, ": ")
				if got != gap || want == gap {
					t.Errorf("%d %v then FROM CURRENT %s: PostgreSQL answers %s, the catalog %s; the gap says it answers %s", r.release, sc.stmts, sc.name, want, got, gap)
				}
				continue
			}
			if got != want {
				t.Errorf("%d %v then FROM CURRENT %s: PostgreSQL answers %s, the catalog %s", r.release, sc.stmts, sc.name, want, got)
			}
		}
	}
}

// omniSetting runs sql on a catalog of release v made with setup, and
// returns its error as err: and the SQLSTATE, or the catalog.
func omniSetting(v Version, setup, sql string) (*Catalog, string) {
	c := NewWithVersion(v)
	if setup != "" {
		if _, err := c.Exec(setup, nil); err != nil {
			return nil, "setup: " + err.Error()
		}
	}
	res, err := c.Exec(sql, &ExecOptions{ContinueOnError: true})
	if err != nil {
		return nil, "err:" + errorVerdict(err)
	}
	for _, r := range res {
		if r.Error != nil {
			return nil, "err:" + errorVerdict(r.Error)
		}
	}
	return c, ""
}

func omniSessionSetting(v Version, p gucProbe) string {
	c, verdict := omniSetting(v, "", fmt.Sprintf("SET %s = %s", quoteIdentAlways(p.name), p.value))
	if c == nil {
		return verdict
	}
	key := gucKey(p.name)
	if g := c.release.gucSettings().lookup(p.name); g != nil {
		key = gucKey(g.name)
	}
	return "ok:" + c.sessionSettings[key]
}

func omniRoutineSetting(v Version, p gucProbe) string {
	c, verdict := omniSetting(v, `CREATE FUNCTION guc_dummy() RETURNS int LANGUAGE sql AS 'SELECT 1'`,
		fmt.Sprintf("ALTER FUNCTION guc_dummy() SET %s = %s", quoteIdentAlways(p.name), p.value))
	if c == nil {
		return verdict
	}
	return "ok"
}

func omniCurrentSetting(v Version, p gucProbe) string {
	sql := fmt.Sprintf("ALTER FUNCTION guc_dummy() SET %s FROM CURRENT", quoteIdentAlways(p.name))
	if p.value != "" {
		sql = fmt.Sprintf("SET %s = %s; %s", quoteIdentAlways(p.name), p.value, sql)
	}
	if p.pre != "" {
		sql = p.pre + "; " + sql
	}
	c, verdict := omniSetting(v, `CREATE FUNCTION guc_dummy() RETURNS int LANGUAGE sql AS 'SELECT 1'`, sql)
	if c == nil {
		return verdict
	}
	for _, up := range c.userProcs {
		if up.Name == "guc_dummy" && len(up.SetConfig) == 1 {
			return "ok:" + up.SetConfig[0]
		}
	}
	return "ok: no SET clause"
}
