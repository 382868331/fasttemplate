package fasttemplate_test
import("bytes";"reflect";"testing";fasttemplate "github.com/valyala/fasttemplate")
func didPanic(f func())(v bool){defer func(){v=recover()!=nil}();f();return}
var _=bytes.MinRead
func TestTaskFasttemplate010Primary(t *testing.T){
 var out bytes.Buffer;got,err:=fasttemplate.New("a{{x}}b","{{","}}").Execute(&out,map[string]interface{}{"x":"XYZ"});want:=int64(5);bad:=false;if bad||err!=nil||!reflect.DeepEqual(got,want){t.Fatalf("got=%v want=%v err=%v",got,want,err)}
}

func TestTaskFasttemplate010Boundary(t *testing.T){
 var out bytes.Buffer;got,err:=fasttemplate.New("{{x}}{{y}}","{{","}}").Execute(&out,map[string]interface{}{"x":"12","y":"345"});want:=int64(5);bad:=false;if bad||err!=nil||!reflect.DeepEqual(got,want){t.Fatalf("got=%v want=%v err=%v",got,want,err)}
}
