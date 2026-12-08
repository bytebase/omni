-- pin: parser postgres:18.7-alpine sha256:75dcac3dfb1cd01ca3536910bbc84128759362f8b118bf8c55b38a94f68f3b73 REL_18_7

== TestParamNumberMatchesPG parser#1
> exec
| SELECT 1/0;
| SELECT $2147483647
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| SELECT $00000000002147483647
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| SELECT $0
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| PREPARE p(int) AS SELECT $2147483647
< error
| 22012 division by zero
> exec
| SELECT 1/0;
| SELECT $2147483648
< error
| 42601 parameter number too large at or near "$2147483648"
| position: 20
> exec
| SELECT 1/0;
| SELECT $00000000002147483648
< error
| 42601 parameter number too large at or near "$00000000002147483648"
| position: 20
> exec
| SELECT 1/0;
| SELECT $4294967297
< error
| 42601 parameter number too large at or near "$4294967297"
| position: 20
> exec
| SELECT 1/0;
| SELECT $99999999999999999999999
< error
| 42601 parameter number too large at or near "$99999999999999999999999"
| position: 20
> exec
| SELECT 1/0;
| SELECT 1 + $2147483648
< error
| 42601 parameter number too large at or near "$2147483648"
| position: 24
> exec
| SELECT 1/0;
| SELECT $2147483648::int
< error
| 42601 parameter number too large at or near "$2147483648"
| position: 20
> exec
| SELECT 1/0;
| SELECT $2147483648.5
< error
| 42601 parameter number too large at or near "$2147483648"
| position: 20
> exec
| SELECT 1/0;
| SELECT $2147483648 /* c */
< error
| 42601 parameter number too large at or near "$2147483648"
| position: 20
> exec
| SELECT 1/0;
| PREPARE p AS SELECT $2147483648
< error
| 42601 parameter number too large at or near "$2147483648"
| position: 33
> exec
| SELECT 1/0;
| SELECT $2147483648abc
< error
| 42601 trailing junk after parameter at or near "$2147483648abc"
| position: 20
> exec
| SELECT 1/0;
| SELECT $2147483648_
< error
| 42601 trailing junk after parameter at or near "$2147483648_"
| position: 20
> exec
| SELECT 1/0;
| SELECT $1abc
< error
| 42601 trailing junk after parameter at or near "$1abc"
| position: 20
> exec
| SELECT 1/0;
| SELECT $1.5
< error
| 42601 syntax error at or near ".5"
| position: 22
