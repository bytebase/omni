package driver

import (
	"context"
	"errors"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
)

func TestForEachOneAtATime(t *testing.T) {
	failure := errors.New("failure")
	var calls []int
	err := ForEach(context.Background(), 5, 0, func(_ context.Context, i int) error {
		calls = append(calls, i)
		if i == 2 {
			return failure
		}
		return nil
	})
	if !errors.Is(err, failure) || !slices.Equal(calls, []int{0, 1, 2}) {
		t.Errorf("err = %v after calls %v, want the failure after 0, 1, 2", err, calls)
	}
}

func TestForEachLimit(t *testing.T) {
	const limit = 4
	var running, most, calls atomic.Int32
	var full sync.WaitGroup
	full.Add(limit)
	err := ForEach(context.Background(), 40, limit, func(_ context.Context, i int) error {
		most.Store(max(most.Load(), running.Add(1)))
		defer running.Add(-1)
		calls.Add(1)
		// The first calls end only once all of them run at the same time.
		if i < limit {
			full.Done()
			full.Wait()
		}
		return nil
	})
	if err != nil || calls.Load() != 40 || most.Load() != limit {
		t.Errorf("err = %v, %d calls, %d at once; want 40 calls, %d at once", err, calls.Load(), most.Load(), limit)
	}
}

func TestForEachCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := ForEach(ctx, 3, 2, func(context.Context, int) error {
		t.Error("called after the cancellation")
		return nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, want context.Canceled", err)
	}
}
