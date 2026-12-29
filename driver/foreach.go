package driver

import (
	"context"
	"sync"
	"sync/atomic"
)

// ForEach calls f for 0 to n-1, at most limit at a time, or one at a time in
// order when limit is less than 2. It is for a sync or dump whose server
// answers about one object per request, so that a request's round trip is not
// paid once per object. After a failure no other call starts, the context of
// those running is canceled, and the first error is returned.
func ForEach(ctx context.Context, n, limit int, f func(ctx context.Context, i int) error) error {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	var next atomic.Int64
	var workers sync.WaitGroup
	for range min(max(limit, 1), n) {
		workers.Go(func() {
			for ctx.Err() == nil {
				i := int(next.Add(1)) - 1
				if i >= n {
					return
				}
				if err := f(ctx, i); err != nil {
					cancel(err)
				}
			}
		})
	}
	workers.Wait()
	return context.Cause(ctx)
}
