-- pin: default mariadb:11.8.8 sha256:24e76fcec8c003a0362d0dd53f4806e7e79458d7fdeaf47437760e19496f5a9c mariadb-11.8.8

== TestSpaceBytes_Oracle default#1
> exec
|q "SELECT DISTINCT\x005"
< error
| 1064 42000 …near '' at line 1
> exec
|q "SELECT DISTINCT\x015"
< error
| 1064 42000 …near '\00015' at line 1
> exec
|q "SELECT DISTINCT\x025"
< error
| 1064 42000 …near '\00025' at line 1
> exec
|q "SELECT DISTINCT\x035"
< error
| 1064 42000 …near '\00035' at line 1
> exec
|q "SELECT DISTINCT\x045"
< error
| 1064 42000 …near '\00045' at line 1
> exec
|q "SELECT DISTINCT\x055"
< error
| 1064 42000 …near '\00055' at line 1
> exec
|q "SELECT DISTINCT\x065"
< error
| 1064 42000 …near '\00065' at line 1
> exec
|q "SELECT DISTINCT\a5"
< error
| 1064 42000 …near '\00075' at line 1
> exec
|q "SELECT DISTINCT\b5"
< error
| 1064 42000 …near '\00085' at line 1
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
| 1064 42000 …near '\000E5' at line 1
> exec
|q "SELECT DISTINCT\x0f5"
< error
| 1064 42000 …near '\000F5' at line 1
> exec
|q "SELECT DISTINCT\x105"
< error
| 1064 42000 …near '\00105' at line 1
> exec
|q "SELECT DISTINCT\x115"
< error
| 1064 42000 …near '\00115' at line 1
> exec
|q "SELECT DISTINCT\x125"
< error
| 1064 42000 …near '\00125' at line 1
> exec
|q "SELECT DISTINCT\x135"
< error
| 1064 42000 …near '\00135' at line 1
> exec
|q "SELECT DISTINCT\x145"
< error
| 1064 42000 …near '\00145' at line 1
> exec
|q "SELECT DISTINCT\x155"
< error
| 1064 42000 …near '\00155' at line 1
> exec
|q "SELECT DISTINCT\x165"
< error
| 1064 42000 …near '\00165' at line 1
> exec
|q "SELECT DISTINCT\x175"
< error
| 1064 42000 …near '\00175' at line 1
> exec
|q "SELECT DISTINCT\x185"
< error
| 1064 42000 …near '\00185' at line 1
> exec
|q "SELECT DISTINCT\x195"
< error
| 1064 42000 …near '\00195' at line 1
> exec
|q "SELECT DISTINCT\x1a5"
< error
| 1064 42000 …near '\001A5' at line 1
> exec
|q "SELECT DISTINCT\x1b5"
< error
| 1064 42000 …near '\001B5' at line 1
> exec
|q "SELECT DISTINCT\x1c5"
< error
| 1064 42000 …near '\001C5' at line 1
> exec
|q "SELECT DISTINCT\x1d5"
< error
| 1064 42000 …near '\001D5' at line 1
> exec
|q "SELECT DISTINCT\x1e5"
< error
| 1064 42000 …near '\001E5' at line 1
> exec
|q "SELECT DISTINCT\x1f5"
< error
| 1064 42000 …near '\001F5' at line 1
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
| 1054 42S22 Unknown column 'DISTINCT$5' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCT$5
< error
| 1054 42S22 Unknown column 'DISTINCT$5' in 'SELECT'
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
| 1064 42000 …near '5' at line 1
> exec
| SELECT DISTINCT-5
< ok 0 0
> exec
| SELECT DISTINCT.5
< error
| 1109 42S02 Unknown table 'DISTINCT' in SELECT
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCT.5
< error
| 1109 42S02 Unknown table 'DISTINCT' in SELECT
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
| 1054 42S22 Unknown column 'DISTINCT05' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCT05
< error
| 1054 42S22 Unknown column 'DISTINCT05' in 'SELECT'
> exec ^
: string
| SELECT DISTINCT05
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCT15
< error
| 1054 42S22 Unknown column 'DISTINCT15' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCT15
< error
| 1054 42S22 Unknown column 'DISTINCT15' in 'SELECT'
> exec ^
: string
| SELECT DISTINCT15
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCT25
< error
| 1054 42S22 Unknown column 'DISTINCT25' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCT25
< error
| 1054 42S22 Unknown column 'DISTINCT25' in 'SELECT'
> exec ^
: string
| SELECT DISTINCT25
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCT35
< error
| 1054 42S22 Unknown column 'DISTINCT35' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCT35
< error
| 1054 42S22 Unknown column 'DISTINCT35' in 'SELECT'
> exec ^
: string
| SELECT DISTINCT35
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCT45
< error
| 1054 42S22 Unknown column 'DISTINCT45' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCT45
< error
| 1054 42S22 Unknown column 'DISTINCT45' in 'SELECT'
> exec ^
: string
| SELECT DISTINCT45
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCT55
< error
| 1054 42S22 Unknown column 'DISTINCT55' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCT55
< error
| 1054 42S22 Unknown column 'DISTINCT55' in 'SELECT'
> exec ^
: string
| SELECT DISTINCT55
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCT65
< error
| 1054 42S22 Unknown column 'DISTINCT65' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCT65
< error
| 1054 42S22 Unknown column 'DISTINCT65' in 'SELECT'
> exec ^
: string
| SELECT DISTINCT65
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCT75
< error
| 1054 42S22 Unknown column 'DISTINCT75' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCT75
< error
| 1054 42S22 Unknown column 'DISTINCT75' in 'SELECT'
> exec ^
: string
| SELECT DISTINCT75
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCT85
< error
| 1054 42S22 Unknown column 'DISTINCT85' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCT85
< error
| 1054 42S22 Unknown column 'DISTINCT85' in 'SELECT'
> exec ^
: string
| SELECT DISTINCT85
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCT95
< error
| 1054 42S22 Unknown column 'DISTINCT95' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCT95
< error
| 1054 42S22 Unknown column 'DISTINCT95' in 'SELECT'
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
| 1054 42S22 Unknown column 'DISTINCTA5' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCTA5
< error
| 1054 42S22 Unknown column 'DISTINCTA5' in 'SELECT'
> exec ^
: string
| SELECT DISTINCTA5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTB5
< error
| 1054 42S22 Unknown column 'DISTINCTB5' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCTB5
< error
| 1054 42S22 Unknown column 'DISTINCTB5' in 'SELECT'
> exec ^
: string
| SELECT DISTINCTB5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTC5
< error
| 1054 42S22 Unknown column 'DISTINCTC5' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCTC5
< error
| 1054 42S22 Unknown column 'DISTINCTC5' in 'SELECT'
> exec ^
: string
| SELECT DISTINCTC5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTD5
< error
| 1054 42S22 Unknown column 'DISTINCTD5' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCTD5
< error
| 1054 42S22 Unknown column 'DISTINCTD5' in 'SELECT'
> exec ^
: string
| SELECT DISTINCTD5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTE5
< error
| 1054 42S22 Unknown column 'DISTINCTE5' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCTE5
< error
| 1054 42S22 Unknown column 'DISTINCTE5' in 'SELECT'
> exec ^
: string
| SELECT DISTINCTE5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTF5
< error
| 1054 42S22 Unknown column 'DISTINCTF5' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCTF5
< error
| 1054 42S22 Unknown column 'DISTINCTF5' in 'SELECT'
> exec ^
: string
| SELECT DISTINCTF5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTG5
< error
| 1054 42S22 Unknown column 'DISTINCTG5' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCTG5
< error
| 1054 42S22 Unknown column 'DISTINCTG5' in 'SELECT'
> exec ^
: string
| SELECT DISTINCTG5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTH5
< error
| 1054 42S22 Unknown column 'DISTINCTH5' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCTH5
< error
| 1054 42S22 Unknown column 'DISTINCTH5' in 'SELECT'
> exec ^
: string
| SELECT DISTINCTH5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTI5
< error
| 1054 42S22 Unknown column 'DISTINCTI5' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCTI5
< error
| 1054 42S22 Unknown column 'DISTINCTI5' in 'SELECT'
> exec ^
: string
| SELECT DISTINCTI5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTJ5
< error
| 1054 42S22 Unknown column 'DISTINCTJ5' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCTJ5
< error
| 1054 42S22 Unknown column 'DISTINCTJ5' in 'SELECT'
> exec ^
: string
| SELECT DISTINCTJ5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTK5
< error
| 1054 42S22 Unknown column 'DISTINCTK5' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCTK5
< error
| 1054 42S22 Unknown column 'DISTINCTK5' in 'SELECT'
> exec ^
: string
| SELECT DISTINCTK5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTL5
< error
| 1054 42S22 Unknown column 'DISTINCTL5' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCTL5
< error
| 1054 42S22 Unknown column 'DISTINCTL5' in 'SELECT'
> exec ^
: string
| SELECT DISTINCTL5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTM5
< error
| 1054 42S22 Unknown column 'DISTINCTM5' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCTM5
< error
| 1054 42S22 Unknown column 'DISTINCTM5' in 'SELECT'
> exec ^
: string
| SELECT DISTINCTM5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTN5
< error
| 1054 42S22 Unknown column 'DISTINCTN5' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCTN5
< error
| 1054 42S22 Unknown column 'DISTINCTN5' in 'SELECT'
> exec ^
: string
| SELECT DISTINCTN5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTO5
< error
| 1054 42S22 Unknown column 'DISTINCTO5' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCTO5
< error
| 1054 42S22 Unknown column 'DISTINCTO5' in 'SELECT'
> exec ^
: string
| SELECT DISTINCTO5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTP5
< error
| 1054 42S22 Unknown column 'DISTINCTP5' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCTP5
< error
| 1054 42S22 Unknown column 'DISTINCTP5' in 'SELECT'
> exec ^
: string
| SELECT DISTINCTP5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTQ5
< error
| 1054 42S22 Unknown column 'DISTINCTQ5' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCTQ5
< error
| 1054 42S22 Unknown column 'DISTINCTQ5' in 'SELECT'
> exec ^
: string
| SELECT DISTINCTQ5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTR5
< error
| 1054 42S22 Unknown column 'DISTINCTR5' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCTR5
< error
| 1054 42S22 Unknown column 'DISTINCTR5' in 'SELECT'
> exec ^
: string
| SELECT DISTINCTR5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTS5
< error
| 1054 42S22 Unknown column 'DISTINCTS5' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCTS5
< error
| 1054 42S22 Unknown column 'DISTINCTS5' in 'SELECT'
> exec ^
: string
| SELECT DISTINCTS5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTT5
< error
| 1054 42S22 Unknown column 'DISTINCTT5' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCTT5
< error
| 1054 42S22 Unknown column 'DISTINCTT5' in 'SELECT'
> exec ^
: string
| SELECT DISTINCTT5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTU5
< error
| 1054 42S22 Unknown column 'DISTINCTU5' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCTU5
< error
| 1054 42S22 Unknown column 'DISTINCTU5' in 'SELECT'
> exec ^
: string
| SELECT DISTINCTU5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTV5
< error
| 1054 42S22 Unknown column 'DISTINCTV5' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCTV5
< error
| 1054 42S22 Unknown column 'DISTINCTV5' in 'SELECT'
> exec ^
: string
| SELECT DISTINCTV5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTW5
< error
| 1054 42S22 Unknown column 'DISTINCTW5' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCTW5
< error
| 1054 42S22 Unknown column 'DISTINCTW5' in 'SELECT'
> exec ^
: string
| SELECT DISTINCTW5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTX5
< error
| 1054 42S22 Unknown column 'DISTINCTX5' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCTX5
< error
| 1054 42S22 Unknown column 'DISTINCTX5' in 'SELECT'
> exec ^
: string
| SELECT DISTINCTX5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTY5
< error
| 1054 42S22 Unknown column 'DISTINCTY5' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCTY5
< error
| 1054 42S22 Unknown column 'DISTINCTY5' in 'SELECT'
> exec ^
: string
| SELECT DISTINCTY5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTZ5
< error
| 1054 42S22 Unknown column 'DISTINCTZ5' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCTZ5
< error
| 1054 42S22 Unknown column 'DISTINCTZ5' in 'SELECT'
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
| 1054 42S22 Unknown column 'DISTINCT_5' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCT_5
< error
| 1054 42S22 Unknown column 'DISTINCT_5' in 'SELECT'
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
| 1054 42S22 Unknown column 'DISTINCTa5' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCTa5
< error
| 1054 42S22 Unknown column 'DISTINCTa5' in 'SELECT'
> exec ^
: string
| SELECT DISTINCTa5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTb5
< error
| 1054 42S22 Unknown column 'DISTINCTb5' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCTb5
< error
| 1054 42S22 Unknown column 'DISTINCTb5' in 'SELECT'
> exec ^
: string
| SELECT DISTINCTb5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTc5
< error
| 1054 42S22 Unknown column 'DISTINCTc5' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCTc5
< error
| 1054 42S22 Unknown column 'DISTINCTc5' in 'SELECT'
> exec ^
: string
| SELECT DISTINCTc5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTd5
< error
| 1054 42S22 Unknown column 'DISTINCTd5' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCTd5
< error
| 1054 42S22 Unknown column 'DISTINCTd5' in 'SELECT'
> exec ^
: string
| SELECT DISTINCTd5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTe5
< error
| 1054 42S22 Unknown column 'DISTINCTe5' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCTe5
< error
| 1054 42S22 Unknown column 'DISTINCTe5' in 'SELECT'
> exec ^
: string
| SELECT DISTINCTe5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTf5
< error
| 1054 42S22 Unknown column 'DISTINCTf5' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCTf5
< error
| 1054 42S22 Unknown column 'DISTINCTf5' in 'SELECT'
> exec ^
: string
| SELECT DISTINCTf5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTg5
< error
| 1054 42S22 Unknown column 'DISTINCTg5' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCTg5
< error
| 1054 42S22 Unknown column 'DISTINCTg5' in 'SELECT'
> exec ^
: string
| SELECT DISTINCTg5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTh5
< error
| 1054 42S22 Unknown column 'DISTINCTh5' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCTh5
< error
| 1054 42S22 Unknown column 'DISTINCTh5' in 'SELECT'
> exec ^
: string
| SELECT DISTINCTh5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTi5
< error
| 1054 42S22 Unknown column 'DISTINCTi5' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCTi5
< error
| 1054 42S22 Unknown column 'DISTINCTi5' in 'SELECT'
> exec ^
: string
| SELECT DISTINCTi5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTj5
< error
| 1054 42S22 Unknown column 'DISTINCTj5' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCTj5
< error
| 1054 42S22 Unknown column 'DISTINCTj5' in 'SELECT'
> exec ^
: string
| SELECT DISTINCTj5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTk5
< error
| 1054 42S22 Unknown column 'DISTINCTk5' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCTk5
< error
| 1054 42S22 Unknown column 'DISTINCTk5' in 'SELECT'
> exec ^
: string
| SELECT DISTINCTk5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTl5
< error
| 1054 42S22 Unknown column 'DISTINCTl5' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCTl5
< error
| 1054 42S22 Unknown column 'DISTINCTl5' in 'SELECT'
> exec ^
: string
| SELECT DISTINCTl5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTm5
< error
| 1054 42S22 Unknown column 'DISTINCTm5' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCTm5
< error
| 1054 42S22 Unknown column 'DISTINCTm5' in 'SELECT'
> exec ^
: string
| SELECT DISTINCTm5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTn5
< error
| 1054 42S22 Unknown column 'DISTINCTn5' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCTn5
< error
| 1054 42S22 Unknown column 'DISTINCTn5' in 'SELECT'
> exec ^
: string
| SELECT DISTINCTn5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTo5
< error
| 1054 42S22 Unknown column 'DISTINCTo5' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCTo5
< error
| 1054 42S22 Unknown column 'DISTINCTo5' in 'SELECT'
> exec ^
: string
| SELECT DISTINCTo5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTp5
< error
| 1054 42S22 Unknown column 'DISTINCTp5' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCTp5
< error
| 1054 42S22 Unknown column 'DISTINCTp5' in 'SELECT'
> exec ^
: string
| SELECT DISTINCTp5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTq5
< error
| 1054 42S22 Unknown column 'DISTINCTq5' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCTq5
< error
| 1054 42S22 Unknown column 'DISTINCTq5' in 'SELECT'
> exec ^
: string
| SELECT DISTINCTq5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTr5
< error
| 1054 42S22 Unknown column 'DISTINCTr5' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCTr5
< error
| 1054 42S22 Unknown column 'DISTINCTr5' in 'SELECT'
> exec ^
: string
| SELECT DISTINCTr5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTs5
< error
| 1054 42S22 Unknown column 'DISTINCTs5' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCTs5
< error
| 1054 42S22 Unknown column 'DISTINCTs5' in 'SELECT'
> exec ^
: string
| SELECT DISTINCTs5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTt5
< error
| 1054 42S22 Unknown column 'DISTINCTt5' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCTt5
< error
| 1054 42S22 Unknown column 'DISTINCTt5' in 'SELECT'
> exec ^
: string
| SELECT DISTINCTt5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTu5
< error
| 1054 42S22 Unknown column 'DISTINCTu5' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCTu5
< error
| 1054 42S22 Unknown column 'DISTINCTu5' in 'SELECT'
> exec ^
: string
| SELECT DISTINCTu5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTv5
< error
| 1054 42S22 Unknown column 'DISTINCTv5' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCTv5
< error
| 1054 42S22 Unknown column 'DISTINCTv5' in 'SELECT'
> exec ^
: string
| SELECT DISTINCTv5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTw5
< error
| 1054 42S22 Unknown column 'DISTINCTw5' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCTw5
< error
| 1054 42S22 Unknown column 'DISTINCTw5' in 'SELECT'
> exec ^
: string
| SELECT DISTINCTw5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTx5
< error
| 1054 42S22 Unknown column 'DISTINCTx5' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCTx5
< error
| 1054 42S22 Unknown column 'DISTINCTx5' in 'SELECT'
> exec ^
: string
| SELECT DISTINCTx5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTy5
< error
| 1054 42S22 Unknown column 'DISTINCTy5' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCTy5
< error
| 1054 42S22 Unknown column 'DISTINCTy5' in 'SELECT'
> exec ^
: string
| SELECT DISTINCTy5
| ; SELECT FROM
< error
| 1064 42000 …near 'SELECT FROM' at line 2
> exec
| SELECT DISTINCTz5
< error
| 1054 42S22 Unknown column 'DISTINCTz5' in 'SELECT'
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| SELECT DISTINCTz5
< error
| 1054 42S22 Unknown column 'DISTINCTz5' in 'SELECT'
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
| 1064 42000 …near '\007F5' at line 1
> exec
|q "SELECT DISTINCT\x805"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\x815"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\x825"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\x835"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\x845"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\x855"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\x865"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\x875"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\x885"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\x895"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\x8a5"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\x8b5"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\x8c5"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\x8d5"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\x8e5"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\x8f5"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\x905"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\x915"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\x925"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\x935"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\x945"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\x955"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\x965"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\x975"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\x985"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\x995"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\x9a5"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\x9b5"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\x9c5"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\x9d5"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\x9e5"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\x9f5"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xa05"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xa15"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xa25"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xa35"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xa45"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xa55"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xa65"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xa75"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xa85"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xa95"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xaa5"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xab5"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xac5"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xad5"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xae5"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xaf5"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xb05"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xb15"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xb25"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xb35"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xb45"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xb55"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xb65"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xb75"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xb85"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xb95"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xba5"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xbb5"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xbc5"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xbd5"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xbe5"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xbf5"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xc05"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xc15"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xc25"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xc35"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xc45"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xc55"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xc65"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xc75"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xc85"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xc95"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xca5"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xcb5"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xcc5"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xcd5"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xce5"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xcf5"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xd05"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xd15"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xd25"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xd35"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xd45"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xd55"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xd65"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xd75"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xd85"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xd95"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xda5"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xdb5"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xdc5"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xdd5"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xde5"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xdf5"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xe05"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xe15"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xe25"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xe35"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xe45"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xe55"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xe65"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xe75"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xe85"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xe95"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xea5"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xeb5"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xec5"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xed5"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xee5"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xef5"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xf05"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xf15"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xf25"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xf35"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xf45"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xf55"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xf65"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xf75"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xf85"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xf95"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xfa5"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xfb5"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xfc5"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xfd5"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xfe5"
< error
| 1064 42000 …near '?5' at line 1
> exec
|q "SELECT DISTINCT\xff5"
< error
| 1064 42000 …near '?5' at line 1
