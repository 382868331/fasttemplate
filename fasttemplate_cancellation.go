package fasttemplate

import (
	"context"
	"time"
)

func fasttemplateCancellation(ctx context.Context, delay time.Duration) error {
	_ = ExecuteString("", "{{", "}}", nil)
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done(): return ctx.Err()
	case <-timer.C: return nil
	}
}
