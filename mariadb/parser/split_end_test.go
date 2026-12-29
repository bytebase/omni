package parser

import "testing"

func TestSplitEndName(t *testing.T) {
	const qualified = "SELECT CASE WHEN t.end IS NULL THEN IF(id=1,'open','x') ELSE 'closed' END AS s FROM ev t"
	const bare = "SELECT CASE WHEN end IS NULL THEN CASE WHEN id=1 THEN 'a' END ELSE 'closed' END AS s FROM ev"
	for _, stmt := range []string{
		qualified,
		bare,
		"CREATE PROCEDURE p() BEGIN " + qualified + "; SELECT 2; END",
		"CREATE PROCEDURE p() BEGIN " + bare + "; SELECT 2; END",
		"SELECT CASE WHEN t1.end THEN t1.xa END, CASE WHEN 1 THEN 1. END FROM ev t1",
		"SELECT CASE end WHEN 1 THEN end ELSE end END FROM ev",
		"SELECT CASE WHEN t. /* column */ end + end > 0 AND end THEN IF(end, end, 0) ELSE 1 /* value */ END FROM ev",
		"SELECT CASE WHEN 1 THEN CASE WHEN 2 THEN end END END FROM ev",
		"CREATE PACKAGE pk END",
		"CREATE PROCEDURE p() BEGIN SELECT 1 AS end; SELECT 2; END",
		"CREATE PROCEDURE p() BEGIN SELECT end FROM t; SELECT 2; END",
		"CREATE PROCEDURE p() BEGIN SELECT t.end FROM t; SELECT 2; END",
		"CREATE PROCEDURE p() BEGIN DECLARE end INT DEFAULT 1; SELECT end; END",
		"CREATE PROCEDURE p() BEGIN IF 1 THEN SELECT 1 AS end; END IF; SELECT 2; END",
		"CREATE TRIGGER g BEFORE INSERT ON t FOR EACH ROW BEGIN SET NEW.end = 1; SET @a = 2; END",
		"CREATE PROCEDURE p() BEGIN REPEAT SELECT end FROM t; UNTIL 1 END REPEAT; END",
		"CREATE PROCEDURE p() BEGIN SELECT CASE WHEN 1 THEN 2 ELSE 3 END AS end; END",
	} {
		parts := Split(stmt + "; SELECT 3")
		if len(parts) != 2 || parts[0].Text != stmt || parts[1].Text != " SELECT 3" {
			t.Errorf("%q: %+v", stmt, parts)
		}
	}
}
