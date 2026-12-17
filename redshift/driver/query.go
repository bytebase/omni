package driver

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/stdlib"

	"github.com/bytebase/omni/driver"
	redshiftanalysis "github.com/bytebase/omni/redshift/analysis"
	"github.com/bytebase/omni/redshift/ast"
	"github.com/bytebase/omni/redshift/parser"
)

// Session opens one server connection held until Close, so session state such
// as the search path and temporary tables persists across Query calls.
func (d *Driver) Session(ctx context.Context) (driver.Session, error) {
	conn, err := d.db.Conn(ctx)
	if err != nil {
		return nil, err
	}
	return &session{driver: d, conn: conn}, nil
}

type session struct {
	driver *Driver
	conn   *sql.Conn
}

var _ driver.StreamSession = (*session)(nil)

func (s *session) Close() error {
	return s.conn.Close()
}

// Query runs each non-empty statement of script in order on the session's
// connection, setting the search path before each one so that a schema set for
// this call does not follow the session into the next. Errors are the client's
// and the server's: pgx's *pgconn.PgError for a statement Redshift refused.
func (s *session) Query(ctx context.Context, script string, opts driver.QueryOptions) ([]*driver.Result, error) {
	return driver.CollectResults(ctx, s, script, opts)
}

// QueryStream runs script as Query does and streams its rows into stream
// without materializing Result.Rows.
func (s *session) QueryStream(ctx context.Context, script string, opts driver.QueryOptions, stream driver.ResultStream) error {
	var statements []string
	for _, segment := range parser.Split(script) {
		if !segment.Empty() {
			statements = append(statements, segment.Text)
		}
	}
	if len(statements) == 0 {
		return nil
	}

	type preparedStmt struct {
		text        string
		returnsData bool
	}
	prepared := make([]preparedStmt, 0, len(statements))
	for _, statement := range statements {
		if s.driver.datashare {
			statement = redshiftanalysis.StripDatashareQualifier(statement, s.driver.databaseName)
		}
		if opts.Explain {
			explained, err := redshiftanalysis.Engine.Explain(statement, opts.ExplainFormat)
			if err != nil {
				return err
			}
			statement = explained
		} else if opts.Limit > 0 {
			statement = redshiftanalysis.StatementWithResultLimit(statement, opts.Limit)
		}

		returnsData, err := returnsRows(statement, opts.MaskingEnabled)
		if err != nil {
			return err
		}
		prepared = append(prepared, preparedStmt{text: statement, returnsData: returnsData})
	}

	for stmtIdx, stmt := range prepared {
		if opts.Schema != "" {
			if _, err := s.conn.ExecContext(ctx, fmt.Sprintf("set search_path to %s;", quoteIdent(opts.Schema))); err != nil {
				return err
			}
		}
		header := driver.ResultHeader{StatementIndex: stmtIdx, Statement: stmt.text}
		failed, err := s.streamStatement(ctx, header, stmt.returnsData, opts, stream)
		if err != nil {
			return err
		}
		if failed {
			break
		}
	}
	return nil
}

// classifyQuery reports whether statement returns rows, which is how the
// session tells a SELECT from the rest. It reads redshift/analysis's decision
// rather than its own: the analysis also says whether a statement is read-only,
// which a session does not need.
func classifyQuery(statement string) (bool, error) {
	list, err := parser.Parse(statement)
	if err != nil {
		return false, err
	}
	nodes := make([]ast.Node, 0, len(list.Items))
	for _, item := range list.Items {
		nodes = append(nodes, item.(*ast.RawStmt).Stmt)
	}
	_, returnsData := redshiftanalysis.ValidateQuery(nodes)
	return returnsData, nil
}

// returnsRows reports whether the session reads statement's answer rather than
// reporting the rows it affected. A caller that masks columns traces them
// through the statement, and a procedure call's OUT and INOUT values have no
// lineage to trace, so its rows are withheld from that caller.
func returnsRows(statement string, maskingEnabled bool) (bool, error) {
	returnsData, err := classifyQuery(statement)
	if err != nil {
		return false, err
	}
	if returnsData && maskingEnabled && redshiftanalysis.UntracedRows(statement) {
		return false, nil
	}
	return returnsData, nil
}

// streamStatement runs the statement header names, as a query when it returns
// rows and as a command otherwise. It reports whether the statement failed,
// which ends the script; the error is the stream's own.
func (s *session) streamStatement(ctx context.Context, header driver.ResultHeader, returnsData bool, opts driver.QueryOptions, stream driver.ResultStream) (failed bool, streamErr error) {
	startTime := time.Now()
	if returnsData {
		return s.streamQuery(ctx, header, opts, stream, startTime)
	}

	sqlResult, err := s.conn.ExecContext(ctx, header.Statement)
	if cbErr := stream.OnResultStart(header); cbErr != nil {
		return false, cbErr
	}
	if err != nil {
		return true, endFailed(stream, err, startTime)
	}
	affectedRows, err := sqlResult.RowsAffected()
	if err != nil {
		// RowsAffected is only meaningful for DML, and the editor cannot tell
		// it from DDL here.
		affectedRows = 0
	}
	return false, stream.OnResultEnd(driver.ResultEnd{
		AffectedRows: &affectedRows,
		Latency:      time.Since(startTime),
		Plan:         explainPlan(opts),
	})
}

// streamQuery runs a statement that returns rows. A callback that fails cancels
// the statement before the cursor closes, so the rows left are not read off the
// connection.
func (s *session) streamQuery(ctx context.Context, header driver.ResultHeader, opts driver.QueryOptions, stream driver.ResultStream, startTime time.Time) (failed bool, streamErr error) {
	location := pgSessionLocation(s.conn)
	stmtCtx, cancelStmt := context.WithCancel(ctx)
	defer cancelStmt()
	rows, err := s.conn.QueryContext(stmtCtx, header.Statement)
	if err != nil {
		return startFailed(stream, header, err, startTime)
	}
	defer rows.Close()
	defer func() {
		if streamErr != nil {
			cancelStmt()
		}
	}()

	columns, metas, err := readColumns(rows)
	if err != nil {
		return startFailed(stream, header, err, startTime)
	}
	header.Columns = columns
	if err := stream.OnResultStart(header); err != nil {
		return false, err
	}
	truncated, err, cbErr := streamRows(rows, columns, metas, location, opts.MaxResultBytes, stream)
	if cbErr != nil {
		return false, cbErr
	}
	if err != nil {
		return true, endFailed(stream, err, startTime)
	}
	return false, stream.OnResultEnd(driver.ResultEnd{
		Truncated: truncated,
		Latency:   time.Since(startTime),
		Plan:      explainPlan(opts),
	})
}

// explainPlan is the plan a statement answered with when the caller asked for
// one: Redshift states its plans as text alone.
func explainPlan(opts driver.QueryOptions) *driver.Plan {
	if !opts.Explain {
		return nil
	}
	return &driver.Plan{Format: "TEXT"}
}

// startFailed reports a statement that failed before it stated its columns.
func startFailed(stream driver.ResultStream, header driver.ResultHeader, err error, startTime time.Time) (failed bool, streamErr error) {
	if cbErr := stream.OnResultStart(header); cbErr != nil {
		return false, cbErr
	}
	return true, endFailed(stream, err, startTime)
}

// endFailed ends the result in progress with the statement's error.
func endFailed(stream driver.ResultStream, err error, startTime time.Time) error {
	return stream.OnResultEnd(driver.ResultEnd{Err: err, Latency: time.Since(startTime)})
}

// readColumns reads a result set's columns and what the conversions need of
// each.
func readColumns(rows *sql.Rows) ([]driver.Column, []columnMeta, error) {
	columnNames, err := rows.Columns()
	if err != nil {
		return nil, nil, err
	}
	columnTypes, err := rows.ColumnTypes()
	if err != nil {
		return nil, nil, err
	}
	columns := make([]driver.Column, len(columnNames))
	metas := make([]columnMeta, len(columnTypes))
	for i, ct := range columnTypes {
		metas[i] = newColumnMeta(ct)
		columns[i] = driver.Column{
			Name:     columnNames[i],
			TypeName: strings.ToUpper(metas[i].databaseTypeName),
		}
	}
	return columns, metas, nil
}

// streamRows decodes rows into stream, stopping at maxResultBytes when that is
// positive. stmtErr is the statement's error and streamErr a callback's.
func streamRows(rows *sql.Rows, columns []driver.Column, metas []columnMeta, location *time.Location, maxResultBytes int64, stream driver.ResultStream) (truncated bool, stmtErr, streamErr error) {
	batcher := driver.NewRowBatcher(columns, maxResultBytes, stream)
	if len(columns) > 0 {
		dest := make([]any, len(columns))
		for i, col := range columns {
			dest[i] = makeValueByTypeName(col.TypeName)
		}
		for !truncated && rows.Next() {
			if err := rows.Scan(dest...); err != nil {
				return false, err, nil
			}
			row := batcher.NextRow()
			for i, col := range columns {
				row[i] = convertValue(col.TypeName, metas[i], dest[i], location)
			}
			var err error
			if truncated, err = batcher.Commit(); err != nil {
				return false, nil, err
			}
		}
	}
	if err := rows.Err(); err != nil {
		return false, err, nil
	}
	return truncated, nil, batcher.Flush()
}

// makeValueByTypeName returns the scan destination for a column of typeName, as
// Redshift names it.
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
	case "DATE":
		return new(pgtype.Date)
	case "TIMESTAMP", "TIMESTAMPTZ":
		return new(pgtype.Timestamptz)
	case "BIT", "VARBIT":
		return new([]byte)
	default:
		return new(sql.NullString)
	}
}

var timeTzOID = fmt.Sprintf("%d", pgtype.TimetzOID)

// columnMeta is what the conversions read off a result column besides its
// name: the engine's own type name, and a temporal column's fractional-second
// precision, which pgx reports as the column's scale.
//
// It is a value rather than the *sql.ColumnType it came from so that a
// conversion can be tested without a result set, which a package with no server
// cannot make.
type columnMeta struct {
	databaseTypeName string
	scale            int32
	hasScale         bool
}

// newColumnMeta reads meta from a result column.
func newColumnMeta(columnType *sql.ColumnType) columnMeta {
	_, scale, ok := columnType.DecimalSize()
	return columnMeta{
		databaseTypeName: columnType.DatabaseTypeName(),
		scale:            int32(scale),
		hasScale:         ok,
	}
}

// convertValue maps one scanned cell to the contract's Value. A TimestampTZ is
// rendered in location, the session's zone, and a TIME, TIMETZ or INTERVAL keeps
// the six fractional digits the contract states.
func convertValue(typeName string, meta columnMeta, value any, location *time.Location) driver.Value {
	switch raw := value.(type) {
	case *sql.NullString:
		if raw.Valid {
			// Redshift reports TIME and INTERVAL columns by name, and a TIME
			// WITH TIME ZONE column by its pgx OID.
			dbType := meta.databaseTypeName
			if dbType == "TIME" || dbType == timeTzOID || dbType == "INTERVAL" {
				return driver.Value{Kind: driver.String, String: padZeroes(raw.String, 6)}
			}
			return driver.Value{Kind: driver.String, String: raw.String}
		}
	case *sql.NullInt64:
		if raw.Valid {
			return driver.Value{Kind: driver.Int64, Int64: raw.Int64}
		}
	case *[]byte:
		// An empty BIT or VARBIT value is NULL to the editor, which is what
		// Bytebase's driver reported.
		if len(*raw) > 0 {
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
			// An unspecified precision is already normalized to PostgreSQL's
			// default of 6 (jackc/pgx#2704).
			scale := meta.scale
			if !meta.hasScale {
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
			return driver.Value{Kind: kind, Time: t, Precision: scale}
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

// padZeroes pads the fractional seconds of a TIME, TIMETZ or INTERVAL text value
// to acc digits, since PostgreSQL omits trailing fractional zeros. The value
// arrives as text because it cannot be formatted into a time.Time.
func padZeroes(rawStr string, acc int) string {
	dotIndex := strings.Index(rawStr, ".")
	if dotIndex < 0 {
		return rawStr
	}
	// A sign after the fraction starts a TIMETZ offset; one before it is part of
	// an INTERVAL ("-1 days +00:00:01.5").
	endIndex := len(rawStr)
	if zoneIndex := strings.IndexAny(rawStr[dotIndex:], "+-"); zoneIndex >= 0 {
		endIndex = dotIndex + zoneIndex
	}
	decimalPart := rawStr[dotIndex+1 : endIndex]
	if len(decimalPart) < acc {
		rawStr = rawStr[:endIndex] + strings.Repeat("0", acc-len(decimalPart)) + rawStr[endIndex:]
	}
	return rawStr
}

var pgLocations sync.Map

// pgSessionLocation reads the session's TimeZone parameter immediately before a
// statement runs, so every cell of its result set renders in one location.
func pgSessionLocation(conn *sql.Conn) *time.Location {
	location := time.UTC
	_ = conn.Raw(func(driverConn any) error {
		pgxConn, ok := driverConn.(*stdlib.Conn)
		if !ok {
			return nil
		}
		location = pgLocation(pgxConn.Conn().PgConn().ParameterStatus("TimeZone"))
		return nil
	})
	return location
}

// pgLocation resolves a TimeZone setting, caching by name because
// time.LoadLocation reparses the zoneinfo file on every call. A POSIX
// specification Go's zoneinfo rejects falls back to UTC, keeping the instant
// correct rather than failing every timestamptz read.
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

func quoteIdent(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}
