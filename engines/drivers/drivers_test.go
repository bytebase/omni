package drivers

import (
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/bytebase/omni/driver"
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
		// The type is the engine's own or names its Options and Driver, each
		// in its driver package.
		typ := reflect.TypeOf(e)
		if typ, want := typ.PkgPath()+"."+typ.Name(), "github.com/bytebase/omni/"+dir+"/driver."; !strings.Contains(typ, want) {
			t.Errorf("%s's driver is %s, want one from %s", k, typ, want)
		}
	}
	if _, ok := Engine(0); ok {
		t.Error("the zero Kind has a driver")
	}
}

func TestParamsValidators(t *testing.T) {
	var got []engine.Kind
	for k := engine.Kind(1); k.String() != "Kind("+strconv.Itoa(int(k))+")"; k++ {
		e, _ := Engine(k)
		validator, ok := e.(driver.ParamsValidator)
		if !ok {
			continue
		}
		got = append(got, k)
		if err := validator.ValidateParams(map[string]string{"charset": "utf8mb4"}); err != nil {
			t.Errorf("%s refuses charset: %v", k, err)
		}
		const want = `connection parameter " AllowAllFiles " is not allowed for security reasons. This parameter can allow a malicious database server to read arbitrary files from the client`
		if err := validator.ValidateParams(map[string]string{" AllowAllFiles ": "true"}); err == nil || err.Error() != want {
			t.Errorf("%s refuses allowAllFiles with %v, want %s", k, err, want)
		}
	}
	if want := []engine.Kind{engine.MariaDB, engine.MySQL, engine.OceanBase, engine.TiDB}; !slices.Equal(got, want) {
		t.Errorf("ParamsValidator engines are %v, want %v", got, want)
	}
}
