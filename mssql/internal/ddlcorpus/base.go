package ddlcorpus

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// baseTables are the tables the catalog views are drawn on, each with the
// columns that tell its rows apart. Only an administrator's connection reads
// them. sysallocunits and the tables of files are left out: they hold where
// pages are.
var baseTables = []struct {
	name string
	key  []string
}{
	{"sysschobjs", fields("id")},
	{"syscolpars", fields("id number colid")},
	{"sysidxstats", fields("id indid")},
	{"sysiscols", fields("idmajor idminor subid")},
	{"sysrowsets", fields("idmajor idminor numpart ownertype")},
	{"sysrscols", fields("rsid rscolid")},
	{"sysobjvalues", fields("valclass objid subobjid valnum")},
	{"sysmultiobjvalues", fields("valclass depid depsubid indepid indepsubid valnum")},
	{"sysscalartypes", fields("id")},
	{"sysclsobjs", fields("class id")},
	{"sysnsobjs", fields("class id")},
	{"syssingleobjrefs", fields("class depid depsubid")},
	{"sysmultiobjrefs", fields("class depid depsubid indepid indepsubid")},
	{"syssoftobjrefs", fields("depclass depid indepclass indepname indepschema number")},
	{"systypedsubobjs", fields("class idmajor subid")},
	{"sysguidrefs", fields("class id subid")},
	{"sysxprops", fields("class id subid name")},
	{"sysowners", fields("id")},
	{"sysprivs", fields("class id subid grantee grantor type")},
	{"sysxmlcomponent", fields("id")},
	{"sysxmlplacement", fields("placingid ordinal")},
	{"sysqnames", fields("nid name")},
	{"sysbinsubobjs", fields("class idmajor subid")},
}

// baseRead reads the base tables: a table and its key, as the row's name, to
// the row.
func (c *session) baseRead(ctx context.Context) (map[string]raw, error) {
	var query strings.Builder
	query.WriteString("SET NOCOUNT ON; SET ROWCOUNT 0;\n")
	for _, t := range baseTables {
		query.WriteString("SELECT x.* FROM sys." + t.name + " x;\n")
	}
	out := map[string]raw{}
	lacks := map[string]bool{}
	ms, err := c.batch(ctx, query.String(), func(set int, cols []string, vals []any) error {
		r := make(raw, len(cols))
		for i, col := range cols {
			r[col] = value(vals[i])
		}
		k := baseTables[set].name
		for _, col := range baseTables[set].key {
			v, ok := r[col]
			if !ok {
				lacks[fmt.Sprintf("%s has no column %s, only %s", baseTables[set].name, col, strings.Join(cols, " "))] = true
			}
			k += " " + col + "=" + v
		}
		// A partition of a columnstore index has several rowsets of a kind.
		first := k
		for n := 2; out[k] != nil; n++ {
			k = fmt.Sprintf("%s nth=%d", first, n)
		}
		out[k] = r
		return nil
	}, 1)
	if err != nil {
		return nil, fmt.Errorf("read the base tables: %w", err)
	}
	for _, m := range ms {
		if m.kind == errorMessage {
			return nil, fmt.Errorf("read the base tables: error %d: %s", m.number, m.text)
		}
	}
	if len(lacks) > 0 {
		return nil, fmt.Errorf("read the base tables: %s", strings.Join(slices.Sorted(maps.Keys(lacks)), "; "))
	}
	return out, nil
}

// baseDelta are the rows of the base tables a statement changed, each with the
// columns that did.
func baseDelta(before, after map[string]raw) []string {
	clip := func(v string) string {
		if len(v) > 80 {
			return v[:80] + "..."
		}
		return strings.ReplaceAll(v, "\n", " ")
	}
	object := func(id string) string {
		for _, m := range []map[string]raw{after, before} {
			if r := m["sysschobjs id="+id]; r != nil {
				return "(" + r["name"] + ")"
			}
		}
		return ""
	}
	name := func(k string) string {
		f := strings.Fields(k)
		for i, p := range f {
			if col, id, _ := strings.Cut(p, "="); slices.Contains(fields("id idmajor objid depid indepid"), col) {
				f[i] += object(id)
			}
		}
		return strings.Join(f, " ")
	}
	var out []string
	for _, k := range slices.Sorted(maps.Keys(before)) {
		a := after[k]
		if a == nil {
			out = append(out, "- "+name(k))
			continue
		}
		var cols []string
		for _, col := range slices.Sorted(maps.Keys(a)) {
			if b := before[k][col]; b != a[col] {
				cols = append(cols, col+": "+clip(b)+" -> "+clip(a[col]))
			}
		}
		if len(cols) > 0 {
			out = append(out, "~ "+name(k)+" | "+strings.Join(cols, " | "))
		}
	}
	for _, k := range slices.Sorted(maps.Keys(after)) {
		if before[k] != nil {
			continue
		}
		var cols []string
		for _, col := range slices.Sorted(maps.Keys(after[k])) {
			cols = append(cols, col+"="+clip(after[k][col]))
		}
		out = append(out, "+ "+name(k)+" | "+strings.Join(cols, " | "))
	}
	return out
}
