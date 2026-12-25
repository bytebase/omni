-- Tables. Every table a kind mutation swaps in (kinds.tsv) has the columns
-- a INT, b INT and c VARCHAR(20), so that a case's columns name columns of
-- the table it is swapped to.

-- t_plain: no key, rows, one row of NULLs past a.
CREATE TABLE rel.t_plain (a INT, b INT, c VARCHAR(20), d TEXT);
INSERT INTO rel.t_plain VALUES (1, 10, 'x', 'one'), (2, 20, 'y', 'two'), (3, NULL, NULL, NULL);

-- t_empty: t_plain with no rows.
CREATE TABLE rel.t_empty (a INT, b INT, c VARCHAR(20), d TEXT);

-- t_pk: a primary key.
CREATE TABLE rel.t_pk (a INT NOT NULL, b INT, c VARCHAR(20), PRIMARY KEY (a));
INSERT INTO rel.t_pk VALUES (1, 10, 'x'), (2, 20, 'y');

-- t_idx: indexes over one and two columns, unique and not, with b
-- repeated so that a unique key on b fails.
CREATE TABLE rel.t_idx (a INT, b INT, c VARCHAR(20), KEY k_b (b), UNIQUE KEY u_c (c), KEY k_bc (b, c), KEY k_prefix (c(5)));
INSERT INTO rel.t_idx VALUES (1, 10, 'x'), (2, 10, 'y');

-- t_parent and t_child: a foreign key from t_child.b to t_parent.a.
CREATE TABLE rel.t_parent (a INT NOT NULL, b INT, c VARCHAR(20), PRIMARY KEY (a));
INSERT INTO rel.t_parent VALUES (1, 10, 'x'), (2, 20, 'y');
CREATE TABLE rel.t_child (a INT, b INT, c VARCHAR(20), KEY k_b (b), CONSTRAINT fk_child FOREIGN KEY (b) REFERENCES rel.t_parent (a));
INSERT INTO rel.t_child VALUES (1, 1, 'x'), (2, 2, 'y');

-- t_gen: a virtual and a stored generated column, and an index on the
-- virtual one.
CREATE TABLE rel.t_gen (a INT, b INT, c VARCHAR(20), g INT AS (a + 1) VIRTUAL, s INT AS (b * 2) STORED, KEY k_g (g));
INSERT INTO rel.t_gen (a, b, c) VALUES (1, 10, 'x'), (2, 20, 'y');

-- t_check: a check constraint on one column (chk_b), one on two (chk_ab)
-- and a column's own.
CREATE TABLE rel.t_check (a INT, b INT, c VARCHAR(20), d INT CHECK (d < 100), CONSTRAINT chk_b CHECK (b > 0), CONSTRAINT chk_ab CHECK (a < b));
INSERT INTO rel.t_check VALUES (1, 10, 'x', 1), (2, 20, 'y', 2);

-- t_part: partitioned by range on a.
CREATE TABLE rel.t_part (a INT NOT NULL, b INT, c VARCHAR(20), PRIMARY KEY (a))
  PARTITION BY RANGE (a) (PARTITION p0 VALUES LESS THAN (10), PARTITION p1 VALUES LESS THAN (100), PARTITION p2 VALUES LESS THAN MAXVALUE);
INSERT INTO rel.t_part VALUES (1, 10, 'x'), (50, 20, 'y');

-- t_myisam: another storage engine.
CREATE TABLE rel.t_myisam (a INT, b INT, c VARCHAR(20)) ENGINE = MyISAM;
INSERT INTO rel.t_myisam VALUES (1, 10, 'x'), (2, 20, 'y');

-- t_ai: an AUTO_INCREMENT key.
CREATE TABLE rel.t_ai (a INT NOT NULL AUTO_INCREMENT, b INT, c VARCHAR(20), PRIMARY KEY (a));
INSERT INTO rel.t_ai (b, c) VALUES (10, 'x'), (20, 'y');

-- t_ft: a FULLTEXT index, which adds InnoDB's hidden FTS_DOC_ID.
CREATE TABLE rel.t_ft (a INT NOT NULL, b INT, c VARCHAR(200), PRIMARY KEY (a), FULLTEXT KEY ft_c (c));
INSERT INTO rel.t_ft VALUES (1, 10, 'one two'), (2, 20, 'three four');

-- t_types: one column of each type family.
CREATE TABLE rel.t_types (a INT, b INT, c VARCHAR(20),
  e ENUM('x', 'y'), j JSON, dt DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  ts TIMESTAMP NULL, de DECIMAL(10, 2), bl BLOB, ch CHAR(5) CHARACTER SET latin1, p POINT);

-- T_Mixed: a name in mixed case, which lower_case_table_names stores
-- folded (1) or as written (0, 2).
CREATE TABLE rel.T_Mixed (a INT, b INT, c VARCHAR(20));
INSERT INTO rel.T_Mixed VALUES (1, 10, 'x');

-- t_self: a foreign key to its own key, with actions.
CREATE TABLE rel.t_self (a INT NOT NULL, b INT, c VARCHAR(20), PRIMARY KEY (a),
  CONSTRAINT fk_self FOREIGN KEY (b) REFERENCES rel.t_self (a) ON DELETE CASCADE ON UPDATE SET NULL);
INSERT INTO rel.t_self VALUES (1, NULL, 'x'), (2, 1, 'y');

-- Partitioned by each method: t_part_list by list, t_part_hash by hash,
-- t_part_key by key, t_part_sub by range and hash subpartitions, and
-- t_part_cols by range columns with no MAXVALUE partition, which a
-- partition can be added past.
CREATE TABLE rel.t_part_list (a INT NOT NULL, b INT, c VARCHAR(20))
  PARTITION BY LIST (a) (PARTITION p0 VALUES IN (1, 2, 3), PARTITION p1 VALUES IN (4, 5, 6));
INSERT INTO rel.t_part_list VALUES (1, 10, 'x'), (4, 40, 'y');
CREATE TABLE rel.t_part_hash (a INT NOT NULL, b INT, c VARCHAR(20), PRIMARY KEY (a)) PARTITION BY HASH (a) PARTITIONS 4;
INSERT INTO rel.t_part_hash VALUES (1, 10, 'x'), (2, 20, 'y'), (3, 30, 'z');
CREATE TABLE rel.t_part_key (a INT NOT NULL, b INT, c VARCHAR(20), PRIMARY KEY (a)) PARTITION BY KEY () PARTITIONS 2;
INSERT INTO rel.t_part_key VALUES (1, 10, 'x'), (2, 20, 'y');
CREATE TABLE rel.t_part_sub (a INT NOT NULL, b INT, c VARCHAR(20))
  PARTITION BY RANGE (a) SUBPARTITION BY HASH (a) SUBPARTITIONS 2
  (PARTITION p0 VALUES LESS THAN (10), PARTITION p1 VALUES LESS THAN MAXVALUE);
INSERT INTO rel.t_part_sub VALUES (1, 10, 'x'), (50, 20, 'y');
CREATE TABLE rel.t_part_cols (a INT NOT NULL, b INT, c VARCHAR(20) NOT NULL)
  PARTITION BY RANGE COLUMNS (c) (PARTITION p0 VALUES LESS THAN ('m'), PARTITION p1 VALUES LESS THAN ('t'));
INSERT INTO rel.t_part_cols VALUES (1, 10, 'a'), (2, 20, 'n');

-- t_swap: t_part's columns and key, with a row that fits t_part's p0, to
-- exchange a partition with.
CREATE TABLE rel.t_swap (a INT NOT NULL, b INT, c VARCHAR(20), PRIMARY KEY (a));
INSERT INTO rel.t_swap VALUES (5, 50, 'z');

-- t_opts: table options set away from their defaults.
CREATE TABLE rel.t_opts (a INT NOT NULL AUTO_INCREMENT, b INT, c VARCHAR(20), PRIMARY KEY (a))
  ENGINE = InnoDB AUTO_INCREMENT = 100 DEFAULT CHARSET = latin1 ROW_FORMAT = COMPRESSED KEY_BLOCK_SIZE = 8
  STATS_PERSISTENT = 0 COMMENT = 'options';
INSERT INTO rel.t_opts (b, c) VALUES (10, 'x');

-- t_memory: the MEMORY engine.
CREATE TABLE rel.t_memory (a INT, b INT, c VARCHAR(20)) ENGINE = MEMORY;
INSERT INTO rel.t_memory VALUES (1, 10, 'x');

-- other.t_plain: a table of the same name in another database.
CREATE TABLE other.t_plain (a INT, b INT, c VARCHAR(20));

-- other.t_ref: a foreign key from another database to rel.t_parent.
CREATE TABLE other.t_ref (a INT, b INT, c VARCHAR(20), CONSTRAINT fk_other FOREIGN KEY (b) REFERENCES rel.t_parent (a));
INSERT INTO other.t_ref VALUES (1, 2, 'x');
-- t_geo: a SPATIAL index, on a column with a spatial reference system.
CREATE TABLE rel.t_geo (a INT, b INT, c VARCHAR(20), g GEOMETRY REF_SYSTEM_ID = 4326 NOT NULL, SPATIAL KEY sp_g (g));
INSERT INTO rel.t_geo VALUES (1, 10, 'x', ST_GeomFromText('POINT(1 1)', 4326));
-- t_fidx: an index on two columns, an ignored one and a descending one.
CREATE TABLE rel.t_fidx (a INT, b INT, c VARCHAR(20), KEY k_ba (b, a), KEY k_inv (b) IGNORED, KEY k_desc (a DESC, c));
INSERT INTO rel.t_fidx VALUES (1, 10, 'x'), (2, 20, 'y');
