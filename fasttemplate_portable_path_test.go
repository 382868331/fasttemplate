package fasttemplate

import (
	"testing"

)

func TestFasttemplatePortablePath(t *testing.T) {
	if got:=fasttemplatePortablePath("api/v1","items"); got!="api/v1/items" { t.Fatalf("path=%q",got) }
}

func TestFasttemplatePortablePathCleansRepeatedSeparators(t *testing.T) {
	if got:=fasttemplatePortablePath("api//v1/","/items"); got!="api/v1/items" { t.Fatalf("path=%q",got) }
}
