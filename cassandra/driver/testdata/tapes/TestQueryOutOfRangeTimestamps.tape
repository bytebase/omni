-- pin: driver cassandra:5.0.9 sha256:acd754f07c73f3a166bb477354b56ce9a05690c3e5e2aaacc1aab2afddba6436 5.0.9

== TestQueryOutOfRangeTimestamps driver#1
> raw
| {"op":"exec","statement":"CREATE TABLE omni_far_times (id int PRIMARY KEY, at timestamp)"}
< raw
| {}
> raw
| {"op":"exec","statement":"INSERT INTO omni_far_times (id, at) VALUES (1, -100000000000000)"}
< raw
| {}
> raw
| {"op":"exec","statement":"INSERT INTO omni_far_times (id, at) VALUES (2, 300000000000000)"}
< raw
| {}
> raw
| {"op":"exec","statement":"INSERT INTO omni_far_times (id, at) VALUES (3, -62135596800000)"}
< raw
| {}
> raw
| {"op":"query","statement":"SELECT id, at FROM omni_far_times"}
< raw
| {"columns":[{"name":"id","type":9},{"name":"at","type":11}],"rowColumns":["id","at"],"rows":[[{"kind":"int","text":"1"},{"kind":"timestamp","text":"-1199-02-15T14:13:20Z"}],[{"kind":"int","text":"2"},{"kind":"timestamp","text":"11476-08-15T05:20:00Z"}],[{"kind":"int","text":"3"},{"kind":"timestamp","text":"0001-01-01T00:00:00Z"}]]}
