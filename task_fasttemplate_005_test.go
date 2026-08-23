package fasttemplate_test
import("bytes";"errors";"fmt";"io";"reflect";"testing";fasttemplate "github.com/valyala/fasttemplate")
var errWrite=errors.New("write failure")
var _=bytes.MinRead
var _=fmt.Sprint
var _=io.Discard
type failWriter struct{calls int}
func(w *failWriter)Write(p []byte)(int,error){w.calls++;if w.calls==1{return 0,errWrite};return len(p),nil}
func TestTaskFasttemplate005Primary(t *testing.T){
 got:=fasttemplate.ExecuteString("a{{x}}b","{{","}}",map[string]interface{}{"x":nil});err:=error(nil);want:="ab";if !reflect.DeepEqual(got,want) || err!=nil{t.Fatalf("got=%v want=%v err=%v",got,want,err)}
}

func TestTaskFasttemplate005Boundary(t *testing.T){
 got:=fasttemplate.New("{{x}}!","{{","}}").ExecuteString(map[string]interface{}{"x":nil});err:=error(nil);want:="!";if !reflect.DeepEqual(got,want) || err!=nil{t.Fatalf("got=%v want=%v err=%v",got,want,err)}
}
