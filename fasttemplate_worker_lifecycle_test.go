package fasttemplate

import (
	"testing"
	"time"
)

func TestFasttemplateWorkerLifecycle(t *testing.T) {
	stop:=make(chan struct{}); done:=fasttemplateWorkerLifecycle(stop); close(stop)
	select { case <-done: case <-time.After(50*time.Millisecond): t.Fatal("worker did not stop") }
}
