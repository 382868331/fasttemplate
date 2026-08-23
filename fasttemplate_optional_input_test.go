package fasttemplate

import (
	"testing"

)

func TestFasttemplateOptionalInput(t *testing.T) {
	got := fasttemplateOptionalInput(nil)
	if got == nil || len(got) != 0 { t.Fatalf("nil input returned %#v", got) }
}
