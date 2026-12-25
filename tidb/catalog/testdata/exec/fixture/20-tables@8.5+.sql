-- A partitioned table with an index over all its partitions, which 8.5 has.
CREATE TABLE rel.t_global (a INT NOT NULL, b INT, c VARCHAR(20), PRIMARY KEY (a), UNIQUE KEY u_b (b) GLOBAL)
  PARTITION BY HASH (a) PARTITIONS 2;
INSERT INTO rel.t_global VALUES (1, 10, 'x'), (2, 20, 'y');
-- A vector column.
CREATE TABLE rel.t_vec (a INT NOT NULL, b INT, c VARCHAR(20), v VECTOR(3), PRIMARY KEY (a));
INSERT INTO rel.t_vec VALUES (1, 10, 'x', '[1, 2, 3]');
