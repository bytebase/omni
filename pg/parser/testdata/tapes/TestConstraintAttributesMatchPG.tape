-- pin: parser postgres:18.7-alpine sha256:75dcac3dfb1cd01ca3536910bbc84128759362f8b118bf8c55b38a94f68f3b73 REL_18_7

== TestConstraintAttributesMatchPG parser#1
> exec
| SELECT 1/0;
| CREATE TABLE n (id int, PRIMARY KEY (id) NOT VALID)
< error
| 0A000 PRIMARY KEY constraints cannot be marked NOT VALID
| position: 54
> exec
| SELECT 1/0;
| CREATE TABLE n (id int, PRIMARY KEY (id) NO INHERIT)
< error
| 0A000 PRIMARY KEY constraints cannot be marked NO INHERIT
| position: 54
> exec
| SELECT 1/0;
| CREATE TABLE n (id int, PRIMARY KEY (id) DEFERRABLE INITIALLY DEFERRED)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ALTER TABLE t ADD CONSTRAINT k PRIMARY KEY USING INDEX i NOT VALID
< error
| 0A000 PRIMARY KEY constraints cannot be marked NOT VALID
| position: 70
> exec
| SELECT 1/0;
| CREATE TABLE n (id int, UNIQUE (id) NOT VALID)
< error
| 0A000 UNIQUE constraints cannot be marked NOT VALID
| position: 49
> exec
| SELECT 1/0;
| ALTER TABLE t ADD CONSTRAINT k UNIQUE USING INDEX i NO INHERIT
< error
| 0A000 UNIQUE constraints cannot be marked NO INHERIT
| position: 65
> exec
| SELECT 1/0;
| CREATE TABLE n (id int, UNIQUE (id) DEFERRABLE)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE n (id int, EXCLUDE (id WITH =) NOT VALID)
< error
| 0A000 EXCLUDE constraints cannot be marked NOT VALID
| position: 57
> exec
| SELECT 1/0;
| CREATE TABLE n (id int, EXCLUDE (id WITH =) NO INHERIT)
< error
| 0A000 EXCLUDE constraints cannot be marked NO INHERIT
| position: 57
> exec
| SELECT 1/0;
| CREATE TABLE n (id int, EXCLUDE (id WITH =) INITIALLY DEFERRED)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE n (id int, CHECK (id > 0) DEFERRABLE)
< error
| 0A000 CHECK constraints cannot be marked DEFERRABLE
| position: 52
> exec
| SELECT 1/0;
| CREATE TABLE n (id int, CHECK (id > 0) INITIALLY DEFERRED)
< error
| 0A000 CHECK constraints cannot be marked DEFERRABLE
| position: 52
> exec
| SELECT 1/0;
| CREATE TABLE n (id int, CHECK (id > 0) NOT VALID NO INHERIT)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE n (id int, CHECK (id > 0) NOT DEFERRABLE INITIALLY IMMEDIATE)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE n (id int, FOREIGN KEY (id) REFERENCES t NO INHERIT)
< error
| 0A000 FOREIGN KEY constraints cannot be marked NO INHERIT
| position: 67
> exec
| SELECT 1/0;
| CREATE TABLE n (id int, FOREIGN KEY (id) REFERENCES t NOT VALID DEFERRABLE)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ALTER TABLE t ADD CONSTRAINT x CHECK (x > 0) DEFERRABLE
< error
| 0A000 CHECK constraints cannot be marked DEFERRABLE
| position: 58
> exec
| SELECT 1/0;
| ALTER TABLE t ADD CONSTRAINT x PRIMARY KEY (x) NOT VALID
< error
| 0A000 PRIMARY KEY constraints cannot be marked NOT VALID
| position: 60
> exec
| SELECT 1/0;
| ALTER TABLE t ADD CONSTRAINT x FOREIGN KEY (x) REFERENCES p NOT VALID
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE n OF ty (PRIMARY KEY (id) NOT VALID)
< error
| 0A000 PRIMARY KEY constraints cannot be marked NOT VALID
| position: 52
> exec
| SELECT 1/0;
| CREATE TABLE n PARTITION OF t (CHECK (id > 0) DEFERRABLE) DEFAULT
< error
| 0A000 CHECK constraints cannot be marked DEFERRABLE
| position: 59
> exec
| SELECT 1/0;
| CREATE FOREIGN TABLE n (id int, CHECK (id > 0) DEFERRABLE) SERVER s
< error
| 0A000 CHECK constraints cannot be marked DEFERRABLE
| position: 60
> exec
| SELECT 1/0;
| CREATE TABLE n (id int, PRIMARY KEY (id) NOT DEFERRABLE INITIALLY DEFERRED)
< error
| 42601 constraint declared INITIALLY DEFERRED must be DEFERRABLE
| position: 69
> exec
| SELECT 1/0;
| CREATE TABLE n (id int, PRIMARY KEY (id) DEFERRABLE NOT DEFERRABLE)
< error
| 42601 conflicting constraint properties
| position: 65
> exec
| SELECT 1/0;
| CREATE TABLE n (id int, PRIMARY KEY (id) INITIALLY IMMEDIATE INITIALLY DEFERRED)
< error
| 42601 conflicting constraint properties
| position: 74
> exec
| SELECT 1/0;
| CREATE TABLE n (id int, PRIMARY KEY (id) DEFERRABLE DEFERRABLE)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE n (id int, PRIMARY KEY (id) INITIALLY)
< error
| 42601 syntax error at or near ")"
| position: 63
> exec
| SELECT 1/0;
| ALTER TABLE t ALTER CONSTRAINT c DEFERRABLE INITIALLY DEFERRED
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ALTER TABLE t ALTER CONSTRAINT c NOT VALID
< error
| 0A000 constraints cannot be altered to be NOT VALID
| position: 46
> exec
| SELECT 1/0;
| ALTER TABLE t ALTER CONSTRAINT c NO INHERIT
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE CONSTRAINT TRIGGER tr AFTER INSERT ON t DEFERRABLE FOR EACH ROW EXECUTE FUNCTION f()
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE CONSTRAINT TRIGGER tr AFTER INSERT ON t NOT VALID FOR EACH ROW EXECUTE FUNCTION f()
< error
| 0A000 TRIGGER constraints cannot be marked NOT VALID
| position: 60
> exec
| SELECT 1/0;
| CREATE CONSTRAINT TRIGGER tr AFTER INSERT ON t NO INHERIT FOR EACH ROW EXECUTE FUNCTION f()
< error
| 0A000 TRIGGER constraints cannot be marked NO INHERIT
| position: 60
> exec
| SELECT 1/0;
| ALTER DOMAIN d ADD CONSTRAINT c CHECK (VALUE > 0) NOT VALID NO INHERIT
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ALTER DOMAIN d ADD CONSTRAINT c CHECK (VALUE > 0) DEFERRABLE
< error
| 0A000 CHECK constraints cannot be marked DEFERRABLE
| position: 63
> exec
| SELECT 1/0;
| ALTER DOMAIN d ADD CONSTRAINT c NOT NULL NO INHERIT
< error
| 0A000 NOT NULL constraints cannot be marked NO INHERIT
| position: 54
> exec
| SELECT 1/0;
| ALTER DOMAIN d ADD CONSTRAINT c NOT NULL NOT VALID
< error
| 0A000 NOT NULL constraints cannot be marked NOT VALID
| position: 54
> exec
| SELECT 1/0;
| ALTER DOMAIN d ADD CONSTRAINT c NOT NULL DEFERRABLE
< error
| 0A000 NOT NULL constraints cannot be marked DEFERRABLE
| position: 54
> exec
| SELECT 1/0;
| CREATE TABLE n (id int REFERENCES t DEFERRABLE INITIALLY DEFERRED)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE n (id int REFERENCES t NOT VALID)
< error
| 42601 syntax error at or near "VALID"
| position: 53
> exec
| SELECT 1/0;
| CREATE TABLE n (id int REFERENCES t DEFERRABLE NOT VALID)
< error
| 42601 syntax error at or near "VALID"
| position: 64
> exec
| SELECT 1/0;
| CREATE TABLE n (id int REFERENCES t NO INHERIT)
< error
| 42601 syntax error at or near "NO"
| position: 49
> exec
| SELECT 1/0;
| CREATE TABLE n (id int CHECK (id > 0) NO INHERIT)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE n (id int CHECK (id > 0) NOT VALID)
< error
| 42601 syntax error at or near "VALID"
| position: 55
> exec
| SELECT 1/0;
| CREATE TABLE n (id int NOT VALID)
< error
| 42601 syntax error at or near "VALID"
| position: 40
> exec
| SELECT 1/0;
| ALTER TABLE t ADD COLUMN id int REFERENCES t NOT VALID
< error
| 42601 syntax error at or near "VALID"
| position: 62
> exec
| SELECT 1/0;
| CREATE TABLE n OF ty (id WITH OPTIONS NOT VALID)
< error
| 42601 syntax error at or near "VALID"
| position: 55
> exec
| SELECT 1/0;
| CREATE DOMAIN d AS int CHECK (VALUE > 0) NOT VALID
< error
| 42601 syntax error at or near "VALID"
| position: 58
> exec
| SELECT 1/0;
| CREATE DOMAIN d AS int NOT NULL NO INHERIT
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE n (id int, CHECK (id > 0) NOT ENFORCED)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE n (id int, CHECK (id > 0) ENFORCED NOT VALID NO INHERIT)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE n (id int, CHECK (id > 0) ENFORCED ENFORCED)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE n (id int, CHECK (id > 0) NOT ENFORCED ENFORCED)
< error
| 42601 conflicting constraint properties
| position: 65
> exec
| SELECT 1/0;
| CREATE TABLE n (id int, CHECK (id > 0) ENFORCED NOT ENFORCED)
< error
| 42601 conflicting constraint properties
| position: 61
> exec
| SELECT 1/0;
| CREATE TABLE n (id int, CHECK (id > 0) NO INHERIT NOT ENFORCED DEFERRABLE)
< error
| 0A000 CHECK constraints cannot be marked DEFERRABLE
| position: 52
> exec
| SELECT 1/0;
| CREATE TABLE n (id int, CHECK (id > 0) NOT)
< error
| 42601 syntax error at or near ")"
| position: 55
> exec
| SELECT 1/0;
| CREATE TABLE n (id int, CONSTRAINT c CHECK (id > 0) NOT ENFORCED NOT VALID)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE n (id int, FOREIGN KEY (id) REFERENCES t NOT ENFORCED DEFERRABLE)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ALTER TABLE t ADD CONSTRAINT c FOREIGN KEY (a) REFERENCES p NOT VALID NOT ENFORCED
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE n (id int, PRIMARY KEY (id) ENFORCED)
< error
| 0A000 PRIMARY KEY constraints cannot be marked ENFORCED
| position: 54
> exec
| SELECT 1/0;
| CREATE TABLE n (id int, UNIQUE (id) NOT ENFORCED)
< error
| 0A000 UNIQUE constraints cannot be marked NOT ENFORCED
| position: 49
> exec
| SELECT 1/0;
| CREATE TABLE n (id int, EXCLUDE (id WITH =) ENFORCED)
< error
| 0A000 EXCLUDE constraints cannot be marked ENFORCED
| position: 57
> exec
| SELECT 1/0;
| ALTER TABLE t ADD CONSTRAINT k UNIQUE USING INDEX i ENFORCED
< error
| 0A000 UNIQUE constraints cannot be marked ENFORCED
| position: 65
> exec
| SELECT 1/0;
| CREATE FOREIGN TABLE n (id int, CHECK (id > 0) NOT ENFORCED) SERVER s
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE n PARTITION OF t (CHECK (id > 0) NOT ENFORCED) DEFAULT
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ALTER DOMAIN d ADD CONSTRAINT c CHECK (VALUE > 0) NOT ENFORCED
< error
| 0A000 CHECK constraints cannot be marked NOT ENFORCED
| position: 63
> exec
| SELECT 1/0;
| ALTER DOMAIN d ADD CONSTRAINT c CHECK (VALUE > 0) ENFORCED
< error
| 0A000 CHECK constraints cannot be marked ENFORCED
| position: 63
> exec
| SELECT 1/0;
| ALTER DOMAIN d ADD CONSTRAINT c NOT NULL ENFORCED
< error
| 0A000 NOT NULL constraints cannot be marked ENFORCED
| position: 54
> exec
| SELECT 1/0;
| ALTER TABLE t ALTER CONSTRAINT c NOT ENFORCED
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ALTER TABLE t ALTER CONSTRAINT c ENFORCED DEFERRABLE INITIALLY DEFERRED
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ALTER TABLE t ALTER CONSTRAINT c ENFORCED NOT ENFORCED
< error
| 42601 conflicting constraint properties
| position: 55
> exec
| SELECT 1/0;
| ALTER TABLE t ALTER CONSTRAINT c NOT ENFORCED NOT VALID
< error
| 0A000 constraints cannot be altered to be NOT VALID
| position: 46
> exec
| SELECT 1/0;
| ALTER TABLE t ALTER CONSTRAINT c
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE CONSTRAINT TRIGGER tr AFTER INSERT ON t ENFORCED FOR EACH ROW EXECUTE FUNCTION f()
< error
| 0A000 TRIGGER constraints cannot be marked ENFORCED
| position: 60
> exec
| SELECT 1/0;
| CREATE CONSTRAINT TRIGGER tr AFTER INSERT ON t NOT ENFORCED FOR EACH ROW EXECUTE FUNCTION f()
< error
| 0A000 TRIGGER constraints cannot be marked NOT ENFORCED
| position: 60
> exec
| SELECT 1/0;
| CREATE TABLE n (id int CHECK (id > 0) NOT ENFORCED)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE n (id int REFERENCES t ENFORCED DEFERRABLE)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE n (id int REFERENCES t DEFERRABLE NOT ENFORCED)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE n (id int PRIMARY KEY NOT ENFORCED)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE n (id int ENFORCED ENFORCED)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ALTER TABLE t ADD COLUMN id int CHECK (id > 0) NOT ENFORCED
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE n OF ty (id WITH OPTIONS CHECK (id > 0) NOT ENFORCED)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE DOMAIN d AS int CHECK (VALUE > 0) NOT ENFORCED
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE DOMAIN d AS int ENFORCED
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE enforced (enforced int)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ALTER TABLE t ADD CONSTRAINT enforced CHECK (enforced) NOT ENFORCED
< error
| 22012 division by zero
