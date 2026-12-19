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
// supports, such as Executor. Open does not reach the
// server; Ping does. A Driver is safe for concurrent use. The package also
// exposes
//
//	func ExplainFormats() []analysis.ExplainFormat
//
// the QueryOptions.ExplainFormat values its Explain plans in, the default
// first; none means a caller must not set Explain, and
//
//	var Engine = driver.NewEngine[Options](Open, ExplainFormats)
//
// the two as one value, so a caller keeps every engine in one table. A setting
// of the driver's own that no field of Config carries is a field of the
// package's Options struct, which travels as Config.Options rather than as a
// Params key, since Params may hold what a user typed. An engine with no such
// setting uses NoOptions.
//
// A capability only some engines have, or one that a session rather than the
// driver answers, is a probe interface in probe.go: a caller that must know it
// asks the driver, or the session it got from Driver.Session, for the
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
	"net"
	"time"

	"github.com/bytebase/omni/analysis"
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
	// Database is the database the driver connects to and Driver.SyncDatabase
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

	// ConnectTimeout bounds opening one connection, the dial and the handshake,
	// and never a query on it. An engine whose client tries several addresses
	// gives each its own (pg). Zero sets no bound, and a Params entry for the
	// client's own connect timeout wins. Only the MySQL and PostgreSQL families
	// apply it (mysql, mariadb, tidb, oceanbase, doris, starrocks, pg,
	// cockroachdb, redshift); the others keep their client's own.
	ConnectTimeout time.Duration

	// Params are connection parameters in the engine's own vocabulary and
	// syntax, applied after the settings above so a caller can override
	// them: pg takes libpq keywords (sslmode, target_session_attrs) and
	// pgx's (default_query_exec_mode, statement_cache_capacity), each value
	// written as a libpq connection string writes it, quoted where it holds
	// a space; a name the engine does not know reaches the server as a
	// session parameter where the protocol has one.
	Params map[string]string

	// Options are the engine's own settings: a value of the engine package's
	// Options type, such as pg/driver.Options. Nil means each setting's
	// default. Engine.Open refuses a value of any other type with
	// ErrWrongOptions.
	Options any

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

// ErrWrongOptions reports a Config.Options value of a type the engine does not
// take, such as another engine's Options.
var ErrWrongOptions = errors.New("driver options of the wrong type")

// OptionsOf returns cfg.Options as an O: the zero O when it is nil, and
// ErrWrongOptions when it holds any other type.
func OptionsOf[O any](cfg Config) (O, error) {
	var zero O
	switch opts := cfg.Options.(type) {
	case nil:
		return zero, nil
	case O:
		return opts, nil
	default:
		return zero, fmt.Errorf("%w: %T, want %T", ErrWrongOptions, cfg.Options, zero)
	}
}

// NoOptions is the Options type of an engine with no settings of its own.
type NoOptions struct{}

// Engine is an engine package's Open and ExplainFormats as one value.
type Engine interface {
	Open(ctx context.Context, cfg Config) (Driver, error)
	ExplainFormats() []analysis.ExplainFormat
}

// ParamsValidator is an Engine that refuses some Config.Params, such as a
// client setting that would let a server read the client's files.
type ParamsValidator interface {
	// ValidateParams returns the error Open fails params with, nil for none.
	ValidateParams(params map[string]string) error
}

// NewEngine returns the Engine whose Open and ExplainFormats are open and
// explainFormats. O is the engine's Options type: Open refuses a Config whose
// Options is neither nil nor an O before calling open.
func NewEngine[O any, D Driver](open func(context.Context, Config) (D, error), explainFormats func() []analysis.ExplainFormat) Engine {
	return engine[O, D]{open: open, explainFormats: explainFormats}
}

type engine[O any, D Driver] struct {
	open           func(context.Context, Config) (D, error)
	explainFormats func() []analysis.ExplainFormat
}

func (e engine[O, D]) Open(ctx context.Context, cfg Config) (Driver, error) {
	if _, err := OptionsOf[O](cfg); err != nil {
		return nil, err
	}
	d, err := e.open(ctx, cfg)
	if err != nil {
		// A nil *Driver in the interface would not compare equal to nil.
		return nil, err
	}
	return d, nil
}

func (e engine[O, D]) ExplainFormats() []analysis.ExplainFormat {
	return e.explainFormats()
}

// ErrNotFound reports that an object the call names does not exist on the
// server, such as the database a Driver was opened on.
var ErrNotFound = errors.New("not found")

// Driver is one open driver. Close releases what Open acquired; Ping
// reaches the server.
type Driver interface {
	Ping(ctx context.Context) error
	Close() error
	// SyncInstance returns the server version, its databases without their
	// schemas, and its roles.
	SyncInstance(ctx context.Context) (*Instance, error)
	// SyncDatabase returns the full schema of Config.Database.
	SyncDatabase(ctx context.Context) (*metadata.DatabaseSchemaMetadata, error)
	// Dump renders a synced schema as the engine's DDL, in one of three ways.
	// A metadata-rendered dump renders the metadata it is given and nothing
	// else: a caller that leaves schemas out removes them first. A server-DDL
	// dump states the server's own definition of every object in the database
	// the driver is open on and ignores the argument, so an edited or narrowed
	// metadata changes nothing in what it writes. A no-op dump writes nothing
	// and returns no error, and its package doc says why the engine has no DDL
	// to render.
	Dump(ctx context.Context, w io.Writer, db *metadata.DatabaseSchemaMetadata) error
	// Session returns one server session, held until Close, so that what a
	// statement sets (search_path, a temporary table) holds for the next.
	Session(ctx context.Context) (Session, error)
}
