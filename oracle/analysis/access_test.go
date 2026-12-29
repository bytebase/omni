package analysis

import (
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/enginetest/compat"
	"github.com/bytebase/omni/enginetest/span"
	"github.com/bytebase/omni/metadata"
)

// checkedSpan is ResolveQuerySpan, holding resolveAccess to the span it
// returns. A span names neither the table functions a statement reads rows
// from nor the tables it passes them, so those are left out of the comparison.
func checkedSpan(t testing.TB, statement string, opts ResolveOptions) (*analysis.ResolvedSpan, error) {
	t.Helper()
	resolved, err := ResolveQuerySpan(statement, opts)
	if err != nil {
		return resolved, err
	}
	access, _, accessErr := resolveAccess(statement, opts)
	if resolved == nil {
		if accessErr != nil || access.Type != analysis.QueryTypeUnknown || len(access.Tables) > 0 {
			t.Errorf("a statement with no span has the access %+v, %v\n    %s", access, accessErr, statement)
		}
		return nil, nil
	}
	if accessErr == nil {
		q := newQuerySpanExtractor(opts.DefaultDatabase, opts.Instance, opts.Catalog)
		named, err := q.getAccess(statement)
		if err != nil {
			t.Fatalf("%q: %v", statement, err)
		}
		functions := named.functions
		for _, name := range named.arguments {
			functions = append(functions, q.resolveAccessTable(name).column)
		}
		for _, name := range functions {
			if !resolved.SourceColumns[name] {
				delete(access.Tables, name)
			}
		}
	}
	span.CheckAccess(t, statement, resolved, access, accessErr)
	return resolved, nil
}

// accessCatalog is instance A with schemas DB and APP2, and instance B, which
// link LINK reaches, with schemas R and R2. Link GONE reaches an instance the
// catalog does not know, as MISSING does, whose lookup says so with an error,
// and the lookup of link BROKEN fails.
func accessCatalog() Catalog {
	table := func(name string) *metadata.TableMetadata {
		return &metadata.TableMetadata{Name: name, Columns: columns("A", "B")}
	}
	view := func(name, definition string) *metadata.ViewMetadata {
		return &metadata.ViewMetadata{Name: name, Definition: definition, Columns: columns("A", "B")}
	}
	synonym := func(name, schema, target, link string) *metadata.SynonymMetadata {
		return &metadata.SynonymMetadata{Name: name, TargetSchema: schema, TargetName: target, TargetDbLink: link}
	}
	public := []*metadata.SynonymMetadata{
		synonym("PUB_SEC", "APP2", "SEC", ""),
		synonym("DBA_USERS", "SYS", "DBA_USERS", ""),
		synonym("DBMS_XPLAN", "SYS", "DBMS_XPLAN", ""),
		synonym("PUB_FN", "APP2", "FN", ""),
		synonym("FN", "APP2", "OTHER_FN", ""),
	}
	schemas := map[string]*metadata.SchemaMetadata{
		"A.DB": {
			Tables: []*metadata.TableMetadata{table("T"), table("T2")},
			Views: []*metadata.ViewMetadata{
				view("V", "SELECT A, B FROM T"),
				view("V_CONDITION", "SELECT A, B FROM T WHERE A = 1"),
				view("V_OVER_V", "SELECT V.A, SEC.B FROM V, APP2.SEC"),
				view("V_SELF", "SELECT A, B FROM V_SELF"),
				view("V_CYCLE", "SELECT A, B FROM V_CYCLE2"),
				view("V_CYCLE2", "SELECT A, B FROM V_CYCLE, T"),
				view("V_CUT", "SELECT A, B FROM WHERE"),
				view("V_COMMENT", "/* not visible */"),
				view("V_MISSING", "SELECT V_CUT.A, GONE.B FROM V_CUT, GONE"),
				view("V_MIXED", "SELECT A, USERNAME FROM T, SYS.DBA_USERS"),
				view("V_LINK", "SELECT A, B FROM RV@LINK"),
				view("V_GONE", "SELECT A, B FROM T@GONE"),
				view("V_FN", "SELECT COLUMN_VALUE A, 1 B FROM TABLE(FN(1))"),
				view("V_MACRO", "SELECT * FROM MAC(APP2.SEC)"),
				view("V_PIVOT", `SELECT P."2_N" FROM (SELECT 1 K, 2 C FROM DUAL) PIVOT (SUM(K) AS N FOR C IN (2)) P, TABLE(FN(P."2_N"))`),
				view("V_MV", "SELECT A, B FROM MV"),
				view("V_SYNONYM", "SELECT A, B FROM S_SEC"),
				{Name: "V_NO_COLUMNS"},
				{Name: "V_COLUMNS", Columns: columns("A")},
			},
			MaterializedViews: []*metadata.MaterializedViewMetadata{{Name: "MV", Definition: "SELECT A, B FROM T"}, {Name: "MV_COMMENT", Definition: "-- not visible"}},
			ExternalTables:    []*metadata.ExternalTableMetadata{{Name: "EXT", Columns: columns("A")}},
			Functions:         []*metadata.FunctionMetadata{{Name: "FN"}, {Name: "MAC"}, {Name: "VECTOR_CHUNKS"}},
			Packages:          []*metadata.PackageMetadata{{Name: "PKG"}, {Name: "P.K"}},
			Synonyms: []*metadata.SynonymMetadata{
				synonym("S_T", "DB", "T", ""),
				synonym("S_SEC", "DB", "S_SEC2", ""),
				synonym("S_SEC2", "APP2", "SEC", ""),
				synonym("S_UNSYNCED", "APP3", "X", ""),
				synonym("S_LOOP", "DB", "S_LOOP2", ""),
				synonym("S_LOOP2", "DB", "S_LOOP", ""),
				synonym("S_REMOTE", "R", "RT", "LINK"),
				synonym("S_REMOTE_SYNONYM", "R", "RS", "LINK"),
				synonym("S_GONE", "R", "RT", "GONE"),
				synonym("S_BROKEN", "R", "RT", "BROKEN"),
				synonym("S_PKG", "APP2", "PKG2", ""),
				synonym("S_FN", "APP2", "FN", ""),
				synonym("S_NUMS", "SYS", "ODCINUMBERLIST", ""),
			},
		},
		"A.APP2": {Tables: []*metadata.TableMetadata{table("SEC"), table("T")}},
		"A.HR": {
			Functions: []*metadata.FunctionMetadata{{Name: "MAC"}},
			Synonyms: []*metadata.SynonymMetadata{
				synonym("S_SEC", "APP2", "SEC", ""),
				synonym("S_REMOTE", "R", "RT", "LINK"),
				synonym("S_USERS", "SYS", "DBA_USERS", ""),
			},
		},
		"B.R": {
			Tables: []*metadata.TableMetadata{table("RT")},
			Views:  []*metadata.ViewMetadata{view("RV", "SELECT RT.A, R2.X.B FROM RT, R2.X, T@LINK2")},
			Synonyms: []*metadata.SynonymMetadata{
				synonym("RS", "R2", "X", ""),
				synonym("RS_BACK", "DB", "T", "LINK2"),
				synonym("RS_BROKEN", "R3", "Y", "BROKEN"),
			},
		},
		"B.R2": {Tables: []*metadata.TableMetadata{table("X")}},
	}
	get := func(instance, name string) Database {
		schema, ok := schemas[instance+"."+name]
		if !ok {
			return nil
		}
		return catalogDatabase(&analysis.Database{Instance: instance, Name: name, ObjectCaseSensitive: true, Metadata: &metadata.DatabaseSchemaMetadata{
			Name: name, Schemas: []*metadata.SchemaMetadata{schema}, PublicSynonyms: public,
		}})
	}
	return Catalog{
		GetDatabase: func(instance, name string) (Database, error) { return get(instance, name), nil },
		GetLinkedDatabase: func(instance, link, schema string) (string, string, Database, error) {
			target, user := "", ""
			switch {
			case instance == "A" && link == "LINK":
				target, user = "B", "R"
			case instance == "B" && link == "LINK2":
				target, user = "A", "DB"
			case link == "MISSING":
				return "", "", nil, &analysis.ResourceNotFoundError{Database: &schema}
			case link == "BROKEN":
				return "", "", nil, errors.New("the catalog is not reachable")
			default:
				return "", "", nil, nil
			}
			if schema == "" {
				schema = user
			}
			database := get(target, schema)
			if database == nil {
				return "", "", nil, nil
			}
			return target, schema, database, nil
		},
	}
}

func accessOptions() ResolveOptions {
	return ResolveOptions{Instance: "A", DefaultDatabase: "DB", Catalog: accessCatalog()}
}

// tableSet reads names as resources: SCHEMA.TABLE here, or SCHEMA:TABLE for a
// schema with a dot in its name, and INSTANCE:LINK:SCHEMA.TABLE through a
// database link.
func tableSet(names ...string) analysis.ColumnSet {
	set := analysis.ColumnSet{}
	for _, name := range names {
		var column analysis.ColumnResource
		if parts := strings.Split(name, ":"); len(parts) == 3 {
			column.Instance, column.Server, name = parts[0], parts[1], parts[2]
		}
		separator := "."
		if strings.Contains(name, ":") {
			separator = ":"
		}
		column.Database, column.Table, _ = strings.Cut(name, separator)
		set[column] = true
	}
	return set
}

func TestResolveAccess(t *testing.T) {
	names := func(names ...string) []string { return names }
	for _, tc := range []struct {
		statement                  string
		queryType                  analysis.QueryType
		tables, behind, unexpanded []string
		conditions                 bool
	}{
		// Views, and those whose definition says nothing.
		{statement: "SELECT * FROM v", tables: names("DB.V"), behind: names("DB.T")},
		{statement: "SELECT * FROM v_condition", tables: names("DB.V_CONDITION"), behind: names("DB.T")},
		{statement: "SELECT * FROM v_over_v", tables: names("DB.V_OVER_V"), behind: names("DB.V", "DB.T", "APP2.SEC")},
		{statement: "SELECT * FROM v_self", tables: names("DB.V_SELF")},
		{statement: "SELECT * FROM v_cycle", tables: names("DB.V_CYCLE"), behind: names("DB.V_CYCLE2", "DB.T")},
		{statement: "SELECT * FROM v_cut", tables: names("DB.V_CUT"), unexpanded: names("DB.V_CUT")},
		{statement: "SELECT * FROM v_comment", tables: names("DB.V_COMMENT"), unexpanded: names("DB.V_COMMENT")},
		{statement: "SELECT * FROM v_no_columns", tables: names("DB.V_NO_COLUMNS"), unexpanded: names("DB.V_NO_COLUMNS")},
		{statement: "SELECT * FROM v_columns", tables: names("DB.V_COLUMNS"), unexpanded: names("DB.V_COLUMNS")},
		{statement: "SELECT * FROM v_missing", tables: names("DB.V_MISSING"), behind: names("DB.V_CUT", "DB.GONE"), unexpanded: names("DB.V_CUT", "DB.GONE")},
		{statement: "SELECT * FROM v_mixed", tables: names("DB.V_MIXED"), behind: names("DB.T")},
		{statement: "SELECT * FROM v_fn", tables: names("DB.V_FN"), unexpanded: names("DB.FN")},
		{statement: "SELECT * FROM v_macro", tables: names("DB.V_MACRO"), behind: names("APP2.SEC"), unexpanded: names("DB.MAC")},
		{statement: "SELECT * FROM v_synonym", tables: names("DB.V_SYNONYM"), behind: names("APP2.SEC")},
		// A materialized view stores its rows.
		{statement: "SELECT * FROM mv", tables: names("DB.MV")},
		{statement: "SELECT * FROM mv_comment", tables: names("DB.MV_COMMENT")},
		{statement: "SELECT * FROM v_mv", tables: names("DB.V_MV"), behind: names("DB.MV")},
		{statement: "SELECT * FROM ext", tables: names("DB.EXT")},

		// Database links, resolved or not, and behind views.
		{statement: "SELECT * FROM rt@link", tables: names("B:LINK:R.RT")},
		{statement: "SELECT * FROM r2.x@link, t", tables: names("B:LINK:R2.X", "DB.T")},
		{statement: "SELECT nosuch.* FROM rv@link", tables: names("B:LINK:R.RV"), behind: names("B:LINK:R.RT", "B:LINK:R2.X", "A:LINK2:DB.T")},
		{statement: "SELECT * FROM v_link", tables: names("DB.V_LINK"), behind: names("B:LINK:R.RV", "B:LINK:R.RT", "B:LINK:R2.X", "A:LINK2:DB.T")},
		{statement: "SELECT * FROM missing@link", tables: names("B:LINK:R.MISSING"), unexpanded: names("B:LINK:R.MISSING")},
		{statement: "SELECT * FROM t@gone", tables: names(":GONE:.T"), unexpanded: names(":GONE:.T")},
		{statement: "SELECT * FROM app2.t@gone", tables: names(":GONE:APP2.T"), unexpanded: names(":GONE:APP2.T")},
		{statement: "SELECT nosuch.* FROM app2.t@gone", tables: names(":GONE:APP2.T"), unexpanded: names(":GONE:APP2.T")},
		{statement: "SELECT * FROM v_gone", tables: names("DB.V_GONE"), behind: names(":GONE:.T"), unexpanded: names(":GONE:.T")},
		// A link behind the one the statement names may be one the catalog cannot
		// look up.
		{statement: "SELECT * FROM rs_broken@link", tables: names(":BROKEN:R3.Y"), unexpanded: names(":BROKEN:R3.Y")},
		// A write names the other instance's synonym itself, as its span does.
		{statement: "DELETE FROM rs_broken@link", queryType: analysis.DML, tables: names("B:LINK:R.RS_BROKEN"), unexpanded: names("B:LINK:R.RS_BROKEN")},
		{statement: "INSERT INTO rs@link SELECT * FROM s_remote_synonym", queryType: analysis.DML, tables: names("B:LINK:R.RS"), unexpanded: names("B:LINK:R.RS")},
		{statement: "DELETE FROM rv@link", queryType: analysis.DML, tables: names("B:LINK:R.RV"), behind: names("B:LINK:R.RT", "B:LINK:R2.X", "A:LINK2:DB.T")},
		{statement: "INSERT INTO t SELECT * FROM mac(s_broken)", queryType: analysis.DML, tables: names("DB.T", "DB.MAC", ":BROKEN:R.RT"), unexpanded: names("DB.MAC", ":BROKEN:R.RT"), conditions: true},
		{statement: "INSERT INTO rt@link SELECT * FROM t", queryType: analysis.DML, tables: names("B:LINK:R.RT", "DB.T")},

		// Synonyms stand for their target, whether the catalog has it or not.
		{statement: "SELECT * FROM s_t", tables: names("DB.T")},
		{statement: "SELECT * FROM s_sec", tables: names("APP2.SEC")},
		{statement: "SELECT * FROM pub_sec", tables: names("APP2.SEC")},
		{statement: "SELECT * FROM db.pub_sec", tables: names("DB.PUB_SEC"), unexpanded: names("DB.PUB_SEC")},
		{statement: "SELECT * FROM s_unsynced", tables: names("APP3.X"), unexpanded: names("APP3.X")},
		{statement: "SELECT * FROM s_loop", tables: names("DB.S_LOOP"), unexpanded: names("DB.S_LOOP")},
		{statement: "SELECT * FROM s_remote", tables: names("B:LINK:R.RT")},
		{statement: "SELECT * FROM s_gone", tables: names(":GONE:R.RT"), unexpanded: names(":GONE:R.RT")},
		{statement: "SELECT * FROM s_remote_synonym", tables: names("B:LINK:R2.X")},
		{statement: "SELECT * FROM rs@link", tables: names("B:LINK:R2.X")},
		{statement: "SELECT * FROM rs_back@link", tables: names("A:LINK2:DB.T")},
		// The dictionary views stay as written, as in a span.
		{statement: "SELECT * FROM dba_users", tables: names("DB.DBA_USERS"), unexpanded: names("DB.DBA_USERS")},
		{statement: "SELECT * FROM t, dba_users", tables: names("DB.T", "DB.DBA_USERS"), unexpanded: names("DB.DBA_USERS")},

		// The schemas that count as the system's.
		{statement: "SELECT * FROM sys.dba_users", queryType: analysis.SelectInfoSchema, tables: names("SYS.DBA_USERS")},
		{statement: "SELECT * FROM hr.employees, scott.emp", queryType: analysis.SelectInfoSchema, tables: names("HR.EMPLOYEES", "SCOTT.EMP")},
		{statement: "SELECT * FROM sys.dba_users@link", tables: names(":LINK:SYS.DBA_USERS"), unexpanded: names(":LINK:SYS.DBA_USERS")},
		{statement: "SELECT * FROM sys.dba_users, TABLE(fn(1))", tables: names("SYS.DBA_USERS", "DB.FN"), unexpanded: names("DB.FN")},
		{statement: "SELECT * FROM sys.dba_users, TABLE(DBMS_XPLAN.DISPLAY)", queryType: analysis.SelectInfoSchema, tables: names("SYS.DBA_USERS", "SYS.DBMS_XPLAN.DISPLAY"), unexpanded: names("SYS.DBMS_XPLAN.DISPLAY")},
		{statement: "SELECT 1 FROM dual"},

		// Table functions: a schema's, a package's, one a synonym gives, and
		// calls without parentheses or without TABLE.
		{statement: "SELECT * FROM TABLE(fn(1))", tables: names("DB.FN"), unexpanded: names("DB.FN")},
		{statement: "SELECT * FROM TABLE(fn(n => 1))", tables: names("DB.FN"), unexpanded: names("DB.FN")},
		{statement: "SELECT * FROM t, TABLE(fn(n => t.a))", tables: names("DB.T", "DB.FN"), unexpanded: names("DB.FN"), conditions: true},
		{statement: "SELECT * FROM TABLE(fn)", tables: names("DB.FN"), unexpanded: names("DB.FN")},
		{statement: "SELECT * FROM fn(1) f", tables: names("DB.FN"), unexpanded: names("DB.FN")},
		{statement: "SELECT * FROM TABLE(app2.fn(1))", tables: names("APP2.FN"), unexpanded: names("APP2.FN")},
		{statement: "SELECT * FROM TABLE(pkg.fn(1))", tables: names("DB.PKG.FN"), unexpanded: names("DB.PKG.FN")},
		{statement: "SELECT * FROM TABLE(pkg.fn)", tables: names("DB.PKG.FN"), unexpanded: names("DB.PKG.FN")},
		{statement: "SELECT * FROM TABLE(app2.pkg.fn(1))", tables: names("APP2.PKG.FN"), unexpanded: names("APP2.PKG.FN")},
		{statement: "SELECT * FROM TABLE(app2.pkg.fn)", tables: names("APP2.PKG.FN"), unexpanded: names("APP2.PKG.FN")},
		{statement: "SELECT * FROM TABLE(s_pkg.fn(1))", tables: names("APP2.PKG2.FN"), unexpanded: names("APP2.PKG2.FN")},
		{statement: "SELECT * FROM TABLE(db.s_fn(1))", tables: names("APP2.FN"), unexpanded: names("APP2.FN")},
		{statement: "SELECT * FROM TABLE(db.s_pkg.fn(1))", tables: names("APP2.PKG2.FN"), unexpanded: names("APP2.PKG2.FN")},
		{statement: "SELECT * FROM TABLE(pub_fn(1))", tables: names("APP2.FN"), unexpanded: names("APP2.FN")},
		{statement: "SELECT * FROM TABLE(nosuch(1))", tables: names("DB.NOSUCH"), unexpanded: names("DB.NOSUCH")},
		{statement: "SELECT * FROM TABLE(DBMS_XPLAN.DISPLAY)", tables: names("SYS.DBMS_XPLAN.DISPLAY"), unexpanded: names("SYS.DBMS_XPLAN.DISPLAY")},
		{statement: "SELECT * FROM TABLE(CAST(fn(1) AS nt))", tables: names("DB.FN"), unexpanded: names("DB.FN")},
		{statement: "SELECT * FROM TABLE(SET(fn(1) MULTISET UNION pkg.fn(1)))", tables: names("DB.FN", "DB.PKG.FN"), unexpanded: names("DB.FN", "DB.PKG.FN"), conditions: true},
		{statement: "SELECT * FROM TABLE(CASE WHEN 1 = 1 THEN fn(1) ELSE pkg.fn(1) END)", tables: names("DB.FN", "DB.PKG.FN"), unexpanded: names("DB.FN", "DB.PKG.FN")},
		{statement: "SELECT * FROM TABLE(DECODE(1, 1, fn(1), pkg.fn(1)))", tables: names("DB.FN", "DB.PKG.FN"), unexpanded: names("DB.FN", "DB.PKG.FN")},
		{statement: "SELECT * FROM t, TABLE(CAST(fn(t.a) AS nt))", tables: names("DB.T", "DB.FN"), unexpanded: names("DB.FN"), conditions: true},
		{statement: "SELECT * FROM t, TABLE(fn(t.a).items)", tables: names("DB.T", "DB.FN"), unexpanded: names("DB.FN"), conditions: true},
		{statement: "SELECT * FROM t, TABLE(CASE WHEN t.a = 1 THEN fn(1) END)", tables: names("DB.T", "DB.FN"), unexpanded: names("DB.FN"), conditions: true},
		{statement: "SELECT * FROM t, TABLE(DECODE(t.a, 1, fn(1)))", tables: names("DB.T", "DB.FN"), unexpanded: names("DB.FN"), conditions: true},
		{statement: "SELECT * FROM TABLE(CAST((SELECT a FROM t) AS nt))", tables: names("DB.T")},
		{statement: "SELECT * FROM TABLE(fn(1).items)", tables: names("DB.FN"), unexpanded: names("DB.FN")},
		{statement: "SELECT * FROM t WHERE a IN (SELECT column_value FROM TABLE(fn(1)))", tables: names("DB.T", "DB.FN"), unexpanded: names("DB.FN"), conditions: true},
		{statement: "SELECT * FROM TABLE(fn(CURSOR(SELECT * FROM t)))", tables: names("DB.FN", "DB.T"), unexpanded: names("DB.FN"), conditions: true},
		{statement: "SELECT a FROM TABLE(fn(1)) UNION ALL SELECT a FROM TABLE(pkg.fn(1))", tables: names("DB.FN", "DB.PKG.FN"), unexpanded: names("DB.FN", "DB.PKG.FN")},
		// A collection that is none's rows but the statement's own.
		{statement: "SELECT * FROM TABLE(SYS.ODCIVARCHAR2LIST('a', 'b'))"},
		{statement: "SELECT * FROM TABLE(:b)"},
		{statement: "SELECT * FROM TABLE(SELECT a FROM t)", tables: names("DB.T")},
		{statement: "SELECT * FROM t x, TABLE(x.a) y", tables: names("DB.T")},
		{statement: "SELECT * FROM t x, TABLE(a) y", tables: names("DB.T")},
		{statement: "SELECT * FROM t x, TABLE(CAST(x.a AS nt)) y", tables: names("DB.T")},
		{statement: "SELECT * FROM ONLY (v)", tables: names("DB.V"), behind: names("DB.T")},
		{statement: "SELECT * FROM ONLY (app2.sec)", tables: names("APP2.SEC")},

		// A table a function is passed, which it reads, and not a column of an
		// item before it, a WITH element or a function.
		{statement: "SELECT * FROM mac(t)", tables: names("DB.MAC", "DB.T"), unexpanded: names("DB.MAC"), conditions: true},
		{statement: "SELECT * FROM TABLE(mac(app2.sec))", tables: names("DB.MAC", "APP2.SEC"), unexpanded: names("DB.MAC"), conditions: true},
		{statement: "SELECT * FROM mac(x => pub_sec, c => COLUMNS(a, b))", tables: names("DB.MAC", "APP2.SEC"), unexpanded: names("DB.MAC"), conditions: true},
		{statement: "SELECT * FROM mac(app3.x)", tables: names("DB.MAC", "APP3.X"), unexpanded: names("DB.MAC", "APP3.X"), conditions: true},
		{statement: "SELECT * FROM mac(sys.x)", tables: names("DB.MAC", "SYS.X"), unexpanded: names("DB.MAC"), conditions: true},
		{statement: "WITH w AS (SELECT a FROM t) SELECT * FROM mac(w)", tables: names("DB.MAC", "DB.T"), unexpanded: names("DB.MAC"), conditions: true},
		{statement: "SELECT * FROM t x, TABLE(fn(x.a, b, fn, SYSDATE, USER, x.rowid, x.ora_rowscn))", tables: names("DB.T", "DB.FN"), unexpanded: names("DB.FN"), conditions: true},
		{statement: "SELECT * FROM t JOIN TABLE(fn(t.a)) f ON 1 = 1", tables: names("DB.T", "DB.FN"), unexpanded: names("DB.FN"), conditions: true},
		{statement: "SELECT * FROM t x CROSS APPLY (SELECT * FROM TABLE(fn(x.a)))", tables: names("DB.T", "DB.FN"), unexpanded: names("DB.FN"), conditions: true},
		{statement: "SELECT (SELECT COUNT(*) FROM TABLE(fn(x.a))) FROM t x", tables: names("DB.T", "DB.FN"), unexpanded: names("DB.FN"), conditions: true},
		{statement: "SELECT * FROM t x WHERE EXISTS (SELECT 1 FROM (SELECT 1 FROM TABLE(fn(x.a))) d)", tables: names("DB.T", "DB.FN"), unexpanded: names("DB.FN"), conditions: true},
		{statement: "SELECT * FROM t x, LATERAL (SELECT 1 FROM (SELECT 1 FROM TABLE(fn(x.a))) d)", tables: names("DB.T", "DB.FN"), unexpanded: names("DB.FN"), conditions: true},
		{statement: "WITH w (sec) AS (SELECT a FROM t) SELECT * FROM (SELECT * FROM w) app2, TABLE(fn(app2.sec))", tables: names("DB.T", "DB.FN"), unexpanded: names("DB.FN"), conditions: true},
		{statement: "SELECT * FROM (SELECT t.* FROM t JOIN t2 ON t.a = t2.a) x, TABLE(fn(x.a))", tables: names("DB.T", "DB.T2", "DB.FN"), unexpanded: names("DB.FN"), conditions: true},
		{statement: "SELECT * FROM (SELECT * FROM t JOIN t2 USING (a)) x, TABLE(fn(x.a))", tables: names("DB.T", "DB.T2", "DB.FN"), unexpanded: names("DB.FN"), conditions: true},
		{statement: "WITH w (n) AS (SELECT a FROM t UNION ALL SELECT n + 1 FROM w WHERE n < 2) SEARCH DEPTH FIRST BY n SET o CYCLE n SET is_cycle TO 'Y' DEFAULT 'N' SELECT * FROM w, TABLE(fn(w.o, w.is_cycle))", tables: names("DB.T", "DB.FN"), unexpanded: names("DB.FN"), conditions: true},
		{statement: "SELECT * FROM t, XMLTABLE('/r' PASSING t.a COLUMNS sec NUMBER PATH 's') app2, TABLE(fn(app2.sec))", tables: names("DB.T", "DB.FN"), unexpanded: names("DB.FN"), conditions: true},
		{statement: "SELECT * FROM t, JSON_TABLE(t.a, '$' COLUMNS (NESTED PATH '$.x' COLUMNS (sec NUMBER PATH '$.s'))) app2, TABLE(fn(app2.sec))", tables: names("DB.T", "DB.FN"), unexpanded: names("DB.FN"), conditions: true},
		{statement: "SELECT * FROM TABLE(fn(1)) f, TABLE(fn(f.column_value)) g", tables: names("DB.FN"), unexpanded: names("DB.FN"), conditions: true},
		{statement: "SELECT * FROM (SELECT 1 k, 2 c FROM dual) PIVOT (SUM(k) AS n FOR c IN (2 AS x)) p, TABLE(fn(p.x_n))", tables: names("DB.FN"), unexpanded: names("DB.FN"), conditions: true},
		{statement: `SELECT * FROM (SELECT 1 k, 2 c FROM dual) PIVOT (SUM(k) AS n FOR c IN (2)) p, TABLE(fn(p."2_N"))`, tables: names("DB.FN"), unexpanded: names("DB.FN"), conditions: true},
		{statement: "SELECT * FROM v_pivot", tables: names("DB.V_PIVOT"), unexpanded: names("DB.FN")},
		{statement: "SELECT * FROM CONTAINERS(t) c, TABLE(fn(c.a, c.con_id))", tables: names("DB.T", "DB.FN"), unexpanded: names("DB.FN"), conditions: true},
		{statement: "SELECT * FROM EXTERNAL ((sec NUMBER) TYPE ORACLE_LOADER DEFAULT DIRECTORY d LOCATION ('x.csv')) app2, TABLE(fn(app2.sec))", tables: names("DB.FN"), unexpanded: names("DB.FN"), conditions: true},
		{statement: "SELECT * FROM ANALYTIC VIEW (USING t ADD MEASURES (sec AS (1))) app2, TABLE(fn(app2.sec, app2.a))", tables: names("DB.T", "DB.FN"), unexpanded: names("DB.FN"), conditions: true},
		{statement: "WITH app2 ANALYTIC VIEW AS (USING t ADD MEASURES (sec AS (1))) SELECT * FROM app2, TABLE(fn(app2.sec, app2.a))", tables: names("DB.T", "DB.FN"), unexpanded: names("DB.FN"), conditions: true},
		{statement: "SELECT * FROM (SELECT 1 k, 2 c, 3 sec FROM dual) PIVOT (SUM(k) FOR c IN (2 AS x)) app2, TABLE(fn(app2.sec))", tables: names("DB.FN"), unexpanded: names("DB.FN"), conditions: true},
		{statement: "SELECT * FROM (SELECT 1 k, 2 c FROM dual) UNPIVOT (v FOR n IN (k, c)) u, TABLE(fn(u.v, u.n))", tables: names("DB.FN"), unexpanded: names("DB.FN"), conditions: true},
		{statement: "WITH w (k, sec) AS (SELECT 1, 2 FROM dual) SELECT * FROM w MATCH_RECOGNIZE (PARTITION BY sec ORDER BY k MEASURES a.k AS m ONE ROW PER MATCH PATTERN (a) DEFINE a AS a.k > 0) app2, TABLE(fn(app2.sec, app2.m))", tables: names("DB.FN"), unexpanded: names("DB.FN"), conditions: true},
		{statement: "WITH w (k, sec) AS (SELECT 1, 2 FROM dual) SELECT * FROM w MATCH_RECOGNIZE (ORDER BY k MEASURES a.k AS m ALL ROWS PER MATCH PATTERN (a) DEFINE a AS a.k > 0) app2, TABLE(fn(app2.sec))", tables: names("DB.FN"), unexpanded: names("DB.FN"), conditions: true},
		{statement: `SELECT * FROM (SELECT a + 1, 'x y', MAX(b), (a) FROM t) x, TABLE(fn(x."A+1", x."'XY'", x."MAX(B)", x."(A)"))`, tables: names("DB.T", "DB.FN"), unexpanded: names("DB.FN"), conditions: true},
		{statement: `WITH w AS (SELECT t.a + 1, ROWNUM FROM t UNION ALL SELECT a, b FROM t2) SELECT * FROM (SELECT * FROM w) x, TABLE(fn(x."T.A+1", x."ROWNUM"))`, tables: names("DB.T", "DB.T2", "DB.FN"), unexpanded: names("DB.FN"), conditions: true},
		{statement: "SELECT * FROM (SELECT * FROM t MODEL PARTITION BY (a p) DIMENSION BY (b) MEASURES (b AS c, 0 e) RULES (c[ANY] = 1)) x, TABLE(fn(x.p, x.b, x.c, x.e))", tables: names("DB.T", "DB.FN"), unexpanded: names("DB.FN"), conditions: true},
		{statement: "SELECT * FROM ONLY (t) x, ONLY (app2.sec), TABLE(fn(x.a, sec.b))", tables: names("DB.T", "APP2.SEC", "DB.FN"), unexpanded: names("DB.FN"), conditions: true},
		{statement: "SELECT * FROM dual, (SELECT * FROM dual) x, TABLE(fn(dual.dummy, x.dummy))", tables: names("DB.FN"), unexpanded: names("DB.FN"), conditions: true},
		{statement: "SELECT * FROM t VERSIONS BETWEEN SCN MINVALUE AND MAXVALUE x, TABLE(fn(x.versions_operation, x.ora_rowscn))", tables: names("DB.T", "DB.FN"), unexpanded: names("DB.FN"), conditions: true},
		// A subquery's column holds the collection a call in its select list
		// makes, through the queries of the statement. No name there is a table.
		{statement: "SELECT * FROM TABLE(SELECT fn(1) FROM dual)", tables: names("DB.FN"), unexpanded: names("DB.FN")},
		{statement: "SELECT * FROM TABLE(SELECT (pkg.fn) FROM dual)", tables: names("DB.PKG.FN"), unexpanded: names("DB.PKG.FN")},
		{statement: "SELECT * FROM t x, TABLE(SELECT fn(x.a, created.a) FROM created)", tables: names("DB.T", "DB.CREATED", "DB.FN"), unexpanded: names("DB.CREATED", "DB.FN"), conditions: true},
		{statement: "SELECT * FROM TABLE(s_nums(1, 2)), TABLE(db.s_nums(1)), TABLE(sys.odcinumberlist(1))"},
		// A dot in quotes separates nothing.
		{statement: `SELECT * FROM TABLE("P.K".fn(1)), TABLE("P.K".g)`, tables: names("DB.P.K.FN", "DB.P.K.G"), unexpanded: names("DB.P.K.FN", "DB.P.K.G")},
		{statement: `SELECT * FROM TABLE(db."P.K".fn(1)), TABLE("X.Y" . /* z. */ pkg.fn(1)), TABLE("X.Y"."Z.W"."F.N"(1))`,
			tables: names("DB.P.K.FN", "X.Y:PKG.FN", "X.Y:Z.W.F.N"), unexpanded: names("DB.P.K.FN", "X.Y:PKG.FN", "X.Y:Z.W.F.N")},
		{statement: "SELECT * FROM TABLE(JSON_VALUE('[1]', '$' RETURNING nt))"},
		{statement: "SELECT j.* FROM t, TABLE(JSON_VALUE(t.b, '$' RETURNING nt)) j, TABLE(XMLSEQUENCE(XMLTYPE(t.b))) x", tables: names("DB.T"), conditions: true},
		// A function of the schema hides the one Oracle has of the name.
		{statement: "SELECT * FROM TABLE(vector_chunks('a'))", tables: names("DB.VECTOR_CHUNKS"), unexpanded: names("DB.VECTOR_CHUNKS")},
		{statement: "SELECT * FROM TABLE(NVL2(LENGTH('x'), fn(1), pkg.f(2)))", tables: names("DB.FN", "DB.PKG.F"), unexpanded: names("DB.FN", "DB.PKG.F"), conditions: true},
		{statement: "SELECT * FROM TABLE(COALESCE(fn(1), pkg.f(1), db.mac(1)))", tables: names("DB.FN", "DB.PKG.F", "DB.MAC"), unexpanded: names("DB.FN", "DB.PKG.F", "DB.MAC"), conditions: true},
		{statement: "SELECT * FROM TABLE(POWERMULTISET_BY_CARDINALITY(fn(1), LENGTH('x')))", tables: names("DB.FN"), unexpanded: names("DB.FN"), conditions: true},
		{statement: "SELECT * FROM TABLE(NVL((SELECT fn(1) FROM dual), nt()))", tables: names("DB.FN", "DB.NT"), unexpanded: names("DB.FN", "DB.NT"), conditions: true},
		{statement: "SELECT * FROM TABLE(CAST((SELECT fn(1) FROM dual) AS nt))", tables: names("DB.FN"), unexpanded: names("DB.FN")},
		{statement: "SELECT * FROM TABLE(SELECT CAST(COLLECT(a) AS nt) FROM t)", tables: names("DB.T")},
		{statement: "SELECT * FROM TABLE(SELECT a FROM t)", tables: names("DB.T")},
		{statement: "SELECT * FROM TABLE(SELECT x.c FROM (SELECT UPPER(a) b, fn(1) c FROM t) x)", tables: names("DB.T", "DB.FN"), unexpanded: names("DB.FN")},
		{statement: "SELECT * FROM TABLE(SELECT x.* FROM (SELECT fn(1) c FROM dual) x, (SELECT UPPER(a) b FROM t) y)", tables: names("DB.T", "DB.FN"), unexpanded: names("DB.FN")},
		{statement: "SELECT * FROM TABLE(WITH w AS (SELECT fn(1) c FROM dual) SELECT c FROM w)", tables: names("DB.FN"), unexpanded: names("DB.FN")},
		{statement: "WITH w AS (SELECT UPPER(a) b, fn(1) c FROM t) SELECT * FROM w, TABLE(w.c)", tables: names("DB.T", "DB.FN"), unexpanded: names("DB.FN")},
		{statement: "WITH w (b, c, d) AS (SELECT UPPER(a), fn(1), LOWER(a) FROM t) SELECT * FROM w, TABLE(c)", tables: names("DB.T", "DB.FN"), unexpanded: names("DB.FN")},
		{statement: "WITH w (b, c, d) AS (SELECT x.*, LOWER(b) FROM (SELECT a, fn(1) FROM t) x, t) SELECT * FROM w, TABLE(w.b)", tables: names("DB.T", "DB.FN"), unexpanded: names("DB.FN")},
		{statement: "WITH w (b, c) AS (SELECT LOWER(b), x.* FROM (SELECT fn(1) FROM t) x, t) SELECT * FROM w, TABLE(w.c)", tables: names("DB.T", "DB.FN"), unexpanded: names("DB.FN")},
		{statement: "WITH w (c, n) AS (SELECT fn(1), 1 FROM dual UNION ALL SELECT c, n + 1 FROM w WHERE n < 3) SELECT * FROM w, TABLE(w.c)", tables: names("DB.FN"), unexpanded: names("DB.FN"), conditions: true},
		{statement: "SELECT * FROM (SELECT 1 a, fn(1) c FROM dual UNION ALL SELECT LENGTH(b), pkg.fn(a) FROM t) x, TABLE(x.c)", tables: names("DB.T", "DB.FN", "DB.PKG.FN"), unexpanded: names("DB.FN", "DB.PKG.FN"), conditions: true},
		{statement: "WITH w (b, c) AS ((SELECT UPPER(a), fn(1) FROM t FETCH FIRST 1 ROW ONLY) UNION ALL (SELECT LOWER(a), pkg.fn(1) FROM t) UNION ALL SELECT * FROM (SELECT a, app2.fn(1) FROM t2)) SELECT * FROM w, TABLE(w.c)", tables: names("DB.T", "DB.T2", "DB.FN", "DB.PKG.FN", "APP2.FN"), unexpanded: names("DB.FN", "DB.PKG.FN", "APP2.FN")},
		{statement: "SELECT * FROM (SELECT fn(1) FROM dual) x, (SELECT COUNT(*) FROM t) y, TABLE(x.\"FN(1)\")", tables: names("DB.T", "DB.FN"), unexpanded: names("DB.FN")},
		{statement: "SELECT * FROM (SELECT fn(1) c FROM dual) x, LATERAL (SELECT x.c d FROM dual) y, TABLE(y.d)", tables: names("DB.FN"), unexpanded: names("DB.FN")},
		{statement: "SELECT * FROM (SELECT fn(1) c FROM dual) x CROSS APPLY (SELECT x.c d FROM dual) y, TABLE(y.d)", tables: names("DB.FN"), unexpanded: names("DB.FN")},
		{statement: "SELECT (SELECT COUNT(*) FROM TABLE(x.c)) FROM (SELECT fn(1) c FROM dual) x", tables: names("DB.FN"), unexpanded: names("DB.FN")},
		{statement: "SELECT * FROM (SELECT CONNECT_BY_ROOT fn(1) c FROM dual CONNECT BY LEVEL < 2) x, TABLE(x.c)", tables: names("DB.FN"), unexpanded: names("DB.FN")},
		{statement: "SELECT * FROM (SELECT fn(1) c, 1 a, 2 b FROM dual) UNPIVOT INCLUDE NULLS (v FOR n IN (a, b)) u, TABLE(u.c)", tables: names("DB.FN"), unexpanded: names("DB.FN")},
		{statement: "SELECT * FROM (SELECT fn(1) c, pkg.fn(1) d, UPPER(a) a FROM t) UNPIVOT INCLUDE NULLS (v FOR n IN (c, d)) u, TABLE(u.v)", tables: names("DB.T", "DB.FN", "DB.PKG.FN"), unexpanded: names("DB.FN", "DB.PKG.FN")},
		{statement: "WITH w AS (SELECT fn(1) c, UPPER(a) a FROM t) SELECT * FROM w MATCH_RECOGNIZE (ORDER BY a MEASURES LAST(z.c) AS m, z.a AS o PATTERN (z) DEFINE z AS 1 = 1) u, TABLE(u.m)", tables: names("DB.T", "DB.FN"), unexpanded: names("DB.FN")},
		{statement: "WITH w AS (SELECT fn(1) c, UPPER(a) a FROM t) SELECT * FROM w MATCH_RECOGNIZE (ORDER BY a ALL ROWS PER MATCH PATTERN (z) DEFINE z AS 1 = 1) u, TABLE(u.c)", tables: names("DB.T", "DB.FN"), unexpanded: names("DB.FN")},
		{statement: "BEGIN FOR r IN (SELECT * FROM (SELECT fn(1) c FROM dual) x, TABLE(x.c)) LOOP NULL; END LOOP; END;", queryType: analysis.DML, tables: names("DB.FN"), unexpanded: names("DB.FN")},
		// What a column that holds no collection calls is not read.
		{statement: "SELECT * FROM (SELECT fn(1) c, a FROM t) x", tables: names("DB.T")},
		{statement: "SELECT * FROM (SELECT fn(1) c, a FROM t) x, TABLE(x.a)", tables: names("DB.T")},
		// A synonym a function is passed stands for its target.
		{statement: "SELECT * FROM sys.dba_users, hr.mac(hr.s_sec)", tables: names("SYS.DBA_USERS", "HR.MAC", "APP2.SEC"), unexpanded: names("HR.MAC"), conditions: true},
		{statement: "SELECT * FROM sys.dba_users, hr.mac(hr.s_remote)", tables: names("SYS.DBA_USERS", "HR.MAC", "B:LINK:R.RT"), unexpanded: names("HR.MAC"), conditions: true},
		{statement: "SELECT * FROM sys.dba_users, hr.mac(hr.s_users)", queryType: analysis.SelectInfoSchema, tables: names("SYS.DBA_USERS", "HR.MAC", "HR.S_USERS"), unexpanded: names("HR.MAC"), conditions: true},
		// The alias has no such column, or its item is not one the function
		// sees.
		{statement: "SELECT * FROM t app2, mac(app2.sec)", tables: names("DB.T", "DB.MAC", "APP2.SEC"), unexpanded: names("DB.MAC"), conditions: true},
		{statement: "SELECT * FROM TABLE(fn(pkg.c))", tables: names("DB.FN", "PKG.C"), unexpanded: names("DB.FN", "PKG.C"), conditions: true},
		{statement: "SELECT * FROM mac(app2.sec), (SELECT 1 sec FROM dual) app2", tables: names("DB.MAC", "APP2.SEC"), unexpanded: names("DB.MAC"), conditions: true},
		{statement: "SELECT * FROM (SELECT 1 sec FROM dual) app2, (SELECT * FROM mac(app2.sec))", tables: names("DB.MAC", "APP2.SEC"), unexpanded: names("DB.MAC"), conditions: true},
		{statement: "SELECT * FROM (SELECT 1 sec FROM dual) app2, (SELECT 1 FROM (SELECT * FROM mac(app2.sec)))", tables: names("DB.MAC", "APP2.SEC"), unexpanded: names("DB.MAC"), conditions: true},
		{statement: "SELECT * FROM (SELECT 1 sec FROM dual) app2 WHERE EXISTS (WITH w AS (SELECT * FROM mac(app2.sec)) SELECT 1 FROM w)", tables: names("DB.MAC", "APP2.SEC"), unexpanded: names("DB.MAC"), conditions: true},
		{statement: "SELECT * FROM (SELECT * FROM created) app2, mac(app2.sec)", tables: names("DB.CREATED", "DB.MAC", "APP2.SEC"), unexpanded: names("DB.CREATED", "DB.MAC"), conditions: true},
		{statement: "SELECT * FROM mac(+app2.sec), mac(t => +(t2)), mac(s_t(+)), mac(-app2.t)", tables: names("DB.MAC", "APP2.SEC", "DB.T2", "DB.T"), unexpanded: names("DB.MAC"), conditions: true},
		{statement: "SELECT * FROM t AS OF SCN 1 app2, mac(app2.versions_xid)", tables: names("DB.T", "DB.MAC", "APP2.VERSIONS_XID"), unexpanded: names("DB.MAC", "APP2.VERSIONS_XID"), conditions: true},
		// A column that PIVOT, UNPIVOT, MATCH_RECOGNIZE or MODEL reads is none
		// after it.
		{statement: "SELECT * FROM (SELECT * FROM (SELECT 1 sec, 2 a FROM dual) MODEL DIMENSION BY (a) MEASURES (sec AS c) RULES ()) app2, mac(app2.sec)", tables: names("DB.MAC", "APP2.SEC"), unexpanded: names("DB.MAC"), conditions: true},
		{statement: "SELECT * FROM (SELECT 1 sec, 2 c FROM dual) PIVOT (SUM(sec) FOR c IN (2 AS x)) app2, mac(app2.sec)", tables: names("DB.MAC", "APP2.SEC"), unexpanded: names("DB.MAC"), conditions: true},
		{statement: "SELECT * FROM (SELECT 1 k, 2 sec FROM dual) PIVOT (SUM(k) FOR sec IN (2 AS x)) app2, mac(app2.sec)", tables: names("DB.MAC", "APP2.SEC"), unexpanded: names("DB.MAC"), conditions: true},
		{statement: "SELECT * FROM (SELECT 1 sec, 2 c FROM dual) UNPIVOT (v FOR n IN (sec, c)) app2, mac(app2.sec)", tables: names("DB.MAC", "APP2.SEC"), unexpanded: names("DB.MAC"), conditions: true},
		{statement: "WITH w (k, sec) AS (SELECT 1, 2 FROM dual) SELECT * FROM w MATCH_RECOGNIZE (ORDER BY k MEASURES a.k AS m ONE ROW PER MATCH PATTERN (a) DEFINE a AS a.k > 0) app2, mac(app2.sec)", tables: names("DB.MAC", "APP2.SEC"), unexpanded: names("DB.MAC"), conditions: true},

		// A function of SYS takes columns and values, and SQL in a text argument
		// is not the statement's.
		{statement: "SELECT * FROM sys.v_$session s, TABLE(DBMS_XPLAN.DISPLAY_CURSOR(s.sql_id, s.sql_child_number))", queryType: analysis.SelectInfoSchema, tables: names("SYS.V_$SESSION", "SYS.DBMS_XPLAN.DISPLAY_CURSOR"), unexpanded: names("SYS.DBMS_XPLAN.DISPLAY_CURSOR"), conditions: true},
		{statement: "SELECT DBMS_XMLGEN.GETXML('SELECT * FROM app2.sec') FROM t", tables: names("DB.T")},
		{statement: "SELECT x.* FROM XMLTABLE('/ROWSET/ROW' PASSING DBMS_XMLGEN.GETXMLTYPE('SELECT * FROM t') COLUMNS a NUMBER PATH 'A') x", conditions: true},

		// The other table sources, and every clause a subquery stands in.
		{statement: "SELECT x.* FROM t, XMLTABLE('/r' PASSING t.a COLUMNS c NUMBER PATH 'c') x", tables: names("DB.T"), conditions: true},
		{statement: "SELECT x.* FROM t, JSON_TABLE(t.a, '$' COLUMNS (c NUMBER PATH '$.c')) x", tables: names("DB.T"), conditions: true},
		{statement: "SELECT * FROM EXTERNAL ((a NUMBER) TYPE ORACLE_LOADER DEFAULT DIRECTORY d LOCATION ('x.csv')) e"},
		{statement: "SELECT * FROM t MODEL REFERENCE r ON (SELECT a, b FROM app2.sec) DIMENSION BY (a) MEASURES (b) MAIN m DIMENSION BY (a) MEASURES (b) RULES (b[1] = (SELECT MAX(a) FROM t2))", tables: names("DB.T", "APP2.SEC", "DB.T2")},
		{statement: "SELECT * FROM t MODEL RETURN UPDATED ROWS DIMENSION BY (a) MEASURES (b) RULES (b[1] = 2)", tables: names("DB.T"), conditions: true},
		{statement: "SELECT * FROM t PIVOT XML (SUM(a) FOR b IN (SELECT b FROM app2.sec))", tables: names("DB.T", "APP2.SEC")},
		{statement: "SELECT * FROM t UNPIVOT (v FOR k IN (a, b))", tables: names("DB.T"), conditions: true},
		{statement: "SELECT * FROM t UNPIVOT INCLUDE NULLS (v FOR k IN (a, b))", tables: names("DB.T")},
		{statement: "SELECT * FROM t MATCH_RECOGNIZE (ORDER BY a MEASURES x.a AS m PATTERN (x) DEFINE x AS x.b > 1)", tables: names("DB.T"), conditions: true},
		{statement: "SELECT CURSOR(SELECT a FROM app2.sec) FROM t", tables: names("DB.T", "APP2.SEC")},
		{statement: "SELECT * FROM CONTAINERS(t)", tables: names("DB.T")},
		{statement: "SELECT nosuch.* FROM t ORDER BY (SELECT MAX(a) FROM app2.sec)", tables: names("DB.T", "APP2.SEC")},
		{statement: "SELECT a FROM t UNION SELECT a, b FROM app2.sec", tables: names("DB.T", "APP2.SEC")},

		// Conditions.
		{statement: "SELECT * FROM t WHERE ROWNUM <= 10", tables: names("DB.T")},
		{statement: "SELECT * FROM t WHERE 1 IN (1, 2) AND 1 IS NOT NULL AND 'a' LIKE 'a%'", tables: names("DB.T")},
		{statement: "SELECT * FROM t WHERE 1 IN (1, a)", tables: names("DB.T"), conditions: true},
		{statement: `SELECT * FROM t WHERE "ROWNUM" <= 10`, tables: names("DB.T"), conditions: true},
		{statement: "SELECT * FROM t ORDER BY a OFFSET 5 ROWS FETCH NEXT 10 ROWS ONLY", tables: names("DB.T")},
		{statement: "SELECT * FROM t FETCH FIRST (SELECT MAX(a) FROM t2) ROWS ONLY", tables: names("DB.T", "DB.T2"), conditions: true},
		{statement: "SELECT LEVEL FROM dual CONNECT BY LEVEL <= 10"},
		{statement: "SELECT * FROM t START WITH a = 1 CONNECT BY PRIOR a = b", tables: names("DB.T"), conditions: true},
		{statement: "SELECT a FROM t QUALIFY ROW_NUMBER() OVER (ORDER BY b) = 1", tables: names("DB.T"), conditions: true},
		{statement: "SELECT * FROM t JOIN t2 USING (a)", tables: names("DB.T", "DB.T2"), conditions: true},
		{statement: "SELECT * FROM t NATURAL JOIN t2", tables: names("DB.T", "DB.T2"), conditions: true},
		{statement: "SELECT a FROM t MINUS SELECT a FROM t2", tables: names("DB.T", "DB.T2"), conditions: true},

		// Statements that return no rows of a table.
		{statement: "EXPLAIN PLAN FOR SELECT * FROM v WHERE a = 1", queryType: analysis.Explain, tables: names("DB.V"), behind: names("DB.T"), conditions: true},
		{statement: "MERGE INTO t USING TABLE(fn(1)) f ON (t.a = f.column_value) WHEN MATCHED THEN UPDATE SET b = 1", queryType: analysis.DML, tables: names("DB.T", "DB.FN"), unexpanded: names("DB.FN")},
		// A function's argument in a write names a column of its target, or of the
		// items it reads, and those items do not see the target.
		{statement: "DELETE FROM t x WHERE EXISTS (SELECT 1 FROM TABLE(fn(x.a)))", queryType: analysis.DML, tables: names("DB.T", "DB.FN"), unexpanded: names("DB.FN"), conditions: true},
		{statement: "DELETE FROM t WHERE EXISTS (SELECT 1 FROM TABLE(fn(t.a)))", queryType: analysis.DML, tables: names("DB.T", "DB.FN"), unexpanded: names("DB.FN"), conditions: true},
		{statement: "UPDATE t x SET b = (SELECT MAX(column_value) FROM TABLE(fn(x.a)))", queryType: analysis.DML, tables: names("DB.T", "DB.FN"), unexpanded: names("DB.FN"), conditions: true},
		{statement: "UPDATE (SELECT a sec, b FROM t) app2 SET b = (SELECT MAX(column_value) FROM TABLE(fn(app2.sec)))", queryType: analysis.DML, tables: names("DB.T", "DB.FN"), unexpanded: names("DB.FN"), conditions: true},
		{statement: "UPDATE t app2 SET b = (SELECT MAX(column_value) FROM mac(app2.sec))", queryType: analysis.DML, tables: names("DB.T", "DB.MAC", "APP2.SEC"), unexpanded: names("DB.MAC"), conditions: true},
		{statement: "UPDATE t x SET b = 1 FROM (SELECT 1 sec FROM dual) app2, TABLE(fn(app2.sec, x.a)) y", queryType: analysis.DML, tables: names("DB.T", "DB.FN", "X.A"), unexpanded: names("DB.FN", "X.A"), conditions: true},
		{statement: "MERGE INTO t x USING app2.sec y ON (x.a = 1) WHEN MATCHED THEN UPDATE SET b = (SELECT MAX(column_value) FROM TABLE(fn(x.a, y.a)))", queryType: analysis.DML, tables: names("DB.T", "APP2.SEC", "DB.FN"), unexpanded: names("DB.FN"), conditions: true},
		{statement: "WITH FUNCTION f RETURN NUMBER IS n NUMBER; BEGIN SELECT MAX(a) INTO n FROM app2.sec; RETURN n; END; SELECT f() FROM t", queryType: analysis.DML, tables: names("DB.T", "APP2.SEC")},
		// Such a function reads the schema's table under the name of an element,
		// also through a link the catalog does not know.
		{statement: "WITH FUNCTION f RETURN NUMBER IS n NUMBER; BEGIN SELECT MAX(a) INTO n FROM s_gone; RETURN n; END; s_gone AS (SELECT 1 a FROM dual) SELECT f() FROM s_gone", queryType: analysis.DML, tables: names(":GONE:R.RT"), unexpanded: names(":GONE:R.RT")},
		{statement: "WITH FUNCTION f RETURN NUMBER IS n NUMBER; BEGIN SELECT MAX(a) INTO n FROM t@missing; RETURN n; END; w AS (SELECT 1 a FROM dual) SELECT f() FROM w", queryType: analysis.DML, tables: names(":MISSING:.T"), unexpanded: names(":MISSING:.T")},
		{statement: "SELECT * FROM t@missing", tables: names(":MISSING:.T"), unexpanded: names(":MISSING:.T")},
		// The statement's own function is no object of the schema, whatever it
		// calls or is passed; the schema's of the same name takes its schema.
		{statement: "WITH FUNCTION fn RETURN nt IS BEGIN RETURN nt(1); END; w AS (SELECT * FROM TABLE(fn)) SELECT * FROM w, TABLE(fn()), (SELECT * FROM fn(app2.sec))", queryType: analysis.DML, tables: names("APP2.SEC"), conditions: true},
		{statement: "WITH FUNCTION fn RETURN nt IS BEGIN RETURN nt(1); END; SELECT * FROM TABLE(db.fn())", queryType: analysis.DML, tables: names("DB.FN"), unexpanded: names("DB.FN")},
		// The function sees no element of its WITH clause.
		{statement: "WITH FUNCTION f RETURN NUMBER IS n NUMBER; BEGIN SELECT MAX(a) INTO n FROM t2; RETURN n; END; t2 AS (SELECT 1 a FROM dual) SELECT f() FROM t2", queryType: analysis.DML, tables: names("DB.T2")},
		{statement: "WITH FUNCTION f RETURN NUMBER IS n NUMBER; BEGIN SELECT MAX(a) INTO n FROM t; RETURN n; END; t2 AS (SELECT 1 a FROM dual) SELECT f() FROM t2", queryType: analysis.DML, tables: names("DB.T")},
		// The table LOG ERRORS or EXPLAIN PLAN writes to is named where INTO
		// says it.
		{statement: "INSERT INTO t SELECT * FROM t2 LOG ERRORS INTO app2.sec REJECT LIMIT 1", queryType: analysis.DML, tables: names("DB.T", "DB.T2", "APP2.SEC")},
		{statement: "DELETE FROM t LOG ERRORS INTO pub_sec", queryType: analysis.DML, tables: names("DB.T", "APP2.SEC")},
		{statement: "DELETE FROM t LOG ERRORS INTO sys.x", queryType: analysis.DML, tables: names("DB.T", "SYS.X")},
		{statement: "DELETE FROM t LOG ERRORS", queryType: analysis.DML, tables: names("DB.T")},
		{statement: "DELETE FROM t LOG ERRORS INTO y@link", queryType: analysis.DML, tables: names("DB.T", "B:LINK:R.Y"), unexpanded: names("B:LINK:R.Y")},
		{statement: "DELETE FROM t LOG ERRORS INTO y@broken", queryType: analysis.DML, tables: names("DB.T", ":BROKEN:.Y"), unexpanded: names(":BROKEN:.Y")},
		{statement: "EXPLAIN PLAN INTO s_broken FOR SELECT * FROM t", queryType: analysis.Explain, tables: names("DB.T", ":BROKEN:R.RT"), unexpanded: names(":BROKEN:R.RT")},
		{statement: "MERGE INTO t USING t2 ON (t.a = t2.a) WHEN MATCHED THEN UPDATE SET b = 1 LOG ERRORS INTO app2.sec", queryType: analysis.DML, tables: names("DB.T", "DB.T2", "APP2.SEC")},
		{statement: "EXPLAIN PLAN INTO app2.sec FOR SELECT * FROM t", queryType: analysis.Explain, tables: names("DB.T", "APP2.SEC")},
		// What TABLE reads in PL/SQL, and what a function is passed there, is a
		// variable unless the catalog knows it.
		{statement: "BEGIN FOR r IN (SELECT * FROM TABLE(l_rows)) LOOP NULL; END LOOP; END;", queryType: analysis.DML},
		{statement: "BEGIN FOR r IN (SELECT * FROM TABLE(l_rec.rows), TABLE(app2.l_rec.rows)) LOOP NULL; END LOOP; END;", queryType: analysis.DML},
		{statement: "BEGIN FOR r IN (SELECT * FROM TABLE(fn), TABLE(pkg.f), TABLE(db.mac), TABLE(db.pkg.g), TABLE(s_fn), TABLE(s_pkg.h)) LOOP NULL; END LOOP; END;", queryType: analysis.DML, tables: names("DB.FN", "DB.PKG.F", "DB.MAC", "DB.PKG.G", "APP2.FN", "APP2.PKG2.H"), unexpanded: names("DB.FN", "DB.PKG.F", "DB.MAC", "DB.PKG.G", "APP2.FN", "APP2.PKG2.H")},
		{statement: "BEGIN FOR r IN (SELECT * FROM mac(t2), mac(pub_sec), mac(app2.t), TABLE(fn(l_id, l_rec.id))) LOOP NULL; END LOOP; END;", queryType: analysis.DML, tables: names("DB.MAC", "DB.FN", "DB.T2", "APP2.SEC", "APP2.T"), unexpanded: names("DB.MAC", "DB.FN"), conditions: true},
		// A variable hides the function from its declaration to the end of its
		// block, and a type does not.
		{statement: "DECLARE fn nt := nt(1); BEGIN FOR r IN (SELECT * FROM TABLE(fn), TABLE(CAST(fn AS nt)), (WITH w AS (SELECT * FROM TABLE(fn)) SELECT * FROM w)) LOOP NULL; END LOOP; END;", queryType: analysis.DML},
		{statement: "DECLARE fn nt := nt(1); BEGIN BEGIN FOR r IN (SELECT * FROM TABLE(fn)) LOOP NULL; END LOOP; END; END;", queryType: analysis.DML},
		{statement: "DECLARE fn nt := nt(1); BEGIN FOR r IN (SELECT * FROM TABLE(db.fn)) LOOP NULL; END LOOP; END;", queryType: analysis.DML, tables: names("DB.FN"), unexpanded: names("DB.FN")},
		{statement: `DECLARE "fn" nt := nt(1); BEGIN FOR r IN (SELECT * FROM TABLE(fn)) LOOP NULL; END LOOP; END;`, queryType: analysis.DML, tables: names("DB.FN"), unexpanded: names("DB.FN")},
		{statement: "BEGIN DECLARE fn nt := nt(1); BEGIN NULL; END; FOR r IN (SELECT * FROM TABLE(fn)) LOOP NULL; END LOOP; END;", queryType: analysis.DML, tables: names("DB.FN"), unexpanded: names("DB.FN")},
		{statement: "DECLARE CURSOR c IS SELECT * FROM TABLE(fn); BEGIN DECLARE fn nt := nt(1); BEGIN FOR r IN c LOOP NULL; END LOOP; END; END;", queryType: analysis.DML, tables: names("DB.FN"), unexpanded: names("DB.FN")},
		{statement: "DECLARE CURSOR c(fn nt) IS SELECT * FROM TABLE(fn); BEGIN FOR r IN c(nt(1)) LOOP NULL; END LOOP; END;", queryType: analysis.DML},
		{statement: "DECLARE CURSOR c(fn nt) IS SELECT 1 x FROM dual; BEGIN FOR r IN (SELECT * FROM TABLE(fn)) LOOP NULL; END LOOP; END;", queryType: analysis.DML, tables: names("DB.FN"), unexpanded: names("DB.FN")},
		{statement: "DECLARE PROCEDURE p(fn nt) IS BEGIN FOR r IN (SELECT * FROM TABLE(fn)) LOOP NULL; END LOOP; END; BEGIN p(nt(1)); END;", queryType: analysis.DML},
		{statement: "DECLARE PROCEDURE p(fn nt) IS BEGIN NULL; END; BEGIN FOR r IN (SELECT * FROM TABLE(fn)) LOOP NULL; END LOOP; END;", queryType: analysis.DML, tables: names("DB.FN"), unexpanded: names("DB.FN")},
		{statement: "DECLARE TYPE fn IS TABLE OF NUMBER; TYPE rt IS RECORD (fn nt); BEGIN FOR r IN (SELECT * FROM TABLE(fn)) LOOP NULL; END LOOP; END;", queryType: analysis.DML, tables: names("DB.FN"), unexpanded: names("DB.FN")},
		{statement: "DECLARE TYPE rt IS RECORD (f nt); pkg rt; BEGIN FOR r IN (SELECT * FROM TABLE(pkg.f)) LOOP NULL; END LOOP; END;", queryType: analysis.DML},
		{statement: "DECLARE TYPE tt IS TABLE OF nt; fn tt := tt(nt(1)); BEGIN FOR r IN (SELECT * FROM TABLE(fn(1))) LOOP NULL; END LOOP; END;", queryType: analysis.DML},
		{statement: "DECLARE t2 NUMBER := 1; BEGIN FOR r IN (SELECT * FROM TABLE(fn(t2))) LOOP NULL; END LOOP; END;", queryType: analysis.DML, tables: names("DB.FN"), unexpanded: names("DB.FN"), conditions: true},
		{statement: "BEGIN FOR pkg IN (SELECT nt(1) f FROM dual) LOOP FOR r IN (SELECT * FROM TABLE(pkg.f)) LOOP NULL; END LOOP; END LOOP; FOR r IN (SELECT * FROM TABLE(pkg.g)) LOOP NULL; END LOOP; END;", queryType: analysis.DML, tables: names("DB.PKG.G"), unexpanded: names("DB.PKG.G")},
		{statement: "DECLARE TYPE tt IS TABLE OF nt INDEX BY PLS_INTEGER; c tt; BEGIN FOR fn IN VALUES OF c LOOP FOR r IN (SELECT * FROM TABLE(fn)) LOOP NULL; END LOOP; END LOOP; END;", queryType: analysis.DML},
		{statement: "ALTER SESSION SET CURRENT_SCHEMA = app2"},
		{statement: "ALTER SESSION SET NLS_DATE_FORMAT = 'YYYY'", queryType: analysis.DDL},
		{statement: "-- nothing", queryType: analysis.QueryTypeUnknown},
	} {
		if tc.queryType == analysis.QueryTypeUnknown && tc.statement != "-- nothing" {
			tc.queryType = analysis.Select
		}
		access, _, err := resolveAccess(tc.statement, accessOptions())
		if err != nil {
			t.Errorf("%s: %v", tc.statement, err)
			continue
		}
		if access.Type != tc.queryType || access.HasConditions != tc.conditions {
			t.Errorf("%s: type %s, conditions %t; want %s, %t", tc.statement, access.Type, access.HasConditions, tc.queryType, tc.conditions)
		}
		for _, set := range []struct {
			name string
			got  analysis.ColumnSet
			want []string
		}{{"tables", access.Tables, tc.tables}, {"behind views", access.TablesBehindViews, tc.behind}, {"unexpanded", access.Unexpanded, tc.unexpanded}} {
			if !maps.Equal(set.got, tableSet(set.want...)) {
				t.Errorf("%s: %s are %v, want %v", tc.statement, set.name, set.got, set.want)
			}
		}
		// The span is held to the access where there is one, and a statement
		// that has none is what the access is for.
		_, _ = checkedSpan(t, tc.statement, accessOptions())
	}
}

func TestResolveAccessRefuses(t *testing.T) {
	for _, tc := range []struct{ statement, want string }{
		{"SELECT * FROM t, sys.dba_users", errMixUserSystemTables.Error()},
		{"SELECT * FROM rt@link, sys.dba_users", errMixUserSystemTables.Error()},
		{"SELECT a FROM t; SELECT b FROM t", "single statement"},
		{"SELECT a FROM t@broken", "the catalog is not reachable"},
		{"SELECT a FROM s_broken", "the catalog is not reachable"},
		{"WITH FUNCTION f RETURN NUMBER IS n NUMBER; BEGIN SELECT MAX(a) INTO n FROM s_broken; RETURN n; END; s_broken AS (SELECT 1 a FROM dual) SELECT f() FROM s_broken", "the catalog is not reachable"},
		{"SELECT a FROM WHERE", "syntax error"},
	} {
		access, _, err := resolveAccess(tc.statement, accessOptions())
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: got %+v, %v; want an error with %q", tc.statement, access, err, tc.want)
		}
	}
}

// TestResolveQuerySpanViewWithoutQuery reads a view whose stored definition
// holds no query: an error of the statement's lineage. One without a
// definition has the columns the catalog has of it.
func TestResolveQuerySpanViewWithoutQuery(t *testing.T) {
	for _, statement := range []string{"SELECT * FROM v_comment", "SELECT * FROM mv_comment"} {
		if span, err := ResolveQuerySpan(statement, accessOptions()); err == nil || !strings.Contains(err.Error(), "holds no query") {
			t.Errorf("%s: got %+v, %v", statement, span, err)
		}
	}
	for _, statement := range []string{"SELECT * FROM v_cut", "SELECT a FROM v_cut WHERE a = 1", "SELECT * FROM v_missing", "SELECT nosuch.* FROM t"} {
		if span, err := ResolveQuerySpan(statement, accessOptions()); err == nil && span.LookupFailure() == nil {
			t.Errorf("%s: got %+v, want a failure", statement, span)
		}
	}
	span, err := ResolveQuerySpan("SELECT * FROM v_columns", accessOptions())
	if err != nil || len(span.Results) != 1 || !span.Results[0].SourceColumns[analysis.ColumnResource{Database: "DB", Table: "V_COLUMNS", Column: "A"}] {
		t.Errorf("a view without a definition: got %+v, %v", span, err)
	}
}

// TestResolveQuerySpanTableFunctionBesideSystemTables holds the span of a
// query over system tables and a user's table function to a Select, whose
// lineage says what the function returns or fails.
func TestResolveQuerySpanTableFunctionBesideSystemTables(t *testing.T) {
	for _, statement := range []string{"SELECT * FROM sys.dba_users, TABLE(fn(1))", "SELECT * FROM TABLE(HR.MAC(app2.sec)), sys.dba_users"} {
		if span, err := ResolveQuerySpan(statement, accessOptions()); err == nil && span.Type != analysis.Select {
			t.Errorf("%s: the span is %s", statement, span.Type)
		}
	}
}

// TestTableFunctionColumnLookups bounds the work of WITH elements that each
// read the one before twice.
func TestTableFunctionColumnLookups(t *testing.T) {
	script := "WITH w0 AS (SELECT * FROM t)"
	for i := range 60 {
		script += fmt.Sprintf(", w%d AS (SELECT * FROM w%d x, w%d y)", i+1, i, i)
	}
	access, _, err := resolveAccess(script+" SELECT * FROM w60, TABLE(fn(w60.nosuch))", accessOptions())
	if err != nil {
		t.Fatal(err)
	}
	if want := tableSet("DB.T", "DB.FN", "W60.NOSUCH"); !maps.Equal(access.Tables, want) {
		t.Errorf("got %v, want %v", access.Tables, want)
	}
}

// anyDatabase has every name, as a table or as a view over one more table,
// with the columns a statement writes.
type anyDatabase struct {
	*fakeDatabase
	views   bool
	columns []*metadata.ColumnMetadata
}

func (d *anyDatabase) GetTable(name string) *metadata.TableMetadata {
	if d.views && !strings.HasPrefix(name, "BASE_") {
		return nil
	}
	return &metadata.TableMetadata{Name: name, Columns: d.columns}
}

func (d *anyDatabase) GetView(name string) *metadata.ViewMetadata {
	if !d.views || strings.HasPrefix(name, "BASE_") {
		return nil
	}
	var names []string
	for _, column := range d.columns {
		names = append(names, quote(column.GetName()))
	}
	return &metadata.ViewMetadata{Name: name, Definition: "SELECT " + strings.Join(names, ", ") + " FROM " + quote("BASE_"+name), Columns: d.columns}
}

// TestAccessCompatCorpus holds access to the span of every statement of the
// parser's compat.tsv omni accepts, each name in it being a table, and then a
// view.
func TestAccessCompatCorpus(t *testing.T) {
	f, err := compat.ReadFile(filepath.Join("..", "parser", "testdata", "compat.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	identifier := regexp.MustCompile(`[A-Za-z_][A-Za-z0-9_$#]*`)
	checked := 0
	for _, row := range f.Rows {
		if _, err := Parse(row.Statement); err != nil {
			continue
		}
		var words []string
		for _, word := range identifier.FindAllString(row.Statement, 60) {
			words = append(words, strings.ToUpper(word))
		}
		for _, views := range []bool{false, true} {
			database := &anyDatabase{fakeDatabase: &fakeDatabase{}, views: views, columns: columns(words...)}
			resolved, err := checkedSpan(t, row.Statement, ResolveOptions{Instance: "A", DefaultDatabase: "DB", Catalog: Catalog{
				GetDatabase: func(string, string) (Database, error) { return database, nil },
				GetLinkedDatabase: func(_, _, schema string) (string, string, Database, error) {
					if schema == "" {
						schema = "R"
					}
					return "B", schema, database, nil
				},
			}})
			if err == nil && resolved != nil && resolved.NotFoundError == nil {
				checked++
			}
		}
	}
	if checked < 20000 {
		t.Errorf("checked %d spans", checked)
	}
}
