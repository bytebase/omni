-- pin: parser postgres:18.7-alpine sha256:75dcac3dfb1cd01ca3536910bbc84128759362f8b118bf8c55b38a94f68f3b73 REL_18_7

== TestTemporalConstraintsMatchPG parser#1
> exec
| SELECT 1/0;
| CREATE TABLE t (a int, b daterange, PRIMARY KEY (a, b WITHOUT OVERLAPS))
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE t (a int, b daterange, UNIQUE (a, b WITHOUT OVERLAPS))
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE t (a int, b daterange, UNIQUE NULLS NOT DISTINCT (a, b WITHOUT OVERLAPS) INCLUDE (a) WITH (fillfactor=1) USING INDEX TABLESPACE x DEFERRABLE)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE t (a int, b daterange, CONSTRAINT c PRIMARY KEY (b WITHOUT OVERLAPS))
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ALTER TABLE t ADD PRIMARY KEY (a, b WITHOUT OVERLAPS)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ALTER TABLE ONLY t ADD CONSTRAINT c UNIQUE (a, b WITHOUT OVERLAPS), ADD PRIMARY KEY (a, b WITHOUT OVERLAPS)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE t PARTITION OF p (PRIMARY KEY (a, b WITHOUT OVERLAPS)) DEFAULT
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE t OF ty (UNIQUE (a, b WITHOUT OVERLAPS))
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE FOREIGN TABLE t (a int, b daterange, UNIQUE (a, b WITHOUT OVERLAPS)) SERVER s
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE SCHEMA s CREATE TABLE t (a int, b daterange, UNIQUE (a, b WITHOUT OVERLAPS))
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE t (a int, b daterange, PRIMARY KEY (a, without))
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE t (a int, b daterange, PRIMARY KEY (without WITHOUT OVERLAPS))
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE t (a int, b daterange, PRIMARY KEY (a WITHOUT OVERLAPS, b))
< error
| 42601 syntax error at or near ","
| position: 80
> exec
| SELECT 1/0;
| CREATE TABLE t (a int, b daterange, PRIMARY KEY (a, b WITHOUT OVERLAPS, c))
< error
| 42601 syntax error at or near ","
| position: 83
> exec
| SELECT 1/0;
| CREATE TABLE t (a int, b daterange, PRIMARY KEY (a, b WITHOUT OVERLAPS WITHOUT OVERLAPS))
< error
| 42601 syntax error at or near "WITHOUT"
| position: 84
> exec
| SELECT 1/0;
| CREATE TABLE t (a int, b daterange, PRIMARY KEY (a, b WITHOUT))
< error
| 42601 syntax error at or near ")"
| position: 74
> exec
| SELECT 1/0;
| CREATE TABLE t (a int, b daterange, PRIMARY KEY (a, b OVERLAPS))
< error
| 42601 syntax error at or near "OVERLAPS"
| position: 67
> exec
| SELECT 1/0;
| CREATE TABLE t (a int, b daterange, PRIMARY KEY (WITHOUT OVERLAPS))
< error
| 42601 syntax error at or near "OVERLAPS"
| position: 70
> exec
| SELECT 1/0;
| CREATE TABLE t (a int, b daterange, PRIMARY KEY (a, overlaps))
< error
| 42601 syntax error at or near "overlaps"
| position: 65
> exec
| SELECT 1/0;
| ALTER TABLE t ADD UNIQUE (a WITHOUT OVERLAPS
< error
| 42601 syntax error at end of input
| position: 57
> exec
| SELECT 1/0;
| CREATE TABLE t (a int, b daterange, PRIMARY KEY (a, b WITHOUT TIME ZONE))
< error
| 42601 syntax error at or near "WITHOUT"
| position: 67
> exec
| SELECT 1/0;
| CREATE TABLE t (a int PRIMARY KEY (a WITHOUT OVERLAPS))
< error
| 42601 syntax error at or near "("
| position: 47
> exec
| SELECT 1/0;
| CREATE TABLE t (a int, b daterange, EXCLUDE USING gist (a WITH =, b WITHOUT OVERLAPS))
< error
| 42601 syntax error at or near "OVERLAPS"
| position: 89
> exec
| SELECT 1/0;
| CREATE TABLE t (a int, b daterange, PRIMARY KEY USING INDEX i WITHOUT OVERLAPS)
< error
| 42601 syntax error at or near "WITHOUT"
| position: 75
> exec
| SELECT 1/0;
| CREATE TABLE t (a int, b daterange, FOREIGN KEY (a, PERIOD b WITHOUT OVERLAPS) REFERENCES p)
< error
| 42601 syntax error at or near "WITHOUT"
| position: 74
> exec
| SELECT 1/0;
| ALTER TABLE t ADD CONSTRAINT c UNIQUE (a, b WITHOUT OVERLAPS) NOT VALID
< error
| 0A000 UNIQUE constraints cannot be marked NOT VALID
| position: 75
> exec
| SELECT 1/0;
| ALTER TABLE t ADD CONSTRAINT c UNIQUE (a, b WITHOUT OVERLAPS) NOT ENFORCED
< error
| 0A000 UNIQUE constraints cannot be marked NOT ENFORCED
| position: 75
> exec
| SELECT 1/0;
| CREATE TABLE t (a int, b daterange, FOREIGN KEY (a, PERIOD b) REFERENCES p (a, PERIOD b))
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE t (a int, b daterange, FOREIGN KEY (a, PERIOD b) REFERENCES p)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE t (a int, b daterange, FOREIGN KEY (a, b) REFERENCES p (a, PERIOD b))
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE t (a int, b daterange, FOREIGN KEY (a, PERIOD b) REFERENCES p (a, PERIOD b) MATCH FULL ON DELETE CASCADE DEFERRABLE NOT VALID)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ALTER TABLE t ADD FOREIGN KEY (a, PERIOD b) REFERENCES p (a, PERIOD b) NOT ENFORCED
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| ALTER TABLE t ADD CONSTRAINT c FOREIGN KEY (a, PERIOD b) REFERENCES p ON DELETE SET NULL (a)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE t (a int, b daterange, FOREIGN KEY (a, PERIOD "b") REFERENCES p)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE t (a int, b daterange, FOREIGN KEY (a, PERIOD between) REFERENCES p)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE t (a int, b daterange, FOREIGN KEY (period) REFERENCES p)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE t (a int, b daterange, FOREIGN KEY (a, period) REFERENCES p (a, period))
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE t (a int, b daterange, FOREIGN KEY (a, period, PERIOD b) REFERENCES p)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE t (a int, b daterange, FOREIGN KEY (a, PERIOD period) REFERENCES p)
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE t (a int, b daterange, FOREIGN KEY (a, PERIOD) REFERENCES p (a, PERIOD))
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE t (a int, b daterange, FOREIGN KEY (a, PERIOD b) REFERENCES p (a, PERIOD))
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| CREATE TABLE t (a int, b daterange, FOREIGN KEY (PERIOD b) REFERENCES p)
< error
| 42601 syntax error at or near "b"
| position: 69
> exec
| SELECT 1/0;
| CREATE TABLE t (a int, b daterange, FOREIGN KEY (a, PERIOD b) REFERENCES p (PERIOD b))
< error
| 42601 syntax error at or near "b"
| position: 96
> exec
| SELECT 1/0;
| CREATE TABLE t (a int, b daterange, FOREIGN KEY (a, PERIOD b) REFERENCES p (a PERIOD b))
< error
| 42601 syntax error at or near "PERIOD"
| position: 91
> exec
| SELECT 1/0;
| CREATE TABLE t (a int, b daterange, FOREIGN KEY (a, PERIOD b, c) REFERENCES p)
< error
| 42601 syntax error at or near ","
| position: 73
> exec
| SELECT 1/0;
| CREATE TABLE t (a int, b daterange, FOREIGN KEY (a, PERIOD) REFERENCES p (a, PERIOD b, c))
< error
| 42601 syntax error at or near ","
| position: 98
> exec
| SELECT 1/0;
| CREATE TABLE t (a int, b daterange, FOREIGN KEY (a, PERIOD PERIOD b) REFERENCES p)
< error
| 42601 syntax error at or near "b"
| position: 79
> exec
| SELECT 1/0;
| CREATE TABLE t (a int, b daterange, FOREIGN KEY (a, PERIOD left) REFERENCES p)
< error
| 42601 syntax error at or near "left"
| position: 72
> exec
| SELECT 1/0;
| CREATE TABLE t (a int, b daterange, FOREIGN KEY (a, PERIOD select) REFERENCES p)
< error
| 42601 syntax error at or near "select"
| position: 72
> exec
| SELECT 1/0;
| CREATE TABLE t (a int, b daterange, FOREIGN KEY (a, PERIOD 1) REFERENCES p)
< error
| 42601 syntax error at or near "1"
| position: 72
> exec
| SELECT 1/0;
| CREATE TABLE t (a int, b daterange, FOREIGN KEY (a, PERIOD b) REFERENCES p (a, PERIOD b zzz))
< error
| 42601 syntax error at or near "zzz"
| position: 101
> exec
| SELECT 1/0;
| CREATE TABLE t (a int, b daterange, FOREIGN KEY (a, PERIOD b) REFERENCES p (a,))
< error
| 42601 syntax error at or near ")"
| position: 91
> exec
| SELECT 1/0;
| ALTER TABLE t ADD FOREIGN KEY (a, PERIOD
< error
| 42601 syntax error at end of input
| position: 53
> exec
| SELECT 1/0;
| CREATE TABLE t (a int, b daterange REFERENCES p (a, PERIOD b))
< error
| 42601 syntax error at or near "b"
| position: 72
> exec
| SELECT 1/0;
| CREATE TABLE t (a int, b daterange, UNIQUE (a, PERIOD b))
< error
| 42601 syntax error at or near "b"
| position: 67
