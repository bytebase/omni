package catalog

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	pgparser "github.com/bytebase/omni/pg/parser"
)

// TestVacuumRelationVersionSemantics holds VACUUM and ANALYZE's relation
// forms to each release: a PostgreSQL 17 catalog refuses ONLY name, ONLY
// (name) and name * with a syntax error at the token 17's grammar stops at,
// before it looks at the relation, in a statement of its own and in a SQL
// function body, which 17 parses at CREATE FUNCTION; a PostgreSQL 18 catalog
// takes them, as it takes a bare name. Each code was read from
// postgres:17.12-alpine and postgres:18.7-alpine (VACUUM outside a
// transaction block). The catalog runs no VACUUM or ANALYZE and resolves no
// relation one names, so a missing one is checked at 17 alone, where the
// grammar refuses the statement first; 18 refuses it with 42P01. So is a
// SQL-standard body (BEGIN ATOMIC), which 17 parses with the CREATE FUNCTION
// and where 18 refuses any utility statement with 0A000, as the catalog does
// only for CALL.
func TestVacuumRelationVersionSemantics(t *testing.T) {
	setup := "CREATE TABLE a (a int, b int);"
	if got, _ := execCodeVersion(t, PG17, setup, "ANALYZE ONLY missing"); got != CodeSyntaxError {
		t.Errorf("PG17 ANALYZE ONLY missing: got code %q, want %q", got, CodeSyntaxError)
	}
	for _, tc := range []struct {
		stmt, near17 string
	}{
		{"ANALYZE ONLY a", "ONLY"},
		{"ANALYZE ONLY (a) (b)", "ONLY"},
		{"ANALYZE a * (a)", "*"},
		{"ANALYZE VERBOSE a, ONLY a", "ONLY"},
		{"VACUUM ONLY a", "ONLY"},
		{"VACUUM FULL a *", "*"},
		{"VACUUM (ANALYZE) a, a * (b)", "*"},
		{"ANALYZE a (b)", ""},
		{"VACUUM a", ""},
		{"CREATE FUNCTION f() RETURNS void LANGUAGE sql AS 'ANALYZE ONLY a'", "ONLY"},
		{"CREATE FUNCTION f() RETURNS void LANGUAGE sql BEGIN ATOMIC ANALYZE ONLY a; END", "ONLY"},
		{"CREATE PROCEDURE p() LANGUAGE sql BEGIN ATOMIC SELECT 1; VACUUM a *; END", "*"},
	} {
		t.Run(tc.stmt, func(t *testing.T) {
			want17 := ""
			if tc.near17 != "" {
				want17 = CodeSyntaxError
			}
			got, _ := execCodeVersion(t, PG17, setup, tc.stmt)
			if got != want17 {
				t.Errorf("PG17: got code %q, want %q", got, want17)
			}
			if tc.near17 != "" && !strings.HasPrefix(tc.stmt, "CREATE") {
				_, err := execVersion(t, PG17, setup, tc.stmt)
				var ce *Error
				if want := `syntax error at or near "` + tc.near17 + `"`; !errors.As(err, &ce) || ce.Message != want {
					t.Errorf("PG17: got %v, want %s", err, want)
				}
			}
			if strings.Contains(tc.stmt, "BEGIN ATOMIC") {
				return
			}
			if got, _ := execCodeVersion(t, PG18, setup, tc.stmt); got != "" {
				t.Errorf("PG18: got code %q, want none", got)
			}
		})
	}
}

// TestDefaultPrivilegesLargeObjectsVersionSemantics holds ALTER DEFAULT
// PRIVILEGES ... ON LARGE OBJECTS to each release: PostgreSQL 17's grammar
// refuses it at LARGE, also in a quoted or SQL-standard function body; a
// PostgreSQL 18 catalog takes it, as it takes default privileges on any
// target, recording none (18 refuses it in a SQL-standard body with 0A000, as
// any utility statement, which the catalog does not model).
func TestDefaultPrivilegesLargeObjectsVersionSemantics(t *testing.T) {
	setup := "CREATE ROLE r;"
	for _, tc := range []struct {
		stmt   string
		want17 string
	}{
		{"ALTER DEFAULT PRIVILEGES GRANT SELECT ON LARGE OBJECTS TO r", CodeSyntaxError},
		{"ALTER DEFAULT PRIVILEGES FOR ROLE r GRANT UPDATE ON LARGE OBJECTS TO PUBLIC", CodeSyntaxError},
		{"ALTER DEFAULT PRIVILEGES REVOKE GRANT OPTION FOR SELECT ON LARGE OBJECTS FROM r CASCADE", CodeSyntaxError},
		{"ALTER DEFAULT PRIVILEGES GRANT SELECT ON TABLES TO r", ""},
		{"CREATE FUNCTION f() RETURNS void LANGUAGE sql AS 'ALTER DEFAULT PRIVILEGES GRANT SELECT ON LARGE OBJECTS TO r'", CodeSyntaxError},
		{"CREATE FUNCTION f() RETURNS void LANGUAGE sql BEGIN ATOMIC ALTER DEFAULT PRIVILEGES GRANT SELECT ON LARGE OBJECTS TO r; END", CodeSyntaxError},
	} {
		t.Run(tc.stmt, func(t *testing.T) {
			if got, _ := execCodeVersion(t, PG17, setup, tc.stmt); got != tc.want17 {
				t.Errorf("PG17: got code %q, want %q", got, tc.want17)
			}
			if strings.Contains(tc.stmt, "BEGIN ATOMIC") {
				return
			}
			if got, _ := execCodeVersion(t, PG18, setup, tc.stmt); got != "" {
				t.Errorf("PG18: got code %q, want none", got)
			}
		})
	}
}

// TestOpclassRecheckVersionSemantics holds an operator class item's RECHECK
// to each release. PostgreSQL 17 takes it after an OPERATOR item, with or
// without argument types or a purpose, and defines the class or family member
// as it does without it; PostgreSQL 18's grammar has no RECHECK, so a
// PostgreSQL 18 catalog's Exec fails to parse the script. Each answer was read
// from postgres:17.12-alpine and postgres:18.7-alpine.
func TestOpclassRecheckVersionSemantics(t *testing.T) {
	setup := "CREATE OPERATOR FAMILY f USING btree;"
	for _, tc := range []struct {
		stmt   string
		want17 string
	}{
		{"CREATE OPERATOR CLASS c FOR TYPE int4 USING btree AS OPERATOR 1 < RECHECK, FUNCTION 1 btint4cmp(int4, int4)", ""},
		{"CREATE OPERATOR CLASS c FOR TYPE int4 USING btree AS OPERATOR 1 < (int4, int4) RECHECK, FUNCTION 1 btint4cmp(int4, int4)", ""},
		{"CREATE OPERATOR CLASS c FOR TYPE int4 USING btree AS OPERATOR 1 < FOR SEARCH recheck, FUNCTION 1 btint4cmp(int4, int4)", ""},
		{"ALTER OPERATOR FAMILY f USING btree ADD OPERATOR 1 <(int,int) RECHECK", ""},
		{"ALTER OPERATOR FAMILY f USING btree ADD OPERATOR 1 <(int,int) FOR SEARCH RECHECK", ""},
	} {
		t.Run(tc.stmt, func(t *testing.T) {
			if got, _ := execCodeVersion(t, PG17, setup, tc.stmt); got != tc.want17 {
				t.Errorf("PG17: got code %q, want %q", got, tc.want17)
			}
			c, err := LoadSQLWithVersion(setup, PG18)
			if err != nil {
				t.Fatal(err)
			}
			var pe *pgparser.ParseError
			if _, err := c.Exec(tc.stmt, nil); !errors.As(err, &pe) {
				t.Errorf("PG18: Exec = %v, want a syntax error at RECHECK", err)
			}
		})
	}

	// The class 17 defines with RECHECK is the class it defines without.
	with, err := LoadSQLWithVersion("CREATE OPERATOR CLASS c FOR TYPE int4 USING btree AS OPERATOR 1 < RECHECK, FUNCTION 1 btint4cmp(int4, int4);", PG17)
	if err != nil {
		t.Fatal(err)
	}
	without, err := LoadSQLWithVersion("CREATE OPERATOR CLASS c FOR TYPE int4 USING btree AS OPERATOR 1 <, FUNCTION 1 btint4cmp(int4, int4);", PG17)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := opclassSummary(t, with), opclassSummary(t, without); got != want {
		t.Errorf("with RECHECK the class is %s, without it %s", got, want)
	}
}

// TestOuterOffsetWithTiesVersionSemantics holds an OFFSET written outside a
// parenthesized FETCH ... WITH TIES to each release. PostgreSQL 17's
// insertSelectOptions refuses it, "multiple limit options not allowed" with
// no position: in a statement or a SQL-standard body its raw parser refuses
// the script, and a quoted SQL function body is refused when CREATE FUNCTION
// checks it. PostgreSQL 18 dropped the check and keeps the outer clause's
// limit option, a count, so a view of it reads back with LIMIT and no WITH
// TIES. Each answer, and the definition, was read from postgres:17.12-alpine
// and postgres:18.7-alpine.
func TestOuterOffsetWithTiesVersionSemantics(t *testing.T) {
	setup := "CREATE TABLE tt (a int);"
	for _, tc := range []struct {
		stmt  string
		parse bool // PostgreSQL 17 refuses the script, not the body it checks
	}{
		{"CREATE VIEW vv AS (SELECT a FROM tt ORDER BY a FETCH FIRST 1 ROW WITH TIES) OFFSET 1", true},
		{"CREATE FUNCTION f() RETURNS SETOF int LANGUAGE sql BEGIN ATOMIC (SELECT a FROM tt ORDER BY a FETCH FIRST 1 ROW WITH TIES) OFFSET 1; END", true},
		{"CREATE FUNCTION f() RETURNS SETOF int LANGUAGE sql AS '(SELECT a FROM tt ORDER BY a FETCH FIRST 1 ROW WITH TIES) OFFSET 1'", false},
	} {
		t.Run(tc.stmt, func(t *testing.T) {
			const want = "multiple limit options not allowed"
			_, err := execVersion(t, PG17, setup, tc.stmt)
			var pe *pgparser.ParseError
			var ce *Error
			if tc.parse {
				if !errors.As(err, &pe) || pe.Message != want || pe.Position != -1 {
					t.Errorf("PG17: got %v, want the parse error %s, with no position", err, want)
				}
			} else if !errors.As(err, &ce) || ce.Code != CodeSyntaxError || ce.Message != want {
				t.Errorf("PG17: got %v, want %s (%s)", err, want, CodeSyntaxError)
			}
			if got, _ := execCodeVersion(t, PG18, setup, tc.stmt); got != "" {
				t.Errorf("PG18: got code %q, want none", got)
			}
		})
	}

	_, c := execCodeVersion(t, PG18, setup, "CREATE VIEW vv AS (SELECT a FROM tt ORDER BY a FETCH FIRST 1 ROW WITH TIES) OFFSET 1")
	def, err := c.GetViewDefinition("public", "vv", true)
	if err != nil {
		t.Fatal(err)
	}
	if want := " SELECT a\n   FROM tt\n  ORDER BY a\n OFFSET 1\n LIMIT 1;"; def != want {
		t.Errorf("PG18 view definition = %q, want %q", def, want)
	}
}

// execVersion runs stmt on a catalog of release v built from setup and
// returns the first error, the script's or a statement's.
func execVersion(t *testing.T, v Version, setup, stmt string) (*Catalog, error) {
	t.Helper()
	c, err := LoadSQLWithVersion(setup, v)
	if err != nil {
		t.Fatalf("LoadSQLWithVersion(%d, %q): %v", v, setup, err)
	}
	results, err := c.Exec(stmt, nil)
	if err != nil {
		return c, err
	}
	for _, r := range results {
		if r.Error != nil {
			return c, r.Error
		}
	}
	return c, nil
}

// opclassSummary writes operator class c of cat: its type, whether it is the
// default, and its operators.
func opclassSummary(t *testing.T, cat *Catalog) string {
	t.Helper()
	for _, oc := range cat.opClasses {
		if oc.Name != "c" {
			continue
		}
		return fmt.Sprintf("type %d default %v operators %v", oc.TypeOID, oc.IsDefault, slices.Sorted(maps.Keys(oc.Operators)))
	}
	t.Fatal("no operator class c")
	return ""
}
