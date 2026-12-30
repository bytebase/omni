package catalog

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/bytebase/omni/enginetest/cputime"
	"github.com/bytebase/omni/metadata"
	"github.com/stretchr/testify/require"
)

func TestDatabaseMetadataEmptyAndMissing(t *testing.T) {
	var nilCatalog *Catalog
	meta := nilCatalog.DatabaseMetadata("app")
	require.Equal(t, "app", meta.Name)
	require.Empty(t, meta.Schemas)

	c := New()
	meta = c.DatabaseMetadata("missing")
	require.Equal(t, "missing", meta.Name)
	require.Empty(t, meta.Schemas)
}

func TestDatabaseMetadataFull(t *testing.T) {
	c := New()
	_, err := c.Exec(`
		CREATE DATABASE app CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
		USE app;

		CREATE TABLE parent (
			id INT AUTO_INCREMENT PRIMARY KEY,
			code VARCHAR(20) NOT NULL DEFAULT 'abc',
			expr_col INT DEFAULT (1 + 2),
			bit_col BIT(3) DEFAULT b'101',
			hex_col BINARY(1) DEFAULT 0x05,
			nullable_col INT,
			ts TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
			gen_stored VARCHAR(30) GENERATED ALWAYS AS (CONCAT(code, '_s')) STORED,
			gen_virt VARCHAR(30) GENERATED ALWAYS AS (CONCAT(code, '_v')) VIRTUAL,
			g0 GEOMETRY NOT NULL SRID 0,
			g4326 POINT NOT NULL SRID 4326,
			secret INT INVISIBLE NOT NULL DEFAULT 0,
			SPATIAL INDEX sp_idx (g4326),
			INDEX fn_idx ((UPPER(code)))
		) ENGINE=InnoDB ROW_FORMAT=DYNAMIC KEY_BLOCK_SIZE=8 STATS_PERSISTENT=0 COMPRESSION='zlib' COMMENT='parent table';

		CREATE TABLE mem_tbl (
			id INT NOT NULL,
			INDEX k_mem (id)
		) ENGINE=MEMORY;

		CREATE TABLE child (
			id INT PRIMARY KEY,
			parent_id INT,
			score INT,
			CONSTRAINT fk_parent FOREIGN KEY (parent_id) REFERENCES parent(id) ON DELETE CASCADE,
			CONSTRAINT chk_score CHECK (score >= 0)
		);

		CREATE TABLE part_tbl (
			id INT NOT NULL,
			yr INT NOT NULL,
			PRIMARY KEY (id, yr)
		) PARTITION BY RANGE (yr)
		SUBPARTITION BY HASH (id) SUBPARTITIONS 2 (
			PARTITION p0 VALUES LESS THAN (2025),
			PARTITION p1 VALUES LESS THAN MAXVALUE
		);

		CREATE TABLE linear_part_tbl (
			id INT NOT NULL
		) PARTITION BY LINEAR HASH (id) PARTITIONS 2;

		CREATE VIEW v_parent (vid, vcode) AS SELECT id, code FROM parent;

		CREATE FUNCTION fn_add(a INT, b INT) RETURNS INT DETERMINISTIC COMMENT 'adds two ints'
		BEGIN
			RETURN a + b;
		END;

		CREATE PROCEDURE proc_noop() COMMENT 'noop proc'
		BEGIN
			SELECT 1;
		END;

		CREATE TRIGGER trg_parent AFTER INSERT ON parent FOR EACH ROW
		BEGIN
			INSERT INTO child(id) VALUES (NEW.id);
		END;

		CREATE TRIGGER trg_z_first AFTER INSERT ON parent FOR EACH ROW PRECEDES trg_parent
		BEGIN
			INSERT INTO child(id) VALUES (NEW.id + 1);
		END;

		CREATE EVENT ev_daily ON SCHEDULE EVERY 1 DAY DO SELECT 1;
	`, nil)
	require.NoError(t, err)

	meta := c.DatabaseMetadata("app")
	require.Equal(t, "app", meta.Name)
	require.Equal(t, "utf8mb4", meta.CharacterSet)
	require.Equal(t, "utf8mb4_unicode_ci", meta.Collation)
	require.Len(t, meta.Schemas, 1)

	s := meta.Schemas[0]
	require.Len(t, s.Tables, 5)
	require.Equal(t, []string{"child", "linear_part_tbl", "mem_tbl", "parent", "part_tbl"}, []string{
		s.Tables[0].Name, s.Tables[1].Name, s.Tables[2].Name, s.Tables[3].Name, s.Tables[4].Name,
	})

	parent := s.Tables[3]
	require.Equal(t, "parent table", parent.Comment)
	require.Equal(t, "InnoDB", parent.Engine)
	require.Contains(t, parent.CreateOptions, "row_format=DYNAMIC")
	require.Contains(t, parent.CreateOptions, "key_block_size=8")
	require.Contains(t, parent.CreateOptions, "stats_persistent=0")
	require.Contains(t, parent.CreateOptions, "compression='zlib'")
	require.Len(t, parent.Columns, 12, "system-hidden functional index column must be excluded")

	cols := map[string]*metadata.ColumnMetadata{}
	for _, col := range parent.Columns {
		cols[col.Name] = col
	}
	require.Equal(t, "AUTO_INCREMENT", cols["id"].Default)
	require.Equal(t, "'abc'", cols["code"].Default)
	require.Equal(t, "((1 + 2))", cols["expr_col"].Default)
	require.Equal(t, "b'101'", cols["bit_col"].Default)
	require.Equal(t, "0x05", cols["hex_col"].Default)
	require.Equal(t, "NULL", cols["nullable_col"].Default)
	require.Equal(t, "CURRENT_TIMESTAMP", cols["ts"].Default)
	require.Equal(t, "CURRENT_TIMESTAMP", cols["ts"].OnUpdate)
	require.Equal(t, metadata.GenerationMetadata_TYPE_STORED, cols["gen_stored"].Generation.Type)
	require.Equal(t, metadata.GenerationMetadata_TYPE_VIRTUAL, cols["gen_virt"].Generation.Type)
	require.NotNil(t, cols["g0"].Srid)
	require.Equal(t, uint32(0), *cols["g0"].Srid)
	require.NotNil(t, cols["g4326"].Srid)
	require.Equal(t, uint32(4326), *cols["g4326"].Srid)
	require.Nil(t, cols["id"].Srid)
	require.True(t, cols["secret"].IsInvisible)
	require.False(t, cols["id"].IsInvisible)

	var spIdx *metadata.IndexMetadata
	for _, idx := range parent.Indexes {
		if idx.Name == "sp_idx" {
			spIdx = idx
		}
	}
	require.NotNil(t, spIdx)
	require.Equal(t, "SPATIAL", spIdx.Type)
	require.Equal(t, []int64{32}, spIdx.KeyLength)

	require.Len(t, parent.Triggers, 2)
	require.Equal(t, []string{"trg_z_first", "trg_parent"}, []string{
		parent.Triggers[0].Name, parent.Triggers[1].Name,
	})
	require.Equal(t, "INSERT", parent.Triggers[1].Event)
	require.Equal(t, "AFTER", parent.Triggers[1].Timing)

	linPart := s.Tables[1]
	require.Len(t, linPart.Partitions, 2)
	require.Equal(t, "2", linPart.Partitions[0].UseDefault)
	require.Len(t, s.Tables[4].Partitions[0].Subpartitions, 2)
	require.Equal(t, "2", s.Tables[4].Partitions[0].Subpartitions[0].UseDefault)

	mem := s.Tables[2]
	require.Len(t, mem.Indexes, 1)
	require.Equal(t, "HASH", mem.Indexes[0].Type)

	// View exports explicit columns.
	require.Len(t, s.Views, 1)
	require.Equal(t, "v_parent", s.Views[0].Name)
	require.Len(t, s.Views[0].Columns, 2)
	require.Equal(t, "vid", s.Views[0].Columns[0].Name)
	require.Equal(t, "vcode", s.Views[0].Columns[1].Name)

	// Routines export full CREATE statements so LoadMetadata round-trips them.
	require.Len(t, s.Functions, 1)
	require.Contains(t, s.Functions[0].Definition, "CREATE")
	require.Contains(t, s.Functions[0].Definition, "FUNCTION `fn_add`")
	require.Equal(t, "adds two ints", s.Functions[0].Comment)
	require.Len(t, s.Procedures, 1)
	require.Contains(t, s.Procedures[0].Definition, "CREATE")
	require.Contains(t, s.Procedures[0].Definition, "PROCEDURE `proc_noop`")
	require.Equal(t, "noop proc", s.Procedures[0].Comment)

	// Round-trip through LoadMetadata preserves objects cleanly.
	reloaded := New()
	report, err := reloaded.LoadMetadata(context.Background(), meta)
	require.NoError(t, err)
	require.Empty(t, report.Degraded)
	require.Empty(t, report.Missing)
	require.Empty(t, report.Incomplete)
	require.Equal(t, []string{"vid", "vcode"}, reloaded.GetDatabase("app").Views["v_parent"].Columns)
	require.NotNil(t, reloaded.GetDatabase("app").Functions["fn_add"])
	require.NotNil(t, reloaded.GetDatabase("app").Procedures["proc_noop"])
	require.Equal(t, 2, reloaded.GetDatabase("app").GetTable("linear_part_tbl").Partitioning.NumParts)
	reloadedExported := reloaded.DatabaseMetadata("app")
	require.Equal(t, []string{"trg_z_first", "trg_parent"}, []string{
		reloadedExported.Schemas[0].Tables[3].Triggers[0].Name,
		reloadedExported.Schemas[0].Tables[3].Triggers[1].Name,
	})

	// Mutating exported FK slices must not mutate catalog state.
	child := s.Tables[0]
	require.Len(t, child.ForeignKeys, 1)
	child.ForeignKeys[0].Columns[0] = "mutated"
	var fkCon *Constraint
	for _, con := range c.GetDatabase("app").GetTable("child").Constraints {
		if con.Type == ConForeignKey {
			fkCon = con
		}
	}
	require.NotNil(t, fkCon)
	require.Equal(t, "parent_id", fkCon.Columns[0])
}

func TestDatabaseMetadataSessionContext(t *testing.T) {
	meta := &metadata.DatabaseSchemaMetadata{
		Name: "app",
		Schemas: []*metadata.SchemaMetadata{{
			Tables: []*metadata.TableMetadata{{
				Name:    "t",
				Columns: []*metadata.ColumnMetadata{{Name: "id", Position: 1, Type: "int"}},
				Triggers: []*metadata.TriggerMetadata{{
					Name:                "trg",
					Timing:              "BEFORE",
					Event:               "INSERT",
					Body:                "BEGIN END",
					SqlMode:             "STRICT_ALL_TABLES",
					CharacterSetClient:  "latin1",
					CollationConnection: "latin1_swedish_ci",
				}},
			}},
			Events: []*metadata.EventMetadata{{
				Name:                "ev",
				ExecuteAt:           "2026-01-01 00:00:00",
				Status:              metadata.EventMetadata_STATUS_ENABLED,
				Body:                "SELECT 1",
				SqlMode:             "NO_ENGINE_SUBSTITUTION",
				CharacterSetClient:  "utf8mb4",
				CollationConnection: "utf8mb4_bin",
				TimeZone:            "+08:00",
			}},
		}},
	}
	c := New()
	report, err := c.LoadMetadata(context.Background(), meta)
	require.NoError(t, err)
	require.Empty(t, report.Degraded)
	require.Empty(t, report.Missing)

	exported := c.DatabaseMetadata("app")
	trg := exported.Schemas[0].Tables[0].Triggers[0]
	require.Equal(t, "STRICT_ALL_TABLES", trg.SqlMode)
	require.Equal(t, "latin1", trg.CharacterSetClient)
	require.Equal(t, "latin1_swedish_ci", trg.CollationConnection)

	ev := exported.Schemas[0].Events[0]
	require.Equal(t, "NO_ENGINE_SUBSTITUTION", ev.SqlMode)
	require.Equal(t, "utf8mb4", ev.CharacterSetClient)
	require.Equal(t, "utf8mb4_bin", ev.CollationConnection)
	require.Equal(t, "+08:00", ev.TimeZone)

	// Triggers created directly from DDL without synced session context must not
	// invent session context on export.
	plain := New()
	_, err = plain.Exec(`CREATE DATABASE app; USE app; CREATE TABLE t (id INT); CREATE TRIGGER tr_plain BEFORE INSERT ON t FOR EACH ROW BEGIN END;`, nil)
	require.NoError(t, err)
	plainTrg := plain.DatabaseMetadata("app").Schemas[0].Tables[0].Triggers[0]
	require.Empty(t, plainTrg.SqlMode)
	require.Empty(t, plainTrg.CharacterSetClient)
	require.Empty(t, plainTrg.CollationConnection)
}

func TestDatabaseMetadataExcludesTempTablesAndSortsIndexes(t *testing.T) {
	c := New()
	_, err := c.Exec(`
		CREATE DATABASE app;
		USE app;
		CREATE TEMPORARY TABLE tmp_scratch (id INT PRIMARY KEY);
		CREATE TABLE items (
			id INT NOT NULL,
			b INT,
			a INT,
			PRIMARY KEY (id),
			KEY idx_zeta (b),
			KEY idx_alpha (a)
		);
	`, &ExecOptions{ContinueOnError: false})
	require.NoError(t, err)

	meta := c.DatabaseMetadata("app")
	require.Len(t, meta.Schemas[0].Tables, 1)
	tbl := meta.Schemas[0].Tables[0]
	require.Equal(t, "items", tbl.Name)
	require.Equal(t, []string{"PRIMARY", "idx_alpha", "idx_zeta"}, []string{
		tbl.Indexes[0].Name,
		tbl.Indexes[1].Name,
		tbl.Indexes[2].Name,
	})
}

func TestDatabaseMetadataRoundTripOptionsConstraintsDefaultsAndKeyAlgorithm(t *testing.T) {
	c := New()
	_, err := c.Exec(`
		CREATE DATABASE app COLLATE utf8mb4_unicode_ci;
		USE app;
		CREATE TABLE ref_tbl (id INT PRIMARY KEY);
		CREATE TABLE full_tbl (
			id INT NOT NULL,
			ref_z INT,
			ref_a INT,
			drop_col INT NULL DEFAULT 7,
			keep_null INT NULL,
			PRIMARY KEY (id),
			CONSTRAINT fk_zeta FOREIGN KEY (ref_z) REFERENCES ref_tbl (id),
			CONSTRAINT fk_alpha FOREIGN KEY (ref_a) REFERENCES ref_tbl (id),
			CONSTRAINT chk_zeta CHECK (id > 0) NOT ENFORCED,
			CONSTRAINT chk_alpha CHECK (id < 1000)
		) KEY_BLOCK_SIZE=8 COMPRESSION='ZLIB' ENCRYPTION='Y' STATS_PERSISTENT=0 STATS_AUTO_RECALC=1 STATS_SAMPLE_PAGES=32 MIN_ROWS=10 MAX_ROWS=100 AVG_ROW_LENGTH=64 PACK_KEYS=1 CHECKSUM=1 DELAY_KEY_WRITE=1;
		ALTER TABLE full_tbl ALTER COLUMN drop_col DROP DEFAULT;
		CREATE TABLE key_alg (
			id INT NOT NULL,
			sub INT NOT NULL
		) PARTITION BY KEY ALGORITHM = 1 (id) PARTITIONS 2;
		CREATE TABLE sub_key_alg (
			id INT NOT NULL,
			sub INT NOT NULL
		) PARTITION BY RANGE (id) SUBPARTITION BY LINEAR KEY ALGORITHM = 1 (sub) SUBPARTITIONS 2 (
			PARTITION p0 VALUES LESS THAN (10),
			PARTITION p1 VALUES LESS THAN MAXVALUE
		);
		CREATE FUNCTION fn_coll() RETURNS INT DETERMINISTIC RETURN 1;
		CREATE PROCEDURE proc_coll() BEGIN SELECT 1; END;
		CREATE ALGORITHM=TEMPTABLE SQL SECURITY INVOKER VIEW v_exec AS SELECT 1 AS x;
	`, &ExecOptions{ContinueOnError: false})
	require.NoError(t, err)

	meta := c.DatabaseMetadata("app")
	s := meta.Schemas[0]
	require.Equal(t, "utf8mb4_unicode_ci", s.Functions[0].DatabaseCollation)
	require.Equal(t, "utf8mb4_unicode_ci", s.Procedures[0].DatabaseCollation)

	full := s.Tables[0]
	require.Equal(t, "full_tbl", full.Name)
	require.Equal(t, []string{"fk_alpha", "fk_zeta"}, []string{full.ForeignKeys[0].Name, full.ForeignKeys[1].Name})
	require.Equal(t, []string{"chk_alpha", "chk_zeta"}, []string{full.CheckConstraints[0].Name, full.CheckConstraints[1].Name})
	require.False(t, full.CheckConstraints[0].NotEnforced)
	require.True(t, full.CheckConstraints[1].NotEnforced)

	cols := map[string]*metadata.ColumnMetadata{}
	for _, col := range full.Columns {
		cols[col.Name] = col
	}
	require.Empty(t, cols["drop_col"].Default)
	require.True(t, cols["drop_col"].DefaultDropped)
	require.Equal(t, "NULL", cols["keep_null"].Default)
	require.False(t, cols["keep_null"].DefaultDropped)

	keyAlg := s.Tables[1]
	require.Equal(t, int32(1), keyAlg.Partitions[0].Algorithm)
	subKeyAlg := s.Tables[3]
	require.Equal(t, int32(1), subKeyAlg.Partitions[0].Subpartitions[0].Algorithm)

	reloaded := New()
	report, err := reloaded.LoadMetadata(context.Background(), meta)
	require.NoError(t, err)
	require.Empty(t, report.Degraded)
	require.Empty(t, report.Missing)
	require.Empty(t, report.Incomplete)

	reloadedFull := reloaded.GetDatabase("app").GetTable("full_tbl")
	require.Equal(t, 8, reloadedFull.KeyBlockSize)
	require.Equal(t, "ZLIB", reloadedFull.Compression)
	require.Equal(t, "Y", reloadedFull.Encryption)
	require.Equal(t, "0", reloadedFull.StatsPersistent)
	require.Equal(t, "1", reloadedFull.StatsAutoRecalc)
	require.Equal(t, "32", reloadedFull.StatsSamplePages)
	require.Equal(t, "10", reloadedFull.MinRows)
	require.Equal(t, "100", reloadedFull.MaxRows)
	require.Equal(t, "64", reloadedFull.AvgRowLength)
	require.Equal(t, "1", reloadedFull.PackKeys)
	require.Equal(t, "1", reloadedFull.Checksum)
	require.Equal(t, "1", reloadedFull.DelayKeyWrite)
	require.True(t, reloadedFull.GetColumn("drop_col").DefaultDropped)
	require.False(t, reloadedFull.GetColumn("keep_null").DefaultDropped)
	require.Equal(t, int32(1), reloaded.DatabaseMetadata("app").Schemas[0].Tables[1].Partitions[0].Algorithm)
	require.Equal(t, int32(1), reloaded.DatabaseMetadata("app").Schemas[0].Tables[3].Partitions[0].Subpartitions[0].Algorithm)
	require.True(t, reloaded.DatabaseMetadata("app").Schemas[0].Tables[0].CheckConstraints[1].NotEnforced)

	require.Len(t, s.Views, 1)
	require.Equal(t, "TEMPTABLE", s.Views[0].Algorithm)
	require.Equal(t, "INVOKER", s.Views[0].SqlSecurity)
	reView := reloaded.GetDatabase("app").Views["v_exec"]
	require.Equal(t, "TEMPTABLE", reView.Algorithm)
	require.Equal(t, "INVOKER", reView.SqlSecurity)
}

func TestDatabaseMetadataViewCheckOptionGIPKNotSecondaryAndCharsetExplicit(t *testing.T) {
	c := New()
	_, err := c.Exec(`
		SET SESSION sql_generate_invisible_primary_key = ON;
		CREATE TABLESPACE ts1 ADD DATAFILE 'ts1.ibd';
		CREATE DATABASE app CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
		USE app;

		CREATE TABLE gipk_tbl (
			name VARCHAR(50),
			cs_col VARCHAR(50) CHARACTER SET latin1,
			col_col VARCHAR(50) COLLATE utf8mb4_bin,
			no_sec INT NOT NULL NOT SECONDARY
		) TABLESPACE ts1;

		CREATE VIEW v_local AS SELECT name FROM gipk_tbl WITH LOCAL CHECK OPTION;
		CREATE VIEW v_cascaded AS SELECT name FROM gipk_tbl WITH CASCADED CHECK OPTION;
	`, &ExecOptions{ContinueOnError: false})
	require.NoError(t, err)

	meta := c.DatabaseMetadata("app")
	s := meta.Schemas[0]
	require.Len(t, s.Views, 2)
	require.Equal(t, "CASCADED", s.Views[0].CheckOption)
	require.Equal(t, "LOCAL", s.Views[1].CheckOption)

	tblMeta := s.Tables[0]
	require.Equal(t, "ts1", tblMeta.Tablespace)
	cols := map[string]*metadata.ColumnMetadata{}
	for _, col := range tblMeta.Columns {
		cols[col.Name] = col
	}
	require.True(t, cols["my_row_id"].IsGeneratedInvisiblePrimaryKey)
	require.Equal(t, int32(1), cols["my_row_id"].Position)
	require.Equal(t, int32(2), cols["name"].Position)
	require.Equal(t, int32(3), cols["cs_col"].Position)
	require.True(t, cols["no_sec"].NotSecondary)
	require.True(t, cols["name"].GetCharsetInherited())
	require.True(t, cols["name"].GetCollationInherited())
	require.False(t, cols["cs_col"].GetCharsetInherited())
	require.True(t, cols["cs_col"].GetCollationInherited())
	require.True(t, cols["col_col"].GetCharsetInherited())
	require.False(t, cols["col_col"].GetCollationInherited())
	require.False(t, cols["no_sec"].GetCharsetInherited())
	require.False(t, cols["no_sec"].GetCollationInherited())

	reloaded := New()
	report, err := reloaded.LoadMetadata(context.Background(), meta)
	require.NoError(t, err)
	require.Empty(t, report.Degraded)
	require.Empty(t, report.Missing)
	require.Empty(t, report.Incomplete)

	reTbl := reloaded.GetDatabase("app").GetTable("gipk_tbl")
	require.Equal(t, "ts1", reTbl.Tablespace)
	require.True(t, reTbl.GetColumn("my_row_id").GeneratedInvisiblePrimaryKey)
	require.True(t, reTbl.GetColumn("no_sec").NotSecondary)
	require.False(t, reTbl.GetColumn("name").CharsetExplicit)
	require.False(t, reTbl.GetColumn("name").CollationExplicit)
	require.True(t, reTbl.GetColumn("cs_col").CharsetExplicit)
	require.False(t, reTbl.GetColumn("cs_col").CollationExplicit)
	require.False(t, reTbl.GetColumn("col_col").CharsetExplicit)
	require.True(t, reTbl.GetColumn("col_col").CollationExplicit)
	require.Equal(t, "LOCAL", reloaded.GetDatabase("app").Views["v_local"].CheckOption)
	require.Equal(t, "CASCADED", reloaded.GetDatabase("app").Views["v_cascaded"].CheckOption)

	// Reloaded GIPK table must match a user target without my_row_id (no phantom DROP).
	target := New()
	_, err = target.Exec(`
		CREATE TABLESPACE ts1 ADD DATAFILE 'ts1.ibd';
		CREATE DATABASE app CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
		USE app;
		CREATE TABLE gipk_tbl (
			name VARCHAR(50),
			cs_col VARCHAR(50) CHARACTER SET latin1,
			col_col VARCHAR(50) COLLATE utf8mb4_bin,
			no_sec INT NOT NULL NOT SECONDARY
		) TABLESPACE ts1;
		CREATE VIEW v_local AS SELECT name FROM gipk_tbl WITH LOCAL CHECK OPTION;
		CREATE VIEW v_cascaded AS SELECT name FROM gipk_tbl WITH CASCADED CHECK OPTION;
	`, nil)
	require.NoError(t, err)
	diff := Diff(reloaded, target)
	require.True(t, diff.IsEmpty(), "unexpected diff after reload: %s", GenerateMigration(reloaded, target, diff).SQL())

	// A table collation change after reload changes no existing column:
	// mysql:8.0.46 keeps name on utf8mb4_unicode_ci after ALTER TABLE ...
	// COLLATE = utf8mb4_0900_ai_ci and shows it with its own COLLATE.
	reloadedAlt := New()
	_, err = reloadedAlt.LoadMetadata(context.Background(), meta)
	require.NoError(t, err)
	_, err = reloadedAlt.Exec(`ALTER TABLE gipk_tbl COLLATE = utf8mb4_0900_ai_ci;`, nil)
	require.NoError(t, err)
	n := NormalizerFor(MySQL80)
	altTbl := reloadedAlt.GetDatabase("app").GetTable("gipk_tbl")
	_, nameColl := n.ResolveColumnCharsetCollation(altTbl, altTbl.GetColumn("name"))
	_, csColl := n.ResolveColumnCharsetCollation(altTbl, altTbl.GetColumn("cs_col"))
	require.Equal(t, "utf8mb4_unicode_ci", nameColl)
	require.Equal(t, "latin1_swedish_ci", csColl)
}

func TestDatabaseMetadataIndexKeyBlockSizeRoundTrip(t *testing.T) {
	c := New()
	_, err := c.Exec(`
		CREATE DATABASE app;
		USE app;
		CREATE TABLE idx_kbs (
			id INT PRIMARY KEY,
			a INT,
			KEY ka (a) KEY_BLOCK_SIZE = 4
		);
	`, nil)
	require.NoError(t, err)

	meta := c.DatabaseMetadata("app")
	tblMeta := meta.Schemas[0].Tables[0]
	var ka *metadata.IndexMetadata
	for _, idx := range tblMeta.Indexes {
		if idx.Name == "ka" {
			ka = idx
		}
	}
	require.NotNil(t, ka)
	require.Equal(t, int64(4), ka.KeyBlockSize)

	reloaded := New()
	report, err := reloaded.LoadMetadata(context.Background(), meta)
	require.NoError(t, err)
	require.Empty(t, report.Degraded)
	require.Empty(t, report.Missing)
	require.Empty(t, report.Incomplete)

	var reKA *Index
	for _, idx := range reloaded.GetDatabase("app").GetTable("idx_kbs").Indexes {
		if idx.Name == "ka" {
			reKA = idx
		}
	}
	require.NotNil(t, reKA)
	require.Equal(t, 4, reKA.KeyBlockSize)

	def, err := DatabaseDefinition(meta, DefinitionOptions{})
	require.NoError(t, err)
	require.Contains(t, def, "KEY `ka` (`a`) KEY_BLOCK_SIZE=4")
}

func TestDatabaseDefinitionFidelityForViewOptionsTablespaceAndComments(t *testing.T) {
	c := New()
	_, err := c.Exec(`
		CREATE TABLESPACE ts_my ADD DATAFILE 'ts_my.ibd';
		CREATE DATABASE app;
		USE app;
		CREATE TABLE doc_tbl (
			id INT PRIMARY KEY,
			note VARCHAR(100) COMMENT 'it''s a \\ path'
		) TABLESPACE ts_my COMMENT='O''Reilly & Co';
		CREATE ALGORITHM=TEMPTABLE SQL SECURITY INVOKER VIEW v_sec AS SELECT id, note FROM doc_tbl WITH LOCAL CHECK OPTION;
	`, nil)
	require.NoError(t, err)

	meta := c.DatabaseMetadata("app")
	def, err := DatabaseDefinition(meta, DefinitionOptions{})
	require.NoError(t, err)
	require.Contains(t, def, "/*!50100 TABLESPACE `ts_my` */")
	require.Contains(t, def, `COMMENT='O\'Reilly & Co'`)
	require.Contains(t, def, `COMMENT 'it\'s a \\ path'`)
	require.Contains(t, def, "CREATE OR REPLACE ALGORITHM=TEMPTABLE SQL SECURITY INVOKER VIEW `v_sec`")
	require.Contains(t, def, "WITH LOCAL CHECK OPTION")

	// Rendered script must execute cleanly into a fresh catalog with matching comments & tablespace.
	// A tablespace is the instance's, so the restoring catalog has it already,
	// as a server restoring the script would.
	restored := New()
	_, err = restored.Exec("CREATE TABLESPACE ts_my ADD DATAFILE 'ts_my.ibd';\nCREATE DATABASE app;\nUSE app;\n"+def, &ExecOptions{ContinueOnError: false})
	require.NoError(t, err)
	reTbl := restored.GetDatabase("app").GetTable("doc_tbl")
	require.Equal(t, "O'Reilly & Co", reTbl.Comment)
	require.Equal(t, `it's a \ path`, reTbl.GetColumn("note").Comment)
	require.Equal(t, "ts_my", reTbl.Tablespace)
	reView := restored.GetDatabase("app").Views["v_sec"]
	require.Equal(t, "TEMPTABLE", reView.Algorithm)
	require.Equal(t, "INVOKER", reView.SqlSecurity)
	require.Equal(t, "LOCAL", reView.CheckOption)
}

func TestDatabaseDefinitionPreservesParentCommentWithExplicitSubpartitions(t *testing.T) {
	meta := &metadata.DatabaseSchemaMetadata{
		Name: "app",
		Schemas: []*metadata.SchemaMetadata{{
			Tables: []*metadata.TableMetadata{{
				Name:    "sub_t",
				Engine:  "InnoDB",
				Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "int", Nullable: false}, {Name: "k", Type: "int", Nullable: false}},
				Partitions: []*metadata.TablePartitionMetadata{{
					Type:       metadata.TablePartitionMetadata_RANGE,
					Expression: "id",
					Name:       "p0",
					Value:      "10",
					Comment:    "p0_parent",
					Subpartitions: []*metadata.TablePartitionMetadata{{
						Type:       metadata.TablePartitionMetadata_HASH,
						Expression: "k",
						Name:       "s0",
						Comment:    "s0_child",
					}, {
						Type:       metadata.TablePartitionMetadata_HASH,
						Expression: "k",
						Name:       "s1",
					}},
				}},
			}},
		}},
	}

	def, err := DatabaseDefinition(meta, DefinitionOptions{})
	require.NoError(t, err)
	require.Contains(t, def, "PARTITION `p0` VALUES LESS THAN (10) ENGINE=InnoDB COMMENT = 'p0_parent'")
	require.Contains(t, def, "SUBPARTITION `s0` ENGINE=InnoDB COMMENT = 's0_child'")

	restored := New()
	_, err = restored.Exec("CREATE DATABASE app;\nUSE app;\n"+def, &ExecOptions{ContinueOnError: false})
	require.NoError(t, err)
	require.Equal(t, "p0_parent", restored.GetDatabase("app").GetTable("sub_t").Partitioning.Partitions[0].Comment)
}

func TestDatabaseDefinitionDefaultDroppedNotSecondaryExplicitCharsetAndImplicitSubpartitions(t *testing.T) {
	c := New()
	_, err := c.Exec(`
		CREATE DATABASE app DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
		USE app;
		CREATE TABLE col_t (
			id INT PRIMARY KEY,
			a VARCHAR(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci,
			b VARCHAR(20),
			c INT NOT NULL NOT SECONDARY,
			d INT DEFAULT 1
		) DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
		ALTER TABLE col_t ALTER COLUMN d DROP DEFAULT;
		CREATE TABLE sub_default (
			id INT NOT NULL,
			k INT NOT NULL
		) PARTITION BY RANGE (id) SUBPARTITION BY HASH (k) (PARTITION p0 VALUES LESS THAN (10));
	`, &ExecOptions{ContinueOnError: false})
	require.NoError(t, err)

	meta := c.DatabaseMetadata("app")
	def, err := DatabaseDefinition(meta, DefinitionOptions{})
	require.NoError(t, err)
	require.Contains(t, def, "`a` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci")
	require.Contains(t, def, "`b` varchar(20) DEFAULT NULL")
	require.Contains(t, def, "`c` int NOT NULL NOT SECONDARY")
	require.Contains(t, def, "ALTER TABLE `col_t` ALTER COLUMN `d` DROP DEFAULT;")
	require.NotContains(t, def, "SUBPARTITION `p0sp0`")
	require.Contains(t, def, "SUBPARTITION BY HASH (`k`)")

	reloaded := New()
	_, err = reloaded.LoadMetadata(context.Background(), meta)
	require.NoError(t, err)
	reSub := reloaded.GetDatabase("app").GetTable("sub_default")
	require.True(t, reSub.Partitioning.UseDefaultSubpartitions)
	require.True(t, reSub.Partitioning.UseDefaultNumSubpartitions)

	execd := New()
	_, err = execd.Exec("CREATE DATABASE app DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;\nUSE app;\n"+def, &ExecOptions{ContinueOnError: false})
	require.NoError(t, err)
	reColT := execd.GetDatabase("app").GetTable("col_t")
	require.True(t, reColT.GetColumn("c").NotSecondary)
	require.True(t, reColT.GetColumn("d").DefaultDropped)
	require.True(t, reColT.GetColumn("a").CharsetExplicit)
	require.False(t, reColT.GetColumn("b").CharsetExplicit)
	reExecSub := execd.GetDatabase("app").GetTable("sub_default")
	require.True(t, reExecSub.Partitioning.UseDefaultSubpartitions)
	require.True(t, reExecSub.Partitioning.UseDefaultNumSubpartitions)
}

func TestDatabaseDefinitionGIPKRestoreAndQuotedHexDefault(t *testing.T) {
	c := New()
	_, err := c.Exec(`
		CREATE DATABASE app;
		USE app;
		CREATE TABLE no_pk (v INT);
		SET SESSION sql_generate_invisible_primary_key = ON;
		CREATE TABLE gipk_t (name VARCHAR(10));
		CREATE TABLE hex_t (
			id INT PRIMARY KEY,
			payload VARBINARY(4) DEFAULT 0x05,
			lower_hex BINARY(1)
		);
	`, &ExecOptions{ContinueOnError: false})
	require.NoError(t, err)
	rawHex := "X'05'"
	rawLowerHex := "x'0a'"
	c.GetDatabase("app").GetTable("hex_t").GetColumn("payload").Default = &rawHex
	c.GetDatabase("app").GetTable("hex_t").GetColumn("lower_hex").Default = &rawLowerHex

	meta := c.DatabaseMetadata("app")
	var hexTbl *metadata.TableMetadata
	for _, tbl := range meta.Schemas[0].Tables {
		if tbl.Name == "hex_t" {
			hexTbl = tbl
		}
	}
	require.NotNil(t, hexTbl)
	require.Equal(t, "X'05'", hexTbl.Columns[1].Default)
	require.Equal(t, "x'0a'", hexTbl.Columns[2].Default)

	reloaded := New()
	report, err := reloaded.LoadMetadata(context.Background(), meta)
	require.NoError(t, err)
	require.Empty(t, report.Incomplete)

	def, err := DatabaseDefinition(meta, DefinitionOptions{})
	require.NoError(t, err)
	require.Contains(t, def, "SQL_GENERATE_INVISIBLE_PRIMARY_KEY=OFF")
	require.Contains(t, def, "SQL_GENERATE_INVISIBLE_PRIMARY_KEY=@OLD_SQL_GENERATE_INVISIBLE_PRIMARY_KEY")
	require.Contains(t, def, "DEFAULT X'05'")
	require.Contains(t, def, "DEFAULT x'0a'")

	// Restoring in a session with GIPK=ON must not trigger error 4108, must not add my_row_id
	// to no-PK snapshot tables, and must keep GIPK=ON afterwards.
	restored := New()
	_, err = restored.Exec("SET SESSION sql_generate_invisible_primary_key = ON;\nCREATE DATABASE app;\nUSE app;\n"+def+"\nCREATE TABLE after_t (v INT);", &ExecOptions{ContinueOnError: false})
	require.NoError(t, err)
	require.Nil(t, restored.GetDatabase("app").GetTable("no_pk").GetColumn("my_row_id"))
	require.NotNil(t, restored.GetDatabase("app").GetTable("gipk_t").GetColumn("my_row_id"))
	require.NotNil(t, restored.GetDatabase("app").GetTable("after_t").GetColumn("my_row_id"))
}

func TestDatabaseMetadataBacktickRoutineEventTriggerIdentifiers(t *testing.T) {
	c := New()
	_, err := c.Exec(""+
		"CREATE DATABASE app; USE app;\n"+
		"CREATE TABLE `t``1` (id INT PRIMARY KEY);\n"+
		"CREATE FUNCTION `fn``1`(`p``a` INT) RETURNS INT DETERMINISTIC RETURN 1;\n"+
		"CREATE PROCEDURE `sp``1`(IN `in``x` INT) SELECT 1;\n"+
		"CREATE EVENT `ev``1` ON SCHEDULE EVERY 1 HOUR DO SELECT 1;\n"+
		"CREATE TRIGGER `tr``1` BEFORE INSERT ON `t``1` FOR EACH ROW SET NEW.id = NEW.id;\n",
		&ExecOptions{ContinueOnError: false},
	)
	require.NoError(t, err)

	meta := c.DatabaseMetadata("app")
	reloaded := New()
	report, err := reloaded.LoadMetadata(context.Background(), meta)
	require.NoError(t, err)
	require.Empty(t, report.Degraded)
	require.Empty(t, report.Missing)
	require.Empty(t, report.Incomplete)

	def, err := DatabaseDefinition(meta, DefinitionOptions{})
	require.NoError(t, err)
	require.Contains(t, def, "FUNCTION `fn``1`(`p``a` INT)")
	require.Contains(t, def, "PROCEDURE `sp``1`(IN `in``x` INT)")
	require.Contains(t, def, "EVENT `ev``1`")

	restored := New()
	_, err = restored.Exec("CREATE DATABASE app;\nUSE app;\n"+def, &ExecOptions{ContinueOnError: false})
	require.NoError(t, err)
	reDB := restored.GetDatabase("app")
	require.NotNil(t, reDB.Functions["fn`1"])
	require.NotNil(t, reDB.Procedures["sp`1"])
	require.NotNil(t, reDB.Events["ev`1"])
	require.NotNil(t, reDB.Triggers["tr`1"])
}

func TestDatabaseMetadataViewColumnTypes(t *testing.T) {
	c := New()
	_, err := c.Exec(`
		CREATE DATABASE vdb;
		USE vdb;
		CREATE TABLE vt (id INT PRIMARY KEY, name VARCHAR(20));
		CREATE VIEW v_types AS
			SELECT id, name, id + 1 AS next_id, COUNT(*) AS cnt, id > 0 AS cmp,
				1 AS lit_int, 2147483648 AS lit_big, 'x' AS lit_str, '' AS lit_empty,
				NULL AS lit_null, TRUE AS lit_bool, 1.5 AS lit_dec
			FROM vt GROUP BY id, name;
	`, &ExecOptions{ContinueOnError: false})
	require.NoError(t, err)

	meta := c.DatabaseMetadata("vdb")
	cols := map[string]*metadata.ColumnMetadata{}
	for _, col := range meta.Schemas[0].Views[0].Columns {
		cols[col.Name] = col
	}
	require.Equal(t, "int", cols["id"].Type)
	require.Equal(t, "varchar(20)", cols["name"].Type)
	require.Equal(t, "bigint", cols["next_id"].Type)
	require.Equal(t, "bigint", cols["cnt"].Type)
	require.Equal(t, "int", cols["cmp"].Type)
	require.Equal(t, "int", cols["lit_int"].Type)
	require.Equal(t, "bigint", cols["lit_big"].Type)
	require.Equal(t, "varchar(1)", cols["lit_str"].Type)
	require.Equal(t, "char(0)", cols["lit_empty"].Type)
	require.Equal(t, "binary(0)", cols["lit_null"].Type)
	require.Equal(t, "int", cols["lit_bool"].Type)
	require.Equal(t, "decimal(2,1)", cols["lit_dec"].Type)
}

func TestDatabaseMetadataDecimalArithmeticAndSkipDumpRoundTrip(t *testing.T) {
	c := New()
	_, err := c.Exec(`
		CREATE DATABASE ddb;
		USE ddb;
		CREATE TABLE dec_t (id INT PRIMARY KEY, d1 DECIMAL(5,2), d2 DECIMAL(3,1));
		CREATE VIEW v_dec AS SELECT
			d1 + d2 AS p,
			d1 - d2 AS m,
			d1 * d2 AS mul,
			d1 / d2 AS dv,
			d1 % d2 AS md,
			-d1 AS neg_d,
			CAST(1 AS DECIMAL(5,2)) + CAST(2 AS DECIMAL(3,1)) AS cp
		FROM dec_t;
	`, &ExecOptions{ContinueOnError: false})
	require.NoError(t, err)

	meta := c.DatabaseMetadata("ddb")
	vcols := map[string]*metadata.ColumnMetadata{}
	for _, col := range meta.Schemas[0].Views[0].Columns {
		vcols[col.Name] = col
	}
	require.Equal(t, "decimal(6,2)", vcols["p"].Type)
	require.Equal(t, "decimal(6,2)", vcols["m"].Type)
	require.Equal(t, "decimal(8,3)", vcols["mul"].Type)
	require.Equal(t, "decimal(10,6)", vcols["dv"].Type)
	require.Equal(t, "decimal(5,2)", vcols["md"].Type)
	require.Equal(t, "decimal(5,2)", vcols["neg_d"].Type)
	require.Equal(t, "decimal(6,2)", vcols["cp"].Type)

	// SkipDump round-trips across LoadMetadata -> DatabaseMetadata.
	skipMeta := &metadata.DatabaseSchemaMetadata{
		Name: "skip_db",
		Schemas: []*metadata.SchemaMetadata{{
			Tables: []*metadata.TableMetadata{{
				Name:     "t_skip",
				SkipDump: true,
				Columns:  []*metadata.ColumnMetadata{{Name: "id", Type: "int", Nullable: false}},
				Triggers: []*metadata.TriggerMetadata{{
					Name: "tr_skip", Event: "INSERT", Timing: "BEFORE", Body: "BEGIN END", SkipDump: true,
				}},
			}},
			Views: []*metadata.ViewMetadata{{
				Name: "v_skip", Definition: "SELECT 1 AS c", SkipDump: true,
			}},
			Functions: []*metadata.FunctionMetadata{{
				Name: "fn_skip", Definition: "CREATE FUNCTION fn_skip() RETURNS INT DETERMINISTIC RETURN 1", SkipDump: true,
			}},
			Procedures: []*metadata.ProcedureMetadata{{
				Name: "sp_skip", Definition: "CREATE PROCEDURE sp_skip() BEGIN END", SkipDump: true,
			}},
		}},
	}
	skipCat := New()
	report, err := skipCat.LoadMetadata(context.Background(), skipMeta)
	require.NoError(t, err)
	require.Empty(t, report.Missing)
	require.Empty(t, report.Degraded)
	out := skipCat.DatabaseMetadata("skip_db")
	require.True(t, out.Schemas[0].Tables[0].SkipDump)
	require.True(t, out.Schemas[0].Tables[0].Triggers[0].SkipDump)
	require.True(t, out.Schemas[0].Views[0].SkipDump)
	require.True(t, out.Schemas[0].Functions[0].SkipDump)
	require.True(t, out.Schemas[0].Procedures[0].SkipDump)
}

func TestDatabaseMetadataStarViewColumnsAndImplicitFKDefaults(t *testing.T) {
	c := New()
	_, err := c.Exec(`
		CREATE DATABASE ref_db;
		USE ref_db;
		CREATE TABLE ref_t (
			id INT NOT NULL PRIMARY KEY,
			code VARCHAR(16) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
			note VARCHAR(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci
		);

		CREATE DATABASE app;
		USE app;
		CREATE TABLE parent (id INT PRIMARY KEY);
		CREATE TABLE child (
			id INT PRIMARY KEY,
			pid INT,
			FOREIGN KEY (pid) REFERENCES parent(id)
		);
		CREATE TABLE local_t (
			id INT NOT NULL PRIMARY KEY,
			code VARCHAR(16) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
			note VARCHAR(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci
		);
		CREATE VIEW v_star AS SELECT * FROM local_t;
		CREATE VIEW v_qual_star AS SELECT local_t.* FROM local_t;
		CREATE VIEW v_cross_star AS SELECT * FROM ref_db.ref_t;
		CREATE VIEW v_left_star AS SELECT a.id AS aid, b.* FROM local_t a LEFT JOIN ref_db.ref_t b ON a.id = b.id;
	`, &ExecOptions{ContinueOnError: false})
	require.NoError(t, err)

	meta := c.DatabaseMetadata("app")
	var childProto *metadata.TableMetadata
	for _, tbl := range meta.Schemas[0].Tables {
		if tbl.Name == "child" {
			childProto = tbl
		}
	}
	require.NotNil(t, childProto)
	require.Len(t, childProto.ForeignKeys, 1)
	require.Equal(t, "NONE", childProto.ForeignKeys[0].MatchType)
	require.Equal(t, "NO ACTION", childProto.ForeignKeys[0].OnDelete)
	require.Equal(t, "NO ACTION", childProto.ForeignKeys[0].OnUpdate)

	viewByName := map[string]*metadata.ViewMetadata{}
	for _, v := range meta.Schemas[0].Views {
		viewByName[v.Name] = v
	}
	for _, vName := range []string{"v_star", "v_qual_star", "v_cross_star"} {
		v := viewByName[vName]
		require.NotNil(t, v, vName)
		require.Len(t, v.Columns, 3, vName)
		require.Equal(t, "int", v.Columns[0].Type, vName)
		require.False(t, v.Columns[0].Nullable, vName)
		require.Empty(t, v.Columns[0].CharacterSet, vName)
		require.Equal(t, "varchar(16)", v.Columns[1].Type, vName)
		require.False(t, v.Columns[1].Nullable, vName)
		require.Equal(t, "utf8mb4", v.Columns[1].CharacterSet, vName)
		require.Equal(t, "utf8mb4_unicode_ci", v.Columns[1].Collation, vName)
		require.Equal(t, "varchar(32)", v.Columns[2].Type, vName)
		require.True(t, v.Columns[2].Nullable, vName)
		require.Equal(t, "utf8mb4", v.Columns[2].CharacterSet, vName)
		require.Equal(t, "utf8mb4_unicode_ci", v.Columns[2].Collation, vName)
	}
	leftV := viewByName["v_left_star"]
	require.Len(t, leftV.Columns, 4)
	require.False(t, leftV.Columns[0].Nullable)
	require.True(t, leftV.Columns[1].Nullable)
	require.True(t, leftV.Columns[2].Nullable)
	require.Equal(t, "utf8mb4", leftV.Columns[2].CharacterSet)
	require.Equal(t, "utf8mb4_unicode_ci", leftV.Columns[2].Collation)

	// Functional index expressions export parenthesized so DatabaseDefinition restores them.
	_, err = c.Exec(`
		CREATE TABLE fn_idx_t (
			id INT NOT NULL PRIMARY KEY,
			a INT NOT NULL,
			b INT NOT NULL,
			code VARCHAR(20),
			INDEX fn_upper ((UPPER(code))),
			INDEX fn_sum (((a) + (b)))
		);
	`, &ExecOptions{ContinueOnError: false})
	require.NoError(t, err)
	fnMeta := c.DatabaseMetadata("app")
	var fnTblMeta *metadata.TableMetadata
	for _, tbl := range fnMeta.Schemas[0].Tables {
		if tbl.Name == "fn_idx_t" {
			fnTblMeta = tbl
		}
	}
	require.NotNil(t, fnTblMeta)
	fnDef, err := DatabaseDefinition(&metadata.DatabaseSchemaMetadata{
		Name:    "app",
		Schemas: []*metadata.SchemaMetadata{{Tables: []*metadata.TableMetadata{fnTblMeta}}},
	}, DefinitionOptions{})
	require.NoError(t, err)
	require.Contains(t, fnDef, "KEY `fn_upper` ((upper(`code`)))")
	require.Contains(t, fnDef, "KEY `fn_sum` ((`a` + `b`))")
	restoredFn := New()
	resFn, err := restoredFn.Exec("CREATE DATABASE app;\nUSE app;\n"+fnDef, &ExecOptions{ContinueOnError: false})
	require.NoError(t, err)
	for _, r := range resFn {
		require.NoError(t, r.Error)
	}
	require.NotNil(t, restoredFn.GetDatabase("app").GetTable("fn_idx_t"))

	// POSITION / LOCATE / INSTR export bigint and same-DB qualified FKs omit ReferencedSchema.
	posCat := New()
	_, err = posCat.Exec(`
		CREATE DATABASE other_db;
		CREATE TABLE other_db.ext_parent (id INT NOT NULL PRIMARY KEY);
		CREATE DATABASE app;
		USE app;
		CREATE TABLE fk_parent (id INT NOT NULL PRIMARY KEY);
		CREATE TABLE fk_qualified (
			id INT NOT NULL PRIMARY KEY,
			pid INT,
			eid INT,
			CONSTRAINT fk_same_qual FOREIGN KEY (pid) REFERENCES app.fk_parent(id),
			CONSTRAINT fk_cross_qual FOREIGN KEY (eid) REFERENCES other_db.ext_parent(id)
		);
		CREATE VIEW v_pos AS SELECT POSITION('x' IN 'xyz') AS p, LOCATE('x', 'xyz') AS l, INSTR('xyz', 'x') AS i;
	`, &ExecOptions{ContinueOnError: false})
	require.NoError(t, err)
	posMeta := posCat.DatabaseMetadata("app")
	var posView *metadata.ViewMetadata
	for _, v := range posMeta.Schemas[0].Views {
		if v.Name == "v_pos" {
			posView = v
		}
	}
	require.NotNil(t, posView)
	require.Len(t, posView.Columns, 3)
	for _, col := range posView.Columns {
		require.Equal(t, "bigint", col.Type, col.Name)
	}
	var qTbl *metadata.TableMetadata
	for _, tbl := range posMeta.Schemas[0].Tables {
		if tbl.Name == "fk_qualified" {
			qTbl = tbl
		}
	}
	require.NotNil(t, qTbl)
	require.Len(t, qTbl.ForeignKeys, 2)
	fkByName := map[string]*metadata.ForeignKeyMetadata{}
	for _, fk := range qTbl.ForeignKeys {
		fkByName[fk.Name] = fk
	}
	require.Empty(t, fkByName["fk_same_qual"].ReferencedSchema)
	require.Equal(t, "other_db", fkByName["fk_cross_qual"].ReferencedSchema)

	// Set-operation views derive metadata across all UNION/INTERSECT/EXCEPT arms.
	unionCat := New()
	_, err = unionCat.Exec(`
		CREATE DATABASE app DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
		USE app;
		CREATE TABLE t1 (
			id INT NOT NULL,
			s CHAR(4) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
			c_bin CHAR(4) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NOT NULL
		);
		CREATE TABLE t2 (
			id BIGINT NULL,
			s VARCHAR(10) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL
		);
		CREATE VIEW v_mix AS SELECT 1 AS c UNION SELECT 'x';
		CREATE VIEW v_tbl AS SELECT id, s FROM t1 UNION SELECT id, s FROM t2;
		CREATE VIEW v_null AS SELECT id FROM t1 UNION SELECT NULL;
		CREATE VIEW v_num AS SELECT 1 AS a UNION SELECT 1.5 AS a;
		CREATE VIEW v_col AS SELECT s FROM t1 UNION SELECT c_bin FROM t1;
		CREATE VIEW v_except AS SELECT id, s FROM t1 EXCEPT SELECT id, s FROM t2;
		CREATE VIEW v_intersect AS SELECT id, s FROM t1 INTERSECT SELECT id, s FROM t2;
	`, &ExecOptions{ContinueOnError: false})
	require.NoError(t, err)
	uViews := map[string]*metadata.ViewMetadata{}
	for _, v := range unionCat.DatabaseMetadata("app").Schemas[0].Views {
		uViews[v.Name] = v
	}
	require.Equal(t, "varchar(2)", uViews["v_mix"].Columns[0].Type)
	require.False(t, uViews["v_mix"].Columns[0].Nullable)
	require.Equal(t, "utf8mb4", uViews["v_mix"].Columns[0].CharacterSet)

	require.Equal(t, "bigint", uViews["v_tbl"].Columns[0].Type)
	require.True(t, uViews["v_tbl"].Columns[0].Nullable)
	require.Equal(t, "varchar(10)", uViews["v_tbl"].Columns[1].Type)
	require.True(t, uViews["v_tbl"].Columns[1].Nullable)
	require.Equal(t, "utf8mb4_unicode_ci", uViews["v_tbl"].Columns[1].Collation)

	require.Equal(t, "int", uViews["v_null"].Columns[0].Type)
	require.True(t, uViews["v_null"].Columns[0].Nullable)
	require.Empty(t, uViews["v_null"].Columns[0].CharacterSet)

	require.Equal(t, "decimal(2,1)", uViews["v_num"].Columns[0].Type)
	require.Equal(t, "utf8mb4_bin", uViews["v_col"].Columns[0].Collation)

	require.Equal(t, "bigint", uViews["v_except"].Columns[0].Type)
	require.False(t, uViews["v_except"].Columns[0].Nullable)
	require.Equal(t, "varchar(10)", uViews["v_except"].Columns[1].Type)
	require.False(t, uViews["v_except"].Columns[1].Nullable)

	require.Equal(t, "bigint", uViews["v_intersect"].Columns[0].Type)
	require.False(t, uViews["v_intersect"].Columns[0].Nullable)

	// MIN/MAX view columns derive their types from their arguments, and unflagged
	// LoadMetadata columns matching table defaults remain inherited.
	mmCat := New()
	_, err = mmCat.Exec(`
		CREATE DATABASE app;
		USE app;
		CREATE TABLE t_mm (id INT NOT NULL, s VARCHAR(20) NOT NULL, d DATE NOT NULL, dec1 DECIMAL(10,2) NOT NULL);
		CREATE VIEW v_mm AS SELECT MIN(id) AS min_id, MAX(s) AS max_s, MIN(d) AS min_d, MAX(dec1) AS max_dec FROM t_mm;
	`, &ExecOptions{ContinueOnError: false})
	require.NoError(t, err)
	var vMM *metadata.ViewMetadata
	for _, v := range mmCat.DatabaseMetadata("app").Schemas[0].Views {
		if v.Name == "v_mm" {
			vMM = v
		}
	}
	require.NotNil(t, vMM)
	require.Equal(t, "int", vMM.Columns[0].Type)
	require.Equal(t, "varchar(20)", vMM.Columns[1].Type)
	require.Equal(t, "date", vMM.Columns[2].Type)
	require.Equal(t, "decimal(10,2)", vMM.Columns[3].Type)

	unflaggedCat := New()
	_, err = unflaggedCat.LoadMetadata(context.Background(), &metadata.DatabaseSchemaMetadata{
		Name:         "app",
		CharacterSet: "utf8mb4",
		Collation:    "utf8mb4_unicode_ci",
		Schemas: []*metadata.SchemaMetadata{{
			Tables: []*metadata.TableMetadata{{
				Name:      "t_unflagged",
				Engine:    "InnoDB",
				Charset:   "utf8mb4",
				Collation: "utf8mb4_unicode_ci",
				Columns: []*metadata.ColumnMetadata{
					{Name: "inh", Position: 1, Type: "varchar(20)", Nullable: true, CharacterSet: "utf8mb4", Collation: "utf8mb4_unicode_ci"},
					{Name: "exp", Position: 2, Type: "varchar(20)", Nullable: true, CharacterSet: "latin1", Collation: "latin1_swedish_ci"},
				},
			}},
		}},
	})
	require.NoError(t, err)
	unTbl := unflaggedCat.GetDatabase("app").GetTable("t_unflagged")
	require.False(t, unTbl.GetColumn("inh").CharsetExplicit)
	require.False(t, unTbl.GetColumn("inh").CollationExplicit)
	require.True(t, unTbl.GetColumn("exp").CharsetExplicit)
	require.True(t, unTbl.GetColumn("exp").CollationExplicit)

	// Unresolved view columns retain supplied snapshot metadata across LoadMetadata -> DatabaseMetadata.
	extCat := New()
	_, err = extCat.LoadMetadata(context.Background(), &metadata.DatabaseSchemaMetadata{
		Name: "app",
		Schemas: []*metadata.SchemaMetadata{{
			Views: []*metadata.ViewMetadata{{
				Name:       "v_ext",
				Definition: "select `unloaded_db`.`ext_tbl`.`id` AS `id`,`unloaded_db`.`ext_tbl`.`name` AS `name` from `unloaded_db`.`ext_tbl`",
				Columns: []*metadata.ColumnMetadata{
					{Name: "id", Position: 1, Type: "int", Nullable: false},
					{Name: "name", Position: 2, Type: "varchar(32)", Nullable: true, CharacterSet: "utf8mb4", Collation: "utf8mb4_unicode_ci"},
				},
			}},
		}},
	})
	require.NoError(t, err)
	reExt := extCat.DatabaseMetadata("app").Schemas[0].Views[0]
	require.Len(t, reExt.Columns, 2)
	require.Equal(t, "id", reExt.Columns[0].Name)
	require.Equal(t, "int", reExt.Columns[0].Type)
	require.False(t, reExt.Columns[0].Nullable)
	require.Equal(t, "name", reExt.Columns[1].Name)
	require.Equal(t, "varchar(32)", reExt.Columns[1].Type)
	require.True(t, reExt.Columns[1].Nullable)
	require.Equal(t, "utf8mb4", reExt.Columns[1].CharacterSet)
	require.Equal(t, "utf8mb4_unicode_ci", reExt.Columns[1].Collation)

	// Aggregate types (SUM/AVG) and nullability (SUM/AVG/MIN/MAX/GROUP_CONCAT nullable, COUNT not null),
	// typed temporal defaults (SET DEFAULT DATE '...'), and routine normalization (no DEFINER / RETURNS CHARSET).
	aggCat := New()
	_, err = aggCat.Exec(`
		CREATE DATABASE app DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
		USE app;
		CREATE TABLE t_agg (
			i INT NOT NULL,
			b BIGINT NOT NULL,
			f FLOAT NOT NULL,
			d DOUBLE NOT NULL,
			dec1 DECIMAL(10,2) NOT NULL,
			dt DATE DEFAULT NULL
		);
		ALTER TABLE t_agg ALTER COLUMN dt SET DEFAULT DATE '2020-01-01';
		CREATE VIEW v_agg AS SELECT
			SUM(i) AS s_i, SUM(b) AS s_b, SUM(f) AS s_f, SUM(d) AS s_d, SUM(dec1) AS s_dec,
			AVG(i) AS a_i, AVG(b) AS a_b, AVG(f) AS a_f, AVG(d) AS a_d, AVG(dec1) AS a_dec,
			MIN(i) AS mn_i, MAX(i) AS mx_i, COUNT(*) AS cnt, GROUP_CONCAT(i) AS gc_i
		FROM t_agg;
		CREATE FUNCTION fn_str(s VARCHAR(10)) RETURNS VARCHAR(10) CHARSET utf8mb4 DETERMINISTIC RETURN s;
		CREATE PROCEDURE sp_noop() BEGIN SELECT 1; END;
	`, &ExecOptions{ContinueOnError: false})
	require.NoError(t, err)
	aggMeta := aggCat.DatabaseMetadata("app")
	aggViewCols := map[string]*metadata.ColumnMetadata{}
	for _, col := range aggMeta.Schemas[0].Views[0].Columns {
		aggViewCols[col.Name] = col
	}
	require.Equal(t, "decimal(32,0)", aggViewCols["s_i"].Type)
	require.True(t, aggViewCols["s_i"].Nullable)
	require.Equal(t, "decimal(41,0)", aggViewCols["s_b"].Type)
	require.Equal(t, "double", aggViewCols["s_f"].Type)
	require.Equal(t, "double", aggViewCols["s_d"].Type)
	require.Equal(t, "decimal(32,2)", aggViewCols["s_dec"].Type)
	require.Equal(t, "decimal(14,4)", aggViewCols["a_i"].Type)
	require.True(t, aggViewCols["a_i"].Nullable)
	require.Equal(t, "decimal(23,4)", aggViewCols["a_b"].Type)
	require.Equal(t, "double", aggViewCols["a_f"].Type)
	require.Equal(t, "double", aggViewCols["a_d"].Type)
	require.Equal(t, "decimal(14,6)", aggViewCols["a_dec"].Type)
	require.True(t, aggViewCols["mn_i"].Nullable)
	require.True(t, aggViewCols["mx_i"].Nullable)
	require.False(t, aggViewCols["cnt"].Nullable)
	require.True(t, aggViewCols["gc_i"].Nullable)

	dtCol := aggMeta.Schemas[0].Tables[0].Columns[5]
	require.Equal(t, "'2020-01-01'", dtCol.Default)
	aggDef, err := DatabaseDefinition(aggMeta, DefinitionOptions{})
	require.NoError(t, err)
	require.Contains(t, aggDef, "DEFAULT '2020-01-01'")

	fnDefSQL := aggMeta.Schemas[0].Functions[0].Definition
	require.True(t, strings.HasPrefix(fnDefSQL, "CREATE FUNCTION "))
	require.NotContains(t, fnDefSQL, "DEFINER=")
	require.NotContains(t, fnDefSQL, "CHARSET utf8mb4")
	spDefSQL := aggMeta.Schemas[0].Procedures[0].Definition
	require.True(t, strings.HasPrefix(spDefSQL, "CREATE PROCEDURE "))
	require.NotContains(t, spDefSQL, "DEFINER=")

	// CASE and control-flow functions (COALESCE, IFNULL, NULLIF, IF) derive
	// result column types and nullability matching mysql:8.0.46.
	ctrlCat := New()
	_, err = ctrlCat.Exec(`
		CREATE DATABASE app;
		USE app;
		CREATE TABLE t_ctrl (
			ni INT NULL,
			ti TINYINT NOT NULL,
			id INT NOT NULL,
			d DECIMAL(10,2) NOT NULL,
			f FLOAT NOT NULL,
			c CHAR(4) NOT NULL,
			c6 CHAR(6) NOT NULL,
			v VARCHAR(20) NOT NULL,
			dt DATE NOT NULL,
			ts TIMESTAMP NOT NULL
		);
		CREATE VIEW v_ctrl AS SELECT
			COALESCE(id, 0) AS coal_int,
			COALESCE(NULL, ni, id) AS coal_null_int,
			COALESCE(ni, NULL) AS coal_nullable,
			COALESCE(id, d) AS coal_int_dec,
			COALESCE(c, c6) AS coal_char,
			IFNULL(ti, ti) AS ifnull_ti,
			IFNULL(id, 0) AS ifnull_int,
			IFNULL(v, 'abc') AS ifnull_str,
			NULLIF(ti, 1) AS nullif_ti,
			NULLIF(id, 0) AS nullif_int,
			NULLIF(c, 'xy') AS nullif_char,
			NULLIF(d, 0) AS nullif_dec,
			IF(ni > 0, id, 0) AS if_int,
			IF(id > 0, id, 1.5) AS if_int_dec,
			IF(id > 0, NULL, id) AS if_null_int,
			IF(id > 0, c, v) AS if_char_varchar,
			IF(id > 0, dt, ts) AS if_dt_ts,
			CASE WHEN id > 0 THEN id ELSE 0 END AS case_int,
			CASE WHEN id > 0 THEN ti END AS case_ti_noelse,
			CASE id WHEN 1 THEN 'a' ELSE 'bbb' END AS case_str,
			CASE WHEN id > 0 THEN f ELSE d END AS case_f_d
		FROM t_ctrl;
	`, &ExecOptions{ContinueOnError: false})
	require.NoError(t, err)
	ctrlCols := map[string]*metadata.ColumnMetadata{}
	for _, col := range ctrlCat.DatabaseMetadata("app").Schemas[0].Views[0].Columns {
		ctrlCols[col.Name] = col
	}
	require.Equal(t, "bigint", ctrlCols["coal_int"].Type)
	require.False(t, ctrlCols["coal_int"].Nullable)
	require.Equal(t, "bigint", ctrlCols["coal_null_int"].Type)
	require.False(t, ctrlCols["coal_null_int"].Nullable)
	require.True(t, ctrlCols["coal_nullable"].Nullable)
	require.Equal(t, "decimal(12,2)", ctrlCols["coal_int_dec"].Type)
	require.Equal(t, "varchar(6)", ctrlCols["coal_char"].Type)
	require.Equal(t, "tinyint", ctrlCols["ifnull_ti"].Type)
	require.False(t, ctrlCols["ifnull_ti"].Nullable)
	require.Equal(t, "bigint", ctrlCols["ifnull_int"].Type)
	require.Equal(t, "varchar(20)", ctrlCols["ifnull_str"].Type)
	require.Equal(t, "int", ctrlCols["nullif_ti"].Type)
	require.True(t, ctrlCols["nullif_ti"].Nullable)
	require.Equal(t, "bigint", ctrlCols["nullif_int"].Type)
	require.True(t, ctrlCols["nullif_int"].Nullable)
	require.Equal(t, "varchar(4)", ctrlCols["nullif_char"].Type)
	require.Equal(t, "decimal(10,2)", ctrlCols["nullif_dec"].Type)
	require.Equal(t, "bigint", ctrlCols["if_int"].Type)
	require.False(t, ctrlCols["if_int"].Nullable)
	require.Equal(t, "decimal(11,1)", ctrlCols["if_int_dec"].Type)
	require.Equal(t, "bigint", ctrlCols["if_null_int"].Type)
	require.True(t, ctrlCols["if_null_int"].Nullable)
	require.Equal(t, "varchar(20)", ctrlCols["if_char_varchar"].Type)
	require.Equal(t, "datetime", ctrlCols["if_dt_ts"].Type)
	require.Equal(t, "bigint", ctrlCols["case_int"].Type)
	require.False(t, ctrlCols["case_int"].Nullable)
	require.Equal(t, "int", ctrlCols["case_ti_noelse"].Type)
	require.True(t, ctrlCols["case_ti_noelse"].Nullable)
	require.Equal(t, "varchar(3)", ctrlCols["case_str"].Type)
	require.Equal(t, "double", ctrlCols["case_f_d"].Type)

	// Scalar function view columns resolve types matching mysql:8.0.46.
	fnCat := New()
	_, err = fnCat.Exec(`
		CREATE DATABASE app;
		USE app;
		CREATE TABLE t_fn (
			i INT NOT NULL,
			f FLOAT NOT NULL,
			dbl DOUBLE NOT NULL,
			d DECIMAL(10,2) NOT NULL,
			c CHAR(4) NOT NULL,
			v VARCHAR(32) NOT NULL,
			txt TEXT NOT NULL,
			j JSON NOT NULL,
			dt DATE NOT NULL,
			dtm6 DATETIME(6) NOT NULL,
			tm4 TIME(4) NOT NULL
		);
		CREATE VIEW v_fn AS SELECT
			JSON_UNQUOTE(JSON_EXTRACT(j, '$.a')) AS ju,
			JSON_EXTRACT(j, '$.a') AS je,
			JSON_TYPE(j) AS jt,
			LOWER(v) AS lw_v,
			UPPER(c) AS up_c,
			TRIM(txt) AS tr_txt,
			REPLACE(v, 'a', 'bb') AS rp_v,
			SUBSTRING(v, 2, 5) AS sub_v,
			SUBSTRING(v, 2) AS sub_v2,
			LEFT(v, 5) AS lf_v,
			RIGHT(c, 2) AS rg_c,
			LPAD(v, 10, 'x') AS lp_v,
			REPEAT(c, 3) AS rep_c,
			CONCAT(c, v) AS cc_cv,
			CONCAT_WS(',', c, v) AS ccw,
			SPACE(5) AS sp_5,
			FORMAT(d, 2) AS fmt_d,
			ABS(i) AS abs_i,
			ABS(f) AS abs_f,
			ABS(dbl) AS abs_dbl,
			ABS(d) AS abs_d,
			CEIL(d) AS ceil_d,
			FLOOR(d) AS fl_d,
			ROUND(d, 1) AS rnd_d,
			ROUND(dbl, 2) AS rnd_dbl,
			TRUNCATE(d, 1) AS trn_d,
			MOD(i, 3) AS mod_i,
			MOD(d, 3) AS mod_d,
			LENGTH(v) AS len_v,
			JSON_VALID(v) AS jv,
			NOW(6) AS fn_now6,
			NOW(0) AS fn_now0,
			CURRENT_TIMESTAMP(3) AS fn_ct3,
			SYSDATE(6) AS fn_sys6,
			LOCALTIMESTAMP(3) AS fn_lts3,
			UTC_TIMESTAMP(6) AS fn_utcts6,
			CURTIME(6) AS fn_curt6,
			CURRENT_TIME(3) AS fn_curt3,
			TIME(dtm6) AS fn_time_dtm6,
			TIMESTAMP(dt, tm4) AS fn_ts_dt_tm4
		FROM t_fn;
	`, &ExecOptions{ContinueOnError: false})
	require.NoError(t, err)
	fnCols := map[string]*metadata.ColumnMetadata{}
	for _, col := range fnCat.DatabaseMetadata("app").Schemas[0].Views[0].Columns {
		fnCols[col.Name] = col
	}
	require.Equal(t, "longtext", fnCols["ju"].Type)
	require.Equal(t, "json", fnCols["je"].Type)
	require.Equal(t, "varchar(17)", fnCols["jt"].Type)
	require.Equal(t, "varchar(32)", fnCols["lw_v"].Type)
	require.Equal(t, "varchar(4)", fnCols["up_c"].Type)
	require.Equal(t, "mediumtext", fnCols["tr_txt"].Type)
	require.Equal(t, "varchar(32)", fnCols["rp_v"].Type)
	require.Equal(t, "varchar(5)", fnCols["sub_v"].Type)
	require.Equal(t, "varchar(31)", fnCols["sub_v2"].Type)
	require.Equal(t, "varchar(5)", fnCols["lf_v"].Type)
	require.Equal(t, "varchar(2)", fnCols["rg_c"].Type)
	require.Equal(t, "varchar(10)", fnCols["lp_v"].Type)
	require.Equal(t, "varchar(12)", fnCols["rep_c"].Type)
	require.Equal(t, "varchar(36)", fnCols["cc_cv"].Type)
	require.Equal(t, "varchar(37)", fnCols["ccw"].Type)
	require.Equal(t, "varchar(5)", fnCols["sp_5"].Type)
	require.Equal(t, "varchar(48)", fnCols["fmt_d"].Type)
	require.Equal(t, "bigint", fnCols["abs_i"].Type)
	require.False(t, fnCols["abs_i"].Nullable)
	require.Equal(t, "double", fnCols["abs_f"].Type)
	require.Equal(t, "double", fnCols["abs_dbl"].Type)
	require.Equal(t, "decimal(10,2)", fnCols["abs_d"].Type)
	require.Equal(t, "bigint", fnCols["ceil_d"].Type)
	require.Equal(t, "bigint", fnCols["fl_d"].Type)
	require.Equal(t, "decimal(10,1)", fnCols["rnd_d"].Type)
	require.Equal(t, "double", fnCols["rnd_dbl"].Type)
	require.Equal(t, "decimal(9,1)", fnCols["trn_d"].Type)
	require.Equal(t, "bigint", fnCols["mod_i"].Type)
	require.True(t, fnCols["mod_i"].Nullable)
	require.Equal(t, "decimal(10,2)", fnCols["mod_d"].Type)
	require.True(t, fnCols["mod_d"].Nullable)
	require.Equal(t, "bigint", fnCols["len_v"].Type)
	require.Equal(t, "bigint", fnCols["jv"].Type)
	require.Equal(t, "datetime(6)", fnCols["fn_now6"].Type)
	require.Equal(t, "datetime", fnCols["fn_now0"].Type)
	require.Equal(t, "datetime(3)", fnCols["fn_ct3"].Type)
	require.Equal(t, "datetime(6)", fnCols["fn_sys6"].Type)
	require.Equal(t, "datetime(3)", fnCols["fn_lts3"].Type)
	require.Equal(t, "datetime(6)", fnCols["fn_utcts6"].Type)
	require.Equal(t, "time(6)", fnCols["fn_curt6"].Type)
	require.Equal(t, "time(3)", fnCols["fn_curt3"].Type)
	require.Equal(t, "time(6)", fnCols["fn_time_dtm6"].Type)
	require.Equal(t, "datetime(4)", fnCols["fn_ts_dt_tm4"].Type)
}

func TestViewMetadataScalarSubqueryAndTemporalArithmetic(t *testing.T) {
	c := New()
	_, err := c.Exec(`
		CREATE DATABASE app;
		USE app;
		CREATE TABLE t (
			id INT NOT NULL PRIMARY KEY,
			ti TINYINT NOT NULL,
			ui INT UNSIGNED NOT NULL,
			ch CHAR(5) NOT NULL,
			d DATE NOT NULL,
			dt DATETIME NOT NULL,
			dt3 DATETIME(3) NOT NULL,
			ts TIMESTAMP(6) NOT NULL,
			tm TIME NOT NULL,
			tm2 TIME(2) NOT NULL,
			s VARCHAR(20) NOT NULL
		);
		CREATE VIEW v AS SELECT
			(SELECT id FROM t LIMIT 1) AS sq_id,
			(SELECT ti FROM t LIMIT 1) AS sq_ti,
			(SELECT ui FROM t LIMIT 1) AS sq_ui,
			(SELECT ch FROM t LIMIT 1) AS sq_ch,
			(SELECT COUNT(*) FROM t) AS sq_cnt,
			EXISTS(SELECT 1 FROM t) AS ex,
			id IN (SELECT id FROM t) AS in_col,
			TIMESTAMPDIFF(DAY, d, dt) AS td_day,
			TIMESTAMPDIFF(MICROSECOND, dt, dt3) AS td_us,
			DATEDIFF(dt, d) AS dd,
			DATE_ADD(d, INTERVAL 1 DAY) AS da_d_day,
			DATE_ADD(d, INTERVAL 1 HOUR) AS da_d_hr,
			DATE_ADD(d, INTERVAL 1 MICROSECOND) AS da_d_us,
			DATE_ADD(d, INTERVAL '1.5' SECOND_MICROSECOND) AS da_d_sms,
			DATE_ADD(dt3, INTERVAL 1 DAY) AS da_dt3_day,
			DATE_ADD(dt, INTERVAL 1 MICROSECOND) AS da_dt_us,
			DATE_ADD(ts, INTERVAL 1 DAY) AS da_ts_day,
			DATE_ADD(tm2, INTERVAL 1 MICROSECOND) AS da_tm2_us,
			DATE_ADD(s, INTERVAL 1 DAY) AS da_s_day,
			DATE_SUB(d, INTERVAL 1 DAY) AS ds_d_day,
			ADDDATE(d, 5) AS ad_d_int,
			SUBDATE(d, 5) AS sd_d_int,
			TIMESTAMPADD(HOUR, 1, d) AS ta_d_hr,
			TIMESTAMPADD(MICROSECOND, 1, dt) AS ta_dt_us,
			TIMESTAMPADD(DAY, 1, dt3) AS ta_dt3_day,
			d + INTERVAL 1 DAY AS op_d_day,
			d + INTERVAL 1 HOUR AS op_d_hr,
			INTERVAL 1 DAY + d AS op_iv_d,
			d - INTERVAL 1 DAY AS op_d_sub,
			TIMEDIFF(dt3, dt) AS tdiff_dt,
			TIMEDIFF(tm2, tm) AS tdiff_tm,
			COALESCE((SELECT id FROM t LIMIT 1), 0) AS sq_coalesce,
			(SELECT d FROM t LIMIT 1) + INTERVAL 1 DAY AS sq_interval
		FROM t;
	`, nil)
	require.NoError(t, err)

	meta := c.DatabaseMetadata("app")
	var v *metadata.ViewMetadata
	for _, vm := range meta.GetSchemas()[0].GetViews() {
		if vm.Name == "v" {
			v = vm
			break
		}
	}
	require.NotNil(t, v)
	cols := map[string]*metadata.ColumnMetadata{}
	for _, col := range v.GetColumns() {
		cols[col.Name] = col
	}

	require.Equal(t, "bigint", cols["sq_id"].Type)
	require.True(t, cols["sq_id"].Nullable)
	require.Equal(t, "int", cols["sq_ti"].Type)
	require.True(t, cols["sq_ti"].Nullable)
	require.Equal(t, "bigint unsigned", cols["sq_ui"].Type)
	require.True(t, cols["sq_ui"].Nullable)
	require.Equal(t, "varchar(5)", cols["sq_ch"].Type)
	require.True(t, cols["sq_ch"].Nullable)
	require.Equal(t, "bigint", cols["sq_cnt"].Type)
	require.True(t, cols["sq_cnt"].Nullable)
	require.Equal(t, "int", cols["ex"].Type)
	require.False(t, cols["ex"].Nullable)
	require.Equal(t, "int", cols["in_col"].Type)
	require.True(t, cols["in_col"].Nullable)

	require.Equal(t, "bigint", cols["td_day"].Type)
	require.True(t, cols["td_day"].Nullable)
	require.Equal(t, "bigint", cols["td_us"].Type)
	require.Equal(t, "int", cols["dd"].Type)
	require.True(t, cols["dd"].Nullable)
	require.Equal(t, "date", cols["da_d_day"].Type)
	require.True(t, cols["da_d_day"].Nullable)
	require.Equal(t, "datetime", cols["da_d_hr"].Type)
	require.Equal(t, "datetime(6)", cols["da_d_us"].Type)
	require.Equal(t, "datetime(6)", cols["da_d_sms"].Type)
	require.Equal(t, "datetime(3)", cols["da_dt3_day"].Type)
	require.Equal(t, "datetime(6)", cols["da_dt_us"].Type)
	require.Equal(t, "datetime(6)", cols["da_ts_day"].Type)
	require.Equal(t, "time(6)", cols["da_tm2_us"].Type)
	require.Equal(t, "varchar(29)", cols["da_s_day"].Type)
	require.Equal(t, "date", cols["ds_d_day"].Type)
	require.Equal(t, "date", cols["ad_d_int"].Type)
	require.Equal(t, "date", cols["sd_d_int"].Type)
	require.Equal(t, "datetime", cols["ta_d_hr"].Type)
	require.Equal(t, "datetime(6)", cols["ta_dt_us"].Type)
	require.Equal(t, "datetime(3)", cols["ta_dt3_day"].Type)
	require.Equal(t, "date", cols["op_d_day"].Type)
	require.Equal(t, "datetime", cols["op_d_hr"].Type)
	require.Equal(t, "date", cols["op_iv_d"].Type)
	require.Equal(t, "date", cols["op_d_sub"].Type)
	require.Equal(t, "time(3)", cols["tdiff_dt"].Type)
	require.Equal(t, "time(2)", cols["tdiff_tm"].Type)
	require.Equal(t, "bigint", cols["sq_coalesce"].Type)
	require.Equal(t, "date", cols["sq_interval"].Type)
}

func TestViewPredicateNullabilityAndTableOptionsRoundTrip(t *testing.T) {
	c := New()
	_, err := c.Exec(`
		CREATE DATABASE app;
		USE app;
		CREATE TABLE opt_t (id INT PRIMARY KEY) ENGINE=InnoDB AUTOEXTEND_SIZE=8388608 SECONDARY_ENGINE=RAPID;
		CREATE TABLE p_t (id INT NOT NULL, nc INT NULL, nn INT NOT NULL);
		CREATE VIEW v_pred AS SELECT
			nc BETWEEN 1 AND 2 AS b_nc,
			nn BETWEEN 1 AND 2 AS b_nn,
			1 BETWEEN NULL AND 2 AS b_null,
			nc IN (1, 2) AS in_nc,
			nn IN (1, 2) AS in_nn,
			1 IN (NULL, 2) AS in_null,
			nc AND TRUE AS and_nc,
			nn AND TRUE AS and_nn,
			TRUE OR NULL AS or_null,
			NOT nc AS not_nc,
			NOT nn AS not_nn,
			nc IS NULL AS isnull_nc,
			nc IS TRUE AS istrue_nc,
			nc <=> 1 AS ns_nc
		FROM p_t;
	`, nil)
	require.NoError(t, err)

	meta := c.DatabaseMetadata("app")
	var optTbl *metadata.TableMetadata
	for _, tm := range meta.GetSchemas()[0].GetTables() {
		if tm.Name == "opt_t" {
			optTbl = tm
		}
	}
	require.NotNil(t, optTbl)
	require.Contains(t, optTbl.CreateOptions, "autoextend_size=8388608")
	require.Contains(t, optTbl.CreateOptions, "secondary_engine='RAPID'")

	reloaded := New()
	report, err := reloaded.LoadMetadata(context.Background(), meta)
	require.NoError(t, err)
	require.Empty(t, report.Degraded)
	require.Empty(t, report.Missing)
	require.Empty(t, report.Incomplete)

	reOpt := reloaded.GetDatabase("app").GetTable("opt_t")
	require.Equal(t, uint64(8388608), reOpt.AutoExtendSize)
	require.Equal(t, "RAPID", reOpt.SecondaryEngine)

	var vp *metadata.ViewMetadata
	for _, vm := range meta.GetSchemas()[0].GetViews() {
		if vm.Name == "v_pred" {
			vp = vm
		}
	}
	require.NotNil(t, vp)
	cols := map[string]*metadata.ColumnMetadata{}
	for _, col := range vp.GetColumns() {
		cols[col.Name] = col
	}
	require.True(t, cols["b_nc"].Nullable)
	require.False(t, cols["b_nn"].Nullable)
	require.True(t, cols["b_null"].Nullable)
	require.True(t, cols["in_nc"].Nullable)
	require.False(t, cols["in_nn"].Nullable)
	require.True(t, cols["in_null"].Nullable)
	require.True(t, cols["and_nc"].Nullable)
	require.False(t, cols["and_nn"].Nullable)
	require.True(t, cols["or_null"].Nullable)
	require.True(t, cols["not_nc"].Nullable)
	require.False(t, cols["not_nn"].Nullable)
	require.False(t, cols["isnull_nc"].Nullable)
	require.False(t, cols["istrue_nc"].Nullable)
	require.False(t, cols["ns_nc"].Nullable)
}

func TestDatabaseDefinitionPreservesTablespaceQuotesAndParenColumnIndex(t *testing.T) {
	tsMeta := &metadata.DatabaseSchemaMetadata{
		Name: "app",
		Schemas: []*metadata.SchemaMetadata{{
			Tables: []*metadata.TableMetadata{{
				Name:       "ts_tbl",
				Engine:     "InnoDB",
				Tablespace: "`ts_bt`",
				Columns: []*metadata.ColumnMetadata{
					{Name: "id", Position: 1, Type: "int"},
					{Name: "a(b", Position: 2, Type: "int", Nullable: true},
				},
				Indexes: []*metadata.IndexMetadata{
					{Name: "idx_paren", Expressions: []string{"a(b"}, Type: "BTREE", Visible: true},
				},
			}, {
				Name:       "ts_only_quotes",
				Engine:     "InnoDB",
				Tablespace: "\"\"",
				Columns: []*metadata.ColumnMetadata{
					{Name: "id", Position: 1, Type: "int"},
				},
			}},
		}},
	}
	def, err := DatabaseDefinition(tsMeta, DefinitionOptions{})
	require.NoError(t, err)
	require.Contains(t, def, "/*!50100 TABLESPACE ```ts_bt``` */")
	require.Contains(t, def, "/*!50100 TABLESPACE `\"\"` */")
	require.Contains(t, def, "KEY `idx_paren` (`a(b`)")

	reloaded := New()
	report, err := reloaded.LoadMetadata(context.Background(), tsMeta)
	require.NoError(t, err)
	require.Empty(t, report.Missing)
	require.Empty(t, report.Degraded)
	require.Empty(t, report.Incomplete)

	reMeta := reloaded.DatabaseMetadata("app")
	var foundTS, foundEmptyQuoteTS, foundIdx bool
	for _, tbl := range reMeta.GetSchemas()[0].GetTables() {
		if tbl.Name == "ts_tbl" && tbl.Tablespace == "`ts_bt`" {
			foundTS = true
			for _, idx := range tbl.GetIndexes() {
				if idx.Name == "idx_paren" && len(idx.Expressions) == 1 && idx.Expressions[0] == "a(b" {
					foundIdx = true
				}
			}
		}
		if tbl.Name == "ts_only_quotes" && tbl.Tablespace == "\"\"" {
			foundEmptyQuoteTS = true
		}
	}
	require.True(t, foundTS)
	require.True(t, foundEmptyQuoteTS)
	require.True(t, foundIdx)
}

func TestViewLikeExprMetadata(t *testing.T) {
	c := New()
	_, err := c.Exec(`
		CREATE DATABASE app;
		USE app;
		CREATE TABLE t (
			id INT NOT NULL PRIMARY KEY,
			s_nn VARCHAR(20) NOT NULL,
			s_null VARCHAR(20) NULL
		);
		CREATE VIEW v_like AS SELECT
			s_nn LIKE 'a%' AS l_nn,
			s_null LIKE 'a%' AS l_null,
			s_nn NOT LIKE 'a%' AS nl_nn,
			s_null NOT LIKE 'a%' AS nl_null,
			s_nn LIKE s_null AS l_pat_null,
			s_nn LIKE 'a!%' ESCAPE '!' AS l_esc_nn,
			s_null LIKE 'a!%' ESCAPE '!' AS l_esc_null
		FROM t;
	`, nil)
	require.NoError(t, err)

	meta := c.DatabaseMetadata("app")
	cols := map[string]*metadata.ColumnMetadata{}
	for _, col := range meta.GetSchemas()[0].GetViews()[0].GetColumns() {
		cols[col.Name] = col
	}

	require.Equal(t, "int", cols["l_nn"].Type)
	require.False(t, cols["l_nn"].Nullable)
	require.Equal(t, "int", cols["l_null"].Type)
	require.True(t, cols["l_null"].Nullable)
	require.Equal(t, "int", cols["nl_nn"].Type)
	require.False(t, cols["nl_nn"].Nullable)
	require.Equal(t, "int", cols["nl_null"].Type)
	require.True(t, cols["nl_null"].Nullable)
	require.Equal(t, "int", cols["l_pat_null"].Type)
	require.True(t, cols["l_pat_null"].Nullable)
	require.Equal(t, "int", cols["l_esc_nn"].Type)
	require.False(t, cols["l_esc_nn"].Nullable)
	require.Equal(t, "int", cols["l_esc_null"].Type)
	require.True(t, cols["l_esc_null"].Nullable)
}

func TestPartitionAndSubpartitionTablespaceRoundTrip(t *testing.T) {
	c := New()
	results, err := c.Exec(`
		CREATE TABLESPACE ts_p0 ADD DATAFILE 'ts_p0.ibd';
		CREATE TABLESPACE ts_sp0 ADD DATAFILE 'ts_sp0.ibd';
		CREATE TABLESPACE ts_sp1 ADD DATAFILE 'ts_sp1.ibd';
		CREATE DATABASE app;
		USE app;
	`, nil)
	require.NoError(t, err)
	for _, r := range results {
		require.NoError(t, r.Error)
	}

	// MySQL InnoDB permits innodb_file_per_table on partitioned tables via DDL,
	// while DefineTable / LoadMetadata also preserve custom partition tablespaces.
	partSQL := `CREATE TABLE part_ts (
		id INT NOT NULL,
		yr INT NOT NULL,
		PRIMARY KEY (id, yr)
	) PARTITION BY RANGE (yr) (
		PARTITION p0 VALUES LESS THAN (2025) TABLESPACE = innodb_file_per_table,
		PARTITION p1 VALUES LESS THAN MAXVALUE
	)`
	subpartMeta := &metadata.DatabaseSchemaMetadata{
		Name: "app",
		Schemas: []*metadata.SchemaMetadata{{
			Name: "app",
			Tables: []*metadata.TableMetadata{{
				Name:   "subpart_ts",
				Engine: "InnoDB",
				Columns: []*metadata.ColumnMetadata{
					{Name: "id", Position: 1, Type: "int"},
					{Name: "yr", Position: 2, Type: "int"},
				},
				Partitions: []*metadata.TablePartitionMetadata{
					{
						Name:       "p0",
						Type:       metadata.TablePartitionMetadata_RANGE,
						Expression: "yr",
						Value:      "2025",
						Subpartitions: []*metadata.TablePartitionMetadata{
							{
								Name:       "sp0",
								Type:       metadata.TablePartitionMetadata_HASH,
								Expression: "id",
								Tablespace: stringPtr("ts_sp0"),
							},
							{
								Name:       "sp1",
								Type:       metadata.TablePartitionMetadata_HASH,
								Expression: "id",
								Tablespace: stringPtr("ts_sp1"),
							},
						},
					},
					{
						Name:       "p1",
						Type:       metadata.TablePartitionMetadata_RANGE,
						Expression: "yr",
						Value:      "MAXVALUE",
						Tablespace: stringPtr("ts_p0"),
						Subpartitions: []*metadata.TablePartitionMetadata{
							{
								Name:       "sp2",
								Type:       metadata.TablePartitionMetadata_HASH,
								Expression: "id",
								Tablespace: stringPtr("ts_p0"),
							},
							{
								Name:       "sp3",
								Type:       metadata.TablePartitionMetadata_HASH,
								Expression: "id",
								Tablespace: stringPtr("ts_p0"),
							},
						},
					},
				},
			}},
		}},
	}
	res, err := c.Exec(partSQL, nil)
	require.NoError(t, err)
	for _, r := range res {
		require.NoError(t, r.Error)
	}
	_, err = c.LoadMetadataInto(context.Background(), subpartMeta, "app")
	require.NoError(t, err)

	meta := c.DatabaseMetadata("app")
	tables := map[string]*metadata.TableMetadata{}
	for _, tbl := range meta.GetSchemas()[0].GetTables() {
		tables[tbl.Name] = tbl
	}
	require.Equal(t, "innodb_file_per_table", tables["part_ts"].Partitions[0].GetTablespace())
	require.Nil(t, tables["part_ts"].Partitions[1].Tablespace)
	require.Equal(t, "ts_sp0", tables["subpart_ts"].Partitions[0].Subpartitions[0].GetTablespace())
	require.Equal(t, "ts_sp1", tables["subpart_ts"].Partitions[0].Subpartitions[1].GetTablespace())
	require.Equal(t, "ts_p0", tables["subpart_ts"].Partitions[1].GetTablespace())
	require.Equal(t, "ts_p0", tables["subpart_ts"].Partitions[1].Subpartitions[0].GetTablespace())

	def, err := DatabaseDefinition(meta, DefinitionOptions{})
	require.NoError(t, err)
	require.Contains(t, def, "TABLESPACE = `innodb_file_per_table`")
	require.Contains(t, def, "TABLESPACE = `ts_sp0`")
	require.Contains(t, def, "TABLESPACE = `ts_sp1`")
	require.Contains(t, def, "TABLESPACE = `ts_p0`")

	reloaded := New()
	report, err := reloaded.LoadMetadata(context.Background(), meta)
	require.NoError(t, err)
	require.Empty(t, report.Missing)
	require.Empty(t, report.Degraded)
	require.Empty(t, report.Incomplete)

	reMeta := reloaded.DatabaseMetadata("app")
	reTables := map[string]*metadata.TableMetadata{}
	for _, tbl := range reMeta.GetSchemas()[0].GetTables() {
		reTables[tbl.Name] = tbl
	}
	require.Equal(t, "innodb_file_per_table", reTables["part_ts"].Partitions[0].GetTablespace())
	require.Nil(t, reTables["part_ts"].Partitions[1].Tablespace)
	require.Equal(t, "ts_sp0", reTables["subpart_ts"].Partitions[0].Subpartitions[0].GetTablespace())
	require.Equal(t, "ts_sp1", reTables["subpart_ts"].Partitions[0].Subpartitions[1].GetTablespace())
	require.Equal(t, "ts_p0", reTables["subpart_ts"].Partitions[1].GetTablespace())
}

func TestViewNonArithmeticOperatorMetadata(t *testing.T) {
	c := New()
	_, err := c.Exec(`
		CREATE DATABASE app;
		USE app;
		CREATE TABLE t (id INT NOT NULL PRIMARY KEY, name VARCHAR(20) NOT NULL, ch CHAR(5), txt TEXT, doc JSON NOT NULL);
		CREATE VIEW v_ops AS SELECT
			id & 1 AS c_band,
			id XOR 1 AS c_lxor,
			doc->'$.x' AS c_jextract,
			doc->>'$.x' AS c_junquote,
			BINARY name AS c_bin_vc,
			BINARY ch AS c_bin_c,
			BINARY txt AS c_bin_txt
		FROM t;
	`, nil)
	require.NoError(t, err)

	cols := map[string]*metadata.ColumnMetadata{}
	for _, col := range c.DatabaseMetadata("app").GetSchemas()[0].GetViews()[0].GetColumns() {
		cols[col.Name] = col
	}
	require.Equal(t, "bigint unsigned", cols["c_band"].Type)
	require.Equal(t, "int", cols["c_lxor"].Type)
	require.Equal(t, "json", cols["c_jextract"].Type)
	require.True(t, cols["c_jextract"].Nullable)
	require.Equal(t, "longtext", cols["c_junquote"].Type)
	require.True(t, cols["c_junquote"].Nullable)
	require.Equal(t, "varbinary(80)", cols["c_bin_vc"].Type)
	require.Equal(t, "varbinary(20)", cols["c_bin_c"].Type)
	require.Equal(t, "mediumblob", cols["c_bin_txt"].Type)
}

// TestDatabaseMetadataCollateViewColumns pins a COLLATE view column as
// mysql:8.0.46 reports it: its operand's type, the collation named, and nullable
// whatever the operand (IS_NULLABLE YES over a NOT NULL column).
func TestDatabaseMetadataCollateViewColumns(t *testing.T) {
	c := New()
	_, err := c.Exec(`
		CREATE DATABASE app;
		USE app;
		CREATE TABLE vt (name VARCHAR(32), nn VARCHAR(8) NOT NULL);
		CREATE VIEW vc AS SELECT name COLLATE utf8mb4_bin AS c, nn COLLATE utf8mb4_bin AS d FROM vt;
	`, &ExecOptions{ContinueOnError: false})
	require.NoError(t, err)
	cols := c.DatabaseMetadata("app").Schemas[0].Views[0].Columns
	require.Len(t, cols, 2)
	require.Equal(t, "varchar(32)", cols[0].Type)
	require.True(t, cols[0].Nullable)
	require.Equal(t, "utf8mb4_bin", cols[0].Collation)
	require.Equal(t, "varchar(8)", cols[1].Type)
	require.True(t, cols[1].Nullable)
	require.Equal(t, "utf8mb4_bin", cols[1].Collation)
}

// TestDatabaseMetadataLiteralViewColumnsTakeConnectionCollation pins a view
// column of a string literal as mysql:8.0.46's information_schema.COLUMNS
// reports it: the literal takes the collation_connection of the session that
// created the view, through a derived table and a UNION too, and an
// introducer keeps its own character set.
func TestDatabaseMetadataLiteralViewColumnsTakeConnectionCollation(t *testing.T) {
	c := New()
	_, err := c.Exec(`
		CREATE DATABASE app;
		USE app;
		CREATE TABLE t (a VARCHAR(5) CHARACTER SET latin1);
		SET NAMES utf8mb4 COLLATE utf8mb4_general_ci;
		CREATE VIEW v1 AS SELECT 'x' AS c, _latin1'y' AS d, CONCAT('a','b') AS e, a FROM t;
		CREATE VIEW v1u AS SELECT 'x' AS c UNION SELECT 'yy';
		CREATE VIEW v1d AS SELECT c FROM (SELECT 'x' AS c) d;
		SET NAMES utf8mb4;
		CREATE VIEW v2 AS SELECT 'x' AS c;
		SET NAMES latin1;
		CREATE VIEW v3 AS SELECT 'x' AS c;
	`, &ExecOptions{ContinueOnError: false})
	require.NoError(t, err)

	want := map[string]string{
		"v1.c":  "utf8mb4 utf8mb4_general_ci",
		"v1.d":  "latin1 latin1_swedish_ci",
		"v1.e":  "utf8mb4 utf8mb4_general_ci",
		"v1.a":  "latin1 latin1_swedish_ci",
		"v1u.c": "utf8mb4 utf8mb4_general_ci",
		"v1d.c": "utf8mb4 utf8mb4_general_ci",
		"v2.c":  "utf8mb4 utf8mb4_0900_ai_ci",
		"v3.c":  "latin1 latin1_swedish_ci",
	}
	got := map[string]string{}
	for _, v := range c.DatabaseMetadata("app").GetSchemas()[0].GetViews() {
		for _, col := range v.GetColumns() {
			got[v.Name+"."+col.Name] = col.CharacterSet + " " + col.Collation
		}
	}
	require.Equal(t, want, got)

	// The view's own column metadata leaves a UNION's and a derived
	// table's columns unset.
	for _, name := range []string{"v1", "v2", "v3"} {
		for _, col := range c.GetDatabase("app").Views[name].ColumnMetadata {
			require.Equal(t, want[name+"."+col.Name], col.Charset+" "+col.Collation, "%s.%s", name, col.Name)
		}
	}
}

// TestDatabaseMetadataViewOverViewColumnCollation pins, as mysql:8.0.46
// reports them, a view's column over another view's: it takes the column's
// collation over a literal's, and a column the other view made of a literal
// stays coercible, so comparing it to a table's column is no illegal mix.
func TestDatabaseMetadataViewOverViewColumnCollation(t *testing.T) {
	c := New()
	_, err := c.Exec(`
		CREATE DATABASE app;
		USE app;
		CREATE TABLE t (c VARCHAR(5));
		CREATE VIEW v0 AS SELECT c FROM t;
		SET NAMES utf8mb4 COLLATE utf8mb4_general_ci;
		CREATE VIEW v0l AS SELECT 'x' AS c;
		CREATE ALGORITHM=TEMPTABLE VIEW v0t AS SELECT 'x' AS c;
		CREATE VIEW v1 AS SELECT CONCAT(c, 'x') AS k FROM v0;
		CREATE VIEW v2 AS SELECT v0l.c AS k FROM v0l JOIN t WHERE v0l.c = t.c;
		CREATE VIEW v3 AS SELECT v0t.c AS k FROM v0t JOIN t WHERE v0t.c = t.c;
	`, &ExecOptions{ContinueOnError: false})
	require.NoError(t, err)

	want := map[string]string{
		"t.c":   "utf8mb4 utf8mb4_0900_ai_ci",
		"v0.c":  "utf8mb4 utf8mb4_0900_ai_ci",
		"v0l.c": "utf8mb4 utf8mb4_general_ci",
		"v0t.c": "utf8mb4 utf8mb4_general_ci",
		"v1.k":  "utf8mb4 utf8mb4_0900_ai_ci",
		"v2.k":  "utf8mb4 utf8mb4_general_ci",
		"v3.k":  "utf8mb4 utf8mb4_general_ci",
	}
	got := map[string]string{}
	schema := c.DatabaseMetadata("app").GetSchemas()[0]
	for _, tbl := range schema.GetTables() {
		for _, col := range tbl.GetColumns() {
			got[tbl.Name+"."+col.Name] = col.CharacterSet + " " + col.Collation
		}
	}
	for _, v := range schema.GetViews() {
		for _, col := range v.GetColumns() {
			got[v.Name+"."+col.Name] = col.CharacterSet + " " + col.Collation
		}
	}
	require.Equal(t, want, got)
}

// TestDatabaseMetadataViewCollationAcrossRelations pins, as mysql:8.0.46
// reports them: a view read by its database's name is that database's view;
// a view's numeric column has no collation, and carries none into a
// comparison, nor does a numeric function's result in a predicate; in a UNION
// a table's column, implicit, outweighs a coercible literal, read directly or
// through a view or a derived table; a string function over literals keeps
// the session's collation through a view or a derived table; a string
// function over a column of its literal's collation is implicit, as the
// column is; arithmetic, bit and logical operators and BINARY carry no
// collation into a comparison; a view over a UNION's column reads the
// collation the UNION combines; and CHARSET(), COLLATION(), USER(),
// DATABASE() and VERSION() return utf8mb3_general_ci whatever their
// arguments, USER() and the like as system constants; IF's condition,
// ELT's index and MAKE_SET's bits give the result no collation; and a
// numeric function compares its arguments' collations only where it compares
// strings, as STRCMP does and MOD does not; and SUBSTRING, LEFT, REPLACE and
// the like take the collation of the string they work on, where CONCAT
// refuses two explicit ones.
func TestDatabaseMetadataViewCollationAcrossRelations(t *testing.T) {
	c := New()
	results, err := c.Exec(`
		CREATE DATABASE a;
		CREATE DATABASE b;
		CREATE VIEW a.v AS SELECT 'x' COLLATE utf8mb4_bin AS c;
		CREATE VIEW b.v AS SELECT 'x' COLLATE utf8mb4_general_ci AS c;
		USE a;
		CREATE VIEW w1 AS SELECT c FROM b.v WHERE b.v.c = 'x' COLLATE utf8mb4_general_ci;
		CREATE VIEW w1c AS SELECT CONCAT(c, 'y') AS k FROM b.v;
		CREATE VIEW n1 AS SELECT LENGTH('x' COLLATE utf8mb4_bin) AS n;
		CREATE VIEW n2 AS SELECT n FROM n1 WHERE n = '1' COLLATE utf8mb4_general_ci;
		CREATE TABLE t (c VARCHAR(5));
		CREATE VIEW dv AS SELECT CONCAT('x', c) AS k, CONCAT(c, 'x') AS k2, CONCAT('x', 'y') AS k3 FROM t;
		SET NAMES utf8mb4 COLLATE utf8mb4_general_ci;
		CREATE VIEW dw AS SELECT k FROM dv WHERE k = 'y';
		CREATE VIEW dw2 AS SELECT k2 FROM dv WHERE k2 = 'y';
		CREATE VIEW dw4 AS SELECT CONCAT(k, 'z') AS m FROM dv;
		CREATE VIEW u1 AS SELECT 'x' AS c UNION SELECT c FROM t;
		CREATE VIEW u2 AS SELECT c FROM t UNION SELECT 'x';
		CREATE VIEW u3 AS SELECT 'x' AS c UNION SELECT 'y';
		CREATE VIEW lv AS SELECT 'x' AS c;
		CREATE ALGORITHM=TEMPTABLE VIEW lvt AS SELECT 'x' AS c;
		CREATE VIEW ua1 AS SELECT c FROM lv UNION SELECT c FROM t;
		CREATE VIEW ua2 AS SELECT c FROM t UNION SELECT c FROM lv;
		CREATE VIEW ua3 AS SELECT c FROM lvt UNION SELECT c FROM t;
		CREATE VIEW ua4 AS SELECT c FROM (SELECT 'x' AS c) d UNION SELECT c FROM t;
		CREATE VIEW ua6 AS SELECT c FROM lv WHERE c = (SELECT c FROM t LIMIT 1);
		CREATE VIEW ua7 AS SELECT CONCAT(lv.c, t.c) AS k FROM lv, t;
		CREATE VIEW vb AS SELECT CONCAT('a','b') AS c, UPPER('a') AS u, CONCAT('a', t.c) AS m, LOWER(t.c) AS l FROM t;
		CREATE VIEW wb AS SELECT c, u, m, l FROM vb;
		CREATE VIEW wb2 AS SELECT c FROM (SELECT CONCAT('a','b') AS c) d;
		CREATE VIEW wb3 AS SELECT c FROM vb UNION SELECT c FROM t;
		CREATE VIEW wc1 AS SELECT 1 AS n FROM v WHERE LENGTH(v.c) = '1' COLLATE utf8mb4_general_ci;
		CREATE VIEW wc2 AS SELECT 1 AS n FROM v WHERE CHAR_LENGTH(c) = '1' COLLATE utf8mb4_general_ci;
		CREATE VIEW wc3 AS SELECT 1 AS n FROM v WHERE LOCATE('x', c) = '1' COLLATE utf8mb4_general_ci;
		CREATE VIEW wc5 AS SELECT 1 AS n FROM v WHERE CONCAT(LENGTH(c), 'a') = 'X' COLLATE utf8mb4_general_ci;
		CREATE VIEW wc7 AS SELECT 1 AS n FROM v HAVING COUNT(c) = '1' COLLATE utf8mb4_general_ci;
		CREATE VIEW wc8 AS SELECT LENGTH(c) AS n, ASCII(c) AS a, STRCMP(c, 'x') AS s FROM v;
		CREATE VIEW wc9 AS SELECT 1 AS n FROM v WHERE (c = 'x') = '1' COLLATE utf8mb4_general_ci;
		CREATE VIEW no1 AS SELECT 1 AS n FROM v WHERE (v.c + 0) = '1' COLLATE utf8mb4_general_ci;
		CREATE VIEW no2 AS SELECT 1 AS n FROM v WHERE -c = '1' COLLATE utf8mb4_general_ci;
		CREATE VIEW no3 AS SELECT 1 AS n FROM v WHERE ~c = '1' COLLATE utf8mb4_general_ci;
		CREATE VIEW no4 AS SELECT 1 AS n FROM v WHERE c * 1 = '1' COLLATE utf8mb4_general_ci;
		CREATE VIEW no5 AS SELECT 1 AS n FROM v WHERE c DIV 1 = '1' COLLATE utf8mb4_general_ci;
		CREATE VIEW no6 AS SELECT 1 AS n FROM v WHERE (c | 0) = '1' COLLATE utf8mb4_general_ci;
		CREATE VIEW no7 AS SELECT 1 AS n FROM v WHERE (NOT c) = '1' COLLATE utf8mb4_general_ci;
		CREATE VIEW no8 AS SELECT 1 AS n FROM v WHERE (c XOR 1) = '1' COLLATE utf8mb4_general_ci;
		CREATE VIEW no9 AS SELECT 1 AS n FROM v WHERE (c REGEXP 'x') = '1' COLLATE utf8mb4_general_ci;
		CREATE VIEW no10 AS SELECT 1 AS n FROM v WHERE (c AND 1) = '1' COLLATE utf8mb4_general_ci;
		CREATE VIEW no11 AS SELECT 1 AS n FROM v WHERE (c || 'a') = '1' COLLATE utf8mb4_general_ci;
		CREATE VIEW no12 AS SELECT 1 AS n FROM v WHERE (c % 2) = '1' COLLATE utf8mb4_general_ci;
		CREATE VIEW no13 AS SELECT 1 AS n FROM v WHERE (c << 1) = '1' COLLATE utf8mb4_general_ci;
		CREATE VIEW no14 AS SELECT 1 AS n FROM v WHERE (c SOUNDS LIKE 'x') = '1' COLLATE utf8mb4_general_ci;
		CREATE VIEW no15 AS SELECT 1 AS n FROM v WHERE (c - 'a' COLLATE utf8mb4_general_ci) = 1;
		CREATE VIEW no16 AS SELECT 1 AS n FROM v WHERE (BINARY c) = '1' COLLATE utf8mb4_general_ci;
		CREATE VIEW nb1 AS SELECT BINARY c AS b, CONCAT(BINARY c, 'x') AS k FROM v;
		CREATE VIEW nb2 AS SELECT BINARY t.c AS b FROM t;
		CREATE VIEW nu2 AS SELECT CONCAT(c, 'y') AS k FROM u1;
		CREATE VIEW nu3 AS SELECT k FROM nu2 WHERE k = 'z';
		CREATE TABLE tl (l VARCHAR(5) CHARACTER SET latin1);
		CREATE VIEW f1 AS SELECT CHARSET(c) AS cs, COLLATION(c) AS co, USER() AS us, CURRENT_USER() AS cu, DATABASE() AS db, VERSION() AS ve FROM v;
		CREATE VIEW f2 AS SELECT CONCAT(CHARSET(v.c), 'x') AS k1, CONCAT(DATABASE(), t.c) AS k2, CONCAT(USER(), tl.l) AS k3, CONCAT(DATABASE(), _latin1'x') AS k4, CONCAT(DATABASE(), 'x') AS k5 FROM v, t, tl;
		CREATE VIEW p1 AS SELECT 1 AS n FROM v WHERE CHARSET(c) = 'utf8mb4' COLLATE utf8mb4_general_ci;
		CREATE VIEW p2 AS SELECT 1 AS n FROM v WHERE COLLATION(c) = 'x' COLLATE utf8mb4_general_ci;
		CREATE VIEW p3 AS SELECT 1 AS n FROM v WHERE USER() = 'x' COLLATE utf8mb4_bin;
		CREATE VIEW p4 AS SELECT 1 AS n FROM v WHERE DATABASE() = c;
		CREATE VIEW p5 AS SELECT 1 AS n FROM tl WHERE DATABASE() = tl.l;
		CREATE VIEW p6 AS SELECT 1 AS n FROM v WHERE CHARSET(c) = c;
		CREATE VIEW p7 AS SELECT 1 AS n FROM t, tl WHERE CHARSET(t.c) = tl.l;
		CREATE VIEW vs AS SELECT '1' COLLATE utf8mb4_bin AS c;
		CREATE VIEW ws AS SELECT IF(c, 'a', 'b') AS k, ELT(c, 'a', 'b') AS e, MAKE_SET(c, 'a', 'b') AS m, IF(c = 'x', c, 'b') AS k2 FROM vs;
		CREATE VIEW us AS SELECT k, e, m, k2 FROM ws;
		CREATE VIEW ps1 AS SELECT 1 AS n FROM vs WHERE IF(c, 'a', 'b') = 'a' COLLATE utf8mb4_general_ci;
		CREATE VIEW ps2 AS SELECT 1 AS n FROM ws WHERE k = 'a' COLLATE utf8mb4_general_ci;
		CREATE VIEW ps3 AS SELECT 1 AS n FROM vs WHERE ELT(c, 'a', 'b') = 'a' COLLATE utf8mb4_general_ci;
		CREATE VIEW nm1 AS SELECT MOD(c, '2' COLLATE utf8mb4_general_ci) AS n FROM vs;
		CREATE VIEW nm2 AS SELECT ROUND(c, '2' COLLATE utf8mb4_general_ci) AS n FROM vs;
		CREATE VIEW nm3 AS SELECT POW(c, '2' COLLATE utf8mb4_general_ci) AS n FROM vs;
		CREATE VIEW nm4 AS SELECT TRUNCATE(c, '2' COLLATE utf8mb4_general_ci) AS n FROM vs;
		CREATE VIEW nm5 AS SELECT ATAN2(c, '2' COLLATE utf8mb4_general_ci) AS n FROM vs;
		CREATE VIEW nm6 AS SELECT LOG(c, '2' COLLATE utf8mb4_general_ci) AS n FROM vs;
		CREATE VIEW nm7 AS SELECT TIMESTAMPDIFF(DAY, c, '2' COLLATE utf8mb4_general_ci) AS n FROM vs;
		CREATE VIEW nm8 AS SELECT DATEDIFF(c, '2' COLLATE utf8mb4_general_ci) AS n FROM vs;
		CREATE VIEW nm9 AS SELECT PERIOD_DIFF(c, '2' COLLATE utf8mb4_general_ci) AS n FROM vs;
		CREATE VIEW nm11 AS SELECT SUM(c) + AVG('2' COLLATE utf8mb4_general_ci) AS n FROM vs;
		CREATE VIEW nm12 AS SELECT INTERVAL(c, '2' COLLATE utf8mb4_general_ci) AS n FROM vs;
		CREATE VIEW nm13 AS SELECT LOCATE(c, '2' COLLATE utf8mb4_general_ci) AS n FROM vs;
		CREATE VIEW nm14 AS SELECT INSTR(c, '2' COLLATE utf8mb4_general_ci) AS n FROM vs;
		CREATE VIEW nm15 AS SELECT FIELD(c, '2' COLLATE utf8mb4_general_ci) AS n FROM vs;
		CREATE VIEW nm16 AS SELECT JSON_CONTAINS('[1]', c, '$') AS n FROM vs;
		CREATE VIEW fa1 AS SELECT SUBSTRING(c, '1' COLLATE utf8mb4_general_ci) AS s FROM v;
		CREATE VIEW fa2 AS SELECT LEFT(c, '1' COLLATE utf8mb4_general_ci) AS s FROM v;
		CREATE VIEW fa3 AS SELECT RIGHT(c, '1' COLLATE utf8mb4_general_ci) AS s FROM v;
		CREATE VIEW fa4 AS SELECT MID(c, 1, '1' COLLATE utf8mb4_general_ci) AS s FROM v;
		CREATE VIEW fa5 AS SELECT SUBSTRING_INDEX(c, 'b', '1' COLLATE utf8mb4_general_ci) AS s FROM v;
		CREATE VIEW fa6 AS SELECT INSERT(c, '1' COLLATE utf8mb4_general_ci, 1, 'z') AS s FROM v;
		CREATE VIEW fa7 AS SELECT REPEAT(c, '2' COLLATE utf8mb4_general_ci) AS s FROM v;
		CREATE VIEW fa8 AS SELECT LPAD(c, '5' COLLATE utf8mb4_general_ci, 'x') AS s FROM v;
		CREATE VIEW fa9 AS SELECT LPAD(c, 5, 'x' COLLATE utf8mb4_general_ci) AS s FROM v;
		CREATE VIEW fa10 AS SELECT INSERT(c, 1, 1, 'z' COLLATE utf8mb4_general_ci) AS s FROM v;
		CREATE VIEW fa11 AS SELECT SUBSTRING_INDEX(c, 'b' COLLATE utf8mb4_general_ci, 1) AS s FROM v;
		CREATE VIEW fa12 AS SELECT REPLACE(c, 'b' COLLATE utf8mb4_general_ci, 'z') AS s FROM v;
	`, &ExecOptions{ContinueOnError: true})
	require.NoError(t, err)
	for _, r := range results {
		require.NoError(t, r.Error, r.SQL)
	}
	for _, sql := range []string{
		"CREATE VIEW w1b AS SELECT c FROM b.v WHERE c = 'x' COLLATE utf8mb4_bin",
		"CREATE VIEW wc4 AS SELECT 1 AS n FROM v WHERE UPPER(c) = 'X' COLLATE utf8mb4_general_ci",
		"CREATE VIEW ne1 AS SELECT 1 AS n FROM v WHERE CONCAT(c, 'a') = '1' COLLATE utf8mb4_general_ci",
		"CREATE VIEW dw3 AS SELECT k3 FROM dv WHERE k3 = 'y'",
		"CREATE VIEW ps4 AS SELECT 1 AS n FROM vs WHERE IF(c, c, 'b') = 'a' COLLATE utf8mb4_general_ci",
		"CREATE VIEW fe1 AS SELECT CONCAT(c, 'b' COLLATE utf8mb4_general_ci) AS s FROM v",
		"CREATE VIEW fe2 AS SELECT CONCAT('a' COLLATE utf8mb4_bin, 'b' COLLATE utf8mb4_general_ci) AS s",
		"CREATE VIEW ns1 AS SELECT STRCMP(c, '2' COLLATE utf8mb4_general_ci) AS n FROM vs",
		"CREATE VIEW ns2 AS SELECT FIND_IN_SET(c, '2' COLLATE utf8mb4_general_ci) AS n FROM vs",
		"CREATE VIEW ns3 AS SELECT REGEXP_INSTR(c, '2' COLLATE utf8mb4_general_ci) AS n FROM vs",
		"CREATE VIEW ns4 AS SELECT REGEXP_LIKE(c, '2' COLLATE utf8mb4_general_ci) AS n FROM vs",
	} {
		results, err = c.Exec(sql, nil)
		require.NoError(t, err)
		assertError(t, results[0].Error, 1267)
	}

	want := map[string]string{
		"t.c":    "utf8mb4 utf8mb4_0900_ai_ci",
		"tl.l":   "latin1 latin1_swedish_ci",
		"v.c":    "utf8mb4 utf8mb4_bin",
		"w1c.k":  "utf8mb4 utf8mb4_general_ci",
		"n1.n":   " ",
		"n2.n":   " ",
		"u1.c":   "utf8mb4 utf8mb4_0900_ai_ci",
		"u2.c":   "utf8mb4 utf8mb4_0900_ai_ci",
		"u3.c":   "utf8mb4 utf8mb4_general_ci",
		"lv.c":   "utf8mb4 utf8mb4_general_ci",
		"lvt.c":  "utf8mb4 utf8mb4_general_ci",
		"ua1.c":  "utf8mb4 utf8mb4_0900_ai_ci",
		"ua2.c":  "utf8mb4 utf8mb4_0900_ai_ci",
		"ua3.c":  "utf8mb4 utf8mb4_0900_ai_ci",
		"ua4.c":  "utf8mb4 utf8mb4_0900_ai_ci",
		"ua6.c":  "utf8mb4 utf8mb4_general_ci",
		"ua7.k":  "utf8mb4 utf8mb4_0900_ai_ci",
		"vb.c":   "utf8mb4 utf8mb4_general_ci",
		"vb.u":   "utf8mb4 utf8mb4_general_ci",
		"vb.m":   "utf8mb4 utf8mb4_0900_ai_ci",
		"vb.l":   "utf8mb4 utf8mb4_0900_ai_ci",
		"wb.c":   "utf8mb4 utf8mb4_general_ci",
		"wb.u":   "utf8mb4 utf8mb4_general_ci",
		"wb.m":   "utf8mb4 utf8mb4_0900_ai_ci",
		"wb.l":   "utf8mb4 utf8mb4_0900_ai_ci",
		"wb2.c":  "utf8mb4 utf8mb4_general_ci",
		"wb3.c":  "utf8mb4 utf8mb4_0900_ai_ci",
		"wc1.n":  " ",
		"wc8.n":  " ",
		"wc8.a":  " ",
		"wc8.s":  " ",
		"nb1.b":  " ",
		"nb2.b":  " ",
		"f1.cs":  "utf8mb3 utf8mb3_general_ci",
		"f1.co":  "utf8mb3 utf8mb3_general_ci",
		"f1.us":  "utf8mb3 utf8mb3_general_ci",
		"f1.cu":  "utf8mb3 utf8mb3_general_ci",
		"f1.db":  "utf8mb3 utf8mb3_general_ci",
		"f1.ve":  "utf8mb3 utf8mb3_general_ci",
		"f2.k1":  "utf8mb4 utf8mb4_general_ci",
		"f2.k2":  "utf8mb4 utf8mb4_0900_ai_ci",
		"f2.k3":  "latin1 latin1_swedish_ci",
		"f2.k4":  "utf8mb3 utf8mb3_general_ci",
		"f2.k5":  "utf8mb3 utf8mb3_general_ci",
		"ws.k":   "utf8mb4 utf8mb4_general_ci",
		"ws.e":   "utf8mb4 utf8mb4_general_ci",
		"ws.m":   "utf8mb4 utf8mb4_general_ci",
		"ws.k2":  "utf8mb4 utf8mb4_bin",
		"us.k":   "utf8mb4 utf8mb4_general_ci",
		"us.e":   "utf8mb4 utf8mb4_general_ci",
		"us.m":   "utf8mb4 utf8mb4_general_ci",
		"us.k2":  "utf8mb4 utf8mb4_bin",
		"fa1.s":  "utf8mb4 utf8mb4_bin",
		"fa2.s":  "utf8mb4 utf8mb4_bin",
		"fa3.s":  "utf8mb4 utf8mb4_bin",
		"fa4.s":  "utf8mb4 utf8mb4_bin",
		"fa5.s":  "utf8mb4 utf8mb4_bin",
		"fa6.s":  "utf8mb4 utf8mb4_bin",
		"fa7.s":  "utf8mb4 utf8mb4_bin",
		"fa8.s":  "utf8mb4 utf8mb4_bin",
		"fa9.s":  "utf8mb4 utf8mb4_bin",
		"fa10.s": "utf8mb4 utf8mb4_bin",
		"fa11.s": "utf8mb4 utf8mb4_bin",
		"fa12.s": "utf8mb4 utf8mb4_bin",
		"dv.k":   "utf8mb4 utf8mb4_0900_ai_ci",
		"dw.k":   "utf8mb4 utf8mb4_0900_ai_ci",
		"dw2.k2": "utf8mb4 utf8mb4_0900_ai_ci",
		"dw4.m":  "utf8mb4 utf8mb4_0900_ai_ci",
		"nu2.k":  "utf8mb4 utf8mb4_0900_ai_ci",
		"nu3.k":  "utf8mb4 utf8mb4_0900_ai_ci",
	}
	got := map[string]string{}
	schema := c.DatabaseMetadata("a").GetSchemas()[0]
	for _, tbl := range schema.GetTables() {
		for _, col := range tbl.GetColumns() {
			got[tbl.Name+"."+col.Name] = col.CharacterSet + " " + col.Collation
		}
	}
	for _, v := range schema.GetViews() {
		for _, col := range v.GetColumns() {
			if name := v.Name + "." + col.Name; want[name] != "" {
				got[name] = col.CharacterSet + " " + col.Collation
			}
		}
	}
	require.Equal(t, want, got)
}

// TestDatabaseMetadataViewCollationFollowsChangedSources pins that a view's
// column takes the collation its sources have now, as mysql:8.0.46 reads
// them: after ALTER VIEW v gives v.c utf8mb4_general_ci, a view over a view
// over v compares it as that, and after ALTER TABLE gives t.c another
// collation, CONCAT(c, 'x') over it takes the new one.
func TestDatabaseMetadataViewCollationFollowsChangedSources(t *testing.T) {
	c := New()
	results, err := c.Exec(`
		CREATE DATABASE a;
		USE a;
		SET NAMES utf8mb4 COLLATE utf8mb4_general_ci;
		CREATE VIEW v AS SELECT 'abc' COLLATE utf8mb4_bin AS c;
		CREATE VIEW v2 AS SELECT c FROM v;
		ALTER VIEW v AS SELECT 'x' COLLATE utf8mb4_general_ci AS c;
		CREATE VIEW w AS SELECT c FROM v2 WHERE c = 'x' COLLATE utf8mb4_general_ci;
		CREATE TABLE t (c VARCHAR(5) COLLATE utf8mb4_bin);
		CREATE VIEW tv AS SELECT CONCAT(c, 'x') AS k FROM t;
		ALTER TABLE t MODIFY c VARCHAR(5) COLLATE utf8mb4_general_ci;
		CREATE VIEW tw AS SELECT k FROM tv WHERE k = 'x' COLLATE utf8mb4_general_ci;
	`, &ExecOptions{ContinueOnError: true})
	require.NoError(t, err)
	for _, r := range results {
		require.NoError(t, r.Error, r.SQL)
	}
	results, err = c.Exec("CREATE VIEW w2 AS SELECT c FROM v2 WHERE c = 'x' COLLATE utf8mb4_bin", nil)
	require.NoError(t, err)
	assertError(t, results[0].Error, 1267)
	// tv.k itself keeps the collation it was created with: a view's own
	// expression column is not resolved again (a gap of its own).
	got := map[string]string{}
	for _, v := range c.DatabaseMetadata("a").GetSchemas()[0].GetViews() {
		for _, col := range v.GetColumns() {
			if v.Name != "tv" {
				got[v.Name+"."+col.Name] = col.Collation
			}
		}
	}
	require.Equal(t, map[string]string{
		"v.c": "utf8mb4_general_ci", "v2.c": "utf8mb4_general_ci", "w.c": "utf8mb4_general_ci",
		"tw.k": "utf8mb4_general_ci",
	}, got)
}

// TestDatabaseMetadataSyncedViewKeepsSnapshotCollations pins that a view
// loaded from metadata reports the collations of its snapshot. ViewMetadata
// does not hold the session that created the view, so a literal in it takes
// no collation from the session loading it, and a database default the
// catalog would guess does not replace the snapshot's.
func TestDatabaseMetadataSyncedViewKeepsSnapshotCollations(t *testing.T) {
	for _, dbCollation := range []string{"utf8mb4_general_ci", "utf8mb4_0900_ai_ci"} {
		c := New()
		_, err := c.Exec(`
			CREATE DATABASE app COLLATE `+dbCollation+`;
			USE app;
			SET NAMES utf8mb4 COLLATE utf8mb4_general_ci;
			CREATE VIEW v AS SELECT c FROM (SELECT 'x' AS c) d;
			CREATE VIEW lv AS SELECT 'x' AS c;
			CREATE VIEW uv AS SELECT 'x' AS c UNION SELECT 'y';
		`, nil)
		require.NoError(t, err)
		collations := func(meta *metadata.DatabaseSchemaMetadata) map[string]string {
			out := map[string]string{}
			for _, v := range meta.GetSchemas()[0].GetViews() {
				for _, col := range v.GetColumns() {
					out[v.Name+"."+col.Name] = col.Collation
				}
			}
			return out
		}
		meta := c.DatabaseMetadata("app")
		want := map[string]string{"v.c": "utf8mb4_general_ci", "lv.c": "utf8mb4_general_ci", "uv.c": "utf8mb4_general_ci"}
		require.Equal(t, want, collations(meta), dbCollation)

		reloaded := New()
		report, err := reloaded.LoadMetadata(context.Background(), meta)
		require.NoError(t, err)
		require.Empty(t, report.Incomplete)
		require.Equal(t, want, collations(reloaded.DatabaseMetadata("app")), dbCollation)
	}
}

// TestDatabaseMetadataViewChainsResolveLinearly holds creating a chain of
// views, each over the one before, and reading its metadata to work linear in
// the chain's length: a view's column resolves the column it reads once.
// Resolving it a second time for its collation doubled the work per view, so
// 22 views took seconds.
// A view comes to read itself when RENAME TABLE gives it the name of the
// table it reads, which mysql:8.0.46 allows. Resolving its UNION's collation
// must end there, as resolving its type does.
func TestDatabaseMetadataViewReadingItselfThroughUnionEnds(t *testing.T) {
	c := New()
	_, err := c.Exec(`
		CREATE DATABASE a;
		USE a;
		CREATE TABLE t (c VARCHAR(5));
		CREATE VIEW v AS SELECT CONCAT(c, 'x') AS c FROM t UNION ALL SELECT 'y';
		RENAME TABLE t TO t0, v TO t;
	`, nil)
	require.NoError(t, err)
	views := c.DatabaseMetadata("a").GetSchemas()[0].GetViews()
	require.Len(t, views, 1)
	require.Equal(t, "t", views[0].Name)
}

// A national literal is utf8mb3 whatever the session, and a Unicode
// character set takes in another of one derivation, as left_is_superset
// (sql/item.cc) converts them. mysql:8.0.46 creates each view below with
// these collations and refuses CONCAT(_latin1'x', 'y') under SET NAMES greek
// with 1267.
func TestDatabaseMetadataNationalLiteralCollation(t *testing.T) {
	c := New()
	results, err := c.Exec(`
		CREATE DATABASE a;
		USE a;
		SET NAMES latin1;
		CREATE VIEW v1 AS SELECT N'x' AS c;
		CREATE VIEW v2 AS SELECT CONCAT(N'x', _utf8mb3'y') AS c;
		CREATE VIEW v3 AS SELECT CONCAT(N'x', 'y') AS c;
		CREATE VIEW v4 AS SELECT c FROM (SELECT N'x' AS c) d;
		CREATE VIEW l3 AS SELECT CONCAT(_utf8mb3'x', _latin1'y') AS c;
		SET NAMES greek;
		CREATE VIEW g1 AS SELECT CONCAT(_utf8mb4'x', 'y') AS c;
		CREATE VIEW g2 AS SELECT CONCAT(N'x', 'y') AS c;
		CREATE VIEW g7 AS SELECT CONCAT(N'x', _greek'y') AS c, CONCAT(_utf8mb4'x', _greek'y') AS d;
		SET NAMES utf8mb4 COLLATE utf8mb4_general_ci;
		CREATE VIEW v5 AS SELECT N'x' AS c;
		CREATE VIEW v6 AS SELECT CONCAT(N'x', 'y') AS c;
		CREATE VIEW v7 AS SELECT CONCAT(N'x', _latin1'y') AS c;
	`, &ExecOptions{ContinueOnError: true})
	require.NoError(t, err)
	for _, r := range results {
		require.NoError(t, r.Error, r.SQL)
	}
	got := map[string]string{}
	for _, v := range c.DatabaseMetadata("a").GetSchemas()[0].GetViews() {
		for _, col := range v.GetColumns() {
			got[v.Name+"."+col.Name] = col.Collation
		}
	}
	require.Equal(t, map[string]string{
		"v1.c": "utf8mb3_general_ci", "v2.c": "utf8mb3_general_ci", "v3.c": "utf8mb3_general_ci",
		"v4.c": "utf8mb3_general_ci", "l3.c": "utf8mb3_general_ci",
		"g1.c": "utf8mb4_0900_ai_ci", "g2.c": "utf8mb3_general_ci",
		"g7.c": "utf8mb3_general_ci", "g7.d": "utf8mb4_0900_ai_ci",
		"v5.c": "utf8mb3_general_ci", "v6.c": "utf8mb4_general_ci", "v7.c": "utf8mb3_general_ci",
	}, got)

	results, err = c.Exec("SET NAMES greek; CREATE VIEW g3 AS SELECT CONCAT(_latin1'x', 'y') AS c", nil)
	require.NoError(t, err)
	assertError(t, results[1].Error, 1267)
}

func TestDatabaseMetadataViewChainsResolveLinearly(t *testing.T) {
	const depth = 32
	for _, chain := range []struct{ name, first, next string }{
		{"number", "SELECT 1 AS n", "SELECT n FROM v%d"},
		{"literal", "SELECT 'x' AS n", "SELECT n FROM v%d"},
		{"function", "SELECT c AS n FROM t", "SELECT CONCAT(n, 'x') AS n FROM v%d"},
		{"union", "SELECT c AS n FROM t", "SELECT CONCAT(n, 'x') AS n FROM v%d UNION ALL SELECT 'y'"},
	} {
		var b strings.Builder
		b.WriteString("CREATE DATABASE a; USE a; CREATE TABLE t (c VARCHAR(5)); CREATE VIEW v0 AS " + chain.first + ";")
		for i := 1; i <= depth; i++ {
			fmt.Fprintf(&b, "CREATE VIEW v%d AS "+chain.next+";", i, i-1)
		}
		var err error
		var meta *metadata.DatabaseSchemaMetadata
		cputime.Within(t, 2*time.Second, chain.name+" chain", func() {
			c := New()
			if _, err = c.Exec(b.String(), nil); err == nil {
				meta = c.DatabaseMetadata("a")
			}
		})
		require.NoError(t, err, chain.name)
		require.Len(t, meta.GetSchemas()[0].GetViews(), depth+1, chain.name)
	}
}

// TestDatabaseMetadataQuotesPartitionColumns pins a KEY or COLUMNS
// partitioning's column list as mysql:8.0.46's information_schema.PARTITIONS reports
// it, each name quoted, and that it reloads and renders as one column named a,b.
func TestDatabaseMetadataQuotesPartitionColumns(t *testing.T) {
	c := New()
	_, err := c.Exec("CREATE DATABASE app; USE app; CREATE TABLE pk (`a,b` INT, c INT) PARTITION BY KEY (`a,b`, c) PARTITIONS 2;", &ExecOptions{ContinueOnError: false})
	require.NoError(t, err)
	meta := c.DatabaseMetadata("app")
	parts := meta.Schemas[0].Tables[0].Partitions
	require.NotEmpty(t, parts)
	require.Equal(t, "`a,b`,`c`", parts[0].Expression)

	reloaded := New()
	report, err := reloaded.LoadMetadata(context.Background(), meta)
	require.NoError(t, err)
	require.Empty(t, report.Incomplete)
	require.NotNil(t, reloaded.GetDatabase("app").GetTable("pk").Partitioning)

	def, err := DatabaseDefinition(meta, DefinitionOptions{})
	require.NoError(t, err)
	restored := New()
	_, err = restored.Exec("CREATE DATABASE app; USE app; "+def, &ExecOptions{ContinueOnError: false})
	require.NoError(t, err)
	require.Equal(t, "`a,b`,`c`", restored.DatabaseMetadata("app").Schemas[0].Tables[0].Partitions[0].Expression)
}

// TestDatabaseMetadataEscapesFunctionalIndexExpressions pins a functional key
// part as mysql:8.0.46's information_schema.STATISTICS reports it, every quote
// and backslash escaped, and that it reloads and renders to the same index.
func TestDatabaseMetadataEscapesFunctionalIndexExpressions(t *testing.T) {
	c := New()
	_, err := c.Exec(`CREATE DATABASE app; USE app; CREATE TABLE fi (code VARCHAR(10), KEY k1 ((CONCAT(code, 'a\'b'))), KEY k2 ((CONCAT(code, 'c\\d'))));`, &ExecOptions{ContinueOnError: false})
	require.NoError(t, err)
	meta := c.DatabaseMetadata("app")
	exprs := map[string]string{}
	for _, idx := range meta.Schemas[0].Tables[0].Indexes {
		exprs[idx.Name] = idx.Expressions[0]
	}
	require.Contains(t, exprs["k1"], `\'a\\\'b\'`)
	require.Contains(t, exprs["k2"], `\'c\\\\d\'`)

	reloaded := New()
	report, err := reloaded.LoadMetadata(context.Background(), meta)
	require.NoError(t, err)
	require.Empty(t, report.Incomplete)
	require.Len(t, reloaded.GetDatabase("app").GetTable("fi").Indexes, 2)

	def, err := DatabaseDefinition(meta, DefinitionOptions{})
	require.NoError(t, err)
	restored := New()
	_, err = restored.Exec("CREATE DATABASE app; USE app; "+def, &ExecOptions{ContinueOnError: false})
	require.NoError(t, err)
	reExprs := map[string]string{}
	for _, idx := range restored.DatabaseMetadata("app").Schemas[0].Tables[0].Indexes {
		reExprs[idx.Name] = idx.Expressions[0]
	}
	require.Equal(t, exprs, reExprs)
}

// TestDatabaseMetadataStripsQuotedDefiners pins a routine whose DEFINER account
// holds the object keyword itself: the exported definition drops the whole
// account, reloads, and renders.
func TestDatabaseMetadataStripsQuotedDefiners(t *testing.T) {
	c := New()
	_, err := c.Exec("CREATE DATABASE app; USE app; "+
		"CREATE DEFINER='my FUNCTION user'@'%' FUNCTION f1() RETURNS INT DETERMINISTIC RETURN 1; "+
		"CREATE DEFINER='my PROCEDURE user'@'%' PROCEDURE p1() SELECT 1;", &ExecOptions{ContinueOnError: false})
	require.NoError(t, err)
	meta := c.DatabaseMetadata("app")
	s := meta.Schemas[0]
	require.Len(t, s.Functions, 1)
	require.Len(t, s.Procedures, 1)
	require.True(t, strings.HasPrefix(s.Functions[0].Definition, "CREATE FUNCTION `f1`"), s.Functions[0].Definition)
	require.True(t, strings.HasPrefix(s.Procedures[0].Definition, "CREATE PROCEDURE `p1`"), s.Procedures[0].Definition)

	reloaded := New()
	report, err := reloaded.LoadMetadata(context.Background(), meta)
	require.NoError(t, err)
	require.Empty(t, report.Missing)
	require.NotNil(t, reloaded.GetDatabase("app").Functions["f1"])
	require.NotNil(t, reloaded.GetDatabase("app").Procedures["p1"])
}

// TestDatabaseDefinitionSDLOmitsDropDefault pins that the SDL form of a column
// whose default was dropped carries no ALTER TABLE, which LoadSDL refuses.
func TestDatabaseDefinitionSDLOmitsDropDefault(t *testing.T) {
	c := New()
	_, err := c.Exec("CREATE DATABASE app; USE app; CREATE TABLE t (a INT NULL, b INT NOT NULL); ALTER TABLE t ALTER COLUMN a DROP DEFAULT;", &ExecOptions{ContinueOnError: false})
	require.NoError(t, err)
	meta := c.DatabaseMetadata("app")
	def, err := DatabaseDefinition(meta, DefinitionOptions{})
	require.NoError(t, err)
	require.Contains(t, def, "ALTER TABLE `t` ALTER COLUMN `a` DROP DEFAULT;")
	sdl, err := DatabaseDefinition(meta, DefinitionOptions{SDLFormat: true})
	require.NoError(t, err)
	require.NotContains(t, sdl, "ALTER TABLE")
	_, err = LoadSDL("CREATE DATABASE app; USE app;\n" + sdl)
	require.NoError(t, err)
}

// TestDatabaseMetadataKeepsExplicitHashPartitions pins HASH and KEY partitions
// written out beside a PARTITIONS count: mysql:8.0.46 keeps the list
// (PARTITION pa COMMENT 'first', PARTITION pb) and shows no count, so the
// export lists them and reloads them by name.
func TestDatabaseMetadataKeepsExplicitHashPartitions(t *testing.T) {
	c := New()
	_, err := c.Exec("CREATE DATABASE app; USE app; "+
		"CREATE TABLE h1 (id INT) PARTITION BY HASH(id) PARTITIONS 2 (PARTITION pa COMMENT='first', PARTITION pb); "+
		"CREATE TABLE h2 (id INT) PARTITION BY KEY(id) PARTITIONS 2 (PARTITION ka, PARTITION kb); "+
		"CREATE TABLE h3 (id INT) PARTITION BY HASH(id) PARTITIONS 2;", &ExecOptions{ContinueOnError: false})
	require.NoError(t, err)
	require.NotContains(t, c.ShowCreateTable("app", "h1"), "PARTITIONS 2")
	require.Contains(t, c.ShowCreateTable("app", "h3"), "PARTITIONS 2")
	meta := c.DatabaseMetadata("app")
	tables := map[string]*metadata.TableMetadata{}
	for _, tbl := range meta.Schemas[0].Tables {
		tables[tbl.Name] = tbl
	}
	for name, want := range map[string]string{"h1": "pa,pb", "h2": "ka,kb"} {
		var names []string
		for _, p := range tables[name].Partitions {
			require.Empty(t, p.UseDefault, name)
			names = append(names, p.Name)
		}
		require.Equal(t, want, strings.Join(names, ","))
	}
	require.Equal(t, "first", tables["h1"].Partitions[0].Comment)
	require.Equal(t, "2", tables["h3"].Partitions[0].UseDefault)

	reloaded := New()
	report, err := reloaded.LoadMetadata(context.Background(), meta)
	require.NoError(t, err)
	require.Empty(t, report.Incomplete)
	reParts := reloaded.GetDatabase("app").GetTable("h1").Partitioning.Partitions
	require.Len(t, reParts, 2)
	require.Equal(t, "pa", reParts[0].Name)
	require.Equal(t, "first", reParts[0].Comment)
}

// TestLoadMetadataKeepsColumnCharsetAfterDefaultChange pins a column that
// inherited its table's charset and kept it when the table default changed:
// mysql:8.0.46 shows it with its own CHARACTER SET afterwards, and a reload keeps it.
func TestLoadMetadataKeepsColumnCharsetAfterDefaultChange(t *testing.T) {
	c := New()
	_, err := c.Exec("CREATE DATABASE app; USE app; "+
		"CREATE TABLE tc (s VARCHAR(20)) CHARSET=utf8mb4; ALTER TABLE tc DEFAULT CHARACTER SET latin1; "+
		"CREATE TABLE tc2 (s VARCHAR(20)) CHARSET=utf8mb4; ALTER TABLE tc2 DEFAULT COLLATE utf8mb4_bin;", &ExecOptions{ContinueOnError: false})
	require.NoError(t, err)
	reloaded := New()
	_, err = reloaded.LoadMetadata(context.Background(), c.DatabaseMetadata("app"))
	require.NoError(t, err)
	for _, name := range []string{"tc", "tc2"} {
		want := c.GetDatabase("app").GetTable(name).GetColumn("s")
		got := reloaded.GetDatabase("app").GetTable(name).GetColumn("s")
		require.Equal(t, want.Charset, got.Charset, name)
		require.Equal(t, want.Collation, got.Collation, name)
	}
	require.Equal(t, "utf8mb4", reloaded.GetDatabase("app").GetTable("tc").GetColumn("s").Charset)
	d := Diff(c, reloaded)
	require.True(t, d.IsEmpty(), GenerateMigration(c, reloaded, d).SQL())
}

// TestDatabaseMetadataModuloViewNullability pins modulo over NOT NULL
// operands as mysql:8.0.46 reports it: every form is IS_NULLABLE YES, even n % 2.
func TestDatabaseMetadataModuloViewNullability(t *testing.T) {
	c := New()
	_, err := c.Exec("CREATE DATABASE app; USE app; CREATE TABLE tm (n INT NOT NULL, d INT NOT NULL); "+
		"CREATE VIEW vm AS SELECT n % d AS m1, n MOD d AS m2, MOD(n, d) AS m3, n % 2 AS m4, n + d AS m5 FROM tm;", &ExecOptions{ContinueOnError: false})
	require.NoError(t, err)
	cols := c.DatabaseMetadata("app").Schemas[0].Views[0].Columns
	require.Len(t, cols, 5)
	for _, col := range cols[:4] {
		require.True(t, col.Nullable, col.Name)
	}
	require.False(t, cols[4].Nullable)
}

// TestDatabaseMetadataUnsignedArithmeticViewTypes pins integer arithmetic over
// unsigned columns as mysql:8.0.46, oceanbase-ce 4.3.5.6 and TiDB v8.5.5 report
// it: unsigned when either operand is, and no unsigned decimal; negation is
// signed and widens as each engine does.
func TestDatabaseMetadataUnsignedArithmeticViewTypes(t *testing.T) {
	c := New()
	_, err := c.Exec("CREATE DATABASE app; USE app; "+
		"CREATE TABLE tu (u BIGINT UNSIGNED NOT NULL, i INT UNSIGNED NOT NULL, s INT NOT NULL, d DECIMAL(10,2) UNSIGNED NOT NULL); "+
		"CREATE TABLE tn (t TINYINT UNSIGNED NOT NULL, d DECIMAL(10,2) UNSIGNED NOT NULL); "+
		"CREATE VIEW vu AS SELECT u + 1 AS a1, u - 1 AS a2, u * 2 AS a3, s + u AS a4, i * s AS a5, u DIV 2 AS a6, u % 2 AS a7, -u AS a8, s + 1 AS a9, d + 1 AS a10 FROM tu; "+
		"CREATE VIEW vn AS SELECT -t AS n1, -d AS n2, +t AS n3 FROM tn;", &ExecOptions{ContinueOnError: false})
	require.NoError(t, err)
	got := map[string]string{}
	for _, v := range c.DatabaseMetadata("app").Schemas[0].Views {
		if v.Name != "vu" {
			continue
		}
		for _, col := range v.Columns {
			got[col.Name] = col.Type
		}
	}
	for _, name := range []string{"a1", "a2", "a3", "a4", "a5", "a6", "a7"} {
		require.Equal(t, "bigint unsigned", got[name], name)
	}
	require.Equal(t, "bigint", got["a8"])
	require.Equal(t, "bigint", got["a9"])
	require.Equal(t, "decimal(11,2)", got["a10"])
	neg := map[string]string{}
	for _, v := range c.DatabaseMetadata("app").Schemas[0].Views {
		if v.Name != "vn" {
			continue
		}
		for _, col := range v.Columns {
			neg[col.Name] = col.Type
		}
	}
	require.Equal(t, "int", neg["n1"])
	require.Equal(t, "decimal(10,2)", neg["n2"])
	require.Equal(t, "tinyint unsigned", neg["n3"])
}

// TestDatabaseMetadataExportsTimestampDefaultsInSessionTimeZone pins a
// TIMESTAMP literal default created under +03:00 and exported once the session
// is +00:00: mysql:8.0.46 then shows DEFAULT '2026-01-01 09:00:00', and the
// export writes the same, so a load under UTC keeps the instant.
func TestDatabaseMetadataExportsTimestampDefaultsInSessionTimeZone(t *testing.T) {
	c := New()
	_, err := c.Exec("CREATE DATABASE app; USE app; SET time_zone = '+03:00'; "+
		"CREATE TABLE tt (ts TIMESTAMP NULL DEFAULT '2026-01-01 12:00:00'); SET time_zone = '+00:00';", &ExecOptions{ContinueOnError: false})
	require.NoError(t, err)
	require.Contains(t, c.ShowCreateTable("app", "tt"), "DEFAULT '2026-01-01 09:00:00'")
	meta := c.DatabaseMetadata("app")
	require.Equal(t, "'2026-01-01 09:00:00'", meta.Schemas[0].Tables[0].Columns[0].Default)

	reloaded := New()
	_, err = reloaded.LoadMetadata(context.Background(), meta)
	require.NoError(t, err)
	want := c.GetDatabase("app").GetTable("tt").GetColumn("ts").DefaultTimestampUTC
	got := reloaded.GetDatabase("app").GetTable("tt").GetColumn("ts").DefaultTimestampUTC
	require.NotNil(t, want)
	require.NotNil(t, got)
	require.True(t, want.Equal(*got), "want %v, got %v", want, got)
}

// TestDatabaseMetadataKeepsQuotedReturnTypeMembers pins a function whose ENUM
// return type has " CHARSET " inside a member: only the trailing CHARSET clause
// is dropped, and the definition reloads.
func TestDatabaseMetadataKeepsQuotedReturnTypeMembers(t *testing.T) {
	c := New()
	_, err := c.Exec("CREATE DATABASE app; USE app; "+
		"CREATE FUNCTION f_enum() RETURNS ENUM('a CHARSET b','c') DETERMINISTIC RETURN 'c';", &ExecOptions{ContinueOnError: false})
	require.NoError(t, err)
	meta := c.DatabaseMetadata("app")
	require.Len(t, meta.Schemas[0].Functions, 1)
	def := meta.Schemas[0].Functions[0].Definition
	require.Contains(t, def, "'a CHARSET b','c')")

	reloaded := New()
	report, err := reloaded.LoadMetadata(context.Background(), meta)
	require.NoError(t, err)
	require.Empty(t, report.Missing)
	require.NotNil(t, reloaded.GetDatabase("app").Functions["f_enum"])
}

// TestDatabaseMetadataStringArithmeticViewTypes pins arithmetic over string
// operands as mysql:8.0.46 reports it: the string is read as a double, so + - * / and
// % are double, and DIV is a signed bigint.
func TestDatabaseMetadataStringArithmeticViewTypes(t *testing.T) {
	c := New()
	_, err := c.Exec("CREATE DATABASE app; USE app; CREATE TABLE ts (v VARCHAR(10), d DECIMAL(10,2)); "+
		"CREATE VIEW vs AS SELECT '1.5' + 1 AS s1, v + 1 AS s2, v / 2 AS s3, v * 2 AS s4, v - d AS s5, '2' + '3' AS s6, v DIV 2 AS s7, v % 2 AS s8, -v AS s9 FROM ts;", &ExecOptions{ContinueOnError: false})
	require.NoError(t, err)
	got := map[string]string{}
	for _, col := range c.DatabaseMetadata("app").Schemas[0].Views[0].Columns {
		got[col.Name] = col.Type
	}
	for _, name := range []string{"s1", "s2", "s3", "s4", "s5", "s6", "s8", "s9"} {
		require.Equal(t, "double", got[name], name)
	}
	require.Equal(t, "bigint", got["s7"])
}

// TestDatabaseMetadataBinaryBitwiseViewTypes pins bitwise operators over
// binary strings as mysql:8.0.46 reports them: & | ^ over two are a varbinary
// as long as the longer, ~ << >> keep their operand's length, and any other
// operand makes the result a bigint unsigned.
func TestDatabaseMetadataBinaryBitwiseViewTypes(t *testing.T) {
	c := New()
	_, err := c.Exec("CREATE DATABASE app; USE app; CREATE TABLE tb (a VARBINARY(3), b VARBINARY(5), c BINARY(4), i INT, v VARCHAR(10)); "+
		"CREATE VIEW vb AS SELECT a & b AS b1, a | b AS b2, a ^ b AS b3, ~a AS b4, a << 1 AS b5, a >> 1 AS b6, a & i AS b7, a & 1 AS b8, c & c AS b9, v & 1 AS b10 FROM tb;", &ExecOptions{ContinueOnError: false})
	require.NoError(t, err)
	got := map[string]string{}
	for _, col := range c.DatabaseMetadata("app").Schemas[0].Views[0].Columns {
		got[col.Name] = col.Type
	}
	require.Equal(t, map[string]string{
		"b1": "varbinary(5)", "b2": "varbinary(5)", "b3": "varbinary(5)", "b4": "varbinary(3)", "b5": "varbinary(3)",
		"b6": "varbinary(3)", "b7": "bigint unsigned", "b8": "bigint unsigned", "b9": "varbinary(4)", "b10": "bigint unsigned",
	}, got)
}
