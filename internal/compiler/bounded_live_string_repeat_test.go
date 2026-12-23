package compiler

import (
	"go/ast"
	"strings"
	"testing"
)

const checkedFloatRepeatExample = `package val
import ("math"; text "strings")
func r(s string, n float64) any {
	if n < 0.0 || len(s) > 0 && n > float64(0x10000000/len(s)) || math.IsNaN(n) {
		return nil
	}
	if s == "" {
		return ""
	}
	return text.Repeat(s, int(n))
}
`

const checkedBuilderRepeatExample = `package val
import (r "reflect"; text "strings")
type flags struct {
	A bool @@long:"help" short:"h"@@
	B bool @@long:"raw-file" args:"name file"@@
}
func help(owner any) string {
	val := r.ValueOf(owner).Elem()
	typ := val.Type()
	var b text.Builder
	for i, limit := 0, typ.NumField(); i < limit; i++ {
		tag := typ.Field(i).Tag
		var short bool
		if s, yes := tag.Lookup("short"); yes {
			b.WriteString(s)
			short = true
		}
		n := b.Len()
		if name, ok := tag.Lookup("long"); ok {
			if short { b.WriteString(", ") } else { b.WriteString("  ") }
			b.WriteString("--")
			b.WriteString(name)
		}
		if args, ok := tag.Lookup("args"); ok {
			b.WriteString(" ")
			b.WriteString(args)
		}
		b.WriteString(text.Repeat(" ",24-(b.Len()-n)))
	}
	return b.String()
}
func run() string {
	var x flags
	return help(&x)
}
`

func findCheckedRepeatTestSites(p *Package) (*ast.FuncDecl,*ast.CallExpr,*ast.ImportSpec) {
	for _,f:=range p.Files {
		for _,im:=range f.Imports {
			b:=checkedInitImport(p,im)
			if b==nil || b.Imported().Path()!="strings" { continue }
			for _,raw:=range f.Decls {
				d,_:=raw.(*ast.FuncDecl)
				if d==nil || d.Body==nil { continue }
				for n:=range ast.Preorder(d.Body) {
					if call,ok:=n.(*ast.CallExpr); ok && checkedRepeatCall(p,call,b)!=nil {
						return d,call,im
					}
				}
			}
		}
	}
	return nil,nil,nil
}

func TestBoundedRepeatAcceptsOnlyOwnedLiveSourceShape(t *testing.T) {
	for _,row:=range []struct { name,source,before,after string; builder,allowed bool; bound int64 }{
		{"positive-float",checkedFloatRepeatExample,"","",false,true,1<<28},
		{"missing-nan",checkedFloatRepeatExample," || math.IsNaN(n)"," || math.IsInf(n, -1)",false,false,0},
		{"missing-negative",checkedFloatRepeatExample,"n < 0.0","n < -1.0",false,false,0},
		{"unchecked-bound",checkedFloatRepeatExample,"0x10000000","0x20000000",false,false,0},
		{"positive-builder",checkedBuilderRepeatExample,"","",true,true,24},
		{"too-long-row",checkedBuilderRepeatExample,"raw-file","raw-file-name-with-too-many-bytes",true,false,0},
		{"unproved-builder-escape",checkedBuilderRepeatExample,"var b text.Builder","var b text.Builder; _ = &b",true,false,0},
		{"unproved-delta-mutation",checkedBuilderRepeatExample,"b.WriteString(name)","b.WriteString(name); n++",true,false,0},
	}{
		t.Run(row.name,func(t *testing.T){
			src:=strings.ReplaceAll(row.source,"@@","`")
			if row.before!="" { src=strings.Replace(src,row.before,row.after,1) }
			p:=startupStrconvTestPackage(t,src)
			d,call,im:=findCheckedRepeatTestSites(p)
			if d==nil || call==nil { t.Fatal("missing actual typed Repeat call") }
			b:=checkedInitImport(p,im)
			var q *checkedBoundedStringRepeat
			if row.builder {
				q=proveBoundedReflectBuilderRepeat(p,planReadOnlyReflectPackage(p),d,call,b)
			} else {
				c:=&Compiler{standardMathPredicates:true}
				q=(Emitter{c:c,p:p}).proveBoundedFloatStringRepeat(d,call,b)
			}
			if (q!=nil)!=row.allowed || q!=nil && q.bytes!=row.bound {
				t.Fatalf("wrong scope or output bound: %#v",q)
			}
		})
	}
}
