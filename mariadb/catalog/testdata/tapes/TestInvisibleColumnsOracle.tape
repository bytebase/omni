-- pin: default mariadb:11.8.8 sha256:24e76fcec8c003a0362d0dd53f4806e7e79458d7fdeaf47437760e19496f5a9c mariadb-11.8.8

== TestInvisibleColumnsOracle default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR"
< row
: bytes
| omni_testinvisiblecolumnsoracle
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
| SHOW CREATE VIEW v1
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| v1
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `v1` AS select `i1`.`k` AS `k`,`i1`.`b` AS `b` from `i1`
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testinvisiblecolumnsoracle
: string
| v1
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "LONGTEXT"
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
| SHOW CREATE VIEW v2
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| v2
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `v2` AS select `x`.`k` AS `k`,`x`.`b` AS `b`,`x`.`a` AS `a` from `i1` `x`
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testinvisiblecolumnsoracle
: string
| v2
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "LONGTEXT"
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
| SHOW CREATE VIEW v3
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| v3
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `v3` AS select `i1`.`k` AS `k`,`i1`.`b` AS `b`,`i2`.`a` AS `a`,`i2`.`c` AS `c` from (`i1` join `i2` on(`i1`.`k` = `i2`.`k`))
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testinvisiblecolumnsoracle
: string
| v3
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "LONGTEXT"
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
| SHOW CREATE VIEW v4
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| v4
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `v4` AS select `i1`.`k` AS `k`,`i1`.`b` AS `b`,`i2`.`a` AS `a`,`i2`.`c` AS `c` from (`i1` join `i2` on(`i1`.`k` = `i2`.`k`))
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testinvisiblecolumnsoracle
: string
| v4
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "LONGTEXT"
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
| SHOW CREATE VIEW v5
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| v5
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `v5` AS select `i2`.`a` AS `a`,`i2`.`c` AS `c` from (`i1` join `i2` on(`i1`.`k` = `i2`.`k`))
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testinvisiblecolumnsoracle
: string
| v5
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "LONGTEXT"
< row
: bytes
| a varchar(22)
< row
: bytes
| c varchar(23)
> exec
| CREATE VIEW v6 AS SELECT * FROM i2 JOIN i1 USING (k)
< ok 0 0
> query
| SHOW CREATE VIEW v6
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| v6
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `v6` AS select `i2`.`a` AS `a`,`i2`.`c` AS `c`,`i1`.`b` AS `b` from (`i2` join `i1` on(`i2`.`k` = `i1`.`k`))
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testinvisiblecolumnsoracle
: string
| v6
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "LONGTEXT"
< row
: bytes
| a varchar(22)
< row
: bytes
| c varchar(23)
< row
: bytes
| b varchar(13)
> exec
| CREATE VIEW v7 AS SELECT * FROM i2 JOIN i3 USING (k)
< ok 0 0
> query
| SHOW CREATE VIEW v7
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| v7
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `v7` AS select `i2`.`a` AS `a`,`i2`.`c` AS `c`,`i3`.`d` AS `d` from (`i2` join `i3` on(`i2`.`k` = `i3`.`k`))
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testinvisiblecolumnsoracle
: string
| v7
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "LONGTEXT"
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
| CREATE VIEW v8 AS SELECT * FROM i2 JOIN i3 USING (k, a)
< ok 0 0
> query
| SHOW CREATE VIEW v8
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| v8
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `v8` AS select `i2`.`a` AS `a`,`i2`.`c` AS `c`,`i3`.`d` AS `d` from (`i2` join `i3` on(`i2`.`k` = `i3`.`k` and `i2`.`a` = `i3`.`a`))
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testinvisiblecolumnsoracle
: string
| v8
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "LONGTEXT"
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
< ok 0 0
> query
| SHOW CREATE VIEW v9
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| v9
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `v9` AS select `i2`.`a` AS `a`,`i2`.`c` AS `c`,`i1`.`b` AS `b` from (`i2` left join `i1` on(`i1`.`k` = `i2`.`k`))
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testinvisiblecolumnsoracle
: string
| v9
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "LONGTEXT"
< row
: bytes
| a varchar(22)
< row
: bytes
| c varchar(23)
< row
: bytes
| b varchar(13)
> exec
| CREATE VIEW v10 AS SELECT * FROM i1 NATURAL JOIN i2
< ok 0 0
> query
| SHOW CREATE VIEW v10
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| v10
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `v10` AS select `i1`.`k` AS `k`,`i1`.`b` AS `b`,`i2`.`a` AS `a`,`i2`.`c` AS `c` from (`i1` join `i2`)
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testinvisiblecolumnsoracle
: string
| v10
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "LONGTEXT"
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
| CREATE VIEW v11 AS SELECT * FROM i1 NATURAL JOIN i4
< ok 0 0
> query
| SHOW CREATE VIEW v11
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| v11
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `v11` AS select `i1`.`k` AS `k`,`i1`.`b` AS `b`,`i4`.`a` AS `a`,`i4`.`e` AS `e` from (`i1` join `i4` on(`i1`.`k` = `i4`.`k`))
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testinvisiblecolumnsoracle
: string
| v11
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "LONGTEXT"
< row
: bytes
| k varchar(11)
< row
: bytes
| b varchar(13)
< row
: bytes
| a varchar(42)
< row
: bytes
| e varchar(43)
> exec
| CREATE VIEW v12 AS SELECT * FROM i1 NATURAL RIGHT JOIN i4
< ok 0 0
> query
| SHOW CREATE VIEW v12
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| v12
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `v12` AS select `i4`.`k` AS `k`,`i4`.`a` AS `a`,`i4`.`e` AS `e`,`i1`.`b` AS `b` from (`i4` left join `i1` on(`i1`.`k` = `i4`.`k`))
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testinvisiblecolumnsoracle
: string
| v12
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "LONGTEXT"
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
< ok 0 0
> query
| SHOW CREATE VIEW v13
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| v13
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `v13` AS select `i3`.`d` AS `d`,`i4`.`k` AS `k`,`i4`.`a` AS `a`,`i4`.`e` AS `e` from (`i3` join `i4`)
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testinvisiblecolumnsoracle
: string
| v13
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "LONGTEXT"
< row
: bytes
| d varchar(33)
< row
: bytes
| k varchar(41)
< row
: bytes
| a varchar(42)
< row
: bytes
| e varchar(43)
> exec
| CREATE VIEW v14 AS SELECT * FROM (i2 JOIN i3 USING (k)) NATURAL JOIN i4
< ok 0 0
> query
| SHOW CREATE VIEW v14
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| v14
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `v14` AS select `i2`.`a` AS `a`,`i2`.`c` AS `c`,`i3`.`d` AS `d`,`i4`.`k` AS `k`,`i4`.`e` AS `e` from ((`i2` join `i3` on(`i2`.`k` = `i3`.`k`)) join `i4` on(`i2`.`a` = `i4`.`a`))
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testinvisiblecolumnsoracle
: string
| v14
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "LONGTEXT"
< row
: bytes
| a varchar(22)
< row
: bytes
| c varchar(23)
< row
: bytes
| d varchar(33)
< row
: bytes
| k varchar(41)
< row
: bytes
| e varchar(43)
> exec
| CREATE VIEW v15 AS SELECT * FROM (i2 JOIN i1 USING (k)) NATURAL JOIN i5
< ok 0 0
> query
| SHOW CREATE VIEW v15
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| v15
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `v15` AS select `i1`.`b` AS `b`,`i2`.`a` AS `a`,`i2`.`c` AS `c`,`i5`.`k` AS `k` from ((`i2` join `i1` on(`i2`.`k` = `i1`.`k`)) join `i5` on(`i1`.`b` = `i5`.`b`))
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testinvisiblecolumnsoracle
: string
| v15
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "LONGTEXT"
< row
: bytes
| b varchar(13)
< row
: bytes
| a varchar(22)
< row
: bytes
| c varchar(23)
< row
: bytes
| k varchar(51)
> exec
| CREATE VIEW v16 AS SELECT * FROM (i1 RIGHT JOIN i2 USING (k)) NATURAL JOIN i5
< ok 0 0
> query
| SHOW CREATE VIEW v16
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| v16
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `v16` AS select `i1`.`b` AS `b`,`i2`.`a` AS `a`,`i2`.`c` AS `c`,`i5`.`k` AS `k` from ((`i2` left join `i1` on(`i1`.`k` = `i2`.`k`)) join `i5` on(`i1`.`b` = `i5`.`b`))
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testinvisiblecolumnsoracle
: string
| v16
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "LONGTEXT"
< row
: bytes
| b varchar(13)
< row
: bytes
| a varchar(22)
< row
: bytes
| c varchar(23)
< row
: bytes
| k varchar(51)
> exec
| CREATE VIEW v17 AS SELECT * FROM (i1 JOIN i2 ON i1.k = i2.k) NATURAL JOIN i6
< ok 0 0
> query
| SHOW CREATE VIEW v17
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| v17
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `v17` AS select `i2`.`a` AS `a`,`i1`.`k` AS `k`,`i1`.`b` AS `b`,`i2`.`c` AS `c`,`i6`.`g` AS `g` from ((`i1` join `i2` on(`i1`.`k` = `i2`.`k`)) join `i6` on(`i2`.`a` = `i6`.`a`))
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testinvisiblecolumnsoracle
: string
| v17
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "LONGTEXT"
< row
: bytes
| a varchar(22)
< row
: bytes
| k varchar(11)
< row
: bytes
| b varchar(13)
< row
: bytes
| c varchar(23)
< row
: bytes
| g varchar(62)
> exec
| CREATE VIEW v18 AS SELECT * FROM (i2 JOIN i3 USING (k)) JOIN i7 ON i7.h = i2.c
< ok 0 0
> query
| SHOW CREATE VIEW v18
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| v18
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `v18` AS select `i2`.`a` AS `a`,`i2`.`c` AS `c`,`i3`.`d` AS `d`,`i7`.`h` AS `h` from ((`i2` join `i3` on(`i2`.`k` = `i3`.`k`)) join `i7` on(`i7`.`h` = `i2`.`c`))
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testinvisiblecolumnsoracle
: string
| v18
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "LONGTEXT"
< row
: bytes
| a varchar(22)
< row
: bytes
| c varchar(23)
< row
: bytes
| d varchar(33)
< row
: bytes
| h varchar(71)
> exec
| CREATE VIEW v19 AS SELECT * FROM (SELECT * FROM i2 JOIN i3 USING (k)) d
< ok 0 0
> query
| SHOW CREATE VIEW v19
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| v19
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `v19` AS select `d`.`a` AS `a`,`d`.`c` AS `c`,`d`.`d` AS `d` from (select `i2`.`a` AS `a`,`i2`.`c` AS `c`,`i3`.`d` AS `d` from (`i2` join `i3` on(`i2`.`k` = `i3`.`k`))) `d`
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testinvisiblecolumnsoracle
: string
| v19
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "LONGTEXT"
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
| CREATE VIEW v20 AS SELECT * FROM (SELECT a, b FROM i1) d JOIN i3 USING (a)
< ok 0 0
> query
| SHOW CREATE VIEW v20
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| v20
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `v20` AS select `d`.`a` AS `a`,`d`.`b` AS `b`,`i3`.`d` AS `d` from ((select `i1`.`a` AS `a`,`i1`.`b` AS `b` from `i1`) `d` join `i3` on(`d`.`a` = `i3`.`a`))
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testinvisiblecolumnsoracle
: string
| v20
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "LONGTEXT"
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
| CREATE VIEW v21 AS SELECT * FROM v2
< ok 0 0
> query
| SHOW CREATE VIEW v21
< result
< column "View" "VARCHAR" "string"
< column "Create View" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| v21
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `v21` AS select `v2`.`k` AS `k`,`v2`.`b` AS `b`,`v2`.`a` AS `a` from `v2`
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testinvisiblecolumnsoracle
: string
| v21
< result
< column "CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE)" "LONGTEXT"
< row
: bytes
| k varchar(11)
< row
: bytes
| b varchar(13)
< row
: bytes
| a varchar(12)
