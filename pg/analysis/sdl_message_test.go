package analysis

import (
	"testing"

	"github.com/bytebase/omni/analysis"

	"github.com/stretchr/testify/require"
)

// sdlMessage is a rendered finding; content need only be part of its Content.
type sdlMessage struct {
	code    SDLCode
	line    int
	title   string
	content string
}

func requireSDLMessages(t *testing.T, want []sdlMessage, got []SDLFinding) {
	t.Helper()
	require.Len(t, got, len(want))
	for i, w := range want {
		require.Equal(t, w.code, got[i].Code, i)
		require.Equal(t, w.line, got[i].Line, i)
		require.Equal(t, w.title, got[i].Title, i)
		require.Contains(t, got[i].Content, w.content, i)
	}
}

func TestSDLStyleMessages(t *testing.T) {
	tests := []struct {
		name string
		sql  string
		want []sdlMessage
	}{
		{
			name: "a statement's line counts only LF, a node's also CR",
			sql:  "SELECT 1;\r\rCREATE TABLE t (a int, UNIQUE (a));",
			want: []sdlMessage{
				{SDLTableWithoutSchema, 1, "sdl.require-schema-name", "Table 't' is created without explicit schema name.\n\n" +
					"SDL requires all objects to specify their schema explicitly.\n\n" +
					"Example - Instead of:\n  CREATE TABLE t (...);\n\nUse:\n  CREATE TABLE schema_name.t (...);"},
				{SDLUnnamedConstraint, 3, "sdl.require-constraint-name", "Table 't' has a UNIQUE constraint without an explicit name.\n\n" +
					"SDL requires all table constraints to have explicit names using the CONSTRAINT keyword.\n\n" +
					"Example - Instead of:\n  CREATE TABLE t (\n    id INTEGER,\n    UNIQUE (column)\n  );\n\n" +
					"Use named constraint:\n  CREATE TABLE t (\n    id INTEGER,\n    CONSTRAINT constraint_name UNIQUE (column)\n  );"},
			},
		},
		{
			name: "column constraints",
			sql:  "-- é\nCREATE TABLE public.t (\n  a int CHECK (a > 0) REFERENCES u(id)\n);",
			want: []sdlMessage{
				{SDLColumnForeignKeyWithoutSchema, 3, "sdl.require-schema-name", "Column 'a' in table 't' has a foreign key reference to table 'u' without explicit schema name."},
				{SDLColumnConstraint, 3, "sdl.disallow-column-constraint", "Column 'a' in table 't' has disallowed column-level constraint(s): [CHECK FOREIGN KEY].\n\n" +
					"SDL only allows NOT NULL, DEFAULT, and GENERATED constraints at the column level.\n" +
					"PRIMARY KEY, UNIQUE, CHECK, and FOREIGN KEY constraints must be defined at the table level.\n\n" +
					"Example - Instead of:\n  CREATE TABLE t (\n    a INTEGER CHECK\n  );\n\n" +
					"Use table-level constraint:\n  CREATE TABLE t (\n    a INTEGER,\n    CONSTRAINT constraint_name CHECK (a)\n  );"},
			},
		},
		{
			name: "table foreign key",
			sql:  "CREATE TABLE public.t (a int, CONSTRAINT fk FOREIGN KEY (a) REFERENCES u(id));",
			want: []sdlMessage{
				{SDLForeignKeyWithoutSchema, 1, "sdl.require-schema-name", "Foreign key constraint in table 't' references table 'u' without explicit schema name."},
			},
		},
		{
			name: "indexes",
			sql:  "CREATE INDEX ON t (a);\nCREATE INDEX i ON t (a);",
			want: []sdlMessage{
				{SDLUnnamedIndex, 1, "sdl.require-index-name", "Index is created without an explicit name."},
				{SDLIndexWithoutSchema, 1, "sdl.require-schema-name", "Index is created on table 't' without explicit schema name.\n\n" +
					"SDL requires all objects to specify their schema explicitly.\n\n" +
					"Example - Use:\n  CREATE INDEX idx_name ON schema_name.t (...);"},
				{SDLIndexWithoutSchema, 2, "sdl.require-schema-name", "Use:\n  CREATE INDEX i ON schema_name.t (...);"},
			},
		},
		{
			name: "views, sequences and functions",
			sql: "CREATE VIEW v AS SELECT 1;\nCREATE SEQUENCE s;\n" +
				"CREATE FUNCTION f() RETURNS int AS $$ SELECT 1 $$ LANGUAGE sql;\nALTER SEQUENCE s RESTART;",
			want: []sdlMessage{
				{SDLViewWithoutSchema, 1, "sdl.require-schema-name", "  CREATE VIEW schema_name.v AS ...;"},
				{SDLSequenceWithoutSchema, 2, "sdl.require-schema-name", "  CREATE SEQUENCE schema_name.s ...;"},
				{SDLFunctionWithoutSchema, 3, "sdl.require-schema-name", "  CREATE FUNCTION schema_name.f(...) ...;"},
				{SDLAlterSequenceWithoutSchema, 4, "sdl.require-schema-name", "Sequence 's' is altered without explicit schema name."},
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			requireSDLMessages(t, tc.want, CheckSDLStyle(tc.sql))
		})
	}
}

func TestSDLIntegrityMessages(t *testing.T) {
	tests := []struct {
		name string
		sql  string
		want []sdlMessage
	}{
		{
			name: "duplicate table",
			sql:  "CREATE TABLE s.t (a int);\r\nCREATE TABLE s.t (a int);",
			want: []sdlMessage{{SDLDuplicateTable, 2, "Duplicate table name", "Table 's.t' is defined multiple times in the SDL.\n\n" +
				"First definition at line 1\nDuplicate definition at line 2\n\nEach table can only be defined once per schema."}},
		},
		{
			name: "duplicate column",
			sql:  "CREATE TABLE s.t (a int, a int);",
			want: []sdlMessage{{SDLDuplicateColumn, 1, "Duplicate column name", "Column 'a' is defined multiple times in table 's.t'.\n\n" +
				"Each column can only be defined once per table."}},
		},
		{
			name: "duplicate constraints in a schema and in a table",
			sql: "CREATE TABLE s.t (a int, CONSTRAINT k PRIMARY KEY (a));\n" +
				"CREATE TABLE s.u (a int, CONSTRAINT k UNIQUE (a), CONSTRAINT c CHECK (a > 0), CONSTRAINT c CHECK (a < 9));",
			want: []sdlMessage{
				{SDLDuplicateConstraint, 2, "Duplicate constraint name", "Constraint 'k' is defined multiple times in schema 's'.\n\n" +
					"First definition: PRIMARY KEY on table 't' (line 1)\nDuplicate definition: UNIQUE on table 'u' (line 2)\n\n" +
					"PostgreSQL requires PRIMARY KEY and UNIQUE constraint names to be unique within a schema.\n" +
					"Use different names or let PostgreSQL generate unique names automatically."},
				{SDLDuplicateConstraint, 2, "Duplicate constraint name", "Constraint 'c' is defined multiple times in table 's'.\n\n" +
					"First definition: CHECK on table 'u' (line 2)\nDuplicate definition: CHECK on table 'u' (line 2)\n\n" +
					"PostgreSQL requires CHECK and FOREIGN KEY constraint names to be unique within a table."},
			},
		},
		{
			name: "duplicate index",
			sql:  "CREATE INDEX i ON s.t (a);\nCREATE INDEX i ON s.u (a);",
			want: []sdlMessage{{SDLDuplicateIndex, 2, "Duplicate index name", "Index 's.i' is defined multiple times in the SDL.\n\n" +
				"First definition at line 1\nDuplicate definition at line 2\n\nEach index name must be unique within a schema."}},
		},
		{
			name: "multiple primary keys",
			sql:  "CREATE TABLE s.t (\n a int,\n PRIMARY KEY (a),\n CONSTRAINT p2 PRIMARY KEY (a)\n);",
			want: []sdlMessage{{SDLMultiplePrimaryKeys, 4, "Multiple primary keys defined", "Table 's.t' has multiple PRIMARY KEY constraints defined.\n\n" +
				"Found 2 primary key constraints:\n  1. <unnamed> at line 3\n  2. p2 at line 4\n\n" +
				"A table can only have one PRIMARY KEY constraint.\n" +
				"If you need to enforce uniqueness on multiple column combinations, use UNIQUE constraints instead."}},
		},
		{
			name: "foreign key to a missing table",
			sql:  "CREATE TABLE s.t (a int, FOREIGN KEY (a) REFERENCES s.missing(id));",
			want: []sdlMessage{{SDLForeignKeyTableNotFound, 1, "Foreign key references non-existent table",
				"Foreign key constraint '<unnamed>' on table 's.t' references table 's.missing' which does not exist in any SDL file.\n\n" +
					"Foreign key columns: a\n\nMake sure the referenced table is defined in one of the SDL files."}},
		},
		{
			name: "foreign key to a missing column",
			sql:  "CREATE TABLE s.p (x int, y int);\nCREATE TABLE s.t (a int, CONSTRAINT fk FOREIGN KEY (a) REFERENCES s.p(id));",
			want: []sdlMessage{{SDLForeignKeyColumnNotFound, 2, "Foreign key references non-existent column",
				"Foreign key constraint 'fk' on table 's.t' references column 'id' in table 's.p', but this column does not exist.\n\n" +
					"Foreign key definition:\n  Source column: s.t.a\n  Referenced column: s.p.id (DOES NOT EXIST)\n\n" +
					"Available columns in 's.p': x, y"}},
		},
		{
			name: "view on a missing table",
			sql:  "\n\nCREATE VIEW s.v AS SELECT * FROM s.missing;",
			want: []sdlMessage{{SDLViewDependencyNotFound, 3, "View references non-existent table or view",
				"View 's.v' (line 3) references table or view 's.missing' which does not exist in any SDL file.\n\n" +
					"Views must reference tables or views that are defined in the SDL project.\n\n" +
					"Fix: Define table or view 's.missing' in one of the SDL files, or remove the view if the object is external."}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			requireSDLMessages(t, tc.want, CheckSDLIntegrity([]analysis.SDLFile{{Path: "f.sql", Text: tc.sql}})["f.sql"])
		})
	}

	t.Run("duplicates across files", func(t *testing.T) {
		const text = "CREATE TABLE s.t (a int, CONSTRAINT k UNIQUE (a));\nCREATE INDEX i ON s.t (a);\nCREATE VIEW s.v AS SELECT 1;"
		got := CheckSDLIntegrity([]analysis.SDLFile{{Path: "a.sql", Text: text}, {Path: "b.sql", Text: "-- é\r" + text}})
		requireSDLMessages(t, []sdlMessage{
			{SDLDuplicateTableAcrossFiles, 2, "Duplicate table name across files", "Table 's.t' is defined in multiple SDL files.\n\n" +
				"First definition: a.sql (line 1)\nDuplicate definition: b.sql (line 2)\n\n" +
				"Each table must be defined in exactly one file in the SDL project."},
			{SDLDuplicateIndexAcrossFiles, 3, "Duplicate index name across files", "First definition: a.sql (line 2)\nDuplicate definition: b.sql (line 3)"},
			{SDLDuplicateViewAcrossFiles, 4, "Duplicate view name across files", "Each view must be defined in exactly one file in the SDL project."},
			{SDLDuplicateConstraintAcrossFiles, 2, "Duplicate constraint name across files", "Constraint 'k' in schema 's' is defined in multiple SDL files.\n\n" +
				"First definition: UNIQUE on table 't' in a.sql (line 1)\nDuplicate definition: UNIQUE on table 't' in b.sql (line 2)\n\n" +
				"PostgreSQL requires PRIMARY KEY and UNIQUE constraint names to be unique within a schema.\n" +
				"Each constraint must be defined in exactly one file in the SDL project."},
		}, got["b.sql"])
	})
}
