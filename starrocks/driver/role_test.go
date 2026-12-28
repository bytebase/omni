package driver

import (
	"context"
	sqldriver "database/sql/driver"
	"errors"
	"fmt"
	"testing"

	gomysql "github.com/go-sql-driver/mysql"

	"github.com/bytebase/omni/enginetest/stub"
)

// TestInstanceRolesRefused holds what SyncInstance reads from a connection the
// server refuses the account statements: no roles, rather than a failed sync.
// The refusal is the one the pinned server states to an account without GRANT
// on SYSTEM. A failure the server did not state as a refusal still fails.
func TestInstanceRolesRefused(t *testing.T) {
	refusal := &gomysql.MySQLError{Number: errAccessDenied, Message: "Access denied; you need (at least one of) the GRANT privilege(s) on SYSTEM for this operation."}
	copy(refusal.SQLState[:], "42000")
	tests := []struct {
		name    string
		fail    string
		err     error
		wantErr bool
	}{
		{name: "users refused", fail: instanceUsersQuery, err: refusal},
		{name: "roles refused", fail: instanceRolesQuery, err: refusal},
		{name: "grants refused", fail: "SHOW GRANTS FOR 'root'@'%'", err: refusal},
		{name: "users unanswered", fail: instanceUsersQuery, err: errors.New("connection reset"), wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			db := (&stub.Server{Answer: func(query string) ([]string, [][]sqldriver.Value, error) {
				if query == test.fail {
					return nil, nil, test.err
				}
				switch query {
				case instanceUsersQuery:
					return []string{"User"}, [][]sqldriver.Value{{"'root'@'%'"}}, nil
				case instanceRolesQuery:
					return []string{"Name", "Builtin", "Comment"}, [][]sqldriver.Value{{"root", "true", nil}}, nil
				case "SHOW GRANTS FOR 'root'@'%'", "SHOW GRANTS FOR ROLE `root`":
					return []string{"UserIdentity", "Catalog", "Grants"}, nil, nil
				}
				return nil, nil, fmt.Errorf("unexpected statement: %q", query)
			}}).Open(t)
			roles, err := (&Driver{db: db}).getInstanceRoles(context.Background())
			if test.wantErr {
				if err == nil {
					t.Fatalf("getInstanceRoles = %v, want an error", roles)
				}
				return
			}
			if err != nil || roles != nil {
				t.Fatalf("getInstanceRoles = %v, %v; want no roles and no error", roles, err)
			}
		})
	}
}
