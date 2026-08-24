//go:build !appengine

package fasttemplate

import "testing"

func TestTaskFasttemplate020UnsafeViewCapacity(t *testing.T) {
	b := unsafeString2Bytes("abcd")
	if len(b) != 4 || cap(b) != 4 {
		t.Fatalf("len=%d,cap=%d,want=4,4", len(b), cap(b))
	}
}
