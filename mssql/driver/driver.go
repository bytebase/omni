// Package driver is SQL Server's implementation of the driver contract in
// github.com/bytebase/omni/driver: it connects through go-mssqldb, syncs a
// server's metadata into omni/metadata, and runs interactive queries and
// change scripts.
//
// It implements Driver, Syncer, Dumper, Querier, Executor, planner row estimates,
// and the live probes the reviews run. The catalog owns SQL Server DDL
// rendering; Dump passes synced metadata through it.
//
// A batch is sent as one request, so what SQL Server scopes to it holds across
// its statements. SQL Server reports a batch's per-statement row counts only
// through the *sqlexp.ReturnMessage message loop: MsgRowsAffected arrives
// interleaved with MsgNext and MsgNextResultSet. A tape holds a request's
// result sets in order and one affected count for an exec, and it can carry
// neither the message object the counts are delivered on nor their order
// beside the result sets, so only a lone statement's count is read. A batch's
// row-count statements therefore carry no AffectedRows.
//
// A statement that reports no count at all (DDL, SET, SELECT @v = ...) has a
// Result with no AffectedRows, rather than a count of zero.
//
// QueryOptions.Explain turns the session's plan output on for the statement, so
// a plan is the statement's rows: Result.Plan names the output the request
// asked for (XML for SHOWPLAN_XML, TEXT for SHOWPLAN_ALL) and records that the
// statement did not run.
//
// Config.TLS supplies the TLS configuration for one host, which the driver
// hands to the client as is; with no TLS, the encryption settings below and the
// client's parameters decide how it encrypts. Config.ReadOnly is ignored: the driver does not open a
// read-only session.
//
// Config.Params are the client's connection string parameters, matched
// case-insensitively, apart from the driver's own encryption settings, the
// Param constants. They override Host, Port, User, Password and
// ApplicationName, and name the database only where Config.Database is empty.
//
// Config.TokenProvider opens the client's security-token connector: the token
// is an Entra ID access token for Azure SQL, requested for the server's
// audience (https://database.windows.net/.default for Azure SQL). User may be
// empty for a token login and Password is unused. With no provider, User and
// Password authenticate as SQL Server logins.
package driver

import (
	"context"
	"crypto/x509"
	"database/sql"
	"errors"
	"fmt"
	"maps"
	"net"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	gomssqldb "github.com/microsoft/go-mssqldb"
	"github.com/microsoft/go-mssqldb/msdsn"

	"github.com/bytebase/omni/driver"
	metadatapb "github.com/bytebase/omni/metadata"
)

var (
	_ driver.Driver       = (*Driver)(nil)
	_ driver.Syncer       = (*Driver)(nil)
	_ driver.Dumper       = (*Driver)(nil)
	_ driver.Querier      = (*Driver)(nil)
	_ driver.Executor     = (*Driver)(nil)
	_ driver.RowEstimator = (*Driver)(nil)
)

// defaultPort is the port a Config with none connects to.
const defaultPort = "1433"

// newSecurityTokenConnector is the client constructor a test replaces to see
// the token provider it receives.
var newSecurityTokenConnector = gomssqldb.NewSecurityTokenConnector

// Driver is an open SQL Server driver: a pool of connections to one database.
type Driver struct {
	db            *sql.DB
	databaseName  string
	engineVersion string

	dialMu       sync.Mutex
	dialProtocol string
	dialClose    func()
}

// ExplainFormats returns the QueryOptions.ExplainFormat values Session.Query
// plans in, in the order a caller offers them. TEXT is SHOWPLAN_ALL's row per
// operator and XML is SHOWPLAN_XML.
func ExplainFormats() []string {
	return []string{"TEXT", "XML"}
}

// The Params keys of the driver's own encryption settings.
const (
	// ParamRequireEncryption, "true", requires an encrypted connection. The
	// client's parameters may then ask for more, encrypt=strict or a verified
	// certificate, but not for less.
	ParamRequireEncryption = "requireEncryption"
	// ParamVerifyServerCertificate, "true", verifies the server's certificate.
	// ParamRequireEncryption only.
	ParamVerifyServerCertificate = "verifyServerCertificate"
	// ParamCA is the PEM of the authority the certificate is verified against,
	// in place of the client's certificate parameter. ParamRequireEncryption
	// only.
	ParamCA = "caCertificate"
)

// options are the driver's own settings, taken out of Params.
type options struct {
	Encrypt                 bool
	VerifyServerCertificate bool
	CA                      string
}

func takeOptions(cfg *driver.Config) (options, error) {
	var opt options
	var err error
	if opt.Encrypt, err = cfg.TakeBoolParam(ParamRequireEncryption); err != nil {
		return opt, err
	}
	if opt.VerifyServerCertificate, err = cfg.TakeBoolParam(ParamVerifyServerCertificate); err != nil {
		return opt, err
	}
	opt.CA, _ = cfg.TakeParam(ParamCA)
	return opt, nil
}

// Engine is SQL Server's driver.Engine.
var Engine = driver.NewEngine(Open, ExplainFormats)

// Open returns a driver for the server and database cfg names. It does not
// reach the server; Ping does.
func Open(_ context.Context, cfg driver.Config) (*Driver, error) {
	opt, err := takeOptions(&cfg)
	if err != nil {
		return nil, err
	}
	d := &Driver{engineVersion: cfg.EngineVersion}
	config, err := d.clientConfig(cfg, opt)
	if err != nil {
		d.closeDialer()
		return nil, err
	}
	d.databaseName = config.Database
	connector, err := newConnector(cfg, config)
	if err != nil {
		d.closeDialer()
		return nil, err
	}
	db := sql.OpenDB(connector)
	db.SetConnMaxLifetime(2 * time.Hour)
	db.SetMaxOpenConns(50)
	db.SetMaxIdleConns(15)
	d.db = db
	return d, nil
}

// clientConfig is the client's configuration for cfg under opt.
func (d *Driver) clientConfig(cfg driver.Config, opt options) (msdsn.Config, error) {
	cfg = withParams(cfg, opt)
	withCA := opt.Encrypt && opt.CA != ""
	if withCA && cfg.Params[msdsn.ServerCertificate] != "" {
		return msdsn.Config{}, errors.New("cannot specify both 'certificate' and 'serverCertificate' parameters")
	}
	config, err := d.mssqlConfig(cfg)
	if err == nil && withCA {
		config.TLSConfig.RootCAs = x509.NewCertPool()
		config.TLSConfig.RootCAs.AppendCertsFromPEM([]byte(opt.CA))
	}
	return config, err
}

// withParams applies the parameters that name what Config also does to cfg, and
// the encryption opt requires to the rest, keyed in lower case: the client
// matches keys case-insensitively and accepts each one once.
func withParams(cfg driver.Config, opt options) driver.Config {
	params := make(map[string]string, len(cfg.Params))
	for _, key := range slices.Sorted(maps.Keys(cfg.Params)) {
		params[strings.ToLower(key)] = cfg.Params[key]
	}
	take := func(key string, field *string) {
		if value, ok := params[key]; ok {
			*field = value
			delete(params, key)
		}
	}
	take(msdsn.Server, &cfg.Host)
	take(msdsn.Port, &cfg.Port)
	take(msdsn.AppName, &cfg.ApplicationName)
	var database string
	take(msdsn.Database, &database)
	if cfg.Database == "" {
		cfg.Database = database
	}
	if cfg.TokenProvider == nil {
		take(msdsn.UserID, &cfg.User)
		take(msdsn.Password, &cfg.Password)
	} else {
		// The token authenticates instead of a login.
		for _, key := range []string{msdsn.UserID, msdsn.Password, "fedauth"} {
			delete(params, key)
		}
	}
	if opt.Encrypt {
		if !strings.EqualFold(params[msdsn.Encrypt], "strict") {
			params[msdsn.Encrypt] = "true"
		}
		trust, err := strconv.ParseBool(params[msdsn.TrustServerCertificate])
		verify := opt.VerifyServerCertificate || (err == nil && !trust)
		params[msdsn.TrustServerCertificate] = strconv.FormatBool(!verify)
		if opt.CA != "" {
			delete(params, msdsn.Certificate)
		}
	}
	cfg.Params = params
	return cfg
}

// newConnector builds the client connector. A token login uses the client's
// security-token connector, which keeps Config.TLS and Config.Dial in effect;
// otherwise the plain connector takes User and Password.
func newConnector(cfg driver.Config, config msdsn.Config) (*gomssqldb.Connector, error) {
	if cfg.TokenProvider != nil {
		return newSecurityTokenConnector(config, cfg.TokenProvider)
	}
	return gomssqldb.NewConnectorConfig(config), nil
}

// mssqlConfig builds the client's configuration from cfg. The credentials and
// the endpoint are set on the parsed configuration rather than written into the
// DSN, so a value holding a query separator or a payload cannot name another
// setting.
func (d *Driver) mssqlConfig(cfg driver.Config) (msdsn.Config, error) {
	if cfg.User == "" && cfg.TokenProvider == nil {
		return msdsn.Config{}, errors.New("user must be set")
	}
	host := strings.TrimSpace(cfg.Host)
	if strings.HasPrefix(host, "[") && strings.HasSuffix(host, "]") {
		host = host[1 : len(host)-1]
	}
	instance := ""
	if before, after, ok := strings.Cut(host, `\`); ok {
		host, instance = before, after
	}
	port := strings.TrimSpace(cfg.Port)
	if cfg.Dial == nil {
		if host == "" {
			return msdsn.Config{}, errors.New("host must be set")
		}
		if port == "" {
			port = defaultPort
		}
	}

	query := url.Values{}
	// Older SQL Server versions offer only TLS 1.0.
	if _, ok := lookupParam(cfg.Params, msdsn.TLSMin); !ok {
		query.Set(msdsn.TLSMin, "1.0")
	}
	if _, ok := lookupParam(cfg.Params, msdsn.TrustServerCertificate); !ok {
		// Without TLS material the client accepts the server's certificate, as
		// Bytebase's driver does.
		query.Set(msdsn.TrustServerCertificate, "true")
	}
	keys := make([]string, 0, len(cfg.Params))
	for key := range cfg.Params {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	for _, key := range keys {
		query.Set(key, cfg.Params[key])
	}

	dsn := "sqlserver://" + net.JoinHostPort("placeholder", defaultPort) + "?" + query.Encode()
	mssqlConfig, err := msdsn.Parse(dsn)
	if err != nil {
		return msdsn.Config{}, err
	}
	mssqlConfig.Host = host
	mssqlConfig.Instance = instance
	if port != "" {
		value, err := strconv.ParseUint(port, 10, 16)
		if err != nil {
			return msdsn.Config{}, fmt.Errorf("invalid port %q", port)
		}
		mssqlConfig.Port = value
	}
	// The client read the rest of the DSN from a placeholder host, so the name
	// it verifies the server's certificate against is the one dialed, unless
	// the caller named the certificate's host itself.
	if mssqlConfig.TLSConfig != nil && host != "" && !mssqlConfig.HostInCertificateProvided {
		mssqlConfig.TLSConfig.ServerName = host
	}
	mssqlConfig.User = cfg.User
	mssqlConfig.Password = cfg.Password
	mssqlConfig.Database = cfg.Database
	if cfg.ApplicationName != "" {
		mssqlConfig.AppName = cfg.ApplicationName
	} else {
		mssqlConfig.AppName = "bytebase"
	}

	if cfg.TLS != nil {
		tlsConfig, err := cfg.TLS(host)
		if err != nil {
			return msdsn.Config{}, err
		}
		if tlsConfig == nil {
			return msdsn.Config{}, errors.New("TLS configuration must not be nil")
		}
		mssqlConfig.TLSConfig = tlsConfig
		if mssqlConfig.Encryption != msdsn.EncryptionStrict {
			mssqlConfig.Encryption = msdsn.EncryptionRequired
		}
	}

	if cfg.Dial != nil {
		d.registerDialer(cfg.Dial)
		mssqlConfig.Protocols = []string{d.dialProtocol}
	}
	return mssqlConfig, nil
}

// lookupParam reads a parameter by a case-insensitive key, as the client does.
func lookupParam(params map[string]string, name string) (string, bool) {
	for key, value := range params {
		if strings.EqualFold(key, name) {
			return value, true
		}
	}
	return "", false
}

// dialersMu guards the client's process-wide dialer registry, which every
// driver's registration and removal shares.
var dialersMu sync.Mutex

// registerDialer makes dial the client's transport. The client reaches a
// dialer through a process-wide registry keyed by protocol name, so each driver
// registers a name of its own and removes it on Close.
func (d *Driver) registerDialer(dial func(ctx context.Context, network, address string) (net.Conn, error)) {
	d.dialMu.Lock()
	defer d.dialMu.Unlock()
	if d.dialProtocol != "" {
		return
	}
	name := fmt.Sprintf("bytebase-dial-%p", d)
	dialersMu.Lock()
	msdsn.ProtocolDialers[name] = fixedDialer{dial: dial}
	dialersMu.Unlock()
	d.dialProtocol = name
	d.dialClose = func() {
		dialersMu.Lock()
		defer dialersMu.Unlock()
		delete(msdsn.ProtocolDialers, name)
	}
}

func (d *Driver) closeDialer() {
	d.dialMu.Lock()
	defer d.dialMu.Unlock()
	if d.dialClose != nil {
		d.dialClose()
		d.dialClose = nil
		d.dialProtocol = ""
	}
}

// fixedDialer is a client protocol dialer over a caller's dial function.
type fixedDialer struct {
	dial func(ctx context.Context, network, address string) (net.Conn, error)
}

// ParseBrowserData leaves the configuration as it is: a caller's dialer names
// its endpoint itself, so there is no instance for the SQL Browser to resolve.
func (fixedDialer) ParseBrowserData(msdsn.BrowserData, *msdsn.Config) error { return nil }

// DialConnection opens the connection with the caller's dial function.
func (f fixedDialer) DialConnection(ctx context.Context, config *msdsn.Config) (net.Conn, error) {
	return f.dial(ctx, "tcp", net.JoinHostPort(config.Host, strconv.FormatUint(config.Port, 10)))
}

// CallBrowser reports that the SQL Browser adds nothing to a caller's dialer.
func (fixedDialer) CallBrowser(*msdsn.Config) bool { return false }

// Ping reaches the server.
func (d *Driver) Ping(ctx context.Context) error {
	return d.db.PingContext(ctx)
}

// Close closes the driver's connections and drops the transport it registered.
func (d *Driver) Close() error {
	d.closeDialer()
	if d.db == nil {
		return nil
	}
	return d.db.Close()
}

// Instance reads the server version and its user databases.
func (d *Driver) SyncInstance(ctx context.Context) (*driver.Instance, error) {
	var version, fullVersion string
	var caseInsensitiveNames int32
	if err := d.db.QueryRowContext(ctx, "SELECT SERVERPROPERTY('productversion'), @@VERSION, CONVERT(int, COLLATIONPROPERTY(CONVERT(nvarchar(128), SERVERPROPERTY('Collation')), 'ComparisonStyle')) & 1").Scan(&version, &fullVersion, &caseInsensitiveNames); err != nil {
		return nil, err
	}
	for _, token := range strings.Fields(fullVersion) {
		if len(token) == 4 && strings.HasPrefix(token, "20") {
			version = fmt.Sprintf("%s (%s)", version, token)
			break
		}
	}

	const query = "SELECT name, collation_name FROM sys.databases WHERE name NOT IN ('master', 'model', 'msdb', 'tempdb', 'rdscore') ORDER BY name"
	rows, err := d.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query %q: %w", query, err)
	}
	defer rows.Close()

	var databases []*metadatapb.DatabaseSchemaMetadata
	for rows.Next() {
		database := &metadatapb.DatabaseSchemaMetadata{}
		var collation sql.NullString
		if err := rows.Scan(&database.Name, &collation); err != nil {
			return nil, err
		}
		if collation.Valid {
			database.Collation = collation.String
		}
		databases = append(databases, database)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return &driver.Instance{Version: version, Databases: databases, CaseSensitiveDatabaseNames: caseInsensitiveNames == 0}, nil
}
