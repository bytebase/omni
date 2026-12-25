package ddlcorpus

import (
	"fmt"
	"strings"
)

// An Answer is what one target did with one case.
type Answer struct {
	Setup     []string // the setup statements, as run
	Statement string
	Code      string // "" for ok, else the engine's error code
	Site      string // the check that refused, as the engine names it
	File      string // the source file the site is in
	// Line is the line of File, 0 when the engine names none. No answer file
	// holds it: a line moves with every patch, and would tell apart answers
	// that agree.
	Line    int
	Message string
	Lines   []string // the result's other lines, rendered: an error's fields, rows affected
	// More are the errors the engine answered after the first, which the
	// fields above are of, in order.
	More []Error
	// Ended says the refusal ended the transaction the case ran in, which
	// undid its setup too: Changes then start from the fixture.
	Ended   bool
	Notes   []string // warnings and notices, rendered
	Changes []string // each changed row: a header line, then its columns
	// SetupChanges is what the setup changed from the baseline, as Changes
	// holds a statement's; the setup files hold it.
	SetupChanges []string
}

// An Error is an error after an answer's first.
type Error struct {
	Code    string
	Site    string // as an Answer's
	File    string
	Line    int
	Message string
	Lines   []string // its other fields, rendered: a state, a severity
}

// OK reports whether the statement succeeded.
func (a *Answer) OK() bool { return a.Code == "" }

// Crash is the Code of an answer the server gave by dying, with how it
// died as the Message.
const Crash = "crash"

// Text is the answer as the answer files hold it.
func (a *Answer) Text() string {
	var b strings.Builder
	b.WriteString(a.head())
	switch {
	case a.OK():
		b.WriteString("result: ok\n")
	case a.Code == Crash:
		b.WriteString("result: crash\n")
		fmt.Fprintf(&b, "message: %s\n", IndentLines(lessFinalNewlines(a.Message), messageIndent))
	default:
		fmt.Fprintf(&b, "result: ERROR %s\n", a.Code)
		writeError(&b, "", a.Site, a.File, a.Message)
	}
	for _, l := range a.Lines {
		b.WriteString(l + "\n")
	}
	for _, e := range a.More {
		fmt.Fprintf(&b, "%s%s\n", thenPrefix, e.Code)
		writeError(&b, "  ", e.Site, e.File, e.Message)
		for _, l := range e.Lines {
			b.WriteString("  " + IndentLines(l, "  ") + "\n")
		}
	}
	if a.Ended {
		b.WriteString(endedLine + "\n")
	}
	for _, n := range a.Notes {
		b.WriteString(n + "\n")
	}
	b.WriteString(changesText(a.Changes))
	return b.String()
}

const (
	messageIndent = "         "
	// thenPrefix starts the line of an error after the first, whose other
	// lines are indented under it.
	thenPrefix = "then: ERROR "
	endedLine  = "transaction: ended"
)

// writeError writes an error's site and message, each line after indent.
func writeError(b *strings.Builder, indent, site, file, message string) {
	if site != "" && file != "" {
		site += " (" + file + ")"
	}
	if site != "" {
		fmt.Fprintf(b, "%ssite: %s\n", indent, site)
	}
	fmt.Fprintf(b, "%smessage: %s\n", indent, IndentLines(lessFinalNewlines(message), indent+messageIndent))
}

// SetupText is what the setup changed, as the setup files hold it.
func (a *Answer) SetupText() string { return changesText(a.SetupChanges) }

func changesText(rows []string) string {
	if len(rows) == 0 {
		return "changes: none\n"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "changes: %d rows\n", len(rows))
	for _, c := range rows {
		b.WriteString(c)
	}
	return b.String()
}

// head is the lines that say what ran: the setup, then the statement.
func (a *Answer) head() string { return Head(a.Setup, a.Statement) }

// Head is how an answer's text starts for a case that ran a setup and a
// statement; a replay holds the committed answers to the cases it writes
// with it.
func Head(setup []string, statement string) string {
	return SetupKey(setup) + fmt.Sprintf("   %s\n", IndentLines(lessFinalNewlines(statement), "   "))
}

// SetupKey is a setup's lines in an answer's head, which name it in the
// setup files; "" for none.
func SetupKey(setup []string) string {
	var b strings.Builder
	for _, s := range setup {
		fmt.Fprintf(&b, "%s%s\n", SetupPrefix, IndentLines(lessFinalNewlines(s), setupIndent))
	}
	return b.String()
}

// SetupKeyOf reads a setup's key back from the head of an answer's text.
func SetupKeyOf(text string) string {
	var b strings.Builder
	in := false
	for _, l := range strings.SplitAfter(text, "\n") {
		switch {
		case strings.HasPrefix(l, SetupPrefix):
			in = true
		case in && strings.HasPrefix(l, setupIndent):
		default:
			return b.String()
		}
		b.WriteString(l)
	}
	return b.String()
}

const (
	// SetupPrefix starts a setup statement's line in an answer's head.
	SetupPrefix = "   setup: "
	setupIndent = "          " // a setup statement's continuation lines
)

// IndentLines indents every line of s after its first, so that no line of
// an answer file starts a case or a target group. A final newline stays, as
// a line of the indent alone: a warning's text, or a value, holds it.
func IndentLines(s, indent string) string {
	return strings.ReplaceAll(s, "\n", "\n"+indent)
}

// lessFinalNewlines is a statement or a message as an answer writes it: a
// final newline says nothing of what ran or why it failed.
func lessFinalNewlines(s string) string { return strings.TrimRight(s, "\n") }

// ResultOf is an answer's result, as the index writes it: ok or the code,
// the first error's when there are several.
func ResultOf(text string) string {
	for _, l := range strings.Split(text, "\n") {
		if r, ok := strings.CutPrefix(l, "result: "); ok {
			if code, ok := strings.CutPrefix(r, "ERROR "); ok {
				return code
			}
			return r
		}
	}
	return "?"
}

// WithoutSite is an answer's text less the site of each error, which a
// release build cannot name and a debug build can: the two builds' answers
// agree when these do.
func WithoutSite(text string) string {
	var b strings.Builder
	then := false // in the lines of an error after the first
	for _, l := range strings.SplitAfter(text, "\n") {
		then = strings.HasPrefix(l, thenPrefix) || then && strings.HasPrefix(l, " ")
		if !strings.HasPrefix(l, "site: ") && !(then && strings.HasPrefix(l, "  site: ")) {
			b.WriteString(l)
		}
	}
	return b.String()
}
