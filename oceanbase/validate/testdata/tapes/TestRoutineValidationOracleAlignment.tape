-- pin: default oceanbase/oceanbase-ce:4.3.5.6-106000012026040916 sha256:31086a6900c21c479c2bcd942b6a28c53b17a51f4e9b9eb8eafcc596adfcd2e3 v4.3.5_CE_BP6

== TestRoutineValidationOracleAlignment default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, v INT, l LONGTEXT)
< ok 0 0
> exec
| CREATE PROCEDURE o(OUT x INT) SET x = 1
< ok 0 0
> exec
| CREATE PROCEDURE p() BEGIN SELECT 1; END
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE FUNCTION f(a INT) RETURNS INT DETERMINISTIC RETURN a + 1
< ok 0 0
> exec
| DROP FUNCTION f
< ok 0 0
> exec
| CREATE TRIGGER g BEFORE INSERT ON t FOR EACH ROW SET NEW.v = COALESCE(NEW.v, 0)
< ok 0 0
> exec
| DROP TRIGGER g
< ok 0 0
> exec
| CREATE PROCEDURE p() BEGIN DECLARE done INT DEFAULT 0; DECLARE x INT; DECLARE c CURSOR FOR SELECT id FROM t; DECLARE CONTINUE HANDLER FOR NOT FOUND SET done = 1; OPEN c; rd: LOOP FETCH c INTO x; IF done THEN LEAVE rd; END IF; SET @last = x; END LOOP rd; CLOSE c; END
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p() a: BEGIN SET @x = 1; END b
< error
| 1308 42000 no matching label: b
> exec
| CREATE PROCEDURE p() a: LOOP LEAVE a; END LOOP b
< error
| 1308 42000 no matching label: b
> exec
| CREATE PROCEDURE p() a: WHILE 0 DO SET @x = 1; END WHILE b
< error
| 1308 42000 no matching label: b
> exec
| CREATE PROCEDURE p() a: REPEAT SET @x = 1; UNTIL 1 END REPEAT b
< error
| 1308 42000 no matching label: b
> exec
| CREATE PROCEDURE p() A: BEGIN END a
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p() `é`: BEGIN END `É`
< error
| 1308 42000 no matching label: É
> exec
| CREATE PROCEDURE p() BEGIN LEAVE nowhere; END
< error
| 1308 42000 no matching label: nowhere
> exec
| CREATE PROCEDURE p() BEGIN ITERATE nowhere; END
< error
| 1308 42000 no matching label: nowhere
> exec
| CREATE PROCEDURE p() a: BEGIN ITERATE a; END a
< error
| 1308 42000 no matching label: a
> exec
| CREATE PROCEDURE p() a: BEGIN LEAVE A; END a
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p() BEGIN a: LOOP b: BEGIN ITERATE a; END b; END LOOP a; END
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p() BEGIN a: BEGIN END a; LEAVE a; END
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p() BEGIN a: BEGIN END a; a: LOOP ITERATE a; END LOOP a; END
< error
| 1308 42000 no matching label: a
> exec
| CREATE PROCEDURE p() BEGIN IF 1 THEN a: BEGIN END a; ELSEIF 2 THEN LEAVE a; END IF; END
< error
| 1308 42000 no matching label: a
> exec
| CREATE PROCEDURE p() a: BEGIN DECLARE EXIT HANDLER FOR SQLEXCEPTION BEGIN LEAVE a; END; END a
< error
| 1308 42000 no matching label: a
> exec
| CREATE PROCEDURE p() a: BEGIN DECLARE EXIT HANDLER FOR SQLEXCEPTION a: BEGIN LEAVE a; END a; END a
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p() a: BEGIN a: BEGIN END a; END a
< error
| 1309 42000 Redefining label '%.*s'
> exec
| CREATE PROCEDURE p() a: LOOP a: LOOP LEAVE a; END LOOP; END LOOP
< error
| 1309 42000 Redefining label '%.*s'
> exec
| CREATE PROCEDURE p() a: BEGIN A: BEGIN END A; END a
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p() BEGIN a: LOOP LEAVE a; END LOOP a; a: LOOP LEAVE a; END LOOP a; END
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p() BEGIN IF 1 THEN a: BEGIN END a; ELSE a: BEGIN END a; END IF; END
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p() BEGIN a: BEGIN END a; b: BEGIN a: BEGIN END a; END b; END
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p() BEGIN RETURN 1; END
< error
| 1313 42000 RETURN is only allowed in a FUNCTION
> exec
| CREATE TRIGGER g BEFORE INSERT ON t FOR EACH ROW BEGIN RETURN 1; END
< error
| 1313 42000 RETURN is only allowed in a FUNCTION
> exec
| CREATE TRIGGER g BEFORE INSERT ON t FOR EACH ROW RETURN 1
< error
| 1313 42000 RETURN is only allowed in a FUNCTION
> exec
| CREATE TRIGGER g BEFORE INSERT ON t FOR EACH ROW BEGIN DECLARE c CURSOR FOR SELECT 1; FETCH c INTO NEW.l; RETURN 1; END
< error
| 1313 42000 RETURN is only allowed in a FUNCTION
> exec
| CREATE TRIGGER g BEFORE INSERT ON t FOR EACH ROW BEGIN DECLARE c CURSOR FOR SELECT 1; FETCH c INTO OLD.v; RETURN 1; END
< error
| 1362 HY000 Updating of OLD row is not allowed in trigger
> exec
| CREATE TRIGGER g BEFORE INSERT ON t FOR EACH ROW BEGIN DECLARE c CURSOR FOR SELECT 1; FETCH c INTO t.v; RETURN 1; END
< error
| 1109 42S02 Unknown table 't' in 
> exec
| CREATE FUNCTION f() RETURNS INT DETERMINISTIC BEGIN SET @x = 1; END
< error
| 1320 42000 No Return found in FUNCTION 'f'
> exec
| CREATE FUNCTION f() RETURNS INT DETERMINISTIC BEGIN SIGNAL SQLSTATE '45000'; END
< error
| 1320 42000 No Return found in FUNCTION 'f'
> exec
| CREATE FUNCTION f() RETURNS INT DETERMINISTIC BEGIN SELECT 1; END
< error
| 1415 0A000 Not allowed to return a result set from a function
> exec
| CREATE FUNCTION f(x INT) RETURNS INT DETERMINISTIC BEGIN IF x > 0 THEN RETURN 1; END IF; END
< ok 0 0
> exec
| DROP FUNCTION f
< ok 0 0
> exec
| CREATE FUNCTION f() RETURNS INT DETERMINISTIC BEGIN DECLARE EXIT HANDLER FOR 1062 RETURN 1; END
< ok 0 0
> exec
| DROP FUNCTION f
< ok 0 0
> exec
| CREATE FUNCTION f() RETURNS INT DETERMINISTIC BEGIN LEAVE nowhere; END
< error
| 1308 42000 no matching label: nowhere
> exec
| CREATE PROCEDURE p() BEGIN SET nosuch = 1; END
< error
| 1327 42000 Undeclared variable: nosuch
> exec
| CREATE PROCEDURE p() SET nosuch = 1
< error
| 1327 42000 Undeclared variable: nosuch
> exec
| CREATE PROCEDURE p() SET @a = 1, nosuch = 2
< error
| 1327 42000 Undeclared variable: nosuch
> exec
| CREATE PROCEDURE p() SET SESSION sql_mode = '', nosuch = 1
< error
| 1327 42000 Undeclared variable: nosuch
> exec
| CREATE PROCEDURE p() SET GLOBAL nosuch = 1
< error
| 1327 42000 Undeclared variable: nosuch
> exec
| CREATE PROCEDURE p() SET SESSION nosuch = 1
< error
| 1327 42000 Undeclared variable: nosuch
> exec
| CREATE PROCEDURE p() SET @@nosuch = 1
< error
| 1327 42000 Undeclared variable: nosuch
> exec
| CREATE PROCEDURE p() SET @@session.nosuch = 1
< error
| 1327 42000 Undeclared variable: nosuch
> exec
| CREATE PROCEDURE p() BEGIN DECLARE a INT; SET SESSION a = 1; END
< error
| 1327 42000 Undeclared variable: a
> exec
| CREATE PROCEDURE p() BEGIN BEGIN DECLARE a INT; END; SET a = 1; END
< error
| 1327 42000 Undeclared variable: a
> exec
| CREATE PROCEDURE p() BEGIN DECLARE EXIT HANDLER FOR SQLEXCEPTION SET nosuch = 1; END
< error
| 1327 42000 Undeclared variable: nosuch
> exec
| CREATE PROCEDURE p() BEGIN DECLARE c CURSOR FOR SELECT 1; FETCH c INTO nosuch; END
< error
| 1327 42000 Undeclared variable: nosuch
> exec
| CREATE TRIGGER g BEFORE INSERT ON t FOR EACH ROW BEGIN DECLARE c CURSOR FOR SELECT 1; FETCH c INTO NEW.v, nosuch; END
< error
| 1327 42000 Undeclared variable: nosuch
> exec
| CREATE PROCEDURE p() SET @a = nosuch
< error
| 1327 42000 Undeclared variable: nosuch
> exec
| CREATE PROCEDURE p() SET @a = CONCAT(nosuch, 1)
< error
| 1327 42000 Undeclared variable: nosuch
> exec
| CREATE PROCEDURE p() IF nosuch THEN SET @a = 1; END IF
< error
| 1327 42000 Undeclared variable: nosuch
> exec
| CREATE PROCEDURE p() WHILE nosuch DO SET @a = 1; END WHILE
< error
| 1327 42000 Undeclared variable: nosuch
> exec
| CREATE PROCEDURE p() CASE nosuch WHEN 1 THEN SET @a = 1; END CASE
< error
| 1327 42000 Undeclared variable: nosuch
> exec
| CREATE PROCEDURE p() REPEAT BEGIN DECLARE a INT; END; UNTIL a END REPEAT
< error
| 1327 42000 Undeclared variable: a
> exec
| CREATE PROCEDURE p() BEGIN DECLARE a INT DEFAULT nosuch; END
< error
| 1327 42000 Undeclared variable: nosuch
> exec
| CREATE PROCEDURE p() BEGIN DECLARE a INT DEFAULT a; END
< error
| 1327 42000 Undeclared variable: a
> exec
| CREATE FUNCTION f() RETURNS INT DETERMINISTIC RETURN nosuch
< error
| 1327 42000 Undeclared variable: nosuch
> exec
| CREATE TRIGGER g BEFORE INSERT ON t FOR EACH ROW SET v = 1
< error
| 1327 42000 Undeclared variable: v
> exec
| CREATE TRIGGER g BEFORE INSERT ON t FOR EACH ROW SET @a = v
< error
| 1327 42000 Undeclared variable: v
> exec
| CREATE PROCEDURE p() SET sql_log_bin = 0
< error
| 1327 42000 Undeclared variable: sql_log_bin
> exec
| CREATE PROCEDURE p() SET SQL_MODE = '', ob_query_timeout = 1000000, tx_isolation = 'READ-COMMITTED'
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p() SET @@session.sql_mode = '', @@global.sql_mode = '', @@SQL_MODE = ''
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p() SET @a = sql_mode
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p() SET @@autocommit = a
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p() SET NAMES utf8mb4
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p() SET CHARACTER SET utf8mb4
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p() BEGIN DECLARE a INT; BEGIN SET A = 1; END; END
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p(IN a INT) SET a = 1
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p() BEGIN DECLARE `é` INT; SET `É` = 1; SET e = 1; END
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p() SET @a = nosuch + (SELECT 1)
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p() SET @a = nosuch + @u
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p() SET @a = SQLCODE
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE TRIGGER g BEFORE INSERT ON t FOR EACH ROW SET NEW.v = NEW.id
< ok 0 0
> exec
| DROP TRIGGER g
< ok 0 0
> exec
| CREATE TRIGGER g BEFORE INSERT ON t FOR EACH ROW BEGIN DECLARE c CURSOR FOR SELECT 1; FETCH c INTO NEW.v; END
< ok 0 0
> exec
| DROP TRIGGER g
< ok 0 0
> exec
| CREATE PROCEDURE p(a INT, A INT) BEGIN END
< error
| 1330 42000 Duplicate parameter: A
> exec
| CREATE FUNCTION f(a INT, a INT) RETURNS INT DETERMINISTIC RETURN 1
< error
| 1330 42000 Duplicate parameter: a
> exec
| CREATE PROCEDURE p(`é` INT, `É` INT) BEGIN END
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p() BEGIN DECLARE a INT; DECLARE a INT; END
< error
| 1331 42000 Duplicate variable: a
> exec
| CREATE PROCEDURE p() BEGIN DECLARE a INT; DECLARE A INT; END
< error
| 1331 42000 Duplicate variable: A
> exec
| CREATE PROCEDURE p() BEGIN DECLARE a, a INT; END
< error
| 1331 42000 Duplicate variable: a
> exec
| CREATE PROCEDURE p() BEGIN DECLARE a INT; DECLARE b INT DEFAULT a; DECLARE a INT; END
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p() BEGIN DECLARE a INT; BEGIN DECLARE a INT; END; END
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p(a INT) BEGIN DECLARE a INT; END
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p() BEGIN DECLARE a INT; DECLARE a CONDITION FOR 1062; DECLARE a CURSOR FOR SELECT 1; END
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p() BEGIN DECLARE c CONDITION FOR 1062; DECLARE c CONDITION FOR 1063; END
< error
| 1332 42000 Duplicate condition: c
> exec
| CREATE PROCEDURE p() BEGIN DECLARE c CONDITION FOR 1062; DECLARE C CONDITION FOR 1063; END
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p() BEGIN DECLARE c CONDITION FOR 1062; BEGIN DECLARE c CONDITION FOR 1062; END; END
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p() BEGIN DECLARE c CURSOR FOR SELECT 1; DECLARE C CURSOR FOR SELECT 1; END
< error
| 1333 42000 Duplicate cursor: C
> exec
| CREATE PROCEDURE p() BEGIN DECLARE c CURSOR FOR SELECT 1; BEGIN DECLARE c CURSOR FOR SELECT 1; END; END
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p() BEGIN OPEN nosuch; END
< error
| 1324 42000 Undefined CURSOR: nosuch
> exec
| CREATE PROCEDURE p() BEGIN DECLARE x INT; FETCH nosuch INTO x; END
< error
| 1324 42000 Undefined CURSOR: nosuch
> exec
| CREATE PROCEDURE p() BEGIN CLOSE nosuch; END
< error
| 1324 42000 Undefined CURSOR: nosuch
> exec
| CREATE PROCEDURE p() BEGIN DECLARE c INT; OPEN c; END
< error
| 1324 42000 Undefined CURSOR: c
> exec
| CREATE PROCEDURE p() BEGIN BEGIN DECLARE c CURSOR FOR SELECT 1; END; OPEN c; END
< error
| 1324 42000 Undefined CURSOR: c
> exec
| CREATE PROCEDURE p() BEGIN DECLARE `é` CURSOR FOR SELECT 1; OPEN `É`; END
< error
| 1324 42000 Undefined CURSOR: É
> exec
| CREATE PROCEDURE p() BEGIN DECLARE c CURSOR FOR SELECT * FROM nosuch; BEGIN OPEN C; CLOSE c; END; END
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p() BEGIN DECLARE EXIT HANDLER FOR nosuch SET @e = 1; END
< error
| 1319 42000 Undefined CONDITION: nosuch
> exec
| CREATE PROCEDURE p() BEGIN DECLARE EXIT HANDLER FOR nosuch LEAVE nowhere; END
< error
| 1308 42000 no matching label: nowhere
> exec
| CREATE PROCEDURE p() BEGIN DECLARE c CONDITION FOR 1062; BEGIN DECLARE EXIT HANDLER FOR C SET @e = 1; END; END
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p() BEGIN DECLARE EXIT HANDLER FOR SQLSTATE '23000', SQLSTATE VALUE '23000' SET @e = 1; END
< error
| 1413 42000 Duplicate handler declared in the same block
> exec
| CREATE PROCEDURE p() BEGIN DECLARE EXIT HANDLER FOR 1062, 01062 SET @e = 1; END
< error
| 1413 42000 Duplicate handler declared in the same block
> exec
| CREATE PROCEDURE p() BEGIN DECLARE c CONDITION FOR 1062; DECLARE EXIT HANDLER FOR c, 1062 SET @e = 1; END
< error
| 1413 42000 Duplicate handler declared in the same block
> exec
| CREATE PROCEDURE p() BEGIN DECLARE c CONDITION FOR 1062; DECLARE C CONDITION FOR 1063; DECLARE EXIT HANDLER FOR c, 1063 SET @e = 1; END
< error
| 1413 42000 Duplicate handler declared in the same block
> exec
| CREATE PROCEDURE p() BEGIN DECLARE c CONDITION FOR 1062; DECLARE C CONDITION FOR 1063; DECLARE EXIT HANDLER FOR c, 1062 SET @e = 1; END
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p() BEGIN DECLARE CONTINUE HANDLER FOR SQLEXCEPTION SET @e = 1; DECLARE EXIT HANDLER FOR SQLEXCEPTION SET @e = 1; END
< error
| 1413 42000 Duplicate handler declared in the same block
> exec
| CREATE PROCEDURE p() BEGIN DECLARE EXIT HANDLER FOR 1062, 1063, SQLSTATE '23000', NOT FOUND, SQLSTATE '02000', SQLWARNING, SQLEXCEPTION SET @e = 1; END
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p() BEGIN DECLARE EXIT HANDLER FOR 1062 BEGIN DECLARE EXIT HANDLER FOR 1062 SET @e = 1; END; BEGIN DECLARE EXIT HANDLER FOR 1062 SET @e = 1; END; END
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p(s VARCHAR(9)) BEGIN SET @a = LEFT(s, s); LEAVE nowhere; END
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p(i INT) BEGIN SET i = (1, 2); LEAVE nowhere; END
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p() BEGIN SET @a = COUNT(*); LEAVE nowhere; END
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p() BEGIN SET @a = FORMAT(); LEAVE nowhere; END
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p() BEGIN SET @a = @@nosuch; LEAVE nowhere; END
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p(i INT, s VARCHAR(9)) BEGIN SET i = s COLLATE latin1_bin; LEAVE nowhere; END
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p(i INT) BEGIN SET i = 1e400; LEAVE nowhere; END
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p(i INT) BEGIN SET i = DEFAULT; LEAVE nowhere; END
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p(x VARCHAR(9), y VARCHAR(9) COLLATE utf8mb4_unicode_ci) BEGIN SET @a = x = y; LEAVE nowhere; END
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p(x INT, y GEOMETRY) BEGIN SET @a = x < y; LEAVE nowhere; END
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p(s VARCHAR(9)) BEGIN WHILE s COLLATE latin1_bin DO SET @x = 1; END WHILE; LEAVE nowhere; END
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p() BEGIN BEGIN DECLARE z ENUM('a', 'A'); END; LEAVE nowhere; END
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p() BEGIN BEGIN DECLARE z CHAR(9) CHARACTER SET nosuch; END; LEAVE nowhere; END
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p() BEGIN BEGIN DECLARE z DECIMAL(5, 10); END; LEAVE nowhere; END
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p() BEGIN BEGIN DECLARE c CURSOR FOR SELECT 1; SET c = 1; END; LEAVE nowhere; END
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p(c INT) BEGIN BEGIN DECLARE c CURSOR FOR SELECT 1; SET c = 1; END; LEAVE nowhere; END
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p() BEGIN BEGIN DECLARE c CURSOR FOR SELECT 1; SET @a = c + 1; END; LEAVE nowhere; END
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p(i INT, l LONGTEXT) BEGIN SET l = i; LEAVE nowhere; END
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p(f FLOAT, y YEAR) BEGIN SET y = f; LEAVE nowhere; END
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE FUNCTION f() RETURNS LONGTEXT DETERMINISTIC BEGIN RETURN 1; LEAVE nowhere; END
< ok 0 0
> exec
| DROP FUNCTION f
< ok 0 0
> exec
| CREATE TRIGGER g BEFORE INSERT ON t FOR EACH ROW BEGIN SET NEW.l = 1; LEAVE nowhere; END
< ok 0 0
> exec
| DROP TRIGGER g
< ok 0 0
> exec
| CREATE PROCEDURE p() BEGIN SELECT 1 LIMIT nosuch; LEAVE nowhere; END
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p() BEGIN SELECT 1 LIMIT t.v; LEAVE nowhere; END
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p() BEGIN DECLARE `é` INT; DELETE FROM t LIMIT nosuch; LEAVE nowhere; END
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p() BEGIN INSERT INTO t VALUES ((SELECT 1 LIMIT nosuch), 1, 'a'); LEAVE nowhere; END
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p() BEGIN SET @a = (SELECT 1 LIMIT nosuch); LEAVE nowhere; END
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p() BEGIN SET @a = EXISTS (SELECT 1 LIMIT nosuch); LEAVE nowhere; END
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p() BEGIN DECLARE c CURSOR FOR SELECT 1 LIMIT nosuch; LEAVE nowhere; END
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p() BEGIN DECLARE c CURSOR FOR SELECT 1; FETCH c INTO t.*; LEAVE nowhere; END
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p() BEGIN CALL nosuch.q(); LEAVE nowhere; END
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p() BEGIN CALL o(1); LEAVE nowhere; END
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE PROCEDURE p() BEGIN DROP TRIGGER nosuch; LEAVE nowhere; END
< ok 0 0
> exec
| DROP PROCEDURE p
< ok 0 0
> exec
| CREATE FUNCTION f(s VARCHAR(9)) RETURNS INT DETERMINISTIC BEGIN SET @a = LEFT(s, s); END
< ok 0 0
> exec
| DROP FUNCTION f
< ok 0 0
