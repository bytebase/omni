package completion

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/enginetest"
)

// TestFunctionsMatchTheServer holds functions.tsv to the functions the warehouse
// lists, and to where it finds each: a recording writes the file.
func TestFunctionsMatchTheServer(t *testing.T) {
	rows, err := openServer(t, "default").run("SHOW SYSTEM FUNCTIONS")
	require.NoError(t, err)
	var names, inFrom, inSelect []string
	for _, row := range rows {
		if isPlain(row[0]) { // not an operator
			names = append(names, row[0])
			inFrom = append(inFrom, "CREATE OR REPLACE TEMPORARY VIEW omni_probe AS SELECT * FROM "+row[0]+"()")
			inSelect = append(inSelect, "CREATE OR REPLACE TEMPORARY VIEW omni_probe AS SELECT "+row[0]+"() AS a")
		}
	}
	require.Greater(t, len(names), 800)
	answers := ask(t, "default", append(inFrom, inSelect...))
	table, scalar := answers[:len(names)], answers[len(names):]

	var b strings.Builder
	fmt.Fprintf(&b, "# The functions SHOW SYSTEM FUNCTIONS lists and where each is found: scalar in an expression, table in FROM, both in either.\n")
	fmt.Fprintf(&b, "# Written by a recording of TestFunctionsMatchTheServer.\n")
	for i, name := range names {
		isTable := table[i] != "UNRESOLVABLE_TABLE_VALUED_FUNCTION" && table[i] != "NOT_A_TABLE_FUNCTION"
		isScalar := scalar[i] != "UNRESOLVED_ROUTINE" && scalar[i] != "NOT_A_SCALAR_FUNCTION"
		use := "neither"
		switch {
		case isTable && isScalar:
			use = "both"
		case isTable:
			use = "table"
		case isScalar:
			use = "scalar"
		}
		fmt.Fprintf(&b, "%s\t%s\n", name, use)
	}
	const file = "../internal/builtins/functions.tsv"
	if enginetest.Recording(t) {
		require.NoError(t, os.WriteFile(file, []byte(b.String()), 0o644))
		return
	}
	recorded, err := os.ReadFile(file)
	require.NoError(t, err)
	require.Equal(t, b.String(), string(recorded))
}
