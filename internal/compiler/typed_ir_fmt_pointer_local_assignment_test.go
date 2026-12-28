package compiler

import (
    "go/ast"
    "go/types"
    "strings"
    "testing"
)

// Neither the caller nor this pointer String method is an application-
// specific provider. The checked pointer slot survives two branch
// joins and a counted loop, with only ordinary allocated stores.
func TestTypedIRFmtCheckedPointerLocalAcrossControl(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    const source=`package main
import "fmt"
type Note struct{ N int }
func(p *Note) String()string{return "note"}
func(p *Note) Touch(n int){p.N=n;println(p.N)}
func(p *Note) Other(n int){p.N=-n;println(p.N)}
func main(){
    stop:=false
    if stop{return}
    p:=&Note{}
    other:=&Note{}
    _=other
    choose:=true
    if choose{p=&Note{}}else{p=new(Note)}
    other.Other(1)
    p.Touch(7)
    fmt.Println(p)
    println(p.N,other.N)
    for turn:=0;turn<2;turn++{
        p=new(Note)
        if turn==1{p=&Note{}}
        p.Touch(turn+1)
        fmt.Println(p)
        println(p.N,other.N)
    }
}
`
    p:=readableStraightActualSource(t,source)
    q,stock,e:=typedIRErrorsJoinPrepareOrdinary(p)
    if e!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual ordinary pointer formatter source",e)}
    if e=emitTypedIR(p,q);e!=nil{t.Fatal("actual ordinary pointer formatter source refused",e)}
    f:=readableStraightActualFunction(t,p,"main")
    info:=p.SourcePackage(f.Package).Info
    var local,alternate *types.Var
    var firstCall,firstMethod,otherMethod *ast.CallExpr
    var earlyReturn *ast.ReturnStmt
    var firstAllocation,changedAllocation *ast.AssignStmt
    ast.Inspect(f.Body,func(n ast.Node)bool{
        switch x:=n.(type){
        case *ast.AssignStmt:
            if len(x.Lhs)!=1||len(x.Rhs)!=1{return true}
            id,ok:=x.Lhs[0].(*ast.Ident);if !ok{return true}
            if id.Name=="p"&&x.Tok.String()==":="{
                local,_=info.Defs[id].(*types.Var);firstAllocation=x
            }else if id.Name=="other"&&x.Tok.String()==":="{alternate,_=info.Defs[id].(*types.Var)
            }else if id.Name=="p"&&x.Tok.String()=="="&&changedAllocation==nil{changedAllocation=x}
        case *ast.CallExpr:
            s,ok:=x.Fun.(*ast.SelectorExpr)
            if ok&&s.Sel.Name=="Println"&&firstCall==nil{firstCall=x}
            if ok&&s.Sel.Name=="Touch"&&firstMethod==nil{firstMethod=x}
            if ok&&s.Sel.Name=="Other"&&otherMethod==nil{otherMethod=x}
        case *ast.ReturnStmt:
            if earlyReturn==nil{earlyReturn=x}
        }
        return true
    })
    if local==nil||alternate==nil||firstMethod==nil||otherMethod==nil||firstCall==nil||len(firstCall.Args)!=1||earlyReturn==nil||firstAllocation==nil||changedAllocation==nil{
        t.Fatal("missing distinct original source pointer controls")
    }
    var slot,other IRSymbolID
    for _,id:=range f.Locals{
        if p.Symbols[id].Object==local{slot=id}
        if p.Symbols[id].Object==alternate{other=id}
    }
    if slot==0||other==0||slot==other||p.Symbols[slot].Type!=p.Symbols[other].Type{
        t.Fatal("missing actual canonical distinct pointer slot")
    }
    var targetValue,initialValue IRValueID
    var targetBlock,returnBlock IRBlockID
    var targetPlace *IRPlace
    var editedStore *IRInstr
    var sampledMethod,alternateMethod,sampledLoad,sampledCall *IRInstr
    allocations:=map[IROp]int{}
    for _,b:=range f.Blocks[1:]{
        if b.Term.Span==p.SpanNode(earlyReturn){
            if returnBlock!=0||b.Term.Kind!=IRReturn||len(b.Term.Inputs)!=0||len(b.Term.Targets)!=0{t.Fatal("different original early return")}
            returnBlock=b.ID
        }
        for j:=range b.Instrs{
            op:=&b.Instrs[j]
            if (op.Op==IRComposite||op.Op==IRNew)&&op.Type==p.Symbols[slot].Type{allocations[op.Op]++}
            if op.Op==IRLoad&&op.Span==p.SpanNode(firstCall.Args[0])&&len(op.Places)==1&&len(op.Results)==1&&
                f.Places[op.Places[0]].Symbol==slot{
                if targetValue!=0{t.Fatal("duplicate actual pointer format sample")};targetValue=op.Results[0];targetBlock=b.ID
                targetPlace=&f.Places[op.Places[0]]
            }
            if op.Op==IRMethodRef&&op.Span==p.SpanNode(firstMethod.Fun){
                if sampledMethod!=nil{t.Fatal("duplicate actual local method formation")};sampledMethod=op
            }
            if op.Op==IRMethodRef&&op.Span==p.SpanNode(otherMethod.Fun){
                if alternateMethod!=nil{t.Fatal("duplicate actual alternate local method formation")};alternateMethod=op
            }
            if op.Op==IRLoad&&op.Span==p.SpanNode(firstMethod.Fun){
                if sampledLoad!=nil{t.Fatal("duplicate actual local method receiver load")};sampledLoad=op
            }
            if op.Op==IRCall&&op.Span==p.SpanNode(firstMethod){
                if sampledCall!=nil{t.Fatal("duplicate actual local direct method call")};sampledCall=op
            }
            if op.Op==IRStore&&len(op.Places)==1&&len(op.Inputs)==1&&f.Places[op.Places[0]].Symbol==slot{
                if op.Span==p.SpanNode(firstAllocation){
                    if initialValue!=0{t.Fatal("duplicate actual initial allocation")};initialValue=op.Inputs[0]
                }
                if op.Span==p.SpanNode(changedAllocation){
                    if editedStore!=nil{t.Fatal("duplicate actual selected replacement")};editedStore=op
                }
            }
        }
    }
    if sampledMethod==nil||alternateMethod==nil||sampledLoad==nil||sampledCall==nil||
        len(sampledMethod.Inputs)!=1||len(alternateMethod.Inputs)!=1||len(sampledLoad.Results)!=1||len(sampledLoad.Places)!=1||
        sampledMethod.Inputs[0]!=sampledLoad.Results[0]||sampledCall.Callee!=sampledMethod.Results[0]||
        sampledMethod.Symbol==alternateMethod.Symbol||sampledMethod.Instance==alternateMethod.Instance||
        sampledMethod.Type!=alternateMethod.Type||sampledLoad.Span==f.Places[sampledLoad.Places[0]].Span{
        t.Fatal("different actual selector-wide local pointer method custody")
    }
    if targetValue==0||targetPlace==nil||targetBlock==0||returnBlock==0||initialValue==0||editedStore==nil||
        editedStore.Inputs[0]==initialValue||allocations[IRComposite]!=4||allocations[IRNew]!=2{
        t.Fatal("different actual ordinary composite/new and local source custody",allocations)
    }
    check:=func()(bool,bool){
        d,err:=q.nativeFmtDomainCensus(f);if err!=nil{t.Fatal(err)}
        return d.checkedPointerLocalAssignment(targetValue,slot),d.pointerNonNil(targetValue,map[IRValueID]bool{})
    }
    if exact,admitted:=check();!exact||!admitted{t.Fatal("actual source checked pointer control was refused")}
    reject:=func(label string,edit,restore func()){
        t.Helper()
        edit()
        ordinary:=verifyTypedIR(p)
        exact,admitted:=check()
        restore()
        restoredExact,restoredAdmitted:=check()
        if ordinary!=nil||exact||admitted||!restoredExact||!restoredAdmitted||verifyTypedIR(p)!=nil{
            t.Fatalf("different verifier-valid copied pointer %s rejection/restoration ordinary=%v exact=%v admitted=%v",label,ordinary,exact,admitted)
        }
    }
    methodInput:=sampledMethod.Inputs[0]
    reject("same-type earlier method receiver",func(){sampledMethod.Inputs[0]=alternateMethod.Inputs[0]},func(){sampledMethod.Inputs[0]=methodInput})
    oldSymbol,oldInstance:=sampledMethod.Symbol,sampledMethod.Instance
    reject("same-ABI different local method target",func(){sampledMethod.Symbol,sampledMethod.Instance=alternateMethod.Symbol,alternateMethod.Instance},func(){sampledMethod.Symbol,sampledMethod.Instance=oldSymbol,oldInstance})
    oldCallee:=sampledCall.Callee
    reject("different already sampled callee",func(){sampledCall.Callee=alternateMethod.Results[0]},func(){sampledCall.Callee=oldCallee})
    oldOpSpan,oldValueSpan:=sampledLoad.Span,f.Values[methodInput].Span
    receiverSpan:=f.Places[sampledLoad.Places[0]].Span
    reject("selector sample shortened to receiver identifier",func(){sampledLoad.Span=receiverSpan;f.Values[methodInput].Span=receiverSpan},func(){sampledLoad.Span=oldOpSpan;f.Values[methodInput].Span=oldValueSpan})
    reject("same-type different local slot",func(){targetPlace.Symbol=other},func(){targetPlace.Symbol=slot})
    store:=editedStore.Inputs[0]
    reject("earlier same-type allocation",func(){editedStore.Inputs[0]=initialValue},func(){editedStore.Inputs[0]=store})
    original:=f.Blocks[returnBlock].Term
    changed:=original;changed.Kind=IRJump;changed.UseResultSlots=false;changed.Targets=[]IRBlockID{targetBlock}
    reject("reachable uninitialized bypass",func(){f.Blocks[returnBlock].Term=changed},func(){f.Blocks[returnBlock].Term=original})
    // Native and Go-free Rust debug/release only after the real checked
    // original neutral source and emitter succeeded, never the old app.
    typedIRNumericProductionParityExactStreams(t,"example.test/pointer-local-control",source,"note\nnote\nnote\n","-1\n7\n7 -1\n1\n1 -1\n2\n2 -1\n")
}

func TestTypedIRFmtCheckedPointerLocalAdjacentRefusals(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    const head=`package main
import "fmt"
type Note struct{ N int }
func(p *Note) String()string{return "note"}
`
    for _,row:=range []struct{name,body string}{
        {"missing-path",`func main(){var p *Note;choose:=false;if choose{p=&Note{}};fmt.Println(p)}`},
        {"nil-replacement",`func main(){p:=&Note{};choose:=false;if choose{p=nil};fmt.Println(p)}`},
        {"escaped-slot",`func main(){p:=&Note{};alias:=&p;choose:=true;if choose{*alias=new(Note)};fmt.Println(p)}`},
        {"nonempty-composite",`func main(){p:=&Note{N:7};choose:=true;if choose{p=&Note{N:9}};fmt.Println(p)}`},
    }{t.Run(row.name,func(t *testing.T){
        p:=readableStraightActualSource(t,head+row.body)
        q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
        if err==nil{err=emitTypedIR(p,q)}
        if err==nil||!strings.Contains(err.Error(),"possibly nil dynamic pointer method receiver"){
            t.Fatal("different exact ordinary pointer boundary",err)
        }
    })}
}


// FieldVal remains an ordinary identifier-span receiver load even when
// its selected field has a function signature. This is an actual
// checked-source/verified-IR pointer classification test only; no
// provider, callable-field emission or runtime authority is inferred.
func TestTypedIRFmtCheckedPointerLocalFunctionFieldOrdinarySource(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    const source=`package main
type Note struct{ N int; Callback func() }
func ping(){println(9)}
func main(){
 p:=&Note{}
 choose:=true
 if choose{p=&Note{}}else{p=new(Note)}
 p.Callback=ping
 p.Callback()
 println(p.N)
}
`
    p:=readableStraightActualSource(t,source)
    binding,e:=prepareTypedIRReachableFunctions(p);if e!=nil{t.Fatal("actual concrete source",e)}
    if e=lowerTypedIRInstances(p,binding);e!=nil{t.Fatal("actual ordinary function field lowering",e)}
    if e=verifyTypedIR(p);e!=nil{t.Fatal("actual ordinary function field IR",e)}
    f:=readableStraightActualFunction(t,p,"main")
    info:=p.SourcePackage(f.Package).Info
    var callback,target *ast.Ident
    var callbackSelector *ast.SelectorExpr
    ast.Inspect(f.Body,func(n ast.Node)bool{
        switch x:=n.(type){
        case *ast.CallExpr:
            if selected,ok:=x.Fun.(*ast.SelectorExpr);ok&&selected.Sel.Name=="Callback"{
                if callback!=nil||info.Selections[selected]==nil||info.Selections[selected].Kind()!=types.FieldVal{t.Fatal("different actual checked function-valued field")}
                callback,_=selected.X.(*ast.Ident);callbackSelector=selected
            }
        case *ast.SelectorExpr:
            if x.Sel.Name=="N"{if target!=nil{t.Fatal("duplicate actual direct field read")};target,_=x.X.(*ast.Ident)}
        }
        return true
    })
    if callback==nil||target==nil||callbackSelector==nil||info.Uses[callback]!=info.Uses[target]{t.Fatal("different checked local field receiver")}
    obj,ok:=info.Uses[target].(*types.Var);if !ok{t.Fatal("different checked local receiver object")}
    slot:=binding.locals[f.Instance][obj]
    if slot==0{t.Fatal("missing actual canonical local slot")}
    var sample,callLoad *IRInstr
    for _,block:=range f.Blocks[1:]{for j:=range block.Instrs{
        op:=&block.Instrs[j]
        if op.Op!=IRLoad||len(op.Places)!=1||len(op.Results)!=1||f.Places[op.Places[0]].Symbol!=slot{continue}
        switch op.Span{
        case p.SpanNode(callback):
            if callLoad!=nil{t.Fatal("duplicate ordinary callback receiver read")};callLoad=op
        case p.SpanNode(target):
            if sample!=nil{t.Fatal("duplicate ordinary target receiver read")};sample=op
        }
    }}
    if sample==nil||callLoad==nil||f.Places[callLoad.Places[0]].Span!=p.SpanNode(callback)||
        f.Values[callLoad.Results[0]].Span!=p.SpanNode(callback){t.Fatal("different actual ordinary identifier-span field receiver")}
    // Census is invoked specifically for source/IR classification. No
    // complete provider planner or emitter is constructed here.
    planner:=&typedIRInterfacePlanner{program:p,familyBindings:binding}
    check:=func()bool{
        d,e:=planner.nativeFmtDomainCensus(f);if e!=nil{t.Fatal(e)}
        return d.checkedPointerLocalAssignment(sample.Results[0],slot)
    }
    if !check(){t.Fatal("ordinary checked function field read wrongly invalidates local allocation proof")}
    original:=callLoad.Span;value:=callLoad.Results[0];originalValue:=f.Values[value].Span
    callLoad.Span=p.SpanNode(callbackSelector);f.Values[value].Span=callLoad.Span
    ordinary:=verifyTypedIR(p);accepted:=check()
    callLoad.Span=original;f.Values[value].Span=originalValue
    if ordinary!=nil||accepted||!check()||verifyTypedIR(p)!=nil{
        t.Fatal("field receiver borrowed a copied MethodVal span or failed restoration",ordinary,accepted)
    }
}
