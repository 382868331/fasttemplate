package fasttemplate

import (
	"testing"
	"bytes"
	"io"
)

type chunkFasttemplateCompleteRead struct{ data []byte }
func (r *chunkFasttemplateCompleteRead) Read(p []byte)(int,error){ if len(r.data)==0{return 0,io.EOF}; n:=1;if len(p)<n{n=len(p)};copy(p,r.data[:n]);r.data=r.data[n:];return n,nil }
func TestFasttemplateCompleteRead(t *testing.T){ got,err:=fasttemplateCompleteRead(&chunkFasttemplateCompleteRead{data:[]byte("abcd")},4);if err!=nil||string(got)!="abcd"{t.Fatalf("got=%q err=%v",got,err)} }

func TestFasttemplateCompleteReadReportsTruncatedInput(t *testing.T) {
	if _,err:=fasttemplateCompleteRead(bytes.NewBufferString("ab"),4); err==nil { t.Fatal("expected short read error") }
}
