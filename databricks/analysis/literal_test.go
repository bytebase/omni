package analysis

import (
	"context"
	"encoding/hex"
	"strings"
	"testing"

	"github.com/databricks/databricks-sdk-go/service/sql"
	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/databricks/internal/testcontainer"
)

// TestLiteralsMatchTheServer holds each literal to the value the warehouse reads
// it as.
func TestLiteralsMatchTheServer(t *testing.T) {
	texts := []string{
		"", "it's", `a\b`, `\%\_`, `\u0041\x41`, "l1\nl2\r\tx", "a\x00b\x1a", "😀é\ufeff",
		"${x} ${env:HOME} $$ {{y}} :p ?", " -- c /* d */ ;", "`\"",
	}
	values := [][]byte{{}, {0}, {0, 0xff, 'A'}, []byte("it's")}

	var columns, want []string
	for _, text := range texts {
		literal, err := Engine.StringLiteral(text)
		require.NoError(t, err)
		columns = append(columns, "hex("+literal+")")
		want = append(want, hex.EncodeToString([]byte(text)))
	}
	for _, value := range values {
		columns = append(columns, "hex("+Engine.BytesLiteral(value)+")")
		want = append(want, hex.EncodeToString(value))
	}
	columns = append(columns, "to_json(struct(1 AS "+Engine.QuoteIdentifier("a`b.c D")+"))")
	want = append(want, "{\"a`b.c D\":1}")

	response, err := testcontainer.Open(t).StatementExecution.ExecuteStatement(context.Background(), sql.ExecuteStatementRequest{
		Statement: "SELECT " + strings.Join(columns, ", "), WarehouseId: testcontainer.WarehouseID, Catalog: testcontainer.Catalog, WaitTimeout: "50s",
	})
	require.NoError(t, err)
	require.Equal(t, sql.StatementStateSucceeded, response.Status.State, "%+v", response.Status.Error)
	got := response.Result.DataArray[0]
	for i := range got[:len(got)-1] {
		got[i] = strings.ToLower(got[i])
	}
	require.Equal(t, want, got)
}
