package fasttemplate

import (
	"testing"
	"time"
)

func TestFasttemplateWorkerLifecycle(t *testing.T) {
	stop:=make(chan struct{}); done:=fasttemplateWorkerLifecycle(stop); close(stop)
	select { case <-done: case <-time.After(50*time.Millisecond): t.Fatal("worker did not stop") }
}

func TestFasttemplateWorkerLifecycleStopsOnlyAfterSignal(t *testing.T) {
	stop:=make(chan struct{}); done:=fasttemplateWorkerLifecycle(stop)
	select { case <-done: t.Fatal("stopped early"); case <-time.After(2*time.Millisecond): }; close(stop); <-done
}
