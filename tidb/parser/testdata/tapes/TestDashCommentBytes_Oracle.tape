-- pin: default pingcap/tidb:v8.5.5 sha256:f2178ff6cd26f190c64a92cf867148ec6ee6fa31e214cc402bfbbb6bf5f70f26 v8.5.5

== TestDashCommentBytes_Oracle default#1
> exec
|q "SELECT 5 --\x00 ; ' \n+1"
< error
|q "1064 42000 …line 1 column 11 near \"\x00 ; ' \n+1\" "
> exec
|q "SELECT 5 /*! --\x00 */ ; ' \n+1 */"
< error
|q "1064 42000 …line 1 column 15 near \"\x00 */ ; ' \n+1 */\" "
> exec
|q "SELECT 5 --\x01 ; ' \n+1"
< error
|q "1064 42000 …line 1 column 11 near \"\x01 ; ' \n+1\" "
> exec
|q "SELECT 5 /*! --\x01 */ ; ' \n+1 */"
< error
|q "1064 42000 …line 1 column 15 near \"\x01 */ ; ' \n+1 */\" "
> exec
|q "SELECT 5 --\x02 ; ' \n+1"
< error
|q "1064 42000 …line 1 column 11 near \"\x02 ; ' \n+1\" "
> exec
|q "SELECT 5 /*! --\x02 */ ; ' \n+1 */"
< error
|q "1064 42000 …line 1 column 15 near \"\x02 */ ; ' \n+1 */\" "
> exec
|q "SELECT 5 --\x03 ; ' \n+1"
< error
|q "1064 42000 …line 1 column 11 near \"\x03 ; ' \n+1\" "
> exec
|q "SELECT 5 /*! --\x03 */ ; ' \n+1 */"
< error
|q "1064 42000 …line 1 column 15 near \"\x03 */ ; ' \n+1 */\" "
> exec
|q "SELECT 5 --\x04 ; ' \n+1"
< error
|q "1064 42000 …line 1 column 11 near \"\x04 ; ' \n+1\" "
> exec
|q "SELECT 5 /*! --\x04 */ ; ' \n+1 */"
< error
|q "1064 42000 …line 1 column 15 near \"\x04 */ ; ' \n+1 */\" "
> exec
|q "SELECT 5 --\x05 ; ' \n+1"
< error
|q "1064 42000 …line 1 column 11 near \"\x05 ; ' \n+1\" "
> exec
|q "SELECT 5 /*! --\x05 */ ; ' \n+1 */"
< error
|q "1064 42000 …line 1 column 15 near \"\x05 */ ; ' \n+1 */\" "
> exec
|q "SELECT 5 --\x06 ; ' \n+1"
< error
|q "1064 42000 …line 1 column 11 near \"\x06 ; ' \n+1\" "
> exec
|q "SELECT 5 /*! --\x06 */ ; ' \n+1 */"
< error
|q "1064 42000 …line 1 column 15 near \"\x06 */ ; ' \n+1 */\" "
> exec
|q "SELECT 5 --\a ; ' \n+1"
< error
|q "1064 42000 …line 1 column 11 near \"\a ; ' \n+1\" "
> exec
|q "SELECT 5 /*! --\a */ ; ' \n+1 */"
< error
|q "1064 42000 …line 1 column 15 near \"\a */ ; ' \n+1 */\" "
> exec
|q "SELECT 5 --\b ; ' \n+1"
< error
|q "1064 42000 …line 1 column 11 near \"\b ; ' \n+1\" "
> exec
|q "SELECT 5 /*! --\b */ ; ' \n+1 */"
< error
|q "1064 42000 …line 1 column 15 near \"\b */ ; ' \n+1 */\" "
> exec
| SELECT 5 --	 ; ' 
| +1
< ok 0 0
> exec
| SELECT 5 /*! --	 */ ; ' 
| +1 */
< ok 0 0
> exec
| SELECT 5 --
|  ; ' 
| +1
< error
| 1064 42000 …line 3 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --
|  */ ; ' 
| +1 */
< error
| 1064 42000 …line 3 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\v ; ' \n+1"
< ok 0 0
> exec
|q "SELECT 5 /*! --\v */ ; ' \n+1 */"
< ok 0 0
> exec
|q "SELECT 5 --\f ; ' \n+1"
< ok 0 0
> exec
|q "SELECT 5 /*! --\f */ ; ' \n+1 */"
< ok 0 0
> exec
|q "SELECT 5 --\r ; ' \n+1"
< ok 0 0
> exec
|q "SELECT 5 /*! --\r */ ; ' \n+1 */"
< ok 0 0
> exec
|q "SELECT 5 --\x0e ; ' \n+1"
< error
|q "1064 42000 …line 1 column 11 near \"\x0e ; ' \n+1\" "
> exec
|q "SELECT 5 /*! --\x0e */ ; ' \n+1 */"
< error
|q "1064 42000 …line 1 column 15 near \"\x0e */ ; ' \n+1 */\" "
> exec
|q "SELECT 5 --\x0f ; ' \n+1"
< error
|q "1064 42000 …line 1 column 11 near \"\x0f ; ' \n+1\" "
> exec
|q "SELECT 5 /*! --\x0f */ ; ' \n+1 */"
< error
|q "1064 42000 …line 1 column 15 near \"\x0f */ ; ' \n+1 */\" "
> exec
|q "SELECT 5 --\x10 ; ' \n+1"
< error
|q "1064 42000 …line 1 column 11 near \"\x10 ; ' \n+1\" "
> exec
|q "SELECT 5 /*! --\x10 */ ; ' \n+1 */"
< error
|q "1064 42000 …line 1 column 15 near \"\x10 */ ; ' \n+1 */\" "
> exec
|q "SELECT 5 --\x11 ; ' \n+1"
< error
|q "1064 42000 …line 1 column 11 near \"\x11 ; ' \n+1\" "
> exec
|q "SELECT 5 /*! --\x11 */ ; ' \n+1 */"
< error
|q "1064 42000 …line 1 column 15 near \"\x11 */ ; ' \n+1 */\" "
> exec
|q "SELECT 5 --\x12 ; ' \n+1"
< error
|q "1064 42000 …line 1 column 11 near \"\x12 ; ' \n+1\" "
> exec
|q "SELECT 5 /*! --\x12 */ ; ' \n+1 */"
< error
|q "1064 42000 …line 1 column 15 near \"\x12 */ ; ' \n+1 */\" "
> exec
|q "SELECT 5 --\x13 ; ' \n+1"
< error
|q "1064 42000 …line 1 column 11 near \"\x13 ; ' \n+1\" "
> exec
|q "SELECT 5 /*! --\x13 */ ; ' \n+1 */"
< error
|q "1064 42000 …line 1 column 15 near \"\x13 */ ; ' \n+1 */\" "
> exec
|q "SELECT 5 --\x14 ; ' \n+1"
< error
|q "1064 42000 …line 1 column 11 near \"\x14 ; ' \n+1\" "
> exec
|q "SELECT 5 /*! --\x14 */ ; ' \n+1 */"
< error
|q "1064 42000 …line 1 column 15 near \"\x14 */ ; ' \n+1 */\" "
> exec
|q "SELECT 5 --\x15 ; ' \n+1"
< error
|q "1064 42000 …line 1 column 11 near \"\x15 ; ' \n+1\" "
> exec
|q "SELECT 5 /*! --\x15 */ ; ' \n+1 */"
< error
|q "1064 42000 …line 1 column 15 near \"\x15 */ ; ' \n+1 */\" "
> exec
|q "SELECT 5 --\x16 ; ' \n+1"
< error
|q "1064 42000 …line 1 column 11 near \"\x16 ; ' \n+1\" "
> exec
|q "SELECT 5 /*! --\x16 */ ; ' \n+1 */"
< error
|q "1064 42000 …line 1 column 15 near \"\x16 */ ; ' \n+1 */\" "
> exec
|q "SELECT 5 --\x17 ; ' \n+1"
< error
|q "1064 42000 …line 1 column 11 near \"\x17 ; ' \n+1\" "
> exec
|q "SELECT 5 /*! --\x17 */ ; ' \n+1 */"
< error
|q "1064 42000 …line 1 column 15 near \"\x17 */ ; ' \n+1 */\" "
> exec
|q "SELECT 5 --\x18 ; ' \n+1"
< error
|q "1064 42000 …line 1 column 11 near \"\x18 ; ' \n+1\" "
> exec
|q "SELECT 5 /*! --\x18 */ ; ' \n+1 */"
< error
|q "1064 42000 …line 1 column 15 near \"\x18 */ ; ' \n+1 */\" "
> exec
|q "SELECT 5 --\x19 ; ' \n+1"
< error
|q "1064 42000 …line 1 column 11 near \"\x19 ; ' \n+1\" "
> exec
|q "SELECT 5 /*! --\x19 */ ; ' \n+1 */"
< error
|q "1064 42000 …line 1 column 15 near \"\x19 */ ; ' \n+1 */\" "
> exec
|q "SELECT 5 --\x1a ; ' \n+1"
< error
|q "1064 42000 …line 1 column 11 near \"\x1a ; ' \n+1\" "
> exec
|q "SELECT 5 /*! --\x1a */ ; ' \n+1 */"
< error
|q "1064 42000 …line 1 column 15 near \"\x1a */ ; ' \n+1 */\" "
> exec
|q "SELECT 5 --\x1b ; ' \n+1"
< error
|q "1064 42000 …line 1 column 11 near \"\x1b ; ' \n+1\" "
> exec
|q "SELECT 5 /*! --\x1b */ ; ' \n+1 */"
< error
|q "1064 42000 …line 1 column 15 near \"\x1b */ ; ' \n+1 */\" "
> exec
|q "SELECT 5 --\x1c ; ' \n+1"
< error
|q "1064 42000 …line 1 column 11 near \"\x1c ; ' \n+1\" "
> exec
|q "SELECT 5 /*! --\x1c */ ; ' \n+1 */"
< error
|q "1064 42000 …line 1 column 15 near \"\x1c */ ; ' \n+1 */\" "
> exec
|q "SELECT 5 --\x1d ; ' \n+1"
< error
|q "1064 42000 …line 1 column 11 near \"\x1d ; ' \n+1\" "
> exec
|q "SELECT 5 /*! --\x1d */ ; ' \n+1 */"
< error
|q "1064 42000 …line 1 column 15 near \"\x1d */ ; ' \n+1 */\" "
> exec
|q "SELECT 5 --\x1e ; ' \n+1"
< error
|q "1064 42000 …line 1 column 11 near \"\x1e ; ' \n+1\" "
> exec
|q "SELECT 5 /*! --\x1e */ ; ' \n+1 */"
< error
|q "1064 42000 …line 1 column 15 near \"\x1e */ ; ' \n+1 */\" "
> exec
|q "SELECT 5 --\x1f ; ' \n+1"
< error
|q "1064 42000 …line 1 column 11 near \"\x1f ; ' \n+1\" "
> exec
|q "SELECT 5 /*! --\x1f */ ; ' \n+1 */"
< error
|q "1064 42000 …line 1 column 15 near \"\x1f */ ; ' \n+1 */\" "
> exec
| SELECT 5 --  ; ' 
| +1
< ok 0 0
> exec
| SELECT 5 /*! --  */ ; ' 
| +1 */
< ok 0 0
> exec
| SELECT 5 --! ; ' 
| +1
< error
| 1064 42000 …line 1 column 14 near "; ' 
| +1" 
> exec
| SELECT 5 /*! --! */ ; ' 
| +1 */
< error
| 1064 42000 …line 1 column 21 near "; ' 
| +1 */" 
> exec
| SELECT 5 --" ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "" ; ' 
| +1" 
> exec
| SELECT 5 /*! --" */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "" */ ; ' 
| +1 */" 
> exec
| SELECT 5 --# ; ' 
| +1
< ok 0 0
> exec
| SELECT 5 /*! --# */ ; ' 
| +1 */
< ok 0 0
> exec
| SELECT 5 --$ ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --$ */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --% ; ' 
| +1
< error
| 1064 42000 …line 1 column 12 near "% ; ' 
| +1" 
> exec
| SELECT 5 /*! --% */ ; ' 
| +1 */
< error
| 1064 42000 …line 1 column 16 near "% */ ; ' 
| +1 */" 
> exec
| SELECT 5 --& ; ' 
| +1
< error
| 1064 42000 …line 1 column 12 near "& ; ' 
| +1" 
> exec
| SELECT 5 /*! --& */ ; ' 
| +1 */
< error
| 1064 42000 …line 1 column 16 near "& */ ; ' 
| +1 */" 
> exec
| SELECT 5 --' ; ' 
| +1
< ok 0 0
> exec
| SELECT 5 /*! --' */ ; ' 
| +1 */
< ok 0 0
> exec
| SELECT 5 --( ; ' 
| +1
< error
| 1064 42000 …line 1 column 14 near "; ' 
| +1" 
> exec
| SELECT 5 /*! --( */ ; ' 
| +1 */
< error
| 1064 42000 …line 1 column 21 near "; ' 
| +1 */" 
> exec
| SELECT 5 --) ; ' 
| +1
< error
| 1064 42000 …line 1 column 12 near ") ; ' 
| +1" 
> exec
| SELECT 5 /*! --) */ ; ' 
| +1 */
< error
| 1064 42000 …line 1 column 16 near ") */ ; ' 
| +1 */" 
> exec
| SELECT 5 --* ; ' 
| +1
< error
| 1064 42000 …line 1 column 12 near "* ; ' 
| +1" 
> exec
| SELECT 5 /*! --* */ ; ' 
| +1 */
< error
| 1064 42000 …line 1 column 16 near "* */ ; ' 
| +1 */" 
> exec
| SELECT 5 --+ ; ' 
| +1
< error
| 1064 42000 …line 1 column 14 near "; ' 
| +1" 
> exec
| SELECT 5 /*! --+ */ ; ' 
| +1 */
< error
| 1064 42000 …line 1 column 21 near "; ' 
| +1 */" 
> exec
| SELECT 5 --, ; ' 
| +1
< error
| 1064 42000 …line 1 column 12 near ", ; ' 
| +1" 
> exec
| SELECT 5 /*! --, */ ; ' 
| +1 */
< error
| 1064 42000 …line 1 column 16 near ", */ ; ' 
| +1 */" 
> exec
| SELECT 5 --- ; ' 
| +1
< ok 0 0
> exec
| SELECT 5 /*! --- */ ; ' 
| +1 */
< ok 0 0
> exec
| SELECT 5 --. ; ' 
| +1
< error
| 1064 42000 …line 1 column 12 near ". ; ' 
| +1" 
> exec
| SELECT 5 /*! --. */ ; ' 
| +1 */
< error
| 1064 42000 …line 1 column 16 near ". */ ; ' 
| +1 */" 
> exec
| SELECT 5 --/ ; ' 
| +1
< error
| 1064 42000 …line 1 column 12 near "/ ; ' 
| +1" 
> exec
| SELECT 5 /*! --/ */ ; ' 
| +1 */
< error
| 1064 42000 …line 1 column 16 near "/ */ ; ' 
| +1 */" 
> exec
| SELECT 5 --0 ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --0 */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --1 ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --1 */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --2 ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --2 */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --3 ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --3 */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --4 ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --4 */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --5 ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --5 */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --6 ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --6 */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --7 ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --7 */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --8 ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --8 */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --9 ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --9 */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --: ; ' 
| +1
< error
| 1064 42000 …line 1 column 12 near ": ; ' 
| +1" 
> exec
| SELECT 5 /*! --: */ ; ' 
| +1 */
< error
| 1064 42000 …line 1 column 16 near ": */ ; ' 
| +1 */" 
> exec
| SELECT 5 --; ; ' 
| +1
< error
| 1064 42000 …line 1 column 12 near "; ; ' 
| +1" 
> exec
| SELECT 5 /*! --; */ ; ' 
| +1 */
< error
| 1064 42000 …line 1 column 16 near "; */ ; ' 
| +1 */" 
> exec
| SELECT 5 --< ; ' 
| +1
< error
| 1064 42000 …line 1 column 12 near "< ; ' 
| +1" 
> exec
| SELECT 5 /*! --< */ ; ' 
| +1 */
< error
| 1064 42000 …line 1 column 16 near "< */ ; ' 
| +1 */" 
> exec
| SELECT 5 --= ; ' 
| +1
< error
| 1064 42000 …line 1 column 12 near "= ; ' 
| +1" 
> exec
| SELECT 5 /*! --= */ ; ' 
| +1 */
< error
| 1064 42000 …line 1 column 16 near "= */ ; ' 
| +1 */" 
> exec
| SELECT 5 --> ; ' 
| +1
< error
| 1064 42000 …line 1 column 12 near "-> ; ' 
| +1" 
> exec
| SELECT 5 /*! --> */ ; ' 
| +1 */
< error
| 1064 42000 …line 1 column 16 near "-> */ ; ' 
| +1 */" 
> exec
| SELECT 5 --? ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --? */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --@ ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --@ */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --A ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --A */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --B ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --B */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --C ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --C */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --D ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --D */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --E ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --E */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --F ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --F */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --G ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --G */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --H ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --H */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --I ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --I */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --J ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --J */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --K ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --K */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --L ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --L */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --M ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --M */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --N ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --N */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --O ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --O */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --P ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --P */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --Q ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --Q */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --R ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --R */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --S ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --S */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --T ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --T */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --U ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --U */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --V ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --V */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --W ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --W */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --X ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --X */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --Y ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --Y */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --Z ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --Z */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --[ ; ' 
| +1
< error
| 1064 42000 …line 1 column 12 near "[ ; ' 
| +1" 
> exec
| SELECT 5 /*! --[ */ ; ' 
| +1 */
< error
| 1064 42000 …line 1 column 16 near "[ */ ; ' 
| +1 */" 
> exec
| SELECT 5 --\ ; ' 
| +1
< error
| 1064 42000 …line 1 column 12 near "\ ; ' 
| +1" 
> exec
| SELECT 5 /*! --\ */ ; ' 
| +1 */
< error
| 1064 42000 …line 1 column 16 near "\ */ ; ' 
| +1 */" 
> exec
| SELECT 5 --] ; ' 
| +1
< error
| 1064 42000 …line 1 column 12 near "] ; ' 
| +1" 
> exec
| SELECT 5 /*! --] */ ; ' 
| +1 */
< error
| 1064 42000 …line 1 column 16 near "] */ ; ' 
| +1 */" 
> exec
| SELECT 5 --^ ; ' 
| +1
< error
| 1064 42000 …line 1 column 12 near "^ ; ' 
| +1" 
> exec
| SELECT 5 /*! --^ */ ; ' 
| +1 */
< error
| 1064 42000 …line 1 column 16 near "^ */ ; ' 
| +1 */" 
> exec
| SELECT 5 --_ ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --_ */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --` ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "` ; ' 
| +1" 
> exec
| SELECT 5 /*! --` */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "` */ ; ' 
| +1 */" 
> exec
| SELECT 5 --a ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --a */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --b ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --b */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --c ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --c */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --d ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --d */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --e ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --e */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --f ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --f */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --g ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --g */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --h ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --h */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --i ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --i */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --j ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --j */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --k ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --k */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --l ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --l */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --m ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --m */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --n ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --n */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --o ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --o */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --p ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --p */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --q ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --q */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --r ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --r */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --s ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --s */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --t ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --t */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --u ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --u */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --v ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --v */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --w ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --w */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --x ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --x */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --y ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --y */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --z ; ' 
| +1
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
| SELECT 5 /*! --z */ ; ' 
| +1 */
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
| SELECT 5 --{ ; ' 
| +1
< error
| 1064 42000 …line 1 column 14 near "; ' 
| +1" 
> exec
| SELECT 5 /*! --{ */ ; ' 
| +1 */
< error
| 1064 42000 …line 1 column 21 near "; ' 
| +1 */" 
> exec
| SELECT 5 --| ; ' 
| +1
< error
| 1064 42000 …line 1 column 12 near "| ; ' 
| +1" 
> exec
| SELECT 5 /*! --| */ ; ' 
| +1 */
< error
| 1064 42000 …line 1 column 16 near "| */ ; ' 
| +1 */" 
> exec
| SELECT 5 --} ; ' 
| +1
< error
| 1064 42000 …line 1 column 12 near "} ; ' 
| +1" 
> exec
| SELECT 5 /*! --} */ ; ' 
| +1 */
< error
| 1064 42000 …line 1 column 16 near "} */ ; ' 
| +1 */" 
> exec
| SELECT 5 --~ ; ' 
| +1
< error
| 1064 42000 …line 1 column 14 near "; ' 
| +1" 
> exec
| SELECT 5 /*! --~ */ ; ' 
| +1 */
< error
| 1064 42000 …line 1 column 21 near "; ' 
| +1 */" 
> exec
|q "SELECT 5 --\x7f ; ' \n+1"
< error
|q "1064 42000 …line 1 column 11 near \"\x7f ; ' \n+1\" "
> exec
|q "SELECT 5 /*! --\x7f */ ; ' \n+1 */"
< error
|q "1064 42000 …line 1 column 15 near \"\x7f */ ; ' \n+1 */\" "
> exec
|q "SELECT 5 --\x80 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\x80 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\x81 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\x81 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\x82 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\x82 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\x83 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\x83 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\x84 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\x84 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\x85 ; ' \n+1"
< ok 0 0
> exec
|q "SELECT 5 /*! --\x85 */ ; ' \n+1 */"
< ok 0 0
> exec
|q "SELECT 5 --\x86 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\x86 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\x87 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\x87 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\x88 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\x88 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\x89 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\x89 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\x8a ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\x8a */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\x8b ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\x8b */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\x8c ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\x8c */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\x8d ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\x8d */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\x8e ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\x8e */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\x8f ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\x8f */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\x90 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\x90 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\x91 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\x91 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\x92 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\x92 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\x93 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\x93 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\x94 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\x94 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\x95 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\x95 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\x96 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\x96 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\x97 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\x97 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\x98 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\x98 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\x99 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\x99 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\x9a ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\x9a */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\x9b ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\x9b */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\x9c ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\x9c */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\x9d ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\x9d */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\x9e ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\x9e */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\x9f ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\x9f */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xa0 ; ' \n+1"
< ok 0 0
> exec
|q "SELECT 5 /*! --\xa0 */ ; ' \n+1 */"
< ok 0 0
> exec
|q "SELECT 5 --\xa1 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xa1 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xa2 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xa2 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xa3 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xa3 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xa4 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xa4 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xa5 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xa5 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xa6 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xa6 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xa7 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xa7 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xa8 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xa8 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xa9 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xa9 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xaa ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xaa */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xab ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xab */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xac ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xac */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xad ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xad */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xae ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xae */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xaf ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xaf */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xb0 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xb0 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xb1 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xb1 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xb2 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xb2 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xb3 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xb3 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xb4 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xb4 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xb5 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xb5 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xb6 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xb6 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xb7 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xb7 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xb8 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xb8 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xb9 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xb9 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xba ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xba */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xbb ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xbb */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xbc ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xbc */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xbd ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xbd */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xbe ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xbe */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xbf ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xbf */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xc0 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xc0 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xc1 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xc1 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xc2 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xc2 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xc3 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xc3 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xc4 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xc4 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xc5 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xc5 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xc6 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xc6 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xc7 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xc7 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xc8 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xc8 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xc9 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xc9 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xca ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xca */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xcb ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xcb */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xcc ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xcc */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xcd ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xcd */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xce ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xce */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xcf ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xcf */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xd0 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xd0 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xd1 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xd1 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xd2 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xd2 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xd3 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xd3 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xd4 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xd4 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xd5 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xd5 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xd6 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xd6 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xd7 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xd7 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xd8 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xd8 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xd9 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xd9 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xda ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xda */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xdb ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xdb */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xdc ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xdc */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xdd ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xdd */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xde ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xde */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xdf ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xdf */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xe0 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xe0 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xe1 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xe1 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xe2 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xe2 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xe3 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xe3 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xe4 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xe4 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xe5 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xe5 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xe6 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xe6 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xe7 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xe7 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xe8 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xe8 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xe9 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xe9 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xea ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xea */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xeb ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xeb */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xec ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xec */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xed ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xed */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xee ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xee */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xef ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xef */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xf0 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xf0 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xf1 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xf1 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xf2 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xf2 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xf3 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xf3 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xf4 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xf4 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xf5 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xf5 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xf6 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xf6 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xf7 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xf7 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xf8 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xf8 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xf9 ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xf9 */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xfa ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xfa */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xfb ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xfb */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xfc ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xfc */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xfd ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xfd */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xfe ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xfe */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
> exec
|q "SELECT 5 --\xff ; ' \n+1"
< error
| 1064 42000 …line 2 column 3 near "' 
| +1" 
> exec
|q "SELECT 5 /*! --\xff */ ; ' \n+1 */"
< error
| 1064 42000 …line 2 column 6 near "' 
| +1 */" 
