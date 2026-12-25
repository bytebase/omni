package catalog

import (
	"slices"
	"testing"
)

// TestSequenceRowType holds what a sequence's row type does to what
// PostgreSQL 12.22, 13.23 and 14.25 answered: before 14 a type name finds
// it, so OF refuses it as no composite type, ALTER TYPE as a table's row
// type and ALTER DOMAIN as no domain (42809), and renaming or moving the
// sequence onto a type's name is refused (42710) but for an implicit array
// type, which moves out of the way. From 14 a sequence has no row type.
func TestSequenceRowType(t *testing.T) {
	const fixture = `CREATE SEQUENCE s; CREATE TABLE t0 (a int); CREATE SCHEMA o;`
	cases := []struct {
		name, sql string
		want      answers
	}{
		{"create_of", `CREATE TABLE t OF s`, answers{{PG12, "42809"}, {PG14, "42704"}}},
		{"alter_table_of", `ALTER TABLE t0 OF s`, answers{{PG12, "42809"}, {PG14, "42704"}}},
		{"owner", `ALTER TYPE s OWNER TO postgres`, answers{{PG12, "42809"}, {PG14, "42704"}}},
		{"rename_type", `ALTER TYPE s RENAME TO s2`, answers{{PG12, "42809"}, {PG14, "42704"}}},
		{"set_schema_type", `ALTER TYPE s SET SCHEMA o`, answers{{PG12, "42809"}, {PG14, "42704"}}},
		{"domain_owner", `ALTER DOMAIN s OWNER TO postgres`, answers{{PG12, "42809"}, {PG14, "42704"}}},
		{"rename_seq_onto_type", `CREATE TYPE e AS ENUM (); ALTER SEQUENCE s RENAME TO e`, answers{{PG12, "42710"}, {PG14, "ok"}}},
		{"set_schema_seq_onto_type", `CREATE TYPE o.s AS ENUM (); ALTER SEQUENCE s SET SCHEMA o`, answers{{PG12, "42710"}, {PG14, "ok"}}},
		{"rename_seq_onto_array", `CREATE TYPE f AS ENUM (); ALTER SEQUENCE s RENAME TO _f`, answers{{PG12, "ok"}}},
	}
	for _, tc := range cases {
		for _, v := range []Version{PG12, PG13, PG14, PG18} {
			c := NewWithVersion(v)
			execSQL(t, c, fixture)
			got := "ok"
			res, err := c.Exec(tc.sql, nil)
			if err != nil {
				t.Fatalf("%s on %d: %v", tc.name, v, err)
			}
			for _, r := range res {
				if r.Error != nil {
					got = errorVerdict(r.Error)
					break
				}
			}
			if want := tc.want.at(v); got != want {
				t.Errorf("%s on %d: %s\n  got %s, want %s", tc.name, v, tc.sql, got, want)
			}
		}
	}

	// An array name passes over a sequence's row type too (13.23: f's
	// array moves to ___f, and g's is __g).
	for _, v := range []Version{PG12, PG13} {
		c := NewWithVersion(v)
		execSQL(t, c, fixture+` CREATE SEQUENCE __f; CREATE TYPE f AS ENUM (); ALTER SEQUENCE s RENAME TO _f; CREATE TABLE t (a ___f);
CREATE SEQUENCE _g; CREATE TYPE g AS ENUM ();`)
		if g := c.typeByName[typeKey{ns: PublicNamespace, name: "g"}]; g == nil || c.typeByOID[g.Array] == nil || c.typeByOID[g.Array].TypeName != "__g" {
			t.Errorf("on %d: g's array is not __g", v)
		}
	}

	// 12.22 moves f's array to __f for the sequence's row type; 14.25 keeps _f.
	for _, run := range []struct {
		v    Version
		want []string
	}{{PG12, []string{"__f", "_t0"}}, {PG14, []string{"_f", "_t0"}}} {
		c := NewWithVersion(run.v)
		execSQL(t, c, fixture+` CREATE TYPE f AS ENUM (); ALTER SEQUENCE s RENAME TO _f;`)
		var arrays []string
		for _, bt := range c.typeByOID {
			if bt.OID >= FirstNormalObjectId && bt.Namespace == PublicNamespace && bt.Elem != 0 {
				arrays = append(arrays, bt.TypeName)
			}
		}
		slices.Sort(arrays)
		if !slices.Equal(arrays, run.want) {
			t.Errorf("on %d: f's array is %v, want %v", run.v, arrays, run.want)
		}
	}
}
