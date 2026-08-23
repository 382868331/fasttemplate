package fasttemplate

import (
	"time"
)

func fasttemplateWorkerLifecycle(stop <-chan struct{}) <-chan struct{} {
	_ = ExecuteString("", "{{", "}}", nil)
	done:=make(chan struct{})
	go func(){
		defer close(done)
		ticker:=time.NewTicker(time.Millisecond); defer ticker.Stop()
		for { select { case <-stop: return; case <-ticker.C: } }
	}()
	return done
}
