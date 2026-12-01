package catalog

import (
	"fmt"
	"strings"
	"testing"
)

func TestInheritanceMigration(t *testing.T) {
	const base = `
CREATE TABLE parent (id int NOT NULL, name text DEFAULT 'x', CONSTRAINT parent_id CHECK (id > 0));
CREATE TABLE child (extra int) INHERITS (parent);
`
	tests := []struct {
		name      string
		from, to  string
		want      []string
		forbidden []string
	}{
		{
			name: "new child declares only its own columns and checks",
			from: `CREATE TABLE parent (id int NOT NULL, name text DEFAULT 'x', CONSTRAINT parent_id CHECK (id > 0));`,
			to:   base,
			want: []string{"CREATE TABLE \"public\".\"child\" (\n    \"extra\" integer\n) INHERITS (\"public\".\"parent\")"},
		},
		{
			name: "new child restates what it changed on an inherited column",
			from: `CREATE TABLE parent (id int, name text DEFAULT 'x');`,
			to: `CREATE TABLE parent (id int, name text DEFAULT 'x');
CREATE TABLE child () INHERITS (parent);
ALTER TABLE child ALTER COLUMN name DROP DEFAULT;
ALTER TABLE child ALTER COLUMN id SET DEFAULT 5;
ALTER TABLE child ALTER COLUMN id SET NOT NULL;`,
			want: []string{
				`ALTER TABLE ONLY "public"."child" ALTER COLUMN id SET DEFAULT 5`,
				`ALTER TABLE ONLY "public"."child" ALTER COLUMN id SET NOT NULL`,
				`ALTER TABLE ONLY "public"."child" ALTER COLUMN name DROP DEFAULT`,
			},
		},
		{
			name:      "a parent's new column and check reach the child through the parent",
			from:      base,
			to:        base + "ALTER TABLE parent ADD COLUMN created date;\nALTER TABLE parent ADD CONSTRAINT parent_name CHECK (name <> '') NOT VALID;",
			want:      []string{"ALTER TABLE public.parent ADD COLUMN created date", "ALTER TABLE public.parent ADD CONSTRAINT parent_name"},
			forbidden: []string{"public.child ADD", "public.child DROP"},
		},
		{
			name:      "a parent's dropped column and check leave the child through the parent",
			from:      base + "ALTER TABLE parent ADD COLUMN created date;",
			to:        "CREATE TABLE parent (id int NOT NULL, name text DEFAULT 'x');\nCREATE TABLE child (extra int) INHERITS (parent);",
			want:      []string{"ALTER TABLE public.parent DROP COLUMN created", "DROP CONSTRAINT parent_id"},
			forbidden: []string{"public.child DROP", `"public"."child" DROP`},
		},
		{
			name:      "a parent's retyped column reaches the child through the parent",
			from:      base,
			to:        strings.Replace(base, "name text", "name varchar(20)", 1),
			want:      []string{"ALTER TABLE public.parent ALTER COLUMN name TYPE character varying(20)"},
			forbidden: []string{"public.child ALTER COLUMN name TYPE"},
		},
		{
			name: "a child keeps its default for a column its parent adds",
			from: base,
			to:   base + "ALTER TABLE parent ADD COLUMN rank int DEFAULT 1;\nALTER TABLE child ALTER COLUMN rank SET DEFAULT 2;",
			want: []string{"ALTER TABLE public.parent ADD COLUMN rank integer DEFAULT 1", `ALTER TABLE ONLY "public"."child" ALTER COLUMN rank SET DEFAULT 2`},
		},
		{
			name: "a child that leaves a parent drops the column that parent gave it",
			from: "CREATE TABLE p (id int); CREATE TABLE q (x int); CREATE TABLE c () INHERITS (p, q);",
			to:   "CREATE TABLE p (id int); CREATE TABLE q (x int); CREATE TABLE c () INHERITS (p);",
			want: []string{`NO INHERIT "public"."q"`, "ALTER TABLE public.c DROP COLUMN x"},
		},
		{
			name:      "a validated domain CHECK is validated in place",
			from:      "CREATE DOMAIN d AS int; ALTER DOMAIN d ADD CONSTRAINT d_pos CHECK (VALUE > 0) NOT VALID;",
			to:        "CREATE DOMAIN d AS int CONSTRAINT d_pos CHECK (VALUE > 0);",
			want:      []string{`ALTER DOMAIN "public"."d" VALIDATE CONSTRAINT "d_pos"`},
			forbidden: []string{"DROP CONSTRAINT"},
		},
		{
			name:      "a parent's retyped column keeps the child's default",
			from:      "CREATE TABLE p (x integer DEFAULT 1); CREATE TABLE c () INHERITS (p); ALTER TABLE ONLY c ALTER COLUMN x SET DEFAULT 2;",
			to:        "CREATE TABLE p (x bigint DEFAULT 1); CREATE TABLE c () INHERITS (p); ALTER TABLE ONLY c ALTER COLUMN x SET DEFAULT 2;",
			want:      []string{"ALTER TABLE ONLY public.p ALTER COLUMN x DROP DEFAULT", "ALTER TABLE public.p ALTER COLUMN x TYPE bigint", "ALTER TABLE public.c ALTER COLUMN x SET DEFAULT 2"},
			forbidden: []string{"ALTER TABLE public.p ALTER COLUMN x DROP DEFAULT", "ALTER TABLE public.c ALTER COLUMN x TYPE"},
		},
		{
			name: "a child that changes the parent giving it a column retypes the column itself",
			from: "CREATE TABLE p (id int); CREATE TABLE q (x int); CREATE TABLE r (x bigint); CREATE TABLE c () INHERITS (p, q);",
			to:   "CREATE TABLE p (id int); CREATE TABLE q (x int); CREATE TABLE r (x bigint); CREATE TABLE c () INHERITS (p, r);",
			want: []string{"ALTER TABLE public.c ALTER COLUMN x TYPE bigint"},
		},
		{
			name: "a new child declares a column its parents give different defaults",
			from: "CREATE TABLE p (x int DEFAULT 1); CREATE TABLE q (x int DEFAULT 2);",
			to:   "CREATE TABLE p (x int DEFAULT 1); CREATE TABLE q (x int DEFAULT 1); CREATE TABLE c () INHERITS (p, q); ALTER TABLE ONLY q ALTER COLUMN x SET DEFAULT 2;",
			want: []string{"CREATE TABLE \"public\".\"c\" (\n    \"x\" integer DEFAULT 1\n) INHERITS"},
		},
		{
			name: "a new child validates the CHECK its new parent adds NOT VALID",
			from: "",
			to:   "CREATE TABLE p (x int); CREATE TABLE c () INHERITS (p); ALTER TABLE p ADD CONSTRAINT positive CHECK (x > 0) NOT VALID; ALTER TABLE ONLY c VALIDATE CONSTRAINT positive;",
			want: []string{"ALTER TABLE public.p ADD CONSTRAINT positive CHECK ((x > 0)) NOT VALID;\nALTER TABLE public.c VALIDATE CONSTRAINT positive"},
		},
		{
			name: "a new child keeps its own generation expression",
			from: "CREATE TABLE p (x int, y int GENERATED ALWAYS AS (x * 2) STORED);",
			to:   "CREATE TABLE p (x int, y int GENERATED ALWAYS AS (x * 2) STORED); CREATE TABLE c () INHERITS (p); ALTER TABLE ONLY c ALTER COLUMN y SET EXPRESSION AS (x * 3);",
			want: []string{`ALTER TABLE ONLY "public"."c" ALTER COLUMN y SET EXPRESSION AS ((x * 3))`},
		},
		{
			name: "a child restates a default its parents' additions give differently",
			from: "CREATE TABLE z (id int); CREATE TABLE a (id int); CREATE TABLE c () INHERITS (z, a);",
			to:   "CREATE TABLE z (id int); CREATE TABLE a (id int); CREATE TABLE c () INHERITS (z, a); ALTER TABLE z ADD COLUMN x int DEFAULT 1; ALTER TABLE a ADD COLUMN x int DEFAULT 2;",
			want: []string{`ALTER TABLE ONLY "public"."c" ALTER COLUMN x SET DEFAULT 1`},
		},
		{
			name: "a parent's default changes only the parent",
			from: base,
			to:   base + "ALTER TABLE ONLY parent ALTER COLUMN name SET DEFAULT 'y';",
			want: []string{"ALTER TABLE ONLY public.parent ALTER COLUMN name SET DEFAULT 'y'::text"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			from, err := LoadSQL(tc.from)
			if err != nil {
				t.Fatal(err)
			}
			to, err := LoadSQL(tc.to)
			if err != nil {
				t.Fatal(err)
			}
			sql := GenerateMigration(from, to, Diff(from, to)).SQL()
			for _, want := range tc.want {
				if !strings.Contains(sql, want) {
					t.Errorf("migration lacks %q:\n%s", want, sql)
				}
			}
			for _, forbidden := range tc.forbidden {
				if strings.Contains(sql, forbidden) {
					t.Errorf("migration holds %q:\n%s", forbidden, sql)
				}
			}
		})
	}
}

func TestInheritedCheckConstraints(t *testing.T) {
	c, err := LoadSQL(`
CREATE TABLE parent (id int, CONSTRAINT positive CHECK (id > 0), CONSTRAINT own CHECK (id < 9) NO INHERIT);
CREATE TABLE other (id int, CONSTRAINT positive CHECK (id > 0));
CREATE TABLE child (id int, CONSTRAINT positive CHECK (id > 0)) INHERITS (parent, other);
CREATE TABLE grandchild () INHERITS (child);
ALTER TABLE parent ADD CONSTRAINT later CHECK (id <> 5) NOT VALID;
`)
	if err != nil {
		t.Fatal(err)
	}
	type state struct {
		local     bool
		inhCount  int16
		validated bool
	}
	checks := func(table string) map[string]state {
		got := map[string]state{}
		for _, con := range c.ConstraintsOf(c.GetRelation("public", table).OID) {
			if con.Type == ConstraintCheck {
				got[con.Name] = state{con.ConIsLocal, con.ConInhCount, con.Validated}
			}
		}
		return got
	}
	want := map[string]map[string]state{
		"child":      {"positive": {true, 2, true}, "later": {false, 1, false}},
		"grandchild": {"positive": {false, 1, true}, "later": {false, 1, false}},
	}
	for table, w := range want {
		got := checks(table)
		if len(got) != len(w) {
			t.Errorf("%s checks = %v, want %v", table, got, w)
			continue
		}
		for name, s := range w {
			if got[name] != s {
				t.Errorf("%s.%s = %+v, want %+v", table, name, got[name], s)
			}
		}
	}

	results, err := c.Exec("ALTER TABLE child NO INHERIT other; ALTER TABLE child NO INHERIT parent;", nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range results {
		if r.Error != nil {
			t.Fatal(r.Error)
		}
	}
	if got := checks("child"); got["positive"] != (state{true, 0, true}) || got["later"] != (state{true, 0, false}) {
		t.Errorf("after NO INHERIT, child checks = %v", got)
	}
}

func TestDomainBaseTypeModifiers(t *testing.T) {
	c, err := LoadSQL("CREATE DOMAIN code AS varchar(10); CREATE DOMAIN money2 AS numeric(10,2);")
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"code": "character varying(10)", "money2": "numeric(10,2)"} {
		var got string
		for oid, d := range c.domainTypes {
			if c.typeByOID[oid].TypeName == name {
				got = c.FormatType(d.BaseTypeOID, d.BaseTypMod)
			}
		}
		if got != want {
			t.Errorf("domain %s base type = %q, want %q", name, got, want)
		}
	}
}

func TestInheritanceMergeConflicts(t *testing.T) {
	for _, tc := range []struct{ name, sql string }{
		{"a child column of another type", "CREATE TABLE p (id int); CREATE TABLE c (x text) INHERITS (p); ALTER TABLE p ADD COLUMN x integer;"},
		{"a child CHECK of another expression", "CREATE TABLE p (id int, CONSTRAINT positive CHECK (id > 0)); CREATE TABLE c (id int, CONSTRAINT positive CHECK (id > 10)) INHERITS (p);"},
		{"a child column of another collation", "CREATE TABLE p (id int); CREATE TABLE c (x text COLLATE \"C\") INHERITS (p); ALTER TABLE p ADD COLUMN x text COLLATE \"POSIX\";"},
		{"a child column of a same-named collation of another schema", "CREATE SCHEMA a; CREATE SCHEMA b; CREATE COLLATION a.c FROM \"C\"; CREATE COLLATION b.c FROM \"POSIX\"; CREATE TABLE p (id int); CREATE TABLE c (x text COLLATE a.c) INHERITS (p); ALTER TABLE p ADD COLUMN x text COLLATE b.c;"},
		{"a child's NOT VALID CHECK", "CREATE TABLE p (x int); CREATE TABLE c () INHERITS (p); ALTER TABLE c ADD CONSTRAINT positive CHECK (x > 0) NOT VALID; ALTER TABLE p ADD CONSTRAINT positive CHECK (x > 0);"},
		{"a local NO INHERIT CHECK over an inherited one", "CREATE TABLE p (x int CONSTRAINT positive CHECK (x > 0)); CREATE TABLE c () INHERITS (p); ALTER TABLE c ADD CONSTRAINT positive CHECK (x > 0) NO INHERIT;"},
		{"a child's NO INHERIT CHECK", "CREATE TABLE p (x int); CREATE TABLE c (CONSTRAINT positive CHECK (x > 0) NO INHERIT) INHERITS (p); ALTER TABLE p ADD CONSTRAINT positive CHECK (x > 0);"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := LoadSQL(tc.sql); err == nil {
				t.Errorf("LoadSQL accepted %s", tc.sql)
			}
		})
	}
	if _, err := LoadSQL("CREATE TABLE p (id int); CREATE TABLE c (x varchar(10), CONSTRAINT positive CHECK (id > 0)) INHERITS (p); ALTER TABLE p ADD COLUMN x varchar(10); ALTER TABLE p ADD CONSTRAINT positive CHECK (id > 0);"); err != nil {
		t.Errorf("merging matching definitions: %v", err)
	}
}

func TestInheritedColumnDropsAndDiamonds(t *testing.T) {
	from, err := LoadSQL("CREATE TABLE p (id int, x int); CREATE TABLE c (x int) INHERITS (p);")
	if err != nil {
		t.Fatal(err)
	}
	to, err := LoadSQL("CREATE TABLE p (id int); CREATE TABLE c () INHERITS (p);")
	if err != nil {
		t.Fatal(err)
	}
	if sql := GenerateMigration(from, to, Diff(from, to)).SQL(); !strings.Contains(sql, "ALTER TABLE public.c DROP COLUMN IF EXISTS x") {
		t.Errorf("migration keeps the child's own x:\n%s", sql)
	}

	// Each level inherits from both tables of the level above: SET NOT NULL
	// reaches each table by many paths and must run on it once.
	var b strings.Builder
	b.WriteString("CREATE TABLE a0 (x int); CREATE TABLE b0 (x int);\n")
	for i := 1; i <= 40; i++ {
		fmt.Fprintf(&b, "CREATE TABLE a%d () INHERITS (a%d, b%d); CREATE TABLE b%d () INHERITS (a%d, b%d);\n", i, i-1, i-1, i, i-1, i-1)
	}
	diamond := b.String()
	c, err := LoadSQL(diamond + "ALTER TABLE a0 ALTER COLUMN x SET NOT NULL;")
	if err != nil {
		t.Fatal(err)
	}
	if rel := c.GetRelation("public", "b40"); !rel.Columns[0].NotNull {
		t.Error("b40.x is not NOT NULL")
	}
	if _, err := LoadSQL(diamond + "ALTER TABLE a0 ADD CONSTRAINT own CHECK (x > 0) NO INHERIT;"); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadSQL(diamond + "ALTER TABLE a0 DROP CONSTRAINT IF EXISTS missing;"); err != nil {
		t.Fatal(err)
	}
	c, err = LoadSQL(diamond + "ALTER TABLE a0 ADD CHECK (x > 0);")
	if err != nil {
		t.Fatal(err)
	}
	if checks := c.ConstraintsOf(c.GetRelation("public", "b40").OID); len(checks) != 1 || checks[0].Name != "a0_x_check" {
		t.Errorf("b40 checks = %+v, want a0's a0_x_check alone", checks)
	}
	c, err = LoadSQL(strings.ReplaceAll(diamond, "(x int)", "(w int)") + "ALTER TABLE a0 ADD COLUMN x int CHECK (x > 0);")
	if err != nil {
		t.Fatal(err)
	}
	if checks := c.ConstraintsOf(c.GetRelation("public", "b40").OID); len(checks) != 1 || checks[0].Name != "a0_x_check" || checks[0].ConIsLocal {
		t.Errorf("b40 checks = %+v, want a0's a0_x_check alone, inherited", checks)
	}
	// Adding a column at the top reaches every table by many paths too.
	from, err = LoadSQL(diamond)
	if err != nil {
		t.Fatal(err)
	}
	to, err = LoadSQL(diamond + "ALTER TABLE a0 ADD COLUMN y int DEFAULT 1;")
	if err != nil {
		t.Fatal(err)
	}
	if sql := GenerateMigration(from, to, Diff(from, to)).SQL(); sql != "ALTER TABLE public.a0 ADD COLUMN y integer DEFAULT 1" {
		t.Errorf("diamond migration:\n%s", sql)
	}
}

func TestDomainDefaultDependencies(t *testing.T) {
	if _, err := LoadSQL("CREATE SEQUENCE s; CREATE DOMAIN d AS bigint DEFAULT nextval('s'); ALTER DOMAIN d DROP DEFAULT; DROP SEQUENCE s;"); err != nil {
		t.Errorf("dropping the sequence a dropped default named: %v", err)
	}
	if _, err := LoadSQL("CREATE SEQUENCE s; CREATE DOMAIN d AS bigint DEFAULT nextval('s'); DROP SEQUENCE s;"); err == nil {
		t.Error("dropped the sequence a domain default draws from")
	}
	if _, err := LoadSQL(`CREATE COLLATION c FROM "C"; CREATE DOMAIN d AS text DEFAULT ('x'::text COLLATE c); ALTER DOMAIN d DROP DEFAULT; DROP COLLATION c;`); err != nil {
		t.Errorf("dropping the collation a dropped default named: %v", err)
	}
	c, err := LoadSQL("CREATE SEQUENCE s; CREATE DOMAIN d AS bigint DEFAULT nextval('s');")
	if err != nil {
		t.Fatal(err)
	}
	results, err := c.Exec("ALTER DOMAIN d SET DEFAULT missing_function(); DROP SEQUENCE s;", &ExecOptions{ContinueOnError: true})
	if err != nil {
		t.Fatal(err)
	}
	if results[0].Error == nil || results[1].Error == nil {
		t.Errorf("a failed SET DEFAULT let the sequence its default draws from go: %v, %v", results[0].Error, results[1].Error)
	}
}

func TestInheritedColumnCheckAndGeneration(t *testing.T) {
	c, err := LoadSQL(`CREATE TABLE p (id int); CREATE TABLE c (x int) INHERITS (p); CREATE TABLE g () INHERITS (c);
ALTER TABLE p ADD COLUMN x int CONSTRAINT x_pos CHECK (x > 0);`)
	if err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"c", "g"} {
		if con := c.checkConstraintNamed(c.GetRelation("public", table), "x_pos"); con == nil || con.ConIsLocal {
			t.Errorf("%s.x_pos = %+v, want an inherited CHECK", table, con)
		}
	}

	c, err = LoadSQL("CREATE TABLE p (x int, y int GENERATED ALWAYS AS (x * 2) STORED); CREATE TABLE c () INHERITS (p);")
	if err != nil {
		t.Fatal(err)
	}
	if y := c.GetRelation("public", "c").Columns[1]; y.Generated != 's' || y.GenerationExpr == "" {
		t.Errorf("c.y = %+v, want a stored generated column", y)
	}
}

func TestMergedColumnTakesNotNull(t *testing.T) {
	for _, v := range []Version{PG17, PG18} {
		c, err := LoadSQLWithVersion("CREATE TABLE p (id int); CREATE TABLE c (x int) INHERITS (p); CREATE TABLE g () INHERITS (c); ALTER TABLE p ADD COLUMN x int NOT NULL;", v)
		if err != nil {
			t.Fatal(err)
		}
		for _, table := range []string{"c", "g"} {
			rel := c.GetRelation("public", table)
			if !rel.Columns[rel.colByName["x"]].NotNull {
				t.Errorf("version %v: %s.x is nullable", v, table)
			}
		}
	}
}

func TestInheritedColumnMigrationEdges(t *testing.T) {
	migrate := func(t *testing.T, v Version, fromSQL, toSQL string) string {
		t.Helper()
		from, err := LoadSQLWithVersion(fromSQL, v)
		if err != nil {
			t.Fatal(err)
		}
		to, err := LoadSQLWithVersion(toSQL, v)
		if err != nil {
			t.Fatal(err)
		}
		return GenerateMigration(from, to, Diff(from, to)).SQL()
	}
	t.Run("a parent's retype drops the child's default first", func(t *testing.T) {
		sql := migrate(t, PG17, "CREATE TABLE p (x text DEFAULT '1'); CREATE TABLE c () INHERITS (p);",
			"CREATE TABLE p (x integer DEFAULT 1); CREATE TABLE c () INHERITS (p);")
		drop := strings.Index(sql, "ALTER TABLE ONLY public.c ALTER COLUMN x DROP DEFAULT")
		retype := strings.Index(sql, "ALTER TABLE public.p ALTER COLUMN x TYPE integer")
		set := strings.Index(sql, "ALTER TABLE public.c ALTER COLUMN x SET DEFAULT 1")
		if drop < 0 || retype < drop || set < retype {
			t.Errorf("migration:\n%s", sql)
		}
	})
}

func TestDroppingOnlyAParentCheckLeavesChildrenTheirOwn(t *testing.T) {
	c, err := LoadSQL("CREATE TABLE p (x int CONSTRAINT positive CHECK (x > 0)); CREATE TABLE c () INHERITS (p); ALTER TABLE ONLY p DROP CONSTRAINT positive;")
	if err != nil {
		t.Fatal(err)
	}
	if con := c.checkConstraintNamed(c.GetRelation("public", "c"), "positive"); con == nil || !con.ConIsLocal || con.ConInhCount != 0 {
		t.Errorf("c.positive = %+v, want the child's own", con)
	}
}
