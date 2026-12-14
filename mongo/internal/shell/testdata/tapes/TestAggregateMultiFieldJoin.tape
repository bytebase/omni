-- pin: default mongo:8.0.38 sha256:d97fea17ccb8d004cd137be8dab54d70d0df11be69c9f422aefe4484c8414ab7 r8.0.38
-- pin: mongodb44 mongo:4.4.30 sha256:4be76f674fc4b27859816811b8baa3c51830eb1dbf4ca81a51e26b79edd662ef r4.4.30

== TestAggregateMultiFieldJoin/mongo4 mongodb44#1
> raw
| {"database":"admin","command":{"hello":{"$numberInt":"1"}}}
< raw
| {"isWritablePrimary":true,"maxBsonObjectSize":{"$numberInt":"16777216"},"maxMessageSizeBytes":{"$numberInt":"48000000"},"maxWriteBatchSize":{"$numberInt":"100000"},"minWireVersion":{"$numberInt":"0"},"maxWireVersion":{"$numberInt":"9"},"readOnly":false,"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_agg_join_multi_mongo4","command":{"insert":"products","ordered":true,"documents":[{"_id":{"$oid":"000000000000000000000001"},"category":"ELECTRONICS","description":"Great for watching movies","name":"Asus Laptop","variation":"Ultra HD"},{"_id":{"$oid":"000000000000000000000002"},"category":"ELECTRONICS","description":"Good value laptop for students","name":"Asus Laptop","variation":"Normal Display"},{"_id":{"$oid":"000000000000000000000003"},"category":"BOOKS","description":"Classic post-apocalyptic novel","name":"The Day Of The Triffids","variation":"1st Edition"},{"_id":{"$oid":"000000000000000000000004"},"category":"BOOKS","description":"Classic post-apocalyptic novel","name":"The Day Of The Triffids","variation":"2nd Edition"},{"_id":{"$oid":"000000000000000000000005"},"category":"KITCHENWARE","description":"Luxury mixer turning good cakes into great","name":"Morphy Richards Food Mixer","variation":"Deluxe"},{"_id":{"$oid":"000000000000000000000006"},"category":"GARDEN","description":"Hose + nozzles + winder for tidy storage","name":"Karcher Hose Set","variation":"Full Monty"}]}}
< raw
| {"n":{"$numberInt":"6"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_agg_join_multi_mongo4","command":{"insert":"orders","ordered":true,"documents":[{"_id":{"$oid":"000000000000000000000007"},"customer_id":"elise_smith@myemail.com","orderdate":{"$date":{"$numberLong":"1590827752000"}},"product_name":"Asus Laptop","product_variation":"Normal Display","value":{"$numberDouble":"431.43"}},{"_id":{"$oid":"000000000000000000000008"},"customer_id":"tj@wheresmyemail.com","orderdate":{"$date":{"$numberLong":"1559070812000"}},"product_name":"The Day Of The Triffids","product_variation":"2nd Edition","value":{"$numberDouble":"5.01"}},{"_id":{"$oid":"000000000000000000000009"},"customer_id":"oranieri@warmmail.com","orderdate":{"$date":{"$numberLong":"1577867137000"}},"product_name":"Morphy Richards Food Mixer","product_variation":"Deluxe","value":{"$numberDouble":"63.13"}},{"_id":{"$oid":"00000000000000000000000a"},"customer_id":"jjones@tepidmail.com","orderdate":{"$date":{"$numberLong":"1608972946000"}},"product_name":"Asus Laptop","product_variation":"Normal Display","value":{"$numberDouble":"429.65"}}]}}
< raw
| {"n":{"$numberInt":"4"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_agg_join_multi_mongo4","command":{"aggregate":"products","pipeline":[{"$lookup":{"from":"orders","let":{"prdname":"$name","prdvartn":"$variation"},"pipeline":[{"$match":{"$expr":{"$and":[{"$eq":["$product_name","$$prdname"]},{"$eq":["$product_variation","$$prdvartn"]}]}}},{"$match":{"orderdate":{"$gte":{"$date":{"$numberLong":"1577836800000"}},"$lt":{"$date":{"$numberLong":"1609459200000"}}}}},{"$unset":["_id","product_name","product_variation"]}],"as":"orders"}},{"$match":{"orders":{"$ne":[]}}},{"$unset":["_id"]}],"cursor":{}}}
< raw
| {"cursor":{"firstBatch":[{"category":"ELECTRONICS","description":"Good value laptop for students","name":"Asus Laptop","variation":"Normal Display","orders":[{"customer_id":"elise_smith@myemail.com","orderdate":{"$date":{"$numberLong":"1590827752000"}},"value":{"$numberDouble":"431.43"}},{"customer_id":"jjones@tepidmail.com","orderdate":{"$date":{"$numberLong":"1608972946000"}},"value":{"$numberDouble":"429.65"}}]},{"category":"KITCHENWARE","description":"Luxury mixer turning good cakes into great","name":"Morphy Richards Food Mixer","variation":"Deluxe","orders":[{"customer_id":"oranieri@warmmail.com","orderdate":{"$date":{"$numberLong":"1577867137000"}},"value":{"$numberDouble":"63.13"}}]}],"id":{"$numberLong":"0"},"ns":"testdb_agg_join_multi_mongo4.products"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_agg_join_multi_mongo4","command":{"dropDatabase":{"$numberInt":"1"}}}
< raw
| {"dropped":"testdb_agg_join_multi_mongo4","ok":{"$numberDouble":"1.0"}}

== TestAggregateMultiFieldJoin/mongo8 default#1
> raw
| {"database":"admin","command":{"hello":{"$numberInt":"1"}}}
< raw
| {"isWritablePrimary":true,"maxBsonObjectSize":{"$numberInt":"16777216"},"maxMessageSizeBytes":{"$numberInt":"48000000"},"maxWriteBatchSize":{"$numberInt":"100000"},"minWireVersion":{"$numberInt":"0"},"maxWireVersion":{"$numberInt":"25"},"readOnly":false,"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_agg_join_multi_mongo8","command":{"insert":"products","ordered":true,"documents":[{"_id":{"$oid":"000000000000000000000001"},"category":"ELECTRONICS","description":"Great for watching movies","name":"Asus Laptop","variation":"Ultra HD"},{"_id":{"$oid":"000000000000000000000002"},"category":"ELECTRONICS","description":"Good value laptop for students","name":"Asus Laptop","variation":"Normal Display"},{"_id":{"$oid":"000000000000000000000003"},"category":"BOOKS","description":"Classic post-apocalyptic novel","name":"The Day Of The Triffids","variation":"1st Edition"},{"_id":{"$oid":"000000000000000000000004"},"category":"BOOKS","description":"Classic post-apocalyptic novel","name":"The Day Of The Triffids","variation":"2nd Edition"},{"_id":{"$oid":"000000000000000000000005"},"category":"KITCHENWARE","description":"Luxury mixer turning good cakes into great","name":"Morphy Richards Food Mixer","variation":"Deluxe"},{"_id":{"$oid":"000000000000000000000006"},"category":"GARDEN","description":"Hose + nozzles + winder for tidy storage","name":"Karcher Hose Set","variation":"Full Monty"}]}}
< raw
| {"n":{"$numberInt":"6"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_agg_join_multi_mongo8","command":{"insert":"orders","ordered":true,"documents":[{"_id":{"$oid":"000000000000000000000007"},"customer_id":"elise_smith@myemail.com","orderdate":{"$date":{"$numberLong":"1590827752000"}},"product_name":"Asus Laptop","product_variation":"Normal Display","value":{"$numberDouble":"431.43"}},{"_id":{"$oid":"000000000000000000000008"},"customer_id":"tj@wheresmyemail.com","orderdate":{"$date":{"$numberLong":"1559070812000"}},"product_name":"The Day Of The Triffids","product_variation":"2nd Edition","value":{"$numberDouble":"5.01"}},{"_id":{"$oid":"000000000000000000000009"},"customer_id":"oranieri@warmmail.com","orderdate":{"$date":{"$numberLong":"1577867137000"}},"product_name":"Morphy Richards Food Mixer","product_variation":"Deluxe","value":{"$numberDouble":"63.13"}},{"_id":{"$oid":"00000000000000000000000a"},"customer_id":"jjones@tepidmail.com","orderdate":{"$date":{"$numberLong":"1608972946000"}},"product_name":"Asus Laptop","product_variation":"Normal Display","value":{"$numberDouble":"429.65"}}]}}
< raw
| {"n":{"$numberInt":"4"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_agg_join_multi_mongo8","command":{"aggregate":"products","pipeline":[{"$lookup":{"from":"orders","let":{"prdname":"$name","prdvartn":"$variation"},"pipeline":[{"$match":{"$expr":{"$and":[{"$eq":["$product_name","$$prdname"]},{"$eq":["$product_variation","$$prdvartn"]}]}}},{"$match":{"orderdate":{"$gte":{"$date":{"$numberLong":"1577836800000"}},"$lt":{"$date":{"$numberLong":"1609459200000"}}}}},{"$unset":["_id","product_name","product_variation"]}],"as":"orders"}},{"$match":{"orders":{"$ne":[]}}},{"$unset":["_id"]}],"cursor":{}}}
< raw
| {"cursor":{"firstBatch":[{"category":"ELECTRONICS","description":"Good value laptop for students","name":"Asus Laptop","variation":"Normal Display","orders":[{"customer_id":"elise_smith@myemail.com","orderdate":{"$date":{"$numberLong":"1590827752000"}},"value":{"$numberDouble":"431.43"}},{"customer_id":"jjones@tepidmail.com","orderdate":{"$date":{"$numberLong":"1608972946000"}},"value":{"$numberDouble":"429.65"}}]},{"category":"KITCHENWARE","description":"Luxury mixer turning good cakes into great","name":"Morphy Richards Food Mixer","variation":"Deluxe","orders":[{"customer_id":"oranieri@warmmail.com","orderdate":{"$date":{"$numberLong":"1577867137000"}},"value":{"$numberDouble":"63.13"}}]}],"id":{"$numberLong":"0"},"ns":"testdb_agg_join_multi_mongo8.products"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_agg_join_multi_mongo8","command":{"dropDatabase":{"$numberInt":"1"}}}
< raw
| {"ok":{"$numberDouble":"1.0"}}
