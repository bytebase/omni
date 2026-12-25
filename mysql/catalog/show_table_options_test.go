package catalog

import (
	"strings"
	"testing"
)

// TestShowCreateTableOptions holds SHOW CREATE TABLE's table options to what
// mysql:8.0.46 wrote for the same statements: the order store_create_info
// writes them in, the options a table keeps through ALTER TABLE and CREATE
// TABLE LIKE, and a MERGE table's INSERT_METHOD and UNION. The DDL corpus
// (testdata/exec) holds the single statements; these are the sequences it
// does not run.
func TestShowCreateTableOptions(t *testing.T) {
	c := New()
	mustExec(t, c, `CREATE DATABASE rel; CREATE DATABASE other;
		CREATE TABLE rel.t1 (a INT) ENGINE=MyISAM;
		CREATE TABLE other.t1 (a INT) ENGINE=MyISAM;`)
	for _, tc := range []struct {
		sql, db, table, want string
	}{
		{
			"CREATE TABLE other.m (a INT) ENGINE=MERGE UNION=(rel.t1) INSERT_METHOD=FIRST", "other", "m",
			") ENGINE=MRG_MyISAM DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci INSERT_METHOD=FIRST UNION=(`rel`.`t1`)",
		},
		{
			// A table the UNION names without a database is in the current one.
			"USE other; CREATE TABLE rel.m3 (a INT) ENGINE=MERGE UNION=(t1)", "rel", "m3",
			") ENGINE=MRG_MyISAM DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci UNION=(`other`.`t1`)",
		},
		{
			"USE rel; CREATE TABLE rel.m2 (a INT) ENGINE=MERGE UNION=(t1) INSERT_METHOD=LAST; ALTER TABLE rel.m2 COMMENT='x'", "rel", "m2",
			") ENGINE=MRG_MyISAM DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci INSERT_METHOD=LAST UNION=(`t1`) COMMENT='x'",
		},
		{
			// LIKE copies neither INSERT_METHOD nor UNION.
			"CREATE TABLE rel.l LIKE rel.m2", "rel", "l",
			") ENGINE=MRG_MyISAM DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='x'",
		},
		{
			// A table of another engine keeps neither.
			"ALTER TABLE rel.m2 ENGINE=MyISAM; ALTER TABLE rel.m2 ENGINE=MERGE", "rel", "m2",
			") ENGINE=MRG_MyISAM DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='x'",
		},
		{
			"CREATE TABLE rel.m4 (a INT) ENGINE=MyISAM; ALTER TABLE rel.m4 UNION=(t1), INSERT_METHOD=LAST, ENGINE=MERGE", "rel", "m4",
			") ENGINE=MRG_MyISAM DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci INSERT_METHOD=LAST UNION=(`t1`)",
		},
		{
			"CREATE TABLE rel.m5 (a INT) ENGINE=MyISAM UNION=(t1) INSERT_METHOD=LAST; ALTER TABLE rel.m5 ENGINE=MERGE", "rel", "m5",
			") ENGINE=MRG_MyISAM DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci",
		},
		{
			// A comma or a dot inside a quoted name is part of the name.
			"USE rel; CREATE TABLE `t,1` (a INT) ENGINE=MyISAM; CREATE DATABASE `o.d`; CREATE TABLE `o.d`.`x.y` (a INT) ENGINE=MyISAM; " +
				"CREATE TABLE m7 (a INT) ENGINE=MERGE UNION=(`t,1`, `o.d`.`x.y`)", "rel", "m7",
			") ENGINE=MRG_MyISAM DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci UNION=(`t,1`,`o.d`.`x.y`)",
		},
		{
			"CREATE TABLE rel.m6 (a INT) ENGINE=MERGE UNION=() INSERT_METHOD=NO", "rel", "m6",
			") ENGINE=MRG_MyISAM DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci",
		},
		{
			`CREATE TABLE rel.s (a INT) STORAGE MEMORY CONNECTION='it''s \\ x' SECONDARY_ENGINE_ATTRIBUTE='{"a": "b"}'; ALTER TABLE rel.s COMMENT='c'`, "rel", "s",
			`) /*!50100 STORAGE MEMORY */ ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='c' CONNECTION='it''s \\ x' /*!80021 SECONDARY_ENGINE_ATTRIBUTE='{"a": "b"}' */`,
		},
		{
			"CREATE TABLE rel.sl LIKE rel.s", "rel", "sl",
			`) /*!50100 STORAGE MEMORY */ ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='c' CONNECTION='it''s \\ x' /*!80021 SECONDARY_ENGINE_ATTRIBUTE='{"a": "b"}' */`,
		},
		{
			"ALTER TABLE rel.s ENGINE=MyISAM; ALTER TABLE rel.s CONNECTION='', SECONDARY_ENGINE_ATTRIBUTE=''", "rel", "s",
			") /*!50100 STORAGE MEMORY */ ENGINE=MyISAM DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='c'",
		},
		{
			"CREATE TABLE rel.ts (a INT) TABLESPACE innodb_system STORAGE DISK; ALTER TABLE rel.ts TABLESPACE innodb_system", "rel", "ts",
			") /*!50100 TABLESPACE `innodb_system` STORAGE DISK */ ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci",
		},
		{
			"CREATE TABLE rel.rf (a INT) ROW_FORMAT=DEFAULT ENGINE=myisam", "rel", "rf",
			") ENGINE=MyISAM DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci",
		},
		{
			"CREATE TABLE rel.ord (a INT) ENGINE=MyISAM TABLESPACE innodb_system STORAGE MEMORY AUTO_INCREMENT=5 MAX_ROWS=10 PACK_KEYS=0 CHECKSUM=1 DELAY_KEY_WRITE=1 ROW_FORMAT=FIXED COMMENT='c' CONNECTION='x' SECONDARY_ENGINE_ATTRIBUTE='{}' STATS_PERSISTENT=1 STATS_AUTO_RECALC=0 STATS_SAMPLE_PAGES=3 MIN_ROWS=1 AVG_ROW_LENGTH=4 KEY_BLOCK_SIZE=2", "rel", "ord",
			") /*!50100 TABLESPACE `innodb_system` STORAGE MEMORY */ ENGINE=MyISAM AUTO_INCREMENT=5 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci MIN_ROWS=1 MAX_ROWS=10 AVG_ROW_LENGTH=4 PACK_KEYS=0 STATS_PERSISTENT=1 STATS_AUTO_RECALC=0 STATS_SAMPLE_PAGES=3 CHECKSUM=1 DELAY_KEY_WRITE=1 ROW_FORMAT=FIXED KEY_BLOCK_SIZE=2 COMMENT='c' CONNECTION='x' /*!80021 SECONDARY_ENGINE_ATTRIBUTE='{}' */",
		},
	} {
		mustExec(t, c, tc.sql)
		text := c.ShowCreateTable(tc.db, tc.table)
		if got := text[strings.LastIndex(text, "\n")+1:]; got != tc.want {
			t.Errorf("%s:\n got %s\nwant %s", tc.sql, got, tc.want)
		}
	}
}

// TestShowCreateTablePrimaryKeyUsing holds a primary key's USING to
// mysql:8.0.46, which writes the one a statement names, as for any other key,
// and drops a HASH InnoDB does not build.
func TestShowCreateTablePrimaryKeyUsing(t *testing.T) {
	c := New()
	mustExec(t, c, `CREATE DATABASE rel; USE rel;
		CREATE TABLE p (a INT, PRIMARY KEY USING HASH (a));
		CREATE TABLE p2 (a INT, PRIMARY KEY (a) USING BTREE) ENGINE=MEMORY;
		CREATE TABLE p3 (a INT NOT NULL);
		ALTER TABLE p3 ADD PRIMARY KEY USING BTREE (a);`)
	for table, want := range map[string]string{
		"p":  "  PRIMARY KEY (`a`)",
		"p2": "  PRIMARY KEY (`a`) USING BTREE",
		"p3": "  PRIMARY KEY (`a`) USING BTREE",
	} {
		lines := strings.Split(c.ShowCreateTable("rel", table), "\n")
		if got := lines[len(lines)-2]; got != want {
			t.Errorf("%s: got %q, want %q", table, got, want)
		}
	}
}
