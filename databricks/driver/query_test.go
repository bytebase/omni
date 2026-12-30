package driver

import (
	"math"
	"testing"

	"github.com/bytebase/omni/driver"
)

func TestToValue(t *testing.T) {
	for _, tc := range []struct {
		name     string
		typeName string
		value    string
		null     bool
		want     driver.Value
		wantErr  bool
	}{
		{name: "bool true", typeName: "BOOLEAN", value: "true", want: driver.Value{Kind: driver.Bool, Bool: true}},
		{name: "bool null", typeName: "BOOLEAN", null: true, want: driver.Value{Kind: driver.Null}},
		{name: "binary is base64", typeName: "BINARY", value: "AP9B", want: driver.Value{Kind: driver.Bytes, Bytes: []byte{0, 0xff, 'A'}}},
		{name: "an empty binary is no bytes", typeName: "BINARY", value: "", want: driver.Value{Kind: driver.Bytes}},
		{name: "a null binary", typeName: "BINARY", null: true, want: driver.Value{Kind: driver.Null}},
		{name: "a binary that is not base64", typeName: "BINARY", value: "?", wantErr: true},
		{name: "byte", typeName: "BYTE", value: "-7", want: driver.Value{Kind: driver.Int32, Int64: -7}},
		{name: "a null string", typeName: "STRING", null: true, want: driver.Value{Kind: driver.Null}},
		{name: "short", typeName: "SHORT", value: "12", want: driver.Value{Kind: driver.Int32, Int64: 12}},
		{name: "int", typeName: "INT", value: "-3", want: driver.Value{Kind: driver.Int32, Int64: -3}},
		{name: "long", typeName: "LONG", value: "9223372036854775807", want: driver.Value{Kind: driver.Int64, Int64: math.MaxInt64}},
		{name: "float", typeName: "FLOAT", value: "1.5", want: driver.Value{Kind: driver.Float32, Float64: float64(float32(1.5))}},
		{name: "double", typeName: "DOUBLE", value: "1.25", want: driver.Value{Kind: driver.Float64, Float64: 1.25}},
		{name: "an empty string is the empty string", typeName: "STRING", value: "", want: driver.Value{Kind: driver.String, String: ""}},
		{name: "a null date", typeName: "DATE", null: true, want: driver.Value{Kind: driver.Null}},
		{name: "a decimal stays text", typeName: "DECIMAL", value: "1.20", want: driver.Value{Kind: driver.String, String: "1.20"}},
		{name: "a date stays text", typeName: "DATE", value: "2026-11-17", want: driver.Value{Kind: driver.String, String: "2026-11-17"}},
		{name: "a timestamp stays text", typeName: "TIMESTAMP", value: "2026-11-17 10:00:00", want: driver.Value{Kind: driver.String, String: "2026-11-17 10:00:00"}},
		{name: "an array stays text", typeName: "ARRAY", value: "[1,2]", want: driver.Value{Kind: driver.String, String: "[1,2]"}},
		{name: "an int that is not a number", typeName: "INT", value: "x", wantErr: true},
		{name: "a bool that is not a bool", typeName: "BOOLEAN", value: "maybe", wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cell := &tc.value
			if tc.null {
				cell = nil
			}
			got, err := toValue(tc.typeName, cell)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("toValue(%q, %q) accepted the value", tc.typeName, tc.value)
				}
				return
			}
			if err != nil {
				t.Fatalf("toValue: %v", err)
			}
			if got.Kind != tc.want.Kind {
				t.Fatalf("toValue(%q, %q).Kind = %s, want %s", tc.typeName, tc.value, got.Kind, tc.want.Kind)
			}
			switch got.Kind {
			case driver.Bool:
				if got.Bool != tc.want.Bool {
					t.Errorf("Bool = %v, want %v", got.Bool, tc.want.Bool)
				}
			case driver.Bytes:
				if string(got.Bytes) != string(tc.want.Bytes) {
					t.Errorf("Bytes = %q, want %q", got.Bytes, tc.want.Bytes)
				}
			case driver.Int32, driver.Int64:
				if got.Int64 != tc.want.Int64 {
					t.Errorf("Int64 = %d, want %d", got.Int64, tc.want.Int64)
				}
			case driver.Float32, driver.Float64:
				if got.Float64 != tc.want.Float64 {
					t.Errorf("Float64 = %v, want %v", got.Float64, tc.want.Float64)
				}
			case driver.String:
				if got.String != tc.want.String {
					t.Errorf("String = %q, want %q", got.String, tc.want.String)
				}
			}
		})
	}
}

func TestSplitCommands(t *testing.T) {
	t.Run("skips empty trailing comments and lone semicolons", func(t *testing.T) {
		cmds, err := splitCommands("SELECT 1;\n;;\n/* inline */ SELECT 2;\n-- trailing\n")
		if err != nil {
			t.Fatalf("splitCommands: %v", err)
		}
		if len(cmds) != 2 {
			t.Fatalf("got %d commands %+v, want 2", len(cmds), cmds)
		}
		if cmds[0].Text != "SELECT 1;" {
			t.Errorf("cmds[0].Text = %q, want %q", cmds[0].Text, "SELECT 1;")
		}
		if cmds[1].Text != "\n/* inline */ SELECT 2;" {
			t.Errorf("cmds[1].Text = %q, want %q", cmds[1].Text, "\n/* inline */ SELECT 2;")
		}
	})

	t.Run("keeps compound BEGIN END block intact", func(t *testing.T) {
		script := "BEGIN SELECT 1; SELECT 2; END; SELECT 3;"
		cmds, err := splitCommands(script)
		if err != nil {
			t.Fatalf("splitCommands: %v", err)
		}
		if len(cmds) != 2 {
			t.Fatalf("got %d commands %+v, want 2", len(cmds), cmds)
		}
		if cmds[0].Text != "BEGIN SELECT 1; SELECT 2; END;" || cmds[1].Text != " SELECT 3;" {
			t.Errorf("cmds = %+v", cmds)
		}
	})
}
