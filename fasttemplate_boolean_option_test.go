package fasttemplate

import (
	"testing"

)

func TestFasttemplateBooleanOption(t *testing.T){ got,err:=fasttemplateBooleanOption(" TRUE ");if err!=nil||!got{t.Fatalf("got=%v err=%v",got,err)} }

func TestFasttemplateBooleanOptionRejectsUnknownValue(t *testing.T){ if _,err:=fasttemplateBooleanOption("enabled");err==nil{t.Fatal("expected validation error")} }
