package parser

import nodes "github.com/bytebase/omni/oracle/ast"

// Statement is a segment of a script that holds a statement, and the node it
// parses to, nil when it parses to none.
type Statement struct {
	Segment
	Node nodes.Node
}

// ParseScript splits script and parses each segment that holds a statement in
// place, so every Loc and error Position is an offset into script. A SQL*Plus
// command is an error.
func ParseScript(script string) ([]Statement, error) {
	var statements []Statement
	for _, segment := range Split(script) {
		if segment.Empty() {
			continue
		}
		list, err := ParseRange(script, segment.ByteStart, segment.ByteEnd)
		if err != nil {
			return nil, err
		}
		var node nodes.Node
		if len(list.Items) > 0 {
			node = list.Items[0].(*nodes.RawStmt).Stmt
		}
		statements = append(statements, Statement{Segment: segment, Node: node})
	}
	return statements, nil
}
