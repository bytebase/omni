package drivers

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/bytebase/omni/engine"
)

func TestEveryKindHasItsOwnDriver(t *testing.T) {
	dirs := map[engine.Kind]string{engine.MongoDB: "mongo", engine.Postgres: "pg"}
	for k := engine.Kind(1); k.String() != "Kind("+strconv.Itoa(int(k))+")"; k++ {
		e, ok := Engine(k)
		if !ok {
			t.Errorf("%s has no driver", k)
			continue
		}
		dir, ok := dirs[k]
		if !ok {
			dir = strings.ToLower(k.String())
		}
		// The type names the engine's Options and Driver, each in its driver package.
		if typ, want := fmt.Sprintf("%T", e), "github.com/bytebase/omni/"+dir+"/driver."; !strings.Contains(typ, want) {
			t.Errorf("%s's driver is %s, want one from %s", k, typ, want)
		}
	}
	if _, ok := Engine(0); ok {
		t.Error("the zero Kind has a driver")
	}
}
