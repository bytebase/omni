package catalog

import "sort"

// diffPackages compares the packages of two catalogs, keyed by (database,
// name). A package changes when its specification or body is added, dropped,
// or differs by packagePartChanged.
func diffPackages(from, to *Catalog) []PackageDiffEntry {
	fromMap, toMap := packageEntries(from), packageEntries(to)
	var result []PackageDiffEntry
	for key, fp := range fromMap {
		if _, ok := toMap[key]; !ok {
			result = append(result, PackageDiffEntry{Action: DiffDrop, Database: fp.Database.Name, Name: fp.Name, From: fp})
		}
	}
	for key, tp := range toMap {
		fp, ok := fromMap[key]
		switch {
		case !ok:
			result = append(result, PackageDiffEntry{Action: DiffAdd, Database: tp.Database.Name, Name: tp.Name, To: tp})
		case packagePartChanged(fp.Spec, tp.Spec) || packagePartChanged(fp.Body, tp.Body):
			result = append(result, PackageDiffEntry{Action: DiffModify, Database: tp.Database.Name, Name: tp.Name, From: fp, To: tp})
		}
	}
	sort.Slice(result, func(i, j int) bool {
		if a, b := toLower(result[i].Database), toLower(result[j].Database); a != b {
			return a < b
		}
		return toLower(result[i].Name) < toLower(result[j].Name)
	})
	return result
}

// packageEntries indexes every package of the catalog by lower-cased
// "database\x00name".
func packageEntries(c *Catalog) map[string]*Package {
	m := make(map[string]*Package)
	if c == nil {
		return m
	}
	for _, db := range c.Databases() {
		for _, p := range db.Packages {
			if p != nil {
				m[toLower(db.Name)+"\x00"+toLower(p.Name)] = p
			}
		}
	}
	return m
}

// packagePartChanged reports whether a specification or body was added,
// dropped, rewritten, or created under another sql_mode where both sides know
// theirs: the mode decides how the text reads.
func packagePartChanged(a, b *PackagePart) bool {
	if a == nil || b == nil {
		return a != b
	}
	return a.Definition != b.Definition || (a.HasSessionContext && b.HasSessionContext && !sameSQLMode(a.SQLMode, b.SQLMode))
}
