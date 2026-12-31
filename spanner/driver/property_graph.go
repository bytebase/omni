package driver

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	metadatapb "github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/spanner/deparse"
)

// propertyGraph is PROPERTY_GRAPH_METADATA_JSON, as the reference documents it:
// https://cloud.google.com/spanner/docs/information-schema#property-graphs
type propertyGraph struct {
	NodeTables []graphElement `json:"nodeTables"`
	EdgeTables []graphElement `json:"edgeTables"`
	Labels     []struct {
		Name                     string   `json:"name"`
		PropertyDeclarationNames []string `json:"propertyDeclarationNames"`
	} `json:"labels"`
}

type graphElement struct {
	Name                string   `json:"name"`
	BaseSchemaName      string   `json:"baseSchemaName"`
	BaseTableName       string   `json:"baseTableName"`
	KeyColumns          []string `json:"keyColumns"`
	LabelNames          []string `json:"labelNames"`
	PropertyDefinitions []struct {
		PropertyDeclarationName string `json:"propertyDeclarationName"`
		ValueExpressionSQL      string `json:"valueExpressionSql"`
	} `json:"propertyDefinitions"`
	DynamicLabelExpr     string              `json:"dynamicLabelExpr"`
	DynamicPropertyExpr  string              `json:"dynamicPropertyExpr"`
	SourceNodeTable      *graphNodeReference `json:"sourceNodeTable"`
	DestinationNodeTable *graphNodeReference `json:"destinationNodeTable"`
}

type graphNodeReference struct {
	NodeTableName    string   `json:"nodeTableName"`
	EdgeTableColumns []string `json:"edgeTableColumns"`
	NodeTableColumns []string `json:"nodeTableColumns"`
}

func (b *builder) readPropertyGraphs(ctx context.Context) error {
	rows, err := b.read(ctx, "PROPERTY_GRAPHS", 2, "PROPERTY_GRAPH_SCHEMA", "PROPERTY_GRAPH_NAME", "PROPERTY_GRAPH_METADATA_JSON")
	if err != nil {
		return err
	}
	for _, row := range rows {
		var graph propertyGraph
		if err := json.Unmarshal([]byte(row[2]), &graph); err != nil {
			return fmt.Errorf("failed to read property graph %s: %w", row[1], err)
		}
		// The properties of a label, which the server lists in no order.
		properties := make(map[string]map[string]bool)
		for _, label := range graph.Labels {
			properties[label.Name] = make(map[string]bool)
			for _, name := range label.PropertyDeclarationNames {
				properties[label.Name][name] = true
			}
		}
		clauses := []string{graphTables("NODE", graph.NodeTables, properties)}
		if len(graph.EdgeTables) > 0 {
			clauses = append(clauses, graphTables("EDGE", graph.EdgeTables, properties))
		}
		b.addObject(row[0], &metadatapb.ObjectMetadata{Type: deparse.PropertyGraph, Name: row[1], Clauses: clauses})
	}
	return nil
}

// graphTables renders the NODE TABLES or EDGE TABLES of a property graph.
func graphTables(kind string, elements []graphElement, properties map[string]map[string]bool) string {
	tables := make([]string, 0, len(elements))
	for _, element := range elements {
		var b strings.Builder
		b.WriteString("\n    " + deparse.Path(element.BaseSchemaName, element.BaseTableName))
		if element.Name != element.BaseTableName {
			b.WriteString(" AS " + deparse.QuoteIdentifier(element.Name))
		}
		b.WriteString(" KEY (" + deparse.NameList(element.KeyColumns) + ")")
		b.WriteString(element.SourceNodeTable.clause("SOURCE"))
		b.WriteString(element.DestinationNodeTable.clause("DESTINATION"))
		for _, label := range element.LabelNames {
			b.WriteString(" LABEL " + deparse.QuoteIdentifier(label))
			var stated []string
			for _, property := range element.PropertyDefinitions {
				if !properties[label][property.PropertyDeclarationName] {
					continue
				}
				name, value := deparse.QuoteIdentifier(property.PropertyDeclarationName), property.ValueExpressionSQL
				if value != name {
					value += " AS " + name
				}
				stated = append(stated, value)
			}
			if len(stated) == 0 {
				b.WriteString(" NO PROPERTIES")
			} else {
				b.WriteString(" PROPERTIES (" + strings.Join(stated, ", ") + ")")
			}
		}
		if element.DynamicLabelExpr != "" {
			b.WriteString(" DYNAMIC LABEL (" + element.DynamicLabelExpr + ")")
		}
		if element.DynamicPropertyExpr != "" {
			b.WriteString(" DYNAMIC PROPERTIES (" + element.DynamicPropertyExpr + ")")
		}
		tables = append(tables, b.String())
	}
	return kind + " TABLES (" + strings.Join(tables, ",") + ")"
}

// clause renders the nodes an edge starts or ends at, and nothing for a node.
func (r *graphNodeReference) clause(end string) string {
	if r == nil {
		return ""
	}
	return " " + end + " KEY (" + deparse.NameList(r.EdgeTableColumns) + ") REFERENCES " + deparse.QuoteIdentifier(r.NodeTableName) + " (" + deparse.NameList(r.NodeTableColumns) + ")"
}
