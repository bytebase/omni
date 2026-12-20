-- DROP (drop.tsv): a table of its own holding a trigger, a rule and a policy,
-- which DROP TRIGGER, DROP RULE and DROP POLICY name, and the trigger and
-- event trigger functions the cases need. No fixture holds a plain trigger,
-- rule or policy; nothing here depends on an object of another fixture file.
CREATE SCHEMA drp;

CREATE FUNCTION drp.f_dr_trigger() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RETURN NEW; END $$;
CREATE FUNCTION drp.f_dr_event() RETURNS event_trigger LANGUAGE plpgsql AS $$ BEGIN END $$;

CREATE TABLE drp.t_dr_hold (a integer, b text);
CREATE TRIGGER trg_dr_plain AFTER INSERT ON drp.t_dr_hold FOR EACH ROW EXECUTE FUNCTION drp.f_dr_trigger();
CREATE RULE r_dr_plain AS ON UPDATE TO drp.t_dr_hold DO ALSO NOTHING;
CREATE POLICY pol_dr_plain ON drp.t_dr_hold USING (a > 0);
