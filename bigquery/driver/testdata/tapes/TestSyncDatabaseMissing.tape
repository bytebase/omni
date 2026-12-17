-- pin: driver gcp:bigquery:bytebase-dev:US sha256:3ea9c495aa2250102c3988c650e28647da2db030a313b195a8b3ff1d937723c6 2026-12-17

== TestSyncDatabaseMissing driver#1
> raw
| {"op":"datasetMetadata","dataset":"omni_driver_missing_dataset"}
< raw
| {"error":{"kind":"googleapi","code":404,"message":"Not found: Dataset bytebase-dev:omni_driver_missing_dataset","errors":[{"reason":"notFound","message":"Not found: Dataset bytebase-dev:omni_driver_missing_dataset"}]}}
