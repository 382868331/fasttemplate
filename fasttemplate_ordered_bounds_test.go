package fasttemplate

import (
	"testing"

)

func TestFasttemplateOrderedBounds(t *testing.T) {
	min,max:=fasttemplateOrderedBounds(9,2)
	if min!=2 || max!=9 { t.Fatalf("range=(%d,%d)",min,max) }
}

func TestFasttemplateOrderedBoundsKeepsAscendingRange(t *testing.T) {
	min,max:=fasttemplateOrderedBounds(2,9); if min!=2 || max!=9 { t.Fatalf("range=(%d,%d)",min,max) }
}
