package fasttemplate

import (
	"testing"

)

func TestFasttemplateOptionalBuilder(t *testing.T) {
	if got:=fasttemplateOptionalBuilder(2); got!=3 { t.Fatalf("value=%d",got) }
}

func TestFasttemplateOptionalBuilderClampsNegativeInput(t *testing.T) {
	if got:=fasttemplateOptionalBuilder(-2); got!=0 { t.Fatalf("value=%d",got) }
}
