-- Tables of what only MariaDB has.
-- t_versioned: system-versioned, with row start and end hidden, a row and a
-- row of history.
CREATE TABLE rel.t_versioned (a INT, b INT, c VARCHAR(20)) WITH SYSTEM VERSIONING;
INSERT INTO rel.t_versioned VALUES (1, 10, 'x'), (2, 20, 'y');
DELETE FROM rel.t_versioned WHERE a = 2;
-- t_vers_cols: system-versioned, with row start and end named and one column
-- that keeps no history.
CREATE TABLE rel.t_vers_cols (a INT, b INT WITHOUT SYSTEM VERSIONING, c VARCHAR(20),
  rs TIMESTAMP(6) GENERATED ALWAYS AS ROW START, re TIMESTAMP(6) GENERATED ALWAYS AS ROW END,
  PERIOD FOR SYSTEM_TIME (rs, re)) WITH SYSTEM VERSIONING;
INSERT INTO rel.t_vers_cols (a, b, c) VALUES (1, 10, 'x');
-- t_part_hist: its history in partitions of its own, of 1,000 rows each.
CREATE TABLE rel.t_part_hist (a INT, b INT, c VARCHAR(20)) WITH SYSTEM VERSIONING
  PARTITION BY SYSTEM_TIME LIMIT 1000 (PARTITION p0 HISTORY, PARTITION p1 HISTORY, PARTITION pn CURRENT);
INSERT INTO rel.t_part_hist VALUES (1, 10, 'x');
-- t_period: an application-time period, and a key no two rows overlap in.
CREATE TABLE rel.t_period (a INT, b INT, c VARCHAR(20), s DATE, e DATE, PERIOD FOR p (s, e), UNIQUE KEY u_p (a, p WITHOUT OVERLAPS));
INSERT INTO rel.t_period VALUES (1, 10, 'x', '2020-01-01', '2020-02-01'), (1, 20, 'y', '2020-02-01', '2020-03-01');
-- t_invis: a column SELECT * leaves out.
CREATE TABLE rel.t_invis (a INT, b INT, c VARCHAR(20), i INT NOT NULL DEFAULT 1 INVISIBLE);
INSERT INTO rel.t_invis VALUES (1, 10, 'x');
-- t_hash: a unique key over a whole TEXT, which is kept as a hash.
CREATE TABLE rel.t_hash (a INT, b INT, c VARCHAR(20), d TEXT, UNIQUE KEY u_d (d));
INSERT INTO rel.t_hash VALUES (1, 10, 'x', 'one'), (2, 20, 'y', 'two');
-- t_mtypes: MariaDB's own types, and a compressed column.
CREATE TABLE rel.t_mtypes (a INT, b INT, c VARCHAR(20), u UUID, i6 INET6, z VARCHAR(100) COMPRESSED);
INSERT INTO rel.t_mtypes VALUES (1, 10, 'x', '123e4567-e89b-12d3-a456-426655440000', '::1', 'z');
