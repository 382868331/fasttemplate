package fasttemplate

import (
	"testing"

)

func TestFasttemplateWhitespaceParse(t *testing.T) {
	got,err:=fasttemplateWhitespaceParse(" 42 ")
	if err!=nil || got!=42 { t.Fatalf("got=%d err=%v",got,err) }
}
