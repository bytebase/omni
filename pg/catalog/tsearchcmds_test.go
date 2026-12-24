package catalog

import "testing"

// TestDefineTextSearchObjects holds CREATE TEXT SEARCH PARSER, TEMPLATE,
// DICTIONARY and CONFIGURATION to PostgreSQL 12.22's and 18.7's answers (and
// the DDL corpus's tsp, tst, tsd and tsc rows). The schema created in is
// looked up first; then each parameter in turn, an unknown one refused
// there; a parser's or template's support function is looked up by the
// arguments its method takes and must return the method's type; a
// dictionary's template and a configuration's parser or source are names
// whose schema must exist; and the required parameters are checked last.
func TestDefineTextSearchObjects(t *testing.T) {
	const setup = `CREATE SCHEMA s;
CREATE FUNCTION s.my_start(internal, integer) RETURNS internal LANGUAGE internal STRICT AS 'prsd_start';`
	const ok = "ok"
	tests := []struct {
		sql string
		// want is the SQLSTATE of 12.22 and 18.7, which agree, or ok.
		want string
	}{
		{`CREATE TEXT SEARCH PARSER p (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype, HEADLINE = prsd_headline)`, ok},
		{`CREATE TEXT SEARCH PARSER p (START = prsd_start, START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)`, ok},
		{`CREATE TEXT SEARCH PARSER p (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype, HEADLINE = prsd_lextype)`, CodeUndefinedFunction},
		{`CREATE TEXT SEARCH PARSER p (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_lextype, LEXTYPES = prsd_lextype)`, CodeInvalidObjectDefinition},
		{`CREATE TEXT SEARCH PARSER p ("START" = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)`, CodeSyntaxError},
		{`CREATE TEXT SEARCH PARSER p (START = 'prsd_start', GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)`, ok},
		{`CREATE TEXT SEARCH PARSER p (START = s.my_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)`, ok},
		{`CREATE TEXT SEARCH PARSER p (START = prsd_start, FOO = x, GETTOKEN = no_such)`, CodeSyntaxError},
		{`CREATE TEXT SEARCH PARSER p (GETTOKEN = no_such, FOO = x)`, CodeUndefinedFunction},
		{`CREATE TEXT SEARCH PARSER p (GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)`, CodeInvalidObjectDefinition},
		{`CREATE TEXT SEARCH PARSER p (START, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)`, CodeSyntaxError},
		{`CREATE TEXT SEARCH PARSER p (START = 1, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)`, CodeSyntaxError},
		{`CREATE TEXT SEARCH PARSER p (START = no_such_schema.prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)`, CodeUndefinedSchema},
		{`CREATE TEXT SEARCH PARSER no_such_schema.p (FOO = x)`, CodeUndefinedSchema},
		{`CREATE TEXT SEARCH PARSER pg_temp.p (START = prsd_start, GETTOKEN = prsd_nexttoken, END = prsd_end, LEXTYPES = prsd_lextype)`, ok},
		{`CREATE TEXT SEARCH TEMPLATE t (INIT = dsimple_init)`, CodeInvalidObjectDefinition},
		{`CREATE TEXT SEARCH TEMPLATE t (INIT = dsimple_init, LEXIZE = dsimple_lexize)`, ok},
		{`CREATE TEXT SEARCH TEMPLATE t (LEXIZE = 'dsimple_lexize')`, ok},
		{`CREATE TEXT SEARCH TEMPLATE t (INIT = dsimple_lexize, LEXIZE = dsimple_lexize)`, CodeUndefinedFunction},
		{`CREATE TEXT SEARCH TEMPLATE t (LEXIZE = brin_minmax_add_value)`, CodeInvalidObjectDefinition},
		{`CREATE TEXT SEARCH TEMPLATE t (LEXIZE = dsimple_lexize, START = prsd_start)`, CodeSyntaxError},
		{`CREATE TEXT SEARCH DICTIONARY d (TEMPLATE = simple)`, ok},
		{`CREATE TEXT SEARCH DICTIONARY d (StopWords = english, TEMPLATE = simple)`, ok},
		{`CREATE TEXT SEARCH DICTIONARY d (TEMPLATE = no_such_schema.simple)`, CodeUndefinedSchema},
		{`CREATE TEXT SEARCH DICTIONARY d (Accept = true)`, CodeInvalidObjectDefinition},
		{`CREATE TEXT SEARCH DICTIONARY d (TEMPLATE = 'simple')`, ok},
		{`CREATE TEXT SEARCH DICTIONARY d (TEMPLATE)`, CodeSyntaxError},
		{`CREATE TEXT SEARCH DICTIONARY pg_temp.d (TEMPLATE = simple)`, ok},
		{`CREATE TEXT SEARCH CONFIGURATION c (PARSER = "default")`, ok},
		{`CREATE TEXT SEARCH CONFIGURATION c (COPY = english)`, ok},
		{`CREATE TEXT SEARCH CONFIGURATION c (PARSER = "default", COPY = english)`, CodeSyntaxError},
		{`CREATE TEXT SEARCH CONFIGURATION c (PARSER = "default", PARSER = pg_catalog."default")`, ok},
		{`CREATE TEXT SEARCH CONFIGURATION c (PARSER = no_such_schema."default")`, CodeUndefinedSchema},
		{`CREATE TEXT SEARCH CONFIGURATION c (COPY = no_such_schema.english)`, CodeUndefinedSchema},
		{`CREATE TEXT SEARCH CONFIGURATION c (PARSER = "default", TEMPLATE = simple)`, CodeSyntaxError},
		{`CREATE TEXT SEARCH CONFIGURATION c (COPY = 1)`, CodeSyntaxError},
		{`SET search_path = ''; CREATE TEXT SEARCH CONFIGURATION c (PARSER = "default")`, CodeUndefinedSchema},
	}
	for _, tt := range tests {
		for _, v := range []Version{PG12, PG18} {
			c := NewWithVersion(v)
			execSQL(t, c, setup)
			err := execSQLErr(c, tt.sql)
			got := sqlstate(err)
			switch {
			case err == nil:
				got = ok
			case got == "":
				got = err.Error()
			}
			if got != tt.want {
				t.Errorf("%d %s: got %s, want %s", v, tt.sql, got, tt.want)
			}
		}
	}
}
