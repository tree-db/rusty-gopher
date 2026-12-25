package compiler

import (
	"strings"
	"testing"
)

func TestTypedIRManualBodylessManifestIsDistinct(t *testing.T){
	entry:="{\"package\":\"neutral.example/bodylessprobe\",\"go_file\":\"main.go\",\"go_sha256\":\""+strings.Repeat("a",64)+"\",\"function\":\"probe\",\"rust_file\":\"probe.rs\",\"rust_sha256\":\""+strings.Repeat("b",64)+"\",\"args\":[]}"
	good:="{\"schema\":\""+typedIRManualBodylessSchema+"\",\"adapters\":["+entry+"]}"
	m,err:=typedIRManualDecode([]byte(good))
	if err!=nil||m.Schema!=typedIRManualBodylessSchema||len(m.Adapters)!=1||m.Adapters[0].Args==nil{t.Fatalf("different explicit bodyless manual manifest: %+v %v",m,err)}
	// The same existing v1 manifest remains ordinary body-only.
	old:=strings.Replace(good,typedIRManualBodylessSchema,"go2rust-manual-adapters/v1",1)
	m,err=typedIRManualDecode([]byte(old))
	if err!=nil||m.Schema!="go2rust-manual-adapters/v1"{t.Fatalf("different ordinary manual schema: %+v %v",m,err)}
	for _,bad:=range []string{
		strings.Replace(good,"\"adapters\":[","\"initializers\":[],\"adapters\":[",1),
		strings.Replace(good,"\"adapters\":[","\"omissions\":[],\"adapters\":[",1),
		strings.Replace(good,"\"args\":[]","\"args\":[],\"results\":[]",1),
		strings.Replace(good,"\"args\":[]","\"args\":[],\"receiver_type\":\"T\",\"receiver_mode\":\"owned_value\"",1),
		"{\"schema\":\""+typedIRManualBodylessSchema+"\",\"adapters\":[]}",
	}{
		if _,err=typedIRManualDecode([]byte(bad));err==nil{t.Fatal("unsupported bodyless manifest fields were admitted")}
	}
}
