-- pin: parser postgres:18.7-alpine sha256:75dcac3dfb1cd01ca3536910bbc84128759362f8b118bf8c55b38a94f68f3b73 REL_18_7

== TestNotNullConstraintsMatchPG parser#1
> exec
| SELECT 1/0;
| CREATE TABLE n (a int, NOT NULL a)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE n (a int, CONSTRAINT c NOT NULL a NO INHERIT NOT VALID)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE n (a int, NOT NULL a NOT VALID NO INHERIT NOT DEFERRABLE INITIALLY IMMEDIATE)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE n (NOT NULL a, a int)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE n OF ty (NOT NULL a NO INHERIT)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE n PARTITION OF t (NOT NULL a) DEFAULT
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE FOREIGN TABLE n (a int, NOT NULL a) SERVER s
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE SCHEMA s CREATE TABLE n (a int, NOT NULL a)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ALTER TABLE ONLY t ADD NOT NULL a NOT VALID, ADD CONSTRAINT c NOT NULL b NO INHERIT
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ALTER FOREIGN TABLE t ADD NOT NULL a
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE inherit (inherit int, NOT NULL inherit)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE n (a int, NOT NULL "A")
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE n (a int, NOT NULL name)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE n (a int, NOT NULL between)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE n (a int, NOT NULL left)
< error
| 42601 syntax error at or near "left"
| position: 45
> exec
| SELECT 1/0;
| CREATE TABLE n (a int, NOT NULL select)
< error
| 42601 syntax error at or near "select"
| position: 45
> exec
| SELECT 1/0;
| CREATE TABLE n (a int, NOT NULL (a))
< error
| 42601 syntax error at or near "("
| position: 45
> exec
| SELECT 1/0;
| CREATE TABLE n (a int, NOT NULL a b)
< error
| 42601 syntax error at or near "b"
| position: 47
> exec
| SELECT 1/0;
| ALTER TABLE t ADD NOT NULL a NOT
< error
| 42601 syntax error at end of input
| position: 45
> exec
| SELECT 1/0;
| CREATE TABLE n (a int, NOT NULL a DEFERRABLE)
< error
| 0A000 NOT NULL constraints cannot be marked DEFERRABLE
| position: 47
> exec
| SELECT 1/0;
| CREATE TABLE n (a int, NOT NULL a NO INHERIT INITIALLY DEFERRED)
< error
| 0A000 NOT NULL constraints cannot be marked DEFERRABLE
| position: 47
> exec
| SELECT 1/0;
| CREATE TABLE n (a int, NOT NULL a ENFORCED)
< error
| 0A000 NOT NULL constraints cannot be marked ENFORCED
| position: 47
> exec
| SELECT 1/0;
| CREATE TABLE n (a int, NOT NULL a NOT ENFORCED)
< error
| 0A000 NOT NULL constraints cannot be marked NOT ENFORCED
| position: 47
> exec
| SELECT 1/0;
| ALTER TABLE t ADD CONSTRAINT c NOT NULL a NO INHERIT DEFERRABLE
< error
| 0A000 NOT NULL constraints cannot be marked DEFERRABLE
| position: 55
> exec
| SELECT 1/0;
| ALTER TABLE t ADD NOT EXISTS a int
< error
| 42601 syntax error at or near "EXISTS"
| position: 35
> exec
| SELECT 1/0;
| ALTER TABLE t ADD COLUMN NOT NULL a
< error
| 42601 syntax error at or near "NOT"
| position: 38
> exec
| SELECT 1/0;
| ALTER TABLE t ADD IF NOT EXISTS NOT NULL a
< error
| 42601 syntax error at or near "NOT"
| position: 45
> exec
| SELECT 1/0;
| CREATE TABLE n (a int NOT NULL NO INHERIT)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE n (a int CONSTRAINT c NOT NULL NO INHERIT DEFAULT 1)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ALTER TABLE t ADD COLUMN a int NOT NULL NO INHERIT
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE n OF ty (a WITH OPTIONS NOT NULL NO INHERIT)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE FOREIGN TABLE n (a int NOT NULL NO INHERIT) SERVER s
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE DOMAIN d AS int CONSTRAINT c NOT NULL NO INHERIT
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE n (a int NOT NULL NO INHERIT NO INHERIT)
< error
| 42601 syntax error at or near "NO"
| position: 55
> exec
| SELECT 1/0;
| CREATE TABLE n (a int NOT NULL NO)
< error
| 42601 syntax error at or near ")"
| position: 46
> exec
| SELECT 1/0;
| CREATE TABLE n (a int NOT NULL NO zzz)
< error
| 42601 syntax error at or near "zzz"
| position: 47
> exec
| SELECT 1/0;
| CREATE TABLE n (a int NULL NO INHERIT)
< error
| 42601 syntax error at or near "NO"
| position: 40
> exec
| SELECT 1/0;
| CREATE TABLE n (a int NO INHERIT)
< error
| 42601 syntax error at or near "NO"
| position: 35
> exec
| SELECT 1/0;
| ALTER TABLE t ALTER CONSTRAINT c INHERIT
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ALTER TABLE t ALTER CONSTRAINT c NO INHERIT NO INHERIT
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ALTER TABLE t ALTER CONSTRAINT c DEFERRABLE NO INHERIT
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ALTER TABLE t ALTER CONSTRAINT c NOT ENFORCED NO INHERIT
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ALTER TABLE t ALTER CONSTRAINT inherit INHERIT
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ALTER TABLE t ALTER CONSTRAINT c INHERIT, ALTER CONSTRAINT d NO INHERIT
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ALTER TABLE t ALTER CONSTRAINT c NO INHERIT NOT VALID
< error
| 0A000 constraints cannot be altered to be NOT VALID
| position: 46
> exec
| SELECT 1/0;
| ALTER TABLE t ALTER CONSTRAINT c INHERIT NO INHERIT
< error
| 42601 syntax error at or near "NO"
| position: 54
> exec
| SELECT 1/0;
| ALTER TABLE t ALTER CONSTRAINT c NO INHERIT INHERIT
< error
| 42601 syntax error at or near "INHERIT"
| position: 57
> exec
| SELECT 1/0;
| ALTER TABLE t ALTER CONSTRAINT c INHERIT DEFERRABLE
< error
| 42601 syntax error at or near "DEFERRABLE"
| position: 54
> exec
| SELECT 1/0;
| ALTER TABLE t ALTER CONSTRAINT c INHERITS
< error
| 42601 syntax error at or near "INHERITS"
| position: 46
> exec
| SELECT 1/0;
| ALTER TABLE t ALTER CONSTRAINT c NO
< error
| 42601 syntax error at end of input
| position: 48
> exec
| SELECT 1/0;
| ALTER DOMAIN d ADD NOT NULL NO INHERIT
< error
| 0A000 NOT NULL constraints cannot be marked NO INHERIT
| position: 41
> exec
| SELECT 1/0;
| ALTER DOMAIN d ADD NOT NULL NO INHERIT zzz
< error
| 0A000 NOT NULL constraints cannot be marked NO INHERIT
| position: 41
> exec
| SELECT 1/0;
| ALTER DOMAIN d ADD NOT NULL NOT ENFORCED
< error
| 0A000 NOT NULL constraints cannot be marked NOT ENFORCED
| position: 41
> exec
| SELECT 1/0;
| ALTER DOMAIN d ADD NOT NULL NOT DEFERRABLE INITIALLY IMMEDIATE
< error
| 22012 division by zero
