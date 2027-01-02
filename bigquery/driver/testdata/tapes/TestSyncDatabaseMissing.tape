-- pin: driver gcp:bigquery:bytebase-dev:US sha256:573e61919d8255e56865736b9652b04d9a222fd996b9226aa7cd9349f31b1bfc 2027-01-01

== TestSyncDatabaseMissing driver#1
> raw
| {"op":"datasetMetadata","dataset":"omni_driver_missing_dataset"}
< raw
| {"error":{"kind":"googleapi","code":404,"message":"Not found: Dataset bytebase-dev:omni_driver_missing_dataset","errors":[{"reason":"notFound","message":"Not found: Dataset bytebase-dev:omni_driver_missing_dataset"}]}}
