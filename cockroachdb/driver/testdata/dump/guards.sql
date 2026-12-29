-- What TestDump adds to corpus.sql: row-level security, triggers and a composite
-- type's comment, which 24.1 does not have.
CREATE TYPE app.measure AS (a INT8, b STRING);
COMMENT ON TYPE app.measure IS 'two values';
CREATE TABLE app.guarded (id INT8 PRIMARY KEY, "Own er" STRING, n INT8);
CREATE FUNCTION app.may_read(o STRING) RETURNS BOOL LANGUAGE SQL AS $$ SELECT o = 'x' $$;
CREATE FUNCTION app."Log It"() RETURNS TRIGGER LANGUAGE PLPGSQL AS $$ BEGIN INSERT INTO app.calls VALUES (1, 1); RETURN NEW; END $$;
ALTER TABLE app.guarded ENABLE ROW LEVEL SECURITY, FORCE ROW LEVEL SECURITY;
CREATE POLICY everyone ON app.guarded;
CREATE POLICY "By Owner" ON app.guarded AS RESTRICTIVE FOR SELECT TO root, public USING (app.may_read("Own er"));
CREATE POLICY edits ON app.guarded FOR UPDATE USING (n > 0) WITH CHECK ("Own er" = 'it''s');
CREATE TRIGGER "Log Change" BEFORE INSERT OR UPDATE ON app.guarded FOR EACH ROW WHEN ((NEW).n > 1) EXECUTE FUNCTION app."Log It"('one', 'two');
CREATE TRIGGER log_removal AFTER DELETE ON app.guarded FOR EACH ROW EXECUTE FUNCTION app."Log It"();
ALTER TABLE app.guarded SET (schema_locked = true);
