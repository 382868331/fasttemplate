package fasttemplate

import (
	"testing"

)

func TestFasttemplatePortableInteger(t *testing.T) {
	got,err:=fasttemplatePortableInteger("4294967296")
	if err!=nil || got!=4294967296 { t.Fatalf("got=%d err=%v",got,err) }
}
