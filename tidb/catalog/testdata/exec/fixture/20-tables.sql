CREATE TABLE rel.t_plain (a INT, b INT, c VARCHAR(20), d TEXT);
INSERT INTO rel.t_plain VALUES (1, 10, 'x', 'one'), (2, 20, 'y', 'two'), (3, NULL, NULL, NULL);
CREATE TABLE rel.t_empty (a INT, b INT, c VARCHAR(20), d TEXT);
CREATE TABLE rel.t_pk (a INT NOT NULL, b INT, c VARCHAR(20), PRIMARY KEY (a));
INSERT INTO rel.t_pk VALUES (1, 10, 'x'), (2, 20, 'y');
CREATE TABLE rel.t_idx (a INT, b INT, c VARCHAR(20), KEY k_b (b), UNIQUE KEY u_c (c), KEY k_bc (b, c), KEY k_prefix (c(5)));
INSERT INTO rel.t_idx VALUES (1, 10, 'x'), (2, 10, 'y');
CREATE TABLE rel.t_parent (a INT NOT NULL, b INT, c VARCHAR(20), PRIMARY KEY (a));
INSERT INTO rel.t_parent VALUES (1, 10, 'x'), (2, 20, 'y');
CREATE TABLE rel.t_child (a INT, b INT, c VARCHAR(20), KEY k_b (b), CONSTRAINT fk_child FOREIGN KEY (b) REFERENCES rel.t_parent (a));
INSERT INTO rel.t_child VALUES (1, 1, 'x'), (2, 2, 'y');
CREATE TABLE rel.t_gen (a INT, b INT, c VARCHAR(20), g INT AS (a + 1) VIRTUAL, s INT AS (b * 2) STORED, KEY k_g (g));
INSERT INTO rel.t_gen (a, b, c) VALUES (1, 10, 'x'), (2, 20, 'y');
CREATE TABLE rel.t_check (a INT, b INT, c VARCHAR(20), d INT CHECK (d < 100), CONSTRAINT chk_b CHECK (b > 0), CONSTRAINT chk_ab CHECK (a < b));
INSERT INTO rel.t_check VALUES (1, 10, 'x', 1), (2, 20, 'y', 2);
CREATE TABLE rel.t_part (a INT NOT NULL, b INT, c VARCHAR(20), PRIMARY KEY (a))
  PARTITION BY RANGE (a) (PARTITION p0 VALUES LESS THAN (10), PARTITION p1 VALUES LESS THAN (100), PARTITION p2 VALUES LESS THAN MAXVALUE);
INSERT INTO rel.t_part VALUES (1, 10, 'x'), (50, 20, 'y');
CREATE TABLE rel.t_myisam (a INT, b INT, c VARCHAR(20)) ENGINE = MyISAM;
INSERT INTO rel.t_myisam VALUES (1, 10, 'x'), (2, 20, 'y');
CREATE TABLE rel.t_ai (a INT NOT NULL AUTO_INCREMENT, b INT, c VARCHAR(20), PRIMARY KEY (a));
INSERT INTO rel.t_ai (b, c) VALUES (10, 'x'), (20, 'y');
CREATE TABLE rel.t_ft (a INT NOT NULL, b INT, c VARCHAR(200), PRIMARY KEY (a), FULLTEXT KEY ft_c (c));
INSERT INTO rel.t_ft VALUES (1, 10, 'one two'), (2, 20, 'three four');
CREATE TABLE rel.t_types (a INT, b INT, c VARCHAR(20),
  e ENUM('x', 'y'), j JSON, dt DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  ts TIMESTAMP NULL, de DECIMAL(10, 2), bl BLOB, ch CHAR(5) CHARACTER SET latin1);
CREATE TABLE rel.T_Mixed (a INT, b INT, c VARCHAR(20));
INSERT INTO rel.T_Mixed VALUES (1, 10, 'x');
CREATE TABLE rel.t_self (a INT NOT NULL, b INT, c VARCHAR(20), PRIMARY KEY (a),
  CONSTRAINT fk_self FOREIGN KEY (b) REFERENCES rel.t_self (a) ON DELETE CASCADE ON UPDATE SET NULL);
INSERT INTO rel.t_self VALUES (1, NULL, 'x'), (2, 1, 'y');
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
CREATE TABLE rel.t_swap (a INT NOT NULL, b INT, c VARCHAR(20), PRIMARY KEY (a));
INSERT INTO rel.t_swap VALUES (5, 50, 'z');
CREATE TABLE rel.t_opts (a INT NOT NULL AUTO_INCREMENT, b INT, c VARCHAR(20), PRIMARY KEY (a))
  ENGINE = InnoDB AUTO_INCREMENT = 100 DEFAULT CHARSET = latin1 ROW_FORMAT = COMPRESSED KEY_BLOCK_SIZE = 8
  STATS_PERSISTENT = 0 COMMENT = 'options';
INSERT INTO rel.t_opts (b, c) VALUES (10, 'x');
CREATE TABLE rel.t_memory (a INT, b INT, c VARCHAR(20)) ENGINE = MEMORY;
INSERT INTO rel.t_memory VALUES (1, 10, 'x');
CREATE TABLE other.t_plain (a INT, b INT, c VARCHAR(20));
CREATE TABLE other.t_ref (a INT, b INT, c VARCHAR(20), CONSTRAINT fk_other FOREIGN KEY (b) REFERENCES rel.t_parent (a));
INSERT INTO other.t_ref VALUES (1, 2, 'x');
CREATE TABLE rel.t_fidx (a INT, b INT, c VARCHAR(20), KEY k_expr ((a + b)), KEY k_inv (b) INVISIBLE, KEY k_desc (a DESC, c));
INSERT INTO rel.t_fidx VALUES (1, 10, 'x'), (2, 20, 'y');
-- What TiDB alone has.
CREATE TABLE rel.t_nonclustered (a INT NOT NULL, b INT, c VARCHAR(20), PRIMARY KEY (a) NONCLUSTERED);
INSERT INTO rel.t_nonclustered VALUES (1, 10, 'x'), (2, 20, 'y');
CREATE TABLE rel.t_clustered2 (a INT NOT NULL, b INT, c VARCHAR(20) NOT NULL, PRIMARY KEY (c, a) CLUSTERED);
INSERT INTO rel.t_clustered2 VALUES (1, 10, 'x'), (2, 20, 'y');
CREATE TABLE rel.t_random (a BIGINT NOT NULL AUTO_RANDOM(5), b INT, c VARCHAR(20), PRIMARY KEY (a) CLUSTERED);
CREATE TABLE rel.t_ttl (a INT NOT NULL, b INT, c VARCHAR(20), created DATETIME, PRIMARY KEY (a)) TTL = created + INTERVAL 1 DAY TTL_ENABLE = 'OFF';
CREATE TABLE rel.t_policy (a INT, b INT, c VARCHAR(20)) PLACEMENT POLICY = p_two;
CREATE GLOBAL TEMPORARY TABLE rel.t_gtemp (a INT, b INT, c VARCHAR(20)) ON COMMIT DELETE ROWS;
CREATE TABLE rel.t_cached (a INT, b INT, c VARCHAR(20));
INSERT INTO rel.t_cached VALUES (1, 10, 'x'), (2, 20, 'y');
ALTER TABLE rel.t_cached CACHE;
CREATE SEQUENCE rel.s_plain;
CREATE SEQUENCE rel.s_opts START WITH 5 INCREMENT BY 2 MINVALUE 1 MAXVALUE 100 CACHE 10 CYCLE COMMENT 'options';
CREATE TABLE rel.t_seq (a INT, b INT DEFAULT (NEXT VALUE FOR rel.s_plain), c VARCHAR(20));
CREATE TABLE rel.t_shard (a INT, b INT, c VARCHAR(20)) SHARD_ROW_ID_BITS = 4 PRE_SPLIT_REGIONS = 2;
INSERT INTO rel.t_shard VALUES (1, 10, 'x'), (2, 20, 'y');
-- Ranges written as an interval, with no MAXVALUE partition.
CREATE TABLE rel.t_part_int (a INT NOT NULL, b INT, c VARCHAR(20), PRIMARY KEY (a))
  PARTITION BY RANGE (a) INTERVAL (10) FIRST PARTITION LESS THAN (10) LAST PARTITION LESS THAN (40);
INSERT INTO rel.t_part_int VALUES (1, 10, 'x'), (15, 20, 'y');
CREATE TABLE rel.t_part_lcols (a INT NOT NULL, b INT, c VARCHAR(20) NOT NULL)
  PARTITION BY LIST COLUMNS (c) (PARTITION p0 VALUES IN ('x', 'y'), PARTITION p1 VALUES IN ('z'));
INSERT INTO rel.t_part_lcols VALUES (1, 10, 'x'), (2, 20, 'z');
-- A partition with a placement policy.
CREATE TABLE rel.t_part_policy (a INT NOT NULL, b INT, c VARCHAR(20), PRIMARY KEY (a))
  PARTITION BY RANGE (a) (PARTITION p0 VALUES LESS THAN (10) PLACEMENT POLICY = p_two, PARTITION p1 VALUES LESS THAN (100));
INSERT INTO rel.t_part_policy VALUES (1, 10, 'x'), (50, 20, 'y');
