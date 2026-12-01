package catalog

import (
	"context"
	"errors"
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

// TestTriggerGenerate_SDLTriggerOrder checks that an SDL states a group's order with FOLLOWS or
// PRECEDES, whatever its statement order, and that the SDL dump states the order synced
// metadata lists.
func TestTriggerGenerate_SDLTriggerOrder(t *testing.T) {
	plan := func(fromSDL, toSDL string) []string {
		t.Helper()
		from, to := loadSDL(t, fromSDL), loadSDL(t, toSDL)
		var got []string
		for _, op := range GenerateMigration(from, to, Diff(from, to)).Ops {
			got = append(got, strings.TrimSpace(op.SQL))
		}
		return got
	}
	sdl := func(triggers ...string) string {
		out := "CREATE TABLE t (id INT PRIMARY KEY);\n"
		for _, trigger := range triggers {
			name, order, _ := strings.Cut(trigger, " ")
			if order != "" {
				order += " "
			}
			out += "CREATE TRIGGER " + name + " BEFORE INSERT ON t FOR EACH ROW " + order + "SET @" + name + " = 1;\n"
		}
		return out
	}
	for _, tc := range []struct {
		from, to []string
		want     []string
	}{
		{
			from: []string{"a", "b FOLLOWS a", "c FOLLOWS b"},
			to:   []string{"a FOLLOWS c", "b FOLLOWS a", "c"},
			want: []string{
				"DROP TRIGGER `d`.`c`",
				"CREATE TRIGGER `d`.`c` BEFORE INSERT ON `d`.`t` FOR EACH ROW PRECEDES `a` SET @c = 1",
			},
		},
		{from: []string{"a", "b FOLLOWS a"}, to: []string{"b FOLLOWS a", "a"}},
		{from: []string{"a", "b FOLLOWS a"}, to: []string{"b", "a"}},
		{
			to: []string{"a FOLLOWS z", "z"},
			want: []string{
				"CREATE TRIGGER `d`.`z` BEFORE INSERT ON `d`.`t` FOR EACH ROW SET @z = 1",
				"CREATE TRIGGER `d`.`a` BEFORE INSERT ON `d`.`t` FOR EACH ROW FOLLOWS `z` SET @a = 1",
			},
		},
	} {
		if got := plan(sdl(tc.from...), sdl(tc.to...)); !slices.Equal(got, tc.want) {
			t.Errorf("%v -> %v:\ngot  %q\nwant %q", tc.from, tc.to, got, tc.want)
		}
	}

	dump := func(names ...string) string {
		t.Helper()
		var triggers []*metadata.TriggerMetadata
		for _, name := range names {
			timing, event := "BEFORE", "INSERT"
			if name == "x" {
				timing, event = "AFTER", "UPDATE"
			}
			triggers = append(triggers, &metadata.TriggerMetadata{Name: name, Timing: timing, Event: event, Body: "SET @" + name + " = 1"})
		}
		text, err := DatabaseDefinition(snapshotWithTables(&metadata.TableMetadata{
			Name:     "t",
			Columns:  []*metadata.ColumnMetadata{{Name: "id", Type: "int"}},
			Triggers: triggers,
		}), DefinitionOptions{SDLFormat: true})
		if err != nil {
			t.Fatal(err)
		}
		return text
	}
	ba := dump("b", "x", "a")
	if want := "CREATE TRIGGER `b` BEFORE INSERT ON `t` FOR EACH ROW\nSET @b = 1;\n\n" +
		"CREATE TRIGGER `x` AFTER UPDATE ON `t` FOR EACH ROW\nSET @x = 1;\n\n" +
		"CREATE TRIGGER `a` BEFORE INSERT ON `t` FOR EACH ROW FOLLOWS `b`\nSET @a = 1;\n\n"; !strings.HasSuffix(ba, want) {
		t.Errorf("SDL dump:\n%s\nwant it to end with:\n%s", ba, want)
	}
	want := []string{
		"DROP TRIGGER `d`.`b`",
		"CREATE TRIGGER `d`.`b` BEFORE INSERT ON `d`.`t` FOR EACH ROW FOLLOWS `a` SET @b = 1",
	}
	if got := plan(ba, dump("a", "x", "b")); !slices.Equal(got, want) {
		t.Errorf("dump b, a -> a, b:\ngot  %q\nwant %q", got, want)
	}
}

// TestLoadSDL_TriggerOrderNamesNoPeer checks that an SDL trigger whose FOLLOWS or PRECEDES
// names no trigger of its table, timing and event fails as the server does, wherever the SDL
// lists the trigger it names.
func TestLoadSDL_TriggerOrderNamesNoPeer(t *testing.T) {
	for _, tc := range []struct {
		sdl  string
		code int
	}{
		{"CREATE TRIGGER b BEFORE INSERT ON t FOR EACH ROW FOLLOWS a SET @b = 1;\nCREATE TRIGGER a BEFORE INSERT ON t FOR EACH ROW SET @a = 1;", 0},
		{"CREATE TRIGGER b BEFORE INSERT ON t FOR EACH ROW FOLLOWS z SET @b = 1;", 4031},
		{"CREATE TRIGGER b BEFORE INSERT ON t FOR EACH ROW PRECEDES z SET @b = 1;", 4031},
		{"CREATE TRIGGER a BEFORE UPDATE ON t FOR EACH ROW SET @a = 1;\nCREATE TRIGGER b BEFORE INSERT ON t FOR EACH ROW FOLLOWS a SET @b = 1;", 4031},
	} {
		_, err := LoadSDL("CREATE DATABASE d;\nUSE d;\nCREATE TABLE t (id INT PRIMARY KEY);\n" + tc.sdl)
		code := 0
		if catErr := (*Error)(nil); errors.As(err, &catErr) {
			code = catErr.Code
		}
		if code != tc.code || (err != nil && code == 0) {
			t.Errorf("%s: got %v, want code %d", tc.sdl, err, tc.code)
		}
	}
}
