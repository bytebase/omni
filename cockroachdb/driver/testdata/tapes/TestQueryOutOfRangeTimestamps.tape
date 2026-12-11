-- pin: default cockroachdb/cockroach:v25.2.3 sha256:4a412731d1cfc5d6dea7431b7ce383b502966c9d589163d63db9e1ff7b51495a v25.2.3

== TestQueryOutOfRangeTimestamps default#1
> exec
| SET TIME ZONE 'Asia/Kolkata';
< ok 0 -
> query
| SHOW timezone
< result
< column "timezone" "TEXT"
< row
: string
| Asia/Kolkata
> query
| SELECT
| 		'0100-01-01 BC'::TIMESTAMP, '0100-01-01 BC'::TIMESTAMP::STRING,
| 		'10000-01-01 00:00:00'::TIMESTAMP, '10000-01-01 00:00:00'::TIMESTAMP::STRING,
| 		'0001-06-15 10:00:00.5+00 BC'::TIMESTAMPTZ, '0001-06-15 10:00:00.5+00 BC'::TIMESTAMPTZ::STRING,
| 		'0001-01-01 00:00:00+14'::TIMESTAMPTZ, '0001-01-01 00:00:00+14'::TIMESTAMPTZ::STRING,
| 		'0001-01-01 00:00:00+00'::TIMESTAMPTZ;
< result
< column "timestamp" "TIMESTAMP"
< column "text" "TEXT"
< column "timestamp" "TIMESTAMP"
< column "text" "TEXT"
< column "timestamptz" "TIMESTAMPTZ"
< column "text" "TEXT"
< column "timestamptz" "TIMESTAMPTZ"
< column "text" "TEXT"
< column "timestamptz" "TIMESTAMPTZ"
< row
: time -0099-01-01T00:00:00Z
: string
| 0100-01-01 00:00:00 BC
: time 10000-01-01T00:00:00Z
: string
| 10000-01-01 00:00:00
: time 0000-06-15T10:00:00.5Z
: string
| 0001-06-15 15:53:28.5+05:53:28 BC
: time 0000-12-31T10:00:00Z
: string
| 0001-12-31 15:53:28+05:53:28 BC
: time 0001-01-01T00:00:00Z
