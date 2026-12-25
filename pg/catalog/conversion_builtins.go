package catalog

import (
	_ "embed"
	"fmt"
	"strings"
	"sync"
)

// conversionBuiltinsTSV holds the conversions initdb makes, all in
// pg_catalog, as a fresh database of each release's pinned server holds
// them, one line a run of releases with the same line: the releases, the
// conversion's name, its source and destination encodings, its function,
// "default" for the default conversion of its encodings, and "pinned" for
// one initdb pinned, which every one is. 13 dropped the four conversions
// between SQL_ASCII and MULE_INTERNAL or UTF8. TestConversionBuiltins
// writes it from the servers and checks it against its tape.
//
//go:embed conversion_builtins.tsv
var conversionBuiltinsTSV string

// conversionBuiltin is a line of a release's conversion_builtins.tsv.
type conversionBuiltin struct {
	name, from, to, proc string
	isDefault, pinned    bool
}

var conversionBuiltinsByRelease sync.Map // release number → func() []conversionBuiltin

// conversionBuiltinsOf returns a reader of release's lines of
// conversion_builtins.tsv.
func conversionBuiltinsOf(release int) func() []conversionBuiltin {
	f, _ := conversionBuiltinsByRelease.LoadOrStore(release, sync.OnceValue(func() []conversionBuiltin { return readConversionBuiltins(release) }))
	return f.(func() []conversionBuiltin)
}

func readConversionBuiltins(release int) []conversionBuiltin {
	var out []conversionBuiltin
	for _, line := range strings.Split(conversionBuiltinsTSV, "\n") {
		if line == "" {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) != 7 {
			panic(fmt.Sprintf("conversion_builtins.tsv: %q", line))
		}
		if !lineHoldsRelease(f[0], release, "conversion_builtins.tsv") {
			continue
		}
		out = append(out, conversionBuiltin{name: f[1], from: f[2], to: f[3], proc: f[4], isDefault: f[5] == "default", pinned: f[6] == "pinned"})
	}
	return out
}
