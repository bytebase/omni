package engine

import (
	"strconv"
	"testing"
)

func TestEveryKindHasAString(t *testing.T) {
	seen := map[string]Kind{}
	for k := Kind(1); k < kindEnd; k++ {
		name := k.String()
		if name == "" || name == "Kind("+strconv.Itoa(int(k))+")" {
			t.Errorf("Kind(%d) has no name", int(k))
		}
		if other, ok := seen[name]; ok {
			t.Errorf("Kind(%d) and Kind(%d) are both %q", int(other), int(k), name)
		}
		seen[name] = k
	}
	for _, k := range []Kind{0, kindEnd, -1} {
		if got, want := k.String(), "Kind("+strconv.Itoa(int(k))+")"; got != want {
			t.Errorf("Kind(%d).String() = %q, want %q", int(k), got, want)
		}
	}
}
