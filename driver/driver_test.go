package driver

import (
	"context"
	"errors"
	"testing"

	"github.com/bytebase/omni/analysis"
)

type fakeOptions struct{ On bool }

func TestOptionsOf(t *testing.T) {
	if got, err := OptionsOf[fakeOptions](Config{}); err != nil || got.On {
		t.Errorf("OptionsOf(nil) = %v, %v", got, err)
	}
	if got, err := OptionsOf[fakeOptions](Config{Options: fakeOptions{On: true}}); err != nil || !got.On {
		t.Errorf("OptionsOf(own) = %v, %v", got, err)
	}
	for _, other := range []any{&fakeOptions{On: true}, NoOptions{}, "on"} {
		if _, err := OptionsOf[fakeOptions](Config{Options: other}); !errors.Is(err, ErrWrongOptions) {
			t.Errorf("OptionsOf(%T) = %v, want ErrWrongOptions", other, err)
		}
	}
}

type fakeDriver struct{ Driver }

func (*fakeDriver) Ping(context.Context) error { return nil }
func (*fakeDriver) Close() error               { return nil }

func TestNewEngineFailedOpenIsNil(t *testing.T) {
	boom := errors.New("boom")
	engine := NewEngine[NoOptions](func(context.Context, Config) (*fakeDriver, error) { return nil, boom }, func() []analysis.ExplainFormat { return []analysis.ExplainFormat{analysis.ExplainFormatJSON} })
	d, err := engine.Open(context.Background(), Config{})
	if d != nil || !errors.Is(err, boom) {
		t.Errorf("Open = %v, %v; want nil, boom", d, err)
	}
	if got := engine.ExplainFormats(); len(got) != 1 || got[0] != analysis.ExplainFormatJSON {
		t.Errorf("ExplainFormats = %v", got)
	}
}

func TestNewEngineRefusesOtherOptions(t *testing.T) {
	opened := false
	engine := NewEngine[fakeOptions](func(context.Context, Config) (*fakeDriver, error) {
		opened = true
		return &fakeDriver{}, nil
	}, func() []analysis.ExplainFormat { return nil })
	if _, err := engine.Open(context.Background(), Config{Options: NoOptions{}}); !errors.Is(err, ErrWrongOptions) || opened {
		t.Errorf("Open(NoOptions) = %v, opened %v; want ErrWrongOptions before opening", err, opened)
	}
	for _, own := range []any{nil, fakeOptions{On: true}} {
		if _, err := engine.Open(context.Background(), Config{Options: own}); err != nil {
			t.Errorf("Open(%T) = %v", own, err)
		}
	}
}
