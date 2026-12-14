package analysis_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	gomysql "github.com/go-sql-driver/mysql"

	omnianalysis "github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/mariadb/analysis"
	"github.com/bytebase/omni/mariadb/internal/testcontainer"
	"github.com/bytebase/omni/mariadb/parser"
	"github.com/bytebase/omni/metadata"
)

// The oldest-release tests run the statements omni writes for Bytebase to
// send to a MariaDB server, other than a database's definitions (see
// mariadb/driver's oldest_release_test.go), on mariadb:10.7.8, the oldest
// release Bytebase supports: EXPLAIN in every format, the result limit, prior
// backups with their comments and restores, and CREATE DATABASE. Every
// statement must run there; oldestStatementGaps lists the ones that do not.

// oldestExplainSchema is the schema the query corpus reads, in a form 10.7.8
// takes.
const oldestExplainSchema = "CREATE TABLE t (id INT PRIMARY KEY, a INT, j JSON, KEY ka (a));" +
	"CREATE TABLE u (id INT PRIMARY KEY AUTO_INCREMENT, t_id INT, v INT, KEY kt (t_id));" +
	"CREATE TABLE hist (id INT PRIMARY KEY, v INT) WITH SYSTEM VERSIONING;" +
	"CREATE TABLE pt (id INT NOT NULL, d INT NOT NULL, PRIMARY KEY (id, d)) PARTITION BY RANGE (d) (PARTITION p0 VALUES LESS THAN (10), PARTITION p1 VALUES LESS THAN MAXVALUE);" +
	"CREATE SEQUENCE s;" +
	"CREATE VIEW vt AS SELECT id, a FROM t;" +
	"INSERT INTO t VALUES (1, 1, '[1]'), (2, 2, '[2]'), (3, 2, NULL);" +
	"INSERT INTO u (t_id, v) VALUES (1, 10), (2, 20), (2, -1);" +
	"INSERT INTO hist VALUES (1, 1);" +
	"INSERT INTO pt VALUES (1, 1), (2, 20)"

// oldestQuery is a statement of the query corpus. read marks one that changes
// nothing, which Bytebase runs under a result limit.
type oldestQuery struct {
	text string
	read bool
}

var oldestQueries = []oldestQuery{
	{"SELECT * FROM t WHERE id = 1", true},
	{"SELECT t.id, u.v FROM t JOIN u ON u.t_id = t.id WHERE u.v > 1 ORDER BY t.id LIMIT 10", true},
	{"SELECT a, COUNT(*) FROM t GROUP BY a HAVING COUNT(*) > 1", true},
	{"SELECT * FROM t WHERE id IN (SELECT t_id FROM u) AND EXISTS (SELECT 1 FROM u WHERE u.t_id = t.id)", true},
	{"SELECT (SELECT MAX(v) FROM u WHERE u.t_id = t.id) AS m FROM t", true},
	{"SELECT * FROM (SELECT id, a FROM t) AS d WHERE d.a > 0", true},
	{"WITH c AS (SELECT id FROM t) SELECT * FROM c", true},
	{"WITH RECURSIVE r (n) AS (SELECT 1 UNION ALL SELECT n + 1 FROM r WHERE n < 5) SELECT n FROM r", true},
	{"SELECT id, ROW_NUMBER() OVER (PARTITION BY a ORDER BY id) AS rn, SUM(a) OVER w FROM t WINDOW w AS (ORDER BY id)", true},
	{"SELECT id FROM t UNION SELECT t_id FROM u", true},
	{"SELECT id FROM t UNION ALL SELECT t_id FROM u ORDER BY 1 LIMIT 2", true},
	{"SELECT id FROM t INTERSECT SELECT t_id FROM u", true},
	{"SELECT id FROM t EXCEPT SELECT t_id FROM u", true},
	{"(SELECT id FROM t ORDER BY id LIMIT 2) UNION (SELECT t_id FROM u)", true},
	{"SELECT id FROM t ORDER BY id OFFSET 1 ROWS FETCH FIRST 2 ROWS ONLY", true},
	{"SELECT id FROM t ORDER BY id LIMIT 1, 2", true},
	{"SELECT * FROM hist FOR SYSTEM_TIME ALL", true},
	{"SELECT * FROM pt PARTITION (p0)", true},
	{"SELECT * FROM JSON_TABLE('[1, 2]', '$[*]' COLUMNS (x INT PATH '$')) AS jt", true},
	{"SELECT JSON_EXTRACT(j, '$[0]') FROM t WHERE JSON_CONTAINS(j, '1')", true},
	{"SELECT NEXTVAL(s)", false},
	{"SELECT * FROM vt WHERE a = 2", true},
	{"SELECT STRAIGHT_JOIN t.id FROM t USE INDEX (ka) JOIN u FORCE INDEX (kt) ON u.t_id = t.id", true},
	{"SELECT SQL_NO_CACHE DISTINCT a FROM t", true},
	{"SELECT * FROM t WHERE a = 1 FOR UPDATE", true},
	{"SELECT * FROM t WHERE a = 1 LOCK IN SHARE MODE", true},
	{"SELECT 1", true},
	{"SELECT 1 FROM DUAL", true},
	{"VALUES (1, 2), (3, 4)", true},
	{"UPDATE t SET a = a + 1 WHERE id = 1", false},
	{"UPDATE t SET a = 0 ORDER BY id LIMIT 1", false},
	{"UPDATE t JOIN u ON u.t_id = t.id SET t.a = u.v WHERE u.v > 100", false},
	{"DELETE FROM u WHERE v < -100", false},
	{"DELETE FROM u WHERE v < -100 ORDER BY id LIMIT 1", false},
	{"DELETE t FROM t JOIN u ON u.t_id = t.id WHERE u.v < -100", false},
	{"DELETE FROM u WHERE v < -100 RETURNING id", false},
	{"INSERT INTO u (t_id, v) SELECT id, a FROM t WHERE id > 100", false},
	{"INSERT INTO u (t_id, v) VALUES (1, 1)", false},
	{"INSERT INTO t (id, a) VALUES (1, 1) ON DUPLICATE KEY UPDATE a = VALUES(a)", false},
	{"REPLACE INTO t (id, a) VALUES (1, 1)", false},
	{"EXPLAIN SELECT * FROM t", false},
	{"EXPLAIN FORMAT=JSON SELECT * FROM t WHERE a = 1", false},
	{"EXPLAIN EXTENDED SELECT * FROM t", false},
	{"EXPLAIN PARTITIONS SELECT * FROM pt", false},
	{"DESCRIBE SELECT * FROM t", false},
}

var oldestFormats = []omnianalysis.ExplainFormat{
	omnianalysis.ExplainFormatDefault,
	omnianalysis.ExplainFormatText,
	omnianalysis.ExplainFormatJSON,
	omnianalysis.ExplainFormatXML,
	omnianalysis.ExplainFormatYAML,
}

func formatName(f omnianalysis.ExplainFormat) string {
	if f == omnianalysis.ExplainFormatDefault {
		return "DEFAULT"
	}
	return f.String()
}

// oldestRun runs statement on db, reading and dropping any rows, and returns
// the server's refusal as "<errno> <message>", or "".
func oldestRun(t *testing.T, db *sql.DB, statement string) string {
	t.Helper()
	_, err := db.Exec(statement)
	if err == nil {
		return ""
	}
	var my *gomysql.MySQLError
	if !errors.As(err, &my) {
		t.Fatalf("%s: %v", statement, err)
	}
	return fmt.Sprintf("%d %s", my.Number, my.Message)
}

// TestOldestReleaseExplain runs the EXPLAIN omni writes for each statement of
// the query corpus in every format, and the result limit it writes for each
// that reads, on 10.7.8.
func TestOldestReleaseExplain(t *testing.T) {
	db := testcontainer.OpenDatabaseOn(t, testcontainer.MariaDB107)
	runScript(t, db, oldestExplainSchema)
	for _, q := range oldestQueries {
		ran := map[string]string{}
		for _, format := range oldestFormats {
			key := "explain_" + formatName(format) + "/" + q.text
			text, err := analysis.Engine.Explain(q.text, format)
			if errors.Is(err, omnianalysis.ErrNotExplainable) || errors.Is(err, omnianalysis.ErrExplainAnalyzeExecutes) {
				continue
			}
			if err != nil {
				checkOldestStatement(t, key, text, "omni: "+err.Error())
				continue
			}
			refused, ok := ran[text]
			if !ok {
				refused = oldestRun(t, db, text)
				ran[text] = refused
			}
			checkOldestStatement(t, key, text, refused)
		}
		if q.read {
			text := analysis.StatementWithResultLimit(q.text, 100)
			checkOldestStatement(t, "result_limit/"+q.text, text, oldestRun(t, db, text))
		}
	}
	checkOldestStatementsSeen(t, "explain_", "result_limit/")
}

// TestOldestReleaseBackups runs the prior backups omni writes for the
// scripts of roundTrips that it backs up, the comment it writes on each
// backup table, and the restore of each, on 10.7.8, and requires the restore
// to give the tables' rows back.
func TestOldestReleaseBackups(t *testing.T) {
	ctx := context.Background()
	db := testcontainer.OpenDatabaseOn(t, testcontainer.MariaDB107)
	database := testcontainer.DatabaseName(t)
	name := func(table string) (string, string) {
		if rest, ok := strings.CutPrefix(table, "other."); ok {
			return otherDatabase, rest
		}
		return database, table
	}
	rowsOf := func(table string) []string {
		database, table := name(table)
		return tableRows(t, db, database, table, false)
	}
	for _, rt := range roundTrips {
		if rt.transformErr != "" {
			continue
		}
		runScript(t, db, rt.setup)
		var before [][]string
		for _, table := range rt.tables {
			before = append(before, rowsOf(table))
		}
		catalog := syncedCatalog(t, engineCatalog(t, db, database, otherDatabase), database, otherDatabase)
		backups, err := analysis.Engine.Backups(ctx, omnianalysis.BackupRequest{
			DefaultDatabase: database,
			SourceDatabase:  database,
			BackupDatabase:  database,
			TablePrefix:     "bak",
			Version:         "10.7.8",
			Catalog:         catalog,
		}, rt.script)
		if err != nil {
			checkOldestStatement(t, "backup/"+rt.name, rt.script, "omni: "+err.Error())
			continue
		}
		for _, backup := range backups {
			statement := sortUnionArms(backup.Statement)
			checkOldestStatement(t, "backup/"+rt.name+"/"+backup.SourceTable, statement, oldestRunScript(t, db, statement))
			comment, err := analysis.Engine.BackupComment(omnianalysis.BackupCommentRequest{
				Label:          "oldest",
				SourceDatabase: database,
				SourceTable:    backup.SourceTable,
				BackupDatabase: database,
				BackupTable:    backup.BackupTable,
			})
			if err != nil {
				checkOldestStatement(t, "backup_comment/"+rt.name+"/"+backup.SourceTable, comment, "omni: "+err.Error())
				continue
			}
			checkOldestStatement(t, "backup_comment/"+rt.name+"/"+backup.SourceTable, comment, oldestRun(t, db, comment))
		}
		runScript(t, db, rt.script)
		if rt.restoreErr != "" {
			continue
		}
		for _, backup := range backups {
			sourceDatabase, _ := name(rt.tables[0])
			restore, err := analysis.Engine.RestoreSQL(ctx, omnianalysis.RestoreRequest{
				Script:         rt.script,
				SourceDatabase: sourceDatabase,
				SourceTable:    backup.SourceTable,
				BackupDatabase: database,
				BackupTable:    backup.BackupTable,
				Start:          backup.Start,
				End:            backup.End,
				Catalog:        catalog,
			})
			key := "restore/" + rt.name + "/" + backup.SourceTable
			if err != nil {
				checkOldestStatement(t, key, restore, "omni: "+err.Error())
				continue
			}
			checkOldestStatement(t, key, restore, oldestRunScript(t, db, restore))
		}
		var after [][]string
		for _, table := range rt.tables {
			after = append(after, rowsOf(table))
		}
		rows := ""
		if !slices.EqualFunc(before, after, slices.Equal) {
			rows = fmt.Sprintf("rows differ: before %q, after %q", before, after)
		}
		checkOldestStatement(t, "restored_rows/"+rt.name, rt.script, rows)
	}
	checkOldestStatementsSeen(t, "backup/", "backup_comment/", "restore/", "restored_rows/")
}

// syncedCatalog is c as the capabilities take it: each database's tables as
// a synced snapshot's unnamed schema.
func syncedCatalog(t *testing.T, c analysis.Catalog, databases ...string) omnianalysis.Catalog {
	t.Helper()
	synced := map[string]*omnianalysis.Database{}
	for _, name := range databases {
		database, err := c.GetDatabase(name)
		if err != nil {
			t.Fatal(err)
		}
		synced[name] = &omnianalysis.Database{Metadata: &metadata.DatabaseSchemaMetadata{
			Name:    name,
			Schemas: []*metadata.SchemaMetadata{{Tables: database.(*backupDatabase).tables}},
		}}
	}
	return omnianalysis.Catalog{
		ListDatabaseNames: func(context.Context) ([]string, error) { return databases, nil },
		GetDatabase: func(_ context.Context, name string) (*omnianalysis.Database, error) {
			return synced[name], nil
		},
	}
}

// oldestRunScript runs each statement of script and returns the first
// refusal, or "".
func oldestRunScript(t *testing.T, db *sql.DB, script string) string {
	t.Helper()
	for _, segment := range parser.Split(script) {
		if segment.Empty() {
			continue
		}
		if refused := oldestRun(t, db, segment.Text); refused != "" {
			return refused + " | " + strings.TrimSpace(segment.Text)
		}
	}
	return ""
}

// TestOldestReleaseCreateDatabase runs the CREATE DATABASE omni writes for a
// database of each character set and collation 10.7.8 has by default, and
// for names it quotes or folds.
func TestOldestReleaseCreateDatabase(t *testing.T) {
	db := testcontainer.OpenDatabaseOn(t, testcontainer.MariaDB107)
	for _, request := range []omnianalysis.CreateDatabaseRequest{
		{Name: "omni_oldest_utf8mb4", CharacterSet: "utf8mb4", Collation: "utf8mb4_general_ci"},
		{Name: "omni_oldest_utf8mb4_bin", CharacterSet: "utf8mb4", Collation: "utf8mb4_bin"},
		{Name: "omni_oldest_unicode", CharacterSet: "utf8mb4", Collation: "utf8mb4_unicode_520_ci"},
		{Name: "omni_oldest_utf8mb3", CharacterSet: "utf8mb3", Collation: "utf8mb3_general_ci"},
		{Name: "omni_oldest_utf8", CharacterSet: "utf8", Collation: "utf8_general_ci"},
		{Name: "omni_oldest_latin1", CharacterSet: "latin1", Collation: "latin1_swedish_ci"},
		{Name: "omni_oldest_`quoted`", CharacterSet: "utf8mb4", Collation: "utf8mb4_general_ci"},
		{Name: "OMNI_OLDEST_FOLDED", CharacterSet: "utf8mb4", Collation: "utf8mb4_general_ci", LowerCaseTableNames: 1},
	} {
		key := "create_database/" + request.Name
		database, script, err := analysis.Engine.CreateDatabase(request)
		if err != nil {
			checkOldestStatement(t, key, script, "omni: "+err.Error())
			continue
		}
		oldestRun(t, db, "DROP DATABASE IF EXISTS "+quote(database))
		checkOldestStatement(t, key, script, oldestRun(t, db, script))
		oldestRun(t, db, "DROP DATABASE IF EXISTS "+quote(database))
	}
	checkOldestStatementsSeen(t, "create_database/")
}

// checkOldestStatement holds the outcome of a statement to
// oldestStatementGaps: a refusal must be listed as it is answered, and a
// listed statement must be refused as listed.
func checkOldestStatement(t *testing.T, key, statement, refused string) {
	t.Helper()
	oldestStatementsRan[key] = refused != ""
	g, listed := oldestStatementGaps[key]
	switch {
	case refused == "" && listed:
		t.Errorf("oldestStatementGaps lists %s (%s), but 10.7.8 takes it: remove the entry", key, g.cause)
	case refused != "" && !listed:
		t.Errorf("%s fails on 10.7.8: %s\n%s\nList it in oldestStatementGaps:\n\t%q: {cause, %q},", key, refused, statement, key, refused)
	case refused != "" && refused != g.refused:
		t.Errorf("%s fails on 10.7.8 otherwise than oldestStatementGaps lists it (%s): %s\n%s", key, g.cause, refused, statement)
	}
}

// oldestStatementsRan holds the keys checkOldestStatement saw, and whether
// 10.7.8 refused each.
var oldestStatementsRan = map[string]bool{}

// checkOldestStatementsSeen fails each entry of oldestStatementGaps under
// prefix that no statement looked up.
func checkOldestStatementsSeen(t *testing.T, prefixes ...string) {
	t.Helper()
	for key := range oldestStatementGaps {
		if _, ran := oldestStatementsRan[key]; slices.ContainsFunc(prefixes, func(p string) bool { return strings.HasPrefix(key, p) }) && !ran {
			t.Errorf("oldestStatementGaps lists %s, which no statement of %s looks up: remove the entry", key, t.Name())
		}
	}
	// The tally the audit reports: statements run and refused per output.
	ran, failed := map[string]int{}, map[string]int{}
	for key, refused := range oldestStatementsRan {
		output, _, _ := strings.Cut(key, "/")
		if slices.ContainsFunc(prefixes, func(p string) bool { return strings.HasPrefix(key, p) }) {
			ran[output]++
			if refused {
				failed[output]++
			}
		}
	}
	for _, output := range slices.Sorted(maps.Keys(ran)) {
		t.Logf("%s: %d statements, %d fail on 10.7.8", output, ran[output], failed[output])
	}
}

// oldestStatementGap is how 10.7.8 answers a statement omni writes for it
// today: "<errno> <message>", or "omni: <error>" where omni writes none.
type oldestStatementGap struct {
	cause   string
	refused string
}

// oldestStatementGaps lists, by "<output>/<case>", every statement of these
// tests that fails on 10.7.8 today. A listed statement passes only while it
// fails exactly as recorded, and an entry no statement looks up fails.
//
// This is the work list. An entry is not a way to make a new failure pass.
var oldestStatementGaps = map[string]oldestStatementGap{}
