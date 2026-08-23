package fasttemplate_test
import("bytes";"errors";"fmt";"io";"reflect";"testing";fasttemplate "github.com/valyala/fasttemplate")
var errBoom=errors.New("boom")
var _=bytes.MinRead
var _=fmt.Sprint
var _=io.Discard
func TestTaskFasttemplate017Primary(t *testing.T){
 bad:=false;got:=fasttemplate.ExecuteString("a{{{x}b","{{{","}",map[string]interface{}{"x":"V"});err:=error(nil);want:="aVb";if bad||err!=nil||!reflect.DeepEqual(got,want){t.Fatalf("got=%v want=%v err=%v bad=%v",got,want,err,bad)}
}
