package review

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bytebase/omni/enginetest/simulate"
	mysqlcatalog "github.com/bytebase/omni/mysql/catalog"
	"github.com/bytebase/omni/review"
	"github.com/bytebase/omni/review/walk"
	"github.com/bytebase/omni/review/walk/walktest"
)

// TestWalkSimulation holds MySQL's WALK_THROUGH to mysql/catalog's
// simulate.tsv, programs/simulate.tsv, queries/simulate.tsv and their
// mysql84/ copies offline: each fixture is built once in the in-memory
// catalog, and every row is checked with no server started.
func TestWalkSimulation(t *testing.T) {
	same := (&mysqlEngine{fold: false}).Same
	for _, suite := range []struct {
		name     string
		path     string
		version  string
		minFound int
	}{
		// Most refusals it misses are a syntax finding instead: an unknown
		// collation (1273), and text the parser refuses (1064, 1504). The
		// rest are on what a schema doesn't show, a tablespace's state (1813,
		// 3510), a server's plugin, engine or SRID (1128, 1178, 3548) and
		// another database (1049, 1050, 3730), or come after a name the sync
		// can't vouch for: an index a foreign key may have made (1283, 1687).
		{"ddl", filepath.Join("..", "catalog", "testdata", "simulate.tsv"), "", 3728},
		// Also a function the sync can't rule out (1305) and another
		// release's variable (1193).
		{"programs", filepath.Join("..", "catalog", "testdata", "programs", "simulate.tsv"), "", 331},
		// compat.tsv's queries in a view on one_table@column.
		{"queries", filepath.Join("..", "catalog", "testdata", "queries", "simulate.tsv"), "", 256},
		{"mysql84", filepath.Join("..", "catalog", "testdata", "mysql84", "simulate.tsv"), "8.4.13", 3735},
		{"mysql84_programs", filepath.Join("..", "catalog", "testdata", "mysql84", "programs", "simulate.tsv"), "8.4.13", 331},
		{"mysql84_queries", filepath.Join("..", "catalog", "testdata", "mysql84", "queries", "simulate.tsv"), "8.4.13", 256},
	} {
		t.Run(suite.name, func(t *testing.T) {
			res := walktest.CheckSimulation(t, walktest.Simulation{
				Path:     suite.path,
				Fixtures: filepath.Join("..", "catalog", "testdata", "fixtures"),
				Setup: func(t testing.TB, fx simulate.Fixture) walktest.SimFixture {
					return mysqlSimFixture(t, fx, suite.version)
				},
				Codes: walkErrors,
				Same:  same,
			})
			if res.Found < suite.minFound {
				t.Errorf("%s recall regressed: got %d/%d, want at least %d", suite.name, res.Found, res.Refused, suite.minFound)
			}
		})
	}
}

func mysqlSimFixture(t testing.TB, fx simulate.Fixture, version string) walktest.SimFixture {
	t.Helper()
	const simDB = "simulation"
	c, err := mysqlcatalog.LoadSQL("CREATE DATABASE " + simDB + " DEFAULT CHARSET=utf8mb4;\nUSE " + simDB + ";\n" + fx.SQL)
	if err != nil {
		t.Fatalf("mysql catalog failed to load fixture %s: %v", fx.Name, err)
	}
	target := review.Target{
		Schema:              c.DatabaseMetadata(simDB),
		LowerCaseTableNames: 0,
		ForeignKeyChecks:    review.SwitchOn,
		EngineVersion:       version,
	}
	objects := mysqlCatalogInventory(c, simDB)
	return walktest.SimFixture{
		Objects: objects,
		Report: func(t testing.TB, stmt string) *walktest.Finding {
			t.Helper()
			if strings.TrimSpace(stmt) == "" {
				return nil
			}
			result, err := Review(context.Background(), stmt, review.Options{Rules: []review.Rule{review.WalkThrough}}, []review.Target{target})
			if err != nil {
				t.Fatalf("Review: %v", err)
			}
			var out *walktest.Finding
			for _, f := range result.Findings {
				if err := review.CheckCodes(f); err != nil {
					t.Error(err)
				}
				switch f.Rule {
				case review.Syntax:
					return nil
				case review.WalkThrough:
					if out != nil {
						t.Errorf("more than one finding: %q and %q", out.Message, f.Message)
					}
					out = &walktest.Finding{Statement: f.Statement, Message: f.Message}
				}
			}
			return out
		},
		Violation: func(t testing.TB, stmt string) *walk.Violation {
			t.Helper()
			stmts, syntax := parse(stmt, statementRanges(stmt))
			if syntax != nil {
				t.Fatalf("syntax: %s", syntax.Message)
			}
			v, err := walkThrough(context.Background(), stmt, stmts, target)
			if err != nil || v == nil {
				t.Fatalf("no violation for a statement Review reports on (%v):\n%s", err, stmt)
			}
			return v
		},
	}
}

func mysqlCatalogInventory(c *mysqlcatalog.Catalog, dbName string) []walktest.Object {
	db := c.GetDatabase(dbName)
	if db == nil {
		return nil
	}
	objects := []walktest.Object{{Key: walk.Key{Space: spaceDatabase, Name: db.Name}}}
	for _, tbl := range db.Tables {
		if tbl.Temporary {
			continue
		}
		objects = append(objects, walktest.Object{
			Key:  walk.Key{Space: spaceRelation, Parent: walk.Path(db.Name), Name: tbl.Name},
			Kind: relTable,
		})
		for _, col := range tbl.Columns {
			objects = append(objects, walktest.Object{
				Key: walk.Key{Space: spaceColumn, Parent: walk.Path(db.Name, tbl.Name), Name: col.Name},
			})
		}
		for _, idx := range tbl.Indexes {
			name := idx.Name
			if idx.Primary {
				name = "PRIMARY"
			}
			objects = append(objects, walktest.Object{
				Key: walk.Key{Space: spaceIndex, Parent: walk.Path(db.Name, tbl.Name), Name: name},
			})
		}
		for _, con := range tbl.Constraints {
			switch con.Type {
			case mysqlcatalog.ConForeignKey:
				objects = append(objects,
					walktest.Object{Key: walk.Key{Space: spaceForeignKey, Parent: walk.Path(db.Name), Name: con.Name}},
					walktest.Object{Key: walk.Key{Space: spaceTableForeignKey, Parent: walk.Path(db.Name, tbl.Name), Name: con.Name}},
				)
			case mysqlcatalog.ConCheck:
				objects = append(objects,
					walktest.Object{Key: walk.Key{Space: spaceCheckConstraint, Parent: walk.Path(db.Name, tbl.Name), Name: con.Name}},
				)
			}
		}
	}
	for _, v := range db.Views {
		objects = append(objects, walktest.Object{
			Key:  walk.Key{Space: spaceRelation, Parent: walk.Path(db.Name), Name: v.Name},
			Kind: relView,
		})
	}
	for _, tr := range db.Triggers {
		objects = append(objects, walktest.Object{Key: walk.Key{Space: spaceTrigger, Parent: walk.Path(db.Name), Name: tr.Name}})
	}
	for _, p := range db.Procedures {
		objects = append(objects, walktest.Object{Key: walk.Key{Space: spaceProcedure, Parent: walk.Path(db.Name), Name: p.Name}})
	}
	for _, f := range db.Functions {
		objects = append(objects, walktest.Object{Key: walk.Key{Space: spaceFunction, Parent: walk.Path(db.Name), Name: f.Name}})
	}
	for _, ev := range db.Events {
		objects = append(objects, walktest.Object{Key: walk.Key{Space: spaceEvent, Parent: walk.Path(db.Name), Name: ev.Name}})
	}
	return objects
}
