package analysis

import (
	"context"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
)

// functionsCatalog has the tables S.USERS, S.T and PUBLIC.P and functions over
// them, as snowflake/driver's sync stores them.
func functionsCatalog() analysis.Catalog {
	table := func(name string, columns ...string) *metadata.TableMetadata {
		t := &metadata.TableMetadata{Name: name}
		for _, column := range columns {
			t.Columns = append(t.Columns, &metadata.ColumnMetadata{Name: column})
		}
		return t
	}
	function := func(name, head, body string) *metadata.FunctionMetadata {
		return &metadata.FunctionMetadata{Name: name, Definition: "CREATE OR REPLACE FUNCTION DB.S." + name + head + "\nLANGUAGE " + body + ";"}
	}
	database := &metadata.DatabaseSchemaMetadata{Name: "DB", Schemas: []*metadata.SchemaMetadata{
		{
			Name:   "S",
			Tables: []*metadata.TableMetadata{table("USERS", "ID", "SSN", "BOSS"), table("T", "ID", "V")},
			Views: []*metadata.ViewMetadata{{
				Name: "W", Columns: []*metadata.ColumnMetadata{{Name: "ID"}, {Name: "S"}}, Definition: "SELECT ID, SSN_OF(ID) AS S FROM T",
			}},
			Functions: []*metadata.FunctionMetadata{
				function("SSN_OF", `("P" NUMBER(38,0)) RETURNS VARCHAR`, "SQL AS 'SELECT MAX(SSN) FROM USERS WHERE ID = P'"),
				function("LAST4", `("P" NUMBER(38,0)) RETURNS VARCHAR`, "SQL AS 'RIGHT(SSN_OF(P), 4) || ''x'''"),
				function("TWICE", `("P" NUMBER(38,0)) RETURNS NUMBER(38,0)`, "SQL AS 'P * 2'"),
				function("SHADOW", `("SSN" VARCHAR) RETURNS VARCHAR`, "SQL AS 'SELECT MAX(SSN) || MAX(USERS.BOSS) FROM USERS'"),
				function("TOTAL", `() RETURNS NUMBER(38,0)`, "SQL AS 'SELECT COUNT(ID) FROM USERS WHERE BOSS > 0'"),
				function("ROWS_OF", `("P" NUMBER(38,0)) RETURNS TABLE ("I" NUMBER(38,0), "S" VARCHAR, "Q" NUMBER(38,0))`, "SQL AS 'SELECT ID, SSN, P FROM USERS WHERE BOSS = P'"),
				function("ALL_ROWS", `() RETURNS TABLE ("I" NUMBER(38,0))`, "SQL AS 'SELECT ID FROM USERS WHERE BOSS > 0'"),
				function("JS", `("P" VARCHAR) RETURNS VARCHAR`, "JAVASCRIPT AS 'return P;'"),
				function("JS_ROWS", `("P" VARCHAR) RETURNS TABLE ("C" VARCHAR)`, "JAVASCRIPT AS '{processRow: function (r, w) {}}'"),
				function("BLOCK", `("P" NUMBER(38,0)) RETURNS VARCHAR`, "SQL AS 'BEGIN RETURN P::VARCHAR; END'"),
				function("PICK", `("P" NUMBER(38,0)) RETURNS VARCHAR`, "SQL AS 'SELECT MAX(SSN) FROM USERS'"),
				function("PICK", `("P" VARCHAR) RETURNS VARCHAR`, "SQL AS 'PICK(1) || (SELECT MAX(BOSS) FROM USERS)'"),
				function("PICK", `("P" VARCHAR, "Q" VARCHAR DEFAULT 'x', "R" VARCHAR DEFAULT 'x') RETURNS VARCHAR`, "SQL AS 'P'"),
				function("UPPER", `("P" VARCHAR) RETURNS VARCHAR`, "SQL AS 'SELECT MAX(SSN) FROM USERS'"),
				function("FIRST", `("P" VARCHAR) RETURNS VARCHAR`, "SQL AS 'SELECT MAX(SSN) FROM USERS'"),
				function("PING", `() RETURNS NUMBER(38,0)`, "SQL AS 'PONG()'"),
				function("PONG", `() RETURNS NUMBER(38,0)`, "SQL AS 'PING()'"),
				function("BROKEN", `() RETURNS NUMBER(38,0)`, "SQL AS 'SELECT GONE FROM USERS'"),
				function("DROPPED", `() RETURNS NUMBER(38,0)`, "SQL AS 'SELECT 1 FROM NOWHERE'"),
				{Name: "SECRET", Signature: "SECRET(NUMBER)", Definition: "-- Snowflake does not state the definition of it"},
				{Name: "MIXED", Signature: "MIXED(NUMBER, TABLE(NUMBER, VARCHAR))"},
				function("MIXED", `("P" VARCHAR, "Q" VARCHAR, "R" VARCHAR) RETURNS VARCHAR`, "SQL AS 'SELECT MAX(SSN) FROM USERS'"),
			},
			Procedures: []*metadata.ProcedureMetadata{{Name: "PROC", Definition: "CREATE PROCEDURE DB.S.PROC() RETURNS TABLE () LANGUAGE SQL AS 'BEGIN END'"}},
		},
		{
			Name:   "PUBLIC",
			Tables: []*metadata.TableMetadata{table("P", "K")},
			Functions: []*metadata.FunctionMetadata{
				function("KEYS", `() RETURNS NUMBER(38,0)`, "SQL AS 'SELECT MAX(K) FROM P'"),
			},
		},
	}}
	return analysis.Catalog{
		ListDatabaseNames: func(context.Context) ([]string, error) { return []string{"DB"}, nil },
		GetDatabase: func(context.Context, string) (*analysis.Database, error) {
			return &analysis.Database{Name: "DB", Metadata: database, ObjectCaseSensitive: true}, nil
		},
	}
}

func functionsSpan(t *testing.T, sql string) *analysis.ResolvedSpan {
	t.Helper()
	spans, err := Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{DefaultDatabase: "DB", DefaultSchema: "S", Catalog: functionsCatalog()}, []analysis.QuerySpanStatement{{Text: sql}})
	require.NoError(t, err, sql)
	return spans[0]
}

// TestQuerySpanFunctions holds the span of a call to what the function reads. An
// account answered how each name resolves: a parameter goes before a column, a
// built-in function before one of a user, and a name in a body is in the
// function's schema, or in PUBLIC where it is a function's.
func TestQuerySpanFunctions(t *testing.T) {
	for _, tc := range []struct {
		sql        string
		want       []string
		conditions []string
	}{
		{"SELECT SSN_OF(ID) FROM T", []string{"SSN_OF(ID)<-DB.S.T.ID,DB.S.USERS.SSN"}, []string{"DB.S.T.ID", "DB.S.USERS.ID"}},
		{"SELECT DB.S.SSN_OF(P => ID) AS X FROM T", []string{"X<-DB.S.T.ID,DB.S.USERS.SSN"}, []string{"DB.S.T.ID", "DB.S.USERS.ID"}},
		{"SELECT IDENTIFIER('S.SSN_OF')(1) AS X", []string{"X<-DB.S.USERS.SSN"}, []string{"DB.S.USERS.ID"}},
		{"SELECT LAST4(ID) AS X FROM T", []string{"X<-DB.S.T.ID,DB.S.USERS.SSN"}, []string{"DB.S.T.ID", "DB.S.USERS.ID"}},
		{"SELECT TWICE(ID) + 1 AS X FROM T", []string{"X<-DB.S.T.ID"}, nil},
		{"SELECT SSN_OF(TWICE(ID)) AS X FROM T", []string{"X<-DB.S.T.ID,DB.S.USERS.SSN"}, []string{"DB.S.T.ID", "DB.S.USERS.ID"}},
		{"SELECT SHADOW(V) AS X FROM T", []string{"X<-DB.S.T.V,DB.S.USERS.BOSS"}, nil},
		// The caller cannot choose what its condition compares, as with a view.
		{"SELECT TOTAL() AS X", []string{"X<-DB.S.USERS.ID"}, nil},
		{"SELECT KEYS() AS X", []string{"X<-DB.PUBLIC.P.K"}, nil},
		{"SELECT S FROM W", []string{"S<-DB.S.T.ID,DB.S.USERS.SSN,DB.S.W.S"}, nil},
		// It reads no table in another language or in Snowflake Scripting.
		{"SELECT JS(V) AS X, BLOCK(ID) AS Y FROM T", []string{"X<-DB.S.T.V", "Y<-DB.S.T.ID"}, nil},
		// The type of an argument chooses the overload, so each that takes as
		// many counts.
		{"SELECT PICK(V) AS X FROM T", []string{"X<-DB.S.T.V,DB.S.USERS.BOSS,DB.S.USERS.SSN"}, nil},
		{"SELECT PICK(V, V) AS X FROM T", []string{"X<-DB.S.T.V"}, nil},
		// An overload whose definition is hidden takes no more than two.
		{"SELECT MIXED(V, V, V) AS X FROM T", []string{"X<-DB.S.T.V,DB.S.USERS.SSN"}, nil},
		{`SELECT UPPER(V) AS X, "UPPER"(V) AS Y, S.UPPER(V) AS Z FROM T`, []string{"X<-DB.S.T.V", "Y<-DB.S.T.V", "Z<-DB.S.T.V,DB.S.USERS.SSN"}, nil},
		{"SELECT FIRST(V) AS X FROM T", []string{"X<-DB.S.T.V,DB.S.USERS.SSN"}, nil},
		{"SELECT BITCOUNT(ID) AS X, SYSTEM$STAGE_PIPE_STATUS(V) AS Y FROM T", []string{"X<-DB.S.T.ID", "Y<-DB.S.T.V"}, nil},
		{"SELECT SNOWFLAKE.CORTEX.SENTIMENT(V) AS X FROM T", []string{"X<-DB.S.T.V"}, nil},
		{"SELECT TRANSFORM(V, X -> SSN_OF(X + ID)) AS X FROM T", []string{"X<-DB.S.T.ID,DB.S.T.V,DB.S.USERS.SSN"}, []string{"DB.S.T.ID", "DB.S.USERS.ID"}},
		// In a condition.
		{"SELECT V FROM T WHERE SSN_OF(1) = V", []string{"V<-DB.S.T.V plain"}, []string{"DB.S.T.V", "DB.S.USERS.ID", "DB.S.USERS.SSN"}},
		{"SELECT T.V FROM T JOIN USERS U ON TOTAL() = T.ID", []string{"V<-DB.S.T.V plain"}, []string{"DB.S.T.ID", "DB.S.USERS.ID"}},
		// In FROM.
		{"SELECT * FROM TABLE(ROWS_OF(1))", []string{"I<-DB.S.USERS.ID plain", "S<-DB.S.USERS.SSN plain", "Q<-"}, []string{"DB.S.USERS.BOSS"}},
		{"SELECT T.V, R.S, R2.Q FROM T, TABLE(ROWS_OF(T.ID)) R, LATERAL S.ROWS_OF(T.ID) R2", []string{"V<-DB.S.T.V plain", "S<-DB.S.USERS.SSN plain", "Q<-DB.S.T.ID"}, []string{"DB.S.T.ID", "DB.S.USERS.BOSS"}},
		{"SELECT ALL_ROWS.I FROM TABLE(ALL_ROWS())", []string{"I<-DB.S.USERS.ID plain"}, nil},
		{"SELECT C FROM T, TABLE(JS_ROWS(V) OVER (PARTITION BY ID))", []string{"C<-DB.S.T.ID,DB.S.T.V"}, []string{"DB.S.T.ID", "DB.S.T.V"}},
	} {
		span := functionsSpan(t, tc.sql)
		require.NoError(t, span.LookupFailure(), tc.sql)
		require.Nil(t, span.FunctionNotSupportedError, tc.sql)
		require.Equal(t, tc.want, render(span), tc.sql)
		var conditions []string
		for c := range span.PredicateColumns {
			conditions = append(conditions, c.String())
		}
		slices.Sort(conditions)
		require.Equal(t, tc.conditions, conditions, tc.sql)
	}
}

func TestParameterCount(t *testing.T) {
	for signature, want := range map[string]int{
		"F()": 0, "F(NUMBER)": 1, "F(NUMBER, VARCHAR)": 2, "F(TABLE(NUMBER, VARCHAR), OBJECT(\"a,b\" NUMBER))": 2, "": -1, "F": -1,
	} {
		require.Equal(t, want, parameterCount("F", signature), signature)
	}
	require.Equal(t, 1, parameterCount("a(b, c", "a(b, c(NUMBER)"))
}

// TestQuerySpanUntracedFunctions holds a call of a function whose reads are not
// known to an error, wherever it is.
func TestQuerySpanUntracedFunctions(t *testing.T) {
	for _, sql := range []string{
		"SELECT SECRET(ID) FROM T",
		"SELECT SECRET() FROM T",
		"SELECT MIXED(V, V) FROM T",
		"SELECT ID FROM T WHERE SECRET(ID) = 1",
		"SELECT ID FROM T WHERE ID IN (SELECT SECRET(ID) FROM USERS)",
		"SELECT ID FROM T WHERE ID IN (SELECT NOPE FROM USERS WHERE SECRET(ID) = 1)",
		"SELECT NOT_SYNCED(ID) FROM T",
		"SELECT PING()",
		"SELECT BROKEN()",
		"SELECT * FROM TABLE(PROC())",
		"SELECT * FROM TABLE(NOT_SYNCED())",
		"SELECT IDENTIFIER($F)(ID) FROM T",
	} {
		span := functionsSpan(t, sql)
		require.NotNil(t, span.FunctionNotSupportedError, sql)
		require.Empty(t, span.Results, sql)
	}
	// A system view beside one is no reason to trace nothing.
	for _, sql := range []string{
		"SELECT SSN_OF(1) FROM INFORMATION_SCHEMA.TABLES",
		"SELECT * FROM INFORMATION_SCHEMA.TABLES, TABLE(ROWS_OF(1))",
	} {
		_, err := Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{DefaultDatabase: "DB", DefaultSchema: "S", Catalog: functionsCatalog()}, []analysis.QuerySpanStatement{{Text: sql}})
		require.ErrorIs(t, err, analysis.ErrMixUserSystemTables, sql)
	}
	require.Equal(t, analysis.SelectInfoSchema, functionsSpan(t, "SELECT UPPER(TABLE_NAME) FROM INFORMATION_SCHEMA.TABLES, TABLE(INFORMATION_SCHEMA.QUERY_HISTORY())").Type)
	// Bytebase syncs the database again for these.
	for sql, want := range map[string]string{
		"SELECT DB.S.NOT_SYNCED(ID) FROM T": "resource not found: database: DB, schema: S, function: NOT_SYNCED",
		"SELECT S.SECRET(ID, ID) FROM T":    "resource not found: database: DB, schema: S, function: SECRET",
		"SELECT S.SSN_OF(ID, ID) FROM T":    "resource not found: database: DB, schema: S, function: SSN_OF",
		"SELECT DROPPED()":                  "resource not found: database: DB, schema: S, table: NOWHERE",
	} {
		span := functionsSpan(t, sql)
		require.NotNil(t, span.NotFoundError, sql)
		require.EqualError(t, span.NotFoundError, want, sql)
	}
}
