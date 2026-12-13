package catalog

import (
	"strings"
	"testing"
)

// TestExecDDLForms runs DDL forms no other test in the package executes, and
// checks what the catalog recorded.
func TestExecDDLForms(t *testing.T) {
	c, err := LoadSQL(`
CREATE SCHEMA s;
CREATE TYPE s.mood AS ENUM ('b');
ALTER TYPE s.mood ADD VALUE 'a' BEFORE 'b';
ALTER TYPE s.mood ADD VALUE 'c' AFTER 'b';
CREATE TYPE s.pair AS (x int, y int);
ALTER TYPE s.pair ADD ATTRIBUTE z int;
CREATE TYPE s.gone AS (x int);
DROP TYPE s.gone;
CREATE DOMAIN s.positive AS int DEFAULT 1;
ALTER DOMAIN s.positive ADD CONSTRAINT positive_check CHECK (VALUE > 0);
CREATE SEQUENCE s.seq CYCLE;
ALTER SEQUENCE s.seq INCREMENT BY 2;
CREATE TABLE s.parent (id int, name text, price numeric(10, 2), CHECK (price > 0));
CREATE TABLE s.child (id int, name text NOT NULL, price numeric(10, 2)) INHERITS (s.parent);
ALTER TABLE s.parent ADD COLUMN ratio float8 DEFAULT 1;
ALTER TABLE s.parent ALTER COLUMN price SET DEFAULT 5;
ALTER TABLE s.parent REPLICA IDENTITY DEFAULT;
CREATE INDEX parent_desc ON s.parent (id DESC, name);
CREATE FUNCTION s.trg() RETURNS trigger LANGUAGE plpgsql SECURITY DEFINER AS $$ BEGIN RETURN NEW; END $$;
CREATE TRIGGER t1 BEFORE UPDATE ON s.parent FOR EACH ROW WHEN (OLD.id IS DISTINCT FROM NEW.id) EXECUTE FUNCTION s.trg();
CREATE TRIGGER t2 BEFORE UPDATE ON s.parent FOR EACH ROW EXECUTE FUNCTION s.trg();
DROP TRIGGER t2 ON s.parent;
CREATE POLICY p1 ON s.parent USING (id > 0);
CREATE TABLE s.doomed (id int);
CREATE POLICY p2 ON s.doomed TO CURRENT_USER USING (id > 0);
DROP TABLE s.doomed;
CREATE MATERIALIZED VIEW s.mv AS SELECT id FROM s.parent;
DROP MATERIALIZED VIEW s.mv;
`)
	if err != nil {
		t.Fatal(err)
	}

	parent := c.GetRelation("s", "parent")
	if parent == nil || c.GetRelation("s", "child") == nil {
		t.Fatal("expected s.parent and s.child")
	}
	for _, name := range []string{"doomed", "mv", "gone"} {
		if c.GetRelation("s", name) != nil {
			t.Errorf("s.%s survived its DROP", name)
		}
	}
	if trigs := c.TriggersOf(parent.OID); len(trigs) != 1 || trigs[0].Name != "t1" {
		t.Errorf("triggers = %+v, want t1 alone", trigs)
	}
	if len(c.policies) != 1 {
		t.Errorf("%d policies, want p1 alone", len(c.policies))
	}
	var desc *Index
	for _, idx := range c.IndexesOf(parent.OID) {
		if idx.Name == "parent_desc" {
			desc = idx
		}
	}
	// DESC sorts nulls first unless the statement says otherwise.
	if desc == nil || len(desc.IndOption) != 2 || desc.IndOption[0] != 3 || desc.IndOption[1] != 0 {
		t.Errorf("parent_desc = %+v, want options [3 0]", desc)
	}
	var mood []string
	for _, bt := range c.typeByOID {
		if bt.TypeName == "mood" {
			mood = c.EnumValues(bt.OID)
		}
	}
	if got := strings.Join(mood, ","); got != "a,b,c" {
		t.Errorf("mood = %q, want a,b,c", got)
	}
}

// TestViewExpressionDeparse holds expressions, and the types a cast prints, to
// what a stored view writes back.
func TestViewExpressionDeparse(t *testing.T) {
	const setup = `
CREATE SCHEMA s;
CREATE TYPE s.mood AS ENUM ('a');
CREATE TABLE t (id int, flag bool, name text, v varchar(20));`
	for _, tc := range []struct{ expr, want string }{
		{"NOT flag", "NOT flag"},
		{"flag IS TRUE", "flag IS TRUE"},
		{"id IS DISTINCT FROM 1", "id IS DISTINCT FROM 1"},
		{"v = name", "(v)::text = name"},
		{"id::text", "(id)::text"},
		{"NULL::bool", "NULL::boolean"},
		{"id::float8", "(id)::double precision"},
		{"id::numeric(10, 2)", "(id)::numeric(10,2)"},
		{"NULL::date", "NULL::date"},
		{"NULL::timestamp", "NULL::timestamp without time zone"},
		{"NULL::timestamptz", "NULL::timestamp with time zone"},
		{"NULL::tsvector", "NULL::tsvector"},
		{"NULL::s.mood", "NULL::s.mood"},
		{"row_number() OVER (ORDER BY id DESC)", "ORDER BY id DESC"},
	} {
		c, err := LoadSQL(setup + "\nCREATE VIEW view_expr AS SELECT " + tc.expr + " AS x FROM t ORDER BY id DESC;")
		if err != nil {
			t.Errorf("%s: %v", tc.expr, err)
			continue
		}
		def, err := c.GetViewDefinition("", "view_expr")
		if err != nil {
			t.Errorf("%s: %v", tc.expr, err)
			continue
		}
		if !strings.Contains(def, tc.want) {
			t.Errorf("%s: view definition = %q, want %q in it", tc.expr, def, tc.want)
		}
	}
}
