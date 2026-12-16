package driver

import (
	"context"

	gocql "github.com/apache/cassandra-gocql-driver/v2"

	"github.com/bytebase/omni/cassandra/internal/testcontainer"
)

// tapeClient adapts *testcontainer.Client to the driver's client interface so
// tape replays exercise the same StreamPage code path as liveClient.
type tapeClient struct {
	*testcontainer.Client
	// omitDefaultPageSize maps defaultStreamPageSize to 0 for pre-existing
	// tapes recorded when uncapped queries sent pageSize=0.
	omitDefaultPageSize bool
}

var _ client = (*tapeClient)(nil)

func (c *tapeClient) StreamPage(
	ctx context.Context,
	statement string,
	pageSize int,
	pageState []byte,
	onHeader func(columns []gocql.ColumnInfo) error,
	onRow func(row gocql.RowData) (bool, error),
) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	tapePageSize := pageSize
	if c.omitDefaultPageSize && pageSize == defaultStreamPageSize {
		tapePageSize = 0
	}
	columns, rows, nextPageState, err := c.Client.Query(ctx, statement, tapePageSize, pageState)
	if err != nil {
		return nil, err
	}
	if onHeader != nil {
		if err := onHeader(columns); err != nil {
			return nil, err
		}
	}
	for _, row := range rows {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		cont, err := onRow(row)
		if err != nil {
			return nil, err
		}
		if !cont {
			return nil, nil
		}
	}
	return nextPageState, nil
}
