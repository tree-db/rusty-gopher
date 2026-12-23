package compiler

import (
    "go/ast"
    "go/parser"
    "go/token"
    "go/types"
    "testing"
)

// These are ordinary valid Go method declarations. The test checks the
// compiler's conservative implicit callback admission, not fault or
// panic reproduction. Explicit calls to all these methods remain valid.
func TestTypedIRImplicitFmtTotalCallbackBoundary(t *testing.T){
    source:=`package values
type Text interface { String() string }
type Value string
func (v Value) String() string { return string(v) }
type Literal int
func (Literal) String() string { return "word" }
type Computed int
func word() string { return "word" }
func (Computed) String() string { return word() }
type Outer struct { Literal }
`
    fs:=token.NewFileSet()
    file,err:=parser.ParseFile(fs,"values.go",source,0);if err!=nil{t.Fatal(err)}
    info:=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},Uses:map[*ast.Ident]types.Object{},Selections:map[*ast.SelectorExpr]*types.Selection{}}
    pkg,err:=(&types.Config{}).Check("example/values",fs,[]*ast.File{file},info);if err!=nil{t.Fatal(err)}
    p:=&IRProgram{Types:make([]IRType,1),Packages:[]IRPackage{{},{ID:1,Source:&Package{Type:pkg,Files:[]*ast.File{file},Info:info}}},
        packageIDs:map[*types.Package]IRPackageID{pkg:1}}
    q:=newTypedIRInterfacePlanner(p)
    keys,err:=q.required(pkg.Scope().Lookup("Text").Type());if err!=nil||len(keys)!=1{t.Fatalf("checked String method set: %v %v",keys,err)}
    d:=&typedIRFmtDomain{q:q,plan:&typedIRStdCallPlan{stringer:keys[0]}}
    for _,entry:=range []struct{name string;admit bool}{{"Value",true},{"Literal",true},{"Computed",false},{"Outer",false}}{
        actual,err:=q.concrete(pkg.Scope().Lookup(entry.name).Type());if err!=nil{t.Fatal(err)}
        err=d.proveFormatterCallback(actual)
        if (err==nil)!=entry.admit{t.Fatalf("implicit formatter method of %s: admit=%t error=%v",entry.name,entry.admit,err)}
    }
}
