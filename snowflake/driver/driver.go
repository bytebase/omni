// Package driver is Snowflake's implementation of the driver contract in
// github.com/bytebase/omni/driver: it reaches an account through
// github.com/snowflakedb/gosnowflake, syncs an account's databases and a
// database's schemas into omni/metadata, and runs interactive queries and
// change scripts.
//
// # Recorded from an account
//
// The sync, query, execute and dump paths replay tapes recorded on 2026-12-29
// from a scratch Standard Edition account running Snowflake 10.44.109. Snowflake
// has no image omni can start, so a replay reaches no account and a recording
// (OMNI_RECORD=1) reads SNOWFLAKE_DSN. The instance sync has no tape, because its
// answer names the account's users. VERIFY.md records what the account showed and
// how to record again.
//
// # What it implements
//
// It implements Driver and Executor. There is no row
// estimate: Snowflake's EXPLAIN states the operations of a plan and no
// cardinality for any of them, so CountAffectedRows has nothing to read and
// Bytebase's driver never answered one either.
//
// SyncDatabase reads the parts of each object from INFORMATION_SCHEMA, SHOW and
// DESCRIBE. GET_DDL states only what those leave out: routines, tasks, external,
// dynamic, Iceberg and interactive tables, semantic views, agents, streamlits,
// notebooks, dbt projects, Cortex search services and most policies. Dump writes
// the metadata it is given through snowflake/deparse, without a connection: each
// statement without the database's name, ordered so that the script restores into
// an empty database of any name. An object the caller takes out of the metadata is
// left out of the dump.
//
// # A large database
//
// The number of requests follows the number of kinds and schemas, not of tables: a
// list asks for the whole database, and for each schema where the database has more
// than Snowflake answers at once. What Snowflake states of one object at a time (a
// tag, a policy, the exact type of some columns, the keys of a table past the 10,000
// a schema lists) is asked of 10,000 objects at most, eight requests at a time. The
// sync logs a warning for the objects it leaves out.
//
// A sync asks for tags only in an account that has a tag of its own, so a tag
// Snowflake defines (SNOWFLAKE.CORE) is missed in an account with no other. In a
// database of more than 10,000 tables and views it reads the tags of the others from
// ACCOUNT_USAGE, where the role may read it. That can be two hours behind, and it has
// been seen to list no tag of a column, so those of the others may be missing.
//
// # What a restore loses
//
// A dump holds no kind the sync does not read: a secret, a network rule, an image
// or a git repository, a dataset, a backup set, or a kind Snowflake adds later. A
// function, a stage, a file format, a type or a tag past the 10,000 of its schema is
// missing, for SHOW has no next page of those. It holds no grant, no owner, no row,
// no file of a stage, and no option of the database itself but its tags. A streamlit
// restores only once its files are in the stage.
//
// Snowflake states no credential and no encryption key of a stage. The sync does
// not read a table's search optimization, whether its reclustering is suspended,
// its own DEFAULT_DDL_COLLATION (the columns that took it state it) and
// MAX_DATA_EXTENSION_TIME_IN_DAYS, a contact set on an object, a table created
// with STAGE_FILE_FORMAT, and a tag on a policy or an agent.
//
// Snowflake states a secure view only to the role that owns it. An object whose
// definition the role may not read is a comment in the dump that says so, and so
// is a stream whose source was dropped. A parameter of a schema, a tag or a policy
// set on an object is missing where the role may not read it.
//
// A task and an alert are restored suspended, as Snowflake creates them. A stream
// starts at the restore. A tag or a policy the role may not apply reads
// #UNKNOWN_TAG or #UNKNOWN_POLICY in a statement GET_DDL states.
//
// # The connection
//
// Config.Host is the account, as Snowflake writes it in a login URL: xy12345,
// or nb47110.ap-southeast-1, whose suffix is the region. A proxy or tunnel
// endpoint is named after it, account@host, which is Bytebase's spelling for
// the same thing and is what Config.Dial is for. Config.Port is the HTTPS port,
// 443 when empty. Config.Database is the database the driver connects to and
// SyncDatabase reads; empty leaves the session without one, and SyncDatabase
// then finds no such database and reports driver.ErrNotFound.
//
// The credential arrives as values, as a cloud SDK engine's does.
// Config.User and Config.Password are a login. A key-pair login is
// Options.PrivateKey, a PKCS#8 private key in PEM, with
// Options.PrivateKeyPassphrase for an encrypted one; a private key makes
// Config.Password ignored, as it did in Bytebase's driver, where the key-pair
// login carried no password. Config.User is required either way: Snowflake
// names the login in both.
//
// Options.Region, Options.Warehouse and Options.Role are the account's region
// and the session's warehouse and role. Config.Params are passed to gosnowflake
// as its own connection parameters, such as timestamp_output_format. The driver
// sets CLIENT_PREFETCH_THREADS and CLIENT_RESULT_CHUNK_SIZE when Params does
// not, which bounds the memory a large result takes.
//
// Config.TLS supplies the TLS settings for the endpoint and makes the driver
// build the HTTP transport the client uses; it is called once, with the
// endpoint's host (Config.Host when it named one, otherwise
// <account>.snowflakecomputing.com with the region in it). Config.Dial opens
// the TCP connection in place of a dialer, so an SSH tunnel or a proxy reaches
// the account. Both install a transport of the caller's, and gosnowflake
// checks no certificate revocation through a transport it did not build: the
// driver asks for OCSP fail-open checking only when it builds the transport
// itself. Config.ApplicationName is the session's client application name.
// Config.ReadOnly does nothing: Snowflake has no read-only session to open, and
// Bytebase's driver ignored the flag too. Config.EngineVersion does nothing:
// SyncInstance asks CURRENT_VERSION() and reads nothing version-dependent
// afterwards.
//
// # Queries and change scripts
//
// A Session is one client connection, held until Close, so a schema, a
// warehouse or a temporary table a statement sets holds for the session's next
// statement. QueryOptions.Schema runs USE SCHEMA before each statement of the
// call rather than once per session, and an empty Schema runs USE SCHEMA PUBLIC
// before each statement, ignoring the error, which is what Bytebase's editor did
// so that a session's earlier USE DATABASE does not decide where the next call
// creates its objects.
//
// QueryOptions.Explain runs EXPLAIN around each statement, or EXPLAIN USING JSON
// when ExplainFormat is JSON. A statement that is itself an EXPLAIN is reported
// as a plan, in the format snowflake/analysis reads from it. Snowflake's EXPLAIN
// compiles without running, so Plan.Executed is false.
// QueryOptions.Limit rewrites a query through snowflake/analysis.RewriteResultLimit
// and wraps the statement in SELECT * FROM (...) LIMIT n when the analysis
// cannot (a parse failure, OFFSET without LIMIT), which is what Bytebase did.
// QueryOptions.MaskingEnabled does nothing: a statement that returns rows here
// is one the analysis traced.
// QueryOptions.MaxResultBytes counts a result's size as its rows are read and
// sets Result.Truncated.
//
// A statement omni's parser cannot read runs as a query, as Bytebase ran it: the
// classification is a hint about how to send a statement, and the server decides
// whether the statement is valid. Every statement is sent whole, the ones a
// scripting block holds included: the splitter keeps BEGIN ... END as one
// statement and the client's one-statement limit is lifted for it, as Bytebase
// lifted it.
//
// Execute ships the script's statements as snowflake/analysis's Engine.Split
// finds them, one statement per request, in one transaction unless
// ExecuteOptions.Transaction is AutoCommit, in which case each statement commits
// itself and the first failure leaves the rest of the script unrun. A statement
// that fails ends the script. Bytebase sent the whole script as one
// multi-statement request, which reports one answer for all of it.
// ExecuteOptions.CreateDatabase changes nothing: Snowflake's CREATE DATABASE is
// an ordinary statement of the script, and Bytebase's create-database step ran it
// under the same default transaction mode this driver defaults to.
// ExecuteOptions.Isolation does nothing: Snowflake has no SET TRANSACTION and
// Bytebase's driver never asked for one. ExecuteOptions.MaxRetries does nothing:
// the driver never retried a failed script. Execute sets no schema, as Bytebase's
// did not: a login that names a database has no current schema, so a script that
// creates an unqualified name fails unless it runs USE SCHEMA or its user has a
// default namespace.
//
// A statement's error is the client's own, gosnowflake's
// *gosnowflake.SnowflakeError, which carries the server's error number and SQL
// state; a sync query's error is wrapped with the statement it sent.
package driver

import (
	"context"
	"crypto/rsa"
	"crypto/x509"
	"database/sql"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/snowflakedb/gosnowflake/v2"
	"github.com/youmark/pkcs8"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/driver"
)

var (
	_ driver.Driver         = (*Driver)(nil)
	_ driver.Executor       = (*Driver)(nil)
	_ driver.SessionChecker = (*session)(nil)
)

// Options are Snowflake's own settings, passed as driver.Config.Options.
type Options struct {
	// PrivateKey is a PKCS#8 private key in PEM, which makes the login a
	// key-pair one.
	PrivateKey string
	// PrivateKeyPassphrase is the passphrase of an encrypted PrivateKey.
	PrivateKeyPassphrase string
	// Region is the account's region, for an account name that does not carry
	// one.
	Region string
	// Warehouse is the warehouse a statement runs in.
	Warehouse string
	// Role is the role the session runs as.
	Role string
}

// Driver is an open Snowflake driver: a pool of client connections to one
// account and database.
type Driver struct {
	db           *sql.DB
	databaseName string
}

// ExplainFormats returns the QueryOptions.ExplainFormat values Session.Query
// plans in, in the order a caller offers them.
func ExplainFormats() []analysis.ExplainFormat {
	return []analysis.ExplainFormat{analysis.ExplainFormatText, analysis.ExplainFormatJSON}
}

// Engine is Snowflake's driver.Engine.
var Engine = driver.NewEngine[Options](Open, ExplainFormats)

// Open returns a driver for the account and database cfg names. Open does not
// reach the account; Ping does.
func Open(_ context.Context, cfg driver.Config) (*Driver, error) {
	config, err := snowConfig(cfg)
	if err != nil {
		return nil, err
	}
	db := sql.OpenDB(gosnowflake.NewConnector(gosnowflake.SnowflakeDriver{}, *config))
	// A connection is a login, so the sync keeps those it works with.
	db.SetMaxIdleConns(maxParallel)
	return &Driver{db: db, databaseName: cfg.Database}, nil
}

// snowConfig is the gosnowflake configuration Open connects with.
//
// Config.Host names the account, or account@host when a proxy endpoint answers
// in front of it. Config.Database is written as a quoted identifier so a
// database whose name holds a lower-case letter is the one the caller named.
// A private key in Options makes the login a key-pair one and the password
// unused. Params go to the client untouched, beside the ones sessionParams adds.
func snowConfig(cfg driver.Config) (*gosnowflake.Config, error) {
	opts, err := driver.OptionsOf[Options](cfg)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(cfg.User) == "" {
		return nil, errors.New("user must be set")
	}
	account, proxyHost, err := splitAccountHost(cfg.Host)
	if err != nil {
		return nil, err
	}

	config := &gosnowflake.Config{
		Account: account,
		User:    cfg.User,
		// gosnowflake v2.3.0 turned OCSP off unless a caller opts in; before it,
		// every connection checked and failed open. Ask for what Bytebase's
		// driver asked for, so a certificate revocation check is not dropped
		// without a caller's transport replacing it (see below).
		OCSPFailOpen: gosnowflake.OCSPFailOpenTrue,
		Application:  cfg.ApplicationName,
		Region:       opts.Region,
		Warehouse:    opts.Warehouse,
		Role:         opts.Role,
	}
	// A proxy endpoint is the host to dial; without one the client derives the
	// account's host from the account name and the region.
	if proxyHost != "" {
		config.Host = proxyHost
	}
	if cfg.Database != "" {
		// Snowflake stores an unquoted identifier upper-cased, so a database
		// named in lower case must be quoted to be found.
		config.Database = quoteIdent(cfg.Database)
	}
	if cfg.Port != "" {
		port, err := strconv.Atoi(cfg.Port)
		if err != nil {
			return nil, fmt.Errorf("port %q is not a number", cfg.Port)
		}
		config.Port = port
	}
	if opts.PrivateKey != "" {
		key, err := decodeRSAPrivateKey(opts.PrivateKey, opts.PrivateKeyPassphrase)
		if err != nil {
			return nil, err
		}
		config.PrivateKey = key
		config.Authenticator = gosnowflake.AuthTypeJwt
	} else {
		config.Password = cfg.Password
	}
	config.Params = sessionParams(cfg.Params)

	if cfg.Dial != nil || cfg.TLS != nil {
		// The client takes a transport, not a dialer: the caller's connection
		// and TLS settings reach the endpoint through one built from the
		// default, so its timeouts and proxy settings stay.
		transport := http.DefaultTransport.(*http.Transport).Clone()
		if cfg.Dial != nil {
			transport.DialContext = cfg.Dial
		}
		if cfg.TLS != nil {
			host := proxyHost
			if host == "" {
				host = endpointHost(account, config.Region)
			}
			tlsConfig, err := cfg.TLS(host)
			if err != nil {
				return nil, err
			}
			transport.TLSClientConfig = tlsConfig
		}
		// The client checks no certificate revocation through a transport it
		// did not build, so OCSPFailOpen above stops applying here.
		config.Transporter = transport
	}
	return config, nil
}

// resultParams bound the memory a result takes while it is read. The client
// decodes result chunks ahead of the reader and holds them, ten by default, and
// Snowflake makes a result's later chunks larger, up to 160 MB each: reading 6
// million short rows held 1 GiB. One chunk ahead, at the smallest size the
// server allows, holds about 100 MiB however many rows follow, and reads as
// fast.
//
// https://docs.snowflake.com/en/sql-reference/parameters#client-result-chunk-size
var resultParams = map[string]string{
	"CLIENT_PREFETCH_THREADS":  "1",
	"CLIENT_RESULT_CHUNK_SIZE": "48",
}

// sessionParams are the session parameters a login sets: the caller's, and
// resultParams where the caller names none. A parameter's name has no case.
func sessionParams(callers map[string]string) map[string]*string {
	params := make(map[string]*string, len(callers)+len(resultParams))
	named := make(map[string]bool, len(callers))
	for key, value := range callers {
		params[key] = &value
		named[strings.ToUpper(key)] = true
	}
	for key, value := range resultParams {
		if !named[key] {
			params[key] = &value
		}
	}
	return params
}

// splitAccountHost splits Config.Host into the account and, when the account
// names a proxy endpoint after it, that host. Bytebase read the same two parts
// from one field.
func splitAccountHost(host string) (string, string, error) {
	host = strings.TrimSpace(host)
	if host == "" {
		return "", "", errors.New("host must be set, as the account name or account@host")
	}
	parts := strings.Split(host, "@")
	switch len(parts) {
	case 1:
		return parts[0], "", nil
	case 2:
		if strings.TrimSpace(parts[0]) == "" || strings.TrimSpace(parts[1]) == "" {
			return "", "", fmt.Errorf("host %q must name both an account and a host around @", host)
		}
		return parts[0], parts[1], nil
	default:
		return "", "", fmt.Errorf("expected one @ in the host at most, got %q", host)
	}
}

// endpointHost is the host a Snowflake client dials for an account: the account
// itself when it carries its region as a suffix (nb47110.ap-southeast-1), the
// account and the region when the region is named apart, and the account alone
// otherwise.
func endpointHost(account, region string) string {
	if region == "" {
		if dot := strings.Index(account, "."); dot > 0 {
			// The account carries its own region.
			return account + snowflakeDomain(account[dot+1:])
		}
		return account + snowflakeDomain("")
	}
	return account + "." + region + snowflakeDomain(region)
}

// snowflakeDomain is the domain an account of region answers under: a China
// region's accounts are named in .cn.
func snowflakeDomain(region string) string {
	if strings.HasPrefix(strings.ToLower(region), "cn-") {
		return ".snowflakecomputing.cn"
	}
	return ".snowflakecomputing.com"
}

// quoteIdent quotes name as a Snowflake identifier, so that a name holding a
// lower-case letter or a double quote is the one the caller meant.
func quoteIdent(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

// sqlLiteral quotes value as a Snowflake string literal. A backslash is an
// escape inside one, so it is doubled as well: a name holding `\n` would
// otherwise reach the call as a newline.
func sqlLiteral(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	return "'" + strings.ReplaceAll(value, "'", "''") + "'"
}

// decodeRSAPrivateKey reads a PKCS#8 private key in PEM, decrypting it with
// passphrase when it is one of the encrypted form.
func decodeRSAPrivateKey(key, passphrase string) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode([]byte(key))
	if block == nil {
		return nil, errors.New("failed to get private key PEM block from key")
	}
	switch block.Type {
	case "PRIVATE KEY":
		privateKey, err := x509.ParsePKCS8PrivateKey(block.Bytes)
		if err != nil {
			return nil, fmt.Errorf("failed to parse pkcs8 private key: %w", err)
		}
		rsaKey, ok := privateKey.(*rsa.PrivateKey)
		if !ok {
			return nil, fmt.Errorf("expected RSA private key, got %T", privateKey)
		}
		return rsaKey, nil
	case "ENCRYPTED PRIVATE KEY":
		// crypto/x509 cannot decrypt PKCS#8 keys and gosnowflake does not
		// either, so youmark/pkcs8 covers the PBES2 scheme. It reads an empty
		// password as "the key is unencrypted" and would misparse the
		// ciphertext, so reject a missing passphrase before calling it.
		if passphrase == "" {
			return nil, errors.New("private key is encrypted, but no passphrase was provided")
		}
		key, err := pkcs8.ParsePKCS8PrivateKeyRSA(block.Bytes, []byte(passphrase))
		if err != nil {
			return nil, fmt.Errorf("failed to parse pkcs8 private key to rsa private key with passphrase: %w", err)
		}
		return key, nil
	default:
		return nil, fmt.Errorf("unsupported pem block type: %s", block.Type)
	}
}

// Ping reaches the account.
func (d *Driver) Ping(ctx context.Context) error {
	return d.db.PingContext(ctx)
}

// Close closes the driver's connections.
func (d *Driver) Close() error {
	return d.db.Close()
}

// getVersion reads the server version, which CURRENT_VERSION() states as a
// release such as 9.12.1.
func (d *Driver) getVersion(ctx context.Context) (string, error) {
	const query = "SELECT CURRENT_VERSION()"
	var version string
	if err := d.db.QueryRowContext(ctx, query).Scan(&version); err != nil {
		return "", fmt.Errorf("failed to execute query %q: %w", query, err)
	}
	return version, nil
}

// getDatabaseNames reads the databases the login can see, without the inbound
// shared ones: a share is immutable and its DDL is not the account's to read,
// so Bytebase left such a database out of the list rather than syncing half of
// it.
func (d *Driver) getDatabaseNames(ctx context.Context) ([]string, error) {
	inbound, err := d.getInboundShareDatabases(ctx)
	if err != nil {
		return nil, err
	}

	// Ordered by name: a database list a sync reports is the caller's, and the
	// order the account happens to answer in is not.
	const query = `
		SELECT
			DATABASE_NAME
		FROM SNOWFLAKE.INFORMATION_SCHEMA.DATABASES
		ORDER BY DATABASE_NAME`
	rows, err := d.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query %q: %w", query, err)
	}
	defer rows.Close()

	var databases []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		if !inbound[name] {
			databases = append(databases, name)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to execute query %q: %w", query, err)
	}
	return databases, nil
}

// columnIndex finds the index of a column the server named, or -1 when its
// answer states none: a SHOW statement's columns are read by name, since their
// position is the server's to choose.
func columnIndex(columns []string, name string) int {
	for i, column := range columns {
		if strings.EqualFold(column, name) {
			return i
		}
	}
	return -1
}

// getInboundShareDatabases reads the databases an inbound share created.
func (d *Driver) getInboundShareDatabases(ctx context.Context) (map[string]bool, error) {
	const query = "SHOW SHARES"
	rows, err := d.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query %q: %w", query, err)
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	// https://docs.snowflake.com/en/sql-reference/sql/show-shares#output
	kindIndex := columnIndex(columns, "kind")
	databaseIndex := columnIndex(columns, "database_name")
	if kindIndex < 0 || databaseIndex < 0 {
		// A server whose answer states neither column reports no share, and the
		// database list is left whole rather than misread.
		return nil, nil
	}
	values := make([]sql.NullString, len(columns))
	refs := make([]any, len(columns))
	for i := range values {
		refs[i] = &values[i]
	}
	inbound := make(map[string]bool)
	for rows.Next() {
		if err := rows.Scan(refs...); err != nil {
			return nil, err
		}
		if values[kindIndex].String == "INBOUND" {
			inbound[values[databaseIndex].String] = true
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to execute query %q: %w", query, err)
	}
	return inbound, nil
}
