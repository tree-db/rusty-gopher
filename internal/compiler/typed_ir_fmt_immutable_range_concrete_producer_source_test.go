package compiler

import (
 "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "strings"
    "testing"
)

const typedIRFmtRangeConcreteProducerSource = "package main\nimport \"fmt\"\ntype Value struct{ X,Y int }\ntype Row struct{ A,B any }\nvar first=Value{3,7}\nvar second=Value{11,19}\nvar flag=9\nvar catalog=[]Row{{first,flag==9},{second,flag==10}}\nfunc main(){ for index,row:=range catalog{fmt.Printf(\"%d:%v|%v\\n\",index,row.A,row.B)} }\n"

func TestTypedIRFmtRangeConcreteInitializedProducerDomain(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    cases:=[]struct{name,source string;accept bool}{
        {"exact",typedIRFmtRangeConcreteProducerSource,true},
        {"index-overwrite",strings.Replace(typedIRFmtRangeConcreteProducerSource,"{fmt.Printf","{index=12; fmt.Printf",1),false},
        {"indirect-concrete-return",strings.Replace(strings.Replace(typedIRFmtRangeConcreteProducerSource,"var catalog","func sampled()Value{return first}\nvar catalog",1),"{{first,","{{sampled(),",1),false},
    }
    for _,tc:=range cases{t.Run(tc.name,func(t *testing.T){
        p:=readableStraightActualSource(t,tc.source)
        q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
        if err==nil{
            if q==nil||stock==nil||!stock.matches(p,q){t.Fatal("different actual checked ordinary stock profile")}
            err=emitTypedIR(p,q)
        }
        if err2:=verifyTypedIR(p);err2!=nil{t.Fatal("different actual ordinary checked graph",err2)}
        if !tc.accept{
            if err==nil||!strings.Contains(err.Error(),"native fmt immutable range field"){t.Fatal("different actual adjacent refusal",err)}
            return
        }
        if err!=nil{t.Fatal("actual concrete aggregate and bool initializer source refused",err)}
        f:=readableStraightActualFunction(t,p,"main")
        sp:=p.SourcePackage(f.Package)
        var first,second IRSymbolID
        for _,s:=range p.Symbols{
            if s.Object==sp.Type.Scope().Lookup("first"){first=s.ID}
            if s.Object==sp.Type.Scope().Lookup("second"){second=s.ID}
        }
        if first==0||second==0||first==second||!types.Identical(p.Types[p.Symbols[first].Type].Go,p.Types[p.Symbols[second].Type].Go){t.Fatal("different actual same-type global sources")}
        var owner *IRFunction
        var place IRPlaceID
        for _,fn:=range p.Functions{if fn.InitOwner{
            for _,b:=range fn.Blocks[1:]{for _,op:=range b.Instrs{if op.Op==IRLoad&&len(op.Places)==1{
                pl:=fn.Places[op.Places[0]]
                if pl.Kind==IRPlaceSymbol&&pl.Symbol==first{
                    if owner!=nil{t.Fatal("duplicate actual first sampled initializer source")}
                    owner=fn;place=pl.ID
                }
            }}}
        }}
        if owner==nil||place==0{t.Fatal("missing actual selected concrete initializer sample")}
        var field IRValueID
        for _,b:=range f.Blocks[1:]{for _,op:=range b.Instrs{if op.Op==IRLoad&&len(op.Places)==1&&len(op.Results)==1{
            pl:=f.Places[op.Places[0]]
            if pl.Kind==IRPlaceField&&len(pl.Field)==1&&pl.Field[0]==0{field=op.Results[0]}
        }}}
        if field==0{t.Fatal("missing actual selected range record field")}
        proof,e:=q.nativeFmtDomainCensus(f);if e!=nil{t.Fatal(e)}
        proof.plan=&typedIRStdCallPlan{kind:typedIRStdPrintf}
        if e=proof.immutableRangeInterfaceField(field,proof.defs[field]);e!=nil{t.Fatal("actual independent source/physical domain before mutation",e)}
        owner.Places[place].Symbol=second
        if e=verifyTypedIR(p);e!=nil{t.Fatal("same-type global source retarget should remain ordinary valid",e)}
        if e=proof.immutableRangeInterfaceField(field,proof.defs[field]);e==nil||!strings.Contains(e.Error(),"actual concrete global source identity"){t.Fatal("different actual same-type global initializer source accepted",e)}
        owner.Places[place].Symbol=first
        if e=verifyTypedIR(p);e!=nil{t.Fatal("restored ordinary typed graph",e)}
        if e=proof.immutableRangeInterfaceField(field,proof.defs[field]);e!=nil{t.Fatal("restored concrete initializer proof",e)}
        var comparisonConstant *IRInstr
        for _,b:=range owner.Blocks[1:]{for _,op:=range b.Instrs{
            if op.Op!=IRBinary||op.Token!=token.EQL||len(op.Inputs)!=2{continue}
            for j,producer:=range b.Instrs{
                if producer.Op==IRConst&&len(producer.Results)==1&&producer.Results[0]==op.Inputs[1]&&
                    producer.Constant!=nil&&producer.Constant.ExactString()=="9"{
                    if comparisonConstant!=nil{t.Fatal("duplicate exact checked bool comparison RHS")}
                    comparisonConstant=&owner.Blocks[b.ID].Instrs[j]
                }
            }
        }}
        if comparisonConstant==nil{t.Fatal("missing exact checked bool comparison RHS")}
        prior:=comparisonConstant.Constant
        comparisonConstant.Constant=constant.MakeInt64(12)
        if e=verifyTypedIR(p);e!=nil{t.Fatal("same-type comparison payload edit must remain ordinary valid",e)}
        if e=proof.immutableRangeInterfaceField(field,proof.defs[field]);e==nil||!strings.Contains(e.Error(),"exact checked comparison literal"){t.Fatal("different same-type comparison payload accepted",e)}
        comparisonConstant.Constant=constant.MakeString("not an integer")
        if e=verifyTypedIR(p);e!=nil{t.Fatal("same-type incompatible comparison payload must remain ordinary valid",e)}
        if e=proof.immutableRangeInterfaceField(field,proof.defs[field]);e==nil||!strings.Contains(e.Error(),"exact checked comparison literal"){t.Fatal("incompatible comparison payload not safely refused",e)}
        comparisonConstant.Constant=prior
        if e=verifyTypedIR(p);e!=nil{t.Fatal("restored comparison typed graph",e)}
        if e=proof.immutableRangeInterfaceField(field,proof.defs[field]);e!=nil{t.Fatal("restored exact bool comparison proof",e)}
    })}
}


// Exact new distinct copied CFG/constant controls. The ordinary IR
// verifier checks SSA dominance but does not itself rejoin loop source
// semantics or constant payload kind to the original initializer.
func TestTypedIRFmtRangeFreshStepAndKindSafeInitializer(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    const source=`package main
import "fmt"
type Row struct{ A,B any }
var catalog=[]Row{{17,true},{23,false}}
func main(){for index,row:=range catalog{fmt.Printf("%d:%v|%v\n",index,row.A,row.B)}}
`
    p:=readableStraightActualSource(t,source)
    q,stock,e:=typedIRErrorsJoinPrepareOrdinary(p)
    if e!=nil||q==nil||stock==nil||!stock.matches(p,q){t.Fatal("different exact new ordinary range source",e)}
    if e=emitTypedIR(p,q);e!=nil{t.Fatal("fresh checked range/initializer source refused",e)}
    f:=readableStraightActualFunction(t,p,"main")
    var init,step,binding,back IRBlockID
    var chosen IRValueID
    for _,b:=range f.Blocks[1:]{for _,op:=range b.Instrs{
        switch op.Op{
        case IRRangeInit:if init!=0{t.Fatal("duplicate actual initializer")};init=b.ID
        case IRRangeNext:
            if step!=0||b.Term.Kind!=IRBranch||len(b.Term.Targets)!=2{t.Fatal("different actual range step branch")}
            step=b.ID;binding=b.Term.Targets[0]
        case IRLoad:
            if len(op.Places)==1&&len(op.Results)==1{
                place:=f.Places[op.Places[0]]
                if place.Kind==IRPlaceField&&len(place.Field)==1&&place.Field[0]==0{
                    if chosen!=0{t.Fatal("duplicate actual selected interface field load")};chosen=op.Results[0]
                }
            }
        }
    }}
    if init==0||step==0||binding==0||chosen==0||init==step||step==binding{t.Fatal("different actual fresh range roles")}
    for _,b:=range f.Blocks[1:]{
        if b.ID!=init&&b.Term.Kind==IRJump&&len(b.Term.Targets)==1&&b.Term.Targets[0]==step{
            if back!=0{t.Fatal("duplicate actual loop backedge")};back=b.ID
        }
    }
    if back==0{t.Fatal("different original actual range continuation")}
    proof,e:=q.nativeFmtDomainCensus(f);if e!=nil{t.Fatal(e)}
    proof.plan=&typedIRStdCallPlan{kind:typedIRStdPrintf}
    check:=func()error{return proof.immutableRangeInterfaceField(chosen,proof.defs[chosen])}
    if e=check();e!=nil{t.Fatal("actual original range proof refused",e)}
    for _,tc:=range []struct{target IRBlockID;reason string}{{binding,"non-step predecessor"},{init,"initializer lies on a reachable cycle"}}{
        f.Blocks[back].Term.Targets[0]=tc.target
        if e=verifyTypedIR(p);e!=nil{t.Fatal("copied range backedge retarget must remain ordinary valid",e)}
        if e=check();e==nil||!strings.Contains(e.Error(),tc.reason){t.Fatal("changed range iteration chronology retained authority",tc.reason,e)}
        f.Blocks[back].Term.Targets[0]=step
        if e=verifyTypedIR(p);e!=nil{t.Fatal("restored actual range graph invalid",e)}
        if e=check();e!=nil{t.Fatal("restored actual range proof refused",e)}
    }
    var scalar *IRInstr
    for _,owner:=range p.Functions{if owner.InitOwner{
        for _,b:=range owner.Blocks[1:]{for j,op:=range b.Instrs{
            if op.Op==IRConst&&op.Constant!=nil&&op.Constant.Kind()==constant.Int&&op.Constant.ExactString()=="17"{
                if scalar!=nil{t.Fatal("duplicate actual direct scalar initializer")}
                scalar=&owner.Blocks[b.ID].Instrs[j]
            }
        }}
    }}
    if scalar==nil{t.Fatal("missing actual directly boxed scalar initializer")}
    previous:=scalar.Constant
    scalar.Constant=constant.MakeString("not an integer")
    if e=verifyTypedIR(p);e!=nil{t.Fatal("copied incompatible scalar payload must remain ordinary valid",e)}
    if e=check();e==nil||!strings.Contains(e.Error(),"different checked scalar constant producer"){t.Fatal("incompatible directly boxed scalar payload not safely refused",e)}
    scalar.Constant=previous
    if e=verifyTypedIR(p);e!=nil{t.Fatal("restored original scalar initializer invalid",e)}
    if e=check();e!=nil{t.Fatal("restored exact scalar proof refused",e)}
}

// Fresh iterator initialization is legal after the inner range exits
// and the independently checked outer counted loop advances. This
// distinct actual command observes two complete iterations, not a
// repeated first row due to a reset on the inner continuation.
func TestTypedIRFmtRangeNestedCountedOuterActual(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    const source=`package main
import "fmt"
type Row struct{ A,B any }
var catalog=[]Row{{17,"oak"},{23,"elm"}}
func main(){
    for pass:=0; pass<2; pass++ {
        for index,row:=range catalog {
            fmt.Printf("%d:%v|%q\n",index,row.A,row.B)
        }
    }
}
`
    p:=readableStraightActualSource(t,source)
    q,stock,e:=typedIRErrorsJoinPrepareOrdinary(p)
    if e!=nil||q==nil||stock==nil||!stock.matches(p,q){
        // Bounded actual checked loop diagnostic only on refusal. This
        // never converts an unqualified source into runtime authority.
        for _,f:=range p.Functions{if f!=nil&&f.Decl!=nil&&f.Decl.Name.Name=="main"&&len(f.Blocks)<=32&&len(f.Places)<=128&&len(f.Values)<=256{
            t.Logf("actual nested main entry=%d locals=%v physical-verify=%v",f.Entry,f.Locals,verifyTypedIR(p))
            for _,id:=range f.Locals{if id!=0&&int(id)<len(p.Symbols){t.Logf("actual nested local %d %+v",id,p.Symbols[id])}}
            for _,v:=range f.Values[1:]{if v.Type!=0&&int(v.Type)<len(p.Types){t.Logf("actual nested value %d type=%d %v span=%+v",v.ID,v.Type,p.Types[v.Type].Go,v.Span)}}
            for _,pl:=range f.Places[1:]{t.Logf("actual nested place %+v",pl)}
            for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{t.Logf("actual nested block=%d row=%d op=%+v",block.ID,j,op)};t.Logf("actual nested block=%d term=%+v",block.ID,block.Term)}
        }}
        t.Fatal("actual checked nested ordinary range source",e)
    }
    if e=verifyTypedIR(p);e!=nil{t.Fatal("actual nested typed IR",e)}
    if e=emitTypedIR(p,q);e!=nil{t.Fatal("actual nested range source refused",e)}
    f:=readableStraightActualFunction(t,p,"main")
    var init,step,back IRBlockID
    var field IRValueID
    for _,b:=range f.Blocks[1:]{for _,op:=range b.Instrs{
        switch op.Op{
        case IRRangeInit:if init!=0{t.Fatal("different actual unique inner initialization")};init=b.ID
        case IRRangeNext:if step!=0{t.Fatal("different actual unique inner step")};step=b.ID
        case IRLoad:
            if len(op.Places)==1&&len(op.Results)==1{
                pl:=f.Places[op.Places[0]]
                if pl.Kind==IRPlaceField&&len(pl.Field)==1&&pl.Field[0]==0{
                    if field!=0{t.Fatal("duplicate actual selected inner field")}
                    field=op.Results[0]
                }
            }
        }
    }}
    if init==0||step==0||field==0{t.Fatal("missing actual nested range source coordinates")}
    for _,b:=range f.Blocks[1:]{
        if b.ID!=init&&b.Term.Kind==IRJump&&len(b.Term.Targets)==1&&b.Term.Targets[0]==step{
            if back!=0{t.Fatal("different actual unique inner continuation")};back=b.ID
        }
    }
    if back==0{t.Fatal("missing actual inner backedge")}
    proof,e:=q.nativeFmtDomainCensus(f);if e!=nil{t.Fatal(e)}
    proof.plan=&typedIRStdCallPlan{kind:typedIRStdPrintf}
    check:=func()error{return proof.immutableRangeInterfaceField(field,proof.defs[field])}
    if e=check();e!=nil{t.Fatal("actual verified outer-loop reentry refused",e)}
    original:=f.Blocks[back].Term.Targets[0]
    term:=f.Blocks[step].Term
    if term.Kind!=IRBranch||len(term.Targets)!=2{t.Fatal("different actual inner branch")}
    done:=term.Targets[1]
    for _,row:=range []struct{target IRBlockID;reason string}{
        {init,"initializer lies on a reachable cycle before the inner exit"},
        {done,"different source-verified range exit predecessor"},
    }{
        f.Blocks[back].Term.Targets[0]=row.target
        ordinary:=verifyTypedIR(p);changed:=check()
        f.Blocks[back].Term.Targets[0]=original
        if ordinary!=nil||changed==nil||!strings.Contains(changed.Error(),row.reason){
            t.Fatalf("different actual verifier-valid inner exit/reset negative: ordinary=%v private=%v",ordinary,changed)
        }
    }
    if e=verifyTypedIR(p);e!=nil{t.Fatal("actual restored nested source IR",e)}
    if e=check();e!=nil{t.Fatal("restored actual outer reentry proof",e)}
    const expected="0:17|\"oak\"\n1:23|\"elm\"\n0:17|\"oak\"\n1:23|\"elm\"\n"
    typedIRNumericProductionParityExactStreams(t,"example.test/recursive-range-counted-outer",source,expected,"")
}

// A separately authored ordinary nested range exits after its actual
// source break, then initializes a fresh iterator on the next outer
// iteration. This must not be confused with an invented early exit.
func TestTypedIRFmtRangeNestedCheckedBreakActual(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    const source=`package main
import "fmt"
type Row struct{ A,B any }
var catalog=[]Row{{9,"fir"},{-4,"ash"},{42,"skip"}}
func main(){
 for pass:=0;pass<2;pass++{
  for index,row:=range catalog{
   fmt.Printf("%d:%v|%q\n",index,row.A,row.B)
   if index==1{break}
  }
 }
}
`
    p:=readableStraightActualSource(t,source)
    q,stock,e:=typedIRErrorsJoinPrepareOrdinary(p)
    if e!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual checked source range break",e)}
    if e=emitTypedIR(p,q);e!=nil{t.Fatal("actual source range break was refused",e)}
    f:=readableStraightActualFunction(t,p,"main")
    var loop *ast.RangeStmt
    var br *ast.BranchStmt
    ast.Inspect(f.Body,func(n ast.Node)bool{
        switch x:=n.(type){
        case *ast.RangeStmt:if loop!=nil{t.Fatal("duplicate actual source range")};loop=x
        case *ast.BranchStmt:if br!=nil||x.Tok!=token.BREAK||x.Label!=nil{t.Fatal("different actual source break")};br=x
        };return true
    })
    if loop==nil||br==nil{t.Fatal("missing exact original source exit")}
    var step,done,brBlock IRBlockID
    for _,b:=range f.Blocks[1:]{
        for _,op:=range b.Instrs{if op.Op==IRRangeNext&&op.Span==p.SpanNode(loop){
            if step!=0||b.Term.Kind!=IRBranch||len(b.Term.Targets)!=2{t.Fatal("different checked actual range step")};step,done=b.ID,b.Term.Targets[1]
        }}
        if b.Term.Span==p.SpanNode(br){
            if brBlock!=0||b.Term.Kind!=IRJump||len(b.Term.Targets)!=1||len(b.Term.Inputs)!=0{t.Fatal("different actual source break jump")};brBlock=b.ID
        }
    }
    if step==0||done==0||brBlock==0||f.Blocks[brBlock].Term.Targets[0]!=done||brBlock==step{t.Fatal("different actual checked source break destination")}
    all:=map[IRBlockID]bool{};pending:=[]IRBlockID{f.Entry}
    for len(pending)>0{id:=pending[len(pending)-1];pending=pending[:len(pending)-1];if all[id]{continue};all[id]=true;pending=append(pending,f.Blocks[id].Term.Targets...)}
    exits,ok:=typedIRFmtRangeExitEdges(p,f,loop,step,done,all)
    if !ok||len(exits)!=2||!exits[step]||!exits[brBlock]{t.Fatal("different exact checked source break and false exit roster")}
    const expected="0:9|\"fir\"\n1:-4|\"ash\"\n0:9|\"fir\"\n1:-4|\"ash\"\n"
    typedIRNumericProductionParityExactStreams(t,"example.test/recursive-range-counted-break",source,expected,"")
}

// The outer counted initializer itself may never be reentered from
// a physical continuation. The checked outer post still revisits its
// condition and legally starts a new inner range.
func TestTypedIRFmtRangeOuterInitializerCannotResetActual(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    const source=`package main
import "fmt"
type Row struct{ A,B any }
var catalog=[]Row{{41,"cedar"},{-3,"pine"}}
func main(){
  stop:=false
  if stop{return}
  for turn:=0;turn<3;turn++{
    for index,row:=range catalog{
      fmt.Printf("%d:%v|%q\n",index,row.A,row.B)
    }
  }
}
`
    p:=readableStraightActualSource(t,source)
    q,stock,e:=typedIRErrorsJoinPrepareOrdinary(p)
    if e!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual counted outer initializer source",e)}
    if e=emitTypedIR(p,q);e!=nil{t.Fatal("actual counted initializer source refused",e)}
    f:=readableStraightActualFunction(t,p,"main")
    var outer *ast.ForStmt
    for _,s:=range f.Body.List{if x,ok:=s.(*ast.ForStmt);ok{
        if outer!=nil{t.Fatal("different unique source outer count")};outer=x
    }}
    if outer==nil||outer.Body==nil||len(outer.Body.List)!=1{t.Fatal("missing actual outer source")}
    loop,ok:=outer.Body.List[0].(*ast.RangeStmt)
    if !ok{t.Fatal("different actual source range")}
    var header,outerDone,outerEntry,innerInit,innerStep IRBlockID
    var field IRValueID
    span:=p.SpanNode(outer)
    for _,b:=range f.Blocks[1:]{
        if b.Term.Kind==IRBranch&&b.Term.Span==span{
            if header!=0||len(b.Term.Targets)!=2{t.Fatal("different actual outer condition")}
            header,outerDone=b.ID,b.Term.Targets[1]
        }
        for _,op:=range b.Instrs{
            if op.Op==IRRangeInit&&op.Span==p.SpanNode(loop){
                if innerInit!=0{t.Fatal("different actual inner init")};innerInit=b.ID
            }
            if op.Op==IRRangeNext&&op.Span==p.SpanNode(loop){
                if innerStep!=0{t.Fatal("different actual inner step")};innerStep=b.ID
            }
            if op.Op==IRLoad&&len(op.Places)==1&&len(op.Results)==1{
                place:=f.Places[op.Places[0]]
                if place.Kind==IRPlaceField&&len(place.Field)==1&&place.Field[0]==0{
                    if field!=0{t.Fatal("duplicate selected field")};field=op.Results[0]
                }
            }
        }
    }
    if header==0||outerDone==0||innerInit==0||innerStep==0||field==0||
        f.Blocks[header].Term.Targets[0]!=innerInit||f.Blocks[innerStep].Term.Kind!=IRBranch||
        len(f.Blocks[innerStep].Term.Targets)!=2{t.Fatal("different exact source loop geometry")}
    innerDone:=f.Blocks[innerStep].Term.Targets[1]
    if f.Blocks[innerDone].Term.Kind!=IRJump||len(f.Blocks[innerDone].Term.Targets)!=1{t.Fatal("different actual inner completion")}
    post:=f.Blocks[innerDone].Term.Targets[0]
    for _,b:=range f.Blocks[1:]{
        if b.ID!=post&&b.Term.Kind==IRJump&&b.Term.Span==span&&len(b.Term.Targets)==1&&b.Term.Targets[0]==header{
            if outerEntry!=0{t.Fatal("different actual unique outer initializer")};outerEntry=b.ID
        }
    }
    if outerEntry==0||outerEntry==f.Entry||post==0||f.Blocks[post].Term.Kind!=IRJump||len(f.Blocks[post].Term.Targets)!=1||f.Blocks[post].Term.Targets[0]!=header{
        t.Fatal("different actual entry and post distinction")
    }
    proof,e:=q.nativeFmtDomainCensus(f);if e!=nil{t.Fatal(e)}
    proof.plan=&typedIRStdCallPlan{kind:typedIRStdPrintf}
    check:=func()error{return proof.immutableRangeInterfaceField(field,proof.defs[field])}
    if e=check();e!=nil{t.Fatal("actual outer post/header cycles refused",e)}
    old:=f.Blocks[outerDone].Term
    if old.Kind!=IRReturn||len(old.Inputs)!=0||len(old.Targets)!=0{t.Fatal("different actual outer false continuation")}
    changed:=old
    changed.Kind=IRJump
    changed.UseResultSlots=false
    for _,row:=range []struct{label string;target IRBlockID}{
        {"initializer reset",outerEntry},
        {"post after outer false exit",post},
    }{
        changed.Targets=[]IRBlockID{row.target}
        f.Blocks[outerDone].Term=changed
        ordinary:=verifyTypedIR(p)
        refused:=check()
        f.Blocks[outerDone].Term=old
        if ordinary!=nil||refused==nil||!strings.Contains(refused.Error(),"initializer lies on an unproved enclosing cycle"){
            t.Fatalf("different actual verifier-valid outer %s: ordinary=%v private=%v",row.label,ordinary,refused)
        }
        if e=verifyTypedIR(p);e!=nil{t.Fatal("restored actual ordinary frame",e)}
        if e=check();e!=nil{t.Fatal("restored exact outer source proof",e)}
    }
    const expected="0:41|\"cedar\"\n1:-3|\"pine\"\n0:41|\"cedar\"\n1:-3|\"pine\"\n0:41|\"cedar\"\n1:-3|\"pine\"\n"
    typedIRNumericProductionParityExactStreams(t,"example.test/range-outer-no-reset",source,expected,"")
}


// A real checked source label can restart a completed counted loop.
// The only newly admitted reset is its original post-exit goto.
func TestTypedIRFmtRangeCheckedPostExitGotoActual(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    const baseSource=`package main
import "fmt"
type Row struct{ A,B any }
var catalog=[]Row{{31,"birch"},{-8,"maple"}}
func main(){
 rounds:=0
 again: rounds++
 for turn:=0;turn<2;turn++{
  for index,row:=range catalog{
   fmt.Printf("%d:%v|%q\n",index,row.A,row.B)
  }
 }
 if rounds<2{goto again}
}
`
    for _,row:=range []struct{name,source,extra string}{
        {"plain",baseSource,""},
        {"negated",strings.Replace(baseSource,"if rounds<2{goto again}","if !(rounds>=2){goto again}",1),""},
        {"short-circuit",strings.Replace(baseSource,"if rounds<2{goto again}","if rounds>0 && (rounds<2 || rounds<0){goto again}",1),""},
        {"early-return",strings.Replace(baseSource,"if rounds<2{goto again}","if rounds>=2{return};goto again",1),""},
        {"direct",strings.Replace(baseSource,"if rounds<2{goto again}","switch rounds{case 2:return};goto again",1),""},
        {"label-before-initializer",strings.Replace(baseSource,"again: rounds++","again: rounds++\n if rounds>0{rounds+=0}",1),""},
        {"named-bool",strings.Replace(strings.Replace(baseSource,"type Row struct","type Retry bool\ntype Row struct",1),"if rounds<2{goto again}","retry:=Retry(rounds<2);if retry{goto again}",1),""},
        {"else",strings.Replace(baseSource,"if rounds<2{goto again}","if rounds<2{goto again}else{fmt.Printf(\"finished:%d\\n\",rounds)}",1),"finished:2\n"},
    }{t.Run(row.name,func(t *testing.T){
    source:=row.source
    p:=readableStraightActualSource(t,source)
    q,stock,e:=typedIRErrorsJoinPrepareOrdinary(p)
    if e!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual checked counted source goto restart",e)}
    if e=emitTypedIR(p,q);e!=nil{t.Fatal("actual ordinary checked post-exit goto refused",e)}
    f:=readableStraightActualFunction(t,p,"main")
    var outer *ast.ForStmt
    var branch *ast.BranchStmt
    var label *ast.LabeledStmt
    var restart *ast.IfStmt
    ast.Inspect(f.Body,func(n ast.Node)bool{
        if x,ok:=n.(*ast.BranchStmt);ok&&x.Tok==token.GOTO{if branch!=nil{t.Fatal("duplicate actual source goto")};branch=x}
        return true
    })
    for _,stmt:=range f.Body.List{switch x:=stmt.(type){
    case *ast.ForStmt:if outer!=nil{t.Fatal("duplicate actual outer loop")};outer=x
    case *ast.LabeledStmt:if label!=nil{t.Fatal("duplicate actual source label")};label=x
    case *ast.IfStmt:
        if x.Body!=nil&&len(x.Body.List)==1&&x.Body.List[0]==branch{
            if restart!=nil{t.Fatal("duplicate actual direct goto if")};restart=x
        }
    }}
    direct:=row.name=="early-return"||row.name=="direct"
    if outer==nil||label==nil||branch==nil||branch.Tok!=token.GOTO||(restart==nil)!=direct||
        outer.Body==nil||len(outer.Body.List)!=1{t.Fatal("different original lexical counted restart geometry")}
    loop,ok:=outer.Body.List[0].(*ast.RangeStmt);if !ok{t.Fatal("missing actual inner range")}
    var header,outerDone,outerEntry,innerStep,post,gotoBlock,gate,labelBlock IRBlockID
    var field IRValueID
    for _,b:=range f.Blocks[1:]{
        if b.Term.Kind==IRBranch&&b.Term.Span==p.SpanNode(outer){
            if header!=0||len(b.Term.Targets)!=2{t.Fatal("different actual counted outer condition")}
            header,outerDone=b.ID,b.Term.Targets[1]
        }
        if restart!=nil&&b.Term.Kind==IRBranch&&b.Term.Span==p.SpanNode(restart){
            if gate!=0||len(b.Term.Targets)!=2{t.Fatal("different actual checked If terminator")};gate=b.ID
        }
        if b.Term.Kind==IRJump&&b.Term.Span==p.SpanNode(branch){
            if gotoBlock!=0||len(b.Term.Targets)!=1{t.Fatal("different actual goto jump")}
            gotoBlock,labelBlock=b.ID,b.Term.Targets[0]
        }
        for _,op:=range b.Instrs{
            if op.Op==IRRangeNext&&op.Span==p.SpanNode(loop){
                if innerStep!=0{t.Fatal("different actual unique range step")};innerStep=b.ID
            }
            if op.Op==IRLoad&&len(op.Places)==1&&len(op.Results)==1{
                place:=f.Places[op.Places[0]]
                if place.Kind==IRPlaceField&&len(place.Field)==1&&place.Field[0]==0{
                    if field!=0{t.Fatal("duplicate actual selected field")};field=op.Results[0]
                }
            }
        }
    }
    if header==0||outerDone==0||labelBlock==0||gotoBlock==0||innerStep==0||field==0||
        len(f.Blocks[innerStep].Term.Targets)!=2||
        (!direct&&(gate==0||len(f.Blocks[gate].Term.Targets)!=2||f.Blocks[gate].Term.Targets[0]!=gotoBlock||
        f.Blocks[gate].Term.Span!=p.SpanNode(restart)||(row.name=="short-circuit")!=(gate!=outerDone)))||
        direct&&gate!=0{t.Fatal("different actual checked counted restart roles")}
    innerDone:=f.Blocks[innerStep].Term.Targets[1]
    if len(f.Blocks[innerDone].Term.Targets)!=1{t.Fatal("different actual inner completion")}
    post=f.Blocks[innerDone].Term.Targets[0]
    for _,b:=range f.Blocks[1:]{
        if b.ID==post{continue}
        term:=b.Term
        if term.Kind==IRJump&&len(term.Targets)==1&&term.Targets[0]==header{
            if outerEntry!=0{t.Fatal("duplicate actual counted initializer predecessor")};outerEntry=b.ID
        }
    }
    if outerEntry==0||(row.name=="label-before-initializer")!=(labelBlock!=outerEntry){
        t.Fatal("different actual label and initializer geometry")
    }
    all:=map[IRBlockID]bool{};pending:=[]IRBlockID{f.Entry}
    for len(pending)>0{id:=pending[len(pending)-1];pending=pending[:len(pending)-1];if all[id]{continue};all[id]=true;pending=append(pending,f.Blocks[id].Term.Targets...)}
    info:=p.SourcePackage(f.Package).Info
    if got:=typedIRFmtRangeCheckedPostExitRestart(p,f,info,outer,outerEntry,header,outerDone,post,all);got!=gotoBlock{
        t.Fatal("actual exact checked post-exit goto proof",got)
    }
    proof,e:=q.nativeFmtDomainCensus(f);if e!=nil{t.Fatal(e)}
    proof.plan=&typedIRStdCallPlan{kind:typedIRStdPrintf}
    check:=func()error{return proof.immutableRangeInterfaceField(field,proof.defs[field])}
    if e=check();e!=nil{t.Fatal("actual checked counted restart refused",e)}
    reject:=func(name string,id IRBlockID,changed IRTerminator){
        t.Helper();old:=f.Blocks[id].Term;f.Blocks[id].Term=changed
        ordinary:=verifyTypedIR(p);refusal:=check();f.Blocks[id].Term=old
        if ordinary!=nil||refusal==nil||!strings.Contains(refusal.Error(),"initializer lies on an unproved enclosing cycle")||
            verifyTypedIR(p)!=nil||check()!=nil{t.Fatalf("different actual copied %s rejection/restoration: ordinary=%v private=%v",name,ordinary,refusal)}
    }
    // The actual goto cannot lend its authority to another edge or
    // target, and the exact checked branch polarity must remain intact.
    actualGoto:=f.Blocks[gotoBlock].Term
    wrongTarget:=actualGoto;wrongTarget.Targets=[]IRBlockID{post}
    reject("goto entering outer post",gotoBlock,wrongTarget)
    if labelBlock!=outerEntry{
        bypass:=actualGoto;bypass.Targets=[]IRBlockID{outerEntry}
        reject("copied goto directly into later initializer",gotoBlock,bypass)
    }
    wrongSpan:=actualGoto;wrongSpan.Span=p.SpanNode(label)
    reject("copied non-goto source span",gotoBlock,wrongSpan)
    if len(f.Blocks[header].Term.Inputs)!=1{t.Fatal("different actual counted predicate")}
    otherPred:=f.Blocks[header].Term.Inputs[0]
    if !direct{
    actualIf:=f.Blocks[gate].Term
    flipped:=actualIf;flipped.Targets=[]IRBlockID{actualIf.Targets[1],actualIf.Targets[0]}
    reject("copied restart branch polarity",gate,flipped)
    if len(f.Blocks[header].Term.Inputs)!=1||len(actualIf.Inputs)!=1{t.Fatal("different actual predicate control values")}
    oldPred:=actualIf.Inputs[0]
    if oldPred==otherPred{t.Fatal("different sampled predicates needed")}
    wrongValue:=actualIf;wrongValue.Inputs=[]IRValueID{otherPred}
    reject("copied earlier Boolean predicate",gate,wrongValue)
    var producer *IRInstr
    for j:=range f.Blocks[gate].Instrs{
        op:=&f.Blocks[gate].Instrs[j]
        if len(op.Results)==1&&op.Results[0]==oldPred{if producer!=nil{t.Fatal("duplicate actual restart predicate")};producer=op}
    }
    if producer==nil||producer.Span!=p.SpanNode(ast.Unparen(restart.Cond)){t.Fatal("different exact actual restart predicate")}
    oldSpan,valueSpan:=producer.Span,f.Values[oldPred].Span
    if oldSpan==p.SpanNode(branch){t.Fatal("different copied predicate span control")}
    producer.Span=p.SpanNode(branch);f.Values[oldPred].Span=producer.Span
    ordinary:=verifyTypedIR(p);refusal:=check()
    producer.Span=oldSpan;f.Values[oldPred].Span=valueSpan
    if ordinary!=nil||refusal==nil||!strings.Contains(refusal.Error(),"initializer lies on an unproved enclosing cycle")||
        verifyTypedIR(p)!=nil||check()!=nil{t.Fatalf("different copied predicate span rejection/restoration: ordinary=%v private=%v",ordinary,refusal)}
    falseBlock:=actualIf.Targets[1]
    other:=f.Blocks[falseBlock].Term
    if other.Kind!=IRJump||len(other.Inputs)!=0||len(other.Targets)!=1{t.Fatal("different actual false continuation")}
    other.Targets=[]IRBlockID{outerEntry}
    reject("additional unproved initializer edge",falseBlock,other)
    }
    if direct||gate!=outerDone{
        target:=gate;if direct{target=gotoBlock}
        // Copy an additional reachable predecessor directly from the
        // live counted loop into the post-exit predicate join. The
        // original outer false edge, checked If, and goto are untouched.
        // Ordinary typed IR validates the control operands, but restart
        // authority must fail the independent edge-domination proof.
        old:=f.Blocks[innerDone].Term
        copied:=old;copied.Kind=IRBranch;copied.Inputs=[]IRValueID{otherPred};copied.Targets=[]IRBlockID{post,target}
        f.Blocks[innerDone].Term=copied
        ordinary:=verifyTypedIR(p)
        got:=typedIRFmtRangeCheckedPostExitRestart(p,f,info,outer,outerEntry,header,outerDone,post,all)
        f.Blocks[innerDone].Term=old
        if ordinary!=nil||got!=0||verifyTypedIR(p)!=nil||
            typedIRFmtRangeCheckedPostExitRestart(p,f,info,outer,outerEntry,header,outerDone,post,all)!=gotoBlock||check()!=nil{
            t.Fatalf("different copied live-loop predicate join predecessor: ordinary=%v restart=%d",ordinary,got)
        }
    }
    const once="0:31|\"birch\"\n1:-8|\"maple\"\n"
    typedIRNumericProductionParityExactStreams(t,"example.test/range-checked-post-exit-goto/"+row.name,source,once+once+once+once+row.extra,"")
    })}
}
