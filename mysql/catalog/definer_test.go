package catalog

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestDefinerStoredAsMySQLStoresIt pins the definers mysql:8.0.46 stores, run
// as root@localhost (information_schema DEFINER and SHOW CREATE, read on
// 2026-12-25): every account quoted with backticks, the host in lower case
// and '%' when the statement names none; CURRENT_USER, and an object created
// without a DEFINER, the account that runs the statement; ALTER VIEW without
// a DEFINER keeps the view's, and ALTER EVENT without one makes the event the
// running account's.
func TestDefinerStoredAsMySQLStoresIt(t *testing.T) {
	c := New()
	c.SetCurrentUser("root", "localhost")
	results, err := c.Exec(`
		CREATE DATABASE p;
		USE p;
		CREATE TABLE t (a INT, b INT);
		CREATE DEFINER = 'nobody'@'%' TRIGGER t1 BEFORE INSERT ON t FOR EACH ROW SET NEW.b = 1;
		CREATE DEFINER = nobody@localhost TRIGGER t2 BEFORE UPDATE ON t FOR EACH ROW SET NEW.b = 1;
		CREATE DEFINER = 'Nobody'@'LocalHost' TRIGGER t3 BEFORE DELETE ON t FOR EACH ROW SET @x = 1;
		CREATE DEFINER = `+"`a``b`@`%`"+` TRIGGER t4 AFTER INSERT ON t FOR EACH ROW SET @x = 1;
		CREATE DEFINER = 'nobody' TRIGGER t5 AFTER UPDATE ON t FOR EACH ROW SET @x = 1;
		CREATE DEFINER = 'o''k'@'%' TRIGGER t6 AFTER DELETE ON t FOR EACH ROW SET @x = 1;
		CREATE DEFINER = "dq"@"h1" PROCEDURE p1() SELECT 1;
		CREATE DEFINER = CURRENT_USER() PROCEDURE p2() SELECT 1;
		CREATE PROCEDURE p3() SELECT 1;
		CREATE DEFINER = 'nobody'@'%' VIEW v1 AS SELECT 1 AS a;
		ALTER VIEW v1 AS SELECT 2 AS a;
		CREATE DEFINER = 'nobody'@'%' VIEW v2 AS SELECT 1 AS a;
		ALTER DEFINER = 'x'@'y' VIEW v2 AS SELECT 2 AS a;
		CREATE DEFINER = CURRENT_USER VIEW v3 AS SELECT 1 AS a;
		CREATE DEFINER = 'nobody'@'%' EVENT e1 ON SCHEDULE AT '2035-06-01 00:00:00' DO SET @z = 1;
		ALTER DEFINER = CURRENT_USER EVENT e1 COMMENT 'c';
		CREATE DEFINER = 'nobody'@'%' EVENT e2 ON SCHEDULE AT '2035-06-01 00:00:00' DO SET @z = 1;
		ALTER EVENT e2 COMMENT 'c';
		CREATE DEFINER = 'alice@example.com' VIEW q1 AS SELECT 1;
		CREATE DEFINER = 'user@' VIEW q2 AS SELECT 1;
		CREATE DEFINER = 'alice@x'@localhost VIEW q3 AS SELECT 1;
		CREATE DEFINER = `+"`a@b`@`%`"+` VIEW q4 AS SELECT 1;
		CREATE DEFINER = 'alice@x'@'H' VIEW q5 AS SELECT 1;
	`, &ExecOptions{ContinueOnError: true})
	require.NoError(t, err)
	for _, r := range results {
		require.NoError(t, r.Error, r.SQL)
	}
	db := c.GetDatabase("p")
	got := map[string]string{}
	for _, tr := range db.Triggers {
		got[tr.Name] = tr.Definer
	}
	for _, r := range db.Procedures {
		got[r.Name] = r.Definer
	}
	for _, v := range db.Views {
		got[v.Name] = v.Definer
	}
	for _, e := range db.Events {
		got[e.Name] = e.Definer
	}
	require.Equal(t, map[string]string{
		"t1": "`nobody`@`%`",
		"t2": "`nobody`@`localhost`",
		"t3": "`Nobody`@`localhost`",
		"t4": "`a``b`@`%`",
		"t5": "`nobody`@`%`",
		"t6": "`o'k`@`%`",
		"p1": "`dq`@`h1`",
		"p2": "`root`@`localhost`",
		"p3": "`root`@`localhost`",
		"v1": "`nobody`@`%`",
		"v2": "`x`@`y`",
		"v3": "`root`@`localhost`",
		"e1": "`root`@`localhost`",
		"e2": "`root`@`localhost`",
		// A quoted user name holds an '@' of its own.
		"q1": "`alice@example.com`@`%`",
		"q2": "`user@`@`%`",
		"q3": "`alice@x`@`localhost`",
		"q4": "`a@b`@`%`",
		"q5": "`alice@x`@`h`",
	}, got)
	require.Equal(t, "CREATE DEFINER=`a``b`@`%` TRIGGER `t4` AFTER INSERT ON `t` FOR EACH ROW SET @x = 1", c.ShowCreateTrigger("p", "t4"))
	require.Contains(t, c.ShowCreateView("p", "v1"), "DEFINER=`nobody`@`%` SQL SECURITY DEFINER VIEW")
}

// TestDefinerWithoutCurrentUser pins what a catalog that was not told the
// session's account keeps: CURRENT_USER as written, `root`@`%` for an object
// made without a DEFINER, and an event's definer through ALTER EVENT.
func TestDefinerWithoutCurrentUser(t *testing.T) {
	c := New()
	results, err := c.Exec(`
		CREATE DATABASE p;
		USE p;
		CREATE PROCEDURE p1() SELECT 1;
		CREATE DEFINER = CURRENT_USER PROCEDURE p2() SELECT 1;
		CREATE DEFINER = 'nobody'@'%' EVENT e1 ON SCHEDULE AT '2035-06-01 00:00:00' DO SET @z = 1;
		ALTER EVENT e1 COMMENT 'c';
	`, &ExecOptions{ContinueOnError: true})
	require.NoError(t, err)
	for _, r := range results {
		require.NoError(t, r.Error, r.SQL)
	}
	db := c.GetDatabase("p")
	require.Equal(t, "`root`@`%`", db.Procedures["p1"].Definer)
	require.Equal(t, "CURRENT_USER", db.Procedures["p2"].Definer)
	require.Equal(t, "`nobody`@`%`", db.Events["e1"].Definer)
}
