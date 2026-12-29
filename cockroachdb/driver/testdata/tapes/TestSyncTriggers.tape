-- pin: default cockroachdb/cockroach:v25.2.3 sha256:4a412731d1cfc5d6dea7431b7ce383b502966c9d589163d63db9e1ff7b51495a v25.2.3

== TestSyncTriggers default#1
> exec
|
| CREATE TABLE seen (id INT8 PRIMARY KEY);
| CREATE TABLE unseen (id INT8 PRIMARY KEY);
| CREATE FUNCTION f() RETURNS TRIGGER LANGUAGE PLPGSQL AS $$ BEGIN RETURN NEW; END $$;
| CREATE TRIGGER on_seen BEFORE INSERT ON seen FOR EACH ROW EXECUTE FUNCTION f();
| CREATE TRIGGER on_unseen BEFORE INSERT ON unseen FOR EACH ROW EXECUTE FUNCTION f();
| CREATE USER reads_one;
| GRANT SELECT ON seen TO reads_one;
| CREATE TABLE quoted (id INT8 PRIMARY KEY);
| CREATE TRIGGER "On Quoted" BEFORE INSERT ON quoted FOR EACH ROW EXECUTE FUNCTION f('it is');
| CREATE TRIGGER "q""r" AFTER DELETE ON quoted FOR EACH ROW WHEN ((OLD).id > 1) EXECUTE FUNCTION f();
| CREATE TRIGGER plain AFTER DELETE ON quoted FOR EACH ROW EXECUTE FUNCTION f();
| GRANT SELECT ON quoted TO reads_one;
< ok 0 -
> begin
< ok
> exec
| SET LOCAL ROLE root
< ok 0 -
> query
|
| SELECT n.nspname, c.relname, has_table_privilege(c.oid, 'SELECT, INSERT, UPDATE, DELETE')
| FROM pg_catalog.pg_class c
| JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
| WHERE c.relkind = 'r' AND n.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY n.nspname, c.relname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "has_table_privilege" "BOOL"
< row
: string
| public
: string
| quoted
: bool true
< row
: string
| public
: string
| seen
: bool true
< row
: string
| public
: string
| unseen
: bool true
> query
| SELECT * FROM (SELECT 0, trigger_name FROM [SHOW TRIGGERS FROM public.quoted] UNION ALL SELECT 1, trigger_name FROM [SHOW TRIGGERS FROM public.seen] UNION ALL SELECT 2, trigger_name FROM [SHOW TRIGGERS FROM public.unseen]) AS shown (i, value) ORDER BY i, value;
< result
< column "i" "INT8"
< column "value" "TEXT"
< row
: int64 0
: string
| "On Quoted"
< row
: int64 0
: string
| "q""r"
< row
: int64 0
: string
| plain
< row
: int64 1
: string
| on_seen
< row
: int64 2
: string
| on_unseen
> query
| SELECT * FROM (SELECT 0, create_statement FROM [SHOW CREATE TRIGGER plain ON public.quoted] UNION ALL SELECT 1, create_statement FROM [SHOW CREATE TRIGGER on_seen ON public.seen] UNION ALL SELECT 2, create_statement FROM [SHOW CREATE TRIGGER on_unseen ON public.unseen]) AS shown (i, value) ORDER BY i, value;
< result
< column "i" "INT8"
< column "value" "TEXT"
< row
: int64 0
: string
| CREATE TRIGGER plain AFTER DELETE ON omni_testsynctriggers.public.quoted FOR EACH ROW EXECUTE FUNCTION omni_testsynctriggers.public.f()
< row
: int64 1
: string
| CREATE TRIGGER on_seen BEFORE INSERT ON omni_testsynctriggers.public.seen FOR EACH ROW EXECUTE FUNCTION omni_testsynctriggers.public.f()
< row
: int64 2
: string
| CREATE TRIGGER on_unseen BEFORE INSERT ON omni_testsynctriggers.public.unseen FOR EACH ROW EXECUTE FUNCTION omni_testsynctriggers.public.f()
> query
|
| SELECT n.nspname, c.relname, t.trigger::STRING, fn.nspname, f.proname
| FROM (
| 	SELECT id, jsonb_array_elements(descriptor->'table'->'triggers') AS trigger
| 	FROM crdb_internal.kv_catalog_descriptor
| 	WHERE descriptor->'table'->'triggers' IS NOT NULL
| ) t
| JOIN pg_catalog.pg_class c ON c.oid::INT8 = t.id
| JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
| JOIN pg_catalog.pg_proc f ON f.oid::INT8 = (t.trigger->>'funcId')::INT8 + 100000
| JOIN pg_catalog.pg_namespace fn ON fn.oid = f.pronamespace
| WHERE n.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY n.nspname, c.relname, (t.trigger->>'id')::INT8;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "trigger" "TEXT"
< column "nspname" "NAME"
< column "proname" "NAME"
< row
: string
| public
: string
| quoted
: string
| {"actionTime": "BEFORE", "dependsOnRoutines": [108], "enabled": true, "events": [{"type": "INSERT"}], "forEachRow": true, "funcArgs": ["it is"], "funcBody": "BEGIN\nRETURN new;\nEND;\n", "funcId": 108, "id": 1, "name": "On Quoted"}
: string
| public
: string
| f
< row
: string
| public
: string
| quoted
: string
| {"actionTime": "AFTER", "dependsOnRoutines": [108], "enabled": true, "events": [{"type": "DELETE"}], "forEachRow": true, "funcBody": "BEGIN\nRETURN new;\nEND;\n", "funcId": 108, "id": 2, "name": "q\"r", "whenExpr": "((old).id > 1)"}
: string
| public
: string
| f
< row
: string
| public
: string
| quoted
: string
| {"actionTime": "AFTER", "dependsOnRoutines": [108], "enabled": true, "events": [{"type": "DELETE"}], "forEachRow": true, "funcBody": "BEGIN\nRETURN new;\nEND;\n", "funcId": 108, "id": 3, "name": "plain"}
: string
| public
: string
| f
< row
: string
| public
: string
| seen
: string
| {"actionTime": "BEFORE", "dependsOnRoutines": [108], "enabled": true, "events": [{"type": "INSERT"}], "forEachRow": true, "funcBody": "BEGIN\nRETURN new;\nEND;\n", "funcId": 108, "id": 1, "name": "on_seen"}
: string
| public
: string
| f
< row
: string
| public
: string
| unseen
: string
| {"actionTime": "BEFORE", "dependsOnRoutines": [108], "enabled": true, "events": [{"type": "INSERT"}], "forEachRow": true, "funcBody": "BEGIN\nRETURN new;\nEND;\n", "funcId": 108, "id": 1, "name": "on_unseen"}
: string
| public
: string
| f
> rollback
< ok
> begin
< ok
> exec
| SET LOCAL ROLE reads_one
< ok 0 -
> query
|
| SELECT n.nspname, c.relname, has_table_privilege(c.oid, 'SELECT, INSERT, UPDATE, DELETE')
| FROM pg_catalog.pg_class c
| JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
| WHERE c.relkind = 'r' AND n.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY n.nspname, c.relname;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "has_table_privilege" "BOOL"
< row
: string
| public
: string
| quoted
: bool true
< row
: string
| public
: string
| seen
: bool true
< row
: string
| public
: string
| unseen
: bool false
> query
| SELECT * FROM (SELECT 0, trigger_name FROM [SHOW TRIGGERS FROM public.quoted] UNION ALL SELECT 1, trigger_name FROM [SHOW TRIGGERS FROM public.seen]) AS shown (i, value) ORDER BY i, value;
< result
< column "i" "INT8"
< column "value" "TEXT"
< row
: int64 0
: string
| "On Quoted"
< row
: int64 0
: string
| "q""r"
< row
: int64 0
: string
| plain
< row
: int64 1
: string
| on_seen
> query
| SELECT * FROM (SELECT 0, create_statement FROM [SHOW CREATE TRIGGER plain ON public.quoted] UNION ALL SELECT 1, create_statement FROM [SHOW CREATE TRIGGER on_seen ON public.seen]) AS shown (i, value) ORDER BY i, value;
< result
< column "i" "INT8"
< column "value" "TEXT"
< row
: int64 0
: string
| CREATE TRIGGER plain AFTER DELETE ON omni_testsynctriggers.public.quoted FOR EACH ROW EXECUTE FUNCTION omni_testsynctriggers.public.f()
< row
: int64 1
: string
| CREATE TRIGGER on_seen BEFORE INSERT ON omni_testsynctriggers.public.seen FOR EACH ROW EXECUTE FUNCTION omni_testsynctriggers.public.f()
> query
|
| SELECT n.nspname, c.relname, t.trigger::STRING, fn.nspname, f.proname
| FROM (
| 	SELECT id, jsonb_array_elements(descriptor->'table'->'triggers') AS trigger
| 	FROM crdb_internal.kv_catalog_descriptor
| 	WHERE descriptor->'table'->'triggers' IS NOT NULL
| ) t
| JOIN pg_catalog.pg_class c ON c.oid::INT8 = t.id
| JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
| JOIN pg_catalog.pg_proc f ON f.oid::INT8 = (t.trigger->>'funcId')::INT8 + 100000
| JOIN pg_catalog.pg_namespace fn ON fn.oid = f.pronamespace
| WHERE n.nspname NOT IN ('crdb_internal','information_schema','pg_catalog','pg_extension')
| ORDER BY n.nspname, c.relname, (t.trigger->>'id')::INT8;
< result
< column "nspname" "NAME"
< column "relname" "NAME"
< column "trigger" "TEXT"
< column "nspname" "NAME"
< column "proname" "NAME"
> rollback
< ok
