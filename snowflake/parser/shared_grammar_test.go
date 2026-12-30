package parser

import "testing"

// TestSharedGrammar pins the grammar the server reads alike for many objects,
// whatever the objects' pages write. Every verdict is a real account's.
func TestSharedGrammar(t *testing.T) {
	for _, c := range []struct {
		rule           string
		accept, refuse []string
	}{
		{"any property name and value", []string{
			"CREATE WAREHOUSE w zzz = 1",
			"ALTER USER u SET zzz = (a, b)",
			"ALTER COMPUTE POOL p UNSET zzz",
		}, []string{
			"CREATE WAREHOUSE w zzz",
			"CREATE WAREHOUSE w zzz =",
			"ALTER COMPUTE POOL p UNSET zzz = 1",
		}},
		{"a CREATE's tags come after its properties, and once", []string{
			"CREATE STAGE s COMMENT = 'c' WITH TAG (t = 'v')",
			"CREATE ROLE r COMMENT = 'c' TAG (t = 'v')",
		}, []string{
			"CREATE STAGE s WITH TAG (t = 'v') COMMENT = 'c'",
			"CREATE ROLE r TAG (t = 'v') TAG (u = 'v')",
			"CREATE ROLE r TAG ()",
		}},
		{"an ALTER's tags stand alone, without parentheses", []string{
			"ALTER WAREHOUSE w SET TAG t = 'v', u = 'v'",
			"ALTER WAREHOUSE w UNSET TAG t, u",
		}, []string{
			"ALTER WAREHOUSE w SET TAG (t = 'v')",
			"ALTER WAREHOUSE w UNSET TAG (t)",
			"ALTER COMPUTE POOL p SET MIN_NODES = 1 TAG t = 'v'",
		}},
		{"a stage may have no name", []string{
			"SELECT * FROM @",
			"LIST @",
		}, []string{
			"CREATE EXTERNAL TABLE t LOCATION =",
		}},
		{"a service's properties come before its specification or after it", []string{
			"CREATE SERVICE s IN COMPUTE POOL p MIN_INSTANCES = 1 FROM SPECIFICATION 'x'",
			"CREATE SERVICE s IN COMPUTE POOL p FROM SPECIFICATION 'x' MIN_INSTANCES = 1",
		}, []string{
			"CREATE SERVICE s IN COMPUTE POOL p MIN_INSTANCES = 1 FROM SPECIFICATION 'x' COMMENT = 'c'",
		}},
		{"a TABLE argument mixes with no other", []string{
			"DROP FUNCTION f(TABLE(INT), TABLE(INT), TABLE(INT))",
			"DROP PROCEDURE p(TABLE(INT))",
		}, []string{
			"DROP FUNCTION f(TABLE(INT), INT)",
		}},
		{"a Windows path in PUT and GET", []string{
			`PUT file://C:\temp\a.csv @~`,
			`GET @~ file://C:\temp\`,
		}, []string{
			`SELECT a://\b`,
			`PUT file:///tmp/a.csv @~ \`,
		}},
	} {
		for _, sql := range c.accept {
			if _, err := Parse(sql); err != nil {
				t.Errorf("%s: %s: %v", c.rule, sql, err)
			}
		}
		for _, sql := range c.refuse {
			if _, err := Parse(sql); err == nil {
				t.Errorf("%s: %s: want an error", c.rule, sql)
			}
		}
	}
}

// TestExecuteDbtProjectWithoutName holds the forms the EXECUTE DBT PROJECT page documents and
// the account refuses to what the page lists.
// https://docs.snowflake.com/en/sql-reference/sql/execute-dbt-project
func TestExecuteDbtProjectWithoutName(t *testing.T) {
	for _, sql := range []string{
		"EXECUTE DBT PROJECT zzz = 1",
		"EXECUTE DBT PROJECT ARGS = run",
		"EXECUTE DBT PROJECT EXTERNAL_ACCESS_INTEGRATIONS = ()",
		"EXECUTE DBT PROJECT ENV_VARS = ('a' = 'b' 'c' = 'd')",
		"EXECUTE DBT PROJECT IMPORTS = (SYSTEM$DBT_GET_LAST_RUN_TARGET())",
	} {
		if _, err := Parse(sql); err == nil {
			t.Errorf("%s: want an error", sql)
		}
	}
}
