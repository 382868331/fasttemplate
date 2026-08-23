package fasttemplate

import (
	"testing"
	"unicode/utf8"
)

func TestFasttemplateUnicodePreview(t *testing.T) {
	got := fasttemplateUnicodePreview("Go世界",3)
	if !utf8.ValidString(got) || got!="Go世" { t.Fatalf("value=%q valid=%v",got,utf8.ValidString(got)) }
}
