package driver

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/driver"
	metadatapb "github.com/bytebase/omni/metadata"
	tidbanalysis "github.com/bytebase/omni/tidb/analysis"
	"github.com/bytebase/omni/tidb/internal/testcontainer"
)

// tidb50Schema is a schema in the syntax TiDB 5.0.0 takes, with every kind
// of object it stores that a synced database holds: tables with clustered
// and nonclustered primary keys (an integer key, which 5.0's default
// tidb_enable_clustered_index = INT_ONLY clusters, a string key it does not,
// and both written out), AUTO_RANDOM, SHARD_ROW_ID_BITS with
// PRE_SPLIT_REGIONS, AUTO_ID_CACHE, generated columns, defaults and ON
// UPDATE, an invisible index, a foreign key, character sets of a table and a
// column, RANGE, RANGE COLUMNS and HASH partitions, sequences, and views with
// their options. 5.0 parses KEY and LIST partitioning, CHECK constraints and
// expression indexes but keeps none of them (an expression index refuses
// 8200 without allow-expression-index), so the schema holds none. Statements
// are separated by a blank line.
const tidb50Schema = `CREATE TABLE accounts (
	id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
	email VARCHAR(190) NOT NULL,
	bio TEXT,
	status ENUM('open', 'closed') NOT NULL DEFAULT 'open',
	tags SET('a', 'b', 'c') DEFAULT 'a,b',
	literal_ts VARCHAR(40) NOT NULL DEFAULT 'CURRENT_TIMESTAMP',
	balance DECIMAL(12, 4) NOT NULL DEFAULT 0.0000,
	ratio DOUBLE DEFAULT 1.5,
	doc JSON,
	email_lower VARCHAR(190) GENERATED ALWAYS AS (LOWER(email)) VIRTUAL,
	display_tag VARCHAR(220) GENERATED ALWAYS AS (CONCAT(email, ':', 'v1')) STORED,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
	seen TIMESTAMP NULL DEFAULT NULL,
	born DATE DEFAULT '2000-01-01',
	note VARCHAR(100) CHARACTER SET utf8 COLLATE utf8_general_ci COMMENT 'owner''s note',
	UNIQUE KEY uk_email (email),
	KEY idx_bio_prefix (bio(32)),
	KEY idx_status_created (status, created_at) COMMENT 'status scan',
	KEY idx_ratio (ratio) INVISIBLE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='customer accounts'

CREATE TABLE sharded_events (
	id BIGINT PRIMARY KEY AUTO_RANDOM(5),
	account_id BIGINT NOT NULL,
	payload VARCHAR(128),
	KEY idx_account (account_id),
	CONSTRAINT fk_events_account FOREIGN KEY (account_id) REFERENCES accounts (id) ON DELETE CASCADE ON UPDATE RESTRICT
)

CREATE TABLE random_ids (id BIGINT AUTO_RANDOM PRIMARY KEY, v INT)

CREATE TABLE clustered_codes (
	code VARCHAR(20) NOT NULL,
	region VARCHAR(10) NOT NULL,
	v INT,
	PRIMARY KEY (code, region) CLUSTERED
)

CREATE TABLE implicit_codes (code VARCHAR(20) PRIMARY KEY, v INT)

CREATE TABLE nonclustered_ids (id BIGINT NOT NULL, v INT, PRIMARY KEY (id) NONCLUSTERED) SHARD_ROW_ID_BITS = 4 PRE_SPLIT_REGIONS = 2

CREATE TABLE plain_ids (id INT PRIMARY KEY, v INT NOT NULL DEFAULT 0, UNIQUE KEY uk_v (v))

CREATE TABLE keyless (a INT, b VARCHAR(10) CHARACTER SET latin1 COLLATE latin1_bin) SHARD_ROW_ID_BITS = 3

CREATE TABLE cached_ids (id BIGINT AUTO_INCREMENT PRIMARY KEY, v INT) AUTO_ID_CACHE = 100

CREATE TABLE latin_notes (
	id INT PRIMARY KEY,
	body VARCHAR(50),
	raw VARBINARY(16) DEFAULT 'ab',
	yr YEAR DEFAULT 2020,
	at TIME(2) DEFAULT '10:00:00',
	n INT UNSIGNED ZEROFILL
) DEFAULT CHARSET=latin1 COMMENT='it''s a \\ note'

CREATE TABLE metrics_range (
	ts INT NOT NULL,
	val BIGINT NOT NULL,
	PRIMARY KEY (ts)
) PARTITION BY RANGE (ts) (
	PARTITION p_low VALUES LESS THAN (100) COMMENT 'first',
	PARTITION p_high VALUES LESS THAN MAXVALUE COMMENT 'last'
)

CREATE TABLE metrics_shard (
	ts INT NOT NULL,
	val BIGINT NOT NULL,
	PRIMARY KEY (ts)
) PARTITION BY RANGE (ts) (
	PARTITION p10 VALUES LESS THAN (10) COMMENT 'first tenth',
	PARTITION p2 VALUES LESS THAN (20),
	PARTITION p1 VALUES LESS THAN (30)
)

CREATE TABLE by_year (id INT NOT NULL, d DATE NOT NULL) PARTITION BY RANGE (YEAR(d)) (
	PARTITION p2019 VALUES LESS THAN (2020),
	PARTITION pmax VALUES LESS THAN MAXVALUE
)

CREATE TABLE by_day (id INT NOT NULL, d DATE NOT NULL, PRIMARY KEY (id, d)) PARTITION BY RANGE COLUMNS (d) (
	PARTITION p2020 VALUES LESS THAN ('2021-01-01'),
	PARTITION pmax VALUES LESS THAN (MAXVALUE)
)

CREATE TABLE hashed (id INT NOT NULL, v INT) PARTITION BY HASH (id) PARTITIONS 4

CREATE SEQUENCE seq_orders START WITH 10 INCREMENT BY 2 MINVALUE 1 MAXVALUE 10000 CACHE 50 CYCLE COMMENT='order seq'

CREATE SEQUENCE seq_plain

CREATE SEQUENCE seq_nocache NOCACHE NOCYCLE

CREATE VIEW v_open_accounts AS SELECT id AS acct_id, email AS acct_email FROM accounts WHERE status = 'open'

CREATE VIEW v_named_cols (` + "`renamed_id`" + `) AS SELECT id FROM accounts

CREATE VIEW v_named_cols_ref AS SELECT renamed_id FROM v_named_cols

CREATE ALGORITHM=MERGE SQL SECURITY INVOKER VIEW v_checked AS SELECT id, v FROM plain_ids WHERE v > 0 WITH LOCAL CHECK OPTION

CREATE VIEW v_cascaded AS SELECT id, v FROM plain_ids WHERE v > 0 WITH CASCADED CHECK OPTION

CREATE VIEW v_event_counts AS SELECT a.id, COUNT(e.id) AS n FROM accounts a LEFT JOIN sharded_events e ON e.account_id = a.id GROUP BY a.id

CREATE VIEW v_union AS SELECT id FROM plain_ids UNION ALL SELECT ts FROM metrics_range

CREATE VIEW v_ranked AS SELECT id, ROW_NUMBER() OVER (ORDER BY id) AS rn FROM plain_ids`

// tidb50SchemaChanged is tidb50Schema as a change to it leaves it, in the
// syntax TiDB 5.0.0 takes: columns added, dropped, widened, given another
// default and comment, and moved; indexes added, dropped and made visible;
// a foreign key dropped and another added; AUTO_RANDOM widened,
// SHARD_ROW_ID_BITS and AUTO_ID_CACHE changed; a RANGE partition added and
// one dropped, a RANGE COLUMNS partition added before MAXVALUE, and a HASH
// table given more partitions; a table's comment changed, one table dropped
// and two created; a sequence changed, one dropped and one created; views
// redefined, dropped and created.
const tidb50SchemaChanged = `CREATE TABLE accounts (
	id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
	email VARCHAR(190) NOT NULL,
	phone VARCHAR(20) DEFAULT NULL COMMENT 'added',
	bio MEDIUMTEXT,
	status ENUM('open', 'closed') NOT NULL DEFAULT 'closed',
	tags SET('a', 'b', 'c') DEFAULT 'a,b',
	literal_ts VARCHAR(40) NOT NULL DEFAULT 'CURRENT_TIMESTAMP',
	balance DECIMAL(12, 4) NOT NULL DEFAULT 1.0000,
	ratio DOUBLE DEFAULT 1.5,
	doc JSON,
	email_lower VARCHAR(190) GENERATED ALWAYS AS (LOWER(email)) VIRTUAL,
	display_tag VARCHAR(220) GENERATED ALWAYS AS (CONCAT(email, ':', 'v1')) STORED,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
	seen TIMESTAMP NULL DEFAULT NULL,
	born DATE DEFAULT '2000-01-01',
	note VARCHAR(200) CHARACTER SET utf8 COLLATE utf8_general_ci COMMENT 'owner''s longer note',
	UNIQUE KEY uk_email (email),
	KEY idx_bio_prefix (bio(32)),
	KEY idx_phone (phone),
	KEY idx_ratio (ratio)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='customer accounts, changed'

CREATE TABLE sharded_events (
	id BIGINT PRIMARY KEY AUTO_RANDOM(6),
	account_id BIGINT NOT NULL,
	payload VARCHAR(128),
	KEY idx_account (account_id),
	CONSTRAINT fk_events_account_v2 FOREIGN KEY (account_id) REFERENCES accounts (id) ON DELETE RESTRICT
)

CREATE TABLE random_ids (id BIGINT AUTO_RANDOM PRIMARY KEY, v INT, w INT)

CREATE TABLE clustered_codes (
	code VARCHAR(20) NOT NULL,
	region VARCHAR(10) NOT NULL,
	v BIGINT,
	PRIMARY KEY (code, region) CLUSTERED,
	KEY idx_v (v)
)

CREATE TABLE implicit_codes (code VARCHAR(20) PRIMARY KEY, v INT, w VARCHAR(5) DEFAULT 'x')

CREATE TABLE nonclustered_ids (id BIGINT NOT NULL, v INT, PRIMARY KEY (id) NONCLUSTERED) SHARD_ROW_ID_BITS = 5 PRE_SPLIT_REGIONS = 2

CREATE TABLE plain_ids (id INT PRIMARY KEY, v BIGINT NOT NULL DEFAULT 0, UNIQUE KEY uk_v (v))

CREATE TABLE cached_ids (id BIGINT AUTO_INCREMENT PRIMARY KEY, v INT) AUTO_ID_CACHE = 200

CREATE TABLE latin_notes (
	id INT PRIMARY KEY,
	body VARCHAR(80),
	raw VARBINARY(16) DEFAULT 'ab',
	yr YEAR DEFAULT 2021,
	at TIME(2) DEFAULT '10:00:00',
	n INT UNSIGNED ZEROFILL
) DEFAULT CHARSET=latin1 COMMENT='it''s a changed \\ note'

CREATE TABLE metrics_range (
	ts INT NOT NULL,
	val BIGINT NOT NULL,
	PRIMARY KEY (ts)
) PARTITION BY RANGE (ts) (
	PARTITION p_low VALUES LESS THAN (100) COMMENT 'first',
	PARTITION p_high VALUES LESS THAN MAXVALUE COMMENT 'last'
)

CREATE TABLE metrics_shard (
	ts INT NOT NULL,
	val BIGINT NOT NULL,
	PRIMARY KEY (ts)
) PARTITION BY RANGE (ts) (
	PARTITION p10 VALUES LESS THAN (10) COMMENT 'first tenth',
	PARTITION p1 VALUES LESS THAN (30),
	PARTITION p40 VALUES LESS THAN (40) COMMENT 'added'
)

CREATE TABLE by_year (id INT NOT NULL, d DATE NOT NULL) PARTITION BY RANGE (YEAR(d)) (
	PARTITION p2019 VALUES LESS THAN (2020),
	PARTITION pmax VALUES LESS THAN MAXVALUE
)

CREATE TABLE by_day (id INT NOT NULL, d DATE NOT NULL, PRIMARY KEY (id, d)) PARTITION BY RANGE COLUMNS (d) (
	PARTITION p2020 VALUES LESS THAN ('2021-01-01'),
	PARTITION p2021 VALUES LESS THAN ('2022-01-01'),
	PARTITION pmax VALUES LESS THAN (MAXVALUE)
)

CREATE TABLE hashed (id INT NOT NULL, v INT) PARTITION BY HASH (id) PARTITIONS 6

CREATE TABLE audit_log (
	id BIGINT AUTO_RANDOM(4) PRIMARY KEY,
	account_id BIGINT,
	at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
	KEY idx_audit_account (account_id),
	CONSTRAINT fk_audit_account FOREIGN KEY (account_id) REFERENCES accounts (id)
) COMMENT='created'

CREATE TABLE new_codes (code VARCHAR(20), v INT, PRIMARY KEY (code) NONCLUSTERED) SHARD_ROW_ID_BITS = 2

CREATE SEQUENCE seq_orders START WITH 10 INCREMENT BY 3 MINVALUE 1 MAXVALUE 20000 CACHE 50 CYCLE COMMENT='order seq'

CREATE SEQUENCE seq_plain

CREATE SEQUENCE seq_new START WITH 5 NOCYCLE

CREATE VIEW v_open_accounts AS SELECT id AS acct_id, email AS acct_email, phone FROM accounts WHERE status = 'open'

CREATE VIEW v_named_cols (` + "`renamed_id`" + `) AS SELECT id FROM accounts

CREATE VIEW v_named_cols_ref AS SELECT renamed_id FROM v_named_cols

CREATE ALGORITHM=MERGE SQL SECURITY INVOKER VIEW v_checked AS SELECT id, v FROM plain_ids WHERE v > 1 WITH CASCADED CHECK OPTION

CREATE VIEW v_event_counts AS SELECT a.id, COUNT(e.id) AS n FROM accounts a LEFT JOIN sharded_events e ON e.account_id = a.id GROUP BY a.id

CREATE VIEW v_ranked AS SELECT id, v, ROW_NUMBER() OVER (ORDER BY id) AS rn FROM plain_ids

CREATE VIEW v_audit AS SELECT account_id, COUNT(*) AS n FROM audit_log GROUP BY account_id`

// tidb50BitSchema holds BIT columns, whose type and default TiDB 5.0.0's
// information_schema states otherwise than later releases, apart from
// tidb50Schema so that a gap they make leaves the rest measured.
const tidb50BitSchema = `CREATE TABLE bits (id INT PRIMARY KEY, flags BIT(8) DEFAULT b'101', mask BIT(1) NOT NULL DEFAULT b'0', wide BIT(64))`

// tidb50BitSchemaChanged is tidb50BitSchema with a default changed and a
// column added.
const tidb50BitSchemaChanged = `CREATE TABLE bits (id INT PRIMARY KEY, flags BIT(8) DEFAULT b'111', mask BIT(1) NOT NULL DEFAULT b'0', wide BIT(64), extra BIT(4) DEFAULT b'11')`

// tidb50Schemas are the schemas, each with its changed form, whose
// definitions and migrations TestOutputsOnTiDB50 runs.
var tidb50Schemas = []struct{ name, schema, changed string }{
	{"main", tidb50Schema, tidb50SchemaChanged},
	{"bit", tidb50BitSchema, tidb50BitSchemaChanged},
}

// tidb50Query is a statement of the query corpus: what TiDB 5.0.0 plans
// with EXPLAIN as written. dml marks one that changes rows, whose plan is
// what the driver estimates affected rows from; the others return rows,
// which the driver caps with a LIMIT.
type tidb50Query struct {
	name, text string
	dml        bool
}

// tidb50Queries runs on tidb50Schema. It holds nothing 5.0.0 does not plan
// as written: WITH, which 5.1 added, and VALUES, which 5.0 refuses (1051).
var tidb50Queries = []tidb50Query{
	{name: "select_where", text: "SELECT id, email FROM accounts WHERE status = 'open' AND created_at > '2020-01-01'"},
	{name: "join_group", text: "SELECT a.id, COUNT(*) AS n FROM accounts a JOIN sharded_events e ON e.account_id = a.id GROUP BY a.id HAVING COUNT(*) > 1"},
	{name: "subquery", text: "SELECT * FROM plain_ids WHERE v IN (SELECT ts FROM metrics_range WHERE val > 0)"},
	{name: "window", text: "SELECT id, ROW_NUMBER() OVER (PARTITION BY v ORDER BY id) AS rn FROM plain_ids"},
	{name: "union", text: "SELECT id FROM plain_ids UNION SELECT ts FROM metrics_shard ORDER BY 1 LIMIT 10"},
	{name: "partition_pruned", text: "SELECT * FROM by_day WHERE d >= '2020-06-01'"},
	{name: "view", text: "SELECT * FROM v_event_counts WHERE n > 0"},
	{name: "hint", text: "SELECT /*+ USE_INDEX(accounts, uk_email) */ id FROM accounts WHERE email = 'x'"},
	{name: "for_update", text: "SELECT id FROM plain_ids WHERE id = 1 FOR UPDATE"},
	{name: "sequence", text: "SELECT NEXTVAL(seq_plain)"},
	{name: "table", text: "TABLE plain_ids"},
	{name: "explain_brief", text: "EXPLAIN FORMAT = 'brief' SELECT * FROM plain_ids"},
	{name: "desc_row", text: "DESC FORMAT = 'row' SELECT * FROM plain_ids WHERE id > 1"},
	{name: "insert", text: "INSERT INTO plain_ids (id, v) VALUES (100, 1)", dml: true},
	{name: "insert_select", text: "INSERT INTO plain_ids (id, v) SELECT id + 1000, v FROM plain_ids", dml: true},
	{name: "replace", text: "REPLACE INTO plain_ids VALUES (1, 2)", dml: true},
	{name: "update", text: "UPDATE accounts SET note = 'x' WHERE id = 1", dml: true},
	{name: "update_join", text: "UPDATE accounts a JOIN sharded_events e ON e.account_id = a.id SET a.note = e.payload", dml: true},
	{name: "delete_limit", text: "DELETE FROM sharded_events WHERE account_id = 1 ORDER BY id LIMIT 10", dml: true},
	{name: "alter_table", text: "ALTER TABLE plain_ids ADD COLUMN z INT"},
}

// tidb50Backup is a script prior backup is asked for: setup makes its
// tables and rows, and tables are the tables whose rows the restore must
// give back.
type tidb50Backup struct {
	name, setup, script string
	tables              []string
}

var tidb50Backups = []tidb50Backup{
	{
		name:   "update",
		setup:  "CREATE TABLE b_update (id INT PRIMARY KEY, a INT, b VARCHAR(10)); INSERT INTO b_update VALUES (1, 1, 'x'), (2, 2, 'y'), (3, 3, 'z')",
		script: "UPDATE b_update SET a = a + 10 WHERE id < 3",
		tables: []string{"b_update"},
	},
	{
		name:   "delete_limit",
		setup:  "CREATE TABLE b_delete (id BIGINT AUTO_INCREMENT PRIMARY KEY, v INT); INSERT INTO b_delete (v) VALUES (1), (2), (3)",
		script: "DELETE FROM b_delete WHERE v > 0 ORDER BY id DESC LIMIT 2",
		tables: []string{"b_delete"},
	},
	{
		// The UPDATEs share one backup, whose SELECTs are UNION DISTINCT
		// arms.
		name:   "updates",
		setup:  "CREATE TABLE b_updates (id INT PRIMARY KEY, a INT); INSERT INTO b_updates VALUES (1, 1), (2, 2), (3, 3), (4, 4), (5, 5), (6, 6)",
		script: "UPDATE b_updates SET a = 10 WHERE id = 1;\nUPDATE b_updates SET a = 20 WHERE id = 2;\nUPDATE b_updates SET a = 30 WHERE id = 3;\nUPDATE b_updates SET a = 40 WHERE id = 4;\nUPDATE b_updates SET a = 50 WHERE id = 5;\nUPDATE b_updates SET a = 60 WHERE id = 6;",
		tables: []string{"b_updates"},
	},
	{
		name:   "multi_delete",
		setup:  "CREATE TABLE b_parent (id INT PRIMARY KEY, v INT); CREATE TABLE b_child (id INT PRIMARY KEY, parent INT); INSERT INTO b_parent VALUES (1, 1), (2, 2); INSERT INTO b_child VALUES (1, 1), (2, 1), (3, 2)",
		script: "DELETE p, c FROM b_parent p JOIN b_child c ON c.parent = p.id WHERE p.id = 1",
		tables: []string{"b_parent", "b_child"},
	},
	{
		name:   "update_join",
		setup:  "CREATE TABLE b_target (id INT PRIMARY KEY, v INT); CREATE TABLE b_source (id INT PRIMARY KEY, target INT); INSERT INTO b_target VALUES (1, 1), (2, 2); INSERT INTO b_source VALUES (1, 1), (2, 2)",
		script: "UPDATE b_target t JOIN b_source s ON s.target = t.id SET t.v = s.id + 100 WHERE s.id = 2",
		tables: []string{"b_target"},
	},
	{
		name:   "generated",
		setup:  "CREATE TABLE b_generated (id INT PRIMARY KEY, a INT, g INT AS (a * 2) VIRTUAL, s INT AS (a + 1) STORED); INSERT INTO b_generated (id, a) VALUES (1, 1), (2, 2)",
		script: "UPDATE b_generated SET a = 7 WHERE id = 1",
		tables: []string{"b_generated"},
	},
	{
		name: "auto_random",
		// AUTO_RANDOM draws a key's shard bits at random, which no tape
		// replays, so the setup states its keys and turns the insert back
		// off for the backup.
		setup:  "CREATE TABLE b_random (id BIGINT AUTO_RANDOM PRIMARY KEY, v INT); SET @@allow_auto_random_explicit_insert = 1; INSERT INTO b_random (id, v) VALUES (1, 1), (2, 2); SET @@allow_auto_random_explicit_insert = 0",
		script: "DELETE FROM b_random WHERE v = 1",
		tables: []string{"b_random"},
	},
	{
		name:   "nonclustered",
		setup:  "CREATE TABLE b_sharded (id BIGINT NOT NULL, v INT, PRIMARY KEY (id) NONCLUSTERED) SHARD_ROW_ID_BITS = 2; INSERT INTO b_sharded VALUES (1, 1), (2, 2)",
		script: "UPDATE b_sharded SET v = 5 WHERE id = 2",
		tables: []string{"b_sharded"},
	},
	{
		name:   "clustered_string",
		setup:  "CREATE TABLE b_codes (code VARCHAR(10) NOT NULL, region VARCHAR(5) NOT NULL, v INT, PRIMARY KEY (code, region) CLUSTERED); INSERT INTO b_codes VALUES ('a', 'x', 1), ('b', 'y', 2)",
		script: "DELETE FROM b_codes WHERE code = 'a'",
		tables: []string{"b_codes"},
	},
	{
		name:   "partitioned",
		setup:  "CREATE TABLE b_parted (id INT NOT NULL, d DATE NOT NULL, v INT, PRIMARY KEY (id, d)) PARTITION BY RANGE COLUMNS (d) (PARTITION p0 VALUES LESS THAN ('2021-01-01'), PARTITION p1 VALUES LESS THAN (MAXVALUE)); INSERT INTO b_parted VALUES (1, '2020-01-01', 1), (2, '2022-01-01', 2)",
		script: "UPDATE b_parted SET v = v + 1 WHERE d > '2019-01-01'",
		tables: []string{"b_parted"},
	},
	{
		name:   "keyless",
		setup:  "CREATE TABLE b_keyless (a INT, b INT); INSERT INTO b_keyless VALUES (1, 1), (1, 1), (2, 2)",
		script: "DELETE FROM b_keyless WHERE a = 1",
		tables: []string{"b_keyless"},
	},
}

// tidb50Charsets are the character sets and collations CREATE DATABASE is
// asked for: the ones TiDB 5.0.0 knows, with new_collations_enabled_on_first_bootstrap
// off, as 5.0 starts.
var tidb50Charsets = [][2]string{
	{"utf8mb4", "utf8mb4_bin"},
	{"utf8mb4", "utf8mb4_general_ci"},
	{"utf8mb4", "utf8mb4_unicode_ci"},
	{"utf8", "utf8_bin"},
	{"utf8", "utf8_general_ci"},
	{"latin1", "latin1_bin"},
	{"ascii", "ascii_bin"},
	{"binary", "binary"},
}

// A tidb50Gap is one way TiDB 5.0.0 fails an output omni writes: a statement
// the server refuses, or a schema it restores otherwise than the source
// holds it.
type tidb50Gap struct {
	// statement is a phrase of the statement the server refuses, or of the
	// line of the restored schema that differs.
	statement string
	// err is a phrase of the server's error, or tidb50Differs for a schema
	// that differs.
	err string
	// cause says why, in a line.
	cause string
}

// tidb50Differs is the err of a tidb50Gap whose output runs but leaves a
// schema other than the source's.
const tidb50Differs = "restores otherwise than the source"

// tidb50Gaps lists, by output kind and case (the subtest of
// TestOutputsOnTiDB50 under it), how TiDB 5.0.0 fails what omni writes,
// in the order the output meets them. A listed case passes only while it
// fails exactly so, so an entry cannot hide another failure and cannot
// outlive its gap: a fix fails the case until the entry is removed, and so
// does an entry no case holds. The test prints the entries of a case that
// fails unlisted; its cause is written by hand.
//
// This is the work list. An entry is not a way to make a new failure pass.
// A cause says when a later release fails the same way, as v8.5.5 was
// asked: such a gap is omni's on every release, not 5.0's.
var tidb50Gaps = func() map[string][]tidb50Gap {
	gaps := map[string][]tidb50Gap{
		"definition/main/database":          mainSnapshotGaps,
		"definition/main/dump":              mainSnapshotGaps,
		"definition/main/dump_clustered_on": mainSnapshotGaps,
		"definition/main/objects/restored":  mainSnapshotGaps[1:],
		"definition/bit/database":           bitDefinitionGaps,
		"definition/bit/dump":               bitDefinitionGaps,
		"definition/bit/dump_clustered_on":  bitDefinitionGaps,
		"definition/bit/objects/table/bits": bitDefinitionGaps[:1],
		"definition/bit/objects/restored":   bitDefinitionGaps[1:],
		"explain/text/alter_table": {
			{statement: "EXPLAIN ALTER TABLE ", err: "Error 1064", cause: causeExplainAlter},
		},
		"backup/auto_random": {
			{statement: "INSERT INTO `omni50_backup`.`_1__0_b_random` (`id`,`v`) SELECT", err: "Error 8216", cause: causeBackupAutoRandom},
			{statement: "rows of b_random", err: tidb50Differs, cause: "the restore has no rows to give back, as the backup's INSERT was refused"},
		},
	}
	for _, version := range []string{"5.0.0", "unknown"} {
		gaps["migration/main/empty_to_schema/"+version] = mainSnapshotGaps
		gaps["migration/main/schema_to_changed/"+version] = []tidb50Gap{
			{statement: "ALTER TABLE `by_day` PARTITION BY RANGE COLUMNS", err: "Error 1105", cause: causeRepartitionBeforeMaxvalue},
			{statement: "ALTER TABLE `hashed` PARTITION BY HASH (`id`) PARTITIONS 6", err: "Error 1105", cause: causeRepartitionHash},
			{statement: "ALTER TABLE `metrics_shard` PARTITION BY RANGE", err: "Error 1105", cause: causeRepartitionRange},
			{statement: "table audit_log: KEY `idx_audit_account` (`account_id`), want CONSTRAINT `fk_audit_account`", err: tidb50Differs, cause: causeNoForeignKeys},
			{statement: "table by_day: ", err: tidb50Differs, cause: causeRefusedAbove},
			{statement: "table hashed: ", err: tidb50Differs, cause: causeRefusedAbove},
			{statement: "table metrics_shard: ", err: tidb50Differs, cause: causeRefusedAbove},
			{statement: "want CONSTRAINT `fk_events_account_v2`", err: tidb50Differs, cause: causeNoForeignKeys},
		}
		gaps["migration/main/changed_to_schema/"+version] = []tidb50Gap{
			{statement: "ALTER TABLE `accounts` MODIFY COLUMN `bio` text ", err: "tidb_enable_change_column_type is false", cause: causeChangeColumnType},
			{statement: "ALTER TABLE `accounts` MODIFY COLUMN `note` varchar(100) ", err: "tidb_enable_change_column_type is false", cause: causeChangeColumnType},
			{statement: "ALTER TABLE `by_day` PARTITION BY RANGE COLUMNS", err: "Error 1105", cause: causeRepartitionBeforeMaxvalue},
			{statement: "ALTER TABLE `clustered_codes` MODIFY COLUMN `v` int ", err: "tidb_enable_change_column_type is false", cause: causeChangeColumnType},
			{statement: "ALTER TABLE `hashed` PARTITION BY HASH (`id`) PARTITIONS 4", err: "Error 1105", cause: causeRepartitionHash},
			{statement: "ALTER TABLE `latin_notes` MODIFY COLUMN `body` varchar(50) ", err: "tidb_enable_change_column_type is false", cause: causeChangeColumnType},
			{statement: "ALTER TABLE `metrics_shard` PARTITION BY RANGE", err: "Error 1105", cause: causeRepartitionRange},
			{statement: "ALTER TABLE `plain_ids` MODIFY COLUMN `v` int ", err: "tidb_enable_change_column_type is false", cause: causeChangeColumnType},
			{statement: "AUTO_RANDOM(5)", err: "decreasing auto_random shard bits is not supported", cause: causeAutoRandomNarrowed},
			mainSnapshotGaps[0],
			{statement: "table accounts: ", err: tidb50Differs, cause: causeRefusedAbove},
			{statement: "table by_day: ", err: tidb50Differs, cause: causeRefusedAbove},
			{statement: "table clustered_codes: ", err: tidb50Differs, cause: causeRefusedAbove},
			{statement: "table hashed: ", err: tidb50Differs, cause: causeRefusedAbove},
			{statement: "table latin_notes: ", err: tidb50Differs, cause: causeRefusedAbove},
			{statement: "table metrics_shard: ", err: tidb50Differs, cause: causeRefusedAbove},
			{statement: "table plain_ids: ", err: tidb50Differs, cause: causeRefusedAbove},
			{statement: "table sharded_events: ", err: tidb50Differs, cause: causeRefusedAbove},
		}
		for _, pair := range []string{"empty_to_schema", "schema_to_changed", "changed_to_schema"} {
			gaps["migration/bit/"+pair+"/"+version] = []tidb50Gap{
				{statement: "MetadataMigration", err: `type "bit(8) unsigned": unexpected token`, cause: causeBit},
			}
		}
	}
	for _, q := range tidb50Queries {
		gaps["explain/json/"+q.name] = []tidb50Gap{{statement: "EXPLAIN FORMAT=tidb_json ", err: "Error 1064", cause: causeTiDBJSON}}
	}
	return gaps
}()

// mainSnapshotGaps are how 5.0 restores tidb50Schema from each output that
// writes it whole.
var mainSnapshotGaps = []tidb50Gap{
	{statement: "sequence seq_nocache: ", err: tidb50Differs, cause: causeNoCache},
	{statement: "table latin_notes: `n` int(10) unsigned DEFAULT NULL, want `n` int(10) unsigned zerofill", err: tidb50Differs, cause: causeZerofill},
	{statement: "table sharded_events: KEY `idx_account` (`account_id`), want CONSTRAINT `fk_events_account`", err: tidb50Differs, cause: causeNoForeignKeys},
}

// bitDefinitionGaps are how 5.0 takes a definition of tidb50BitSchema.
var bitDefinitionGaps = []tidb50Gap{
	{statement: "`flags` bit(8) unsigned DEFAULT '\x05'", err: "Error 1064", cause: causeBit},
	{statement: "table bits is missing", err: tidb50Differs, cause: causeRefusedAbove},
}

// The causes of tidb50Gaps.
const (
	causeNoForeignKeys             = "5.0 leaves information_schema.REFERENTIAL_CONSTRAINTS empty, so the sync reads no foreign key (KEY_COLUMN_USAGE and SHOW CREATE TABLE hold them) and no output writes one"
	causeNoCache                   = "5.0 states a NOCACHE sequence as CACHE 0 with CACHE_VALUE 1000 (v8.5.5: 0), and the sync reads CACHE_VALUE alone, so the output writes cache 1000"
	causeZerofill                  = "information_schema.COLUMNS.COLUMN_TYPE leaves ZEROFILL out, on v8.5.5 too, so the sync loses it: not version-specific"
	causeBit                       = "5.0's information_schema.COLUMNS states a BIT column as bit(8) unsigned with its default as raw bytes (v8.5.5: bit(8), b'101'); the sync copies both, 5.0's parser refuses the type, and omni's catalog cannot load it"
	causeRepartitionRange          = "the migration repartitions with ALTER TABLE ... PARTITION BY, which 5.0 refuses (v8.5.5 takes it); 5.0 takes the change as DROP PARTITION p2 and ADD PARTITION p40"
	causeRepartitionBeforeMaxvalue = "the migration repartitions with ALTER TABLE ... PARTITION BY, which 5.0 refuses (v8.5.5 takes it); 5.0 has no form that adds or removes a partition before MAXVALUE in place (REORGANIZE PARTITION is 8200)"
	causeRepartitionHash           = "the migration repartitions with ALTER TABLE ... PARTITION BY, which 5.0 refuses (v8.5.5 takes it); 5.0 has no form that changes a HASH table's partition count in place (ADD and COALESCE PARTITION are 8200)"
	causeChangeColumnType          = "a MODIFY COLUMN that narrows a column needs tidb_enable_change_column_type, which 5.0 starts off (8200); 5.0 runs it after SET SESSION tidb_enable_change_column_type = 1"
	causeAutoRandomNarrowed        = "no release narrows AUTO_RANDOM's shard bits (8216 on v8.5.5 too): not version-specific"
	causeTiDBJSON                  = "FORMAT=tidb_json came in v6.5.0, and 5.0's parser refuses it (1064); 5.0 has no JSON plan, and Explain takes no version to write one it has"
	causeExplainAlter              = "5.0's EXPLAIN plans no ALTER TABLE (1064; v8.5.5 plans it), and Explain takes no version to refuse one"
	causeBackupAutoRandom          = "the backup inserts the AUTO_RANDOM key's values, which TiDB refuses unless allow_auto_random_explicit_insert is on (8216 on v8.5.5 too): not version-specific"
	causeRefusedAbove              = "follows from the statement 5.0 refused above"
)

// TestOutputsOnTiDB50 runs every output omni writes for TiDB on TiDB 5.0.0,
// the oldest release Bytebase supports, and holds the failures to
// tidb50Gaps. Each of tidb50Schemas is created and synced on 5.0.0 with
// omni's driver, and each output of the snapshot runs in an empty database
// there, which must then sync and SHOW CREATE as the schema created directly
// does: the database definition, the dump (also with
// tidb_enable_clustered_index = ON, so that a key 5.0 does not cluster by
// default must be written out), each table's and view's definition, and the
// metadata migrations from an empty database to the schema, between it and
// its changed form and back, each asked for the version the sync records
// and for an unknown one. EXPLAIN in every format the driver offers and the
// result limit run on tidb50Queries, and the affected-rows estimate on its
// DML; the prior backup of each of tidb50Backups, its comment and its
// restore run, and the restore must give the rows back; CREATE DATABASE runs
// for each of tidb50Charsets and must store them.
func TestOutputsOnTiDB50(t *testing.T) {
	const database, backupDatabase = "omni50", "omni50_backup"
	testcontainer.ResetOn(t, testcontainer.TiDB50, func(ctx context.Context, db *sql.DB) error {
		statements := []string{"DROP DATABASE IF EXISTS " + backupDatabase, "DROP DATABASE IF EXISTS " + database}
		for i := range tidb50Charsets {
			statements = append(statements, fmt.Sprintf("DROP DATABASE IF EXISTS omni50_charset_%d", i))
		}
		statements = append(statements, "CREATE DATABASE "+database)
		for _, stmt := range statements {
			if _, err := db.ExecContext(ctx, stmt); err != nil {
				return err
			}
		}
		return nil
	})
	db := testcontainer.OpenWith(t, testcontainer.Options{Role: testcontainer.TiDB50, Database: database, MultiStatements: true})
	a := &tidb50Audit{top: t, db: db, d: &Driver{db: db, databaseName: database}, database: database, seen: map[string]bool{}}
	t.Cleanup(a.unvisited)
	ctx := context.Background()

	instance, err := a.d.SyncInstance(ctx)
	if err != nil {
		t.Fatalf("SyncInstance on TiDB 5.0.0: %v", err)
	}
	version := instance.Version
	if !strings.HasSuffix(version, "-TiDB-v5.0.0") {
		t.Fatalf("the sync records version %q, not TiDB v5.0.0's", version)
	}
	versions := []struct{ name, version string }{{"5.0.0", version}, {"unknown", ""}}

	a.fresh(t)
	empty := tidb50Snapshot{meta: a.sync(t)}
	for _, pair := range tidb50Schemas {
		a.fresh(t)
		a.create(t, pair.changed)
		changed := a.snapshot(t)
		a.fresh(t)
		a.create(t, pair.schema)
		source := a.snapshot(t)
		t.Run("definition/"+pair.name, func(t *testing.T) { a.definitions(t, source) })
		t.Run("migration/"+pair.name, func(t *testing.T) {
			for _, p := range []struct {
				name     string
				from, to tidb50Snapshot
				// start is the schema the migration runs on.
				start string
			}{
				{name: "empty_to_schema", from: empty, to: source},
				{name: "schema_to_changed", from: source, to: changed, start: pair.schema},
				{name: "changed_to_schema", from: changed, to: source, start: pair.changed},
			} {
				for _, v := range versions {
					t.Run(p.name+"/"+v.name, func(t *testing.T) {
						text, err := tidbanalysis.Engine.MetadataMigration(ctx, analysis.MetadataMigrationRequest{
							From:          &analysis.Database{Metadata: p.from.meta},
							To:            &analysis.Database{Metadata: p.to.meta},
							EngineVersion: v.version,
						})
						if err != nil {
							a.judge(t, []tidb50Failure{{what: "MetadataMigration", answer: err.Error()}})
							return
						}
						a.fresh(t)
						a.create(t, p.start)
						failures := a.apply(text)
						failures = append(failures, a.differs(t, p.to)...)
						a.judge(t, failures)
					})
				}
			}
		})
	}

	a.fresh(t)
	a.create(t, tidb50Schema)
	for _, format := range ExplainFormats() {
		t.Run("explain/"+strings.ToLower(format.String()), func(t *testing.T) {
			for _, q := range tidb50Queries {
				t.Run(q.name, func(t *testing.T) {
					a.judge(t, a.query(t, q.text, driver.QueryOptions{Explain: true, ExplainFormat: format}))
				})
			}
		})
	}
	t.Run("limit", func(t *testing.T) {
		for _, q := range tidb50Queries {
			if q.dml || q.name == "alter_table" {
				continue
			}
			t.Run(q.name, func(t *testing.T) {
				a.judge(t, a.query(t, q.text, driver.QueryOptions{Limit: 100}))
			})
		}
	})
	t.Run("estimate", func(t *testing.T) {
		for _, q := range tidb50Queries {
			if !q.dml {
				continue
			}
			t.Run(q.name, func(t *testing.T) {
				var failures []tidb50Failure
				if _, err := a.d.CountAffectedRows(ctx, q.text); err != nil {
					failures = append(failures, tidb50Failure{what: "EXPLAIN " + q.text, answer: err.Error()})
				}
				a.judge(t, failures)
			})
		}
	})

	t.Run("backup", func(t *testing.T) {
		for _, b := range tidb50Backups {
			t.Run(b.name, func(t *testing.T) {
				a.judge(t, a.backup(t, b, version, backupDatabase))
			})
		}
	})

	t.Run("create_database", func(t *testing.T) {
		for i, cs := range tidb50Charsets {
			t.Run(cs[1], func(t *testing.T) {
				name := fmt.Sprintf("omni50_charset_%d", i)
				_, script, err := tidbanalysis.Engine.CreateDatabase(analysis.CreateDatabaseRequest{Name: name, CharacterSet: cs[0], Collation: cs[1]})
				if err != nil {
					t.Fatal(err)
				}
				failures := a.apply(script)
				if len(failures) == 0 {
					var charset, collation string
					if err := db.QueryRowContext(ctx, "SELECT DEFAULT_CHARACTER_SET_NAME, DEFAULT_COLLATION_NAME FROM information_schema.SCHEMATA WHERE SCHEMA_NAME = ?", name).Scan(&charset, &collation); err != nil {
						t.Fatal(err)
					}
					if charset != cs[0] || collation != cs[1] {
						failures = append(failures, tidb50Failure{what: fmt.Sprintf("stored %s %s", charset, collation), answer: tidb50Differs})
					}
					a.mustExec(t, "DROP DATABASE "+name)
				}
				a.judge(t, failures)
			})
		}
	})
}

// definitions runs each definition omni writes of source in an empty
// database, which must then hold source: the database definition, the dump,
// and each table's and view's definition, the tables in the order their
// foreign keys need.
func (a *tidb50Audit) definitions(t *testing.T, source tidb50Snapshot) {
	ctx := context.Background()
	definitions := tidbanalysis.Engine.Definitions()
	t.Run("database", func(t *testing.T) {
		text, err := definitions.Database(source.meta, analysis.DefinitionOptions{})
		if err != nil {
			t.Fatal(err)
		}
		a.restore(t, text, source)
	})
	t.Run("dump", func(t *testing.T) {
		var dump strings.Builder
		if err := a.d.Dump(ctx, &dump, source.meta); err != nil {
			t.Fatal(err)
		}
		a.restore(t, dump.String(), source)
	})
	t.Run("dump_clustered_on", func(t *testing.T) {
		// 5.0 clusters only an integer primary key it is not told about
		// (tidb_enable_clustered_index = INT_ONLY); later releases start
		// with ON and cluster every one. Under ON the dump must still
		// restore each key as the source has it.
		var dump strings.Builder
		if err := a.d.Dump(ctx, &dump, source.meta); err != nil {
			t.Fatal(err)
		}
		a.mustExec(t, "SET SESSION tidb_enable_clustered_index = ON")
		defer a.mustExec(t, "SET SESSION tidb_enable_clustered_index = INT_ONLY")
		a.restore(t, dump.String(), source)
	})
	t.Run("objects", func(t *testing.T) {
		a.fresh(t)
		schema := source.meta.GetSchemas()[0]
		for _, table := range tablesInReferenceOrder(schema.GetTables()) {
			t.Run("table/"+table.GetName(), func(t *testing.T) {
				text, err := definitions.Table("", table, nil)
				if err != nil {
					t.Fatal(err)
				}
				a.judge(t, a.apply(text))
			})
		}
		views := map[string]string{}
		for _, view := range schema.GetViews() {
			text, err := definitions.View("", view)
			if err != nil {
				t.Fatal(err)
			}
			views[view.GetName()] = text
		}
		// A view runs once the views it reads are made: each round runs the
		// views a missing view (1146) refused in the one before, and each
		// view is judged by its last answer.
		refused := map[string][]tidb50Failure{}
		pending := slices.Sorted(maps.Keys(views))
		for len(pending) > 0 {
			var again []string
			for _, name := range pending {
				refused[name] = a.apply(views[name])
				if len(refused[name]) > 0 && strings.Contains(refused[name][0].answer, "Error 1146") {
					again = append(again, name)
				}
			}
			if len(again) == len(pending) {
				break
			}
			pending = again
		}
		for _, name := range slices.Sorted(maps.Keys(views)) {
			t.Run("view/"+name, func(t *testing.T) { a.judge(t, refused[name]) })
		}
		// Definitions writes no sequence.
		want := tidb50Snapshot{meta: proto.CloneOf(source.meta), stored: map[string]string{}}
		want.meta.Schemas[0].Sequences = nil
		for key, create := range source.stored {
			if !strings.HasPrefix(key, "sequence ") {
				want.stored[key] = create
			}
		}
		t.Run("restored", func(t *testing.T) { a.judge(t, a.differs(t, want)) })
	})
}

// tidb50Audit is TestOutputsOnTiDB50's connection to TiDB 5.0.0 and the
// cases it judged.
type tidb50Audit struct {
	top      *testing.T
	db       *sql.DB
	d        *Driver
	database string
	seen     map[string]bool
}

// tidb50Snapshot is a schema as omni's sync reads it and as SHOW CREATE
// states it.
type tidb50Snapshot struct {
	meta *metadatapb.DatabaseSchemaMetadata
	// stored is the SHOW CREATE of each table, view and sequence, by its kind
	// and name.
	stored map[string]string
}

// tidb50Failure is one way an output fails: what is the statement the
// server refused or the line of the schema that differs, and answer the
// server's error or tidb50Differs.
type tidb50Failure struct {
	what, answer string
}

func (a *tidb50Audit) mustExec(t testing.TB, statement string) {
	t.Helper()
	if _, err := a.db.ExecContext(context.Background(), statement); err != nil {
		t.Fatalf("%s: %v", statement, err)
	}
}

// fresh drops the audit's database and creates it empty.
func (a *tidb50Audit) fresh(t testing.TB) {
	t.Helper()
	for _, stmt := range []string{"DROP DATABASE IF EXISTS " + a.database, "CREATE DATABASE " + a.database, "USE " + a.database} {
		a.mustExec(t, stmt)
	}
}

// create runs a schema of statements separated by blank lines.
func (a *tidb50Audit) create(t *testing.T, schema string) {
	t.Helper()
	execCorpus(t, a.db, schema)
}

// apply runs text statement by statement, as the mysql client splits it,
// and returns each statement the server refuses.
func (a *tidb50Audit) apply(text string) []tidb50Failure {
	var failures []tidb50Failure
	for _, stmt := range splitLikeMySQLClient(text) {
		if _, err := a.db.ExecContext(context.Background(), stmt); err != nil {
			failures = append(failures, tidb50Failure{what: stmt, answer: err.Error()})
		}
	}
	return failures
}

func (a *tidb50Audit) sync(t testing.TB) *metadatapb.DatabaseSchemaMetadata {
	t.Helper()
	m, err := a.d.SyncDatabase(context.Background())
	if err != nil {
		t.Fatalf("SyncDatabase on TiDB 5.0.0: %v", err)
	}
	return m
}

// snapshot syncs the audit's database and reads its SHOW CREATE.
func (a *tidb50Audit) snapshot(t testing.TB) tidb50Snapshot {
	t.Helper()
	return tidb50Snapshot{meta: a.sync(t), stored: a.stored(t)}
}

// stored is the SHOW CREATE of each table, view and sequence of the
// audit's database, by its kind and name, without the AUTO_INCREMENT and
// AUTO_RANDOM_BASE counters.
func (a *tidb50Audit) stored(t testing.TB) map[string]string {
	t.Helper()
	ctx := context.Background()
	names := func(query string) [][2]string {
		rows, err := a.db.QueryContext(ctx, query, a.database)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var out [][2]string
		for rows.Next() {
			var name, kind string
			if err := rows.Scan(&name, &kind); err != nil {
				t.Fatal(err)
			}
			out = append(out, [2]string{name, kind})
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		return out
	}
	objects := names("SELECT TABLE_NAME, TABLE_TYPE FROM information_schema.TABLES WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME")
	sequences := names("SELECT SEQUENCE_NAME, 'SEQUENCE' FROM information_schema.SEQUENCES WHERE SEQUENCE_SCHEMA = ? ORDER BY SEQUENCE_NAME")
	stored := map[string]string{}
	show := func(key, query string, columns int) {
		dest := make([]any, columns)
		for i := range dest {
			dest[i] = new(sql.NullString)
		}
		var create string
		dest[1] = &create
		if err := a.db.QueryRowContext(ctx, query).Scan(dest...); err != nil {
			t.Fatalf("%s: %v", query, err)
		}
		stored[key] = comparable(tableCounters.ReplaceAllString(create, ""))
	}
	for _, o := range objects {
		switch {
		case slices.Contains(sequences, [2]string{o[0], "SEQUENCE"}):
		case o[1] == "VIEW":
			show("view "+o[0], "SHOW CREATE VIEW "+quoteBacktick(o[0]), 4)
		default:
			show("table "+o[0], "SHOW CREATE TABLE "+quoteBacktick(o[0]), 2)
		}
	}
	for _, o := range sequences {
		show("sequence "+o[0], "SHOW CREATE SEQUENCE "+quoteBacktick(o[0]), 2)
	}
	return stored
}

// differs returns how the audit's database differs from want: each object
// whose SHOW CREATE is missing, extra or not want's, with the first line
// that differs, and, when they all agree, the sync's difference.
func (a *tidb50Audit) differs(t testing.TB, want tidb50Snapshot) []tidb50Failure {
	t.Helper()
	got := a.snapshot(t)
	var failures []tidb50Failure
	keys := slices.Sorted(maps.Keys(want.stored))
	for key := range got.stored {
		if _, ok := want.stored[key]; !ok {
			keys = append(keys, key)
		}
	}
	for _, key := range keys {
		w, inWant := want.stored[key]
		g, inGot := got.stored[key]
		switch {
		case !inGot:
			failures = append(failures, tidb50Failure{what: key + " is missing", answer: tidb50Differs})
		case !inWant:
			failures = append(failures, tidb50Failure{what: key + " is extra", answer: tidb50Differs})
		case w != g:
			wl, gl := strings.Split(w, "\n"), strings.Split(g, "\n")
			i := 0
			for i < len(wl) && i < len(gl) && wl[i] == gl[i] {
				i++
			}
			line := func(lines []string) string {
				if i < len(lines) {
					return strings.TrimSpace(lines[i])
				}
				return "(end)"
			}
			failures = append(failures, tidb50Failure{what: fmt.Sprintf("%s: %s, want %s", key, line(gl), line(wl)), answer: tidb50Differs})
		}
	}
	if len(failures) > 0 {
		return failures
	}
	if diff := restoreDiff(comparableViews(want.meta), comparableViews(got.meta)); diff != "" {
		return []tidb50Failure{{what: "sync: " + diff, answer: tidb50Differs}}
	}
	return nil
}

// comparable returns a SHOW CREATE as the audit compares it, apart from what
// no release reads as the schema: a table's keys and constraints are sorted,
// which SHOW CREATE TABLE lists in the order they were made and a definition
// writes by name, and a select item loses an alias that repeats its column's
// name, which the catalog writes and the view's column list makes moot.
func comparable(create string) string {
	lines := strings.Split(selfAlias.ReplaceAllStringFunc(create, dropSelfAlias), "\n")
	var at []int
	var keys []string
	for i, line := range lines {
		lines[i] = strings.TrimSuffix(line, ",")
		if keyLine.MatchString(line) {
			at = append(at, i)
			keys = append(keys, lines[i])
		}
	}
	slices.Sort(keys)
	for i, key := range keys {
		lines[at[i]] = key
	}
	return strings.Join(lines, "\n")
}

// comparableViews returns m with its views' definitions as comparable
// leaves them.
func comparableViews(m *metadatapb.DatabaseSchemaMetadata) *metadatapb.DatabaseSchemaMetadata {
	m = proto.CloneOf(m)
	for _, s := range m.GetSchemas() {
		for _, v := range s.GetViews() {
			v.Definition = selfAlias.ReplaceAllStringFunc(v.Definition, dropSelfAlias)
		}
	}
	return m
}

var (
	keyLine   = regexp.MustCompile(`^\s*(?:PRIMARY KEY|UNIQUE KEY|KEY|CONSTRAINT) `)
	selfAlias = regexp.MustCompile("((?:`[^`]+`\\.)?`([^`]+)`) AS `([^`]+)`")
)

// dropSelfAlias drops the alias of a selfAlias match that repeats the
// column's name.
func dropSelfAlias(match string) string {
	m := selfAlias.FindStringSubmatch(match)
	if m[2] == m[3] {
		return m[1]
	}
	return match
}

// restore runs text in an empty database, which must then hold want.
func (a *tidb50Audit) restore(t *testing.T, text string, want tidb50Snapshot) {
	t.Helper()
	a.fresh(t)
	failures := a.apply(text)
	failures = append(failures, a.differs(t, want)...)
	a.judge(t, failures)
}

// query runs text in a driver session with opts and returns its failure.
func (a *tidb50Audit) query(t *testing.T, text string, opts driver.QueryOptions) []tidb50Failure {
	t.Helper()
	ctx := context.Background()
	session, err := a.d.Session(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	results, err := session.Query(ctx, text, opts)
	if err != nil {
		return []tidb50Failure{{what: text, answer: err.Error()}}
	}
	var failures []tidb50Failure
	for _, result := range results {
		if result.Err != nil {
			failures = append(failures, tidb50Failure{what: result.Statement, answer: result.Err.Error()})
		}
	}
	return failures
}

// backup takes the prior backup of b's script, sets the backup's comment,
// runs the script and the restore, and returns what the server refused and
// each table whose rows the restore does not give back.
func (a *tidb50Audit) backup(t *testing.T, b tidb50Backup, version, backupDatabase string) []tidb50Failure {
	t.Helper()
	ctx := context.Background()
	a.fresh(t)
	a.mustExec(t, "DROP DATABASE IF EXISTS "+backupDatabase)
	a.mustExec(t, "CREATE DATABASE "+backupDatabase)
	for _, stmt := range splitLikeMySQLClient(b.setup) {
		a.mustExec(t, stmt)
	}
	meta := a.sync(t)
	catalog := analysis.Catalog{
		ListDatabaseNames: func(context.Context) ([]string, error) { return []string{a.database}, nil },
		GetDatabase: func(_ context.Context, name string) (*analysis.Database, error) {
			if name != a.database {
				return nil, nil
			}
			return &analysis.Database{Name: name, Metadata: meta}, nil
		},
	}
	before := map[string][]string{}
	for _, table := range b.tables {
		before[table] = a.rows(t, table)
	}
	backups, err := tidbanalysis.Engine.Backups(ctx, analysis.BackupRequest{
		DefaultDatabase: a.database,
		SourceDatabase:  a.database,
		BackupDatabase:  backupDatabase,
		TablePrefix:     "_1_",
		Version:         version,
		Catalog:         catalog,
	}, b.script)
	if err != nil {
		t.Fatal(err)
	}
	if len(backups) == 0 {
		t.Fatal("no backup")
	}
	var failures []tidb50Failure
	for _, backup := range backups {
		failures = append(failures, a.apply(sortUnionArms(backup.Statement))...)
		comment, err := tidbanalysis.Engine.BackupComment(analysis.BackupCommentRequest{
			BackupDatabase: backupDatabase,
			BackupTable:    backup.BackupTable,
			Label:          "task 1",
			SourceDatabase: a.database,
			SourceTable:    backup.SourceTable,
		})
		if err != nil {
			t.Fatal(err)
		}
		failures = append(failures, a.apply(comment)...)
	}
	for _, stmt := range splitLikeMySQLClient(b.script) {
		a.mustExec(t, stmt)
	}
	for i := len(backups) - 1; i >= 0; i-- {
		restore, err := tidbanalysis.Engine.RestoreSQL(ctx, analysis.RestoreRequest{
			Script:         b.script,
			SourceDatabase: a.database,
			SourceTable:    backups[i].SourceTable,
			BackupDatabase: backupDatabase,
			BackupTable:    backups[i].BackupTable,
			Start:          backups[i].Start,
			End:            backups[i].End,
			Catalog:        catalog,
		})
		if err != nil {
			t.Fatal(err)
		}
		failures = append(failures, a.apply(restore)...)
	}
	for _, table := range b.tables {
		if got := a.rows(t, table); !slices.Equal(got, before[table]) {
			failures = append(failures, tidb50Failure{what: fmt.Sprintf("rows of %s: %v, before %v", table, got, before[table]), answer: tidb50Differs})
		}
	}
	return failures
}

// rows returns the rows of table, sorted, as text.
func (a *tidb50Audit) rows(t testing.TB, table string) []string {
	t.Helper()
	rows, err := a.db.QueryContext(context.Background(), "SELECT * FROM "+quoteBacktick(table))
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	columns, err := rows.Columns()
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for rows.Next() {
		values := make([]sql.NullString, len(columns))
		dest := make([]any, len(columns))
		for i := range values {
			dest[i] = &values[i]
		}
		if err := rows.Scan(dest...); err != nil {
			t.Fatal(err)
		}
		var fields []string
		for _, v := range values {
			fields = append(fields, fmt.Sprint(v))
		}
		out = append(out, strings.Join(fields, "|"))
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	slices.Sort(out)
	return out
}

// sortUnionArms orders a backup's UNION arms, whose order follows map
// iteration, so the tape sees the same request each run.
func sortUnionArms(statement string) string {
	const union = "\n  UNION DISTINCT\n"
	head, body, ok := strings.Cut(statement, "  (")
	if !ok {
		return statement
	}
	arms := strings.Split(strings.TrimSuffix("  ("+body, ";"), union)
	slices.Sort(arms)
	return head + strings.Join(arms, union) + ";"
}

// tablesInReferenceOrder returns tables with each after the tables its
// foreign keys reference.
func tablesInReferenceOrder(tables []*metadatapb.TableMetadata) []*metadatapb.TableMetadata {
	byName := map[string]*metadatapb.TableMetadata{}
	for _, table := range tables {
		byName[table.GetName()] = table
	}
	var out []*metadatapb.TableMetadata
	written := map[string]bool{}
	var write func(*metadatapb.TableMetadata)
	write = func(table *metadatapb.TableMetadata) {
		if written[table.GetName()] {
			return
		}
		written[table.GetName()] = true
		for _, fk := range table.GetForeignKeys() {
			if referenced := byName[fk.GetReferencedTable()]; referenced != nil {
				write(referenced)
			}
		}
		out = append(out, table)
	}
	for _, table := range tables {
		write(table)
	}
	return out
}

// judge holds the case t's failures to tidb50Gaps.
func (a *tidb50Audit) judge(t *testing.T, failures []tidb50Failure) {
	t.Helper()
	key := strings.TrimPrefix(t.Name(), a.top.Name()+"/")
	a.seen[key] = true
	gaps, listed := tidb50Gaps[key]
	switch {
	case !listed && len(failures) == 0:
	case !listed:
		t.Errorf("TiDB 5.0.0 fails %s; list it in tidb50Gaps:\n%s", key, gapEntry(key, failures))
	case len(failures) == 0:
		t.Errorf("tidb50Gaps lists %s, but TiDB 5.0.0 takes the output: remove the entry", key)
	case !gapsHold(gaps, failures):
		t.Errorf("TiDB 5.0.0 fails %s otherwise than tidb50Gaps records; it fails:\n%s", key, gapEntry(key, failures))
	default:
		t.Logf("known gap: %s", gaps[0].cause)
	}
}

// gapsHold reports whether each failure is its gap's, in order.
func gapsHold(gaps []tidb50Gap, failures []tidb50Failure) bool {
	if len(gaps) != len(failures) {
		return false
	}
	for i, g := range gaps {
		if !strings.Contains(failures[i].what, g.statement) || !strings.Contains(failures[i].answer, g.err) {
			return false
		}
	}
	return true
}

// gapEntry writes failures as the tidb50Gaps entry of key, its causes left
// to be written.
func gapEntry(key string, failures []tidb50Failure) string {
	var b strings.Builder
	fmt.Fprintf(&b, "\t%q: {\n", key)
	for _, f := range failures {
		what := f.what
		if line, _, _ := strings.Cut(strings.TrimSpace(what), "\n"); len(line) > 0 {
			what = line
		}
		fmt.Fprintf(&b, "\t\t{statement: %q, err: %q, cause: \"\"},\n", what, f.answer)
	}
	b.WriteString("\t},")
	return b.String()
}

// unvisited fails an entry of tidb50Gaps no case of a whole run judged.
func (a *tidb50Audit) unvisited() {
	if a.top.Failed() || strings.Contains(runFlag(), "/") {
		return
	}
	for _, key := range slices.Sorted(maps.Keys(tidb50Gaps)) {
		if !a.seen[key] {
			a.top.Errorf("tidb50Gaps lists %s, but no such case ran: remove the entry", key)
		}
	}
}

func runFlag() string {
	if f := flag.Lookup("test.run"); f != nil {
		return f.Value.String()
	}
	return ""
}
