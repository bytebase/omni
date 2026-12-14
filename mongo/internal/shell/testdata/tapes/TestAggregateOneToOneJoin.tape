-- pin: default mongo:8.0.38 sha256:d97fea17ccb8d004cd137be8dab54d70d0df11be69c9f422aefe4484c8414ab7 r8.0.38
-- pin: documentdb ghcr.io/documentdb/documentdb/documentdb-local:pg17-1.2.0 sha256:1d40546ccf53a0229f98a0848b7c3d6d74dc35a9fa535a1d1c8f70e3bed10d23 v1.2.0
-- pin: mongodb44 mongo:4.4.30 sha256:4be76f674fc4b27859816811b8baa3c51830eb1dbf4ca81a51e26b79edd662ef r4.4.30

== TestAggregateOneToOneJoin/documentdb documentdb#1
> raw
| {"database":"admin","command":{"hello":{"$numberInt":"1"}}}
< raw
| {"isWritablePrimary":true,"maxBsonObjectSize":{"$numberInt":"16777216"},"maxMessageSizeBytes":{"$numberInt":"48000000"},"maxWriteBatchSize":{"$numberInt":"25000"},"minWireVersion":{"$numberInt":"0"},"maxWireVersion":{"$numberInt":"21"},"readOnly":false,"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_agg_join_1to1_documentdb","command":{"insert":"products","ordered":true,"documents":[{"_id":{"$oid":"000000000000000000000001"},"category":"ELECTRONICS","description":"Good value laptop for students","id":"a1b2c3d4","name":"Asus Laptop"},{"_id":{"$oid":"000000000000000000000002"},"category":"BOOKS","description":"Classic post-apocalyptic novel","id":"z9y8x7w6","name":"The Day Of The Triffids"},{"_id":{"$oid":"000000000000000000000003"},"category":"KITCHENWARE","description":"Luxury mixer turning good cakes into great","id":"ff11gg22hh33","name":"Morphy Richards Food Mixer"},{"_id":{"$oid":"000000000000000000000004"},"category":"GARDEN","description":"Hose + nozzles + winder for tidy storage","id":"pqr678st","name":"Karcher Hose Set"}]}}
< raw
| {"n":{"$numberInt":"4"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_agg_join_1to1_documentdb","command":{"insert":"orders","ordered":true,"documents":[{"_id":{"$oid":"000000000000000000000005"},"customer_id":"elise_smith@myemail.com","orderdate":{"$date":{"$numberLong":"1590827752000"}},"product_id":"a1b2c3d4","value":{"$numberDouble":"431.43"}},{"_id":{"$oid":"000000000000000000000006"},"customer_id":"tj@wheresmyemail.com","orderdate":{"$date":{"$numberLong":"1559070812000"}},"product_id":"z9y8x7w6","value":{"$numberDouble":"5.01"}},{"_id":{"$oid":"000000000000000000000007"},"customer_id":"oranieri@warmmail.com","orderdate":{"$date":{"$numberLong":"1577867137000"}},"product_id":"ff11gg22hh33","value":{"$numberDouble":"63.13"}},{"_id":{"$oid":"000000000000000000000008"},"customer_id":"jjones@tepidmail.com","orderdate":{"$date":{"$numberLong":"1608972946000"}},"product_id":"a1b2c3d4","value":{"$numberDouble":"429.65"}}]}}
< raw
| {"n":{"$numberInt":"4"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_agg_join_1to1_documentdb","command":{"aggregate":"orders","pipeline":[{"$match":{"orderdate":{"$gte":{"$date":{"$numberLong":"1577836800000"}},"$lt":{"$date":{"$numberLong":"1609459200000"}}}}},{"$lookup":{"from":"products","localField":"product_id","foreignField":"id","as":"product_mapping"}},{"$set":{"product_mapping":{"$first":"$product_mapping"}}},{"$set":{"product_name":"$product_mapping.name","product_category":"$product_mapping.category"}},{"$unset":["_id","product_id","product_mapping"]}],"cursor":{}}}
< raw
| {"cursor":{"id":{"$numberLong":"0"},"ns":"testdb_agg_join_1to1_documentdb.orders","firstBatch":[{"customer_id":"elise_smith@myemail.com","orderdate":{"$date":{"$numberLong":"1590827752000"}},"value":{"$numberDouble":"431.43"},"product_name":"Asus Laptop","product_category":"ELECTRONICS"},{"customer_id":"oranieri@warmmail.com","orderdate":{"$date":{"$numberLong":"1577867137000"}},"value":{"$numberDouble":"63.13"},"product_name":"Morphy Richards Food Mixer","product_category":"KITCHENWARE"},{"customer_id":"jjones@tepidmail.com","orderdate":{"$date":{"$numberLong":"1608972946000"}},"value":{"$numberDouble":"429.65"},"product_name":"Asus Laptop","product_category":"ELECTRONICS"}]},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_agg_join_1to1_documentdb","command":{"dropDatabase":{"$numberInt":"1"}}}
< raw
| {"ok":{"$numberDouble":"1.0"},"dropped":"testdb_agg_join_1to1_documentdb"}

== TestAggregateOneToOneJoin/mongo4 mongodb44#1
> raw
| {"database":"admin","command":{"hello":{"$numberInt":"1"}}}
< raw
| {"isWritablePrimary":true,"maxBsonObjectSize":{"$numberInt":"16777216"},"maxMessageSizeBytes":{"$numberInt":"48000000"},"maxWriteBatchSize":{"$numberInt":"100000"},"minWireVersion":{"$numberInt":"0"},"maxWireVersion":{"$numberInt":"9"},"readOnly":false,"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_agg_join_1to1_mongo4","command":{"insert":"products","ordered":true,"documents":[{"_id":{"$oid":"000000000000000000000001"},"category":"ELECTRONICS","description":"Good value laptop for students","id":"a1b2c3d4","name":"Asus Laptop"},{"_id":{"$oid":"000000000000000000000002"},"category":"BOOKS","description":"Classic post-apocalyptic novel","id":"z9y8x7w6","name":"The Day Of The Triffids"},{"_id":{"$oid":"000000000000000000000003"},"category":"KITCHENWARE","description":"Luxury mixer turning good cakes into great","id":"ff11gg22hh33","name":"Morphy Richards Food Mixer"},{"_id":{"$oid":"000000000000000000000004"},"category":"GARDEN","description":"Hose + nozzles + winder for tidy storage","id":"pqr678st","name":"Karcher Hose Set"}]}}
< raw
| {"n":{"$numberInt":"4"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_agg_join_1to1_mongo4","command":{"insert":"orders","ordered":true,"documents":[{"_id":{"$oid":"000000000000000000000005"},"customer_id":"elise_smith@myemail.com","orderdate":{"$date":{"$numberLong":"1590827752000"}},"product_id":"a1b2c3d4","value":{"$numberDouble":"431.43"}},{"_id":{"$oid":"000000000000000000000006"},"customer_id":"tj@wheresmyemail.com","orderdate":{"$date":{"$numberLong":"1559070812000"}},"product_id":"z9y8x7w6","value":{"$numberDouble":"5.01"}},{"_id":{"$oid":"000000000000000000000007"},"customer_id":"oranieri@warmmail.com","orderdate":{"$date":{"$numberLong":"1577867137000"}},"product_id":"ff11gg22hh33","value":{"$numberDouble":"63.13"}},{"_id":{"$oid":"000000000000000000000008"},"customer_id":"jjones@tepidmail.com","orderdate":{"$date":{"$numberLong":"1608972946000"}},"product_id":"a1b2c3d4","value":{"$numberDouble":"429.65"}}]}}
< raw
| {"n":{"$numberInt":"4"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_agg_join_1to1_mongo4","command":{"aggregate":"orders","pipeline":[{"$match":{"orderdate":{"$gte":{"$date":{"$numberLong":"1577836800000"}},"$lt":{"$date":{"$numberLong":"1609459200000"}}}}},{"$lookup":{"from":"products","localField":"product_id","foreignField":"id","as":"product_mapping"}},{"$set":{"product_mapping":{"$first":"$product_mapping"}}},{"$set":{"product_name":"$product_mapping.name","product_category":"$product_mapping.category"}},{"$unset":["_id","product_id","product_mapping"]}],"cursor":{}}}
< raw
| {"cursor":{"firstBatch":[{"customer_id":"elise_smith@myemail.com","orderdate":{"$date":{"$numberLong":"1590827752000"}},"value":{"$numberDouble":"431.43"},"product_name":"Asus Laptop","product_category":"ELECTRONICS"},{"customer_id":"oranieri@warmmail.com","orderdate":{"$date":{"$numberLong":"1577867137000"}},"value":{"$numberDouble":"63.13"},"product_name":"Morphy Richards Food Mixer","product_category":"KITCHENWARE"},{"customer_id":"jjones@tepidmail.com","orderdate":{"$date":{"$numberLong":"1608972946000"}},"value":{"$numberDouble":"429.65"},"product_name":"Asus Laptop","product_category":"ELECTRONICS"}],"id":{"$numberLong":"0"},"ns":"testdb_agg_join_1to1_mongo4.orders"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_agg_join_1to1_mongo4","command":{"dropDatabase":{"$numberInt":"1"}}}
< raw
| {"dropped":"testdb_agg_join_1to1_mongo4","ok":{"$numberDouble":"1.0"}}

== TestAggregateOneToOneJoin/mongo8 default#1
> raw
| {"database":"admin","command":{"hello":{"$numberInt":"1"}}}
< raw
| {"isWritablePrimary":true,"maxBsonObjectSize":{"$numberInt":"16777216"},"maxMessageSizeBytes":{"$numberInt":"48000000"},"maxWriteBatchSize":{"$numberInt":"100000"},"minWireVersion":{"$numberInt":"0"},"maxWireVersion":{"$numberInt":"25"},"readOnly":false,"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_agg_join_1to1_mongo8","command":{"insert":"products","ordered":true,"documents":[{"_id":{"$oid":"000000000000000000000001"},"category":"ELECTRONICS","description":"Good value laptop for students","id":"a1b2c3d4","name":"Asus Laptop"},{"_id":{"$oid":"000000000000000000000002"},"category":"BOOKS","description":"Classic post-apocalyptic novel","id":"z9y8x7w6","name":"The Day Of The Triffids"},{"_id":{"$oid":"000000000000000000000003"},"category":"KITCHENWARE","description":"Luxury mixer turning good cakes into great","id":"ff11gg22hh33","name":"Morphy Richards Food Mixer"},{"_id":{"$oid":"000000000000000000000004"},"category":"GARDEN","description":"Hose + nozzles + winder for tidy storage","id":"pqr678st","name":"Karcher Hose Set"}]}}
< raw
| {"n":{"$numberInt":"4"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_agg_join_1to1_mongo8","command":{"insert":"orders","ordered":true,"documents":[{"_id":{"$oid":"000000000000000000000005"},"customer_id":"elise_smith@myemail.com","orderdate":{"$date":{"$numberLong":"1590827752000"}},"product_id":"a1b2c3d4","value":{"$numberDouble":"431.43"}},{"_id":{"$oid":"000000000000000000000006"},"customer_id":"tj@wheresmyemail.com","orderdate":{"$date":{"$numberLong":"1559070812000"}},"product_id":"z9y8x7w6","value":{"$numberDouble":"5.01"}},{"_id":{"$oid":"000000000000000000000007"},"customer_id":"oranieri@warmmail.com","orderdate":{"$date":{"$numberLong":"1577867137000"}},"product_id":"ff11gg22hh33","value":{"$numberDouble":"63.13"}},{"_id":{"$oid":"000000000000000000000008"},"customer_id":"jjones@tepidmail.com","orderdate":{"$date":{"$numberLong":"1608972946000"}},"product_id":"a1b2c3d4","value":{"$numberDouble":"429.65"}}]}}
< raw
| {"n":{"$numberInt":"4"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_agg_join_1to1_mongo8","command":{"aggregate":"orders","pipeline":[{"$match":{"orderdate":{"$gte":{"$date":{"$numberLong":"1577836800000"}},"$lt":{"$date":{"$numberLong":"1609459200000"}}}}},{"$lookup":{"from":"products","localField":"product_id","foreignField":"id","as":"product_mapping"}},{"$set":{"product_mapping":{"$first":"$product_mapping"}}},{"$set":{"product_name":"$product_mapping.name","product_category":"$product_mapping.category"}},{"$unset":["_id","product_id","product_mapping"]}],"cursor":{}}}
< raw
| {"cursor":{"firstBatch":[{"customer_id":"elise_smith@myemail.com","orderdate":{"$date":{"$numberLong":"1590827752000"}},"value":{"$numberDouble":"431.43"},"product_name":"Asus Laptop","product_category":"ELECTRONICS"},{"customer_id":"oranieri@warmmail.com","orderdate":{"$date":{"$numberLong":"1577867137000"}},"value":{"$numberDouble":"63.13"},"product_name":"Morphy Richards Food Mixer","product_category":"KITCHENWARE"},{"customer_id":"jjones@tepidmail.com","orderdate":{"$date":{"$numberLong":"1608972946000"}},"value":{"$numberDouble":"429.65"},"product_name":"Asus Laptop","product_category":"ELECTRONICS"}],"id":{"$numberLong":"0"},"ns":"testdb_agg_join_1to1_mongo8.orders"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_agg_join_1to1_mongo8","command":{"dropDatabase":{"$numberInt":"1"}}}
< raw
| {"ok":{"$numberDouble":"1.0"}}
