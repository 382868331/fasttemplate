package fasttemplate

import (
	"testing"
	"context"
	"time"
)

func TestFasttemplateCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background()); cancel(); start := time.Now()
	err := fasttemplateCancellation(ctx, 200*time.Millisecond)
	if err == nil || time.Since(start) > 100*time.Millisecond { t.Fatalf("err=%v elapsed=%v", err, time.Since(start)) }
}

func TestFasttemplateCancellationAllowsCompletedDelay(t *testing.T) {
	if err := fasttemplateCancellation(context.Background(), time.Millisecond); err != nil { t.Fatal(err) }
}
