package ddlcorpus

import "testing"

func TestSameCheck(t *testing.T) {
	for _, c := range []struct {
		older, newer string
		want         bool
	}{
		{"ddl.(*ddl).AlterTable", "ddl.(*executor).AlterTable", true},
		{"ddl.(*ddl).TruncateTablePartition.func1", "ddl.(*executor).TruncateTablePartition.func1", true},
		{"none", "ddl.(*ddl).DropForeignKey", true},
		{"ddl.(*ddl).AlterTable", "ddl.(*executor).AddColumn", false},
		{"ddl.(*executor).AlterTable", "ddl.(*ddl).AlterTable", false},
		{"ddl.checkModifyTypes", "ddl.checkColumnsPartitionType", false},
	} {
		if got := sameCheck("8200", c.older, c.newer, "8.1.2", "8.5.8"); got != c.want {
			t.Errorf("%s, then %s: %v, want %v", c.older, c.newer, got, c.want)
		}
	}
}
