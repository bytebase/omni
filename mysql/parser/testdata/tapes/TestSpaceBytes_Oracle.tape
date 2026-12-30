-- pin: default mysql:8.0.46 sha256:7dcddc01f13bab2f15cde676d44d01f61fc9f99fe7785e86196dfc07d358ae2b mysql-8.0.46

== TestSpaceBytes_Oracle default#1
> exec
|q "SELECT DISTINCT\x005"
< error
| 1064 42000 …near '' at line 1
> exec
|q "SELECT DISTINCT\x015"
< error
|q "1064 42000 …near '\x015' at line 1"
> exec
|q "SELECT DISTINCT\x025"
< error
|q "1064 42000 …near '\x025' at line 1"
> exec
|q "SELECT DISTINCT\x035"
< error
|q "1064 42000 …near '\x035' at line 1"
> exec
|q "SELECT DISTINCT\x045"
< error
|q "1064 42000 …near '\x045' at line 1"
> exec
|q "SELECT DISTINCT\x055"
< error
|q "1064 42000 …near '\x055' at line 1"
> exec
|q "SELECT DISTINCT\x065"
< error
|q "1064 42000 …near '\x065' at line 1"
> exec
|q "SELECT DISTINCT\a5"
< error
|q "1064 42000 …near '\a5' at line 1"
> exec
|q "SELECT DISTINCT\b5"
< error
|q "1064 42000 …near '\b5' at line 1"
> exec
| SELECT DISTINCT	5
< ok 0 0
> exec
| SELECT DISTINCT
| 5
< ok 0 0
> exec
|q "SELECT DISTINCT\v5"
< ok 0 0
> exec
|q "SELECT DISTINCT\f5"
< ok 0 0
> exec
|q "SELECT DISTINCT\r5"
< ok 0 0
> exec
|q "SELECT DISTINCT\x0e5"
< error
|q "1064 42000 …near '\x0e5' at line 1"
> exec
|q "SELECT DISTINCT\x0f5"
< error
|q "1064 42000 …near '\x0f5' at line 1"
> exec
|q "SELECT DISTINCT\x105"
< error
|q "1064 42000 …near '\x105' at line 1"
> exec
|q "SELECT DISTINCT\x115"
< error
|q "1064 42000 …near '\x115' at line 1"
> exec
|q "SELECT DISTINCT\x125"
< error
|q "1064 42000 …near '\x125' at line 1"
> exec
|q "SELECT DISTINCT\x135"
< error
|q "1064 42000 …near '\x135' at line 1"
> exec
|q "SELECT DISTINCT\x145"
< error
|q "1064 42000 …near '\x145' at line 1"
> exec
|q "SELECT DISTINCT\x155"
< error
|q "1064 42000 …near '\x155' at line 1"
> exec
|q "SELECT DISTINCT\x165"
< error
|q "1064 42000 …near '\x165' at line 1"
> exec
|q "SELECT DISTINCT\x175"
< error
|q "1064 42000 …near '\x175' at line 1"
> exec
|q "SELECT DISTINCT\x185"
< error
|q "1064 42000 …near '\x185' at line 1"
> exec
|q "SELECT DISTINCT\x195"
< error
|q "1064 42000 …near '\x195' at line 1"
> exec
|q "SELECT DISTINCT\x1a5"
< error
|q "1064 42000 …near '\x1a5' at line 1"
> exec
|q "SELECT DISTINCT\x1b5"
< error
|q "1064 42000 …near '\x1b5' at line 1"
> exec
|q "SELECT DISTINCT\x1c5"
< error
|q "1064 42000 …near '\x1c5' at line 1"
> exec
|q "SELECT DISTINCT\x1d5"
< error
|q "1064 42000 …near '\x1d5' at line 1"
> exec
|q "SELECT DISTINCT\x1e5"
< error
|q "1064 42000 …near '\x1e5' at line 1"
> exec
|q "SELECT DISTINCT\x1f5"
< error
|q "1064 42000 …near '\x1f5' at line 1"
> exec
| SELECT DISTINCT 5
< ok 0 0
> exec
| SELECT DISTINCT!5
< ok 0 0
> exec
| SELECT DISTINCT"5
< error
| 1064 42000 …near '"5' at line 1
> exec
| SELECT DISTINCT#5
< error
| 1064 42000 …near '' at line 1
> exec
| SELECT DISTINCT$5
< error
| 1054 42S22 Unknown column 'DISTINCT$5' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCT$5
< error
| 1054 42S22 Unknown column 'DISTINCT$5' in 'field list'
> exec ^
: string
| SELECT DISTINCT$5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCT%5
< error
| 1064 42000 …near '%5' at line 1
> exec
| SELECT DISTINCT&5
< error
| 1064 42000 …near '&5' at line 1
> exec
| SELECT DISTINCT'5
< error
| 1064 42000 …near ''5' at line 1
> exec
| SELECT DISTINCT(5
< error
| 1064 42000 …near '' at line 1
> exec
| SELECT DISTINCT)5
< error
| 1064 42000 …near ')5' at line 1
> exec
| SELECT DISTINCT*5
< error
| 1064 42000 …near '5' at line 1
> exec
| SELECT DISTINCT+5
< ok 0 0
> exec
| SELECT DISTINCT,5
< error
| 1064 42000 …near ',5' at line 1
> exec
| SELECT DISTINCT-5
< ok 0 0
> exec
| SELECT DISTINCT.5
< error
| 1109 42S02 Unknown table 'DISTINCT' in field list
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCT.5
< error
| 1109 42S02 Unknown table 'DISTINCT' in field list
> exec ^
: string
| SELECT DISTINCT.5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCT/5
< error
| 1064 42000 …near '/5' at line 1
> exec
| SELECT DISTINCT05
< error
| 1054 42S22 Unknown column 'DISTINCT05' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCT05
< error
| 1054 42S22 Unknown column 'DISTINCT05' in 'field list'
> exec ^
: string
| SELECT DISTINCT05
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCT15
< error
| 1054 42S22 Unknown column 'DISTINCT15' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCT15
< error
| 1054 42S22 Unknown column 'DISTINCT15' in 'field list'
> exec ^
: string
| SELECT DISTINCT15
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCT25
< error
| 1054 42S22 Unknown column 'DISTINCT25' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCT25
< error
| 1054 42S22 Unknown column 'DISTINCT25' in 'field list'
> exec ^
: string
| SELECT DISTINCT25
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCT35
< error
| 1054 42S22 Unknown column 'DISTINCT35' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCT35
< error
| 1054 42S22 Unknown column 'DISTINCT35' in 'field list'
> exec ^
: string
| SELECT DISTINCT35
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCT45
< error
| 1054 42S22 Unknown column 'DISTINCT45' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCT45
< error
| 1054 42S22 Unknown column 'DISTINCT45' in 'field list'
> exec ^
: string
| SELECT DISTINCT45
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCT55
< error
| 1054 42S22 Unknown column 'DISTINCT55' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCT55
< error
| 1054 42S22 Unknown column 'DISTINCT55' in 'field list'
> exec ^
: string
| SELECT DISTINCT55
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCT65
< error
| 1054 42S22 Unknown column 'DISTINCT65' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCT65
< error
| 1054 42S22 Unknown column 'DISTINCT65' in 'field list'
> exec ^
: string
| SELECT DISTINCT65
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCT75
< error
| 1054 42S22 Unknown column 'DISTINCT75' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCT75
< error
| 1054 42S22 Unknown column 'DISTINCT75' in 'field list'
> exec ^
: string
| SELECT DISTINCT75
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCT85
< error
| 1054 42S22 Unknown column 'DISTINCT85' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCT85
< error
| 1054 42S22 Unknown column 'DISTINCT85' in 'field list'
> exec ^
: string
| SELECT DISTINCT85
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCT95
< error
| 1054 42S22 Unknown column 'DISTINCT95' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCT95
< error
| 1054 42S22 Unknown column 'DISTINCT95' in 'field list'
> exec ^
: string
| SELECT DISTINCT95
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCT:5
< error
| 1064 42000 …near ':5' at line 1
> exec
| SELECT DISTINCT;5
< error
| 1064 42000 …near ';5' at line 1
> exec
| SELECT DISTINCT<5
< error
| 1064 42000 …near '<5' at line 1
> exec
| SELECT DISTINCT=5
< error
| 1064 42000 …near '=5' at line 1
> exec
| SELECT DISTINCT>5
< error
| 1064 42000 …near '>5' at line 1
> exec
| SELECT DISTINCT?5
< error
| 1064 42000 …near '?5' at line 1
> exec
| SELECT DISTINCT@5
< ok 0 0
> exec
| SELECT DISTINCTA5
< error
| 1054 42S22 Unknown column 'DISTINCTA5' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCTA5
< error
| 1054 42S22 Unknown column 'DISTINCTA5' in 'field list'
> exec ^
: string
| SELECT DISTINCTA5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTB5
< error
| 1054 42S22 Unknown column 'DISTINCTB5' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCTB5
< error
| 1054 42S22 Unknown column 'DISTINCTB5' in 'field list'
> exec ^
: string
| SELECT DISTINCTB5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTC5
< error
| 1054 42S22 Unknown column 'DISTINCTC5' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCTC5
< error
| 1054 42S22 Unknown column 'DISTINCTC5' in 'field list'
> exec ^
: string
| SELECT DISTINCTC5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTD5
< error
| 1054 42S22 Unknown column 'DISTINCTD5' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCTD5
< error
| 1054 42S22 Unknown column 'DISTINCTD5' in 'field list'
> exec ^
: string
| SELECT DISTINCTD5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTE5
< error
| 1054 42S22 Unknown column 'DISTINCTE5' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCTE5
< error
| 1054 42S22 Unknown column 'DISTINCTE5' in 'field list'
> exec ^
: string
| SELECT DISTINCTE5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTF5
< error
| 1054 42S22 Unknown column 'DISTINCTF5' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCTF5
< error
| 1054 42S22 Unknown column 'DISTINCTF5' in 'field list'
> exec ^
: string
| SELECT DISTINCTF5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTG5
< error
| 1054 42S22 Unknown column 'DISTINCTG5' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCTG5
< error
| 1054 42S22 Unknown column 'DISTINCTG5' in 'field list'
> exec ^
: string
| SELECT DISTINCTG5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTH5
< error
| 1054 42S22 Unknown column 'DISTINCTH5' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCTH5
< error
| 1054 42S22 Unknown column 'DISTINCTH5' in 'field list'
> exec ^
: string
| SELECT DISTINCTH5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTI5
< error
| 1054 42S22 Unknown column 'DISTINCTI5' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCTI5
< error
| 1054 42S22 Unknown column 'DISTINCTI5' in 'field list'
> exec ^
: string
| SELECT DISTINCTI5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTJ5
< error
| 1054 42S22 Unknown column 'DISTINCTJ5' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCTJ5
< error
| 1054 42S22 Unknown column 'DISTINCTJ5' in 'field list'
> exec ^
: string
| SELECT DISTINCTJ5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTK5
< error
| 1054 42S22 Unknown column 'DISTINCTK5' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCTK5
< error
| 1054 42S22 Unknown column 'DISTINCTK5' in 'field list'
> exec ^
: string
| SELECT DISTINCTK5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTL5
< error
| 1054 42S22 Unknown column 'DISTINCTL5' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCTL5
< error
| 1054 42S22 Unknown column 'DISTINCTL5' in 'field list'
> exec ^
: string
| SELECT DISTINCTL5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTM5
< error
| 1054 42S22 Unknown column 'DISTINCTM5' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCTM5
< error
| 1054 42S22 Unknown column 'DISTINCTM5' in 'field list'
> exec ^
: string
| SELECT DISTINCTM5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTN5
< error
| 1054 42S22 Unknown column 'DISTINCTN5' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCTN5
< error
| 1054 42S22 Unknown column 'DISTINCTN5' in 'field list'
> exec ^
: string
| SELECT DISTINCTN5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTO5
< error
| 1054 42S22 Unknown column 'DISTINCTO5' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCTO5
< error
| 1054 42S22 Unknown column 'DISTINCTO5' in 'field list'
> exec ^
: string
| SELECT DISTINCTO5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTP5
< error
| 1054 42S22 Unknown column 'DISTINCTP5' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCTP5
< error
| 1054 42S22 Unknown column 'DISTINCTP5' in 'field list'
> exec ^
: string
| SELECT DISTINCTP5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTQ5
< error
| 1054 42S22 Unknown column 'DISTINCTQ5' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCTQ5
< error
| 1054 42S22 Unknown column 'DISTINCTQ5' in 'field list'
> exec ^
: string
| SELECT DISTINCTQ5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTR5
< error
| 1054 42S22 Unknown column 'DISTINCTR5' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCTR5
< error
| 1054 42S22 Unknown column 'DISTINCTR5' in 'field list'
> exec ^
: string
| SELECT DISTINCTR5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTS5
< error
| 1054 42S22 Unknown column 'DISTINCTS5' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCTS5
< error
| 1054 42S22 Unknown column 'DISTINCTS5' in 'field list'
> exec ^
: string
| SELECT DISTINCTS5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTT5
< error
| 1054 42S22 Unknown column 'DISTINCTT5' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCTT5
< error
| 1054 42S22 Unknown column 'DISTINCTT5' in 'field list'
> exec ^
: string
| SELECT DISTINCTT5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTU5
< error
| 1054 42S22 Unknown column 'DISTINCTU5' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCTU5
< error
| 1054 42S22 Unknown column 'DISTINCTU5' in 'field list'
> exec ^
: string
| SELECT DISTINCTU5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTV5
< error
| 1054 42S22 Unknown column 'DISTINCTV5' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCTV5
< error
| 1054 42S22 Unknown column 'DISTINCTV5' in 'field list'
> exec ^
: string
| SELECT DISTINCTV5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTW5
< error
| 1054 42S22 Unknown column 'DISTINCTW5' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCTW5
< error
| 1054 42S22 Unknown column 'DISTINCTW5' in 'field list'
> exec ^
: string
| SELECT DISTINCTW5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTX5
< error
| 1054 42S22 Unknown column 'DISTINCTX5' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCTX5
< error
| 1054 42S22 Unknown column 'DISTINCTX5' in 'field list'
> exec ^
: string
| SELECT DISTINCTX5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTY5
< error
| 1054 42S22 Unknown column 'DISTINCTY5' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCTY5
< error
| 1054 42S22 Unknown column 'DISTINCTY5' in 'field list'
> exec ^
: string
| SELECT DISTINCTY5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTZ5
< error
| 1054 42S22 Unknown column 'DISTINCTZ5' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCTZ5
< error
| 1054 42S22 Unknown column 'DISTINCTZ5' in 'field list'
> exec ^
: string
| SELECT DISTINCTZ5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCT[5
< error
| 1064 42000 …near '[5' at line 1
> exec
| SELECT DISTINCT\5
< error
| 1064 42000 …near '\5' at line 1
> exec
| SELECT DISTINCT]5
< error
| 1064 42000 …near ']5' at line 1
> exec
| SELECT DISTINCT^5
< error
| 1064 42000 …near '^5' at line 1
> exec
| SELECT DISTINCT_5
< error
| 1054 42S22 Unknown column 'DISTINCT_5' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCT_5
< error
| 1054 42S22 Unknown column 'DISTINCT_5' in 'field list'
> exec ^
: string
| SELECT DISTINCT_5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCT`5
< error
| 1064 42000 …near '`5' at line 1
> exec
| SELECT DISTINCTa5
< error
| 1054 42S22 Unknown column 'DISTINCTa5' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCTa5
< error
| 1054 42S22 Unknown column 'DISTINCTa5' in 'field list'
> exec ^
: string
| SELECT DISTINCTa5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTb5
< error
| 1054 42S22 Unknown column 'DISTINCTb5' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCTb5
< error
| 1054 42S22 Unknown column 'DISTINCTb5' in 'field list'
> exec ^
: string
| SELECT DISTINCTb5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTc5
< error
| 1054 42S22 Unknown column 'DISTINCTc5' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCTc5
< error
| 1054 42S22 Unknown column 'DISTINCTc5' in 'field list'
> exec ^
: string
| SELECT DISTINCTc5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTd5
< error
| 1054 42S22 Unknown column 'DISTINCTd5' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCTd5
< error
| 1054 42S22 Unknown column 'DISTINCTd5' in 'field list'
> exec ^
: string
| SELECT DISTINCTd5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTe5
< error
| 1054 42S22 Unknown column 'DISTINCTe5' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCTe5
< error
| 1054 42S22 Unknown column 'DISTINCTe5' in 'field list'
> exec ^
: string
| SELECT DISTINCTe5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTf5
< error
| 1054 42S22 Unknown column 'DISTINCTf5' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCTf5
< error
| 1054 42S22 Unknown column 'DISTINCTf5' in 'field list'
> exec ^
: string
| SELECT DISTINCTf5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTg5
< error
| 1054 42S22 Unknown column 'DISTINCTg5' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCTg5
< error
| 1054 42S22 Unknown column 'DISTINCTg5' in 'field list'
> exec ^
: string
| SELECT DISTINCTg5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTh5
< error
| 1054 42S22 Unknown column 'DISTINCTh5' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCTh5
< error
| 1054 42S22 Unknown column 'DISTINCTh5' in 'field list'
> exec ^
: string
| SELECT DISTINCTh5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTi5
< error
| 1054 42S22 Unknown column 'DISTINCTi5' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCTi5
< error
| 1054 42S22 Unknown column 'DISTINCTi5' in 'field list'
> exec ^
: string
| SELECT DISTINCTi5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTj5
< error
| 1054 42S22 Unknown column 'DISTINCTj5' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCTj5
< error
| 1054 42S22 Unknown column 'DISTINCTj5' in 'field list'
> exec ^
: string
| SELECT DISTINCTj5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTk5
< error
| 1054 42S22 Unknown column 'DISTINCTk5' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCTk5
< error
| 1054 42S22 Unknown column 'DISTINCTk5' in 'field list'
> exec ^
: string
| SELECT DISTINCTk5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTl5
< error
| 1054 42S22 Unknown column 'DISTINCTl5' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCTl5
< error
| 1054 42S22 Unknown column 'DISTINCTl5' in 'field list'
> exec ^
: string
| SELECT DISTINCTl5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTm5
< error
| 1054 42S22 Unknown column 'DISTINCTm5' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCTm5
< error
| 1054 42S22 Unknown column 'DISTINCTm5' in 'field list'
> exec ^
: string
| SELECT DISTINCTm5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTn5
< error
| 1054 42S22 Unknown column 'DISTINCTn5' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCTn5
< error
| 1054 42S22 Unknown column 'DISTINCTn5' in 'field list'
> exec ^
: string
| SELECT DISTINCTn5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTo5
< error
| 1054 42S22 Unknown column 'DISTINCTo5' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCTo5
< error
| 1054 42S22 Unknown column 'DISTINCTo5' in 'field list'
> exec ^
: string
| SELECT DISTINCTo5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTp5
< error
| 1054 42S22 Unknown column 'DISTINCTp5' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCTp5
< error
| 1054 42S22 Unknown column 'DISTINCTp5' in 'field list'
> exec ^
: string
| SELECT DISTINCTp5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTq5
< error
| 1054 42S22 Unknown column 'DISTINCTq5' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCTq5
< error
| 1054 42S22 Unknown column 'DISTINCTq5' in 'field list'
> exec ^
: string
| SELECT DISTINCTq5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTr5
< error
| 1054 42S22 Unknown column 'DISTINCTr5' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCTr5
< error
| 1054 42S22 Unknown column 'DISTINCTr5' in 'field list'
> exec ^
: string
| SELECT DISTINCTr5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTs5
< error
| 1054 42S22 Unknown column 'DISTINCTs5' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCTs5
< error
| 1054 42S22 Unknown column 'DISTINCTs5' in 'field list'
> exec ^
: string
| SELECT DISTINCTs5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTt5
< error
| 1054 42S22 Unknown column 'DISTINCTt5' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCTt5
< error
| 1054 42S22 Unknown column 'DISTINCTt5' in 'field list'
> exec ^
: string
| SELECT DISTINCTt5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTu5
< error
| 1054 42S22 Unknown column 'DISTINCTu5' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCTu5
< error
| 1054 42S22 Unknown column 'DISTINCTu5' in 'field list'
> exec ^
: string
| SELECT DISTINCTu5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTv5
< error
| 1054 42S22 Unknown column 'DISTINCTv5' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCTv5
< error
| 1054 42S22 Unknown column 'DISTINCTv5' in 'field list'
> exec ^
: string
| SELECT DISTINCTv5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTw5
< error
| 1054 42S22 Unknown column 'DISTINCTw5' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCTw5
< error
| 1054 42S22 Unknown column 'DISTINCTw5' in 'field list'
> exec ^
: string
| SELECT DISTINCTw5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTx5
< error
| 1054 42S22 Unknown column 'DISTINCTx5' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCTx5
< error
| 1054 42S22 Unknown column 'DISTINCTx5' in 'field list'
> exec ^
: string
| SELECT DISTINCTx5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTy5
< error
| 1054 42S22 Unknown column 'DISTINCTy5' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCTy5
< error
| 1054 42S22 Unknown column 'DISTINCTy5' in 'field list'
> exec ^
: string
| SELECT DISTINCTy5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTz5
< error
| 1054 42S22 Unknown column 'DISTINCTz5' in 'field list'
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| SELECT DISTINCTz5
< error
| 1054 42S22 Unknown column 'DISTINCTz5' in 'field list'
> exec ^
: string
| SELECT DISTINCTz5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCT{5
< error
| 1064 42000 …near '5' at line 1
> exec
| SELECT DISTINCT|5
< error
| 1064 42000 …near '|5' at line 1
> exec
| SELECT DISTINCT}5
< error
| 1064 42000 …near '}5' at line 1
> exec
| SELECT DISTINCT~5
< ok 0 0
> exec
|q "SELECT DISTINCT\x7f5"
< error
|q "1064 42000 …near '\x7f5' at line 1"
