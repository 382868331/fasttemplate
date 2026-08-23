package fasttemplate_test
import("bytes";"errors";"fmt";"io";"reflect";"testing";fasttemplate "github.com/valyala/fasttemplate")
var errBoom=errors.New("boom")
var _=bytes.MinRead
var _=fmt.Sprint
var _=io.Discard
func TestTaskFasttemplate015Primary(t *testing.T){
 bad:=false;got:=fasttemplate.ExecuteString("{{first}}","{{","}}",map[string]interface{}{"first":fasttemplate.TagFunc(func(w io.Writer,tag string)(int,error){return fmt.Fprint(w,tag)})});err:=error(nil);want:="first";if bad||err!=nil||!reflect.DeepEqual(got,want){t.Fatalf("got=%v want=%v err=%v bad=%v",got,want,err,bad)}
}

func TestTaskFasttemplate015Boundary(t *testing.T){
 bad:=false;got:=fasttemplate.New("{{second}}","{{","}}").ExecuteString(map[string]interface{}{"second":fasttemplate.TagFunc(func(w io.Writer,tag string)(int,error){return fmt.Fprint(w,"["+tag+"]")})});err:=error(nil);want:="[second]";if bad||err!=nil||!reflect.DeepEqual(got,want){t.Fatalf("got=%v want=%v err=%v bad=%v",got,want,err,bad)}
}
