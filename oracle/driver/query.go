package driver

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/bytebase/omni/analysis"
	omnidriver "github.com/bytebase/omni/driver"
	oracleanalysis "github.com/bytebase/omni/oracle/analysis"
	"github.com/bytebase/omni/oracle/ast"
	"github.com/bytebase/omni/oracle/parser"
	goora "github.com/sijms/go-ora/v2"
)

var _ omnidriver.StreamSession = (*session)(nil)

// Query runs each non-empty statement of script in order on the session's
// connection, skipping SQL*Plus commands. Errors wrapping server errors unwrap to the client's own error
// type. Masking is not applied: an Oracle query result carries no masking
// request of its own, and the caller masks.
func (s *session) Query(ctx context.Context, script string, opts omnidriver.QueryOptions) ([]*omnidriver.Result, error) {
	return omnidriver.CollectResults(ctx, s, script, opts)
}

// QueryStream runs each non-empty statement of script in order on the session's
// connection, skipping SQL*Plus commands, and streams rows into stream without
// materializing Result.Rows.
func (s *session) QueryStream(ctx context.Context, script string, opts omnidriver.QueryOptions, stream omnidriver.ResultStream) error {
	parsed, err := parser.ParseScript(withoutSQLPlusCommands(script))
	if err != nil {
		return err
	}
	type preparedStmt struct {
		text        string
		returnsData bool
	}
	var prepared []preparedStmt
	for _, statement := range parsed {
		if statement.Node == nil {
			continue
		}
		text := statement.Text
		if !opts.Explain && opts.Limit > 0 {
			text = limitStatement(text, opts.Limit, s.driver.engineVersion)
		}
		// The statement's shape decides how it runs, not the read-only
		// validator: a SELECT that declares PL/SQL inline is refused read-only,
		// and still returns its rows.
		returnsData := false
		switch statement.Node.(type) {
		case *ast.SelectStmt, *ast.ExplainPlanStmt:
			returnsData = true
		}
		prepared = append(prepared, preparedStmt{
			text:        text,
			returnsData: returnsData,
		})
	}
	if len(prepared) == 0 {
		return nil
	}

	for stmtIdx, stmt := range prepared {
		// The session is the caller's, so the schema is set on every statement
		// rather than once: a script that switches it switches for the next.
		if opts.Schema != "" {
			if _, err := s.conn.ExecContext(ctx, fmt.Sprintf("ALTER SESSION SET CURRENT_SCHEMA = %s", quoteIdent(opts.Schema))); err != nil {
				return err
			}
			s.schemaApplied = true
		}
		startTime := time.Now()
		var stop bool
		var streamErr error
		if opts.Explain {
			stop, streamErr = s.streamExplain(ctx, stmtIdx, stmt.text, opts, stream, startTime)
		} else {
			stop, streamErr = s.streamStatement(ctx, stmtIdx, stmt.text, stmt.returnsData, false, nil, opts.MaxResultBytes, stream, startTime)
		}
		if streamErr != nil {
			return streamErr
		}
		if stop {
			break
		}
	}
	return nil
}

// limitStatement bounds the rows statement returns. The rewrite reads the
// statement's first keyword, so a leading comment is set aside and put back
// around the bounded statement; a statement the rewrite refuses falls back to
// the ROWNUM wrapper, as it does in Bytebase.
func limitStatement(statement string, limit int, engineVersion string) string {
	start := skipSpaceAndComments(statement)
	prefix, body := statement[:start], statement[start:]
	// An unchanged result is the rewrite's own answer for a statement it leaves
	// alone, such as a sequence read from DUAL; only an error falls back.
	if rewritten, err := oracleanalysis.RewriteResultLimit(body, limit, engineVersion); err == nil {
		return prefix + rewritten
	}
	return prefix + oracleanalysis.RowNumResultLimit(body, limit)
}

// streamExplain plans statement and streams the plan, in the requested format.
func (s *session) streamExplain(
	ctx context.Context,
	stmtIdx int,
	statement string,
	opts omnidriver.QueryOptions,
	stream omnidriver.ResultStream,
	startTime time.Time,
) (stop bool, streamErr error) {
	statementID := s.driver.nextStatementID()
	if _, err := s.conn.ExecContext(ctx, fmt.Sprintf("EXPLAIN PLAN SET STATEMENT_ID = '%s' FOR %s", statementID, statement)); err != nil {
		if cbErr := stream.OnResultStart(omnidriver.ResultHeader{
			StatementIndex: stmtIdx,
			Statement:      statement,
		}); cbErr != nil {
			return false, cbErr
		}
		if cbErr := stream.OnResultEnd(omnidriver.ResultEnd{
			Err:     err,
			Latency: time.Since(startTime),
		}); cbErr != nil {
			return false, cbErr
		}
		return true, nil
	}
	asJSON := isJSONExplainFormat(opts.ExplainFormat)
	planQuery := fmt.Sprintf(textPlanQuery, statementID, statementID)
	format := "TEXT"
	if asJSON {
		planQuery = fmt.Sprintf(planStepsQuery, statementID)
		format = "JSON"
	}
	// Oracle plans a statement without running it.
	return s.streamStatement(ctx, stmtIdx, planQuery, true, asJSON, &omnidriver.Plan{Format: format}, opts.MaxResultBytes, stream, startTime)
}

// streamStatement runs one statement and streams its rows or affected count.
func (s *session) streamStatement(
	ctx context.Context,
	stmtIdx int,
	statement string,
	returnsData, planDocument bool,
	plan *omnidriver.Plan,
	maxResultBytes int64,
	stream omnidriver.ResultStream,
	startTime time.Time,
) (stop bool, streamErr error) {
	if !returnsData {
		sqlResult, err := s.conn.ExecContext(ctx, statement)
		if cbErr := stream.OnResultStart(omnidriver.ResultHeader{
			StatementIndex: stmtIdx,
			Statement:      statement,
		}); cbErr != nil {
			return false, cbErr
		}
		if err != nil {
			if cbErr := stream.OnResultEnd(omnidriver.ResultEnd{
				Err:     err,
				Latency: time.Since(startTime),
			}); cbErr != nil {
				return false, cbErr
			}
			return true, nil
		}
		// A DDL statement reports no affected rows.
		affected, err := sqlResult.RowsAffected()
		if err != nil {
			affected = 0
		}
		if cbErr := stream.OnResultEnd(omnidriver.ResultEnd{
			AffectedRows: &affected,
			Latency:      time.Since(startTime),
			Plan:         plan,
		}); cbErr != nil {
			return false, cbErr
		}
		return false, nil
	}

	stmtCtx, cancelStmt := context.WithCancel(ctx)
	defer cancelStmt()
	rows, err := s.conn.QueryContext(stmtCtx, statement)
	if err != nil {
		if cbErr := stream.OnResultStart(omnidriver.ResultHeader{
			StatementIndex: stmtIdx,
			Statement:      statement,
		}); cbErr != nil {
			return false, cbErr
		}
		if cbErr := stream.OnResultEnd(omnidriver.ResultEnd{
			Err:     err,
			Latency: time.Since(startTime),
		}); cbErr != nil {
			return false, cbErr
		}
		return true, nil
	}
	defer func() { _ = rows.Close() }()

	if planDocument {
		res, err := readPlanSteps(rows)
		if err == nil {
			err = rows.Err()
		}
		_ = rows.Close()
		if err != nil {
			if cbErr := stream.OnResultStart(omnidriver.ResultHeader{
				StatementIndex: stmtIdx,
				Statement:      statement,
			}); cbErr != nil {
				return false, cbErr
			}
			if cbErr := stream.OnResultEnd(omnidriver.ResultEnd{
				Err:     err,
				Latency: time.Since(startTime),
			}); cbErr != nil {
				return false, cbErr
			}
			return true, nil
		}
		if cbErr := stream.OnResultStart(omnidriver.ResultHeader{
			StatementIndex: stmtIdx,
			Statement:      statement,
			Columns:        res.Columns,
		}); cbErr != nil {
			return false, cbErr
		}
		if len(res.Rows) > 0 {
			if cbErr := stream.OnRows(res.Rows); cbErr != nil {
				return false, cbErr
			}
		}
		if cbErr := stream.OnResultEnd(omnidriver.ResultEnd{
			Latency: time.Since(startTime),
			Plan:    plan,
		}); cbErr != nil {
			return false, cbErr
		}
		return false, nil
	}

	columnNames, err := rows.Columns()
	if err != nil {
		_ = rows.Close()
		if cbErr := stream.OnResultStart(omnidriver.ResultHeader{
			StatementIndex: stmtIdx,
			Statement:      statement,
		}); cbErr != nil {
			return false, cbErr
		}
		if cbErr := stream.OnResultEnd(omnidriver.ResultEnd{
			Err:     err,
			Latency: time.Since(startTime),
		}); cbErr != nil {
			return false, cbErr
		}
		return true, nil
	}
	columnTypes, err := rows.ColumnTypes()
	if err != nil {
		_ = rows.Close()
		if cbErr := stream.OnResultStart(omnidriver.ResultHeader{
			StatementIndex: stmtIdx,
			Statement:      statement,
		}); cbErr != nil {
			return false, cbErr
		}
		if cbErr := stream.OnResultEnd(omnidriver.ResultEnd{
			Err:     err,
			Latency: time.Since(startTime),
		}); cbErr != nil {
			return false, cbErr
		}
		return true, nil
	}
	columns := make([]omnidriver.Column, len(columnNames))
	for i, columnType := range columnTypes {
		typeName := strings.ToUpper(columnType.DatabaseTypeName())
		if name, ok := wireTypeNames[typeName]; ok {
			typeName = name
		}
		columns[i] = omnidriver.Column{
			Name:     columnNames[i],
			TypeName: typeName,
		}
	}

	if cbErr := stream.OnResultStart(omnidriver.ResultHeader{
		StatementIndex: stmtIdx,
		Statement:      statement,
		Columns:        columns,
	}); cbErr != nil {
		cancelStmt()
		_ = rows.Close()
		return false, cbErr
	}

	truncated, stmtErr, cbErr := s.streamRows(ctx, rows, columns, columnTypes, maxResultBytes, stream)
	if cbErr != nil {
		cancelStmt()
		_ = rows.Close()
		return false, cbErr
	}
	_ = rows.Close()
	if stmtErr != nil {
		if cbErr := stream.OnResultEnd(omnidriver.ResultEnd{
			Err:     stmtErr,
			Latency: time.Since(startTime),
		}); cbErr != nil {
			return false, cbErr
		}
		return true, nil
	}
	if cbErr := stream.OnResultEnd(omnidriver.ResultEnd{
		Truncated: truncated,
		Latency:   time.Since(startTime),
		Plan:      plan,
	}); cbErr != nil {
		return false, cbErr
	}
	return false, nil
}

// localTimeZone returns the zone the session prints a TIMESTAMP WITH LOCAL TIME
// ZONE in, as SESSIONTIMEZONE states it: an offset such as +02:00, or a region
// name such as Europe/Berlin.
func (s *session) localTimeZone(ctx context.Context) (*time.Location, error) {
	var zone string
	if err := s.conn.QueryRowContext(ctx, "SELECT SESSIONTIMEZONE FROM DUAL").Scan(&zone); err != nil {
		return nil, fmt.Errorf("failed to read the session time zone: %w", err)
	}
	return oracleLocation(zone), nil
}

var oracleLocations sync.Map

// oracleLocation reads SESSIONTIMEZONE, which names a zone as an offset or as a
// region such as Europe/Berlin, and leaves a name the system cannot resolve in
// UTC.
func oracleLocation(zone string) *time.Location {
	if zone == "" || zone == "UTC" {
		return time.UTC
	}
	if cached, ok := oracleLocations.Load(zone); ok {
		if location, ok := cached.(*time.Location); ok {
			return location
		}
	}
	var location *time.Location
	if offset, ok := zoneOffset(zone); ok {
		location = time.FixedZone(zone, offset)
	} else if loaded, err := time.LoadLocation(zone); err == nil {
		location = loaded
	} else {
		location = time.UTC
	}
	oracleLocations.Store(zone, location)
	return location
}

// zoneOffset reads SESSIONTIMEZONE's offset spelling, hours and minutes east of
// UTC, with an optional fractional part on the minutes.
func zoneOffset(zone string) (int, bool) {
	if len(zone) < 3 || (zone[0] != '+' && zone[0] != '-') {
		return 0, false
	}
	var hours, minutes int
	if _, err := fmt.Sscanf(zone[1:], "%d:%d", &hours, &minutes); err != nil {
		return 0, false
	}
	offset := hours*3600 + minutes*60
	if zone[0] == '-' {
		offset = -offset
	}
	return offset, true
}

// isJSONExplainFormat reports whether format asks for the plan as a document.
// Oracle states its plan as rows, as SQL*Plus prints it, so the default and
// TEXT keep those rows and only JSON renders them as one document.
func isJSONExplainFormat(format analysis.ExplainFormat) bool {
	return format == analysis.ExplainFormatJSON
}

// planStepsQuery reads the plan Oracle recorded for one EXPLAIN PLAN: a row per
// operator, each naming its parent, which is how Oracle states a plan. The
// columns are what the query-plan viewer reads — the tree's shape, what each
// step does, the object it reads, and what the optimizer expects it to cost.
const planStepsQuery = `SELECT id, parent_id, position, operation, options, object_owner, object_name, object_type, optimizer, cost, cardinality, bytes, partition_start, partition_stop, access_predicates, filter_predicates FROM plan_table WHERE statement_id = '%s' ORDER BY id`

// textPlanQuery is the plan as Oracle prints it: one indented row per operator.
const textPlanQuery = `SELECT LPAD(' ', LEVEL-1) || OPERATION || ' (' || OPTIONS || ')' "Operation", OBJECT_NAME "Object", OPTIMIZER "Optimizer", COST "Cost", CARDINALITY "Cardinality", BYTES "Bytes", PARTITION_START "Partition Start", PARTITION_ID "Partition ID", ACCESS_PREDICATES "Access Predicates" FROM PLAN_TABLE START WITH ID = 0 AND statement_id = '%s' CONNECT BY PRIOR ID=PARENT_ID AND statement_id = '%s' ORDER BY id`

// readPlanSteps returns the plan rows as one JSON array, which is the form the
// query-plan viewer parses; the viewer rebuilds the tree from the parent links.
//
// Oracle renders a plan as rows rather than as a document, and no EXPLAIN option
// renders it as one, so this is where the rendering happens. It is built here
// rather than with Oracle's own JSON_ARRAYAGG so that it works on releases older
// than 12.2, which do not have those functions. A tab-separated grid would not
// do: a predicate can hold a tab or a newline, and nothing downstream could tell
// that apart from the next column or the next row.
func readPlanSteps(rows *sql.Rows) (*omnidriver.Result, error) {
	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	var steps [][]any
	for rows.Next() {
		values := make([]any, len(columns))
		scan := make([]any, len(columns))
		for i := range values {
			scan[i] = &values[i]
		}
		if err := rows.Scan(scan...); err != nil {
			return nil, err
		}
		steps = append(steps, values)
	}
	payload, err := planJSON(columns, steps)
	if err != nil {
		return nil, err
	}
	return &omnidriver.Result{
		Columns: []omnidriver.Column{{Name: "PLAN", TypeName: "CLOB"}},
		Rows:    [][]omnidriver.Value{{{Kind: omnidriver.String, String: payload}}},
	}, nil
}

// streamRows streams one result set into stream, stopping at maxResultBytes.
// When the result contains TIMESTAMPLTZ_DTY columns, it resolves SESSIONTIMEZONE
// once per statement on the first non-NULL cell.
func (s *session) streamRows(
	ctx context.Context,
	rows *sql.Rows,
	columns []omnidriver.Column,
	columnTypes []*sql.ColumnType,
	maxResultBytes int64,
	stream omnidriver.ResultStream,
) (truncated bool, stmtErr error, streamErr error) {
	if len(columns) == 0 {
		if err := rows.Err(); err != nil {
			return false, err, nil
		}
		return false, nil, nil
	}

	hasLocalTZ := slices.ContainsFunc(columns, func(c omnidriver.Column) bool {
		return c.TypeName == "TIMESTAMPLTZ_DTY"
	})
	var loc *time.Location

	batcher := omnidriver.NewRowBatcher(columns, maxResultBytes, stream)
	dest := make([]any, len(columns))
	for i := range columns {
		dest[i] = makeValueByTypeName(columns[i].TypeName)
	}

	for rows.Next() {
		resetScanDest(dest)
		if err := rows.Scan(dest...); err != nil {
			return batcher.Truncated(), err, nil
		}

		if hasLocalTZ && loc == nil && hasNonNullLocalTZDest(columns, dest) {
			resolved, err := s.localTimeZone(ctx)
			if err != nil {
				return batcher.Truncated(), err, nil
			}
			loc = resolved
		}

		row := batcher.NextRow()
		for i := range columns {
			row[i] = convertValue(columns[i].TypeName, columnTypes[i], dest[i], loc)
		}
		trunc, cbErr := batcher.Commit()
		if cbErr != nil {
			return batcher.Truncated(), nil, cbErr
		}
		if trunc {
			break
		}
	}

	if err := rows.Err(); err != nil {
		return batcher.Truncated(), err, nil
	}
	if cbErr := batcher.Flush(); cbErr != nil {
		return batcher.Truncated(), nil, cbErr
	}
	return batcher.Truncated(), nil, nil
}

func hasNonNullLocalTZDest(columns []omnidriver.Column, dest []any) bool {
	for i, col := range columns {
		if col.TypeName != "TIMESTAMPLTZ_DTY" {
			continue
		}
		if nt, ok := dest[i].(*sql.NullTime); ok && nt.Valid {
			return true
		}
	}
	return false
}

func resetScanDest(dest []any) {
	for _, target := range dest {
		switch raw := target.(type) {
		case *[]byte:
			*raw = nil
		case *any:
			*raw = nil
		}
	}
}

func convertLocalTimeZone(t time.Time, precision int32, location *time.Location) omnidriver.Value {
	inZone := t.In(location)
	return timestampValue(omnidriver.Timestamp, time.Date(
		inZone.Year(), inZone.Month(), inZone.Day(),
		inZone.Hour(), inZone.Minute(), inZone.Second(), inZone.Nanosecond(),
		time.UTC,
	), precision)
}

// wireTypeNames names the types the client names by their wire codes.
var wireTypeNames = map[string]string{
	"TNSTYPE(127)":   "VECTOR",
	"OCIFILELOCATOR": "BFILE",
}

// makeValueByTypeName creates appropriate Go types for Oracle column types.
//
// DATE: date. TIMESTAMPDTY: timestamp. TIMESTAMPTZ_DTY: timestamp with time
// zone. TIMESTAMPLTZ_DTY: timezone with local time zone. RAW: RAW. LONGRAW:
// LONG RAW, and BLOB, which the client fetches inline under that name.
func makeValueByTypeName(typeName string) any {
	switch typeName {
	case "VARCHAR", "TEXT", "UUID":
		return new(sql.NullString)
	case "BOOL":
		return new(sql.NullBool)
	case "INT", "INTEGER", "TINYINT", "SMALLINT", "MEDIUMINT", "BIGINT", "INT2", "INT4", "INT8":
		return new(sql.NullInt64)
	case "FLOAT", "DOUBLE", "FLOAT4", "FLOAT8":
		return new(sql.NullFloat64)
	case "BIT", "VARBIT", "RAW", "LONGRAW":
		return new([]byte)
	case "DATE", "TIMESTAMPDTY", "TIMESTAMPLTZ_DTY", "TIMESTAMPTZ_DTY":
		return new(sql.NullTime)
	case "VECTOR", "BFILE":
		return new(any)
	default:
		return new(sql.NullString)
	}
}

// convertValue turns one scanned value into the contract's value.
func convertValue(typeName string, columnType *sql.ColumnType, value any, localLocation *time.Location) omnidriver.Value {
	switch raw := value.(type) {
	case *sql.NullString:
		if raw.Valid {
			return omnidriver.Value{Kind: omnidriver.String, String: raw.String}
		}
	case *sql.NullInt64:
		if raw.Valid {
			return omnidriver.Value{Kind: omnidriver.Int64, Int64: raw.Int64}
		}
	case *[]byte:
		if len(*raw) > 0 {
			return omnidriver.Value{Kind: omnidriver.Bytes, Bytes: *raw}
		}
	case *sql.NullBool:
		if raw.Valid {
			return omnidriver.Value{Kind: omnidriver.Bool, Bool: raw.Bool}
		}
	case *sql.NullFloat64:
		if raw.Valid {
			return omnidriver.Value{Kind: omnidriver.Float64, Float64: raw.Float64}
		}
	case *sql.NullTime:
		if raw.Valid {
			return convertTimestamp(typeName, columnType, raw.Time, localLocation)
		}
	case *any:
		switch v := (*raw).(type) {
		case []float32, []float64, []byte:
			return omnidriver.Value{Kind: omnidriver.String, String: vectorText(v)}
		case goora.BFile:
			return omnidriver.Value{Kind: omnidriver.String, String: bfileText(v.GetDirName(), v.GetFileName())}
		}
	}
	return omnidriver.Value{Kind: omnidriver.Null}
}

// vectorText renders a VECTOR as Oracle prints it (VECTOR_SERIALIZE). The
// client reads a FLOAT32 or FLOAT64 vector as floats and an INT8 vector as its
// bytes; Oracle sends a BINARY or SPARSE vector to the client as text.
func vectorText(vector any) string {
	var dimensions []string
	switch v := vector.(type) {
	case []float32:
		for _, f := range v {
			dimensions = append(dimensions, vectorFloat(float64(f), 32))
		}
	case []float64:
		for _, f := range v {
			dimensions = append(dimensions, vectorFloat(f, 64))
		}
	case []byte:
		for _, b := range v {
			dimensions = append(dimensions, strconv.Itoa(int(int8(b))))
		}
	}
	return "[" + strings.Join(dimensions, ",") + "]"
}

// vectorFloat renders one dimension as Oracle does: zero as 0, any other value
// in scientific notation with the digits that read it back (9 for a FLOAT32, 17
// for a FLOAT64), trailing zeros trimmed to one decimal, and a three-digit
// exponent.
func vectorFloat(f float64, bitSize int) string {
	if f == 0 {
		return "0"
	}
	digits := 16
	if bitSize == 32 {
		digits = 8
	}
	mantissa, exponent, _ := strings.Cut(strconv.FormatFloat(f, 'E', digits, bitSize), "E")
	mantissa = strings.TrimRight(mantissa, "0")
	if strings.HasSuffix(mantissa, ".") {
		mantissa += "0"
	}
	power, _ := strconv.Atoi(exponent)
	return fmt.Sprintf("%sE%+04d", mantissa, power)
}

// bfileText names the file a BFILE locates as the BFILENAME call that builds
// the locator. The file itself stays on the server.
func bfileText(directory, file string) string {
	quote := func(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }
	return "BFILENAME(" + quote(directory) + ", " + quote(file) + ")"
}

// convertTimestamp handles Oracle timestamp type conversions. The client
// retrieves the database timezone from the wire protocol and appends it to the
// timestamp, so DATE and TIMESTAMP keep their wall clock and only TIMESTAMP WITH
// TIME ZONE carries a zone.
// https://github.com/sijms/go-ora/blob/2962e725e7a756a667a546fb360ef09afd4c8bd0/v2/parameter.go#L616
func convertTimestamp(typeName string, columnType *sql.ColumnType, t time.Time, localLocation *time.Location) omnidriver.Value {
	_, scale, _ := columnType.DecimalSize()
	switch typeName {
	case "DATE", "TIMESTAMPDTY":
		stripped := time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), time.UTC)
		return timestampValue(omnidriver.Timestamp, stripped, int32(scale))
	case "TIMESTAMPLTZ_DTY":
		if localLocation == nil {
			localLocation = time.UTC
		}
		return convertLocalTimeZone(t.UTC(), int32(scale), localLocation)
	default:
		// The client returns the value in the database's zone, which is the
		// zone the session renders it in.
		return timestampValue(omnidriver.TimestampTZ, t, int32(scale))
	}
}

// timestampValue is t as kind, or, outside omnidriver.TimestampInRange, as
// TO_CHAR spells it with the format SYYYY-MM-DD HH24:MI:SS.FF TZH:TZM, the
// fraction trimmed. The client puts Oracle's signed year, which has no year 0,
// in the Go year unchanged.
func timestampValue(kind omnidriver.Kind, t time.Time, precision int32) omnidriver.Value {
	if omnidriver.TimestampInRange(t) {
		return omnidriver.Value{Kind: kind, Time: t, Precision: precision}
	}
	layout := "2006-01-02 15:04:05.999999999"
	if kind == omnidriver.TimestampTZ {
		layout += " -07:00"
	}
	return omnidriver.Value{Kind: omnidriver.String, String: t.Format(layout)}
}

// planJSON renders plan rows as a JSON array, one object per operator keyed by
// the lower-cased column names, leaving out what the optimizer had nothing to
// say about.
func planJSON(columns []string, rows [][]any) (string, error) {
	steps := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		step := make(map[string]any, len(columns))
		for i, column := range columns {
			if i >= len(row) {
				break
			}
			if value := jsonValue(row[i]); value != nil {
				step[strings.ToLower(column)] = value
			}
		}
		steps = append(steps, step)
	}
	payload, err := json.Marshal(steps)
	if err != nil {
		return "", fmt.Errorf("failed to render the query plan: %w", err)
	}
	return string(payload), nil
}

// jsonValue renders one scanned column, or nil where the row has no value for
// it. The driver hands back text as bytes, which JSON would otherwise encode as
// base64.
func jsonValue(value any) any {
	switch typed := value.(type) {
	case nil:
		return nil
	case []byte:
		return string(typed)
	default:
		return typed
	}
}
