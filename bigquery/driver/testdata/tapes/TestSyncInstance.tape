-- pin: driver gcp:bigquery:bytebase-dev:US sha256:3ea9c495aa2250102c3988c650e28647da2db030a313b195a8b3ff1d937723c6 2026-12-17

== TestSyncInstance driver#1
> raw
| {"op":"ping"}
< raw
| {}
> raw
| {"op":"listDatasets"}
< raw
| {"datasets":["ds1","ds2","dwh","hello","omni_record","verizon_demo","zp"]}
