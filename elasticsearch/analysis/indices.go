package analysis

import (
	"encoding/json"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"github.com/bytebase/omni/metadata"
)

// requestTargets returns the index expressions a request reads, each the
// list of names one search or document resolves, as written: the path's
// comma-separated target, URL-decoded; for a multi-get, each doc's _index
// (the path's target for a doc that names none); for a multi-search, each
// header's index (the path's target for a header that names none). An empty
// expression reads every index. A write has none, as RequestAnalysis.Targets
// says.
func requestTargets(api MaskableAPI, urlPath, body string) [][]string {
	if api == APIMaskWrite {
		return nil
	}
	var pathTarget []string
	if target := extractIndex(urlPath); target != "" {
		// Elasticsearch decodes the path segment before it splits the list,
		// so users%2Corders names two indices.
		if decoded, err := url.PathUnescape(target); err == nil {
			target = decoded
		}
		pathTarget = splitNames(target)
	}
	switch {
	case api == APIMaskMGet:
		var parsed struct {
			Docs []struct {
				Index string `json:"_index"`
			} `json:"docs"`
		}
		if json.Unmarshal([]byte(body), &parsed) != nil || len(parsed.Docs) == 0 {
			return [][]string{pathTarget}
		}
		var targets [][]string
		for _, doc := range parsed.Docs {
			if doc.Index != "" {
				targets = append(targets, []string{doc.Index})
			} else {
				targets = append(targets, pathTarget)
			}
		}
		return targets
	case api == APIMaskSearch && isMultiSearch(urlPath):
		// A multi-search body alternates a header and a search body, each a
		// JSON object, which the console may spread over lines; a header's
		// index (or indices) is a name, a comma-separated list or an array.
		objects := jsonObjects(body)
		var targets [][]string
		for i := 0; i < len(objects); i += 2 {
			header := objects[i]
			value, ok := header["index"]
			if !ok {
				value = header["indices"]
			}
			switch v := value.(type) {
			case string:
				targets = append(targets, splitNames(v))
			case []any:
				targets = append(targets, toStringSlice(v))
			default:
				targets = append(targets, pathTarget)
			}
		}
		if len(targets) == 0 {
			return [][]string{pathTarget}
		}
		return targets
	default:
		return [][]string{pathTarget}
	}
}

func splitNames(list string) []string {
	var names []string
	for name := range strings.SplitSeq(list, ",") {
		if name != "" {
			names = append(names, name)
		}
	}
	return names
}

// jsonObjects decodes the body's successive JSON values, a value that is no
// object standing as an empty one, up to the first that does not decode.
func jsonObjects(body string) []map[string]any {
	decoder := json.NewDecoder(strings.NewReader(body))
	var objects []map[string]any
	for {
		var v any
		if err := decoder.Decode(&v); err != nil {
			return objects
		}
		object, _ := v.(map[string]any)
		objects = append(objects, object)
	}
}

// ExpandIndices resolves the index expressions a request reads
// (RequestAnalysis.Targets) against what a sync stores (elasticsearch/driver's
// SyncDatabase): its tables are the indices a search's default
// expand_wildcards=open reaches, and its synonyms are their aliases, one per
// index an alias names. It returns the union of the indices each expression
// reads. Within one expression, as Elasticsearch expands it: no name, _all or
// * is every index; a name with a wildcard is the indices it matches and the
// indices of the aliases it matches; an alias is its indices; a name starting
// with - after the first removes the indices it matches from the names
// before it; any other name is kept as written, since it may be an index, an
// alias or a data stream the sync does not store.
func ExpandIndices(targets [][]string, meta *metadata.DatabaseSchemaMetadata) []string {
	var known []string
	aliases := map[string][]string{}
	for _, schema := range meta.GetSchemas() {
		for _, table := range schema.GetTables() {
			known = append(known, table.GetName())
		}
		for _, synonym := range schema.GetSynonyms() {
			aliases[synonym.GetName()] = append(aliases[synonym.GetName()], synonym.GetTargetName())
		}
	}
	if len(targets) == 0 {
		targets = [][]string{nil}
	}
	var out []string
	for _, names := range targets {
		out = append(out, expandTarget(names, known, aliases)...)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

func expandTarget(names, known []string, aliases map[string][]string) []string {
	if len(names) == 0 {
		names = []string{"_all"}
	}
	var out []string
	for i, name := range names {
		switch {
		case name == "_all":
			out = append(out, known...)
		case i > 0 && strings.HasPrefix(name, "-"):
			// Only index names are removed: what an excluded alias names
			// stays, the safer reading for masking.
			pattern := strings.TrimPrefix(name, "-")
			out = slices.DeleteFunc(out, func(n string) bool { return wildcardMatch(pattern, n) })
		case strings.Contains(name, "*"):
			for _, n := range known {
				if wildcardMatch(name, n) {
					out = append(out, n)
				}
			}
			for alias, indices := range aliases {
				if wildcardMatch(name, alias) {
					out = append(out, indices...)
				}
			}
		case aliases[name] != nil:
			out = append(out, aliases[name]...)
		default:
			out = append(out, name)
		}
	}
	return out
}

// wildcardMatch reports whether name matches pattern, where * is any run of
// characters and every other character stands for itself, as in
// Elasticsearch's Regex.simpleMatch.
func wildcardMatch(pattern, name string) bool {
	parts := strings.Split(pattern, "*")
	if len(parts) == 1 {
		return pattern == name
	}
	if !strings.HasPrefix(name, parts[0]) {
		return false
	}
	name = name[len(parts[0]):]
	last := parts[len(parts)-1]
	for _, part := range parts[1 : len(parts)-1] {
		i := strings.Index(name, part)
		if i < 0 {
			return false
		}
		name = name[i+len(part):]
	}
	return strings.HasSuffix(name, last) && len(name) >= len(last)
}

// resolveTables places a request's index expressions (RequestAnalysis.Targets)
// on the tables a sync stores: it returns the tables they read and the names
// it cannot place, both sorted and distinct. A name it cannot place is one
// ExpandIndices keeps as written that is no table and no data stream's backing
// index (an index, alias or data stream created since the sync, a remote or
// date-math name), or a wildcard that may reach hidden indices, which a sync
// does not store: any wildcard when expandsHidden (RequestAnalysis.ExpandsHidden),
// and one starting with ".".
func resolveTables(targets [][]string, expandsHidden bool, meta *metadata.DatabaseSchemaMetadata) (tables, unresolved []string) {
	known := map[string]bool{}
	for _, schema := range meta.GetSchemas() {
		for _, table := range schema.GetTables() {
			known[table.GetName()] = true
		}
	}
	unsynced := meta == nil
	for _, names := range targets {
		if len(names) == 0 && (expandsHidden || unsynced) {
			unresolved = append(unresolved, "_all")
		}
		for i, name := range names {
			if i > 0 && strings.HasPrefix(name, "-") {
				continue
			}
			wildcard := name == "_all" || strings.Contains(name, "*")
			if wildcard && (expandsHidden || unsynced || strings.HasPrefix(name, ".")) {
				unresolved = append(unresolved, name)
			}
		}
	}
	for _, name := range ExpandIndices(targets, meta) {
		if table, ok := indexTable(name, func(name string) bool { return known[name] }); ok {
			tables = append(tables, table)
		} else {
			unresolved = append(unresolved, name)
		}
	}
	slices.Sort(tables)
	slices.Sort(unresolved)
	return slices.Compact(tables), slices.Compact(unresolved)
}

// TableOfIndex returns the one of tables an index name reads: the name itself,
// or the data stream whose backing or failure-store index it is.
func TableOfIndex(index string, tables []string) (string, bool) {
	return indexTable(index, func(name string) bool { return slices.Contains(tables, name) })
}

// indexTable returns the table an index name reads, where known reports
// whether a sync stores a table of that name: the name itself, or the data
// stream whose backing or failure-store index it is.
func indexTable(index string, known func(name string) bool) (string, bool) {
	if known(index) {
		return index, true
	}
	rest, ok := strings.CutPrefix(index, ".ds-")
	if !ok {
		rest, ok = strings.CutPrefix(index, ".fs-")
	}
	if !ok {
		return "", false
	}
	// .ds-<stream>-<yyyy.MM.dd>-<generation>, or .ds-<stream>-<generation>
	// before Elasticsearch 7.11.
	i := strings.LastIndexByte(rest, '-')
	if i < 0 || !isDigits(rest[i+1:]) {
		return "", false
	}
	rest = rest[:i]
	if j := strings.LastIndexByte(rest, '-'); j >= 0 && backingIndexDate.MatchString(rest[j+1:]) && known(rest[:j]) {
		return rest[:j], true
	}
	if known(rest) {
		return rest, true
	}
	return "", false
}

var backingIndexDate = regexp.MustCompile(`^\d{4}\.\d{2}\.\d{2}$`)

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
