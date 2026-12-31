package catalog

import (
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
			Indexes: []*metadatapb.IndexMetadata{{Name: "I_SNAP$_MV", Expressions: []string{`"M_ROW$$"`}, Unique: true, Visible: true}},
		}},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Index(got, `VIEW "V1"`) > strings.Index(got, `VIEW "V0"`) {
		t.Errorf("V0 is written before V1, which it reads:\n%s", got)
	}
	if strings.Contains(got, "I_SNAP$") {
		t.Errorf("Oracle's own index is written:\n%s", got)
	}
}

// TestCycleKeepsReferencePartitioning pins that where tables reference each
// other, one partitioned by a foreign key still states that key.
func TestCycleKeepsReferencePartitioning(t *testing.T) {
	table := func(name, key, parent string) *metadatapb.TableMetadata {
		return &metadatapb.TableMetadata{
			Name:        name,
			Columns:     []*metadatapb.ColumnMetadata{{Name: "A", Type: "NUMBER"}},
			ForeignKeys: []*metadatapb.ForeignKeyMetadata{{Name: key, Columns: []string{"A"}, ReferencedTable: parent, ReferencedColumns: []string{"A"}}},
		}
	}
	child := table("A_CHILD", "FK_PART", "Y")
	child.PartitionBy = `PARTITION BY REFERENCE ("FK_PART")`
	child.Partitions = []*metadatapb.TablePartitionMetadata{{Name: "P1"}}
	got, err := DatabaseDefinition(&metadatapb.DatabaseSchemaMetadata{Name: "APP", Schemas: []*metadatapb.SchemaMetadata{{
		Tables: []*metadatapb.TableMetadata{child, table("X", "FK_X", "Y"), table("Y", "FK_Y", "X")},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	want := `CREATE TABLE "A_CHILD" (
  "A" NUMBER NOT NULL,
  CONSTRAINT "FK_PART" FOREIGN KEY ("A") REFERENCES "Y" ("A")
) PARTITION BY REFERENCE ("FK_PART") (
  PARTITION "P1"
);
`
	if !strings.Contains(got, want) || strings.Index(got, `TABLE "A_CHILD"`) < strings.Index(got, `TABLE "Y"`) || strings.Contains(got, `ADD CONSTRAINT "FK_PART"`) {
		t.Errorf("the child is not written after its parent with its key:\n%s", got)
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
