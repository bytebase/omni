package catalog

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/bytebase/omni/metadata"
)

func loadSDL(t *testing.T, body string) *Catalog {
	t.Helper()
	c, err := LoadSDL("CREATE DATABASE d;\nUSE d;\n" + body)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// TestTriggerGenerate_MetadataTriggerOrder loads snapshots, whose trigger lists are in
// ACTION_ORDER, and checks that the plan recreates only the triggers out of order and places
// each create with FOLLOWS or PRECEDES. Two SDL scripts listing the triggers in another order
// still diff empty.
func TestTriggerGenerate_MetadataTriggerOrder(t *testing.T) {
	load := func(names ...string) *Catalog {
		var triggers []*metadata.TriggerMetadata
		for _, name := range names {
			triggers = append(triggers, &metadata.TriggerMetadata{Name: name, Timing: "BEFORE", Event: "INSERT", Body: "SET @" + name + " = 1"})
		}
		c := New()
		if _, err := c.LoadMetadata(context.Background(), snapshotWithTables(&metadata.TableMetadata{
			Name:     "t",
			Columns:  []*metadata.ColumnMetadata{{Name: "id", Type: "int"}},
			Triggers: triggers,
		})); err != nil {
			t.Fatal(err)
		}
		return c
	}
	for _, tc := range []struct {
		from, to []string
		want     []string
	}{
		{
			from: []string{"a", "b", "c", "d"},
			to:   []string{"d", "a", "b", "c"},
			want: []string{
				"DROP TRIGGER `testdb`.`d`",
				"CREATE TRIGGER `testdb`.`d` BEFORE INSERT ON `testdb`.`t` FOR EACH ROW PRECEDES `a` SET @d = 1",
			},
		},
		{
			from: []string{"a", "b"},
			to:   []string{"z", "b", "y", "x", "a"},
			want: []string{
				"DROP TRIGGER `testdb`.`a`",
				"CREATE TRIGGER `testdb`.`z` BEFORE INSERT ON `testdb`.`t` FOR EACH ROW PRECEDES `b` SET @z = 1",
				"CREATE TRIGGER `testdb`.`y` BEFORE INSERT ON `testdb`.`t` FOR EACH ROW FOLLOWS `b` SET @y = 1",
				"CREATE TRIGGER `testdb`.`x` BEFORE INSERT ON `testdb`.`t` FOR EACH ROW FOLLOWS `y` SET @x = 1",
				"CREATE TRIGGER `testdb`.`a` BEFORE INSERT ON `testdb`.`t` FOR EACH ROW FOLLOWS `x` SET @a = 1",
			},
		},
		{
			from: []string{"a"},
			to:   []string{"a", "b"},
			want: []string{"CREATE TRIGGER `testdb`.`b` BEFORE INSERT ON `testdb`.`t` FOR EACH ROW FOLLOWS `a` SET @b = 1"},
		},
	} {
		from, to := load(tc.from...), load(tc.to...)
		var got []string
		for _, op := range GenerateMigration(from, to, Diff(from, to)).Ops {
			got = append(got, strings.TrimSpace(op.SQL))
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("%v -> %v:\ngot  %q\nwant %q", tc.from, tc.to, got, tc.want)
		}
	}

	ab := loadSDL(t, `
CREATE TABLE t (id INT PRIMARY KEY);
CREATE TRIGGER a BEFORE INSERT ON t FOR EACH ROW SET @a = 1;
CREATE TRIGGER b BEFORE INSERT ON t FOR EACH ROW SET @b = 1;`)
	ba := loadSDL(t, `
CREATE TABLE t (id INT PRIMARY KEY);
CREATE TRIGGER b BEFORE INSERT ON t FOR EACH ROW SET @b = 1;
CREATE TRIGGER a BEFORE INSERT ON t FOR EACH ROW SET @a = 1;`)
	if d := Diff(ab, ba); !d.IsEmpty() {
		t.Errorf("SDL statement order diffed: %+v", d.Triggers)
	}
}
