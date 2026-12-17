package parser

import "testing"

func TestParseExpr(t *testing.T) {
	for text, want := range map[string]bool{
		"'a,b'":             true,
		"CURRENT_TIMESTAMP": true,
		"(uuid())":          true,
		"`a` + 1 > 0":       true,
		"":                  false,
		"a, b":              false,
		"1 AS x":            false,
		"SELECT 1":          false,
		"1; SELECT 2":       false,
		"1)":                false,
		"'a":                false,
		"a COLLATE nosuch":  false,
	} {
		if _, err := ParseExpr(text); (err == nil) != want {
			t.Errorf("ParseExpr(%q) error = %v, want accepted = %v", text, err, want)
		}
	}
}

func TestParseDataType(t *testing.T) {
	for text, want := range map[string]string{
		"varchar(64)": "VARCHAR",
		"char(5) character set latin1 collate latin1_bin": "CHAR",
		"enum('a','b')": "ENUM",
		"int unsigned":  "INT",
		"":              "",
		"int, b int":    "",
		"int NOT NULL":  "",
		"enum('a":       "",
		"nosuch":        "",
	} {
		got := ""
		dt, err := ParseDataType(text)
		if err == nil {
			got = dt.Name
		}
		if got != want {
			t.Errorf("ParseDataType(%q) = %q, %v, want %q", text, got, err, want)
		}
	}
}
