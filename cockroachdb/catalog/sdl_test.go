package catalog_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/cockroachdb/catalog"
	"github.com/bytebase/omni/metadata"
)

func TestLoadSDLRefuses(t *testing.T) {
	for name, sdl := range map[string]string{
		"syntax":             "CREATE TABLE (",
		"data":               "INSERT INTO t VALUES (1)",
		"missing table":      "CREATE INDEX i ON app.t (a)",
		"missing column":     "CREATE TABLE t (a INT8); COMMENT ON COLUMN t.b IS 'x'",
		"table as select":    "CREATE TABLE t AS SELECT 1",
		"unknown sequence":   "ALTER SEQUENCE s INCREMENT BY 2",
		"temporary":          "CREATE TEMP TABLE t (id INT8 PRIMARY KEY)",
		"temporary sequence": "CREATE TEMP SEQUENCE s",
		"partition":          "CREATE TABLE t (id INT8 PRIMARY KEY) PARTITION BY LIST (id) (PARTITION p VALUES IN (1))",
		"family twice":       "CREATE TABLE t (id INT8 PRIMARY KEY, a STRING, b STRING FAMILY f1, FAMILY f1 (id, a))",
		"column in two":      "CREATE TABLE t (id INT8 PRIMARY KEY, a STRING, FAMILY f1 (id, a), FAMILY f2 (a))",
		"family of nothing":  "CREATE TABLE t (id INT8 PRIMARY KEY, FAMILY f1 (id, a))",
		"unknown family":     "CREATE TABLE t (id INT8 PRIMARY KEY); ALTER TABLE t ADD COLUMN a INT8 FAMILY f",
		"family exists":      "CREATE TABLE t (id INT8 PRIMARY KEY, a INT8, FAMILY f (id), FAMILY g (a)); ALTER TABLE t ADD COLUMN b INT8 CREATE FAMILY g",
		"temporary view":     "CREATE TEMP VIEW v AS SELECT 1 AS n",
		"schema rename":      "CREATE SCHEMA old; CREATE TABLE old.t (id INT8 PRIMARY KEY); ALTER SCHEMA old RENAME TO new",
		"table twice":        "CREATE TABLE t (id INT8 PRIMARY KEY); CREATE TABLE t (id INT8 PRIMARY KEY)",
		"column twice":       "CREATE TABLE t (id INT8 PRIMARY KEY, a STRING); ALTER TABLE t ADD COLUMN a INT8",
		"index twice":        "CREATE TABLE t (id INT8 PRIMARY KEY, a INT8); CREATE INDEX i ON t (a); CREATE INDEX i ON t (a)",
		"view twice":         "CREATE VIEW v AS SELECT 1 AS n; CREATE VIEW v AS SELECT 1 AS n",
		"view over table":    "CREATE TABLE v (id INT8 PRIMARY KEY); CREATE VIEW v AS SELECT 1 AS n",
		"sequence twice":     "CREATE SEQUENCE s; CREATE SEQUENCE s",
		"type twice":         "CREATE TYPE e AS ENUM ('a'); CREATE TYPE e AS ENUM ('b')",
		"function twice":     "CREATE FUNCTION f() RETURNS INT8 LANGUAGE SQL AS $$ SELECT 1 $$; CREATE FUNCTION f() RETURNS INT8 LANGUAGE SQL AS $$ SELECT 2 $$",
		"partition all":      "CREATE TABLE t (id INT8 PRIMARY KEY, r INT8 NOT NULL) PARTITION ALL BY LIST (r) (PARTITION p VALUES IN (1))",
		"policy twice":       "CREATE TABLE t (id INT8 PRIMARY KEY); CREATE POLICY p ON t; CREATE POLICY p ON t",
		"policy no table":    "CREATE POLICY p ON t",
		"policy to whoever":  "CREATE TABLE t (id INT8 PRIMARY KEY); CREATE POLICY p ON t TO CURRENT_USER",
		"trigger twice":      "CREATE TABLE t (id INT8 PRIMARY KEY); CREATE TRIGGER g BEFORE INSERT ON t FOR EACH ROW EXECUTE FUNCTION f(); CREATE TRIGGER g BEFORE INSERT ON t FOR EACH ROW EXECUTE FUNCTION f()",
		"rowid of a key":     "CREATE TABLE t (id INT8 PRIMARY KEY); COMMENT ON COLUMN t.rowid IS 'x'",
		"rowid reference":    "CREATE TABLE p (a INT8); CREATE TABLE c (id INT8 PRIMARY KEY, pid INT8 REFERENCES p)",
	} {
		t.Run(name, func(t *testing.T) {
			_, err := catalog.LoadSDL(sdl)
			require.Error(t, err)
		})
	}
}

func TestBuildSDLMigrationPlan(t *testing.T) {
	source := `SET statement_timeout = 0;
SELECT pg_catalog.set_config('search_path', '', false);
CREATE TABLE public.users (id INT8 PRIMARY KEY, team INT8 REFERENCES public.teams);
CREATE TABLE public.teams (id INT8 PRIMARY KEY);`
	plan, err := catalog.BuildSDLMigrationPlan(source, source, catalog.SDLMigrationOptions{})
	require.NoError(t, err)
	require.Nil(t, plan)

	_, err = catalog.BuildSDLMigrationPlan("CREATE TABLE (", source, catalog.SDLMigrationOptions{})
	require.ErrorContains(t, err, "failed to load source schema")
	_, err = catalog.BuildSDLMigrationPlan(source, "CREATE TABLE (", catalog.SDLMigrationOptions{})
	require.ErrorContains(t, err, "failed to load target schema")

	target := `CREATE TABLE public.users (id INT8 PRIMARY KEY, email STRING);
CREATE TABLE public.teams (id INT8 PRIMARY KEY);`
	plan, err = catalog.BuildSDLMigrationPlan(source, target, catalog.SDLMigrationOptions{})
	require.NoError(t, err)
	require.Equal(t, "ALTER TABLE \"public\".\"users\" DROP CONSTRAINT \"users_team_fkey\";\n"+
		"ALTER TABLE \"public\".\"users\" DROP COLUMN \"team\";\n"+
		"ALTER TABLE \"public\".\"users\" ADD COLUMN \"email\" STRING", plan.SQL())
	var types []catalog.MigrationOpType
	for _, op := range plan.Ops {
		types = append(types, op.Type)
	}
	require.Equal(t, []catalog.MigrationOpType{catalog.OpDropConstraint, catalog.OpDropColumn, catalog.OpAddColumn}, types)
}

// TestSDLMigrationDetachesForeignKey replaces the unique key of a quoted column
// that a foreign key references, which CockroachDB refuses to drop before it.
func TestSDLMigrationDetachesForeignKey(t *testing.T) {
	const child = ` CREATE TABLE c (id INT8 PRIMARY KEY, a INT8, CONSTRAINT fk FOREIGN KEY (a) REFERENCES t ("Team Id"));`
	for _, unique := range []string{"UNIQUE WITHOUT INDEX", "UNIQUE"} {
		plan, err := catalog.BuildSDLMigrationPlan(
			`CREATE TABLE t (id INT8 PRIMARY KEY, "Team Id" INT8, CONSTRAINT u `+unique+` ("Team Id"));`+child,
			`CREATE TABLE t (id INT8 PRIMARY KEY, "Team Id" INT8, CONSTRAINT u2 UNIQUE ("Team Id"));`+child,
			catalog.SDLMigrationOptions{})
		require.NoError(t, err)
		sql := plan.SQL()
		require.Regexp(t, `(?s)DROP CONSTRAINT "fk".*(DROP CONSTRAINT "u"|@"u" CASCADE).*ADD CONSTRAINT "fk"`, sql)
	}
}

// TestSDLKeepsUniqueKey keeps a key whose predicate CockroachDB stores
// with its literal annotated.
func TestSDLKeepsUniqueKey(t *testing.T) {
	for _, unique := range []string{
		"ALTER TABLE t ADD CONSTRAINT u UNIQUE WITHOUT INDEX (a) WHERE d > '2020-01-01'",
		"CREATE UNIQUE INDEX u ON t (a) WHERE d > '2020-01-01'",
	} {
		const table = "CREATE TABLE t (id INT8 PRIMARY KEY, a INT8, d DATE); "
		plan, err := catalog.BuildSDLMigrationPlan(table+unique+":::DATE", table+unique, catalog.SDLMigrationOptions{})
		require.NoError(t, err)
		require.Nil(t, plan, "%v", plan)
	}
	// Nor does whether it is validated make it another key.
	const unique = "CREATE TABLE t (id INT8 PRIMARY KEY, a INT8); ALTER TABLE t ADD CONSTRAINT u UNIQUE WITHOUT INDEX (a)"
	plan, err := catalog.BuildSDLMigrationPlan(unique+" NOT VALID", unique, catalog.SDLMigrationOptions{})
	require.NoError(t, err)
	require.Nil(t, plan, "%v", plan)
}

// TestLoadSDLReadsDump reads the DDL cockroachdb/driver dumps, which Bytebase
// hands the SDL diff as a raw schema, and requires the SDL rendered from it to
// hold the same schema. LoadSDL refuses a table with partitions.
func TestLoadSDLReadsDump(t *testing.T) {
	text, err := os.ReadFile(filepath.Join("..", "driver", "testdata", "dump", "default.sql"))
	require.NoError(t, err)
	_, err = catalog.LoadSDL(string(text))
	require.ErrorContains(t, err, "table app.parted_all: PARTITION BY is not supported")
	dump := regexp.MustCompile(`(?m)^CREATE (?:TABLE "app"\."parted\w*" (?s:.*?);\n|(?:UNIQUE )?INDEX parted_.*\n)`).ReplaceAllString(string(text), "")
	loaded, err := catalog.LoadSDL(string(dump))
	require.NoError(t, err)
	sdl, err := catalog.DatabaseDefinition(loaded, catalog.DefinitionOptions{SDLFormat: true})
	require.NoError(t, err)
	require.NotContains(t, sdl, "omni_testdump")
	plan, err := catalog.BuildSDLMigrationPlan(sdl, string(dump), catalog.SDLMigrationOptions{})
	require.NoError(t, err)
	require.Nil(t, plan, "SDL:\n%s\ndiffers from the dump by:\n%s", sdl, plan.SQL())
}

// TestLoadSDLReadsPolicyRoles reads role names as CockroachDB stores them, so a
// migration quotes each once and compares it with a synced one.
func TestLoadSDLReadsPolicyRoles(t *testing.T) {
	const table = "CREATE TABLE t (id INT8 PRIMARY KEY);\n"
	policy := table + `CREATE POLICY p ON t TO "App-User", "app-user", Reader`
	loaded, err := catalog.LoadSDL(policy)
	require.NoError(t, err)
	require.Equal(t, []string{"app-user", "reader"}, loaded.Schemas[0].Tables[0].Policies[0].Roles)
	plan, err := catalog.BuildSDLMigrationPlan(table, policy, catalog.SDLMigrationOptions{})
	require.NoError(t, err)
	require.Equal(t, `CREATE POLICY "p" ON "public"."t" FOR ALL TO "app-user", reader`, plan.SQL())
}

// TestLoadSDLKeepsValidity reads NOT VALID and the VALIDATE CONSTRAINT after
// it, so a constraint a migration adds is validated only where the SDL says.
func TestLoadSDLKeepsValidity(t *testing.T) {
	const table = "CREATE TABLE t (id INT8 PRIMARY KEY, a INT8);"
	plan, err := catalog.BuildSDLMigrationPlan(table, table+`
ALTER TABLE t ADD CONSTRAINT positive CHECK (a > 0) NOT VALID;
ALTER TABLE t ADD CONSTRAINT small CHECK (a < 9) NOT VALID;
ALTER TABLE t VALIDATE CONSTRAINT small;
ALTER TABLE t ADD CONSTRAINT self FOREIGN KEY (a) REFERENCES t (id) NOT VALID;`, catalog.SDLMigrationOptions{})
	require.NoError(t, err)
	sql := plan.SQL()
	require.Contains(t, sql, `ADD CONSTRAINT "positive" CHECK ((a > 0)) NOT VALID`)
	require.NotContains(t, sql, "((a < 9)) NOT VALID")
	require.Contains(t, sql, "REFERENCES \"public\".\"t\" (\"id\")\n    NOT VALID")
}

// TestLoadSDLNamesChecks names unnamed checks as v25.2.3 does: a table's own
// checks before its columns' checks, each check_ and its columns, then 1, 2
// and on past the names taken.
func TestLoadSDLNamesChecks(t *testing.T) {
	loaded, err := catalog.LoadSDL(`CREATE TABLE t (id INT8 PRIMARY KEY, a INT8 CHECK (a > 0) CHECK (a < 10), CHECK (a <> 5), b INT8 CHECK (b > 0), CONSTRAINT check_b1 CHECK (b < 9));
ALTER TABLE t ADD CHECK (a <> 7);
ALTER TABLE t ADD CHECK (b <> 7);`)
	require.NoError(t, err)
	names := make(map[string]string)
	for _, check := range loaded.Schemas[0].Tables[0].CheckConstraints {
		names[check.Expression] = check.Name
	}
	require.Equal(t, map[string]string{
		"((a != 5))": "check_a",
		"((a > 0))":  "check_a1",
		"((a < 10))": "check_a2",
		"((b > 0))":  "check_b",
		"((b < 9))":  "check_b1",
		"((a != 7))": "check_a3",
		"((b != 7))": "check_b2",
	}, names)
}

// TestSDLViewWithCTE orders a view after the stored view it reads, not after
// a stored view its CTE shares a name with.
func TestSDLViewWithCTE(t *testing.T) {
	plan, err := catalog.BuildSDLMigrationPlan("", `CREATE TABLE public.t (id INT8 PRIMARY KEY);
CREATE VIEW public.z AS WITH a AS (SELECT id FROM public.t) SELECT id FROM a;
CREATE VIEW public.a AS SELECT id FROM public.z;`, catalog.SDLMigrationOptions{})
	require.NoError(t, err)
	sql := plan.SQL()
	require.Less(t, strings.Index(sql, `CREATE VIEW "public"."z"`), strings.Index(sql, `CREATE VIEW "public"."a"`), sql)
}

// TestSDLSequenceAlterBounds holds ALTER SEQUENCE's bounds to v25.2.3: NO
// MINVALUE and NO MAXVALUE reset to INT8's defaults, and a bound left at its
// type's limit widens to INT8's.
func TestSDLSequenceAlterBounds(t *testing.T) {
	plan, err := catalog.BuildSDLMigrationPlan("CREATE SEQUENCE s MINVALUE 5;", "CREATE SEQUENCE s MINVALUE 5; ALTER SEQUENCE s NO MINVALUE;", catalog.SDLMigrationOptions{})
	require.NoError(t, err)
	require.NotNil(t, plan)
	require.Contains(t, plan.SQL(), "MINVALUE 1")

	loaded, err := catalog.LoadSDL(`CREATE SEQUENCE m AS INT2 INCREMENT 3 MINVALUE 5 START 7;
ALTER SEQUENCE m INCREMENT -2 NO MINVALUE;
CREATE SEQUENCE d AS INT4 INCREMENT -1 MINVALUE -50 MAXVALUE -5 START -10;
ALTER SEQUENCE d NO MINVALUE NO MAXVALUE;
CREATE SEQUENCE p AS INT4;
ALTER SEQUENCE p MAXVALUE 2147483647 CACHE 2;`)
	require.NoError(t, err)
	bounds := make(map[string][2]string)
	for _, sequence := range loaded.Schemas[0].Sequences {
		bounds[sequence.Name] = [2]string{sequence.MinValue, sequence.MaxValue}
	}
	require.Equal(t, map[string][2]string{
		"m": {"-9223372036854775808", "9223372036854775807"},
		"d": {"-9223372036854775808", "-1"},
		"p": {"1", "2147483647"},
	}, bounds)
}

// TestSDLKeysKeepValues requires the comparison keys to keep what changes a
// value: a cast that rounds a literal, and annotation-like text in a string.
func TestSDLKeysKeepValues(t *testing.T) {
	for name, pair := range map[string][2]string{
		"rounding cast": {
			"CREATE TABLE t (id INT8 PRIMARY KEY, a DECIMAL DEFAULT 1.5::INT8);",
			"CREATE TABLE t (id INT8 PRIMARY KEY, a DECIMAL DEFAULT 1.5::DECIMAL);",
		},
		"decimal scale": {
			"CREATE TABLE t (id INT8 PRIMARY KEY, a DECIMAL DEFAULT 1.25::DECIMAL(3,1));",
			"CREATE TABLE t (id INT8 PRIMARY KEY, a DECIMAL DEFAULT 1.25);",
		},
		"float4": {
			"CREATE TABLE t (id INT8 PRIMARY KEY, a FLOAT8 DEFAULT 1.1::FLOAT4);",
			"CREATE TABLE t (id INT8 PRIMARY KEY, a FLOAT8 DEFAULT 1.1);",
		},
		"string length": {
			"CREATE TABLE t (id INT8 PRIMARY KEY, a STRING DEFAULT 'abc'::VARCHAR(1));",
			"CREATE TABLE t (id INT8 PRIMARY KEY, a STRING DEFAULT 'abc'::STRING);",
		},
		"time precision": {
			"CREATE TABLE t (id INT8 PRIMARY KEY, a TIMESTAMP DEFAULT '2020-01-01 10:00:00.5'::TIMESTAMP(0));",
			"CREATE TABLE t (id INT8 PRIMARY KEY, a TIMESTAMP DEFAULT '2020-01-01 10:00:00.5'::TIMESTAMP);",
		},
		"cast through a type": {
			"CREATE TABLE t (id INT8 PRIMARY KEY, a STRING DEFAULT '01'::INT8::STRING);",
			"CREATE TABLE t (id INT8 PRIMARY KEY, a STRING DEFAULT '01'::STRING);",
		},
		"float8 rounding": {
			"CREATE TABLE t (id INT8 PRIMARY KEY, a DECIMAL DEFAULT 9007199254740993::FLOAT8);",
			"CREATE TABLE t (id INT8 PRIMARY KEY, a DECIMAL DEFAULT 9007199254740993);",
		},
		"check collation": {
			"CREATE TABLE t (id INT8 PRIMARY KEY, CHECK ('ä' COLLATE en < 'z' COLLATE en));",
			"CREATE TABLE t (id INT8 PRIMARY KEY, CHECK ('ä' COLLATE sv < 'z' COLLATE sv));",
		},
		"literal comparison": {
			"CREATE TABLE t (id INT8 PRIMARY KEY, CHECK (id > 0 OR '01'::INT8 = '1'::INT8));",
			"CREATE TABLE t (id INT8 PRIMARY KEY, CHECK (id > 0 OR '01'::STRING = '1'::STRING));",
		},
		"overload": {
			"CREATE TABLE t (id INT8 PRIMARY KEY, n INT8 DEFAULT length('é'::BYTES));",
			"CREATE TABLE t (id INT8 PRIMARY KEY, n INT8 DEFAULT length('é'::STRING));",
		},
		"arithmetic type": {
			"CREATE TABLE t (id INT8 PRIMARY KEY, a FLOAT8 DEFAULT 9007199254740992::FLOAT8 + 1::FLOAT8 - 9007199254740992::FLOAT8);",
			"CREATE TABLE t (id INT8 PRIMARY KEY, a FLOAT8 DEFAULT 9007199254740992::DECIMAL + 1::DECIMAL - 9007199254740992::DECIMAL);",
		},
		"body overload": {
			"CREATE FUNCTION f() RETURNS INT8 LANGUAGE SQL AS $$ SELECT length('é':::BYTES) $$;",
			"CREATE FUNCTION f() RETURNS INT8 LANGUAGE SQL AS $$ SELECT length('é':::STRING) $$;",
		},
		"oid argument": {
			"CREATE TABLE t (id INT8 PRIMARY KEY, a STRING DEFAULT pg_typeof(1::OID)::STRING);",
			"CREATE TABLE t (id INT8 PRIMARY KEY, a STRING DEFAULT pg_typeof(1)::STRING);",
		},
		"numeric type": {
			"CREATE TABLE t (id INT8 PRIMARY KEY, a STRING DEFAULT pg_typeof(1.0)::STRING);",
			"CREATE TABLE t (id INT8 PRIMARY KEY, a STRING DEFAULT pg_typeof(1)::STRING);",
		},
		"date of a timestamp": {
			"CREATE TABLE t (id INT8 PRIMARY KEY, a TIMESTAMP DEFAULT '2020-01-01 12:34:56'::DATE);",
			"CREATE TABLE t (id INT8 PRIMARY KEY, a TIMESTAMP DEFAULT '2020-01-01 12:34:56');",
		},
		"annotated as another type": {
			"CREATE TABLE t (id INT8 PRIMARY KEY, a TIMESTAMP DEFAULT '2020-01-01 12:34:56':::DATE);",
			"CREATE TABLE t (id INT8 PRIMARY KEY, a TIMESTAMP DEFAULT '2020-01-01 12:34:56');",
		},
		"date cutoff": {
			"CREATE TABLE t (id INT8 PRIMARY KEY, ts TIMESTAMP, CHECK (ts > '2020-01-01 12:34:56'::DATE));",
			"CREATE TABLE t (id INT8 PRIMARY KEY, ts TIMESTAMP, CHECK (ts > '2020-01-01 12:34:56'));",
		},
		"grouping": {
			"CREATE TABLE t (id INT8 PRIMARY KEY, a INT8 DEFAULT (1 + 2) * 3);",
			"CREATE TABLE t (id INT8 PRIMARY KEY, a INT8 DEFAULT 1 + 2 * 3);",
		},
		"string in a body": {
			"CREATE FUNCTION f() RETURNS STRING LANGUAGE SQL AS $$ SELECT 'a:::INT8' $$;",
			"CREATE FUNCTION f() RETURNS STRING LANGUAGE SQL AS $$ SELECT 'a' $$;",
		},
	} {
		t.Run(name, func(t *testing.T) {
			plan, err := catalog.BuildSDLMigrationPlan(pair[0], pair[1], catalog.SDLMigrationOptions{})
			require.NoError(t, err)
			require.NotNil(t, plan)
		})
	}
	for name, pair := range map[string][2]string{
		"stored cast":           {"CREATE TABLE t (id INT8 PRIMARY KEY, a STRING DEFAULT 'x'::STRING);", "CREATE TABLE t (id INT8 PRIMARY KEY, a STRING DEFAULT 'x');"},
		"redundant parentheses": {"CREATE TABLE t (id INT8 PRIMARY KEY, a INT8, CHECK (((a > 0) AND (a < 9))));", "CREATE TABLE t (id INT8 PRIMARY KEY, a INT8, CHECK (a > 0 AND a < 9));"},
		"lossless cast":         {"CREATE TABLE t (id INT8 PRIMARY KEY, a DECIMAL DEFAULT 1.25::DECIMAL, b FLOAT8 DEFAULT 1.5::FLOAT8);", "CREATE TABLE t (id INT8 PRIMARY KEY, a DECIMAL DEFAULT 1.25, b FLOAT8 DEFAULT 1.5);"},
		"column comparison":     {"CREATE TABLE t (id INT8 PRIMARY KEY, s STRING, d DATE, CHECK (s > 'a'::STRING AND d > '2000-01-01'::DATE AND id > 5));", "CREATE TABLE t (id INT8 PRIMARY KEY, s STRING, d DATE, CHECK (s > 'a' AND d > '2000-01-01' AND id > 5));"},
		"own type":              {"CREATE TABLE t (id INT8 PRIMARY KEY, a TIMESTAMP DEFAULT '2020-01-01 12:34:56'::TIMESTAMP, b STRING[] DEFAULT ARRAY[]::STRING[], c INT4 DEFAULT 7:::INT8);", "CREATE TABLE t (id INT8 PRIMARY KEY, a TIMESTAMP DEFAULT '2020-01-01 12:34:56', b STRING[] DEFAULT ARRAY[], c INT4 DEFAULT 7);"},
		"column's own type":     {"CREATE TABLE t (id INT8 PRIMARY KEY, ts TIMESTAMP, s STRING, CHECK (ts > '2020-01-01 12:34:56'::TIMESTAMP AND lower(s) = 'x'::STRING AND s IN ('a'::STRING, 'b'::STRING)));", "CREATE TABLE t (id INT8 PRIMARY KEY, ts TIMESTAMP, s STRING, CHECK (ts > '2020-01-01 12:34:56' AND lower(s) = 'x' AND s IN ('a', 'b')));"},
		"collated default":      {"CREATE TABLE t (id INT8 PRIMARY KEY, a STRING COLLATE en DEFAULT ('x' COLLATE en));", "CREATE TABLE t (id INT8 PRIMARY KEY, a STRING COLLATE en DEFAULT 'x');"},
		"stored annotation":     {"CREATE TABLE t (id INT8 PRIMARY KEY, a DECIMAL DEFAULT 1.5:::DECIMAL);", "CREATE TABLE t (id INT8 PRIMARY KEY, a DECIMAL DEFAULT 1.5);"},
		"annotated body":        {"CREATE FUNCTION f() RETURNS INT8 LANGUAGE SQL AS $$ SELECT 1:::INT8 + 2:::INT8::INT8, 'x':::STRING, ARRAY[1:::INT8, 2:::INT8]:::INT8[] $$;", "CREATE FUNCTION f() RETURNS INT8 LANGUAGE SQL AS $$ SELECT 1 + 2::INT8, 'x', ARRAY[1, 2] $$;"},
	} {
		t.Run(name, func(t *testing.T) {
			plan, err := catalog.BuildSDLMigrationPlan(pair[0], pair[1], catalog.SDLMigrationOptions{})
			require.NoError(t, err)
			require.Nil(t, plan, "%v", plan)
		})
	}
}

// TestLoadSDLNamesIndexes names unnamed indexes as v25.2.3 does: the table,
// the keys and _idx or _key, then 1, 2 and on past the names taken.
func TestLoadSDLNamesIndexes(t *testing.T) {
	loaded, err := catalog.LoadSDL(`CREATE TABLE t (id INT8 PRIMARY KEY, a INT8, b INT8, INDEX t_a_idx1 (a, b), INDEX (a), UNIQUE (a));
CREATE INDEX ON t (a) STORING (b);
CREATE INDEX ON t (a);
CREATE UNIQUE INDEX ON t (a);`)
	require.NoError(t, err)
	var names []string
	for _, index := range loaded.Schemas[0].Tables[0].Indexes {
		names = append(names, index.Name)
	}
	require.Equal(t, []string{"t_pkey", "t_a_idx1", "t_a_idx", "t_a_key", "t_a_idx2", "t_a_idx3", "t_a_key1"}, names)
}

// TestSDLViewColumns compares a view's output names when one SDL lists them
// and the other leaves them to the query.
func TestSDLViewColumns(t *testing.T) {
	plan, err := catalog.BuildSDLMigrationPlan("CREATE VIEW v (a) AS SELECT 1 AS b;", "CREATE VIEW v AS SELECT 1 AS b;", catalog.SDLMigrationOptions{})
	require.NoError(t, err)
	require.NotNil(t, plan)
	plan, err = catalog.BuildSDLMigrationPlan("CREATE TABLE t (id INT8 PRIMARY KEY); CREATE VIEW v (old_name) AS SELECT * FROM t;", "CREATE TABLE t (id INT8 PRIMARY KEY); CREATE VIEW v AS SELECT * FROM t;", catalog.SDLMigrationOptions{})
	require.NoError(t, err)
	require.NotNil(t, plan)
	for name, pair := range map[string][2]string{
		"alias": {"CREATE VIEW v (b) AS SELECT 1 AS b;", "CREATE VIEW v AS SELECT 1 AS b;"},
		"names": {
			`CREATE TABLE t (id INT8 PRIMARY KEY, a INT8); CREATE VIEW v ("?column?", a, id, lower, "case", bool) AS SELECT 1, t.a, (id)::STRING, lower('x'), CASE WHEN true THEN 1 END, true FROM t;`,
			`CREATE TABLE t (id INT8 PRIMARY KEY, a INT8); CREATE VIEW v AS SELECT 1, t.a, (id)::STRING, lower('x'), CASE WHEN true THEN 1 END, true FROM t;`,
		},
		"star": {
			"CREATE TABLE t (id INT8 PRIMARY KEY, a INT8, h INT8 NOT VISIBLE); CREATE VIEW v (id, a) AS SELECT * FROM t;",
			"CREATE TABLE t (id INT8 PRIMARY KEY, a INT8, h INT8 NOT VISIBLE); CREATE VIEW v AS SELECT * FROM t;",
		},
		"star alias": {
			"CREATE TABLE t (id INT8 PRIMARY KEY, a INT8); CREATE VIEW v (renamed, a) AS SELECT * FROM t AS x (renamed);",
			"CREATE TABLE t (id INT8 PRIMARY KEY, a INT8); CREATE VIEW v AS SELECT * FROM t AS x (renamed);",
		},
		"cast constant": {"CREATE VIEW v (text) AS SELECT 'x'::STRING;", "CREATE VIEW v AS SELECT 'x'::STRING;"},
	} {
		t.Run(name, func(t *testing.T) {
			plan, err := catalog.BuildSDLMigrationPlan(pair[0], pair[1], catalog.SDLMigrationOptions{})
			require.NoError(t, err)
			require.Nil(t, plan, "%v", plan)
		})
	}
}

// TestSDLUnqualifiedType reads an unqualified user-defined type as the one in
// public, which is how the sync names it.
func TestSDLUnqualifiedType(t *testing.T) {
	plan, err := catalog.BuildSDLMigrationPlan(
		"CREATE TYPE public.mood AS ENUM ('ok'); CREATE TABLE t (id INT8 PRIMARY KEY, m public.mood, ms public.mood[]);",
		"CREATE TYPE public.mood AS ENUM ('ok'); CREATE TABLE t (id INT8 PRIMARY KEY, m mood, ms mood[]);",
		catalog.SDLMigrationOptions{})
	require.NoError(t, err)
	require.Nil(t, plan, "%v", plan)
}

// TestLoadSDLNamesForeignKeys names unnamed foreign keys as v25.2.3 named
// them on this schema: a table's own before its columns', each the table, its
// columns and _fkey, then _1, _2 and on past the constraint names taken.
func TestLoadSDLNamesForeignKeys(t *testing.T) {
	loaded, err := catalog.LoadSDL(`CREATE TABLE p (id INT8 PRIMARY KEY);
CREATE TABLE q (id INT8 PRIMARY KEY);
CREATE TABLE t (id INT8 PRIMARY KEY, a INT8 REFERENCES p (id), FOREIGN KEY (a) REFERENCES q (id), CONSTRAINT t_a_fkey2 FOREIGN KEY (a) REFERENCES p (id), FOREIGN KEY (a) REFERENCES p (id));
ALTER TABLE t ADD FOREIGN KEY (a) REFERENCES q (id);`)
	require.NoError(t, err)
	names := make(map[string]bool)
	for _, table := range loaded.Schemas[0].Tables {
		if table.Name != "t" {
			continue
		}
		var got []string
		for _, fk := range table.ForeignKeys {
			got = append(got, fk.Name+" "+fk.ReferencedTable)
			names[fk.Name] = true
		}
		require.Equal(t, []string{"t_a_fkey q", "t_a_fkey2 p", "t_a_fkey_1 p", "t_a_fkey_2 p", "t_a_fkey_3 q"}, got)
	}
	require.Len(t, names, 5)
}

// TestSDLNaturalJoinRebuildsView rebuilds a view whose NATURAL join reads a
// column the migration drops, though the query never names it.
func TestSDLNaturalJoinRebuildsView(t *testing.T) {
	plan, err := catalog.BuildSDLMigrationPlan(`CREATE TABLE p (id INT8 PRIMARY KEY, a INT8);
CREATE TABLE q (other INT8 PRIMARY KEY, a INT8);
CREATE VIEW v AS SELECT p.id FROM p NATURAL JOIN q;`, `CREATE TABLE p (id INT8 PRIMARY KEY);
CREATE TABLE q (other INT8 PRIMARY KEY);
CREATE VIEW v AS SELECT p.id FROM p NATURAL JOIN q;`, catalog.SDLMigrationOptions{})
	require.NoError(t, err)
	sql := plan.SQL()
	require.Contains(t, sql, `DROP VIEW "public"."v"`)
	require.Less(t, strings.Index(sql, `DROP VIEW "public"."v"`), strings.Index(sql, `DROP COLUMN "a"`), sql)
}

// TestLoadSDLNamesForeignKeyPastCheck skips a check's name, as v25.2.3 did.
func TestLoadSDLNamesForeignKeyPastCheck(t *testing.T) {
	loaded, err := catalog.LoadSDL(`CREATE TABLE p (id INT8 PRIMARY KEY);
CREATE TABLE u (id INT8 PRIMARY KEY, a INT8 CHECK (a > 0), CONSTRAINT u_a_fkey CHECK (a < 9), FOREIGN KEY (a) REFERENCES p (id));`)
	require.NoError(t, err)
	require.Equal(t, "u_a_fkey_1", loaded.Schemas[0].Tables[1].ForeignKeys[0].Name)
}

// TestSDLViewQualifiedRelations compares a view naming its relations
// unqualified with one naming them in public.
func TestSDLViewQualifiedRelations(t *testing.T) {
	plan, err := catalog.BuildSDLMigrationPlan(
		"CREATE TABLE public.t (id INT8 PRIMARY KEY); CREATE VIEW public.v AS SELECT id FROM public.t; CREATE MATERIALIZED VIEW public.m AS WITH c AS (SELECT id FROM public.t) SELECT id FROM c;",
		"CREATE TABLE t (id INT8 PRIMARY KEY); CREATE VIEW v AS SELECT id FROM t; CREATE MATERIALIZED VIEW m AS WITH c AS (SELECT id FROM t) SELECT id FROM c;",
		catalog.SDLMigrationOptions{})
	require.NoError(t, err)
	require.Nil(t, plan, "%v", plan)
}

// TestSDLOrReplace holds CREATE OR REPLACE to the last definition.
func TestSDLOrReplace(t *testing.T) {
	for name, pair := range map[string][2]string{
		"view": {"CREATE VIEW v AS SELECT 1 AS n;", "CREATE VIEW v AS SELECT 1 AS n; CREATE OR REPLACE VIEW v AS SELECT 2 AS n;"},
		"function": {
			"CREATE FUNCTION f() RETURNS INT8 LANGUAGE SQL AS $$ SELECT 1 $$;",
			"CREATE FUNCTION f() RETURNS INT8 LANGUAGE SQL AS $$ SELECT 1 $$; CREATE OR REPLACE FUNCTION f() RETURNS INT8 LANGUAGE SQL AS $$ SELECT 2 $$;",
		},
	} {
		t.Run(name, func(t *testing.T) {
			plan, err := catalog.BuildSDLMigrationPlan(pair[0], pair[1], catalog.SDLMigrationOptions{})
			require.NoError(t, err)
			require.NotNil(t, plan)
			require.Contains(t, plan.SQL(), "2")
			loaded, err := catalog.LoadSDL(pair[1])
			require.NoError(t, err)
			require.Equal(t, 1, len(loaded.Schemas[0].Views)+len(loaded.Schemas[0].Functions))
		})
	}
}

// TestSDLUnqualifiedRoutine compares an unqualified routine with the one in
// public.
func TestSDLUnqualifiedRoutine(t *testing.T) {
	plan, err := catalog.BuildSDLMigrationPlan(
		"CREATE FUNCTION public.f() RETURNS INT8 LANGUAGE SQL AS $$ SELECT 1 $$;",
		"CREATE FUNCTION f() RETURNS INT8 LANGUAGE SQL AS $$ SELECT 1 $$;",
		catalog.SDLMigrationOptions{})
	require.NoError(t, err)
	require.Nil(t, plan, "%v", plan)
}

// TestSDLViewCTEScope reads a CTE's own name inside its body as the stored
// relation, and as the CTE in the query the WITH heads.
func TestSDLViewCTEScope(t *testing.T) {
	plan, err := catalog.BuildSDLMigrationPlan("", `CREATE TABLE public.t (id INT8 PRIMARY KEY);
CREATE VIEW public.a AS WITH z AS (SELECT id FROM z) SELECT id FROM z;
CREATE VIEW public.z AS SELECT id FROM public.t;`, catalog.SDLMigrationOptions{})
	require.NoError(t, err)
	sql := plan.SQL()
	require.Less(t, strings.Index(sql, `CREATE VIEW "public"."z"`), strings.Index(sql, `CREATE VIEW "public"."a"`), sql)
}

// TestLoadSDLInlinePrimaryKeyName keeps an inline primary key's CONSTRAINT
// name, as v25.2.3 does.
func TestLoadSDLInlinePrimaryKeyName(t *testing.T) {
	loaded, err := catalog.LoadSDL("CREATE TABLE t (id INT8 CONSTRAINT custom_pk PRIMARY KEY); COMMENT ON CONSTRAINT custom_pk ON t IS 'key';")
	require.NoError(t, err)
	require.Equal(t, "custom_pk", loaded.Schemas[0].Tables[0].Indexes[0].Name)
}

// TestSDLRoutineUserTypes reads a routine's unqualified user-defined types as
// the ones in public, and skips a CREATE TABLE IF NOT EXISTS of a table the
// SDL created.
func TestSDLRoutineUserTypes(t *testing.T) {
	plan, err := catalog.BuildSDLMigrationPlan(
		"CREATE TYPE public.mood AS ENUM ('ok'); CREATE FUNCTION public.f(x public.mood) RETURNS public.mood LANGUAGE SQL AS $$ SELECT x $$; CREATE TABLE t (id INT8 PRIMARY KEY);",
		"CREATE TYPE public.mood AS ENUM ('ok'); CREATE FUNCTION f(x mood) RETURNS mood LANGUAGE SQL AS $$ SELECT x $$; CREATE TABLE t (id INT8 PRIMARY KEY); CREATE TABLE IF NOT EXISTS t (id INT8 PRIMARY KEY, extra STRING);",
		catalog.SDLMigrationOptions{})
	require.NoError(t, err)
	require.Nil(t, plan, "%v", plan)
}

// TestSDLIfNotExists skips a CREATE ... IF NOT EXISTS of an object the SDL
// created, as the engine does.
func TestSDLIfNotExists(t *testing.T) {
	source := "CREATE TABLE t (id INT8 PRIMARY KEY, a INT8, b INT8); CREATE INDEX i ON t (a); CREATE SEQUENCE s; CREATE TYPE e AS ENUM ('a'); CREATE VIEW v AS SELECT 1 AS n;"
	plan, err := catalog.BuildSDLMigrationPlan(source, source+
		"ALTER TABLE t ADD COLUMN IF NOT EXISTS a STRING NOT NULL DEFAULT ''; CREATE INDEX IF NOT EXISTS i ON t (b); CREATE SEQUENCE IF NOT EXISTS s INCREMENT 5; CREATE TYPE IF NOT EXISTS e AS ENUM ('b'); CREATE VIEW IF NOT EXISTS v AS SELECT 2 AS n;",
		catalog.SDLMigrationOptions{})
	require.NoError(t, err)
	require.Nil(t, plan, "%v", plan)
}

// TestLoadSDLOneFamily loads a table that names its one family.
func TestLoadSDLOneFamily(t *testing.T) {
	_, err := catalog.LoadSDL("CREATE TABLE t (id INT8 PRIMARY KEY, a STRING, FAMILY f1 (id, a))")
	require.NoError(t, err)
}

// TestSDLNestedCTEScope keeps a nested WITH's names inside the subquery that
// holds it.
func TestSDLNestedCTEScope(t *testing.T) {
	plan, err := catalog.BuildSDLMigrationPlan("", `CREATE TABLE public.t (id INT8 PRIMARY KEY);
CREATE VIEW public.a AS SELECT z.id FROM z CROSS JOIN (WITH z AS (SELECT 1 AS n) SELECT n FROM z) AS q;
CREATE VIEW public.z AS SELECT id FROM public.t;`, catalog.SDLMigrationOptions{})
	require.NoError(t, err)
	sql := plan.SQL()
	require.Less(t, strings.Index(sql, `CREATE VIEW "public"."z"`), strings.Index(sql, `CREATE VIEW "public"."a"`), sql)

	// The same query, written with the stored view qualified, is the same view.
	plan, err = catalog.BuildSDLMigrationPlan(`CREATE TABLE public.t (id INT8 PRIMARY KEY);
CREATE VIEW public.z AS SELECT id FROM public.t;
CREATE VIEW public.a AS SELECT z.id FROM public.z CROSS JOIN (WITH z AS (SELECT 1 AS n) SELECT n FROM z) AS q;`, `CREATE TABLE public.t (id INT8 PRIMARY KEY);
CREATE VIEW public.z AS SELECT id FROM public.t;
CREATE VIEW public.a AS SELECT z.id FROM z CROSS JOIN (WITH z AS (SELECT 1 AS n) SELECT n FROM z) AS q;`, catalog.SDLMigrationOptions{})
	require.NoError(t, err)
	require.Nil(t, plan, "%v", plan)
}

// TestLoadSDLSchemaAuthorization names a schema after its AUTHORIZATION role
// when it names none.
func TestLoadSDLSchemaAuthorization(t *testing.T) {
	loaded, err := catalog.LoadSDL("CREATE SCHEMA AUTHORIZATION root;")
	require.NoError(t, err)
	require.Equal(t, "root", loaded.Schemas[0].Name)
	_, err = catalog.LoadSDL("CREATE SCHEMA AUTHORIZATION CURRENT_USER;")
	require.Error(t, err)
}

// TestLoadSDLMarkerLikeNames loads a query whose own identifiers look like
// the markers cteReferences writes.
func TestLoadSDLMarkerLikeNames(t *testing.T) {
	for _, sdl := range []string{
		`CREATE VIEW v AS SELECT 1 AS "omni_table_name_-1";`,
		`CREATE TABLE "omni_table_name_0" (id INT8 PRIMARY KEY); CREATE VIEW v AS SELECT 1 AS "omni_table_name_7" FROM "omni_table_name_0";`,
	} {
		loaded, err := catalog.LoadSDL(sdl)
		require.NoError(t, err)
		require.NotNil(t, loaded)
	}
}

// TestSDLCTEScopeIgnoresStrings scopes CTEs by the query's own parentheses,
// not those a string literal holds.
func TestSDLCTEScopeIgnoresStrings(t *testing.T) {
	plan, err := catalog.BuildSDLMigrationPlan("", `CREATE TABLE public.t (id INT8 PRIMARY KEY);
CREATE VIEW public.a AS SELECT z.id FROM (WITH z AS (SELECT 1 AS n) SELECT '(' AS txt, 'with y as (' AS w FROM z) AS q CROSS JOIN z;
CREATE VIEW public.z AS SELECT id FROM public.t;`, catalog.SDLMigrationOptions{})
	require.NoError(t, err)
	sql := plan.SQL()
	require.Less(t, strings.Index(sql, `CREATE VIEW "public"."z"`), strings.Index(sql, `CREATE VIEW "public"."a"`), sql)
}

// TestSDLKeysKeepTypedConditionals keeps the casts that type a COALESCE.
func TestSDLKeysKeepTypedConditionals(t *testing.T) {
	plan, err := catalog.BuildSDLMigrationPlan(
		"CREATE TABLE t (id INT8 PRIMARY KEY, a STRING DEFAULT COALESCE('01'::INT8, NULL)::STRING);",
		"CREATE TABLE t (id INT8 PRIMARY KEY, a STRING DEFAULT COALESCE('01'::STRING, NULL)::STRING);",
		catalog.SDLMigrationOptions{})
	require.NoError(t, err)
	require.NotNil(t, plan)
}

// TestSDLStarAtCreation expands a star against the relation as it is when
// the view is created, as CockroachDB does, under the relation's name
func TestSDLStarAtCreation(t *testing.T) {
	loaded, err := catalog.LoadSDL("CREATE TABLE t (id INT8 PRIMARY KEY); CREATE VIEW v AS SELECT * FROM t; ALTER TABLE t ADD COLUMN extra STRING;")
	require.NoError(t, err)
	var names []string
	for _, column := range loaded.Schemas[0].Views[0].Columns {
		names = append(names, column.Name)
	}
	require.Equal(t, []string{"id"}, names)
	require.Equal(t, "SELECT t.id FROM t", loaded.Schemas[0].Views[0].Definition)
}

// TestSDLColumnAliasRebuildsView rebuilds a view that reads a column through
// a relation's column alias when the column changes.
func TestSDLColumnAliasRebuildsView(t *testing.T) {
	plan, err := catalog.BuildSDLMigrationPlan(
		"CREATE TABLE t (id INT8 PRIMARY KEY, n INT8); CREATE VIEW v AS SELECT renamed FROM t AS x (id, renamed);",
		"CREATE TABLE t (id INT8 PRIMARY KEY, n STRING); CREATE VIEW v AS SELECT renamed FROM t AS x (id, renamed);",
		catalog.SDLMigrationOptions{})
	require.NoError(t, err)
	sql := plan.SQL()
	require.Contains(t, sql, `DROP VIEW "public"."v"`)
	require.Less(t, strings.Index(sql, `DROP VIEW "public"."v"`), strings.Index(sql, `ALTER COLUMN "n"`), sql)
}

// TestSDLQuotedFunctionColumn keeps a quoted function name's case in the
// output name it infers.
func TestSDLQuotedFunctionColumn(t *testing.T) {
	loaded, err := catalog.LoadSDL(`CREATE FUNCTION "Quoted"() RETURNS INT8 LANGUAGE SQL AS $$ SELECT 1 $$; CREATE VIEW v AS SELECT "Quoted"(), lower('x');`)
	require.NoError(t, err)
	var names []string
	for _, column := range loaded.Schemas[0].Views[0].Columns {
		names = append(names, column.Name)
	}
	require.Equal(t, []string{"Quoted", "lower"}, names)
}

// TestSDLViewColumnsByCockroachDB names view outputs as CockroachDB's own
// GetRenderColName does, for the forms v25.2.3 answered.
func TestSDLViewColumnsByCockroachDB(t *testing.T) {
	loaded, err := catalog.LoadSDL(`CREATE TABLE t (a INT8, b INT8);
CREATE VIEW v AS SELECT 1, t.b, lower('x'), a::STRING, CASE WHEN a > 0 THEN 1 END, count(*) OVER (), 'x'::STRING, true, 2.5:::DECIMAL, COALESCE(a, 0), NULLIF(a, 1) FROM t;`)
	require.NoError(t, err)
	var names []string
	for _, column := range loaded.Schemas[0].Views[0].Columns {
		names = append(names, column.Name)
	}
	require.Equal(t, []string{"?column?", "b", "lower", "a", "case", "count", "text", "bool", "numeric", "coalesce", "nullif"}, names)

	plan, err := catalog.BuildSDLMigrationPlan("CREATE VIEW v (old_name) AS SELECT COALESCE(1, 0);", "CREATE VIEW v AS SELECT COALESCE(1, 0);", catalog.SDLMigrationOptions{})
	require.NoError(t, err)
	require.NotNil(t, plan)
}

// TestLoadSDLFamilies lays out column families as CockroachDB v25.2.3 does
// (SHOW CREATE TABLE of each): the families columns name come first, the
// columns no family names join the first, and an unnamed family is named for
// its columns, the hidden rowid among them.
func TestLoadSDLFamilies(t *testing.T) {
	for sdl, want := range map[string]string{
		"CREATE TABLE t (id INT8 PRIMARY KEY, a INT8, b INT8, FAMILY f1 (a))":                                        "f1(a,id,b)",
		"CREATE TABLE t (id INT8 PRIMARY KEY, a INT8 FAMILY f1, b INT8 CREATE FAMILY f2, c INT8 FAMILY f2)":          "f1(a,id) f2(b,c)",
		"CREATE TABLE t (id INT8 PRIMARY KEY, FAMILY f1 (id), a INT8 CREATE FAMILY f2)":                              "f2(a) f1(id)",
		"CREATE TABLE t (FAMILY (b), a INT8, b INT8, FAMILY (a))":                                                    "fam_0_b_rowid(b) fam_1_a(a)",
		"CREATE TABLE t (id INT8 PRIMARY KEY, a INT8, FAMILY \"primary\" (id, a))":                                   "",
		"CREATE TABLE t (id INT8 PRIMARY KEY, a INT8); ALTER TABLE t ADD COLUMN b INT8 CREATE FAMILY f2":             "primary(id,a) f2(b)",
		"CREATE TABLE t (id INT8 PRIMARY KEY, a INT8, FAMILY f (id), FAMILY g (a)); ALTER TABLE t ADD COLUMN b INT8": "f(id,b) g(a)",
	} {
		meta, err := catalog.LoadSDL(sdl)
		require.NoError(t, err, sdl)
		var got []string
		for _, family := range meta.Schemas[0].Tables[0].ColumnFamilies {
			got = append(got, family.Name+"("+strings.Join(family.Columns, ",")+")")
		}
		require.Equal(t, want, strings.Join(got, " "), sdl)
	}
}

// TestLoadSDLIdentity gives an identity column the sequence CREATE TABLE
// makes for it on v25.2.3: <table>_<column>_seq, numbered past a relation
// that holds the name, of the column's type, with the options it does not
// state derived.
func TestLoadSDLIdentity(t *testing.T) {
	meta, err := catalog.LoadSDL(`CREATE SEQUENCE t_a_seq;
CREATE TABLE t_b_seq (x INT8 PRIMARY KEY);
CREATE TABLE t (a INT4 GENERATED ALWAYS AS IDENTITY, b INT2 GENERATED BY DEFAULT AS IDENTITY (INCREMENT BY -2))`)
	require.NoError(t, err)
	columns := meta.Schemas[0].Tables[1].Columns
	require.Equal(t, metadata.ColumnMetadata_ALWAYS, columns[0].IdentityGeneration)
	require.Equal(t, metadata.ColumnMetadata_BY_DEFAULT, columns[1].IdentityGeneration)
	require.False(t, columns[0].Nullable)
	var got []string
	for _, s := range meta.Schemas[0].Sequences {
		got = append(got, strings.Join([]string{s.Name, s.DataType, s.Start, s.Increment, s.MinValue, s.MaxValue, s.OwnerTable + "." + s.OwnerColumn}, " "))
	}
	require.Equal(t, []string{
		"t_a_seq INT8 1 1 1 9223372036854775807 .",
		"t_a_seq1 INT4 1 1 1 2147483647 t.a",
		"t_b_seq1 INT2 -1 -2 -32768 -1 t.b",
	}, got)
}

// TestLoadSDLRenamesSequenceInItsSchema keeps a sequence an unqualified
// ALTER SEQUENCE ... RENAME TO names in its schema, and the defaults that call
// it follow it.
func TestLoadSDLRenamesSequenceInItsSchema(t *testing.T) {
	meta, err := catalog.LoadSDL(`CREATE SCHEMA app; CREATE TABLE app.t (id INT8 GENERATED BY DEFAULT AS IDENTITY);
ALTER TABLE app.t ADD COLUMN n INT8 DEFAULT nextval('app.t_id_seq');
ALTER SEQUENCE app.t_id_seq RENAME TO numbers`)
	require.NoError(t, err)
	for _, schema := range meta.Schemas {
		if schema.Name == "app" {
			require.Equal(t, "numbers", schema.Sequences[0].Name)
			require.Contains(t, schema.Tables[0].Columns[1].Default, "numbers")
		}
	}
}

// TestSDLRoutineSequenceNames compares a routine body's sequence as v25.2.3
// stores it: nextval('s') in a SQL or PL/pgSQL body reads back as
// nextval('public.s'::REGCLASS).
func TestSDLRoutineSequenceNames(t *testing.T) {
	for name, pair := range map[string][2]string{
		"sql": {
			"CREATE SEQUENCE public.s; CREATE FUNCTION public.f() RETURNS INT8 LANGUAGE SQL AS $$ SELECT nextval('public.s'::REGCLASS); SELECT currval('public.s'::REGCLASS) $$;",
			"CREATE SEQUENCE s; CREATE FUNCTION f() RETURNS INT8 LANGUAGE SQL AS $$ SELECT nextval('s'); SELECT currval('db.public.s') $$;",
		},
		"plpgsql": {
			"CREATE SEQUENCE public.s; CREATE FUNCTION public.f() RETURNS INT8 LANGUAGE plpgsql AS $$ BEGIN RETURN nextval('public.s'::REGCLASS); END $$;",
			"CREATE SEQUENCE s; CREATE FUNCTION f() RETURNS INT8 LANGUAGE plpgsql AS $$ BEGIN RETURN nextval('s'); END $$;",
		},
	} {
		t.Run(name, func(t *testing.T) {
			plan, err := catalog.BuildSDLMigrationPlan(pair[0], pair[1], catalog.SDLMigrationOptions{})
			require.NoError(t, err)
			require.Nil(t, plan, "%v", plan.SQL())
		})
	}
	// A user's function of the same name takes its argument as written.
	plan, err := catalog.BuildSDLMigrationPlan(
		"CREATE SCHEMA app; CREATE FUNCTION app.nextval(v STRING) RETURNS STRING LANGUAGE SQL AS $$ SELECT v $$; CREATE FUNCTION public.f() RETURNS STRING LANGUAGE SQL AS $$ SELECT app.nextval('s') $$;",
		"CREATE SCHEMA app; CREATE FUNCTION app.nextval(v STRING) RETURNS STRING LANGUAGE SQL AS $$ SELECT v $$; CREATE FUNCTION public.f() RETURNS STRING LANGUAGE SQL AS $$ SELECT app.nextval('public.s') $$;",
		catalog.SDLMigrationOptions{})
	require.NoError(t, err)
	require.NotNil(t, plan)
	plan, err = catalog.BuildSDLMigrationPlan(
		"CREATE SEQUENCE public.s; CREATE SEQUENCE public.t; CREATE FUNCTION public.f() RETURNS INT8 LANGUAGE SQL AS $$ SELECT nextval('public.s'::REGCLASS) $$;",
		"CREATE SEQUENCE public.s; CREATE SEQUENCE public.t; CREATE FUNCTION public.f() RETURNS INT8 LANGUAGE SQL AS $$ SELECT nextval('t') $$;",
		catalog.SDLMigrationOptions{})
	require.NoError(t, err)
	require.NotNil(t, plan)
	// v25.2.3 stores setval('s', 5) without its value, a server bug that
	// breaks the routine; the comparison keeps the value so the loss shows.
	plan, err = catalog.BuildSDLMigrationPlan(
		"CREATE SEQUENCE public.s; CREATE FUNCTION public.f() RETURNS INT8 LANGUAGE SQL AS $$ SELECT setval('public.s'::REGCLASS) $$;",
		"CREATE SEQUENCE s; CREATE FUNCTION f() RETURNS INT8 LANGUAGE SQL AS $$ SELECT setval('s', 5) $$;",
		catalog.SDLMigrationOptions{})
	require.NoError(t, err)
	require.NotNil(t, plan)
}

// TestSDLComputedAnnotations keeps an annotation that picks another overload
// and drops one CockroachDB writes on a literal's own type.
func TestSDLComputedAnnotations(t *testing.T) {
	plan, err := catalog.BuildSDLMigrationPlan(
		"CREATE TABLE t (id INT8 PRIMARY KEY, a INT8 AS (length('é':::BYTES)) STORED);",
		"CREATE TABLE t (id INT8 PRIMARY KEY, a INT8 AS (length('é':::STRING)) STORED);",
		catalog.SDLMigrationOptions{})
	require.Error(t, err, "%v", plan)
	plan, err = catalog.BuildSDLMigrationPlan(
		"CREATE TABLE t (id INT8 PRIMARY KEY, p DECIMAL, a DECIMAL AS (p * 100:::DECIMAL) STORED);",
		"CREATE TABLE t (id INT8 PRIMARY KEY, p DECIMAL, a DECIMAL AS (p * 100) STORED);",
		catalog.SDLMigrationOptions{})
	require.NoError(t, err)
	require.Nil(t, plan)
	_, err = catalog.BuildSDLMigrationPlan(
		"CREATE TABLE t (id INT8 PRIMARY KEY, a DECIMAL AS ((9007199254740993:::FLOAT8)::DECIMAL) STORED);",
		"CREATE TABLE t (id INT8 PRIMARY KEY, a DECIMAL AS ((9007199254740993:::DECIMAL)::DECIMAL) STORED);",
		catalog.SDLMigrationOptions{})
	require.Error(t, err)
}

func TestSDLComputedAnnotationOverloads(t *testing.T) {
	_, err := catalog.BuildSDLMigrationPlan(
		"CREATE TABLE t (id INT8 PRIMARY KEY, a STRING AS (pg_typeof(1:::INT8)::STRING) STORED);",
		"CREATE TABLE t (id INT8 PRIMARY KEY, a STRING AS (pg_typeof(1:::DECIMAL)::STRING) STORED);",
		catalog.SDLMigrationOptions{})
	require.Error(t, err)
}

func TestSDLComputedAnnotationContext(t *testing.T) {
	_, err := catalog.BuildSDLMigrationPlan(
		"CREATE TABLE t (id INT8 PRIMARY KEY, x INT8, a STRING AS (pg_typeof(x + 1:::DECIMAL)::STRING) STORED);",
		"CREATE TABLE t (id INT8 PRIMARY KEY, x INT8, a STRING AS (pg_typeof(x + 1)::STRING) STORED);",
		catalog.SDLMigrationOptions{})
	require.Error(t, err)
	plan, err := catalog.BuildSDLMigrationPlan(
		"CREATE TABLE t (id INT8 PRIMARY KEY, p DECIMAL, a DECIMAL AS (p * 100:::DECIMAL) STORED);",
		"CREATE TABLE t (id INT8 PRIMARY KEY, p DECIMAL, a DECIMAL AS (p * 100) STORED);",
		catalog.SDLMigrationOptions{})
	require.NoError(t, err)
	require.Nil(t, plan)
}

// TestLoadSDLForms loads the forms the fidelity suites' dumps do not write.
func TestLoadSDLForms(t *testing.T) {
	load := func(t *testing.T, sdl string) *metadata.SchemaMetadata {
		t.Helper()
		meta, err := catalog.LoadSDL(sdl)
		require.NoError(t, err)
		return meta.Schemas[0]
	}

	t.Run("extension", func(t *testing.T) {
		meta, err := catalog.LoadSDL("CREATE EXTENSION pg_trgm")
		require.NoError(t, err)
		require.Equal(t, "pg_trgm", meta.Extensions[0].Name)
	})
	t.Run("comments", func(t *testing.T) {
		s := load(t, `CREATE TYPE pair AS (x INT8, y INT8); COMMENT ON TYPE pair IS 'two';
CREATE TABLE t (id INT8 PRIMARY KEY); COMMENT ON TABLE t IS 'a'; COMMENT ON TABLE t IS NULL;
CREATE MATERIALIZED VIEW mv AS SELECT id FROM t; CREATE INDEX i ON mv (id); COMMENT ON INDEX mv@i IS 'key'`)
		require.Equal(t, "two", s.CompositeTypes[0].Comment)
		require.Empty(t, s.Tables[0].Comment)
		require.Equal(t, "key", s.MaterializedViews[0].Indexes[0].Comment)
	})
	t.Run("sequence type and owner", func(t *testing.T) {
		s := load(t, `CREATE TABLE t (id INT8 PRIMARY KEY);
CREATE SEQUENCE up AS INT4 OWNED BY t.id; ALTER SEQUENCE up AS INT8 OWNED BY NONE;
CREATE SEQUENCE down AS INT2 INCREMENT BY -1; ALTER SEQUENCE down AS INT4`)
		up, down := s.Sequences[0], s.Sequences[1]
		require.Equal(t, []string{"INT8", "1", "9223372036854775807", ""}, []string{up.DataType, up.MinValue, up.MaxValue, up.OwnerTable})
		require.Equal(t, []string{"INT4", "-2147483648", "-1"}, []string{down.DataType, down.MinValue, down.MaxValue})
	})
	t.Run("columns", func(t *testing.T) {
		s := load(t, `CREATE TABLE t (id SERIAL PRIMARY KEY); CREATE SEQUENCE sq OWNED BY t.id;
ALTER TABLE t ADD COLUMN n INT4 NOT NULL GENERATED ALWAYS AS IDENTITY`)
		require.Equal(t, "unique_rowid()", s.Tables[0].Columns[0].Default)
		// ALTER TABLE gives the sequence INT8 whatever the column's type.
		require.Equal(t, "INT8", s.Sequences[1].DataType)
	})
	t.Run("identity takes over an owned sequence", func(t *testing.T) {
		s := load(t, `CREATE SEQUENCE sq OWNED BY t.n; CREATE TABLE t (n INT8 GENERATED ALWAYS AS IDENTITY)`)
		require.Empty(t, s.Sequences[0].OwnerTable)
		require.Equal(t, "t", s.Sequences[1].OwnerTable)
	})
	t.Run("hash-sharded index", func(t *testing.T) {
		s := load(t, "CREATE TABLE t (id INT8 PRIMARY KEY, a INT8); CREATE INDEX i ON t (a) USING HASH")
		require.Equal(t, []string{"USING HASH"}, s.Tables[0].Indexes[1].Clauses)
		require.Equal(t, []string{"bucket_count=16"}, s.Tables[0].Indexes[1].Options)
	})
	t.Run("view columns", func(t *testing.T) {
		s := load(t, `CREATE TABLE t (a INT8 PRIMARY KEY, b INT8);
CREATE VIEW star AS SELECT * FROM t;
CREATE VIEW arms AS SELECT a AS x FROM t UNION SELECT b FROM t;
CREATE MATERIALIZED VIEW mv (c, rowid) AS SELECT b FROM t`)
		columns := func(list []*metadata.ColumnMetadata) (names []string) {
			for _, c := range list {
				names = append(names, c.Name)
			}
			return names
		}
		require.Equal(t, []string{"a", "b"}, columns(s.Views[0].Columns))
		require.Equal(t, []string{"x"}, columns(s.Views[1].Columns))
		// The hidden rowid is not a column of the view.
		require.Equal(t, []string{"c"}, columns(s.MaterializedViews[0].Columns))
	})
}

// TestLoadSDLIdentityBounds refuses the identity sequences CockroachDB does.
func TestLoadSDLIdentityBounds(t *testing.T) {
	for options, want := range map[string]string{
		"INCREMENT 0":           "INCREMENT must not be zero",
		"CACHE 0":               "CACHE (0) must be greater than zero",
		"MAXVALUE 40000":        "MAXVALUE (40000) must be less than (32767) for type INT2",
		"MINVALUE -40000":       "MINVALUE (-40000) must be greater than (-32768) for type INT2",
		"MINVALUE 9 MAXVALUE 5": "MINVALUE (9) must be less than MAXVALUE (5)",
		"START 9 MAXVALUE 5":    "START value (9) cannot be greater than MAXVALUE (5)",
		"START 1 MINVALUE 5":    "START value (1) cannot be less than MINVALUE (5)",
		"START 5 MINVALUE 5":    "",
	} {
		_, err := catalog.LoadSDL("CREATE TABLE t (n INT2 GENERATED ALWAYS AS IDENTITY (" + options + "))")
		if want == "" {
			require.NoError(t, err, options)
		} else {
			require.ErrorContains(t, err, want, options)
		}
	}
}

// TestSDLDefaultOfUserType finds no change between a literal and the same
// literal annotated with its column's own enum, as CockroachDB stores it.
func TestSDLDefaultOfUserType(t *testing.T) {
	plan, err := catalog.BuildSDLMigrationPlan(
		"CREATE TYPE public.mood AS ENUM ('a'); CREATE TABLE t (id INT8 PRIMARY KEY, m public.mood DEFAULT 'a':::public.mood);",
		"CREATE TYPE public.mood AS ENUM ('a'); CREATE TABLE t (id INT8 PRIMARY KEY, m public.mood DEFAULT 'a');",
		catalog.SDLMigrationOptions{})
	require.NoError(t, err)
	require.Nil(t, plan)
}
