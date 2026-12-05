package analysis

import (
	"testing"

	"github.com/bytebase/omni/metadata"
)

func TestSelectDatabaseLink(t *testing.T) {
	link := func(name, host, user string) *metadata.LinkedDatabaseMetadata {
		return &metadata.LinkedDatabaseMetadata{Name: name, Host: host, Username: user}
	}
	type links = []*metadata.LinkedDatabaseMetadata
	remote := link("REMOTE", "h1:1521/s", "U1")
	tests := []struct {
		name      string
		links     links
		want      *metadata.LinkedDatabaseMetadata
		wantFound bool
	}{
		{"REMOTE", links{remote}, remote, true},
		{"remote", links{remote}, remote, true},
		{"REMOTE", nil, nil, false},
		{"REMOTE", links{link("OTHER", "h1:1521/s", "U1")}, nil, false},
		{"REMOTE", links{link("REMOTEX", "h1:1521/s", "U1")}, nil, false},
		{"REMOTE", links{link("REMOTE.WORLD", "h1:1521/s", "U1")}, link("REMOTE.WORLD", "h1:1521/s", "U1"), true},
		// Oracle follows REMOTE when its global name has no domain and REMOTE.WORLD when the
		// domain is WORLD, so the two resolve only when they reach the same target.
		{"REMOTE", links{link("REMOTE.WORLD", "h2:1521/s", "U2"), remote}, nil, true},
		{"REMOTE", links{remote, link("REMOTE.WORLD", "h1:1521/s", "U1")}, remote, true},
		{"REMOTE@Q", links{link("REMOTE@Q", "h1:1521/s", "U1"), link("REMOTE.WORLD@Q", "h2:1521/s", "U2")}, nil, true},
		{"REMOTE", links{remote, link("REMOTE", "h1:1521/s", "u1")}, remote, true},
		{"REMOTE", links{link("REMOTE.WORLD", "h1:1521/s", "U1"), link("REMOTE.CORP", "h1:1521/s", "U1")}, link("REMOTE.WORLD", "h1:1521/s", "U1"), true},
		{"REMOTE", links{remote, link("REMOTE", "h2:1521/s", "U1")}, nil, true},
		{"REMOTE", links{remote, link("REMOTE", "h1:1521/s", "U2")}, nil, true},
		{"REMOTE", links{link("REMOTE.WORLD", "h1:1521/s", "U1"), link("REMOTE.CORP", "h2:1521/s", "U1")}, nil, true},
		// REMOTE.WORLD@Q is the qualified link Q of REMOTE.WORLD, not a domained REMOTE.
		{"REMOTE", links{link("REMOTE.WORLD@Q", "h2:1521/s", "U2")}, nil, false},
		{"REMOTE", links{link("REMOTE.WORLD", "h1:1521/s", "U1"), link("REMOTE.WORLD@Q", "h2:1521/s", "U2")}, link("REMOTE.WORLD", "h1:1521/s", "U1"), true},
		{"REMOTE@Q", links{remote, link("REMOTE@Q", "h2:1521/s", "U2"), link("REMOTE@R", "h3:1521/s", "U3")}, link("REMOTE@Q", "h2:1521/s", "U2"), true},
		{"remote@q", links{link("REMOTE@Q", "h2:1521/s", "U2")}, link("REMOTE@Q", "h2:1521/s", "U2"), true},
		{"REMOTE@Q", links{link("REMOTE.WORLD@Q", "h2:1521/s", "U2")}, link("REMOTE.WORLD@Q", "h2:1521/s", "U2"), true},
		{"REMOTE@Q", links{remote, link("REMOTE.WORLD@R", "h3:1521/s", "U3")}, nil, false},
	}
	for i, tc := range tests {
		got, found := SelectDatabaseLink(tc.name, tc.links)
		if found != tc.wantFound {
			t.Errorf("case %d (%s): found = %v, want %v", i, tc.name, found, tc.wantFound)
		}
		if got.GetName() != tc.want.GetName() || got.GetHost() != tc.want.GetHost() {
			t.Errorf("case %d (%s): got %v, want %v", i, tc.name, got, tc.want)
		}
	}
}

func TestLinkTarget(t *testing.T) {
	if target, ok := Engine.LinkTarget("PRODDB"); ok || target != nil {
		t.Errorf("LinkTarget of a TNS alias = %v, %v; want nil, false", target, ok)
	}
	target, ok := Engine.LinkTarget("db1:1521/ORCL")
	if !ok || !target.Reaches("DB1", "1521", "", "orcl") || target.Reaches("db1", "1521", "ORCL", "") {
		t.Errorf("LinkTarget(db1:1521/ORCL) = %v, %v; want the ORCL service at db1:1521", target, ok)
	}
}
