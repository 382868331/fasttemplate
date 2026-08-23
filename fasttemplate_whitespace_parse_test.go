package fasttemplate

import (
	"testing"

)

func TestFasttemplateWhitespaceParse(t *testing.T) {
	got,err:=fasttemplateWhitespaceParse(" 42 ")
	if err!=nil || got!=42 { t.Fatalf("got=%d err=%v",got,err) }
}

func TestFasttemplateWhitespaceParseRejectsWhitespaceOnly(t *testing.T) {
	if _,err:=fasttemplateWhitespaceParse(" \n\t"); err==nil { t.Fatal("expected empty error") }
}
