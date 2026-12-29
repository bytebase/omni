package parser

import "testing"

func TestSplitEndName(t *testing.T) {
	for _, stmt := range []string{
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
