package fasttemplate_test
import("bytes";"errors";"fmt";"io";"reflect";"testing";fasttemplate "github.com/valyala/fasttemplate")
var errBoom=errors.New("boom")
var _=bytes.MinRead
var _=fmt.Sprint
var _=io.Discard
func TestTaskFasttemplate016Primary(t *testing.T){
 bad:=false;var out bytes.Buffer;got,err:=fasttemplate.ExecuteStd("{{missing}}","{{","}}",&out,map[string]interface{}{});want:=int64(len("{{missing}}"));if bad||err!=nil||!reflect.DeepEqual(got,want){t.Fatalf("got=%v want=%v err=%v bad=%v",got,want,err,bad)}
}

func TestTaskFasttemplate016Boundary(t *testing.T){
 bad:=false;var out bytes.Buffer;got,err:=fasttemplate.New("x{{none}}y","{{","}}").ExecuteStd(&out,map[string]interface{}{});want:=int64(len("x{{none}}y"));if bad||err!=nil||!reflect.DeepEqual(got,want){t.Fatalf("got=%v want=%v err=%v bad=%v",got,want,err,bad)}
}
