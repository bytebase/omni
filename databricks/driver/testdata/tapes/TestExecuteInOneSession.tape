-- pin: driver dbc-3c689f3f-f754.cloud.databricks.com sha256:21c3596967a931ba19b528877357d45cb7c2ea34abc68315d0c4ca7907d9f408 4.2.0 warehouse_id=45847ad2fbd0b316 catalog=workspace

== TestExecuteInOneSession driver#1
> raw
| {"method":"POST","route":"/api/2.0/sql/statements","body":"{\"catalog\":\"workspace\",\"statement\":\"DROP SCHEMA IF EXISTS `workspace`.`omni_session` CASCADE\",\"warehouse_id\":\"45847ad2fbd0b316\"}"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"statement_id\":\"00000000-0000-0000-0000-000000000001\",\"status\":{\"state\":\"SUCCEEDED\"},\"manifest\":{\"format\":\"JSON_ARRAY\",\"schema\":{},\"truncated\":false},\"result\":{}}"}
> raw
| {"method":"POST","route":"/api/2.0/sql/sessions","body":"{\"warehouse_id\":\"45847ad2fbd0b316\",\"catalog\":\"workspace\"}"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"session_id\":\"00000000-0000-0000-0000-000000000002\"}"}
> raw
| {"method":"POST","route":"/api/2.0/sql/statements","body":"{\"session_id\":\"00000000-0000-0000-0000-000000000002\",\"statement\":\"CREATE SCHEMA `workspace`.`omni_session`\",\"warehouse_id\":\"45847ad2fbd0b316\"}"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"statement_id\":\"00000000-0000-0000-0000-000000000003\",\"status\":{\"state\":\"SUCCEEDED\"},\"manifest\":{\"format\":\"JSON_ARRAY\",\"schema\":{},\"truncated\":false},\"result\":{}}"}
> raw
| {"method":"POST","route":"/api/2.0/sql/statements","body":"{\"session_id\":\"00000000-0000-0000-0000-000000000002\",\"statement\":\"USE SCHEMA omni_session\",\"warehouse_id\":\"45847ad2fbd0b316\"}"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"statement_id\":\"00000000-0000-0000-0000-000000000004\",\"status\":{\"state\":\"SUCCEEDED\"},\"manifest\":{\"format\":\"JSON_ARRAY\",\"schema\":{},\"truncated\":false},\"result\":{}}"}
> raw
| {"method":"POST","route":"/api/2.0/sql/statements","body":"{\"session_id\":\"00000000-0000-0000-0000-000000000002\",\"statement\":\"DECLARE v INT DEFAULT 7\",\"warehouse_id\":\"45847ad2fbd0b316\"}"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"statement_id\":\"00000000-0000-0000-0000-000000000005\",\"status\":{\"state\":\"SUCCEEDED\"},\"manifest\":{\"format\":\"JSON_ARRAY\",\"schema\":{},\"truncated\":false},\"result\":{}}"}
> raw
| {"method":"POST","route":"/api/2.0/sql/statements","body":"{\"session_id\":\"00000000-0000-0000-0000-000000000002\",\"statement\":\"CREATE TABLE t (a INT)\",\"warehouse_id\":\"45847ad2fbd0b316\"}"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"statement_id\":\"00000000-0000-0000-0000-000000000006\",\"status\":{\"state\":\"SUCCEEDED\"},\"manifest\":{\"format\":\"JSON_ARRAY\",\"schema\":{},\"truncated\":false},\"result\":{}}"}
> raw
| {"method":"POST","route":"/api/2.0/sql/statements","body":"{\"session_id\":\"00000000-0000-0000-0000-000000000002\",\"statement\":\"CREATE TEMPORARY VIEW w AS SELECT v AS a\",\"warehouse_id\":\"45847ad2fbd0b316\"}"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"statement_id\":\"00000000-0000-0000-0000-000000000007\",\"status\":{\"state\":\"SUCCEEDED\"},\"manifest\":{\"format\":\"JSON_ARRAY\",\"schema\":{},\"truncated\":false},\"result\":{}}"}
> raw
| {"method":"POST","route":"/api/2.0/sql/statements","body":"{\"session_id\":\"00000000-0000-0000-0000-000000000002\",\"statement\":\"INSERT INTO t SELECT a FROM w\",\"warehouse_id\":\"45847ad2fbd0b316\"}"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"statement_id\":\"00000000-0000-0000-0000-000000000008\",\"status\":{\"state\":\"SUCCEEDED\"},\"manifest\":{\"format\":\"JSON_ARRAY\",\"schema\":{\"column_count\":2,\"columns\":[{\"name\":\"num_affected_rows\",\"type_text\":\"BIGINT\",\"type_name\":\"LONG\",\"nullable\":false},{\"name\":\"num_inserted_rows\",\"type_text\":\"BIGINT\",\"type_name\":\"LONG\",\"position\":1,\"nullable\":false}]},\"truncated\":false},\"result\":{\"data_array\":[[\"1\",\"1\"]]}}"}
> raw
| {"method":"DELETE","route":"/api/2.0/sql/sessions/00000000-0000-0000-0000-000000000002?warehouse_id=45847ad2fbd0b316","body":"null"}
< raw
| {"status":400,"contentType":"application/json","body":"{\"error_code\":\"MALFORMED_REQUEST\",\"message\":\"Invalid JSON given in the body of the request - expected a map\"}"}
> raw
| {"method":"POST","route":"/api/2.0/sql/statements","body":"{\"catalog\":\"workspace\",\"statement\":\"SELECT a FROM `workspace`.`omni_session`.t\",\"warehouse_id\":\"45847ad2fbd0b316\"}"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"statement_id\":\"00000000-0000-0000-0000-000000000009\",\"status\":{\"state\":\"SUCCEEDED\"},\"manifest\":{\"format\":\"JSON_ARRAY\",\"schema\":{\"column_count\":1,\"columns\":[{\"name\":\"a\",\"type_text\":\"INT\",\"type_name\":\"INT\",\"nullable\":false}]},\"truncated\":false},\"result\":{\"data_array\":[[\"7\"]]}}"}
> raw
| {"method":"POST","route":"/api/2.0/sql/statements","body":"{\"catalog\":\"workspace\",\"statement\":\"INSERT INTO t VALUES (1)\",\"warehouse_id\":\"45847ad2fbd0b316\"}"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"statement_id\":\"00000000-0000-0000-0000-00000000000a\",\"status\":{\"state\":\"FAILED\",\"error\":{\"error_code\":\"BAD_REQUEST\",\"message\":\"[TABLE_OR_VIEW_NOT_FOUND] The table or view `t` cannot be found. Verify the spelling and correctness of the schema and catalog.\\nSearch path: [`system`.`builtin`, `system`.`ai`, `system`.`session`, `workspace`.`default`].\\nIf you did not qualify the name with a schema, verify the current_schema() output, or qualify the name with the correct schema and catalog.\\nTo tolerate the error on drop use DROP VIEW IF EXISTS or DROP TABLE IF EXISTS. SQLSTATE: 42P01; line 1 pos 12\"},\"sql_state\":\"42P01\"}}"}
> raw
| {"method":"POST","route":"/api/2.0/sql/statements","body":"{\"catalog\":\"workspace\",\"statement\":\"DROP SCHEMA IF EXISTS `workspace`.`omni_session` CASCADE\",\"warehouse_id\":\"45847ad2fbd0b316\"}"}
< raw
| {"status":200,"contentType":"application/json","body":"{\"statement_id\":\"00000000-0000-0000-0000-00000000000b\",\"status\":{\"state\":\"SUCCEEDED\"},\"manifest\":{\"format\":\"JSON_ARRAY\",\"schema\":{},\"truncated\":false},\"result\":{}}"}
