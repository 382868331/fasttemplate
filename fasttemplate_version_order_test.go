package fasttemplate

import (
	"testing"

)

func TestFasttemplateVersionOrder(t *testing.T) {
	if got:=fasttemplateVersionOrder("1.10","1.9"); got<=0 { t.Fatalf("comparison=%d",got) }
}
