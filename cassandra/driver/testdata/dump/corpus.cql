-- What a dump of a keyspace writes: names that need quotes, a type that sorts
-- before the one it holds, and each kind of index, table property, view and
-- function.
CREATE TYPE z_inner (a int, "B c" text);
CREATE TYPE a_outer (x frozen<z_inner>, y list<frozen<z_inner>>);
CREATE TYPE "Mixed" (v int);
CREATE TYPE "int" (v int);

CREATE TABLE events (
    sensor text,
    day date,
    seq int,
    "Order" text,
    alpha text,
    zone text STATIC,
    addr frozen<a_outer>,
    labels map<text, frozen<"Mixed">>,
    embedding vector<float, 3>,
    tags set<text>,
    words frozen<list<text>>,
    PRIMARY KEY ((sensor, day), seq, "Order")
) WITH CLUSTERING ORDER BY (seq DESC, "Order" ASC)
    AND comment = 'it''s'
    AND default_time_to_live = 3600
    AND compaction = {'class': 'LeveledCompactionStrategy', 'sstable_size_in_mb': '100'}
    AND speculative_retry = 'NONE';
CREATE INDEX events_order ON events ("Order");
CREATE INDEX events_labels ON events (ENTRIES(labels));
CREATE INDEX events_tags ON events (tags);
CREATE INDEX events_words ON events (FULL(words));
CREATE CUSTOM INDEX events_embedding ON events (embedding) USING 'StorageAttachedIndex' WITH OPTIONS = {'similarity_function': 'DOT_PRODUCT'};

CREATE TABLE "Plain" ("Id x" int, "a,b" int, "select" text, key int, PRIMARY KEY (("Id x", "a,b")))
    WITH compression = {'enabled': 'false'} AND bloom_filter_fp_chance = 0.0001;
CREATE TABLE "table" ("(id)" int PRIMARY KEY);
CREATE TABLE counts (id int PRIMARY KEY, c counter);

CREATE MATERIALIZED VIEW "ByAlpha" AS
    SELECT sensor, day, seq, "Order", alpha, tags FROM events
    WHERE alpha IS NOT NULL AND sensor IS NOT NULL AND day IS NOT NULL AND seq > 3 AND "Order" IS NOT NULL
    PRIMARY KEY ((alpha, sensor), day, seq, "Order")
    WITH CLUSTERING ORDER BY (day DESC, seq ASC, "Order" ASC) AND comment = 'v';
CREATE TABLE plain (id int PRIMARY KEY, v int);
CREATE MATERIALIZED VIEW all_plain AS SELECT * FROM plain WHERE id IS NOT NULL PRIMARY KEY (id);

CREATE FUNCTION add_one(state tuple<int, bigint>, "Val" int) CALLED ON NULL INPUT RETURNS tuple<int, bigint> LANGUAGE java AS $$ return state; $$;
CREATE FUNCTION finish(state tuple<int, bigint>) RETURNS NULL ON NULL INPUT RETURNS double LANGUAGE java AS 'return Double.valueOf(1); // $$ it''s';
CREATE FUNCTION finish(a map<text, frozen<tuple<int, text>>>, b z_inner) CALLED ON NULL INPUT RETURNS z_inner LANGUAGE java AS $$ return b; $$;
CREATE FUNCTION plus(a int, b int) CALLED ON NULL INPUT RETURNS int LANGUAGE java AS $$ return a; $$;
CREATE AGGREGATE average(int) SFUNC add_one STYPE tuple<int, bigint> FINALFUNC finish INITCOND (0, 0);
CREATE AGGREGATE "Sum"(int) SFUNC plus STYPE int;
CREATE FUNCTION "ttl"(a int) CALLED ON NULL INPUT RETURNS int LANGUAGE java AS $$ return a; $$;
