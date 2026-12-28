// Package driver is MySQL's implementation of the driver contract in
// github.com/bytebase/omni/driver: it connects through go-sql-driver/mysql,
// syncs a server's metadata into omni/metadata, dumps it as DDL, and runs
// interactive queries and change scripts.
//
// MySQL's wire handshake has no read-only session parameter, so
// driver.Config.ReadOnly is ignored.
package driver

import (
	"cmp"
	"context"
	"database/sql"
	sqldriver "database/sql/driver"
	"errors"
	"fmt"
	"io"
	"net"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	gomysql "github.com/go-sql-driver/mysql"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/driver"
)

var (
	_ driver.Driver       = (*Driver)(nil)
	_ driver.Executor     = (*Driver)(nil)
	_ driver.Prober       = (*Driver)(nil)
	_ driver.RowEstimator = (*Driver)(nil)
	_ driver.BinlogReader = (*Driver)(nil)
)

// Driver is an open MySQL driver: a pool of connections to one server and
// optional default database.
type Driver struct {
	db            *sql.DB
	databaseName  string
	engineVersion string
	appName       string
	killOnCancel  bool
	// q is the connection a sync reads through, set by syncSession.
	q queryer
}

// ExplainFormats returns the QueryOptions.ExplainFormat values Session.Query
// plans in, in the order a caller offers them. TEXT is a plain EXPLAIN, whose
// output follows the session's explain_format.
func ExplainFormats() []analysis.ExplainFormat {
	return []analysis.ExplainFormat{analysis.ExplainFormatText, analysis.ExplainFormatJSON}
}

// Engine is MySQL's driver.Engine.
var Engine = engine{driver.NewEngine[driver.NoOptions](Open, ExplainFormats)}

type engine struct{ driver.Engine }

var _ driver.ParamsValidator = Engine

// ValidateParams refuses allowAllFiles, in any case and spacing.
func (engine) ValidateParams(params map[string]string) error {
	return validateExtraParams(params)
}

// Open returns a driver for the server and database cfg names. It does not
// reach the server; Ping does.
func Open(_ context.Context, cfg driver.Config) (*Driver, error) {
	mc, err := connConfig(cfg)
	if err != nil {
		return nil, err
	}
	client, err := gomysql.NewConnector(mc)
	if err != nil {
		return nil, err
	}
	db := sql.OpenDB(connector{Connector: client, timeout: mc.Timeout})
	db.SetConnMaxLifetime(2 * time.Hour)
	db.SetMaxOpenConns(50)
	db.SetMaxIdleConns(15)
	return &Driver{
		db:            db,
		databaseName:  cfg.Database,
		engineVersion: cfg.EngineVersion,
		appName:       sanitizeCommentToken(cfg.ApplicationName),
		killOnCancel:  true,
	}, nil
}

// connector bounds a whole connection attempt by the connect timeout, which the
// client applies to the dial alone: a host that accepts the connection and
// never greets would otherwise hold Connect until its context ends.
type connector struct {
	sqldriver.Connector
	timeout time.Duration
}

func (c connector) Connect(ctx context.Context) (sqldriver.Conn, error) {
	if c.timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, c.timeout)
		defer cancel()
	}
	return c.Connector.Connect(ctx)
}

func connConfig(cfg driver.Config) (*gomysql.Config, error) {
	if cfg.User == "" {
		return nil, errors.New("user must be set")
	}
	if err := validateExtraParams(cfg.Params); err != nil {
		return nil, err
	}

	host := strings.TrimSpace(cfg.Host)
	if strings.HasPrefix(host, "[") && strings.HasSuffix(host, "]") {
		host = host[1 : len(host)-1]
	}
	port := strings.TrimSpace(cfg.Port)
	var netName, addr string
	switch {
	case cfg.Dial != nil:
		netName = "tcp"
		switch {
		case host != "" && port != "":
			addr = net.JoinHostPort(host, port)
		case host != "":
			addr = host
		default:
			addr = "dial"
		}
	case strings.HasPrefix(host, "/"):
		netName = "unix"
		addr = host
	default:
		if host == "" {
			return nil, errors.New("host must be set")
		}
		if port == "" {
			return nil, errors.New("port must be set")
		}
		netName = "tcp"
		addr = net.JoinHostPort(host, port)
	}

	params := []string{"multiStatements=true", "maxAllowedPacket=0"}
	keys := make([]string, 0, len(cfg.Params))
	for k := range cfg.Params {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		params = append(params, fmt.Sprintf("%s=%s", k, cfg.Params[k]))
	}

	mc, err := gomysql.ParseDSN("u@tcp(placeholder:3306)/?" + strings.Join(params, "&"))
	if err != nil {
		return nil, err
	}
	if mc.AllowAllFiles {
		return nil, errors.New("connection parameter \"allowAllFiles\" is not allowed for security reasons")
	}

	// program_name is the attribute MySQL's own clients name themselves by;
	// one in the caller's connectionAttributes wins. go-sql-driver splits the
	// list at commas, so the name cannot carry one.
	if cfg.ApplicationName != "" && !strings.Contains(","+mc.ConnectionAttributes, ",program_name:") {
		attr := "program_name:" + strings.ReplaceAll(cfg.ApplicationName, ",", "_")
		if mc.ConnectionAttributes != "" {
			attr = mc.ConnectionAttributes + "," + attr
		}
		mc.ConnectionAttributes = attr
	}

	if _, ok := cfg.Params["timeout"]; !ok {
		mc.Timeout = cfg.ConnectTimeout
	}
	mc.User = cfg.User
	mc.Passwd = cfg.Password
	mc.DBName = cfg.Database
	mc.Net = netName
	mc.Addr = addr
	if cfg.Dial != nil {
		mc.DialFunc = cfg.Dial
	}
	if cfg.TLS == nil && mc.TLS != nil && mc.TLS.ServerName == "placeholder" {
		if netName == "tcp" {
			mc.TLS.ServerName = host
		} else {
			mc.TLS.ServerName = ""
		}
	}

	if cfg.TLS != nil {
		tlsCfg, err := cfg.TLS(host)
		if err != nil {
			return nil, err
		}
		if tlsCfg == nil {
			return nil, errors.New("TLS configuration must not be nil")
		}
		mc.TLS = tlsCfg
		mc.TLSConfig = ""
		mc.AllowFallbackToPlaintext = false
	}
	return mc, nil
}

func validateExtraParams(params map[string]string) error {
	for key := range params {
		if strings.EqualFold(strings.TrimSpace(key), "allowallfiles") {
			return fmt.Errorf("connection parameter %q is not allowed for security reasons. This parameter can allow a malicious database server to read arbitrary files from the client", key)
		}
	}
	return nil
}

// sanitizeCommentToken makes s safe inside a /* */ comment. A terminator is
// replaced by a separator rather than removed, because removing every "*/"
// from "**//" leaves one.
func sanitizeCommentToken(s string) string {
	return strings.ReplaceAll(s, "*/", "* /")
}

func (d *Driver) withAppComment(stmt string) string {
	if d.appName == "" {
		return stmt
	}
	return fmt.Sprintf("/*app=%s*/ %s", d.appName, stmt)
}

func (d *Driver) readConnectionID(ctx context.Context, conn *sql.Conn) (uint64, error) {
	if !d.killOnCancel {
		return 0, nil
	}
	var raw string
	if err := conn.QueryRowContext(ctx, "SELECT CONNECTION_ID();").Scan(&raw); err != nil {
		return 0, err
	}
	return strconv.ParseUint(raw, 10, 64)
}

func (d *Driver) killQuery(connID uint64) bool {
	if !d.killOnCancel || connID == 0 {
		return false
	}
	killCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := d.db.ExecContext(killCtx, fmt.Sprintf("KILL QUERY %d", connID))
	return err == nil
}

func (d *Driver) killQueryOnCancel(err error, connID uint64) {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		d.killQuery(connID)
	}
}

// OpenDB wraps an existing *sql.DB (such as a testcontainer tape connection)
// as a Driver scoped to database. The caller retains ownership of db, whose
// connections must take several statements in a request (multiStatements).
func OpenDB(db *sql.DB, database, engineVersion string) *Driver {
	return &Driver{
		db:            db,
		databaseName:  database,
		engineVersion: engineVersion,
	}
}

type queryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// syncSession runs read on one connection whose sql_mode is pinned empty, as
// mysqldump does, since SHOW CREATE output follows the session's sql_mode:
// ANSI_QUOTES quotes identifiers with '"' there. The connection's own sql_mode
// is restored before it returns to the pool.
func syncSession[T any](ctx context.Context, d *Driver, read func(*Driver, context.Context) (T, error)) (T, error) {
	var zero T
	conn, err := d.db.Conn(ctx)
	if err != nil {
		return zero, err
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, "SET @omni_saved_sql_mode = @@SESSION.sql_mode, SESSION sql_mode = ''"); err != nil {
		return zero, err
	}
	s := *d
	s.q = conn
	v, err := read(&s, ctx)
	if _, rerr := conn.ExecContext(context.WithoutCancel(ctx), "SET SESSION sql_mode = @omni_saved_sql_mode"); rerr != nil {
		_ = conn.Raw(func(any) error { return sqldriver.ErrBadConn })
	}
	return v, err
}

// queryBatch is how many statements one request of queryEach holds.
const queryBatch = 1000

// queryEach runs queries, queryBatch to a request, since a sync asks about every
// table and a round trip for each takes minutes across regions. read takes the
// answer of queries[i]. An error ends the run, and done is the index of the
// query it is about.
func (d *Driver) queryEach(ctx context.Context, queries []string, read func(i int, rows *sql.Rows) error) (done int, err error) {
	for batch := range slices.Chunk(queries, queryBatch) {
		rows, err := d.q.QueryContext(ctx, strings.Join(batch, ";\n"))
		if err != nil {
			return done, fmt.Errorf("failed to execute query %q: %w", batch[0], err)
		}
		for i, query := range batch {
			if i > 0 && !rows.NextResultSet() {
				err = cmp.Or(rows.Err(), io.ErrUnexpectedEOF)
			} else if err = read(done, rows); err == nil {
				err = rows.Err()
			}
			if err != nil {
				_ = rows.Close()
				return done, fmt.Errorf("failed to execute query %q: %w", query, err)
			}
			done++
		}
		if err := rows.Close(); err != nil {
			return done, err
		}
	}
	return done, nil
}

// showCreate hands use the statement SHOW CREATE states for each named object
// of the database, or "" when it states none.
func (d *Driver) showCreate(ctx context.Context, kind string, names []string, use func(i int, statement string)) error {
	column := "Create " + kind
	if kind == "TRIGGER" {
		column = "SQL Original Statement"
	}
	queries := make([]string, len(names))
	for i, name := range names {
		queries[i] = fmt.Sprintf("SHOW CREATE %s %s.%s", kind, quoteBacktick(d.databaseName), quoteBacktick(name))
	}
	_, err := d.queryEach(ctx, queries, func(i int, rows *sql.Rows) error {
		columns, err := rows.Columns()
		if err != nil {
			return err
		}
		at := slices.IndexFunc(columns, func(c string) bool { return strings.EqualFold(c, column) })
		if at < 0 {
			return fmt.Errorf("failed to find column %s", column)
		}
		var statement sql.NullString
		dest := make([]any, len(columns))
		for j := range dest {
			dest[j] = new(any)
		}
		dest[at] = &statement
		for rows.Next() {
			if err := rows.Scan(dest...); err != nil {
				return err
			}
		}
		use(i, statement.String)
		return nil
	})
	return err
}

// Ping reaches the server.
func (d *Driver) Ping(ctx context.Context) error {
	return d.db.PingContext(ctx)
}

// Close closes the driver's connections.
func (d *Driver) Close() error {
	return d.db.Close()
}

var versionPrefixRe = regexp.MustCompile(`^\d+\.\d+\.\d+`)

func (d *Driver) getVersion(ctx context.Context) (string, string, error) {
	const query = "SELECT VERSION()"
	var raw string
	if err := d.q.QueryRowContext(ctx, query).Scan(&raw); err != nil {
		return "", "", fmt.Errorf("failed to execute query %q: %w", query, err)
	}
	return parseVersion(raw)
}

func parseVersion(version string) (string, string, error) {
	loc := versionPrefixRe.FindStringIndex(version)
	if loc == nil {
		return "", "", fmt.Errorf("failed to parse version %q", version)
	}
	return version[loc[0]:loc[1]], version[loc[1]:], nil
}

func (d *Driver) getServerVariable(ctx context.Context, varName string) (string, error) {
	query := fmt.Sprintf("SHOW VARIABLES LIKE '%s'", strings.ReplaceAll(varName, "'", "''"))
	var found, value string
	if err := d.q.QueryRowContext(ctx, query).Scan(&found, &value); err != nil {
		return "", fmt.Errorf("failed to execute query %q: %w", query, err)
	}
	if varName != found {
		return "", fmt.Errorf("expecting variable %s, but got %s", varName, found)
	}
	return value, nil
}

func (d *Driver) getInstanceRoles(ctx context.Context) []*driver.Role {
	users, err := d.getUsersFromMySQLUser(ctx)
	if err != nil {
		users, err = d.getUsersFromUserAttributes(ctx)
		if err != nil {
			return nil
		}
	}

	queries := make([]string, len(users))
	for i, u := range users {
		queries[i] = "SHOW GRANTS FOR " + u.quoted
	}
	var roles []*driver.Role
	// An account whose grants cannot be read is left out, and the run resumes
	// after it.
	for next := 0; next < len(users); next++ {
		first := next
		done, _ := d.queryEach(ctx, queries[first:], func(i int, rows *sql.Rows) error {
			grants, err := scanGrants(rows)
			if err != nil {
				return err
			}
			attr := strings.Join(grants, "\n")
			roles = append(roles, &driver.Role{Name: users[first+i].display, Attribute: &attr})
			return nil
		})
		next += done
	}
	return roles
}

type mysqlAccount struct {
	display string
	quoted  string
}

func formatAccount(user, host string) mysqlAccount {
	return mysqlAccount{
		display: fmt.Sprintf("'%s'@'%s'", user, host),
		quoted:  fmt.Sprintf("%s@%s", quoteSingle(user), quoteSingle(host)),
	}
}

func scanGrants(rows *sql.Rows) ([]string, error) {
	grants := []string{}
	for rows.Next() {
		var grant string
		if err := rows.Scan(&grant); err != nil {
			return nil, err
		}
		grants = append(grants, grant)
	}
	return grants, rows.Err()
}

func (d *Driver) getUsersFromUserAttributes(ctx context.Context) ([]mysqlAccount, error) {
	const query = `
	SELECT
		user,
		host
	FROM information_schema.user_attributes
	WHERE user <> ''
		AND user NOT LIKE 'mysql.%'
	ORDER BY user, host
	`
	return d.scanAccounts(ctx, query, "information_schema.user_attributes")
}

func (d *Driver) getUsersFromMySQLUser(ctx context.Context) ([]mysqlAccount, error) {
	const query = `
	SELECT
		user,
		host
	FROM mysql.user
	WHERE user <> ''
		AND user NOT LIKE 'mysql.%'
	ORDER BY user, host
	`
	return d.scanAccounts(ctx, query, "mysql.user")
}

func (d *Driver) scanAccounts(ctx context.Context, query, table string) ([]mysqlAccount, error) {
	rows, err := d.q.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query %s: %w", table, err)
	}
	defer rows.Close()

	var accounts []mysqlAccount
	for rows.Next() {
		var user, host string
		if err := rows.Scan(&user, &host); err != nil {
			return nil, err
		}
		accounts = append(accounts, formatAccount(user, host))
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate %s: %w", table, err)
	}
	return accounts, nil
}

func quoteBacktick(name string) string {
	return "`" + strings.ReplaceAll(name, "`", "``") + "`"
}

func quoteSingle(s string) string {
	escaped := strings.ReplaceAll(s, `\`, `\\`)
	escaped = strings.ReplaceAll(escaped, `'`, `''`)
	return "'" + escaped + "'"
}
