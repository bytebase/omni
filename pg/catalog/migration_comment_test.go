package catalog

import (
	"strings"
	"testing"
)

func TestMigrationComment(t *testing.T) {
	t.Run("COMMENT ON TABLE for added comment", func(t *testing.T) {
		fromSQL := `CREATE TABLE t (id int);`
		toSQL := `
			CREATE TABLE t (id int);
			COMMENT ON TABLE t IS 'This is a table';
		`
		from, err := LoadSQL(fromSQL)
		if err != nil {
			t.Fatal(err)
		}
		to, err := LoadSQL(toSQL)
		if err != nil {
			t.Fatal(err)
		}
		diff := Diff(from, to)
		plan := GenerateMigration(from, to, diff)
		found := false
		for _, op := range plan.Ops {
			if op.Type == OpComment {
				found = true
				if !strings.Contains(op.SQL, "COMMENT ON TABLE") {
					t.Errorf("expected COMMENT ON TABLE, got: %s", op.SQL)
				}
				if !strings.Contains(op.SQL, "This is a table") {
					t.Errorf("expected comment text, got: %s", op.SQL)
				}
			}
		}
		if !found {
			t.Errorf("no COMMENT op found; ops: %v", opsSQL(plan))
		}
	})

	t.Run("COMMENT ON TABLE IS NULL for removed comment", func(t *testing.T) {
		fromSQL := `
			CREATE TABLE t (id int);
			COMMENT ON TABLE t IS 'This is a table';
		`
		toSQL := `CREATE TABLE t (id int);`
		from, err := LoadSQL(fromSQL)
		if err != nil {
			t.Fatal(err)
		}
		to, err := LoadSQL(toSQL)
		if err != nil {
			t.Fatal(err)
		}
		diff := Diff(from, to)
		plan := GenerateMigration(from, to, diff)
		found := false
		for _, op := range plan.Ops {
			if op.Type == OpComment {
				found = true
				if !strings.Contains(op.SQL, "IS NULL") {
					t.Errorf("expected IS NULL for removed comment, got: %s", op.SQL)
				}
			}
		}
		if !found {
			t.Errorf("no COMMENT op found for removed comment; ops: %v", opsSQL(plan))
		}
	})

	t.Run("COMMENT ON COLUMN for column comments", func(t *testing.T) {
		fromSQL := `CREATE TABLE t (id int, name text);`
		toSQL := `
			CREATE TABLE t (id int, name text);
			COMMENT ON COLUMN t.name IS 'The name column';
		`
		from, err := LoadSQL(fromSQL)
		if err != nil {
			t.Fatal(err)
		}
		to, err := LoadSQL(toSQL)
		if err != nil {
			t.Fatal(err)
		}
		diff := Diff(from, to)
		plan := GenerateMigration(from, to, diff)
		found := false
		for _, op := range plan.Ops {
			if op.Type == OpComment && strings.Contains(op.SQL, "COLUMN") {
				found = true
				if !strings.Contains(op.SQL, "The name column") {
					t.Errorf("expected column comment text, got: %s", op.SQL)
				}
			}
		}
		if !found {
			t.Errorf("no COMMENT ON COLUMN op found; ops: %v", opsSQL(plan))
		}
	})

	t.Run("COMMENT ON INDEX FUNCTION SCHEMA TYPE SEQUENCE", func(t *testing.T) {
		fromSQL := `
			CREATE TABLE t (id int);
			CREATE INDEX idx_t ON t (id);
			CREATE FUNCTION fn() RETURNS void LANGUAGE sql AS $$ SELECT 1 $$;
			CREATE TYPE mood AS ENUM ('happy', 'sad');
			CREATE SEQUENCE myseq;
		`
		toSQL := `
			CREATE TABLE t (id int);
			CREATE INDEX idx_t ON t (id);
			COMMENT ON INDEX idx_t IS 'index comment';
			CREATE FUNCTION fn() RETURNS void LANGUAGE sql AS $$ SELECT 1 $$;
			COMMENT ON FUNCTION fn() IS 'function comment';
			COMMENT ON SCHEMA public IS 'default schema';
			CREATE TYPE mood AS ENUM ('happy', 'sad');
			COMMENT ON TYPE mood IS 'mood enum';
			CREATE SEQUENCE myseq;
			COMMENT ON SEQUENCE myseq IS 'a sequence';
		`
		from, err := LoadSQL(fromSQL)
		if err != nil {
			t.Fatal(err)
		}
		to, err := LoadSQL(toSQL)
		if err != nil {
			t.Fatal(err)
		}
		diff := Diff(from, to)
		plan := GenerateMigration(from, to, diff)
		foundIndex := false
		foundFunction := false
		foundSchema := false
		foundType := false
		foundSequence := false
		for _, op := range plan.Ops {
			if op.Type == OpComment {
				if strings.Contains(op.SQL, "COMMENT ON INDEX") {
					foundIndex = true
				}
				if strings.Contains(op.SQL, "COMMENT ON FUNCTION") {
					foundFunction = true
				}
				if strings.Contains(op.SQL, "COMMENT ON SCHEMA") {
					foundSchema = true
				}
				if strings.Contains(op.SQL, "COMMENT ON TYPE") {
					foundType = true
				}
				if strings.Contains(op.SQL, "COMMENT ON SEQUENCE") {
					foundSequence = true
				}
			}
		}
		if !foundIndex {
			t.Errorf("no COMMENT ON INDEX found; ops: %v", opsSQL(plan))
		}
		if !foundFunction {
			t.Errorf("no COMMENT ON FUNCTION found; ops: %v", opsSQL(plan))
		}
		if !foundSchema {
			t.Errorf("no COMMENT ON SCHEMA found; ops: %v", opsSQL(plan))
		}
		if !foundType {
			t.Errorf("no COMMENT ON TYPE found; ops: %v", opsSQL(plan))
		}
		if !foundSequence {
			t.Errorf("no COMMENT ON SEQUENCE found; ops: %v", opsSQL(plan))
		}
	})

	t.Run("comments generated after object creation", func(t *testing.T) {
		fromSQL := ``
		toSQL := `
			CREATE TABLE t (id int);
			COMMENT ON TABLE t IS 'new table';
		`
		from, err := LoadSQL(fromSQL)
		if err != nil {
			t.Fatal(err)
		}
		to, err := LoadSQL(toSQL)
		if err != nil {
			t.Fatal(err)
		}
		diff := Diff(from, to)
		plan := GenerateMigration(from, to, diff)
		// The comment op must appear after the CREATE TABLE op.
		createIdx := -1
		commentIdx := -1
		for i, op := range plan.Ops {
			if op.Type == OpCreateTable {
				createIdx = i
			}
			if op.Type == OpComment {
				commentIdx = i
			}
		}
		if createIdx < 0 {
			t.Fatalf("no CREATE TABLE op found; ops: %v", opsSQL(plan))
		}
		if commentIdx < 0 {
			t.Fatalf("no COMMENT op found; ops: %v", opsSQL(plan))
		}
		if commentIdx < createIdx {
			t.Errorf("COMMENT op (idx %d) should appear after CREATE TABLE (idx %d)", commentIdx, createIdx)
		}
	})

	t.Run("COMMENT ON VIEW uses VIEW not TABLE", func(t *testing.T) {
		fromSQL := `CREATE VIEW v AS SELECT 1 AS id;`
		toSQL := `
			CREATE VIEW v AS SELECT 1 AS id;
			COMMENT ON VIEW v IS 'This is a view';
		`
		from, err := LoadSQL(fromSQL)
		if err != nil {
			t.Fatal(err)
		}
		to, err := LoadSQL(toSQL)
		if err != nil {
			t.Fatal(err)
		}
		diff := Diff(from, to)
		plan := GenerateMigration(from, to, diff)
		found := false
		for _, op := range plan.Ops {
			if op.Type == OpComment {
				found = true
				if !strings.Contains(op.SQL, "COMMENT ON VIEW") {
					t.Errorf("expected COMMENT ON VIEW, got: %s", op.SQL)
				}
				if strings.Contains(op.SQL, "COMMENT ON TABLE") {
					t.Errorf("should not use TABLE for view comment: %s", op.SQL)
				}
			}
		}
		if !found {
			t.Errorf("no COMMENT op found; ops: %v", opsSQL(plan))
		}
	})

	t.Run("COMMENT ON MATERIALIZED VIEW uses MATERIALIZED VIEW", func(t *testing.T) {
		fromSQL := `CREATE MATERIALIZED VIEW mv AS SELECT 1 AS id;`
		toSQL := `
			CREATE MATERIALIZED VIEW mv AS SELECT 1 AS id;
			COMMENT ON MATERIALIZED VIEW mv IS 'This is a matview';
		`
		from, err := LoadSQL(fromSQL)
		if err != nil {
			t.Fatal(err)
		}
		to, err := LoadSQL(toSQL)
		if err != nil {
			t.Fatal(err)
		}
		diff := Diff(from, to)
		plan := GenerateMigration(from, to, diff)
		found := false
		for _, op := range plan.Ops {
			if op.Type == OpComment {
				found = true
				if !strings.Contains(op.SQL, "COMMENT ON MATERIALIZED VIEW") {
					t.Errorf("expected COMMENT ON MATERIALIZED VIEW, got: %s", op.SQL)
				}
			}
		}
		if !found {
			t.Errorf("no COMMENT op found; ops: %v", opsSQL(plan))
		}
	})

	t.Run("single quotes in a comment are doubled", func(t *testing.T) {
		fromSQL := `CREATE TABLE t (id int);`
		toSQL := `
			CREATE TABLE t (id int);
			COMMENT ON TABLE t IS 'User''s table';
		`
		from, err := LoadSQL(fromSQL)
		if err != nil {
			t.Fatal(err)
		}
		to, err := LoadSQL(toSQL)
		if err != nil {
			t.Fatal(err)
		}
		diff := Diff(from, to)
		plan := GenerateMigration(from, to, diff)
		ops := plan.Filter(func(op MigrationOp) bool {
			return op.Type == OpComment
		}).Ops
		if len(ops) != 1 {
			t.Fatalf("expected 1 Comment op, got %d; ops: %v", len(ops), opsSQL(plan))
		}
		// The catalog holds the comment unescaped. Rendering it back with a bare
		// quote closes the literal early and the statement no longer parses, so
		// the whole literal has to be checked, not just the text around it.
		if !strings.Contains(ops[0].SQL, `IS 'User''s table'`) {
			t.Errorf("expected the quote doubled in the emitted literal, got: %s", ops[0].SQL)
		}
	})

	t.Run("dropping a procedure leaves a same-named function's comment alone", func(t *testing.T) {
		// Procedures and functions share one catalog, and these two share a name
		// as well — only the argument list separates them. That is the shape a
		// comment differ keyed on the bare name gets wrong: it reads the dropped
		// procedure's comment as a change to the surviving function.
		const survivor = `
			CREATE FUNCTION routine_x() RETURNS void
			LANGUAGE plpgsql AS $$ BEGIN NULL; END; $$;
			COMMENT ON FUNCTION routine_x() IS 'The function';
		`
		fromSQL := survivor + `
			CREATE PROCEDURE routine_x(n integer) LANGUAGE plpgsql AS $$ BEGIN NULL; END; $$;
			COMMENT ON PROCEDURE routine_x(integer) IS 'The procedure';
		`
		toSQL := survivor
		from, err := LoadSQL(fromSQL)
		if err != nil {
			t.Fatal(err)
		}
		to, err := LoadSQL(toSQL)
		if err != nil {
			t.Fatal(err)
		}
		diff := Diff(from, to)
		plan := GenerateMigration(from, to, diff)
		if ops := filterOps(plan, OpDropFunction); len(ops) != 1 {
			t.Fatalf("expected 1 DropFunction op for the procedure, got %d; ops: %v", len(ops), opsSQL(plan))
		}
		// routine_x() is the survivor, routine_x(integer) the one being dropped.
		// The plan still clears the dropped routine's comment, which is issue
		// #408 and not what this case is about; matching on the full signature
		// keeps the two apart.
		for _, op := range plan.Ops {
			if op.Type == OpComment && strings.Contains(op.SQL, "routine_x()") {
				t.Errorf("the surviving function's comment must not change: %s", op.SQL)
			}
		}
	})

	t.Run("COMMENT ON PROCEDURE uses PROCEDURE not FUNCTION", func(t *testing.T) {
		fromSQL := `
			CREATE PROCEDURE do_work(x integer)
			LANGUAGE plpgsql
			AS $$ BEGIN NULL; END; $$;
		`
		toSQL := `
			CREATE PROCEDURE do_work(x integer)
			LANGUAGE plpgsql
			AS $$ BEGIN NULL; END; $$;
			COMMENT ON PROCEDURE do_work(integer) IS 'A procedure';
		`
		from, err := LoadSQL(fromSQL)
		if err != nil {
			t.Fatal(err)
		}
		to, err := LoadSQL(toSQL)
		if err != nil {
			t.Fatal(err)
		}
		diff := Diff(from, to)
		plan := GenerateMigration(from, to, diff)
		found := false
		for _, op := range plan.Ops {
			if op.Type == OpComment {
				found = true
				if !strings.Contains(op.SQL, "COMMENT ON PROCEDURE") {
					t.Errorf("expected COMMENT ON PROCEDURE, got: %s", op.SQL)
				}
				if strings.Contains(op.SQL, "COMMENT ON FUNCTION") {
					t.Errorf("should not use FUNCTION for procedure comment: %s", op.SQL)
				}
			}
		}
		if !found {
			t.Errorf("no COMMENT op found; ops: %v", opsSQL(plan))
		}
	})
}

func TestMigrationDropsCommentWithObject(t *testing.T) {
	for _, tt := range []struct{ name, from, to string }{
		{"table", `CREATE TABLE t (id int); COMMENT ON TABLE t IS 'x';`, ``},
		{"column", `CREATE TABLE t (id int, c int); COMMENT ON COLUMN t.c IS 'x';`, `CREATE TABLE t (id int);`},
		{"column of a dropped table", `CREATE TABLE t (id int); COMMENT ON COLUMN t.id IS 'x';`, ``},
		{"view", `CREATE VIEW v AS SELECT 1 AS a; COMMENT ON VIEW v IS 'x';`, ``},
		{"materialized view", `CREATE MATERIALIZED VIEW m AS SELECT 1 AS a; COMMENT ON MATERIALIZED VIEW m IS 'x';`, ``},
		{"function", `CREATE FUNCTION f() RETURNS int LANGUAGE sql AS 'SELECT 1'; COMMENT ON FUNCTION f() IS 'x';`, ``},
		{"procedure", `CREATE PROCEDURE p() LANGUAGE sql AS 'SELECT 1'; COMMENT ON PROCEDURE p() IS 'x';`, ``},
		{"type", `CREATE TYPE e AS ENUM ('a'); COMMENT ON TYPE e IS 'x';`, ``},
		{"domain constraint", `CREATE DOMAIN d AS int CONSTRAINT d_ck CHECK (VALUE > 0); COMMENT ON CONSTRAINT d_ck ON DOMAIN d IS 'x';`, ``},
		{"schema and its table", `CREATE SCHEMA s; COMMENT ON SCHEMA s IS 'x'; CREATE TABLE s.t (id int); COMMENT ON TABLE s.t IS 'y';`, ``},
		{"sequence", `CREATE SEQUENCE q; COMMENT ON SEQUENCE q IS 'x';`, ``},
		{"index", `CREATE TABLE t (id int); CREATE INDEX i ON t (id); COMMENT ON INDEX i IS 'x';`, `CREATE TABLE t (id int);`},
		{"constraint", `CREATE TABLE t (id int CONSTRAINT ck CHECK (id > 0)); COMMENT ON CONSTRAINT ck ON t IS 'x';`, `CREATE TABLE t (id int);`},
		{"trigger", `CREATE TABLE t (id int); CREATE FUNCTION f() RETURNS trigger LANGUAGE plpgsql AS 'BEGIN RETURN NEW; END';
			CREATE TRIGGER tg BEFORE INSERT ON t FOR EACH ROW EXECUTE FUNCTION f(); COMMENT ON TRIGGER tg ON t IS 'x';`,
			`CREATE TABLE t (id int); CREATE FUNCTION f() RETURNS trigger LANGUAGE plpgsql AS 'BEGIN RETURN NEW; END';`},
		{"policy", `CREATE TABLE t (id int); CREATE POLICY p ON t USING (true); COMMENT ON POLICY p ON t IS 'x';`, `CREATE TABLE t (id int);`},
		{"rule", `CREATE TABLE t (id int); CREATE RULE r AS ON INSERT TO t DO INSTEAD NOTHING; COMMENT ON RULE r ON t IS 'x';`, `CREATE TABLE t (id int);`},
		{"event trigger", `CREATE FUNCTION f() RETURNS event_trigger LANGUAGE plpgsql AS 'BEGIN END';
			CREATE EVENT TRIGGER e ON ddl_command_start EXECUTE FUNCTION f(); COMMENT ON EVENT TRIGGER e IS 'x';`,
			`CREATE FUNCTION f() RETURNS event_trigger LANGUAGE plpgsql AS 'BEGIN END';`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := generateMigrationSQL(t, tt.from, tt.to); strings.Contains(got, "COMMENT ON") {
				t.Errorf("a dropped object's comment is set again:\n%s", got)
			}
		})
	}
}

func TestMigrationClearsCommentOfKeptObject(t *testing.T) {
	const trigFn = `CREATE FUNCTION f() RETURNS trigger LANGUAGE plpgsql AS 'BEGIN RETURN NEW; END';`
	for _, tt := range []struct{ name, ddl, comment string }{
		{"table", `CREATE TABLE t (id int);`, `COMMENT ON TABLE t IS 'x';`},
		{"table with a period", `CREATE TABLE "t.x" (id int);`, `COMMENT ON TABLE "t.x" IS 'x';`},
		{"column", `CREATE TABLE t (id int, c int);`, `COMMENT ON COLUMN t.c IS 'x';`},
		{"view", `CREATE VIEW v AS SELECT 1 AS a;`, `COMMENT ON VIEW v IS 'x';`},
		{"function", `CREATE FUNCTION f() RETURNS int LANGUAGE sql AS 'SELECT 1';`, `COMMENT ON FUNCTION f() IS 'x';`},
		{"enum", `CREATE TYPE e AS ENUM ('a');`, `COMMENT ON TYPE e IS 'x';`},
		{"composite type", `CREATE TYPE c AS (a int);`, `COMMENT ON TYPE c IS 'x';`},
		{"domain", `CREATE DOMAIN d AS int;`, `COMMENT ON DOMAIN d IS 'x';`},
		{"domain constraint", `CREATE DOMAIN d AS int CONSTRAINT d_ck CHECK (VALUE > 0);`, `COMMENT ON CONSTRAINT d_ck ON DOMAIN d IS 'x';`},
		{"schema", `CREATE SCHEMA s;`, `COMMENT ON SCHEMA s IS 'x';`},
		{"sequence", `CREATE SEQUENCE q;`, `COMMENT ON SEQUENCE q IS 'x';`},
		{"index", `CREATE TABLE t (id int); CREATE INDEX i ON t (id);`, `COMMENT ON INDEX i IS 'x';`},
		{"constraint", `CREATE TABLE t (id int CONSTRAINT ck CHECK (id > 0));`, `COMMENT ON CONSTRAINT ck ON t IS 'x';`},
		{"trigger", `CREATE TABLE t (id int); ` + trigFn + ` CREATE TRIGGER tg BEFORE INSERT ON t FOR EACH ROW EXECUTE FUNCTION f();`, `COMMENT ON TRIGGER tg ON t IS 'x';`},
		{"policy", `CREATE TABLE t (id int); CREATE POLICY p ON t USING (true);`, `COMMENT ON POLICY p ON t IS 'x';`},
		{"rule", `CREATE TABLE t (id int); CREATE RULE r AS ON INSERT TO t DO INSTEAD NOTHING;`, `COMMENT ON RULE r ON t IS 'x';`},
		{"event trigger", `CREATE FUNCTION f() RETURNS event_trigger LANGUAGE plpgsql AS 'BEGIN END'; CREATE EVENT TRIGGER e ON ddl_command_start EXECUTE FUNCTION f();`, `COMMENT ON EVENT TRIGGER e IS 'x';`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := generateMigrationSQL(t, tt.ddl+tt.comment, tt.ddl); !strings.HasSuffix(got, " IS NULL") {
				t.Errorf("the comment is not cleared:\n%s", got)
			}
		})
	}
}
