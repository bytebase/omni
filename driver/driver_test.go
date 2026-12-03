package driver

import (
	"context"
	"errors"
	"testing"
)

func TestTakeParam(t *testing.T) {
	params := map[string]string{"own": "true", "client": "x"}
	cfg := Config{Params: params}
	if value, ok := cfg.TakeParam("own"); !ok || value != "true" {
		t.Fatalf("TakeParam = %q, %v", value, ok)
	}
	if _, ok := cfg.Params["own"]; ok || cfg.Params["client"] != "x" {
		t.Errorf("Params after TakeParam = %v", cfg.Params)
	}
	if len(params) != 2 {
		t.Errorf("TakeParam changed the caller's map: %v", params)
	}
	if _, ok := cfg.TakeParam("absent"); ok {
		t.Error("TakeParam found an absent key")
	}
}

func TestTakeBoolParam(t *testing.T) {
	cfg := Config{Params: map[string]string{"on": "true", "bad": "yes"}}
	if b, err := cfg.TakeBoolParam("on"); err != nil || !b {
		t.Errorf("TakeBoolParam(on) = %v, %v", b, err)
	}
	if b, err := cfg.TakeBoolParam("absent"); err != nil || b {
		t.Errorf("TakeBoolParam(absent) = %v, %v", b, err)
	}
	if _, err := cfg.TakeBoolParam("bad"); err == nil {
		t.Error("TakeBoolParam accepted yes")
	}
}

type fakeDriver struct{}

func (*fakeDriver) Ping(context.Context) error { return nil }
func (*fakeDriver) Close() error               { return nil }

func TestNewEngineFailedOpenIsNil(t *testing.T) {
	boom := errors.New("boom")
	engine := NewEngine(func(context.Context, Config) (*fakeDriver, error) { return nil, boom }, func() []string { return []string{"JSON"} })
	d, err := engine.Open(context.Background(), Config{})
	if d != nil || !errors.Is(err, boom) {
		t.Errorf("Open = %v, %v; want nil, boom", d, err)
	}
	if got := engine.ExplainFormats(); len(got) != 1 || got[0] != "JSON" {
		t.Errorf("ExplainFormats = %v", got)
	}
}
