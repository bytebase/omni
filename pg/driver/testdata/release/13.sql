-- What PostgreSQL 13 added to a schema, beside corpus.sql, which 12 takes:
-- gen_random_uuid() in core, an index's deduplicate_items and operator class
-- parameters, FETCH FIRST ... WITH TIES, and a BEFORE row trigger on a
-- partitioned table.
CREATE SCHEMA r13;
CREATE TABLE r13.docs (id uuid DEFAULT gen_random_uuid() PRIMARY KEY, body text, n int);
CREATE INDEX docs_body ON r13.docs (body) WITH (deduplicate_items = off);
CREATE INDEX docs_words ON r13.docs USING gist (to_tsvector('simple', body) tsvector_ops (siglen = 100));
CREATE VIEW r13.top_docs AS SELECT id, n FROM r13.docs ORDER BY n FETCH FIRST 3 ROWS WITH TIES;
CREATE TABLE r13.parted (id int, k text, note text) PARTITION BY LIST (k);
CREATE TABLE r13.parted_a PARTITION OF r13.parted FOR VALUES IN ('a');
CREATE FUNCTION r13.stamp() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN NEW.note := coalesce(NEW.note, 'n'); RETURN NEW; END $$;
CREATE TRIGGER parted_stamp BEFORE INSERT ON r13.parted FOR EACH ROW EXECUTE FUNCTION r13.stamp();
