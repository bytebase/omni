package v1review

import (
	"strings"
	"testing"

	"github.com/bytebase/omni/v1review/code"
)

func testInput(payload Payload, texts ...string) *Input[int] {
	in := &Input[int]{Request: Request{Type: "RULE", Payload: payload}}
	line := 0
	for i, text := range texts {
		in.Statements = append(in.Statements, Statement[int]{Node: i, Text: text, Start: &Position{Line: int32(line + 1)}})
		in.Nodes = append(in.Nodes, i)
		line += strings.Count(text, "\n")
	}
	return in
}

func TestRuneLine(t *testing.T) {
	for _, tc := range []struct {
		sql    string
		offset int
		want   int32
	}{
		{"a\nb", 2, 2},
		{"a\r\nb", 3, 2},
		{"a\rb", 2, 2},
		{"é\nb", 3, 2},
		{"a\nb", -1, 1},
		{"a\nb", 99, 2},
	} {
		if got := RuneLine(tc.sql, tc.offset); got != tc.want {
			t.Errorf("RuneLine(%q, %d) = %d, want %d", tc.sql, tc.offset, got, tc.want)
		}
	}
	if got := LinePosition(-3).Line; got != 1 {
		t.Errorf("LinePosition(-3) = %d, want 1", got)
	}
}

func TestEnginePositions(t *testing.T) {
	e := NewEngine(EngineOptions[int]{Mode: PosContentStart})
	stmt := Statement[int]{Text: "\n\n  SELECT 1\nFROM t;\n", Start: &Position{Line: 5}}
	f := Finding{Start: 15, End: 19, Search: "FROM", Name: "t"}
	for name, tc := range map[string]struct {
		got  *Position
		want int32
	}{
		"content start":  {e.PosContentStart(stmt, f), 7},
		"content end":    {e.PosContentEnd(stmt, f), 8},
		"finding":        {e.PosFinding(stmt, f), 8},
		"finding, none":  {e.PosFinding(stmt, Finding{}), 7},
		"first line":     {e.PosFindingOrFirstLine(stmt, Finding{}), 5},
		"search":         {e.PosSearchOrStart(stmt, f), 8},
		"name":           {e.PosNameOrStart(stmt, f), 8},
		"base line once": {e.posAbsOrFinding(stmt, f), 8},
		// The MySQL-family V1 advisors added the base line twice for some rules.
		"base line twice": {e.posBaseLineTwice(stmt, f), 12},
		"default":         {e.defaultPos(stmt, f), 7},
	} {
		if tc.got.Line != tc.want {
			t.Errorf("%s: line %d, want %d", name, tc.got.Line, tc.want)
		}
	}
	tidb := NewEngine(EngineOptions[int]{Mode: PosContentStart, TiDBQuirks: true})
	if got := tidb.posBaseLineTwice(stmt, f).Line; got != 8 {
		t.Errorf("TiDB base line twice: line %d, want 8", got)
	}
}

func TestEngineMissingPayloads(t *testing.T) {
	e := NewEngine(EngineOptions[int]{})
	never := func(t *testing.T) func([]int) []Finding {
		return func([]int) []Finding {
			t.Fatal("judged without a payload")
			return nil
		}
	}
	for name, tc := range map[string]struct {
		rule Rule[int]
		want string
	}{
		"number": {e.NumberStmt(func(n []int, _ int) []Finding { return never(t)(n) }, false, code.CharLengthExceedsLimit, e.FmtLimit("%d")), "number_payload is required for this rule"},
		"string array": {e.StringArrayStmt(func(n []int, _ []string) []Finding { return never(t)(n) }, "string_array_payload is required for column type disallow list rule", code.DisabledColumnType, "", e.FmtName("%s")),
			"string_array_payload is required for column type disallow list rule"},
		"naming": {e.NamingRule(func([]int, NamingConfig) ([]Finding, error) { return nil, nil }, code.NamingTableConventionMismatch, "naming_payload is required for naming table rule", "table", true, BacktickName),
			"naming_payload is required for naming table rule"},
		"case":     {e.NamingIdentifierCase(func(n []int, _ CaseConfig) []Finding { return never(t)(n) }, false), "naming_case_payload is required for this rule"},
		"required": {e.ColumnRequired(ColumnRequiredConfig[int]{}), "string_array_payload is required for column required rule"},
	} {
		_, err := tc.rule(testInput(Payload{}, "SELECT 1;"))
		if err == nil || err.Error() != tc.want {
			t.Errorf("%s: error %v, want %q", name, err, tc.want)
		}
	}

	// A comment rule needs its payload only once it has a finding.
	comment := func(findings []Finding) Rule[int] {
		return e.ColumnComment(func(*Input[int], bool, int) []Finding { return findings }, 0, false, func(f Finding) string { return f.Name })
	}
	if out, err := comment(nil)(testInput(Payload{}, "SELECT 1;")); err != nil || out != nil {
		t.Errorf("no finding: %v, %v", out, err)
	}
	if _, err := comment([]Finding{{Code: ColumnCommentMissing}})(testInput(Payload{}, "SELECT 1;")); err == nil || err.Error() != "comment_convention_payload is required for column comment rule" {
		t.Errorf("finding without payload: %v", err)
	}
}

func TestEngineRendering(t *testing.T) {
	e := NewEngine(EngineOptions[int]{Mode: PosFindingOrFirstLine})

	naming := e.NamingRule(func(nodes []int, cfg NamingConfig) ([]Finding, error) {
		return []Finding{{Code: NameMismatch, Name: "Bad"}, {Code: NameTooLong, Name: "Long"}}, nil
	}, code.NamingTableConventionMismatch, "", "table", true, BacktickName)
	out, err := naming(testInput(Payload{Naming: &NamingPayload{Format: "^[a-z]+$"}}, "CREATE TABLE Bad;"))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"`Bad` mismatches table naming convention, naming format should be \"^[a-z]+$\"",
		"`Long` mismatches table naming convention, its length should be within 63 characters",
	}
	if len(out) != 2 || out[0].Content != want[0] || out[1].Content != want[1] {
		t.Errorf("naming advice = %+v", out)
	}
	if _, err := naming(testInput(Payload{Naming: &NamingPayload{Format: "("}}, "SELECT 1;")); err == nil || !strings.HasPrefix(err.Error(), `failed to compile regex format "(": `) {
		t.Errorf("invalid pattern: %v", err)
	}

	upper := e.NamingIdentifierCase(func([]int, CaseConfig) []Finding { return []Finding{{Name: "c"}} }, true)
	out, err = upper(testInput(Payload{}, "SELECT 1;"))
	if err != nil || len(out) != 1 || out[0].Content != `Identifier "c" should be upper case` || out[0].Code != code.NamingCaseMismatch {
		t.Errorf("identifier case = %+v, %v", out, err)
	}

	compat := e.BackwardCompatibility(func(*Input[int]) []Finding {
		return []Finding{{Code: IncompatibleDropTable, Name: "t"}, {Code: IncompatibleDropMaybeNewTable, Name: "u"}, {Code: NameMismatch}}
	}, map[Code]CompatEntry{
		IncompatibleDropTable:         {Code: code.CompatibilityDropTable, Format: "Drop table %s"},
		IncompatibleDropMaybeNewTable: {Code: code.CompatibilityDropTable, Format: "Drop table %s", Warning: true},
	}, func(_ Statement[int], f Finding, format string) string {
		return strings.Replace(format, "%s", f.Name, 1)
	})
	out, _ = compat(testInput(Payload{}, "DROP TABLE t;"))
	if len(out) != 2 || out[0].Warning || !out[1].Warning || out[1].Content != "Drop table u" {
		t.Errorf("compatibility advice = %+v", out)
	}

	template := e.TemplateNaming(TemplateNamingConfig[int]{
		FnNoErr: func([]int, TemplateConfig, Schema) []Finding {
			return []Finding{{Code: PatternInvalid, Detail: "bad"}, {Code: NameMismatch, Table: "t", Name: "i", Pattern: "^idx$"}}
		},
		Code: code.NamingIndexConventionMismatch, Kind: "Index",
	})
	out, _ = template(testInput(Payload{Naming: &NamingPayload{Format: "^idx$"}}, "CREATE INDEX i ON t (a);"))
	if len(out) != 2 || out[0].Title != "Internal error for index naming convention rule" || out[0].Code != code.Internal ||
		out[1].Title != "" || out[1].Content != `Index in table "t" mismatches the naming convention, expect "^idx$" but found "i"` {
		t.Errorf("template advice = %+v", out)
	}
	in := testInput(Payload{Naming: &NamingPayload{Format: "{{column_list}}_{{referenced_table}}"}}, "CREATE INDEX i ON t (a);")
	in.Type = "NAMING_INDEX_IDX"
	if _, err := template(in); err == nil || err.Error() != "invalid template {{referenced_table}} for rule NAMING_INDEX_IDX" {
		t.Errorf("template error = %v", err)
	}
	in.Type = "NAMING_INDEX_FK"
	if got := UnknownTemplateToken(in.Type, "{{referencing_table}}{{referencing_column}}{{referenced_table}}{{referenced_column}}"); got != "" {
		t.Errorf("unknown token = %q", got)
	}
}

func TestEngineNilSchemaPanics(t *testing.T) {
	e := NewEngine(EngineOptions[int]{})
	e.AddMySQLFamily(MySQLFamilyRules[int]{
		DefinesColumn: func(int) bool { return true },
		ColumnNoNull:  func([]int, Schema) []Finding { return nil },
	})
	defer func() {
		if recover() == nil {
			t.Error("COLUMN_NO_NULL without a final snapshot did not fail")
		}
	}()
	_, _ = e.rules["COLUMN_NO_NULL"](testInput(Payload{}, "CREATE TABLE t (a INT);"))
}

func TestEnginePriorBackup(t *testing.T) {
	e := NewEngine(EngineOptions[int]{})
	line1 := &Position{Line: 1}
	rule := e.PriorBackup(PriorBackupConfig[int]{
		Check: func(_ *Input[int], facts PriorBackupFacts) ([]Finding, error) {
			return []Finding{
				{Code: PriorBackupDatabaseMissing, Name: facts.Database},
				{Code: PriorBackupScriptTooLarge, Value: "100"},
				{Code: PriorBackupMixedDDLAndDML, Statement: 1},
			}, nil
		},
		Render: func(_ []Statement[int], _ []int, f Finding) (code.Code, string, *Position, bool) {
			if f.Code == PriorBackupScriptTooLarge {
				return code.BuiltinPriorBackupCheck, "custom too large " + f.Value, line1, true
			}
			return 0, "", nil, false
		},
		DefaultPos: line1,
		MixedLine:  func(stmt Statement[int]) int { return stmt.BaseLine() },
	})
	in := testInput(Payload{}, "CREATE TABLE t (a INT);\n", "\n\nDELETE FROM t;")
	in.PriorBackup = &PriorBackupFacts{Database: "bbdataarchive"}
	out, err := rule(in)
	if err != nil {
		t.Fatal(err)
	}
	want := []Advice{
		{Code: code.DatabaseNotExists, Content: `Need database "bbdataarchive" to do prior backup but it does not exist`, Start: line1},
		{Code: code.BuiltinPriorBackupCheck, Content: "custom too large 100", Start: line1},
		{Code: code.BuiltinPriorBackupCheck, Content: "Prior backup cannot deal with mixed DDL and DML statements", Start: &Position{Line: 1}},
	}
	if len(out) != len(want) {
		t.Fatalf("advice = %+v", out)
	}
	for i := range want {
		if out[i].Code != want[i].Code || out[i].Content != want[i].Content || *out[i].Start != *want[i].Start {
			t.Errorf("advice %d = %+v, want %+v", i, out[i], want[i])
		}
	}
}

func TestEngineColumnRequired(t *testing.T) {
	e := NewEngine(EngineOptions[int]{})
	rule := e.ColumnRequired(ColumnRequiredConfig[int]{
		Fn: func([]int, []string) []Finding {
			return []Finding{{Table: "t", Name: "a"}, {Table: "t", Name: "b"}, {Table: "u", Name: "a"}}
		},
		SameGroup: func(a, b Finding) bool { return a.Table == b.Table },
		QuoteCol:  true,
		Pos:       e.PosStmtStart,
	})
	in := testInput(Payload{StringArray: &StringArrayPayload{List: []string{"a", "b"}}}, "CREATE TABLE t (c INT);")
	in.Statements[0].Start = &Position{Line: 7, Column: 2}
	out, err := rule(in)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 2 || out[0].Content != `Table "t" requires columns: "a", "b"` || out[1].Content != `Table "u" requires columns: "a"` || *out[0].Start != (Position{Line: 7, Column: 2}) {
		t.Errorf("advice = %+v", out)
	}
}
