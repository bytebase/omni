-- pin: default mariadb:11.8.8 sha256:24e76fcec8c003a0362d0dd53f4806e7e79458d7fdeaf47437760e19496f5a9c mariadb-11.8.8

== TestBinlogAccessOnServer default#1
> query
| SELECT @@log_bin
< result
< column "@@log_bin" "BIGINT"
< row
: int64 0
> query
| SHOW GRANTS
< result
< column "Grants for root@%" "VARCHAR" "string"
< row
: bytes
| GRANT ALL PRIVILEGES ON *.* TO `root`@`%` IDENTIFIED BY PASSWORD '*94BDCEBE19083CE2A1F959FD02F964C7AF4CFC29' WITH GRANT OPTION
< row
: bytes
| GRANT PROXY ON ''@'%' TO 'root'@'%' WITH GRANT OPTION
