package fasttemplate_test
import("bytes";"reflect";"testing";fasttemplate "github.com/valyala/fasttemplate")
func didPanic(f func())(v bool){defer func(){v=recover()!=nil}();f();return}
var _=bytes.MinRead
func TestTaskFasttemplate009Primary(t *testing.T){
 tpl:=fasttemplate.New("a{{x}}b{{y}}c","{{","}}");got:=tpl.ExecuteString(map[string]interface{}{"x":"1","y":"2"});err:=error(nil);want:="a1b2c";bad:=false;if bad||err!=nil||!reflect.DeepEqual(got,want){t.Fatalf("got=%v want=%v err=%v",got,want,err)}
}

func TestTaskFasttemplate009Boundary(t *testing.T){
 tpl:=fasttemplate.New("{{x}}/{{x}}","{{","}}");got:=tpl.ExecuteString(map[string]interface{}{"x":"v"});err:=error(nil);want:="v/v";bad:=false;if bad||err!=nil||!reflect.DeepEqual(got,want){t.Fatalf("got=%v want=%v err=%v",got,want,err)}
}
