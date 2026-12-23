-- pin: pg12 postgres:12.22-alpine sha256:7c8f4870583184ebadf7f17a6513620aac5f365a7938dc6a6911c1d5df2f481a REL_12_22
-- pin: pg13 postgres:13.23-alpine sha256:fb9065b6e3e213bdc07edd372a5b2a26245840b7fb65d1fd8b6700106d51805c REL_13_23
-- pin: pg14 postgres:14.25-alpine sha256:14078c4aa0db8e2e8492866138cafd796fc39afd5ecb5b1c6f26a912b07529f5 REL_14_25
-- pin: pg15 postgres:15.20-alpine sha256:5cb339462bde5e6b617acedf6c2a3008f3aadc44a3c0507dd22226ee1279aee8 REL_15_20
-- pin: pg16 postgres:16.16-alpine sha256:0adbf25a9e96d38823bb813f3ac0ed41fadb665c88f1df7fe6dbfb060cbdc106 REL_16_16
-- pin: pg17 postgres:17.12-alpine sha256:34261f594522cf41dfcb76aefd42b9d201098b0e6b23c9c68733f169e4218b6f REL_17_12
-- pin: pg18 postgres:18.7-alpine sha256:75dcac3dfb1cd01ca3536910bbc84128759362f8b118bf8c55b38a94f68f3b73 REL_18_7

== TestConfigurationParameters pg12#1
> exec
| CREATE FUNCTION pg_temp.guc_set(n text, v text) RETURNS text LANGUAGE plpgsql AS $f$
| DECLARE r text;
| BEGIN
|   BEGIN
|     EXECUTE format('SET LOCAL %I = %s', n, v);
|     r := current_setting(n);
|     RAISE EXCEPTION USING ERRCODE = 'OMNI0';
|   EXCEPTION WHEN SQLSTATE 'OMNI0' THEN NULL;
|     WHEN OTHERS THEN r := NULL;
|   END;
|   RETURN r;
| END $f$
< ok 0 -
> exec
| CREATE FUNCTION pg_temp.guc_dummy() RETURNS int LANGUAGE sql AS 'SELECT 1'
< ok 0 -
> exec
| CREATE FUNCTION pg_temp.guc_fn(n text, v text) RETURNS text LANGUAGE plpgsql AS $f$
| DECLARE r text;
| BEGIN
|   BEGIN
|     EXECUTE format('ALTER FUNCTION pg_temp.guc_dummy() SET %I = %s', n, v);
|     SELECT proconfig[1] INTO r FROM pg_proc WHERE oid = 'pg_temp.guc_dummy'::regproc;
|     RAISE EXCEPTION USING ERRCODE = 'OMNI0';
|   EXCEPTION WHEN SQLSTATE 'OMNI0' THEN NULL;
|     WHEN OTHERS THEN r := SQLSTATE || ' ' || SQLERRM;
|   END;
|   RETURN r;
| END $f$
< ok 0 -
> query
| WITH s AS (
|   SELECT name, vartype, coalesce(unit, '') AS unit, context, coalesce(min_val, '') AS min_val, coalesce(max_val, '') AS max_val, enumvals, source, boot_val
|   FROM pg_settings WHERE name NOT LIKE '%.%'
|   UNION ALL
|   SELECT * FROM (VALUES
|     ('is_superuser', 'bool', '', 'internal', '', '', NULL::text[], 'default', 'off'),
|     ('default_with_oids', 'bool', '', 'user', '', '', NULL, 'default', 'off'),
|     ('ssl_renegotiation_limit', 'integer', '', 'user', '0', '0', NULL, 'default', '0'),
|     ('seed', 'real', '', 'user', '-1', '1', NULL, 'default', '0'),
|     ('role', 'string', '', 'user', '', '', NULL, 'default', 'none'),
|     ('session_authorization', 'string', '', 'user', '', '', NULL, 'default', '')) AS hidden
| ), spellings AS (
|   SELECT s.name, c, min(o) AS o FROM s,
|     unnest(s.enumvals || ARRAY['on', 'off', 'true', 'false', 'yes', 'no', '1', '0', 'debug', 'info', 'hot_standby', 'archive']) WITH ORDINALITY AS u(c, o)
|   WHERE s.vartype = 'enum' AND s.context IN ('user', 'superuser')
|   GROUP BY s.name, c
| ), shown AS (
|   SELECT p.name, p.c, p.o, pg_temp.guc_set(p.name, quote_literal(p.c)) AS d, p.c = ANY(s.enumvals) AS listed
|   FROM spellings p JOIN s USING (name)
| )
| SELECT s.name, s.vartype, s.context, s.unit, s.min_val, s.max_val,
|   CASE WHEN pg_temp.guc_fn(s.name, $$'A b', 'c'$$) ~ '^22023 SET .* takes only one argument$' THEN ''
|     WHEN pg_temp.guc_fn(s.name, $$'A b', 'c'$$) LIKE '%="A b", c' THEN 'quote' ELSE 'list' END,
|   CASE WHEN s.vartype <> 'enum' THEN ''
|     WHEN s.context IN ('user', 'superuser') THEN
|       (SELECT string_agg(CASE WHEN d IS NULL OR d = c THEN c ELSE c || '>' || d END, ',' ORDER BY o)
|        FROM shown WHERE shown.name = s.name AND (d IS NOT NULL OR listed))
|     ELSE array_to_string(s.enumvals, ',') END,
|   CASE WHEN s.source = 'client' THEN pg_temp.guc_set(s.name, quote_literal(s.boot_val)) ELSE current_setting(s.name) END
| FROM s ORDER BY lower(s.name)
< result
< column "name" "TEXT"
< column "vartype" "TEXT"
< column "context" "TEXT"
< column "unit" "TEXT"
< column "min_val" "TEXT"
< column "max_val" "TEXT"
< column "case" "TEXT"
< column "array_to_string" "TEXT"
< column "current_setting" "TEXT"
< row
: string
| allow_in_place_tablespaces
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| allow_system_table_mods
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| application_name
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| archive_cleanup_command
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| archive_command
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| (disabled)
< row
: string
| archive_mode
: string
| enum
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
| always,on,off
: string
| off
< row
: string
| archive_timeout
: string
| integer
: string
| sighup
: string
| s
: string
| 0
: string
| 1073741823
: string
|
: string
|
: string
| 0
< row
: string
| array_nulls
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| authentication_timeout
: string
| integer
: string
| sighup
: string
| s
: string
| 1
: string
| 600
: string
|
: string
|
: string
| 1min
< row
: string
| autovacuum
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| autovacuum_analyze_scale_factor
: string
| real
: string
| sighup
: string
|
: string
| 0
: string
| 100
: string
|
: string
|
: string
| 0.1
< row
: string
| autovacuum_analyze_threshold
: string
| integer
: string
| sighup
: string
|
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 50
< row
: string
| autovacuum_freeze_max_age
: string
| integer
: string
| postmaster
: string
|
: string
| 100000
: string
| 2000000000
: string
|
: string
|
: string
| 200000000
< row
: string
| autovacuum_max_workers
: string
| integer
: string
| postmaster
: string
|
: string
| 1
: string
| 262143
: string
|
: string
|
: string
| 3
< row
: string
| autovacuum_multixact_freeze_max_age
: string
| integer
: string
| postmaster
: string
|
: string
| 10000
: string
| 2000000000
: string
|
: string
|
: string
| 400000000
< row
: string
| autovacuum_naptime
: string
| integer
: string
| sighup
: string
| s
: string
| 1
: string
| 2147483
: string
|
: string
|
: string
| 1min
< row
: string
| autovacuum_vacuum_cost_delay
: string
| real
: string
| sighup
: string
| ms
: string
| -1
: string
| 100
: string
|
: string
|
: string
| 2ms
< row
: string
| autovacuum_vacuum_cost_limit
: string
| integer
: string
| sighup
: string
|
: string
| -1
: string
| 10000
: string
|
: string
|
: string
| -1
< row
: string
| autovacuum_vacuum_scale_factor
: string
| real
: string
| sighup
: string
|
: string
| 0
: string
| 100
: string
|
: string
|
: string
| 0.2
< row
: string
| autovacuum_vacuum_threshold
: string
| integer
: string
| sighup
: string
|
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 50
< row
: string
| autovacuum_work_mem
: string
| integer
: string
| sighup
: string
| kB
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| -1
< row
: string
| backend_flush_after
: string
| integer
: string
| user
: string
| 8kB
: string
| 0
: string
| 256
: string
|
: string
|
: string
| 0
< row
: string
| backslash_quote
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| safe_encoding,on,off,true>on,false>off,yes>on,no>off,1>on,0>off
: string
| safe_encoding
< row
: string
| bgwriter_delay
: string
| integer
: string
| sighup
: string
| ms
: string
| 10
: string
| 10000
: string
|
: string
|
: string
| 200ms
< row
: string
| bgwriter_flush_after
: string
| integer
: string
| sighup
: string
| 8kB
: string
| 0
: string
| 256
: string
|
: string
|
: string
| 512kB
< row
: string
| bgwriter_lru_maxpages
: string
| integer
: string
| sighup
: string
|
: string
| 0
: string
| 1073741823
: string
|
: string
|
: string
| 100
< row
: string
| bgwriter_lru_multiplier
: string
| real
: string
| sighup
: string
|
: string
| 0
: string
| 10
: string
|
: string
|
: string
| 2
< row
: string
| block_size
: string
| integer
: string
| internal
: string
|
: string
| 8192
: string
| 8192
: string
|
: string
|
: string
| 8192
< row
: string
| bonjour
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| bonjour_name
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| bytea_output
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| escape,hex
: string
| hex
< row
: string
| check_function_bodies
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| checkpoint_completion_target
: string
| real
: string
| sighup
: string
|
: string
| 0
: string
| 1
: string
|
: string
|
: string
| 0.5
< row
: string
| checkpoint_flush_after
: string
| integer
: string
| sighup
: string
| 8kB
: string
| 0
: string
| 256
: string
|
: string
|
: string
| 256kB
< row
: string
| checkpoint_timeout
: string
| integer
: string
| sighup
: string
| s
: string
| 30
: string
| 86400
: string
|
: string
|
: string
| 5min
< row
: string
| checkpoint_warning
: string
| integer
: string
| sighup
: string
| s
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 30s
< row
: string
| client_encoding
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| UTF8
< row
: string
| client_min_messages
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| debug5,debug4,debug3,debug2,debug1,log,notice,warning,error,debug>debug2,info
: string
| notice
< row
: string
| cluster_name
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| commit_delay
: string
| integer
: string
| superuser
: string
|
: string
| 0
: string
| 100000
: string
|
: string
|
: string
| 0
< row
: string
| commit_siblings
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1000
: string
|
: string
|
: string
| 5
< row
: string
| config_file
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| /var/lib/postgresql/data/postgresql.conf
< row
: string
| constraint_exclusion
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| partition,on,off,true>on,false>off,yes>on,no>off,1>on,0>off
: string
| partition
< row
: string
| cpu_index_tuple_cost
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1.79769e+308
: string
|
: string
|
: string
| 0.005
< row
: string
| cpu_operator_cost
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1.79769e+308
: string
|
: string
|
: string
| 0.0025
< row
: string
| cpu_tuple_cost
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1.79769e+308
: string
|
: string
|
: string
| 0.01
< row
: string
| cursor_tuple_fraction
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1
: string
|
: string
|
: string
| 0.1
< row
: string
| data_checksums
: string
| bool
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| data_directory
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| /var/lib/postgresql/data
< row
: string
| data_directory_mode
: string
| integer
: string
| internal
: string
|
: string
| 0
: string
| 511
: string
|
: string
|
: string
| 0700
< row
: string
| data_sync_retry
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| DateStyle
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
| ISO, MDY
< row
: string
| db_user_namespace
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| deadlock_timeout
: string
| integer
: string
| superuser
: string
| ms
: string
| 1
: string
| 2147483647
: string
|
: string
|
: string
| 1s
< row
: string
| debug_assertions
: string
| bool
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| debug_pretty_print
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| debug_print_parse
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| debug_print_plan
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| debug_print_rewritten
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| default_statistics_target
: string
| integer
: string
| user
: string
|
: string
| 1
: string
| 10000
: string
|
: string
|
: string
| 100
< row
: string
| default_table_access_method
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| heap
< row
: string
| default_tablespace
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| default_text_search_config
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| pg_catalog.english
< row
: string
| default_transaction_deferrable
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| default_transaction_isolation
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| serializable,repeatable read,read committed,read uncommitted
: string
| read committed
< row
: string
| default_transaction_read_only
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| default_with_oids
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| dynamic_library_path
: string
| string
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| $libdir
< row
: string
| dynamic_shared_memory_type
: string
| enum
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
| posix,sysv,mmap
: string
| posix
< row
: string
| effective_cache_size
: string
| integer
: string
| user
: string
| 8kB
: string
| 1
: string
| 2147483647
: string
|
: string
|
: string
| 4GB
< row
: string
| effective_io_concurrency
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1000
: string
|
: string
|
: string
| 1
< row
: string
| enable_bitmapscan
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_gathermerge
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_hashagg
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_hashjoin
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_indexonlyscan
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_indexscan
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_material
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_mergejoin
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_nestloop
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_parallel_append
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_parallel_hash
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_partition_pruning
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_partitionwise_aggregate
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| enable_partitionwise_join
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| enable_seqscan
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_sort
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_tidscan
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| escape_string_warning
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| event_source
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| PostgreSQL
< row
: string
| exit_on_error
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| external_pid_file
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| extra_float_digits
: string
| integer
: string
| user
: string
|
: string
| -15
: string
| 3
: string
|
: string
|
: string
| 1
< row
: string
| force_parallel_mode
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| off,on,regress,true>on,false>off,yes>on,no>off,1>on,0>off
: string
| off
< row
: string
| from_collapse_limit
: string
| integer
: string
| user
: string
|
: string
| 1
: string
| 2147483647
: string
|
: string
|
: string
| 8
< row
: string
| fsync
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| full_page_writes
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| geqo
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| geqo_effort
: string
| integer
: string
| user
: string
|
: string
| 1
: string
| 10
: string
|
: string
|
: string
| 5
< row
: string
| geqo_generations
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| geqo_pool_size
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| geqo_seed
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1
: string
|
: string
|
: string
| 0
< row
: string
| geqo_selection_bias
: string
| real
: string
| user
: string
|
: string
| 1.5
: string
| 2
: string
|
: string
|
: string
| 2
< row
: string
| geqo_threshold
: string
| integer
: string
| user
: string
|
: string
| 2
: string
| 2147483647
: string
|
: string
|
: string
| 12
< row
: string
| gin_fuzzy_search_limit
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| gin_pending_list_limit
: string
| integer
: string
| user
: string
| kB
: string
| 64
: string
| 2147483647
: string
|
: string
|
: string
| 4MB
< row
: string
| hba_file
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| /var/lib/postgresql/data/pg_hba.conf
< row
: string
| hot_standby
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| hot_standby_feedback
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| huge_pages
: string
| enum
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
| off,on,try
: string
| try
< row
: string
| ident_file
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| /var/lib/postgresql/data/pg_ident.conf
< row
: string
| idle_in_transaction_session_timeout
: string
| integer
: string
| user
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| ignore_checksum_failure
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| ignore_system_indexes
: string
| bool
: string
| backend
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| integer_datetimes
: string
| bool
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| IntervalStyle
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| postgres,postgres_verbose,sql_standard,iso_8601
: string
| postgres
< row
: string
| is_superuser
: string
| bool
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| jit
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| jit_above_cost
: string
| real
: string
| user
: string
|
: string
| -1
: string
| 1.79769e+308
: string
|
: string
|
: string
| 100000
< row
: string
| jit_debugging_support
: string
| bool
: string
| superuser-backend
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| jit_dump_bitcode
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| jit_expressions
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| jit_inline_above_cost
: string
| real
: string
| user
: string
|
: string
| -1
: string
| 1.79769e+308
: string
|
: string
|
: string
| 500000
< row
: string
| jit_optimize_above_cost
: string
| real
: string
| user
: string
|
: string
| -1
: string
| 1.79769e+308
: string
|
: string
|
: string
| 500000
< row
: string
| jit_profiling_support
: string
| bool
: string
| superuser-backend
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| jit_provider
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| llvmjit
< row
: string
| jit_tuple_deforming
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| join_collapse_limit
: string
| integer
: string
| user
: string
|
: string
| 1
: string
| 2147483647
: string
|
: string
|
: string
| 8
< row
: string
| krb_caseins_users
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| krb_server_keyfile
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| FILE:/usr/local/etc/postgresql/krb5.keytab
< row
: string
| lc_collate
: string
| string
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| en_US.utf8
< row
: string
| lc_ctype
: string
| string
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| en_US.utf8
< row
: string
| lc_messages
: string
| string
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| en_US.utf8
< row
: string
| lc_monetary
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| en_US.utf8
< row
: string
| lc_numeric
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| en_US.utf8
< row
: string
| lc_time
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| en_US.utf8
< row
: string
| listen_addresses
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
| *
< row
: string
| lo_compat_privileges
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| local_preload_libraries
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
| quote
: string
|
: string
|
< row
: string
| lock_timeout
: string
| integer
: string
| user
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| log_autovacuum_min_duration
: string
| integer
: string
| sighup
: string
| ms
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| -1
< row
: string
| log_checkpoints
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_connections
: string
| bool
: string
| superuser-backend
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_destination
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
| stderr
< row
: string
| log_directory
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| log
< row
: string
| log_disconnections
: string
| bool
: string
| superuser-backend
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_duration
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_error_verbosity
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| terse,default,verbose
: string
| default
< row
: string
| log_executor_stats
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_file_mode
: string
| integer
: string
| sighup
: string
|
: string
| 0
: string
| 511
: string
|
: string
|
: string
| 0600
< row
: string
| log_filename
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| postgresql-%Y-%m-%d_%H%M%S.log
< row
: string
| log_hostname
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_line_prefix
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| %m [%p] 
< row
: string
| log_lock_waits
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_min_duration_statement
: string
| integer
: string
| superuser
: string
| ms
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| -1
< row
: string
| log_min_error_statement
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| debug5,debug4,debug3,debug2,debug1,info,notice,warning,error,log,fatal,panic,debug>debug2
: string
| error
< row
: string
| log_min_messages
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| debug5,debug4,debug3,debug2,debug1,info,notice,warning,error,log,fatal,panic,debug>debug2
: string
| warning
< row
: string
| log_parser_stats
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_planner_stats
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_replication_commands
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_rotation_age
: string
| integer
: string
| sighup
: string
| min
: string
| 0
: string
| 35791394
: string
|
: string
|
: string
| 1d
< row
: string
| log_rotation_size
: string
| integer
: string
| sighup
: string
| kB
: string
| 0
: string
| 2097151
: string
|
: string
|
: string
| 10MB
< row
: string
| log_statement
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| none,ddl,mod,all
: string
| none
< row
: string
| log_statement_stats
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_temp_files
: string
| integer
: string
| superuser
: string
| kB
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| -1
< row
: string
| log_timezone
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| UTC
< row
: string
| log_transaction_sample_rate
: string
| real
: string
| superuser
: string
|
: string
| 0
: string
| 1
: string
|
: string
|
: string
| 0
< row
: string
| log_truncate_on_rotation
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| logging_collector
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| maintenance_work_mem
: string
| integer
: string
| user
: string
| kB
: string
| 1024
: string
| 2147483647
: string
|
: string
|
: string
| 64MB
< row
: string
| max_connections
: string
| integer
: string
| postmaster
: string
|
: string
| 1
: string
| 262143
: string
|
: string
|
: string
| 100
< row
: string
| max_files_per_process
: string
| integer
: string
| postmaster
: string
|
: string
| 25
: string
| 2147483647
: string
|
: string
|
: string
| 1000
< row
: string
| max_function_args
: string
| integer
: string
| internal
: string
|
: string
| 100
: string
| 100
: string
|
: string
|
: string
| 100
< row
: string
| max_identifier_length
: string
| integer
: string
| internal
: string
|
: string
| 63
: string
| 63
: string
|
: string
|
: string
| 63
< row
: string
| max_index_keys
: string
| integer
: string
| internal
: string
|
: string
| 32
: string
| 32
: string
|
: string
|
: string
| 32
< row
: string
| max_locks_per_transaction
: string
| integer
: string
| postmaster
: string
|
: string
| 10
: string
| 2147483647
: string
|
: string
|
: string
| 64
< row
: string
| max_logical_replication_workers
: string
| integer
: string
| postmaster
: string
|
: string
| 0
: string
| 262143
: string
|
: string
|
: string
| 4
< row
: string
| max_parallel_maintenance_workers
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1024
: string
|
: string
|
: string
| 2
< row
: string
| max_parallel_workers
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1024
: string
|
: string
|
: string
| 8
< row
: string
| max_parallel_workers_per_gather
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1024
: string
|
: string
|
: string
| 2
< row
: string
| max_pred_locks_per_page
: string
| integer
: string
| sighup
: string
|
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 2
< row
: string
| max_pred_locks_per_relation
: string
| integer
: string
| sighup
: string
|
: string
| -2147483648
: string
| 2147483647
: string
|
: string
|
: string
| -2
< row
: string
| max_pred_locks_per_transaction
: string
| integer
: string
| postmaster
: string
|
: string
| 10
: string
| 2147483647
: string
|
: string
|
: string
| 64
< row
: string
| max_prepared_transactions
: string
| integer
: string
| postmaster
: string
|
: string
| 0
: string
| 262143
: string
|
: string
|
: string
| 0
< row
: string
| max_replication_slots
: string
| integer
: string
| postmaster
: string
|
: string
| 0
: string
| 262143
: string
|
: string
|
: string
| 10
< row
: string
| max_stack_depth
: string
| integer
: string
| superuser
: string
| kB
: string
| 100
: string
| 2147483647
: string
|
: string
|
: string
| 2MB
< row
: string
| max_standby_archive_delay
: string
| integer
: string
| sighup
: string
| ms
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| 30s
< row
: string
| max_standby_streaming_delay
: string
| integer
: string
| sighup
: string
| ms
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| 30s
< row
: string
| max_sync_workers_per_subscription
: string
| integer
: string
| sighup
: string
|
: string
| 0
: string
| 262143
: string
|
: string
|
: string
| 2
< row
: string
| max_wal_senders
: string
| integer
: string
| postmaster
: string
|
: string
| 0
: string
| 262143
: string
|
: string
|
: string
| 10
< row
: string
| max_wal_size
: string
| integer
: string
| sighup
: string
| MB
: string
| 2
: string
| 2147483647
: string
|
: string
|
: string
| 1GB
< row
: string
| max_worker_processes
: string
| integer
: string
| postmaster
: string
|
: string
| 0
: string
| 262143
: string
|
: string
|
: string
| 8
< row
: string
| min_parallel_index_scan_size
: string
| integer
: string
| user
: string
| 8kB
: string
| 0
: string
| 715827882
: string
|
: string
|
: string
| 512kB
< row
: string
| min_parallel_table_scan_size
: string
| integer
: string
| user
: string
| 8kB
: string
| 0
: string
| 715827882
: string
|
: string
|
: string
| 8MB
< row
: string
| min_wal_size
: string
| integer
: string
| sighup
: string
| MB
: string
| 2
: string
| 2147483647
: string
|
: string
|
: string
| 80MB
< row
: string
| old_snapshot_threshold
: string
| integer
: string
| postmaster
: string
| min
: string
| -1
: string
| 86400
: string
|
: string
|
: string
| -1
< row
: string
| operator_precedence_warning
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| parallel_leader_participation
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| parallel_setup_cost
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1.79769e+308
: string
|
: string
|
: string
| 1000
< row
: string
| parallel_tuple_cost
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1.79769e+308
: string
|
: string
|
: string
| 0.1
< row
: string
| password_encryption
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| md5,scram-sha-256,on>md5,true>md5,yes>md5,1>md5
: string
| md5
< row
: string
| plan_cache_mode
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| auto,force_generic_plan,force_custom_plan
: string
| auto
< row
: string
| port
: string
| integer
: string
| postmaster
: string
|
: string
| 1
: string
| 65535
: string
|
: string
|
: string
| 5432
< row
: string
| post_auth_delay
: string
| integer
: string
| backend
: string
| s
: string
| 0
: string
| 2147
: string
|
: string
|
: string
| 0
< row
: string
| pre_auth_delay
: string
| integer
: string
| sighup
: string
| s
: string
| 0
: string
| 60
: string
|
: string
|
: string
| 0
< row
: string
| primary_conninfo
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| primary_slot_name
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| promote_trigger_file
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| quote_all_identifiers
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| random_page_cost
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1.79769e+308
: string
|
: string
|
: string
| 4
< row
: string
| recovery_end_command
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| recovery_min_apply_delay
: string
| integer
: string
| sighup
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| recovery_target
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| recovery_target_action
: string
| enum
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
| pause,promote,shutdown
: string
| pause
< row
: string
| recovery_target_inclusive
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| recovery_target_lsn
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| recovery_target_name
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| recovery_target_time
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| recovery_target_timeline
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| latest
< row
: string
| recovery_target_xid
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| restart_after_crash
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| restore_command
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| restrict_nonsystem_relation_kind
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
|
< row
: string
| role
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| none
< row
: string
| row_security
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| search_path
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
| quote
: string
|
: string
| "$user", public
< row
: string
| seed
: string
| real
: string
| user
: string
|
: string
| -1
: string
| 1
: string
|
: string
|
: string
| unavailable
< row
: string
| segment_size
: string
| integer
: string
| internal
: string
| 8kB
: string
| 131072
: string
| 131072
: string
|
: string
|
: string
| 1GB
< row
: string
| seq_page_cost
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1.79769e+308
: string
|
: string
|
: string
| 1
< row
: string
| server_encoding
: string
| string
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| UTF8
< row
: string
| server_version
: string
| string
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| 12.22
< row
: string
| server_version_num
: string
| integer
: string
| internal
: string
|
: string
| 120022
: string
| 120022
: string
|
: string
|
: string
| 120022
< row
: string
| session_authorization
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| postgres
< row
: string
| session_preload_libraries
: string
| string
: string
| superuser
: string
|
: string
|
: string
|
: string
| quote
: string
|
: string
|
< row
: string
| session_replication_role
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| origin,replica,local
: string
| origin
< row
: string
| shared_buffers
: string
| integer
: string
| postmaster
: string
| 8kB
: string
| 16
: string
| 1073741823
: string
|
: string
|
: string
| 128MB
< row
: string
| shared_memory_type
: string
| enum
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
| sysv,mmap
: string
| mmap
< row
: string
| shared_preload_libraries
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
|
< row
: string
| ssl
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| ssl_ca_file
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| ssl_cert_file
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| server.crt
< row
: string
| ssl_ciphers
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| HIGH:MEDIUM:+3DES:!aNULL
< row
: string
| ssl_crl_file
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| ssl_dh_params_file
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| ssl_ecdh_curve
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| prime256v1
< row
: string
| ssl_key_file
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| server.key
< row
: string
| ssl_library
: string
| string
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| OpenSSL
< row
: string
| ssl_max_protocol_version
: string
| enum
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
| ,TLSv1,TLSv1.1,TLSv1.2,TLSv1.3
: string
|
< row
: string
| ssl_min_protocol_version
: string
| enum
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
| TLSv1,TLSv1.1,TLSv1.2,TLSv1.3
: string
| TLSv1
< row
: string
| ssl_passphrase_command
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| ssl_passphrase_command_supports_reload
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| ssl_prefer_server_ciphers
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| ssl_renegotiation_limit
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 0
: string
|
: string
|
: string
| 0
< row
: string
| standard_conforming_strings
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| statement_timeout
: string
| integer
: string
| user
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| stats_temp_directory
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| pg_stat_tmp
< row
: string
| superuser_reserved_connections
: string
| integer
: string
| postmaster
: string
|
: string
| 0
: string
| 262143
: string
|
: string
|
: string
| 3
< row
: string
| synchronize_seqscans
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| synchronous_commit
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| local,remote_write,remote_apply,on,off,true>on,false>off,yes>on,no>off,1>on,0>off
: string
| on
< row
: string
| synchronous_standby_names
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
|
< row
: string
| syslog_facility
: string
| enum
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
| local0,local1,local2,local3,local4,local5,local6,local7
: string
| local0
< row
: string
| syslog_ident
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| postgres
< row
: string
| syslog_sequence_numbers
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| syslog_split_messages
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| tcp_keepalives_count
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 9
< row
: string
| tcp_keepalives_idle
: string
| integer
: string
| user
: string
| s
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 7200
< row
: string
| tcp_keepalives_interval
: string
| integer
: string
| user
: string
| s
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 75
< row
: string
| tcp_user_timeout
: string
| integer
: string
| user
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| temp_buffers
: string
| integer
: string
| user
: string
| 8kB
: string
| 100
: string
| 1073741823
: string
|
: string
|
: string
| 8MB
< row
: string
| temp_file_limit
: string
| integer
: string
| superuser
: string
| kB
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| -1
< row
: string
| temp_tablespaces
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
| quote
: string
|
: string
|
< row
: string
| TimeZone
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| UTC
< row
: string
| timezone_abbreviations
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| Default
< row
: string
| trace_notify
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| trace_recovery_messages
: string
| enum
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
| debug5,debug4,debug3,debug2,debug1,log,notice,warning,error
: string
| log
< row
: string
| trace_sort
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| track_activities
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| track_activity_query_size
: string
| integer
: string
| postmaster
: string
| B
: string
| 100
: string
| 102400
: string
|
: string
|
: string
| 1kB
< row
: string
| track_commit_timestamp
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| track_counts
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| track_functions
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| none,pl,all
: string
| none
< row
: string
| track_io_timing
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| transaction_deferrable
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| transaction_isolation
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| serializable,repeatable read,read committed,read uncommitted
: string
| read committed
< row
: string
| transaction_read_only
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| transform_null_equals
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| unix_socket_directories
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| /var/run/postgresql
< row
: string
| unix_socket_group
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| unix_socket_permissions
: string
| integer
: string
| postmaster
: string
|
: string
| 0
: string
| 511
: string
|
: string
|
: string
| 0777
< row
: string
| update_process_title
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| vacuum_cleanup_index_scale_factor
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1e+10
: string
|
: string
|
: string
| 0.1
< row
: string
| vacuum_cost_delay
: string
| real
: string
| user
: string
| ms
: string
| 0
: string
| 100
: string
|
: string
|
: string
| 0
< row
: string
| vacuum_cost_limit
: string
| integer
: string
| user
: string
|
: string
| 1
: string
| 10000
: string
|
: string
|
: string
| 200
< row
: string
| vacuum_cost_page_dirty
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 10000
: string
|
: string
|
: string
| 20
< row
: string
| vacuum_cost_page_hit
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 10000
: string
|
: string
|
: string
| 1
< row
: string
| vacuum_cost_page_miss
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 10000
: string
|
: string
|
: string
| 10
< row
: string
| vacuum_defer_cleanup_age
: string
| integer
: string
| sighup
: string
|
: string
| 0
: string
| 1000000
: string
|
: string
|
: string
| 0
< row
: string
| vacuum_freeze_min_age
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1000000000
: string
|
: string
|
: string
| 50000000
< row
: string
| vacuum_freeze_table_age
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 2000000000
: string
|
: string
|
: string
| 150000000
< row
: string
| vacuum_multixact_freeze_min_age
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1000000000
: string
|
: string
|
: string
| 5000000
< row
: string
| vacuum_multixact_freeze_table_age
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 2000000000
: string
|
: string
|
: string
| 150000000
< row
: string
| wal_block_size
: string
| integer
: string
| internal
: string
|
: string
| 8192
: string
| 8192
: string
|
: string
|
: string
| 8192
< row
: string
| wal_buffers
: string
| integer
: string
| postmaster
: string
| 8kB
: string
| -1
: string
| 262143
: string
|
: string
|
: string
| 4MB
< row
: string
| wal_compression
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| wal_consistency_checking
: string
| string
: string
| superuser
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
|
< row
: string
| wal_init_zero
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| wal_keep_segments
: string
| integer
: string
| sighup
: string
|
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| wal_level
: string
| enum
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
| minimal,replica,logical
: string
| replica
< row
: string
| wal_log_hints
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| wal_receiver_status_interval
: string
| integer
: string
| sighup
: string
| s
: string
| 0
: string
| 2147483
: string
|
: string
|
: string
| 10s
< row
: string
| wal_receiver_timeout
: string
| integer
: string
| sighup
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 1min
< row
: string
| wal_recycle
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| wal_retrieve_retry_interval
: string
| integer
: string
| sighup
: string
| ms
: string
| 1
: string
| 2147483647
: string
|
: string
|
: string
| 5s
< row
: string
| wal_segment_size
: string
| integer
: string
| internal
: string
| B
: string
| 1048576
: string
| 1073741824
: string
|
: string
|
: string
| 16MB
< row
: string
| wal_sender_timeout
: string
| integer
: string
| user
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 1min
< row
: string
| wal_sync_method
: string
| enum
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
| fsync,fdatasync,open_sync,open_datasync
: string
| fdatasync
< row
: string
| wal_writer_delay
: string
| integer
: string
| sighup
: string
| ms
: string
| 1
: string
| 10000
: string
|
: string
|
: string
| 200ms
< row
: string
| wal_writer_flush_after
: string
| integer
: string
| sighup
: string
| 8kB
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 1MB
< row
: string
| work_mem
: string
| integer
: string
| user
: string
| kB
: string
| 64
: string
| 2147483647
: string
|
: string
|
: string
| 4MB
< row
: string
| xmlbinary
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| base64,hex
: string
| base64
< row
: string
| xmloption
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| content,document
: string
| content
< row
: string
| zero_damaged_pages
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off

== TestConfigurationParameters pg13#1
> exec
| CREATE FUNCTION pg_temp.guc_set(n text, v text) RETURNS text LANGUAGE plpgsql AS $f$
| DECLARE r text;
| BEGIN
|   BEGIN
|     EXECUTE format('SET LOCAL %I = %s', n, v);
|     r := current_setting(n);
|     RAISE EXCEPTION USING ERRCODE = 'OMNI0';
|   EXCEPTION WHEN SQLSTATE 'OMNI0' THEN NULL;
|     WHEN OTHERS THEN r := NULL;
|   END;
|   RETURN r;
| END $f$
< ok 0 -
> exec
| CREATE FUNCTION pg_temp.guc_dummy() RETURNS int LANGUAGE sql AS 'SELECT 1'
< ok 0 -
> exec
| CREATE FUNCTION pg_temp.guc_fn(n text, v text) RETURNS text LANGUAGE plpgsql AS $f$
| DECLARE r text;
| BEGIN
|   BEGIN
|     EXECUTE format('ALTER FUNCTION pg_temp.guc_dummy() SET %I = %s', n, v);
|     SELECT proconfig[1] INTO r FROM pg_proc WHERE oid = 'pg_temp.guc_dummy'::regproc;
|     RAISE EXCEPTION USING ERRCODE = 'OMNI0';
|   EXCEPTION WHEN SQLSTATE 'OMNI0' THEN NULL;
|     WHEN OTHERS THEN r := SQLSTATE || ' ' || SQLERRM;
|   END;
|   RETURN r;
| END $f$
< ok 0 -
> query
| WITH s AS (
|   SELECT name, vartype, coalesce(unit, '') AS unit, context, coalesce(min_val, '') AS min_val, coalesce(max_val, '') AS max_val, enumvals, source, boot_val
|   FROM pg_settings WHERE name NOT LIKE '%.%'
|   UNION ALL
|   SELECT * FROM (VALUES
|     ('is_superuser', 'bool', '', 'internal', '', '', NULL::text[], 'default', 'off'),
|     ('default_with_oids', 'bool', '', 'user', '', '', NULL, 'default', 'off'),
|     ('ssl_renegotiation_limit', 'integer', '', 'user', '0', '0', NULL, 'default', '0'),
|     ('seed', 'real', '', 'user', '-1', '1', NULL, 'default', '0'),
|     ('role', 'string', '', 'user', '', '', NULL, 'default', 'none'),
|     ('session_authorization', 'string', '', 'user', '', '', NULL, 'default', '')) AS hidden
| ), spellings AS (
|   SELECT s.name, c, min(o) AS o FROM s,
|     unnest(s.enumvals || ARRAY['on', 'off', 'true', 'false', 'yes', 'no', '1', '0', 'debug', 'info', 'hot_standby', 'archive']) WITH ORDINALITY AS u(c, o)
|   WHERE s.vartype = 'enum' AND s.context IN ('user', 'superuser')
|   GROUP BY s.name, c
| ), shown AS (
|   SELECT p.name, p.c, p.o, pg_temp.guc_set(p.name, quote_literal(p.c)) AS d, p.c = ANY(s.enumvals) AS listed
|   FROM spellings p JOIN s USING (name)
| )
| SELECT s.name, s.vartype, s.context, s.unit, s.min_val, s.max_val,
|   CASE WHEN pg_temp.guc_fn(s.name, $$'A b', 'c'$$) ~ '^22023 SET .* takes only one argument$' THEN ''
|     WHEN pg_temp.guc_fn(s.name, $$'A b', 'c'$$) LIKE '%="A b", c' THEN 'quote' ELSE 'list' END,
|   CASE WHEN s.vartype <> 'enum' THEN ''
|     WHEN s.context IN ('user', 'superuser') THEN
|       (SELECT string_agg(CASE WHEN d IS NULL OR d = c THEN c ELSE c || '>' || d END, ',' ORDER BY o)
|        FROM shown WHERE shown.name = s.name AND (d IS NOT NULL OR listed))
|     ELSE array_to_string(s.enumvals, ',') END,
|   CASE WHEN s.source = 'client' THEN pg_temp.guc_set(s.name, quote_literal(s.boot_val)) ELSE current_setting(s.name) END
| FROM s ORDER BY lower(s.name)
< result
< column "name" "TEXT"
< column "vartype" "TEXT"
< column "context" "TEXT"
< column "unit" "TEXT"
< column "min_val" "TEXT"
< column "max_val" "TEXT"
< column "case" "TEXT"
< column "array_to_string" "TEXT"
< column "current_setting" "TEXT"
< row
: string
| allow_in_place_tablespaces
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| allow_system_table_mods
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| application_name
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| archive_cleanup_command
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| archive_command
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| (disabled)
< row
: string
| archive_mode
: string
| enum
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
| always,on,off
: string
| off
< row
: string
| archive_timeout
: string
| integer
: string
| sighup
: string
| s
: string
| 0
: string
| 1073741823
: string
|
: string
|
: string
| 0
< row
: string
| array_nulls
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| authentication_timeout
: string
| integer
: string
| sighup
: string
| s
: string
| 1
: string
| 600
: string
|
: string
|
: string
| 1min
< row
: string
| autovacuum
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| autovacuum_analyze_scale_factor
: string
| real
: string
| sighup
: string
|
: string
| 0
: string
| 100
: string
|
: string
|
: string
| 0.1
< row
: string
| autovacuum_analyze_threshold
: string
| integer
: string
| sighup
: string
|
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 50
< row
: string
| autovacuum_freeze_max_age
: string
| integer
: string
| postmaster
: string
|
: string
| 100000
: string
| 2000000000
: string
|
: string
|
: string
| 200000000
< row
: string
| autovacuum_max_workers
: string
| integer
: string
| postmaster
: string
|
: string
| 1
: string
| 262143
: string
|
: string
|
: string
| 3
< row
: string
| autovacuum_multixact_freeze_max_age
: string
| integer
: string
| postmaster
: string
|
: string
| 10000
: string
| 2000000000
: string
|
: string
|
: string
| 400000000
< row
: string
| autovacuum_naptime
: string
| integer
: string
| sighup
: string
| s
: string
| 1
: string
| 2147483
: string
|
: string
|
: string
| 1min
< row
: string
| autovacuum_vacuum_cost_delay
: string
| real
: string
| sighup
: string
| ms
: string
| -1
: string
| 100
: string
|
: string
|
: string
| 2ms
< row
: string
| autovacuum_vacuum_cost_limit
: string
| integer
: string
| sighup
: string
|
: string
| -1
: string
| 10000
: string
|
: string
|
: string
| -1
< row
: string
| autovacuum_vacuum_insert_scale_factor
: string
| real
: string
| sighup
: string
|
: string
| 0
: string
| 100
: string
|
: string
|
: string
| 0.2
< row
: string
| autovacuum_vacuum_insert_threshold
: string
| integer
: string
| sighup
: string
|
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| 1000
< row
: string
| autovacuum_vacuum_scale_factor
: string
| real
: string
| sighup
: string
|
: string
| 0
: string
| 100
: string
|
: string
|
: string
| 0.2
< row
: string
| autovacuum_vacuum_threshold
: string
| integer
: string
| sighup
: string
|
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 50
< row
: string
| autovacuum_work_mem
: string
| integer
: string
| sighup
: string
| kB
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| -1
< row
: string
| backend_flush_after
: string
| integer
: string
| user
: string
| 8kB
: string
| 0
: string
| 256
: string
|
: string
|
: string
| 0
< row
: string
| backslash_quote
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| safe_encoding,on,off,true>on,false>off,yes>on,no>off,1>on,0>off
: string
| safe_encoding
< row
: string
| backtrace_functions
: string
| string
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| bgwriter_delay
: string
| integer
: string
| sighup
: string
| ms
: string
| 10
: string
| 10000
: string
|
: string
|
: string
| 200ms
< row
: string
| bgwriter_flush_after
: string
| integer
: string
| sighup
: string
| 8kB
: string
| 0
: string
| 256
: string
|
: string
|
: string
| 512kB
< row
: string
| bgwriter_lru_maxpages
: string
| integer
: string
| sighup
: string
|
: string
| 0
: string
| 1073741823
: string
|
: string
|
: string
| 100
< row
: string
| bgwriter_lru_multiplier
: string
| real
: string
| sighup
: string
|
: string
| 0
: string
| 10
: string
|
: string
|
: string
| 2
< row
: string
| block_size
: string
| integer
: string
| internal
: string
|
: string
| 8192
: string
| 8192
: string
|
: string
|
: string
| 8192
< row
: string
| bonjour
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| bonjour_name
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| bytea_output
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| escape,hex
: string
| hex
< row
: string
| check_function_bodies
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| checkpoint_completion_target
: string
| real
: string
| sighup
: string
|
: string
| 0
: string
| 1
: string
|
: string
|
: string
| 0.5
< row
: string
| checkpoint_flush_after
: string
| integer
: string
| sighup
: string
| 8kB
: string
| 0
: string
| 256
: string
|
: string
|
: string
| 256kB
< row
: string
| checkpoint_timeout
: string
| integer
: string
| sighup
: string
| s
: string
| 30
: string
| 86400
: string
|
: string
|
: string
| 5min
< row
: string
| checkpoint_warning
: string
| integer
: string
| sighup
: string
| s
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 30s
< row
: string
| client_encoding
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| UTF8
< row
: string
| client_min_messages
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| debug5,debug4,debug3,debug2,debug1,log,notice,warning,error,debug>debug2,info
: string
| notice
< row
: string
| cluster_name
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| commit_delay
: string
| integer
: string
| superuser
: string
|
: string
| 0
: string
| 100000
: string
|
: string
|
: string
| 0
< row
: string
| commit_siblings
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1000
: string
|
: string
|
: string
| 5
< row
: string
| config_file
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| /var/lib/postgresql/data/postgresql.conf
< row
: string
| constraint_exclusion
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| partition,on,off,true>on,false>off,yes>on,no>off,1>on,0>off
: string
| partition
< row
: string
| cpu_index_tuple_cost
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1.79769e+308
: string
|
: string
|
: string
| 0.005
< row
: string
| cpu_operator_cost
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1.79769e+308
: string
|
: string
|
: string
| 0.0025
< row
: string
| cpu_tuple_cost
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1.79769e+308
: string
|
: string
|
: string
| 0.01
< row
: string
| cursor_tuple_fraction
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1
: string
|
: string
|
: string
| 0.1
< row
: string
| data_checksums
: string
| bool
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| data_directory
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| /var/lib/postgresql/data
< row
: string
| data_directory_mode
: string
| integer
: string
| internal
: string
|
: string
| 0
: string
| 511
: string
|
: string
|
: string
| 0700
< row
: string
| data_sync_retry
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| DateStyle
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
| ISO, MDY
< row
: string
| db_user_namespace
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| deadlock_timeout
: string
| integer
: string
| superuser
: string
| ms
: string
| 1
: string
| 2147483647
: string
|
: string
|
: string
| 1s
< row
: string
| debug_assertions
: string
| bool
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| debug_pretty_print
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| debug_print_parse
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| debug_print_plan
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| debug_print_rewritten
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| default_statistics_target
: string
| integer
: string
| user
: string
|
: string
| 1
: string
| 10000
: string
|
: string
|
: string
| 100
< row
: string
| default_table_access_method
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| heap
< row
: string
| default_tablespace
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| default_text_search_config
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| pg_catalog.english
< row
: string
| default_transaction_deferrable
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| default_transaction_isolation
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| serializable,repeatable read,read committed,read uncommitted
: string
| read committed
< row
: string
| default_transaction_read_only
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| default_with_oids
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| dynamic_library_path
: string
| string
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| $libdir
< row
: string
| dynamic_shared_memory_type
: string
| enum
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
| posix,sysv,mmap
: string
| posix
< row
: string
| effective_cache_size
: string
| integer
: string
| user
: string
| 8kB
: string
| 1
: string
| 2147483647
: string
|
: string
|
: string
| 4GB
< row
: string
| effective_io_concurrency
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1000
: string
|
: string
|
: string
| 1
< row
: string
| enable_bitmapscan
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_gathermerge
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_hashagg
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_hashjoin
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_incremental_sort
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_indexonlyscan
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_indexscan
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_material
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_mergejoin
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_nestloop
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_parallel_append
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_parallel_hash
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_partition_pruning
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_partitionwise_aggregate
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| enable_partitionwise_join
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| enable_seqscan
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_sort
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_tidscan
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| escape_string_warning
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| event_source
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| PostgreSQL
< row
: string
| exit_on_error
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| external_pid_file
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| extra_float_digits
: string
| integer
: string
| user
: string
|
: string
| -15
: string
| 3
: string
|
: string
|
: string
| 1
< row
: string
| force_parallel_mode
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| off,on,regress,true>on,false>off,yes>on,no>off,1>on,0>off
: string
| off
< row
: string
| from_collapse_limit
: string
| integer
: string
| user
: string
|
: string
| 1
: string
| 2147483647
: string
|
: string
|
: string
| 8
< row
: string
| fsync
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| full_page_writes
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| geqo
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| geqo_effort
: string
| integer
: string
| user
: string
|
: string
| 1
: string
| 10
: string
|
: string
|
: string
| 5
< row
: string
| geqo_generations
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| geqo_pool_size
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| geqo_seed
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1
: string
|
: string
|
: string
| 0
< row
: string
| geqo_selection_bias
: string
| real
: string
| user
: string
|
: string
| 1.5
: string
| 2
: string
|
: string
|
: string
| 2
< row
: string
| geqo_threshold
: string
| integer
: string
| user
: string
|
: string
| 2
: string
| 2147483647
: string
|
: string
|
: string
| 12
< row
: string
| gin_fuzzy_search_limit
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| gin_pending_list_limit
: string
| integer
: string
| user
: string
| kB
: string
| 64
: string
| 2147483647
: string
|
: string
|
: string
| 4MB
< row
: string
| hash_mem_multiplier
: string
| real
: string
| user
: string
|
: string
| 1
: string
| 1000
: string
|
: string
|
: string
| 1
< row
: string
| hba_file
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| /var/lib/postgresql/data/pg_hba.conf
< row
: string
| hot_standby
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| hot_standby_feedback
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| huge_pages
: string
| enum
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
| off,on,try
: string
| try
< row
: string
| ident_file
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| /var/lib/postgresql/data/pg_ident.conf
< row
: string
| idle_in_transaction_session_timeout
: string
| integer
: string
| user
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| ignore_checksum_failure
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| ignore_invalid_pages
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| ignore_system_indexes
: string
| bool
: string
| backend
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| integer_datetimes
: string
| bool
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| IntervalStyle
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| postgres,postgres_verbose,sql_standard,iso_8601
: string
| postgres
< row
: string
| is_superuser
: string
| bool
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| jit
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| jit_above_cost
: string
| real
: string
| user
: string
|
: string
| -1
: string
| 1.79769e+308
: string
|
: string
|
: string
| 100000
< row
: string
| jit_debugging_support
: string
| bool
: string
| superuser-backend
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| jit_dump_bitcode
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| jit_expressions
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| jit_inline_above_cost
: string
| real
: string
| user
: string
|
: string
| -1
: string
| 1.79769e+308
: string
|
: string
|
: string
| 500000
< row
: string
| jit_optimize_above_cost
: string
| real
: string
| user
: string
|
: string
| -1
: string
| 1.79769e+308
: string
|
: string
|
: string
| 500000
< row
: string
| jit_profiling_support
: string
| bool
: string
| superuser-backend
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| jit_provider
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| llvmjit
< row
: string
| jit_tuple_deforming
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| join_collapse_limit
: string
| integer
: string
| user
: string
|
: string
| 1
: string
| 2147483647
: string
|
: string
|
: string
| 8
< row
: string
| krb_caseins_users
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| krb_server_keyfile
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| FILE:/usr/local/etc/postgresql/krb5.keytab
< row
: string
| lc_collate
: string
| string
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| en_US.utf8
< row
: string
| lc_ctype
: string
| string
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| en_US.utf8
< row
: string
| lc_messages
: string
| string
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| en_US.utf8
< row
: string
| lc_monetary
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| en_US.utf8
< row
: string
| lc_numeric
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| en_US.utf8
< row
: string
| lc_time
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| en_US.utf8
< row
: string
| listen_addresses
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
| *
< row
: string
| lo_compat_privileges
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| local_preload_libraries
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
| quote
: string
|
: string
|
< row
: string
| lock_timeout
: string
| integer
: string
| user
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| log_autovacuum_min_duration
: string
| integer
: string
| sighup
: string
| ms
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| -1
< row
: string
| log_checkpoints
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_connections
: string
| bool
: string
| superuser-backend
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_destination
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
| stderr
< row
: string
| log_directory
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| log
< row
: string
| log_disconnections
: string
| bool
: string
| superuser-backend
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_duration
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_error_verbosity
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| terse,default,verbose
: string
| default
< row
: string
| log_executor_stats
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_file_mode
: string
| integer
: string
| sighup
: string
|
: string
| 0
: string
| 511
: string
|
: string
|
: string
| 0600
< row
: string
| log_filename
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| postgresql-%Y-%m-%d_%H%M%S.log
< row
: string
| log_hostname
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_line_prefix
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| %m [%p] 
< row
: string
| log_lock_waits
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_min_duration_sample
: string
| integer
: string
| superuser
: string
| ms
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| -1
< row
: string
| log_min_duration_statement
: string
| integer
: string
| superuser
: string
| ms
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| -1
< row
: string
| log_min_error_statement
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| debug5,debug4,debug3,debug2,debug1,info,notice,warning,error,log,fatal,panic,debug>debug2
: string
| error
< row
: string
| log_min_messages
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| debug5,debug4,debug3,debug2,debug1,info,notice,warning,error,log,fatal,panic,debug>debug2
: string
| warning
< row
: string
| log_parameter_max_length
: string
| integer
: string
| superuser
: string
| B
: string
| -1
: string
| 1073741823
: string
|
: string
|
: string
| -1
< row
: string
| log_parameter_max_length_on_error
: string
| integer
: string
| user
: string
| B
: string
| -1
: string
| 1073741823
: string
|
: string
|
: string
| 0
< row
: string
| log_parser_stats
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_planner_stats
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_replication_commands
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_rotation_age
: string
| integer
: string
| sighup
: string
| min
: string
| 0
: string
| 35791394
: string
|
: string
|
: string
| 1d
< row
: string
| log_rotation_size
: string
| integer
: string
| sighup
: string
| kB
: string
| 0
: string
| 2097151
: string
|
: string
|
: string
| 10MB
< row
: string
| log_statement
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| none,ddl,mod,all
: string
| none
< row
: string
| log_statement_sample_rate
: string
| real
: string
| superuser
: string
|
: string
| 0
: string
| 1
: string
|
: string
|
: string
| 1
< row
: string
| log_statement_stats
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_temp_files
: string
| integer
: string
| superuser
: string
| kB
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| -1
< row
: string
| log_timezone
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| UTC
< row
: string
| log_transaction_sample_rate
: string
| real
: string
| superuser
: string
|
: string
| 0
: string
| 1
: string
|
: string
|
: string
| 0
< row
: string
| log_truncate_on_rotation
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| logging_collector
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| logical_decoding_work_mem
: string
| integer
: string
| user
: string
| kB
: string
| 64
: string
| 2147483647
: string
|
: string
|
: string
| 64MB
< row
: string
| maintenance_io_concurrency
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1000
: string
|
: string
|
: string
| 10
< row
: string
| maintenance_work_mem
: string
| integer
: string
| user
: string
| kB
: string
| 1024
: string
| 2147483647
: string
|
: string
|
: string
| 64MB
< row
: string
| max_connections
: string
| integer
: string
| postmaster
: string
|
: string
| 1
: string
| 262143
: string
|
: string
|
: string
| 100
< row
: string
| max_files_per_process
: string
| integer
: string
| postmaster
: string
|
: string
| 64
: string
| 2147483647
: string
|
: string
|
: string
| 1000
< row
: string
| max_function_args
: string
| integer
: string
| internal
: string
|
: string
| 100
: string
| 100
: string
|
: string
|
: string
| 100
< row
: string
| max_identifier_length
: string
| integer
: string
| internal
: string
|
: string
| 63
: string
| 63
: string
|
: string
|
: string
| 63
< row
: string
| max_index_keys
: string
| integer
: string
| internal
: string
|
: string
| 32
: string
| 32
: string
|
: string
|
: string
| 32
< row
: string
| max_locks_per_transaction
: string
| integer
: string
| postmaster
: string
|
: string
| 10
: string
| 2147483647
: string
|
: string
|
: string
| 64
< row
: string
| max_logical_replication_workers
: string
| integer
: string
| postmaster
: string
|
: string
| 0
: string
| 262143
: string
|
: string
|
: string
| 4
< row
: string
| max_parallel_maintenance_workers
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1024
: string
|
: string
|
: string
| 2
< row
: string
| max_parallel_workers
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1024
: string
|
: string
|
: string
| 8
< row
: string
| max_parallel_workers_per_gather
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1024
: string
|
: string
|
: string
| 2
< row
: string
| max_pred_locks_per_page
: string
| integer
: string
| sighup
: string
|
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 2
< row
: string
| max_pred_locks_per_relation
: string
| integer
: string
| sighup
: string
|
: string
| -2147483648
: string
| 2147483647
: string
|
: string
|
: string
| -2
< row
: string
| max_pred_locks_per_transaction
: string
| integer
: string
| postmaster
: string
|
: string
| 10
: string
| 2147483647
: string
|
: string
|
: string
| 64
< row
: string
| max_prepared_transactions
: string
| integer
: string
| postmaster
: string
|
: string
| 0
: string
| 262143
: string
|
: string
|
: string
| 0
< row
: string
| max_replication_slots
: string
| integer
: string
| postmaster
: string
|
: string
| 0
: string
| 262143
: string
|
: string
|
: string
| 10
< row
: string
| max_slot_wal_keep_size
: string
| integer
: string
| sighup
: string
| MB
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| -1
< row
: string
| max_stack_depth
: string
| integer
: string
| superuser
: string
| kB
: string
| 100
: string
| 2147483647
: string
|
: string
|
: string
| 2MB
< row
: string
| max_standby_archive_delay
: string
| integer
: string
| sighup
: string
| ms
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| 30s
< row
: string
| max_standby_streaming_delay
: string
| integer
: string
| sighup
: string
| ms
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| 30s
< row
: string
| max_sync_workers_per_subscription
: string
| integer
: string
| sighup
: string
|
: string
| 0
: string
| 262143
: string
|
: string
|
: string
| 2
< row
: string
| max_wal_senders
: string
| integer
: string
| postmaster
: string
|
: string
| 0
: string
| 262143
: string
|
: string
|
: string
| 10
< row
: string
| max_wal_size
: string
| integer
: string
| sighup
: string
| MB
: string
| 2
: string
| 2147483647
: string
|
: string
|
: string
| 1GB
< row
: string
| max_worker_processes
: string
| integer
: string
| postmaster
: string
|
: string
| 0
: string
| 262143
: string
|
: string
|
: string
| 8
< row
: string
| min_parallel_index_scan_size
: string
| integer
: string
| user
: string
| 8kB
: string
| 0
: string
| 715827882
: string
|
: string
|
: string
| 512kB
< row
: string
| min_parallel_table_scan_size
: string
| integer
: string
| user
: string
| 8kB
: string
| 0
: string
| 715827882
: string
|
: string
|
: string
| 8MB
< row
: string
| min_wal_size
: string
| integer
: string
| sighup
: string
| MB
: string
| 2
: string
| 2147483647
: string
|
: string
|
: string
| 80MB
< row
: string
| old_snapshot_threshold
: string
| integer
: string
| postmaster
: string
| min
: string
| -1
: string
| 86400
: string
|
: string
|
: string
| -1
< row
: string
| operator_precedence_warning
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| parallel_leader_participation
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| parallel_setup_cost
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1.79769e+308
: string
|
: string
|
: string
| 1000
< row
: string
| parallel_tuple_cost
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1.79769e+308
: string
|
: string
|
: string
| 0.1
< row
: string
| password_encryption
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| md5,scram-sha-256,on>md5,true>md5,yes>md5,1>md5
: string
| md5
< row
: string
| plan_cache_mode
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| auto,force_generic_plan,force_custom_plan
: string
| auto
< row
: string
| port
: string
| integer
: string
| postmaster
: string
|
: string
| 1
: string
| 65535
: string
|
: string
|
: string
| 5432
< row
: string
| post_auth_delay
: string
| integer
: string
| backend
: string
| s
: string
| 0
: string
| 2147
: string
|
: string
|
: string
| 0
< row
: string
| pre_auth_delay
: string
| integer
: string
| sighup
: string
| s
: string
| 0
: string
| 60
: string
|
: string
|
: string
| 0
< row
: string
| primary_conninfo
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| primary_slot_name
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| promote_trigger_file
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| quote_all_identifiers
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| random_page_cost
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1.79769e+308
: string
|
: string
|
: string
| 4
< row
: string
| recovery_end_command
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| recovery_min_apply_delay
: string
| integer
: string
| sighup
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| recovery_target
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| recovery_target_action
: string
| enum
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
| pause,promote,shutdown
: string
| pause
< row
: string
| recovery_target_inclusive
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| recovery_target_lsn
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| recovery_target_name
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| recovery_target_time
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| recovery_target_timeline
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| latest
< row
: string
| recovery_target_xid
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| restart_after_crash
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| restore_command
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| restrict_nonsystem_relation_kind
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
|
< row
: string
| role
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| none
< row
: string
| row_security
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| search_path
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
| quote
: string
|
: string
| "$user", public
< row
: string
| seed
: string
| real
: string
| user
: string
|
: string
| -1
: string
| 1
: string
|
: string
|
: string
| unavailable
< row
: string
| segment_size
: string
| integer
: string
| internal
: string
| 8kB
: string
| 131072
: string
| 131072
: string
|
: string
|
: string
| 1GB
< row
: string
| seq_page_cost
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1.79769e+308
: string
|
: string
|
: string
| 1
< row
: string
| server_encoding
: string
| string
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| UTF8
< row
: string
| server_version
: string
| string
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| 13.23
< row
: string
| server_version_num
: string
| integer
: string
| internal
: string
|
: string
| 130023
: string
| 130023
: string
|
: string
|
: string
| 130023
< row
: string
| session_authorization
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| postgres
< row
: string
| session_preload_libraries
: string
| string
: string
| superuser
: string
|
: string
|
: string
|
: string
| quote
: string
|
: string
|
< row
: string
| session_replication_role
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| origin,replica,local
: string
| origin
< row
: string
| shared_buffers
: string
| integer
: string
| postmaster
: string
| 8kB
: string
| 16
: string
| 1073741823
: string
|
: string
|
: string
| 128MB
< row
: string
| shared_memory_type
: string
| enum
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
| sysv,mmap
: string
| mmap
< row
: string
| shared_preload_libraries
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
|
< row
: string
| ssl
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| ssl_ca_file
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| ssl_cert_file
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| server.crt
< row
: string
| ssl_ciphers
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| HIGH:MEDIUM:+3DES:!aNULL
< row
: string
| ssl_crl_file
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| ssl_dh_params_file
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| ssl_ecdh_curve
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| prime256v1
< row
: string
| ssl_key_file
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| server.key
< row
: string
| ssl_library
: string
| string
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| OpenSSL
< row
: string
| ssl_max_protocol_version
: string
| enum
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
| ,TLSv1,TLSv1.1,TLSv1.2,TLSv1.3
: string
|
< row
: string
| ssl_min_protocol_version
: string
| enum
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
| TLSv1,TLSv1.1,TLSv1.2,TLSv1.3
: string
| TLSv1.2
< row
: string
| ssl_passphrase_command
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| ssl_passphrase_command_supports_reload
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| ssl_prefer_server_ciphers
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| ssl_renegotiation_limit
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 0
: string
|
: string
|
: string
| 0
< row
: string
| standard_conforming_strings
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| statement_timeout
: string
| integer
: string
| user
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| stats_temp_directory
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| pg_stat_tmp
< row
: string
| superuser_reserved_connections
: string
| integer
: string
| postmaster
: string
|
: string
| 0
: string
| 262143
: string
|
: string
|
: string
| 3
< row
: string
| synchronize_seqscans
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| synchronous_commit
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| local,remote_write,remote_apply,on,off,true>on,false>off,yes>on,no>off,1>on,0>off
: string
| on
< row
: string
| synchronous_standby_names
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
|
< row
: string
| syslog_facility
: string
| enum
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
| local0,local1,local2,local3,local4,local5,local6,local7
: string
| local0
< row
: string
| syslog_ident
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| postgres
< row
: string
| syslog_sequence_numbers
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| syslog_split_messages
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| tcp_keepalives_count
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 9
< row
: string
| tcp_keepalives_idle
: string
| integer
: string
| user
: string
| s
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 7200
< row
: string
| tcp_keepalives_interval
: string
| integer
: string
| user
: string
| s
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 75
< row
: string
| tcp_user_timeout
: string
| integer
: string
| user
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| temp_buffers
: string
| integer
: string
| user
: string
| 8kB
: string
| 100
: string
| 1073741823
: string
|
: string
|
: string
| 8MB
< row
: string
| temp_file_limit
: string
| integer
: string
| superuser
: string
| kB
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| -1
< row
: string
| temp_tablespaces
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
| quote
: string
|
: string
|
< row
: string
| TimeZone
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| UTC
< row
: string
| timezone_abbreviations
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| Default
< row
: string
| trace_notify
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| trace_recovery_messages
: string
| enum
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
| debug5,debug4,debug3,debug2,debug1,log,notice,warning,error
: string
| log
< row
: string
| trace_sort
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| track_activities
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| track_activity_query_size
: string
| integer
: string
| postmaster
: string
| B
: string
| 100
: string
| 1048576
: string
|
: string
|
: string
| 1kB
< row
: string
| track_commit_timestamp
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| track_counts
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| track_functions
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| none,pl,all
: string
| none
< row
: string
| track_io_timing
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| transaction_deferrable
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| transaction_isolation
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| serializable,repeatable read,read committed,read uncommitted
: string
| read committed
< row
: string
| transaction_read_only
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| transform_null_equals
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| unix_socket_directories
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| /var/run/postgresql
< row
: string
| unix_socket_group
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| unix_socket_permissions
: string
| integer
: string
| postmaster
: string
|
: string
| 0
: string
| 511
: string
|
: string
|
: string
| 0777
< row
: string
| update_process_title
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| vacuum_cleanup_index_scale_factor
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1e+10
: string
|
: string
|
: string
| 0.1
< row
: string
| vacuum_cost_delay
: string
| real
: string
| user
: string
| ms
: string
| 0
: string
| 100
: string
|
: string
|
: string
| 0
< row
: string
| vacuum_cost_limit
: string
| integer
: string
| user
: string
|
: string
| 1
: string
| 10000
: string
|
: string
|
: string
| 200
< row
: string
| vacuum_cost_page_dirty
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 10000
: string
|
: string
|
: string
| 20
< row
: string
| vacuum_cost_page_hit
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 10000
: string
|
: string
|
: string
| 1
< row
: string
| vacuum_cost_page_miss
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 10000
: string
|
: string
|
: string
| 10
< row
: string
| vacuum_defer_cleanup_age
: string
| integer
: string
| sighup
: string
|
: string
| 0
: string
| 1000000
: string
|
: string
|
: string
| 0
< row
: string
| vacuum_freeze_min_age
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1000000000
: string
|
: string
|
: string
| 50000000
< row
: string
| vacuum_freeze_table_age
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 2000000000
: string
|
: string
|
: string
| 150000000
< row
: string
| vacuum_multixact_freeze_min_age
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1000000000
: string
|
: string
|
: string
| 5000000
< row
: string
| vacuum_multixact_freeze_table_age
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 2000000000
: string
|
: string
|
: string
| 150000000
< row
: string
| wal_block_size
: string
| integer
: string
| internal
: string
|
: string
| 8192
: string
| 8192
: string
|
: string
|
: string
| 8192
< row
: string
| wal_buffers
: string
| integer
: string
| postmaster
: string
| 8kB
: string
| -1
: string
| 262143
: string
|
: string
|
: string
| 4MB
< row
: string
| wal_compression
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| wal_consistency_checking
: string
| string
: string
| superuser
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
|
< row
: string
| wal_init_zero
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| wal_keep_size
: string
| integer
: string
| sighup
: string
| MB
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| wal_level
: string
| enum
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
| minimal,replica,logical
: string
| replica
< row
: string
| wal_log_hints
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| wal_receiver_create_temp_slot
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| wal_receiver_status_interval
: string
| integer
: string
| sighup
: string
| s
: string
| 0
: string
| 2147483
: string
|
: string
|
: string
| 10s
< row
: string
| wal_receiver_timeout
: string
| integer
: string
| sighup
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 1min
< row
: string
| wal_recycle
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| wal_retrieve_retry_interval
: string
| integer
: string
| sighup
: string
| ms
: string
| 1
: string
| 2147483647
: string
|
: string
|
: string
| 5s
< row
: string
| wal_segment_size
: string
| integer
: string
| internal
: string
| B
: string
| 1048576
: string
| 1073741824
: string
|
: string
|
: string
| 16MB
< row
: string
| wal_sender_timeout
: string
| integer
: string
| user
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 1min
< row
: string
| wal_skip_threshold
: string
| integer
: string
| user
: string
| kB
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 2MB
< row
: string
| wal_sync_method
: string
| enum
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
| fsync,fdatasync,open_sync,open_datasync
: string
| fdatasync
< row
: string
| wal_writer_delay
: string
| integer
: string
| sighup
: string
| ms
: string
| 1
: string
| 10000
: string
|
: string
|
: string
| 200ms
< row
: string
| wal_writer_flush_after
: string
| integer
: string
| sighup
: string
| 8kB
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 1MB
< row
: string
| work_mem
: string
| integer
: string
| user
: string
| kB
: string
| 64
: string
| 2147483647
: string
|
: string
|
: string
| 4MB
< row
: string
| xmlbinary
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| base64,hex
: string
| base64
< row
: string
| xmloption
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| content,document
: string
| content
< row
: string
| zero_damaged_pages
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off

== TestConfigurationParameters pg14#1
> exec
| CREATE FUNCTION pg_temp.guc_set(n text, v text) RETURNS text LANGUAGE plpgsql AS $f$
| DECLARE r text;
| BEGIN
|   BEGIN
|     EXECUTE format('SET LOCAL %I = %s', n, v);
|     r := current_setting(n);
|     RAISE EXCEPTION USING ERRCODE = 'OMNI0';
|   EXCEPTION WHEN SQLSTATE 'OMNI0' THEN NULL;
|     WHEN OTHERS THEN r := NULL;
|   END;
|   RETURN r;
| END $f$
< ok 0 -
> exec
| CREATE FUNCTION pg_temp.guc_dummy() RETURNS int LANGUAGE sql AS 'SELECT 1'
< ok 0 -
> exec
| CREATE FUNCTION pg_temp.guc_fn(n text, v text) RETURNS text LANGUAGE plpgsql AS $f$
| DECLARE r text;
| BEGIN
|   BEGIN
|     EXECUTE format('ALTER FUNCTION pg_temp.guc_dummy() SET %I = %s', n, v);
|     SELECT proconfig[1] INTO r FROM pg_proc WHERE oid = 'pg_temp.guc_dummy'::regproc;
|     RAISE EXCEPTION USING ERRCODE = 'OMNI0';
|   EXCEPTION WHEN SQLSTATE 'OMNI0' THEN NULL;
|     WHEN OTHERS THEN r := SQLSTATE || ' ' || SQLERRM;
|   END;
|   RETURN r;
| END $f$
< ok 0 -
> query
| WITH s AS (
|   SELECT name, vartype, coalesce(unit, '') AS unit, context, coalesce(min_val, '') AS min_val, coalesce(max_val, '') AS max_val, enumvals, source, boot_val
|   FROM pg_settings WHERE name NOT LIKE '%.%'
|   UNION ALL
|   SELECT * FROM (VALUES
|     ('is_superuser', 'bool', '', 'internal', '', '', NULL::text[], 'default', 'off'),
|     ('default_with_oids', 'bool', '', 'user', '', '', NULL, 'default', 'off'),
|     ('ssl_renegotiation_limit', 'integer', '', 'user', '0', '0', NULL, 'default', '0'),
|     ('seed', 'real', '', 'user', '-1', '1', NULL, 'default', '0'),
|     ('role', 'string', '', 'user', '', '', NULL, 'default', 'none'),
|     ('session_authorization', 'string', '', 'user', '', '', NULL, 'default', '')) AS hidden
| ), spellings AS (
|   SELECT s.name, c, min(o) AS o FROM s,
|     unnest(s.enumvals || ARRAY['on', 'off', 'true', 'false', 'yes', 'no', '1', '0', 'debug', 'info', 'hot_standby', 'archive']) WITH ORDINALITY AS u(c, o)
|   WHERE s.vartype = 'enum' AND s.context IN ('user', 'superuser')
|   GROUP BY s.name, c
| ), shown AS (
|   SELECT p.name, p.c, p.o, pg_temp.guc_set(p.name, quote_literal(p.c)) AS d, p.c = ANY(s.enumvals) AS listed
|   FROM spellings p JOIN s USING (name)
| )
| SELECT s.name, s.vartype, s.context, s.unit, s.min_val, s.max_val,
|   CASE WHEN pg_temp.guc_fn(s.name, $$'A b', 'c'$$) ~ '^22023 SET .* takes only one argument$' THEN ''
|     WHEN pg_temp.guc_fn(s.name, $$'A b', 'c'$$) LIKE '%="A b", c' THEN 'quote' ELSE 'list' END,
|   CASE WHEN s.vartype <> 'enum' THEN ''
|     WHEN s.context IN ('user', 'superuser') THEN
|       (SELECT string_agg(CASE WHEN d IS NULL OR d = c THEN c ELSE c || '>' || d END, ',' ORDER BY o)
|        FROM shown WHERE shown.name = s.name AND (d IS NOT NULL OR listed))
|     ELSE array_to_string(s.enumvals, ',') END,
|   CASE WHEN s.source = 'client' THEN pg_temp.guc_set(s.name, quote_literal(s.boot_val)) ELSE current_setting(s.name) END
| FROM s ORDER BY lower(s.name)
< result
< column "name" "TEXT"
< column "vartype" "TEXT"
< column "context" "TEXT"
< column "unit" "TEXT"
< column "min_val" "TEXT"
< column "max_val" "TEXT"
< column "case" "TEXT"
< column "array_to_string" "TEXT"
< column "current_setting" "TEXT"
< row
: string
| allow_in_place_tablespaces
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| allow_system_table_mods
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| application_name
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| archive_cleanup_command
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| archive_command
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| (disabled)
< row
: string
| archive_mode
: string
| enum
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
| always,on,off
: string
| off
< row
: string
| archive_timeout
: string
| integer
: string
| sighup
: string
| s
: string
| 0
: string
| 1073741823
: string
|
: string
|
: string
| 0
< row
: string
| array_nulls
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| authentication_timeout
: string
| integer
: string
| sighup
: string
| s
: string
| 1
: string
| 600
: string
|
: string
|
: string
| 1min
< row
: string
| autovacuum
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| autovacuum_analyze_scale_factor
: string
| real
: string
| sighup
: string
|
: string
| 0
: string
| 100
: string
|
: string
|
: string
| 0.1
< row
: string
| autovacuum_analyze_threshold
: string
| integer
: string
| sighup
: string
|
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 50
< row
: string
| autovacuum_freeze_max_age
: string
| integer
: string
| postmaster
: string
|
: string
| 100000
: string
| 2000000000
: string
|
: string
|
: string
| 200000000
< row
: string
| autovacuum_max_workers
: string
| integer
: string
| postmaster
: string
|
: string
| 1
: string
| 262143
: string
|
: string
|
: string
| 3
< row
: string
| autovacuum_multixact_freeze_max_age
: string
| integer
: string
| postmaster
: string
|
: string
| 10000
: string
| 2000000000
: string
|
: string
|
: string
| 400000000
< row
: string
| autovacuum_naptime
: string
| integer
: string
| sighup
: string
| s
: string
| 1
: string
| 2147483
: string
|
: string
|
: string
| 1min
< row
: string
| autovacuum_vacuum_cost_delay
: string
| real
: string
| sighup
: string
| ms
: string
| -1
: string
| 100
: string
|
: string
|
: string
| 2ms
< row
: string
| autovacuum_vacuum_cost_limit
: string
| integer
: string
| sighup
: string
|
: string
| -1
: string
| 10000
: string
|
: string
|
: string
| -1
< row
: string
| autovacuum_vacuum_insert_scale_factor
: string
| real
: string
| sighup
: string
|
: string
| 0
: string
| 100
: string
|
: string
|
: string
| 0.2
< row
: string
| autovacuum_vacuum_insert_threshold
: string
| integer
: string
| sighup
: string
|
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| 1000
< row
: string
| autovacuum_vacuum_scale_factor
: string
| real
: string
| sighup
: string
|
: string
| 0
: string
| 100
: string
|
: string
|
: string
| 0.2
< row
: string
| autovacuum_vacuum_threshold
: string
| integer
: string
| sighup
: string
|
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 50
< row
: string
| autovacuum_work_mem
: string
| integer
: string
| sighup
: string
| kB
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| -1
< row
: string
| backend_flush_after
: string
| integer
: string
| user
: string
| 8kB
: string
| 0
: string
| 256
: string
|
: string
|
: string
| 0
< row
: string
| backslash_quote
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| safe_encoding,on,off,true>on,false>off,yes>on,no>off,1>on,0>off
: string
| safe_encoding
< row
: string
| backtrace_functions
: string
| string
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| bgwriter_delay
: string
| integer
: string
| sighup
: string
| ms
: string
| 10
: string
| 10000
: string
|
: string
|
: string
| 200ms
< row
: string
| bgwriter_flush_after
: string
| integer
: string
| sighup
: string
| 8kB
: string
| 0
: string
| 256
: string
|
: string
|
: string
| 512kB
< row
: string
| bgwriter_lru_maxpages
: string
| integer
: string
| sighup
: string
|
: string
| 0
: string
| 1073741823
: string
|
: string
|
: string
| 100
< row
: string
| bgwriter_lru_multiplier
: string
| real
: string
| sighup
: string
|
: string
| 0
: string
| 10
: string
|
: string
|
: string
| 2
< row
: string
| block_size
: string
| integer
: string
| internal
: string
|
: string
| 8192
: string
| 8192
: string
|
: string
|
: string
| 8192
< row
: string
| bonjour
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| bonjour_name
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| bytea_output
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| escape,hex
: string
| hex
< row
: string
| check_function_bodies
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| checkpoint_completion_target
: string
| real
: string
| sighup
: string
|
: string
| 0
: string
| 1
: string
|
: string
|
: string
| 0.9
< row
: string
| checkpoint_flush_after
: string
| integer
: string
| sighup
: string
| 8kB
: string
| 0
: string
| 256
: string
|
: string
|
: string
| 256kB
< row
: string
| checkpoint_timeout
: string
| integer
: string
| sighup
: string
| s
: string
| 30
: string
| 86400
: string
|
: string
|
: string
| 5min
< row
: string
| checkpoint_warning
: string
| integer
: string
| sighup
: string
| s
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 30s
< row
: string
| client_connection_check_interval
: string
| integer
: string
| user
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| client_encoding
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| UTF8
< row
: string
| client_min_messages
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| debug5,debug4,debug3,debug2,debug1,log,notice,warning,error,debug>debug2,info
: string
| notice
< row
: string
| cluster_name
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| commit_delay
: string
| integer
: string
| superuser
: string
|
: string
| 0
: string
| 100000
: string
|
: string
|
: string
| 0
< row
: string
| commit_siblings
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1000
: string
|
: string
|
: string
| 5
< row
: string
| composite_type_mismatch
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| error,warn,disabled
: string
| error
< row
: string
| compute_query_id
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| auto,regress,on,off,true>on,false>off,yes>on,no>off,1>on,0>off
: string
| auto
< row
: string
| config_file
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| /var/lib/postgresql/data/postgresql.conf
< row
: string
| constraint_exclusion
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| partition,on,off,true>on,false>off,yes>on,no>off,1>on,0>off
: string
| partition
< row
: string
| cpu_index_tuple_cost
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1.79769e+308
: string
|
: string
|
: string
| 0.005
< row
: string
| cpu_operator_cost
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1.79769e+308
: string
|
: string
|
: string
| 0.0025
< row
: string
| cpu_tuple_cost
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1.79769e+308
: string
|
: string
|
: string
| 0.01
< row
: string
| cursor_tuple_fraction
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1
: string
|
: string
|
: string
| 0.1
< row
: string
| data_checksums
: string
| bool
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| data_directory
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| /var/lib/postgresql/data
< row
: string
| data_directory_mode
: string
| integer
: string
| internal
: string
|
: string
| 0
: string
| 511
: string
|
: string
|
: string
| 0700
< row
: string
| data_sync_retry
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| DateStyle
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
| ISO, MDY
< row
: string
| db_user_namespace
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| deadlock_timeout
: string
| integer
: string
| superuser
: string
| ms
: string
| 1
: string
| 2147483647
: string
|
: string
|
: string
| 1s
< row
: string
| debug_assertions
: string
| bool
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| debug_discard_caches
: string
| integer
: string
| superuser
: string
|
: string
| 0
: string
| 0
: string
|
: string
|
: string
| 0
< row
: string
| debug_pretty_print
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| debug_print_parse
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| debug_print_plan
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| debug_print_rewritten
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| default_statistics_target
: string
| integer
: string
| user
: string
|
: string
| 1
: string
| 10000
: string
|
: string
|
: string
| 100
< row
: string
| default_table_access_method
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| heap
< row
: string
| default_tablespace
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| default_text_search_config
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| pg_catalog.english
< row
: string
| default_toast_compression
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| pglz,lz4
: string
| pglz
< row
: string
| default_transaction_deferrable
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| default_transaction_isolation
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| serializable,repeatable read,read committed,read uncommitted
: string
| read committed
< row
: string
| default_transaction_read_only
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| default_with_oids
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| dynamic_library_path
: string
| string
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| $libdir
< row
: string
| dynamic_shared_memory_type
: string
| enum
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
| posix,sysv,mmap
: string
| posix
< row
: string
| effective_cache_size
: string
| integer
: string
| user
: string
| 8kB
: string
| 1
: string
| 2147483647
: string
|
: string
|
: string
| 4GB
< row
: string
| effective_io_concurrency
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1000
: string
|
: string
|
: string
| 1
< row
: string
| enable_async_append
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_bitmapscan
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_gathermerge
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_hashagg
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_hashjoin
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_incremental_sort
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_indexonlyscan
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_indexscan
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_material
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_memoize
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_mergejoin
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_nestloop
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_parallel_append
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_parallel_hash
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_partition_pruning
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_partitionwise_aggregate
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| enable_partitionwise_join
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| enable_seqscan
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_sort
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_tidscan
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| escape_string_warning
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| event_source
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| PostgreSQL
< row
: string
| exit_on_error
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| external_pid_file
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| extra_float_digits
: string
| integer
: string
| user
: string
|
: string
| -15
: string
| 3
: string
|
: string
|
: string
| 1
< row
: string
| force_parallel_mode
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| off,on,regress,true>on,false>off,yes>on,no>off,1>on,0>off
: string
| off
< row
: string
| from_collapse_limit
: string
| integer
: string
| user
: string
|
: string
| 1
: string
| 2147483647
: string
|
: string
|
: string
| 8
< row
: string
| fsync
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| full_page_writes
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| geqo
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| geqo_effort
: string
| integer
: string
| user
: string
|
: string
| 1
: string
| 10
: string
|
: string
|
: string
| 5
< row
: string
| geqo_generations
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| geqo_pool_size
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| geqo_seed
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1
: string
|
: string
|
: string
| 0
< row
: string
| geqo_selection_bias
: string
| real
: string
| user
: string
|
: string
| 1.5
: string
| 2
: string
|
: string
|
: string
| 2
< row
: string
| geqo_threshold
: string
| integer
: string
| user
: string
|
: string
| 2
: string
| 2147483647
: string
|
: string
|
: string
| 12
< row
: string
| gin_fuzzy_search_limit
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| gin_pending_list_limit
: string
| integer
: string
| user
: string
| kB
: string
| 64
: string
| 2147483647
: string
|
: string
|
: string
| 4MB
< row
: string
| hash_mem_multiplier
: string
| real
: string
| user
: string
|
: string
| 1
: string
| 1000
: string
|
: string
|
: string
| 1
< row
: string
| hba_file
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| /var/lib/postgresql/data/pg_hba.conf
< row
: string
| hot_standby
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| hot_standby_feedback
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| huge_page_size
: string
| integer
: string
| postmaster
: string
| kB
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| huge_pages
: string
| enum
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
| off,on,try
: string
| try
< row
: string
| ident_file
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| /var/lib/postgresql/data/pg_ident.conf
< row
: string
| idle_in_transaction_session_timeout
: string
| integer
: string
| user
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| idle_session_timeout
: string
| integer
: string
| user
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| ignore_checksum_failure
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| ignore_invalid_pages
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| ignore_system_indexes
: string
| bool
: string
| backend
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| in_hot_standby
: string
| bool
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| integer_datetimes
: string
| bool
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| IntervalStyle
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| postgres,postgres_verbose,sql_standard,iso_8601
: string
| postgres
< row
: string
| is_superuser
: string
| bool
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| jit
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| jit_above_cost
: string
| real
: string
| user
: string
|
: string
| -1
: string
| 1.79769e+308
: string
|
: string
|
: string
| 100000
< row
: string
| jit_debugging_support
: string
| bool
: string
| superuser-backend
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| jit_dump_bitcode
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| jit_expressions
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| jit_inline_above_cost
: string
| real
: string
| user
: string
|
: string
| -1
: string
| 1.79769e+308
: string
|
: string
|
: string
| 500000
< row
: string
| jit_optimize_above_cost
: string
| real
: string
| user
: string
|
: string
| -1
: string
| 1.79769e+308
: string
|
: string
|
: string
| 500000
< row
: string
| jit_profiling_support
: string
| bool
: string
| superuser-backend
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| jit_provider
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| llvmjit
< row
: string
| jit_tuple_deforming
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| join_collapse_limit
: string
| integer
: string
| user
: string
|
: string
| 1
: string
| 2147483647
: string
|
: string
|
: string
| 8
< row
: string
| krb_caseins_users
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| krb_server_keyfile
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| FILE:/usr/local/etc/postgresql/krb5.keytab
< row
: string
| lc_collate
: string
| string
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| en_US.utf8
< row
: string
| lc_ctype
: string
| string
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| en_US.utf8
< row
: string
| lc_messages
: string
| string
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| en_US.utf8
< row
: string
| lc_monetary
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| en_US.utf8
< row
: string
| lc_numeric
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| en_US.utf8
< row
: string
| lc_time
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| en_US.utf8
< row
: string
| listen_addresses
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
| *
< row
: string
| lo_compat_privileges
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| local_preload_libraries
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
| quote
: string
|
: string
|
< row
: string
| lock_timeout
: string
| integer
: string
| user
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| log_autovacuum_min_duration
: string
| integer
: string
| sighup
: string
| ms
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| -1
< row
: string
| log_checkpoints
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_connections
: string
| bool
: string
| superuser-backend
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_destination
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
| stderr
< row
: string
| log_directory
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| log
< row
: string
| log_disconnections
: string
| bool
: string
| superuser-backend
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_duration
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_error_verbosity
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| terse,default,verbose
: string
| default
< row
: string
| log_executor_stats
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_file_mode
: string
| integer
: string
| sighup
: string
|
: string
| 0
: string
| 511
: string
|
: string
|
: string
| 0600
< row
: string
| log_filename
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| postgresql-%Y-%m-%d_%H%M%S.log
< row
: string
| log_hostname
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_line_prefix
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| %m [%p] 
< row
: string
| log_lock_waits
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_min_duration_sample
: string
| integer
: string
| superuser
: string
| ms
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| -1
< row
: string
| log_min_duration_statement
: string
| integer
: string
| superuser
: string
| ms
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| -1
< row
: string
| log_min_error_statement
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| debug5,debug4,debug3,debug2,debug1,info,notice,warning,error,log,fatal,panic,debug>debug2
: string
| error
< row
: string
| log_min_messages
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| debug5,debug4,debug3,debug2,debug1,info,notice,warning,error,log,fatal,panic,debug>debug2
: string
| warning
< row
: string
| log_parameter_max_length
: string
| integer
: string
| superuser
: string
| B
: string
| -1
: string
| 1073741823
: string
|
: string
|
: string
| -1
< row
: string
| log_parameter_max_length_on_error
: string
| integer
: string
| user
: string
| B
: string
| -1
: string
| 1073741823
: string
|
: string
|
: string
| 0
< row
: string
| log_parser_stats
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_planner_stats
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_recovery_conflict_waits
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_replication_commands
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_rotation_age
: string
| integer
: string
| sighup
: string
| min
: string
| 0
: string
| 35791394
: string
|
: string
|
: string
| 1d
< row
: string
| log_rotation_size
: string
| integer
: string
| sighup
: string
| kB
: string
| 0
: string
| 2097151
: string
|
: string
|
: string
| 10MB
< row
: string
| log_statement
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| none,ddl,mod,all
: string
| none
< row
: string
| log_statement_sample_rate
: string
| real
: string
| superuser
: string
|
: string
| 0
: string
| 1
: string
|
: string
|
: string
| 1
< row
: string
| log_statement_stats
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_temp_files
: string
| integer
: string
| superuser
: string
| kB
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| -1
< row
: string
| log_timezone
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| UTC
< row
: string
| log_transaction_sample_rate
: string
| real
: string
| superuser
: string
|
: string
| 0
: string
| 1
: string
|
: string
|
: string
| 0
< row
: string
| log_truncate_on_rotation
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| logging_collector
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| logical_decoding_work_mem
: string
| integer
: string
| user
: string
| kB
: string
| 64
: string
| 2147483647
: string
|
: string
|
: string
| 64MB
< row
: string
| maintenance_io_concurrency
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1000
: string
|
: string
|
: string
| 10
< row
: string
| maintenance_work_mem
: string
| integer
: string
| user
: string
| kB
: string
| 1024
: string
| 2147483647
: string
|
: string
|
: string
| 64MB
< row
: string
| max_connections
: string
| integer
: string
| postmaster
: string
|
: string
| 1
: string
| 262143
: string
|
: string
|
: string
| 100
< row
: string
| max_files_per_process
: string
| integer
: string
| postmaster
: string
|
: string
| 64
: string
| 2147483647
: string
|
: string
|
: string
| 1000
< row
: string
| max_function_args
: string
| integer
: string
| internal
: string
|
: string
| 100
: string
| 100
: string
|
: string
|
: string
| 100
< row
: string
| max_identifier_length
: string
| integer
: string
| internal
: string
|
: string
| 63
: string
| 63
: string
|
: string
|
: string
| 63
< row
: string
| max_index_keys
: string
| integer
: string
| internal
: string
|
: string
| 32
: string
| 32
: string
|
: string
|
: string
| 32
< row
: string
| max_locks_per_transaction
: string
| integer
: string
| postmaster
: string
|
: string
| 10
: string
| 2147483647
: string
|
: string
|
: string
| 64
< row
: string
| max_logical_replication_workers
: string
| integer
: string
| postmaster
: string
|
: string
| 0
: string
| 262143
: string
|
: string
|
: string
| 4
< row
: string
| max_parallel_maintenance_workers
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1024
: string
|
: string
|
: string
| 2
< row
: string
| max_parallel_workers
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1024
: string
|
: string
|
: string
| 8
< row
: string
| max_parallel_workers_per_gather
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1024
: string
|
: string
|
: string
| 2
< row
: string
| max_pred_locks_per_page
: string
| integer
: string
| sighup
: string
|
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 2
< row
: string
| max_pred_locks_per_relation
: string
| integer
: string
| sighup
: string
|
: string
| -2147483648
: string
| 2147483647
: string
|
: string
|
: string
| -2
< row
: string
| max_pred_locks_per_transaction
: string
| integer
: string
| postmaster
: string
|
: string
| 10
: string
| 2147483647
: string
|
: string
|
: string
| 64
< row
: string
| max_prepared_transactions
: string
| integer
: string
| postmaster
: string
|
: string
| 0
: string
| 262143
: string
|
: string
|
: string
| 0
< row
: string
| max_replication_slots
: string
| integer
: string
| postmaster
: string
|
: string
| 0
: string
| 262143
: string
|
: string
|
: string
| 10
< row
: string
| max_slot_wal_keep_size
: string
| integer
: string
| sighup
: string
| MB
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| -1
< row
: string
| max_stack_depth
: string
| integer
: string
| superuser
: string
| kB
: string
| 100
: string
| 2147483647
: string
|
: string
|
: string
| 2MB
< row
: string
| max_standby_archive_delay
: string
| integer
: string
| sighup
: string
| ms
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| 30s
< row
: string
| max_standby_streaming_delay
: string
| integer
: string
| sighup
: string
| ms
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| 30s
< row
: string
| max_sync_workers_per_subscription
: string
| integer
: string
| sighup
: string
|
: string
| 0
: string
| 262143
: string
|
: string
|
: string
| 2
< row
: string
| max_wal_senders
: string
| integer
: string
| postmaster
: string
|
: string
| 0
: string
| 262143
: string
|
: string
|
: string
| 10
< row
: string
| max_wal_size
: string
| integer
: string
| sighup
: string
| MB
: string
| 2
: string
| 2147483647
: string
|
: string
|
: string
| 1GB
< row
: string
| max_worker_processes
: string
| integer
: string
| postmaster
: string
|
: string
| 0
: string
| 262143
: string
|
: string
|
: string
| 8
< row
: string
| min_dynamic_shared_memory
: string
| integer
: string
| postmaster
: string
| MB
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| min_parallel_index_scan_size
: string
| integer
: string
| user
: string
| 8kB
: string
| 0
: string
| 715827882
: string
|
: string
|
: string
| 512kB
< row
: string
| min_parallel_table_scan_size
: string
| integer
: string
| user
: string
| 8kB
: string
| 0
: string
| 715827882
: string
|
: string
|
: string
| 8MB
< row
: string
| min_wal_size
: string
| integer
: string
| sighup
: string
| MB
: string
| 2
: string
| 2147483647
: string
|
: string
|
: string
| 80MB
< row
: string
| old_snapshot_threshold
: string
| integer
: string
| postmaster
: string
| min
: string
| -1
: string
| 86400
: string
|
: string
|
: string
| -1
< row
: string
| output_plugin_libraries
: string
| string
: string
| superuser
: string
|
: string
|
: string
|
: string
| quote
: string
|
: string
| pgoutput, test_decoding
< row
: string
| parallel_leader_participation
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| parallel_setup_cost
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1.79769e+308
: string
|
: string
|
: string
| 1000
< row
: string
| parallel_tuple_cost
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1.79769e+308
: string
|
: string
|
: string
| 0.1
< row
: string
| password_encryption
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| md5,scram-sha-256
: string
| scram-sha-256
< row
: string
| plan_cache_mode
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| auto,force_generic_plan,force_custom_plan
: string
| auto
< row
: string
| port
: string
| integer
: string
| postmaster
: string
|
: string
| 1
: string
| 65535
: string
|
: string
|
: string
| 5432
< row
: string
| post_auth_delay
: string
| integer
: string
| backend
: string
| s
: string
| 0
: string
| 2147
: string
|
: string
|
: string
| 0
< row
: string
| pre_auth_delay
: string
| integer
: string
| sighup
: string
| s
: string
| 0
: string
| 60
: string
|
: string
|
: string
| 0
< row
: string
| primary_conninfo
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| primary_slot_name
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| promote_trigger_file
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| quote_all_identifiers
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| random_page_cost
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1.79769e+308
: string
|
: string
|
: string
| 4
< row
: string
| recovery_end_command
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| recovery_init_sync_method
: string
| enum
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
| fsync,syncfs
: string
| fsync
< row
: string
| recovery_min_apply_delay
: string
| integer
: string
| sighup
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| recovery_target
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| recovery_target_action
: string
| enum
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
| pause,promote,shutdown
: string
| pause
< row
: string
| recovery_target_inclusive
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| recovery_target_lsn
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| recovery_target_name
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| recovery_target_time
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| recovery_target_timeline
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| latest
< row
: string
| recovery_target_xid
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| remove_temp_files_after_crash
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| restart_after_crash
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| restore_command
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| restrict_nonsystem_relation_kind
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
|
< row
: string
| role
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| none
< row
: string
| row_security
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| search_path
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
| quote
: string
|
: string
| "$user", public
< row
: string
| seed
: string
| real
: string
| user
: string
|
: string
| -1
: string
| 1
: string
|
: string
|
: string
| unavailable
< row
: string
| segment_size
: string
| integer
: string
| internal
: string
| 8kB
: string
| 131072
: string
| 131072
: string
|
: string
|
: string
| 1GB
< row
: string
| seq_page_cost
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1.79769e+308
: string
|
: string
|
: string
| 1
< row
: string
| server_encoding
: string
| string
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| UTF8
< row
: string
| server_version
: string
| string
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| 14.25
< row
: string
| server_version_num
: string
| integer
: string
| internal
: string
|
: string
| 140025
: string
| 140025
: string
|
: string
|
: string
| 140025
< row
: string
| session_authorization
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| postgres
< row
: string
| session_preload_libraries
: string
| string
: string
| superuser
: string
|
: string
|
: string
|
: string
| quote
: string
|
: string
|
< row
: string
| session_replication_role
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| origin,replica,local
: string
| origin
< row
: string
| shared_buffers
: string
| integer
: string
| postmaster
: string
| 8kB
: string
| 16
: string
| 1073741823
: string
|
: string
|
: string
| 128MB
< row
: string
| shared_memory_type
: string
| enum
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
| sysv,mmap
: string
| mmap
< row
: string
| shared_preload_libraries
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
|
< row
: string
| ssl
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| ssl_ca_file
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| ssl_cert_file
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| server.crt
< row
: string
| ssl_ciphers
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| HIGH:MEDIUM:+3DES:!aNULL
< row
: string
| ssl_crl_dir
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| ssl_crl_file
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| ssl_dh_params_file
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| ssl_ecdh_curve
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| prime256v1
< row
: string
| ssl_key_file
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| server.key
< row
: string
| ssl_library
: string
| string
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| OpenSSL
< row
: string
| ssl_max_protocol_version
: string
| enum
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
| ,TLSv1,TLSv1.1,TLSv1.2,TLSv1.3
: string
|
< row
: string
| ssl_min_protocol_version
: string
| enum
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
| TLSv1,TLSv1.1,TLSv1.2,TLSv1.3
: string
| TLSv1.2
< row
: string
| ssl_passphrase_command
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| ssl_passphrase_command_supports_reload
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| ssl_prefer_server_ciphers
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| ssl_renegotiation_limit
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 0
: string
|
: string
|
: string
| 0
< row
: string
| standard_conforming_strings
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| statement_timeout
: string
| integer
: string
| user
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| stats_temp_directory
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| pg_stat_tmp
< row
: string
| superuser_reserved_connections
: string
| integer
: string
| postmaster
: string
|
: string
| 0
: string
| 262143
: string
|
: string
|
: string
| 3
< row
: string
| synchronize_seqscans
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| synchronous_commit
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| local,remote_write,remote_apply,on,off,true>on,false>off,yes>on,no>off,1>on,0>off
: string
| on
< row
: string
| synchronous_standby_names
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
|
< row
: string
| syslog_facility
: string
| enum
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
| local0,local1,local2,local3,local4,local5,local6,local7
: string
| local0
< row
: string
| syslog_ident
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| postgres
< row
: string
| syslog_sequence_numbers
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| syslog_split_messages
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| tcp_keepalives_count
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 9
< row
: string
| tcp_keepalives_idle
: string
| integer
: string
| user
: string
| s
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 7200
< row
: string
| tcp_keepalives_interval
: string
| integer
: string
| user
: string
| s
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 75
< row
: string
| tcp_user_timeout
: string
| integer
: string
| user
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| temp_buffers
: string
| integer
: string
| user
: string
| 8kB
: string
| 100
: string
| 1073741823
: string
|
: string
|
: string
| 8MB
< row
: string
| temp_file_limit
: string
| integer
: string
| superuser
: string
| kB
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| -1
< row
: string
| temp_tablespaces
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
| quote
: string
|
: string
|
< row
: string
| TimeZone
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| UTC
< row
: string
| timezone_abbreviations
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| Default
< row
: string
| trace_notify
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| trace_recovery_messages
: string
| enum
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
| debug5,debug4,debug3,debug2,debug1,log,notice,warning,error
: string
| log
< row
: string
| trace_sort
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| track_activities
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| track_activity_query_size
: string
| integer
: string
| postmaster
: string
| B
: string
| 100
: string
| 1048576
: string
|
: string
|
: string
| 1kB
< row
: string
| track_commit_timestamp
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| track_counts
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| track_functions
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| none,pl,all
: string
| none
< row
: string
| track_io_timing
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| track_wal_io_timing
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| transaction_deferrable
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| transaction_isolation
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| serializable,repeatable read,read committed,read uncommitted
: string
| read committed
< row
: string
| transaction_read_only
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| transform_null_equals
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| unix_socket_directories
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
| /var/run/postgresql
< row
: string
| unix_socket_group
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| unix_socket_permissions
: string
| integer
: string
| postmaster
: string
|
: string
| 0
: string
| 511
: string
|
: string
|
: string
| 0777
< row
: string
| update_process_title
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| vacuum_cost_delay
: string
| real
: string
| user
: string
| ms
: string
| 0
: string
| 100
: string
|
: string
|
: string
| 0
< row
: string
| vacuum_cost_limit
: string
| integer
: string
| user
: string
|
: string
| 1
: string
| 10000
: string
|
: string
|
: string
| 200
< row
: string
| vacuum_cost_page_dirty
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 10000
: string
|
: string
|
: string
| 20
< row
: string
| vacuum_cost_page_hit
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 10000
: string
|
: string
|
: string
| 1
< row
: string
| vacuum_cost_page_miss
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 10000
: string
|
: string
|
: string
| 2
< row
: string
| vacuum_defer_cleanup_age
: string
| integer
: string
| sighup
: string
|
: string
| 0
: string
| 1000000
: string
|
: string
|
: string
| 0
< row
: string
| vacuum_failsafe_age
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 2100000000
: string
|
: string
|
: string
| 1600000000
< row
: string
| vacuum_freeze_min_age
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1000000000
: string
|
: string
|
: string
| 50000000
< row
: string
| vacuum_freeze_table_age
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 2000000000
: string
|
: string
|
: string
| 150000000
< row
: string
| vacuum_multixact_failsafe_age
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 2100000000
: string
|
: string
|
: string
| 1600000000
< row
: string
| vacuum_multixact_freeze_min_age
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1000000000
: string
|
: string
|
: string
| 5000000
< row
: string
| vacuum_multixact_freeze_table_age
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 2000000000
: string
|
: string
|
: string
| 150000000
< row
: string
| wal_block_size
: string
| integer
: string
| internal
: string
|
: string
| 8192
: string
| 8192
: string
|
: string
|
: string
| 8192
< row
: string
| wal_buffers
: string
| integer
: string
| postmaster
: string
| 8kB
: string
| -1
: string
| 262143
: string
|
: string
|
: string
| 4MB
< row
: string
| wal_compression
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| wal_consistency_checking
: string
| string
: string
| superuser
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
|
< row
: string
| wal_init_zero
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| wal_keep_size
: string
| integer
: string
| sighup
: string
| MB
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| wal_level
: string
| enum
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
| minimal,replica,logical
: string
| replica
< row
: string
| wal_log_hints
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| wal_receiver_create_temp_slot
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| wal_receiver_status_interval
: string
| integer
: string
| sighup
: string
| s
: string
| 0
: string
| 2147483
: string
|
: string
|
: string
| 10s
< row
: string
| wal_receiver_timeout
: string
| integer
: string
| sighup
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 1min
< row
: string
| wal_recycle
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| wal_retrieve_retry_interval
: string
| integer
: string
| sighup
: string
| ms
: string
| 1
: string
| 2147483647
: string
|
: string
|
: string
| 5s
< row
: string
| wal_segment_size
: string
| integer
: string
| internal
: string
| B
: string
| 1048576
: string
| 1073741824
: string
|
: string
|
: string
| 16MB
< row
: string
| wal_sender_timeout
: string
| integer
: string
| user
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 1min
< row
: string
| wal_skip_threshold
: string
| integer
: string
| user
: string
| kB
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 2MB
< row
: string
| wal_sync_method
: string
| enum
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
| fsync,fdatasync,open_sync,open_datasync
: string
| fdatasync
< row
: string
| wal_writer_delay
: string
| integer
: string
| sighup
: string
| ms
: string
| 1
: string
| 10000
: string
|
: string
|
: string
| 200ms
< row
: string
| wal_writer_flush_after
: string
| integer
: string
| sighup
: string
| 8kB
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 1MB
< row
: string
| work_mem
: string
| integer
: string
| user
: string
| kB
: string
| 64
: string
| 2147483647
: string
|
: string
|
: string
| 4MB
< row
: string
| xmlbinary
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| base64,hex
: string
| base64
< row
: string
| xmloption
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| content,document
: string
| content
< row
: string
| zero_damaged_pages
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off

== TestConfigurationParameters pg15#1
> exec
| CREATE FUNCTION pg_temp.guc_set(n text, v text) RETURNS text LANGUAGE plpgsql AS $f$
| DECLARE r text;
| BEGIN
|   BEGIN
|     EXECUTE format('SET LOCAL %I = %s', n, v);
|     r := current_setting(n);
|     RAISE EXCEPTION USING ERRCODE = 'OMNI0';
|   EXCEPTION WHEN SQLSTATE 'OMNI0' THEN NULL;
|     WHEN OTHERS THEN r := NULL;
|   END;
|   RETURN r;
| END $f$
< ok 0 -
> exec
| CREATE FUNCTION pg_temp.guc_dummy() RETURNS int LANGUAGE sql AS 'SELECT 1'
< ok 0 -
> exec
| CREATE FUNCTION pg_temp.guc_fn(n text, v text) RETURNS text LANGUAGE plpgsql AS $f$
| DECLARE r text;
| BEGIN
|   BEGIN
|     EXECUTE format('ALTER FUNCTION pg_temp.guc_dummy() SET %I = %s', n, v);
|     SELECT proconfig[1] INTO r FROM pg_proc WHERE oid = 'pg_temp.guc_dummy'::regproc;
|     RAISE EXCEPTION USING ERRCODE = 'OMNI0';
|   EXCEPTION WHEN SQLSTATE 'OMNI0' THEN NULL;
|     WHEN OTHERS THEN r := SQLSTATE || ' ' || SQLERRM;
|   END;
|   RETURN r;
| END $f$
< ok 0 -
> query
| WITH s AS (
|   SELECT name, vartype, coalesce(unit, '') AS unit, context, coalesce(min_val, '') AS min_val, coalesce(max_val, '') AS max_val, enumvals, source, boot_val
|   FROM pg_settings WHERE name NOT LIKE '%.%'
|   UNION ALL
|   SELECT * FROM (VALUES
|     ('is_superuser', 'bool', '', 'internal', '', '', NULL::text[], 'default', 'off'),
|     ('default_with_oids', 'bool', '', 'user', '', '', NULL, 'default', 'off'),
|     ('ssl_renegotiation_limit', 'integer', '', 'user', '0', '0', NULL, 'default', '0'),
|     ('seed', 'real', '', 'user', '-1', '1', NULL, 'default', '0'),
|     ('role', 'string', '', 'user', '', '', NULL, 'default', 'none'),
|     ('session_authorization', 'string', '', 'user', '', '', NULL, 'default', '')) AS hidden
| ), spellings AS (
|   SELECT s.name, c, min(o) AS o FROM s,
|     unnest(s.enumvals || ARRAY['on', 'off', 'true', 'false', 'yes', 'no', '1', '0', 'debug', 'info', 'hot_standby', 'archive']) WITH ORDINALITY AS u(c, o)
|   WHERE s.vartype = 'enum' AND s.context IN ('user', 'superuser')
|   GROUP BY s.name, c
| ), shown AS (
|   SELECT p.name, p.c, p.o, pg_temp.guc_set(p.name, quote_literal(p.c)) AS d, p.c = ANY(s.enumvals) AS listed
|   FROM spellings p JOIN s USING (name)
| )
| SELECT s.name, s.vartype, s.context, s.unit, s.min_val, s.max_val,
|   CASE WHEN pg_temp.guc_fn(s.name, $$'A b', 'c'$$) ~ '^22023 SET .* takes only one argument$' THEN ''
|     WHEN pg_temp.guc_fn(s.name, $$'A b', 'c'$$) LIKE '%="A b", c' THEN 'quote' ELSE 'list' END,
|   CASE WHEN s.vartype <> 'enum' THEN ''
|     WHEN s.context IN ('user', 'superuser') THEN
|       (SELECT string_agg(CASE WHEN d IS NULL OR d = c THEN c ELSE c || '>' || d END, ',' ORDER BY o)
|        FROM shown WHERE shown.name = s.name AND (d IS NOT NULL OR listed))
|     ELSE array_to_string(s.enumvals, ',') END,
|   CASE WHEN s.source = 'client' THEN pg_temp.guc_set(s.name, quote_literal(s.boot_val)) ELSE current_setting(s.name) END
| FROM s ORDER BY lower(s.name)
< result
< column "name" "TEXT"
< column "vartype" "TEXT"
< column "context" "TEXT"
< column "unit" "TEXT"
< column "min_val" "TEXT"
< column "max_val" "TEXT"
< column "case" "TEXT"
< column "array_to_string" "TEXT"
< column "current_setting" "TEXT"
< row
: string
| allow_in_place_tablespaces
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| allow_system_table_mods
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| application_name
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| archive_cleanup_command
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| archive_command
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| (disabled)
< row
: string
| archive_library
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| archive_mode
: string
| enum
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
| always,on,off
: string
| off
< row
: string
| archive_timeout
: string
| integer
: string
| sighup
: string
| s
: string
| 0
: string
| 1073741823
: string
|
: string
|
: string
| 0
< row
: string
| array_nulls
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| authentication_timeout
: string
| integer
: string
| sighup
: string
| s
: string
| 1
: string
| 600
: string
|
: string
|
: string
| 1min
< row
: string
| autovacuum
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| autovacuum_analyze_scale_factor
: string
| real
: string
| sighup
: string
|
: string
| 0
: string
| 100
: string
|
: string
|
: string
| 0.1
< row
: string
| autovacuum_analyze_threshold
: string
| integer
: string
| sighup
: string
|
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 50
< row
: string
| autovacuum_freeze_max_age
: string
| integer
: string
| postmaster
: string
|
: string
| 100000
: string
| 2000000000
: string
|
: string
|
: string
| 200000000
< row
: string
| autovacuum_max_workers
: string
| integer
: string
| postmaster
: string
|
: string
| 1
: string
| 262143
: string
|
: string
|
: string
| 3
< row
: string
| autovacuum_multixact_freeze_max_age
: string
| integer
: string
| postmaster
: string
|
: string
| 10000
: string
| 2000000000
: string
|
: string
|
: string
| 400000000
< row
: string
| autovacuum_naptime
: string
| integer
: string
| sighup
: string
| s
: string
| 1
: string
| 2147483
: string
|
: string
|
: string
| 1min
< row
: string
| autovacuum_vacuum_cost_delay
: string
| real
: string
| sighup
: string
| ms
: string
| -1
: string
| 100
: string
|
: string
|
: string
| 2ms
< row
: string
| autovacuum_vacuum_cost_limit
: string
| integer
: string
| sighup
: string
|
: string
| -1
: string
| 10000
: string
|
: string
|
: string
| -1
< row
: string
| autovacuum_vacuum_insert_scale_factor
: string
| real
: string
| sighup
: string
|
: string
| 0
: string
| 100
: string
|
: string
|
: string
| 0.2
< row
: string
| autovacuum_vacuum_insert_threshold
: string
| integer
: string
| sighup
: string
|
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| 1000
< row
: string
| autovacuum_vacuum_scale_factor
: string
| real
: string
| sighup
: string
|
: string
| 0
: string
| 100
: string
|
: string
|
: string
| 0.2
< row
: string
| autovacuum_vacuum_threshold
: string
| integer
: string
| sighup
: string
|
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 50
< row
: string
| autovacuum_work_mem
: string
| integer
: string
| sighup
: string
| kB
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| -1
< row
: string
| backend_flush_after
: string
| integer
: string
| user
: string
| 8kB
: string
| 0
: string
| 256
: string
|
: string
|
: string
| 0
< row
: string
| backslash_quote
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| safe_encoding,on,off,true>on,false>off,yes>on,no>off,1>on,0>off
: string
| safe_encoding
< row
: string
| backtrace_functions
: string
| string
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| bgwriter_delay
: string
| integer
: string
| sighup
: string
| ms
: string
| 10
: string
| 10000
: string
|
: string
|
: string
| 200ms
< row
: string
| bgwriter_flush_after
: string
| integer
: string
| sighup
: string
| 8kB
: string
| 0
: string
| 256
: string
|
: string
|
: string
| 512kB
< row
: string
| bgwriter_lru_maxpages
: string
| integer
: string
| sighup
: string
|
: string
| 0
: string
| 1073741823
: string
|
: string
|
: string
| 100
< row
: string
| bgwriter_lru_multiplier
: string
| real
: string
| sighup
: string
|
: string
| 0
: string
| 10
: string
|
: string
|
: string
| 2
< row
: string
| block_size
: string
| integer
: string
| internal
: string
|
: string
| 8192
: string
| 8192
: string
|
: string
|
: string
| 8192
< row
: string
| bonjour
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| bonjour_name
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| bytea_output
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| escape,hex
: string
| hex
< row
: string
| check_function_bodies
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| checkpoint_completion_target
: string
| real
: string
| sighup
: string
|
: string
| 0
: string
| 1
: string
|
: string
|
: string
| 0.9
< row
: string
| checkpoint_flush_after
: string
| integer
: string
| sighup
: string
| 8kB
: string
| 0
: string
| 256
: string
|
: string
|
: string
| 256kB
< row
: string
| checkpoint_timeout
: string
| integer
: string
| sighup
: string
| s
: string
| 30
: string
| 86400
: string
|
: string
|
: string
| 5min
< row
: string
| checkpoint_warning
: string
| integer
: string
| sighup
: string
| s
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 30s
< row
: string
| client_connection_check_interval
: string
| integer
: string
| user
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| client_encoding
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| UTF8
< row
: string
| client_min_messages
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| debug5,debug4,debug3,debug2,debug1,log,notice,warning,error,debug>debug2,info
: string
| notice
< row
: string
| cluster_name
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| commit_delay
: string
| integer
: string
| superuser
: string
|
: string
| 0
: string
| 100000
: string
|
: string
|
: string
| 0
< row
: string
| commit_siblings
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1000
: string
|
: string
|
: string
| 5
< row
: string
| composite_type_mismatch
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| error,warn,disabled
: string
| error
< row
: string
| compute_query_id
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| auto,regress,on,off,true>on,false>off,yes>on,no>off,1>on,0>off
: string
| auto
< row
: string
| config_file
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| /var/lib/postgresql/data/postgresql.conf
< row
: string
| constraint_exclusion
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| partition,on,off,true>on,false>off,yes>on,no>off,1>on,0>off
: string
| partition
< row
: string
| cpu_index_tuple_cost
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1.79769e+308
: string
|
: string
|
: string
| 0.005
< row
: string
| cpu_operator_cost
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1.79769e+308
: string
|
: string
|
: string
| 0.0025
< row
: string
| cpu_tuple_cost
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1.79769e+308
: string
|
: string
|
: string
| 0.01
< row
: string
| cursor_tuple_fraction
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1
: string
|
: string
|
: string
| 0.1
< row
: string
| data_checksums
: string
| bool
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| data_directory
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| /var/lib/postgresql/data
< row
: string
| data_directory_mode
: string
| integer
: string
| internal
: string
|
: string
| 0
: string
| 511
: string
|
: string
|
: string
| 0700
< row
: string
| data_sync_retry
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| DateStyle
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
| ISO, MDY
< row
: string
| db_user_namespace
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| deadlock_timeout
: string
| integer
: string
| superuser
: string
| ms
: string
| 1
: string
| 2147483647
: string
|
: string
|
: string
| 1s
< row
: string
| debug_assertions
: string
| bool
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| debug_discard_caches
: string
| integer
: string
| superuser
: string
|
: string
| 0
: string
| 0
: string
|
: string
|
: string
| 0
< row
: string
| debug_pretty_print
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| debug_print_parse
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| debug_print_plan
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| debug_print_rewritten
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| default_statistics_target
: string
| integer
: string
| user
: string
|
: string
| 1
: string
| 10000
: string
|
: string
|
: string
| 100
< row
: string
| default_table_access_method
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| heap
< row
: string
| default_tablespace
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| default_text_search_config
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| pg_catalog.english
< row
: string
| default_toast_compression
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| pglz,lz4
: string
| pglz
< row
: string
| default_transaction_deferrable
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| default_transaction_isolation
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| serializable,repeatable read,read committed,read uncommitted
: string
| read committed
< row
: string
| default_transaction_read_only
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| default_with_oids
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| dynamic_library_path
: string
| string
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| $libdir
< row
: string
| dynamic_shared_memory_type
: string
| enum
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
| posix,sysv,mmap
: string
| posix
< row
: string
| effective_cache_size
: string
| integer
: string
| user
: string
| 8kB
: string
| 1
: string
| 2147483647
: string
|
: string
|
: string
| 4GB
< row
: string
| effective_io_concurrency
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1000
: string
|
: string
|
: string
| 1
< row
: string
| enable_async_append
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_bitmapscan
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_gathermerge
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_hashagg
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_hashjoin
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_incremental_sort
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_indexonlyscan
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_indexscan
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_material
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_memoize
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_mergejoin
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_nestloop
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_parallel_append
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_parallel_hash
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_partition_pruning
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_partitionwise_aggregate
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| enable_partitionwise_join
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| enable_seqscan
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_sort
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_tidscan
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| escape_string_warning
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| event_source
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| PostgreSQL
< row
: string
| exit_on_error
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| external_pid_file
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| extra_float_digits
: string
| integer
: string
| user
: string
|
: string
| -15
: string
| 3
: string
|
: string
|
: string
| 1
< row
: string
| force_parallel_mode
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| off,on,regress,true>on,false>off,yes>on,no>off,1>on,0>off
: string
| off
< row
: string
| from_collapse_limit
: string
| integer
: string
| user
: string
|
: string
| 1
: string
| 2147483647
: string
|
: string
|
: string
| 8
< row
: string
| fsync
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| full_page_writes
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| geqo
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| geqo_effort
: string
| integer
: string
| user
: string
|
: string
| 1
: string
| 10
: string
|
: string
|
: string
| 5
< row
: string
| geqo_generations
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| geqo_pool_size
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| geqo_seed
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1
: string
|
: string
|
: string
| 0
< row
: string
| geqo_selection_bias
: string
| real
: string
| user
: string
|
: string
| 1.5
: string
| 2
: string
|
: string
|
: string
| 2
< row
: string
| geqo_threshold
: string
| integer
: string
| user
: string
|
: string
| 2
: string
| 2147483647
: string
|
: string
|
: string
| 12
< row
: string
| gin_fuzzy_search_limit
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| gin_pending_list_limit
: string
| integer
: string
| user
: string
| kB
: string
| 64
: string
| 2147483647
: string
|
: string
|
: string
| 4MB
< row
: string
| hash_mem_multiplier
: string
| real
: string
| user
: string
|
: string
| 1
: string
| 1000
: string
|
: string
|
: string
| 2
< row
: string
| hba_file
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| /var/lib/postgresql/data/pg_hba.conf
< row
: string
| hot_standby
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| hot_standby_feedback
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| huge_page_size
: string
| integer
: string
| postmaster
: string
| kB
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| huge_pages
: string
| enum
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
| off,on,try
: string
| try
< row
: string
| ident_file
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| /var/lib/postgresql/data/pg_ident.conf
< row
: string
| idle_in_transaction_session_timeout
: string
| integer
: string
| user
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| idle_session_timeout
: string
| integer
: string
| user
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| ignore_checksum_failure
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| ignore_invalid_pages
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| ignore_system_indexes
: string
| bool
: string
| backend
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| in_hot_standby
: string
| bool
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| integer_datetimes
: string
| bool
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| IntervalStyle
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| postgres,postgres_verbose,sql_standard,iso_8601
: string
| postgres
< row
: string
| is_superuser
: string
| bool
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| jit
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| jit_above_cost
: string
| real
: string
| user
: string
|
: string
| -1
: string
| 1.79769e+308
: string
|
: string
|
: string
| 100000
< row
: string
| jit_debugging_support
: string
| bool
: string
| superuser-backend
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| jit_dump_bitcode
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| jit_expressions
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| jit_inline_above_cost
: string
| real
: string
| user
: string
|
: string
| -1
: string
| 1.79769e+308
: string
|
: string
|
: string
| 500000
< row
: string
| jit_optimize_above_cost
: string
| real
: string
| user
: string
|
: string
| -1
: string
| 1.79769e+308
: string
|
: string
|
: string
| 500000
< row
: string
| jit_profiling_support
: string
| bool
: string
| superuser-backend
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| jit_provider
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| llvmjit
< row
: string
| jit_tuple_deforming
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| join_collapse_limit
: string
| integer
: string
| user
: string
|
: string
| 1
: string
| 2147483647
: string
|
: string
|
: string
| 8
< row
: string
| krb_caseins_users
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| krb_server_keyfile
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| FILE:/usr/local/etc/postgresql/krb5.keytab
< row
: string
| lc_collate
: string
| string
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| en_US.utf8
< row
: string
| lc_ctype
: string
| string
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| en_US.utf8
< row
: string
| lc_messages
: string
| string
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| en_US.utf8
< row
: string
| lc_monetary
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| en_US.utf8
< row
: string
| lc_numeric
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| en_US.utf8
< row
: string
| lc_time
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| en_US.utf8
< row
: string
| listen_addresses
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
| *
< row
: string
| lo_compat_privileges
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| local_preload_libraries
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
| quote
: string
|
: string
|
< row
: string
| lock_timeout
: string
| integer
: string
| user
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| log_autovacuum_min_duration
: string
| integer
: string
| sighup
: string
| ms
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| 10min
< row
: string
| log_checkpoints
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| log_connections
: string
| bool
: string
| superuser-backend
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_destination
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
| stderr
< row
: string
| log_directory
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| log
< row
: string
| log_disconnections
: string
| bool
: string
| superuser-backend
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_duration
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_error_verbosity
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| terse,default,verbose
: string
| default
< row
: string
| log_executor_stats
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_file_mode
: string
| integer
: string
| sighup
: string
|
: string
| 0
: string
| 511
: string
|
: string
|
: string
| 0600
< row
: string
| log_filename
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| postgresql-%Y-%m-%d_%H%M%S.log
< row
: string
| log_hostname
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_line_prefix
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| %m [%p] 
< row
: string
| log_lock_waits
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_min_duration_sample
: string
| integer
: string
| superuser
: string
| ms
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| -1
< row
: string
| log_min_duration_statement
: string
| integer
: string
| superuser
: string
| ms
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| -1
< row
: string
| log_min_error_statement
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| debug5,debug4,debug3,debug2,debug1,info,notice,warning,error,log,fatal,panic,debug>debug2
: string
| error
< row
: string
| log_min_messages
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| debug5,debug4,debug3,debug2,debug1,info,notice,warning,error,log,fatal,panic,debug>debug2
: string
| warning
< row
: string
| log_parameter_max_length
: string
| integer
: string
| superuser
: string
| B
: string
| -1
: string
| 1073741823
: string
|
: string
|
: string
| -1
< row
: string
| log_parameter_max_length_on_error
: string
| integer
: string
| user
: string
| B
: string
| -1
: string
| 1073741823
: string
|
: string
|
: string
| 0
< row
: string
| log_parser_stats
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_planner_stats
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_recovery_conflict_waits
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_replication_commands
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_rotation_age
: string
| integer
: string
| sighup
: string
| min
: string
| 0
: string
| 35791394
: string
|
: string
|
: string
| 1d
< row
: string
| log_rotation_size
: string
| integer
: string
| sighup
: string
| kB
: string
| 0
: string
| 2097151
: string
|
: string
|
: string
| 10MB
< row
: string
| log_startup_progress_interval
: string
| integer
: string
| sighup
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 10s
< row
: string
| log_statement
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| none,ddl,mod,all
: string
| none
< row
: string
| log_statement_sample_rate
: string
| real
: string
| superuser
: string
|
: string
| 0
: string
| 1
: string
|
: string
|
: string
| 1
< row
: string
| log_statement_stats
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_temp_files
: string
| integer
: string
| superuser
: string
| kB
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| -1
< row
: string
| log_timezone
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| UTC
< row
: string
| log_transaction_sample_rate
: string
| real
: string
| superuser
: string
|
: string
| 0
: string
| 1
: string
|
: string
|
: string
| 0
< row
: string
| log_truncate_on_rotation
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| logging_collector
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| logical_decoding_work_mem
: string
| integer
: string
| user
: string
| kB
: string
| 64
: string
| 2147483647
: string
|
: string
|
: string
| 64MB
< row
: string
| maintenance_io_concurrency
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1000
: string
|
: string
|
: string
| 10
< row
: string
| maintenance_work_mem
: string
| integer
: string
| user
: string
| kB
: string
| 1024
: string
| 2147483647
: string
|
: string
|
: string
| 64MB
< row
: string
| max_connections
: string
| integer
: string
| postmaster
: string
|
: string
| 1
: string
| 262143
: string
|
: string
|
: string
| 100
< row
: string
| max_files_per_process
: string
| integer
: string
| postmaster
: string
|
: string
| 64
: string
| 2147483647
: string
|
: string
|
: string
| 1000
< row
: string
| max_function_args
: string
| integer
: string
| internal
: string
|
: string
| 100
: string
| 100
: string
|
: string
|
: string
| 100
< row
: string
| max_identifier_length
: string
| integer
: string
| internal
: string
|
: string
| 63
: string
| 63
: string
|
: string
|
: string
| 63
< row
: string
| max_index_keys
: string
| integer
: string
| internal
: string
|
: string
| 32
: string
| 32
: string
|
: string
|
: string
| 32
< row
: string
| max_locks_per_transaction
: string
| integer
: string
| postmaster
: string
|
: string
| 10
: string
| 2147483647
: string
|
: string
|
: string
| 64
< row
: string
| max_logical_replication_workers
: string
| integer
: string
| postmaster
: string
|
: string
| 0
: string
| 262143
: string
|
: string
|
: string
| 4
< row
: string
| max_parallel_maintenance_workers
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1024
: string
|
: string
|
: string
| 2
< row
: string
| max_parallel_workers
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1024
: string
|
: string
|
: string
| 8
< row
: string
| max_parallel_workers_per_gather
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1024
: string
|
: string
|
: string
| 2
< row
: string
| max_pred_locks_per_page
: string
| integer
: string
| sighup
: string
|
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 2
< row
: string
| max_pred_locks_per_relation
: string
| integer
: string
| sighup
: string
|
: string
| -2147483648
: string
| 2147483647
: string
|
: string
|
: string
| -2
< row
: string
| max_pred_locks_per_transaction
: string
| integer
: string
| postmaster
: string
|
: string
| 10
: string
| 2147483647
: string
|
: string
|
: string
| 64
< row
: string
| max_prepared_transactions
: string
| integer
: string
| postmaster
: string
|
: string
| 0
: string
| 262143
: string
|
: string
|
: string
| 0
< row
: string
| max_replication_slots
: string
| integer
: string
| postmaster
: string
|
: string
| 0
: string
| 262143
: string
|
: string
|
: string
| 10
< row
: string
| max_slot_wal_keep_size
: string
| integer
: string
| sighup
: string
| MB
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| -1
< row
: string
| max_stack_depth
: string
| integer
: string
| superuser
: string
| kB
: string
| 100
: string
| 2147483647
: string
|
: string
|
: string
| 2MB
< row
: string
| max_standby_archive_delay
: string
| integer
: string
| sighup
: string
| ms
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| 30s
< row
: string
| max_standby_streaming_delay
: string
| integer
: string
| sighup
: string
| ms
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| 30s
< row
: string
| max_sync_workers_per_subscription
: string
| integer
: string
| sighup
: string
|
: string
| 0
: string
| 262143
: string
|
: string
|
: string
| 2
< row
: string
| max_wal_senders
: string
| integer
: string
| postmaster
: string
|
: string
| 0
: string
| 262143
: string
|
: string
|
: string
| 10
< row
: string
| max_wal_size
: string
| integer
: string
| sighup
: string
| MB
: string
| 2
: string
| 2147483647
: string
|
: string
|
: string
| 1GB
< row
: string
| max_worker_processes
: string
| integer
: string
| postmaster
: string
|
: string
| 0
: string
| 262143
: string
|
: string
|
: string
| 8
< row
: string
| min_dynamic_shared_memory
: string
| integer
: string
| postmaster
: string
| MB
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| min_parallel_index_scan_size
: string
| integer
: string
| user
: string
| 8kB
: string
| 0
: string
| 715827882
: string
|
: string
|
: string
| 512kB
< row
: string
| min_parallel_table_scan_size
: string
| integer
: string
| user
: string
| 8kB
: string
| 0
: string
| 715827882
: string
|
: string
|
: string
| 8MB
< row
: string
| min_wal_size
: string
| integer
: string
| sighup
: string
| MB
: string
| 2
: string
| 2147483647
: string
|
: string
|
: string
| 80MB
< row
: string
| old_snapshot_threshold
: string
| integer
: string
| postmaster
: string
| min
: string
| -1
: string
| 86400
: string
|
: string
|
: string
| -1
< row
: string
| output_plugin_libraries
: string
| string
: string
| superuser
: string
|
: string
|
: string
|
: string
| quote
: string
|
: string
| pgoutput, test_decoding
< row
: string
| parallel_leader_participation
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| parallel_setup_cost
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1.79769e+308
: string
|
: string
|
: string
| 1000
< row
: string
| parallel_tuple_cost
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1.79769e+308
: string
|
: string
|
: string
| 0.1
< row
: string
| password_encryption
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| md5,scram-sha-256
: string
| scram-sha-256
< row
: string
| plan_cache_mode
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| auto,force_generic_plan,force_custom_plan
: string
| auto
< row
: string
| port
: string
| integer
: string
| postmaster
: string
|
: string
| 1
: string
| 65535
: string
|
: string
|
: string
| 5432
< row
: string
| post_auth_delay
: string
| integer
: string
| backend
: string
| s
: string
| 0
: string
| 2147
: string
|
: string
|
: string
| 0
< row
: string
| pre_auth_delay
: string
| integer
: string
| sighup
: string
| s
: string
| 0
: string
| 60
: string
|
: string
|
: string
| 0
< row
: string
| primary_conninfo
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| primary_slot_name
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| promote_trigger_file
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| quote_all_identifiers
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| random_page_cost
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1.79769e+308
: string
|
: string
|
: string
| 4
< row
: string
| recovery_end_command
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| recovery_init_sync_method
: string
| enum
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
| fsync,syncfs
: string
| fsync
< row
: string
| recovery_min_apply_delay
: string
| integer
: string
| sighup
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| recovery_prefetch
: string
| enum
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
| off,on,try
: string
| try
< row
: string
| recovery_target
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| recovery_target_action
: string
| enum
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
| pause,promote,shutdown
: string
| pause
< row
: string
| recovery_target_inclusive
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| recovery_target_lsn
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| recovery_target_name
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| recovery_target_time
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| recovery_target_timeline
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| latest
< row
: string
| recovery_target_xid
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| recursive_worktable_factor
: string
| real
: string
| user
: string
|
: string
| 0.001
: string
| 1e+06
: string
|
: string
|
: string
| 10
< row
: string
| remove_temp_files_after_crash
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| restart_after_crash
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| restore_command
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| restrict_nonsystem_relation_kind
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
|
< row
: string
| role
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| none
< row
: string
| row_security
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| search_path
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
| quote
: string
|
: string
| "$user", public
< row
: string
| seed
: string
| real
: string
| user
: string
|
: string
| -1
: string
| 1
: string
|
: string
|
: string
| unavailable
< row
: string
| segment_size
: string
| integer
: string
| internal
: string
| 8kB
: string
| 131072
: string
| 131072
: string
|
: string
|
: string
| 1GB
< row
: string
| seq_page_cost
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1.79769e+308
: string
|
: string
|
: string
| 1
< row
: string
| server_encoding
: string
| string
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| UTF8
< row
: string
| server_version
: string
| string
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| 15.20
< row
: string
| server_version_num
: string
| integer
: string
| internal
: string
|
: string
| 150020
: string
| 150020
: string
|
: string
|
: string
| 150020
< row
: string
| session_authorization
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| postgres
< row
: string
| session_preload_libraries
: string
| string
: string
| superuser
: string
|
: string
|
: string
|
: string
| quote
: string
|
: string
|
< row
: string
| session_replication_role
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| origin,replica,local
: string
| origin
< row
: string
| shared_buffers
: string
| integer
: string
| postmaster
: string
| 8kB
: string
| 16
: string
| 1073741823
: string
|
: string
|
: string
| 128MB
< row
: string
| shared_memory_size
: string
| integer
: string
| internal
: string
| MB
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 143MB
< row
: string
| shared_memory_size_in_huge_pages
: string
| integer
: string
| internal
: string
|
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| 72
< row
: string
| shared_memory_type
: string
| enum
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
| sysv,mmap
: string
| mmap
< row
: string
| shared_preload_libraries
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
|
< row
: string
| ssl
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| ssl_ca_file
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| ssl_cert_file
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| server.crt
< row
: string
| ssl_ciphers
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| HIGH:MEDIUM:+3DES:!aNULL
< row
: string
| ssl_crl_dir
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| ssl_crl_file
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| ssl_dh_params_file
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| ssl_ecdh_curve
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| prime256v1
< row
: string
| ssl_key_file
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| server.key
< row
: string
| ssl_library
: string
| string
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| OpenSSL
< row
: string
| ssl_max_protocol_version
: string
| enum
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
| ,TLSv1,TLSv1.1,TLSv1.2,TLSv1.3
: string
|
< row
: string
| ssl_min_protocol_version
: string
| enum
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
| TLSv1,TLSv1.1,TLSv1.2,TLSv1.3
: string
| TLSv1.2
< row
: string
| ssl_passphrase_command
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| ssl_passphrase_command_supports_reload
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| ssl_prefer_server_ciphers
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| ssl_renegotiation_limit
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 0
: string
|
: string
|
: string
| 0
< row
: string
| standard_conforming_strings
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| statement_timeout
: string
| integer
: string
| user
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| stats_fetch_consistency
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| none,cache,snapshot
: string
| cache
< row
: string
| superuser_reserved_connections
: string
| integer
: string
| postmaster
: string
|
: string
| 0
: string
| 262143
: string
|
: string
|
: string
| 3
< row
: string
| synchronize_seqscans
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| synchronous_commit
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| local,remote_write,remote_apply,on,off,true>on,false>off,yes>on,no>off,1>on,0>off
: string
| on
< row
: string
| synchronous_standby_names
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
|
< row
: string
| syslog_facility
: string
| enum
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
| local0,local1,local2,local3,local4,local5,local6,local7
: string
| local0
< row
: string
| syslog_ident
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| postgres
< row
: string
| syslog_sequence_numbers
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| syslog_split_messages
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| tcp_keepalives_count
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 9
< row
: string
| tcp_keepalives_idle
: string
| integer
: string
| user
: string
| s
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 7200
< row
: string
| tcp_keepalives_interval
: string
| integer
: string
| user
: string
| s
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 75
< row
: string
| tcp_user_timeout
: string
| integer
: string
| user
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| temp_buffers
: string
| integer
: string
| user
: string
| 8kB
: string
| 100
: string
| 1073741823
: string
|
: string
|
: string
| 8MB
< row
: string
| temp_file_limit
: string
| integer
: string
| superuser
: string
| kB
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| -1
< row
: string
| temp_tablespaces
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
| quote
: string
|
: string
|
< row
: string
| TimeZone
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| UTC
< row
: string
| timezone_abbreviations
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| Default
< row
: string
| trace_notify
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| trace_recovery_messages
: string
| enum
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
| debug5,debug4,debug3,debug2,debug1,log,notice,warning,error
: string
| log
< row
: string
| trace_sort
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| track_activities
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| track_activity_query_size
: string
| integer
: string
| postmaster
: string
| B
: string
| 100
: string
| 1048576
: string
|
: string
|
: string
| 1kB
< row
: string
| track_commit_timestamp
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| track_counts
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| track_functions
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| none,pl,all
: string
| none
< row
: string
| track_io_timing
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| track_wal_io_timing
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| transaction_deferrable
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| transaction_isolation
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| serializable,repeatable read,read committed,read uncommitted
: string
| read committed
< row
: string
| transaction_read_only
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| transform_null_equals
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| unix_socket_directories
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
| /var/run/postgresql
< row
: string
| unix_socket_group
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| unix_socket_permissions
: string
| integer
: string
| postmaster
: string
|
: string
| 0
: string
| 511
: string
|
: string
|
: string
| 0777
< row
: string
| update_process_title
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| vacuum_cost_delay
: string
| real
: string
| user
: string
| ms
: string
| 0
: string
| 100
: string
|
: string
|
: string
| 0
< row
: string
| vacuum_cost_limit
: string
| integer
: string
| user
: string
|
: string
| 1
: string
| 10000
: string
|
: string
|
: string
| 200
< row
: string
| vacuum_cost_page_dirty
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 10000
: string
|
: string
|
: string
| 20
< row
: string
| vacuum_cost_page_hit
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 10000
: string
|
: string
|
: string
| 1
< row
: string
| vacuum_cost_page_miss
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 10000
: string
|
: string
|
: string
| 2
< row
: string
| vacuum_defer_cleanup_age
: string
| integer
: string
| sighup
: string
|
: string
| 0
: string
| 1000000
: string
|
: string
|
: string
| 0
< row
: string
| vacuum_failsafe_age
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 2100000000
: string
|
: string
|
: string
| 1600000000
< row
: string
| vacuum_freeze_min_age
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1000000000
: string
|
: string
|
: string
| 50000000
< row
: string
| vacuum_freeze_table_age
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 2000000000
: string
|
: string
|
: string
| 150000000
< row
: string
| vacuum_multixact_failsafe_age
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 2100000000
: string
|
: string
|
: string
| 1600000000
< row
: string
| vacuum_multixact_freeze_min_age
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1000000000
: string
|
: string
|
: string
| 5000000
< row
: string
| vacuum_multixact_freeze_table_age
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 2000000000
: string
|
: string
|
: string
| 150000000
< row
: string
| wal_block_size
: string
| integer
: string
| internal
: string
|
: string
| 8192
: string
| 8192
: string
|
: string
|
: string
| 8192
< row
: string
| wal_buffers
: string
| integer
: string
| postmaster
: string
| 8kB
: string
| -1
: string
| 262143
: string
|
: string
|
: string
| 4MB
< row
: string
| wal_compression
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| pglz,lz4,zstd,on>pglz,off,true>pglz,false>off,yes>pglz,no>off,1>pglz,0>off
: string
| off
< row
: string
| wal_consistency_checking
: string
| string
: string
| superuser
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
|
< row
: string
| wal_decode_buffer_size
: string
| integer
: string
| postmaster
: string
| B
: string
| 65536
: string
| 1073741823
: string
|
: string
|
: string
| 512kB
< row
: string
| wal_init_zero
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| wal_keep_size
: string
| integer
: string
| sighup
: string
| MB
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| wal_level
: string
| enum
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
| minimal,replica,logical
: string
| replica
< row
: string
| wal_log_hints
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| wal_receiver_create_temp_slot
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| wal_receiver_status_interval
: string
| integer
: string
| sighup
: string
| s
: string
| 0
: string
| 2147483
: string
|
: string
|
: string
| 10s
< row
: string
| wal_receiver_timeout
: string
| integer
: string
| sighup
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 1min
< row
: string
| wal_recycle
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| wal_retrieve_retry_interval
: string
| integer
: string
| sighup
: string
| ms
: string
| 1
: string
| 2147483647
: string
|
: string
|
: string
| 5s
< row
: string
| wal_segment_size
: string
| integer
: string
| internal
: string
| B
: string
| 1048576
: string
| 1073741824
: string
|
: string
|
: string
| 16MB
< row
: string
| wal_sender_timeout
: string
| integer
: string
| user
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 1min
< row
: string
| wal_skip_threshold
: string
| integer
: string
| user
: string
| kB
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 2MB
< row
: string
| wal_sync_method
: string
| enum
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
| fsync,fdatasync,open_sync,open_datasync
: string
| fdatasync
< row
: string
| wal_writer_delay
: string
| integer
: string
| sighup
: string
| ms
: string
| 1
: string
| 10000
: string
|
: string
|
: string
| 200ms
< row
: string
| wal_writer_flush_after
: string
| integer
: string
| sighup
: string
| 8kB
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 1MB
< row
: string
| work_mem
: string
| integer
: string
| user
: string
| kB
: string
| 64
: string
| 2147483647
: string
|
: string
|
: string
| 4MB
< row
: string
| xmlbinary
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| base64,hex
: string
| base64
< row
: string
| xmloption
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| content,document
: string
| content
< row
: string
| zero_damaged_pages
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off

== TestConfigurationParameters pg16#1
> exec
| CREATE FUNCTION pg_temp.guc_set(n text, v text) RETURNS text LANGUAGE plpgsql AS $f$
| DECLARE r text;
| BEGIN
|   BEGIN
|     EXECUTE format('SET LOCAL %I = %s', n, v);
|     r := current_setting(n);
|     RAISE EXCEPTION USING ERRCODE = 'OMNI0';
|   EXCEPTION WHEN SQLSTATE 'OMNI0' THEN NULL;
|     WHEN OTHERS THEN r := NULL;
|   END;
|   RETURN r;
| END $f$
< ok 0 -
> exec
| CREATE FUNCTION pg_temp.guc_dummy() RETURNS int LANGUAGE sql AS 'SELECT 1'
< ok 0 -
> exec
| CREATE FUNCTION pg_temp.guc_fn(n text, v text) RETURNS text LANGUAGE plpgsql AS $f$
| DECLARE r text;
| BEGIN
|   BEGIN
|     EXECUTE format('ALTER FUNCTION pg_temp.guc_dummy() SET %I = %s', n, v);
|     SELECT proconfig[1] INTO r FROM pg_proc WHERE oid = 'pg_temp.guc_dummy'::regproc;
|     RAISE EXCEPTION USING ERRCODE = 'OMNI0';
|   EXCEPTION WHEN SQLSTATE 'OMNI0' THEN NULL;
|     WHEN OTHERS THEN r := SQLSTATE || ' ' || SQLERRM;
|   END;
|   RETURN r;
| END $f$
< ok 0 -
> query
| WITH s AS (
|   SELECT name, vartype, coalesce(unit, '') AS unit, context, coalesce(min_val, '') AS min_val, coalesce(max_val, '') AS max_val, enumvals, source, boot_val
|   FROM pg_settings WHERE name NOT LIKE '%.%'
|   UNION ALL
|   SELECT * FROM (VALUES
|     ('is_superuser', 'bool', '', 'internal', '', '', NULL::text[], 'default', 'off'),
|     ('default_with_oids', 'bool', '', 'user', '', '', NULL, 'default', 'off'),
|     ('ssl_renegotiation_limit', 'integer', '', 'user', '0', '0', NULL, 'default', '0'),
|     ('seed', 'real', '', 'user', '-1', '1', NULL, 'default', '0'),
|     ('role', 'string', '', 'user', '', '', NULL, 'default', 'none'),
|     ('session_authorization', 'string', '', 'user', '', '', NULL, 'default', '')) AS hidden
| ), spellings AS (
|   SELECT s.name, c, min(o) AS o FROM s,
|     unnest(s.enumvals || ARRAY['on', 'off', 'true', 'false', 'yes', 'no', '1', '0', 'debug', 'info', 'hot_standby', 'archive']) WITH ORDINALITY AS u(c, o)
|   WHERE s.vartype = 'enum' AND s.context IN ('user', 'superuser')
|   GROUP BY s.name, c
| ), shown AS (
|   SELECT p.name, p.c, p.o, pg_temp.guc_set(p.name, quote_literal(p.c)) AS d, p.c = ANY(s.enumvals) AS listed
|   FROM spellings p JOIN s USING (name)
| )
| SELECT s.name, s.vartype, s.context, s.unit, s.min_val, s.max_val,
|   CASE WHEN pg_temp.guc_fn(s.name, $$'A b', 'c'$$) ~ '^22023 SET .* takes only one argument$' THEN ''
|     WHEN pg_temp.guc_fn(s.name, $$'A b', 'c'$$) LIKE '%="A b", c' THEN 'quote' ELSE 'list' END,
|   CASE WHEN s.vartype <> 'enum' THEN ''
|     WHEN s.context IN ('user', 'superuser') THEN
|       (SELECT string_agg(CASE WHEN d IS NULL OR d = c THEN c ELSE c || '>' || d END, ',' ORDER BY o)
|        FROM shown WHERE shown.name = s.name AND (d IS NOT NULL OR listed))
|     ELSE array_to_string(s.enumvals, ',') END,
|   CASE WHEN s.source = 'client' THEN pg_temp.guc_set(s.name, quote_literal(s.boot_val)) ELSE current_setting(s.name) END
| FROM s ORDER BY lower(s.name)
< result
< column "name" "TEXT"
< column "vartype" "TEXT"
< column "context" "TEXT"
< column "unit" "TEXT"
< column "min_val" "TEXT"
< column "max_val" "TEXT"
< column "case" "TEXT"
< column "array_to_string" "TEXT"
< column "current_setting" "TEXT"
< row
: string
| allow_in_place_tablespaces
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| allow_system_table_mods
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| application_name
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| archive_cleanup_command
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| archive_command
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| (disabled)
< row
: string
| archive_library
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| archive_mode
: string
| enum
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
| always,on,off
: string
| off
< row
: string
| archive_timeout
: string
| integer
: string
| sighup
: string
| s
: string
| 0
: string
| 1073741823
: string
|
: string
|
: string
| 0
< row
: string
| array_nulls
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| authentication_timeout
: string
| integer
: string
| sighup
: string
| s
: string
| 1
: string
| 600
: string
|
: string
|
: string
| 1min
< row
: string
| autovacuum
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| autovacuum_analyze_scale_factor
: string
| real
: string
| sighup
: string
|
: string
| 0
: string
| 100
: string
|
: string
|
: string
| 0.1
< row
: string
| autovacuum_analyze_threshold
: string
| integer
: string
| sighup
: string
|
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 50
< row
: string
| autovacuum_freeze_max_age
: string
| integer
: string
| postmaster
: string
|
: string
| 100000
: string
| 2000000000
: string
|
: string
|
: string
| 200000000
< row
: string
| autovacuum_max_workers
: string
| integer
: string
| postmaster
: string
|
: string
| 1
: string
| 262143
: string
|
: string
|
: string
| 3
< row
: string
| autovacuum_multixact_freeze_max_age
: string
| integer
: string
| postmaster
: string
|
: string
| 10000
: string
| 2000000000
: string
|
: string
|
: string
| 400000000
< row
: string
| autovacuum_naptime
: string
| integer
: string
| sighup
: string
| s
: string
| 1
: string
| 2147483
: string
|
: string
|
: string
| 1min
< row
: string
| autovacuum_vacuum_cost_delay
: string
| real
: string
| sighup
: string
| ms
: string
| -1
: string
| 100
: string
|
: string
|
: string
| 2ms
< row
: string
| autovacuum_vacuum_cost_limit
: string
| integer
: string
| sighup
: string
|
: string
| -1
: string
| 10000
: string
|
: string
|
: string
| -1
< row
: string
| autovacuum_vacuum_insert_scale_factor
: string
| real
: string
| sighup
: string
|
: string
| 0
: string
| 100
: string
|
: string
|
: string
| 0.2
< row
: string
| autovacuum_vacuum_insert_threshold
: string
| integer
: string
| sighup
: string
|
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| 1000
< row
: string
| autovacuum_vacuum_scale_factor
: string
| real
: string
| sighup
: string
|
: string
| 0
: string
| 100
: string
|
: string
|
: string
| 0.2
< row
: string
| autovacuum_vacuum_threshold
: string
| integer
: string
| sighup
: string
|
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 50
< row
: string
| autovacuum_work_mem
: string
| integer
: string
| sighup
: string
| kB
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| -1
< row
: string
| backend_flush_after
: string
| integer
: string
| user
: string
| 8kB
: string
| 0
: string
| 256
: string
|
: string
|
: string
| 0
< row
: string
| backslash_quote
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| safe_encoding,on,off,true>on,false>off,yes>on,no>off,1>on,0>off
: string
| safe_encoding
< row
: string
| backtrace_functions
: string
| string
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| bgwriter_delay
: string
| integer
: string
| sighup
: string
| ms
: string
| 10
: string
| 10000
: string
|
: string
|
: string
| 200ms
< row
: string
| bgwriter_flush_after
: string
| integer
: string
| sighup
: string
| 8kB
: string
| 0
: string
| 256
: string
|
: string
|
: string
| 512kB
< row
: string
| bgwriter_lru_maxpages
: string
| integer
: string
| sighup
: string
|
: string
| 0
: string
| 1073741823
: string
|
: string
|
: string
| 100
< row
: string
| bgwriter_lru_multiplier
: string
| real
: string
| sighup
: string
|
: string
| 0
: string
| 10
: string
|
: string
|
: string
| 2
< row
: string
| block_size
: string
| integer
: string
| internal
: string
|
: string
| 8192
: string
| 8192
: string
|
: string
|
: string
| 8192
< row
: string
| bonjour
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| bonjour_name
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| bytea_output
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| escape,hex
: string
| hex
< row
: string
| check_function_bodies
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| checkpoint_completion_target
: string
| real
: string
| sighup
: string
|
: string
| 0
: string
| 1
: string
|
: string
|
: string
| 0.9
< row
: string
| checkpoint_flush_after
: string
| integer
: string
| sighup
: string
| 8kB
: string
| 0
: string
| 256
: string
|
: string
|
: string
| 256kB
< row
: string
| checkpoint_timeout
: string
| integer
: string
| sighup
: string
| s
: string
| 30
: string
| 86400
: string
|
: string
|
: string
| 5min
< row
: string
| checkpoint_warning
: string
| integer
: string
| sighup
: string
| s
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 30s
< row
: string
| client_connection_check_interval
: string
| integer
: string
| user
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| client_encoding
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| UTF8
< row
: string
| client_min_messages
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| debug5,debug4,debug3,debug2,debug1,log,notice,warning,error,debug>debug2,info
: string
| notice
< row
: string
| cluster_name
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| commit_delay
: string
| integer
: string
| superuser
: string
|
: string
| 0
: string
| 100000
: string
|
: string
|
: string
| 0
< row
: string
| commit_siblings
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1000
: string
|
: string
|
: string
| 5
< row
: string
| composite_type_mismatch
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| error,warn,disabled
: string
| error
< row
: string
| compute_query_id
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| auto,regress,on,off,true>on,false>off,yes>on,no>off,1>on,0>off
: string
| auto
< row
: string
| config_file
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| /var/lib/postgresql/data/postgresql.conf
< row
: string
| constraint_exclusion
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| partition,on,off,true>on,false>off,yes>on,no>off,1>on,0>off
: string
| partition
< row
: string
| cpu_index_tuple_cost
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1.79769e+308
: string
|
: string
|
: string
| 0.005
< row
: string
| cpu_operator_cost
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1.79769e+308
: string
|
: string
|
: string
| 0.0025
< row
: string
| cpu_tuple_cost
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1.79769e+308
: string
|
: string
|
: string
| 0.01
< row
: string
| createrole_self_grant
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
|
< row
: string
| cursor_tuple_fraction
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1
: string
|
: string
|
: string
| 0.1
< row
: string
| data_checksums
: string
| bool
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| data_directory
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| /var/lib/postgresql/data
< row
: string
| data_directory_mode
: string
| integer
: string
| internal
: string
|
: string
| 0
: string
| 511
: string
|
: string
|
: string
| 0700
< row
: string
| data_sync_retry
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| DateStyle
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
| ISO, MDY
< row
: string
| db_user_namespace
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| deadlock_timeout
: string
| integer
: string
| superuser
: string
| ms
: string
| 1
: string
| 2147483647
: string
|
: string
|
: string
| 1s
< row
: string
| debug_assertions
: string
| bool
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| debug_discard_caches
: string
| integer
: string
| superuser
: string
|
: string
| 0
: string
| 0
: string
|
: string
|
: string
| 0
< row
: string
| debug_io_direct
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
|
< row
: string
| debug_logical_replication_streaming
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| buffered,immediate
: string
| buffered
< row
: string
| debug_parallel_query
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| off,on,regress,true>on,false>off,yes>on,no>off,1>on,0>off
: string
| off
< row
: string
| debug_pretty_print
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| debug_print_parse
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| debug_print_plan
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| debug_print_rewritten
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| default_statistics_target
: string
| integer
: string
| user
: string
|
: string
| 1
: string
| 10000
: string
|
: string
|
: string
| 100
< row
: string
| default_table_access_method
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| heap
< row
: string
| default_tablespace
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| default_text_search_config
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| pg_catalog.english
< row
: string
| default_toast_compression
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| pglz,lz4
: string
| pglz
< row
: string
| default_transaction_deferrable
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| default_transaction_isolation
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| serializable,repeatable read,read committed,read uncommitted
: string
| read committed
< row
: string
| default_transaction_read_only
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| default_with_oids
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| dynamic_library_path
: string
| string
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| $libdir
< row
: string
| dynamic_shared_memory_type
: string
| enum
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
| posix,sysv,mmap
: string
| posix
< row
: string
| effective_cache_size
: string
| integer
: string
| user
: string
| 8kB
: string
| 1
: string
| 2147483647
: string
|
: string
|
: string
| 4GB
< row
: string
| effective_io_concurrency
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1000
: string
|
: string
|
: string
| 1
< row
: string
| enable_async_append
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_bitmapscan
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_gathermerge
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_hashagg
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_hashjoin
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_incremental_sort
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_indexonlyscan
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_indexscan
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_material
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_memoize
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_mergejoin
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_nestloop
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_parallel_append
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_parallel_hash
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_partition_pruning
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_partitionwise_aggregate
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| enable_partitionwise_join
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| enable_presorted_aggregate
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_seqscan
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_sort
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_tidscan
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| escape_string_warning
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| event_source
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| PostgreSQL
< row
: string
| exit_on_error
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| external_pid_file
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| extra_float_digits
: string
| integer
: string
| user
: string
|
: string
| -15
: string
| 3
: string
|
: string
|
: string
| 1
< row
: string
| file_extend_method
: string
| enum
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
| posix_fallocate,write_zeros
: string
| posix_fallocate
< row
: string
| from_collapse_limit
: string
| integer
: string
| user
: string
|
: string
| 1
: string
| 2147483647
: string
|
: string
|
: string
| 8
< row
: string
| fsync
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| full_page_writes
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| geqo
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| geqo_effort
: string
| integer
: string
| user
: string
|
: string
| 1
: string
| 10
: string
|
: string
|
: string
| 5
< row
: string
| geqo_generations
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| geqo_pool_size
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| geqo_seed
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1
: string
|
: string
|
: string
| 0
< row
: string
| geqo_selection_bias
: string
| real
: string
| user
: string
|
: string
| 1.5
: string
| 2
: string
|
: string
|
: string
| 2
< row
: string
| geqo_threshold
: string
| integer
: string
| user
: string
|
: string
| 2
: string
| 2147483647
: string
|
: string
|
: string
| 12
< row
: string
| gin_fuzzy_search_limit
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| gin_pending_list_limit
: string
| integer
: string
| user
: string
| kB
: string
| 64
: string
| 2147483647
: string
|
: string
|
: string
| 4MB
< row
: string
| gss_accept_delegation
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| hash_mem_multiplier
: string
| real
: string
| user
: string
|
: string
| 1
: string
| 1000
: string
|
: string
|
: string
| 2
< row
: string
| hba_file
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| /var/lib/postgresql/data/pg_hba.conf
< row
: string
| hot_standby
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| hot_standby_feedback
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| huge_page_size
: string
| integer
: string
| postmaster
: string
| kB
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| huge_pages
: string
| enum
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
| off,on,try
: string
| try
< row
: string
| icu_validation_level
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| disabled,debug5,debug4,debug3,debug2,debug1,log,notice,warning,error,debug>debug2,info
: string
| warning
< row
: string
| ident_file
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| /var/lib/postgresql/data/pg_ident.conf
< row
: string
| idle_in_transaction_session_timeout
: string
| integer
: string
| user
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| idle_session_timeout
: string
| integer
: string
| user
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| ignore_checksum_failure
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| ignore_invalid_pages
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| ignore_system_indexes
: string
| bool
: string
| backend
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| in_hot_standby
: string
| bool
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| integer_datetimes
: string
| bool
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| IntervalStyle
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| postgres,postgres_verbose,sql_standard,iso_8601
: string
| postgres
< row
: string
| is_superuser
: string
| bool
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| jit
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| jit_above_cost
: string
| real
: string
| user
: string
|
: string
| -1
: string
| 1.79769e+308
: string
|
: string
|
: string
| 100000
< row
: string
| jit_debugging_support
: string
| bool
: string
| superuser-backend
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| jit_dump_bitcode
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| jit_expressions
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| jit_inline_above_cost
: string
| real
: string
| user
: string
|
: string
| -1
: string
| 1.79769e+308
: string
|
: string
|
: string
| 500000
< row
: string
| jit_optimize_above_cost
: string
| real
: string
| user
: string
|
: string
| -1
: string
| 1.79769e+308
: string
|
: string
|
: string
| 500000
< row
: string
| jit_profiling_support
: string
| bool
: string
| superuser-backend
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| jit_provider
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| llvmjit
< row
: string
| jit_tuple_deforming
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| join_collapse_limit
: string
| integer
: string
| user
: string
|
: string
| 1
: string
| 2147483647
: string
|
: string
|
: string
| 8
< row
: string
| krb_caseins_users
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| krb_server_keyfile
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| FILE:/usr/local/etc/postgresql/krb5.keytab
< row
: string
| lc_messages
: string
| string
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| en_US.utf8
< row
: string
| lc_monetary
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| en_US.utf8
< row
: string
| lc_numeric
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| en_US.utf8
< row
: string
| lc_time
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| en_US.utf8
< row
: string
| listen_addresses
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
| *
< row
: string
| lo_compat_privileges
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| local_preload_libraries
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
| quote
: string
|
: string
|
< row
: string
| lock_timeout
: string
| integer
: string
| user
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| log_autovacuum_min_duration
: string
| integer
: string
| sighup
: string
| ms
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| 10min
< row
: string
| log_checkpoints
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| log_connections
: string
| bool
: string
| superuser-backend
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_destination
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
| stderr
< row
: string
| log_directory
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| log
< row
: string
| log_disconnections
: string
| bool
: string
| superuser-backend
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_duration
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_error_verbosity
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| terse,default,verbose
: string
| default
< row
: string
| log_executor_stats
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_file_mode
: string
| integer
: string
| sighup
: string
|
: string
| 0
: string
| 511
: string
|
: string
|
: string
| 0600
< row
: string
| log_filename
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| postgresql-%Y-%m-%d_%H%M%S.log
< row
: string
| log_hostname
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_line_prefix
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| %m [%p] 
< row
: string
| log_lock_waits
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_min_duration_sample
: string
| integer
: string
| superuser
: string
| ms
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| -1
< row
: string
| log_min_duration_statement
: string
| integer
: string
| superuser
: string
| ms
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| -1
< row
: string
| log_min_error_statement
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| debug5,debug4,debug3,debug2,debug1,info,notice,warning,error,log,fatal,panic,debug>debug2
: string
| error
< row
: string
| log_min_messages
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| debug5,debug4,debug3,debug2,debug1,info,notice,warning,error,log,fatal,panic,debug>debug2
: string
| warning
< row
: string
| log_parameter_max_length
: string
| integer
: string
| superuser
: string
| B
: string
| -1
: string
| 1073741823
: string
|
: string
|
: string
| -1
< row
: string
| log_parameter_max_length_on_error
: string
| integer
: string
| user
: string
| B
: string
| -1
: string
| 1073741823
: string
|
: string
|
: string
| 0
< row
: string
| log_parser_stats
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_planner_stats
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_recovery_conflict_waits
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_replication_commands
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_rotation_age
: string
| integer
: string
| sighup
: string
| min
: string
| 0
: string
| 35791394
: string
|
: string
|
: string
| 1d
< row
: string
| log_rotation_size
: string
| integer
: string
| sighup
: string
| kB
: string
| 0
: string
| 2097151
: string
|
: string
|
: string
| 10MB
< row
: string
| log_startup_progress_interval
: string
| integer
: string
| sighup
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 10s
< row
: string
| log_statement
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| none,ddl,mod,all
: string
| none
< row
: string
| log_statement_sample_rate
: string
| real
: string
| superuser
: string
|
: string
| 0
: string
| 1
: string
|
: string
|
: string
| 1
< row
: string
| log_statement_stats
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_temp_files
: string
| integer
: string
| superuser
: string
| kB
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| -1
< row
: string
| log_timezone
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| UTC
< row
: string
| log_transaction_sample_rate
: string
| real
: string
| superuser
: string
|
: string
| 0
: string
| 1
: string
|
: string
|
: string
| 0
< row
: string
| log_truncate_on_rotation
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| logging_collector
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| logical_decoding_work_mem
: string
| integer
: string
| user
: string
| kB
: string
| 64
: string
| 2147483647
: string
|
: string
|
: string
| 64MB
< row
: string
| maintenance_io_concurrency
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1000
: string
|
: string
|
: string
| 10
< row
: string
| maintenance_work_mem
: string
| integer
: string
| user
: string
| kB
: string
| 1024
: string
| 2147483647
: string
|
: string
|
: string
| 64MB
< row
: string
| max_connections
: string
| integer
: string
| postmaster
: string
|
: string
| 1
: string
| 262143
: string
|
: string
|
: string
| 100
< row
: string
| max_files_per_process
: string
| integer
: string
| postmaster
: string
|
: string
| 64
: string
| 2147483647
: string
|
: string
|
: string
| 1000
< row
: string
| max_function_args
: string
| integer
: string
| internal
: string
|
: string
| 100
: string
| 100
: string
|
: string
|
: string
| 100
< row
: string
| max_identifier_length
: string
| integer
: string
| internal
: string
|
: string
| 63
: string
| 63
: string
|
: string
|
: string
| 63
< row
: string
| max_index_keys
: string
| integer
: string
| internal
: string
|
: string
| 32
: string
| 32
: string
|
: string
|
: string
| 32
< row
: string
| max_locks_per_transaction
: string
| integer
: string
| postmaster
: string
|
: string
| 10
: string
| 2147483647
: string
|
: string
|
: string
| 64
< row
: string
| max_logical_replication_workers
: string
| integer
: string
| postmaster
: string
|
: string
| 0
: string
| 262143
: string
|
: string
|
: string
| 4
< row
: string
| max_parallel_apply_workers_per_subscription
: string
| integer
: string
| sighup
: string
|
: string
| 0
: string
| 1024
: string
|
: string
|
: string
| 2
< row
: string
| max_parallel_maintenance_workers
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1024
: string
|
: string
|
: string
| 2
< row
: string
| max_parallel_workers
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1024
: string
|
: string
|
: string
| 8
< row
: string
| max_parallel_workers_per_gather
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1024
: string
|
: string
|
: string
| 2
< row
: string
| max_pred_locks_per_page
: string
| integer
: string
| sighup
: string
|
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 2
< row
: string
| max_pred_locks_per_relation
: string
| integer
: string
| sighup
: string
|
: string
| -2147483648
: string
| 2147483647
: string
|
: string
|
: string
| -2
< row
: string
| max_pred_locks_per_transaction
: string
| integer
: string
| postmaster
: string
|
: string
| 10
: string
| 2147483647
: string
|
: string
|
: string
| 64
< row
: string
| max_prepared_transactions
: string
| integer
: string
| postmaster
: string
|
: string
| 0
: string
| 262143
: string
|
: string
|
: string
| 0
< row
: string
| max_replication_slots
: string
| integer
: string
| postmaster
: string
|
: string
| 0
: string
| 262143
: string
|
: string
|
: string
| 10
< row
: string
| max_slot_wal_keep_size
: string
| integer
: string
| sighup
: string
| MB
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| -1
< row
: string
| max_stack_depth
: string
| integer
: string
| superuser
: string
| kB
: string
| 100
: string
| 2147483647
: string
|
: string
|
: string
| 2MB
< row
: string
| max_standby_archive_delay
: string
| integer
: string
| sighup
: string
| ms
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| 30s
< row
: string
| max_standby_streaming_delay
: string
| integer
: string
| sighup
: string
| ms
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| 30s
< row
: string
| max_sync_workers_per_subscription
: string
| integer
: string
| sighup
: string
|
: string
| 0
: string
| 262143
: string
|
: string
|
: string
| 2
< row
: string
| max_wal_senders
: string
| integer
: string
| postmaster
: string
|
: string
| 0
: string
| 262143
: string
|
: string
|
: string
| 10
< row
: string
| max_wal_size
: string
| integer
: string
| sighup
: string
| MB
: string
| 2
: string
| 2147483647
: string
|
: string
|
: string
| 1GB
< row
: string
| max_worker_processes
: string
| integer
: string
| postmaster
: string
|
: string
| 0
: string
| 262143
: string
|
: string
|
: string
| 8
< row
: string
| min_dynamic_shared_memory
: string
| integer
: string
| postmaster
: string
| MB
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| min_parallel_index_scan_size
: string
| integer
: string
| user
: string
| 8kB
: string
| 0
: string
| 715827882
: string
|
: string
|
: string
| 512kB
< row
: string
| min_parallel_table_scan_size
: string
| integer
: string
| user
: string
| 8kB
: string
| 0
: string
| 715827882
: string
|
: string
|
: string
| 8MB
< row
: string
| min_wal_size
: string
| integer
: string
| sighup
: string
| MB
: string
| 2
: string
| 2147483647
: string
|
: string
|
: string
| 80MB
< row
: string
| old_snapshot_threshold
: string
| integer
: string
| postmaster
: string
| min
: string
| -1
: string
| 86400
: string
|
: string
|
: string
| -1
< row
: string
| output_plugin_libraries
: string
| string
: string
| superuser
: string
|
: string
|
: string
|
: string
| quote
: string
|
: string
| pgoutput, test_decoding
< row
: string
| parallel_leader_participation
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| parallel_setup_cost
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1.79769e+308
: string
|
: string
|
: string
| 1000
< row
: string
| parallel_tuple_cost
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1.79769e+308
: string
|
: string
|
: string
| 0.1
< row
: string
| password_encryption
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| md5,scram-sha-256
: string
| scram-sha-256
< row
: string
| plan_cache_mode
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| auto,force_generic_plan,force_custom_plan
: string
| auto
< row
: string
| port
: string
| integer
: string
| postmaster
: string
|
: string
| 1
: string
| 65535
: string
|
: string
|
: string
| 5432
< row
: string
| post_auth_delay
: string
| integer
: string
| backend
: string
| s
: string
| 0
: string
| 2147
: string
|
: string
|
: string
| 0
< row
: string
| pre_auth_delay
: string
| integer
: string
| sighup
: string
| s
: string
| 0
: string
| 60
: string
|
: string
|
: string
| 0
< row
: string
| primary_conninfo
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| primary_slot_name
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| quote_all_identifiers
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| random_page_cost
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1.79769e+308
: string
|
: string
|
: string
| 4
< row
: string
| recovery_end_command
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| recovery_init_sync_method
: string
| enum
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
| fsync,syncfs
: string
| fsync
< row
: string
| recovery_min_apply_delay
: string
| integer
: string
| sighup
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| recovery_prefetch
: string
| enum
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
| off,on,try
: string
| try
< row
: string
| recovery_target
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| recovery_target_action
: string
| enum
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
| pause,promote,shutdown
: string
| pause
< row
: string
| recovery_target_inclusive
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| recovery_target_lsn
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| recovery_target_name
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| recovery_target_time
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| recovery_target_timeline
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| latest
< row
: string
| recovery_target_xid
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| recursive_worktable_factor
: string
| real
: string
| user
: string
|
: string
| 0.001
: string
| 1e+06
: string
|
: string
|
: string
| 10
< row
: string
| remove_temp_files_after_crash
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| reserved_connections
: string
| integer
: string
| postmaster
: string
|
: string
| 0
: string
| 262143
: string
|
: string
|
: string
| 0
< row
: string
| restart_after_crash
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| restore_command
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| restrict_nonsystem_relation_kind
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
|
< row
: string
| role
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| none
< row
: string
| row_security
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| scram_iterations
: string
| integer
: string
| user
: string
|
: string
| 1
: string
| 2147483647
: string
|
: string
|
: string
| 4096
< row
: string
| search_path
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
| quote
: string
|
: string
| "$user", public
< row
: string
| seed
: string
| real
: string
| user
: string
|
: string
| -1
: string
| 1
: string
|
: string
|
: string
| unavailable
< row
: string
| segment_size
: string
| integer
: string
| internal
: string
| 8kB
: string
| 131072
: string
| 131072
: string
|
: string
|
: string
| 1GB
< row
: string
| send_abort_for_crash
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| send_abort_for_kill
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| seq_page_cost
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1.79769e+308
: string
|
: string
|
: string
| 1
< row
: string
| server_encoding
: string
| string
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| UTF8
< row
: string
| server_version
: string
| string
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| 16.16
< row
: string
| server_version_num
: string
| integer
: string
| internal
: string
|
: string
| 160016
: string
| 160016
: string
|
: string
|
: string
| 160016
< row
: string
| session_authorization
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| postgres
< row
: string
| session_preload_libraries
: string
| string
: string
| superuser
: string
|
: string
|
: string
|
: string
| quote
: string
|
: string
|
< row
: string
| session_replication_role
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| origin,replica,local
: string
| origin
< row
: string
| shared_buffers
: string
| integer
: string
| postmaster
: string
| 8kB
: string
| 16
: string
| 1073741823
: string
|
: string
|
: string
| 128MB
< row
: string
| shared_memory_size
: string
| integer
: string
| internal
: string
| MB
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 143MB
< row
: string
| shared_memory_size_in_huge_pages
: string
| integer
: string
| internal
: string
|
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| 72
< row
: string
| shared_memory_type
: string
| enum
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
| sysv,mmap
: string
| mmap
< row
: string
| shared_preload_libraries
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
|
< row
: string
| ssl
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| ssl_ca_file
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| ssl_cert_file
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| server.crt
< row
: string
| ssl_ciphers
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| HIGH:MEDIUM:+3DES:!aNULL
< row
: string
| ssl_crl_dir
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| ssl_crl_file
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| ssl_dh_params_file
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| ssl_ecdh_curve
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| prime256v1
< row
: string
| ssl_key_file
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| server.key
< row
: string
| ssl_library
: string
| string
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| OpenSSL
< row
: string
| ssl_max_protocol_version
: string
| enum
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
| ,TLSv1,TLSv1.1,TLSv1.2,TLSv1.3
: string
|
< row
: string
| ssl_min_protocol_version
: string
| enum
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
| TLSv1,TLSv1.1,TLSv1.2,TLSv1.3
: string
| TLSv1.2
< row
: string
| ssl_passphrase_command
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| ssl_passphrase_command_supports_reload
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| ssl_prefer_server_ciphers
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| ssl_renegotiation_limit
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 0
: string
|
: string
|
: string
| 0
< row
: string
| standard_conforming_strings
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| statement_timeout
: string
| integer
: string
| user
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| stats_fetch_consistency
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| none,cache,snapshot
: string
| cache
< row
: string
| superuser_reserved_connections
: string
| integer
: string
| postmaster
: string
|
: string
| 0
: string
| 262143
: string
|
: string
|
: string
| 3
< row
: string
| synchronize_seqscans
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| synchronous_commit
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| local,remote_write,remote_apply,on,off,true>on,false>off,yes>on,no>off,1>on,0>off
: string
| on
< row
: string
| synchronous_standby_names
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
|
< row
: string
| syslog_facility
: string
| enum
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
| local0,local1,local2,local3,local4,local5,local6,local7
: string
| local0
< row
: string
| syslog_ident
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| postgres
< row
: string
| syslog_sequence_numbers
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| syslog_split_messages
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| tcp_keepalives_count
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 9
< row
: string
| tcp_keepalives_idle
: string
| integer
: string
| user
: string
| s
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 7200
< row
: string
| tcp_keepalives_interval
: string
| integer
: string
| user
: string
| s
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 75
< row
: string
| tcp_user_timeout
: string
| integer
: string
| user
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| temp_buffers
: string
| integer
: string
| user
: string
| 8kB
: string
| 100
: string
| 1073741823
: string
|
: string
|
: string
| 8MB
< row
: string
| temp_file_limit
: string
| integer
: string
| superuser
: string
| kB
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| -1
< row
: string
| temp_tablespaces
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
| quote
: string
|
: string
|
< row
: string
| TimeZone
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| UTC
< row
: string
| timezone_abbreviations
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| Default
< row
: string
| trace_notify
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| trace_recovery_messages
: string
| enum
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
| debug5,debug4,debug3,debug2,debug1,log,notice,warning,error
: string
| log
< row
: string
| trace_sort
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| track_activities
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| track_activity_query_size
: string
| integer
: string
| postmaster
: string
| B
: string
| 100
: string
| 1048576
: string
|
: string
|
: string
| 1kB
< row
: string
| track_commit_timestamp
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| track_counts
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| track_functions
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| none,pl,all
: string
| none
< row
: string
| track_io_timing
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| track_wal_io_timing
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| transaction_deferrable
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| transaction_isolation
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| serializable,repeatable read,read committed,read uncommitted
: string
| read committed
< row
: string
| transaction_read_only
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| transform_null_equals
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| unix_socket_directories
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
| /var/run/postgresql
< row
: string
| unix_socket_group
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| unix_socket_permissions
: string
| integer
: string
| postmaster
: string
|
: string
| 0
: string
| 511
: string
|
: string
|
: string
| 0777
< row
: string
| update_process_title
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| vacuum_buffer_usage_limit
: string
| integer
: string
| user
: string
| kB
: string
| 0
: string
| 16777216
: string
|
: string
|
: string
| 256kB
< row
: string
| vacuum_cost_delay
: string
| real
: string
| user
: string
| ms
: string
| 0
: string
| 100
: string
|
: string
|
: string
| 0
< row
: string
| vacuum_cost_limit
: string
| integer
: string
| user
: string
|
: string
| 1
: string
| 10000
: string
|
: string
|
: string
| 200
< row
: string
| vacuum_cost_page_dirty
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 10000
: string
|
: string
|
: string
| 20
< row
: string
| vacuum_cost_page_hit
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 10000
: string
|
: string
|
: string
| 1
< row
: string
| vacuum_cost_page_miss
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 10000
: string
|
: string
|
: string
| 2
< row
: string
| vacuum_failsafe_age
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 2100000000
: string
|
: string
|
: string
| 1600000000
< row
: string
| vacuum_freeze_min_age
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1000000000
: string
|
: string
|
: string
| 50000000
< row
: string
| vacuum_freeze_table_age
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 2000000000
: string
|
: string
|
: string
| 150000000
< row
: string
| vacuum_multixact_failsafe_age
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 2100000000
: string
|
: string
|
: string
| 1600000000
< row
: string
| vacuum_multixact_freeze_min_age
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1000000000
: string
|
: string
|
: string
| 5000000
< row
: string
| vacuum_multixact_freeze_table_age
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 2000000000
: string
|
: string
|
: string
| 150000000
< row
: string
| wal_block_size
: string
| integer
: string
| internal
: string
|
: string
| 8192
: string
| 8192
: string
|
: string
|
: string
| 8192
< row
: string
| wal_buffers
: string
| integer
: string
| postmaster
: string
| 8kB
: string
| -1
: string
| 262143
: string
|
: string
|
: string
| 4MB
< row
: string
| wal_compression
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| pglz,lz4,zstd,on>pglz,off,true>pglz,false>off,yes>pglz,no>off,1>pglz,0>off
: string
| off
< row
: string
| wal_consistency_checking
: string
| string
: string
| superuser
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
|
< row
: string
| wal_decode_buffer_size
: string
| integer
: string
| postmaster
: string
| B
: string
| 65536
: string
| 1073741823
: string
|
: string
|
: string
| 512kB
< row
: string
| wal_init_zero
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| wal_keep_size
: string
| integer
: string
| sighup
: string
| MB
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| wal_level
: string
| enum
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
| minimal,replica,logical
: string
| replica
< row
: string
| wal_log_hints
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| wal_receiver_create_temp_slot
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| wal_receiver_status_interval
: string
| integer
: string
| sighup
: string
| s
: string
| 0
: string
| 2147483
: string
|
: string
|
: string
| 10s
< row
: string
| wal_receiver_timeout
: string
| integer
: string
| sighup
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 1min
< row
: string
| wal_recycle
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| wal_retrieve_retry_interval
: string
| integer
: string
| sighup
: string
| ms
: string
| 1
: string
| 2147483647
: string
|
: string
|
: string
| 5s
< row
: string
| wal_segment_size
: string
| integer
: string
| internal
: string
| B
: string
| 1048576
: string
| 1073741824
: string
|
: string
|
: string
| 16MB
< row
: string
| wal_sender_timeout
: string
| integer
: string
| user
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 1min
< row
: string
| wal_skip_threshold
: string
| integer
: string
| user
: string
| kB
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 2MB
< row
: string
| wal_sync_method
: string
| enum
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
| fsync,fdatasync,open_sync,open_datasync
: string
| fdatasync
< row
: string
| wal_writer_delay
: string
| integer
: string
| sighup
: string
| ms
: string
| 1
: string
| 10000
: string
|
: string
|
: string
| 200ms
< row
: string
| wal_writer_flush_after
: string
| integer
: string
| sighup
: string
| 8kB
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 1MB
< row
: string
| work_mem
: string
| integer
: string
| user
: string
| kB
: string
| 64
: string
| 2147483647
: string
|
: string
|
: string
| 4MB
< row
: string
| xmlbinary
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| base64,hex
: string
| base64
< row
: string
| xmloption
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| content,document
: string
| content
< row
: string
| zero_damaged_pages
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off

== TestConfigurationParameters pg17#1
> exec
| CREATE FUNCTION pg_temp.guc_set(n text, v text) RETURNS text LANGUAGE plpgsql AS $f$
| DECLARE r text;
| BEGIN
|   BEGIN
|     EXECUTE format('SET LOCAL %I = %s', n, v);
|     r := current_setting(n);
|     RAISE EXCEPTION USING ERRCODE = 'OMNI0';
|   EXCEPTION WHEN SQLSTATE 'OMNI0' THEN NULL;
|     WHEN OTHERS THEN r := NULL;
|   END;
|   RETURN r;
| END $f$
< ok 0 -
> exec
| CREATE FUNCTION pg_temp.guc_dummy() RETURNS int LANGUAGE sql AS 'SELECT 1'
< ok 0 -
> exec
| CREATE FUNCTION pg_temp.guc_fn(n text, v text) RETURNS text LANGUAGE plpgsql AS $f$
| DECLARE r text;
| BEGIN
|   BEGIN
|     EXECUTE format('ALTER FUNCTION pg_temp.guc_dummy() SET %I = %s', n, v);
|     SELECT proconfig[1] INTO r FROM pg_proc WHERE oid = 'pg_temp.guc_dummy'::regproc;
|     RAISE EXCEPTION USING ERRCODE = 'OMNI0';
|   EXCEPTION WHEN SQLSTATE 'OMNI0' THEN NULL;
|     WHEN OTHERS THEN r := SQLSTATE || ' ' || SQLERRM;
|   END;
|   RETURN r;
| END $f$
< ok 0 -
> query
| WITH s AS (
|   SELECT name, vartype, coalesce(unit, '') AS unit, context, coalesce(min_val, '') AS min_val, coalesce(max_val, '') AS max_val, enumvals, source, boot_val
|   FROM pg_settings WHERE name NOT LIKE '%.%'
|   UNION ALL
|   SELECT * FROM (VALUES
|     ('is_superuser', 'bool', '', 'internal', '', '', NULL::text[], 'default', 'off'),
|     ('default_with_oids', 'bool', '', 'user', '', '', NULL, 'default', 'off'),
|     ('ssl_renegotiation_limit', 'integer', '', 'user', '0', '0', NULL, 'default', '0'),
|     ('seed', 'real', '', 'user', '-1', '1', NULL, 'default', '0'),
|     ('role', 'string', '', 'user', '', '', NULL, 'default', 'none'),
|     ('session_authorization', 'string', '', 'user', '', '', NULL, 'default', '')) AS hidden
| ), spellings AS (
|   SELECT s.name, c, min(o) AS o FROM s,
|     unnest(s.enumvals || ARRAY['on', 'off', 'true', 'false', 'yes', 'no', '1', '0', 'debug', 'info', 'hot_standby', 'archive']) WITH ORDINALITY AS u(c, o)
|   WHERE s.vartype = 'enum' AND s.context IN ('user', 'superuser')
|   GROUP BY s.name, c
| ), shown AS (
|   SELECT p.name, p.c, p.o, pg_temp.guc_set(p.name, quote_literal(p.c)) AS d, p.c = ANY(s.enumvals) AS listed
|   FROM spellings p JOIN s USING (name)
| )
| SELECT s.name, s.vartype, s.context, s.unit, s.min_val, s.max_val,
|   CASE WHEN pg_temp.guc_fn(s.name, $$'A b', 'c'$$) ~ '^22023 SET .* takes only one argument$' THEN ''
|     WHEN pg_temp.guc_fn(s.name, $$'A b', 'c'$$) LIKE '%="A b", c' THEN 'quote' ELSE 'list' END,
|   CASE WHEN s.vartype <> 'enum' THEN ''
|     WHEN s.context IN ('user', 'superuser') THEN
|       (SELECT string_agg(CASE WHEN d IS NULL OR d = c THEN c ELSE c || '>' || d END, ',' ORDER BY o)
|        FROM shown WHERE shown.name = s.name AND (d IS NOT NULL OR listed))
|     ELSE array_to_string(s.enumvals, ',') END,
|   CASE WHEN s.source = 'client' THEN pg_temp.guc_set(s.name, quote_literal(s.boot_val)) ELSE current_setting(s.name) END
| FROM s ORDER BY lower(s.name)
< result
< column "name" "TEXT"
< column "vartype" "TEXT"
< column "context" "TEXT"
< column "unit" "TEXT"
< column "min_val" "TEXT"
< column "max_val" "TEXT"
< column "case" "TEXT"
< column "array_to_string" "TEXT"
< column "current_setting" "TEXT"
< row
: string
| allow_alter_system
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| allow_in_place_tablespaces
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| allow_system_table_mods
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| application_name
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| archive_cleanup_command
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| archive_command
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| (disabled)
< row
: string
| archive_library
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| archive_mode
: string
| enum
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
| always,on,off
: string
| off
< row
: string
| archive_timeout
: string
| integer
: string
| sighup
: string
| s
: string
| 0
: string
| 1073741823
: string
|
: string
|
: string
| 0
< row
: string
| array_nulls
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| authentication_timeout
: string
| integer
: string
| sighup
: string
| s
: string
| 1
: string
| 600
: string
|
: string
|
: string
| 1min
< row
: string
| autovacuum
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| autovacuum_analyze_scale_factor
: string
| real
: string
| sighup
: string
|
: string
| 0
: string
| 100
: string
|
: string
|
: string
| 0.1
< row
: string
| autovacuum_analyze_threshold
: string
| integer
: string
| sighup
: string
|
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 50
< row
: string
| autovacuum_freeze_max_age
: string
| integer
: string
| postmaster
: string
|
: string
| 100000
: string
| 2000000000
: string
|
: string
|
: string
| 200000000
< row
: string
| autovacuum_max_workers
: string
| integer
: string
| postmaster
: string
|
: string
| 1
: string
| 262143
: string
|
: string
|
: string
| 3
< row
: string
| autovacuum_multixact_freeze_max_age
: string
| integer
: string
| postmaster
: string
|
: string
| 10000
: string
| 2000000000
: string
|
: string
|
: string
| 400000000
< row
: string
| autovacuum_naptime
: string
| integer
: string
| sighup
: string
| s
: string
| 1
: string
| 2147483
: string
|
: string
|
: string
| 1min
< row
: string
| autovacuum_vacuum_cost_delay
: string
| real
: string
| sighup
: string
| ms
: string
| -1
: string
| 100
: string
|
: string
|
: string
| 2ms
< row
: string
| autovacuum_vacuum_cost_limit
: string
| integer
: string
| sighup
: string
|
: string
| -1
: string
| 10000
: string
|
: string
|
: string
| -1
< row
: string
| autovacuum_vacuum_insert_scale_factor
: string
| real
: string
| sighup
: string
|
: string
| 0
: string
| 100
: string
|
: string
|
: string
| 0.2
< row
: string
| autovacuum_vacuum_insert_threshold
: string
| integer
: string
| sighup
: string
|
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| 1000
< row
: string
| autovacuum_vacuum_scale_factor
: string
| real
: string
| sighup
: string
|
: string
| 0
: string
| 100
: string
|
: string
|
: string
| 0.2
< row
: string
| autovacuum_vacuum_threshold
: string
| integer
: string
| sighup
: string
|
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 50
< row
: string
| autovacuum_work_mem
: string
| integer
: string
| sighup
: string
| kB
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| -1
< row
: string
| backend_flush_after
: string
| integer
: string
| user
: string
| 8kB
: string
| 0
: string
| 256
: string
|
: string
|
: string
| 0
< row
: string
| backslash_quote
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| safe_encoding,on,off,true>on,false>off,yes>on,no>off,1>on,0>off
: string
| safe_encoding
< row
: string
| backtrace_functions
: string
| string
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| bgwriter_delay
: string
| integer
: string
| sighup
: string
| ms
: string
| 10
: string
| 10000
: string
|
: string
|
: string
| 200ms
< row
: string
| bgwriter_flush_after
: string
| integer
: string
| sighup
: string
| 8kB
: string
| 0
: string
| 256
: string
|
: string
|
: string
| 512kB
< row
: string
| bgwriter_lru_maxpages
: string
| integer
: string
| sighup
: string
|
: string
| 0
: string
| 1073741823
: string
|
: string
|
: string
| 100
< row
: string
| bgwriter_lru_multiplier
: string
| real
: string
| sighup
: string
|
: string
| 0
: string
| 10
: string
|
: string
|
: string
| 2
< row
: string
| block_size
: string
| integer
: string
| internal
: string
|
: string
| 8192
: string
| 8192
: string
|
: string
|
: string
| 8192
< row
: string
| bonjour
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| bonjour_name
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| bytea_output
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| escape,hex
: string
| hex
< row
: string
| check_function_bodies
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| checkpoint_completion_target
: string
| real
: string
| sighup
: string
|
: string
| 0
: string
| 1
: string
|
: string
|
: string
| 0.9
< row
: string
| checkpoint_flush_after
: string
| integer
: string
| sighup
: string
| 8kB
: string
| 0
: string
| 256
: string
|
: string
|
: string
| 256kB
< row
: string
| checkpoint_timeout
: string
| integer
: string
| sighup
: string
| s
: string
| 30
: string
| 86400
: string
|
: string
|
: string
| 5min
< row
: string
| checkpoint_warning
: string
| integer
: string
| sighup
: string
| s
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 30s
< row
: string
| client_connection_check_interval
: string
| integer
: string
| user
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| client_encoding
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| UTF8
< row
: string
| client_min_messages
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| debug5,debug4,debug3,debug2,debug1,log,notice,warning,error,debug>debug2,info
: string
| notice
< row
: string
| cluster_name
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| commit_delay
: string
| integer
: string
| superuser
: string
|
: string
| 0
: string
| 100000
: string
|
: string
|
: string
| 0
< row
: string
| commit_siblings
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1000
: string
|
: string
|
: string
| 5
< row
: string
| commit_timestamp_buffers
: string
| integer
: string
| postmaster
: string
| 8kB
: string
| 0
: string
| 131072
: string
|
: string
|
: string
| 256kB
< row
: string
| composite_type_mismatch
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| error,warn,disabled
: string
| error
< row
: string
| compute_query_id
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| auto,regress,on,off,true>on,false>off,yes>on,no>off,1>on,0>off
: string
| auto
< row
: string
| config_file
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| /var/lib/postgresql/data/postgresql.conf
< row
: string
| constraint_exclusion
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| partition,on,off,true>on,false>off,yes>on,no>off,1>on,0>off
: string
| partition
< row
: string
| cpu_index_tuple_cost
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1.79769e+308
: string
|
: string
|
: string
| 0.005
< row
: string
| cpu_operator_cost
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1.79769e+308
: string
|
: string
|
: string
| 0.0025
< row
: string
| cpu_tuple_cost
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1.79769e+308
: string
|
: string
|
: string
| 0.01
< row
: string
| createrole_self_grant
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
|
< row
: string
| cursor_tuple_fraction
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1
: string
|
: string
|
: string
| 0.1
< row
: string
| data_checksums
: string
| bool
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| data_directory
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| /var/lib/postgresql/data
< row
: string
| data_directory_mode
: string
| integer
: string
| internal
: string
|
: string
| 0
: string
| 511
: string
|
: string
|
: string
| 0700
< row
: string
| data_sync_retry
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| DateStyle
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
| ISO, MDY
< row
: string
| deadlock_timeout
: string
| integer
: string
| superuser
: string
| ms
: string
| 1
: string
| 2147483647
: string
|
: string
|
: string
| 1s
< row
: string
| debug_assertions
: string
| bool
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| debug_discard_caches
: string
| integer
: string
| superuser
: string
|
: string
| 0
: string
| 0
: string
|
: string
|
: string
| 0
< row
: string
| debug_io_direct
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
|
< row
: string
| debug_logical_replication_streaming
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| buffered,immediate
: string
| buffered
< row
: string
| debug_parallel_query
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| off,on,regress,true>on,false>off,yes>on,no>off,1>on,0>off
: string
| off
< row
: string
| debug_pretty_print
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| debug_print_parse
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| debug_print_plan
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| debug_print_rewritten
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| default_statistics_target
: string
| integer
: string
| user
: string
|
: string
| 1
: string
| 10000
: string
|
: string
|
: string
| 100
< row
: string
| default_table_access_method
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| heap
< row
: string
| default_tablespace
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| default_text_search_config
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| pg_catalog.english
< row
: string
| default_toast_compression
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| pglz,lz4
: string
| pglz
< row
: string
| default_transaction_deferrable
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| default_transaction_isolation
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| serializable,repeatable read,read committed,read uncommitted
: string
| read committed
< row
: string
| default_transaction_read_only
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| default_with_oids
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| dynamic_library_path
: string
| string
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| $libdir
< row
: string
| dynamic_shared_memory_type
: string
| enum
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
| posix,sysv,mmap
: string
| posix
< row
: string
| effective_cache_size
: string
| integer
: string
| user
: string
| 8kB
: string
| 1
: string
| 2147483647
: string
|
: string
|
: string
| 4GB
< row
: string
| effective_io_concurrency
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1000
: string
|
: string
|
: string
| 1
< row
: string
| enable_async_append
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_bitmapscan
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_gathermerge
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_group_by_reordering
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_hashagg
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_hashjoin
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_incremental_sort
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_indexonlyscan
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_indexscan
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_material
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_memoize
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_mergejoin
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_nestloop
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_parallel_append
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_parallel_hash
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_partition_pruning
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_partitionwise_aggregate
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| enable_partitionwise_join
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| enable_presorted_aggregate
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_seqscan
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_sort
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_tidscan
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| escape_string_warning
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| event_source
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| PostgreSQL
< row
: string
| event_triggers
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| exit_on_error
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| external_pid_file
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| extra_float_digits
: string
| integer
: string
| user
: string
|
: string
| -15
: string
| 3
: string
|
: string
|
: string
| 1
< row
: string
| file_extend_method
: string
| enum
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
| posix_fallocate,write_zeros
: string
| posix_fallocate
< row
: string
| from_collapse_limit
: string
| integer
: string
| user
: string
|
: string
| 1
: string
| 2147483647
: string
|
: string
|
: string
| 8
< row
: string
| fsync
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| full_page_writes
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| geqo
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| geqo_effort
: string
| integer
: string
| user
: string
|
: string
| 1
: string
| 10
: string
|
: string
|
: string
| 5
< row
: string
| geqo_generations
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| geqo_pool_size
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| geqo_seed
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1
: string
|
: string
|
: string
| 0
< row
: string
| geqo_selection_bias
: string
| real
: string
| user
: string
|
: string
| 1.5
: string
| 2
: string
|
: string
|
: string
| 2
< row
: string
| geqo_threshold
: string
| integer
: string
| user
: string
|
: string
| 2
: string
| 2147483647
: string
|
: string
|
: string
| 12
< row
: string
| gin_fuzzy_search_limit
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| gin_pending_list_limit
: string
| integer
: string
| user
: string
| kB
: string
| 64
: string
| 2147483647
: string
|
: string
|
: string
| 4MB
< row
: string
| gss_accept_delegation
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| hash_mem_multiplier
: string
| real
: string
| user
: string
|
: string
| 1
: string
| 1000
: string
|
: string
|
: string
| 2
< row
: string
| hba_file
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| /var/lib/postgresql/data/pg_hba.conf
< row
: string
| hot_standby
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| hot_standby_feedback
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| huge_page_size
: string
| integer
: string
| postmaster
: string
| kB
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| huge_pages
: string
| enum
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
| off,on,try
: string
| try
< row
: string
| huge_pages_status
: string
| enum
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
| off,on,unknown
: string
| off
< row
: string
| icu_validation_level
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| disabled,debug5,debug4,debug3,debug2,debug1,log,notice,warning,error,debug>debug2,info
: string
| warning
< row
: string
| ident_file
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| /var/lib/postgresql/data/pg_ident.conf
< row
: string
| idle_in_transaction_session_timeout
: string
| integer
: string
| user
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| idle_session_timeout
: string
| integer
: string
| user
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| ignore_checksum_failure
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| ignore_invalid_pages
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| ignore_system_indexes
: string
| bool
: string
| backend
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| in_hot_standby
: string
| bool
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| integer_datetimes
: string
| bool
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| IntervalStyle
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| postgres,postgres_verbose,sql_standard,iso_8601
: string
| postgres
< row
: string
| io_combine_limit
: string
| integer
: string
| user
: string
| 8kB
: string
| 1
: string
| 32
: string
|
: string
|
: string
| 128kB
< row
: string
| is_superuser
: string
| bool
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| jit
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| jit_above_cost
: string
| real
: string
| user
: string
|
: string
| -1
: string
| 1.79769e+308
: string
|
: string
|
: string
| 100000
< row
: string
| jit_debugging_support
: string
| bool
: string
| superuser-backend
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| jit_dump_bitcode
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| jit_expressions
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| jit_inline_above_cost
: string
| real
: string
| user
: string
|
: string
| -1
: string
| 1.79769e+308
: string
|
: string
|
: string
| 500000
< row
: string
| jit_optimize_above_cost
: string
| real
: string
| user
: string
|
: string
| -1
: string
| 1.79769e+308
: string
|
: string
|
: string
| 500000
< row
: string
| jit_profiling_support
: string
| bool
: string
| superuser-backend
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| jit_provider
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| llvmjit
< row
: string
| jit_tuple_deforming
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| join_collapse_limit
: string
| integer
: string
| user
: string
|
: string
| 1
: string
| 2147483647
: string
|
: string
|
: string
| 8
< row
: string
| krb_caseins_users
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| krb_server_keyfile
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| FILE:/usr/local/etc/postgresql/krb5.keytab
< row
: string
| lc_messages
: string
| string
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| en_US.utf8
< row
: string
| lc_monetary
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| en_US.utf8
< row
: string
| lc_numeric
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| en_US.utf8
< row
: string
| lc_time
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| en_US.utf8
< row
: string
| listen_addresses
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
| *
< row
: string
| lo_compat_privileges
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| local_preload_libraries
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
| quote
: string
|
: string
|
< row
: string
| lock_timeout
: string
| integer
: string
| user
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| log_autovacuum_min_duration
: string
| integer
: string
| sighup
: string
| ms
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| 10min
< row
: string
| log_checkpoints
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| log_connections
: string
| bool
: string
| superuser-backend
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_destination
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
| stderr
< row
: string
| log_directory
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| log
< row
: string
| log_disconnections
: string
| bool
: string
| superuser-backend
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_duration
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_error_verbosity
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| terse,default,verbose
: string
| default
< row
: string
| log_executor_stats
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_file_mode
: string
| integer
: string
| sighup
: string
|
: string
| 0
: string
| 511
: string
|
: string
|
: string
| 0600
< row
: string
| log_filename
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| postgresql-%Y-%m-%d_%H%M%S.log
< row
: string
| log_hostname
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_line_prefix
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| %m [%p] 
< row
: string
| log_lock_waits
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_min_duration_sample
: string
| integer
: string
| superuser
: string
| ms
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| -1
< row
: string
| log_min_duration_statement
: string
| integer
: string
| superuser
: string
| ms
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| -1
< row
: string
| log_min_error_statement
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| debug5,debug4,debug3,debug2,debug1,info,notice,warning,error,log,fatal,panic,debug>debug2
: string
| error
< row
: string
| log_min_messages
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| debug5,debug4,debug3,debug2,debug1,info,notice,warning,error,log,fatal,panic,debug>debug2
: string
| warning
< row
: string
| log_parameter_max_length
: string
| integer
: string
| superuser
: string
| B
: string
| -1
: string
| 1073741823
: string
|
: string
|
: string
| -1
< row
: string
| log_parameter_max_length_on_error
: string
| integer
: string
| user
: string
| B
: string
| -1
: string
| 1073741823
: string
|
: string
|
: string
| 0
< row
: string
| log_parser_stats
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_planner_stats
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_recovery_conflict_waits
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_replication_commands
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_rotation_age
: string
| integer
: string
| sighup
: string
| min
: string
| 0
: string
| 35791394
: string
|
: string
|
: string
| 1d
< row
: string
| log_rotation_size
: string
| integer
: string
| sighup
: string
| kB
: string
| 0
: string
| 2097151
: string
|
: string
|
: string
| 10MB
< row
: string
| log_startup_progress_interval
: string
| integer
: string
| sighup
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 10s
< row
: string
| log_statement
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| none,ddl,mod,all
: string
| none
< row
: string
| log_statement_sample_rate
: string
| real
: string
| superuser
: string
|
: string
| 0
: string
| 1
: string
|
: string
|
: string
| 1
< row
: string
| log_statement_stats
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_temp_files
: string
| integer
: string
| superuser
: string
| kB
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| -1
< row
: string
| log_timezone
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| UTC
< row
: string
| log_transaction_sample_rate
: string
| real
: string
| superuser
: string
|
: string
| 0
: string
| 1
: string
|
: string
|
: string
| 0
< row
: string
| log_truncate_on_rotation
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| logging_collector
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| logical_decoding_work_mem
: string
| integer
: string
| user
: string
| kB
: string
| 64
: string
| 2147483647
: string
|
: string
|
: string
| 64MB
< row
: string
| maintenance_io_concurrency
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1000
: string
|
: string
|
: string
| 10
< row
: string
| maintenance_work_mem
: string
| integer
: string
| user
: string
| kB
: string
| 64
: string
| 2147483647
: string
|
: string
|
: string
| 64MB
< row
: string
| max_connections
: string
| integer
: string
| postmaster
: string
|
: string
| 1
: string
| 262143
: string
|
: string
|
: string
| 100
< row
: string
| max_files_per_process
: string
| integer
: string
| postmaster
: string
|
: string
| 64
: string
| 2147483647
: string
|
: string
|
: string
| 1000
< row
: string
| max_function_args
: string
| integer
: string
| internal
: string
|
: string
| 100
: string
| 100
: string
|
: string
|
: string
| 100
< row
: string
| max_identifier_length
: string
| integer
: string
| internal
: string
|
: string
| 63
: string
| 63
: string
|
: string
|
: string
| 63
< row
: string
| max_index_keys
: string
| integer
: string
| internal
: string
|
: string
| 32
: string
| 32
: string
|
: string
|
: string
| 32
< row
: string
| max_locks_per_transaction
: string
| integer
: string
| postmaster
: string
|
: string
| 10
: string
| 2147483647
: string
|
: string
|
: string
| 64
< row
: string
| max_logical_replication_workers
: string
| integer
: string
| postmaster
: string
|
: string
| 0
: string
| 262143
: string
|
: string
|
: string
| 4
< row
: string
| max_notify_queue_pages
: string
| integer
: string
| postmaster
: string
|
: string
| 64
: string
| 2147483647
: string
|
: string
|
: string
| 1048576
< row
: string
| max_parallel_apply_workers_per_subscription
: string
| integer
: string
| sighup
: string
|
: string
| 0
: string
| 1024
: string
|
: string
|
: string
| 2
< row
: string
| max_parallel_maintenance_workers
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1024
: string
|
: string
|
: string
| 2
< row
: string
| max_parallel_workers
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1024
: string
|
: string
|
: string
| 8
< row
: string
| max_parallel_workers_per_gather
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1024
: string
|
: string
|
: string
| 2
< row
: string
| max_pred_locks_per_page
: string
| integer
: string
| sighup
: string
|
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 2
< row
: string
| max_pred_locks_per_relation
: string
| integer
: string
| sighup
: string
|
: string
| -2147483648
: string
| 2147483647
: string
|
: string
|
: string
| -2
< row
: string
| max_pred_locks_per_transaction
: string
| integer
: string
| postmaster
: string
|
: string
| 10
: string
| 2147483647
: string
|
: string
|
: string
| 64
< row
: string
| max_prepared_transactions
: string
| integer
: string
| postmaster
: string
|
: string
| 0
: string
| 262143
: string
|
: string
|
: string
| 0
< row
: string
| max_replication_slots
: string
| integer
: string
| postmaster
: string
|
: string
| 0
: string
| 262143
: string
|
: string
|
: string
| 10
< row
: string
| max_slot_wal_keep_size
: string
| integer
: string
| sighup
: string
| MB
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| -1
< row
: string
| max_stack_depth
: string
| integer
: string
| superuser
: string
| kB
: string
| 100
: string
| 2147483647
: string
|
: string
|
: string
| 2MB
< row
: string
| max_standby_archive_delay
: string
| integer
: string
| sighup
: string
| ms
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| 30s
< row
: string
| max_standby_streaming_delay
: string
| integer
: string
| sighup
: string
| ms
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| 30s
< row
: string
| max_sync_workers_per_subscription
: string
| integer
: string
| sighup
: string
|
: string
| 0
: string
| 262143
: string
|
: string
|
: string
| 2
< row
: string
| max_wal_senders
: string
| integer
: string
| postmaster
: string
|
: string
| 0
: string
| 262143
: string
|
: string
|
: string
| 10
< row
: string
| max_wal_size
: string
| integer
: string
| sighup
: string
| MB
: string
| 2
: string
| 2147483647
: string
|
: string
|
: string
| 1GB
< row
: string
| max_worker_processes
: string
| integer
: string
| postmaster
: string
|
: string
| 0
: string
| 262143
: string
|
: string
|
: string
| 8
< row
: string
| min_dynamic_shared_memory
: string
| integer
: string
| postmaster
: string
| MB
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| min_parallel_index_scan_size
: string
| integer
: string
| user
: string
| 8kB
: string
| 0
: string
| 715827882
: string
|
: string
|
: string
| 512kB
< row
: string
| min_parallel_table_scan_size
: string
| integer
: string
| user
: string
| 8kB
: string
| 0
: string
| 715827882
: string
|
: string
|
: string
| 8MB
< row
: string
| min_wal_size
: string
| integer
: string
| sighup
: string
| MB
: string
| 2
: string
| 2147483647
: string
|
: string
|
: string
| 80MB
< row
: string
| multixact_member_buffers
: string
| integer
: string
| postmaster
: string
| 8kB
: string
| 16
: string
| 131072
: string
|
: string
|
: string
| 256kB
< row
: string
| multixact_offset_buffers
: string
| integer
: string
| postmaster
: string
| 8kB
: string
| 16
: string
| 131072
: string
|
: string
|
: string
| 128kB
< row
: string
| notify_buffers
: string
| integer
: string
| postmaster
: string
| 8kB
: string
| 16
: string
| 131072
: string
|
: string
|
: string
| 128kB
< row
: string
| output_plugin_libraries
: string
| string
: string
| superuser
: string
|
: string
|
: string
|
: string
| quote
: string
|
: string
| pgoutput, test_decoding
< row
: string
| parallel_leader_participation
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| parallel_setup_cost
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1.79769e+308
: string
|
: string
|
: string
| 1000
< row
: string
| parallel_tuple_cost
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1.79769e+308
: string
|
: string
|
: string
| 0.1
< row
: string
| password_encryption
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| md5,scram-sha-256
: string
| scram-sha-256
< row
: string
| plan_cache_mode
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| auto,force_generic_plan,force_custom_plan
: string
| auto
< row
: string
| port
: string
| integer
: string
| postmaster
: string
|
: string
| 1
: string
| 65535
: string
|
: string
|
: string
| 5432
< row
: string
| post_auth_delay
: string
| integer
: string
| backend
: string
| s
: string
| 0
: string
| 2147
: string
|
: string
|
: string
| 0
< row
: string
| pre_auth_delay
: string
| integer
: string
| sighup
: string
| s
: string
| 0
: string
| 60
: string
|
: string
|
: string
| 0
< row
: string
| primary_conninfo
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| primary_slot_name
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| quote_all_identifiers
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| random_page_cost
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1.79769e+308
: string
|
: string
|
: string
| 4
< row
: string
| recovery_end_command
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| recovery_init_sync_method
: string
| enum
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
| fsync,syncfs
: string
| fsync
< row
: string
| recovery_min_apply_delay
: string
| integer
: string
| sighup
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| recovery_prefetch
: string
| enum
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
| off,on,try
: string
| try
< row
: string
| recovery_target
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| recovery_target_action
: string
| enum
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
| pause,promote,shutdown
: string
| pause
< row
: string
| recovery_target_inclusive
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| recovery_target_lsn
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| recovery_target_name
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| recovery_target_time
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| recovery_target_timeline
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| latest
< row
: string
| recovery_target_xid
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| recursive_worktable_factor
: string
| real
: string
| user
: string
|
: string
| 0.001
: string
| 1e+06
: string
|
: string
|
: string
| 10
< row
: string
| remove_temp_files_after_crash
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| reserved_connections
: string
| integer
: string
| postmaster
: string
|
: string
| 0
: string
| 262143
: string
|
: string
|
: string
| 0
< row
: string
| restart_after_crash
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| restore_command
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| restrict_nonsystem_relation_kind
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
|
< row
: string
| role
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| none
< row
: string
| row_security
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| scram_iterations
: string
| integer
: string
| user
: string
|
: string
| 1
: string
| 2147483647
: string
|
: string
|
: string
| 4096
< row
: string
| search_path
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
| quote
: string
|
: string
| "$user", public
< row
: string
| seed
: string
| real
: string
| user
: string
|
: string
| -1
: string
| 1
: string
|
: string
|
: string
| unavailable
< row
: string
| segment_size
: string
| integer
: string
| internal
: string
| 8kB
: string
| 131072
: string
| 131072
: string
|
: string
|
: string
| 1GB
< row
: string
| send_abort_for_crash
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| send_abort_for_kill
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| seq_page_cost
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1.79769e+308
: string
|
: string
|
: string
| 1
< row
: string
| serializable_buffers
: string
| integer
: string
| postmaster
: string
| 8kB
: string
| 16
: string
| 131072
: string
|
: string
|
: string
| 256kB
< row
: string
| server_encoding
: string
| string
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| UTF8
< row
: string
| server_version
: string
| string
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| 17.12
< row
: string
| server_version_num
: string
| integer
: string
| internal
: string
|
: string
| 170012
: string
| 170012
: string
|
: string
|
: string
| 170012
< row
: string
| session_authorization
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| postgres
< row
: string
| session_preload_libraries
: string
| string
: string
| superuser
: string
|
: string
|
: string
|
: string
| quote
: string
|
: string
|
< row
: string
| session_replication_role
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| origin,replica,local
: string
| origin
< row
: string
| shared_buffers
: string
| integer
: string
| postmaster
: string
| 8kB
: string
| 16
: string
| 1073741823
: string
|
: string
|
: string
| 128MB
< row
: string
| shared_memory_size
: string
| integer
: string
| internal
: string
| MB
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 143MB
< row
: string
| shared_memory_size_in_huge_pages
: string
| integer
: string
| internal
: string
|
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| 72
< row
: string
| shared_memory_type
: string
| enum
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
| sysv,mmap
: string
| mmap
< row
: string
| shared_preload_libraries
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
|
< row
: string
| ssl
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| ssl_ca_file
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| ssl_cert_file
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| server.crt
< row
: string
| ssl_ciphers
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| HIGH:MEDIUM:+3DES:!aNULL
< row
: string
| ssl_crl_dir
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| ssl_crl_file
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| ssl_dh_params_file
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| ssl_ecdh_curve
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| prime256v1
< row
: string
| ssl_key_file
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| server.key
< row
: string
| ssl_library
: string
| string
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| OpenSSL
< row
: string
| ssl_max_protocol_version
: string
| enum
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
| ,TLSv1,TLSv1.1,TLSv1.2,TLSv1.3
: string
|
< row
: string
| ssl_min_protocol_version
: string
| enum
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
| TLSv1,TLSv1.1,TLSv1.2,TLSv1.3
: string
| TLSv1.2
< row
: string
| ssl_passphrase_command
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| ssl_passphrase_command_supports_reload
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| ssl_prefer_server_ciphers
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| ssl_renegotiation_limit
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 0
: string
|
: string
|
: string
| 0
< row
: string
| standard_conforming_strings
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| statement_timeout
: string
| integer
: string
| user
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| stats_fetch_consistency
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| none,cache,snapshot
: string
| cache
< row
: string
| subtransaction_buffers
: string
| integer
: string
| postmaster
: string
| 8kB
: string
| 0
: string
| 131072
: string
|
: string
|
: string
| 256kB
< row
: string
| summarize_wal
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| superuser_reserved_connections
: string
| integer
: string
| postmaster
: string
|
: string
| 0
: string
| 262143
: string
|
: string
|
: string
| 3
< row
: string
| sync_replication_slots
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| synchronize_seqscans
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| synchronized_standby_slots
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
|
< row
: string
| synchronous_commit
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| local,remote_write,remote_apply,on,off,true>on,false>off,yes>on,no>off,1>on,0>off
: string
| on
< row
: string
| synchronous_standby_names
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
|
< row
: string
| syslog_facility
: string
| enum
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
| local0,local1,local2,local3,local4,local5,local6,local7
: string
| local0
< row
: string
| syslog_ident
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| postgres
< row
: string
| syslog_sequence_numbers
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| syslog_split_messages
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| tcp_keepalives_count
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 9
< row
: string
| tcp_keepalives_idle
: string
| integer
: string
| user
: string
| s
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 7200
< row
: string
| tcp_keepalives_interval
: string
| integer
: string
| user
: string
| s
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 75
< row
: string
| tcp_user_timeout
: string
| integer
: string
| user
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| temp_buffers
: string
| integer
: string
| user
: string
| 8kB
: string
| 100
: string
| 1073741823
: string
|
: string
|
: string
| 8MB
< row
: string
| temp_file_limit
: string
| integer
: string
| superuser
: string
| kB
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| -1
< row
: string
| temp_tablespaces
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
| quote
: string
|
: string
|
< row
: string
| TimeZone
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| UTC
< row
: string
| timezone_abbreviations
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| Default
< row
: string
| trace_connection_negotiation
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| trace_notify
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| trace_sort
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| track_activities
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| track_activity_query_size
: string
| integer
: string
| postmaster
: string
| B
: string
| 100
: string
| 1048576
: string
|
: string
|
: string
| 1kB
< row
: string
| track_commit_timestamp
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| track_counts
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| track_functions
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| none,pl,all
: string
| none
< row
: string
| track_io_timing
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| track_wal_io_timing
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| transaction_buffers
: string
| integer
: string
| postmaster
: string
| 8kB
: string
| 0
: string
| 131072
: string
|
: string
|
: string
| 256kB
< row
: string
| transaction_deferrable
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| transaction_isolation
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| serializable,repeatable read,read committed,read uncommitted
: string
| read committed
< row
: string
| transaction_read_only
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| transaction_timeout
: string
| integer
: string
| user
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| transform_null_equals
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| unix_socket_directories
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
| /var/run/postgresql
< row
: string
| unix_socket_group
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| unix_socket_permissions
: string
| integer
: string
| postmaster
: string
|
: string
| 0
: string
| 511
: string
|
: string
|
: string
| 0777
< row
: string
| update_process_title
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| vacuum_buffer_usage_limit
: string
| integer
: string
| user
: string
| kB
: string
| 0
: string
| 16777216
: string
|
: string
|
: string
| 2MB
< row
: string
| vacuum_cost_delay
: string
| real
: string
| user
: string
| ms
: string
| 0
: string
| 100
: string
|
: string
|
: string
| 0
< row
: string
| vacuum_cost_limit
: string
| integer
: string
| user
: string
|
: string
| 1
: string
| 10000
: string
|
: string
|
: string
| 200
< row
: string
| vacuum_cost_page_dirty
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 10000
: string
|
: string
|
: string
| 20
< row
: string
| vacuum_cost_page_hit
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 10000
: string
|
: string
|
: string
| 1
< row
: string
| vacuum_cost_page_miss
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 10000
: string
|
: string
|
: string
| 2
< row
: string
| vacuum_failsafe_age
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 2100000000
: string
|
: string
|
: string
| 1600000000
< row
: string
| vacuum_freeze_min_age
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1000000000
: string
|
: string
|
: string
| 50000000
< row
: string
| vacuum_freeze_table_age
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 2000000000
: string
|
: string
|
: string
| 150000000
< row
: string
| vacuum_multixact_failsafe_age
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 2100000000
: string
|
: string
|
: string
| 1600000000
< row
: string
| vacuum_multixact_freeze_min_age
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1000000000
: string
|
: string
|
: string
| 5000000
< row
: string
| vacuum_multixact_freeze_table_age
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 2000000000
: string
|
: string
|
: string
| 150000000
< row
: string
| wal_block_size
: string
| integer
: string
| internal
: string
|
: string
| 8192
: string
| 8192
: string
|
: string
|
: string
| 8192
< row
: string
| wal_buffers
: string
| integer
: string
| postmaster
: string
| 8kB
: string
| -1
: string
| 262143
: string
|
: string
|
: string
| 4MB
< row
: string
| wal_compression
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| pglz,lz4,zstd,on>pglz,off,true>pglz,false>off,yes>pglz,no>off,1>pglz,0>off
: string
| off
< row
: string
| wal_consistency_checking
: string
| string
: string
| superuser
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
|
< row
: string
| wal_decode_buffer_size
: string
| integer
: string
| postmaster
: string
| B
: string
| 65536
: string
| 1073741823
: string
|
: string
|
: string
| 512kB
< row
: string
| wal_init_zero
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| wal_keep_size
: string
| integer
: string
| sighup
: string
| MB
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| wal_level
: string
| enum
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
| minimal,replica,logical
: string
| replica
< row
: string
| wal_log_hints
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| wal_receiver_create_temp_slot
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| wal_receiver_status_interval
: string
| integer
: string
| sighup
: string
| s
: string
| 0
: string
| 2147483
: string
|
: string
|
: string
| 10s
< row
: string
| wal_receiver_timeout
: string
| integer
: string
| sighup
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 1min
< row
: string
| wal_recycle
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| wal_retrieve_retry_interval
: string
| integer
: string
| sighup
: string
| ms
: string
| 1
: string
| 2147483647
: string
|
: string
|
: string
| 5s
< row
: string
| wal_segment_size
: string
| integer
: string
| internal
: string
| B
: string
| 1048576
: string
| 1073741824
: string
|
: string
|
: string
| 16MB
< row
: string
| wal_sender_timeout
: string
| integer
: string
| user
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 1min
< row
: string
| wal_skip_threshold
: string
| integer
: string
| user
: string
| kB
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 2MB
< row
: string
| wal_summary_keep_time
: string
| integer
: string
| sighup
: string
| min
: string
| 0
: string
| 35791394
: string
|
: string
|
: string
| 10d
< row
: string
| wal_sync_method
: string
| enum
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
| fsync,fdatasync,open_sync,open_datasync
: string
| fdatasync
< row
: string
| wal_writer_delay
: string
| integer
: string
| sighup
: string
| ms
: string
| 1
: string
| 10000
: string
|
: string
|
: string
| 200ms
< row
: string
| wal_writer_flush_after
: string
| integer
: string
| sighup
: string
| 8kB
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 1MB
< row
: string
| work_mem
: string
| integer
: string
| user
: string
| kB
: string
| 64
: string
| 2147483647
: string
|
: string
|
: string
| 4MB
< row
: string
| xmlbinary
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| base64,hex
: string
| base64
< row
: string
| xmloption
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| content,document
: string
| content
< row
: string
| zero_damaged_pages
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off

== TestConfigurationParameters pg18#1
> exec
| CREATE FUNCTION pg_temp.guc_set(n text, v text) RETURNS text LANGUAGE plpgsql AS $f$
| DECLARE r text;
| BEGIN
|   BEGIN
|     EXECUTE format('SET LOCAL %I = %s', n, v);
|     r := current_setting(n);
|     RAISE EXCEPTION USING ERRCODE = 'OMNI0';
|   EXCEPTION WHEN SQLSTATE 'OMNI0' THEN NULL;
|     WHEN OTHERS THEN r := NULL;
|   END;
|   RETURN r;
| END $f$
< ok 0 -
> exec
| CREATE FUNCTION pg_temp.guc_dummy() RETURNS int LANGUAGE sql AS 'SELECT 1'
< ok 0 -
> exec
| CREATE FUNCTION pg_temp.guc_fn(n text, v text) RETURNS text LANGUAGE plpgsql AS $f$
| DECLARE r text;
| BEGIN
|   BEGIN
|     EXECUTE format('ALTER FUNCTION pg_temp.guc_dummy() SET %I = %s', n, v);
|     SELECT proconfig[1] INTO r FROM pg_proc WHERE oid = 'pg_temp.guc_dummy'::regproc;
|     RAISE EXCEPTION USING ERRCODE = 'OMNI0';
|   EXCEPTION WHEN SQLSTATE 'OMNI0' THEN NULL;
|     WHEN OTHERS THEN r := SQLSTATE || ' ' || SQLERRM;
|   END;
|   RETURN r;
| END $f$
< ok 0 -
> query
| WITH s AS (
|   SELECT name, vartype, coalesce(unit, '') AS unit, context, coalesce(min_val, '') AS min_val, coalesce(max_val, '') AS max_val, enumvals, source, boot_val
|   FROM pg_settings WHERE name NOT LIKE '%.%'
|   UNION ALL
|   SELECT * FROM (VALUES
|     ('is_superuser', 'bool', '', 'internal', '', '', NULL::text[], 'default', 'off'),
|     ('default_with_oids', 'bool', '', 'user', '', '', NULL, 'default', 'off'),
|     ('ssl_renegotiation_limit', 'integer', '', 'user', '0', '0', NULL, 'default', '0'),
|     ('seed', 'real', '', 'user', '-1', '1', NULL, 'default', '0'),
|     ('role', 'string', '', 'user', '', '', NULL, 'default', 'none'),
|     ('session_authorization', 'string', '', 'user', '', '', NULL, 'default', '')) AS hidden
| ), spellings AS (
|   SELECT s.name, c, min(o) AS o FROM s,
|     unnest(s.enumvals || ARRAY['on', 'off', 'true', 'false', 'yes', 'no', '1', '0', 'debug', 'info', 'hot_standby', 'archive']) WITH ORDINALITY AS u(c, o)
|   WHERE s.vartype = 'enum' AND s.context IN ('user', 'superuser')
|   GROUP BY s.name, c
| ), shown AS (
|   SELECT p.name, p.c, p.o, pg_temp.guc_set(p.name, quote_literal(p.c)) AS d, p.c = ANY(s.enumvals) AS listed
|   FROM spellings p JOIN s USING (name)
| )
| SELECT s.name, s.vartype, s.context, s.unit, s.min_val, s.max_val,
|   CASE WHEN pg_temp.guc_fn(s.name, $$'A b', 'c'$$) ~ '^22023 SET .* takes only one argument$' THEN ''
|     WHEN pg_temp.guc_fn(s.name, $$'A b', 'c'$$) LIKE '%="A b", c' THEN 'quote' ELSE 'list' END,
|   CASE WHEN s.vartype <> 'enum' THEN ''
|     WHEN s.context IN ('user', 'superuser') THEN
|       (SELECT string_agg(CASE WHEN d IS NULL OR d = c THEN c ELSE c || '>' || d END, ',' ORDER BY o)
|        FROM shown WHERE shown.name = s.name AND (d IS NOT NULL OR listed))
|     ELSE array_to_string(s.enumvals, ',') END,
|   CASE WHEN s.source = 'client' THEN pg_temp.guc_set(s.name, quote_literal(s.boot_val)) ELSE current_setting(s.name) END
| FROM s ORDER BY lower(s.name)
< result
< column "name" "TEXT"
< column "vartype" "TEXT"
< column "context" "TEXT"
< column "unit" "TEXT"
< column "min_val" "TEXT"
< column "max_val" "TEXT"
< column "case" "TEXT"
< column "array_to_string" "TEXT"
< column "current_setting" "TEXT"
< row
: string
| allow_alter_system
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| allow_in_place_tablespaces
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| allow_system_table_mods
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| application_name
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| archive_cleanup_command
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| archive_command
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| (disabled)
< row
: string
| archive_library
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| archive_mode
: string
| enum
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
| always,on,off
: string
| off
< row
: string
| archive_timeout
: string
| integer
: string
| sighup
: string
| s
: string
| 0
: string
| 1073741823
: string
|
: string
|
: string
| 0
< row
: string
| array_nulls
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| authentication_timeout
: string
| integer
: string
| sighup
: string
| s
: string
| 1
: string
| 600
: string
|
: string
|
: string
| 1min
< row
: string
| autovacuum
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| autovacuum_analyze_scale_factor
: string
| real
: string
| sighup
: string
|
: string
| 0
: string
| 100
: string
|
: string
|
: string
| 0.1
< row
: string
| autovacuum_analyze_threshold
: string
| integer
: string
| sighup
: string
|
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 50
< row
: string
| autovacuum_freeze_max_age
: string
| integer
: string
| postmaster
: string
|
: string
| 100000
: string
| 2000000000
: string
|
: string
|
: string
| 200000000
< row
: string
| autovacuum_max_workers
: string
| integer
: string
| sighup
: string
|
: string
| 1
: string
| 262143
: string
|
: string
|
: string
| 3
< row
: string
| autovacuum_multixact_freeze_max_age
: string
| integer
: string
| postmaster
: string
|
: string
| 10000
: string
| 2000000000
: string
|
: string
|
: string
| 400000000
< row
: string
| autovacuum_naptime
: string
| integer
: string
| sighup
: string
| s
: string
| 1
: string
| 2147483
: string
|
: string
|
: string
| 1min
< row
: string
| autovacuum_vacuum_cost_delay
: string
| real
: string
| sighup
: string
| ms
: string
| -1
: string
| 100
: string
|
: string
|
: string
| 2ms
< row
: string
| autovacuum_vacuum_cost_limit
: string
| integer
: string
| sighup
: string
|
: string
| -1
: string
| 10000
: string
|
: string
|
: string
| -1
< row
: string
| autovacuum_vacuum_insert_scale_factor
: string
| real
: string
| sighup
: string
|
: string
| 0
: string
| 100
: string
|
: string
|
: string
| 0.2
< row
: string
| autovacuum_vacuum_insert_threshold
: string
| integer
: string
| sighup
: string
|
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| 1000
< row
: string
| autovacuum_vacuum_max_threshold
: string
| integer
: string
| sighup
: string
|
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| 100000000
< row
: string
| autovacuum_vacuum_scale_factor
: string
| real
: string
| sighup
: string
|
: string
| 0
: string
| 100
: string
|
: string
|
: string
| 0.2
< row
: string
| autovacuum_vacuum_threshold
: string
| integer
: string
| sighup
: string
|
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 50
< row
: string
| autovacuum_work_mem
: string
| integer
: string
| sighup
: string
| kB
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| -1
< row
: string
| autovacuum_worker_slots
: string
| integer
: string
| postmaster
: string
|
: string
| 1
: string
| 262143
: string
|
: string
|
: string
| 16
< row
: string
| backend_flush_after
: string
| integer
: string
| user
: string
| 8kB
: string
| 0
: string
| 256
: string
|
: string
|
: string
| 0
< row
: string
| backslash_quote
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| safe_encoding,on,off,true>on,false>off,yes>on,no>off,1>on,0>off
: string
| safe_encoding
< row
: string
| backtrace_functions
: string
| string
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| bgwriter_delay
: string
| integer
: string
| sighup
: string
| ms
: string
| 10
: string
| 10000
: string
|
: string
|
: string
| 200ms
< row
: string
| bgwriter_flush_after
: string
| integer
: string
| sighup
: string
| 8kB
: string
| 0
: string
| 256
: string
|
: string
|
: string
| 512kB
< row
: string
| bgwriter_lru_maxpages
: string
| integer
: string
| sighup
: string
|
: string
| 0
: string
| 1073741823
: string
|
: string
|
: string
| 100
< row
: string
| bgwriter_lru_multiplier
: string
| real
: string
| sighup
: string
|
: string
| 0
: string
| 10
: string
|
: string
|
: string
| 2
< row
: string
| block_size
: string
| integer
: string
| internal
: string
|
: string
| 8192
: string
| 8192
: string
|
: string
|
: string
| 8192
< row
: string
| bonjour
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| bonjour_name
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| bytea_output
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| escape,hex
: string
| hex
< row
: string
| check_function_bodies
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| checkpoint_completion_target
: string
| real
: string
| sighup
: string
|
: string
| 0
: string
| 1
: string
|
: string
|
: string
| 0.9
< row
: string
| checkpoint_flush_after
: string
| integer
: string
| sighup
: string
| 8kB
: string
| 0
: string
| 256
: string
|
: string
|
: string
| 256kB
< row
: string
| checkpoint_timeout
: string
| integer
: string
| sighup
: string
| s
: string
| 30
: string
| 86400
: string
|
: string
|
: string
| 5min
< row
: string
| checkpoint_warning
: string
| integer
: string
| sighup
: string
| s
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 30s
< row
: string
| client_connection_check_interval
: string
| integer
: string
| user
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| client_encoding
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| UTF8
< row
: string
| client_min_messages
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| debug5,debug4,debug3,debug2,debug1,log,notice,warning,error,debug>debug2,info
: string
| notice
< row
: string
| cluster_name
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| commit_delay
: string
| integer
: string
| superuser
: string
|
: string
| 0
: string
| 100000
: string
|
: string
|
: string
| 0
< row
: string
| commit_siblings
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1000
: string
|
: string
|
: string
| 5
< row
: string
| commit_timestamp_buffers
: string
| integer
: string
| postmaster
: string
| 8kB
: string
| 0
: string
| 131072
: string
|
: string
|
: string
| 256kB
< row
: string
| composite_type_mismatch
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| error,warn,disabled
: string
| error
< row
: string
| compute_query_id
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| auto,regress,on,off,true>on,false>off,yes>on,no>off,1>on,0>off
: string
| auto
< row
: string
| config_file
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| /var/lib/postgresql/18/docker/postgresql.conf
< row
: string
| constraint_exclusion
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| partition,on,off,true>on,false>off,yes>on,no>off,1>on,0>off
: string
| partition
< row
: string
| cpu_index_tuple_cost
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1.79769e+308
: string
|
: string
|
: string
| 0.005
< row
: string
| cpu_operator_cost
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1.79769e+308
: string
|
: string
|
: string
| 0.0025
< row
: string
| cpu_tuple_cost
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1.79769e+308
: string
|
: string
|
: string
| 0.01
< row
: string
| createrole_self_grant
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
|
< row
: string
| cursor_tuple_fraction
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1
: string
|
: string
|
: string
| 0.1
< row
: string
| data_checksums
: string
| bool
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| data_directory
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| /var/lib/postgresql/18/docker
< row
: string
| data_directory_mode
: string
| integer
: string
| internal
: string
|
: string
| 0
: string
| 511
: string
|
: string
|
: string
| 0700
< row
: string
| data_sync_retry
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| DateStyle
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
| ISO, MDY
< row
: string
| deadlock_timeout
: string
| integer
: string
| superuser
: string
| ms
: string
| 1
: string
| 2147483647
: string
|
: string
|
: string
| 1s
< row
: string
| debug_assertions
: string
| bool
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| debug_discard_caches
: string
| integer
: string
| superuser
: string
|
: string
| 0
: string
| 0
: string
|
: string
|
: string
| 0
< row
: string
| debug_io_direct
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
|
< row
: string
| debug_logical_replication_streaming
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| buffered,immediate
: string
| buffered
< row
: string
| debug_parallel_query
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| off,on,regress,true>on,false>off,yes>on,no>off,1>on,0>off
: string
| off
< row
: string
| debug_pretty_print
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| debug_print_parse
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| debug_print_plan
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| debug_print_rewritten
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| default_statistics_target
: string
| integer
: string
| user
: string
|
: string
| 1
: string
| 10000
: string
|
: string
|
: string
| 100
< row
: string
| default_table_access_method
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| heap
< row
: string
| default_tablespace
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| default_text_search_config
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| pg_catalog.english
< row
: string
| default_toast_compression
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| pglz,lz4
: string
| pglz
< row
: string
| default_transaction_deferrable
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| default_transaction_isolation
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| serializable,repeatable read,read committed,read uncommitted
: string
| read committed
< row
: string
| default_transaction_read_only
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| default_with_oids
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| dynamic_library_path
: string
| string
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| $libdir
< row
: string
| dynamic_shared_memory_type
: string
| enum
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
| posix,sysv,mmap
: string
| posix
< row
: string
| effective_cache_size
: string
| integer
: string
| user
: string
| 8kB
: string
| 1
: string
| 2147483647
: string
|
: string
|
: string
| 4GB
< row
: string
| effective_io_concurrency
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1000
: string
|
: string
|
: string
| 16
< row
: string
| enable_async_append
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_bitmapscan
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_distinct_reordering
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_gathermerge
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_group_by_reordering
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_hashagg
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_hashjoin
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_incremental_sort
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_indexonlyscan
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_indexscan
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_material
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_memoize
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_mergejoin
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_nestloop
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_parallel_append
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_parallel_hash
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_partition_pruning
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_partitionwise_aggregate
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| enable_partitionwise_join
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| enable_presorted_aggregate
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_self_join_elimination
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_seqscan
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_sort
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| enable_tidscan
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| escape_string_warning
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| event_source
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| PostgreSQL
< row
: string
| event_triggers
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| exit_on_error
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| extension_control_path
: string
| string
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| $system
< row
: string
| external_pid_file
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| extra_float_digits
: string
| integer
: string
| user
: string
|
: string
| -15
: string
| 3
: string
|
: string
|
: string
| 1
< row
: string
| file_copy_method
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| copy,clone
: string
| copy
< row
: string
| file_extend_method
: string
| enum
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
| posix_fallocate,write_zeros
: string
| posix_fallocate
< row
: string
| from_collapse_limit
: string
| integer
: string
| user
: string
|
: string
| 1
: string
| 2147483647
: string
|
: string
|
: string
| 8
< row
: string
| fsync
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| full_page_writes
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| geqo
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| geqo_effort
: string
| integer
: string
| user
: string
|
: string
| 1
: string
| 10
: string
|
: string
|
: string
| 5
< row
: string
| geqo_generations
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| geqo_pool_size
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| geqo_seed
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1
: string
|
: string
|
: string
| 0
< row
: string
| geqo_selection_bias
: string
| real
: string
| user
: string
|
: string
| 1.5
: string
| 2
: string
|
: string
|
: string
| 2
< row
: string
| geqo_threshold
: string
| integer
: string
| user
: string
|
: string
| 2
: string
| 2147483647
: string
|
: string
|
: string
| 12
< row
: string
| gin_fuzzy_search_limit
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| gin_pending_list_limit
: string
| integer
: string
| user
: string
| kB
: string
| 64
: string
| 2147483647
: string
|
: string
|
: string
| 4MB
< row
: string
| gss_accept_delegation
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| hash_mem_multiplier
: string
| real
: string
| user
: string
|
: string
| 1
: string
| 1000
: string
|
: string
|
: string
| 2
< row
: string
| hba_file
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| /var/lib/postgresql/18/docker/pg_hba.conf
< row
: string
| hot_standby
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| hot_standby_feedback
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| huge_page_size
: string
| integer
: string
| postmaster
: string
| kB
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| huge_pages
: string
| enum
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
| off,on,try
: string
| try
< row
: string
| huge_pages_status
: string
| enum
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
| off,on,unknown
: string
| off
< row
: string
| icu_validation_level
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| disabled,debug5,debug4,debug3,debug2,debug1,log,notice,warning,error,debug>debug2,info
: string
| warning
< row
: string
| ident_file
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| /var/lib/postgresql/18/docker/pg_ident.conf
< row
: string
| idle_in_transaction_session_timeout
: string
| integer
: string
| user
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| idle_replication_slot_timeout
: string
| integer
: string
| sighup
: string
| s
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| idle_session_timeout
: string
| integer
: string
| user
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| ignore_checksum_failure
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| ignore_invalid_pages
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| ignore_system_indexes
: string
| bool
: string
| backend
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| in_hot_standby
: string
| bool
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| integer_datetimes
: string
| bool
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| IntervalStyle
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| postgres,postgres_verbose,sql_standard,iso_8601
: string
| postgres
< row
: string
| io_combine_limit
: string
| integer
: string
| user
: string
| 8kB
: string
| 1
: string
| 128
: string
|
: string
|
: string
| 128kB
< row
: string
| io_max_combine_limit
: string
| integer
: string
| postmaster
: string
| 8kB
: string
| 1
: string
| 128
: string
|
: string
|
: string
| 128kB
< row
: string
| io_max_concurrency
: string
| integer
: string
| postmaster
: string
|
: string
| -1
: string
| 1024
: string
|
: string
|
: string
| 64
< row
: string
| io_method
: string
| enum
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
| sync,worker,io_uring
: string
| worker
< row
: string
| io_workers
: string
| integer
: string
| sighup
: string
|
: string
| 1
: string
| 32
: string
|
: string
|
: string
| 3
< row
: string
| is_superuser
: string
| bool
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| jit
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| jit_above_cost
: string
| real
: string
| user
: string
|
: string
| -1
: string
| 1.79769e+308
: string
|
: string
|
: string
| 100000
< row
: string
| jit_debugging_support
: string
| bool
: string
| superuser-backend
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| jit_dump_bitcode
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| jit_expressions
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| jit_inline_above_cost
: string
| real
: string
| user
: string
|
: string
| -1
: string
| 1.79769e+308
: string
|
: string
|
: string
| 500000
< row
: string
| jit_optimize_above_cost
: string
| real
: string
| user
: string
|
: string
| -1
: string
| 1.79769e+308
: string
|
: string
|
: string
| 500000
< row
: string
| jit_profiling_support
: string
| bool
: string
| superuser-backend
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| jit_provider
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| llvmjit
< row
: string
| jit_tuple_deforming
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| join_collapse_limit
: string
| integer
: string
| user
: string
|
: string
| 1
: string
| 2147483647
: string
|
: string
|
: string
| 8
< row
: string
| krb_caseins_users
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| krb_server_keyfile
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| FILE:/usr/local/etc/postgresql/krb5.keytab
< row
: string
| lc_messages
: string
| string
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| en_US.utf8
< row
: string
| lc_monetary
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| en_US.utf8
< row
: string
| lc_numeric
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| en_US.utf8
< row
: string
| lc_time
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| en_US.utf8
< row
: string
| listen_addresses
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
| *
< row
: string
| lo_compat_privileges
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| local_preload_libraries
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
| quote
: string
|
: string
|
< row
: string
| lock_timeout
: string
| integer
: string
| user
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| log_autovacuum_min_duration
: string
| integer
: string
| sighup
: string
| ms
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| 10min
< row
: string
| log_checkpoints
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| log_connections
: string
| string
: string
| superuser-backend
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
|
< row
: string
| log_destination
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
| stderr
< row
: string
| log_directory
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| log
< row
: string
| log_disconnections
: string
| bool
: string
| superuser-backend
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_duration
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_error_verbosity
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| terse,default,verbose
: string
| default
< row
: string
| log_executor_stats
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_file_mode
: string
| integer
: string
| sighup
: string
|
: string
| 0
: string
| 511
: string
|
: string
|
: string
| 0600
< row
: string
| log_filename
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| postgresql-%Y-%m-%d_%H%M%S.log
< row
: string
| log_hostname
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_line_prefix
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| %m [%p] 
< row
: string
| log_lock_failures
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_lock_waits
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_min_duration_sample
: string
| integer
: string
| superuser
: string
| ms
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| -1
< row
: string
| log_min_duration_statement
: string
| integer
: string
| superuser
: string
| ms
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| -1
< row
: string
| log_min_error_statement
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| debug5,debug4,debug3,debug2,debug1,info,notice,warning,error,log,fatal,panic,debug>debug2
: string
| error
< row
: string
| log_min_messages
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| debug5,debug4,debug3,debug2,debug1,info,notice,warning,error,log,fatal,panic,debug>debug2
: string
| warning
< row
: string
| log_parameter_max_length
: string
| integer
: string
| superuser
: string
| B
: string
| -1
: string
| 1073741823
: string
|
: string
|
: string
| -1
< row
: string
| log_parameter_max_length_on_error
: string
| integer
: string
| user
: string
| B
: string
| -1
: string
| 1073741823
: string
|
: string
|
: string
| 0
< row
: string
| log_parser_stats
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_planner_stats
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_recovery_conflict_waits
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_replication_commands
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_rotation_age
: string
| integer
: string
| sighup
: string
| min
: string
| 0
: string
| 35791394
: string
|
: string
|
: string
| 1d
< row
: string
| log_rotation_size
: string
| integer
: string
| sighup
: string
| kB
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 10MB
< row
: string
| log_startup_progress_interval
: string
| integer
: string
| sighup
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 10s
< row
: string
| log_statement
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| none,ddl,mod,all
: string
| none
< row
: string
| log_statement_sample_rate
: string
| real
: string
| superuser
: string
|
: string
| 0
: string
| 1
: string
|
: string
|
: string
| 1
< row
: string
| log_statement_stats
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| log_temp_files
: string
| integer
: string
| superuser
: string
| kB
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| -1
< row
: string
| log_timezone
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| UTC
< row
: string
| log_transaction_sample_rate
: string
| real
: string
| superuser
: string
|
: string
| 0
: string
| 1
: string
|
: string
|
: string
| 0
< row
: string
| log_truncate_on_rotation
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| logging_collector
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| logical_decoding_work_mem
: string
| integer
: string
| user
: string
| kB
: string
| 64
: string
| 2147483647
: string
|
: string
|
: string
| 64MB
< row
: string
| maintenance_io_concurrency
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1000
: string
|
: string
|
: string
| 16
< row
: string
| maintenance_work_mem
: string
| integer
: string
| user
: string
| kB
: string
| 64
: string
| 2147483647
: string
|
: string
|
: string
| 64MB
< row
: string
| max_active_replication_origins
: string
| integer
: string
| postmaster
: string
|
: string
| 0
: string
| 262143
: string
|
: string
|
: string
| 10
< row
: string
| max_connections
: string
| integer
: string
| postmaster
: string
|
: string
| 1
: string
| 262143
: string
|
: string
|
: string
| 100
< row
: string
| max_files_per_process
: string
| integer
: string
| postmaster
: string
|
: string
| 64
: string
| 2147483647
: string
|
: string
|
: string
| 1000
< row
: string
| max_function_args
: string
| integer
: string
| internal
: string
|
: string
| 100
: string
| 100
: string
|
: string
|
: string
| 100
< row
: string
| max_identifier_length
: string
| integer
: string
| internal
: string
|
: string
| 63
: string
| 63
: string
|
: string
|
: string
| 63
< row
: string
| max_index_keys
: string
| integer
: string
| internal
: string
|
: string
| 32
: string
| 32
: string
|
: string
|
: string
| 32
< row
: string
| max_locks_per_transaction
: string
| integer
: string
| postmaster
: string
|
: string
| 10
: string
| 2147483647
: string
|
: string
|
: string
| 64
< row
: string
| max_logical_replication_workers
: string
| integer
: string
| postmaster
: string
|
: string
| 0
: string
| 262143
: string
|
: string
|
: string
| 4
< row
: string
| max_notify_queue_pages
: string
| integer
: string
| postmaster
: string
|
: string
| 64
: string
| 2147483647
: string
|
: string
|
: string
| 1048576
< row
: string
| max_parallel_apply_workers_per_subscription
: string
| integer
: string
| sighup
: string
|
: string
| 0
: string
| 1024
: string
|
: string
|
: string
| 2
< row
: string
| max_parallel_maintenance_workers
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1024
: string
|
: string
|
: string
| 2
< row
: string
| max_parallel_workers
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1024
: string
|
: string
|
: string
| 8
< row
: string
| max_parallel_workers_per_gather
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1024
: string
|
: string
|
: string
| 2
< row
: string
| max_pred_locks_per_page
: string
| integer
: string
| sighup
: string
|
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 2
< row
: string
| max_pred_locks_per_relation
: string
| integer
: string
| sighup
: string
|
: string
| -2147483648
: string
| 2147483647
: string
|
: string
|
: string
| -2
< row
: string
| max_pred_locks_per_transaction
: string
| integer
: string
| postmaster
: string
|
: string
| 10
: string
| 2147483647
: string
|
: string
|
: string
| 64
< row
: string
| max_prepared_transactions
: string
| integer
: string
| postmaster
: string
|
: string
| 0
: string
| 262143
: string
|
: string
|
: string
| 0
< row
: string
| max_replication_slots
: string
| integer
: string
| postmaster
: string
|
: string
| 0
: string
| 262143
: string
|
: string
|
: string
| 10
< row
: string
| max_slot_wal_keep_size
: string
| integer
: string
| sighup
: string
| MB
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| -1
< row
: string
| max_stack_depth
: string
| integer
: string
| superuser
: string
| kB
: string
| 100
: string
| 2147483647
: string
|
: string
|
: string
| 2MB
< row
: string
| max_standby_archive_delay
: string
| integer
: string
| sighup
: string
| ms
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| 30s
< row
: string
| max_standby_streaming_delay
: string
| integer
: string
| sighup
: string
| ms
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| 30s
< row
: string
| max_sync_workers_per_subscription
: string
| integer
: string
| sighup
: string
|
: string
| 0
: string
| 262143
: string
|
: string
|
: string
| 2
< row
: string
| max_wal_senders
: string
| integer
: string
| postmaster
: string
|
: string
| 0
: string
| 262143
: string
|
: string
|
: string
| 10
< row
: string
| max_wal_size
: string
| integer
: string
| sighup
: string
| MB
: string
| 2
: string
| 2147483647
: string
|
: string
|
: string
| 1GB
< row
: string
| max_worker_processes
: string
| integer
: string
| postmaster
: string
|
: string
| 0
: string
| 262143
: string
|
: string
|
: string
| 8
< row
: string
| md5_password_warnings
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| min_dynamic_shared_memory
: string
| integer
: string
| postmaster
: string
| MB
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| min_parallel_index_scan_size
: string
| integer
: string
| user
: string
| 8kB
: string
| 0
: string
| 715827882
: string
|
: string
|
: string
| 512kB
< row
: string
| min_parallel_table_scan_size
: string
| integer
: string
| user
: string
| 8kB
: string
| 0
: string
| 715827882
: string
|
: string
|
: string
| 8MB
< row
: string
| min_wal_size
: string
| integer
: string
| sighup
: string
| MB
: string
| 2
: string
| 2147483647
: string
|
: string
|
: string
| 80MB
< row
: string
| multixact_member_buffers
: string
| integer
: string
| postmaster
: string
| 8kB
: string
| 16
: string
| 131072
: string
|
: string
|
: string
| 256kB
< row
: string
| multixact_offset_buffers
: string
| integer
: string
| postmaster
: string
| 8kB
: string
| 16
: string
| 131072
: string
|
: string
|
: string
| 128kB
< row
: string
| notify_buffers
: string
| integer
: string
| postmaster
: string
| 8kB
: string
| 16
: string
| 131072
: string
|
: string
|
: string
| 128kB
< row
: string
| num_os_semaphores
: string
| integer
: string
| internal
: string
|
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 174
< row
: string
| oauth_validator_libraries
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
|
< row
: string
| output_plugin_libraries
: string
| string
: string
| superuser
: string
|
: string
|
: string
|
: string
| quote
: string
|
: string
| pgoutput, test_decoding
< row
: string
| parallel_leader_participation
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| parallel_setup_cost
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1.79769e+308
: string
|
: string
|
: string
| 1000
< row
: string
| parallel_tuple_cost
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1.79769e+308
: string
|
: string
|
: string
| 0.1
< row
: string
| password_encryption
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| md5,scram-sha-256
: string
| scram-sha-256
< row
: string
| plan_cache_mode
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| auto,force_generic_plan,force_custom_plan
: string
| auto
< row
: string
| port
: string
| integer
: string
| postmaster
: string
|
: string
| 1
: string
| 65535
: string
|
: string
|
: string
| 5432
< row
: string
| post_auth_delay
: string
| integer
: string
| backend
: string
| s
: string
| 0
: string
| 2147
: string
|
: string
|
: string
| 0
< row
: string
| pre_auth_delay
: string
| integer
: string
| sighup
: string
| s
: string
| 0
: string
| 60
: string
|
: string
|
: string
| 0
< row
: string
| primary_conninfo
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| primary_slot_name
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| quote_all_identifiers
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| random_page_cost
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1.79769e+308
: string
|
: string
|
: string
| 4
< row
: string
| recovery_end_command
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| recovery_init_sync_method
: string
| enum
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
| fsync,syncfs
: string
| fsync
< row
: string
| recovery_min_apply_delay
: string
| integer
: string
| sighup
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| recovery_prefetch
: string
| enum
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
| off,on,try
: string
| try
< row
: string
| recovery_target
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| recovery_target_action
: string
| enum
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
| pause,promote,shutdown
: string
| pause
< row
: string
| recovery_target_inclusive
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| recovery_target_lsn
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| recovery_target_name
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| recovery_target_time
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| recovery_target_timeline
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| latest
< row
: string
| recovery_target_xid
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| recursive_worktable_factor
: string
| real
: string
| user
: string
|
: string
| 0.001
: string
| 1e+06
: string
|
: string
|
: string
| 10
< row
: string
| remove_temp_files_after_crash
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| reserved_connections
: string
| integer
: string
| postmaster
: string
|
: string
| 0
: string
| 262143
: string
|
: string
|
: string
| 0
< row
: string
| restart_after_crash
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| restore_command
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| restrict_nonsystem_relation_kind
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
|
< row
: string
| role
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| none
< row
: string
| row_security
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| scram_iterations
: string
| integer
: string
| user
: string
|
: string
| 1
: string
| 2147483647
: string
|
: string
|
: string
| 4096
< row
: string
| search_path
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
| quote
: string
|
: string
| "$user", public
< row
: string
| seed
: string
| real
: string
| user
: string
|
: string
| -1
: string
| 1
: string
|
: string
|
: string
| unavailable
< row
: string
| segment_size
: string
| integer
: string
| internal
: string
| 8kB
: string
| 131072
: string
| 131072
: string
|
: string
|
: string
| 1GB
< row
: string
| send_abort_for_crash
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| send_abort_for_kill
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| seq_page_cost
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1.79769e+308
: string
|
: string
|
: string
| 1
< row
: string
| serializable_buffers
: string
| integer
: string
| postmaster
: string
| 8kB
: string
| 16
: string
| 131072
: string
|
: string
|
: string
| 256kB
< row
: string
| server_encoding
: string
| string
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| UTF8
< row
: string
| server_version
: string
| string
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| 18.7
< row
: string
| server_version_num
: string
| integer
: string
| internal
: string
|
: string
| 180007
: string
| 180007
: string
|
: string
|
: string
| 180007
< row
: string
| session_authorization
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| postgres
< row
: string
| session_preload_libraries
: string
| string
: string
| superuser
: string
|
: string
|
: string
|
: string
| quote
: string
|
: string
|
< row
: string
| session_replication_role
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| origin,replica,local
: string
| origin
< row
: string
| shared_buffers
: string
| integer
: string
| postmaster
: string
| 8kB
: string
| 16
: string
| 1073741823
: string
|
: string
|
: string
| 128MB
< row
: string
| shared_memory_size
: string
| integer
: string
| internal
: string
| MB
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 150MB
< row
: string
| shared_memory_size_in_huge_pages
: string
| integer
: string
| internal
: string
|
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| 75
< row
: string
| shared_memory_type
: string
| enum
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
| sysv,mmap
: string
| mmap
< row
: string
| shared_preload_libraries
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
|
< row
: string
| ssl
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| ssl_ca_file
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| ssl_cert_file
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| server.crt
< row
: string
| ssl_ciphers
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| HIGH:MEDIUM:+3DES:!aNULL
< row
: string
| ssl_crl_dir
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| ssl_crl_file
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| ssl_dh_params_file
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| ssl_groups
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| X25519:prime256v1
< row
: string
| ssl_key_file
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| server.key
< row
: string
| ssl_library
: string
| string
: string
| internal
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| OpenSSL
< row
: string
| ssl_max_protocol_version
: string
| enum
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
| ,TLSv1,TLSv1.1,TLSv1.2,TLSv1.3
: string
|
< row
: string
| ssl_min_protocol_version
: string
| enum
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
| TLSv1,TLSv1.1,TLSv1.2,TLSv1.3
: string
| TLSv1.2
< row
: string
| ssl_passphrase_command
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| ssl_passphrase_command_supports_reload
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| ssl_prefer_server_ciphers
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| ssl_renegotiation_limit
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 0
: string
|
: string
|
: string
| 0
< row
: string
| ssl_tls13_ciphers
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| standard_conforming_strings
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| statement_timeout
: string
| integer
: string
| user
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| stats_fetch_consistency
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| none,cache,snapshot
: string
| cache
< row
: string
| subtransaction_buffers
: string
| integer
: string
| postmaster
: string
| 8kB
: string
| 0
: string
| 131072
: string
|
: string
|
: string
| 256kB
< row
: string
| summarize_wal
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| superuser_reserved_connections
: string
| integer
: string
| postmaster
: string
|
: string
| 0
: string
| 262143
: string
|
: string
|
: string
| 3
< row
: string
| sync_replication_slots
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| synchronize_seqscans
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| synchronized_standby_slots
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
|
< row
: string
| synchronous_commit
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| local,remote_write,remote_apply,on,off,true>on,false>off,yes>on,no>off,1>on,0>off
: string
| on
< row
: string
| synchronous_standby_names
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
|
< row
: string
| syslog_facility
: string
| enum
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
| local0,local1,local2,local3,local4,local5,local6,local7
: string
| local0
< row
: string
| syslog_ident
: string
| string
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| postgres
< row
: string
| syslog_sequence_numbers
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| syslog_split_messages
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| tcp_keepalives_count
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 9
< row
: string
| tcp_keepalives_idle
: string
| integer
: string
| user
: string
| s
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 7200
< row
: string
| tcp_keepalives_interval
: string
| integer
: string
| user
: string
| s
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 75
< row
: string
| tcp_user_timeout
: string
| integer
: string
| user
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| temp_buffers
: string
| integer
: string
| user
: string
| 8kB
: string
| 100
: string
| 1073741823
: string
|
: string
|
: string
| 8MB
< row
: string
| temp_file_limit
: string
| integer
: string
| superuser
: string
| kB
: string
| -1
: string
| 2147483647
: string
|
: string
|
: string
| -1
< row
: string
| temp_tablespaces
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
| quote
: string
|
: string
|
< row
: string
| TimeZone
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| UTC
< row
: string
| timezone_abbreviations
: string
| string
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| Default
< row
: string
| trace_connection_negotiation
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| trace_notify
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| trace_sort
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| track_activities
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| track_activity_query_size
: string
| integer
: string
| postmaster
: string
| B
: string
| 100
: string
| 1048576
: string
|
: string
|
: string
| 1kB
< row
: string
| track_commit_timestamp
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| track_cost_delay_timing
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| track_counts
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| track_functions
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| none,pl,all
: string
| none
< row
: string
| track_io_timing
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| track_wal_io_timing
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| transaction_buffers
: string
| integer
: string
| postmaster
: string
| 8kB
: string
| 0
: string
| 131072
: string
|
: string
|
: string
| 256kB
< row
: string
| transaction_deferrable
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| transaction_isolation
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| serializable,repeatable read,read committed,read uncommitted
: string
| read committed
< row
: string
| transaction_read_only
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| transaction_timeout
: string
| integer
: string
| user
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| transform_null_equals
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| unix_socket_directories
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
| /var/run/postgresql
< row
: string
| unix_socket_group
: string
| string
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
|
< row
: string
| unix_socket_permissions
: string
| integer
: string
| postmaster
: string
|
: string
| 0
: string
| 511
: string
|
: string
|
: string
| 0777
< row
: string
| update_process_title
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| vacuum_buffer_usage_limit
: string
| integer
: string
| user
: string
| kB
: string
| 0
: string
| 16777216
: string
|
: string
|
: string
| 2MB
< row
: string
| vacuum_cost_delay
: string
| real
: string
| user
: string
| ms
: string
| 0
: string
| 100
: string
|
: string
|
: string
| 0
< row
: string
| vacuum_cost_limit
: string
| integer
: string
| user
: string
|
: string
| 1
: string
| 10000
: string
|
: string
|
: string
| 200
< row
: string
| vacuum_cost_page_dirty
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 10000
: string
|
: string
|
: string
| 20
< row
: string
| vacuum_cost_page_hit
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 10000
: string
|
: string
|
: string
| 1
< row
: string
| vacuum_cost_page_miss
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 10000
: string
|
: string
|
: string
| 2
< row
: string
| vacuum_failsafe_age
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 2100000000
: string
|
: string
|
: string
| 1600000000
< row
: string
| vacuum_freeze_min_age
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1000000000
: string
|
: string
|
: string
| 50000000
< row
: string
| vacuum_freeze_table_age
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 2000000000
: string
|
: string
|
: string
| 150000000
< row
: string
| vacuum_max_eager_freeze_failure_rate
: string
| real
: string
| user
: string
|
: string
| 0
: string
| 1
: string
|
: string
|
: string
| 0.03
< row
: string
| vacuum_multixact_failsafe_age
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 2100000000
: string
|
: string
|
: string
| 1600000000
< row
: string
| vacuum_multixact_freeze_min_age
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 1000000000
: string
|
: string
|
: string
| 5000000
< row
: string
| vacuum_multixact_freeze_table_age
: string
| integer
: string
| user
: string
|
: string
| 0
: string
| 2000000000
: string
|
: string
|
: string
| 150000000
< row
: string
| vacuum_truncate
: string
| bool
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| wal_block_size
: string
| integer
: string
| internal
: string
|
: string
| 8192
: string
| 8192
: string
|
: string
|
: string
| 8192
< row
: string
| wal_buffers
: string
| integer
: string
| postmaster
: string
| 8kB
: string
| -1
: string
| 262143
: string
|
: string
|
: string
| 4MB
< row
: string
| wal_compression
: string
| enum
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
| pglz,lz4,zstd,on>pglz,off,true>pglz,false>off,yes>pglz,no>off,1>pglz,0>off
: string
| off
< row
: string
| wal_consistency_checking
: string
| string
: string
| superuser
: string
|
: string
|
: string
|
: string
| list
: string
|
: string
|
< row
: string
| wal_decode_buffer_size
: string
| integer
: string
| postmaster
: string
| B
: string
| 65536
: string
| 1073741823
: string
|
: string
|
: string
| 512kB
< row
: string
| wal_init_zero
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| wal_keep_size
: string
| integer
: string
| sighup
: string
| MB
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 0
< row
: string
| wal_level
: string
| enum
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
| minimal,replica,logical
: string
| replica
< row
: string
| wal_log_hints
: string
| bool
: string
| postmaster
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| wal_receiver_create_temp_slot
: string
| bool
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
< row
: string
| wal_receiver_status_interval
: string
| integer
: string
| sighup
: string
| s
: string
| 0
: string
| 2147483
: string
|
: string
|
: string
| 10s
< row
: string
| wal_receiver_timeout
: string
| integer
: string
| sighup
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 1min
< row
: string
| wal_recycle
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| on
< row
: string
| wal_retrieve_retry_interval
: string
| integer
: string
| sighup
: string
| ms
: string
| 1
: string
| 2147483647
: string
|
: string
|
: string
| 5s
< row
: string
| wal_segment_size
: string
| integer
: string
| internal
: string
| B
: string
| 1048576
: string
| 1073741824
: string
|
: string
|
: string
| 16MB
< row
: string
| wal_sender_timeout
: string
| integer
: string
| user
: string
| ms
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 1min
< row
: string
| wal_skip_threshold
: string
| integer
: string
| user
: string
| kB
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 2MB
< row
: string
| wal_summary_keep_time
: string
| integer
: string
| sighup
: string
| min
: string
| 0
: string
| 35791394
: string
|
: string
|
: string
| 10d
< row
: string
| wal_sync_method
: string
| enum
: string
| sighup
: string
|
: string
|
: string
|
: string
|
: string
| fsync,fdatasync,open_sync,open_datasync
: string
| fdatasync
< row
: string
| wal_writer_delay
: string
| integer
: string
| sighup
: string
| ms
: string
| 1
: string
| 10000
: string
|
: string
|
: string
| 200ms
< row
: string
| wal_writer_flush_after
: string
| integer
: string
| sighup
: string
| 8kB
: string
| 0
: string
| 2147483647
: string
|
: string
|
: string
| 1MB
< row
: string
| work_mem
: string
| integer
: string
| user
: string
| kB
: string
| 64
: string
| 2147483647
: string
|
: string
|
: string
| 4MB
< row
: string
| xmlbinary
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| base64,hex
: string
| base64
< row
: string
| xmloption
: string
| enum
: string
| user
: string
|
: string
|
: string
|
: string
|
: string
| content,document
: string
| content
< row
: string
| zero_damaged_pages
: string
| bool
: string
| superuser
: string
|
: string
|
: string
|
: string
|
: string
|
: string
| off
