-- pin: default mongo:8.0.38 sha256:d97fea17ccb8d004cd137be8dab54d70d0df11be69c9f422aefe4484c8414ab7 r8.0.38
-- pin: documentdb ghcr.io/documentdb/documentdb/documentdb-local:pg17-1.2.0 sha256:1d40546ccf53a0229f98a0848b7c3d6d74dc35a9fa535a1d1c8f70e3bed10d23 v1.2.0
-- pin: mongodb44 mongo:4.4.30 sha256:4be76f674fc4b27859816811b8baa3c51830eb1dbf4ca81a51e26b79edd662ef r4.4.30

== TestAggregateGroupAndTotal/documentdb documentdb#1
> raw
| {"database":"admin","command":{"hello":{"$numberInt":"1"}}}
< raw
| {"isWritablePrimary":true,"maxBsonObjectSize":{"$numberInt":"16777216"},"maxMessageSizeBytes":{"$numberInt":"48000000"},"maxWriteBatchSize":{"$numberInt":"25000"},"minWireVersion":{"$numberInt":"0"},"maxWireVersion":{"$numberInt":"21"},"readOnly":false,"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_agg_group_total_documentdb","command":{"insert":"orders","ordered":true,"documents":[{"_id":{"$oid":"000000000000000000000001"},"customer_id":"elise_smith@myemail.com","orderdate":{"$date":{"$numberLong":"1590827752000"}},"value":{"$numberDouble":"231.43"}},{"_id":{"$oid":"000000000000000000000002"},"customer_id":"elise_smith@myemail.com","orderdate":{"$date":{"$numberLong":"1578907927000"}},"value":{"$numberDouble":"99.99"}},{"_id":{"$oid":"000000000000000000000003"},"customer_id":"oranieri@warmmail.com","orderdate":{"$date":{"$numberLong":"1577867137000"}},"value":{"$numberDouble":"63.13"}},{"_id":{"$oid":"000000000000000000000004"},"customer_id":"tj@wheresmyemail.com","orderdate":{"$date":{"$numberLong":"1559070812000"}},"value":{"$numberDouble":"2.01"}},{"_id":{"$oid":"000000000000000000000005"},"customer_id":"tj@wheresmyemail.com","orderdate":{"$date":{"$numberLong":"1606172213000"}},"value":{"$numberDouble":"187.99"}},{"_id":{"$oid":"000000000000000000000006"},"customer_id":"tj@wheresmyemail.com","orderdate":{"$date":{"$numberLong":"1597791888000"}},"value":{"$numberDouble":"4.59"}},{"_id":{"$oid":"000000000000000000000007"},"customer_id":"elise_smith@myemail.com","orderdate":{"$date":{"$numberLong":"1608972946000"}},"value":{"$numberDouble":"48.5"}},{"_id":{"$oid":"000000000000000000000008"},"customer_id":"tj@wheresmyemail.com","orderdate":{"$date":{"$numberLong":"1614498572000"}},"value":{"$numberDouble":"1024.89"}},{"_id":{"$oid":"000000000000000000000009"},"customer_id":"elise_smith@myemail.com","orderdate":{"$date":{"$numberLong":"1601732984000"}},"value":{"$numberDouble":"102.24"}}]}}
< raw
| {"n":{"$numberInt":"9"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_agg_group_total_documentdb","command":{"aggregate":"orders","pipeline":[{"$match":{"orderdate":{"$gte":{"$date":{"$numberLong":"1577836800000"}},"$lt":{"$date":{"$numberLong":"1609459200000"}}}}},{"$sort":{"orderdate":{"$numberInt":"1"}}},{"$group":{"_id":"$customer_id","first_purchase_date":{"$first":"$orderdate"},"total_value":{"$sum":"$value"},"total_orders":{"$sum":{"$numberInt":"1"}}}},{"$sort":{"first_purchase_date":{"$numberInt":"1"}}},{"$set":{"customer_id":"$_id"}},{"$unset":["_id"]}],"cursor":{}}}
< raw
| {"cursor":{"id":{"$numberLong":"0"},"ns":"testdb_agg_group_total_documentdb.orders","firstBatch":[{"first_purchase_date":{"$date":{"$numberLong":"1577867137000"}},"total_value":{"$numberDouble":"63.13"},"total_orders":{"$numberInt":"1"},"customer_id":"oranieri@warmmail.com"},{"first_purchase_date":{"$date":{"$numberLong":"1578907927000"}},"total_value":{"$numberDouble":"482.16"},"total_orders":{"$numberInt":"4"},"customer_id":"elise_smith@myemail.com"},{"first_purchase_date":{"$date":{"$numberLong":"1597791888000"}},"total_value":{"$numberDouble":"192.58"},"total_orders":{"$numberInt":"2"},"customer_id":"tj@wheresmyemail.com"}]},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_agg_group_total_documentdb","command":{"dropDatabase":{"$numberInt":"1"}}}
< raw
| {"ok":{"$numberDouble":"1.0"},"dropped":"testdb_agg_group_total_documentdb"}

== TestAggregateGroupAndTotal/mongo4 mongodb44#1
> raw
| {"database":"admin","command":{"hello":{"$numberInt":"1"}}}
< raw
| {"isWritablePrimary":true,"maxBsonObjectSize":{"$numberInt":"16777216"},"maxMessageSizeBytes":{"$numberInt":"48000000"},"maxWriteBatchSize":{"$numberInt":"100000"},"minWireVersion":{"$numberInt":"0"},"maxWireVersion":{"$numberInt":"9"},"readOnly":false,"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_agg_group_total_mongo4","command":{"insert":"orders","ordered":true,"documents":[{"_id":{"$oid":"000000000000000000000001"},"customer_id":"elise_smith@myemail.com","orderdate":{"$date":{"$numberLong":"1590827752000"}},"value":{"$numberDouble":"231.43"}},{"_id":{"$oid":"000000000000000000000002"},"customer_id":"elise_smith@myemail.com","orderdate":{"$date":{"$numberLong":"1578907927000"}},"value":{"$numberDouble":"99.99"}},{"_id":{"$oid":"000000000000000000000003"},"customer_id":"oranieri@warmmail.com","orderdate":{"$date":{"$numberLong":"1577867137000"}},"value":{"$numberDouble":"63.13"}},{"_id":{"$oid":"000000000000000000000004"},"customer_id":"tj@wheresmyemail.com","orderdate":{"$date":{"$numberLong":"1559070812000"}},"value":{"$numberDouble":"2.01"}},{"_id":{"$oid":"000000000000000000000005"},"customer_id":"tj@wheresmyemail.com","orderdate":{"$date":{"$numberLong":"1606172213000"}},"value":{"$numberDouble":"187.99"}},{"_id":{"$oid":"000000000000000000000006"},"customer_id":"tj@wheresmyemail.com","orderdate":{"$date":{"$numberLong":"1597791888000"}},"value":{"$numberDouble":"4.59"}},{"_id":{"$oid":"000000000000000000000007"},"customer_id":"elise_smith@myemail.com","orderdate":{"$date":{"$numberLong":"1608972946000"}},"value":{"$numberDouble":"48.5"}},{"_id":{"$oid":"000000000000000000000008"},"customer_id":"tj@wheresmyemail.com","orderdate":{"$date":{"$numberLong":"1614498572000"}},"value":{"$numberDouble":"1024.89"}},{"_id":{"$oid":"000000000000000000000009"},"customer_id":"elise_smith@myemail.com","orderdate":{"$date":{"$numberLong":"1601732984000"}},"value":{"$numberDouble":"102.24"}}]}}
< raw
| {"n":{"$numberInt":"9"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_agg_group_total_mongo4","command":{"aggregate":"orders","pipeline":[{"$match":{"orderdate":{"$gte":{"$date":{"$numberLong":"1577836800000"}},"$lt":{"$date":{"$numberLong":"1609459200000"}}}}},{"$sort":{"orderdate":{"$numberInt":"1"}}},{"$group":{"_id":"$customer_id","first_purchase_date":{"$first":"$orderdate"},"total_value":{"$sum":"$value"},"total_orders":{"$sum":{"$numberInt":"1"}}}},{"$sort":{"first_purchase_date":{"$numberInt":"1"}}},{"$set":{"customer_id":"$_id"}},{"$unset":["_id"]}],"cursor":{}}}
< raw
| {"cursor":{"firstBatch":[{"first_purchase_date":{"$date":{"$numberLong":"1577867137000"}},"total_value":{"$numberDouble":"63.13"},"total_orders":{"$numberInt":"1"},"customer_id":"oranieri@warmmail.com"},{"first_purchase_date":{"$date":{"$numberLong":"1578907927000"}},"total_value":{"$numberDouble":"482.15999999999997"},"total_orders":{"$numberInt":"4"},"customer_id":"elise_smith@myemail.com"},{"first_purchase_date":{"$date":{"$numberLong":"1597791888000"}},"total_value":{"$numberDouble":"192.58"},"total_orders":{"$numberInt":"2"},"customer_id":"tj@wheresmyemail.com"}],"id":{"$numberLong":"0"},"ns":"testdb_agg_group_total_mongo4.orders"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_agg_group_total_mongo4","command":{"dropDatabase":{"$numberInt":"1"}}}
< raw
| {"dropped":"testdb_agg_group_total_mongo4","ok":{"$numberDouble":"1.0"}}

== TestAggregateGroupAndTotal/mongo8 default#1
> raw
| {"database":"admin","command":{"hello":{"$numberInt":"1"}}}
< raw
| {"isWritablePrimary":true,"maxBsonObjectSize":{"$numberInt":"16777216"},"maxMessageSizeBytes":{"$numberInt":"48000000"},"maxWriteBatchSize":{"$numberInt":"100000"},"minWireVersion":{"$numberInt":"0"},"maxWireVersion":{"$numberInt":"25"},"readOnly":false,"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_agg_group_total_mongo8","command":{"insert":"orders","ordered":true,"documents":[{"_id":{"$oid":"000000000000000000000001"},"customer_id":"elise_smith@myemail.com","orderdate":{"$date":{"$numberLong":"1590827752000"}},"value":{"$numberDouble":"231.43"}},{"_id":{"$oid":"000000000000000000000002"},"customer_id":"elise_smith@myemail.com","orderdate":{"$date":{"$numberLong":"1578907927000"}},"value":{"$numberDouble":"99.99"}},{"_id":{"$oid":"000000000000000000000003"},"customer_id":"oranieri@warmmail.com","orderdate":{"$date":{"$numberLong":"1577867137000"}},"value":{"$numberDouble":"63.13"}},{"_id":{"$oid":"000000000000000000000004"},"customer_id":"tj@wheresmyemail.com","orderdate":{"$date":{"$numberLong":"1559070812000"}},"value":{"$numberDouble":"2.01"}},{"_id":{"$oid":"000000000000000000000005"},"customer_id":"tj@wheresmyemail.com","orderdate":{"$date":{"$numberLong":"1606172213000"}},"value":{"$numberDouble":"187.99"}},{"_id":{"$oid":"000000000000000000000006"},"customer_id":"tj@wheresmyemail.com","orderdate":{"$date":{"$numberLong":"1597791888000"}},"value":{"$numberDouble":"4.59"}},{"_id":{"$oid":"000000000000000000000007"},"customer_id":"elise_smith@myemail.com","orderdate":{"$date":{"$numberLong":"1608972946000"}},"value":{"$numberDouble":"48.5"}},{"_id":{"$oid":"000000000000000000000008"},"customer_id":"tj@wheresmyemail.com","orderdate":{"$date":{"$numberLong":"1614498572000"}},"value":{"$numberDouble":"1024.89"}},{"_id":{"$oid":"000000000000000000000009"},"customer_id":"elise_smith@myemail.com","orderdate":{"$date":{"$numberLong":"1601732984000"}},"value":{"$numberDouble":"102.24"}}]}}
< raw
| {"n":{"$numberInt":"9"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_agg_group_total_mongo8","command":{"aggregate":"orders","pipeline":[{"$match":{"orderdate":{"$gte":{"$date":{"$numberLong":"1577836800000"}},"$lt":{"$date":{"$numberLong":"1609459200000"}}}}},{"$sort":{"orderdate":{"$numberInt":"1"}}},{"$group":{"_id":"$customer_id","first_purchase_date":{"$first":"$orderdate"},"total_value":{"$sum":"$value"},"total_orders":{"$sum":{"$numberInt":"1"}}}},{"$sort":{"first_purchase_date":{"$numberInt":"1"}}},{"$set":{"customer_id":"$_id"}},{"$unset":["_id"]}],"cursor":{}}}
< raw
| {"cursor":{"firstBatch":[{"first_purchase_date":{"$date":{"$numberLong":"1577867137000"}},"total_value":{"$numberDouble":"63.13"},"total_orders":{"$numberInt":"1"},"customer_id":"oranieri@warmmail.com"},{"first_purchase_date":{"$date":{"$numberLong":"1578907927000"}},"total_value":{"$numberDouble":"482.15999999999997"},"total_orders":{"$numberInt":"4"},"customer_id":"elise_smith@myemail.com"},{"first_purchase_date":{"$date":{"$numberLong":"1597791888000"}},"total_value":{"$numberDouble":"192.58"},"total_orders":{"$numberInt":"2"},"customer_id":"tj@wheresmyemail.com"}],"id":{"$numberLong":"0"},"ns":"testdb_agg_group_total_mongo8.orders"},"ok":{"$numberDouble":"1.0"}}
> raw
| {"database":"testdb_agg_group_total_mongo8","command":{"dropDatabase":{"$numberInt":"1"}}}
< raw
| {"ok":{"$numberDouble":"1.0"}}
