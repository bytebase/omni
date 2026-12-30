// Package driver is Databricks' implementation of the driver contract in
// github.com/bytebase/omni/driver: it reaches a Databricks workspace through
// the Databricks SDK, syncs Unity Catalog's catalogs, schemas and tables into
// omni/metadata, runs statements through a SQL warehouse, and dumps a synced
// catalog as the DDL that creates it.
//
// Everything that reaches a workspace is behind one environment gate:
// DATABRICKS_DSN names the workspace, the personal access token, the SQL
// warehouse and the catalog a live test uses. Unset, a live test skips naming
// the gate; set and naming no catalog, it fails, so a recording cannot write no
// tape and read as a pass.
//
// Statement splitting, EXPLAIN rewriting and inspection, row-returning
// statement classification, and the names a view's query reads live in
// databricks/analysis, backed by databricks/parser.
//
// # What it implements
//
// The package was verified against a scratch workspace on 2026-11-17: the
// live tests passed, the recordings and a sync golden are under testdata, and
// the parity harness in VERIFY.md agreed with Bytebase's driver on the sync,
// the instance, queries and Execute.
//
// It implements Driver and Executor. SyncDatabase reads a catalog's schemas and
// tables through Unity Catalog, and stores the statement that creates each
// object: create_options holds a table's and definition a view's or materialized
// view's. It writes that statement from the listing, a page of a schema for each
// request, because SHOW CREATE TABLE takes a statement for each object; VERIFY.md
// lists what it still asks for one at a time. A streaming table is a materialized
// view, and a metric view a view. The server states a view's query as it was
// written, so the sync completes the names in it. A view's dependency_columns are
// the tables and views of its catalog it reads, with no column. What Databricks owns, the system catalog and each information_schema,
// is synced without statements. SyncInstance reads the SQL version and the
// catalog names.
//
// Dump renders the metadata it is given through databricks/deparse and asks the
// server nothing, so it writes the one synced catalog, where Bytebase's wrote
// every catalog of the workspace.
//
// # The connection
//
// Open does not reach the workspace. The SDK's configuration resolution would
// otherwise fetch /.well-known/databricks-config on a best-effort basis, so Open
// installs a resolver that reads no host metadata; Ping is the first request.
//
// Config.Host is the workspace URL, such as
// https://dbc-00000000-0000.cloud.databricks.com. Config.Password is the
// personal access token; a token is a resolved credential, as the contract
// says, and this driver supports token authentication only, which is what
// Bytebase's driver supported. Config.Database is the catalog unqualified names
// resolve in and SyncDatabase reads; empty leaves the workspace's default
// catalog. Options.WarehouseID is the SQL warehouse every statement runs on.
// Config.Params do nothing. Config.User does nothing: a personal access token
// has no login name beside it. OAuth credentials are the caller's to exchange;
// what arrives here is the token.
//
// Config.TLS supplies the TLS settings for the workspace's host and makes TLS
// required, so a caller can pin a certificate. Config.Dial opens the
// connections the SDK's HTTP client makes, so an SSH tunnel or a cloud
// connector reaches the workspace unchanged. Both are installed on the SDK's
// HTTP transport; nil leaves the SDK's own transport and its system-root
// verification. A result over 25 MiB is downloaded from the workspace's cloud
// storage, so Dial is also asked to reach that storage's host, and TLS for its
// settings. Config.ApplicationName does nothing: the service carries no
// application name. Config.ReadOnly does nothing: a SQL warehouse has no
// read-only session setting, and Bytebase ignored the flag. Config.EngineVersion
// does nothing: SyncInstance asks SELECT VERSION(), and nothing version-
// dependent follows it.
//
// # Queries and change scripts
//
// A Session is the driver: the SQL Statement Execution API runs each statement in
// a session of its own, so a statement's Catalog and Schema are sent with the
// statement and what it sets does not hold for the next. QueryOptions.Schema names the schema
// sent with each statement of the call. QueryOptions.Limit is the request's
// RowLimit, as Bytebase sent it, rather than a rewrite of the statement.
// QueryOptions.MaxResultBytes stops reading once the rows kept pass the cap and
// sets Result.Truncated. QueryOptions.Explain prefixes EXPLAIN FORMATTED, or
// leaves a statement that already asks for a plan as the caller wrote it;
// Result.Plan is TEXT, and Executed is true only for EXPLAIN ANALYZE.
// QueryOptions.MaskingEnabled does nothing: a Databricks result is the columns
// its statement traces.
//
// A row's cells are the strings the JSON_ARRAY format states, decoded by the
// column's type: BOOLEAN a bool, BINARY bytes, SHORT and INT an int32, LONG an
// int64, FLOAT a float32 widened to float64, DOUBLE a float64, and every other
// type its text, which is how Bytebase read a DECIMAL, DATE, TIMESTAMP, ARRAY,
// MAP and STRUCT. A JSON null is NULL, and an empty STRING or BINARY is not. A result the service splits into chunks is read to the end,
// or until MaxResultBytes stops it, one chunk in memory at a time.
//
// A result is asked for INLINE, and the service fails a statement whose result
// is over 25 MiB that way. A Session then runs the statement a second time with
// the EXTERNAL_LINKS disposition, if databricks/analysis judges it read-only,
// and downloads each chunk from the presigned URL the service states. The
// judgment does not look into functions: a SELECT that calls one with an effect
// outside the query, such as http_request, has it twice. The machine running
// this driver must reach the workspace's storage; a workspace can restrict that
// by network, and Databricks can turn the disposition off. Execute and a sync,
// which discard or never have such a result, only ask INLINE.
//
// Result.AffectedRows stays nil because the API states a write's count as a
// num_affected_rows result column rather than as a field; Execute sums those
// columns.
//
// Execute splits the script and sends its statements in order; a failing
// statement ends the script and leaves the statements before it committed.
// A script in which one statement sets something for the next, such as its schema,
// a variable or a transaction, runs in one session of the service.
// ExecuteOptions.Transaction, .Isolation, .CreateDatabase and .MaxRetries
// change nothing, which is also what Bytebase's driver did. ExecuteOptions.Log
// receives each command and its response, with the rows its num_affected_rows
// states, or 0 when it states none.
//
// CountAffectedRows asks EXPLAIN COST about a query of the rows a statement
// writes, changes or removes, and runs nothing. The estimate comes from the
// statistics Databricks keeps of a table, which follow a write by some seconds;
// a table without a number of rows, such as one shared with the workspace, is an
// error.
//
// A failure the workspace's REST API reports is a *apierr.APIError, which this
// package wraps without replacing, and driver.ErrNotFound is joined when the
// API answers 404. A statement the engine refuses is the text the SDK's helper
// gives it, "FAILED: <ERROR_CODE> <message>", as Bytebase received it.
package driver

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"

	"github.com/databricks/databricks-sdk-go"
	"github.com/databricks/databricks-sdk-go/apierr"
	"github.com/databricks/databricks-sdk-go/client"
	sdkconfig "github.com/databricks/databricks-sdk-go/config"
	"github.com/databricks/databricks-sdk-go/service/workspace"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/driver"
)

var (
	_ driver.Driver       = (*Driver)(nil)
	_ driver.Executor     = (*Driver)(nil)
	_ driver.RowEstimator = (*Driver)(nil)
)

// Options are Databricks's own settings, passed as driver.Config.Options.
type Options struct {
	// WarehouseID is the SQL warehouse every statement runs on.
	WarehouseID string
}

// Driver is an open Databricks driver: one workspace client, the SQL warehouse
// statements run on, and the catalog its syncs and unqualified names use.
type Driver struct {
	client      *databricks.WorkspaceClient
	warehouseID string
	catalog     string
	// storage reads the results the service leaves in cloud storage.
	storage *storage
	// parallel is how many objects a sync asks the server about at a
	// time; zero is one, which a recording's order of requests needs.
	parallel int

	// apiClient sends the requests the SDK's own types cannot hold; see api.
	apiOnce   sync.Once
	apiClient *client.DatabricksClient
	apiErr    error
}

// ExplainFormats returns the QueryOptions.ExplainFormat values Session.Query
// plans in, in the order a caller offers them.
func ExplainFormats() []analysis.ExplainFormat {
	return []analysis.ExplainFormat{analysis.ExplainFormatText}
}

// Engine is Databricks's driver.Engine.
var Engine = driver.NewEngine[Options](Open, ExplainFormats)

// Open returns a driver for the workspace and catalog cfg names. It builds the
// SDK client but does not reach the workspace; Ping does.
func Open(_ context.Context, cfg driver.Config) (*Driver, error) {
	workspaceConfig, warehouseID, err := workspaceConfig(cfg)
	if err != nil {
		return nil, err
	}
	client, err := databricks.NewWorkspaceClient(workspaceConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create workspace client: %w", err)
	}
	return &Driver{
		client:      client,
		warehouseID: warehouseID,
		catalog:     cfg.Database,
		storage:     newStorage(cfg),
		parallel:    8,
	}, nil
}

// workspaceConfig maps the contract's settings onto the SDK's and returns the
// warehouse ID, which the SDK config carries only as a convenience.
func workspaceConfig(cfg driver.Config) (*databricks.Config, string, error) {
	host := strings.TrimRight(strings.TrimSpace(cfg.Host), "/")
	if host == "" {
		return nil, "", errors.New("host must be set: Config.Host names the Databricks workspace URL")
	}
	if cfg.TLS != nil && strings.HasPrefix(strings.ToLower(host), "http://") {
		return nil, "", errors.New("TLS is required, so Config.Host must not use http://")
	}
	token := strings.TrimSpace(cfg.Password)
	if token == "" {
		return nil, "", errors.New("token must be set: Config.Password carries the personal access token")
	}
	opts, err := driver.OptionsOf[Options](cfg)
	if err != nil {
		return nil, "", err
	}
	warehouseID := strings.TrimSpace(opts.WarehouseID)
	if warehouseID == "" {
		return nil, "", errors.New("warehouse ID must be set: Options.WarehouseID")
	}

	workspaceConfig := &databricks.Config{
		Host:        host,
		Token:       token,
		WarehouseID: warehouseID,
		// The SDK's best-effort host metadata fetch is a request during
		// EnsureResolved; Open promises not to reach the workspace.
		HostMetadataResolver: func(context.Context, string) (*sdkconfig.HostMetadata, error) {
			return nil, nil
		},
	}
	if cfg.Dial != nil || cfg.TLS != nil {
		transport, err := httpTransport(cfg, host)
		if err != nil {
			return nil, "", err
		}
		workspaceConfig.HTTPTransport = transport
	}
	return workspaceConfig, warehouseID, nil
}

// httpTransport builds the HTTP transport to one host, the workspace's or a
// cloud storage's, from the caller's dialer and TLS settings. A caller's TLS is
// bound to the host it was asked for; a redirect to another host is not
// expected of either.
func httpTransport(cfg driver.Config, host string) (*http.Transport, error) {
	transport, ok := http.DefaultTransport.(*http.Transport)
	if ok {
		transport = transport.Clone()
	} else {
		transport = &http.Transport{}
	}
	if cfg.Dial != nil {
		transport.DialContext = cfg.Dial
	}
	if cfg.TLS != nil {
		hostname, err := hostnameOf(host)
		if err != nil {
			return nil, err
		}
		tlsConfig, err := cfg.TLS(hostname)
		if err != nil {
			return nil, err
		}
		if tlsConfig == nil {
			return nil, errors.New("TLS configuration must not be nil")
		}
		transport.TLSClientConfig = tlsConfig
	}
	return transport, nil
}

// hostnameOf returns the host a workspace URL names, accepting a URL without a
// scheme as the https URL the SDK would build.
func hostnameOf(host string) (string, error) {
	if !strings.Contains(host, "://") {
		host = "https://" + host
	}
	parsed, err := url.Parse(host)
	if err != nil {
		return "", fmt.Errorf("invalid host %q: %w", host, err)
	}
	if parsed.Hostname() == "" {
		return "", fmt.Errorf("invalid host %q: no hostname", host)
	}
	return parsed.Hostname(), nil
}

// Ping asks the workspace for its root folder, which is what Bytebase's driver
// used as a connectivity check: Databricks has no SQL-level ping.
func (d *Driver) Ping(ctx context.Context) error {
	if _, err := d.client.Workspace.ListAll(ctx, workspace.ListWorkspaceRequest{Path: "/"}); err != nil {
		return wrapError("failed to ping instance", err)
	}
	return nil
}

// Close drops the idle connections to cloud storage. The SDK client keeps no
// connection of its own.
func (d *Driver) Close() error {
	if d.storage != nil {
		d.storage.close()
	}
	return nil
}

// wrapError adds the operation to err, and joins driver.ErrNotFound when the
// workspace's API answered that the resource is missing.
func wrapError(operation string, err error) error {
	if err == nil {
		return nil
	}
	if apierr.IsMissing(err) {
		return fmt.Errorf("%w: %s: %w", driver.ErrNotFound, operation, err)
	}
	return fmt.Errorf("%s: %w", operation, err)
}
