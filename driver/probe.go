package driver

import (
	"context"
	"time"
)

// PrivateDatabaseLinkOwner is implemented by a driver whose engine lets a
// statement reach another database over a link the session's account owns,
// without the statement naming it (Oracle: a private database link). A caller
// that must know whether such a link could carry data out asks before it runs
// the statement.
type PrivateDatabaseLinkOwner interface {
	// OwnsPrivateDatabaseLink reports whether the driver's account owns a
	// private database link.
	OwnsPrivateDatabaseLink(ctx context.Context) (bool, error)
}

// AllNodesQuerier is implemented by a Session whose engine can run a script on
// every node of a cluster as well as on the one node a command routes to
// (Redis: a cluster's shards). Bytebase's query API offers a per-request "run
// on every node" choice, which Session.Query cannot honour because it routes a
// command the way the server does, so a caller that offers that choice asks the
// session it got from Querier.Session for this interface. Only a clustered
// topology answers it; a session of one server refuses.
type AllNodesQuerier interface {
	// QueryAllNodes returns one Result per command of script, whose rows are
	// every node's answer, ordered by node address.
	QueryAllNodes(ctx context.Context, script string, opts QueryOptions) ([]*Result, error)
}

// SessionChecker is implemented by a Session that can serve the next Query after
// some failures and not after others. A session that does not implement it is
// spent by a Query that returned an error, and by nothing else.
type SessionChecker interface {
	// Usable reports whether the session can run another Query after one that
	// returned results and err.
	Usable(ctx context.Context, results []*Result, err error) bool
}

// ActivityReader is implemented by a driver whose engine can describe the
// session that carries an application name.
type ActivityReader interface {
	Activity(ctx context.Context, applicationName string) (*Activity, error)
}

// Activity is the session running under an application name, nil when there is
// none, and, where the engine reports locks between sessions, the sessions it
// blocks and the sessions blocking it.
type Activity struct {
	Session          *BackendSession
	BlockedSessions  []*BackendSession
	BlockingSessions []*BackendSession
}

// BackendSession is one server session. A field the engine does not report, or
// hides from the login, is nil.
type BackendSession struct {
	PID             string
	BlockedByPIDs   []string
	Query           string
	State           *string
	WaitEventType   *string
	WaitEvent       *string
	Database        *string
	User            *string
	ApplicationName string
	ClientAddr      *string
	ClientPort      *string
	BackendStart    *time.Time
	XactStart       *time.Time
	QueryStart      *time.Time
}

// Prober is implemented by a driver whose engine can show how it would run a
// statement without keeping what the statement does, as a review rule needs
// for a plan or a dry run. Probe opens a session of its own, runs
// opts.PreExecutions and then statement on it, inside a transaction it rolls
// back unless opts.Autocommit, and closes the session.
type Prober interface {
	// Probe returns the statement's result, or the error of the step that
	// stopped it. Each engine's Probe documents which result of a
	// multi-result statement it returns, whether a pre-execution's own
	// statement error stops it, and whether a statement that returned no
	// result is an empty Result or an error.
	Probe(ctx context.Context, statement string, opts ProbeOptions) (*Result, error)
}

// ProbeOptions applies to one Prober.Probe call.
type ProbeOptions struct {
	// PreExecutions run before the statement on the same session, in order,
	// such as the settings the statement is planned under.
	PreExecutions []string
	// Autocommit runs the statement outside a transaction, for a statement
	// the engine refuses inside one. An engine that cannot run a probe in
	// one of the two shapes refuses it with an error.
	Autocommit bool
}

// RowEstimator is implemented by a driver whose engine's planner can estimate
// the rows a change modifies, so a caller can bound a change before running it.
type RowEstimator interface {
	// CountAffectedRows returns the planner's estimate of the rows statement
	// modifies: exactly one INSERT, UPDATE or DELETE.
	CountAffectedRows(ctx context.Context, statement string) (int64, error)
}

// ColumnExtraLookup is implemented by a driver that reads a column's catalog
// extra (MySQL's INFORMATION_SCHEMA.COLUMNS.EXTRA, such as STORED GENERATED),
// a lookup that binds values a Session.Query script cannot carry.
type ColumnExtraLookup interface {
	// ColumnExtra returns the column's extra, or the server's error.
	ColumnExtra(ctx context.Context, database, table, column string) (string, error)
}

// BinlogReader is implemented by a driver whose engine replicates through a
// binary log (MySQL, MariaDB), for a caller that must know whether the
// driver's account can read that log as a replica does.
type BinlogReader interface {
	// BinlogAccess returns what the server and the account's grants say, or
	// the error of the query that did not answer.
	BinlogAccess(ctx context.Context) (BinlogAccess, error)
}

// BinlogAccess is an account's access to its server's binary log. A field
// that is false leaves the ones after it unread.
type BinlogAccess struct {
	// Enabled reports that the server writes a binary log.
	Enabled bool
	// Listable reports that the account may list the binary logs, which takes
	// REPLICATION CLIENT.
	Listable bool
	// Granted reports that the account's grants name REPLICATION SLAVE or ALL
	// PRIVILEGES.
	Granted bool
	// Format is binlog_format as the server states it.
	Format string
}
