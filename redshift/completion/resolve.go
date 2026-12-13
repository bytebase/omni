package completion

import (
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/redshift/ast"
	"github.com/bytebase/omni/redshift/catalog"
	"github.com/bytebase/omni/redshift/parser"
)

func resolve(cs *parser.CandidateSet, cat *catalog.Catalog, sql string, cursorOffset int) []analysis.Candidate {
	if cs == nil {
		return nil
	}
	var result []analysis.Candidate

	// Token candidates -> keywords
	for _, tok := range cs.Tokens {
		name := parser.TokenName(tok)
		if name == "" {
			continue
		}
		result = append(result, analysis.Candidate{Text: name, Type: analysis.CandidateKeyword})
	}

	// Words are clause text no keyword names, such as PARTITIONED BY.
	for _, word := range cs.Words {
		result = append(result, analysis.Candidate{Text: word, Type: analysis.CandidateKeyword})
	}

	// Rule candidates -> catalog objects and statement-local scopes (CTEs/aliases).
	for _, rc := range cs.Rules {
		result = append(result, resolveRule(rc.Rule, cat, sql, cursorOffset)...)
	}

	return dedup(result)
}

func resolveRule(rule string, cat *catalog.Catalog, sql string, offset int) []analysis.Candidate {
	switch rule {
	case "columnref":
		return resolveColumns(cat, sql, offset)
	case "relation_expr", "qualified_name":
		return resolveRelations(cat, sql, offset)
	case "func_name":
		return resolveFunctions(cat)
	case "any_name":
		// any_name appears in contexts like COMMENT ON COLUMN schema.table.col
		// where the name could be a column, table, or schema. Resolve all.
		var result []analysis.Candidate
		result = append(result, resolveColumns(cat, sql, offset)...)
		result = append(result, resolveRelations(cat, sql, offset)...)
		return result
	}
	return nil
}

func resolveRelations(cat *catalog.Catalog, sql string, offset int) []analysis.Candidate {
	if schema := qualifierBeforeCursor(sql, offset); schema != "" {
		if cat == nil {
			return nil
		}
		return resolveRelationsInSchema(cat, schema)
	}

	var result []analysis.Candidate
	if cat != nil {
		for _, s := range cat.UserSchemas() {
			result = append(result, analysis.Candidate{Text: s.Name, Type: analysis.CandidateSchema})
			result = append(result, relationCandidatesForSchema(s)...)
		}
		// Include CTE names from the query as table candidates.
		refs := extractTableRefs(sql, offset)
		for _, ref := range refs {
			if ref.Schema == "" && cat.GetRelation("", ref.Table) == nil {
				// This ref is not a real table — likely a CTE.
				result = append(result, analysis.Candidate{Text: ref.Table, Type: analysis.CandidateTable})
			}
		}
	}
	if ctx := parser.CollectCompletion(sql, offset); ctx != nil {
		for _, cte := range ctx.CTEs {
			if cte.Name != "" && (cat == nil || cat.GetRelation("", cte.Name) == nil) {
				result = append(result, analysis.Candidate{Text: cte.Name, Type: analysis.CandidateTable})
			}
		}
	}
	return result
}

func resolveRelationsInSchema(cat *catalog.Catalog, schemaName string) []analysis.Candidate {
	for _, s := range cat.UserSchemas() {
		if strings.EqualFold(s.Name, schemaName) {
			return relationCandidatesForSchema(s)
		}
	}
	return nil
}

func relationCandidatesForSchema(s *catalog.Schema) []analysis.Candidate {
	var result []analysis.Candidate
	for name, rel := range s.Relations {
		ct := analysis.CandidateTable
		switch rel.RelKind {
		case 'v':
			ct = analysis.CandidateView
		case 'm':
			ct = analysis.CandidateMaterializedView
		}
		result = append(result, analysis.Candidate{Text: name, Type: ct})
	}
	for name := range s.Sequences {
		result = append(result, analysis.Candidate{Text: name, Type: analysis.CandidateSequence})
	}
	return result
}

func qualifierBeforeCursor(sql string, offset int) string {
	if offset < 0 {
		offset = 0
	}
	if offset > len(sql) {
		offset = len(sql)
	}
	if offset == 0 || sql[offset-1] != '.' {
		return ""
	}
	i := offset - 1
	for i > 0 {
		c := sql[i-1]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') ||
			(c >= '0' && c <= '9') || c == '_' {
			i--
			continue
		}
		break
	}
	return sql[i : offset-1]
}

func resolveColumns(cat *catalog.Catalog, sql string, offset int) []analysis.Candidate {
	var result []analysis.Candidate
	if cat != nil {
		refs := extractTableRefs(sql, offset)
		for _, ref := range refs {
			rel := cat.GetRelation(ref.Schema, ref.Table)
			if rel == nil {
				continue
			}
			for _, col := range rel.Columns {
				result = append(result, analysis.Candidate{Text: col.Name, Type: analysis.CandidateColumn})
			}
		}
	}
	result = append(result, resolveVirtualColumns(sql, offset)...)
	return result
}

func resolveVirtualColumns(sql string, offset int) []analysis.Candidate {
	ctx := parser.CollectCompletion(sql, offset)
	if ctx == nil || ctx.Scope == nil {
		return nil
	}

	var result []analysis.Candidate
	for _, ref := range ctx.Scope.References {
		result = append(result, columnCandidates(ref.AliasColumns)...)
		result = append(result, columnCandidates(syntaxOutputColumns(sql, ref))...)
	}
	return result
}

func columnCandidates(cols []string) []analysis.Candidate {
	result := make([]analysis.Candidate, 0, len(cols))
	for _, col := range cols {
		result = append(result, analysis.Candidate{Text: col, Type: analysis.CandidateColumn})
	}
	return result
}

func syntaxOutputColumns(sql string, ref parser.RangeReference) []string {
	if len(ref.AliasColumns) > 0 {
		return nil
	}
	if ref.Kind != parser.RangeReferenceSubquery && ref.Kind != parser.RangeReferenceCTE {
		return nil
	}
	if ref.BodyLoc.Start < 0 || ref.BodyLoc.End <= ref.BodyLoc.Start || ref.BodyLoc.End > len(sql) {
		return nil
	}

	list, err := parser.Parse(sql[ref.BodyLoc.Start:ref.BodyLoc.End])
	if err != nil || list == nil || len(list.Items) == 0 {
		return nil
	}
	raw, ok := list.Items[0].(*ast.RawStmt)
	if !ok {
		return nil
	}
	stmt, ok := raw.Stmt.(*ast.SelectStmt)
	if !ok || stmt.TargetList == nil {
		return nil
	}

	var result []string
	for _, item := range stmt.TargetList.Items {
		target, ok := item.(*ast.ResTarget)
		if !ok {
			continue
		}
		if target.Name != "" {
			result = append(result, target.Name)
			continue
		}
		if col := columnRefOutputName(target.Val); col != "" {
			result = append(result, col)
		}
	}
	return result
}

func columnRefOutputName(n ast.Node) string {
	ref, ok := n.(*ast.ColumnRef)
	if !ok || ref.Fields == nil || len(ref.Fields.Items) == 0 {
		return ""
	}
	last := ref.Fields.Items[len(ref.Fields.Items)-1]
	name, ok := last.(*ast.String)
	if !ok {
		return ""
	}
	return name.Str
}

func resolveFunctions(cat *catalog.Catalog) []analysis.Candidate {
	if cat == nil {
		return nil
	}
	names := cat.AllProcNames()
	result := make([]analysis.Candidate, 0, len(names))
	for _, name := range names {
		result = append(result, analysis.Candidate{Text: name, Type: analysis.CandidateFunction})
	}
	return result
}

func dedup(cs []analysis.Candidate) []analysis.Candidate {
	type key struct {
		text string
		typ  analysis.CandidateType
	}
	seen := make(map[key]bool, len(cs))
	result := make([]analysis.Candidate, 0, len(cs))
	for _, c := range cs {
		k := key{strings.ToLower(c.Text), c.Type}
		if seen[k] {
			continue
		}
		seen[k] = true
		result = append(result, c)
	}
	return result
}
