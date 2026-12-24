package catalog

import (
	"strings"
	"testing"
)

// TestLikeInheritsSystemRelation holds CREATE TABLE ... LIKE and INHERITS
// of a relation PostgreSQL itself defines to what 12.22, 17.12 and 18.7 do.
// LIKE copies a system catalog's or view's columns, their types and
// collations; INHERITS takes a system catalog, not a view, as a parent. The
// columns are not null as the catalog's are: on 12 to 17 those that are
// attnotnull, on 18 those of its not-null constraints, only its primary
// key's, whose names the copy keeps.
func TestLikeInheritsSystemRelation(t *testing.T) {
	const pgClassNotNull17 = "oid,relname,relnamespace,reltype,reloftype,relowner,relam,relfilenode,reltablespace,relpages,reltuples," +
		"relallvisible,reltoastrelid,relhasindex,relisshared,relpersistence,relkind,relnatts,relchecks,relhasrules,relhastriggers," +
		"relhassubclass,relrowsecurity,relforcerowsecurity,relispopulated,relreplident,relispartition,relrewrite,relfrozenxid,relminmxid"
	notNull := func(c *Catalog, name string) (cols string, cons string) {
		rel := c.schemaByName["public"].Relations[name]
		var nn, cn []string
		for _, col := range rel.Columns {
			if col.NotNull {
				nn = append(nn, col.Name)
			}
		}
		for _, con := range c.consByRel[rel.OID] {
			if con.Type == ConstraintNotNull {
				cn = append(cn, con.Name)
			}
		}
		return strings.Join(nn, ","), strings.Join(cn, ",")
	}
	for _, v := range []Version{PG12, PG17, PG18} {
		wantCols, wantCons, ncols := pgClassNotNull17, "", 34
		if v == PG18 {
			wantCols, wantCons, ncols = "oid", "pg_class_oid_not_null", 35
		}
		for _, sql := range []string{
			`CREATE TABLE t (LIKE pg_catalog.pg_class, c integer)`,
			`CREATE TABLE t (c integer) INHERITS (pg_catalog.pg_class)`,
		} {
			c := NewWithVersion(v)
			if err := execSQLErr(c, sql); err != nil {
				t.Errorf("%s on %d: %v", sql, v, err)
				continue
			}
			rel := c.schemaByName["public"].Relations["t"]
			if len(rel.Columns) != ncols {
				t.Errorf("%s on %d: %d columns, want %d", sql, v, len(rel.Columns), ncols)
			}
			if relname := rel.Columns[rel.colByName["relname"]]; c.collationName(relname.Collation) != "C" {
				t.Errorf("%s on %d: relname has collation %s, want C", sql, v, c.collationName(relname.Collation))
			}
			if cols, cons := notNull(c, "t"); cols != wantCols || cons != wantCons {
				t.Errorf("%s on %d: not null %s, constraints %s; want %s, %s", sql, v, cols, cons, wantCols, wantCons)
			}
		}
	}

	const child = `CREATE TABLE t (c int) INHERITS (pg_catalog.pg_class);`
	for _, tc := range []struct {
		name, setup, sql string
		want             answers
	}{
		{"no_inherit", child, `ALTER TABLE t NO INHERIT pg_catalog.pg_class`, answers{{PG12, "ok"}}},
		{"inherit_again", child, `ALTER TABLE t INHERIT pg_catalog.pg_class`, answers{{PG12, "42501"}}},
		{"drop_not_null_relname", child, `ALTER TABLE t ALTER COLUMN relname DROP NOT NULL`, answers{{PG12, "ok"}}},
		{"drop_not_null_oid", child, `ALTER TABLE t ALTER COLUMN oid DROP NOT NULL`, answers{{PG12, "ok"}, {PG18, "42P16"}}},
		{"drop_constraint_oid_not_null", child, `ALTER TABLE t DROP CONSTRAINT pg_class_oid_not_null`, answers{{PG12, "42704"}, {PG18, "42P16"}}},
		{"add_column", child, `ALTER TABLE t ADD COLUMN d int`, answers{{PG12, "ok"}}},
		{"drop_table", child, `DROP TABLE t`, answers{{PG12, "ok"}}},
		{"inherits_view", "", `CREATE TABLE l () INHERITS (pg_catalog.pg_tables)`, answers{{PG12, "42809"}}},
		{"inherits_twice", "", `CREATE TABLE l () INHERITS (pg_catalog.pg_class, pg_class)`, answers{{PG12, "42P07"}}},
		{"like_view", "", `CREATE TABLE l (LIKE pg_catalog.pg_tables)`, answers{{PG12, "ok"}}},
		{"like_information_schema", "", `CREATE TABLE l (LIKE information_schema.tables)`, answers{{PG12, "ok"}}},
	} {
		for _, v := range []Version{PG12, PG17, PG18} {
			c := NewWithVersion(v)
			if tc.setup != "" {
				execSQL(t, c, tc.setup)
			}
			got := "ok"
			if err := execSQLErr(c, tc.sql); err != nil {
				got = errorVerdict(err)
			}
			if want := tc.want.at(v); got != want {
				t.Errorf("%s on %d: got %s, want %s", tc.name, v, got, want)
			}
			if tc.name == "like_view" && got == "ok" {
				if cols, _ := notNull(c, "l"); cols != "" {
					t.Errorf("like_view on %d: not null %s, want none", v, cols)
				}
			}
		}
	}
}
