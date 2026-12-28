package compiler

import (
    "go/ast"
    "go/constant"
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
func main(){
    stop:=false
    if stop{return}
    p:=&Note{}
    other:=&Note{}
    _=other
    choose:=true
    if choose{p=&Note{}}else{p=new(Note)}
    fmt.Println(p)
    for turn:=0;turn<2;turn++{
        p=new(Note)
        if turn==1{p=&Note{}}
        fmt.Println(p)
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
    var firstCall *ast.CallExpr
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
        case *ast.ReturnStmt:
            if earlyReturn==nil{earlyReturn=x}
        }
        return true
    })
    if local==nil||alternate==nil||firstCall==nil||len(firstCall.Args)!=1||earlyReturn==nil||firstAllocation==nil||changedAllocation==nil{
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
    reject("same-type different local slot",func(){targetPlace.Symbol=other},func(){targetPlace.Symbol=slot})
    store:=editedStore.Inputs[0]
    reject("earlier same-type allocation",func(){editedStore.Inputs[0]=initialValue},func(){editedStore.Inputs[0]=store})
    original:=f.Blocks[returnBlock].Term
    changed:=original;changed.Kind=IRJump;changed.UseResultSlots=false;changed.Targets=[]IRBlockID{targetBlock}
    reject("reachable uninitialized bypass",func(){f.Blocks[returnBlock].Term=changed},func(){f.Blocks[returnBlock].Term=original})
    // Native and Go-free Rust debug/release only after the real checked
    // original neutral source and emitter succeeded, never the old app.
    typedIRNumericProductionParityExactStreams(t,"example.test/pointer-local-control",source,"note\nnote\nnote\n","")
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
        {"unproved-computed-field",`func value()int{return 7};func main(){p:=&Note{N:value()};choose:=true;if choose{p=&Note{N:9}};fmt.Println(p)}`},
    }{t.Run(row.name,func(t *testing.T){
        p:=readableStraightActualSource(t,head+row.body)
        q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
        if err==nil{err=emitTypedIR(p,q)}
        if err==nil||!strings.Contains(err.Error(),"possibly nil dynamic pointer method receiver"){
            t.Fatal("different exact ordinary pointer boundary",err)
        }
    })}
}

func TestTypedIRFmtCheckedNonemptyPointerLocalGeneric(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    // Distinct concrete generic instantiation with two original blank
    // receiver parameters. Its constant method already has a total
    // source proof; only the nonempty private allocation needs the
    // new nonnil receipt. No generic method body/catcher authority.
    const source=`package main
import "fmt"
type Duo[A any,B any] struct{First,Spare A;Last B}
func(p *Duo[_,_])String()string{return "duo"}
func main(){
 first,spare:="first","spare"
 println(spare)
 var nilPointer *Duo[string,int]
 _=nilPointer
 other:=&Duo[string,int]{First:spare,Last:9}
 _=other
 first="reassigned"
 latest:="latest"
 latest="final"
 first=latest
 p:=&Duo[string,int]{First:first,Last:7}
 fmt.Println(p)
}
`
    p:=readableStraightActualSource(t,source)
    q,stock,e:=typedIRErrorsJoinPrepareOrdinary(p)
    if e!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual generic nonempty pointer local source",e)}
    f:=readableStraightActualFunction(t,p,"main")
    info:=p.SourcePackage(f.Package).Info
    var slot,other,nilSlot,spareSlot,firstSlot,latestSlot IRSymbolID
    for _,id:=range f.Locals{
        row:=p.Symbols[id]
        switch row.Name{
        case "p":slot=id
        case "other":other=id
        case "nilPointer":nilSlot=id
        case "spare":spareSlot=id
        case "first":firstSlot=id
        case "latest":latestSlot=id
        }
    }
    if slot==0||other==0||nilSlot==0||spareSlot==0||firstSlot==0||latestSlot==0||p.Symbols[slot].Type!=p.Symbols[other].Type||p.Symbols[slot].Type!=p.Symbols[nilSlot].Type{
        t.Fatal("missing actual distinct canonical instantiated local slots")
    }
    var formatArg *ast.Ident
    ast.Inspect(f.Body,func(n ast.Node)bool{
        c,ok:=n.(*ast.CallExpr);if !ok{return true}
        sel,ok:=c.Fun.(*ast.SelectorExpr)
        if ok&&sel.Sel.Name=="Println"&&len(c.Args)==1{
            formatArg,_=ast.Unparen(c.Args[0]).(*ast.Ident)
        }
        return true
    })
    if formatArg==nil||info.Uses[formatArg]!=p.Symbols[slot].Object{t.Fatal("missing actual local pointer formatter argument")}
    var sample,nilValue,spareValue IRValueID
    var targetPlace *IRPlace
    var store,allocation *IRInstr
    var allocationValue IRValueID
    for bi:=range f.Blocks[1:]{
        block:=&f.Blocks[bi+1]
        for j:=range block.Instrs{
            op:=&block.Instrs[j]
            if op.Op==IRLoad&&len(op.Places)==1&&len(op.Results)==1{
                place:=&f.Places[op.Places[0]]
                switch place.Symbol{
                case slot:
                    if op.Span==p.SpanNode(formatArg){sample=op.Results[0];targetPlace=place}
                case nilSlot:nilValue=op.Results[0]
                case spareSlot:
                    if spareValue==0{spareValue=op.Results[0]}
                }
            }
            if op.Op==IRStore&&len(op.Places)==1&&len(op.Inputs)==1&&f.Places[op.Places[0]].Symbol==slot{
                if store!=nil{t.Fatal("duplicate exact local allocation store")}
                allocationValue=op.Inputs[0];store=op
            }
        }
    }
    for bi:=range f.Blocks[1:]{
        block:=&f.Blocks[bi+1]
        for j:=range block.Instrs{
            op:=&block.Instrs[j]
            if op.Op==IRComposite&&len(op.Results)==1&&op.Results[0]==allocationValue{allocation=op}
        }
    }
    if sample==0||nilValue==0||spareValue==0||targetPlace==nil||store==nil||allocation==nil||
        len(allocation.Inputs)!=2||len(allocation.CompositeKeys)!=2||len(allocation.CompositeKeys[0])!=1||len(allocation.CompositeKeys[1])!=1||
        allocation.CompositeKeys[0][0]!=0||allocation.CompositeKeys[1][0]!=2{t.Fatal("different actual concrete nonempty allocation/field sample")}
    check:=func()(bool,bool){
        domain,err:=q.nativeFmtDomainCensus(f);if err!=nil{t.Fatal(err)}
        return domain.checkedPointerLocalAssignment(sample,slot),domain.pointerNonNil(sample,map[IRValueID]bool{})
    }
    if exact,admitted:=check();!exact||!admitted{t.Fatal("actual checked nonempty generic local pointer allocation refused")}
    reject:=func(label string,edit,restore func()){
        t.Helper();edit();ordinary:=verifyTypedIR(p);exact,admitted:=check();restore();a,b:=check()
        if ordinary!=nil||exact||admitted||!a||!b||verifyTypedIR(p)!=nil{
            t.Fatal("ordinary-valid copied nonempty pointer source not refused/restored",label,ordinary,exact,admitted,a,b)
        }
    }
    key:=allocation.CompositeKeys[0][0]
    reject("same-type adjacent concrete field key",func(){allocation.CompositeKeys[0][0]=1},func(){allocation.CompositeKeys[0][0]=key})
    input:=allocation.Inputs[0]
    reject("same-type alternate previously sampled field source",func(){allocation.Inputs[0]=spareValue},func(){allocation.Inputs[0]=input})
    reject("same-type alternate pointer local slot",func(){targetPlace.Symbol=other},func(){targetPlace.Symbol=slot})
    initial:=store.Inputs[0]
    reject("same-type actual nil pointer store",func(){store.Inputs[0]=nilValue},func(){store.Inputs[0]=initial})
    // Preserve the exact canonical load ID, span and whole local
    // place, but move it before the last source reassignment. This is
    // a valid ordinary SSA frame (the earlier initialized local still
    // exists), yet the source field must observe the later Store.
    var selectedBlock *IRBlock
    lastStoreRow,fieldRow:=-1,-1
    for bi:=range f.Blocks[1:]{
        block:=&f.Blocks[bi+1]
        priorStore:=-1
        for j,op:=range block.Instrs{
            if op.Op==IRStore&&len(op.Places)==1&&f.Places[op.Places[0]].Symbol==firstSlot{priorStore=j}
            if op.Op==IRLoad&&len(op.Results)==1&&op.Results[0]==allocation.Inputs[0]{
                if selectedBlock!=nil||priorStore<0||j<=priorStore||len(op.Places)!=1||
                    f.Places[op.Places[0]].Symbol!=firstSlot{t.Fatal("different actual reassigned field sample")}
                selectedBlock=block;lastStoreRow=priorStore;fieldRow=j
            }
        }
    }
    if selectedBlock==nil||lastStoreRow<0||fieldRow<=lastStoreRow{t.Fatal("missing actual reassignment before pointer literal")}
    // Retarget the actual final assignment to an earlier sampled
    // same-typed local, keeping Store source span/order and target
    // slot unchanged. Ordinary SSA permits the copy; source RHS
    // identity and its exact producer must independently refuse it.
    lastStore:=&selectedBlock.Instrs[lastStoreRow]
    stored:=lastStore.Inputs[0]
    reject("same-type alternate prior reassignment RHS",func(){lastStore.Inputs[0]=spareValue},func(){lastStore.Inputs[0]=stored})
    var rhsConstant *IRInstr
    for j:=range selectedBlock.Instrs{
        op:=&selectedBlock.Instrs[j]
        if op.Op==IRConst&&op.Constant!=nil&&op.Constant.Kind()==constant.String&&constant.StringVal(op.Constant)=="reassigned"{
            if rhsConstant!=nil{t.Fatal("duplicate exact checked literal assignment")};rhsConstant=op
        }
    }
    if rhsConstant==nil{t.Fatal("missing actual literal assignment producer")}
    originalConstant:=rhsConstant.Constant
    reject("same-type checked reassignment literal changed",func(){rhsConstant.Constant=constant.MakeString("substituted")},func(){rhsConstant.Constant=originalConstant})
    originalRows:=append([]IRInstr(nil),selectedBlock.Instrs...)
    moved:=append([]IRInstr(nil),originalRows...)
    copy(moved[lastStoreRow+1:fieldRow+1],moved[lastStoreRow:fieldRow])
    moved[lastStoreRow]=originalRows[fieldRow]
    reject("same exact field Load moved before checked reassignment",func(){selectedBlock.Instrs=moved},func(){selectedBlock.Instrs=originalRows})
    // The RHS itself is a private local sample with a second checked
    // assignment. Preserve its precise SSA ID, source span and slot
    // while moving it before the source's latest Store. This exercises
    // the recursive existing chronology proof, not a new grammar.
    latestStoreRow,rhsLoadRow,latestStores:=-1,-1,0
    for j,op:=range originalRows{
        if op.Op==IRStore&&len(op.Places)==1&&f.Places[op.Places[0]].Symbol==latestSlot{latestStoreRow=j;latestStores++}
        if op.Op==IRLoad&&len(op.Results)==1&&op.Results[0]==stored{
            if len(op.Places)!=1||f.Places[op.Places[0]].Symbol!=latestSlot{t.Fatal("different actual nested checked RHS load")}
            rhsLoadRow=j
        }
    }
    if latestStores!=2||latestStoreRow<0||rhsLoadRow<=latestStoreRow||rhsLoadRow>=lastStoreRow{t.Fatal("missing actual latest reassignment before nested RHS sample")}
    movedRHS:=append([]IRInstr(nil),originalRows...)
    copy(movedRHS[latestStoreRow+1:rhsLoadRow+1],movedRHS[latestStoreRow:rhsLoadRow])
    movedRHS[latestStoreRow]=originalRows[rhsLoadRow]
    reject("same exact nested RHS Load moved before its checked reassignment",func(){selectedBlock.Instrs=movedRHS},func(){selectedBlock.Instrs=originalRows})
    if e=emitTypedIR(p,q);e!=nil{t.Fatal("actual generic nonempty local pointer source emission",e)}
    typedIRNumericProductionParityExactSourceFirst(t,"example.test/nonempty-generic-local-pointer",func(*testing.T)string{return source},"duo\n","spare\n")
    for _,adjacent:=range []string{
        strings.Replace(source," first=latest"," alias:=&first; *alias=latest",1),
        strings.Replace(strings.Replace(source,"func main(){","var first string\nfunc main(){",1)," first,spare:=\"first\",\"spare\""," first=\"first\"; spare:=\"spare\"",1),
    }{
        fresh:=readableStraightActualSource(t,adjacent)
        next,_,err:=typedIRErrorsJoinPrepareOrdinary(fresh)
        if err==nil&&next!=nil{err=emitTypedIR(fresh,next)}
        if err==nil{t.Fatal("unproved adjacent aliased or global scalar field acquired pointer allocation authority")}
    }
    // The old deliberately unsupported nonempty fixture now uses the
    // exact same checked source; it must pass actual parity, not be
    // silently removed. Existing empty/new and nil/escape controls stay.
    const former=`package main
import "fmt"
type Note struct{N int}
func(p *Note)String()string{return "note"}
func main(){p:=&Note{N:7};choose:=true;if choose{p=&Note{N:9}};fmt.Println(p)}
`
    typedIRNumericProductionParityExactSourceFirst(t,"example.test/nonempty-local-pointer-control",func(*testing.T)string{return former},"note\n","")
}
