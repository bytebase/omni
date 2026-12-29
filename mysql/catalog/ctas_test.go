package catalog

import (
	"strings"
	"testing"
)

// TestCreateTableSelectColumns holds the columns a CREATE TABLE ... SELECT
// makes to what mysql:8.0.46 stored for the same statements, run under SET
// NAMES utf8mb4 COLLATE utf8mb4_general_ci (its SHOW CREATE TABLE).
func TestCreateTableSelectColumns(t *testing.T) {
	const source = "CREATE TABLE s (a INT NOT NULL DEFAULT 5 COMMENT 'ca', b INT NOT NULL, c VARCHAR(10) CHARACTER SET latin1 DEFAULT 'x', " +
		"d DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP, e ENUM('x','y') NOT NULL, f INT AUTO_INCREMENT PRIMARY KEY, " +
		"g INT AS (a+1), h INT DEFAULT (a*2), i TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP, j INT INVISIBLE, k CHAR(3) COLLATE utf8mb4_bin, " +
		"l POINT NOT NULL SRID 4326, m DECIMAL(5,2) NOT NULL DEFAULT 1.5, n TEXT NOT NULL, o JSON, p YEAR NOT NULL DEFAULT 2000, " +
		"q BIT(3) NOT NULL DEFAULT b'101', r VARCHAR(5) NOT NULL DEFAULT '', u INT UNSIGNED ZEROFILL, w VARCHAR(4) NOT SECONDARY); " +
		"CREATE VIEW v AS SELECT * FROM s"
	// What a column through a view, a derived table or a CTE becomes; c, a
	// latin1 column, is left out of those statements, since omni writes the
	// COLLATE of its primary collation, which MySQL writes only for a column
	// declared with one.
	throughReference := []string{
		"`a` int NOT NULL DEFAULT '0' COMMENT 'ca'",
		"`b` int NOT NULL",
		"`d` datetime DEFAULT NULL",
		"`e` enum('x','y') NOT NULL",
		"`f` int NOT NULL DEFAULT '0'",
		"`g` int DEFAULT NULL",
		"`h` int DEFAULT ((`a` * 2))",
		"`i` timestamp NOT NULL",
		"`k` char(3) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin DEFAULT NULL",
		"`l` point NOT NULL /*!80003 SRID 4326 */",
		"`m` decimal(5,2) NOT NULL DEFAULT '0.00'",
		"`n` text NOT NULL",
		"`o` json DEFAULT NULL",
		"`p` year NOT NULL DEFAULT '0000'",
		"`q` bit(3) NOT NULL DEFAULT b'0'",
		"`r` varchar(5) NOT NULL DEFAULT ''",
		"`u` int(10) unsigned zerofill DEFAULT NULL",
		"`w` varchar(4) NOT SECONDARY DEFAULT NULL",
	}
	const referenced = "a, b, d, e, f, g, h, i, k, l, m, n, o, p, q, r, u, w"
	cases := []struct {
		name, stmt string
		want       []string // the column and key lines of SHOW CREATE TABLE
	}{
		{
			// A column the query reads from its table keeps its default, ON
			// UPDATE and comment, and loses AUTO_INCREMENT and its generation.
			name: "from the table",
			stmt: "CREATE TABLE t SELECT * FROM s",
			want: []string{
				"`a` int NOT NULL DEFAULT '5' COMMENT 'ca'",
				"`b` int NOT NULL",
				"`c` varchar(10) CHARACTER SET latin1 COLLATE latin1_swedish_ci DEFAULT 'x'",
				"`d` datetime DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP",
				"`e` enum('x','y') NOT NULL",
				"`f` int NOT NULL DEFAULT '0'",
				"`g` int DEFAULT NULL",
				"`h` int DEFAULT ((`a` * 2))",
				"`i` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP",
				"`k` char(3) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin DEFAULT NULL",
				"`l` point NOT NULL /*!80003 SRID 4326 */",
				"`m` decimal(5,2) NOT NULL DEFAULT '1.50'",
				"`n` text NOT NULL",
				"`o` json DEFAULT NULL",
				"`p` year NOT NULL DEFAULT '2000'",
				"`q` bit(3) NOT NULL DEFAULT b'101'",
				"`r` varchar(5) NOT NULL DEFAULT ''",
				"`u` int(10) unsigned zerofill DEFAULT NULL",
				"`w` varchar(4) NOT SECONDARY DEFAULT NULL",
			},
		},
		{
			name: "from the table, by name",
			stmt: "CREATE TABLE t SELECT d, i FROM s",
			want: []string{
				"`d` datetime DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP",
				"`i` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP",
			},
		},
		{
			// Through a view, a derived table or a CTE, a constant or
			// CURRENT_TIMESTAMP default and ON UPDATE are lost: a NOT NULL
			// column shows its type's zero instead, but for a TIMESTAMP in
			// strict mode, and one with no default keeps having none.
			name: "through a view",
			stmt: "CREATE TABLE t SELECT " + referenced + " FROM v",
			want: throughReference,
		},
		{
			name: "through a derived table",
			stmt: "CREATE TABLE t SELECT " + referenced + " FROM (SELECT * FROM s) x",
			want: throughReference,
		},
		{
			name: "through a CTE",
			stmt: "CREATE TABLE t WITH w AS (SELECT * FROM s) SELECT " + referenced + " FROM w",
			want: throughReference,
		},
		{
			// An invisible column the query names is a visible one.
			name: "an invisible column named",
			stmt: "CREATE TABLE t SELECT j, a FROM s",
			want: []string{"`j` int DEFAULT NULL", "`a` int NOT NULL DEFAULT '5' COMMENT 'ca'"},
		},
		{
			// An expression has its own type and no comment; NOT NULL, it shows
			// its type's zero, but for a date in strict mode. A string literal
			// takes the connection's collation.
			name: "expressions",
			stmt: "CREATE TABLE t SELECT 1 AS i1, 'abc' AS s1, CURDATE() AS d1, CURTIME() AS t1, 1.5e0 AS f1, NULL AS n1, " +
				"CAST(1 AS DECIMAL(5,2)) dd, COUNT(*) AS cnt, SUM(a) AS sm, 12345678901 AS big, a  +  1 FROM s",
			want: []string{
				"`i1` int NOT NULL DEFAULT '0'",
				"`s1` varchar(3) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT ''",
				"`d1` date NOT NULL",
				"`t1` time NOT NULL DEFAULT '00:00:00'",
				"`f1` double NOT NULL DEFAULT '0'",
				"`n1` binary(0) DEFAULT NULL",
				"`dd` decimal(5,2) NOT NULL DEFAULT '0.00'",
				"`cnt` bigint NOT NULL DEFAULT '0'",
				"`sm` decimal(32,0) DEFAULT NULL",
				"`big` bigint NOT NULL DEFAULT '0'",
				"`a  +  1` bigint NOT NULL DEFAULT '0'",
			},
		},
		{
			name: "expressions over literals and subqueries",
			stmt: "CREATE TABLE t SELECT (SELECT a FROM s LIMIT 1) AS sq, IFNULL(a, 1) AS ifn, COALESCE(b, 'x') AS co FROM s",
			want: []string{
				"`sq` bigint DEFAULT NULL",
				"`ifn` bigint NOT NULL DEFAULT '0'",
				"`co` varchar(11) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT ''",
			},
		},
		{
			// A declared column the query names is the declared column, at the
			// query's place, with the query column's comment; the other declared
			// columns come first.
			name: "declared columns",
			stmt: "CREATE TABLE t (a BIGINT COMMENT 'decl', z INT, b VARCHAR(3) DEFAULT 'q') SELECT a, b, c FROM s",
			want: []string{
				"`z` int DEFAULT NULL",
				"`a` bigint DEFAULT NULL COMMENT 'ca'",
				"`b` varchar(3) DEFAULT 'q'",
				"`c` varchar(10) CHARACTER SET latin1 COLLATE latin1_swedish_ci DEFAULT 'x'",
			},
		},
		{
			name: "a declared column the query does not name",
			stmt: "CREATE TABLE t (x INT) SELECT a, b FROM s",
			want: []string{"`x` int DEFAULT NULL", "`a` int NOT NULL DEFAULT '5' COMMENT 'ca'", "`b` int NOT NULL"},
		},
		{
			name: "a declared NOT NULL column the query names",
			stmt: "CREATE TABLE t (a INT NOT NULL) SELECT a, b FROM s",
			want: []string{"`a` int NOT NULL COMMENT 'ca'", "`b` int NOT NULL"},
		},
		{
			name: "declared keys over the query's columns",
			stmt: "CREATE TABLE t (KEY (a), PRIMARY KEY (b)) SELECT a, b FROM s",
			want: []string{
				"`a` int NOT NULL DEFAULT '5' COMMENT 'ca'",
				"`b` int NOT NULL",
				"PRIMARY KEY (`b`)",
				"KEY `a` (`a`)",
			},
		},
		{
			name: "a SELECT of literals",
			stmt: "CREATE TABLE t SELECT 1 AS a, 'x' AS b",
			want: []string{
				"`a` int NOT NULL DEFAULT '0'",
				"`b` varchar(1) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT ''",
			},
		},
		{
			// A set operation's column keeps no default: NOT NULL, it shows its
			// type's zero.
			name: "UNION ALL of a table's columns",
			stmt: "CREATE TABLE t SELECT a FROM s UNION ALL SELECT a FROM s",
			want: []string{"`a` int NOT NULL DEFAULT '0'"},
		},
		{
			// A set operation's integer literal is a BIGINT.
			name: "UNION of literals",
			stmt: "CREATE TABLE t SELECT 1 AS x UNION SELECT 'two'",
			want: []string{"`x` varchar(3) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT ''"},
		},
		{
			name: "UNION of integer literals",
			stmt: "CREATE TABLE t SELECT 1 AS x UNION SELECT 2",
			want: []string{"`x` bigint NOT NULL DEFAULT '0'"},
		},
		{
			name: "UNION of a column and an integer literal",
			stmt: "CREATE TABLE t SELECT a AS x FROM s UNION SELECT 1",
			want: []string{"`x` bigint NOT NULL DEFAULT '0'"},
		},
		{
			name: "VALUES of two rows",
			stmt: "CREATE TABLE t AS VALUES ROW(1, 'x'), ROW(2, 'y')",
			want: []string{
				"`column_0` bigint NOT NULL DEFAULT '0'",
				"`column_1` varchar(1) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT ''",
			},
		},
		{
			name: "VALUES of one row",
			stmt: "CREATE TABLE t AS VALUES ROW(1)",
			want: []string{"`column_0` int NOT NULL DEFAULT '0'"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := New()
			if _, err := c.Exec("SET NAMES utf8mb4 COLLATE utf8mb4_general_ci; CREATE DATABASE p; USE p; "+source, nil); err != nil {
				t.Fatal(err)
			}
			res, err := c.Exec(tc.stmt, nil)
			if err != nil {
				t.Fatal(err)
			}
			for _, r := range res {
				if r.Error != nil {
					t.Fatalf("%s: %v", r.SQL, r.Error)
				}
			}
			got := c.ShowCreateTable("p", "t")
			lines := strings.Split(got, "\n")
			if len(lines) < 2 {
				t.Fatalf("no table:\n%s", got)
			}
			var cols []string
			for _, l := range lines[1 : len(lines)-1] {
				cols = append(cols, strings.TrimSuffix(strings.TrimSpace(l), ","))
			}
			if strings.Join(cols, "\n") != strings.Join(tc.want, "\n") {
				t.Errorf("SHOW CREATE TABLE:\n%s\nwant the lines:\n%s", got, strings.Join(tc.want, "\n"))
			}
		})
	}
}

// TestCreateTableSelectRefusals holds the refusals a CREATE TABLE ...
// SELECT's columns give to mysql:8.0.46's.
func TestCreateTableSelectRefusals(t *testing.T) {
	cases := []struct {
		stmt string
		code int
	}{
		// A table keeps an unaliased item's text as its name, which a column
		// cannot take when it is longer than 64 characters, empty or ends in a
		// space (1166).
		{"CREATE TABLE t SELECT 'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa' + 0", 1166},
		{"CREATE TABLE t SELECT 'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa'", 1166},
		{"CREATE TABLE t SELECT 'a '", 1166},
		{"CREATE TABLE t SELECT ''", 1166},
		// A star expanding a derived table or a CTE takes the names its
		// items give, which are refused the same way.
		{"CREATE TABLE t AS SELECT * FROM (SELECT 1 AS 'a ') d", 1166},
		{"CREATE TABLE t AS SELECT d.* FROM (SELECT 1 AS 'a ') d", 1166},
		{"CREATE TABLE t WITH c AS (SELECT 1 AS 'a ') SELECT * FROM c", 1166},
		{"CREATE TABLE t AS SELECT * FROM (SELECT 'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa') d", 1166},
		{"CREATE TABLE t AS SELECT * FROM (SELECT '') d", 1166},
		{"CREATE TABLE t AS SELECT * FROM (SELECT 'b ') d", 1166},
		{"CREATE TABLE t WITH c AS (SELECT '') SELECT * FROM c", 1166},
		{"CREATE TABLE t AS SELECT * FROM (SELECT '') d (x)", 0},
		{"CREATE TABLE t WITH c (x) AS (SELECT '') SELECT * FROM c", 0},
		{"CREATE TABLE t AS SELECT a FROM (SELECT '', a FROM s) d", 0},
		// Two result columns of a name are 1060; a declared one of the name
		// is redefined instead.
		{"CREATE TABLE t SELECT a, a FROM s", 1060},
		{"CREATE TABLE t (a BIGINT) SELECT a FROM s", 0},
	}
	for _, tc := range cases {
		c := New()
		if _, err := c.Exec("CREATE DATABASE p; USE p; CREATE TABLE s (a INT)", nil); err != nil {
			t.Fatal(err)
		}
		res, err := c.Exec(tc.stmt, nil)
		if err != nil {
			t.Fatal(err)
		}
		code := 0
		if e, ok := res[0].Error.(*Error); ok {
			code = e.Code
		} else if res[0].Error != nil {
			t.Fatalf("%s: %v", tc.stmt, res[0].Error)
		}
		if code != tc.code {
			t.Errorf("%s: got %d (%v), want %d", tc.stmt, code, res[0].Error, tc.code)
		}
	}
}

// A CTE that reads itself takes its columns' types from the part that does
// not, as a member of its UNION, and every column is nullable; a CTE under
// WITH RECURSIVE that does not read itself keeps its own. mysql:8.0.46
// reports these columns for the same statements.
func TestRecursiveCTEColumns(t *testing.T) {
	c := New()
	results, err := c.Exec(`CREATE DATABASE a; USE a;
		CREATE TABLE t (a INT NOT NULL, c VARCHAR(5) NOT NULL);
		CREATE VIEW v1 AS WITH RECURSIVE r(n) AS (SELECT 1 UNION ALL SELECT n+1 FROM r WHERE n<3) SELECT n FROM r;
		CREATE VIEW v2 AS WITH RECURSIVE c AS (SELECT 1 AS n) SELECT n FROM c;
		CREATE VIEW v4 AS WITH RECURSIVE r(x, y) AS (SELECT a, c FROM t UNION ALL SELECT x+1, y FROM r WHERE x<3) SELECT x, y FROM r;
		CREATE VIEW v5 AS WITH RECURSIVE c AS (SELECT a FROM t), r(n) AS (SELECT 1 UNION ALL SELECT n+1 FROM r WHERE n<3) SELECT c.a, r.n FROM c, r;
		CREATE TABLE ct1 AS WITH RECURSIVE r(n) AS (SELECT 1 UNION ALL SELECT n+1 FROM r WHERE n<3) SELECT n FROM r;
		CREATE TABLE ct2 AS WITH RECURSIVE r(x, y) AS (SELECT a, c FROM t UNION ALL SELECT x+1, y FROM r WHERE x<3) SELECT x, y FROM r;
		CREATE TABLE ct3 AS WITH RECURSIVE c AS (SELECT a FROM t) SELECT a FROM c;`, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range results {
		if r.Error != nil {
			t.Fatalf("%s: %v", r.SQL, r.Error)
		}
	}
	got := map[string]string{}
	for _, v := range c.DatabaseMetadata("a").GetSchemas()[0].GetViews() {
		for _, col := range v.GetColumns() {
			null := "NO"
			if col.Nullable {
				null = "YES"
			}
			got[v.Name+"."+col.Name] = col.Type + " " + null
		}
	}
	want := map[string]string{
		"v1.n": "bigint YES", "v2.n": "int NO", "v4.x": "int YES", "v4.y": "varchar(5) YES",
		"v5.a": "int NO", "v5.n": "bigint YES",
	}
	for k, w := range want {
		if got[k] != w {
			t.Errorf("%s: got %q, want %q", k, got[k], w)
		}
	}
	for table, lines := range map[string][]string{
		"ct1": {"`n` bigint DEFAULT NULL"},
		"ct2": {"`x` int DEFAULT NULL", "`y` varchar(5) DEFAULT NULL"},
		"ct3": {"`a` int NOT NULL"},
	} {
		show := c.ShowCreateTable("a", table)
		for _, l := range lines {
			if !strings.Contains(show, l) {
				t.Errorf("%s: want the line %s in\n%s", table, l, show)
			}
		}
	}
}

// TestCreateTableSelectReadsTheSession holds the columns a CREATE TABLE ...
// SELECT makes to what mysql:8.0.46 stored for the same statements: its query
// reads its unqualified names in the session's database, whatever database
// the table goes in, and a temporary table where one shadows a table of the
// name, but a view reads its base tables. Under
// explicit_defaults_for_timestamp = OFF, the TIMESTAMP promoted is the first
// the statement declares, wherever the query puts it.
func TestCreateTableSelectReadsTheSession(t *testing.T) {
	const setup = "CREATE DATABASE a; CREATE DATABASE b; " +
		"CREATE TABLE a.s (x INT NOT NULL DEFAULT 3 COMMENT 'ax'); CREATE TABLE b.s (y VARCHAR(5)); USE a; " +
		"CREATE TABLE s2 (a INT); CREATE VIEW v2 AS SELECT * FROM s2; " +
		"CREATE TEMPORARY TABLE s2 (b BIGINT NOT NULL DEFAULT 7 COMMENT 'tb'); " +
		"CREATE TABLE s3 (a INT NULL); CREATE TEMPORARY TABLE s3 (a BIGINT NOT NULL)"
	cases := []struct {
		name, stmt, table string
		want              []string
	}{
		{"star in another database's table", "CREATE TABLE b.t AS SELECT * FROM s", "b.t", []string{"`x` int NOT NULL DEFAULT '3' COMMENT 'ax'"}},
		{"declared and star", "CREATE TABLE b.t (k INT) SELECT * FROM s", "b.t", []string{"`k` int DEFAULT NULL", "`x` int NOT NULL DEFAULT '3' COMMENT 'ax'"}},
		{"qualified star", "CREATE TABLE b.t AS SELECT s.* FROM s", "b.t", []string{"`x` int NOT NULL DEFAULT '3' COMMENT 'ax'"}},
		{"temporary table", "CREATE TABLE t AS SELECT * FROM s2", "a.t", []string{"`b` bigint NOT NULL DEFAULT '7' COMMENT 'tb'"}},
		{"temporary table by name", "CREATE TABLE t AS SELECT a FROM s3", "a.t", []string{"`a` bigint NOT NULL"}},
		{"temporary table in a derived table", "CREATE TABLE t AS SELECT * FROM (SELECT * FROM s3) d", "a.t", []string{"`a` bigint NOT NULL"}},
		{"temporary table in a CTE", "CREATE TABLE t AS WITH c AS (SELECT * FROM s3) SELECT * FROM c", "a.t", []string{"`a` bigint NOT NULL"}},
		{"view over a shadowed table", "CREATE TABLE t AS SELECT * FROM v2", "a.t", []string{"`a` int DEFAULT NULL"}},
		{"temporary table beside a view", "CREATE TABLE t AS SELECT x.* FROM s2 x JOIN v2 ON 1", "a.t", []string{"`b` bigint NOT NULL DEFAULT '7' COMMENT 'tb'"}},
		{"promoted TIMESTAMP moved", "SET sql_mode = ''; SET explicit_defaults_for_timestamp = OFF; CREATE TABLE s4 (a TIMESTAMP NULL); " +
			"CREATE TABLE t (a TIMESTAMP, b TIMESTAMP) SELECT a FROM s4", "a.t", []string{
			"`b` timestamp NOT NULL DEFAULT '0000-00-00 00:00:00'",
			"`a` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP",
		}},
		{"promoted TIMESTAMP in place", "SET sql_mode = ''; SET explicit_defaults_for_timestamp = OFF; CREATE TABLE s4 (a TIMESTAMP NULL); " +
			"CREATE TABLE t (b TIMESTAMP, a TIMESTAMP) SELECT a FROM s4", "a.t", []string{
			"`b` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP",
			"`a` timestamp NOT NULL DEFAULT '0000-00-00 00:00:00'",
		}},
		{"query's TIMESTAMP keeps its own", "SET sql_mode = ''; SET explicit_defaults_for_timestamp = OFF; CREATE TABLE s5 (z TIMESTAMP); " +
			"CREATE TABLE t (b TIMESTAMP) SELECT z FROM s5", "a.t", []string{
			"`b` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP",
			"`z` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP",
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := New()
			results, err := c.Exec(setup+"; "+tc.stmt, nil)
			if err != nil {
				t.Fatal(err)
			}
			for _, r := range results {
				if r.Error != nil {
					t.Fatalf("%s: %v", r.SQL, r.Error)
				}
			}
			db, table, _ := strings.Cut(tc.table, ".")
			got := c.ShowCreateTable(db, table)
			lines := strings.Split(got, "\n")
			if len(lines) < 2 {
				t.Fatalf("no table:\n%s", got)
			}
			var cols []string
			for _, l := range lines[1 : len(lines)-1] {
				cols = append(cols, strings.TrimSuffix(strings.TrimSpace(l), ","))
			}
			if strings.Join(cols, "\n") != strings.Join(tc.want, "\n") {
				t.Errorf("SHOW CREATE TABLE:\n%s\nwant the lines:\n%s", got, strings.Join(tc.want, "\n"))
			}
		})
	}
}

// TestSetOperationEnumColumns holds the columns of ENUM and SET columns to
// what mysql:8.0.46 stored and reported for the same statements. A column a
// CREATE TABLE ... SELECT reads keeps CHARACTER SET binary, which a binary
// ENUM's members are compared by; a set operation reads an ENUM or a SET as a
// VARCHAR as long as its longest value, and a binary one as a VARBINARY, in a
// table and in a view alike.
func TestSetOperationEnumColumns(t *testing.T) {
	c := New()
	results, err := c.Exec(`CREATE DATABASE p; USE p;
		CREATE TABLE s (e ENUM('a','A') CHARACTER SET binary, f SET('x','X') CHARACTER SET binary, k ENUM('abc','d'), m SET('x','yy'), n ENUM('a','b') NOT NULL, w VARCHAR(5));
		CREATE TABLE t1 AS SELECT e, f FROM s;
		CREATE TABLE t2 (k INT) SELECT e FROM s;
		CREATE TABLE t3 AS SELECT e FROM s UNION SELECT e FROM s;
		CREATE TABLE t4 AS SELECT k, m, n FROM s UNION SELECT k, m, n FROM s;
		CREATE TABLE t5 AS SELECT e FROM s INTERSECT SELECT e FROM s;
		CREATE TABLE t6 AS SELECT k FROM s UNION ALL SELECT 'zzzz';
		CREATE VIEW v1 AS SELECT e FROM s UNION SELECT e FROM s;
		CREATE VIEW v2 AS SELECT k, m, n FROM s UNION SELECT k, m, n FROM s;
		CREATE VIEW v3 AS SELECT k FROM s UNION SELECT w FROM s;`, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range results {
		if r.Error != nil {
			t.Fatalf("%s: %v", r.SQL, r.Error)
		}
	}
	for table, want := range map[string][]string{
		"t1": {"`e` enum('a','A') CHARACTER SET binary COLLATE binary DEFAULT NULL", "`f` set('x','X') CHARACTER SET binary COLLATE binary DEFAULT NULL"},
		"t2": {"`k` int DEFAULT NULL", "`e` enum('a','A') CHARACTER SET binary COLLATE binary DEFAULT NULL"},
		"t3": {"`e` varbinary(1) DEFAULT NULL"},
		"t4": {"`k` varchar(3) DEFAULT NULL", "`m` varchar(4) DEFAULT NULL", "`n` varchar(1) NOT NULL DEFAULT ''"},
		"t5": {"`e` varbinary(1) DEFAULT NULL"},
		"t6": {"`k` varchar(4) DEFAULT NULL"},
	} {
		show := c.ShowCreateTable("p", table)
		lines := strings.Split(show, "\n")
		if len(lines) < 2 {
			t.Fatalf("%s: no table", table)
		}
		var cols []string
		for _, l := range lines[1 : len(lines)-1] {
			cols = append(cols, strings.TrimSuffix(strings.TrimSpace(l), ","))
		}
		if strings.Join(cols, "\n") != strings.Join(want, "\n") {
			t.Errorf("%s:\n%s\nwant the lines:\n%s", table, show, strings.Join(want, "\n"))
		}
	}
	got := map[string]string{}
	for _, v := range c.DatabaseMetadata("p").GetSchemas()[0].GetViews() {
		for _, col := range v.GetColumns() {
			got[v.Name+"."+col.Name] = col.Type + " " + col.CharacterSet
		}
	}
	for k, w := range map[string]string{
		"v1.e": "varbinary(1) ", "v2.k": "varchar(3) utf8mb4", "v2.m": "varchar(4) utf8mb4", "v2.n": "varchar(1) utf8mb4", "v3.k": "varchar(5) utf8mb4",
	} {
		if got[k] != w {
			t.Errorf("%s: got %q, want %q", k, got[k], w)
		}
	}
}
