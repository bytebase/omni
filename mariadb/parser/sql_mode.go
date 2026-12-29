package parser

import (
	"iter"
	"slices"
)

// LexOptions holds the settings that affect how SQL is read.
// See MySQL Reference Manual, Server SQL Modes (ANSI_QUOTES and
// NO_BACKSLASH_ESCAPES). The zero value uses default quoting.
type LexOptions struct {
	// ServerVersion is major*10000 + minor*100 + patch, e.g. 110808.
	// Zero keeps the version-independent behavior of Parse and Split.
	ServerVersion      int
	ANSIQuotes         bool
	NoBackslashEscapes bool
}

func (mode LexOptions) sessionMode(session Session) LexOptions {
	if session == nil {
		return LexOptions{}
	}
	m := LexOptions{ANSIQuotes: session.ANSIQuotes(), ServerVersion: mode.ServerVersion}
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
