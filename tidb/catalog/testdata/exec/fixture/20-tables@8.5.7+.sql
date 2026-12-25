-- An index over some of the rows, which 8.5.7 added.
CREATE TABLE rel.t_partial (a INT, b INT, c VARCHAR(20), KEY k_some (a) WHERE b > 10);
INSERT INTO rel.t_partial VALUES (1, 10, 'x'), (2, 20, 'y');
