-- pin: driver snowflake:10.44.101 sha256:cf1763077b9417053bf6b822532d55eaff4ff21199cb3d89c5801ed0883ece12 2026-12-17

== TestQueryValueKinds driver#1
> exec
| USE SCHEMA PUBLIC
< ok - -
> query
| SELECT 1::NUMBER(38,0) AS C
< result
< column "C" "FIXED" "string" precision 38 scale 0
< row
: string
| 1
> exec
| USE SCHEMA PUBLIC
< ok - -
> query
| SELECT 12345678901234567890123456789012345678::NUMBER(38,0) AS C
< result
< column "C" "FIXED" "string" precision 38 scale 0
< row
: string
| 12345678901234567890123456789012345678
> exec
| USE SCHEMA PUBLIC
< ok - -
> query
| SELECT 12.50::NUMBER(12,2) AS C
< result
< column "C" "FIXED" "float64" precision 12 scale 2
< row
: string
| 12.50
> exec
| USE SCHEMA PUBLIC
< ok - -
> query
| SELECT 1.5::FLOAT AS C
< result
< column "C" "REAL" "float64"
< row
: float64 1.5
> exec
| USE SCHEMA PUBLIC
< ok - -
> query
| SELECT '1.5e300'::DECFLOAT AS C
< result
< column "C" "DECFLOAT" "string"
< row
: string
| 1.5e300
> exec
| USE SCHEMA PUBLIC
< ok - -
> query
| SELECT TRUE AS C
< result
< column "C" "BOOLEAN" "bool"
< row
: bool true
> exec
| USE SCHEMA PUBLIC
< ok - -
> query
| SELECT 'x' AS C
< result
< column "C" "TEXT" "string"
< row
: string
| x
> exec
| USE SCHEMA PUBLIC
< ok - -
> query
| SELECT '' AS C
< result
< column "C" "TEXT" "string"
< row
: string
|
> exec
| USE SCHEMA PUBLIC
< ok - -
> query
| SELECT NULL AS C
< result
< column "C" "TEXT" "string"
< row
: null
> exec
| USE SCHEMA PUBLIC
< ok - -
> query
| SELECT TO_BINARY('00FF', 'HEX') AS C
< result
< column "C" "BINARY" "[]uint8"
< row
: bytes
|q "\x00\xff"
> exec
| USE SCHEMA PUBLIC
< ok - -
> query
| SELECT '2026-01-02'::DATE AS C
< result
< column "C" "DATE" "time.Time"
< row
: time 2026-01-02T00:00:00Z
> exec
| USE SCHEMA PUBLIC
< ok - -
> query
| SELECT '03:04:05.123'::TIME(3) AS C
< result
< column "C" "TIME" "time.Time" precision 3 scale 0
< row
: time 0001-01-01T03:04:05.123Z
> exec
| USE SCHEMA PUBLIC
< ok - -
> query
| SELECT '2026-01-02 03:04:05.123'::TIMESTAMP_NTZ(3) AS C
< result
< column "C" "TIMESTAMP_NTZ" "time.Time"
< row
: time 2026-01-02T03:04:05.123Z
> exec
| USE SCHEMA PUBLIC
< ok - -
> query
| SELECT '2026-01-02 05:04:05.123 +0200'::TIMESTAMP_TZ(3) AS C
< result
< column "C" "TIMESTAMP_TZ" "time.Time"
< row
: time 2026-01-02T05:04:05.123+02:00
> exec
| USE SCHEMA PUBLIC
< ok - -
> query
| SELECT '2026-01-02 03:04:05.123 +0000'::TIMESTAMP_LTZ(3) AS C
< result
< column "C" "TIMESTAMP_LTZ" "time.Time"
< row
: time 2026-01-01T19:04:05.123-08:00
> exec
| USE SCHEMA PUBLIC
< ok - -
> query
| SELECT PARSE_JSON('{"a":1}') AS C
< result
< column "C" "VARIANT" "string"
< row
: string
| {
|   "a": 1
| }
> exec
| USE SCHEMA PUBLIC
< ok - -
> query
| SELECT ARRAY_CONSTRUCT(1) AS C
< result
< column "C" "ARRAY" "string"
< row
: string
| [
|   1
| ]
> exec
| USE SCHEMA PUBLIC
< ok - -
> query
| SELECT OBJECT_CONSTRUCT('k', 1) AS C
< result
< column "C" "OBJECT" "string"
< row
: string
| {
|   "k": 1
| }
