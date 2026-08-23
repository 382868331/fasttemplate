package fasttemplate_test
import("bytes";"reflect";"testing";fasttemplate "github.com/valyala/fasttemplate")
func didPanic(f func())(v bool){defer func(){v=recover()!=nil}();f();return}
var _=bytes.MinRead
func TestTaskFasttemplate008Primary(t *testing.T){
 got:=didPanic(func(){fasttemplate.New("a{{x","{{","}}")});err:=error(nil);want:=true;bad:=false;if bad||err!=nil||!reflect.DeepEqual(got,want){t.Fatalf("got=%v want=%v err=%v",got,want,err)}
}

func TestTaskFasttemplate008Boundary(t *testing.T){
 got:=didPanic(func(){fasttemplate.New("{{x}}/{{y","{{","}}")});err:=error(nil);want:=true;bad:=false;if bad||err!=nil||!reflect.DeepEqual(got,want){t.Fatalf("got=%v want=%v err=%v",got,want,err)}
}
