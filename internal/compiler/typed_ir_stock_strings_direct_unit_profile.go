package compiler

// Bounded checked-unit source/use receipt for the existing raw strings
// owner. The old ordinary command source proof remains unchanged.
// Reuse actual original Test root source and synchronous reach proof;
// no unproved startup invocation can lend later Test authority.
import (
    "bytes"
    "fmt"
    "go/types"
    "reflect"
)
type typedIRStringDirectUnitReceipt struct{
    program *IRProgram
    profile *typedIRStockProfile
    source *types.Package
    stock *types.Package
    roots []IRTestRoot
    testing []byte
    reach map[IRSymbolID]bool
}
func prepareTypedIRStringDirectUnitReceipt(p *IRProgram,stock *types.Package)(*typedIRStringDirectUnitReceipt,error){
    bad:=func(detail string)(*typedIRStringDirectUnitReceipt,error){return nil,fmt.Errorf("unproved ordinary strings unit source: %s",detail)}
    if p==nil||stock==nil||stock.Path()!="strings"||!stock.Complete()||p.packageIDs[stock]!=0||!p.StockPaths["strings"]||
        !typedIRMathPureOrdinaryUnit(p,p.StockProfile)||len(p.Packages)!=2||p.Packages[1].Source==nil||p.Compiler==nil||p.Compiler.ext==nil{
        return bad("actual checked original unit profile")
    }
    source:=p.Packages[1].Source.Type
    if source==nil||p.packageIDs[source]!=p.Packages[1].ID||!p.testingOwnsStandardImport(source,p.TestingPackage)||
        len(source.Imports())!=2{return bad("complete actual local strings/testing roots")}
    canonical,err:=p.Compiler.ext.Import("strings")
    if err!=nil||canonical!=stock{return bad("different actual canonical strings owner")}
    foundString,foundTesting:=false,false
    for _,dep:=range source.Imports(){
        switch dep{
        case stock:foundString=true
        case p.TestingPackage:foundTesting=true
        default:return bad("additional actual direct unit root")
        }
    }
    if !foundString||!foundTesting{return bad("actual direct strings/testing root inverse")}
    // This existing exact original unit proof authenticates canonical
    // testing profile and physical Test roots, rejects every unknown
    // synchronous startup invocation and every startup spawn, and
    // subtracts all actually startup-reachable local functions.
    reach,err:=typedIRMathPureUnitReach(p,p.StockProfile)
    if err!=nil{return nil,err}
    if len(reach)==0{return bad("missing actual post-initialization Test reach")}
    for _,test:=range p.TestRoots{
        if test.Package!=p.Packages[1].ID||test.Object==nil||test.Object.Pkg()!=source||
            !reach[test.Symbol]{return bad("different actual local bound Test root")}
    }
    return &typedIRStringDirectUnitReceipt{p,p.StockProfile,source,stock,append([]IRTestRoot(nil),p.TestRoots...),
        append([]byte(nil),p.TestingProfile...),reach},nil
}
func(r *typedIRStringDirectUnitReceipt) matches(p *IRProgram,stock *types.Package)bool{
    return r!=nil&&r.program==p&&p!=nil&&r.profile==p.StockProfile&&r.stock==stock&&
        r.source!=nil&&len(p.Packages)==2&&p.Packages[1].Source!=nil&&p.Packages[1].Source.Type==r.source&&
        typedIRMathPureOrdinaryUnit(p,r.profile)&&len(r.reach)!=0&&reflect.DeepEqual(r.roots,p.TestRoots)&&
        bytes.Equal(r.testing,p.TestingProfile)
}
func(r *typedIRStringDirectUnitReceipt) ownsSite(f *IRFunction,stock *types.Package)bool{
    return r!=nil&&r.matches(r.program,stock)&&f!=nil&&r.program.Function(f.Symbol)==f&&
        f.Package==r.program.packageIDs[r.source]&&r.reach[f.Symbol]
}
func(r *typedIRStringDirectUnitReceipt) revalidate()error{
    if r==nil||!r.matches(r.program,r.stock){return fmt.Errorf("different final checked strings unit source/test-root receipt")}
    fresh,err:=prepareTypedIRStringDirectUnitReceipt(r.program,r.stock)
    if err!=nil{return err}
    if fresh==nil||fresh.source!=r.source||!reflect.DeepEqual(fresh.roots,r.roots)||
        !bytes.Equal(fresh.testing,r.testing)||!reflect.DeepEqual(fresh.reach,r.reach){
        return fmt.Errorf("different final checked strings unit reach/owner receipt")
    }
    return nil
}

// At final source/use sealing, independently consume every physical
// local reference to this one actual stock owner. The ordinary unit
// receipt has no dormant source-only or retained function authority.
func(r *typedIRStringDirectUnitReceipt) checkOperationRoster(s *typedIRStringIndexProvider)error{
    fail:=func()error{return fmt.Errorf("different complete checked strings unit operation roster")}
    if r==nil||s==nil||s.unit!=r||s.program!=r.program||s.origin==nil||s.origin.Pkg()!=r.stock||
        !r.matches(s.program,r.stock)||len(s.sites)==0||len(s.references)!=0||len(s.unrooted)!=0{return fail()}
    type point struct{f *IRFunction;b IRBlockID;j int}
    roster:=map[point]*typedIRCheckedExternalFunctionSite{}
    repeatSites:=0
    if s.repeat!=nil&&(s.unitRepeat==nil||!s.unitRepeat.matches(s)){return fail()}
    if s.repeat==nil&&s.unitRepeat!=nil{return fail()}
    for _,site:=range s.sites{
        if site==nil||!r.ownsSite(site.caller,r.stock)||site.origin==nil||site.origin.Pkg()!=r.stock||
            site.origin!=s.origin&&site.origin!=s.splitN&&!s.splitAffixOrigin(site.origin)&&site.origin!=s.repeat||
            site.block==0||int(site.block)>=len(site.caller.Blocks)||site.index<0||site.index>=len(site.caller.Blocks[site.block].Instrs){return fail()}
        k:=point{site.caller,site.block,site.index}
        if roster[k]!=nil{return fail()}
        roster[k]=site
        if s.repeat!=nil&&site.origin==s.repeat{
            a,ok:=s.unitRepeat.sites[typedIRStringUnitRepeatPoint{site.caller,site.block,site.index}]
            if !ok||a.physical==nil||!site.same(a.physical){return fail()}
            repeatSites++
        }
    }
    if s.unitRepeat!=nil&&(repeatSites==0||repeatSites!=len(s.unitRepeat.sites)){return fail()}
    for _,f:=range s.program.Functions{
        if f==nil{return fail()}
        for _,place:=range f.Places[1:]{if obj:=s.symbol(place.Symbol);obj!=nil&&obj.Pkg()==r.stock{return fail()}}
        for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
            obj:=s.symbol(i.Symbol)
            if obj==nil||obj.Pkg()!=r.stock{continue}
            key:=point{f,block.ID,j}
            site:=roster[key]
            if site==nil||i.Op!=IRCall||site.origin!=obj||!r.ownsSite(f,r.stock){return fail()}
            actual,err:=s.checkedSite(f,block.ID,j)
            if err!=nil{return err}
            if !site.same(actual){return fail()}
            delete(roster,key)
        }}
    }
    if len(roster)!=0{return fail()}
    return nil
}

// The old command Index keeps its existing provenance proof. In the
// new unit-only route independently check the stronger ordered raw
// scalar samples, just like the new direct Split/affix operations.
func(s *typedIRStringIndexProvider) checkUnitIndexArguments(site *typedIRCheckedExternalFunctionSite)error{
    if s==nil||s.unit==nil||site==nil||site.expression==nil||site.caller==nil{return fmt.Errorf("missing actual strings unit Index site")}
    i:=site.instruction
    if site.origin!=s.origin||!typedIRStringIndexSignature(site.origin)||len(site.expression.Args)!=2||
        len(i.Inputs)!=2||len(i.Results)>1||!types.Identical(site.source.Info.TypeOf(site.expression),types.Typ[types.Int]){
        return irUnsupported(i.Span,"different canonical strings unit Index operation")
    }
    frame:=typedIRStockScalarProducerFrame(s.program,site.caller,nil)
    if frame==nil{return irUnsupported(i.Span,"missing checked strings unit Index sampled frame")}
    at:=typedIRFormatFloatPoint{block:site.block,row:site.index}
    budget,last:=256,-1
    for j,v:=range i.Inputs{
        expr:=site.expression.Args[j]
        want:=types.Typ[types.String]
        _,sample,ok:=typedIRStockSampledScalarArgument(s.program,site.caller,frame,i,at,expr,v,want,false)
        if !ok||!typedIRStockSampledScalarDynamicArgument(s.program,s.bindings,site.caller,frame,at,sample,expr,v,want,0,&budget,&last){
            return irUnsupported(i.Span,"different actual strings unit Index argument source/order")
        }
    }
    return nil
}
