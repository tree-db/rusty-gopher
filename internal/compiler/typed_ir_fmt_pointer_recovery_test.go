package compiler

import (
    "bytes"
    "go/types"
    "go/token"
    "strings"
    "testing"
)

// This independent ordinary command distinguishes an actual nil-aware
// normal return from a recovered nil receiver panic. Direct field and
// scalar-pointer loads have different physical places; Error selection,
// raw diagnostics, formatting flags and later arguments remain observable.
const typedIRFmtPointerRecoveryFreshSource = `package main
import "fmt"
type Gauge int
func (g *Gauge) String()string {
 if g==nil { return "none" }
 if *g<0 { panic("negative") }
 return "okay"
}
type Fault struct{ Code, Other int }
func (f *Fault) String()string { return "wrong" }
func (f *Fault) Error()string {
 if f.Code==0 { panic("zero") }
 return "good"
}
type Explicit int
func (e *Explicit) String()string {
 if e==nil { panic("nil explicit") }
 return "nonnull"
}
func main(){
 var empty *Gauge
 var broken *Fault
 var absent *Explicit
 negative:=Gauge(-1)
 positive:=Gauge(2)
 zero:=Fault{Code:0,Other:7}
 good:=Fault{Code:2,Other:0}
 fmt.Printf("nil-aware=[%8q] nil-trap=[%8q] nil-explicit=[%8q] bad=%v error=%v good=%v normal=%v tail=%d\n",empty,broken,absent,&negative,&zero,&good,&positive,13)
 fmt.Print(broken,"|",empty,"|",absent,"\n")
}
`

func TestTypedIRFmtPointerImplicitMarkerFreshNativeParity(t *testing.T){
    const want="nil-aware=[  \"none\"] nil-trap=[<nil>] nil-explicit=[<nil>] bad=%!v(PANIC=String method: negative) error=%!v(PANIC=Error method: zero) good=good normal=okay tail=13\n<nil>|none|<nil>\n"
    typedIRNumericProductionParityExactSourceFirst(t,"example.test/implicit-fmt-pointer-marker-fresh",func(*testing.T)string{return typedIRFmtPointerRecoveryFreshSource},want,"")
}

func TestTypedIRFmtPointerImplicitMarkerExactSourceAndPhysical(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    p:=readableStraightActualSource(t,typedIRFmtPointerRecoveryFreshSource)
    q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{
        t.Fatal("actual checked direct pointer marker source",err)
    }
    plan,err:=prepareTypedIRFmtRecovery(p,q)
    if err!=nil||plan==nil||len(plan.methods)!=3||len(plan.pointerMethods)!=3||len(plan.pointerTraps)!=2||len(plan.traps)!=5{
        t.Fatal("different exact checked direct pointer marker census",err)
    }
    scalar,field,operand:=0,0,0
    for site,trap:=range plan.pointerTraps{
        var candidate typedIRFmtRecoveryCandidate
        for key,sym:=range plan.methods{if sym==site.owner.Symbol{candidate=q.fmtRecoveryCandidates[key]}}
        if candidate.method==nil{t.Fatal("missing actual exact pointer marker method")}
        f:=site.owner
        check:=func()bool{
            proof:=&typedIRFmtRecoveryPlan{program:p,planner:q,traps:map[typedIRRecoverSite]IRInstr{}}
            return proof.sealBody(f,candidate)
        }
        if f.Places[trap.place].Kind==IRPlaceField{
            old:=f.Places[trap.place]
            if len(old.Field)!=1||old.Field[0]!=0{t.Fatal("different actual direct first checked field")}
            changed:=old;changed.Field=[]int{1}
            f.Places[trap.place]=changed
            ordinary:=verifyTypedIR(p)
            admitted:=check()
            stale:=trap.current(p,f,site,plan.traps[site])
            f.Places[trap.place]=old
            if ordinary!=nil||admitted||stale||verifyTypedIR(p)!=nil||!check(){t.Fatal("copied same-type field retarget not refused/restored",ordinary)}
            field++
        }else{
            scalar++
            original:=trap.sample
            place:=original.Places[0]
            value:=original.Results[0]
            var other IRInstr
            for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
                if op.Op==IRLoad&&op.Type==original.Type&&len(op.Results)==1&&op.Results[0]!=value&&
                    len(op.Places)==1&&f.Places[op.Places[0]].Kind==IRPlaceSymbol&&
                    f.Places[op.Places[0]].Symbol==f.Receiver&&op.Span!=original.Span{
                    if len(other.Results)!=0{t.Fatal("different actual alternate receiver sample roster")};other=op
                }
            }}
            if len(other.Results)!=1{t.Fatal("missing actual distinct nil-test receiver source sample")}
            priorPlace,priorValue:=f.Places[place],f.Values[value]
            copied:=typedIRRecoverCopiedInstruction(original);copied.Span=other.Span
            f.Blocks[trap.producer.block].Instrs[trap.producer.index]=copied
            f.Places[place].Span=other.Span;f.Values[value].Span=other.Span
            ordinary:=verifyTypedIR(p);admitted:=check();stale:=trap.current(p,f,site,plan.traps[site])
            f.Blocks[trap.producer.block].Instrs[trap.producer.index]=original
            f.Places[place]=priorPlace;f.Values[value]=priorValue
            if ordinary!=nil||admitted||stale||verifyTypedIR(p)!=nil||!check(){t.Fatal("copied distinct receiver sample source not refused/restored",ordinary)}
            // Independently retarget the checked identifier's object, then
            // the physical place to a copied same-object global slot.
            pkg:=p.SourcePackage(f.Package)
            checked:=pkg.Info.Uses[trap.ident]
            pkg.Info.Uses[trap.ident]=types.NewVar(trap.receiver.Pos(),trap.receiver.Pkg(),trap.receiver.Name(),trap.receiver.Type())
            admitted=check();stale=trap.current(p,f,site,plan.traps[site])
            pkg.Info.Uses[trap.ident]=checked
            if admitted||stale||!check(){t.Fatal("copied checked receiver object not refused/restored")}
            oldSymbols,oldGlobals:=p.Symbols,p.Packages[f.Package].Globals
            alt:=p.Symbols[f.Receiver];alt.ID=IRSymbolID(len(p.Symbols));alt.Global=true
            p.Symbols=append(p.Symbols,alt);p.Packages[f.Package].Globals=append(p.Packages[f.Package].Globals,alt.ID)
            f.Places[place].Symbol=alt.ID
            ordinary=verifyTypedIR(p);admitted=check();stale=trap.current(p,f,site,plan.traps[site])
            f.Places[place]=priorPlace;p.Symbols=oldSymbols;p.Packages[f.Package].Globals=oldGlobals
            if ordinary!=nil||admitted||stale||verifyTypedIR(p)!=nil||!check(){t.Fatal("copied same-object receiver slot not refused/restored",ordinary)}
            operand++
        }
    }
    if scalar!=1||field!=1||operand!=1{t.Fatal("different pointer trap/copied-control roster",scalar,field,operand)}
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual checked pointer marker source emission",err)}
    var markerUses,derefUses int
    for path,raw:=range p.Compiler.files{
        if strings.HasSuffix(path,".rs"){
            markerUses+=bytes.Count(raw,[]byte(".fmt_pointer_catcher("))
            derefUses+=bytes.Count(raw,[]byte("crate::go_recover::recover_nil_pointer_dereference()"))
        }
    }
    // Box sites can share one selected dynamic method. At least one
    // emitted exact adapter per verified dynamic pointer and exactly
    // the two independently checked physical dereference markers.
    if markerUses<3||derefUses!=2{t.Fatal("different actual pointer marker renderer custody",markerUses,derefUses)}
    // Pointer aliasing/copying and an actual explicit call do not borrow
    // implicit marker authority. A legal source may be refused earlier.
    for _,body:=range []string{
        strings.Replace(typedIRFmtPointerRecoveryFreshSource,"if g==nil { return \"none\" }","alias:=g; if alias==nil { return \"none\" }",1),
        strings.Replace(typedIRFmtPointerRecoveryFreshSource,"negative:=Gauge(-1)","negative:=Gauge(-1); _=(&negative).String()",1),
    }{
        p:=readableStraightActualSource(t,body)
        q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
        if err==nil&&q!=nil{err=emitTypedIR(p,q)}
        if err==nil{t.Fatal("adjacent pointer copy or explicit invocation borrowed marker authority")}
    }
}

// A distinct canonical test-owned archive exercises the plain ordinary
// archive graph, source snapshot and prepared stock startup/compatibility.
// It emits source only; this does not claim archived application runtime.
func TestTypedIRFmtPointerMarkerOrdinaryArchiveSource(t *testing.T){
    archiveTestProfile(t)
    const base=`package base
type Label struct{ N int }
func (l *Label) String()string {if l.N<0{panic("negative")};return "label"}
`
    const middle=`package middle
import "example.test/base"
func Nil()*base.Label{return nil}
func Make()*base.Label{return &base.Label{N:3}}
`
    const main=`package main
import ("fmt";"example.test/middle")
func main(){fmt.Printf("%q %v",middle.Nil(),middle.Make())}
`
    app:=archiveTestMakeFixture(t,archiveTestVariation{base:base,middle:middle,main:main})
    p,err:=loadTypedIRWithOrdinaryArchiveIntent(app,".","omit","","","",false,nil,"","",true)
    if err!=nil||p==nil||p.archiveSource==nil||p.archiveSource.ownedAuthor||p.archiveSource.resourceForeignUse!=nil||p.checkSourceSnapshot()!=nil{
        t.Fatal("actual plain ordinary archive source",err)
    }
    q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual archive pointer marker preparation",err)}
    plan,err:=prepareTypedIRFmtRecovery(p,q)
    if err!=nil||plan==nil||len(plan.methods)!=1||len(plan.pointerMethods)!=1||len(plan.pointerTraps)!=1||len(plan.traps)!=2{
        t.Fatal("different actual archived checked pointer marker receipt",err)
    }
    for _,sym:=range plan.methods{
        f:=p.Function(sym)
        if f==nil||p.Packages[f.Package].Source!=p.Compiler.pkgs["example.test/base"]{
            t.Fatal("missing exact archived selected method origin")
        }
    }
    if err=emitTypedIRWithDiagnostics(p,q,nil);err!=nil{t.Fatal("actual plain archive pointer marker source emission",err)}
    var emitted []byte
    for path,raw:=range p.Compiler.files{
        if strings.HasSuffix(path,"/@modules/example.test/base@v1.0.0/same.rs"){emitted=raw;break}
    }
    if bytes.Count(emitted,[]byte("crate::go_recover::recover_nil_pointer_dereference()"))!=1||
        bytes.Count(emitted,[]byte("crate::go_recover::recover_string_panic("))!=1||p.checkSourceSnapshot()!=nil{
        t.Fatal("different actual archived marker source/custody")
    }
}


// Independent pointer operand composition: the actual field access is
// itself a possible nil dereference, before evaluating the panic or
// arithmetic marker which consumes its scalar value. Neither trap can
// be reordered or substituted by another same-type source occurrence.
const typedIRFmtPointerProjectedOperandSource = `package main
import "fmt"
type Message struct{ Text, Alt string }
func(m *Message) Error()string { panic(m.Text) }
type Divisor struct{ N, Alt int }
func(q *Divisor) String()string {
 if 10/q.N>3 {return "high"};return "low"
}
type Remainder struct{ N, Alt int }
func(q *Remainder) String()string {
 if 10%q.N==0 {return "exact"};return "remainder"
}
type Fraction struct{ N,D int }
func(f *Fraction) String()string {
 if f.N/f.D>3 {return "high"};return "low"
}
func main(){
 var absent *Message; var nilDiv *Divisor; var nilRem *Remainder; var nilFrac *Fraction
 m:=Message{Text:"field\xff",Alt:"other"}; empty:=Message{Text:"",Alt:"not empty"}
 hi:=Divisor{N:2,Alt:3}; lo:=Divisor{N:4,Alt:8}; zero:=Divisor{Alt:7}
 exact:=Remainder{N:2,Alt:7}; rem:=Remainder{N:3,Alt:9}; remZero:=Remainder{Alt:7}
 fh:=Fraction{N:12,D:2}; fl:=Fraction{N:2,D:8}; fz:=Fraction{N:10,D:0}
 fmt.Printf("message=[%8q] nil=[%8q] empty=%v tail:%d\n",&m,absent,&empty,11)
 fmt.Printf("division=%v|%v|%v|%v tail:%d\n",&hi,&lo,&zero,nilDiv,12)
 fmt.Printf("remainder=%v|%v|%v|%v tail:%d\n",&exact,&rem,&remZero,nilRem,13)
 fmt.Printf("fraction=%v|%v|%v|%v tail:%d\n",&fh,&fl,&fz,nilFrac,14)
}
`

func TestTypedIRFmtPointerProjectedOperandsFreshNativeParity(t *testing.T){
    const trap="%!v(PANIC=String method: runtime error: integer divide by zero)"
    const want="message=[%!q(PANIC=Error method: field\xff)] nil=[<nil>] empty=%!v(PANIC=Error method: ) tail:11\n"+
        "division=high|low|"+trap+"|<nil> tail:12\n"+
        "remainder=exact|remainder|"+trap+"|<nil> tail:13\n"+
        "fraction=high|low|"+trap+"|<nil> tail:14\n"
    typedIRNumericProductionParityExactSourceFirst(t,"example.test/implicit-fmt-pointer-projected-operands",func(*testing.T)string{return typedIRFmtPointerProjectedOperandSource},want,"")
}

func TestTypedIRFmtPointerProjectedOperandsExactSourceAndPhysical(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    p:=readableStraightActualSource(t,typedIRFmtPointerProjectedOperandSource)
    q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual checked new pointer operand source",err)}
    plan,err:=prepareTypedIRFmtRecovery(p,q)
    if err!=nil||plan==nil||len(plan.methods)!=4||len(plan.pointerMethods)!=4||len(plan.pointerTraps)!=5||len(plan.traps)!=9{
        t.Fatal("different exact projected operands marker roster",err)
    }
    panicSites,divisionSites,remainderSites,fieldControls,orderControls:=0,0,0,0,0
    for site,op:=range plan.traps{
        if _,load:=plan.pointerTraps[site];load{continue}
        f:=site.owner
        var candidate typedIRFmtRecoveryCandidate
        for key,sym:=range plan.methods{if sym==f.Symbol{candidate=q.fmtRecoveryCandidates[key]}}
        if candidate.method==nil{t.Fatal("missing actual selected projected operand callback")}
        check:=func()bool{
            proof:=&typedIRFmtRecoveryPlan{program:p,planner:q,traps:map[typedIRRecoverSite]IRInstr{}}
            return proof.sealBody(f,candidate)
        }
        block:=&f.Blocks[site.block]
        if op.Op==IRCall{
            panicSites++
            if !typedIRFmtRecoveryStringPanicSample(p,site,op,plan.pointerTraps){t.Fatal("actual direct string field panic operand not proved")}
            priorSite:=typedIRRecoverSite{owner:f,block:site.block,index:site.index-1}
            prior,ok:=plan.pointerTraps[priorSite]
            if !ok||len(prior.placeRow.Field)!=1||prior.placeRow.Field[0]!=0{t.Fatal("different actual string-field trap")}
            old:=f.Places[prior.place];copied:=old;copied.Field=[]int{1};f.Places[prior.place]=copied
            ordinary:=verifyTypedIR(p)
            admitted:=check();stale:=typedIRFmtRecoveryStringPanicSample(p,site,op,plan.pointerTraps)
            f.Places[prior.place]=old
            if ordinary!=nil||admitted||stale||verifyTypedIR(p)!=nil||!check(){t.Fatal("copied same-type panic field retarget accepted",ordinary)}
            fieldControls++
            continue
        }
        if op.Op!=IRBinary||len(op.Inputs)!=2||!typedIRFmtPointerIntegerDivision(p,site,op,plan.pointerTraps){
            t.Fatal("different actual projected arithmetic marker")
        }
        switch op.Token{case token.QUO:divisionSites++;case token.REM:remainderSites++;default:t.Fatal("different actual arithmetic token")}
        copied:=typedIRRecoverCopiedInstruction(op);copied.Inputs=[]IRValueID{op.Inputs[1],op.Inputs[0]}
        block.Instrs[site.index]=copied
        ordinary:=verifyTypedIR(p);admitted:=check();stale:=typedIRFmtPointerIntegerDivision(p,site,copied,plan.pointerTraps)
        block.Instrs[site.index]=op
        if ordinary!=nil||admitted||stale||verifyTypedIR(p)!=nil||!check(){t.Fatal("copied same-type division/remainder operands accepted",ordinary)}
        // A true two-projection arithmetic operand has two complete
        // receiver/load intervals. Exchange those valid SSA intervals
        // without changing the source consumer operands or source spans.
        // This is ordinary verifier-valid, but source order is wrong.
        first:=typedIRRecoverSite{owner:f,block:site.block,index:site.index-3}
        second:=typedIRRecoverSite{owner:f,block:site.block,index:site.index-1}
        left,leftOK:=plan.pointerTraps[first];right,rightOK:=plan.pointerTraps[second]
        if !leftOK||!rightOK{continue}
        if left.producer.index!=site.index-4||right.producer.index!=site.index-2||
            block.Instrs[first.index].Results[0]!=op.Inputs[0]||block.Instrs[second.index].Results[0]!=op.Inputs[1]{t.Fatal("different complete actual ordered projection intervals")}
        old:=append([]IRInstr(nil),block.Instrs[site.index-4:site.index]...)
        copy(block.Instrs[site.index-4:site.index],[]IRInstr{old[2],old[3],old[0],old[1]})
        ordinary=verifyTypedIR(p);admitted=check()
        copy(block.Instrs[site.index-4:site.index],old)
        if ordinary!=nil||admitted||verifyTypedIR(p)!=nil||!check(){t.Fatal("copied complete pointer operand interval order accepted",ordinary)}
        orderControls++
    }
    if panicSites!=1||divisionSites!=2||remainderSites!=1||fieldControls!=1||orderControls!=1{
        t.Fatal("different independent projected operand control roster",panicSites,divisionSites,remainderSites,fieldControls,orderControls)
    }
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual checked projected pointer operand emission",err)}
    // A composed scalar expression is not a direct receiver projection.
    // The existing direct panic/integer sample contract remains bounded.
    for _,adjacent:=range []string{
        strings.Replace(typedIRFmtPointerProjectedOperandSource,"panic(m.Text)","panic(m.Text+\"!\")",1),
        strings.Replace(typedIRFmtPointerProjectedOperandSource,"10/q.N","10/(q.N+1)",1),
    }{
        actual:=readableStraightActualSource(t,adjacent)
        q,_,err:=typedIRErrorsJoinPrepareOrdinary(actual)
        if err==nil&&q!=nil{err=emitTypedIR(actual,q)}
        if err==nil{t.Fatal("adjacent computed pointer marker operand borrowed a direct projection receipt")}
    }
}


// A separate genuine control witness. A nil receiver must skip the
// faultable right operand of the checked OR and take the checked true
// return. A scalar callback binds an ordinary local definition and
// nested logical branch to its actual checked condition and arm exits.
const typedIRFmtRecoveryControlFreshSource=`package main
import "fmt"
type Gate int
func(g *Gate) String() string {
 if g==nil || *g==0 {return "empty"}
 if *g<0 {panic("bad")}
 return "okay"
}
type Score int
func(s Score) String() string {
 x:=int(s)+1
 if x==0 {panic("zero")}
 if x>0 && x<4 {return "small"} else {return "large"}
}
func main(){
 var absent *Gate
 zero:=Gate(0); negative:=Gate(-1); positive:=Gate(2)
 fmt.Println(absent,&zero,&negative,&positive,Score(-1),Score(1),Score(9))
}
`
func TestTypedIRFmtRecoveryCheckedControlFreshNativeParity(t *testing.T){
    const want="empty empty %!v(PANIC=String method: bad) okay %!v(PANIC=String method: zero) small large\n"
    typedIRNumericProductionParityExactSourceFirst(t,"example.test/implicit-fmt-checked-control",func(*testing.T)string{return typedIRFmtRecoveryControlFreshSource},want,"")
}
func TestTypedIRFmtRecoveryCheckedControlPhysical(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    p:=readableStraightActualSource(t,typedIRFmtRecoveryControlFreshSource)
    q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual checked marker control source",err)}
    plan,err:=prepareTypedIRFmtRecovery(p,q)
    if err!=nil||plan==nil||len(plan.methods)!=2||len(plan.pointerMethods)!=1||len(plan.pointerTraps)!=2||len(plan.traps)!=4{
        t.Fatal("different actual marker and control proof roster",err)
    }
    swapped,retargeted,panicTypeRefusals:=0,0,0
    for key,sym:=range plan.methods{
        f:=p.Function(sym);candidate:=q.fmtRecoveryCandidates[key]
        check:=func()bool{
            proof:=&typedIRFmtRecoveryPlan{program:p,planner:q,traps:map[typedIRRecoverSite]IRInstr{}}
            return proof.sealBody(f,candidate)
        }
        // Actual ordinary panic calls retain the checked empty tuple
        // operation type despite producing zero value rows. Neither
        // an absent type nor an unrelated scalar may borrow that call.
        for _,b:=range f.Blocks[1:]{
            for j,i:=range b.Instrs{
                if i.Op!=IRCall||i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||p.Symbols[i.Symbol].Object!=types.Universe.Lookup("panic"){continue}
                tuple,ok:=p.Types[i.Type].Go.(*types.Tuple)
                if i.Type==0||!ok||tuple.Len()!=0||len(i.Results)!=0||len(i.Inputs)!=1{t.Fatal("different measured ordinary panic empty tuple")}
                scalar:=f.Values[i.Inputs[0]].Type
                if scalar==0||scalar==i.Type{t.Fatal("missing actual adjacent scalar type")}
                for _,typ:=range []IRTypeID{0,scalar}{
                    copied:=i;copied.Type=typ;f.Blocks[b.ID].Instrs[j]=copied
                    ordinary:=verifyTypedIR(p);admitted:=check();f.Blocks[b.ID].Instrs[j]=i
                    if ordinary!=nil||admitted||verifyTypedIR(p)!=nil||!check(){t.Fatal("ordinary-valid copied panic operation type accepted or not restored",ordinary)}
                    panicTypeRefusals++
                }
            }
        }
        var first IRValueID
        for _,b:=range f.Blocks[1:]{
            term:=b.Term
            if term.Kind!=IRBranch{continue}
            if len(term.Inputs)!=1||len(term.Targets)!=2||term.Targets[0]==term.Targets[1]{t.Fatal("different actual checked branch")}
            if first==0{
                first=term.Inputs[0]
                copied:=term;copied.Targets=[]IRBlockID{term.Targets[1],term.Targets[0]}
                f.Blocks[b.ID].Term=copied
                ordinary:=verifyTypedIR(p);admitted:=check()
                f.Blocks[b.ID].Term=term
                if ordinary!=nil||admitted||verifyTypedIR(p)!=nil||!check(){t.Fatal("ordinary-valid copied true/false branch rejected at wrong scope",ordinary)}
                swapped++
                continue
            }
            // The first actual checked truth value dominates the later
            // branch in each acyclic body (including the OR's join).
            // Reuse its ordinary boolean SSA without changing edges.
            if retargeted!=0||!strings.HasSuffix(candidate.dynamic.Go.String(),".Score"){continue}
            if first==term.Inputs[0]||f.Values[first].Type!=f.Values[term.Inputs[0]].Type{continue}
            copied:=term;copied.Inputs=[]IRValueID{first};f.Blocks[b.ID].Term=copied
            ordinary:=verifyTypedIR(p);admitted:=check();f.Blocks[b.ID].Term=term
            if ordinary!=nil||admitted||verifyTypedIR(p)!=nil||!check(){t.Fatal("ordinary-valid copied earlier boolean borrowed branch authority",ordinary)}
            retargeted++
        }
    }
    if swapped!=2||retargeted!=1||panicTypeRefusals!=4{t.Fatal("different actual copied branch/operation control census",swapped,retargeted,panicTypeRefusals)}
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual checked complete control marker emission",err)}
}
