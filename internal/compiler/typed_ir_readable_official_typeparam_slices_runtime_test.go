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
// Both ordinary public layouts currently retain the measured first source
// refusal. Native execution and Rust parity are not claimed until the
// complete original source is actually admitted.
func TestTypedIRUntouchedOfficialTypeparamSlicesCurrentSourceRefusal(t *testing.T){
    const module=typedIRReadableOfficialTypeparamSlicesModule
    typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
        layout:"readable",
        sourceLoader:typedIRReadableOfficialTypeparamSlicesSource,
        aliases:map[string]string{module:"official_typeparam_slices"},
        packages:map[string]string{"slices.go":module},
        expectedSourceRefusal:&typedIRReadableNamingSourceRefusal{
            Code:"typed-ir-unsupported",Path:"slices.go",Line:167,Column:7,
            Detail:"typed memory: append needs the authenticated Go target heap-growth profile",
        },
    })
}

const typedIRReadableOfficialTypeparamSlicesModule="example.test/official_typeparam_slices"

func typedIRReadableOfficialTypeparamSlicesSource(t *testing.T)map[string]string{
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
            return map[string]string{"go.mod":"module "+typedIRReadableOfficialTypeparamSlicesModule+"\n\ngo 1.26.0\n","slices.go":string(raw)}
}

// Independently choose the existing authenticated heap-growth profile.
// The shared default-only source-first harness uses a fresh main.go/go1.23
// envelope, preserving the complete original source bytes. Native and Go-free
// Rust runs are authorized only after actual default source admission.
func TestTypedIRUntouchedOfficialTypeparamSlicesExactHeapSourceFirst(t *testing.T){
    typedIRNumericProductionParityExactHeapSourceFirst(t,typedIRReadableOfficialTypeparamSlicesModule,func(t *testing.T)string{
        return typedIRReadableOfficialTypeparamSlicesSource(t)["slices.go"]
    },"","")
}
