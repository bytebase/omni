-- pin: default oceanbase/oceanbase-ce:4.3.5.6-106000012026040916 sha256:31086a6900c21c479c2bcd942b6a28c53b17a51f4e9b9eb8eafcc596adfcd2e3 v4.3.5_CE_BP6

== TestViewNamesAndJoinColumnsOracle default#1
> exec
| CREATE TABLE n1 (a INT, b INT)
< ok 0 0
> exec
| CREATE TABLE j1 (k1 VARCHAR(11), a VARCHAR(12))
< ok 0 0
> exec
| CREATE TABLE j2 (k1 VARCHAR(21), k2 VARCHAR(22), b VARCHAR(23))
< ok 0 0
> exec
| CREATE TABLE j3 (k2 VARCHAR(31), k3 VARCHAR(32), c VARCHAR(33))
< ok 0 0
> exec
| CREATE TABLE j4 (k3 VARCHAR(41), d VARCHAR(42))
< ok 0 0
> exec
| CREATE TABLE j5 (a VARCHAR(51), k1 VARCHAR(52), b VARCHAR(53), k2 VARCHAR(54))
< ok 0 0
> exec
| CREATE TABLE p (k VARCHAR(61), p1 VARCHAR(62))
< ok 0 0
> exec
| CREATE TABLE q (q1 VARCHAR(71), q2 VARCHAR(72))
< ok 0 0
> exec
| CREATE TABLE r (r1 VARCHAR(81), k VARCHAR(82))
< ok 0 0
> exec
| CREATE TABLE s (s1 VARCHAR(91), s2 VARCHAR(92))
< ok 0 0
> exec
| CREATE TABLE u (k VARCHAR(101), u1 VARCHAR(102))
< ok 0 0
> exec
| CREATE VIEW a01 AS SELECT (WITH c AS (SELECT 1 AS x) SELECT x FROM c UNION SELECT 2) FROM n1
< ok 0 0
> query
| SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'a01' ORDER BY ORDINAL_POSITION
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| (WITH c AS (SELECT 1 AS x) SELECT x FROM c UNION SELECT 2)
> exec
| CREATE VIEW a02 AS select (with c as (select 1 as x) select x from   c union select 2) from n1
< ok 0 0
> query
| SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'a02' ORDER BY ORDINAL_POSITION
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| (with c as (select 1 as x) select x from   c union select 2)
> exec
| CREATE VIEW a03 AS SELECT (SELECT 1 UNION SELECT 2) FROM n1
< ok 0 0
> query
| SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'a03' ORDER BY ORDINAL_POSITION
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| (SELECT 1 UNION SELECT 2)
> exec
| CREATE VIEW a04 AS SELECT (SELECT a FROM n1 GROUP BY a HAVING a > 0 ORDER BY a LIMIT 1), (SELECT DISTINCT a FROM n1 LIMIT 1) FROM n1
< ok 0 0
> query
| SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'a04' ORDER BY ORDINAL_POSITION
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| (SELECT a FROM n1 GROUP BY a HAVING a > 0 ORDER BY a LIMIT 1)
< row
: bytes
| (SELECT DISTINCT a FROM n1 LIMIT 1)
> exec
| CREATE VIEW a05 AS SELECT a+1, a  +  1, count(*), cast(a as char) FROM n1 GROUP BY a
< ok 0 0
> query
| SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'a05' ORDER BY ORDINAL_POSITION
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| a+1
< row
: bytes
| a  +  1
< row
: bytes
| count(*)
< row
: bytes
| cast(a as char)
> exec
| CREATE VIEW a06 AS SELECT (a), ((b)), (1), 0004, - 2, x'41', B'10', true, date '2020-01-01', ('e'), (null) FROM n1
< ok 0 0
> query
| SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'a06' ORDER BY ORDINAL_POSITION
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| a
< row
: bytes
| b
< row
: bytes
| (1)
< row
: bytes
| 0004
< row
: bytes
| - 2
< row
: bytes
| x'41'
< row
: bytes
| B'10'
< row
: bytes
| true
< row
: bytes
| date '2020-01-01'
< row
: bytes
| e
< row
: bytes
| NULL
> exec
| CREATE VIEW a07 AS SELECT a /* c */ + 1 FROM n1
< ok 0 0
> query
| SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'a07' ORDER BY ORDINAL_POSITION
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| a /* c */ + 1
> exec
| CREATE VIEW a08 AS SELECT concat('éééééééééééééééééééééééééééééééééééééééééééééééééé') FROM n1
< ok 0 0
> query
| SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'a08' ORDER BY ORDINAL_POSITION
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| Name_exp_1
> exec
| CREATE VIEW a09 AS SELECT concat('eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee') FROM n1
< ok 0 0
> query
| SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'a09' ORDER BY ORDINAL_POSITION
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| Name_exp_1
> exec
| CREATE VIEW a10 AS SELECT * FROM (SELECT a+1, b FROM n1) d
< ok 0 0
> query
| SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'a10' ORDER BY ORDINAL_POSITION
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| a+1
< row
: bytes
| b
> exec
| CREATE VIEW a11 AS SELECT (select   1), (SELECT a FROM n1 LIMIT 1) + 0 FROM n1
< ok 0 0
> query
| SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'a11' ORDER BY ORDINAL_POSITION
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| (select   1)
< row
: bytes
| (SELECT a FROM n1 LIMIT 1) + 0
> exec
| CREATE VIEW a12 AS SELECT a IN (SELECT a FROM n1), a in (1,2) FROM n1
< ok 0 0
> query
| SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'a12' ORDER BY ORDINAL_POSITION
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| a IN (SELECT a FROM n1)
< row
: bytes
| a in (1,2)
> exec
| CREATE VIEW a13 AS SELECT a + 1 AS `x + y`, count(*) AS `count(z)` FROM n1
< ok 0 0
> query
| SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'a13' ORDER BY ORDINAL_POSITION
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| x + y
< row
: bytes
| count(z)
> exec
| CREATE VIEW a14 AS SELECT EXISTS (SELECT 1 UNION SELECT 2), a IN (SELECT 1 UNION SELECT 2) FROM n1
< ok 0 0
> query
| SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'a14' ORDER BY ORDINAL_POSITION
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| EXISTS (SELECT 1 UNION SELECT 2)
< row
: bytes
| a IN (SELECT 1 UNION SELECT 2)
> exec
| CREATE VIEW a15 AS SELECT * FROM (SELECT `a`+1 FROM n1) d
< ok 0 0
> query
| SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'a15' ORDER BY ORDINAL_POSITION
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| `a`+1
> exec
| CREATE VIEW a16 AS SELECT * FROM (SELECT a AS `x``y` FROM n1) d
< ok 0 0
> query
| SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'a16' ORDER BY ORDINAL_POSITION
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| x`y
> exec
| CREATE VIEW b01 AS SELECT * FROM (j1 JOIN j2 USING (k1)) JOIN j3 USING (k2)
< ok 0 0
> query
| SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b01' ORDER BY ORDINAL_POSITION
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| k2
< row
: bytes
| k1
< row
: bytes
| a
< row
: bytes
| b
< row
: bytes
| k3
< row
: bytes
| c
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b01' ORDER BY ORDINAL_POSITION
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "TEXT"
< row
: bytes
| k2 varchar(22)
< row
: bytes
| k1 varchar(11)
< row
: bytes
| a varchar(12)
< row
: bytes
| b varchar(23)
< row
: bytes
| k3 varchar(32)
< row
: bytes
| c varchar(33)
> exec
| CREATE VIEW b02 AS SELECT * FROM j3 JOIN (j1 JOIN j2 USING (k1)) USING (k2)
< ok 0 0
> query
| SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b02' ORDER BY ORDINAL_POSITION
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| k2
< row
: bytes
| k3
< row
: bytes
| c
< row
: bytes
| k1
< row
: bytes
| a
< row
: bytes
| b
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b02' ORDER BY ORDINAL_POSITION
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "TEXT"
< row
: bytes
| k2 varchar(31)
< row
: bytes
| k3 varchar(32)
< row
: bytes
| c varchar(33)
< row
: bytes
| k1 varchar(11)
< row
: bytes
| a varchar(12)
< row
: bytes
| b varchar(23)
> exec
| CREATE VIEW b03 AS SELECT j1.a, k2, c FROM (j1 JOIN j2 ON j1.k1 = j2.k1) JOIN j3 USING (k2)
< ok 0 0
> query
| SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b03' ORDER BY ORDINAL_POSITION
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| a
< row
: bytes
| k2
< row
: bytes
| c
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b03' ORDER BY ORDINAL_POSITION
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "TEXT"
< row
: bytes
| a varchar(12)
< row
: bytes
| k2 varchar(22)
< row
: bytes
| c varchar(33)
> exec
| CREATE VIEW b04 AS SELECT * FROM (j1 NATURAL JOIN j2) NATURAL JOIN j3
< ok 0 0
> query
| SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b04' ORDER BY ORDINAL_POSITION
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| k2
< row
: bytes
| k1
< row
: bytes
| a
< row
: bytes
| b
< row
: bytes
| k3
< row
: bytes
| c
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b04' ORDER BY ORDINAL_POSITION
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "TEXT"
< row
: bytes
| k2 varchar(22)
< row
: bytes
| k1 varchar(11)
< row
: bytes
| a varchar(12)
< row
: bytes
| b varchar(23)
< row
: bytes
| k3 varchar(32)
< row
: bytes
| c varchar(33)
> exec
| CREATE VIEW b05 AS SELECT * FROM j3 NATURAL JOIN (j1 NATURAL JOIN j2)
< ok 0 0
> query
| SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b05' ORDER BY ORDINAL_POSITION
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| k2
< row
: bytes
| k3
< row
: bytes
| c
< row
: bytes
| k1
< row
: bytes
| a
< row
: bytes
| b
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b05' ORDER BY ORDINAL_POSITION
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "TEXT"
< row
: bytes
| k2 varchar(31)
< row
: bytes
| k3 varchar(32)
< row
: bytes
| c varchar(33)
< row
: bytes
| k1 varchar(11)
< row
: bytes
| a varchar(12)
< row
: bytes
| b varchar(23)
> exec
| CREATE VIEW b06 AS SELECT * FROM j1 RIGHT JOIN j2 USING (k1)
< ok 0 0
> query
| SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b06' ORDER BY ORDINAL_POSITION
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| k1
< row
: bytes
| k2
< row
: bytes
| b
< row
: bytes
| a
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b06' ORDER BY ORDINAL_POSITION
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "TEXT"
< row
: bytes
| k1 varchar(21)
< row
: bytes
| k2 varchar(22)
< row
: bytes
| b varchar(23)
< row
: bytes
| a varchar(12)
> exec
| CREATE VIEW b07 AS SELECT k1 FROM j1 RIGHT JOIN j2 USING (k1)
< ok 0 0
> query
| SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b07' ORDER BY ORDINAL_POSITION
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| k1
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b07' ORDER BY ORDINAL_POSITION
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "TEXT"
< row
: bytes
| k1 varchar(21)
> exec
| CREATE VIEW b08 AS SELECT * FROM (j1 RIGHT JOIN j2 USING (k1)) JOIN j3 USING (k2)
< ok 0 0
> query
| SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b08' ORDER BY ORDINAL_POSITION
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| k2
< row
: bytes
| k1
< row
: bytes
| b
< row
: bytes
| a
< row
: bytes
| k3
< row
: bytes
| c
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b08' ORDER BY ORDINAL_POSITION
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "TEXT"
< row
: bytes
| k2 varchar(22)
< row
: bytes
| k1 varchar(21)
< row
: bytes
| b varchar(23)
< row
: bytes
| a varchar(12)
< row
: bytes
| k3 varchar(32)
< row
: bytes
| c varchar(33)
> exec
| CREATE VIEW b09 AS SELECT * FROM (j1 JOIN j2 USING (k1)) RIGHT JOIN j3 USING (k2)
< ok 0 0
> query
| SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b09' ORDER BY ORDINAL_POSITION
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| k2
< row
: bytes
| k3
< row
: bytes
| c
< row
: bytes
| k1
< row
: bytes
| a
< row
: bytes
| b
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b09' ORDER BY ORDINAL_POSITION
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "TEXT"
< row
: bytes
| k2 varchar(31)
< row
: bytes
| k3 varchar(32)
< row
: bytes
| c varchar(33)
< row
: bytes
| k1 varchar(11)
< row
: bytes
| a varchar(12)
< row
: bytes
| b varchar(23)
> exec
| CREATE VIEW b10 AS SELECT * FROM j1 NATURAL RIGHT JOIN j2
< ok 0 0
> query
| SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b10' ORDER BY ORDINAL_POSITION
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| k1
< row
: bytes
| k2
< row
: bytes
| b
< row
: bytes
| a
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b10' ORDER BY ORDINAL_POSITION
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "TEXT"
< row
: bytes
| k1 varchar(21)
< row
: bytes
| k2 varchar(22)
< row
: bytes
| b varchar(23)
< row
: bytes
| a varchar(12)
> exec
| CREATE VIEW b11 AS SELECT * FROM ((j1 JOIN j2 USING (k1)) JOIN j3 USING (k2)) JOIN j4 USING (k3)
< ok 0 0
> query
| SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b11' ORDER BY ORDINAL_POSITION
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| k3
< row
: bytes
| k2
< row
: bytes
| k1
< row
: bytes
| a
< row
: bytes
| b
< row
: bytes
| c
< row
: bytes
| d
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b11' ORDER BY ORDINAL_POSITION
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "TEXT"
< row
: bytes
| k3 varchar(32)
< row
: bytes
| k2 varchar(22)
< row
: bytes
| k1 varchar(11)
< row
: bytes
| a varchar(12)
< row
: bytes
| b varchar(23)
< row
: bytes
| c varchar(33)
< row
: bytes
| d varchar(42)
> exec
| CREATE VIEW b12 AS SELECT * FROM (SELECT k1, a FROM j1) d JOIN j2 USING (k1)
< ok 0 0
> query
| SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b12' ORDER BY ORDINAL_POSITION
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| k1
< row
: bytes
| a
< row
: bytes
| k2
< row
: bytes
| b
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b12' ORDER BY ORDINAL_POSITION
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "TEXT"
< row
: bytes
| k1 varchar(11)
< row
: bytes
| a varchar(12)
< row
: bytes
| k2 varchar(22)
< row
: bytes
| b varchar(23)
> exec
| CREATE VIEW b13 AS SELECT * FROM j2 JOIN (SELECT k2, c FROM j3) d USING (k2)
< ok 0 0
> query
| SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b13' ORDER BY ORDINAL_POSITION
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| k2
< row
: bytes
| k1
< row
: bytes
| b
< row
: bytes
| c
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b13' ORDER BY ORDINAL_POSITION
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "TEXT"
< row
: bytes
| k2 varchar(22)
< row
: bytes
| k1 varchar(21)
< row
: bytes
| b varchar(23)
< row
: bytes
| c varchar(33)
> exec
| CREATE VIEW b14 AS SELECT * FROM (SELECT k1, a FROM j1) d NATURAL JOIN j2
< ok 0 0
> query
| SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b14' ORDER BY ORDINAL_POSITION
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| k1
< row
: bytes
| a
< row
: bytes
| k2
< row
: bytes
| b
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b14' ORDER BY ORDINAL_POSITION
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "TEXT"
< row
: bytes
| k1 varchar(11)
< row
: bytes
| a varchar(12)
< row
: bytes
| k2 varchar(22)
< row
: bytes
| b varchar(23)
> exec
| CREATE VIEW b15 AS SELECT * FROM j5 JOIN (SELECT k1, k2 FROM j2) d USING (k2, k1)
< ok 0 0
> query
| SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b15' ORDER BY ORDINAL_POSITION
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| k1
< row
: bytes
| k2
< row
: bytes
| a
< row
: bytes
| b
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b15' ORDER BY ORDINAL_POSITION
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "TEXT"
< row
: bytes
| k1 varchar(52)
< row
: bytes
| k2 varchar(54)
< row
: bytes
| a varchar(51)
< row
: bytes
| b varchar(53)
> exec
| CREATE VIEW b16 AS SELECT * FROM j1 RIGHT JOIN j2 USING (k1) WHERE k1 > 0 ORDER BY k1
< ok 0 0
> query
| SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b16' ORDER BY ORDINAL_POSITION
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| k1
< row
: bytes
| k2
< row
: bytes
| b
< row
: bytes
| a
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b16' ORDER BY ORDINAL_POSITION
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "TEXT"
< row
: bytes
| k1 varchar(21)
< row
: bytes
| k2 varchar(22)
< row
: bytes
| b varchar(23)
< row
: bytes
| a varchar(12)
> exec
| CREATE VIEW b17 AS SELECT * FROM u JOIN ((q RIGHT JOIN p ON 1=1) JOIN s ON 1=1) USING (k)
< ok 0 0
> query
| SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b17' ORDER BY ORDINAL_POSITION
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| k
< row
: bytes
| u1
< row
: bytes
| q1
< row
: bytes
| q2
< row
: bytes
| p1
< row
: bytes
| s1
< row
: bytes
| s2
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b17' ORDER BY ORDINAL_POSITION
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "TEXT"
< row
: bytes
| k varchar(101)
< row
: bytes
| u1 varchar(102)
< row
: bytes
| q1 varchar(71)
< row
: bytes
| q2 varchar(72)
< row
: bytes
| p1 varchar(62)
< row
: bytes
| s1 varchar(91)
< row
: bytes
| s2 varchar(92)
> exec
| CREATE VIEW b18 AS SELECT * FROM (p JOIN r USING (k)) RIGHT JOIN q ON 1=1
< ok 0 0
> query
| SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b18' ORDER BY ORDINAL_POSITION
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| k
< row
: bytes
| p1
< row
: bytes
| r1
< row
: bytes
| q1
< row
: bytes
| q2
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b18' ORDER BY ORDINAL_POSITION
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "TEXT"
< row
: bytes
| k varchar(61)
< row
: bytes
| p1 varchar(62)
< row
: bytes
| r1 varchar(81)
< row
: bytes
| q1 varchar(71)
< row
: bytes
| q2 varchar(72)
> exec
| CREATE VIEW b19 AS SELECT * FROM j1 JOIN j2 USING (K1)
< ok 0 0
> query
| SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b19' ORDER BY ORDINAL_POSITION
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| k1
< row
: bytes
| a
< row
: bytes
| k2
< row
: bytes
| b
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b19' ORDER BY ORDINAL_POSITION
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "TEXT"
< row
: bytes
| k1 varchar(11)
< row
: bytes
| a varchar(12)
< row
: bytes
| k2 varchar(22)
< row
: bytes
| b varchar(23)
> exec
| CREATE VIEW b20 AS SELECT * FROM j4, j1 JOIN j2 USING (k1)
< ok 0 0
> query
| SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b20' ORDER BY ORDINAL_POSITION
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| k3
< row
: bytes
| d
< row
: bytes
| k1
< row
: bytes
| a
< row
: bytes
| k2
< row
: bytes
| b
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b20' ORDER BY ORDINAL_POSITION
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "TEXT"
< row
: bytes
| k3 varchar(41)
< row
: bytes
| d varchar(42)
< row
: bytes
| k1 varchar(11)
< row
: bytes
| a varchar(12)
< row
: bytes
| k2 varchar(22)
< row
: bytes
| b varchar(23)
> exec
| CREATE VIEW b21 AS SELECT * FROM j4 JOIN j1 ON j4.d = j1.a JOIN j2 USING (k1)
< ok 0 0
> query
| SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b21' ORDER BY ORDINAL_POSITION
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| k1
< row
: bytes
| k3
< row
: bytes
| d
< row
: bytes
| a
< row
: bytes
| k2
< row
: bytes
| b
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b21' ORDER BY ORDINAL_POSITION
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "TEXT"
< row
: bytes
| k1 varchar(11)
< row
: bytes
| k3 varchar(41)
< row
: bytes
| d varchar(42)
< row
: bytes
| a varchar(12)
< row
: bytes
| k2 varchar(22)
< row
: bytes
| b varchar(23)
> exec
| CREATE VIEW b22 AS SELECT * FROM u JOIN (q RIGHT JOIN (s RIGHT JOIN p ON 1=1) ON 1=1) USING (k)
< ok 0 0
> query
| SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b22' ORDER BY ORDINAL_POSITION
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| k
< row
: bytes
| u1
< row
: bytes
| q1
< row
: bytes
| q2
< row
: bytes
| s1
< row
: bytes
| s2
< row
: bytes
| p1
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b22' ORDER BY ORDINAL_POSITION
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "TEXT"
< row
: bytes
| k varchar(101)
< row
: bytes
| u1 varchar(102)
< row
: bytes
| q1 varchar(71)
< row
: bytes
| q2 varchar(72)
< row
: bytes
| s1 varchar(91)
< row
: bytes
| s2 varchar(92)
< row
: bytes
| p1 varchar(62)
> exec
| CREATE VIEW b23 AS SELECT * FROM p NATURAL RIGHT JOIN q
< ok 0 0
> query
| SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b23' ORDER BY ORDINAL_POSITION
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| k
< row
: bytes
| p1
< row
: bytes
| q1
< row
: bytes
| q2
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b23' ORDER BY ORDINAL_POSITION
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "TEXT"
< row
: bytes
| k varchar(61)
< row
: bytes
| p1 varchar(62)
< row
: bytes
| q1 varchar(71)
< row
: bytes
| q2 varchar(72)
> exec
| CREATE VIEW b24 AS SELECT * FROM u NATURAL JOIN (p NATURAL RIGHT JOIN q)
< ok 0 0
> query
| SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b24' ORDER BY ORDINAL_POSITION
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| k
< row
: bytes
| u1
< row
: bytes
| p1
< row
: bytes
| q1
< row
: bytes
| q2
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b24' ORDER BY ORDINAL_POSITION
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "TEXT"
< row
: bytes
| k varchar(101)
< row
: bytes
| u1 varchar(102)
< row
: bytes
| p1 varchar(62)
< row
: bytes
| q1 varchar(71)
< row
: bytes
| q2 varchar(72)
> exec
| CREATE VIEW b25 AS SELECT * FROM (q NATURAL LEFT JOIN p) NATURAL JOIN u
< ok 0 0
> query
| SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b25' ORDER BY ORDINAL_POSITION
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| k
< row
: bytes
| q1
< row
: bytes
| q2
< row
: bytes
| p1
< row
: bytes
| u1
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b25' ORDER BY ORDINAL_POSITION
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "TEXT"
< row
: bytes
| k varchar(61)
< row
: bytes
| q1 varchar(71)
< row
: bytes
| q2 varchar(72)
< row
: bytes
| p1 varchar(62)
< row
: bytes
| u1 varchar(102)
> exec
| CREATE VIEW b26 AS SELECT * FROM r JOIN p USING (k)
< ok 0 0
> query
| SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b26' ORDER BY ORDINAL_POSITION
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| k
< row
: bytes
| r1
< row
: bytes
| p1
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b26' ORDER BY ORDINAL_POSITION
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "TEXT"
< row
: bytes
| k varchar(82)
< row
: bytes
| r1 varchar(81)
< row
: bytes
| p1 varchar(62)
> exec
| CREATE VIEW b27 AS SELECT * FROM j2 RIGHT JOIN (SELECT a, k1, k2 FROM j5) d USING (k2, k1)
< ok 0 0
> query
| SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b27' ORDER BY ORDINAL_POSITION
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| k1
< row
: bytes
| k2
< row
: bytes
| a
< row
: bytes
| b
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b27' ORDER BY ORDINAL_POSITION
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "TEXT"
< row
: bytes
| k1 varchar(52)
< row
: bytes
| k2 varchar(54)
< row
: bytes
| a varchar(51)
< row
: bytes
| b varchar(23)
> exec
| CREATE VIEW b28 AS SELECT * FROM (SELECT * FROM j1 RIGHT JOIN j2 USING (k1)) d
< ok 0 0
> query
| SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b28' ORDER BY ORDINAL_POSITION
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| k1
< row
: bytes
| k2
< row
: bytes
| b
< row
: bytes
| a
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b28' ORDER BY ORDINAL_POSITION
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "TEXT"
< row
: bytes
| k1 varchar(21)
< row
: bytes
| k2 varchar(22)
< row
: bytes
| b varchar(23)
< row
: bytes
| a varchar(12)
> exec
| CREATE VIEW b29 AS SELECT * FROM j1 RIGHT JOIN (j2 RIGHT JOIN j3 USING (k2)) USING (k1)
< ok 0 0
> query
| SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b29' ORDER BY ORDINAL_POSITION
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| k1
< row
: bytes
| k2
< row
: bytes
| k3
< row
: bytes
| c
< row
: bytes
| b
< row
: bytes
| a
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b29' ORDER BY ORDINAL_POSITION
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "TEXT"
< row
: bytes
| k1 varchar(21)
< row
: bytes
| k2 varchar(31)
< row
: bytes
| k3 varchar(32)
< row
: bytes
| c varchar(33)
< row
: bytes
| b varchar(23)
< row
: bytes
| a varchar(12)
> exec
| CREATE VIEW b30 AS SELECT * FROM (j1 RIGHT JOIN j2 USING (k1)) RIGHT JOIN (SELECT k2, k1 FROM j5) d USING (k1, k2)
< ok 0 0
> query
| SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b30' ORDER BY ORDINAL_POSITION
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| k2
< row
: bytes
| k1
< row
: bytes
| b
< row
: bytes
| a
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b30' ORDER BY ORDINAL_POSITION
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "TEXT"
< row
: bytes
| k2 varchar(54)
< row
: bytes
| k1 varchar(52)
< row
: bytes
| b varchar(23)
< row
: bytes
| a varchar(12)
> exec
| CREATE VIEW b31 AS SELECT * FROM (j1 JOIN j2 USING (k1)) JOIN (SELECT k1 FROM j5) d USING (k1)
< ok 0 0
> query
| SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b31' ORDER BY ORDINAL_POSITION
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| k1
< row
: bytes
| a
< row
: bytes
| k2
< row
: bytes
| b
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b31' ORDER BY ORDINAL_POSITION
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "TEXT"
< row
: bytes
| k1 varchar(11)
< row
: bytes
| a varchar(12)
< row
: bytes
| k2 varchar(22)
< row
: bytes
| b varchar(23)
> exec
| CREATE VIEW b32 AS SELECT j2.* FROM j1 JOIN j2 USING (k1)
< ok 0 0
> query
| SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b32' ORDER BY ORDINAL_POSITION
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| k1
< row
: bytes
| k2
< row
: bytes
| b
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b32' ORDER BY ORDINAL_POSITION
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "TEXT"
< row
: bytes
| k1 varchar(21)
< row
: bytes
| k2 varchar(22)
< row
: bytes
| b varchar(23)
> exec
| CREATE VIEW b33 AS SELECT j1.* FROM j1 RIGHT JOIN j2 USING (k1)
< ok 0 0
> query
| SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b33' ORDER BY ORDINAL_POSITION
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| k1
< row
: bytes
| a
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b33' ORDER BY ORDINAL_POSITION
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "TEXT"
< row
: bytes
| k1 varchar(11)
< row
: bytes
| a varchar(12)
> exec
| CREATE VIEW b34 AS SELECT * FROM j1 FULL JOIN j2 USING (k1)
< ok 0 0
> query
| SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b34' ORDER BY ORDINAL_POSITION
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| k1
< row
: bytes
| a
< row
: bytes
| k2
< row
: bytes
| b
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b34' ORDER BY ORDINAL_POSITION
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "TEXT"
< row
: bytes
| k1 varchar(21)
< row
: bytes
| a varchar(12)
< row
: bytes
| k2 varchar(22)
< row
: bytes
| b varchar(23)
> exec
| CREATE VIEW b35 AS SELECT * FROM (j1 RIGHT JOIN j2 USING (k1)) FULL JOIN j3 USING (k2)
< ok 0 0
> query
| SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b35' ORDER BY ORDINAL_POSITION
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| k2
< row
: bytes
| k1
< row
: bytes
| b
< row
: bytes
| a
< row
: bytes
| k3
< row
: bytes
| c
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b35' ORDER BY ORDINAL_POSITION
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "TEXT"
< row
: bytes
| k2 varchar(31)
< row
: bytes
| k1 varchar(21)
< row
: bytes
| b varchar(23)
< row
: bytes
| a varchar(12)
< row
: bytes
| k3 varchar(32)
< row
: bytes
| c varchar(33)
> exec
| CREATE VIEW b36 AS SELECT * FROM j1 RIGHT JOIN (j2 FULL JOIN j3 USING (k2)) USING (k1)
< ok 0 0
> query
| SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b36' ORDER BY ORDINAL_POSITION
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| k1
< row
: bytes
| k2
< row
: bytes
| b
< row
: bytes
| k3
< row
: bytes
| c
< row
: bytes
| a
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b36' ORDER BY ORDINAL_POSITION
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "TEXT"
< row
: bytes
| k1 varchar(21)
< row
: bytes
| k2 varchar(31)
< row
: bytes
| b varchar(23)
< row
: bytes
| k3 varchar(32)
< row
: bytes
| c varchar(33)
< row
: bytes
| a varchar(12)
> exec
| CREATE VIEW b37 AS SELECT * FROM j3 FULL JOIN (j1 NATURAL RIGHT JOIN j2) USING (k2)
< ok 0 0
> query
| SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b37' ORDER BY ORDINAL_POSITION
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| k2
< row
: bytes
| k3
< row
: bytes
| c
< row
: bytes
| k1
< row
: bytes
| b
< row
: bytes
| a
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'b37' ORDER BY ORDINAL_POSITION
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "TEXT"
< row
: bytes
| k2 varchar(31)
< row
: bytes
| k3 varchar(32)
< row
: bytes
| c varchar(33)
< row
: bytes
| k1 varchar(21)
< row
: bytes
| b varchar(23)
< row
: bytes
| a varchar(12)
