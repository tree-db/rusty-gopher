package compiler

// The archived owned-cut source profile retains every original initializer.
// This diagnostic projection groups exact checked source observations into
// candidate work, not a reached IR graph, purity proof or omission grant.
// Actual dynamic calls, callbacks, stock/foreign effects and aliases remain
// unresolved even when no direct syntactic boundary is observed.
import (
    "fmt"
    "sort"
    "strings"
)

type typedIRArchivedOwnedStartupProjection struct {
    Owners []string `json:"source_owners"`
    CutCalls []int `json:"proposed_cut_call_indices"`
    Bodyless []int `json:"bodyless_call_indices"`
    Opaque []int `json:"opaque_call_indices"`
    Unknown []int `json:"unresolved_call_indices"`
    Builtins []int `json:"builtin_call_indices"`
    GoDefer []int `json:"go_defer_call_indices"`
    References []int `json:"reference_indices"`
    CallableRefs []int `json:"unresolved_callable_reference_indices"`
    OpaqueGlobals []int `json:"opaque_global_reference_indices"`
    Writes []int `json:"syntactic_write_reference_indices"`
    Addresses []int `json:"syntactic_address_reference_indices"`
}
type typedIRArchivedOwnedStartupCandidate struct {
    Package string `json:"package"`
    PackageIndex int `json:"native_package_index"`
    Kind string `json:"kind"`
    Index int `json:"ordinal"`
    Owner string `json:"owner"`
    GoFile string `json:"go_file"`
    GoSHA256 string `json:"go_sha256"`
    Start int `json:"go_start"`
    End int `json:"go_end"`
    SHA256 string `json:"extent_sha256"`
    Globals []string `json:"lhs_global_ids"`
    CheckerConstant bool `json:"rhs_is_checker_constant"`
    CheckedTextError bool `json:"rhs_is_checked_text_error"`
    EntryObserved []string `json:"proposed_entry_syntactic_global_references"`
    StartupObserved []string `json:"startup_syntactic_global_references"`
    GlobalReferenceCount int `json:"all_selected_source_global_reference_count"`
    GlobalAddressCount int `json:"all_selected_source_address_reference_count"`
    All typedIRArchivedOwnedStartupProjection `json:"all_syntactic"`
    DepthZero typedIRArchivedOwnedStartupProjection `json:"lexical_depth_zero"`
    Category string `json:"candidate_category"`
    Disposition string `json:"disposition"`
}
type typedIRArchivedOwnedStartupCandidateReport struct {
    Schema string `json:"schema"`
    Status string `json:"status"`
    Entry string `json:"entry"`
    ProposedCut []string `json:"proposed_cut_source_ids"`
    EntryAll typedIRArchivedOwnedStartupProjection `json:"proposed_entry_all_syntactic"`
    EntryDepthZero typedIRArchivedOwnedStartupProjection `json:"proposed_entry_lexical_depth_zero"`
    Roots []typedIRArchivedOwnedStartupCandidate `json:"original_startup_roots"`
    Categories map[string]int `json:"candidate_category_counts"`
    OpaqueStartupPackages []string `json:"opaque_startup_packages_unprobed"`
    Limits []string `json:"limits"`
}
type typedIRArchivedOwnedStartupIndex struct{
    calls []typedIRArchiveDiagnosticSourceCall
    refs []typedIRArchiveDiagnosticSourceReference
    callOwners,refOwners map[string][]int
    decls map[string]typedIRArchiveDiagnosticSourceDeclaration
    globals map[string]typedIRArchiveDiagnosticGlobalDeclaration
}
type typedIRArchivedOwnedStartupExtent struct{
    owner,file,sha string
    lo,hi int
}

// Restrict a root's first owner to its actual checked RHS extent. Multiple
// independent RHS expressions in one ValueSpec share a source-region key,
// but do not silently inherit each other's effects.
func(a *typedIRArchivedOwnedStartupIndex) project(first typedIRArchivedOwnedStartupExtent,cut map[string]bool,depthZero bool)(typedIRArchivedOwnedStartupProjection,error){
    z:=typedIRArchivedOwnedStartupProjection{Owners:[]string{},CutCalls:[]int{},Bodyless:[]int{},Opaque:[]int{},Unknown:[]int{},
        Builtins:[]int{},GoDefer:[]int{},References:[]int{},CallableRefs:[]int{},OpaqueGlobals:[]int{},Writes:[]int{},Addresses:[]int{}}
    if first.owner==""||first.hi<=first.lo{return z,fmt.Errorf("different original startup projection extent")}
    seen:=map[string]bool{first.owner:true}
    queue:=[]typedIRArchivedOwnedStartupExtent{first}
    for offset:=0;offset<len(queue);offset++{
        current:=queue[offset];z.Owners=append(z.Owners,current.owner)
        for _,i:=range a.callOwners[current.owner]{
            call:=a.calls[i]
            if call.GoFile!=current.file||call.GoSHA256!=current.sha{return z,fmt.Errorf("different exact checked source call projection owner")}
            if call.Start<current.lo||call.End>current.hi{continue}
            if depthZero&&call.ClosureDepth!=0{continue}
            if call.Invocation=="go"||call.Invocation=="defer"{z.GoDefer=append(z.GoDefer,i)}
            switch call.Kind{
            case "direct_function","direct_method":
                target,ok:=a.decls[call.Target]
                if !ok{return z,fmt.Errorf("missing actual direct source declaration in startup projection")}
                if target.Role=="bodyless"{z.Bodyless=append(z.Bodyless,i);continue}
                if cut[call.Target]{z.CutCalls=append(z.CutCalls,i);continue}
                if !seen[call.Target]{
                    seen[call.Target]=true
                    queue=append(queue,typedIRArchivedOwnedStartupExtent{target.ID,target.GoFile,target.GoSHA256,target.Start,target.End})
                }
            case "opaque_callable":z.Opaque=append(z.Opaque,i)
            case "builtin":z.Builtins=append(z.Builtins,i)
            case "conversion":
            default:z.Unknown=append(z.Unknown,i)
            }
        }
        for _,i:=range a.refOwners[current.owner]{
            ref:=a.refs[i]
            if ref.GoFile!=current.file||ref.GoSHA256!=current.sha{return z,fmt.Errorf("different exact checked source reference projection owner")}
            if ref.Start<current.lo||ref.End>current.hi{continue}
            if depthZero&&ref.ClosureDepth!=0{continue}
            z.References=append(z.References,i)
            if ref.Kind=="opaque_global"{z.OpaqueGlobals=append(z.OpaqueGlobals,i)}else if ref.Kind!="global"{z.CallableRefs=append(z.CallableRefs,i)}
            if strings.HasPrefix(ref.Access,"write")||strings.HasPrefix(ref.Access,"read_write"){z.Writes=append(z.Writes,i)}
            if strings.HasPrefix(ref.Access,"address"){z.Addresses=append(z.Addresses,i)}
        }
    }
    sort.Strings(z.Owners)
    for _,v:=range [][]int{z.CutCalls,z.Bodyless,z.Opaque,z.Unknown,z.Builtins,z.GoDefer,z.References,z.CallableRefs,z.OpaqueGlobals,z.Writes,z.Addresses}{sort.Ints(v)}
    return z,nil
}

func typedIRArchivedOwnedStartupCandidateCensus(report *typedIRArchiveDiagnosticCheckedSource,proposed []string)(*typedIRArchivedOwnedStartupCandidateReport,error){
    if report==nil||!report.Complete||report.SourceCalls==nil||!report.SourceCalls.Complete||
        report.SourceReferences==nil||!report.SourceReferences.Complete||report.StartupRoots==nil||!report.StartupRoots.Complete{
        return nil,fmt.Errorf("missing complete actual checked archived startup evidence")
    }
    a:=&typedIRArchivedOwnedStartupIndex{calls:report.SourceCalls.Sites,refs:report.SourceReferences.Sites,
        callOwners:map[string][]int{},refOwners:map[string][]int{},decls:map[string]typedIRArchiveDiagnosticSourceDeclaration{},
        globals:map[string]typedIRArchiveDiagnosticGlobalDeclaration{}}
    regions:=map[string][]typedIRArchivedOwnedStartupExtent{}
    files:=map[string]typedIRArchiveDiagnosticSourceFile{}
    sourcePkgs:=map[string]bool{}
    for _,pkg:=range report.Packages{
        if pkg.Status!="source_typechecked"||pkg.Package==""||sourcePkgs[pkg.Package]{return nil,fmt.Errorf("different actual checked source startup package")}
        sourcePkgs[pkg.Package]=true
        for _,f:=range pkg.Sources{
            if f.GoFile==""||f.Bytes<=0||files[f.GoFile].GoFile!=""{return nil,fmt.Errorf("different actual checked source startup file")}
            files[f.GoFile]=f
        }
        for _,d:=range pkg.Declarations{
            f:=files[d.GoFile]
            if d.ID==""||a.decls[d.ID].ID!=""||f.GoFile==""||f.SHA256!=d.GoSHA256||d.Start<0||d.End>f.Bytes||d.End<=d.Start{
                return nil,fmt.Errorf("different actual checked source startup declaration")
            }
            a.decls[d.ID]=d
        }
    }
    for _,g:=range report.SourceReferences.Globals{
        f:=files[g.GoFile]
        if g.ID!="go.global/v1:"+g.Package+"#"+g.Name||g.Name=="_"||!sourcePkgs[g.Package]||a.globals[g.ID].ID!=""||
            f.GoFile==""||f.SHA256!=g.GoSHA256||g.Start<0||g.End<=g.Start||g.End>f.Bytes{return nil,fmt.Errorf("different exact startup global source declaration")}
        a.globals[g.ID]=g
    }
    out:=&typedIRArchivedOwnedStartupCandidateReport{Schema:"go2rust-archived-owned-startup-candidates/v1",
        Status:"source_observations_only_no_execution_or_omission_authority",Entry:report.StartupRoots.Entry,
        ProposedCut:[]string{},Roots:[]typedIRArchivedOwnedStartupCandidate{},Categories:map[string]int{},OpaqueStartupPackages:[]string{},
        Limits:[]string{"Actual original startup roots retained. Proposed entry cut is not executable authority.",
        "Direct source projection excludes unresolved dispatch and does not prove actual execution or absence of observers/effects.",
        "Lexical-depth-zero excludes nested function literal calls only; invoked closures may execute.",
        "Opaque and foreign bodies remain unprobed; no provider, no native linkage, no purity or omission grant."}}
    cut:=map[string]bool{}
    for _,id:=range proposed{
        d,ok:=a.decls[id]
        if !ok||cut[id]||d.Role=="entry"||d.Role=="init"||d.Role=="bodyless"||d.Role=="blank"{
            return nil,fmt.Errorf("different proposed exact owned source cut declaration: %s",id)
        }
        cut[id]=true;out.ProposedCut=append(out.ProposedCut,id)
    }
    sort.Strings(out.ProposedCut)
    // Original native startup ordering and ordinal source identities are
    // retained; no startup walk uses the proposed entry cut.
    seenPkg:=map[string]bool{}
    var nvar,ninit int
    for i,pkg:=range report.StartupRoots.Packages{
        if pkg.Index!=i||pkg.Package==""||seenPkg[pkg.Package]{return nil,fmt.Errorf("different actual native startup package order")}
        seenPkg[pkg.Package]=true
        if !sourcePkgs[pkg.Package]{
            if len(pkg.Initializers)+len(pkg.InitFunctions)!=0{return nil,fmt.Errorf("opaque startup owner has invented source roots")}
            out.OpaqueStartupPackages=append(out.OpaqueStartupPackages,pkg.Package);continue
        }
        for j,r:=range pkg.Initializers{
            f:=files[r.GoFile]
            if r.Index!=j||r.Owner==""||f.GoFile==""||f.SHA256!=r.GoSHA256||r.Start<0||r.End<=r.Start||r.End>f.Bytes||
                !strings.HasPrefix(r.Owner,"go.source-region/v1:"+pkg.Package+"#"+r.GoFile+":"){
                return nil,fmt.Errorf("different actual original checker startup root")
            }
            regions[r.Owner]=append(regions[r.Owner],typedIRArchivedOwnedStartupExtent{r.Owner,r.GoFile,r.GoSHA256,r.Start,r.End})
            c:=typedIRArchivedOwnedStartupCandidate{Package:pkg.Package,PackageIndex:i,Kind:"variable_initializer",Index:j,Owner:r.Owner,
                GoFile:r.GoFile,GoSHA256:r.GoSHA256,Start:r.Start,End:r.End,SHA256:r.SHA256,Globals:[]string{},
                CheckerConstant:r.RHSIsCheckerConstant,CheckedTextError:r.RHSIsCheckedTextErrorConstructor,
                EntryObserved:[]string{},StartupObserved:[]string{},Disposition:"retained_original_root_effect_ownership_unproved"}
            for _,v:=range r.LHS{
                if v.Name=="_"{continue}
                id:="go.global/v1:"+pkg.Package+"#"+v.Name;g,ok:=a.globals[id]
                if !ok||g.GoFile!=r.GoFile||g.GoSHA256!=r.GoSHA256||v.GoStart<g.Start||v.GoEnd>g.End||v.GoEnd<=v.GoStart||g.Type!=v.Type{
                    return nil,fmt.Errorf("different actual original startup LHS global source identity")
                }
                c.Globals=append(c.Globals,id)
            }
            out.Roots=append(out.Roots,c);nvar++
        }
        for j,id:=range pkg.InitFunctions{
            d,ok:=a.decls[id]
            if !ok||d.Role!="init"{return nil,fmt.Errorf("different actual explicit original startup declaration")}
            out.Roots=append(out.Roots,typedIRArchivedOwnedStartupCandidate{Package:pkg.Package,PackageIndex:i,Kind:"explicit_init_function",
                Index:j,Owner:id,GoFile:d.GoFile,GoSHA256:d.GoSHA256,Start:d.Start,End:d.End,SHA256:d.DeclarationSHA256,
                Globals:[]string{},EntryObserved:[]string{},StartupObserved:[]string{},Disposition:"retained_original_root_effect_ownership_unproved"});ninit++
        }
    }
    if nvar!=report.StartupRoots.VariableInitializers||ninit!=report.StartupRoots.ExplicitInitFunctions{return nil,fmt.Errorf("different actual startup root census count")}
    for pkg:=range sourcePkgs{if !seenPkg[pkg]{return nil,fmt.Errorf("missing actual checked source startup owner")}}
    // Validate exact selected source file identities and logical owner
    // keys from the checker inventory. Unbound callable identities stay
    // unresolved rather than inventing direct target edges.
    validExtent:=func(owner,file,sha string,lo,hi int)bool{
        f,ok:=files[file]
        if !ok||f.SHA256!=sha||lo<0||hi<=lo||hi>f.Bytes{return false}
        if d,ok:=a.decls[owner];ok{return d.GoFile==file&&d.GoSHA256==sha&&lo>=d.Start&&hi<=d.End}
        for _,region:=range regions[owner]{if region.file==file&&region.sha==sha&&lo>=region.lo&&hi<=region.hi{return true}}
        return false
    }
    for i,call:=range a.calls{
        if !validExtent(call.Owner,call.GoFile,call.GoSHA256,call.Start,call.End){return nil,fmt.Errorf("different actual source startup call extent")}
        a.callOwners[call.Owner]=append(a.callOwners[call.Owner],i)
    }
    allGlobal:=map[string]int{};addresses:=map[string]int{}
    for i,ref:=range a.refs{
        if !validExtent(ref.Owner,ref.GoFile,ref.GoSHA256,ref.Start,ref.End){return nil,fmt.Errorf("different actual source startup reference extent")}
        if ref.Kind=="global"{
            if a.globals[ref.Target].ID==""{return nil,fmt.Errorf("different actual startup referenced source global")}
            allGlobal[ref.Target]++
            if strings.HasPrefix(ref.Access,"address"){addresses[ref.Target]++}
        }
        a.refOwners[ref.Owner]=append(a.refOwners[ref.Owner],i)
    }
    entry,ok:=a.decls[out.Entry];if !ok||entry.Role!="entry"{return nil,fmt.Errorf("missing actual original checked command entry")}
    extent:=typedIRArchivedOwnedStartupExtent{entry.ID,entry.GoFile,entry.GoSHA256,entry.Start,entry.End}
    var err error
    out.EntryAll,err=a.project(extent,cut,false);if err!=nil{return nil,err}
    out.EntryDepthZero,err=a.project(extent,cut,true);if err!=nil{return nil,err}
    observed:=func(refs []int)map[string]bool{
        m:=map[string]bool{}
        for _,i:=range refs{r:=a.refs[i];if r.Kind=="global"{m[r.Target]=true}}
        return m
    }
    entryGlobal:=observed(out.EntryAll.References);startupGlobal:=map[string]bool{}
    for i:=range out.Roots{
        r:=&out.Roots[i];extent:=typedIRArchivedOwnedStartupExtent{r.Owner,r.GoFile,r.GoSHA256,r.Start,r.End}
        r.All,err=a.project(extent,nil,false);if err!=nil{return nil,err}
        r.DepthZero,err=a.project(extent,nil,true);if err!=nil{return nil,err}
        for g:=range observed(r.All.References){startupGlobal[g]=true}
    }
    hasBoundary:=func(v typedIRArchivedOwnedStartupProjection)bool{
        return len(v.Bodyless)+len(v.Opaque)+len(v.Unknown)+len(v.CallableRefs)+len(v.GoDefer)+len(v.OpaqueGlobals)+len(v.Writes)+len(v.Addresses)+len(v.Builtins)!=0
    }
    for i:=range out.Roots{
        r:=&out.Roots[i]
        for _,id:=range r.Globals{
            if entryGlobal[id]{r.EntryObserved=append(r.EntryObserved,id)}
            if startupGlobal[id]{r.StartupObserved=append(r.StartupObserved,id)}
            r.GlobalReferenceCount+=allGlobal[id];r.GlobalAddressCount+=addresses[id]
        }
        switch{
        case len(r.EntryObserved)!=0:r.Category="entry_syntactic_source_global_observer"
        case r.CheckerConstant:r.Category="checked_constant_candidate_retained"
        case r.CheckedTextError:r.Category="checked_text_error_candidate_retained"
        case len(r.DepthZero.Bodyless)!=0:r.Category="lexical_zero_bodyless_source_boundary"
        case len(r.DepthZero.Unknown)+len(r.DepthZero.CallableRefs)+len(r.DepthZero.GoDefer)!=0:r.Category="lexical_zero_unresolved_callable_or_concurrency"
        case len(r.DepthZero.Opaque)!=0:r.Category="lexical_zero_opaque_call"
        case len(r.DepthZero.OpaqueGlobals)!=0:r.Category="lexical_zero_opaque_global_reference"
        case len(r.DepthZero.Writes)+len(r.DepthZero.Addresses)!=0:r.Category="lexical_zero_source_write_or_address_syntax"
        case len(r.DepthZero.Builtins)!=0:r.Category="lexical_zero_builtin_operation_observed"
        case hasBoundary(r.All):r.Category="nested_syntax_boundary_observed"
        default:r.Category="no_syntactic_boundary_observed_not_effect_proof"
        }
        out.Categories[r.Category]++
    }
    return out,nil
}

// Production diagnostic entry consumes the exact current owned archive
// checker transaction. The source census remains observational; no
// emit/source-policy/runtime-provider state is changed.
func typedIRArchivedOwnedStartupCandidates(p *IRProgram,proposedCut []string)(*typedIRArchivedOwnedStartupCandidateReport,error){
    if p==nil||p.Compiler==nil||p.archiveSource==nil||p.archiveSource.graph==nil||
        p.archiveSource.graph.ownedSource==nil||p.archiveSource.graph.ownedSource.compiler!=p.Compiler{
        return nil,fmt.Errorf("missing exact archived owned startup candidate source registry")
    }
    source:=p.archiveSource.graph.ownedSource
    return typedIRArchivedOwnedStartupCandidateCensus(source.report,proposedCut)
}

// The proposed cut census is derived only from the same actual V11 source
// ABI observations and their exact submitted source pins. Generated
// delegates/copies remain original source; refused/unbound source rows
// do not become hypothetical stop edges. This is still a diagnostic cut.
func typedIRArchivedOwnedStartupProposedCut(m *typedIROwnedV11Manifest,report *typedIROwnedV11AuthorReport)([]string,error){
    if m==nil||m.Schema!=typedIROwnedV11Schema||m.SourcePolicy!=typedIROwnedV11SourcePolicy||
        report==nil||len(report.Operations)!=len(m.Adapters){return nil,fmt.Errorf("missing exact archived owned source operation roster")}
    out:=[]string{}
    for i,op:=range m.Adapters{
        row:=report.Operations[i]
        if row.Owner!=op.Owner||row.Function!=op.Function{return nil,fmt.Errorf("different actual archived owned source operation observation")}
        if row.Status=="refused"||op.Mode=="generated_method"{continue}
        if row.Status!="checked_source_abi_shape_only"||row.Source==nil||row.ID!=op.ID||row.Source.ID!=op.ID||
            row.Source.GoFile!=op.GoFile||row.Source.GoSHA256!=op.GoSHA256||row.Source.DeclarationSHA256!=op.DeclarationSHA256||
            row.Source.BodySHA256!=op.BodySHA256||row.ABISHA256!=op.ABISHA256{
            return nil,fmt.Errorf("different actual checked archived owned source operation pin: %s",op.ID)
        }
        out=append(out,op.ID)
    }
    return out,nil
}
