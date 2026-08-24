package fasttemplate_test
import("bytes";"errors";"fmt";"io";"reflect";"testing";fasttemplate "github.com/valyala/fasttemplate")
var errBoom=errors.New("boom")
var _=bytes.MinRead
var _=fmt.Sprint
var _=io.Discard
func TestTaskFasttemplate019Primary(t *testing.T){
 bad:=false;got,callErr:=fasttemplate.ExecuteFuncStringWithErr("a{{x}}b","{{","}}",func(w io.Writer,tag string)(int,error){fmt.Fprint(w,"partial");return 7,errBoom});err:=error(nil);want:="";bad=callErr!=errBoom;if bad||err!=nil||!reflect.DeepEqual(got,want){t.Fatalf("got=%v want=%v err=%v bad=%v",got,want,err,bad)}
}

func TestTaskFasttemplate019Boundary(t *testing.T){
 bad:=false;got,callErr:=fasttemplate.ExecuteFuncStringWithErr("{{x}}","{{","}}",func(w io.Writer,tag string)(int,error){fmt.Fprint(w,"x");return 1,errBoom});err:=error(nil);want:="";bad=callErr!=errBoom;if bad||err!=nil||!reflect.DeepEqual(got,want){t.Fatalf("got=%v want=%v err=%v bad=%v",got,want,err,bad)}
}
