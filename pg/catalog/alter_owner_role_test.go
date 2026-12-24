package catalog

import "testing"

// TestAlterOwnerRoleOfUnkeptObjects holds ALTER PUBLICATION, SUBSCRIPTION
// and LARGE OBJECT ... OWNER TO, whose objects the catalog does not keep,
// to PostgreSQL 12.22's and 18.7's answers (and the DDL corpus's
// own.publication rows): the new owner is looked up before the object, so
// a missing role, or PUBLIC, is refused.
func TestAlterOwnerRoleOfUnkeptObjects(t *testing.T) {
	const ok = "ok"
	tests := []struct {
		sql string
		// want is the SQLSTATE of 12.22 and 18.7, which agree, or ok.
		want string
	}{
		{"ALTER PUBLICATION p OWNER TO no_such_role", CodeUndefinedObject},
		{"ALTER PUBLICATION p OWNER TO public", CodeUndefinedObject},
		{"ALTER PUBLICATION p OWNER TO CURRENT_USER", ok},
		{"ALTER SUBSCRIPTION no_such OWNER TO no_such_role", CodeUndefinedObject},
		{"ALTER LARGE OBJECT 4242 OWNER TO no_such_role", CodeUndefinedObject},
	}
	for _, tt := range tests {
		for _, v := range []Version{PG12, PG18} {
			c := NewWithVersion(v)
			execSQL(t, c, "CREATE PUBLICATION p")
			err := execSQLErr(c, tt.sql)
			got := sqlstate(err)
			switch {
			case err == nil:
				got = ok
			case got == "":
				got = err.Error()
			}
			if got != tt.want {
				t.Errorf("%d %s: got %s, want %s", v, tt.sql, got, tt.want)
			}
		}
	}
}
