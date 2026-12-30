package completion

import (
	_ "embed"
	"strings"
	"sync"
)

// functionsTSV is Snowflake's function index as
// snowflake/completion/cmd/docsfunctions recorded it.
//
//go:embed functions.tsv
var functionsTSV string

// informationSchema is the schema every database has. Its table functions are
// called with it: TABLE(INFORMATION_SCHEMA.QUERY_HISTORY()).
//
// https://docs.snowflake.com/en/sql-reference/info-schema
const informationSchema = "INFORMATION_SCHEMA"

type builtin struct {
	name    string
	schema  string // the schema an account needs in the call, usually empty
	comment string
}

// builtinFunctions returns the functions of functionsTSV.
var builtinFunctions = sync.OnceValue(func() []builtin {
	var out []builtin
	for _, line := range strings.Split(functionsTSV, "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		row := strings.SplitN(line, "\t", 3)
		out = append(out, builtin{name: row[0], schema: row[1], comment: row[2]})
	}
	return out
})
