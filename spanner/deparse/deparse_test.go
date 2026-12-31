package deparse

import (
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	metadatapb "github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/spanner/parser"
)

func render(t *testing.T, metadata *metadatapb.DatabaseSchemaMetadata) string {
	t.Helper()
	text, err := DatabaseDefinition(metadata)
	require.NoError(t, err)
	for _, segment := range parser.Split(text) {
		if !segment.Empty() {
			_, err := parser.Parse(segment.Text)
			require.NoError(t, err, segment.Text)
		}
	}
	return text
}

func script(statements ...string) string { return strings.Join(statements, ";\n") + ";\n" }

func table(name string, columns ...string) *metadatapb.TableMetadata {
	table := &metadatapb.TableMetadata{Name: name, Indexes: []*metadatapb.IndexMetadata{{Name: "PRIMARY_KEY", Primary: true, Expressions: columns[:1]}}}
	for _, column := range columns {
		table.Columns = append(table.Columns, &metadatapb.ColumnMetadata{Name: column, Type: "INT64", Nullable: true})
	}
	return table
}

// synced has names that sort against what they need.
func synced() *metadatapb.DatabaseSchemaMetadata {
	child, parent, other := table("Child", "Id", "N"), table("Root", "Id"), table("Other", "Id")
	child.Clauses = []string{"INTERLEAVE IN PARENT Root ON DELETE CASCADE"}
	child.Columns[1].Default = "s.Next(1)"
	child.Indexes = append(child.Indexes, &metadatapb.IndexMetadata{Name: "ByN", Expressions: []string{"N"}, Descending: []bool{true}, StoringColumns: []string{"Id"}})
	child.ForeignKeys = []*metadatapb.ForeignKeyMetadata{{Name: "ToOther", Columns: []string{"N"}, ReferencedSchema: "s", ReferencedTable: "Other", ReferencedColumns: []string{"Id"}, OnDelete: "NO ACTION"}}
	return &metadatapb.DatabaseSchemaMetadata{
		Name:            "db",
		Alters:          []string{"SET OPTIONS (default_leader='us-central1')"},
		OtherObjects:    []*metadatapb.ObjectMetadata{{Type: Role, Name: "reader"}},
		GrantStatements: []string{"GRANT SELECT(Id, N) ON TABLE Child TO ROLE reader", "GRANT SELECT ON VIEW AView TO ROLE reader"},
		Schemas: []*metadatapb.SchemaMetadata{
			{
				Tables: []*metadatapb.TableMetadata{child, parent},
				Views: []*metadatapb.ViewMetadata{
					{Name: "AView", Definition: "SELECT z.Id FROM ZView z", SqlSecurity: "DEFINER"},
					{Name: "ZView", Definition: "SELECT p.Id FROM Root p"},
				},
			},
			{
				Name:      "s",
				Sequences: []*metadatapb.SequenceMetadata{{Name: "Ids", Clauses: []string{"OPTIONS (sequence_kind='bit_reversed_positive')"}}},
				Functions: []*metadatapb.FunctionMetadata{{Name: "Next", Definition: "CREATE FUNCTION s.Next(x INT64) RETURNS INT64 AS (x + 1)"}},
				Tables:    []*metadatapb.TableMetadata{other},
			},
		},
	}
}

var statements = []string{
	"ALTER DATABASE db SET OPTIONS (default_leader='us-central1')",
	"CREATE SCHEMA s",
	"CREATE SEQUENCE s.Ids OPTIONS (sequence_kind='bit_reversed_positive')",
	"CREATE TABLE Root (\n  Id INT64,\n) PRIMARY KEY (Id)",
	"CREATE FUNCTION s.Next(x INT64) RETURNS INT64 AS (x + 1)",
	"CREATE TABLE Child (\n  Id INT64,\n  N INT64 DEFAULT (s.Next(1)),\n) PRIMARY KEY (Id),\n  INTERLEAVE IN PARENT Root ON DELETE CASCADE",
	"CREATE TABLE s.Other (\n  Id INT64,\n) PRIMARY KEY (Id)",
	"CREATE INDEX ByN ON Child (N DESC) STORING (Id)",
	"ALTER TABLE Child ADD CONSTRAINT ToOther FOREIGN KEY (N) REFERENCES s.Other (Id)",
	"CREATE VIEW ZView SQL SECURITY INVOKER AS SELECT p.Id FROM Root p",
	"CREATE VIEW AView SQL SECURITY DEFINER AS SELECT z.Id FROM ZView z",
	"CREATE ROLE reader",
	"GRANT SELECT(Id, N) ON TABLE Child TO ROLE reader",
	"GRANT SELECT ON VIEW AView TO ROLE reader",
}

func TestDatabaseDefinition(t *testing.T) {
	require.Equal(t, script(statements...), render(t, synced()))
	require.Empty(t, render(t, &metadatapb.DatabaseSchemaMetadata{Name: "db", Schemas: []*metadatapb.SchemaMetadata{{}}}))
}

// TestNarrowedMetadata leaves out what the metadata does not hold or marks, with
// the grants on it.
func TestNarrowedMetadata(t *testing.T) {
	for _, test := range []struct {
		name    string
		narrow  func(*metadatapb.DatabaseSchemaMetadata)
		without []int
	}{
		{"a table", func(m *metadatapb.DatabaseSchemaMetadata) { m.Schemas[0].Tables = m.Schemas[0].Tables[1:] }, []int{5, 7, 8, 12}},
		{"a skipped table", func(m *metadatapb.DatabaseSchemaMetadata) { m.Schemas[0].Tables[0].SkipDump = true }, []int{5, 7, 8, 12}},
		{"a skipped view", func(m *metadatapb.DatabaseSchemaMetadata) { m.Schemas[0].Views[0].SkipDump = true }, []int{10, 13}},
		{"a skipped function", func(m *metadatapb.DatabaseSchemaMetadata) { m.Schemas[1].Functions[0].SkipDump = true }, []int{4}},
		{"a skipped sequence", func(m *metadatapb.DatabaseSchemaMetadata) { m.Schemas[1].Sequences[0].SkipDump = true }, []int{2}},
		{"a skipped schema", func(m *metadatapb.DatabaseSchemaMetadata) { m.Schemas[1].SkipDump = true }, []int{1, 2, 4, 6}},
	} {
		t.Run(test.name, func(t *testing.T) {
			var want []string
			for i, statement := range statements {
				if len(test.without) > 0 && test.without[0] == i {
					test.without = test.without[1:]
					continue
				}
				want = append(want, statement)
			}
			metadata := synced()
			test.narrow(metadata)
			// A function no table calls any more moves to its own place.
			require.ElementsMatch(t, append(want, ""), strings.Split(render(t, metadata), ";\n"))
		})
	}
}

// TestMissingColumns refuses metadata an older sync wrote, which held no columns
// for a foreign key.
func TestMissingColumns(t *testing.T) {
	metadata := synced()
	metadata.Schemas[0].Tables[0].ForeignKeys[0].Columns = nil
	_, err := DatabaseDefinition(metadata)
	require.EqualError(t, err, "foreign key ToOther of table Child: its columns are not in the metadata")
	metadata = synced()
	metadata.Schemas[0].Tables[0].Indexes[1].Expressions = nil
	_, err = DatabaseDefinition(metadata)
	require.EqualError(t, err, "index ByN: its columns are not in the metadata")
}

// TestNarrowedGrants leaves out a grant on any object the metadata does not
// hold, and on the function that reads a change stream.
func TestNarrowedGrants(t *testing.T) {
	metadata := &metadatapb.DatabaseSchemaMetadata{
		Schemas: []*metadatapb.SchemaMetadata{{
			Name: "s",
			OtherObjects: []*metadatapb.ObjectMetadata{
				{Type: Model, Name: "M", Clauses: []string{"REMOTE"}},
				{Type: ChangeStream, Name: "C", Clauses: []string{"FOR ALL"}},
			},
		}},
		GrantStatements: []string{
			"GRANT EXECUTE ON MODEL s.M TO ROLE r",
			"GRANT SELECT ON CHANGE STREAM s.C TO ROLE r",
			"GRANT EXECUTE ON TABLE FUNCTION s.READ_C TO ROLE r",
			"GRANT ROLE reader TO ROLE r",
		},
	}
	require.Equal(t, script(
		"CREATE SCHEMA s", "CREATE CHANGE STREAM s.C FOR ALL", "CREATE MODEL s.M REMOTE",
		"GRANT EXECUTE ON MODEL s.M TO ROLE r", "GRANT SELECT ON CHANGE STREAM s.C TO ROLE r",
		"GRANT EXECUTE ON TABLE FUNCTION s.READ_C TO ROLE r", "GRANT ROLE reader TO ROLE r",
	), render(t, metadata))
	metadata.Schemas[0].OtherObjects = nil
	require.Equal(t, script("CREATE SCHEMA s", "GRANT ROLE reader TO ROLE r"), render(t, metadata))
}

// TestInterleavedOrder writes a table after the one it is interleaved in, which
// it names with the words of the clause around it.
func TestInterleavedOrder(t *testing.T) {
	for clause, want := range map[string]string{
		"INTERLEAVE IN PARENT s.Z ON DELETE NO ACTION":   "s.z",
		"INTERLEAVE IN PARENT Z":                         ".z",
		"INTERLEAVE IN Z":                                ".z",
		"INTERLEAVE IN `Parent`":                         ".parent",
		"INTERLEAVE IN PARENT `Order` ON DELETE CASCADE": ".order",
	} {
		require.Equal(t, []string{want}, tableReferences(&metadatapb.TableMetadata{Clauses: []string{clause, "ROW DELETION POLICY (OLDER_THAN(Child, INTERVAL 1 DAY))"}}), clause)
	}
}

// TestCTENames does not take the name of a CTE for the object it hides.
func TestCTENames(t *testing.T) {
	for query, want := range map[string][]string{
		"WITH Z AS (SELECT 1 AS Id) SELECT Id FROM z":                                      nil,
		"WITH Z AS (SELECT Id FROM Z) SELECT Id FROM Z":                                    {".z"},
		"WITH Y AS (SELECT Id FROM Z), Z AS (SELECT Id FROM Y) SELECT Id FROM Z":           {".z"},
		"WITH RECURSIVE Z AS (SELECT 1 AS Id UNION ALL SELECT Id FROM Z) SELECT Id FROM Z": nil,
		"WITH Z AS (SELECT 1 AS Id) SELECT Id FROM s.Z":                                    {"s.z"},
		"SELECT (WITH Z AS (SELECT 1 AS Id) SELECT Id FROM Z) FROM Z":                      {".z"},
		"WITH Z AS (SELECT 1 AS Id) SELECT Id FROM (SELECT Id FROM Z JOIN T USING (Id))":   {".t"},
	} {
		got := references(query)
		slices.Sort(got)
		require.Equal(t, want, slices.Compact(got), query)
	}
	require.Equal(t, script(
		"CREATE VIEW A SQL SECURITY INVOKER AS WITH Z AS (SELECT 1 AS Id) SELECT Id FROM Z",
		"CREATE VIEW Z SQL SECURITY INVOKER AS SELECT a.Id FROM A a",
	), render(t, &metadatapb.DatabaseSchemaMetadata{Schemas: []*metadatapb.SchemaMetadata{{Views: []*metadatapb.ViewMetadata{
		{Name: "A", Definition: "WITH Z AS (SELECT 1 AS Id) SELECT Id FROM Z"},
		{Name: "Z", Definition: "SELECT a.Id FROM A a"},
	}}}}))
}

// TestCallNames does not take a call for the view it shares a name with.
func TestCallNames(t *testing.T) {
	require.Equal(t, script(
		"CREATE VIEW A SQL SECURITY INVOKER AS SELECT ABS(-1) AS X",
		"CREATE VIEW Abs SQL SECURITY INVOKER AS SELECT a.X FROM A a",
	), render(t, &metadatapb.DatabaseSchemaMetadata{Schemas: []*metadatapb.SchemaMetadata{{Views: []*metadatapb.ViewMetadata{
		{Name: "A", Definition: "SELECT ABS(-1) AS X"},
		{Name: "Abs", Definition: "SELECT a.X FROM A a"},
	}}}}))
}

// TestArrayPaths does not take an array of a FROM item for the object it shares
// a name with.
func TestArrayPaths(t *testing.T) {
	require.Equal(t, []string{".t"}, references("SELECT x FROM T AS s, s.Numbers AS x"))
	require.Equal(t, []string{".t"}, references("SELECT x FROM T AS s CROSS JOIN s.Numbers AS x"))
	require.ElementsMatch(t, []string{".t", "s.numbers"}, references("SELECT x FROM T, s.Numbers AS x"))
	require.Equal(t, script(
		"CREATE SCHEMA s",
		"CREATE VIEW A SQL SECURITY INVOKER AS SELECT x FROM T AS s, s.Numbers AS x",
		"CREATE VIEW s.Numbers SQL SECURITY INVOKER AS SELECT x FROM A",
	), render(t, &metadatapb.DatabaseSchemaMetadata{Schemas: []*metadatapb.SchemaMetadata{
		{Views: []*metadatapb.ViewMetadata{{Name: "A", Definition: "SELECT x FROM T AS s, s.Numbers AS x"}}},
		{Name: "s", Views: []*metadatapb.ViewMetadata{{Name: "Numbers", Definition: "SELECT x FROM A"}}},
	}}))
}

// TestGraphReferences reads the graph each form of a graph query names.
func TestGraphReferences(t *testing.T) {
	for _, query := range []string{
		"GRAPH Family MATCH (n) RETURN n.Id AS Id",
		"SELECT Id FROM GRAPH_TABLE(Family MATCH (n) RETURN n.Id AS Id)",
		"SELECT EXISTS { GRAPH Family MATCH (n) } AS HasNodes",
		"SELECT EXISTS { GRAPH Family MATCH (n) RETURN n.Id AS Id } AS HasNodes",
		"SELECT ARRAY { GRAPH Family MATCH (n) RETURN n.Id AS Id } AS Ids",
	} {
		_, err := parser.Parse(query)
		require.NoError(t, err, query)
		require.Contains(t, references(query), ".family", query)
	}
}

// TestReferences reads names from a statement the parser refuses by its tokens.
func TestReferences(t *testing.T) {
	require.Subset(t, references("SELECT 1 FROM FROM `s`.`T` u"), []string{".t", "s.t", ".u"})
	require.ElementsMatch(t, []string{"s.t", ".f()"}, references("SELECT F(x) FROM s.T"))
	require.Subset(t, references("SELECT s.F(x) FROM FROM T"), []string{"s.f()", ".t"})
	require.Equal(t, []string{"s.f()"}, references("SELECT s.F(1)"))
}

func TestQuoteIdentifier(t *testing.T) {
	for name, want := range map[string]string{
		"Id": "Id", "_a1": "_a1", "1a": "`1a`", "a b": "`a b`", "select": "`select`", "At": "`At`", "within": "`within`",
		"a`b": "`a\\`b`", `a\b`: "`a\\\\b`", "": "``", "é": "`é`",
	} {
		require.Equal(t, want, QuoteIdentifier(name), name)
	}
}

func TestFunctionStatement(t *testing.T) {
	require.Equal(t, "CREATE FUNCTION s.F(x INT64, y STRING DEFAULT 'a') RETURNS INT64 SQL SECURITY INVOKER AS (x)", Function{
		Schema: "s", Name: "F", Parameters: []Parameter{{Name: "x", Type: "INT64"}, {Name: "y", Type: "STRING", Default: "'a'"}}, ReturnType: "INT64", Body: "x",
	}.Statement())
	require.Equal(t, "CREATE FUNCTION F() RETURNS INT64 NOT DETERMINISTIC LANGUAGE REMOTE OPTIONS (endpoint='e')", Function{
		Name: "F", ReturnType: "INT64", Options: []string{"endpoint='e'"},
	}.Statement())
}
