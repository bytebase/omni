-- pin: default mariadb:11.8.8 sha256:24e76fcec8c003a0362d0dd53f4806e7e79458d7fdeaf47437760e19496f5a9c mariadb-11.8.8

== TestViewNamesAndJoinColumnsOracle default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR"
< row
: bytes
| omni_testviewnamesandjoincolumnsoracle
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
| SHOW CREATE VIEW a01
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| a01
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `a01` AS select (with c as (select 1 AS `x`)select `c`.`x` from `c` union select 2) AS `(WITH c AS (SELECT 1 AS x) SELECT x FROM c UNION SELECT 2)` from `n1`
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| a01
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| (WITH c AS (SELECT 1 AS x) SELECT x FROM c UNION SELECT 2)
: bytes
| int(11)
> exec
| CREATE VIEW a02 AS select (with c as (select 1 as x) select x from   c union select 2) from n1
< ok 0 0
> query
| SHOW CREATE VIEW a02
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| a02
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `a02` AS select (with c as (select 1 AS `x`)select `c`.`x` from `c` union select 2) AS `(with c as (select 1 as x) select x from   c union select 2)` from `n1`
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| a02
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| (with c as (select 1 as x) select x from   c union select 2)
: bytes
| int(11)
> exec
| CREATE VIEW a03 AS SELECT (SELECT 1 UNION SELECT 2) FROM n1
< ok 0 0
> query
| SHOW CREATE VIEW a03
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| a03
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `a03` AS select (select 1 union select 2) AS `(SELECT 1 UNION SELECT 2)` from `n1`
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| a03
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| (SELECT 1 UNION SELECT 2)
: bytes
| int(11)
> exec
| CREATE VIEW a04 AS SELECT (SELECT a FROM n1 GROUP BY a HAVING a > 0 ORDER BY a LIMIT 1), (SELECT DISTINCT a FROM n1 LIMIT 1) FROM n1
< ok 0 0
> query
| SHOW CREATE VIEW a04
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| a04
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `a04` AS select (select `n1`.`a` from `n1` group by `n1`.`a` having `n1`.`a` > 0 order by `n1`.`a` limit 1) AS `(SELECT a FROM n1 GROUP BY a HAVING a > 0 ORDER BY a LIMIT 1)`,(select distinct `n1`.`a` from `n1` limit 1) AS `(SELECT DISTINCT a FROM n1 LIMIT 1)` from `n1`
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| a04
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| (SELECT a FROM n1 GROUP BY a HAVING a > 0 ORDER BY a LIMIT 1)
: bytes
| int(11)
< row
: bytes
| (SELECT DISTINCT a FROM n1 LIMIT 1)
: bytes
| int(11)
> exec
| CREATE VIEW a05 AS SELECT a+1, a  +  1, count(*), cast(a as char) FROM n1 GROUP BY a
< ok 0 0
> query
| SHOW CREATE VIEW a05
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| a05
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `a05` AS select `n1`.`a` + 1 AS `a+1`,`n1`.`a` + 1 AS `a  +  1`,count(0) AS `count(*)`,cast(`n1`.`a` as char charset utf8mb4) AS `cast(a as char)` from `n1` group by `n1`.`a`
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| a05
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| a+1
: bytes
| bigint(12)
< row
: bytes
| a  +  1
: bytes
| bigint(12)
< row
: bytes
| count(*)
: bytes
| bigint(21)
< row
: bytes
| cast(a as char)
: bytes
| varchar(11)
> exec
| CREATE VIEW a06 AS SELECT (a), ((b)), (1), 0004, - 2, x'41', B'10', true, date '2020-01-01', ('e'), (null) FROM n1
< ok 0 0
> query
| SHOW CREATE VIEW a06
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| a06
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `a06` AS select `n1`.`a` AS `a`,`n1`.`b` AS `b`,1 AS `1`,4 AS `0004`,-2 AS `- 2`,X'41' AS `x'41'`,0x02 AS `B'10'`,1 AS `TRUE`,DATE'2020-01-01' AS `date '2020-01-01'`,'e' AS `e`,NULL AS `NULL` from `n1`
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| a06
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| a
: bytes
| int(11)
< row
: bytes
| b
: bytes
| int(11)
< row
: bytes
| 1
: bytes
| int(1)
< row
: bytes
| 0004
: bytes
| int(1)
< row
: bytes
| - 2
: bytes
| int(2)
< row
: bytes
| x'41'
: bytes
| varbinary(1)
< row
: bytes
| B'10'
: bytes
| varbinary(1)
< row
: bytes
| TRUE
: bytes
| int(1)
< row
: bytes
| date '2020-01-01'
: bytes
| date
< row
: bytes
| e
: bytes
| varchar(1)
< row
: bytes
| NULL
: bytes
| binary(0)
> exec
| CREATE VIEW a07 AS SELECT a /* c */ + 1, a/*!50100 +2*/ FROM n1
< ok 0 0
> query
| SHOW CREATE VIEW a07
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| a07
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `a07` AS select `n1`.`a` + 1 AS `a /* c */ + 1`,`n1`.`a` + 2 AS `a +2` from `n1`
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| a07
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| a /* c */ + 1
: bytes
| bigint(12)
< row
: bytes
| a +2
: bytes
| bigint(12)
> exec
| CREATE VIEW a08 AS SELECT concat('éééééééééééééééééééééééééééééééééééééééééééééééééé') FROM n1
< ok 0 0
> query
| SHOW CREATE VIEW a08
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| a08
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `a08` AS select concat('éééééééééééééééééééééééééééééééééééééééééééééééééé') AS `concat('éééééééééééééééééééééééééééééééééééééééééééééééééé')` from `n1`
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| a08
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| concat('éééééééééééééééééééééééééééééééééééééééééééééééééé')
: bytes
| varchar(50)
> exec
| CREATE VIEW a09 AS SELECT concat('eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee') FROM n1
< ok 0 0
> query
| SHOW CREATE VIEW a09
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| a09
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `a09` AS select concat('eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee') AS `Name_exp_1` from `n1`
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| a09
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| Name_exp_1
: bytes
| varchar(55)
> exec
| CREATE VIEW a10 AS SELECT * FROM (SELECT a+1, b FROM n1) d
< ok 0 0
> query
| SHOW CREATE VIEW a10
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| a10
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `a10` AS select `d`.`a+1` AS `a+1`,`d`.`b` AS `b` from (select `n1`.`a` + 1 AS `a+1`,`n1`.`b` AS `b` from `n1`) `d`
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| a10
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| a+1
: bytes
| bigint(12)
< row
: bytes
| b
: bytes
| int(11)
> exec
| CREATE VIEW a11 AS SELECT (select   1), (SELECT a FROM n1 LIMIT 1) + 0 FROM n1
< ok 0 0
> query
| SHOW CREATE VIEW a11
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| a11
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `a11` AS select (select 1) AS `(select   1)`,(select `n1`.`a` from `n1` limit 1) + 0 AS `(SELECT a FROM n1 LIMIT 1) + 0` from `n1`
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| a11
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| (select   1)
: bytes
| int(2)
< row
: bytes
| (SELECT a FROM n1 LIMIT 1) + 0
: bytes
| bigint(12)
> exec
| CREATE VIEW a12 AS SELECT a IN (SELECT a FROM n1), a in (1,2) FROM n1
< ok 0 0
> query
| SHOW CREATE VIEW a12
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| a12
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `a12` AS select `n1`.`a` in (select `n1`.`a` from `n1`) AS `a IN (SELECT a FROM n1)`,`n1`.`a` in (1,2) AS `a in (1,2)` from `n1`
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| a12
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| a IN (SELECT a FROM n1)
: bytes
| int(1)
< row
: bytes
| a in (1,2)
: bytes
| int(1)
> exec
| CREATE VIEW a13 AS SELECT a + 1 AS `x + y`, count(*) AS `count(z)` FROM n1
< ok 0 0
> query
| SHOW CREATE VIEW a13
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| a13
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `a13` AS select `n1`.`a` + 1 AS `x + y`,count(0) AS `count(z)` from `n1`
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| a13
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| x + y
: bytes
| bigint(12)
< row
: bytes
| count(z)
: bytes
| bigint(21)
> exec
| CREATE VIEW a14 AS SELECT EXISTS (SELECT 1 UNION SELECT 2), a IN (SELECT 1 UNION SELECT 2) FROM n1
< ok 0 0
> query
| SHOW CREATE VIEW a14
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| a14
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `a14` AS select exists(select 1 union select 2 limit 1) AS `EXISTS (SELECT 1 UNION SELECT 2)`,`n1`.`a` in (select 1 union select 2) AS `a IN (SELECT 1 UNION SELECT 2)` from `n1`
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| a14
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| EXISTS (SELECT 1 UNION SELECT 2)
: bytes
| int(1)
< row
: bytes
| a IN (SELECT 1 UNION SELECT 2)
: bytes
| int(1)
> exec
| CREATE VIEW a15 AS SELECT * FROM (SELECT `a`+1 FROM n1) d
< ok 0 0
> query
| SHOW CREATE VIEW a15
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| a15
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `a15` AS select `d`.```a``+1` AS ```a``+1` from (select `n1`.`a` + 1 AS ```a``+1` from `n1`) `d`
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| a15
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| `a`+1
: bytes
| bigint(12)
> exec
| CREATE VIEW a16 AS SELECT * FROM (SELECT a AS `x``y` FROM n1) d
< ok 0 0
> query
| SHOW CREATE VIEW a16
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| a16
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `a16` AS select `d`.`x``y` AS `x``y` from (select `n1`.`a` AS `x``y` from `n1`) `d`
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| a16
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| x`y
: bytes
| int(11)
> exec
| CREATE VIEW a17 AS SELECT a /*! + 1 /*! + 2 */ */*c*/3 FROM n1
< ok 0 0
> query
| SHOW CREATE VIEW a17
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| a17
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `a17` AS select `n1`.`a` + 1 + 2 * 3 AS `a  + 1  + 2  */*c*/3` from `n1`
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| a17
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| a  + 1  + 2  */*c*/3
: bytes
| bigint(13)
> exec
| CREATE VIEW b01 AS SELECT * FROM (j1 JOIN j2 USING (k1)) JOIN j3 USING (k2)
< ok 0 0
> query
| SHOW CREATE VIEW b01
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| b01
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `b01` AS select `j2`.`k2` AS `k2`,`j1`.`k1` AS `k1`,`j1`.`a` AS `a`,`j2`.`b` AS `b`,`j3`.`k3` AS `k3`,`j3`.`c` AS `c` from ((`j1` join `j2` on(`j1`.`k1` = `j2`.`k1`)) join `j3` on(`j2`.`k2` = `j3`.`k2`))
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| b01
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| k2
: bytes
| varchar(22)
< row
: bytes
| k1
: bytes
| varchar(11)
< row
: bytes
| a
: bytes
| varchar(12)
< row
: bytes
| b
: bytes
| varchar(23)
< row
: bytes
| k3
: bytes
| varchar(32)
< row
: bytes
| c
: bytes
| varchar(33)
> exec
| CREATE VIEW b02 AS SELECT * FROM j3 JOIN (j1 JOIN j2 USING (k1)) USING (k2)
< ok 0 0
> query
| SHOW CREATE VIEW b02
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| b02
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `b02` AS select `j3`.`k2` AS `k2`,`j3`.`k3` AS `k3`,`j3`.`c` AS `c`,`j1`.`k1` AS `k1`,`j1`.`a` AS `a`,`j2`.`b` AS `b` from (`j3` join (`j1` join `j2` on(`j1`.`k1` = `j2`.`k1`)) on(`j3`.`k2` = `j2`.`k2`))
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| b02
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| k2
: bytes
| varchar(31)
< row
: bytes
| k3
: bytes
| varchar(32)
< row
: bytes
| c
: bytes
| varchar(33)
< row
: bytes
| k1
: bytes
| varchar(11)
< row
: bytes
| a
: bytes
| varchar(12)
< row
: bytes
| b
: bytes
| varchar(23)
> exec
| CREATE VIEW b03 AS SELECT j1.a, k2, c FROM (j1 JOIN j2 ON j1.k1 = j2.k1) JOIN j3 USING (k2)
< ok 0 0
> query
| SHOW CREATE VIEW b03
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| b03
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `b03` AS select `j1`.`a` AS `a`,`j2`.`k2` AS `k2`,`j3`.`c` AS `c` from ((`j1` join `j2` on(`j1`.`k1` = `j2`.`k1`)) join `j3` on(`j2`.`k2` = `j3`.`k2`))
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| b03
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| a
: bytes
| varchar(12)
< row
: bytes
| k2
: bytes
| varchar(22)
< row
: bytes
| c
: bytes
| varchar(33)
> exec
| CREATE VIEW b04 AS SELECT * FROM (j1 NATURAL JOIN j2) NATURAL JOIN j3
< ok 0 0
> query
| SHOW CREATE VIEW b04
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| b04
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `b04` AS select `j2`.`k2` AS `k2`,`j1`.`k1` AS `k1`,`j1`.`a` AS `a`,`j2`.`b` AS `b`,`j3`.`k3` AS `k3`,`j3`.`c` AS `c` from ((`j1` join `j2` on(`j1`.`k1` = `j2`.`k1`)) join `j3` on(`j2`.`k2` = `j3`.`k2`))
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| b04
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| k2
: bytes
| varchar(22)
< row
: bytes
| k1
: bytes
| varchar(11)
< row
: bytes
| a
: bytes
| varchar(12)
< row
: bytes
| b
: bytes
| varchar(23)
< row
: bytes
| k3
: bytes
| varchar(32)
< row
: bytes
| c
: bytes
| varchar(33)
> exec
| CREATE VIEW b05 AS SELECT * FROM j3 NATURAL JOIN (j1 NATURAL JOIN j2)
< ok 0 0
> query
| SHOW CREATE VIEW b05
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| b05
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `b05` AS select `j3`.`k2` AS `k2`,`j3`.`k3` AS `k3`,`j3`.`c` AS `c`,`j1`.`k1` AS `k1`,`j1`.`a` AS `a`,`j2`.`b` AS `b` from (`j3` join (`j1` join `j2` on(`j1`.`k1` = `j2`.`k1`)) on(`j3`.`k2` = `j2`.`k2`))
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| b05
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| k2
: bytes
| varchar(31)
< row
: bytes
| k3
: bytes
| varchar(32)
< row
: bytes
| c
: bytes
| varchar(33)
< row
: bytes
| k1
: bytes
| varchar(11)
< row
: bytes
| a
: bytes
| varchar(12)
< row
: bytes
| b
: bytes
| varchar(23)
> exec
| CREATE VIEW b06 AS SELECT * FROM j1 RIGHT JOIN j2 USING (k1)
< ok 0 0
> query
| SHOW CREATE VIEW b06
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| b06
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `b06` AS select `j2`.`k1` AS `k1`,`j2`.`k2` AS `k2`,`j2`.`b` AS `b`,`j1`.`a` AS `a` from (`j2` left join `j1` on(`j1`.`k1` = `j2`.`k1`))
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| b06
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| k1
: bytes
| varchar(21)
< row
: bytes
| k2
: bytes
| varchar(22)
< row
: bytes
| b
: bytes
| varchar(23)
< row
: bytes
| a
: bytes
| varchar(12)
> exec
| CREATE VIEW b07 AS SELECT k1 FROM j1 RIGHT JOIN j2 USING (k1)
< ok 0 0
> query
| SHOW CREATE VIEW b07
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| b07
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `b07` AS select `j2`.`k1` AS `k1` from (`j2` left join `j1` on(`j1`.`k1` = `j2`.`k1`))
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| b07
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| k1
: bytes
| varchar(21)
> exec
| CREATE VIEW b08 AS SELECT * FROM (j1 RIGHT JOIN j2 USING (k1)) JOIN j3 USING (k2)
< ok 0 0
> query
| SHOW CREATE VIEW b08
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| b08
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `b08` AS select `j2`.`k2` AS `k2`,`j2`.`k1` AS `k1`,`j2`.`b` AS `b`,`j1`.`a` AS `a`,`j3`.`k3` AS `k3`,`j3`.`c` AS `c` from ((`j2` left join `j1` on(`j1`.`k1` = `j2`.`k1`)) join `j3` on(`j2`.`k2` = `j3`.`k2`))
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| b08
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| k2
: bytes
| varchar(22)
< row
: bytes
| k1
: bytes
| varchar(21)
< row
: bytes
| b
: bytes
| varchar(23)
< row
: bytes
| a
: bytes
| varchar(12)
< row
: bytes
| k3
: bytes
| varchar(32)
< row
: bytes
| c
: bytes
| varchar(33)
> exec
| CREATE VIEW b09 AS SELECT * FROM (j1 JOIN j2 USING (k1)) RIGHT JOIN j3 USING (k2)
< ok 0 0
> query
| SHOW CREATE VIEW b09
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| b09
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `b09` AS select `j3`.`k2` AS `k2`,`j3`.`k3` AS `k3`,`j3`.`c` AS `c`,`j1`.`k1` AS `k1`,`j1`.`a` AS `a`,`j2`.`b` AS `b` from (`j3` left join (`j1` join `j2` on(`j1`.`k1` = `j2`.`k1`)) on(`j2`.`k2` = `j3`.`k2`))
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| b09
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| k2
: bytes
| varchar(31)
< row
: bytes
| k3
: bytes
| varchar(32)
< row
: bytes
| c
: bytes
| varchar(33)
< row
: bytes
| k1
: bytes
| varchar(11)
< row
: bytes
| a
: bytes
| varchar(12)
< row
: bytes
| b
: bytes
| varchar(23)
> exec
| CREATE VIEW b10 AS SELECT * FROM j1 NATURAL RIGHT JOIN j2
< ok 0 0
> query
| SHOW CREATE VIEW b10
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| b10
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `b10` AS select `j2`.`k1` AS `k1`,`j2`.`k2` AS `k2`,`j2`.`b` AS `b`,`j1`.`a` AS `a` from (`j2` left join `j1` on(`j1`.`k1` = `j2`.`k1`))
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| b10
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| k1
: bytes
| varchar(21)
< row
: bytes
| k2
: bytes
| varchar(22)
< row
: bytes
| b
: bytes
| varchar(23)
< row
: bytes
| a
: bytes
| varchar(12)
> exec
| CREATE VIEW b11 AS SELECT * FROM ((j1 JOIN j2 USING (k1)) JOIN j3 USING (k2)) JOIN j4 USING (k3)
< ok 0 0
> query
| SHOW CREATE VIEW b11
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| b11
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `b11` AS select `j3`.`k3` AS `k3`,`j2`.`k2` AS `k2`,`j1`.`k1` AS `k1`,`j1`.`a` AS `a`,`j2`.`b` AS `b`,`j3`.`c` AS `c`,`j4`.`d` AS `d` from (((`j1` join `j2` on(`j1`.`k1` = `j2`.`k1`)) join `j3` on(`j2`.`k2` = `j3`.`k2`)) join `j4` on(`j3`.`k3` = `j4`.`k3`))
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| b11
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| k3
: bytes
| varchar(32)
< row
: bytes
| k2
: bytes
| varchar(22)
< row
: bytes
| k1
: bytes
| varchar(11)
< row
: bytes
| a
: bytes
| varchar(12)
< row
: bytes
| b
: bytes
| varchar(23)
< row
: bytes
| c
: bytes
| varchar(33)
< row
: bytes
| d
: bytes
| varchar(42)
> exec
| CREATE VIEW b12 AS SELECT * FROM (SELECT k1, a FROM j1) d JOIN j2 USING (k1)
< ok 0 0
> query
| SHOW CREATE VIEW b12
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| b12
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `b12` AS select `d`.`k1` AS `k1`,`d`.`a` AS `a`,`j2`.`k2` AS `k2`,`j2`.`b` AS `b` from ((select `j1`.`k1` AS `k1`,`j1`.`a` AS `a` from `j1`) `d` join `j2` on(`d`.`k1` = `j2`.`k1`))
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| b12
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| k1
: bytes
| varchar(11)
< row
: bytes
| a
: bytes
| varchar(12)
< row
: bytes
| k2
: bytes
| varchar(22)
< row
: bytes
| b
: bytes
| varchar(23)
> exec
| CREATE VIEW b13 AS SELECT * FROM j2 JOIN (SELECT k2, c FROM j3) d USING (k2)
< ok 0 0
> query
| SHOW CREATE VIEW b13
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| b13
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `b13` AS select `j2`.`k2` AS `k2`,`j2`.`k1` AS `k1`,`j2`.`b` AS `b`,`d`.`c` AS `c` from (`j2` join (select `j3`.`k2` AS `k2`,`j3`.`c` AS `c` from `j3`) `d` on(`j2`.`k2` = `d`.`k2`))
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| b13
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| k2
: bytes
| varchar(22)
< row
: bytes
| k1
: bytes
| varchar(21)
< row
: bytes
| b
: bytes
| varchar(23)
< row
: bytes
| c
: bytes
| varchar(33)
> exec
| CREATE VIEW b14 AS SELECT * FROM (SELECT k1, a FROM j1) d NATURAL JOIN j2
< ok 0 0
> query
| SHOW CREATE VIEW b14
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| b14
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `b14` AS select `d`.`k1` AS `k1`,`d`.`a` AS `a`,`j2`.`k2` AS `k2`,`j2`.`b` AS `b` from ((select `j1`.`k1` AS `k1`,`j1`.`a` AS `a` from `j1`) `d` join `j2` on(`d`.`k1` = `j2`.`k1`))
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| b14
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| k1
: bytes
| varchar(11)
< row
: bytes
| a
: bytes
| varchar(12)
< row
: bytes
| k2
: bytes
| varchar(22)
< row
: bytes
| b
: bytes
| varchar(23)
> exec
| CREATE VIEW b15 AS SELECT * FROM j5 JOIN (SELECT k1, k2 FROM j2) d USING (k2, k1)
< ok 0 0
> query
| SHOW CREATE VIEW b15
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| b15
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `b15` AS select `j5`.`k1` AS `k1`,`j5`.`k2` AS `k2`,`j5`.`a` AS `a`,`j5`.`b` AS `b` from (`j5` join (select `j2`.`k1` AS `k1`,`j2`.`k2` AS `k2` from `j2`) `d` on(`j5`.`k1` = `d`.`k1` and `j5`.`k2` = `d`.`k2`))
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| b15
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| k1
: bytes
| varchar(52)
< row
: bytes
| k2
: bytes
| varchar(54)
< row
: bytes
| a
: bytes
| varchar(51)
< row
: bytes
| b
: bytes
| varchar(53)
> exec
| CREATE VIEW b16 AS SELECT * FROM j1 RIGHT JOIN j2 USING (k1) WHERE k1 > 0 ORDER BY k1
< ok 0 0
> query
| SHOW CREATE VIEW b16
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| b16
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `b16` AS select `j2`.`k1` AS `k1`,`j2`.`k2` AS `k2`,`j2`.`b` AS `b`,`j1`.`a` AS `a` from (`j2` left join `j1` on(`j1`.`k1` = `j2`.`k1`)) where `j2`.`k1` > 0 order by `j2`.`k1`
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| b16
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| k1
: bytes
| varchar(21)
< row
: bytes
| k2
: bytes
| varchar(22)
< row
: bytes
| b
: bytes
| varchar(23)
< row
: bytes
| a
: bytes
| varchar(12)
> exec
| CREATE VIEW b17 AS SELECT * FROM u JOIN ((q RIGHT JOIN p ON 1=1) JOIN s ON 1=1) USING (k)
< ok 0 0
> query
| SHOW CREATE VIEW b17
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| b17
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `b17` AS select `u`.`k` AS `k`,`u`.`u1` AS `u1`,`q`.`q1` AS `q1`,`q`.`q2` AS `q2`,`p`.`p1` AS `p1`,`s`.`s1` AS `s1`,`s`.`s2` AS `s2` from (`u` join ((`p` left join `q` on(1 = 1)) join `s` on(1 = 1)) on(`u`.`k` = `p`.`k`))
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| b17
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| k
: bytes
| varchar(101)
< row
: bytes
| u1
: bytes
| varchar(102)
< row
: bytes
| q1
: bytes
| varchar(71)
< row
: bytes
| q2
: bytes
| varchar(72)
< row
: bytes
| p1
: bytes
| varchar(62)
< row
: bytes
| s1
: bytes
| varchar(91)
< row
: bytes
| s2
: bytes
| varchar(92)
> exec
| CREATE VIEW b18 AS SELECT * FROM (p JOIN r USING (k)) RIGHT JOIN q ON 1=1
< ok 0 0
> query
| SHOW CREATE VIEW b18
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| b18
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `b18` AS select `p`.`k` AS `k`,`p`.`p1` AS `p1`,`r`.`r1` AS `r1`,`q`.`q1` AS `q1`,`q`.`q2` AS `q2` from (`q` left join (`p` join `r` on(`p`.`k` = `r`.`k`)) on(1 = 1))
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| b18
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| k
: bytes
| varchar(61)
< row
: bytes
| p1
: bytes
| varchar(62)
< row
: bytes
| r1
: bytes
| varchar(81)
< row
: bytes
| q1
: bytes
| varchar(71)
< row
: bytes
| q2
: bytes
| varchar(72)
> exec
| CREATE VIEW b19 AS SELECT * FROM j1 JOIN j2 USING (K1)
< ok 0 0
> query
| SHOW CREATE VIEW b19
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| b19
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `b19` AS select `j1`.`k1` AS `k1`,`j1`.`a` AS `a`,`j2`.`k2` AS `k2`,`j2`.`b` AS `b` from (`j1` join `j2` on(`j1`.`k1` = `j2`.`k1`))
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| b19
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| k1
: bytes
| varchar(11)
< row
: bytes
| a
: bytes
| varchar(12)
< row
: bytes
| k2
: bytes
| varchar(22)
< row
: bytes
| b
: bytes
| varchar(23)
> exec
| CREATE VIEW b20 AS SELECT * FROM j4, j1 JOIN j2 USING (k1)
< ok 0 0
> query
| SHOW CREATE VIEW b20
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| b20
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `b20` AS select `j4`.`k3` AS `k3`,`j4`.`d` AS `d`,`j1`.`k1` AS `k1`,`j1`.`a` AS `a`,`j2`.`k2` AS `k2`,`j2`.`b` AS `b` from (`j4` join (`j1` join `j2` on(`j1`.`k1` = `j2`.`k1`)))
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| b20
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| k3
: bytes
| varchar(41)
< row
: bytes
| d
: bytes
| varchar(42)
< row
: bytes
| k1
: bytes
| varchar(11)
< row
: bytes
| a
: bytes
| varchar(12)
< row
: bytes
| k2
: bytes
| varchar(22)
< row
: bytes
| b
: bytes
| varchar(23)
> exec
| CREATE VIEW b21 AS SELECT * FROM j4 JOIN j1 ON j4.d = j1.a JOIN j2 USING (k1)
< ok 0 0
> query
| SHOW CREATE VIEW b21
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| b21
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `b21` AS select `j1`.`k1` AS `k1`,`j4`.`k3` AS `k3`,`j4`.`d` AS `d`,`j1`.`a` AS `a`,`j2`.`k2` AS `k2`,`j2`.`b` AS `b` from ((`j4` join `j1` on(`j4`.`d` = `j1`.`a`)) join `j2` on(`j1`.`k1` = `j2`.`k1`))
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| b21
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| k1
: bytes
| varchar(11)
< row
: bytes
| k3
: bytes
| varchar(41)
< row
: bytes
| d
: bytes
| varchar(42)
< row
: bytes
| a
: bytes
| varchar(12)
< row
: bytes
| k2
: bytes
| varchar(22)
< row
: bytes
| b
: bytes
| varchar(23)
> exec
| CREATE VIEW b22 AS SELECT * FROM u JOIN (q RIGHT JOIN (s RIGHT JOIN p ON 1=1) ON 1=1) USING (k)
< ok 0 0
> query
| SHOW CREATE VIEW b22
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| b22
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `b22` AS select `u`.`k` AS `k`,`u`.`u1` AS `u1`,`q`.`q1` AS `q1`,`q`.`q2` AS `q2`,`s`.`s1` AS `s1`,`s`.`s2` AS `s2`,`p`.`p1` AS `p1` from (`u` join ((`p` left join `s` on(1 = 1)) left join `q` on(1 = 1)) on(`u`.`k` = `p`.`k`))
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| b22
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| k
: bytes
| varchar(101)
< row
: bytes
| u1
: bytes
| varchar(102)
< row
: bytes
| q1
: bytes
| varchar(71)
< row
: bytes
| q2
: bytes
| varchar(72)
< row
: bytes
| s1
: bytes
| varchar(91)
< row
: bytes
| s2
: bytes
| varchar(92)
< row
: bytes
| p1
: bytes
| varchar(62)
> exec
| CREATE VIEW b23 AS SELECT * FROM p NATURAL RIGHT JOIN q
< ok 0 0
> query
| SHOW CREATE VIEW b23
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| b23
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `b23` AS select `q`.`q1` AS `q1`,`q`.`q2` AS `q2`,`p`.`k` AS `k`,`p`.`p1` AS `p1` from (`q` left join `p` on(1))
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| b23
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| q1
: bytes
| varchar(71)
< row
: bytes
| q2
: bytes
| varchar(72)
< row
: bytes
| k
: bytes
| varchar(61)
< row
: bytes
| p1
: bytes
| varchar(62)
> exec
| CREATE VIEW b24 AS SELECT * FROM u NATURAL JOIN (p NATURAL RIGHT JOIN q)
< ok 0 0
> query
| SHOW CREATE VIEW b24
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| b24
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `b24` AS select `u`.`k` AS `k`,`u`.`u1` AS `u1`,`q`.`q1` AS `q1`,`q`.`q2` AS `q2`,`p`.`p1` AS `p1` from (`u` join (`q` left join `p` on(1)) on(`u`.`k` = `p`.`k`))
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| b24
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| k
: bytes
| varchar(101)
< row
: bytes
| u1
: bytes
| varchar(102)
< row
: bytes
| q1
: bytes
| varchar(71)
< row
: bytes
| q2
: bytes
| varchar(72)
< row
: bytes
| p1
: bytes
| varchar(62)
> exec
| CREATE VIEW b25 AS SELECT * FROM (q NATURAL LEFT JOIN p) NATURAL JOIN u
< ok 0 0
> query
| SHOW CREATE VIEW b25
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| b25
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `b25` AS select `p`.`k` AS `k`,`q`.`q1` AS `q1`,`q`.`q2` AS `q2`,`p`.`p1` AS `p1`,`u`.`u1` AS `u1` from ((`q` left join `p` on(1)) join `u` on(`p`.`k` = `u`.`k`))
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| b25
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| k
: bytes
| varchar(61)
< row
: bytes
| q1
: bytes
| varchar(71)
< row
: bytes
| q2
: bytes
| varchar(72)
< row
: bytes
| p1
: bytes
| varchar(62)
< row
: bytes
| u1
: bytes
| varchar(102)
> exec
| CREATE VIEW b26 AS SELECT * FROM r JOIN p USING (k)
< ok 0 0
> query
| SHOW CREATE VIEW b26
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| b26
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `b26` AS select `r`.`k` AS `k`,`r`.`r1` AS `r1`,`p`.`p1` AS `p1` from (`r` join `p` on(`r`.`k` = `p`.`k`))
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| b26
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| k
: bytes
| varchar(82)
< row
: bytes
| r1
: bytes
| varchar(81)
< row
: bytes
| p1
: bytes
| varchar(62)
> exec
| CREATE VIEW b27 AS SELECT * FROM j2 RIGHT JOIN (SELECT a, k1, k2 FROM j5) d USING (k2, k1)
< ok 0 0
> query
| SHOW CREATE VIEW b27
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| b27
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `b27` AS select `d`.`k1` AS `k1`,`d`.`k2` AS `k2`,`d`.`a` AS `a`,`j2`.`b` AS `b` from ((select `j5`.`a` AS `a`,`j5`.`k1` AS `k1`,`j5`.`k2` AS `k2` from `j5`) `d` left join `j2` on(`j2`.`k1` = `d`.`k1` and `j2`.`k2` = `d`.`k2`))
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| b27
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| k1
: bytes
| varchar(52)
< row
: bytes
| k2
: bytes
| varchar(54)
< row
: bytes
| a
: bytes
| varchar(51)
< row
: bytes
| b
: bytes
| varchar(23)
> exec
| CREATE VIEW b28 AS SELECT * FROM (SELECT * FROM j1 RIGHT JOIN j2 USING (k1)) d
< ok 0 0
> query
| SHOW CREATE VIEW b28
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| b28
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `b28` AS select `d`.`k1` AS `k1`,`d`.`k2` AS `k2`,`d`.`b` AS `b`,`d`.`a` AS `a` from (select `j2`.`k1` AS `k1`,`j2`.`k2` AS `k2`,`j2`.`b` AS `b`,`j1`.`a` AS `a` from (`j2` left join `j1` on(`j1`.`k1` = `j2`.`k1`))) `d`
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| b28
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| k1
: bytes
| varchar(21)
< row
: bytes
| k2
: bytes
| varchar(22)
< row
: bytes
| b
: bytes
| varchar(23)
< row
: bytes
| a
: bytes
| varchar(12)
> exec
| CREATE VIEW b29 AS SELECT * FROM j1 RIGHT JOIN (j2 RIGHT JOIN j3 USING (k2)) USING (k1)
< ok 0 0
> query
| SHOW CREATE VIEW b29
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| b29
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `b29` AS select `j2`.`k1` AS `k1`,`j3`.`k2` AS `k2`,`j3`.`k3` AS `k3`,`j3`.`c` AS `c`,`j2`.`b` AS `b`,`j1`.`a` AS `a` from ((`j3` left join `j2` on(`j2`.`k2` = `j3`.`k2`)) left join `j1` on(`j1`.`k1` = `j2`.`k1`))
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| b29
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| k1
: bytes
| varchar(21)
< row
: bytes
| k2
: bytes
| varchar(31)
< row
: bytes
| k3
: bytes
| varchar(32)
< row
: bytes
| c
: bytes
| varchar(33)
< row
: bytes
| b
: bytes
| varchar(23)
< row
: bytes
| a
: bytes
| varchar(12)
> exec
| CREATE VIEW b30 AS SELECT * FROM (j1 RIGHT JOIN j2 USING (k1)) RIGHT JOIN (SELECT k2, k1 FROM j5) d USING (k1, k2)
< ok 0 0
> query
| SHOW CREATE VIEW b30
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| b30
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `b30` AS select `d`.`k2` AS `k2`,`d`.`k1` AS `k1`,`j2`.`b` AS `b`,`j1`.`a` AS `a` from ((select `j5`.`k2` AS `k2`,`j5`.`k1` AS `k1` from `j5`) `d` left join (`j2` left join `j1` on(`j1`.`k1` = `j2`.`k1`)) on(`j2`.`k1` = `d`.`k1` and `j2`.`k2` = `d`.`k2`))
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| b30
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| k2
: bytes
| varchar(54)
< row
: bytes
| k1
: bytes
| varchar(52)
< row
: bytes
| b
: bytes
| varchar(23)
< row
: bytes
| a
: bytes
| varchar(12)
> exec
| CREATE VIEW b31 AS SELECT * FROM (j1 JOIN j2 USING (k1)) JOIN (SELECT k1 FROM j5) d USING (k1)
< ok 0 0
> query
| SHOW CREATE VIEW b31
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| b31
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `b31` AS select `j1`.`k1` AS `k1`,`j1`.`a` AS `a`,`j2`.`k2` AS `k2`,`j2`.`b` AS `b` from ((`j1` join `j2` on(`j1`.`k1` = `j2`.`k1`)) join (select `j5`.`k1` AS `k1` from `j5`) `d` on(`j1`.`k1` = `d`.`k1`))
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| b31
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| k1
: bytes
| varchar(11)
< row
: bytes
| a
: bytes
| varchar(12)
< row
: bytes
| k2
: bytes
| varchar(22)
< row
: bytes
| b
: bytes
| varchar(23)
> exec
| CREATE VIEW b32 AS SELECT j2.* FROM j1 JOIN j2 USING (k1)
< ok 0 0
> query
| SHOW CREATE VIEW b32
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| b32
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `b32` AS select `j2`.`k1` AS `k1`,`j2`.`k2` AS `k2`,`j2`.`b` AS `b` from (`j1` join `j2` on(`j1`.`k1` = `j2`.`k1`))
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| b32
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| k1
: bytes
| varchar(21)
< row
: bytes
| k2
: bytes
| varchar(22)
< row
: bytes
| b
: bytes
| varchar(23)
> exec
| CREATE VIEW b33 AS SELECT j1.* FROM j1 RIGHT JOIN j2 USING (k1)
< ok 0 0
> query
| SHOW CREATE VIEW b33
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| b33
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `b33` AS select `j1`.`k1` AS `k1`,`j1`.`a` AS `a` from (`j2` left join `j1` on(`j1`.`k1` = `j2`.`k1`))
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| b33
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| k1
: bytes
| varchar(11)
< row
: bytes
| a
: bytes
| varchar(12)
> exec
| CREATE VIEW b34 AS SELECT * FROM j2 RIGHT JOIN (SELECT b, k2, k1 FROM j5) d USING (k2, b, k1)
< ok 0 0
> query
| SHOW CREATE VIEW b34
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| b34
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `b34` AS select `d`.`b` AS `b`,`d`.`k2` AS `k2`,`d`.`k1` AS `k1` from ((select `j5`.`b` AS `b`,`j5`.`k2` AS `k2`,`j5`.`k1` AS `k1` from `j5`) `d` left join `j2` on(`j2`.`k1` = `d`.`k1` and `j2`.`k2` = `d`.`k2` and `j2`.`b` = `d`.`b`))
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| b34
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| b
: bytes
| varchar(53)
< row
: bytes
| k2
: bytes
| varchar(54)
< row
: bytes
| k1
: bytes
| varchar(52)
> exec
| CREATE VIEW b35 AS SELECT * FROM j2 NATURAL RIGHT JOIN (SELECT b, k2, k1 FROM j5) d
< ok 0 0
> query
| SHOW CREATE VIEW b35
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| b35
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `b35` AS select `d`.`b` AS `b`,`d`.`k2` AS `k2`,`d`.`k1` AS `k1` from ((select `j5`.`b` AS `b`,`j5`.`k2` AS `k2`,`j5`.`k1` AS `k1` from `j5`) `d` left join `j2` on(`j2`.`k1` = `d`.`k1` and `j2`.`k2` = `d`.`k2` and `j2`.`b` = `d`.`b`))
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| b35
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| b
: bytes
| varchar(53)
< row
: bytes
| k2
: bytes
| varchar(54)
< row
: bytes
| k1
: bytes
| varchar(52)
> exec
| CREATE VIEW b36 AS SELECT * FROM (j3 RIGHT JOIN j2 USING (k2)) NATURAL RIGHT JOIN (SELECT k1, k2 FROM j5) d
< ok 0 0
> query
| SHOW CREATE VIEW b36
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| b36
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `b36` AS select `d`.`k1` AS `k1`,`d`.`k2` AS `k2`,`j2`.`b` AS `b`,`j3`.`k3` AS `k3`,`j3`.`c` AS `c` from ((select `j5`.`k1` AS `k1`,`j5`.`k2` AS `k2` from `j5`) `d` left join (`j2` left join `j3` on(`j3`.`k2` = `j2`.`k2`)) on(`j2`.`k2` = `d`.`k2` and `j2`.`k1` = `d`.`k1`))
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| b36
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| k1
: bytes
| varchar(52)
< row
: bytes
| k2
: bytes
| varchar(54)
< row
: bytes
| b
: bytes
| varchar(23)
< row
: bytes
| k3
: bytes
| varchar(32)
< row
: bytes
| c
: bytes
| varchar(33)
> exec
| CREATE VIEW b37 AS SELECT * FROM (SELECT k1, k2 FROM j5) d RIGHT JOIN (j2 JOIN j3 USING (k2)) USING (k2, k1)
< ok 0 0
> query
| SHOW CREATE VIEW b37
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| b37
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `b37` AS select `j2`.`k2` AS `k2`,`j2`.`k1` AS `k1`,`j2`.`b` AS `b`,`j3`.`k3` AS `k3`,`j3`.`c` AS `c` from ((`j2` join `j3` on(`j2`.`k2` = `j3`.`k2`)) left join (select `j5`.`k1` AS `k1`,`j5`.`k2` AS `k2` from `j5`) `d` on(`d`.`k1` = `j2`.`k1` and `d`.`k2` = `j2`.`k2`))
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| b37
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| k2
: bytes
| varchar(22)
< row
: bytes
| k1
: bytes
| varchar(21)
< row
: bytes
| b
: bytes
| varchar(23)
< row
: bytes
| k3
: bytes
| varchar(32)
< row
: bytes
| c
: bytes
| varchar(33)
> exec
| CREATE VIEW b38 AS SELECT * FROM (j2 RIGHT JOIN (SELECT k2, k1 FROM j5) d USING (k1, k2)) RIGHT JOIN (SELECT k1, k2 FROM j5) e USING (k1, k2)
< ok 0 0
> query
| SHOW CREATE VIEW b38
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| b38
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `b38` AS select `e`.`k1` AS `k1`,`e`.`k2` AS `k2`,`j2`.`b` AS `b` from ((select `j5`.`k1` AS `k1`,`j5`.`k2` AS `k2` from `j5`) `e` left join ((select `j5`.`k2` AS `k2`,`j5`.`k1` AS `k1` from `j5`) `d` left join `j2` on(`j2`.`k1` = `d`.`k1` and `j2`.`k2` = `d`.`k2`)) on(`d`.`k2` = `e`.`k2` and `d`.`k1` = `e`.`k1`))
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testviewnamesandjoincolumnsoracle
: string
| b38
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< row
: bytes
| k1
: bytes
| varchar(52)
< row
: bytes
| k2
: bytes
| varchar(54)
< row
: bytes
| b
: bytes
| varchar(23)
