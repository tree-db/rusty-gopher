package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

// Same ordinary original body and typed callable shape, different
// actual checked sibling constants/types. A moved body is not stale
// merely because its absolute source position changed. No provider,
// generated IR or handwritten application is executed here.
func TestTypedIRManualFreshResultCheckedSemantics(t *testing.T){
	const body=`func Produce(flag bool) ([]byte,error) {
	out := make([]byte, capacity)
	if flag { out[0] = byte(Shade(mark)) }
	return out[:2],nil
}
`
	check:=func(siblings string)string{
		t.Helper()
		source:="package sample\n"+siblings+"\n"+body
		fs:=token.NewFileSet()
		file,err:=parser.ParseFile(fs,"sample.go",source,parser.SkipObjectResolution)
		if err!=nil{t.Fatal(err)}
		info:=&types.Info{Defs:map[*ast.Ident]types.Object{},Uses:map[*ast.Ident]types.Object{},
			Types:map[ast.Expr]types.TypeAndValue{},Selections:map[*ast.SelectorExpr]*types.Selection{}}
		cfg:=types.Config{GoVersion:"go1.26",Sizes:types.SizesFor("gc","amd64")}
		checked,err:=cfg.Check("example.invalid/freshsemantics",fs,[]*ast.File{file},info)
		if err!=nil{t.Fatal(err)}
		pkg:=&Package{GoPackage:GoPackage{ImportPath:checked.Path(),Name:checked.Name()},
			Type:checked,Info:info,Files:[]*ast.File{file},State:2}
		origin,_:=checked.Scope().Lookup("Produce").(*types.Func)
		var decl *ast.FuncDecl
		for _,node:=range file.Decls{
			if fn,ok:=node.(*ast.FuncDecl);ok&&info.Defs[fn.Name]==origin{decl=fn}
		}
		if decl==nil{t.Fatal("missing actual checked original body")}
		start,end:=fs.PositionFor(decl.Pos(),false).Offset,fs.PositionFor(decl.End(),false).Offset
		if source[start:end]+"\n"!=body{t.Fatal("original maintained function text changed")}
		args:=[]typedIRManualArgMode{typedIRManualValueArg}
		results:=[]typedIRManualResultMode{typedIRManualOwnedFreshBytesResult,typedIRManualCheckedErrorResult}
		proof,err:=typedIRManualFreshResultCheckedBody(pkg,origin,decl,args,results)
		if err!=nil||proof==nil{t.Fatalf("different actual ordinary fresh-result source: %v",err)}
		got,err:=typedIRManualFreshResultCheckedSemanticsSHA(proof)
		if err!=nil||got!=proof.checkedSemanticsSHA||!typedIRManualCanonicalDigest(got){
			t.Fatalf("different actual original checked result semantic digest: %q, %v",got,err)
		}
		return got
	}
	base:=check("const capacity = 4\nconst mark = 7\ntype Shade uint8")
	moved:=check("const unrelated = 123456789\nconst capacity = 4\nconst mark = 7\ntype Shade uint8")
	if moved!=base{t.Fatal("unrelated sibling source/offset changed the checked result semantics")}
	changedConstant:=check("const capacity = 5\nconst mark = 7\ntype Shade uint8")
	if changedConstant==base{t.Fatal("changed checked source constant was invisible")}
	changedType:=check("const capacity = 4\nconst mark = 7\ntype Shade uint16")
	if changedType==base{t.Fatal("changed checked source type meaning was invisible")}
}
