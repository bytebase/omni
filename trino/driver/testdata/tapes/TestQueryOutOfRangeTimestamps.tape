-- pin: default trinodb/trino:482 sha256:90b35b7c603eaa1f889bf03981a62b75f998ee6c0f851d9f4e341b49a57022b6 482

== TestQueryOutOfRangeTimestamps default#1
> query
| SELECT
| 		TIMESTAMP '0000-01-01 00:00:00', CAST(TIMESTAMP '0000-01-01 00:00:00' AS varchar),
| 		TIMESTAMP '0000-06-15 10:00:00.120 UTC', CAST(TIMESTAMP '0000-06-15 10:00:00.120 UTC' AS varchar),
| 		TIMESTAMP '0001-01-01 00:00:00 +14:00', CAST(TIMESTAMP '0001-01-01 00:00:00 +14:00' AS varchar),
| 		TIMESTAMP '-0001-01-01 10:00:00', CAST(TIMESTAMP '-0001-01-01 10:00:00' AS varchar),
| 		TIMESTAMP '12345-01-01 10:00:00.5', CAST(TIMESTAMP '12345-01-01 10:00:00.5' AS varchar),
| 		TIMESTAMP '-0001-06-15 10:00:00 UTC', CAST(TIMESTAMP '-0001-06-15 10:00:00 UTC' AS varchar),
| 		TIMESTAMP '12345-06-15 10:00:00 -02:30', CAST(TIMESTAMP '12345-06-15 10:00:00 -02:30' AS varchar),
| 		TIMESTAMP '0001-01-01 14:00:00 +14:00'
< result
< column "_col0" "TIMESTAMP" precision 0 scale 0
< column "_col1" "VARCHAR"
< column "_col2" "TIMESTAMP WITH TIME ZONE" precision 3 scale 0
< column "_col3" "VARCHAR"
< column "_col4" "TIMESTAMP WITH TIME ZONE" precision 0 scale 0
< column "_col5" "VARCHAR"
< column "_col6" "TIMESTAMP" precision 0 scale 0
< column "_col7" "VARCHAR"
< column "_col8" "TIMESTAMP" precision 1 scale 0
< column "_col9" "VARCHAR"
< column "_col10" "TIMESTAMP WITH TIME ZONE" precision 0 scale 0
< column "_col11" "VARCHAR"
< column "_col12" "TIMESTAMP WITH TIME ZONE" precision 0 scale 0
< column "_col13" "VARCHAR"
< column "_col14" "TIMESTAMP WITH TIME ZONE" precision 0 scale 0
< row
: time 0000-01-01T00:00:00Z
: string
| 0000-01-01 00:00:00
: time 0000-06-15T10:00:00.12Z
: string
| 0000-06-15 10:00:00.120 UTC
: time 0001-01-01T00:00:00+14:00
: string
| 0001-01-01 00:00:00 +14:00
: time -0001-01-01T10:00:00Z
: string
| -0001-01-01 10:00:00
: time 12345-01-01T10:00:00.5Z
: string
| +12345-01-01 10:00:00.5
: time -0001-06-15T10:00:00Z
: string
| -0001-06-15 10:00:00 UTC
: time 12345-06-15T10:00:00-02:30
: string
| +12345-06-15 10:00:00 -02:30
: time 0001-01-01T14:00:00+14:00
