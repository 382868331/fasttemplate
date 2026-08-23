package fasttemplate_test

import (
	"bytes"
	"errors"
	"fmt"
	fasttemplate "github.com/valyala/fasttemplate"
	"io"
	"reflect"
	"testing"
)

var errWrite = errors.New("write failure")
var _ = bytes.MinRead
var _ = fmt.Sprint
var _ = io.Discard

type failWriter struct{ calls int }

func (w *failWriter) Write(p []byte) (int, error) {
	w.calls++
	if w.calls == 1 {
		return 0, errWrite
	}
	return len(p), nil
}
func TestTaskFasttemplate003Primary(t *testing.T) {
	want := errors.New("callback")
	_, got := fasttemplate.ExecuteFunc("{{x}}", "{{", "}}", io.Discard, func(io.Writer, string) (int, error) { return 0, want })
	err := error(nil)
	if !reflect.DeepEqual(got, want) || err != nil {
		t.Fatalf("got=%v want=%v err=%v", got, want, err)
	}
}

func TestTaskFasttemplate003Boundary(t *testing.T) {
	want := errors.New("callback2")
	_, got := fasttemplate.Execute("{{x}}", "{{", "}}", io.Discard, map[string]interface{}{"x": fasttemplate.TagFunc(func(io.Writer, string) (int, error) { return 0, want })})
	err := error(nil)
	if !reflect.DeepEqual(got, want) || err != nil {
		t.Fatalf("got=%v want=%v err=%v", got, want, err)
	}
}
