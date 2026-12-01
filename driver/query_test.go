package driver

import (
	"errors"
	"testing"
)

func TestExplainPlanFormat(t *testing.T) {
	for _, tc := range []struct {
		format  string
		formats []string
		want    string
	}{
		{"", []string{"TEXT", "JSON"}, "TEXT"},
		{"JSON", []string{"TEXT", "JSON"}, "JSON"},
		{"json", []string{"TEXT", "JSON"}, "JSON"},
		{"XML", []string{"TEXT", "JSON"}, "TEXT"},
		{"", []string{"JSON"}, "JSON"},
		{"TEXT", nil, ""},
	} {
		if got := ExplainPlanFormat(tc.format, tc.formats); got != tc.want {
			t.Errorf("ExplainPlanFormat(%q, %v) = %q, want %q", tc.format, tc.formats, got, tc.want)
		}
	}
}

func TestExplainPlan(t *testing.T) {
	described := &Plan{Format: "TEXT", Executed: true}
	for _, tc := range []struct {
		name   string
		result Result
		want   *Plan
	}{
		{"labeled in the request's format", Result{}, &Plan{Format: "JSON"}},
		{"described by the driver", Result{Plan: described}, described},
		{"failed", Result{Err: errors.New("boom"), Plan: described}, nil},
		{"cut short", Result{Truncated: true, Plan: described}, nil},
	} {
		got := ExplainPlan(&tc.result, "JSON")
		if (got == nil) != (tc.want == nil) || got != nil && *got != *tc.want {
			t.Errorf("%s: ExplainPlan = %+v, want %+v", tc.name, got, tc.want)
		}
	}
}
