package fasttemplate

import (
	"testing"
	"errors"
)

func TestFasttemplateCleanupError(t *testing.T) {
	want := errors.New("close failed")
	if err := fasttemplateCleanupError(func() error{return nil}, func() error{return want}); !errors.Is(err,want) { t.Fatalf("err=%v",err) }
}
