package compiler

// Ordinary, independently authored checked source shapes for the
// private initializer candidate proof. No fabricated capsule, native
// linked task, provider, IR graph, or omission grant. Both originals
// retain the same full actual Go checker InitOrder; the real source
// observer visitor differentiates a shadowed name from an actual use
// of the original private global.

import (
    "errors"
    "go/ast"
    "go/parser"
    "go/token"
    "go/types"
    "strings"
    "testing"
)

const neutralPrivateInitializerPrefix = `package workshop

type item struct { Score uint32 }
type recipe struct {
    Count uint32
    Construct func() *item
    Label string
}

var baseline uint32 = 9
var dormant = recipe{
    Construct: func() *item {
        return &item{Score: baseline + 3}
    },
}
var factor uint32 = 5

`

const neutralPrivateUnobservedBody = `func Check(n uint32) uint32 {
    dormant := n + 1
    return baseline + dormant * factor
}
`

const neutralPrivateObservedBody = `func Check(n uint32) uint32 {
    if dormant.Construct != nil {
        return baseline + n * factor + 1
    }
    return baseline + n * factor
}
`

type neutralPrivateCheckedSource struct {
    pkg *Package
    fs *token.FileSet
    source string
    original *types.Var
    declaration *ast.ValueSpec
    initializer *types.Initializer
    caller *ast.FuncDecl
}

func checkNeutralPrivateSource(t *testing.T, body string)*neutralPrivateCheckedSource{
    t.Helper()
    source:=neutralPrivateInitializerPrefix+body
    fs:=token.NewFileSet()
    file,err:=parser.ParseFile(fs,"workshop.go",source,parser.ParseComments|parser.SkipObjectResolution)
    if err!=nil{t.Fatal(err)}
    info:=&types.Info{
        Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},
        Uses:map[*ast.Ident]types.Object{},Implicits:map[ast.Node]types.Object{},
        Selections:map[*ast.SelectorExpr]*types.Selection{},Scopes:map[ast.Node]*types.Scope{},
        Instances:map[*ast.Ident]types.Instance{},FileVersions:map[*ast.File]string{},
    }
    cfg:=types.Config{GoVersion:"go1.26",Sizes:types.SizesFor("gc","amd64")}
    checked,err:=cfg.Check("example.invalid/workshop",fs,[]*ast.File{file},info)
    if err!=nil{t.Fatal(err)}
    pkg:=&Package{GoPackage:GoPackage{ImportPath:checked.Path(),Name:checked.Name()},
        Type:checked,Info:info,Files:[]*ast.File{file},State:2}
    out:=&neutralPrivateCheckedSource{pkg:pkg,fs:fs,source:source}
    out.original,_=checked.Scope().Lookup("dormant").(*types.Var)
    if out.original==nil||out.original.Exported(){t.Fatal("missing actual original private global")}
    for _,d:=range file.Decls{
        switch x:=d.(type){
        case *ast.GenDecl:
            if x.Tok!=token.VAR{continue}
            for _,raw:=range x.Specs{
                vs,ok:=raw.(*ast.ValueSpec)
                if !ok{t.Fatal("different actual original variable declaration")}
                for _,name:=range vs.Names{
                    if info.Defs[name]==out.original{
                        if out.declaration!=nil{t.Fatal("duplicate actual original declaration")}
                        out.declaration=vs
                    }
                }
            }
        case *ast.FuncDecl:
            if x.Name!=nil&&x.Name.Name=="Check"{
                if out.caller!=nil{t.Fatal("duplicate actual ordinary caller")}
                out.caller=x
            }
        }
    }
    want:=[]string{"baseline","dormant","factor"}
    if len(info.InitOrder)!=len(want){t.Fatal("ordinary original InitOrder did not retain every source initializer")}
    for i,init:=range info.InitOrder{
        if init==nil||init.Rhs==nil||len(init.Lhs)!=1||init.Lhs[0].Name()!=want[i]{
            t.Fatalf("different original checker initializer row %d",i)
        }
        if init.Lhs[0]==out.original{
            if i!=1||out.initializer!=nil{t.Fatal("different actual private original InitOrder identity")}
            out.initializer=init
        }
    }
    if out.initializer==nil||out.declaration==nil||out.caller==nil||
        out.initializer.Rhs!=out.declaration.Values[0]||out.caller.Body==nil{
        t.Fatal("missing exact original source pointers")
    }
    return out
}

func TestPrivateInitializerCandidateOrdinaryCheckedSourceObservation(t *testing.T){
    for _,caseData:=range []struct{name,body string;wantObserved bool}{
        {"unobserved_with_local_shadow",neutralPrivateUnobservedBody,false},
        {"actual_global_field_observation",neutralPrivateObservedBody,true},
    }{
        t.Run(caseData.name,func(t *testing.T){
            x:=checkNeutralPrivateSource(t,caseData.body)
            lit,callback,record,field,ordinal,sig,err:=typedIRSelectedPrivateClosureRecord(
                x.pkg,x.original,x.initializer,x.declaration)
            if err!=nil{t.Fatal(err)}
            // Different ordinary record/field/return type from the
            // selected database owner. Neither package nor field
            // spelling is special. This is only construction purity.
            named,_:=record.(*types.Named)
            st,_:=record.Underlying().(*types.Struct)
            if lit!=x.initializer.Rhs||callback==nil||named==nil||named.Obj().Name()!="recipe"||
                st==nil||st.NumFields()!=3||ordinal!=1||st.Field(ordinal)!=field||
                field.Name()!="Construct"||sig==nil||sig.Params().Len()!=0||sig.Results().Len()!=1||
                !types.Identical(sig,field.Type()){
                t.Fatal("different actual checked neutral closure-record construction")
            }
            ptr,_:=sig.Results().At(0).Type().(*types.Pointer)
            item:=x.pkg.Type.Scope().Lookup("item")
            if ptr==nil||item==nil||!types.Identical(ptr.Elem(),item.Type()){
                t.Fatal("different actual independent callback result type")
            }
            if !typedIRSelectedPrivateCaptureFree(x.pkg.Info,callback){
                t.Fatal("package-scope deferred callback body is not a closure capture")
            }

            // The exact same source-object visitor used by the final
            // no-live proof must see a genuine canonical original Var
            // use, not text or an unrelated same-spelled local.
            reject:=errors.New("actual original private global observed")
            observations,shadowUses:=0,0
            var observed ast.Node
            err=typedIRSelectedVisitSourceObjects(x.pkg.Info,x.caller.Body,
                func(obj types.Object,node ast.Node)error{
                    v,ok:=obj.(*types.Var)
                    if !ok||v==nil{return nil}
                    if v==x.original{
                        observations++;observed=node
                        return reject
                    }
                    if v.Name()=="dormant"&&v.Parent()!=x.pkg.Type.Scope(){shadowUses++}
                    return nil
                })
            if caseData.wantObserved{
                if !errors.Is(err,reject)||observations!=1||observed==nil{
                    t.Fatal("source-pure initializer was incorrectly treated as unobserved")
                }
                id,ok:=observed.(*ast.Ident)
                position:=x.fs.PositionFor(observed.Pos(),false)
                start:=strings.Index(x.source,"if dormant.Construct")+len("if ")
                if !ok||id.Name!="dormant"||x.pkg.Info.Uses[id]!=x.original||
                    start<len(neutralPrivateInitializerPrefix)||position.Offset!=start{
                    t.Fatal("different actual physical original global use")
                }
            }else if err!=nil||observations!=0||shadowUses!=1{
                t.Fatalf("unrelated local shadow was confused with the checked original global: %v",err)
            }
            // Neither the source-purity proof nor this narrowed visitor
            // changes or omits the ordinary original checker InitOrder.
            if len(x.pkg.Info.InitOrder)!=3||x.pkg.Info.InitOrder[1]!=x.initializer||
                x.pkg.Info.InitOrder[1].Lhs[0]!=x.original{
                t.Fatal("original ordinary checked InitOrder changed")
            }
        })
    }
}
