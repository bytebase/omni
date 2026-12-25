-- An index over the members of a JSON array, which 6.6 added.
CREATE TABLE rel.t_mv (a INT, b INT, c VARCHAR(20), j JSON, KEY k_mv ((CAST(j AS UNSIGNED ARRAY))));
INSERT INTO rel.t_mv VALUES (1, 10, 'x', '[1, 2]'), (2, 20, 'y', '[3]');
