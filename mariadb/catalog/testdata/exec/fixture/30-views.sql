-- Routines, then the views, triggers and events over the tables.
CREATE PROCEDURE rel.p_plain() SELECT a, b FROM rel.t_plain;
CREATE FUNCTION rel.f_plain(x INT) RETURNS INT DETERMINISTIC RETURN x + 1;
CREATE PROCEDURE rel.p_args(IN x INT, OUT y VARCHAR(20), INOUT z INT) COMMENT 'args' SQL SECURITY INVOKER
BEGIN
  SET y = 'v';
  SET z = z + x;
END;
CREATE AGGREGATE FUNCTION rel.f_agg(x INT) RETURNS INT
BEGIN
  DECLARE s INT DEFAULT 0;
  DECLARE CONTINUE HANDLER FOR NOT FOUND RETURN s;
  LOOP
    FETCH GROUP NEXT ROW;
    SET s = s + x;
  END LOOP;
END;

CREATE VIEW rel.v_plain AS SELECT a, b, c FROM rel.t_plain;
CREATE VIEW rel.v_star AS SELECT * FROM rel.t_pk;
-- v_nested: a view over a view.
CREATE VIEW rel.v_nested AS SELECT a, b FROM rel.v_plain;
-- v_check: every view option away from its default.
CREATE ALGORITHM = MERGE SQL SECURITY INVOKER VIEW rel.v_check AS SELECT a, b, c FROM rel.t_plain WHERE b > 0 WITH CASCADED CHECK OPTION;
-- v_func: a view that calls a function.
CREATE VIEW rel.v_func AS SELECT rel.f_plain(a) AS f FROM rel.t_plain;
-- other.v_cross: a view over another database's table.
CREATE VIEW other.v_cross AS SELECT a, b FROM rel.t_plain;

CREATE TRIGGER rel.trg_plain BEFORE INSERT ON rel.t_plain FOR EACH ROW SET NEW.b = NEW.b + 1;
-- trg_after: a trigger that writes another table.
CREATE TRIGGER rel.trg_after AFTER UPDATE ON rel.t_pk FOR EACH ROW INSERT INTO rel.t_empty (a) VALUES (NEW.a);

-- Events, scheduled far enough ahead that none runs: ev_plain recurring
-- and disabled, ev_at once.
CREATE EVENT rel.ev_plain ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' DISABLE COMMENT 'daily' DO DELETE FROM rel.t_empty;
CREATE EVENT rel.ev_at ON SCHEDULE AT '2035-01-01 00:00:00' ON COMPLETION PRESERVE DO INSERT INTO rel.t_empty (a) VALUES (1);
