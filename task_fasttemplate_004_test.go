package fasttemplate_test
import("bytes";"errors";"fmt";"io";"reflect";"testing";fasttemplate "github.com/valyala/fasttemplate")
var errWrite=errors.New("write failure")
var _=bytes.MinRead
var _=fmt.Sprint
var _=io.Discard
type failWriter struct{calls int}
func(w *failWriter)Write(p []byte)(int,error){w.calls++;if w.calls==1{return 0,errWrite};return len(p),nil}
func TestTaskFasttemplate004Primary(t *testing.T){
 var out bytes.Buffer;_,err:=fasttemplate.ExecuteStd("a{{missing}}b","{{","}}",&out,map[string]interface{}{});got:=out.String();want:="a{{missing}}b";if !reflect.DeepEqual(got,want) || err!=nil{t.Fatalf("got=%v want=%v err=%v",got,want,err)}
}

func TestTaskFasttemplate004Boundary(t *testing.T){
 got:=fasttemplate.ExecuteStringStd("{{known}}/{{unknown}}","{{","}}",map[string]interface{}{"known":"yes"});err:=error(nil);want:="yes/{{unknown}}";if !reflect.DeepEqual(got,want) || err!=nil{t.Fatalf("got=%v want=%v err=%v",got,want,err)}
}
