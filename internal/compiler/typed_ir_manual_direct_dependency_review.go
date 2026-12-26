package compiler

// Optional source-only review evidence for ordinary active v1 manual
// function bodies. Never used to admit a hand adapter, infer behavior,
// authorize another provider, or change candidate/promotion decisions.
import (
    "bytes"
    "encoding/json"
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
    "go/version"
    "io"
    "sort"
    "strings"
)

const typedIRManualDirectDependencyReviewPath="go2rust-manual-direct-dependencies.json"
const typedIRManualDirectDependencyReviewSchema="go2rust-manual-direct-dependencies/v3"

type typedIRManualDependencySource struct{
    ID string `json:"id"`
    Package string `json:"package"`
    Function string `json:"function"`
    GoFile string `json:"go_file"`
    GoSHA256 string `json:"go_sha256"`
    GoFileVersion string `json:"go_file_version"`
    DeclarationSHA256 string `json:"declaration_sha256"`
    BodySHA256 string `json:"body_sha256"`
    GoSignature string `json:"go_signature"`
    ResolvedSignatureState string `json:"resolved_signature_state"`
    ResolvedSignatureSHA256 string `json:"resolved_signature_sha256"`
}
type typedIRManualDependencySite struct{
    Start int `json:"start"`
    End int `json:"end"`
    Line int `json:"line"`
    Column int `json:"column"`
}
type typedIRManualDirectDependency struct{
    Source typedIRManualDependencySource `json:"source"`
    Sites []typedIRManualDependencySite `json:"sites"`
}
type typedIRManualUnknownDependency struct{
    Kind string `json:"kind"`
    Site typedIRManualDependencySite `json:"site"`
}
type typedIRManualDependencyChange struct{
    ID string `json:"id"`
    Status string `json:"status"`
    ChangedFields []string `json:"changed_fields,omitempty"`
}
type typedIRManualDependencyOwnerReview struct{
    OwnerID string `json:"owner_id"`
    OwnerBodySHA256 string `json:"owner_body_sha256"`
    Direct []typedIRManualDirectDependency `json:"direct"`
    UnknownSites []typedIRManualUnknownDependency `json:"unknown_sites"`
    BuiltinCalls int `json:"builtin_calls"`
    TypeConversions int `json:"type_conversions"`
    Comparison string `json:"comparison"`
    Changes []typedIRManualDependencyChange `json:"changes"`
}
type typedIRManualDirectDependencyReport struct{
    Schema string `json:"schema"`
    EntryPackage string `json:"entry_package"`
    SourceSHA256 string `json:"source_sha256"`
    ManualManifestSHA256 string `json:"manual_manifest_sha256"`
    PreviousObservation string `json:"previous_observation"`
    Scope string `json:"scope"`
    TransitiveDependenciesAnalyzed bool `json:"transitive_dependencies_analyzed"`
    BehavioralQualification bool `json:"behavioral_qualification"`
    ManualAuthorityGranted bool `json:"manual_authority_granted"`
    Owners []typedIRManualDependencyOwnerReview `json:"owners"`
    Limits []string `json:"limits"`
}

func typedIRManualDependencySourceFor(row typedIRDiagnosticDeclaration,resolved string)typedIRManualDependencySource{
    state:="available"
    if resolved==""{state="unavailable"}
    return typedIRManualDependencySource{ID:row.ID,Package:row.Package,Function:row.Function,GoFile:row.GoFile,
        GoSHA256:row.GoSHA256,GoFileVersion:row.GoFileVersion,DeclarationSHA256:row.DeclarationSHA256,
        BodySHA256:row.BodySHA256,GoSignature:row.GoSignature,ResolvedSignatureState:state,ResolvedSignatureSHA256:resolved}
}

func typedIRManualDependencySiteFor(p *IRProgram,file IRFileID,node ast.Node)(typedIRManualDependencySite,error){
    if p==nil||node==nil||file==0||int(file)>=len(p.Files){return typedIRManualDependencySite{},fmt.Errorf("different actual manual dependency source site")}
    span:=p.Span(file,node)
    pos:=p.Compiler.fs.PositionFor(node.Pos(),false)
    if span.File!=file||span.Start<0||span.End<=span.Start||pos.Line<=0||pos.Column<=0||span.End>len(p.Files[file].Source){
        return typedIRManualDependencySite{},fmt.Errorf("different actual manual dependency source span")
    }
    return typedIRManualDependencySite{Start:span.Start,End:span.End,Line:pos.Line,Column:pos.Column},nil
}

// Exact checked local receiverless nongeneric original source relation.
// A manually replaced body need not have lowered IR; this observation is
// made only from the actual checked source declaration and checked calls.
func typedIRManualObserveDirectDependencies(p *IRProgram,d *typedIRManualDecl,inventory map[*types.Func]typedIRDiagnosticDeclaration,resolvedSignatures map[*types.Func]string)(typedIRManualDependencyOwnerReview,error){
    if d==nil{return typedIRManualDependencyOwnerReview{},fmt.Errorf("missing actual manual dependency owner")}
    own,ok:=inventory[d.origin]
    if d.program!=p||d.pkg==nil||d.pkg.Info==nil||d.decl==nil||d.decl.Body==nil||!ok||
        own.origin!=d.origin||own.decl!=d.decl||own.ReceiverType!=""||own.Generic||own.BodySHA256==""{
        return typedIRManualDependencyOwnerReview{},fmt.Errorf("unproved actual manual dependency owner source")
    }
    review:=typedIRManualDependencyOwnerReview{OwnerID:own.ID,OwnerBodySHA256:own.BodySHA256,
        Direct:[]typedIRManualDirectDependency{},UnknownSites:[]typedIRManualUnknownDependency{},Changes:[]typedIRManualDependencyChange{}}
    deps:=map[string]*typedIRManualDirectDependency{}
    info:=d.pkg.Info
    var problem error
    unknown:=func(kind string,node ast.Node){
        site,err:=typedIRManualDependencySiteFor(p,d.file,node)
        if err!=nil{problem=err;return}
        review.UnknownSites=append(review.UnknownSites,typedIRManualUnknownDependency{Kind:kind,Site:site})
    }
    ast.Inspect(d.decl.Body,func(node ast.Node)bool{
        if problem!=nil{return false}
        if literal,ok:=node.(*ast.FuncLit);ok{
            unknown("nested_function_literal_not_traversed",literal)
            return false
        }
        call,ok:=node.(*ast.CallExpr)
        if !ok{return true}
        fun:=ast.Unparen(call.Fun)
        if tv,ok:=info.Types[fun];ok&&tv.IsType(){review.TypeConversions++;return true}
        var obj types.Object
        switch x:=fun.(type){
        case *ast.Ident:obj=info.Uses[x]
        case *ast.SelectorExpr:
            if info.Selections[x]!=nil{unknown("method_or_interface_call",call);return true}
            obj=info.Uses[x.Sel]
        case *ast.IndexExpr,*ast.IndexListExpr:
            unknown("indexed_or_explicit_generic_call",call);return true
        default:unknown("indirect_or_unproved_call",call);return true
        }
        if _,ok:=obj.(*types.Builtin);ok{review.BuiltinCalls++;return true}
        fn,ok:=obj.(*types.Func)
        if !ok||fn==nil{unknown("indirect_or_unproved_call",call);return true}
        origin:=fn.Origin()
        sig,ok:=origin.Type().(*types.Signature)
        if !ok||sig.Recv()!=nil{unknown("method_or_interface_call",call);return true}
        if fn!=origin||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0{
            unknown("generic_call_not_observed",call);return true
        }
        target,ok:=inventory[origin]
        if !ok{unknown("stock_or_nonlocal_call",call);return true}
        if target.origin!=origin||target.ReceiverType!=""||target.Generic||target.decl==nil||target.decl.Body==nil||target.BodySHA256==""{
            unknown("direct_body_not_observed",call);return true
        }
        site,err:=typedIRManualDependencySiteFor(p,d.file,call)
        if err!=nil{problem=err;return false}
        dependency:=deps[target.ID]
        if dependency==nil{
            resolved,seen:=resolvedSignatures[origin]
            if !seen{
                fingerprint,e:=typedIRManualDependencyResolvedSignatureSHA(sig)
                if e==nil{resolved=fingerprint}
                resolvedSignatures[origin]=resolved
            }
            // Source identity/body/sites are checked independently of
            // whether the resolved signature shape can be fingerprinted.
            dependency=&typedIRManualDirectDependency{Source:typedIRManualDependencySourceFor(target,resolved),Sites:[]typedIRManualDependencySite{}}
            deps[target.ID]=dependency
        }
        dependency.Sites=append(dependency.Sites,site)
        return true
    })
    if problem!=nil{return review,problem}
    for _,d:=range deps{review.Direct=append(review.Direct,*d)}
    sort.Slice(review.Direct,func(i,j int)bool{return review.Direct[i].Source.ID<review.Direct[j].Source.ID})
    return review,nil
}

func typedIRManualDependencyValidSite(site typedIRManualDependencySite)bool{
    return site.Start>=0&&site.End>site.Start&&site.Line>0&&site.Column>0
}
func typedIRManualDependencyValidSource(s typedIRManualDependencySource)bool{
    return s.Package!=""&&!strings.Contains(s.Package,"#")&&token.IsIdentifier(s.Function)&&s.Function!="_"&&s.ID=="go.func/v1:"+s.Package+"#"+s.Function&&
        typedIRManualRelative(s.GoFile,".go")&&typedIRManualCanonicalDigest(s.GoSHA256)&&version.IsValid(s.GoFileVersion)&&
        typedIRManualCanonicalDigest(s.DeclarationSHA256)&&typedIRManualCanonicalDigest(s.BodySHA256)&&s.GoSignature!=""&&
        (s.ResolvedSignatureState=="available"&&typedIRManualCanonicalDigest(s.ResolvedSignatureSHA256)||
            s.ResolvedSignatureState=="unavailable"&&s.ResolvedSignatureSHA256=="")
}
func typedIRManualDependencyUnknownKind(kind string)bool{
    switch kind{
    case "nested_function_literal_not_traversed","method_or_interface_call","indexed_or_explicit_generic_call",
        "indirect_or_unproved_call","generic_call_not_observed","stock_or_nonlocal_call","direct_body_not_observed":
        return true
    }
    return false
}

func typedIRManualDependencyPreviousState(state string)bool{
    switch state{
    case "no_previous_generation","previous_observations_missing","previous_observations_unavailable","verified_previous_observations":return true
    }
    return false
}
func typedIRManualDependencyValidID(id string)bool{
    const prefix="go.func/v1:"
    if !strings.HasPrefix(id,prefix){return false}
    pkg,name,ok:=strings.Cut(strings.TrimPrefix(id,prefix),"#")
    return ok&&pkg!=""&&token.IsIdentifier(name)&&name!="_"
}
func typedIRManualDependencyValidPreviousChanges(row typedIRManualDependencyOwnerReview,previousState string)bool{
    if previousState=="verified_previous_observations"{
        if row.Comparison!="compared_direct_observations"&&row.Comparison!="previous_owner_not_observed"{return false}
    }else if row.Comparison!=previousState{return false}
    if row.Comparison!="compared_direct_observations"&&len(row.Changes)!=0{return false}
    direct:=map[string]bool{}
    available:=map[string]bool{}
    for _,d:=range row.Direct{direct[d.Source.ID]=true;available[d.Source.ID]=d.Source.ResolvedSignatureState=="available"}
    fieldOrder:=map[string]int{"go_file":1,"go_file_version":2,"declaration_sha256":3,"body_sha256":4,"go_signature":5,"resolved_signature_state":6,"resolved_signature_sha256":7}
    for i,change:=range row.Changes{
        if !typedIRManualDependencyValidID(change.ID)||i>0&&row.Changes[i-1].ID>=change.ID{return false}
        switch change.Status{
        case "added_direct_observation":
            if !direct[change.ID]||len(change.ChangedFields)!=0{return false}
        case "removed_direct_observation":
            if direct[change.ID]||len(change.ChangedFields)!=0{return false}
        case "changed_direct_declaration":
            if !direct[change.ID]||len(change.ChangedFields)==0{return false}
            last:=0
            stateChanged:=false
            for _,field:=range change.ChangedFields{
                index:=fieldOrder[field];if index<=last{return false};last=index
                if field=="resolved_signature_state"{stateChanged=true}
                if field=="resolved_signature_sha256"&&(stateChanged||!available[change.ID]){return false}
            }
        default:return false
        }
    }
    return true
}

// Required nested numeric observations must be explicit numbers. A
// missing/null integer must not decode as a valid zero before the
// existing typed and semantic shape checks.
type typedIRManualDependencyPhysicalSite struct{
    Start json.RawMessage `json:"start"`
    End json.RawMessage `json:"end"`
    Line json.RawMessage `json:"line"`
    Column json.RawMessage `json:"column"`
}
type typedIRManualDependencyPhysicalOwner struct{
    BuiltinCalls json.RawMessage `json:"builtin_calls"`
    TypeConversions json.RawMessage `json:"type_conversions"`
    Direct []struct{
        Source struct{
            ResolvedSignatureState json.RawMessage `json:"resolved_signature_state"`
            ResolvedSignatureSHA256 json.RawMessage `json:"resolved_signature_sha256"`
        } `json:"source"`
        Sites []typedIRManualDependencyPhysicalSite `json:"sites"`
    } `json:"direct"`
    UnknownSites []struct{Site typedIRManualDependencyPhysicalSite `json:"site"`} `json:"unknown_sites"`
}
func typedIRManualDependencyExplicitNumber(raw json.RawMessage)bool{
    if len(raw)==0||string(bytes.TrimSpace(raw))=="null"{return false}
    var number int
    return json.Unmarshal(raw,&number)==nil
}
func(s typedIRManualDependencyPhysicalSite) complete()bool{
    return typedIRManualDependencyExplicitNumber(s.Start)&&typedIRManualDependencyExplicitNumber(s.End)&&
        typedIRManualDependencyExplicitNumber(s.Line)&&typedIRManualDependencyExplicitNumber(s.Column)
}
func typedIRManualDependencyExplicitString(raw json.RawMessage,want string)bool{
    if len(raw)==0||string(bytes.TrimSpace(raw))=="null"{return false}
    var value string
    return json.Unmarshal(raw,&value)==nil&&value==want
}

func typedIRManualDependencyCompleteNumericFields(physical typedIRManualDependencyPhysicalOwner,checked typedIRManualDependencyOwnerReview)bool{
    if !typedIRManualDependencyExplicitNumber(physical.BuiltinCalls)||!typedIRManualDependencyExplicitNumber(physical.TypeConversions)||
        len(physical.Direct)!=len(checked.Direct)||len(physical.UnknownSites)!=len(checked.UnknownSites){return false}
    for j,d:=range physical.Direct{
        if len(d.Sites)!=len(checked.Direct[j].Sites)||
            !typedIRManualDependencyExplicitString(d.Source.ResolvedSignatureState,checked.Direct[j].Source.ResolvedSignatureState)||
            !typedIRManualDependencyExplicitString(d.Source.ResolvedSignatureSHA256,checked.Direct[j].Source.ResolvedSignatureSHA256){return false}
        for _,site:=range d.Sites{if !site.complete(){return false}}
    }
    for _,u:=range physical.UnknownSites{if !u.Site.complete(){return false}}
    return true
}

// Both receipts describe the actual original source. When a direct
// observation also has a maintained generated/manual declaration row,
// conflicting source evidence is not an authenticated comparison base.
// Source-only callable observations cut from lowered IR need no such row.
func typedIRManualDependencyMatchesMaintenance(source typedIRManualDependencySource,row typedIRManualMaintenanceRow)bool{
    return source.ID==row.ID&&source.Package==row.Package&&source.Function==row.Function&&
        source.GoFile==row.GoFile&&source.GoSHA256==row.GoSHA256&&source.GoFileVersion==row.GoFileVersion&&
        source.DeclarationSHA256==row.DeclarationSHA256&&source.BodySHA256==row.BodySHA256&&source.GoSignature==row.GoSignature
}

// The sidecar only observes checked source declaration identities. Index
// actual package-file membership once and hash each captured file once;
// do not compute an unused optional manual contract for these rows.
// Standalone diagnostic admission and manual contract validation retain
// their independent paths.
func typedIRManualDependencyDiagnosticDeclarations(p *IRProgram)([]typedIRDiagnosticDeclaration,error){
    fail:=func()([]typedIRDiagnosticDeclaration,error){return nil,fmt.Errorf("unproved actual checked diagnostic declaration")}
    if p==nil||p.Compiler==nil||p.Compiler.fs==nil||len(p.Files)<2{return fail()}
    memberships:=map[*Package]map[*ast.File]int{}
    seen:=map[string]bool{}
    rows:=[]typedIRDiagnosticDeclaration{}
    for j,file:=range p.Files[1:]{
        id:=IRFileID(j+1)
        if file.ID!=id||file.AST==nil||file.Source==nil||p.fileIDs[file.AST]!=id{return fail()}
        var pkg *Package
        var fileSHA string
        declarations:=map[*ast.FuncDecl]bool{}
        for _,node:=range file.AST.Decls{
            decl,ok:=node.(*ast.FuncDecl);if !ok{continue}
            if decl==nil||decl.Name==nil||declarations[decl]{return fail()}
            declarations[decl]=true
            if pkg==nil{
                pkg=p.SourcePackage(file.Package)
                if file.Path==""||pkg==nil||pkg.Type==nil||pkg.Info==nil||p.packageIDs[pkg.Type]!=file.Package||p.Packages[file.Package].Path!=pkg.Type.Path(){return fail()}
                members:=memberships[pkg]
                if members==nil{
                    members=map[*ast.File]int{}
                    for _,selected:=range pkg.Files{members[selected]++}
                    memberships[pkg]=members
                }
                if members[file.AST]!=1{return fail()}
                fileSHA=typedIRManualDigest(file.Source)
            }
            row,err:=typedIRDiagnosticDeclarationChecked(p,id,decl,pkg,fileSHA,false)
            if err!=nil{return nil,err}
            if seen[row.ID]{return nil,fmt.Errorf("duplicate actual diagnostic declaration identity %s",row.ID)}
            seen[row.ID]=true
            rows=append(rows,row)
        }
    }
    sort.Slice(rows,func(i,j int)bool{return rows[i].ID<rows[j].ID})
    return rows,nil
}

type typedIRManualDependencyFileEvidence struct{
    Package string
    SHA256 string
    Version string
}

// A selected physical Go file has one checked package identity, exact
// captured bytes, and effective language version. Different declaration
// IDs can refer to that file, including targets cut from lowered IR.
func typedIRManualDependencyBindFile(files map[string]typedIRManualDependencyFileEvidence,path,pkg,digest,language string)bool{
    if !typedIRManualRelative(path,".go")||pkg==""||!typedIRManualCanonicalDigest(digest)||!version.IsValid(language){return false}
    evidence:=typedIRManualDependencyFileEvidence{Package:pkg,SHA256:digest,Version:language}
    if previous,ok:=files[path];ok&&previous!=evidence{return false}
    files[path]=evidence
    return true
}

// Only existing counterpart rows from the already verified physical
// generation are comparison evidence. No counterpart is required for an
// observed source-only target; no new source or output is read here.
func typedIRManualDependencyMatchesCounterpart(counterparts map[string]typedIRProjectOwnedFile,path,pkg,digest string)bool{
    row,ok:=counterparts[path]
    return !ok||row.Owner==pkg&&row.InputSHA256==digest
}

// Prior observations are only evidence from the already verified previous
// owned file tree. Invalid or missing evidence never implies unchanged
// dependencies, and does not participate in the active manual contract.
func typedIRManualDependencyReadPrevious(raw []byte,prior *typedIRManualMaintenanceReport,verifiedOwnership []byte)(map[string]typedIRManualDependencyOwnerReview,bool){
    if prior==nil||prior.Schema!="go2rust-manual-maintenance/v1"||len(raw)==0{return nil,false}
    ownership,ownershipErr:=typedIRProjectDecodeOwnership(verifiedOwnership)
    if ownershipErr!=nil{return nil,false}
    counterparts:=map[string]typedIRProjectOwnedFile{}
    for _,row:=range ownership.Files{if row.Role==typedIRProjectCounterpartRole{counterparts[row.Input]=row}}
    check:=json.NewDecoder(bytes.NewReader(raw))
    if err:=typedIRManualJSONValue(check);err!=nil{return nil,false}
    if _,err:=check.Token();err!=io.EOF{return nil,false}
    // Presence of the closed report fields is part of the observation
    // envelope; missing/null evidence cannot silently mean false.
    var physical map[string]json.RawMessage
    if err:=json.Unmarshal(raw,&physical);err!=nil{return nil,false}
    keys:=[]string{"schema","entry_package","source_sha256","manual_manifest_sha256","previous_observation","scope",
        "transitive_dependencies_analyzed","behavioral_qualification","manual_authority_granted","owners","limits"}
    if len(physical)!=len(keys){return nil,false}
    for _,key:=range keys{if _,ok:=physical[key];!ok{return nil,false}}
    for _,key:=range []string{"transitive_dependencies_analyzed","behavioral_qualification","manual_authority_granted"}{
        if string(bytes.TrimSpace(physical[key]))!="false"{return nil,false}
    }
    var r typedIRManualDirectDependencyReport
    decode:=json.NewDecoder(bytes.NewReader(raw));decode.DisallowUnknownFields()
    if err:=decode.Decode(&r);err!=nil{return nil,false}
    if r.Schema!=typedIRManualDirectDependencyReviewSchema||r.EntryPackage!=prior.EntryPackage||r.SourceSHA256!=prior.SourceSHA256||
        r.ManualManifestSHA256!=prior.ManualManifestSHA256||r.Scope!="checked_direct_local_receiverless_functions"||
        r.TransitiveDependenciesAnalyzed||r.BehavioralQualification||r.ManualAuthorityGranted||r.Owners==nil||r.Limits==nil||!typedIRManualDependencyPreviousState(r.PreviousObservation){
        return nil,false
    }
    var physicalOwners []typedIRManualDependencyPhysicalOwner
    if err:=json.Unmarshal(physical["owners"],&physicalOwners);err!=nil||len(physicalOwners)!=len(r.Owners){return nil,false}
    expected:=map[string]string{}
    maintained:=map[string]typedIRManualMaintenanceRow{}
    files:=map[string]typedIRManualDependencyFileEvidence{}
    for _,row:=range prior.Declarations{
        if _,exists:=maintained[row.ID];exists{return nil,false}
        if !typedIRManualDependencyBindFile(files,row.GoFile,row.Package,row.GoSHA256,row.GoFileVersion)||
            !typedIRManualDependencyMatchesCounterpart(counterparts,row.GoFile,row.Package,row.GoSHA256){return nil,false}
        maintained[row.ID]=row
        if row.Ownership=="manual"{expected[row.ID]=row.BodySHA256}
    }
    if len(expected)==0||len(expected)!=prior.ManualBodies{return nil,false}
    found:=map[string]typedIRManualDependencyOwnerReview{}
    sources:=map[string]typedIRManualDependencySource{}
    for i,row:=range r.Owners{
        if expected[row.OwnerID]==""||expected[row.OwnerID]!=row.OwnerBodySHA256||
            i>0&&r.Owners[i-1].OwnerID>=row.OwnerID||row.Direct==nil||row.UnknownSites==nil||row.Changes==nil||
            row.BuiltinCalls<0||row.TypeConversions<0||!typedIRManualDependencyCompleteNumericFields(physicalOwners[i],row){return nil,false}
        for j,d:=range row.Direct{
            if !typedIRManualDependencyValidSource(d.Source)||len(d.Sites)==0||j>0&&row.Direct[j-1].Source.ID>=d.Source.ID{return nil,false}
            if declaration,exists:=maintained[d.Source.ID];exists&&!typedIRManualDependencyMatchesMaintenance(d.Source,declaration){return nil,false}
            if previous,exists:=sources[d.Source.ID];exists&&previous!=d.Source{return nil,false}
            if !typedIRManualDependencyBindFile(files,d.Source.GoFile,d.Source.Package,d.Source.GoSHA256,d.Source.GoFileVersion)||
                !typedIRManualDependencyMatchesCounterpart(counterparts,d.Source.GoFile,d.Source.Package,d.Source.GoSHA256){return nil,false}
            sources[d.Source.ID]=d.Source
            for _,site:=range d.Sites{if !typedIRManualDependencyValidSite(site){return nil,false}}
        }
        for _,u:=range row.UnknownSites{if !typedIRManualDependencyUnknownKind(u.Kind)||!typedIRManualDependencyValidSite(u.Site){return nil,false}}
        if !typedIRManualDependencyValidPreviousChanges(row,r.PreviousObservation){return nil,false}
        found[row.OwnerID]=row
    }
    return found,len(found)==len(expected)
}

func typedIRManualDependencyChangedFields(old,now typedIRManualDependencySource)[]string{
    // Whole-file SHA is observed evidence, not a declaration change:
    // editing an unrelated sibling must not claim this body changed.
    fields:=[]string{}
    if old.GoFile!=now.GoFile{fields=append(fields,"go_file")}
    if old.GoFileVersion!=now.GoFileVersion{fields=append(fields,"go_file_version")}
    if old.DeclarationSHA256!=now.DeclarationSHA256{fields=append(fields,"declaration_sha256")}
    if old.BodySHA256!=now.BodySHA256{fields=append(fields,"body_sha256")}
    if old.GoSignature!=now.GoSignature{fields=append(fields,"go_signature")}
    if old.ResolvedSignatureState!=now.ResolvedSignatureState{fields=append(fields,"resolved_signature_state")}else if
        old.ResolvedSignatureState=="available"&&now.ResolvedSignatureState=="available"&&old.ResolvedSignatureSHA256!=now.ResolvedSignatureSHA256{
        fields=append(fields,"resolved_signature_sha256")
    }
    return fields
}

func typedIRManualCompareDirectDependencies(old,now typedIRManualDependencyOwnerReview)[]typedIRManualDependencyChange{
    left,right:=map[string]typedIRManualDependencySource{},map[string]typedIRManualDependencySource{}
    for _,d:=range old.Direct{left[d.Source.ID]=d.Source}
    for _,d:=range now.Direct{right[d.Source.ID]=d.Source}
    ids:=map[string]bool{}
    for id:=range left{ids[id]=true};for id:=range right{ids[id]=true}
    out:=[]typedIRManualDependencyChange{}
    for id:=range ids{
        a,aok:=left[id];b,bok:=right[id]
        switch{
        case !aok:out=append(out,typedIRManualDependencyChange{ID:id,Status:"added_direct_observation"})
        case !bok:out=append(out,typedIRManualDependencyChange{ID:id,Status:"removed_direct_observation"})
        default:
            if fields:=typedIRManualDependencyChangedFields(a,b);len(fields)!=0{
                out=append(out,typedIRManualDependencyChange{ID:id,Status:"changed_direct_declaration",ChangedFields:fields})
            }
        }
    }
    sort.Slice(out,func(i,j int)bool{return out[i].ID<out[j].ID})
    return out
}

func(t *typedIRManualMaintenanceTxn) directDependencyReview(r *typedIRManualMaintenanceReport)(*typedIRManualDirectDependencyReport,error){
    if t==nil||t.p==nil||r==nil||!t.opts.DependencyReview||r.Schema!="go2rust-manual-maintenance/v1"||
        t.original==nil||t.p.manualPlan!=t.original||t.candidate!=nil||t.opts.Candidate!=""||len(r.Promoted)!=0||r.ManualBodies!=len(t.original.decls){
        return nil,fmt.Errorf("direct dependency review requires actual active ordinary v1 manual body ownership")
    }
    rows,err:=typedIRManualDependencyDiagnosticDeclarations(t.p);if err!=nil{return nil,err}
    inventory:=map[*types.Func]typedIRDiagnosticDeclaration{}
    for _,row:=range rows{
        if row.origin==nil{return nil,fmt.Errorf("different actual manual dependency source inventory")}
        if _,exists:=inventory[row.origin];exists{return nil,fmt.Errorf("duplicate actual manual dependency source object")}
        inventory[row.origin]=row
    }
    report:=&typedIRManualDirectDependencyReport{Schema:typedIRManualDirectDependencyReviewSchema,EntryPackage:r.EntryPackage,
        SourceSHA256:r.SourceSHA256,ManualManifestSHA256:r.ManualManifestSHA256,Scope:"checked_direct_local_receiverless_functions",
        Owners:[]typedIRManualDependencyOwnerReview{},PreviousObservation:"no_previous_generation",Limits:[]string{
            "Direct observations are checked original source calls, not the manually replaced generated IR or hand Rust behavior.",
            "Unknown dynamic, method, generic, nonlocal and nested-literal sites do not establish a complete dependency list.",
            "Resolved source signature digests canonicalize checked aliases and concrete type shapes; nominal underlying definitions, layout and ABI are not established.",
            "A direct target with unavailable signature evidence retains its checked source body and sites; unavailable signature evidence never establishes equality.",
            "Transitive calls, global or type dependencies and semantic behavior are not analyzed; unchanged direct observations are not equivalence.",
            "Previous direct observations are read from the verified prior owned generation; prior change labels are not used to infer current differences.",
            "This report neither changes manual admission nor grants candidate, promotion or provider authority.",
        }}
    var prior map[string]typedIRManualDependencyOwnerReview
    if t.prior!=nil{
        previous,exists:=t.previousFiles[typedIRManualDirectDependencyReviewPath]
        if !exists{report.PreviousObservation="previous_observations_missing"}else if checked,ok:=typedIRManualDependencyReadPrevious(previous,t.prior,t.previousFiles[typedIRProjectOwnershipPath]);ok{
            prior=checked;report.PreviousObservation="verified_previous_observations"
        }else{report.PreviousObservation="previous_observations_unavailable"}
    }
    owned:=map[string]typedIRManualMaintenanceRow{}
    maintained:=map[string]typedIRManualMaintenanceRow{}
    files:=map[string]typedIRManualDependencyFileEvidence{}
    for _,row:=range r.Declarations{
        if !typedIRManualDependencyBindFile(files,row.GoFile,row.Package,row.GoSHA256,row.GoFileVersion){
            return nil,fmt.Errorf("different actual maintained source file observation")
        }
        maintained[row.ID]=row
        if row.Ownership=="manual"{owned[row.ID]=row}
    }
    resolvedSignatures:=map[*types.Func]string{}
    for _,d:=range t.original.decls{
        observed,err:=typedIRManualObserveDirectDependencies(t.p,d,inventory,resolvedSignatures);if err!=nil{return nil,err}
        row,ok:=owned[observed.OwnerID]
        if !ok||row.BodySHA256!=observed.OwnerBodySHA256{return nil,fmt.Errorf("different actual manual dependency owner binding")}
        delete(owned,observed.OwnerID)
        for _,dependency:=range observed.Direct{
            if declaration,exists:=maintained[dependency.Source.ID];exists&&!typedIRManualDependencyMatchesMaintenance(dependency.Source,declaration){
                return nil,fmt.Errorf("different overlapping current direct dependency and maintained declaration source")
            }
            if !typedIRManualDependencyBindFile(files,dependency.Source.GoFile,dependency.Source.Package,dependency.Source.GoSHA256,dependency.Source.GoFileVersion){
                return nil,fmt.Errorf("different actual direct dependency source file observation")
            }
        }
        observed.Comparison=report.PreviousObservation
        if prior!=nil{
            if old,ok:=prior[observed.OwnerID];ok{
                observed.Comparison="compared_direct_observations"
                observed.Changes=typedIRManualCompareDirectDependencies(old,observed)
            }else{observed.Comparison="previous_owner_not_observed"}
        }
        report.Owners=append(report.Owners,observed)
    }
    if len(owned)!=0{return nil,fmt.Errorf("incomplete actual manual dependency owner census")}
    sort.Slice(report.Owners,func(i,j int)bool{return report.Owners[i].OwnerID<report.Owners[j].OwnerID})
    return report,nil
}
