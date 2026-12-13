package validate

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
)

// TestResolverPasses holds resolves.go to OceanBase: after everything it says the resolver
// passes, the resolver still comes to a LEAVE of a label that isn't there and refuses the
// program with 1308. One thing at which it stopped would have it create the program.
func TestResolverPasses(t *testing.T) {
	o := startRoutineValidationOracle(t)
	mustExecRoutineOracle(t, o, "CREATE TABLE t (id INT PRIMARY KEY, v INT)")

	vars := []string{"i", "n", "f", "b", "s", "x", "d", "dt", "tm", "@u", "1", "1.5", "'a'", "NULL"}
	const params = "i INT, n DECIMAL(10,2), f DOUBLE, b BOOL, s VARCHAR(20), x TEXT, d DATE, dt DATETIME, tm TIME"
	program := func(stmts []string) string {
		return "CREATE PROCEDURE p(" + params + ") BEGIN " + strings.Join(stmts, "; ") + "; LEAVE nowhere; END"
	}
	check := func(name string, stmts []string) {
		t.Run(name, func(t *testing.T) {
			sql := program(stmts)
			if got := engineCode(t, o, sql); got != 1308 {
				t.Errorf("OceanBase answered %d, want 1308", got)
			}
			if got := omniCode(sql); got != 1308 {
				t.Errorf("omni answered %d, want 1308", got)
			}
		})
	}

	for _, name := range slices.Sorted(maps.Keys(plainFunctions)) {
		var stmts []string
		for n := plainFunctions[name][0]; n <= plainFunctions[name][1]; n++ {
			// Each variable in each place, the others beside it.
			for at := range max(n, 1) {
				for k := range vars {
					args := make([]string, n)
					for i := range args {
						args[i] = vars[(k+(i-at)*5+len(vars)*5)%len(vars)]
					}
					stmts = append(stmts, fmt.Sprintf("SET @r = %s(%s)", name, strings.Join(args, ", ")))
					if n == 0 {
						break
					}
				}
			}
		}
		check(name, stmts)
	}

	for _, op := range []string{"+", "-", "*", "/", "DIV", "%", "=", "<=>", "<>", "<", ">", "<=", ">=", "AND", "OR", "XOR", "&", "|", "^", "<<", ">>", "LIKE"} {
		var stmts []string
		for _, a := range vars {
			for _, b := range vars {
				stmts = append(stmts, fmt.Sprintf("SET @r = %s %s %s", a, op, b))
			}
		}
		check(op, stmts)
	}

	var forms []string
	for _, a := range vars {
		for _, form := range []string{"-%s", "+%s", "~%s", "NOT %s", "(%s)", "%s IS NULL", "%s IS NOT TRUE", "%s IN (1, 'a', i)", "%s BETWEEN i AND s",
			"CASE %s WHEN 1 THEN s ELSE d END", "CASE WHEN %s THEN i ELSE s END", "(SELECT %s)", "%s + (SELECT 1, 2 FROM nosuch)"} {
			forms = append(forms, "SET @r = "+fmt.Sprintf(form, a))
		}
		forms = append(forms, "SET @r = EXISTS (SELECT 1 FROM nosuch)", "SET i = "+a, "SET s = "+a, "SET d = "+a, "IF "+a+" THEN SET @r = 1; END IF")
	}
	check("other forms", forms)

	var types []string
	for _, name := range slices.Sorted(maps.Keys(plainTypes)) {
		if name == "varchar" {
			name += "(9)"
		}
		stmts := []string{"DECLARE z " + name}
		for _, a := range vars {
			stmts = append(stmts, "SET z = "+a, "SET @r = z = "+a, "SET @r = "+a+" + z", "SET @r = CONCAT(z, "+a+")")
		}
		types = append(types, "BEGIN "+strings.Join(stmts, "; ")+"; SET i = z; SET s = z; SET d = z; END")
	}
	check("types", types)

	check("statements", []string{
		"SELECT * FROM nosuch", "SELECT nosuch FROM t", "SELECT nosuch(1)", "SELECT id, v INTO i, s FROM t", "SELECT id INTO i, s FROM t",
		"SELECT 1 LIMIT i", "SELECT 1 LIMIT 1, s", "SELECT 1 LIMIT d OFFSET x", "DELETE FROM t LIMIT i", "INSERT INTO t VALUES ((SELECT 1 LIMIT i), 1)", "SET @r = (SELECT 1 LIMIT i)",
		"BEGIN DECLARE c CURSOR FOR SELECT 1 LIMIT i; END",
		"INSERT INTO nosuch VALUES (i, s)", "INSERT INTO t VALUES (1)", "REPLACE INTO t VALUES (i, s)", "UPDATE t SET nosuch = i", "DELETE FROM nosuch WHERE id = i",
		"CREATE TABLE t (a INT, a INT)", "CREATE TEMPORARY TABLE z (a INT)", "ALTER TABLE nosuch ADD COLUMN a INT", "DROP TABLE nosuch", "TRUNCATE TABLE nosuch", "RENAME TABLE nosuch TO t",
		"CREATE INDEX i ON nosuch (a)", "DROP INDEX nosuch ON t", "CREATE VIEW w AS SELECT * FROM nosuch", "DROP VIEW nosuch",
		"START TRANSACTION", "COMMIT", "ROLLBACK", "SAVEPOINT a", "SET TRANSACTION ISOLATION LEVEL READ COMMITTED",
		"PREPARE s FROM @u", "EXECUTE s USING @u", "DEALLOCATE PREPARE s",
		"SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = s", "RESIGNAL", "GET DIAGNOSTICS CONDITION 1 s = MESSAGE_TEXT",
		"CALL nosuch()", "CALL nosuch(i, @u)",
	})
}

// TestSystemVariables holds systemVariables to OceanBase: it has each of them, and lists no
// other.
func TestSystemVariables(t *testing.T) {
	o := startRoutineValidationOracle(t)
	var stmts []string
	for _, name := range slices.Sorted(maps.Keys(systemVariables)) {
		stmts = append(stmts, "SET "+name+" = 1", "SET @r = @@"+name)
	}
	if got := engineCode(t, o, "CREATE PROCEDURE p() BEGIN "+strings.Join(stmts, "; ")+"; LEAVE nowhere; END"); got != 1308 {
		t.Errorf("OceanBase answered %d to a SET of every system variable before a bad LEAVE, want 1308", got)
	}
	rows, err := o.db.QueryContext(o.ctx, "SELECT LOWER(VARIABLE_NAME) FROM information_schema.SESSION_VARIABLES ORDER BY 1")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	listed := 0
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		listed++
		if !systemVariables[name] {
			t.Errorf("OceanBase has a system variable %s", name)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if listed == 0 {
		t.Error("OceanBase lists no system variable")
	}
}
