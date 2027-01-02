package deparse

import (
	"testing"

	"github.com/stretchr/testify/require"

	metadatapb "github.com/bytebase/omni/metadata"
)

// TestDependencyOrder holds the order of views: each comes after the ones it
// reads, and a column or a CTE with the name of a view is no such one.
func TestDependencyOrder(t *testing.T) {
	for _, tc := range []struct {
		name                string
		a, z, first, second string
	}{
		{name: "a dataset", a: "SELECT * FROM d.z_view", z: "SELECT 1 AS x", first: "z_view", second: "a_view"},
		{name: "one pair of backquotes", a: "SELECT * FROM `p.d.z_view`", z: "SELECT 1 AS x", first: "z_view", second: "a_view"},
		{name: "another project", a: "SELECT * FROM q.d.z_view", z: "SELECT * FROM p.d.a_view", first: "a_view", second: "z_view"},
		{name: "another case", a: "SELECT * FROM d.Z_VIEW", z: "SELECT 1 AS x", first: "z_view", second: "a_view"},
		{name: "no dataset", a: "SELECT 1 FROM base, z_view", z: "SELECT 1 AS x", first: "z_view", second: "a_view"},
		{name: "a subquery", a: "SELECT (SELECT MAX(x) FROM z_view) AS m", z: "SELECT 1 AS x", first: "z_view", second: "a_view"},
		{name: "a column after a comma", a: "SELECT 1 AS x, z_view FROM d.base", z: "SELECT * FROM d.a_view", first: "a_view", second: "z_view"},
		{name: "a column after FROM", a: "SELECT EXTRACT(YEAR FROM z_view) AS y FROM d.base", z: "SELECT * FROM d.a_view", first: "a_view", second: "z_view"},
		{name: "a column of an alias named as the dataset", a: "SELECT d.z_view FROM d.base AS d", z: "SELECT * FROM d.a_view", first: "a_view", second: "z_view"},
		{name: "a CTE", a: "WITH z_view AS (SELECT 1 AS x) SELECT * FROM z_view", z: "SELECT * FROM d.a_view", first: "a_view", second: "z_view"},
		{name: "a CTE of a subquery", a: "SELECT * FROM (WITH z_view AS (SELECT 1 AS x) SELECT * FROM z_view), z_view", z: "SELECT 1 AS x", first: "z_view", second: "a_view"},
		{name: "a CTE that reads the view of its name", a: "WITH z_view AS (SELECT * FROM z_view) SELECT * FROM z_view", z: "SELECT 1 AS x", first: "z_view", second: "a_view"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			definitions := map[string]string{"a_view": tc.a, "z_view": tc.z}
			var want string
			for _, name := range []string{tc.first, tc.second} {
				want += "CREATE VIEW " + name + "\nAS " + definitions[name] + ";\n\n"
			}
			require.Equal(t, want, DatabaseDefinition("p", &metadatapb.DatabaseSchemaMetadata{
				Name: "d",
				Schemas: []*metadatapb.SchemaMetadata{{Views: []*metadatapb.ViewMetadata{
					{Name: "a_view", Definition: tc.a}, {Name: "z_view", Definition: tc.z},
				}}},
			}))
		})
	}
}

// TestReferences holds the forms of a routine's call, which no view of
// TestDependencyOrder has.
func TestReferences(t *testing.T) {
	for _, tc := range []struct {
		project, stmt       string
		relations, routines []string
	}{
		{"p", "CREATE VIEW v AS SELECT d.f(1), `p.d.g`(2), `p`.d.h(3), SAFE.d.i(4), other.j(5), q.d.k(8), ABS(6) FROM d.tf(7)", []string{"v"}, []string{"tf", "f", "g", "h", "i"}},
		{"p", "CREATE PROCEDURE p() BEGIN DECLARE b INT64; CALL d.q(1, b); SET b = d.f(1); END", nil, []string{"q", "f"}},
		{"my-p", "SELECT * FROM my-p.d.a, `my-p`.d.b, other-p.d.c", []string{"a", "b"}, nil},
		{"example.com:p", "SELECT * FROM `example.com:p.d.a`, `example.com:q.d.b`", []string{"a"}, nil},
	} {
		relations, routines := references(tc.project, "d", tc.stmt)
		require.ElementsMatch(t, tc.relations, relations, tc.stmt)
		require.ElementsMatch(t, tc.routines, routines, tc.stmt)
	}
}

// TestRoutineNamedAsView holds that a function and a view that share a name are
// two objects.
func TestRoutineNamedAsView(t *testing.T) {
	a, z := "CREATE FUNCTION a() AS ((SELECT x FROM d.z))", "CREATE FUNCTION z() AS (d.a())"
	require.Equal(t, "CREATE VIEW z\nAS SELECT 1 AS x;\n\n"+a+";\n\n"+z+";\n\n", DatabaseDefinition("p", &metadatapb.DatabaseSchemaMetadata{
		Name: "d",
		Schemas: []*metadatapb.SchemaMetadata{{
			Functions: []*metadatapb.FunctionMetadata{{Name: "a", Definition: a}, {Name: "z", Definition: z}},
			Views:     []*metadatapb.ViewMetadata{{Name: "z", Definition: "SELECT 1 AS x"}},
		}},
	}))
}

// TestTableNamedAsViewInAnotherCase holds that a view that reads the table Z does
// not read the view z.
func TestTableNamedAsViewInAnotherCase(t *testing.T) {
	require.Equal(t, "CREATE TABLE Z;\n\nCREATE VIEW a_view\nAS SELECT * FROM d.Z;\n\nCREATE VIEW z\nAS SELECT * FROM d.a_view;\n\n", DatabaseDefinition("p", &metadatapb.DatabaseSchemaMetadata{
		Name: "d",
		Schemas: []*metadatapb.SchemaMetadata{{
			Tables: []*metadatapb.TableMetadata{{Name: "Z"}},
			Views:  []*metadatapb.ViewMetadata{{Name: "a_view", Definition: "SELECT * FROM d.Z"}, {Name: "z", Definition: "SELECT * FROM d.a_view"}},
		}},
	}))
}

func TestCaseInsensitiveDataset(t *testing.T) {
	require.Equal(t, "CREATE VIEW z_view\nAS SELECT 1 AS x;\n\nCREATE VIEW a_view\nAS SELECT * FROM D.Z_view;\n\n", DatabaseDefinition("p", &metadatapb.DatabaseSchemaMetadata{
		Name: "d",
		Schemas: []*metadatapb.SchemaMetadata{{
			Views: []*metadatapb.ViewMetadata{{Name: "a_view", Definition: "SELECT * FROM D.Z_view"}, {Name: "z_view", Definition: "SELECT 1 AS x"}},
		}},
	}))
}
