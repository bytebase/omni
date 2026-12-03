// Package driver is the contract between Bytebase and the engine driver
// packages (pg/driver, ...). It holds the types that cross that boundary and
// nothing else: no engine imports, no client library, no connection code.
//
// The cut sits between the path to a server and the conversation with it.
// Bytebase resolves who may reach which server over which path: secrets from
// secret managers, cloud IAM tokens, SSH tunnels, TLS material. It passes the
// result as plain values and funcs in a Config. The engine package owns
// everything after the dial: session setup, metadata sync, statement
// execution, result decoding. Connection lifecycle stays with the caller,
// which opens a driver, keeps or pools it, and closes it.
//
// An engine package exposes
//
//	func Open(ctx context.Context, cfg driver.Config) (*Driver, error)
//
// whose *Driver implements Driver and each capability interface the engine
// supports (Syncer, Dumper, Querier, Executor). Open does not reach the
// server; Ping does. A Driver is safe for concurrent use. The package also
// exposes
//
//	func ExplainFormats() []string
//
// the QueryOptions.ExplainFormat names its Explain plans in, the default
// first; none means a caller must not set Explain, and
//
//	var Engine = driver.NewEngine(Open, ExplainFormats)
//
// the two as one value, so a caller keeps every engine in one table. A setting
// of the driver's own that no field of Config carries is a Params key the
// package declares as a Param constant, and the driver takes it out of Params
// before its client reads them.
//
// A capability only some engines have, or one that a session rather than the
// driver answers, is a probe interface in probe.go: a caller that must know it
// asks the driver, or the session it got from Querier.Session, for the
// interface by name.
//
// Identifiers that a caller maps onto its own enums cross as strings equal
// to those enum names (Message.Level, TransactionOp), so the two sides
// tolerate being on different versions: a name one side does not know is
// ignored or dropped, never an error.
package driver

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"maps"
	"net"
	"strconv"

	"github.com/bytebase/omni/metadata"
)

// Config is everything an engine package needs to reach one server, with
// every credential already resolved.
type Config struct {
	// Host and Port name the server, in the form the engine's own clients
	// accept: pg takes a comma-separated host list and a matching port list.
	// With Dial set they are what Dial receives, and an engine whose dialer
	// ignores them (a cloud connector naming its instance itself) may leave
	// them empty.
	Host string
	Port string
	// Database is the database the driver connects to and Syncer.SyncDatabase
	// reads. Empty means the engine's default (pg: postgres).
	Database string

	// User and Password are the resolved login. A cloud IAM token is a
	// Password.
	User     string
	Password string

	// TokenProvider returns a federated authentication token for one
	// connection, for an engine whose login is a token instead of User and
	// Password (mssql: an Entra ID access token for Azure SQL). It is called
	// for each new connection. Nil means User and Password authenticate.
	TokenProvider func(ctx context.Context) (string, error)

	// AccessKeyProvider returns the cloud access key each request is signed
	// with, for an engine that signs its requests instead of sending a login
	// (elasticsearch: AWS Signature Version 4, which a managed OpenSearch
	// domain requires). It is called for each request, so the caller caches
	// and refreshes the key. Nil means User and Password authenticate.
	AccessKeyProvider func(ctx context.Context) (AccessKey, error)

	// TLS returns the TLS settings for one host the driver dials. Nil means
	// the engine's default negotiation, which Params may tune (pg: libpq's
	// sslmode, prefer when absent). Non-nil means TLS is required; the driver
	// calls it once per host it may dial, so a caller can bind certificate
	// verification to the host.
	TLS func(host string) (*tls.Config, error)

	// Dial opens the network connection in place of net.Dialer: an SSH
	// tunnel or a cloud connector. The driver still speaks the engine's
	// protocol, TLS included, over what Dial returns. A driver whose engine's
	// client cannot hold a dialer says so in its package doc and names what a
	// caller must do instead (hive: forward a local port).
	Dial func(ctx context.Context, network, address string) (net.Conn, error)

	// Params are connection parameters in the engine's own vocabulary and
	// syntax, applied after the settings above so a caller can override
	// them: pg takes libpq keywords (sslmode, target_session_attrs) and
	// pgx's (default_query_exec_mode, statement_cache_capacity), each value
	// written as a libpq connection string writes it, quoted where it holds
	// a space; a name the engine does not know reaches the server as a
	// session parameter where the protocol has one.
	Params map[string]string

	// ApplicationName identifies the session to the server, where the
	// protocol carries one (pg: application_name).
	ApplicationName string
	// ReadOnly asks for a session that refuses writes. An engine that cannot
	// open one says so in its package doc and ignores the flag.
	ReadOnly bool
	// EngineVersion is the server version the caller last recorded. A driver
	// asks the server and uses this only when the server does not answer.
	EngineVersion string
}

// AccessKey is a cloud access key: AWS's access key ID, secret access key and,
// for temporary credentials, session token.
type AccessKey struct {
	ID           string
	Secret       string
	SessionToken string
}

// TakeParam returns the value of Params' key and removes the key from c's
// Params without changing the caller's map, so a driver setting does not reach
// the engine's client.
func (c *Config) TakeParam(key string) (string, bool) {
	value, ok := c.Params[key]
	if ok {
		c.Params = maps.Clone(c.Params)
		delete(c.Params, key)
	}
	return value, ok
}

// TakeBoolParam is TakeParam for a boolean setting, false when absent.
func (c *Config) TakeBoolParam(key string) (bool, error) {
	value, ok := c.TakeParam(key)
	if !ok {
		return false, nil
	}
	b, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf("invalid %s parameter %q: want true or false", key, value)
	}
	return b, nil
}

// Engine is an engine package's Open and ExplainFormats as one value.
type Engine interface {
	Open(ctx context.Context, cfg Config) (Driver, error)
	ExplainFormats() []string
}

// NewEngine returns the Engine whose Open and ExplainFormats are open and
// explainFormats.
func NewEngine[D Driver](open func(context.Context, Config) (D, error), explainFormats func() []string) Engine {
	return engine[D]{open: open, explainFormats: explainFormats}
}

type engine[D Driver] struct {
	open           func(context.Context, Config) (D, error)
	explainFormats func() []string
}

func (e engine[D]) Open(ctx context.Context, cfg Config) (Driver, error) {
	d, err := e.open(ctx, cfg)
	if err != nil {
		// A nil *Driver in the interface would not compare equal to nil.
		return nil, err
	}
	return d, nil
}

func (e engine[D]) ExplainFormats() []string {
	return e.explainFormats()
}

// ErrNotFound reports that an object the call names does not exist on the
// server, such as the database a Syncer was opened on.
var ErrNotFound = errors.New("not found")

// Driver is one open driver. Close releases what Open acquired; Ping
// reaches the server.
type Driver interface {
	Ping(ctx context.Context) error
	Close() error
}

// Syncer reads metadata from the server.
type Syncer interface {
	// SyncInstance returns the server version, its databases without their
	// schemas, and its roles.
	SyncInstance(ctx context.Context) (*Instance, error)
	// SyncDatabase returns the full schema of Config.Database.
	SyncDatabase(ctx context.Context) (*metadata.DatabaseSchemaMetadata, error)
}

// Dumper renders a synced schema as the engine's DDL. An implementation falls
// into one of the three cases below.
//
// A metadata-rendered dump renders the metadata it is given and nothing else: a
// caller that leaves schemas out removes them first. A server-DDL dump states
// the server's own definition of every object in the database the driver is
// open on and ignores the argument, so an edited or narrowed metadata changes
// nothing in what it writes. A no-op dump writes nothing and returns no error,
// and its package doc says why the engine has no DDL to render.
type Dumper interface {
	Dump(ctx context.Context, w io.Writer, db *metadata.DatabaseSchemaMetadata) error
}
