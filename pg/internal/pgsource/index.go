package pgsource

import (
	"path"
	"regexp"
	"strings"
)

// An Index names the site an error came from, from what the server sends
// with it.
type Index struct {
	byBase map[string][]Site // base file name -> the sites a call raises
	tables map[string][]Site // file and function -> the messages it picks at run time
	syntax []Site            // the checks that report through a yyerror routine
}

// NewIndex indexes sites, as Sites returns them.
func NewIndex(sites []Site) *Index {
	x := &Index{byBase: map[string][]Site{}, tables: map[string][]Site{}}
	for _, s := range sites {
		switch {
		case strings.HasPrefix(s.Via, "table:"):
			k := s.File + "\x00" + s.Function
			x.tables[k] = append(x.tables[k], s)
			continue
		case s.Via == "parser_yyerror" || s.Via == "scanner_yyerror" || s.Via == "plpgsql_yyerror":
			x.syntax = append(x.syntax, s)
		}
		b := path.Base(s.File)
		x.byBase[b] = append(x.byBase[b], s)
	}
	return x
}

// Resolve names the site an error came from: file is the server's file
// field (PgError.File, a base name such as "tablecmds.c"), line its line and
// routine its routine. The site is the one in a file of that name whose
// function is routine and whose lines hold line: PostgreSQL's builds report
// the line of the ereport or elog token, the first of a call that spans
// several, and the span holds a build that reports the last. ok is false
// when no site matches, or when more than one does.
//
// An error a yyerror routine reports resolves to the ereport in
// scanner_yyerror or plpgsql_yyerror, and a message picked at run time to
// the call that raises it; ResolveMessage names the check behind either.
func (x *Index) Resolve(file string, line int, routine string) (Site, bool) {
	var found []Site
	for _, s := range x.byBase[path.Base(file)] {
		if s.Function == routine && s.StartLine <= line && line <= s.EndLine {
			found = append(found, s)
		}
	}
	if len(found) != 1 {
		return Site{}, false
	}
	return found[0], true
}

// ResolveMessage is Resolve, refined by the error's message where the
// location alone names a site that raises messages it does not hold: the
// message a function picks at run time (aclcheck_error's, DropErrorMsgNonExistent's,
// an expression kind's), and a check that reports as a syntax error
// (parser_yyerror("duplicate trigger events specified"), which the server
// reports from scanner_yyerror). It returns the site whose format matches
// message, or the site Resolve names when none or several match.
func (x *Index) ResolveMessage(file string, line int, routine, message string) (Site, bool) {
	s, ok := x.Resolve(file, line, routine)
	if !ok {
		return s, false
	}
	if picked := x.tables[s.File+"\x00"+s.Function]; len(picked) > 0 {
		if m, ok := bestMatch(picked, message); ok {
			return m, true
		}
		return s, true
	}
	if routine == "scanner_yyerror" || routine == "plpgsql_yyerror" {
		text := message
		if i := strings.LastIndex(text, " at or near \""); i >= 0 {
			text = text[:i]
		} else {
			text = strings.TrimSuffix(text, " at end of input")
		}
		var candidates []Site
		for _, c := range x.syntax {
			if (routine == "plpgsql_yyerror") == (c.Via == "plpgsql_yyerror") {
				candidates = append(candidates, c)
			}
		}
		if m, ok := bestMatch(candidates, text); ok {
			return m, true
		}
	}
	return s, true
}

// bestMatch returns the one site whose format matches message with the most
// literal text, if exactly one does.
func bestMatch(sites []Site, message string) (Site, bool) {
	best, bestLen, n := Site{}, -1, 0
	for _, s := range sites {
		for _, f := range s.Formats {
			if !formatRegexp(f).MatchString(message) {
				continue
			}
			l := len(conversionRE.ReplaceAllString(f, ""))
			switch {
			case l > bestLen:
				best, bestLen, n = s, l, 1
			case l == bestLen:
				n++
			}
		}
	}
	return best, n == 1
}

var conversionRE = regexp.MustCompile(`%[-+ #0]*[0-9*]*(?:\.[0-9*]+)?(?:hh|h|ll|l|z|j|t|L|q)?[diouxXeEfFgGcspm%]`)

// formatRegexp matches the messages a printf format can produce.
func formatRegexp(format string) *regexp.Regexp {
	var b strings.Builder
	b.WriteString(`(?s)^`)
	last := 0
	for _, m := range conversionRE.FindAllStringIndex(format, -1) {
		b.WriteString(regexp.QuoteMeta(format[last:m[0]]))
		if format[m[1]-1] == '%' {
			b.WriteString("%")
		} else {
			b.WriteString(`.*?`)
		}
		last = m[1]
	}
	b.WriteString(regexp.QuoteMeta(format[last:]))
	b.WriteString(`$`)
	return regexp.MustCompile(b.String())
}
