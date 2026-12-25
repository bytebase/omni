CREATE VIEW rel.v_plain AS SELECT a, b, c FROM rel.t_plain;
CREATE VIEW rel.v_star AS SELECT * FROM rel.t_pk;
CREATE VIEW rel.v_nested AS SELECT a, b FROM rel.v_plain;
CREATE ALGORITHM = MERGE SQL SECURITY INVOKER VIEW rel.v_check AS SELECT a, b, c FROM rel.t_plain WHERE b > 0 WITH CASCADED CHECK OPTION;
CREATE VIEW other.v_cross AS SELECT a, b FROM rel.t_plain;
