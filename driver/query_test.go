package driver

import (
	"errors"
	"testing"

	"github.com/bytebase/omni/analysis"
)

func TestExplainPlanFormat(t *testing.T) {
	text, json, xml := analysis.ExplainFormatText, analysis.ExplainFormatJSON, analysis.ExplainFormatXML
	for _, tc := range []struct {
		format  analysis.ExplainFormat
		formats []analysis.ExplainFormat
		want    analysis.ExplainFormat
	}{
		{analysis.ExplainFormatDefault, []analysis.ExplainFormat{text, json}, text},
		{json, []analysis.ExplainFormat{text, json}, json},
		{xml, []analysis.ExplainFormat{text, json}, text},
		{analysis.ExplainFormatDefault, []analysis.ExplainFormat{json}, json},
		{text, nil, analysis.ExplainFormatDefault},
	} {
		if got := ExplainPlanFormat(tc.format, tc.formats); got != tc.want {
			t.Errorf("ExplainPlanFormat(%v, %v) = %v, want %v", tc.format, tc.formats, got, tc.want)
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
		got := ExplainPlan(&tc.result, analysis.ExplainFormatJSON)
		if (got == nil) != (tc.want == nil) || got != nil && *got != *tc.want {
			t.Errorf("%s: ExplainPlan = %+v, want %+v", tc.name, got, tc.want)
		}
	}
}
