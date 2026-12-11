package driver

import (
	"errors"
	"testing"
	"time"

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

func TestTimestampInRange(t *testing.T) {
	kiritimati := time.FixedZone("", 14*3600)
	for _, tc := range []struct {
		t    time.Time
		want bool
	}{
		{time.Date(1, 1, 1, 0, 0, 0, 0, time.UTC), true},
		{time.Date(9999, 12, 31, 23, 59, 59, 999999999, time.UTC), true},
		{time.Date(0, 12, 31, 23, 59, 59, 999999999, time.UTC), false},
		{time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC), false},
		// The range bounds the instant, not the wall clock in its zone.
		{time.Date(1, 1, 1, 0, 0, 0, 0, kiritimati), false},
		{time.Date(1, 1, 1, 14, 0, 0, 0, kiritimati), true},
	} {
		if got := TimestampInRange(tc.t); got != tc.want {
			t.Errorf("TimestampInRange(%s) = %v, want %v", tc.t, got, tc.want)
		}
	}
}
