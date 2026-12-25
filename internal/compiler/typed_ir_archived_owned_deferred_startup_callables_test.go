package compiler

import (
    "go/ast"
    "go/parser"
    "go/token"
    "go/types"
    "reflect"
    "testing"
)

func TestTypedIRArchivedStoredCallableValueShapes(t *testing.T){
    src:=`package candidate
type Inner struct { run func(int) int; active map[int]bool }
type Outer struct { inner Inner; other func(int) int }
type Worker struct{}
func (Worker) method(v int) int {return v}
func first(v int) int {return v+1}
func second(v int) int {return v+2}
func factory() func(int)int{return first}
var registered=&Outer{inner:Inner{active:make(map[int]bool),run:first},other:second}
var callback=func(v int)int{return first(v)}
var direct=first
var fromFactory=factory()
var unkeyed=Inner{first,nil}
var array=[1]func(int)int{first}
var nested=&Outer{inner:Inner{run:func(v int)int{return second(v)}}}
var directCall=first(1)
var immediate=func(v int)int{return second(v)}(1)
var methodValue=Worker{}.method
`
    fs:=token.NewFileSet()
    file,err:=parser.ParseFile(fs,"candidate.go",src,0);if err!=nil{t.Fatal(err)}
    info:=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},Uses:map[*ast.Ident]types.Object{},Selections:map[*ast.SelectorExpr]*types.Selection{}}
    cfg:=types.Config{}
    pkg,err:=cfg.Check("example.test/candidate",fs,[]*ast.File{file},info);if err!=nil{t.Fatal(err)}
    functions:=map[string]*types.Func{}
    for _,name:=range []string{"first","second"}{fn,ok:=pkg.Scope().Lookup(name).(*types.Func);if !ok{t.Fatal(name)};functions[name]=fn}
    want:=map[string][][]string{
        "registered":{{"inner","run"},{"other"}},
        "callback":{{}},
        "direct":{{}},
        "nested":{{"inner","run"}},
    }
    seen:=map[string]bool{}
    plan:=&typedIRArchivedOwnedDeferredCallablePlan{program:&IRProgram{},functions:map[*ast.Ident]typedIRArchivedOwnedDeferredCallableBinding{},closures:map[*ast.FuncLit]typedIRArchivedOwnedDeferredCallableBinding{}}
    for _,init:=range info.InitOrder{
        if len(init.Lhs)!=1{t.Fatal("unexpected source initializer")}
        name:=init.Lhs[0].Name()
        if seen[name]{t.Fatal("duplicate source initializer")};seen[name]=true
        operands,ok:=typedIRArchivedOwnedStoredCallableExpressions(info,init.Rhs,init.Lhs[0].Type())
        paths,has:=want[name]
        if !has{
            if len(operands)!=0{t.Fatalf("unadmitted source shape %s got %v",name,operands)}
            continue
        }
        if !ok||len(operands)!=len(paths){t.Fatalf("actual source shape %s: %d candidates, valid=%t",name,len(operands),ok)}
        for i,op:=range operands{
            if !reflect.DeepEqual(op.fields,paths[i]){t.Fatalf("different checked field path %s: %v",name,op.fields)}
            if name=="registered"||name=="direct"{
                expected:="first";if name=="registered"&&i==1{expected="second"}
                if op.origin!=functions[expected]||op.ident==nil||op.literal!=nil{t.Fatalf("different original function value %s",name)}
                plan.functions[op.ident]=typedIRArchivedOwnedDeferredCallableBinding{operand:op,rootExpression:init.Rhs,receipt:typedIRArchivedOwnedDeferredCallableReceipt{Kind:"source_function_value_registration"}}
                if !plan.matchFunctionValueInRoot(op.origin,op.ident,init.Rhs)||plan.matchFunctionValueInRoot(op.origin,op.ident,&ast.Ident{Name:op.ident.Name})||plan.matchFunctionValue(op.origin,&ast.Ident{Name:op.ident.Name})||
                    plan.matchFunctionValue(op.origin,&ast.CallExpr{Fun:op.ident}){t.Fatalf("nonexact function value observation %s",name)}
            }else{
                if op.literal==nil||op.ident!=nil||op.origin!=nil{t.Fatalf("different actual closure source %s",name)}
                plan.closures[op.literal]=typedIRArchivedOwnedDeferredCallableBinding{operand:op,rootExpression:init.Rhs,receipt:typedIRArchivedOwnedDeferredCallableReceipt{Kind:"source_closure_value_registration"}}
                if !plan.matchClosureInRoot(op.literal,init.Rhs)||plan.matchClosureInRoot(op.literal,&ast.Ident{Name:"differentRoot"})||plan.matchClosure(&ast.FuncLit{Type:op.literal.Type,Body:op.literal.Body}){t.Fatalf("nonexact closure observation %s",name)}
            }
        }
    }
    for _,name:=range []string{"registered","callback","direct","nested","fromFactory","unkeyed","array","directCall","immediate","methodValue"}{if !seen[name]{t.Fatal("missing actual source initializer",name)}}
    // The closure-body direct call isn't the registration operand.
    ast.Inspect(file,func(n ast.Node)bool{
        c,ok:=n.(*ast.CallExpr);if !ok{return true}
        id,ok:=ast.Unparen(c.Fun).(*ast.Ident);if ok{
            fn,_:=info.Uses[id].(*types.Func)
            if fn!=nil&&plan.matchFunctionValue(fn,id){t.Fatal("actual direct call accepted as a deferred stored value")}
        }
        if lit,ok:=ast.Unparen(c.Fun).(*ast.FuncLit);ok&&plan.matchClosure(lit){t.Fatal("immediate closure invocation accepted as a registration")}
        return true
    })
}
