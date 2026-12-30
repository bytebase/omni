-- pin: default pingcap/tidb:v8.5.5 sha256:f2178ff6cd26f190c64a92cf867148ec6ee6fa31e214cc402bfbbb6bf5f70f26 v8.5.5

== TestSpaceBytes_Oracle default#1
> exec
| PREPARE omni_stmt FROM ?
: string
|q "SELECT DISTINCT\x005"
< error
|q "1064 42000 …line 1 column 15 near \"\x005\" "
> exec ^
: string
|q "SELECT DISTINCT\x015"
< error
|q "1064 42000 …line 1 column 15 near \"\x015\" "
> exec ^
: string
|q "SELECT DISTINCT\x025"
< error
|q "1064 42000 …line 1 column 15 near \"\x025\" "
> exec ^
: string
|q "SELECT DISTINCT\x035"
< error
|q "1064 42000 …line 1 column 15 near \"\x035\" "
> exec ^
: string
|q "SELECT DISTINCT\x045"
< error
|q "1064 42000 …line 1 column 15 near \"\x045\" "
> exec ^
: string
|q "SELECT DISTINCT\x055"
< error
|q "1064 42000 …line 1 column 15 near \"\x055\" "
> exec ^
: string
|q "SELECT DISTINCT\x065"
< error
|q "1064 42000 …line 1 column 15 near \"\x065\" "
> exec ^
: string
|q "SELECT DISTINCT\a5"
< error
|q "1064 42000 …line 1 column 15 near \"\a5\" "
> exec ^
: string
|q "SELECT DISTINCT\b5"
< error
|q "1064 42000 …line 1 column 15 near \"\b5\" "
> exec ^
: string
| SELECT DISTINCT	5
< ok 0 0
> exec ^
: string
| SELECT DISTINCT
| 5
< ok 0 0
> exec ^
: string
|q "SELECT DISTINCT\v5"
< ok 0 0
> exec ^
: string
|q "SELECT DISTINCT\f5"
< ok 0 0
> exec ^
: string
|q "SELECT DISTINCT\r5"
< ok 0 0
> exec ^
: string
|q "SELECT DISTINCT\x0e5"
< error
|q "1064 42000 …line 1 column 15 near \"\x0e5\" "
> exec ^
: string
|q "SELECT DISTINCT\x0f5"
< error
|q "1064 42000 …line 1 column 15 near \"\x0f5\" "
> exec ^
: string
|q "SELECT DISTINCT\x105"
< error
|q "1064 42000 …line 1 column 15 near \"\x105\" "
> exec ^
: string
|q "SELECT DISTINCT\x115"
< error
|q "1064 42000 …line 1 column 15 near \"\x115\" "
> exec ^
: string
|q "SELECT DISTINCT\x125"
< error
|q "1064 42000 …line 1 column 15 near \"\x125\" "
> exec ^
: string
|q "SELECT DISTINCT\x135"
< error
|q "1064 42000 …line 1 column 15 near \"\x135\" "
> exec ^
: string
|q "SELECT DISTINCT\x145"
< error
|q "1064 42000 …line 1 column 15 near \"\x145\" "
> exec ^
: string
|q "SELECT DISTINCT\x155"
< error
|q "1064 42000 …line 1 column 15 near \"\x155\" "
> exec ^
: string
|q "SELECT DISTINCT\x165"
< error
|q "1064 42000 …line 1 column 15 near \"\x165\" "
> exec ^
: string
|q "SELECT DISTINCT\x175"
< error
|q "1064 42000 …line 1 column 15 near \"\x175\" "
> exec ^
: string
|q "SELECT DISTINCT\x185"
< error
|q "1064 42000 …line 1 column 15 near \"\x185\" "
> exec ^
: string
|q "SELECT DISTINCT\x195"
< error
|q "1064 42000 …line 1 column 15 near \"\x195\" "
> exec ^
: string
|q "SELECT DISTINCT\x1a5"
< error
|q "1064 42000 …line 1 column 15 near \"\x1a5\" "
> exec ^
: string
|q "SELECT DISTINCT\x1b5"
< error
|q "1064 42000 …line 1 column 15 near \"\x1b5\" "
> exec ^
: string
|q "SELECT DISTINCT\x1c5"
< error
|q "1064 42000 …line 1 column 15 near \"\x1c5\" "
> exec ^
: string
|q "SELECT DISTINCT\x1d5"
< error
|q "1064 42000 …line 1 column 15 near \"\x1d5\" "
> exec ^
: string
|q "SELECT DISTINCT\x1e5"
< error
|q "1064 42000 …line 1 column 15 near \"\x1e5\" "
> exec ^
: string
|q "SELECT DISTINCT\x1f5"
< error
|q "1064 42000 …line 1 column 15 near \"\x1f5\" "
> exec ^
: string
| SELECT DISTINCT 5
< ok 0 0
> exec ^
: string
| SELECT DISTINCT!5
< ok 0 0
> exec ^
: string
| SELECT DISTINCT"5
< error
| 1064 42000 …line 1 column 17 near ""5" 
> exec ^
: string
| SELECT DISTINCT#5
< error
| 1064 42000 …line 1 column 17 near "" 
> exec ^
: string
| SELECT DISTINCT$5
< error
| 1054 42S22 Unknown column 'distinct$5' in 'field list'
> exec ^
: string
| SELECT DISTINCT$5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCT%5
< error
| 1064 42000 …line 1 column 16 near "%5" 
> exec ^
: string
| SELECT DISTINCT&5
< error
| 1064 42000 …line 1 column 16 near "&5" 
> exec ^
: string
| SELECT DISTINCT'5
< error
| 1064 42000 …line 1 column 17 near "'5" 
> exec ^
: string
| SELECT DISTINCT(5
< error
| 1064 42000 …line 1 column 17 near "" 
> exec ^
: string
| SELECT DISTINCT)5
< error
| 1064 42000 …line 1 column 16 near ")5" 
> exec ^
: string
| SELECT DISTINCT*5
< error
| 1064 42000 …line 1 column 17 near "5" 
> exec ^
: string
| SELECT DISTINCT+5
< ok 0 0
> exec ^
: string
| SELECT DISTINCT,5
< error
| 1064 42000 …line 1 column 16 near ",5" 
> exec ^
: string
| SELECT DISTINCT-5
< ok 0 0
> exec ^
: string
| SELECT DISTINCT.5
< error
| 1054 42S22 Unknown column 'distinct.5' in 'field list'
> exec ^
: string
| SELECT DISTINCT.5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCT/5
< error
| 1064 42000 …line 1 column 16 near "/5" 
> exec ^
: string
| SELECT DISTINCT05
< error
| 1054 42S22 Unknown column 'distinct05' in 'field list'
> exec ^
: string
| SELECT DISTINCT05
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCT15
< error
| 1054 42S22 Unknown column 'distinct15' in 'field list'
> exec ^
: string
| SELECT DISTINCT15
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCT25
< error
| 1054 42S22 Unknown column 'distinct25' in 'field list'
> exec ^
: string
| SELECT DISTINCT25
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCT35
< error
| 1054 42S22 Unknown column 'distinct35' in 'field list'
> exec ^
: string
| SELECT DISTINCT35
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCT45
< error
| 1054 42S22 Unknown column 'distinct45' in 'field list'
> exec ^
: string
| SELECT DISTINCT45
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCT55
< error
| 1054 42S22 Unknown column 'distinct55' in 'field list'
> exec ^
: string
| SELECT DISTINCT55
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCT65
< error
| 1054 42S22 Unknown column 'distinct65' in 'field list'
> exec ^
: string
| SELECT DISTINCT65
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCT75
< error
| 1054 42S22 Unknown column 'distinct75' in 'field list'
> exec ^
: string
| SELECT DISTINCT75
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCT85
< error
| 1054 42S22 Unknown column 'distinct85' in 'field list'
> exec ^
: string
| SELECT DISTINCT85
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCT95
< error
| 1054 42S22 Unknown column 'distinct95' in 'field list'
> exec ^
: string
| SELECT DISTINCT95
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCT:5
< error
| 1064 42000 …line 1 column 16 near ":5" 
> exec ^
: string
| SELECT DISTINCT;5
< error
| 1064 42000 …line 1 column 16 near ";5" 
> exec ^
: string
| SELECT DISTINCT<5
< error
| 1064 42000 …line 1 column 16 near "<5" 
> exec ^
: string
| SELECT DISTINCT=5
< error
| 1064 42000 …line 1 column 16 near "=5" 
> exec ^
: string
| SELECT DISTINCT>5
< error
| 1064 42000 …line 1 column 16 near ">5" 
> exec ^
: string
| SELECT DISTINCT?5
< error
| 1064 42000 …line 1 column 17 near "5" 
> exec ^
: string
| SELECT DISTINCT@5
< ok 0 0
> exec ^
: string
| SELECT DISTINCTA5
< error
| 1054 42S22 Unknown column 'distincta5' in 'field list'
> exec ^
: string
| SELECT DISTINCTA5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCTB5
< error
| 1054 42S22 Unknown column 'distinctb5' in 'field list'
> exec ^
: string
| SELECT DISTINCTB5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCTC5
< error
| 1054 42S22 Unknown column 'distinctc5' in 'field list'
> exec ^
: string
| SELECT DISTINCTC5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCTD5
< error
| 1054 42S22 Unknown column 'distinctd5' in 'field list'
> exec ^
: string
| SELECT DISTINCTD5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCTE5
< error
| 1054 42S22 Unknown column 'distincte5' in 'field list'
> exec ^
: string
| SELECT DISTINCTE5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCTF5
< error
| 1054 42S22 Unknown column 'distinctf5' in 'field list'
> exec ^
: string
| SELECT DISTINCTF5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCTG5
< error
| 1054 42S22 Unknown column 'distinctg5' in 'field list'
> exec ^
: string
| SELECT DISTINCTG5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCTH5
< error
| 1054 42S22 Unknown column 'distincth5' in 'field list'
> exec ^
: string
| SELECT DISTINCTH5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCTI5
< error
| 1054 42S22 Unknown column 'distincti5' in 'field list'
> exec ^
: string
| SELECT DISTINCTI5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCTJ5
< error
| 1054 42S22 Unknown column 'distinctj5' in 'field list'
> exec ^
: string
| SELECT DISTINCTJ5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCTK5
< error
| 1054 42S22 Unknown column 'distinctk5' in 'field list'
> exec ^
: string
| SELECT DISTINCTK5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCTL5
< error
| 1054 42S22 Unknown column 'distinctl5' in 'field list'
> exec ^
: string
| SELECT DISTINCTL5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCTM5
< error
| 1054 42S22 Unknown column 'distinctm5' in 'field list'
> exec ^
: string
| SELECT DISTINCTM5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCTN5
< error
| 1054 42S22 Unknown column 'distinctn5' in 'field list'
> exec ^
: string
| SELECT DISTINCTN5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCTO5
< error
| 1054 42S22 Unknown column 'distincto5' in 'field list'
> exec ^
: string
| SELECT DISTINCTO5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCTP5
< error
| 1054 42S22 Unknown column 'distinctp5' in 'field list'
> exec ^
: string
| SELECT DISTINCTP5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCTQ5
< error
| 1054 42S22 Unknown column 'distinctq5' in 'field list'
> exec ^
: string
| SELECT DISTINCTQ5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCTR5
< error
| 1054 42S22 Unknown column 'distinctr5' in 'field list'
> exec ^
: string
| SELECT DISTINCTR5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCTS5
< error
| 1054 42S22 Unknown column 'distincts5' in 'field list'
> exec ^
: string
| SELECT DISTINCTS5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCTT5
< error
| 1054 42S22 Unknown column 'distinctt5' in 'field list'
> exec ^
: string
| SELECT DISTINCTT5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCTU5
< error
| 1054 42S22 Unknown column 'distinctu5' in 'field list'
> exec ^
: string
| SELECT DISTINCTU5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCTV5
< error
| 1054 42S22 Unknown column 'distinctv5' in 'field list'
> exec ^
: string
| SELECT DISTINCTV5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCTW5
< error
| 1054 42S22 Unknown column 'distinctw5' in 'field list'
> exec ^
: string
| SELECT DISTINCTW5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCTX5
< error
| 1054 42S22 Unknown column 'distinctx5' in 'field list'
> exec ^
: string
| SELECT DISTINCTX5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCTY5
< error
| 1054 42S22 Unknown column 'distincty5' in 'field list'
> exec ^
: string
| SELECT DISTINCTY5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCTZ5
< error
| 1054 42S22 Unknown column 'distinctz5' in 'field list'
> exec ^
: string
| SELECT DISTINCTZ5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCT[5
< error
| 1064 42000 …line 1 column 16 near "[5" 
> exec ^
: string
| SELECT DISTINCT\5
< error
| 1064 42000 …line 1 column 16 near "\5" 
> exec ^
: string
| SELECT DISTINCT]5
< error
| 1064 42000 …line 1 column 16 near "]5" 
> exec ^
: string
| SELECT DISTINCT^5
< error
| 1064 42000 …line 1 column 16 near "^5" 
> exec ^
: string
| SELECT DISTINCT_5
< error
| 1054 42S22 Unknown column 'distinct_5' in 'field list'
> exec ^
: string
| SELECT DISTINCT_5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCT`5
< error
| 1064 42000 …line 1 column 17 near "`5" 
> exec ^
: string
| SELECT DISTINCTa5
< error
| 1054 42S22 Unknown column 'distincta5' in 'field list'
> exec ^
: string
| SELECT DISTINCTa5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCTb5
< error
| 1054 42S22 Unknown column 'distinctb5' in 'field list'
> exec ^
: string
| SELECT DISTINCTb5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCTc5
< error
| 1054 42S22 Unknown column 'distinctc5' in 'field list'
> exec ^
: string
| SELECT DISTINCTc5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCTd5
< error
| 1054 42S22 Unknown column 'distinctd5' in 'field list'
> exec ^
: string
| SELECT DISTINCTd5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCTe5
< error
| 1054 42S22 Unknown column 'distincte5' in 'field list'
> exec ^
: string
| SELECT DISTINCTe5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCTf5
< error
| 1054 42S22 Unknown column 'distinctf5' in 'field list'
> exec ^
: string
| SELECT DISTINCTf5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCTg5
< error
| 1054 42S22 Unknown column 'distinctg5' in 'field list'
> exec ^
: string
| SELECT DISTINCTg5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCTh5
< error
| 1054 42S22 Unknown column 'distincth5' in 'field list'
> exec ^
: string
| SELECT DISTINCTh5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCTi5
< error
| 1054 42S22 Unknown column 'distincti5' in 'field list'
> exec ^
: string
| SELECT DISTINCTi5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCTj5
< error
| 1054 42S22 Unknown column 'distinctj5' in 'field list'
> exec ^
: string
| SELECT DISTINCTj5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCTk5
< error
| 1054 42S22 Unknown column 'distinctk5' in 'field list'
> exec ^
: string
| SELECT DISTINCTk5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCTl5
< error
| 1054 42S22 Unknown column 'distinctl5' in 'field list'
> exec ^
: string
| SELECT DISTINCTl5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCTm5
< error
| 1054 42S22 Unknown column 'distinctm5' in 'field list'
> exec ^
: string
| SELECT DISTINCTm5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCTn5
< error
| 1054 42S22 Unknown column 'distinctn5' in 'field list'
> exec ^
: string
| SELECT DISTINCTn5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCTo5
< error
| 1054 42S22 Unknown column 'distincto5' in 'field list'
> exec ^
: string
| SELECT DISTINCTo5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCTp5
< error
| 1054 42S22 Unknown column 'distinctp5' in 'field list'
> exec ^
: string
| SELECT DISTINCTp5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCTq5
< error
| 1054 42S22 Unknown column 'distinctq5' in 'field list'
> exec ^
: string
| SELECT DISTINCTq5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCTr5
< error
| 1054 42S22 Unknown column 'distinctr5' in 'field list'
> exec ^
: string
| SELECT DISTINCTr5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCTs5
< error
| 1054 42S22 Unknown column 'distincts5' in 'field list'
> exec ^
: string
| SELECT DISTINCTs5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCTt5
< error
| 1054 42S22 Unknown column 'distinctt5' in 'field list'
> exec ^
: string
| SELECT DISTINCTt5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCTu5
< error
| 1054 42S22 Unknown column 'distinctu5' in 'field list'
> exec ^
: string
| SELECT DISTINCTu5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCTv5
< error
| 1054 42S22 Unknown column 'distinctv5' in 'field list'
> exec ^
: string
| SELECT DISTINCTv5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCTw5
< error
| 1054 42S22 Unknown column 'distinctw5' in 'field list'
> exec ^
: string
| SELECT DISTINCTw5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCTx5
< error
| 1054 42S22 Unknown column 'distinctx5' in 'field list'
> exec ^
: string
| SELECT DISTINCTx5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCTy5
< error
| 1054 42S22 Unknown column 'distincty5' in 'field list'
> exec ^
: string
| SELECT DISTINCTy5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCTz5
< error
| 1054 42S22 Unknown column 'distinctz5' in 'field list'
> exec ^
: string
| SELECT DISTINCTz5
| ; SELECT FROM
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
| SELECT DISTINCT{5
< error
| 1064 42000 …line 1 column 17 near "5" 
> exec ^
: string
| SELECT DISTINCT|5
< error
| 1064 42000 …line 1 column 16 near "|5" 
> exec ^
: string
| SELECT DISTINCT}5
< error
| 1064 42000 …line 1 column 16 near "}5" 
> exec ^
: string
| SELECT DISTINCT~5
< ok 0 0
> exec ^
: string
|q "SELECT DISTINCT\x7f5"
< error
|q "1064 42000 …line 1 column 15 near \"\x7f5\" "
> exec ^
: string
|q "SELECT DISTINCT\x805"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\x805\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\x815"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\x815\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\x825"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\x825\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\x835"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\x835\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\x845"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\x845\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\x855"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\x855\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\x865"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\x865\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\x875"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\x875\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\x885"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\x885\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\x895"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\x895\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\x8a5"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\x8a5\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\x8b5"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\x8b5\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\x8c5"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\x8c5\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\x8d5"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\x8d5\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\x8e5"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\x8e5\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\x8f5"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\x8f5\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\x905"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\x905\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\x915"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\x915\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\x925"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\x925\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\x935"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\x935\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\x945"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\x945\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\x955"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\x955\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\x965"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\x965\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\x975"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\x975\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\x985"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\x985\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\x995"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\x995\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\x9a5"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\x9a5\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\x9b5"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\x9b5\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\x9c5"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\x9c5\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\x9d5"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\x9d5\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\x9e5"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\x9e5\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\x9f5"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\x9f5\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xa05"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xa05\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xa15"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xa15\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xa25"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xa25\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xa35"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xa35\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xa45"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xa45\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xa55"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xa55\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xa65"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xa65\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xa75"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xa75\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xa85"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xa85\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xa95"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xa95\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xaa5"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xaa5\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xab5"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xab5\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xac5"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xac5\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xad5"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xad5\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xae5"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xae5\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xaf5"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xaf5\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xb05"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xb05\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xb15"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xb15\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xb25"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xb25\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xb35"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xb35\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xb45"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xb45\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xb55"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xb55\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xb65"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xb65\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xb75"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xb75\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xb85"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xb85\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xb95"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xb95\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xba5"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xba5\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xbb5"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xbb5\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xbc5"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xbc5\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xbd5"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xbd5\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xbe5"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xbe5\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xbf5"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xbf5\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xc05"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xc05\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xc15"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xc15\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xc25"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xc25\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xc35"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xc35\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xc45"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xc45\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xc55"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xc55\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xc65"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xc65\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xc75"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xc75\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xc85"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xc85\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xc95"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xc95\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xca5"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xca5\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xcb5"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xcb5\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xcc5"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xcc5\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xcd5"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xcd5\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xce5"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xce5\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xcf5"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xcf5\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xd05"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xd05\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xd15"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xd15\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xd25"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xd25\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xd35"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xd35\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xd45"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xd45\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xd55"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xd55\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xd65"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xd65\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xd75"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xd75\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xd85"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xd85\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xd95"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xd95\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xda5"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xda5\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xdb5"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xdb5\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xdc5"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xdc5\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xdd5"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xdd5\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xde5"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xde5\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xdf5"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xdf5\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xe05"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xe05\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xe15"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xe15\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xe25"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xe25\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xe35"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xe35\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xe45"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xe45\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xe55"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xe55\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xe65"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xe65\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xe75"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xe75\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xe85"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xe85\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xe95"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xe95\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xea5"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xea5\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xeb5"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xeb5\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xec5"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xec5\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xed5"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xed5\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xee5"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xee5\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xef5"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xef5\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xf05"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xf05\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xf15"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xf15\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xf25"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xf25\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xf35"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xf35\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xf45"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xf45\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xf55"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xf55\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xf65"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xf65\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xf75"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xf75\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xf85"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xf85\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xf95"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xf95\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xfa5"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xfa5\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xfb5"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xfb5\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xfc5"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xfc5\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xfd5"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xfd5\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xfe5"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xfe5\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
> exec ^
: string
|q "SELECT DISTINCT\xff5"
< error
| 1054 42S22 Unknown column 'distinct?5' in 'field list'
> exec ^
: string
|q "SELECT DISTINCT\xff5\n; SELECT FROM"
< error
| 1064 42000 …line 2 column 14 near "FROM" 
