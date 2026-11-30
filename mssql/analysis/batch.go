package analysis

import (
	"fmt"
	"io"
	"strings"

	"github.com/bytebase/omni/mssql/parser"
)

/*
 * batch.go splits a Transact-SQL script into batches at the GO lines the
 * parser reads. Its line reading follows github.com/microsoft/go-sqlcmd's
 * batch.go (https://sourcegraph.com/github.com/microsoft/go-sqlcmd@fb920dc0da056e58969696128b440e2bf99c105b/-/blob/pkg/sqlcmd/batch.go?L76-170).
 */

// Batch is a batch of Transact-SQL statements.
type Batch struct {
	Text string `yaml:"text"`
	// Inclusive start position of the batch in the original script, starting from 0 and calculated by byte offset.
	Start int `yaml:"start"`
	// Exclusive end position of the batch in the original script, starting from 0 and calculated by byte offset.
	End int `yaml:"end"`
}

type Command interface {
	// String returns the string representation of the command.
	String() string
}

// GoCommand signals the end of a batch of Transact-SQL statements to the SQL Server Utilities.
// https://learn.microsoft.com/en-us/sql/t-sql/language-elements/sql-server-utilities-statements-go?view=sql-server-ver16
type GoCommand struct {
	// Count is a positive integer, the batch preceding the GO command will execute the specified number of times.
	// The default value of Count is 1.
	Count uint
}

// String returns the string representation of the command.
func (g *GoCommand) String() string {
	return fmt.Sprintf("GO %d", g.Count)
}

type Batcher struct {
	script string
	// next is the byte offset of the next line to read.
	next int
	// start and end are the current batch's byte range in the script, from
	// its first line to the end of its last, without that line's line feed.
	start, end int
	// started reports whether the current batch has read a line.
	started bool
	// goLines maps the byte offset of each GO line to its count.
	goLines map[int]int
}

// NewBatcher returns a new Batch. Its GO lines are the ones the parser reads,
// so a GO inside a comment or string, by the server's rules, separates nothing.
// sqlcmd neither nests block comments nor ends a -- comment at a carriage
// return; where that cuts at a GO line the server reads as inside a comment
// or string, the batch it sends ends inside one and fails (Msg 113 or 105).
func NewBatcher(statement string) *Batcher {
	goLines := map[int]int{}
	for _, sep := range parser.BatchSeparators(statement) {
		goLines[strings.LastIndexByte(statement[:sep.Loc], '\n')+1] = int(sep.Ival)
	}
	return &Batcher{
		script:  statement,
		goLines: goLines,
	}
}

// Batch returns the current SQL batch text.
func (b *Batcher) Batch() *Batch {
	if !b.started {
		return &Batch{Start: b.start, End: b.start}
	}
	return &Batch{
		Text:  b.script[b.start:b.end],
		Start: b.start,
		End:   b.end,
	}
}

// Next reads the next line, and returns a command when it is a GO line.
func (b *Batcher) Next() (Command, error) {
	if b.next > len(b.script) {
		return nil, io.EOF
	}
	offset := b.next
	end := len(b.script)
	if i := strings.IndexByte(b.script[offset:], '\n'); i >= 0 {
		end = offset + i
	}
	b.next = end + 1
	if count, ok := b.goLines[offset]; ok {
		return &GoCommand{Count: uint(count)}, nil
	}
	if !b.started {
		b.started, b.start = true, offset
	}
	b.end = end
	return nil, nil
}

// Reset clears the current batch text.
func (b *Batcher) Reset() {
	b.started = false
}
