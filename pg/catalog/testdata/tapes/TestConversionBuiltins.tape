-- pin: pg12 postgres:12.22-alpine sha256:7c8f4870583184ebadf7f17a6513620aac5f365a7938dc6a6911c1d5df2f481a REL_12_22
-- pin: pg13 postgres:13.23-alpine sha256:fb9065b6e3e213bdc07edd372a5b2a26245840b7fb65d1fd8b6700106d51805c REL_13_23
-- pin: pg14 postgres:14.25-alpine sha256:14078c4aa0db8e2e8492866138cafd796fc39afd5ecb5b1c6f26a912b07529f5 REL_14_25
-- pin: pg15 postgres:15.20-alpine sha256:5cb339462bde5e6b617acedf6c2a3008f3aadc44a3c0507dd22226ee1279aee8 REL_15_20
-- pin: pg16 postgres:16.16-alpine sha256:0adbf25a9e96d38823bb813f3ac0ed41fadb665c88f1df7fe6dbfb060cbdc106 REL_16_16
-- pin: pg17 postgres:17.12-alpine sha256:34261f594522cf41dfcb76aefd42b9d201098b0e6b23c9c68733f169e4218b6f REL_17_12
-- pin: pg18 postgres:18.7-alpine sha256:75dcac3dfb1cd01ca3536910bbc84128759362f8b118bf8c55b38a94f68f3b73 REL_18_7

== TestConversionBuiltins pg12#1
> query
| SELECT count(*) FROM pg_conversion WHERE connamespace <> 'pg_catalog'::regnamespace
< result
< column "count" "INT8"
< row
: int64 0
> query
| SELECT c.conname, concat_ws(E'\t', c.conname, pg_encoding_to_char(c.conforencoding),
|     pg_encoding_to_char(c.contoencoding), c.conproc::regproc, CASE WHEN c.condefault THEN 'default' ELSE '' END,
|     CASE WHEN CASE WHEN current_setting('server_version_num')::int >= 150000 THEN c.oid < 12000
|   ELSE EXISTS (SELECT 1 FROM pg_depend pd WHERE pd.deptype = 'p' AND pd.refclassid = 'pg_conversion'::regclass AND pd.refobjid = c.oid) END THEN 'pinned' ELSE '' END)
|   FROM pg_conversion c ORDER BY c.conname
< result
< column "conname" "NAME"
< column "concat_ws" "TEXT"
< row
: string
| ascii_to_mic
: string
| ascii_to_mic	SQL_ASCII	MULE_INTERNAL	ascii_to_mic	default	pinned
< row
: string
| ascii_to_utf8
: string
| ascii_to_utf8	SQL_ASCII	UTF8	ascii_to_utf8	default	pinned
< row
: string
| big5_to_euc_tw
: string
| big5_to_euc_tw	BIG5	EUC_TW	big5_to_euc_tw	default	pinned
< row
: string
| big5_to_mic
: string
| big5_to_mic	BIG5	MULE_INTERNAL	big5_to_mic	default	pinned
< row
: string
| big5_to_utf8
: string
| big5_to_utf8	BIG5	UTF8	big5_to_utf8	default	pinned
< row
: string
| euc_cn_to_mic
: string
| euc_cn_to_mic	EUC_CN	MULE_INTERNAL	euc_cn_to_mic	default	pinned
< row
: string
| euc_cn_to_utf8
: string
| euc_cn_to_utf8	EUC_CN	UTF8	euc_cn_to_utf8	default	pinned
< row
: string
| euc_jis_2004_to_shift_jis_2004
: string
| euc_jis_2004_to_shift_jis_2004	EUC_JIS_2004	SHIFT_JIS_2004	euc_jis_2004_to_shift_jis_2004	default	pinned
< row
: string
| euc_jis_2004_to_utf8
: string
| euc_jis_2004_to_utf8	EUC_JIS_2004	UTF8	euc_jis_2004_to_utf8	default	pinned
< row
: string
| euc_jp_to_mic
: string
| euc_jp_to_mic	EUC_JP	MULE_INTERNAL	euc_jp_to_mic	default	pinned
< row
: string
| euc_jp_to_sjis
: string
| euc_jp_to_sjis	EUC_JP	SJIS	euc_jp_to_sjis	default	pinned
< row
: string
| euc_jp_to_utf8
: string
| euc_jp_to_utf8	EUC_JP	UTF8	euc_jp_to_utf8	default	pinned
< row
: string
| euc_kr_to_mic
: string
| euc_kr_to_mic	EUC_KR	MULE_INTERNAL	euc_kr_to_mic	default	pinned
< row
: string
| euc_kr_to_utf8
: string
| euc_kr_to_utf8	EUC_KR	UTF8	euc_kr_to_utf8	default	pinned
< row
: string
| euc_tw_to_big5
: string
| euc_tw_to_big5	EUC_TW	BIG5	euc_tw_to_big5	default	pinned
< row
: string
| euc_tw_to_mic
: string
| euc_tw_to_mic	EUC_TW	MULE_INTERNAL	euc_tw_to_mic	default	pinned
< row
: string
| euc_tw_to_utf8
: string
| euc_tw_to_utf8	EUC_TW	UTF8	euc_tw_to_utf8	default	pinned
< row
: string
| gb18030_to_utf8
: string
| gb18030_to_utf8	GB18030	UTF8	gb18030_to_utf8	default	pinned
< row
: string
| gbk_to_utf8
: string
| gbk_to_utf8	GBK	UTF8	gbk_to_utf8	default	pinned
< row
: string
| iso_8859_10_to_utf8
: string
| iso_8859_10_to_utf8	LATIN6	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_13_to_utf8
: string
| iso_8859_13_to_utf8	LATIN7	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_14_to_utf8
: string
| iso_8859_14_to_utf8	LATIN8	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_15_to_utf8
: string
| iso_8859_15_to_utf8	LATIN9	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_16_to_utf8
: string
| iso_8859_16_to_utf8	LATIN10	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_1_to_mic
: string
| iso_8859_1_to_mic	LATIN1	MULE_INTERNAL	latin1_to_mic	default	pinned
< row
: string
| iso_8859_1_to_utf8
: string
| iso_8859_1_to_utf8	LATIN1	UTF8	iso8859_1_to_utf8	default	pinned
< row
: string
| iso_8859_2_to_mic
: string
| iso_8859_2_to_mic	LATIN2	MULE_INTERNAL	latin2_to_mic	default	pinned
< row
: string
| iso_8859_2_to_utf8
: string
| iso_8859_2_to_utf8	LATIN2	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_2_to_windows_1250
: string
| iso_8859_2_to_windows_1250	LATIN2	WIN1250	latin2_to_win1250	default	pinned
< row
: string
| iso_8859_3_to_mic
: string
| iso_8859_3_to_mic	LATIN3	MULE_INTERNAL	latin3_to_mic	default	pinned
< row
: string
| iso_8859_3_to_utf8
: string
| iso_8859_3_to_utf8	LATIN3	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_4_to_mic
: string
| iso_8859_4_to_mic	LATIN4	MULE_INTERNAL	latin4_to_mic	default	pinned
< row
: string
| iso_8859_4_to_utf8
: string
| iso_8859_4_to_utf8	LATIN4	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_5_to_koi8_r
: string
| iso_8859_5_to_koi8_r	ISO_8859_5	KOI8R	iso_to_koi8r	default	pinned
< row
: string
| iso_8859_5_to_mic
: string
| iso_8859_5_to_mic	ISO_8859_5	MULE_INTERNAL	iso_to_mic	default	pinned
< row
: string
| iso_8859_5_to_utf8
: string
| iso_8859_5_to_utf8	ISO_8859_5	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_5_to_windows_1251
: string
| iso_8859_5_to_windows_1251	ISO_8859_5	WIN1251	iso_to_win1251	default	pinned
< row
: string
| iso_8859_5_to_windows_866
: string
| iso_8859_5_to_windows_866	ISO_8859_5	WIN866	iso_to_win866	default	pinned
< row
: string
| iso_8859_6_to_utf8
: string
| iso_8859_6_to_utf8	ISO_8859_6	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_7_to_utf8
: string
| iso_8859_7_to_utf8	ISO_8859_7	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_8_to_utf8
: string
| iso_8859_8_to_utf8	ISO_8859_8	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_9_to_utf8
: string
| iso_8859_9_to_utf8	LATIN5	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| johab_to_utf8
: string
| johab_to_utf8	JOHAB	UTF8	johab_to_utf8	default	pinned
< row
: string
| koi8_r_to_iso_8859_5
: string
| koi8_r_to_iso_8859_5	KOI8R	ISO_8859_5	koi8r_to_iso	default	pinned
< row
: string
| koi8_r_to_mic
: string
| koi8_r_to_mic	KOI8R	MULE_INTERNAL	koi8r_to_mic	default	pinned
< row
: string
| koi8_r_to_utf8
: string
| koi8_r_to_utf8	KOI8R	UTF8	koi8r_to_utf8	default	pinned
< row
: string
| koi8_r_to_windows_1251
: string
| koi8_r_to_windows_1251	KOI8R	WIN1251	koi8r_to_win1251	default	pinned
< row
: string
| koi8_r_to_windows_866
: string
| koi8_r_to_windows_866	KOI8R	WIN866	koi8r_to_win866	default	pinned
< row
: string
| koi8_u_to_utf8
: string
| koi8_u_to_utf8	KOI8U	UTF8	koi8u_to_utf8	default	pinned
< row
: string
| mic_to_ascii
: string
| mic_to_ascii	MULE_INTERNAL	SQL_ASCII	mic_to_ascii	default	pinned
< row
: string
| mic_to_big5
: string
| mic_to_big5	MULE_INTERNAL	BIG5	mic_to_big5	default	pinned
< row
: string
| mic_to_euc_cn
: string
| mic_to_euc_cn	MULE_INTERNAL	EUC_CN	mic_to_euc_cn	default	pinned
< row
: string
| mic_to_euc_jp
: string
| mic_to_euc_jp	MULE_INTERNAL	EUC_JP	mic_to_euc_jp	default	pinned
< row
: string
| mic_to_euc_kr
: string
| mic_to_euc_kr	MULE_INTERNAL	EUC_KR	mic_to_euc_kr	default	pinned
< row
: string
| mic_to_euc_tw
: string
| mic_to_euc_tw	MULE_INTERNAL	EUC_TW	mic_to_euc_tw	default	pinned
< row
: string
| mic_to_iso_8859_1
: string
| mic_to_iso_8859_1	MULE_INTERNAL	LATIN1	mic_to_latin1	default	pinned
< row
: string
| mic_to_iso_8859_2
: string
| mic_to_iso_8859_2	MULE_INTERNAL	LATIN2	mic_to_latin2	default	pinned
< row
: string
| mic_to_iso_8859_3
: string
| mic_to_iso_8859_3	MULE_INTERNAL	LATIN3	mic_to_latin3	default	pinned
< row
: string
| mic_to_iso_8859_4
: string
| mic_to_iso_8859_4	MULE_INTERNAL	LATIN4	mic_to_latin4	default	pinned
< row
: string
| mic_to_iso_8859_5
: string
| mic_to_iso_8859_5	MULE_INTERNAL	ISO_8859_5	mic_to_iso	default	pinned
< row
: string
| mic_to_koi8_r
: string
| mic_to_koi8_r	MULE_INTERNAL	KOI8R	mic_to_koi8r	default	pinned
< row
: string
| mic_to_sjis
: string
| mic_to_sjis	MULE_INTERNAL	SJIS	mic_to_sjis	default	pinned
< row
: string
| mic_to_windows_1250
: string
| mic_to_windows_1250	MULE_INTERNAL	WIN1250	mic_to_win1250	default	pinned
< row
: string
| mic_to_windows_1251
: string
| mic_to_windows_1251	MULE_INTERNAL	WIN1251	mic_to_win1251	default	pinned
< row
: string
| mic_to_windows_866
: string
| mic_to_windows_866	MULE_INTERNAL	WIN866	mic_to_win866	default	pinned
< row
: string
| shift_jis_2004_to_euc_jis_2004
: string
| shift_jis_2004_to_euc_jis_2004	SHIFT_JIS_2004	EUC_JIS_2004	shift_jis_2004_to_euc_jis_2004	default	pinned
< row
: string
| shift_jis_2004_to_utf8
: string
| shift_jis_2004_to_utf8	SHIFT_JIS_2004	UTF8	shift_jis_2004_to_utf8	default	pinned
< row
: string
| sjis_to_euc_jp
: string
| sjis_to_euc_jp	SJIS	EUC_JP	sjis_to_euc_jp	default	pinned
< row
: string
| sjis_to_mic
: string
| sjis_to_mic	SJIS	MULE_INTERNAL	sjis_to_mic	default	pinned
< row
: string
| sjis_to_utf8
: string
| sjis_to_utf8	SJIS	UTF8	sjis_to_utf8	default	pinned
< row
: string
| uhc_to_utf8
: string
| uhc_to_utf8	UHC	UTF8	uhc_to_utf8	default	pinned
< row
: string
| utf8_to_ascii
: string
| utf8_to_ascii	UTF8	SQL_ASCII	utf8_to_ascii	default	pinned
< row
: string
| utf8_to_big5
: string
| utf8_to_big5	UTF8	BIG5	utf8_to_big5	default	pinned
< row
: string
| utf8_to_euc_cn
: string
| utf8_to_euc_cn	UTF8	EUC_CN	utf8_to_euc_cn	default	pinned
< row
: string
| utf8_to_euc_jis_2004
: string
| utf8_to_euc_jis_2004	UTF8	EUC_JIS_2004	utf8_to_euc_jis_2004	default	pinned
< row
: string
| utf8_to_euc_jp
: string
| utf8_to_euc_jp	UTF8	EUC_JP	utf8_to_euc_jp	default	pinned
< row
: string
| utf8_to_euc_kr
: string
| utf8_to_euc_kr	UTF8	EUC_KR	utf8_to_euc_kr	default	pinned
< row
: string
| utf8_to_euc_tw
: string
| utf8_to_euc_tw	UTF8	EUC_TW	utf8_to_euc_tw	default	pinned
< row
: string
| utf8_to_gb18030
: string
| utf8_to_gb18030	UTF8	GB18030	utf8_to_gb18030	default	pinned
< row
: string
| utf8_to_gbk
: string
| utf8_to_gbk	UTF8	GBK	utf8_to_gbk	default	pinned
< row
: string
| utf8_to_iso_8859_1
: string
| utf8_to_iso_8859_1	UTF8	LATIN1	utf8_to_iso8859_1	default	pinned
< row
: string
| utf8_to_iso_8859_10
: string
| utf8_to_iso_8859_10	UTF8	LATIN6	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_13
: string
| utf8_to_iso_8859_13	UTF8	LATIN7	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_14
: string
| utf8_to_iso_8859_14	UTF8	LATIN8	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_15
: string
| utf8_to_iso_8859_15	UTF8	LATIN9	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_16
: string
| utf8_to_iso_8859_16	UTF8	LATIN10	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_2
: string
| utf8_to_iso_8859_2	UTF8	LATIN2	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_3
: string
| utf8_to_iso_8859_3	UTF8	LATIN3	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_4
: string
| utf8_to_iso_8859_4	UTF8	LATIN4	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_5
: string
| utf8_to_iso_8859_5	UTF8	ISO_8859_5	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_6
: string
| utf8_to_iso_8859_6	UTF8	ISO_8859_6	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_7
: string
| utf8_to_iso_8859_7	UTF8	ISO_8859_7	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_8
: string
| utf8_to_iso_8859_8	UTF8	ISO_8859_8	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_9
: string
| utf8_to_iso_8859_9	UTF8	LATIN5	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_johab
: string
| utf8_to_johab	UTF8	JOHAB	utf8_to_johab	default	pinned
< row
: string
| utf8_to_koi8_r
: string
| utf8_to_koi8_r	UTF8	KOI8R	utf8_to_koi8r	default	pinned
< row
: string
| utf8_to_koi8_u
: string
| utf8_to_koi8_u	UTF8	KOI8U	utf8_to_koi8u	default	pinned
< row
: string
| utf8_to_shift_jis_2004
: string
| utf8_to_shift_jis_2004	UTF8	SHIFT_JIS_2004	utf8_to_shift_jis_2004	default	pinned
< row
: string
| utf8_to_sjis
: string
| utf8_to_sjis	UTF8	SJIS	utf8_to_sjis	default	pinned
< row
: string
| utf8_to_uhc
: string
| utf8_to_uhc	UTF8	UHC	utf8_to_uhc	default	pinned
< row
: string
| utf8_to_windows_1250
: string
| utf8_to_windows_1250	UTF8	WIN1250	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1251
: string
| utf8_to_windows_1251	UTF8	WIN1251	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1252
: string
| utf8_to_windows_1252	UTF8	WIN1252	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1253
: string
| utf8_to_windows_1253	UTF8	WIN1253	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1254
: string
| utf8_to_windows_1254	UTF8	WIN1254	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1255
: string
| utf8_to_windows_1255	UTF8	WIN1255	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1256
: string
| utf8_to_windows_1256	UTF8	WIN1256	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1257
: string
| utf8_to_windows_1257	UTF8	WIN1257	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1258
: string
| utf8_to_windows_1258	UTF8	WIN1258	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_866
: string
| utf8_to_windows_866	UTF8	WIN866	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_874
: string
| utf8_to_windows_874	UTF8	WIN874	utf8_to_win	default	pinned
< row
: string
| windows_1250_to_iso_8859_2
: string
| windows_1250_to_iso_8859_2	WIN1250	LATIN2	win1250_to_latin2	default	pinned
< row
: string
| windows_1250_to_mic
: string
| windows_1250_to_mic	WIN1250	MULE_INTERNAL	win1250_to_mic	default	pinned
< row
: string
| windows_1250_to_utf8
: string
| windows_1250_to_utf8	WIN1250	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1251_to_iso_8859_5
: string
| windows_1251_to_iso_8859_5	WIN1251	ISO_8859_5	win1251_to_iso	default	pinned
< row
: string
| windows_1251_to_koi8_r
: string
| windows_1251_to_koi8_r	WIN1251	KOI8R	win1251_to_koi8r	default	pinned
< row
: string
| windows_1251_to_mic
: string
| windows_1251_to_mic	WIN1251	MULE_INTERNAL	win1251_to_mic	default	pinned
< row
: string
| windows_1251_to_utf8
: string
| windows_1251_to_utf8	WIN1251	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1251_to_windows_866
: string
| windows_1251_to_windows_866	WIN1251	WIN866	win1251_to_win866	default	pinned
< row
: string
| windows_1252_to_utf8
: string
| windows_1252_to_utf8	WIN1252	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1253_to_utf8
: string
| windows_1253_to_utf8	WIN1253	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1254_to_utf8
: string
| windows_1254_to_utf8	WIN1254	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1255_to_utf8
: string
| windows_1255_to_utf8	WIN1255	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1256_to_utf8
: string
| windows_1256_to_utf8	WIN1256	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1257_to_utf8
: string
| windows_1257_to_utf8	WIN1257	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1258_to_utf8
: string
| windows_1258_to_utf8	WIN1258	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_866_to_iso_8859_5
: string
| windows_866_to_iso_8859_5	WIN866	ISO_8859_5	win866_to_iso	default	pinned
< row
: string
| windows_866_to_koi8_r
: string
| windows_866_to_koi8_r	WIN866	KOI8R	win866_to_koi8r	default	pinned
< row
: string
| windows_866_to_mic
: string
| windows_866_to_mic	WIN866	MULE_INTERNAL	win866_to_mic	default	pinned
< row
: string
| windows_866_to_utf8
: string
| windows_866_to_utf8	WIN866	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_866_to_windows_1251
: string
| windows_866_to_windows_1251	WIN866	WIN1251	win866_to_win1251	default	pinned
< row
: string
| windows_874_to_utf8
: string
| windows_874_to_utf8	WIN874	UTF8	win_to_utf8	default	pinned

== TestConversionBuiltins pg13#1
> query
| SELECT count(*) FROM pg_conversion WHERE connamespace <> 'pg_catalog'::regnamespace
< result
< column "count" "INT8"
< row
: int64 0
> query
| SELECT c.conname, concat_ws(E'\t', c.conname, pg_encoding_to_char(c.conforencoding),
|     pg_encoding_to_char(c.contoencoding), c.conproc::regproc, CASE WHEN c.condefault THEN 'default' ELSE '' END,
|     CASE WHEN CASE WHEN current_setting('server_version_num')::int >= 150000 THEN c.oid < 12000
|   ELSE EXISTS (SELECT 1 FROM pg_depend pd WHERE pd.deptype = 'p' AND pd.refclassid = 'pg_conversion'::regclass AND pd.refobjid = c.oid) END THEN 'pinned' ELSE '' END)
|   FROM pg_conversion c ORDER BY c.conname
< result
< column "conname" "NAME"
< column "concat_ws" "TEXT"
< row
: string
| big5_to_euc_tw
: string
| big5_to_euc_tw	BIG5	EUC_TW	big5_to_euc_tw	default	pinned
< row
: string
| big5_to_mic
: string
| big5_to_mic	BIG5	MULE_INTERNAL	big5_to_mic	default	pinned
< row
: string
| big5_to_utf8
: string
| big5_to_utf8	BIG5	UTF8	big5_to_utf8	default	pinned
< row
: string
| euc_cn_to_mic
: string
| euc_cn_to_mic	EUC_CN	MULE_INTERNAL	euc_cn_to_mic	default	pinned
< row
: string
| euc_cn_to_utf8
: string
| euc_cn_to_utf8	EUC_CN	UTF8	euc_cn_to_utf8	default	pinned
< row
: string
| euc_jis_2004_to_shift_jis_2004
: string
| euc_jis_2004_to_shift_jis_2004	EUC_JIS_2004	SHIFT_JIS_2004	euc_jis_2004_to_shift_jis_2004	default	pinned
< row
: string
| euc_jis_2004_to_utf8
: string
| euc_jis_2004_to_utf8	EUC_JIS_2004	UTF8	euc_jis_2004_to_utf8	default	pinned
< row
: string
| euc_jp_to_mic
: string
| euc_jp_to_mic	EUC_JP	MULE_INTERNAL	euc_jp_to_mic	default	pinned
< row
: string
| euc_jp_to_sjis
: string
| euc_jp_to_sjis	EUC_JP	SJIS	euc_jp_to_sjis	default	pinned
< row
: string
| euc_jp_to_utf8
: string
| euc_jp_to_utf8	EUC_JP	UTF8	euc_jp_to_utf8	default	pinned
< row
: string
| euc_kr_to_mic
: string
| euc_kr_to_mic	EUC_KR	MULE_INTERNAL	euc_kr_to_mic	default	pinned
< row
: string
| euc_kr_to_utf8
: string
| euc_kr_to_utf8	EUC_KR	UTF8	euc_kr_to_utf8	default	pinned
< row
: string
| euc_tw_to_big5
: string
| euc_tw_to_big5	EUC_TW	BIG5	euc_tw_to_big5	default	pinned
< row
: string
| euc_tw_to_mic
: string
| euc_tw_to_mic	EUC_TW	MULE_INTERNAL	euc_tw_to_mic	default	pinned
< row
: string
| euc_tw_to_utf8
: string
| euc_tw_to_utf8	EUC_TW	UTF8	euc_tw_to_utf8	default	pinned
< row
: string
| gb18030_to_utf8
: string
| gb18030_to_utf8	GB18030	UTF8	gb18030_to_utf8	default	pinned
< row
: string
| gbk_to_utf8
: string
| gbk_to_utf8	GBK	UTF8	gbk_to_utf8	default	pinned
< row
: string
| iso_8859_10_to_utf8
: string
| iso_8859_10_to_utf8	LATIN6	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_13_to_utf8
: string
| iso_8859_13_to_utf8	LATIN7	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_14_to_utf8
: string
| iso_8859_14_to_utf8	LATIN8	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_15_to_utf8
: string
| iso_8859_15_to_utf8	LATIN9	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_16_to_utf8
: string
| iso_8859_16_to_utf8	LATIN10	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_1_to_mic
: string
| iso_8859_1_to_mic	LATIN1	MULE_INTERNAL	latin1_to_mic	default	pinned
< row
: string
| iso_8859_1_to_utf8
: string
| iso_8859_1_to_utf8	LATIN1	UTF8	iso8859_1_to_utf8	default	pinned
< row
: string
| iso_8859_2_to_mic
: string
| iso_8859_2_to_mic	LATIN2	MULE_INTERNAL	latin2_to_mic	default	pinned
< row
: string
| iso_8859_2_to_utf8
: string
| iso_8859_2_to_utf8	LATIN2	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_2_to_windows_1250
: string
| iso_8859_2_to_windows_1250	LATIN2	WIN1250	latin2_to_win1250	default	pinned
< row
: string
| iso_8859_3_to_mic
: string
| iso_8859_3_to_mic	LATIN3	MULE_INTERNAL	latin3_to_mic	default	pinned
< row
: string
| iso_8859_3_to_utf8
: string
| iso_8859_3_to_utf8	LATIN3	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_4_to_mic
: string
| iso_8859_4_to_mic	LATIN4	MULE_INTERNAL	latin4_to_mic	default	pinned
< row
: string
| iso_8859_4_to_utf8
: string
| iso_8859_4_to_utf8	LATIN4	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_5_to_koi8_r
: string
| iso_8859_5_to_koi8_r	ISO_8859_5	KOI8R	iso_to_koi8r	default	pinned
< row
: string
| iso_8859_5_to_mic
: string
| iso_8859_5_to_mic	ISO_8859_5	MULE_INTERNAL	iso_to_mic	default	pinned
< row
: string
| iso_8859_5_to_utf8
: string
| iso_8859_5_to_utf8	ISO_8859_5	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_5_to_windows_1251
: string
| iso_8859_5_to_windows_1251	ISO_8859_5	WIN1251	iso_to_win1251	default	pinned
< row
: string
| iso_8859_5_to_windows_866
: string
| iso_8859_5_to_windows_866	ISO_8859_5	WIN866	iso_to_win866	default	pinned
< row
: string
| iso_8859_6_to_utf8
: string
| iso_8859_6_to_utf8	ISO_8859_6	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_7_to_utf8
: string
| iso_8859_7_to_utf8	ISO_8859_7	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_8_to_utf8
: string
| iso_8859_8_to_utf8	ISO_8859_8	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_9_to_utf8
: string
| iso_8859_9_to_utf8	LATIN5	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| johab_to_utf8
: string
| johab_to_utf8	JOHAB	UTF8	johab_to_utf8	default	pinned
< row
: string
| koi8_r_to_iso_8859_5
: string
| koi8_r_to_iso_8859_5	KOI8R	ISO_8859_5	koi8r_to_iso	default	pinned
< row
: string
| koi8_r_to_mic
: string
| koi8_r_to_mic	KOI8R	MULE_INTERNAL	koi8r_to_mic	default	pinned
< row
: string
| koi8_r_to_utf8
: string
| koi8_r_to_utf8	KOI8R	UTF8	koi8r_to_utf8	default	pinned
< row
: string
| koi8_r_to_windows_1251
: string
| koi8_r_to_windows_1251	KOI8R	WIN1251	koi8r_to_win1251	default	pinned
< row
: string
| koi8_r_to_windows_866
: string
| koi8_r_to_windows_866	KOI8R	WIN866	koi8r_to_win866	default	pinned
< row
: string
| koi8_u_to_utf8
: string
| koi8_u_to_utf8	KOI8U	UTF8	koi8u_to_utf8	default	pinned
< row
: string
| mic_to_big5
: string
| mic_to_big5	MULE_INTERNAL	BIG5	mic_to_big5	default	pinned
< row
: string
| mic_to_euc_cn
: string
| mic_to_euc_cn	MULE_INTERNAL	EUC_CN	mic_to_euc_cn	default	pinned
< row
: string
| mic_to_euc_jp
: string
| mic_to_euc_jp	MULE_INTERNAL	EUC_JP	mic_to_euc_jp	default	pinned
< row
: string
| mic_to_euc_kr
: string
| mic_to_euc_kr	MULE_INTERNAL	EUC_KR	mic_to_euc_kr	default	pinned
< row
: string
| mic_to_euc_tw
: string
| mic_to_euc_tw	MULE_INTERNAL	EUC_TW	mic_to_euc_tw	default	pinned
< row
: string
| mic_to_iso_8859_1
: string
| mic_to_iso_8859_1	MULE_INTERNAL	LATIN1	mic_to_latin1	default	pinned
< row
: string
| mic_to_iso_8859_2
: string
| mic_to_iso_8859_2	MULE_INTERNAL	LATIN2	mic_to_latin2	default	pinned
< row
: string
| mic_to_iso_8859_3
: string
| mic_to_iso_8859_3	MULE_INTERNAL	LATIN3	mic_to_latin3	default	pinned
< row
: string
| mic_to_iso_8859_4
: string
| mic_to_iso_8859_4	MULE_INTERNAL	LATIN4	mic_to_latin4	default	pinned
< row
: string
| mic_to_iso_8859_5
: string
| mic_to_iso_8859_5	MULE_INTERNAL	ISO_8859_5	mic_to_iso	default	pinned
< row
: string
| mic_to_koi8_r
: string
| mic_to_koi8_r	MULE_INTERNAL	KOI8R	mic_to_koi8r	default	pinned
< row
: string
| mic_to_sjis
: string
| mic_to_sjis	MULE_INTERNAL	SJIS	mic_to_sjis	default	pinned
< row
: string
| mic_to_windows_1250
: string
| mic_to_windows_1250	MULE_INTERNAL	WIN1250	mic_to_win1250	default	pinned
< row
: string
| mic_to_windows_1251
: string
| mic_to_windows_1251	MULE_INTERNAL	WIN1251	mic_to_win1251	default	pinned
< row
: string
| mic_to_windows_866
: string
| mic_to_windows_866	MULE_INTERNAL	WIN866	mic_to_win866	default	pinned
< row
: string
| shift_jis_2004_to_euc_jis_2004
: string
| shift_jis_2004_to_euc_jis_2004	SHIFT_JIS_2004	EUC_JIS_2004	shift_jis_2004_to_euc_jis_2004	default	pinned
< row
: string
| shift_jis_2004_to_utf8
: string
| shift_jis_2004_to_utf8	SHIFT_JIS_2004	UTF8	shift_jis_2004_to_utf8	default	pinned
< row
: string
| sjis_to_euc_jp
: string
| sjis_to_euc_jp	SJIS	EUC_JP	sjis_to_euc_jp	default	pinned
< row
: string
| sjis_to_mic
: string
| sjis_to_mic	SJIS	MULE_INTERNAL	sjis_to_mic	default	pinned
< row
: string
| sjis_to_utf8
: string
| sjis_to_utf8	SJIS	UTF8	sjis_to_utf8	default	pinned
< row
: string
| uhc_to_utf8
: string
| uhc_to_utf8	UHC	UTF8	uhc_to_utf8	default	pinned
< row
: string
| utf8_to_big5
: string
| utf8_to_big5	UTF8	BIG5	utf8_to_big5	default	pinned
< row
: string
| utf8_to_euc_cn
: string
| utf8_to_euc_cn	UTF8	EUC_CN	utf8_to_euc_cn	default	pinned
< row
: string
| utf8_to_euc_jis_2004
: string
| utf8_to_euc_jis_2004	UTF8	EUC_JIS_2004	utf8_to_euc_jis_2004	default	pinned
< row
: string
| utf8_to_euc_jp
: string
| utf8_to_euc_jp	UTF8	EUC_JP	utf8_to_euc_jp	default	pinned
< row
: string
| utf8_to_euc_kr
: string
| utf8_to_euc_kr	UTF8	EUC_KR	utf8_to_euc_kr	default	pinned
< row
: string
| utf8_to_euc_tw
: string
| utf8_to_euc_tw	UTF8	EUC_TW	utf8_to_euc_tw	default	pinned
< row
: string
| utf8_to_gb18030
: string
| utf8_to_gb18030	UTF8	GB18030	utf8_to_gb18030	default	pinned
< row
: string
| utf8_to_gbk
: string
| utf8_to_gbk	UTF8	GBK	utf8_to_gbk	default	pinned
< row
: string
| utf8_to_iso_8859_1
: string
| utf8_to_iso_8859_1	UTF8	LATIN1	utf8_to_iso8859_1	default	pinned
< row
: string
| utf8_to_iso_8859_10
: string
| utf8_to_iso_8859_10	UTF8	LATIN6	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_13
: string
| utf8_to_iso_8859_13	UTF8	LATIN7	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_14
: string
| utf8_to_iso_8859_14	UTF8	LATIN8	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_15
: string
| utf8_to_iso_8859_15	UTF8	LATIN9	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_16
: string
| utf8_to_iso_8859_16	UTF8	LATIN10	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_2
: string
| utf8_to_iso_8859_2	UTF8	LATIN2	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_3
: string
| utf8_to_iso_8859_3	UTF8	LATIN3	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_4
: string
| utf8_to_iso_8859_4	UTF8	LATIN4	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_5
: string
| utf8_to_iso_8859_5	UTF8	ISO_8859_5	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_6
: string
| utf8_to_iso_8859_6	UTF8	ISO_8859_6	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_7
: string
| utf8_to_iso_8859_7	UTF8	ISO_8859_7	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_8
: string
| utf8_to_iso_8859_8	UTF8	ISO_8859_8	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_9
: string
| utf8_to_iso_8859_9	UTF8	LATIN5	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_johab
: string
| utf8_to_johab	UTF8	JOHAB	utf8_to_johab	default	pinned
< row
: string
| utf8_to_koi8_r
: string
| utf8_to_koi8_r	UTF8	KOI8R	utf8_to_koi8r	default	pinned
< row
: string
| utf8_to_koi8_u
: string
| utf8_to_koi8_u	UTF8	KOI8U	utf8_to_koi8u	default	pinned
< row
: string
| utf8_to_shift_jis_2004
: string
| utf8_to_shift_jis_2004	UTF8	SHIFT_JIS_2004	utf8_to_shift_jis_2004	default	pinned
< row
: string
| utf8_to_sjis
: string
| utf8_to_sjis	UTF8	SJIS	utf8_to_sjis	default	pinned
< row
: string
| utf8_to_uhc
: string
| utf8_to_uhc	UTF8	UHC	utf8_to_uhc	default	pinned
< row
: string
| utf8_to_windows_1250
: string
| utf8_to_windows_1250	UTF8	WIN1250	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1251
: string
| utf8_to_windows_1251	UTF8	WIN1251	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1252
: string
| utf8_to_windows_1252	UTF8	WIN1252	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1253
: string
| utf8_to_windows_1253	UTF8	WIN1253	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1254
: string
| utf8_to_windows_1254	UTF8	WIN1254	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1255
: string
| utf8_to_windows_1255	UTF8	WIN1255	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1256
: string
| utf8_to_windows_1256	UTF8	WIN1256	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1257
: string
| utf8_to_windows_1257	UTF8	WIN1257	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1258
: string
| utf8_to_windows_1258	UTF8	WIN1258	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_866
: string
| utf8_to_windows_866	UTF8	WIN866	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_874
: string
| utf8_to_windows_874	UTF8	WIN874	utf8_to_win	default	pinned
< row
: string
| windows_1250_to_iso_8859_2
: string
| windows_1250_to_iso_8859_2	WIN1250	LATIN2	win1250_to_latin2	default	pinned
< row
: string
| windows_1250_to_mic
: string
| windows_1250_to_mic	WIN1250	MULE_INTERNAL	win1250_to_mic	default	pinned
< row
: string
| windows_1250_to_utf8
: string
| windows_1250_to_utf8	WIN1250	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1251_to_iso_8859_5
: string
| windows_1251_to_iso_8859_5	WIN1251	ISO_8859_5	win1251_to_iso	default	pinned
< row
: string
| windows_1251_to_koi8_r
: string
| windows_1251_to_koi8_r	WIN1251	KOI8R	win1251_to_koi8r	default	pinned
< row
: string
| windows_1251_to_mic
: string
| windows_1251_to_mic	WIN1251	MULE_INTERNAL	win1251_to_mic	default	pinned
< row
: string
| windows_1251_to_utf8
: string
| windows_1251_to_utf8	WIN1251	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1251_to_windows_866
: string
| windows_1251_to_windows_866	WIN1251	WIN866	win1251_to_win866	default	pinned
< row
: string
| windows_1252_to_utf8
: string
| windows_1252_to_utf8	WIN1252	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1253_to_utf8
: string
| windows_1253_to_utf8	WIN1253	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1254_to_utf8
: string
| windows_1254_to_utf8	WIN1254	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1255_to_utf8
: string
| windows_1255_to_utf8	WIN1255	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1256_to_utf8
: string
| windows_1256_to_utf8	WIN1256	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1257_to_utf8
: string
| windows_1257_to_utf8	WIN1257	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1258_to_utf8
: string
| windows_1258_to_utf8	WIN1258	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_866_to_iso_8859_5
: string
| windows_866_to_iso_8859_5	WIN866	ISO_8859_5	win866_to_iso	default	pinned
< row
: string
| windows_866_to_koi8_r
: string
| windows_866_to_koi8_r	WIN866	KOI8R	win866_to_koi8r	default	pinned
< row
: string
| windows_866_to_mic
: string
| windows_866_to_mic	WIN866	MULE_INTERNAL	win866_to_mic	default	pinned
< row
: string
| windows_866_to_utf8
: string
| windows_866_to_utf8	WIN866	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_866_to_windows_1251
: string
| windows_866_to_windows_1251	WIN866	WIN1251	win866_to_win1251	default	pinned
< row
: string
| windows_874_to_utf8
: string
| windows_874_to_utf8	WIN874	UTF8	win_to_utf8	default	pinned

== TestConversionBuiltins pg14#1
> query
| SELECT count(*) FROM pg_conversion WHERE connamespace <> 'pg_catalog'::regnamespace
< result
< column "count" "INT8"
< row
: int64 0
> query
| SELECT c.conname, concat_ws(E'\t', c.conname, pg_encoding_to_char(c.conforencoding),
|     pg_encoding_to_char(c.contoencoding), c.conproc::regproc, CASE WHEN c.condefault THEN 'default' ELSE '' END,
|     CASE WHEN CASE WHEN current_setting('server_version_num')::int >= 150000 THEN c.oid < 12000
|   ELSE EXISTS (SELECT 1 FROM pg_depend pd WHERE pd.deptype = 'p' AND pd.refclassid = 'pg_conversion'::regclass AND pd.refobjid = c.oid) END THEN 'pinned' ELSE '' END)
|   FROM pg_conversion c ORDER BY c.conname
< result
< column "conname" "NAME"
< column "concat_ws" "TEXT"
< row
: string
| big5_to_euc_tw
: string
| big5_to_euc_tw	BIG5	EUC_TW	big5_to_euc_tw	default	pinned
< row
: string
| big5_to_mic
: string
| big5_to_mic	BIG5	MULE_INTERNAL	big5_to_mic	default	pinned
< row
: string
| big5_to_utf8
: string
| big5_to_utf8	BIG5	UTF8	big5_to_utf8	default	pinned
< row
: string
| euc_cn_to_mic
: string
| euc_cn_to_mic	EUC_CN	MULE_INTERNAL	euc_cn_to_mic	default	pinned
< row
: string
| euc_cn_to_utf8
: string
| euc_cn_to_utf8	EUC_CN	UTF8	euc_cn_to_utf8	default	pinned
< row
: string
| euc_jis_2004_to_shift_jis_2004
: string
| euc_jis_2004_to_shift_jis_2004	EUC_JIS_2004	SHIFT_JIS_2004	euc_jis_2004_to_shift_jis_2004	default	pinned
< row
: string
| euc_jis_2004_to_utf8
: string
| euc_jis_2004_to_utf8	EUC_JIS_2004	UTF8	euc_jis_2004_to_utf8	default	pinned
< row
: string
| euc_jp_to_mic
: string
| euc_jp_to_mic	EUC_JP	MULE_INTERNAL	euc_jp_to_mic	default	pinned
< row
: string
| euc_jp_to_sjis
: string
| euc_jp_to_sjis	EUC_JP	SJIS	euc_jp_to_sjis	default	pinned
< row
: string
| euc_jp_to_utf8
: string
| euc_jp_to_utf8	EUC_JP	UTF8	euc_jp_to_utf8	default	pinned
< row
: string
| euc_kr_to_mic
: string
| euc_kr_to_mic	EUC_KR	MULE_INTERNAL	euc_kr_to_mic	default	pinned
< row
: string
| euc_kr_to_utf8
: string
| euc_kr_to_utf8	EUC_KR	UTF8	euc_kr_to_utf8	default	pinned
< row
: string
| euc_tw_to_big5
: string
| euc_tw_to_big5	EUC_TW	BIG5	euc_tw_to_big5	default	pinned
< row
: string
| euc_tw_to_mic
: string
| euc_tw_to_mic	EUC_TW	MULE_INTERNAL	euc_tw_to_mic	default	pinned
< row
: string
| euc_tw_to_utf8
: string
| euc_tw_to_utf8	EUC_TW	UTF8	euc_tw_to_utf8	default	pinned
< row
: string
| gb18030_to_utf8
: string
| gb18030_to_utf8	GB18030	UTF8	gb18030_to_utf8	default	pinned
< row
: string
| gbk_to_utf8
: string
| gbk_to_utf8	GBK	UTF8	gbk_to_utf8	default	pinned
< row
: string
| iso_8859_10_to_utf8
: string
| iso_8859_10_to_utf8	LATIN6	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_13_to_utf8
: string
| iso_8859_13_to_utf8	LATIN7	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_14_to_utf8
: string
| iso_8859_14_to_utf8	LATIN8	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_15_to_utf8
: string
| iso_8859_15_to_utf8	LATIN9	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_16_to_utf8
: string
| iso_8859_16_to_utf8	LATIN10	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_1_to_mic
: string
| iso_8859_1_to_mic	LATIN1	MULE_INTERNAL	latin1_to_mic	default	pinned
< row
: string
| iso_8859_1_to_utf8
: string
| iso_8859_1_to_utf8	LATIN1	UTF8	iso8859_1_to_utf8	default	pinned
< row
: string
| iso_8859_2_to_mic
: string
| iso_8859_2_to_mic	LATIN2	MULE_INTERNAL	latin2_to_mic	default	pinned
< row
: string
| iso_8859_2_to_utf8
: string
| iso_8859_2_to_utf8	LATIN2	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_2_to_windows_1250
: string
| iso_8859_2_to_windows_1250	LATIN2	WIN1250	latin2_to_win1250	default	pinned
< row
: string
| iso_8859_3_to_mic
: string
| iso_8859_3_to_mic	LATIN3	MULE_INTERNAL	latin3_to_mic	default	pinned
< row
: string
| iso_8859_3_to_utf8
: string
| iso_8859_3_to_utf8	LATIN3	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_4_to_mic
: string
| iso_8859_4_to_mic	LATIN4	MULE_INTERNAL	latin4_to_mic	default	pinned
< row
: string
| iso_8859_4_to_utf8
: string
| iso_8859_4_to_utf8	LATIN4	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_5_to_koi8_r
: string
| iso_8859_5_to_koi8_r	ISO_8859_5	KOI8R	iso_to_koi8r	default	pinned
< row
: string
| iso_8859_5_to_mic
: string
| iso_8859_5_to_mic	ISO_8859_5	MULE_INTERNAL	iso_to_mic	default	pinned
< row
: string
| iso_8859_5_to_utf8
: string
| iso_8859_5_to_utf8	ISO_8859_5	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_5_to_windows_1251
: string
| iso_8859_5_to_windows_1251	ISO_8859_5	WIN1251	iso_to_win1251	default	pinned
< row
: string
| iso_8859_5_to_windows_866
: string
| iso_8859_5_to_windows_866	ISO_8859_5	WIN866	iso_to_win866	default	pinned
< row
: string
| iso_8859_6_to_utf8
: string
| iso_8859_6_to_utf8	ISO_8859_6	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_7_to_utf8
: string
| iso_8859_7_to_utf8	ISO_8859_7	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_8_to_utf8
: string
| iso_8859_8_to_utf8	ISO_8859_8	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_9_to_utf8
: string
| iso_8859_9_to_utf8	LATIN5	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| johab_to_utf8
: string
| johab_to_utf8	JOHAB	UTF8	johab_to_utf8	default	pinned
< row
: string
| koi8_r_to_iso_8859_5
: string
| koi8_r_to_iso_8859_5	KOI8R	ISO_8859_5	koi8r_to_iso	default	pinned
< row
: string
| koi8_r_to_mic
: string
| koi8_r_to_mic	KOI8R	MULE_INTERNAL	koi8r_to_mic	default	pinned
< row
: string
| koi8_r_to_utf8
: string
| koi8_r_to_utf8	KOI8R	UTF8	koi8r_to_utf8	default	pinned
< row
: string
| koi8_r_to_windows_1251
: string
| koi8_r_to_windows_1251	KOI8R	WIN1251	koi8r_to_win1251	default	pinned
< row
: string
| koi8_r_to_windows_866
: string
| koi8_r_to_windows_866	KOI8R	WIN866	koi8r_to_win866	default	pinned
< row
: string
| koi8_u_to_utf8
: string
| koi8_u_to_utf8	KOI8U	UTF8	koi8u_to_utf8	default	pinned
< row
: string
| mic_to_big5
: string
| mic_to_big5	MULE_INTERNAL	BIG5	mic_to_big5	default	pinned
< row
: string
| mic_to_euc_cn
: string
| mic_to_euc_cn	MULE_INTERNAL	EUC_CN	mic_to_euc_cn	default	pinned
< row
: string
| mic_to_euc_jp
: string
| mic_to_euc_jp	MULE_INTERNAL	EUC_JP	mic_to_euc_jp	default	pinned
< row
: string
| mic_to_euc_kr
: string
| mic_to_euc_kr	MULE_INTERNAL	EUC_KR	mic_to_euc_kr	default	pinned
< row
: string
| mic_to_euc_tw
: string
| mic_to_euc_tw	MULE_INTERNAL	EUC_TW	mic_to_euc_tw	default	pinned
< row
: string
| mic_to_iso_8859_1
: string
| mic_to_iso_8859_1	MULE_INTERNAL	LATIN1	mic_to_latin1	default	pinned
< row
: string
| mic_to_iso_8859_2
: string
| mic_to_iso_8859_2	MULE_INTERNAL	LATIN2	mic_to_latin2	default	pinned
< row
: string
| mic_to_iso_8859_3
: string
| mic_to_iso_8859_3	MULE_INTERNAL	LATIN3	mic_to_latin3	default	pinned
< row
: string
| mic_to_iso_8859_4
: string
| mic_to_iso_8859_4	MULE_INTERNAL	LATIN4	mic_to_latin4	default	pinned
< row
: string
| mic_to_iso_8859_5
: string
| mic_to_iso_8859_5	MULE_INTERNAL	ISO_8859_5	mic_to_iso	default	pinned
< row
: string
| mic_to_koi8_r
: string
| mic_to_koi8_r	MULE_INTERNAL	KOI8R	mic_to_koi8r	default	pinned
< row
: string
| mic_to_sjis
: string
| mic_to_sjis	MULE_INTERNAL	SJIS	mic_to_sjis	default	pinned
< row
: string
| mic_to_windows_1250
: string
| mic_to_windows_1250	MULE_INTERNAL	WIN1250	mic_to_win1250	default	pinned
< row
: string
| mic_to_windows_1251
: string
| mic_to_windows_1251	MULE_INTERNAL	WIN1251	mic_to_win1251	default	pinned
< row
: string
| mic_to_windows_866
: string
| mic_to_windows_866	MULE_INTERNAL	WIN866	mic_to_win866	default	pinned
< row
: string
| shift_jis_2004_to_euc_jis_2004
: string
| shift_jis_2004_to_euc_jis_2004	SHIFT_JIS_2004	EUC_JIS_2004	shift_jis_2004_to_euc_jis_2004	default	pinned
< row
: string
| shift_jis_2004_to_utf8
: string
| shift_jis_2004_to_utf8	SHIFT_JIS_2004	UTF8	shift_jis_2004_to_utf8	default	pinned
< row
: string
| sjis_to_euc_jp
: string
| sjis_to_euc_jp	SJIS	EUC_JP	sjis_to_euc_jp	default	pinned
< row
: string
| sjis_to_mic
: string
| sjis_to_mic	SJIS	MULE_INTERNAL	sjis_to_mic	default	pinned
< row
: string
| sjis_to_utf8
: string
| sjis_to_utf8	SJIS	UTF8	sjis_to_utf8	default	pinned
< row
: string
| uhc_to_utf8
: string
| uhc_to_utf8	UHC	UTF8	uhc_to_utf8	default	pinned
< row
: string
| utf8_to_big5
: string
| utf8_to_big5	UTF8	BIG5	utf8_to_big5	default	pinned
< row
: string
| utf8_to_euc_cn
: string
| utf8_to_euc_cn	UTF8	EUC_CN	utf8_to_euc_cn	default	pinned
< row
: string
| utf8_to_euc_jis_2004
: string
| utf8_to_euc_jis_2004	UTF8	EUC_JIS_2004	utf8_to_euc_jis_2004	default	pinned
< row
: string
| utf8_to_euc_jp
: string
| utf8_to_euc_jp	UTF8	EUC_JP	utf8_to_euc_jp	default	pinned
< row
: string
| utf8_to_euc_kr
: string
| utf8_to_euc_kr	UTF8	EUC_KR	utf8_to_euc_kr	default	pinned
< row
: string
| utf8_to_euc_tw
: string
| utf8_to_euc_tw	UTF8	EUC_TW	utf8_to_euc_tw	default	pinned
< row
: string
| utf8_to_gb18030
: string
| utf8_to_gb18030	UTF8	GB18030	utf8_to_gb18030	default	pinned
< row
: string
| utf8_to_gbk
: string
| utf8_to_gbk	UTF8	GBK	utf8_to_gbk	default	pinned
< row
: string
| utf8_to_iso_8859_1
: string
| utf8_to_iso_8859_1	UTF8	LATIN1	utf8_to_iso8859_1	default	pinned
< row
: string
| utf8_to_iso_8859_10
: string
| utf8_to_iso_8859_10	UTF8	LATIN6	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_13
: string
| utf8_to_iso_8859_13	UTF8	LATIN7	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_14
: string
| utf8_to_iso_8859_14	UTF8	LATIN8	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_15
: string
| utf8_to_iso_8859_15	UTF8	LATIN9	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_16
: string
| utf8_to_iso_8859_16	UTF8	LATIN10	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_2
: string
| utf8_to_iso_8859_2	UTF8	LATIN2	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_3
: string
| utf8_to_iso_8859_3	UTF8	LATIN3	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_4
: string
| utf8_to_iso_8859_4	UTF8	LATIN4	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_5
: string
| utf8_to_iso_8859_5	UTF8	ISO_8859_5	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_6
: string
| utf8_to_iso_8859_6	UTF8	ISO_8859_6	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_7
: string
| utf8_to_iso_8859_7	UTF8	ISO_8859_7	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_8
: string
| utf8_to_iso_8859_8	UTF8	ISO_8859_8	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_9
: string
| utf8_to_iso_8859_9	UTF8	LATIN5	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_johab
: string
| utf8_to_johab	UTF8	JOHAB	utf8_to_johab	default	pinned
< row
: string
| utf8_to_koi8_r
: string
| utf8_to_koi8_r	UTF8	KOI8R	utf8_to_koi8r	default	pinned
< row
: string
| utf8_to_koi8_u
: string
| utf8_to_koi8_u	UTF8	KOI8U	utf8_to_koi8u	default	pinned
< row
: string
| utf8_to_shift_jis_2004
: string
| utf8_to_shift_jis_2004	UTF8	SHIFT_JIS_2004	utf8_to_shift_jis_2004	default	pinned
< row
: string
| utf8_to_sjis
: string
| utf8_to_sjis	UTF8	SJIS	utf8_to_sjis	default	pinned
< row
: string
| utf8_to_uhc
: string
| utf8_to_uhc	UTF8	UHC	utf8_to_uhc	default	pinned
< row
: string
| utf8_to_windows_1250
: string
| utf8_to_windows_1250	UTF8	WIN1250	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1251
: string
| utf8_to_windows_1251	UTF8	WIN1251	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1252
: string
| utf8_to_windows_1252	UTF8	WIN1252	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1253
: string
| utf8_to_windows_1253	UTF8	WIN1253	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1254
: string
| utf8_to_windows_1254	UTF8	WIN1254	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1255
: string
| utf8_to_windows_1255	UTF8	WIN1255	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1256
: string
| utf8_to_windows_1256	UTF8	WIN1256	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1257
: string
| utf8_to_windows_1257	UTF8	WIN1257	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1258
: string
| utf8_to_windows_1258	UTF8	WIN1258	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_866
: string
| utf8_to_windows_866	UTF8	WIN866	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_874
: string
| utf8_to_windows_874	UTF8	WIN874	utf8_to_win	default	pinned
< row
: string
| windows_1250_to_iso_8859_2
: string
| windows_1250_to_iso_8859_2	WIN1250	LATIN2	win1250_to_latin2	default	pinned
< row
: string
| windows_1250_to_mic
: string
| windows_1250_to_mic	WIN1250	MULE_INTERNAL	win1250_to_mic	default	pinned
< row
: string
| windows_1250_to_utf8
: string
| windows_1250_to_utf8	WIN1250	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1251_to_iso_8859_5
: string
| windows_1251_to_iso_8859_5	WIN1251	ISO_8859_5	win1251_to_iso	default	pinned
< row
: string
| windows_1251_to_koi8_r
: string
| windows_1251_to_koi8_r	WIN1251	KOI8R	win1251_to_koi8r	default	pinned
< row
: string
| windows_1251_to_mic
: string
| windows_1251_to_mic	WIN1251	MULE_INTERNAL	win1251_to_mic	default	pinned
< row
: string
| windows_1251_to_utf8
: string
| windows_1251_to_utf8	WIN1251	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1251_to_windows_866
: string
| windows_1251_to_windows_866	WIN1251	WIN866	win1251_to_win866	default	pinned
< row
: string
| windows_1252_to_utf8
: string
| windows_1252_to_utf8	WIN1252	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1253_to_utf8
: string
| windows_1253_to_utf8	WIN1253	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1254_to_utf8
: string
| windows_1254_to_utf8	WIN1254	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1255_to_utf8
: string
| windows_1255_to_utf8	WIN1255	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1256_to_utf8
: string
| windows_1256_to_utf8	WIN1256	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1257_to_utf8
: string
| windows_1257_to_utf8	WIN1257	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1258_to_utf8
: string
| windows_1258_to_utf8	WIN1258	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_866_to_iso_8859_5
: string
| windows_866_to_iso_8859_5	WIN866	ISO_8859_5	win866_to_iso	default	pinned
< row
: string
| windows_866_to_koi8_r
: string
| windows_866_to_koi8_r	WIN866	KOI8R	win866_to_koi8r	default	pinned
< row
: string
| windows_866_to_mic
: string
| windows_866_to_mic	WIN866	MULE_INTERNAL	win866_to_mic	default	pinned
< row
: string
| windows_866_to_utf8
: string
| windows_866_to_utf8	WIN866	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_866_to_windows_1251
: string
| windows_866_to_windows_1251	WIN866	WIN1251	win866_to_win1251	default	pinned
< row
: string
| windows_874_to_utf8
: string
| windows_874_to_utf8	WIN874	UTF8	win_to_utf8	default	pinned

== TestConversionBuiltins pg15#1
> query
| SELECT count(*) FROM pg_conversion WHERE connamespace <> 'pg_catalog'::regnamespace
< result
< column "count" "INT8"
< row
: int64 0
> query
| SELECT c.conname, concat_ws(E'\t', c.conname, pg_encoding_to_char(c.conforencoding),
|     pg_encoding_to_char(c.contoencoding), c.conproc::regproc, CASE WHEN c.condefault THEN 'default' ELSE '' END,
|     CASE WHEN CASE WHEN current_setting('server_version_num')::int >= 150000 THEN c.oid < 12000
|   ELSE EXISTS (SELECT 1 FROM pg_depend pd WHERE pd.deptype = 'p' AND pd.refclassid = 'pg_conversion'::regclass AND pd.refobjid = c.oid) END THEN 'pinned' ELSE '' END)
|   FROM pg_conversion c ORDER BY c.conname
< result
< column "conname" "NAME"
< column "concat_ws" "TEXT"
< row
: string
| big5_to_euc_tw
: string
| big5_to_euc_tw	BIG5	EUC_TW	big5_to_euc_tw	default	pinned
< row
: string
| big5_to_mic
: string
| big5_to_mic	BIG5	MULE_INTERNAL	big5_to_mic	default	pinned
< row
: string
| big5_to_utf8
: string
| big5_to_utf8	BIG5	UTF8	big5_to_utf8	default	pinned
< row
: string
| euc_cn_to_mic
: string
| euc_cn_to_mic	EUC_CN	MULE_INTERNAL	euc_cn_to_mic	default	pinned
< row
: string
| euc_cn_to_utf8
: string
| euc_cn_to_utf8	EUC_CN	UTF8	euc_cn_to_utf8	default	pinned
< row
: string
| euc_jis_2004_to_shift_jis_2004
: string
| euc_jis_2004_to_shift_jis_2004	EUC_JIS_2004	SHIFT_JIS_2004	euc_jis_2004_to_shift_jis_2004	default	pinned
< row
: string
| euc_jis_2004_to_utf8
: string
| euc_jis_2004_to_utf8	EUC_JIS_2004	UTF8	euc_jis_2004_to_utf8	default	pinned
< row
: string
| euc_jp_to_mic
: string
| euc_jp_to_mic	EUC_JP	MULE_INTERNAL	euc_jp_to_mic	default	pinned
< row
: string
| euc_jp_to_sjis
: string
| euc_jp_to_sjis	EUC_JP	SJIS	euc_jp_to_sjis	default	pinned
< row
: string
| euc_jp_to_utf8
: string
| euc_jp_to_utf8	EUC_JP	UTF8	euc_jp_to_utf8	default	pinned
< row
: string
| euc_kr_to_mic
: string
| euc_kr_to_mic	EUC_KR	MULE_INTERNAL	euc_kr_to_mic	default	pinned
< row
: string
| euc_kr_to_utf8
: string
| euc_kr_to_utf8	EUC_KR	UTF8	euc_kr_to_utf8	default	pinned
< row
: string
| euc_tw_to_big5
: string
| euc_tw_to_big5	EUC_TW	BIG5	euc_tw_to_big5	default	pinned
< row
: string
| euc_tw_to_mic
: string
| euc_tw_to_mic	EUC_TW	MULE_INTERNAL	euc_tw_to_mic	default	pinned
< row
: string
| euc_tw_to_utf8
: string
| euc_tw_to_utf8	EUC_TW	UTF8	euc_tw_to_utf8	default	pinned
< row
: string
| gb18030_to_utf8
: string
| gb18030_to_utf8	GB18030	UTF8	gb18030_to_utf8	default	pinned
< row
: string
| gbk_to_utf8
: string
| gbk_to_utf8	GBK	UTF8	gbk_to_utf8	default	pinned
< row
: string
| iso_8859_10_to_utf8
: string
| iso_8859_10_to_utf8	LATIN6	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_13_to_utf8
: string
| iso_8859_13_to_utf8	LATIN7	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_14_to_utf8
: string
| iso_8859_14_to_utf8	LATIN8	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_15_to_utf8
: string
| iso_8859_15_to_utf8	LATIN9	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_16_to_utf8
: string
| iso_8859_16_to_utf8	LATIN10	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_1_to_mic
: string
| iso_8859_1_to_mic	LATIN1	MULE_INTERNAL	latin1_to_mic	default	pinned
< row
: string
| iso_8859_1_to_utf8
: string
| iso_8859_1_to_utf8	LATIN1	UTF8	iso8859_1_to_utf8	default	pinned
< row
: string
| iso_8859_2_to_mic
: string
| iso_8859_2_to_mic	LATIN2	MULE_INTERNAL	latin2_to_mic	default	pinned
< row
: string
| iso_8859_2_to_utf8
: string
| iso_8859_2_to_utf8	LATIN2	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_2_to_windows_1250
: string
| iso_8859_2_to_windows_1250	LATIN2	WIN1250	latin2_to_win1250	default	pinned
< row
: string
| iso_8859_3_to_mic
: string
| iso_8859_3_to_mic	LATIN3	MULE_INTERNAL	latin3_to_mic	default	pinned
< row
: string
| iso_8859_3_to_utf8
: string
| iso_8859_3_to_utf8	LATIN3	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_4_to_mic
: string
| iso_8859_4_to_mic	LATIN4	MULE_INTERNAL	latin4_to_mic	default	pinned
< row
: string
| iso_8859_4_to_utf8
: string
| iso_8859_4_to_utf8	LATIN4	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_5_to_koi8_r
: string
| iso_8859_5_to_koi8_r	ISO_8859_5	KOI8R	iso_to_koi8r	default	pinned
< row
: string
| iso_8859_5_to_mic
: string
| iso_8859_5_to_mic	ISO_8859_5	MULE_INTERNAL	iso_to_mic	default	pinned
< row
: string
| iso_8859_5_to_utf8
: string
| iso_8859_5_to_utf8	ISO_8859_5	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_5_to_windows_1251
: string
| iso_8859_5_to_windows_1251	ISO_8859_5	WIN1251	iso_to_win1251	default	pinned
< row
: string
| iso_8859_5_to_windows_866
: string
| iso_8859_5_to_windows_866	ISO_8859_5	WIN866	iso_to_win866	default	pinned
< row
: string
| iso_8859_6_to_utf8
: string
| iso_8859_6_to_utf8	ISO_8859_6	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_7_to_utf8
: string
| iso_8859_7_to_utf8	ISO_8859_7	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_8_to_utf8
: string
| iso_8859_8_to_utf8	ISO_8859_8	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_9_to_utf8
: string
| iso_8859_9_to_utf8	LATIN5	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| johab_to_utf8
: string
| johab_to_utf8	JOHAB	UTF8	johab_to_utf8	default	pinned
< row
: string
| koi8_r_to_iso_8859_5
: string
| koi8_r_to_iso_8859_5	KOI8R	ISO_8859_5	koi8r_to_iso	default	pinned
< row
: string
| koi8_r_to_mic
: string
| koi8_r_to_mic	KOI8R	MULE_INTERNAL	koi8r_to_mic	default	pinned
< row
: string
| koi8_r_to_utf8
: string
| koi8_r_to_utf8	KOI8R	UTF8	koi8r_to_utf8	default	pinned
< row
: string
| koi8_r_to_windows_1251
: string
| koi8_r_to_windows_1251	KOI8R	WIN1251	koi8r_to_win1251	default	pinned
< row
: string
| koi8_r_to_windows_866
: string
| koi8_r_to_windows_866	KOI8R	WIN866	koi8r_to_win866	default	pinned
< row
: string
| koi8_u_to_utf8
: string
| koi8_u_to_utf8	KOI8U	UTF8	koi8u_to_utf8	default	pinned
< row
: string
| mic_to_big5
: string
| mic_to_big5	MULE_INTERNAL	BIG5	mic_to_big5	default	pinned
< row
: string
| mic_to_euc_cn
: string
| mic_to_euc_cn	MULE_INTERNAL	EUC_CN	mic_to_euc_cn	default	pinned
< row
: string
| mic_to_euc_jp
: string
| mic_to_euc_jp	MULE_INTERNAL	EUC_JP	mic_to_euc_jp	default	pinned
< row
: string
| mic_to_euc_kr
: string
| mic_to_euc_kr	MULE_INTERNAL	EUC_KR	mic_to_euc_kr	default	pinned
< row
: string
| mic_to_euc_tw
: string
| mic_to_euc_tw	MULE_INTERNAL	EUC_TW	mic_to_euc_tw	default	pinned
< row
: string
| mic_to_iso_8859_1
: string
| mic_to_iso_8859_1	MULE_INTERNAL	LATIN1	mic_to_latin1	default	pinned
< row
: string
| mic_to_iso_8859_2
: string
| mic_to_iso_8859_2	MULE_INTERNAL	LATIN2	mic_to_latin2	default	pinned
< row
: string
| mic_to_iso_8859_3
: string
| mic_to_iso_8859_3	MULE_INTERNAL	LATIN3	mic_to_latin3	default	pinned
< row
: string
| mic_to_iso_8859_4
: string
| mic_to_iso_8859_4	MULE_INTERNAL	LATIN4	mic_to_latin4	default	pinned
< row
: string
| mic_to_iso_8859_5
: string
| mic_to_iso_8859_5	MULE_INTERNAL	ISO_8859_5	mic_to_iso	default	pinned
< row
: string
| mic_to_koi8_r
: string
| mic_to_koi8_r	MULE_INTERNAL	KOI8R	mic_to_koi8r	default	pinned
< row
: string
| mic_to_sjis
: string
| mic_to_sjis	MULE_INTERNAL	SJIS	mic_to_sjis	default	pinned
< row
: string
| mic_to_windows_1250
: string
| mic_to_windows_1250	MULE_INTERNAL	WIN1250	mic_to_win1250	default	pinned
< row
: string
| mic_to_windows_1251
: string
| mic_to_windows_1251	MULE_INTERNAL	WIN1251	mic_to_win1251	default	pinned
< row
: string
| mic_to_windows_866
: string
| mic_to_windows_866	MULE_INTERNAL	WIN866	mic_to_win866	default	pinned
< row
: string
| shift_jis_2004_to_euc_jis_2004
: string
| shift_jis_2004_to_euc_jis_2004	SHIFT_JIS_2004	EUC_JIS_2004	shift_jis_2004_to_euc_jis_2004	default	pinned
< row
: string
| shift_jis_2004_to_utf8
: string
| shift_jis_2004_to_utf8	SHIFT_JIS_2004	UTF8	shift_jis_2004_to_utf8	default	pinned
< row
: string
| sjis_to_euc_jp
: string
| sjis_to_euc_jp	SJIS	EUC_JP	sjis_to_euc_jp	default	pinned
< row
: string
| sjis_to_mic
: string
| sjis_to_mic	SJIS	MULE_INTERNAL	sjis_to_mic	default	pinned
< row
: string
| sjis_to_utf8
: string
| sjis_to_utf8	SJIS	UTF8	sjis_to_utf8	default	pinned
< row
: string
| uhc_to_utf8
: string
| uhc_to_utf8	UHC	UTF8	uhc_to_utf8	default	pinned
< row
: string
| utf8_to_big5
: string
| utf8_to_big5	UTF8	BIG5	utf8_to_big5	default	pinned
< row
: string
| utf8_to_euc_cn
: string
| utf8_to_euc_cn	UTF8	EUC_CN	utf8_to_euc_cn	default	pinned
< row
: string
| utf8_to_euc_jis_2004
: string
| utf8_to_euc_jis_2004	UTF8	EUC_JIS_2004	utf8_to_euc_jis_2004	default	pinned
< row
: string
| utf8_to_euc_jp
: string
| utf8_to_euc_jp	UTF8	EUC_JP	utf8_to_euc_jp	default	pinned
< row
: string
| utf8_to_euc_kr
: string
| utf8_to_euc_kr	UTF8	EUC_KR	utf8_to_euc_kr	default	pinned
< row
: string
| utf8_to_euc_tw
: string
| utf8_to_euc_tw	UTF8	EUC_TW	utf8_to_euc_tw	default	pinned
< row
: string
| utf8_to_gb18030
: string
| utf8_to_gb18030	UTF8	GB18030	utf8_to_gb18030	default	pinned
< row
: string
| utf8_to_gbk
: string
| utf8_to_gbk	UTF8	GBK	utf8_to_gbk	default	pinned
< row
: string
| utf8_to_iso_8859_1
: string
| utf8_to_iso_8859_1	UTF8	LATIN1	utf8_to_iso8859_1	default	pinned
< row
: string
| utf8_to_iso_8859_10
: string
| utf8_to_iso_8859_10	UTF8	LATIN6	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_13
: string
| utf8_to_iso_8859_13	UTF8	LATIN7	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_14
: string
| utf8_to_iso_8859_14	UTF8	LATIN8	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_15
: string
| utf8_to_iso_8859_15	UTF8	LATIN9	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_16
: string
| utf8_to_iso_8859_16	UTF8	LATIN10	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_2
: string
| utf8_to_iso_8859_2	UTF8	LATIN2	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_3
: string
| utf8_to_iso_8859_3	UTF8	LATIN3	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_4
: string
| utf8_to_iso_8859_4	UTF8	LATIN4	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_5
: string
| utf8_to_iso_8859_5	UTF8	ISO_8859_5	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_6
: string
| utf8_to_iso_8859_6	UTF8	ISO_8859_6	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_7
: string
| utf8_to_iso_8859_7	UTF8	ISO_8859_7	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_8
: string
| utf8_to_iso_8859_8	UTF8	ISO_8859_8	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_9
: string
| utf8_to_iso_8859_9	UTF8	LATIN5	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_johab
: string
| utf8_to_johab	UTF8	JOHAB	utf8_to_johab	default	pinned
< row
: string
| utf8_to_koi8_r
: string
| utf8_to_koi8_r	UTF8	KOI8R	utf8_to_koi8r	default	pinned
< row
: string
| utf8_to_koi8_u
: string
| utf8_to_koi8_u	UTF8	KOI8U	utf8_to_koi8u	default	pinned
< row
: string
| utf8_to_shift_jis_2004
: string
| utf8_to_shift_jis_2004	UTF8	SHIFT_JIS_2004	utf8_to_shift_jis_2004	default	pinned
< row
: string
| utf8_to_sjis
: string
| utf8_to_sjis	UTF8	SJIS	utf8_to_sjis	default	pinned
< row
: string
| utf8_to_uhc
: string
| utf8_to_uhc	UTF8	UHC	utf8_to_uhc	default	pinned
< row
: string
| utf8_to_windows_1250
: string
| utf8_to_windows_1250	UTF8	WIN1250	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1251
: string
| utf8_to_windows_1251	UTF8	WIN1251	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1252
: string
| utf8_to_windows_1252	UTF8	WIN1252	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1253
: string
| utf8_to_windows_1253	UTF8	WIN1253	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1254
: string
| utf8_to_windows_1254	UTF8	WIN1254	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1255
: string
| utf8_to_windows_1255	UTF8	WIN1255	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1256
: string
| utf8_to_windows_1256	UTF8	WIN1256	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1257
: string
| utf8_to_windows_1257	UTF8	WIN1257	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1258
: string
| utf8_to_windows_1258	UTF8	WIN1258	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_866
: string
| utf8_to_windows_866	UTF8	WIN866	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_874
: string
| utf8_to_windows_874	UTF8	WIN874	utf8_to_win	default	pinned
< row
: string
| windows_1250_to_iso_8859_2
: string
| windows_1250_to_iso_8859_2	WIN1250	LATIN2	win1250_to_latin2	default	pinned
< row
: string
| windows_1250_to_mic
: string
| windows_1250_to_mic	WIN1250	MULE_INTERNAL	win1250_to_mic	default	pinned
< row
: string
| windows_1250_to_utf8
: string
| windows_1250_to_utf8	WIN1250	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1251_to_iso_8859_5
: string
| windows_1251_to_iso_8859_5	WIN1251	ISO_8859_5	win1251_to_iso	default	pinned
< row
: string
| windows_1251_to_koi8_r
: string
| windows_1251_to_koi8_r	WIN1251	KOI8R	win1251_to_koi8r	default	pinned
< row
: string
| windows_1251_to_mic
: string
| windows_1251_to_mic	WIN1251	MULE_INTERNAL	win1251_to_mic	default	pinned
< row
: string
| windows_1251_to_utf8
: string
| windows_1251_to_utf8	WIN1251	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1251_to_windows_866
: string
| windows_1251_to_windows_866	WIN1251	WIN866	win1251_to_win866	default	pinned
< row
: string
| windows_1252_to_utf8
: string
| windows_1252_to_utf8	WIN1252	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1253_to_utf8
: string
| windows_1253_to_utf8	WIN1253	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1254_to_utf8
: string
| windows_1254_to_utf8	WIN1254	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1255_to_utf8
: string
| windows_1255_to_utf8	WIN1255	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1256_to_utf8
: string
| windows_1256_to_utf8	WIN1256	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1257_to_utf8
: string
| windows_1257_to_utf8	WIN1257	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1258_to_utf8
: string
| windows_1258_to_utf8	WIN1258	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_866_to_iso_8859_5
: string
| windows_866_to_iso_8859_5	WIN866	ISO_8859_5	win866_to_iso	default	pinned
< row
: string
| windows_866_to_koi8_r
: string
| windows_866_to_koi8_r	WIN866	KOI8R	win866_to_koi8r	default	pinned
< row
: string
| windows_866_to_mic
: string
| windows_866_to_mic	WIN866	MULE_INTERNAL	win866_to_mic	default	pinned
< row
: string
| windows_866_to_utf8
: string
| windows_866_to_utf8	WIN866	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_866_to_windows_1251
: string
| windows_866_to_windows_1251	WIN866	WIN1251	win866_to_win1251	default	pinned
< row
: string
| windows_874_to_utf8
: string
| windows_874_to_utf8	WIN874	UTF8	win_to_utf8	default	pinned

== TestConversionBuiltins pg16#1
> query
| SELECT count(*) FROM pg_conversion WHERE connamespace <> 'pg_catalog'::regnamespace
< result
< column "count" "INT8"
< row
: int64 0
> query
| SELECT c.conname, concat_ws(E'\t', c.conname, pg_encoding_to_char(c.conforencoding),
|     pg_encoding_to_char(c.contoencoding), c.conproc::regproc, CASE WHEN c.condefault THEN 'default' ELSE '' END,
|     CASE WHEN CASE WHEN current_setting('server_version_num')::int >= 150000 THEN c.oid < 12000
|   ELSE EXISTS (SELECT 1 FROM pg_depend pd WHERE pd.deptype = 'p' AND pd.refclassid = 'pg_conversion'::regclass AND pd.refobjid = c.oid) END THEN 'pinned' ELSE '' END)
|   FROM pg_conversion c ORDER BY c.conname
< result
< column "conname" "NAME"
< column "concat_ws" "TEXT"
< row
: string
| big5_to_euc_tw
: string
| big5_to_euc_tw	BIG5	EUC_TW	big5_to_euc_tw	default	pinned
< row
: string
| big5_to_mic
: string
| big5_to_mic	BIG5	MULE_INTERNAL	big5_to_mic	default	pinned
< row
: string
| big5_to_utf8
: string
| big5_to_utf8	BIG5	UTF8	big5_to_utf8	default	pinned
< row
: string
| euc_cn_to_mic
: string
| euc_cn_to_mic	EUC_CN	MULE_INTERNAL	euc_cn_to_mic	default	pinned
< row
: string
| euc_cn_to_utf8
: string
| euc_cn_to_utf8	EUC_CN	UTF8	euc_cn_to_utf8	default	pinned
< row
: string
| euc_jis_2004_to_shift_jis_2004
: string
| euc_jis_2004_to_shift_jis_2004	EUC_JIS_2004	SHIFT_JIS_2004	euc_jis_2004_to_shift_jis_2004	default	pinned
< row
: string
| euc_jis_2004_to_utf8
: string
| euc_jis_2004_to_utf8	EUC_JIS_2004	UTF8	euc_jis_2004_to_utf8	default	pinned
< row
: string
| euc_jp_to_mic
: string
| euc_jp_to_mic	EUC_JP	MULE_INTERNAL	euc_jp_to_mic	default	pinned
< row
: string
| euc_jp_to_sjis
: string
| euc_jp_to_sjis	EUC_JP	SJIS	euc_jp_to_sjis	default	pinned
< row
: string
| euc_jp_to_utf8
: string
| euc_jp_to_utf8	EUC_JP	UTF8	euc_jp_to_utf8	default	pinned
< row
: string
| euc_kr_to_mic
: string
| euc_kr_to_mic	EUC_KR	MULE_INTERNAL	euc_kr_to_mic	default	pinned
< row
: string
| euc_kr_to_utf8
: string
| euc_kr_to_utf8	EUC_KR	UTF8	euc_kr_to_utf8	default	pinned
< row
: string
| euc_tw_to_big5
: string
| euc_tw_to_big5	EUC_TW	BIG5	euc_tw_to_big5	default	pinned
< row
: string
| euc_tw_to_mic
: string
| euc_tw_to_mic	EUC_TW	MULE_INTERNAL	euc_tw_to_mic	default	pinned
< row
: string
| euc_tw_to_utf8
: string
| euc_tw_to_utf8	EUC_TW	UTF8	euc_tw_to_utf8	default	pinned
< row
: string
| gb18030_to_utf8
: string
| gb18030_to_utf8	GB18030	UTF8	gb18030_to_utf8	default	pinned
< row
: string
| gbk_to_utf8
: string
| gbk_to_utf8	GBK	UTF8	gbk_to_utf8	default	pinned
< row
: string
| iso_8859_10_to_utf8
: string
| iso_8859_10_to_utf8	LATIN6	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_13_to_utf8
: string
| iso_8859_13_to_utf8	LATIN7	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_14_to_utf8
: string
| iso_8859_14_to_utf8	LATIN8	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_15_to_utf8
: string
| iso_8859_15_to_utf8	LATIN9	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_16_to_utf8
: string
| iso_8859_16_to_utf8	LATIN10	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_1_to_mic
: string
| iso_8859_1_to_mic	LATIN1	MULE_INTERNAL	latin1_to_mic	default	pinned
< row
: string
| iso_8859_1_to_utf8
: string
| iso_8859_1_to_utf8	LATIN1	UTF8	iso8859_1_to_utf8	default	pinned
< row
: string
| iso_8859_2_to_mic
: string
| iso_8859_2_to_mic	LATIN2	MULE_INTERNAL	latin2_to_mic	default	pinned
< row
: string
| iso_8859_2_to_utf8
: string
| iso_8859_2_to_utf8	LATIN2	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_2_to_windows_1250
: string
| iso_8859_2_to_windows_1250	LATIN2	WIN1250	latin2_to_win1250	default	pinned
< row
: string
| iso_8859_3_to_mic
: string
| iso_8859_3_to_mic	LATIN3	MULE_INTERNAL	latin3_to_mic	default	pinned
< row
: string
| iso_8859_3_to_utf8
: string
| iso_8859_3_to_utf8	LATIN3	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_4_to_mic
: string
| iso_8859_4_to_mic	LATIN4	MULE_INTERNAL	latin4_to_mic	default	pinned
< row
: string
| iso_8859_4_to_utf8
: string
| iso_8859_4_to_utf8	LATIN4	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_5_to_koi8_r
: string
| iso_8859_5_to_koi8_r	ISO_8859_5	KOI8R	iso_to_koi8r	default	pinned
< row
: string
| iso_8859_5_to_mic
: string
| iso_8859_5_to_mic	ISO_8859_5	MULE_INTERNAL	iso_to_mic	default	pinned
< row
: string
| iso_8859_5_to_utf8
: string
| iso_8859_5_to_utf8	ISO_8859_5	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_5_to_windows_1251
: string
| iso_8859_5_to_windows_1251	ISO_8859_5	WIN1251	iso_to_win1251	default	pinned
< row
: string
| iso_8859_5_to_windows_866
: string
| iso_8859_5_to_windows_866	ISO_8859_5	WIN866	iso_to_win866	default	pinned
< row
: string
| iso_8859_6_to_utf8
: string
| iso_8859_6_to_utf8	ISO_8859_6	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_7_to_utf8
: string
| iso_8859_7_to_utf8	ISO_8859_7	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_8_to_utf8
: string
| iso_8859_8_to_utf8	ISO_8859_8	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_9_to_utf8
: string
| iso_8859_9_to_utf8	LATIN5	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| johab_to_utf8
: string
| johab_to_utf8	JOHAB	UTF8	johab_to_utf8	default	pinned
< row
: string
| koi8_r_to_iso_8859_5
: string
| koi8_r_to_iso_8859_5	KOI8R	ISO_8859_5	koi8r_to_iso	default	pinned
< row
: string
| koi8_r_to_mic
: string
| koi8_r_to_mic	KOI8R	MULE_INTERNAL	koi8r_to_mic	default	pinned
< row
: string
| koi8_r_to_utf8
: string
| koi8_r_to_utf8	KOI8R	UTF8	koi8r_to_utf8	default	pinned
< row
: string
| koi8_r_to_windows_1251
: string
| koi8_r_to_windows_1251	KOI8R	WIN1251	koi8r_to_win1251	default	pinned
< row
: string
| koi8_r_to_windows_866
: string
| koi8_r_to_windows_866	KOI8R	WIN866	koi8r_to_win866	default	pinned
< row
: string
| koi8_u_to_utf8
: string
| koi8_u_to_utf8	KOI8U	UTF8	koi8u_to_utf8	default	pinned
< row
: string
| mic_to_big5
: string
| mic_to_big5	MULE_INTERNAL	BIG5	mic_to_big5	default	pinned
< row
: string
| mic_to_euc_cn
: string
| mic_to_euc_cn	MULE_INTERNAL	EUC_CN	mic_to_euc_cn	default	pinned
< row
: string
| mic_to_euc_jp
: string
| mic_to_euc_jp	MULE_INTERNAL	EUC_JP	mic_to_euc_jp	default	pinned
< row
: string
| mic_to_euc_kr
: string
| mic_to_euc_kr	MULE_INTERNAL	EUC_KR	mic_to_euc_kr	default	pinned
< row
: string
| mic_to_euc_tw
: string
| mic_to_euc_tw	MULE_INTERNAL	EUC_TW	mic_to_euc_tw	default	pinned
< row
: string
| mic_to_iso_8859_1
: string
| mic_to_iso_8859_1	MULE_INTERNAL	LATIN1	mic_to_latin1	default	pinned
< row
: string
| mic_to_iso_8859_2
: string
| mic_to_iso_8859_2	MULE_INTERNAL	LATIN2	mic_to_latin2	default	pinned
< row
: string
| mic_to_iso_8859_3
: string
| mic_to_iso_8859_3	MULE_INTERNAL	LATIN3	mic_to_latin3	default	pinned
< row
: string
| mic_to_iso_8859_4
: string
| mic_to_iso_8859_4	MULE_INTERNAL	LATIN4	mic_to_latin4	default	pinned
< row
: string
| mic_to_iso_8859_5
: string
| mic_to_iso_8859_5	MULE_INTERNAL	ISO_8859_5	mic_to_iso	default	pinned
< row
: string
| mic_to_koi8_r
: string
| mic_to_koi8_r	MULE_INTERNAL	KOI8R	mic_to_koi8r	default	pinned
< row
: string
| mic_to_sjis
: string
| mic_to_sjis	MULE_INTERNAL	SJIS	mic_to_sjis	default	pinned
< row
: string
| mic_to_windows_1250
: string
| mic_to_windows_1250	MULE_INTERNAL	WIN1250	mic_to_win1250	default	pinned
< row
: string
| mic_to_windows_1251
: string
| mic_to_windows_1251	MULE_INTERNAL	WIN1251	mic_to_win1251	default	pinned
< row
: string
| mic_to_windows_866
: string
| mic_to_windows_866	MULE_INTERNAL	WIN866	mic_to_win866	default	pinned
< row
: string
| shift_jis_2004_to_euc_jis_2004
: string
| shift_jis_2004_to_euc_jis_2004	SHIFT_JIS_2004	EUC_JIS_2004	shift_jis_2004_to_euc_jis_2004	default	pinned
< row
: string
| shift_jis_2004_to_utf8
: string
| shift_jis_2004_to_utf8	SHIFT_JIS_2004	UTF8	shift_jis_2004_to_utf8	default	pinned
< row
: string
| sjis_to_euc_jp
: string
| sjis_to_euc_jp	SJIS	EUC_JP	sjis_to_euc_jp	default	pinned
< row
: string
| sjis_to_mic
: string
| sjis_to_mic	SJIS	MULE_INTERNAL	sjis_to_mic	default	pinned
< row
: string
| sjis_to_utf8
: string
| sjis_to_utf8	SJIS	UTF8	sjis_to_utf8	default	pinned
< row
: string
| uhc_to_utf8
: string
| uhc_to_utf8	UHC	UTF8	uhc_to_utf8	default	pinned
< row
: string
| utf8_to_big5
: string
| utf8_to_big5	UTF8	BIG5	utf8_to_big5	default	pinned
< row
: string
| utf8_to_euc_cn
: string
| utf8_to_euc_cn	UTF8	EUC_CN	utf8_to_euc_cn	default	pinned
< row
: string
| utf8_to_euc_jis_2004
: string
| utf8_to_euc_jis_2004	UTF8	EUC_JIS_2004	utf8_to_euc_jis_2004	default	pinned
< row
: string
| utf8_to_euc_jp
: string
| utf8_to_euc_jp	UTF8	EUC_JP	utf8_to_euc_jp	default	pinned
< row
: string
| utf8_to_euc_kr
: string
| utf8_to_euc_kr	UTF8	EUC_KR	utf8_to_euc_kr	default	pinned
< row
: string
| utf8_to_euc_tw
: string
| utf8_to_euc_tw	UTF8	EUC_TW	utf8_to_euc_tw	default	pinned
< row
: string
| utf8_to_gb18030
: string
| utf8_to_gb18030	UTF8	GB18030	utf8_to_gb18030	default	pinned
< row
: string
| utf8_to_gbk
: string
| utf8_to_gbk	UTF8	GBK	utf8_to_gbk	default	pinned
< row
: string
| utf8_to_iso_8859_1
: string
| utf8_to_iso_8859_1	UTF8	LATIN1	utf8_to_iso8859_1	default	pinned
< row
: string
| utf8_to_iso_8859_10
: string
| utf8_to_iso_8859_10	UTF8	LATIN6	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_13
: string
| utf8_to_iso_8859_13	UTF8	LATIN7	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_14
: string
| utf8_to_iso_8859_14	UTF8	LATIN8	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_15
: string
| utf8_to_iso_8859_15	UTF8	LATIN9	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_16
: string
| utf8_to_iso_8859_16	UTF8	LATIN10	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_2
: string
| utf8_to_iso_8859_2	UTF8	LATIN2	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_3
: string
| utf8_to_iso_8859_3	UTF8	LATIN3	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_4
: string
| utf8_to_iso_8859_4	UTF8	LATIN4	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_5
: string
| utf8_to_iso_8859_5	UTF8	ISO_8859_5	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_6
: string
| utf8_to_iso_8859_6	UTF8	ISO_8859_6	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_7
: string
| utf8_to_iso_8859_7	UTF8	ISO_8859_7	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_8
: string
| utf8_to_iso_8859_8	UTF8	ISO_8859_8	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_9
: string
| utf8_to_iso_8859_9	UTF8	LATIN5	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_johab
: string
| utf8_to_johab	UTF8	JOHAB	utf8_to_johab	default	pinned
< row
: string
| utf8_to_koi8_r
: string
| utf8_to_koi8_r	UTF8	KOI8R	utf8_to_koi8r	default	pinned
< row
: string
| utf8_to_koi8_u
: string
| utf8_to_koi8_u	UTF8	KOI8U	utf8_to_koi8u	default	pinned
< row
: string
| utf8_to_shift_jis_2004
: string
| utf8_to_shift_jis_2004	UTF8	SHIFT_JIS_2004	utf8_to_shift_jis_2004	default	pinned
< row
: string
| utf8_to_sjis
: string
| utf8_to_sjis	UTF8	SJIS	utf8_to_sjis	default	pinned
< row
: string
| utf8_to_uhc
: string
| utf8_to_uhc	UTF8	UHC	utf8_to_uhc	default	pinned
< row
: string
| utf8_to_windows_1250
: string
| utf8_to_windows_1250	UTF8	WIN1250	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1251
: string
| utf8_to_windows_1251	UTF8	WIN1251	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1252
: string
| utf8_to_windows_1252	UTF8	WIN1252	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1253
: string
| utf8_to_windows_1253	UTF8	WIN1253	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1254
: string
| utf8_to_windows_1254	UTF8	WIN1254	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1255
: string
| utf8_to_windows_1255	UTF8	WIN1255	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1256
: string
| utf8_to_windows_1256	UTF8	WIN1256	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1257
: string
| utf8_to_windows_1257	UTF8	WIN1257	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1258
: string
| utf8_to_windows_1258	UTF8	WIN1258	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_866
: string
| utf8_to_windows_866	UTF8	WIN866	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_874
: string
| utf8_to_windows_874	UTF8	WIN874	utf8_to_win	default	pinned
< row
: string
| windows_1250_to_iso_8859_2
: string
| windows_1250_to_iso_8859_2	WIN1250	LATIN2	win1250_to_latin2	default	pinned
< row
: string
| windows_1250_to_mic
: string
| windows_1250_to_mic	WIN1250	MULE_INTERNAL	win1250_to_mic	default	pinned
< row
: string
| windows_1250_to_utf8
: string
| windows_1250_to_utf8	WIN1250	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1251_to_iso_8859_5
: string
| windows_1251_to_iso_8859_5	WIN1251	ISO_8859_5	win1251_to_iso	default	pinned
< row
: string
| windows_1251_to_koi8_r
: string
| windows_1251_to_koi8_r	WIN1251	KOI8R	win1251_to_koi8r	default	pinned
< row
: string
| windows_1251_to_mic
: string
| windows_1251_to_mic	WIN1251	MULE_INTERNAL	win1251_to_mic	default	pinned
< row
: string
| windows_1251_to_utf8
: string
| windows_1251_to_utf8	WIN1251	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1251_to_windows_866
: string
| windows_1251_to_windows_866	WIN1251	WIN866	win1251_to_win866	default	pinned
< row
: string
| windows_1252_to_utf8
: string
| windows_1252_to_utf8	WIN1252	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1253_to_utf8
: string
| windows_1253_to_utf8	WIN1253	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1254_to_utf8
: string
| windows_1254_to_utf8	WIN1254	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1255_to_utf8
: string
| windows_1255_to_utf8	WIN1255	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1256_to_utf8
: string
| windows_1256_to_utf8	WIN1256	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1257_to_utf8
: string
| windows_1257_to_utf8	WIN1257	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1258_to_utf8
: string
| windows_1258_to_utf8	WIN1258	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_866_to_iso_8859_5
: string
| windows_866_to_iso_8859_5	WIN866	ISO_8859_5	win866_to_iso	default	pinned
< row
: string
| windows_866_to_koi8_r
: string
| windows_866_to_koi8_r	WIN866	KOI8R	win866_to_koi8r	default	pinned
< row
: string
| windows_866_to_mic
: string
| windows_866_to_mic	WIN866	MULE_INTERNAL	win866_to_mic	default	pinned
< row
: string
| windows_866_to_utf8
: string
| windows_866_to_utf8	WIN866	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_866_to_windows_1251
: string
| windows_866_to_windows_1251	WIN866	WIN1251	win866_to_win1251	default	pinned
< row
: string
| windows_874_to_utf8
: string
| windows_874_to_utf8	WIN874	UTF8	win_to_utf8	default	pinned

== TestConversionBuiltins pg17#1
> query
| SELECT count(*) FROM pg_conversion WHERE connamespace <> 'pg_catalog'::regnamespace
< result
< column "count" "INT8"
< row
: int64 0
> query
| SELECT c.conname, concat_ws(E'\t', c.conname, pg_encoding_to_char(c.conforencoding),
|     pg_encoding_to_char(c.contoencoding), c.conproc::regproc, CASE WHEN c.condefault THEN 'default' ELSE '' END,
|     CASE WHEN CASE WHEN current_setting('server_version_num')::int >= 150000 THEN c.oid < 12000
|   ELSE EXISTS (SELECT 1 FROM pg_depend pd WHERE pd.deptype = 'p' AND pd.refclassid = 'pg_conversion'::regclass AND pd.refobjid = c.oid) END THEN 'pinned' ELSE '' END)
|   FROM pg_conversion c ORDER BY c.conname
< result
< column "conname" "NAME"
< column "concat_ws" "TEXT"
< row
: string
| big5_to_euc_tw
: string
| big5_to_euc_tw	BIG5	EUC_TW	big5_to_euc_tw	default	pinned
< row
: string
| big5_to_mic
: string
| big5_to_mic	BIG5	MULE_INTERNAL	big5_to_mic	default	pinned
< row
: string
| big5_to_utf8
: string
| big5_to_utf8	BIG5	UTF8	big5_to_utf8	default	pinned
< row
: string
| euc_cn_to_mic
: string
| euc_cn_to_mic	EUC_CN	MULE_INTERNAL	euc_cn_to_mic	default	pinned
< row
: string
| euc_cn_to_utf8
: string
| euc_cn_to_utf8	EUC_CN	UTF8	euc_cn_to_utf8	default	pinned
< row
: string
| euc_jis_2004_to_shift_jis_2004
: string
| euc_jis_2004_to_shift_jis_2004	EUC_JIS_2004	SHIFT_JIS_2004	euc_jis_2004_to_shift_jis_2004	default	pinned
< row
: string
| euc_jis_2004_to_utf8
: string
| euc_jis_2004_to_utf8	EUC_JIS_2004	UTF8	euc_jis_2004_to_utf8	default	pinned
< row
: string
| euc_jp_to_mic
: string
| euc_jp_to_mic	EUC_JP	MULE_INTERNAL	euc_jp_to_mic	default	pinned
< row
: string
| euc_jp_to_sjis
: string
| euc_jp_to_sjis	EUC_JP	SJIS	euc_jp_to_sjis	default	pinned
< row
: string
| euc_jp_to_utf8
: string
| euc_jp_to_utf8	EUC_JP	UTF8	euc_jp_to_utf8	default	pinned
< row
: string
| euc_kr_to_mic
: string
| euc_kr_to_mic	EUC_KR	MULE_INTERNAL	euc_kr_to_mic	default	pinned
< row
: string
| euc_kr_to_utf8
: string
| euc_kr_to_utf8	EUC_KR	UTF8	euc_kr_to_utf8	default	pinned
< row
: string
| euc_tw_to_big5
: string
| euc_tw_to_big5	EUC_TW	BIG5	euc_tw_to_big5	default	pinned
< row
: string
| euc_tw_to_mic
: string
| euc_tw_to_mic	EUC_TW	MULE_INTERNAL	euc_tw_to_mic	default	pinned
< row
: string
| euc_tw_to_utf8
: string
| euc_tw_to_utf8	EUC_TW	UTF8	euc_tw_to_utf8	default	pinned
< row
: string
| gb18030_to_utf8
: string
| gb18030_to_utf8	GB18030	UTF8	gb18030_to_utf8	default	pinned
< row
: string
| gbk_to_utf8
: string
| gbk_to_utf8	GBK	UTF8	gbk_to_utf8	default	pinned
< row
: string
| iso_8859_10_to_utf8
: string
| iso_8859_10_to_utf8	LATIN6	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_13_to_utf8
: string
| iso_8859_13_to_utf8	LATIN7	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_14_to_utf8
: string
| iso_8859_14_to_utf8	LATIN8	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_15_to_utf8
: string
| iso_8859_15_to_utf8	LATIN9	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_16_to_utf8
: string
| iso_8859_16_to_utf8	LATIN10	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_1_to_mic
: string
| iso_8859_1_to_mic	LATIN1	MULE_INTERNAL	latin1_to_mic	default	pinned
< row
: string
| iso_8859_1_to_utf8
: string
| iso_8859_1_to_utf8	LATIN1	UTF8	iso8859_1_to_utf8	default	pinned
< row
: string
| iso_8859_2_to_mic
: string
| iso_8859_2_to_mic	LATIN2	MULE_INTERNAL	latin2_to_mic	default	pinned
< row
: string
| iso_8859_2_to_utf8
: string
| iso_8859_2_to_utf8	LATIN2	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_2_to_windows_1250
: string
| iso_8859_2_to_windows_1250	LATIN2	WIN1250	latin2_to_win1250	default	pinned
< row
: string
| iso_8859_3_to_mic
: string
| iso_8859_3_to_mic	LATIN3	MULE_INTERNAL	latin3_to_mic	default	pinned
< row
: string
| iso_8859_3_to_utf8
: string
| iso_8859_3_to_utf8	LATIN3	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_4_to_mic
: string
| iso_8859_4_to_mic	LATIN4	MULE_INTERNAL	latin4_to_mic	default	pinned
< row
: string
| iso_8859_4_to_utf8
: string
| iso_8859_4_to_utf8	LATIN4	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_5_to_koi8_r
: string
| iso_8859_5_to_koi8_r	ISO_8859_5	KOI8R	iso_to_koi8r	default	pinned
< row
: string
| iso_8859_5_to_mic
: string
| iso_8859_5_to_mic	ISO_8859_5	MULE_INTERNAL	iso_to_mic	default	pinned
< row
: string
| iso_8859_5_to_utf8
: string
| iso_8859_5_to_utf8	ISO_8859_5	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_5_to_windows_1251
: string
| iso_8859_5_to_windows_1251	ISO_8859_5	WIN1251	iso_to_win1251	default	pinned
< row
: string
| iso_8859_5_to_windows_866
: string
| iso_8859_5_to_windows_866	ISO_8859_5	WIN866	iso_to_win866	default	pinned
< row
: string
| iso_8859_6_to_utf8
: string
| iso_8859_6_to_utf8	ISO_8859_6	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_7_to_utf8
: string
| iso_8859_7_to_utf8	ISO_8859_7	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_8_to_utf8
: string
| iso_8859_8_to_utf8	ISO_8859_8	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_9_to_utf8
: string
| iso_8859_9_to_utf8	LATIN5	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| johab_to_utf8
: string
| johab_to_utf8	JOHAB	UTF8	johab_to_utf8	default	pinned
< row
: string
| koi8_r_to_iso_8859_5
: string
| koi8_r_to_iso_8859_5	KOI8R	ISO_8859_5	koi8r_to_iso	default	pinned
< row
: string
| koi8_r_to_mic
: string
| koi8_r_to_mic	KOI8R	MULE_INTERNAL	koi8r_to_mic	default	pinned
< row
: string
| koi8_r_to_utf8
: string
| koi8_r_to_utf8	KOI8R	UTF8	koi8r_to_utf8	default	pinned
< row
: string
| koi8_r_to_windows_1251
: string
| koi8_r_to_windows_1251	KOI8R	WIN1251	koi8r_to_win1251	default	pinned
< row
: string
| koi8_r_to_windows_866
: string
| koi8_r_to_windows_866	KOI8R	WIN866	koi8r_to_win866	default	pinned
< row
: string
| koi8_u_to_utf8
: string
| koi8_u_to_utf8	KOI8U	UTF8	koi8u_to_utf8	default	pinned
< row
: string
| mic_to_big5
: string
| mic_to_big5	MULE_INTERNAL	BIG5	mic_to_big5	default	pinned
< row
: string
| mic_to_euc_cn
: string
| mic_to_euc_cn	MULE_INTERNAL	EUC_CN	mic_to_euc_cn	default	pinned
< row
: string
| mic_to_euc_jp
: string
| mic_to_euc_jp	MULE_INTERNAL	EUC_JP	mic_to_euc_jp	default	pinned
< row
: string
| mic_to_euc_kr
: string
| mic_to_euc_kr	MULE_INTERNAL	EUC_KR	mic_to_euc_kr	default	pinned
< row
: string
| mic_to_euc_tw
: string
| mic_to_euc_tw	MULE_INTERNAL	EUC_TW	mic_to_euc_tw	default	pinned
< row
: string
| mic_to_iso_8859_1
: string
| mic_to_iso_8859_1	MULE_INTERNAL	LATIN1	mic_to_latin1	default	pinned
< row
: string
| mic_to_iso_8859_2
: string
| mic_to_iso_8859_2	MULE_INTERNAL	LATIN2	mic_to_latin2	default	pinned
< row
: string
| mic_to_iso_8859_3
: string
| mic_to_iso_8859_3	MULE_INTERNAL	LATIN3	mic_to_latin3	default	pinned
< row
: string
| mic_to_iso_8859_4
: string
| mic_to_iso_8859_4	MULE_INTERNAL	LATIN4	mic_to_latin4	default	pinned
< row
: string
| mic_to_iso_8859_5
: string
| mic_to_iso_8859_5	MULE_INTERNAL	ISO_8859_5	mic_to_iso	default	pinned
< row
: string
| mic_to_koi8_r
: string
| mic_to_koi8_r	MULE_INTERNAL	KOI8R	mic_to_koi8r	default	pinned
< row
: string
| mic_to_sjis
: string
| mic_to_sjis	MULE_INTERNAL	SJIS	mic_to_sjis	default	pinned
< row
: string
| mic_to_windows_1250
: string
| mic_to_windows_1250	MULE_INTERNAL	WIN1250	mic_to_win1250	default	pinned
< row
: string
| mic_to_windows_1251
: string
| mic_to_windows_1251	MULE_INTERNAL	WIN1251	mic_to_win1251	default	pinned
< row
: string
| mic_to_windows_866
: string
| mic_to_windows_866	MULE_INTERNAL	WIN866	mic_to_win866	default	pinned
< row
: string
| shift_jis_2004_to_euc_jis_2004
: string
| shift_jis_2004_to_euc_jis_2004	SHIFT_JIS_2004	EUC_JIS_2004	shift_jis_2004_to_euc_jis_2004	default	pinned
< row
: string
| shift_jis_2004_to_utf8
: string
| shift_jis_2004_to_utf8	SHIFT_JIS_2004	UTF8	shift_jis_2004_to_utf8	default	pinned
< row
: string
| sjis_to_euc_jp
: string
| sjis_to_euc_jp	SJIS	EUC_JP	sjis_to_euc_jp	default	pinned
< row
: string
| sjis_to_mic
: string
| sjis_to_mic	SJIS	MULE_INTERNAL	sjis_to_mic	default	pinned
< row
: string
| sjis_to_utf8
: string
| sjis_to_utf8	SJIS	UTF8	sjis_to_utf8	default	pinned
< row
: string
| uhc_to_utf8
: string
| uhc_to_utf8	UHC	UTF8	uhc_to_utf8	default	pinned
< row
: string
| utf8_to_big5
: string
| utf8_to_big5	UTF8	BIG5	utf8_to_big5	default	pinned
< row
: string
| utf8_to_euc_cn
: string
| utf8_to_euc_cn	UTF8	EUC_CN	utf8_to_euc_cn	default	pinned
< row
: string
| utf8_to_euc_jis_2004
: string
| utf8_to_euc_jis_2004	UTF8	EUC_JIS_2004	utf8_to_euc_jis_2004	default	pinned
< row
: string
| utf8_to_euc_jp
: string
| utf8_to_euc_jp	UTF8	EUC_JP	utf8_to_euc_jp	default	pinned
< row
: string
| utf8_to_euc_kr
: string
| utf8_to_euc_kr	UTF8	EUC_KR	utf8_to_euc_kr	default	pinned
< row
: string
| utf8_to_euc_tw
: string
| utf8_to_euc_tw	UTF8	EUC_TW	utf8_to_euc_tw	default	pinned
< row
: string
| utf8_to_gb18030
: string
| utf8_to_gb18030	UTF8	GB18030	utf8_to_gb18030	default	pinned
< row
: string
| utf8_to_gbk
: string
| utf8_to_gbk	UTF8	GBK	utf8_to_gbk	default	pinned
< row
: string
| utf8_to_iso_8859_1
: string
| utf8_to_iso_8859_1	UTF8	LATIN1	utf8_to_iso8859_1	default	pinned
< row
: string
| utf8_to_iso_8859_10
: string
| utf8_to_iso_8859_10	UTF8	LATIN6	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_13
: string
| utf8_to_iso_8859_13	UTF8	LATIN7	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_14
: string
| utf8_to_iso_8859_14	UTF8	LATIN8	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_15
: string
| utf8_to_iso_8859_15	UTF8	LATIN9	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_16
: string
| utf8_to_iso_8859_16	UTF8	LATIN10	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_2
: string
| utf8_to_iso_8859_2	UTF8	LATIN2	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_3
: string
| utf8_to_iso_8859_3	UTF8	LATIN3	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_4
: string
| utf8_to_iso_8859_4	UTF8	LATIN4	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_5
: string
| utf8_to_iso_8859_5	UTF8	ISO_8859_5	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_6
: string
| utf8_to_iso_8859_6	UTF8	ISO_8859_6	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_7
: string
| utf8_to_iso_8859_7	UTF8	ISO_8859_7	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_8
: string
| utf8_to_iso_8859_8	UTF8	ISO_8859_8	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_9
: string
| utf8_to_iso_8859_9	UTF8	LATIN5	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_johab
: string
| utf8_to_johab	UTF8	JOHAB	utf8_to_johab	default	pinned
< row
: string
| utf8_to_koi8_r
: string
| utf8_to_koi8_r	UTF8	KOI8R	utf8_to_koi8r	default	pinned
< row
: string
| utf8_to_koi8_u
: string
| utf8_to_koi8_u	UTF8	KOI8U	utf8_to_koi8u	default	pinned
< row
: string
| utf8_to_shift_jis_2004
: string
| utf8_to_shift_jis_2004	UTF8	SHIFT_JIS_2004	utf8_to_shift_jis_2004	default	pinned
< row
: string
| utf8_to_sjis
: string
| utf8_to_sjis	UTF8	SJIS	utf8_to_sjis	default	pinned
< row
: string
| utf8_to_uhc
: string
| utf8_to_uhc	UTF8	UHC	utf8_to_uhc	default	pinned
< row
: string
| utf8_to_windows_1250
: string
| utf8_to_windows_1250	UTF8	WIN1250	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1251
: string
| utf8_to_windows_1251	UTF8	WIN1251	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1252
: string
| utf8_to_windows_1252	UTF8	WIN1252	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1253
: string
| utf8_to_windows_1253	UTF8	WIN1253	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1254
: string
| utf8_to_windows_1254	UTF8	WIN1254	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1255
: string
| utf8_to_windows_1255	UTF8	WIN1255	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1256
: string
| utf8_to_windows_1256	UTF8	WIN1256	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1257
: string
| utf8_to_windows_1257	UTF8	WIN1257	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1258
: string
| utf8_to_windows_1258	UTF8	WIN1258	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_866
: string
| utf8_to_windows_866	UTF8	WIN866	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_874
: string
| utf8_to_windows_874	UTF8	WIN874	utf8_to_win	default	pinned
< row
: string
| windows_1250_to_iso_8859_2
: string
| windows_1250_to_iso_8859_2	WIN1250	LATIN2	win1250_to_latin2	default	pinned
< row
: string
| windows_1250_to_mic
: string
| windows_1250_to_mic	WIN1250	MULE_INTERNAL	win1250_to_mic	default	pinned
< row
: string
| windows_1250_to_utf8
: string
| windows_1250_to_utf8	WIN1250	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1251_to_iso_8859_5
: string
| windows_1251_to_iso_8859_5	WIN1251	ISO_8859_5	win1251_to_iso	default	pinned
< row
: string
| windows_1251_to_koi8_r
: string
| windows_1251_to_koi8_r	WIN1251	KOI8R	win1251_to_koi8r	default	pinned
< row
: string
| windows_1251_to_mic
: string
| windows_1251_to_mic	WIN1251	MULE_INTERNAL	win1251_to_mic	default	pinned
< row
: string
| windows_1251_to_utf8
: string
| windows_1251_to_utf8	WIN1251	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1251_to_windows_866
: string
| windows_1251_to_windows_866	WIN1251	WIN866	win1251_to_win866	default	pinned
< row
: string
| windows_1252_to_utf8
: string
| windows_1252_to_utf8	WIN1252	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1253_to_utf8
: string
| windows_1253_to_utf8	WIN1253	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1254_to_utf8
: string
| windows_1254_to_utf8	WIN1254	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1255_to_utf8
: string
| windows_1255_to_utf8	WIN1255	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1256_to_utf8
: string
| windows_1256_to_utf8	WIN1256	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1257_to_utf8
: string
| windows_1257_to_utf8	WIN1257	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1258_to_utf8
: string
| windows_1258_to_utf8	WIN1258	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_866_to_iso_8859_5
: string
| windows_866_to_iso_8859_5	WIN866	ISO_8859_5	win866_to_iso	default	pinned
< row
: string
| windows_866_to_koi8_r
: string
| windows_866_to_koi8_r	WIN866	KOI8R	win866_to_koi8r	default	pinned
< row
: string
| windows_866_to_mic
: string
| windows_866_to_mic	WIN866	MULE_INTERNAL	win866_to_mic	default	pinned
< row
: string
| windows_866_to_utf8
: string
| windows_866_to_utf8	WIN866	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_866_to_windows_1251
: string
| windows_866_to_windows_1251	WIN866	WIN1251	win866_to_win1251	default	pinned
< row
: string
| windows_874_to_utf8
: string
| windows_874_to_utf8	WIN874	UTF8	win_to_utf8	default	pinned

== TestConversionBuiltins pg18#1
> query
| SELECT count(*) FROM pg_conversion WHERE connamespace <> 'pg_catalog'::regnamespace
< result
< column "count" "INT8"
< row
: int64 0
> query
| SELECT c.conname, concat_ws(E'\t', c.conname, pg_encoding_to_char(c.conforencoding),
|     pg_encoding_to_char(c.contoencoding), c.conproc::regproc, CASE WHEN c.condefault THEN 'default' ELSE '' END,
|     CASE WHEN CASE WHEN current_setting('server_version_num')::int >= 150000 THEN c.oid < 12000
|   ELSE EXISTS (SELECT 1 FROM pg_depend pd WHERE pd.deptype = 'p' AND pd.refclassid = 'pg_conversion'::regclass AND pd.refobjid = c.oid) END THEN 'pinned' ELSE '' END)
|   FROM pg_conversion c ORDER BY c.conname
< result
< column "conname" "NAME"
< column "concat_ws" "TEXT"
< row
: string
| big5_to_euc_tw
: string
| big5_to_euc_tw	BIG5	EUC_TW	big5_to_euc_tw	default	pinned
< row
: string
| big5_to_mic
: string
| big5_to_mic	BIG5	MULE_INTERNAL	big5_to_mic	default	pinned
< row
: string
| big5_to_utf8
: string
| big5_to_utf8	BIG5	UTF8	big5_to_utf8	default	pinned
< row
: string
| euc_cn_to_mic
: string
| euc_cn_to_mic	EUC_CN	MULE_INTERNAL	euc_cn_to_mic	default	pinned
< row
: string
| euc_cn_to_utf8
: string
| euc_cn_to_utf8	EUC_CN	UTF8	euc_cn_to_utf8	default	pinned
< row
: string
| euc_jis_2004_to_shift_jis_2004
: string
| euc_jis_2004_to_shift_jis_2004	EUC_JIS_2004	SHIFT_JIS_2004	euc_jis_2004_to_shift_jis_2004	default	pinned
< row
: string
| euc_jis_2004_to_utf8
: string
| euc_jis_2004_to_utf8	EUC_JIS_2004	UTF8	euc_jis_2004_to_utf8	default	pinned
< row
: string
| euc_jp_to_mic
: string
| euc_jp_to_mic	EUC_JP	MULE_INTERNAL	euc_jp_to_mic	default	pinned
< row
: string
| euc_jp_to_sjis
: string
| euc_jp_to_sjis	EUC_JP	SJIS	euc_jp_to_sjis	default	pinned
< row
: string
| euc_jp_to_utf8
: string
| euc_jp_to_utf8	EUC_JP	UTF8	euc_jp_to_utf8	default	pinned
< row
: string
| euc_kr_to_mic
: string
| euc_kr_to_mic	EUC_KR	MULE_INTERNAL	euc_kr_to_mic	default	pinned
< row
: string
| euc_kr_to_utf8
: string
| euc_kr_to_utf8	EUC_KR	UTF8	euc_kr_to_utf8	default	pinned
< row
: string
| euc_tw_to_big5
: string
| euc_tw_to_big5	EUC_TW	BIG5	euc_tw_to_big5	default	pinned
< row
: string
| euc_tw_to_mic
: string
| euc_tw_to_mic	EUC_TW	MULE_INTERNAL	euc_tw_to_mic	default	pinned
< row
: string
| euc_tw_to_utf8
: string
| euc_tw_to_utf8	EUC_TW	UTF8	euc_tw_to_utf8	default	pinned
< row
: string
| gb18030_to_utf8
: string
| gb18030_to_utf8	GB18030	UTF8	gb18030_to_utf8	default	pinned
< row
: string
| gbk_to_utf8
: string
| gbk_to_utf8	GBK	UTF8	gbk_to_utf8	default	pinned
< row
: string
| iso_8859_10_to_utf8
: string
| iso_8859_10_to_utf8	LATIN6	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_13_to_utf8
: string
| iso_8859_13_to_utf8	LATIN7	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_14_to_utf8
: string
| iso_8859_14_to_utf8	LATIN8	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_15_to_utf8
: string
| iso_8859_15_to_utf8	LATIN9	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_16_to_utf8
: string
| iso_8859_16_to_utf8	LATIN10	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_1_to_mic
: string
| iso_8859_1_to_mic	LATIN1	MULE_INTERNAL	latin1_to_mic	default	pinned
< row
: string
| iso_8859_1_to_utf8
: string
| iso_8859_1_to_utf8	LATIN1	UTF8	iso8859_1_to_utf8	default	pinned
< row
: string
| iso_8859_2_to_mic
: string
| iso_8859_2_to_mic	LATIN2	MULE_INTERNAL	latin2_to_mic	default	pinned
< row
: string
| iso_8859_2_to_utf8
: string
| iso_8859_2_to_utf8	LATIN2	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_2_to_windows_1250
: string
| iso_8859_2_to_windows_1250	LATIN2	WIN1250	latin2_to_win1250	default	pinned
< row
: string
| iso_8859_3_to_mic
: string
| iso_8859_3_to_mic	LATIN3	MULE_INTERNAL	latin3_to_mic	default	pinned
< row
: string
| iso_8859_3_to_utf8
: string
| iso_8859_3_to_utf8	LATIN3	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_4_to_mic
: string
| iso_8859_4_to_mic	LATIN4	MULE_INTERNAL	latin4_to_mic	default	pinned
< row
: string
| iso_8859_4_to_utf8
: string
| iso_8859_4_to_utf8	LATIN4	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_5_to_koi8_r
: string
| iso_8859_5_to_koi8_r	ISO_8859_5	KOI8R	iso_to_koi8r	default	pinned
< row
: string
| iso_8859_5_to_mic
: string
| iso_8859_5_to_mic	ISO_8859_5	MULE_INTERNAL	iso_to_mic	default	pinned
< row
: string
| iso_8859_5_to_utf8
: string
| iso_8859_5_to_utf8	ISO_8859_5	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_5_to_windows_1251
: string
| iso_8859_5_to_windows_1251	ISO_8859_5	WIN1251	iso_to_win1251	default	pinned
< row
: string
| iso_8859_5_to_windows_866
: string
| iso_8859_5_to_windows_866	ISO_8859_5	WIN866	iso_to_win866	default	pinned
< row
: string
| iso_8859_6_to_utf8
: string
| iso_8859_6_to_utf8	ISO_8859_6	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_7_to_utf8
: string
| iso_8859_7_to_utf8	ISO_8859_7	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_8_to_utf8
: string
| iso_8859_8_to_utf8	ISO_8859_8	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| iso_8859_9_to_utf8
: string
| iso_8859_9_to_utf8	LATIN5	UTF8	iso8859_to_utf8	default	pinned
< row
: string
| johab_to_utf8
: string
| johab_to_utf8	JOHAB	UTF8	johab_to_utf8	default	pinned
< row
: string
| koi8_r_to_iso_8859_5
: string
| koi8_r_to_iso_8859_5	KOI8R	ISO_8859_5	koi8r_to_iso	default	pinned
< row
: string
| koi8_r_to_mic
: string
| koi8_r_to_mic	KOI8R	MULE_INTERNAL	koi8r_to_mic	default	pinned
< row
: string
| koi8_r_to_utf8
: string
| koi8_r_to_utf8	KOI8R	UTF8	koi8r_to_utf8	default	pinned
< row
: string
| koi8_r_to_windows_1251
: string
| koi8_r_to_windows_1251	KOI8R	WIN1251	koi8r_to_win1251	default	pinned
< row
: string
| koi8_r_to_windows_866
: string
| koi8_r_to_windows_866	KOI8R	WIN866	koi8r_to_win866	default	pinned
< row
: string
| koi8_u_to_utf8
: string
| koi8_u_to_utf8	KOI8U	UTF8	koi8u_to_utf8	default	pinned
< row
: string
| mic_to_big5
: string
| mic_to_big5	MULE_INTERNAL	BIG5	mic_to_big5	default	pinned
< row
: string
| mic_to_euc_cn
: string
| mic_to_euc_cn	MULE_INTERNAL	EUC_CN	mic_to_euc_cn	default	pinned
< row
: string
| mic_to_euc_jp
: string
| mic_to_euc_jp	MULE_INTERNAL	EUC_JP	mic_to_euc_jp	default	pinned
< row
: string
| mic_to_euc_kr
: string
| mic_to_euc_kr	MULE_INTERNAL	EUC_KR	mic_to_euc_kr	default	pinned
< row
: string
| mic_to_euc_tw
: string
| mic_to_euc_tw	MULE_INTERNAL	EUC_TW	mic_to_euc_tw	default	pinned
< row
: string
| mic_to_iso_8859_1
: string
| mic_to_iso_8859_1	MULE_INTERNAL	LATIN1	mic_to_latin1	default	pinned
< row
: string
| mic_to_iso_8859_2
: string
| mic_to_iso_8859_2	MULE_INTERNAL	LATIN2	mic_to_latin2	default	pinned
< row
: string
| mic_to_iso_8859_3
: string
| mic_to_iso_8859_3	MULE_INTERNAL	LATIN3	mic_to_latin3	default	pinned
< row
: string
| mic_to_iso_8859_4
: string
| mic_to_iso_8859_4	MULE_INTERNAL	LATIN4	mic_to_latin4	default	pinned
< row
: string
| mic_to_iso_8859_5
: string
| mic_to_iso_8859_5	MULE_INTERNAL	ISO_8859_5	mic_to_iso	default	pinned
< row
: string
| mic_to_koi8_r
: string
| mic_to_koi8_r	MULE_INTERNAL	KOI8R	mic_to_koi8r	default	pinned
< row
: string
| mic_to_sjis
: string
| mic_to_sjis	MULE_INTERNAL	SJIS	mic_to_sjis	default	pinned
< row
: string
| mic_to_windows_1250
: string
| mic_to_windows_1250	MULE_INTERNAL	WIN1250	mic_to_win1250	default	pinned
< row
: string
| mic_to_windows_1251
: string
| mic_to_windows_1251	MULE_INTERNAL	WIN1251	mic_to_win1251	default	pinned
< row
: string
| mic_to_windows_866
: string
| mic_to_windows_866	MULE_INTERNAL	WIN866	mic_to_win866	default	pinned
< row
: string
| shift_jis_2004_to_euc_jis_2004
: string
| shift_jis_2004_to_euc_jis_2004	SHIFT_JIS_2004	EUC_JIS_2004	shift_jis_2004_to_euc_jis_2004	default	pinned
< row
: string
| shift_jis_2004_to_utf8
: string
| shift_jis_2004_to_utf8	SHIFT_JIS_2004	UTF8	shift_jis_2004_to_utf8	default	pinned
< row
: string
| sjis_to_euc_jp
: string
| sjis_to_euc_jp	SJIS	EUC_JP	sjis_to_euc_jp	default	pinned
< row
: string
| sjis_to_mic
: string
| sjis_to_mic	SJIS	MULE_INTERNAL	sjis_to_mic	default	pinned
< row
: string
| sjis_to_utf8
: string
| sjis_to_utf8	SJIS	UTF8	sjis_to_utf8	default	pinned
< row
: string
| uhc_to_utf8
: string
| uhc_to_utf8	UHC	UTF8	uhc_to_utf8	default	pinned
< row
: string
| utf8_to_big5
: string
| utf8_to_big5	UTF8	BIG5	utf8_to_big5	default	pinned
< row
: string
| utf8_to_euc_cn
: string
| utf8_to_euc_cn	UTF8	EUC_CN	utf8_to_euc_cn	default	pinned
< row
: string
| utf8_to_euc_jis_2004
: string
| utf8_to_euc_jis_2004	UTF8	EUC_JIS_2004	utf8_to_euc_jis_2004	default	pinned
< row
: string
| utf8_to_euc_jp
: string
| utf8_to_euc_jp	UTF8	EUC_JP	utf8_to_euc_jp	default	pinned
< row
: string
| utf8_to_euc_kr
: string
| utf8_to_euc_kr	UTF8	EUC_KR	utf8_to_euc_kr	default	pinned
< row
: string
| utf8_to_euc_tw
: string
| utf8_to_euc_tw	UTF8	EUC_TW	utf8_to_euc_tw	default	pinned
< row
: string
| utf8_to_gb18030
: string
| utf8_to_gb18030	UTF8	GB18030	utf8_to_gb18030	default	pinned
< row
: string
| utf8_to_gbk
: string
| utf8_to_gbk	UTF8	GBK	utf8_to_gbk	default	pinned
< row
: string
| utf8_to_iso_8859_1
: string
| utf8_to_iso_8859_1	UTF8	LATIN1	utf8_to_iso8859_1	default	pinned
< row
: string
| utf8_to_iso_8859_10
: string
| utf8_to_iso_8859_10	UTF8	LATIN6	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_13
: string
| utf8_to_iso_8859_13	UTF8	LATIN7	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_14
: string
| utf8_to_iso_8859_14	UTF8	LATIN8	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_15
: string
| utf8_to_iso_8859_15	UTF8	LATIN9	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_16
: string
| utf8_to_iso_8859_16	UTF8	LATIN10	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_2
: string
| utf8_to_iso_8859_2	UTF8	LATIN2	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_3
: string
| utf8_to_iso_8859_3	UTF8	LATIN3	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_4
: string
| utf8_to_iso_8859_4	UTF8	LATIN4	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_5
: string
| utf8_to_iso_8859_5	UTF8	ISO_8859_5	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_6
: string
| utf8_to_iso_8859_6	UTF8	ISO_8859_6	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_7
: string
| utf8_to_iso_8859_7	UTF8	ISO_8859_7	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_8
: string
| utf8_to_iso_8859_8	UTF8	ISO_8859_8	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_iso_8859_9
: string
| utf8_to_iso_8859_9	UTF8	LATIN5	utf8_to_iso8859	default	pinned
< row
: string
| utf8_to_johab
: string
| utf8_to_johab	UTF8	JOHAB	utf8_to_johab	default	pinned
< row
: string
| utf8_to_koi8_r
: string
| utf8_to_koi8_r	UTF8	KOI8R	utf8_to_koi8r	default	pinned
< row
: string
| utf8_to_koi8_u
: string
| utf8_to_koi8_u	UTF8	KOI8U	utf8_to_koi8u	default	pinned
< row
: string
| utf8_to_shift_jis_2004
: string
| utf8_to_shift_jis_2004	UTF8	SHIFT_JIS_2004	utf8_to_shift_jis_2004	default	pinned
< row
: string
| utf8_to_sjis
: string
| utf8_to_sjis	UTF8	SJIS	utf8_to_sjis	default	pinned
< row
: string
| utf8_to_uhc
: string
| utf8_to_uhc	UTF8	UHC	utf8_to_uhc	default	pinned
< row
: string
| utf8_to_windows_1250
: string
| utf8_to_windows_1250	UTF8	WIN1250	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1251
: string
| utf8_to_windows_1251	UTF8	WIN1251	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1252
: string
| utf8_to_windows_1252	UTF8	WIN1252	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1253
: string
| utf8_to_windows_1253	UTF8	WIN1253	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1254
: string
| utf8_to_windows_1254	UTF8	WIN1254	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1255
: string
| utf8_to_windows_1255	UTF8	WIN1255	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1256
: string
| utf8_to_windows_1256	UTF8	WIN1256	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1257
: string
| utf8_to_windows_1257	UTF8	WIN1257	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_1258
: string
| utf8_to_windows_1258	UTF8	WIN1258	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_866
: string
| utf8_to_windows_866	UTF8	WIN866	utf8_to_win	default	pinned
< row
: string
| utf8_to_windows_874
: string
| utf8_to_windows_874	UTF8	WIN874	utf8_to_win	default	pinned
< row
: string
| windows_1250_to_iso_8859_2
: string
| windows_1250_to_iso_8859_2	WIN1250	LATIN2	win1250_to_latin2	default	pinned
< row
: string
| windows_1250_to_mic
: string
| windows_1250_to_mic	WIN1250	MULE_INTERNAL	win1250_to_mic	default	pinned
< row
: string
| windows_1250_to_utf8
: string
| windows_1250_to_utf8	WIN1250	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1251_to_iso_8859_5
: string
| windows_1251_to_iso_8859_5	WIN1251	ISO_8859_5	win1251_to_iso	default	pinned
< row
: string
| windows_1251_to_koi8_r
: string
| windows_1251_to_koi8_r	WIN1251	KOI8R	win1251_to_koi8r	default	pinned
< row
: string
| windows_1251_to_mic
: string
| windows_1251_to_mic	WIN1251	MULE_INTERNAL	win1251_to_mic	default	pinned
< row
: string
| windows_1251_to_utf8
: string
| windows_1251_to_utf8	WIN1251	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1251_to_windows_866
: string
| windows_1251_to_windows_866	WIN1251	WIN866	win1251_to_win866	default	pinned
< row
: string
| windows_1252_to_utf8
: string
| windows_1252_to_utf8	WIN1252	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1253_to_utf8
: string
| windows_1253_to_utf8	WIN1253	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1254_to_utf8
: string
| windows_1254_to_utf8	WIN1254	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1255_to_utf8
: string
| windows_1255_to_utf8	WIN1255	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1256_to_utf8
: string
| windows_1256_to_utf8	WIN1256	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1257_to_utf8
: string
| windows_1257_to_utf8	WIN1257	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_1258_to_utf8
: string
| windows_1258_to_utf8	WIN1258	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_866_to_iso_8859_5
: string
| windows_866_to_iso_8859_5	WIN866	ISO_8859_5	win866_to_iso	default	pinned
< row
: string
| windows_866_to_koi8_r
: string
| windows_866_to_koi8_r	WIN866	KOI8R	win866_to_koi8r	default	pinned
< row
: string
| windows_866_to_mic
: string
| windows_866_to_mic	WIN866	MULE_INTERNAL	win866_to_mic	default	pinned
< row
: string
| windows_866_to_utf8
: string
| windows_866_to_utf8	WIN866	UTF8	win_to_utf8	default	pinned
< row
: string
| windows_866_to_windows_1251
: string
| windows_866_to_windows_1251	WIN866	WIN1251	win866_to_win1251	default	pinned
< row
: string
| windows_874_to_utf8
: string
| windows_874_to_utf8	WIN874	UTF8	win_to_utf8	default	pinned
