package analysis

import (
	"errors"
	"testing"

	"github.com/bytebase/omni/analysis"
)

func TestSingleLine(t *testing.T) {
	tests := []struct {
		name, statement, want string
	}{
		{"lines", "ALTER TABLE\n  t\n  ADD COLUMN c INT,\n\tADD COLUMN d INT", "ALTER TABLE t ADD COLUMN c INT, ADD COLUMN d INT"},
		{"string keeps its spaces", "ALTER TABLE t ADD COLUMN c VARCHAR(9) DEFAULT 'a  b' COMMENT \"x\ty\"", "ALTER TABLE t ADD COLUMN c VARCHAR(9) DEFAULT 'a  b' COMMENT \"x\ty\""},
		{"quoted names", "ALTER TABLE `db`.`my  t`\nADD `c  1` INT", "ALTER TABLE `db`.`my  t` ADD `c  1` INT"},
		{"line comments", "ALTER TABLE t ADD a INT -- note\n, ADD b INT # more\n, ADD c INT", "ALTER TABLE t ADD a INT , ADD b INT , ADD c INT"},
		{"comment markers in a string", "ALTER TABLE t COMMENT 'a -- b # c /* d'", "ALTER TABLE t COMMENT 'a -- b # c /* d'"},
		{"block comment", "ALTER TABLE t /* x\n y */ ADD a INT", "ALTER TABLE t /* x y */ ADD a INT"},
		{"unclosed comment", "ALTER TABLE t ADD a INT /*", "ALTER TABLE t ADD a INT /*"},
		{"executable comment", "ALTER TABLE t ADD a INT /*!50100 COMMENT 'x  y' */", "ALTER TABLE t ADD a INT /*!50100 COMMENT 'x  y' */"},
		{"MariaDB executable comment", "ALTER TABLE t ADD a INT /*M!100100 COMMENT 'x  y'\n */", "ALTER TABLE t ADD a INT /*M!100100 COMMENT 'x  y' */"},
		{"lexer failure", "ALTER TABLE t COMMENT 'a\n  b", "ALTER TABLE t COMMENT 'a b"},
	}
	for _, tc := range tests {
		got, err := Engine.SingleLine(tc.statement)
		if err != nil || got != tc.want {
			t.Errorf("%s: SingleLine = %q, %v; want %q", tc.name, got, err, tc.want)
		}
	}

	_, err := Engine.SingleLine("ALTER TABLE t ADD c VARCHAR(9) DEFAULT 'a\rb'")
	var lineBreak *analysis.LineBreakError
	if !errors.As(err, &lineBreak) || lineBreak.Token != "'a\rb'" {
		t.Errorf("SingleLine of a quoted line break = %v, want a LineBreakError for 'a\\rb'", err)
	}
}
