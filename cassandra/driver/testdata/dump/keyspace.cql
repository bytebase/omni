CREATE TYPE "Mixed" (
  v int
);

CREATE TYPE z_inner (
  a int,
  "B c" text
);

CREATE TYPE a_outer (
  x frozen<z_inner>,
  y list<frozen<z_inner>>
);

CREATE TYPE "int" (
  v int
);

CREATE TABLE "Plain" (
  "Id x" int,
  "a,b" int,
  "key" int,
  "select" text,
  PRIMARY KEY (("Id x","a,b"))
) WITH additional_write_policy = '99p'
  AND bloom_filter_fp_chance = 1.0E-4
  AND caching = {'keys': 'ALL', 'rows_per_partition': 'NONE'}
  AND compaction = {'class': 'org.apache.cassandra.db.compaction.SizeTieredCompactionStrategy', 'max_threshold': '32', 'min_threshold': '4'}
  AND compression = {'enabled': 'false'}
  AND crc_check_chance = 1.0
  AND default_time_to_live = 0
  AND gc_grace_seconds = 864000
  AND max_index_interval = 2048
  AND memtable_flush_period_in_ms = 0
  AND min_index_interval = 128
  AND read_repair = 'BLOCKING'
  AND speculative_retry = '99p';

CREATE TABLE counts (
  id int,
  c counter,
  PRIMARY KEY (id)
) WITH additional_write_policy = '99p'
  AND bloom_filter_fp_chance = 0.01
  AND caching = {'keys': 'ALL', 'rows_per_partition': 'NONE'}
  AND compaction = {'class': 'org.apache.cassandra.db.compaction.SizeTieredCompactionStrategy', 'max_threshold': '32', 'min_threshold': '4'}
  AND compression = {'chunk_length_in_kb': '16', 'class': 'org.apache.cassandra.io.compress.LZ4Compressor'}
  AND crc_check_chance = 1.0
  AND default_time_to_live = 0
  AND gc_grace_seconds = 864000
  AND max_index_interval = 2048
  AND memtable_flush_period_in_ms = 0
  AND min_index_interval = 128
  AND read_repair = 'BLOCKING'
  AND speculative_retry = '99p';

CREATE TABLE events (
  sensor text,
  day date,
  seq int,
  "Order" text,
  zone text STATIC,
  addr frozen<a_outer>,
  alpha text,
  embedding vector<float, 3>,
  labels map<text, frozen<"Mixed">>,
  tags set<text>,
  words frozen<list<text>>,
  PRIMARY KEY ((sensor,day), seq, "Order")
) WITH CLUSTERING ORDER BY (seq DESC, "Order" ASC)
  AND comment = 'it''s'
  AND additional_write_policy = '99p'
  AND bloom_filter_fp_chance = 0.1
  AND caching = {'keys': 'ALL', 'rows_per_partition': 'NONE'}
  AND compaction = {'class': 'org.apache.cassandra.db.compaction.LeveledCompactionStrategy', 'max_threshold': '32', 'min_threshold': '4', 'sstable_size_in_mb': '100'}
  AND compression = {'chunk_length_in_kb': '16', 'class': 'org.apache.cassandra.io.compress.LZ4Compressor'}
  AND crc_check_chance = 1.0
  AND default_time_to_live = 3600
  AND gc_grace_seconds = 864000
  AND max_index_interval = 2048
  AND memtable_flush_period_in_ms = 0
  AND min_index_interval = 128
  AND read_repair = 'BLOCKING'
  AND speculative_retry = 'NEVER';

CREATE CUSTOM INDEX events_embedding ON events (embedding) USING 'StorageAttachedIndex' WITH OPTIONS = {'similarity_function': 'DOT_PRODUCT'};

CREATE INDEX events_labels ON events (entries(labels));

CREATE INDEX events_order ON events ("Order");

CREATE INDEX events_tags ON events (values(tags));

CREATE INDEX events_words ON events (full(words));

CREATE TABLE plain (
  id int,
  v int,
  PRIMARY KEY (id)
) WITH additional_write_policy = '99p'
  AND bloom_filter_fp_chance = 0.01
  AND caching = {'keys': 'ALL', 'rows_per_partition': 'NONE'}
  AND compaction = {'class': 'org.apache.cassandra.db.compaction.SizeTieredCompactionStrategy', 'max_threshold': '32', 'min_threshold': '4'}
  AND compression = {'chunk_length_in_kb': '16', 'class': 'org.apache.cassandra.io.compress.LZ4Compressor'}
  AND crc_check_chance = 1.0
  AND default_time_to_live = 0
  AND gc_grace_seconds = 864000
  AND max_index_interval = 2048
  AND memtable_flush_period_in_ms = 0
  AND min_index_interval = 128
  AND read_repair = 'BLOCKING'
  AND speculative_retry = '99p';

CREATE TABLE "table" (
  "(id)" int,
  PRIMARY KEY ("(id)")
) WITH additional_write_policy = '99p'
  AND bloom_filter_fp_chance = 0.01
  AND caching = {'keys': 'ALL', 'rows_per_partition': 'NONE'}
  AND compaction = {'class': 'org.apache.cassandra.db.compaction.SizeTieredCompactionStrategy', 'max_threshold': '32', 'min_threshold': '4'}
  AND compression = {'chunk_length_in_kb': '16', 'class': 'org.apache.cassandra.io.compress.LZ4Compressor'}
  AND crc_check_chance = 1.0
  AND default_time_to_live = 0
  AND gc_grace_seconds = 864000
  AND max_index_interval = 2048
  AND memtable_flush_period_in_ms = 0
  AND min_index_interval = 128
  AND read_repair = 'BLOCKING'
  AND speculative_retry = '99p';

CREATE MATERIALIZED VIEW "ByAlpha" AS
SELECT alpha, sensor, day, seq, "Order", tags FROM events WHERE alpha IS NOT NULL AND sensor IS NOT NULL AND day IS NOT NULL AND seq > 3 AND "Order" IS NOT NULL
PRIMARY KEY ((alpha,sensor), day, seq, "Order") WITH CLUSTERING ORDER BY (day DESC, seq ASC, "Order" ASC)
  AND comment = 'v'
  AND additional_write_policy = '99p'
  AND bloom_filter_fp_chance = 0.01
  AND caching = {'keys': 'ALL', 'rows_per_partition': 'NONE'}
  AND compaction = {'class': 'org.apache.cassandra.db.compaction.SizeTieredCompactionStrategy', 'max_threshold': '32', 'min_threshold': '4'}
  AND compression = {'chunk_length_in_kb': '16', 'class': 'org.apache.cassandra.io.compress.LZ4Compressor'}
  AND crc_check_chance = 1.0
  AND gc_grace_seconds = 864000
  AND max_index_interval = 2048
  AND memtable_flush_period_in_ms = 0
  AND min_index_interval = 128
  AND read_repair = 'BLOCKING'
  AND speculative_retry = '99p';

CREATE MATERIALIZED VIEW all_plain AS
SELECT * FROM plain WHERE id IS NOT NULL
PRIMARY KEY (id) WITH additional_write_policy = '99p'
  AND bloom_filter_fp_chance = 0.01
  AND caching = {'keys': 'ALL', 'rows_per_partition': 'NONE'}
  AND compaction = {'class': 'org.apache.cassandra.db.compaction.SizeTieredCompactionStrategy', 'max_threshold': '32', 'min_threshold': '4'}
  AND compression = {'chunk_length_in_kb': '16', 'class': 'org.apache.cassandra.io.compress.LZ4Compressor'}
  AND crc_check_chance = 1.0
  AND gc_grace_seconds = 864000
  AND max_index_interval = 2048
  AND memtable_flush_period_in_ms = 0
  AND min_index_interval = 128
  AND read_repair = 'BLOCKING'
  AND speculative_retry = '99p';

CREATE FUNCTION add_one(state tuple<int, bigint>, "Val" int)
  CALLED ON NULL INPUT
  RETURNS tuple<int, bigint>
  LANGUAGE java
  AS $$ return state; $$;

CREATE FUNCTION finish(state tuple<int, bigint>)
  RETURNS NULL ON NULL INPUT
  RETURNS double
  LANGUAGE java
  AS 'return Double.valueOf(1); // $$ it''s';

CREATE FUNCTION finish(a map<text, frozen<tuple<int, text>>>, b z_inner)
  CALLED ON NULL INPUT
  RETURNS z_inner
  LANGUAGE java
  AS $$ return b; $$;

CREATE FUNCTION plus(a int, b int)
  CALLED ON NULL INPUT
  RETURNS int
  LANGUAGE java
  AS $$ return a; $$;

CREATE FUNCTION "ttl"(a int)
  CALLED ON NULL INPUT
  RETURNS int
  LANGUAGE java
  AS $$ return a; $$;

CREATE AGGREGATE "Sum"(int)
  SFUNC plus
  STYPE int;

CREATE AGGREGATE average(int)
  SFUNC add_one
  STYPE tuple<int, bigint>
  FINALFUNC finish
  INITCOND (0, 0);

