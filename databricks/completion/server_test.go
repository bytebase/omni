package completion

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/databricks/databricks-sdk-go"
	"github.com/databricks/databricks-sdk-go/service/sql"
	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/databricks/internal/testcontainer"
)

// server runs statements on the recorded warehouse.
type server struct {
	client *databricks.WorkspaceClient
	schema string
}

func openServer(t *testing.T, schema string) *server {
	t.Helper()
	return &server{client: testcontainer.Open(t), schema: schema}
}

func (s *server) run(statement string) ([][]string, error) {
	response, err := s.client.StatementExecution.ExecuteStatement(context.Background(), sql.ExecuteStatementRequest{
		Statement: statement, WarehouseId: testcontainer.WarehouseID, Catalog: testcontainer.Catalog, Schema: s.schema, WaitTimeout: "50s",
	})
	if err != nil {
		return nil, err
	}
	if response.Status.State != sql.StatementStateSucceeded {
		message := ""
		if response.Status.Error != nil {
			message = response.Status.Error.Message
		}
		return nil, fmt.Errorf("%s: %s", response.Status.State, message)
	}
	if response.Result == nil {
		return nil, nil
	}
	return response.Result.DataArray, nil
}

// perScript is how many statements one script asks about, few enough to be done
// within the wait of one request.
const perScript = 50

// ask returns the error condition each statement meets, "" when it runs. A
// script runs them one after another and catches their errors, so many of them
// cost one request; it is a session of its own, whose temporary views no other
// sees. A write that meets another script's, and a time after the last write,
// have found their names, and count as statements that run. A warehouse runs ten
// scripts at once. A tape replays a client's requests in order, so each script
// has its own client.
func ask(t *testing.T, schema string, statements []string) []string {
	t.Helper()
	out := make([]string, len(statements))
	limit := make(chan struct{}, 10)
	var wg sync.WaitGroup
	for from := 0; from < len(statements); from += perScript {
		chunk := statements[from:min(from+perScript, len(statements))]
		s := openServer(t, schema)
		wg.Go(func() {
			limit <- struct{}{}
			defer func() { <-limit }()
			rows, err := s.run(script(chunk))
			if err != nil || len(rows) != 1 {
				t.Errorf("a script of %d statements: %d rows, %v", len(chunk), len(rows), err)
				return
			}
			for line := range strings.Lines(rows[0][0]) {
				var pos int
				var condition string
				if _, err := fmt.Sscan(line, &pos, &condition); err != nil {
					t.Errorf("answer %q: %v", line, err)
					return
				}
				out[from+pos] = condition
			}
		})
	}
	wg.Wait()
	require.False(t, t.Failed())
	return out
}

func script(statements []string) string {
	quoted := make([]string, len(statements))
	for i, statement := range statements {
		quoted[i] = "'" + strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(statement) + "'"
	}
	return `BEGIN
  DECLARE answers STRING DEFAULT '';
  DECLARE met STRING;
  FOR ask AS SELECT pos, col FROM posexplode(array(` + strings.Join(quoted, ",\n    ") + `)) DO
    BEGIN
      DECLARE EXIT HANDLER FOR SQLEXCEPTION
      BEGIN
        GET DIAGNOSTICS CONDITION 1 met = CONDITION_IDENTIFIER;
        IF NOT coalesce(met, '') RLIKE '^DELTA_(CONCURRENT|METADATA_CHANGED|TIMESTAMP_GREATER_THAN_COMMIT)' THEN
          SET answers = answers || ask.pos || ' ' || coalesce(met, 'UNNAMED') || '\n';
        END IF;
      END;
      EXECUTE IMMEDIATE ask.col;
    END;
  END FOR;
  SELECT answers;
END`
}
