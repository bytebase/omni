-- pin: default mongo:8.0.38 sha256:d97fea17ccb8d004cd137be8dab54d70d0df11be69c9f422aefe4484c8414ab7 r8.0.38

== TestStreamErrors/mongo8 default#1
> raw
| {"database":"admin","command":{"hello":{"$numberInt":"1"}}}
< raw
| {"isWritablePrimary":true,"maxBsonObjectSize":{"$numberInt":"16777216"},"maxMessageSizeBytes":{"$numberInt":"48000000"},"maxWriteBatchSize":{"$numberInt":"100000"},"minWireVersion":{"$numberInt":"0"},"maxWireVersion":{"$numberInt":"25"},"readOnly":false,"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_stream_errors","command":{"find":"c","filter":{"$nope":{"$numberInt":"1"}}}}
< raw
| {"ok":{"$numberDouble":"0.0"},"errmsg":"unknown top level operator: $nope. If you have a field name that starts with a '$' symbol, consider using $getField or $setField.","code":{"$numberInt":"2"},"codeName":"BadValue"}
> raw
| {"database":"testdb_stream_errors","command":{"find":"c","filter":{"$nope":{"$numberInt":"1"}}}}
< raw
| {"ok":{"$numberDouble":"0.0"},"errmsg":"unknown top level operator: $nope. If you have a field name that starts with a '$' symbol, consider using $getField or $setField.","code":{"$numberInt":"2"},"codeName":"BadValue"}
> raw
| {"database":"testdb_stream_errors","command":{"aggregate":"c","pipeline":[{"$nope":{"$numberInt":"1"}}],"cursor":{}}}
< raw
| {"ok":{"$numberDouble":"0.0"},"errmsg":"Unrecognized pipeline stage name: '$nope'","code":{"$numberInt":"40324"},"codeName":"Location40324"}
> raw
| {"database":"testdb_stream_errors","command":{"aggregate":"c","pipeline":[{"$nope":{"$numberInt":"1"}}],"cursor":{}}}
< raw
| {"ok":{"$numberDouble":"0.0"},"errmsg":"Unrecognized pipeline stage name: '$nope'","code":{"$numberInt":"40324"},"codeName":"Location40324"}
