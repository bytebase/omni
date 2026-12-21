package catalog

import (
	"context"
	"strings"
	"testing"

	"github.com/bytebase/omni/metadata"
)

// TestParseVersion reads the release of each form a PostgreSQL version takes:
// pg/driver's SyncInstance writes major.minor.patch from server_version_num
// (testdata/sync/instance.json in pg/driver holds each pinned server's), the
// server's server_version, and server_version_num itself.
func TestParseVersion(t *testing.T) {
	for version, want := range map[string]Version{
		"18.0.7":                         PG18,
		"19.0.1":                         PG18,
		"17.0.12":                        PG17,
		"16.0.16":                        PG16,
		"15.0.20":                        PG15,
		"14.0.25":                        PG14,
		"13.0.23":                        PG13,
		"12.0.22":                        PG12,
		"11.0.22":                        PG12,
		"9.6.24":                         PG12,
		" 18.0.7 ":                       PG18,
		"18.7":                           PG18,
		"17.12":                          PG17,
		"13.23":                          PG13,
		"18beta1":                        PG18,
		"18.7 (Debian 18.7-1.pgdg120+1)": PG18,
		"180007":                         PG18,
		"170012":                         PG17,
		"140025":                         PG14,
		"90624":                          PG12,
		"":                               0,
		"   ":                            0,
		"unknown":                        0,
		"v18.0.7":                        0,
		"0.1":                            0,
	} {
		if got := ParseVersion(version); got != want {
			t.Errorf("ParseVersion(%q) = %d, want %d", version, got, want)
		}
	}
}

// TestGuessedNotNullNamesYield loads, at PostgreSQL 18, a snapshot whose
// constraints take the names the catalog gives its NOT NULL constraints: a
// CHECK, a foreign key, a unique constraint and an exclusion constraint on a
// table, a CHECK on a partition with the name its parent's NOT NULL
// constraint passes down, and a CHECK on a foreign table. The sync records no
// NOT NULL constraint's name, so the catalog guesses each, and a guess gives
// up its name to a constraint that names it, in the snapshot or in a later
// statement, rather than refuse what a server whose NOT NULL constraint has
// another name takes. A NOT NULL constraint a statement creates keeps its
// name, as PostgreSQL 18 does.
func TestGuessedNotNullNamesYield(t *testing.T) {
	notNull := func(name string) *metadata.ColumnMetadata {
		return &metadata.ColumnMetadata{Name: name, Type: "integer", Nullable: false}
	}
	table := func(name string, checks ...*metadata.CheckConstraintMetadata) *metadata.TableMetadata {
		return &metadata.TableMetadata{Name: name, Columns: []*metadata.ColumnMetadata{notNull("a")}, CheckConstraints: checks}
	}
	m := &metadata.DatabaseSchemaMetadata{
		Schemas: []*metadata.SchemaMetadata{{
			Name: "public",
			Tables: []*metadata.TableMetadata{{
				Name:             "t",
				Columns:          []*metadata.ColumnMetadata{notNull("a"), notNull("b"), notNull("c"), notNull("d")},
				CheckConstraints: []*metadata.CheckConstraintMetadata{{Name: "t_a_not_null", Expression: "(a > 0)"}},
				ForeignKeys: []*metadata.ForeignKeyMetadata{{Name: "t_b_not_null", Columns: []string{"b"}, ReferencedSchema: "public", ReferencedTable: "t",
					ReferencedColumns: []string{"c"}, OnDelete: "NO ACTION", OnUpdate: "NO ACTION", MatchType: "SIMPLE"}},
				Indexes: []*metadata.IndexMetadata{{Name: "t_c_not_null", Expressions: []string{"c"}, Unique: true, IsConstraint: true, Type: "btree",
					Definition: "CREATE UNIQUE INDEX t_c_not_null ON public.t USING btree (c)"}},
				ExcludeConstraints: []*metadata.ExcludeConstraintMetadata{{Name: "t_d_not_null", Expression: "EXCLUDE USING btree (d WITH =)"}},
			}, {
				Name:    "p",
				Columns: []*metadata.ColumnMetadata{notNull("k")},
				Partitions: []*metadata.TablePartitionMetadata{{
					Name: "p_1", Type: metadata.TablePartitionMetadata_RANGE, Expression: "RANGE (k)", Value: "FOR VALUES FROM (0) TO (10)",
					CheckConstraints: []*metadata.CheckConstraintMetadata{{Name: "p_k_not_null", Expression: "(k >= 0)"}},
				}},
			},
				table("s"), table("r", &metadata.CheckConstraintMetadata{Name: "r_k", Expression: "(a > 0)"}), table("q"),
			},
			ExternalTables: []*metadata.ExternalTableMetadata{{
				Name:               "f",
				ExternalServerName: "srv",
				Columns:            []*metadata.ColumnMetadata{notNull("a")},
				CheckConstraints:   []*metadata.CheckConstraintMetadata{{Name: "f_a_not_null", Expression: "(a > 0)"}},
			}},
		}},
		ForeignDataWrappers: []*metadata.ForeignDataWrapperMetadata{{Name: "w"}},
		ForeignServers:      []*metadata.ForeignServerMetadata{{Name: "srv", Fdw: "w"}},
	}
	c := NewWithVersion(PG18)
	report, err := c.LoadMetadata(context.Background(), m, LoadMetadataOptions{Full: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Degraded) > 0 || len(report.Missing) > 0 {
		t.Fatalf("the snapshot does not load in full: degraded %v, missing %v", report.Degraded, report.Missing)
	}
	for _, sql := range []string{
		"ALTER TABLE s ADD CONSTRAINT s_a_not_null CHECK (a < 100)",
		"ALTER TABLE r RENAME CONSTRAINT r_k TO r_a_not_null",
		"ALTER TABLE q ADD COLUMN b integer CONSTRAINT q_a_not_null NOT NULL",
	} {
		if _, err := c.Exec(sql, nil); err != nil {
			t.Errorf("%s: %v", sql, err)
		}
	}
	for rel, want := range map[string]map[string]ConstraintType{
		"t": {
			"t_a_not_null": ConstraintCheck, "t_a_not_null1": ConstraintNotNull,
			"t_b_not_null": ConstraintFK, "t_b_not_null1": ConstraintNotNull,
			"t_c_not_null": ConstraintUnique, "t_c_not_null1": ConstraintNotNull,
			"t_d_not_null": ConstraintExclude, "t_d_not_null1": ConstraintNotNull,
		},
		"p":   {"p_k_not_null": ConstraintNotNull},
		"p_1": {"p_k_not_null": ConstraintCheck, "p_1_k_not_null": ConstraintNotNull},
		"f":   {"f_a_not_null": ConstraintCheck, "f_a_not_null1": ConstraintNotNull},
		"s":   {"s_a_not_null": ConstraintCheck, "s_a_not_null1": ConstraintNotNull},
		"r":   {"r_a_not_null": ConstraintCheck, "r_a_not_null1": ConstraintNotNull},
		"q":   {"q_a_not_null": ConstraintNotNull, "q_a_not_null1": ConstraintNotNull},
	} {
		got := map[string]ConstraintType{}
		for _, con := range c.ConstraintsOf(requireRelation(t, c, "public", rel).OID) {
			got[con.Name] = con.Type
		}
		for name, typ := range want {
			if got[name] != typ {
				t.Errorf("%s: constraint %s is %q, want %q (constraints %v)", rel, name, got[name], typ, got)
			}
		}
	}
	// A guessed NOT NULL constraint takes the name a NOT NULL table
	// constraint gives its column, which a server whose constraint has that
	// name takes (18.7: CREATE TABLE y (a int CONSTRAINT a_nn NOT NULL);
	// ALTER TABLE y ADD CONSTRAINT a_nn NOT NULL a).
	if _, err := c.Exec("ALTER TABLE s ADD CONSTRAINT s_a_nn NOT NULL a", nil); err != nil {
		t.Errorf("a NOT NULL table constraint on a guessed one: %v", err)
	} else if got := c.notNullConstraintName(requireRelation(t, c, "public", "s"), 1); got != "s_a_nn" {
		t.Errorf("the guessed NOT NULL constraint is %q, want s_a_nn", got)
	}
	// A NOT NULL constraint the catalog created from a statement is no guess,
	// and 18.7 refuses both.
	for _, sql := range []string{"ALTER TABLE z ADD CONSTRAINT z_a_not_null CHECK (a > 0)", "ALTER TABLE z ADD CONSTRAINT a_nn NOT NULL a"} {
		code, _ := execCodeVersion(t, PG18, "CREATE TABLE z (a int NOT NULL);", sql)
		if want := map[bool]string{true: CodeDuplicateObject, false: CodeObjectNotInPrerequisiteState}[strings.Contains(sql, "CHECK")]; code != want {
			t.Errorf("%s on a created NOT NULL constraint: code %q, want %q", sql, code, want)
		}
	}
}
