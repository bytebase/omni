-- pin: pg12 postgres:12.22-alpine sha256:7c8f4870583184ebadf7f17a6513620aac5f365a7938dc6a6911c1d5df2f481a REL_12_22
-- pin: pg18 postgres:18.7-alpine sha256:75dcac3dfb1cd01ca3536910bbc84128759362f8b118bf8c55b38a94f68f3b73 REL_18_7

== TestIndexOnOnlyValidity/pg12 pg12#1
> exec
| BEGIN
< ok 0 -
> exec
| CREATE SCHEMA iov
< ok 0 -
> exec
| CREATE TABLE iov.p (a int, k int) PARTITION BY LIST (k)
< ok 0 -
> exec
| CREATE TABLE iov.p1 PARTITION OF iov.p FOR VALUES IN (1)
< ok 0 -
> exec
| CREATE TABLE iov.p2 PARTITION OF iov.p FOR VALUES IN (2) PARTITION BY LIST (a)
< ok 0 -
> exec
| CREATE TABLE iov.p2a PARTITION OF iov.p2 FOR VALUES IN (1)
< ok 0 -
> exec
| CREATE TABLE iov.e (a int, k int) PARTITION BY LIST (k)
< ok 0 -
> exec
| CREATE INDEX ie ON ONLY iov.e (a)
< ok 0 -
> exec
| CREATE INDEX ip ON ONLY iov.p (a)
< ok 0 -
> exec
| CREATE INDEX ip1 ON iov.p1 (a)
< ok 0 -
> exec
| CREATE INDEX ip2 ON ONLY iov.p2 (a)
< ok 0 -
> exec
| CREATE INDEX ip2a ON iov.p2a (a)
< ok 0 -
> query
| SELECT c.relname, i.indisvalid FROM pg_index i JOIN pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'iov'::regnamespace ORDER BY c.relname
< result
< column "relname" "NAME"
< column "indisvalid" "BOOL"
< row
: string
| ie
: bool true
< row
: string
| ip
: bool false
< row
: string
| ip1
: bool true
< row
: string
| ip2
: bool false
< row
: string
| ip2a
: bool true
> exec
| ALTER INDEX iov.ip ATTACH PARTITION iov.ip1
< ok 0 -
> query
| SELECT c.relname, i.indisvalid FROM pg_index i JOIN pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'iov'::regnamespace ORDER BY c.relname
< result
< column "relname" "NAME"
< column "indisvalid" "BOOL"
< row
: string
| ie
: bool true
< row
: string
| ip
: bool false
< row
: string
| ip1
: bool true
< row
: string
| ip2
: bool false
< row
: string
| ip2a
: bool true
> exec
| ALTER INDEX iov.ip ATTACH PARTITION iov.ip2
< ok 0 -
> query
| SELECT c.relname, i.indisvalid FROM pg_index i JOIN pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'iov'::regnamespace ORDER BY c.relname
< result
< column "relname" "NAME"
< column "indisvalid" "BOOL"
< row
: string
| ie
: bool true
< row
: string
| ip
: bool false
< row
: string
| ip1
: bool true
< row
: string
| ip2
: bool false
< row
: string
| ip2a
: bool true
> exec
| ALTER INDEX iov.ip2 ATTACH PARTITION iov.ip2a
< ok 0 -
> query
| SELECT c.relname, i.indisvalid FROM pg_index i JOIN pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'iov'::regnamespace ORDER BY c.relname
< result
< column "relname" "NAME"
< column "indisvalid" "BOOL"
< row
: string
| ie
: bool true
< row
: string
| ip
: bool true
< row
: string
| ip1
: bool true
< row
: string
| ip2
: bool true
< row
: string
| ip2a
: bool true
> exec
| CREATE TABLE iov.p3 PARTITION OF iov.p FOR VALUES IN (3)
< ok 0 -
> query
| SELECT c.relname, i.indisvalid FROM pg_index i JOIN pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'iov'::regnamespace ORDER BY c.relname
< result
< column "relname" "NAME"
< column "indisvalid" "BOOL"
< row
: string
| ie
: bool true
< row
: string
| ip
: bool true
< row
: string
| ip1
: bool true
< row
: string
| ip2
: bool true
< row
: string
| ip2a
: bool true
< row
: string
| p3_a_idx
: bool true
> exec
| ROLLBACK
< ok 0 -

== TestIndexOnOnlyValidity/pg18 pg18#1
> exec
| BEGIN
< ok 0 -
> exec
| CREATE SCHEMA iov
< ok 0 -
> exec
| CREATE TABLE iov.p (a int, k int) PARTITION BY LIST (k)
< ok 0 -
> exec
| CREATE TABLE iov.p1 PARTITION OF iov.p FOR VALUES IN (1)
< ok 0 -
> exec
| CREATE TABLE iov.p2 PARTITION OF iov.p FOR VALUES IN (2) PARTITION BY LIST (a)
< ok 0 -
> exec
| CREATE TABLE iov.p2a PARTITION OF iov.p2 FOR VALUES IN (1)
< ok 0 -
> exec
| CREATE TABLE iov.e (a int, k int) PARTITION BY LIST (k)
< ok 0 -
> exec
| CREATE INDEX ie ON ONLY iov.e (a)
< ok 0 -
> exec
| CREATE INDEX ip ON ONLY iov.p (a)
< ok 0 -
> exec
| CREATE INDEX ip1 ON iov.p1 (a)
< ok 0 -
> exec
| CREATE INDEX ip2 ON ONLY iov.p2 (a)
< ok 0 -
> exec
| CREATE INDEX ip2a ON iov.p2a (a)
< ok 0 -
> query
| SELECT c.relname, i.indisvalid FROM pg_index i JOIN pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'iov'::regnamespace ORDER BY c.relname
< result
< column "relname" "NAME"
< column "indisvalid" "BOOL"
< row
: string
| ie
: bool true
< row
: string
| ip
: bool false
< row
: string
| ip1
: bool true
< row
: string
| ip2
: bool false
< row
: string
| ip2a
: bool true
> exec
| ALTER INDEX iov.ip ATTACH PARTITION iov.ip1
< ok 0 -
> query
| SELECT c.relname, i.indisvalid FROM pg_index i JOIN pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'iov'::regnamespace ORDER BY c.relname
< result
< column "relname" "NAME"
< column "indisvalid" "BOOL"
< row
: string
| ie
: bool true
< row
: string
| ip
: bool false
< row
: string
| ip1
: bool true
< row
: string
| ip2
: bool false
< row
: string
| ip2a
: bool true
> exec
| ALTER INDEX iov.ip ATTACH PARTITION iov.ip2
< ok 0 -
> query
| SELECT c.relname, i.indisvalid FROM pg_index i JOIN pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'iov'::regnamespace ORDER BY c.relname
< result
< column "relname" "NAME"
< column "indisvalid" "BOOL"
< row
: string
| ie
: bool true
< row
: string
| ip
: bool false
< row
: string
| ip1
: bool true
< row
: string
| ip2
: bool false
< row
: string
| ip2a
: bool true
> exec
| ALTER INDEX iov.ip2 ATTACH PARTITION iov.ip2a
< ok 0 -
> query
| SELECT c.relname, i.indisvalid FROM pg_index i JOIN pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'iov'::regnamespace ORDER BY c.relname
< result
< column "relname" "NAME"
< column "indisvalid" "BOOL"
< row
: string
| ie
: bool true
< row
: string
| ip
: bool true
< row
: string
| ip1
: bool true
< row
: string
| ip2
: bool true
< row
: string
| ip2a
: bool true
> exec
| CREATE TABLE iov.p3 PARTITION OF iov.p FOR VALUES IN (3)
< ok 0 -
> query
| SELECT c.relname, i.indisvalid FROM pg_index i JOIN pg_class c ON c.oid = i.indexrelid
| WHERE c.relnamespace = 'iov'::regnamespace ORDER BY c.relname
< result
< column "relname" "NAME"
< column "indisvalid" "BOOL"
< row
: string
| ie
: bool true
< row
: string
| ip
: bool true
< row
: string
| ip1
: bool true
< row
: string
| ip2
: bool true
< row
: string
| ip2a
: bool true
< row
: string
| p3_a_idx
: bool true
> exec
| ROLLBACK
< ok 0 -
