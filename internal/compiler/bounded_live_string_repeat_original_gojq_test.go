//go:build gojq_original_argv_qualification

package compiler

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"os"
	"path/filepath"
	"testing"
)

// Reuse the actual already loaded command. No fixture body, modified donor,
// extra compiler or separate Go run is introduced here.
func auditOriginalGoJQBoundedStringRepeats(t *testing.T, c *Compiler, root string) {
	t.Helper()
	const core = "operator.go"
	const cli = "cli/flags.go"
	remaining := map[string]string{
		core: "0912cc349ec7944eb8ddd829ebfde95ace226adc89bc1dfa1afc62b51c9ce2ad",
		cli: "36382f686ddb335042b3aa5f9adeda32d7239963d71c731d21d55bd7aa4ee579",
	}
	for _, p := range c.pkgs {
		for _, f := range p.Files {
			physical:=c.fs.File(f.Pos())
			if physical==nil {
				continue
			}
			name,err:=filepath.Rel(root,physical.Name())
			pin, wanted:=remaining[name]
			if err!=nil || !wanted {
				continue
			}
			raw,err:=os.ReadFile(physical.Name())
			if err!=nil || fmt.Sprintf("%x",sha256.Sum256(raw))!=pin {
				t.Fatalf("original Repeat owner changed: %s",name)
			}
			if p.ForTest!="" {
				t.Fatalf("the Repeat owner is not the actual production file: %s",name)
			}
			var got []*checkedBoundedStringRepeat
			for _, im:=range f.Imports {
				b:=checkedInitImport(p,im)
				if b==nil || b.Imported().Path()!="strings" {
					continue
				}
				for _,raw:=range f.Decls {
					d,_:=raw.(*ast.FuncDecl)
					if d==nil || d.Body==nil { continue }
					for expr:=range ast.Preorder(d.Body) {
						call,ok:=expr.(*ast.CallExpr)
						if !ok || checkedRepeatCall(p,call,b)==nil { continue }
						var q *checkedBoundedStringRepeat
						if name==core {
							q=(Emitter{c:c,p:p}).proveBoundedFloatStringRepeat(d,call,b)
						} else {
							q=proveBoundedReflectBuilderRepeat(p,planReadOnlyReflectPackage(p),d,call,b)
						}
						if q==nil {
							t.Fatalf("untouched Repeat did not prove its natural byte bound: %s",c.fs.Position(call.Pos()))
						}
						got=append(got,q)
					}
				}
			}
			if len(got)!=1 || name==core && got[0].bytes!=1<<28 || name==cli && got[0].bytes!=24 {
				t.Fatalf("unexpected original Repeat shape: %s, sites=%d",name,len(got))
			}
			if name == cli {
				read:=planReadOnlyReflectPackage(p)
				var live *addressableReflectValuePlan
				for _, raw:=range f.Decls {
					if d,ok:=raw.(*ast.FuncDecl); ok && d.Name.Name=="parseFlags" {
						live=planAddressableReflectValues(planAddressableReflectRecord(p,d))
					}
				}
				var reflect *joinedReflectRecordBinding
				for _, im:=range f.Imports {
					if ready:=planJoinedReflectRecordBinding(p,f,im,read,live); ready!=nil {
						reflect=ready
					}
				}
				var whole *preparedFlagStringsBinding
				for _, im:=range f.Imports {
					if ready:=planFlagStringsBinding(p,f,im,reflect); ready!=nil {
						whole=ready
					}
				}
				if whole==nil || len(whole.prefix)!=1 || len(whole.bytes)!=1 || whole.repeat==nil || whole.repeat.bytes!=24 {
					t.Fatal("actual flags.go strings import is not the complete checked local Builder, guarded Repeat and exact byte-prefix/index profile")
				}
			}
			delete(remaining,name)
		}
	}
	if len(remaining)!=0 {
		t.Fatalf("the checked command omitted original Repeat files: %v",remaining)
	}
	t.Log("ORIGINAL_GOJQ_BOUNDED_REPEAT=unchanged numeric String multiply and actual help Builder pad; no new runtime installed")
}
