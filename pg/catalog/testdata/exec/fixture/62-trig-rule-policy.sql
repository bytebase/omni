-- Triggers, rules and policies (cases/triggers_rules_policies.tsv): the
-- table a rule's actions write to. It depends on nothing of another file,
-- and no other object depends on it.
CREATE TABLE rel.t_tr_log (a integer, b text);
