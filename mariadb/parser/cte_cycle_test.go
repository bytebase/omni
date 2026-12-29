package parser

import (
	"slices"
	"testing"

	"github.com/bytebase/omni/mariadb/ast"
)

const cycleCTE = "c(n, m) AS (SELECT 1, 2 UNION ALL SELECT n+1, m FROM c WHERE n<3) CYCLE n, m RESTRICT"
const cycleQuery = "WITH RECURSIVE " + cycleCTE + ", d AS (SELECT * FROM c) SELECT * FROM d"

func TestCTECycle(t *testing.T) {
	list, err := Parse(cycleQuery)
	if err != nil {
		t.Fatal(err)
	}
	ctes := list.Items[0].(*ast.SelectStmt).CTEs
	if len(ctes) != 2 || !slices.Equal(ctes[0].CycleColumns, []string{"n", "m"}) || len(ctes[1].CycleColumns) != 0 {
		t.Fatalf("unexpected cycle columns: %+v", ctes)
	}
	if loc := ctes[0].Loc; cycleQuery[loc.Start:loc.End] != cycleCTE {
		t.Errorf("CTE range = %+v", loc)
	}
}

func TestCTECycleOracle(t *testing.T) {
	o := startMariaDB(t)
	for _, sql := range []string{
		cycleQuery,
		"WITH RECURSIVE c(n) AS (SELECT 1 UNION ALL SELECT n+1 FROM c WHERE n<3) CYCLE n RESTRICT SELECT * FROM c",
		"WITH c(n) AS (SELECT 1) CYCLE n RESTRICT SELECT * FROM c",
		"WITH RECURSIVE c(n) AS (SELECT 1) CYCLE n SELECT * FROM c",
		"WITH RECURSIVE c(n) AS (SELECT 1) CYCLE RESTRICT SELECT * FROM c",
		"WITH RECURSIVE c(n) AS (SELECT 1) CYCLE n, RESTRICT SELECT * FROM c",
	} {
		want := o.prepareAccepts(t, sql)
		_, err := Parse(sql)
		if (err == nil) != want {
			t.Errorf("%q: MariaDB accepts=%v, Parse returned %v", sql, want, err)
		}
	}
}
