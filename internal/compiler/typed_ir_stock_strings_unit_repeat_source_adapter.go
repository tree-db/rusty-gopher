package compiler

// Private bounded ordinary unit Repeat source/physical receipt for
// the already measured direct strings unit owner. This does not
// install a second stock provider or infer a startup action from a
// source-only unresolved dependency graph. Fatal Repeat in unit
// mode remains outside this bounded nonpanic profile.
import (
    "fmt"
    "go/types"
    "reflect"
)

type typedIRStringUnitRepeatPoint struct{
    caller *IRFunction
    block IRBlockID
    index int
}
type typedIRStringUnitRepeatSite struct{
    physical *typedIRCheckedExternalFunctionSite
    edge typedIRStockStartupRoot
    sample [2]typedIRFormatFloatPoint
    bound typedIRStringUnitRepeatNonpanicBound
}
type typedIRStringUnitRepeatReceipt struct{
    unit *typedIRStringDirectUnitReceipt
    graph *typedIRStockDependencyGraph
    facts *typedIRStringRepeatSourceFacts
    bits *typedIRBitsSourceProfile
    sites map[typedIRStringUnitRepeatPoint]typedIRStringUnitRepeatSite
}

// Only the actual selected strings source is a registered dependency
// source in this independent method proof. Its real imported exports
// remain unresolved obligations. The ordinary direct-unit owner has
// separately authenticated this exact selected package and test
// observer scope; no dependency path is granted native ownership here.
func prepareTypedIRStringUnitRepeatReceipt(q *typedIRInterfacePlanner,unit *typedIRStringDirectUnitReceipt,origin *types.Func)(*typedIRStringUnitRepeatReceipt,error){
    fail:=func(detail string)(*typedIRStringUnitRepeatReceipt,error){return nil,fmt.Errorf("unproved ordinary strings unit Repeat source: %s",detail)}
    if q==nil||q.program==nil||unit==nil||!typedIRStringRepeatSignature(origin)||!unit.matches(q.program,origin.Pkg()){
        return fail("actual canonical checked unit owner")
    }
    if err:=unit.revalidate();err!=nil{return nil,err}
    profile:=q.program.StockProfile
    specs:=typedIRStockInventorySpec{path:"strings",name:"strings",
        selected:[]string{"builder.go","clone.go","compare.go","iter.go","reader.go","replace.go","search.go","strings.go"},
        sources:typedIRStringIndexPins()}
    g,err:=prepareTypedIRStockDependencyGraph(q,profile,specs)
    if err!=nil{return nil,err}
    if g==nil||g.owners["strings"]!=origin.Pkg()||len(g.nodes)!=1||g.nodes["strings"]==nil||len(g.roots)==0{
        return fail("actual selected strings source node")
    }
    for _,root:=range g.roots{if root.owner!=unit.source||root.dep!=origin.Pkg(){return fail("different actual physical strings root")}}
    deps:=[]string{"errors","internal/abi","internal/bytealg","internal/stringslite","io","iter","math/bits","sync","unicode","unicode/utf8","unsafe"}
    if len(g.unresolved)!=len(deps){return fail("different actual selected method dependency inverse")}
    for _,path:=range deps{if g.unresolved[path]==nil||g.unresolved[path]!=g.owners[path]{return fail("different actual selected method dependency")}}
    checked,err:=checkTypedIRStockStartupSource(g,origin.Pkg())
    if err!=nil{return nil,err}
    facts,err:=proveTypedIRStringRepeatSourceFacts(checked)
    if err!=nil{return nil,err}
    meta,ok:=profile.packages["math/bits"]
    if !ok{return fail("missing actual selected multiply source")}
    bits,err:=authenticateTypedIRBitsSource(profile.GoVersion,profile.GoRoot,meta)
    if err!=nil{return nil,err}
    if facts==nil||facts.canonical!=origin||bits==nil{return fail("different actual selected Repeat source")}
    return &typedIRStringUnitRepeatReceipt{unit,g,facts,bits,map[typedIRStringUnitRepeatPoint]typedIRStringUnitRepeatSite{}},nil
}
func(r *typedIRStringUnitRepeatReceipt) matches(s *typedIRStringIndexProvider)bool{
    return r!=nil&&s!=nil&&s.unitRepeat==r&&s.repeat!=nil&&r.unit==s.unit&&r.unit!=nil&&
        r.unit.matches(s.program,s.repeat.Pkg())&&r.graph!=nil&&r.graph.program==s.program&&
        r.facts!=nil&&r.facts.source!=nil&&r.facts.source.graph==r.graph&&r.facts.canonical==s.repeat&&r.bits!=nil
}
func(r *typedIRStringUnitRepeatReceipt) proveSite(s *typedIRStringIndexProvider,site *typedIRCheckedExternalFunctionSite)(typedIRStringUnitRepeatSite,error){
    fail:=func(detail string)(typedIRStringUnitRepeatSite,error){return typedIRStringUnitRepeatSite{},fmt.Errorf("unproved checked unit Repeat site: %s",detail)}
    if !r.matches(s)||site==nil||site.origin!=s.repeat||site.source==nil||site.source.Type!=r.unit.source||
        site.expression==nil||!r.unit.ownsSite(site.caller,s.repeat.Pkg()){
        return fail("actual checked post-startup direct source owner")
    }
    edge,err:=typedIRSelectedStockPhysicalImport(r.graph,site.source,site.instruction.Span.File,s.repeat.Pkg(),site.expression.Fun)
    if err!=nil{return typedIRStringUnitRepeatSite{},err}
    frame:=typedIRStockScalarProducerFrame(s.program,site.caller,nil)
    points,err:=typedIRStringRepeatSampledArgs(s.program,s.bindings,site,frame)
    if err!=nil{return typedIRStringUnitRepeatSite{},err}
    bound,err:=proveTypedIRStringUnitRepeatNonpanicSource(s.program,site)
    if err!=nil{return typedIRStringUnitRepeatSite{},err}
    return typedIRStringUnitRepeatSite{site,edge,points,bound},nil
}
func(a typedIRStringUnitRepeatSite) same(b typedIRStringUnitRepeatSite)bool{
    return a.physical!=nil&&b.physical!=nil&&a.physical.same(b.physical)&&a.edge==b.edge&&a.sample==b.sample&&a.bound==b.bound
}
func(r *typedIRStringUnitRepeatReceipt) sealSite(s *typedIRStringIndexProvider,site *typedIRCheckedExternalFunctionSite)error{
    proof,err:=r.proveSite(s,site)
    if err!=nil{return err}
    key:=typedIRStringUnitRepeatPoint{site.caller,site.block,site.index}
    if r.sites==nil||r.sites[key].physical!=nil{return fmt.Errorf("duplicate actual checked strings unit Repeat site")}
    r.sites[key]=proof
    return nil
}
func(r *typedIRStringUnitRepeatReceipt) checkSite(s *typedIRStringIndexProvider,site *typedIRCheckedExternalFunctionSite)error{
    proof,err:=r.proveSite(s,site)
    if err!=nil{return err}
    key:=typedIRStringUnitRepeatPoint{site.caller,site.block,site.index}
    if old,ok:=r.sites[key];ok&&!old.same(proof){return fmt.Errorf("different final checked strings unit Repeat sampled bound")}
    return nil
}
func(r *typedIRStringUnitRepeatReceipt) revalidate(s *typedIRStringIndexProvider)error{
    if !r.matches(s)||len(r.sites)==0{return fmt.Errorf("different actual final checked unit Repeat source receipt")}
    fresh,err:=prepareTypedIRStringUnitRepeatReceipt(r.graph.planner,r.unit,s.repeat)
    if err!=nil{return err}
    if fresh==nil||!r.graph.same(fresh.graph)||r.facts.canonical!=fresh.facts.canonical||*r.bits!=*fresh.bits||
        !reflect.DeepEqual(r.facts.pins,fresh.facts.pins){
        return fmt.Errorf("different final checked unit Repeat source graph")
    }
    // One complete original provider site roster, independently rejoin
    // all checked Repeat positions and no new mixed member authority.
    seen:=map[typedIRStringUnitRepeatPoint]bool{}
    for _,site:=range s.sites{
        if site==nil||site.origin!=s.repeat{continue}
        key:=typedIRStringUnitRepeatPoint{site.caller,site.block,site.index}
        if seen[key]{return fmt.Errorf("duplicate final checked unit Repeat site")}
        old,ok:=r.sites[key]
        if !ok{return fmt.Errorf("missing final checked unit Repeat bound")}
        actual,err:=s.checkedSite(site.caller,site.block,site.index)
        if err!=nil{return err}
        proof,err:=r.proveSite(s,actual)
        if err!=nil{return err}
        if !old.same(proof){return fmt.Errorf("different final checked unit Repeat operand/source bound")}
        seen[key]=true
    }
    if len(seen)!=len(r.sites){return fmt.Errorf("different complete final unit Repeat site census")}
    return nil
}

// Reuse the independently reviewed command Repeat sample proof and raw
// renderer. The latter is only reached from this unit's exact
// nonpanicking source/physical site receipt; its logical fatal checks
// cannot fire in the admitted domain. A future combined command
// owner can share this helper with its separately qualified fatal path.
func typedIRStringRepeatSampledArgs(p *IRProgram,b *typedIRInstanceBindings,site *typedIRCheckedExternalFunctionSite,frame *typedIRFormatFloatFrame)([2]typedIRFormatFloatPoint,error){
    var result [2]typedIRFormatFloatPoint
    if p==nil||b==nil||site==nil||site.caller==nil||site.expression==nil||frame==nil||
        len(site.instruction.Inputs)!=2||len(site.expression.Args)!=2{return result,fmt.Errorf("missing actual Repeat sampled argument frame")}
    i,f:=site.instruction,site.caller
    at:=typedIRFormatFloatPoint{block:site.block,row:site.index}
    budget,last:=256,-1
    for k,want:=range []types.Type{types.Typ[types.String],types.Typ[types.Int]}{
        expr:=site.expression.Args[k]
        _,sample,ok:=typedIRStockSampledScalarArgument(p,f,frame,i,at,expr,i.Inputs[k],want,false)
        if !ok||!typedIRStockSampledScalarDynamicArgument(p,b,f,frame,at,sample,expr,i.Inputs[k],want,0,&budget,&last){
            return result,irUnsupported(i.Span,"different actual Repeat source sample/order")
        }
        result[k]=sample
    }
    return result,nil
}

func typedIRRawStringRepeatInstruction(e irRustEmitter,i IRInstr)(string,bool,error){
    fail:=func()(string,bool,error){return "",true,irUnsupported(i.Span,"unproved native raw strings.Repeat instruction")}
    if e.p==nil||e.fn==nil||len(i.Inputs)!=2||len(i.Results)>1||i.Op!=IRCall{return fail()}
    for j,id:=range i.Inputs{
        t,err:=e.valueType(id);if err!=nil{return "",true,err}
        rust,err:=e.rustType(t);if err!=nil{return "",true,err}
        want:="Vec<u8>";if j==1{want="i64"}
        if rust!=want{return fail()}
    }
    if len(i.Results)==1{
        t,err:=e.valueType(i.Results[0]);if err!=nil{return "",true,err}
        rust,err:=e.rustType(t);if err!=nil{return "",true,err}
        if rust!="Vec<u8>"{return fail()}
    }
    expr:=fmt.Sprintf("{ let __rg_repeat_s = &(%s); let __rg_repeat_n: i64 = %s; "+
        "if __rg_repeat_n < 0 { crate::typed_ir_runtime::write_bytes(b\"panic: strings: negative Repeat count\\n\"); std::process::exit(2); } "+
        "if __rg_repeat_n == 1 { __rg_repeat_s.to_vec() } "+
        "else if __rg_repeat_n == 0 || __rg_repeat_s.is_empty() { Vec::new() } "+
        "else { let __rg_repeat_count = __rg_repeat_n as usize; "+
        "if !__rg_repeat_s.len().checked_mul(__rg_repeat_count).is_some_and(|n| n <= i64::MAX as usize) { "+
        "crate::typed_ir_runtime::write_bytes(b\"panic: strings: Repeat output length overflow\\n\"); std::process::exit(2); } "+
        "__rg_repeat_s.repeat(__rg_repeat_count) } }",e.value(i.Inputs[0]),e.value(i.Inputs[1]))
    if len(i.Results)==0{return "let _ = "+expr+";\n",true,nil}
    return e.value(i.Results[0])+" = "+expr+";\n",true,nil
}

