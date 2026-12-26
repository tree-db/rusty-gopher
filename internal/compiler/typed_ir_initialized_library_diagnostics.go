package compiler

// Optional selected ordinary initialized-library failure diagnostics.
// Independent selected-root probes use the same checked preparation and
// in-memory emitter as normal translation. They neither grant a manual
// body contract nor publish any Rust files.
import (
    "encoding/json"
    "errors"
    "fmt"
    "go/ast"
    "go/types"
    "path/filepath"
    "sort"
)

// The ordinary refusal is authoritative even when the host cannot
// provide the diagnostic-only anonymous report publication primitive.
var errTypedIRInitializedLibraryDiagnosticReportCapability=errors.New("initialized library diagnostic report publication unavailable")
var errTypedIRInitializedLibraryDiagnosticReportCommittedUnverified=errors.New("initialized library diagnostic report link succeeded; requested pathname could not be verified")

type typedIRInitializedLibraryDiagnosticTxn struct{
    paths *typedIRDiagnosticTxn
    src,selector string
    names []string
    program *IRProgram
    profile typedIRInitializedLibraryDiagnosticProfile
    stage string
}

type typedIRInitializedLibraryDiagnosticSource struct{
    ID string `json:"id"`
    Package string `json:"package"`
    Function string `json:"function"`
    GoFile string `json:"go_file"`
    GoSHA256 string `json:"go_sha256"`
    GoFileVersion string `json:"go_file_version"`
    DeclarationSHA256 string `json:"declaration_sha256"`
    BodySHA256 string `json:"body_sha256,omitempty"`
    GoSignature string `json:"go_signature"`
    Line int `json:"line"`
    Column int `json:"column"`
    SourceStart int `json:"source_start"`
    SourceEnd int `json:"source_end"`
}
type typedIRInitializedLibraryDiagnosticRow struct{
    Name string `json:"name"`
    Source *typedIRInitializedLibraryDiagnosticSource `json:"source,omitempty"`
    DirectSourceCalls []string `json:"direct_source_calls,omitempty"`
    Status string `json:"status"`
    Stage string `json:"stage"`
    Failure *Reject `json:"failure,omitempty"`
    FailureOwner *typedIRInitializedLibraryDiagnosticSource `json:"failure_owner,omitempty"`
    ObservedRelation string `json:"observed_relation,omitempty"`
    ObservedSourceCallPath []string `json:"observed_source_call_path,omitempty"`
}
type typedIRInitializedLibraryFailureReport struct{
    Schema string `json:"schema"`
    Scope string `json:"scope"`
    Package string `json:"package,omitempty"`
    RequestedExports []string `json:"requested_exports"`
    SourceSHA256 string `json:"source_sha256,omitempty"`
    EffectiveGoProfileSHA256 string `json:"effective_go_profile_sha256,omitempty"`
    GoExecutableSHA256 string `json:"go_executable_sha256,omitempty"`
    GoSelectionSHA256 string `json:"go_selection_sha256,omitempty"`
    CombinedStage string `json:"combined_stage"`
    OriginalFailure Reject `json:"original_failure"`
    Exports []typedIRInitializedLibraryDiagnosticRow `json:"exports"`
    OutputPublished bool `json:"output_published"`
    RuntimeExecuted bool `json:"runtime_executed"`
    ManualOverrideAuthority bool `json:"manual_override_authority"`
    Limits []string `json:"limits"`
}

func runTypedIRInitializedLibraryDiagnostics(src,selector,out,report string,names []string)int{
    paths,err:=prepareTypedIRDiagnostics(src,out,typedIRDiagnosticOptions{Path:report,Scope:"selected"})
    if err!=nil||paths==nil{
        if err==nil{err=fmt.Errorf("missing explicit fresh diagnostic path")}
        fail("typed-ir-initialized-library-diagnostics",err.Error())
    }
    t:=&typedIRInitializedLibraryDiagnosticTxn{paths:paths,src:src,selector:selector,names:append([]string(nil),names...),stage:"source"}
    return runTypedIRInitializedLibraryWithFailureDiagnostics(src,selector,paths.out,t,names)
}

func(t *typedIRInitializedLibraryDiagnosticTxn) finishFailure(){
    x:=recover()
    if x!=nil{typedIRInitializedLibraryDiagnosticRepanic(x,t.collect)}
}

// An unexpected failure in a best-effort independent probe must never
// replace the original structured normal refusal. Non-Reject panics
// are propagated without running diagnostic probes.
func typedIRInitializedLibraryDiagnosticCollectSafely(collect func()error)(err error){
    defer func(){
        if x:=recover();x!=nil{err=fmt.Errorf("independent selected diagnostic probe panicked (%T)",x)}
    }()
    return collect()
}
func typedIRInitializedLibraryDiagnosticRepanic(x any,collect func(Reject)error){
    if original,ok:=x.(Reject);ok{
        if err:=typedIRInitializedLibraryDiagnosticCollectSafely(func()error{return collect(original)});err!=nil{
            fmt.Println(typedIRInitializedLibraryDiagnosticFailureNotice(err))
        }
    }
    panic(x)
}

func typedIRInitializedLibraryDiagnosticFailureNotice(err error)string{
    if errors.Is(err,errTypedIRInitializedLibraryDiagnosticReportCommittedUnverified){
        return "typed-ir initialized library diagnostics: "+err.Error()
    }
    return fmt.Sprintf("typed-ir initialized library diagnostics unavailable: %s",err)
}

func typedIRInitializedLibraryDiagnosticSourceFor(p *IRProgram,d typedIRDiagnosticDeclaration)*typedIRInitializedLibraryDiagnosticSource{
    span:=p.SpanNode(d.decl)
    return &typedIRInitializedLibraryDiagnosticSource{ID:d.ID,Package:d.Package,Function:d.Function,GoFile:d.GoFile,
        GoSHA256:d.GoSHA256,GoFileVersion:d.GoFileVersion,DeclarationSHA256:d.DeclarationSHA256,
        BodySHA256:d.BodySHA256,GoSignature:d.GoSignature,Line:d.Line,Column:d.Column,SourceStart:span.Start,SourceEnd:span.End}
}

func typedIRInitializedLibraryDiagnosticSelectedOwner(p *IRProgram)*Package{
    if p==nil{return nil}
    var owner *Package
    for _,row:=range p.Packages[1:]{
        pkg:=row.Source
        if pkg==nil||pkg.Type==nil||pkg.Info==nil||p.packageIDs[pkg.Type]!=row.ID{return nil}
        if pkg.DepOnly{continue}
        if owner!=nil||pkg.Name=="main"{return nil}
        owner=pkg
    }
    return owner
}

// Only exact direct receiverless source calls are recorded here. This
// is source relation evidence, not a complete lowered dependency graph.
// The origin index belongs only to this freshly loaded checked probe;
// go/types object identity is not reusable across independent loads.
func typedIRInitializedLibraryDiagnosticCallTargets(rows []typedIRDiagnosticDeclaration)map[*types.Func]string{
    targets:=map[*types.Func]string{}
    for _,row:=range rows{
        if row.origin!=nil&&row.ReceiverType==""&&row.ID!=""{targets[row.origin]=row.ID}
    }
    return targets
}

func typedIRInitializedLibraryDiagnosticCalls(owner *Package,d *typedIRDiagnosticDeclaration,rows []typedIRDiagnosticDeclaration)[]string{
    return typedIRInitializedLibraryDiagnosticCallsIndexed(owner,d,typedIRInitializedLibraryDiagnosticCallTargets(rows))
}

func typedIRInitializedLibraryDiagnosticCallsIndexed(owner *Package,d *typedIRDiagnosticDeclaration,targets map[*types.Func]string)[]string{
    if owner==nil||d==nil||d.decl==nil||d.decl.Body==nil{return nil}
    seen:=map[string]bool{}
    ast.Inspect(d.decl.Body,func(node ast.Node)bool{
        if _,nested:=node.(*ast.FuncLit);nested{return false}
        call,ok:=node.(*ast.CallExpr)
        if !ok{return true}
        fun:=ast.Unparen(call.Fun)
        base:=fun
        explicit:=false
        switch x:=fun.(type){
        case *ast.IndexExpr:base=ast.Unparen(x.X);explicit=true
        case *ast.IndexListExpr:base=ast.Unparen(x.X);explicit=true
        }
        var ident *ast.Ident
        switch x:=base.(type){
        case *ast.Ident:ident=x
        case *ast.SelectorExpr:
            if owner.Info.Selections[x]==nil{ident=x.Sel}
        }
        if ident==nil{return true}
        fn,ok:=owner.Info.Uses[ident].(*types.Func)
        if !ok||fn==nil{return true}
        origin:=fn.Origin()
        sig,ok:=origin.Type().(*types.Signature)
        if !ok||sig.Recv()!=nil{return true}
        if explicit{
            instance,ok:=owner.Info.Instances[ident]
            if !ok||instance.TypeArgs==nil||instance.TypeArgs.Len()==0||sig.TypeParams()==nil||
                instance.TypeArgs.Len()!=sig.TypeParams().Len()||!types.Identical(owner.Info.TypeOf(fun),instance.Type){
                return true
            }
            if actual,ok:=instance.Type.(*types.Signature);!ok||actual.Recv()!=nil{return true}
        }else if fn!=origin{return true}
        if id:=targets[origin];id!=""{seen[id]=true}
        return true
    })
    out:=make([]string,0,len(seen))
    for id:=range seen{out=append(out,id)}
    sort.Strings(out)
    return out
}

// One deterministic shortest checked-source witness, not a lowered
// dependency or causal/reachability proof. Rejoin every visited original
// declaration to its actual checked package and object, and traverse
// only the same exact direct receiverless source relations used above.
func typedIRInitializedLibraryDiagnosticSourceCallPath(p *IRProgram,rows []typedIRDiagnosticDeclaration,start,target string)[]string{
    return typedIRInitializedLibraryDiagnosticSourceCallPathIndexed(p,rows,typedIRInitializedLibraryDiagnosticCallTargets(rows),start,target)
}

func typedIRInitializedLibraryDiagnosticSourceCallPathIndexed(p *IRProgram,rows []typedIRDiagnosticDeclaration,targets map[*types.Func]string,start,target string)[]string{
    if p==nil||start==""||target==""||start==target{return nil}
    declarations:=map[string]*typedIRDiagnosticDeclaration{}
    for j:=range rows{
        row:=&rows[j]
        if row.ID==""||declarations[row.ID]!=nil{return nil}
        declarations[row.ID]=row
    }
    actualOwner:=func(row *typedIRDiagnosticDeclaration)*Package{
        if row==nil||row.origin==nil||row.origin.Origin()!=row.origin||row.origin.Pkg()==nil||
            row.ReceiverType!=""||row.decl==nil||row.decl.Name==nil{return nil}
        id:=p.packageIDs[row.origin.Pkg()]
        if id==0{return nil}
        owner:=p.SourcePackage(id)
        if owner==nil||owner.Type!=row.origin.Pkg()||owner.Info==nil||row.Package!=owner.Type.Path()||
            owner.Info.Defs[row.decl.Name]!=row.origin{return nil}
        return owner
    }
    if actualOwner(declarations[start])==nil||actualOwner(declarations[target])==nil{return nil}
    queue:=[]string{start}
    visited:=map[string]bool{start:true}
    parent:=map[string]string{}
    for cursor:=0;cursor<len(queue);cursor++{
        current:=queue[cursor]
        row:=declarations[current]
        owner:=actualOwner(row)
        if owner==nil{return nil}
        // Existing checked direct source census returns sorted stable
        // declaration IDs, providing lexical tie-breaking at each depth.
        for _,next:=range typedIRInitializedLibraryDiagnosticCallsIndexed(owner,row,targets){
            if actualOwner(declarations[next])==nil{return nil}
            if visited[next]{continue}
            visited[next]=true
            parent[next]=current
            if next==target{
                path:=[]string{target}
                for id:=target;id!=start;{
                    id=parent[id]
                    if id==""||len(path)>=len(declarations){return nil}
                    path=append(path,id)
                }
                for i,j:=0,len(path)-1;i<j;i,j=i+1,j-1{path[i],path[j]=path[j],path[i]}
                return path
            }
            queue=append(queue,next)
        }
    }
    return nil
}

func typedIRInitializedLibraryDiagnosticReject(p *IRProgram,err error)(out Reject){
    defer func(){
        x:=recover()
        if x==nil{return}
        if r,ok:=x.(Reject);ok{out=r;return}
        panic(x)
    }()
    typedIRReport(p,err) // exactly the ordinary structured refusal
    return
}

func typedIRInitializedLibraryDiagnosticFailureOwner(p *IRProgram,rows []typedIRDiagnosticDeclaration,r Reject)*typedIRInitializedLibraryDiagnosticSource{
    if r.Path==""||r.Line<=0||r.Column<=0{return nil}
    path:=r.Path
    if filepath.IsAbs(path){
        if !in(p.Compiler.root,path){return nil}
        rel,err:=filepath.Rel(p.Compiler.root,path);if err!=nil{return nil}
        path=filepath.ToSlash(rel)
    }
    var found *typedIRInitializedLibraryDiagnosticSource
    for _,d:=range rows{
        if d.GoFile!=path||d.decl==nil{continue}
        start:=p.Compiler.fs.PositionFor(d.decl.Pos(),false)
        end:=p.Compiler.fs.PositionFor(d.decl.End(),false)
        if r.Line<start.Line||r.Line>end.Line||
            r.Line==start.Line&&r.Column<start.Column||r.Line==end.Line&&r.Column>=end.Column{continue}
        if found!=nil{return nil}
        found=typedIRInitializedLibraryDiagnosticSourceFor(p,d)
    }
    return found
}

func(t *typedIRInitializedLibraryDiagnosticTxn) sourceDigest(p *IRProgram)(string,error){
    if t.paths.moduleErr!=nil{return "",t.paths.moduleErr}
    if p==nil||p.Compiler==nil||p.Compiler.root!=t.paths.root{return "",fmt.Errorf("different actual checked initialized-library source root")}
    if err:=p.checkSourceSnapshot();err!=nil{return "",err}
    return typedIRMaintenanceSourceSHA(p,&t.paths.modules)
}

func(t *typedIRInitializedLibraryDiagnosticTxn) probe(name,digest,packagePath string)(typedIRInitializedLibraryDiagnosticRow,error){
    row:=typedIRInitializedLibraryDiagnosticRow{Name:name,Status:"selection_refused",Stage:"selection"}
    var observed typedIRInitializedLibraryDiagnosticProfile
    p,err:=loadTypedIRForLibraryDiagnostic(t.src,t.selector,&observed)
    if err!=nil{return row,fmt.Errorf("different fresh selected library source: %w",err)}
    if !t.profile.valid()||observed!=t.profile{return row,fmt.Errorf("changed independent selected library effective Go profile or source selection (stage %q)",observed.unavailableStage)}
    now,err:=t.sourceDigest(p);if err!=nil||now!=digest{return row,fmt.Errorf("changed independent selected library source identity")}
    declarations,err:=typedIRDiagnosticDeclarations(p);if err!=nil{return row,err}
    targets:=typedIRInitializedLibraryDiagnosticCallTargets(declarations)
    owner:=typedIRInitializedLibraryDiagnosticSelectedOwner(p)
    if owner==nil{
        if packagePath!=""{return row,fmt.Errorf("different actual selected library owner")}
    }else{
        if owner.Type.Path()!=packagePath{return row,fmt.Errorf("different actual selected library package")}
        obj:=owner.Type.Scope().Lookup(name)
        for _,d:=range declarations{
            if obj==nil||d.origin!=obj||d.Package!=packagePath||d.ReceiverType!=""{continue}
            row.Source=typedIRInitializedLibraryDiagnosticSourceFor(p,d)
            row.DirectSourceCalls=typedIRInitializedLibraryDiagnosticCallsIndexed(owner,&d,targets)
        }
    }
    _,_,err=typedIRInitializedLibraryNames(p,[]string{name})
    if err==nil{
        row.Status,row.Stage="selected_graph_refused","prepare"
        var plan *typedIRInitializedLibraryPlan
        plan,err=prepareTypedIRInitializedLibrary(p,[]string{name})
        if err==nil{
            row.Status,row.Stage="selected_emit_refused","emit"
            err=emitTypedIRInitializedLibrary(p,plan.planner,plan)
            if err==nil{row.Status="selected_emission_checked"}
        }
    }
    if err!=nil{
        failure:=typedIRInitializedLibraryDiagnosticReject(p,err)
        row.Failure=&failure
        row.FailureOwner=typedIRInitializedLibraryDiagnosticFailureOwner(p,declarations,failure)
        if row.Source!=nil&&row.FailureOwner!=nil{
            if row.Source.ID==row.FailureOwner.ID{row.ObservedRelation="same_selected_declaration"}else{
                row.ObservedRelation="different_checked_declaration"
                for _,id:=range row.DirectSourceCalls{
                    if id==row.FailureOwner.ID{row.ObservedRelation="failure_in_checked_direct_source_callee";break}
                }
                if row.ObservedRelation=="different_checked_declaration"{
                    if path:=typedIRInitializedLibraryDiagnosticSourceCallPathIndexed(p,declarations,targets,row.Source.ID,row.FailureOwner.ID);len(path)>2{
                        row.ObservedRelation="failure_owner_on_checked_source_call_chain"
                        row.ObservedSourceCallPath=path
                    }
                }
            }
        }
    }
    final,e:=t.sourceDigest(p)
    if e!=nil||final!=digest{return row,fmt.Errorf("changed independent selected library source after probe")}
    return row,nil
}

func(t *typedIRInitializedLibraryDiagnosticTxn) collect(original Reject)error{
    if t==nil||t.paths==nil{return fmt.Errorf("missing actual initialized library diagnostic path")}
    report:=typedIRInitializedLibraryFailureReport{Schema:"go2rust-initialized-library-diagnostics/v1",
        Scope:"selected_receiverless_scalar_exports",CombinedStage:t.stage,OriginalFailure:original,RequestedExports:append([]string(nil),t.names...),
        Exports:[]typedIRInitializedLibraryDiagnosticRow{},Limits:[]string{
            "Independent selected graph emission checks are not Cargo, native execution, or combined selection support.",
            "Direct source calls and exact located refusal owners are evidence, not a complete dependency graph.",
            "Unlocated graph refusals do not establish a particular failing body or manual override eligibility.",
            "No Rust crate, manual adapter, or other provider authority is published by this failure report.",
            "Effective Go profile comparison retains all values except the authenticated generated decimal builder-workdir suffix when present in Go 1.26.3's nonconfigurable GOGCCFLAGS.",
        }}
    if t.program==nil{
        if t.stage!="source"{return fmt.Errorf("missing actual initialized library source for non-source failure")}
    }else{
        if t.stage!="prepare"&&t.stage!="emit"{return fmt.Errorf("normal initialized-library failure is outside independent selected prepare/emission scope")}
        if !t.profile.valid(){return fmt.Errorf("could not certify original selected library effective Go profile and source selection (stage %q)",t.profile.unavailableStage)}
        digest,err:=t.sourceDigest(t.program);if err!=nil{return err}
        report.SourceSHA256=digest
        report.EffectiveGoProfileSHA256=t.profile.environmentSHA256
        report.GoExecutableSHA256=t.profile.executableSHA256
        report.GoSelectionSHA256=t.profile.selectionSHA256
        if owner:=typedIRInitializedLibraryDiagnosticSelectedOwner(t.program);owner!=nil{report.Package=owner.Type.Path()}
        for _,name:=range t.names{
            row,err:=t.probe(name,digest,report.Package);if err!=nil{return err}
            report.Exports=append(report.Exports,row)
        }
        for _,row:=range report.Exports{
            if len(row.ObservedSourceCallPath)>0{
                report.Limits=append(report.Limits,"A checked source call-chain path is one shortest lexical direct-source witness to a located failure owner, not lowered causality, execution, specialization or complete dependency proof.")
                break
            }
        }
        final,err:=t.sourceDigest(t.program);if err!=nil||final!=digest{return fmt.Errorf("changed original selected library source during diagnostic probes")}
    }
    if err:=t.write(report);err!=nil{return err}
    fmt.Printf("typed-ir initialized library diagnostics: %d requested exports; original combined %s refusal\n",len(report.Exports),report.CombinedStage)
    return nil
}

// Fresh exclusive report publication using the existing ordinary
// diagnostic source/output/path preflight. No successful crate or
// maintained generation is ever touched by a failure probe.
func(t *typedIRInitializedLibraryDiagnosticTxn) write(report typedIRInitializedLibraryFailureReport)error{
    d:=t.paths
    if err:=d.ensureOutput();err!=nil{return err}
    current,err:=typedIRDiagnosticSourceProjection(d.sourceArg)
    if err!=nil||current!=d.root{return fmt.Errorf("diagnostic source path changed during initialized library translation")}
    parent:=filepath.Dir(d.opts.Path)
    raw,err:=json.MarshalIndent(report,"","  ");if err!=nil{return err};raw=append(raw,'\n')
    return typedIRInitializedLibraryDiagnosticWriteReport(parent,filepath.Base(d.opts.Path),raw)
}

