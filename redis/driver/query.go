package driver

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/bytebase/omni/driver"
)

// Session borrows one connection, so a command that sets connection state (SELECT,
// CLIENT SETNAME) changes it for the session's next command. A cluster has no
// connection to lend, because it routes each command by its key.
func (d *Driver) Session(ctx context.Context) (driver.Session, error) {
	number, err := d.client.Session(ctx)
	if err != nil {
		return nil, err
	}
	return &Session{driver: d, session: number}, nil
}

// Session runs a Redis script's commands on one connection, or on every node
// of a cluster when QueryOptions.AllNodes asks.
type Session struct {
	driver  *Driver
	session int
	// mu serializes the session's commands: the connection it holds is not safe
	// for concurrent use.
	mu sync.Mutex
}

var _ driver.StreamSession = (*Session)(nil)

// Close discards the session's connection, so what its commands set never
// reaches another session.
func (s *Session) Close() error {
	return s.driver.client.CloseSession(context.Background(), s.session)
}

// Query runs each command of script in order, one command per line, and returns
// one Result per command. Each command is its own request, so a command the server
// refuses ends the script and the commands after it do not run; the error
// returned is nil, since the script ran as far as it could. Only text whose
// quoting cannot be read at all is an error for the call, since then there is no
// command to send. With opts.AllNodes each command runs on every node of the
// cluster, its rows every node's answers in node address order, and a command
// that fails on any node ends the script on its Result.
func (s *Session) Query(ctx context.Context, script string, opts driver.QueryOptions) ([]*driver.Result, error) {
	c := &resultCollector{}
	// A command that could not be sent is the call's error, and the results of
	// the commands before it, which ran, stand beside it.
	err := s.QueryStream(ctx, script, opts, c)
	return c.results, err
}

// QueryStream runs script as Query does and streams its rows into stream. The
// client reads a command's whole reply before it answers, so one command's reply
// is what a script holds at a time.
func (s *Session) QueryStream(ctx context.Context, script string, opts driver.QueryOptions, stream driver.ResultStream) error {
	if opts.Explain {
		return errors.New("Redis does not support EXPLAIN")
	}
	commands, err := splitCommands(script)
	if err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	for i, command := range commands {
		startTime := time.Now()
		replies, err := s.send(ctx, command, opts.AllNodes)
		if err != nil {
			return err
		}
		header := driver.ResultHeader{StatementIndex: i, Statement: command.text, Columns: replyColumns()}
		if err := stream.OnResultStart(header); err != nil {
			return err
		}
		if err := replyError(replies); err != nil {
			return stream.OnResultEnd(driver.ResultEnd{Err: err, Latency: time.Since(startTime)})
		}
		truncated, err := streamReplies(replies, opts.MaxResultBytes, stream)
		if err != nil {
			return err
		}
		if err := stream.OnResultEnd(driver.ResultEnd{Truncated: truncated, Latency: time.Since(startTime)}); err != nil {
			return err
		}
	}
	return nil
}

// resultCollector materializes a stream's results. A result that failed keeps
// its columns, which every Redis result has.
type resultCollector struct {
	results []*driver.Result
}

func (c *resultCollector) last() *driver.Result { return c.results[len(c.results)-1] }

func (c *resultCollector) OnResultStart(header driver.ResultHeader) error {
	c.results = append(c.results, &driver.Result{Statement: header.Statement, Columns: header.Columns})
	return nil
}

func (c *resultCollector) OnRows(rows [][]driver.Value) error {
	result := c.last()
	for _, row := range rows {
		result.Rows = append(result.Rows, slices.Clone(row))
	}
	return nil
}

func (c *resultCollector) OnResultEnd(end driver.ResultEnd) error {
	result := c.last()
	result.Truncated, result.Err, result.Latency = end.Truncated, end.Err, end.Latency
	return nil
}

// send runs command on the session's connection, or on every node of the
// cluster, and returns its reply from each node asked. An error means the
// command could not be sent.
func (s *Session) send(ctx context.Context, command command, allNodes bool) ([]*redis.Cmd, error) {
	if !allNodes {
		return s.driver.client.Do(ctx, s.session, [][]any{command.args})
	}
	shards, err := s.driver.client.DoEachShard(ctx, [][]any{command.args})
	if err != nil {
		// A client of one server says so itself, without the wrap a failure of
		// the cluster's own state takes.
		var notCluster *notClusterError
		if errors.As(err, &notCluster) {
			return nil, err
		}
		return nil, fmt.Errorf("failed to query for each shard: %w", err)
	}
	var replies []*redis.Cmd
	for _, shard := range shards {
		replies = append(replies, shard...)
	}
	return replies, nil
}

// replyError is the first refusal among a command's replies. A missing key is an
// answer.
func replyError(replies []*redis.Cmd) error {
	for _, reply := range replies {
		if err := reply.Err(); err != nil && err != redis.Nil {
			return err
		}
	}
	return nil
}

// replyColumns are the two columns Bytebase showed a Redis command's answer in.
func replyColumns() []driver.Column {
	return []driver.Column{
		{Name: "#", TypeName: "INT"},
		{Name: "Value", TypeName: "TEXT"},
	}
}

// streamReplies delivers the rows a command's replies hold: an array becomes one
// row per element, a missing key one row holding NULL, and any other answer one
// row. The rows of every node count toward maxResultBytes.
func streamReplies(replies []*redis.Cmd, maxResultBytes int64, stream driver.ResultStream) (truncated bool, err error) {
	batcher := driver.NewRowBatcher(replyColumns(), maxResultBytes, stream)
	for _, reply := range replies {
		values, ok := reply.Val().([]any)
		if reply.Err() == redis.Nil {
			values = []any{nil}
		} else if !ok {
			values = []any{reply.Val()}
		}
		for i, value := range values {
			copy(batcher.NextRow(), replyRow(i+1, value))
			truncated, err := batcher.Commit()
			if err != nil || truncated {
				return truncated, err
			}
		}
	}
	return false, batcher.Flush()
}

// replyRow is one row of an answer: the element's position and its value as a
// string, or NULL for an element that holds none — a missing key in an MGET, a
// missing field in an HMGET.
func replyRow(i int, value any) []driver.Value {
	if value == nil {
		return []driver.Value{
			{Kind: driver.Int32, Int64: int64(i)},
			{Kind: driver.Null},
		}
	}
	return []driver.Value{
		{Kind: driver.Int32, Int64: int64(i)},
		{Kind: driver.String, String: fmt.Sprintf("%v", value)},
	}
}
