package parser

import (
	"testing"

	"github.com/bytebase/omni/enginetest/astdump"
	nodes "github.com/bytebase/omni/tidb/ast"
)

// TiDB's ADMIN family, as v8.5.5 reads it.
//
// The corpus in testdata pins the forms pingcap's own parser test writes: 55
// of them, almost all acceptances. A family of thirty small subcommands is the
// easiest place in a grammar to be sloppy -- read ADMIN, read one word, skip
// to the end of the statement -- and a corpus of acceptances cannot see that
// at all. So this file carries the rejections: an unknown subcommand, a tail
// that belongs to a different subcommand, a missing table name, a LIMIT with
// no number, a quoted word where the grammar wants a keyword, and a trailing
// token after the statement should have ended.
//
// Every case below was measured against TiDB v8.5.5 and the expectation is
// what that server answered; TestAdminFormsMatchTiDB holds this file to it, so
// an image upgrade that changes a verdict fails there instead of passing
// silently.
//
// Ref: AdminStmt in TiDB v8.5.5 parser/parser.y:11204-11501.

// adminFormCase is a statement and whether the engine's parser accepts it.
type adminFormCase struct {
	sql    string
	accept bool
}

var adminFormCases = []adminFormCase{
	// ADMIN on its own, and a subcommand TiDB does not have. ADMIN SHOW
	// TELEMETRY and ADMIN CREATE WORKLOAD SNAPSHOT are real TiDB syntax in
	// other releases and not in this one.
	{"ADMIN", false},
	{"ADMIN foo", false},
	{"ADMIN SHOW", false},
	{"ADMIN SHOW TELEMETRY", false},
	{"ADMIN CREATE WORKLOAD SNAPSHOT", false},
	{"admin show ddl", true},
	{"Admin Show Ddl Jobs", true},

	// SHOW DDL and its JOBS tail. The count is unsigned and an int64, and
	// WHERE follows it rather than replacing it.
	{"ADMIN SHOW DDL", true},
	{"ADMIN SHOW DDL JOBS", true},
	{"ADMIN SHOW DDL JOBS 20", true},
	{"ADMIN SHOW DDL JOBS 0", true},
	{"ADMIN SHOW DDL JOBS 9223372036854775807", true},
	{"ADMIN SHOW DDL JOBS 9223372036854775808", false},
	{"ADMIN SHOW DDL JOBS -1", false},
	{"ADMIN SHOW DDL JOBS 1.0", false},
	{"ADMIN SHOW DDL JOBS 1e3", false},
	{"ADMIN SHOW DDL JOBS WHERE id > 0", true},
	{"ADMIN SHOW DDL JOBS 20 WHERE id = 0", true},
	{"ADMIN SHOW DDL JOBS 20 WHERE id = 0 AND state = 'x'", true},
	{"ADMIN SHOW DDL JOBS WHERE id > 0 AND state IN ('a', 'b')", true},
	{"ADMIN SHOW DDL JOBS 20 WHERE id IN (SELECT 1)", true},
	{"ADMIN SHOW DDL JOBS 20 WHERE 1", true},
	{"ADMIN SHOW DDL JOBS WHERE", false},
	{"ADMIN SHOW DDL extra", false},
	{"ADMIN SHOW DDL `jobs`", false},
	// LIMIT and OFFSET are SHOW DDL JOB QUERIES' tail, not SHOW DDL JOBS'.
	{"ADMIN SHOW DDL JOBS 20 LIMIT 5", false},
	{"ADMIN SHOW DDL JOBS 20 OFFSET 2", false},
	{"ADMIN SHOW DDL JOBS 20 WHERE id = 0 LIMIT 1", false},

	// SHOW DDL JOB QUERIES takes an id list or a LIMIT tail, and the two
	// are separate productions, so neither takes the other's tail.
	{"ADMIN SHOW DDL JOB QUERIES 1", true},
	{"ADMIN SHOW DDL JOB QUERIES 1, 2, 3, 4", true},
	{"ADMIN SHOW DDL JOB QUERIES", false},
	{"ADMIN SHOW DDL JOB QUERIES 1,", false},
	{"ADMIN SHOW DDL JOB QUERIES 9223372036854775808", false},
	{"ADMIN SHOW DDL JOB QUERIES LIMIT 5", true},
	{"ADMIN SHOW DDL JOB QUERIES LIMIT 0", true},
	{"ADMIN SHOW DDL JOB QUERIES LIMIT 5, 10", true},
	{"ADMIN SHOW DDL JOB QUERIES LIMIT 3 OFFSET 2", true},
	{"ADMIN SHOW DDL JOB QUERIES LIMIT 22 OFFSET 0", true},
	{"ADMIN SHOW DDL JOB QUERIES LIMIT 18446744073709551615", true},
	{"ADMIN SHOW DDL JOB QUERIES LIMIT 18446744073709551616", false},
	{"ADMIN SHOW DDL JOB QUERIES LIMIT", false},
	{"ADMIN SHOW DDL JOB QUERIES LIMIT -1", false},
	{"ADMIN SHOW DDL JOB QUERIES LIMIT 5 OFFSET", false},
	{"ADMIN SHOW DDL JOB QUERIES LIMIT 5 OFFSET 1 extra", false},
	{"ADMIN SHOW DDL JOB QUERIES 1 LIMIT 2", false},
	{"ADMIN SHOW DDL JOB QUERIES LIMIT 2 WHERE id = 1", false},
	{"ADMIN SHOW DDL JOB 1", false},

	// SHOW ... NEXT_ROW_ID, the one ADMIN SHOW form that takes a table.
	// DDL, SLOW and BDR open their own subcommands, and are table names
	// too, which one token of lookahead settles.
	{"ADMIN SHOW t1 NEXT_ROW_ID", true},
	{"ADMIN SHOW test.t1 NEXT_ROW_ID", true},
	{"ADMIN SHOW ddl NEXT_ROW_ID", true},
	{"ADMIN SHOW slow NEXT_ROW_ID", true},
	{"ADMIN SHOW bdr NEXT_ROW_ID", true},
	{"ADMIN SHOW jobs NEXT_ROW_ID", true},
	{"ADMIN SHOW ddl.t NEXT_ROW_ID", true},
	{"ADMIN SHOW slow.t NEXT_ROW_ID", true},
	{"ADMIN SHOW bdr.t NEXT_ROW_ID", true},
	{"ADMIN SHOW `ddl` NEXT_ROW_ID", true},
	{"ADMIN SHOW `next_row_id` NEXT_ROW_ID", true},
	{"ADMIN SHOW next_row_id NEXT_ROW_ID", true},
	{"ADMIN SHOW t1", false},
	{"ADMIN SHOW NEXT_ROW_ID", false},
	{"ADMIN SHOW t1 NEXT_ROW_ID extra", false},
	{"ADMIN SHOW `ddl`", false},
	{"ADMIN SHOW ddl `next_row_id`", false},
	{"ADMIN SHOW DDL JOBS NEXT_ROW_ID", false},
	{"ADMIN SHOW t.next_row_id", false},
	{"ADMIN SHOW SLOW TOP ALL NEXT_ROW_ID", false},

	// SHOW SLOW. Both forms end in a count, so neither is optional.
	{"ADMIN SHOW SLOW RECENT 11", true},
	{"ADMIN SHOW SLOW TOP 3", true},
	{"ADMIN SHOW SLOW TOP INTERNAL 7", true},
	{"ADMIN SHOW SLOW TOP ALL 9", true},
	{"ADMIN SHOW SLOW", false},
	{"ADMIN SHOW SLOW TOP", false},
	{"ADMIN SHOW SLOW RECENT", false},
	{"ADMIN SHOW SLOW RECENT -1", false},
	{"ADMIN SHOW SLOW TOP foo 3", false},
	{"ADMIN SHOW SLOW TOP 3 extra", false},
	{"ADMIN SHOW `slow` RECENT 11", false},
	{"ADMIN SHOW SLOW TOP ALL 9 WHERE id = 1", false},

	// BDR ROLE: SHOW reads it, SET writes it, UNSET clears it. The role is
	// one of two keywords and takes no quoted name.
	{"ADMIN SHOW BDR ROLE", true},
	{"ADMIN SET BDR ROLE PRIMARY", true},
	{"ADMIN SET BDR ROLE primary", true},
	{"ADMIN SET BDR ROLE SECONDARY", true},
	{"ADMIN UNSET BDR ROLE", true},
	{"ADMIN SHOW BDR ROLE extra", false},
	{"ADMIN SET BDR ROLE", false},
	{"ADMIN SET BDR ROLE foo", false},
	{"ADMIN SET BDR ROLE `primary`", false},
	{"ADMIN SET BDR PRIMARY", false},
	{"ADMIN UNSET BDR", false},

	// CHECK TABLE and CHECKSUM TABLE take a name list, and neither takes
	// the modifiers MySQL's own CHECK TABLE and CHECKSUM TABLE have.
	{"ADMIN CHECK TABLE t1", true},
	{"ADMIN CHECK TABLE t1, t2", true},
	{"ADMIN CHECK TABLE test.t1", true},
	{"ADMIN CHECK TABLE `table`", true},
	{"ADMIN CHECK TABLE", false},
	{"ADMIN CHECK TABLES t1", false},
	{"ADMIN CHECK TABLE t1 QUICK", false},
	{"ADMIN CHECK TABLE t1 FOR UPGRADE", false},
	{"ADMIN CHECKSUM TABLE t1", true},
	{"ADMIN CHECKSUM TABLE t1, t2", true},
	{"ADMIN CHECKSUM TABLE", false},
	{"ADMIN CHECKSUM t1", false},
	{"ADMIN CHECKSUM TABLE t1 QUICK", false},

	// The ADMIN prefix is mandatory: TiDB has no bare CHECK TABLE /
	// CHECKSUM TABLE statement the way MySQL does (parser.y:11235, 11275
	// give only the ADMIN-prefixed productions), so the ADMIN-less forms
	// are rejected.
	{"CHECK TABLE t1", false},
	{"CHECKSUM TABLE t1", false},

	// CHECK, RECOVER and CLEANUP INDEX each take a table and an index
	// name, and only CHECK INDEX takes handle ranges after them.
	{"ADMIN CHECK INDEX t idx", true},
	{"ADMIN CHECK INDEX t.a idx", true},
	{"ADMIN CHECK INDEX `t` `idx`", true},
	{"ADMIN CHECK INDEX t `select`", true},
	{"ADMIN CHECK INDEX next_row_id idx", true},
	{"ADMIN CHECK INDEX t select", false},
	{"ADMIN CHECK INDEX t", false},
	{"ADMIN CHECK INDEX t idx (1, 2)", true},
	{"ADMIN CHECK INDEX t idx (1, 2), (4, 5)", true},
	{"ADMIN CHECK INDEX t idx (1)", false},
	{"ADMIN CHECK INDEX t idx ()", false},
	{"ADMIN CHECK INDEX t idx 1", false},
	{"ADMIN CHECK INDEX t idx (-1, 2)", false},
	{"ADMIN CHECK INDEX t idx (1, 2),", false},
	{"ADMIN RECOVER INDEX t1 idx_a", true},
	{"ADMIN RECOVER INDEX t1", false},
	{"ADMIN RECOVER TABLE t1", false},
	{"ADMIN RECOVER INDEX t1 idx_a (1, 2)", false},
	{"ADMIN CLEANUP INDEX t1 idx_a", true},
	{"ADMIN CLEANUP INDEX t1", false},
	{"ADMIN CLEANUP INDEX t1 idx_a (1, 2)", false},

	// CLEANUP TABLE LOCK, which is CLEANUP's other tail.
	{"ADMIN CLEANUP TABLE LOCK t", true},
	{"ADMIN CLEANUP TABLE LOCK t1,t2", true},
	{"ADMIN CLEANUP TABLE LOCK db.t", true},
	{"ADMIN CLEANUP TABLE LOCK", false},
	{"ADMIN CLEANUP TABLE t", false},

	// CANCEL, PAUSE and RESUME DDL JOBS take an id list of integers.
	{"ADMIN CANCEL DDL JOBS 1", true},
	{"ADMIN CANCEL DDL JOBS 1, 2", true},
	{"ADMIN CANCEL DDL JOBS 0", true},
	{"ADMIN PAUSE DDL JOBS 5", true},
	{"ADMIN PAUSE DDL JOBS 1, 3", true},
	{"ADMIN RESUME DDL JOBS 3", true},
	{"ADMIN RESUME DDL JOBS 1, 2", true},
	{"ADMIN CANCEL DDL JOBS", false},
	{"ADMIN CANCEL DDL JOBS 1,", false},
	{"ADMIN CANCEL DDL JOBS str_not_num", false},
	{"ADMIN CANCEL DDL JOBS 0x1", false},
	{"ADMIN PAUSE DDL JOBS", false},
	{"ADMIN PAUSE DDL JOBS str_not_num", false},
	{"ADMIN RESUME DDL JOBS", false},
	{"ADMIN RESUME DDL JOBS str_not_num", false},
	{"ADMIN CANCEL DDL JOB 1", false},

	// ALTER DDL JOBS takes one id, then at least one `name = value`,
	// comma-separated. The name is any identifier and the value any signed
	// literal, so what TiDB's executor does with an unknown name is a
	// runtime answer (1105), not a parse error.
	{"ADMIN ALTER DDL JOBS 1 THREAD = 2", true},
	{"ADMIN ALTER DDL JOBS 1 thread = 2", true},
	{"ADMIN ALTER DDL JOBS 1 BATCH_SIZE = 3", true},
	{"ADMIN ALTER DDL JOBS 1 MAX_WRITE_SPEED = 4", true},
	{"ADMIN ALTER DDL JOBS 1 MAX_WRITE_SPEED = _UTF8MB4'4MiB'", true},
	{"ADMIN ALTER DDL JOBS 1 THREAD = 2, BATCH_SIZE = 3", true},
	{"ADMIN ALTER DDL JOBS 1 `thread` = 2", true},
	{"ADMIN ALTER DDL JOBS 1 foo = 1", true},
	{"ADMIN ALTER DDL JOBS 1 THREAD = -2", true},
	{"ADMIN ALTER DDL JOBS 1 THREAD = +2", true},
	{"ADMIN ALTER DDL JOBS 1 THREAD = 1.5", true},
	{"ADMIN ALTER DDL JOBS 1 THREAD = 'x'", true},
	{"ADMIN ALTER DDL JOBS 1 THREAD = 'a' 'b'", true},
	{"ADMIN ALTER DDL JOBS 1 THREAD = N'1'", true},
	{"ADMIN ALTER DDL JOBS 1 THREAD = 0xFF", true},
	{"ADMIN ALTER DDL JOBS 1 THREAD = 0b101", true},
	{"ADMIN ALTER DDL JOBS 1 THREAD = x'41'", true},
	{"ADMIN ALTER DDL JOBS 1 THREAD = b'1'", true},
	{"ADMIN ALTER DDL JOBS 1 THREAD = _utf8mb4 x'41'", true},
	{"ADMIN ALTER DDL JOBS 1 THREAD = TRUE", true},
	{"ADMIN ALTER DDL JOBS 1 THREAD = FALSE", true},
	{"ADMIN ALTER DDL JOBS 1 THREAD = NULL", true},
	{"ADMIN ALTER DDL JOBS 1", false},
	{"ADMIN ALTER DDL JOBS 1 THREAD", false},
	{"ADMIN ALTER DDL JOBS 1 THREAD =", false},
	{"ADMIN ALTER DDL JOBS 1 THREAD = 2 BATCH_SIZE = 3", false},
	{"ADMIN ALTER DDL JOBS 1, 2 THREAD = 2", false},
	{"ADMIN ALTER DDL JOB 1 THREAD = 2", false},
	// A signed literal is the whole grammar here: no expression, no
	// variable, no parentheses, no temporal literal, and the sign reaches
	// a number only.
	{"ADMIN ALTER DDL JOBS 1 THREAD = @a", false},
	{"ADMIN ALTER DDL JOBS 1 THREAD = (1)", false},
	{"ADMIN ALTER DDL JOBS 1 THREAD = 1+1", false},
	{"ADMIN ALTER DDL JOBS 1 THREAD = DATE '2020-01-01'", false},
	{"ADMIN ALTER DDL JOBS 1 THREAD = -'a'", false},
	{"ADMIN ALTER DDL JOBS 1 THREAD = -0xFF", false},
	{"ADMIN ALTER DDL JOBS 1 THREAD = _utf8mb4'x' COLLATE utf8mb4_bin", false},

	// RELOAD's five targets, and nothing else.
	{"ADMIN RELOAD EXPR_PUSHDOWN_BLACKLIST", true},
	{"ADMIN RELOAD OPT_RULE_BLACKLIST", true},
	{"ADMIN RELOAD STATISTICS", true},
	{"ADMIN RELOAD STATS_EXTENDED", true},
	{"ADMIN RELOAD BINDINGS", true},
	{"ADMIN RELOAD", false},
	{"ADMIN RELOAD foo", false},
	{"ADMIN RELOAD EXPR_PUSHDOWN_BLACKLIST extra", false},

	// The binding subcommands. BINDINGS is plural and required; CREATE and
	// DROP BINDING are statements of their own, not ADMIN's.
	{"ADMIN FLUSH BINDINGS", true},
	{"ADMIN CAPTURE BINDINGS", true},
	{"ADMIN EVOLVE BINDINGS", true},
	{"ADMIN FLUSH BINDING", false},
	{"ADMIN CAPTURE BINDING", false},
	{"ADMIN EVOLVE BINDING", false},
	{"ADMIN FLUSH BINDINGS extra", false},

	// FLUSH's other tail. The scope is optional and SESSION when left out.
	{"ADMIN FLUSH PLAN_CACHE", true},
	{"ADMIN FLUSH SESSION PLAN_CACHE", true},
	{"ADMIN FLUSH GLOBAL PLAN_CACHE", true},
	{"ADMIN FLUSH INSTANCE PLAN_CACHE", true},
	{"ADMIN FLUSH LOCAL PLAN_CACHE", false},
	{"ADMIN FLUSH SESSION", false},
	{"ADMIN FLUSH INSTANCE PLAN_CACHE extra", false},

	// PLUGINS takes ENABLE or DISABLE and a comma-separated name list.
	{"ADMIN PLUGINS ENABLE audit", true},
	{"ADMIN PLUGINS ENABLE audit, whitelist", true},
	{"ADMIN PLUGINS DISABLE audit, whitelist", true},
	{"ADMIN PLUGINS ENABLE `audit`", true},
	{"ADMIN PLUGINS", false},
	{"ADMIN PLUGINS ENABLE", false},
	{"ADMIN PLUGINS TOGGLE audit", false},
	{"ADMIN PLUGINS ENABLE select", false},
	{"ADMIN PLUGINS ENABLE audit whitelist", false},
	{"ADMIN PLUGINS ENABLE audit,", false},

	// REPAIR TABLE carries a whole CREATE TABLE, in every form CREATE
	// TABLE takes, and nothing else CREATE opens.
	{"ADMIN REPAIR TABLE t CREATE TABLE t (a int)", true},
	{"ADMIN REPAIR TABLE t CREATE TABLE t (a char(1), b int)", true},
	{"ADMIN REPAIR TABLE t CREATE TABLE IF NOT EXISTS t (a int)", true},
	{"ADMIN REPAIR TABLE t CREATE TEMPORARY TABLE t (a int)", true},
	{"ADMIN REPAIR TABLE t CREATE TABLE t LIKE t2", true},
	{"ADMIN REPAIR TABLE t CREATE TABLE t AS SELECT 1", true},
	{"ADMIN REPAIR TABLE t CREATE TABLE t AS", true},
	{"ADMIN REPAIR TABLE t CREATE TABLE t (a int) AS", true},
	{"ADMIN REPAIR TABLE t CREATE TABLE t (a int) ENGINE=InnoDB", true},
	{"ADMIN REPAIR TABLE t CREATE TABLE t (a int) PARTITION BY HASH(a) PARTITIONS 2", true},
	{"ADMIN REPAIR TABLE t.a CREATE TABLE t (a int)", true},
	{"ADMIN REPAIR TABLE `t` CREATE TABLE t (a int)", true},
	{"ADMIN REPAIR TABLE t", false},
	{"ADMIN REPAIR TABLE t CREATE VIEW v AS SELECT 1", false},
	{"ADMIN REPAIR TABLE t CREATE OR REPLACE VIEW v AS SELECT 1", false},
	{"ADMIN REPAIR TABLE t CREATE INDEX i ON t (a)", false},
	{"ADMIN REPAIR TABLE t CREATE TABLE t (a int) /*T! AUTO_RANDOM */", false},
}

// adminWordsAsNames are statements that use ADMIN's subcommand words where an
// ordinary name belongs. TiDB spells those words as keywords; this parser
// registers none of them and reads each as a word only inside ADMIN, so a
// table, column, alias, or index of any of these names keeps working. A
// registered keyword would break every one of these, which is the failure
// adding SHOW's keywords caused in the family before this one.
var adminWordsAsNames = []string{
	"CREATE TABLE jobs (queries int, bindings int, thread int, bdr int)",
	"CREATE TABLE ddl (next_row_id int, plan_cache int, statistics int)",
	"SELECT next_row_id FROM t",
	"SELECT 1 AS admin",
	"SELECT 1 FROM t AS ddl",
	"SELECT ddl.id FROM t ddl",
	"DELETE FROM t ddl WHERE ddl.id = 1",
	"DELETE FROM t queries WHERE queries.id = 1",
	"UPDATE t jobs SET jobs.a = 1",
	"CREATE INDEX queries ON t (a)",
	"CREATE INDEX next_row_id ON jobs (bdr)",
	"INSERT INTO bindings (capture, evolve) VALUES (1, 2)",
	"SELECT * FROM t WHERE cleanup = 1 AND top = 2 AND recent = 3",
	"SELECT thread, batch_size, max_write_speed FROM jobs",
}

func TestAdminFormsAccepted(t *testing.T) {
	for _, c := range adminFormCases {
		if !c.accept {
			continue
		}
		t.Run(c.sql, func(t *testing.T) {
			if _, err := Parse(c.sql); err != nil {
				t.Fatalf("Parse(%q) error: %v", c.sql, err)
			}
		})
	}
}

func TestAdminFormsRejected(t *testing.T) {
	for _, c := range adminFormCases {
		if c.accept {
			continue
		}
		t.Run(c.sql, func(t *testing.T) {
			if _, err := Parse(c.sql); err == nil {
				t.Fatalf("Parse(%q) was accepted, but TiDB %s rejects it", c.sql, tidbRelease)
			}
		})
	}
}

// TestAdminWordsStayNames holds the words ADMIN reads to being names
// everywhere else.
func TestAdminWordsStayNames(t *testing.T) {
	for _, sql := range adminWordsAsNames {
		t.Run(sql, func(t *testing.T) {
			if _, err := Parse(sql); err != nil {
				t.Fatalf("Parse(%q) error: %v", sql, err)
			}
		})
	}
}

// parseOneAdmin parses sql and returns the AdminStmt it is.
func parseOneAdmin(t *testing.T, sql string) *nodes.AdminStmt {
	t.Helper()
	list, err := Parse(sql)
	if err != nil {
		t.Fatalf("Parse(%q) error: %v", sql, err)
	}
	if len(list.Items) != 1 {
		t.Fatalf("Parse(%q) returned %d statements, want 1", sql, len(list.Items))
	}
	stmt, ok := list.Items[0].(*nodes.AdminStmt)
	if !ok {
		t.Fatalf("Parse(%q) returned %T, want *ast.AdminStmt", sql, list.Items[0])
	}
	return stmt
}

// TestAdminFormsAST asserts the tree each form parses into, not only that it
// parses. Thirty subcommands behind one node is exactly where a permissive
// tail hides: a parser that read ADMIN, then a word, then skipped to the end
// of the statement would turn every corpus row green and record nothing a
// caller can use. Each case below names the kind and every operand that kind
// fills.
func TestAdminFormsAST(t *testing.T) {
	for _, tc := range []struct{ sql, want string }{
		{"ADMIN SHOW DDL", `{AdminStmt 0-14 :Kind AdminShowDDL :Scope AdminScopeSession}`},
		{"ADMIN SHOW DDL JOBS", `{AdminStmt 0-19 :Kind AdminShowDDLJobs :Scope AdminScopeSession}`},
		{"ADMIN SHOW DDL JOBS 20", `{AdminStmt 0-22 :Kind AdminShowDDLJobs :JobNumber 20 :HasJobNumber true :Scope AdminScopeSession}`},
		{"ADMIN SHOW DDL JOBS 0", `{AdminStmt 0-21 :Kind AdminShowDDLJobs :HasJobNumber true :Scope AdminScopeSession}`},
		{"ADMIN SHOW DDL JOBS 20 WHERE id = 0", `{AdminStmt 0-35 :Kind AdminShowDDLJobs :Where {BinaryExpr 29-35 :Op BinOpEq :Left {ColumnRef 29-31 :Column "id"} :Right {IntLit 34-35}} :JobNumber 20 :HasJobNumber true :Scope AdminScopeSession}`},
		{"ADMIN SHOW DDL JOBS WHERE id > 0", `{AdminStmt 0-32 :Kind AdminShowDDLJobs :Where {BinaryExpr 26-32 :Op BinOpGt :Left {ColumnRef 26-28 :Column "id"} :Right {IntLit 31-32}} :Scope AdminScopeSession}`},
		{"ADMIN SHOW DDL JOB QUERIES 1", `{AdminStmt 0-28 :Kind AdminShowDDLJobQueries :JobIDs (1) :Scope AdminScopeSession}`},
		{"ADMIN SHOW DDL JOB QUERIES 1, 2, 3, 4", `{AdminStmt 0-37 :Kind AdminShowDDLJobQueries :JobIDs (1 2 3 4) :Scope AdminScopeSession}`},
		{"ADMIN SHOW DDL JOB QUERIES LIMIT 5", `{AdminStmt 0-34 :Kind AdminShowDDLJobQueriesWithRange :Limit {AdminLimit 27-34 :Count 5} :Scope AdminScopeSession}`},
		{"ADMIN SHOW DDL JOB QUERIES LIMIT 5, 10", `{AdminStmt 0-38 :Kind AdminShowDDLJobQueriesWithRange :Limit {AdminLimit 27-38 :Count 10 :Offset 5} :Scope AdminScopeSession}`},
		{"ADMIN SHOW DDL JOB QUERIES LIMIT 3 OFFSET 2", `{AdminStmt 0-43 :Kind AdminShowDDLJobQueriesWithRange :Limit {AdminLimit 27-43 :Count 3 :Offset 2} :Scope AdminScopeSession}`},
		{"ADMIN SHOW t1 NEXT_ROW_ID", `{AdminStmt 0-25 :Kind AdminShowNextRowID :Tables ({TableRef 11-13 :Name "t1"}) :Scope AdminScopeSession}`},
		{"ADMIN SHOW db.t1 NEXT_ROW_ID", `{AdminStmt 0-28 :Kind AdminShowNextRowID :Tables ({TableRef 11-16 :Schema "db" :Name "t1"}) :Scope AdminScopeSession}`},
		{"ADMIN SHOW ddl NEXT_ROW_ID", `{AdminStmt 0-26 :Kind AdminShowNextRowID :Tables ({TableRef 11-14 :Name "ddl"}) :Scope AdminScopeSession}`},
		{"ADMIN SHOW SLOW RECENT 11", `{AdminStmt 0-25 :Kind AdminShowSlow :Slow {AdminSlowSpec 16-25 :Recent true :Kind AdminSlowKindDefault :Count 11} :Scope AdminScopeSession}`},
		{"ADMIN SHOW SLOW TOP 3", `{AdminStmt 0-21 :Kind AdminShowSlow :Slow {AdminSlowSpec 16-21 :Kind AdminSlowKindDefault :Count 3} :Scope AdminScopeSession}`},
		{"ADMIN SHOW SLOW TOP INTERNAL 7", `{AdminStmt 0-30 :Kind AdminShowSlow :Slow {AdminSlowSpec 16-30 :Kind AdminSlowKindInternal :Count 7} :Scope AdminScopeSession}`},
		{"ADMIN SHOW SLOW TOP ALL 9", `{AdminStmt 0-25 :Kind AdminShowSlow :Slow {AdminSlowSpec 16-25 :Kind AdminSlowKindAll :Count 9} :Scope AdminScopeSession}`},
		{"ADMIN SHOW BDR ROLE", `{AdminStmt 0-19 :Kind AdminShowBDRRole :Scope AdminScopeSession}`},
		{"ADMIN CHECK TABLE t1, t2", `{AdminStmt 0-24 :Kind AdminCheckTable :Tables ({TableRef 18-20 :Name "t1"} {TableRef 22-24 :Name "t2"}) :Scope AdminScopeSession}`},
		{"ADMIN CHECK INDEX t idx", `{AdminStmt 0-23 :Kind AdminCheckIndex :Tables ({TableRef 18-19 :Name "t"}) :Index "idx" :Scope AdminScopeSession}`},
		{"ADMIN CHECK INDEX t idx (1, 2), (4, 5)", `{AdminStmt 0-38 :Kind AdminCheckIndexRange :Tables ({TableRef 18-19 :Name "t"}) :Index "idx" :Ranges ({AdminHandleRange 24-30 :Begin 1 :End 2} {AdminHandleRange 32-38 :Begin 4 :End 5}) :Scope AdminScopeSession}`},
		{"ADMIN CHECKSUM TABLE t1, t2", `{AdminStmt 0-27 :Kind AdminChecksumTable :Tables ({TableRef 21-23 :Name "t1"} {TableRef 25-27 :Name "t2"}) :Scope AdminScopeSession}`},
		{"ADMIN RECOVER INDEX t1 idx_a", `{AdminStmt 0-28 :Kind AdminRecoverIndex :Tables ({TableRef 20-22 :Name "t1"}) :Index "idx_a" :Scope AdminScopeSession}`},
		{"ADMIN CLEANUP INDEX t1 idx_a", `{AdminStmt 0-28 :Kind AdminCleanupIndex :Tables ({TableRef 20-22 :Name "t1"}) :Index "idx_a" :Scope AdminScopeSession}`},
		{"ADMIN CLEANUP TABLE LOCK t1, t2", `{AdminStmt 0-31 :Kind AdminCleanupTableLock :Tables ({TableRef 25-27 :Name "t1"} {TableRef 29-31 :Name "t2"}) :Scope AdminScopeSession}`},
		{"ADMIN REPAIR TABLE t CREATE TABLE t (a int)", `{AdminStmt 0-43 :Kind AdminRepairTable :Tables ({TableRef 19-20 :Name "t"}) :Scope AdminScopeSession :CreateTable {CreateTableStmt 21-43 :Table {TableRef 34-35 :Name "t"} :Columns ({ColumnDef 37-42 :Name "a" :TypeName {DataType 39-42 :Name "INT"}})}}`},
		{"ADMIN CANCEL DDL JOBS 1, 2", `{AdminStmt 0-26 :Kind AdminCancelDDLJobs :JobIDs (1 2) :Scope AdminScopeSession}`},
		{"ADMIN PAUSE DDL JOBS 5", `{AdminStmt 0-22 :Kind AdminPauseDDLJobs :JobIDs (5) :Scope AdminScopeSession}`},
		{"ADMIN RESUME DDL JOBS 1, 2", `{AdminStmt 0-26 :Kind AdminResumeDDLJobs :JobIDs (1 2) :Scope AdminScopeSession}`},
		{"ADMIN ALTER DDL JOBS 1 THREAD = 2", `{AdminStmt 0-33 :Kind AdminAlterDDLJobs :JobNumber 1 :HasJobNumber true :Scope AdminScopeSession :JobOptions ({AdminJobOption 23-33 :Name "thread" :Value {IntLit 32-33 :Value 2}})}`},
		{"ADMIN ALTER DDL JOBS 1 MAX_WRITE_SPEED = _UTF8MB4'4MiB'", `{AdminStmt 0-55 :Kind AdminAlterDDLJobs :JobNumber 1 :HasJobNumber true :Scope AdminScopeSession :JobOptions ({AdminJobOption 23-55 :Name "max_write_speed" :Value {StringLit 41-55 :Value "4MiB" :Charset "_UTF8MB4"}})}`},
		{"ADMIN ALTER DDL JOBS 7 THREAD = -2, BATCH_SIZE = 3", `{AdminStmt 0-50 :Kind AdminAlterDDLJobs :JobNumber 7 :HasJobNumber true :Scope AdminScopeSession :JobOptions ({AdminJobOption 23-34 :Name "thread" :Value {UnaryExpr 32-34 :Op UnaryMinus :Operand {IntLit 33-34 :Value 2} :OriginalOp "-"}} {AdminJobOption 36-50 :Name "batch_size" :Value {IntLit 49-50 :Value 3}})}`},
		{"ADMIN RELOAD EXPR_PUSHDOWN_BLACKLIST", `{AdminStmt 0-36 :Kind AdminReloadExprPushdownBlacklist :Scope AdminScopeSession}`},
		{"ADMIN RELOAD OPT_RULE_BLACKLIST", `{AdminStmt 0-31 :Kind AdminReloadOptRuleBlacklist :Scope AdminScopeSession}`},
		// TiDB gives STATISTICS and STATS_EXTENDED the same kind.
		{"ADMIN RELOAD STATISTICS", `{AdminStmt 0-23 :Kind AdminReloadStatistics :Scope AdminScopeSession}`},
		{"ADMIN RELOAD STATS_EXTENDED", `{AdminStmt 0-27 :Kind AdminReloadStatistics :Scope AdminScopeSession}`},
		{"ADMIN RELOAD BINDINGS", `{AdminStmt 0-21 :Kind AdminReloadBindings :Scope AdminScopeSession}`},
		{"ADMIN FLUSH BINDINGS", `{AdminStmt 0-20 :Kind AdminFlushBindings :Scope AdminScopeSession}`},
		{"ADMIN CAPTURE BINDINGS", `{AdminStmt 0-22 :Kind AdminCaptureBindings :Scope AdminScopeSession}`},
		{"ADMIN EVOLVE BINDINGS", `{AdminStmt 0-21 :Kind AdminEvolveBindings :Scope AdminScopeSession}`},
		{"ADMIN FLUSH PLAN_CACHE", `{AdminStmt 0-22 :Kind AdminFlushPlanCache :Scope AdminScopeSession}`},
		{"ADMIN FLUSH SESSION PLAN_CACHE", `{AdminStmt 0-30 :Kind AdminFlushPlanCache :Scope AdminScopeSession}`},
		{"ADMIN FLUSH GLOBAL PLAN_CACHE", `{AdminStmt 0-29 :Kind AdminFlushPlanCache :Scope AdminScopeGlobal}`},
		{"ADMIN FLUSH INSTANCE PLAN_CACHE", `{AdminStmt 0-31 :Kind AdminFlushPlanCache :Scope AdminScopeInstance}`},
		{"ADMIN PLUGINS ENABLE audit, whitelist", `{AdminStmt 0-37 :Kind AdminPluginEnable :Plugins ("audit" "whitelist") :Scope AdminScopeSession}`},
		{"ADMIN PLUGINS DISABLE audit", `{AdminStmt 0-27 :Kind AdminPluginDisable :Plugins ("audit") :Scope AdminScopeSession}`},
		{"ADMIN SET BDR ROLE PRIMARY", `{AdminStmt 0-26 :Kind AdminSetBDRRole :Scope AdminScopeSession :BDRRole "PRIMARY"}`},
		{"ADMIN SET BDR ROLE SECONDARY", `{AdminStmt 0-28 :Kind AdminSetBDRRole :Scope AdminScopeSession :BDRRole "SECONDARY"}`},
		{"ADMIN UNSET BDR ROLE", `{AdminStmt 0-20 :Kind AdminUnsetBDRRole :Scope AdminScopeSession}`},
	} {
		t.Run(tc.sql, func(t *testing.T) {
			stmt := parseOneAdmin(t, tc.sql)
			if got := astdump.String(stmt); got != tc.want {
				t.Errorf("Parse(%q) =\n  %s\nwant\n  %s", tc.sql, got, tc.want)
			}
		})
	}
}

// TestAdminRepairTableKeepsItsCreate asserts that the CREATE TABLE a REPAIR
// carries reaches the AdminStmt as its own node, where a caller can read it,
// and that the repaired name is kept apart from the name the definition
// gives: ADMIN REPAIR TABLE t CREATE TABLE t2 (...) parses, and the two names
// are different.
func TestAdminRepairTableKeepsItsCreate(t *testing.T) {
	stmt := parseOneAdmin(t, "ADMIN REPAIR TABLE t CREATE TABLE t2 (a int, b int)")
	if stmt.Kind != nodes.AdminRepairTable {
		t.Fatalf("Kind = %v, want %v", stmt.Kind, nodes.AdminRepairTable)
	}
	if len(stmt.Tables) != 1 || stmt.Tables[0].Name != "t" {
		t.Fatalf("Tables = %v, want the one name t", stmt.Tables)
	}
	if stmt.CreateTable == nil {
		t.Fatal("CreateTable is nil, want the CREATE TABLE the statement carries")
	}
	if stmt.CreateTable.Table.Name != "t2" {
		t.Errorf("CreateTable.Table.Name = %q, want %q", stmt.CreateTable.Table.Name, "t2")
	}
	if len(stmt.CreateTable.Columns) != 2 {
		t.Errorf("CreateTable has %d columns, want 2", len(stmt.CreateTable.Columns))
	}
}

// TestAdminStmtEndsAtItsLastToken holds AdminStmt to the Loc contract: the
// span ends at the statement's last token, not at the delimiter or at
// whatever follows it in the script.
func TestAdminStmtEndsAtItsLastToken(t *testing.T) {
	const sql = "ADMIN CHECK TABLE t1;  SELECT 1"
	list, err := Parse(sql)
	if err != nil {
		t.Fatalf("Parse(%q) error: %v", sql, err)
	}
	stmt, ok := list.Items[0].(*nodes.AdminStmt)
	if !ok {
		t.Fatalf("first statement is %T, want *ast.AdminStmt", list.Items[0])
	}
	if got := sql[stmt.Loc.Start:stmt.Loc.End]; got != "ADMIN CHECK TABLE t1" {
		t.Errorf("Loc spans %q, want %q", got, "ADMIN CHECK TABLE t1")
	}
}

// TestAdminIsNotARoutineStatement holds ADMIN out of a routine body. TiDB's
// procedure grammar takes a narrower statement list than its top level, so
// every form here is a 1064 on v8.5.5 while CREATE PROCEDURE p() SELECT 1
// parses and fails at 8108. The corpus writes none of these, and a statement
// family that quietly became legal inside a routine would be an
// over-acceptance nothing else in this package measures.
func TestAdminIsNotARoutineStatement(t *testing.T) {
	for _, sql := range adminRoutineBodyCases {
		t.Run(sql, func(t *testing.T) {
			if _, err := Parse(sql); err == nil {
				t.Errorf("Parse(%q) was accepted, but TiDB %s rejects it", sql, tidbRelease)
			}
		})
	}
}

// adminRoutineBodyCases are ADMIN statements in the places a routine body
// reaches. TiDB rejects every one.
var adminRoutineBodyCases = []string{
	"CREATE PROCEDURE p() ADMIN SHOW DDL",
	"CREATE PROCEDURE p() ADMIN FLUSH BINDINGS",
	"CREATE PROCEDURE p() BEGIN ADMIN SHOW DDL; END",
	"CREATE PROCEDURE p() BEGIN ADMIN CHECK TABLE t; END",
	"CREATE PROCEDURE p() BEGIN WHILE 1 DO ADMIN SHOW DDL; END WHILE; END",
	"CREATE PROCEDURE p() BEGIN IF 1 THEN ADMIN SHOW DDL; END IF; END",
}
