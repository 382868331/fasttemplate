package fasttemplate

import (
	"testing"
	"math"
)

func TestFasttemplateCheckedProduct(t *testing.T) {
	if got,err := fasttemplateCheckedProduct(math.MaxInt64/2+1,2); err==nil || got!=0 { t.Fatalf("got=%d err=%v",got,err) }
}

func TestFasttemplateCheckedProductMultipliesSafeValues(t *testing.T) {
	if got,err := fasttemplateCheckedProduct(12,11); err!=nil || got!=132 { t.Fatalf("got=%d err=%v",got,err) }
}
