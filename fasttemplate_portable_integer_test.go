package fasttemplate

import (
	"testing"

)

func TestFasttemplatePortableInteger(t *testing.T) {
	got,err:=fasttemplatePortableInteger("4294967296")
	if err!=nil || got!=4294967296 { t.Fatalf("got=%d err=%v",got,err) }
}

func TestFasttemplatePortableIntegerRejectsInvalidText(t *testing.T) {
	if _,err:=fasttemplatePortableInteger("4x"); err==nil { t.Fatal("expected parse error") }
}
