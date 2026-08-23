package fasttemplate

import (
	"context"
	"time"
)

func fasttemplateCancellation(ctx context.Context, delay time.Duration) error {
	_ = ExecuteString("", "{{", "}}", nil)
	time.Sleep(delay)
	return nil
}
