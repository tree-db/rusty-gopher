package compiler

import (
    "go/ast"
    "go/importer"
    "go/parser"
    "go/token"
    "go/types"
    "testing"
)

// Ordinary go/types source proof, not a native runtime or archived export
// qualification. Canonical constructor object is from the exact importer
// used for this check, not recreated from its name or signature.
func typedIRArchivedCheckedProjectionTestPackage(t *testing.T,path,src string)(*types.Package,*types.Info,*ast.File,*types.Func){
    t.Helper()
    fs:=token.NewFileSet()
    file,err:=parser.ParseFile(fs,"candidate.go",src,0);if err!=nil{t.Fatal(err)}
    imp:=importer.Default()
    info:=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},Uses:map[*ast.Ident]types.Object{},Selections:map[*ast.SelectorExpr]*types.Selection{}}
    cfg:=types.Config{Importer:imp}
    pkg,err:=cfg.Check(path,fs,[]*ast.File{file},info);if err!=nil{t.Fatal(err)}
    var ctor *types.Func
    for _,p:=range pkg.Imports(){if p.Path()=="errors"{ctor,_=p.Scope().Lookup("New").(*types.Func)}}
    if ctor==nil{t.Fatal("missing actual checked errors.New")}
    return pkg,info,file,ctor
}

func TestTypedIRArchivedCheckedSingletonErrorSourceIdentity(t *testing.T){
    base:=`package candidate
import "errors"
var Missing=errors.New("same")
var Other=errors.New("same")
func use() bool{return Missing==Other}
`
    check:=func(path,src string)(*types.Package,*types.Info,*ast.File,*types.Func){return typedIRArchivedCheckedProjectionTestPackage(t,path,src)}
    owner,info,file,ctor:=check("example.test/one",base)
    missing:=owner.Scope().Lookup("Missing").(*types.Var)
    other:=owner.Scope().Lookup("Other").(*types.Var)
    a,err:=typedIRArchivedCheckedSingletonErrorSourceFor(owner,info,[]*ast.File{file},missing,ctor);if err!=nil{t.Fatal(err)}
    b,err:=typedIRArchivedCheckedSingletonErrorSourceFor(owner,info,[]*ast.File{file},other,ctor);if err!=nil{t.Fatal(err)}
    if a.variable!=missing||b.variable!=other||a.GlobalID==b.GlobalID||a.Ordinal==b.Ordinal||a.initializer==b.initializer||
        a.constructor!=ctor||a.Text!="same"||b.Text!=a.Text||a.OwnerReads!=1||b.OwnerReads!=1{t.Fatal("different checked singleton identities collapsed")}
    foreign,finfo,ffile,fctor:=check("example.test/two",base)
    if _,err:=typedIRArchivedCheckedSingletonErrorSourceFor(owner,info,[]*ast.File{file},foreign.Scope().Lookup("Missing").(*types.Var),ctor);err==nil{t.Fatal("same spelling foreign actual object accepted")}
    if _,err:=typedIRArchivedCheckedSingletonErrorSourceFor(owner,info,[]*ast.File{ffile},missing,ctor);err==nil{t.Fatal("different actual source file pointer accepted")}
    fa,err:=typedIRArchivedCheckedSingletonErrorSourceFor(foreign,finfo,[]*ast.File{ffile},foreign.Scope().Lookup("Missing").(*types.Var),fctor);if err!=nil||fa.GlobalID==a.GlobalID{t.Fatal("wrong cross-owner qualified identity",err)}
    for _,suffix:=range []string{
        "func mutate(){Missing=Other}\n",
        "func address(){_=&Missing}\n",
    }{
        p,i,f,c:=check("example.test/negative",base+suffix)
        if _,err:=typedIRArchivedCheckedSingletonErrorSourceFor(p,i,[]*ast.File{f},p.Scope().Lookup("Missing").(*types.Var),c);err==nil{t.Fatal("owner-local mutation/address accepted")}
    }
    p,i,f,c:=check("example.test/wrong",`package candidate
import "errors"
var Other=errors.New("same")
var Missing=Other
`)
    if _,err:=typedIRArchivedCheckedSingletonErrorSourceFor(p,i,[]*ast.File{f},p.Scope().Lookup("Missing").(*types.Var),c);err==nil{t.Fatal("alias of other initialized identity accepted")}
}
