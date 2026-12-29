package catalog

import "testing"

// TestRangeOwnerLeavesMultirange holds ALTER TYPE ... OWNER TO of a range to
// what the DDL corpus records (own.type.range): from 17 the range's
// multirange and its array take the new owner with the range and its array,
// and before they keep theirs.
func TestRangeOwnerLeavesMultirange(t *testing.T) {
	for _, v := range []Version{PG14, PG16, PG17, PG18} {
		c := NewWithVersion(v)
		execSQL(t, c, `CREATE ROLE owner_a; CREATE TYPE r AS RANGE (SUBTYPE = int4); ALTER TYPE r OWNER TO owner_a;`)
		rng := c.typeByName[typeKey{ns: PublicNamespace, name: "r"}]
		mr := c.typeByName[typeKey{ns: PublicNamespace, name: "r_multirange"}]
		if got := c.typeOwners[rng.OID]; got != "owner_a" {
			t.Errorf("on %d: range owner %q, want owner_a", v, got)
		}
		if got := c.typeOwners[rng.Array]; got != "owner_a" {
			t.Errorf("on %d: range array owner %q, want owner_a", v, got)
		}
		want := "postgres"
		if v >= PG17 {
			want = "owner_a"
		}
		if got := c.typeOwners[mr.OID]; got != want {
			t.Errorf("on %d: multirange owner %q, want %q", v, got, want)
		}
		if got := c.typeOwners[mr.Array]; got != want {
			t.Errorf("on %d: multirange array owner %q, want %q", v, got, want)
		}
	}
}
