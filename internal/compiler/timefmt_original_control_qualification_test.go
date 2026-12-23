//go:build timefmt_original_qualification

package compiler

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/types"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// This is a compiler graph proof for the authentic consumer, not a
// runnable partial rewrite of its Format or of the original examples.
func TestOriginalTimefmtLocalSwitchRestart(t *testing.T) {
	root := os.Getenv("GO2RUST_PINNED_TIMEFMT_SOURCE")
	if root == "" {
		t.Fatal("requires the exact pinned Timefmt v0.1.6 source")
	}
	pins := map[string]string{
		"go.mod": "e21189c35ee9127b2439fa5ff4dc5aac75d45db85df138d131a6fadc8d5da96c",
		"LICENSE": "ed76be872cfa9127de7290be8aaf7d2400790e69d684bc655b020481eba0c95a",
		"timefmt.go": "98f01623f68be096565e07e20246cb64ce7ab5bba75a071e7f5def09e584f434",
		"format.go": "8c20b5a28bc053770e8da0eda23e6400ed001a509ed99ceff1aa27537a907304",
		"parse.go": "5f617d964cd90e882f4d7377c1c6b73f027914e3da7ea53174e20e0305fce5e0",
		"format_test.go": "b6913f91ae9f98cd699cec8acd9e7de4151a8be2d4b46904d1bf60aeff3661ac",
		"parse_test.go": "26c4c975521f7016ea929dfaf12cb88bae73b48db0d344b905c53751ffd286a6",
		"diff_test.go": "d24d9e54dc80c1a1d12b17daa542752458994e5f78cc50f10083859a208622a1",
	}
	checkInputs := func() {
		t.Helper()
		files,err:=os.ReadDir(root)
		if err!=nil {t.Fatal(err)}
		for _, f:=range files {
			if strings.HasSuffix(f.Name(), ".go") && pins[f.Name()]=="" {t.Fatalf("extra Go source: %s",f.Name())}
		}
		for file, want := range pins {
			p := filepath.Join(root,file)
			st,err:=os.Lstat(p)
			if err!=nil || !st.Mode().IsRegular() {t.Fatalf("non-regular original input %s: %v",file,err)}
			x,err:=os.ReadFile(p)
			if err != nil || fmt.Sprintf("%x",sha256.Sum256(x))!=want {t.Fatalf("original Timefmt input changed %s",file)}
		}
	}
	checkInputs()
	for key,value:=range map[string]string{"GOWORK":"off","GOENV":"off","GOTOOLCHAIN":"local","GOFLAGS":"","GOEXPERIMENT":"","GOOS":"linux","GOARCH":"amd64","GOAMD64":"v1","CGO_ENABLED":"0","GOPROXY":"off","GOSUMDB":"off"} {
		t.Setenv(key,value)
	}
	c := load(root,"",".","","omit",false,nil,false,false,nil,nil,nil,nil)
	p := c.pkgs["github.com/itchyny/timefmt-go"]
	if p==nil {t.Fatal("missing original module")}
	c.collectWrappedErrorOrder()
	emitter:=Emitter{c:c,p:p}
	var checkedAppend,checkedNumeric,checkedParse bool
	for _,file:=range p.Files {
		for _,decl:=range file.Decls {
			f,ok:=decl.(*ast.FuncDecl)
			if !ok {continue}
			switch f.Name.Name {
			case "AppendFormat":
				q:=planLocalSwitchRestart(p.Info,f)
				if q==nil || q.label.Label.Name!="L" || len(q.jumps)!=8 || len(q.suffix)!=2 {
					t.Fatal("unchanged AppendFormat did not certify its eight same-scope restarts")
				}
				exit:=planForwardLocalLabels(p.Info,f)
				if exit==nil || len(exit.labels)!=1 || exit.labels[0].label.Label.Name!="K" || len(exit.jumps)!=6 {
					t.Fatal("unchanged AppendFormat did not retain its six single forward buffer exits")
				}
				checkedAppend=true
			case "appendInt":
				result:=planForwardLocalLabels(p.Info,f)
				if result==nil || len(result.labels)!=4 || len(result.jumps)!=12 {
					t.Fatal("unchanged appendInt did not retain its four forward-only decimal carry blocks")
				}
				for i,label:=range result.labels {
					if label.label.Label.Name!=fmt.Sprintf("L%d",4-i) {
						t.Fatal("the original numerical suffix order changed")
					}
				}
				checkedNumeric=true
			case "parse":
				fn:=p.Info.Defs[f.Name].(*types.Func)
				frame:=emitter.planNamedErrorDefer(f,fn.Type().(*types.Signature))
				if frame==nil || len(frame.before)!=1 || len(frame.results)!=2 {
					t.Fatal("unchanged parse did not retain the live named Time/error cleanup")
				}
				body,decl:=*f.Body,*f
				body.List,decl.Body=frame.body,&body
				q:=planLocalSwitchRestart(p.Info,&decl)
				if q==nil || len(q.jumps)!=2 {
					t.Fatal("unchanged parse did not keep both switch restarts after defer registration")
				}
				checkedParse=true
			}
		}
	}
	if !checkedAppend || !checkedNumeric || !checkedParse {
		t.Fatal("missing original production control-flow roots")
	}
	checkInputs()
	t.Log("authentic AppendFormat, appendInt and parse: 10 restart edges, 18 forward edges and native named-error cleanup checked; no Rust original package pass")
}
