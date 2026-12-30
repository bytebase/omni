package parser

import (
	"slices"
	"testing"

	"github.com/bytebase/omni/snowflake/ast"
)

func requireStmt[T ast.Node](t *testing.T, sql string) T {
	t.Helper()
	stmt, ok := mustParseOne(t, sql).(T)
	if !ok {
		t.Fatalf("ParseStrict(%q): got another statement", sql)
	}
	return stmt
}

func requireParseErrors(t *testing.T, sqls ...string) {
	t.Helper()
	for _, sql := range sqls {
		mustNotParse(t, sql)
	}
}

// alterActions returns what an ALTER of any table or view does.
func alterActions(t *testing.T, sql string) []*ast.AlterTableAction {
	t.Helper()
	switch stmt := mustParseOne(t, sql).(type) {
	case *ast.AlterTableStmt:
		return stmt.Actions
	case *ast.AlterDynamicTableStmt:
		return stmt.Actions
	case *ast.AlterExternalTableStmt:
		return stmt.Actions
	case *ast.AlterViewStmt:
		return stmt.Actions
	case *ast.AlterMaterializedViewStmt:
		return stmt.Actions
	default:
		t.Fatalf("%q: got %T", sql, stmt)
		return nil
	}
}

// The only action of an ALTER.
func alterAction(t *testing.T, sql string) *ast.AlterTableAction {
	t.Helper()
	actions := alterActions(t, sql)
	if len(actions) != 1 {
		t.Fatalf("%q: %d actions, want 1", sql, len(actions))
	}
	return actions[0]
}

// What each ALTER here does, and that it is accepted, is a Snowflake account's
// answer, as is every refusal in TestAlterTable_Refused.
func TestAlterTable_Kinds(t *testing.T) {
	for _, c := range []struct {
		sql  string
		kind ast.AlterTableActionKind
	}{
		{"ALTER TABLE a RENAME TO b", ast.AlterTableRename},
		{"ALTER EXTERNAL TABLE a RENAME TO b", ast.AlterTableRename},
		{"ALTER VIEW IF EXISTS a RENAME TO b.c", ast.AlterTableRename},
		{"ALTER ICEBERG TABLE a SWAP WITH b", ast.AlterTableSwapWith},
		{"ALTER TABLE a ADD COLUMN IF NOT EXISTS b INT", ast.AlterTableAddColumn},
		{"ALTER TABLE a ADD b INT, COLUMN c INT AS (b + 1)", ast.AlterTableAddColumn},
		{"ALTER TABLE a ADD (COLUMN b INT, IF NOT EXISTS c INT)", ast.AlterTableAddColumn},
		{"ALTER TABLE a ADD index INT", ast.AlterTableAddColumn},
		{"ALTER ICEBERG TABLE a ADD partition INT", ast.AlterTableAddColumn},
		{"ALTER INTERACTIVE TABLE a ADD b INT", ast.AlterTableAddColumn},
		{"ALTER TABLE a DROP COLUMN IF EXISTS b, c RESTRICT", ast.AlterTableDropColumn},
		{"ALTER TABLE a DROP (b, COLUMN c) CASCADE", ast.AlterTableDropColumn},
		{"ALTER TABLE a DROP search", ast.AlterTableDropColumn},
		{"ALTER TABLE a DROP clustering", ast.AlterTableDropColumn},
		{"ALTER TABLE a DROP primary, storage, data", ast.AlterTableDropColumn},
		{"ALTER ICEBERG TABLE a DROP version_tag", ast.AlterTableDropColumn},
		{"ALTER ICEBERG TABLE a DROP version_tag, c", ast.AlterTableDropColumn},
		{"ALTER TABLE a RENAME COLUMN IF EXISTS b TO c", ast.AlterTableRenameColumn},
		{"ALTER TABLE a ADD INDEX i (b, c) COMMENT 'c'", ast.AlterTableAddIndex},
		{"ALTER TABLE a ADD PRIMARY KEY (b)", ast.AlterTableAddConstraint},
		{"ALTER VIEW a ADD CONSTRAINT x UNIQUE (b)", ast.AlterTableAddConstraint},
		{"ALTER TABLE a ADD CONSTRAINT x FOREIGN KEY (b) REFERENCES c (d) ON DELETE CASCADE", ast.AlterTableAddConstraint},
		{"ALTER TABLE a ADD CHECK (b > 0)", ast.AlterTableAddConstraint},
		{"ALTER TABLE a DROP PRIMARY KEY", ast.AlterTableDropConstraint},
		{"ALTER TABLE a DROP UNIQUE (b) CASCADE", ast.AlterTableDropConstraint},
		{"ALTER TABLE a DROP FOREIGN KEY (b)", ast.AlterTableDropConstraint},
		{"ALTER DYNAMIC TABLE a DROP CONSTRAINT x RESTRICT", ast.AlterTableDropConstraint},
		{"ALTER TABLE a RENAME CONSTRAINT x TO y", ast.AlterTableRenameConstraint},
		{"ALTER TABLE a MODIFY PRIMARY KEY RELY", ast.AlterTableAlterConstraint},
		{"ALTER VIEW a ALTER UNIQUE (b) NOT ENFORCED NORELY COMMENT 'c'", ast.AlterTableAlterConstraint},
		{"ALTER TABLE a MODIFY primary INT", ast.AlterTableAlterColumn},
		{"ALTER TABLE a CLUSTER BY LINEAR (b, c)", ast.AlterTableClusterBy},
		{"ALTER MATERIALIZED VIEW a DROP CLUSTERING KEY", ast.AlterTableDropClusterKey},
		{"ALTER TABLE a RECLUSTER MAX_SIZE = 1 WHERE b > 1", ast.AlterTableRecluster},
		{"ALTER DYNAMIC TABLE a SUSPEND RECLUSTER", ast.AlterTableSuspendRecluster},
		{"ALTER TABLE a RESUME RECLUSTER", ast.AlterTableResumeRecluster},
		{"ALTER DYNAMIC TABLE a SUSPEND", ast.AlterTableSuspend},
		{"ALTER MATERIALIZED VIEW a RESUME", ast.AlterTableResume},
		{"ALTER TABLE a SET z = 1, y = 2 x = 3", ast.AlterTableSet},
		{"ALTER TABLE a SET TAG = 1", ast.AlterTableSet},
		{"ALTER TABLE a SET CONTACT steward = b, support = c.d", ast.AlterTableSet},
		{"ALTER EVENT TABLE a SET z = 1", ast.AlterTableSet},
		{"ALTER TABLE a UNSET z, TAG", ast.AlterTableUnset},
		{"ALTER VIEW a UNSET CONTACT steward, support", ast.AlterTableUnset},
		{"ALTER TABLE a UNSET DCM PROJECT", ast.AlterTableUnset},
		{"ALTER VIEW a SET SECURE", ast.AlterTableSetSecure},
		{"ALTER MATERIALIZED VIEW a UNSET SECURE", ast.AlterTableUnsetSecure},
		{"ALTER TABLE a SET TAG b.t = 'v', u = 1", ast.AlterTableSetTag},
		{"ALTER DYNAMIC TABLE a UNSET TAG t, u", ast.AlterTableUnsetTag},
		{"ALTER TABLE a ADD ROW ACCESS POLICY p ON ()", ast.AlterTableAddRowAccessPolicy},
		{"ALTER VIEW a DROP ROW ACCESS POLICY p", ast.AlterTableDropRowAccessPolicy},
		{"ALTER TABLE a DROP ALL ROW ACCESS POLICIES", ast.AlterTableDropAllRowAccessPolicies},
		{"ALTER TABLE a SET AGGREGATION POLICY p ENTITY KEY (b) FORCE", ast.AlterTableSetAggregationPolicy},
		{"ALTER VIEW a UNSET AGGREGATION POLICY", ast.AlterTableUnsetAggregationPolicy},
		{"ALTER TABLE a ADD STORAGE LIFECYCLE POLICY p ON (b)", ast.AlterTableAddStorageLifecyclePolicy},
		{"ALTER INTERACTIVE TABLE a DROP STORAGE LIFECYCLE POLICY", ast.AlterTableDropStorageLifecyclePolicy},
		{"ALTER TABLE a ALTER b SET MASKING POLICY p USING (b, c) FORCE", ast.AlterTableSetMaskingPolicy},
		{"ALTER VIEW a MODIFY COLUMN b UNSET MASKING POLICY", ast.AlterTableUnsetMaskingPolicy},
		{"ALTER TABLE a ALTER b SET PROJECTION POLICY p FORCE", ast.AlterTableSetProjectionPolicy},
		{"ALTER TABLE a ALTER b UNSET PROJECTION POLICY", ast.AlterTableUnsetProjectionPolicy},
		{"ALTER TABLE a ALTER b SET TAG t = 'v', u = 'w'", ast.AlterTableSetColumnTag},
		{"ALTER VIEW a ALTER COLUMN b UNSET TAG t, u", ast.AlterTableUnsetColumnTag},
		{"ALTER TABLE a ADD SEARCH OPTIMIZATION", ast.AlterTableAddSearchOpt},
		{"ALTER TABLE a DROP SEARCH OPTIMIZATION ON b, 5", ast.AlterTableDropSearchOpt},
		{"ALTER ICEBERG TABLE a SUSPEND SEARCH OPTIMIZATION", ast.AlterTableSuspendSearchOpt},
		{"ALTER DYNAMIC TABLE a RESUME SEARCH OPTIMIZATION", ast.AlterTableResumeSearchOpt},
		{"ALTER ICEBERG TABLE a REFRESH 'metadata/v2.json'", ast.AlterTableRefresh},
		{"ALTER DYNAMIC TABLE a REFRESH COPY SESSION", ast.AlterTableRefresh},
		{"ALTER EXTERNAL TABLE a REFRESH", ast.AlterTableRefresh},
		{"ALTER EXTERNAL TABLE a ADD FILES ('b', 'c')", ast.AlterTableAddFiles},
		{"ALTER EXTERNAL TABLE a REMOVE FILES ('b')", ast.AlterTableRemoveFiles},
		{"ALTER EXTERNAL TABLE a ADD PARTITION (b = '1', c = 2) LOCATION 'd/e'", ast.AlterTableAddPartition},
		{"ALTER EXTERNAL TABLE a DROP PARTITION LOCATION @s/d", ast.AlterTableDropPartition},
		{"ALTER DYNAMIC TABLE a SET EXECUTE AS USER u USE SECONDARY ROLES r, s", ast.AlterTableSetExecuteAsUser},
		{"ALTER DYNAMIC TABLE a UNSET EXECUTE AS USER", ast.AlterTableUnsetExecuteAsUser},
		{"ALTER DYNAMIC TABLE a SET FROZEN WHERE (b > 1)", ast.AlterTableSetImmutableWhere},
		{"ALTER DYNAMIC TABLE a UNSET IMMUTABLE WHERE", ast.AlterTableUnsetImmutableWhere},
		{"ALTER ICEBERG TABLE a CONVERT TO MANAGED BASE_LOCATION = 'p', z = 1", ast.AlterTableConvertToManaged},
		{"ALTER ICEBERG TABLE a OPTIMIZE (REMOVE_POSITION_DELETES)", ast.AlterTableOptimize},
		{"ALTER ICEBERG TABLE a ADD PARTITION BY (BUCKET(10, c))", ast.AlterTableAddPartitionBy},
		{"ALTER ICEBERG TABLE a DROP PARTITION BY (c)", ast.AlterTableDropPartitionBy},
		{"ALTER ICEBERG TABLE a REPLACE PARTITION BY (DAY(c)) WITH (HOUR(c))", ast.AlterTableReplacePartitionBy},
		{"ALTER ICEBERG TABLE a CREATE VERSION_TAG IF NOT EXISTS v", ast.AlterTableCreateVersionTag},
		{"ALTER ICEBERG TABLE a ALTER VERSION_TAG v AS OF VERSION 3 RETAIN 1 DAYS", ast.AlterTableAlterVersionTag},
		{"ALTER ICEBERG TABLE a ALTER version_tag SET NOT NULL", ast.AlterTableAlterColumn},
		{"ALTER ICEBERG TABLE a REPLACE VERSION_TAG v AS OF TIMESTAMP 3", ast.AlterTableReplaceVersionTag},
		{"ALTER ICEBERG TABLE a DROP VERSION_TAG IF EXISTS v", ast.AlterTableDropVersionTag},
		{"ALTER ICEBERG TABLE a UPGRADE TO ICEBERG VERSION 3", ast.AlterTableUpgradeIcebergVersion},
		// The Standard Edition refuses join policies, which the pages document.
		{"ALTER TABLE a SET JOIN POLICY p FORCE", ast.AlterTableSetJoinPolicy},
		{"ALTER VIEW a SET JOIN POLICY p ALLOWED JOIN KEYS (b, c)", ast.AlterTableSetJoinPolicy},
		{"ALTER VIEW a UNSET JOIN POLICY", ast.AlterTableUnsetJoinPolicy},
	} {
		if got := alterAction(t, c.sql).Kind; got != c.kind {
			t.Errorf("%q: kind %v, want %v", c.sql, got, c.kind)
		}
	}
}

func TestAlterTable_Statement(t *testing.T) {
	const sql = "ALTER ICEBERG TABLE IF EXISTS d.s.a RENAME TO b"
	stmt := requireStmt[*ast.AlterTableStmt](t, sql)
	if !stmt.Iceberg || !stmt.IfExists || stmt.Name.Normalize() != "D.S.A" || stmt.Actions[0].NewName.Normalize() != "B" {
		t.Errorf("stmt = %+v", stmt)
	}
	if got := sql[stmt.Loc.Start:stmt.Loc.End]; got != "ICEBERG TABLE IF EXISTS d.s.a RENAME TO b" {
		t.Errorf("statement text = %q", got)
	}
	if loc := stmt.Actions[0].Loc; sql[loc.Start:loc.End] != "RENAME TO b" {
		t.Errorf("action text = %q", sql[loc.Start:loc.End])
	}
	if stmt := requireStmt[*ast.AlterTableStmt](t, "ALTER EVENT TABLE a SET z = 1"); !stmt.Event {
		t.Errorf("stmt = %+v", stmt)
	}
	if stmt := requireStmt[*ast.AlterDynamicTableStmt](t, "ALTER DYNAMIC TABLE a, b, c REFRESH"); len(stmt.MoreNames) != 2 {
		t.Errorf("stmt = %+v", stmt)
	}
}

func TestAlterTable_Columns(t *testing.T) {
	a := alterAction(t, "ALTER TABLE a ADD COLUMN b NUMBER(3) NOT NULL DEFAULT 1 COMMENT 'c', d INT PRIMARY KEY")
	if len(a.Columns) != 2 || !a.Columns[0].NotNull || a.Columns[0].Default == nil || *a.Columns[0].Comment != "c" || a.Columns[1].InlineConstraint == nil {
		t.Errorf("columns = %+v", a.Columns)
	}
	a = alterAction(t, `ALTER TABLE a DROP COLUMN IF EXISTS b, "c" CASCADE`)
	if !a.IfExists || !a.Cascade || len(a.DropColumnNames) != 2 || !a.DropColumnNames[1].Quoted {
		t.Errorf("action = %+v", a)
	}
	a = alterAction(t, "ALTER TABLE a RENAME COLUMN b TO c")
	if a.OldName.Name != "b" || a.NewColName.Name != "c" {
		t.Errorf("action = %+v", a)
	}

	for change, kind := range map[string]ast.ColumnAlterKind{
		"SET DATA TYPE INT RENAME FIELDS": ast.ColumnAlterSetDataType,
		"TYPE VARCHAR(3) COLLATE 'en'":    ast.ColumnAlterSetDataType,
		"foo":                             ast.ColumnAlterSetDataType,
		"SET DEFAULT 1 + 1":               ast.ColumnAlterSetDefault,
		"DEFAULT s.NEXTVAL":               ast.ColumnAlterSetDefault,
		"DROP DEFAULT":                    ast.ColumnAlterDropDefault,
		"SET NOT NULL":                    ast.ColumnAlterSetNotNull,
		"NOT NULL":                        ast.ColumnAlterSetNotNull,
		"DROP NOT NULL":                   ast.ColumnAlterDropNotNull,
		"COMMENT 'c'":                     ast.ColumnAlterSetComment,
		"UNSET COMMENT":                   ast.ColumnAlterUnsetComment,
		"WRITE DEFAULT 1":                 ast.ColumnAlterSetWriteDefault,
		"DROP WRITE DEFAULT":              ast.ColumnAlterDropWriteDefault,
	} {
		sql := "ALTER TABLE a ALTER b " + change
		if a := alterAction(t, sql); a.Kind != ast.AlterTableAlterColumn || a.ColumnAlters[0].Kind != kind || a.ColumnAlters[0].Column.Name != "b" {
			t.Errorf("%q: action = %+v", sql, a)
		}
	}
	for _, sql := range []string{
		"ALTER TABLE a ALTER b SET NOT NULL, COLUMN c DROP DEFAULT, d INT",
		"ALTER TABLE a MODIFY (b SET NOT NULL, COLUMN c DROP DEFAULT, d INT)",
	} {
		if a := alterAction(t, sql); len(a.ColumnAlters) != 3 || a.Loc.End != len(sql) {
			t.Errorf("%q: action = %+v", sql, a)
		}
	}

	// The policies and the tags of several columns are an action a column.
	for _, sql := range []string{
		"ALTER TABLE a ALTER b SET MASKING POLICY p, c SET MASKING POLICY q",
		"ALTER TABLE a ALTER (b SET MASKING POLICY p, c SET MASKING POLICY q)",
		"ALTER TABLE a ALTER COLUMN b UNSET MASKING POLICY, COLUMN c UNSET MASKING POLICY",
		"ALTER VIEW a ALTER b SET TAG t = 'v', u = 'w', c SET TAG t = 'v'",
		"ALTER TABLE a ALTER COLUMN b UNSET TAG t, u, COLUMN c UNSET TAG t",
		"ALTER DYNAMIC TABLE a ALTER b SET PROJECTION POLICY p, c SET PROJECTION POLICY q",
	} {
		if actions := alterActions(t, sql); len(actions) != 2 || actions[0].Column.Name != "b" || actions[1].Column.Name != "c" || actions[1].Loc.End != len(sql) {
			t.Errorf("%q: %d actions", sql, len(actions))
		}
	}
}

func TestAlterTable_Constraints(t *testing.T) {
	a := alterAction(t, "ALTER TABLE a ADD CONSTRAINT x FOREIGN KEY (b) REFERENCES c (d)")
	if a.Constraint.Name.Name != "x" || a.Constraint.Type != ast.ConstrForeignKey || a.Constraint.References.Table.Normalize() != "C" {
		t.Errorf("constraint = %+v", a.Constraint)
	}
	if a := alterAction(t, "ALTER TABLE a DROP PRIMARY KEY CASCADE"); !a.IsPrimaryKey || !a.Cascade {
		t.Errorf("action = %+v", a)
	}
	if a := alterAction(t, "ALTER TABLE a DROP UNIQUE (b)"); !a.DropUnique || len(a.ConstraintCols) != 1 {
		t.Errorf("action = %+v", a)
	}
	if a := alterAction(t, "ALTER TABLE a DROP CONSTRAINT x"); a.ConstraintName.Name != "x" {
		t.Errorf("action = %+v", a)
	}
	a = alterAction(t, "ALTER TABLE a MODIFY FOREIGN KEY (b) DISABLE NOVALIDATE RELY")
	if a.ConstraintTarget != "FOREIGN KEY" || a.ConstraintProps != "DISABLE NOVALIDATE RELY" {
		t.Errorf("action = %+v", a)
	}
}

func TestAlterTable_PoliciesAndProperties(t *testing.T) {
	a := alterAction(t, "ALTER TABLE a ALTER b SET MASKING POLICY d.p USING (b, c) FORCE")
	if a.PolicyName.Normalize() != "D.P" || len(a.PolicyCols) != 2 || !a.PolicyForce {
		t.Errorf("action = %+v", a)
	}
	a = alterAction(t, "ALTER TABLE a SET AGGREGATION POLICY p ENTITY KEY (b, c)")
	if len(a.PolicyKeys) != 2 || a.PolicyForce {
		t.Errorf("action = %+v", a)
	}
	actions := alterActions(t, "ALTER VIEW a DROP ROW ACCESS POLICY p, ADD ROW ACCESS POLICY q ON (b)")
	if len(actions) != 2 || actions[0].PolicyName.Normalize() != "P" || actions[1].PolicyName.Normalize() != "Q" || len(actions[1].PolicyCols) != 1 {
		t.Errorf("actions = %+v", actions)
	}
	a = alterAction(t, "ALTER TABLE a SET COMMENT = 'c' z = (y = 1)")
	if len(a.Options) != 2 || a.Options[0].Name != "COMMENT" || len(a.Options[1].Group) != 1 {
		t.Errorf("options = %+v", a.Options)
	}
	a = alterAction(t, "ALTER TABLE a UNSET CONTACT steward, support")
	if !slices.Equal(a.UnsetProps, []string{"CONTACT STEWARD", "CONTACT SUPPORT"}) {
		t.Errorf("unset = %q", a.UnsetProps)
	}
	a = alterAction(t, "ALTER DYNAMIC TABLE a SET EXECUTE AS USER u USE SECONDARY ROLES ALL")
	if a.ExecuteAs.User.Name != "u" || a.ExecuteAs.RolesKeyword != "ALL" {
		t.Errorf("execute as = %+v", a.ExecuteAs)
	}
	// ANALYZER '...' is a constant with a type word before it.
	a = alterAction(t, "ALTER TABLE a ADD SEARCH OPTIMIZATION ON EQUALITY(*), FULL_TEXT(b, ANALYZER 'x'), FULL_TEXT(b, ANALYZER => 'x')")
	if len(a.SearchOptOn) != 3 {
		t.Errorf("on = %+v", a.SearchOptOn)
	}
	a = alterAction(t, "ALTER ICEBERG TABLE a CREATE OR REPLACE VERSION_TAG v AS OF VERSION 12 RETAIN 3 HOURS")
	if !a.OrReplace || a.VersionTag.Name != "v" || a.AsOfKind != "VERSION" || a.AsOf == nil || *a.RetainCount != 3 || a.RetainUnit != "HOURS" {
		t.Errorf("action = %+v", a)
	}
}

func TestAlterTable_DataMetricFunctions(t *testing.T) {
	a := alterAction(t, "ALTER TABLE a ADD DATA METRIC FUNCTION m ON (), snowflake.core.f ON (b, c, TABLE (d.r (k))) "+
		"WITHIN GROUP (g) GROUP LIMIT 10 FILTER (b > 0) EXECUTE AS ROLE r EXPECTATION e (value = 0), e2 (value < 5) "+
		"ANOMALY_DETECTION = TRUE, SENSITIVITY = 'LOW'")
	if a.Kind != ast.AlterTableDataMetric || a.DataMetric.Kind != ast.DataMetricAdd || len(a.DataMetric.Functions) != 2 {
		t.Fatalf("action = %+v", a)
	}
	f := a.DataMetric.Functions[1]
	if len(f.Columns) != 2 || f.RefTable.Normalize() != "D.R" || len(f.RefColumns) != 1 || len(f.WithinGroup) != 1 || *f.GroupLimit != 10 ||
		f.Filter == nil || f.ExecuteAs.Name != "r" || len(f.Expectations) != 2 || len(f.Options) != 2 {
		t.Errorf("clause = %+v", f)
	}
	for sql, want := range map[string][]ast.DataMetricModifyKind{
		"SUSPEND, m ON (b) RESUME":                              {ast.DataMetricModifySuspend, ast.DataMetricModifyResume},
		"ADD EXPECTATION e (value > 1), e2 (value < 9)":         {ast.DataMetricModifyAddExpectation},
		"DROP EXPECTATION e, e2, m ON (b) FILTER ()":            {ast.DataMetricModifyDropExpectation, ast.DataMetricModifyFilter},
		"SET SENSITIVITY = 'LOW' DATA_QUALITY_NOTIFICATION = b": {ast.DataMetricModifySet},
		"MODIFY EXPECTATION e (value > 1), m ON (b) FILTER (b)": {ast.DataMetricModifyModifyExpectation, ast.DataMetricModifyFilter},
	} {
		a := alterAction(t, "ALTER TABLE a MODIFY DATA METRIC FUNCTION m ON (b) "+sql)
		var got []ast.DataMetricModifyKind
		for _, f := range a.DataMetric.Functions {
			got = append(got, f.Modify)
		}
		if !slices.Equal(got, want) {
			t.Errorf("%q: changes %v, want %v", sql, got, want)
		}
	}
	if a := alterAction(t, "ALTER TABLE a DROP DATA METRIC FUNCTION m ON (b), n ON ()"); len(a.DataMetric.Functions) != 2 {
		t.Errorf("action = %+v", a)
	}
	if a := alterAction(t, "ALTER TABLE a MODIFY data INT"); a.Kind != ast.AlterTableAlterColumn {
		t.Errorf("action = %+v", a)
	}
}

func TestAlterTable_Refused(t *testing.T) {
	requireParseErrors(t,
		// One ALTER, one action, of a sort its object takes.
		"ALTER TABLE a",
		"ALTER TABLE a ADD b INT, DROP c",
		"ALTER TABLE a SET z = 1, UNSET y",
		"ALTER TABLE a RENAME TO b, SET z = 1",
		"ALTER TABLE a IF EXISTS RENAME TO b",
		"ALTER HYBRID TABLE a RENAME TO b",
		"ALTER TABLE a SUSPEND",
		"ALTER TABLE a REFRESH",
		"ALTER TABLE a UPGRADE TO ICEBERG VERSION 3",
		"ALTER ICEBERG TABLE a RECLUSTER",
		"ALTER EVENT TABLE a RENAME TO b",
		"ALTER EXTERNAL TABLE a ADD COLUMN b INT",
		"ALTER EXTERNAL TABLE a SET TAG t = 'v'",
		"ALTER VIEW a ADD b INT",
		"ALTER VIEW a ALTER b INT",
		"ALTER MATERIALIZED VIEW a ADD PRIMARY KEY (b)",
		"ALTER DYNAMIC TABLE a, b SUSPEND",
		// Columns.
		"ALTER TABLE a ADD b",
		"ALTER TABLE a ADD COLUMN (b INT)",
		"ALTER TABLE a ADD b INT, PRIMARY KEY (b)",
		"ALTER TABLE a ADD CONSTRAINT INT",
		"ALTER TABLE a ADD INDEX i (b) INCLUDE (c)",
		"ALTER TABLE a DROP COLUMN (b)",
		"ALTER TABLE a DROP b CASCADE, c",
		"ALTER TABLE a DROP COLUMN constraint",
		"ALTER TABLE a ALTER b SET TYPE INT",
		"ALTER TABLE a ALTER b NULL",
		"ALTER TABLE a ALTER b SET COMMENT 'c'",
		"ALTER TABLE a ALTER b COMMENT",
		"ALTER TABLE a ALTER b UNSET",
		"ALTER TABLE a ALTER b SET NOT NULL, c SET MASKING POLICY p",
		"ALTER TABLE a ALTER b SET TAG t = 'v', c SET MASKING POLICY p",
		"ALTER TABLE a ALTER (b SET PROJECTION POLICY p)",
		"ALTER TABLE a ALTER b UNSET MASKING POLICY",
		"ALTER TABLE a ALTER b UNSET TAG t",
		"ALTER TABLE a ALTER b SET MASKING POLICY p USING ()",
		// Constraints.
		"ALTER TABLE a DROP PRIMARY KEY (b)",
		"ALTER TABLE a DROP UNIQUE",
		"ALTER TABLE a DROP CONSTRAINT IF EXISTS x",
		"ALTER TABLE a DROP PRIMARY KEY CASCADE RESTRICT",
		"ALTER TABLE a MODIFY PRIMARY KEY",
		"ALTER TABLE a MODIFY PRIMARY KEY (b) RELY",
		"ALTER TABLE a MODIFY CONSTRAINT x VALIDATE",
		"ALTER TABLE a MODIFY COLUMN CONSTRAINT x RELY",
		// Properties, tags and policies.
		"ALTER TABLE a SET",
		"ALTER TABLE a SET z",
		"ALTER TABLE a SET z = 1,",
		"ALTER TABLE a SET TAG (t = 'v')",
		"ALTER TABLE a SET TAG t = 'v' z = 1",
		"ALTER TABLE a UNSET z y",
		"ALTER VIEW a UNSET SECURE, z",
		"ALTER TABLE a SET SECURE",
		"ALTER TABLE a DROP ROW ACCESS POLICIES",
		"ALTER TABLE a DROP ROW ACCESS POLICY p, DROP ROW ACCESS POLICY q",
		"ALTER DYNAMIC TABLE a SET z = 1, EXECUTE AS USER u",
		"ALTER DYNAMIC TABLE a UNSET z, FROZEN WHERE",
		"ALTER TABLE a SUSPEND SEARCH OPTIMIZATION ON EQUALITY(b)",
		"ALTER TABLE a DROP SEARCH OPTIMIZATION ON *",
		"ALTER TABLE a ADD DATA METRIC FUNCTION m",
		"ALTER TABLE a ADD DATA METRIC FUNCTION m ON (b, TABLE r (k))",
		"ALTER TABLE a ADD DATA METRIC FUNCTION m ON (b) FILTER ()",
		"ALTER TABLE a ADD DATA METRIC FUNCTION m ON (b) z = 1",
		"ALTER TABLE a ADD DATA METRIC FUNCTION m ON (b) EXPECTATION e (1) EXECUTE AS ROLE r",
		"ALTER TABLE a MODIFY DATA METRIC FUNCTION m SET SENSITIVITY = 'LOW'",
		"ALTER TABLE a MODIFY DATA METRIC FUNCTION m ON (b)",
		// Iceberg and external tables.
		"ALTER ICEBERG TABLE a ADD PARTITION BY (b, c)",
		"ALTER ICEBERG TABLE a REPLACE PARTITION BY (b)",
		"ALTER ICEBERG TABLE a OPTIMIZE ()",
		"ALTER ICEBERG TABLE a CREATE VERSION_TAG b.v",
		"ALTER EXTERNAL TABLE a ADD PARTITION () LOCATION 'd'",
		"ALTER EXTERNAL TABLE a ADD PARTITION (b = 1 c = 2) LOCATION 'd'",
		"ALTER EXTERNAL TABLE a DROP PARTITION (b = 1)",
	)
}
