package catalog

import "testing"

// TestViewToastOptions pins that a view takes storage parameters in the
// toast namespace and reads none of them, whatever their names or values,
// while another namespace and an unknown main parameter are refused, as
// PostgreSQL 12.22 and 18.7 answered.
func TestViewToastOptions(t *testing.T) {
	setup := `CREATE TABLE t (a int, b text); CREATE VIEW v AS SELECT a FROM t;`
	for _, tc := range []struct{ stmt, want string }{
		{`CREATE VIEW v2 WITH (toast.autovacuum_enabled = false) AS SELECT 1 AS a`, ""},
		{`CREATE VIEW v2 WITH (toast.nosuch = 1) AS SELECT 1 AS a`, ""},
		{`CREATE VIEW v2 WITH (toast.autovacuum_enabled = 'maybe') AS SELECT 1 AS a`, ""},
		{`CREATE VIEW v2 WITH (toast.fillfactor = 50) AS SELECT 1 AS a`, ""},
		{`CREATE VIEW v2 WITH (toast.x = 1, toast.x = 2) AS SELECT 1 AS a`, ""},
		{`CREATE VIEW v2 WITH (toast.x) AS SELECT 1 AS a`, ""},
		{`CREATE VIEW v2 WITH (toast."a=b" = 1) AS SELECT 1 AS a`, ""},
		{`CREATE VIEW v2 WITH (foo.bar = 1) AS SELECT 1 AS a`, CodeInvalidParameterValue},
		{`CREATE OR REPLACE VIEW v WITH (toast.nosuch = 1, check_option = local) AS SELECT a FROM t`, ""},
		{`ALTER VIEW v SET (toast.autovacuum_enabled = false)`, ""},
		{`ALTER VIEW v RESET (toast.autovacuum_enabled)`, ""},
		{`ALTER TABLE v SET (toast.nosuch = 1)`, ""},
		{`ALTER VIEW v SET (nosuch = 1)`, CodeInvalidParameterValue},
		{`CREATE MATERIALIZED VIEW mv WITH (toast.nosuch = 1) AS SELECT 1 AS a`, CodeInvalidParameterValue},
	} {
		for _, v := range []Version{PG12, PG18} {
			if got, _ := execCodeVersion(t, v, setup, tc.stmt); got != tc.want {
				t.Errorf("PG%d %s: code %q, want %q", v, tc.stmt, got, tc.want)
			}
		}
	}
	_, c := execCodeVersion(t, PG18, setup, `ALTER VIEW v SET (toast.nosuch = 1, security_barrier = true)`)
	if v := c.GetRelation("public", "v"); !v.SecurityBarrier || len(v.Options) != 0 {
		t.Errorf("v: security_barrier %v, options %q; want true and none", v.SecurityBarrier, v.Options)
	}

	// A toast parameter named as a view's own changes nothing, but
	// DefineView reads any parameter named check_option as asking for an
	// automatically updatable view (PostgreSQL 18.7).
	setup18 := setup + ` CREATE VIEW vb WITH (security_barrier = true, security_invoker = true) AS SELECT a FROM t;`
	if got, _ := execCodeVersion(t, PG18, setup18, `CREATE VIEW v2 WITH (toast.check_option = local) AS SELECT 1 AS a`); got != CodeFeatureNotSupported {
		t.Errorf("toast.check_option on a view that is not updatable: code %q, want %q", got, CodeFeatureNotSupported)
	}
	for _, tc := range []struct {
		stmt, view                string
		barrier, invoker, checked bool
	}{
		{`ALTER VIEW v SET (toast.security_barrier = true, toast.security_invoker = true, toast.check_option = local)`, "v", false, false, false},
		{`CREATE VIEW v3 WITH (toast.security_barrier = true) AS SELECT a FROM t`, "v3", false, false, false},
		{`ALTER VIEW vb RESET (toast.security_barrier, toast.security_invoker)`, "vb", true, true, false},
		{`CREATE OR REPLACE VIEW v WITH (toast.check_option = cascaded) AS SELECT 1 AS a, a AS b FROM t`, "v", false, false, false},
	} {
		code, c := execCodeVersion(t, PG18, setup18, tc.stmt)
		if code != "" {
			t.Errorf("%s: code %q", tc.stmt, code)
			continue
		}
		v := c.GetRelation("public", tc.view)
		if v.SecurityBarrier != tc.barrier || v.SecurityInvoker != tc.invoker || (v.CheckOption != 0) != tc.checked {
			t.Errorf("%s: barrier %v invoker %v check %q", tc.stmt, v.SecurityBarrier, v.SecurityInvoker, v.CheckOption)
		}
	}
}
