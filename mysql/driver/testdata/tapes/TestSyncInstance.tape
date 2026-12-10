-- pin: default mysql:8.0.46 sha256:7dcddc01f13bab2f15cde676d44d01f61fc9f99fe7785e86196dfc07d358ae2b mysql-8.0.46
-- pin: lctn1 mysql:8.0.46 sha256:7dcddc01f13bab2f15cde676d44d01f61fc9f99fe7785e86196dfc07d358ae2b mysql-8.0.46
-- pin: mysql84 mysql:8.4.13 sha256:a81d043930e51745522bd5c430961cf8286f0a23f0a9a2a6e0108f7ea71b0902 mysql-8.4.13

== TestSyncInstance/default default#1
> exec
|
| 				CREATE DATABASE sync_extra CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci;
| 				CREATE USER 'sync_reader'@'%' IDENTIFIED BY 'reader-pass';
| 				GRANT SELECT ON sync_extra.* TO 'sync_reader'@'%';
| 				CREATE USER 'sync''quote'@'%' IDENTIFIED BY 'quote-pass';
| 			
< ok 0 0
> exec
| SET @omni_saved_sql_mode = @@SESSION.sql_mode, SESSION sql_mode = ''
< ok 0 0
> query
| SELECT VERSION()
< result
< column "VERSION()" "VARCHAR" "string"
< row
: bytes
| 8.0.46
> query
| SHOW VARIABLES LIKE 'lower_case_table_names'
< result
< column "Variable_name" "VARCHAR" "string"
< column "Value" "VARCHAR"
< row
: bytes
| lower_case_table_names
: bytes
| 0
> query
|
| 	SELECT
| 		user,
| 		host
| 	FROM mysql.user
| 	WHERE user <> ''
| 		AND user NOT LIKE 'mysql.%'
| 	ORDER BY user, host
| 	
< result
< column "user" "CHAR" "string"
< column "host" "CHAR" "string"
< row
: bytes
| omni_test
: bytes
| %
< row
: bytes
| root
: bytes
| %
< row
: bytes
| root
: bytes
| localhost
< row
: bytes
| sync'quote
: bytes
| %
< row
: bytes
| sync_reader
: bytes
| %
> query
| SHOW GRANTS FOR 'omni_test'@'%'
< result
< column "Grants for omni_test@%" "VARCHAR" "string"
< row
: bytes
| GRANT USAGE ON *.* TO `omni_test`@`%`
< row
: bytes
| GRANT ALL PRIVILEGES ON `omni\_t\_%`.* TO `omni_test`@`%`
> query
| SHOW GRANTS FOR 'root'@'%'
< result
< column "Grants for root@%" "VARCHAR" "string"
< row
: bytes
| GRANT SELECT, INSERT, UPDATE, DELETE, CREATE, DROP, RELOAD, SHUTDOWN, PROCESS, FILE, REFERENCES, INDEX, ALTER, SHOW DATABASES, SUPER, CREATE TEMPORARY TABLES, LOCK TABLES, EXECUTE, REPLICATION SLAVE, REPLICATION CLIENT, CREATE VIEW, SHOW VIEW, CREATE ROUTINE, ALTER ROUTINE, CREATE USER, EVENT, TRIGGER, CREATE TABLESPACE, CREATE ROLE, DROP ROLE ON *.* TO `root`@`%` WITH GRANT OPTION
< row
: bytes
| GRANT APPLICATION_PASSWORD_ADMIN,AUDIT_ABORT_EXEMPT,AUDIT_ADMIN,AUTHENTICATION_POLICY_ADMIN,BACKUP_ADMIN,BINLOG_ADMIN,BINLOG_ENCRYPTION_ADMIN,CLONE_ADMIN,CONNECTION_ADMIN,ENCRYPTION_KEY_ADMIN,FIREWALL_EXEMPT,FLUSH_OPTIMIZER_COSTS,FLUSH_STATUS,FLUSH_TABLES,FLUSH_USER_RESOURCES,GROUP_REPLICATION_ADMIN,GROUP_REPLICATION_STREAM,INNODB_REDO_LOG_ARCHIVE,INNODB_REDO_LOG_ENABLE,PASSWORDLESS_USER_ADMIN,PERSIST_RO_VARIABLES_ADMIN,REPLICATION_APPLIER,REPLICATION_SLAVE_ADMIN,RESOURCE_GROUP_ADMIN,RESOURCE_GROUP_USER,ROLE_ADMIN,SENSITIVE_VARIABLES_OBSERVER,SERVICE_CONNECTION_ADMIN,SESSION_VARIABLES_ADMIN,SET_USER_ID,SHOW_ROUTINE,SYSTEM_USER,SYSTEM_VARIABLES_ADMIN,TABLE_ENCRYPTION_ADMIN,TELEMETRY_LOG_ADMIN,XA_RECOVER_ADMIN ON *.* TO `root`@`%` WITH GRANT OPTION
> query
| SHOW GRANTS FOR 'root'@'localhost'
< result
< column "Grants for root@localhost" "VARCHAR" "string"
< row
: bytes
| GRANT SELECT, INSERT, UPDATE, DELETE, CREATE, DROP, RELOAD, SHUTDOWN, PROCESS, FILE, REFERENCES, INDEX, ALTER, SHOW DATABASES, SUPER, CREATE TEMPORARY TABLES, LOCK TABLES, EXECUTE, REPLICATION SLAVE, REPLICATION CLIENT, CREATE VIEW, SHOW VIEW, CREATE ROUTINE, ALTER ROUTINE, CREATE USER, EVENT, TRIGGER, CREATE TABLESPACE, CREATE ROLE, DROP ROLE ON *.* TO `root`@`localhost` WITH GRANT OPTION
< row
: bytes
| GRANT APPLICATION_PASSWORD_ADMIN,AUDIT_ABORT_EXEMPT,AUDIT_ADMIN,AUTHENTICATION_POLICY_ADMIN,BACKUP_ADMIN,BINLOG_ADMIN,BINLOG_ENCRYPTION_ADMIN,CLONE_ADMIN,CONNECTION_ADMIN,ENCRYPTION_KEY_ADMIN,FIREWALL_EXEMPT,FLUSH_OPTIMIZER_COSTS,FLUSH_STATUS,FLUSH_TABLES,FLUSH_USER_RESOURCES,GROUP_REPLICATION_ADMIN,GROUP_REPLICATION_STREAM,INNODB_REDO_LOG_ARCHIVE,INNODB_REDO_LOG_ENABLE,PASSWORDLESS_USER_ADMIN,PERSIST_RO_VARIABLES_ADMIN,REPLICATION_APPLIER,REPLICATION_SLAVE_ADMIN,RESOURCE_GROUP_ADMIN,RESOURCE_GROUP_USER,ROLE_ADMIN,SENSITIVE_VARIABLES_OBSERVER,SERVICE_CONNECTION_ADMIN,SESSION_VARIABLES_ADMIN,SET_USER_ID,SHOW_ROUTINE,SYSTEM_USER,SYSTEM_VARIABLES_ADMIN,TABLE_ENCRYPTION_ADMIN,TELEMETRY_LOG_ADMIN,XA_RECOVER_ADMIN ON *.* TO `root`@`localhost` WITH GRANT OPTION
< row
: bytes
| GRANT PROXY ON ``@`` TO `root`@`localhost` WITH GRANT OPTION
> query
| SHOW GRANTS FOR 'sync''quote'@'%'
< result
< column "Grants for sync'quote@%" "VARCHAR" "string"
< row
: bytes
| GRANT USAGE ON *.* TO `sync'quote`@`%`
> query
| SHOW GRANTS FOR 'sync_reader'@'%'
< result
< column "Grants for sync_reader@%" "VARCHAR" "string"
< row
: bytes
| GRANT USAGE ON *.* TO `sync_reader`@`%`
< row
: bytes
| GRANT SELECT ON `sync_extra`.* TO `sync_reader`@`%`
> query
|
| 		SELECT
| 			SCHEMA_NAME,
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME
| 		FROM information_schema.SCHEMATA
| 		WHERE LOWER(SCHEMA_NAME) NOT IN ('LBACSYS', 'ORAAUDITOR', 'SYS', '__public', 'information_schema', 'mysql', 'oceanbase', 'performance_schema', 'sys')
| 		ORDER BY SCHEMA_NAME
< result
< column "SCHEMA_NAME" "VARCHAR" "string"
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR" "string"
< column "DEFAULT_COLLATION_NAME" "VARCHAR" "string"
< row
: bytes
| sync_extra
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| test
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
> query
| SHOW VARIABLES LIKE 'foreign_key_checks'
< result
< column "Variable_name" "VARCHAR" "string"
< column "Value" "VARCHAR"
< row
: bytes
| foreign_key_checks
: bytes
| ON
> exec
| SET SESSION sql_mode = @omni_saved_sql_mode
< ok 0 0

== TestSyncInstance/lctn1 lctn1#1
> exec
|
| 				CREATE DATABASE sync_extra CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci;
| 				CREATE USER 'sync_reader'@'%' IDENTIFIED BY 'reader-pass';
| 				GRANT SELECT ON sync_extra.* TO 'sync_reader'@'%';
| 				CREATE USER 'sync''quote'@'%' IDENTIFIED BY 'quote-pass';
| 			
< ok 0 0
> exec
| SET @omni_saved_sql_mode = @@SESSION.sql_mode, SESSION sql_mode = ''
< ok 0 0
> query
| SELECT VERSION()
< result
< column "VERSION()" "VARCHAR" "string"
< row
: bytes
| 8.0.46
> query
| SHOW VARIABLES LIKE 'lower_case_table_names'
< result
< column "Variable_name" "VARCHAR" "string"
< column "Value" "VARCHAR"
< row
: bytes
| lower_case_table_names
: bytes
| 1
> query
|
| 	SELECT
| 		user,
| 		host
| 	FROM mysql.user
| 	WHERE user <> ''
| 		AND user NOT LIKE 'mysql.%'
| 	ORDER BY user, host
| 	
< result
< column "user" "CHAR" "string"
< column "host" "CHAR" "string"
< row
: bytes
| omni_test
: bytes
| %
< row
: bytes
| root
: bytes
| %
< row
: bytes
| root
: bytes
| localhost
< row
: bytes
| sync'quote
: bytes
| %
< row
: bytes
| sync_reader
: bytes
| %
> query
| SHOW GRANTS FOR 'omni_test'@'%'
< result
< column "Grants for omni_test@%" "VARCHAR" "string"
< row
: bytes
| GRANT USAGE ON *.* TO `omni_test`@`%`
< row
: bytes
| GRANT ALL PRIVILEGES ON `omni\_t\_%`.* TO `omni_test`@`%`
> query
| SHOW GRANTS FOR 'root'@'%'
< result
< column "Grants for root@%" "VARCHAR" "string"
< row
: bytes
| GRANT SELECT, INSERT, UPDATE, DELETE, CREATE, DROP, RELOAD, SHUTDOWN, PROCESS, FILE, REFERENCES, INDEX, ALTER, SHOW DATABASES, SUPER, CREATE TEMPORARY TABLES, LOCK TABLES, EXECUTE, REPLICATION SLAVE, REPLICATION CLIENT, CREATE VIEW, SHOW VIEW, CREATE ROUTINE, ALTER ROUTINE, CREATE USER, EVENT, TRIGGER, CREATE TABLESPACE, CREATE ROLE, DROP ROLE ON *.* TO `root`@`%` WITH GRANT OPTION
< row
: bytes
| GRANT APPLICATION_PASSWORD_ADMIN,AUDIT_ABORT_EXEMPT,AUDIT_ADMIN,AUTHENTICATION_POLICY_ADMIN,BACKUP_ADMIN,BINLOG_ADMIN,BINLOG_ENCRYPTION_ADMIN,CLONE_ADMIN,CONNECTION_ADMIN,ENCRYPTION_KEY_ADMIN,FIREWALL_EXEMPT,FLUSH_OPTIMIZER_COSTS,FLUSH_STATUS,FLUSH_TABLES,FLUSH_USER_RESOURCES,GROUP_REPLICATION_ADMIN,GROUP_REPLICATION_STREAM,INNODB_REDO_LOG_ARCHIVE,INNODB_REDO_LOG_ENABLE,PASSWORDLESS_USER_ADMIN,PERSIST_RO_VARIABLES_ADMIN,REPLICATION_APPLIER,REPLICATION_SLAVE_ADMIN,RESOURCE_GROUP_ADMIN,RESOURCE_GROUP_USER,ROLE_ADMIN,SENSITIVE_VARIABLES_OBSERVER,SERVICE_CONNECTION_ADMIN,SESSION_VARIABLES_ADMIN,SET_USER_ID,SHOW_ROUTINE,SYSTEM_USER,SYSTEM_VARIABLES_ADMIN,TABLE_ENCRYPTION_ADMIN,TELEMETRY_LOG_ADMIN,XA_RECOVER_ADMIN ON *.* TO `root`@`%` WITH GRANT OPTION
> query
| SHOW GRANTS FOR 'root'@'localhost'
< result
< column "Grants for root@localhost" "VARCHAR" "string"
< row
: bytes
| GRANT SELECT, INSERT, UPDATE, DELETE, CREATE, DROP, RELOAD, SHUTDOWN, PROCESS, FILE, REFERENCES, INDEX, ALTER, SHOW DATABASES, SUPER, CREATE TEMPORARY TABLES, LOCK TABLES, EXECUTE, REPLICATION SLAVE, REPLICATION CLIENT, CREATE VIEW, SHOW VIEW, CREATE ROUTINE, ALTER ROUTINE, CREATE USER, EVENT, TRIGGER, CREATE TABLESPACE, CREATE ROLE, DROP ROLE ON *.* TO `root`@`localhost` WITH GRANT OPTION
< row
: bytes
| GRANT APPLICATION_PASSWORD_ADMIN,AUDIT_ABORT_EXEMPT,AUDIT_ADMIN,AUTHENTICATION_POLICY_ADMIN,BACKUP_ADMIN,BINLOG_ADMIN,BINLOG_ENCRYPTION_ADMIN,CLONE_ADMIN,CONNECTION_ADMIN,ENCRYPTION_KEY_ADMIN,FIREWALL_EXEMPT,FLUSH_OPTIMIZER_COSTS,FLUSH_STATUS,FLUSH_TABLES,FLUSH_USER_RESOURCES,GROUP_REPLICATION_ADMIN,GROUP_REPLICATION_STREAM,INNODB_REDO_LOG_ARCHIVE,INNODB_REDO_LOG_ENABLE,PASSWORDLESS_USER_ADMIN,PERSIST_RO_VARIABLES_ADMIN,REPLICATION_APPLIER,REPLICATION_SLAVE_ADMIN,RESOURCE_GROUP_ADMIN,RESOURCE_GROUP_USER,ROLE_ADMIN,SENSITIVE_VARIABLES_OBSERVER,SERVICE_CONNECTION_ADMIN,SESSION_VARIABLES_ADMIN,SET_USER_ID,SHOW_ROUTINE,SYSTEM_USER,SYSTEM_VARIABLES_ADMIN,TABLE_ENCRYPTION_ADMIN,TELEMETRY_LOG_ADMIN,XA_RECOVER_ADMIN ON *.* TO `root`@`localhost` WITH GRANT OPTION
< row
: bytes
| GRANT PROXY ON ``@`` TO `root`@`localhost` WITH GRANT OPTION
> query
| SHOW GRANTS FOR 'sync''quote'@'%'
< result
< column "Grants for sync'quote@%" "VARCHAR" "string"
< row
: bytes
| GRANT USAGE ON *.* TO `sync'quote`@`%`
> query
| SHOW GRANTS FOR 'sync_reader'@'%'
< result
< column "Grants for sync_reader@%" "VARCHAR" "string"
< row
: bytes
| GRANT USAGE ON *.* TO `sync_reader`@`%`
< row
: bytes
| GRANT SELECT ON `sync_extra`.* TO `sync_reader`@`%`
> query
|
| 		SELECT
| 			SCHEMA_NAME,
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME
| 		FROM information_schema.SCHEMATA
| 		WHERE LOWER(SCHEMA_NAME) NOT IN ('LBACSYS', 'ORAAUDITOR', 'SYS', '__public', 'information_schema', 'mysql', 'oceanbase', 'performance_schema', 'sys')
| 		ORDER BY SCHEMA_NAME
< result
< column "SCHEMA_NAME" "VARCHAR" "string"
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR" "string"
< column "DEFAULT_COLLATION_NAME" "VARCHAR" "string"
< row
: bytes
| sync_extra
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| test
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
> query
| SHOW VARIABLES LIKE 'foreign_key_checks'
< result
< column "Variable_name" "VARCHAR" "string"
< column "Value" "VARCHAR"
< row
: bytes
| foreign_key_checks
: bytes
| ON
> exec
| SET SESSION sql_mode = @omni_saved_sql_mode
< ok 0 0

== TestSyncInstance/mysql84 mysql84#1
> exec
|
| 				CREATE DATABASE sync_extra CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci;
| 				CREATE USER 'sync_reader'@'%' IDENTIFIED BY 'reader-pass';
| 				GRANT SELECT ON sync_extra.* TO 'sync_reader'@'%';
| 				CREATE USER 'sync''quote'@'%' IDENTIFIED BY 'quote-pass';
| 			
< ok 0 0
> exec
| SET @omni_saved_sql_mode = @@SESSION.sql_mode, SESSION sql_mode = ''
< ok 0 0
> query
| SELECT VERSION()
< result
< column "VERSION()" "VARCHAR" "string"
< row
: bytes
| 8.4.13
> query
| SHOW VARIABLES LIKE 'lower_case_table_names'
< result
< column "Variable_name" "VARCHAR" "string"
< column "Value" "VARCHAR"
< row
: bytes
| lower_case_table_names
: bytes
| 0
> query
|
| 	SELECT
| 		user,
| 		host
| 	FROM mysql.user
| 	WHERE user <> ''
| 		AND user NOT LIKE 'mysql.%'
| 	ORDER BY user, host
| 	
< result
< column "user" "CHAR" "string"
< column "host" "CHAR" "string"
< row
: bytes
| omni_test
: bytes
| %
< row
: bytes
| root
: bytes
| %
< row
: bytes
| root
: bytes
| localhost
< row
: bytes
| sync'quote
: bytes
| %
< row
: bytes
| sync_reader
: bytes
| %
> query
| SHOW GRANTS FOR 'omni_test'@'%'
< result
< column "Grants for omni_test@%" "VARCHAR" "string"
< row
: bytes
| GRANT USAGE ON *.* TO `omni_test`@`%`
< row
: bytes
| GRANT ALL PRIVILEGES ON `omni\_t\_%`.* TO `omni_test`@`%`
> query
| SHOW GRANTS FOR 'root'@'%'
< result
< column "Grants for root@%" "VARCHAR" "string"
< row
: bytes
| GRANT SELECT, INSERT, UPDATE, DELETE, CREATE, DROP, RELOAD, SHUTDOWN, PROCESS, FILE, REFERENCES, INDEX, ALTER, SHOW DATABASES, SUPER, CREATE TEMPORARY TABLES, LOCK TABLES, EXECUTE, REPLICATION SLAVE, REPLICATION CLIENT, CREATE VIEW, SHOW VIEW, CREATE ROUTINE, ALTER ROUTINE, CREATE USER, EVENT, TRIGGER, CREATE TABLESPACE, CREATE ROLE, DROP ROLE ON *.* TO `root`@`%` WITH GRANT OPTION
< row
: bytes
| GRANT ALLOW_NONEXISTENT_DEFINER,APPLICATION_PASSWORD_ADMIN,AUDIT_ABORT_EXEMPT,AUDIT_ADMIN,AUTHENTICATION_POLICY_ADMIN,BACKUP_ADMIN,BINLOG_ADMIN,BINLOG_ENCRYPTION_ADMIN,CLONE_ADMIN,CONNECTION_ADMIN,ENCRYPTION_KEY_ADMIN,FIREWALL_EXEMPT,FLUSH_OPTIMIZER_COSTS,FLUSH_PRIVILEGES,FLUSH_STATUS,FLUSH_TABLES,FLUSH_USER_RESOURCES,GROUP_REPLICATION_ADMIN,GROUP_REPLICATION_STREAM,INNODB_REDO_LOG_ARCHIVE,INNODB_REDO_LOG_ENABLE,OPTIMIZE_LOCAL_TABLE,PASSWORDLESS_USER_ADMIN,PERSIST_RO_VARIABLES_ADMIN,REPLICATION_APPLIER,REPLICATION_SLAVE_ADMIN,RESOURCE_GROUP_ADMIN,RESOURCE_GROUP_USER,ROLE_ADMIN,SENSITIVE_VARIABLES_OBSERVER,SERVICE_CONNECTION_ADMIN,SESSION_VARIABLES_ADMIN,SET_ANY_DEFINER,SHOW_ROUTINE,SYSTEM_USER,SYSTEM_VARIABLES_ADMIN,TABLE_ENCRYPTION_ADMIN,TELEMETRY_LOG_ADMIN,TRANSACTION_GTID_TAG,XA_RECOVER_ADMIN ON *.* TO `root`@`%` WITH GRANT OPTION
> query
| SHOW GRANTS FOR 'root'@'localhost'
< result
< column "Grants for root@localhost" "VARCHAR" "string"
< row
: bytes
| GRANT SELECT, INSERT, UPDATE, DELETE, CREATE, DROP, RELOAD, SHUTDOWN, PROCESS, FILE, REFERENCES, INDEX, ALTER, SHOW DATABASES, SUPER, CREATE TEMPORARY TABLES, LOCK TABLES, EXECUTE, REPLICATION SLAVE, REPLICATION CLIENT, CREATE VIEW, SHOW VIEW, CREATE ROUTINE, ALTER ROUTINE, CREATE USER, EVENT, TRIGGER, CREATE TABLESPACE, CREATE ROLE, DROP ROLE ON *.* TO `root`@`localhost` WITH GRANT OPTION
< row
: bytes
| GRANT ALLOW_NONEXISTENT_DEFINER,APPLICATION_PASSWORD_ADMIN,AUDIT_ABORT_EXEMPT,AUDIT_ADMIN,AUTHENTICATION_POLICY_ADMIN,BACKUP_ADMIN,BINLOG_ADMIN,BINLOG_ENCRYPTION_ADMIN,CLONE_ADMIN,CONNECTION_ADMIN,ENCRYPTION_KEY_ADMIN,FIREWALL_EXEMPT,FLUSH_OPTIMIZER_COSTS,FLUSH_PRIVILEGES,FLUSH_STATUS,FLUSH_TABLES,FLUSH_USER_RESOURCES,GROUP_REPLICATION_ADMIN,GROUP_REPLICATION_STREAM,INNODB_REDO_LOG_ARCHIVE,INNODB_REDO_LOG_ENABLE,OPTIMIZE_LOCAL_TABLE,PASSWORDLESS_USER_ADMIN,PERSIST_RO_VARIABLES_ADMIN,REPLICATION_APPLIER,REPLICATION_SLAVE_ADMIN,RESOURCE_GROUP_ADMIN,RESOURCE_GROUP_USER,ROLE_ADMIN,SENSITIVE_VARIABLES_OBSERVER,SERVICE_CONNECTION_ADMIN,SESSION_VARIABLES_ADMIN,SET_ANY_DEFINER,SHOW_ROUTINE,SYSTEM_USER,SYSTEM_VARIABLES_ADMIN,TABLE_ENCRYPTION_ADMIN,TELEMETRY_LOG_ADMIN,TRANSACTION_GTID_TAG,XA_RECOVER_ADMIN ON *.* TO `root`@`localhost` WITH GRANT OPTION
< row
: bytes
| GRANT PROXY ON ``@`` TO `root`@`localhost` WITH GRANT OPTION
> query
| SHOW GRANTS FOR 'sync''quote'@'%'
< result
< column "Grants for sync'quote@%" "VARCHAR" "string"
< row
: bytes
| GRANT USAGE ON *.* TO `sync'quote`@`%`
> query
| SHOW GRANTS FOR 'sync_reader'@'%'
< result
< column "Grants for sync_reader@%" "VARCHAR" "string"
< row
: bytes
| GRANT USAGE ON *.* TO `sync_reader`@`%`
< row
: bytes
| GRANT SELECT ON `sync_extra`.* TO `sync_reader`@`%`
> query
|
| 		SELECT
| 			SCHEMA_NAME,
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME
| 		FROM information_schema.SCHEMATA
| 		WHERE LOWER(SCHEMA_NAME) NOT IN ('LBACSYS', 'ORAAUDITOR', 'SYS', '__public', 'information_schema', 'mysql', 'oceanbase', 'performance_schema', 'sys')
| 		ORDER BY SCHEMA_NAME
< result
< column "SCHEMA_NAME" "VARCHAR" "string"
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR" "string"
< column "DEFAULT_COLLATION_NAME" "VARCHAR" "string"
< row
: bytes
| sync_extra
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| test
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
> query
| SHOW VARIABLES LIKE 'foreign_key_checks'
< result
< column "Variable_name" "VARCHAR" "string"
< column "Value" "VARCHAR"
< row
: bytes
| foreign_key_checks
: bytes
| ON
> exec
| SET SESSION sql_mode = @omni_saved_sql_mode
< ok 0 0
