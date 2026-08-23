package fasttemplate

import (
	"testing"
	"unicode/utf8"
)

func TestFasttemplateUnicodePreview(t *testing.T) {
	got := fasttemplateUnicodePreview("Go世界",3)
	if !utf8.ValidString(got) || got!="Go世" { t.Fatalf("value=%q valid=%v",got,utf8.ValidString(got)) }
}

func TestFasttemplateUnicodePreviewKeepsShortText(t *testing.T) {
	if got:=fasttemplateUnicodePreview("世界",5); got!="世界" { t.Fatalf("value=%q",got) }
}
