package compiler

import(
    "go/ast"
    "go/types"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

// Fresh maintained source-only receiver-capture regression. The
// historical signed CAS native/Rust qualification remains separate.
// This structural control proves the original sampled pointer is
// captured before the pointer variable is rebound and the retained
// callable is invoked afterwards; it never runs the authored program.
func TestTypedIRSequentialInt64CASRetainedReceiverSourceEmission(t *testing.T){
    typedIRConstantEarlyReturnRequireAtomicProfile(t,false)
    root:=t.TempDir()
    for name,data:=range map[string]string{
        "go.mod":"module example.test/atomicretained\n\ngo 1.26.0\n",
        "main.go":`package main
import "sync/atomic"
func main(){
    var a,b atomic.Int64
    a.Store(-7)
    b.Store(9)
    p:=&a
    bound:=p.CompareAndSwap
    p=&b
    println(bound(-7,12),a.Load(),b.Load(),p.Load())
}
`,
    }{
        if e:=os.WriteFile(filepath.Join(root,name),[]byte(data),0600);e!=nil{t.Fatal(e)}
    }
    p,e:=loadTypedIR(root,".","omit")
    if e!=nil||p==nil||p.Compiler==nil||p.StockProfile==nil||p.archiveSource!=nil||p.manualPlan!=nil{t.Fatal("actual ordinary retained-CAS source",e)}
    b,e:=prepareTypedIRReachableFunctions(p)
    if e!=nil||b==nil||b.Graph==nil||b.Graph.archiveCutObservation!=nil{t.Fatal("actual ordinary retained-CAS graph",e)}
    if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal(e)}
    inventory,e:=collectTypedIRInterfaceInventory(p,b);if e!=nil{t.Fatal(e)}
    roots,e:=inventory.localRoots();if e!=nil||len(roots)!=0{t.Fatal("actual ordinary local roots",e)}
    q,e:=inventory.finish();if e!=nil{t.Fatal(e)}
    stock,e:=prepareTypedIRStock(q,b);if e!=nil||stock==nil||stock.atomics==nil||stock.atomics.source==nil{t.Fatal("actual canonical sequential stock binding",e)}
    roots,e=q.dynamicMethodRoots();if e!=nil||len(roots)!=0{t.Fatal("actual ordinary dynamic roots",e)}
    if e=b.Graph.AddRoots(roots);e!=nil{t.Fatal(e)}
    if e=b.AddConcreteBodies();e!=nil{t.Fatal(e)}
    if e=q.bindDynamicMethods(b);e!=nil{t.Fatal(e)}
    if e=verifyTypedIR(p);e!=nil{t.Fatal("actual ordinary retained-CAS verified IR",e)}
    f:=p.Function(p.Entry)
    if f==nil||f.Decl==nil||f.Body!=f.Decl.Body{t.Fatal("actual generated ordinary main")}
    x:=b.Graph.Instance(f.Instance)
    if x==nil||x.Package==nil||x.Package.Info==nil{t.Fatal("actual checked package")}
    info:=x.Package.Info
    var init,capture,reassign *ast.AssignStmt
    var call *ast.CallExpr
    ast.Inspect(f.Body,func(n ast.Node)bool{
        switch n:=n.(type){
        case *ast.AssignStmt:
            if len(n.Lhs)!=1||len(n.Rhs)!=1{return true}
            id,ok:=n.Lhs[0].(*ast.Ident);if !ok{return true}
            switch id.Name{
            case "p":
                if info.Defs[id]!=nil{if init!=nil{t.Fatal("multiple pointer declarations")};init=n
                }else{if reassign!=nil{t.Fatal("multiple pointer reassignments")};reassign=n}
            case "bound":if capture!=nil{t.Fatal("multiple retained callable declarations")};capture=n
            }
        case *ast.CallExpr:
            if id,ok:=n.Fun.(*ast.Ident);ok&&id.Name=="bound"{
                if call!=nil{t.Fatal("multiple retained calls")};call=n
            }
        }
        return true
    })
    if init==nil||capture==nil||reassign==nil||call==nil{t.Fatal("actual original source pointer/capture/rebind/call")}
    ptrObj,ok:=info.Defs[init.Lhs[0].(*ast.Ident)].(*types.Var)
    callableObj,ok2:=info.Defs[capture.Lhs[0].(*ast.Ident)].(*types.Var)
    if !ok||!ok2||info.Uses[reassign.Lhs[0].(*ast.Ident)]!=ptrObj||info.Uses[call.Fun.(*ast.Ident)]!=callableObj{t.Fatal("actual checked source slot objects")}
    selector,ok:=capture.Rhs[0].(*ast.SelectorExpr)
    if !ok{t.Fatal("actual checked retained method value")}
    id,ok:=selector.X.(*ast.Ident)
    if !ok||info.Uses[id]!=ptrObj{t.Fatal("actual original source method receiver")}
    ref,ok:=b.Graph.Resolve(f.Instance,selector)
    if !ok||ref.Origin==nil||ref.Origin.Pkg()!=stock.atomics.stock||ref.Origin.Name()!="CompareAndSwap"||
        ref.Selection!=info.Selections[selector]||ref.ReceiverBase!=selector.X||ref.DynamicInterface{
        t.Fatal("actual canonical checked bound CAS source")
    }
    slots:=b.locals[f.Instance]
    ptrSlot,boundSlot:=slots[ptrObj],slots[callableObj]
    if ptrSlot==0||boundSlot==0||ptrSlot==boundSlot{t.Fatal("actual distinct pointer and callable slots")}
    type point struct{block IRBlockID; index int; i IRInstr}
    find:=func(op IROp,node ast.Node,slot IRSymbolID)point{
        count:=0
        var out point
        for _,bb:=range f.Blocks[1:]{for j,i:=range bb.Instrs{
            if i.Op!=op||i.Span!=p.SpanNode(node){continue}
            if slot!=0{
                if len(i.Places)!=1||i.Places[0]==0||int(i.Places[0])>=len(f.Places){continue}
                place:=f.Places[i.Places[0]]
                if place.Kind!=IRPlaceSymbol||place.Symbol!=slot{continue}
            }
            out=point{bb.ID,j,i};count++
        }}
        if count!=1{t.Fatal("actual unique original checked IR point",op,count)}
        return out
    }
    address:=func(expr ast.Expr)point{
        unary,ok:=expr.(*ast.UnaryExpr)
        if !ok{t.Fatal("actual source address")}
        id,ok:=unary.X.(*ast.Ident)
        if !ok{t.Fatal("actual source addressed variable")}
        obj,ok:=info.Uses[id].(*types.Var)
        if !ok||slots[obj]==0{t.Fatal("actual checked address slot")}
        return find(IRAddress,expr,slots[obj])
    }
    first,last:=address(init.Rhs[0]),address(reassign.Rhs[0])
    initStore:=find(IRStore,init,ptrSlot)
    sample:=find(IRLoad,selector,ptrSlot)
    bound:=find(IRMethodRef,selector,0)
    boundStore:=find(IRStore,capture,boundSlot)
    rebind:=find(IRStore,reassign,ptrSlot)
    boundLoad:=find(IRLoad,call.Fun,boundSlot)
    invoke:=find(IRCall,call,0)
    ordered:=[]point{first,initStore,sample,bound,boundStore,last,rebind,boundLoad,invoke}
    for j,at:=range ordered{
        if at.block!=first.block||j>0&&at.index<=ordered[j-1].index{t.Fatal("actual receiver sample/capture precedes source pointer reassignment and retained call")}
    }
    if len(first.i.Results)!=1||len(last.i.Results)!=1||first.i.Places[0]==last.i.Places[0]||
        f.Places[first.i.Places[0]].Symbol==f.Places[last.i.Places[0]].Symbol||
        len(initStore.i.Inputs)!=1||initStore.i.Inputs[0]!=first.i.Results[0]||
        len(sample.i.Results)!=1||len(bound.i.Inputs)!=1||bound.i.Inputs[0]!=sample.i.Results[0]||
        len(bound.i.Results)!=1||len(boundStore.i.Inputs)!=1||boundStore.i.Inputs[0]!=bound.i.Results[0]||
        len(rebind.i.Inputs)!=1||rebind.i.Inputs[0]!=last.i.Results[0]||
        len(boundLoad.i.Results)!=1||invoke.i.Callee!=boundLoad.i.Results[0]{
        t.Fatal("actual original receiver/callable SSA and distinct later pointer")
    }
    plan,e:=stock.atomics.checkInt64Ref(f,bound.i)
    if e!=nil||plan==nil||plan.op!="CompareAndSwap"{t.Fatal("actual canonical retained Int64 CAS",e)}
    emitter:=irRustEmitter{p:p,fn:f,interfaces:q}
    snippet,handled,e:=stock.atomics.int64Instruction(emitter,bound.i)
    want:="let receiver = ("+emitter.value(sample.i.Results[0])+").clone(); "
    cas:="let matched = slot.load() == arguments.0; if matched { slot.store(arguments.1); } matched"
    if e!=nil||!handled||!strings.Contains(snippet,want)||!strings.Contains(snippet,"move |arguments:")||!strings.Contains(snippet,"receiver.deref_place()")||!strings.Contains(snippet,cas)||
        strings.Index(snippet,want)>=strings.Index(snippet,"move |arguments:"){
        t.Fatal("actual retained emitter must capture sampled pointer before moving it into callable",e)
    }
    if e=emitTypedIR(p,q);e!=nil{t.Fatal("actual ordinary retained-CAS Rust emission",e)}
    found:=false
    for path,data:=range p.Compiler.files{if strings.HasSuffix(path,".rs")&&strings.Contains(string(data),snippet){found=true;break}}
    if !found{t.Fatal("actual generated Rust missing exact retained receiver capture")}
}
