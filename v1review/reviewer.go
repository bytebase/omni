package v1review

import (
	"context"
	"fmt"
	"sync"
)

// Reviewer is an Engine with its node type hidden, which every engine's
// Engine implements, so Bytebase reaches each engine's rules through one
// interface.
type Reviewer interface {
	// HasRule reports whether the engine has a rule of ruleType.
	HasRule(ruleType string) bool
	// CheckRule runs the rule of req.Type over the statements of script.
	// live is what a rule that reads the database reads; other rules
	// ignore it.
	CheckRule(ctx context.Context, script *Script, req *Request, live *Live) ([]Advice, error)
}

// Script is the statements of one reviewed script, shared by the rules run
// over it so that each engine extracts its nodes once.
type Script struct {
	statements []Statement[any]

	mu    sync.Mutex
	typed any
}

// NewScript returns the Script of statements. A statement whose Node is not
// of the reviewing engine's node type is left out of what its rules see.
func NewScript(statements []Statement[any]) *Script {
	return &Script{statements: statements}
}

type typedScript[N any] struct {
	statements []Statement[N]
	nodes      []N
}

func scriptOf[N any](s *Script) typedScript[N] {
	s.mu.Lock()
	defer s.mu.Unlock()
	if t, ok := s.typed.(typedScript[N]); ok {
		return t
	}
	var t typedScript[N]
	for _, stmt := range s.statements {
		node, ok := stmt.Node.(N)
		if !ok {
			continue
		}
		t.statements = append(t.statements, Statement[N]{Node: node, Text: stmt.Text, BaseLine: stmt.BaseLine, Start: stmt.Start})
		t.nodes = append(t.nodes, node)
	}
	s.typed = t
	return t
}

// HasRule reports whether e has a rule, live or not, of ruleType.
func (e *Engine[N]) HasRule(ruleType string) bool {
	return e.rules[ruleType] != nil || e.liveRules[ruleType] != nil
}

// CheckRule runs e's rule of req.Type, preferring a live rule, over the
// statements of script.
func (e *Engine[N]) CheckRule(ctx context.Context, script *Script, req *Request, live *Live) ([]Advice, error) {
	t := scriptOf[N](script)
	in := &Input[N]{Statements: t.statements, Nodes: t.nodes, Request: *req}
	if rule := e.liveRules[req.Type]; rule != nil {
		return rule(ctx, in, live)
	}
	if rule := e.rules[req.Type]; rule != nil {
		return rule(in)
	}
	return nil, fmt.Errorf("v1review: no rule %s", req.Type)
}
