-- t_geo: a SPATIAL index, on a column restricted to one spatial reference
-- system (8.0), as an index the optimizer uses needs.
CREATE TABLE rel.t_geo (a INT, b INT, c VARCHAR(20), g GEOMETRY NOT NULL SRID 4326, SPATIAL KEY sp_g (g));
INSERT INTO rel.t_geo VALUES (1, 10, 'x', ST_GeomFromText('POINT(1 1)', 4326));
