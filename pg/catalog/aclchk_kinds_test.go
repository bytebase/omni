package catalog

import (
	"testing"
)

// grantFixture is what each grant case runs on: a role, and in schema s
// a table, a view, a materialized view, a partitioned table and its
// partition, a sequence, a composite type, a function, a procedure, an
// aggregate, a foreign-data wrapper, its server and a foreign table; e is
// an empty schema.
const grantFixture = `CREATE ROLE r;
CREATE SCHEMA s; CREATE SCHEMA e;
CREATE TABLE s.t (a int); CREATE VIEW s.v AS SELECT 1 AS x; CREATE MATERIALIZED VIEW s.mv AS SELECT 1 AS x;
CREATE TABLE s.p (a int) PARTITION BY RANGE (a); CREATE TABLE s.p1 PARTITION OF s.p FOR VALUES FROM (0) TO (10);
CREATE SEQUENCE s.seq; CREATE TYPE s.ty AS (a int);
CREATE FUNCTION s.f() RETURNS int LANGUAGE sql AS 'SELECT 1';
CREATE PROCEDURE s.pr() LANGUAGE sql AS 'SELECT 1';
CREATE AGGREGATE s.ag(int) (SFUNC = int4pl, STYPE = int);
CREATE FOREIGN DATA WRAPPER w; CREATE SERVER srv FOREIGN DATA WRAPPER w;
CREATE FOREIGN TABLE s.ft (a int) SERVER srv;`

// answers are what PostgreSQL does with a statement from each release on:
// the release an answer starts at, and the answer, "ok" or the SQLSTATE,
// "ok+<SQLSTATE>" for a warning.
type answers []struct {
	from Version
	code string
}

func (a answers) at(v Version) string {
	code := ""
	for _, x := range a {
		if v >= x.from {
			code = x.code
		}
	}
	return code
}

// TestGrantObjectKinds holds GRANT and REVOKE on each kind of object, ALL
// ... IN SCHEMA, a sequence a TABLE grant names, column privileges and the
// privileges releases add or drop to what PostgreSQL does: the answers are
// PostgreSQL 12.22's and 18.7's, and 13.23's, 16.16's and 17.12's where
// they change between releases. A row with holdsNone names a database,
// language, large object, tablespace or parameter that does not exist,
// which PostgreSQL refuses with that code: the catalog holds none of these,
// so it takes any name.
func TestGrantObjectKinds(t *testing.T) {
	cases := []struct {
		name      string
		sql       string
		want      answers
		holdsNone string
	}{
		{"db.connect", `GRANT CONNECT ON DATABASE postgres TO r`, answers{{PG12, "ok"}}, ""},
		{"db.missing", `GRANT CONNECT ON DATABASE no_such_db TO r`, answers{{PG12, "ok"}}, "3D000"},
		{"db.all_privs", `GRANT CREATE, TEMP, TEMPORARY, CONNECT ON DATABASE postgres TO r`, answers{{PG12, "ok"}}, ""},
		{"db.usage", `GRANT USAGE ON DATABASE postgres TO r`, answers{{PG12, "0LP01"}}, ""},
		{"db.all", `GRANT ALL ON DATABASE postgres TO r`, answers{{PG12, "ok"}}, ""},
		{"db.revoke", `REVOKE CONNECT ON DATABASE postgres FROM r`, answers{{PG12, "ok"}}, ""},
		{"db.public_grant_option", `GRANT CONNECT ON DATABASE postgres TO PUBLIC WITH GRANT OPTION`, answers{{PG12, "0LP01"}}, ""},
		{"fdw.usage", `GRANT USAGE ON FOREIGN DATA WRAPPER w TO r`, answers{{PG12, "ok"}}, ""},
		{"fdw.missing", `GRANT USAGE ON FOREIGN DATA WRAPPER no_such_fdw TO r`, answers{{PG12, "42704"}}, ""},
		{"fdw.select", `GRANT SELECT ON FOREIGN DATA WRAPPER w TO r`, answers{{PG12, "0LP01"}}, ""},
		{"fdw.revoke", `REVOKE USAGE ON FOREIGN DATA WRAPPER w FROM r`, answers{{PG12, "ok"}}, ""},
		{"srv.usage", `GRANT USAGE ON FOREIGN SERVER srv TO r`, answers{{PG12, "ok"}}, ""},
		{"srv.missing", `GRANT USAGE ON FOREIGN SERVER no_such_srv TO r`, answers{{PG12, "42704"}}, ""},
		{"srv.select", `GRANT SELECT ON FOREIGN SERVER srv TO r`, answers{{PG12, "0LP01"}}, ""},
		{"lang.plpgsql", `GRANT USAGE ON LANGUAGE plpgsql TO r`, answers{{PG12, "ok"}}, ""},
		{"lang.sql", `GRANT USAGE ON LANGUAGE sql TO r`, answers{{PG12, "ok"}}, ""},
		{"lang.c", `GRANT USAGE ON LANGUAGE c TO r`, answers{{PG12, "42809"}}, ""},
		{"lang.internal", `GRANT USAGE ON LANGUAGE internal TO r`, answers{{PG12, "42809"}}, ""},
		{"lang.revoke_c", `REVOKE USAGE ON LANGUAGE c FROM r`, answers{{PG12, "42809"}}, ""},
		{"lang.missing", `GRANT USAGE ON LANGUAGE no_such_lang TO r`, answers{{PG12, "ok"}}, "42704"},
		{"lang.execute", `GRANT EXECUTE ON LANGUAGE plpgsql TO r`, answers{{PG12, "0LP01"}}, ""},
		{"lo.grant", `GRANT SELECT, UPDATE ON LARGE OBJECT 4242001 TO r`, answers{{PG12, "ok"}}, ""},
		{"lo.missing", `GRANT SELECT ON LARGE OBJECT 4242002 TO r`, answers{{PG12, "ok"}}, "42704"},
		{"lo.usage", `GRANT USAGE ON LARGE OBJECT 4242001 TO r`, answers{{PG12, "0LP01"}}, ""},
		{"lo.negative", `GRANT SELECT ON LARGE OBJECT -1 TO r`, answers{{PG12, "ok"}}, "42704"},
		{"ts.create", `GRANT CREATE ON TABLESPACE pg_default TO r`, answers{{PG12, "ok"}}, ""},
		{"ts.missing", `GRANT CREATE ON TABLESPACE no_such_ts TO r`, answers{{PG12, "ok"}}, "42704"},
		{"ts.usage", `GRANT USAGE ON TABLESPACE pg_default TO r`, answers{{PG12, "0LP01"}}, ""},
		{"param.set", `GRANT SET ON PARAMETER work_mem TO r`, answers{{PG12, "42601"}, {PG15, "ok"}}, ""},
		{"param.both", `GRANT SET, ALTER SYSTEM ON PARAMETER work_mem, my.custom TO r`, answers{{PG12, "42601"}, {PG15, "ok"}}, ""},
		{"param.unknown", `GRANT SET ON PARAMETER no_such_param TO r`, answers{{PG12, "42601"}, {PG15, "ok"}}, "42704"},
		{"param.select", `GRANT SELECT ON PARAMETER work_mem TO r`, answers{{PG12, "42601"}, {PG15, "0LP01"}}, ""},
		{"param.revoke_never", `REVOKE SET ON PARAMETER never.granted FROM r`, answers{{PG12, "42601"}, {PG15, "ok"}}, ""},
		{"param.all", `GRANT ALL ON PARAMETER work_mem TO r`, answers{{PG12, "42601"}, {PG15, "ok"}}, ""},
		{"all_tables", `GRANT SELECT ON ALL TABLES IN SCHEMA s TO r`, answers{{PG12, "ok"}}, ""},
		{"all_tables.missing", `GRANT SELECT ON ALL TABLES IN SCHEMA s, no_such_schema TO r`, answers{{PG12, "3F000"}}, ""},
		{"all_tables.usage", `GRANT USAGE ON ALL TABLES IN SCHEMA s TO r`, answers{{PG12, "0LP01"}}, ""},
		{"all_tables.usage_empty", `GRANT USAGE ON ALL TABLES IN SCHEMA e TO r`, answers{{PG12, "ok"}}, ""},
		{"all_tables.all", `GRANT ALL ON ALL TABLES IN SCHEMA s TO r`, answers{{PG12, "ok"}}, ""},
		{"all_tables.revoke", `GRANT SELECT ON ALL TABLES IN SCHEMA s TO r; REVOKE ALL ON ALL TABLES IN SCHEMA s FROM r`, answers{{PG12, "ok"}}, ""},
		{"all_tables.columns", `GRANT SELECT (a) ON ALL TABLES IN SCHEMA s TO r`, answers{{PG12, "42703"}}, ""},
		{"all_sequences", `GRANT USAGE ON ALL SEQUENCES IN SCHEMA s TO r`, answers{{PG12, "ok"}}, ""},
		{"all_sequences.insert", `GRANT INSERT ON ALL SEQUENCES IN SCHEMA s TO r`, answers{{PG12, "0LP01"}}, ""},
		{"all_functions", `GRANT EXECUTE ON ALL FUNCTIONS IN SCHEMA s TO r`, answers{{PG12, "ok"}}, ""},
		{"all_procedures", `GRANT EXECUTE ON ALL PROCEDURES IN SCHEMA s TO r`, answers{{PG12, "ok"}}, ""},
		{"all_routines", `GRANT EXECUTE ON ALL ROUTINES IN SCHEMA s TO r`, answers{{PG12, "ok"}}, ""},
		{"all_functions.usage", `GRANT USAGE ON ALL FUNCTIONS IN SCHEMA s TO r`, answers{{PG12, "0LP01"}}, ""},
		{"col.schema", `GRANT USAGE (a) ON SCHEMA s TO r`, answers{{PG12, "0LP01"}}, ""},
		{"priv.rule", `GRANT RULE ON TABLE s.t TO r`, answers{{PG12, "ok"}, {PG18, "42601"}}, ""},
		{"priv.unknown", `GRANT FOO ON TABLE s.t TO r`, answers{{PG12, "42601"}}, ""},
		{"priv.maintain", `GRANT MAINTAIN ON TABLE s.t TO r`, answers{{PG12, "42601"}, {PG17, "ok"}}, ""},
		{"priv.set_on_table", `GRANT SET ON TABLE s.t TO r`, answers{{PG12, "42601"}, {PG15, "0LP01"}}, ""},
		{"seq.as_table", `GRANT SELECT ON s.seq TO r`, answers{{PG12, "ok"}}, ""},
		{"seq.insert_as_table", `GRANT INSERT ON s.seq TO r`, answers{{PG12, "ok+0LP01"}}, ""},
		{"table.usage", `GRANT USAGE ON TABLE s.t TO r`, answers{{PG12, "0LP01"}}, ""},
		{"col.missing", `GRANT SELECT (nosuch) ON s.t TO r`, answers{{PG12, "42703"}}, ""},
		{"col.system", `GRANT SELECT (ctid) ON s.t TO r`, answers{{PG12, "ok"}}, ""},
		{"col.view", `GRANT SELECT (x) ON s.v TO r`, answers{{PG12, "ok"}}, ""},
		{"col.view_system", `GRANT SELECT (ctid) ON s.v TO r`, answers{{PG12, "42703"}}, ""},
		{"col.delete", `GRANT DELETE (a) ON s.t TO r`, answers{{PG12, "0LP01"}}, ""},
		{"col.all", `GRANT ALL (a) ON s.t TO r`, answers{{PG12, "ok"}}, ""},
		{"col.revoke_missing", `REVOKE SELECT (nosuch) ON s.t FROM r`, answers{{PG12, "42703"}}, ""},
		{"col.sequence", `GRANT SELECT (last_value) ON s.seq TO r`, answers{{PG12, "ok"}}, ""},
		{"col.sequence_update", `GRANT UPDATE (last_value) ON s.seq TO r`, answers{{PG12, "ok+0LP01"}}, ""},
		{"col.sequence_missing", `GRANT SELECT (nosuch) ON s.seq TO r`, answers{{PG12, "42703"}}, ""},
		{"col.on_sequence_kw", `GRANT SELECT (last_value) ON SEQUENCE s.seq TO r`, answers{{PG12, "0LP01"}}, ""},
		{"composite", `GRANT SELECT ON s.ty TO r`, answers{{PG12, "42809"}}, ""},
		{"index", `CREATE INDEX ti ON s.t (a); GRANT SELECT ON s.ti TO r`, answers{{PG12, "42809"}}, ""},
		{"seq.on_sequence_table", `GRANT SELECT ON SEQUENCE s.t TO r`, answers{{PG12, "42809"}}, ""},
		{"seq.all_as_table", `GRANT ALL ON s.seq TO r`, answers{{PG12, "ok"}}, ""},
		{"seq.usage_as_table", `GRANT USAGE, SELECT ON s.seq TO r`, answers{{PG12, "ok"}}, ""},
		{"empty.public_grant_option", `GRANT SELECT ON ALL TABLES IN SCHEMA e TO PUBLIC WITH GRANT OPTION`, answers{{PG12, "ok"}}, ""},
		{"db.public_grant_option_revoke", `REVOKE GRANT OPTION FOR CONNECT ON DATABASE postgres FROM PUBLIC`, answers{{PG12, "ok"}}, ""},
		{"adp.rule", `ALTER DEFAULT PRIVILEGES GRANT RULE ON TABLES TO r`, answers{{PG12, "ok"}, {PG18, "42601"}}, ""},
		{"adp.maintain", `ALTER DEFAULT PRIVILEGES GRANT MAINTAIN ON TABLES TO r`, answers{{PG12, "42601"}, {PG17, "ok"}}, ""},
		{"adp.alter_system", `ALTER DEFAULT PRIVILEGES GRANT ALTER SYSTEM ON TABLES TO r`, answers{{PG12, "42601"}, {PG15, "0LP01"}}, ""},
		{"priv.rule_select", `GRANT RULE, SELECT ON TABLE s.t TO r`, answers{{PG12, "ok"}, {PG18, "42601"}}, ""},
		{"priv.alter_system_table", `GRANT ALTER SYSTEM ON TABLE s.t TO r`, answers{{PG12, "42601"}, {PG15, "0LP01"}}, ""},
		{"obj_first", `GRANT FOO ON TABLE s.no_such_table TO r`, answers{{PG12, "42P01"}}, ""},
		{"lang.plperlu_missing", `GRANT USAGE ON LANGUAGE plperlu TO r`, answers{{PG12, "ok"}}, "42704"},
		{"all_functions.missing_schema", `GRANT EXECUTE ON ALL FUNCTIONS IN SCHEMA no_such_schema TO r`, answers{{PG12, "3F000"}}, ""},
		{"revoke.lo", `REVOKE SELECT ON LARGE OBJECT 4242001 FROM r`, answers{{PG12, "ok"}}, ""},
		{"revoke.param_unknown", `REVOKE SET ON PARAMETER no_such_param FROM r`, answers{{PG12, "42601"}, {PG15, "ok"}}, ""},
		{"revoke.ts", `REVOKE CREATE ON TABLESPACE pg_default FROM r`, answers{{PG12, "ok"}}, ""},
	}
	for _, tc := range cases {
		for v := PG12; v <= PG18; v++ {
			c := NewWithVersion(v)
			execSQL(t, c, grantFixture)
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
				for _, w := range r.Warnings {
					if w.Code == CodeInvalidGrantOperation {
						got = "ok+" + w.Code
					}
				}
			}
			if want := tc.want.at(v); got != want {
				t.Errorf("%s on %d: %s\n  got %s, want %s", tc.name, v, tc.sql, got, want)
			}
		}
	}
}

// TestGrantAllInSchemaRecords holds what ALL ... IN SCHEMA, and a TABLE
// grant naming a sequence, record: a grant on each object PostgreSQL's
// objectsInSchemaToOids finds (PostgreSQL 12.22's and 18.7's ACLs after
// each statement), and none on a composite type or on what another kind
// takes.
func TestGrantAllInSchemaRecords(t *testing.T) {
	granted := func(c *Catalog) map[string]string {
		names := map[uint32]string{}
		for _, rel := range c.schemaByName["s"].Relations {
			names[rel.OID] = rel.Name
		}
		for _, seq := range c.schemaByName["s"].Sequences {
			names[seq.OID] = seq.Name
		}
		for oid, up := range c.userProcs {
			names[oid] = up.Name
		}
		out := map[string]string{}
		for _, g := range c.grants {
			if g.Grantee == "r" {
				out[names[g.ObjOID]] += string(g.ObjType) + ":" + g.Privilege + " "
			}
		}
		return out
	}
	for _, tc := range []struct {
		sql  string
		want map[string]string
	}{
		{`GRANT SELECT ON ALL TABLES IN SCHEMA s TO r`,
			map[string]string{"t": "r:select ", "v": "r:select ", "mv": "r:select ", "p": "r:select ", "p1": "r:select ", "ft": "r:select "}},
		{`GRANT USAGE ON ALL SEQUENCES IN SCHEMA s TO r`, map[string]string{"seq": "s:usage "}},
		{`GRANT EXECUTE ON ALL FUNCTIONS IN SCHEMA s TO r`, map[string]string{"f": "f:execute ", "ag": "f:execute "}},
		{`GRANT EXECUTE ON ALL PROCEDURES IN SCHEMA s TO r`, map[string]string{"pr": "f:execute "}},
		{`GRANT EXECUTE ON ALL ROUTINES IN SCHEMA s TO r`, map[string]string{"f": "f:execute ", "ag": "f:execute ", "pr": "f:execute "}},
		{`GRANT SELECT ON ALL TABLES IN SCHEMA s TO r; REVOKE ALL ON ALL TABLES IN SCHEMA s FROM r`, map[string]string{}},
		{`GRANT INSERT, SELECT ON s.seq TO r`, map[string]string{"seq": "s:select "}},
		{`GRANT SELECT ON s.seq TO r; REVOKE SELECT ON TABLE s.seq FROM r`, map[string]string{}},
		{`GRANT RULE, SELECT ON s.t TO r`, map[string]string{"t": "r:select "}},
	} {
		c := NewWithVersion(PG17)
		execSQL(t, c, grantFixture)
		execSQL(t, c, tc.sql)
		got := granted(c)
		if len(got) != len(tc.want) {
			t.Errorf("%s: granted %v, want %v", tc.sql, got, tc.want)
			continue
		}
		for k, v := range tc.want {
			if got[k] != v {
				t.Errorf("%s: granted %v, want %v", tc.sql, got, tc.want)
				break
			}
		}
	}
}
