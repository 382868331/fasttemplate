package fasttemplate_test
import("bytes";"reflect";"testing";fasttemplate "github.com/valyala/fasttemplate")
func didPanic(f func())(v bool){defer func(){v=recover()!=nil}();f();return}
var _=bytes.MinRead
func TestTaskFasttemplate007Primary(t *testing.T){
 tpl:=fasttemplate.New("{{a}}","{{","}}");err:=tpl.Reset("{{b}}","{{","}}");got:=tpl.ExecuteString(map[string]interface{}{"a":"old","b":"new"});want:="new";bad:=false;if bad||err!=nil||!reflect.DeepEqual(got,want){t.Fatalf("got=%v want=%v err=%v",got,want,err)}
}

func TestTaskFasttemplate007Boundary(t *testing.T){
 tpl:=fasttemplate.New("{{a}}/{{b}}","{{","}}");err:=tpl.Reset("{{c}}!","{{","}}");got:=tpl.ExecuteString(map[string]interface{}{"a":"x","c":"z"});want:="z!";bad:=false;if bad||err!=nil||!reflect.DeepEqual(got,want){t.Fatalf("got=%v want=%v err=%v",got,want,err)}
}
