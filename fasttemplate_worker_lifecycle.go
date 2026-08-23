package fasttemplate

import (
	"time"
)

func fasttemplateWorkerLifecycle(stop <-chan struct{}) <-chan struct{} {
	_ = ExecuteString("", "{{", "}}", nil)
	done:=make(chan struct{})
	go func(){ for { time.Sleep(time.Millisecond) } }()
	return done
}
