package completion

import (
	"context"
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/trino/catalog"
)

// Complete offers the completions at the caret, the request's databases being
// Trino catalogs. All known catalog names are registered cheaply so
// catalog-level completion lists them, while full metadata is loaded only for
// the default catalog and any catalog referenced in the statement at the caret.
func (engine) Complete(ctx context.Context, request analysis.CompletionRequest, script string, caretLine, caretOffset int) []analysis.Candidate {
	bytePos := analysis.CaretOffset(script, caretLine, caretOffset)
	cat := buildSessionCatalog(ctx, request, statementScopeAtCaret(script, bytePos))
	return Complete(script, bytePos, cat)
}

// CatalogNeeded reports whether the current completion statement needs this
// catalog's full schema/table/column metadata loaded: true for the session
// default catalog and for any catalog whose name appears in lowerStmt.
func CatalogNeeded(normName, defaultCatalog, lowerStmt string) bool {
	if normName == "" {
		return false
	}
	if defaultCatalog != "" && normName == defaultCatalog {
		return true
	}
	// A catalog name containing a double quote is escaped as "" inside a quoted
	// reference, so its normalized form may not appear verbatim in lowerStmt;
	// load it unconditionally rather than dropping completion.
	if strings.Contains(normName, `"`) {
		return true
	}
	return strings.Contains(lowerStmt, strings.ToLower(normName))
}

func statementScopeAtCaret(statement string, bytePos int) string {
	bytePos = max(0, min(bytePos, len(statement)))
	segs := statementSegments(statement)
	if len(segs) == 0 {
		return statement
	}
	for _, s := range segs {
		if bytePos >= s.ByteStart && bytePos <= s.ByteEnd {
			return s.Text
		}
	}
	// Caret sits outside all non-empty statements (e.g., after a trailing ';'):
	// avoid pulling catalog references from earlier statements.
	return ""
}

func buildSessionCatalog(ctx context.Context, request analysis.CompletionRequest, statement string) *catalog.Catalog {
	load, list := request.Catalog.MetadataLoader(), request.Catalog.ListDatabaseNames
	if load == nil && list == nil {
		return nil
	}

	var names []string
	if list != nil {
		if listed, err := list(ctx); err == nil {
			names = listed
		}
	}
	if len(names) == 0 && (request.DefaultDatabase == "" || load == nil) {
		return nil
	}

	lowerStmt := strings.ToLower(statement)
	defaultCat := catalog.Normalize(request.DefaultDatabase)

	cat := catalog.New()
	attemptedDefault := false
	for _, name := range names {
		norm := catalog.Normalize(name)
		cat.EnsureCatalog(norm)
		if !CatalogNeeded(norm, defaultCat, lowerStmt) {
			continue
		}
		if norm == defaultCat {
			attemptedDefault = true
		}
		if load == nil {
			continue
		}
		meta, err := load(ctx, name)
		if err != nil || meta == nil {
			continue
		}
		cat.LoadMetadata(meta)
	}

	if !attemptedDefault && request.DefaultDatabase != "" {
		cat.EnsureCatalog(defaultCat)
		if load != nil {
			if meta, err := load(ctx, request.DefaultDatabase); err == nil && meta != nil {
				cat.LoadMetadata(meta)
			}
		}
	}

	if request.DefaultDatabase != "" {
		cat.SetCurrentCatalog(defaultCat)
	}
	if request.DefaultSchema != "" {
		cat.SetCurrentSchema(catalog.Normalize(request.DefaultSchema))
	}
	return cat
}
