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
func TestTaskFasttemplate002Primary(t *testing.T) {
	w := &failWriter{}
	_, err := fasttemplate.ExecuteFunc("prefix{{x}}", "{{", "}}", w, func(io.Writer, string) (int, error) { return 0, nil })
	got := err
	want := errWrite
	err = nil
	if !reflect.DeepEqual(got, want) || err != nil {
		t.Fatalf("got=%v want=%v err=%v", got, want, err)
	}
}

func TestTaskFasttemplate002Boundary(t *testing.T) {
	w := &failWriter{}
	_, err := fasttemplate.Execute("head{{x}}", "{{", "}}", w, map[string]interface{}{"x": "v"})
	got := err
	want := errWrite
	err = nil
	if !reflect.DeepEqual(got, want) || err != nil {
		t.Fatalf("got=%v want=%v err=%v", got, want, err)
	}
}
