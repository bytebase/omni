package driver

import (
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/snowflakedb/gosnowflake/v2"
	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/snowflake/parser"
)

// TestRefused tells an object the role may not read from a read that failed.
func TestRefused(t *testing.T) {
	answer := fmt.Errorf("wrapped: %w", &gosnowflake.SnowflakeError{Number: 2043, SQLState: "02000"})
	require.True(t, refused(answer, notVisible...))
	require.False(t, refused(answer, featureNotSupported))
	require.False(t, refused(errors.New("connection reset"), notVisible...))
	require.False(t, refused(nil, notVisible...))
}

func TestArgumentTypes(t *testing.T) {
	for _, tc := range []struct{ name, arguments, want string }{
		{"F", "F() RETURN NUMBER", "()"},
		{"F", "F(NUMBER, DEFAULT VARCHAR) RETURN TABLE (NUMBER)", "(NUMBER, VARCHAR)"},
		{"P", "P(NUMBER, OUT VARCHAR, OUT NUMBER) RETURN VARCHAR", "(NUMBER, VARCHAR, NUMBER)"},
		{"f (n", `f (n(DEFAULT VECTOR(FLOAT, 3), D."mixed Case"."my type") RETURN NUMBER`, `(VECTOR(FLOAT, 3), D."mixed Case"."my type")`},
		{"F", `F(D.S."t)", DEFAULT NUMBER) RETURN NUMBER`, `(D.S."t)", NUMBER)`},
		{"F", `F(DEFAULT D.S."t(, DEFAULT ""q", NUMBER) RETURN NUMBER`, `(D.S."t(, DEFAULT ""q", NUMBER)`},
	} {
		require.Equal(t, tc.want, argumentTypes(tc.name, tc.arguments))
	}
}

func TestStageProperties(t *testing.T) {
	property := func(parent, name, kind, value, standard string) row {
		return row{"parent_property": parent, "property": name, "property_type": kind, "property_value": value, "property_default": standard}
	}
	var resource stageResource
	require.NoError(t, json.Unmarshal([]byte(`{"file_format":{"null_if":["","x'y","a, \\"]},"directory_table":{"aws_sns_topic":"arn:aws:sns:r:1:t"}}`), &resource))
	require.Equal(t, []string{
		"URL='s3://b/'", `STORAGE_INTEGRATION="my int"`, "DIRECTORY=(AUTO_REFRESH=TRUE ENABLE=TRUE AWS_SNS_TOPIC='arn:aws:sns:r:1:t')",
		`FILE_FORMAT=(FIELD_DELIMITER='\t' NULL_IF=('', 'x''y', 'a, \\') SKIP_HEADER=2)`, "COPY_OPTIONS=(ON_ERROR='CONTINUE')", "COMMENT='c'",
	}, stageProperties(row{"schema_name": "S", "url": "s3://b/", "storage_integration": "my int", "type": "EXTERNAL", "comment": "c"}, []row{
		property("STAGE_FILE_FORMAT", "FIELD_DELIMITER", "String", `\t`, ","),
		property("STAGE_FILE_FORMAT", "NULL_IF", "List", `[, x'y, a, \\]`, `[\N]`),
		property("STAGE_FILE_FORMAT", "SKIP_HEADER", "Integer", "2", "0"),
		property("STAGE_FILE_FORMAT", "TRIM_SPACE", "Boolean", "false", "false"),
		property("STAGE_COPY_OPTIONS", "ON_ERROR", "String", "CONTINUE", "ABORT_STATEMENT"),
		property("DIRECTORY", "AUTO_REFRESH", "Boolean", "true", "false"),
		property("DIRECTORY", "ENABLE", "Boolean", "true", "false"),
		property("DIRECTORY", "LAST_REFRESHED_ON", "String", "2026-12-29", ""),
	}, resource))
}

func TestPipeClauses(t *testing.T) {
	for _, tc := range []struct {
		row  row
		want []string
	}{
		{row{}, []string{"AS copy"}},
		{row{"notification_channel": "arn:aws:sqs:r:1:q"}, []string{"AUTO_INGEST=TRUE", "AS copy"}},
		{row{"notification_channel": "arn:aws-cn:sns:r:1:t"}, []string{"AUTO_INGEST=TRUE", "AWS_SNS_TOPIC='arn:aws-cn:sns:r:1:t'", "AS copy"}},
		{row{"notification_channel": "arn:aws:sns:r:1:t", "integration": "I"}, []string{"AUTO_INGEST=TRUE", "INTEGRATION='I'", "AS copy"}},
	} {
		tc.row["definition"] = "copy"
		require.Equal(t, tc.want, pipeClauses(tc.row))
	}
}

// TestSetPolicy holds what a policy's references become to the parser, as a
// Standard Edition account creates no policy to set.
func TestSetPolicy(t *testing.T) {
	references := func(column, arguments string) row {
		return row{"policy_db": "GOV", "policy_schema": "s", "policy_name": "P", "ref_column_name": column, "ref_arg_column_names": arguments}
	}
	for _, tc := range []struct {
		kind int
		row  row
		want string
	}{
		{0, references("A", ""), `SET MASKING POLICY GOV."s".P`},
		{0, references("A", `[ "B", "c d" ]`), `SET MASKING POLICY GOV."s".P USING (A, B, "c d")`},
		{0, references("A", `["A","B"]`), `SET MASKING POLICY GOV."s".P USING (A, B)`},
		{1, references("A", ""), `SET PROJECTION POLICY GOV."s".P`},
		{2, references("", `[ "A", "B" ]`), `ADD ROW ACCESS POLICY GOV."s".P ON (A, B)`},
		{3, references("", ""), `SET AGGREGATION POLICY GOV."s".P`},
	} {
		got, err := setPolicy(setPolicies[tc.kind].set, setPolicies[tc.kind].columns, tc.row)
		require.NoError(t, err)
		require.Equal(t, tc.want, got)
		alter := "ALTER TABLE T "
		if tc.row["ref_column_name"] != "" {
			alter += "MODIFY COLUMN A "
		}
		_, err = parser.Parse(alter + got)
		require.NoError(t, err)
	}
}

// TestAttachPolicy sets policies on a table and on a tag of the same name.
func TestAttachPolicy(t *testing.T) {
	var table, tag []string
	key := tableKey{schema: "S", table: "PII"}
	relations := map[tableKey]target{key: {alters: &table}}
	tags := map[tableKey]target{key: {alters: &tag}}
	s := &databaseSync{Driver: &Driver{databaseName: "D"}}
	for domain, policy := range map[string]string{"TABLE": "ROWS", "TAG": "MASK"} {
		require.NoError(t, s.attachPolicy(relations, tags, "SET", "", row{
			"ref_database_name": "D", "ref_schema_name": "S", "ref_entity_name": "PII", "ref_entity_domain": domain,
			"policy_db": "D", "policy_schema": "S", "policy_name": policy,
		}))
	}
	require.Equal(t, []string{`SET D.S."ROWS"`}, table)
	require.Equal(t, []string{"SET D.S.MASK"}, tag)
}

func TestMaskingColumns(t *testing.T) {
	want := map[string][]string{"EMAIL": {"EMAIL", "v s"}}
	for _, stmt := range []string{
		`create or replace TABLE D.S.T (EMAIL VARCHAR(10) WITH MASKING POLICY D.S.P USING (EMAIL, "v s"), "v s" VARCHAR(10), A INT WITH MASKING POLICY D.S.Q);`,
		`create or replace view D.S.V(EMAIL WITH MASKING POLICY D.S.P USING (EMAIL, "v s"), "v s", A WITH MASKING POLICY D.S.Q) as select * from D.S.T;`,
		`create or replace materialized view D.S.V(EMAIL WITH MASKING POLICY D.S.P USING (EMAIL, "v s"), "v s") as select EMAIL, "v s" from D.S.T;`,
	} {
		require.Equal(t, want, maskingColumns(stmt), stmt)
	}
	require.Empty(t, maskingColumns("create or replace TABLE D.S.T (EMAIL VARCHAR(10) WITH MASKING POLICY #UNKNOWN_POLICY);"))
	require.Empty(t, maskingColumns(""))
}

func TestCheckConstraints(t *testing.T) {
	checks, ok := checkConstraints("create or replace TABLE D.S.T (\n\tA NUMBER(38,0),\n\tcheck (B<10),\n\tconstraint \"o d\" check ((A IN (1,2)) AND ')' <> ('it''s'))\n);")
	require.True(t, ok)
	require.Len(t, checks, 2)
	require.Equal(t, []string{"", "B<10", "o d", "(A IN (1,2)) AND ')' <> ('it''s')"}, []string{checks[0].Name, checks[0].Expression, checks[1].Name, checks[1].Expression})
	_, ok = checkConstraints("")
	require.False(t, ok)
}

func TestShownType(t *testing.T) {
	for _, tc := range []struct{ shown, want string }{
		{`{"type":"ARRAY","nullable":true}`, "ARRAY"},
		{`{"type":"ARRAY","elementType":{"type":"FIXED","precision":5,"scale":2,"nullable":false}}`, "ARRAY(NUMBER(5,2) NOT NULL)"},
		{`{"type":"ARRAY","elementType":{"type":"TEXT","length":5,"nullable":true,"udtName":"D.\"s\".T"}}`, `ARRAY(D."s".T)`},
		{`{"type":"MAP","keyType":{"type":"TEXT","length":9,"nullable":false},"valueType":{"type":"TIMESTAMP_TZ","precision":0,"scale":3,"nullable":true}}`, "MAP(VARCHAR(9), TIMESTAMP_TZ(3))"},
		{`{"type":"OBJECT","fields":[{"fieldName":"a b","fieldType":{"type":"REAL","nullable":true}},{"fieldName":"X","fieldType":{"type":"DATE","nullable":true}}]}`, `OBJECT("a b" FLOAT, X DATE)`},
		{`{"type":"OBJECT","nullable":true,"fields":[]}`, "OBJECT()"},
		{`{"type":"ARRAY","elementType":{"type":"OBJECT","nullable":true}}`, "ARRAY(OBJECT)"},
		{`{"type":"VECTOR","vectorElementType":{"type":"REAL"},"dimension":3}`, "VECTOR(FLOAT, 3)"},
		{`{"type":"BINARY","length":7,"nullable":true}`, "BINARY(7)"},
		{`{"type":"INTERVAL DAY TO SECOND","precision":3,"scale":2}`, "INTERVAL DAY(3) TO SECOND(2)"},
		{`{"type":"INTERVAL YEAR TO MONTH","precision":3}`, "INTERVAL YEAR(3) TO MONTH"},
		{`{"type":"INTERVAL SECOND","precision":4,"scale":1}`, "INTERVAL SECOND(4,1)"},
	} {
		var shown shownType
		require.NoError(t, json.Unmarshal([]byte(tc.shown), &shown))
		require.Equal(t, tc.want, shown.String())
	}
}
