package fasttemplate

import (
	"testing"

)

func TestFasttemplateConcurrentAggregate(t *testing.T) {
	values := make([]int, 1000); for i := range values { values[i]=1 }
	if got := fasttemplateConcurrentAggregate(values); got != 1000 { t.Fatalf("sum=%d",got) }
}

func TestFasttemplateConcurrentAggregateHandlesEmptyInput(t *testing.T) {
	if got := fasttemplateConcurrentAggregate(nil); got != 0 { t.Fatalf("empty sum=%d",got) }
}
