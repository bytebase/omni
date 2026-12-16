-- pin: default mcr.microsoft.com/mssql/server:2022-CU27-GDR1-ubuntu-22.04 sha256:cf8f0ab2ebe61feec2eed2629061a07d247f791c2a8ddda74a4ac9f06a291718 16.0.4305.5

== TestQueryBatchDBCCMaskingMismatch default#1
> query
| DBCC USEROPTIONS;
|
| SELECT 1 AS x;
|
< result
< column "Set Option" "NVARCHAR"
< column "Value" "NVARCHAR"
< row
: string
| textsize
: string
| -1
< row
: string
| language
: string
| us_english
< row
: string
| dateformat
: string
| mdy
< row
: string
| datefirst
: string
| 7
< row
: string
| lock_timeout
: string
| -1
< row
: string
| quoted_identifier
: string
| SET
< row
: string
| ansi_null_dflt_on
: string
| SET
< row
: string
| ansi_warnings
: string
| SET
< row
: string
| ansi_padding
: string
| SET
< row
: string
| ansi_nulls
: string
| SET
< row
: string
| concat_null_yields_null
: string
| SET
< row
: string
| isolation level
: string
| read committed
< result
< column "x" "INT"
< row
: int64 1
> query ^
< result
< column "Set Option" "NVARCHAR"
< column "Value" "NVARCHAR"
< row
: string
| textsize
: string
| -1
< row
: string
| language
: string
| us_english
< row
: string
| dateformat
: string
| mdy
< row
: string
| datefirst
: string
| 7
< row
: string
| lock_timeout
: string
| -1
< row
: string
| quoted_identifier
: string
| SET
< row
: string
| ansi_null_dflt_on
: string
| SET
< row
: string
| ansi_warnings
: string
| SET
< row
: string
| ansi_padding
: string
| SET
< row
: string
| ansi_nulls
: string
| SET
< row
: string
| concat_null_yields_null
: string
| SET
< row
: string
| isolation level
: string
| read committed
< result
< column "x" "INT"
< row
: int64 1
