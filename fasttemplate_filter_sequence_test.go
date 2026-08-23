package fasttemplate

import (
	"testing"
	"reflect"
)

func TestFasttemplateFilterSequence(t *testing.T) {
	got:=fasttemplateFilterSequence([]int{1,-1,-2,3})
	if !reflect.DeepEqual(got,[]int{1,3}) { t.Fatalf("filtered=%v",got) }
}
