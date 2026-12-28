package compiler

import(
    "go/ast"
    "go/parser"
    "go/token"
    "reflect"
    "testing"
)

// Unchanged whole Go1.26.3 generic slices command. No source rewrite,
// invented callable adapter, output substitution, or special root rule.
// Both ordinary public layouts must admit the exact selected source
// before native execution and Go-free Rust debug/release comparisons.
func TestTypedIRUntouchedOfficialTypeparamSlicesCurrentCLIParity(t *testing.T){
    const module="example.test/official_typeparam_slices"
    typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
        layout:"readable",
        sourceLoader:func(t *testing.T)map[string]string{
            t.Helper()
            raw:=typedIRReadablePinnedOfficialSource(t,"typeparam/slices.go","b24817deb0375b217465ba8ad68710e49732f4c5")
            if len(raw)!=7981{t.Fatal("different exact complete original generic slices command")}
            f,err:=parser.ParseFile(token.NewFileSet(),"slices.go",raw,0)
            if err!=nil||f.Name.Name!="main"{t.Fatal("different actual complete generic slices source",err)}
            imports:=[]string{}
            for _,imp:=range f.Imports{imports=append(imports,imp.Path.Value)}
            var calls []string
            mains:=0
            for _,decl:=range f.Decls{
                fn,ok:=decl.(*ast.FuncDecl)
                if !ok||fn.Name.Name!="main"{continue}
                mains++
                for _,stmt:=range fn.Body.List{
                    expression,ok:=stmt.(*ast.ExprStmt);if !ok{t.Fatal("different original main statement")}
                    call,ok:=expression.X.(*ast.CallExpr);if !ok||len(call.Args)!=0{t.Fatal("different original main call")}
                    name,ok:=call.Fun.(*ast.Ident);if !ok{t.Fatal("different original test root")}
                    calls=append(calls,name.Name)
                }
            }
            if mains!=1||!reflect.DeepEqual(imports,[]string{`"fmt"`,`"math"`,`"strings"`})||
                !reflect.DeepEqual(calls,[]string{"TestEqual","TestEqualFn","TestMap","TestReduce","TestFilter","TestMax","TestMin","TestAppend","TestCopy"}){
                t.Fatal("different actual original generic slices import/test roster",imports,calls)
            }
            return map[string]string{"go.mod":"module "+module+"\n\ngo 1.26.0\n","slices.go":string(raw)}
        },
        aliases:map[string]string{module:"official_typeparam_slices"},
        packages:map[string]string{"slices.go":module},
        expectedStdout:"",
        expectedStderr:"",
        verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
            t.Helper()
            for _,dir:=range []string{plain,readable}{
                if len(readFile(dir,"src/go/slices.rs"))==0{t.Fatal("empty actual mapped original generic slices Rust source")}
            }
        },
    })
}
