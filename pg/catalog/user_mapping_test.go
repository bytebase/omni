package catalog

import "testing"

// TestUserMappingTargets holds CREATE, ALTER and DROP USER MAPPING to
// PostgreSQL 12.22's and 18.7's answers (and the DDL corpus's cum, aum and
// dum rows): the role is looked up, unless PUBLIC, quoted or not, then the
// server, whatever IF NOT EXISTS says; DROP's IF EXISTS skips the statement
// for a missing role or server. Whether the mapping exists the catalog,
// keeping none, does not check.
func TestUserMappingTargets(t *testing.T) {
	const setup = `CREATE FOREIGN DATA WRAPPER w;
CREATE SERVER s FOREIGN DATA WRAPPER w;
CREATE ROLE r;`
	const ok = "ok"
	tests := []struct {
		sql string
		// want is the SQLSTATE of 12.22 and 18.7, which agree, or ok.
		want string
	}{
		{"CREATE USER MAPPING FOR r SERVER s", ok},
		{"CREATE USER MAPPING FOR PUBLIC SERVER no_such", CodeUndefinedObject},
		{`CREATE USER MAPPING FOR "public" SERVER s`, ok},
		{"CREATE USER MAPPING FOR no_such_role SERVER s", CodeUndefinedObject},
		{"CREATE USER MAPPING FOR no_such_role SERVER no_such", CodeUndefinedObject},
		{"CREATE USER MAPPING IF NOT EXISTS FOR no_such_role SERVER s", CodeUndefinedObject},
		{"CREATE USER MAPPING IF NOT EXISTS FOR r SERVER no_such", CodeUndefinedObject},
		{"CREATE USER MAPPING FOR SESSION_USER SERVER s", ok},
		{"CREATE USER MAPPING FOR CURRENT_USER SERVER no_such", CodeUndefinedObject},
		{"CREATE USER MAPPING FOR USER SERVER s", ok},
		{"CREATE USER MAPPING FOR pg_monitor SERVER s", ok},
		{"CREATE USER MAPPING FOR postgres SERVER s", ok},
		{"DROP USER MAPPING IF EXISTS FOR no_such_role SERVER no_such", ok},
		{"DROP USER MAPPING IF EXISTS FOR CURRENT_USER SERVER no_such", ok},
		{"DROP USER MAPPING IF EXISTS FOR PUBLIC SERVER no_such", ok},
		{"DROP USER MAPPING FOR CURRENT_USER SERVER no_such", CodeUndefinedObject},
		{"DROP USER MAPPING FOR PUBLIC SERVER no_such", CodeUndefinedObject},
		{"DROP USER MAPPING FOR no_such_role SERVER s", CodeUndefinedObject},
		{"ALTER USER MAPPING FOR PUBLIC SERVER no_such OPTIONS (a '1')", CodeUndefinedObject},
		{"ALTER USER MAPPING FOR no_such_role SERVER s OPTIONS (a '1')", CodeUndefinedObject},
	}
	for _, tt := range tests {
		for _, v := range []Version{PG12, PG18} {
			c := NewWithVersion(v)
			execSQL(t, c, setup)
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

// TestPredefinedRoles holds the predefined roles of each release, which a
// statement may name though no statement made them, to PostgreSQL 12.22's
// to 18.7's answers to CREATE USER MAPPING FOR the role: each release's
// roles exist, a later release's do not, nor does another name beginning
// pg_.
func TestPredefinedRoles(t *testing.T) {
	const setup = `CREATE FOREIGN DATA WRAPPER w;
CREATE SERVER s FOREIGN DATA WRAPPER w;`
	tests := []struct {
		role string
		// from is the first release holding the role, 0 for none.
		from Version
	}{
		{"pg_signal_backend", PG12},
		{"pg_monitor", PG12},
		{"pg_database_owner", PG14},
		{"pg_checkpoint", PG15},
		{"pg_create_subscription", PG16},
		{"pg_maintain", PG17},
		{"pg_signal_autovacuum_worker", PG18},
		{"pg_no_such", 0},
	}
	for _, tt := range tests {
		for _, v := range []Version{PG12, PG13, PG14, PG15, PG16, PG17, PG18} {
			c := NewWithVersion(v)
			execSQL(t, c, setup)
			err := execSQLErr(c, "CREATE USER MAPPING FOR "+tt.role+" SERVER s")
			want := tt.from != 0 && v >= tt.from
			if (err == nil) != want {
				t.Errorf("%d %s: got %v, want the role to exist: %v", v, tt.role, err, want)
			}
		}
	}
}

// TestDropPredefinedRole holds what a predefined role, which is pinned,
// refuses to PostgreSQL 12.22's and 18.7's answers: DROP ROLE, with IF
// EXISTS too, after skipping a missing role before it; RENAME; and DROP
// OWNED and REASSIGN OWNED BY it, though one may take its objects and SET
// ROLE may name it. A predefined role of a later release does not exist.
func TestDropPredefinedRole(t *testing.T) {
	const ok = "ok"
	tests := []struct {
		sql        string
		pg12, pg18 string
	}{
		{"DROP ROLE pg_monitor", CodeDependentObjects, CodeDependentObjects},
		{"DROP ROLE IF EXISTS pg_monitor", CodeDependentObjects, CodeDependentObjects},
		{"DROP ROLE IF EXISTS pg_database_owner", ok, CodeDependentObjects},
		{"DROP ROLE IF EXISTS no_such, pg_monitor", CodeDependentObjects, CodeDependentObjects},
		{"ALTER ROLE pg_monitor RENAME TO x", CodeReservedName, CodeReservedName},
		{"CREATE ROLE ru; REASSIGN OWNED BY pg_monitor TO ru", CodeDependentObjects, CodeDependentObjects},
		{"CREATE ROLE ru; REASSIGN OWNED BY ru, pg_monitor TO ru", CodeDependentObjects, CodeDependentObjects},
		{"CREATE ROLE ru; REASSIGN OWNED BY ru TO pg_monitor", ok, ok},
		{"DROP OWNED BY pg_monitor", CodeDependentObjects, CodeDependentObjects},
		{"CREATE ROLE ru; DROP OWNED BY ru, pg_monitor", CodeDependentObjects, CodeDependentObjects},
		{"SET ROLE pg_monitor", ok, ok},
	}
	for _, tt := range tests {
		for _, r := range []struct {
			v    Version
			want string
		}{{PG12, tt.pg12}, {PG18, tt.pg18}} {
			c := NewWithVersion(r.v)
			err := execSQLErr(c, tt.sql)
			got := sqlstate(err)
			switch {
			case err == nil:
				got = ok
			case got == "":
				got = err.Error()
			}
			if got != r.want {
				t.Errorf("%d %s: got %s, want %s", r.v, tt.sql, got, r.want)
			}
		}
	}
}
