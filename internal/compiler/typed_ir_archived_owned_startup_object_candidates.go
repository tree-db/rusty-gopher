package compiler

// Source-only observation of the actual selected Go archive object for
// a bounded startup-only source ABI candidate. Uses the pinned SDK nm
// metadata reader on a private copy, never a native linker or executable.
// A matched named text symbol proves identity/custody only, not the
// behavior of the body, relocations, initialization or runtime authority.
import (
    "fmt"
    "path"
    "path/filepath"
    "strings"
)

type typedIRArchivedOwnedStartupObjectObservation struct{
    Candidate typedIRArchivedOwnedStartupBodylessCandidate `json:"source_candidate"`
    Status string `json:"status"`
    Failure string `json:"failure,omitempty"`
    Symbol string `json:"matched_own_text_symbol,omitempty"`
    Object *typedIRArchivedResourceAsmFile `json:"actual_object,omitempty"`
}
type typedIRArchivedOwnedStartupObjectReport struct{
    Schema string `json:"schema"`
    Scope string `json:"scope"`
    SDKSourceSHA256 map[string]string `json:"sdk_source_sha256,omitempty"`
    GoDriverSHA256 string `json:"go_driver_sha256,omitempty"`
    NMToolSHA256 string `json:"nm_tool_sha256,omitempty"`
    NMResolutionSHA256 string `json:"nm_resolution_sha256,omitempty"`
    Observations []typedIRArchivedOwnedStartupObjectObservation `json:"candidates"`
    ToolFailure string `json:"tool_failure,omitempty"`
}
type typedIRArchivedOwnedStartupObjectCapture func(owner,member string,archive,object,nm []byte)error

func typedIRArchivedOwnedStartupObjectCandidates(a *typedIROrdinaryArchivedSource,capture typedIRArchivedOwnedStartupObjectCapture)(*typedIRArchivedOwnedStartupObjectReport,error){
    return typedIRArchivedOwnedStartupObjectCandidatesForIDs(a,capture,nil)
}
// A successor explicit startup supplement checks only its requested
// exact source identities. Generic source-only census remains complete.
func typedIRArchivedOwnedStartupObjectCandidatesForIDs(a *typedIROrdinaryArchivedSource,capture typedIRArchivedOwnedStartupObjectCapture,wanted map[string]bool)(*typedIRArchivedOwnedStartupObjectReport,error){
    if a==nil||a.graph==nil||a.graph.ownedSource==nil||a.graph.checker==nil||
        a.graph.ownedSource.compiler!=a.graph.checker.c{return nil,fmt.Errorf("missing exact selected archived owned startup source/object transaction")}
    source:=a.graph.ownedSource
    shape,err:=typedIRArchivedOwnedStartupBodylessCandidates(source,a.graph.checker)
    if err!=nil{return nil,err}
    if wanted!=nil{
        selected:=[]typedIRArchivedOwnedStartupBodylessCandidate{}
        for _,row:=range shape{if wanted[row.BodylessID]{selected=append(selected,row)}}
        if len(selected)!=len(wanted){return nil,fmt.Errorf("different explicit startup supplement source-only bodyless candidate roster")}
        shape=selected
    }
    if len(shape)>64{return nil,fmt.Errorf("archived startup bodyless metadata candidate bound exceeded")}
    report:=&typedIRArchivedOwnedStartupObjectReport{Schema:"go2rust-archived-owned-startup-object-candidates/v1",
        Scope:"actual selected source and bounded named object text only; no object execution, linkage, relocation, host effect or provider authority",
        Observations:[]typedIRArchivedOwnedStartupObjectObservation{}}
    for _,c:=range shape{report.Observations=append(report.Observations,typedIRArchivedOwnedStartupObjectObservation{Candidate:c,Status:"source_shape_checked_object_unprobed"})}
    if len(shape)==0{return report,nil}
    // This is a private read-only metadata tool instance, never attached
    // to the compiler's ordinary archived resource/foreign provider plan.
    reader,err:=newTypedIRArchivedResourceForeign(source.compiler,source.profile)
    if err!=nil{report.ToolFailure=err.Error();return report,nil}
    report.SDKSourceSHA256=typedIRArchivedResourceForeignSDKSourcePins
    report.GoDriverSHA256,report.NMToolSHA256,report.NMResolutionSHA256=reader.goDriverSHA,reader.nmSHA,reader.nmResolutionSHA
    rows:=map[string]typedIRSelectedListPackage{}
    for _,r:=range a.rows{
        if r.ImportPath==""||rows[r.ImportPath].ImportPath!=""{return nil,fmt.Errorf("different exact selected original archive object row")}
        rows[r.ImportPath]=r
    }
    pins:=map[string]typedIRArchivedModulePin{}
    for _,pin:=range a.pin.Modules{for _,owner:=range pin.Packages{
        if _,ok:=pins[owner];ok{return nil,fmt.Errorf("different exact selected original startup object module owner")}
        pins[owner]=pin
    }}
    type ownerEvidence struct{ files []typedIRArchivedResourceAsmFile; failure string }
    known:=map[string]ownerEvidence{}
    for i:=range report.Observations{
        o:=&report.Observations[i]
        c:=o.Candidate
        evidence,seen:=known[c.Package]
        if !seen{
            selected:=rows[c.Package];pin,ok:=pins[c.Package]
            if !ok||selected.ImportPath!=c.Package||!typedIRArchivedResourceOnlyAssembly(selected.GoPackage){
                evidence.failure="outside exact selected archived donor pure-assembly metadata scope"
            }else{
                observed,e:=typedIRArchivedOwnedStartupObjectOwner(a,reader,selected,pin,c.NativeInputs,capture)
                if e!=nil{evidence.failure=e.Error()}else{evidence.files=observed}
            }
            known[c.Package]=evidence
        }
        if evidence.failure!=""{o.Failure=evidence.failure;continue}
        leaf,ok:=strings.CutPrefix(c.BodylessID,"go.func/v1:"+c.Package+"#")
        if !ok||leaf==""{return nil,fmt.Errorf("different actual startup bodyless canonical declaration ID")}
        symbol:=typedIRArchivedResourceObjectPrefix(c.Package)+"."+leaf
        var object *typedIRArchivedResourceAsmFile
        for j:=range evidence.files{
            f:=&evidence.files[j]
            for _,s:=range f.Symbols{
                if s.Code!="T"||s.Name!=symbol{continue}
                if object!=nil{o.Failure="ambiguous actual selected object named bodyless text";break}
                object=f
            }
            if o.Failure!=""{break}
        }
        if o.Failure!=""{continue}
        if object==nil{o.Failure="no exact own named startup bodyless text in selected object";continue}
        o.Status="exact_selected_object_named_text_source_shape_only"
        o.Symbol=symbol;o.Object=object
    }
    return report,nil
}

func typedIRArchivedOwnedStartupObjectOwner(a *typedIROrdinaryArchivedSource,reader *typedIRArchivedResourceForeign,
    row typedIRSelectedListPackage,pin typedIRArchivedModulePin,custody typedIRArchivedOwnedNativePackage,capture typedIRArchivedOwnedStartupObjectCapture)([]typedIRArchivedResourceAsmFile,error){
    snapshot:=a.graph.capturedModules[pin.Path]
    dir,_,prefix,err:=typedIRArchivedPackageLocation(reader.profile.GOMODCACHE,row,pin,snapshot)
    if err!=nil{return nil,err}
    if custody.Package!=row.ImportPath||!filepath.IsAbs(row.Export)||filepath.Clean(row.Export)!=row.Export||
        !in(reader.profile.GOCACHE,row.Export){return nil,fmt.Errorf("different exact selected startup donor archive path")}
    archive,err:=typedIRSelectedSourceRead(row.Export,128<<20)
    if err!=nil||int64(len(archive))!=custody.ExportBytes||externalSHA(archive)!=custody.ExportSHA256{
        return nil,fmt.Errorf("changed actual selected startup donor export archive")}
    members,err:=typedIRArchivedResourceAssemblyMembers(archive,row.SFiles)
    if err!=nil{return nil,err}
    tool,err:=typedIRSelectedSourceRead(reader.nmPath,64<<20)
    if err!=nil||externalSHA(tool)!=reader.nmSHA{return nil,fmt.Errorf("changed actual pinned startup object metadata tool")}
    native:=map[string]typedIRArchivedOwnedNativeFile{}
    for _,f:=range custody.Files{if f.Role=="selected_assembly"{
        if native[f.GoPath].GoPath!=""{return nil,fmt.Errorf("duplicate actual selected startup assembly source pin")}
        native[f.GoPath]=f
    }}
    if len(native)!=len(row.SFiles){return nil,fmt.Errorf("different exact startup assembly file roster")}
    out:=[]typedIRArchivedResourceAsmFile{}
    for _,name:=range row.SFiles{
        k:=path.Join(prefix,name)
        member,ok:=snapshot.members[k]
        if !ok{return nil,fmt.Errorf("missing exact archived selected startup assembly source member")}
        body,e:=typedIRSelectedSourceRead(filepath.Join(dir,name),8<<20)
        logical:=path.Join("@modules",pin.Path+"@"+pin.Version,prefix,name)
        observed:=native[logical]
        if e!=nil||observed.GoPath!=logical||int64(len(body))!=member.size||observed.Bytes!=member.size||
            externalSHA(body)!=member.sha||observed.SHA256!=member.sha{return nil,fmt.Errorf("different actual selected startup assembly source bytes")}
        objName:=strings.TrimSuffix(name,".s")+".o";if len(objName)>16{objName=objName[:16]}
        object:=members[objName]
        raw,e:=typedIRArchivedResourceNM(reader.nmPath,reader.compiler.root,object,reader.compiler.root,
            reader.profile.GOMODCACHE,reader.profile.GOCACHE,reader.profile.GOROOT)
        if e!=nil{return nil,e}
        symbols,e:=typedIRArchivedResourceParseNM(raw,row.ImportPath)
        if e!=nil{return nil,e}
        if capture!=nil{if e=capture(row.ImportPath,objName,archive,object,raw);e!=nil{return nil,e}}
        out=append(out,typedIRArchivedResourceAsmFile{row.ImportPath,logical,member.sha,member.size,custody.ExportSHA256,
            objName,externalSHA(object),len(object),externalSHA(raw),symbols})
    }
    fresh,err:=typedIRSelectedSourceRead(row.Export,128<<20)
    if err!=nil||int64(len(fresh))!=custody.ExportBytes||externalSHA(fresh)!=custody.ExportSHA256{return nil,fmt.Errorf("changed actual selected startup export archive during metadata read")}
    tool,err=typedIRSelectedSourceRead(reader.nmPath,64<<20)
    if err!=nil||externalSHA(tool)!=reader.nmSHA{return nil,fmt.Errorf("changed actual pinned startup object metadata tool during read")}
    return out,nil
}
