package driver

import (
	"context"
	"database/sql"
	sqldriver "database/sql/driver"
	"errors"
	"io"
	"slices"
	"testing"

	"github.com/bytebase/omni/driver"
	"github.com/bytebase/omni/mariadb/internal/testcontainer"
)

// binlogServer answers each query with one column of rows, or an error, and
// is the driver.Connector of itself.
type binlogServer struct {
	answers map[string]any
	queries []string
}

func (s *binlogServer) Connect(context.Context) (sqldriver.Conn, error) { return s, nil }
func (*binlogServer) Driver() sqldriver.Driver                          { return nil }
func (*binlogServer) Prepare(string) (sqldriver.Stmt, error)            { return nil, sqldriver.ErrSkip }
func (*binlogServer) Close() error                                      { return nil }
func (*binlogServer) Begin() (sqldriver.Tx, error)                      { return nil, sqldriver.ErrSkip }

func (s *binlogServer) QueryContext(_ context.Context, query string, _ []sqldriver.NamedValue) (sqldriver.Rows, error) {
	s.queries = append(s.queries, query)
	switch answer := s.answers[query].(type) {
	case []string:
		return &binlogRows{values: answer}, nil
	case error:
		return nil, answer
	}
	return nil, errors.New("unexpected query")
}

type binlogRows struct{ values []string }

func (*binlogRows) Columns() []string { return []string{"value"} }
func (*binlogRows) Close() error      { return nil }
func (r *binlogRows) Next(dest []sqldriver.Value) error {
	if len(r.values) == 0 {
		return io.EOF
	}
	dest[0], r.values = r.values[0], r.values[1:]
	return nil
}

func TestBinlogAccess(t *testing.T) {
	queries := []string{"SELECT @@log_bin", "SHOW BINARY LOGS", "SHOW GRANTS", "SELECT @@binlog_format"}
	replica := []string{"GRANT USAGE ON *.* TO `u`@`%`", "GRANT Replication Slave ON *.* TO `u`@`%`"}
	denied := errors.New("denied")
	for _, tc := range []struct {
		name    string
		answers []any // in the order of queries
		want    driver.BinlogAccess
		wantErr string
	}{
		{name: "readable", answers: []any{[]string{"1"}, []string{"f"}, replica, []string{"ROW"}}, want: driver.BinlogAccess{Enabled: true, Listable: true, Granted: true, Format: "ROW"}},
		{name: "all privileges", answers: []any{[]string{"ON"}, []string(nil), []string{"GRANT ALL PRIVILEGES ON *.* TO `u`@`%`"}, []string{"STATEMENT"}}, want: driver.BinlogAccess{Enabled: true, Listable: true, Granted: true, Format: "STATEMENT"}},
		{name: "binary logging off", answers: []any{[]string{"0"}}},
		{name: "not listable", answers: []any{[]string{"1"}, denied}, want: driver.BinlogAccess{Enabled: true}},
		{name: "not granted", answers: []any{[]string{"1"}, []string{"f"}, replica[:1]}, want: driver.BinlogAccess{Enabled: true, Listable: true}},
		{name: "log_bin fails", answers: []any{denied}, wantErr: "failed to check if binary logging is enabled: denied"},
		{name: "grants fail", answers: []any{[]string{"1"}, []string{"f"}, denied}, want: driver.BinlogAccess{Enabled: true, Listable: true}, wantErr: "failed to check user grants: denied"},
		{name: "format fails", answers: []any{[]string{"1"}, []string{"f"}, replica, denied}, want: driver.BinlogAccess{Enabled: true, Listable: true, Granted: true}, wantErr: "failed to check binlog format: denied"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := &binlogServer{answers: map[string]any{}}
			for i, answer := range tc.answers {
				server.answers[queries[i]] = answer
			}
			d := &Driver{db: sql.OpenDB(server)}
			defer func() { _ = d.Close() }()
			got, err := d.BinlogAccess(context.Background())
			if got != tc.want {
				t.Errorf("BinlogAccess = %+v, want %+v", got, tc.want)
			}
			if tc.wantErr == "" && err != nil || tc.wantErr != "" && (err == nil || err.Error() != tc.wantErr) {
				t.Errorf("err = %v, want %q", err, tc.wantErr)
			}
			if want := queries[:len(tc.answers)]; !slices.Equal(server.queries, want) {
				t.Errorf("sent %q, want %q", server.queries, want)
			}
		})
	}
}

// The pinned server writes no binary log, and its root may replicate.
func TestBinlogAccessOnServer(t *testing.T) {
	d := &Driver{db: testcontainer.OpenWith(t, testcontainer.Options{})}
	t.Cleanup(func() { _ = d.Close() })
	if got, err := d.BinlogAccess(context.Background()); err != nil || got != (driver.BinlogAccess{}) {
		t.Fatalf("BinlogAccess = %+v, %v; want binary logging off", got, err)
	}
	grants, err := d.ownGrants(context.Background())
	if err != nil || !grantsReplication(grants) {
		t.Fatalf("root's grants = %q, %v; want replication", grants, err)
	}
}
