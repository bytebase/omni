package catalog

import (
	"slices"
	"strings"
	"testing"

	metadatapb "github.com/bytebase/omni/metadata"
)

// TestDefinitionOrdersViewsBesideMaterializedView pins that the edge a synced
// materialized view has to itself, through the table behind it, does not read as
// a cycle, which wrote foreign keys apart and views by name.
func TestDefinitionOrdersViewsBesideMaterializedView(t *testing.T) {
	reads := func(tables ...string) (columns []*metadatapb.DependencyColumn) {
		for _, table := range tables {
			columns = append(columns, &metadatapb.DependencyColumn{Schema: "APP", Table: table, Column: "*"})
		}
		return columns
	}
	got, err := DatabaseDefinition(&metadatapb.DatabaseSchemaMetadata{Name: "APP", Schemas: []*metadatapb.SchemaMetadata{{
		Tables: []*metadatapb.TableMetadata{{Name: "T", Columns: []*metadatapb.ColumnMetadata{{Name: "A", Type: "NUMBER", Nullable: true}}}},
		Views: []*metadatapb.ViewMetadata{
			{Name: "V0", Definition: "SELECT A FROM V1", DependencyColumns: reads("V1")},
			{Name: "V1", Definition: "SELECT A FROM T", DependencyColumns: reads("T")},
		},
		MaterializedViews: []*metadatapb.MaterializedViewMetadata{{
			Name: "MV", Definition: "SELECT A FROM T", DependencyColumns: reads("MV", "T"),
			Indexes: []*metadatapb.IndexMetadata{
				{Name: "I_SNAP$_MV", Expressions: []string{`"M_ROW$$"`}, Unique: true, Visible: true},
				{Name: "I_SNAP$_MINE", Expressions: []string{`"A"`}, Unique: true, Visible: true},
			},
		}},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Index(got, `VIEW "V1"`) > strings.Index(got, `VIEW "V0"`) {
		t.Errorf("V0 is written before V1, which it reads:\n%s", got)
	}
	if strings.Contains(got, `"I_SNAP$_MV"`) || !strings.Contains(got, `"I_SNAP$_MINE"`) {
		t.Errorf("Oracle's own index is written, or the user's is not:\n%s", got)
	}
}

// TestReferencePartitionedTables pins that a table partitioned by a foreign key
// states that key in its CREATE TABLE and comes after its parent, also where
// other tables reference each other, in a dump and in a migration.
func TestReferencePartitionedTables(t *testing.T) {
	table := func(name, key, parent string) *metadatapb.TableMetadata {
		return &metadatapb.TableMetadata{
			Name:        name,
			Columns:     []*metadatapb.ColumnMetadata{{Name: "A", Type: "NUMBER"}},
			ForeignKeys: []*metadatapb.ForeignKeyMetadata{{Name: key, Columns: []string{"A"}, ReferencedTable: parent, ReferencedColumns: []string{"A"}}},
		}
	}
	child := func(name, key, parent string) *metadatapb.TableMetadata {
		child := table(name, key, parent)
		child.PartitionBy = `PARTITION BY REFERENCE ("` + key + `")`
		child.Partitions = []*metadatapb.TablePartitionMetadata{{Name: "P1"}}
		return child
	}
	root := table("ROOT", "", "")
	root.ForeignKeys = nil
	chain := []*metadatapb.TableMetadata{child("A_LEAF", "FK_LEAF", "B_MIDDLE"), child("B_MIDDLE", "FK_MIDDLE", "ROOT"), root}
	cycle := append(slices.Clone(chain), table("X", "FK_X", "Y"), table("Y", "FK_Y", "X"))
	for name, tables := range map[string][]*metadatapb.TableMetadata{"chain": chain, "cycle": cycle} {
		schema := &metadatapb.DatabaseSchemaMetadata{Name: "APP", Schemas: []*metadatapb.SchemaMetadata{{Tables: tables}}}
		dump, err := DatabaseDefinition(schema)
		if err != nil {
			t.Fatal(err)
		}
		migration := oracleMigration(t, &metadatapb.DatabaseSchemaMetadata{Name: "APP", Schemas: []*metadatapb.SchemaMetadata{{}}}, schema)
		for kind, got := range map[string]string{"dump": dump, "migration": migration} {
			at := func(text string) int {
				if strings.Count(got, text) != 1 {
					t.Errorf("%s %s: %d of %q in:\n%s", name, kind, strings.Count(got, text), text, got)
				}
				return strings.Index(got, text)
			}
			leaf, middle, parent := at(`CREATE TABLE "A_LEAF"`), at(`CREATE TABLE "B_MIDDLE"`), at(`CREATE TABLE "ROOT"`)
			if parent > middle || middle > leaf {
				t.Errorf("%s %s: a child comes before its parent:\n%s", name, kind, got)
			}
			for key, create := range map[string]int{"LEAF": leaf, "MIDDLE": middle} {
				stated, by := at(`CONSTRAINT "FK_`+key+`" FOREIGN KEY`), at(`PARTITION BY REFERENCE ("FK_`+key+`")`)
				if stated < create || stated > by || strings.Contains(got[create:by], ";") {
					t.Errorf("%s %s: FK_%s is not in its CREATE TABLE:\n%s", name, kind, key, got)
				}
			}
		}
	}
}

// TestReferencePartitioningAwaitsParentKey pins that a migration which adds the
// parent's key, on a column it adds too, does so before it creates the table
// partitioned by a foreign key to it.
func TestReferencePartitioningAwaitsParentKey(t *testing.T) {
	database := func(tables ...*metadatapb.TableMetadata) *metadatapb.DatabaseSchemaMetadata {
		return &metadatapb.DatabaseSchemaMetadata{Name: "APP", Schemas: []*metadatapb.SchemaMetadata{{Tables: tables}}}
	}
	number := func(name string) *metadatapb.ColumnMetadata {
		return &metadatapb.ColumnMetadata{Name: name, Type: "NUMBER", Nullable: true}
	}
	foreignKey := func(name, parent string) []*metadatapb.ForeignKeyMetadata {
		return []*metadatapb.ForeignKeyMetadata{{Name: name, Columns: []string{"A"}, ReferencedTable: parent, ReferencedColumns: []string{"A"}}}
	}
	child := &metadatapb.TableMetadata{
		Name: "CHILD", Columns: []*metadatapb.ColumnMetadata{{Name: "A", Type: "NUMBER"}}, ForeignKeys: foreignKey("FK_CHILD", "PARENT"),
		PartitionBy: `PARTITION BY REFERENCE ("FK_CHILD")`, Partitions: []*metadatapb.TablePartitionMetadata{{Name: "P1"}},
	}
	parent := &metadatapb.TableMetadata{
		Name: "PARENT", Columns: []*metadatapb.ColumnMetadata{number("B"), number("A")},
		Indexes: []*metadatapb.IndexMetadata{{Name: "PARENT_UK", Expressions: []string{`"A"`}, Unique: true, IsConstraint: true, Visible: true}},
	}
	x := &metadatapb.TableMetadata{Name: "X", Columns: []*metadatapb.ColumnMetadata{number("A")}, ForeignKeys: foreignKey("FK_X", "Y")}
	y := &metadatapb.TableMetadata{Name: "Y", Columns: []*metadatapb.ColumnMetadata{number("A")}, ForeignKeys: foreignKey("FK_Y", "X")}
	from := database(&metadatapb.TableMetadata{Name: "PARENT", Columns: []*metadatapb.ColumnMetadata{number("B")}})
	for name, to := range map[string]*metadatapb.DatabaseSchemaMetadata{"alone": database(child, parent), "beside a cycle": database(child, parent, x, y)} {
		got := oracleMigration(t, from, to)
		column, key, create := strings.Index(got, `ADD "A"`), strings.Index(got, `"PARENT_UK"`), strings.Index(got, `CREATE TABLE "CHILD"`)
		if column < 0 || key < column || create < key || strings.Count(got, `ADD "A"`) != 1 || strings.Count(got, `"PARENT_UK"`) != 1 {
			t.Errorf("%s: the parent's column and key do not come once and before the child:\n%s", name, got)
		}
	}
}

// TestWriteIndexKinds pins the indexes TestDumpRestores has no server for: a
// domain index, and the two whose statement the dictionary does not give.
func TestWriteIndexKinds(t *testing.T) {
	for _, tc := range []struct {
		index *metadatapb.IndexMetadata
		want  string
	}{
		{
			&metadatapb.IndexMetadata{Name: "I", Type: "DOMAIN", Expressions: []string{`"C"`}, Descending: []bool{false}, Visible: true, Clauses: []string{`INDEXTYPE IS "CTXSYS"."CONTEXT"`, "PARAMETERS ('sync (on commit)')"}},
			"CREATE INDEX \"I\" ON \"T\" (\"C\") INDEXTYPE IS \"CTXSYS\".\"CONTEXT\" PARAMETERS ('sync (on commit)');\n\n",
		},
		{&metadatapb.IndexMetadata{Name: "I", Type: "VECTOR", Expressions: []string{`"C"`}, Visible: true}, ""},
		{&metadatapb.IndexMetadata{Name: "I", Type: "FUNCTION-BASED DOMAIN", Expressions: []string{`SYS_MAKEXML(0,"SYS_NC00002$")`}, Visible: true}, ""},
		{
			&metadatapb.IndexMetadata{Name: "I", Type: "FUNCTION-BASED NORMAL", Expressions: []string{`INSTR("C",'"SYS_NC00002$"')`}, Visible: true},
			"CREATE INDEX \"I\" ON \"T\" (INSTR(\"C\",'\"SYS_NC00002$\"') ASC);\n\n",
		},
	} {
		var b strings.Builder
		if err := writeIndex(&b, "T", tc.index); err != nil {
			t.Fatal(err)
		}
		if got := b.String(); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.index.Type, got, tc.want)
		}
	}
}

// TestMaterializedViewIndexesOfLongName pins the name Oracle 23 gives its index
// on a view whose name is 128 characters.
func TestMaterializedViewIndexesOfLongName(t *testing.T) {
	name := strings.Repeat("V", 128)
	view := &metadatapb.MaterializedViewMetadata{Name: name, Indexes: []*metadatapb.IndexMetadata{{Name: "I_SNAP$_" + name[:116]}}}
	if got := materializedViewIndexes(view); len(got) != 0 {
		t.Errorf("kept %v", got)
	}
}

// TestMigrationStatesWhatItReads: what ExtractMetadata reads of a definition, a
// migration that creates it states too, and a constraint whose state changes is
// made again.
func TestMigrationStatesWhatItReads(t *testing.T) {
	extract := func(definition string) *metadatapb.DatabaseSchemaMetadata {
		t.Helper()
		if definition == "" {
			return &metadatapb.DatabaseSchemaMetadata{}
		}
		metadata, err := GetDatabaseMetadata(definition)
		if err != nil {
			t.Fatalf("%s: %v", definition, err)
		}
		return metadata
	}
	const (
		plain  = "CREATE TABLE T (A NUMBER, B NUMBER, CONSTRAINT C CHECK (A > 1));"
		hash   = plain + `CREATE INDEX I ON T (A) GLOBAL PARTITION BY HASH ("A") `
		ranged = "CREATE TABLE T (A VARCHAR2(9)); CREATE INDEX I ON T (A) GLOBAL PARTITION BY RANGE (A) (PARTITION A VALUES LESS THAN "
		parent = "CREATE TABLE P (A NUMBER, CONSTRAINT PP PRIMARY KEY (A)) PARTITION BY RANGE (A) (PARTITION P1 VALUES LESS THAN (10));"
	)
	for _, tc := range []struct{ from, to, want string }{
		{"", "CREATE GLOBAL TEMPORARY TABLE T (A NUMBER);", "CREATE GLOBAL TEMPORARY TABLE \"T\" (\n    \"A\" NUMBER\n) ON COMMIT DELETE ROWS;"},
		{"", "CREATE TABLE T (A NUMBER, CONSTRAINT P PRIMARY KEY (A)) ORGANIZATION INDEX OVERFLOW;", "    \"A\" NUMBER NOT NULL,\n    CONSTRAINT \"P\" PRIMARY KEY (\"A\")\n) ORGANIZATION INDEX OVERFLOW;"},
		{"", "CREATE TABLE T (A NUMBER, CONSTRAINT P PRIMARY KEY (A) DISABLE);", "    \"A\" NUMBER\n);\nALTER TABLE \"T\" ADD CONSTRAINT \"P\" PRIMARY KEY (A) DISABLE;"},
		{"", "CREATE TABLE T (A NUMBER, CONSTRAINT U UNIQUE (A) USING INDEX REVERSE);", `ADD CONSTRAINT "U" UNIQUE (A) USING INDEX REVERSE;`},
		{"", "CREATE TABLE T (A NUMBER); ALTER TABLE T READ ONLY;", "ALTER TABLE \"T\" READ ONLY;\n"},
		{plain, "CREATE TABLE T (A NUMBER, B NUMBER, CONSTRAINT C CHECK (A > 1) DISABLE);", `ADD CONSTRAINT "C" CHECK (A > 1) DISABLE;`},
		{plain, plain + "CREATE INDEX I ON T (A) COMPRESS 1 UNUSABLE;", `CREATE INDEX "I" ON "T" ("A" ASC) COMPRESS 1 UNUSABLE;`},
		{plain + "CREATE INDEX I ON T (A) LOCAL UNUSABLE;", plain + "CREATE INDEX I ON T (A) LOCAL;", "DROP INDEX \"I\";\n\nCREATE INDEX \"I\" ON \"T\" (\"A\" ASC) LOCAL;"},
		{plain, plain + "ALTER TABLE T READ ONLY;", "ALTER TABLE \"T\" READ ONLY;\n"},
		{plain + "ALTER TABLE T READ ONLY;", plain, "ALTER TABLE \"T\" READ WRITE;\n"},
		{"CREATE TABLE T (A NUMBER);", "CREATE TABLE T (A NUMBER) ENABLE ROW MOVEMENT;", "ALTER TABLE \"T\" ENABLE ROW MOVEMENT;\n"},
		{"CREATE TABLE T (A NUMBER); ALTER TABLE T READ ONLY;", "CREATE TABLE T (A NUMBER, B NUMBER); ALTER TABLE T READ ONLY;", "ALTER TABLE \"T\" READ WRITE;\n\nALTER TABLE \"T\" ADD \"B\" NUMBER;\nALTER TABLE \"T\" READ ONLY;\n"},
		{hash + `(PARTITION "SYS_P1", PARTITION "SYS_P2");`, plain + "create index i on t (a) global partition by hash (a) partitions 2 tablespace users;", ""},
		{hash + `(PARTITION "SYS_P1", PARTITION "SYS_P2");`, hash + "PARTITIONS 3;", "PARTITIONS 3;"},
		{plain + "CREATE INDEX I ON T (A, B) LOCAL COMPRESS 2;", plain + "CREATE INDEX I ON T (A, B) COMPRESS LOCAL (PARTITION P1);", ""},
		{plain + "CREATE INDEX I ON T (A) COMPRESS ADVANCED HIGH;", plain + "CREATE INDEX I ON T (A) COMPRESS ADVANCED;", ""},
		{"CREATE TABLE T (A NUMBER) ENABLE ROW MOVEMENT;", "CREATE TABLE T (A NUMBER) ENABLE ROW MOVEMENT; ALTER TABLE T DISABLE ROW MOVEMENT;", "ALTER TABLE \"T\" DISABLE ROW MOVEMENT;\n"},
		{ranged + `('"SYS_P1"'), PARTITION B VALUES LESS THAN (MAXVALUE));`, ranged + `('"SYS_P2"'), PARTITION B VALUES LESS THAN (MAXVALUE));`, `VALUES LESS THAN ('"SYS_P2"')`},
		{hash + `(PARTITION "SYS_P1", PARTITION "SYS_P2");`, hash + `(PARTITION "SYS_P7", PARTITION "SYS_P8");`, ""},
		{"", parent + "CREATE TABLE T (A NUMBER, CONSTRAINT F FOREIGN KEY (A) REFERENCES P (A)) PARTITION BY REFERENCE (F);", "\n) PARTITION BY REFERENCE (\"F\");"},
		{plain, plain + `CREATE INDEX I ON T (A) INDEXTYPE IS "CTXSYS"."CONTEXT";`, `CREATE INDEX "I" ON "T" ("A") INDEXTYPE IS "CTXSYS"."CONTEXT";`},
	} {
		if got := oracleMigration(t, extract(tc.from), extract(tc.to)); !strings.Contains(got, tc.want) || tc.want == "" && got != "" {
			t.Errorf("%s\nmigrates as\n%s\nwant\n%s", tc.to, got, tc.want)
		}
	}
}
