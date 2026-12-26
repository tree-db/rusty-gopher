package compiler

import (
    "go/ast"
    "go/types"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

// Fresh source-only ordinary nested generic type proof. A local
// nominal declaration with its own type parameters captures the
// concrete outer function instance as well as its independent inner
// type arguments. This is a current eligibility boundary test only.
func TestTypedIRGenericFunctionLocalParameterizedRecordCurrentSourceBoundary(t *testing.T){
    root:=t.TempDir()
    source:=`package main
func collect[A any](a A) int {
    type cell[B any] struct { outer A; inner B }
    first:=cell[int]{outer:a,inner:19}
    second:=cell[uint16]{outer:a,inner:23}
    first.outer=second.outer
    return first.inner+int(second.inner)
}
func main(){println(collect[int](3),collect[string]("fresh"))}
`
    if e:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/localgenericrecord\n\ngo 1.26.0\n"),0600);e!=nil{t.Fatal(e)}
    if e:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(source),0600);e!=nil{t.Fatal(e)}
    p,e:=loadTypedIR(root,".","omit")
    if e!=nil||p==nil||p.Compiler==nil||p.Entry==0||int(p.Entry)>=len(p.Symbols)||p.archiveSource!=nil||p.manualPlan!=nil{
        t.Fatal("actual ordinary selected checked source",e)
    }
    owner:=p.SourcePackage(p.Symbols[p.Entry].Package)
    if owner==nil||owner.Info==nil||owner.Type==nil||len(owner.Files)!=1||len(owner.Type.Imports())!=0{
        t.Fatal("actual single original ordinary source package")
    }
    outer,ok:=owner.Type.Scope().Lookup("collect").(*types.Func)
    if !ok||outer==nil||outer.Origin()!=outer{t.Fatal("actual original generic function")}
    sig,ok:=outer.Type().(*types.Signature)
    if !ok||sig.TypeParams().Len()!=1||sig.Params().Len()!=1||sig.Results().Len()!=1||
        !types.Identical(sig.Params().At(0).Type(),sig.TypeParams().At(0)){
        t.Fatal("actual checked outer generic parameter")
    }
    outerParam:=sig.TypeParams().At(0)
    var decl,mainDecl *ast.FuncDecl
    for _,node:=range owner.Files[0].Decls{
        if f,ok:=node.(*ast.FuncDecl);ok{
            if owner.Info.Defs[f.Name]==outer{decl=f}
            if owner.Info.Defs[f.Name]==p.Symbols[p.Entry].Object{mainDecl=f}
        }
    }
    if decl==nil||mainDecl==nil||decl.Body==nil||mainDecl.Body==nil{t.Fatal("actual original generic and entry declarations")}
    var local *types.Named
    var localSource *ast.TypeSpec
    ast.Inspect(decl.Body,func(n ast.Node)bool{
        if x,ok:=n.(*ast.TypeSpec);ok{
            obj,ok:=owner.Info.Defs[x.Name].(*types.TypeName)
            if !ok||obj==nil||obj.Name()!="cell"||obj.IsAlias(){t.Fatal("actual original local nominal type declaration")}
            named,ok:=obj.Type().(*types.Named)
            if !ok||named.Obj()!=obj||named.Origin()!=named||obj.Parent()==owner.Type.Scope()||local!=nil{
                t.Fatal("actual distinct local generic declaration")
            }
            local,localSource=named,x
        }
        return true
    })
    if local==nil||localSource==nil||localSource.TypeParams==nil||local.TypeParams().Len()!=1||local.TypeArgs().Len()!=0{
        t.Fatal("actual local declaration with its own independent bound type parameter")
    }
    innerParam:=local.TypeParams().At(0)
    if innerParam==outerParam||innerParam.Obj()==outerParam.Obj(){t.Fatal("actual distinct inner and outer type parameter identities")}
    fields,ok:=local.Underlying().(*types.Struct)
    if !ok||fields.NumFields()!=2||fields.Field(0).Name()!="outer"||fields.Field(1).Name()!="inner"||
        !types.Identical(fields.Field(0).Type(),outerParam)||!types.Identical(fields.Field(1).Type(),innerParam){
        t.Fatal("actual checked local generic record captures both bound parameters")
    }
    inner:=map[*types.Basic]*types.Named{}
    outerCalls:=map[*types.Basic]*ast.CallExpr{}
    ast.Inspect(decl.Body,func(n ast.Node)bool{
        id,ok:=n.(*ast.Ident)
        if !ok{return true}
        fact,ok:=owner.Info.Instances[id]
        if !ok||owner.Info.Uses[id]!=local.Obj(){return true}
        if fact.TypeArgs.Len()!=1{t.Fatal("actual checked inner type arguments")}
        arg,ok:=fact.TypeArgs.At(0).(*types.Basic)
        named,ok2:=fact.Type.(*types.Named)
        if !ok||!ok2||named.Origin()!=local||named.TypeArgs().Len()!=1||
            !types.Identical(named.TypeArgs().At(0),arg)||inner[arg]!=nil{
            t.Fatal("actual distinct inner generic local record instantiation")
        }
        record,ok:=named.Underlying().(*types.Struct)
        if !ok||record.NumFields()!=2||
            !types.Identical(record.Field(0).Type(),outerParam)||!types.Identical(record.Field(1).Type(),arg){
            t.Fatal("actual checked inner instantiation retains outer lexical parameter")
        }
        inner[arg]=named
        return true
    })
    ast.Inspect(mainDecl.Body,func(n ast.Node)bool{
        call,ok:=n.(*ast.CallExpr)
        if !ok{return true}
        target,ok:=call.Fun.(*ast.IndexExpr)
        if !ok{return true}
        id,ok:=target.X.(*ast.Ident)
        if !ok||owner.Info.Uses[id]!=outer{return true}
        fact,ok:=owner.Info.Instances[id]
        if !ok||fact.TypeArgs.Len()!=1{t.Fatal("actual checked outer source instantiation")}
        arg,ok:=fact.TypeArgs.At(0).(*types.Basic)
        concrete,ok2:=fact.Type.(*types.Signature)
        if !ok||!ok2||concrete.Params().Len()!=1||!types.Identical(concrete.Params().At(0).Type(),arg)||outerCalls[arg]!=nil{
            t.Fatal("actual distinct outer concrete source call")
        }
        outerCalls[arg]=call
        return true
    })
    if len(inner)!=2||inner[types.Typ[types.Int]]==nil||inner[types.Typ[types.Uint16]]==nil||
        types.Identical(inner[types.Typ[types.Int]],inner[types.Typ[types.Uint16]])||
        len(outerCalls)!=2||outerCalls[types.Typ[types.Int]]==nil||outerCalls[types.Typ[types.String]]==nil{
        t.Fatal("actual two outer and two independent inner source arguments")
    }
    // Measure the actual normal concrete graph/lowering transaction.
    // A source-legal generic local type is not a source-checker error.
    expected:="generic local type with its own type parameters is not yet lowered: cell"
    bindings,e:=prepareTypedIRReachableFunctions(p)
    if e!=nil{
        if !strings.Contains(e.Error(),expected)||len(p.Compiler.files["src/go/main.rs"])!=0{
            t.Fatal("unexpected actual concrete graph refusal",e)
        }
        return
    }
    if bindings==nil||bindings.Graph==nil||bindings.Program!=p{
        t.Fatal("actual ordinary selected instance graph")
    }
    graph:=bindings.Graph
    outerInstances:=map[IRInstanceID]bool{}
    // If graph construction succeeds, independently observe the exact
    // current substitution boundary on each actual selected outer and
    // both actual source inner types before the ordinary lowering.
    for arg:=range outerCalls{
        instance:=typedIRInstanceByArgs(t,graph,outer,arg)
        if instance==nil||instance.Decl!=decl||len(instance.Args)!=1||
            !types.Identical(instance.Args[0],arg)||outerInstances[instance.ID]{
            t.Fatal("actual separate outer generic concrete instance")
        }
        outerInstances[instance.ID]=true
        for _,actual:=range inner{
            got,err:=graph.ActualType(instance.ID,actual)
            if err==nil||got!=nil||!strings.Contains(err.Error(),expected){
                t.Fatal("expected exact current local generic inner substitution boundary",instance.ID,actual,got,err)
            }
        }
    }
    if len(outerInstances)!=2{t.Fatal("actual distinct outer instance identities")}
    e=lowerTypedIRInstances(p,bindings)
    if e==nil||!strings.Contains(e.Error(),expected)||len(p.Compiler.files["src/go/main.rs"])!=0{
        t.Fatal("expected actual normal local generic type lowering refusal before any emission",e)
    }
}
