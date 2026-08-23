package fasttemplate

import (
	"testing"

)

func TestFasttemplateOptionalInput(t *testing.T) {
	got := fasttemplateOptionalInput(nil)
	if got == nil || len(got) != 0 { t.Fatalf("nil input returned %#v", got) }
}

func TestFasttemplateOptionalInputCopyIsIndependent(t *testing.T) {
	in := []string{"a", "b"}; got := fasttemplateOptionalInput(&in); got[0] = "changed"
	if in[0] != "a" { t.Fatalf("copy aliases input: %#v", in) }
}
