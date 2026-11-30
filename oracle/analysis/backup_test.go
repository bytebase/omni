package analysis

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseVersion(t *testing.T) {
	tests := []struct {
		banner string
		want   *Version
	}{
		{banner: "12.1.0.2.0", want: &Version{First: 12, Second: 1}},
		{banner: "12.1.0.", want: &Version{First: 12, Second: 1}},
		{banner: "23.26.3.0.0", want: &Version{First: 23, Second: 26}},
		{banner: "Oracle Database 19c Enterprise Edition Release 19.3.0.0.0 - Production", want: &Version{First: 19, Second: 3}},
		{banner: "Oracle Database 11g Express Edition Release 11.2.0.2.0", want: &Version{First: 11, Second: 2}},
	}
	for _, test := range tests {
		got, err := ParseVersion(test.banner)
		require.NoError(t, err, test.banner)
		require.Equal(t, test.want, got, test.banner)
	}

	_, err := ParseVersion("Oracle Database 23ai")
	require.EqualError(t, err, "failed to parse version from banner: Oracle Database 23ai")
	_, err = ParseVersion("99999999999999999999.1")
	require.EqualError(t, err, "failed to parse first version from banner: 99999999999999999999.1")
	_, err = ParseVersion("1.99999999999999999999")
	require.EqualError(t, err, "failed to parse second version from banner: 1.99999999999999999999")
}

func TestTransformDMLToSelect(t *testing.T) {
	opts := BackupOptions{SourceDatabase: "DB", TargetDatabase: "BACKUP", TablePrefix: "rollback"}

	got, err := TransformDMLToSelect("UPDATE t1 SET c1 = 1 WHERE c2 = 2;\nDELETE FROM s.t2 x WHERE x.c1 = 1;", opts)
	require.NoError(t, err)
	require.Equal(t, []BackupStatement{
		{
			Statement:       "CREATE TABLE \"BACKUP\".\"rollback_T1_DB\" AS\n  SELECT \"T1\".* FROM t1 WHERE c2 = 2;",
			SourceSchema:    "DB",
			SourceTableName: "T1",
			TargetTableName: "rollback_T1_DB",
			Start:           0,
			End:             32,
		},
		{
			Statement:       "CREATE TABLE \"BACKUP\".\"rollback_T2_S\" AS\n  SELECT \"X\".* FROM s.t2 x WHERE x.c1 = 1;",
			SourceSchema:    "S",
			SourceTableName: "T2",
			TargetTableName: "rollback_T2_S",
			Start:           35,
			End:             67,
		},
	}, got)

	got, err = TransformDMLToSelect("DELETE FROM t1 WHERE a = 1;\nDELETE FROM t1 WHERE b = 2;", opts)
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.Contains(t, got[0].Statement, `WHERE ROWID IN (`)
	require.Contains(t, got[0].Statement, "\n    UNION\n")

	// DELETE t FROM u ...: the FROM's tables join the target's, and a
	// target row matching several of theirs is backed up once, by ROWID.
	got, err = TransformDMLToSelect("DELETE t1 FROM t2 WHERE t1.a = t2.a", opts)
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.Contains(t, got[0].Statement, `WHERE ROWID IN (`)
	require.Contains(t, got[0].Statement, "SELECT \"T1\".ROWID FROM t1, t2 WHERE t1.a = t2.a")

	_, err = TransformDMLToSelect("UPDATE t1 SET a = 1;\nDELETE FROM t1;", opts)
	require.ErrorContains(t, err, "different types on the same table")

	_, err = TransformDMLToSelect("UPDATE t1@remote SET a = 1", opts)
	require.ErrorContains(t, err, "database link")

	_, err = TransformDMLToSelect("SELECT 1 FROM DUAL", opts)
	require.ErrorIs(t, err, ErrNoBackupableDML)
}

func TestTransformDMLToSelectTableNameLength(t *testing.T) {
	statement := "DELETE FROM " + strings.Repeat("A", 40)
	opts := BackupOptions{SourceDatabase: "DB", TargetDatabase: "BACKUP", TablePrefix: "_p"}

	got, err := TransformDMLToSelect(statement, opts)
	require.NoError(t, err)
	require.Len(t, got[0].TargetTableName, 30)

	opts.Version = &Version{First: 12, Second: 2}
	got, err = TransformDMLToSelect(statement, opts)
	require.NoError(t, err)
	require.Equal(t, "_p_"+strings.Repeat("A", 40)+"_DB", got[0].TargetTableName)
}

func TestReferencesTable(t *testing.T) {
	ok, err := ReferencesTable("UPDATE s.t SET a = 1", "S", "T")
	require.NoError(t, err)
	require.True(t, ok)

	ok, err = ReferencesTable("UPDATE t SET a = 1", "S", "T")
	require.NoError(t, err)
	require.True(t, ok)

	ok, err = ReferencesTable("UPDATE t SET a = 1", "DB", "U")
	require.NoError(t, err)
	require.False(t, ok)

	ok, err = ReferencesTable("INSERT INTO t VALUES (1)", "DB", "T")
	require.NoError(t, err)
	require.False(t, ok)

	_, err = ReferencesTable("UPDATE", "DB", "T")
	require.ErrorContains(t, err, "failed to parse PLSQL")
}

func TestTransformDMLToSelectReportsTheFirstFailingTable(t *testing.T) {
	opts := BackupOptions{SourceDatabase: "DB", TargetDatabase: "BACKUP", TablePrefix: "rollback"}
	script := "UPDATE t1 SET a = 1; DELETE FROM t1; UPDATE t2 SET a = 1; DELETE FROM t2;"
	for range 50 {
		_, err := TransformDMLToSelect(script, opts)
		require.EqualError(t, err, "prior backup cannot handle statements with different types on the same table: DB.T1@")
	}
}
