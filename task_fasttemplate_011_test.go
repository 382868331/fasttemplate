package fasttemplate_test
import("bytes";"errors";"fmt";"io";"reflect";"testing";fasttemplate "github.com/valyala/fasttemplate")
var errBoom=errors.New("boom")
var _=bytes.MinRead
var _=fmt.Sprint
var _=io.Discard
func TestTaskFasttemplate011Primary(t *testing.T){
 bad:=false;tpl:=fasttemplate.New("plain text","{{","}}");got:=tpl.ExecuteString(nil);err:=error(nil);want:="plain text";if bad||err!=nil||!reflect.DeepEqual(got,want){t.Fatalf("got=%v want=%v err=%v bad=%v",got,want,err,bad)}
}

func TestTaskFasttemplate011Boundary(t *testing.T){
 bad:=false;tpl:=fasttemplate.New("","{{","}}");got:=tpl.ExecuteString(nil);err:=error(nil);want:="";if bad||err!=nil||!reflect.DeepEqual(got,want){t.Fatalf("got=%v want=%v err=%v bad=%v",got,want,err,bad)}
}
