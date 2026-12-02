package analysis

import (
	"strings"

	"github.com/bytebase/omni/mongo/ast"
)

// shapePreservingStages lists pipeline stages that keep each field where the
// collection holds it. A stage that may write a field computed from the
// document is shape-preserving only while it does not (derivesField);
// $geoNear always writes the distance from the document's location.
var shapePreservingStages = map[string]bool{
	"$match":           true,
	"$sort":            true,
	"$limit":           true,
	"$skip":            true,
	"$sample":          true,
	"$addFields":       true,
	"$set":             true,
	"$unset":           true,
	"$setWindowFields": true,
	"$fill":            true,
	"$redact":          true,
	"$unwind":          true,
}

// analyzePipelineInto populates a with pipeline information derived from args.
func analyzePipelineInto(args []ast.Node, a *StatementAnalysis) {
	if len(args) == 0 {
		a.ShapePreserving = true
		return
	}

	fields := make(map[string]struct{})

	arr, ok := args[0].(*ast.Array)
	if !ok {
		a.UnsupportedStage = "unknown"
		return
	}

	a.ShapePreserving = true

	for _, elem := range arr.Elements {
		doc, ok := elem.(*ast.Document)
		if !ok || len(doc.Pairs) != 1 {
			if a.ShapePreserving {
				a.UnsupportedStage = "unknown"
				a.ShapePreserving = false
			}
			a.PipelineStages = append(a.PipelineStages, "unknown")
			continue
		}

		stageName := doc.Pairs[0].Key
		a.PipelineStages = append(a.PipelineStages, stageName)

		if !a.ShapePreserving {
			continue
		}

		if shapePreservingStages[stageName] && !derivesField(stageName, doc.Pairs[0].Value) {
			if stageName == "$match" {
				stageVal := doc.Pairs[0].Value
				if matchDoc, ok := stageVal.(*ast.Document); ok {
					collectFromDocument(matchDoc, "", fields)
				}
			}
			continue
		}

		if stageName == "$lookup" {
			join, unsupported := extractLookup(doc.Pairs[0].Value)
			if unsupported {
				a.UnsupportedStage = "$lookup"
				a.ShapePreserving = false
				continue
			}
			if join != nil {
				a.Joins = append(a.Joins, *join)
			}
			continue
		}

		if stageName == "$graphLookup" {
			join := extractGraphLookup(doc.Pairs[0].Value)
			if join != nil {
				a.Joins = append(a.Joins, *join)
			}
			continue
		}

		// Not shape-preserving and not a join stage. Keep scanning the
		// remaining elements so PipelineStages records the full pipeline.
		a.UnsupportedStage = stageName
		a.ShapePreserving = false
	}

	if len(fields) > 0 {
		a.PredicateFields = sortedKeys(fields)
	}
}

// extractLookup extracts join info from a $lookup stage value.
// Returns (nil, true) if a pipeline-form lookup is detected (unsupported).
// Returns (*JoinInfo, false) if from+as are found.
func extractLookup(node ast.Node) (*JoinInfo, bool) {
	doc, ok := node.(*ast.Document)
	if !ok {
		return nil, false
	}

	var from, as string
	for _, kv := range doc.Pairs {
		switch kv.Key {
		case "pipeline":
			return nil, true
		case "from":
			if s, ok := kv.Value.(*ast.StringLiteral); ok {
				from = s.Value
			}
		case "as":
			if s, ok := kv.Value.(*ast.StringLiteral); ok {
				as = s.Value
			}
		}
	}

	if from != "" && as != "" {
		return &JoinInfo{Collection: from, AsField: as}, false
	}
	return nil, false
}

// extractGraphLookup extracts join info from a $graphLookup stage value.
func extractGraphLookup(node ast.Node) *JoinInfo {
	doc, ok := node.(*ast.Document)
	if !ok {
		return nil
	}

	var from, as string
	for _, kv := range doc.Pairs {
		switch kv.Key {
		case "from":
			if s, ok := kv.Value.(*ast.StringLiteral); ok {
				from = s.Value
			}
		case "as":
			if s, ok := kv.Value.(*ast.StringLiteral); ok {
				as = s.Value
			}
		}
	}

	if from != "" && as != "" {
		return &JoinInfo{Collection: from, AsField: as}
	}
	return nil
}

// derivesField reports whether a shape-preserving stage writes a field
// computed from the document, whose source masking cannot tell.
func derivesField(stage string, spec ast.Node) bool {
	switch stage {
	case "$addFields", "$set":
		return readsDocument(spec)
	case "$setWindowFields", "$fill":
		doc, ok := spec.(*ast.Document)
		return !ok || readsDocument(field(doc, "output"))
	}
	return false
}

// scoreMetadata names the $meta keywords that return a score rather than a
// value of the document, such as "indexKey" does.
var scoreMetadata = map[string]bool{
	"textScore":         true,
	"searchScore":       true,
	"vectorSearchScore": true,
	"score":             true,
}

// readsDocument reports whether an expression may read the document it is
// evaluated on: through a field path or variable, a string starting with
// "$", $getField, which names a field without one, or $meta other than a
// score. $literal and $const hold constants, and a projection's $elemMatch
// holds a query selecting an array element. A value it cannot read, such as a
// helper that parses text, counts as reading it.
func readsDocument(node ast.Node) bool {
	switch n := node.(type) {
	case nil, *ast.NumberLiteral, *ast.BoolLiteral, *ast.NullLiteral, *ast.RegexLiteral, *ast.Identifier:
		return false
	case *ast.StringLiteral:
		return strings.HasPrefix(n.Value, "$")
	case *ast.Document:
		for _, kv := range n.Pairs {
			switch kv.Key {
			case "$literal", "$const", "$elemMatch":
				continue
			case "$getField":
				return true
			case "$meta":
				if keyword, ok := kv.Value.(*ast.StringLiteral); !ok || !scoreMetadata[keyword.Value] {
					return true
				}
				continue
			}
			if readsDocument(kv.Value) {
				return true
			}
		}
		return false
	case *ast.Array:
		for _, element := range n.Elements {
			if readsDocument(element) {
				return true
			}
		}
		return false
	case *ast.HelperCall:
		if strings.HasPrefix(n.Name, "EJSON.") && n.Name != "EJSON.stringify" {
			return true
		}
		for _, arg := range n.Args {
			if readsDocument(arg) {
				return true
			}
		}
		return false
	}
	return true
}
