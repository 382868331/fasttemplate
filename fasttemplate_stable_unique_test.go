package fasttemplate

import (
	"testing"
	"reflect"
)

func TestFasttemplateStableUnique(t *testing.T){ want:=[]string{"b","a","c"};got:=fasttemplateStableUnique([]string{"b","a","b","c"});if !reflect.DeepEqual(got,want){t.Fatalf("order=%v",got)} }

func TestFasttemplateStableUniqueHandlesEmptyInput(t *testing.T){ if got:=fasttemplateStableUnique(nil);len(got)!=0{t.Fatalf("result=%v",got)} }
