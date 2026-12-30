package completion

import (
	"context"
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/databricks/parser"
	metadatapb "github.com/bytebase/omni/metadata"
)

// maxCatalogLoads bounds how many catalogs besides the current one a completion
// loads for the names qualified by them.
const maxCatalogLoads = 3

// catalog reads the synced metadata of the request, loading each Unity Catalog
// catalog the first time a name needs it. Unity Catalog compares names without
// regard to case. A nil *catalog holds nothing.
type catalog struct {
	ctx           context.Context
	request       analysis.CompletionRequest
	defaultSchema string
	loaded        map[string]*metadatapb.DatabaseSchemaMetadata // by lower-case name, nil when missing
	others        int                                           // the catalogs loaded besides the current one
	names         []string
	listed        bool
}

// relation is a table or a view with the columns synced of it.
type relation struct {
	schema, name string
	kind         analysis.CandidateType
	comment      string
	columns      []*metadatapb.ColumnMetadata
}

func newCatalog(ctx context.Context, request analysis.CompletionRequest) *catalog {
	c := &catalog{ctx: ctx, request: request, defaultSchema: request.DefaultSchema, loaded: map[string]*metadatapb.DatabaseSchemaMetadata{}}
	if c.defaultSchema == "" {
		c.defaultSchema = "default"
	}
	return c
}

// catalogNames returns the names of the instance's catalogs.
func (c *catalog) catalogNames() []string {
	if !c.listed && c.request.Catalog.ListDatabaseNames != nil {
		// A listing that fails leaves the names out: completion offers what it can.
		c.names, _ = c.request.Catalog.ListDatabaseNames(c.ctx)
	}
	c.listed = true
	return c.names
}

// metadata returns the metadata of the catalog called name.
func (c *catalog) metadata(name string) *metadatapb.DatabaseSchemaMetadata {
	load := c.request.Catalog.MetadataLoader()
	if load == nil || name == "" {
		return nil
	}
	key := strings.ToLower(name)
	if meta, ok := c.loaded[key]; ok {
		return meta
	}
	if strings.EqualFold(name, c.request.DefaultDatabase) {
		name = c.request.DefaultDatabase
	} else {
		if c.others++; c.others > maxCatalogLoads {
			return nil
		}
		// The instance may spell the name otherwise than the statement does.
		known := false
		for _, n := range c.catalogNames() {
			if strings.EqualFold(n, name) {
				name, known = n, true
			}
		}
		if !known && len(c.names) > 0 {
			c.loaded[key] = nil
			return nil
		}
	}
	meta, err := load(c.ctx, name)
	if err != nil {
		meta = nil // as a catalog that is not synced
	}
	c.loaded[key] = meta
	return meta
}

// schemas returns the schemas of the catalog called name.
func (c *catalog) schemas(name string) []*metadatapb.SchemaMetadata {
	return c.metadata(name).GetSchemas()
}

// schemaAt returns the schema a qualifier names: the default one, one of the
// default catalog, or catalog.schema.
func (c *catalog) schemaAt(qualifier []string) *metadatapb.SchemaMetadata {
	database, name := c.request.DefaultDatabase, c.defaultSchema
	switch len(qualifier) {
	case 0:
	case 1:
		name = qualifier[0]
	case 2:
		database, name = qualifier[0], qualifier[1]
	default:
		return nil
	}
	for _, s := range c.schemas(database) {
		if strings.EqualFold(s.GetName(), name) {
			return s
		}
	}
	return nil
}

// full returns a name of one to three parts with the catalog and schema it is
// resolved in.
func (c *catalog) full(parts []string) []string {
	switch len(parts) {
	case 1:
		return []string{c.request.DefaultDatabase, c.defaultSchema, parts[0]}
	case 2:
		return []string{c.request.DefaultDatabase, parts[0], parts[1]}
	}
	return parts
}

// relationAt returns the relation a name of one to three parts names.
func (c *catalog) relationAt(parts []string) *relation {
	if len(parts) == 0 {
		return nil
	}
	for _, r := range relationsOf(c.schemaAt(parts[:len(parts)-1])) {
		if strings.EqualFold(r.name, parts[len(parts)-1]) {
			return r
		}
	}
	return nil
}

func relationsOf(s *metadatapb.SchemaMetadata) []*relation {
	var out []*relation
	add := func(name string, kind analysis.CandidateType, comment string, columns []*metadatapb.ColumnMetadata) {
		out = append(out, &relation{schema: s.GetName(), name: name, kind: kind, comment: comment, columns: columns})
	}
	for _, t := range s.GetTables() {
		add(t.GetName(), analysis.CandidateTable, t.GetComment(), t.GetColumns())
	}
	for _, t := range s.GetExternalTables() {
		add(t.GetName(), analysis.CandidateTable, "", t.GetColumns())
	}
	for _, v := range s.GetViews() {
		add(v.GetName(), analysis.CandidateView, v.GetComment(), v.GetColumns())
	}
	for _, v := range s.GetMaterializedViews() {
		add(v.GetName(), analysis.CandidateMaterializedView, v.GetComment(), v.GetColumns())
	}
	return out
}

// returnsTable reports whether a function's definition says RETURNS TABLE, the
// functions a FROM clause calls. An unreadable definition is a scalar's.
func returnsTable(f *metadatapb.FunctionMetadata) bool {
	toks, _ := parser.Tokenize(f.GetDefinition())
	for i := 1; i < len(toks); i++ {
		if strings.EqualFold(toks[i-1].Text, "RETURNS") {
			return toks[i].Kind == parser.KwTable
		}
	}
	return false
}
