package compiler

// Reuse the canonical ordinary initialized text-error provider for the
// explicit resource method boundary, without granting any new external
// operation or treating an interface value as a public resource result.
import (
    "encoding/json"
    "fmt"
    "go/types"
)

type typedIRInitializedLibraryResourceErrorSite struct {
    caller IRSymbolID
    span IRSpan
    symbol IRSymbolID
    instance IRInstanceID
}
type typedIRInitializedLibraryResourceErrorScope struct {
    constructors *typedIRSelectedTextErrorCalls
    isCalls int
    sites map[typedIRInitializedLibraryResourceErrorSite]bool
}
func (s *typedIRInitializedLibraryResourceErrorScope)owns(f *IRFunction,i IRInstr)bool{
    return s!=nil&&f!=nil&&i.Op==IRCall&&i.Callee==0&&i.Receiver==IRReceiverNone&&
        s.sites[typedIRInitializedLibraryResourceErrorSite{f.Symbol,i.Span,i.Symbol,i.Instance}]
}
func typedIRInitializedLibraryResourceErrorsFor(p *IRProgram,q *typedIRInterfacePlanner,enabled bool)(*typedIRInitializedLibraryResourceErrorScope,error){
    fail:=func(detail string)(*typedIRInitializedLibraryResourceErrorScope,error){return nil,fmt.Errorf("unproved actual initialized library resource errors: %s",detail)}
    scope:=&typedIRInitializedLibraryResourceErrorScope{sites:map[typedIRInitializedLibraryResourceErrorSite]bool{}}
    imported:=false
    for _,row:=range p.Packages[1:]{
        for _,dep:=range row.Source.Type.Imports(){
            if p.packageIDs[dep]!=0{continue}
            if !enabled||dep.Path()!="errors"||!p.StockPaths[dep.Path()]||!q.ownsStandardImport(row.Source.Type,dep){
                return fail("actual canonical resource error import owner")
            }
            imported=true
        }
    }
    if !imported{return scope,nil}
    canonical,err:=q.actualStockPackage("errors")
    if err!=nil||canonical==nil{return fail("actual canonical resource errors owner")}
    newCalls:=0
    for _,f:=range p.Functions{
        if f==nil{return fail("actual resource error call frame")}
        for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
            if i.Symbol==0{continue}
            if int(i.Symbol)>=len(p.Symbols){return fail("actual resource error call symbol")}
            sym:=p.Symbols[i.Symbol]
            if !sym.External{continue}
            fn,ok:=sym.Object.(*types.Func)
            source:=p.SourcePackage(f.Package)
            if !ok||fn.Pkg()!=canonical||fn.Origin()!=fn||canonical.Scope().Lookup(fn.Name())!=fn||
                i.Op!=IRCall||i.Callee!=0||i.Receiver!=IRReceiverNone||source==nil||!q.ownsStandardImport(source.Type,canonical){
                return fail("actual direct checked resource error call")
            }
            call,err:=q.standardInterfaceCall(i.Symbol)
            if err!=nil||call==nil{return fail("actual existing canonical resource error operation")}
            if err=q.stock.checkExternalInstance(i);err!=nil{return nil,err}
            if fn.Name()=="New"&&call.kind==typedIRStdErrorNew&&f.InitOwner&&len(i.Results)==1{
                newCalls++
            }else if fn.Name()=="Is"&&call.kind==typedIRStdErrorIs&&q.stock.errorWrapping!=nil&&
                q.stock.errorWrapping.owns(q.stock,f,i){
                scope.isCalls++
            }else{return fail("only exact initialized text-error roots and actual canonical errors.Is")}
            key:=typedIRInitializedLibraryResourceErrorSite{f.Symbol,i.Span,i.Symbol,i.Instance}
            if scope.sites[key]{return fail("distinct actual resource error site")}
            scope.sites[key]=true
        }}
    }
    if newCalls==0{return fail("actual source initializer text-error roots")}
    graph,err:=prepareTypedIRStockDependencyGraph(q,p.StockProfile,typedIRStockErrorsSourceSpec())
    if err!=nil{return nil,err}
    constructor,err:=prepareTypedIRSelectedTextErrorCalls(q.stock,graph)
    if err!=nil{return nil,err}
    if constructor==nil||len(constructor.sites)!=newCalls{return fail("actual complete initialized resource text-error constructor census")}
    seen:=map[*types.Var]bool{}
    for _,row:=range constructor.sites{
        init:=row.initializer
        if init==nil||init.variable==nil||seen[init.variable]{return fail("each actual errors.New initializes one distinct original error-global slot")}
        seen[init.variable]=true
    }
    scope.constructors=constructor
    return scope,nil
}

func (r *typedIRInitializedLibraryResourcePlan)errorReceipt()([]byte,error){
    if r==nil||r.errorTupleScope==nil{return nil,fmt.Errorf("missing actual receiver byte/error result scope")}
    type methodRow struct{
        Name string
        InputParameters []int
        Returns []typedIRInitializedLibraryErrorReturn
    }
    methods:=[]methodRow{}
    for _,row:=range r.methods{if row.ByteErrorTuple{
        methods=append(methods,methodRow{row.Name,append([]int{},row.ByteInputParameters...),r.errorTupleScope.returns[row.Symbol]})
    }}
    receipt:=struct{
        Schema,Status string
        Methods []methodRow
        SingletonRoots []typedIRInitializedLibraryErrorRoot
        CanonicalIsCalls int
        PreservesSimultaneousValueAndError,RustOwnedByteCopy,PreservesNilEmpty,ActualErrorIdentity,PublicRawGoErrors bool
    }{"go2rust-initialized-library-resource-byte-error-results/v1","actual_checked_receiver_byte_and_initialized_error_identity_result_emission_not_executed",
        methods,r.errorTupleScope.roots,r.errorIsCalls,true,true,true,true,false}
    raw,err:=json.MarshalIndent(receipt,"","  ");if err!=nil{return nil,err}
    return append(raw,'\n'),nil
}
