-- pin: driver aws:redshift:1.0.635772 sha256:d52b22abd5f58830a760f22ee7720abe0274e99ad3797535a919aa4e75e1d9bc 2026-12-17

== TestExecuteCreateDatabase driver#1
> query
| SELECT consumer_database FROM SVV_DATASHARES WHERE share_type = 'INBOUND' ORDER BY consumer_database;
< result
< column "consumer_database" "VARCHAR" "string"
> query
|
| 		SELECT datname,
| 		pg_encoding_to_char(encoding)
| 		FROM pg_database
| 		ORDER BY datname;
| 	
< result
< column "datname" "NAME" "string"
< column "pg_encoding_to_char" "NAME" "string"
< row
: string
| awsdatacatalog
: string
| UNICODE
< row
: string
| dev
: string
| UNICODE
< row
: string
| padb_harvest
: string
| UNICODE
< row
: string
| sys:internal
: string
| UNICODE
< row
: string
| template0
: string
| UNICODE
< row
: string
| template1
: string
| UNICODE
> query
| SELECT consumer_database FROM SVV_DATASHARES WHERE share_type = 'INBOUND' ORDER BY consumer_database;
< result
< column "consumer_database" "VARCHAR" "string"
> query
|
| 		SELECT datname,
| 		pg_encoding_to_char(encoding)
| 		FROM pg_database
| 		ORDER BY datname;
| 	
< result
< column "datname" "NAME" "string"
< column "pg_encoding_to_char" "NAME" "string"
< row
: string
| awsdatacatalog
: string
| UNICODE
< row
: string
| dev
: string
| UNICODE
< row
: string
| padb_harvest
: string
| UNICODE
< row
: string
| sys:internal
: string
| UNICODE
< row
: string
| template0
: string
| UNICODE
< row
: string
| template1
: string
| UNICODE
> exec
| CREATE DATABASE omni_create_probe
< ok 0 -
> query
| SELECT consumer_database FROM SVV_DATASHARES WHERE share_type = 'INBOUND' ORDER BY consumer_database;
< result
< column "consumer_database" "VARCHAR" "string"
> query
|
| 		SELECT datname,
| 		pg_encoding_to_char(encoding)
| 		FROM pg_database
| 		ORDER BY datname;
| 	
< result
< column "datname" "NAME" "string"
< column "pg_encoding_to_char" "NAME" "string"
< row
: string
| awsdatacatalog
: string
| UNICODE
< row
: string
| dev
: string
| UNICODE
< row
: string
| omni_create_probe
: string
| UNICODE
< row
: string
| padb_harvest
: string
| UNICODE
< row
: string
| sys:internal
: string
| UNICODE
< row
: string
| template0
: string
| UNICODE
< row
: string
| template1
: string
| UNICODE
> query
| SELECT consumer_database FROM SVV_DATASHARES WHERE share_type = 'INBOUND' ORDER BY consumer_database;
< result
< column "consumer_database" "VARCHAR" "string"
> query
|
| 		SELECT datname,
| 		pg_encoding_to_char(encoding)
| 		FROM pg_database
| 		ORDER BY datname;
| 	
< result
< column "datname" "NAME" "string"
< column "pg_encoding_to_char" "NAME" "string"
< row
: string
| awsdatacatalog
: string
| UNICODE
< row
: string
| dev
: string
| UNICODE
< row
: string
| omni_create_probe
: string
| UNICODE
< row
: string
| padb_harvest
: string
| UNICODE
< row
: string
| sys:internal
: string
| UNICODE
< row
: string
| template0
: string
| UNICODE
< row
: string
| template1
: string
| UNICODE
> query
| SELECT consumer_database FROM SVV_DATASHARES WHERE share_type = 'INBOUND' ORDER BY consumer_database;
< result
< column "consumer_database" "VARCHAR" "string"
> query
|
| 		SELECT datname,
| 		pg_encoding_to_char(encoding)
| 		FROM pg_database
| 		ORDER BY datname;
| 	
< result
< column "datname" "NAME" "string"
< column "pg_encoding_to_char" "NAME" "string"
< row
: string
| awsdatacatalog
: string
| UNICODE
< row
: string
| dev
: string
| UNICODE
< row
: string
| omni_create_probe
: string
| UNICODE
< row
: string
| padb_harvest
: string
| UNICODE
< row
: string
| sys:internal
: string
| UNICODE
< row
: string
| template0
: string
| UNICODE
< row
: string
| template1
: string
| UNICODE
> query
| SELECT consumer_database FROM SVV_DATASHARES WHERE share_type = 'INBOUND' ORDER BY consumer_database;
< result
< column "consumer_database" "VARCHAR" "string"
> query
|
| 		SELECT datname,
| 		pg_encoding_to_char(encoding)
| 		FROM pg_database
| 		ORDER BY datname;
| 	
< result
< column "datname" "NAME" "string"
< column "pg_encoding_to_char" "NAME" "string"
< row
: string
| awsdatacatalog
: string
| UNICODE
< row
: string
| dev
: string
| UNICODE
< row
: string
| omni_create_probe
: string
| UNICODE
< row
: string
| padb_harvest
: string
| UNICODE
< row
: string
| sys:internal
: string
| UNICODE
< row
: string
| template0
: string
| UNICODE
< row
: string
| template1
: string
| UNICODE
> exec
| DROP DATABASE omni_create_probe
< ok 0 -
