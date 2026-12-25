-- A list with a DEFAULT partition, which 7.3 added.
CREATE TABLE rel.t_part_default (a INT NOT NULL, b INT, c VARCHAR(20))
  PARTITION BY LIST (a) (PARTITION p0 VALUES IN (1, 2, 3), PARTITION pd DEFAULT);
INSERT INTO rel.t_part_default VALUES (1, 10, 'x'), (9, 20, 'y');
