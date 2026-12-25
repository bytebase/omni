package ddlcorpus

import (
	"slices"
	"testing"
)

// TestSiteOf reads the sites of refusals from lines a server of each release
// logged, less some fields and the outer frames of their stacks.
func TestSiteOf(t *testing.T) {
	const (
		statement858 = `[2026/12/25 06:48:32.007 +00:00] [INFO] [conn.go:1222] ["command dispatched failed"] [conn=2097168] [session_alias=] [sql="ALTER TABLE rel.t_plain ADD COLUMN x INT, ADD COLUMN y INT AFTER x"] [txn_mode=PESSIMISTIC] [err="[schema:1054]Unknown column 'x' in 't_plain'\ngithub.com/pingcap/errors.(*Error).GenWithStackByArgs\n\t/root/go/pkg/mod/github.com/pingcap/errors@v0.11.5-0.20250523034308-74f78ae071ee/normalize.go:177\ngithub.com/pingcap/tidb/pkg/ddl.CheckAfterPositionExists\n\t/workspace/source/tidb/pkg/ddl/column.go:109\ngithub.com/pingcap/tidb/pkg/ddl.(*executor).AddColumn\n\t/workspace/source/tidb/pkg/ddl/executor.go:2156"]`
		job858       = `[2026/12/25 06:48:37.721 +00:00] [WARN] [job_worker.go:763] ["run DDL job error"] [category=ddl] [jobID=359] [conn=2097302] [error="[types:1265]Data truncated for column 'd', value is 'one'"] [errorVerbose="[types:1265]Data truncated for column 'd', value is 'one'\ngithub.com/pingcap/errors.(*Error).GenWithStack\n\t/root/go/pkg/mod/github.com/pingcap/errors@v0.11.5-0.20250523034308-74f78ae071ee/normalize.go:168\ngithub.com/pingcap/tidb/pkg/ddl.(*updateColumnWorker).reformatErrors\n\t/workspace/source/tidb/pkg/ddl/column.go:825"]`
		waited858    = `[2026/12/25 06:48:37.733 +00:00] [INFO] [conn.go:1222] ["command dispatched failed"] [conn=2097302] [session_alias=] [sql="ALTER TABLE rel.t_plain MODIFY COLUMN d VARCHAR(2)"] [txn_mode=PESSIMISTIC] [err="[types:1265]Data truncated for column 'd', value is 'one'\ngithub.com/pingcap/errors.Trace\n\t/root/go/pkg/mod/github.com/pingcap/errors@v0.11.5-0.20250523034308-74f78ae071ee/juju_adaptor.go:15\ngithub.com/pingcap/tidb/pkg/ddl.(*executor).DoDDLJobWrapper\n\t/workspace/source/tidb/pkg/ddl/executor.go:6975\ngithub.com/pingcap/tidb/pkg/ddl.(*executor).ModifyColumn\n\t/workspace/source/tidb/pkg/ddl/executor.go:3448"]`
		job6512      = `[2026/12/25 06:50:59.101 +00:00] [ERROR] [ddl_worker.go:1155] ["[ddl] run DDL job error"] [worker="worker 11, tp general"] [error="[schema:1054]Unknown column 'b' in 't_plain'"] [errorVerbose="[schema:1054]Unknown column 'b' in 't_plain'\ngithub.com/pingcap/errors.AddStack\n\t/root/go/pkg/mod/github.com/pingcap/errors@v0.11.5-0.20220729040631-518f63d66278/errors.go:174\ngithub.com/pingcap/errors.(*Error).GenWithStackByArgs\n\t/root/go/pkg/mod/github.com/pingcap/errors@v0.11.5-0.20220729040631-518f63d66278/normalize.go:164\ngithub.com/pingcap/tidb/ddl.adjustTableInfoAfterModifyColumn\n\t/workspace/source/tidb/ddl/column.go:1515\ngithub.com/pingcap/tidb/ddl.(*worker).doModifyColumn\n\t/workspace/source/tidb/ddl/column.go:1486"]`
	)
	for _, tc := range []struct {
		name string
		log  string
		conn int64
		code string
		want string // "" for none
	}{
		{"a statement's error", statement858, 2097168, "1054", "ddl.CheckAfterPositionExists (ddl/column.go:109)"},
		{"another connection's", statement858, 2097169, "1054", ""},
		{"a job's error over the statement that waited", job858 + "\n" + waited858, 2097302, "1265", "ddl.(*updateColumnWorker).reformatErrors (ddl/column.go:825)"},
		{"a statement that waited, its job's error unlogged", waited858, 2097302, "1265", ""},
		{"a job's error of another number", job858, 2097302, "1690", ""},
		{"6.5's job, which names no connection", job6512, 2097302, "1054", "ddl.adjustTableInfoAfterModifyColumn (ddl/column.go:1515)"},
	} {
		at, stack, ok := siteOf(loggedErrors(tc.log, tc.conn), tc.code)
		switch {
		case ok != (tc.want != ""):
			t.Errorf("%s: a site: %t (%s)", tc.name, ok, at)
		case ok && at.String() != tc.want:
			t.Errorf("%s: site %s, want %s", tc.name, at, tc.want)
		case ok && stack[len(stack)-1] != tc.want:
			t.Errorf("%s: stack %q does not end in its site", tc.name, slices.Clip(stack))
		}
	}
}
