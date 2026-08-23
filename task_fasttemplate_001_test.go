package fasttemplate_test
import("bytes";"errors";"fmt";"io";"reflect";"testing";fasttemplate "github.com/valyala/fasttemplate")
var errWrite=errors.New("write failure")
type failWriter struct{}
func(*failWriter)Write([]byte)(int,error){return 0,errWrite}
func TestTaskFasttemplate001Primary(t *testing.T){
 var out bytes.Buffer;_,err:=fasttemplate.ExecuteFunc("a{{name","{{","}}",&out,func(w io.Writer,tag string)(int,error){return fmt.Fprint(w,"x")});got:=out.String();want:="a{{name";if !reflect.DeepEqual(got,want) || err!=nil{t.Fatalf("got=%v want=%v err=%v",got,want,err)}
}

func TestTaskFasttemplate001Boundary(t *testing.T){
 var out bytes.Buffer;_,err:=fasttemplate.ExecuteFunc("{{x","{{","}}",&out,func(w io.Writer,tag string)(int,error){return 0,nil});got:=out.String();want:="{{x";if !reflect.DeepEqual(got,want) || err!=nil{t.Fatalf("got=%v want=%v err=%v",got,want,err)}
}
