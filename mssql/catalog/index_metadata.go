package catalog

import (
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

// xmlIndex returns the clauses of an XML index, and nil for any other.
func xmlIndex(index *metadata.IndexMetadata) *metadata.XmlIndexConfig {
	if index == nil || !strings.EqualFold(index.Type, "XML") {
		return nil
	}
	definition := index.GetDefinition()
	if definition == "" {
		if index.GetXmlConfig() == nil {
			return &metadata.XmlIndexConfig{Kind: "PRIMARY"}
		}
		return index.GetXmlConfig()
	}
	if primary, ok := strings.CutPrefix(definition, "USING XML INDEX "); ok {
		primary, kind, _ := strings.Cut(primary, " FOR ")
		return &metadata.XmlIndexConfig{Kind: secondaryXMLKind(kind), PrimaryIndex: primary}
	}
	if clauses, ok := strings.CutPrefix(definition, "SELECTIVE"); ok {
		return &metadata.XmlIndexConfig{Kind: "SELECTIVE", SelectiveClauses: strings.TrimSpace(clauses)}
	}
	return &metadata.XmlIndexConfig{Kind: "PRIMARY"}
}

// secondaryXMLKind is the kind of a secondary XML index FOR kind, PATH when it
// states none.
func secondaryXMLKind(kind string) string {
	if kind == "" {
		return "PATH"
	}
	return strings.ToUpper(kind)
}

func isPrimaryXMLIndex(index *metadata.IndexMetadata) bool {
	config := xmlIndex(index)
	return config != nil && config.PrimaryIndex == ""
}

func isSecondaryXMLIndex(index *metadata.IndexMetadata) bool {
	return xmlIndex(index).GetPrimaryIndex() != ""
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
