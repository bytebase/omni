-- Text search parsers, templates, dictionaries and configurations, collations
-- and conversions (cases/textsearch_collations.tsv), in a schema of their
-- own. Nothing here depends on another file's objects, and no object of
-- another file depends on these. Support functions are built-ins.
--
-- The _plain objects are each kind's representative for the cases that
-- rename, move, give away, comment on and drop one: nothing depends on them
-- and no case alters them. The _taken objects are the names a created object
-- collides with (swaps.tsv). The rest are what the ALTER cases change: a
-- template with no init method and a dictionary of it, which accept no
-- options; a dictionary with options; and a configuration mapping two token
-- types to a dictionary, with a second dictionary to map instead.
CREATE SCHEMA ts;
CREATE TEXT SEARCH PARSER ts.tsp_plain (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype, HEADLINE = prsd_headline);
CREATE TEXT SEARCH PARSER ts.tsp_taken (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype);
CREATE TEXT SEARCH TEMPLATE ts.tst_plain (INIT = dsimple_init, LEXIZE = dsimple_lexize);
CREATE TEXT SEARCH TEMPLATE ts.tst_taken (LEXIZE = dsimple_lexize);
CREATE TEXT SEARCH TEMPLATE ts.tst_noinit (LEXIZE = dsimple_lexize);
CREATE TEXT SEARCH DICTIONARY ts.tsd_plain (TEMPLATE = pg_catalog.simple);
CREATE TEXT SEARCH DICTIONARY ts.tsd_taken (TEMPLATE = pg_catalog.simple);
CREATE TEXT SEARCH DICTIONARY ts.tsd_noinit (TEMPLATE = ts.tst_noinit);
CREATE TEXT SEARCH DICTIONARY ts.tsd_options (TEMPLATE = pg_catalog.simple, StopWords = english, Accept = false);
CREATE TEXT SEARCH DICTIONARY ts.tsd_map (TEMPLATE = pg_catalog.simple);
CREATE TEXT SEARCH DICTIONARY ts.tsd_map_alt (TEMPLATE = pg_catalog.simple);
CREATE TEXT SEARCH CONFIGURATION ts.tsc_plain (PARSER = pg_catalog."default");
CREATE TEXT SEARCH CONFIGURATION ts.tsc_taken (PARSER = pg_catalog."default");
CREATE TEXT SEARCH CONFIGURATION ts.tsc_map (PARSER = pg_catalog."default");
ALTER TEXT SEARCH CONFIGURATION ts.tsc_map ADD MAPPING FOR asciiword, word WITH ts.tsd_map;
-- A libc collation (musl accepts any locale name and reports no version) and
-- ICU ones (encoding -1); a collation of one kind collides with the other's
-- name differently (CollationCreate).
CREATE COLLATION ts.coll_plain (LOCALE = 'C');
CREATE COLLATION ts.coll_taken (LOCALE = 'C');
CREATE COLLATION ts.coll_icu_taken (PROVIDER = icu, LOCALE = 'und');
CREATE COLLATION ts.coll_icu (PROVIDER = icu, LOCALE = 'und');
CREATE CONVERSION ts.conv_plain FOR 'UTF8' TO 'LATIN1' FROM pg_catalog.utf8_to_iso8859_1;
CREATE CONVERSION ts.conv_taken FOR 'UTF8' TO 'LATIN1' FROM pg_catalog.utf8_to_iso8859_1;
