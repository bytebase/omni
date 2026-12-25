package catalog

import (
	"context"
	"strings"
	"testing"

	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/pg/internal/testcontainer"
)

// tsearchLong is a name of NAMEDATALEN-1 bytes, which a longer name is
// truncated to.
var tsearchLong = strings.Repeat("t", 63)

// tsearchFixture is what each text search case runs on: in schema tss, a
// parser p whose start function is tss.st, a parser p_lx whose lextype
// function is tss.lx, both PostgreSQL's code under other names; a template
// t whose init and lexize functions are tss.ini and tss.lz, simple's
// under other names, and t_noinit with no init method; dictionaries d
// (simple's, with a stop-word list), d2 (of t) and d_noinit (of
// t_noinit); configurations c of parser p, which maps word and asciiword
// to d then simple, c2 a copy of english, and c_lx of parser p_lx; an
// empty schema tss2; and role tsr_r.
var tsearchFixture = []string{
	`CREATE ROLE tsr_r`,
	`CREATE SCHEMA tss`,
	`CREATE SCHEMA tss2`,
	`CREATE FUNCTION tss.st(internal, integer) RETURNS internal LANGUAGE internal STRICT AS 'prsd_start'`,
	`CREATE FUNCTION tss.lx(internal) RETURNS internal LANGUAGE internal STRICT AS 'prsd_lextype'`,
	`CREATE FUNCTION tss.ini(internal) RETURNS internal LANGUAGE internal STRICT AS 'dsimple_init'`,
	`CREATE FUNCTION tss.lz(internal, internal, internal, internal) RETURNS internal LANGUAGE internal STRICT AS 'dsimple_lexize'`,
	`CREATE TEXT SEARCH PARSER tss.p (START = tss.st, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)`,
	`CREATE TEXT SEARCH PARSER tss.p_lx (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = tss.lx)`,
	`CREATE TEXT SEARCH TEMPLATE tss.t (INIT = tss.ini, LEXIZE = tss.lz)`,
	`CREATE TEXT SEARCH TEMPLATE tss.t_noinit (LEXIZE = dsimple_lexize)`,
	`CREATE TEXT SEARCH DICTIONARY tss.d (TEMPLATE = simple, StopWords = english)`,
	`CREATE TEXT SEARCH DICTIONARY tss.d2 (TEMPLATE = tss.t)`,
	`CREATE TEXT SEARCH DICTIONARY tss.d_noinit (TEMPLATE = tss.t_noinit)`,
	`CREATE TEXT SEARCH CONFIGURATION tss.c (PARSER = tss.p)`,
	`ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR word, asciiword WITH tss.d, simple`,
	`CREATE TEXT SEARCH CONFIGURATION tss.c2 (COPY = english)`,
	`CREATE TEXT SEARCH CONFIGURATION tss.c_lx (PARSER = tss.p_lx)`,
}

// tsearchParser is the support functions of a parser, after its name.
const tsearchParser = ` (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)`

// tsearchCase is a statement TestTextSearch runs after setup on
// tsearchFixture. gap, where set, is what the catalog answers instead of
// PostgreSQL, and why, on the releases from gapFrom to gapUntil (0 for no
// bound).
type tsearchCase struct {
	name              string
	setup             []string
	sql               string
	gap               string
	gapFrom, gapUntil Version
}

// tsearchCases are TestTextSearch's cases.
var tsearchCases = []tsearchCase{
	// CREATE TEXT SEARCH PARSER and TEMPLATE.
	{name: "parser.create", sql: `CREATE TEXT SEARCH PARSER tss.pn` + tsearchParser},
	{name: "parser.exists", sql: `CREATE TEXT SEARCH PARSER tss.p` + tsearchParser},
	{name: "parser.builtin", sql: `CREATE TEXT SEARCH PARSER pg_catalog."default"` + tsearchParser},
	{name: "parser.builtin_name", sql: `CREATE TEXT SEARCH PARSER "default"` + tsearchParser},
	{name: "parser.long", setup: []string{`CREATE TEXT SEARCH PARSER tss.` + tsearchLong + tsearchParser}, sql: `CREATE TEXT SEARCH PARSER tss.` + tsearchLong + `x` + tsearchParser},
	{name: "template.create", sql: `CREATE TEXT SEARCH TEMPLATE tss.tn (LEXIZE = dsimple_lexize)`},
	{name: "template.exists", sql: `CREATE TEXT SEARCH TEMPLATE tss.t (LEXIZE = dsimple_lexize)`},
	{name: "template.builtin", sql: `CREATE TEXT SEARCH TEMPLATE pg_catalog.simple (LEXIZE = dsimple_lexize)`},
	{name: "template.snowball", sql: `CREATE TEXT SEARCH TEMPLATE tss.tn (INIT = dsnowball_init, LEXIZE = dsnowball_lexize)`},
	{name: "template.snowball_qualified", sql: `CREATE TEXT SEARCH TEMPLATE tss.tn (LEXIZE = pg_catalog.dsnowball_lexize)`},
	{name: "template.method_twice", setup: []string{`CREATE TEXT SEARCH TEMPLATE tss.tn (INIT = tss.ini, INIT = dsimple_init, LEXIZE = dsimple_lexize)`}, sql: `DROP FUNCTION tss.ini(internal)`},
	{name: "parser.method_twice", setup: []string{`DROP TEXT SEARCH PARSER tss.p CASCADE`, `CREATE TEXT SEARCH PARSER tss.pn (START = tss.st, START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)`},
		sql: `DROP FUNCTION tss.st(internal, integer)`},
	{name: "template.snowball_arguments", sql: `CREATE TEXT SEARCH TEMPLATE tss.tn (INIT = dsnowball_lexize, LEXIZE = dsnowball_lexize)`},

	// CREATE TEXT SEARCH DICTIONARY.
	{name: "dict.create", sql: `CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple)`},
	{name: "dict.exists", sql: `CREATE TEXT SEARCH DICTIONARY tss.d (TEMPLATE = simple)`},
	{name: "dict.builtin", sql: `CREATE TEXT SEARCH DICTIONARY pg_catalog.simple (TEMPLATE = simple)`},
	{name: "dict.builtin_snowball", sql: `CREATE TEXT SEARCH DICTIONARY pg_catalog.english_stem (TEMPLATE = simple)`},
	{name: "dict.builtin_snowball_public", sql: `CREATE TEXT SEARCH DICTIONARY english_stem (TEMPLATE = simple)`},
	{name: "dict.builtin_18", sql: `CREATE TEXT SEARCH DICTIONARY pg_catalog.estonian_stem (TEMPLATE = simple)`},
	{name: "dict.builtin_14", sql: `CREATE TEXT SEARCH DICTIONARY pg_catalog.yiddish_stem (TEMPLATE = simple)`},
	{name: "dict.template_missing", sql: `CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = tss.no_such_template)`},
	{name: "dict.template_schema_missing", sql: `CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = no_such_schema.simple)`},
	{name: "dict.template_search_path", setup: []string{`SET search_path = tss`}, sql: `CREATE TEXT SEARCH DICTIONARY dn (TEMPLATE = t_noinit)`},
	{name: "dict.template_not_on_path", sql: `CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = t_noinit)`},
	{name: "dict.snowball", sql: `CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = snowball, Language = english)`},
	{name: "dict.synonym", sql: `CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = synonym, Synonyms = synonym_sample)`},
	{name: "dict.noinit_options", sql: `CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = tss.t_noinit, Accept = true)`},
	{name: "dict.simple_unknown_option", sql: `CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, Foo = 1)`},
	{name: "dict.simple_accept_not_boolean", sql: `CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, Accept = maybe)`},
	{name: "dict.simple_accept_twice", sql: `CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, Accept = true, Accept = false)`},
	{name: "dict.simple_stopwords_no_value", sql: `CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, StopWords)`},
	{name: "dict.option_no_value", sql: `CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = synonym, Synonyms = synonym_sample, CaseSensitive)`},
	{name: "dict.renamed_template_no_value", sql: `CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = tss.t, Accept)`},
	{name: "dict.simple_accept_integer", sql: `CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, Accept = 0)`},
	{name: "dict.renamed_init_unknown_option", sql: `CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = tss.t, Foo = 1)`},
	{name: "dict.renamed_init_accept", sql: `CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = tss.t, Accept = false)`},

	// CREATE TEXT SEARCH CONFIGURATION.
	{name: "config.create", sql: `CREATE TEXT SEARCH CONFIGURATION tss.cn (PARSER = "default")`},
	{name: "config.exists", sql: `CREATE TEXT SEARCH CONFIGURATION tss.c (PARSER = "default")`},
	{name: "config.builtin", sql: `CREATE TEXT SEARCH CONFIGURATION pg_catalog.english (PARSER = "default")`},
	{name: "config.builtin_13", sql: `CREATE TEXT SEARCH CONFIGURATION pg_catalog.greek (PARSER = "default")`},
	{name: "config.parser_missing", sql: `CREATE TEXT SEARCH CONFIGURATION tss.cn (PARSER = tss.no_such_parser)`},
	{name: "config.parser_schema_missing", sql: `CREATE TEXT SEARCH CONFIGURATION tss.cn (PARSER = no_such_schema.p)`},
	{name: "config.copy", sql: `CREATE TEXT SEARCH CONFIGURATION tss.cn (COPY = tss.c)`},
	{name: "config.copy_missing", sql: `CREATE TEXT SEARCH CONFIGURATION tss.cn (COPY = tss.no_such_config)`},
	{name: "config.copy_greek", sql: `CREATE TEXT SEARCH CONFIGURATION tss.cn (COPY = greek)`},
	{name: "config.copy_estonian", sql: `CREATE TEXT SEARCH CONFIGURATION tss.cn (COPY = estonian)`},
	{name: "config.copy_map", setup: []string{`CREATE TEXT SEARCH CONFIGURATION tss.cn (COPY = tss.c)`}, sql: `ALTER TEXT SEARCH CONFIGURATION tss.cn ADD MAPPING FOR word WITH simple`},
	{name: "config.copy_parser", setup: []string{`CREATE TEXT SEARCH CONFIGURATION tss.cn (COPY = tss.c)`}, sql: `DROP TEXT SEARCH PARSER tss.p`},

	// ALTER TEXT SEARCH DICTIONARY.
	{name: "alter_dict.set", sql: `ALTER TEXT SEARCH DICTIONARY tss.d (Accept = false)`},
	{name: "alter_dict.not_boolean", sql: `ALTER TEXT SEARCH DICTIONARY tss.d (Accept = maybe)`},
	{name: "alter_dict.unknown_option", sql: `ALTER TEXT SEARCH DICTIONARY tss.d (Foo = 1)`},
	{name: "alter_dict.remove", sql: `ALTER TEXT SEARCH DICTIONARY tss.d (StopWords)`},
	{name: "alter_dict.noinit", sql: `ALTER TEXT SEARCH DICTIONARY tss.d_noinit (Accept = true)`},
	{name: "alter_dict.noinit_remove", sql: `ALTER TEXT SEARCH DICTIONARY tss.d_noinit (Accept)`},
	{name: "alter_dict.missing", sql: `ALTER TEXT SEARCH DICTIONARY tss.no_such_dict (Accept = true)`},
	{name: "alter_dict.schema_missing", sql: `ALTER TEXT SEARCH DICTIONARY no_such_schema.d (Accept = true)`},
	{name: "alter_dict.builtin", sql: `ALTER TEXT SEARCH DICTIONARY simple (Accept = false)`},
	{name: "alter_dict.builtin_bad", sql: `ALTER TEXT SEARCH DICTIONARY simple (Foo = 1)`},
	{name: "alter_dict.snowball", sql: `ALTER TEXT SEARCH DICTIONARY english_stem (StopWords)`},
	{name: "alter_dict.kept_keyword", setup: []string{`CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, Accept = false)`}, sql: `ALTER TEXT SEARCH DICTIONARY tss.dn (StopWords = english)`},
	{name: "alter_dict.kept_integer", setup: []string{`CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = simple, Accept = 0)`}, sql: `ALTER TEXT SEARCH DICTIONARY tss.dn (StopWords = english)`},
	{name: "alter_dict.renamed_init", sql: `ALTER TEXT SEARCH DICTIONARY tss.d2 (Foo = 1)`},

	// ALTER TEXT SEARCH CONFIGURATION.
	{name: "map.add", sql: `ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR email, url WITH tss.d2, simple`},
	{name: "map.add_mapped", sql: `ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR word WITH simple`},
	{name: "map.add_twice", sql: `ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR email, email WITH simple`},
	{name: "map.add_unknown_token", sql: `ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR no_such_token WITH simple`},
	{name: "map.add_dict_missing", sql: `ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR email WITH tss.no_such_dict`},
	{name: "map.add_dict_schema_missing", sql: `ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR email WITH no_such_schema.d`},
	{name: "map.config_missing", sql: `ALTER TEXT SEARCH CONFIGURATION tss.no_such_config ADD MAPPING FOR email WITH simple`},
	{name: "map.config_schema_missing", sql: `ALTER TEXT SEARCH CONFIGURATION no_such_schema.c ADD MAPPING FOR email WITH simple`},
	{name: "map.alter", sql: `ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH tss.d2`},
	{name: "map.alter_unmapped", sql: `ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR email WITH simple`},
	{name: "map.alter_then_add", setup: []string{`ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH tss.d2`}, sql: `ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR word WITH tss.d2`},
	{name: "map.replace", sql: `ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING REPLACE tss.d WITH tss.d2`},
	{name: "map.replace_old_missing", sql: `ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING REPLACE tss.no_such_dict WITH tss.d2`},
	{name: "map.replace_for", sql: `ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word REPLACE tss.d WITH tss.d2`},
	{name: "map.replace_then_drop", setup: []string{`ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING REPLACE tss.d WITH tss.d2`}, sql: `DROP TEXT SEARCH DICTIONARY tss.d`},
	{name: "map.drop", sql: `ALTER TEXT SEARCH CONFIGURATION tss.c DROP MAPPING FOR word`},
	{name: "map.drop_unmapped", sql: `ALTER TEXT SEARCH CONFIGURATION tss.c DROP MAPPING FOR email`},
	{name: "map.drop_unmapped_if_exists", sql: `ALTER TEXT SEARCH CONFIGURATION tss.c DROP MAPPING IF EXISTS FOR email`},
	{name: "map.drop_unknown_token", sql: `ALTER TEXT SEARCH CONFIGURATION tss.c DROP MAPPING IF EXISTS FOR no_such_token`},
	{name: "map.drop_then_drop_dict", setup: []string{`ALTER TEXT SEARCH CONFIGURATION tss.c DROP MAPPING FOR word, asciiword`}, sql: `DROP TEXT SEARCH DICTIONARY tss.d`},
	{name: "map.english_mapped", sql: `ALTER TEXT SEARCH CONFIGURATION english ADD MAPPING FOR word WITH simple`},
	{name: "map.english_unmapped", sql: `ALTER TEXT SEARCH CONFIGURATION english DROP MAPPING FOR tag`},
	{name: "map.english_drop", sql: `ALTER TEXT SEARCH CONFIGURATION english DROP MAPPING FOR word`},
	{name: "map.copy_of_english", sql: `ALTER TEXT SEARCH CONFIGURATION tss.c2 ADD MAPPING FOR asciiword WITH simple`},
	{name: "map.copy_of_english_unmapped", sql: `ALTER TEXT SEARCH CONFIGURATION tss.c2 DROP MAPPING FOR tag`},
	{name: "map.renamed_lextype", sql: `ALTER TEXT SEARCH CONFIGURATION tss.c_lx ADD MAPPING FOR no_such_token WITH simple`},
	{name: "map.renamed_lextype_token", sql: `ALTER TEXT SEARCH CONFIGURATION tss.c_lx ADD MAPPING FOR word WITH simple`},
	{name: "map.search_path", setup: []string{`SET search_path = tss`}, sql: `ALTER TEXT SEARCH CONFIGURATION c ADD MAPPING FOR email WITH d2`},
	{name: "map.temp_schema", setup: []string{`CREATE TEXT SEARCH DICTIONARY pg_temp.dtemp (TEMPLATE = simple)`, `SET search_path = pg_temp, tss`}, sql: `ALTER TEXT SEARCH CONFIGURATION c ADD MAPPING FOR email WITH dtemp`},

	// DROP.
	{name: "drop.parser", sql: `DROP TEXT SEARCH PARSER tss.p_lx CASCADE`},
	{name: "drop.parser_dependent", sql: `DROP TEXT SEARCH PARSER tss.p`},
	{name: "drop.parser_cascade", setup: []string{`DROP TEXT SEARCH PARSER tss.p CASCADE`}, sql: `COMMENT ON TEXT SEARCH CONFIGURATION tss.c IS 'x'`},
	{name: "drop.template_dependent", sql: `DROP TEXT SEARCH TEMPLATE tss.t`},
	{name: "drop.template_cascade", setup: []string{`DROP TEXT SEARCH TEMPLATE tss.t CASCADE`}, sql: `COMMENT ON TEXT SEARCH DICTIONARY tss.d2 IS 'x'`},
	{name: "drop.dict_dependent", sql: `DROP TEXT SEARCH DICTIONARY tss.d`},
	{name: "drop.dict_cascade", setup: []string{`DROP TEXT SEARCH DICTIONARY tss.d CASCADE`}, sql: `COMMENT ON TEXT SEARCH CONFIGURATION tss.c IS 'x'`},
	{name: "drop.dict", sql: `DROP TEXT SEARCH DICTIONARY tss.d_noinit`},
	{name: "drop.dicts_one_mapped", sql: `DROP TEXT SEARCH DICTIONARY tss.d_noinit, tss.d`},
	{name: "drop.dict_with_config", setup: []string{`CREATE TEXT SEARCH CONFIGURATION tss.cn (PARSER = "default")`, `ALTER TEXT SEARCH CONFIGURATION tss.cn ADD MAPPING FOR word WITH tss.d2`}, sql: `DROP TEXT SEARCH DICTIONARY tss.d2`},
	{name: "drop.config", sql: `DROP TEXT SEARCH CONFIGURATION tss.c`},
	{name: "drop.config_then_dict", setup: []string{`DROP TEXT SEARCH CONFIGURATION tss.c`}, sql: `DROP TEXT SEARCH DICTIONARY tss.d`},
	{name: "drop.missing", sql: `DROP TEXT SEARCH DICTIONARY tss.no_such_dict`},
	{name: "drop.missing_if_exists", sql: `DROP TEXT SEARCH DICTIONARY IF EXISTS tss.no_such_dict`},
	{name: "drop.schema_missing_if_exists", sql: `DROP TEXT SEARCH CONFIGURATION IF EXISTS no_such_schema.c`},
	{name: "drop.schema_missing", sql: `DROP TEXT SEARCH CONFIGURATION no_such_schema.c`},
	{name: "drop.pinned_parser", sql: `DROP TEXT SEARCH PARSER "default"`},
	{name: "drop.pinned_parser_cascade", sql: `DROP TEXT SEARCH PARSER "default" CASCADE`},
	{name: "drop.pinned_template", sql: `DROP TEXT SEARCH TEMPLATE simple`},
	{name: "drop.pinned_dict", sql: `DROP TEXT SEARCH DICTIONARY simple CASCADE`},
	{name: "drop.pinned_config", sql: `DROP TEXT SEARCH CONFIGURATION pg_catalog.simple`},
	{name: "drop.pinned_renamed", setup: []string{`ALTER TEXT SEARCH CONFIGURATION simple RENAME TO simple2`}, sql: `DROP TEXT SEARCH CONFIGURATION simple2`},
	{name: "drop.english", sql: `DROP TEXT SEARCH CONFIGURATION english`},
	{name: "drop.english_stem", sql: `DROP TEXT SEARCH DICTIONARY english_stem`},
	{name: "drop.english_stem_cascade", setup: []string{`DROP TEXT SEARCH DICTIONARY english_stem CASCADE`}, sql: `COMMENT ON TEXT SEARCH CONFIGURATION english IS 'x'`},
	{name: "drop.english_stem_cascade_russian", setup: []string{`DROP TEXT SEARCH DICTIONARY english_stem CASCADE`}, sql: `COMMENT ON TEXT SEARCH CONFIGURATION russian IS 'x'`},
	{name: "drop.english_stem_cascade_copy", setup: []string{`DROP TEXT SEARCH DICTIONARY english_stem CASCADE`}, sql: `COMMENT ON TEXT SEARCH CONFIGURATION tss.c2 IS 'x'`},
	{name: "drop.unmapped_snowball", setup: []string{`DROP TEXT SEARCH CONFIGURATION danish`}, sql: `DROP TEXT SEARCH DICTIONARY danish_stem`},
	{name: "drop.snowball", sql: `DROP TEXT SEARCH TEMPLATE snowball`},
	{name: "drop.snowball_cascade", setup: []string{`DROP TEXT SEARCH TEMPLATE snowball CASCADE`}, sql: `COMMENT ON TEXT SEARCH CONFIGURATION tss.c2 IS 'x'`},
	{name: "drop.function", sql: `DROP FUNCTION tss.st(internal, integer)`},
	{name: "drop.function_cascade", setup: []string{`DROP FUNCTION tss.st(internal, integer) CASCADE`}, sql: `COMMENT ON TEXT SEARCH CONFIGURATION tss.c IS 'x'`},
	{name: "drop.function_template", sql: `DROP FUNCTION tss.lz(internal, internal, internal, internal)`},
	{name: "drop.function_lextype", sql: `DROP FUNCTION tss.lx(internal)`},
	{name: "drop.index", setup: []string{`CREATE TABLE tss.tab (b text)`, `CREATE INDEX tab_idx ON tss.tab (to_tsvector('tss.c'::regconfig, b))`}, sql: `DROP TEXT SEARCH CONFIGURATION tss.c`},
	{name: "drop.index_cascade", setup: []string{`CREATE TABLE tss.tab (b text)`, `CREATE INDEX tab_idx ON tss.tab (to_tsvector('tss.c'::regconfig, b))`, `DROP TEXT SEARCH CONFIGURATION tss.c CASCADE`}, sql: `DROP INDEX tss.tab_idx`},
	{name: "drop.index_english", setup: []string{`CREATE TABLE tss.tab (b text)`, `CREATE INDEX tab_idx ON tss.tab (to_tsvector('english', b))`}, sql: `DROP TEXT SEARCH CONFIGURATION english`},
	{name: "drop.view", setup: []string{`CREATE VIEW tss.v AS SELECT 'tss.d2'::regdictionary AS d`}, sql: `DROP TEXT SEARCH DICTIONARY tss.d2`},

	// RENAME, SET SCHEMA, OWNER TO and COMMENT.
	{name: "rename", sql: `ALTER TEXT SEARCH CONFIGURATION tss.c RENAME TO cn`},
	{name: "rename.collision", sql: `ALTER TEXT SEARCH DICTIONARY tss.d RENAME TO d2`},
	{name: "rename.self", sql: `ALTER TEXT SEARCH TEMPLATE tss.t RENAME TO t`},
	{name: "rename.missing", sql: `ALTER TEXT SEARCH PARSER tss.no_such_parser RENAME TO pn`},
	{name: "rename.long", setup: []string{`CREATE TEXT SEARCH DICTIONARY tss.` + tsearchLong + ` (TEMPLATE = simple)`}, sql: `ALTER TEXT SEARCH DICTIONARY tss.d RENAME TO ` + tsearchLong + `x`},
	{name: "rename.old_name", setup: []string{`ALTER TEXT SEARCH CONFIGURATION tss.c RENAME TO cn`}, sql: `ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR email WITH simple`},
	{name: "rename.new_name", setup: []string{`ALTER TEXT SEARCH CONFIGURATION tss.c RENAME TO cn`}, sql: `ALTER TEXT SEARCH CONFIGURATION tss.cn ADD MAPPING FOR word WITH simple`},
	{name: "rename.builtin", sql: `ALTER TEXT SEARCH CONFIGURATION simple RENAME TO simple2`},
	{name: "rename.builtin_collision", sql: `ALTER TEXT SEARCH DICTIONARY english_stem RENAME TO simple`},
	{name: "rename.builtin_mapping", setup: []string{`ALTER TEXT SEARCH DICTIONARY english_stem RENAME TO stem`}, sql: `DROP TEXT SEARCH DICTIONARY stem`},
	{name: "schema", sql: `ALTER TEXT SEARCH DICTIONARY tss.d SET SCHEMA tss2`},
	{name: "schema.collision", setup: []string{`CREATE TEXT SEARCH DICTIONARY tss2.d (TEMPLATE = simple)`}, sql: `ALTER TEXT SEARCH DICTIONARY tss.d SET SCHEMA tss2`},
	{name: "schema.same", sql: `ALTER TEXT SEARCH PARSER tss.p SET SCHEMA tss`},
	{name: "schema.missing_schema", sql: `ALTER TEXT SEARCH TEMPLATE tss.t SET SCHEMA no_such_schema`},
	{name: "schema.missing", sql: `ALTER TEXT SEARCH TEMPLATE tss.no_such_template SET SCHEMA tss2`},
	{name: "schema.temp", sql: `ALTER TEXT SEARCH CONFIGURATION tss.c SET SCHEMA pg_temp`},
	{name: "schema.builtin", sql: `ALTER TEXT SEARCH CONFIGURATION english SET SCHEMA tss`},
	{name: "schema.moved", setup: []string{`ALTER TEXT SEARCH DICTIONARY tss.d SET SCHEMA tss2`}, sql: `ALTER TEXT SEARCH CONFIGURATION tss.c ADD MAPPING FOR email WITH tss2.d`},
	{name: "owner", sql: `ALTER TEXT SEARCH DICTIONARY tss.d OWNER TO tsr_r`},
	{name: "owner.config", sql: `ALTER TEXT SEARCH CONFIGURATION tss.c OWNER TO tsr_r`},
	{name: "owner.role_missing", sql: `ALTER TEXT SEARCH DICTIONARY tss.d OWNER TO no_such_role`},
	{name: "owner.missing", sql: `ALTER TEXT SEARCH CONFIGURATION tss.no_such_config OWNER TO tsr_r`},
	{name: "owner.drop_owned", setup: []string{`ALTER TEXT SEARCH DICTIONARY tss.d2 OWNER TO tsr_r`, `DROP OWNED BY tsr_r`}, sql: `COMMENT ON TEXT SEARCH DICTIONARY tss.d2 IS 'x'`},
	{name: "owner.drop_owned_dependent", setup: []string{`ALTER TEXT SEARCH DICTIONARY tss.d OWNER TO tsr_r`}, sql: `DROP OWNED BY tsr_r`},
	{name: "owner.drop_owned_cascade", setup: []string{`ALTER TEXT SEARCH DICTIONARY tss.d OWNER TO tsr_r`, `DROP OWNED BY tsr_r CASCADE`}, sql: `COMMENT ON TEXT SEARCH CONFIGURATION tss.c IS 'x'`},
	{name: "owner.drop_owned_both", setup: []string{`ALTER TEXT SEARCH DICTIONARY tss.d OWNER TO tsr_r`, `ALTER TEXT SEARCH CONFIGURATION tss.c OWNER TO tsr_r`}, sql: `DROP OWNED BY tsr_r`},
	{name: "owner.drop_owned_pinned", setup: []string{`ALTER TEXT SEARCH DICTIONARY simple OWNER TO tsr_r`}, sql: `DROP OWNED BY tsr_r`},
	{name: "owner.drop_owned_english_stem", setup: []string{`ALTER TEXT SEARCH DICTIONARY english_stem OWNER TO tsr_r`}, sql: `DROP OWNED BY tsr_r`},
	{name: "owner.drop_role", setup: []string{`ALTER TEXT SEARCH DICTIONARY tss.d2 OWNER TO tsr_r`}, sql: `DROP ROLE tsr_r`},
	{name: "owner.reassign", setup: []string{`ALTER TEXT SEARCH DICTIONARY tss.d2 OWNER TO tsr_r`, `REASSIGN OWNED BY tsr_r TO CURRENT_USER`}, sql: `DROP ROLE tsr_r`},
	{name: "comment", sql: `COMMENT ON TEXT SEARCH TEMPLATE tss.t IS 'x'`},
	{name: "comment.missing", sql: `COMMENT ON TEXT SEARCH PARSER tss.no_such_parser IS 'x'`},
	{name: "comment.builtin", sql: `COMMENT ON TEXT SEARCH CONFIGURATION english IS 'x'`},
	{name: "comment.release", sql: `COMMENT ON TEXT SEARCH CONFIGURATION armenian IS 'x'`},

	// DROP SCHEMA.
	{name: "drop_schema", setup: []string{`CREATE TEXT SEARCH DICTIONARY tss2.dn (TEMPLATE = simple)`}, sql: `DROP SCHEMA tss2`},
	{name: "drop_schema.empty", sql: `DROP SCHEMA tss2`},
	{name: "drop_schema.cascade", setup: []string{`DROP SCHEMA tss CASCADE`}, sql: `CREATE TEXT SEARCH CONFIGURATION public.c (PARSER = tss.p)`},
	{name: "drop_schema.pinned", setup: []string{`ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple SET SCHEMA tss2`}, sql: `DROP SCHEMA tss2 CASCADE`},
	{name: "drop_schema.pinned_restrict", setup: []string{`ALTER TEXT SEARCH DICTIONARY pg_catalog.simple SET SCHEMA tss2`}, sql: `DROP SCHEMA tss2`},
	{name: "drop_schema.pinned_owned", setup: []string{`ALTER SCHEMA tss2 OWNER TO tsr_r`, `ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple SET SCHEMA tss2`}, sql: `DROP OWNED BY tsr_r CASCADE`},
	{name: "drop_schema.unpinned_builtin", setup: []string{`ALTER TEXT SEARCH CONFIGURATION english SET SCHEMA tss2`, `DROP SCHEMA tss2 CASCADE`}, sql: `COMMENT ON TEXT SEARCH CONFIGURATION english IS 'x'`},
	{name: "discard", setup: []string{`CREATE TEXT SEARCH DICTIONARY pg_temp.dt (TEMPLATE = simple)`, `DISCARD TEMP`}, sql: `CREATE TEXT SEARCH DICTIONARY pg_temp.dt (TEMPLATE = simple)`},
	{name: "discard.dependent", setup: []string{`CREATE TEXT SEARCH DICTIONARY pg_temp.dt (TEMPLATE = simple)`, `ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH pg_temp.dt`, `DISCARD TEMP`},
		sql: `COMMENT ON TEXT SEARCH CONFIGURATION tss.c IS 'x'`},
	{name: "drop_schema.cascade_pinned", setup: []string{`CREATE TEXT SEARCH DICTIONARY tss2.dn (TEMPLATE = simple)`, `ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss2.dn`}, sql: `DROP SCHEMA tss2 CASCADE`},
	{name: "drop_schema.function_cascade_pinned", setup: []string{`CREATE TEXT SEARCH TEMPLATE tss2.tn (INIT = tss.ini, LEXIZE = tss.lz)`, `CREATE TEXT SEARCH DICTIONARY tss2.dn (TEMPLATE = tss2.tn)`,
		`ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss2.dn`}, sql: `DROP SCHEMA tss CASCADE`},
	{name: "drop.cascade_pinned", setup: []string{`ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss.d2`}, sql: `DROP TEXT SEARCH DICTIONARY tss.d2 CASCADE`},
	{name: "drop.function_cascade_pinned", setup: []string{`ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss.d2`}, sql: `DROP FUNCTION tss.ini(internal) CASCADE`},
	{name: "owner.drop_owned_cascade_pinned", setup: []string{`ALTER TEXT SEARCH DICTIONARY tss.d2 OWNER TO tsr_r`, `ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss.d2`}, sql: `DROP OWNED BY tsr_r CASCADE`},
	{name: "extension.cascade_pinned", setup: []string{`CREATE EXTENSION hstore`, `ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss.d2`, `ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss.d2`}, sql: `DROP EXTENSION hstore CASCADE`},
	{name: "discard.pinned", setup: []string{`CREATE TEXT SEARCH DICTIONARY pg_temp.dt (TEMPLATE = simple)`, `ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH pg_temp.dt`}, sql: `DISCARD TEMP`},
	{name: "discard.pinned_function", setup: []string{`CREATE FUNCTION pg_temp.ini(internal) RETURNS internal LANGUAGE internal STRICT AS 'dsimple_init'`,
		`CREATE TEXT SEARCH TEMPLATE tss.tn (INIT = pg_temp.ini, LEXIZE = dsimple_lexize)`, `CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = tss.tn)`,
		`ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss.dn`}, sql: `DISCARD TEMP`},
	{name: "discard.function", setup: []string{`CREATE FUNCTION pg_temp.ini(internal) RETURNS internal LANGUAGE internal STRICT AS 'dsimple_init'`,
		`CREATE TEXT SEARCH TEMPLATE tss.tn (INIT = pg_temp.ini, LEXIZE = dsimple_lexize)`, `DISCARD TEMP`}, sql: `COMMENT ON TEXT SEARCH TEMPLATE tss.tn IS 'x'`},
	{name: "drop_schema.cascade_reaches", setup: []string{`CREATE TEXT SEARCH CONFIGURATION tss2.cn (PARSER = tss.p)`, `DROP SCHEMA tss CASCADE`}, sql: `COMMENT ON TEXT SEARCH CONFIGURATION tss2.cn IS 'x'`},

	// ALTER EXTENSION and extensions' text search objects.
	{name: "extension.add", setup: []string{`CREATE EXTENSION hstore`}, sql: `ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss.d2`},
	{name: "extension.add_missing", setup: []string{`CREATE EXTENSION hstore`}, sql: `ALTER EXTENSION hstore ADD TEXT SEARCH TEMPLATE tss.no_such_template`},
	{name: "extension.add_twice", setup: []string{`CREATE EXTENSION hstore`, `ALTER EXTENSION hstore ADD TEXT SEARCH PARSER tss.p`}, sql: `ALTER EXTENSION hstore ADD TEXT SEARCH PARSER tss.p`},
	{name: "extension.drop_not_member", setup: []string{`CREATE EXTENSION hstore`}, sql: `ALTER EXTENSION hstore DROP TEXT SEARCH DICTIONARY tss.d2`},
	{name: "extension.drop_member", setup: []string{`CREATE EXTENSION hstore`, `ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss.d2`}, sql: `DROP TEXT SEARCH DICTIONARY tss.d2`},
	{name: "extension.dropped_with", setup: []string{`CREATE EXTENSION hstore`, `ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss.d2`, `DROP EXTENSION hstore`}, sql: `COMMENT ON TEXT SEARCH DICTIONARY tss.d2 IS 'x'`},
	{name: "extension.member_dependent", setup: []string{`CREATE EXTENSION hstore`, `ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss.d`}, sql: `DROP EXTENSION hstore`},
	{name: "extension.member_dependent_cascade", setup: []string{`CREATE EXTENSION hstore`, `ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss.d`, `DROP EXTENSION hstore CASCADE`}, sql: `COMMENT ON TEXT SEARCH CONFIGURATION tss.c IS 'x'`},
	{name: "extension.pinned_member", setup: []string{`CREATE EXTENSION hstore`, `ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY simple`}, sql: `DROP EXTENSION hstore`},
	{name: "extension.builtin_member", setup: []string{`CREATE EXTENSION hstore`, `ALTER EXTENSION hstore ADD TEXT SEARCH CONFIGURATION danish`, `DROP EXTENSION hstore`}, sql: `COMMENT ON TEXT SEARCH CONFIGURATION danish IS 'x'`},
	{name: "extension.unaccent", setup: []string{`CREATE EXTENSION unaccent`}, sql: `ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH unaccent, simple`},
	{name: "extension.unaccent_drop_dict", setup: []string{`CREATE EXTENSION unaccent`}, sql: `DROP TEXT SEARCH DICTIONARY unaccent`},
	{name: "extension.unaccent_mapped", setup: []string{`CREATE EXTENSION unaccent`, `ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH unaccent, simple`}, sql: `DROP EXTENSION unaccent`},
	{name: "extension.unaccent_template", setup: []string{`CREATE EXTENSION unaccent`}, sql: `CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = unaccent, Rules = 'unaccent')`},
	{name: "extension.unaccent_dropped", setup: []string{`CREATE EXTENSION unaccent`, `DROP EXTENSION unaccent`}, sql: `CREATE TEXT SEARCH DICTIONARY tss.dn (TEMPLATE = unaccent, Rules = 'unaccent')`},
	{name: "extension.cascade_member_dependent", setup: []string{`CREATE EXTENSION hstore`, `ALTER EXTENSION hstore ADD TEXT SEARCH CONFIGURATION tss.c`, `DROP TEXT SEARCH DICTIONARY tss.d CASCADE`}, sql: `CREATE EXTENSION hstore`},
	{name: "extension.cascade_member_dependent_parser", setup: []string{`CREATE EXTENSION hstore`, `ALTER EXTENSION hstore ADD TEXT SEARCH CONFIGURATION tss.c`, `DROP TEXT SEARCH PARSER tss.p CASCADE`}, sql: `CREATE EXTENSION hstore`},
	{name: "extension.cascade_member_index", setup: []string{`CREATE EXTENSION hstore`, `CREATE TABLE tss.tab (b text)`, `CREATE INDEX tab_idx ON tss.tab (to_tsvector('tss.c'::regconfig, b))`, `ALTER EXTENSION hstore ADD TABLE tss.tab`, `DROP TEXT SEARCH CONFIGURATION tss.c CASCADE`}, sql: `CREATE EXTENSION hstore`},
	{name: "extension.drop_cascade_reaches", setup: []string{`CREATE EXTENSION hstore`, `CREATE EXTENSION unaccent`, `ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH unaccent`, `ALTER EXTENSION hstore ADD TEXT SEARCH CONFIGURATION tss.c`, `DROP EXTENSION unaccent CASCADE`}, sql: `CREATE EXTENSION hstore`},
	{name: "extension.drop_owned_reaches", setup: []string{`CREATE EXTENSION hstore`, `ALTER EXTENSION hstore ADD TEXT SEARCH CONFIGURATION tss.c`, `ALTER TEXT SEARCH DICTIONARY tss.d OWNER TO tsr_r`, `DROP OWNED BY tsr_r CASCADE`}, sql: `CREATE EXTENSION hstore`},
	{name: "extension.function_cascade", setup: []string{`CREATE EXTENSION hstore`, `ALTER EXTENSION hstore ADD TEXT SEARCH TEMPLATE tss.t`, `DROP FUNCTION tss.ini(internal) CASCADE`}, sql: `CREATE EXTENSION hstore`},
	{name: "extension.schema_cascade", setup: []string{`CREATE TEXT SEARCH DICTIONARY tss2.dn (TEMPLATE = simple)`, `ALTER TEXT SEARCH CONFIGURATION tss.c ALTER MAPPING FOR word WITH tss2.dn`,
		`CREATE EXTENSION hstore`, `ALTER EXTENSION hstore ADD TEXT SEARCH CONFIGURATION tss.c`, `DROP SCHEMA tss2 CASCADE`}, sql: `CREATE EXTENSION hstore`},
	{name: "extension.drop_owned_function", setup: []string{`CREATE EXTENSION hstore`, `ALTER FUNCTION tss.ini(internal) OWNER TO tsr_r`, `ALTER EXTENSION hstore ADD TEXT SEARCH TEMPLATE tss.t`, `DROP OWNED BY tsr_r CASCADE`}, sql: `CREATE EXTENSION hstore`},
	{name: "owner.drop_owned_function_pinned", setup: []string{`ALTER FUNCTION tss.ini(internal) OWNER TO tsr_r`, `ALTER TEXT SEARCH CONFIGURATION pg_catalog.simple ALTER MAPPING FOR word WITH tss.d2`}, sql: `DROP OWNED BY tsr_r CASCADE`},
	{name: "extension.set_schema", setup: []string{`CREATE EXTENSION hstore SCHEMA tss2`, `CREATE TEXT SEARCH DICTIONARY tss2.dn (TEMPLATE = simple)`, `ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss2.dn`}, sql: `ALTER EXTENSION hstore SET SCHEMA tss`},
	{name: "extension.set_schema_moves", setup: []string{`CREATE EXTENSION hstore SCHEMA tss2`, `CREATE TEXT SEARCH DICTIONARY tss2.dn (TEMPLATE = simple)`, `ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss2.dn`, `ALTER EXTENSION hstore SET SCHEMA tss`}, sql: `COMMENT ON TEXT SEARCH DICTIONARY tss.dn IS 'x'`},
	{name: "extension.set_schema_collision", setup: []string{`CREATE EXTENSION hstore SCHEMA tss2`, `CREATE TEXT SEARCH DICTIONARY tss2.d (TEMPLATE = simple)`, `ALTER EXTENSION hstore ADD TEXT SEARCH DICTIONARY tss2.d`}, sql: `ALTER EXTENSION hstore SET SCHEMA tss`},
}

// TestTextSearch holds the statements that create, use, alter and drop
// text search parsers, templates, dictionaries and configurations, on a
// catalog that is not a snapshot, to what each release's pinned server
// does: each case runs in a transaction it rolls back, after setup, on
// tsearchFixture.
func TestTextSearch(t *testing.T) {
	runRolledBackCases(t, tsearchFixture, tsearchCases)
}

// runRolledBackCases runs each case on each release's pinned server in a
// transaction it rolls back, after fixture and the case's setup, and on a
// catalog of the release, and compares the two.
func runRolledBackCases(t *testing.T, fixture []string, cases []tsearchCase) {
	ctx := context.Background()
	for _, r := range gucReleases {
		v := Version(r.release)
		conn, err := testcontainer.OpenRole(t, r.role).Conn(ctx)
		if err != nil {
			t.Fatalf("%s: %v", r.role, err)
		}
		for _, stmt := range fixture {
			if _, err := conn.ExecContext(ctx, stmt); err != nil && !(strings.HasPrefix(stmt, "CREATE ROLE") && sqlState(t, err) == "42710") {
				t.Fatalf("%s: %s: %v", r.role, stmt, err)
			}
		}
		for _, tc := range cases {
			want := ""
			if _, err := conn.ExecContext(ctx, "BEGIN"); err != nil {
				t.Fatalf("%s: %v", r.role, err)
			}
			for _, stmt := range tc.setup {
				if _, err := conn.ExecContext(ctx, stmt); err != nil {
					want = "setup:" + sqlState(t, err)
					break
				}
			}
			if want == "" {
				if _, err := conn.ExecContext(ctx, tc.sql); err != nil {
					want = sqlState(t, err)
				} else {
					want = "ok"
				}
			}
			if _, err := conn.ExecContext(ctx, "ROLLBACK"); err != nil {
				t.Fatalf("%s: %v", r.role, err)
			}
			got := omniFixtureCase(v, fixture, tc.setup, tc.sql)
			if tc.gap != "" && (tc.gapFrom == 0 || v >= tc.gapFrom) && (tc.gapUntil == 0 || v <= tc.gapUntil) {
				gap, _, _ := strings.Cut(tc.gap, ": ")
				if got != gap || want == gap {
					t.Errorf("%d %s: PostgreSQL answers %s, the catalog %s; the gap says it answers %s", r.release, tc.name, want, got, gap)
				}
				continue
			}
			if got != want {
				t.Errorf("%d %s: PostgreSQL answers %s, the catalog %s", r.release, tc.name, want, got)
			}
		}
		if err := conn.Close(); err != nil {
			t.Fatalf("%s: %v", r.role, err)
		}
	}
}

// omniFixtureCase runs a case on a catalog of release v, as
// runRolledBackCases runs it on a server: the fixture, then setup, then
// sql, and returns "ok", the SQLSTATE sql failed with, or "setup:" and the
// one setup failed with.
func omniFixtureCase(v Version, fixture, setup []string, sql string) string {
	c := NewWithVersion(v)
	run := func(stmt string) string {
		res, err := c.Exec(stmt, nil)
		if err != nil {
			return errorVerdict(err)
		}
		for _, r := range res {
			if r.Error != nil {
				return errorVerdict(r.Error)
			}
		}
		return ""
	}
	for _, stmt := range fixture {
		if code := run(stmt); code != "" {
			return "fixture:" + code
		}
	}
	for _, stmt := range setup {
		if code := run(stmt); code != "" {
			return "setup:" + code
		}
	}
	if code := run(sql); code != "" {
		return code
	}
	return "ok"
}

// TestTextSearchSetVersion holds that a catalog moved to another release
// keeps the text search objects its statements made and what they did to
// the built-in ones, which become the new release's.
func TestTextSearchSetVersion(t *testing.T) {
	c := NewWithVersion(PG18)
	for _, stmt := range []string{
		`CREATE TEXT SEARCH DICTIONARY public.d (TEMPLATE = simple)`,
		`CREATE TEXT SEARCH CONFIGURATION public.c (COPY = english)`,
		`ALTER TEXT SEARCH CONFIGURATION public.c ALTER MAPPING FOR word WITH public.d`,
		`DROP TEXT SEARCH CONFIGURATION danish`,
	} {
		if err := execSQLErr(c, stmt); err != nil {
			t.Fatalf("%s: %v", stmt, err)
		}
	}
	check := func(sql, want string) {
		t.Helper()
		got := "ok"
		if err := execSQLErr(c.Clone(), sql); err != nil {
			got = errorVerdict(err)
		}
		if got != want {
			t.Errorf("%d: %s: got %s, want %s", c.Version(), sql, got, want)
		}
	}
	c.SetVersion(PG18)
	check(`DROP TEXT SEARCH DICTIONARY public.d`, "2BP01")
	c.SetVersion(PG12)
	check(`DROP TEXT SEARCH DICTIONARY public.d`, "2BP01")
	check(`ALTER TEXT SEARCH CONFIGURATION public.c ADD MAPPING FOR asciiword WITH simple`, "23505")
	check(`COMMENT ON TEXT SEARCH CONFIGURATION estonian IS 'x'`, "42704")
	check(`COMMENT ON TEXT SEARCH CONFIGURATION danish IS 'x'`, "42704")
	c.SetVersion(PG18)
	check(`COMMENT ON TEXT SEARCH CONFIGURATION estonian IS 'x'`, "ok")
	check(`COMMENT ON TEXT SEARCH CONFIGURATION danish IS 'x'`, "42704")
}

// TestTextSearchUnknown holds what the catalog takes of text search
// objects where it does not know them all: on a snapshot, which carries
// none and on whose server a superuser may have dropped, renamed or
// remapped what initdb made but did not pin; and in an SDL. A pinned
// object, and one a statement of the same catalog made, is judged as
// anywhere else.
func TestTextSearchUnknown(t *testing.T) {
	cases := []struct {
		setup []string
		sql   string
		want  string
	}{
		{sql: `CREATE TEXT SEARCH CONFIGURATION public.c (COPY = no_such_config)`, want: "ok"},
		{sql: `CREATE TEXT SEARCH DICTIONARY public.d (TEMPLATE = no_such_template, Foo = 1)`, want: "ok"},
		{sql: `CREATE TEXT SEARCH PARSER public.p (START = no_such_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)`, want: "ok"},
		{sql: `ALTER TEXT SEARCH CONFIGURATION no_such_config ADD MAPPING FOR word WITH no_such_dict`, want: "ok"},
		{sql: `ALTER TEXT SEARCH DICTIONARY no_such_dict (Foo = 1)`, want: "ok"},
		{sql: `DROP TEXT SEARCH DICTIONARY no_such_dict`, want: "ok"},
		{sql: `ALTER TEXT SEARCH PARSER no_such_parser RENAME TO p2`, want: "ok"},
		{sql: `ALTER TEXT SEARCH TEMPLATE no_such_template SET SCHEMA public`, want: "ok"},
		{sql: `ALTER TEXT SEARCH CONFIGURATION no_such_config OWNER TO CURRENT_USER`, want: "ok"},
		{sql: `COMMENT ON TEXT SEARCH CONFIGURATION no_such_config IS 'x'`, want: "ok"},
		{sql: `ALTER EXTENSION plpgsql ADD TEXT SEARCH DICTIONARY no_such_dict`, want: "ok"},
		// What initdb made and did not pin may be gone or altered.
		{sql: `ALTER TEXT SEARCH CONFIGURATION english ADD MAPPING FOR word WITH simple`, want: "ok"},
		{sql: `ALTER TEXT SEARCH CONFIGURATION english DROP MAPPING FOR tag`, want: "ok"},
		{sql: `ALTER TEXT SEARCH CONFIGURATION english ADD MAPPING FOR no_such_token WITH simple`, want: "ok"},
		{sql: `ALTER TEXT SEARCH CONFIGURATION simple ADD MAPPING FOR word WITH simple`, want: "ok"},
		{sql: `DROP TEXT SEARCH DICTIONARY english_stem`, want: "ok"},
		{sql: `DROP TEXT SEARCH TEMPLATE snowball`, want: "ok"},
		{sql: `CREATE TEXT SEARCH CONFIGURATION pg_catalog.english (PARSER = "default")`, want: "ok"},
		{sql: `ALTER TEXT SEARCH DICTIONARY english_stem RENAME TO danish_stem`, want: "ok"},
		{setup: []string{`CREATE TEXT SEARCH CONFIGURATION public.c (COPY = english)`}, sql: `ALTER TEXT SEARCH CONFIGURATION public.c ADD MAPPING FOR word WITH simple`, want: "ok"},
		// What initdb pinned, and what the same catalog made, is known.
		{sql: `DROP TEXT SEARCH CONFIGURATION simple`, want: "2BP01"},
		{sql: `DROP TEXT SEARCH PARSER "default" CASCADE`, want: "2BP01"},
		{sql: `CREATE TEXT SEARCH DICTIONARY pg_catalog.simple (TEMPLATE = simple)`, want: "23505"},
		{sql: `ALTER TEXT SEARCH CONFIGURATION simple ADD MAPPING FOR no_such_token WITH simple`, want: "22023"},
		{setup: []string{`CREATE TEXT SEARCH DICTIONARY public.d (TEMPLATE = simple)`}, sql: `CREATE TEXT SEARCH DICTIONARY public.d (TEMPLATE = simple)`, want: "23505"},
		{setup: []string{`CREATE TEXT SEARCH DICTIONARY public.d (TEMPLATE = simple)`}, sql: `ALTER TEXT SEARCH DICTIONARY public.d (Foo = 1)`, want: "22023"},
		{setup: []string{`CREATE TEXT SEARCH CONFIGURATION public.c (PARSER = "default")`}, sql: `ALTER TEXT SEARCH CONFIGURATION public.c DROP MAPPING FOR word`, want: "42704"},
		{setup: []string{`CREATE TEXT SEARCH CONFIGURATION public.c (PARSER = "default")`, `ALTER TEXT SEARCH CONFIGURATION public.c ADD MAPPING FOR word WITH english_stem`}, sql: `DROP TEXT SEARCH DICTIONARY english_stem`, want: "2BP01"},
		{sql: `CREATE TEXT SEARCH DICTIONARY no_such_schema.d (TEMPLATE = simple)`, want: "3F000"},
		// A row a statement made in a map the catalog does not know is
		// there all the same.
		{setup: []string{`CREATE TEXT SEARCH DICTIONARY public.d (TEMPLATE = simple)`, `ALTER TEXT SEARCH CONFIGURATION simple ALTER MAPPING FOR word WITH public.d`}, sql: `DROP TEXT SEARCH DICTIONARY public.d`, want: "2BP01"},
		{setup: []string{`CREATE TEXT SEARCH DICTIONARY public.d (TEMPLATE = simple)`, `ALTER TEXT SEARCH CONFIGURATION english ALTER MAPPING REPLACE english_stem WITH public.d`}, sql: `DROP TEXT SEARCH DICTIONARY public.d`, want: "ok"},
		{setup: []string{`ALTER TEXT SEARCH CONFIGURATION simple ADD MAPPING FOR word WITH simple`}, sql: `ALTER TEXT SEARCH CONFIGURATION simple ADD MAPPING FOR word WITH simple`, want: "23505"},
		{setup: []string{`CREATE TEXT SEARCH DICTIONARY public.d (TEMPLATE = simple)`, `CREATE TEXT SEARCH CONFIGURATION public.c (COPY = simple)`, `ALTER TEXT SEARCH CONFIGURATION public.c ALTER MAPPING FOR word WITH public.d`}, sql: `DROP TEXT SEARCH DICTIONARY public.d`, want: "2BP01"},
	}
	for _, tc := range cases {
		c, _ := loadSnapshot(t, true, &metadata.SchemaMetadata{Name: "public"})
		for _, stmt := range tc.setup {
			if err := execSQLErr(c, stmt); err != nil {
				t.Fatalf("snapshot: %s: %v", stmt, err)
			}
		}
		got := "ok"
		if err := execSQLErr(c, tc.sql); err != nil {
			got = errorVerdict(err)
		}
		if got != tc.want {
			t.Errorf("snapshot: %s: got %s, want %s", tc.sql, got, tc.want)
		}
	}
	if _, err := LoadSDL(`CREATE TEXT SEARCH CONFIGURATION public.c (COPY = public.c0);
CREATE TEXT SEARCH CONFIGURATION public.c0 (PARSER = "default");
CREATE TEXT SEARCH DICTIONARY public.d (TEMPLATE = public.t);
CREATE TEXT SEARCH TEMPLATE public.t (LEXIZE = dsimple_lexize);`); err != nil {
		t.Errorf("SDL: text search objects named before their declarations: %v", err)
	}
}
