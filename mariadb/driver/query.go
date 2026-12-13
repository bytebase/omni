package driver

import (
	"context"
	"database/sql"
	sqldriver "database/sql/driver"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/bytebase/omni/driver"
	mariadbanalysis "github.com/bytebase/omni/mariadb/analysis"
	"github.com/bytebase/omni/mariadb/ast"
	mariadbparser "github.com/bytebase/omni/mariadb/parser"
)

// Session opens one server connection held until Close so session variables
// and temporary tables persist across Query calls. The session starts lexing
// as omni does even when the server's default sql_mode differs: see
// keepOmniLexing.
func (d *Driver) Session(ctx context.Context) (driver.Session, error) {
	conn, err := d.db.Conn(ctx)
	if err != nil {
		return nil, err
	}
	connID, err := d.readConnectionID(ctx, conn)
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	s := &session{driver: d, conn: conn, connID: connID}
	if _, err := s.keepOmniLexing(ctx); err != nil {
		discardConn(conn)
		return nil, err
	}
	return s, nil
}

type session struct {
	driver *Driver
	conn   *sql.Conn
	connID uint64
}

// Close discards the physical connection: see discardConn.
func (s *session) Close() error {
	discardConn(s.conn)
	return nil
}

// discardConn closes conn's physical connection instead of returning it to the
// pool. MariaDB's session state outlives a statement — the default database,
// session variables, temporary tables, an open transaction — and
// go-sql-driver's ResetSession only checks that the connection is alive, so a
// pooled connection would hand that state to the next caller. Returning
// ErrBadConn from Raw makes database/sql close it, and marks the Conn used up,
// so no further call is needed.
func discardConn(conn *sql.Conn) {
	_ = conn.Raw(func(any) error { return sqldriver.ErrBadConn })
}

// lexicalModes are the sql_mode flags under which MariaDB reads a statement's
// text differently from omni: ANSI_QUOTES makes "x" a name, and
// NO_BACKSLASH_ESCAPES makes a backslash in a string a plain character. The
// combination modes that include ANSI_QUOTES turn it on again whenever the mode
// is set, and ORACLE also switches the server to another grammar.
var lexicalModes = []string{"ANSI_QUOTES", "NO_BACKSLASH_ESCAPES", "ANSI", "ORACLE", "MSSQL", "DB2", "POSTGRESQL", "MAXDB"}

// backslashCharsets are the character sets in which a backslash byte can end a
// multibyte character. With one of them as character_set_client, a backslash
// after such a lead byte in the UTF-8 text a caller sends escapes nothing.
var backslashCharsets = []string{"big5", "cp932", "gb18030", "gbk", "sjis"}

var errLexing = errors.New("a query session cannot turn on ANSI_QUOTES or NO_BACKSLASH_ESCAPES in sql_mode, or set character_set_client to a character set in which a backslash can end a character, because its statements are split and analyzed without them; the session was set back")

// keepOmniLexing turns lexicalModes off in the session's sql_mode, keeping its
// other flags, sets a backslashCharsets character_set_client back to utf8mb4,
// and reports whether it changed either. Every statement is split, rewritten
// and analyzed as UTF-8 in the default lexical mode, and otherwise text the
// analysis reads as a string can be a column the server returns.
func (s *session) keepOmniLexing(ctx context.Context) (bool, error) {
	var mode, charset string
	if err := s.conn.QueryRowContext(ctx, "SELECT @@SESSION.sql_mode, @@SESSION.character_set_client").Scan(&mode, &charset); err != nil {
		return false, err
	}
	var sets []string
	modes := strings.Split(mode, ",")
	kept := slices.DeleteFunc(slices.Clone(modes), func(m string) bool {
		return slices.Contains(lexicalModes, strings.ToUpper(strings.TrimSpace(m)))
	})
	if len(kept) != len(modes) {
		sets = append(sets, "SESSION sql_mode = '"+strings.Join(kept, ",")+"'")
	}
	if slices.Contains(backslashCharsets, strings.ToLower(charset)) {
		sets = append(sets, "SESSION character_set_client = utf8mb4")
	}
	if len(sets) == 0 {
		return false, nil
	}
	_, err := s.conn.ExecContext(ctx, "SET "+strings.Join(sets, ", "))
	return true, err
}

// Query runs each non-empty statement of script in order on the session's
// connection. Errors returned by MariaDB unwrap to *mysql.MySQLError. A
// script the parser cannot read is the call's error and no statement of it
// runs: every statement is parsed before the first is sent.
//
// A statement that may change how the server lexes and leaves it lexing
// otherwise than omni fails with errLexing once the session is set back, and
// the script stops: see keepOmniLexing.
func (s *session) Query(ctx context.Context, script string, opts driver.QueryOptions) ([]*driver.Result, error) {
	rawStmts := splitCommands(script)
	if len(rawStmts) == 0 {
		return nil, nil
	}

	type preparedStmt struct {
		text        string
		returnsData bool
		// checkLexing is a statement that may change how the server lexes the
		// next one: see mayChangeLexing.
		checkLexing bool
	}
	prepared := make([]preparedStmt, 0, len(rawStmts))
	for _, cmd := range rawStmts {
		statement := cmd.Text
		if opts.Explain {
			// A statement that does not parse returns the parser's own error, as it
			// does below, not the one Explain words for the editor.
			if _, err := mariadbparser.Parse(statement); err != nil {
				return nil, err
			}
			explained, err := mariadbanalysis.Engine.Explain(statement, opts.ExplainFormat)
			if err != nil {
				return nil, err
			}
			statement = explained
		} else if opts.Limit > 0 {
			statement = mariadbanalysis.StatementWithResultLimit(statement, opts.Limit)
		}

		parsed, err := mariadbparser.Parse(statement)
		if err != nil {
			return nil, err
		}
		if len(parsed.Items) == 0 {
			continue
		}
		readOnly, returnsData := mariadbanalysis.ValidateQuery(parsed.Items)
		checkLexing := !(readOnly && returnsData) && slices.ContainsFunc(parsed.Items, mayChangeLexing)
		// A statement the read-only whitelist does not name may still answer
		// with rows, and masking withholds the rows of a statement whose
		// columns the caller's analysis cannot trace.
		if serverReturnsRows(parsed.Items[0]) {
			returnsData = !opts.MaskingEnabled
		}
		prepared = append(prepared, preparedStmt{text: statement, returnsData: returnsData, checkLexing: checkLexing})
	}

	var results []*driver.Result
	for _, stmt := range prepared {
		startTime := time.Now()
		res, err := s.runStatement(ctx, stmt.text, stmt.returnsData, opts.MaxResultBytes)
		if stmt.checkLexing {
			// A failed statement keeps its own error, but the check still runs.
			setBack, checkErr := s.keepOmniLexing(ctx)
			if err == nil {
				err = checkErr
				if err == nil && setBack {
					err = errLexing
				}
			}
		}
		stop := false
		if err != nil {
			s.driver.killQueryOnCancel(err, s.connID)
			res = &driver.Result{Err: err}
			stop = true
		}
		res.Statement = stmt.text
		res.Latency = time.Since(startTime)
		results = append(results, res)
		if stop {
			break
		}
	}
	if opts.Explain {
		format := driver.ExplainPlanFormat(opts.ExplainFormat, ExplainFormats())
		for _, res := range results {
			res.Plan = driver.ExplainPlan(res, format)
		}
	}
	return results, nil
}

// mayChangeLexing reports whether node may change the session's sql_mode or
// character_set_client. A DML or DDL statement does not, since a stored
// program it runs restores both when it returns, and a check after one would
// reset the ROW_COUNT(), FOUND_ROWS() and warnings the caller may read next.
func mayChangeLexing(node ast.Node) bool {
	t := mariadbanalysis.StatementTypeOf(node)
	return t == mariadbanalysis.StatementTypeUnspecified || t == mariadbanalysis.Execute
}

func (s *session) runStatement(ctx context.Context, statement string, returnsData bool, maxResultBytes int64) (*driver.Result, error) {
	if returnsData {
		rows, err := s.conn.QueryContext(ctx, s.driver.withAppComment(statement))
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		res, err := readRows(rows, maxResultBytes)
		if err != nil {
			return nil, err
		}
		// Only the first result set is the statement's result. The rest are
		// drained rather than closed, because a later set can carry the
		// statement's error, as a procedure that selects and then signals does.
		for rows.NextResultSet() {
			for rows.Next() {
			}
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}
		if format, executed, ok := mariadbanalysis.DescribeExplain(statement); ok {
			res.Plan = &driver.Plan{
				Format:   strings.ToUpper(format),
				Executed: executed,
			}
		}
		return res, nil
	}

	sqlResult, err := s.conn.ExecContext(ctx, statement)
	if err != nil {
		return nil, err
	}
	affectedRows, err := sqlResult.RowsAffected()
	if err != nil {
		affectedRows = 0
	}
	return &driver.Result{AffectedRows: &affectedRows}, nil
}

// serverReturnsRows reports whether the server answers node with a result set
// whose columns mariadb/analysis's result lineage does not trace: a stored
// procedure's result sets, a table check's diagnosis, a handler's read, and the
// rows a write's RETURNING selects (mariadb/analysis classifies those writes as
// DML and traces no columns for them). It is what the pinned servers answer with
// columns; DO, SET, FLUSH, a cache load without a cache, and a write without
// RETURNING answer none.
func serverReturnsRows(node ast.Node) bool {
	switch stmt := node.(type) {
	case *ast.CallStmt, *ast.CheckTableStmt, *ast.ChecksumTableStmt,
		*ast.AnalyzeTableStmt, *ast.OptimizeTableStmt, *ast.RepairTableStmt,
		*ast.LoadIndexIntoCacheStmt, *ast.HandlerReadStmt:
		return true
	case *ast.InsertStmt:
		return len(stmt.Returning) > 0
	case *ast.DeleteStmt:
		return len(stmt.Returning) > 0
	}
	return false
}

func readRows(rows *sql.Rows, maxResultBytes int64) (*driver.Result, error) {
	columnNames, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	columnTypes, err := rows.ColumnTypes()
	if err != nil {
		return nil, err
	}
	columns := make([]driver.Column, len(columnNames))
	for i, ct := range columnTypes {
		columns[i] = driver.Column{
			Name:     columnNames[i],
			TypeName: strings.ToUpper(ct.DatabaseTypeName()),
		}
	}
	res := &driver.Result{Columns: columns}
	totalBytes := driver.HeaderByteSize(columns)

	if len(columns) > 0 {
		for rows.Next() {
			dest := make([]any, len(columns))
			for i, col := range columns {
				dest[i] = makeValueByTypeName(col.TypeName)
			}
			if err := rows.Scan(dest...); err != nil {
				return nil, err
			}
			row := make([]driver.Value, len(columns))
			for i, col := range columns {
				row[i] = convertValue(col.TypeName, columnTypes[i], dest[i])
			}
			res.Rows = append(res.Rows, row)
			if maxResultBytes > 0 {
				totalBytes += driver.RowByteSize(row)
				if totalBytes > maxResultBytes {
					res.Truncated = true
					break
				}
			}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return res, nil
}

func makeValueByTypeName(typeName string) any {
	switch typeName {
	case "VARCHAR", "TEXT", "UUID", "DATETIME", "TIMESTAMP":
		return new(sql.NullString)
	case "BOOL":
		return new(sql.NullBool)
	case "INT", "INTEGER", "TINYINT", "SMALLINT", "MEDIUMINT", "BIGINT", "INT2", "INT4", "INT8":
		return new(sql.NullInt64)
	case "UNSIGNED TINYINT", "UNSIGNED SMALLINT", "UNSIGNED MEDIUMINT", "UNSIGNED INT", "UNSIGNED BIGINT":
		return new(sql.Null[uint64])
	case "FLOAT", "DOUBLE", "FLOAT4", "FLOAT8":
		return new(sql.NullFloat64)
	case "BIT", "VARBIT", "BINARY", "VARBINARY", "BLOB", "TINYBLOB", "MEDIUMBLOB", "LONGBLOB", "GEOMETRY":
		return new([]byte)
	default:
		return new(sql.NullString)
	}
}

func convertValue(typeName string, columnType *sql.ColumnType, value any) driver.Value {
	switch raw := value.(type) {
	case *sql.NullString:
		if raw.Valid {
			_, scale, _ := columnType.DecimalSize()
			if typeName == "TIMESTAMP" || typeName == "DATETIME" {
				return parseTimestampOrStringValue(raw.String, int32(scale))
			}
			return driver.Value{Kind: driver.String, String: raw.String}
		}
	case *sql.NullInt64:
		if raw.Valid {
			return driver.Value{Kind: driver.Int64, Int64: raw.Int64}
		}
	case *sql.Null[uint64]:
		if raw.Valid {
			return driver.Value{Kind: driver.Uint64, Uint64: raw.V}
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
	}
	return driver.Value{Kind: driver.Null}
}

func parseTimestampOrStringValue(raw string, scale int32) driver.Value {
	var t time.Time
	var err error
	switch {
	case strings.Contains(raw, "T"):
		// A caller that sets the client's parseTime parameter is handed a
		// time.Time, which database/sql renders as RFC 3339 into the string
		// the column scans into.
		t, err = time.Parse(time.RFC3339Nano, raw)
	case strings.Contains(raw, "."):
		t, err = time.Parse("2006-01-02 15:04:05.999999999", raw)
	default:
		t, err = time.Parse(time.DateTime, raw)
	}
	if err != nil || t.Year() < 1 || t.Year() > 9999 {
		return driver.Value{Kind: driver.String, String: raw}
	}
	// The contract's Timestamp is a wall clock in UTC fields, so the calendar
	// fields are rebuilt there rather than converted: a client that renders a
	// value in another zone, as parseTime with loc does, then reports the same
	// wall clock and the same instant everywhere.
	t = time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), time.UTC)
	return driver.Value{Kind: driver.Timestamp, Time: t, Precision: scale}
}
