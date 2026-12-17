package driver

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"time"

	trinodb "github.com/trinodb/trino-go-client/trino"

	"github.com/bytebase/omni/driver"
	trinoanalysis "github.com/bytebase/omni/trino/analysis"
	"github.com/bytebase/omni/trino/parser"
)

// Session opens one server connection, held until Close, so what a statement
// sets on it (the schema, a session property) holds for the next.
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

// Query runs each statement of script in order on the session's connection.
// Errors returned by Trino unwrap to *trinodb.ErrQueryFailed, whose Reason is
// the server's *trinodb.ErrTrino.
func (s *session) Query(ctx context.Context, script string, opts driver.QueryOptions) ([]*driver.Result, error) {
	return driver.CollectResults(ctx, s, script, opts)
}

// QueryStream runs each statement of script in order on the session's
// connection and streams rows into stream without materializing Result.Rows.
func (s *session) QueryStream(ctx context.Context, script string, opts driver.QueryOptions, stream driver.ResultStream) error {
	segments := parser.Split(script)

	stmtIdx := 0
	for _, segment := range segments {
		if segment.Empty() {
			continue
		}
		if opts.Schema != "" {
			escaped := strings.ReplaceAll(opts.Schema, `"`, `""`)
			// The schema names the connection's own setting, not anything in
			// the statement, so it is quoted rather than parameterized. USE of
			// a bare schema keeps the catalog an earlier statement chose.
			if _, err := s.conn.ExecContext(ctx, fmt.Sprintf("USE \"%s\"", escaped)); err != nil {
				return fmt.Errorf("failed to set schema: %w", err)
			}
		}
		statement := trimStatement(segment.Text)
		startTime := time.Now()
		stop, err := s.streamStatement(ctx, stmtIdx, statement, opts, stream, startTime)
		if err != nil {
			return err
		}
		if stop {
			break
		}
		stmtIdx++
	}
	return nil
}

func (s *session) streamStatement(
	ctx context.Context,
	stmtIdx int,
	statement string,
	opts driver.QueryOptions,
	stream driver.ResultStream,
	startTime time.Time,
) (stop bool, streamErr error) {
	// Row-returning statements are told from the rest by their leading keyword,
	// not by parsing, so a statement this rule misreads runs on the exec path,
	// which discards the rows it returns.
	returnsData := returnsRows(statement)
	if opts.Explain {
		explained, err := trinoanalysis.Engine.Explain(statement, opts.ExplainFormat)
		if err != nil {
			return emitStatementError(stmtIdx, statement, err, startTime, stream)
		}
		statement = explained
		returnsData = true
	} else if limitable(statement) && opts.Limit > 0 {
		// A plan of a statement the caller did not write answers the wrong
		// question, so the limit applies only when the statement runs.
		statement = applyLimit(statement, opts.Limit)
	}

	if returnsData {
		stmtCtx, cancelStmt := context.WithCancel(ctx)
		defer cancelStmt()
		rows, err := s.conn.QueryContext(stmtCtx, statement)
		if err != nil {
			return emitStatementError(stmtIdx, statement, err, startTime, stream)
		}
		defer rows.Close()

		columnNames, err := rows.Columns()
		if err != nil {
			_ = rows.Close()
			return emitStatementError(stmtIdx, statement, err, startTime, stream)
		}
		columnTypes, err := rows.ColumnTypes()
		if err != nil {
			_ = rows.Close()
			return emitStatementError(stmtIdx, statement, err, startTime, stream)
		}
		columns := make([]driver.Column, len(columnNames))
		for i, columnType := range columnTypes {
			columns[i] = driver.Column{
				Name:     columnNames[i],
				TypeName: strings.ToUpper(columnType.DatabaseTypeName()),
			}
		}

		if cbErr := stream.OnResultStart(driver.ResultHeader{
			StatementIndex: stmtIdx,
			Statement:      statement,
			Columns:        columns,
		}); cbErr != nil {
			cancelStmt()
			_ = rows.Close()
			return false, cbErr
		}

		truncated, stmtErr, cbErr := streamRows(rows, columns, columnTypes, opts.MaxResultBytes, stream)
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
		if cbErr := stream.OnResultEnd(driver.ResultEnd{
			Truncated: truncated,
			Latency:   time.Since(startTime),
			Plan:      describeExplain(statement),
		}); cbErr != nil {
			return false, cbErr
		}
		return false, nil
	}

	execResult, err := s.conn.ExecContext(ctx, statement)
	if cbErr := stream.OnResultStart(driver.ResultHeader{
		StatementIndex: stmtIdx,
		Statement:      statement,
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
	// The client reads a statement with no updateCount (DDL, SET) as 0.
	affectedRows, err := execResult.RowsAffected()
	if err != nil {
		affectedRows = 0
	}
	if cbErr := stream.OnResultEnd(driver.ResultEnd{
		AffectedRows: &affectedRows,
		Latency:      time.Since(startTime),
		Plan:         describeExplain(statement),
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

// streamRows streams a result set into stream, stopping at maxResultBytes when
// that is positive.
func streamRows(
	rows *sql.Rows,
	columns []driver.Column,
	columnTypes []*sql.ColumnType,
	maxResultBytes int64,
	stream driver.ResultStream,
) (truncated bool, stmtErr error, streamErr error) {
	batcher := driver.NewRowBatcher(columns, maxResultBytes, stream)
	if len(columns) > 0 {
		dest := make([]any, len(columns))
		for i, column := range columns {
			dest[i] = makeValueByTypeName(column.TypeName)
		}
		for rows.Next() {
			for _, d := range dest {
				switch raw := d.(type) {
				case *[]byte:
					*raw = nil
				case *trinodb.Variant:
					*raw = trinodb.Variant{}
				}
			}
			if err := rows.Scan(dest...); err != nil {
				return batcher.Truncated(), err, nil
			}
			row := batcher.NextRow()
			for i, column := range columns {
				row[i] = convertValue(column.TypeName, columnTypes[i], dest[i])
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

// describeExplain reports the plan a statement answered with, when it is one:
// an explain request rewrites the statement, and a caller's own EXPLAIN runs as
// written.
func describeExplain(statement string) *driver.Plan {
	format, executed, ok := trinoanalysis.DescribeExplain(statement)
	if !ok {
		return nil
	}
	return &driver.Plan{Format: format, Executed: executed}
}

// codeEnd returns the offset just past statement's last token, before any
// trailing comment or whitespace.
func codeEnd(statement string) int {
	tokens, _ := parser.Tokenize(statement)
	end := 0
	for i, token := range tokens {
		if i == len(tokens)-1 {
			// The list ends with the end-of-input token.
			break
		}
		end = token.Loc.End
	}
	return end
}

// keywordKinds resolves the keywords the row-returning and limit rules read.
var keywordKinds = func() map[string]parser.TokenKind {
	kinds := map[string]parser.TokenKind{}
	for _, name := range []string{"SELECT", "WITH", "TABLE", "VALUES", "SHOW", "DESCRIBE", "DESC", "EXPLAIN"} {
		kind, ok := parser.KeywordToken(name)
		if !ok {
			panic("trino/driver: unknown keyword: " + name)
		}
		kinds[name] = kind
	}
	return kinds
}()

// firstToken returns statement's first token, skipping comments and whitespace.
func firstToken(statement string) parser.Token {
	return parser.NewLexer(statement).NextToken()
}

// returnsRows reports whether statement returns a result set. The SELECT family
// leads with a keyword or a parenthesized query; SHOW, DESCRIBE/DESC and EXPLAIN
// return rows too. SET and RESET SESSION are the SELECT family's exceptions:
// they report no rows, so they run on the exec path.
func returnsRows(statement string) bool {
	token := firstToken(statement)
	if token.Kind == int('(') {
		return true
	}
	for _, name := range []string{"SELECT", "WITH", "TABLE", "VALUES", "SHOW", "DESCRIBE", "DESC", "EXPLAIN"} {
		if token.Kind == keywordKinds[name] {
			return true
		}
	}
	return false
}

// limitable reports whether statement accepts a LIMIT clause: the SELECT family,
// which Trino's SHOW, DESCRIBE and EXPLAIN do not.
func limitable(statement string) bool {
	token := firstToken(statement)
	if token.Kind == int('(') {
		return true
	}
	for _, name := range []string{"SELECT", "WITH", "TABLE", "VALUES"} {
		if token.Kind == keywordKinds[name] {
			return true
		}
	}
	return false
}

// applyLimit caps statement's rows by appending a LIMIT, unless the statement
// holds one of its own. Trino's OFFSET precedes its LIMIT, so the clause goes
// last; it lands just past the last token so a trailing comment does not
// swallow it.
func applyLimit(statement string, limit int) string {
	hasCap, known := rowCap(statement)
	// A statement the parser cannot read is left as written: the rewrite would
	// risk a second clause on a tree we cannot see (Trino accepts syntax the
	// local parser does not, and a syntax error needs no cap).
	if !known || hasCap {
		return statement
	}
	at := codeEnd(statement)
	return fmt.Sprintf("%s LIMIT %d%s", statement[:at], limit, statement[at:])
}

// rowCap reports whether statement already caps its rows with a LIMIT or FETCH
// clause, and whether the parser could tell. It asks the parser because LIMIT
// and FETCH are non-reserved in Trino: `SELECT t.limit FROM t(limit)` names a
// column, and only the tree tells the clause from the name.
func rowCap(statement string) (hasCap, known bool) {
	file, err := parser.Parse(statement)
	if err != nil || file == nil || len(file.Stmts) != 1 {
		return false, false
	}
	var query *parser.Query
	switch stmt := file.Stmts[0].(type) {
	case *parser.QueryStmt:
		query = stmt.Query
	case *parser.WithFunctionStmt:
		query = stmt.Query
	}
	if query == nil {
		return false, false
	}
	return query.Limit != nil || query.Fetch != nil, true
}

// trimStatement trims a segment the way Bytebase's splitter trimmed the
// statements it returned, so a caller reads the text without its padding.
func trimStatement(statement string) string {
	return strings.Trim(statement, " \n\t")
}

// trinoTimeLayout renders a TIME the way Trino and PostgreSQL print one, which
// is what a SQL client shows: the fraction when the column's type carries one,
// and nothing when it does not. The nines trim trailing zeros and take the
// decimal point with them, so TIME keeps 12:34:56 while TIME(3) keeps
// 12:34:56.789 instead of losing it.
//
// A zoned time keeps its offset as well, since dropping it moves the instant.
const (
	trinoTimeLayout   = "15:04:05.999999999"
	trinoTimeTZLayout = trinoTimeLayout + "-07:00"
)

func makeValueByTypeName(typeName string) any {
	switch typeName {
	case "VARCHAR", "TEXT", "CHAR", "TIMESTAMP", "TIMESTAMP WITH TIME ZONE", "TIMESTAMP WITHOUT TIME ZONE":
		return new(sql.NullString)
	case "BOOLEAN":
		return new(sql.NullBool)
	case "TINYINT", "SMALLINT", "INTEGER", "BIGINT":
		return new(sql.NullInt64)
	case "REAL", "DOUBLE":
		return new(sql.NullFloat64)
	// DECIMAL keeps its exact value as text: a float64 cannot hold every
	// decimal Trino returns.
	case "DECIMAL":
		return new(sql.NullString)
	case "VARBINARY", "BINARY":
		return new([]byte)
	// The driver hands a VARIANT column a trino.Variant, which the default
	// *sql.NullString below cannot hold, failing the whole query.
	case "VARIANT":
		return new(trinodb.Variant)
	// The driver decodes these to time.Time. Left to the default below, Go
	// renders them through *sql.NullString as RFC3339Nano, so a DATE came back
	// as 2026-01-02T00:00:00Z and a TIME as 0000-01-01T12:34:56Z.
	case "DATE", "TIME", "TIME WITH TIME ZONE":
		return new(sql.NullTime)
	default:
		return new(sql.NullString)
	}
}

func convertValue(typeName string, columnType *sql.ColumnType, value any) driver.Value {
	switch raw := value.(type) {
	case *sql.NullString:
		if raw.Valid {
			if strings.Contains(typeName, "TIMESTAMP") {
				if t, err := parseScannedTime(raw.String); err == nil {
					kind := driver.Timestamp
					if strings.Contains(typeName, "TIME ZONE") {
						kind = driver.TimestampTZ
					}
					// A tape recorded before it carried precision has none, so keep the
					// 6 the driver used to report.
					precision := int64(6)
					if p, _, ok := columnType.DecimalSize(); ok {
						precision = p
					}
					if !driver.TimestampInRange(t) {
						return driver.Value{Kind: driver.String, String: formatTimestamp(t, kind == driver.TimestampTZ, precision)}
					}
					return driver.Value{Kind: kind, Time: t, Precision: int32(precision)}
				}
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
			return driver.Value{Kind: driver.Float64, Float64: raw.Float64}
		}
	case *sql.NullTime:
		if raw.Valid {
			layout := trinoTimeLayout
			switch typeName {
			case "DATE":
				layout = time.DateOnly
			case "TIME WITH TIME ZONE":
				layout = trinoTimeTZLayout
			}
			return driver.Value{Kind: driver.String, String: raw.Time.Format(layout)}
		}
	case *trinodb.Variant:
		// String is the JSON text the server returns for CAST(v AS JSON). A
		// VARIANT null is valid and renders as "null", unlike a SQL NULL.
		if raw.Valid {
			return driver.Value{Kind: driver.String, String: raw.String()}
		}
	}
	return driver.Value{Kind: driver.Null}
}

// parseScannedTime reads the RFC 3339 text database/sql writes for the client's
// time.Time, which spells a year outside 0000-9999 with a sign or a fifth digit
// that time.Parse rejects.
func parseScannedTime(text string) (time.Time, error) {
	t, err := time.Parse(time.RFC3339Nano, text)
	end := strings.IndexByte(text[min(1, len(text)):], '-') + 1
	if err == nil || end <= 0 {
		return t, err
	}
	year, yearErr := strconv.Atoi(text[:end])
	if yearErr != nil {
		return t, err
	}
	// Year 2000 is a leap year, so February 29 parses. A fixed zone keeps the
	// written offset, which the local zone may not have had in that year.
	t, err = time.Parse(time.RFC3339Nano, "2000"+text[end:])
	if err != nil {
		return t, err
	}
	location := time.UTC
	if t.Location() != time.UTC {
		_, offset := t.Zone()
		location = time.FixedZone("", offset)
	}
	return time.Date(year, t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), location), nil
}

// formatTimestamp spells t as CAST(... AS varchar) does: the fractional digits
// its precision names, a year past 9999 with a plus sign, and a zone as its
// offset or UTC. A zone name the client read is lost to the RFC 3339 text it
// hands over.
func formatTimestamp(t time.Time, withZone bool, precision int64) string {
	layout := "2006-01-02 15:04:05"
	if t.Year() > 9999 {
		layout = "+" + layout
	}
	if precision > 0 {
		layout += "." + strings.Repeat("0", int(min(precision, 9)))
	}
	switch {
	case !withZone:
	case t.Location() == time.UTC:
		layout += " UTC"
	default:
		layout += " -07:00"
	}
	return t.Format(layout)
}
