-- pin: pg12 postgres:12.22-alpine sha256:7c8f4870583184ebadf7f17a6513620aac5f365a7938dc6a6911c1d5df2f481a REL_12_22
-- pin: pg13 postgres:13.23-alpine sha256:fb9065b6e3e213bdc07edd372a5b2a26245840b7fb65d1fd8b6700106d51805c REL_13_23
-- pin: pg14 postgres:14.25-alpine sha256:14078c4aa0db8e2e8492866138cafd796fc39afd5ecb5b1c6f26a912b07529f5 REL_14_25
-- pin: pg15 postgres:15.20-alpine sha256:5cb339462bde5e6b617acedf6c2a3008f3aadc44a3c0507dd22226ee1279aee8 REL_15_20
-- pin: pg16 postgres:16.16-alpine sha256:0adbf25a9e96d38823bb813f3ac0ed41fadb665c88f1df7fe6dbfb060cbdc106 REL_16_16
-- pin: pg17 postgres:17.12-alpine sha256:34261f594522cf41dfcb76aefd42b9d201098b0e6b23c9c68733f169e4218b6f REL_17_12
-- pin: pg18 postgres:18.7-alpine sha256:75dcac3dfb1cd01ca3536910bbc84128759362f8b118bf8c55b38a94f68f3b73 REL_18_7

== TestTextSearch pg12#1
> exec
| CREATE ROLE tsr_r
< ok 0 -
> exec
| CREATE SCHEMA tss
< ok 0 -
> exec
| CREATE SCHEMA tss2
< ok 0 -
> exec
| CREATE FUNCTION tss.st(internal, integer) RETURNS internal LANGUAGE internal STRICT AS 'prsd_start'
< ok 0 -
> exec
| CREATE FUNCTION tss.lx(internal) RETURNS internal LANGUAGE internal STRICT AS 'prsd_lextype'
< ok 0 -
> exec
| CREATE FUNCTION tss.ini(internal) RETURNS internal LANGUAGE internal STRICT AS 'dsimple_init'
< ok 0 -
> exec
| CREATE FUNCTION tss.lz(internal, internal, internal, internal) RETURNS internal LANGUAGE internal STRICT AS 'dsimple_lexize'
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER tss.p (START = tss.st, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER tss.p_lx (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = tss.lx)
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.t (INIT = tss.ini, LEXIZE = tss.lz)
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.t_noinit (LEXIZE = dsimple_lexize)
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.d (TEMPLATE = simple, StopWords = english)
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.d2 (TEMPLATE = tss.t)
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.d_noinit (TEMPLATE = tss.t_noinit)
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.c (PARSER = tss.p)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR word, asciiword WITH tss.d, simple
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.c2 (COPY = english)
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.c_lx (PARSER = tss.p_lx)
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER tss.pn (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER tss.p (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_parser_prsname_index"
| detail: Key (prsname, prsnamespace)=(p, …) already exists.
| schema: pg_catalog
| table: pg_ts_parser
| constraint: pg_ts_parser_prsname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER pg_catalog."default" (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_parser_prsname_index"
| detail: Key (prsname, prsnamespace)=(default, 11) already exists.
| schema: pg_catalog
| table: pg_ts_parser
| constraint: pg_ts_parser_prsname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER "default" (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER tss.ttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttt (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER tss.tttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttx (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_parser_prsname_index"
| detail: Key (prsname, prsnamespace)=(ttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttt, …) already exists.
| schema: pg_catalog
| table: pg_ts_parser
| constraint: pg_ts_parser_prsname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.tn (LEXIZE = dsimple_lexize)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.t (LEXIZE = dsimple_lexize)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_template_tmplname_index"
| detail: Key (tmplname, tmplnamespace)=(t, …) already exists.
| schema: pg_catalog
| table: pg_ts_template
| constraint: pg_ts_template_tmplname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE pg_catalog.simple (LEXIZE = dsimple_lexize)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_template_tmplname_index"
| detail: Key (tmplname, tmplnamespace)=(simple, 11) already exists.
| schema: pg_catalog
| table: pg_ts_template
| constraint: pg_ts_template_tmplname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.tn (INIT = dsnowball_init, LEXIZE = dsnowball_lexize)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.tn (LEXIZE = pg_catalog.dsnowball_lexize)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.tn (INIT = tss.ini, INIT = dsimple_init, LEXIZE = dsimple_lexize)
< ok 0 -
> exec
| DROP FUNCTION tss.ini(internal)
< error
| 2BP01 cannot drop function tss.ini(internal) because other objects depend on it
| detail: text search template tss.t depends on function tss.ini(internal)\ntext search dictionary tss.d2 depends on text search template tss.t
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER tss.p CASCADE
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER tss.pn (START = tss.st, START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< ok 0 -
> exec
| DROP FUNCTION tss.st(internal, integer)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.tn (INIT = dsnowball_lexize, LEXIZE = dsnowball_lexize)
< error
| 42883 function dsnowball_lexize(internal) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.d (TEMPLATE = simple)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_dict_dictname_index"
| detail: Key (dictname, dictnamespace)=(d, …) already exists.
| schema: pg_catalog
| table: pg_ts_dict
| constraint: pg_ts_dict_dictname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_catalog.simple (TEMPLATE = simple)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_dict_dictname_index"
| detail: Key (dictname, dictnamespace)=(simple, 11) already exists.
| schema: pg_catalog
| table: pg_ts_dict
| constraint: pg_ts_dict_dictname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_catalog.english_stem (TEMPLATE = simple)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_dict_dictname_index"
| detail: Key (dictname, dictnamespace)=(english_stem, 11) already exists.
| schema: pg_catalog
| table: pg_ts_dict
| constraint: pg_ts_dict_dictname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY english_stem (TEMPLATE = simple)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_catalog.estonian_stem (TEMPLATE = simple)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_catalog.yiddish_stem (TEMPLATE = simple)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = tss.no_such_template)
< error
| 42704 text search template "tss.no_such_template" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = no_such_schema.simple)
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| SET search_path = tss
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY dn (TEMPLATE = t_noinit)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = t_noinit)
< error
| 42704 text search template "t_noinit" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = snowball, Language = english)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = synonym, Synonyms = synonym_sample)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = tss.t_noinit, Accept = true)
< error
| 42601 text search template "t_noinit" does not accept options
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, Foo = 1)
< error
| 22023 unrecognized simple dictionary parameter: "foo"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, Accept = maybe)
< error
| 42601 accept requires a Boolean value
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, Accept = true, Accept = false)
< error
| 22023 multiple Accept parameters
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, StopWords)
< error
| 42601 stopwords requires a parameter
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = synonym, Synonyms = synonym_sample, CaseSensitive)
< error
| 42601 casesensitive requires a parameter
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = tss.t, Accept)
< error
| 42601 accept requires a parameter
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, Accept = 0)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = tss.t, Foo = 1)
< error
| 22023 unrecognized simple dictionary parameter: "foo"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = tss.t, Accept = false)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (PARSER = "default")
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.c (PARSER = "default")
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_cfgname_index"
| detail: Key (cfgname, cfgnamespace)=(c, …) already exists.
| schema: pg_catalog
| table: pg_ts_config
| constraint: pg_ts_config_cfgname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION pg_catalog.english (PARSER = "default")
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_cfgname_index"
| detail: Key (cfgname, cfgnamespace)=(english, 11) already exists.
| schema: pg_catalog
| table: pg_ts_config
| constraint: pg_ts_config_cfgname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION pg_catalog.greek (PARSER = "default")
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (PARSER = tss.no_such_parser)
< error
| 42704 text search parser "tss.no_such_parser" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (PARSER = no_such_schema.p)
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (COPY = tss.c)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (COPY = tss.no_such_config)
< error
| 42704 text search configuration "tss.no_such_config" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (COPY = greek)
< error
| 42704 text search configuration "greek" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (COPY = estonian)
< error
| 42704 text search configuration "estonian" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (COPY = tss.c)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.cn ADD MAPPING FOR word WITH simple
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_map_index"
| detail: Key (mapcfg, maptokentype, mapseqno)=(…, 2, 1) already exists.
| schema: pg_catalog
| table: pg_ts_config_map
| constraint: pg_ts_config_map_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (COPY = tss.c)
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER tss.p
< error
| 2BP01 cannot drop text search parser tss.p because other objects depend on it
| detail: text search configuration tss.c depends on text search parser tss.p\ntext search configuration tss.cn depends on text search parser tss.p
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d (Accept = false)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d (Accept = maybe)
< error
| 42601 accept requires a Boolean value
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d (Foo = 1)
< error
| 22023 unrecognized simple dictionary parameter: "foo"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d (StopWords)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d_noinit (Accept = true)
< error
| 42601 text search template "t_noinit" does not accept options
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d_noinit (Accept)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.no_such_dict (Accept = true)
< error
| 42704 text search dictionary "tss.no_such_dict" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY no_such_schema.d (Accept = true)
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY simple (Accept = false)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY simple (Foo = 1)
< error
| 22023 unrecognized simple dictionary parameter: "foo"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY english_stem (StopWords)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, Accept = false)
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.dn (StopWords = english)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, Accept = 0)
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.dn (StopWords = english)
< error
| 42601 accept requires a Boolean value
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d2 (Foo = 1)
< error
| 22023 unrecognized simple dictionary parameter: "foo"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR email, url WITH tss.d2, simple
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR word WITH simple
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_map_index"
| detail: Key (mapcfg, maptokentype, mapseqno)=(…, 2, 1) already exists.
| schema: pg_catalog
| table: pg_ts_config_map
| constraint: pg_ts_config_map_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR email, email WITH simple
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR no_such_token WITH simple
< error
| 22023 token type "no_such_token" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR email WITH tss.no_such_dict
< error
| 42704 text search dictionary "tss.no_such_dict" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR email WITH no_such_schema.d
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.no_such_config ADD MAPPING FOR email WITH simple
< error
| 42704 text search configuration "tss.no_such_config" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION no_such_schema.c ADD MAPPING FOR email WITH simple
< error
| 42704 text search configuration "no_such_schema.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR email WITH simple
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR word WITH tss.d2
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_map_index"
| detail: Key (mapcfg, maptokentype, mapseqno)=(…, 2, 1) already exists.
| schema: pg_catalog
| table: pg_ts_config_map
| constraint: pg_ts_config_map_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING REPLACE tss.d WITH tss.d2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING REPLACE tss.no_such_dict WITH tss.d2
< error
| 42704 text search dictionary "tss.no_such_dict" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word REPLACE tss.d WITH tss.d2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING REPLACE tss.d WITH tss.d2
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c DROP MAPPING FOR word
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c DROP MAPPING FOR email
< error
| 42704 mapping for token type "email" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c DROP MAPPING IF EXISTS FOR email
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c DROP MAPPING IF EXISTS FOR no_such_token
< error
| 22023 token type "no_such_token" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c DROP MAPPING FOR word, asciiword
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION english ADD MAPPING FOR word WITH simple
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_map_index"
| detail: Key (mapcfg, maptokentype, mapseqno)=(…, 2, 1) already exists.
| schema: pg_catalog
| table: pg_ts_config_map
| constraint: pg_ts_config_map_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION english DROP MAPPING FOR tag
< error
| 42704 mapping for token type "tag" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION english DROP MAPPING FOR word
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c2 ADD MAPPING FOR asciiword WITH simple
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_map_index"
| detail: Key (mapcfg, maptokentype, mapseqno)=(…, 1, 1) already exists.
| schema: pg_catalog
| table: pg_ts_config_map
| constraint: pg_ts_config_map_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c2 DROP MAPPING FOR tag
< error
| 42704 mapping for token type "tag" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c_lx ADD MAPPING FOR no_such_token WITH simple
< error
| 22023 token type "no_such_token" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c_lx ADD MAPPING FOR word WITH simple
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| SET search_path = tss
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION c ADD MAPPING FOR email WITH d2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_temp.dtemp (TEMPLATE = simple)
< ok 0 -
> exec
| SET search_path = pg_temp, tss
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION c ADD MAPPING FOR email WITH dtemp
< error
| 42704 text search dictionary "dtemp" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER tss.p_lx CASCADE
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER tss.p
< error
| 2BP01 cannot drop text search parser tss.p because other objects depend on it
| detail: text search configuration tss.c depends on text search parser tss.p
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER tss.p CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c IS 'x'
< error
| 42704 text search configuration "tss.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH TEMPLATE tss.t
< error
| 2BP01 cannot drop text search template tss.t because other objects depend on it
| detail: text search dictionary tss.d2 depends on text search template tss.t
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH TEMPLATE tss.t CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH DICTIONARY tss.d2 IS 'x'
< error
| 42704 text search dictionary "tss.d2" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d
< error
| 2BP01 cannot drop text search dictionary tss.d because other objects depend on it
| detail: text search configuration tss.c depends on text search dictionary tss.d
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c IS 'x'
< error
| 42704 text search configuration "tss.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d_noinit
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d_noinit, tss.d
< error
| 2BP01 cannot drop desired object(s) because other objects depend on them
| detail: text search configuration tss.c depends on text search dictionary tss.d
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (PARSER = "default")
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.cn ADD MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d2
< error
| 2BP01 cannot drop text search dictionary tss.d2 because other objects depend on it
| detail: text search configuration tss.cn depends on text search dictionary tss.d2
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION tss.c
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION tss.c
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.no_such_dict
< error
| 42704 text search dictionary "tss.no_such_dict" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY IF EXISTS tss.no_such_dict
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION IF EXISTS no_such_schema.c
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION no_such_schema.c
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER "default"
< error
| 2BP01 cannot drop text search parser "default" because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER "default" CASCADE
< error
| 2BP01 cannot drop text search parser "default" because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH TEMPLATE simple
< error
| 2BP01 cannot drop text search template simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY simple CASCADE
< error
| 2BP01 cannot drop text search dictionary simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION pg_catalog.simple
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION simple RENAME TO simple2
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION simple2
< error
| 2BP01 cannot drop text search configuration simple2 because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION english
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY english_stem
< error
| 2BP01 cannot drop text search dictionary english_stem because other objects depend on it
| detail: text search configuration english depends on text search dictionary english_stem\ntext search configuration russian depends on text search dictionary english_stem\ntext search configuration tss.c2 depends on text search dictionary english_stem
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY english_stem CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION english IS 'x'
< error
| 42704 text search configuration "english" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY english_stem CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION russian IS 'x'
< error
| 42704 text search configuration "russian" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY english_stem CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c2 IS 'x'
< error
| 42704 text search configuration "tss.c2" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION danish
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY danish_stem
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH TEMPLATE snowball
< error
| 2BP01 cannot drop text search template snowball because other objects depend on it
| detail: text search dictionary arabic_stem depends on text search template snowball\ntext search configuration arabic depends on text search dictionary arabic_stem\ntext search dictionary danish_stem depends on text search template snowball\ntext search configuration danish depends on text search dictionary danish_stem\ntext search dictionary dutch_stem depends on text search template snowball\ntext search configuration dutch depends on text search dictionary dutch_stem\ntext search dictionary english_stem depends on text search template snowball\ntext search configuration english depends on text search dictionary english_stem\ntext search configuration tss.c2 depends on text search dictionary english_stem\ntext search dictionary finnish_stem depends on text search template snowball\ntext search configuration finnish depends on text search dictionary finnish_stem\ntext search dictionary french_stem depends on text search template snowball\ntext search configuration french depends on text search dictionary french_stem\ntext search dictionary german_stem depends on text search template snowball\ntext search configuration german depends on text search dictionary german_stem\ntext search dictionary hungarian_stem depends on text search template snowball\ntext search configuration hungarian depends on text search dictionary hungarian_stem\ntext search dictionary indonesian_stem depends on text search template snowball\ntext search configuration indonesian depends on text search dictionary indonesian_stem\ntext search dictionary irish_stem depends on text search template snowball\ntext search configuration irish depends on text search dictionary irish_stem\ntext search dictionary italian_stem depends on text search template snowball\ntext search configuration italian depends on text search dictionary italian_stem\ntext search dictionary lithuanian_stem depends on text search template snowball\ntext search configuration lithuanian depends on text search dictionary lithuanian_stem\ntext search dictionary nepali_stem depends on text search template snowball\ntext search configuration nepali depends on text search dictionary nepali_stem\ntext search dictionary norwegian_stem depends on text search template snowball\ntext search configuration norwegian depends on text search dictionary norwegian_stem\ntext search dictionary portuguese_stem depends on text search template snowball\ntext search configuration portuguese depends on text search dictionary portuguese_stem\ntext search dictionary romanian_stem depends on text search template snowball\ntext search configuration romanian depends on text search dictionary romanian_stem\ntext search dictionary russian_stem depends on text search template snowball\ntext search configuration russian depends on text search dictionary russian_stem\ntext search dictionary spanish_stem depends on text search template snowball\ntext search configuration spanish depends on text search dictionary spanish_stem\ntext search dictionary swedish_stem depends on text search template snowball\ntext search configuration swedish depends on text search dictionary swedish_stem\ntext search dictionary tamil_stem depends on text search template snowball\ntext search configuration tamil depends on text search dictionary tamil_stem\ntext search dictionary turkish_stem depends on text search template snowball\ntext search configuration turkish depends on text search dictionary turkish_stem
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH TEMPLATE snowball CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c2 IS 'x'
< error
| 42704 text search configuration "tss.c2" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP FUNCTION tss.st(internal, integer)
< error
| 2BP01 cannot drop function tss.st(internal,integer) because other objects depend on it
| detail: text search parser tss.p depends on function tss.st(internal,integer)\ntext search configuration tss.c depends on text search parser tss.p
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP FUNCTION tss.st(internal, integer) CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c IS 'x'
< error
| 42704 text search configuration "tss.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP FUNCTION tss.lz(internal, internal, internal, internal)
< error
| 2BP01 cannot drop function tss.lz(internal,internal,internal,internal) because other objects depend on it
| detail: text search template tss.t depends on function tss.lz(internal,internal,internal,internal)\ntext search dictionary tss.d2 depends on text search template tss.t
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP FUNCTION tss.lx(internal)
< error
| 2BP01 cannot drop function tss.lx(internal) because other objects depend on it
| detail: text search parser tss.p_lx depends on function tss.lx(internal)\ntext search configuration tss.c_lx depends on text search parser tss.p_lx
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TABLE tss.tab (b text)
< ok 0 -
> exec
| CREATE INDEX tab_idx ON tss.tab (to_tsvector('tss.c'::regconfig, b))
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION tss.c
< error
| 2BP01 cannot drop text search configuration tss.c because other objects depend on it
| detail: index tss.tab_idx depends on text search configuration tss.c
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TABLE tss.tab (b text)
< ok 0 -
> exec
| CREATE INDEX tab_idx ON tss.tab (to_tsvector('tss.c'::regconfig, b))
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION tss.c CASCADE
< ok 0 -
> exec
| DROP INDEX tss.tab_idx
< error
| 42704 index "tab_idx" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TABLE tss.tab (b text)
< ok 0 -
> exec
| CREATE INDEX tab_idx ON tss.tab (to_tsvector('english', b))
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION english
< error
| 2BP01 cannot drop text search configuration english because other objects depend on it
| detail: index tss.tab_idx depends on text search configuration english
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW tss.v AS SELECT 'tss.d2'::regdictionary AS d
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d2
< error
| 2BP01 cannot drop text search dictionary tss.d2 because other objects depend on it
| detail: view tss.v depends on text search dictionary tss.d2
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c RENAME TO cn
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d RENAME TO d2
< error
| 42710 text search dictionary "d2" already exists in schema "tss"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH TEMPLATE tss.t RENAME TO t
< error
| 42710 text search template "t" already exists in schema "tss"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH PARSER tss.no_such_parser RENAME TO pn
< error
| 42704 text search parser "tss.no_such_parser" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.ttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttt (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d RENAME TO tttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttx
< error
| 42710 text search dictionary "ttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttt" already exists in schema "tss"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c RENAME TO cn
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR email WITH simple
< error
| 42704 text search configuration "tss.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c RENAME TO cn
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.cn ADD MAPPING FOR word WITH simple
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_map_index"
| detail: Key (mapcfg, maptokentype, mapseqno)=(…, 2, 1) already exists.
| schema: pg_catalog
| table: pg_ts_config_map
| constraint: pg_ts_config_map_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION simple RENAME TO simple2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY english_stem RENAME TO simple
< error
| 42710 text search dictionary "simple" already exists in schema "pg_catalog"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY english_stem RENAME TO stem
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY stem
< error
| 2BP01 cannot drop text search dictionary stem because other objects depend on it
| detail: text search configuration english depends on text search dictionary stem\ntext search configuration russian depends on text search dictionary stem\ntext search configuration tss.c2 depends on text search dictionary stem
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d SET SCHEMA tss2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.d (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d SET SCHEMA tss2
< error
| 42710 text search dictionary "d" already exists in schema "tss2"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH PARSER tss.p SET SCHEMA tss
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH TEMPLATE tss.t SET SCHEMA no_such_schema
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH TEMPLATE tss.no_such_template SET SCHEMA tss2
< error
| 42704 text search template "tss.no_such_template" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c SET SCHEMA pg_temp
< error
| 0A000 cannot move objects into or out of temporary schemas
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION english SET SCHEMA tss
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d SET SCHEMA tss2
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR email WITH tss2.d
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d OWNER TO tsr_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c OWNER TO tsr_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d OWNER TO no_such_role
< error
| 42704 role "no_such_role" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.no_such_config OWNER TO tsr_r
< error
| 42704 text search configuration "tss.no_such_config" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d2 OWNER TO tsr_r
< ok 0 -
> exec
| DROP OWNED BY tsr_r
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH DICTIONARY tss.d2 IS 'x'
< error
| 42704 text search dictionary "tss.d2" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d OWNER TO tsr_r
< ok 0 -
> exec
| DROP OWNED BY tsr_r
< error
| 2BP01 cannot drop text search dictionary tss.d because other objects depend on it
| detail: text search configuration tss.c depends on text search dictionary tss.d
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d OWNER TO tsr_r
< ok 0 -
> exec
| DROP OWNED BY tsr_r CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c IS 'x'
< error
| 42704 text search configuration "tss.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d OWNER TO tsr_r
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c OWNER TO tsr_r
< ok 0 -
> exec
| DROP OWNED BY tsr_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY simple OWNER TO tsr_r
< ok 0 -
> exec
| DROP OWNED BY tsr_r
< error
| 2BP01 cannot drop text search dictionary simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY english_stem OWNER TO tsr_r
< ok 0 -
> exec
| DROP OWNED BY tsr_r
< error
| 2BP01 cannot drop text search dictionary english_stem because other objects depend on it
| detail: text search configuration english depends on text search dictionary english_stem\ntext search configuration russian depends on text search dictionary english_stem\ntext search configuration tss.c2 depends on text search dictionary english_stem
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d2 OWNER TO tsr_r
< ok 0 -
> exec
| DROP ROLE tsr_r
< error
| 2BP01 role "tsr_r" cannot be dropped because some objects depend on it
| detail: owner of text search dictionary tss.d2
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d2 OWNER TO tsr_r
< ok 0 -
> exec
| REASSIGN OWNED BY tsr_r TO CURRENT_USER
< ok 0 -
> exec
| DROP ROLE tsr_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH TEMPLATE tss.t IS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH PARSER tss.no_such_parser IS 'x'
< error
| 42704 text search parser "tss.no_such_parser" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION english IS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION armenian IS 'x'
< error
| 42704 text search configuration "armenian" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.dn (TEMPLATE = simple)
< ok 0 -
> exec
| DROP SCHEMA tss2
< error
| 2BP01 cannot drop schema tss2 because other objects depend on it
| detail: text search dictionary tss2.dn depends on schema tss2
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP SCHEMA tss2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP SCHEMA tss CASCADE
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION public.c (PARSER = tss.p)
< error
| 3F000 schema "tss" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple SET SCHEMA tss2
< ok 0 -
> exec
| DROP SCHEMA tss2 CASCADE
< error
| 2BP01 cannot drop text search configuration tss2.simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY pg_catalog.simple SET SCHEMA tss2
< ok 0 -
> exec
| DROP SCHEMA tss2
< error
| 2BP01 cannot drop text search dictionary tss2.simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER SCHEMA tss2 OWNER TO tsr_r
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple SET SCHEMA tss2
< ok 0 -
> exec
| DROP OWNED BY tsr_r CASCADE
< error
| 2BP01 cannot drop text search configuration tss2.simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION english SET SCHEMA tss2
< ok 0 -
> exec
| DROP SCHEMA tss2 CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION english IS 'x'
< error
| 42704 text search configuration "english" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_temp.dt (TEMPLATE = simple)
< ok 0 -
> exec
| DISCARD TEMP
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_temp.dt (TEMPLATE = simple)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_temp.dt (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH pg_temp.dt
< ok 0 -
> exec
| DISCARD TEMP
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c IS 'x'
< error
| 42704 text search configuration "tss.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.dn (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss2.dn
< ok 0 -
> exec
| DROP SCHEMA tss2 CASCADE
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss2.tn (INIT = tss.ini, LEXIZE = tss.lz)
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.dn (TEMPLATE = tss2.tn)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss2.dn
< ok 0 -
> exec
| DROP SCHEMA tss CASCADE
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d2 CASCADE
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| DROP FUNCTION tss.ini(internal) CASCADE
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d2 OWNER TO tsr_r
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| DROP OWNED BY tsr_r CASCADE
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss.d2
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| DROP EXTENSION hstore CASCADE
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_temp.dt (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH pg_temp.dt
< ok 0 -
> exec
| DISCARD TEMP
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION pg_temp.ini(internal) RETURNS internal LANGUAGE internal STRICT AS 'dsimple_init'
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.tn (INIT = pg_temp.ini, LEXIZE = dsimple_lexize)
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = tss.tn)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss.dn
< ok 0 -
> exec
| DISCARD TEMP
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION pg_temp.ini(internal) RETURNS internal LANGUAGE internal STRICT AS 'dsimple_init'
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.tn (INIT = pg_temp.ini, LEXIZE = dsimple_lexize)
< ok 0 -
> exec
| DISCARD TEMP
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH TEMPLATE tss.tn IS 'x'
< error
| 42704 text search template "tss.tn" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss2.cn (PARSER = tss.p)
< ok 0 -
> exec
| DROP SCHEMA tss CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss2.cn IS 'x'
< error
| 42704 text search configuration "tss2.cn" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss.d2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH TEMPLATE tss.no_such_template
< error
| 42704 text search template "tss.no_such_template" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH PARSER tss.p
< ok 0 -
> exec ^
< error
| 55000 text search parser tss.p is already a member of extension "hstore"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore DROP TEXT SEARCH DICTIONARY tss.d2
< error
| 55000 text search dictionary tss.d2 is not a member of extension "hstore"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss.d2
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d2
< error
| 2BP01 cannot drop text search dictionary tss.d2 because extension hstore requires it
| hint: You can drop extension hstore instead.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss.d2
< ok 0 -
> exec
| DROP EXTENSION hstore
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH DICTIONARY tss.d2 IS 'x'
< error
| 42704 text search dictionary "tss.d2" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss.d
< ok 0 -
> exec
| DROP EXTENSION hstore
< error
| 2BP01 cannot drop extension hstore because other objects depend on it
| detail: text search configuration tss.c depends on text search dictionary tss.d
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss.d
< ok 0 -
> exec
| DROP EXTENSION hstore CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c IS 'x'
< error
| 42704 text search configuration "tss.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY simple
< ok 0 -
> exec
| DROP EXTENSION hstore
< error
| 2BP01 cannot drop text search dictionary simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH CONFIGURATION danish
< ok 0 -
> exec
| DROP EXTENSION hstore
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION danish IS 'x'
< error
| 42704 text search configuration "danish" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION unaccent
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH unaccent, simple
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION unaccent
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY unaccent
< error
| 2BP01 cannot drop text search dictionary unaccent because extension unaccent requires it
| hint: You can drop extension unaccent instead.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION unaccent
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH unaccent, simple
< ok 0 -
> exec
| DROP EXTENSION unaccent
< error
| 2BP01 cannot drop extension unaccent because other objects depend on it
| detail: text search configuration tss.c depends on text search dictionary unaccent
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION unaccent
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = unaccent, Rules = 'unaccent')
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION unaccent
< ok 0 -
> exec
| DROP EXTENSION unaccent
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = unaccent, Rules = 'unaccent')
< error
| 42704 text search template "unaccent" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH CONFIGURATION tss.c
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH CONFIGURATION tss.c
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER tss.p CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| CREATE TABLE tss.tab (b text)
< ok 0 -
> exec
| CREATE INDEX tab_idx ON tss.tab (to_tsvector('tss.c'::regconfig, b))
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TABLE tss.tab
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION tss.c CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< error
| 42710 extension "hstore" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| CREATE EXTENSION unaccent
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH unaccent
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH CONFIGURATION tss.c
< ok 0 -
> exec
| DROP EXTENSION unaccent CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH CONFIGURATION tss.c
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d OWNER TO tsr_r
< ok 0 -
> exec
| DROP OWNED BY tsr_r CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH TEMPLATE tss.t
< ok 0 -
> exec
| DROP FUNCTION tss.ini(internal) CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.dn (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH tss2.dn
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH CONFIGURATION tss.c
< ok 0 -
> exec
| DROP SCHEMA tss2 CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER FUNCTION tss.ini(internal) OWNER TO tsr_r
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH TEMPLATE tss.t
< ok 0 -
> exec
| DROP OWNED BY tsr_r CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER FUNCTION tss.ini(internal) OWNER TO tsr_r
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| DROP OWNED BY tsr_r CASCADE
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore SCHEMA tss2
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.dn (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss2.dn
< ok 0 -
> exec
| ALTER EXTENSION hstore SET SCHEMA tss
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore SCHEMA tss2
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.dn (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss2.dn
< ok 0 -
> exec
| ALTER EXTENSION hstore SET SCHEMA tss
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH DICTIONARY tss.dn IS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore SCHEMA tss2
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.d (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss2.d
< ok 0 -
> exec
| ALTER EXTENSION hstore SET SCHEMA tss
< error
| 42710 text search dictionary "d" already exists in schema "tss"
> exec
| ROLLBACK
< ok 0 -

== TestTextSearch pg13#1
> exec
| CREATE ROLE tsr_r
< ok 0 -
> exec
| CREATE SCHEMA tss
< ok 0 -
> exec
| CREATE SCHEMA tss2
< ok 0 -
> exec
| CREATE FUNCTION tss.st(internal, integer) RETURNS internal LANGUAGE internal STRICT AS 'prsd_start'
< ok 0 -
> exec
| CREATE FUNCTION tss.lx(internal) RETURNS internal LANGUAGE internal STRICT AS 'prsd_lextype'
< ok 0 -
> exec
| CREATE FUNCTION tss.ini(internal) RETURNS internal LANGUAGE internal STRICT AS 'dsimple_init'
< ok 0 -
> exec
| CREATE FUNCTION tss.lz(internal, internal, internal, internal) RETURNS internal LANGUAGE internal STRICT AS 'dsimple_lexize'
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER tss.p (START = tss.st, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER tss.p_lx (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = tss.lx)
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.t (INIT = tss.ini, LEXIZE = tss.lz)
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.t_noinit (LEXIZE = dsimple_lexize)
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.d (TEMPLATE = simple, StopWords = english)
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.d2 (TEMPLATE = tss.t)
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.d_noinit (TEMPLATE = tss.t_noinit)
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.c (PARSER = tss.p)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR word, asciiword WITH tss.d, simple
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.c2 (COPY = english)
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.c_lx (PARSER = tss.p_lx)
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER tss.pn (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER tss.p (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_parser_prsname_index"
| detail: Key (prsname, prsnamespace)=(p, …) already exists.
| schema: pg_catalog
| table: pg_ts_parser
| constraint: pg_ts_parser_prsname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER pg_catalog."default" (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_parser_prsname_index"
| detail: Key (prsname, prsnamespace)=(default, 11) already exists.
| schema: pg_catalog
| table: pg_ts_parser
| constraint: pg_ts_parser_prsname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER "default" (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER tss.ttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttt (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER tss.tttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttx (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_parser_prsname_index"
| detail: Key (prsname, prsnamespace)=(ttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttt, …) already exists.
| schema: pg_catalog
| table: pg_ts_parser
| constraint: pg_ts_parser_prsname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.tn (LEXIZE = dsimple_lexize)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.t (LEXIZE = dsimple_lexize)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_template_tmplname_index"
| detail: Key (tmplname, tmplnamespace)=(t, …) already exists.
| schema: pg_catalog
| table: pg_ts_template
| constraint: pg_ts_template_tmplname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE pg_catalog.simple (LEXIZE = dsimple_lexize)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_template_tmplname_index"
| detail: Key (tmplname, tmplnamespace)=(simple, 11) already exists.
| schema: pg_catalog
| table: pg_ts_template
| constraint: pg_ts_template_tmplname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.tn (INIT = dsnowball_init, LEXIZE = dsnowball_lexize)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.tn (LEXIZE = pg_catalog.dsnowball_lexize)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.tn (INIT = tss.ini, INIT = dsimple_init, LEXIZE = dsimple_lexize)
< ok 0 -
> exec
| DROP FUNCTION tss.ini(internal)
< error
| 2BP01 cannot drop function tss.ini(internal) because other objects depend on it
| detail: text search template tss.t depends on function tss.ini(internal)\ntext search dictionary tss.d2 depends on text search template tss.t
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER tss.p CASCADE
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER tss.pn (START = tss.st, START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< ok 0 -
> exec
| DROP FUNCTION tss.st(internal, integer)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.tn (INIT = dsnowball_lexize, LEXIZE = dsnowball_lexize)
< error
| 42883 function dsnowball_lexize(internal) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.d (TEMPLATE = simple)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_dict_dictname_index"
| detail: Key (dictname, dictnamespace)=(d, …) already exists.
| schema: pg_catalog
| table: pg_ts_dict
| constraint: pg_ts_dict_dictname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_catalog.simple (TEMPLATE = simple)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_dict_dictname_index"
| detail: Key (dictname, dictnamespace)=(simple, 11) already exists.
| schema: pg_catalog
| table: pg_ts_dict
| constraint: pg_ts_dict_dictname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_catalog.english_stem (TEMPLATE = simple)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_dict_dictname_index"
| detail: Key (dictname, dictnamespace)=(english_stem, 11) already exists.
| schema: pg_catalog
| table: pg_ts_dict
| constraint: pg_ts_dict_dictname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY english_stem (TEMPLATE = simple)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_catalog.estonian_stem (TEMPLATE = simple)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_catalog.yiddish_stem (TEMPLATE = simple)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = tss.no_such_template)
< error
| 42704 text search template "tss.no_such_template" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = no_such_schema.simple)
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| SET search_path = tss
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY dn (TEMPLATE = t_noinit)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = t_noinit)
< error
| 42704 text search template "t_noinit" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = snowball, Language = english)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = synonym, Synonyms = synonym_sample)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = tss.t_noinit, Accept = true)
< error
| 42601 text search template "t_noinit" does not accept options
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, Foo = 1)
< error
| 22023 unrecognized simple dictionary parameter: "foo"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, Accept = maybe)
< error
| 42601 accept requires a Boolean value
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, Accept = true, Accept = false)
< error
| 22023 multiple Accept parameters
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, StopWords)
< error
| 42601 stopwords requires a parameter
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = synonym, Synonyms = synonym_sample, CaseSensitive)
< error
| 42601 casesensitive requires a parameter
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = tss.t, Accept)
< error
| 42601 accept requires a parameter
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, Accept = 0)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = tss.t, Foo = 1)
< error
| 22023 unrecognized simple dictionary parameter: "foo"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = tss.t, Accept = false)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (PARSER = "default")
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.c (PARSER = "default")
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_cfgname_index"
| detail: Key (cfgname, cfgnamespace)=(c, …) already exists.
| schema: pg_catalog
| table: pg_ts_config
| constraint: pg_ts_config_cfgname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION pg_catalog.english (PARSER = "default")
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_cfgname_index"
| detail: Key (cfgname, cfgnamespace)=(english, 11) already exists.
| schema: pg_catalog
| table: pg_ts_config
| constraint: pg_ts_config_cfgname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION pg_catalog.greek (PARSER = "default")
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_cfgname_index"
| detail: Key (cfgname, cfgnamespace)=(greek, 11) already exists.
| schema: pg_catalog
| table: pg_ts_config
| constraint: pg_ts_config_cfgname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (PARSER = tss.no_such_parser)
< error
| 42704 text search parser "tss.no_such_parser" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (PARSER = no_such_schema.p)
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (COPY = tss.c)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (COPY = tss.no_such_config)
< error
| 42704 text search configuration "tss.no_such_config" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (COPY = greek)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (COPY = estonian)
< error
| 42704 text search configuration "estonian" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (COPY = tss.c)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.cn ADD MAPPING FOR word WITH simple
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_map_index"
| detail: Key (mapcfg, maptokentype, mapseqno)=(…, 2, 1) already exists.
| schema: pg_catalog
| table: pg_ts_config_map
| constraint: pg_ts_config_map_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (COPY = tss.c)
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER tss.p
< error
| 2BP01 cannot drop text search parser tss.p because other objects depend on it
| detail: text search configuration tss.c depends on text search parser tss.p\ntext search configuration tss.cn depends on text search parser tss.p
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d (Accept = false)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d (Accept = maybe)
< error
| 42601 accept requires a Boolean value
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d (Foo = 1)
< error
| 22023 unrecognized simple dictionary parameter: "foo"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d (StopWords)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d_noinit (Accept = true)
< error
| 42601 text search template "t_noinit" does not accept options
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d_noinit (Accept)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.no_such_dict (Accept = true)
< error
| 42704 text search dictionary "tss.no_such_dict" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY no_such_schema.d (Accept = true)
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY simple (Accept = false)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY simple (Foo = 1)
< error
| 22023 unrecognized simple dictionary parameter: "foo"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY english_stem (StopWords)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, Accept = false)
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.dn (StopWords = english)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, Accept = 0)
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.dn (StopWords = english)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d2 (Foo = 1)
< error
| 22023 unrecognized simple dictionary parameter: "foo"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR email, url WITH tss.d2, simple
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR word WITH simple
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_map_index"
| detail: Key (mapcfg, maptokentype, mapseqno)=(…, 2, 1) already exists.
| schema: pg_catalog
| table: pg_ts_config_map
| constraint: pg_ts_config_map_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR email, email WITH simple
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR no_such_token WITH simple
< error
| 22023 token type "no_such_token" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR email WITH tss.no_such_dict
< error
| 42704 text search dictionary "tss.no_such_dict" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR email WITH no_such_schema.d
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.no_such_config ADD MAPPING FOR email WITH simple
< error
| 42704 text search configuration "tss.no_such_config" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION no_such_schema.c ADD MAPPING FOR email WITH simple
< error
| 42704 text search configuration "no_such_schema.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR email WITH simple
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR word WITH tss.d2
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_map_index"
| detail: Key (mapcfg, maptokentype, mapseqno)=(…, 2, 1) already exists.
| schema: pg_catalog
| table: pg_ts_config_map
| constraint: pg_ts_config_map_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING REPLACE tss.d WITH tss.d2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING REPLACE tss.no_such_dict WITH tss.d2
< error
| 42704 text search dictionary "tss.no_such_dict" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word REPLACE tss.d WITH tss.d2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING REPLACE tss.d WITH tss.d2
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c DROP MAPPING FOR word
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c DROP MAPPING FOR email
< error
| 42704 mapping for token type "email" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c DROP MAPPING IF EXISTS FOR email
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c DROP MAPPING IF EXISTS FOR no_such_token
< error
| 22023 token type "no_such_token" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c DROP MAPPING FOR word, asciiword
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION english ADD MAPPING FOR word WITH simple
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_map_index"
| detail: Key (mapcfg, maptokentype, mapseqno)=(…, 2, 1) already exists.
| schema: pg_catalog
| table: pg_ts_config_map
| constraint: pg_ts_config_map_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION english DROP MAPPING FOR tag
< error
| 42704 mapping for token type "tag" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION english DROP MAPPING FOR word
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c2 ADD MAPPING FOR asciiword WITH simple
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_map_index"
| detail: Key (mapcfg, maptokentype, mapseqno)=(…, 1, 1) already exists.
| schema: pg_catalog
| table: pg_ts_config_map
| constraint: pg_ts_config_map_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c2 DROP MAPPING FOR tag
< error
| 42704 mapping for token type "tag" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c_lx ADD MAPPING FOR no_such_token WITH simple
< error
| 22023 token type "no_such_token" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c_lx ADD MAPPING FOR word WITH simple
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| SET search_path = tss
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION c ADD MAPPING FOR email WITH d2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_temp.dtemp (TEMPLATE = simple)
< ok 0 -
> exec
| SET search_path = pg_temp, tss
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION c ADD MAPPING FOR email WITH dtemp
< error
| 42704 text search dictionary "dtemp" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER tss.p_lx CASCADE
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER tss.p
< error
| 2BP01 cannot drop text search parser tss.p because other objects depend on it
| detail: text search configuration tss.c depends on text search parser tss.p
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER tss.p CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c IS 'x'
< error
| 42704 text search configuration "tss.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH TEMPLATE tss.t
< error
| 2BP01 cannot drop text search template tss.t because other objects depend on it
| detail: text search dictionary tss.d2 depends on text search template tss.t
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH TEMPLATE tss.t CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH DICTIONARY tss.d2 IS 'x'
< error
| 42704 text search dictionary "tss.d2" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d
< error
| 2BP01 cannot drop text search dictionary tss.d because other objects depend on it
| detail: text search configuration tss.c depends on text search dictionary tss.d
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c IS 'x'
< error
| 42704 text search configuration "tss.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d_noinit
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d_noinit, tss.d
< error
| 2BP01 cannot drop desired object(s) because other objects depend on them
| detail: text search configuration tss.c depends on text search dictionary tss.d
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (PARSER = "default")
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.cn ADD MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d2
< error
| 2BP01 cannot drop text search dictionary tss.d2 because other objects depend on it
| detail: text search configuration tss.cn depends on text search dictionary tss.d2
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION tss.c
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION tss.c
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.no_such_dict
< error
| 42704 text search dictionary "tss.no_such_dict" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY IF EXISTS tss.no_such_dict
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION IF EXISTS no_such_schema.c
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION no_such_schema.c
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER "default"
< error
| 2BP01 cannot drop text search parser "default" because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER "default" CASCADE
< error
| 2BP01 cannot drop text search parser "default" because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH TEMPLATE simple
< error
| 2BP01 cannot drop text search template simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY simple CASCADE
< error
| 2BP01 cannot drop text search dictionary simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION pg_catalog.simple
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION simple RENAME TO simple2
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION simple2
< error
| 2BP01 cannot drop text search configuration simple2 because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION english
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY english_stem
< error
| 2BP01 cannot drop text search dictionary english_stem because other objects depend on it
| detail: text search configuration english depends on text search dictionary english_stem\ntext search configuration russian depends on text search dictionary english_stem\ntext search configuration tss.c2 depends on text search dictionary english_stem
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY english_stem CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION english IS 'x'
< error
| 42704 text search configuration "english" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY english_stem CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION russian IS 'x'
< error
| 42704 text search configuration "russian" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY english_stem CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c2 IS 'x'
< error
| 42704 text search configuration "tss.c2" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION danish
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY danish_stem
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH TEMPLATE snowball
< error
| 2BP01 cannot drop text search template snowball because other objects depend on it
| detail: text search dictionary arabic_stem depends on text search template snowball\ntext search configuration arabic depends on text search dictionary arabic_stem\ntext search dictionary danish_stem depends on text search template snowball\ntext search configuration danish depends on text search dictionary danish_stem\ntext search dictionary dutch_stem depends on text search template snowball\ntext search configuration dutch depends on text search dictionary dutch_stem\ntext search dictionary english_stem depends on text search template snowball\ntext search configuration english depends on text search dictionary english_stem\ntext search configuration tss.c2 depends on text search dictionary english_stem\ntext search dictionary finnish_stem depends on text search template snowball\ntext search configuration finnish depends on text search dictionary finnish_stem\ntext search dictionary french_stem depends on text search template snowball\ntext search configuration french depends on text search dictionary french_stem\ntext search dictionary german_stem depends on text search template snowball\ntext search configuration german depends on text search dictionary german_stem\ntext search dictionary greek_stem depends on text search template snowball\ntext search configuration greek depends on text search dictionary greek_stem\ntext search dictionary hungarian_stem depends on text search template snowball\ntext search configuration hungarian depends on text search dictionary hungarian_stem\ntext search dictionary indonesian_stem depends on text search template snowball\ntext search configuration indonesian depends on text search dictionary indonesian_stem\ntext search dictionary irish_stem depends on text search template snowball\ntext search configuration irish depends on text search dictionary irish_stem\ntext search dictionary italian_stem depends on text search template snowball\ntext search configuration italian depends on text search dictionary italian_stem\ntext search dictionary lithuanian_stem depends on text search template snowball\ntext search configuration lithuanian depends on text search dictionary lithuanian_stem\ntext search dictionary nepali_stem depends on text search template snowball\ntext search configuration nepali depends on text search dictionary nepali_stem\ntext search dictionary norwegian_stem depends on text search template snowball\ntext search configuration norwegian depends on text search dictionary norwegian_stem\ntext search dictionary portuguese_stem depends on text search template snowball\ntext search configuration portuguese depends on text search dictionary portuguese_stem\ntext search dictionary romanian_stem depends on text search template snowball\ntext search configuration romanian depends on text search dictionary romanian_stem\ntext search dictionary russian_stem depends on text search template snowball\ntext search configuration russian depends on text search dictionary russian_stem\ntext search dictionary spanish_stem depends on text search template snowball\ntext search configuration spanish depends on text search dictionary spanish_stem\ntext search dictionary swedish_stem depends on text search template snowball\ntext search configuration swedish depends on text search dictionary swedish_stem\ntext search dictionary tamil_stem depends on text search template snowball\ntext search configuration tamil depends on text search dictionary tamil_stem\ntext search dictionary turkish_stem depends on text search template snowball\ntext search configuration turkish depends on text search dictionary turkish_stem
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH TEMPLATE snowball CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c2 IS 'x'
< error
| 42704 text search configuration "tss.c2" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP FUNCTION tss.st(internal, integer)
< error
| 2BP01 cannot drop function tss.st(internal,integer) because other objects depend on it
| detail: text search parser tss.p depends on function tss.st(internal,integer)\ntext search configuration tss.c depends on text search parser tss.p
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP FUNCTION tss.st(internal, integer) CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c IS 'x'
< error
| 42704 text search configuration "tss.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP FUNCTION tss.lz(internal, internal, internal, internal)
< error
| 2BP01 cannot drop function tss.lz(internal,internal,internal,internal) because other objects depend on it
| detail: text search template tss.t depends on function tss.lz(internal,internal,internal,internal)\ntext search dictionary tss.d2 depends on text search template tss.t
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP FUNCTION tss.lx(internal)
< error
| 2BP01 cannot drop function tss.lx(internal) because other objects depend on it
| detail: text search parser tss.p_lx depends on function tss.lx(internal)\ntext search configuration tss.c_lx depends on text search parser tss.p_lx
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TABLE tss.tab (b text)
< ok 0 -
> exec
| CREATE INDEX tab_idx ON tss.tab (to_tsvector('tss.c'::regconfig, b))
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION tss.c
< error
| 2BP01 cannot drop text search configuration tss.c because other objects depend on it
| detail: index tss.tab_idx depends on text search configuration tss.c
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TABLE tss.tab (b text)
< ok 0 -
> exec
| CREATE INDEX tab_idx ON tss.tab (to_tsvector('tss.c'::regconfig, b))
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION tss.c CASCADE
< ok 0 -
> exec
| DROP INDEX tss.tab_idx
< error
| 42704 index "tab_idx" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TABLE tss.tab (b text)
< ok 0 -
> exec
| CREATE INDEX tab_idx ON tss.tab (to_tsvector('english', b))
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION english
< error
| 2BP01 cannot drop text search configuration english because other objects depend on it
| detail: index tss.tab_idx depends on text search configuration english
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW tss.v AS SELECT 'tss.d2'::regdictionary AS d
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d2
< error
| 2BP01 cannot drop text search dictionary tss.d2 because other objects depend on it
| detail: view tss.v depends on text search dictionary tss.d2
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c RENAME TO cn
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d RENAME TO d2
< error
| 42710 text search dictionary "d2" already exists in schema "tss"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH TEMPLATE tss.t RENAME TO t
< error
| 42710 text search template "t" already exists in schema "tss"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH PARSER tss.no_such_parser RENAME TO pn
< error
| 42704 text search parser "tss.no_such_parser" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.ttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttt (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d RENAME TO tttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttx
< error
| 42710 text search dictionary "ttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttt" already exists in schema "tss"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c RENAME TO cn
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR email WITH simple
< error
| 42704 text search configuration "tss.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c RENAME TO cn
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.cn ADD MAPPING FOR word WITH simple
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_map_index"
| detail: Key (mapcfg, maptokentype, mapseqno)=(…, 2, 1) already exists.
| schema: pg_catalog
| table: pg_ts_config_map
| constraint: pg_ts_config_map_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION simple RENAME TO simple2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY english_stem RENAME TO simple
< error
| 42710 text search dictionary "simple" already exists in schema "pg_catalog"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY english_stem RENAME TO stem
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY stem
< error
| 2BP01 cannot drop text search dictionary stem because other objects depend on it
| detail: text search configuration english depends on text search dictionary stem\ntext search configuration russian depends on text search dictionary stem\ntext search configuration tss.c2 depends on text search dictionary stem
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d SET SCHEMA tss2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.d (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d SET SCHEMA tss2
< error
| 42710 text search dictionary "d" already exists in schema "tss2"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH PARSER tss.p SET SCHEMA tss
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH TEMPLATE tss.t SET SCHEMA no_such_schema
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH TEMPLATE tss.no_such_template SET SCHEMA tss2
< error
| 42704 text search template "tss.no_such_template" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c SET SCHEMA pg_temp
< error
| 0A000 cannot move objects into or out of temporary schemas
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION english SET SCHEMA tss
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d SET SCHEMA tss2
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR email WITH tss2.d
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d OWNER TO tsr_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c OWNER TO tsr_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d OWNER TO no_such_role
< error
| 42704 role "no_such_role" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.no_such_config OWNER TO tsr_r
< error
| 42704 text search configuration "tss.no_such_config" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d2 OWNER TO tsr_r
< ok 0 -
> exec
| DROP OWNED BY tsr_r
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH DICTIONARY tss.d2 IS 'x'
< error
| 42704 text search dictionary "tss.d2" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d OWNER TO tsr_r
< ok 0 -
> exec
| DROP OWNED BY tsr_r
< error
| 2BP01 cannot drop text search dictionary tss.d because other objects depend on it
| detail: text search configuration tss.c depends on text search dictionary tss.d
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d OWNER TO tsr_r
< ok 0 -
> exec
| DROP OWNED BY tsr_r CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c IS 'x'
< error
| 42704 text search configuration "tss.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d OWNER TO tsr_r
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c OWNER TO tsr_r
< ok 0 -
> exec
| DROP OWNED BY tsr_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY simple OWNER TO tsr_r
< ok 0 -
> exec
| DROP OWNED BY tsr_r
< error
| 2BP01 cannot drop text search dictionary simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY english_stem OWNER TO tsr_r
< ok 0 -
> exec
| DROP OWNED BY tsr_r
< error
| 2BP01 cannot drop text search dictionary english_stem because other objects depend on it
| detail: text search configuration english depends on text search dictionary english_stem\ntext search configuration russian depends on text search dictionary english_stem\ntext search configuration tss.c2 depends on text search dictionary english_stem
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d2 OWNER TO tsr_r
< ok 0 -
> exec
| DROP ROLE tsr_r
< error
| 2BP01 role "tsr_r" cannot be dropped because some objects depend on it
| detail: owner of text search dictionary tss.d2
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d2 OWNER TO tsr_r
< ok 0 -
> exec
| REASSIGN OWNED BY tsr_r TO CURRENT_USER
< ok 0 -
> exec
| DROP ROLE tsr_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH TEMPLATE tss.t IS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH PARSER tss.no_such_parser IS 'x'
< error
| 42704 text search parser "tss.no_such_parser" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION english IS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION armenian IS 'x'
< error
| 42704 text search configuration "armenian" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.dn (TEMPLATE = simple)
< ok 0 -
> exec
| DROP SCHEMA tss2
< error
| 2BP01 cannot drop schema tss2 because other objects depend on it
| detail: text search dictionary tss2.dn depends on schema tss2
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP SCHEMA tss2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP SCHEMA tss CASCADE
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION public.c (PARSER = tss.p)
< error
| 3F000 schema "tss" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple SET SCHEMA tss2
< ok 0 -
> exec
| DROP SCHEMA tss2 CASCADE
< error
| 2BP01 cannot drop text search configuration tss2.simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY pg_catalog.simple SET SCHEMA tss2
< ok 0 -
> exec
| DROP SCHEMA tss2
< error
| 2BP01 cannot drop text search dictionary tss2.simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER SCHEMA tss2 OWNER TO tsr_r
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple SET SCHEMA tss2
< ok 0 -
> exec
| DROP OWNED BY tsr_r CASCADE
< error
| 2BP01 cannot drop text search configuration tss2.simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION english SET SCHEMA tss2
< ok 0 -
> exec
| DROP SCHEMA tss2 CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION english IS 'x'
< error
| 42704 text search configuration "english" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_temp.dt (TEMPLATE = simple)
< ok 0 -
> exec
| DISCARD TEMP
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_temp.dt (TEMPLATE = simple)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_temp.dt (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH pg_temp.dt
< ok 0 -
> exec
| DISCARD TEMP
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c IS 'x'
< error
| 42704 text search configuration "tss.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.dn (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss2.dn
< ok 0 -
> exec
| DROP SCHEMA tss2 CASCADE
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss2.tn (INIT = tss.ini, LEXIZE = tss.lz)
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.dn (TEMPLATE = tss2.tn)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss2.dn
< ok 0 -
> exec
| DROP SCHEMA tss CASCADE
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d2 CASCADE
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| DROP FUNCTION tss.ini(internal) CASCADE
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d2 OWNER TO tsr_r
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| DROP OWNED BY tsr_r CASCADE
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss.d2
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| DROP EXTENSION hstore CASCADE
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_temp.dt (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH pg_temp.dt
< ok 0 -
> exec
| DISCARD TEMP
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION pg_temp.ini(internal) RETURNS internal LANGUAGE internal STRICT AS 'dsimple_init'
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.tn (INIT = pg_temp.ini, LEXIZE = dsimple_lexize)
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = tss.tn)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss.dn
< ok 0 -
> exec
| DISCARD TEMP
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION pg_temp.ini(internal) RETURNS internal LANGUAGE internal STRICT AS 'dsimple_init'
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.tn (INIT = pg_temp.ini, LEXIZE = dsimple_lexize)
< ok 0 -
> exec
| DISCARD TEMP
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH TEMPLATE tss.tn IS 'x'
< error
| 42704 text search template "tss.tn" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss2.cn (PARSER = tss.p)
< ok 0 -
> exec
| DROP SCHEMA tss CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss2.cn IS 'x'
< error
| 42704 text search configuration "tss2.cn" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss.d2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH TEMPLATE tss.no_such_template
< error
| 42704 text search template "tss.no_such_template" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH PARSER tss.p
< ok 0 -
> exec ^
< error
| 55000 text search parser tss.p is already a member of extension "hstore"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore DROP TEXT SEARCH DICTIONARY tss.d2
< error
| 55000 text search dictionary tss.d2 is not a member of extension "hstore"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss.d2
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d2
< error
| 2BP01 cannot drop text search dictionary tss.d2 because extension hstore requires it
| hint: You can drop extension hstore instead.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss.d2
< ok 0 -
> exec
| DROP EXTENSION hstore
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH DICTIONARY tss.d2 IS 'x'
< error
| 42704 text search dictionary "tss.d2" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss.d
< ok 0 -
> exec
| DROP EXTENSION hstore
< error
| 2BP01 cannot drop extension hstore because other objects depend on it
| detail: text search configuration tss.c depends on text search dictionary tss.d
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss.d
< ok 0 -
> exec
| DROP EXTENSION hstore CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c IS 'x'
< error
| 42704 text search configuration "tss.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY simple
< ok 0 -
> exec
| DROP EXTENSION hstore
< error
| 2BP01 cannot drop text search dictionary simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH CONFIGURATION danish
< ok 0 -
> exec
| DROP EXTENSION hstore
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION danish IS 'x'
< error
| 42704 text search configuration "danish" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION unaccent
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH unaccent, simple
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION unaccent
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY unaccent
< error
| 2BP01 cannot drop text search dictionary unaccent because extension unaccent requires it
| hint: You can drop extension unaccent instead.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION unaccent
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH unaccent, simple
< ok 0 -
> exec
| DROP EXTENSION unaccent
< error
| 2BP01 cannot drop extension unaccent because other objects depend on it
| detail: text search configuration tss.c depends on text search dictionary unaccent
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION unaccent
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = unaccent, Rules = 'unaccent')
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION unaccent
< ok 0 -
> exec
| DROP EXTENSION unaccent
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = unaccent, Rules = 'unaccent')
< error
| 42704 text search template "unaccent" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH CONFIGURATION tss.c
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH CONFIGURATION tss.c
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER tss.p CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| CREATE TABLE tss.tab (b text)
< ok 0 -
> exec
| CREATE INDEX tab_idx ON tss.tab (to_tsvector('tss.c'::regconfig, b))
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TABLE tss.tab
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION tss.c CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< error
| 42710 extension "hstore" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| CREATE EXTENSION unaccent
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH unaccent
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH CONFIGURATION tss.c
< ok 0 -
> exec
| DROP EXTENSION unaccent CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH CONFIGURATION tss.c
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d OWNER TO tsr_r
< ok 0 -
> exec
| DROP OWNED BY tsr_r CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH TEMPLATE tss.t
< ok 0 -
> exec
| DROP FUNCTION tss.ini(internal) CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.dn (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH tss2.dn
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH CONFIGURATION tss.c
< ok 0 -
> exec
| DROP SCHEMA tss2 CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER FUNCTION tss.ini(internal) OWNER TO tsr_r
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH TEMPLATE tss.t
< ok 0 -
> exec
| DROP OWNED BY tsr_r CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER FUNCTION tss.ini(internal) OWNER TO tsr_r
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| DROP OWNED BY tsr_r CASCADE
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore SCHEMA tss2
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.dn (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss2.dn
< ok 0 -
> exec
| ALTER EXTENSION hstore SET SCHEMA tss
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore SCHEMA tss2
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.dn (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss2.dn
< ok 0 -
> exec
| ALTER EXTENSION hstore SET SCHEMA tss
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH DICTIONARY tss.dn IS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore SCHEMA tss2
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.d (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss2.d
< ok 0 -
> exec
| ALTER EXTENSION hstore SET SCHEMA tss
< error
| 42710 text search dictionary "d" already exists in schema "tss"
> exec
| ROLLBACK
< ok 0 -

== TestTextSearch pg14#1
> exec
| CREATE ROLE tsr_r
< ok 0 -
> exec
| CREATE SCHEMA tss
< ok 0 -
> exec
| CREATE SCHEMA tss2
< ok 0 -
> exec
| CREATE FUNCTION tss.st(internal, integer) RETURNS internal LANGUAGE internal STRICT AS 'prsd_start'
< ok 0 -
> exec
| CREATE FUNCTION tss.lx(internal) RETURNS internal LANGUAGE internal STRICT AS 'prsd_lextype'
< ok 0 -
> exec
| CREATE FUNCTION tss.ini(internal) RETURNS internal LANGUAGE internal STRICT AS 'dsimple_init'
< ok 0 -
> exec
| CREATE FUNCTION tss.lz(internal, internal, internal, internal) RETURNS internal LANGUAGE internal STRICT AS 'dsimple_lexize'
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER tss.p (START = tss.st, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER tss.p_lx (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = tss.lx)
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.t (INIT = tss.ini, LEXIZE = tss.lz)
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.t_noinit (LEXIZE = dsimple_lexize)
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.d (TEMPLATE = simple, StopWords = english)
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.d2 (TEMPLATE = tss.t)
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.d_noinit (TEMPLATE = tss.t_noinit)
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.c (PARSER = tss.p)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR word, asciiword WITH tss.d, simple
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.c2 (COPY = english)
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.c_lx (PARSER = tss.p_lx)
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER tss.pn (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER tss.p (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_parser_prsname_index"
| detail: Key (prsname, prsnamespace)=(p, …) already exists.
| schema: pg_catalog
| table: pg_ts_parser
| constraint: pg_ts_parser_prsname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER pg_catalog."default" (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_parser_prsname_index"
| detail: Key (prsname, prsnamespace)=(default, 11) already exists.
| schema: pg_catalog
| table: pg_ts_parser
| constraint: pg_ts_parser_prsname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER "default" (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER tss.ttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttt (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER tss.tttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttx (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_parser_prsname_index"
| detail: Key (prsname, prsnamespace)=(ttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttt, …) already exists.
| schema: pg_catalog
| table: pg_ts_parser
| constraint: pg_ts_parser_prsname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.tn (LEXIZE = dsimple_lexize)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.t (LEXIZE = dsimple_lexize)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_template_tmplname_index"
| detail: Key (tmplname, tmplnamespace)=(t, …) already exists.
| schema: pg_catalog
| table: pg_ts_template
| constraint: pg_ts_template_tmplname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE pg_catalog.simple (LEXIZE = dsimple_lexize)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_template_tmplname_index"
| detail: Key (tmplname, tmplnamespace)=(simple, 11) already exists.
| schema: pg_catalog
| table: pg_ts_template
| constraint: pg_ts_template_tmplname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.tn (INIT = dsnowball_init, LEXIZE = dsnowball_lexize)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.tn (LEXIZE = pg_catalog.dsnowball_lexize)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.tn (INIT = tss.ini, INIT = dsimple_init, LEXIZE = dsimple_lexize)
< ok 0 -
> exec
| DROP FUNCTION tss.ini(internal)
< error
| 2BP01 cannot drop function tss.ini(internal) because other objects depend on it
| detail: text search template tss.t depends on function tss.ini(internal)\ntext search dictionary tss.d2 depends on text search template tss.t
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER tss.p CASCADE
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER tss.pn (START = tss.st, START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< ok 0 -
> exec
| DROP FUNCTION tss.st(internal, integer)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.tn (INIT = dsnowball_lexize, LEXIZE = dsnowball_lexize)
< error
| 42883 function dsnowball_lexize(internal) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.d (TEMPLATE = simple)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_dict_dictname_index"
| detail: Key (dictname, dictnamespace)=(d, …) already exists.
| schema: pg_catalog
| table: pg_ts_dict
| constraint: pg_ts_dict_dictname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_catalog.simple (TEMPLATE = simple)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_dict_dictname_index"
| detail: Key (dictname, dictnamespace)=(simple, 11) already exists.
| schema: pg_catalog
| table: pg_ts_dict
| constraint: pg_ts_dict_dictname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_catalog.english_stem (TEMPLATE = simple)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_dict_dictname_index"
| detail: Key (dictname, dictnamespace)=(english_stem, 11) already exists.
| schema: pg_catalog
| table: pg_ts_dict
| constraint: pg_ts_dict_dictname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY english_stem (TEMPLATE = simple)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_catalog.estonian_stem (TEMPLATE = simple)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_catalog.yiddish_stem (TEMPLATE = simple)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_dict_dictname_index"
| detail: Key (dictname, dictnamespace)=(yiddish_stem, 11) already exists.
| schema: pg_catalog
| table: pg_ts_dict
| constraint: pg_ts_dict_dictname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = tss.no_such_template)
< error
| 42704 text search template "tss.no_such_template" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = no_such_schema.simple)
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| SET search_path = tss
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY dn (TEMPLATE = t_noinit)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = t_noinit)
< error
| 42704 text search template "t_noinit" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = snowball, Language = english)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = synonym, Synonyms = synonym_sample)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = tss.t_noinit, Accept = true)
< error
| 42601 text search template "t_noinit" does not accept options
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, Foo = 1)
< error
| 22023 unrecognized simple dictionary parameter: "foo"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, Accept = maybe)
< error
| 42601 accept requires a Boolean value
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, Accept = true, Accept = false)
< error
| 22023 multiple Accept parameters
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, StopWords)
< error
| 42601 stopwords requires a parameter
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = synonym, Synonyms = synonym_sample, CaseSensitive)
< error
| 42601 casesensitive requires a parameter
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = tss.t, Accept)
< error
| 42601 accept requires a parameter
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, Accept = 0)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = tss.t, Foo = 1)
< error
| 22023 unrecognized simple dictionary parameter: "foo"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = tss.t, Accept = false)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (PARSER = "default")
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.c (PARSER = "default")
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_cfgname_index"
| detail: Key (cfgname, cfgnamespace)=(c, …) already exists.
| schema: pg_catalog
| table: pg_ts_config
| constraint: pg_ts_config_cfgname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION pg_catalog.english (PARSER = "default")
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_cfgname_index"
| detail: Key (cfgname, cfgnamespace)=(english, 11) already exists.
| schema: pg_catalog
| table: pg_ts_config
| constraint: pg_ts_config_cfgname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION pg_catalog.greek (PARSER = "default")
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_cfgname_index"
| detail: Key (cfgname, cfgnamespace)=(greek, 11) already exists.
| schema: pg_catalog
| table: pg_ts_config
| constraint: pg_ts_config_cfgname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (PARSER = tss.no_such_parser)
< error
| 42704 text search parser "tss.no_such_parser" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (PARSER = no_such_schema.p)
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (COPY = tss.c)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (COPY = tss.no_such_config)
< error
| 42704 text search configuration "tss.no_such_config" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (COPY = greek)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (COPY = estonian)
< error
| 42704 text search configuration "estonian" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (COPY = tss.c)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.cn ADD MAPPING FOR word WITH simple
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_map_index"
| detail: Key (mapcfg, maptokentype, mapseqno)=(…, 2, 1) already exists.
| schema: pg_catalog
| table: pg_ts_config_map
| constraint: pg_ts_config_map_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (COPY = tss.c)
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER tss.p
< error
| 2BP01 cannot drop text search parser tss.p because other objects depend on it
| detail: text search configuration tss.c depends on text search parser tss.p\ntext search configuration tss.cn depends on text search parser tss.p
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d (Accept = false)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d (Accept = maybe)
< error
| 42601 accept requires a Boolean value
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d (Foo = 1)
< error
| 22023 unrecognized simple dictionary parameter: "foo"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d (StopWords)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d_noinit (Accept = true)
< error
| 42601 text search template "t_noinit" does not accept options
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d_noinit (Accept)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.no_such_dict (Accept = true)
< error
| 42704 text search dictionary "tss.no_such_dict" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY no_such_schema.d (Accept = true)
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY simple (Accept = false)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY simple (Foo = 1)
< error
| 22023 unrecognized simple dictionary parameter: "foo"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY english_stem (StopWords)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, Accept = false)
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.dn (StopWords = english)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, Accept = 0)
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.dn (StopWords = english)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d2 (Foo = 1)
< error
| 22023 unrecognized simple dictionary parameter: "foo"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR email, url WITH tss.d2, simple
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR word WITH simple
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_map_index"
| detail: Key (mapcfg, maptokentype, mapseqno)=(…, 2, 1) already exists.
| schema: pg_catalog
| table: pg_ts_config_map
| constraint: pg_ts_config_map_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR email, email WITH simple
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR no_such_token WITH simple
< error
| 22023 token type "no_such_token" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR email WITH tss.no_such_dict
< error
| 42704 text search dictionary "tss.no_such_dict" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR email WITH no_such_schema.d
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.no_such_config ADD MAPPING FOR email WITH simple
< error
| 42704 text search configuration "tss.no_such_config" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION no_such_schema.c ADD MAPPING FOR email WITH simple
< error
| 42704 text search configuration "no_such_schema.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR email WITH simple
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR word WITH tss.d2
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_map_index"
| detail: Key (mapcfg, maptokentype, mapseqno)=(…, 2, 1) already exists.
| schema: pg_catalog
| table: pg_ts_config_map
| constraint: pg_ts_config_map_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING REPLACE tss.d WITH tss.d2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING REPLACE tss.no_such_dict WITH tss.d2
< error
| 42704 text search dictionary "tss.no_such_dict" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word REPLACE tss.d WITH tss.d2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING REPLACE tss.d WITH tss.d2
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c DROP MAPPING FOR word
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c DROP MAPPING FOR email
< error
| 42704 mapping for token type "email" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c DROP MAPPING IF EXISTS FOR email
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c DROP MAPPING IF EXISTS FOR no_such_token
< error
| 22023 token type "no_such_token" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c DROP MAPPING FOR word, asciiword
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION english ADD MAPPING FOR word WITH simple
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_map_index"
| detail: Key (mapcfg, maptokentype, mapseqno)=(…, 2, 1) already exists.
| schema: pg_catalog
| table: pg_ts_config_map
| constraint: pg_ts_config_map_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION english DROP MAPPING FOR tag
< error
| 42704 mapping for token type "tag" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION english DROP MAPPING FOR word
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c2 ADD MAPPING FOR asciiword WITH simple
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_map_index"
| detail: Key (mapcfg, maptokentype, mapseqno)=(…, 1, 1) already exists.
| schema: pg_catalog
| table: pg_ts_config_map
| constraint: pg_ts_config_map_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c2 DROP MAPPING FOR tag
< error
| 42704 mapping for token type "tag" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c_lx ADD MAPPING FOR no_such_token WITH simple
< error
| 22023 token type "no_such_token" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c_lx ADD MAPPING FOR word WITH simple
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| SET search_path = tss
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION c ADD MAPPING FOR email WITH d2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_temp.dtemp (TEMPLATE = simple)
< ok 0 -
> exec
| SET search_path = pg_temp, tss
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION c ADD MAPPING FOR email WITH dtemp
< error
| 42704 text search dictionary "dtemp" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER tss.p_lx CASCADE
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER tss.p
< error
| 2BP01 cannot drop text search parser tss.p because other objects depend on it
| detail: text search configuration tss.c depends on text search parser tss.p
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER tss.p CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c IS 'x'
< error
| 42704 text search configuration "tss.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH TEMPLATE tss.t
< error
| 2BP01 cannot drop text search template tss.t because other objects depend on it
| detail: text search dictionary tss.d2 depends on text search template tss.t
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH TEMPLATE tss.t CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH DICTIONARY tss.d2 IS 'x'
< error
| 42704 text search dictionary "tss.d2" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d
< error
| 2BP01 cannot drop text search dictionary tss.d because other objects depend on it
| detail: text search configuration tss.c depends on text search dictionary tss.d
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c IS 'x'
< error
| 42704 text search configuration "tss.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d_noinit
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d_noinit, tss.d
< error
| 2BP01 cannot drop desired object(s) because other objects depend on them
| detail: text search configuration tss.c depends on text search dictionary tss.d
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (PARSER = "default")
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.cn ADD MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d2
< error
| 2BP01 cannot drop text search dictionary tss.d2 because other objects depend on it
| detail: text search configuration tss.cn depends on text search dictionary tss.d2
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION tss.c
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION tss.c
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.no_such_dict
< error
| 42704 text search dictionary "tss.no_such_dict" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY IF EXISTS tss.no_such_dict
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION IF EXISTS no_such_schema.c
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION no_such_schema.c
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER "default"
< error
| 2BP01 cannot drop text search parser "default" because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER "default" CASCADE
< error
| 2BP01 cannot drop text search parser "default" because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH TEMPLATE simple
< error
| 2BP01 cannot drop text search template simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY simple CASCADE
< error
| 2BP01 cannot drop text search dictionary simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION pg_catalog.simple
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION simple RENAME TO simple2
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION simple2
< error
| 2BP01 cannot drop text search configuration simple2 because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION english
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY english_stem
< error
| 2BP01 cannot drop text search dictionary english_stem because other objects depend on it
| detail: text search configuration english depends on text search dictionary english_stem\ntext search configuration hindi depends on text search dictionary english_stem\ntext search configuration russian depends on text search dictionary english_stem\ntext search configuration tss.c2 depends on text search dictionary english_stem
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY english_stem CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION english IS 'x'
< error
| 42704 text search configuration "english" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY english_stem CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION russian IS 'x'
< error
| 42704 text search configuration "russian" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY english_stem CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c2 IS 'x'
< error
| 42704 text search configuration "tss.c2" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION danish
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY danish_stem
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH TEMPLATE snowball
< error
| 2BP01 cannot drop text search template snowball because other objects depend on it
| detail: text search dictionary arabic_stem depends on text search template snowball\ntext search configuration arabic depends on text search dictionary arabic_stem\ntext search dictionary armenian_stem depends on text search template snowball\ntext search configuration armenian depends on text search dictionary armenian_stem\ntext search dictionary basque_stem depends on text search template snowball\ntext search configuration basque depends on text search dictionary basque_stem\ntext search dictionary catalan_stem depends on text search template snowball\ntext search configuration catalan depends on text search dictionary catalan_stem\ntext search dictionary danish_stem depends on text search template snowball\ntext search configuration danish depends on text search dictionary danish_stem\ntext search dictionary dutch_stem depends on text search template snowball\ntext search configuration dutch depends on text search dictionary dutch_stem\ntext search dictionary english_stem depends on text search template snowball\ntext search configuration english depends on text search dictionary english_stem\ntext search configuration tss.c2 depends on text search dictionary english_stem\ntext search dictionary finnish_stem depends on text search template snowball\ntext search configuration finnish depends on text search dictionary finnish_stem\ntext search dictionary french_stem depends on text search template snowball\ntext search configuration french depends on text search dictionary french_stem\ntext search dictionary german_stem depends on text search template snowball\ntext search configuration german depends on text search dictionary german_stem\ntext search dictionary greek_stem depends on text search template snowball\ntext search configuration greek depends on text search dictionary greek_stem\ntext search dictionary hindi_stem depends on text search template snowball\ntext search configuration hindi depends on text search dictionary hindi_stem\ntext search dictionary hungarian_stem depends on text search template snowball\ntext search configuration hungarian depends on text search dictionary hungarian_stem\ntext search dictionary indonesian_stem depends on text search template snowball\ntext search configuration indonesian depends on text search dictionary indonesian_stem\ntext search dictionary irish_stem depends on text search template snowball\ntext search configuration irish depends on text search dictionary irish_stem\ntext search dictionary italian_stem depends on text search template snowball\ntext search configuration italian depends on text search dictionary italian_stem\ntext search dictionary lithuanian_stem depends on text search template snowball\ntext search configuration lithuanian depends on text search dictionary lithuanian_stem\ntext search dictionary nepali_stem depends on text search template snowball\ntext search configuration nepali depends on text search dictionary nepali_stem\ntext search dictionary norwegian_stem depends on text search template snowball\ntext search configuration norwegian depends on text search dictionary norwegian_stem\ntext search dictionary portuguese_stem depends on text search template snowball\ntext search configuration portuguese depends on text search dictionary portuguese_stem\ntext search dictionary romanian_stem depends on text search template snowball\ntext search configuration romanian depends on text search dictionary romanian_stem\ntext search dictionary russian_stem depends on text search template snowball\ntext search configuration russian depends on text search dictionary russian_stem\ntext search dictionary serbian_stem depends on text search template snowball\ntext search configuration serbian depends on text search dictionary serbian_stem\ntext search dictionary spanish_stem depends on text search template snowball\ntext search configuration spanish depends on text search dictionary spanish_stem\ntext search dictionary swedish_stem depends on text search template snowball\ntext search configuration swedish depends on text search dictionary swedish_stem\ntext search dictionary tamil_stem depends on text search template snowball\ntext search configuration tamil depends on text search dictionary tamil_stem\ntext search dictionary turkish_stem depends on text search template snowball\ntext search configuration turkish depends on text search dictionary turkish_stem\ntext search dictionary yiddish_stem depends on text search template snowball\ntext search configuration yiddish depends on text search dictionary yiddish_stem
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH TEMPLATE snowball CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c2 IS 'x'
< error
| 42704 text search configuration "tss.c2" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP FUNCTION tss.st(internal, integer)
< error
| 2BP01 cannot drop function tss.st(internal,integer) because other objects depend on it
| detail: text search parser tss.p depends on function tss.st(internal,integer)\ntext search configuration tss.c depends on text search parser tss.p
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP FUNCTION tss.st(internal, integer) CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c IS 'x'
< error
| 42704 text search configuration "tss.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP FUNCTION tss.lz(internal, internal, internal, internal)
< error
| 2BP01 cannot drop function tss.lz(internal,internal,internal,internal) because other objects depend on it
| detail: text search template tss.t depends on function tss.lz(internal,internal,internal,internal)\ntext search dictionary tss.d2 depends on text search template tss.t
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP FUNCTION tss.lx(internal)
< error
| 2BP01 cannot drop function tss.lx(internal) because other objects depend on it
| detail: text search parser tss.p_lx depends on function tss.lx(internal)\ntext search configuration tss.c_lx depends on text search parser tss.p_lx
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TABLE tss.tab (b text)
< ok 0 -
> exec
| CREATE INDEX tab_idx ON tss.tab (to_tsvector('tss.c'::regconfig, b))
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION tss.c
< error
| 2BP01 cannot drop text search configuration tss.c because other objects depend on it
| detail: index tss.tab_idx depends on text search configuration tss.c
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TABLE tss.tab (b text)
< ok 0 -
> exec
| CREATE INDEX tab_idx ON tss.tab (to_tsvector('tss.c'::regconfig, b))
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION tss.c CASCADE
< ok 0 -
> exec
| DROP INDEX tss.tab_idx
< error
| 42704 index "tab_idx" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TABLE tss.tab (b text)
< ok 0 -
> exec
| CREATE INDEX tab_idx ON tss.tab (to_tsvector('english', b))
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION english
< error
| 2BP01 cannot drop text search configuration english because other objects depend on it
| detail: index tss.tab_idx depends on text search configuration english
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW tss.v AS SELECT 'tss.d2'::regdictionary AS d
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d2
< error
| 2BP01 cannot drop text search dictionary tss.d2 because other objects depend on it
| detail: view tss.v depends on text search dictionary tss.d2
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c RENAME TO cn
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d RENAME TO d2
< error
| 42710 text search dictionary "d2" already exists in schema "tss"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH TEMPLATE tss.t RENAME TO t
< error
| 42710 text search template "t" already exists in schema "tss"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH PARSER tss.no_such_parser RENAME TO pn
< error
| 42704 text search parser "tss.no_such_parser" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.ttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttt (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d RENAME TO tttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttx
< error
| 42710 text search dictionary "ttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttt" already exists in schema "tss"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c RENAME TO cn
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR email WITH simple
< error
| 42704 text search configuration "tss.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c RENAME TO cn
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.cn ADD MAPPING FOR word WITH simple
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_map_index"
| detail: Key (mapcfg, maptokentype, mapseqno)=(…, 2, 1) already exists.
| schema: pg_catalog
| table: pg_ts_config_map
| constraint: pg_ts_config_map_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION simple RENAME TO simple2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY english_stem RENAME TO simple
< error
| 42710 text search dictionary "simple" already exists in schema "pg_catalog"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY english_stem RENAME TO stem
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY stem
< error
| 2BP01 cannot drop text search dictionary stem because other objects depend on it
| detail: text search configuration english depends on text search dictionary stem\ntext search configuration hindi depends on text search dictionary stem\ntext search configuration russian depends on text search dictionary stem\ntext search configuration tss.c2 depends on text search dictionary stem
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d SET SCHEMA tss2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.d (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d SET SCHEMA tss2
< error
| 42710 text search dictionary "d" already exists in schema "tss2"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH PARSER tss.p SET SCHEMA tss
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH TEMPLATE tss.t SET SCHEMA no_such_schema
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH TEMPLATE tss.no_such_template SET SCHEMA tss2
< error
| 42704 text search template "tss.no_such_template" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c SET SCHEMA pg_temp
< error
| 0A000 cannot move objects into or out of temporary schemas
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION english SET SCHEMA tss
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d SET SCHEMA tss2
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR email WITH tss2.d
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d OWNER TO tsr_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c OWNER TO tsr_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d OWNER TO no_such_role
< error
| 42704 role "no_such_role" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.no_such_config OWNER TO tsr_r
< error
| 42704 text search configuration "tss.no_such_config" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d2 OWNER TO tsr_r
< ok 0 -
> exec
| DROP OWNED BY tsr_r
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH DICTIONARY tss.d2 IS 'x'
< error
| 42704 text search dictionary "tss.d2" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d OWNER TO tsr_r
< ok 0 -
> exec
| DROP OWNED BY tsr_r
< error
| 2BP01 cannot drop text search dictionary tss.d because other objects depend on it
| detail: text search configuration tss.c depends on text search dictionary tss.d
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d OWNER TO tsr_r
< ok 0 -
> exec
| DROP OWNED BY tsr_r CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c IS 'x'
< error
| 42704 text search configuration "tss.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d OWNER TO tsr_r
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c OWNER TO tsr_r
< ok 0 -
> exec
| DROP OWNED BY tsr_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY simple OWNER TO tsr_r
< ok 0 -
> exec
| DROP OWNED BY tsr_r
< error
| 2BP01 cannot drop text search dictionary simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY english_stem OWNER TO tsr_r
< ok 0 -
> exec
| DROP OWNED BY tsr_r
< error
| 2BP01 cannot drop text search dictionary english_stem because other objects depend on it
| detail: text search configuration english depends on text search dictionary english_stem\ntext search configuration hindi depends on text search dictionary english_stem\ntext search configuration russian depends on text search dictionary english_stem\ntext search configuration tss.c2 depends on text search dictionary english_stem
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d2 OWNER TO tsr_r
< ok 0 -
> exec
| DROP ROLE tsr_r
< error
| 2BP01 role "tsr_r" cannot be dropped because some objects depend on it
| detail: owner of text search dictionary tss.d2
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d2 OWNER TO tsr_r
< ok 0 -
> exec
| REASSIGN OWNED BY tsr_r TO CURRENT_USER
< ok 0 -
> exec
| DROP ROLE tsr_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH TEMPLATE tss.t IS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH PARSER tss.no_such_parser IS 'x'
< error
| 42704 text search parser "tss.no_such_parser" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION english IS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION armenian IS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.dn (TEMPLATE = simple)
< ok 0 -
> exec
| DROP SCHEMA tss2
< error
| 2BP01 cannot drop schema tss2 because other objects depend on it
| detail: text search dictionary tss2.dn depends on schema tss2
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP SCHEMA tss2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP SCHEMA tss CASCADE
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION public.c (PARSER = tss.p)
< error
| 3F000 schema "tss" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple SET SCHEMA tss2
< ok 0 -
> exec
| DROP SCHEMA tss2 CASCADE
< error
| 2BP01 cannot drop text search configuration tss2.simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY pg_catalog.simple SET SCHEMA tss2
< ok 0 -
> exec
| DROP SCHEMA tss2
< error
| 2BP01 cannot drop text search dictionary tss2.simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER SCHEMA tss2 OWNER TO tsr_r
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple SET SCHEMA tss2
< ok 0 -
> exec
| DROP OWNED BY tsr_r CASCADE
< error
| 2BP01 cannot drop text search configuration tss2.simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION english SET SCHEMA tss2
< ok 0 -
> exec
| DROP SCHEMA tss2 CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION english IS 'x'
< error
| 42704 text search configuration "english" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_temp.dt (TEMPLATE = simple)
< ok 0 -
> exec
| DISCARD TEMP
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_temp.dt (TEMPLATE = simple)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_temp.dt (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH pg_temp.dt
< ok 0 -
> exec
| DISCARD TEMP
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c IS 'x'
< error
| 42704 text search configuration "tss.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.dn (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss2.dn
< ok 0 -
> exec
| DROP SCHEMA tss2 CASCADE
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss2.tn (INIT = tss.ini, LEXIZE = tss.lz)
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.dn (TEMPLATE = tss2.tn)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss2.dn
< ok 0 -
> exec
| DROP SCHEMA tss CASCADE
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d2 CASCADE
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| DROP FUNCTION tss.ini(internal) CASCADE
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d2 OWNER TO tsr_r
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| DROP OWNED BY tsr_r CASCADE
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss.d2
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| DROP EXTENSION hstore CASCADE
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_temp.dt (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH pg_temp.dt
< ok 0 -
> exec
| DISCARD TEMP
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION pg_temp.ini(internal) RETURNS internal LANGUAGE internal STRICT AS 'dsimple_init'
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.tn (INIT = pg_temp.ini, LEXIZE = dsimple_lexize)
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = tss.tn)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss.dn
< ok 0 -
> exec
| DISCARD TEMP
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION pg_temp.ini(internal) RETURNS internal LANGUAGE internal STRICT AS 'dsimple_init'
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.tn (INIT = pg_temp.ini, LEXIZE = dsimple_lexize)
< ok 0 -
> exec
| DISCARD TEMP
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH TEMPLATE tss.tn IS 'x'
< error
| 42704 text search template "tss.tn" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss2.cn (PARSER = tss.p)
< ok 0 -
> exec
| DROP SCHEMA tss CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss2.cn IS 'x'
< error
| 42704 text search configuration "tss2.cn" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss.d2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH TEMPLATE tss.no_such_template
< error
| 42704 text search template "tss.no_such_template" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH PARSER tss.p
< ok 0 -
> exec ^
< error
| 55000 text search parser tss.p is already a member of extension "hstore"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore DROP TEXT SEARCH DICTIONARY tss.d2
< error
| 55000 text search dictionary tss.d2 is not a member of extension "hstore"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss.d2
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d2
< error
| 2BP01 cannot drop text search dictionary tss.d2 because extension hstore requires it
| hint: You can drop extension hstore instead.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss.d2
< ok 0 -
> exec
| DROP EXTENSION hstore
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH DICTIONARY tss.d2 IS 'x'
< error
| 42704 text search dictionary "tss.d2" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss.d
< ok 0 -
> exec
| DROP EXTENSION hstore
< error
| 2BP01 cannot drop extension hstore because other objects depend on it
| detail: text search configuration tss.c depends on text search dictionary tss.d
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss.d
< ok 0 -
> exec
| DROP EXTENSION hstore CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c IS 'x'
< error
| 42704 text search configuration "tss.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY simple
< ok 0 -
> exec
| DROP EXTENSION hstore
< error
| 2BP01 cannot drop text search dictionary simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH CONFIGURATION danish
< ok 0 -
> exec
| DROP EXTENSION hstore
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION danish IS 'x'
< error
| 42704 text search configuration "danish" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION unaccent
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH unaccent, simple
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION unaccent
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY unaccent
< error
| 2BP01 cannot drop text search dictionary unaccent because extension unaccent requires it
| hint: You can drop extension unaccent instead.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION unaccent
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH unaccent, simple
< ok 0 -
> exec
| DROP EXTENSION unaccent
< error
| 2BP01 cannot drop extension unaccent because other objects depend on it
| detail: text search configuration tss.c depends on text search dictionary unaccent
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION unaccent
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = unaccent, Rules = 'unaccent')
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION unaccent
< ok 0 -
> exec
| DROP EXTENSION unaccent
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = unaccent, Rules = 'unaccent')
< error
| 42704 text search template "unaccent" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH CONFIGURATION tss.c
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH CONFIGURATION tss.c
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER tss.p CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| CREATE TABLE tss.tab (b text)
< ok 0 -
> exec
| CREATE INDEX tab_idx ON tss.tab (to_tsvector('tss.c'::regconfig, b))
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TABLE tss.tab
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION tss.c CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< error
| 42710 extension "hstore" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| CREATE EXTENSION unaccent
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH unaccent
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH CONFIGURATION tss.c
< ok 0 -
> exec
| DROP EXTENSION unaccent CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH CONFIGURATION tss.c
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d OWNER TO tsr_r
< ok 0 -
> exec
| DROP OWNED BY tsr_r CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH TEMPLATE tss.t
< ok 0 -
> exec
| DROP FUNCTION tss.ini(internal) CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.dn (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH tss2.dn
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH CONFIGURATION tss.c
< ok 0 -
> exec
| DROP SCHEMA tss2 CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER FUNCTION tss.ini(internal) OWNER TO tsr_r
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH TEMPLATE tss.t
< ok 0 -
> exec
| DROP OWNED BY tsr_r CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER FUNCTION tss.ini(internal) OWNER TO tsr_r
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| DROP OWNED BY tsr_r CASCADE
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore SCHEMA tss2
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.dn (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss2.dn
< ok 0 -
> exec
| ALTER EXTENSION hstore SET SCHEMA tss
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore SCHEMA tss2
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.dn (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss2.dn
< ok 0 -
> exec
| ALTER EXTENSION hstore SET SCHEMA tss
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH DICTIONARY tss.dn IS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore SCHEMA tss2
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.d (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss2.d
< ok 0 -
> exec
| ALTER EXTENSION hstore SET SCHEMA tss
< error
| 42710 text search dictionary "d" already exists in schema "tss"
> exec
| ROLLBACK
< ok 0 -

== TestTextSearch pg15#1
> exec
| CREATE ROLE tsr_r
< ok 0 -
> exec
| CREATE SCHEMA tss
< ok 0 -
> exec
| CREATE SCHEMA tss2
< ok 0 -
> exec
| CREATE FUNCTION tss.st(internal, integer) RETURNS internal LANGUAGE internal STRICT AS 'prsd_start'
< ok 0 -
> exec
| CREATE FUNCTION tss.lx(internal) RETURNS internal LANGUAGE internal STRICT AS 'prsd_lextype'
< ok 0 -
> exec
| CREATE FUNCTION tss.ini(internal) RETURNS internal LANGUAGE internal STRICT AS 'dsimple_init'
< ok 0 -
> exec
| CREATE FUNCTION tss.lz(internal, internal, internal, internal) RETURNS internal LANGUAGE internal STRICT AS 'dsimple_lexize'
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER tss.p (START = tss.st, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER tss.p_lx (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = tss.lx)
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.t (INIT = tss.ini, LEXIZE = tss.lz)
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.t_noinit (LEXIZE = dsimple_lexize)
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.d (TEMPLATE = simple, StopWords = english)
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.d2 (TEMPLATE = tss.t)
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.d_noinit (TEMPLATE = tss.t_noinit)
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.c (PARSER = tss.p)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR word, asciiword WITH tss.d, simple
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.c2 (COPY = english)
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.c_lx (PARSER = tss.p_lx)
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER tss.pn (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER tss.p (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_parser_prsname_index"
| detail: Key (prsname, prsnamespace)=(p, …) already exists.
| schema: pg_catalog
| table: pg_ts_parser
| constraint: pg_ts_parser_prsname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER pg_catalog."default" (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_parser_prsname_index"
| detail: Key (prsname, prsnamespace)=(default, 11) already exists.
| schema: pg_catalog
| table: pg_ts_parser
| constraint: pg_ts_parser_prsname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER "default" (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER tss.ttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttt (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER tss.tttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttx (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_parser_prsname_index"
| detail: Key (prsname, prsnamespace)=(ttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttt, …) already exists.
| schema: pg_catalog
| table: pg_ts_parser
| constraint: pg_ts_parser_prsname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.tn (LEXIZE = dsimple_lexize)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.t (LEXIZE = dsimple_lexize)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_template_tmplname_index"
| detail: Key (tmplname, tmplnamespace)=(t, …) already exists.
| schema: pg_catalog
| table: pg_ts_template
| constraint: pg_ts_template_tmplname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE pg_catalog.simple (LEXIZE = dsimple_lexize)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_template_tmplname_index"
| detail: Key (tmplname, tmplnamespace)=(simple, 11) already exists.
| schema: pg_catalog
| table: pg_ts_template
| constraint: pg_ts_template_tmplname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.tn (INIT = dsnowball_init, LEXIZE = dsnowball_lexize)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.tn (LEXIZE = pg_catalog.dsnowball_lexize)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.tn (INIT = tss.ini, INIT = dsimple_init, LEXIZE = dsimple_lexize)
< ok 0 -
> exec
| DROP FUNCTION tss.ini(internal)
< error
| 2BP01 cannot drop function tss.ini(internal) because other objects depend on it
| detail: text search template tss.t depends on function tss.ini(internal)\ntext search dictionary tss.d2 depends on text search template tss.t
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER tss.p CASCADE
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER tss.pn (START = tss.st, START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< ok 0 -
> exec
| DROP FUNCTION tss.st(internal, integer)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.tn (INIT = dsnowball_lexize, LEXIZE = dsnowball_lexize)
< error
| 42883 function dsnowball_lexize(internal) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.d (TEMPLATE = simple)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_dict_dictname_index"
| detail: Key (dictname, dictnamespace)=(d, …) already exists.
| schema: pg_catalog
| table: pg_ts_dict
| constraint: pg_ts_dict_dictname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_catalog.simple (TEMPLATE = simple)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_dict_dictname_index"
| detail: Key (dictname, dictnamespace)=(simple, 11) already exists.
| schema: pg_catalog
| table: pg_ts_dict
| constraint: pg_ts_dict_dictname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_catalog.english_stem (TEMPLATE = simple)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_dict_dictname_index"
| detail: Key (dictname, dictnamespace)=(english_stem, 11) already exists.
| schema: pg_catalog
| table: pg_ts_dict
| constraint: pg_ts_dict_dictname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY english_stem (TEMPLATE = simple)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_catalog.estonian_stem (TEMPLATE = simple)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_catalog.yiddish_stem (TEMPLATE = simple)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_dict_dictname_index"
| detail: Key (dictname, dictnamespace)=(yiddish_stem, 11) already exists.
| schema: pg_catalog
| table: pg_ts_dict
| constraint: pg_ts_dict_dictname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = tss.no_such_template)
< error
| 42704 text search template "tss.no_such_template" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = no_such_schema.simple)
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| SET search_path = tss
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY dn (TEMPLATE = t_noinit)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = t_noinit)
< error
| 42704 text search template "t_noinit" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = snowball, Language = english)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = synonym, Synonyms = synonym_sample)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = tss.t_noinit, Accept = true)
< error
| 42601 text search template "t_noinit" does not accept options
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, Foo = 1)
< error
| 22023 unrecognized simple dictionary parameter: "foo"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, Accept = maybe)
< error
| 42601 accept requires a Boolean value
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, Accept = true, Accept = false)
< error
| 22023 multiple Accept parameters
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, StopWords)
< error
| 42601 stopwords requires a parameter
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = synonym, Synonyms = synonym_sample, CaseSensitive)
< error
| 42601 casesensitive requires a parameter
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = tss.t, Accept)
< error
| 42601 accept requires a parameter
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, Accept = 0)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = tss.t, Foo = 1)
< error
| 22023 unrecognized simple dictionary parameter: "foo"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = tss.t, Accept = false)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (PARSER = "default")
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.c (PARSER = "default")
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_cfgname_index"
| detail: Key (cfgname, cfgnamespace)=(c, …) already exists.
| schema: pg_catalog
| table: pg_ts_config
| constraint: pg_ts_config_cfgname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION pg_catalog.english (PARSER = "default")
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_cfgname_index"
| detail: Key (cfgname, cfgnamespace)=(english, 11) already exists.
| schema: pg_catalog
| table: pg_ts_config
| constraint: pg_ts_config_cfgname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION pg_catalog.greek (PARSER = "default")
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_cfgname_index"
| detail: Key (cfgname, cfgnamespace)=(greek, 11) already exists.
| schema: pg_catalog
| table: pg_ts_config
| constraint: pg_ts_config_cfgname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (PARSER = tss.no_such_parser)
< error
| 42704 text search parser "tss.no_such_parser" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (PARSER = no_such_schema.p)
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (COPY = tss.c)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (COPY = tss.no_such_config)
< error
| 42704 text search configuration "tss.no_such_config" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (COPY = greek)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (COPY = estonian)
< error
| 42704 text search configuration "estonian" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (COPY = tss.c)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.cn ADD MAPPING FOR word WITH simple
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_map_index"
| detail: Key (mapcfg, maptokentype, mapseqno)=(…, 2, 1) already exists.
| schema: pg_catalog
| table: pg_ts_config_map
| constraint: pg_ts_config_map_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (COPY = tss.c)
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER tss.p
< error
| 2BP01 cannot drop text search parser tss.p because other objects depend on it
| detail: text search configuration tss.c depends on text search parser tss.p\ntext search configuration tss.cn depends on text search parser tss.p
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d (Accept = false)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d (Accept = maybe)
< error
| 42601 accept requires a Boolean value
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d (Foo = 1)
< error
| 22023 unrecognized simple dictionary parameter: "foo"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d (StopWords)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d_noinit (Accept = true)
< error
| 42601 text search template "t_noinit" does not accept options
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d_noinit (Accept)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.no_such_dict (Accept = true)
< error
| 42704 text search dictionary "tss.no_such_dict" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY no_such_schema.d (Accept = true)
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY simple (Accept = false)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY simple (Foo = 1)
< error
| 22023 unrecognized simple dictionary parameter: "foo"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY english_stem (StopWords)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, Accept = false)
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.dn (StopWords = english)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, Accept = 0)
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.dn (StopWords = english)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d2 (Foo = 1)
< error
| 22023 unrecognized simple dictionary parameter: "foo"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR email, url WITH tss.d2, simple
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR word WITH simple
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_map_index"
| detail: Key (mapcfg, maptokentype, mapseqno)=(…, 2, 1) already exists.
| schema: pg_catalog
| table: pg_ts_config_map
| constraint: pg_ts_config_map_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR email, email WITH simple
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR no_such_token WITH simple
< error
| 22023 token type "no_such_token" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR email WITH tss.no_such_dict
< error
| 42704 text search dictionary "tss.no_such_dict" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR email WITH no_such_schema.d
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.no_such_config ADD MAPPING FOR email WITH simple
< error
| 42704 text search configuration "tss.no_such_config" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION no_such_schema.c ADD MAPPING FOR email WITH simple
< error
| 42704 text search configuration "no_such_schema.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR email WITH simple
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR word WITH tss.d2
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_map_index"
| detail: Key (mapcfg, maptokentype, mapseqno)=(…, 2, 1) already exists.
| schema: pg_catalog
| table: pg_ts_config_map
| constraint: pg_ts_config_map_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING REPLACE tss.d WITH tss.d2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING REPLACE tss.no_such_dict WITH tss.d2
< error
| 42704 text search dictionary "tss.no_such_dict" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word REPLACE tss.d WITH tss.d2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING REPLACE tss.d WITH tss.d2
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c DROP MAPPING FOR word
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c DROP MAPPING FOR email
< error
| 42704 mapping for token type "email" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c DROP MAPPING IF EXISTS FOR email
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c DROP MAPPING IF EXISTS FOR no_such_token
< error
| 22023 token type "no_such_token" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c DROP MAPPING FOR word, asciiword
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION english ADD MAPPING FOR word WITH simple
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_map_index"
| detail: Key (mapcfg, maptokentype, mapseqno)=(…, 2, 1) already exists.
| schema: pg_catalog
| table: pg_ts_config_map
| constraint: pg_ts_config_map_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION english DROP MAPPING FOR tag
< error
| 42704 mapping for token type "tag" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION english DROP MAPPING FOR word
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c2 ADD MAPPING FOR asciiword WITH simple
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_map_index"
| detail: Key (mapcfg, maptokentype, mapseqno)=(…, 1, 1) already exists.
| schema: pg_catalog
| table: pg_ts_config_map
| constraint: pg_ts_config_map_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c2 DROP MAPPING FOR tag
< error
| 42704 mapping for token type "tag" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c_lx ADD MAPPING FOR no_such_token WITH simple
< error
| 22023 token type "no_such_token" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c_lx ADD MAPPING FOR word WITH simple
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| SET search_path = tss
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION c ADD MAPPING FOR email WITH d2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_temp.dtemp (TEMPLATE = simple)
< ok 0 -
> exec
| SET search_path = pg_temp, tss
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION c ADD MAPPING FOR email WITH dtemp
< error
| 42704 text search dictionary "dtemp" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER tss.p_lx CASCADE
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER tss.p
< error
| 2BP01 cannot drop text search parser tss.p because other objects depend on it
| detail: text search configuration tss.c depends on text search parser tss.p
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER tss.p CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c IS 'x'
< error
| 42704 text search configuration "tss.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH TEMPLATE tss.t
< error
| 2BP01 cannot drop text search template tss.t because other objects depend on it
| detail: text search dictionary tss.d2 depends on text search template tss.t
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH TEMPLATE tss.t CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH DICTIONARY tss.d2 IS 'x'
< error
| 42704 text search dictionary "tss.d2" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d
< error
| 2BP01 cannot drop text search dictionary tss.d because other objects depend on it
| detail: text search configuration tss.c depends on text search dictionary tss.d
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c IS 'x'
< error
| 42704 text search configuration "tss.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d_noinit
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d_noinit, tss.d
< error
| 2BP01 cannot drop desired object(s) because other objects depend on them
| detail: text search configuration tss.c depends on text search dictionary tss.d
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (PARSER = "default")
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.cn ADD MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d2
< error
| 2BP01 cannot drop text search dictionary tss.d2 because other objects depend on it
| detail: text search configuration tss.cn depends on text search dictionary tss.d2
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION tss.c
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION tss.c
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.no_such_dict
< error
| 42704 text search dictionary "tss.no_such_dict" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY IF EXISTS tss.no_such_dict
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION IF EXISTS no_such_schema.c
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION no_such_schema.c
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER "default"
< error
| 2BP01 cannot drop text search parser "default" because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER "default" CASCADE
< error
| 2BP01 cannot drop text search parser "default" because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH TEMPLATE simple
< error
| 2BP01 cannot drop text search template simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY simple CASCADE
< error
| 2BP01 cannot drop text search dictionary simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION pg_catalog.simple
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION simple RENAME TO simple2
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION simple2
< error
| 2BP01 cannot drop text search configuration simple2 because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION english
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY english_stem
< error
| 2BP01 cannot drop text search dictionary english_stem because other objects depend on it
| detail: text search configuration english depends on text search dictionary english_stem\ntext search configuration hindi depends on text search dictionary english_stem\ntext search configuration russian depends on text search dictionary english_stem\ntext search configuration tss.c2 depends on text search dictionary english_stem
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY english_stem CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION english IS 'x'
< error
| 42704 text search configuration "english" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY english_stem CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION russian IS 'x'
< error
| 42704 text search configuration "russian" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY english_stem CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c2 IS 'x'
< error
| 42704 text search configuration "tss.c2" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION danish
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY danish_stem
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH TEMPLATE snowball
< error
| 2BP01 cannot drop text search template snowball because other objects depend on it
| detail: text search dictionary arabic_stem depends on text search template snowball\ntext search configuration arabic depends on text search dictionary arabic_stem\ntext search dictionary armenian_stem depends on text search template snowball\ntext search configuration armenian depends on text search dictionary armenian_stem\ntext search dictionary basque_stem depends on text search template snowball\ntext search configuration basque depends on text search dictionary basque_stem\ntext search dictionary catalan_stem depends on text search template snowball\ntext search configuration catalan depends on text search dictionary catalan_stem\ntext search dictionary danish_stem depends on text search template snowball\ntext search configuration danish depends on text search dictionary danish_stem\ntext search dictionary dutch_stem depends on text search template snowball\ntext search configuration dutch depends on text search dictionary dutch_stem\ntext search dictionary english_stem depends on text search template snowball\ntext search configuration english depends on text search dictionary english_stem\ntext search configuration tss.c2 depends on text search dictionary english_stem\ntext search dictionary finnish_stem depends on text search template snowball\ntext search configuration finnish depends on text search dictionary finnish_stem\ntext search dictionary french_stem depends on text search template snowball\ntext search configuration french depends on text search dictionary french_stem\ntext search dictionary german_stem depends on text search template snowball\ntext search configuration german depends on text search dictionary german_stem\ntext search dictionary greek_stem depends on text search template snowball\ntext search configuration greek depends on text search dictionary greek_stem\ntext search dictionary hindi_stem depends on text search template snowball\ntext search configuration hindi depends on text search dictionary hindi_stem\ntext search dictionary hungarian_stem depends on text search template snowball\ntext search configuration hungarian depends on text search dictionary hungarian_stem\ntext search dictionary indonesian_stem depends on text search template snowball\ntext search configuration indonesian depends on text search dictionary indonesian_stem\ntext search dictionary irish_stem depends on text search template snowball\ntext search configuration irish depends on text search dictionary irish_stem\ntext search dictionary italian_stem depends on text search template snowball\ntext search configuration italian depends on text search dictionary italian_stem\ntext search dictionary lithuanian_stem depends on text search template snowball\ntext search configuration lithuanian depends on text search dictionary lithuanian_stem\ntext search dictionary nepali_stem depends on text search template snowball\ntext search configuration nepali depends on text search dictionary nepali_stem\ntext search dictionary norwegian_stem depends on text search template snowball\ntext search configuration norwegian depends on text search dictionary norwegian_stem\ntext search dictionary portuguese_stem depends on text search template snowball\ntext search configuration portuguese depends on text search dictionary portuguese_stem\ntext search dictionary romanian_stem depends on text search template snowball\ntext search configuration romanian depends on text search dictionary romanian_stem\ntext search dictionary russian_stem depends on text search template snowball\ntext search configuration russian depends on text search dictionary russian_stem\ntext search dictionary serbian_stem depends on text search template snowball\ntext search configuration serbian depends on text search dictionary serbian_stem\ntext search dictionary spanish_stem depends on text search template snowball\ntext search configuration spanish depends on text search dictionary spanish_stem\ntext search dictionary swedish_stem depends on text search template snowball\ntext search configuration swedish depends on text search dictionary swedish_stem\ntext search dictionary tamil_stem depends on text search template snowball\ntext search configuration tamil depends on text search dictionary tamil_stem\ntext search dictionary turkish_stem depends on text search template snowball\ntext search configuration turkish depends on text search dictionary turkish_stem\ntext search dictionary yiddish_stem depends on text search template snowball\ntext search configuration yiddish depends on text search dictionary yiddish_stem
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH TEMPLATE snowball CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c2 IS 'x'
< error
| 42704 text search configuration "tss.c2" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP FUNCTION tss.st(internal, integer)
< error
| 2BP01 cannot drop function tss.st(internal,integer) because other objects depend on it
| detail: text search parser tss.p depends on function tss.st(internal,integer)\ntext search configuration tss.c depends on text search parser tss.p
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP FUNCTION tss.st(internal, integer) CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c IS 'x'
< error
| 42704 text search configuration "tss.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP FUNCTION tss.lz(internal, internal, internal, internal)
< error
| 2BP01 cannot drop function tss.lz(internal,internal,internal,internal) because other objects depend on it
| detail: text search template tss.t depends on function tss.lz(internal,internal,internal,internal)\ntext search dictionary tss.d2 depends on text search template tss.t
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP FUNCTION tss.lx(internal)
< error
| 2BP01 cannot drop function tss.lx(internal) because other objects depend on it
| detail: text search parser tss.p_lx depends on function tss.lx(internal)\ntext search configuration tss.c_lx depends on text search parser tss.p_lx
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TABLE tss.tab (b text)
< ok 0 -
> exec
| CREATE INDEX tab_idx ON tss.tab (to_tsvector('tss.c'::regconfig, b))
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION tss.c
< error
| 2BP01 cannot drop text search configuration tss.c because other objects depend on it
| detail: index tss.tab_idx depends on text search configuration tss.c
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TABLE tss.tab (b text)
< ok 0 -
> exec
| CREATE INDEX tab_idx ON tss.tab (to_tsvector('tss.c'::regconfig, b))
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION tss.c CASCADE
< ok 0 -
> exec
| DROP INDEX tss.tab_idx
< error
| 42704 index "tab_idx" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TABLE tss.tab (b text)
< ok 0 -
> exec
| CREATE INDEX tab_idx ON tss.tab (to_tsvector('english', b))
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION english
< error
| 2BP01 cannot drop text search configuration english because other objects depend on it
| detail: index tss.tab_idx depends on text search configuration english
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW tss.v AS SELECT 'tss.d2'::regdictionary AS d
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d2
< error
| 2BP01 cannot drop text search dictionary tss.d2 because other objects depend on it
| detail: view tss.v depends on text search dictionary tss.d2
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c RENAME TO cn
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d RENAME TO d2
< error
| 42710 text search dictionary "d2" already exists in schema "tss"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH TEMPLATE tss.t RENAME TO t
< error
| 42710 text search template "t" already exists in schema "tss"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH PARSER tss.no_such_parser RENAME TO pn
< error
| 42704 text search parser "tss.no_such_parser" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.ttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttt (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d RENAME TO tttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttx
< error
| 42710 text search dictionary "ttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttt" already exists in schema "tss"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c RENAME TO cn
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR email WITH simple
< error
| 42704 text search configuration "tss.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c RENAME TO cn
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.cn ADD MAPPING FOR word WITH simple
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_map_index"
| detail: Key (mapcfg, maptokentype, mapseqno)=(…, 2, 1) already exists.
| schema: pg_catalog
| table: pg_ts_config_map
| constraint: pg_ts_config_map_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION simple RENAME TO simple2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY english_stem RENAME TO simple
< error
| 42710 text search dictionary "simple" already exists in schema "pg_catalog"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY english_stem RENAME TO stem
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY stem
< error
| 2BP01 cannot drop text search dictionary stem because other objects depend on it
| detail: text search configuration english depends on text search dictionary stem\ntext search configuration hindi depends on text search dictionary stem\ntext search configuration russian depends on text search dictionary stem\ntext search configuration tss.c2 depends on text search dictionary stem
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d SET SCHEMA tss2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.d (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d SET SCHEMA tss2
< error
| 42710 text search dictionary "d" already exists in schema "tss2"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH PARSER tss.p SET SCHEMA tss
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH TEMPLATE tss.t SET SCHEMA no_such_schema
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH TEMPLATE tss.no_such_template SET SCHEMA tss2
< error
| 42704 text search template "tss.no_such_template" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c SET SCHEMA pg_temp
< error
| 0A000 cannot move objects into or out of temporary schemas
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION english SET SCHEMA tss
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d SET SCHEMA tss2
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR email WITH tss2.d
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d OWNER TO tsr_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c OWNER TO tsr_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d OWNER TO no_such_role
< error
| 42704 role "no_such_role" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.no_such_config OWNER TO tsr_r
< error
| 42704 text search configuration "tss.no_such_config" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d2 OWNER TO tsr_r
< ok 0 -
> exec
| DROP OWNED BY tsr_r
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH DICTIONARY tss.d2 IS 'x'
< error
| 42704 text search dictionary "tss.d2" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d OWNER TO tsr_r
< ok 0 -
> exec
| DROP OWNED BY tsr_r
< error
| 2BP01 cannot drop text search dictionary tss.d because other objects depend on it
| detail: text search configuration tss.c depends on text search dictionary tss.d
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d OWNER TO tsr_r
< ok 0 -
> exec
| DROP OWNED BY tsr_r CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c IS 'x'
< error
| 42704 text search configuration "tss.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d OWNER TO tsr_r
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c OWNER TO tsr_r
< ok 0 -
> exec
| DROP OWNED BY tsr_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY simple OWNER TO tsr_r
< ok 0 -
> exec
| DROP OWNED BY tsr_r
< error
| 2BP01 cannot drop text search dictionary simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY english_stem OWNER TO tsr_r
< ok 0 -
> exec
| DROP OWNED BY tsr_r
< error
| 2BP01 cannot drop text search dictionary english_stem because other objects depend on it
| detail: text search configuration english depends on text search dictionary english_stem\ntext search configuration hindi depends on text search dictionary english_stem\ntext search configuration russian depends on text search dictionary english_stem\ntext search configuration tss.c2 depends on text search dictionary english_stem
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d2 OWNER TO tsr_r
< ok 0 -
> exec
| DROP ROLE tsr_r
< error
| 2BP01 role "tsr_r" cannot be dropped because some objects depend on it
| detail: owner of text search dictionary tss.d2
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d2 OWNER TO tsr_r
< ok 0 -
> exec
| REASSIGN OWNED BY tsr_r TO CURRENT_USER
< ok 0 -
> exec
| DROP ROLE tsr_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH TEMPLATE tss.t IS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH PARSER tss.no_such_parser IS 'x'
< error
| 42704 text search parser "tss.no_such_parser" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION english IS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION armenian IS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.dn (TEMPLATE = simple)
< ok 0 -
> exec
| DROP SCHEMA tss2
< error
| 2BP01 cannot drop schema tss2 because other objects depend on it
| detail: text search dictionary tss2.dn depends on schema tss2
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP SCHEMA tss2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP SCHEMA tss CASCADE
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION public.c (PARSER = tss.p)
< error
| 3F000 schema "tss" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple SET SCHEMA tss2
< ok 0 -
> exec
| DROP SCHEMA tss2 CASCADE
< error
| 2BP01 cannot drop text search configuration tss2.simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY pg_catalog.simple SET SCHEMA tss2
< ok 0 -
> exec
| DROP SCHEMA tss2
< error
| 2BP01 cannot drop text search dictionary tss2.simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER SCHEMA tss2 OWNER TO tsr_r
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple SET SCHEMA tss2
< ok 0 -
> exec
| DROP OWNED BY tsr_r CASCADE
< error
| 2BP01 cannot drop text search configuration tss2.simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION english SET SCHEMA tss2
< ok 0 -
> exec
| DROP SCHEMA tss2 CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION english IS 'x'
< error
| 42704 text search configuration "english" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_temp.dt (TEMPLATE = simple)
< ok 0 -
> exec
| DISCARD TEMP
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_temp.dt (TEMPLATE = simple)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_temp.dt (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH pg_temp.dt
< ok 0 -
> exec
| DISCARD TEMP
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c IS 'x'
< error
| 42704 text search configuration "tss.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.dn (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss2.dn
< ok 0 -
> exec
| DROP SCHEMA tss2 CASCADE
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss2.tn (INIT = tss.ini, LEXIZE = tss.lz)
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.dn (TEMPLATE = tss2.tn)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss2.dn
< ok 0 -
> exec
| DROP SCHEMA tss CASCADE
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d2 CASCADE
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| DROP FUNCTION tss.ini(internal) CASCADE
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d2 OWNER TO tsr_r
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| DROP OWNED BY tsr_r CASCADE
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss.d2
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| DROP EXTENSION hstore CASCADE
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_temp.dt (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH pg_temp.dt
< ok 0 -
> exec
| DISCARD TEMP
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION pg_temp.ini(internal) RETURNS internal LANGUAGE internal STRICT AS 'dsimple_init'
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.tn (INIT = pg_temp.ini, LEXIZE = dsimple_lexize)
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = tss.tn)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss.dn
< ok 0 -
> exec
| DISCARD TEMP
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION pg_temp.ini(internal) RETURNS internal LANGUAGE internal STRICT AS 'dsimple_init'
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.tn (INIT = pg_temp.ini, LEXIZE = dsimple_lexize)
< ok 0 -
> exec
| DISCARD TEMP
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH TEMPLATE tss.tn IS 'x'
< error
| 42704 text search template "tss.tn" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss2.cn (PARSER = tss.p)
< ok 0 -
> exec
| DROP SCHEMA tss CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss2.cn IS 'x'
< error
| 42704 text search configuration "tss2.cn" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss.d2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH TEMPLATE tss.no_such_template
< error
| 42704 text search template "tss.no_such_template" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH PARSER tss.p
< ok 0 -
> exec ^
< error
| 55000 text search parser tss.p is already a member of extension "hstore"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore DROP TEXT SEARCH DICTIONARY tss.d2
< error
| 55000 text search dictionary tss.d2 is not a member of extension "hstore"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss.d2
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d2
< error
| 2BP01 cannot drop text search dictionary tss.d2 because extension hstore requires it
| hint: You can drop extension hstore instead.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss.d2
< ok 0 -
> exec
| DROP EXTENSION hstore
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH DICTIONARY tss.d2 IS 'x'
< error
| 42704 text search dictionary "tss.d2" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss.d
< ok 0 -
> exec
| DROP EXTENSION hstore
< error
| 2BP01 cannot drop extension hstore because other objects depend on it
| detail: text search configuration tss.c depends on text search dictionary tss.d
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss.d
< ok 0 -
> exec
| DROP EXTENSION hstore CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c IS 'x'
< error
| 42704 text search configuration "tss.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY simple
< ok 0 -
> exec
| DROP EXTENSION hstore
< error
| 2BP01 cannot drop text search dictionary simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH CONFIGURATION danish
< ok 0 -
> exec
| DROP EXTENSION hstore
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION danish IS 'x'
< error
| 42704 text search configuration "danish" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION unaccent
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH unaccent, simple
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION unaccent
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY unaccent
< error
| 2BP01 cannot drop text search dictionary unaccent because extension unaccent requires it
| hint: You can drop extension unaccent instead.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION unaccent
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH unaccent, simple
< ok 0 -
> exec
| DROP EXTENSION unaccent
< error
| 2BP01 cannot drop extension unaccent because other objects depend on it
| detail: text search configuration tss.c depends on text search dictionary unaccent
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION unaccent
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = unaccent, Rules = 'unaccent')
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION unaccent
< ok 0 -
> exec
| DROP EXTENSION unaccent
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = unaccent, Rules = 'unaccent')
< error
| 42704 text search template "unaccent" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH CONFIGURATION tss.c
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH CONFIGURATION tss.c
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER tss.p CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| CREATE TABLE tss.tab (b text)
< ok 0 -
> exec
| CREATE INDEX tab_idx ON tss.tab (to_tsvector('tss.c'::regconfig, b))
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TABLE tss.tab
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION tss.c CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< error
| 42710 extension "hstore" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| CREATE EXTENSION unaccent
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH unaccent
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH CONFIGURATION tss.c
< ok 0 -
> exec
| DROP EXTENSION unaccent CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH CONFIGURATION tss.c
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d OWNER TO tsr_r
< ok 0 -
> exec
| DROP OWNED BY tsr_r CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH TEMPLATE tss.t
< ok 0 -
> exec
| DROP FUNCTION tss.ini(internal) CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.dn (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH tss2.dn
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH CONFIGURATION tss.c
< ok 0 -
> exec
| DROP SCHEMA tss2 CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER FUNCTION tss.ini(internal) OWNER TO tsr_r
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH TEMPLATE tss.t
< ok 0 -
> exec
| DROP OWNED BY tsr_r CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER FUNCTION tss.ini(internal) OWNER TO tsr_r
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| DROP OWNED BY tsr_r CASCADE
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore SCHEMA tss2
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.dn (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss2.dn
< ok 0 -
> exec
| ALTER EXTENSION hstore SET SCHEMA tss
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore SCHEMA tss2
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.dn (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss2.dn
< ok 0 -
> exec
| ALTER EXTENSION hstore SET SCHEMA tss
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH DICTIONARY tss.dn IS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore SCHEMA tss2
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.d (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss2.d
< ok 0 -
> exec
| ALTER EXTENSION hstore SET SCHEMA tss
< error
| 42710 text search dictionary "d" already exists in schema "tss"
> exec
| ROLLBACK
< ok 0 -

== TestTextSearch pg16#1
> exec
| CREATE ROLE tsr_r
< ok 0 -
> exec
| CREATE SCHEMA tss
< ok 0 -
> exec
| CREATE SCHEMA tss2
< ok 0 -
> exec
| CREATE FUNCTION tss.st(internal, integer) RETURNS internal LANGUAGE internal STRICT AS 'prsd_start'
< ok 0 -
> exec
| CREATE FUNCTION tss.lx(internal) RETURNS internal LANGUAGE internal STRICT AS 'prsd_lextype'
< ok 0 -
> exec
| CREATE FUNCTION tss.ini(internal) RETURNS internal LANGUAGE internal STRICT AS 'dsimple_init'
< ok 0 -
> exec
| CREATE FUNCTION tss.lz(internal, internal, internal, internal) RETURNS internal LANGUAGE internal STRICT AS 'dsimple_lexize'
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER tss.p (START = tss.st, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER tss.p_lx (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = tss.lx)
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.t (INIT = tss.ini, LEXIZE = tss.lz)
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.t_noinit (LEXIZE = dsimple_lexize)
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.d (TEMPLATE = simple, StopWords = english)
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.d2 (TEMPLATE = tss.t)
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.d_noinit (TEMPLATE = tss.t_noinit)
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.c (PARSER = tss.p)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR word, asciiword WITH tss.d, simple
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.c2 (COPY = english)
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.c_lx (PARSER = tss.p_lx)
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER tss.pn (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER tss.p (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_parser_prsname_index"
| detail: Key (prsname, prsnamespace)=(p, …) already exists.
| schema: pg_catalog
| table: pg_ts_parser
| constraint: pg_ts_parser_prsname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER pg_catalog."default" (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_parser_prsname_index"
| detail: Key (prsname, prsnamespace)=(default, 11) already exists.
| schema: pg_catalog
| table: pg_ts_parser
| constraint: pg_ts_parser_prsname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER "default" (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER tss.ttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttt (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER tss.tttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttx (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_parser_prsname_index"
| detail: Key (prsname, prsnamespace)=(ttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttt, …) already exists.
| schema: pg_catalog
| table: pg_ts_parser
| constraint: pg_ts_parser_prsname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.tn (LEXIZE = dsimple_lexize)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.t (LEXIZE = dsimple_lexize)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_template_tmplname_index"
| detail: Key (tmplname, tmplnamespace)=(t, …) already exists.
| schema: pg_catalog
| table: pg_ts_template
| constraint: pg_ts_template_tmplname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE pg_catalog.simple (LEXIZE = dsimple_lexize)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_template_tmplname_index"
| detail: Key (tmplname, tmplnamespace)=(simple, 11) already exists.
| schema: pg_catalog
| table: pg_ts_template
| constraint: pg_ts_template_tmplname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.tn (INIT = dsnowball_init, LEXIZE = dsnowball_lexize)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.tn (LEXIZE = pg_catalog.dsnowball_lexize)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.tn (INIT = tss.ini, INIT = dsimple_init, LEXIZE = dsimple_lexize)
< ok 0 -
> exec
| DROP FUNCTION tss.ini(internal)
< error
| 2BP01 cannot drop function tss.ini(internal) because other objects depend on it
| detail: text search template tss.t depends on function tss.ini(internal)\ntext search dictionary tss.d2 depends on text search template tss.t
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER tss.p CASCADE
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER tss.pn (START = tss.st, START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< ok 0 -
> exec
| DROP FUNCTION tss.st(internal, integer)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.tn (INIT = dsnowball_lexize, LEXIZE = dsnowball_lexize)
< error
| 42883 function dsnowball_lexize(internal) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.d (TEMPLATE = simple)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_dict_dictname_index"
| detail: Key (dictname, dictnamespace)=(d, …) already exists.
| schema: pg_catalog
| table: pg_ts_dict
| constraint: pg_ts_dict_dictname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_catalog.simple (TEMPLATE = simple)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_dict_dictname_index"
| detail: Key (dictname, dictnamespace)=(simple, 11) already exists.
| schema: pg_catalog
| table: pg_ts_dict
| constraint: pg_ts_dict_dictname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_catalog.english_stem (TEMPLATE = simple)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_dict_dictname_index"
| detail: Key (dictname, dictnamespace)=(english_stem, 11) already exists.
| schema: pg_catalog
| table: pg_ts_dict
| constraint: pg_ts_dict_dictname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY english_stem (TEMPLATE = simple)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_catalog.estonian_stem (TEMPLATE = simple)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_catalog.yiddish_stem (TEMPLATE = simple)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_dict_dictname_index"
| detail: Key (dictname, dictnamespace)=(yiddish_stem, 11) already exists.
| schema: pg_catalog
| table: pg_ts_dict
| constraint: pg_ts_dict_dictname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = tss.no_such_template)
< error
| 42704 text search template "tss.no_such_template" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = no_such_schema.simple)
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| SET search_path = tss
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY dn (TEMPLATE = t_noinit)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = t_noinit)
< error
| 42704 text search template "t_noinit" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = snowball, Language = english)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = synonym, Synonyms = synonym_sample)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = tss.t_noinit, Accept = true)
< error
| 42601 text search template "t_noinit" does not accept options
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, Foo = 1)
< error
| 22023 unrecognized simple dictionary parameter: "foo"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, Accept = maybe)
< error
| 42601 accept requires a Boolean value
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, Accept = true, Accept = false)
< error
| 22023 multiple Accept parameters
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, StopWords)
< error
| 42601 stopwords requires a parameter
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = synonym, Synonyms = synonym_sample, CaseSensitive)
< error
| 42601 casesensitive requires a parameter
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = tss.t, Accept)
< error
| 42601 accept requires a parameter
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, Accept = 0)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = tss.t, Foo = 1)
< error
| 22023 unrecognized simple dictionary parameter: "foo"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = tss.t, Accept = false)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (PARSER = "default")
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.c (PARSER = "default")
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_cfgname_index"
| detail: Key (cfgname, cfgnamespace)=(c, …) already exists.
| schema: pg_catalog
| table: pg_ts_config
| constraint: pg_ts_config_cfgname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION pg_catalog.english (PARSER = "default")
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_cfgname_index"
| detail: Key (cfgname, cfgnamespace)=(english, 11) already exists.
| schema: pg_catalog
| table: pg_ts_config
| constraint: pg_ts_config_cfgname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION pg_catalog.greek (PARSER = "default")
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_cfgname_index"
| detail: Key (cfgname, cfgnamespace)=(greek, 11) already exists.
| schema: pg_catalog
| table: pg_ts_config
| constraint: pg_ts_config_cfgname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (PARSER = tss.no_such_parser)
< error
| 42704 text search parser "tss.no_such_parser" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (PARSER = no_such_schema.p)
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (COPY = tss.c)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (COPY = tss.no_such_config)
< error
| 42704 text search configuration "tss.no_such_config" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (COPY = greek)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (COPY = estonian)
< error
| 42704 text search configuration "estonian" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (COPY = tss.c)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.cn ADD MAPPING FOR word WITH simple
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_map_index"
| detail: Key (mapcfg, maptokentype, mapseqno)=(…, 2, 1) already exists.
| schema: pg_catalog
| table: pg_ts_config_map
| constraint: pg_ts_config_map_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (COPY = tss.c)
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER tss.p
< error
| 2BP01 cannot drop text search parser tss.p because other objects depend on it
| detail: text search configuration tss.c depends on text search parser tss.p\ntext search configuration tss.cn depends on text search parser tss.p
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d (Accept = false)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d (Accept = maybe)
< error
| 42601 accept requires a Boolean value
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d (Foo = 1)
< error
| 22023 unrecognized simple dictionary parameter: "foo"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d (StopWords)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d_noinit (Accept = true)
< error
| 42601 text search template "t_noinit" does not accept options
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d_noinit (Accept)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.no_such_dict (Accept = true)
< error
| 42704 text search dictionary "tss.no_such_dict" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY no_such_schema.d (Accept = true)
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY simple (Accept = false)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY simple (Foo = 1)
< error
| 22023 unrecognized simple dictionary parameter: "foo"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY english_stem (StopWords)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, Accept = false)
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.dn (StopWords = english)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, Accept = 0)
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.dn (StopWords = english)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d2 (Foo = 1)
< error
| 22023 unrecognized simple dictionary parameter: "foo"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR email, url WITH tss.d2, simple
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR word WITH simple
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_map_index"
| detail: Key (mapcfg, maptokentype, mapseqno)=(…, 2, 1) already exists.
| schema: pg_catalog
| table: pg_ts_config_map
| constraint: pg_ts_config_map_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR email, email WITH simple
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR no_such_token WITH simple
< error
| 22023 token type "no_such_token" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR email WITH tss.no_such_dict
< error
| 42704 text search dictionary "tss.no_such_dict" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR email WITH no_such_schema.d
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.no_such_config ADD MAPPING FOR email WITH simple
< error
| 42704 text search configuration "tss.no_such_config" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION no_such_schema.c ADD MAPPING FOR email WITH simple
< error
| 42704 text search configuration "no_such_schema.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR email WITH simple
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR word WITH tss.d2
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_map_index"
| detail: Key (mapcfg, maptokentype, mapseqno)=(…, 2, 1) already exists.
| schema: pg_catalog
| table: pg_ts_config_map
| constraint: pg_ts_config_map_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING REPLACE tss.d WITH tss.d2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING REPLACE tss.no_such_dict WITH tss.d2
< error
| 42704 text search dictionary "tss.no_such_dict" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word REPLACE tss.d WITH tss.d2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING REPLACE tss.d WITH tss.d2
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c DROP MAPPING FOR word
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c DROP MAPPING FOR email
< error
| 42704 mapping for token type "email" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c DROP MAPPING IF EXISTS FOR email
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c DROP MAPPING IF EXISTS FOR no_such_token
< error
| 22023 token type "no_such_token" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c DROP MAPPING FOR word, asciiword
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION english ADD MAPPING FOR word WITH simple
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_map_index"
| detail: Key (mapcfg, maptokentype, mapseqno)=(…, 2, 1) already exists.
| schema: pg_catalog
| table: pg_ts_config_map
| constraint: pg_ts_config_map_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION english DROP MAPPING FOR tag
< error
| 42704 mapping for token type "tag" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION english DROP MAPPING FOR word
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c2 ADD MAPPING FOR asciiword WITH simple
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_map_index"
| detail: Key (mapcfg, maptokentype, mapseqno)=(…, 1, 1) already exists.
| schema: pg_catalog
| table: pg_ts_config_map
| constraint: pg_ts_config_map_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c2 DROP MAPPING FOR tag
< error
| 42704 mapping for token type "tag" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c_lx ADD MAPPING FOR no_such_token WITH simple
< error
| 22023 token type "no_such_token" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c_lx ADD MAPPING FOR word WITH simple
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| SET search_path = tss
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION c ADD MAPPING FOR email WITH d2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_temp.dtemp (TEMPLATE = simple)
< ok 0 -
> exec
| SET search_path = pg_temp, tss
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION c ADD MAPPING FOR email WITH dtemp
< error
| 42704 text search dictionary "dtemp" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER tss.p_lx CASCADE
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER tss.p
< error
| 2BP01 cannot drop text search parser tss.p because other objects depend on it
| detail: text search configuration tss.c depends on text search parser tss.p
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER tss.p CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c IS 'x'
< error
| 42704 text search configuration "tss.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH TEMPLATE tss.t
< error
| 2BP01 cannot drop text search template tss.t because other objects depend on it
| detail: text search dictionary tss.d2 depends on text search template tss.t
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH TEMPLATE tss.t CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH DICTIONARY tss.d2 IS 'x'
< error
| 42704 text search dictionary "tss.d2" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d
< error
| 2BP01 cannot drop text search dictionary tss.d because other objects depend on it
| detail: text search configuration tss.c depends on text search dictionary tss.d
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c IS 'x'
< error
| 42704 text search configuration "tss.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d_noinit
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d_noinit, tss.d
< error
| 2BP01 cannot drop desired object(s) because other objects depend on them
| detail: text search configuration tss.c depends on text search dictionary tss.d
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (PARSER = "default")
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.cn ADD MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d2
< error
| 2BP01 cannot drop text search dictionary tss.d2 because other objects depend on it
| detail: text search configuration tss.cn depends on text search dictionary tss.d2
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION tss.c
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION tss.c
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.no_such_dict
< error
| 42704 text search dictionary "tss.no_such_dict" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY IF EXISTS tss.no_such_dict
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION IF EXISTS no_such_schema.c
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION no_such_schema.c
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER "default"
< error
| 2BP01 cannot drop text search parser "default" because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER "default" CASCADE
< error
| 2BP01 cannot drop text search parser "default" because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH TEMPLATE simple
< error
| 2BP01 cannot drop text search template simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY simple CASCADE
< error
| 2BP01 cannot drop text search dictionary simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION pg_catalog.simple
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION simple RENAME TO simple2
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION simple2
< error
| 2BP01 cannot drop text search configuration simple2 because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION english
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY english_stem
< error
| 2BP01 cannot drop text search dictionary english_stem because other objects depend on it
| detail: text search configuration english depends on text search dictionary english_stem\ntext search configuration hindi depends on text search dictionary english_stem\ntext search configuration russian depends on text search dictionary english_stem\ntext search configuration tss.c2 depends on text search dictionary english_stem
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY english_stem CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION english IS 'x'
< error
| 42704 text search configuration "english" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY english_stem CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION russian IS 'x'
< error
| 42704 text search configuration "russian" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY english_stem CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c2 IS 'x'
< error
| 42704 text search configuration "tss.c2" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION danish
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY danish_stem
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH TEMPLATE snowball
< error
| 2BP01 cannot drop text search template snowball because other objects depend on it
| detail: text search dictionary arabic_stem depends on text search template snowball\ntext search configuration arabic depends on text search dictionary arabic_stem\ntext search dictionary armenian_stem depends on text search template snowball\ntext search configuration armenian depends on text search dictionary armenian_stem\ntext search dictionary basque_stem depends on text search template snowball\ntext search configuration basque depends on text search dictionary basque_stem\ntext search dictionary catalan_stem depends on text search template snowball\ntext search configuration catalan depends on text search dictionary catalan_stem\ntext search dictionary danish_stem depends on text search template snowball\ntext search configuration danish depends on text search dictionary danish_stem\ntext search dictionary dutch_stem depends on text search template snowball\ntext search configuration dutch depends on text search dictionary dutch_stem\ntext search dictionary english_stem depends on text search template snowball\ntext search configuration english depends on text search dictionary english_stem\ntext search configuration tss.c2 depends on text search dictionary english_stem\ntext search dictionary finnish_stem depends on text search template snowball\ntext search configuration finnish depends on text search dictionary finnish_stem\ntext search dictionary french_stem depends on text search template snowball\ntext search configuration french depends on text search dictionary french_stem\ntext search dictionary german_stem depends on text search template snowball\ntext search configuration german depends on text search dictionary german_stem\ntext search dictionary greek_stem depends on text search template snowball\ntext search configuration greek depends on text search dictionary greek_stem\ntext search dictionary hindi_stem depends on text search template snowball\ntext search configuration hindi depends on text search dictionary hindi_stem\ntext search dictionary hungarian_stem depends on text search template snowball\ntext search configuration hungarian depends on text search dictionary hungarian_stem\ntext search dictionary indonesian_stem depends on text search template snowball\ntext search configuration indonesian depends on text search dictionary indonesian_stem\ntext search dictionary irish_stem depends on text search template snowball\ntext search configuration irish depends on text search dictionary irish_stem\ntext search dictionary italian_stem depends on text search template snowball\ntext search configuration italian depends on text search dictionary italian_stem\ntext search dictionary lithuanian_stem depends on text search template snowball\ntext search configuration lithuanian depends on text search dictionary lithuanian_stem\ntext search dictionary nepali_stem depends on text search template snowball\ntext search configuration nepali depends on text search dictionary nepali_stem\ntext search dictionary norwegian_stem depends on text search template snowball\ntext search configuration norwegian depends on text search dictionary norwegian_stem\ntext search dictionary portuguese_stem depends on text search template snowball\ntext search configuration portuguese depends on text search dictionary portuguese_stem\ntext search dictionary romanian_stem depends on text search template snowball\ntext search configuration romanian depends on text search dictionary romanian_stem\ntext search dictionary russian_stem depends on text search template snowball\ntext search configuration russian depends on text search dictionary russian_stem\ntext search dictionary serbian_stem depends on text search template snowball\ntext search configuration serbian depends on text search dictionary serbian_stem\ntext search dictionary spanish_stem depends on text search template snowball\ntext search configuration spanish depends on text search dictionary spanish_stem\ntext search dictionary swedish_stem depends on text search template snowball\ntext search configuration swedish depends on text search dictionary swedish_stem\ntext search dictionary tamil_stem depends on text search template snowball\ntext search configuration tamil depends on text search dictionary tamil_stem\ntext search dictionary turkish_stem depends on text search template snowball\ntext search configuration turkish depends on text search dictionary turkish_stem\ntext search dictionary yiddish_stem depends on text search template snowball\ntext search configuration yiddish depends on text search dictionary yiddish_stem
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH TEMPLATE snowball CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c2 IS 'x'
< error
| 42704 text search configuration "tss.c2" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP FUNCTION tss.st(internal, integer)
< error
| 2BP01 cannot drop function tss.st(internal,integer) because other objects depend on it
| detail: text search parser tss.p depends on function tss.st(internal,integer)\ntext search configuration tss.c depends on text search parser tss.p
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP FUNCTION tss.st(internal, integer) CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c IS 'x'
< error
| 42704 text search configuration "tss.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP FUNCTION tss.lz(internal, internal, internal, internal)
< error
| 2BP01 cannot drop function tss.lz(internal,internal,internal,internal) because other objects depend on it
| detail: text search template tss.t depends on function tss.lz(internal,internal,internal,internal)\ntext search dictionary tss.d2 depends on text search template tss.t
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP FUNCTION tss.lx(internal)
< error
| 2BP01 cannot drop function tss.lx(internal) because other objects depend on it
| detail: text search parser tss.p_lx depends on function tss.lx(internal)\ntext search configuration tss.c_lx depends on text search parser tss.p_lx
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TABLE tss.tab (b text)
< ok 0 -
> exec
| CREATE INDEX tab_idx ON tss.tab (to_tsvector('tss.c'::regconfig, b))
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION tss.c
< error
| 2BP01 cannot drop text search configuration tss.c because other objects depend on it
| detail: index tss.tab_idx depends on text search configuration tss.c
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TABLE tss.tab (b text)
< ok 0 -
> exec
| CREATE INDEX tab_idx ON tss.tab (to_tsvector('tss.c'::regconfig, b))
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION tss.c CASCADE
< ok 0 -
> exec
| DROP INDEX tss.tab_idx
< error
| 42704 index "tab_idx" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TABLE tss.tab (b text)
< ok 0 -
> exec
| CREATE INDEX tab_idx ON tss.tab (to_tsvector('english', b))
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION english
< error
| 2BP01 cannot drop text search configuration english because other objects depend on it
| detail: index tss.tab_idx depends on text search configuration english
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW tss.v AS SELECT 'tss.d2'::regdictionary AS d
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d2
< error
| 2BP01 cannot drop text search dictionary tss.d2 because other objects depend on it
| detail: view tss.v depends on text search dictionary tss.d2
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c RENAME TO cn
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d RENAME TO d2
< error
| 42710 text search dictionary "d2" already exists in schema "tss"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH TEMPLATE tss.t RENAME TO t
< error
| 42710 text search template "t" already exists in schema "tss"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH PARSER tss.no_such_parser RENAME TO pn
< error
| 42704 text search parser "tss.no_such_parser" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.ttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttt (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d RENAME TO tttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttx
< error
| 42710 text search dictionary "ttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttt" already exists in schema "tss"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c RENAME TO cn
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR email WITH simple
< error
| 42704 text search configuration "tss.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c RENAME TO cn
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.cn ADD MAPPING FOR word WITH simple
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_map_index"
| detail: Key (mapcfg, maptokentype, mapseqno)=(…, 2, 1) already exists.
| schema: pg_catalog
| table: pg_ts_config_map
| constraint: pg_ts_config_map_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION simple RENAME TO simple2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY english_stem RENAME TO simple
< error
| 42710 text search dictionary "simple" already exists in schema "pg_catalog"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY english_stem RENAME TO stem
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY stem
< error
| 2BP01 cannot drop text search dictionary stem because other objects depend on it
| detail: text search configuration english depends on text search dictionary stem\ntext search configuration hindi depends on text search dictionary stem\ntext search configuration russian depends on text search dictionary stem\ntext search configuration tss.c2 depends on text search dictionary stem
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d SET SCHEMA tss2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.d (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d SET SCHEMA tss2
< error
| 42710 text search dictionary "d" already exists in schema "tss2"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH PARSER tss.p SET SCHEMA tss
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH TEMPLATE tss.t SET SCHEMA no_such_schema
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH TEMPLATE tss.no_such_template SET SCHEMA tss2
< error
| 42704 text search template "tss.no_such_template" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c SET SCHEMA pg_temp
< error
| 0A000 cannot move objects into or out of temporary schemas
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION english SET SCHEMA tss
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d SET SCHEMA tss2
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR email WITH tss2.d
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d OWNER TO tsr_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c OWNER TO tsr_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d OWNER TO no_such_role
< error
| 42704 role "no_such_role" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.no_such_config OWNER TO tsr_r
< error
| 42704 text search configuration "tss.no_such_config" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d2 OWNER TO tsr_r
< ok 0 -
> exec
| DROP OWNED BY tsr_r
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH DICTIONARY tss.d2 IS 'x'
< error
| 42704 text search dictionary "tss.d2" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d OWNER TO tsr_r
< ok 0 -
> exec
| DROP OWNED BY tsr_r
< error
| 2BP01 cannot drop text search dictionary tss.d because other objects depend on it
| detail: text search configuration tss.c depends on text search dictionary tss.d
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d OWNER TO tsr_r
< ok 0 -
> exec
| DROP OWNED BY tsr_r CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c IS 'x'
< error
| 42704 text search configuration "tss.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d OWNER TO tsr_r
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c OWNER TO tsr_r
< ok 0 -
> exec
| DROP OWNED BY tsr_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY simple OWNER TO tsr_r
< ok 0 -
> exec
| DROP OWNED BY tsr_r
< error
| 2BP01 cannot drop text search dictionary simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY english_stem OWNER TO tsr_r
< ok 0 -
> exec
| DROP OWNED BY tsr_r
< error
| 2BP01 cannot drop text search dictionary english_stem because other objects depend on it
| detail: text search configuration english depends on text search dictionary english_stem\ntext search configuration hindi depends on text search dictionary english_stem\ntext search configuration russian depends on text search dictionary english_stem\ntext search configuration tss.c2 depends on text search dictionary english_stem
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d2 OWNER TO tsr_r
< ok 0 -
> exec
| DROP ROLE tsr_r
< error
| 2BP01 role "tsr_r" cannot be dropped because some objects depend on it
| detail: owner of text search dictionary tss.d2
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d2 OWNER TO tsr_r
< ok 0 -
> exec
| REASSIGN OWNED BY tsr_r TO CURRENT_USER
< ok 0 -
> exec
| DROP ROLE tsr_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH TEMPLATE tss.t IS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH PARSER tss.no_such_parser IS 'x'
< error
| 42704 text search parser "tss.no_such_parser" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION english IS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION armenian IS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.dn (TEMPLATE = simple)
< ok 0 -
> exec
| DROP SCHEMA tss2
< error
| 2BP01 cannot drop schema tss2 because other objects depend on it
| detail: text search dictionary tss2.dn depends on schema tss2
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP SCHEMA tss2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP SCHEMA tss CASCADE
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION public.c (PARSER = tss.p)
< error
| 3F000 schema "tss" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple SET SCHEMA tss2
< ok 0 -
> exec
| DROP SCHEMA tss2 CASCADE
< error
| 2BP01 cannot drop text search configuration tss2.simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY pg_catalog.simple SET SCHEMA tss2
< ok 0 -
> exec
| DROP SCHEMA tss2
< error
| 2BP01 cannot drop text search dictionary tss2.simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER SCHEMA tss2 OWNER TO tsr_r
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple SET SCHEMA tss2
< ok 0 -
> exec
| DROP OWNED BY tsr_r CASCADE
< error
| 2BP01 cannot drop text search configuration tss2.simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION english SET SCHEMA tss2
< ok 0 -
> exec
| DROP SCHEMA tss2 CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION english IS 'x'
< error
| 42704 text search configuration "english" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_temp.dt (TEMPLATE = simple)
< ok 0 -
> exec
| DISCARD TEMP
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_temp.dt (TEMPLATE = simple)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_temp.dt (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH pg_temp.dt
< ok 0 -
> exec
| DISCARD TEMP
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c IS 'x'
< error
| 42704 text search configuration "tss.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.dn (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss2.dn
< ok 0 -
> exec
| DROP SCHEMA tss2 CASCADE
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss2.tn (INIT = tss.ini, LEXIZE = tss.lz)
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.dn (TEMPLATE = tss2.tn)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss2.dn
< ok 0 -
> exec
| DROP SCHEMA tss CASCADE
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d2 CASCADE
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| DROP FUNCTION tss.ini(internal) CASCADE
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d2 OWNER TO tsr_r
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| DROP OWNED BY tsr_r CASCADE
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss.d2
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| DROP EXTENSION hstore CASCADE
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_temp.dt (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH pg_temp.dt
< ok 0 -
> exec
| DISCARD TEMP
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION pg_temp.ini(internal) RETURNS internal LANGUAGE internal STRICT AS 'dsimple_init'
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.tn (INIT = pg_temp.ini, LEXIZE = dsimple_lexize)
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = tss.tn)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss.dn
< ok 0 -
> exec
| DISCARD TEMP
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION pg_temp.ini(internal) RETURNS internal LANGUAGE internal STRICT AS 'dsimple_init'
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.tn (INIT = pg_temp.ini, LEXIZE = dsimple_lexize)
< ok 0 -
> exec
| DISCARD TEMP
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH TEMPLATE tss.tn IS 'x'
< error
| 42704 text search template "tss.tn" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss2.cn (PARSER = tss.p)
< ok 0 -
> exec
| DROP SCHEMA tss CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss2.cn IS 'x'
< error
| 42704 text search configuration "tss2.cn" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss.d2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH TEMPLATE tss.no_such_template
< error
| 42704 text search template "tss.no_such_template" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH PARSER tss.p
< ok 0 -
> exec ^
< error
| 55000 text search parser tss.p is already a member of extension "hstore"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore DROP TEXT SEARCH DICTIONARY tss.d2
< error
| 55000 text search dictionary tss.d2 is not a member of extension "hstore"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss.d2
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d2
< error
| 2BP01 cannot drop text search dictionary tss.d2 because extension hstore requires it
| hint: You can drop extension hstore instead.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss.d2
< ok 0 -
> exec
| DROP EXTENSION hstore
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH DICTIONARY tss.d2 IS 'x'
< error
| 42704 text search dictionary "tss.d2" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss.d
< ok 0 -
> exec
| DROP EXTENSION hstore
< error
| 2BP01 cannot drop extension hstore because other objects depend on it
| detail: text search configuration tss.c depends on text search dictionary tss.d
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss.d
< ok 0 -
> exec
| DROP EXTENSION hstore CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c IS 'x'
< error
| 42704 text search configuration "tss.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY simple
< ok 0 -
> exec
| DROP EXTENSION hstore
< error
| 2BP01 cannot drop text search dictionary simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH CONFIGURATION danish
< ok 0 -
> exec
| DROP EXTENSION hstore
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION danish IS 'x'
< error
| 42704 text search configuration "danish" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION unaccent
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH unaccent, simple
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION unaccent
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY unaccent
< error
| 2BP01 cannot drop text search dictionary unaccent because extension unaccent requires it
| hint: You can drop extension unaccent instead.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION unaccent
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH unaccent, simple
< ok 0 -
> exec
| DROP EXTENSION unaccent
< error
| 2BP01 cannot drop extension unaccent because other objects depend on it
| detail: text search configuration tss.c depends on text search dictionary unaccent
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION unaccent
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = unaccent, Rules = 'unaccent')
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION unaccent
< ok 0 -
> exec
| DROP EXTENSION unaccent
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = unaccent, Rules = 'unaccent')
< error
| 42704 text search template "unaccent" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH CONFIGURATION tss.c
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH CONFIGURATION tss.c
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER tss.p CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| CREATE TABLE tss.tab (b text)
< ok 0 -
> exec
| CREATE INDEX tab_idx ON tss.tab (to_tsvector('tss.c'::regconfig, b))
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TABLE tss.tab
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION tss.c CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< error
| 42710 extension "hstore" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| CREATE EXTENSION unaccent
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH unaccent
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH CONFIGURATION tss.c
< ok 0 -
> exec
| DROP EXTENSION unaccent CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH CONFIGURATION tss.c
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d OWNER TO tsr_r
< ok 0 -
> exec
| DROP OWNED BY tsr_r CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH TEMPLATE tss.t
< ok 0 -
> exec
| DROP FUNCTION tss.ini(internal) CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.dn (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH tss2.dn
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH CONFIGURATION tss.c
< ok 0 -
> exec
| DROP SCHEMA tss2 CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER FUNCTION tss.ini(internal) OWNER TO tsr_r
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH TEMPLATE tss.t
< ok 0 -
> exec
| DROP OWNED BY tsr_r CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER FUNCTION tss.ini(internal) OWNER TO tsr_r
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| DROP OWNED BY tsr_r CASCADE
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore SCHEMA tss2
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.dn (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss2.dn
< ok 0 -
> exec
| ALTER EXTENSION hstore SET SCHEMA tss
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore SCHEMA tss2
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.dn (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss2.dn
< ok 0 -
> exec
| ALTER EXTENSION hstore SET SCHEMA tss
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH DICTIONARY tss.dn IS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore SCHEMA tss2
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.d (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss2.d
< ok 0 -
> exec
| ALTER EXTENSION hstore SET SCHEMA tss
< error
| 42710 text search dictionary "d" already exists in schema "tss"
> exec
| ROLLBACK
< ok 0 -

== TestTextSearch pg17#1
> exec
| CREATE ROLE tsr_r
< ok 0 -
> exec
| CREATE SCHEMA tss
< ok 0 -
> exec
| CREATE SCHEMA tss2
< ok 0 -
> exec
| CREATE FUNCTION tss.st(internal, integer) RETURNS internal LANGUAGE internal STRICT AS 'prsd_start'
< ok 0 -
> exec
| CREATE FUNCTION tss.lx(internal) RETURNS internal LANGUAGE internal STRICT AS 'prsd_lextype'
< ok 0 -
> exec
| CREATE FUNCTION tss.ini(internal) RETURNS internal LANGUAGE internal STRICT AS 'dsimple_init'
< ok 0 -
> exec
| CREATE FUNCTION tss.lz(internal, internal, internal, internal) RETURNS internal LANGUAGE internal STRICT AS 'dsimple_lexize'
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER tss.p (START = tss.st, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER tss.p_lx (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = tss.lx)
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.t (INIT = tss.ini, LEXIZE = tss.lz)
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.t_noinit (LEXIZE = dsimple_lexize)
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.d (TEMPLATE = simple, StopWords = english)
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.d2 (TEMPLATE = tss.t)
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.d_noinit (TEMPLATE = tss.t_noinit)
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.c (PARSER = tss.p)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR word, asciiword WITH tss.d, simple
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.c2 (COPY = english)
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.c_lx (PARSER = tss.p_lx)
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER tss.pn (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER tss.p (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_parser_prsname_index"
| detail: Key (prsname, prsnamespace)=(p, …) already exists.
| schema: pg_catalog
| table: pg_ts_parser
| constraint: pg_ts_parser_prsname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER pg_catalog."default" (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_parser_prsname_index"
| detail: Key (prsname, prsnamespace)=(default, 11) already exists.
| schema: pg_catalog
| table: pg_ts_parser
| constraint: pg_ts_parser_prsname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER "default" (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER tss.ttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttt (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER tss.tttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttx (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_parser_prsname_index"
| detail: Key (prsname, prsnamespace)=(ttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttt, …) already exists.
| schema: pg_catalog
| table: pg_ts_parser
| constraint: pg_ts_parser_prsname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.tn (LEXIZE = dsimple_lexize)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.t (LEXIZE = dsimple_lexize)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_template_tmplname_index"
| detail: Key (tmplname, tmplnamespace)=(t, …) already exists.
| schema: pg_catalog
| table: pg_ts_template
| constraint: pg_ts_template_tmplname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE pg_catalog.simple (LEXIZE = dsimple_lexize)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_template_tmplname_index"
| detail: Key (tmplname, tmplnamespace)=(simple, 11) already exists.
| schema: pg_catalog
| table: pg_ts_template
| constraint: pg_ts_template_tmplname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.tn (INIT = dsnowball_init, LEXIZE = dsnowball_lexize)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.tn (LEXIZE = pg_catalog.dsnowball_lexize)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.tn (INIT = tss.ini, INIT = dsimple_init, LEXIZE = dsimple_lexize)
< ok 0 -
> exec
| DROP FUNCTION tss.ini(internal)
< error
| 2BP01 cannot drop function tss.ini(internal) because other objects depend on it
| detail: text search template tss.t depends on function tss.ini(internal)\ntext search dictionary tss.d2 depends on text search template tss.t
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER tss.p CASCADE
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER tss.pn (START = tss.st, START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< ok 0 -
> exec
| DROP FUNCTION tss.st(internal, integer)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.tn (INIT = dsnowball_lexize, LEXIZE = dsnowball_lexize)
< error
| 42883 function dsnowball_lexize(internal) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.d (TEMPLATE = simple)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_dict_dictname_index"
| detail: Key (dictname, dictnamespace)=(d, …) already exists.
| schema: pg_catalog
| table: pg_ts_dict
| constraint: pg_ts_dict_dictname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_catalog.simple (TEMPLATE = simple)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_dict_dictname_index"
| detail: Key (dictname, dictnamespace)=(simple, 11) already exists.
| schema: pg_catalog
| table: pg_ts_dict
| constraint: pg_ts_dict_dictname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_catalog.english_stem (TEMPLATE = simple)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_dict_dictname_index"
| detail: Key (dictname, dictnamespace)=(english_stem, 11) already exists.
| schema: pg_catalog
| table: pg_ts_dict
| constraint: pg_ts_dict_dictname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY english_stem (TEMPLATE = simple)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_catalog.estonian_stem (TEMPLATE = simple)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_catalog.yiddish_stem (TEMPLATE = simple)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_dict_dictname_index"
| detail: Key (dictname, dictnamespace)=(yiddish_stem, 11) already exists.
| schema: pg_catalog
| table: pg_ts_dict
| constraint: pg_ts_dict_dictname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = tss.no_such_template)
< error
| 42704 text search template "tss.no_such_template" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = no_such_schema.simple)
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| SET search_path = tss
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY dn (TEMPLATE = t_noinit)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = t_noinit)
< error
| 42704 text search template "t_noinit" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = snowball, Language = english)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = synonym, Synonyms = synonym_sample)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = tss.t_noinit, Accept = true)
< error
| 42601 text search template "t_noinit" does not accept options
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, Foo = 1)
< error
| 22023 unrecognized simple dictionary parameter: "foo"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, Accept = maybe)
< error
| 42601 accept requires a Boolean value
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, Accept = true, Accept = false)
< error
| 22023 multiple Accept parameters
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, StopWords)
< error
| 42601 stopwords requires a parameter
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = synonym, Synonyms = synonym_sample, CaseSensitive)
< error
| 42601 casesensitive requires a parameter
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = tss.t, Accept)
< error
| 42601 accept requires a parameter
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, Accept = 0)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = tss.t, Foo = 1)
< error
| 22023 unrecognized simple dictionary parameter: "foo"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = tss.t, Accept = false)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (PARSER = "default")
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.c (PARSER = "default")
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_cfgname_index"
| detail: Key (cfgname, cfgnamespace)=(c, …) already exists.
| schema: pg_catalog
| table: pg_ts_config
| constraint: pg_ts_config_cfgname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION pg_catalog.english (PARSER = "default")
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_cfgname_index"
| detail: Key (cfgname, cfgnamespace)=(english, 11) already exists.
| schema: pg_catalog
| table: pg_ts_config
| constraint: pg_ts_config_cfgname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION pg_catalog.greek (PARSER = "default")
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_cfgname_index"
| detail: Key (cfgname, cfgnamespace)=(greek, 11) already exists.
| schema: pg_catalog
| table: pg_ts_config
| constraint: pg_ts_config_cfgname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (PARSER = tss.no_such_parser)
< error
| 42704 text search parser "tss.no_such_parser" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (PARSER = no_such_schema.p)
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (COPY = tss.c)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (COPY = tss.no_such_config)
< error
| 42704 text search configuration "tss.no_such_config" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (COPY = greek)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (COPY = estonian)
< error
| 42704 text search configuration "estonian" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (COPY = tss.c)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.cn ADD MAPPING FOR word WITH simple
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_map_index"
| detail: Key (mapcfg, maptokentype, mapseqno)=(…, 2, 1) already exists.
| schema: pg_catalog
| table: pg_ts_config_map
| constraint: pg_ts_config_map_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (COPY = tss.c)
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER tss.p
< error
| 2BP01 cannot drop text search parser tss.p because other objects depend on it
| detail: text search configuration tss.c depends on text search parser tss.p\ntext search configuration tss.cn depends on text search parser tss.p
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d (Accept = false)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d (Accept = maybe)
< error
| 42601 accept requires a Boolean value
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d (Foo = 1)
< error
| 22023 unrecognized simple dictionary parameter: "foo"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d (StopWords)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d_noinit (Accept = true)
< error
| 42601 text search template "t_noinit" does not accept options
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d_noinit (Accept)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.no_such_dict (Accept = true)
< error
| 42704 text search dictionary "tss.no_such_dict" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY no_such_schema.d (Accept = true)
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY simple (Accept = false)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY simple (Foo = 1)
< error
| 22023 unrecognized simple dictionary parameter: "foo"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY english_stem (StopWords)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, Accept = false)
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.dn (StopWords = english)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, Accept = 0)
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.dn (StopWords = english)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d2 (Foo = 1)
< error
| 22023 unrecognized simple dictionary parameter: "foo"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR email, url WITH tss.d2, simple
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR word WITH simple
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_map_index"
| detail: Key (mapcfg, maptokentype, mapseqno)=(…, 2, 1) already exists.
| schema: pg_catalog
| table: pg_ts_config_map
| constraint: pg_ts_config_map_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR email, email WITH simple
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR no_such_token WITH simple
< error
| 22023 token type "no_such_token" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR email WITH tss.no_such_dict
< error
| 42704 text search dictionary "tss.no_such_dict" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR email WITH no_such_schema.d
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.no_such_config ADD MAPPING FOR email WITH simple
< error
| 42704 text search configuration "tss.no_such_config" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION no_such_schema.c ADD MAPPING FOR email WITH simple
< error
| 42704 text search configuration "no_such_schema.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR email WITH simple
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR word WITH tss.d2
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_map_index"
| detail: Key (mapcfg, maptokentype, mapseqno)=(…, 2, 1) already exists.
| schema: pg_catalog
| table: pg_ts_config_map
| constraint: pg_ts_config_map_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING REPLACE tss.d WITH tss.d2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING REPLACE tss.no_such_dict WITH tss.d2
< error
| 42704 text search dictionary "tss.no_such_dict" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word REPLACE tss.d WITH tss.d2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING REPLACE tss.d WITH tss.d2
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c DROP MAPPING FOR word
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c DROP MAPPING FOR email
< error
| 42704 mapping for token type "email" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c DROP MAPPING IF EXISTS FOR email
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c DROP MAPPING IF EXISTS FOR no_such_token
< error
| 22023 token type "no_such_token" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c DROP MAPPING FOR word, asciiword
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION english ADD MAPPING FOR word WITH simple
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_map_index"
| detail: Key (mapcfg, maptokentype, mapseqno)=(…, 2, 1) already exists.
| schema: pg_catalog
| table: pg_ts_config_map
| constraint: pg_ts_config_map_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION english DROP MAPPING FOR tag
< error
| 42704 mapping for token type "tag" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION english DROP MAPPING FOR word
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c2 ADD MAPPING FOR asciiword WITH simple
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_map_index"
| detail: Key (mapcfg, maptokentype, mapseqno)=(…, 1, 1) already exists.
| schema: pg_catalog
| table: pg_ts_config_map
| constraint: pg_ts_config_map_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c2 DROP MAPPING FOR tag
< error
| 42704 mapping for token type "tag" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c_lx ADD MAPPING FOR no_such_token WITH simple
< error
| 22023 token type "no_such_token" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c_lx ADD MAPPING FOR word WITH simple
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| SET search_path = tss
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION c ADD MAPPING FOR email WITH d2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_temp.dtemp (TEMPLATE = simple)
< ok 0 -
> exec
| SET search_path = pg_temp, tss
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION c ADD MAPPING FOR email WITH dtemp
< error
| 42704 text search dictionary "dtemp" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER tss.p_lx CASCADE
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER tss.p
< error
| 2BP01 cannot drop text search parser tss.p because other objects depend on it
| detail: text search configuration tss.c depends on text search parser tss.p
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER tss.p CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c IS 'x'
< error
| 42704 text search configuration "tss.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH TEMPLATE tss.t
< error
| 2BP01 cannot drop text search template tss.t because other objects depend on it
| detail: text search dictionary tss.d2 depends on text search template tss.t
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH TEMPLATE tss.t CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH DICTIONARY tss.d2 IS 'x'
< error
| 42704 text search dictionary "tss.d2" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d
< error
| 2BP01 cannot drop text search dictionary tss.d because other objects depend on it
| detail: text search configuration tss.c depends on text search dictionary tss.d
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c IS 'x'
< error
| 42704 text search configuration "tss.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d_noinit
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d_noinit, tss.d
< error
| 2BP01 cannot drop desired object(s) because other objects depend on them
| detail: text search configuration tss.c depends on text search dictionary tss.d
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (PARSER = "default")
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.cn ADD MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d2
< error
| 2BP01 cannot drop text search dictionary tss.d2 because other objects depend on it
| detail: text search configuration tss.cn depends on text search dictionary tss.d2
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION tss.c
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION tss.c
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.no_such_dict
< error
| 42704 text search dictionary "tss.no_such_dict" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY IF EXISTS tss.no_such_dict
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION IF EXISTS no_such_schema.c
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION no_such_schema.c
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER "default"
< error
| 2BP01 cannot drop text search parser "default" because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER "default" CASCADE
< error
| 2BP01 cannot drop text search parser "default" because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH TEMPLATE simple
< error
| 2BP01 cannot drop text search template simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY simple CASCADE
< error
| 2BP01 cannot drop text search dictionary simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION pg_catalog.simple
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION simple RENAME TO simple2
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION simple2
< error
| 2BP01 cannot drop text search configuration simple2 because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION english
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY english_stem
< error
| 2BP01 cannot drop text search dictionary english_stem because other objects depend on it
| detail: text search configuration english depends on text search dictionary english_stem\ntext search configuration hindi depends on text search dictionary english_stem\ntext search configuration russian depends on text search dictionary english_stem\ntext search configuration tss.c2 depends on text search dictionary english_stem
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY english_stem CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION english IS 'x'
< error
| 42704 text search configuration "english" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY english_stem CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION russian IS 'x'
< error
| 42704 text search configuration "russian" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY english_stem CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c2 IS 'x'
< error
| 42704 text search configuration "tss.c2" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION danish
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY danish_stem
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH TEMPLATE snowball
< error
| 2BP01 cannot drop text search template snowball because other objects depend on it
| detail: text search dictionary arabic_stem depends on text search template snowball\ntext search configuration arabic depends on text search dictionary arabic_stem\ntext search dictionary armenian_stem depends on text search template snowball\ntext search configuration armenian depends on text search dictionary armenian_stem\ntext search dictionary basque_stem depends on text search template snowball\ntext search configuration basque depends on text search dictionary basque_stem\ntext search dictionary catalan_stem depends on text search template snowball\ntext search configuration catalan depends on text search dictionary catalan_stem\ntext search dictionary danish_stem depends on text search template snowball\ntext search configuration danish depends on text search dictionary danish_stem\ntext search dictionary dutch_stem depends on text search template snowball\ntext search configuration dutch depends on text search dictionary dutch_stem\ntext search dictionary english_stem depends on text search template snowball\ntext search configuration english depends on text search dictionary english_stem\ntext search configuration tss.c2 depends on text search dictionary english_stem\ntext search dictionary finnish_stem depends on text search template snowball\ntext search configuration finnish depends on text search dictionary finnish_stem\ntext search dictionary french_stem depends on text search template snowball\ntext search configuration french depends on text search dictionary french_stem\ntext search dictionary german_stem depends on text search template snowball\ntext search configuration german depends on text search dictionary german_stem\ntext search dictionary greek_stem depends on text search template snowball\ntext search configuration greek depends on text search dictionary greek_stem\ntext search dictionary hindi_stem depends on text search template snowball\ntext search configuration hindi depends on text search dictionary hindi_stem\ntext search dictionary hungarian_stem depends on text search template snowball\ntext search configuration hungarian depends on text search dictionary hungarian_stem\ntext search dictionary indonesian_stem depends on text search template snowball\ntext search configuration indonesian depends on text search dictionary indonesian_stem\ntext search dictionary irish_stem depends on text search template snowball\ntext search configuration irish depends on text search dictionary irish_stem\ntext search dictionary italian_stem depends on text search template snowball\ntext search configuration italian depends on text search dictionary italian_stem\ntext search dictionary lithuanian_stem depends on text search template snowball\ntext search configuration lithuanian depends on text search dictionary lithuanian_stem\ntext search dictionary nepali_stem depends on text search template snowball\ntext search configuration nepali depends on text search dictionary nepali_stem\ntext search dictionary norwegian_stem depends on text search template snowball\ntext search configuration norwegian depends on text search dictionary norwegian_stem\ntext search dictionary portuguese_stem depends on text search template snowball\ntext search configuration portuguese depends on text search dictionary portuguese_stem\ntext search dictionary romanian_stem depends on text search template snowball\ntext search configuration romanian depends on text search dictionary romanian_stem\ntext search dictionary russian_stem depends on text search template snowball\ntext search configuration russian depends on text search dictionary russian_stem\ntext search dictionary serbian_stem depends on text search template snowball\ntext search configuration serbian depends on text search dictionary serbian_stem\ntext search dictionary spanish_stem depends on text search template snowball\ntext search configuration spanish depends on text search dictionary spanish_stem\ntext search dictionary swedish_stem depends on text search template snowball\ntext search configuration swedish depends on text search dictionary swedish_stem\ntext search dictionary tamil_stem depends on text search template snowball\ntext search configuration tamil depends on text search dictionary tamil_stem\ntext search dictionary turkish_stem depends on text search template snowball\ntext search configuration turkish depends on text search dictionary turkish_stem\ntext search dictionary yiddish_stem depends on text search template snowball\ntext search configuration yiddish depends on text search dictionary yiddish_stem
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH TEMPLATE snowball CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c2 IS 'x'
< error
| 42704 text search configuration "tss.c2" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP FUNCTION tss.st(internal, integer)
< error
| 2BP01 cannot drop function tss.st(internal,integer) because other objects depend on it
| detail: text search parser tss.p depends on function tss.st(internal,integer)\ntext search configuration tss.c depends on text search parser tss.p
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP FUNCTION tss.st(internal, integer) CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c IS 'x'
< error
| 42704 text search configuration "tss.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP FUNCTION tss.lz(internal, internal, internal, internal)
< error
| 2BP01 cannot drop function tss.lz(internal,internal,internal,internal) because other objects depend on it
| detail: text search template tss.t depends on function tss.lz(internal,internal,internal,internal)\ntext search dictionary tss.d2 depends on text search template tss.t
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP FUNCTION tss.lx(internal)
< error
| 2BP01 cannot drop function tss.lx(internal) because other objects depend on it
| detail: text search parser tss.p_lx depends on function tss.lx(internal)\ntext search configuration tss.c_lx depends on text search parser tss.p_lx
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TABLE tss.tab (b text)
< ok 0 -
> exec
| CREATE INDEX tab_idx ON tss.tab (to_tsvector('tss.c'::regconfig, b))
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION tss.c
< error
| 2BP01 cannot drop text search configuration tss.c because other objects depend on it
| detail: index tss.tab_idx depends on text search configuration tss.c
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TABLE tss.tab (b text)
< ok 0 -
> exec
| CREATE INDEX tab_idx ON tss.tab (to_tsvector('tss.c'::regconfig, b))
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION tss.c CASCADE
< ok 0 -
> exec
| DROP INDEX tss.tab_idx
< error
| 42704 index "tab_idx" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TABLE tss.tab (b text)
< ok 0 -
> exec
| CREATE INDEX tab_idx ON tss.tab (to_tsvector('english', b))
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION english
< error
| 2BP01 cannot drop text search configuration english because other objects depend on it
| detail: index tss.tab_idx depends on text search configuration english
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW tss.v AS SELECT 'tss.d2'::regdictionary AS d
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d2
< error
| 2BP01 cannot drop text search dictionary tss.d2 because other objects depend on it
| detail: view tss.v depends on text search dictionary tss.d2
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c RENAME TO cn
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d RENAME TO d2
< error
| 42710 text search dictionary "d2" already exists in schema "tss"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH TEMPLATE tss.t RENAME TO t
< error
| 42710 text search template "t" already exists in schema "tss"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH PARSER tss.no_such_parser RENAME TO pn
< error
| 42704 text search parser "tss.no_such_parser" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.ttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttt (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d RENAME TO tttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttx
< error
| 42710 text search dictionary "ttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttt" already exists in schema "tss"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c RENAME TO cn
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR email WITH simple
< error
| 42704 text search configuration "tss.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c RENAME TO cn
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.cn ADD MAPPING FOR word WITH simple
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_map_index"
| detail: Key (mapcfg, maptokentype, mapseqno)=(…, 2, 1) already exists.
| schema: pg_catalog
| table: pg_ts_config_map
| constraint: pg_ts_config_map_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION simple RENAME TO simple2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY english_stem RENAME TO simple
< error
| 42710 text search dictionary "simple" already exists in schema "pg_catalog"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY english_stem RENAME TO stem
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY stem
< error
| 2BP01 cannot drop text search dictionary stem because other objects depend on it
| detail: text search configuration english depends on text search dictionary stem\ntext search configuration hindi depends on text search dictionary stem\ntext search configuration russian depends on text search dictionary stem\ntext search configuration tss.c2 depends on text search dictionary stem
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d SET SCHEMA tss2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.d (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d SET SCHEMA tss2
< error
| 42710 text search dictionary "d" already exists in schema "tss2"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH PARSER tss.p SET SCHEMA tss
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH TEMPLATE tss.t SET SCHEMA no_such_schema
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH TEMPLATE tss.no_such_template SET SCHEMA tss2
< error
| 42704 text search template "tss.no_such_template" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c SET SCHEMA pg_temp
< error
| 0A000 cannot move objects into or out of temporary schemas
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION english SET SCHEMA tss
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d SET SCHEMA tss2
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR email WITH tss2.d
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d OWNER TO tsr_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c OWNER TO tsr_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d OWNER TO no_such_role
< error
| 42704 role "no_such_role" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.no_such_config OWNER TO tsr_r
< error
| 42704 text search configuration "tss.no_such_config" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d2 OWNER TO tsr_r
< ok 0 -
> exec
| DROP OWNED BY tsr_r
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH DICTIONARY tss.d2 IS 'x'
< error
| 42704 text search dictionary "tss.d2" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d OWNER TO tsr_r
< ok 0 -
> exec
| DROP OWNED BY tsr_r
< error
| 2BP01 cannot drop text search dictionary tss.d because other objects depend on it
| detail: text search configuration tss.c depends on text search dictionary tss.d
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d OWNER TO tsr_r
< ok 0 -
> exec
| DROP OWNED BY tsr_r CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c IS 'x'
< error
| 42704 text search configuration "tss.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d OWNER TO tsr_r
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c OWNER TO tsr_r
< ok 0 -
> exec
| DROP OWNED BY tsr_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY simple OWNER TO tsr_r
< ok 0 -
> exec
| DROP OWNED BY tsr_r
< error
| 2BP01 cannot drop text search dictionary simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY english_stem OWNER TO tsr_r
< ok 0 -
> exec
| DROP OWNED BY tsr_r
< error
| 2BP01 cannot drop text search dictionary english_stem because other objects depend on it
| detail: text search configuration english depends on text search dictionary english_stem\ntext search configuration hindi depends on text search dictionary english_stem\ntext search configuration russian depends on text search dictionary english_stem\ntext search configuration tss.c2 depends on text search dictionary english_stem
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d2 OWNER TO tsr_r
< ok 0 -
> exec
| DROP ROLE tsr_r
< error
| 2BP01 role "tsr_r" cannot be dropped because some objects depend on it
| detail: owner of text search dictionary tss.d2
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d2 OWNER TO tsr_r
< ok 0 -
> exec
| REASSIGN OWNED BY tsr_r TO CURRENT_USER
< ok 0 -
> exec
| DROP ROLE tsr_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH TEMPLATE tss.t IS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH PARSER tss.no_such_parser IS 'x'
< error
| 42704 text search parser "tss.no_such_parser" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION english IS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION armenian IS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.dn (TEMPLATE = simple)
< ok 0 -
> exec
| DROP SCHEMA tss2
< error
| 2BP01 cannot drop schema tss2 because other objects depend on it
| detail: text search dictionary tss2.dn depends on schema tss2
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP SCHEMA tss2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP SCHEMA tss CASCADE
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION public.c (PARSER = tss.p)
< error
| 3F000 schema "tss" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple SET SCHEMA tss2
< ok 0 -
> exec
| DROP SCHEMA tss2 CASCADE
< error
| 2BP01 cannot drop text search configuration tss2.simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY pg_catalog.simple SET SCHEMA tss2
< ok 0 -
> exec
| DROP SCHEMA tss2
< error
| 2BP01 cannot drop text search dictionary tss2.simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER SCHEMA tss2 OWNER TO tsr_r
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple SET SCHEMA tss2
< ok 0 -
> exec
| DROP OWNED BY tsr_r CASCADE
< error
| 2BP01 cannot drop text search configuration tss2.simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION english SET SCHEMA tss2
< ok 0 -
> exec
| DROP SCHEMA tss2 CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION english IS 'x'
< error
| 42704 text search configuration "english" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_temp.dt (TEMPLATE = simple)
< ok 0 -
> exec
| DISCARD TEMP
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_temp.dt (TEMPLATE = simple)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_temp.dt (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH pg_temp.dt
< ok 0 -
> exec
| DISCARD TEMP
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c IS 'x'
< error
| 42704 text search configuration "tss.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.dn (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss2.dn
< ok 0 -
> exec
| DROP SCHEMA tss2 CASCADE
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss2.tn (INIT = tss.ini, LEXIZE = tss.lz)
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.dn (TEMPLATE = tss2.tn)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss2.dn
< ok 0 -
> exec
| DROP SCHEMA tss CASCADE
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d2 CASCADE
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| DROP FUNCTION tss.ini(internal) CASCADE
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d2 OWNER TO tsr_r
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| DROP OWNED BY tsr_r CASCADE
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss.d2
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| DROP EXTENSION hstore CASCADE
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_temp.dt (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH pg_temp.dt
< ok 0 -
> exec
| DISCARD TEMP
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION pg_temp.ini(internal) RETURNS internal LANGUAGE internal STRICT AS 'dsimple_init'
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.tn (INIT = pg_temp.ini, LEXIZE = dsimple_lexize)
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = tss.tn)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss.dn
< ok 0 -
> exec
| DISCARD TEMP
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION pg_temp.ini(internal) RETURNS internal LANGUAGE internal STRICT AS 'dsimple_init'
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.tn (INIT = pg_temp.ini, LEXIZE = dsimple_lexize)
< ok 0 -
> exec
| DISCARD TEMP
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH TEMPLATE tss.tn IS 'x'
< error
| 42704 text search template "tss.tn" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss2.cn (PARSER = tss.p)
< ok 0 -
> exec
| DROP SCHEMA tss CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss2.cn IS 'x'
< error
| 42704 text search configuration "tss2.cn" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss.d2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH TEMPLATE tss.no_such_template
< error
| 42704 text search template "tss.no_such_template" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH PARSER tss.p
< ok 0 -
> exec ^
< error
| 55000 text search parser tss.p is already a member of extension "hstore"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore DROP TEXT SEARCH DICTIONARY tss.d2
< error
| 55000 text search dictionary tss.d2 is not a member of extension "hstore"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss.d2
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d2
< error
| 2BP01 cannot drop text search dictionary tss.d2 because extension hstore requires it
| hint: You can drop extension hstore instead.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss.d2
< ok 0 -
> exec
| DROP EXTENSION hstore
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH DICTIONARY tss.d2 IS 'x'
< error
| 42704 text search dictionary "tss.d2" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss.d
< ok 0 -
> exec
| DROP EXTENSION hstore
< error
| 2BP01 cannot drop extension hstore because other objects depend on it
| detail: text search configuration tss.c depends on text search dictionary tss.d
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss.d
< ok 0 -
> exec
| DROP EXTENSION hstore CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c IS 'x'
< error
| 42704 text search configuration "tss.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY simple
< ok 0 -
> exec
| DROP EXTENSION hstore
< error
| 2BP01 cannot drop text search dictionary simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH CONFIGURATION danish
< ok 0 -
> exec
| DROP EXTENSION hstore
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION danish IS 'x'
< error
| 42704 text search configuration "danish" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION unaccent
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH unaccent, simple
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION unaccent
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY unaccent
< error
| 2BP01 cannot drop text search dictionary unaccent because extension unaccent requires it
| hint: You can drop extension unaccent instead.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION unaccent
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH unaccent, simple
< ok 0 -
> exec
| DROP EXTENSION unaccent
< error
| 2BP01 cannot drop extension unaccent because other objects depend on it
| detail: text search configuration tss.c depends on text search dictionary unaccent
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION unaccent
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = unaccent, Rules = 'unaccent')
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION unaccent
< ok 0 -
> exec
| DROP EXTENSION unaccent
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = unaccent, Rules = 'unaccent')
< error
| 42704 text search template "unaccent" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH CONFIGURATION tss.c
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH CONFIGURATION tss.c
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER tss.p CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| CREATE TABLE tss.tab (b text)
< ok 0 -
> exec
| CREATE INDEX tab_idx ON tss.tab (to_tsvector('tss.c'::regconfig, b))
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TABLE tss.tab
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION tss.c CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< error
| 42710 extension "hstore" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| CREATE EXTENSION unaccent
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH unaccent
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH CONFIGURATION tss.c
< ok 0 -
> exec
| DROP EXTENSION unaccent CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH CONFIGURATION tss.c
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d OWNER TO tsr_r
< ok 0 -
> exec
| DROP OWNED BY tsr_r CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH TEMPLATE tss.t
< ok 0 -
> exec
| DROP FUNCTION tss.ini(internal) CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.dn (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH tss2.dn
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH CONFIGURATION tss.c
< ok 0 -
> exec
| DROP SCHEMA tss2 CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER FUNCTION tss.ini(internal) OWNER TO tsr_r
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH TEMPLATE tss.t
< ok 0 -
> exec
| DROP OWNED BY tsr_r CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER FUNCTION tss.ini(internal) OWNER TO tsr_r
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| DROP OWNED BY tsr_r CASCADE
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore SCHEMA tss2
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.dn (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss2.dn
< ok 0 -
> exec
| ALTER EXTENSION hstore SET SCHEMA tss
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore SCHEMA tss2
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.dn (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss2.dn
< ok 0 -
> exec
| ALTER EXTENSION hstore SET SCHEMA tss
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH DICTIONARY tss.dn IS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore SCHEMA tss2
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.d (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss2.d
< ok 0 -
> exec
| ALTER EXTENSION hstore SET SCHEMA tss
< error
| 42710 text search dictionary "d" already exists in schema "tss"
> exec
| ROLLBACK
< ok 0 -

== TestTextSearch pg18#1
> exec
| CREATE ROLE tsr_r
< ok 0 -
> exec
| CREATE SCHEMA tss
< ok 0 -
> exec
| CREATE SCHEMA tss2
< ok 0 -
> exec
| CREATE FUNCTION tss.st(internal, integer) RETURNS internal LANGUAGE internal STRICT AS 'prsd_start'
< ok 0 -
> exec
| CREATE FUNCTION tss.lx(internal) RETURNS internal LANGUAGE internal STRICT AS 'prsd_lextype'
< ok 0 -
> exec
| CREATE FUNCTION tss.ini(internal) RETURNS internal LANGUAGE internal STRICT AS 'dsimple_init'
< ok 0 -
> exec
| CREATE FUNCTION tss.lz(internal, internal, internal, internal) RETURNS internal LANGUAGE internal STRICT AS 'dsimple_lexize'
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER tss.p (START = tss.st, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER tss.p_lx (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = tss.lx)
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.t (INIT = tss.ini, LEXIZE = tss.lz)
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.t_noinit (LEXIZE = dsimple_lexize)
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.d (TEMPLATE = simple, StopWords = english)
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.d2 (TEMPLATE = tss.t)
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.d_noinit (TEMPLATE = tss.t_noinit)
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.c (PARSER = tss.p)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR word, asciiword WITH tss.d, simple
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.c2 (COPY = english)
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.c_lx (PARSER = tss.p_lx)
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER tss.pn (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER tss.p (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_parser_prsname_index"
| detail: Key (prsname, prsnamespace)=(p, …) already exists.
| schema: pg_catalog
| table: pg_ts_parser
| constraint: pg_ts_parser_prsname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER pg_catalog."default" (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_parser_prsname_index"
| detail: Key (prsname, prsnamespace)=(default, 11) already exists.
| schema: pg_catalog
| table: pg_ts_parser
| constraint: pg_ts_parser_prsname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER "default" (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER tss.ttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttt (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER tss.tttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttx (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_parser_prsname_index"
| detail: Key (prsname, prsnamespace)=(ttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttt, …) already exists.
| schema: pg_catalog
| table: pg_ts_parser
| constraint: pg_ts_parser_prsname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.tn (LEXIZE = dsimple_lexize)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.t (LEXIZE = dsimple_lexize)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_template_tmplname_index"
| detail: Key (tmplname, tmplnamespace)=(t, …) already exists.
| schema: pg_catalog
| table: pg_ts_template
| constraint: pg_ts_template_tmplname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE pg_catalog.simple (LEXIZE = dsimple_lexize)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_template_tmplname_index"
| detail: Key (tmplname, tmplnamespace)=(simple, 11) already exists.
| schema: pg_catalog
| table: pg_ts_template
| constraint: pg_ts_template_tmplname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.tn (INIT = dsnowball_init, LEXIZE = dsnowball_lexize)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.tn (LEXIZE = pg_catalog.dsnowball_lexize)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.tn (INIT = tss.ini, INIT = dsimple_init, LEXIZE = dsimple_lexize)
< ok 0 -
> exec
| DROP FUNCTION tss.ini(internal)
< error
| 2BP01 cannot drop function tss.ini(internal) because other objects depend on it
| detail: text search template tss.t depends on function tss.ini(internal)\ntext search dictionary tss.d2 depends on text search template tss.t
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER tss.p CASCADE
< ok 0 -
> exec
| CREATE TEXT SEARCH PARSER tss.pn (START = tss.st, START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)
< ok 0 -
> exec
| DROP FUNCTION tss.st(internal, integer)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.tn (INIT = dsnowball_lexize, LEXIZE = dsnowball_lexize)
< error
| 42883 function dsnowball_lexize(internal) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.d (TEMPLATE = simple)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_dict_dictname_index"
| detail: Key (dictname, dictnamespace)=(d, …) already exists.
| schema: pg_catalog
| table: pg_ts_dict
| constraint: pg_ts_dict_dictname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_catalog.simple (TEMPLATE = simple)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_dict_dictname_index"
| detail: Key (dictname, dictnamespace)=(simple, 11) already exists.
| schema: pg_catalog
| table: pg_ts_dict
| constraint: pg_ts_dict_dictname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_catalog.english_stem (TEMPLATE = simple)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_dict_dictname_index"
| detail: Key (dictname, dictnamespace)=(english_stem, 11) already exists.
| schema: pg_catalog
| table: pg_ts_dict
| constraint: pg_ts_dict_dictname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY english_stem (TEMPLATE = simple)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_catalog.estonian_stem (TEMPLATE = simple)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_dict_dictname_index"
| detail: Key (dictname, dictnamespace)=(estonian_stem, 11) already exists.
| schema: pg_catalog
| table: pg_ts_dict
| constraint: pg_ts_dict_dictname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_catalog.yiddish_stem (TEMPLATE = simple)
< error
| 23505 duplicate key value violates unique constraint "pg_ts_dict_dictname_index"
| detail: Key (dictname, dictnamespace)=(yiddish_stem, 11) already exists.
| schema: pg_catalog
| table: pg_ts_dict
| constraint: pg_ts_dict_dictname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = tss.no_such_template)
< error
| 42704 text search template "tss.no_such_template" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = no_such_schema.simple)
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| SET search_path = tss
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY dn (TEMPLATE = t_noinit)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = t_noinit)
< error
| 42704 text search template "t_noinit" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = snowball, Language = english)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = synonym, Synonyms = synonym_sample)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = tss.t_noinit, Accept = true)
< error
| 42601 text search template "t_noinit" does not accept options
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, Foo = 1)
< error
| 22023 unrecognized simple dictionary parameter: "foo"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, Accept = maybe)
< error
| 42601 accept requires a Boolean value
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, Accept = true, Accept = false)
< error
| 22023 multiple Accept parameters
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, StopWords)
< error
| 42601 stopwords requires a parameter
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = synonym, Synonyms = synonym_sample, CaseSensitive)
< error
| 42601 casesensitive requires a parameter
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = tss.t, Accept)
< error
| 42601 accept requires a parameter
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, Accept = 0)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = tss.t, Foo = 1)
< error
| 22023 unrecognized simple dictionary parameter: "foo"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = tss.t, Accept = false)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (PARSER = "default")
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.c (PARSER = "default")
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_cfgname_index"
| detail: Key (cfgname, cfgnamespace)=(c, …) already exists.
| schema: pg_catalog
| table: pg_ts_config
| constraint: pg_ts_config_cfgname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION pg_catalog.english (PARSER = "default")
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_cfgname_index"
| detail: Key (cfgname, cfgnamespace)=(english, 11) already exists.
| schema: pg_catalog
| table: pg_ts_config
| constraint: pg_ts_config_cfgname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION pg_catalog.greek (PARSER = "default")
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_cfgname_index"
| detail: Key (cfgname, cfgnamespace)=(greek, 11) already exists.
| schema: pg_catalog
| table: pg_ts_config
| constraint: pg_ts_config_cfgname_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (PARSER = tss.no_such_parser)
< error
| 42704 text search parser "tss.no_such_parser" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (PARSER = no_such_schema.p)
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (COPY = tss.c)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (COPY = tss.no_such_config)
< error
| 42704 text search configuration "tss.no_such_config" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (COPY = greek)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (COPY = estonian)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (COPY = tss.c)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.cn ADD MAPPING FOR word WITH simple
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_map_index"
| detail: Key (mapcfg, maptokentype, mapseqno)=(…, 2, 1) already exists.
| schema: pg_catalog
| table: pg_ts_config_map
| constraint: pg_ts_config_map_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (COPY = tss.c)
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER tss.p
< error
| 2BP01 cannot drop text search parser tss.p because other objects depend on it
| detail: text search configuration tss.c depends on text search parser tss.p\ntext search configuration tss.cn depends on text search parser tss.p
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d (Accept = false)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d (Accept = maybe)
< error
| 42601 accept requires a Boolean value
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d (Foo = 1)
< error
| 22023 unrecognized simple dictionary parameter: "foo"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d (StopWords)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d_noinit (Accept = true)
< error
| 42601 text search template "t_noinit" does not accept options
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d_noinit (Accept)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.no_such_dict (Accept = true)
< error
| 42704 text search dictionary "tss.no_such_dict" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY no_such_schema.d (Accept = true)
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY simple (Accept = false)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY simple (Foo = 1)
< error
| 22023 unrecognized simple dictionary parameter: "foo"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY english_stem (StopWords)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, Accept = false)
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.dn (StopWords = english)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, Accept = 0)
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.dn (StopWords = english)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d2 (Foo = 1)
< error
| 22023 unrecognized simple dictionary parameter: "foo"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR email, url WITH tss.d2, simple
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR word WITH simple
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_map_index"
| detail: Key (mapcfg, maptokentype, mapseqno)=(…, 2, 1) already exists.
| schema: pg_catalog
| table: pg_ts_config_map
| constraint: pg_ts_config_map_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR email, email WITH simple
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR no_such_token WITH simple
< error
| 22023 token type "no_such_token" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR email WITH tss.no_such_dict
< error
| 42704 text search dictionary "tss.no_such_dict" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR email WITH no_such_schema.d
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.no_such_config ADD MAPPING FOR email WITH simple
< error
| 42704 text search configuration "tss.no_such_config" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION no_such_schema.c ADD MAPPING FOR email WITH simple
< error
| 42704 text search configuration "no_such_schema.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR email WITH simple
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR word WITH tss.d2
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_map_index"
| detail: Key (mapcfg, maptokentype, mapseqno)=(…, 2, 1) already exists.
| schema: pg_catalog
| table: pg_ts_config_map
| constraint: pg_ts_config_map_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING REPLACE tss.d WITH tss.d2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING REPLACE tss.no_such_dict WITH tss.d2
< error
| 42704 text search dictionary "tss.no_such_dict" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word REPLACE tss.d WITH tss.d2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING REPLACE tss.d WITH tss.d2
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c DROP MAPPING FOR word
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c DROP MAPPING FOR email
< error
| 42704 mapping for token type "email" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c DROP MAPPING IF EXISTS FOR email
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c DROP MAPPING IF EXISTS FOR no_such_token
< error
| 22023 token type "no_such_token" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c DROP MAPPING FOR word, asciiword
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION english ADD MAPPING FOR word WITH simple
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_map_index"
| detail: Key (mapcfg, maptokentype, mapseqno)=(…, 2, 1) already exists.
| schema: pg_catalog
| table: pg_ts_config_map
| constraint: pg_ts_config_map_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION english DROP MAPPING FOR tag
< error
| 42704 mapping for token type "tag" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION english DROP MAPPING FOR word
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c2 ADD MAPPING FOR asciiword WITH simple
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_map_index"
| detail: Key (mapcfg, maptokentype, mapseqno)=(…, 1, 1) already exists.
| schema: pg_catalog
| table: pg_ts_config_map
| constraint: pg_ts_config_map_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c2 DROP MAPPING FOR tag
< error
| 42704 mapping for token type "tag" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c_lx ADD MAPPING FOR no_such_token WITH simple
< error
| 22023 token type "no_such_token" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c_lx ADD MAPPING FOR word WITH simple
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| SET search_path = tss
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION c ADD MAPPING FOR email WITH d2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_temp.dtemp (TEMPLATE = simple)
< ok 0 -
> exec
| SET search_path = pg_temp, tss
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION c ADD MAPPING FOR email WITH dtemp
< error
| 42704 text search dictionary "dtemp" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER tss.p_lx CASCADE
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER tss.p
< error
| 2BP01 cannot drop text search parser tss.p because other objects depend on it
| detail: text search configuration tss.c depends on text search parser tss.p
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER tss.p CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c IS 'x'
< error
| 42704 text search configuration "tss.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH TEMPLATE tss.t
< error
| 2BP01 cannot drop text search template tss.t because other objects depend on it
| detail: text search dictionary tss.d2 depends on text search template tss.t
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH TEMPLATE tss.t CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH DICTIONARY tss.d2 IS 'x'
< error
| 42704 text search dictionary "tss.d2" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d
< error
| 2BP01 cannot drop text search dictionary tss.d because other objects depend on it
| detail: text search configuration tss.c depends on text search dictionary tss.d
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c IS 'x'
< error
| 42704 text search configuration "tss.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d_noinit
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d_noinit, tss.d
< error
| 2BP01 cannot drop desired object(s) because other objects depend on them
| detail: text search configuration tss.c depends on text search dictionary tss.d
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss.cn (PARSER = "default")
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.cn ADD MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d2
< error
| 2BP01 cannot drop text search dictionary tss.d2 because other objects depend on it
| detail: text search configuration tss.cn depends on text search dictionary tss.d2
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION tss.c
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION tss.c
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.no_such_dict
< error
| 42704 text search dictionary "tss.no_such_dict" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY IF EXISTS tss.no_such_dict
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION IF EXISTS no_such_schema.c
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION no_such_schema.c
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER "default"
< error
| 2BP01 cannot drop text search parser "default" because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER "default" CASCADE
< error
| 2BP01 cannot drop text search parser "default" because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH TEMPLATE simple
< error
| 2BP01 cannot drop text search template simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY simple CASCADE
< error
| 2BP01 cannot drop text search dictionary simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION pg_catalog.simple
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION simple RENAME TO simple2
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION simple2
< error
| 2BP01 cannot drop text search configuration simple2 because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION english
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY english_stem
< error
| 2BP01 cannot drop text search dictionary english_stem because other objects depend on it
| detail: text search configuration english depends on text search dictionary english_stem\ntext search configuration hindi depends on text search dictionary english_stem\ntext search configuration russian depends on text search dictionary english_stem\ntext search configuration tss.c2 depends on text search dictionary english_stem
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY english_stem CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION english IS 'x'
< error
| 42704 text search configuration "english" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY english_stem CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION russian IS 'x'
< error
| 42704 text search configuration "russian" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY english_stem CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c2 IS 'x'
< error
| 42704 text search configuration "tss.c2" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION danish
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY danish_stem
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH TEMPLATE snowball
< error
| 2BP01 cannot drop text search template snowball because other objects depend on it
| detail: text search dictionary arabic_stem depends on text search template snowball\ntext search configuration arabic depends on text search dictionary arabic_stem\ntext search dictionary armenian_stem depends on text search template snowball\ntext search configuration armenian depends on text search dictionary armenian_stem\ntext search dictionary basque_stem depends on text search template snowball\ntext search configuration basque depends on text search dictionary basque_stem\ntext search dictionary catalan_stem depends on text search template snowball\ntext search configuration catalan depends on text search dictionary catalan_stem\ntext search dictionary danish_stem depends on text search template snowball\ntext search configuration danish depends on text search dictionary danish_stem\ntext search dictionary dutch_stem depends on text search template snowball\ntext search configuration dutch depends on text search dictionary dutch_stem\ntext search dictionary english_stem depends on text search template snowball\ntext search configuration english depends on text search dictionary english_stem\ntext search configuration tss.c2 depends on text search dictionary english_stem\ntext search dictionary estonian_stem depends on text search template snowball\ntext search configuration estonian depends on text search dictionary estonian_stem\ntext search dictionary finnish_stem depends on text search template snowball\ntext search configuration finnish depends on text search dictionary finnish_stem\ntext search dictionary french_stem depends on text search template snowball\ntext search configuration french depends on text search dictionary french_stem\ntext search dictionary german_stem depends on text search template snowball\ntext search configuration german depends on text search dictionary german_stem\ntext search dictionary greek_stem depends on text search template snowball\ntext search configuration greek depends on text search dictionary greek_stem\ntext search dictionary hindi_stem depends on text search template snowball\ntext search configuration hindi depends on text search dictionary hindi_stem\ntext search dictionary hungarian_stem depends on text search template snowball\ntext search configuration hungarian depends on text search dictionary hungarian_stem\ntext search dictionary indonesian_stem depends on text search template snowball\ntext search configuration indonesian depends on text search dictionary indonesian_stem\ntext search dictionary irish_stem depends on text search template snowball\ntext search configuration irish depends on text search dictionary irish_stem\ntext search dictionary italian_stem depends on text search template snowball\ntext search configuration italian depends on text search dictionary italian_stem\ntext search dictionary lithuanian_stem depends on text search template snowball\ntext search configuration lithuanian depends on text search dictionary lithuanian_stem\ntext search dictionary nepali_stem depends on text search template snowball\ntext search configuration nepali depends on text search dictionary nepali_stem\ntext search dictionary norwegian_stem depends on text search template snowball\ntext search configuration norwegian depends on text search dictionary norwegian_stem\ntext search dictionary portuguese_stem depends on text search template snowball\ntext search configuration portuguese depends on text search dictionary portuguese_stem\ntext search dictionary romanian_stem depends on text search template snowball\ntext search configuration romanian depends on text search dictionary romanian_stem\ntext search dictionary russian_stem depends on text search template snowball\ntext search configuration russian depends on text search dictionary russian_stem\ntext search dictionary serbian_stem depends on text search template snowball\ntext search configuration serbian depends on text search dictionary serbian_stem\ntext search dictionary spanish_stem depends on text search template snowball\ntext search configuration spanish depends on text search dictionary spanish_stem\ntext search dictionary swedish_stem depends on text search template snowball\ntext search configuration swedish depends on text search dictionary swedish_stem\ntext search dictionary tamil_stem depends on text search template snowball\ntext search configuration tamil depends on text search dictionary tamil_stem\ntext search dictionary turkish_stem depends on text search template snowball\ntext search configuration turkish depends on text search dictionary turkish_stem\ntext search dictionary yiddish_stem depends on text search template snowball\ntext search configuration yiddish depends on text search dictionary yiddish_stem
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TEXT SEARCH TEMPLATE snowball CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c2 IS 'x'
< error
| 42704 text search configuration "tss.c2" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP FUNCTION tss.st(internal, integer)
< error
| 2BP01 cannot drop function tss.st(internal,integer) because other objects depend on it
| detail: text search parser tss.p depends on function tss.st(internal,integer)\ntext search configuration tss.c depends on text search parser tss.p
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP FUNCTION tss.st(internal, integer) CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c IS 'x'
< error
| 42704 text search configuration "tss.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP FUNCTION tss.lz(internal, internal, internal, internal)
< error
| 2BP01 cannot drop function tss.lz(internal,internal,internal,internal) because other objects depend on it
| detail: text search template tss.t depends on function tss.lz(internal,internal,internal,internal)\ntext search dictionary tss.d2 depends on text search template tss.t
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP FUNCTION tss.lx(internal)
< error
| 2BP01 cannot drop function tss.lx(internal) because other objects depend on it
| detail: text search parser tss.p_lx depends on function tss.lx(internal)\ntext search configuration tss.c_lx depends on text search parser tss.p_lx
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TABLE tss.tab (b text)
< ok 0 -
> exec
| CREATE INDEX tab_idx ON tss.tab (to_tsvector('tss.c'::regconfig, b))
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION tss.c
< error
| 2BP01 cannot drop text search configuration tss.c because other objects depend on it
| detail: index tss.tab_idx depends on text search configuration tss.c
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TABLE tss.tab (b text)
< ok 0 -
> exec
| CREATE INDEX tab_idx ON tss.tab (to_tsvector('tss.c'::regconfig, b))
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION tss.c CASCADE
< ok 0 -
> exec
| DROP INDEX tss.tab_idx
< error
| 42704 index "tab_idx" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TABLE tss.tab (b text)
< ok 0 -
> exec
| CREATE INDEX tab_idx ON tss.tab (to_tsvector('english', b))
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION english
< error
| 2BP01 cannot drop text search configuration english because other objects depend on it
| detail: index tss.tab_idx depends on text search configuration english
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW tss.v AS SELECT 'tss.d2'::regdictionary AS d
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d2
< error
| 2BP01 cannot drop text search dictionary tss.d2 because other objects depend on it
| detail: view tss.v depends on text search dictionary tss.d2
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c RENAME TO cn
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d RENAME TO d2
< error
| 42710 text search dictionary "d2" already exists in schema "tss"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH TEMPLATE tss.t RENAME TO t
< error
| 42710 text search template "t" already exists in schema "tss"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH PARSER tss.no_such_parser RENAME TO pn
< error
| 42704 text search parser "tss.no_such_parser" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.ttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttt (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d RENAME TO tttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttx
< error
| 42710 text search dictionary "ttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttttt" already exists in schema "tss"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c RENAME TO cn
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR email WITH simple
< error
| 42704 text search configuration "tss.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c RENAME TO cn
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.cn ADD MAPPING FOR word WITH simple
< error
| 23505 duplicate key value violates unique constraint "pg_ts_config_map_index"
| detail: Key (mapcfg, maptokentype, mapseqno)=(…, 2, 1) already exists.
| schema: pg_catalog
| table: pg_ts_config_map
| constraint: pg_ts_config_map_index
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION simple RENAME TO simple2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY english_stem RENAME TO simple
< error
| 42710 text search dictionary "simple" already exists in schema "pg_catalog"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY english_stem RENAME TO stem
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY stem
< error
| 2BP01 cannot drop text search dictionary stem because other objects depend on it
| detail: text search configuration english depends on text search dictionary stem\ntext search configuration hindi depends on text search dictionary stem\ntext search configuration russian depends on text search dictionary stem\ntext search configuration tss.c2 depends on text search dictionary stem
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d SET SCHEMA tss2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.d (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d SET SCHEMA tss2
< error
| 42710 text search dictionary "d" already exists in schema "tss2"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH PARSER tss.p SET SCHEMA tss
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH TEMPLATE tss.t SET SCHEMA no_such_schema
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH TEMPLATE tss.no_such_template SET SCHEMA tss2
< error
| 42704 text search template "tss.no_such_template" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c SET SCHEMA pg_temp
< error
| 0A000 cannot move objects into or out of temporary schemas
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION english SET SCHEMA tss
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d SET SCHEMA tss2
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR email WITH tss2.d
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d OWNER TO tsr_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c OWNER TO tsr_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d OWNER TO no_such_role
< error
| 42704 role "no_such_role" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.no_such_config OWNER TO tsr_r
< error
| 42704 text search configuration "tss.no_such_config" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d2 OWNER TO tsr_r
< ok 0 -
> exec
| DROP OWNED BY tsr_r
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH DICTIONARY tss.d2 IS 'x'
< error
| 42704 text search dictionary "tss.d2" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d OWNER TO tsr_r
< ok 0 -
> exec
| DROP OWNED BY tsr_r
< error
| 2BP01 cannot drop text search dictionary tss.d because other objects depend on it
| detail: text search configuration tss.c depends on text search dictionary tss.d
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d OWNER TO tsr_r
< ok 0 -
> exec
| DROP OWNED BY tsr_r CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c IS 'x'
< error
| 42704 text search configuration "tss.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d OWNER TO tsr_r
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c OWNER TO tsr_r
< ok 0 -
> exec
| DROP OWNED BY tsr_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY simple OWNER TO tsr_r
< ok 0 -
> exec
| DROP OWNED BY tsr_r
< error
| 2BP01 cannot drop text search dictionary simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY english_stem OWNER TO tsr_r
< ok 0 -
> exec
| DROP OWNED BY tsr_r
< error
| 2BP01 cannot drop text search dictionary english_stem because other objects depend on it
| detail: text search configuration english depends on text search dictionary english_stem\ntext search configuration hindi depends on text search dictionary english_stem\ntext search configuration russian depends on text search dictionary english_stem\ntext search configuration tss.c2 depends on text search dictionary english_stem
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d2 OWNER TO tsr_r
< ok 0 -
> exec
| DROP ROLE tsr_r
< error
| 2BP01 role "tsr_r" cannot be dropped because some objects depend on it
| detail: owner of text search dictionary tss.d2
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d2 OWNER TO tsr_r
< ok 0 -
> exec
| REASSIGN OWNED BY tsr_r TO CURRENT_USER
< ok 0 -
> exec
| DROP ROLE tsr_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH TEMPLATE tss.t IS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH PARSER tss.no_such_parser IS 'x'
< error
| 42704 text search parser "tss.no_such_parser" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION english IS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION armenian IS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.dn (TEMPLATE = simple)
< ok 0 -
> exec
| DROP SCHEMA tss2
< error
| 2BP01 cannot drop schema tss2 because other objects depend on it
| detail: text search dictionary tss2.dn depends on schema tss2
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP SCHEMA tss2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP SCHEMA tss CASCADE
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION public.c (PARSER = tss.p)
< error
| 3F000 schema "tss" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple SET SCHEMA tss2
< ok 0 -
> exec
| DROP SCHEMA tss2 CASCADE
< error
| 2BP01 cannot drop text search configuration tss2.simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY pg_catalog.simple SET SCHEMA tss2
< ok 0 -
> exec
| DROP SCHEMA tss2
< error
| 2BP01 cannot drop text search dictionary tss2.simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER SCHEMA tss2 OWNER TO tsr_r
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple SET SCHEMA tss2
< ok 0 -
> exec
| DROP OWNED BY tsr_r CASCADE
< error
| 2BP01 cannot drop text search configuration tss2.simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION english SET SCHEMA tss2
< ok 0 -
> exec
| DROP SCHEMA tss2 CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION english IS 'x'
< error
| 42704 text search configuration "english" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_temp.dt (TEMPLATE = simple)
< ok 0 -
> exec
| DISCARD TEMP
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_temp.dt (TEMPLATE = simple)
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_temp.dt (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH pg_temp.dt
< ok 0 -
> exec
| DISCARD TEMP
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c IS 'x'
< error
| 42704 text search configuration "tss.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.dn (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss2.dn
< ok 0 -
> exec
| DROP SCHEMA tss2 CASCADE
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss2.tn (INIT = tss.ini, LEXIZE = tss.lz)
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.dn (TEMPLATE = tss2.tn)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss2.dn
< ok 0 -
> exec
| DROP SCHEMA tss CASCADE
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d2 CASCADE
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| DROP FUNCTION tss.ini(internal) CASCADE
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d2 OWNER TO tsr_r
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| DROP OWNED BY tsr_r CASCADE
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss.d2
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| DROP EXTENSION hstore CASCADE
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY pg_temp.dt (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH pg_temp.dt
< ok 0 -
> exec
| DISCARD TEMP
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION pg_temp.ini(internal) RETURNS internal LANGUAGE internal STRICT AS 'dsimple_init'
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.tn (INIT = pg_temp.ini, LEXIZE = dsimple_lexize)
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = tss.tn)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss.dn
< ok 0 -
> exec
| DISCARD TEMP
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION pg_temp.ini(internal) RETURNS internal LANGUAGE internal STRICT AS 'dsimple_init'
< ok 0 -
> exec
| CREATE TEXT SEARCH TEMPLATE tss.tn (INIT = pg_temp.ini, LEXIZE = dsimple_lexize)
< ok 0 -
> exec
| DISCARD TEMP
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH TEMPLATE tss.tn IS 'x'
< error
| 42704 text search template "tss.tn" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH CONFIGURATION tss2.cn (PARSER = tss.p)
< ok 0 -
> exec
| DROP SCHEMA tss CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss2.cn IS 'x'
< error
| 42704 text search configuration "tss2.cn" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss.d2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH TEMPLATE tss.no_such_template
< error
| 42704 text search template "tss.no_such_template" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH PARSER tss.p
< ok 0 -
> exec ^
< error
| 55000 text search parser tss.p is already a member of extension "hstore"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore DROP TEXT SEARCH DICTIONARY tss.d2
< error
| 55000 text search dictionary tss.d2 is not a member of extension "hstore"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss.d2
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d2
< error
| 2BP01 cannot drop text search dictionary tss.d2 because extension hstore requires it
| hint: You can drop extension hstore instead.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss.d2
< ok 0 -
> exec
| DROP EXTENSION hstore
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH DICTIONARY tss.d2 IS 'x'
< error
| 42704 text search dictionary "tss.d2" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss.d
< ok 0 -
> exec
| DROP EXTENSION hstore
< error
| 2BP01 cannot drop extension hstore because other objects depend on it
| detail: text search configuration tss.c depends on text search dictionary tss.d
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss.d
< ok 0 -
> exec
| DROP EXTENSION hstore CASCADE
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION tss.c IS 'x'
< error
| 42704 text search configuration "tss.c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY simple
< ok 0 -
> exec
| DROP EXTENSION hstore
< error
| 2BP01 cannot drop text search dictionary simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH CONFIGURATION danish
< ok 0 -
> exec
| DROP EXTENSION hstore
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH CONFIGURATION danish IS 'x'
< error
| 42704 text search configuration "danish" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION unaccent
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH unaccent, simple
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION unaccent
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY unaccent
< error
| 2BP01 cannot drop text search dictionary unaccent because extension unaccent requires it
| hint: You can drop extension unaccent instead.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION unaccent
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH unaccent, simple
< ok 0 -
> exec
| DROP EXTENSION unaccent
< error
| 2BP01 cannot drop extension unaccent because other objects depend on it
| detail: text search configuration tss.c depends on text search dictionary unaccent
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION unaccent
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = unaccent, Rules = 'unaccent')
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION unaccent
< ok 0 -
> exec
| DROP EXTENSION unaccent
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = unaccent, Rules = 'unaccent')
< error
| 42704 text search template "unaccent" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH CONFIGURATION tss.c
< ok 0 -
> exec
| DROP TEXT SEARCH DICTIONARY tss.d CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH CONFIGURATION tss.c
< ok 0 -
> exec
| DROP TEXT SEARCH PARSER tss.p CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| CREATE TABLE tss.tab (b text)
< ok 0 -
> exec
| CREATE INDEX tab_idx ON tss.tab (to_tsvector('tss.c'::regconfig, b))
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TABLE tss.tab
< ok 0 -
> exec
| DROP TEXT SEARCH CONFIGURATION tss.c CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< error
| 42710 extension "hstore" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| CREATE EXTENSION unaccent
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH unaccent
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH CONFIGURATION tss.c
< ok 0 -
> exec
| DROP EXTENSION unaccent CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH CONFIGURATION tss.c
< ok 0 -
> exec
| ALTER TEXT SEARCH DICTIONARY tss.d OWNER TO tsr_r
< ok 0 -
> exec
| DROP OWNED BY tsr_r CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH TEMPLATE tss.t
< ok 0 -
> exec
| DROP FUNCTION tss.ini(internal) CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.dn (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH tss2.dn
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH CONFIGURATION tss.c
< ok 0 -
> exec
| DROP SCHEMA tss2 CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER FUNCTION tss.ini(internal) OWNER TO tsr_r
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH TEMPLATE tss.t
< ok 0 -
> exec
| DROP OWNED BY tsr_r CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER FUNCTION tss.ini(internal) OWNER TO tsr_r
< ok 0 -
> exec
| ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss.d2
< ok 0 -
> exec
| DROP OWNED BY tsr_r CASCADE
< error
| 2BP01 cannot drop text search configuration simple because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore SCHEMA tss2
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.dn (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss2.dn
< ok 0 -
> exec
| ALTER EXTENSION hstore SET SCHEMA tss
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore SCHEMA tss2
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.dn (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss2.dn
< ok 0 -
> exec
| ALTER EXTENSION hstore SET SCHEMA tss
< ok 0 -
> exec
| COMMENT ON TEXT SEARCH DICTIONARY tss.dn IS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore SCHEMA tss2
< ok 0 -
> exec
| CREATE TEXT SEARCH DICTIONARY tss2.d (TEMPLATE = simple)
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss2.d
< ok 0 -
> exec
| ALTER EXTENSION hstore SET SCHEMA tss
< error
| 42710 text search dictionary "d" already exists in schema "tss"
> exec
| ROLLBACK
< ok 0 -
