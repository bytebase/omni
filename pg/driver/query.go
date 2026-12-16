package driver

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/stdlib"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/driver"
	pganalysis "github.com/bytebase/omni/pg/analysis"
	"github.com/bytebase/omni/pg/ast"
	"github.com/bytebase/omni/pg/parser"
)

// Session opens one server connection held until Close, so session state such
// as search_path, TimeZone and temporary tables persists across Query calls.
func (d *Driver) Session(ctx context.Context) (driver.Session, error) {
	conn, err := d.db.Conn(ctx)
	if err != nil {
		return nil, err
	}
	s := &session{driver: d, conn: conn}
	_ = conn.Raw(func(driverConn any) error {
		sc, ok := driverConn.(*stdlib.Conn)
		if !ok {
			return nil
		}
		s.pgConn = sc.Conn().PgConn()
		return nil
	})
	if s.pgConn != nil {
		d.noticesMu.Lock()
		if d.notices == nil {
			d.notices = make(map[*pgconn.PgConn]*[]driver.Message)
		}
		d.notices[s.pgConn] = &s.messages
		d.noticesMu.Unlock()
	}
	return s, nil
}

type session struct {
	driver   *Driver
	conn     *sql.Conn
	pgConn   *pgconn.PgConn
	messages []driver.Message
}

func (s *session) Close() error {
	if s.pgConn != nil {
		s.driver.noticesMu.Lock()
		delete(s.driver.notices, s.pgConn)
		s.driver.noticesMu.Unlock()
	}
	return s.conn.Close()
}

func (s *session) takeMessages() []driver.Message {
	if s.pgConn == nil {
		return nil
	}
	s.driver.noticesMu.Lock()
	defer s.driver.noticesMu.Unlock()
	msgs := s.messages
	s.messages = nil
	return msgs
}

// Query runs each non-empty statement of script in order on the session's
// connection. Errors wrapping PostgreSQL server errors unwrap to
// *pgconn.PgError. A script the parser cannot read is the call's error and no
// statement of it runs: every statement is parsed before the first is sent.
func (s *session) Query(ctx context.Context, script string, opts driver.QueryOptions) ([]*driver.Result, error) {
	return driver.CollectResults(ctx, s, script, opts)
}

// QueryStream runs each non-empty statement of script in order on the session's
// connection and streams rows into stream without materializing Result.Rows.
func (s *session) QueryStream(ctx context.Context, script string, opts driver.QueryOptions, stream driver.ResultStream) error {
	segments := parser.Split(script)
	var statements []string
	for _, seg := range segments {
		if !seg.Empty() {
			statements = append(statements, seg.Text)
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
		if opts.Explain {
			explained, err := pganalysis.Engine.Explain(statement, opts.ExplainFormat)
			if err != nil {
				return err
			}
			statement = explained
		} else if opts.Limit > 0 {
			if rewritten, err := pganalysis.RewriteResultLimit(statement, opts.Limit); err == nil {
				statement = rewritten
			} else {
				statement = fmt.Sprintf("WITH result AS (\n%s\n) SELECT * FROM result LIMIT %d;", trimStatement(statement), opts.Limit)
			}
		}

		list, err := parser.Parse(statement)
		if err != nil {
			return err
		}
		nodes := make([]ast.Node, 0, len(list.Items))
		for _, item := range list.Items {
			nodes = append(nodes, item.(*ast.RawStmt).Stmt)
		}
		_, returnsData := pganalysis.ValidateQuery(nodes)
		prepared = append(prepared, preparedStmt{text: statement, returnsData: returnsData})
	}

	var explainFormat analysis.ExplainFormat
	if opts.Explain {
		explainFormat = driver.ExplainPlanFormat(opts.ExplainFormat, ExplainFormats())
	}

	for stmtIdx, stmt := range prepared {
		// Keep public after the selected schema because PostgreSQL extensions
		// commonly install helper functions there and call them unqualified.
		if opts.Schema != "" {
			if _, err := s.conn.ExecContext(ctx, fmt.Sprintf("SET search_path TO %s, public;", quoteIdent(opts.Schema))); err != nil {
				return err
			}
		}

		_ = s.takeMessages()
		startTime := time.Now()
		stop, err := s.streamStatement(ctx, stmtIdx, stmt.text, stmt.returnsData, opts, explainFormat, stream, startTime)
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
	statement string,
	returnsData bool,
	opts driver.QueryOptions,
	explainFormat analysis.ExplainFormat,
	stream driver.ResultStream,
	startTime time.Time,
) (stop bool, streamErr error) {
	if returnsData {
		location := pgSessionLocation(s.conn)
		stmtCtx, cancelStmt := context.WithCancel(ctx)
		defer cancelStmt()
		rows, err := s.conn.QueryContext(stmtCtx, statement)
		if err != nil {
			_ = s.takeMessages()
			if cbErr := stream.OnResultStart(driver.ResultHeader{
				StatementIndex: stmtIdx,
				Statement:      statement,
			}); cbErr != nil {
				return false, cbErr
			}
			if cbErr := stream.OnResultEnd(driver.ResultEnd{
				Err:     err,
				Latency: time.Since(startTime),
			}); cbErr != nil {
				return false, cbErr
			}
			return true, nil
		}
		defer rows.Close()

		columnNames, err := rows.Columns()
		if err != nil {
			_ = rows.Close()
			_ = s.takeMessages()
			if cbErr := stream.OnResultStart(driver.ResultHeader{
				StatementIndex: stmtIdx,
				Statement:      statement,
			}); cbErr != nil {
				return false, cbErr
			}
			if cbErr := stream.OnResultEnd(driver.ResultEnd{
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
			_ = s.takeMessages()
			if cbErr := stream.OnResultStart(driver.ResultHeader{
				StatementIndex: stmtIdx,
				Statement:      statement,
			}); cbErr != nil {
				return false, cbErr
			}
			if cbErr := stream.OnResultEnd(driver.ResultEnd{
				Err:     err,
				Latency: time.Since(startTime),
			}); cbErr != nil {
				return false, cbErr
			}
			return true, nil
		}
		columns := make([]driver.Column, len(columnNames))
		for i, ct := range columnTypes {
			columns[i] = driver.Column{
				Name:     columnNames[i],
				TypeName: strings.ToUpper(ct.DatabaseTypeName()),
			}
		}

		if cbErr := stream.OnResultStart(driver.ResultHeader{
			StatementIndex: stmtIdx,
			Statement:      statement,
			Columns:        columns,
		}); cbErr != nil {
			cancelStmt()
			_ = rows.Close()
			_ = s.takeMessages()
			return false, cbErr
		}

		truncated, stmtErr, cbErr := streamRows(rows, columns, columnTypes, location, opts.MaxResultBytes, stream)
		if cbErr != nil {
			cancelStmt()
			_ = rows.Close()
			_ = s.takeMessages()
			return false, cbErr
		}
		if stmtErr != nil {
			_ = rows.Close()
			_ = s.takeMessages()
			if cbErr := stream.OnResultEnd(driver.ResultEnd{
				Err:     stmtErr,
				Latency: time.Since(startTime),
			}); cbErr != nil {
				return false, cbErr
			}
			return true, nil
		}
		msgs := s.takeMessages()
		_ = rows.Close()
		_ = s.takeMessages()
		var plan *driver.Plan
		if format, executed, ok := pganalysis.DescribeExplain(statement); ok {
			plan = &driver.Plan{
				Format:   strings.ToUpper(format),
				Executed: executed,
			}
		}
		if opts.Explain {
			plan = driver.ExplainPlan(&driver.Result{Truncated: truncated, Plan: plan}, explainFormat)
		}
		if cbErr := stream.OnResultEnd(driver.ResultEnd{
			Truncated: truncated,
			Latency:   time.Since(startTime),
			Messages:  msgs,
			Plan:      plan,
		}); cbErr != nil {
			return false, cbErr
		}
		return false, nil
	}

	// database/sql's Result states a count for every statement, so it cannot
	// tell a statement that reported none (CREATE TABLE, SET) from one that
	// reported 0 (UPDATE 0). Read PostgreSQL's command tag through pgx, as the
	// executor does; a tape's connection has no pgx underneath, so fall back to
	// database/sql there.
	var affectedRows *int64
	usedPgx := false
	err := s.conn.Raw(func(driverConn any) error {
		sc, ok := driverConn.(*stdlib.Conn)
		if !ok {
			return nil
		}
		usedPgx = true
		mrr := sc.Conn().PgConn().Exec(ctx, statement)
		var count int64
		for mrr.NextResult() {
			// Close drains any rows without retaining them: a DML statement with
			// RETURNING, or a SELECT with a data-modifying CTE, is classified as
			// not returning data, but can still answer with a large result set.
			tag, err := mrr.ResultReader().Close()
			if err != nil {
				_ = mrr.Close()
				return err
			}
			// A tag with no count (CREATE TABLE, SET) counts as 0.
			count += tag.RowsAffected()
		}
		if err := mrr.Close(); err != nil {
			return err
		}
		affectedRows = &count
		return nil
	})
	if err == nil && !usedPgx {
		sqlResult, execErr := s.conn.ExecContext(ctx, statement)
		if execErr != nil {
			err = execErr
		} else if count, raErr := sqlResult.RowsAffected(); raErr == nil {
			affectedRows = &count
		}
	}

	if cbErr := stream.OnResultStart(driver.ResultHeader{
		StatementIndex: stmtIdx,
		Statement:      statement,
	}); cbErr != nil {
		_ = s.takeMessages()
		return false, cbErr
	}
	if err != nil {
		_ = s.takeMessages()
		if cbErr := stream.OnResultEnd(driver.ResultEnd{
			Err:     err,
			Latency: time.Since(startTime),
		}); cbErr != nil {
			return false, cbErr
		}
		return true, nil
	}
	msgs := s.takeMessages()
	var plan *driver.Plan
	if opts.Explain {
		plan = driver.ExplainPlan(&driver.Result{}, explainFormat)
	}
	if cbErr := stream.OnResultEnd(driver.ResultEnd{
		AffectedRows: affectedRows,
		Latency:      time.Since(startTime),
		Messages:     msgs,
		Plan:         plan,
	}); cbErr != nil {
		return false, cbErr
	}
	return false, nil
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
			dest[i] = makeValueByTypeName(col.TypeName)
		}
		for rows.Next() {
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
	case "BIT", "VARBIT", "BYTEA", "GEOMETRY", "GEOGRAPHY":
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
			dbType := columnType.DatabaseTypeName()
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
// identifies a REAL value, which is what PostgreSQL prints for it; pgx widens a
// REAL to float64 exactly, so 0.1 would otherwise read 0.10000000149011612.
func shortestFloat32(f float64) float64 {
	shortest, err := strconv.ParseFloat(strconv.FormatFloat(f, 'g', -1, 32), 64)
	if err != nil {
		return f
	}
	return shortest
}

// padZeroes pads the fractional seconds of a TIME, TIMETZ or INTERVAL text
// value to acc digits, since PostgreSQL omits trailing fractional zeros.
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

// pgSessionLocation reads the session's TimeZone parameter immediately before
// a statement runs so every cell of its result set renders in one location;
// POSIX specifications Go's zoneinfo rejects fall back to UTC.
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

func trimStatement(statement string) string {
	return strings.TrimLeftFunc(strings.TrimRightFunc(statement, func(r rune) bool {
		return unicode.IsSpace(r) || r == ';'
	}), unicode.IsSpace)
}
