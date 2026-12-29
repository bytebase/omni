package driver

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5/pgconn"
	"google.golang.org/protobuf/testing/protocmp"

	"github.com/bytebase/omni/analysis"
	crrawanalysis "github.com/bytebase/omni/cockroachdb/analysis"
	"github.com/bytebase/omni/cockroachdb/internal/testcontainer"
	"github.com/bytebase/omni/driver"
	metadatapb "github.com/bytebase/omni/metadata"
)

// TestDriverOnOldestRelease runs on CockroachDB 24.1.0, the oldest release
// Bytebase supports, what the driver reads from a server and the statements
// omni writes for one outside a schema's definition: the instance and
// database syncs of testdata/corpus.sql, the owner and activity reads, the
// dump of testdata/dump/corpus.sql restored on 24.1 (one taken on 24.1 and
// one taken on the pinned 25.2), EXPLAIN of a query corpus in every format
// Session.Query plans in, CountAffectedRows's estimate of each DML statement
// of the corpus, and the CREATE DATABASE script.
//
// driverGaps lists every way one fails. It is the audit's result, not a way
// to pass: a failure that is not listed fails, and so does an entry that no
// longer holds.
func TestDriverOnOldestRelease(t *testing.T) {
	ctx := context.Background()
	version := testcontainer.ServerVersion(t, testcontainer.V241)
	check := &driverGapCheck{top: t.Name(), judged: map[string]bool{}}
	open := func(t *testing.T, role string) *Driver {
		t.Helper()
		db := testcontainer.OpenRole(t, role)
		t.Cleanup(func() { _ = db.Close() })
		return &Driver{db: db, databaseName: testcontainer.Database(t), engineVersion: testcontainer.ServerVersion(t, role)}
	}

	corpus, err := os.ReadFile(filepath.Join("testdata", "corpus.sql"))
	if err != nil {
		t.Fatal(err)
	}
	setup := open(t, testcontainer.V241)
	for _, stmt := range crrawanalysis.Split(string(corpus) + oldestQueryTables) {
		if strings.TrimSpace(stmt) == "" {
			continue
		}
		_, err := setup.db.ExecContext(ctx, stmt)
		var pgErr *pgconn.PgError
		switch {
		case strings.HasPrefix(stmt, "COMMENT ON TYPE "):
			// 24.1's grammar has no COMMENT ON TYPE.
			if !errors.As(err, &pgErr) || pgErr.Code != "42601" {
				t.Fatalf("24.1 answers %v to %s, not the syntax error it records", err, stmt)
			}
		case err != nil:
			t.Fatalf("24.1 refuses %s: %v", stmt, err)
		}
	}

	t.Run("sync_instance", func(t *testing.T) {
		instance, err := open(t, testcontainer.V241).SyncInstance(ctx)
		if err == nil && instance.Version != version {
			err = fmt.Errorf("SyncInstance reads version %q, want %q", instance.Version, version)
		}
		check.judge(t, err)
	})
	t.Run("sync_database", func(t *testing.T) {
		_, err := open(t, testcontainer.V241).SyncDatabase(ctx)
		check.judge(t, err)
	})
	t.Run("owner", func(t *testing.T) {
		_, err := open(t, testcontainer.V241).GetCurrentDatabaseOwner(ctx)
		check.judge(t, err)
	})
	t.Run("activity", func(t *testing.T) {
		_, err := open(t, testcontainer.V241).Activity(ctx, "omni-oldest-idle")
		check.judge(t, err)
	})

	t.Run("explain", func(t *testing.T) {
		d := open(t, testcontainer.V241)
		// A plan states its statistics' age; fresh ones read 0 seconds in
		// every recording.
		mustExec(t, d.db, analyzeQueryTables)
		session, err := d.Session(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer session.Close()
		for _, q := range oldestQueries {
			for _, format := range ExplainFormats() {
				t.Run(q.name+"/"+format.String(), func(t *testing.T) {
					results, err := session.Query(ctx, q.statement, driver.QueryOptions{Explain: true, ExplainFormat: format})
					switch {
					case err != nil:
					case len(results) != 1:
						err = fmt.Errorf("%d results, want 1", len(results))
					case results[0].Err != nil:
						err = results[0].Err
					case results[0].Plan == nil:
						err = errors.New("the result carries no plan")
					}
					check.judge(t, err)
				})
			}
		}
	})

	t.Run("count_affected_rows", func(t *testing.T) {
		d := open(t, testcontainer.V241)
		mustExec(t, d.db, analyzeQueryTables)
		for _, q := range oldestQueries {
			if !q.dml {
				continue
			}
			t.Run(q.name, func(t *testing.T) {
				_, err := d.CountAffectedRows(ctx, q.statement)
				check.judge(t, err)
			})
		}
	})

	t.Run("dump", func(t *testing.T) {
		dumpCorpus, err := os.ReadFile(filepath.Join("testdata", "dump", "corpus.sql"))
		if err != nil {
			t.Fatal(err)
		}
		dumped := map[string]string{}
		synced := map[string]*metadatapb.DatabaseSchemaMetadata{}
		for _, role := range []string{testcontainer.Default, testcontainer.V241} {
			d := &Driver{db: testcontainer.OpenDatabase(t, role, "dump"), databaseName: "dump", engineVersion: testcontainer.ServerVersion(t, role)}
			execScript(t, d.db, string(dumpCorpus))
			m, err := d.SyncDatabase(ctx)
			if err != nil {
				t.Fatal(err)
			}
			var out bytes.Buffer
			if err := d.Dump(ctx, &out, m); err != nil {
				t.Fatal(err)
			}
			dumped[role], synced[role] = out.String(), m
			_ = d.db.Close()
		}
		for _, role := range []string{testcontainer.V241, testcontainer.Default} {
			t.Run("from_"+testcontainer.ServerVersion(t, role), func(t *testing.T) {
				d := &Driver{db: testcontainer.OpenDatabase(t, testcontainer.V241, "dump"), databaseName: "dump", engineVersion: version}
				defer d.db.Close()
				mustExec(t, d.db, "DROP SCHEMA app CASCADE")
				var failures []string
				for _, stmt := range crrawanalysis.Split(dumped[role]) {
					if strings.TrimSpace(stmt) == "" {
						continue
					}
					if _, err := d.db.ExecContext(ctx, stmt); err != nil {
						failures = append(failures, fmt.Sprintf("%v\n%s", err, strings.TrimSpace(stmt)))
					}
				}
				after, err := d.SyncDatabase(ctx)
				if err != nil {
					t.Fatal(err)
				}
				var diff string
				if len(failures) == 0 {
					diff = cmp.Diff(synced[testcontainer.V241], after, protocmp.Transform())
				}
				check.judgeAll(t, failures, diff)
			})
		}
	})

	t.Run("create_database", func(t *testing.T) {
		d := open(t, testcontainer.V241)
		mustExec(t, d.db, "CREATE ROLE oldest_owner")
		for _, request := range []analysis.CreateDatabaseRequest{
			{Name: "oldest_created", CharacterSet: "UTF8", Owner: "oldest_owner"},
			{Name: "oldest_collated", CharacterSet: "UTF8", Collation: "C.UTF-8", Owner: "oldest_owner"},
		} {
			t.Run(request.Name, func(t *testing.T) {
				_, script, err := crrawanalysis.Engine.CreateDatabase(request)
				if err != nil {
					t.Fatal(err)
				}
				_, err = d.Execute(ctx, script, driver.ExecuteOptions{CreateDatabase: true})
				if err == nil {
					var owner string
					err = d.db.QueryRowContext(ctx, "SELECT owner FROM [SHOW DATABASES] WHERE database_name = '"+request.Name+"'").Scan(&owner)
					if err == nil && owner != request.Owner {
						err = fmt.Errorf("the database's owner is %q, want %q", owner, request.Owner)
					}
				}
				check.judge(t, err)
			})
		}
	})

	if !strings.Contains(testRunFlag(), "/") {
		check.done(t)
	}
}

// oldestQueryTables adds to testdata/corpus.sql a table whose DELETE plans
// as a delete range, which has no row estimate of its own.
const oldestQueryTables = `
CREATE TABLE app.big (id INT8 PRIMARY KEY);
INSERT INTO app.big SELECT generate_series(1, 100);
ANALYZE app.big;
`

// analyzeQueryTables collects statistics on the tables oldestQueries read.
const analyzeQueryTables = "ANALYZE app.customer; ANALYZE app.orders; ANALYZE app.big;"

// oldestQueries is the query corpus TestDriverOnOldestRelease plans, on
// testdata/corpus.sql. dml marks a statement CountAffectedRows estimates.
var oldestQueries = []struct {
	name, statement string
	dml             bool
}{
	{name: "point", statement: "SELECT * FROM app.customer WHERE id = 1"},
	{name: "join_group", statement: "SELECT c.name, sum(o.amount) FROM app.customer AS c JOIN app.orders AS o ON o.customer_id = c.id GROUP BY c.name ORDER BY 2 DESC LIMIT 5"},
	{name: "cte_window", statement: "WITH totals AS (SELECT customer_id, amount, row_number() OVER (PARTITION BY customer_id ORDER BY amount DESC) AS n FROM app.orders) SELECT * FROM totals WHERE n = 1"},
	{name: "subquery", statement: "SELECT id FROM app.customer WHERE id IN (SELECT customer_id FROM app.orders WHERE amount > 5)"},
	{name: "view", statement: "SELECT * FROM app.customer_orders"},
	{name: "materialized_view", statement: "SELECT * FROM app.order_totals"},
	{name: "index_hint", statement: "SELECT name, balance FROM app.customer@customer_name_idx WHERE balance > 0"},
	{name: "routine", statement: "SELECT app.add(1, 2)"},
	{name: "for_update", statement: "SELECT * FROM app.orders WHERE id = 1 FOR UPDATE"},
	{name: "values", statement: "VALUES (1, 'a'), (2, 'b')"},
	{name: "explain", statement: "EXPLAIN SELECT * FROM app.orders"},
	{name: "insert", statement: "INSERT INTO app.orders (id, customer_id, amount) VALUES (10, 1, 1.00)", dml: true},
	{name: "insert_select", statement: "INSERT INTO app.orders (id, customer_id, amount) SELECT id + 100, customer_id, amount FROM app.orders", dml: true},
	{name: "insert_on_conflict", statement: "INSERT INTO app.orders (id, customer_id, amount) VALUES (1, 1, 2.00) ON CONFLICT (id) DO UPDATE SET amount = excluded.amount", dml: true},
	{name: "upsert", statement: "UPSERT INTO app.customer (id, email) VALUES (3, 'three@example.com')", dml: true},
	{name: "update", statement: "UPDATE app.orders SET amount = amount + 1 WHERE customer_id = 1", dml: true},
	{name: "update_from", statement: "UPDATE app.orders AS o SET amount = o.amount * 2 FROM app.customer AS c WHERE c.id = o.customer_id AND c.email = 'one@example.com'", dml: true},
	{name: "delete", statement: "DELETE FROM app.orders WHERE id = 3", dml: true},
	{name: "delete_limit", statement: "DELETE FROM app.orders WHERE amount > 0 ORDER BY id LIMIT 1", dml: true},
	{name: "delete_range", statement: "DELETE FROM app.big WHERE id <= 50", dml: true},
}

// A driverGap is one way a driver output fails on 24.1.0: err, a regular
// expression of the error it ends with (for a dump, of a statement's
// error and its text), or difference, a line of the difference between
// the restored database's sync and the one the corpus made. go-cmp spaces its
// difference with U+00A0 as well as ASCII spaces, at random.
type driverGap struct {
	err        string
	difference string
	cause      string
}

// driverGaps lists, by subtest under TestDriverOnOldestRelease, the ways each
// output fails on 24.1.0. Every failure must match an entry of its subtest,
// and every entry must match one.
var driverGaps = map[string][]driverGap{
	"dump/from_25.2": {{
		err:   `at or near "invoker": syntax error`,
		cause: causeSecurityClause,
	}, {
		err:   `unknown function: app\.next_value\(\)`,
		cause: causeSecurityClause,
	}},
	"count_affected_rows/delete_range": {{
		err:   `^the delete range node in the plan has no row count estimate$`,
		cause: causeDeleteRangeSetting,
	}},
}

// The causes of driverGaps.
const (
	// A synced routine definition is the server's own, and 25.2 writes
	// SECURITY INVOKER in every one; what calls the routine fails after it.
	causeSecurityClause = "a clause the release lacks: 24.1 refuses the SECURITY INVOKER that 25.2 states in every routine definition"
	// A delete range plan states no estimate; CountAffectedRows plans the
	// DELETE again with SET LOCAL optimizer_use_delete_range_fast_path =
	// off, a setting 24.1 does not have (42704), and keeps the first error.
	causeDeleteRangeSetting = "a session setting the release lacks: 24.1 has no optimizer_use_delete_range_fast_path, so a DELETE planned as a delete range gets no estimate"
)

type driverGapCheck struct {
	top    string
	judged map[string]bool
}

func (g *driverGapCheck) judge(t *testing.T, err error) {
	t.Helper()
	var failures []string
	if err != nil {
		failures = append(failures, err.Error())
	}
	g.judgeAll(t, failures, "")
}

// judgeAll holds failures and a restore's difference to the subtest's
// entries.
func (g *driverGapCheck) judgeAll(t *testing.T, failures []string, diff string) {
	t.Helper()
	key := strings.TrimPrefix(t.Name(), g.top+"/")
	gaps := driverGaps[key]
	matched := map[int]bool{}
	match := func(what string, ok func(driverGap) bool) {
		for i, gap := range gaps {
			if ok(gap) {
				matched[i] = true
				return
			}
		}
		t.Errorf("%s: driverGaps does not list %s", key, what)
	}
	for _, failure := range failures {
		match("the failure "+failure, func(gap driverGap) bool {
			return gap.err != "" && regexp.MustCompile(gap.err).MatchString(failure)
		})
	}
	for _, line := range strings.Split(diff, "\n") {
		line = strings.TrimLeft(line, " \t ")
		if !strings.HasPrefix(line, "-") && !strings.HasPrefix(line, "+") {
			continue
		}
		match("the difference "+line+" of (-before +after):\n"+diff, func(gap driverGap) bool {
			return gap.difference != "" && regexp.MustCompile(gap.difference).MatchString(line)
		})
	}
	g.judged[key] = true
	for i, gap := range gaps {
		if !matched[i] {
			t.Errorf("%s: driverGaps lists %+v, which no longer holds: remove the entry", key, gap)
		}
	}
}

// done fails an entry of a subtest that did not run.
func (g *driverGapCheck) done(t *testing.T) {
	t.Helper()
	for _, key := range slices.Sorted(maps.Keys(driverGaps)) {
		if !g.judged[key] {
			t.Errorf("driverGaps lists entries for %s, but no output there was judged: remove them", key)
		}
	}
}

func testRunFlag() string {
	if f := flag.Lookup("test.run"); f != nil {
		return f.Value.String()
	}
	return ""
}
