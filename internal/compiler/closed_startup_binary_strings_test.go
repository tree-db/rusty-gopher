package compiler

import (
	"go/ast"
	"testing"
)

const checkedBinaryStringPeer = `
func dispatch(l, r any, op func(string,string) any) any {
	a, b := l.(string), r.(string)
	return op(a,b)
}
func divide(l,r any) any {
	return dispatch(l,r,func(a,b string) any {
		xs := text.Split(a,b)
		vs := make([]any,len(xs))
		for i,x := range xs {
			vs[i]=x
		}
		return vs
	})
}
`

func TestBinaryOperatorStringsRequiresTheExactSplitOwner(t *testing.T) {
	src:=checkedFloatRepeatExample+checkedBinaryStringPeer
	for _,negative:=range []string{"", "\nfunc outside(a,b string) []string { return text.Split(a,b) }\n"} {
		p:=startupStrconvTestPackage(t,src+negative)
		p.ImportPath=p.Type.Path()
		c:=&Compiler{pkgs:map[string]*Package{p.ImportPath:p},standardMathPredicates:true}
		f:=p.Files[0]
		var decl *ast.FuncDecl
		var spec *ast.ImportSpec
		for _,raw:=range f.Decls {
			if d,ok:=raw.(*ast.FuncDecl); ok && d.Name.Name=="dispatch" {
				decl=d
			}
		}
		for _,im:=range f.Imports {
			if b:=checkedInitImport(p,im); b!=nil && b.Imported().Path()=="strings" {
				spec=im
			}
		}
		ticket:=c.prepareOrdinaryBinaryAny(p,decl,ordinaryAnyPayloadRoles{})
		if ticket==nil || len(ticket.calls)!=1 {
			t.Fatal("checked pre-existing binary string dispatcher did not close")
		}
		if c.planBinaryOperatorStrings(p,f,spec,nil)!=nil {
			t.Fatal("the same AST literal without checked ownership must not admit Split")
		}
		q:=c.planBinaryOperatorStrings(p,f,spec,ticket)
		if (q!=nil)!=(negative=="") {
			t.Fatalf("physical strings binding accepted an unowned sibling: %#v",q)
		}
		if q!=nil && (q.repeat.bytes!=1<<28 || len(q.splits)!=1) {
			t.Fatal("original role lost the distinct bounded Repeat or native Split")
		}
	}
}
