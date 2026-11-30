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

const (
	// minCapIncrease is the minimum number of bytes to grow the buffer by.
	minCapIncrease = 512
)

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

// lineEnd is the slice to use when appending a line.
var lineEnd = []rune("\n")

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

type scan func() (string, int, error)

func newDefaultScan(statement string) scan {
	// Split the statement into lines to support some client commands like GO.
	s := strings.Split(statement, string(lineEnd))
	byteOffset := 0
	scanner := func() (string, int, error) {
		if len(s) > 0 {
			z := s[0]
			s = s[1:]
			byteOffsetSnapshot := byteOffset
			byteOffset += len(z)
			if len(s) > 0 {
				byteOffset += len(lineEnd)
			}
			return z, byteOffsetSnapshot, nil
		}
		return "", byteOffset, io.EOF
	}
	return scanner
}

type Batcher struct {
	// read provides the next line.
	read scan
	// beginByteOffset is the byte offset of the first byte of the current buffer in the original script.
	beginByteOffset int
	// buffer is the current batch text.
	buffer []rune
	// length is the length of the statement.
	length int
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
		read:    newDefaultScan(statement),
		goLines: goLines,
	}
}

// Batch returns the current SQL batch text.
func (b *Batcher) Batch() *Batch {
	return &Batch{
		Text:  string(b.buffer),
		Start: b.beginByteOffset,
		End:   b.beginByteOffset + len(b.buffer),
	}
}

// Next reads the next line, and returns a command when it is a GO line.
func (b *Batcher) Next() (Command, error) {
	line, offset, err := b.read()
	if err != nil {
		return nil, err
	}
	if count, ok := b.goLines[offset]; ok {
		return &GoCommand{Count: uint(count)}, nil
	}
	b.append([]rune(line), lineEnd, offset)
	return nil, nil
}

// append appends r to b.Buffer separated by sep when b.Buffer is not already empty.
//
// Dynamically grows b.Buf as necessary to accommodate r and the separator.
// Specifically, when b.Buf is not empty, b.Buf will grow by increments of
// MinCapIncrease.
//
// After a call to append, b.Len will be len(b.Buf)+len(sep)+len(r). Call Reset
// to reset the Buf. offset is r's byte offset in the script.
func (b *Batcher) append(r, sep []rune, offset int) {
	rlen := len(r)
	// initial
	if b.buffer == nil {
		b.buffer, b.length = r, rlen
		b.beginByteOffset = offset
		return
	}
	blen, seplen := b.length, len(sep)
	tlen := blen + rlen + seplen
	// grow
	if bcap := cap(b.buffer); tlen > bcap {
		n := tlen + 2*rlen
		n += minCapIncrease - (n % minCapIncrease)
		z := make([]rune, blen, n)
		copy(z, b.buffer)
		b.buffer = z
	}
	b.buffer = b.buffer[:tlen]
	copy(b.buffer[blen:], sep)
	copy(b.buffer[blen+seplen:], r)
	b.length = tlen
}

// Reset clears the current batch text.
func (b *Batcher) Reset() {
	b.buffer, b.length = nil, 0
}
