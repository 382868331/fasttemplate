package fasttemplate_test
import("bytes";"reflect";"testing";fasttemplate "github.com/valyala/fasttemplate")
func didPanic(f func())(v bool){defer func(){v=recover()!=nil}();f();return}
var _=bytes.MinRead
func TestTaskFasttemplate006Primary(t *testing.T){
 _,parseErr:=fasttemplate.NewTemplate("a{{x","{{","}}");got:=parseErr!=nil;err:=error(nil);want:=true;bad:=false;if bad||err!=nil||!reflect.DeepEqual(got,want){t.Fatalf("got=%v want=%v err=%v",got,want,err)}
}

func TestTaskFasttemplate006Boundary(t *testing.T){
 _,parseErr:=fasttemplate.NewTemplate("{{x}} tail {{y","{{","}}");got:=parseErr!=nil;err:=error(nil);want:=true;bad:=false;if bad||err!=nil||!reflect.DeepEqual(got,want){t.Fatalf("got=%v want=%v err=%v",got,want,err)}
}
