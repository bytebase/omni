-- The schema the dump tests read: an external table, a name ending in "__", two
-- tables Hive translated to external and then made managed, one of them
-- partitioned, a view with a comment and a materialized view over it, beside
-- two databases that read each other's views.
CREATE EXTERNAL TABLE omni_dump.ext_users (id INT COMMENT 'the id', name STRING) ROW FORMAT DELIMITED FIELDS TERMINATED BY ',' STORED AS TEXTFILE LOCATION '/tmp/omni/dump_ext_users'

-- A name ending in "__", which Hive 4 has no index to give one to: every name
-- SHOW TABLES answers is a table's.
CREATE TABLE omni_dump.events__ (id INT) STORED AS PARQUET

-- Another database, with a view named as this one's a_top is and one reading
-- this database's z_base.
DROP DATABASE IF EXISTS omni_other CASCADE

CREATE DATABASE omni_other

CREATE TABLE omni_other.t (id INT) STORED AS PARQUET

CREATE VIEW omni_other.a_top AS SELECT id FROM omni_other.t

-- A view of this database reading the other database's a_top — a name a_top has
-- here too, which is not a read of this database's — and holding its reader's
-- qualified name in a literal, which is not a read either: counting it would
-- close a cycle with a_top's and leave the order to names.
CREATE VIEW omni_dump.z_base AS SELECT id, '`omni_dump`.`a_top`' AS tag FROM omni_other.a_top

-- A view of the other database reading z_base, and this database's a_top reading
-- that view: creating a_top resolves the other database's view, so z_base has to
-- be there first even though it is not a_top's stated parent. The backquoted
-- alias holds a quote.
CREATE VIEW omni_other.middle AS SELECT id FROM omni_dump.z_base

CREATE VIEW omni_dump.a_top AS SELECT id AS `it's` FROM omni_other.middle

-- A table Hive translated to external and then made managed: the only managed
-- table the pinned server can make, and one a dump restores as managed by
-- stating the ALTER beside the CREATE.
CREATE TABLE omni_dump.orders (id BIGINT, amount DECIMAL(10,2), note STRING COMMENT 'a note') STORED AS PARQUET

ALTER TABLE omni_dump.orders SET TBLPROPERTIES('EXTERNAL'='FALSE')

INSERT INTO omni_dump.orders VALUES (1, 1.5, 'n1')

-- A partitioned managed table with one partition and two rows, whose partition
-- is a name and a location rather than a clause SHOW CREATE TABLE states.
CREATE TABLE omni_dump.events (id INT, body STRING) PARTITIONED BY (dt STRING) STORED AS PARQUET

ALTER TABLE omni_dump.events SET TBLPROPERTIES('EXTERNAL'='FALSE')

ALTER TABLE omni_dump.events ADD PARTITION (dt='2024-01-01')

-- A partition that lives outside the table's own directory, which its name does
-- not state and only the describe of the partition does.
ALTER TABLE omni_dump.events ADD PARTITION (dt='2024-01-02') LOCATION 'file:/tmp/omni/dump_events_dt_2024-01-02'

-- A partition that overrides its table's file format and SerDe properties, which
-- ADD PARTITION does not carry and only ALTER TABLE ... PARTITION (...) restores.
ALTER TABLE omni_dump.events ADD PARTITION (dt='2024-01-03')

ALTER TABLE omni_dump.events PARTITION (dt='2024-01-03') SET FILEFORMAT ORC

ALTER TABLE omni_dump.events PARTITION (dt='2024-01-03') SET SERDEPROPERTIES ('orc.compress'='ZLIB')

INSERT INTO omni_dump.events PARTITION (dt='2024-01-01') VALUES (1, 'x'), (2, 'y')

-- An external partitioned table whose partitions live at both default and custom
-- locations, with one partition unsetting a table SerDe property.
CREATE EXTERNAL TABLE omni_dump.ext_events (id INT) PARTITIONED BY (dt STRING) ROW FORMAT DELIMITED FIELDS TERMINATED BY '|' STORED AS TEXTFILE LOCATION '/tmp/omni/dump_ext_events'

ALTER TABLE omni_dump.ext_events ADD PARTITION (dt='2024-01-01')

ALTER TABLE omni_dump.ext_events ADD PARTITION (dt='2024-01-02') LOCATION 'file:/tmp/omni/dump_ext_events_dt_2024-01-02'

ALTER TABLE omni_dump.ext_events PARTITION (dt='2024-01-02') UNSET SERDEPROPERTIES ('field.delim')

-- Tables with named PRIMARY KEY, UNIQUE, and FOREIGN KEY constraints where the
-- child sorts before the parent: SHOW CREATE TABLE appends ALTER TABLE lines
-- without a terminating semicolon on CREATE TABLE, and the foreign key must run
-- after the parent table and its primary key exist.
CREATE TABLE omni_dump.z_parent (id INT, code STRING, CONSTRAINT pk_z_parent PRIMARY KEY (id) DISABLE NOVALIDATE RELY, CONSTRAINT uq_z_parent UNIQUE (code) DISABLE NOVALIDATE RELY) STORED AS PARQUET

CREATE TABLE omni_dump.a_child (id INT, parent_id INT, CONSTRAINT fk_a_child_parent FOREIGN KEY (parent_id) REFERENCES omni_dump.z_parent(id) DISABLE NOVALIDATE RELY) STORED AS PARQUET

-- Constraints of every kind and with every option: Hive enforces only what a
-- CREATE TABLE states, and leaves out of SHOW CREATE TABLE a key that is not
-- RELY and a DEFAULT or a CHECK that is not enabled.
CREATE TABLE omni_dump.constrained (id INT CONSTRAINT nn_id NOT NULL ENABLE NOVALIDATE RELY COMMENT 'the id', b INT CONSTRAINT nn_b NOT NULL DISABLE NOVALIDATE NORELY, c INT CONSTRAINT df_c DEFAULT 5 ENABLE NOVALIDATE RELY, d STRING CONSTRAINT df_d DEFAULT 'it\'s' DISABLE NOVALIDATE NORELY, e INT CONSTRAINT ck_e CHECK (e > 1) ENABLE NOVALIDATE NORELY, CONSTRAINT pk_constrained PRIMARY KEY (id, b) DISABLE NOVALIDATE NORELY, CONSTRAINT uq_constrained UNIQUE (d, c) DISABLE NOVALIDATE RELY, CONSTRAINT ck_constrained CHECK (b > 0 AND d != 'a, b') ENABLE NOVALIDATE RELY) STORED AS PARQUET

-- Buckets, their order, and skew, with names and values that hold the commas
-- DESCRIBE FORMATTED joins them with.
CREATE TABLE omni_dump.laid_out (`a, b` INT, b STRING, s STRING) CLUSTERED BY (`a, b`, b) SORTED BY (`a, b` DESC, b ASC) INTO 4 BUCKETS SKEWED BY (s, b) ON (('x', '1'), ('y, z', 'it\'s')) STORED AS DIRECTORIES STORED AS ORC

-- Field names that need quotes, comments with every escape, a delimiter that is
-- a space, one that is a control character, and properties whose key or value
-- holds a quote, a line break or a space at its end.
CREATE TABLE omni_dump.escaped (s STRUCT<`date`:STRING,`a b`:INT,n:ARRAY<STRUCT<`order`:DECIMAL(10,2)>>> COMMENT 'line 1\nline 2', `c``d` MAP<STRING,INT> COMMENT 'it\'s \\ é') COMMENT 'tab\there' PARTITIONED BY (`d t` STRING COMMENT 'a day', n INT) ROW FORMAT DELIMITED FIELDS TERMINATED BY ' ' COLLECTION ITEMS TERMINATED BY '\001' STORED AS TEXTFILE TBLPROPERTIES ('it\'s'='a \\ b', 'lines'='a\nb', 'padded'='x ')

-- An ORC table that was text when its first partition was added. Hive changes no
-- partition of an ORC table to another format.
CREATE EXTERNAL TABLE omni_dump.evolved (a INT) PARTITIONED BY (p STRING) STORED AS TEXTFILE LOCATION '/tmp/omni/evolved'

ALTER TABLE omni_dump.evolved ADD PARTITION (p='1')

ALTER TABLE omni_dump.evolved SET FILEFORMAT ORC

ALTER TABLE omni_dump.evolved SET SERDEPROPERTIES ('serialization.format'='7')

ALTER TABLE omni_dump.evolved ADD PARTITION (p='2')

-- A view with column comments, a view comment, and custom TBLPROPERTIES, all of
-- which SHOW CREATE TABLE omits.
CREATE VIEW omni_dump.v_docs (id COMMENT 'the id', label COMMENT 'it\'s a \\label') COMMENT 'documented view' TBLPROPERTIES ('team'='core') AS SELECT id, name FROM omni_dump.ext_users

-- A view whose comment SHOW CREATE TABLE leaves out, and the quote in it, which
-- a replay escapes rather than doubling. Its query names a column with an alias
-- SHOW CREATE TABLE has to quote: the statement the server states is the one a
-- replay takes, whatever the query could not be restated from.
CREATE VIEW omni_dump.z_users COMMENT 'the users\' rows' AS SELECT id AS 1bad, name FROM omni_dump.ext_users

-- A partitioned view: the statement states its partitions, and the column list
-- and the comment it omits go before them and the properties after.
CREATE VIEW omni_dump.v_partitioned (id COMMENT 'the id', dt) COMMENT 'by day' PARTITIONED ON (dt) TBLPROPERTIES ('team'='core') AS SELECT id, dt FROM omni_dump.events

-- A materialized view over z_users, named so that name order alone would place
-- it before the view it resolves.
CREATE MATERIALIZED VIEW omni_dump.a_users_mv DISABLE REWRITE COMMENT 'the users materialized' AS SELECT `1bad`
FROM omni_dump.z_users

-- A partitioned materialized view: the statement states a partition as a table
-- does, with the column's type, and a materialized view takes it without.
CREATE MATERIALIZED VIEW omni_dump.p_events_mv DISABLE REWRITE COMMENT 'says PARTITIONED BY (old)' PARTITIONED ON (dt) AS SELECT id, dt FROM omni_dump.events
