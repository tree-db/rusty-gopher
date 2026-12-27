package compiler

import (
    "go/ast"
    "go/constant"
    "go/types"
    "os"
    "path/filepath"
    "testing"
)

// Frozen intentional source-only diagnostic, never a default-suite
// promotion candidate. Distinguish the named generated variadic defer
// helper from its canonical forwarded fmt.Sprint call. Actual LIFO
// behavior is not asserted until a separately approved runtime gate.
func TestTypedIROrdinaryDeferredVariadicSprintSourceBoundary(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    dir:=t.TempDir()
    const source=`package main
import "fmt"
var result string
func note(v ...any){result += fmt.Sprint(v...) + "|"}
func finished(){defer note(1,2);defer note(3,4)}
func main(){finished();println(result)}
`
    for name,data:=range map[string]string{"go.mod":"module example.test/deferred-variadic-sprint\n\ngo 1.23\n","main.go":source}{
        if err:=os.WriteFile(filepath.Join(dir,name),[]byte(data),0600);err!=nil{t.Fatal(err)}
    }
    p,err:=loadTypedIR(dir,".","omit")
    if err!=nil||p==nil||p.Entry==0||p.Function(p.Entry)==nil||p.archiveSource!=nil||
        p.manualPlan!=nil||p.ownedV7!=nil{t.Fatal("actual ordinary checked source",err)}
    pkg:=p.SourcePackage(p.Function(p.Entry).Package)
    if pkg==nil||pkg.Type==nil||pkg.Info==nil||len(pkg.Files)!=1||len(pkg.Type.Imports())!=1{
        t.Fatal("actual original source package/import")
    }
    imported:=pkg.Type.Imports()[0]
    sprint,ok:=imported.Scope().Lookup("Sprint").(*types.Func)
    if imported.Path()!="fmt"||!ok||sprint==nil||sprint.Pkg()!=imported||sprint.Origin()!=sprint{
        t.Fatal("actual canonical fmt.Sprint")
    }
    note,ok:=pkg.Type.Scope().Lookup("note").(*types.Func)
    finished,yes:=pkg.Type.Scope().Lookup("finished").(*types.Func)
    if !ok||!yes||note.Pkg()!=pkg.Type||finished.Pkg()!=pkg.Type{t.Fatal("actual generated local helper declarations")}
    anyType:=types.Universe.Lookup("any").Type()
    packType:=types.NewSlice(anyType)
    noteSig,_:=note.Type().(*types.Signature)
    sprintSig,_:=sprint.Type().(*types.Signature)
    if !irStdSignature(noteSig,true,[]types.Type{packType},nil)||
        !irStdSignature(sprintSig,true,[]types.Type{packType},[]types.Type{types.Typ[types.String]}){
        t.Fatal("actual distinct local and stock variadic signatures")
    }
    var noteDecl,doneDecl *ast.FuncDecl
    for _,n:=range pkg.Files[0].Decls{if f,ok:=n.(*ast.FuncDecl);ok{
        switch pkg.Info.Defs[f.Name]{case note:noteDecl=f;case finished:doneDecl=f}
    }}
    if noteDecl==nil||doneDecl==nil||len(noteDecl.Body.List)!=1||len(doneDecl.Body.List)!=2{
        t.Fatal("actual original helper source bodies")
    }
    update,ok:=noteDecl.Body.List[0].(*ast.AssignStmt)
    if !ok||len(update.Rhs)!=1||len(update.Lhs)!=1{t.Fatal("actual source result update")}
    join,ok:=ast.Unparen(update.Rhs[0]).(*ast.BinaryExpr)
    if !ok{t.Fatal("actual source string composition")}
    forward,ok:=ast.Unparen(join.X).(*ast.CallExpr)
    if !ok||!forward.Ellipsis.IsValid()||len(forward.Args)!=1{t.Fatal("actual original fmt variadic forwarding")}
    selector,ok:=ast.Unparen(forward.Fun).(*ast.SelectorExpr)
    arg,yes:=ast.Unparen(forward.Args[0]).(*ast.Ident)
    if !ok||!yes||pkg.Info.Selections[selector]!=nil||pkg.Info.Uses[selector.Sel]!=sprint||
        pkg.Info.Uses[arg]!=noteSig.Params().At(0){t.Fatal("actual canonical forwarding of original checked local variadic formal")}
    b,err:=prepareTypedIRReachableFunctions(p)
    if err!=nil||b==nil{t.Fatal("actual ordinary graph",err)}
    if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal("actual ordinary IR lowering",err)}
    if err=verifyTypedIR(p);err!=nil{t.Fatal("actual ordinary IR verification",err)}
    frame:=func(fn *types.Func,d *ast.FuncDecl)*IRFunction{
        var out *IRFunction
        for _,f:=range p.Functions{if f.Decl==d{
            if out!=nil||f.Symbol==0||p.Symbols[f.Symbol].Object!=fn||b.functions[f.Instance]!=f.Symbol{t.Fatal("actual unique local frame")}
            out=f
        }}
        if out==nil{t.Fatal("actual local frame missing")}
        return out
    }
    local,done:=frame(note,noteDecl),frame(finished,doneDecl)
    type point struct{block IRBlockID;at int;op IRInstr}
    index:=func(f *IRFunction)map[IRValueID]point{
        m:=map[IRValueID]point{}
        for _,bb:=range f.Blocks[1:]{for at,i:=range bb.Instrs{for _,v:=range i.Results{
            if v==0||m[v].block!=0{t.Fatal("actual unique SSA producer")}
            m[v]=point{bb.ID,at,i}
        }}}
        return m
    }
    find:=func(f *IRFunction,n ast.Node,op IROp)point{
        var row point
        for _,bb:=range f.Blocks[1:]{for at,i:=range bb.Instrs{
            if i.Op==op&&i.Span==p.SpanNode(n){if row.block!=0{t.Fatal("actual unique source instruction")};row=point{bb.ID,at,i}}
        }}
        if row.block==0{t.Fatal("actual physical source instruction missing",op,p.SpanNode(n))}
        return row
    }
    defs:=index(done)
    previous:=-1
    seen:=map[IRValueID]bool{}
    for j,statement:=range doneDecl.Body.List{
        d,ok:=statement.(*ast.DeferStmt)
        if !ok||d.Call.Ellipsis.IsValid()||len(d.Call.Args)!=2{t.Fatal("actual source defer geometry",j)}
        id,ok:=ast.Unparen(d.Call.Fun).(*ast.Ident)
        if !ok||pkg.Info.Uses[id]!=note{t.Fatal("actual direct local deferred helper")}
        registered:=find(done,d.Call,IRDefer)
        i:=registered.op
        if registered.block!=done.Entry||registered.at<=previous||i.Symbol!=local.Symbol||i.Instance!=local.Instance||
            i.Callee!=0||i.Ellipsis||len(i.Inputs)!=1||len(i.Results)!=0||seen[i.Inputs[0]]{
            t.Fatal("actual ordered local deferred registration",j)
        }
        seen[i.Inputs[0]]=true
        pack:=defs[i.Inputs[0]]
        if pack.block!=registered.block||pack.at<=previous||pack.at>=registered.at||pack.op.Op!=IRComposite||
            pack.op.Span!=p.SpanNode(d.Call)||pack.op.Index!=2||len(pack.op.Inputs)!=2||len(pack.op.CompositeKeys)!=2||
            !types.Identical(typedIRMethodSiteValueType(p,done,i.Inputs[0]),packType){
            t.Fatal("actual fresh ordered two-element variadic pack",j)
        }
        lastValue:=previous
        for k,v:=range pack.op.Inputs{
            box:=defs[v]
            if len(pack.op.CompositeKeys[k])!=1||pack.op.CompositeKeys[k][0]!=k||
                box.block!=registered.block||box.at>=pack.at||box.op.Op!=IRBox||box.op.Span!=p.SpanNode(d.Call)||len(box.op.Inputs)!=1||
                !types.Identical(typedIRMethodSiteValueType(p,done,v),anyType){
                t.Fatal("actual ordered variadic interface element",j,k)
            }
            scalar:=defs[box.op.Inputs[0]]
            if scalar.block!=registered.block||scalar.at<=lastValue||scalar.at>=box.at||
                scalar.op.Op!=IRConst||scalar.op.Span!=p.SpanNode(d.Call.Args[k])||scalar.op.Constant==nil||
                !types.Identical(typedIRMethodSiteValueType(p,done,box.op.Inputs[0]),types.Typ[types.Int]){
                t.Fatal("actual sampled original scalar before registration",j,k)
            }
            n,ok:=constant.Int64Val(scalar.op.Constant)
            if !ok||n!=int64(2*j+k+1){t.Fatal("actual original distinct scalar value",j,k)}
            lastValue=scalar.at
        }
        previous=registered.at
    }
    if done.Blocks[done.Entry].Term.Kind!=IRReturn{t.Fatal("actual ordinary return after both deferred registrations")}
    row:=find(local,forward,IRCall)
    i:=row.op
    if i.Symbol==0||p.Symbols[i.Symbol].Object!=sprint||i.Callee!=0||!i.Ellipsis||
        len(i.Inputs)!=1||len(i.Results)!=1||checkTypedIRStockExternalInstance(p,b,i)!=nil||
        !types.Identical(typedIRMethodSiteValueType(p,local,i.Results[0]),types.Typ[types.String])||
        len(local.Params)!=1{t.Fatal("actual canonical external forwarded Sprint call")}
    sampled:=index(local)[i.Inputs[0]]
    if sampled.block!=row.block||sampled.at>=row.at||sampled.op.Op!=IRLoad||sampled.op.Span!=p.SpanNode(arg)||len(sampled.op.Places)!=1{t.Fatal("actual forwarded variadic slot sample")}
    place:=local.Places[sampled.op.Places[0]]
    if place.Kind!=IRPlaceSymbol||place.Symbol!=local.Params[0]||place.Parent!=0||place.Base!=0||place.Index!=0||
        p.Symbols[place.Symbol].Object!=noteSig.Params().At(0)||!types.Identical(typedIRMethodSiteValueType(p,local,i.Inputs[0]),packType){
        t.Fatal("actual unchanged original variadic formal forwarded without repacking")
    }
    // Intentional one-shot diagnostic: record exactly the actual first
    // compiler refusal, never merge or execute this source command.
    // An unexpected success is also reported rather than fabricated.
    defer func(){
        if v:=recover();v!=nil{
            refusal,ok:=v.(Reject)
            if !ok{panic(v)}
            t.Fatalf("actual source-only deferred variadic Sprint refusal after checked source/IR: %+v",refusal)
        }
    }()
    status:=runTypedIR(dir,".",filepath.Join(dir,"output"),"none","","omit")
    t.Fatalf("actual source-only deferred variadic Sprint ordinary return after checked source/IR: status %d",status)
}
