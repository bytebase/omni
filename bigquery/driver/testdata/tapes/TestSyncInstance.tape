-- pin: driver gcp:bigquery:bytebase-dev:US sha256:573e61919d8255e56865736b9652b04d9a222fd996b9226aa7cd9349f31b1bfc 2027-01-01

== TestSyncInstance driver#1
> raw
| {"op":"ping"}
< raw
| {}
> raw
| {"op":"listDatasets"}
< raw
| {"datasets":["ds1","ds2","dwh","hello","omni_record","verizon_demo","zp"]}
