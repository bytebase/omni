package catalog

import (
	"cmp"
	"strings"

	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/mssql/ast"
)

// An older sync stored an index's included columns, predicate and XML clauses
// as one string in definition, such as "INCLUDE:a\x00b WHERE ([c]>(0))".

// includedColumns returns the columns an index stores beside its key.
func includedColumns(index *metadata.IndexMetadata) []string {
	definition := index.GetDefinition()
	if definition == "" {
		return index.GetStoringColumns()
	}
	_, after, ok := strings.Cut(definition, "INCLUDE:")
	if !ok {
		return nil
	}
	after, _, _ = strings.Cut(after, " WHERE ")
	var columns []string
	for _, column := range strings.Split(after, "\x00") {
		if column = strings.TrimSpace(column); column != "" {
			columns = append(columns, column)
		}
	}
	return columns
}

// indexPredicate returns the predicate of a filtered index.
func indexPredicate(index *metadata.IndexMetadata) string {
	definition := strings.TrimSpace(index.GetDefinition())
	if definition == "" {
		return index.GetPredicate()
	}
	upper := strings.ToUpper(definition)
	if strings.HasPrefix(upper, "WHERE ") {
		return strings.TrimSpace(definition[len("WHERE "):])
	}
	if i := strings.Index(upper, " WHERE "); i != -1 {
		return strings.TrimSpace(definition[i+len(" WHERE "):])
	}
	return ""
}

// XMLIndexClause returns the clause of a secondary XML index on primary, of
// kind PATH when it states none. The kind of one on a selective index is the
// name of its path, as (p).
func XMLIndexClause(primary, kind string) string {
	kind = cmp.Or(kind, "PATH")
	if path, ok := strings.CutPrefix(kind, "("); ok {
		kind = "(" + quote(strings.TrimSuffix(path, ")")) + ")"
	} else {
		kind = strings.ToUpper(kind)
	}
	return "USING XML INDEX " + quote(primary) + " FOR " + kind
}

// xmlIndexClauses returns the clauses of an XML index: none of a primary one,
// XMLIndexClause of a secondary one, and the namespaces and paths of a
// selective one.
func xmlIndexClauses(index *metadata.IndexMetadata) []string {
	definition := index.GetDefinition()
	if definition == "" {
		return index.GetClauses()
	}
	if primary, ok := strings.CutPrefix(definition, "USING XML INDEX "); ok {
		primary, kind, _ := strings.Cut(primary, " FOR ")
		return []string{XMLIndexClause(primary, kind)}
	}
	if clauses, ok := strings.CutPrefix(definition, "SELECTIVE"); ok {
		return []string{strings.TrimSpace(clauses)}
	}
	return nil
}

// xmlIndexStatement returns the CREATE of an XML index, with each clause after
// separator.
func xmlIndexStatement(schemaName, tableName string, index *metadata.IndexMetadata, separator string) string {
	column := ""
	if len(index.Expressions) > 0 {
		column = quote(index.Expressions[0])
	}
	clauses := xmlIndexClauses(index)
	kind := "SELECTIVE "
	switch {
	case len(clauses) == 0:
		kind = "PRIMARY "
	case isSecondaryXMLIndex(index):
		kind = ""
	}
	statement := "CREATE " + kind + "XML INDEX " + quote(index.Name) + " ON " + quote(schemaName) + "." + quote(tableName) + " (" + column + ")"
	parts := append([]string{statement}, clauses...)
	if with := indexWithClause(index); with != "" {
		parts = append(parts, strings.TrimSpace(with))
	}
	return strings.Join(parts, separator)
}

func isXMLIndex(index *metadata.IndexMetadata) bool {
	return strings.EqualFold(index.GetType(), "XML")
}

func isPrimaryXMLIndex(index *metadata.IndexMetadata) bool {
	return isXMLIndex(index) && !isSecondaryXMLIndex(index)
}

func isSecondaryXMLIndex(index *metadata.IndexMetadata) bool {
	clauses := xmlIndexClauses(index)
	return isXMLIndex(index) && len(clauses) > 0 && strings.HasPrefix(clauses[0], "USING XML INDEX ")
}

// isSecondaryXMLIndexOf reports whether index is a secondary XML index on the
// one named primary.
func isSecondaryXMLIndexOf(index *metadata.IndexMetadata, primary string) bool {
	if !isSecondaryXMLIndex(index) {
		return false
	}
	clause, prefix := xmlIndexClauses(index)[0], "USING XML INDEX "+quote(primary)+" FOR "
	return len(clause) > len(prefix) && strings.EqualFold(clause[:len(prefix)], prefix)
}

// setIndexClauses sets the INCLUDE and WHERE clauses of an index.
func setIndexClauses(index *metadata.IndexMetadata, includeCols *ast.List, whereClause ast.ExprNode, source string) {
	if includeCols != nil {
		for _, item := range includeCols.Items {
			switch column := item.(type) {
			case *ast.IndexColumn:
				index.StoringColumns = append(index.StoringColumns, column.Name)
			case *ast.String:
				index.StoringColumns = append(index.StoringColumns, column.Str)
			}
		}
	}
	if whereClause != nil {
		index.Predicate = strings.TrimSpace(nodeText(whereClause, source))
	}
}
