-- pin: parser postgres:18.7-alpine sha256:75dcac3dfb1cd01ca3536910bbc84128759362f8b118bf8c55b38a94f68f3b73 REL_18_7

== TestGrammarActionPositionsMatchPG parser#1
> exec
| SELECT 1/0;
| CREATE TABLE t (a int) PARTITION BY lIsT (a)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE t (a int) PARTITION BY "List" (a)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE t (a int) PARTITION BY /* c */ foo (a)
< error
| 22023 unrecognized partitioning strategy "foo"
| position: 57
> exec
| SELECT 1/0;
| CREATE TABLE t (a int) PARTITION BY U&"\0066oo" (a)
< error
| 22023 unrecognized partitioning strategy "foo"
| position: 49
> exec
| SELECT 1/0;
| CREATE TABLE t (a int) PARTITION BY "ÿfoo" (a)
< error
| 22023 unrecognized partitioning strategy "ÿfoo"
| position: 49
> exec
| SELECT 1/0;
| CREATE TABLE t (a int) PARTITION BY foo (a) zzz
< error
| 22023 unrecognized partitioning strategy "foo"
| position: 49
> exec
| SELECT 1/0;
| CREATE TABLE t (a int) PARTITION BY foo (a) WITH (fillfactor = 10)
< error
| 22023 unrecognized partitioning strategy "foo"
| position: 49
> exec
| SELECT 1/0;
| CREATE TABLE t (a int) PARTITION BY foo ()
< error
| 42601 syntax error at or near ")"
| position: 54
> exec
| SELECT 1/0;
| CREATE TEMP TABLE t (a int) PARTITION BY foo (a)
< error
| 22023 unrecognized partitioning strategy "foo"
| position: 54
> exec
| SELECT 1/0;
| CREATE UNLOGGED TABLE t (a int) PARTITION BY foo (a)
< error
| 22023 unrecognized partitioning strategy "foo"
| position: 58
> exec
| SELECT 1/0;
| CREATE TABLE t OF typ PARTITION BY foo (a)
< error
| 22023 unrecognized partitioning strategy "foo"
| position: 48
> exec
| SELECT 1/0;
| CREATE TABLE t PARTITION OF p FOR VALUES IN (1) PARTITION BY foo (a)
< error
| 22023 unrecognized partitioning strategy "foo"
| position: 74
> exec
| SELECT 1/0;
| CREATE SCHEMA s CREATE TABLE t (a int) PARTITION BY foo (a)
< error
| 22023 unrecognized partitioning strategy "foo"
| position: 65
> exec
| SELECT 1/0;
| CREATE ASSERTION a CHECK (true)
< error
| 0A000 CREATE ASSERTION is not yet implemented
| position: 13
> exec
| SELECT 1/0;
|   CREATE /* c */ ASSERTION a CHECK (true)
< error
| 0A000 CREATE ASSERTION is not yet implemented
| position: 15
> exec
| SELECT 1/0;
| CREATE ASSERTION s.a CHECK (true) DEFERRABLE INITIALLY DEFERRED
< error
| 0A000 CREATE ASSERTION is not yet implemented
| position: 13
> exec
| SELECT 1/0;
| CREATE ASSERTION a CHECK (true) NOT VALID zzz
< error
| 0A000 CREATE ASSERTION is not yet implemented
| position: 13
> exec
| SELECT 1/0;
| CREATE ASSERTION a CHECK (true) NOT zzz
< error
| 42601 syntax error at or near "zzz"
| position: 49
> exec
| SELECT 1/0;
| CREATE ASSERTION a CHECK (true) DEFERRABLE NOT DEFERRABLE
< error
| 42601 conflicting constraint properties
| position: 56
> exec
| SELECT 1/0;
| CREATE ASSERTION a CHECK (true) INITIALLY DEFERRED NOT DEFERRABLE
< error
| 42601 constraint declared INITIALLY DEFERRED must be DEFERRABLE
| position: 64
> exec
| SELECT 1/0;
| CREATE OR REPLACE CONSTRAINT TRIGGER a AFTER INSERT ON a FOR EACH ROW EXECUTE FUNCTION a()
< error
| 0A000 CREATE OR REPLACE CONSTRAINT TRIGGER is not supported
| position: 13
> exec
| SELECT 1/0;
| CREATE OR REPLACE CONSTRAINT TRIGGER a AFTER INSERT ON a FOR EACH ROW EXECUTE FUNCTION a() zzz
< error
| 0A000 CREATE OR REPLACE CONSTRAINT TRIGGER is not supported
| position: 13
> exec
| SELECT 1/0;
| CREATE OR REPLACE CONSTRAINT TRIGGER a AFTER INSERT ON a DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE PROCEDURE a()
< error
| 0A000 CREATE OR REPLACE CONSTRAINT TRIGGER is not supported
| position: 13
> exec
| SELECT 1/0;
| CREATE SCHEMA s CREATE OR REPLACE CONSTRAINT TRIGGER a AFTER INSERT ON a FOR EACH ROW EXECUTE FUNCTION a()
< error
| 0A000 CREATE OR REPLACE CONSTRAINT TRIGGER is not supported
| position: 29
> exec
| SELECT 1/0;
| CREATE OR REPLACE TRIGGER a AFTER INSERT ON a FOR EACH ROW EXECUTE FUNCTION a()
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| SELECT JSON_ARRAYAGG(a FORMAT JSON ENCODING "UTF8")
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| SELECT JSON_ARRAYAGG(a FORMAT JSON ENCODING utf16)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| SELECT JSON_ARRAYAGG(a FORMAT JSON ENCODING a zzz)
< error
| 22023 unrecognized JSON encoding: a
| position: 57
> exec
| SELECT 1/0;
| SELECT JSON_ARRAYAGG(a FORMAT JSON ENCODING U&"\0061")
< error
| 22023 unrecognized JSON encoding: a
| position: 57
> exec
| SELECT 1/0;
| SELECT JSON_ARRAYAGG(a FORMAT JSON ENCODING ÿ)
< error
| 22023 unrecognized JSON encoding: ÿ
| position: 57
> exec
| SELECT 1/0;
| SELECT JSON_OBJECT('a' : 1 FORMAT JSON ENCODING latin1)
< error
| 22023 unrecognized JSON encoding: latin1
| position: 61
> exec
| SELECT 1/0;
| SELECT JSON_OBJECT('a' : 1 RETURNING bytea FORMAT JSON ENCODING latin1)
< error
| 22023 unrecognized JSON encoding: latin1
| position: 77
> exec
| SELECT 1/0;
| SELECT JSON_ARRAY(1 FORMAT JSON ENCODING latin1)
< error
| 22023 unrecognized JSON encoding: latin1
| position: 54
> exec
| SELECT 1/0;
| SELECT JSON_ARRAY(1 RETURNING bytea FORMAT JSON ENCODING foo)
< error
| 22023 unrecognized JSON encoding: foo
| position: 70
> exec
| SELECT 1/0;
| SELECT JSON('{}' FORMAT JSON ENCODING foo)
< error
| 22023 unrecognized JSON encoding: foo
| position: 51
> exec
| SELECT 1/0;
| SELECT JSON_SERIALIZE('{}' RETURNING bytea FORMAT JSON ENCODING foo)
< error
| 22023 unrecognized JSON encoding: foo
| position: 77
> exec
| SELECT 1/0;
| SELECT JSON_QUERY('{}', '$' RETURNING bytea FORMAT JSON ENCODING foo)
< error
| 22023 unrecognized JSON encoding: foo
| position: 78
> exec
| SELECT 1/0;
| SELECT JSON_VALUE('{}' FORMAT JSON ENCODING foo, '$')
< error
| 22023 unrecognized JSON encoding: foo
| position: 57
> exec
| SELECT 1/0;
| SELECT * FROM JSON_TABLE('{}' FORMAT JSON ENCODING foo, '$' COLUMNS (a int))
< error
| 22023 unrecognized JSON encoding: foo
| position: 64
> exec
| SELECT 1/0;
| SELECT * FROM JSON_TABLE('{}', '$' COLUMNS (a bytea FORMAT JSON ENCODING foo PATH '$'))
< error
| 22023 unrecognized JSON encoding: foo
| position: 86
> exec
| SELECT 1/0;
| SELECT JSON_OBJECTAGG('a' : 1 FORMAT JSON ENCODING foo)
< error
| 22023 unrecognized JSON encoding: foo
| position: 64
