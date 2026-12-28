package compiler

// The final native formatter-domain prepass is not IR lowering or Rust
// emission. Preserve the original pending checked call owner, then (where
// its source/graph profile permits) independently re-prove the other
// actual formatter sites with private planner/type-table transactions.
// No failed planner is ever reused or installed as a native provider.

import (
    "fmt"
    "go/types"
    "maps"
    "reflect"
    "slices"
)

type typedIRDiagnosticInterfaceFmtSite struct{
    Instance typedIRDiagnosticInstance `json:"instance"`
    Block int `json:"block"`
    Instruction int `json:"instruction"`
    CallSpan IRSpan `json:"call_span"`
    Status string `json:"status"`
    Failure *typedIRDiagnosticFailure `json:"failure,omitempty"`
    Detail string `json:"detail,omitempty"`
}
type typedIRDiagnosticInterfaceFmtReport struct{
    Status string `json:"status"`
    Original *typedIRDiagnosticInterfaceFmtSite `json:"original_site,omitempty"`
    Sites []typedIRDiagnosticInterfaceFmtSite `json:"sites"`
    FailedDeclarations []string `json:"failed_declarations"` // distinct checked declaration owners, not override candidates
    Attempted int `json:"attempted"`
    Unmapped int `json:"unmapped"`
    Limits []string `json:"limits"`
}

func typedIRDiagnosticSameFmtError(a,b error)bool{
    if a==nil||b==nil{return a==nil&&b==nil}
    if x,ok:=a.(*irRustError);ok{
        y,yes:=b.(*irRustError)
        return yes&&x!=nil&&y!=nil&&x.span==y.span&&x.message==y.message
    }
    return reflect.TypeOf(a)==reflect.TypeOf(b)&&a.Error()==b.Error()
}
func typedIRDiagnosticFmtCall(plan *typedIRStdCallPlan)bool{
    if plan==nil{return false}
    switch plan.kind{
    case typedIRStdPrint,typedIRStdPrintln,typedIRStdPrintf,typedIRStdSprintf,typedIRStdSprint,typedIRStdSprintln,typedIRStdErrorf:return true
    default:return false
    }
}
func typedIRDiagnosticInterfaceFmtRow(p *IRProgram,b *typedIRInstanceBindings,site typedIRInterfacePendingProof,err error)(typedIRDiagnosticInterfaceFmtSite,error){
    row,x:=typedIRDiagnosticInstanceForFunction(b,site.function)
    out:=typedIRDiagnosticInterfaceFmtSite{Instance:row,Block:site.block,Instruction:site.index,
        CallSpan:site.actual.Span,Status:"fmt_domain_checked"}
    if x!=nil{return out,x}
    if site.actual.Op!=IRCall||!typedIRDiagnosticFmtCall(site.plan)||out.CallSpan.File!=row.Span.File||
        out.CallSpan.Start<row.Span.Start||out.CallSpan.End<out.CallSpan.Start||out.CallSpan.End>row.Span.End{
        return out,fmt.Errorf("different actual formatter diagnostic source call")
    }
    if err==nil{return out,nil}
    out.Status="direct_fmt_domain_failure";out.Detail=err.Error()
    // The failing argument producer may be an earlier call within this
    // same function, not the formatter call span itself. Preserve both.
    e,ok:=err.(*irRustError)
    if !ok||e==nil||p==nil||p.Compiler==nil||p.Compiler.fs==nil||e.span.File!=row.Span.File||
        e.span.File==0||int(e.span.File)>=len(p.Files)||e.span.Start<row.Span.Start||
        e.span.End<e.span.Start||e.span.End>row.Span.End{return out,nil}
    file:=p.Files[e.span.File]
    if file.Path!=row.GoFile||file.AST==nil||e.span.End>len(file.Source){return out,nil}
    tf:=p.Compiler.fs.File(file.AST.Pos())
    if tf==nil||e.span.Start<0||e.span.Start>tf.Size(){return out,nil}
    pos:=tf.PositionFor(tf.Pos(e.span.Start),false)
    if pos.Line<1||pos.Column<1{return out,nil}
    out.Failure=&typedIRDiagnosticFailure{Stage:"interface",Reject:Reject{"typed-ir-unsupported",file.Path,pos.Line,pos.Column,e.message},
        Span:e.span,FrameSpan:row.Span}
    return out,nil
}

func typedIRDiagnosticInterfacePlainProfile(t *typedIRDiagnosticTxn,p *IRProgram)bool{
    return t!=nil&&p!=nil&&p.Compiler!=nil&&p.Entry!=0&&t.manualReady&&
        p.StockProfile!=nil&&p.StockProfile.GoVersion=="go1.26.3"&&
        p.privateBoundedValueAppend==nil&&p.privateBoundedValueAppendPhases==nil&&p.boundedSpreadAppend==nil&&
        !t.maintenanceExpected&&p.manualPlan==nil&&p.manualManifestPath==""&&len(p.manualBodies)==0&&p.externalPlan==nil&&p.externalValueStartup==nil&&p.externalManualProvider==nil&&
        p.dependencyCapsuleInput==nil&&p.dependencyCapsuleProgram==nil&&p.manualUnsafeRegions==nil&&
        p.manualOrdinaryResources==nil&&p.manualResourcePlan==nil&&p.manualLocalResourcePlan==nil&&
        p.localSourceDisposition==nil&&p.selectedSourceDispositions==nil&&p.Compiler.heapProfileName==""&&
        len(p.TestRoots)==0&&p.TestingPackage==nil&&p.TestingType==nil
}

// The old inventory is already consumed and may contain partial domain
// planning state. Only its immutable discovery receipts are consulted.
// An ordinary type added by a previous normal proof is not a license to
// invent different graph ownership in a diagnostic fork.
func typedIRDiagnosticInterfaceGraphUnchanged(i *typedIRInterfaceInventory)bool{
    if i==nil||i.q==nil||i.q.program==nil||i.bindings==nil||i.graph==nil{return false}
    p,b:=i.q.program,i.bindings
    if b.Program!=p||b.Graph!=i.graph||b.Graph.expanded!=i.expanded||
        !slices.Equal(b.Graph.instances,i.instances)||!slices.Equal(b.Graph.closures,i.closures)||
        !maps.Equal(b.functions,i.boundFunctions)||!maps.Equal(b.closures,i.boundClosures)||
        len(p.Types)<len(i.types)||!reflect.DeepEqual(i.types,p.Types[:len(i.types)])||
        !reflect.DeepEqual(i.symbols,p.Symbols)||len(i.bodies)!=len(p.Functions){return false}
    for j,saved:=range i.bodies{
        if saved.function!=p.Functions[j]||!reflect.DeepEqual(saved.actual,*saved.function){return false}
    }
    return true
}

// Discovery/domain proof reads the immutable lowered bodies, exact
// checked source and actual binding edges. The writable registry and
// every new planner belong to a disposable shallow program fork (with
// independent type/symbol and map storage). No graph expansion, stock
// preparation, compiled output, source selection or effect grant is
// performed. The original bodies are read-only and rechecked after each
// probe; any unexpected original-state drift discards extra claims.
func typedIRDiagnosticInterfaceFork(i *typedIRInterfaceInventory)(*typedIRInterfaceInventory,error){
    if !typedIRDiagnosticInterfaceGraphUnchanged(i){return nil,fmt.Errorf("different actual checked interface inventory")}
    original:=i.q.program
    fork:=*original
    fork.Types=slices.Clone(original.Types)
    for j,x:=range original.Types{fork.Types[j].Fields=slices.Clone(x.Fields);fork.Types[j].Params=slices.Clone(x.Params);fork.Types[j].Results=slices.Clone(x.Results)}
    fork.Symbols=slices.Clone(original.Symbols)
    fork.Functions=slices.Clone(original.Functions)
    fork.Packages=slices.Clone(original.Packages)
    fork.Files=slices.Clone(original.Files)
    fork.InitPackages=slices.Clone(original.InitPackages)
    fork.StockPaths=maps.Clone(original.StockPaths)
    fork.packageIDs=maps.Clone(original.packageIDs)
    fork.fileIDs=maps.Clone(original.fileIDs)
    fork.symbolIDs=maps.Clone(original.symbolIDs)
    fork.funcBySymbol=maps.Clone(original.funcBySymbol)
    // Clone every writable type-substitution memo and origin map.
    // A checked generic/constraint method site may resolve its actual
    // receiver again during discovery and domain-family proof. It
    // must not mutate the original graph's memo or provenance.
    oldGraph:=i.bindings.Graph
    graph:=*oldGraph
    graph.context=types.NewContext()
    graph.templateLocalOwners=maps.Clone(oldGraph.templateLocalOwners)
    graph.interfaceMethodOrigins=maps.Clone(oldGraph.interfaceMethodOrigins)
    graph.instances=make([]*typedIRInstance,len(oldGraph.instances))
    for j,old:=range oldGraph.instances{
        if old==nil||old.ID!=IRInstanceID(j+1){return nil,fmt.Errorf("different actual checked diagnostic instance graph")}
        instance:=*old;instance.Args=slices.Clone(old.Args)
        if old.sub!=nil{
            sub:=*old.sub
            sub.context=graph.context
            sub.bindings=maps.Clone(old.sub.bindings)
            sub.memo=maps.Clone(old.sub.memo)
            // The actual graph installs its shared maps into every
            // substitution. Keep their content and share only private
            // copies inside this fork, never the normal graph's maps.
            if !maps.Equal(old.sub.templateLocalOwners,oldGraph.templateLocalOwners)||
                !maps.Equal(old.sub.interfaceMethodOrigins,oldGraph.interfaceMethodOrigins){
                return nil,fmt.Errorf("different actual checked diagnostic substitution owner")
            }
            sub.templateLocalOwners=graph.templateLocalOwners
            sub.interfaceMethodOrigins=graph.interfaceMethodOrigins
            instance.sub=&sub
        }
        graph.instances[j]=&instance
    }
    bindings:=*i.bindings
    bindings.Program=&fork;bindings.Graph=&graph
    bindings.functions=maps.Clone(i.bindings.functions)
    bindings.closures=maps.Clone(i.bindings.closures)
    bindings.locals=maps.Clone(i.bindings.locals)
    for k,v:=range bindings.locals{bindings.locals[k]=maps.Clone(v)}
    bindings.interfaceMethods=slices.Clone(i.bindings.interfaceMethods)
    // The current checked bound/constraint method-site receipts carry
    // actual program/binding/parent/target pointers. Rebind those
    // pointers in copies of the proof receipts rather than borrowing
    // old ownership or suppressing the normal method check.
    bindings.methodSites=maps.Clone(i.bindings.methodSites)
    for fn,sites:=range i.bindings.methodSites{
        copied:=maps.Clone(sites)
        for id,saved:=range sites{
            if saved==nil||saved.program!=original||saved.bindings!=i.bindings||saved.function!=fn||
                saved.parent==nil||saved.target==nil||oldGraph.Instance(saved.parent.ID)!=saved.parent||
                oldGraph.Instance(saved.target.ID)!=saved.target{return nil,fmt.Errorf("different original checked diagnostic method site")}
            site:=*saved
            site.program=&fork;site.bindings=&bindings
            site.parent=graph.Instance(saved.parent.ID);site.target=graph.Instance(saved.target.ID)
            site.ref=typedIRMethodSiteCloneRef(saved.ref);site.instruction=typedIRMethodSiteCloneInstruction(saved.instruction)
            copied[id]=&site
        }
        bindings.methodSites[fn]=copied
    }
    // Rebind the original sealed receiver chronology into this
    // disposable graph/program, preserving its original immutable
    // source/physical snapshots rather than resealing the live IR.
    chronology,ok:=typedIRCloneLoweredReceiverChronologyForFork(i.bindings,&bindings)
    if !ok{return nil,fmt.Errorf("different original checked diagnostic receiver chronology")}
    bindings.receiverChronology=chronology
    // Range-return/defer/branch proof plans carry another layer of
    // owner and closure pointers. Admit no independent extra sites
    // under that separately scoped graph contract yet.
    if len(bindings.rangeReturnOwners)!=0||len(bindings.rangeReturnFrames)!=0||
        len(bindings.rangeDeferOwners)!=0||len(bindings.rangeDeferFrames)!=0||
        len(bindings.rangeBranchOwners)!=0||len(bindings.rangeBranchFrames)!=0{
        return nil,fmt.Errorf("independent formatter inventory with explicit range control receipts is not qualified")
    }
    fresh,err:=collectTypedIRInterfaceInventory(&fork,&bindings)
    if err!=nil{return nil,err}
    if err=fresh.validate();err!=nil{return nil,err}
    if len(fresh.pending)!=len(i.pending)||!reflect.DeepEqual(fresh.pending,i.pending){
        return nil,fmt.Errorf("different actual formatter pending site roster")
    }
    return fresh,nil
}

func(t *typedIRDiagnosticTxn) noteInterfaceFmtFailure(i *typedIRInterfaceInventory,index int,normal error){
    if t==nil||i==nil||i.q==nil||i.q.program!=t.program||t.stage!="interface"||normal==nil||
        index<0||index>=len(i.pending)||!typedIRDiagnosticFmtCall(i.pending[index].plan){return}
    r:=&typedIRDiagnosticInterfaceFmtReport{Status:"owner_only",Sites:[]typedIRDiagnosticInterfaceFmtSite{},FailedDeclarations:[]string{},
        Limits:[]string{"Independent native formatter domain proof is not provider preparation or successful Rust emission."}}
    t.interfaceFmt=r
    defer func(){
        if recover()!=nil{
            r.Status="owner_only";r.Sites=[]typedIRDiagnosticInterfaceFmtSite{};r.Attempted=0;r.Unmapped=0
            r.FailedDeclarations=[]string{}
            if r.Original!=nil{r.FailedDeclarations=append(r.FailedDeclarations,r.Original.Instance.DeclarationID)}
            r.Limits=append(r.Limits,"Independent interface proof encountered an internal refusal; additional claims discarded.")
        }
    }()
    if !t.graphBound||!t.graphCurrent||!t.inventoryComplete||t.bindings==nil||t.bindings!=i.bindings{
        r.Status="unavailable";r.Limits=append(r.Limits,"No complete current checked interface binding graph.");return
    }
    first,err:=typedIRDiagnosticInterfaceFmtRow(t.program,t.bindings,i.pending[index],normal)
    if err!=nil{
        r.Status="unavailable";r.Limits=append(r.Limits,"No exact original formatter call owner: "+err.Error());return
    }
    r.Original=&first;r.FailedDeclarations=append(r.FailedDeclarations,first.Instance.DeclarationID)
    if !typedIRDiagnosticInterfacePlainProfile(t,t.program)||!typedIRDiagnosticInterfaceGraphUnchanged(i){
        r.Limits=append(r.Limits,"Additional formatter proofs require the unchanged ordinary checked graph without explicit manual, test, effect or capsule preparation.");return
    }
    // The actual normal prefix may have interned additional ordinary
    // types while proving earlier sites. Freeze those exact current
    // rows too; the diagnostic forks must not grow or edit them.
    actualTypes:=slices.Clone(t.program.Types)
    for j,x:=range t.program.Types{actualTypes[j].Fields=slices.Clone(x.Fields);actualTypes[j].Params=slices.Clone(x.Params);actualTypes[j].Results=slices.Clone(x.Results)}
    actualOrigins:=maps.Clone(i.graph.interfaceMethodOrigins)
    actualMemos:=map[*typedIRSubstitution]map[types.Type]types.Type{}
    for _,instance:=range i.graph.instances{if instance.sub!=nil{actualMemos[instance.sub]=maps.Clone(instance.sub.memo)}}
    current:=func()bool{
        if !typedIRDiagnosticInterfaceGraphUnchanged(i)||!reflect.DeepEqual(actualTypes,t.program.Types)||
            !maps.Equal(actualOrigins,i.graph.interfaceMethodOrigins){return false}
        for sub,memo:=range actualMemos{if !maps.Equal(memo,sub.memo){return false}}
        return true
    }
    sites:=[]typedIRDiagnosticInterfaceFmtSite{}
    unmapped:=0
    replayed:=false
    for j,site:=range i.pending{
        if !typedIRDiagnosticFmtCall(site.plan)||site.actual.Op!=IRCall{continue}
        // One fresh discovery/planner per actual site, not a previous
        // failed planner or a whole application/provider replay. Domain
        // probes are independently scoped, not an asserted successful
        // prefix of the original normal finalization.
        fresh,e:=typedIRDiagnosticInterfaceFork(i)
        if e!=nil{
            if !current(){t.graphCurrent=false}
            r.Limits=append(r.Limits,"Independent formatter inventory unavailable: "+e.Error());return
        }
        target:=fresh.pending[j]
        plan,e:=fresh.q.standardInterfaceCall(target.actual.Symbol)
        if e!=nil||plan==nil||*plan!=*target.plan{
            r.Limits=append(r.Limits,"Independent formatter plan identity changed; all additional claims discarded.");return
        }
        fresh.q.demandStandardMethods(plan)
        probe:=fresh.q.withNativeReturnFamilyProof(func()error{return fresh.q.proveNativeFmtDomain(target.function,target.actual,plan)})
        if !current(){
            r.Limits=append(r.Limits,"Original checked graph changed during independent formatter investigation; additional claims discarded.")
            t.graphCurrent=false;return
        }
        if index==j{
            if !typedIRDiagnosticSameFmtError(normal,probe){
                r.Limits=append(r.Limits,"Original normal refusal did not reproduce in the isolated formatter proof; additional claims discarded.");return
            }
            replayed=true
        }
        row,e:=typedIRDiagnosticInterfaceFmtRow(t.program,t.bindings,site,probe)
        if e!=nil{unmapped++;continue}
        sites=append(sites,row)
    }
    if !replayed{r.Limits=append(r.Limits,"Original formatter refusal not independently replayed.");return}
    r.Sites=sites;r.Attempted=len(sites)+unmapped;r.Unmapped=unmapped;r.Status="complete"
    failed:=map[string]bool{}
    for _,site:=range sites{if site.Status=="direct_fmt_domain_failure"{failed[site.Instance.DeclarationID]=true}}
    r.FailedDeclarations=slices.Collect(maps.Keys(failed));slices.Sort(r.FailedDeclarations)
    if unmapped!=0{r.Status="partial";r.Limits=append(r.Limits,fmt.Sprintf("%d actual formatter site owners were unproved.",unmapped))}
}
