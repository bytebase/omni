-- COMMENT ON (cases/comment.tsv): a table with a trigger, a rule and a
-- policy, which no other fixture file holds, for COMMENT ON TRIGGER, RULE
-- and POLICY. Everything here is in schema cmt and depends only on this
-- file's own objects; no other object depends on it.
CREATE SCHEMA cmt;
CREATE FUNCTION cmt.f_cmt_trigger() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RETURN NEW; END $$;
CREATE TABLE cmt.t_cmt_plain (a integer, b text);
CREATE TRIGGER trg_cmt_plain BEFORE INSERT ON cmt.t_cmt_plain FOR EACH ROW EXECUTE FUNCTION cmt.f_cmt_trigger();
CREATE RULE r_cmt_plain AS ON UPDATE TO cmt.t_cmt_plain DO ALSO NOTHING;
CREATE POLICY pol_cmt_plain ON cmt.t_cmt_plain USING (a > 0);
