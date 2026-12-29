package deparse

import (
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/testing/protocmp"

	metadatapb "github.com/bytebase/omni/metadata"
)

// synced is what a sync reads of the database ddl states.
func synced() *metadatapb.DatabaseSchemaMetadata {
	return &metadatapb.DatabaseSchemaMetadata{Name: "db", Schemas: []*metadatapb.SchemaMetadata{
		{
			Tables: []*metadatapb.TableMetadata{
				{Name: "A", Indexes: []*metadatapb.IndexMetadata{{Name: "PRIMARY_KEY", Primary: true}, {Name: "ByB"}}},
				{Name: "B"},
			},
			Views: []*metadatapb.ViewMetadata{{Name: "V", Definition: "SELECT 1 AS x"}},
		},
		{Name: "sales", Tables: []*metadatapb.TableMetadata{{Name: "T"}}},
	}}
}

var ddl = []string{
	"ALTER DATABASE db SET OPTIONS (default_leader = 'us-central1')",
	"CREATE SCHEMA sales",
	"CREATE SCHEMA empty",
	"CREATE SEQUENCE sales.Ids BIT_REVERSED_POSITIVE",
	"CREATE FUNCTION F(x INT64) RETURNS INT64 AS (x)",
	"CREATE TABLE A (\n  Id INT64,\n) PRIMARY KEY(Id)",
	"CREATE INDEX ByB ON A(Id)",
	"CREATE TABLE sales.T (\n  Id INT64,\n) PRIMARY KEY(Id)",
	"CREATE TABLE B (\n  Id INT64,\n) PRIMARY KEY(Id)",
	"ALTER TABLE A ADD CONSTRAINT FK FOREIGN KEY(Id) REFERENCES B(Id)",
	"CREATE VIEW V SQL SECURITY INVOKER AS SELECT 1 AS x",
	"CREATE ROLE reader",
	"GRANT SELECT ON TABLE A TO ROLE reader",
	"CREATE FLYING CARPET c ON TABLE A",
	"FROBNICATE `unterminated",
}

func script(statements ...string) string { return strings.Join(statements, ";\n") + ";\n" }

func render(t *testing.T, metadata *metadatapb.DatabaseSchemaMetadata) string {
	t.Helper()
	text, err := DatabaseDefinition(metadata)
	require.NoError(t, err)
	return text
}

func TestDatabaseDefinition(t *testing.T) {
	metadata := synced()
	AttachStatements(metadata, ddl)
	require.Equal(t, script(ddl...), render(t, metadata))

	want := synced()
	want.Schemas[0].Tables[0].CreateOptions = ddl[5]
	want.Schemas[0].Tables[0].Indexes[1].Definition = ddl[6]
	want.Schemas[0].Tables[1].CreateOptions = ddl[8]
	want.Schemas[0].Views[0].CreateStatement = ddl[10]
	want.Schemas[0].Functions = []*metadatapb.FunctionMetadata{{Name: "F", Definition: ddl[4]}}
	want.Schemas[1].Tables[0].CreateOptions = ddl[7]
	want.Schemas = []*metadatapb.SchemaMetadata{want.Schemas[0], {Name: "empty"}, want.Schemas[1]}
	want.Statements = []*metadatapb.StatementMetadata{
		{ObjectType: "DATABASE", Name: "db", Statement: ddl[0]},
		{ObjectType: "SCHEMA", Schema: "sales", Statement: ddl[1]},
		{ObjectType: "SCHEMA", Schema: "empty", Statement: ddl[2]},
		{ObjectType: "SEQUENCE", Schema: "sales", Name: "Ids", Statement: ddl[3]},
		{ObjectType: "FUNCTION", Name: "F"},
		{ObjectType: "TABLE", Name: "A"},
		{ObjectType: "INDEX", Name: "ByB"},
		{ObjectType: "TABLE", Schema: "sales", Name: "T"},
		{ObjectType: "TABLE", Name: "B"},
		{ObjectType: "TABLE", Name: "A", Statement: ddl[9]},
		{ObjectType: "VIEW", Name: "V"},
		{ObjectType: "ROLE", Name: "reader", Statement: ddl[11]},
		{Statement: ddl[12]},
		{Statement: ddl[13]},
		{Statement: ddl[14]},
	}
	require.Empty(t, cmp.Diff(want, metadata, protocmp.Transform()))
}

// TestStatementOfWhatTheSyncDidNotRead keeps a statement whose object the
// INFORMATION_SCHEMA did not list.
func TestStatementOfWhatTheSyncDidNotRead(t *testing.T) {
	statements := []string{
		"CREATE TABLE Hidden (\n  Id INT64,\n) PRIMARY KEY(Id)",
		"CREATE VECTOR INDEX Unlisted ON Hidden(Id)",
		"CREATE SEQUENCE elsewhere.Ids OPTIONS (sequence_kind = 'bit_reversed_positive')",
		"ALTER TABLE Hidden ADD SYNONYM Other",
	}
	metadata := &metadatapb.DatabaseSchemaMetadata{}
	AttachStatements(metadata, statements)
	require.Equal(t, script(statements...), render(t, metadata))
}

func TestNarrowedMetadata(t *testing.T) {
	without := func(indexes ...int) string {
		var kept []string
		for i, statement := range ddl {
			if !slices.Contains(indexes, i) {
				kept = append(kept, statement)
			}
		}
		return script(kept...)
	}
	for _, test := range []struct {
		name   string
		narrow func(*metadatapb.DatabaseSchemaMetadata)
		want   string
	}{
		{"a table goes with its index and its ALTER", func(m *metadatapb.DatabaseSchemaMetadata) { m.Schemas[0].Tables = m.Schemas[0].Tables[1:] }, without(5, 6, 9)},
		{"a skipped table does too", func(m *metadatapb.DatabaseSchemaMetadata) { m.Schemas[0].Tables[0].SkipDump = true }, without(5, 6, 9)},
		{"an index", func(m *metadatapb.DatabaseSchemaMetadata) {
			m.Schemas[0].Tables[0].Indexes = m.Schemas[0].Tables[0].Indexes[:1]
		}, without(6)},
		{"a view", func(m *metadatapb.DatabaseSchemaMetadata) { m.Schemas[0].Views = nil }, without(10)},
		{"a skipped view", func(m *metadatapb.DatabaseSchemaMetadata) { m.Schemas[0].Views[0].SkipDump = true }, without(10)},
		{"a skipped function", func(m *metadatapb.DatabaseSchemaMetadata) { m.Schemas[0].Functions[0].SkipDump = true }, without(4)},
		{"a schema goes with everything in it", func(m *metadatapb.DatabaseSchemaMetadata) { m.Schemas = m.Schemas[:2] }, without(1, 3, 7)},
		{"a skipped schema does too", func(m *metadatapb.DatabaseSchemaMetadata) { m.Schemas[2].SkipDump = true }, without(1, 3, 7)},
	} {
		t.Run(test.name, func(t *testing.T) {
			metadata := synced()
			AttachStatements(metadata, ddl)
			test.narrow(metadata)
			require.Equal(t, test.want, render(t, metadata))
		})
	}
}

func TestMissingStatement(t *testing.T) {
	for _, test := range []struct {
		drop int
		want string
	}{
		{5, "table A"}, {6, "index ByB"}, {7, "table sales.T"}, {10, "view V"},
	} {
		metadata := synced()
		AttachStatements(metadata, slices.Concat(ddl[:test.drop], ddl[test.drop+1:]))
		_, err := DatabaseDefinition(metadata)
		require.EqualError(t, err, test.want+": its statement is not in the metadata")
	}

	// A statement lost after the sync.
	metadata := synced()
	AttachStatements(metadata, ddl)
	metadata.Schemas[0].Functions[0].Definition = ""
	_, err := DatabaseDefinition(metadata)
	require.EqualError(t, err, "function F: its statement is not in the metadata")
	metadata = synced()
	AttachStatements(metadata, ddl)
	metadata.Statements[3].Statement = ""
	_, err = DatabaseDefinition(metadata)
	require.EqualError(t, err, "sequence sales.Ids: its statement is not in the metadata")
}

func TestForeignKeysBeforeTheirTable(t *testing.T) {
	first := "CREATE TABLE First (\n  Id INT64,\n  `Constraint` ARRAY<STRUCT<a INT64, b INT64>>,\n" +
		"  FOREIGN KEY(Id) REFERENCES First(Id),\n" +
		"  CONSTRAINT `To, Last` FOREIGN KEY(Id, `Constraint`) REFERENCES `last`(Id, X) ON DELETE CASCADE,\n" +
		"  CONSTRAINT Known CHECK(Id IN (1, 2) AND 'FOREIGN KEY(' != ''),\n) PRIMARY KEY(Id)"
	last := "CREATE TABLE Last (\n  Id INT64,\n  CONSTRAINT Back FOREIGN KEY(Id) REFERENCES First(Id),\n  CONSTRAINT Own FOREIGN KEY(Id) REFERENCES Last(Id)\n) PRIMARY KEY(Id)"
	metadata := &metadatapb.DatabaseSchemaMetadata{Schemas: []*metadatapb.SchemaMetadata{{
		Tables: []*metadatapb.TableMetadata{{Name: "First"}, {Name: "Last"}},
	}}}
	AttachStatements(metadata, []string{first, last, "CREATE ROLE r"})
	require.Equal(t, script(
		"CREATE TABLE First (\n  Id INT64,\n  `Constraint` ARRAY<STRUCT<a INT64, b INT64>>,\n"+
			"  CONSTRAINT Known CHECK(Id IN (1, 2) AND 'FOREIGN KEY(' != ''),\n) PRIMARY KEY(Id)",
		last,
		"CREATE ROLE r",
		"ALTER TABLE First ADD FOREIGN KEY(Id) REFERENCES First(Id)",
		"ALTER TABLE First ADD CONSTRAINT `To, Last` FOREIGN KEY(Id, `Constraint`) REFERENCES `last`(Id, X) ON DELETE CASCADE",
	), render(t, metadata))
}

func TestReadHead(t *testing.T) {
	for statement, want := range map[string]head{
		"CREATE UNIQUE NULL_FILTERED INDEX s.I ON s.T(x)":   {true, "INDEX", "s", "I"},
		"CREATE SEARCH INDEX I ON T(x)":                     {true, "INDEX", "", "I"},
		"CREATE VECTOR INDEX I ON T(x) WHERE x IS NOT NULL": {true, "INDEX", "", "I"},
		"create or replace view `s`.`V w` AS SELECT 1":      {true, "VIEW", "s", "V w"},
		"CREATE TABLE all.table (\n  Id INT64,\n)":          {true, "TABLE", "all", "table"},
		"CREATE CHANGE STREAM `for` FOR ALL":                {true, "CHANGE STREAM", "", "for"},
		"CREATE PROPERTY GRAPH G NODE TABLES(T)":            {true, "PROPERTY GRAPH", "", "G"},
		"CREATE LOCALITY GROUP g":                           {true, "LOCALITY GROUP", "", "g"},
		"CREATE PROTO BUNDLE (a.b.C)":                       {true, "PROTO BUNDLE", "", ""},
		"CREATE ROLE view":                                  {true, "ROLE", "", "view"},
		"CREATE SCHEMA `all`":                               {true, "SCHEMA", "all", ""},
		"ALTER INDEX I SET OPTIONS (x = 1)":                 {false, "INDEX", "", "I"},
		"CREATE ROW POLICY p ON TABLE T":                    {},
		"CREATE THING (TABLE T)":                            {},
		"GRANT SELECT ON TABLE T TO ROLE r":                 {},
		"ANALYZE":                                           {},
		"":                                                  {},
	} {
		require.Equal(t, want, readHead(statement), statement)
	}
}

// TestCutStatements reads statements that end anywhere: none may panic, and one
// that is not a whole CREATE TABLE is written as it is.
func TestCutStatements(t *testing.T) {
	const statement = "CREATE TABLE `s`.T (Id INT64, CONSTRAINT a FOREIGN KEY (Id) REFERENCES s.U (Id)) PRIMARY KEY (Id)"
	for end := 1; end < len(statement); end++ {
		metadata := &metadatapb.DatabaseSchemaMetadata{}
		AttachStatements(metadata, []string{statement[:end], "CREATE TABLE (" + statement[:end]})
		require.Equal(t, script(statement[:end], "CREATE TABLE ("+statement[:end]), render(t, metadata))
		splitForeignKeys(statement[:end])
	}
}
