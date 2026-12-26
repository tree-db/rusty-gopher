package compiler

import (
    "go/ast"
    "go/token"
    "go/types"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

const typedIRRetainedComputedFreshSource="package main\nimport \"sync/atomic\"\ntype Value struct{n int}\n"+
        "func main(){slots:=make([]atomic.Pointer[Value],4);a:=&Value{n:7};b:=&Value{n:9};i:=0;step:=2;"+
        "slots[(i+step)%4].Store(a);bound:=slots[(i+step)%4].CompareAndSwap;saved:=&slots[(i+step)%4];"+
        "i=2;step=1;println(\"retained\",bound(a,b),saved.Load()==b,saved==&slots[2],saved!=&slots[(i+step)%4]);"+
        "println(\"saved-swap\",saved.Swap(a)==b,slots[2].Load()==a,slots[3].Load()==nil)}\n"

// Fresh maintained ordinary source/IR/emitter coverage for evaluated
// computed owner-index receiver/address capture. This is separate
// from the historical authored native/Rust parity fixture.
func TestTypedIRSequentialAtomicPointerRetainedComputedIndexSource(t *testing.T){
    typedIRConstantEarlyReturnRequireAtomicProfile(t,false)
    root:=t.TempDir()
    source:=typedIRRetainedComputedFreshSource
    if e:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/retainedcomputedindex\n\ngo 1.26.0\n"),0600);e!=nil{t.Fatal(e)}
    if e:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(source),0600);e!=nil{t.Fatal(e)}
    p,b,q,stock,e:=typedIRRecursiveAcyclicSourcePrepare(root)
    if e!=nil||p==nil||b==nil||q==nil||stock==nil||stock.atomics==nil{t.Fatal("actual checked retained index source/IR",e)}
    atomics:=stock.atomics
    var f *IRFunction
    for _,candidate:=range p.Functions{
        if candidate!=nil&&candidate.Decl!=nil&&candidate.Decl.Name!=nil&&candidate.Decl.Name.Name=="main"{
            if f!=nil{t.Fatal("different actual main frame census")};f=candidate
        }
    }
    if f==nil{t.Fatal("missing actual ordinary caller")}
    caller:=b.Graph.Instance(f.Instance)
    if caller==nil||caller.Decl!=f.Decl||caller.Package==nil||caller.Package.Info==nil{t.Fatal("missing actual checked caller source")}
    info:=caller.Package.Info
    var boundDecl,savedDecl ast.Node
    var boundSelector,savedSelector,swapSelector *ast.SelectorExpr
    var savedAddress *ast.UnaryExpr
    var boundCall *ast.CallExpr
    var boundObj,savedObj *types.Var
    var writes []*ast.AssignStmt
    ast.Inspect(f.Body,func(n ast.Node)bool{
        switch a:=n.(type){
        case *ast.AssignStmt:
            if len(a.Lhs)!=1||len(a.Rhs)!=1{return true}
            id,ok:=a.Lhs[0].(*ast.Ident);if !ok{return true}
            if a.Tok==token.DEFINE{
                switch id.Name{
                case "bound":
                    boundDecl=a;boundObj,_=info.Defs[id].(*types.Var)
                    boundSelector,_=a.Rhs[0].(*ast.SelectorExpr)
                case "saved":
                    savedDecl=a;savedObj,_=info.Defs[id].(*types.Var)
                    savedAddress,_=a.Rhs[0].(*ast.UnaryExpr)
                }
            }else if a.Tok==token.ASSIGN&&(id.Name=="i"||id.Name=="step"){writes=append(writes,a)}
        case *ast.CallExpr:
            switch x:=a.Fun.(type){
            case *ast.Ident:if x.Name=="bound"{boundCall=a}
            case *ast.SelectorExpr:
                if id,ok:=x.X.(*ast.Ident);ok&&id.Name=="saved"{
                    switch x.Sel.Name{case "Load":savedSelector=x;case "Swap":swapSelector=x}
                }
            }
        }
        return true
    })
    if boundDecl==nil||savedDecl==nil||boundSelector==nil||savedSelector==nil||swapSelector==nil||savedAddress==nil||
        savedAddress.Op!=token.AND||boundCall==nil||boundObj==nil||savedObj==nil||len(writes)!=2{
        t.Fatal("different actual checked retained/saved source census")
    }
    callIdent,ok:=boundCall.Fun.(*ast.Ident)
    savedIdent,ok2:=savedSelector.X.(*ast.Ident)
    swapIdent,ok3:=swapSelector.X.(*ast.Ident)
    if !ok||!ok2||!ok3||info.Uses[callIdent]!=boundObj||info.Uses[savedIdent]!=savedObj||info.Uses[swapIdent]!=savedObj{t.Fatal("actual same original stored receiver objects")}
    boundIndex,ok:=boundSelector.X.(*ast.IndexExpr)
    savedIndex,ok2:=savedAddress.X.(*ast.IndexExpr)
    if !ok||!ok2||boundIndex==savedIndex{t.Fatal("actual distinct computed source address samples")}
    proof,e:=atomics.pointerSliceFrame(f)
    if e!=nil||proof==nil{t.Fatal("actual stable sampled owner/index source/IR",e)}
    type site struct{block IRBlockID;at int;instr IRInstr}
    sample:=func(index *ast.IndexExpr,sourceNode ast.Node)site{
        var placeID IRPlaceID;count:=0
        for id,x:=range proof.indices{if x==index{placeID=id;count++}}
        if count!=1||placeID==0||int(placeID)>=len(f.Places){t.Fatal("actual one indexed source place")}
        pl:=f.Places[placeID]
        if pl.Kind!=IRPlaceIndex||pl.Span!=p.SpanNode(index)||pl.Index==0{t.Fatal("actual evaluated computed indexed place")}
        var out site;count=0
        for _,bb:=range f.Blocks[1:]{for j,i:=range bb.Instrs{
            if i.Op==IRAddress&&len(i.Places)==1&&i.Places[0]==placeID{
                if i.Span!=p.SpanNode(sourceNode)||len(i.Results)!=1{t.Fatal("actual original sampled indexed address")}
                out=site{bb.ID,j,i};count++
            }
        }}
        if count!=1{return site{}}
        return out
    }
    boundSample,savedSample:=sample(boundIndex,boundSelector),sample(savedIndex,savedAddress)
    if boundSample.block!=f.Entry||savedSample.block!=f.Entry||boundSample.at>=savedSample.at{t.Fatal("actual sampled receiver/address order")}
    entry:=f.Blocks[f.Entry].Instrs
    if boundSample.at+1>=len(entry){t.Fatal("actual missing bound MethodRef")}
    method:=entry[boundSample.at+1]
    if method.Op!=IRMethodRef||method.Span!=p.SpanNode(boundSelector)||len(method.Inputs)!=1||
        method.Inputs[0]!=boundSample.instr.Results[0]||len(method.Results)!=1{t.Fatal("bound method must capture the actual sampled computed address")}
    methodPlan,e:=atomics.checkPointerRef(f,method)
    if e!=nil||methodPlan==nil||methodPlan.op!="CompareAndSwap"||atomics.checkPointerLocalCallable(f,method)!=nil{t.Fatal("actual retained canonical callable custody",e)}
    boundSlot,savedSlot:=b.locals[f.Instance][boundObj],b.locals[f.Instance][savedObj]
    if boundSlot==0||savedSlot==0||boundSlot==savedSlot{t.Fatal("actual distinct retained local slots")}
    storeAt:=func(slot IRSymbolID,value IRValueID,sourceNode ast.Node)int{
        found,at:=0,-1
        for j,i:=range entry{
            if i.Op!=IRStore||len(i.Inputs)!=1||len(i.Places)!=1||i.Inputs[0]!=value||i.Span!=p.SpanNode(sourceNode){continue}
            if f.Places[i.Places[0]].Kind!=IRPlaceSymbol||f.Places[i.Places[0]].Symbol!=slot{t.Fatal("different actual stored sampled receiver slot")}
            found++;at=j
        }
        if found!=1{t.Fatal("actual unique retained sampled value store")}
        return at
    }
    boundStore:=storeAt(boundSlot,method.Results[0],boundDecl)
    savedStore:=storeAt(savedSlot,savedSample.instr.Results[0],savedDecl)
    if boundStore<=boundSample.at+1||savedStore<=savedSample.at{t.Fatal("actual stored capture order")}
    lastWrite:=-1
    for _,write:=range writes{
        id:=write.Lhs[0].(*ast.Ident)
        obj,_:=info.Uses[id].(*types.Var);slot:=b.locals[f.Instance][obj]
        found:=0
        for j,i:=range entry{
            if i.Op==IRStore&&i.Span==p.SpanNode(write)&&len(i.Places)==1&&f.Places[i.Places[0]].Symbol==slot{
                if j<=boundStore||j<=savedStore{t.Fatal("actual index reassignment before address capture")}
                found++;if j>lastWrite{lastWrite=j}
            }
        }
        if slot==0||found!=1{t.Fatal("actual index reassignment census")}
    }
    loadSlot:=func(value IRValueID,slot IRSymbolID,sourceNode ast.Node,callAt int){
        found:=0
        for j,i:=range entry{
            if i.Op==IRLoad&&len(i.Results)==1&&i.Results[0]==value&&i.Span==p.SpanNode(sourceNode)&&len(i.Places)==1{
                if f.Places[i.Places[0]].Kind!=IRPlaceSymbol||f.Places[i.Places[0]].Symbol!=slot||j<=lastWrite||j>=callAt{
                    t.Fatal("actual stored original sampled value must be loaded after index reassignments")
                }
                found++
            }
        }
        if found!=1{t.Fatal("actual unique later retained slot load")}
    }
    calls,savedMethods:=0,0
    for j,i:=range entry{
        if i.Op==IRCall&&i.Span==p.SpanNode(boundCall){
            if i.Callee==0{t.Fatal("actual retained invocation lacks sampled callable load")}
            loadSlot(i.Callee,boundSlot,callIdent,j);calls++
        }
        if i.Op==IRMethodRef&&(i.Span==p.SpanNode(savedSelector)||i.Span==p.SpanNode(swapSelector)){
            if len(i.Inputs)!=1{t.Fatal("actual saved receiver sample")}
            // Implicit pointer receiver is sampled at the method
            // selector span by the common checked lowerer.
            selector:=savedSelector
            if i.Span==p.SpanNode(swapSelector){selector=swapSelector}
            loadSlot(i.Inputs[0],savedSlot,selector,j);savedMethods++
            plan,e:=atomics.checkPointerRef(f,i)
            if e!=nil||plan==nil||plan.op!=selector.Sel.Name{t.Fatal("actual saved pointer receiver proof",e)}
        }
    }
    if calls!=1||savedMethods!=2{t.Fatal("actual retained invocation and saved method census")}
    emitter:=irRustEmitter{p:p,fn:f,interfaces:q}
    code,handled,e:=atomics.pointerInstruction(emitter,method)
    clone,closure:=strings.Index(code,".clone()"),strings.Index(code,"move |arguments")
    if e!=nil||!handled||clone<0||closure<=clone{t.Fatal("actual renderer must retain the sampled computed pointer before callable closure",e)}
    if e=emitTypedIR(p,q);e!=nil{t.Fatal("actual ordinary emitted source",e)}
    found:=false
    for path,data:=range p.Compiler.files{if strings.HasSuffix(path,".rs")&&strings.Contains(string(data),code){found=true;break}}
    if !found{t.Fatal("actual retained sampled address renderer missing from emitted Rust")}
}
