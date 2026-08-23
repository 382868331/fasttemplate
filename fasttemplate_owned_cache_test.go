package fasttemplate

import (
	"testing"

)

func TestFasttemplateOwnedCache(t *testing.T){ c:=NEWFasttemplateOwnedCache();in:=[]byte("abc");c.Put("k",in);in[0]='x';if got:=string(c.Get("k"));got!="abc"{t.Fatalf("cached=%q",got)} }
