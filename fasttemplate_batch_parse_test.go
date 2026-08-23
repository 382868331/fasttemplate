package fasttemplate

import (
	"testing"
	"reflect"
)

func TestFasttemplateBatchParse(t *testing.T) {
	got, err := fasttemplateBatchParse([]string{"10","bad","30"})
	if err == nil || got != nil { t.Fatalf("got=%v err=%v", got, err) }
}

func TestFasttemplateBatchParseAcceptsCompleteInput(t *testing.T) {
	got, err := fasttemplateBatchParse([]string{"10","20"})
	if err != nil || !reflect.DeepEqual(got, []int{10,20}) { t.Fatalf("got=%v err=%v", got, err) }
}
