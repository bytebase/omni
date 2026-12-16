package driver

import (
	"context"
	"slices"
	"time"
)

const (
	// DefaultStreamBatchRows sizes the reusable row arena passed to OnRows.
	DefaultStreamBatchRows = 512

	// initialStreamBatchRows is the starting capacity of RowBatcher's lazily
	// allocated arena; it doubles on demand up to DefaultStreamBatchRows so
	// small queries do not pay for a full 512-row arena.
	initialStreamBatchRows = 8

	// ExtraResultStatement marks an additional result set returned by a statement
	// after its first (such as a procedure call or a query under SET STATISTICS
	// XML ON), which pairs with no statement span.
	ExtraResultStatement = -1
)

// ResultHeader starts one result in a ResultStream.
type ResultHeader struct {
	StatementIndex int
	Statement      string
	Columns        []Column
}

// ResultEnd finishes the active result started by OnResultStart.
type ResultEnd struct {
	AffectedRows *int64
	Truncated    bool
	Err          error
	Latency      time.Duration
	Messages     []Message
	Plan         *Plan
}

// ResultStream consumes a script's results one batch at a time.
//
// For each result, OnResultStart is called once, OnRows zero or more times,
// and OnResultEnd once. The outer and inner slices passed to OnRows belong to
// the driver and are overwritten after OnRows returns; a caller that retains
// values across calls must copy them.
//
// OnRows may be called one or more times before OnResultEnd reports a non-nil
// Err when a query fails mid-stream (for example, a division by zero evaluated
// lazily while scanning rows). A consumer must discard any rows delivered for a
// result whose OnResultEnd carries a non-nil Err. A result started with
// StatementIndex == ExtraResultStatement whose OnResultEnd carries a non-nil
// Err fails the preceding primary statement: a consumer pairing results with
// statements discards that statement's earlier result sets and attaches the
// error to that statement.
//
// Returning a non-nil error from any callback aborts execution immediately
// (cancelling or killing the running server query before closing the cursor)
// and becomes QueryStream's error. Because aborting mid-stream may cancel or
// close the underlying connection, the Session may be unusable afterwards;
// callers should close the session after a callback error rather than reusing
// it, unless an engine guarantees otherwise.
type ResultStream interface {
	OnResultStart(header ResultHeader) error
	OnRows(rows [][]Value) error
	OnResultEnd(end ResultEnd) error
}

// StreamSession is implemented by a Session that streams rows without
// materializing Result.Rows. See ResultStream for batch ownership, mid-stream
// error, and callback-abort session-usability semantics.
type StreamSession interface {
	Session
	QueryStream(ctx context.Context, script string, opts QueryOptions, stream ResultStream) error
}

// QueryStream streams script's results on session into stream. When session
// implements StreamSession it delegates directly; otherwise it falls back to
// session.Query and replays each Result in DefaultStreamBatchRows slices.
func QueryStream(ctx context.Context, session Session, script string, opts QueryOptions, stream ResultStream) error {
	if ss, ok := session.(StreamSession); ok {
		return ss.QueryStream(ctx, script, opts, stream)
	}
	results, err := session.Query(ctx, script, opts)
	if err != nil {
		return err
	}
	for i, res := range results {
		if err := stream.OnResultStart(ResultHeader{
			StatementIndex: i,
			Statement:      res.Statement,
			Columns:        res.Columns,
		}); err != nil {
			return err
		}
		for start := 0; start < len(res.Rows); start += DefaultStreamBatchRows {
			end := min(start+DefaultStreamBatchRows, len(res.Rows))
			if err := stream.OnRows(res.Rows[start:end]); err != nil {
				return err
			}
		}
		if err := stream.OnResultEnd(ResultEnd{
			AffectedRows: res.AffectedRows,
			Truncated:    res.Truncated,
			Err:          res.Err,
			Latency:      res.Latency,
			Messages:     res.Messages,
			Plan:         res.Plan,
		}); err != nil {
			return err
		}
	}
	return nil
}

// CollectResults runs ss.QueryStream and materializes its output into a
// []*Result slice: statement results in order, clearing Columns and Rows when
// Err is non-nil, folding a failed ExtraResultStatement onto its preceding
// primary statement result, and appending remaining ExtraResultStatement
// results at the end. Engines with engine-specific error columns or
// withheld-row errors use their own collector rules.
func CollectResults(ctx context.Context, ss StreamSession, script string, opts QueryOptions) ([]*Result, error) {
	c := &resultCollector{lastPrimaryIdx: -1}
	if err := ss.QueryStream(ctx, script, opts, c); err != nil {
		return nil, err
	}
	if len(c.results) == 0 && len(c.extra) == 0 {
		return nil, nil
	}
	return append(c.results, c.extra...), nil
}

type resultCollector struct {
	results              []*Result
	extra                []*Result
	current              *Result
	stmtIdx              int
	lastPrimaryIdx       int
	lastPrimaryExtraMark int
}

func (c *resultCollector) OnResultStart(header ResultHeader) error {
	c.stmtIdx = header.StatementIndex
	if header.StatementIndex != ExtraResultStatement {
		c.lastPrimaryIdx = len(c.results)
		c.lastPrimaryExtraMark = len(c.extra)
	}
	c.current = &Result{
		Statement: header.Statement,
		Columns:   header.Columns,
	}
	return nil
}

func (c *resultCollector) OnRows(rows [][]Value) error {
	if c.current == nil {
		return nil
	}
	for _, row := range rows {
		c.current.Rows = append(c.current.Rows, slices.Clone(row))
	}
	return nil
}

func (c *resultCollector) OnResultEnd(end ResultEnd) error {
	if c.current == nil {
		return nil
	}
	if c.stmtIdx == ExtraResultStatement && end.Err != nil {
		if c.lastPrimaryIdx >= 0 && c.lastPrimaryIdx < len(c.results) {
			primary := c.results[c.lastPrimaryIdx]
			c.results[c.lastPrimaryIdx] = &Result{
				Statement: primary.Statement,
				Err:       end.Err,
				Latency:   end.Latency,
			}
		}
		c.extra = c.extra[:c.lastPrimaryExtraMark]
		c.current = nil
		return nil
	}
	if end.Err != nil {
		c.current.Columns = nil
		c.current.Rows = nil
	}
	c.current.AffectedRows = end.AffectedRows
	c.current.Truncated = end.Truncated
	c.current.Err = end.Err
	c.current.Latency = end.Latency
	c.current.Messages = end.Messages
	c.current.Plan = end.Plan
	if c.stmtIdx == ExtraResultStatement {
		c.extra = append(c.extra, c.current)
	} else {
		c.results = append(c.results, c.current)
	}
	c.current = nil
	return nil
}

// RowBatcher buffers decoded rows in a reusable flat arena and delivers them
// to a ResultStream in DefaultStreamBatchRows batches while enforcing
// QueryOptions.MaxResultBytes.
type RowBatcher struct {
	stream         ResultStream
	numCols        int
	batchSize      int
	maxResultBytes int64
	totalBytes     int64

	arena     []Value
	batch     [][]Value
	count     int
	truncated bool
}

// NewRowBatcher creates a RowBatcher for a result set with columns. The
// backing row arena is allocated lazily on the first NextRow call so zero-row
// result sets allocate no arena.
func NewRowBatcher(columns []Column, maxResultBytes int64, stream ResultStream) *RowBatcher {
	var totalBytes int64
	if maxResultBytes > 0 {
		totalBytes = HeaderByteSize(columns)
	}
	return &RowBatcher{
		stream:         stream,
		numCols:        len(columns),
		batchSize:      DefaultStreamBatchRows,
		maxResultBytes: maxResultBytes,
		totalBytes:     totalBytes,
	}
}

// NextRow returns the writable cell slice for the next row in the active
// batch. The caller populates every column and then calls Commit.
func (b *RowBatcher) NextRow() []Value {
	if b.count == len(b.batch) {
		b.grow()
	}
	row := b.batch[b.count]
	clear(row)
	return row
}

func (b *RowBatcher) grow() {
	var newCap int
	if len(b.batch) == 0 {
		newCap = min(initialStreamBatchRows, b.batchSize)
	} else {
		newCap = min(len(b.batch)*2, b.batchSize)
	}
	newBatch := make([][]Value, newCap)
	if b.numCols > 0 {
		newArena := make([]Value, newCap*b.numCols)
		copy(newArena, b.arena[:b.count*b.numCols])
		for r := range newCap {
			start := r * b.numCols
			newBatch[r] = newArena[start : start+b.numCols : start+b.numCols]
		}
		b.arena = newArena
	} else {
		for r := range newCap {
			newBatch[r] = []Value{}
		}
	}
	b.batch = newBatch
}

// Commit finalizes the row returned by NextRow. It flushes the batch to the
// stream when MaxResultBytes is exceeded or the batch reaches
// DefaultStreamBatchRows. When truncated is true, the triggering row has been
// included and flushed, and the caller should stop scanning.
func (b *RowBatcher) Commit() (truncated bool, err error) {
	row := b.batch[b.count]
	b.count++
	if b.maxResultBytes > 0 {
		b.totalBytes += RowByteSize(row)
		if b.totalBytes > b.maxResultBytes {
			b.truncated = true
			return true, b.Flush()
		}
	}
	if b.count >= b.batchSize {
		return false, b.Flush()
	}
	return false, nil
}

// Flush delivers any buffered rows to the stream and resets the batch count.
// Calling Flush when no rows are buffered is a no-op.
func (b *RowBatcher) Flush() error {
	if b.count == 0 {
		return nil
	}
	n := b.count
	b.count = 0
	return b.stream.OnRows(b.batch[:n])
}

// Truncated reports whether MaxResultBytes was exceeded.
func (b *RowBatcher) Truncated() bool {
	return b.truncated
}
