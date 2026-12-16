package driver

import (
	"bytes"
	"compress/zlib"
	"context"
	"database/sql"
	"encoding/base64"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/cockroachdb/cockroach-go/v2/crdb"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/stdlib"

	"github.com/bytebase/omni/analysis"
	crrawanalysis "github.com/bytebase/omni/cockroachdb/analysis"
	"github.com/bytebase/omni/driver"
)

// Session opens one server connection held until Close, so session state
// such as search_path and TimeZone persists across Query calls.
func (d *Driver) Session(ctx context.Context) (driver.Session, error) {
	conn, err := d.db.Conn(ctx)
	if err != nil {
		return nil, err
	}
	return &session{conn: conn}, nil
}

var (
	_ driver.Session       = (*session)(nil)
	_ driver.StreamSession = (*session)(nil)
)

type session struct {
	conn *sql.Conn
}

func (s *session) Close() error {
	return s.conn.Close()
}

type preparedStmt struct {
	text        string
	returnsData bool
	planAsJSON  bool
	plan        *driver.Plan
}

// retryingSession wraps session so Query uses driver.CollectResults while
// retrying SQLSTATE 40001 errors that arrive mid-stream by discarding buffered
// rows from the failed attempt.
type retryingSession struct {
	*session
}

func (r *retryingSession) QueryStream(ctx context.Context, script string, opts driver.QueryOptions, stream driver.ResultStream) error {
	return r.queryStream(ctx, script, opts, stream, true)
}

// Query runs each non-empty statement of script in order on the session's
// connection. Errors wrapping CockroachDB server errors unwrap to
// *pgconn.PgError. A script the parser cannot read is the call's error and no
// statement of it runs: every statement is parsed before the first is sent.
func (s *session) Query(ctx context.Context, script string, opts driver.QueryOptions) ([]*driver.Result, error) {
	return driver.CollectResults(ctx, &retryingSession{s}, script, opts)
}

// QueryStream runs each non-empty statement of script in order on the session's
// connection and streams rows into stream without materializing Result.Rows.
// Unlike Query, SQLSTATE 40001 retries via crdb.Execute only apply before
// OnResultStart is called; a 40001 arriving mid-stream is delivered through
// OnResultEnd.Err without replaying OnResultStart.
func (s *session) QueryStream(ctx context.Context, script string, opts driver.QueryOptions, stream driver.ResultStream) error {
	return s.queryStream(ctx, script, opts, stream, false)
}

func (s *session) queryStream(ctx context.Context, script string, opts driver.QueryOptions, stream driver.ResultStream, retryMidStream bool) error {
	split, err := splitStatements(script)
	if err != nil {
		return err
	}
	if len(split) == 0 {
		return nil
	}

	prepared := make([]preparedStmt, 0, len(split))
	for _, single := range split {
		statement := single.Text
		planAsJSON := false
		if opts.Explain {
			explained, err := crrawanalysis.Engine.Explain(statement, opts.ExplainFormat)
			if err != nil {
				return err
			}
			planAsJSON = opts.ExplainFormat == analysis.ExplainFormatJSON
			statement = explained
		} else if opts.Limit > 0 {
			statement = statementWithResultLimit(statement, opts.Limit)
		}

		returnsData, err := crrawanalysis.ReturnsRows(statement)
		if err != nil {
			return err
		}
		var plan *driver.Plan
		if format, executed, ok := describeExplain(statement); ok && !opts.Explain {
			plan = &driver.Plan{Format: format, Executed: executed}
		}
		prepared = append(prepared, preparedStmt{text: statement, returnsData: returnsData, planAsJSON: planAsJSON, plan: plan})
	}

	var explainFormat analysis.ExplainFormat
	if opts.Explain {
		explainFormat = driver.ExplainPlanFormat(opts.ExplainFormat, ExplainFormats())
	}

	for stmtIdx, stmt := range prepared {
		// Sanitize the schema name by escaping any quotes.
		if opts.Schema != "" {
			safeSchemaName := strings.ReplaceAll(opts.Schema, `"`, `""`)
			if err := crdb.Execute(func() error {
				_, err := s.conn.ExecContext(ctx, fmt.Sprintf(`SET search_path TO "%s";`, safeSchemaName)) // NOSONAR(go:S2077) safeSchemaName is sanitized by escaping double quotes above
				return err
			}); err != nil {
				return err
			}
		}

		startTime := time.Now()
		stop, err := s.streamStatement(ctx, stmtIdx, stmt, opts, explainFormat, stream, startTime, retryMidStream)
		if err != nil {
			return err
		}
		if stop {
			break
		}
	}
	return nil
}

func (s *session) streamStatement(
	ctx context.Context,
	stmtIdx int,
	stmt preparedStmt,
	opts driver.QueryOptions,
	explainFormat analysis.ExplainFormat,
	stream driver.ResultStream,
	startTime time.Time,
	retryMidStream bool,
) (stop bool, streamErr error) {
	if stmt.returnsData {
		location := pgSessionLocation(ctx, s.conn)
		if retryMidStream || stmt.planAsJSON {
			return s.streamBufferedStatement(ctx, stmtIdx, stmt, location, opts, explainFormat, stream, startTime)
		}

		var (
			cancelStmt context.CancelFunc
			rows       *sql.Rows
			columns    []driver.Column
			colTypes   []*sql.ColumnType
		)
		err := crdb.Execute(func() error {
			attemptCtx, attemptCancel := context.WithCancel(ctx)
			r, err := s.conn.QueryContext(attemptCtx, stmt.text)
			if err != nil {
				attemptCancel()
				return err
			}
			cols, types, err := readColumns(r)
			if err != nil {
				_ = r.Close()
				attemptCancel()
				return err
			}
			cancelStmt = attemptCancel
			rows, columns, colTypes = r, cols, types
			return nil
		})
		if err != nil {
			return emitStatementError(stmtIdx, stmt.text, err, startTime, stream)
		}
		defer cancelStmt()
		defer rows.Close()

		if cbErr := stream.OnResultStart(driver.ResultHeader{
			StatementIndex: stmtIdx,
			Statement:      stmt.text,
			Columns:        columns,
		}); cbErr != nil {
			cancelStmt()
			_ = rows.Close()
			return false, cbErr
		}

		truncated, stmtErr, cbErr := streamRows(rows, columns, colTypes, location, opts.MaxResultBytes, stream)
		if cbErr != nil {
			cancelStmt()
			_ = rows.Close()
			return false, cbErr
		}
		if stmtErr != nil {
			_ = rows.Close()
			if cbErr := stream.OnResultEnd(driver.ResultEnd{
				Err:     stmtErr,
				Latency: time.Since(startTime),
			}); cbErr != nil {
				return false, cbErr
			}
			return true, nil
		}
		_ = rows.Close()
		plan := stmt.plan
		if opts.Explain {
			plan = driver.ExplainPlan(&driver.Result{Truncated: truncated, Plan: plan}, explainFormat)
		}
		if cbErr := stream.OnResultEnd(driver.ResultEnd{
			Truncated: truncated,
			Latency:   time.Since(startTime),
			Plan:      plan,
		}); cbErr != nil {
			return false, cbErr
		}
		return false, nil
	}

	var sqlResult sql.Result
	err := crdb.Execute(func() error {
		var err error
		sqlResult, err = s.conn.ExecContext(ctx, stmt.text)
		return err
	})
	if cbErr := stream.OnResultStart(driver.ResultHeader{
		StatementIndex: stmtIdx,
		Statement:      stmt.text,
	}); cbErr != nil {
		return false, cbErr
	}
	if err != nil {
		if cbErr := stream.OnResultEnd(driver.ResultEnd{
			Err:     err,
			Latency: time.Since(startTime),
		}); cbErr != nil {
			return false, cbErr
		}
		return true, nil
	}
	var affectedRows *int64
	if count, raErr := sqlResult.RowsAffected(); raErr == nil {
		affectedRows = &count
	}
	plan := stmt.plan
	if opts.Explain {
		plan = driver.ExplainPlan(&driver.Result{Plan: plan}, explainFormat)
	}
	if cbErr := stream.OnResultEnd(driver.ResultEnd{
		AffectedRows: affectedRows,
		Latency:      time.Since(startTime),
		Plan:         plan,
	}); cbErr != nil {
		return false, cbErr
	}
	return false, nil
}

func (s *session) streamBufferedStatement(
	ctx context.Context,
	stmtIdx int,
	stmt preparedStmt,
	location *time.Location,
	opts driver.QueryOptions,
	explainFormat analysis.ExplainFormat,
	stream driver.ResultStream,
	startTime time.Time,
) (stop bool, streamErr error) {
	var (
		columns   []driver.Column
		rowsData  [][]driver.Value
		truncated bool
	)
	err := crdb.Execute(func() error {
		stmtCtx, cancelStmt := context.WithCancel(ctx)
		defer cancelStmt()
		rows, err := s.conn.QueryContext(stmtCtx, stmt.text)
		if err != nil {
			return err
		}
		defer rows.Close()
		cols, colTypes, err := readColumns(rows)
		if err != nil {
			return err
		}
		buf := &stmtBuffer{}
		trunc, stmtErr, _ := streamRows(rows, cols, colTypes, location, opts.MaxResultBytes, buf)
		if stmtErr != nil {
			return stmtErr
		}
		columns = cols
		rowsData = buf.rows
		truncated = trunc
		return nil
	})
	if err != nil {
		return emitStatementError(stmtIdx, stmt.text, err, startTime, stream)
	}
	if stmt.planAsJSON {
		planRes, err := planDiagram(&driver.Result{Columns: columns, Rows: rowsData})
		if err != nil {
			return emitStatementError(stmtIdx, stmt.text, err, startTime, stream)
		}
		columns = planRes.Columns
		rowsData = planRes.Rows
		truncated = false
	}

	if cbErr := stream.OnResultStart(driver.ResultHeader{
		StatementIndex: stmtIdx,
		Statement:      stmt.text,
		Columns:        columns,
	}); cbErr != nil {
		return false, cbErr
	}
	for start := 0; start < len(rowsData); start += driver.DefaultStreamBatchRows {
		end := min(start+driver.DefaultStreamBatchRows, len(rowsData))
		if cbErr := stream.OnRows(rowsData[start:end]); cbErr != nil {
			return false, cbErr
		}
	}
	plan := stmt.plan
	if opts.Explain {
		plan = driver.ExplainPlan(&driver.Result{Truncated: truncated, Plan: plan}, explainFormat)
	}
	if cbErr := stream.OnResultEnd(driver.ResultEnd{
		Truncated: truncated,
		Latency:   time.Since(startTime),
		Plan:      plan,
	}); cbErr != nil {
		return false, cbErr
	}
	return false, nil
}

func emitStatementError(stmtIdx int, statement string, stmtErr error, startTime time.Time, stream driver.ResultStream) (bool, error) {
	if cbErr := stream.OnResultStart(driver.ResultHeader{
		StatementIndex: stmtIdx,
		Statement:      statement,
	}); cbErr != nil {
		return false, cbErr
	}
	if cbErr := stream.OnResultEnd(driver.ResultEnd{
		Err:     stmtErr,
		Latency: time.Since(startTime),
	}); cbErr != nil {
		return false, cbErr
	}
	return true, nil
}

type stmtBuffer struct {
	rows [][]driver.Value
}

func (*stmtBuffer) OnResultStart(driver.ResultHeader) error { return nil }

func (b *stmtBuffer) OnRows(rows [][]driver.Value) error {
	for _, row := range rows {
		b.rows = append(b.rows, slices.Clone(row))
	}
	return nil
}

func (*stmtBuffer) OnResultEnd(driver.ResultEnd) error { return nil }

func readColumns(rows *sql.Rows) ([]driver.Column, []*sql.ColumnType, error) {
	columnNames, err := rows.Columns()
	if err != nil {
		return nil, nil, err
	}
	columnTypes, err := rows.ColumnTypes()
	if err != nil {
		return nil, nil, err
	}
	columns := make([]driver.Column, len(columnNames))
	for i, ct := range columnTypes {
		columns[i] = driver.Column{
			Name:     columnNames[i],
			TypeName: strings.ToUpper(ct.DatabaseTypeName()),
		}
	}
	return columns, columnTypes, nil
}

// describeExplain reports a directly submitted EXPLAIN's format and whether
// it executed the statement it plans.
func describeExplain(statement string) (format string, executed bool, ok bool) {
	return crrawanalysis.DescribeExplain(statement)
}

// statementWithResultLimit caps a SELECT, VALUES or TABLE at limit rows in
// CockroachDB's grammar and leaves every other statement unchanged.
func statementWithResultLimit(statement string, limit int) string {
	if rewritten, err := crrawanalysis.RewriteResultLimit(statement, limit); err == nil {
		return rewritten
	}
	return statement
}

func streamRows(
	rows *sql.Rows,
	columns []driver.Column,
	columnTypes []*sql.ColumnType,
	location *time.Location,
	maxResultBytes int64,
	stream driver.ResultStream,
) (truncated bool, stmtErr error, streamErr error) {
	batcher := driver.NewRowBatcher(columns, maxResultBytes, stream)
	if len(columns) > 0 {
		dest := make([]any, len(columns))
		for i, col := range columns {
			dest[i] = makeValueByTypeName(col.TypeName, columnTypes[i])
		}
		for rows.Next() {
			for _, d := range dest {
				if raw, ok := d.(*[]byte); ok {
					*raw = nil
				}
			}
			if err := rows.Scan(dest...); err != nil {
				return batcher.Truncated(), err, nil
			}
			row := batcher.NextRow()
			for i, col := range columns {
				row[i] = convertValue(col.TypeName, columnTypes[i], dest[i], location)
			}
			trunc, err := batcher.Commit()
			if err != nil {
				return batcher.Truncated(), nil, err
			}
			if trunc {
				break
			}
		}
	}
	if err := rows.Err(); err != nil {
		return batcher.Truncated(), err, nil
	}
	if err := batcher.Flush(); err != nil {
		return batcher.Truncated(), nil, err
	}
	return batcher.Truncated(), nil, nil
}

func makeValueByTypeName(typeName string, _ *sql.ColumnType) any {
	switch typeName {
	case "VARCHAR", "TEXT", "UUID":
		return new(sql.NullString)
	case "BOOL":
		return new(sql.NullBool)
	case "INT", "INTEGER", "TINYINT", "SMALLINT", "MEDIUMINT", "BIGINT", "INT2", "INT4", "INT8":
		return new(sql.NullInt64)
	case "FLOAT", "DOUBLE", "FLOAT4", "FLOAT8":
		return new(sql.NullFloat64)
	case "DATE":
		return new(pgtype.Date)
	case "TIMESTAMP", "TIMESTAMPTZ":
		return new(pgtype.Timestamptz)
	case "BIT", "VARBIT", "BYTEA":
		return new([]byte)
	default:
		return new(sql.NullString)
	}
}

var timeTzOID = fmt.Sprintf("%d", pgtype.TimetzOID)

func convertValue(typeName string, columnType *sql.ColumnType, value any, location *time.Location) driver.Value {
	switch raw := value.(type) {
	case *sql.NullString:
		if raw.Valid {
			// TODO: Fix DatabaseTypeName for 1266, Object ID for TIME WITHOUT TIME ZONE
			if columnType.DatabaseTypeName() == "TIME" || columnType.DatabaseTypeName() == timeTzOID || columnType.DatabaseTypeName() == "INTERVAL" {
				return driver.Value{Kind: driver.String, String: padZeroes(raw.String, 6)}
			}
			return driver.Value{Kind: driver.String, String: raw.String}
		}
	case *sql.NullInt64:
		if raw.Valid {
			return driver.Value{Kind: driver.Int64, Int64: raw.Int64}
		}
	case *[]byte:
		if *raw != nil {
			return driver.Value{Kind: driver.Bytes, Bytes: *raw}
		}
	case *sql.NullBool:
		if raw.Valid {
			return driver.Value{Kind: driver.Bool, Bool: raw.Bool}
		}
	case *sql.NullFloat64:
		if raw.Valid {
			if typeName == "FLOAT4" {
				return driver.Value{Kind: driver.Float64, Float64: shortestFloat32(raw.Float64)}
			}
			return driver.Value{Kind: driver.Float64, Float64: raw.Float64}
		}
	case *pgtype.Date:
		if raw.Valid {
			if raw.InfinityModifier != pgtype.Finite {
				return driver.Value{Kind: driver.String, String: raw.InfinityModifier.String()}
			}
			if typeName == "DATE" {
				return driver.Value{Kind: driver.String, String: formatDate(raw.Time)}
			}
		}
	case *pgtype.Timestamptz:
		if raw.Valid {
			if raw.InfinityModifier != pgtype.Finite {
				return driver.Value{Kind: driver.String, String: raw.InfinityModifier.String()}
			}
			// pgx v5.13+ reports a temporal column's fractional-seconds precision as its
			// scale, an unspecified precision already normalized to PostgreSQL's default
			// of 6 (jackc/pgx#2704).
			_, scale, ok := columnType.DecimalSize()
			if !ok {
				scale = 6
			}
			withZone := typeName != "TIMESTAMP"
			t, kind := raw.Time, driver.Timestamp
			if withZone {
				t, kind = raw.Time.In(location), driver.TimestampTZ
			}
			if !driver.TimestampInRange(t) {
				return driver.Value{Kind: driver.String, String: formatTimestamp(t, withZone)}
			}
			return driver.Value{Kind: kind, Time: t, Precision: int32(scale)}
		}
	}
	return driver.Value{Kind: driver.Null}
}

// formatTimestamp renders t in PostgreSQL's text representation: a space
// separator, no zone for timestamp without time zone, the offset as psql prints
// it (+08, +05:30, -04:56:02), and a " BC" suffix for years before 1 AD.
func formatTimestamp(t time.Time, withZone bool) string {
	date, suffix := splitEra(t)
	s := date + t.Format(" 15:04:05.999999999")
	if withZone {
		s += formatOffset(t)
	}
	return s + suffix
}

// formatDate renders a finite DATE in PostgreSQL's text representation.
func formatDate(t time.Time) string {
	date, suffix := splitEra(t)
	return date + suffix
}

// splitEra returns t's date with a year PostgreSQL would print and the era
// suffix that goes at the end of the value; Go's year 0 is 1 BC.
func splitEra(t time.Time) (string, string) {
	year, suffix := t.Year(), ""
	if year <= 0 {
		year, suffix = 1-year, " BC"
	}
	return fmt.Sprintf("%04d-%s", year, t.Format("01-02")), suffix
}

// formatOffset renders t's UTC offset with minutes and seconds only when they
// are not zero, as PostgreSQL does.
func formatOffset(t time.Time) string {
	_, offset := t.Zone()
	sign := '+'
	if offset < 0 {
		sign, offset = '-', -offset
	}
	s := fmt.Sprintf("%c%02d", sign, offset/3600)
	if offset%3600 != 0 {
		s += fmt.Sprintf(":%02d", offset/60%60)
	}
	if offset%60 != 0 {
		s += fmt.Sprintf(":%02d", offset%60)
	}
	return s
}

// shortestFloat32 returns the float64 nearest the shortest decimal that
// identifies a REAL value, which is what the server prints for it; pgx widens a
// REAL to float64 exactly, so 0.1 would otherwise read 0.10000000149011612.
func shortestFloat32(f float64) float64 {
	shortest, err := strconv.ParseFloat(strconv.FormatFloat(f, 'g', -1, 32), 64)
	if err != nil {
		return f
	}
	return shortest
}

// Padding 0's to nanosecond precision to make sure it's always 6 digits.
// Since the data cannot be formatted into a time.Time, we need to pad it here.
// The value arrives as trimmed text (PostgreSQL drops trailing fractional zeros), so the
// accuracy to pad to is supplied by the caller rather than derived from the value.
func padZeroes(rawStr string, acc int) string {
	dotIndex := strings.Index(rawStr, ".")
	if dotIndex < 0 {
		return rawStr
	}
	// End index is used to cut off the time zone information.
	endIndex := len(rawStr)
	if plusIndex := strings.Index(rawStr[dotIndex+1:], "+"); plusIndex >= 0 {
		endIndex = dotIndex + 1 + plusIndex
	} else if minusIndex := strings.Index(rawStr[dotIndex+1:], "-"); minusIndex >= 0 {
		endIndex = dotIndex + 1 + minusIndex
	}
	decimalPart := rawStr[dotIndex+1 : endIndex]
	if len(decimalPart) < acc {
		rawStr = rawStr[:endIndex] + strings.Repeat("0", acc-len(decimalPart)) + rawStr[endIndex:]
	}
	return rawStr
}

// diagramLink is the line EXPLAIN (DISTSQL) prints after the text plan. What
// follows the fragment marker is the plan itself, deflated and base64'd.
var diagramLink = regexp.MustCompile(`https?://\S*#([A-Za-z0-9+/_=-]+)`)

// planDiagram returns the physical plan EXPLAIN (DISTSQL) encodes in the link
// it prints, as the JSON document the query-plan viewer parses.
//
// CockroachDB publishes no plan as a document: every EXPLAIN option of its own
// returns text, and the one machine-readable form it has is the payload behind
// this link, which its own diagram page decodes in the browser. Decoding it
// here is what lets the viewer draw the plan without the browser fetching
// anything, and it is the same move the Oracle driver makes in rendering the
// plan table.
func planDiagram(result *driver.Result) (*driver.Result, error) {
	var payload string
	for _, row := range result.Rows {
		for _, value := range row {
			if value.Kind == driver.String {
				if match := diagramLink.FindStringSubmatch(value.String); match != nil {
					payload = match[1]
				}
			}
		}
	}
	if payload == "" {
		return nil, fmt.Errorf("the plan carried no diagram to read")
	}
	// CockroachDB encodes with the standard alphabet, but the payload rides in
	// a URL fragment, so accept either spelling of the two bytes that differ.
	normalized := strings.NewReplacer("-", "+", "_", "/").Replace(strings.TrimRight(payload, "="))
	deflated, err := base64.RawStdEncoding.DecodeString(normalized)
	if err != nil {
		return nil, fmt.Errorf("failed to decode the query plan: %w", err)
	}
	reader, err := zlib.NewReader(bytes.NewReader(deflated))
	if err != nil {
		return nil, fmt.Errorf("failed to read the query plan: %w", err)
	}
	defer reader.Close()
	// A plan is small; the bound keeps a corrupt payload from inflating
	// without end.
	plan, err := io.ReadAll(io.LimitReader(reader, maxPlanBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to read the query plan: %w", err)
	}

	return &driver.Result{
		Columns: []driver.Column{{Name: "plan", TypeName: "TEXT"}},
		Rows:    [][]driver.Value{{{Kind: driver.String, String: string(plan)}}},
	}, nil
}

// maxPlanBytes bounds the inflated plan. CockroachDB's diagrams run to a few
// tens of kilobytes; this is far above that and far below anything that would
// trouble the editor.
const maxPlanBytes = 8 << 20

var pgLocations sync.Map

// pgSessionLocation reads the session's TimeZone parameter immediately before
// a statement runs so every cell of its result set renders in one location;
// POSIX specifications Go's zoneinfo rejects fall back to UTC. A connector
// that does not expose pgx, such as the tape, is asked with SHOW timezone.
func pgSessionLocation(ctx context.Context, conn *sql.Conn) *time.Location {
	location := time.UTC
	known := false
	_ = conn.Raw(func(driverConn any) error {
		pgxConn, ok := driverConn.(*stdlib.Conn)
		if !ok {
			return nil
		}
		location = pgLocation(pgxConn.Conn().PgConn().ParameterStatus("TimeZone"))
		known = true
		return nil
	})
	if known {
		return location
	}
	var name string
	if err := conn.QueryRowContext(ctx, "SHOW timezone").Scan(&name); err == nil {
		return pgLocation(name)
	}
	return location
}

func pgLocation(name string) *time.Location {
	if name == "" || name == "UTC" {
		return time.UTC
	}
	if cached, ok := pgLocations.Load(name); ok {
		if location, ok := cached.(*time.Location); ok {
			return location
		}
	}
	location, err := time.LoadLocation(name)
	if err != nil {
		location = time.UTC
	}
	pgLocations.Store(name, location)
	return location
}
