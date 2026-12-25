package catalog

import (
	"fmt"
	"slices"
	"sort"
	"strings"
)

// diffFunctions compares user-defined functions and procedures between two catalogs.
func diffFunctions(from, to *Catalog) []FunctionDiffEntry {
	// Build identity-based maps.
	// Identity: schema + name + formatted input arg types, e.g. "public.myfunc(integer,text)"
	skipFrom, skipTo := diffMemberFilters(from, to)
	fromMap := buildFuncIdentityMap(from, skipFrom)
	toMap := buildFuncIdentityMap(to, skipTo)

	var entries []FunctionDiffEntry

	// Iterate from: key not in to → DiffDrop
	for id, fp := range fromMap {
		if _, ok := toMap[id]; !ok {
			entries = append(entries, FunctionDiffEntry{
				Action:     DiffDrop,
				SchemaName: from.schemas[fp.Schema.OID].Name,
				Name:       fp.Name,
				Identity:   id,
				From:       fp,
			})
		}
	}

	// Iterate to: key not in from → DiffAdd
	for id, tp := range toMap {
		if _, ok := fromMap[id]; !ok {
			entries = append(entries, FunctionDiffEntry{
				Action:     DiffAdd,
				SchemaName: to.schemas[tp.Schema.OID].Name,
				Name:       tp.Name,
				Identity:   id,
				To:         tp,
			})
		}
	}

	// Both exist → compare fields
	for id, fp := range fromMap {
		tp, ok := toMap[id]
		if !ok {
			continue
		}
		if funcChanged(from, to, fp, tp) {
			entries = append(entries, FunctionDiffEntry{
				Action:     DiffModify,
				SchemaName: from.schemas[fp.Schema.OID].Name,
				Name:       fp.Name,
				Identity:   id,
				From:       fp,
				To:         tp,
			})
		}
	}

	// Sort by identity for determinism.
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Identity < entries[j].Identity
	})

	return entries
}

// buildFuncIdentityMap builds a map from identity string to UserProc,
// leaving out those skip names and a type's constructors, which the type's
// CREATE makes.
func buildFuncIdentityMap(c *Catalog, skip func(uint32) bool) map[string]*UserProc {
	m := make(map[string]*UserProc, len(c.userProcs))
	for _, up := range c.userProcs {
		if skip(up.OID) || up.constructorOf != 0 {
			continue
		}
		id := funcIdentity(c, up)
		m[id] = up
	}
	return m
}

// funcIdentity returns the identity string for a function/procedure:
// "schemaname.funcname(type1,type2)"
func funcIdentity(c *Catalog, up *UserProc) string {
	schemaName := c.schemas[up.Schema.OID].Name

	var argStrs []string
	for _, aoid := range up.ArgTypes {
		argStrs = append(argStrs, c.FormatType(aoid, -1))
	}

	return fmt.Sprintf("%s.%s(%s)", schemaName, up.Name, strings.Join(argStrs, ","))
}

// funcChanged returns true if any tracked attribute differs between two UserProcs.
func funcChanged(from, to *Catalog, fp, tp *UserProc) bool {
	if fp.Kind != tp.Kind {
		return true
	}
	if from.procBody(fp) != to.procBody(tp) || fp.HasSqlBody != tp.HasSqlBody {
		return true
	}
	if fp.Volatile != tp.Volatile {
		return true
	}
	if fp.Parallel != tp.Parallel {
		return true
	}
	if fp.IsStrict != tp.IsStrict {
		return true
	}
	if fp.SecDef != tp.SecDef {
		return true
	}
	if fp.LeakProof != tp.LeakProof {
		return true
	}
	if fp.IsWindow != tp.IsWindow {
		return true
	}
	if fp.Cost != tp.Cost {
		return true
	}
	if fp.Rows != tp.Rows {
		return true
	}
	if !slices.Equal(fp.SetConfig, tp.SetConfig) {
		return true
	}
	if fp.Support != tp.Support {
		return true
	}
	if fp.Language != tp.Language {
		return true
	}
	if fp.LinkSymbol != tp.LinkSymbol {
		return true
	}
	if from.FormatType(fp.RetType, -1) != to.FormatType(tp.RetType, -1) {
		return true
	}
	if fp.RetSet != tp.RetSet {
		return true
	}
	if fp.NArgDefaults != tp.NArgDefaults {
		return true
	}
	if !slices.Equal(fp.ArgDefaults, tp.ArgDefaults) {
		return true
	}
	if !slices.Equal(fp.ArgNames, tp.ArgNames) {
		return true
	}
	if !slices.Equal(fp.ArgModes, tp.ArgModes) {
		return true
	}
	if len(fp.AllArgTypes) != len(tp.AllArgTypes) {
		return true
	}
	for i := range fp.AllArgTypes {
		if from.FormatType(fp.AllArgTypes[i], -1) != to.FormatType(tp.AllArgTypes[i], -1) {
			return true
		}
	}
	return false
}
