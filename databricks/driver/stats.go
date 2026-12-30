package driver

import (
	"context"
	"fmt"
	"math"
	"regexp"
	"strconv"

	"github.com/bytebase/omni/databricks/analysis"
	"github.com/bytebase/omni/driver"
)

// CountAffectedRows returns the planner's estimate of the rows a DML statement
// changes at most, as analysis.AffectedRowsQuery counts them. A USE before the
// statement names where its names are looked up.
func (d *Driver) CountAffectedRows(ctx context.Context, statement string) (int64, error) {
	rows, err := analysis.AffectedRowsQuery(statement)
	if err != nil {
		return 0, err
	}
	request := d.request("EXPLAIN COST "+rows.Query, driver.QueryOptions{Schema: rows.Schema})
	if rows.Catalog != "" {
		request.Catalog = rows.Catalog
	}
	result, err := d.queryRequest(ctx, request)
	if err != nil {
		return 0, err
	}
	if len(result.Rows) != 1 || len(result.Rows[0]) != 1 {
		return 0, fmt.Errorf("unexpected answer to EXPLAIN COST: %d rows", len(result.Rows))
	}
	return plannedRows(result.Rows[0][0].String)
}

// planStatistics is what EXPLAIN COST states of a node of the optimized plan, to
// three digits:
//
//	Filter (id#1L < 100), Statistics(sizeInBytes=4.0 KiB, rowCount=101, ColumnStat: N/A)
var planStatistics = regexp.MustCompile(`Statistics\(sizeInBytes=[0-9.E+]+ [KMGTPE]?i?B(?:, rowCount=([0-9.E+]+))?`)

// plannedRows returns the number of rows of the plan's first node, its result.
func plannedRows(plan string) (int64, error) {
	match := planStatistics.FindStringSubmatch(plan)
	if match == nil {
		return 0, fmt.Errorf("EXPLAIN COST states no statistics")
	}
	if match[1] == "" {
		return 0, fmt.Errorf("the planner has no estimate of the rows")
	}
	rows, err := strconv.ParseFloat(match[1], 64)
	if err != nil {
		return 0, fmt.Errorf("unexpected number of rows %q: %w", match[1], err)
	}
	if rows >= math.MaxInt64 {
		return math.MaxInt64, nil
	}
	return int64(rows), nil
}
