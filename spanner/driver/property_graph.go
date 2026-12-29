package driver

import (
	"context"
	"encoding/json"
	"fmt"

	metadatapb "github.com/bytebase/omni/metadata"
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
		schema := b.schema(row[0])
		schema.PropertyGraphs = append(schema.PropertyGraphs, &metadatapb.PropertyGraphMetadata{
			Name:  row[1],
			Nodes: graphElements(graph.NodeTables, properties),
			Edges: graphElements(graph.EdgeTables, properties),
		})
	}
	return nil
}

func graphElements(elements []graphElement, properties map[string]map[string]bool) []*metadatapb.GraphElementMetadata {
	var converted []*metadatapb.GraphElementMetadata
	for _, element := range elements {
		c := &metadatapb.GraphElementMetadata{
			Name:              element.Name,
			Schema:            element.BaseSchemaName,
			Table:             element.BaseTableName,
			KeyColumns:        element.KeyColumns,
			DynamicLabel:      element.DynamicLabelExpr,
			DynamicProperties: element.DynamicPropertyExpr,
			Source:            element.SourceNodeTable.metadata(),
			Destination:       element.DestinationNodeTable.metadata(),
		}
		for _, name := range element.LabelNames {
			label := &metadatapb.GraphLabelMetadata{Name: name}
			for _, property := range element.PropertyDefinitions {
				if properties[name][property.PropertyDeclarationName] {
					label.Properties = append(label.Properties, &metadatapb.GraphPropertyMetadata{Name: property.PropertyDeclarationName, Expression: property.ValueExpressionSQL})
				}
			}
			c.Labels = append(c.Labels, label)
		}
		converted = append(converted, c)
	}
	return converted
}

func (r *graphNodeReference) metadata() *metadatapb.GraphNodeReferenceMetadata {
	if r == nil {
		return nil
	}
	return &metadatapb.GraphNodeReferenceMetadata{Node: r.NodeTableName, Columns: r.EdgeTableColumns, NodeColumns: r.NodeTableColumns}
}
