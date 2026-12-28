package driver

import (
	"context"

	"golang.org/x/sync/errgroup"
)

// ForEach calls f for 0 to n-1, at most limit at a time, or one at a time in
// order when limit is less than 2. It is for a sync or dump whose server
// answers about one object per request, so that a request's round trip is not
// paid once per object. After a failure no other call starts, the context of
// those running is canceled, and the first error is returned.
func ForEach(ctx context.Context, n, limit int, f func(ctx context.Context, i int) error) error {
	g, groupCtx := errgroup.WithContext(ctx)
	g.SetLimit(max(limit, 1))
	for i := range n {
		if groupCtx.Err() != nil {
			break
		}
		g.Go(func() error {
			// The call this one waited for may have failed.
			if groupCtx.Err() != nil {
				return nil
			}
			return f(groupCtx, i)
		})
	}
	if err := g.Wait(); err != nil {
		return err
	}
	return ctx.Err()
}
