package compiler

import (
    "bytes"
    "go/types"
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
