package parser

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bytebase/omni/enginetest/astdump"
)

// TestParseGraphMatch_Accept drives the GPML MATCH expression parser with
// inputs derived from PartiQLParser.g4 (rules gpmlPattern, matchPattern,
// graphPart, node, edge, edgeWSpec, edgeAbbrev, patternQuantifier,
// matchSelector, patternRestrictor, patternPathVariable) and the official
// PartiQL graph-query docs, asserting the pretty-printed AST shape.
//
// The MATCH form is context-sensitive INSIDE parens: (lhs MATCH pattern).
func TestParseGraphMatch_Accept(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		// ---- nodes -------------------------------------------------------
		{
			name:  "single_node_var",
			input: "(g MATCH (a))",
			want:  `{MatchExpr 1-13 :Expr {VarRef 1-2 :Name "g"} :Patterns ({GraphPattern 9-12 :Parts ({NodePattern 9-12 :Variable {VarRef 10-11 :Name "a"}})})}`,
		},
		{
			name:  "empty_node",
			input: "(g MATCH ())",
			want:  `{MatchExpr 1-12 :Expr {VarRef 1-2 :Name "g"} :Patterns ({GraphPattern 9-11 :Parts ({NodePattern 9-11})})}`,
		},
		{
			name:  "node_label_only",
			input: "(g MATCH (:Account))",
			want:  `{MatchExpr 1-20 :Expr {VarRef 1-2 :Name "g"} :Patterns ({GraphPattern 9-19 :Parts ({NodePattern 9-19 :Labels ("Account") :Label {LabelName 11-18 :Name "Account"}})})}`,
		},
		{
			name:  "node_var_label",
			input: "(g MATCH (a:Account))",
			want:  `{MatchExpr 1-21 :Expr {VarRef 1-2 :Name "g"} :Patterns ({GraphPattern 9-20 :Parts ({NodePattern 9-20 :Variable {VarRef 10-11 :Name "a"} :Labels ("Account") :Label {LabelName 12-19 :Name "Account"}})})}`,
		},
		{
			name:  "node_var_where",
			input: "(g MATCH (a WHERE a.owner = 'Bob'))",
			want:  `{MatchExpr 1-35 :Expr {VarRef 1-2 :Name "g"} :Patterns ({GraphPattern 9-34 :Parts ({NodePattern 9-34 :Variable {VarRef 10-11 :Name "a"} :Where {BinaryExpr 18-33 :Op BinOpEq :Left {PathExpr 18-25 :Root {VarRef 18-19 :Name "a"} :Steps ({DotStep 19-25 :Field "owner"})} :Right {StringLit 28-33 :Val "Bob"}}})})}`,
		},
		{
			name:  "node_var_label_where",
			input: "(g MATCH (a:Account WHERE a.balance > 100))",
			want:  `{MatchExpr 1-43 :Expr {VarRef 1-2 :Name "g"} :Patterns ({GraphPattern 9-42 :Parts ({NodePattern 9-42 :Variable {VarRef 10-11 :Name "a"} :Labels ("Account") :Label {LabelName 12-19 :Name "Account"} :Where {BinaryExpr 26-41 :Op BinOpGt :Left {PathExpr 26-35 :Root {VarRef 26-27 :Name "a"} :Steps ({DotStep 27-35 :Field "balance"})} :Right {NumberLit 38-41 :Val "100"}}})})}`,
		},
		// ---- edges: edgeWSpec (with bracket spec) ------------------------
		{
			name:  "edge_right_spec",
			input: "(g MATCH (a)-[e:Knows]->(b))",
			want:  `{MatchExpr 1-28 :Expr {VarRef 1-2 :Name "g"} :Patterns ({GraphPattern 9-27 :Parts ({NodePattern 9-12 :Variable {VarRef 10-11 :Name "a"}} {EdgePattern 12-24 :Direction EdgeDirRight :Variable {VarRef 14-15 :Name "e"} :Labels ("Knows") :Label {LabelName 16-21 :Name "Knows"}} {NodePattern 24-27 :Variable {VarRef 25-26 :Name "b"}})})}`,
		},
		{
			name:  "edge_left_spec",
			input: "(g MATCH (a)<-[e]-(b))",
			want:  `{MatchExpr 1-22 :Expr {VarRef 1-2 :Name "g"} :Patterns ({GraphPattern 9-21 :Parts ({NodePattern 9-12 :Variable {VarRef 10-11 :Name "a"}} {EdgePattern 12-18 :Direction EdgeDirLeft :Variable {VarRef 15-16 :Name "e"}} {NodePattern 18-21 :Variable {VarRef 19-20 :Name "b"}})})}`,
		},
		{
			name:  "edge_undirected_tilde_spec",
			input: "(g MATCH (a)~[e]~(b))",
			want:  `{MatchExpr 1-21 :Expr {VarRef 1-2 :Name "g"} :Patterns ({GraphPattern 9-20 :Parts ({NodePattern 9-12 :Variable {VarRef 10-11 :Name "a"}} {EdgePattern 12-17 :Direction EdgeDirUndirected :Variable {VarRef 14-15 :Name "e"}} {NodePattern 17-20 :Variable {VarRef 18-19 :Name "b"}})})}`,
		},
		{
			name:  "edge_bidirectional_spec",
			input: "(g MATCH (a)<-[e]->(b))",
			want:  `{MatchExpr 1-23 :Expr {VarRef 1-2 :Name "g"} :Patterns ({GraphPattern 9-22 :Parts ({NodePattern 9-12 :Variable {VarRef 10-11 :Name "a"}} {EdgePattern 12-19 :Direction EdgeDirLeftOrRight :Variable {VarRef 15-16 :Name "e"}} {NodePattern 19-22 :Variable {VarRef 20-21 :Name "b"}})})}`,
		},
		{
			name:  "edge_undirected_right_spec",
			input: "(g MATCH (a)~[e]~>(b))",
			want:  `{MatchExpr 1-22 :Expr {VarRef 1-2 :Name "g"} :Patterns ({GraphPattern 9-21 :Parts ({NodePattern 9-12 :Variable {VarRef 10-11 :Name "a"}} {EdgePattern 12-18 :Direction EdgeDirRightOrUndirected :Variable {VarRef 14-15 :Name "e"}} {NodePattern 18-21 :Variable {VarRef 19-20 :Name "b"}})})}`,
		},
		{
			name:  "edge_undirected_left_spec",
			input: "(g MATCH (a)<~[e]~(b))",
			want:  `{MatchExpr 1-22 :Expr {VarRef 1-2 :Name "g"} :Patterns ({GraphPattern 9-21 :Parts ({NodePattern 9-12 :Variable {VarRef 10-11 :Name "a"}} {EdgePattern 12-18 :Direction EdgeDirLeftOrUndirected :Variable {VarRef 15-16 :Name "e"}} {NodePattern 18-21 :Variable {VarRef 19-20 :Name "b"}})})}`,
		},
		{
			name:  "edge_undirected_bidirectional_spec",
			input: "(g MATCH (a)-[e]-(b))",
			want:  `{MatchExpr 1-21 :Expr {VarRef 1-2 :Name "g"} :Patterns ({GraphPattern 9-20 :Parts ({NodePattern 9-12 :Variable {VarRef 10-11 :Name "a"}} {EdgePattern 12-17 :Direction EdgeDirUndirectedBidirectional :Variable {VarRef 14-15 :Name "e"}} {NodePattern 17-20 :Variable {VarRef 18-19 :Name "b"}})})}`,
		},
		{
			name:  "edge_spec_where",
			input: "(g MATCH (a)-[e:Knows WHERE e.since > 2000]->(b))",
			want:  `{MatchExpr 1-49 :Expr {VarRef 1-2 :Name "g"} :Patterns ({GraphPattern 9-48 :Parts ({NodePattern 9-12 :Variable {VarRef 10-11 :Name "a"}} {EdgePattern 12-45 :Direction EdgeDirRight :Variable {VarRef 14-15 :Name "e"} :Labels ("Knows") :Label {LabelName 16-21 :Name "Knows"} :Where {BinaryExpr 28-42 :Op BinOpGt :Left {PathExpr 28-35 :Root {VarRef 28-29 :Name "e"} :Steps ({DotStep 29-35 :Field "since"})} :Right {NumberLit 38-42 :Val "2000"}}} {NodePattern 45-48 :Variable {VarRef 46-47 :Name "b"}})})}`,
		},
		// ---- edges: edgeAbbrev (no bracket spec) -------------------------
		{
			name:  "edge_abbrev_right",
			input: "(g MATCH (a)->(b))",
			want:  `{MatchExpr 1-18 :Expr {VarRef 1-2 :Name "g"} :Patterns ({GraphPattern 9-17 :Parts ({NodePattern 9-12 :Variable {VarRef 10-11 :Name "a"}} {EdgePattern 12-14 :Direction EdgeDirRight} {NodePattern 14-17 :Variable {VarRef 15-16 :Name "b"}})})}`,
		},
		{
			name:  "edge_abbrev_left",
			input: "(g MATCH (a)<-(b))",
			want:  `{MatchExpr 1-18 :Expr {VarRef 1-2 :Name "g"} :Patterns ({GraphPattern 9-17 :Parts ({NodePattern 9-12 :Variable {VarRef 10-11 :Name "a"}} {EdgePattern 12-14 :Direction EdgeDirLeft} {NodePattern 14-17 :Variable {VarRef 15-16 :Name "b"}})})}`,
		},
		{
			name:  "edge_abbrev_undirected_bidirectional",
			input: "(g MATCH (a)-(b))",
			want:  `{MatchExpr 1-17 :Expr {VarRef 1-2 :Name "g"} :Patterns ({GraphPattern 9-16 :Parts ({NodePattern 9-12 :Variable {VarRef 10-11 :Name "a"}} {EdgePattern 12-13 :Direction EdgeDirUndirectedBidirectional} {NodePattern 13-16 :Variable {VarRef 14-15 :Name "b"}})})}`,
		},
		{
			name:  "edge_abbrev_bidirectional",
			input: "(g MATCH (a)<->(b))",
			want:  `{MatchExpr 1-19 :Expr {VarRef 1-2 :Name "g"} :Patterns ({GraphPattern 9-18 :Parts ({NodePattern 9-12 :Variable {VarRef 10-11 :Name "a"}} {EdgePattern 12-15 :Direction EdgeDirLeftOrRight} {NodePattern 15-18 :Variable {VarRef 16-17 :Name "b"}})})}`,
		},
		{
			name:  "edge_abbrev_tilde",
			input: "(g MATCH (a)~(b))",
			want:  `{MatchExpr 1-17 :Expr {VarRef 1-2 :Name "g"} :Patterns ({GraphPattern 9-16 :Parts ({NodePattern 9-12 :Variable {VarRef 10-11 :Name "a"}} {EdgePattern 12-13 :Direction EdgeDirUndirected} {NodePattern 13-16 :Variable {VarRef 14-15 :Name "b"}})})}`,
		},
		{
			name:  "edge_abbrev_tilde_right",
			input: "(g MATCH (a)~>(b))",
			want:  `{MatchExpr 1-18 :Expr {VarRef 1-2 :Name "g"} :Patterns ({GraphPattern 9-17 :Parts ({NodePattern 9-12 :Variable {VarRef 10-11 :Name "a"}} {EdgePattern 12-14 :Direction EdgeDirRightOrUndirected} {NodePattern 14-17 :Variable {VarRef 15-16 :Name "b"}})})}`,
		},
		{
			name:  "edge_abbrev_left_tilde",
			input: "(g MATCH (a)<~(b))",
			want:  `{MatchExpr 1-18 :Expr {VarRef 1-2 :Name "g"} :Patterns ({GraphPattern 9-17 :Parts ({NodePattern 9-12 :Variable {VarRef 10-11 :Name "a"}} {EdgePattern 12-14 :Direction EdgeDirLeftOrUndirected} {NodePattern 14-17 :Variable {VarRef 15-16 :Name "b"}})})}`,
		},
		// ---- quantifiers -------------------------------------------------
		{
			name:  "quantifier_plus",
			input: "(g MATCH (a)-[e]->+(b))",
			want:  `{MatchExpr 1-23 :Expr {VarRef 1-2 :Name "g"} :Patterns ({GraphPattern 9-22 :Parts ({NodePattern 9-12 :Variable {VarRef 10-11 :Name "a"}} {EdgePattern 12-19 :Direction EdgeDirRight :Variable {VarRef 14-15 :Name "e"} :Quantifier {PatternQuantifier 18-19 :Min 1 :Max -1}} {NodePattern 19-22 :Variable {VarRef 20-21 :Name "b"}})})}`,
		},
		{
			name:  "quantifier_star",
			input: "(g MATCH (a)-[e]->*(b))",
			want:  `{MatchExpr 1-23 :Expr {VarRef 1-2 :Name "g"} :Patterns ({GraphPattern 9-22 :Parts ({NodePattern 9-12 :Variable {VarRef 10-11 :Name "a"}} {EdgePattern 12-19 :Direction EdgeDirRight :Variable {VarRef 14-15 :Name "e"} :Quantifier {PatternQuantifier 18-19 :Max -1}} {NodePattern 19-22 :Variable {VarRef 20-21 :Name "b"}})})}`,
		},
		{
			name:  "quantifier_range",
			input: "(g MATCH (a)-[e]->{1,3}(b))",
			want:  `{MatchExpr 1-27 :Expr {VarRef 1-2 :Name "g"} :Patterns ({GraphPattern 9-26 :Parts ({NodePattern 9-12 :Variable {VarRef 10-11 :Name "a"}} {EdgePattern 12-23 :Direction EdgeDirRight :Variable {VarRef 14-15 :Name "e"} :Quantifier {PatternQuantifier 18-23 :Min 1 :Max 3}} {NodePattern 23-26 :Variable {VarRef 24-25 :Name "b"}})})}`,
		},
		{
			name:  "quantifier_range_open",
			input: "(g MATCH (a)-[e]->{2,}(b))",
			want:  `{MatchExpr 1-26 :Expr {VarRef 1-2 :Name "g"} :Patterns ({GraphPattern 9-25 :Parts ({NodePattern 9-12 :Variable {VarRef 10-11 :Name "a"}} {EdgePattern 12-22 :Direction EdgeDirRight :Variable {VarRef 14-15 :Name "e"} :Quantifier {PatternQuantifier 18-22 :Min 2 :Max -1}} {NodePattern 22-25 :Variable {VarRef 23-24 :Name "b"}})})}`,
		},
		{
			name:  "quantifier_abbrev_edge",
			input: "(g MATCH (a)->*(b))",
			want:  `{MatchExpr 1-19 :Expr {VarRef 1-2 :Name "g"} :Patterns ({GraphPattern 9-18 :Parts ({NodePattern 9-12 :Variable {VarRef 10-11 :Name "a"}} {EdgePattern 12-15 :Direction EdgeDirRight :Quantifier {PatternQuantifier 14-15 :Max -1}} {NodePattern 15-18 :Variable {VarRef 16-17 :Name "b"}})})}`,
		},
		// ---- selectors ---------------------------------------------------
		{
			// Bare ANY (no count): K is 0. The printer shows K for every ANY/
			// SHORTEST_K selector (the two kinds with a count slot), so a bare
			// ANY renders `K:0`, distinct from `ANY 3`.
			name:  "selector_any",
			input: "(g MATCH ANY (a)-[e]->(b))",
			want:  `{MatchExpr 1-26 :Expr {VarRef 1-2 :Name "g"} :Patterns ({GraphPattern 13-25 :Selector {PatternSelector 9-12 :Kind SelectorKindAny} :Parts ({NodePattern 13-16 :Variable {VarRef 14-15 :Name "a"}} {EdgePattern 16-22 :Direction EdgeDirRight :Variable {VarRef 18-19 :Name "e"}} {NodePattern 22-25 :Variable {VarRef 23-24 :Name "b"}})})}`,
		},
		{
			// matchSelector#SelectorAny: `ANY k=LITERAL_INTEGER?` — the count k
			// is preserved on PatternSelector.K (Codex finding: it was previously
			// consumed and discarded).
			name:  "selector_any_k",
			input: "(g MATCH ANY 3 (a)-[e]->(b))",
			want:  `{MatchExpr 1-28 :Expr {VarRef 1-2 :Name "g"} :Patterns ({GraphPattern 15-27 :Selector {PatternSelector 9-14 :Kind SelectorKindAny :K 3} :Parts ({NodePattern 15-18 :Variable {VarRef 16-17 :Name "a"}} {EdgePattern 18-24 :Direction EdgeDirRight :Variable {VarRef 20-21 :Name "e"}} {NodePattern 24-27 :Variable {VarRef 25-26 :Name "b"}})})}`,
		},
		{
			name:  "selector_all_shortest",
			input: "(g MATCH ALL SHORTEST (a)-[e]->(b))",
			want:  `{MatchExpr 1-35 :Expr {VarRef 1-2 :Name "g"} :Patterns ({GraphPattern 22-34 :Selector {PatternSelector 9-21 :Kind SelectorKindAllShortest} :Parts ({NodePattern 22-25 :Variable {VarRef 23-24 :Name "a"}} {EdgePattern 25-31 :Direction EdgeDirRight :Variable {VarRef 27-28 :Name "e"}} {NodePattern 31-34 :Variable {VarRef 32-33 :Name "b"}})})}`,
		},
		{
			name:  "selector_any_shortest",
			input: "(g MATCH ANY SHORTEST (a)-[e]->(b))",
			want:  `{MatchExpr 1-35 :Expr {VarRef 1-2 :Name "g"} :Patterns ({GraphPattern 22-34 :Selector {PatternSelector 9-21 :Kind SelectorKindAllShortest} :Parts ({NodePattern 22-25 :Variable {VarRef 23-24 :Name "a"}} {EdgePattern 25-31 :Direction EdgeDirRight :Variable {VarRef 27-28 :Name "e"}} {NodePattern 31-34 :Variable {VarRef 32-33 :Name "b"}})})}`,
		},
		{
			name:  "selector_shortest_k",
			input: "(g MATCH SHORTEST 5 (a)-[e]->(b))",
			want:  `{MatchExpr 1-33 :Expr {VarRef 1-2 :Name "g"} :Patterns ({GraphPattern 20-32 :Selector {PatternSelector 9-19 :Kind SelectorKindShortestK :K 5} :Parts ({NodePattern 20-23 :Variable {VarRef 21-22 :Name "a"}} {EdgePattern 23-29 :Direction EdgeDirRight :Variable {VarRef 25-26 :Name "e"}} {NodePattern 29-32 :Variable {VarRef 30-31 :Name "b"}})})}`,
		},
		{
			name:  "selector_shortest_k_group",
			input: "(g MATCH SHORTEST 2 GROUP (a)-[e]->(b))",
			want:  `{MatchExpr 1-39 :Expr {VarRef 1-2 :Name "g"} :Patterns ({GraphPattern 26-38 :Selector {PatternSelector 9-25 :Kind SelectorKindShortestK :K 2} :Parts ({NodePattern 26-29 :Variable {VarRef 27-28 :Name "a"}} {EdgePattern 29-35 :Direction EdgeDirRight :Variable {VarRef 31-32 :Name "e"}} {NodePattern 35-38 :Variable {VarRef 36-37 :Name "b"}})})}`,
		},
		// ---- restrictors -------------------------------------------------
		{
			name:  "restrictor_trail",
			input: "(g MATCH TRAIL (a)-[e]->(b))",
			want:  `{MatchExpr 1-28 :Expr {VarRef 1-2 :Name "g"} :Patterns ({GraphPattern 9-27 :Restrictor PatternRestrictorTrail :Parts ({NodePattern 15-18 :Variable {VarRef 16-17 :Name "a"}} {EdgePattern 18-24 :Direction EdgeDirRight :Variable {VarRef 20-21 :Name "e"}} {NodePattern 24-27 :Variable {VarRef 25-26 :Name "b"}})})}`,
		},
		{
			name:  "restrictor_acyclic",
			input: "(g MATCH ACYCLIC (a)-[e]->(b))",
			want:  `{MatchExpr 1-30 :Expr {VarRef 1-2 :Name "g"} :Patterns ({GraphPattern 9-29 :Restrictor PatternRestrictorAcyclic :Parts ({NodePattern 17-20 :Variable {VarRef 18-19 :Name "a"}} {EdgePattern 20-26 :Direction EdgeDirRight :Variable {VarRef 22-23 :Name "e"}} {NodePattern 26-29 :Variable {VarRef 27-28 :Name "b"}})})}`,
		},
		{
			name:  "restrictor_simple",
			input: "(g MATCH SIMPLE (a)-[e]->(b))",
			want:  `{MatchExpr 1-29 :Expr {VarRef 1-2 :Name "g"} :Patterns ({GraphPattern 9-28 :Restrictor PatternRestrictorSimple :Parts ({NodePattern 16-19 :Variable {VarRef 17-18 :Name "a"}} {EdgePattern 19-25 :Direction EdgeDirRight :Variable {VarRef 21-22 :Name "e"}} {NodePattern 25-28 :Variable {VarRef 26-27 :Name "b"}})})}`,
		},
		// ---- path variable ----------------------------------------------
		{
			name:  "path_variable",
			input: "(g MATCH p = (a)-[e]->(b))",
			want:  `{MatchExpr 1-26 :Expr {VarRef 1-2 :Name "g"} :Patterns ({GraphPattern 9-25 :Variable {VarRef 9-10 :Name "p"} :Parts ({NodePattern 13-16 :Variable {VarRef 14-15 :Name "a"}} {EdgePattern 16-22 :Direction EdgeDirRight :Variable {VarRef 18-19 :Name "e"}} {NodePattern 22-25 :Variable {VarRef 23-24 :Name "b"}})})}`,
		},
		{
			name:  "path_variable_with_restrictor",
			input: "(g MATCH TRAIL p = (a)-[e]->(b))",
			want:  `{MatchExpr 1-32 :Expr {VarRef 1-2 :Name "g"} :Patterns ({GraphPattern 9-31 :Restrictor PatternRestrictorTrail :Variable {VarRef 15-16 :Name "p"} :Parts ({NodePattern 19-22 :Variable {VarRef 20-21 :Name "a"}} {EdgePattern 22-28 :Direction EdgeDirRight :Variable {VarRef 24-25 :Name "e"}} {NodePattern 28-31 :Variable {VarRef 29-30 :Name "b"}})})}`,
		},
		// ---- multi-hop & comma list -------------------------------------
		{
			name:  "multi_hop",
			input: "(g MATCH (a)-[e1]->(b)-[e2]->(c))",
			want:  `{MatchExpr 1-33 :Expr {VarRef 1-2 :Name "g"} :Patterns ({GraphPattern 9-32 :Parts ({NodePattern 9-12 :Variable {VarRef 10-11 :Name "a"}} {EdgePattern 12-19 :Direction EdgeDirRight :Variable {VarRef 14-16 :Name "e1"}} {NodePattern 19-22 :Variable {VarRef 20-21 :Name "b"}} {EdgePattern 22-29 :Direction EdgeDirRight :Variable {VarRef 24-26 :Name "e2"}} {NodePattern 29-32 :Variable {VarRef 30-31 :Name "c"}})})}`,
		},
		{
			name:  "pattern_list",
			input: "(g MATCH (a)-[e]->(b), (c)-[f]->(d))",
			want:  `{MatchExpr 1-36 :Expr {VarRef 1-2 :Name "g"} :Patterns ({GraphPattern 9-21 :Parts ({NodePattern 9-12 :Variable {VarRef 10-11 :Name "a"}} {EdgePattern 12-18 :Direction EdgeDirRight :Variable {VarRef 14-15 :Name "e"}} {NodePattern 18-21 :Variable {VarRef 19-20 :Name "b"}})} {GraphPattern 23-35 :Parts ({NodePattern 23-26 :Variable {VarRef 24-25 :Name "c"}} {EdgePattern 26-32 :Direction EdgeDirRight :Variable {VarRef 28-29 :Name "f"}} {NodePattern 32-35 :Variable {VarRef 33-34 :Name "d"}})})}`,
		},
		// ---- grouped sub-pattern ----------------------------------------
		{
			name:  "grouped_subpattern_paren",
			input: "(g MATCH (a)((x)-[e]->(y))*(b))",
			want:  `{MatchExpr 1-31 :Expr {VarRef 1-2 :Name "g"} :Patterns ({GraphPattern 9-30 :Parts ({NodePattern 9-12 :Variable {VarRef 10-11 :Name "a"}} {GraphPattern 12-27 :Parts ({NodePattern 13-16 :Variable {VarRef 14-15 :Name "x"}} {EdgePattern 16-22 :Direction EdgeDirRight :Variable {VarRef 18-19 :Name "e"}} {NodePattern 22-25 :Variable {VarRef 23-24 :Name "y"}}) :Quantifier {PatternQuantifier 26-27 :Max -1}} {NodePattern 27-30 :Variable {VarRef 28-29 :Name "b"}})})}`,
		},
		{
			name:  "grouped_subpattern_bracket",
			input: "(g MATCH (a)[(x)-[e]->(y)]+(b))",
			want:  `{MatchExpr 1-31 :Expr {VarRef 1-2 :Name "g"} :Patterns ({GraphPattern 9-30 :Parts ({NodePattern 9-12 :Variable {VarRef 10-11 :Name "a"}} {GraphPattern 12-27 :Parts ({NodePattern 13-16 :Variable {VarRef 14-15 :Name "x"}} {EdgePattern 16-22 :Direction EdgeDirRight :Variable {VarRef 18-19 :Name "e"}} {NodePattern 22-25 :Variable {VarRef 23-24 :Name "y"}}) :Quantifier {PatternQuantifier 26-27 :Min 1 :Max -1}} {NodePattern 27-30 :Variable {VarRef 28-29 :Name "b"}})})}`,
		},
		{
			name:  "grouped_subpattern_where_and_quantifier",
			input: "(g MATCH (a)((x)-[e]->(y) WHERE x.v > 0){2,5}(b))",
			want:  `{MatchExpr 1-49 :Expr {VarRef 1-2 :Name "g"} :Patterns ({GraphPattern 9-48 :Parts ({NodePattern 9-12 :Variable {VarRef 10-11 :Name "a"}} {GraphPattern 12-45 :Parts ({NodePattern 13-16 :Variable {VarRef 14-15 :Name "x"}} {EdgePattern 16-22 :Direction EdgeDirRight :Variable {VarRef 18-19 :Name "e"}} {NodePattern 22-25 :Variable {VarRef 23-24 :Name "y"}}) :Where {BinaryExpr 32-39 :Op BinOpGt :Left {PathExpr 32-35 :Root {VarRef 32-33 :Name "x"} :Steps ({DotStep 33-35 :Field "v"})} :Right {NumberLit 38-39 :Val "0"}} :Quantifier {PatternQuantifier 40-45 :Min 2 :Max 5}} {NodePattern 45-48 :Variable {VarRef 46-47 :Name "b"}})})}`,
		},
		{
			name:  "grouped_subpattern_with_restrictor_and_pathvar",
			input: "(g MATCH (a)(TRAIL q = (x)-[e]->(y))+(b))",
			want:  `{MatchExpr 1-41 :Expr {VarRef 1-2 :Name "g"} :Patterns ({GraphPattern 9-40 :Parts ({NodePattern 9-12 :Variable {VarRef 10-11 :Name "a"}} {GraphPattern 12-37 :Restrictor PatternRestrictorTrail :Variable {VarRef 19-20 :Name "q"} :Parts ({NodePattern 23-26 :Variable {VarRef 24-25 :Name "x"}} {EdgePattern 26-32 :Direction EdgeDirRight :Variable {VarRef 28-29 :Name "e"}} {NodePattern 32-35 :Variable {VarRef 33-34 :Name "y"}}) :Quantifier {PatternQuantifier 36-37 :Min 1 :Max -1}} {NodePattern 37-40 :Variable {VarRef 38-39 :Name "b"}})})}`,
		},
		// ---- lhs is an expression ---------------------------------------
		{
			name:  "lhs_path_expr",
			input: "(mygraph.field MATCH (a))",
			want:  `{MatchExpr 1-25 :Expr {PathExpr 1-14 :Root {VarRef 1-8 :Name "mygraph"} :Steps ({DotStep 8-14 :Field "field"})} :Patterns ({GraphPattern 21-24 :Parts ({NodePattern 21-24 :Variable {VarRef 22-23 :Name "a"}})})}`,
		},
		// ---- quoted label ------------------------------------------------
		{
			name:  "node_quoted_label",
			input: `(g MATCH (a:"Weird Label"))`,
			want:  `{MatchExpr 1-27 :Expr {VarRef 1-2 :Name "g"} :Patterns ({GraphPattern 9-26 :Parts ({NodePattern 9-26 :Variable {VarRef 10-11 :Name "a"} :Labels ("Weird Label") :Label {LabelName 12-25 :Name "Weird Label" :CaseSensitive true}})})}`,
		},
		// ---- ANTLR-permissive forms (graphPart* allows zero parts) -------
		// matchPattern is `restrictor? variable? graphPart*`, so the legacy
		// ANTLR grammar (the antlr_fallback oracle) accepts an empty pattern,
		// a trailing/dangling edge, and a path-variable with no body. These
		// are syntactically valid; any "must have endpoints" rule is a
		// semantic concern, not a parser one. We follow ANTLR and accept.
		{
			name:  "empty_pattern",
			input: "(g MATCH )",
			want:  `{MatchExpr 1-10 :Expr {VarRef 1-2 :Name "g"} :Patterns ({GraphPattern 9-10})}`,
		},
		{
			name:  "trailing_edge",
			input: "(g MATCH (a)-[e]->)",
			want:  `{MatchExpr 1-19 :Expr {VarRef 1-2 :Name "g"} :Patterns ({GraphPattern 9-18 :Parts ({NodePattern 9-12 :Variable {VarRef 10-11 :Name "a"}} {EdgePattern 12-18 :Direction EdgeDirRight :Variable {VarRef 14-15 :Name "e"}})})}`,
		},
		{
			name:  "path_var_empty_body",
			input: "(g MATCH p = )",
			want:  `{MatchExpr 1-14 :Expr {VarRef 1-2 :Name "g"} :Patterns ({GraphPattern 9-10 :Variable {VarRef 9-10 :Name "p"}})}`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := NewParser(tc.input)
			expr, err := p.ParseExpr()
			if err != nil {
				t.Fatalf("parse error for %q: %v", tc.input, err)
			}
			got := astdump.String(expr)
			if got != tc.want {
				t.Errorf("AST mismatch for %q\n got: %s\nwant: %s", tc.input, got, tc.want)
			}
		})
	}
}

// TestParseGraphMatch_Reject feeds malformed MATCH expressions and asserts a
// parse error (NOT a panic, NOT a silent accept). Each case maps to a
// grammar constraint in PartiQLParser.g4.
func TestParseGraphMatch_Reject(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{"node_unclosed", "(g MATCH (a)"},
		{"node_paren_unclosed", "(g MATCH (a -[e]->(b))"},
		{"edge_spec_unclosed", "(g MATCH (a)-[e->(b))"},
		{"quantifier_brace_no_comma", "(g MATCH (a)-[e]->{3}(b))"},
		{"quantifier_brace_no_lower", "(g MATCH (a)-[e]->{,3}(b))"},
		{"quantifier_brace_unclosed", "(g MATCH (a)-[e]->{1,3(b))"},
		{"selector_shortest_no_k", "(g MATCH SHORTEST (a))"},
		{"label_missing_name", "(g MATCH (a:))"},
		{"label_not_identifier", "(g MATCH (a:123))"},
		{"trailing_garbage", "(g MATCH (a) garbage)"},
		{"bad_edge_double_bracket", "(g MATCH (a)-[[e]]->(b))"},
		{"group_subpattern_unclosed", "(g MATCH (a)((x)-[e]->(y)(b))"},
		{"all_without_shortest", "(g MATCH ALL (a))"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := NewParser(tc.input)
			_, err := p.ParseExpr()
			if err == nil {
				t.Fatalf("expected parse error for %q, got nil", tc.input)
			}
			// A deferred-feature stub is NOT an acceptable rejection here:
			// graph MATCH is implemented, so any rejection must be a real
			// syntax error.
			if strings.Contains(err.Error(), "deferred to") {
				t.Fatalf("got deferred-feature stub for %q (graph MATCH must be implemented): %v", tc.input, err)
			}
		})
	}
}

// TestParseGraphMatch_FromClause_Accept exercises the FROM-position graph match
// (tableBaseReference#TableBaseRefMatch, g4:405 — source=exprGraphMatchOne).
// This is the PRIMARY GPML usage. The full statement is parsed so the asserted
// AST shows where the MatchExpr lands in the SelectStmt.From — the whole point
// of these cases is that the match is REALLY CARRIED in the AST (the prior bug
// silently dropped it, yielding From:AliasedSource{Source:nil}), so each `want`
// pins the MatchExpr (and any alias) present under From.
//
// Two source forms both reach a MatchExpr-in-FROM:
//   - unparenthesised:  FROM g MATCH (a)         (exprGraphMatchOne, this fix)
//   - parenthesised:    FROM (g MATCH (a))       (exprGraphMatchMany via parens)
//
// The grammar makes the unparenthesised form a SINGLE pattern: a COMMA after the
// pattern belongs to the FROM tableReference comma-join, not to the pattern
// list, so `FROM g MATCH (a), h` is a cross-join of the match with `h` — covered
// below to lock that boundary in.
func TestParseGraphMatch_FromClause_Accept(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			// Unparenthesised single-node FROM match: the match must be the
			// From source, NOT a nil-source AliasedSource.
			name:  "from_unparenthesised_node",
			input: "SELECT * FROM g MATCH (a)",
			want:  `{SelectStmt 0-25 :Star true :From {MatchExpr 14-25 :Expr {VarRef 14-15 :Name "g"} :Patterns ({GraphPattern 22-25 :Parts ({NodePattern 22-25 :Variable {VarRef 23-24 :Name "a"}})})}}`,
		},
		{
			// Parenthesised FROM match (exprGraphMatchMany shape) — also lands
			// as a real MatchExpr in From, alias-free.
			name:  "from_parenthesised_node",
			input: "SELECT * FROM (g MATCH (a))",
			want:  `{SelectStmt 0-27 :Star true :From {MatchExpr 15-27 :Expr {VarRef 15-16 :Name "g"} :Patterns ({GraphPattern 23-26 :Parts ({NodePattern 23-26 :Variable {VarRef 24-25 :Name "a"}})})}}`,
		},
		{
			name:  "from_unparenthesised_edge",
			input: "SELECT * FROM g MATCH (a)-[e]->(b)",
			want:  `{SelectStmt 0-34 :Star true :From {MatchExpr 14-34 :Expr {VarRef 14-15 :Name "g"} :Patterns ({GraphPattern 22-34 :Parts ({NodePattern 22-25 :Variable {VarRef 23-24 :Name "a"}} {EdgePattern 25-31 :Direction EdgeDirRight :Variable {VarRef 27-28 :Name "e"}} {NodePattern 31-34 :Variable {VarRef 32-33 :Name "b"}})})}}`,
		},
		{
			// AS alias on a FROM match must be preserved around the MatchExpr.
			name:  "from_match_as_alias",
			input: "SELECT * FROM g MATCH (a)-[e]->(b) AS r",
			want:  `{SelectStmt 0-39 :Star true :From {AliasedSource 14-39 :Source {MatchExpr 14-34 :Expr {VarRef 14-15 :Name "g"} :Patterns ({GraphPattern 22-34 :Parts ({NodePattern 22-25 :Variable {VarRef 23-24 :Name "a"}} {EdgePattern 25-31 :Direction EdgeDirRight :Variable {VarRef 27-28 :Name "e"}} {NodePattern 31-34 :Variable {VarRef 32-33 :Name "b"}})})} :As "r"}}`,
		},
		{
			// AS + AT alias chain (TableBaseRefMatch: asIdent? atIdent? byIdent?).
			name:  "from_match_as_at_alias",
			input: "SELECT a FROM g MATCH (x)-[e]->(y) AS r AT pos",
			want:  `{SelectStmt 0-46 :Targets ({TargetEntry 7-8 :Expr {VarRef 7-8 :Name "a"}}) :From {AliasedSource 14-46 :Source {MatchExpr 14-34 :Expr {VarRef 14-15 :Name "g"} :Patterns ({GraphPattern 22-34 :Parts ({NodePattern 22-25 :Variable {VarRef 23-24 :Name "x"}} {EdgePattern 25-31 :Direction EdgeDirRight :Variable {VarRef 27-28 :Name "e"}} {NodePattern 31-34 :Variable {VarRef 32-33 :Name "y"}})})} :As "r" :At "pos"}}`,
		},
		{
			// Selector with a count on an unparenthesised FROM match
			// (exprGraphMatchOne -> gpmlPattern -> matchSelector#SelectorAny);
			// K is preserved.
			name:  "from_match_selector_any_k",
			input: "SELECT * FROM g MATCH ANY 3 (a)-[e]->(b)",
			want:  `{SelectStmt 0-40 :Star true :From {MatchExpr 14-40 :Expr {VarRef 14-15 :Name "g"} :Patterns ({GraphPattern 28-40 :Selector {PatternSelector 22-27 :Kind SelectorKindAny :K 3} :Parts ({NodePattern 28-31 :Variable {VarRef 29-30 :Name "a"}} {EdgePattern 31-37 :Direction EdgeDirRight :Variable {VarRef 33-34 :Name "e"}} {NodePattern 37-40 :Variable {VarRef 38-39 :Name "b"}})})}}`,
		},
		{
			// Boundary: a COMMA after the unparenthesised single pattern is the
			// FROM comma-join, NOT a second pattern. `FROM g MATCH (a), h` ==
			// (g MATCH (a)) CROSS JOIN h.
			name:  "from_match_then_comma_join",
			input: "SELECT * FROM g MATCH (a), h",
			want:  `{SelectStmt 0-28 :Star true :From {JoinExpr 14-28 :Kind JoinKindCross :Left {MatchExpr 14-25 :Expr {VarRef 14-15 :Name "g"} :Patterns ({GraphPattern 22-25 :Parts ({NodePattern 22-25 :Variable {VarRef 23-24 :Name "a"}})})} :Right {VarRef 27-28 :Name "h"}}}`,
		},
		{
			// A path-expression graph source, unparenthesised.
			name:  "from_match_path_source",
			input: "SELECT * FROM mygraph.field MATCH (a)",
			want:  `{SelectStmt 0-37 :Star true :From {MatchExpr 14-37 :Expr {PathExpr 14-27 :Root {VarRef 14-21 :Name "mygraph"} :Steps ({DotStep 21-27 :Field "field"})} :Patterns ({GraphPattern 34-37 :Parts ({NodePattern 34-37 :Variable {VarRef 35-36 :Name "a"}})})}}`,
		},
		{
			// ANTLR-permissive (oracle = antlr_fallback): matchPattern is
			// `restrictor? variable? graphPart*`, so an empty pattern is valid.
			// This is the FROM-position analog of the `empty_pattern` accept
			// case and the documented divergence #3; `FROM g MATCH` is accepted
			// as an empty-pattern match, NOT a syntax error.
			name:  "from_match_empty_pattern",
			input: "SELECT * FROM g MATCH",
			want:  `{SelectStmt 0-21 :Star true :From {MatchExpr 14-21 :Expr {VarRef 14-15 :Name "g"} :Patterns ({GraphPattern 21-21})}}`,
		},
		{
			// The empty-pattern FROM match still accepts an alias chain.
			name:  "from_match_empty_pattern_alias",
			input: "SELECT * FROM g MATCH AS r",
			want:  `{SelectStmt 0-26 :Star true :From {AliasedSource 14-26 :Source {MatchExpr 14-24 :Expr {VarRef 14-15 :Name "g"} :Patterns ({GraphPattern 22-24})} :As "r"}}`,
		},
		{
			// A graph match as the RHS of a join (joinRhs -> tableNonJoin ->
			// tableBaseReference#TableBaseRefMatch): the match lands in
			// JoinExpr.Right.
			name:  "from_match_join_rhs",
			input: "SELECT * FROM t CROSS JOIN g MATCH (a)",
			want:  `{SelectStmt 0-38 :Star true :From {JoinExpr 14-38 :Kind JoinKindCross :Left {VarRef 14-15 :Name "t"} :Right {MatchExpr 27-38 :Expr {VarRef 27-28 :Name "g"} :Patterns ({GraphPattern 35-38 :Parts ({NodePattern 35-38 :Variable {VarRef 36-37 :Name "a"}})})}}}`,
		},
		{
			// The top-level WHERE must NOT be swallowed into the FROM pattern:
			// after the single pattern ends, WHERE is the statement WHERE clause
			// (top-level graphPart parsing stops at WHERE).
			name:  "from_match_then_statement_where",
			input: "SELECT * FROM g MATCH (a)-[e]->(b) WHERE b.x > 1",
			want:  `{SelectStmt 0-48 :Star true :From {MatchExpr 14-34 :Expr {VarRef 14-15 :Name "g"} :Patterns ({GraphPattern 22-34 :Parts ({NodePattern 22-25 :Variable {VarRef 23-24 :Name "a"}} {EdgePattern 25-31 :Direction EdgeDirRight :Variable {VarRef 27-28 :Name "e"}} {NodePattern 31-34 :Variable {VarRef 32-33 :Name "b"}})})} :Where {BinaryExpr 41-48 :Op BinOpGt :Left {PathExpr 41-44 :Root {VarRef 41-42 :Name "b"} :Steps ({DotStep 42-44 :Field "x"})} :Right {NumberLit 47-48 :Val "1"}}}`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := NewParser(tc.input)
			stmts, err := p.parseScript()
			if err != nil {
				t.Fatalf("parse error for %q: %v", tc.input, err)
			}
			if len(stmts.Items) != 1 {
				t.Fatalf("expected 1 statement for %q, got %d", tc.input, len(stmts.Items))
			}
			got := astdump.String(stmts.Items[0])
			if got != tc.want {
				t.Errorf("AST mismatch for %q\n got: %s\nwant: %s", tc.input, got, tc.want)
			}
			// Guard against regressing the silent-drop bug: the rendered AST
			// must contain a MatchExpr and must NOT contain a nil source.
			if !strings.Contains(got, "{MatchExpr") {
				t.Errorf("FROM match dropped from AST for %q: %s", tc.input, got)
			}
			if strings.Contains(got, "{AliasedSource") && !strings.Contains(got, " :Source {MatchExpr") {
				t.Errorf("FROM match produced a nil-source AliasedSource for %q: %s", tc.input, got)
			}
		})
	}
}

// TestParseGraphMatch_FromClause_Reject feeds malformed FROM-position graph
// matches and asserts a real parse error (not a panic, not a silent accept, not
// a deferred-feature stub).
func TestParseGraphMatch_FromClause_Reject(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		// NOTE: `FROM g MATCH` (no graphPart) is NOT here — per the
		// antlr_fallback oracle an empty pattern is accepted (divergence #3);
		// it is covered as an accept case above.
		//
		// A bare alias after a FROM-clause MATCH: TableBaseRefMatch takes
		// AS, AT and BY only (PartiQLParser.g4:483).
		{"from_match_bare_alias", "SELECT * FROM g MATCH (a) x"},
		// Unclosed node in the FROM pattern.
		{"from_match_node_unclosed", "SELECT * FROM g MATCH (a"},
		// Unclosed edge spec.
		{"from_match_edge_spec_unclosed", "SELECT * FROM g MATCH (a)-[e->(b)"},
		// Bad quantifier (single value, no comma) — follows ANTLR {m,n}/{m,}.
		{"from_match_quantifier_no_comma", "SELECT * FROM g MATCH (a)-[e]->{3}(b)"},
		// SHORTEST requires a count.
		{"from_match_shortest_no_k", "SELECT * FROM g MATCH SHORTEST (a)"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := NewParser(tc.input)
			_, err := p.parseScript()
			if err == nil {
				t.Fatalf("expected parse error for %q, got nil", tc.input)
			}
			if strings.Contains(err.Error(), "deferred to") {
				t.Fatalf("got deferred-feature stub for %q (FROM graph MATCH must be implemented): %v", tc.input, err)
			}
		})
	}
}

// TestParseGraphMatch_Goldens iterates every .partiql file under
// testdata/parser-graph/ and compares the parser's pretty-printed AST
// (astdump.String of ParseExpr) against the matching .golden file. These
// durable golden artifacts capture the exact structural shape (nesting,
// grouping, quantifier placement) of representative GPML inputs.
//
// Run with `go test -update -run TestParseGraphMatch_Goldens ./dynamodb/parser/...`
// to regenerate after intentional AST shape changes.
func TestParseGraphMatch_Goldens(t *testing.T) {
	files, err := filepath.Glob("testdata/parser-graph/*.partiql")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("no golden inputs found under testdata/parser-graph/")
	}
	for _, inPath := range files {
		name := strings.TrimSuffix(filepath.Base(inPath), ".partiql")
		t.Run(name, func(t *testing.T) {
			input, err := os.ReadFile(inPath)
			if err != nil {
				t.Fatal(err)
			}
			p := NewParser(strings.TrimRight(string(input), "\n"))
			expr, err := p.ParseExpr()
			if err != nil {
				t.Fatalf("parse error: %v", err)
			}
			got := astdump.String(expr)
			goldenPath := strings.TrimSuffix(inPath, ".partiql") + ".golden"
			if *update {
				if err := os.WriteFile(goldenPath, []byte(got+"\n"), 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(goldenPath)
			if err != nil {
				t.Fatalf("golden file missing: %s (run with -update to create)", goldenPath)
			}
			if got+"\n" != string(want) {
				t.Errorf("AST mismatch\ngot:\n%s\nwant:\n%s", got, string(want))
			}
		})
	}
}

// TestParseGraphMatch_EdgeFirstAndLabels covers a pattern that begins with
// an edge, which graphPart allows in any order (PartiQLParser.g4:381-388),
// and the label expressions of labelSpec (g4:433-452). The reference
// parser's visitor takes both (visitMatchPattern, visitPattern,
// visitLabelSpecOr .. visitLabelPrimaryParen).
func TestParseGraphMatch_EdgeFirstAndLabels(t *testing.T) {
	cases := []struct {
		input string
		want  string
	}{
		{
			"(g MATCH -[e]->(b))",
			`{MatchExpr 1-19 :Expr {VarRef 1-2 :Name "g"} :Patterns ({GraphPattern 9-18 :Parts ({EdgePattern 9-15 :Direction EdgeDirRight :Variable {VarRef 11-12 :Name "e"}} {NodePattern 15-18 :Variable {VarRef 16-17 :Name "b"}})})}`,
		},
		{
			"(g MATCH ~ +)",
			`{MatchExpr 1-13 :Expr {VarRef 1-2 :Name "g"} :Patterns ({GraphPattern 9-12 :Parts ({EdgePattern 9-12 :Direction EdgeDirUndirected :Quantifier {PatternQuantifier 11-12 :Min 1 :Max -1}})})}`,
		},
		{
			"(g MATCH (TRAIL ~))",
			`{MatchExpr 1-19 :Expr {VarRef 1-2 :Name "g"} :Patterns ({GraphPattern 9-18 :Parts ({GraphPattern 9-18 :Restrictor PatternRestrictorTrail :Parts ({EdgePattern 16-17 :Direction EdgeDirUndirected})})})}`,
		},
		{
			"(g MATCH (:a))",
			`{MatchExpr 1-14 :Expr {VarRef 1-2 :Name "g"} :Patterns ({GraphPattern 9-13 :Parts ({NodePattern 9-13 :Labels ("a") :Label {LabelName 11-12 :Name "a"}})})}`,
		},
		{
			"(g MATCH (x:a|b&!c))",
			`{MatchExpr 1-20 :Expr {VarRef 1-2 :Name "g"} :Patterns ({GraphPattern 9-19 :Parts ({NodePattern 9-19 :Variable {VarRef 10-11 :Name "x"} :Label {LabelOr 12-18 :Left {LabelName 12-13 :Name "a"} :Right {LabelAnd 14-18 :Left {LabelName 14-15 :Name "b"} :Right {LabelNot 16-18 :Operand {LabelName 17-18 :Name "c"}}}}})})}`,
		},
		{
			"(g MATCH (:(a|%)&b))",
			`{MatchExpr 1-20 :Expr {VarRef 1-2 :Name "g"} :Patterns ({GraphPattern 9-19 :Parts ({NodePattern 9-19 :Label {LabelAnd 12-18 :Left {LabelOr 12-15 :Left {LabelName 12-13 :Name "a"} :Right {LabelWildcard 14-15}} :Right {LabelName 17-18 :Name "b"}}})})}`,
		},
		{
			"(g MATCH (a)-[e:!x]->(b))",
			`{MatchExpr 1-25 :Expr {VarRef 1-2 :Name "g"} :Patterns ({GraphPattern 9-24 :Parts ({NodePattern 9-12 :Variable {VarRef 10-11 :Name "a"}} {EdgePattern 12-21 :Direction EdgeDirRight :Variable {VarRef 14-15 :Name "e"} :Label {LabelNot 16-18 :Operand {LabelName 17-18 :Name "x"}}} {NodePattern 21-24 :Variable {VarRef 22-23 :Name "b"}})})}`,
		},
	}
	for _, tc := range cases {
		expr, err := NewParser(tc.input).ParseExpr()
		if err != nil {
			t.Errorf("ParseExpr(%q): %v", tc.input, err)
			continue
		}
		if got := astdump.String(expr); got != tc.want {
			t.Errorf("ParseExpr(%q)\ngot:  %s\nwant: %s", tc.input, got, tc.want)
		}
	}
	for _, bad := range []string{
		"(g MATCH (:))",
		"(g MATCH (:a|))",
		"(g MATCH (:!!a))", // BANG takes a labelPrimary
		"(g MATCH (:(a))",
		"(g MATCH (:a &))",
	} {
		if _, err := NewParser(bad).ParseExpr(); err == nil {
			t.Errorf("ParseExpr(%q): want an error", bad)
		}
	}
}
