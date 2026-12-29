package parser

import (
	"iter"
	"slices"
)

// LexOptions holds the session flags that change how quotes are read.
// See MySQL Reference Manual, Server SQL Modes (ANSI_QUOTES and
// NO_BACKSLASH_ESCAPES). The zero value uses default quoting.
type LexOptions struct {
	ANSIQuotes         bool
	NoBackslashEscapes bool
}

func sessionMode(session Session) LexOptions {
	if session == nil {
		return LexOptions{}
	}
	m := LexOptions{ANSIQuotes: session.ANSIQuotes()}
	if s, ok := session.(interface{ NoBackslashEscapes() bool }); ok {
		m.NoBackslashEscapes = s.NoBackslashEscapes()
	}
	return m
}

func (mode LexOptions) backslashEscapes(quote byte) bool {
	return !mode.NoBackslashEscapes && quote != '`' && (quote != '"' || !mode.ANSIQuotes)
}

// Split returns the segments under a fixed SQL mode.
func (mode LexOptions) Split(sql string) []Segment {
	return slices.Collect(mode.Segments(sql))
}

// Segments yields one segment at a time. A caller following SET statements
// can update the mode between iterations, before the next segment is read.
func (mode *LexOptions) Segments(sql string) iter.Seq[Segment] {
	return func(yield func(Segment) bool) { mode.split(sql, yield) }
}

// NewLexer starts a lexer with this mode.
func (mode LexOptions) NewLexer(sql string) *Lexer {
	l := NewLexer(sql)
	l.mode = mode
	return l
}
