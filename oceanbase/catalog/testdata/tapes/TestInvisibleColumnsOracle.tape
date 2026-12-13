-- pin: default oceanbase/oceanbase-ce:4.3.5.6-106000012026040916 sha256:31086a6900c21c479c2bcd942b6a28c53b17a51f4e9b9eb8eafcc596adfcd2e3 v4.3.5_CE_BP6

== TestInvisibleColumnsOracle default#1
> exec
| CREATE TABLE i1 (k VARCHAR(11), a VARCHAR(12) INVISIBLE, b VARCHAR(13))
< ok 0 0
> exec
| CREATE TABLE i2 (k VARCHAR(21) INVISIBLE, a VARCHAR(22), c VARCHAR(23))
< ok 0 0
> exec
| CREATE TABLE i3 (k VARCHAR(31) INVISIBLE, a VARCHAR(32) INVISIBLE, d VARCHAR(33))
< ok 0 0
> exec
| CREATE TABLE i4 (k VARCHAR(41), a VARCHAR(42), e VARCHAR(43))
< ok 0 0
> exec
| CREATE TABLE i5 (k VARCHAR(51), b VARCHAR(52))
< ok 0 0
> exec
| CREATE TABLE i6 (a VARCHAR(61), g VARCHAR(62))
< ok 0 0
> exec
| CREATE TABLE i7 (h VARCHAR(71))
< ok 0 0
> exec
| CREATE VIEW v1 AS SELECT * FROM i1
< ok 0 0
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'v1' ORDER BY ORDINAL_POSITION
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "TEXT"
< row
: bytes
| k varchar(11)
< row
: bytes
| b varchar(13)
> exec
| CREATE VIEW v2 AS SELECT x.*, x.a FROM i1 x
< ok 0 0
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'v2' ORDER BY ORDINAL_POSITION
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "TEXT"
< row
: bytes
| k varchar(11)
< row
: bytes
| b varchar(13)
< row
: bytes
| a varchar(12)
> exec
| CREATE VIEW v3 AS SELECT * FROM i1 JOIN i2 ON i1.k = i2.k
< ok 0 0
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'v3' ORDER BY ORDINAL_POSITION
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "TEXT"
< row
: bytes
| k varchar(11)
< row
: bytes
| b varchar(13)
< row
: bytes
| a varchar(22)
< row
: bytes
| c varchar(23)
> exec
| CREATE VIEW v4 AS SELECT * FROM i1 JOIN i2 USING (k)
< ok 0 0
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'v4' ORDER BY ORDINAL_POSITION
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "TEXT"
< row
: bytes
| k varchar(11)
< row
: bytes
| b varchar(13)
< row
: bytes
| a varchar(22)
< row
: bytes
| c varchar(23)
> exec
| CREATE VIEW v5 AS SELECT i2.* FROM i1 JOIN i2 USING (k)
< ok 0 0
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'v5' ORDER BY ORDINAL_POSITION
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "TEXT"
< row
: bytes
| a varchar(22)
< row
: bytes
| c varchar(23)
> exec
| CREATE VIEW v6 AS SELECT * FROM i2 JOIN i1 USING (k)
< error
| 1054 42S22 Unknown column
> exec
| CREATE VIEW v7 AS SELECT * FROM i2 JOIN i3 USING (k)
< error
| 1054 42S22 Unknown column
> exec
| CREATE VIEW v8 AS SELECT * FROM i2 JOIN i3 USING (k, a)
< ok 0 0
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'v8' ORDER BY ORDINAL_POSITION
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "TEXT"
< row
: bytes
| a varchar(22)
< row
: bytes
| c varchar(23)
< row
: bytes
| d varchar(33)
> exec
| CREATE VIEW v9 AS SELECT * FROM i1 RIGHT JOIN i2 USING (k)
< error
| 1054 42S22 Unknown column
> exec
| CREATE VIEW v10 AS SELECT * FROM i1 NATURAL JOIN i2
< ok 0 0
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'v10' ORDER BY ORDINAL_POSITION
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "TEXT"
< row
: bytes
| k varchar(11)
< row
: bytes
| b varchar(13)
< row
: bytes
| c varchar(23)
> exec
| CREATE VIEW v11 AS SELECT * FROM i1 NATURAL JOIN i4
< ok 0 0
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'v11' ORDER BY ORDINAL_POSITION
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "TEXT"
< row
: bytes
| k varchar(11)
< row
: bytes
| b varchar(13)
< row
: bytes
| e varchar(43)
> exec
| CREATE VIEW v12 AS SELECT * FROM i1 NATURAL RIGHT JOIN i4
< ok 0 0
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'v12' ORDER BY ORDINAL_POSITION
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "TEXT"
< row
: bytes
| k varchar(41)
< row
: bytes
| a varchar(42)
< row
: bytes
| e varchar(43)
< row
: bytes
| b varchar(13)
> exec
| CREATE VIEW v13 AS SELECT * FROM i3 NATURAL JOIN i4
< error
| 1054 42S22 Unknown column
> exec
| CREATE VIEW v14 AS SELECT * FROM (i2 JOIN i3 USING (k)) JOIN i7 ON i7.h = i2.c
< error
| 1054 42S22 Unknown column
> exec
| CREATE VIEW v15 AS SELECT * FROM (SELECT * FROM i2 JOIN i3 USING (k)) d
< error
| 1054 42S22 Unknown column
> exec
| CREATE VIEW v16 AS SELECT * FROM (SELECT a, b FROM i1) d JOIN i3 USING (a)
< ok 0 0
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'v16' ORDER BY ORDINAL_POSITION
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "TEXT"
< row
: bytes
| a varchar(12)
< row
: bytes
| b varchar(13)
< row
: bytes
| d varchar(33)
> exec
| CREATE VIEW v17 AS SELECT * FROM v2
< ok 0 0
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'v17' ORDER BY ORDINAL_POSITION
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "TEXT"
< row
: bytes
| k varchar(11)
< row
: bytes
| b varchar(13)
< row
: bytes
| a varchar(12)
> exec
| CREATE VIEW v18 AS SELECT * FROM i1 FULL JOIN i2 USING (k)
< ok 0 0
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'v18' ORDER BY ORDINAL_POSITION
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "TEXT"
< row
: bytes
| k varchar(21)
< row
: bytes
| b varchar(13)
< row
: bytes
| a varchar(22)
< row
: bytes
| c varchar(23)
