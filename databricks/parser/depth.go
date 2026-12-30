package parser

import "github.com/bytebase/omni/databricks/ast"

// maxNestingDepth bounds how deeply the parser may descend into nested
// constructs: expressions, subqueries, relations, grouping elements, data
// types, compound script blocks, and unary/NOT chains.
const maxNestingDepth = 10000

const nestingErrorMessage = "maximum nesting depth exceeded"

// enterNesting is called on entry to recursive productions so that every
// recursion cycle passes through one check. It fails when the statement nests
// deeper than maxNestingDepth; otherwise the caller defers leaveNesting.
func (p *Parser) enterNesting() error {
	if p.depth >= maxNestingDepth {
		return p.errorf(nestingErrorMessage)
	}
	p.depth++
	return nil
}

func (p *Parser) leaveNesting() {
	p.depth--
}

// maxTreeHeight bounds how deep the tree of a query may be. A left-deep chain
// (1 + 1 + ..., SELECT 1 UNION ALL SELECT 1 ..., t JOIN t ...) is parsed by a
// loop, so it never reaches maxNestingDepth, yet each term adds a level to the
// tree, which its consumers walk recursively.
const maxTreeHeight = 100000

// treeTooHigh reports whether the tree of q is more than maxTreeHeight nodes
// deep. No node adds more than 16 levels per byte of its text, so a shorter query
// is not walked. The walk keeps its own stack.
func treeTooHigh(q *ast.Query) bool {
	return q.End-q.Start >= maxTreeHeight/16 && treeHeightExceeds(q, maxTreeHeight)
}

func treeHeightExceeds(root ast.Node, limit int) bool {
	type level struct {
		node  ast.Node
		depth int
	}
	stack := []level{{root, 1}}
	for len(stack) > 0 {
		top := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if top.depth > limit {
			return true
		}
		ast.Inspect(top.node, func(n ast.Node) bool {
			if n == top.node {
				return true
			}
			if n != nil {
				stack = append(stack, level{n, top.depth + 1})
			}
			return false
		})
	}
	return false
}
