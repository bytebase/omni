-- pin: default mcr.microsoft.com/mssql/server:2022-CU27-GDR1-ubuntu-22.04 sha256:cf8f0ab2ebe61feec2eed2629061a07d247f791c2a8ddda74a4ac9f06a291718 16.0.4305.5

== TestBackupCommentOnEngine default#1
> exec
| CREATE TABLE dbo."a'b""c]d" (id INT)
< ok 0 -
> exec
| USE master
< ok 0 -
> exec
| EXEC "omni_TestBackupCommentOnEngine".sys.sp_addextendedproperty 'MS_Description', N'task 1, source table (a''b"c]d, a''b"c]d, a''b"c]d)', 'SCHEMA', 'dbo', 'TABLE', N'a''b"c]d'
< ok 2 -
> exec
| USE "omni_TestBackupCommentOnEngine"
< ok 0 -
> query
| SELECT CAST(value AS nvarchar(max)) FROM sys.extended_properties WHERE major_id = OBJECT_ID(@p1) AND minor_id = 0 AND name = 'MS_Description'
: string
| dbo."a'b""c]d"
< result
< column "" "NVARCHAR"
< row
: string
| task 1, source table (a'b"c]d, a'b"c]d, a'b"c]d)
