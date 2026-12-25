-- pin: pg12 postgres:12.22-alpine sha256:7c8f4870583184ebadf7f17a6513620aac5f365a7938dc6a6911c1d5df2f481a REL_12_22
-- pin: pg13 postgres:13.23-alpine sha256:fb9065b6e3e213bdc07edd372a5b2a26245840b7fb65d1fd8b6700106d51805c REL_13_23
-- pin: pg14 postgres:14.25-alpine sha256:14078c4aa0db8e2e8492866138cafd796fc39afd5ecb5b1c6f26a912b07529f5 REL_14_25
-- pin: pg15 postgres:15.20-alpine sha256:5cb339462bde5e6b617acedf6c2a3008f3aadc44a3c0507dd22226ee1279aee8 REL_15_20
-- pin: pg16 postgres:16.16-alpine sha256:0adbf25a9e96d38823bb813f3ac0ed41fadb665c88f1df7fe6dbfb060cbdc106 REL_16_16
-- pin: pg17 postgres:17.12-alpine sha256:34261f594522cf41dfcb76aefd42b9d201098b0e6b23c9c68733f169e4218b6f REL_17_12
-- pin: pg18 postgres:18.7-alpine sha256:75dcac3dfb1cd01ca3536910bbc84128759362f8b118bf8c55b38a94f68f3b73 REL_18_7

== TestTextSearchBuiltins pg12#1
> query
| SELECT (SELECT count(*) FROM pg_ts_parser WHERE prsnamespace <> 'pg_catalog'::regnamespace)
|   + (SELECT count(*) FROM pg_ts_template WHERE tmplnamespace <> 'pg_catalog'::regnamespace)
|   + (SELECT count(*) FROM pg_ts_dict WHERE dictnamespace <> 'pg_catalog'::regnamespace)
|   + (SELECT count(*) FROM pg_ts_config WHERE cfgnamespace <> 'pg_catalog'::regnamespace)
< result
< column "?column?" "INT8"
< row
: int64 0
> query
| SELECT key, line FROM (
|   SELECT '1 ' || p.prsname AS key, concat_ws(E'\t', 'parser', p.prsname, p.prsstart::regproc, p.prstoken::regproc, p.prsend::regproc,
|       coalesce(nullif(p.prsheadline, 0)::regproc::text, ''), p.prslextype::regproc,
|       CASE WHEN CASE WHEN current_setting('server_version_num')::int >= 150000 THEN p.oid < 12000
|   ELSE EXISTS (SELECT 1 FROM pg_depend pd WHERE pd.deptype = 'p' AND pd.refclassid = 'pg_ts_parser'::regclass AND pd.refobjid = p.oid) END THEN 'pinned' ELSE '' END) AS line
|     FROM pg_ts_parser p
|   UNION ALL
|   SELECT '2 ' || p.prsname || ' ' || lpad(t.tokid::text, 4, '0'), concat_ws(E'\t', 'token', p.prsname, t.tokid, t.alias)
|     FROM pg_ts_parser p, ts_token_type(p.oid) t
|   UNION ALL
|   SELECT '3 ' || t.tmplname, concat_ws(E'\t', 'template', t.tmplname, coalesce(nullif(t.tmplinit, 0)::regproc::text, ''), t.tmpllexize::regproc,
|       CASE WHEN CASE WHEN current_setting('server_version_num')::int >= 150000 THEN t.oid < 12000
|   ELSE EXISTS (SELECT 1 FROM pg_depend pd WHERE pd.deptype = 'p' AND pd.refclassid = 'pg_ts_template'::regclass AND pd.refobjid = t.oid) END THEN 'pinned' ELSE '' END)
|     FROM pg_ts_template t
|   UNION ALL
|   SELECT '4 ' || d.dictname, concat_ws(E'\t', 'dictionary', d.dictname, t.tmplname, coalesce(d.dictinitoption, ''),
|       CASE WHEN CASE WHEN current_setting('server_version_num')::int >= 150000 THEN d.oid < 12000
|   ELSE EXISTS (SELECT 1 FROM pg_depend pd WHERE pd.deptype = 'p' AND pd.refclassid = 'pg_ts_dict'::regclass AND pd.refobjid = d.oid) END THEN 'pinned' ELSE '' END)
|     FROM pg_ts_dict d JOIN pg_ts_template t ON t.oid = d.dicttemplate
|   UNION ALL
|   SELECT '5 ' || c.cfgname, concat_ws(E'\t', 'configuration', c.cfgname, p.prsname,
|       CASE WHEN CASE WHEN current_setting('server_version_num')::int >= 150000 THEN c.oid < 12000
|   ELSE EXISTS (SELECT 1 FROM pg_depend pd WHERE pd.deptype = 'p' AND pd.refclassid = 'pg_ts_config'::regclass AND pd.refobjid = c.oid) END THEN 'pinned' ELSE '' END)
|     FROM pg_ts_config c JOIN pg_ts_parser p ON p.oid = c.cfgparser
|   UNION ALL
|   SELECT '6 ' || c.cfgname || ' ' || lpad(m.maptokentype::text, 4, '0') || ' ' || lpad(m.mapseqno::text, 4, '0'),
|       concat_ws(E'\t', 'mapping', c.cfgname, t.alias, m.mapseqno, d.dictname)
|     FROM pg_ts_config_map m JOIN pg_ts_config c ON c.oid = m.mapcfg JOIN pg_ts_dict d ON d.oid = m.mapdict
|     JOIN ts_token_type(c.cfgparser) t ON t.tokid = m.maptokentype
| ) x ORDER BY key
< result
< column "key" "TEXT"
< column "line" "TEXT"
< row
: string
| 1 default
: string
| parser	default	prsd_start	prsd_nexttoken	prsd_end	prsd_headline	prsd_lextype	pinned
< row
: string
| 2 default 0001
: string
| token	default	1	asciiword
< row
: string
| 2 default 0002
: string
| token	default	2	word
< row
: string
| 2 default 0003
: string
| token	default	3	numword
< row
: string
| 2 default 0004
: string
| token	default	4	email
< row
: string
| 2 default 0005
: string
| token	default	5	url
< row
: string
| 2 default 0006
: string
| token	default	6	host
< row
: string
| 2 default 0007
: string
| token	default	7	sfloat
< row
: string
| 2 default 0008
: string
| token	default	8	version
< row
: string
| 2 default 0009
: string
| token	default	9	hword_numpart
< row
: string
| 2 default 0010
: string
| token	default	10	hword_part
< row
: string
| 2 default 0011
: string
| token	default	11	hword_asciipart
< row
: string
| 2 default 0012
: string
| token	default	12	blank
< row
: string
| 2 default 0013
: string
| token	default	13	tag
< row
: string
| 2 default 0014
: string
| token	default	14	protocol
< row
: string
| 2 default 0015
: string
| token	default	15	numhword
< row
: string
| 2 default 0016
: string
| token	default	16	asciihword
< row
: string
| 2 default 0017
: string
| token	default	17	hword
< row
: string
| 2 default 0018
: string
| token	default	18	url_path
< row
: string
| 2 default 0019
: string
| token	default	19	file
< row
: string
| 2 default 0020
: string
| token	default	20	float
< row
: string
| 2 default 0021
: string
| token	default	21	int
< row
: string
| 2 default 0022
: string
| token	default	22	uint
< row
: string
| 2 default 0023
: string
| token	default	23	entity
< row
: string
| 3 ispell
: string
| template	ispell	dispell_init	dispell_lexize	pinned
< row
: string
| 3 simple
: string
| template	simple	dsimple_init	dsimple_lexize	pinned
< row
: string
| 3 snowball
: string
| template	snowball	dsnowball_init	dsnowball_lexize	
< row
: string
| 3 synonym
: string
| template	synonym	dsynonym_init	dsynonym_lexize	pinned
< row
: string
| 3 thesaurus
: string
| template	thesaurus	thesaurus_init	thesaurus_lexize	pinned
< row
: string
| 4 arabic_stem
: string
| dictionary	arabic_stem	snowball	language = 'arabic'	
< row
: string
| 4 danish_stem
: string
| dictionary	danish_stem	snowball	language = 'danish', stopwords = 'danish'	
< row
: string
| 4 dutch_stem
: string
| dictionary	dutch_stem	snowball	language = 'dutch', stopwords = 'dutch'	
< row
: string
| 4 english_stem
: string
| dictionary	english_stem	snowball	language = 'english', stopwords = 'english'	
< row
: string
| 4 finnish_stem
: string
| dictionary	finnish_stem	snowball	language = 'finnish', stopwords = 'finnish'	
< row
: string
| 4 french_stem
: string
| dictionary	french_stem	snowball	language = 'french', stopwords = 'french'	
< row
: string
| 4 german_stem
: string
| dictionary	german_stem	snowball	language = 'german', stopwords = 'german'	
< row
: string
| 4 hungarian_stem
: string
| dictionary	hungarian_stem	snowball	language = 'hungarian', stopwords = 'hungarian'	
< row
: string
| 4 indonesian_stem
: string
| dictionary	indonesian_stem	snowball	language = 'indonesian'	
< row
: string
| 4 irish_stem
: string
| dictionary	irish_stem	snowball	language = 'irish'	
< row
: string
| 4 italian_stem
: string
| dictionary	italian_stem	snowball	language = 'italian', stopwords = 'italian'	
< row
: string
| 4 lithuanian_stem
: string
| dictionary	lithuanian_stem	snowball	language = 'lithuanian'	
< row
: string
| 4 nepali_stem
: string
| dictionary	nepali_stem	snowball	language = 'nepali', stopwords = 'nepali'	
< row
: string
| 4 norwegian_stem
: string
| dictionary	norwegian_stem	snowball	language = 'norwegian', stopwords = 'norwegian'	
< row
: string
| 4 portuguese_stem
: string
| dictionary	portuguese_stem	snowball	language = 'portuguese', stopwords = 'portuguese'	
< row
: string
| 4 romanian_stem
: string
| dictionary	romanian_stem	snowball	language = 'romanian'	
< row
: string
| 4 russian_stem
: string
| dictionary	russian_stem	snowball	language = 'russian', stopwords = 'russian'	
< row
: string
| 4 simple
: string
| dictionary	simple	simple		pinned
< row
: string
| 4 spanish_stem
: string
| dictionary	spanish_stem	snowball	language = 'spanish', stopwords = 'spanish'	
< row
: string
| 4 swedish_stem
: string
| dictionary	swedish_stem	snowball	language = 'swedish', stopwords = 'swedish'	
< row
: string
| 4 tamil_stem
: string
| dictionary	tamil_stem	snowball	language = 'tamil'	
< row
: string
| 4 turkish_stem
: string
| dictionary	turkish_stem	snowball	language = 'turkish', stopwords = 'turkish'	
< row
: string
| 5 arabic
: string
| configuration	arabic	default	
< row
: string
| 5 danish
: string
| configuration	danish	default	
< row
: string
| 5 dutch
: string
| configuration	dutch	default	
< row
: string
| 5 english
: string
| configuration	english	default	
< row
: string
| 5 finnish
: string
| configuration	finnish	default	
< row
: string
| 5 french
: string
| configuration	french	default	
< row
: string
| 5 german
: string
| configuration	german	default	
< row
: string
| 5 hungarian
: string
| configuration	hungarian	default	
< row
: string
| 5 indonesian
: string
| configuration	indonesian	default	
< row
: string
| 5 irish
: string
| configuration	irish	default	
< row
: string
| 5 italian
: string
| configuration	italian	default	
< row
: string
| 5 lithuanian
: string
| configuration	lithuanian	default	
< row
: string
| 5 nepali
: string
| configuration	nepali	default	
< row
: string
| 5 norwegian
: string
| configuration	norwegian	default	
< row
: string
| 5 portuguese
: string
| configuration	portuguese	default	
< row
: string
| 5 romanian
: string
| configuration	romanian	default	
< row
: string
| 5 russian
: string
| configuration	russian	default	
< row
: string
| 5 simple
: string
| configuration	simple	default	pinned
< row
: string
| 5 spanish
: string
| configuration	spanish	default	
< row
: string
| 5 swedish
: string
| configuration	swedish	default	
< row
: string
| 5 tamil
: string
| configuration	tamil	default	
< row
: string
| 5 turkish
: string
| configuration	turkish	default	
< row
: string
| 6 arabic 0001 0001
: string
| mapping	arabic	asciiword	1	arabic_stem
< row
: string
| 6 arabic 0002 0001
: string
| mapping	arabic	word	1	arabic_stem
< row
: string
| 6 arabic 0003 0001
: string
| mapping	arabic	numword	1	simple
< row
: string
| 6 arabic 0004 0001
: string
| mapping	arabic	email	1	simple
< row
: string
| 6 arabic 0005 0001
: string
| mapping	arabic	url	1	simple
< row
: string
| 6 arabic 0006 0001
: string
| mapping	arabic	host	1	simple
< row
: string
| 6 arabic 0007 0001
: string
| mapping	arabic	sfloat	1	simple
< row
: string
| 6 arabic 0008 0001
: string
| mapping	arabic	version	1	simple
< row
: string
| 6 arabic 0009 0001
: string
| mapping	arabic	hword_numpart	1	simple
< row
: string
| 6 arabic 0010 0001
: string
| mapping	arabic	hword_part	1	arabic_stem
< row
: string
| 6 arabic 0011 0001
: string
| mapping	arabic	hword_asciipart	1	arabic_stem
< row
: string
| 6 arabic 0015 0001
: string
| mapping	arabic	numhword	1	simple
< row
: string
| 6 arabic 0016 0001
: string
| mapping	arabic	asciihword	1	arabic_stem
< row
: string
| 6 arabic 0017 0001
: string
| mapping	arabic	hword	1	arabic_stem
< row
: string
| 6 arabic 0018 0001
: string
| mapping	arabic	url_path	1	simple
< row
: string
| 6 arabic 0019 0001
: string
| mapping	arabic	file	1	simple
< row
: string
| 6 arabic 0020 0001
: string
| mapping	arabic	float	1	simple
< row
: string
| 6 arabic 0021 0001
: string
| mapping	arabic	int	1	simple
< row
: string
| 6 arabic 0022 0001
: string
| mapping	arabic	uint	1	simple
< row
: string
| 6 danish 0001 0001
: string
| mapping	danish	asciiword	1	danish_stem
< row
: string
| 6 danish 0002 0001
: string
| mapping	danish	word	1	danish_stem
< row
: string
| 6 danish 0003 0001
: string
| mapping	danish	numword	1	simple
< row
: string
| 6 danish 0004 0001
: string
| mapping	danish	email	1	simple
< row
: string
| 6 danish 0005 0001
: string
| mapping	danish	url	1	simple
< row
: string
| 6 danish 0006 0001
: string
| mapping	danish	host	1	simple
< row
: string
| 6 danish 0007 0001
: string
| mapping	danish	sfloat	1	simple
< row
: string
| 6 danish 0008 0001
: string
| mapping	danish	version	1	simple
< row
: string
| 6 danish 0009 0001
: string
| mapping	danish	hword_numpart	1	simple
< row
: string
| 6 danish 0010 0001
: string
| mapping	danish	hword_part	1	danish_stem
< row
: string
| 6 danish 0011 0001
: string
| mapping	danish	hword_asciipart	1	danish_stem
< row
: string
| 6 danish 0015 0001
: string
| mapping	danish	numhword	1	simple
< row
: string
| 6 danish 0016 0001
: string
| mapping	danish	asciihword	1	danish_stem
< row
: string
| 6 danish 0017 0001
: string
| mapping	danish	hword	1	danish_stem
< row
: string
| 6 danish 0018 0001
: string
| mapping	danish	url_path	1	simple
< row
: string
| 6 danish 0019 0001
: string
| mapping	danish	file	1	simple
< row
: string
| 6 danish 0020 0001
: string
| mapping	danish	float	1	simple
< row
: string
| 6 danish 0021 0001
: string
| mapping	danish	int	1	simple
< row
: string
| 6 danish 0022 0001
: string
| mapping	danish	uint	1	simple
< row
: string
| 6 dutch 0001 0001
: string
| mapping	dutch	asciiword	1	dutch_stem
< row
: string
| 6 dutch 0002 0001
: string
| mapping	dutch	word	1	dutch_stem
< row
: string
| 6 dutch 0003 0001
: string
| mapping	dutch	numword	1	simple
< row
: string
| 6 dutch 0004 0001
: string
| mapping	dutch	email	1	simple
< row
: string
| 6 dutch 0005 0001
: string
| mapping	dutch	url	1	simple
< row
: string
| 6 dutch 0006 0001
: string
| mapping	dutch	host	1	simple
< row
: string
| 6 dutch 0007 0001
: string
| mapping	dutch	sfloat	1	simple
< row
: string
| 6 dutch 0008 0001
: string
| mapping	dutch	version	1	simple
< row
: string
| 6 dutch 0009 0001
: string
| mapping	dutch	hword_numpart	1	simple
< row
: string
| 6 dutch 0010 0001
: string
| mapping	dutch	hword_part	1	dutch_stem
< row
: string
| 6 dutch 0011 0001
: string
| mapping	dutch	hword_asciipart	1	dutch_stem
< row
: string
| 6 dutch 0015 0001
: string
| mapping	dutch	numhword	1	simple
< row
: string
| 6 dutch 0016 0001
: string
| mapping	dutch	asciihword	1	dutch_stem
< row
: string
| 6 dutch 0017 0001
: string
| mapping	dutch	hword	1	dutch_stem
< row
: string
| 6 dutch 0018 0001
: string
| mapping	dutch	url_path	1	simple
< row
: string
| 6 dutch 0019 0001
: string
| mapping	dutch	file	1	simple
< row
: string
| 6 dutch 0020 0001
: string
| mapping	dutch	float	1	simple
< row
: string
| 6 dutch 0021 0001
: string
| mapping	dutch	int	1	simple
< row
: string
| 6 dutch 0022 0001
: string
| mapping	dutch	uint	1	simple
< row
: string
| 6 english 0001 0001
: string
| mapping	english	asciiword	1	english_stem
< row
: string
| 6 english 0002 0001
: string
| mapping	english	word	1	english_stem
< row
: string
| 6 english 0003 0001
: string
| mapping	english	numword	1	simple
< row
: string
| 6 english 0004 0001
: string
| mapping	english	email	1	simple
< row
: string
| 6 english 0005 0001
: string
| mapping	english	url	1	simple
< row
: string
| 6 english 0006 0001
: string
| mapping	english	host	1	simple
< row
: string
| 6 english 0007 0001
: string
| mapping	english	sfloat	1	simple
< row
: string
| 6 english 0008 0001
: string
| mapping	english	version	1	simple
< row
: string
| 6 english 0009 0001
: string
| mapping	english	hword_numpart	1	simple
< row
: string
| 6 english 0010 0001
: string
| mapping	english	hword_part	1	english_stem
< row
: string
| 6 english 0011 0001
: string
| mapping	english	hword_asciipart	1	english_stem
< row
: string
| 6 english 0015 0001
: string
| mapping	english	numhword	1	simple
< row
: string
| 6 english 0016 0001
: string
| mapping	english	asciihword	1	english_stem
< row
: string
| 6 english 0017 0001
: string
| mapping	english	hword	1	english_stem
< row
: string
| 6 english 0018 0001
: string
| mapping	english	url_path	1	simple
< row
: string
| 6 english 0019 0001
: string
| mapping	english	file	1	simple
< row
: string
| 6 english 0020 0001
: string
| mapping	english	float	1	simple
< row
: string
| 6 english 0021 0001
: string
| mapping	english	int	1	simple
< row
: string
| 6 english 0022 0001
: string
| mapping	english	uint	1	simple
< row
: string
| 6 finnish 0001 0001
: string
| mapping	finnish	asciiword	1	finnish_stem
< row
: string
| 6 finnish 0002 0001
: string
| mapping	finnish	word	1	finnish_stem
< row
: string
| 6 finnish 0003 0001
: string
| mapping	finnish	numword	1	simple
< row
: string
| 6 finnish 0004 0001
: string
| mapping	finnish	email	1	simple
< row
: string
| 6 finnish 0005 0001
: string
| mapping	finnish	url	1	simple
< row
: string
| 6 finnish 0006 0001
: string
| mapping	finnish	host	1	simple
< row
: string
| 6 finnish 0007 0001
: string
| mapping	finnish	sfloat	1	simple
< row
: string
| 6 finnish 0008 0001
: string
| mapping	finnish	version	1	simple
< row
: string
| 6 finnish 0009 0001
: string
| mapping	finnish	hword_numpart	1	simple
< row
: string
| 6 finnish 0010 0001
: string
| mapping	finnish	hword_part	1	finnish_stem
< row
: string
| 6 finnish 0011 0001
: string
| mapping	finnish	hword_asciipart	1	finnish_stem
< row
: string
| 6 finnish 0015 0001
: string
| mapping	finnish	numhword	1	simple
< row
: string
| 6 finnish 0016 0001
: string
| mapping	finnish	asciihword	1	finnish_stem
< row
: string
| 6 finnish 0017 0001
: string
| mapping	finnish	hword	1	finnish_stem
< row
: string
| 6 finnish 0018 0001
: string
| mapping	finnish	url_path	1	simple
< row
: string
| 6 finnish 0019 0001
: string
| mapping	finnish	file	1	simple
< row
: string
| 6 finnish 0020 0001
: string
| mapping	finnish	float	1	simple
< row
: string
| 6 finnish 0021 0001
: string
| mapping	finnish	int	1	simple
< row
: string
| 6 finnish 0022 0001
: string
| mapping	finnish	uint	1	simple
< row
: string
| 6 french 0001 0001
: string
| mapping	french	asciiword	1	french_stem
< row
: string
| 6 french 0002 0001
: string
| mapping	french	word	1	french_stem
< row
: string
| 6 french 0003 0001
: string
| mapping	french	numword	1	simple
< row
: string
| 6 french 0004 0001
: string
| mapping	french	email	1	simple
< row
: string
| 6 french 0005 0001
: string
| mapping	french	url	1	simple
< row
: string
| 6 french 0006 0001
: string
| mapping	french	host	1	simple
< row
: string
| 6 french 0007 0001
: string
| mapping	french	sfloat	1	simple
< row
: string
| 6 french 0008 0001
: string
| mapping	french	version	1	simple
< row
: string
| 6 french 0009 0001
: string
| mapping	french	hword_numpart	1	simple
< row
: string
| 6 french 0010 0001
: string
| mapping	french	hword_part	1	french_stem
< row
: string
| 6 french 0011 0001
: string
| mapping	french	hword_asciipart	1	french_stem
< row
: string
| 6 french 0015 0001
: string
| mapping	french	numhword	1	simple
< row
: string
| 6 french 0016 0001
: string
| mapping	french	asciihword	1	french_stem
< row
: string
| 6 french 0017 0001
: string
| mapping	french	hword	1	french_stem
< row
: string
| 6 french 0018 0001
: string
| mapping	french	url_path	1	simple
< row
: string
| 6 french 0019 0001
: string
| mapping	french	file	1	simple
< row
: string
| 6 french 0020 0001
: string
| mapping	french	float	1	simple
< row
: string
| 6 french 0021 0001
: string
| mapping	french	int	1	simple
< row
: string
| 6 french 0022 0001
: string
| mapping	french	uint	1	simple
< row
: string
| 6 german 0001 0001
: string
| mapping	german	asciiword	1	german_stem
< row
: string
| 6 german 0002 0001
: string
| mapping	german	word	1	german_stem
< row
: string
| 6 german 0003 0001
: string
| mapping	german	numword	1	simple
< row
: string
| 6 german 0004 0001
: string
| mapping	german	email	1	simple
< row
: string
| 6 german 0005 0001
: string
| mapping	german	url	1	simple
< row
: string
| 6 german 0006 0001
: string
| mapping	german	host	1	simple
< row
: string
| 6 german 0007 0001
: string
| mapping	german	sfloat	1	simple
< row
: string
| 6 german 0008 0001
: string
| mapping	german	version	1	simple
< row
: string
| 6 german 0009 0001
: string
| mapping	german	hword_numpart	1	simple
< row
: string
| 6 german 0010 0001
: string
| mapping	german	hword_part	1	german_stem
< row
: string
| 6 german 0011 0001
: string
| mapping	german	hword_asciipart	1	german_stem
< row
: string
| 6 german 0015 0001
: string
| mapping	german	numhword	1	simple
< row
: string
| 6 german 0016 0001
: string
| mapping	german	asciihword	1	german_stem
< row
: string
| 6 german 0017 0001
: string
| mapping	german	hword	1	german_stem
< row
: string
| 6 german 0018 0001
: string
| mapping	german	url_path	1	simple
< row
: string
| 6 german 0019 0001
: string
| mapping	german	file	1	simple
< row
: string
| 6 german 0020 0001
: string
| mapping	german	float	1	simple
< row
: string
| 6 german 0021 0001
: string
| mapping	german	int	1	simple
< row
: string
| 6 german 0022 0001
: string
| mapping	german	uint	1	simple
< row
: string
| 6 hungarian 0001 0001
: string
| mapping	hungarian	asciiword	1	hungarian_stem
< row
: string
| 6 hungarian 0002 0001
: string
| mapping	hungarian	word	1	hungarian_stem
< row
: string
| 6 hungarian 0003 0001
: string
| mapping	hungarian	numword	1	simple
< row
: string
| 6 hungarian 0004 0001
: string
| mapping	hungarian	email	1	simple
< row
: string
| 6 hungarian 0005 0001
: string
| mapping	hungarian	url	1	simple
< row
: string
| 6 hungarian 0006 0001
: string
| mapping	hungarian	host	1	simple
< row
: string
| 6 hungarian 0007 0001
: string
| mapping	hungarian	sfloat	1	simple
< row
: string
| 6 hungarian 0008 0001
: string
| mapping	hungarian	version	1	simple
< row
: string
| 6 hungarian 0009 0001
: string
| mapping	hungarian	hword_numpart	1	simple
< row
: string
| 6 hungarian 0010 0001
: string
| mapping	hungarian	hword_part	1	hungarian_stem
< row
: string
| 6 hungarian 0011 0001
: string
| mapping	hungarian	hword_asciipart	1	hungarian_stem
< row
: string
| 6 hungarian 0015 0001
: string
| mapping	hungarian	numhword	1	simple
< row
: string
| 6 hungarian 0016 0001
: string
| mapping	hungarian	asciihword	1	hungarian_stem
< row
: string
| 6 hungarian 0017 0001
: string
| mapping	hungarian	hword	1	hungarian_stem
< row
: string
| 6 hungarian 0018 0001
: string
| mapping	hungarian	url_path	1	simple
< row
: string
| 6 hungarian 0019 0001
: string
| mapping	hungarian	file	1	simple
< row
: string
| 6 hungarian 0020 0001
: string
| mapping	hungarian	float	1	simple
< row
: string
| 6 hungarian 0021 0001
: string
| mapping	hungarian	int	1	simple
< row
: string
| 6 hungarian 0022 0001
: string
| mapping	hungarian	uint	1	simple
< row
: string
| 6 indonesian 0001 0001
: string
| mapping	indonesian	asciiword	1	indonesian_stem
< row
: string
| 6 indonesian 0002 0001
: string
| mapping	indonesian	word	1	indonesian_stem
< row
: string
| 6 indonesian 0003 0001
: string
| mapping	indonesian	numword	1	simple
< row
: string
| 6 indonesian 0004 0001
: string
| mapping	indonesian	email	1	simple
< row
: string
| 6 indonesian 0005 0001
: string
| mapping	indonesian	url	1	simple
< row
: string
| 6 indonesian 0006 0001
: string
| mapping	indonesian	host	1	simple
< row
: string
| 6 indonesian 0007 0001
: string
| mapping	indonesian	sfloat	1	simple
< row
: string
| 6 indonesian 0008 0001
: string
| mapping	indonesian	version	1	simple
< row
: string
| 6 indonesian 0009 0001
: string
| mapping	indonesian	hword_numpart	1	simple
< row
: string
| 6 indonesian 0010 0001
: string
| mapping	indonesian	hword_part	1	indonesian_stem
< row
: string
| 6 indonesian 0011 0001
: string
| mapping	indonesian	hword_asciipart	1	indonesian_stem
< row
: string
| 6 indonesian 0015 0001
: string
| mapping	indonesian	numhword	1	simple
< row
: string
| 6 indonesian 0016 0001
: string
| mapping	indonesian	asciihword	1	indonesian_stem
< row
: string
| 6 indonesian 0017 0001
: string
| mapping	indonesian	hword	1	indonesian_stem
< row
: string
| 6 indonesian 0018 0001
: string
| mapping	indonesian	url_path	1	simple
< row
: string
| 6 indonesian 0019 0001
: string
| mapping	indonesian	file	1	simple
< row
: string
| 6 indonesian 0020 0001
: string
| mapping	indonesian	float	1	simple
< row
: string
| 6 indonesian 0021 0001
: string
| mapping	indonesian	int	1	simple
< row
: string
| 6 indonesian 0022 0001
: string
| mapping	indonesian	uint	1	simple
< row
: string
| 6 irish 0001 0001
: string
| mapping	irish	asciiword	1	irish_stem
< row
: string
| 6 irish 0002 0001
: string
| mapping	irish	word	1	irish_stem
< row
: string
| 6 irish 0003 0001
: string
| mapping	irish	numword	1	simple
< row
: string
| 6 irish 0004 0001
: string
| mapping	irish	email	1	simple
< row
: string
| 6 irish 0005 0001
: string
| mapping	irish	url	1	simple
< row
: string
| 6 irish 0006 0001
: string
| mapping	irish	host	1	simple
< row
: string
| 6 irish 0007 0001
: string
| mapping	irish	sfloat	1	simple
< row
: string
| 6 irish 0008 0001
: string
| mapping	irish	version	1	simple
< row
: string
| 6 irish 0009 0001
: string
| mapping	irish	hword_numpart	1	simple
< row
: string
| 6 irish 0010 0001
: string
| mapping	irish	hword_part	1	irish_stem
< row
: string
| 6 irish 0011 0001
: string
| mapping	irish	hword_asciipart	1	irish_stem
< row
: string
| 6 irish 0015 0001
: string
| mapping	irish	numhword	1	simple
< row
: string
| 6 irish 0016 0001
: string
| mapping	irish	asciihword	1	irish_stem
< row
: string
| 6 irish 0017 0001
: string
| mapping	irish	hword	1	irish_stem
< row
: string
| 6 irish 0018 0001
: string
| mapping	irish	url_path	1	simple
< row
: string
| 6 irish 0019 0001
: string
| mapping	irish	file	1	simple
< row
: string
| 6 irish 0020 0001
: string
| mapping	irish	float	1	simple
< row
: string
| 6 irish 0021 0001
: string
| mapping	irish	int	1	simple
< row
: string
| 6 irish 0022 0001
: string
| mapping	irish	uint	1	simple
< row
: string
| 6 italian 0001 0001
: string
| mapping	italian	asciiword	1	italian_stem
< row
: string
| 6 italian 0002 0001
: string
| mapping	italian	word	1	italian_stem
< row
: string
| 6 italian 0003 0001
: string
| mapping	italian	numword	1	simple
< row
: string
| 6 italian 0004 0001
: string
| mapping	italian	email	1	simple
< row
: string
| 6 italian 0005 0001
: string
| mapping	italian	url	1	simple
< row
: string
| 6 italian 0006 0001
: string
| mapping	italian	host	1	simple
< row
: string
| 6 italian 0007 0001
: string
| mapping	italian	sfloat	1	simple
< row
: string
| 6 italian 0008 0001
: string
| mapping	italian	version	1	simple
< row
: string
| 6 italian 0009 0001
: string
| mapping	italian	hword_numpart	1	simple
< row
: string
| 6 italian 0010 0001
: string
| mapping	italian	hword_part	1	italian_stem
< row
: string
| 6 italian 0011 0001
: string
| mapping	italian	hword_asciipart	1	italian_stem
< row
: string
| 6 italian 0015 0001
: string
| mapping	italian	numhword	1	simple
< row
: string
| 6 italian 0016 0001
: string
| mapping	italian	asciihword	1	italian_stem
< row
: string
| 6 italian 0017 0001
: string
| mapping	italian	hword	1	italian_stem
< row
: string
| 6 italian 0018 0001
: string
| mapping	italian	url_path	1	simple
< row
: string
| 6 italian 0019 0001
: string
| mapping	italian	file	1	simple
< row
: string
| 6 italian 0020 0001
: string
| mapping	italian	float	1	simple
< row
: string
| 6 italian 0021 0001
: string
| mapping	italian	int	1	simple
< row
: string
| 6 italian 0022 0001
: string
| mapping	italian	uint	1	simple
< row
: string
| 6 lithuanian 0001 0001
: string
| mapping	lithuanian	asciiword	1	lithuanian_stem
< row
: string
| 6 lithuanian 0002 0001
: string
| mapping	lithuanian	word	1	lithuanian_stem
< row
: string
| 6 lithuanian 0003 0001
: string
| mapping	lithuanian	numword	1	simple
< row
: string
| 6 lithuanian 0004 0001
: string
| mapping	lithuanian	email	1	simple
< row
: string
| 6 lithuanian 0005 0001
: string
| mapping	lithuanian	url	1	simple
< row
: string
| 6 lithuanian 0006 0001
: string
| mapping	lithuanian	host	1	simple
< row
: string
| 6 lithuanian 0007 0001
: string
| mapping	lithuanian	sfloat	1	simple
< row
: string
| 6 lithuanian 0008 0001
: string
| mapping	lithuanian	version	1	simple
< row
: string
| 6 lithuanian 0009 0001
: string
| mapping	lithuanian	hword_numpart	1	simple
< row
: string
| 6 lithuanian 0010 0001
: string
| mapping	lithuanian	hword_part	1	lithuanian_stem
< row
: string
| 6 lithuanian 0011 0001
: string
| mapping	lithuanian	hword_asciipart	1	lithuanian_stem
< row
: string
| 6 lithuanian 0015 0001
: string
| mapping	lithuanian	numhword	1	simple
< row
: string
| 6 lithuanian 0016 0001
: string
| mapping	lithuanian	asciihword	1	lithuanian_stem
< row
: string
| 6 lithuanian 0017 0001
: string
| mapping	lithuanian	hword	1	lithuanian_stem
< row
: string
| 6 lithuanian 0018 0001
: string
| mapping	lithuanian	url_path	1	simple
< row
: string
| 6 lithuanian 0019 0001
: string
| mapping	lithuanian	file	1	simple
< row
: string
| 6 lithuanian 0020 0001
: string
| mapping	lithuanian	float	1	simple
< row
: string
| 6 lithuanian 0021 0001
: string
| mapping	lithuanian	int	1	simple
< row
: string
| 6 lithuanian 0022 0001
: string
| mapping	lithuanian	uint	1	simple
< row
: string
| 6 nepali 0001 0001
: string
| mapping	nepali	asciiword	1	nepali_stem
< row
: string
| 6 nepali 0002 0001
: string
| mapping	nepali	word	1	nepali_stem
< row
: string
| 6 nepali 0003 0001
: string
| mapping	nepali	numword	1	simple
< row
: string
| 6 nepali 0004 0001
: string
| mapping	nepali	email	1	simple
< row
: string
| 6 nepali 0005 0001
: string
| mapping	nepali	url	1	simple
< row
: string
| 6 nepali 0006 0001
: string
| mapping	nepali	host	1	simple
< row
: string
| 6 nepali 0007 0001
: string
| mapping	nepali	sfloat	1	simple
< row
: string
| 6 nepali 0008 0001
: string
| mapping	nepali	version	1	simple
< row
: string
| 6 nepali 0009 0001
: string
| mapping	nepali	hword_numpart	1	simple
< row
: string
| 6 nepali 0010 0001
: string
| mapping	nepali	hword_part	1	nepali_stem
< row
: string
| 6 nepali 0011 0001
: string
| mapping	nepali	hword_asciipart	1	nepali_stem
< row
: string
| 6 nepali 0015 0001
: string
| mapping	nepali	numhword	1	simple
< row
: string
| 6 nepali 0016 0001
: string
| mapping	nepali	asciihword	1	nepali_stem
< row
: string
| 6 nepali 0017 0001
: string
| mapping	nepali	hword	1	nepali_stem
< row
: string
| 6 nepali 0018 0001
: string
| mapping	nepali	url_path	1	simple
< row
: string
| 6 nepali 0019 0001
: string
| mapping	nepali	file	1	simple
< row
: string
| 6 nepali 0020 0001
: string
| mapping	nepali	float	1	simple
< row
: string
| 6 nepali 0021 0001
: string
| mapping	nepali	int	1	simple
< row
: string
| 6 nepali 0022 0001
: string
| mapping	nepali	uint	1	simple
< row
: string
| 6 norwegian 0001 0001
: string
| mapping	norwegian	asciiword	1	norwegian_stem
< row
: string
| 6 norwegian 0002 0001
: string
| mapping	norwegian	word	1	norwegian_stem
< row
: string
| 6 norwegian 0003 0001
: string
| mapping	norwegian	numword	1	simple
< row
: string
| 6 norwegian 0004 0001
: string
| mapping	norwegian	email	1	simple
< row
: string
| 6 norwegian 0005 0001
: string
| mapping	norwegian	url	1	simple
< row
: string
| 6 norwegian 0006 0001
: string
| mapping	norwegian	host	1	simple
< row
: string
| 6 norwegian 0007 0001
: string
| mapping	norwegian	sfloat	1	simple
< row
: string
| 6 norwegian 0008 0001
: string
| mapping	norwegian	version	1	simple
< row
: string
| 6 norwegian 0009 0001
: string
| mapping	norwegian	hword_numpart	1	simple
< row
: string
| 6 norwegian 0010 0001
: string
| mapping	norwegian	hword_part	1	norwegian_stem
< row
: string
| 6 norwegian 0011 0001
: string
| mapping	norwegian	hword_asciipart	1	norwegian_stem
< row
: string
| 6 norwegian 0015 0001
: string
| mapping	norwegian	numhword	1	simple
< row
: string
| 6 norwegian 0016 0001
: string
| mapping	norwegian	asciihword	1	norwegian_stem
< row
: string
| 6 norwegian 0017 0001
: string
| mapping	norwegian	hword	1	norwegian_stem
< row
: string
| 6 norwegian 0018 0001
: string
| mapping	norwegian	url_path	1	simple
< row
: string
| 6 norwegian 0019 0001
: string
| mapping	norwegian	file	1	simple
< row
: string
| 6 norwegian 0020 0001
: string
| mapping	norwegian	float	1	simple
< row
: string
| 6 norwegian 0021 0001
: string
| mapping	norwegian	int	1	simple
< row
: string
| 6 norwegian 0022 0001
: string
| mapping	norwegian	uint	1	simple
< row
: string
| 6 portuguese 0001 0001
: string
| mapping	portuguese	asciiword	1	portuguese_stem
< row
: string
| 6 portuguese 0002 0001
: string
| mapping	portuguese	word	1	portuguese_stem
< row
: string
| 6 portuguese 0003 0001
: string
| mapping	portuguese	numword	1	simple
< row
: string
| 6 portuguese 0004 0001
: string
| mapping	portuguese	email	1	simple
< row
: string
| 6 portuguese 0005 0001
: string
| mapping	portuguese	url	1	simple
< row
: string
| 6 portuguese 0006 0001
: string
| mapping	portuguese	host	1	simple
< row
: string
| 6 portuguese 0007 0001
: string
| mapping	portuguese	sfloat	1	simple
< row
: string
| 6 portuguese 0008 0001
: string
| mapping	portuguese	version	1	simple
< row
: string
| 6 portuguese 0009 0001
: string
| mapping	portuguese	hword_numpart	1	simple
< row
: string
| 6 portuguese 0010 0001
: string
| mapping	portuguese	hword_part	1	portuguese_stem
< row
: string
| 6 portuguese 0011 0001
: string
| mapping	portuguese	hword_asciipart	1	portuguese_stem
< row
: string
| 6 portuguese 0015 0001
: string
| mapping	portuguese	numhword	1	simple
< row
: string
| 6 portuguese 0016 0001
: string
| mapping	portuguese	asciihword	1	portuguese_stem
< row
: string
| 6 portuguese 0017 0001
: string
| mapping	portuguese	hword	1	portuguese_stem
< row
: string
| 6 portuguese 0018 0001
: string
| mapping	portuguese	url_path	1	simple
< row
: string
| 6 portuguese 0019 0001
: string
| mapping	portuguese	file	1	simple
< row
: string
| 6 portuguese 0020 0001
: string
| mapping	portuguese	float	1	simple
< row
: string
| 6 portuguese 0021 0001
: string
| mapping	portuguese	int	1	simple
< row
: string
| 6 portuguese 0022 0001
: string
| mapping	portuguese	uint	1	simple
< row
: string
| 6 romanian 0001 0001
: string
| mapping	romanian	asciiword	1	romanian_stem
< row
: string
| 6 romanian 0002 0001
: string
| mapping	romanian	word	1	romanian_stem
< row
: string
| 6 romanian 0003 0001
: string
| mapping	romanian	numword	1	simple
< row
: string
| 6 romanian 0004 0001
: string
| mapping	romanian	email	1	simple
< row
: string
| 6 romanian 0005 0001
: string
| mapping	romanian	url	1	simple
< row
: string
| 6 romanian 0006 0001
: string
| mapping	romanian	host	1	simple
< row
: string
| 6 romanian 0007 0001
: string
| mapping	romanian	sfloat	1	simple
< row
: string
| 6 romanian 0008 0001
: string
| mapping	romanian	version	1	simple
< row
: string
| 6 romanian 0009 0001
: string
| mapping	romanian	hword_numpart	1	simple
< row
: string
| 6 romanian 0010 0001
: string
| mapping	romanian	hword_part	1	romanian_stem
< row
: string
| 6 romanian 0011 0001
: string
| mapping	romanian	hword_asciipart	1	romanian_stem
< row
: string
| 6 romanian 0015 0001
: string
| mapping	romanian	numhword	1	simple
< row
: string
| 6 romanian 0016 0001
: string
| mapping	romanian	asciihword	1	romanian_stem
< row
: string
| 6 romanian 0017 0001
: string
| mapping	romanian	hword	1	romanian_stem
< row
: string
| 6 romanian 0018 0001
: string
| mapping	romanian	url_path	1	simple
< row
: string
| 6 romanian 0019 0001
: string
| mapping	romanian	file	1	simple
< row
: string
| 6 romanian 0020 0001
: string
| mapping	romanian	float	1	simple
< row
: string
| 6 romanian 0021 0001
: string
| mapping	romanian	int	1	simple
< row
: string
| 6 romanian 0022 0001
: string
| mapping	romanian	uint	1	simple
< row
: string
| 6 russian 0001 0001
: string
| mapping	russian	asciiword	1	english_stem
< row
: string
| 6 russian 0002 0001
: string
| mapping	russian	word	1	russian_stem
< row
: string
| 6 russian 0003 0001
: string
| mapping	russian	numword	1	simple
< row
: string
| 6 russian 0004 0001
: string
| mapping	russian	email	1	simple
< row
: string
| 6 russian 0005 0001
: string
| mapping	russian	url	1	simple
< row
: string
| 6 russian 0006 0001
: string
| mapping	russian	host	1	simple
< row
: string
| 6 russian 0007 0001
: string
| mapping	russian	sfloat	1	simple
< row
: string
| 6 russian 0008 0001
: string
| mapping	russian	version	1	simple
< row
: string
| 6 russian 0009 0001
: string
| mapping	russian	hword_numpart	1	simple
< row
: string
| 6 russian 0010 0001
: string
| mapping	russian	hword_part	1	russian_stem
< row
: string
| 6 russian 0011 0001
: string
| mapping	russian	hword_asciipart	1	english_stem
< row
: string
| 6 russian 0015 0001
: string
| mapping	russian	numhword	1	simple
< row
: string
| 6 russian 0016 0001
: string
| mapping	russian	asciihword	1	english_stem
< row
: string
| 6 russian 0017 0001
: string
| mapping	russian	hword	1	russian_stem
< row
: string
| 6 russian 0018 0001
: string
| mapping	russian	url_path	1	simple
< row
: string
| 6 russian 0019 0001
: string
| mapping	russian	file	1	simple
< row
: string
| 6 russian 0020 0001
: string
| mapping	russian	float	1	simple
< row
: string
| 6 russian 0021 0001
: string
| mapping	russian	int	1	simple
< row
: string
| 6 russian 0022 0001
: string
| mapping	russian	uint	1	simple
< row
: string
| 6 simple 0001 0001
: string
| mapping	simple	asciiword	1	simple
< row
: string
| 6 simple 0002 0001
: string
| mapping	simple	word	1	simple
< row
: string
| 6 simple 0003 0001
: string
| mapping	simple	numword	1	simple
< row
: string
| 6 simple 0004 0001
: string
| mapping	simple	email	1	simple
< row
: string
| 6 simple 0005 0001
: string
| mapping	simple	url	1	simple
< row
: string
| 6 simple 0006 0001
: string
| mapping	simple	host	1	simple
< row
: string
| 6 simple 0007 0001
: string
| mapping	simple	sfloat	1	simple
< row
: string
| 6 simple 0008 0001
: string
| mapping	simple	version	1	simple
< row
: string
| 6 simple 0009 0001
: string
| mapping	simple	hword_numpart	1	simple
< row
: string
| 6 simple 0010 0001
: string
| mapping	simple	hword_part	1	simple
< row
: string
| 6 simple 0011 0001
: string
| mapping	simple	hword_asciipart	1	simple
< row
: string
| 6 simple 0015 0001
: string
| mapping	simple	numhword	1	simple
< row
: string
| 6 simple 0016 0001
: string
| mapping	simple	asciihword	1	simple
< row
: string
| 6 simple 0017 0001
: string
| mapping	simple	hword	1	simple
< row
: string
| 6 simple 0018 0001
: string
| mapping	simple	url_path	1	simple
< row
: string
| 6 simple 0019 0001
: string
| mapping	simple	file	1	simple
< row
: string
| 6 simple 0020 0001
: string
| mapping	simple	float	1	simple
< row
: string
| 6 simple 0021 0001
: string
| mapping	simple	int	1	simple
< row
: string
| 6 simple 0022 0001
: string
| mapping	simple	uint	1	simple
< row
: string
| 6 spanish 0001 0001
: string
| mapping	spanish	asciiword	1	spanish_stem
< row
: string
| 6 spanish 0002 0001
: string
| mapping	spanish	word	1	spanish_stem
< row
: string
| 6 spanish 0003 0001
: string
| mapping	spanish	numword	1	simple
< row
: string
| 6 spanish 0004 0001
: string
| mapping	spanish	email	1	simple
< row
: string
| 6 spanish 0005 0001
: string
| mapping	spanish	url	1	simple
< row
: string
| 6 spanish 0006 0001
: string
| mapping	spanish	host	1	simple
< row
: string
| 6 spanish 0007 0001
: string
| mapping	spanish	sfloat	1	simple
< row
: string
| 6 spanish 0008 0001
: string
| mapping	spanish	version	1	simple
< row
: string
| 6 spanish 0009 0001
: string
| mapping	spanish	hword_numpart	1	simple
< row
: string
| 6 spanish 0010 0001
: string
| mapping	spanish	hword_part	1	spanish_stem
< row
: string
| 6 spanish 0011 0001
: string
| mapping	spanish	hword_asciipart	1	spanish_stem
< row
: string
| 6 spanish 0015 0001
: string
| mapping	spanish	numhword	1	simple
< row
: string
| 6 spanish 0016 0001
: string
| mapping	spanish	asciihword	1	spanish_stem
< row
: string
| 6 spanish 0017 0001
: string
| mapping	spanish	hword	1	spanish_stem
< row
: string
| 6 spanish 0018 0001
: string
| mapping	spanish	url_path	1	simple
< row
: string
| 6 spanish 0019 0001
: string
| mapping	spanish	file	1	simple
< row
: string
| 6 spanish 0020 0001
: string
| mapping	spanish	float	1	simple
< row
: string
| 6 spanish 0021 0001
: string
| mapping	spanish	int	1	simple
< row
: string
| 6 spanish 0022 0001
: string
| mapping	spanish	uint	1	simple
< row
: string
| 6 swedish 0001 0001
: string
| mapping	swedish	asciiword	1	swedish_stem
< row
: string
| 6 swedish 0002 0001
: string
| mapping	swedish	word	1	swedish_stem
< row
: string
| 6 swedish 0003 0001
: string
| mapping	swedish	numword	1	simple
< row
: string
| 6 swedish 0004 0001
: string
| mapping	swedish	email	1	simple
< row
: string
| 6 swedish 0005 0001
: string
| mapping	swedish	url	1	simple
< row
: string
| 6 swedish 0006 0001
: string
| mapping	swedish	host	1	simple
< row
: string
| 6 swedish 0007 0001
: string
| mapping	swedish	sfloat	1	simple
< row
: string
| 6 swedish 0008 0001
: string
| mapping	swedish	version	1	simple
< row
: string
| 6 swedish 0009 0001
: string
| mapping	swedish	hword_numpart	1	simple
< row
: string
| 6 swedish 0010 0001
: string
| mapping	swedish	hword_part	1	swedish_stem
< row
: string
| 6 swedish 0011 0001
: string
| mapping	swedish	hword_asciipart	1	swedish_stem
< row
: string
| 6 swedish 0015 0001
: string
| mapping	swedish	numhword	1	simple
< row
: string
| 6 swedish 0016 0001
: string
| mapping	swedish	asciihword	1	swedish_stem
< row
: string
| 6 swedish 0017 0001
: string
| mapping	swedish	hword	1	swedish_stem
< row
: string
| 6 swedish 0018 0001
: string
| mapping	swedish	url_path	1	simple
< row
: string
| 6 swedish 0019 0001
: string
| mapping	swedish	file	1	simple
< row
: string
| 6 swedish 0020 0001
: string
| mapping	swedish	float	1	simple
< row
: string
| 6 swedish 0021 0001
: string
| mapping	swedish	int	1	simple
< row
: string
| 6 swedish 0022 0001
: string
| mapping	swedish	uint	1	simple
< row
: string
| 6 tamil 0001 0001
: string
| mapping	tamil	asciiword	1	tamil_stem
< row
: string
| 6 tamil 0002 0001
: string
| mapping	tamil	word	1	tamil_stem
< row
: string
| 6 tamil 0003 0001
: string
| mapping	tamil	numword	1	simple
< row
: string
| 6 tamil 0004 0001
: string
| mapping	tamil	email	1	simple
< row
: string
| 6 tamil 0005 0001
: string
| mapping	tamil	url	1	simple
< row
: string
| 6 tamil 0006 0001
: string
| mapping	tamil	host	1	simple
< row
: string
| 6 tamil 0007 0001
: string
| mapping	tamil	sfloat	1	simple
< row
: string
| 6 tamil 0008 0001
: string
| mapping	tamil	version	1	simple
< row
: string
| 6 tamil 0009 0001
: string
| mapping	tamil	hword_numpart	1	simple
< row
: string
| 6 tamil 0010 0001
: string
| mapping	tamil	hword_part	1	tamil_stem
< row
: string
| 6 tamil 0011 0001
: string
| mapping	tamil	hword_asciipart	1	tamil_stem
< row
: string
| 6 tamil 0015 0001
: string
| mapping	tamil	numhword	1	simple
< row
: string
| 6 tamil 0016 0001
: string
| mapping	tamil	asciihword	1	tamil_stem
< row
: string
| 6 tamil 0017 0001
: string
| mapping	tamil	hword	1	tamil_stem
< row
: string
| 6 tamil 0018 0001
: string
| mapping	tamil	url_path	1	simple
< row
: string
| 6 tamil 0019 0001
: string
| mapping	tamil	file	1	simple
< row
: string
| 6 tamil 0020 0001
: string
| mapping	tamil	float	1	simple
< row
: string
| 6 tamil 0021 0001
: string
| mapping	tamil	int	1	simple
< row
: string
| 6 tamil 0022 0001
: string
| mapping	tamil	uint	1	simple
< row
: string
| 6 turkish 0001 0001
: string
| mapping	turkish	asciiword	1	turkish_stem
< row
: string
| 6 turkish 0002 0001
: string
| mapping	turkish	word	1	turkish_stem
< row
: string
| 6 turkish 0003 0001
: string
| mapping	turkish	numword	1	simple
< row
: string
| 6 turkish 0004 0001
: string
| mapping	turkish	email	1	simple
< row
: string
| 6 turkish 0005 0001
: string
| mapping	turkish	url	1	simple
< row
: string
| 6 turkish 0006 0001
: string
| mapping	turkish	host	1	simple
< row
: string
| 6 turkish 0007 0001
: string
| mapping	turkish	sfloat	1	simple
< row
: string
| 6 turkish 0008 0001
: string
| mapping	turkish	version	1	simple
< row
: string
| 6 turkish 0009 0001
: string
| mapping	turkish	hword_numpart	1	simple
< row
: string
| 6 turkish 0010 0001
: string
| mapping	turkish	hword_part	1	turkish_stem
< row
: string
| 6 turkish 0011 0001
: string
| mapping	turkish	hword_asciipart	1	turkish_stem
< row
: string
| 6 turkish 0015 0001
: string
| mapping	turkish	numhword	1	simple
< row
: string
| 6 turkish 0016 0001
: string
| mapping	turkish	asciihword	1	turkish_stem
< row
: string
| 6 turkish 0017 0001
: string
| mapping	turkish	hword	1	turkish_stem
< row
: string
| 6 turkish 0018 0001
: string
| mapping	turkish	url_path	1	simple
< row
: string
| 6 turkish 0019 0001
: string
| mapping	turkish	file	1	simple
< row
: string
| 6 turkish 0020 0001
: string
| mapping	turkish	float	1	simple
< row
: string
| 6 turkish 0021 0001
: string
| mapping	turkish	int	1	simple
< row
: string
| 6 turkish 0022 0001
: string
| mapping	turkish	uint	1	simple

== TestTextSearchBuiltins pg13#1
> query
| SELECT (SELECT count(*) FROM pg_ts_parser WHERE prsnamespace <> 'pg_catalog'::regnamespace)
|   + (SELECT count(*) FROM pg_ts_template WHERE tmplnamespace <> 'pg_catalog'::regnamespace)
|   + (SELECT count(*) FROM pg_ts_dict WHERE dictnamespace <> 'pg_catalog'::regnamespace)
|   + (SELECT count(*) FROM pg_ts_config WHERE cfgnamespace <> 'pg_catalog'::regnamespace)
< result
< column "?column?" "INT8"
< row
: int64 0
> query
| SELECT key, line FROM (
|   SELECT '1 ' || p.prsname AS key, concat_ws(E'\t', 'parser', p.prsname, p.prsstart::regproc, p.prstoken::regproc, p.prsend::regproc,
|       coalesce(nullif(p.prsheadline, 0)::regproc::text, ''), p.prslextype::regproc,
|       CASE WHEN CASE WHEN current_setting('server_version_num')::int >= 150000 THEN p.oid < 12000
|   ELSE EXISTS (SELECT 1 FROM pg_depend pd WHERE pd.deptype = 'p' AND pd.refclassid = 'pg_ts_parser'::regclass AND pd.refobjid = p.oid) END THEN 'pinned' ELSE '' END) AS line
|     FROM pg_ts_parser p
|   UNION ALL
|   SELECT '2 ' || p.prsname || ' ' || lpad(t.tokid::text, 4, '0'), concat_ws(E'\t', 'token', p.prsname, t.tokid, t.alias)
|     FROM pg_ts_parser p, ts_token_type(p.oid) t
|   UNION ALL
|   SELECT '3 ' || t.tmplname, concat_ws(E'\t', 'template', t.tmplname, coalesce(nullif(t.tmplinit, 0)::regproc::text, ''), t.tmpllexize::regproc,
|       CASE WHEN CASE WHEN current_setting('server_version_num')::int >= 150000 THEN t.oid < 12000
|   ELSE EXISTS (SELECT 1 FROM pg_depend pd WHERE pd.deptype = 'p' AND pd.refclassid = 'pg_ts_template'::regclass AND pd.refobjid = t.oid) END THEN 'pinned' ELSE '' END)
|     FROM pg_ts_template t
|   UNION ALL
|   SELECT '4 ' || d.dictname, concat_ws(E'\t', 'dictionary', d.dictname, t.tmplname, coalesce(d.dictinitoption, ''),
|       CASE WHEN CASE WHEN current_setting('server_version_num')::int >= 150000 THEN d.oid < 12000
|   ELSE EXISTS (SELECT 1 FROM pg_depend pd WHERE pd.deptype = 'p' AND pd.refclassid = 'pg_ts_dict'::regclass AND pd.refobjid = d.oid) END THEN 'pinned' ELSE '' END)
|     FROM pg_ts_dict d JOIN pg_ts_template t ON t.oid = d.dicttemplate
|   UNION ALL
|   SELECT '5 ' || c.cfgname, concat_ws(E'\t', 'configuration', c.cfgname, p.prsname,
|       CASE WHEN CASE WHEN current_setting('server_version_num')::int >= 150000 THEN c.oid < 12000
|   ELSE EXISTS (SELECT 1 FROM pg_depend pd WHERE pd.deptype = 'p' AND pd.refclassid = 'pg_ts_config'::regclass AND pd.refobjid = c.oid) END THEN 'pinned' ELSE '' END)
|     FROM pg_ts_config c JOIN pg_ts_parser p ON p.oid = c.cfgparser
|   UNION ALL
|   SELECT '6 ' || c.cfgname || ' ' || lpad(m.maptokentype::text, 4, '0') || ' ' || lpad(m.mapseqno::text, 4, '0'),
|       concat_ws(E'\t', 'mapping', c.cfgname, t.alias, m.mapseqno, d.dictname)
|     FROM pg_ts_config_map m JOIN pg_ts_config c ON c.oid = m.mapcfg JOIN pg_ts_dict d ON d.oid = m.mapdict
|     JOIN ts_token_type(c.cfgparser) t ON t.tokid = m.maptokentype
| ) x ORDER BY key
< result
< column "key" "TEXT"
< column "line" "TEXT"
< row
: string
| 1 default
: string
| parser	default	prsd_start	prsd_nexttoken	prsd_end	prsd_headline	prsd_lextype	pinned
< row
: string
| 2 default 0001
: string
| token	default	1	asciiword
< row
: string
| 2 default 0002
: string
| token	default	2	word
< row
: string
| 2 default 0003
: string
| token	default	3	numword
< row
: string
| 2 default 0004
: string
| token	default	4	email
< row
: string
| 2 default 0005
: string
| token	default	5	url
< row
: string
| 2 default 0006
: string
| token	default	6	host
< row
: string
| 2 default 0007
: string
| token	default	7	sfloat
< row
: string
| 2 default 0008
: string
| token	default	8	version
< row
: string
| 2 default 0009
: string
| token	default	9	hword_numpart
< row
: string
| 2 default 0010
: string
| token	default	10	hword_part
< row
: string
| 2 default 0011
: string
| token	default	11	hword_asciipart
< row
: string
| 2 default 0012
: string
| token	default	12	blank
< row
: string
| 2 default 0013
: string
| token	default	13	tag
< row
: string
| 2 default 0014
: string
| token	default	14	protocol
< row
: string
| 2 default 0015
: string
| token	default	15	numhword
< row
: string
| 2 default 0016
: string
| token	default	16	asciihword
< row
: string
| 2 default 0017
: string
| token	default	17	hword
< row
: string
| 2 default 0018
: string
| token	default	18	url_path
< row
: string
| 2 default 0019
: string
| token	default	19	file
< row
: string
| 2 default 0020
: string
| token	default	20	float
< row
: string
| 2 default 0021
: string
| token	default	21	int
< row
: string
| 2 default 0022
: string
| token	default	22	uint
< row
: string
| 2 default 0023
: string
| token	default	23	entity
< row
: string
| 3 ispell
: string
| template	ispell	dispell_init	dispell_lexize	pinned
< row
: string
| 3 simple
: string
| template	simple	dsimple_init	dsimple_lexize	pinned
< row
: string
| 3 snowball
: string
| template	snowball	dsnowball_init	dsnowball_lexize	
< row
: string
| 3 synonym
: string
| template	synonym	dsynonym_init	dsynonym_lexize	pinned
< row
: string
| 3 thesaurus
: string
| template	thesaurus	thesaurus_init	thesaurus_lexize	pinned
< row
: string
| 4 arabic_stem
: string
| dictionary	arabic_stem	snowball	language = 'arabic'	
< row
: string
| 4 danish_stem
: string
| dictionary	danish_stem	snowball	language = 'danish', stopwords = 'danish'	
< row
: string
| 4 dutch_stem
: string
| dictionary	dutch_stem	snowball	language = 'dutch', stopwords = 'dutch'	
< row
: string
| 4 english_stem
: string
| dictionary	english_stem	snowball	language = 'english', stopwords = 'english'	
< row
: string
| 4 finnish_stem
: string
| dictionary	finnish_stem	snowball	language = 'finnish', stopwords = 'finnish'	
< row
: string
| 4 french_stem
: string
| dictionary	french_stem	snowball	language = 'french', stopwords = 'french'	
< row
: string
| 4 german_stem
: string
| dictionary	german_stem	snowball	language = 'german', stopwords = 'german'	
< row
: string
| 4 greek_stem
: string
| dictionary	greek_stem	snowball	language = 'greek'	
< row
: string
| 4 hungarian_stem
: string
| dictionary	hungarian_stem	snowball	language = 'hungarian', stopwords = 'hungarian'	
< row
: string
| 4 indonesian_stem
: string
| dictionary	indonesian_stem	snowball	language = 'indonesian'	
< row
: string
| 4 irish_stem
: string
| dictionary	irish_stem	snowball	language = 'irish'	
< row
: string
| 4 italian_stem
: string
| dictionary	italian_stem	snowball	language = 'italian', stopwords = 'italian'	
< row
: string
| 4 lithuanian_stem
: string
| dictionary	lithuanian_stem	snowball	language = 'lithuanian'	
< row
: string
| 4 nepali_stem
: string
| dictionary	nepali_stem	snowball	language = 'nepali', stopwords = 'nepali'	
< row
: string
| 4 norwegian_stem
: string
| dictionary	norwegian_stem	snowball	language = 'norwegian', stopwords = 'norwegian'	
< row
: string
| 4 portuguese_stem
: string
| dictionary	portuguese_stem	snowball	language = 'portuguese', stopwords = 'portuguese'	
< row
: string
| 4 romanian_stem
: string
| dictionary	romanian_stem	snowball	language = 'romanian'	
< row
: string
| 4 russian_stem
: string
| dictionary	russian_stem	snowball	language = 'russian', stopwords = 'russian'	
< row
: string
| 4 simple
: string
| dictionary	simple	simple		pinned
< row
: string
| 4 spanish_stem
: string
| dictionary	spanish_stem	snowball	language = 'spanish', stopwords = 'spanish'	
< row
: string
| 4 swedish_stem
: string
| dictionary	swedish_stem	snowball	language = 'swedish', stopwords = 'swedish'	
< row
: string
| 4 tamil_stem
: string
| dictionary	tamil_stem	snowball	language = 'tamil'	
< row
: string
| 4 turkish_stem
: string
| dictionary	turkish_stem	snowball	language = 'turkish', stopwords = 'turkish'	
< row
: string
| 5 arabic
: string
| configuration	arabic	default	
< row
: string
| 5 danish
: string
| configuration	danish	default	
< row
: string
| 5 dutch
: string
| configuration	dutch	default	
< row
: string
| 5 english
: string
| configuration	english	default	
< row
: string
| 5 finnish
: string
| configuration	finnish	default	
< row
: string
| 5 french
: string
| configuration	french	default	
< row
: string
| 5 german
: string
| configuration	german	default	
< row
: string
| 5 greek
: string
| configuration	greek	default	
< row
: string
| 5 hungarian
: string
| configuration	hungarian	default	
< row
: string
| 5 indonesian
: string
| configuration	indonesian	default	
< row
: string
| 5 irish
: string
| configuration	irish	default	
< row
: string
| 5 italian
: string
| configuration	italian	default	
< row
: string
| 5 lithuanian
: string
| configuration	lithuanian	default	
< row
: string
| 5 nepali
: string
| configuration	nepali	default	
< row
: string
| 5 norwegian
: string
| configuration	norwegian	default	
< row
: string
| 5 portuguese
: string
| configuration	portuguese	default	
< row
: string
| 5 romanian
: string
| configuration	romanian	default	
< row
: string
| 5 russian
: string
| configuration	russian	default	
< row
: string
| 5 simple
: string
| configuration	simple	default	pinned
< row
: string
| 5 spanish
: string
| configuration	spanish	default	
< row
: string
| 5 swedish
: string
| configuration	swedish	default	
< row
: string
| 5 tamil
: string
| configuration	tamil	default	
< row
: string
| 5 turkish
: string
| configuration	turkish	default	
< row
: string
| 6 arabic 0001 0001
: string
| mapping	arabic	asciiword	1	arabic_stem
< row
: string
| 6 arabic 0002 0001
: string
| mapping	arabic	word	1	arabic_stem
< row
: string
| 6 arabic 0003 0001
: string
| mapping	arabic	numword	1	simple
< row
: string
| 6 arabic 0004 0001
: string
| mapping	arabic	email	1	simple
< row
: string
| 6 arabic 0005 0001
: string
| mapping	arabic	url	1	simple
< row
: string
| 6 arabic 0006 0001
: string
| mapping	arabic	host	1	simple
< row
: string
| 6 arabic 0007 0001
: string
| mapping	arabic	sfloat	1	simple
< row
: string
| 6 arabic 0008 0001
: string
| mapping	arabic	version	1	simple
< row
: string
| 6 arabic 0009 0001
: string
| mapping	arabic	hword_numpart	1	simple
< row
: string
| 6 arabic 0010 0001
: string
| mapping	arabic	hword_part	1	arabic_stem
< row
: string
| 6 arabic 0011 0001
: string
| mapping	arabic	hword_asciipart	1	arabic_stem
< row
: string
| 6 arabic 0015 0001
: string
| mapping	arabic	numhword	1	simple
< row
: string
| 6 arabic 0016 0001
: string
| mapping	arabic	asciihword	1	arabic_stem
< row
: string
| 6 arabic 0017 0001
: string
| mapping	arabic	hword	1	arabic_stem
< row
: string
| 6 arabic 0018 0001
: string
| mapping	arabic	url_path	1	simple
< row
: string
| 6 arabic 0019 0001
: string
| mapping	arabic	file	1	simple
< row
: string
| 6 arabic 0020 0001
: string
| mapping	arabic	float	1	simple
< row
: string
| 6 arabic 0021 0001
: string
| mapping	arabic	int	1	simple
< row
: string
| 6 arabic 0022 0001
: string
| mapping	arabic	uint	1	simple
< row
: string
| 6 danish 0001 0001
: string
| mapping	danish	asciiword	1	danish_stem
< row
: string
| 6 danish 0002 0001
: string
| mapping	danish	word	1	danish_stem
< row
: string
| 6 danish 0003 0001
: string
| mapping	danish	numword	1	simple
< row
: string
| 6 danish 0004 0001
: string
| mapping	danish	email	1	simple
< row
: string
| 6 danish 0005 0001
: string
| mapping	danish	url	1	simple
< row
: string
| 6 danish 0006 0001
: string
| mapping	danish	host	1	simple
< row
: string
| 6 danish 0007 0001
: string
| mapping	danish	sfloat	1	simple
< row
: string
| 6 danish 0008 0001
: string
| mapping	danish	version	1	simple
< row
: string
| 6 danish 0009 0001
: string
| mapping	danish	hword_numpart	1	simple
< row
: string
| 6 danish 0010 0001
: string
| mapping	danish	hword_part	1	danish_stem
< row
: string
| 6 danish 0011 0001
: string
| mapping	danish	hword_asciipart	1	danish_stem
< row
: string
| 6 danish 0015 0001
: string
| mapping	danish	numhword	1	simple
< row
: string
| 6 danish 0016 0001
: string
| mapping	danish	asciihword	1	danish_stem
< row
: string
| 6 danish 0017 0001
: string
| mapping	danish	hword	1	danish_stem
< row
: string
| 6 danish 0018 0001
: string
| mapping	danish	url_path	1	simple
< row
: string
| 6 danish 0019 0001
: string
| mapping	danish	file	1	simple
< row
: string
| 6 danish 0020 0001
: string
| mapping	danish	float	1	simple
< row
: string
| 6 danish 0021 0001
: string
| mapping	danish	int	1	simple
< row
: string
| 6 danish 0022 0001
: string
| mapping	danish	uint	1	simple
< row
: string
| 6 dutch 0001 0001
: string
| mapping	dutch	asciiword	1	dutch_stem
< row
: string
| 6 dutch 0002 0001
: string
| mapping	dutch	word	1	dutch_stem
< row
: string
| 6 dutch 0003 0001
: string
| mapping	dutch	numword	1	simple
< row
: string
| 6 dutch 0004 0001
: string
| mapping	dutch	email	1	simple
< row
: string
| 6 dutch 0005 0001
: string
| mapping	dutch	url	1	simple
< row
: string
| 6 dutch 0006 0001
: string
| mapping	dutch	host	1	simple
< row
: string
| 6 dutch 0007 0001
: string
| mapping	dutch	sfloat	1	simple
< row
: string
| 6 dutch 0008 0001
: string
| mapping	dutch	version	1	simple
< row
: string
| 6 dutch 0009 0001
: string
| mapping	dutch	hword_numpart	1	simple
< row
: string
| 6 dutch 0010 0001
: string
| mapping	dutch	hword_part	1	dutch_stem
< row
: string
| 6 dutch 0011 0001
: string
| mapping	dutch	hword_asciipart	1	dutch_stem
< row
: string
| 6 dutch 0015 0001
: string
| mapping	dutch	numhword	1	simple
< row
: string
| 6 dutch 0016 0001
: string
| mapping	dutch	asciihword	1	dutch_stem
< row
: string
| 6 dutch 0017 0001
: string
| mapping	dutch	hword	1	dutch_stem
< row
: string
| 6 dutch 0018 0001
: string
| mapping	dutch	url_path	1	simple
< row
: string
| 6 dutch 0019 0001
: string
| mapping	dutch	file	1	simple
< row
: string
| 6 dutch 0020 0001
: string
| mapping	dutch	float	1	simple
< row
: string
| 6 dutch 0021 0001
: string
| mapping	dutch	int	1	simple
< row
: string
| 6 dutch 0022 0001
: string
| mapping	dutch	uint	1	simple
< row
: string
| 6 english 0001 0001
: string
| mapping	english	asciiword	1	english_stem
< row
: string
| 6 english 0002 0001
: string
| mapping	english	word	1	english_stem
< row
: string
| 6 english 0003 0001
: string
| mapping	english	numword	1	simple
< row
: string
| 6 english 0004 0001
: string
| mapping	english	email	1	simple
< row
: string
| 6 english 0005 0001
: string
| mapping	english	url	1	simple
< row
: string
| 6 english 0006 0001
: string
| mapping	english	host	1	simple
< row
: string
| 6 english 0007 0001
: string
| mapping	english	sfloat	1	simple
< row
: string
| 6 english 0008 0001
: string
| mapping	english	version	1	simple
< row
: string
| 6 english 0009 0001
: string
| mapping	english	hword_numpart	1	simple
< row
: string
| 6 english 0010 0001
: string
| mapping	english	hword_part	1	english_stem
< row
: string
| 6 english 0011 0001
: string
| mapping	english	hword_asciipart	1	english_stem
< row
: string
| 6 english 0015 0001
: string
| mapping	english	numhword	1	simple
< row
: string
| 6 english 0016 0001
: string
| mapping	english	asciihword	1	english_stem
< row
: string
| 6 english 0017 0001
: string
| mapping	english	hword	1	english_stem
< row
: string
| 6 english 0018 0001
: string
| mapping	english	url_path	1	simple
< row
: string
| 6 english 0019 0001
: string
| mapping	english	file	1	simple
< row
: string
| 6 english 0020 0001
: string
| mapping	english	float	1	simple
< row
: string
| 6 english 0021 0001
: string
| mapping	english	int	1	simple
< row
: string
| 6 english 0022 0001
: string
| mapping	english	uint	1	simple
< row
: string
| 6 finnish 0001 0001
: string
| mapping	finnish	asciiword	1	finnish_stem
< row
: string
| 6 finnish 0002 0001
: string
| mapping	finnish	word	1	finnish_stem
< row
: string
| 6 finnish 0003 0001
: string
| mapping	finnish	numword	1	simple
< row
: string
| 6 finnish 0004 0001
: string
| mapping	finnish	email	1	simple
< row
: string
| 6 finnish 0005 0001
: string
| mapping	finnish	url	1	simple
< row
: string
| 6 finnish 0006 0001
: string
| mapping	finnish	host	1	simple
< row
: string
| 6 finnish 0007 0001
: string
| mapping	finnish	sfloat	1	simple
< row
: string
| 6 finnish 0008 0001
: string
| mapping	finnish	version	1	simple
< row
: string
| 6 finnish 0009 0001
: string
| mapping	finnish	hword_numpart	1	simple
< row
: string
| 6 finnish 0010 0001
: string
| mapping	finnish	hword_part	1	finnish_stem
< row
: string
| 6 finnish 0011 0001
: string
| mapping	finnish	hword_asciipart	1	finnish_stem
< row
: string
| 6 finnish 0015 0001
: string
| mapping	finnish	numhword	1	simple
< row
: string
| 6 finnish 0016 0001
: string
| mapping	finnish	asciihword	1	finnish_stem
< row
: string
| 6 finnish 0017 0001
: string
| mapping	finnish	hword	1	finnish_stem
< row
: string
| 6 finnish 0018 0001
: string
| mapping	finnish	url_path	1	simple
< row
: string
| 6 finnish 0019 0001
: string
| mapping	finnish	file	1	simple
< row
: string
| 6 finnish 0020 0001
: string
| mapping	finnish	float	1	simple
< row
: string
| 6 finnish 0021 0001
: string
| mapping	finnish	int	1	simple
< row
: string
| 6 finnish 0022 0001
: string
| mapping	finnish	uint	1	simple
< row
: string
| 6 french 0001 0001
: string
| mapping	french	asciiword	1	french_stem
< row
: string
| 6 french 0002 0001
: string
| mapping	french	word	1	french_stem
< row
: string
| 6 french 0003 0001
: string
| mapping	french	numword	1	simple
< row
: string
| 6 french 0004 0001
: string
| mapping	french	email	1	simple
< row
: string
| 6 french 0005 0001
: string
| mapping	french	url	1	simple
< row
: string
| 6 french 0006 0001
: string
| mapping	french	host	1	simple
< row
: string
| 6 french 0007 0001
: string
| mapping	french	sfloat	1	simple
< row
: string
| 6 french 0008 0001
: string
| mapping	french	version	1	simple
< row
: string
| 6 french 0009 0001
: string
| mapping	french	hword_numpart	1	simple
< row
: string
| 6 french 0010 0001
: string
| mapping	french	hword_part	1	french_stem
< row
: string
| 6 french 0011 0001
: string
| mapping	french	hword_asciipart	1	french_stem
< row
: string
| 6 french 0015 0001
: string
| mapping	french	numhword	1	simple
< row
: string
| 6 french 0016 0001
: string
| mapping	french	asciihword	1	french_stem
< row
: string
| 6 french 0017 0001
: string
| mapping	french	hword	1	french_stem
< row
: string
| 6 french 0018 0001
: string
| mapping	french	url_path	1	simple
< row
: string
| 6 french 0019 0001
: string
| mapping	french	file	1	simple
< row
: string
| 6 french 0020 0001
: string
| mapping	french	float	1	simple
< row
: string
| 6 french 0021 0001
: string
| mapping	french	int	1	simple
< row
: string
| 6 french 0022 0001
: string
| mapping	french	uint	1	simple
< row
: string
| 6 german 0001 0001
: string
| mapping	german	asciiword	1	german_stem
< row
: string
| 6 german 0002 0001
: string
| mapping	german	word	1	german_stem
< row
: string
| 6 german 0003 0001
: string
| mapping	german	numword	1	simple
< row
: string
| 6 german 0004 0001
: string
| mapping	german	email	1	simple
< row
: string
| 6 german 0005 0001
: string
| mapping	german	url	1	simple
< row
: string
| 6 german 0006 0001
: string
| mapping	german	host	1	simple
< row
: string
| 6 german 0007 0001
: string
| mapping	german	sfloat	1	simple
< row
: string
| 6 german 0008 0001
: string
| mapping	german	version	1	simple
< row
: string
| 6 german 0009 0001
: string
| mapping	german	hword_numpart	1	simple
< row
: string
| 6 german 0010 0001
: string
| mapping	german	hword_part	1	german_stem
< row
: string
| 6 german 0011 0001
: string
| mapping	german	hword_asciipart	1	german_stem
< row
: string
| 6 german 0015 0001
: string
| mapping	german	numhword	1	simple
< row
: string
| 6 german 0016 0001
: string
| mapping	german	asciihword	1	german_stem
< row
: string
| 6 german 0017 0001
: string
| mapping	german	hword	1	german_stem
< row
: string
| 6 german 0018 0001
: string
| mapping	german	url_path	1	simple
< row
: string
| 6 german 0019 0001
: string
| mapping	german	file	1	simple
< row
: string
| 6 german 0020 0001
: string
| mapping	german	float	1	simple
< row
: string
| 6 german 0021 0001
: string
| mapping	german	int	1	simple
< row
: string
| 6 german 0022 0001
: string
| mapping	german	uint	1	simple
< row
: string
| 6 greek 0001 0001
: string
| mapping	greek	asciiword	1	greek_stem
< row
: string
| 6 greek 0002 0001
: string
| mapping	greek	word	1	greek_stem
< row
: string
| 6 greek 0003 0001
: string
| mapping	greek	numword	1	simple
< row
: string
| 6 greek 0004 0001
: string
| mapping	greek	email	1	simple
< row
: string
| 6 greek 0005 0001
: string
| mapping	greek	url	1	simple
< row
: string
| 6 greek 0006 0001
: string
| mapping	greek	host	1	simple
< row
: string
| 6 greek 0007 0001
: string
| mapping	greek	sfloat	1	simple
< row
: string
| 6 greek 0008 0001
: string
| mapping	greek	version	1	simple
< row
: string
| 6 greek 0009 0001
: string
| mapping	greek	hword_numpart	1	simple
< row
: string
| 6 greek 0010 0001
: string
| mapping	greek	hword_part	1	greek_stem
< row
: string
| 6 greek 0011 0001
: string
| mapping	greek	hword_asciipart	1	greek_stem
< row
: string
| 6 greek 0015 0001
: string
| mapping	greek	numhword	1	simple
< row
: string
| 6 greek 0016 0001
: string
| mapping	greek	asciihword	1	greek_stem
< row
: string
| 6 greek 0017 0001
: string
| mapping	greek	hword	1	greek_stem
< row
: string
| 6 greek 0018 0001
: string
| mapping	greek	url_path	1	simple
< row
: string
| 6 greek 0019 0001
: string
| mapping	greek	file	1	simple
< row
: string
| 6 greek 0020 0001
: string
| mapping	greek	float	1	simple
< row
: string
| 6 greek 0021 0001
: string
| mapping	greek	int	1	simple
< row
: string
| 6 greek 0022 0001
: string
| mapping	greek	uint	1	simple
< row
: string
| 6 hungarian 0001 0001
: string
| mapping	hungarian	asciiword	1	hungarian_stem
< row
: string
| 6 hungarian 0002 0001
: string
| mapping	hungarian	word	1	hungarian_stem
< row
: string
| 6 hungarian 0003 0001
: string
| mapping	hungarian	numword	1	simple
< row
: string
| 6 hungarian 0004 0001
: string
| mapping	hungarian	email	1	simple
< row
: string
| 6 hungarian 0005 0001
: string
| mapping	hungarian	url	1	simple
< row
: string
| 6 hungarian 0006 0001
: string
| mapping	hungarian	host	1	simple
< row
: string
| 6 hungarian 0007 0001
: string
| mapping	hungarian	sfloat	1	simple
< row
: string
| 6 hungarian 0008 0001
: string
| mapping	hungarian	version	1	simple
< row
: string
| 6 hungarian 0009 0001
: string
| mapping	hungarian	hword_numpart	1	simple
< row
: string
| 6 hungarian 0010 0001
: string
| mapping	hungarian	hword_part	1	hungarian_stem
< row
: string
| 6 hungarian 0011 0001
: string
| mapping	hungarian	hword_asciipart	1	hungarian_stem
< row
: string
| 6 hungarian 0015 0001
: string
| mapping	hungarian	numhword	1	simple
< row
: string
| 6 hungarian 0016 0001
: string
| mapping	hungarian	asciihword	1	hungarian_stem
< row
: string
| 6 hungarian 0017 0001
: string
| mapping	hungarian	hword	1	hungarian_stem
< row
: string
| 6 hungarian 0018 0001
: string
| mapping	hungarian	url_path	1	simple
< row
: string
| 6 hungarian 0019 0001
: string
| mapping	hungarian	file	1	simple
< row
: string
| 6 hungarian 0020 0001
: string
| mapping	hungarian	float	1	simple
< row
: string
| 6 hungarian 0021 0001
: string
| mapping	hungarian	int	1	simple
< row
: string
| 6 hungarian 0022 0001
: string
| mapping	hungarian	uint	1	simple
< row
: string
| 6 indonesian 0001 0001
: string
| mapping	indonesian	asciiword	1	indonesian_stem
< row
: string
| 6 indonesian 0002 0001
: string
| mapping	indonesian	word	1	indonesian_stem
< row
: string
| 6 indonesian 0003 0001
: string
| mapping	indonesian	numword	1	simple
< row
: string
| 6 indonesian 0004 0001
: string
| mapping	indonesian	email	1	simple
< row
: string
| 6 indonesian 0005 0001
: string
| mapping	indonesian	url	1	simple
< row
: string
| 6 indonesian 0006 0001
: string
| mapping	indonesian	host	1	simple
< row
: string
| 6 indonesian 0007 0001
: string
| mapping	indonesian	sfloat	1	simple
< row
: string
| 6 indonesian 0008 0001
: string
| mapping	indonesian	version	1	simple
< row
: string
| 6 indonesian 0009 0001
: string
| mapping	indonesian	hword_numpart	1	simple
< row
: string
| 6 indonesian 0010 0001
: string
| mapping	indonesian	hword_part	1	indonesian_stem
< row
: string
| 6 indonesian 0011 0001
: string
| mapping	indonesian	hword_asciipart	1	indonesian_stem
< row
: string
| 6 indonesian 0015 0001
: string
| mapping	indonesian	numhword	1	simple
< row
: string
| 6 indonesian 0016 0001
: string
| mapping	indonesian	asciihword	1	indonesian_stem
< row
: string
| 6 indonesian 0017 0001
: string
| mapping	indonesian	hword	1	indonesian_stem
< row
: string
| 6 indonesian 0018 0001
: string
| mapping	indonesian	url_path	1	simple
< row
: string
| 6 indonesian 0019 0001
: string
| mapping	indonesian	file	1	simple
< row
: string
| 6 indonesian 0020 0001
: string
| mapping	indonesian	float	1	simple
< row
: string
| 6 indonesian 0021 0001
: string
| mapping	indonesian	int	1	simple
< row
: string
| 6 indonesian 0022 0001
: string
| mapping	indonesian	uint	1	simple
< row
: string
| 6 irish 0001 0001
: string
| mapping	irish	asciiword	1	irish_stem
< row
: string
| 6 irish 0002 0001
: string
| mapping	irish	word	1	irish_stem
< row
: string
| 6 irish 0003 0001
: string
| mapping	irish	numword	1	simple
< row
: string
| 6 irish 0004 0001
: string
| mapping	irish	email	1	simple
< row
: string
| 6 irish 0005 0001
: string
| mapping	irish	url	1	simple
< row
: string
| 6 irish 0006 0001
: string
| mapping	irish	host	1	simple
< row
: string
| 6 irish 0007 0001
: string
| mapping	irish	sfloat	1	simple
< row
: string
| 6 irish 0008 0001
: string
| mapping	irish	version	1	simple
< row
: string
| 6 irish 0009 0001
: string
| mapping	irish	hword_numpart	1	simple
< row
: string
| 6 irish 0010 0001
: string
| mapping	irish	hword_part	1	irish_stem
< row
: string
| 6 irish 0011 0001
: string
| mapping	irish	hword_asciipart	1	irish_stem
< row
: string
| 6 irish 0015 0001
: string
| mapping	irish	numhword	1	simple
< row
: string
| 6 irish 0016 0001
: string
| mapping	irish	asciihword	1	irish_stem
< row
: string
| 6 irish 0017 0001
: string
| mapping	irish	hword	1	irish_stem
< row
: string
| 6 irish 0018 0001
: string
| mapping	irish	url_path	1	simple
< row
: string
| 6 irish 0019 0001
: string
| mapping	irish	file	1	simple
< row
: string
| 6 irish 0020 0001
: string
| mapping	irish	float	1	simple
< row
: string
| 6 irish 0021 0001
: string
| mapping	irish	int	1	simple
< row
: string
| 6 irish 0022 0001
: string
| mapping	irish	uint	1	simple
< row
: string
| 6 italian 0001 0001
: string
| mapping	italian	asciiword	1	italian_stem
< row
: string
| 6 italian 0002 0001
: string
| mapping	italian	word	1	italian_stem
< row
: string
| 6 italian 0003 0001
: string
| mapping	italian	numword	1	simple
< row
: string
| 6 italian 0004 0001
: string
| mapping	italian	email	1	simple
< row
: string
| 6 italian 0005 0001
: string
| mapping	italian	url	1	simple
< row
: string
| 6 italian 0006 0001
: string
| mapping	italian	host	1	simple
< row
: string
| 6 italian 0007 0001
: string
| mapping	italian	sfloat	1	simple
< row
: string
| 6 italian 0008 0001
: string
| mapping	italian	version	1	simple
< row
: string
| 6 italian 0009 0001
: string
| mapping	italian	hword_numpart	1	simple
< row
: string
| 6 italian 0010 0001
: string
| mapping	italian	hword_part	1	italian_stem
< row
: string
| 6 italian 0011 0001
: string
| mapping	italian	hword_asciipart	1	italian_stem
< row
: string
| 6 italian 0015 0001
: string
| mapping	italian	numhword	1	simple
< row
: string
| 6 italian 0016 0001
: string
| mapping	italian	asciihword	1	italian_stem
< row
: string
| 6 italian 0017 0001
: string
| mapping	italian	hword	1	italian_stem
< row
: string
| 6 italian 0018 0001
: string
| mapping	italian	url_path	1	simple
< row
: string
| 6 italian 0019 0001
: string
| mapping	italian	file	1	simple
< row
: string
| 6 italian 0020 0001
: string
| mapping	italian	float	1	simple
< row
: string
| 6 italian 0021 0001
: string
| mapping	italian	int	1	simple
< row
: string
| 6 italian 0022 0001
: string
| mapping	italian	uint	1	simple
< row
: string
| 6 lithuanian 0001 0001
: string
| mapping	lithuanian	asciiword	1	lithuanian_stem
< row
: string
| 6 lithuanian 0002 0001
: string
| mapping	lithuanian	word	1	lithuanian_stem
< row
: string
| 6 lithuanian 0003 0001
: string
| mapping	lithuanian	numword	1	simple
< row
: string
| 6 lithuanian 0004 0001
: string
| mapping	lithuanian	email	1	simple
< row
: string
| 6 lithuanian 0005 0001
: string
| mapping	lithuanian	url	1	simple
< row
: string
| 6 lithuanian 0006 0001
: string
| mapping	lithuanian	host	1	simple
< row
: string
| 6 lithuanian 0007 0001
: string
| mapping	lithuanian	sfloat	1	simple
< row
: string
| 6 lithuanian 0008 0001
: string
| mapping	lithuanian	version	1	simple
< row
: string
| 6 lithuanian 0009 0001
: string
| mapping	lithuanian	hword_numpart	1	simple
< row
: string
| 6 lithuanian 0010 0001
: string
| mapping	lithuanian	hword_part	1	lithuanian_stem
< row
: string
| 6 lithuanian 0011 0001
: string
| mapping	lithuanian	hword_asciipart	1	lithuanian_stem
< row
: string
| 6 lithuanian 0015 0001
: string
| mapping	lithuanian	numhword	1	simple
< row
: string
| 6 lithuanian 0016 0001
: string
| mapping	lithuanian	asciihword	1	lithuanian_stem
< row
: string
| 6 lithuanian 0017 0001
: string
| mapping	lithuanian	hword	1	lithuanian_stem
< row
: string
| 6 lithuanian 0018 0001
: string
| mapping	lithuanian	url_path	1	simple
< row
: string
| 6 lithuanian 0019 0001
: string
| mapping	lithuanian	file	1	simple
< row
: string
| 6 lithuanian 0020 0001
: string
| mapping	lithuanian	float	1	simple
< row
: string
| 6 lithuanian 0021 0001
: string
| mapping	lithuanian	int	1	simple
< row
: string
| 6 lithuanian 0022 0001
: string
| mapping	lithuanian	uint	1	simple
< row
: string
| 6 nepali 0001 0001
: string
| mapping	nepali	asciiword	1	nepali_stem
< row
: string
| 6 nepali 0002 0001
: string
| mapping	nepali	word	1	nepali_stem
< row
: string
| 6 nepali 0003 0001
: string
| mapping	nepali	numword	1	simple
< row
: string
| 6 nepali 0004 0001
: string
| mapping	nepali	email	1	simple
< row
: string
| 6 nepali 0005 0001
: string
| mapping	nepali	url	1	simple
< row
: string
| 6 nepali 0006 0001
: string
| mapping	nepali	host	1	simple
< row
: string
| 6 nepali 0007 0001
: string
| mapping	nepali	sfloat	1	simple
< row
: string
| 6 nepali 0008 0001
: string
| mapping	nepali	version	1	simple
< row
: string
| 6 nepali 0009 0001
: string
| mapping	nepali	hword_numpart	1	simple
< row
: string
| 6 nepali 0010 0001
: string
| mapping	nepali	hword_part	1	nepali_stem
< row
: string
| 6 nepali 0011 0001
: string
| mapping	nepali	hword_asciipart	1	nepali_stem
< row
: string
| 6 nepali 0015 0001
: string
| mapping	nepali	numhword	1	simple
< row
: string
| 6 nepali 0016 0001
: string
| mapping	nepali	asciihword	1	nepali_stem
< row
: string
| 6 nepali 0017 0001
: string
| mapping	nepali	hword	1	nepali_stem
< row
: string
| 6 nepali 0018 0001
: string
| mapping	nepali	url_path	1	simple
< row
: string
| 6 nepali 0019 0001
: string
| mapping	nepali	file	1	simple
< row
: string
| 6 nepali 0020 0001
: string
| mapping	nepali	float	1	simple
< row
: string
| 6 nepali 0021 0001
: string
| mapping	nepali	int	1	simple
< row
: string
| 6 nepali 0022 0001
: string
| mapping	nepali	uint	1	simple
< row
: string
| 6 norwegian 0001 0001
: string
| mapping	norwegian	asciiword	1	norwegian_stem
< row
: string
| 6 norwegian 0002 0001
: string
| mapping	norwegian	word	1	norwegian_stem
< row
: string
| 6 norwegian 0003 0001
: string
| mapping	norwegian	numword	1	simple
< row
: string
| 6 norwegian 0004 0001
: string
| mapping	norwegian	email	1	simple
< row
: string
| 6 norwegian 0005 0001
: string
| mapping	norwegian	url	1	simple
< row
: string
| 6 norwegian 0006 0001
: string
| mapping	norwegian	host	1	simple
< row
: string
| 6 norwegian 0007 0001
: string
| mapping	norwegian	sfloat	1	simple
< row
: string
| 6 norwegian 0008 0001
: string
| mapping	norwegian	version	1	simple
< row
: string
| 6 norwegian 0009 0001
: string
| mapping	norwegian	hword_numpart	1	simple
< row
: string
| 6 norwegian 0010 0001
: string
| mapping	norwegian	hword_part	1	norwegian_stem
< row
: string
| 6 norwegian 0011 0001
: string
| mapping	norwegian	hword_asciipart	1	norwegian_stem
< row
: string
| 6 norwegian 0015 0001
: string
| mapping	norwegian	numhword	1	simple
< row
: string
| 6 norwegian 0016 0001
: string
| mapping	norwegian	asciihword	1	norwegian_stem
< row
: string
| 6 norwegian 0017 0001
: string
| mapping	norwegian	hword	1	norwegian_stem
< row
: string
| 6 norwegian 0018 0001
: string
| mapping	norwegian	url_path	1	simple
< row
: string
| 6 norwegian 0019 0001
: string
| mapping	norwegian	file	1	simple
< row
: string
| 6 norwegian 0020 0001
: string
| mapping	norwegian	float	1	simple
< row
: string
| 6 norwegian 0021 0001
: string
| mapping	norwegian	int	1	simple
< row
: string
| 6 norwegian 0022 0001
: string
| mapping	norwegian	uint	1	simple
< row
: string
| 6 portuguese 0001 0001
: string
| mapping	portuguese	asciiword	1	portuguese_stem
< row
: string
| 6 portuguese 0002 0001
: string
| mapping	portuguese	word	1	portuguese_stem
< row
: string
| 6 portuguese 0003 0001
: string
| mapping	portuguese	numword	1	simple
< row
: string
| 6 portuguese 0004 0001
: string
| mapping	portuguese	email	1	simple
< row
: string
| 6 portuguese 0005 0001
: string
| mapping	portuguese	url	1	simple
< row
: string
| 6 portuguese 0006 0001
: string
| mapping	portuguese	host	1	simple
< row
: string
| 6 portuguese 0007 0001
: string
| mapping	portuguese	sfloat	1	simple
< row
: string
| 6 portuguese 0008 0001
: string
| mapping	portuguese	version	1	simple
< row
: string
| 6 portuguese 0009 0001
: string
| mapping	portuguese	hword_numpart	1	simple
< row
: string
| 6 portuguese 0010 0001
: string
| mapping	portuguese	hword_part	1	portuguese_stem
< row
: string
| 6 portuguese 0011 0001
: string
| mapping	portuguese	hword_asciipart	1	portuguese_stem
< row
: string
| 6 portuguese 0015 0001
: string
| mapping	portuguese	numhword	1	simple
< row
: string
| 6 portuguese 0016 0001
: string
| mapping	portuguese	asciihword	1	portuguese_stem
< row
: string
| 6 portuguese 0017 0001
: string
| mapping	portuguese	hword	1	portuguese_stem
< row
: string
| 6 portuguese 0018 0001
: string
| mapping	portuguese	url_path	1	simple
< row
: string
| 6 portuguese 0019 0001
: string
| mapping	portuguese	file	1	simple
< row
: string
| 6 portuguese 0020 0001
: string
| mapping	portuguese	float	1	simple
< row
: string
| 6 portuguese 0021 0001
: string
| mapping	portuguese	int	1	simple
< row
: string
| 6 portuguese 0022 0001
: string
| mapping	portuguese	uint	1	simple
< row
: string
| 6 romanian 0001 0001
: string
| mapping	romanian	asciiword	1	romanian_stem
< row
: string
| 6 romanian 0002 0001
: string
| mapping	romanian	word	1	romanian_stem
< row
: string
| 6 romanian 0003 0001
: string
| mapping	romanian	numword	1	simple
< row
: string
| 6 romanian 0004 0001
: string
| mapping	romanian	email	1	simple
< row
: string
| 6 romanian 0005 0001
: string
| mapping	romanian	url	1	simple
< row
: string
| 6 romanian 0006 0001
: string
| mapping	romanian	host	1	simple
< row
: string
| 6 romanian 0007 0001
: string
| mapping	romanian	sfloat	1	simple
< row
: string
| 6 romanian 0008 0001
: string
| mapping	romanian	version	1	simple
< row
: string
| 6 romanian 0009 0001
: string
| mapping	romanian	hword_numpart	1	simple
< row
: string
| 6 romanian 0010 0001
: string
| mapping	romanian	hword_part	1	romanian_stem
< row
: string
| 6 romanian 0011 0001
: string
| mapping	romanian	hword_asciipart	1	romanian_stem
< row
: string
| 6 romanian 0015 0001
: string
| mapping	romanian	numhword	1	simple
< row
: string
| 6 romanian 0016 0001
: string
| mapping	romanian	asciihword	1	romanian_stem
< row
: string
| 6 romanian 0017 0001
: string
| mapping	romanian	hword	1	romanian_stem
< row
: string
| 6 romanian 0018 0001
: string
| mapping	romanian	url_path	1	simple
< row
: string
| 6 romanian 0019 0001
: string
| mapping	romanian	file	1	simple
< row
: string
| 6 romanian 0020 0001
: string
| mapping	romanian	float	1	simple
< row
: string
| 6 romanian 0021 0001
: string
| mapping	romanian	int	1	simple
< row
: string
| 6 romanian 0022 0001
: string
| mapping	romanian	uint	1	simple
< row
: string
| 6 russian 0001 0001
: string
| mapping	russian	asciiword	1	english_stem
< row
: string
| 6 russian 0002 0001
: string
| mapping	russian	word	1	russian_stem
< row
: string
| 6 russian 0003 0001
: string
| mapping	russian	numword	1	simple
< row
: string
| 6 russian 0004 0001
: string
| mapping	russian	email	1	simple
< row
: string
| 6 russian 0005 0001
: string
| mapping	russian	url	1	simple
< row
: string
| 6 russian 0006 0001
: string
| mapping	russian	host	1	simple
< row
: string
| 6 russian 0007 0001
: string
| mapping	russian	sfloat	1	simple
< row
: string
| 6 russian 0008 0001
: string
| mapping	russian	version	1	simple
< row
: string
| 6 russian 0009 0001
: string
| mapping	russian	hword_numpart	1	simple
< row
: string
| 6 russian 0010 0001
: string
| mapping	russian	hword_part	1	russian_stem
< row
: string
| 6 russian 0011 0001
: string
| mapping	russian	hword_asciipart	1	english_stem
< row
: string
| 6 russian 0015 0001
: string
| mapping	russian	numhword	1	simple
< row
: string
| 6 russian 0016 0001
: string
| mapping	russian	asciihword	1	english_stem
< row
: string
| 6 russian 0017 0001
: string
| mapping	russian	hword	1	russian_stem
< row
: string
| 6 russian 0018 0001
: string
| mapping	russian	url_path	1	simple
< row
: string
| 6 russian 0019 0001
: string
| mapping	russian	file	1	simple
< row
: string
| 6 russian 0020 0001
: string
| mapping	russian	float	1	simple
< row
: string
| 6 russian 0021 0001
: string
| mapping	russian	int	1	simple
< row
: string
| 6 russian 0022 0001
: string
| mapping	russian	uint	1	simple
< row
: string
| 6 simple 0001 0001
: string
| mapping	simple	asciiword	1	simple
< row
: string
| 6 simple 0002 0001
: string
| mapping	simple	word	1	simple
< row
: string
| 6 simple 0003 0001
: string
| mapping	simple	numword	1	simple
< row
: string
| 6 simple 0004 0001
: string
| mapping	simple	email	1	simple
< row
: string
| 6 simple 0005 0001
: string
| mapping	simple	url	1	simple
< row
: string
| 6 simple 0006 0001
: string
| mapping	simple	host	1	simple
< row
: string
| 6 simple 0007 0001
: string
| mapping	simple	sfloat	1	simple
< row
: string
| 6 simple 0008 0001
: string
| mapping	simple	version	1	simple
< row
: string
| 6 simple 0009 0001
: string
| mapping	simple	hword_numpart	1	simple
< row
: string
| 6 simple 0010 0001
: string
| mapping	simple	hword_part	1	simple
< row
: string
| 6 simple 0011 0001
: string
| mapping	simple	hword_asciipart	1	simple
< row
: string
| 6 simple 0015 0001
: string
| mapping	simple	numhword	1	simple
< row
: string
| 6 simple 0016 0001
: string
| mapping	simple	asciihword	1	simple
< row
: string
| 6 simple 0017 0001
: string
| mapping	simple	hword	1	simple
< row
: string
| 6 simple 0018 0001
: string
| mapping	simple	url_path	1	simple
< row
: string
| 6 simple 0019 0001
: string
| mapping	simple	file	1	simple
< row
: string
| 6 simple 0020 0001
: string
| mapping	simple	float	1	simple
< row
: string
| 6 simple 0021 0001
: string
| mapping	simple	int	1	simple
< row
: string
| 6 simple 0022 0001
: string
| mapping	simple	uint	1	simple
< row
: string
| 6 spanish 0001 0001
: string
| mapping	spanish	asciiword	1	spanish_stem
< row
: string
| 6 spanish 0002 0001
: string
| mapping	spanish	word	1	spanish_stem
< row
: string
| 6 spanish 0003 0001
: string
| mapping	spanish	numword	1	simple
< row
: string
| 6 spanish 0004 0001
: string
| mapping	spanish	email	1	simple
< row
: string
| 6 spanish 0005 0001
: string
| mapping	spanish	url	1	simple
< row
: string
| 6 spanish 0006 0001
: string
| mapping	spanish	host	1	simple
< row
: string
| 6 spanish 0007 0001
: string
| mapping	spanish	sfloat	1	simple
< row
: string
| 6 spanish 0008 0001
: string
| mapping	spanish	version	1	simple
< row
: string
| 6 spanish 0009 0001
: string
| mapping	spanish	hword_numpart	1	simple
< row
: string
| 6 spanish 0010 0001
: string
| mapping	spanish	hword_part	1	spanish_stem
< row
: string
| 6 spanish 0011 0001
: string
| mapping	spanish	hword_asciipart	1	spanish_stem
< row
: string
| 6 spanish 0015 0001
: string
| mapping	spanish	numhword	1	simple
< row
: string
| 6 spanish 0016 0001
: string
| mapping	spanish	asciihword	1	spanish_stem
< row
: string
| 6 spanish 0017 0001
: string
| mapping	spanish	hword	1	spanish_stem
< row
: string
| 6 spanish 0018 0001
: string
| mapping	spanish	url_path	1	simple
< row
: string
| 6 spanish 0019 0001
: string
| mapping	spanish	file	1	simple
< row
: string
| 6 spanish 0020 0001
: string
| mapping	spanish	float	1	simple
< row
: string
| 6 spanish 0021 0001
: string
| mapping	spanish	int	1	simple
< row
: string
| 6 spanish 0022 0001
: string
| mapping	spanish	uint	1	simple
< row
: string
| 6 swedish 0001 0001
: string
| mapping	swedish	asciiword	1	swedish_stem
< row
: string
| 6 swedish 0002 0001
: string
| mapping	swedish	word	1	swedish_stem
< row
: string
| 6 swedish 0003 0001
: string
| mapping	swedish	numword	1	simple
< row
: string
| 6 swedish 0004 0001
: string
| mapping	swedish	email	1	simple
< row
: string
| 6 swedish 0005 0001
: string
| mapping	swedish	url	1	simple
< row
: string
| 6 swedish 0006 0001
: string
| mapping	swedish	host	1	simple
< row
: string
| 6 swedish 0007 0001
: string
| mapping	swedish	sfloat	1	simple
< row
: string
| 6 swedish 0008 0001
: string
| mapping	swedish	version	1	simple
< row
: string
| 6 swedish 0009 0001
: string
| mapping	swedish	hword_numpart	1	simple
< row
: string
| 6 swedish 0010 0001
: string
| mapping	swedish	hword_part	1	swedish_stem
< row
: string
| 6 swedish 0011 0001
: string
| mapping	swedish	hword_asciipart	1	swedish_stem
< row
: string
| 6 swedish 0015 0001
: string
| mapping	swedish	numhword	1	simple
< row
: string
| 6 swedish 0016 0001
: string
| mapping	swedish	asciihword	1	swedish_stem
< row
: string
| 6 swedish 0017 0001
: string
| mapping	swedish	hword	1	swedish_stem
< row
: string
| 6 swedish 0018 0001
: string
| mapping	swedish	url_path	1	simple
< row
: string
| 6 swedish 0019 0001
: string
| mapping	swedish	file	1	simple
< row
: string
| 6 swedish 0020 0001
: string
| mapping	swedish	float	1	simple
< row
: string
| 6 swedish 0021 0001
: string
| mapping	swedish	int	1	simple
< row
: string
| 6 swedish 0022 0001
: string
| mapping	swedish	uint	1	simple
< row
: string
| 6 tamil 0001 0001
: string
| mapping	tamil	asciiword	1	tamil_stem
< row
: string
| 6 tamil 0002 0001
: string
| mapping	tamil	word	1	tamil_stem
< row
: string
| 6 tamil 0003 0001
: string
| mapping	tamil	numword	1	simple
< row
: string
| 6 tamil 0004 0001
: string
| mapping	tamil	email	1	simple
< row
: string
| 6 tamil 0005 0001
: string
| mapping	tamil	url	1	simple
< row
: string
| 6 tamil 0006 0001
: string
| mapping	tamil	host	1	simple
< row
: string
| 6 tamil 0007 0001
: string
| mapping	tamil	sfloat	1	simple
< row
: string
| 6 tamil 0008 0001
: string
| mapping	tamil	version	1	simple
< row
: string
| 6 tamil 0009 0001
: string
| mapping	tamil	hword_numpart	1	simple
< row
: string
| 6 tamil 0010 0001
: string
| mapping	tamil	hword_part	1	tamil_stem
< row
: string
| 6 tamil 0011 0001
: string
| mapping	tamil	hword_asciipart	1	tamil_stem
< row
: string
| 6 tamil 0015 0001
: string
| mapping	tamil	numhword	1	simple
< row
: string
| 6 tamil 0016 0001
: string
| mapping	tamil	asciihword	1	tamil_stem
< row
: string
| 6 tamil 0017 0001
: string
| mapping	tamil	hword	1	tamil_stem
< row
: string
| 6 tamil 0018 0001
: string
| mapping	tamil	url_path	1	simple
< row
: string
| 6 tamil 0019 0001
: string
| mapping	tamil	file	1	simple
< row
: string
| 6 tamil 0020 0001
: string
| mapping	tamil	float	1	simple
< row
: string
| 6 tamil 0021 0001
: string
| mapping	tamil	int	1	simple
< row
: string
| 6 tamil 0022 0001
: string
| mapping	tamil	uint	1	simple
< row
: string
| 6 turkish 0001 0001
: string
| mapping	turkish	asciiword	1	turkish_stem
< row
: string
| 6 turkish 0002 0001
: string
| mapping	turkish	word	1	turkish_stem
< row
: string
| 6 turkish 0003 0001
: string
| mapping	turkish	numword	1	simple
< row
: string
| 6 turkish 0004 0001
: string
| mapping	turkish	email	1	simple
< row
: string
| 6 turkish 0005 0001
: string
| mapping	turkish	url	1	simple
< row
: string
| 6 turkish 0006 0001
: string
| mapping	turkish	host	1	simple
< row
: string
| 6 turkish 0007 0001
: string
| mapping	turkish	sfloat	1	simple
< row
: string
| 6 turkish 0008 0001
: string
| mapping	turkish	version	1	simple
< row
: string
| 6 turkish 0009 0001
: string
| mapping	turkish	hword_numpart	1	simple
< row
: string
| 6 turkish 0010 0001
: string
| mapping	turkish	hword_part	1	turkish_stem
< row
: string
| 6 turkish 0011 0001
: string
| mapping	turkish	hword_asciipart	1	turkish_stem
< row
: string
| 6 turkish 0015 0001
: string
| mapping	turkish	numhword	1	simple
< row
: string
| 6 turkish 0016 0001
: string
| mapping	turkish	asciihword	1	turkish_stem
< row
: string
| 6 turkish 0017 0001
: string
| mapping	turkish	hword	1	turkish_stem
< row
: string
| 6 turkish 0018 0001
: string
| mapping	turkish	url_path	1	simple
< row
: string
| 6 turkish 0019 0001
: string
| mapping	turkish	file	1	simple
< row
: string
| 6 turkish 0020 0001
: string
| mapping	turkish	float	1	simple
< row
: string
| 6 turkish 0021 0001
: string
| mapping	turkish	int	1	simple
< row
: string
| 6 turkish 0022 0001
: string
| mapping	turkish	uint	1	simple

== TestTextSearchBuiltins pg14#1
> query
| SELECT (SELECT count(*) FROM pg_ts_parser WHERE prsnamespace <> 'pg_catalog'::regnamespace)
|   + (SELECT count(*) FROM pg_ts_template WHERE tmplnamespace <> 'pg_catalog'::regnamespace)
|   + (SELECT count(*) FROM pg_ts_dict WHERE dictnamespace <> 'pg_catalog'::regnamespace)
|   + (SELECT count(*) FROM pg_ts_config WHERE cfgnamespace <> 'pg_catalog'::regnamespace)
< result
< column "?column?" "INT8"
< row
: int64 0
> query
| SELECT key, line FROM (
|   SELECT '1 ' || p.prsname AS key, concat_ws(E'\t', 'parser', p.prsname, p.prsstart::regproc, p.prstoken::regproc, p.prsend::regproc,
|       coalesce(nullif(p.prsheadline, 0)::regproc::text, ''), p.prslextype::regproc,
|       CASE WHEN CASE WHEN current_setting('server_version_num')::int >= 150000 THEN p.oid < 12000
|   ELSE EXISTS (SELECT 1 FROM pg_depend pd WHERE pd.deptype = 'p' AND pd.refclassid = 'pg_ts_parser'::regclass AND pd.refobjid = p.oid) END THEN 'pinned' ELSE '' END) AS line
|     FROM pg_ts_parser p
|   UNION ALL
|   SELECT '2 ' || p.prsname || ' ' || lpad(t.tokid::text, 4, '0'), concat_ws(E'\t', 'token', p.prsname, t.tokid, t.alias)
|     FROM pg_ts_parser p, ts_token_type(p.oid) t
|   UNION ALL
|   SELECT '3 ' || t.tmplname, concat_ws(E'\t', 'template', t.tmplname, coalesce(nullif(t.tmplinit, 0)::regproc::text, ''), t.tmpllexize::regproc,
|       CASE WHEN CASE WHEN current_setting('server_version_num')::int >= 150000 THEN t.oid < 12000
|   ELSE EXISTS (SELECT 1 FROM pg_depend pd WHERE pd.deptype = 'p' AND pd.refclassid = 'pg_ts_template'::regclass AND pd.refobjid = t.oid) END THEN 'pinned' ELSE '' END)
|     FROM pg_ts_template t
|   UNION ALL
|   SELECT '4 ' || d.dictname, concat_ws(E'\t', 'dictionary', d.dictname, t.tmplname, coalesce(d.dictinitoption, ''),
|       CASE WHEN CASE WHEN current_setting('server_version_num')::int >= 150000 THEN d.oid < 12000
|   ELSE EXISTS (SELECT 1 FROM pg_depend pd WHERE pd.deptype = 'p' AND pd.refclassid = 'pg_ts_dict'::regclass AND pd.refobjid = d.oid) END THEN 'pinned' ELSE '' END)
|     FROM pg_ts_dict d JOIN pg_ts_template t ON t.oid = d.dicttemplate
|   UNION ALL
|   SELECT '5 ' || c.cfgname, concat_ws(E'\t', 'configuration', c.cfgname, p.prsname,
|       CASE WHEN CASE WHEN current_setting('server_version_num')::int >= 150000 THEN c.oid < 12000
|   ELSE EXISTS (SELECT 1 FROM pg_depend pd WHERE pd.deptype = 'p' AND pd.refclassid = 'pg_ts_config'::regclass AND pd.refobjid = c.oid) END THEN 'pinned' ELSE '' END)
|     FROM pg_ts_config c JOIN pg_ts_parser p ON p.oid = c.cfgparser
|   UNION ALL
|   SELECT '6 ' || c.cfgname || ' ' || lpad(m.maptokentype::text, 4, '0') || ' ' || lpad(m.mapseqno::text, 4, '0'),
|       concat_ws(E'\t', 'mapping', c.cfgname, t.alias, m.mapseqno, d.dictname)
|     FROM pg_ts_config_map m JOIN pg_ts_config c ON c.oid = m.mapcfg JOIN pg_ts_dict d ON d.oid = m.mapdict
|     JOIN ts_token_type(c.cfgparser) t ON t.tokid = m.maptokentype
| ) x ORDER BY key
< result
< column "key" "TEXT"
< column "line" "TEXT"
< row
: string
| 1 default
: string
| parser	default	prsd_start	prsd_nexttoken	prsd_end	prsd_headline	prsd_lextype	pinned
< row
: string
| 2 default 0001
: string
| token	default	1	asciiword
< row
: string
| 2 default 0002
: string
| token	default	2	word
< row
: string
| 2 default 0003
: string
| token	default	3	numword
< row
: string
| 2 default 0004
: string
| token	default	4	email
< row
: string
| 2 default 0005
: string
| token	default	5	url
< row
: string
| 2 default 0006
: string
| token	default	6	host
< row
: string
| 2 default 0007
: string
| token	default	7	sfloat
< row
: string
| 2 default 0008
: string
| token	default	8	version
< row
: string
| 2 default 0009
: string
| token	default	9	hword_numpart
< row
: string
| 2 default 0010
: string
| token	default	10	hword_part
< row
: string
| 2 default 0011
: string
| token	default	11	hword_asciipart
< row
: string
| 2 default 0012
: string
| token	default	12	blank
< row
: string
| 2 default 0013
: string
| token	default	13	tag
< row
: string
| 2 default 0014
: string
| token	default	14	protocol
< row
: string
| 2 default 0015
: string
| token	default	15	numhword
< row
: string
| 2 default 0016
: string
| token	default	16	asciihword
< row
: string
| 2 default 0017
: string
| token	default	17	hword
< row
: string
| 2 default 0018
: string
| token	default	18	url_path
< row
: string
| 2 default 0019
: string
| token	default	19	file
< row
: string
| 2 default 0020
: string
| token	default	20	float
< row
: string
| 2 default 0021
: string
| token	default	21	int
< row
: string
| 2 default 0022
: string
| token	default	22	uint
< row
: string
| 2 default 0023
: string
| token	default	23	entity
< row
: string
| 3 ispell
: string
| template	ispell	dispell_init	dispell_lexize	pinned
< row
: string
| 3 simple
: string
| template	simple	dsimple_init	dsimple_lexize	pinned
< row
: string
| 3 snowball
: string
| template	snowball	dsnowball_init	dsnowball_lexize	
< row
: string
| 3 synonym
: string
| template	synonym	dsynonym_init	dsynonym_lexize	pinned
< row
: string
| 3 thesaurus
: string
| template	thesaurus	thesaurus_init	thesaurus_lexize	pinned
< row
: string
| 4 arabic_stem
: string
| dictionary	arabic_stem	snowball	language = 'arabic'	
< row
: string
| 4 armenian_stem
: string
| dictionary	armenian_stem	snowball	language = 'armenian'	
< row
: string
| 4 basque_stem
: string
| dictionary	basque_stem	snowball	language = 'basque'	
< row
: string
| 4 catalan_stem
: string
| dictionary	catalan_stem	snowball	language = 'catalan'	
< row
: string
| 4 danish_stem
: string
| dictionary	danish_stem	snowball	language = 'danish', stopwords = 'danish'	
< row
: string
| 4 dutch_stem
: string
| dictionary	dutch_stem	snowball	language = 'dutch', stopwords = 'dutch'	
< row
: string
| 4 english_stem
: string
| dictionary	english_stem	snowball	language = 'english', stopwords = 'english'	
< row
: string
| 4 finnish_stem
: string
| dictionary	finnish_stem	snowball	language = 'finnish', stopwords = 'finnish'	
< row
: string
| 4 french_stem
: string
| dictionary	french_stem	snowball	language = 'french', stopwords = 'french'	
< row
: string
| 4 german_stem
: string
| dictionary	german_stem	snowball	language = 'german', stopwords = 'german'	
< row
: string
| 4 greek_stem
: string
| dictionary	greek_stem	snowball	language = 'greek'	
< row
: string
| 4 hindi_stem
: string
| dictionary	hindi_stem	snowball	language = 'hindi'	
< row
: string
| 4 hungarian_stem
: string
| dictionary	hungarian_stem	snowball	language = 'hungarian', stopwords = 'hungarian'	
< row
: string
| 4 indonesian_stem
: string
| dictionary	indonesian_stem	snowball	language = 'indonesian'	
< row
: string
| 4 irish_stem
: string
| dictionary	irish_stem	snowball	language = 'irish'	
< row
: string
| 4 italian_stem
: string
| dictionary	italian_stem	snowball	language = 'italian', stopwords = 'italian'	
< row
: string
| 4 lithuanian_stem
: string
| dictionary	lithuanian_stem	snowball	language = 'lithuanian'	
< row
: string
| 4 nepali_stem
: string
| dictionary	nepali_stem	snowball	language = 'nepali', stopwords = 'nepali'	
< row
: string
| 4 norwegian_stem
: string
| dictionary	norwegian_stem	snowball	language = 'norwegian', stopwords = 'norwegian'	
< row
: string
| 4 portuguese_stem
: string
| dictionary	portuguese_stem	snowball	language = 'portuguese', stopwords = 'portuguese'	
< row
: string
| 4 romanian_stem
: string
| dictionary	romanian_stem	snowball	language = 'romanian'	
< row
: string
| 4 russian_stem
: string
| dictionary	russian_stem	snowball	language = 'russian', stopwords = 'russian'	
< row
: string
| 4 serbian_stem
: string
| dictionary	serbian_stem	snowball	language = 'serbian'	
< row
: string
| 4 simple
: string
| dictionary	simple	simple		pinned
< row
: string
| 4 spanish_stem
: string
| dictionary	spanish_stem	snowball	language = 'spanish', stopwords = 'spanish'	
< row
: string
| 4 swedish_stem
: string
| dictionary	swedish_stem	snowball	language = 'swedish', stopwords = 'swedish'	
< row
: string
| 4 tamil_stem
: string
| dictionary	tamil_stem	snowball	language = 'tamil'	
< row
: string
| 4 turkish_stem
: string
| dictionary	turkish_stem	snowball	language = 'turkish', stopwords = 'turkish'	
< row
: string
| 4 yiddish_stem
: string
| dictionary	yiddish_stem	snowball	language = 'yiddish'	
< row
: string
| 5 arabic
: string
| configuration	arabic	default	
< row
: string
| 5 armenian
: string
| configuration	armenian	default	
< row
: string
| 5 basque
: string
| configuration	basque	default	
< row
: string
| 5 catalan
: string
| configuration	catalan	default	
< row
: string
| 5 danish
: string
| configuration	danish	default	
< row
: string
| 5 dutch
: string
| configuration	dutch	default	
< row
: string
| 5 english
: string
| configuration	english	default	
< row
: string
| 5 finnish
: string
| configuration	finnish	default	
< row
: string
| 5 french
: string
| configuration	french	default	
< row
: string
| 5 german
: string
| configuration	german	default	
< row
: string
| 5 greek
: string
| configuration	greek	default	
< row
: string
| 5 hindi
: string
| configuration	hindi	default	
< row
: string
| 5 hungarian
: string
| configuration	hungarian	default	
< row
: string
| 5 indonesian
: string
| configuration	indonesian	default	
< row
: string
| 5 irish
: string
| configuration	irish	default	
< row
: string
| 5 italian
: string
| configuration	italian	default	
< row
: string
| 5 lithuanian
: string
| configuration	lithuanian	default	
< row
: string
| 5 nepali
: string
| configuration	nepali	default	
< row
: string
| 5 norwegian
: string
| configuration	norwegian	default	
< row
: string
| 5 portuguese
: string
| configuration	portuguese	default	
< row
: string
| 5 romanian
: string
| configuration	romanian	default	
< row
: string
| 5 russian
: string
| configuration	russian	default	
< row
: string
| 5 serbian
: string
| configuration	serbian	default	
< row
: string
| 5 simple
: string
| configuration	simple	default	pinned
< row
: string
| 5 spanish
: string
| configuration	spanish	default	
< row
: string
| 5 swedish
: string
| configuration	swedish	default	
< row
: string
| 5 tamil
: string
| configuration	tamil	default	
< row
: string
| 5 turkish
: string
| configuration	turkish	default	
< row
: string
| 5 yiddish
: string
| configuration	yiddish	default	
< row
: string
| 6 arabic 0001 0001
: string
| mapping	arabic	asciiword	1	arabic_stem
< row
: string
| 6 arabic 0002 0001
: string
| mapping	arabic	word	1	arabic_stem
< row
: string
| 6 arabic 0003 0001
: string
| mapping	arabic	numword	1	simple
< row
: string
| 6 arabic 0004 0001
: string
| mapping	arabic	email	1	simple
< row
: string
| 6 arabic 0005 0001
: string
| mapping	arabic	url	1	simple
< row
: string
| 6 arabic 0006 0001
: string
| mapping	arabic	host	1	simple
< row
: string
| 6 arabic 0007 0001
: string
| mapping	arabic	sfloat	1	simple
< row
: string
| 6 arabic 0008 0001
: string
| mapping	arabic	version	1	simple
< row
: string
| 6 arabic 0009 0001
: string
| mapping	arabic	hword_numpart	1	simple
< row
: string
| 6 arabic 0010 0001
: string
| mapping	arabic	hword_part	1	arabic_stem
< row
: string
| 6 arabic 0011 0001
: string
| mapping	arabic	hword_asciipart	1	arabic_stem
< row
: string
| 6 arabic 0015 0001
: string
| mapping	arabic	numhword	1	simple
< row
: string
| 6 arabic 0016 0001
: string
| mapping	arabic	asciihword	1	arabic_stem
< row
: string
| 6 arabic 0017 0001
: string
| mapping	arabic	hword	1	arabic_stem
< row
: string
| 6 arabic 0018 0001
: string
| mapping	arabic	url_path	1	simple
< row
: string
| 6 arabic 0019 0001
: string
| mapping	arabic	file	1	simple
< row
: string
| 6 arabic 0020 0001
: string
| mapping	arabic	float	1	simple
< row
: string
| 6 arabic 0021 0001
: string
| mapping	arabic	int	1	simple
< row
: string
| 6 arabic 0022 0001
: string
| mapping	arabic	uint	1	simple
< row
: string
| 6 armenian 0001 0001
: string
| mapping	armenian	asciiword	1	armenian_stem
< row
: string
| 6 armenian 0002 0001
: string
| mapping	armenian	word	1	armenian_stem
< row
: string
| 6 armenian 0003 0001
: string
| mapping	armenian	numword	1	simple
< row
: string
| 6 armenian 0004 0001
: string
| mapping	armenian	email	1	simple
< row
: string
| 6 armenian 0005 0001
: string
| mapping	armenian	url	1	simple
< row
: string
| 6 armenian 0006 0001
: string
| mapping	armenian	host	1	simple
< row
: string
| 6 armenian 0007 0001
: string
| mapping	armenian	sfloat	1	simple
< row
: string
| 6 armenian 0008 0001
: string
| mapping	armenian	version	1	simple
< row
: string
| 6 armenian 0009 0001
: string
| mapping	armenian	hword_numpart	1	simple
< row
: string
| 6 armenian 0010 0001
: string
| mapping	armenian	hword_part	1	armenian_stem
< row
: string
| 6 armenian 0011 0001
: string
| mapping	armenian	hword_asciipart	1	armenian_stem
< row
: string
| 6 armenian 0015 0001
: string
| mapping	armenian	numhword	1	simple
< row
: string
| 6 armenian 0016 0001
: string
| mapping	armenian	asciihword	1	armenian_stem
< row
: string
| 6 armenian 0017 0001
: string
| mapping	armenian	hword	1	armenian_stem
< row
: string
| 6 armenian 0018 0001
: string
| mapping	armenian	url_path	1	simple
< row
: string
| 6 armenian 0019 0001
: string
| mapping	armenian	file	1	simple
< row
: string
| 6 armenian 0020 0001
: string
| mapping	armenian	float	1	simple
< row
: string
| 6 armenian 0021 0001
: string
| mapping	armenian	int	1	simple
< row
: string
| 6 armenian 0022 0001
: string
| mapping	armenian	uint	1	simple
< row
: string
| 6 basque 0001 0001
: string
| mapping	basque	asciiword	1	basque_stem
< row
: string
| 6 basque 0002 0001
: string
| mapping	basque	word	1	basque_stem
< row
: string
| 6 basque 0003 0001
: string
| mapping	basque	numword	1	simple
< row
: string
| 6 basque 0004 0001
: string
| mapping	basque	email	1	simple
< row
: string
| 6 basque 0005 0001
: string
| mapping	basque	url	1	simple
< row
: string
| 6 basque 0006 0001
: string
| mapping	basque	host	1	simple
< row
: string
| 6 basque 0007 0001
: string
| mapping	basque	sfloat	1	simple
< row
: string
| 6 basque 0008 0001
: string
| mapping	basque	version	1	simple
< row
: string
| 6 basque 0009 0001
: string
| mapping	basque	hword_numpart	1	simple
< row
: string
| 6 basque 0010 0001
: string
| mapping	basque	hword_part	1	basque_stem
< row
: string
| 6 basque 0011 0001
: string
| mapping	basque	hword_asciipart	1	basque_stem
< row
: string
| 6 basque 0015 0001
: string
| mapping	basque	numhword	1	simple
< row
: string
| 6 basque 0016 0001
: string
| mapping	basque	asciihword	1	basque_stem
< row
: string
| 6 basque 0017 0001
: string
| mapping	basque	hword	1	basque_stem
< row
: string
| 6 basque 0018 0001
: string
| mapping	basque	url_path	1	simple
< row
: string
| 6 basque 0019 0001
: string
| mapping	basque	file	1	simple
< row
: string
| 6 basque 0020 0001
: string
| mapping	basque	float	1	simple
< row
: string
| 6 basque 0021 0001
: string
| mapping	basque	int	1	simple
< row
: string
| 6 basque 0022 0001
: string
| mapping	basque	uint	1	simple
< row
: string
| 6 catalan 0001 0001
: string
| mapping	catalan	asciiword	1	catalan_stem
< row
: string
| 6 catalan 0002 0001
: string
| mapping	catalan	word	1	catalan_stem
< row
: string
| 6 catalan 0003 0001
: string
| mapping	catalan	numword	1	simple
< row
: string
| 6 catalan 0004 0001
: string
| mapping	catalan	email	1	simple
< row
: string
| 6 catalan 0005 0001
: string
| mapping	catalan	url	1	simple
< row
: string
| 6 catalan 0006 0001
: string
| mapping	catalan	host	1	simple
< row
: string
| 6 catalan 0007 0001
: string
| mapping	catalan	sfloat	1	simple
< row
: string
| 6 catalan 0008 0001
: string
| mapping	catalan	version	1	simple
< row
: string
| 6 catalan 0009 0001
: string
| mapping	catalan	hword_numpart	1	simple
< row
: string
| 6 catalan 0010 0001
: string
| mapping	catalan	hword_part	1	catalan_stem
< row
: string
| 6 catalan 0011 0001
: string
| mapping	catalan	hword_asciipart	1	catalan_stem
< row
: string
| 6 catalan 0015 0001
: string
| mapping	catalan	numhword	1	simple
< row
: string
| 6 catalan 0016 0001
: string
| mapping	catalan	asciihword	1	catalan_stem
< row
: string
| 6 catalan 0017 0001
: string
| mapping	catalan	hword	1	catalan_stem
< row
: string
| 6 catalan 0018 0001
: string
| mapping	catalan	url_path	1	simple
< row
: string
| 6 catalan 0019 0001
: string
| mapping	catalan	file	1	simple
< row
: string
| 6 catalan 0020 0001
: string
| mapping	catalan	float	1	simple
< row
: string
| 6 catalan 0021 0001
: string
| mapping	catalan	int	1	simple
< row
: string
| 6 catalan 0022 0001
: string
| mapping	catalan	uint	1	simple
< row
: string
| 6 danish 0001 0001
: string
| mapping	danish	asciiword	1	danish_stem
< row
: string
| 6 danish 0002 0001
: string
| mapping	danish	word	1	danish_stem
< row
: string
| 6 danish 0003 0001
: string
| mapping	danish	numword	1	simple
< row
: string
| 6 danish 0004 0001
: string
| mapping	danish	email	1	simple
< row
: string
| 6 danish 0005 0001
: string
| mapping	danish	url	1	simple
< row
: string
| 6 danish 0006 0001
: string
| mapping	danish	host	1	simple
< row
: string
| 6 danish 0007 0001
: string
| mapping	danish	sfloat	1	simple
< row
: string
| 6 danish 0008 0001
: string
| mapping	danish	version	1	simple
< row
: string
| 6 danish 0009 0001
: string
| mapping	danish	hword_numpart	1	simple
< row
: string
| 6 danish 0010 0001
: string
| mapping	danish	hword_part	1	danish_stem
< row
: string
| 6 danish 0011 0001
: string
| mapping	danish	hword_asciipart	1	danish_stem
< row
: string
| 6 danish 0015 0001
: string
| mapping	danish	numhword	1	simple
< row
: string
| 6 danish 0016 0001
: string
| mapping	danish	asciihword	1	danish_stem
< row
: string
| 6 danish 0017 0001
: string
| mapping	danish	hword	1	danish_stem
< row
: string
| 6 danish 0018 0001
: string
| mapping	danish	url_path	1	simple
< row
: string
| 6 danish 0019 0001
: string
| mapping	danish	file	1	simple
< row
: string
| 6 danish 0020 0001
: string
| mapping	danish	float	1	simple
< row
: string
| 6 danish 0021 0001
: string
| mapping	danish	int	1	simple
< row
: string
| 6 danish 0022 0001
: string
| mapping	danish	uint	1	simple
< row
: string
| 6 dutch 0001 0001
: string
| mapping	dutch	asciiword	1	dutch_stem
< row
: string
| 6 dutch 0002 0001
: string
| mapping	dutch	word	1	dutch_stem
< row
: string
| 6 dutch 0003 0001
: string
| mapping	dutch	numword	1	simple
< row
: string
| 6 dutch 0004 0001
: string
| mapping	dutch	email	1	simple
< row
: string
| 6 dutch 0005 0001
: string
| mapping	dutch	url	1	simple
< row
: string
| 6 dutch 0006 0001
: string
| mapping	dutch	host	1	simple
< row
: string
| 6 dutch 0007 0001
: string
| mapping	dutch	sfloat	1	simple
< row
: string
| 6 dutch 0008 0001
: string
| mapping	dutch	version	1	simple
< row
: string
| 6 dutch 0009 0001
: string
| mapping	dutch	hword_numpart	1	simple
< row
: string
| 6 dutch 0010 0001
: string
| mapping	dutch	hword_part	1	dutch_stem
< row
: string
| 6 dutch 0011 0001
: string
| mapping	dutch	hword_asciipart	1	dutch_stem
< row
: string
| 6 dutch 0015 0001
: string
| mapping	dutch	numhword	1	simple
< row
: string
| 6 dutch 0016 0001
: string
| mapping	dutch	asciihword	1	dutch_stem
< row
: string
| 6 dutch 0017 0001
: string
| mapping	dutch	hword	1	dutch_stem
< row
: string
| 6 dutch 0018 0001
: string
| mapping	dutch	url_path	1	simple
< row
: string
| 6 dutch 0019 0001
: string
| mapping	dutch	file	1	simple
< row
: string
| 6 dutch 0020 0001
: string
| mapping	dutch	float	1	simple
< row
: string
| 6 dutch 0021 0001
: string
| mapping	dutch	int	1	simple
< row
: string
| 6 dutch 0022 0001
: string
| mapping	dutch	uint	1	simple
< row
: string
| 6 english 0001 0001
: string
| mapping	english	asciiword	1	english_stem
< row
: string
| 6 english 0002 0001
: string
| mapping	english	word	1	english_stem
< row
: string
| 6 english 0003 0001
: string
| mapping	english	numword	1	simple
< row
: string
| 6 english 0004 0001
: string
| mapping	english	email	1	simple
< row
: string
| 6 english 0005 0001
: string
| mapping	english	url	1	simple
< row
: string
| 6 english 0006 0001
: string
| mapping	english	host	1	simple
< row
: string
| 6 english 0007 0001
: string
| mapping	english	sfloat	1	simple
< row
: string
| 6 english 0008 0001
: string
| mapping	english	version	1	simple
< row
: string
| 6 english 0009 0001
: string
| mapping	english	hword_numpart	1	simple
< row
: string
| 6 english 0010 0001
: string
| mapping	english	hword_part	1	english_stem
< row
: string
| 6 english 0011 0001
: string
| mapping	english	hword_asciipart	1	english_stem
< row
: string
| 6 english 0015 0001
: string
| mapping	english	numhword	1	simple
< row
: string
| 6 english 0016 0001
: string
| mapping	english	asciihword	1	english_stem
< row
: string
| 6 english 0017 0001
: string
| mapping	english	hword	1	english_stem
< row
: string
| 6 english 0018 0001
: string
| mapping	english	url_path	1	simple
< row
: string
| 6 english 0019 0001
: string
| mapping	english	file	1	simple
< row
: string
| 6 english 0020 0001
: string
| mapping	english	float	1	simple
< row
: string
| 6 english 0021 0001
: string
| mapping	english	int	1	simple
< row
: string
| 6 english 0022 0001
: string
| mapping	english	uint	1	simple
< row
: string
| 6 finnish 0001 0001
: string
| mapping	finnish	asciiword	1	finnish_stem
< row
: string
| 6 finnish 0002 0001
: string
| mapping	finnish	word	1	finnish_stem
< row
: string
| 6 finnish 0003 0001
: string
| mapping	finnish	numword	1	simple
< row
: string
| 6 finnish 0004 0001
: string
| mapping	finnish	email	1	simple
< row
: string
| 6 finnish 0005 0001
: string
| mapping	finnish	url	1	simple
< row
: string
| 6 finnish 0006 0001
: string
| mapping	finnish	host	1	simple
< row
: string
| 6 finnish 0007 0001
: string
| mapping	finnish	sfloat	1	simple
< row
: string
| 6 finnish 0008 0001
: string
| mapping	finnish	version	1	simple
< row
: string
| 6 finnish 0009 0001
: string
| mapping	finnish	hword_numpart	1	simple
< row
: string
| 6 finnish 0010 0001
: string
| mapping	finnish	hword_part	1	finnish_stem
< row
: string
| 6 finnish 0011 0001
: string
| mapping	finnish	hword_asciipart	1	finnish_stem
< row
: string
| 6 finnish 0015 0001
: string
| mapping	finnish	numhword	1	simple
< row
: string
| 6 finnish 0016 0001
: string
| mapping	finnish	asciihword	1	finnish_stem
< row
: string
| 6 finnish 0017 0001
: string
| mapping	finnish	hword	1	finnish_stem
< row
: string
| 6 finnish 0018 0001
: string
| mapping	finnish	url_path	1	simple
< row
: string
| 6 finnish 0019 0001
: string
| mapping	finnish	file	1	simple
< row
: string
| 6 finnish 0020 0001
: string
| mapping	finnish	float	1	simple
< row
: string
| 6 finnish 0021 0001
: string
| mapping	finnish	int	1	simple
< row
: string
| 6 finnish 0022 0001
: string
| mapping	finnish	uint	1	simple
< row
: string
| 6 french 0001 0001
: string
| mapping	french	asciiword	1	french_stem
< row
: string
| 6 french 0002 0001
: string
| mapping	french	word	1	french_stem
< row
: string
| 6 french 0003 0001
: string
| mapping	french	numword	1	simple
< row
: string
| 6 french 0004 0001
: string
| mapping	french	email	1	simple
< row
: string
| 6 french 0005 0001
: string
| mapping	french	url	1	simple
< row
: string
| 6 french 0006 0001
: string
| mapping	french	host	1	simple
< row
: string
| 6 french 0007 0001
: string
| mapping	french	sfloat	1	simple
< row
: string
| 6 french 0008 0001
: string
| mapping	french	version	1	simple
< row
: string
| 6 french 0009 0001
: string
| mapping	french	hword_numpart	1	simple
< row
: string
| 6 french 0010 0001
: string
| mapping	french	hword_part	1	french_stem
< row
: string
| 6 french 0011 0001
: string
| mapping	french	hword_asciipart	1	french_stem
< row
: string
| 6 french 0015 0001
: string
| mapping	french	numhword	1	simple
< row
: string
| 6 french 0016 0001
: string
| mapping	french	asciihword	1	french_stem
< row
: string
| 6 french 0017 0001
: string
| mapping	french	hword	1	french_stem
< row
: string
| 6 french 0018 0001
: string
| mapping	french	url_path	1	simple
< row
: string
| 6 french 0019 0001
: string
| mapping	french	file	1	simple
< row
: string
| 6 french 0020 0001
: string
| mapping	french	float	1	simple
< row
: string
| 6 french 0021 0001
: string
| mapping	french	int	1	simple
< row
: string
| 6 french 0022 0001
: string
| mapping	french	uint	1	simple
< row
: string
| 6 german 0001 0001
: string
| mapping	german	asciiword	1	german_stem
< row
: string
| 6 german 0002 0001
: string
| mapping	german	word	1	german_stem
< row
: string
| 6 german 0003 0001
: string
| mapping	german	numword	1	simple
< row
: string
| 6 german 0004 0001
: string
| mapping	german	email	1	simple
< row
: string
| 6 german 0005 0001
: string
| mapping	german	url	1	simple
< row
: string
| 6 german 0006 0001
: string
| mapping	german	host	1	simple
< row
: string
| 6 german 0007 0001
: string
| mapping	german	sfloat	1	simple
< row
: string
| 6 german 0008 0001
: string
| mapping	german	version	1	simple
< row
: string
| 6 german 0009 0001
: string
| mapping	german	hword_numpart	1	simple
< row
: string
| 6 german 0010 0001
: string
| mapping	german	hword_part	1	german_stem
< row
: string
| 6 german 0011 0001
: string
| mapping	german	hword_asciipart	1	german_stem
< row
: string
| 6 german 0015 0001
: string
| mapping	german	numhword	1	simple
< row
: string
| 6 german 0016 0001
: string
| mapping	german	asciihword	1	german_stem
< row
: string
| 6 german 0017 0001
: string
| mapping	german	hword	1	german_stem
< row
: string
| 6 german 0018 0001
: string
| mapping	german	url_path	1	simple
< row
: string
| 6 german 0019 0001
: string
| mapping	german	file	1	simple
< row
: string
| 6 german 0020 0001
: string
| mapping	german	float	1	simple
< row
: string
| 6 german 0021 0001
: string
| mapping	german	int	1	simple
< row
: string
| 6 german 0022 0001
: string
| mapping	german	uint	1	simple
< row
: string
| 6 greek 0001 0001
: string
| mapping	greek	asciiword	1	greek_stem
< row
: string
| 6 greek 0002 0001
: string
| mapping	greek	word	1	greek_stem
< row
: string
| 6 greek 0003 0001
: string
| mapping	greek	numword	1	simple
< row
: string
| 6 greek 0004 0001
: string
| mapping	greek	email	1	simple
< row
: string
| 6 greek 0005 0001
: string
| mapping	greek	url	1	simple
< row
: string
| 6 greek 0006 0001
: string
| mapping	greek	host	1	simple
< row
: string
| 6 greek 0007 0001
: string
| mapping	greek	sfloat	1	simple
< row
: string
| 6 greek 0008 0001
: string
| mapping	greek	version	1	simple
< row
: string
| 6 greek 0009 0001
: string
| mapping	greek	hword_numpart	1	simple
< row
: string
| 6 greek 0010 0001
: string
| mapping	greek	hword_part	1	greek_stem
< row
: string
| 6 greek 0011 0001
: string
| mapping	greek	hword_asciipart	1	greek_stem
< row
: string
| 6 greek 0015 0001
: string
| mapping	greek	numhword	1	simple
< row
: string
| 6 greek 0016 0001
: string
| mapping	greek	asciihword	1	greek_stem
< row
: string
| 6 greek 0017 0001
: string
| mapping	greek	hword	1	greek_stem
< row
: string
| 6 greek 0018 0001
: string
| mapping	greek	url_path	1	simple
< row
: string
| 6 greek 0019 0001
: string
| mapping	greek	file	1	simple
< row
: string
| 6 greek 0020 0001
: string
| mapping	greek	float	1	simple
< row
: string
| 6 greek 0021 0001
: string
| mapping	greek	int	1	simple
< row
: string
| 6 greek 0022 0001
: string
| mapping	greek	uint	1	simple
< row
: string
| 6 hindi 0001 0001
: string
| mapping	hindi	asciiword	1	english_stem
< row
: string
| 6 hindi 0002 0001
: string
| mapping	hindi	word	1	hindi_stem
< row
: string
| 6 hindi 0003 0001
: string
| mapping	hindi	numword	1	simple
< row
: string
| 6 hindi 0004 0001
: string
| mapping	hindi	email	1	simple
< row
: string
| 6 hindi 0005 0001
: string
| mapping	hindi	url	1	simple
< row
: string
| 6 hindi 0006 0001
: string
| mapping	hindi	host	1	simple
< row
: string
| 6 hindi 0007 0001
: string
| mapping	hindi	sfloat	1	simple
< row
: string
| 6 hindi 0008 0001
: string
| mapping	hindi	version	1	simple
< row
: string
| 6 hindi 0009 0001
: string
| mapping	hindi	hword_numpart	1	simple
< row
: string
| 6 hindi 0010 0001
: string
| mapping	hindi	hword_part	1	hindi_stem
< row
: string
| 6 hindi 0011 0001
: string
| mapping	hindi	hword_asciipart	1	english_stem
< row
: string
| 6 hindi 0015 0001
: string
| mapping	hindi	numhword	1	simple
< row
: string
| 6 hindi 0016 0001
: string
| mapping	hindi	asciihword	1	english_stem
< row
: string
| 6 hindi 0017 0001
: string
| mapping	hindi	hword	1	hindi_stem
< row
: string
| 6 hindi 0018 0001
: string
| mapping	hindi	url_path	1	simple
< row
: string
| 6 hindi 0019 0001
: string
| mapping	hindi	file	1	simple
< row
: string
| 6 hindi 0020 0001
: string
| mapping	hindi	float	1	simple
< row
: string
| 6 hindi 0021 0001
: string
| mapping	hindi	int	1	simple
< row
: string
| 6 hindi 0022 0001
: string
| mapping	hindi	uint	1	simple
< row
: string
| 6 hungarian 0001 0001
: string
| mapping	hungarian	asciiword	1	hungarian_stem
< row
: string
| 6 hungarian 0002 0001
: string
| mapping	hungarian	word	1	hungarian_stem
< row
: string
| 6 hungarian 0003 0001
: string
| mapping	hungarian	numword	1	simple
< row
: string
| 6 hungarian 0004 0001
: string
| mapping	hungarian	email	1	simple
< row
: string
| 6 hungarian 0005 0001
: string
| mapping	hungarian	url	1	simple
< row
: string
| 6 hungarian 0006 0001
: string
| mapping	hungarian	host	1	simple
< row
: string
| 6 hungarian 0007 0001
: string
| mapping	hungarian	sfloat	1	simple
< row
: string
| 6 hungarian 0008 0001
: string
| mapping	hungarian	version	1	simple
< row
: string
| 6 hungarian 0009 0001
: string
| mapping	hungarian	hword_numpart	1	simple
< row
: string
| 6 hungarian 0010 0001
: string
| mapping	hungarian	hword_part	1	hungarian_stem
< row
: string
| 6 hungarian 0011 0001
: string
| mapping	hungarian	hword_asciipart	1	hungarian_stem
< row
: string
| 6 hungarian 0015 0001
: string
| mapping	hungarian	numhword	1	simple
< row
: string
| 6 hungarian 0016 0001
: string
| mapping	hungarian	asciihword	1	hungarian_stem
< row
: string
| 6 hungarian 0017 0001
: string
| mapping	hungarian	hword	1	hungarian_stem
< row
: string
| 6 hungarian 0018 0001
: string
| mapping	hungarian	url_path	1	simple
< row
: string
| 6 hungarian 0019 0001
: string
| mapping	hungarian	file	1	simple
< row
: string
| 6 hungarian 0020 0001
: string
| mapping	hungarian	float	1	simple
< row
: string
| 6 hungarian 0021 0001
: string
| mapping	hungarian	int	1	simple
< row
: string
| 6 hungarian 0022 0001
: string
| mapping	hungarian	uint	1	simple
< row
: string
| 6 indonesian 0001 0001
: string
| mapping	indonesian	asciiword	1	indonesian_stem
< row
: string
| 6 indonesian 0002 0001
: string
| mapping	indonesian	word	1	indonesian_stem
< row
: string
| 6 indonesian 0003 0001
: string
| mapping	indonesian	numword	1	simple
< row
: string
| 6 indonesian 0004 0001
: string
| mapping	indonesian	email	1	simple
< row
: string
| 6 indonesian 0005 0001
: string
| mapping	indonesian	url	1	simple
< row
: string
| 6 indonesian 0006 0001
: string
| mapping	indonesian	host	1	simple
< row
: string
| 6 indonesian 0007 0001
: string
| mapping	indonesian	sfloat	1	simple
< row
: string
| 6 indonesian 0008 0001
: string
| mapping	indonesian	version	1	simple
< row
: string
| 6 indonesian 0009 0001
: string
| mapping	indonesian	hword_numpart	1	simple
< row
: string
| 6 indonesian 0010 0001
: string
| mapping	indonesian	hword_part	1	indonesian_stem
< row
: string
| 6 indonesian 0011 0001
: string
| mapping	indonesian	hword_asciipart	1	indonesian_stem
< row
: string
| 6 indonesian 0015 0001
: string
| mapping	indonesian	numhword	1	simple
< row
: string
| 6 indonesian 0016 0001
: string
| mapping	indonesian	asciihword	1	indonesian_stem
< row
: string
| 6 indonesian 0017 0001
: string
| mapping	indonesian	hword	1	indonesian_stem
< row
: string
| 6 indonesian 0018 0001
: string
| mapping	indonesian	url_path	1	simple
< row
: string
| 6 indonesian 0019 0001
: string
| mapping	indonesian	file	1	simple
< row
: string
| 6 indonesian 0020 0001
: string
| mapping	indonesian	float	1	simple
< row
: string
| 6 indonesian 0021 0001
: string
| mapping	indonesian	int	1	simple
< row
: string
| 6 indonesian 0022 0001
: string
| mapping	indonesian	uint	1	simple
< row
: string
| 6 irish 0001 0001
: string
| mapping	irish	asciiword	1	irish_stem
< row
: string
| 6 irish 0002 0001
: string
| mapping	irish	word	1	irish_stem
< row
: string
| 6 irish 0003 0001
: string
| mapping	irish	numword	1	simple
< row
: string
| 6 irish 0004 0001
: string
| mapping	irish	email	1	simple
< row
: string
| 6 irish 0005 0001
: string
| mapping	irish	url	1	simple
< row
: string
| 6 irish 0006 0001
: string
| mapping	irish	host	1	simple
< row
: string
| 6 irish 0007 0001
: string
| mapping	irish	sfloat	1	simple
< row
: string
| 6 irish 0008 0001
: string
| mapping	irish	version	1	simple
< row
: string
| 6 irish 0009 0001
: string
| mapping	irish	hword_numpart	1	simple
< row
: string
| 6 irish 0010 0001
: string
| mapping	irish	hword_part	1	irish_stem
< row
: string
| 6 irish 0011 0001
: string
| mapping	irish	hword_asciipart	1	irish_stem
< row
: string
| 6 irish 0015 0001
: string
| mapping	irish	numhword	1	simple
< row
: string
| 6 irish 0016 0001
: string
| mapping	irish	asciihword	1	irish_stem
< row
: string
| 6 irish 0017 0001
: string
| mapping	irish	hword	1	irish_stem
< row
: string
| 6 irish 0018 0001
: string
| mapping	irish	url_path	1	simple
< row
: string
| 6 irish 0019 0001
: string
| mapping	irish	file	1	simple
< row
: string
| 6 irish 0020 0001
: string
| mapping	irish	float	1	simple
< row
: string
| 6 irish 0021 0001
: string
| mapping	irish	int	1	simple
< row
: string
| 6 irish 0022 0001
: string
| mapping	irish	uint	1	simple
< row
: string
| 6 italian 0001 0001
: string
| mapping	italian	asciiword	1	italian_stem
< row
: string
| 6 italian 0002 0001
: string
| mapping	italian	word	1	italian_stem
< row
: string
| 6 italian 0003 0001
: string
| mapping	italian	numword	1	simple
< row
: string
| 6 italian 0004 0001
: string
| mapping	italian	email	1	simple
< row
: string
| 6 italian 0005 0001
: string
| mapping	italian	url	1	simple
< row
: string
| 6 italian 0006 0001
: string
| mapping	italian	host	1	simple
< row
: string
| 6 italian 0007 0001
: string
| mapping	italian	sfloat	1	simple
< row
: string
| 6 italian 0008 0001
: string
| mapping	italian	version	1	simple
< row
: string
| 6 italian 0009 0001
: string
| mapping	italian	hword_numpart	1	simple
< row
: string
| 6 italian 0010 0001
: string
| mapping	italian	hword_part	1	italian_stem
< row
: string
| 6 italian 0011 0001
: string
| mapping	italian	hword_asciipart	1	italian_stem
< row
: string
| 6 italian 0015 0001
: string
| mapping	italian	numhword	1	simple
< row
: string
| 6 italian 0016 0001
: string
| mapping	italian	asciihword	1	italian_stem
< row
: string
| 6 italian 0017 0001
: string
| mapping	italian	hword	1	italian_stem
< row
: string
| 6 italian 0018 0001
: string
| mapping	italian	url_path	1	simple
< row
: string
| 6 italian 0019 0001
: string
| mapping	italian	file	1	simple
< row
: string
| 6 italian 0020 0001
: string
| mapping	italian	float	1	simple
< row
: string
| 6 italian 0021 0001
: string
| mapping	italian	int	1	simple
< row
: string
| 6 italian 0022 0001
: string
| mapping	italian	uint	1	simple
< row
: string
| 6 lithuanian 0001 0001
: string
| mapping	lithuanian	asciiword	1	lithuanian_stem
< row
: string
| 6 lithuanian 0002 0001
: string
| mapping	lithuanian	word	1	lithuanian_stem
< row
: string
| 6 lithuanian 0003 0001
: string
| mapping	lithuanian	numword	1	simple
< row
: string
| 6 lithuanian 0004 0001
: string
| mapping	lithuanian	email	1	simple
< row
: string
| 6 lithuanian 0005 0001
: string
| mapping	lithuanian	url	1	simple
< row
: string
| 6 lithuanian 0006 0001
: string
| mapping	lithuanian	host	1	simple
< row
: string
| 6 lithuanian 0007 0001
: string
| mapping	lithuanian	sfloat	1	simple
< row
: string
| 6 lithuanian 0008 0001
: string
| mapping	lithuanian	version	1	simple
< row
: string
| 6 lithuanian 0009 0001
: string
| mapping	lithuanian	hword_numpart	1	simple
< row
: string
| 6 lithuanian 0010 0001
: string
| mapping	lithuanian	hword_part	1	lithuanian_stem
< row
: string
| 6 lithuanian 0011 0001
: string
| mapping	lithuanian	hword_asciipart	1	lithuanian_stem
< row
: string
| 6 lithuanian 0015 0001
: string
| mapping	lithuanian	numhword	1	simple
< row
: string
| 6 lithuanian 0016 0001
: string
| mapping	lithuanian	asciihword	1	lithuanian_stem
< row
: string
| 6 lithuanian 0017 0001
: string
| mapping	lithuanian	hword	1	lithuanian_stem
< row
: string
| 6 lithuanian 0018 0001
: string
| mapping	lithuanian	url_path	1	simple
< row
: string
| 6 lithuanian 0019 0001
: string
| mapping	lithuanian	file	1	simple
< row
: string
| 6 lithuanian 0020 0001
: string
| mapping	lithuanian	float	1	simple
< row
: string
| 6 lithuanian 0021 0001
: string
| mapping	lithuanian	int	1	simple
< row
: string
| 6 lithuanian 0022 0001
: string
| mapping	lithuanian	uint	1	simple
< row
: string
| 6 nepali 0001 0001
: string
| mapping	nepali	asciiword	1	nepali_stem
< row
: string
| 6 nepali 0002 0001
: string
| mapping	nepali	word	1	nepali_stem
< row
: string
| 6 nepali 0003 0001
: string
| mapping	nepali	numword	1	simple
< row
: string
| 6 nepali 0004 0001
: string
| mapping	nepali	email	1	simple
< row
: string
| 6 nepali 0005 0001
: string
| mapping	nepali	url	1	simple
< row
: string
| 6 nepali 0006 0001
: string
| mapping	nepali	host	1	simple
< row
: string
| 6 nepali 0007 0001
: string
| mapping	nepali	sfloat	1	simple
< row
: string
| 6 nepali 0008 0001
: string
| mapping	nepali	version	1	simple
< row
: string
| 6 nepali 0009 0001
: string
| mapping	nepali	hword_numpart	1	simple
< row
: string
| 6 nepali 0010 0001
: string
| mapping	nepali	hword_part	1	nepali_stem
< row
: string
| 6 nepali 0011 0001
: string
| mapping	nepali	hword_asciipart	1	nepali_stem
< row
: string
| 6 nepali 0015 0001
: string
| mapping	nepali	numhword	1	simple
< row
: string
| 6 nepali 0016 0001
: string
| mapping	nepali	asciihword	1	nepali_stem
< row
: string
| 6 nepali 0017 0001
: string
| mapping	nepali	hword	1	nepali_stem
< row
: string
| 6 nepali 0018 0001
: string
| mapping	nepali	url_path	1	simple
< row
: string
| 6 nepali 0019 0001
: string
| mapping	nepali	file	1	simple
< row
: string
| 6 nepali 0020 0001
: string
| mapping	nepali	float	1	simple
< row
: string
| 6 nepali 0021 0001
: string
| mapping	nepali	int	1	simple
< row
: string
| 6 nepali 0022 0001
: string
| mapping	nepali	uint	1	simple
< row
: string
| 6 norwegian 0001 0001
: string
| mapping	norwegian	asciiword	1	norwegian_stem
< row
: string
| 6 norwegian 0002 0001
: string
| mapping	norwegian	word	1	norwegian_stem
< row
: string
| 6 norwegian 0003 0001
: string
| mapping	norwegian	numword	1	simple
< row
: string
| 6 norwegian 0004 0001
: string
| mapping	norwegian	email	1	simple
< row
: string
| 6 norwegian 0005 0001
: string
| mapping	norwegian	url	1	simple
< row
: string
| 6 norwegian 0006 0001
: string
| mapping	norwegian	host	1	simple
< row
: string
| 6 norwegian 0007 0001
: string
| mapping	norwegian	sfloat	1	simple
< row
: string
| 6 norwegian 0008 0001
: string
| mapping	norwegian	version	1	simple
< row
: string
| 6 norwegian 0009 0001
: string
| mapping	norwegian	hword_numpart	1	simple
< row
: string
| 6 norwegian 0010 0001
: string
| mapping	norwegian	hword_part	1	norwegian_stem
< row
: string
| 6 norwegian 0011 0001
: string
| mapping	norwegian	hword_asciipart	1	norwegian_stem
< row
: string
| 6 norwegian 0015 0001
: string
| mapping	norwegian	numhword	1	simple
< row
: string
| 6 norwegian 0016 0001
: string
| mapping	norwegian	asciihword	1	norwegian_stem
< row
: string
| 6 norwegian 0017 0001
: string
| mapping	norwegian	hword	1	norwegian_stem
< row
: string
| 6 norwegian 0018 0001
: string
| mapping	norwegian	url_path	1	simple
< row
: string
| 6 norwegian 0019 0001
: string
| mapping	norwegian	file	1	simple
< row
: string
| 6 norwegian 0020 0001
: string
| mapping	norwegian	float	1	simple
< row
: string
| 6 norwegian 0021 0001
: string
| mapping	norwegian	int	1	simple
< row
: string
| 6 norwegian 0022 0001
: string
| mapping	norwegian	uint	1	simple
< row
: string
| 6 portuguese 0001 0001
: string
| mapping	portuguese	asciiword	1	portuguese_stem
< row
: string
| 6 portuguese 0002 0001
: string
| mapping	portuguese	word	1	portuguese_stem
< row
: string
| 6 portuguese 0003 0001
: string
| mapping	portuguese	numword	1	simple
< row
: string
| 6 portuguese 0004 0001
: string
| mapping	portuguese	email	1	simple
< row
: string
| 6 portuguese 0005 0001
: string
| mapping	portuguese	url	1	simple
< row
: string
| 6 portuguese 0006 0001
: string
| mapping	portuguese	host	1	simple
< row
: string
| 6 portuguese 0007 0001
: string
| mapping	portuguese	sfloat	1	simple
< row
: string
| 6 portuguese 0008 0001
: string
| mapping	portuguese	version	1	simple
< row
: string
| 6 portuguese 0009 0001
: string
| mapping	portuguese	hword_numpart	1	simple
< row
: string
| 6 portuguese 0010 0001
: string
| mapping	portuguese	hword_part	1	portuguese_stem
< row
: string
| 6 portuguese 0011 0001
: string
| mapping	portuguese	hword_asciipart	1	portuguese_stem
< row
: string
| 6 portuguese 0015 0001
: string
| mapping	portuguese	numhword	1	simple
< row
: string
| 6 portuguese 0016 0001
: string
| mapping	portuguese	asciihword	1	portuguese_stem
< row
: string
| 6 portuguese 0017 0001
: string
| mapping	portuguese	hword	1	portuguese_stem
< row
: string
| 6 portuguese 0018 0001
: string
| mapping	portuguese	url_path	1	simple
< row
: string
| 6 portuguese 0019 0001
: string
| mapping	portuguese	file	1	simple
< row
: string
| 6 portuguese 0020 0001
: string
| mapping	portuguese	float	1	simple
< row
: string
| 6 portuguese 0021 0001
: string
| mapping	portuguese	int	1	simple
< row
: string
| 6 portuguese 0022 0001
: string
| mapping	portuguese	uint	1	simple
< row
: string
| 6 romanian 0001 0001
: string
| mapping	romanian	asciiword	1	romanian_stem
< row
: string
| 6 romanian 0002 0001
: string
| mapping	romanian	word	1	romanian_stem
< row
: string
| 6 romanian 0003 0001
: string
| mapping	romanian	numword	1	simple
< row
: string
| 6 romanian 0004 0001
: string
| mapping	romanian	email	1	simple
< row
: string
| 6 romanian 0005 0001
: string
| mapping	romanian	url	1	simple
< row
: string
| 6 romanian 0006 0001
: string
| mapping	romanian	host	1	simple
< row
: string
| 6 romanian 0007 0001
: string
| mapping	romanian	sfloat	1	simple
< row
: string
| 6 romanian 0008 0001
: string
| mapping	romanian	version	1	simple
< row
: string
| 6 romanian 0009 0001
: string
| mapping	romanian	hword_numpart	1	simple
< row
: string
| 6 romanian 0010 0001
: string
| mapping	romanian	hword_part	1	romanian_stem
< row
: string
| 6 romanian 0011 0001
: string
| mapping	romanian	hword_asciipart	1	romanian_stem
< row
: string
| 6 romanian 0015 0001
: string
| mapping	romanian	numhword	1	simple
< row
: string
| 6 romanian 0016 0001
: string
| mapping	romanian	asciihword	1	romanian_stem
< row
: string
| 6 romanian 0017 0001
: string
| mapping	romanian	hword	1	romanian_stem
< row
: string
| 6 romanian 0018 0001
: string
| mapping	romanian	url_path	1	simple
< row
: string
| 6 romanian 0019 0001
: string
| mapping	romanian	file	1	simple
< row
: string
| 6 romanian 0020 0001
: string
| mapping	romanian	float	1	simple
< row
: string
| 6 romanian 0021 0001
: string
| mapping	romanian	int	1	simple
< row
: string
| 6 romanian 0022 0001
: string
| mapping	romanian	uint	1	simple
< row
: string
| 6 russian 0001 0001
: string
| mapping	russian	asciiword	1	english_stem
< row
: string
| 6 russian 0002 0001
: string
| mapping	russian	word	1	russian_stem
< row
: string
| 6 russian 0003 0001
: string
| mapping	russian	numword	1	simple
< row
: string
| 6 russian 0004 0001
: string
| mapping	russian	email	1	simple
< row
: string
| 6 russian 0005 0001
: string
| mapping	russian	url	1	simple
< row
: string
| 6 russian 0006 0001
: string
| mapping	russian	host	1	simple
< row
: string
| 6 russian 0007 0001
: string
| mapping	russian	sfloat	1	simple
< row
: string
| 6 russian 0008 0001
: string
| mapping	russian	version	1	simple
< row
: string
| 6 russian 0009 0001
: string
| mapping	russian	hword_numpart	1	simple
< row
: string
| 6 russian 0010 0001
: string
| mapping	russian	hword_part	1	russian_stem
< row
: string
| 6 russian 0011 0001
: string
| mapping	russian	hword_asciipart	1	english_stem
< row
: string
| 6 russian 0015 0001
: string
| mapping	russian	numhword	1	simple
< row
: string
| 6 russian 0016 0001
: string
| mapping	russian	asciihword	1	english_stem
< row
: string
| 6 russian 0017 0001
: string
| mapping	russian	hword	1	russian_stem
< row
: string
| 6 russian 0018 0001
: string
| mapping	russian	url_path	1	simple
< row
: string
| 6 russian 0019 0001
: string
| mapping	russian	file	1	simple
< row
: string
| 6 russian 0020 0001
: string
| mapping	russian	float	1	simple
< row
: string
| 6 russian 0021 0001
: string
| mapping	russian	int	1	simple
< row
: string
| 6 russian 0022 0001
: string
| mapping	russian	uint	1	simple
< row
: string
| 6 serbian 0001 0001
: string
| mapping	serbian	asciiword	1	serbian_stem
< row
: string
| 6 serbian 0002 0001
: string
| mapping	serbian	word	1	serbian_stem
< row
: string
| 6 serbian 0003 0001
: string
| mapping	serbian	numword	1	simple
< row
: string
| 6 serbian 0004 0001
: string
| mapping	serbian	email	1	simple
< row
: string
| 6 serbian 0005 0001
: string
| mapping	serbian	url	1	simple
< row
: string
| 6 serbian 0006 0001
: string
| mapping	serbian	host	1	simple
< row
: string
| 6 serbian 0007 0001
: string
| mapping	serbian	sfloat	1	simple
< row
: string
| 6 serbian 0008 0001
: string
| mapping	serbian	version	1	simple
< row
: string
| 6 serbian 0009 0001
: string
| mapping	serbian	hword_numpart	1	simple
< row
: string
| 6 serbian 0010 0001
: string
| mapping	serbian	hword_part	1	serbian_stem
< row
: string
| 6 serbian 0011 0001
: string
| mapping	serbian	hword_asciipart	1	serbian_stem
< row
: string
| 6 serbian 0015 0001
: string
| mapping	serbian	numhword	1	simple
< row
: string
| 6 serbian 0016 0001
: string
| mapping	serbian	asciihword	1	serbian_stem
< row
: string
| 6 serbian 0017 0001
: string
| mapping	serbian	hword	1	serbian_stem
< row
: string
| 6 serbian 0018 0001
: string
| mapping	serbian	url_path	1	simple
< row
: string
| 6 serbian 0019 0001
: string
| mapping	serbian	file	1	simple
< row
: string
| 6 serbian 0020 0001
: string
| mapping	serbian	float	1	simple
< row
: string
| 6 serbian 0021 0001
: string
| mapping	serbian	int	1	simple
< row
: string
| 6 serbian 0022 0001
: string
| mapping	serbian	uint	1	simple
< row
: string
| 6 simple 0001 0001
: string
| mapping	simple	asciiword	1	simple
< row
: string
| 6 simple 0002 0001
: string
| mapping	simple	word	1	simple
< row
: string
| 6 simple 0003 0001
: string
| mapping	simple	numword	1	simple
< row
: string
| 6 simple 0004 0001
: string
| mapping	simple	email	1	simple
< row
: string
| 6 simple 0005 0001
: string
| mapping	simple	url	1	simple
< row
: string
| 6 simple 0006 0001
: string
| mapping	simple	host	1	simple
< row
: string
| 6 simple 0007 0001
: string
| mapping	simple	sfloat	1	simple
< row
: string
| 6 simple 0008 0001
: string
| mapping	simple	version	1	simple
< row
: string
| 6 simple 0009 0001
: string
| mapping	simple	hword_numpart	1	simple
< row
: string
| 6 simple 0010 0001
: string
| mapping	simple	hword_part	1	simple
< row
: string
| 6 simple 0011 0001
: string
| mapping	simple	hword_asciipart	1	simple
< row
: string
| 6 simple 0015 0001
: string
| mapping	simple	numhword	1	simple
< row
: string
| 6 simple 0016 0001
: string
| mapping	simple	asciihword	1	simple
< row
: string
| 6 simple 0017 0001
: string
| mapping	simple	hword	1	simple
< row
: string
| 6 simple 0018 0001
: string
| mapping	simple	url_path	1	simple
< row
: string
| 6 simple 0019 0001
: string
| mapping	simple	file	1	simple
< row
: string
| 6 simple 0020 0001
: string
| mapping	simple	float	1	simple
< row
: string
| 6 simple 0021 0001
: string
| mapping	simple	int	1	simple
< row
: string
| 6 simple 0022 0001
: string
| mapping	simple	uint	1	simple
< row
: string
| 6 spanish 0001 0001
: string
| mapping	spanish	asciiword	1	spanish_stem
< row
: string
| 6 spanish 0002 0001
: string
| mapping	spanish	word	1	spanish_stem
< row
: string
| 6 spanish 0003 0001
: string
| mapping	spanish	numword	1	simple
< row
: string
| 6 spanish 0004 0001
: string
| mapping	spanish	email	1	simple
< row
: string
| 6 spanish 0005 0001
: string
| mapping	spanish	url	1	simple
< row
: string
| 6 spanish 0006 0001
: string
| mapping	spanish	host	1	simple
< row
: string
| 6 spanish 0007 0001
: string
| mapping	spanish	sfloat	1	simple
< row
: string
| 6 spanish 0008 0001
: string
| mapping	spanish	version	1	simple
< row
: string
| 6 spanish 0009 0001
: string
| mapping	spanish	hword_numpart	1	simple
< row
: string
| 6 spanish 0010 0001
: string
| mapping	spanish	hword_part	1	spanish_stem
< row
: string
| 6 spanish 0011 0001
: string
| mapping	spanish	hword_asciipart	1	spanish_stem
< row
: string
| 6 spanish 0015 0001
: string
| mapping	spanish	numhword	1	simple
< row
: string
| 6 spanish 0016 0001
: string
| mapping	spanish	asciihword	1	spanish_stem
< row
: string
| 6 spanish 0017 0001
: string
| mapping	spanish	hword	1	spanish_stem
< row
: string
| 6 spanish 0018 0001
: string
| mapping	spanish	url_path	1	simple
< row
: string
| 6 spanish 0019 0001
: string
| mapping	spanish	file	1	simple
< row
: string
| 6 spanish 0020 0001
: string
| mapping	spanish	float	1	simple
< row
: string
| 6 spanish 0021 0001
: string
| mapping	spanish	int	1	simple
< row
: string
| 6 spanish 0022 0001
: string
| mapping	spanish	uint	1	simple
< row
: string
| 6 swedish 0001 0001
: string
| mapping	swedish	asciiword	1	swedish_stem
< row
: string
| 6 swedish 0002 0001
: string
| mapping	swedish	word	1	swedish_stem
< row
: string
| 6 swedish 0003 0001
: string
| mapping	swedish	numword	1	simple
< row
: string
| 6 swedish 0004 0001
: string
| mapping	swedish	email	1	simple
< row
: string
| 6 swedish 0005 0001
: string
| mapping	swedish	url	1	simple
< row
: string
| 6 swedish 0006 0001
: string
| mapping	swedish	host	1	simple
< row
: string
| 6 swedish 0007 0001
: string
| mapping	swedish	sfloat	1	simple
< row
: string
| 6 swedish 0008 0001
: string
| mapping	swedish	version	1	simple
< row
: string
| 6 swedish 0009 0001
: string
| mapping	swedish	hword_numpart	1	simple
< row
: string
| 6 swedish 0010 0001
: string
| mapping	swedish	hword_part	1	swedish_stem
< row
: string
| 6 swedish 0011 0001
: string
| mapping	swedish	hword_asciipart	1	swedish_stem
< row
: string
| 6 swedish 0015 0001
: string
| mapping	swedish	numhword	1	simple
< row
: string
| 6 swedish 0016 0001
: string
| mapping	swedish	asciihword	1	swedish_stem
< row
: string
| 6 swedish 0017 0001
: string
| mapping	swedish	hword	1	swedish_stem
< row
: string
| 6 swedish 0018 0001
: string
| mapping	swedish	url_path	1	simple
< row
: string
| 6 swedish 0019 0001
: string
| mapping	swedish	file	1	simple
< row
: string
| 6 swedish 0020 0001
: string
| mapping	swedish	float	1	simple
< row
: string
| 6 swedish 0021 0001
: string
| mapping	swedish	int	1	simple
< row
: string
| 6 swedish 0022 0001
: string
| mapping	swedish	uint	1	simple
< row
: string
| 6 tamil 0001 0001
: string
| mapping	tamil	asciiword	1	tamil_stem
< row
: string
| 6 tamil 0002 0001
: string
| mapping	tamil	word	1	tamil_stem
< row
: string
| 6 tamil 0003 0001
: string
| mapping	tamil	numword	1	simple
< row
: string
| 6 tamil 0004 0001
: string
| mapping	tamil	email	1	simple
< row
: string
| 6 tamil 0005 0001
: string
| mapping	tamil	url	1	simple
< row
: string
| 6 tamil 0006 0001
: string
| mapping	tamil	host	1	simple
< row
: string
| 6 tamil 0007 0001
: string
| mapping	tamil	sfloat	1	simple
< row
: string
| 6 tamil 0008 0001
: string
| mapping	tamil	version	1	simple
< row
: string
| 6 tamil 0009 0001
: string
| mapping	tamil	hword_numpart	1	simple
< row
: string
| 6 tamil 0010 0001
: string
| mapping	tamil	hword_part	1	tamil_stem
< row
: string
| 6 tamil 0011 0001
: string
| mapping	tamil	hword_asciipart	1	tamil_stem
< row
: string
| 6 tamil 0015 0001
: string
| mapping	tamil	numhword	1	simple
< row
: string
| 6 tamil 0016 0001
: string
| mapping	tamil	asciihword	1	tamil_stem
< row
: string
| 6 tamil 0017 0001
: string
| mapping	tamil	hword	1	tamil_stem
< row
: string
| 6 tamil 0018 0001
: string
| mapping	tamil	url_path	1	simple
< row
: string
| 6 tamil 0019 0001
: string
| mapping	tamil	file	1	simple
< row
: string
| 6 tamil 0020 0001
: string
| mapping	tamil	float	1	simple
< row
: string
| 6 tamil 0021 0001
: string
| mapping	tamil	int	1	simple
< row
: string
| 6 tamil 0022 0001
: string
| mapping	tamil	uint	1	simple
< row
: string
| 6 turkish 0001 0001
: string
| mapping	turkish	asciiword	1	turkish_stem
< row
: string
| 6 turkish 0002 0001
: string
| mapping	turkish	word	1	turkish_stem
< row
: string
| 6 turkish 0003 0001
: string
| mapping	turkish	numword	1	simple
< row
: string
| 6 turkish 0004 0001
: string
| mapping	turkish	email	1	simple
< row
: string
| 6 turkish 0005 0001
: string
| mapping	turkish	url	1	simple
< row
: string
| 6 turkish 0006 0001
: string
| mapping	turkish	host	1	simple
< row
: string
| 6 turkish 0007 0001
: string
| mapping	turkish	sfloat	1	simple
< row
: string
| 6 turkish 0008 0001
: string
| mapping	turkish	version	1	simple
< row
: string
| 6 turkish 0009 0001
: string
| mapping	turkish	hword_numpart	1	simple
< row
: string
| 6 turkish 0010 0001
: string
| mapping	turkish	hword_part	1	turkish_stem
< row
: string
| 6 turkish 0011 0001
: string
| mapping	turkish	hword_asciipart	1	turkish_stem
< row
: string
| 6 turkish 0015 0001
: string
| mapping	turkish	numhword	1	simple
< row
: string
| 6 turkish 0016 0001
: string
| mapping	turkish	asciihword	1	turkish_stem
< row
: string
| 6 turkish 0017 0001
: string
| mapping	turkish	hword	1	turkish_stem
< row
: string
| 6 turkish 0018 0001
: string
| mapping	turkish	url_path	1	simple
< row
: string
| 6 turkish 0019 0001
: string
| mapping	turkish	file	1	simple
< row
: string
| 6 turkish 0020 0001
: string
| mapping	turkish	float	1	simple
< row
: string
| 6 turkish 0021 0001
: string
| mapping	turkish	int	1	simple
< row
: string
| 6 turkish 0022 0001
: string
| mapping	turkish	uint	1	simple
< row
: string
| 6 yiddish 0001 0001
: string
| mapping	yiddish	asciiword	1	yiddish_stem
< row
: string
| 6 yiddish 0002 0001
: string
| mapping	yiddish	word	1	yiddish_stem
< row
: string
| 6 yiddish 0003 0001
: string
| mapping	yiddish	numword	1	simple
< row
: string
| 6 yiddish 0004 0001
: string
| mapping	yiddish	email	1	simple
< row
: string
| 6 yiddish 0005 0001
: string
| mapping	yiddish	url	1	simple
< row
: string
| 6 yiddish 0006 0001
: string
| mapping	yiddish	host	1	simple
< row
: string
| 6 yiddish 0007 0001
: string
| mapping	yiddish	sfloat	1	simple
< row
: string
| 6 yiddish 0008 0001
: string
| mapping	yiddish	version	1	simple
< row
: string
| 6 yiddish 0009 0001
: string
| mapping	yiddish	hword_numpart	1	simple
< row
: string
| 6 yiddish 0010 0001
: string
| mapping	yiddish	hword_part	1	yiddish_stem
< row
: string
| 6 yiddish 0011 0001
: string
| mapping	yiddish	hword_asciipart	1	yiddish_stem
< row
: string
| 6 yiddish 0015 0001
: string
| mapping	yiddish	numhword	1	simple
< row
: string
| 6 yiddish 0016 0001
: string
| mapping	yiddish	asciihword	1	yiddish_stem
< row
: string
| 6 yiddish 0017 0001
: string
| mapping	yiddish	hword	1	yiddish_stem
< row
: string
| 6 yiddish 0018 0001
: string
| mapping	yiddish	url_path	1	simple
< row
: string
| 6 yiddish 0019 0001
: string
| mapping	yiddish	file	1	simple
< row
: string
| 6 yiddish 0020 0001
: string
| mapping	yiddish	float	1	simple
< row
: string
| 6 yiddish 0021 0001
: string
| mapping	yiddish	int	1	simple
< row
: string
| 6 yiddish 0022 0001
: string
| mapping	yiddish	uint	1	simple

== TestTextSearchBuiltins pg15#1
> query
| SELECT (SELECT count(*) FROM pg_ts_parser WHERE prsnamespace <> 'pg_catalog'::regnamespace)
|   + (SELECT count(*) FROM pg_ts_template WHERE tmplnamespace <> 'pg_catalog'::regnamespace)
|   + (SELECT count(*) FROM pg_ts_dict WHERE dictnamespace <> 'pg_catalog'::regnamespace)
|   + (SELECT count(*) FROM pg_ts_config WHERE cfgnamespace <> 'pg_catalog'::regnamespace)
< result
< column "?column?" "INT8"
< row
: int64 0
> query
| SELECT key, line FROM (
|   SELECT '1 ' || p.prsname AS key, concat_ws(E'\t', 'parser', p.prsname, p.prsstart::regproc, p.prstoken::regproc, p.prsend::regproc,
|       coalesce(nullif(p.prsheadline, 0)::regproc::text, ''), p.prslextype::regproc,
|       CASE WHEN CASE WHEN current_setting('server_version_num')::int >= 150000 THEN p.oid < 12000
|   ELSE EXISTS (SELECT 1 FROM pg_depend pd WHERE pd.deptype = 'p' AND pd.refclassid = 'pg_ts_parser'::regclass AND pd.refobjid = p.oid) END THEN 'pinned' ELSE '' END) AS line
|     FROM pg_ts_parser p
|   UNION ALL
|   SELECT '2 ' || p.prsname || ' ' || lpad(t.tokid::text, 4, '0'), concat_ws(E'\t', 'token', p.prsname, t.tokid, t.alias)
|     FROM pg_ts_parser p, ts_token_type(p.oid) t
|   UNION ALL
|   SELECT '3 ' || t.tmplname, concat_ws(E'\t', 'template', t.tmplname, coalesce(nullif(t.tmplinit, 0)::regproc::text, ''), t.tmpllexize::regproc,
|       CASE WHEN CASE WHEN current_setting('server_version_num')::int >= 150000 THEN t.oid < 12000
|   ELSE EXISTS (SELECT 1 FROM pg_depend pd WHERE pd.deptype = 'p' AND pd.refclassid = 'pg_ts_template'::regclass AND pd.refobjid = t.oid) END THEN 'pinned' ELSE '' END)
|     FROM pg_ts_template t
|   UNION ALL
|   SELECT '4 ' || d.dictname, concat_ws(E'\t', 'dictionary', d.dictname, t.tmplname, coalesce(d.dictinitoption, ''),
|       CASE WHEN CASE WHEN current_setting('server_version_num')::int >= 150000 THEN d.oid < 12000
|   ELSE EXISTS (SELECT 1 FROM pg_depend pd WHERE pd.deptype = 'p' AND pd.refclassid = 'pg_ts_dict'::regclass AND pd.refobjid = d.oid) END THEN 'pinned' ELSE '' END)
|     FROM pg_ts_dict d JOIN pg_ts_template t ON t.oid = d.dicttemplate
|   UNION ALL
|   SELECT '5 ' || c.cfgname, concat_ws(E'\t', 'configuration', c.cfgname, p.prsname,
|       CASE WHEN CASE WHEN current_setting('server_version_num')::int >= 150000 THEN c.oid < 12000
|   ELSE EXISTS (SELECT 1 FROM pg_depend pd WHERE pd.deptype = 'p' AND pd.refclassid = 'pg_ts_config'::regclass AND pd.refobjid = c.oid) END THEN 'pinned' ELSE '' END)
|     FROM pg_ts_config c JOIN pg_ts_parser p ON p.oid = c.cfgparser
|   UNION ALL
|   SELECT '6 ' || c.cfgname || ' ' || lpad(m.maptokentype::text, 4, '0') || ' ' || lpad(m.mapseqno::text, 4, '0'),
|       concat_ws(E'\t', 'mapping', c.cfgname, t.alias, m.mapseqno, d.dictname)
|     FROM pg_ts_config_map m JOIN pg_ts_config c ON c.oid = m.mapcfg JOIN pg_ts_dict d ON d.oid = m.mapdict
|     JOIN ts_token_type(c.cfgparser) t ON t.tokid = m.maptokentype
| ) x ORDER BY key
< result
< column "key" "TEXT"
< column "line" "TEXT"
< row
: string
| 1 default
: string
| parser	default	prsd_start	prsd_nexttoken	prsd_end	prsd_headline	prsd_lextype	pinned
< row
: string
| 2 default 0001
: string
| token	default	1	asciiword
< row
: string
| 2 default 0002
: string
| token	default	2	word
< row
: string
| 2 default 0003
: string
| token	default	3	numword
< row
: string
| 2 default 0004
: string
| token	default	4	email
< row
: string
| 2 default 0005
: string
| token	default	5	url
< row
: string
| 2 default 0006
: string
| token	default	6	host
< row
: string
| 2 default 0007
: string
| token	default	7	sfloat
< row
: string
| 2 default 0008
: string
| token	default	8	version
< row
: string
| 2 default 0009
: string
| token	default	9	hword_numpart
< row
: string
| 2 default 0010
: string
| token	default	10	hword_part
< row
: string
| 2 default 0011
: string
| token	default	11	hword_asciipart
< row
: string
| 2 default 0012
: string
| token	default	12	blank
< row
: string
| 2 default 0013
: string
| token	default	13	tag
< row
: string
| 2 default 0014
: string
| token	default	14	protocol
< row
: string
| 2 default 0015
: string
| token	default	15	numhword
< row
: string
| 2 default 0016
: string
| token	default	16	asciihword
< row
: string
| 2 default 0017
: string
| token	default	17	hword
< row
: string
| 2 default 0018
: string
| token	default	18	url_path
< row
: string
| 2 default 0019
: string
| token	default	19	file
< row
: string
| 2 default 0020
: string
| token	default	20	float
< row
: string
| 2 default 0021
: string
| token	default	21	int
< row
: string
| 2 default 0022
: string
| token	default	22	uint
< row
: string
| 2 default 0023
: string
| token	default	23	entity
< row
: string
| 3 ispell
: string
| template	ispell	dispell_init	dispell_lexize	pinned
< row
: string
| 3 simple
: string
| template	simple	dsimple_init	dsimple_lexize	pinned
< row
: string
| 3 snowball
: string
| template	snowball	dsnowball_init	dsnowball_lexize	
< row
: string
| 3 synonym
: string
| template	synonym	dsynonym_init	dsynonym_lexize	pinned
< row
: string
| 3 thesaurus
: string
| template	thesaurus	thesaurus_init	thesaurus_lexize	pinned
< row
: string
| 4 arabic_stem
: string
| dictionary	arabic_stem	snowball	language = 'arabic'	
< row
: string
| 4 armenian_stem
: string
| dictionary	armenian_stem	snowball	language = 'armenian'	
< row
: string
| 4 basque_stem
: string
| dictionary	basque_stem	snowball	language = 'basque'	
< row
: string
| 4 catalan_stem
: string
| dictionary	catalan_stem	snowball	language = 'catalan'	
< row
: string
| 4 danish_stem
: string
| dictionary	danish_stem	snowball	language = 'danish', stopwords = 'danish'	
< row
: string
| 4 dutch_stem
: string
| dictionary	dutch_stem	snowball	language = 'dutch', stopwords = 'dutch'	
< row
: string
| 4 english_stem
: string
| dictionary	english_stem	snowball	language = 'english', stopwords = 'english'	
< row
: string
| 4 finnish_stem
: string
| dictionary	finnish_stem	snowball	language = 'finnish', stopwords = 'finnish'	
< row
: string
| 4 french_stem
: string
| dictionary	french_stem	snowball	language = 'french', stopwords = 'french'	
< row
: string
| 4 german_stem
: string
| dictionary	german_stem	snowball	language = 'german', stopwords = 'german'	
< row
: string
| 4 greek_stem
: string
| dictionary	greek_stem	snowball	language = 'greek'	
< row
: string
| 4 hindi_stem
: string
| dictionary	hindi_stem	snowball	language = 'hindi'	
< row
: string
| 4 hungarian_stem
: string
| dictionary	hungarian_stem	snowball	language = 'hungarian', stopwords = 'hungarian'	
< row
: string
| 4 indonesian_stem
: string
| dictionary	indonesian_stem	snowball	language = 'indonesian'	
< row
: string
| 4 irish_stem
: string
| dictionary	irish_stem	snowball	language = 'irish'	
< row
: string
| 4 italian_stem
: string
| dictionary	italian_stem	snowball	language = 'italian', stopwords = 'italian'	
< row
: string
| 4 lithuanian_stem
: string
| dictionary	lithuanian_stem	snowball	language = 'lithuanian'	
< row
: string
| 4 nepali_stem
: string
| dictionary	nepali_stem	snowball	language = 'nepali', stopwords = 'nepali'	
< row
: string
| 4 norwegian_stem
: string
| dictionary	norwegian_stem	snowball	language = 'norwegian', stopwords = 'norwegian'	
< row
: string
| 4 portuguese_stem
: string
| dictionary	portuguese_stem	snowball	language = 'portuguese', stopwords = 'portuguese'	
< row
: string
| 4 romanian_stem
: string
| dictionary	romanian_stem	snowball	language = 'romanian'	
< row
: string
| 4 russian_stem
: string
| dictionary	russian_stem	snowball	language = 'russian', stopwords = 'russian'	
< row
: string
| 4 serbian_stem
: string
| dictionary	serbian_stem	snowball	language = 'serbian'	
< row
: string
| 4 simple
: string
| dictionary	simple	simple		pinned
< row
: string
| 4 spanish_stem
: string
| dictionary	spanish_stem	snowball	language = 'spanish', stopwords = 'spanish'	
< row
: string
| 4 swedish_stem
: string
| dictionary	swedish_stem	snowball	language = 'swedish', stopwords = 'swedish'	
< row
: string
| 4 tamil_stem
: string
| dictionary	tamil_stem	snowball	language = 'tamil'	
< row
: string
| 4 turkish_stem
: string
| dictionary	turkish_stem	snowball	language = 'turkish', stopwords = 'turkish'	
< row
: string
| 4 yiddish_stem
: string
| dictionary	yiddish_stem	snowball	language = 'yiddish'	
< row
: string
| 5 arabic
: string
| configuration	arabic	default	
< row
: string
| 5 armenian
: string
| configuration	armenian	default	
< row
: string
| 5 basque
: string
| configuration	basque	default	
< row
: string
| 5 catalan
: string
| configuration	catalan	default	
< row
: string
| 5 danish
: string
| configuration	danish	default	
< row
: string
| 5 dutch
: string
| configuration	dutch	default	
< row
: string
| 5 english
: string
| configuration	english	default	
< row
: string
| 5 finnish
: string
| configuration	finnish	default	
< row
: string
| 5 french
: string
| configuration	french	default	
< row
: string
| 5 german
: string
| configuration	german	default	
< row
: string
| 5 greek
: string
| configuration	greek	default	
< row
: string
| 5 hindi
: string
| configuration	hindi	default	
< row
: string
| 5 hungarian
: string
| configuration	hungarian	default	
< row
: string
| 5 indonesian
: string
| configuration	indonesian	default	
< row
: string
| 5 irish
: string
| configuration	irish	default	
< row
: string
| 5 italian
: string
| configuration	italian	default	
< row
: string
| 5 lithuanian
: string
| configuration	lithuanian	default	
< row
: string
| 5 nepali
: string
| configuration	nepali	default	
< row
: string
| 5 norwegian
: string
| configuration	norwegian	default	
< row
: string
| 5 portuguese
: string
| configuration	portuguese	default	
< row
: string
| 5 romanian
: string
| configuration	romanian	default	
< row
: string
| 5 russian
: string
| configuration	russian	default	
< row
: string
| 5 serbian
: string
| configuration	serbian	default	
< row
: string
| 5 simple
: string
| configuration	simple	default	pinned
< row
: string
| 5 spanish
: string
| configuration	spanish	default	
< row
: string
| 5 swedish
: string
| configuration	swedish	default	
< row
: string
| 5 tamil
: string
| configuration	tamil	default	
< row
: string
| 5 turkish
: string
| configuration	turkish	default	
< row
: string
| 5 yiddish
: string
| configuration	yiddish	default	
< row
: string
| 6 arabic 0001 0001
: string
| mapping	arabic	asciiword	1	arabic_stem
< row
: string
| 6 arabic 0002 0001
: string
| mapping	arabic	word	1	arabic_stem
< row
: string
| 6 arabic 0003 0001
: string
| mapping	arabic	numword	1	simple
< row
: string
| 6 arabic 0004 0001
: string
| mapping	arabic	email	1	simple
< row
: string
| 6 arabic 0005 0001
: string
| mapping	arabic	url	1	simple
< row
: string
| 6 arabic 0006 0001
: string
| mapping	arabic	host	1	simple
< row
: string
| 6 arabic 0007 0001
: string
| mapping	arabic	sfloat	1	simple
< row
: string
| 6 arabic 0008 0001
: string
| mapping	arabic	version	1	simple
< row
: string
| 6 arabic 0009 0001
: string
| mapping	arabic	hword_numpart	1	simple
< row
: string
| 6 arabic 0010 0001
: string
| mapping	arabic	hword_part	1	arabic_stem
< row
: string
| 6 arabic 0011 0001
: string
| mapping	arabic	hword_asciipart	1	arabic_stem
< row
: string
| 6 arabic 0015 0001
: string
| mapping	arabic	numhword	1	simple
< row
: string
| 6 arabic 0016 0001
: string
| mapping	arabic	asciihword	1	arabic_stem
< row
: string
| 6 arabic 0017 0001
: string
| mapping	arabic	hword	1	arabic_stem
< row
: string
| 6 arabic 0018 0001
: string
| mapping	arabic	url_path	1	simple
< row
: string
| 6 arabic 0019 0001
: string
| mapping	arabic	file	1	simple
< row
: string
| 6 arabic 0020 0001
: string
| mapping	arabic	float	1	simple
< row
: string
| 6 arabic 0021 0001
: string
| mapping	arabic	int	1	simple
< row
: string
| 6 arabic 0022 0001
: string
| mapping	arabic	uint	1	simple
< row
: string
| 6 armenian 0001 0001
: string
| mapping	armenian	asciiword	1	armenian_stem
< row
: string
| 6 armenian 0002 0001
: string
| mapping	armenian	word	1	armenian_stem
< row
: string
| 6 armenian 0003 0001
: string
| mapping	armenian	numword	1	simple
< row
: string
| 6 armenian 0004 0001
: string
| mapping	armenian	email	1	simple
< row
: string
| 6 armenian 0005 0001
: string
| mapping	armenian	url	1	simple
< row
: string
| 6 armenian 0006 0001
: string
| mapping	armenian	host	1	simple
< row
: string
| 6 armenian 0007 0001
: string
| mapping	armenian	sfloat	1	simple
< row
: string
| 6 armenian 0008 0001
: string
| mapping	armenian	version	1	simple
< row
: string
| 6 armenian 0009 0001
: string
| mapping	armenian	hword_numpart	1	simple
< row
: string
| 6 armenian 0010 0001
: string
| mapping	armenian	hword_part	1	armenian_stem
< row
: string
| 6 armenian 0011 0001
: string
| mapping	armenian	hword_asciipart	1	armenian_stem
< row
: string
| 6 armenian 0015 0001
: string
| mapping	armenian	numhword	1	simple
< row
: string
| 6 armenian 0016 0001
: string
| mapping	armenian	asciihword	1	armenian_stem
< row
: string
| 6 armenian 0017 0001
: string
| mapping	armenian	hword	1	armenian_stem
< row
: string
| 6 armenian 0018 0001
: string
| mapping	armenian	url_path	1	simple
< row
: string
| 6 armenian 0019 0001
: string
| mapping	armenian	file	1	simple
< row
: string
| 6 armenian 0020 0001
: string
| mapping	armenian	float	1	simple
< row
: string
| 6 armenian 0021 0001
: string
| mapping	armenian	int	1	simple
< row
: string
| 6 armenian 0022 0001
: string
| mapping	armenian	uint	1	simple
< row
: string
| 6 basque 0001 0001
: string
| mapping	basque	asciiword	1	basque_stem
< row
: string
| 6 basque 0002 0001
: string
| mapping	basque	word	1	basque_stem
< row
: string
| 6 basque 0003 0001
: string
| mapping	basque	numword	1	simple
< row
: string
| 6 basque 0004 0001
: string
| mapping	basque	email	1	simple
< row
: string
| 6 basque 0005 0001
: string
| mapping	basque	url	1	simple
< row
: string
| 6 basque 0006 0001
: string
| mapping	basque	host	1	simple
< row
: string
| 6 basque 0007 0001
: string
| mapping	basque	sfloat	1	simple
< row
: string
| 6 basque 0008 0001
: string
| mapping	basque	version	1	simple
< row
: string
| 6 basque 0009 0001
: string
| mapping	basque	hword_numpart	1	simple
< row
: string
| 6 basque 0010 0001
: string
| mapping	basque	hword_part	1	basque_stem
< row
: string
| 6 basque 0011 0001
: string
| mapping	basque	hword_asciipart	1	basque_stem
< row
: string
| 6 basque 0015 0001
: string
| mapping	basque	numhword	1	simple
< row
: string
| 6 basque 0016 0001
: string
| mapping	basque	asciihword	1	basque_stem
< row
: string
| 6 basque 0017 0001
: string
| mapping	basque	hword	1	basque_stem
< row
: string
| 6 basque 0018 0001
: string
| mapping	basque	url_path	1	simple
< row
: string
| 6 basque 0019 0001
: string
| mapping	basque	file	1	simple
< row
: string
| 6 basque 0020 0001
: string
| mapping	basque	float	1	simple
< row
: string
| 6 basque 0021 0001
: string
| mapping	basque	int	1	simple
< row
: string
| 6 basque 0022 0001
: string
| mapping	basque	uint	1	simple
< row
: string
| 6 catalan 0001 0001
: string
| mapping	catalan	asciiword	1	catalan_stem
< row
: string
| 6 catalan 0002 0001
: string
| mapping	catalan	word	1	catalan_stem
< row
: string
| 6 catalan 0003 0001
: string
| mapping	catalan	numword	1	simple
< row
: string
| 6 catalan 0004 0001
: string
| mapping	catalan	email	1	simple
< row
: string
| 6 catalan 0005 0001
: string
| mapping	catalan	url	1	simple
< row
: string
| 6 catalan 0006 0001
: string
| mapping	catalan	host	1	simple
< row
: string
| 6 catalan 0007 0001
: string
| mapping	catalan	sfloat	1	simple
< row
: string
| 6 catalan 0008 0001
: string
| mapping	catalan	version	1	simple
< row
: string
| 6 catalan 0009 0001
: string
| mapping	catalan	hword_numpart	1	simple
< row
: string
| 6 catalan 0010 0001
: string
| mapping	catalan	hword_part	1	catalan_stem
< row
: string
| 6 catalan 0011 0001
: string
| mapping	catalan	hword_asciipart	1	catalan_stem
< row
: string
| 6 catalan 0015 0001
: string
| mapping	catalan	numhword	1	simple
< row
: string
| 6 catalan 0016 0001
: string
| mapping	catalan	asciihword	1	catalan_stem
< row
: string
| 6 catalan 0017 0001
: string
| mapping	catalan	hword	1	catalan_stem
< row
: string
| 6 catalan 0018 0001
: string
| mapping	catalan	url_path	1	simple
< row
: string
| 6 catalan 0019 0001
: string
| mapping	catalan	file	1	simple
< row
: string
| 6 catalan 0020 0001
: string
| mapping	catalan	float	1	simple
< row
: string
| 6 catalan 0021 0001
: string
| mapping	catalan	int	1	simple
< row
: string
| 6 catalan 0022 0001
: string
| mapping	catalan	uint	1	simple
< row
: string
| 6 danish 0001 0001
: string
| mapping	danish	asciiword	1	danish_stem
< row
: string
| 6 danish 0002 0001
: string
| mapping	danish	word	1	danish_stem
< row
: string
| 6 danish 0003 0001
: string
| mapping	danish	numword	1	simple
< row
: string
| 6 danish 0004 0001
: string
| mapping	danish	email	1	simple
< row
: string
| 6 danish 0005 0001
: string
| mapping	danish	url	1	simple
< row
: string
| 6 danish 0006 0001
: string
| mapping	danish	host	1	simple
< row
: string
| 6 danish 0007 0001
: string
| mapping	danish	sfloat	1	simple
< row
: string
| 6 danish 0008 0001
: string
| mapping	danish	version	1	simple
< row
: string
| 6 danish 0009 0001
: string
| mapping	danish	hword_numpart	1	simple
< row
: string
| 6 danish 0010 0001
: string
| mapping	danish	hword_part	1	danish_stem
< row
: string
| 6 danish 0011 0001
: string
| mapping	danish	hword_asciipart	1	danish_stem
< row
: string
| 6 danish 0015 0001
: string
| mapping	danish	numhword	1	simple
< row
: string
| 6 danish 0016 0001
: string
| mapping	danish	asciihword	1	danish_stem
< row
: string
| 6 danish 0017 0001
: string
| mapping	danish	hword	1	danish_stem
< row
: string
| 6 danish 0018 0001
: string
| mapping	danish	url_path	1	simple
< row
: string
| 6 danish 0019 0001
: string
| mapping	danish	file	1	simple
< row
: string
| 6 danish 0020 0001
: string
| mapping	danish	float	1	simple
< row
: string
| 6 danish 0021 0001
: string
| mapping	danish	int	1	simple
< row
: string
| 6 danish 0022 0001
: string
| mapping	danish	uint	1	simple
< row
: string
| 6 dutch 0001 0001
: string
| mapping	dutch	asciiword	1	dutch_stem
< row
: string
| 6 dutch 0002 0001
: string
| mapping	dutch	word	1	dutch_stem
< row
: string
| 6 dutch 0003 0001
: string
| mapping	dutch	numword	1	simple
< row
: string
| 6 dutch 0004 0001
: string
| mapping	dutch	email	1	simple
< row
: string
| 6 dutch 0005 0001
: string
| mapping	dutch	url	1	simple
< row
: string
| 6 dutch 0006 0001
: string
| mapping	dutch	host	1	simple
< row
: string
| 6 dutch 0007 0001
: string
| mapping	dutch	sfloat	1	simple
< row
: string
| 6 dutch 0008 0001
: string
| mapping	dutch	version	1	simple
< row
: string
| 6 dutch 0009 0001
: string
| mapping	dutch	hword_numpart	1	simple
< row
: string
| 6 dutch 0010 0001
: string
| mapping	dutch	hword_part	1	dutch_stem
< row
: string
| 6 dutch 0011 0001
: string
| mapping	dutch	hword_asciipart	1	dutch_stem
< row
: string
| 6 dutch 0015 0001
: string
| mapping	dutch	numhword	1	simple
< row
: string
| 6 dutch 0016 0001
: string
| mapping	dutch	asciihword	1	dutch_stem
< row
: string
| 6 dutch 0017 0001
: string
| mapping	dutch	hword	1	dutch_stem
< row
: string
| 6 dutch 0018 0001
: string
| mapping	dutch	url_path	1	simple
< row
: string
| 6 dutch 0019 0001
: string
| mapping	dutch	file	1	simple
< row
: string
| 6 dutch 0020 0001
: string
| mapping	dutch	float	1	simple
< row
: string
| 6 dutch 0021 0001
: string
| mapping	dutch	int	1	simple
< row
: string
| 6 dutch 0022 0001
: string
| mapping	dutch	uint	1	simple
< row
: string
| 6 english 0001 0001
: string
| mapping	english	asciiword	1	english_stem
< row
: string
| 6 english 0002 0001
: string
| mapping	english	word	1	english_stem
< row
: string
| 6 english 0003 0001
: string
| mapping	english	numword	1	simple
< row
: string
| 6 english 0004 0001
: string
| mapping	english	email	1	simple
< row
: string
| 6 english 0005 0001
: string
| mapping	english	url	1	simple
< row
: string
| 6 english 0006 0001
: string
| mapping	english	host	1	simple
< row
: string
| 6 english 0007 0001
: string
| mapping	english	sfloat	1	simple
< row
: string
| 6 english 0008 0001
: string
| mapping	english	version	1	simple
< row
: string
| 6 english 0009 0001
: string
| mapping	english	hword_numpart	1	simple
< row
: string
| 6 english 0010 0001
: string
| mapping	english	hword_part	1	english_stem
< row
: string
| 6 english 0011 0001
: string
| mapping	english	hword_asciipart	1	english_stem
< row
: string
| 6 english 0015 0001
: string
| mapping	english	numhword	1	simple
< row
: string
| 6 english 0016 0001
: string
| mapping	english	asciihword	1	english_stem
< row
: string
| 6 english 0017 0001
: string
| mapping	english	hword	1	english_stem
< row
: string
| 6 english 0018 0001
: string
| mapping	english	url_path	1	simple
< row
: string
| 6 english 0019 0001
: string
| mapping	english	file	1	simple
< row
: string
| 6 english 0020 0001
: string
| mapping	english	float	1	simple
< row
: string
| 6 english 0021 0001
: string
| mapping	english	int	1	simple
< row
: string
| 6 english 0022 0001
: string
| mapping	english	uint	1	simple
< row
: string
| 6 finnish 0001 0001
: string
| mapping	finnish	asciiword	1	finnish_stem
< row
: string
| 6 finnish 0002 0001
: string
| mapping	finnish	word	1	finnish_stem
< row
: string
| 6 finnish 0003 0001
: string
| mapping	finnish	numword	1	simple
< row
: string
| 6 finnish 0004 0001
: string
| mapping	finnish	email	1	simple
< row
: string
| 6 finnish 0005 0001
: string
| mapping	finnish	url	1	simple
< row
: string
| 6 finnish 0006 0001
: string
| mapping	finnish	host	1	simple
< row
: string
| 6 finnish 0007 0001
: string
| mapping	finnish	sfloat	1	simple
< row
: string
| 6 finnish 0008 0001
: string
| mapping	finnish	version	1	simple
< row
: string
| 6 finnish 0009 0001
: string
| mapping	finnish	hword_numpart	1	simple
< row
: string
| 6 finnish 0010 0001
: string
| mapping	finnish	hword_part	1	finnish_stem
< row
: string
| 6 finnish 0011 0001
: string
| mapping	finnish	hword_asciipart	1	finnish_stem
< row
: string
| 6 finnish 0015 0001
: string
| mapping	finnish	numhword	1	simple
< row
: string
| 6 finnish 0016 0001
: string
| mapping	finnish	asciihword	1	finnish_stem
< row
: string
| 6 finnish 0017 0001
: string
| mapping	finnish	hword	1	finnish_stem
< row
: string
| 6 finnish 0018 0001
: string
| mapping	finnish	url_path	1	simple
< row
: string
| 6 finnish 0019 0001
: string
| mapping	finnish	file	1	simple
< row
: string
| 6 finnish 0020 0001
: string
| mapping	finnish	float	1	simple
< row
: string
| 6 finnish 0021 0001
: string
| mapping	finnish	int	1	simple
< row
: string
| 6 finnish 0022 0001
: string
| mapping	finnish	uint	1	simple
< row
: string
| 6 french 0001 0001
: string
| mapping	french	asciiword	1	french_stem
< row
: string
| 6 french 0002 0001
: string
| mapping	french	word	1	french_stem
< row
: string
| 6 french 0003 0001
: string
| mapping	french	numword	1	simple
< row
: string
| 6 french 0004 0001
: string
| mapping	french	email	1	simple
< row
: string
| 6 french 0005 0001
: string
| mapping	french	url	1	simple
< row
: string
| 6 french 0006 0001
: string
| mapping	french	host	1	simple
< row
: string
| 6 french 0007 0001
: string
| mapping	french	sfloat	1	simple
< row
: string
| 6 french 0008 0001
: string
| mapping	french	version	1	simple
< row
: string
| 6 french 0009 0001
: string
| mapping	french	hword_numpart	1	simple
< row
: string
| 6 french 0010 0001
: string
| mapping	french	hword_part	1	french_stem
< row
: string
| 6 french 0011 0001
: string
| mapping	french	hword_asciipart	1	french_stem
< row
: string
| 6 french 0015 0001
: string
| mapping	french	numhword	1	simple
< row
: string
| 6 french 0016 0001
: string
| mapping	french	asciihword	1	french_stem
< row
: string
| 6 french 0017 0001
: string
| mapping	french	hword	1	french_stem
< row
: string
| 6 french 0018 0001
: string
| mapping	french	url_path	1	simple
< row
: string
| 6 french 0019 0001
: string
| mapping	french	file	1	simple
< row
: string
| 6 french 0020 0001
: string
| mapping	french	float	1	simple
< row
: string
| 6 french 0021 0001
: string
| mapping	french	int	1	simple
< row
: string
| 6 french 0022 0001
: string
| mapping	french	uint	1	simple
< row
: string
| 6 german 0001 0001
: string
| mapping	german	asciiword	1	german_stem
< row
: string
| 6 german 0002 0001
: string
| mapping	german	word	1	german_stem
< row
: string
| 6 german 0003 0001
: string
| mapping	german	numword	1	simple
< row
: string
| 6 german 0004 0001
: string
| mapping	german	email	1	simple
< row
: string
| 6 german 0005 0001
: string
| mapping	german	url	1	simple
< row
: string
| 6 german 0006 0001
: string
| mapping	german	host	1	simple
< row
: string
| 6 german 0007 0001
: string
| mapping	german	sfloat	1	simple
< row
: string
| 6 german 0008 0001
: string
| mapping	german	version	1	simple
< row
: string
| 6 german 0009 0001
: string
| mapping	german	hword_numpart	1	simple
< row
: string
| 6 german 0010 0001
: string
| mapping	german	hword_part	1	german_stem
< row
: string
| 6 german 0011 0001
: string
| mapping	german	hword_asciipart	1	german_stem
< row
: string
| 6 german 0015 0001
: string
| mapping	german	numhword	1	simple
< row
: string
| 6 german 0016 0001
: string
| mapping	german	asciihword	1	german_stem
< row
: string
| 6 german 0017 0001
: string
| mapping	german	hword	1	german_stem
< row
: string
| 6 german 0018 0001
: string
| mapping	german	url_path	1	simple
< row
: string
| 6 german 0019 0001
: string
| mapping	german	file	1	simple
< row
: string
| 6 german 0020 0001
: string
| mapping	german	float	1	simple
< row
: string
| 6 german 0021 0001
: string
| mapping	german	int	1	simple
< row
: string
| 6 german 0022 0001
: string
| mapping	german	uint	1	simple
< row
: string
| 6 greek 0001 0001
: string
| mapping	greek	asciiword	1	greek_stem
< row
: string
| 6 greek 0002 0001
: string
| mapping	greek	word	1	greek_stem
< row
: string
| 6 greek 0003 0001
: string
| mapping	greek	numword	1	simple
< row
: string
| 6 greek 0004 0001
: string
| mapping	greek	email	1	simple
< row
: string
| 6 greek 0005 0001
: string
| mapping	greek	url	1	simple
< row
: string
| 6 greek 0006 0001
: string
| mapping	greek	host	1	simple
< row
: string
| 6 greek 0007 0001
: string
| mapping	greek	sfloat	1	simple
< row
: string
| 6 greek 0008 0001
: string
| mapping	greek	version	1	simple
< row
: string
| 6 greek 0009 0001
: string
| mapping	greek	hword_numpart	1	simple
< row
: string
| 6 greek 0010 0001
: string
| mapping	greek	hword_part	1	greek_stem
< row
: string
| 6 greek 0011 0001
: string
| mapping	greek	hword_asciipart	1	greek_stem
< row
: string
| 6 greek 0015 0001
: string
| mapping	greek	numhword	1	simple
< row
: string
| 6 greek 0016 0001
: string
| mapping	greek	asciihword	1	greek_stem
< row
: string
| 6 greek 0017 0001
: string
| mapping	greek	hword	1	greek_stem
< row
: string
| 6 greek 0018 0001
: string
| mapping	greek	url_path	1	simple
< row
: string
| 6 greek 0019 0001
: string
| mapping	greek	file	1	simple
< row
: string
| 6 greek 0020 0001
: string
| mapping	greek	float	1	simple
< row
: string
| 6 greek 0021 0001
: string
| mapping	greek	int	1	simple
< row
: string
| 6 greek 0022 0001
: string
| mapping	greek	uint	1	simple
< row
: string
| 6 hindi 0001 0001
: string
| mapping	hindi	asciiword	1	english_stem
< row
: string
| 6 hindi 0002 0001
: string
| mapping	hindi	word	1	hindi_stem
< row
: string
| 6 hindi 0003 0001
: string
| mapping	hindi	numword	1	simple
< row
: string
| 6 hindi 0004 0001
: string
| mapping	hindi	email	1	simple
< row
: string
| 6 hindi 0005 0001
: string
| mapping	hindi	url	1	simple
< row
: string
| 6 hindi 0006 0001
: string
| mapping	hindi	host	1	simple
< row
: string
| 6 hindi 0007 0001
: string
| mapping	hindi	sfloat	1	simple
< row
: string
| 6 hindi 0008 0001
: string
| mapping	hindi	version	1	simple
< row
: string
| 6 hindi 0009 0001
: string
| mapping	hindi	hword_numpart	1	simple
< row
: string
| 6 hindi 0010 0001
: string
| mapping	hindi	hword_part	1	hindi_stem
< row
: string
| 6 hindi 0011 0001
: string
| mapping	hindi	hword_asciipart	1	english_stem
< row
: string
| 6 hindi 0015 0001
: string
| mapping	hindi	numhword	1	simple
< row
: string
| 6 hindi 0016 0001
: string
| mapping	hindi	asciihword	1	english_stem
< row
: string
| 6 hindi 0017 0001
: string
| mapping	hindi	hword	1	hindi_stem
< row
: string
| 6 hindi 0018 0001
: string
| mapping	hindi	url_path	1	simple
< row
: string
| 6 hindi 0019 0001
: string
| mapping	hindi	file	1	simple
< row
: string
| 6 hindi 0020 0001
: string
| mapping	hindi	float	1	simple
< row
: string
| 6 hindi 0021 0001
: string
| mapping	hindi	int	1	simple
< row
: string
| 6 hindi 0022 0001
: string
| mapping	hindi	uint	1	simple
< row
: string
| 6 hungarian 0001 0001
: string
| mapping	hungarian	asciiword	1	hungarian_stem
< row
: string
| 6 hungarian 0002 0001
: string
| mapping	hungarian	word	1	hungarian_stem
< row
: string
| 6 hungarian 0003 0001
: string
| mapping	hungarian	numword	1	simple
< row
: string
| 6 hungarian 0004 0001
: string
| mapping	hungarian	email	1	simple
< row
: string
| 6 hungarian 0005 0001
: string
| mapping	hungarian	url	1	simple
< row
: string
| 6 hungarian 0006 0001
: string
| mapping	hungarian	host	1	simple
< row
: string
| 6 hungarian 0007 0001
: string
| mapping	hungarian	sfloat	1	simple
< row
: string
| 6 hungarian 0008 0001
: string
| mapping	hungarian	version	1	simple
< row
: string
| 6 hungarian 0009 0001
: string
| mapping	hungarian	hword_numpart	1	simple
< row
: string
| 6 hungarian 0010 0001
: string
| mapping	hungarian	hword_part	1	hungarian_stem
< row
: string
| 6 hungarian 0011 0001
: string
| mapping	hungarian	hword_asciipart	1	hungarian_stem
< row
: string
| 6 hungarian 0015 0001
: string
| mapping	hungarian	numhword	1	simple
< row
: string
| 6 hungarian 0016 0001
: string
| mapping	hungarian	asciihword	1	hungarian_stem
< row
: string
| 6 hungarian 0017 0001
: string
| mapping	hungarian	hword	1	hungarian_stem
< row
: string
| 6 hungarian 0018 0001
: string
| mapping	hungarian	url_path	1	simple
< row
: string
| 6 hungarian 0019 0001
: string
| mapping	hungarian	file	1	simple
< row
: string
| 6 hungarian 0020 0001
: string
| mapping	hungarian	float	1	simple
< row
: string
| 6 hungarian 0021 0001
: string
| mapping	hungarian	int	1	simple
< row
: string
| 6 hungarian 0022 0001
: string
| mapping	hungarian	uint	1	simple
< row
: string
| 6 indonesian 0001 0001
: string
| mapping	indonesian	asciiword	1	indonesian_stem
< row
: string
| 6 indonesian 0002 0001
: string
| mapping	indonesian	word	1	indonesian_stem
< row
: string
| 6 indonesian 0003 0001
: string
| mapping	indonesian	numword	1	simple
< row
: string
| 6 indonesian 0004 0001
: string
| mapping	indonesian	email	1	simple
< row
: string
| 6 indonesian 0005 0001
: string
| mapping	indonesian	url	1	simple
< row
: string
| 6 indonesian 0006 0001
: string
| mapping	indonesian	host	1	simple
< row
: string
| 6 indonesian 0007 0001
: string
| mapping	indonesian	sfloat	1	simple
< row
: string
| 6 indonesian 0008 0001
: string
| mapping	indonesian	version	1	simple
< row
: string
| 6 indonesian 0009 0001
: string
| mapping	indonesian	hword_numpart	1	simple
< row
: string
| 6 indonesian 0010 0001
: string
| mapping	indonesian	hword_part	1	indonesian_stem
< row
: string
| 6 indonesian 0011 0001
: string
| mapping	indonesian	hword_asciipart	1	indonesian_stem
< row
: string
| 6 indonesian 0015 0001
: string
| mapping	indonesian	numhword	1	simple
< row
: string
| 6 indonesian 0016 0001
: string
| mapping	indonesian	asciihword	1	indonesian_stem
< row
: string
| 6 indonesian 0017 0001
: string
| mapping	indonesian	hword	1	indonesian_stem
< row
: string
| 6 indonesian 0018 0001
: string
| mapping	indonesian	url_path	1	simple
< row
: string
| 6 indonesian 0019 0001
: string
| mapping	indonesian	file	1	simple
< row
: string
| 6 indonesian 0020 0001
: string
| mapping	indonesian	float	1	simple
< row
: string
| 6 indonesian 0021 0001
: string
| mapping	indonesian	int	1	simple
< row
: string
| 6 indonesian 0022 0001
: string
| mapping	indonesian	uint	1	simple
< row
: string
| 6 irish 0001 0001
: string
| mapping	irish	asciiword	1	irish_stem
< row
: string
| 6 irish 0002 0001
: string
| mapping	irish	word	1	irish_stem
< row
: string
| 6 irish 0003 0001
: string
| mapping	irish	numword	1	simple
< row
: string
| 6 irish 0004 0001
: string
| mapping	irish	email	1	simple
< row
: string
| 6 irish 0005 0001
: string
| mapping	irish	url	1	simple
< row
: string
| 6 irish 0006 0001
: string
| mapping	irish	host	1	simple
< row
: string
| 6 irish 0007 0001
: string
| mapping	irish	sfloat	1	simple
< row
: string
| 6 irish 0008 0001
: string
| mapping	irish	version	1	simple
< row
: string
| 6 irish 0009 0001
: string
| mapping	irish	hword_numpart	1	simple
< row
: string
| 6 irish 0010 0001
: string
| mapping	irish	hword_part	1	irish_stem
< row
: string
| 6 irish 0011 0001
: string
| mapping	irish	hword_asciipart	1	irish_stem
< row
: string
| 6 irish 0015 0001
: string
| mapping	irish	numhword	1	simple
< row
: string
| 6 irish 0016 0001
: string
| mapping	irish	asciihword	1	irish_stem
< row
: string
| 6 irish 0017 0001
: string
| mapping	irish	hword	1	irish_stem
< row
: string
| 6 irish 0018 0001
: string
| mapping	irish	url_path	1	simple
< row
: string
| 6 irish 0019 0001
: string
| mapping	irish	file	1	simple
< row
: string
| 6 irish 0020 0001
: string
| mapping	irish	float	1	simple
< row
: string
| 6 irish 0021 0001
: string
| mapping	irish	int	1	simple
< row
: string
| 6 irish 0022 0001
: string
| mapping	irish	uint	1	simple
< row
: string
| 6 italian 0001 0001
: string
| mapping	italian	asciiword	1	italian_stem
< row
: string
| 6 italian 0002 0001
: string
| mapping	italian	word	1	italian_stem
< row
: string
| 6 italian 0003 0001
: string
| mapping	italian	numword	1	simple
< row
: string
| 6 italian 0004 0001
: string
| mapping	italian	email	1	simple
< row
: string
| 6 italian 0005 0001
: string
| mapping	italian	url	1	simple
< row
: string
| 6 italian 0006 0001
: string
| mapping	italian	host	1	simple
< row
: string
| 6 italian 0007 0001
: string
| mapping	italian	sfloat	1	simple
< row
: string
| 6 italian 0008 0001
: string
| mapping	italian	version	1	simple
< row
: string
| 6 italian 0009 0001
: string
| mapping	italian	hword_numpart	1	simple
< row
: string
| 6 italian 0010 0001
: string
| mapping	italian	hword_part	1	italian_stem
< row
: string
| 6 italian 0011 0001
: string
| mapping	italian	hword_asciipart	1	italian_stem
< row
: string
| 6 italian 0015 0001
: string
| mapping	italian	numhword	1	simple
< row
: string
| 6 italian 0016 0001
: string
| mapping	italian	asciihword	1	italian_stem
< row
: string
| 6 italian 0017 0001
: string
| mapping	italian	hword	1	italian_stem
< row
: string
| 6 italian 0018 0001
: string
| mapping	italian	url_path	1	simple
< row
: string
| 6 italian 0019 0001
: string
| mapping	italian	file	1	simple
< row
: string
| 6 italian 0020 0001
: string
| mapping	italian	float	1	simple
< row
: string
| 6 italian 0021 0001
: string
| mapping	italian	int	1	simple
< row
: string
| 6 italian 0022 0001
: string
| mapping	italian	uint	1	simple
< row
: string
| 6 lithuanian 0001 0001
: string
| mapping	lithuanian	asciiword	1	lithuanian_stem
< row
: string
| 6 lithuanian 0002 0001
: string
| mapping	lithuanian	word	1	lithuanian_stem
< row
: string
| 6 lithuanian 0003 0001
: string
| mapping	lithuanian	numword	1	simple
< row
: string
| 6 lithuanian 0004 0001
: string
| mapping	lithuanian	email	1	simple
< row
: string
| 6 lithuanian 0005 0001
: string
| mapping	lithuanian	url	1	simple
< row
: string
| 6 lithuanian 0006 0001
: string
| mapping	lithuanian	host	1	simple
< row
: string
| 6 lithuanian 0007 0001
: string
| mapping	lithuanian	sfloat	1	simple
< row
: string
| 6 lithuanian 0008 0001
: string
| mapping	lithuanian	version	1	simple
< row
: string
| 6 lithuanian 0009 0001
: string
| mapping	lithuanian	hword_numpart	1	simple
< row
: string
| 6 lithuanian 0010 0001
: string
| mapping	lithuanian	hword_part	1	lithuanian_stem
< row
: string
| 6 lithuanian 0011 0001
: string
| mapping	lithuanian	hword_asciipart	1	lithuanian_stem
< row
: string
| 6 lithuanian 0015 0001
: string
| mapping	lithuanian	numhword	1	simple
< row
: string
| 6 lithuanian 0016 0001
: string
| mapping	lithuanian	asciihword	1	lithuanian_stem
< row
: string
| 6 lithuanian 0017 0001
: string
| mapping	lithuanian	hword	1	lithuanian_stem
< row
: string
| 6 lithuanian 0018 0001
: string
| mapping	lithuanian	url_path	1	simple
< row
: string
| 6 lithuanian 0019 0001
: string
| mapping	lithuanian	file	1	simple
< row
: string
| 6 lithuanian 0020 0001
: string
| mapping	lithuanian	float	1	simple
< row
: string
| 6 lithuanian 0021 0001
: string
| mapping	lithuanian	int	1	simple
< row
: string
| 6 lithuanian 0022 0001
: string
| mapping	lithuanian	uint	1	simple
< row
: string
| 6 nepali 0001 0001
: string
| mapping	nepali	asciiword	1	nepali_stem
< row
: string
| 6 nepali 0002 0001
: string
| mapping	nepali	word	1	nepali_stem
< row
: string
| 6 nepali 0003 0001
: string
| mapping	nepali	numword	1	simple
< row
: string
| 6 nepali 0004 0001
: string
| mapping	nepali	email	1	simple
< row
: string
| 6 nepali 0005 0001
: string
| mapping	nepali	url	1	simple
< row
: string
| 6 nepali 0006 0001
: string
| mapping	nepali	host	1	simple
< row
: string
| 6 nepali 0007 0001
: string
| mapping	nepali	sfloat	1	simple
< row
: string
| 6 nepali 0008 0001
: string
| mapping	nepali	version	1	simple
< row
: string
| 6 nepali 0009 0001
: string
| mapping	nepali	hword_numpart	1	simple
< row
: string
| 6 nepali 0010 0001
: string
| mapping	nepali	hword_part	1	nepali_stem
< row
: string
| 6 nepali 0011 0001
: string
| mapping	nepali	hword_asciipart	1	nepali_stem
< row
: string
| 6 nepali 0015 0001
: string
| mapping	nepali	numhword	1	simple
< row
: string
| 6 nepali 0016 0001
: string
| mapping	nepali	asciihword	1	nepali_stem
< row
: string
| 6 nepali 0017 0001
: string
| mapping	nepali	hword	1	nepali_stem
< row
: string
| 6 nepali 0018 0001
: string
| mapping	nepali	url_path	1	simple
< row
: string
| 6 nepali 0019 0001
: string
| mapping	nepali	file	1	simple
< row
: string
| 6 nepali 0020 0001
: string
| mapping	nepali	float	1	simple
< row
: string
| 6 nepali 0021 0001
: string
| mapping	nepali	int	1	simple
< row
: string
| 6 nepali 0022 0001
: string
| mapping	nepali	uint	1	simple
< row
: string
| 6 norwegian 0001 0001
: string
| mapping	norwegian	asciiword	1	norwegian_stem
< row
: string
| 6 norwegian 0002 0001
: string
| mapping	norwegian	word	1	norwegian_stem
< row
: string
| 6 norwegian 0003 0001
: string
| mapping	norwegian	numword	1	simple
< row
: string
| 6 norwegian 0004 0001
: string
| mapping	norwegian	email	1	simple
< row
: string
| 6 norwegian 0005 0001
: string
| mapping	norwegian	url	1	simple
< row
: string
| 6 norwegian 0006 0001
: string
| mapping	norwegian	host	1	simple
< row
: string
| 6 norwegian 0007 0001
: string
| mapping	norwegian	sfloat	1	simple
< row
: string
| 6 norwegian 0008 0001
: string
| mapping	norwegian	version	1	simple
< row
: string
| 6 norwegian 0009 0001
: string
| mapping	norwegian	hword_numpart	1	simple
< row
: string
| 6 norwegian 0010 0001
: string
| mapping	norwegian	hword_part	1	norwegian_stem
< row
: string
| 6 norwegian 0011 0001
: string
| mapping	norwegian	hword_asciipart	1	norwegian_stem
< row
: string
| 6 norwegian 0015 0001
: string
| mapping	norwegian	numhword	1	simple
< row
: string
| 6 norwegian 0016 0001
: string
| mapping	norwegian	asciihword	1	norwegian_stem
< row
: string
| 6 norwegian 0017 0001
: string
| mapping	norwegian	hword	1	norwegian_stem
< row
: string
| 6 norwegian 0018 0001
: string
| mapping	norwegian	url_path	1	simple
< row
: string
| 6 norwegian 0019 0001
: string
| mapping	norwegian	file	1	simple
< row
: string
| 6 norwegian 0020 0001
: string
| mapping	norwegian	float	1	simple
< row
: string
| 6 norwegian 0021 0001
: string
| mapping	norwegian	int	1	simple
< row
: string
| 6 norwegian 0022 0001
: string
| mapping	norwegian	uint	1	simple
< row
: string
| 6 portuguese 0001 0001
: string
| mapping	portuguese	asciiword	1	portuguese_stem
< row
: string
| 6 portuguese 0002 0001
: string
| mapping	portuguese	word	1	portuguese_stem
< row
: string
| 6 portuguese 0003 0001
: string
| mapping	portuguese	numword	1	simple
< row
: string
| 6 portuguese 0004 0001
: string
| mapping	portuguese	email	1	simple
< row
: string
| 6 portuguese 0005 0001
: string
| mapping	portuguese	url	1	simple
< row
: string
| 6 portuguese 0006 0001
: string
| mapping	portuguese	host	1	simple
< row
: string
| 6 portuguese 0007 0001
: string
| mapping	portuguese	sfloat	1	simple
< row
: string
| 6 portuguese 0008 0001
: string
| mapping	portuguese	version	1	simple
< row
: string
| 6 portuguese 0009 0001
: string
| mapping	portuguese	hword_numpart	1	simple
< row
: string
| 6 portuguese 0010 0001
: string
| mapping	portuguese	hword_part	1	portuguese_stem
< row
: string
| 6 portuguese 0011 0001
: string
| mapping	portuguese	hword_asciipart	1	portuguese_stem
< row
: string
| 6 portuguese 0015 0001
: string
| mapping	portuguese	numhword	1	simple
< row
: string
| 6 portuguese 0016 0001
: string
| mapping	portuguese	asciihword	1	portuguese_stem
< row
: string
| 6 portuguese 0017 0001
: string
| mapping	portuguese	hword	1	portuguese_stem
< row
: string
| 6 portuguese 0018 0001
: string
| mapping	portuguese	url_path	1	simple
< row
: string
| 6 portuguese 0019 0001
: string
| mapping	portuguese	file	1	simple
< row
: string
| 6 portuguese 0020 0001
: string
| mapping	portuguese	float	1	simple
< row
: string
| 6 portuguese 0021 0001
: string
| mapping	portuguese	int	1	simple
< row
: string
| 6 portuguese 0022 0001
: string
| mapping	portuguese	uint	1	simple
< row
: string
| 6 romanian 0001 0001
: string
| mapping	romanian	asciiword	1	romanian_stem
< row
: string
| 6 romanian 0002 0001
: string
| mapping	romanian	word	1	romanian_stem
< row
: string
| 6 romanian 0003 0001
: string
| mapping	romanian	numword	1	simple
< row
: string
| 6 romanian 0004 0001
: string
| mapping	romanian	email	1	simple
< row
: string
| 6 romanian 0005 0001
: string
| mapping	romanian	url	1	simple
< row
: string
| 6 romanian 0006 0001
: string
| mapping	romanian	host	1	simple
< row
: string
| 6 romanian 0007 0001
: string
| mapping	romanian	sfloat	1	simple
< row
: string
| 6 romanian 0008 0001
: string
| mapping	romanian	version	1	simple
< row
: string
| 6 romanian 0009 0001
: string
| mapping	romanian	hword_numpart	1	simple
< row
: string
| 6 romanian 0010 0001
: string
| mapping	romanian	hword_part	1	romanian_stem
< row
: string
| 6 romanian 0011 0001
: string
| mapping	romanian	hword_asciipart	1	romanian_stem
< row
: string
| 6 romanian 0015 0001
: string
| mapping	romanian	numhword	1	simple
< row
: string
| 6 romanian 0016 0001
: string
| mapping	romanian	asciihword	1	romanian_stem
< row
: string
| 6 romanian 0017 0001
: string
| mapping	romanian	hword	1	romanian_stem
< row
: string
| 6 romanian 0018 0001
: string
| mapping	romanian	url_path	1	simple
< row
: string
| 6 romanian 0019 0001
: string
| mapping	romanian	file	1	simple
< row
: string
| 6 romanian 0020 0001
: string
| mapping	romanian	float	1	simple
< row
: string
| 6 romanian 0021 0001
: string
| mapping	romanian	int	1	simple
< row
: string
| 6 romanian 0022 0001
: string
| mapping	romanian	uint	1	simple
< row
: string
| 6 russian 0001 0001
: string
| mapping	russian	asciiword	1	english_stem
< row
: string
| 6 russian 0002 0001
: string
| mapping	russian	word	1	russian_stem
< row
: string
| 6 russian 0003 0001
: string
| mapping	russian	numword	1	simple
< row
: string
| 6 russian 0004 0001
: string
| mapping	russian	email	1	simple
< row
: string
| 6 russian 0005 0001
: string
| mapping	russian	url	1	simple
< row
: string
| 6 russian 0006 0001
: string
| mapping	russian	host	1	simple
< row
: string
| 6 russian 0007 0001
: string
| mapping	russian	sfloat	1	simple
< row
: string
| 6 russian 0008 0001
: string
| mapping	russian	version	1	simple
< row
: string
| 6 russian 0009 0001
: string
| mapping	russian	hword_numpart	1	simple
< row
: string
| 6 russian 0010 0001
: string
| mapping	russian	hword_part	1	russian_stem
< row
: string
| 6 russian 0011 0001
: string
| mapping	russian	hword_asciipart	1	english_stem
< row
: string
| 6 russian 0015 0001
: string
| mapping	russian	numhword	1	simple
< row
: string
| 6 russian 0016 0001
: string
| mapping	russian	asciihword	1	english_stem
< row
: string
| 6 russian 0017 0001
: string
| mapping	russian	hword	1	russian_stem
< row
: string
| 6 russian 0018 0001
: string
| mapping	russian	url_path	1	simple
< row
: string
| 6 russian 0019 0001
: string
| mapping	russian	file	1	simple
< row
: string
| 6 russian 0020 0001
: string
| mapping	russian	float	1	simple
< row
: string
| 6 russian 0021 0001
: string
| mapping	russian	int	1	simple
< row
: string
| 6 russian 0022 0001
: string
| mapping	russian	uint	1	simple
< row
: string
| 6 serbian 0001 0001
: string
| mapping	serbian	asciiword	1	serbian_stem
< row
: string
| 6 serbian 0002 0001
: string
| mapping	serbian	word	1	serbian_stem
< row
: string
| 6 serbian 0003 0001
: string
| mapping	serbian	numword	1	simple
< row
: string
| 6 serbian 0004 0001
: string
| mapping	serbian	email	1	simple
< row
: string
| 6 serbian 0005 0001
: string
| mapping	serbian	url	1	simple
< row
: string
| 6 serbian 0006 0001
: string
| mapping	serbian	host	1	simple
< row
: string
| 6 serbian 0007 0001
: string
| mapping	serbian	sfloat	1	simple
< row
: string
| 6 serbian 0008 0001
: string
| mapping	serbian	version	1	simple
< row
: string
| 6 serbian 0009 0001
: string
| mapping	serbian	hword_numpart	1	simple
< row
: string
| 6 serbian 0010 0001
: string
| mapping	serbian	hword_part	1	serbian_stem
< row
: string
| 6 serbian 0011 0001
: string
| mapping	serbian	hword_asciipart	1	serbian_stem
< row
: string
| 6 serbian 0015 0001
: string
| mapping	serbian	numhword	1	simple
< row
: string
| 6 serbian 0016 0001
: string
| mapping	serbian	asciihword	1	serbian_stem
< row
: string
| 6 serbian 0017 0001
: string
| mapping	serbian	hword	1	serbian_stem
< row
: string
| 6 serbian 0018 0001
: string
| mapping	serbian	url_path	1	simple
< row
: string
| 6 serbian 0019 0001
: string
| mapping	serbian	file	1	simple
< row
: string
| 6 serbian 0020 0001
: string
| mapping	serbian	float	1	simple
< row
: string
| 6 serbian 0021 0001
: string
| mapping	serbian	int	1	simple
< row
: string
| 6 serbian 0022 0001
: string
| mapping	serbian	uint	1	simple
< row
: string
| 6 simple 0001 0001
: string
| mapping	simple	asciiword	1	simple
< row
: string
| 6 simple 0002 0001
: string
| mapping	simple	word	1	simple
< row
: string
| 6 simple 0003 0001
: string
| mapping	simple	numword	1	simple
< row
: string
| 6 simple 0004 0001
: string
| mapping	simple	email	1	simple
< row
: string
| 6 simple 0005 0001
: string
| mapping	simple	url	1	simple
< row
: string
| 6 simple 0006 0001
: string
| mapping	simple	host	1	simple
< row
: string
| 6 simple 0007 0001
: string
| mapping	simple	sfloat	1	simple
< row
: string
| 6 simple 0008 0001
: string
| mapping	simple	version	1	simple
< row
: string
| 6 simple 0009 0001
: string
| mapping	simple	hword_numpart	1	simple
< row
: string
| 6 simple 0010 0001
: string
| mapping	simple	hword_part	1	simple
< row
: string
| 6 simple 0011 0001
: string
| mapping	simple	hword_asciipart	1	simple
< row
: string
| 6 simple 0015 0001
: string
| mapping	simple	numhword	1	simple
< row
: string
| 6 simple 0016 0001
: string
| mapping	simple	asciihword	1	simple
< row
: string
| 6 simple 0017 0001
: string
| mapping	simple	hword	1	simple
< row
: string
| 6 simple 0018 0001
: string
| mapping	simple	url_path	1	simple
< row
: string
| 6 simple 0019 0001
: string
| mapping	simple	file	1	simple
< row
: string
| 6 simple 0020 0001
: string
| mapping	simple	float	1	simple
< row
: string
| 6 simple 0021 0001
: string
| mapping	simple	int	1	simple
< row
: string
| 6 simple 0022 0001
: string
| mapping	simple	uint	1	simple
< row
: string
| 6 spanish 0001 0001
: string
| mapping	spanish	asciiword	1	spanish_stem
< row
: string
| 6 spanish 0002 0001
: string
| mapping	spanish	word	1	spanish_stem
< row
: string
| 6 spanish 0003 0001
: string
| mapping	spanish	numword	1	simple
< row
: string
| 6 spanish 0004 0001
: string
| mapping	spanish	email	1	simple
< row
: string
| 6 spanish 0005 0001
: string
| mapping	spanish	url	1	simple
< row
: string
| 6 spanish 0006 0001
: string
| mapping	spanish	host	1	simple
< row
: string
| 6 spanish 0007 0001
: string
| mapping	spanish	sfloat	1	simple
< row
: string
| 6 spanish 0008 0001
: string
| mapping	spanish	version	1	simple
< row
: string
| 6 spanish 0009 0001
: string
| mapping	spanish	hword_numpart	1	simple
< row
: string
| 6 spanish 0010 0001
: string
| mapping	spanish	hword_part	1	spanish_stem
< row
: string
| 6 spanish 0011 0001
: string
| mapping	spanish	hword_asciipart	1	spanish_stem
< row
: string
| 6 spanish 0015 0001
: string
| mapping	spanish	numhword	1	simple
< row
: string
| 6 spanish 0016 0001
: string
| mapping	spanish	asciihword	1	spanish_stem
< row
: string
| 6 spanish 0017 0001
: string
| mapping	spanish	hword	1	spanish_stem
< row
: string
| 6 spanish 0018 0001
: string
| mapping	spanish	url_path	1	simple
< row
: string
| 6 spanish 0019 0001
: string
| mapping	spanish	file	1	simple
< row
: string
| 6 spanish 0020 0001
: string
| mapping	spanish	float	1	simple
< row
: string
| 6 spanish 0021 0001
: string
| mapping	spanish	int	1	simple
< row
: string
| 6 spanish 0022 0001
: string
| mapping	spanish	uint	1	simple
< row
: string
| 6 swedish 0001 0001
: string
| mapping	swedish	asciiword	1	swedish_stem
< row
: string
| 6 swedish 0002 0001
: string
| mapping	swedish	word	1	swedish_stem
< row
: string
| 6 swedish 0003 0001
: string
| mapping	swedish	numword	1	simple
< row
: string
| 6 swedish 0004 0001
: string
| mapping	swedish	email	1	simple
< row
: string
| 6 swedish 0005 0001
: string
| mapping	swedish	url	1	simple
< row
: string
| 6 swedish 0006 0001
: string
| mapping	swedish	host	1	simple
< row
: string
| 6 swedish 0007 0001
: string
| mapping	swedish	sfloat	1	simple
< row
: string
| 6 swedish 0008 0001
: string
| mapping	swedish	version	1	simple
< row
: string
| 6 swedish 0009 0001
: string
| mapping	swedish	hword_numpart	1	simple
< row
: string
| 6 swedish 0010 0001
: string
| mapping	swedish	hword_part	1	swedish_stem
< row
: string
| 6 swedish 0011 0001
: string
| mapping	swedish	hword_asciipart	1	swedish_stem
< row
: string
| 6 swedish 0015 0001
: string
| mapping	swedish	numhword	1	simple
< row
: string
| 6 swedish 0016 0001
: string
| mapping	swedish	asciihword	1	swedish_stem
< row
: string
| 6 swedish 0017 0001
: string
| mapping	swedish	hword	1	swedish_stem
< row
: string
| 6 swedish 0018 0001
: string
| mapping	swedish	url_path	1	simple
< row
: string
| 6 swedish 0019 0001
: string
| mapping	swedish	file	1	simple
< row
: string
| 6 swedish 0020 0001
: string
| mapping	swedish	float	1	simple
< row
: string
| 6 swedish 0021 0001
: string
| mapping	swedish	int	1	simple
< row
: string
| 6 swedish 0022 0001
: string
| mapping	swedish	uint	1	simple
< row
: string
| 6 tamil 0001 0001
: string
| mapping	tamil	asciiword	1	tamil_stem
< row
: string
| 6 tamil 0002 0001
: string
| mapping	tamil	word	1	tamil_stem
< row
: string
| 6 tamil 0003 0001
: string
| mapping	tamil	numword	1	simple
< row
: string
| 6 tamil 0004 0001
: string
| mapping	tamil	email	1	simple
< row
: string
| 6 tamil 0005 0001
: string
| mapping	tamil	url	1	simple
< row
: string
| 6 tamil 0006 0001
: string
| mapping	tamil	host	1	simple
< row
: string
| 6 tamil 0007 0001
: string
| mapping	tamil	sfloat	1	simple
< row
: string
| 6 tamil 0008 0001
: string
| mapping	tamil	version	1	simple
< row
: string
| 6 tamil 0009 0001
: string
| mapping	tamil	hword_numpart	1	simple
< row
: string
| 6 tamil 0010 0001
: string
| mapping	tamil	hword_part	1	tamil_stem
< row
: string
| 6 tamil 0011 0001
: string
| mapping	tamil	hword_asciipart	1	tamil_stem
< row
: string
| 6 tamil 0015 0001
: string
| mapping	tamil	numhword	1	simple
< row
: string
| 6 tamil 0016 0001
: string
| mapping	tamil	asciihword	1	tamil_stem
< row
: string
| 6 tamil 0017 0001
: string
| mapping	tamil	hword	1	tamil_stem
< row
: string
| 6 tamil 0018 0001
: string
| mapping	tamil	url_path	1	simple
< row
: string
| 6 tamil 0019 0001
: string
| mapping	tamil	file	1	simple
< row
: string
| 6 tamil 0020 0001
: string
| mapping	tamil	float	1	simple
< row
: string
| 6 tamil 0021 0001
: string
| mapping	tamil	int	1	simple
< row
: string
| 6 tamil 0022 0001
: string
| mapping	tamil	uint	1	simple
< row
: string
| 6 turkish 0001 0001
: string
| mapping	turkish	asciiword	1	turkish_stem
< row
: string
| 6 turkish 0002 0001
: string
| mapping	turkish	word	1	turkish_stem
< row
: string
| 6 turkish 0003 0001
: string
| mapping	turkish	numword	1	simple
< row
: string
| 6 turkish 0004 0001
: string
| mapping	turkish	email	1	simple
< row
: string
| 6 turkish 0005 0001
: string
| mapping	turkish	url	1	simple
< row
: string
| 6 turkish 0006 0001
: string
| mapping	turkish	host	1	simple
< row
: string
| 6 turkish 0007 0001
: string
| mapping	turkish	sfloat	1	simple
< row
: string
| 6 turkish 0008 0001
: string
| mapping	turkish	version	1	simple
< row
: string
| 6 turkish 0009 0001
: string
| mapping	turkish	hword_numpart	1	simple
< row
: string
| 6 turkish 0010 0001
: string
| mapping	turkish	hword_part	1	turkish_stem
< row
: string
| 6 turkish 0011 0001
: string
| mapping	turkish	hword_asciipart	1	turkish_stem
< row
: string
| 6 turkish 0015 0001
: string
| mapping	turkish	numhword	1	simple
< row
: string
| 6 turkish 0016 0001
: string
| mapping	turkish	asciihword	1	turkish_stem
< row
: string
| 6 turkish 0017 0001
: string
| mapping	turkish	hword	1	turkish_stem
< row
: string
| 6 turkish 0018 0001
: string
| mapping	turkish	url_path	1	simple
< row
: string
| 6 turkish 0019 0001
: string
| mapping	turkish	file	1	simple
< row
: string
| 6 turkish 0020 0001
: string
| mapping	turkish	float	1	simple
< row
: string
| 6 turkish 0021 0001
: string
| mapping	turkish	int	1	simple
< row
: string
| 6 turkish 0022 0001
: string
| mapping	turkish	uint	1	simple
< row
: string
| 6 yiddish 0001 0001
: string
| mapping	yiddish	asciiword	1	yiddish_stem
< row
: string
| 6 yiddish 0002 0001
: string
| mapping	yiddish	word	1	yiddish_stem
< row
: string
| 6 yiddish 0003 0001
: string
| mapping	yiddish	numword	1	simple
< row
: string
| 6 yiddish 0004 0001
: string
| mapping	yiddish	email	1	simple
< row
: string
| 6 yiddish 0005 0001
: string
| mapping	yiddish	url	1	simple
< row
: string
| 6 yiddish 0006 0001
: string
| mapping	yiddish	host	1	simple
< row
: string
| 6 yiddish 0007 0001
: string
| mapping	yiddish	sfloat	1	simple
< row
: string
| 6 yiddish 0008 0001
: string
| mapping	yiddish	version	1	simple
< row
: string
| 6 yiddish 0009 0001
: string
| mapping	yiddish	hword_numpart	1	simple
< row
: string
| 6 yiddish 0010 0001
: string
| mapping	yiddish	hword_part	1	yiddish_stem
< row
: string
| 6 yiddish 0011 0001
: string
| mapping	yiddish	hword_asciipart	1	yiddish_stem
< row
: string
| 6 yiddish 0015 0001
: string
| mapping	yiddish	numhword	1	simple
< row
: string
| 6 yiddish 0016 0001
: string
| mapping	yiddish	asciihword	1	yiddish_stem
< row
: string
| 6 yiddish 0017 0001
: string
| mapping	yiddish	hword	1	yiddish_stem
< row
: string
| 6 yiddish 0018 0001
: string
| mapping	yiddish	url_path	1	simple
< row
: string
| 6 yiddish 0019 0001
: string
| mapping	yiddish	file	1	simple
< row
: string
| 6 yiddish 0020 0001
: string
| mapping	yiddish	float	1	simple
< row
: string
| 6 yiddish 0021 0001
: string
| mapping	yiddish	int	1	simple
< row
: string
| 6 yiddish 0022 0001
: string
| mapping	yiddish	uint	1	simple

== TestTextSearchBuiltins pg16#1
> query
| SELECT (SELECT count(*) FROM pg_ts_parser WHERE prsnamespace <> 'pg_catalog'::regnamespace)
|   + (SELECT count(*) FROM pg_ts_template WHERE tmplnamespace <> 'pg_catalog'::regnamespace)
|   + (SELECT count(*) FROM pg_ts_dict WHERE dictnamespace <> 'pg_catalog'::regnamespace)
|   + (SELECT count(*) FROM pg_ts_config WHERE cfgnamespace <> 'pg_catalog'::regnamespace)
< result
< column "?column?" "INT8"
< row
: int64 0
> query
| SELECT key, line FROM (
|   SELECT '1 ' || p.prsname AS key, concat_ws(E'\t', 'parser', p.prsname, p.prsstart::regproc, p.prstoken::regproc, p.prsend::regproc,
|       coalesce(nullif(p.prsheadline, 0)::regproc::text, ''), p.prslextype::regproc,
|       CASE WHEN CASE WHEN current_setting('server_version_num')::int >= 150000 THEN p.oid < 12000
|   ELSE EXISTS (SELECT 1 FROM pg_depend pd WHERE pd.deptype = 'p' AND pd.refclassid = 'pg_ts_parser'::regclass AND pd.refobjid = p.oid) END THEN 'pinned' ELSE '' END) AS line
|     FROM pg_ts_parser p
|   UNION ALL
|   SELECT '2 ' || p.prsname || ' ' || lpad(t.tokid::text, 4, '0'), concat_ws(E'\t', 'token', p.prsname, t.tokid, t.alias)
|     FROM pg_ts_parser p, ts_token_type(p.oid) t
|   UNION ALL
|   SELECT '3 ' || t.tmplname, concat_ws(E'\t', 'template', t.tmplname, coalesce(nullif(t.tmplinit, 0)::regproc::text, ''), t.tmpllexize::regproc,
|       CASE WHEN CASE WHEN current_setting('server_version_num')::int >= 150000 THEN t.oid < 12000
|   ELSE EXISTS (SELECT 1 FROM pg_depend pd WHERE pd.deptype = 'p' AND pd.refclassid = 'pg_ts_template'::regclass AND pd.refobjid = t.oid) END THEN 'pinned' ELSE '' END)
|     FROM pg_ts_template t
|   UNION ALL
|   SELECT '4 ' || d.dictname, concat_ws(E'\t', 'dictionary', d.dictname, t.tmplname, coalesce(d.dictinitoption, ''),
|       CASE WHEN CASE WHEN current_setting('server_version_num')::int >= 150000 THEN d.oid < 12000
|   ELSE EXISTS (SELECT 1 FROM pg_depend pd WHERE pd.deptype = 'p' AND pd.refclassid = 'pg_ts_dict'::regclass AND pd.refobjid = d.oid) END THEN 'pinned' ELSE '' END)
|     FROM pg_ts_dict d JOIN pg_ts_template t ON t.oid = d.dicttemplate
|   UNION ALL
|   SELECT '5 ' || c.cfgname, concat_ws(E'\t', 'configuration', c.cfgname, p.prsname,
|       CASE WHEN CASE WHEN current_setting('server_version_num')::int >= 150000 THEN c.oid < 12000
|   ELSE EXISTS (SELECT 1 FROM pg_depend pd WHERE pd.deptype = 'p' AND pd.refclassid = 'pg_ts_config'::regclass AND pd.refobjid = c.oid) END THEN 'pinned' ELSE '' END)
|     FROM pg_ts_config c JOIN pg_ts_parser p ON p.oid = c.cfgparser
|   UNION ALL
|   SELECT '6 ' || c.cfgname || ' ' || lpad(m.maptokentype::text, 4, '0') || ' ' || lpad(m.mapseqno::text, 4, '0'),
|       concat_ws(E'\t', 'mapping', c.cfgname, t.alias, m.mapseqno, d.dictname)
|     FROM pg_ts_config_map m JOIN pg_ts_config c ON c.oid = m.mapcfg JOIN pg_ts_dict d ON d.oid = m.mapdict
|     JOIN ts_token_type(c.cfgparser) t ON t.tokid = m.maptokentype
| ) x ORDER BY key
< result
< column "key" "TEXT"
< column "line" "TEXT"
< row
: string
| 1 default
: string
| parser	default	prsd_start	prsd_nexttoken	prsd_end	prsd_headline	prsd_lextype	pinned
< row
: string
| 2 default 0001
: string
| token	default	1	asciiword
< row
: string
| 2 default 0002
: string
| token	default	2	word
< row
: string
| 2 default 0003
: string
| token	default	3	numword
< row
: string
| 2 default 0004
: string
| token	default	4	email
< row
: string
| 2 default 0005
: string
| token	default	5	url
< row
: string
| 2 default 0006
: string
| token	default	6	host
< row
: string
| 2 default 0007
: string
| token	default	7	sfloat
< row
: string
| 2 default 0008
: string
| token	default	8	version
< row
: string
| 2 default 0009
: string
| token	default	9	hword_numpart
< row
: string
| 2 default 0010
: string
| token	default	10	hword_part
< row
: string
| 2 default 0011
: string
| token	default	11	hword_asciipart
< row
: string
| 2 default 0012
: string
| token	default	12	blank
< row
: string
| 2 default 0013
: string
| token	default	13	tag
< row
: string
| 2 default 0014
: string
| token	default	14	protocol
< row
: string
| 2 default 0015
: string
| token	default	15	numhword
< row
: string
| 2 default 0016
: string
| token	default	16	asciihword
< row
: string
| 2 default 0017
: string
| token	default	17	hword
< row
: string
| 2 default 0018
: string
| token	default	18	url_path
< row
: string
| 2 default 0019
: string
| token	default	19	file
< row
: string
| 2 default 0020
: string
| token	default	20	float
< row
: string
| 2 default 0021
: string
| token	default	21	int
< row
: string
| 2 default 0022
: string
| token	default	22	uint
< row
: string
| 2 default 0023
: string
| token	default	23	entity
< row
: string
| 3 ispell
: string
| template	ispell	dispell_init	dispell_lexize	pinned
< row
: string
| 3 simple
: string
| template	simple	dsimple_init	dsimple_lexize	pinned
< row
: string
| 3 snowball
: string
| template	snowball	dsnowball_init	dsnowball_lexize	
< row
: string
| 3 synonym
: string
| template	synonym	dsynonym_init	dsynonym_lexize	pinned
< row
: string
| 3 thesaurus
: string
| template	thesaurus	thesaurus_init	thesaurus_lexize	pinned
< row
: string
| 4 arabic_stem
: string
| dictionary	arabic_stem	snowball	language = 'arabic'	
< row
: string
| 4 armenian_stem
: string
| dictionary	armenian_stem	snowball	language = 'armenian'	
< row
: string
| 4 basque_stem
: string
| dictionary	basque_stem	snowball	language = 'basque'	
< row
: string
| 4 catalan_stem
: string
| dictionary	catalan_stem	snowball	language = 'catalan'	
< row
: string
| 4 danish_stem
: string
| dictionary	danish_stem	snowball	language = 'danish', stopwords = 'danish'	
< row
: string
| 4 dutch_stem
: string
| dictionary	dutch_stem	snowball	language = 'dutch', stopwords = 'dutch'	
< row
: string
| 4 english_stem
: string
| dictionary	english_stem	snowball	language = 'english', stopwords = 'english'	
< row
: string
| 4 finnish_stem
: string
| dictionary	finnish_stem	snowball	language = 'finnish', stopwords = 'finnish'	
< row
: string
| 4 french_stem
: string
| dictionary	french_stem	snowball	language = 'french', stopwords = 'french'	
< row
: string
| 4 german_stem
: string
| dictionary	german_stem	snowball	language = 'german', stopwords = 'german'	
< row
: string
| 4 greek_stem
: string
| dictionary	greek_stem	snowball	language = 'greek'	
< row
: string
| 4 hindi_stem
: string
| dictionary	hindi_stem	snowball	language = 'hindi'	
< row
: string
| 4 hungarian_stem
: string
| dictionary	hungarian_stem	snowball	language = 'hungarian', stopwords = 'hungarian'	
< row
: string
| 4 indonesian_stem
: string
| dictionary	indonesian_stem	snowball	language = 'indonesian'	
< row
: string
| 4 irish_stem
: string
| dictionary	irish_stem	snowball	language = 'irish'	
< row
: string
| 4 italian_stem
: string
| dictionary	italian_stem	snowball	language = 'italian', stopwords = 'italian'	
< row
: string
| 4 lithuanian_stem
: string
| dictionary	lithuanian_stem	snowball	language = 'lithuanian'	
< row
: string
| 4 nepali_stem
: string
| dictionary	nepali_stem	snowball	language = 'nepali', stopwords = 'nepali'	
< row
: string
| 4 norwegian_stem
: string
| dictionary	norwegian_stem	snowball	language = 'norwegian', stopwords = 'norwegian'	
< row
: string
| 4 portuguese_stem
: string
| dictionary	portuguese_stem	snowball	language = 'portuguese', stopwords = 'portuguese'	
< row
: string
| 4 romanian_stem
: string
| dictionary	romanian_stem	snowball	language = 'romanian'	
< row
: string
| 4 russian_stem
: string
| dictionary	russian_stem	snowball	language = 'russian', stopwords = 'russian'	
< row
: string
| 4 serbian_stem
: string
| dictionary	serbian_stem	snowball	language = 'serbian'	
< row
: string
| 4 simple
: string
| dictionary	simple	simple		pinned
< row
: string
| 4 spanish_stem
: string
| dictionary	spanish_stem	snowball	language = 'spanish', stopwords = 'spanish'	
< row
: string
| 4 swedish_stem
: string
| dictionary	swedish_stem	snowball	language = 'swedish', stopwords = 'swedish'	
< row
: string
| 4 tamil_stem
: string
| dictionary	tamil_stem	snowball	language = 'tamil'	
< row
: string
| 4 turkish_stem
: string
| dictionary	turkish_stem	snowball	language = 'turkish', stopwords = 'turkish'	
< row
: string
| 4 yiddish_stem
: string
| dictionary	yiddish_stem	snowball	language = 'yiddish'	
< row
: string
| 5 arabic
: string
| configuration	arabic	default	
< row
: string
| 5 armenian
: string
| configuration	armenian	default	
< row
: string
| 5 basque
: string
| configuration	basque	default	
< row
: string
| 5 catalan
: string
| configuration	catalan	default	
< row
: string
| 5 danish
: string
| configuration	danish	default	
< row
: string
| 5 dutch
: string
| configuration	dutch	default	
< row
: string
| 5 english
: string
| configuration	english	default	
< row
: string
| 5 finnish
: string
| configuration	finnish	default	
< row
: string
| 5 french
: string
| configuration	french	default	
< row
: string
| 5 german
: string
| configuration	german	default	
< row
: string
| 5 greek
: string
| configuration	greek	default	
< row
: string
| 5 hindi
: string
| configuration	hindi	default	
< row
: string
| 5 hungarian
: string
| configuration	hungarian	default	
< row
: string
| 5 indonesian
: string
| configuration	indonesian	default	
< row
: string
| 5 irish
: string
| configuration	irish	default	
< row
: string
| 5 italian
: string
| configuration	italian	default	
< row
: string
| 5 lithuanian
: string
| configuration	lithuanian	default	
< row
: string
| 5 nepali
: string
| configuration	nepali	default	
< row
: string
| 5 norwegian
: string
| configuration	norwegian	default	
< row
: string
| 5 portuguese
: string
| configuration	portuguese	default	
< row
: string
| 5 romanian
: string
| configuration	romanian	default	
< row
: string
| 5 russian
: string
| configuration	russian	default	
< row
: string
| 5 serbian
: string
| configuration	serbian	default	
< row
: string
| 5 simple
: string
| configuration	simple	default	pinned
< row
: string
| 5 spanish
: string
| configuration	spanish	default	
< row
: string
| 5 swedish
: string
| configuration	swedish	default	
< row
: string
| 5 tamil
: string
| configuration	tamil	default	
< row
: string
| 5 turkish
: string
| configuration	turkish	default	
< row
: string
| 5 yiddish
: string
| configuration	yiddish	default	
< row
: string
| 6 arabic 0001 0001
: string
| mapping	arabic	asciiword	1	arabic_stem
< row
: string
| 6 arabic 0002 0001
: string
| mapping	arabic	word	1	arabic_stem
< row
: string
| 6 arabic 0003 0001
: string
| mapping	arabic	numword	1	simple
< row
: string
| 6 arabic 0004 0001
: string
| mapping	arabic	email	1	simple
< row
: string
| 6 arabic 0005 0001
: string
| mapping	arabic	url	1	simple
< row
: string
| 6 arabic 0006 0001
: string
| mapping	arabic	host	1	simple
< row
: string
| 6 arabic 0007 0001
: string
| mapping	arabic	sfloat	1	simple
< row
: string
| 6 arabic 0008 0001
: string
| mapping	arabic	version	1	simple
< row
: string
| 6 arabic 0009 0001
: string
| mapping	arabic	hword_numpart	1	simple
< row
: string
| 6 arabic 0010 0001
: string
| mapping	arabic	hword_part	1	arabic_stem
< row
: string
| 6 arabic 0011 0001
: string
| mapping	arabic	hword_asciipart	1	arabic_stem
< row
: string
| 6 arabic 0015 0001
: string
| mapping	arabic	numhword	1	simple
< row
: string
| 6 arabic 0016 0001
: string
| mapping	arabic	asciihword	1	arabic_stem
< row
: string
| 6 arabic 0017 0001
: string
| mapping	arabic	hword	1	arabic_stem
< row
: string
| 6 arabic 0018 0001
: string
| mapping	arabic	url_path	1	simple
< row
: string
| 6 arabic 0019 0001
: string
| mapping	arabic	file	1	simple
< row
: string
| 6 arabic 0020 0001
: string
| mapping	arabic	float	1	simple
< row
: string
| 6 arabic 0021 0001
: string
| mapping	arabic	int	1	simple
< row
: string
| 6 arabic 0022 0001
: string
| mapping	arabic	uint	1	simple
< row
: string
| 6 armenian 0001 0001
: string
| mapping	armenian	asciiword	1	armenian_stem
< row
: string
| 6 armenian 0002 0001
: string
| mapping	armenian	word	1	armenian_stem
< row
: string
| 6 armenian 0003 0001
: string
| mapping	armenian	numword	1	simple
< row
: string
| 6 armenian 0004 0001
: string
| mapping	armenian	email	1	simple
< row
: string
| 6 armenian 0005 0001
: string
| mapping	armenian	url	1	simple
< row
: string
| 6 armenian 0006 0001
: string
| mapping	armenian	host	1	simple
< row
: string
| 6 armenian 0007 0001
: string
| mapping	armenian	sfloat	1	simple
< row
: string
| 6 armenian 0008 0001
: string
| mapping	armenian	version	1	simple
< row
: string
| 6 armenian 0009 0001
: string
| mapping	armenian	hword_numpart	1	simple
< row
: string
| 6 armenian 0010 0001
: string
| mapping	armenian	hword_part	1	armenian_stem
< row
: string
| 6 armenian 0011 0001
: string
| mapping	armenian	hword_asciipart	1	armenian_stem
< row
: string
| 6 armenian 0015 0001
: string
| mapping	armenian	numhword	1	simple
< row
: string
| 6 armenian 0016 0001
: string
| mapping	armenian	asciihword	1	armenian_stem
< row
: string
| 6 armenian 0017 0001
: string
| mapping	armenian	hword	1	armenian_stem
< row
: string
| 6 armenian 0018 0001
: string
| mapping	armenian	url_path	1	simple
< row
: string
| 6 armenian 0019 0001
: string
| mapping	armenian	file	1	simple
< row
: string
| 6 armenian 0020 0001
: string
| mapping	armenian	float	1	simple
< row
: string
| 6 armenian 0021 0001
: string
| mapping	armenian	int	1	simple
< row
: string
| 6 armenian 0022 0001
: string
| mapping	armenian	uint	1	simple
< row
: string
| 6 basque 0001 0001
: string
| mapping	basque	asciiword	1	basque_stem
< row
: string
| 6 basque 0002 0001
: string
| mapping	basque	word	1	basque_stem
< row
: string
| 6 basque 0003 0001
: string
| mapping	basque	numword	1	simple
< row
: string
| 6 basque 0004 0001
: string
| mapping	basque	email	1	simple
< row
: string
| 6 basque 0005 0001
: string
| mapping	basque	url	1	simple
< row
: string
| 6 basque 0006 0001
: string
| mapping	basque	host	1	simple
< row
: string
| 6 basque 0007 0001
: string
| mapping	basque	sfloat	1	simple
< row
: string
| 6 basque 0008 0001
: string
| mapping	basque	version	1	simple
< row
: string
| 6 basque 0009 0001
: string
| mapping	basque	hword_numpart	1	simple
< row
: string
| 6 basque 0010 0001
: string
| mapping	basque	hword_part	1	basque_stem
< row
: string
| 6 basque 0011 0001
: string
| mapping	basque	hword_asciipart	1	basque_stem
< row
: string
| 6 basque 0015 0001
: string
| mapping	basque	numhword	1	simple
< row
: string
| 6 basque 0016 0001
: string
| mapping	basque	asciihword	1	basque_stem
< row
: string
| 6 basque 0017 0001
: string
| mapping	basque	hword	1	basque_stem
< row
: string
| 6 basque 0018 0001
: string
| mapping	basque	url_path	1	simple
< row
: string
| 6 basque 0019 0001
: string
| mapping	basque	file	1	simple
< row
: string
| 6 basque 0020 0001
: string
| mapping	basque	float	1	simple
< row
: string
| 6 basque 0021 0001
: string
| mapping	basque	int	1	simple
< row
: string
| 6 basque 0022 0001
: string
| mapping	basque	uint	1	simple
< row
: string
| 6 catalan 0001 0001
: string
| mapping	catalan	asciiword	1	catalan_stem
< row
: string
| 6 catalan 0002 0001
: string
| mapping	catalan	word	1	catalan_stem
< row
: string
| 6 catalan 0003 0001
: string
| mapping	catalan	numword	1	simple
< row
: string
| 6 catalan 0004 0001
: string
| mapping	catalan	email	1	simple
< row
: string
| 6 catalan 0005 0001
: string
| mapping	catalan	url	1	simple
< row
: string
| 6 catalan 0006 0001
: string
| mapping	catalan	host	1	simple
< row
: string
| 6 catalan 0007 0001
: string
| mapping	catalan	sfloat	1	simple
< row
: string
| 6 catalan 0008 0001
: string
| mapping	catalan	version	1	simple
< row
: string
| 6 catalan 0009 0001
: string
| mapping	catalan	hword_numpart	1	simple
< row
: string
| 6 catalan 0010 0001
: string
| mapping	catalan	hword_part	1	catalan_stem
< row
: string
| 6 catalan 0011 0001
: string
| mapping	catalan	hword_asciipart	1	catalan_stem
< row
: string
| 6 catalan 0015 0001
: string
| mapping	catalan	numhword	1	simple
< row
: string
| 6 catalan 0016 0001
: string
| mapping	catalan	asciihword	1	catalan_stem
< row
: string
| 6 catalan 0017 0001
: string
| mapping	catalan	hword	1	catalan_stem
< row
: string
| 6 catalan 0018 0001
: string
| mapping	catalan	url_path	1	simple
< row
: string
| 6 catalan 0019 0001
: string
| mapping	catalan	file	1	simple
< row
: string
| 6 catalan 0020 0001
: string
| mapping	catalan	float	1	simple
< row
: string
| 6 catalan 0021 0001
: string
| mapping	catalan	int	1	simple
< row
: string
| 6 catalan 0022 0001
: string
| mapping	catalan	uint	1	simple
< row
: string
| 6 danish 0001 0001
: string
| mapping	danish	asciiword	1	danish_stem
< row
: string
| 6 danish 0002 0001
: string
| mapping	danish	word	1	danish_stem
< row
: string
| 6 danish 0003 0001
: string
| mapping	danish	numword	1	simple
< row
: string
| 6 danish 0004 0001
: string
| mapping	danish	email	1	simple
< row
: string
| 6 danish 0005 0001
: string
| mapping	danish	url	1	simple
< row
: string
| 6 danish 0006 0001
: string
| mapping	danish	host	1	simple
< row
: string
| 6 danish 0007 0001
: string
| mapping	danish	sfloat	1	simple
< row
: string
| 6 danish 0008 0001
: string
| mapping	danish	version	1	simple
< row
: string
| 6 danish 0009 0001
: string
| mapping	danish	hword_numpart	1	simple
< row
: string
| 6 danish 0010 0001
: string
| mapping	danish	hword_part	1	danish_stem
< row
: string
| 6 danish 0011 0001
: string
| mapping	danish	hword_asciipart	1	danish_stem
< row
: string
| 6 danish 0015 0001
: string
| mapping	danish	numhword	1	simple
< row
: string
| 6 danish 0016 0001
: string
| mapping	danish	asciihword	1	danish_stem
< row
: string
| 6 danish 0017 0001
: string
| mapping	danish	hword	1	danish_stem
< row
: string
| 6 danish 0018 0001
: string
| mapping	danish	url_path	1	simple
< row
: string
| 6 danish 0019 0001
: string
| mapping	danish	file	1	simple
< row
: string
| 6 danish 0020 0001
: string
| mapping	danish	float	1	simple
< row
: string
| 6 danish 0021 0001
: string
| mapping	danish	int	1	simple
< row
: string
| 6 danish 0022 0001
: string
| mapping	danish	uint	1	simple
< row
: string
| 6 dutch 0001 0001
: string
| mapping	dutch	asciiword	1	dutch_stem
< row
: string
| 6 dutch 0002 0001
: string
| mapping	dutch	word	1	dutch_stem
< row
: string
| 6 dutch 0003 0001
: string
| mapping	dutch	numword	1	simple
< row
: string
| 6 dutch 0004 0001
: string
| mapping	dutch	email	1	simple
< row
: string
| 6 dutch 0005 0001
: string
| mapping	dutch	url	1	simple
< row
: string
| 6 dutch 0006 0001
: string
| mapping	dutch	host	1	simple
< row
: string
| 6 dutch 0007 0001
: string
| mapping	dutch	sfloat	1	simple
< row
: string
| 6 dutch 0008 0001
: string
| mapping	dutch	version	1	simple
< row
: string
| 6 dutch 0009 0001
: string
| mapping	dutch	hword_numpart	1	simple
< row
: string
| 6 dutch 0010 0001
: string
| mapping	dutch	hword_part	1	dutch_stem
< row
: string
| 6 dutch 0011 0001
: string
| mapping	dutch	hword_asciipart	1	dutch_stem
< row
: string
| 6 dutch 0015 0001
: string
| mapping	dutch	numhword	1	simple
< row
: string
| 6 dutch 0016 0001
: string
| mapping	dutch	asciihword	1	dutch_stem
< row
: string
| 6 dutch 0017 0001
: string
| mapping	dutch	hword	1	dutch_stem
< row
: string
| 6 dutch 0018 0001
: string
| mapping	dutch	url_path	1	simple
< row
: string
| 6 dutch 0019 0001
: string
| mapping	dutch	file	1	simple
< row
: string
| 6 dutch 0020 0001
: string
| mapping	dutch	float	1	simple
< row
: string
| 6 dutch 0021 0001
: string
| mapping	dutch	int	1	simple
< row
: string
| 6 dutch 0022 0001
: string
| mapping	dutch	uint	1	simple
< row
: string
| 6 english 0001 0001
: string
| mapping	english	asciiword	1	english_stem
< row
: string
| 6 english 0002 0001
: string
| mapping	english	word	1	english_stem
< row
: string
| 6 english 0003 0001
: string
| mapping	english	numword	1	simple
< row
: string
| 6 english 0004 0001
: string
| mapping	english	email	1	simple
< row
: string
| 6 english 0005 0001
: string
| mapping	english	url	1	simple
< row
: string
| 6 english 0006 0001
: string
| mapping	english	host	1	simple
< row
: string
| 6 english 0007 0001
: string
| mapping	english	sfloat	1	simple
< row
: string
| 6 english 0008 0001
: string
| mapping	english	version	1	simple
< row
: string
| 6 english 0009 0001
: string
| mapping	english	hword_numpart	1	simple
< row
: string
| 6 english 0010 0001
: string
| mapping	english	hword_part	1	english_stem
< row
: string
| 6 english 0011 0001
: string
| mapping	english	hword_asciipart	1	english_stem
< row
: string
| 6 english 0015 0001
: string
| mapping	english	numhword	1	simple
< row
: string
| 6 english 0016 0001
: string
| mapping	english	asciihword	1	english_stem
< row
: string
| 6 english 0017 0001
: string
| mapping	english	hword	1	english_stem
< row
: string
| 6 english 0018 0001
: string
| mapping	english	url_path	1	simple
< row
: string
| 6 english 0019 0001
: string
| mapping	english	file	1	simple
< row
: string
| 6 english 0020 0001
: string
| mapping	english	float	1	simple
< row
: string
| 6 english 0021 0001
: string
| mapping	english	int	1	simple
< row
: string
| 6 english 0022 0001
: string
| mapping	english	uint	1	simple
< row
: string
| 6 finnish 0001 0001
: string
| mapping	finnish	asciiword	1	finnish_stem
< row
: string
| 6 finnish 0002 0001
: string
| mapping	finnish	word	1	finnish_stem
< row
: string
| 6 finnish 0003 0001
: string
| mapping	finnish	numword	1	simple
< row
: string
| 6 finnish 0004 0001
: string
| mapping	finnish	email	1	simple
< row
: string
| 6 finnish 0005 0001
: string
| mapping	finnish	url	1	simple
< row
: string
| 6 finnish 0006 0001
: string
| mapping	finnish	host	1	simple
< row
: string
| 6 finnish 0007 0001
: string
| mapping	finnish	sfloat	1	simple
< row
: string
| 6 finnish 0008 0001
: string
| mapping	finnish	version	1	simple
< row
: string
| 6 finnish 0009 0001
: string
| mapping	finnish	hword_numpart	1	simple
< row
: string
| 6 finnish 0010 0001
: string
| mapping	finnish	hword_part	1	finnish_stem
< row
: string
| 6 finnish 0011 0001
: string
| mapping	finnish	hword_asciipart	1	finnish_stem
< row
: string
| 6 finnish 0015 0001
: string
| mapping	finnish	numhword	1	simple
< row
: string
| 6 finnish 0016 0001
: string
| mapping	finnish	asciihword	1	finnish_stem
< row
: string
| 6 finnish 0017 0001
: string
| mapping	finnish	hword	1	finnish_stem
< row
: string
| 6 finnish 0018 0001
: string
| mapping	finnish	url_path	1	simple
< row
: string
| 6 finnish 0019 0001
: string
| mapping	finnish	file	1	simple
< row
: string
| 6 finnish 0020 0001
: string
| mapping	finnish	float	1	simple
< row
: string
| 6 finnish 0021 0001
: string
| mapping	finnish	int	1	simple
< row
: string
| 6 finnish 0022 0001
: string
| mapping	finnish	uint	1	simple
< row
: string
| 6 french 0001 0001
: string
| mapping	french	asciiword	1	french_stem
< row
: string
| 6 french 0002 0001
: string
| mapping	french	word	1	french_stem
< row
: string
| 6 french 0003 0001
: string
| mapping	french	numword	1	simple
< row
: string
| 6 french 0004 0001
: string
| mapping	french	email	1	simple
< row
: string
| 6 french 0005 0001
: string
| mapping	french	url	1	simple
< row
: string
| 6 french 0006 0001
: string
| mapping	french	host	1	simple
< row
: string
| 6 french 0007 0001
: string
| mapping	french	sfloat	1	simple
< row
: string
| 6 french 0008 0001
: string
| mapping	french	version	1	simple
< row
: string
| 6 french 0009 0001
: string
| mapping	french	hword_numpart	1	simple
< row
: string
| 6 french 0010 0001
: string
| mapping	french	hword_part	1	french_stem
< row
: string
| 6 french 0011 0001
: string
| mapping	french	hword_asciipart	1	french_stem
< row
: string
| 6 french 0015 0001
: string
| mapping	french	numhword	1	simple
< row
: string
| 6 french 0016 0001
: string
| mapping	french	asciihword	1	french_stem
< row
: string
| 6 french 0017 0001
: string
| mapping	french	hword	1	french_stem
< row
: string
| 6 french 0018 0001
: string
| mapping	french	url_path	1	simple
< row
: string
| 6 french 0019 0001
: string
| mapping	french	file	1	simple
< row
: string
| 6 french 0020 0001
: string
| mapping	french	float	1	simple
< row
: string
| 6 french 0021 0001
: string
| mapping	french	int	1	simple
< row
: string
| 6 french 0022 0001
: string
| mapping	french	uint	1	simple
< row
: string
| 6 german 0001 0001
: string
| mapping	german	asciiword	1	german_stem
< row
: string
| 6 german 0002 0001
: string
| mapping	german	word	1	german_stem
< row
: string
| 6 german 0003 0001
: string
| mapping	german	numword	1	simple
< row
: string
| 6 german 0004 0001
: string
| mapping	german	email	1	simple
< row
: string
| 6 german 0005 0001
: string
| mapping	german	url	1	simple
< row
: string
| 6 german 0006 0001
: string
| mapping	german	host	1	simple
< row
: string
| 6 german 0007 0001
: string
| mapping	german	sfloat	1	simple
< row
: string
| 6 german 0008 0001
: string
| mapping	german	version	1	simple
< row
: string
| 6 german 0009 0001
: string
| mapping	german	hword_numpart	1	simple
< row
: string
| 6 german 0010 0001
: string
| mapping	german	hword_part	1	german_stem
< row
: string
| 6 german 0011 0001
: string
| mapping	german	hword_asciipart	1	german_stem
< row
: string
| 6 german 0015 0001
: string
| mapping	german	numhword	1	simple
< row
: string
| 6 german 0016 0001
: string
| mapping	german	asciihword	1	german_stem
< row
: string
| 6 german 0017 0001
: string
| mapping	german	hword	1	german_stem
< row
: string
| 6 german 0018 0001
: string
| mapping	german	url_path	1	simple
< row
: string
| 6 german 0019 0001
: string
| mapping	german	file	1	simple
< row
: string
| 6 german 0020 0001
: string
| mapping	german	float	1	simple
< row
: string
| 6 german 0021 0001
: string
| mapping	german	int	1	simple
< row
: string
| 6 german 0022 0001
: string
| mapping	german	uint	1	simple
< row
: string
| 6 greek 0001 0001
: string
| mapping	greek	asciiword	1	greek_stem
< row
: string
| 6 greek 0002 0001
: string
| mapping	greek	word	1	greek_stem
< row
: string
| 6 greek 0003 0001
: string
| mapping	greek	numword	1	simple
< row
: string
| 6 greek 0004 0001
: string
| mapping	greek	email	1	simple
< row
: string
| 6 greek 0005 0001
: string
| mapping	greek	url	1	simple
< row
: string
| 6 greek 0006 0001
: string
| mapping	greek	host	1	simple
< row
: string
| 6 greek 0007 0001
: string
| mapping	greek	sfloat	1	simple
< row
: string
| 6 greek 0008 0001
: string
| mapping	greek	version	1	simple
< row
: string
| 6 greek 0009 0001
: string
| mapping	greek	hword_numpart	1	simple
< row
: string
| 6 greek 0010 0001
: string
| mapping	greek	hword_part	1	greek_stem
< row
: string
| 6 greek 0011 0001
: string
| mapping	greek	hword_asciipart	1	greek_stem
< row
: string
| 6 greek 0015 0001
: string
| mapping	greek	numhword	1	simple
< row
: string
| 6 greek 0016 0001
: string
| mapping	greek	asciihword	1	greek_stem
< row
: string
| 6 greek 0017 0001
: string
| mapping	greek	hword	1	greek_stem
< row
: string
| 6 greek 0018 0001
: string
| mapping	greek	url_path	1	simple
< row
: string
| 6 greek 0019 0001
: string
| mapping	greek	file	1	simple
< row
: string
| 6 greek 0020 0001
: string
| mapping	greek	float	1	simple
< row
: string
| 6 greek 0021 0001
: string
| mapping	greek	int	1	simple
< row
: string
| 6 greek 0022 0001
: string
| mapping	greek	uint	1	simple
< row
: string
| 6 hindi 0001 0001
: string
| mapping	hindi	asciiword	1	english_stem
< row
: string
| 6 hindi 0002 0001
: string
| mapping	hindi	word	1	hindi_stem
< row
: string
| 6 hindi 0003 0001
: string
| mapping	hindi	numword	1	simple
< row
: string
| 6 hindi 0004 0001
: string
| mapping	hindi	email	1	simple
< row
: string
| 6 hindi 0005 0001
: string
| mapping	hindi	url	1	simple
< row
: string
| 6 hindi 0006 0001
: string
| mapping	hindi	host	1	simple
< row
: string
| 6 hindi 0007 0001
: string
| mapping	hindi	sfloat	1	simple
< row
: string
| 6 hindi 0008 0001
: string
| mapping	hindi	version	1	simple
< row
: string
| 6 hindi 0009 0001
: string
| mapping	hindi	hword_numpart	1	simple
< row
: string
| 6 hindi 0010 0001
: string
| mapping	hindi	hword_part	1	hindi_stem
< row
: string
| 6 hindi 0011 0001
: string
| mapping	hindi	hword_asciipart	1	english_stem
< row
: string
| 6 hindi 0015 0001
: string
| mapping	hindi	numhword	1	simple
< row
: string
| 6 hindi 0016 0001
: string
| mapping	hindi	asciihword	1	english_stem
< row
: string
| 6 hindi 0017 0001
: string
| mapping	hindi	hword	1	hindi_stem
< row
: string
| 6 hindi 0018 0001
: string
| mapping	hindi	url_path	1	simple
< row
: string
| 6 hindi 0019 0001
: string
| mapping	hindi	file	1	simple
< row
: string
| 6 hindi 0020 0001
: string
| mapping	hindi	float	1	simple
< row
: string
| 6 hindi 0021 0001
: string
| mapping	hindi	int	1	simple
< row
: string
| 6 hindi 0022 0001
: string
| mapping	hindi	uint	1	simple
< row
: string
| 6 hungarian 0001 0001
: string
| mapping	hungarian	asciiword	1	hungarian_stem
< row
: string
| 6 hungarian 0002 0001
: string
| mapping	hungarian	word	1	hungarian_stem
< row
: string
| 6 hungarian 0003 0001
: string
| mapping	hungarian	numword	1	simple
< row
: string
| 6 hungarian 0004 0001
: string
| mapping	hungarian	email	1	simple
< row
: string
| 6 hungarian 0005 0001
: string
| mapping	hungarian	url	1	simple
< row
: string
| 6 hungarian 0006 0001
: string
| mapping	hungarian	host	1	simple
< row
: string
| 6 hungarian 0007 0001
: string
| mapping	hungarian	sfloat	1	simple
< row
: string
| 6 hungarian 0008 0001
: string
| mapping	hungarian	version	1	simple
< row
: string
| 6 hungarian 0009 0001
: string
| mapping	hungarian	hword_numpart	1	simple
< row
: string
| 6 hungarian 0010 0001
: string
| mapping	hungarian	hword_part	1	hungarian_stem
< row
: string
| 6 hungarian 0011 0001
: string
| mapping	hungarian	hword_asciipart	1	hungarian_stem
< row
: string
| 6 hungarian 0015 0001
: string
| mapping	hungarian	numhword	1	simple
< row
: string
| 6 hungarian 0016 0001
: string
| mapping	hungarian	asciihword	1	hungarian_stem
< row
: string
| 6 hungarian 0017 0001
: string
| mapping	hungarian	hword	1	hungarian_stem
< row
: string
| 6 hungarian 0018 0001
: string
| mapping	hungarian	url_path	1	simple
< row
: string
| 6 hungarian 0019 0001
: string
| mapping	hungarian	file	1	simple
< row
: string
| 6 hungarian 0020 0001
: string
| mapping	hungarian	float	1	simple
< row
: string
| 6 hungarian 0021 0001
: string
| mapping	hungarian	int	1	simple
< row
: string
| 6 hungarian 0022 0001
: string
| mapping	hungarian	uint	1	simple
< row
: string
| 6 indonesian 0001 0001
: string
| mapping	indonesian	asciiword	1	indonesian_stem
< row
: string
| 6 indonesian 0002 0001
: string
| mapping	indonesian	word	1	indonesian_stem
< row
: string
| 6 indonesian 0003 0001
: string
| mapping	indonesian	numword	1	simple
< row
: string
| 6 indonesian 0004 0001
: string
| mapping	indonesian	email	1	simple
< row
: string
| 6 indonesian 0005 0001
: string
| mapping	indonesian	url	1	simple
< row
: string
| 6 indonesian 0006 0001
: string
| mapping	indonesian	host	1	simple
< row
: string
| 6 indonesian 0007 0001
: string
| mapping	indonesian	sfloat	1	simple
< row
: string
| 6 indonesian 0008 0001
: string
| mapping	indonesian	version	1	simple
< row
: string
| 6 indonesian 0009 0001
: string
| mapping	indonesian	hword_numpart	1	simple
< row
: string
| 6 indonesian 0010 0001
: string
| mapping	indonesian	hword_part	1	indonesian_stem
< row
: string
| 6 indonesian 0011 0001
: string
| mapping	indonesian	hword_asciipart	1	indonesian_stem
< row
: string
| 6 indonesian 0015 0001
: string
| mapping	indonesian	numhword	1	simple
< row
: string
| 6 indonesian 0016 0001
: string
| mapping	indonesian	asciihword	1	indonesian_stem
< row
: string
| 6 indonesian 0017 0001
: string
| mapping	indonesian	hword	1	indonesian_stem
< row
: string
| 6 indonesian 0018 0001
: string
| mapping	indonesian	url_path	1	simple
< row
: string
| 6 indonesian 0019 0001
: string
| mapping	indonesian	file	1	simple
< row
: string
| 6 indonesian 0020 0001
: string
| mapping	indonesian	float	1	simple
< row
: string
| 6 indonesian 0021 0001
: string
| mapping	indonesian	int	1	simple
< row
: string
| 6 indonesian 0022 0001
: string
| mapping	indonesian	uint	1	simple
< row
: string
| 6 irish 0001 0001
: string
| mapping	irish	asciiword	1	irish_stem
< row
: string
| 6 irish 0002 0001
: string
| mapping	irish	word	1	irish_stem
< row
: string
| 6 irish 0003 0001
: string
| mapping	irish	numword	1	simple
< row
: string
| 6 irish 0004 0001
: string
| mapping	irish	email	1	simple
< row
: string
| 6 irish 0005 0001
: string
| mapping	irish	url	1	simple
< row
: string
| 6 irish 0006 0001
: string
| mapping	irish	host	1	simple
< row
: string
| 6 irish 0007 0001
: string
| mapping	irish	sfloat	1	simple
< row
: string
| 6 irish 0008 0001
: string
| mapping	irish	version	1	simple
< row
: string
| 6 irish 0009 0001
: string
| mapping	irish	hword_numpart	1	simple
< row
: string
| 6 irish 0010 0001
: string
| mapping	irish	hword_part	1	irish_stem
< row
: string
| 6 irish 0011 0001
: string
| mapping	irish	hword_asciipart	1	irish_stem
< row
: string
| 6 irish 0015 0001
: string
| mapping	irish	numhword	1	simple
< row
: string
| 6 irish 0016 0001
: string
| mapping	irish	asciihword	1	irish_stem
< row
: string
| 6 irish 0017 0001
: string
| mapping	irish	hword	1	irish_stem
< row
: string
| 6 irish 0018 0001
: string
| mapping	irish	url_path	1	simple
< row
: string
| 6 irish 0019 0001
: string
| mapping	irish	file	1	simple
< row
: string
| 6 irish 0020 0001
: string
| mapping	irish	float	1	simple
< row
: string
| 6 irish 0021 0001
: string
| mapping	irish	int	1	simple
< row
: string
| 6 irish 0022 0001
: string
| mapping	irish	uint	1	simple
< row
: string
| 6 italian 0001 0001
: string
| mapping	italian	asciiword	1	italian_stem
< row
: string
| 6 italian 0002 0001
: string
| mapping	italian	word	1	italian_stem
< row
: string
| 6 italian 0003 0001
: string
| mapping	italian	numword	1	simple
< row
: string
| 6 italian 0004 0001
: string
| mapping	italian	email	1	simple
< row
: string
| 6 italian 0005 0001
: string
| mapping	italian	url	1	simple
< row
: string
| 6 italian 0006 0001
: string
| mapping	italian	host	1	simple
< row
: string
| 6 italian 0007 0001
: string
| mapping	italian	sfloat	1	simple
< row
: string
| 6 italian 0008 0001
: string
| mapping	italian	version	1	simple
< row
: string
| 6 italian 0009 0001
: string
| mapping	italian	hword_numpart	1	simple
< row
: string
| 6 italian 0010 0001
: string
| mapping	italian	hword_part	1	italian_stem
< row
: string
| 6 italian 0011 0001
: string
| mapping	italian	hword_asciipart	1	italian_stem
< row
: string
| 6 italian 0015 0001
: string
| mapping	italian	numhword	1	simple
< row
: string
| 6 italian 0016 0001
: string
| mapping	italian	asciihword	1	italian_stem
< row
: string
| 6 italian 0017 0001
: string
| mapping	italian	hword	1	italian_stem
< row
: string
| 6 italian 0018 0001
: string
| mapping	italian	url_path	1	simple
< row
: string
| 6 italian 0019 0001
: string
| mapping	italian	file	1	simple
< row
: string
| 6 italian 0020 0001
: string
| mapping	italian	float	1	simple
< row
: string
| 6 italian 0021 0001
: string
| mapping	italian	int	1	simple
< row
: string
| 6 italian 0022 0001
: string
| mapping	italian	uint	1	simple
< row
: string
| 6 lithuanian 0001 0001
: string
| mapping	lithuanian	asciiword	1	lithuanian_stem
< row
: string
| 6 lithuanian 0002 0001
: string
| mapping	lithuanian	word	1	lithuanian_stem
< row
: string
| 6 lithuanian 0003 0001
: string
| mapping	lithuanian	numword	1	simple
< row
: string
| 6 lithuanian 0004 0001
: string
| mapping	lithuanian	email	1	simple
< row
: string
| 6 lithuanian 0005 0001
: string
| mapping	lithuanian	url	1	simple
< row
: string
| 6 lithuanian 0006 0001
: string
| mapping	lithuanian	host	1	simple
< row
: string
| 6 lithuanian 0007 0001
: string
| mapping	lithuanian	sfloat	1	simple
< row
: string
| 6 lithuanian 0008 0001
: string
| mapping	lithuanian	version	1	simple
< row
: string
| 6 lithuanian 0009 0001
: string
| mapping	lithuanian	hword_numpart	1	simple
< row
: string
| 6 lithuanian 0010 0001
: string
| mapping	lithuanian	hword_part	1	lithuanian_stem
< row
: string
| 6 lithuanian 0011 0001
: string
| mapping	lithuanian	hword_asciipart	1	lithuanian_stem
< row
: string
| 6 lithuanian 0015 0001
: string
| mapping	lithuanian	numhword	1	simple
< row
: string
| 6 lithuanian 0016 0001
: string
| mapping	lithuanian	asciihword	1	lithuanian_stem
< row
: string
| 6 lithuanian 0017 0001
: string
| mapping	lithuanian	hword	1	lithuanian_stem
< row
: string
| 6 lithuanian 0018 0001
: string
| mapping	lithuanian	url_path	1	simple
< row
: string
| 6 lithuanian 0019 0001
: string
| mapping	lithuanian	file	1	simple
< row
: string
| 6 lithuanian 0020 0001
: string
| mapping	lithuanian	float	1	simple
< row
: string
| 6 lithuanian 0021 0001
: string
| mapping	lithuanian	int	1	simple
< row
: string
| 6 lithuanian 0022 0001
: string
| mapping	lithuanian	uint	1	simple
< row
: string
| 6 nepali 0001 0001
: string
| mapping	nepali	asciiword	1	nepali_stem
< row
: string
| 6 nepali 0002 0001
: string
| mapping	nepali	word	1	nepali_stem
< row
: string
| 6 nepali 0003 0001
: string
| mapping	nepali	numword	1	simple
< row
: string
| 6 nepali 0004 0001
: string
| mapping	nepali	email	1	simple
< row
: string
| 6 nepali 0005 0001
: string
| mapping	nepali	url	1	simple
< row
: string
| 6 nepali 0006 0001
: string
| mapping	nepali	host	1	simple
< row
: string
| 6 nepali 0007 0001
: string
| mapping	nepali	sfloat	1	simple
< row
: string
| 6 nepali 0008 0001
: string
| mapping	nepali	version	1	simple
< row
: string
| 6 nepali 0009 0001
: string
| mapping	nepali	hword_numpart	1	simple
< row
: string
| 6 nepali 0010 0001
: string
| mapping	nepali	hword_part	1	nepali_stem
< row
: string
| 6 nepali 0011 0001
: string
| mapping	nepali	hword_asciipart	1	nepali_stem
< row
: string
| 6 nepali 0015 0001
: string
| mapping	nepali	numhword	1	simple
< row
: string
| 6 nepali 0016 0001
: string
| mapping	nepali	asciihword	1	nepali_stem
< row
: string
| 6 nepali 0017 0001
: string
| mapping	nepali	hword	1	nepali_stem
< row
: string
| 6 nepali 0018 0001
: string
| mapping	nepali	url_path	1	simple
< row
: string
| 6 nepali 0019 0001
: string
| mapping	nepali	file	1	simple
< row
: string
| 6 nepali 0020 0001
: string
| mapping	nepali	float	1	simple
< row
: string
| 6 nepali 0021 0001
: string
| mapping	nepali	int	1	simple
< row
: string
| 6 nepali 0022 0001
: string
| mapping	nepali	uint	1	simple
< row
: string
| 6 norwegian 0001 0001
: string
| mapping	norwegian	asciiword	1	norwegian_stem
< row
: string
| 6 norwegian 0002 0001
: string
| mapping	norwegian	word	1	norwegian_stem
< row
: string
| 6 norwegian 0003 0001
: string
| mapping	norwegian	numword	1	simple
< row
: string
| 6 norwegian 0004 0001
: string
| mapping	norwegian	email	1	simple
< row
: string
| 6 norwegian 0005 0001
: string
| mapping	norwegian	url	1	simple
< row
: string
| 6 norwegian 0006 0001
: string
| mapping	norwegian	host	1	simple
< row
: string
| 6 norwegian 0007 0001
: string
| mapping	norwegian	sfloat	1	simple
< row
: string
| 6 norwegian 0008 0001
: string
| mapping	norwegian	version	1	simple
< row
: string
| 6 norwegian 0009 0001
: string
| mapping	norwegian	hword_numpart	1	simple
< row
: string
| 6 norwegian 0010 0001
: string
| mapping	norwegian	hword_part	1	norwegian_stem
< row
: string
| 6 norwegian 0011 0001
: string
| mapping	norwegian	hword_asciipart	1	norwegian_stem
< row
: string
| 6 norwegian 0015 0001
: string
| mapping	norwegian	numhword	1	simple
< row
: string
| 6 norwegian 0016 0001
: string
| mapping	norwegian	asciihword	1	norwegian_stem
< row
: string
| 6 norwegian 0017 0001
: string
| mapping	norwegian	hword	1	norwegian_stem
< row
: string
| 6 norwegian 0018 0001
: string
| mapping	norwegian	url_path	1	simple
< row
: string
| 6 norwegian 0019 0001
: string
| mapping	norwegian	file	1	simple
< row
: string
| 6 norwegian 0020 0001
: string
| mapping	norwegian	float	1	simple
< row
: string
| 6 norwegian 0021 0001
: string
| mapping	norwegian	int	1	simple
< row
: string
| 6 norwegian 0022 0001
: string
| mapping	norwegian	uint	1	simple
< row
: string
| 6 portuguese 0001 0001
: string
| mapping	portuguese	asciiword	1	portuguese_stem
< row
: string
| 6 portuguese 0002 0001
: string
| mapping	portuguese	word	1	portuguese_stem
< row
: string
| 6 portuguese 0003 0001
: string
| mapping	portuguese	numword	1	simple
< row
: string
| 6 portuguese 0004 0001
: string
| mapping	portuguese	email	1	simple
< row
: string
| 6 portuguese 0005 0001
: string
| mapping	portuguese	url	1	simple
< row
: string
| 6 portuguese 0006 0001
: string
| mapping	portuguese	host	1	simple
< row
: string
| 6 portuguese 0007 0001
: string
| mapping	portuguese	sfloat	1	simple
< row
: string
| 6 portuguese 0008 0001
: string
| mapping	portuguese	version	1	simple
< row
: string
| 6 portuguese 0009 0001
: string
| mapping	portuguese	hword_numpart	1	simple
< row
: string
| 6 portuguese 0010 0001
: string
| mapping	portuguese	hword_part	1	portuguese_stem
< row
: string
| 6 portuguese 0011 0001
: string
| mapping	portuguese	hword_asciipart	1	portuguese_stem
< row
: string
| 6 portuguese 0015 0001
: string
| mapping	portuguese	numhword	1	simple
< row
: string
| 6 portuguese 0016 0001
: string
| mapping	portuguese	asciihword	1	portuguese_stem
< row
: string
| 6 portuguese 0017 0001
: string
| mapping	portuguese	hword	1	portuguese_stem
< row
: string
| 6 portuguese 0018 0001
: string
| mapping	portuguese	url_path	1	simple
< row
: string
| 6 portuguese 0019 0001
: string
| mapping	portuguese	file	1	simple
< row
: string
| 6 portuguese 0020 0001
: string
| mapping	portuguese	float	1	simple
< row
: string
| 6 portuguese 0021 0001
: string
| mapping	portuguese	int	1	simple
< row
: string
| 6 portuguese 0022 0001
: string
| mapping	portuguese	uint	1	simple
< row
: string
| 6 romanian 0001 0001
: string
| mapping	romanian	asciiword	1	romanian_stem
< row
: string
| 6 romanian 0002 0001
: string
| mapping	romanian	word	1	romanian_stem
< row
: string
| 6 romanian 0003 0001
: string
| mapping	romanian	numword	1	simple
< row
: string
| 6 romanian 0004 0001
: string
| mapping	romanian	email	1	simple
< row
: string
| 6 romanian 0005 0001
: string
| mapping	romanian	url	1	simple
< row
: string
| 6 romanian 0006 0001
: string
| mapping	romanian	host	1	simple
< row
: string
| 6 romanian 0007 0001
: string
| mapping	romanian	sfloat	1	simple
< row
: string
| 6 romanian 0008 0001
: string
| mapping	romanian	version	1	simple
< row
: string
| 6 romanian 0009 0001
: string
| mapping	romanian	hword_numpart	1	simple
< row
: string
| 6 romanian 0010 0001
: string
| mapping	romanian	hword_part	1	romanian_stem
< row
: string
| 6 romanian 0011 0001
: string
| mapping	romanian	hword_asciipart	1	romanian_stem
< row
: string
| 6 romanian 0015 0001
: string
| mapping	romanian	numhword	1	simple
< row
: string
| 6 romanian 0016 0001
: string
| mapping	romanian	asciihword	1	romanian_stem
< row
: string
| 6 romanian 0017 0001
: string
| mapping	romanian	hword	1	romanian_stem
< row
: string
| 6 romanian 0018 0001
: string
| mapping	romanian	url_path	1	simple
< row
: string
| 6 romanian 0019 0001
: string
| mapping	romanian	file	1	simple
< row
: string
| 6 romanian 0020 0001
: string
| mapping	romanian	float	1	simple
< row
: string
| 6 romanian 0021 0001
: string
| mapping	romanian	int	1	simple
< row
: string
| 6 romanian 0022 0001
: string
| mapping	romanian	uint	1	simple
< row
: string
| 6 russian 0001 0001
: string
| mapping	russian	asciiword	1	english_stem
< row
: string
| 6 russian 0002 0001
: string
| mapping	russian	word	1	russian_stem
< row
: string
| 6 russian 0003 0001
: string
| mapping	russian	numword	1	simple
< row
: string
| 6 russian 0004 0001
: string
| mapping	russian	email	1	simple
< row
: string
| 6 russian 0005 0001
: string
| mapping	russian	url	1	simple
< row
: string
| 6 russian 0006 0001
: string
| mapping	russian	host	1	simple
< row
: string
| 6 russian 0007 0001
: string
| mapping	russian	sfloat	1	simple
< row
: string
| 6 russian 0008 0001
: string
| mapping	russian	version	1	simple
< row
: string
| 6 russian 0009 0001
: string
| mapping	russian	hword_numpart	1	simple
< row
: string
| 6 russian 0010 0001
: string
| mapping	russian	hword_part	1	russian_stem
< row
: string
| 6 russian 0011 0001
: string
| mapping	russian	hword_asciipart	1	english_stem
< row
: string
| 6 russian 0015 0001
: string
| mapping	russian	numhword	1	simple
< row
: string
| 6 russian 0016 0001
: string
| mapping	russian	asciihword	1	english_stem
< row
: string
| 6 russian 0017 0001
: string
| mapping	russian	hword	1	russian_stem
< row
: string
| 6 russian 0018 0001
: string
| mapping	russian	url_path	1	simple
< row
: string
| 6 russian 0019 0001
: string
| mapping	russian	file	1	simple
< row
: string
| 6 russian 0020 0001
: string
| mapping	russian	float	1	simple
< row
: string
| 6 russian 0021 0001
: string
| mapping	russian	int	1	simple
< row
: string
| 6 russian 0022 0001
: string
| mapping	russian	uint	1	simple
< row
: string
| 6 serbian 0001 0001
: string
| mapping	serbian	asciiword	1	serbian_stem
< row
: string
| 6 serbian 0002 0001
: string
| mapping	serbian	word	1	serbian_stem
< row
: string
| 6 serbian 0003 0001
: string
| mapping	serbian	numword	1	simple
< row
: string
| 6 serbian 0004 0001
: string
| mapping	serbian	email	1	simple
< row
: string
| 6 serbian 0005 0001
: string
| mapping	serbian	url	1	simple
< row
: string
| 6 serbian 0006 0001
: string
| mapping	serbian	host	1	simple
< row
: string
| 6 serbian 0007 0001
: string
| mapping	serbian	sfloat	1	simple
< row
: string
| 6 serbian 0008 0001
: string
| mapping	serbian	version	1	simple
< row
: string
| 6 serbian 0009 0001
: string
| mapping	serbian	hword_numpart	1	simple
< row
: string
| 6 serbian 0010 0001
: string
| mapping	serbian	hword_part	1	serbian_stem
< row
: string
| 6 serbian 0011 0001
: string
| mapping	serbian	hword_asciipart	1	serbian_stem
< row
: string
| 6 serbian 0015 0001
: string
| mapping	serbian	numhword	1	simple
< row
: string
| 6 serbian 0016 0001
: string
| mapping	serbian	asciihword	1	serbian_stem
< row
: string
| 6 serbian 0017 0001
: string
| mapping	serbian	hword	1	serbian_stem
< row
: string
| 6 serbian 0018 0001
: string
| mapping	serbian	url_path	1	simple
< row
: string
| 6 serbian 0019 0001
: string
| mapping	serbian	file	1	simple
< row
: string
| 6 serbian 0020 0001
: string
| mapping	serbian	float	1	simple
< row
: string
| 6 serbian 0021 0001
: string
| mapping	serbian	int	1	simple
< row
: string
| 6 serbian 0022 0001
: string
| mapping	serbian	uint	1	simple
< row
: string
| 6 simple 0001 0001
: string
| mapping	simple	asciiword	1	simple
< row
: string
| 6 simple 0002 0001
: string
| mapping	simple	word	1	simple
< row
: string
| 6 simple 0003 0001
: string
| mapping	simple	numword	1	simple
< row
: string
| 6 simple 0004 0001
: string
| mapping	simple	email	1	simple
< row
: string
| 6 simple 0005 0001
: string
| mapping	simple	url	1	simple
< row
: string
| 6 simple 0006 0001
: string
| mapping	simple	host	1	simple
< row
: string
| 6 simple 0007 0001
: string
| mapping	simple	sfloat	1	simple
< row
: string
| 6 simple 0008 0001
: string
| mapping	simple	version	1	simple
< row
: string
| 6 simple 0009 0001
: string
| mapping	simple	hword_numpart	1	simple
< row
: string
| 6 simple 0010 0001
: string
| mapping	simple	hword_part	1	simple
< row
: string
| 6 simple 0011 0001
: string
| mapping	simple	hword_asciipart	1	simple
< row
: string
| 6 simple 0015 0001
: string
| mapping	simple	numhword	1	simple
< row
: string
| 6 simple 0016 0001
: string
| mapping	simple	asciihword	1	simple
< row
: string
| 6 simple 0017 0001
: string
| mapping	simple	hword	1	simple
< row
: string
| 6 simple 0018 0001
: string
| mapping	simple	url_path	1	simple
< row
: string
| 6 simple 0019 0001
: string
| mapping	simple	file	1	simple
< row
: string
| 6 simple 0020 0001
: string
| mapping	simple	float	1	simple
< row
: string
| 6 simple 0021 0001
: string
| mapping	simple	int	1	simple
< row
: string
| 6 simple 0022 0001
: string
| mapping	simple	uint	1	simple
< row
: string
| 6 spanish 0001 0001
: string
| mapping	spanish	asciiword	1	spanish_stem
< row
: string
| 6 spanish 0002 0001
: string
| mapping	spanish	word	1	spanish_stem
< row
: string
| 6 spanish 0003 0001
: string
| mapping	spanish	numword	1	simple
< row
: string
| 6 spanish 0004 0001
: string
| mapping	spanish	email	1	simple
< row
: string
| 6 spanish 0005 0001
: string
| mapping	spanish	url	1	simple
< row
: string
| 6 spanish 0006 0001
: string
| mapping	spanish	host	1	simple
< row
: string
| 6 spanish 0007 0001
: string
| mapping	spanish	sfloat	1	simple
< row
: string
| 6 spanish 0008 0001
: string
| mapping	spanish	version	1	simple
< row
: string
| 6 spanish 0009 0001
: string
| mapping	spanish	hword_numpart	1	simple
< row
: string
| 6 spanish 0010 0001
: string
| mapping	spanish	hword_part	1	spanish_stem
< row
: string
| 6 spanish 0011 0001
: string
| mapping	spanish	hword_asciipart	1	spanish_stem
< row
: string
| 6 spanish 0015 0001
: string
| mapping	spanish	numhword	1	simple
< row
: string
| 6 spanish 0016 0001
: string
| mapping	spanish	asciihword	1	spanish_stem
< row
: string
| 6 spanish 0017 0001
: string
| mapping	spanish	hword	1	spanish_stem
< row
: string
| 6 spanish 0018 0001
: string
| mapping	spanish	url_path	1	simple
< row
: string
| 6 spanish 0019 0001
: string
| mapping	spanish	file	1	simple
< row
: string
| 6 spanish 0020 0001
: string
| mapping	spanish	float	1	simple
< row
: string
| 6 spanish 0021 0001
: string
| mapping	spanish	int	1	simple
< row
: string
| 6 spanish 0022 0001
: string
| mapping	spanish	uint	1	simple
< row
: string
| 6 swedish 0001 0001
: string
| mapping	swedish	asciiword	1	swedish_stem
< row
: string
| 6 swedish 0002 0001
: string
| mapping	swedish	word	1	swedish_stem
< row
: string
| 6 swedish 0003 0001
: string
| mapping	swedish	numword	1	simple
< row
: string
| 6 swedish 0004 0001
: string
| mapping	swedish	email	1	simple
< row
: string
| 6 swedish 0005 0001
: string
| mapping	swedish	url	1	simple
< row
: string
| 6 swedish 0006 0001
: string
| mapping	swedish	host	1	simple
< row
: string
| 6 swedish 0007 0001
: string
| mapping	swedish	sfloat	1	simple
< row
: string
| 6 swedish 0008 0001
: string
| mapping	swedish	version	1	simple
< row
: string
| 6 swedish 0009 0001
: string
| mapping	swedish	hword_numpart	1	simple
< row
: string
| 6 swedish 0010 0001
: string
| mapping	swedish	hword_part	1	swedish_stem
< row
: string
| 6 swedish 0011 0001
: string
| mapping	swedish	hword_asciipart	1	swedish_stem
< row
: string
| 6 swedish 0015 0001
: string
| mapping	swedish	numhword	1	simple
< row
: string
| 6 swedish 0016 0001
: string
| mapping	swedish	asciihword	1	swedish_stem
< row
: string
| 6 swedish 0017 0001
: string
| mapping	swedish	hword	1	swedish_stem
< row
: string
| 6 swedish 0018 0001
: string
| mapping	swedish	url_path	1	simple
< row
: string
| 6 swedish 0019 0001
: string
| mapping	swedish	file	1	simple
< row
: string
| 6 swedish 0020 0001
: string
| mapping	swedish	float	1	simple
< row
: string
| 6 swedish 0021 0001
: string
| mapping	swedish	int	1	simple
< row
: string
| 6 swedish 0022 0001
: string
| mapping	swedish	uint	1	simple
< row
: string
| 6 tamil 0001 0001
: string
| mapping	tamil	asciiword	1	tamil_stem
< row
: string
| 6 tamil 0002 0001
: string
| mapping	tamil	word	1	tamil_stem
< row
: string
| 6 tamil 0003 0001
: string
| mapping	tamil	numword	1	simple
< row
: string
| 6 tamil 0004 0001
: string
| mapping	tamil	email	1	simple
< row
: string
| 6 tamil 0005 0001
: string
| mapping	tamil	url	1	simple
< row
: string
| 6 tamil 0006 0001
: string
| mapping	tamil	host	1	simple
< row
: string
| 6 tamil 0007 0001
: string
| mapping	tamil	sfloat	1	simple
< row
: string
| 6 tamil 0008 0001
: string
| mapping	tamil	version	1	simple
< row
: string
| 6 tamil 0009 0001
: string
| mapping	tamil	hword_numpart	1	simple
< row
: string
| 6 tamil 0010 0001
: string
| mapping	tamil	hword_part	1	tamil_stem
< row
: string
| 6 tamil 0011 0001
: string
| mapping	tamil	hword_asciipart	1	tamil_stem
< row
: string
| 6 tamil 0015 0001
: string
| mapping	tamil	numhword	1	simple
< row
: string
| 6 tamil 0016 0001
: string
| mapping	tamil	asciihword	1	tamil_stem
< row
: string
| 6 tamil 0017 0001
: string
| mapping	tamil	hword	1	tamil_stem
< row
: string
| 6 tamil 0018 0001
: string
| mapping	tamil	url_path	1	simple
< row
: string
| 6 tamil 0019 0001
: string
| mapping	tamil	file	1	simple
< row
: string
| 6 tamil 0020 0001
: string
| mapping	tamil	float	1	simple
< row
: string
| 6 tamil 0021 0001
: string
| mapping	tamil	int	1	simple
< row
: string
| 6 tamil 0022 0001
: string
| mapping	tamil	uint	1	simple
< row
: string
| 6 turkish 0001 0001
: string
| mapping	turkish	asciiword	1	turkish_stem
< row
: string
| 6 turkish 0002 0001
: string
| mapping	turkish	word	1	turkish_stem
< row
: string
| 6 turkish 0003 0001
: string
| mapping	turkish	numword	1	simple
< row
: string
| 6 turkish 0004 0001
: string
| mapping	turkish	email	1	simple
< row
: string
| 6 turkish 0005 0001
: string
| mapping	turkish	url	1	simple
< row
: string
| 6 turkish 0006 0001
: string
| mapping	turkish	host	1	simple
< row
: string
| 6 turkish 0007 0001
: string
| mapping	turkish	sfloat	1	simple
< row
: string
| 6 turkish 0008 0001
: string
| mapping	turkish	version	1	simple
< row
: string
| 6 turkish 0009 0001
: string
| mapping	turkish	hword_numpart	1	simple
< row
: string
| 6 turkish 0010 0001
: string
| mapping	turkish	hword_part	1	turkish_stem
< row
: string
| 6 turkish 0011 0001
: string
| mapping	turkish	hword_asciipart	1	turkish_stem
< row
: string
| 6 turkish 0015 0001
: string
| mapping	turkish	numhword	1	simple
< row
: string
| 6 turkish 0016 0001
: string
| mapping	turkish	asciihword	1	turkish_stem
< row
: string
| 6 turkish 0017 0001
: string
| mapping	turkish	hword	1	turkish_stem
< row
: string
| 6 turkish 0018 0001
: string
| mapping	turkish	url_path	1	simple
< row
: string
| 6 turkish 0019 0001
: string
| mapping	turkish	file	1	simple
< row
: string
| 6 turkish 0020 0001
: string
| mapping	turkish	float	1	simple
< row
: string
| 6 turkish 0021 0001
: string
| mapping	turkish	int	1	simple
< row
: string
| 6 turkish 0022 0001
: string
| mapping	turkish	uint	1	simple
< row
: string
| 6 yiddish 0001 0001
: string
| mapping	yiddish	asciiword	1	yiddish_stem
< row
: string
| 6 yiddish 0002 0001
: string
| mapping	yiddish	word	1	yiddish_stem
< row
: string
| 6 yiddish 0003 0001
: string
| mapping	yiddish	numword	1	simple
< row
: string
| 6 yiddish 0004 0001
: string
| mapping	yiddish	email	1	simple
< row
: string
| 6 yiddish 0005 0001
: string
| mapping	yiddish	url	1	simple
< row
: string
| 6 yiddish 0006 0001
: string
| mapping	yiddish	host	1	simple
< row
: string
| 6 yiddish 0007 0001
: string
| mapping	yiddish	sfloat	1	simple
< row
: string
| 6 yiddish 0008 0001
: string
| mapping	yiddish	version	1	simple
< row
: string
| 6 yiddish 0009 0001
: string
| mapping	yiddish	hword_numpart	1	simple
< row
: string
| 6 yiddish 0010 0001
: string
| mapping	yiddish	hword_part	1	yiddish_stem
< row
: string
| 6 yiddish 0011 0001
: string
| mapping	yiddish	hword_asciipart	1	yiddish_stem
< row
: string
| 6 yiddish 0015 0001
: string
| mapping	yiddish	numhword	1	simple
< row
: string
| 6 yiddish 0016 0001
: string
| mapping	yiddish	asciihword	1	yiddish_stem
< row
: string
| 6 yiddish 0017 0001
: string
| mapping	yiddish	hword	1	yiddish_stem
< row
: string
| 6 yiddish 0018 0001
: string
| mapping	yiddish	url_path	1	simple
< row
: string
| 6 yiddish 0019 0001
: string
| mapping	yiddish	file	1	simple
< row
: string
| 6 yiddish 0020 0001
: string
| mapping	yiddish	float	1	simple
< row
: string
| 6 yiddish 0021 0001
: string
| mapping	yiddish	int	1	simple
< row
: string
| 6 yiddish 0022 0001
: string
| mapping	yiddish	uint	1	simple

== TestTextSearchBuiltins pg17#1
> query
| SELECT (SELECT count(*) FROM pg_ts_parser WHERE prsnamespace <> 'pg_catalog'::regnamespace)
|   + (SELECT count(*) FROM pg_ts_template WHERE tmplnamespace <> 'pg_catalog'::regnamespace)
|   + (SELECT count(*) FROM pg_ts_dict WHERE dictnamespace <> 'pg_catalog'::regnamespace)
|   + (SELECT count(*) FROM pg_ts_config WHERE cfgnamespace <> 'pg_catalog'::regnamespace)
< result
< column "?column?" "INT8"
< row
: int64 0
> query
| SELECT key, line FROM (
|   SELECT '1 ' || p.prsname AS key, concat_ws(E'\t', 'parser', p.prsname, p.prsstart::regproc, p.prstoken::regproc, p.prsend::regproc,
|       coalesce(nullif(p.prsheadline, 0)::regproc::text, ''), p.prslextype::regproc,
|       CASE WHEN CASE WHEN current_setting('server_version_num')::int >= 150000 THEN p.oid < 12000
|   ELSE EXISTS (SELECT 1 FROM pg_depend pd WHERE pd.deptype = 'p' AND pd.refclassid = 'pg_ts_parser'::regclass AND pd.refobjid = p.oid) END THEN 'pinned' ELSE '' END) AS line
|     FROM pg_ts_parser p
|   UNION ALL
|   SELECT '2 ' || p.prsname || ' ' || lpad(t.tokid::text, 4, '0'), concat_ws(E'\t', 'token', p.prsname, t.tokid, t.alias)
|     FROM pg_ts_parser p, ts_token_type(p.oid) t
|   UNION ALL
|   SELECT '3 ' || t.tmplname, concat_ws(E'\t', 'template', t.tmplname, coalesce(nullif(t.tmplinit, 0)::regproc::text, ''), t.tmpllexize::regproc,
|       CASE WHEN CASE WHEN current_setting('server_version_num')::int >= 150000 THEN t.oid < 12000
|   ELSE EXISTS (SELECT 1 FROM pg_depend pd WHERE pd.deptype = 'p' AND pd.refclassid = 'pg_ts_template'::regclass AND pd.refobjid = t.oid) END THEN 'pinned' ELSE '' END)
|     FROM pg_ts_template t
|   UNION ALL
|   SELECT '4 ' || d.dictname, concat_ws(E'\t', 'dictionary', d.dictname, t.tmplname, coalesce(d.dictinitoption, ''),
|       CASE WHEN CASE WHEN current_setting('server_version_num')::int >= 150000 THEN d.oid < 12000
|   ELSE EXISTS (SELECT 1 FROM pg_depend pd WHERE pd.deptype = 'p' AND pd.refclassid = 'pg_ts_dict'::regclass AND pd.refobjid = d.oid) END THEN 'pinned' ELSE '' END)
|     FROM pg_ts_dict d JOIN pg_ts_template t ON t.oid = d.dicttemplate
|   UNION ALL
|   SELECT '5 ' || c.cfgname, concat_ws(E'\t', 'configuration', c.cfgname, p.prsname,
|       CASE WHEN CASE WHEN current_setting('server_version_num')::int >= 150000 THEN c.oid < 12000
|   ELSE EXISTS (SELECT 1 FROM pg_depend pd WHERE pd.deptype = 'p' AND pd.refclassid = 'pg_ts_config'::regclass AND pd.refobjid = c.oid) END THEN 'pinned' ELSE '' END)
|     FROM pg_ts_config c JOIN pg_ts_parser p ON p.oid = c.cfgparser
|   UNION ALL
|   SELECT '6 ' || c.cfgname || ' ' || lpad(m.maptokentype::text, 4, '0') || ' ' || lpad(m.mapseqno::text, 4, '0'),
|       concat_ws(E'\t', 'mapping', c.cfgname, t.alias, m.mapseqno, d.dictname)
|     FROM pg_ts_config_map m JOIN pg_ts_config c ON c.oid = m.mapcfg JOIN pg_ts_dict d ON d.oid = m.mapdict
|     JOIN ts_token_type(c.cfgparser) t ON t.tokid = m.maptokentype
| ) x ORDER BY key
< result
< column "key" "TEXT"
< column "line" "TEXT"
< row
: string
| 1 default
: string
| parser	default	prsd_start	prsd_nexttoken	prsd_end	prsd_headline	prsd_lextype	pinned
< row
: string
| 2 default 0001
: string
| token	default	1	asciiword
< row
: string
| 2 default 0002
: string
| token	default	2	word
< row
: string
| 2 default 0003
: string
| token	default	3	numword
< row
: string
| 2 default 0004
: string
| token	default	4	email
< row
: string
| 2 default 0005
: string
| token	default	5	url
< row
: string
| 2 default 0006
: string
| token	default	6	host
< row
: string
| 2 default 0007
: string
| token	default	7	sfloat
< row
: string
| 2 default 0008
: string
| token	default	8	version
< row
: string
| 2 default 0009
: string
| token	default	9	hword_numpart
< row
: string
| 2 default 0010
: string
| token	default	10	hword_part
< row
: string
| 2 default 0011
: string
| token	default	11	hword_asciipart
< row
: string
| 2 default 0012
: string
| token	default	12	blank
< row
: string
| 2 default 0013
: string
| token	default	13	tag
< row
: string
| 2 default 0014
: string
| token	default	14	protocol
< row
: string
| 2 default 0015
: string
| token	default	15	numhword
< row
: string
| 2 default 0016
: string
| token	default	16	asciihword
< row
: string
| 2 default 0017
: string
| token	default	17	hword
< row
: string
| 2 default 0018
: string
| token	default	18	url_path
< row
: string
| 2 default 0019
: string
| token	default	19	file
< row
: string
| 2 default 0020
: string
| token	default	20	float
< row
: string
| 2 default 0021
: string
| token	default	21	int
< row
: string
| 2 default 0022
: string
| token	default	22	uint
< row
: string
| 2 default 0023
: string
| token	default	23	entity
< row
: string
| 3 ispell
: string
| template	ispell	dispell_init	dispell_lexize	pinned
< row
: string
| 3 simple
: string
| template	simple	dsimple_init	dsimple_lexize	pinned
< row
: string
| 3 snowball
: string
| template	snowball	dsnowball_init	dsnowball_lexize	
< row
: string
| 3 synonym
: string
| template	synonym	dsynonym_init	dsynonym_lexize	pinned
< row
: string
| 3 thesaurus
: string
| template	thesaurus	thesaurus_init	thesaurus_lexize	pinned
< row
: string
| 4 arabic_stem
: string
| dictionary	arabic_stem	snowball	language = 'arabic'	
< row
: string
| 4 armenian_stem
: string
| dictionary	armenian_stem	snowball	language = 'armenian'	
< row
: string
| 4 basque_stem
: string
| dictionary	basque_stem	snowball	language = 'basque'	
< row
: string
| 4 catalan_stem
: string
| dictionary	catalan_stem	snowball	language = 'catalan'	
< row
: string
| 4 danish_stem
: string
| dictionary	danish_stem	snowball	language = 'danish', stopwords = 'danish'	
< row
: string
| 4 dutch_stem
: string
| dictionary	dutch_stem	snowball	language = 'dutch', stopwords = 'dutch'	
< row
: string
| 4 english_stem
: string
| dictionary	english_stem	snowball	language = 'english', stopwords = 'english'	
< row
: string
| 4 finnish_stem
: string
| dictionary	finnish_stem	snowball	language = 'finnish', stopwords = 'finnish'	
< row
: string
| 4 french_stem
: string
| dictionary	french_stem	snowball	language = 'french', stopwords = 'french'	
< row
: string
| 4 german_stem
: string
| dictionary	german_stem	snowball	language = 'german', stopwords = 'german'	
< row
: string
| 4 greek_stem
: string
| dictionary	greek_stem	snowball	language = 'greek'	
< row
: string
| 4 hindi_stem
: string
| dictionary	hindi_stem	snowball	language = 'hindi'	
< row
: string
| 4 hungarian_stem
: string
| dictionary	hungarian_stem	snowball	language = 'hungarian', stopwords = 'hungarian'	
< row
: string
| 4 indonesian_stem
: string
| dictionary	indonesian_stem	snowball	language = 'indonesian'	
< row
: string
| 4 irish_stem
: string
| dictionary	irish_stem	snowball	language = 'irish'	
< row
: string
| 4 italian_stem
: string
| dictionary	italian_stem	snowball	language = 'italian', stopwords = 'italian'	
< row
: string
| 4 lithuanian_stem
: string
| dictionary	lithuanian_stem	snowball	language = 'lithuanian'	
< row
: string
| 4 nepali_stem
: string
| dictionary	nepali_stem	snowball	language = 'nepali', stopwords = 'nepali'	
< row
: string
| 4 norwegian_stem
: string
| dictionary	norwegian_stem	snowball	language = 'norwegian', stopwords = 'norwegian'	
< row
: string
| 4 portuguese_stem
: string
| dictionary	portuguese_stem	snowball	language = 'portuguese', stopwords = 'portuguese'	
< row
: string
| 4 romanian_stem
: string
| dictionary	romanian_stem	snowball	language = 'romanian'	
< row
: string
| 4 russian_stem
: string
| dictionary	russian_stem	snowball	language = 'russian', stopwords = 'russian'	
< row
: string
| 4 serbian_stem
: string
| dictionary	serbian_stem	snowball	language = 'serbian'	
< row
: string
| 4 simple
: string
| dictionary	simple	simple		pinned
< row
: string
| 4 spanish_stem
: string
| dictionary	spanish_stem	snowball	language = 'spanish', stopwords = 'spanish'	
< row
: string
| 4 swedish_stem
: string
| dictionary	swedish_stem	snowball	language = 'swedish', stopwords = 'swedish'	
< row
: string
| 4 tamil_stem
: string
| dictionary	tamil_stem	snowball	language = 'tamil'	
< row
: string
| 4 turkish_stem
: string
| dictionary	turkish_stem	snowball	language = 'turkish', stopwords = 'turkish'	
< row
: string
| 4 yiddish_stem
: string
| dictionary	yiddish_stem	snowball	language = 'yiddish'	
< row
: string
| 5 arabic
: string
| configuration	arabic	default	
< row
: string
| 5 armenian
: string
| configuration	armenian	default	
< row
: string
| 5 basque
: string
| configuration	basque	default	
< row
: string
| 5 catalan
: string
| configuration	catalan	default	
< row
: string
| 5 danish
: string
| configuration	danish	default	
< row
: string
| 5 dutch
: string
| configuration	dutch	default	
< row
: string
| 5 english
: string
| configuration	english	default	
< row
: string
| 5 finnish
: string
| configuration	finnish	default	
< row
: string
| 5 french
: string
| configuration	french	default	
< row
: string
| 5 german
: string
| configuration	german	default	
< row
: string
| 5 greek
: string
| configuration	greek	default	
< row
: string
| 5 hindi
: string
| configuration	hindi	default	
< row
: string
| 5 hungarian
: string
| configuration	hungarian	default	
< row
: string
| 5 indonesian
: string
| configuration	indonesian	default	
< row
: string
| 5 irish
: string
| configuration	irish	default	
< row
: string
| 5 italian
: string
| configuration	italian	default	
< row
: string
| 5 lithuanian
: string
| configuration	lithuanian	default	
< row
: string
| 5 nepali
: string
| configuration	nepali	default	
< row
: string
| 5 norwegian
: string
| configuration	norwegian	default	
< row
: string
| 5 portuguese
: string
| configuration	portuguese	default	
< row
: string
| 5 romanian
: string
| configuration	romanian	default	
< row
: string
| 5 russian
: string
| configuration	russian	default	
< row
: string
| 5 serbian
: string
| configuration	serbian	default	
< row
: string
| 5 simple
: string
| configuration	simple	default	pinned
< row
: string
| 5 spanish
: string
| configuration	spanish	default	
< row
: string
| 5 swedish
: string
| configuration	swedish	default	
< row
: string
| 5 tamil
: string
| configuration	tamil	default	
< row
: string
| 5 turkish
: string
| configuration	turkish	default	
< row
: string
| 5 yiddish
: string
| configuration	yiddish	default	
< row
: string
| 6 arabic 0001 0001
: string
| mapping	arabic	asciiword	1	arabic_stem
< row
: string
| 6 arabic 0002 0001
: string
| mapping	arabic	word	1	arabic_stem
< row
: string
| 6 arabic 0003 0001
: string
| mapping	arabic	numword	1	simple
< row
: string
| 6 arabic 0004 0001
: string
| mapping	arabic	email	1	simple
< row
: string
| 6 arabic 0005 0001
: string
| mapping	arabic	url	1	simple
< row
: string
| 6 arabic 0006 0001
: string
| mapping	arabic	host	1	simple
< row
: string
| 6 arabic 0007 0001
: string
| mapping	arabic	sfloat	1	simple
< row
: string
| 6 arabic 0008 0001
: string
| mapping	arabic	version	1	simple
< row
: string
| 6 arabic 0009 0001
: string
| mapping	arabic	hword_numpart	1	simple
< row
: string
| 6 arabic 0010 0001
: string
| mapping	arabic	hword_part	1	arabic_stem
< row
: string
| 6 arabic 0011 0001
: string
| mapping	arabic	hword_asciipart	1	arabic_stem
< row
: string
| 6 arabic 0015 0001
: string
| mapping	arabic	numhword	1	simple
< row
: string
| 6 arabic 0016 0001
: string
| mapping	arabic	asciihword	1	arabic_stem
< row
: string
| 6 arabic 0017 0001
: string
| mapping	arabic	hword	1	arabic_stem
< row
: string
| 6 arabic 0018 0001
: string
| mapping	arabic	url_path	1	simple
< row
: string
| 6 arabic 0019 0001
: string
| mapping	arabic	file	1	simple
< row
: string
| 6 arabic 0020 0001
: string
| mapping	arabic	float	1	simple
< row
: string
| 6 arabic 0021 0001
: string
| mapping	arabic	int	1	simple
< row
: string
| 6 arabic 0022 0001
: string
| mapping	arabic	uint	1	simple
< row
: string
| 6 armenian 0001 0001
: string
| mapping	armenian	asciiword	1	armenian_stem
< row
: string
| 6 armenian 0002 0001
: string
| mapping	armenian	word	1	armenian_stem
< row
: string
| 6 armenian 0003 0001
: string
| mapping	armenian	numword	1	simple
< row
: string
| 6 armenian 0004 0001
: string
| mapping	armenian	email	1	simple
< row
: string
| 6 armenian 0005 0001
: string
| mapping	armenian	url	1	simple
< row
: string
| 6 armenian 0006 0001
: string
| mapping	armenian	host	1	simple
< row
: string
| 6 armenian 0007 0001
: string
| mapping	armenian	sfloat	1	simple
< row
: string
| 6 armenian 0008 0001
: string
| mapping	armenian	version	1	simple
< row
: string
| 6 armenian 0009 0001
: string
| mapping	armenian	hword_numpart	1	simple
< row
: string
| 6 armenian 0010 0001
: string
| mapping	armenian	hword_part	1	armenian_stem
< row
: string
| 6 armenian 0011 0001
: string
| mapping	armenian	hword_asciipart	1	armenian_stem
< row
: string
| 6 armenian 0015 0001
: string
| mapping	armenian	numhword	1	simple
< row
: string
| 6 armenian 0016 0001
: string
| mapping	armenian	asciihword	1	armenian_stem
< row
: string
| 6 armenian 0017 0001
: string
| mapping	armenian	hword	1	armenian_stem
< row
: string
| 6 armenian 0018 0001
: string
| mapping	armenian	url_path	1	simple
< row
: string
| 6 armenian 0019 0001
: string
| mapping	armenian	file	1	simple
< row
: string
| 6 armenian 0020 0001
: string
| mapping	armenian	float	1	simple
< row
: string
| 6 armenian 0021 0001
: string
| mapping	armenian	int	1	simple
< row
: string
| 6 armenian 0022 0001
: string
| mapping	armenian	uint	1	simple
< row
: string
| 6 basque 0001 0001
: string
| mapping	basque	asciiword	1	basque_stem
< row
: string
| 6 basque 0002 0001
: string
| mapping	basque	word	1	basque_stem
< row
: string
| 6 basque 0003 0001
: string
| mapping	basque	numword	1	simple
< row
: string
| 6 basque 0004 0001
: string
| mapping	basque	email	1	simple
< row
: string
| 6 basque 0005 0001
: string
| mapping	basque	url	1	simple
< row
: string
| 6 basque 0006 0001
: string
| mapping	basque	host	1	simple
< row
: string
| 6 basque 0007 0001
: string
| mapping	basque	sfloat	1	simple
< row
: string
| 6 basque 0008 0001
: string
| mapping	basque	version	1	simple
< row
: string
| 6 basque 0009 0001
: string
| mapping	basque	hword_numpart	1	simple
< row
: string
| 6 basque 0010 0001
: string
| mapping	basque	hword_part	1	basque_stem
< row
: string
| 6 basque 0011 0001
: string
| mapping	basque	hword_asciipart	1	basque_stem
< row
: string
| 6 basque 0015 0001
: string
| mapping	basque	numhword	1	simple
< row
: string
| 6 basque 0016 0001
: string
| mapping	basque	asciihword	1	basque_stem
< row
: string
| 6 basque 0017 0001
: string
| mapping	basque	hword	1	basque_stem
< row
: string
| 6 basque 0018 0001
: string
| mapping	basque	url_path	1	simple
< row
: string
| 6 basque 0019 0001
: string
| mapping	basque	file	1	simple
< row
: string
| 6 basque 0020 0001
: string
| mapping	basque	float	1	simple
< row
: string
| 6 basque 0021 0001
: string
| mapping	basque	int	1	simple
< row
: string
| 6 basque 0022 0001
: string
| mapping	basque	uint	1	simple
< row
: string
| 6 catalan 0001 0001
: string
| mapping	catalan	asciiword	1	catalan_stem
< row
: string
| 6 catalan 0002 0001
: string
| mapping	catalan	word	1	catalan_stem
< row
: string
| 6 catalan 0003 0001
: string
| mapping	catalan	numword	1	simple
< row
: string
| 6 catalan 0004 0001
: string
| mapping	catalan	email	1	simple
< row
: string
| 6 catalan 0005 0001
: string
| mapping	catalan	url	1	simple
< row
: string
| 6 catalan 0006 0001
: string
| mapping	catalan	host	1	simple
< row
: string
| 6 catalan 0007 0001
: string
| mapping	catalan	sfloat	1	simple
< row
: string
| 6 catalan 0008 0001
: string
| mapping	catalan	version	1	simple
< row
: string
| 6 catalan 0009 0001
: string
| mapping	catalan	hword_numpart	1	simple
< row
: string
| 6 catalan 0010 0001
: string
| mapping	catalan	hword_part	1	catalan_stem
< row
: string
| 6 catalan 0011 0001
: string
| mapping	catalan	hword_asciipart	1	catalan_stem
< row
: string
| 6 catalan 0015 0001
: string
| mapping	catalan	numhword	1	simple
< row
: string
| 6 catalan 0016 0001
: string
| mapping	catalan	asciihword	1	catalan_stem
< row
: string
| 6 catalan 0017 0001
: string
| mapping	catalan	hword	1	catalan_stem
< row
: string
| 6 catalan 0018 0001
: string
| mapping	catalan	url_path	1	simple
< row
: string
| 6 catalan 0019 0001
: string
| mapping	catalan	file	1	simple
< row
: string
| 6 catalan 0020 0001
: string
| mapping	catalan	float	1	simple
< row
: string
| 6 catalan 0021 0001
: string
| mapping	catalan	int	1	simple
< row
: string
| 6 catalan 0022 0001
: string
| mapping	catalan	uint	1	simple
< row
: string
| 6 danish 0001 0001
: string
| mapping	danish	asciiword	1	danish_stem
< row
: string
| 6 danish 0002 0001
: string
| mapping	danish	word	1	danish_stem
< row
: string
| 6 danish 0003 0001
: string
| mapping	danish	numword	1	simple
< row
: string
| 6 danish 0004 0001
: string
| mapping	danish	email	1	simple
< row
: string
| 6 danish 0005 0001
: string
| mapping	danish	url	1	simple
< row
: string
| 6 danish 0006 0001
: string
| mapping	danish	host	1	simple
< row
: string
| 6 danish 0007 0001
: string
| mapping	danish	sfloat	1	simple
< row
: string
| 6 danish 0008 0001
: string
| mapping	danish	version	1	simple
< row
: string
| 6 danish 0009 0001
: string
| mapping	danish	hword_numpart	1	simple
< row
: string
| 6 danish 0010 0001
: string
| mapping	danish	hword_part	1	danish_stem
< row
: string
| 6 danish 0011 0001
: string
| mapping	danish	hword_asciipart	1	danish_stem
< row
: string
| 6 danish 0015 0001
: string
| mapping	danish	numhword	1	simple
< row
: string
| 6 danish 0016 0001
: string
| mapping	danish	asciihword	1	danish_stem
< row
: string
| 6 danish 0017 0001
: string
| mapping	danish	hword	1	danish_stem
< row
: string
| 6 danish 0018 0001
: string
| mapping	danish	url_path	1	simple
< row
: string
| 6 danish 0019 0001
: string
| mapping	danish	file	1	simple
< row
: string
| 6 danish 0020 0001
: string
| mapping	danish	float	1	simple
< row
: string
| 6 danish 0021 0001
: string
| mapping	danish	int	1	simple
< row
: string
| 6 danish 0022 0001
: string
| mapping	danish	uint	1	simple
< row
: string
| 6 dutch 0001 0001
: string
| mapping	dutch	asciiword	1	dutch_stem
< row
: string
| 6 dutch 0002 0001
: string
| mapping	dutch	word	1	dutch_stem
< row
: string
| 6 dutch 0003 0001
: string
| mapping	dutch	numword	1	simple
< row
: string
| 6 dutch 0004 0001
: string
| mapping	dutch	email	1	simple
< row
: string
| 6 dutch 0005 0001
: string
| mapping	dutch	url	1	simple
< row
: string
| 6 dutch 0006 0001
: string
| mapping	dutch	host	1	simple
< row
: string
| 6 dutch 0007 0001
: string
| mapping	dutch	sfloat	1	simple
< row
: string
| 6 dutch 0008 0001
: string
| mapping	dutch	version	1	simple
< row
: string
| 6 dutch 0009 0001
: string
| mapping	dutch	hword_numpart	1	simple
< row
: string
| 6 dutch 0010 0001
: string
| mapping	dutch	hword_part	1	dutch_stem
< row
: string
| 6 dutch 0011 0001
: string
| mapping	dutch	hword_asciipart	1	dutch_stem
< row
: string
| 6 dutch 0015 0001
: string
| mapping	dutch	numhword	1	simple
< row
: string
| 6 dutch 0016 0001
: string
| mapping	dutch	asciihword	1	dutch_stem
< row
: string
| 6 dutch 0017 0001
: string
| mapping	dutch	hword	1	dutch_stem
< row
: string
| 6 dutch 0018 0001
: string
| mapping	dutch	url_path	1	simple
< row
: string
| 6 dutch 0019 0001
: string
| mapping	dutch	file	1	simple
< row
: string
| 6 dutch 0020 0001
: string
| mapping	dutch	float	1	simple
< row
: string
| 6 dutch 0021 0001
: string
| mapping	dutch	int	1	simple
< row
: string
| 6 dutch 0022 0001
: string
| mapping	dutch	uint	1	simple
< row
: string
| 6 english 0001 0001
: string
| mapping	english	asciiword	1	english_stem
< row
: string
| 6 english 0002 0001
: string
| mapping	english	word	1	english_stem
< row
: string
| 6 english 0003 0001
: string
| mapping	english	numword	1	simple
< row
: string
| 6 english 0004 0001
: string
| mapping	english	email	1	simple
< row
: string
| 6 english 0005 0001
: string
| mapping	english	url	1	simple
< row
: string
| 6 english 0006 0001
: string
| mapping	english	host	1	simple
< row
: string
| 6 english 0007 0001
: string
| mapping	english	sfloat	1	simple
< row
: string
| 6 english 0008 0001
: string
| mapping	english	version	1	simple
< row
: string
| 6 english 0009 0001
: string
| mapping	english	hword_numpart	1	simple
< row
: string
| 6 english 0010 0001
: string
| mapping	english	hword_part	1	english_stem
< row
: string
| 6 english 0011 0001
: string
| mapping	english	hword_asciipart	1	english_stem
< row
: string
| 6 english 0015 0001
: string
| mapping	english	numhword	1	simple
< row
: string
| 6 english 0016 0001
: string
| mapping	english	asciihword	1	english_stem
< row
: string
| 6 english 0017 0001
: string
| mapping	english	hword	1	english_stem
< row
: string
| 6 english 0018 0001
: string
| mapping	english	url_path	1	simple
< row
: string
| 6 english 0019 0001
: string
| mapping	english	file	1	simple
< row
: string
| 6 english 0020 0001
: string
| mapping	english	float	1	simple
< row
: string
| 6 english 0021 0001
: string
| mapping	english	int	1	simple
< row
: string
| 6 english 0022 0001
: string
| mapping	english	uint	1	simple
< row
: string
| 6 finnish 0001 0001
: string
| mapping	finnish	asciiword	1	finnish_stem
< row
: string
| 6 finnish 0002 0001
: string
| mapping	finnish	word	1	finnish_stem
< row
: string
| 6 finnish 0003 0001
: string
| mapping	finnish	numword	1	simple
< row
: string
| 6 finnish 0004 0001
: string
| mapping	finnish	email	1	simple
< row
: string
| 6 finnish 0005 0001
: string
| mapping	finnish	url	1	simple
< row
: string
| 6 finnish 0006 0001
: string
| mapping	finnish	host	1	simple
< row
: string
| 6 finnish 0007 0001
: string
| mapping	finnish	sfloat	1	simple
< row
: string
| 6 finnish 0008 0001
: string
| mapping	finnish	version	1	simple
< row
: string
| 6 finnish 0009 0001
: string
| mapping	finnish	hword_numpart	1	simple
< row
: string
| 6 finnish 0010 0001
: string
| mapping	finnish	hword_part	1	finnish_stem
< row
: string
| 6 finnish 0011 0001
: string
| mapping	finnish	hword_asciipart	1	finnish_stem
< row
: string
| 6 finnish 0015 0001
: string
| mapping	finnish	numhword	1	simple
< row
: string
| 6 finnish 0016 0001
: string
| mapping	finnish	asciihword	1	finnish_stem
< row
: string
| 6 finnish 0017 0001
: string
| mapping	finnish	hword	1	finnish_stem
< row
: string
| 6 finnish 0018 0001
: string
| mapping	finnish	url_path	1	simple
< row
: string
| 6 finnish 0019 0001
: string
| mapping	finnish	file	1	simple
< row
: string
| 6 finnish 0020 0001
: string
| mapping	finnish	float	1	simple
< row
: string
| 6 finnish 0021 0001
: string
| mapping	finnish	int	1	simple
< row
: string
| 6 finnish 0022 0001
: string
| mapping	finnish	uint	1	simple
< row
: string
| 6 french 0001 0001
: string
| mapping	french	asciiword	1	french_stem
< row
: string
| 6 french 0002 0001
: string
| mapping	french	word	1	french_stem
< row
: string
| 6 french 0003 0001
: string
| mapping	french	numword	1	simple
< row
: string
| 6 french 0004 0001
: string
| mapping	french	email	1	simple
< row
: string
| 6 french 0005 0001
: string
| mapping	french	url	1	simple
< row
: string
| 6 french 0006 0001
: string
| mapping	french	host	1	simple
< row
: string
| 6 french 0007 0001
: string
| mapping	french	sfloat	1	simple
< row
: string
| 6 french 0008 0001
: string
| mapping	french	version	1	simple
< row
: string
| 6 french 0009 0001
: string
| mapping	french	hword_numpart	1	simple
< row
: string
| 6 french 0010 0001
: string
| mapping	french	hword_part	1	french_stem
< row
: string
| 6 french 0011 0001
: string
| mapping	french	hword_asciipart	1	french_stem
< row
: string
| 6 french 0015 0001
: string
| mapping	french	numhword	1	simple
< row
: string
| 6 french 0016 0001
: string
| mapping	french	asciihword	1	french_stem
< row
: string
| 6 french 0017 0001
: string
| mapping	french	hword	1	french_stem
< row
: string
| 6 french 0018 0001
: string
| mapping	french	url_path	1	simple
< row
: string
| 6 french 0019 0001
: string
| mapping	french	file	1	simple
< row
: string
| 6 french 0020 0001
: string
| mapping	french	float	1	simple
< row
: string
| 6 french 0021 0001
: string
| mapping	french	int	1	simple
< row
: string
| 6 french 0022 0001
: string
| mapping	french	uint	1	simple
< row
: string
| 6 german 0001 0001
: string
| mapping	german	asciiword	1	german_stem
< row
: string
| 6 german 0002 0001
: string
| mapping	german	word	1	german_stem
< row
: string
| 6 german 0003 0001
: string
| mapping	german	numword	1	simple
< row
: string
| 6 german 0004 0001
: string
| mapping	german	email	1	simple
< row
: string
| 6 german 0005 0001
: string
| mapping	german	url	1	simple
< row
: string
| 6 german 0006 0001
: string
| mapping	german	host	1	simple
< row
: string
| 6 german 0007 0001
: string
| mapping	german	sfloat	1	simple
< row
: string
| 6 german 0008 0001
: string
| mapping	german	version	1	simple
< row
: string
| 6 german 0009 0001
: string
| mapping	german	hword_numpart	1	simple
< row
: string
| 6 german 0010 0001
: string
| mapping	german	hword_part	1	german_stem
< row
: string
| 6 german 0011 0001
: string
| mapping	german	hword_asciipart	1	german_stem
< row
: string
| 6 german 0015 0001
: string
| mapping	german	numhword	1	simple
< row
: string
| 6 german 0016 0001
: string
| mapping	german	asciihword	1	german_stem
< row
: string
| 6 german 0017 0001
: string
| mapping	german	hword	1	german_stem
< row
: string
| 6 german 0018 0001
: string
| mapping	german	url_path	1	simple
< row
: string
| 6 german 0019 0001
: string
| mapping	german	file	1	simple
< row
: string
| 6 german 0020 0001
: string
| mapping	german	float	1	simple
< row
: string
| 6 german 0021 0001
: string
| mapping	german	int	1	simple
< row
: string
| 6 german 0022 0001
: string
| mapping	german	uint	1	simple
< row
: string
| 6 greek 0001 0001
: string
| mapping	greek	asciiword	1	greek_stem
< row
: string
| 6 greek 0002 0001
: string
| mapping	greek	word	1	greek_stem
< row
: string
| 6 greek 0003 0001
: string
| mapping	greek	numword	1	simple
< row
: string
| 6 greek 0004 0001
: string
| mapping	greek	email	1	simple
< row
: string
| 6 greek 0005 0001
: string
| mapping	greek	url	1	simple
< row
: string
| 6 greek 0006 0001
: string
| mapping	greek	host	1	simple
< row
: string
| 6 greek 0007 0001
: string
| mapping	greek	sfloat	1	simple
< row
: string
| 6 greek 0008 0001
: string
| mapping	greek	version	1	simple
< row
: string
| 6 greek 0009 0001
: string
| mapping	greek	hword_numpart	1	simple
< row
: string
| 6 greek 0010 0001
: string
| mapping	greek	hword_part	1	greek_stem
< row
: string
| 6 greek 0011 0001
: string
| mapping	greek	hword_asciipart	1	greek_stem
< row
: string
| 6 greek 0015 0001
: string
| mapping	greek	numhword	1	simple
< row
: string
| 6 greek 0016 0001
: string
| mapping	greek	asciihword	1	greek_stem
< row
: string
| 6 greek 0017 0001
: string
| mapping	greek	hword	1	greek_stem
< row
: string
| 6 greek 0018 0001
: string
| mapping	greek	url_path	1	simple
< row
: string
| 6 greek 0019 0001
: string
| mapping	greek	file	1	simple
< row
: string
| 6 greek 0020 0001
: string
| mapping	greek	float	1	simple
< row
: string
| 6 greek 0021 0001
: string
| mapping	greek	int	1	simple
< row
: string
| 6 greek 0022 0001
: string
| mapping	greek	uint	1	simple
< row
: string
| 6 hindi 0001 0001
: string
| mapping	hindi	asciiword	1	english_stem
< row
: string
| 6 hindi 0002 0001
: string
| mapping	hindi	word	1	hindi_stem
< row
: string
| 6 hindi 0003 0001
: string
| mapping	hindi	numword	1	simple
< row
: string
| 6 hindi 0004 0001
: string
| mapping	hindi	email	1	simple
< row
: string
| 6 hindi 0005 0001
: string
| mapping	hindi	url	1	simple
< row
: string
| 6 hindi 0006 0001
: string
| mapping	hindi	host	1	simple
< row
: string
| 6 hindi 0007 0001
: string
| mapping	hindi	sfloat	1	simple
< row
: string
| 6 hindi 0008 0001
: string
| mapping	hindi	version	1	simple
< row
: string
| 6 hindi 0009 0001
: string
| mapping	hindi	hword_numpart	1	simple
< row
: string
| 6 hindi 0010 0001
: string
| mapping	hindi	hword_part	1	hindi_stem
< row
: string
| 6 hindi 0011 0001
: string
| mapping	hindi	hword_asciipart	1	english_stem
< row
: string
| 6 hindi 0015 0001
: string
| mapping	hindi	numhword	1	simple
< row
: string
| 6 hindi 0016 0001
: string
| mapping	hindi	asciihword	1	english_stem
< row
: string
| 6 hindi 0017 0001
: string
| mapping	hindi	hword	1	hindi_stem
< row
: string
| 6 hindi 0018 0001
: string
| mapping	hindi	url_path	1	simple
< row
: string
| 6 hindi 0019 0001
: string
| mapping	hindi	file	1	simple
< row
: string
| 6 hindi 0020 0001
: string
| mapping	hindi	float	1	simple
< row
: string
| 6 hindi 0021 0001
: string
| mapping	hindi	int	1	simple
< row
: string
| 6 hindi 0022 0001
: string
| mapping	hindi	uint	1	simple
< row
: string
| 6 hungarian 0001 0001
: string
| mapping	hungarian	asciiword	1	hungarian_stem
< row
: string
| 6 hungarian 0002 0001
: string
| mapping	hungarian	word	1	hungarian_stem
< row
: string
| 6 hungarian 0003 0001
: string
| mapping	hungarian	numword	1	simple
< row
: string
| 6 hungarian 0004 0001
: string
| mapping	hungarian	email	1	simple
< row
: string
| 6 hungarian 0005 0001
: string
| mapping	hungarian	url	1	simple
< row
: string
| 6 hungarian 0006 0001
: string
| mapping	hungarian	host	1	simple
< row
: string
| 6 hungarian 0007 0001
: string
| mapping	hungarian	sfloat	1	simple
< row
: string
| 6 hungarian 0008 0001
: string
| mapping	hungarian	version	1	simple
< row
: string
| 6 hungarian 0009 0001
: string
| mapping	hungarian	hword_numpart	1	simple
< row
: string
| 6 hungarian 0010 0001
: string
| mapping	hungarian	hword_part	1	hungarian_stem
< row
: string
| 6 hungarian 0011 0001
: string
| mapping	hungarian	hword_asciipart	1	hungarian_stem
< row
: string
| 6 hungarian 0015 0001
: string
| mapping	hungarian	numhword	1	simple
< row
: string
| 6 hungarian 0016 0001
: string
| mapping	hungarian	asciihword	1	hungarian_stem
< row
: string
| 6 hungarian 0017 0001
: string
| mapping	hungarian	hword	1	hungarian_stem
< row
: string
| 6 hungarian 0018 0001
: string
| mapping	hungarian	url_path	1	simple
< row
: string
| 6 hungarian 0019 0001
: string
| mapping	hungarian	file	1	simple
< row
: string
| 6 hungarian 0020 0001
: string
| mapping	hungarian	float	1	simple
< row
: string
| 6 hungarian 0021 0001
: string
| mapping	hungarian	int	1	simple
< row
: string
| 6 hungarian 0022 0001
: string
| mapping	hungarian	uint	1	simple
< row
: string
| 6 indonesian 0001 0001
: string
| mapping	indonesian	asciiword	1	indonesian_stem
< row
: string
| 6 indonesian 0002 0001
: string
| mapping	indonesian	word	1	indonesian_stem
< row
: string
| 6 indonesian 0003 0001
: string
| mapping	indonesian	numword	1	simple
< row
: string
| 6 indonesian 0004 0001
: string
| mapping	indonesian	email	1	simple
< row
: string
| 6 indonesian 0005 0001
: string
| mapping	indonesian	url	1	simple
< row
: string
| 6 indonesian 0006 0001
: string
| mapping	indonesian	host	1	simple
< row
: string
| 6 indonesian 0007 0001
: string
| mapping	indonesian	sfloat	1	simple
< row
: string
| 6 indonesian 0008 0001
: string
| mapping	indonesian	version	1	simple
< row
: string
| 6 indonesian 0009 0001
: string
| mapping	indonesian	hword_numpart	1	simple
< row
: string
| 6 indonesian 0010 0001
: string
| mapping	indonesian	hword_part	1	indonesian_stem
< row
: string
| 6 indonesian 0011 0001
: string
| mapping	indonesian	hword_asciipart	1	indonesian_stem
< row
: string
| 6 indonesian 0015 0001
: string
| mapping	indonesian	numhword	1	simple
< row
: string
| 6 indonesian 0016 0001
: string
| mapping	indonesian	asciihword	1	indonesian_stem
< row
: string
| 6 indonesian 0017 0001
: string
| mapping	indonesian	hword	1	indonesian_stem
< row
: string
| 6 indonesian 0018 0001
: string
| mapping	indonesian	url_path	1	simple
< row
: string
| 6 indonesian 0019 0001
: string
| mapping	indonesian	file	1	simple
< row
: string
| 6 indonesian 0020 0001
: string
| mapping	indonesian	float	1	simple
< row
: string
| 6 indonesian 0021 0001
: string
| mapping	indonesian	int	1	simple
< row
: string
| 6 indonesian 0022 0001
: string
| mapping	indonesian	uint	1	simple
< row
: string
| 6 irish 0001 0001
: string
| mapping	irish	asciiword	1	irish_stem
< row
: string
| 6 irish 0002 0001
: string
| mapping	irish	word	1	irish_stem
< row
: string
| 6 irish 0003 0001
: string
| mapping	irish	numword	1	simple
< row
: string
| 6 irish 0004 0001
: string
| mapping	irish	email	1	simple
< row
: string
| 6 irish 0005 0001
: string
| mapping	irish	url	1	simple
< row
: string
| 6 irish 0006 0001
: string
| mapping	irish	host	1	simple
< row
: string
| 6 irish 0007 0001
: string
| mapping	irish	sfloat	1	simple
< row
: string
| 6 irish 0008 0001
: string
| mapping	irish	version	1	simple
< row
: string
| 6 irish 0009 0001
: string
| mapping	irish	hword_numpart	1	simple
< row
: string
| 6 irish 0010 0001
: string
| mapping	irish	hword_part	1	irish_stem
< row
: string
| 6 irish 0011 0001
: string
| mapping	irish	hword_asciipart	1	irish_stem
< row
: string
| 6 irish 0015 0001
: string
| mapping	irish	numhword	1	simple
< row
: string
| 6 irish 0016 0001
: string
| mapping	irish	asciihword	1	irish_stem
< row
: string
| 6 irish 0017 0001
: string
| mapping	irish	hword	1	irish_stem
< row
: string
| 6 irish 0018 0001
: string
| mapping	irish	url_path	1	simple
< row
: string
| 6 irish 0019 0001
: string
| mapping	irish	file	1	simple
< row
: string
| 6 irish 0020 0001
: string
| mapping	irish	float	1	simple
< row
: string
| 6 irish 0021 0001
: string
| mapping	irish	int	1	simple
< row
: string
| 6 irish 0022 0001
: string
| mapping	irish	uint	1	simple
< row
: string
| 6 italian 0001 0001
: string
| mapping	italian	asciiword	1	italian_stem
< row
: string
| 6 italian 0002 0001
: string
| mapping	italian	word	1	italian_stem
< row
: string
| 6 italian 0003 0001
: string
| mapping	italian	numword	1	simple
< row
: string
| 6 italian 0004 0001
: string
| mapping	italian	email	1	simple
< row
: string
| 6 italian 0005 0001
: string
| mapping	italian	url	1	simple
< row
: string
| 6 italian 0006 0001
: string
| mapping	italian	host	1	simple
< row
: string
| 6 italian 0007 0001
: string
| mapping	italian	sfloat	1	simple
< row
: string
| 6 italian 0008 0001
: string
| mapping	italian	version	1	simple
< row
: string
| 6 italian 0009 0001
: string
| mapping	italian	hword_numpart	1	simple
< row
: string
| 6 italian 0010 0001
: string
| mapping	italian	hword_part	1	italian_stem
< row
: string
| 6 italian 0011 0001
: string
| mapping	italian	hword_asciipart	1	italian_stem
< row
: string
| 6 italian 0015 0001
: string
| mapping	italian	numhword	1	simple
< row
: string
| 6 italian 0016 0001
: string
| mapping	italian	asciihword	1	italian_stem
< row
: string
| 6 italian 0017 0001
: string
| mapping	italian	hword	1	italian_stem
< row
: string
| 6 italian 0018 0001
: string
| mapping	italian	url_path	1	simple
< row
: string
| 6 italian 0019 0001
: string
| mapping	italian	file	1	simple
< row
: string
| 6 italian 0020 0001
: string
| mapping	italian	float	1	simple
< row
: string
| 6 italian 0021 0001
: string
| mapping	italian	int	1	simple
< row
: string
| 6 italian 0022 0001
: string
| mapping	italian	uint	1	simple
< row
: string
| 6 lithuanian 0001 0001
: string
| mapping	lithuanian	asciiword	1	lithuanian_stem
< row
: string
| 6 lithuanian 0002 0001
: string
| mapping	lithuanian	word	1	lithuanian_stem
< row
: string
| 6 lithuanian 0003 0001
: string
| mapping	lithuanian	numword	1	simple
< row
: string
| 6 lithuanian 0004 0001
: string
| mapping	lithuanian	email	1	simple
< row
: string
| 6 lithuanian 0005 0001
: string
| mapping	lithuanian	url	1	simple
< row
: string
| 6 lithuanian 0006 0001
: string
| mapping	lithuanian	host	1	simple
< row
: string
| 6 lithuanian 0007 0001
: string
| mapping	lithuanian	sfloat	1	simple
< row
: string
| 6 lithuanian 0008 0001
: string
| mapping	lithuanian	version	1	simple
< row
: string
| 6 lithuanian 0009 0001
: string
| mapping	lithuanian	hword_numpart	1	simple
< row
: string
| 6 lithuanian 0010 0001
: string
| mapping	lithuanian	hword_part	1	lithuanian_stem
< row
: string
| 6 lithuanian 0011 0001
: string
| mapping	lithuanian	hword_asciipart	1	lithuanian_stem
< row
: string
| 6 lithuanian 0015 0001
: string
| mapping	lithuanian	numhword	1	simple
< row
: string
| 6 lithuanian 0016 0001
: string
| mapping	lithuanian	asciihword	1	lithuanian_stem
< row
: string
| 6 lithuanian 0017 0001
: string
| mapping	lithuanian	hword	1	lithuanian_stem
< row
: string
| 6 lithuanian 0018 0001
: string
| mapping	lithuanian	url_path	1	simple
< row
: string
| 6 lithuanian 0019 0001
: string
| mapping	lithuanian	file	1	simple
< row
: string
| 6 lithuanian 0020 0001
: string
| mapping	lithuanian	float	1	simple
< row
: string
| 6 lithuanian 0021 0001
: string
| mapping	lithuanian	int	1	simple
< row
: string
| 6 lithuanian 0022 0001
: string
| mapping	lithuanian	uint	1	simple
< row
: string
| 6 nepali 0001 0001
: string
| mapping	nepali	asciiword	1	nepali_stem
< row
: string
| 6 nepali 0002 0001
: string
| mapping	nepali	word	1	nepali_stem
< row
: string
| 6 nepali 0003 0001
: string
| mapping	nepali	numword	1	simple
< row
: string
| 6 nepali 0004 0001
: string
| mapping	nepali	email	1	simple
< row
: string
| 6 nepali 0005 0001
: string
| mapping	nepali	url	1	simple
< row
: string
| 6 nepali 0006 0001
: string
| mapping	nepali	host	1	simple
< row
: string
| 6 nepali 0007 0001
: string
| mapping	nepali	sfloat	1	simple
< row
: string
| 6 nepali 0008 0001
: string
| mapping	nepali	version	1	simple
< row
: string
| 6 nepali 0009 0001
: string
| mapping	nepali	hword_numpart	1	simple
< row
: string
| 6 nepali 0010 0001
: string
| mapping	nepali	hword_part	1	nepali_stem
< row
: string
| 6 nepali 0011 0001
: string
| mapping	nepali	hword_asciipart	1	nepali_stem
< row
: string
| 6 nepali 0015 0001
: string
| mapping	nepali	numhword	1	simple
< row
: string
| 6 nepali 0016 0001
: string
| mapping	nepali	asciihword	1	nepali_stem
< row
: string
| 6 nepali 0017 0001
: string
| mapping	nepali	hword	1	nepali_stem
< row
: string
| 6 nepali 0018 0001
: string
| mapping	nepali	url_path	1	simple
< row
: string
| 6 nepali 0019 0001
: string
| mapping	nepali	file	1	simple
< row
: string
| 6 nepali 0020 0001
: string
| mapping	nepali	float	1	simple
< row
: string
| 6 nepali 0021 0001
: string
| mapping	nepali	int	1	simple
< row
: string
| 6 nepali 0022 0001
: string
| mapping	nepali	uint	1	simple
< row
: string
| 6 norwegian 0001 0001
: string
| mapping	norwegian	asciiword	1	norwegian_stem
< row
: string
| 6 norwegian 0002 0001
: string
| mapping	norwegian	word	1	norwegian_stem
< row
: string
| 6 norwegian 0003 0001
: string
| mapping	norwegian	numword	1	simple
< row
: string
| 6 norwegian 0004 0001
: string
| mapping	norwegian	email	1	simple
< row
: string
| 6 norwegian 0005 0001
: string
| mapping	norwegian	url	1	simple
< row
: string
| 6 norwegian 0006 0001
: string
| mapping	norwegian	host	1	simple
< row
: string
| 6 norwegian 0007 0001
: string
| mapping	norwegian	sfloat	1	simple
< row
: string
| 6 norwegian 0008 0001
: string
| mapping	norwegian	version	1	simple
< row
: string
| 6 norwegian 0009 0001
: string
| mapping	norwegian	hword_numpart	1	simple
< row
: string
| 6 norwegian 0010 0001
: string
| mapping	norwegian	hword_part	1	norwegian_stem
< row
: string
| 6 norwegian 0011 0001
: string
| mapping	norwegian	hword_asciipart	1	norwegian_stem
< row
: string
| 6 norwegian 0015 0001
: string
| mapping	norwegian	numhword	1	simple
< row
: string
| 6 norwegian 0016 0001
: string
| mapping	norwegian	asciihword	1	norwegian_stem
< row
: string
| 6 norwegian 0017 0001
: string
| mapping	norwegian	hword	1	norwegian_stem
< row
: string
| 6 norwegian 0018 0001
: string
| mapping	norwegian	url_path	1	simple
< row
: string
| 6 norwegian 0019 0001
: string
| mapping	norwegian	file	1	simple
< row
: string
| 6 norwegian 0020 0001
: string
| mapping	norwegian	float	1	simple
< row
: string
| 6 norwegian 0021 0001
: string
| mapping	norwegian	int	1	simple
< row
: string
| 6 norwegian 0022 0001
: string
| mapping	norwegian	uint	1	simple
< row
: string
| 6 portuguese 0001 0001
: string
| mapping	portuguese	asciiword	1	portuguese_stem
< row
: string
| 6 portuguese 0002 0001
: string
| mapping	portuguese	word	1	portuguese_stem
< row
: string
| 6 portuguese 0003 0001
: string
| mapping	portuguese	numword	1	simple
< row
: string
| 6 portuguese 0004 0001
: string
| mapping	portuguese	email	1	simple
< row
: string
| 6 portuguese 0005 0001
: string
| mapping	portuguese	url	1	simple
< row
: string
| 6 portuguese 0006 0001
: string
| mapping	portuguese	host	1	simple
< row
: string
| 6 portuguese 0007 0001
: string
| mapping	portuguese	sfloat	1	simple
< row
: string
| 6 portuguese 0008 0001
: string
| mapping	portuguese	version	1	simple
< row
: string
| 6 portuguese 0009 0001
: string
| mapping	portuguese	hword_numpart	1	simple
< row
: string
| 6 portuguese 0010 0001
: string
| mapping	portuguese	hword_part	1	portuguese_stem
< row
: string
| 6 portuguese 0011 0001
: string
| mapping	portuguese	hword_asciipart	1	portuguese_stem
< row
: string
| 6 portuguese 0015 0001
: string
| mapping	portuguese	numhword	1	simple
< row
: string
| 6 portuguese 0016 0001
: string
| mapping	portuguese	asciihword	1	portuguese_stem
< row
: string
| 6 portuguese 0017 0001
: string
| mapping	portuguese	hword	1	portuguese_stem
< row
: string
| 6 portuguese 0018 0001
: string
| mapping	portuguese	url_path	1	simple
< row
: string
| 6 portuguese 0019 0001
: string
| mapping	portuguese	file	1	simple
< row
: string
| 6 portuguese 0020 0001
: string
| mapping	portuguese	float	1	simple
< row
: string
| 6 portuguese 0021 0001
: string
| mapping	portuguese	int	1	simple
< row
: string
| 6 portuguese 0022 0001
: string
| mapping	portuguese	uint	1	simple
< row
: string
| 6 romanian 0001 0001
: string
| mapping	romanian	asciiword	1	romanian_stem
< row
: string
| 6 romanian 0002 0001
: string
| mapping	romanian	word	1	romanian_stem
< row
: string
| 6 romanian 0003 0001
: string
| mapping	romanian	numword	1	simple
< row
: string
| 6 romanian 0004 0001
: string
| mapping	romanian	email	1	simple
< row
: string
| 6 romanian 0005 0001
: string
| mapping	romanian	url	1	simple
< row
: string
| 6 romanian 0006 0001
: string
| mapping	romanian	host	1	simple
< row
: string
| 6 romanian 0007 0001
: string
| mapping	romanian	sfloat	1	simple
< row
: string
| 6 romanian 0008 0001
: string
| mapping	romanian	version	1	simple
< row
: string
| 6 romanian 0009 0001
: string
| mapping	romanian	hword_numpart	1	simple
< row
: string
| 6 romanian 0010 0001
: string
| mapping	romanian	hword_part	1	romanian_stem
< row
: string
| 6 romanian 0011 0001
: string
| mapping	romanian	hword_asciipart	1	romanian_stem
< row
: string
| 6 romanian 0015 0001
: string
| mapping	romanian	numhword	1	simple
< row
: string
| 6 romanian 0016 0001
: string
| mapping	romanian	asciihword	1	romanian_stem
< row
: string
| 6 romanian 0017 0001
: string
| mapping	romanian	hword	1	romanian_stem
< row
: string
| 6 romanian 0018 0001
: string
| mapping	romanian	url_path	1	simple
< row
: string
| 6 romanian 0019 0001
: string
| mapping	romanian	file	1	simple
< row
: string
| 6 romanian 0020 0001
: string
| mapping	romanian	float	1	simple
< row
: string
| 6 romanian 0021 0001
: string
| mapping	romanian	int	1	simple
< row
: string
| 6 romanian 0022 0001
: string
| mapping	romanian	uint	1	simple
< row
: string
| 6 russian 0001 0001
: string
| mapping	russian	asciiword	1	english_stem
< row
: string
| 6 russian 0002 0001
: string
| mapping	russian	word	1	russian_stem
< row
: string
| 6 russian 0003 0001
: string
| mapping	russian	numword	1	simple
< row
: string
| 6 russian 0004 0001
: string
| mapping	russian	email	1	simple
< row
: string
| 6 russian 0005 0001
: string
| mapping	russian	url	1	simple
< row
: string
| 6 russian 0006 0001
: string
| mapping	russian	host	1	simple
< row
: string
| 6 russian 0007 0001
: string
| mapping	russian	sfloat	1	simple
< row
: string
| 6 russian 0008 0001
: string
| mapping	russian	version	1	simple
< row
: string
| 6 russian 0009 0001
: string
| mapping	russian	hword_numpart	1	simple
< row
: string
| 6 russian 0010 0001
: string
| mapping	russian	hword_part	1	russian_stem
< row
: string
| 6 russian 0011 0001
: string
| mapping	russian	hword_asciipart	1	english_stem
< row
: string
| 6 russian 0015 0001
: string
| mapping	russian	numhword	1	simple
< row
: string
| 6 russian 0016 0001
: string
| mapping	russian	asciihword	1	english_stem
< row
: string
| 6 russian 0017 0001
: string
| mapping	russian	hword	1	russian_stem
< row
: string
| 6 russian 0018 0001
: string
| mapping	russian	url_path	1	simple
< row
: string
| 6 russian 0019 0001
: string
| mapping	russian	file	1	simple
< row
: string
| 6 russian 0020 0001
: string
| mapping	russian	float	1	simple
< row
: string
| 6 russian 0021 0001
: string
| mapping	russian	int	1	simple
< row
: string
| 6 russian 0022 0001
: string
| mapping	russian	uint	1	simple
< row
: string
| 6 serbian 0001 0001
: string
| mapping	serbian	asciiword	1	serbian_stem
< row
: string
| 6 serbian 0002 0001
: string
| mapping	serbian	word	1	serbian_stem
< row
: string
| 6 serbian 0003 0001
: string
| mapping	serbian	numword	1	simple
< row
: string
| 6 serbian 0004 0001
: string
| mapping	serbian	email	1	simple
< row
: string
| 6 serbian 0005 0001
: string
| mapping	serbian	url	1	simple
< row
: string
| 6 serbian 0006 0001
: string
| mapping	serbian	host	1	simple
< row
: string
| 6 serbian 0007 0001
: string
| mapping	serbian	sfloat	1	simple
< row
: string
| 6 serbian 0008 0001
: string
| mapping	serbian	version	1	simple
< row
: string
| 6 serbian 0009 0001
: string
| mapping	serbian	hword_numpart	1	simple
< row
: string
| 6 serbian 0010 0001
: string
| mapping	serbian	hword_part	1	serbian_stem
< row
: string
| 6 serbian 0011 0001
: string
| mapping	serbian	hword_asciipart	1	serbian_stem
< row
: string
| 6 serbian 0015 0001
: string
| mapping	serbian	numhword	1	simple
< row
: string
| 6 serbian 0016 0001
: string
| mapping	serbian	asciihword	1	serbian_stem
< row
: string
| 6 serbian 0017 0001
: string
| mapping	serbian	hword	1	serbian_stem
< row
: string
| 6 serbian 0018 0001
: string
| mapping	serbian	url_path	1	simple
< row
: string
| 6 serbian 0019 0001
: string
| mapping	serbian	file	1	simple
< row
: string
| 6 serbian 0020 0001
: string
| mapping	serbian	float	1	simple
< row
: string
| 6 serbian 0021 0001
: string
| mapping	serbian	int	1	simple
< row
: string
| 6 serbian 0022 0001
: string
| mapping	serbian	uint	1	simple
< row
: string
| 6 simple 0001 0001
: string
| mapping	simple	asciiword	1	simple
< row
: string
| 6 simple 0002 0001
: string
| mapping	simple	word	1	simple
< row
: string
| 6 simple 0003 0001
: string
| mapping	simple	numword	1	simple
< row
: string
| 6 simple 0004 0001
: string
| mapping	simple	email	1	simple
< row
: string
| 6 simple 0005 0001
: string
| mapping	simple	url	1	simple
< row
: string
| 6 simple 0006 0001
: string
| mapping	simple	host	1	simple
< row
: string
| 6 simple 0007 0001
: string
| mapping	simple	sfloat	1	simple
< row
: string
| 6 simple 0008 0001
: string
| mapping	simple	version	1	simple
< row
: string
| 6 simple 0009 0001
: string
| mapping	simple	hword_numpart	1	simple
< row
: string
| 6 simple 0010 0001
: string
| mapping	simple	hword_part	1	simple
< row
: string
| 6 simple 0011 0001
: string
| mapping	simple	hword_asciipart	1	simple
< row
: string
| 6 simple 0015 0001
: string
| mapping	simple	numhword	1	simple
< row
: string
| 6 simple 0016 0001
: string
| mapping	simple	asciihword	1	simple
< row
: string
| 6 simple 0017 0001
: string
| mapping	simple	hword	1	simple
< row
: string
| 6 simple 0018 0001
: string
| mapping	simple	url_path	1	simple
< row
: string
| 6 simple 0019 0001
: string
| mapping	simple	file	1	simple
< row
: string
| 6 simple 0020 0001
: string
| mapping	simple	float	1	simple
< row
: string
| 6 simple 0021 0001
: string
| mapping	simple	int	1	simple
< row
: string
| 6 simple 0022 0001
: string
| mapping	simple	uint	1	simple
< row
: string
| 6 spanish 0001 0001
: string
| mapping	spanish	asciiword	1	spanish_stem
< row
: string
| 6 spanish 0002 0001
: string
| mapping	spanish	word	1	spanish_stem
< row
: string
| 6 spanish 0003 0001
: string
| mapping	spanish	numword	1	simple
< row
: string
| 6 spanish 0004 0001
: string
| mapping	spanish	email	1	simple
< row
: string
| 6 spanish 0005 0001
: string
| mapping	spanish	url	1	simple
< row
: string
| 6 spanish 0006 0001
: string
| mapping	spanish	host	1	simple
< row
: string
| 6 spanish 0007 0001
: string
| mapping	spanish	sfloat	1	simple
< row
: string
| 6 spanish 0008 0001
: string
| mapping	spanish	version	1	simple
< row
: string
| 6 spanish 0009 0001
: string
| mapping	spanish	hword_numpart	1	simple
< row
: string
| 6 spanish 0010 0001
: string
| mapping	spanish	hword_part	1	spanish_stem
< row
: string
| 6 spanish 0011 0001
: string
| mapping	spanish	hword_asciipart	1	spanish_stem
< row
: string
| 6 spanish 0015 0001
: string
| mapping	spanish	numhword	1	simple
< row
: string
| 6 spanish 0016 0001
: string
| mapping	spanish	asciihword	1	spanish_stem
< row
: string
| 6 spanish 0017 0001
: string
| mapping	spanish	hword	1	spanish_stem
< row
: string
| 6 spanish 0018 0001
: string
| mapping	spanish	url_path	1	simple
< row
: string
| 6 spanish 0019 0001
: string
| mapping	spanish	file	1	simple
< row
: string
| 6 spanish 0020 0001
: string
| mapping	spanish	float	1	simple
< row
: string
| 6 spanish 0021 0001
: string
| mapping	spanish	int	1	simple
< row
: string
| 6 spanish 0022 0001
: string
| mapping	spanish	uint	1	simple
< row
: string
| 6 swedish 0001 0001
: string
| mapping	swedish	asciiword	1	swedish_stem
< row
: string
| 6 swedish 0002 0001
: string
| mapping	swedish	word	1	swedish_stem
< row
: string
| 6 swedish 0003 0001
: string
| mapping	swedish	numword	1	simple
< row
: string
| 6 swedish 0004 0001
: string
| mapping	swedish	email	1	simple
< row
: string
| 6 swedish 0005 0001
: string
| mapping	swedish	url	1	simple
< row
: string
| 6 swedish 0006 0001
: string
| mapping	swedish	host	1	simple
< row
: string
| 6 swedish 0007 0001
: string
| mapping	swedish	sfloat	1	simple
< row
: string
| 6 swedish 0008 0001
: string
| mapping	swedish	version	1	simple
< row
: string
| 6 swedish 0009 0001
: string
| mapping	swedish	hword_numpart	1	simple
< row
: string
| 6 swedish 0010 0001
: string
| mapping	swedish	hword_part	1	swedish_stem
< row
: string
| 6 swedish 0011 0001
: string
| mapping	swedish	hword_asciipart	1	swedish_stem
< row
: string
| 6 swedish 0015 0001
: string
| mapping	swedish	numhword	1	simple
< row
: string
| 6 swedish 0016 0001
: string
| mapping	swedish	asciihword	1	swedish_stem
< row
: string
| 6 swedish 0017 0001
: string
| mapping	swedish	hword	1	swedish_stem
< row
: string
| 6 swedish 0018 0001
: string
| mapping	swedish	url_path	1	simple
< row
: string
| 6 swedish 0019 0001
: string
| mapping	swedish	file	1	simple
< row
: string
| 6 swedish 0020 0001
: string
| mapping	swedish	float	1	simple
< row
: string
| 6 swedish 0021 0001
: string
| mapping	swedish	int	1	simple
< row
: string
| 6 swedish 0022 0001
: string
| mapping	swedish	uint	1	simple
< row
: string
| 6 tamil 0001 0001
: string
| mapping	tamil	asciiword	1	tamil_stem
< row
: string
| 6 tamil 0002 0001
: string
| mapping	tamil	word	1	tamil_stem
< row
: string
| 6 tamil 0003 0001
: string
| mapping	tamil	numword	1	simple
< row
: string
| 6 tamil 0004 0001
: string
| mapping	tamil	email	1	simple
< row
: string
| 6 tamil 0005 0001
: string
| mapping	tamil	url	1	simple
< row
: string
| 6 tamil 0006 0001
: string
| mapping	tamil	host	1	simple
< row
: string
| 6 tamil 0007 0001
: string
| mapping	tamil	sfloat	1	simple
< row
: string
| 6 tamil 0008 0001
: string
| mapping	tamil	version	1	simple
< row
: string
| 6 tamil 0009 0001
: string
| mapping	tamil	hword_numpart	1	simple
< row
: string
| 6 tamil 0010 0001
: string
| mapping	tamil	hword_part	1	tamil_stem
< row
: string
| 6 tamil 0011 0001
: string
| mapping	tamil	hword_asciipart	1	tamil_stem
< row
: string
| 6 tamil 0015 0001
: string
| mapping	tamil	numhword	1	simple
< row
: string
| 6 tamil 0016 0001
: string
| mapping	tamil	asciihword	1	tamil_stem
< row
: string
| 6 tamil 0017 0001
: string
| mapping	tamil	hword	1	tamil_stem
< row
: string
| 6 tamil 0018 0001
: string
| mapping	tamil	url_path	1	simple
< row
: string
| 6 tamil 0019 0001
: string
| mapping	tamil	file	1	simple
< row
: string
| 6 tamil 0020 0001
: string
| mapping	tamil	float	1	simple
< row
: string
| 6 tamil 0021 0001
: string
| mapping	tamil	int	1	simple
< row
: string
| 6 tamil 0022 0001
: string
| mapping	tamil	uint	1	simple
< row
: string
| 6 turkish 0001 0001
: string
| mapping	turkish	asciiword	1	turkish_stem
< row
: string
| 6 turkish 0002 0001
: string
| mapping	turkish	word	1	turkish_stem
< row
: string
| 6 turkish 0003 0001
: string
| mapping	turkish	numword	1	simple
< row
: string
| 6 turkish 0004 0001
: string
| mapping	turkish	email	1	simple
< row
: string
| 6 turkish 0005 0001
: string
| mapping	turkish	url	1	simple
< row
: string
| 6 turkish 0006 0001
: string
| mapping	turkish	host	1	simple
< row
: string
| 6 turkish 0007 0001
: string
| mapping	turkish	sfloat	1	simple
< row
: string
| 6 turkish 0008 0001
: string
| mapping	turkish	version	1	simple
< row
: string
| 6 turkish 0009 0001
: string
| mapping	turkish	hword_numpart	1	simple
< row
: string
| 6 turkish 0010 0001
: string
| mapping	turkish	hword_part	1	turkish_stem
< row
: string
| 6 turkish 0011 0001
: string
| mapping	turkish	hword_asciipart	1	turkish_stem
< row
: string
| 6 turkish 0015 0001
: string
| mapping	turkish	numhword	1	simple
< row
: string
| 6 turkish 0016 0001
: string
| mapping	turkish	asciihword	1	turkish_stem
< row
: string
| 6 turkish 0017 0001
: string
| mapping	turkish	hword	1	turkish_stem
< row
: string
| 6 turkish 0018 0001
: string
| mapping	turkish	url_path	1	simple
< row
: string
| 6 turkish 0019 0001
: string
| mapping	turkish	file	1	simple
< row
: string
| 6 turkish 0020 0001
: string
| mapping	turkish	float	1	simple
< row
: string
| 6 turkish 0021 0001
: string
| mapping	turkish	int	1	simple
< row
: string
| 6 turkish 0022 0001
: string
| mapping	turkish	uint	1	simple
< row
: string
| 6 yiddish 0001 0001
: string
| mapping	yiddish	asciiword	1	yiddish_stem
< row
: string
| 6 yiddish 0002 0001
: string
| mapping	yiddish	word	1	yiddish_stem
< row
: string
| 6 yiddish 0003 0001
: string
| mapping	yiddish	numword	1	simple
< row
: string
| 6 yiddish 0004 0001
: string
| mapping	yiddish	email	1	simple
< row
: string
| 6 yiddish 0005 0001
: string
| mapping	yiddish	url	1	simple
< row
: string
| 6 yiddish 0006 0001
: string
| mapping	yiddish	host	1	simple
< row
: string
| 6 yiddish 0007 0001
: string
| mapping	yiddish	sfloat	1	simple
< row
: string
| 6 yiddish 0008 0001
: string
| mapping	yiddish	version	1	simple
< row
: string
| 6 yiddish 0009 0001
: string
| mapping	yiddish	hword_numpart	1	simple
< row
: string
| 6 yiddish 0010 0001
: string
| mapping	yiddish	hword_part	1	yiddish_stem
< row
: string
| 6 yiddish 0011 0001
: string
| mapping	yiddish	hword_asciipart	1	yiddish_stem
< row
: string
| 6 yiddish 0015 0001
: string
| mapping	yiddish	numhword	1	simple
< row
: string
| 6 yiddish 0016 0001
: string
| mapping	yiddish	asciihword	1	yiddish_stem
< row
: string
| 6 yiddish 0017 0001
: string
| mapping	yiddish	hword	1	yiddish_stem
< row
: string
| 6 yiddish 0018 0001
: string
| mapping	yiddish	url_path	1	simple
< row
: string
| 6 yiddish 0019 0001
: string
| mapping	yiddish	file	1	simple
< row
: string
| 6 yiddish 0020 0001
: string
| mapping	yiddish	float	1	simple
< row
: string
| 6 yiddish 0021 0001
: string
| mapping	yiddish	int	1	simple
< row
: string
| 6 yiddish 0022 0001
: string
| mapping	yiddish	uint	1	simple

== TestTextSearchBuiltins pg18#1
> query
| SELECT (SELECT count(*) FROM pg_ts_parser WHERE prsnamespace <> 'pg_catalog'::regnamespace)
|   + (SELECT count(*) FROM pg_ts_template WHERE tmplnamespace <> 'pg_catalog'::regnamespace)
|   + (SELECT count(*) FROM pg_ts_dict WHERE dictnamespace <> 'pg_catalog'::regnamespace)
|   + (SELECT count(*) FROM pg_ts_config WHERE cfgnamespace <> 'pg_catalog'::regnamespace)
< result
< column "?column?" "INT8"
< row
: int64 0
> query
| SELECT key, line FROM (
|   SELECT '1 ' || p.prsname AS key, concat_ws(E'\t', 'parser', p.prsname, p.prsstart::regproc, p.prstoken::regproc, p.prsend::regproc,
|       coalesce(nullif(p.prsheadline, 0)::regproc::text, ''), p.prslextype::regproc,
|       CASE WHEN CASE WHEN current_setting('server_version_num')::int >= 150000 THEN p.oid < 12000
|   ELSE EXISTS (SELECT 1 FROM pg_depend pd WHERE pd.deptype = 'p' AND pd.refclassid = 'pg_ts_parser'::regclass AND pd.refobjid = p.oid) END THEN 'pinned' ELSE '' END) AS line
|     FROM pg_ts_parser p
|   UNION ALL
|   SELECT '2 ' || p.prsname || ' ' || lpad(t.tokid::text, 4, '0'), concat_ws(E'\t', 'token', p.prsname, t.tokid, t.alias)
|     FROM pg_ts_parser p, ts_token_type(p.oid) t
|   UNION ALL
|   SELECT '3 ' || t.tmplname, concat_ws(E'\t', 'template', t.tmplname, coalesce(nullif(t.tmplinit, 0)::regproc::text, ''), t.tmpllexize::regproc,
|       CASE WHEN CASE WHEN current_setting('server_version_num')::int >= 150000 THEN t.oid < 12000
|   ELSE EXISTS (SELECT 1 FROM pg_depend pd WHERE pd.deptype = 'p' AND pd.refclassid = 'pg_ts_template'::regclass AND pd.refobjid = t.oid) END THEN 'pinned' ELSE '' END)
|     FROM pg_ts_template t
|   UNION ALL
|   SELECT '4 ' || d.dictname, concat_ws(E'\t', 'dictionary', d.dictname, t.tmplname, coalesce(d.dictinitoption, ''),
|       CASE WHEN CASE WHEN current_setting('server_version_num')::int >= 150000 THEN d.oid < 12000
|   ELSE EXISTS (SELECT 1 FROM pg_depend pd WHERE pd.deptype = 'p' AND pd.refclassid = 'pg_ts_dict'::regclass AND pd.refobjid = d.oid) END THEN 'pinned' ELSE '' END)
|     FROM pg_ts_dict d JOIN pg_ts_template t ON t.oid = d.dicttemplate
|   UNION ALL
|   SELECT '5 ' || c.cfgname, concat_ws(E'\t', 'configuration', c.cfgname, p.prsname,
|       CASE WHEN CASE WHEN current_setting('server_version_num')::int >= 150000 THEN c.oid < 12000
|   ELSE EXISTS (SELECT 1 FROM pg_depend pd WHERE pd.deptype = 'p' AND pd.refclassid = 'pg_ts_config'::regclass AND pd.refobjid = c.oid) END THEN 'pinned' ELSE '' END)
|     FROM pg_ts_config c JOIN pg_ts_parser p ON p.oid = c.cfgparser
|   UNION ALL
|   SELECT '6 ' || c.cfgname || ' ' || lpad(m.maptokentype::text, 4, '0') || ' ' || lpad(m.mapseqno::text, 4, '0'),
|       concat_ws(E'\t', 'mapping', c.cfgname, t.alias, m.mapseqno, d.dictname)
|     FROM pg_ts_config_map m JOIN pg_ts_config c ON c.oid = m.mapcfg JOIN pg_ts_dict d ON d.oid = m.mapdict
|     JOIN ts_token_type(c.cfgparser) t ON t.tokid = m.maptokentype
| ) x ORDER BY key
< result
< column "key" "TEXT"
< column "line" "TEXT"
< row
: string
| 1 default
: string
| parser	default	prsd_start	prsd_nexttoken	prsd_end	prsd_headline	prsd_lextype	pinned
< row
: string
| 2 default 0001
: string
| token	default	1	asciiword
< row
: string
| 2 default 0002
: string
| token	default	2	word
< row
: string
| 2 default 0003
: string
| token	default	3	numword
< row
: string
| 2 default 0004
: string
| token	default	4	email
< row
: string
| 2 default 0005
: string
| token	default	5	url
< row
: string
| 2 default 0006
: string
| token	default	6	host
< row
: string
| 2 default 0007
: string
| token	default	7	sfloat
< row
: string
| 2 default 0008
: string
| token	default	8	version
< row
: string
| 2 default 0009
: string
| token	default	9	hword_numpart
< row
: string
| 2 default 0010
: string
| token	default	10	hword_part
< row
: string
| 2 default 0011
: string
| token	default	11	hword_asciipart
< row
: string
| 2 default 0012
: string
| token	default	12	blank
< row
: string
| 2 default 0013
: string
| token	default	13	tag
< row
: string
| 2 default 0014
: string
| token	default	14	protocol
< row
: string
| 2 default 0015
: string
| token	default	15	numhword
< row
: string
| 2 default 0016
: string
| token	default	16	asciihword
< row
: string
| 2 default 0017
: string
| token	default	17	hword
< row
: string
| 2 default 0018
: string
| token	default	18	url_path
< row
: string
| 2 default 0019
: string
| token	default	19	file
< row
: string
| 2 default 0020
: string
| token	default	20	float
< row
: string
| 2 default 0021
: string
| token	default	21	int
< row
: string
| 2 default 0022
: string
| token	default	22	uint
< row
: string
| 2 default 0023
: string
| token	default	23	entity
< row
: string
| 3 ispell
: string
| template	ispell	dispell_init	dispell_lexize	pinned
< row
: string
| 3 simple
: string
| template	simple	dsimple_init	dsimple_lexize	pinned
< row
: string
| 3 snowball
: string
| template	snowball	dsnowball_init	dsnowball_lexize	
< row
: string
| 3 synonym
: string
| template	synonym	dsynonym_init	dsynonym_lexize	pinned
< row
: string
| 3 thesaurus
: string
| template	thesaurus	thesaurus_init	thesaurus_lexize	pinned
< row
: string
| 4 arabic_stem
: string
| dictionary	arabic_stem	snowball	language = 'arabic'	
< row
: string
| 4 armenian_stem
: string
| dictionary	armenian_stem	snowball	language = 'armenian'	
< row
: string
| 4 basque_stem
: string
| dictionary	basque_stem	snowball	language = 'basque'	
< row
: string
| 4 catalan_stem
: string
| dictionary	catalan_stem	snowball	language = 'catalan'	
< row
: string
| 4 danish_stem
: string
| dictionary	danish_stem	snowball	language = 'danish', stopwords = 'danish'	
< row
: string
| 4 dutch_stem
: string
| dictionary	dutch_stem	snowball	language = 'dutch', stopwords = 'dutch'	
< row
: string
| 4 english_stem
: string
| dictionary	english_stem	snowball	language = 'english', stopwords = 'english'	
< row
: string
| 4 estonian_stem
: string
| dictionary	estonian_stem	snowball	language = 'estonian'	
< row
: string
| 4 finnish_stem
: string
| dictionary	finnish_stem	snowball	language = 'finnish', stopwords = 'finnish'	
< row
: string
| 4 french_stem
: string
| dictionary	french_stem	snowball	language = 'french', stopwords = 'french'	
< row
: string
| 4 german_stem
: string
| dictionary	german_stem	snowball	language = 'german', stopwords = 'german'	
< row
: string
| 4 greek_stem
: string
| dictionary	greek_stem	snowball	language = 'greek'	
< row
: string
| 4 hindi_stem
: string
| dictionary	hindi_stem	snowball	language = 'hindi'	
< row
: string
| 4 hungarian_stem
: string
| dictionary	hungarian_stem	snowball	language = 'hungarian', stopwords = 'hungarian'	
< row
: string
| 4 indonesian_stem
: string
| dictionary	indonesian_stem	snowball	language = 'indonesian'	
< row
: string
| 4 irish_stem
: string
| dictionary	irish_stem	snowball	language = 'irish'	
< row
: string
| 4 italian_stem
: string
| dictionary	italian_stem	snowball	language = 'italian', stopwords = 'italian'	
< row
: string
| 4 lithuanian_stem
: string
| dictionary	lithuanian_stem	snowball	language = 'lithuanian'	
< row
: string
| 4 nepali_stem
: string
| dictionary	nepali_stem	snowball	language = 'nepali', stopwords = 'nepali'	
< row
: string
| 4 norwegian_stem
: string
| dictionary	norwegian_stem	snowball	language = 'norwegian', stopwords = 'norwegian'	
< row
: string
| 4 portuguese_stem
: string
| dictionary	portuguese_stem	snowball	language = 'portuguese', stopwords = 'portuguese'	
< row
: string
| 4 romanian_stem
: string
| dictionary	romanian_stem	snowball	language = 'romanian'	
< row
: string
| 4 russian_stem
: string
| dictionary	russian_stem	snowball	language = 'russian', stopwords = 'russian'	
< row
: string
| 4 serbian_stem
: string
| dictionary	serbian_stem	snowball	language = 'serbian'	
< row
: string
| 4 simple
: string
| dictionary	simple	simple		pinned
< row
: string
| 4 spanish_stem
: string
| dictionary	spanish_stem	snowball	language = 'spanish', stopwords = 'spanish'	
< row
: string
| 4 swedish_stem
: string
| dictionary	swedish_stem	snowball	language = 'swedish', stopwords = 'swedish'	
< row
: string
| 4 tamil_stem
: string
| dictionary	tamil_stem	snowball	language = 'tamil'	
< row
: string
| 4 turkish_stem
: string
| dictionary	turkish_stem	snowball	language = 'turkish', stopwords = 'turkish'	
< row
: string
| 4 yiddish_stem
: string
| dictionary	yiddish_stem	snowball	language = 'yiddish'	
< row
: string
| 5 arabic
: string
| configuration	arabic	default	
< row
: string
| 5 armenian
: string
| configuration	armenian	default	
< row
: string
| 5 basque
: string
| configuration	basque	default	
< row
: string
| 5 catalan
: string
| configuration	catalan	default	
< row
: string
| 5 danish
: string
| configuration	danish	default	
< row
: string
| 5 dutch
: string
| configuration	dutch	default	
< row
: string
| 5 english
: string
| configuration	english	default	
< row
: string
| 5 estonian
: string
| configuration	estonian	default	
< row
: string
| 5 finnish
: string
| configuration	finnish	default	
< row
: string
| 5 french
: string
| configuration	french	default	
< row
: string
| 5 german
: string
| configuration	german	default	
< row
: string
| 5 greek
: string
| configuration	greek	default	
< row
: string
| 5 hindi
: string
| configuration	hindi	default	
< row
: string
| 5 hungarian
: string
| configuration	hungarian	default	
< row
: string
| 5 indonesian
: string
| configuration	indonesian	default	
< row
: string
| 5 irish
: string
| configuration	irish	default	
< row
: string
| 5 italian
: string
| configuration	italian	default	
< row
: string
| 5 lithuanian
: string
| configuration	lithuanian	default	
< row
: string
| 5 nepali
: string
| configuration	nepali	default	
< row
: string
| 5 norwegian
: string
| configuration	norwegian	default	
< row
: string
| 5 portuguese
: string
| configuration	portuguese	default	
< row
: string
| 5 romanian
: string
| configuration	romanian	default	
< row
: string
| 5 russian
: string
| configuration	russian	default	
< row
: string
| 5 serbian
: string
| configuration	serbian	default	
< row
: string
| 5 simple
: string
| configuration	simple	default	pinned
< row
: string
| 5 spanish
: string
| configuration	spanish	default	
< row
: string
| 5 swedish
: string
| configuration	swedish	default	
< row
: string
| 5 tamil
: string
| configuration	tamil	default	
< row
: string
| 5 turkish
: string
| configuration	turkish	default	
< row
: string
| 5 yiddish
: string
| configuration	yiddish	default	
< row
: string
| 6 arabic 0001 0001
: string
| mapping	arabic	asciiword	1	arabic_stem
< row
: string
| 6 arabic 0002 0001
: string
| mapping	arabic	word	1	arabic_stem
< row
: string
| 6 arabic 0003 0001
: string
| mapping	arabic	numword	1	simple
< row
: string
| 6 arabic 0004 0001
: string
| mapping	arabic	email	1	simple
< row
: string
| 6 arabic 0005 0001
: string
| mapping	arabic	url	1	simple
< row
: string
| 6 arabic 0006 0001
: string
| mapping	arabic	host	1	simple
< row
: string
| 6 arabic 0007 0001
: string
| mapping	arabic	sfloat	1	simple
< row
: string
| 6 arabic 0008 0001
: string
| mapping	arabic	version	1	simple
< row
: string
| 6 arabic 0009 0001
: string
| mapping	arabic	hword_numpart	1	simple
< row
: string
| 6 arabic 0010 0001
: string
| mapping	arabic	hword_part	1	arabic_stem
< row
: string
| 6 arabic 0011 0001
: string
| mapping	arabic	hword_asciipart	1	arabic_stem
< row
: string
| 6 arabic 0015 0001
: string
| mapping	arabic	numhword	1	simple
< row
: string
| 6 arabic 0016 0001
: string
| mapping	arabic	asciihword	1	arabic_stem
< row
: string
| 6 arabic 0017 0001
: string
| mapping	arabic	hword	1	arabic_stem
< row
: string
| 6 arabic 0018 0001
: string
| mapping	arabic	url_path	1	simple
< row
: string
| 6 arabic 0019 0001
: string
| mapping	arabic	file	1	simple
< row
: string
| 6 arabic 0020 0001
: string
| mapping	arabic	float	1	simple
< row
: string
| 6 arabic 0021 0001
: string
| mapping	arabic	int	1	simple
< row
: string
| 6 arabic 0022 0001
: string
| mapping	arabic	uint	1	simple
< row
: string
| 6 armenian 0001 0001
: string
| mapping	armenian	asciiword	1	armenian_stem
< row
: string
| 6 armenian 0002 0001
: string
| mapping	armenian	word	1	armenian_stem
< row
: string
| 6 armenian 0003 0001
: string
| mapping	armenian	numword	1	simple
< row
: string
| 6 armenian 0004 0001
: string
| mapping	armenian	email	1	simple
< row
: string
| 6 armenian 0005 0001
: string
| mapping	armenian	url	1	simple
< row
: string
| 6 armenian 0006 0001
: string
| mapping	armenian	host	1	simple
< row
: string
| 6 armenian 0007 0001
: string
| mapping	armenian	sfloat	1	simple
< row
: string
| 6 armenian 0008 0001
: string
| mapping	armenian	version	1	simple
< row
: string
| 6 armenian 0009 0001
: string
| mapping	armenian	hword_numpart	1	simple
< row
: string
| 6 armenian 0010 0001
: string
| mapping	armenian	hword_part	1	armenian_stem
< row
: string
| 6 armenian 0011 0001
: string
| mapping	armenian	hword_asciipart	1	armenian_stem
< row
: string
| 6 armenian 0015 0001
: string
| mapping	armenian	numhword	1	simple
< row
: string
| 6 armenian 0016 0001
: string
| mapping	armenian	asciihword	1	armenian_stem
< row
: string
| 6 armenian 0017 0001
: string
| mapping	armenian	hword	1	armenian_stem
< row
: string
| 6 armenian 0018 0001
: string
| mapping	armenian	url_path	1	simple
< row
: string
| 6 armenian 0019 0001
: string
| mapping	armenian	file	1	simple
< row
: string
| 6 armenian 0020 0001
: string
| mapping	armenian	float	1	simple
< row
: string
| 6 armenian 0021 0001
: string
| mapping	armenian	int	1	simple
< row
: string
| 6 armenian 0022 0001
: string
| mapping	armenian	uint	1	simple
< row
: string
| 6 basque 0001 0001
: string
| mapping	basque	asciiword	1	basque_stem
< row
: string
| 6 basque 0002 0001
: string
| mapping	basque	word	1	basque_stem
< row
: string
| 6 basque 0003 0001
: string
| mapping	basque	numword	1	simple
< row
: string
| 6 basque 0004 0001
: string
| mapping	basque	email	1	simple
< row
: string
| 6 basque 0005 0001
: string
| mapping	basque	url	1	simple
< row
: string
| 6 basque 0006 0001
: string
| mapping	basque	host	1	simple
< row
: string
| 6 basque 0007 0001
: string
| mapping	basque	sfloat	1	simple
< row
: string
| 6 basque 0008 0001
: string
| mapping	basque	version	1	simple
< row
: string
| 6 basque 0009 0001
: string
| mapping	basque	hword_numpart	1	simple
< row
: string
| 6 basque 0010 0001
: string
| mapping	basque	hword_part	1	basque_stem
< row
: string
| 6 basque 0011 0001
: string
| mapping	basque	hword_asciipart	1	basque_stem
< row
: string
| 6 basque 0015 0001
: string
| mapping	basque	numhword	1	simple
< row
: string
| 6 basque 0016 0001
: string
| mapping	basque	asciihword	1	basque_stem
< row
: string
| 6 basque 0017 0001
: string
| mapping	basque	hword	1	basque_stem
< row
: string
| 6 basque 0018 0001
: string
| mapping	basque	url_path	1	simple
< row
: string
| 6 basque 0019 0001
: string
| mapping	basque	file	1	simple
< row
: string
| 6 basque 0020 0001
: string
| mapping	basque	float	1	simple
< row
: string
| 6 basque 0021 0001
: string
| mapping	basque	int	1	simple
< row
: string
| 6 basque 0022 0001
: string
| mapping	basque	uint	1	simple
< row
: string
| 6 catalan 0001 0001
: string
| mapping	catalan	asciiword	1	catalan_stem
< row
: string
| 6 catalan 0002 0001
: string
| mapping	catalan	word	1	catalan_stem
< row
: string
| 6 catalan 0003 0001
: string
| mapping	catalan	numword	1	simple
< row
: string
| 6 catalan 0004 0001
: string
| mapping	catalan	email	1	simple
< row
: string
| 6 catalan 0005 0001
: string
| mapping	catalan	url	1	simple
< row
: string
| 6 catalan 0006 0001
: string
| mapping	catalan	host	1	simple
< row
: string
| 6 catalan 0007 0001
: string
| mapping	catalan	sfloat	1	simple
< row
: string
| 6 catalan 0008 0001
: string
| mapping	catalan	version	1	simple
< row
: string
| 6 catalan 0009 0001
: string
| mapping	catalan	hword_numpart	1	simple
< row
: string
| 6 catalan 0010 0001
: string
| mapping	catalan	hword_part	1	catalan_stem
< row
: string
| 6 catalan 0011 0001
: string
| mapping	catalan	hword_asciipart	1	catalan_stem
< row
: string
| 6 catalan 0015 0001
: string
| mapping	catalan	numhword	1	simple
< row
: string
| 6 catalan 0016 0001
: string
| mapping	catalan	asciihword	1	catalan_stem
< row
: string
| 6 catalan 0017 0001
: string
| mapping	catalan	hword	1	catalan_stem
< row
: string
| 6 catalan 0018 0001
: string
| mapping	catalan	url_path	1	simple
< row
: string
| 6 catalan 0019 0001
: string
| mapping	catalan	file	1	simple
< row
: string
| 6 catalan 0020 0001
: string
| mapping	catalan	float	1	simple
< row
: string
| 6 catalan 0021 0001
: string
| mapping	catalan	int	1	simple
< row
: string
| 6 catalan 0022 0001
: string
| mapping	catalan	uint	1	simple
< row
: string
| 6 danish 0001 0001
: string
| mapping	danish	asciiword	1	danish_stem
< row
: string
| 6 danish 0002 0001
: string
| mapping	danish	word	1	danish_stem
< row
: string
| 6 danish 0003 0001
: string
| mapping	danish	numword	1	simple
< row
: string
| 6 danish 0004 0001
: string
| mapping	danish	email	1	simple
< row
: string
| 6 danish 0005 0001
: string
| mapping	danish	url	1	simple
< row
: string
| 6 danish 0006 0001
: string
| mapping	danish	host	1	simple
< row
: string
| 6 danish 0007 0001
: string
| mapping	danish	sfloat	1	simple
< row
: string
| 6 danish 0008 0001
: string
| mapping	danish	version	1	simple
< row
: string
| 6 danish 0009 0001
: string
| mapping	danish	hword_numpart	1	simple
< row
: string
| 6 danish 0010 0001
: string
| mapping	danish	hword_part	1	danish_stem
< row
: string
| 6 danish 0011 0001
: string
| mapping	danish	hword_asciipart	1	danish_stem
< row
: string
| 6 danish 0015 0001
: string
| mapping	danish	numhword	1	simple
< row
: string
| 6 danish 0016 0001
: string
| mapping	danish	asciihword	1	danish_stem
< row
: string
| 6 danish 0017 0001
: string
| mapping	danish	hword	1	danish_stem
< row
: string
| 6 danish 0018 0001
: string
| mapping	danish	url_path	1	simple
< row
: string
| 6 danish 0019 0001
: string
| mapping	danish	file	1	simple
< row
: string
| 6 danish 0020 0001
: string
| mapping	danish	float	1	simple
< row
: string
| 6 danish 0021 0001
: string
| mapping	danish	int	1	simple
< row
: string
| 6 danish 0022 0001
: string
| mapping	danish	uint	1	simple
< row
: string
| 6 dutch 0001 0001
: string
| mapping	dutch	asciiword	1	dutch_stem
< row
: string
| 6 dutch 0002 0001
: string
| mapping	dutch	word	1	dutch_stem
< row
: string
| 6 dutch 0003 0001
: string
| mapping	dutch	numword	1	simple
< row
: string
| 6 dutch 0004 0001
: string
| mapping	dutch	email	1	simple
< row
: string
| 6 dutch 0005 0001
: string
| mapping	dutch	url	1	simple
< row
: string
| 6 dutch 0006 0001
: string
| mapping	dutch	host	1	simple
< row
: string
| 6 dutch 0007 0001
: string
| mapping	dutch	sfloat	1	simple
< row
: string
| 6 dutch 0008 0001
: string
| mapping	dutch	version	1	simple
< row
: string
| 6 dutch 0009 0001
: string
| mapping	dutch	hword_numpart	1	simple
< row
: string
| 6 dutch 0010 0001
: string
| mapping	dutch	hword_part	1	dutch_stem
< row
: string
| 6 dutch 0011 0001
: string
| mapping	dutch	hword_asciipart	1	dutch_stem
< row
: string
| 6 dutch 0015 0001
: string
| mapping	dutch	numhword	1	simple
< row
: string
| 6 dutch 0016 0001
: string
| mapping	dutch	asciihword	1	dutch_stem
< row
: string
| 6 dutch 0017 0001
: string
| mapping	dutch	hword	1	dutch_stem
< row
: string
| 6 dutch 0018 0001
: string
| mapping	dutch	url_path	1	simple
< row
: string
| 6 dutch 0019 0001
: string
| mapping	dutch	file	1	simple
< row
: string
| 6 dutch 0020 0001
: string
| mapping	dutch	float	1	simple
< row
: string
| 6 dutch 0021 0001
: string
| mapping	dutch	int	1	simple
< row
: string
| 6 dutch 0022 0001
: string
| mapping	dutch	uint	1	simple
< row
: string
| 6 english 0001 0001
: string
| mapping	english	asciiword	1	english_stem
< row
: string
| 6 english 0002 0001
: string
| mapping	english	word	1	english_stem
< row
: string
| 6 english 0003 0001
: string
| mapping	english	numword	1	simple
< row
: string
| 6 english 0004 0001
: string
| mapping	english	email	1	simple
< row
: string
| 6 english 0005 0001
: string
| mapping	english	url	1	simple
< row
: string
| 6 english 0006 0001
: string
| mapping	english	host	1	simple
< row
: string
| 6 english 0007 0001
: string
| mapping	english	sfloat	1	simple
< row
: string
| 6 english 0008 0001
: string
| mapping	english	version	1	simple
< row
: string
| 6 english 0009 0001
: string
| mapping	english	hword_numpart	1	simple
< row
: string
| 6 english 0010 0001
: string
| mapping	english	hword_part	1	english_stem
< row
: string
| 6 english 0011 0001
: string
| mapping	english	hword_asciipart	1	english_stem
< row
: string
| 6 english 0015 0001
: string
| mapping	english	numhword	1	simple
< row
: string
| 6 english 0016 0001
: string
| mapping	english	asciihword	1	english_stem
< row
: string
| 6 english 0017 0001
: string
| mapping	english	hword	1	english_stem
< row
: string
| 6 english 0018 0001
: string
| mapping	english	url_path	1	simple
< row
: string
| 6 english 0019 0001
: string
| mapping	english	file	1	simple
< row
: string
| 6 english 0020 0001
: string
| mapping	english	float	1	simple
< row
: string
| 6 english 0021 0001
: string
| mapping	english	int	1	simple
< row
: string
| 6 english 0022 0001
: string
| mapping	english	uint	1	simple
< row
: string
| 6 estonian 0001 0001
: string
| mapping	estonian	asciiword	1	estonian_stem
< row
: string
| 6 estonian 0002 0001
: string
| mapping	estonian	word	1	estonian_stem
< row
: string
| 6 estonian 0003 0001
: string
| mapping	estonian	numword	1	simple
< row
: string
| 6 estonian 0004 0001
: string
| mapping	estonian	email	1	simple
< row
: string
| 6 estonian 0005 0001
: string
| mapping	estonian	url	1	simple
< row
: string
| 6 estonian 0006 0001
: string
| mapping	estonian	host	1	simple
< row
: string
| 6 estonian 0007 0001
: string
| mapping	estonian	sfloat	1	simple
< row
: string
| 6 estonian 0008 0001
: string
| mapping	estonian	version	1	simple
< row
: string
| 6 estonian 0009 0001
: string
| mapping	estonian	hword_numpart	1	simple
< row
: string
| 6 estonian 0010 0001
: string
| mapping	estonian	hword_part	1	estonian_stem
< row
: string
| 6 estonian 0011 0001
: string
| mapping	estonian	hword_asciipart	1	estonian_stem
< row
: string
| 6 estonian 0015 0001
: string
| mapping	estonian	numhword	1	simple
< row
: string
| 6 estonian 0016 0001
: string
| mapping	estonian	asciihword	1	estonian_stem
< row
: string
| 6 estonian 0017 0001
: string
| mapping	estonian	hword	1	estonian_stem
< row
: string
| 6 estonian 0018 0001
: string
| mapping	estonian	url_path	1	simple
< row
: string
| 6 estonian 0019 0001
: string
| mapping	estonian	file	1	simple
< row
: string
| 6 estonian 0020 0001
: string
| mapping	estonian	float	1	simple
< row
: string
| 6 estonian 0021 0001
: string
| mapping	estonian	int	1	simple
< row
: string
| 6 estonian 0022 0001
: string
| mapping	estonian	uint	1	simple
< row
: string
| 6 finnish 0001 0001
: string
| mapping	finnish	asciiword	1	finnish_stem
< row
: string
| 6 finnish 0002 0001
: string
| mapping	finnish	word	1	finnish_stem
< row
: string
| 6 finnish 0003 0001
: string
| mapping	finnish	numword	1	simple
< row
: string
| 6 finnish 0004 0001
: string
| mapping	finnish	email	1	simple
< row
: string
| 6 finnish 0005 0001
: string
| mapping	finnish	url	1	simple
< row
: string
| 6 finnish 0006 0001
: string
| mapping	finnish	host	1	simple
< row
: string
| 6 finnish 0007 0001
: string
| mapping	finnish	sfloat	1	simple
< row
: string
| 6 finnish 0008 0001
: string
| mapping	finnish	version	1	simple
< row
: string
| 6 finnish 0009 0001
: string
| mapping	finnish	hword_numpart	1	simple
< row
: string
| 6 finnish 0010 0001
: string
| mapping	finnish	hword_part	1	finnish_stem
< row
: string
| 6 finnish 0011 0001
: string
| mapping	finnish	hword_asciipart	1	finnish_stem
< row
: string
| 6 finnish 0015 0001
: string
| mapping	finnish	numhword	1	simple
< row
: string
| 6 finnish 0016 0001
: string
| mapping	finnish	asciihword	1	finnish_stem
< row
: string
| 6 finnish 0017 0001
: string
| mapping	finnish	hword	1	finnish_stem
< row
: string
| 6 finnish 0018 0001
: string
| mapping	finnish	url_path	1	simple
< row
: string
| 6 finnish 0019 0001
: string
| mapping	finnish	file	1	simple
< row
: string
| 6 finnish 0020 0001
: string
| mapping	finnish	float	1	simple
< row
: string
| 6 finnish 0021 0001
: string
| mapping	finnish	int	1	simple
< row
: string
| 6 finnish 0022 0001
: string
| mapping	finnish	uint	1	simple
< row
: string
| 6 french 0001 0001
: string
| mapping	french	asciiword	1	french_stem
< row
: string
| 6 french 0002 0001
: string
| mapping	french	word	1	french_stem
< row
: string
| 6 french 0003 0001
: string
| mapping	french	numword	1	simple
< row
: string
| 6 french 0004 0001
: string
| mapping	french	email	1	simple
< row
: string
| 6 french 0005 0001
: string
| mapping	french	url	1	simple
< row
: string
| 6 french 0006 0001
: string
| mapping	french	host	1	simple
< row
: string
| 6 french 0007 0001
: string
| mapping	french	sfloat	1	simple
< row
: string
| 6 french 0008 0001
: string
| mapping	french	version	1	simple
< row
: string
| 6 french 0009 0001
: string
| mapping	french	hword_numpart	1	simple
< row
: string
| 6 french 0010 0001
: string
| mapping	french	hword_part	1	french_stem
< row
: string
| 6 french 0011 0001
: string
| mapping	french	hword_asciipart	1	french_stem
< row
: string
| 6 french 0015 0001
: string
| mapping	french	numhword	1	simple
< row
: string
| 6 french 0016 0001
: string
| mapping	french	asciihword	1	french_stem
< row
: string
| 6 french 0017 0001
: string
| mapping	french	hword	1	french_stem
< row
: string
| 6 french 0018 0001
: string
| mapping	french	url_path	1	simple
< row
: string
| 6 french 0019 0001
: string
| mapping	french	file	1	simple
< row
: string
| 6 french 0020 0001
: string
| mapping	french	float	1	simple
< row
: string
| 6 french 0021 0001
: string
| mapping	french	int	1	simple
< row
: string
| 6 french 0022 0001
: string
| mapping	french	uint	1	simple
< row
: string
| 6 german 0001 0001
: string
| mapping	german	asciiword	1	german_stem
< row
: string
| 6 german 0002 0001
: string
| mapping	german	word	1	german_stem
< row
: string
| 6 german 0003 0001
: string
| mapping	german	numword	1	simple
< row
: string
| 6 german 0004 0001
: string
| mapping	german	email	1	simple
< row
: string
| 6 german 0005 0001
: string
| mapping	german	url	1	simple
< row
: string
| 6 german 0006 0001
: string
| mapping	german	host	1	simple
< row
: string
| 6 german 0007 0001
: string
| mapping	german	sfloat	1	simple
< row
: string
| 6 german 0008 0001
: string
| mapping	german	version	1	simple
< row
: string
| 6 german 0009 0001
: string
| mapping	german	hword_numpart	1	simple
< row
: string
| 6 german 0010 0001
: string
| mapping	german	hword_part	1	german_stem
< row
: string
| 6 german 0011 0001
: string
| mapping	german	hword_asciipart	1	german_stem
< row
: string
| 6 german 0015 0001
: string
| mapping	german	numhword	1	simple
< row
: string
| 6 german 0016 0001
: string
| mapping	german	asciihword	1	german_stem
< row
: string
| 6 german 0017 0001
: string
| mapping	german	hword	1	german_stem
< row
: string
| 6 german 0018 0001
: string
| mapping	german	url_path	1	simple
< row
: string
| 6 german 0019 0001
: string
| mapping	german	file	1	simple
< row
: string
| 6 german 0020 0001
: string
| mapping	german	float	1	simple
< row
: string
| 6 german 0021 0001
: string
| mapping	german	int	1	simple
< row
: string
| 6 german 0022 0001
: string
| mapping	german	uint	1	simple
< row
: string
| 6 greek 0001 0001
: string
| mapping	greek	asciiword	1	greek_stem
< row
: string
| 6 greek 0002 0001
: string
| mapping	greek	word	1	greek_stem
< row
: string
| 6 greek 0003 0001
: string
| mapping	greek	numword	1	simple
< row
: string
| 6 greek 0004 0001
: string
| mapping	greek	email	1	simple
< row
: string
| 6 greek 0005 0001
: string
| mapping	greek	url	1	simple
< row
: string
| 6 greek 0006 0001
: string
| mapping	greek	host	1	simple
< row
: string
| 6 greek 0007 0001
: string
| mapping	greek	sfloat	1	simple
< row
: string
| 6 greek 0008 0001
: string
| mapping	greek	version	1	simple
< row
: string
| 6 greek 0009 0001
: string
| mapping	greek	hword_numpart	1	simple
< row
: string
| 6 greek 0010 0001
: string
| mapping	greek	hword_part	1	greek_stem
< row
: string
| 6 greek 0011 0001
: string
| mapping	greek	hword_asciipart	1	greek_stem
< row
: string
| 6 greek 0015 0001
: string
| mapping	greek	numhword	1	simple
< row
: string
| 6 greek 0016 0001
: string
| mapping	greek	asciihword	1	greek_stem
< row
: string
| 6 greek 0017 0001
: string
| mapping	greek	hword	1	greek_stem
< row
: string
| 6 greek 0018 0001
: string
| mapping	greek	url_path	1	simple
< row
: string
| 6 greek 0019 0001
: string
| mapping	greek	file	1	simple
< row
: string
| 6 greek 0020 0001
: string
| mapping	greek	float	1	simple
< row
: string
| 6 greek 0021 0001
: string
| mapping	greek	int	1	simple
< row
: string
| 6 greek 0022 0001
: string
| mapping	greek	uint	1	simple
< row
: string
| 6 hindi 0001 0001
: string
| mapping	hindi	asciiword	1	english_stem
< row
: string
| 6 hindi 0002 0001
: string
| mapping	hindi	word	1	hindi_stem
< row
: string
| 6 hindi 0003 0001
: string
| mapping	hindi	numword	1	simple
< row
: string
| 6 hindi 0004 0001
: string
| mapping	hindi	email	1	simple
< row
: string
| 6 hindi 0005 0001
: string
| mapping	hindi	url	1	simple
< row
: string
| 6 hindi 0006 0001
: string
| mapping	hindi	host	1	simple
< row
: string
| 6 hindi 0007 0001
: string
| mapping	hindi	sfloat	1	simple
< row
: string
| 6 hindi 0008 0001
: string
| mapping	hindi	version	1	simple
< row
: string
| 6 hindi 0009 0001
: string
| mapping	hindi	hword_numpart	1	simple
< row
: string
| 6 hindi 0010 0001
: string
| mapping	hindi	hword_part	1	hindi_stem
< row
: string
| 6 hindi 0011 0001
: string
| mapping	hindi	hword_asciipart	1	english_stem
< row
: string
| 6 hindi 0015 0001
: string
| mapping	hindi	numhword	1	simple
< row
: string
| 6 hindi 0016 0001
: string
| mapping	hindi	asciihword	1	english_stem
< row
: string
| 6 hindi 0017 0001
: string
| mapping	hindi	hword	1	hindi_stem
< row
: string
| 6 hindi 0018 0001
: string
| mapping	hindi	url_path	1	simple
< row
: string
| 6 hindi 0019 0001
: string
| mapping	hindi	file	1	simple
< row
: string
| 6 hindi 0020 0001
: string
| mapping	hindi	float	1	simple
< row
: string
| 6 hindi 0021 0001
: string
| mapping	hindi	int	1	simple
< row
: string
| 6 hindi 0022 0001
: string
| mapping	hindi	uint	1	simple
< row
: string
| 6 hungarian 0001 0001
: string
| mapping	hungarian	asciiword	1	hungarian_stem
< row
: string
| 6 hungarian 0002 0001
: string
| mapping	hungarian	word	1	hungarian_stem
< row
: string
| 6 hungarian 0003 0001
: string
| mapping	hungarian	numword	1	simple
< row
: string
| 6 hungarian 0004 0001
: string
| mapping	hungarian	email	1	simple
< row
: string
| 6 hungarian 0005 0001
: string
| mapping	hungarian	url	1	simple
< row
: string
| 6 hungarian 0006 0001
: string
| mapping	hungarian	host	1	simple
< row
: string
| 6 hungarian 0007 0001
: string
| mapping	hungarian	sfloat	1	simple
< row
: string
| 6 hungarian 0008 0001
: string
| mapping	hungarian	version	1	simple
< row
: string
| 6 hungarian 0009 0001
: string
| mapping	hungarian	hword_numpart	1	simple
< row
: string
| 6 hungarian 0010 0001
: string
| mapping	hungarian	hword_part	1	hungarian_stem
< row
: string
| 6 hungarian 0011 0001
: string
| mapping	hungarian	hword_asciipart	1	hungarian_stem
< row
: string
| 6 hungarian 0015 0001
: string
| mapping	hungarian	numhword	1	simple
< row
: string
| 6 hungarian 0016 0001
: string
| mapping	hungarian	asciihword	1	hungarian_stem
< row
: string
| 6 hungarian 0017 0001
: string
| mapping	hungarian	hword	1	hungarian_stem
< row
: string
| 6 hungarian 0018 0001
: string
| mapping	hungarian	url_path	1	simple
< row
: string
| 6 hungarian 0019 0001
: string
| mapping	hungarian	file	1	simple
< row
: string
| 6 hungarian 0020 0001
: string
| mapping	hungarian	float	1	simple
< row
: string
| 6 hungarian 0021 0001
: string
| mapping	hungarian	int	1	simple
< row
: string
| 6 hungarian 0022 0001
: string
| mapping	hungarian	uint	1	simple
< row
: string
| 6 indonesian 0001 0001
: string
| mapping	indonesian	asciiword	1	indonesian_stem
< row
: string
| 6 indonesian 0002 0001
: string
| mapping	indonesian	word	1	indonesian_stem
< row
: string
| 6 indonesian 0003 0001
: string
| mapping	indonesian	numword	1	simple
< row
: string
| 6 indonesian 0004 0001
: string
| mapping	indonesian	email	1	simple
< row
: string
| 6 indonesian 0005 0001
: string
| mapping	indonesian	url	1	simple
< row
: string
| 6 indonesian 0006 0001
: string
| mapping	indonesian	host	1	simple
< row
: string
| 6 indonesian 0007 0001
: string
| mapping	indonesian	sfloat	1	simple
< row
: string
| 6 indonesian 0008 0001
: string
| mapping	indonesian	version	1	simple
< row
: string
| 6 indonesian 0009 0001
: string
| mapping	indonesian	hword_numpart	1	simple
< row
: string
| 6 indonesian 0010 0001
: string
| mapping	indonesian	hword_part	1	indonesian_stem
< row
: string
| 6 indonesian 0011 0001
: string
| mapping	indonesian	hword_asciipart	1	indonesian_stem
< row
: string
| 6 indonesian 0015 0001
: string
| mapping	indonesian	numhword	1	simple
< row
: string
| 6 indonesian 0016 0001
: string
| mapping	indonesian	asciihword	1	indonesian_stem
< row
: string
| 6 indonesian 0017 0001
: string
| mapping	indonesian	hword	1	indonesian_stem
< row
: string
| 6 indonesian 0018 0001
: string
| mapping	indonesian	url_path	1	simple
< row
: string
| 6 indonesian 0019 0001
: string
| mapping	indonesian	file	1	simple
< row
: string
| 6 indonesian 0020 0001
: string
| mapping	indonesian	float	1	simple
< row
: string
| 6 indonesian 0021 0001
: string
| mapping	indonesian	int	1	simple
< row
: string
| 6 indonesian 0022 0001
: string
| mapping	indonesian	uint	1	simple
< row
: string
| 6 irish 0001 0001
: string
| mapping	irish	asciiword	1	irish_stem
< row
: string
| 6 irish 0002 0001
: string
| mapping	irish	word	1	irish_stem
< row
: string
| 6 irish 0003 0001
: string
| mapping	irish	numword	1	simple
< row
: string
| 6 irish 0004 0001
: string
| mapping	irish	email	1	simple
< row
: string
| 6 irish 0005 0001
: string
| mapping	irish	url	1	simple
< row
: string
| 6 irish 0006 0001
: string
| mapping	irish	host	1	simple
< row
: string
| 6 irish 0007 0001
: string
| mapping	irish	sfloat	1	simple
< row
: string
| 6 irish 0008 0001
: string
| mapping	irish	version	1	simple
< row
: string
| 6 irish 0009 0001
: string
| mapping	irish	hword_numpart	1	simple
< row
: string
| 6 irish 0010 0001
: string
| mapping	irish	hword_part	1	irish_stem
< row
: string
| 6 irish 0011 0001
: string
| mapping	irish	hword_asciipart	1	irish_stem
< row
: string
| 6 irish 0015 0001
: string
| mapping	irish	numhword	1	simple
< row
: string
| 6 irish 0016 0001
: string
| mapping	irish	asciihword	1	irish_stem
< row
: string
| 6 irish 0017 0001
: string
| mapping	irish	hword	1	irish_stem
< row
: string
| 6 irish 0018 0001
: string
| mapping	irish	url_path	1	simple
< row
: string
| 6 irish 0019 0001
: string
| mapping	irish	file	1	simple
< row
: string
| 6 irish 0020 0001
: string
| mapping	irish	float	1	simple
< row
: string
| 6 irish 0021 0001
: string
| mapping	irish	int	1	simple
< row
: string
| 6 irish 0022 0001
: string
| mapping	irish	uint	1	simple
< row
: string
| 6 italian 0001 0001
: string
| mapping	italian	asciiword	1	italian_stem
< row
: string
| 6 italian 0002 0001
: string
| mapping	italian	word	1	italian_stem
< row
: string
| 6 italian 0003 0001
: string
| mapping	italian	numword	1	simple
< row
: string
| 6 italian 0004 0001
: string
| mapping	italian	email	1	simple
< row
: string
| 6 italian 0005 0001
: string
| mapping	italian	url	1	simple
< row
: string
| 6 italian 0006 0001
: string
| mapping	italian	host	1	simple
< row
: string
| 6 italian 0007 0001
: string
| mapping	italian	sfloat	1	simple
< row
: string
| 6 italian 0008 0001
: string
| mapping	italian	version	1	simple
< row
: string
| 6 italian 0009 0001
: string
| mapping	italian	hword_numpart	1	simple
< row
: string
| 6 italian 0010 0001
: string
| mapping	italian	hword_part	1	italian_stem
< row
: string
| 6 italian 0011 0001
: string
| mapping	italian	hword_asciipart	1	italian_stem
< row
: string
| 6 italian 0015 0001
: string
| mapping	italian	numhword	1	simple
< row
: string
| 6 italian 0016 0001
: string
| mapping	italian	asciihword	1	italian_stem
< row
: string
| 6 italian 0017 0001
: string
| mapping	italian	hword	1	italian_stem
< row
: string
| 6 italian 0018 0001
: string
| mapping	italian	url_path	1	simple
< row
: string
| 6 italian 0019 0001
: string
| mapping	italian	file	1	simple
< row
: string
| 6 italian 0020 0001
: string
| mapping	italian	float	1	simple
< row
: string
| 6 italian 0021 0001
: string
| mapping	italian	int	1	simple
< row
: string
| 6 italian 0022 0001
: string
| mapping	italian	uint	1	simple
< row
: string
| 6 lithuanian 0001 0001
: string
| mapping	lithuanian	asciiword	1	lithuanian_stem
< row
: string
| 6 lithuanian 0002 0001
: string
| mapping	lithuanian	word	1	lithuanian_stem
< row
: string
| 6 lithuanian 0003 0001
: string
| mapping	lithuanian	numword	1	simple
< row
: string
| 6 lithuanian 0004 0001
: string
| mapping	lithuanian	email	1	simple
< row
: string
| 6 lithuanian 0005 0001
: string
| mapping	lithuanian	url	1	simple
< row
: string
| 6 lithuanian 0006 0001
: string
| mapping	lithuanian	host	1	simple
< row
: string
| 6 lithuanian 0007 0001
: string
| mapping	lithuanian	sfloat	1	simple
< row
: string
| 6 lithuanian 0008 0001
: string
| mapping	lithuanian	version	1	simple
< row
: string
| 6 lithuanian 0009 0001
: string
| mapping	lithuanian	hword_numpart	1	simple
< row
: string
| 6 lithuanian 0010 0001
: string
| mapping	lithuanian	hword_part	1	lithuanian_stem
< row
: string
| 6 lithuanian 0011 0001
: string
| mapping	lithuanian	hword_asciipart	1	lithuanian_stem
< row
: string
| 6 lithuanian 0015 0001
: string
| mapping	lithuanian	numhword	1	simple
< row
: string
| 6 lithuanian 0016 0001
: string
| mapping	lithuanian	asciihword	1	lithuanian_stem
< row
: string
| 6 lithuanian 0017 0001
: string
| mapping	lithuanian	hword	1	lithuanian_stem
< row
: string
| 6 lithuanian 0018 0001
: string
| mapping	lithuanian	url_path	1	simple
< row
: string
| 6 lithuanian 0019 0001
: string
| mapping	lithuanian	file	1	simple
< row
: string
| 6 lithuanian 0020 0001
: string
| mapping	lithuanian	float	1	simple
< row
: string
| 6 lithuanian 0021 0001
: string
| mapping	lithuanian	int	1	simple
< row
: string
| 6 lithuanian 0022 0001
: string
| mapping	lithuanian	uint	1	simple
< row
: string
| 6 nepali 0001 0001
: string
| mapping	nepali	asciiword	1	nepali_stem
< row
: string
| 6 nepali 0002 0001
: string
| mapping	nepali	word	1	nepali_stem
< row
: string
| 6 nepali 0003 0001
: string
| mapping	nepali	numword	1	simple
< row
: string
| 6 nepali 0004 0001
: string
| mapping	nepali	email	1	simple
< row
: string
| 6 nepali 0005 0001
: string
| mapping	nepali	url	1	simple
< row
: string
| 6 nepali 0006 0001
: string
| mapping	nepali	host	1	simple
< row
: string
| 6 nepali 0007 0001
: string
| mapping	nepali	sfloat	1	simple
< row
: string
| 6 nepali 0008 0001
: string
| mapping	nepali	version	1	simple
< row
: string
| 6 nepali 0009 0001
: string
| mapping	nepali	hword_numpart	1	simple
< row
: string
| 6 nepali 0010 0001
: string
| mapping	nepali	hword_part	1	nepali_stem
< row
: string
| 6 nepali 0011 0001
: string
| mapping	nepali	hword_asciipart	1	nepali_stem
< row
: string
| 6 nepali 0015 0001
: string
| mapping	nepali	numhword	1	simple
< row
: string
| 6 nepali 0016 0001
: string
| mapping	nepali	asciihword	1	nepali_stem
< row
: string
| 6 nepali 0017 0001
: string
| mapping	nepali	hword	1	nepali_stem
< row
: string
| 6 nepali 0018 0001
: string
| mapping	nepali	url_path	1	simple
< row
: string
| 6 nepali 0019 0001
: string
| mapping	nepali	file	1	simple
< row
: string
| 6 nepali 0020 0001
: string
| mapping	nepali	float	1	simple
< row
: string
| 6 nepali 0021 0001
: string
| mapping	nepali	int	1	simple
< row
: string
| 6 nepali 0022 0001
: string
| mapping	nepali	uint	1	simple
< row
: string
| 6 norwegian 0001 0001
: string
| mapping	norwegian	asciiword	1	norwegian_stem
< row
: string
| 6 norwegian 0002 0001
: string
| mapping	norwegian	word	1	norwegian_stem
< row
: string
| 6 norwegian 0003 0001
: string
| mapping	norwegian	numword	1	simple
< row
: string
| 6 norwegian 0004 0001
: string
| mapping	norwegian	email	1	simple
< row
: string
| 6 norwegian 0005 0001
: string
| mapping	norwegian	url	1	simple
< row
: string
| 6 norwegian 0006 0001
: string
| mapping	norwegian	host	1	simple
< row
: string
| 6 norwegian 0007 0001
: string
| mapping	norwegian	sfloat	1	simple
< row
: string
| 6 norwegian 0008 0001
: string
| mapping	norwegian	version	1	simple
< row
: string
| 6 norwegian 0009 0001
: string
| mapping	norwegian	hword_numpart	1	simple
< row
: string
| 6 norwegian 0010 0001
: string
| mapping	norwegian	hword_part	1	norwegian_stem
< row
: string
| 6 norwegian 0011 0001
: string
| mapping	norwegian	hword_asciipart	1	norwegian_stem
< row
: string
| 6 norwegian 0015 0001
: string
| mapping	norwegian	numhword	1	simple
< row
: string
| 6 norwegian 0016 0001
: string
| mapping	norwegian	asciihword	1	norwegian_stem
< row
: string
| 6 norwegian 0017 0001
: string
| mapping	norwegian	hword	1	norwegian_stem
< row
: string
| 6 norwegian 0018 0001
: string
| mapping	norwegian	url_path	1	simple
< row
: string
| 6 norwegian 0019 0001
: string
| mapping	norwegian	file	1	simple
< row
: string
| 6 norwegian 0020 0001
: string
| mapping	norwegian	float	1	simple
< row
: string
| 6 norwegian 0021 0001
: string
| mapping	norwegian	int	1	simple
< row
: string
| 6 norwegian 0022 0001
: string
| mapping	norwegian	uint	1	simple
< row
: string
| 6 portuguese 0001 0001
: string
| mapping	portuguese	asciiword	1	portuguese_stem
< row
: string
| 6 portuguese 0002 0001
: string
| mapping	portuguese	word	1	portuguese_stem
< row
: string
| 6 portuguese 0003 0001
: string
| mapping	portuguese	numword	1	simple
< row
: string
| 6 portuguese 0004 0001
: string
| mapping	portuguese	email	1	simple
< row
: string
| 6 portuguese 0005 0001
: string
| mapping	portuguese	url	1	simple
< row
: string
| 6 portuguese 0006 0001
: string
| mapping	portuguese	host	1	simple
< row
: string
| 6 portuguese 0007 0001
: string
| mapping	portuguese	sfloat	1	simple
< row
: string
| 6 portuguese 0008 0001
: string
| mapping	portuguese	version	1	simple
< row
: string
| 6 portuguese 0009 0001
: string
| mapping	portuguese	hword_numpart	1	simple
< row
: string
| 6 portuguese 0010 0001
: string
| mapping	portuguese	hword_part	1	portuguese_stem
< row
: string
| 6 portuguese 0011 0001
: string
| mapping	portuguese	hword_asciipart	1	portuguese_stem
< row
: string
| 6 portuguese 0015 0001
: string
| mapping	portuguese	numhword	1	simple
< row
: string
| 6 portuguese 0016 0001
: string
| mapping	portuguese	asciihword	1	portuguese_stem
< row
: string
| 6 portuguese 0017 0001
: string
| mapping	portuguese	hword	1	portuguese_stem
< row
: string
| 6 portuguese 0018 0001
: string
| mapping	portuguese	url_path	1	simple
< row
: string
| 6 portuguese 0019 0001
: string
| mapping	portuguese	file	1	simple
< row
: string
| 6 portuguese 0020 0001
: string
| mapping	portuguese	float	1	simple
< row
: string
| 6 portuguese 0021 0001
: string
| mapping	portuguese	int	1	simple
< row
: string
| 6 portuguese 0022 0001
: string
| mapping	portuguese	uint	1	simple
< row
: string
| 6 romanian 0001 0001
: string
| mapping	romanian	asciiword	1	romanian_stem
< row
: string
| 6 romanian 0002 0001
: string
| mapping	romanian	word	1	romanian_stem
< row
: string
| 6 romanian 0003 0001
: string
| mapping	romanian	numword	1	simple
< row
: string
| 6 romanian 0004 0001
: string
| mapping	romanian	email	1	simple
< row
: string
| 6 romanian 0005 0001
: string
| mapping	romanian	url	1	simple
< row
: string
| 6 romanian 0006 0001
: string
| mapping	romanian	host	1	simple
< row
: string
| 6 romanian 0007 0001
: string
| mapping	romanian	sfloat	1	simple
< row
: string
| 6 romanian 0008 0001
: string
| mapping	romanian	version	1	simple
< row
: string
| 6 romanian 0009 0001
: string
| mapping	romanian	hword_numpart	1	simple
< row
: string
| 6 romanian 0010 0001
: string
| mapping	romanian	hword_part	1	romanian_stem
< row
: string
| 6 romanian 0011 0001
: string
| mapping	romanian	hword_asciipart	1	romanian_stem
< row
: string
| 6 romanian 0015 0001
: string
| mapping	romanian	numhword	1	simple
< row
: string
| 6 romanian 0016 0001
: string
| mapping	romanian	asciihword	1	romanian_stem
< row
: string
| 6 romanian 0017 0001
: string
| mapping	romanian	hword	1	romanian_stem
< row
: string
| 6 romanian 0018 0001
: string
| mapping	romanian	url_path	1	simple
< row
: string
| 6 romanian 0019 0001
: string
| mapping	romanian	file	1	simple
< row
: string
| 6 romanian 0020 0001
: string
| mapping	romanian	float	1	simple
< row
: string
| 6 romanian 0021 0001
: string
| mapping	romanian	int	1	simple
< row
: string
| 6 romanian 0022 0001
: string
| mapping	romanian	uint	1	simple
< row
: string
| 6 russian 0001 0001
: string
| mapping	russian	asciiword	1	english_stem
< row
: string
| 6 russian 0002 0001
: string
| mapping	russian	word	1	russian_stem
< row
: string
| 6 russian 0003 0001
: string
| mapping	russian	numword	1	simple
< row
: string
| 6 russian 0004 0001
: string
| mapping	russian	email	1	simple
< row
: string
| 6 russian 0005 0001
: string
| mapping	russian	url	1	simple
< row
: string
| 6 russian 0006 0001
: string
| mapping	russian	host	1	simple
< row
: string
| 6 russian 0007 0001
: string
| mapping	russian	sfloat	1	simple
< row
: string
| 6 russian 0008 0001
: string
| mapping	russian	version	1	simple
< row
: string
| 6 russian 0009 0001
: string
| mapping	russian	hword_numpart	1	simple
< row
: string
| 6 russian 0010 0001
: string
| mapping	russian	hword_part	1	russian_stem
< row
: string
| 6 russian 0011 0001
: string
| mapping	russian	hword_asciipart	1	english_stem
< row
: string
| 6 russian 0015 0001
: string
| mapping	russian	numhword	1	simple
< row
: string
| 6 russian 0016 0001
: string
| mapping	russian	asciihword	1	english_stem
< row
: string
| 6 russian 0017 0001
: string
| mapping	russian	hword	1	russian_stem
< row
: string
| 6 russian 0018 0001
: string
| mapping	russian	url_path	1	simple
< row
: string
| 6 russian 0019 0001
: string
| mapping	russian	file	1	simple
< row
: string
| 6 russian 0020 0001
: string
| mapping	russian	float	1	simple
< row
: string
| 6 russian 0021 0001
: string
| mapping	russian	int	1	simple
< row
: string
| 6 russian 0022 0001
: string
| mapping	russian	uint	1	simple
< row
: string
| 6 serbian 0001 0001
: string
| mapping	serbian	asciiword	1	serbian_stem
< row
: string
| 6 serbian 0002 0001
: string
| mapping	serbian	word	1	serbian_stem
< row
: string
| 6 serbian 0003 0001
: string
| mapping	serbian	numword	1	simple
< row
: string
| 6 serbian 0004 0001
: string
| mapping	serbian	email	1	simple
< row
: string
| 6 serbian 0005 0001
: string
| mapping	serbian	url	1	simple
< row
: string
| 6 serbian 0006 0001
: string
| mapping	serbian	host	1	simple
< row
: string
| 6 serbian 0007 0001
: string
| mapping	serbian	sfloat	1	simple
< row
: string
| 6 serbian 0008 0001
: string
| mapping	serbian	version	1	simple
< row
: string
| 6 serbian 0009 0001
: string
| mapping	serbian	hword_numpart	1	simple
< row
: string
| 6 serbian 0010 0001
: string
| mapping	serbian	hword_part	1	serbian_stem
< row
: string
| 6 serbian 0011 0001
: string
| mapping	serbian	hword_asciipart	1	serbian_stem
< row
: string
| 6 serbian 0015 0001
: string
| mapping	serbian	numhword	1	simple
< row
: string
| 6 serbian 0016 0001
: string
| mapping	serbian	asciihword	1	serbian_stem
< row
: string
| 6 serbian 0017 0001
: string
| mapping	serbian	hword	1	serbian_stem
< row
: string
| 6 serbian 0018 0001
: string
| mapping	serbian	url_path	1	simple
< row
: string
| 6 serbian 0019 0001
: string
| mapping	serbian	file	1	simple
< row
: string
| 6 serbian 0020 0001
: string
| mapping	serbian	float	1	simple
< row
: string
| 6 serbian 0021 0001
: string
| mapping	serbian	int	1	simple
< row
: string
| 6 serbian 0022 0001
: string
| mapping	serbian	uint	1	simple
< row
: string
| 6 simple 0001 0001
: string
| mapping	simple	asciiword	1	simple
< row
: string
| 6 simple 0002 0001
: string
| mapping	simple	word	1	simple
< row
: string
| 6 simple 0003 0001
: string
| mapping	simple	numword	1	simple
< row
: string
| 6 simple 0004 0001
: string
| mapping	simple	email	1	simple
< row
: string
| 6 simple 0005 0001
: string
| mapping	simple	url	1	simple
< row
: string
| 6 simple 0006 0001
: string
| mapping	simple	host	1	simple
< row
: string
| 6 simple 0007 0001
: string
| mapping	simple	sfloat	1	simple
< row
: string
| 6 simple 0008 0001
: string
| mapping	simple	version	1	simple
< row
: string
| 6 simple 0009 0001
: string
| mapping	simple	hword_numpart	1	simple
< row
: string
| 6 simple 0010 0001
: string
| mapping	simple	hword_part	1	simple
< row
: string
| 6 simple 0011 0001
: string
| mapping	simple	hword_asciipart	1	simple
< row
: string
| 6 simple 0015 0001
: string
| mapping	simple	numhword	1	simple
< row
: string
| 6 simple 0016 0001
: string
| mapping	simple	asciihword	1	simple
< row
: string
| 6 simple 0017 0001
: string
| mapping	simple	hword	1	simple
< row
: string
| 6 simple 0018 0001
: string
| mapping	simple	url_path	1	simple
< row
: string
| 6 simple 0019 0001
: string
| mapping	simple	file	1	simple
< row
: string
| 6 simple 0020 0001
: string
| mapping	simple	float	1	simple
< row
: string
| 6 simple 0021 0001
: string
| mapping	simple	int	1	simple
< row
: string
| 6 simple 0022 0001
: string
| mapping	simple	uint	1	simple
< row
: string
| 6 spanish 0001 0001
: string
| mapping	spanish	asciiword	1	spanish_stem
< row
: string
| 6 spanish 0002 0001
: string
| mapping	spanish	word	1	spanish_stem
< row
: string
| 6 spanish 0003 0001
: string
| mapping	spanish	numword	1	simple
< row
: string
| 6 spanish 0004 0001
: string
| mapping	spanish	email	1	simple
< row
: string
| 6 spanish 0005 0001
: string
| mapping	spanish	url	1	simple
< row
: string
| 6 spanish 0006 0001
: string
| mapping	spanish	host	1	simple
< row
: string
| 6 spanish 0007 0001
: string
| mapping	spanish	sfloat	1	simple
< row
: string
| 6 spanish 0008 0001
: string
| mapping	spanish	version	1	simple
< row
: string
| 6 spanish 0009 0001
: string
| mapping	spanish	hword_numpart	1	simple
< row
: string
| 6 spanish 0010 0001
: string
| mapping	spanish	hword_part	1	spanish_stem
< row
: string
| 6 spanish 0011 0001
: string
| mapping	spanish	hword_asciipart	1	spanish_stem
< row
: string
| 6 spanish 0015 0001
: string
| mapping	spanish	numhword	1	simple
< row
: string
| 6 spanish 0016 0001
: string
| mapping	spanish	asciihword	1	spanish_stem
< row
: string
| 6 spanish 0017 0001
: string
| mapping	spanish	hword	1	spanish_stem
< row
: string
| 6 spanish 0018 0001
: string
| mapping	spanish	url_path	1	simple
< row
: string
| 6 spanish 0019 0001
: string
| mapping	spanish	file	1	simple
< row
: string
| 6 spanish 0020 0001
: string
| mapping	spanish	float	1	simple
< row
: string
| 6 spanish 0021 0001
: string
| mapping	spanish	int	1	simple
< row
: string
| 6 spanish 0022 0001
: string
| mapping	spanish	uint	1	simple
< row
: string
| 6 swedish 0001 0001
: string
| mapping	swedish	asciiword	1	swedish_stem
< row
: string
| 6 swedish 0002 0001
: string
| mapping	swedish	word	1	swedish_stem
< row
: string
| 6 swedish 0003 0001
: string
| mapping	swedish	numword	1	simple
< row
: string
| 6 swedish 0004 0001
: string
| mapping	swedish	email	1	simple
< row
: string
| 6 swedish 0005 0001
: string
| mapping	swedish	url	1	simple
< row
: string
| 6 swedish 0006 0001
: string
| mapping	swedish	host	1	simple
< row
: string
| 6 swedish 0007 0001
: string
| mapping	swedish	sfloat	1	simple
< row
: string
| 6 swedish 0008 0001
: string
| mapping	swedish	version	1	simple
< row
: string
| 6 swedish 0009 0001
: string
| mapping	swedish	hword_numpart	1	simple
< row
: string
| 6 swedish 0010 0001
: string
| mapping	swedish	hword_part	1	swedish_stem
< row
: string
| 6 swedish 0011 0001
: string
| mapping	swedish	hword_asciipart	1	swedish_stem
< row
: string
| 6 swedish 0015 0001
: string
| mapping	swedish	numhword	1	simple
< row
: string
| 6 swedish 0016 0001
: string
| mapping	swedish	asciihword	1	swedish_stem
< row
: string
| 6 swedish 0017 0001
: string
| mapping	swedish	hword	1	swedish_stem
< row
: string
| 6 swedish 0018 0001
: string
| mapping	swedish	url_path	1	simple
< row
: string
| 6 swedish 0019 0001
: string
| mapping	swedish	file	1	simple
< row
: string
| 6 swedish 0020 0001
: string
| mapping	swedish	float	1	simple
< row
: string
| 6 swedish 0021 0001
: string
| mapping	swedish	int	1	simple
< row
: string
| 6 swedish 0022 0001
: string
| mapping	swedish	uint	1	simple
< row
: string
| 6 tamil 0001 0001
: string
| mapping	tamil	asciiword	1	tamil_stem
< row
: string
| 6 tamil 0002 0001
: string
| mapping	tamil	word	1	tamil_stem
< row
: string
| 6 tamil 0003 0001
: string
| mapping	tamil	numword	1	simple
< row
: string
| 6 tamil 0004 0001
: string
| mapping	tamil	email	1	simple
< row
: string
| 6 tamil 0005 0001
: string
| mapping	tamil	url	1	simple
< row
: string
| 6 tamil 0006 0001
: string
| mapping	tamil	host	1	simple
< row
: string
| 6 tamil 0007 0001
: string
| mapping	tamil	sfloat	1	simple
< row
: string
| 6 tamil 0008 0001
: string
| mapping	tamil	version	1	simple
< row
: string
| 6 tamil 0009 0001
: string
| mapping	tamil	hword_numpart	1	simple
< row
: string
| 6 tamil 0010 0001
: string
| mapping	tamil	hword_part	1	tamil_stem
< row
: string
| 6 tamil 0011 0001
: string
| mapping	tamil	hword_asciipart	1	tamil_stem
< row
: string
| 6 tamil 0015 0001
: string
| mapping	tamil	numhword	1	simple
< row
: string
| 6 tamil 0016 0001
: string
| mapping	tamil	asciihword	1	tamil_stem
< row
: string
| 6 tamil 0017 0001
: string
| mapping	tamil	hword	1	tamil_stem
< row
: string
| 6 tamil 0018 0001
: string
| mapping	tamil	url_path	1	simple
< row
: string
| 6 tamil 0019 0001
: string
| mapping	tamil	file	1	simple
< row
: string
| 6 tamil 0020 0001
: string
| mapping	tamil	float	1	simple
< row
: string
| 6 tamil 0021 0001
: string
| mapping	tamil	int	1	simple
< row
: string
| 6 tamil 0022 0001
: string
| mapping	tamil	uint	1	simple
< row
: string
| 6 turkish 0001 0001
: string
| mapping	turkish	asciiword	1	turkish_stem
< row
: string
| 6 turkish 0002 0001
: string
| mapping	turkish	word	1	turkish_stem
< row
: string
| 6 turkish 0003 0001
: string
| mapping	turkish	numword	1	simple
< row
: string
| 6 turkish 0004 0001
: string
| mapping	turkish	email	1	simple
< row
: string
| 6 turkish 0005 0001
: string
| mapping	turkish	url	1	simple
< row
: string
| 6 turkish 0006 0001
: string
| mapping	turkish	host	1	simple
< row
: string
| 6 turkish 0007 0001
: string
| mapping	turkish	sfloat	1	simple
< row
: string
| 6 turkish 0008 0001
: string
| mapping	turkish	version	1	simple
< row
: string
| 6 turkish 0009 0001
: string
| mapping	turkish	hword_numpart	1	simple
< row
: string
| 6 turkish 0010 0001
: string
| mapping	turkish	hword_part	1	turkish_stem
< row
: string
| 6 turkish 0011 0001
: string
| mapping	turkish	hword_asciipart	1	turkish_stem
< row
: string
| 6 turkish 0015 0001
: string
| mapping	turkish	numhword	1	simple
< row
: string
| 6 turkish 0016 0001
: string
| mapping	turkish	asciihword	1	turkish_stem
< row
: string
| 6 turkish 0017 0001
: string
| mapping	turkish	hword	1	turkish_stem
< row
: string
| 6 turkish 0018 0001
: string
| mapping	turkish	url_path	1	simple
< row
: string
| 6 turkish 0019 0001
: string
| mapping	turkish	file	1	simple
< row
: string
| 6 turkish 0020 0001
: string
| mapping	turkish	float	1	simple
< row
: string
| 6 turkish 0021 0001
: string
| mapping	turkish	int	1	simple
< row
: string
| 6 turkish 0022 0001
: string
| mapping	turkish	uint	1	simple
< row
: string
| 6 yiddish 0001 0001
: string
| mapping	yiddish	asciiword	1	yiddish_stem
< row
: string
| 6 yiddish 0002 0001
: string
| mapping	yiddish	word	1	yiddish_stem
< row
: string
| 6 yiddish 0003 0001
: string
| mapping	yiddish	numword	1	simple
< row
: string
| 6 yiddish 0004 0001
: string
| mapping	yiddish	email	1	simple
< row
: string
| 6 yiddish 0005 0001
: string
| mapping	yiddish	url	1	simple
< row
: string
| 6 yiddish 0006 0001
: string
| mapping	yiddish	host	1	simple
< row
: string
| 6 yiddish 0007 0001
: string
| mapping	yiddish	sfloat	1	simple
< row
: string
| 6 yiddish 0008 0001
: string
| mapping	yiddish	version	1	simple
< row
: string
| 6 yiddish 0009 0001
: string
| mapping	yiddish	hword_numpart	1	simple
< row
: string
| 6 yiddish 0010 0001
: string
| mapping	yiddish	hword_part	1	yiddish_stem
< row
: string
| 6 yiddish 0011 0001
: string
| mapping	yiddish	hword_asciipart	1	yiddish_stem
< row
: string
| 6 yiddish 0015 0001
: string
| mapping	yiddish	numhword	1	simple
< row
: string
| 6 yiddish 0016 0001
: string
| mapping	yiddish	asciihword	1	yiddish_stem
< row
: string
| 6 yiddish 0017 0001
: string
| mapping	yiddish	hword	1	yiddish_stem
< row
: string
| 6 yiddish 0018 0001
: string
| mapping	yiddish	url_path	1	simple
< row
: string
| 6 yiddish 0019 0001
: string
| mapping	yiddish	file	1	simple
< row
: string
| 6 yiddish 0020 0001
: string
| mapping	yiddish	float	1	simple
< row
: string
| 6 yiddish 0021 0001
: string
| mapping	yiddish	int	1	simple
< row
: string
| 6 yiddish 0022 0001
: string
| mapping	yiddish	uint	1	simple
