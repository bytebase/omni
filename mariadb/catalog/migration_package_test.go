package catalog

import (
	"strings"
	"testing"
)

func TestGeneratePackageDDL(t *testing.T) {
	const spec = "CREATE PACKAGE p FUNCTION f() RETURNS INT;\nEND;\n"
	const body = "CREATE PACKAGE BODY p FUNCTION f() RETURNS INT RETURN 1;\nEND;\n"
	// A migration qualifies what it creates, as it does what it drops.
	qualified := strings.NewReplacer("PACKAGE p ", "PACKAGE `app`.`p` ", "BODY p ", "BODY `app`.`p` ", "PACKAGE \"p\"", "PACKAGE `app`.`p`").Replace
	for _, tc := range []struct {
		name, from, to, want string
	}{
		{"add", "", spec + body, spec + body},
		{"drop", spec + body, "", "DROP PACKAGE `app`.`p`;\n"},
		{"add a body", spec, spec + body, body},
		{"drop the body", spec + body, spec, "DROP PACKAGE BODY `app`.`p`;\n"},
		{"change the body", spec + body, spec + strings.Replace(body, "1", "2", 1), "DROP PACKAGE BODY `app`.`p`;\n" + strings.Replace(body, "1", "2", 1)},
		// Replacing the specification drops the body, which is created again.
		{"change the specification", spec + body, strings.Replace(spec, "INT", "BIGINT", 1) + body, "DROP PACKAGE `app`.`p`;\n" + strings.Replace(spec, "INT", "BIGINT", 1) + body},
		{"unchanged", spec + body, spec + body, ""},
		{
			"framed by its sql_mode", "",
			"SET sql_mode = ORACLE;\nCREATE PACKAGE \"p\" AS PROCEDURE q; END;\n",
			"SET @saved_sql_mode = @@sql_mode;\nSET sql_mode = 'ORACLE';\nDELIMITER ;;\nCREATE PACKAGE \"p\" AS PROCEDURE q; END;;\nDELIMITER ;\n;\nSET sql_mode = @saved_sql_mode;\n",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			from, err := LoadSDL(dbDDL + tc.from)
			if err != nil {
				t.Fatal(err)
			}
			to, err := LoadSDL(dbDDL + tc.to)
			if err != nil {
				t.Fatal(err)
			}
			// SQL ends its last statement without a terminator.
			if got, want := GenerateMigration(from, to, Diff(from, to)).SQL(), qualified(strings.TrimSuffix(tc.want, ";\n")); got != want {
				t.Errorf("got:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}
