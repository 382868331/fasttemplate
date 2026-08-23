package fasttemplate

import (
	"testing"

)

func TestFasttemplateConcurrentAggregate(t *testing.T) {
	values := make([]int, 1000); for i := range values { values[i]=1 }
	if got := fasttemplateConcurrentAggregate(values); got != 1000 { t.Fatalf("sum=%d",got) }
}
