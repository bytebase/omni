package catalog

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/bytebase/omni/enginetest/cputime"
	"github.com/bytebase/omni/metadata"
)

// snapshotExprMeta is a synced database whose expressions name an operator,
// ===, that the database holds and a snapshot does not: the sync reads no
// operator.
func snapshotExprMeta() *metadata.DatabaseSchemaMetadata {
	return &metadata.DatabaseSchemaMetadata{
		Name: "postgres",
		Schemas: []*metadata.SchemaMetadata{{
			Name: "public",
			Tables: []*metadata.TableMetadata{{Name: "t", Columns: []*metadata.ColumnMetadata{
				{Name: "a", Type: "integer", Position: 1},
				{Name: "b", Type: "text", Position: 2},
				{Name: "f", Type: "boolean", Position: 3},
			}}},
			Functions: []*metadata.FunctionMetadata{{
				Name: "trf", Signature: "trf()",
				Definition: "CREATE OR REPLACE FUNCTION public.trf() RETURNS trigger LANGUAGE plpgsql AS $$BEGIN RETURN NEW; END$$",
			}},
			Domains: []*metadata.DomainMetadata{
				{Name: "domb", BaseType: "boolean"},
				{Name: "domi", BaseType: "integer"},
			},
		}},
	}
}

// snapshotExprSetup makes on a catalog that is no snapshot what
// snapshotExprMeta holds, but the operator.
const snapshotExprSetup = `CREATE TABLE t (a int, b text, f boolean);
CREATE FUNCTION trf() RETURNS trigger LANGUAGE plpgsql AS $$BEGIN RETURN NEW; END$$;
CREATE DOMAIN domb AS boolean;
CREATE DOMAIN domi AS integer;`

func loadExprSnapshot(t *testing.T, v Version) *Catalog {
	t.Helper()
	c := NewWithVersion(v)
	c.SetSearchPath([]string{"public"})
	report, err := c.LoadMetadata(context.Background(), snapshotExprMeta(), LoadMetadataOptions{Full: true})
	if err != nil {
		t.Fatal(err)
	}
	requireCleanReport(t, report)
	return c
}

// TestSnapshotKeepsExpressionsNamingWhatItLacks holds the expressions of
// utility statements on a catalog loaded from a snapshot to PostgreSQL 12.22
// and 18.7: each statement is taken when the operator its expression calls
// exists, and refused (42883) when it does not. A snapshot holds no
// operator, so the statement is taken there, its expression kept as written;
// on a catalog that is no snapshot, where the operator is missing, it is
// refused as PostgreSQL refuses it.
func TestSnapshotKeepsExpressionsNamingWhatItLacks(t *testing.T) {
	tests := []struct {
		name, sql string
		from      Version
	}{
		{"table check", "CREATE TABLE c (a int CHECK (a === 1))", PG12},
		{"added check", "ALTER TABLE t ADD CHECK (a === 1)", PG12},
		{"column default", "CREATE TABLE c (a int, f bool DEFAULT 1 === 1)", PG12},
		{"added column default", "ALTER TABLE t ADD COLUMN g bool DEFAULT 1 === 1", PG12},
		{"set default", "ALTER TABLE t ALTER COLUMN f SET DEFAULT 1 === 1", PG12},
		{"generated column", "CREATE TABLE c (a int, g bool GENERATED ALWAYS AS (a === 1) STORED)", PG12},
		{"added generated column", "ALTER TABLE t ADD COLUMN g bool GENERATED ALWAYS AS (a === 1) STORED", PG12},
		{"set expression", "CREATE TABLE gx (a int, g bool GENERATED ALWAYS AS (a > 1) STORED); ALTER TABLE gx ALTER COLUMN g SET EXPRESSION AS (a === 1)", PG17},
		{"index expression", "CREATE INDEX ON t ((a === 1))", PG12},
		{"index predicate", "CREATE INDEX ON t (a) WHERE a === 1", PG12},
		{"exclusion expression", "CREATE TABLE e (a int, EXCLUDE USING btree ((a === 1) WITH =))", PG12},
		{"exclusion predicate", "CREATE TABLE e (a int, EXCLUDE USING btree (a WITH =) WHERE (a === 1))", PG12},
		{"partition key", "CREATE TABLE k (a int) PARTITION BY LIST ((a === 1))", PG12},
		{"function parameter default", "CREATE FUNCTION g(x bool DEFAULT 1 === 1) RETURNS bool LANGUAGE sql AS 'SELECT x'", PG12},
		{"domain default", "CREATE DOMAIN d AS bool DEFAULT 1 === 1", PG12},
		{"domain check", "CREATE DOMAIN d AS int CHECK (VALUE === 1)", PG12},
		{"domain set default", "ALTER DOMAIN domb SET DEFAULT 1 === 1", PG12},
		{"domain added check", "ALTER DOMAIN domi ADD CHECK (VALUE === 1)", PG12},
		{"trigger condition", "CREATE TRIGGER tr BEFORE INSERT ON t FOR EACH ROW WHEN (NEW.a === 1) EXECUTE FUNCTION trf()", PG12},
		{"policy", "CREATE POLICY p ON t USING (a === 1)", PG12},
		{"altered policy", "CREATE POLICY p ON t USING (true); ALTER POLICY p ON t USING (a === 1)", PG12},
		{"statistics expression", "CREATE STATISTICS st ON (a === 1), b FROM t", PG14},
		{"execute parameter", "PREPARE pp(bool) AS SELECT $1 AS x; CREATE TABLE ct AS EXECUTE pp(1 === 1)", PG12},
		{"missing function", "CREATE TABLE c (a int CHECK (nosuchfn(a) > 0))", PG12},
	}
	for _, v := range []Version{PG12, PG18} {
		snap := loadExprSnapshot(t, v)
		for _, tc := range tests {
			if v < tc.from {
				continue
			}
			t.Run(fmt.Sprintf("%s/%d", tc.name, v), func(t *testing.T) {
				if err := execAll(snap.Clone(), tc.sql); err != nil {
					t.Errorf("snapshot: %v", err)
				}
				c := NewWithVersion(v)
				if err := execAll(c, snapshotExprSetup); err != nil {
					t.Fatal(err)
				}
				assertErrorCode(t, execAll(c, tc.sql), CodeUndefinedFunction)
			})
		}
	}
}

// TestSnapshotExpressionsKeptAsWrittenDependOnTheirColumns checks that what
// an expression kept as written reads is recorded as an analyzed one's is,
// as PostgreSQL 12.22 and 18.7 record it: DROP COLUMN drops an index reading
// the column (so DROP INDEX then finds none, 42704), and is refused for a
// trigger or a policy reading it (2BP01), and from 18 for a generated column
// reading it. A subquery's columns are its own: a policy reading the table
// through one is taken.
func TestSnapshotExpressionsKeptAsWrittenDependOnTheirColumns(t *testing.T) {
	tests := []struct {
		sql  string
		code string
		from Version
	}{
		{"CREATE TABLE c (a int, g bool GENERATED ALWAYS AS (a === 1) STORED); ALTER TABLE c DROP COLUMN a", CodeDependentObjects, PG18},
		{"CREATE INDEX i ON t ((a === 1)); ALTER TABLE t DROP COLUMN a; DROP INDEX i", CodeUndefinedObject, PG12},
		{"CREATE INDEX i ON t (b) WHERE a === 1; ALTER TABLE t DROP COLUMN a; DROP INDEX i", CodeUndefinedObject, PG12},
		{"CREATE TRIGGER tr BEFORE INSERT ON t FOR EACH ROW WHEN (NEW.a === 1) EXECUTE FUNCTION trf(); ALTER TABLE t DROP COLUMN a", CodeDependentObjects, PG12},
		{"CREATE POLICY p ON t USING (a === 1); ALTER TABLE t DROP COLUMN a", CodeDependentObjects, PG12},
		{"CREATE POLICY p ON t USING (a === 1 OR EXISTS (SELECT 1 FROM t AS i WHERE i.a = t.a))", "", PG12},
		{"CREATE POLICY p ON t USING (EXISTS (SELECT 1 FROM t AS i WHERE i.a === 1))", "", PG12},
		{"CREATE TABLE u (x int); CREATE POLICY p ON t USING (a === 1 OR EXISTS (SELECT 1 FROM u)); DROP TABLE u", CodeDependentObjects, PG12},
		{"CREATE FUNCTION g1(int) RETURNS int LANGUAGE sql IMMUTABLE AS 'SELECT $1'; CREATE TABLE c (a int, f bool DEFAULT g1(1) === 1); DROP FUNCTION g1(int)", CodeDependentObjects, PG12},
		{"CREATE FUNCTION g1(int) RETURNS int LANGUAGE sql IMMUTABLE AS 'SELECT $1'; ALTER TABLE t ALTER COLUMN f SET DEFAULT g1(1) === 1; DROP FUNCTION g1(int)", CodeDependentObjects, PG12},
		{"CREATE FUNCTION g1(int) RETURNS int LANGUAGE sql IMMUTABLE AS 'SELECT $1'; CREATE FUNCTION fd(x bool DEFAULT g1(1) === 1) RETURNS bool LANGUAGE sql AS 'SELECT x'; DROP FUNCTION g1(int)", CodeDependentObjects, PG12},
		// A CHECK reads the columns its references name, not a string that
		// spells a column's name.
		{"ALTER TABLE t ADD CHECK (a === 1 AND 'b' = 'x'); ALTER TABLE t DROP COLUMN b; ALTER TABLE t DROP CONSTRAINT t_a_check", "", PG12},
	}
	for _, v := range []Version{PG12, PG18} {
		for _, tc := range tests {
			if v < tc.from {
				continue
			}
			t.Run(fmt.Sprintf("%s/%d", tc.sql, v), func(t *testing.T) {
				err := execAll(loadExprSnapshot(t, v), tc.sql)
				if tc.code == "" {
					if err != nil {
						t.Errorf("got %v", err)
					}
					return
				}
				assertErrorCode(t, err, tc.code)
			})
		}
	}
}

// TestSnapshotRefusesVirtualColumnsNamingWhatItLacks checks that a virtual
// generated column's expression naming what a snapshot lacks is refused:
// PostgreSQL 18.7 refuses one calling a user-defined function (0A000) when
// the operator exists, and the operator missing (42883).
func TestSnapshotRefusesVirtualColumnsNamingWhatItLacks(t *testing.T) {
	for _, sql := range []string{
		"CREATE TABLE c (a int, g bool GENERATED ALWAYS AS (a === 1) VIRTUAL)",
		"ALTER TABLE t ADD COLUMN g bool GENERATED ALWAYS AS (a === 1) VIRTUAL",
		"CREATE TABLE gx (a int, g bool GENERATED ALWAYS AS (a > 1) VIRTUAL); ALTER TABLE gx ALTER COLUMN g SET EXPRESSION AS (a === 1)",
	} {
		assertErrorCode(t, execAll(loadExprSnapshot(t, PG18), sql), CodeUndefinedFunction)
	}
}

// TestSnapshotKeepsExpressionsInSchemasTheSyncSkips checks that an
// expression calling a function of a schema the sync skips is taken on a
// snapshot, which lacks the schema, as PostgreSQL 12.22 and 18.7 take it when
// the schema and function exist; and that one of a schema the sync reads is
// refused as missing (3F000), as on a catalog that is no snapshot.
func TestSnapshotKeepsExpressionsInSchemasTheSyncSkips(t *testing.T) {
	for _, v := range []Version{PG12, PG18} {
		snap := loadExprSnapshot(t, v)
		if err := execAll(snap.Clone(), "ALTER TABLE t ADD CHECK (cron.f(a) > 0)"); err != nil {
			t.Errorf("%d: snapshot: %v", v, err)
		}
		assertErrorCode(t, execAll(snap.Clone(), "ALTER TABLE t ADD CHECK (crons.f(a) > 0)"), CodeUndefinedSchema)
		c := NewWithVersion(v)
		if err := execAll(c, snapshotExprSetup); err != nil {
			t.Fatal(err)
		}
		assertErrorCode(t, execAll(c, "ALTER TABLE t ADD CHECK (cron.f(a) > 0)"), CodeUndefinedSchema)
	}
}

// TestSnapshotKeepsExpressionTextAsWritten checks that what a snapshot
// keeps of an expression it cannot analyze is the text the statement wrote,
// which a migration then prints.
func TestSnapshotKeepsExpressionTextAsWritten(t *testing.T) {
	c := loadExprSnapshot(t, PG18)
	if err := execAll(c, `ALTER TABLE t ADD CONSTRAINT t_chk CHECK (a === 1);
ALTER TABLE t ALTER COLUMN f SET DEFAULT 1 === 1;
CREATE INDEX t_idx ON t ((a === 1)) WHERE a === 2;
CREATE TABLE k (a int) PARTITION BY LIST ((a === 1));
CREATE DOMAIN d AS bool DEFAULT 1 === 1 CONSTRAINT d_chk CHECK (VALUE === true);
CREATE POLICY p ON t USING (a === 1);
CREATE TABLE cd (a int, f bool DEFAULT (1 + 1) === 1);
ALTER TABLE cd ADD COLUMN g bool DEFAULT -1 === 1;
CREATE TABLE cn (a int, f bool CONSTRAINT df DEFAULT 1 === 2);
CREATE FUNCTION fd(x bool DEFAULT 1 === 1) RETURNS bool LANGUAGE sql AS 'SELECT x';`); err != nil {
		t.Fatal(err)
	}
	rel := requireRelation(t, c, "public", "t")
	var check string
	for _, con := range c.consByRel[rel.OID] {
		if con.Name == "t_chk" {
			check = con.CheckExpr
		}
	}
	got := map[string]string{"check": check, "default": rel.Columns[2].Default}
	for _, idx := range c.indexes {
		if idx.Name == "t_idx" {
			got["index expression"] = fmt.Sprint(idx.Exprs)
			got["index predicate"] = idx.WhereClause
		}
	}
	got["partition key"] = fmt.Sprint(requireRelation(t, c, "public", "k").PartitionInfo.KeyExprs)
	cd := requireRelation(t, c, "public", "cd")
	got["column default"] = cd.Columns[1].Default
	got["added column default"] = cd.Columns[2].Default
	got["named column default"] = requireRelation(t, c, "public", "cn").Columns[1].Default
	for _, up := range c.userProcs {
		if up.Name == "fd" {
			got["parameter default"] = fmt.Sprint(up.ArgDefaults)
		}
	}
	for _, dt := range c.domainTypes {
		if bt := c.typeByOID[dt.TypeOID]; bt != nil && bt.TypeName == "d" {
			got["domain default"] = dt.Default
			for _, dc := range dt.Constraints {
				got["domain check"] = dc.CheckExpr
			}
		}
	}
	for _, p := range c.policiesByRel[rel.OID] {
		got["policy"] = p.UsingExpr
	}
	want := map[string]string{
		"check":                "a === 1",
		"default":              "1 === 1",
		"index expression":     "[a === 1]",
		"index predicate":      "a === 2",
		"partition key":        "[a === 1]",
		"column default":       "(1 + 1) === 1",
		"added column default": "-1 === 1",
		"named column default": "1 === 2",
		"parameter default":    "[1 === 1]",
		"domain default":       "1 === 1",
		"domain check":         "VALUE === true",
		"policy":               "a === 1",
	}
	for k, w := range want {
		if got[k] != w {
			t.Errorf("%s: got %q, want %q", k, got[k], w)
		}
	}
}

// TestSnapshotStillRefusesExpressions checks that a snapshot refuses what
// PostgreSQL 12.22 and 18.7 refuse whatever the database holds: a column the
// table lacks (42703), a CHECK that is not boolean (42804), a volatile index
// expression (42P17), and a reference to a table the expression cannot read
// (42P01). An expression kept as written is still checked for the columns
// it reads: those it reads after the operator the snapshot lacks, a
// generated column in a generation expression or a partition key (42P17), a
// system column in an index (0A000), and a column a statement trigger's WHEN
// may not read (42P17).
func TestSnapshotStillRefusesExpressions(t *testing.T) {
	for _, v := range []Version{PG12, PG18} {
		for sql, code := range map[string]string{
			"ALTER TABLE t ADD CHECK (nosuchcol === 1)":                CodeUndefinedColumn,
			"ALTER TABLE t ADD CHECK (a)":                              CodeDatatypeMismatch,
			"CREATE INDEX ON t ((random()))":                           CodeInvalidObjectDefinition,
			"ALTER TABLE t ADD CHECK (nosuchtab.a === 1)":              CodeUndefinedTable,
			"ALTER TABLE t ADD CHECK (nosuch.f(a) > 0)":                CodeUndefinedSchema,
			"ALTER TABLE t ADD CHECK (a === 1 AND nosuchcol === 1)":    CodeUndefinedColumn,
			"CREATE POLICY p ON t USING (a === 1 AND nosuchcol === 1)": CodeUndefinedColumn,
			"CREATE TABLE c (a int, g int GENERATED ALWAYS AS (a + 1) STORED, h bool GENERATED ALWAYS AS (g === 1) STORED)": CodeInvalidObjectDefinition,
			"CREATE TABLE k (a int, g int GENERATED ALWAYS AS (a + 1) STORED) PARTITION BY LIST ((g === 1))":                CodeInvalidObjectDefinition,
			"CREATE INDEX ON t ((a === 1)) WHERE xmin::text::int === 1":                                                     CodeFeatureNotSupported,
			"CREATE TRIGGER tr AFTER INSERT ON t FOR EACH STATEMENT WHEN (NEW.a === 1) EXECUTE FUNCTION trf()":              CodeInvalidObjectDefinition,
			"CREATE TRIGGER tr BEFORE INSERT ON t FOR EACH ROW WHEN (OLD.a === 1) EXECUTE FUNCTION trf()":                   CodeInvalidObjectDefinition,
			"CREATE TRIGGER tr BEFORE INSERT ON t FOR EACH ROW WHEN (nosuchfn(OLD.*)) EXECUTE FUNCTION trf()":               CodeInvalidObjectDefinition,
			"CREATE TABLE c (a int, g bool GENERATED ALWAYS AS (nosuchfn(c.*)) STORED)":                                     CodeInvalidObjectDefinition,
			"CREATE INDEX ON t (a) WHERE a === 1 OR EXISTS (SELECT 1)":                                                      CodeFeatureNotSupported,
			"ALTER TABLE t ALTER COLUMN f SET DEFAULT (1 === 1 OR $1)":                                                      CodeUndefinedParameter,
			"ALTER TABLE t ALTER COLUMN f SET DEFAULT nosuchfn('postgres'::regrole)":                                        CodeFeatureNotSupported,
			"CREATE INDEX ON t ((nosuchfn('postgres'::regrole)))":                                                           CodeFeatureNotSupported,
			"CREATE TYPE sh; ALTER TABLE t ALTER COLUMN a SET DEFAULT NULL::sh":                                             CodeUndefinedObject,
			"ALTER TABLE t ALTER COLUMN a SET DEFAULT nosuchfn() + GROUPING(1)":                                             CodeGroupingError,
		} {
			t.Run(fmt.Sprintf("%s/%d", sql, v), func(t *testing.T) {
				assertErrorCode(t, execAll(loadExprSnapshot(t, v), sql), code)
			})
		}
	}
}

// TestSnapshotMatchesIndexesKeptAsWrittenByText checks that an index whose
// expression a snapshot keeps as written matches a partition's by its text:
// PostgreSQL 12.22 and 18.7 attach an index of the same expression and refuse
// one of another (42P17), and refuse an index reading the whole row on a
// partitioned table with a partition (0A000; before 17, an internal error).
func TestSnapshotMatchesIndexesKeptAsWrittenByText(t *testing.T) {
	const parts = "CREATE TABLE p (a int, b int) PARTITION BY LIST (b); CREATE TABLE p1 PARTITION OF p FOR VALUES IN (1); "
	for _, v := range []Version{PG12, PG18} {
		wholeRow := CodeFeatureNotSupported
		if v < PG17 {
			wholeRow = CodeInternalError
		}
		for sql, code := range map[string]string{
			parts + "CREATE INDEX pi ON ONLY p ((a === 1)); CREATE INDEX p1i ON p1 ((a === 1)); ALTER INDEX pi ATTACH PARTITION p1i": "",
			parts + "CREATE INDEX pi ON ONLY p ((a === 1)); CREATE INDEX p1i ON p1 ((a === 2)); ALTER INDEX pi ATTACH PARTITION p1i": CodeInvalidObjectDefinition,
			parts + "CREATE INDEX ix ON p (a) WHERE nosuchfn(p.*)":                                                                   wholeRow,
		} {
			t.Run(fmt.Sprintf("%s/%d", sql, v), func(t *testing.T) {
				err := execAll(loadExprSnapshot(t, v), sql)
				if code == "" {
					if err != nil {
						t.Errorf("got %v", err)
					}
					return
				}
				assertErrorCode(t, err, code)
			})
		}
	}
}

// TestSnapshotKeepsALongExpressionAsWrittenInLinearTime checks that a long
// chain of operators around what a snapshot lacks is kept as written in time
// proportional to its length, not to its square.
func TestSnapshotKeepsALongExpressionAsWrittenInLinearTime(t *testing.T) {
	c := loadExprSnapshot(t, PG18)
	for _, sql := range []string{
		"ALTER TABLE t ALTER COLUMN a SET DEFAULT nosuchfn()" + strings.Repeat(" + 1", 40000),
		"ALTER TABLE t ALTER COLUMN a SET DEFAULT " + strings.Repeat("abs(", 5000) + "nosuchfn()" + strings.Repeat(")", 5000),
	} {
		var err error
		cputime.Within(t, 5*time.Second, sql[:60]+"...", func() { err = execAll(c.Clone(), sql) })
		if err != nil {
			t.Fatal(err)
		}
	}
	// A small call deep inside is still analyzed, and the default depends
	// on what it calls, as PostgreSQL 12.22 and 18.7 record it (2BP01).
	sql := "CREATE FUNCTION g1(int) RETURNS int LANGUAGE sql IMMUTABLE AS 'SELECT $1'; ALTER TABLE t ALTER COLUMN a SET DEFAULT nosuchfn() + g1(1)" +
		strings.Repeat(" + 1", 20) + "; DROP FUNCTION g1(int)"
	assertErrorCode(t, execAll(c.Clone(), sql), CodeDependentObjects)
}

// TestSnapshotRefusesDuplicateStatisticsKeptAsWritten checks that two
// statistics expressions kept as written alike are refused as PostgreSQL 14+
// refuses the same expression twice (42701).
func TestSnapshotRefusesDuplicateStatisticsKeptAsWritten(t *testing.T) {
	assertErrorCode(t, execAll(loadExprSnapshot(t, PG18), "CREATE STATISTICS st ON (a === 1), (a === 1) FROM t"), CodeDuplicateColumn)
	if err := execAll(loadExprSnapshot(t, PG18), "CREATE STATISTICS st ON (a === 1), (a === 2) FROM t"); err != nil {
		t.Error(err)
	}
}
