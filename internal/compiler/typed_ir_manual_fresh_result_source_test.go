package compiler

// Independent ordinary original source ownership checks. The Go
// checker, not a constructed IR graph or provider, establishes each
// actual function and variable identity. No source omission, result
// provider activation, or generated application execution.

import (
    "go/ast"
    "go/parser"
    "go/token"
    "go/types"
    "testing"
)

func TestTypedIRManualFreshResultOriginalOwnership(t *testing.T){
    const prefix=`package samples
func other(b []byte) []byte { return b }
func Produce(raw []byte, empty bool) ([]byte,error) {
`
    cases:=[]struct{name,body string;want bool}{
        {"fresh_local_and_nil",`
    if empty { return nil,nil }
    out := make([]byte,4)
    copy(out,raw)
    for j:=0; j<len(raw)&&j<len(out); j++ { out[j] = raw[j] }
    out[3] = 9
    return out[:2:4],nil
`,true},
        {"nonnil_empty_literal",`
    return []byte{},nil
`,true},
        {"borrowed_input_result",`
    return raw,nil
`,false},
        {"ordinary_header_alias_outside_first_scope",`
    out := make([]byte,4)
    alias := out
    return alias,nil
`,false},
        {"input_write",`
    if len(raw)>0 { raw[0] = 3 }
    return []byte{1},nil
`,false},
        {"unproved_callee_return",`
    return other(raw),nil
`,false},
        {"input_capacity_observer",`
    return make([]byte,cap(raw)),nil
`,false},
        {"nonzero_start_view_outside_first_scope",`
    out:=[]byte{1,2,3}
    return out[1:],nil
`,false},
    }
    for _,tc:=range cases{
        t.Run(tc.name,func(t *testing.T){
            fs:=token.NewFileSet()
            file,err:=parser.ParseFile(fs,"samples.go",prefix+tc.body+"}\n",parser.SkipObjectResolution)
            if err!=nil{t.Fatal(err)}
            info:=&types.Info{Defs:map[*ast.Ident]types.Object{},Uses:map[*ast.Ident]types.Object{},
                Types:map[ast.Expr]types.TypeAndValue{},Selections:map[*ast.SelectorExpr]*types.Selection{}}
            cfg:=types.Config{GoVersion:"go1.26",Sizes:types.SizesFor("gc","amd64")}
            checked,err:=cfg.Check("example.invalid/samples",fs,[]*ast.File{file},info)
            if err!=nil{t.Fatal(err)}
            pkg:=&Package{GoPackage:GoPackage{ImportPath:checked.Path(),Name:checked.Name()},
                Type:checked,Info:info,Files:[]*ast.File{file},State:2}
            origin,_:=checked.Scope().Lookup("Produce").(*types.Func)
            var decl *ast.FuncDecl
            for _,node:=range file.Decls{
                if fn,ok:=node.(*ast.FuncDecl);ok&&info.Defs[fn.Name]==origin{decl=fn}
            }
            modes:=[]typedIRManualResultMode{typedIRManualOwnedFreshBytesResult,typedIRManualCheckedErrorResult}
            args:=[]typedIRManualArgMode{typedIRManualVisibleBytesArg,typedIRManualValueArg}
            r,err:=typedIRManualFreshResultCheckedBody(pkg,origin,decl,args,modes)
            if !tc.want{
                if err==nil||r!=nil{t.Fatal("unproved original result ownership was admitted")}
                return
            }
            if err!=nil||r==nil{t.Fatalf("checked independent fresh-result source refused: %v",err)}
            if r.origin!=origin||r.decl!=decl||r.newOrigin!=nil||len(r.returns)==0{
                t.Fatal("different actual original return source")
            }
            if tc.name=="fresh_local_and_nil"{
                if len(r.returns)!=2||r.returns[0].byteRole!="nil"||r.returns[1].byteRole!="fresh_local_zero_start_view"||
                    r.returns[1].local==nil||r.returns[1].allocation==nil||r.fresh[r.returns[1].local]!=r.returns[1].allocation{
                    t.Fatal("different actual fresh local and zero-start view identity")
                }
            }else if len(r.returns)!=1||r.returns[0].byteRole!="fresh_allocation"{
                t.Fatal("different ordinary nonnil empty allocation proof")
            }
        })
    }
}
