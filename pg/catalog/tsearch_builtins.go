package catalog

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"
	"sync"

	nodes "github.com/bytebase/omni/pg/ast"
)

// tsearchBuiltinsTSV holds the text search objects initdb makes, all in
// pg_catalog, as a fresh database of each release's pinned server holds
// them, one line a run of releases with the same line: the releases, the
// kind, then
//
//   - parser: its name, its start, gettoken, end, headline ("" for none)
//     and lextype functions, and whether it is pinned;
//   - token: a parser's name, and a token type it lists (ts_token_type):
//     its number and alias;
//   - template: its name, its init ("" for none) and lexize functions, and
//     whether it is pinned;
//   - dictionary: its name, its template, its options as
//     pg_ts_dict.dictinitoption writes them, and whether it is pinned;
//   - configuration: its name, its parser, and whether it is pinned;
//   - mapping: a configuration's name, a token type's alias, the position
//     of a dictionary in the list mapped to it, and the dictionary.
//
// A pinned object is "pinned", one initdb made by SQL after pinning (the
// snowball template, its dictionaries and the configurations of their
// languages) "". TestTextSearchBuiltins writes it from the servers and
// checks it against its tape.
//
//go:embed tsearch_builtins.tsv
var tsearchBuiltinsTSV string

// tsToken is a token type a parser's lextype function lists.
type tsToken struct {
	id    int32
	alias string
}

// tsBuiltinObject is a text search object of a release's
// tsearch_builtins.tsv: its kind's fields, by the position the file gives
// them after the name.
type tsBuiltinObject struct {
	name   string
	fields []string
	pinned bool
}

// tsBuiltinMapping is a line of a configuration's map.
type tsBuiltinMapping struct {
	config, token string
	seq           int
	dict          string
}

// tsBuiltins are the text search objects initdb makes in a release, in
// the order of tsearch_builtins.tsv.
type tsBuiltins struct {
	parsers, templates, dicts, configs []tsBuiltinObject
	tokens                             map[string][]tsToken // by parser
	mappings                           []tsBuiltinMapping
}

var tsBuiltinsByRelease sync.Map // release number → func() *tsBuiltins

// tsBuiltinsOf returns a reader of release's lines of tsearch_builtins.tsv.
func tsBuiltinsOf(release int) func() *tsBuiltins {
	f, _ := tsBuiltinsByRelease.LoadOrStore(release, sync.OnceValue(func() *tsBuiltins { return readTSBuiltins(release) }))
	return f.(func() *tsBuiltins)
}

func readTSBuiltins(release int) *tsBuiltins {
	out := &tsBuiltins{tokens: map[string][]tsToken{}}
	for _, line := range strings.Split(tsearchBuiltinsTSV, "\n") {
		if line == "" {
			continue
		}
		f := strings.Split(line, "\t")
		if !lineHoldsRelease(f[0], release, "tsearch_builtins.tsv") {
			continue
		}
		want := map[string]int{"parser": 9, "token": 5, "template": 6, "dictionary": 6, "configuration": 5, "mapping": 6}[f[1]]
		if want == 0 || len(f) != want {
			panic(fmt.Sprintf("tsearch_builtins.tsv: %q", line))
		}
		obj := tsBuiltinObject{name: f[2], fields: f[3 : len(f)-1], pinned: f[len(f)-1] == "pinned"}
		switch f[1] {
		case "parser":
			out.parsers = append(out.parsers, obj)
		case "token":
			id, err := strconv.Atoi(f[3])
			if err != nil {
				panic(fmt.Sprintf("tsearch_builtins.tsv: %q", line))
			}
			out.tokens[f[2]] = append(out.tokens[f[2]], tsToken{id: int32(id), alias: f[4]})
		case "template":
			out.templates = append(out.templates, obj)
		case "dictionary":
			out.dicts = append(out.dicts, obj)
		case "configuration":
			out.configs = append(out.configs, obj)
		case "mapping":
			seq, err := strconv.Atoi(f[4])
			if err != nil {
				panic(fmt.Sprintf("tsearch_builtins.tsv: %q", line))
			}
			out.mappings = append(out.mappings, tsBuiltinMapping{config: f[2], token: f[3], seq: seq, dict: f[5]})
		}
	}
	return out
}

// lineHoldsRelease reports whether a line whose releases are field, "13"
// or "12-18", holds release.
func lineHoldsRelease(field string, release int, file string) bool {
	from, to, ok := strings.Cut(field, "-")
	if !ok {
		to = from
	}
	lo, err1 := strconv.Atoi(from)
	hi, err2 := strconv.Atoi(to)
	if err1 != nil || err2 != nil {
		panic(file + ": release " + field)
	}
	return release >= lo && release <= hi
}

// parseDictOptions reads a dictionary's options as dictinitoption writes
// them, name = 'value' pairs joined by commas, which is all initdb's
// dictionaries hold.
//
// pg: src/backend/commands/tsearchcmds.c — deserialize_deflist
func parseDictOptions(text string) []tsOption {
	var out []tsOption
	for text != "" {
		name, rest, ok := strings.Cut(text, " = '")
		if !ok {
			panic("tsearch_builtins.tsv: options " + text)
		}
		value, rest, ok := strings.Cut(rest, "'")
		if !ok {
			panic("tsearch_builtins.tsv: options " + text)
		}
		out = append(out, tsOption{name: name, arg: &nodes.String{Str: value}})
		text = strings.TrimPrefix(rest, ", ")
	}
	return out
}
