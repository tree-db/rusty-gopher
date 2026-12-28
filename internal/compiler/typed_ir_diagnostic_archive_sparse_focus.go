package compiler

// Only the explicitly selected lexical source route uses this sparse
// resolver. The full checked declaration roster already exists in the
// independently authenticated base census. Bound the actual number of
// probes instead of materializing the entire owner into a new focus map.
import(
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
)

type typedIRArchiveSparseFocusWork struct{
    Owners int `json:"owners"`
    MaterializedTargets int `json:"materialized_targets"`
    DeclarationProbes int `json:"declaration_probes"`
    FileProbes int `json:"file_probes"`
    ASTDeclarationProbes int `json:"ast_declaration_probes"`
}
type typedIRArchiveSparseFocusOwner struct{
    p *Package
    row *typedIRArchiveDiagnosticSourcePackage
}
type typedIRArchiveSparseFocusFile struct{
    owner *typedIRArchiveSparseFocusOwner
    file *ast.File
    token *token.File
    raw typedIRArchiveDiagnosticPhysicalFile
    sha string
}
type typedIRArchiveSparseFocusIndex struct{
    l *typedIRLoader
    entries map[string]*typedIRArchiveDiagnosticSourcePackage
    physical map[string]map[*ast.File]typedIRArchiveDiagnosticPhysicalFile
    cachedSHA map[*ast.File]string
    main string
    report *typedIRArchiveDiagnosticFocusedCalls
    work typedIRArchiveSparseFocusWork
    owners map[string]*typedIRArchiveSparseFocusOwner
    files map[*token.File]*typedIRArchiveSparseFocusFile
    byOrigin map[*types.Func]*typedIRArchiveFocusDecl
    byID map[string]*typedIRArchiveFocusDecl
}
func newTypedIRArchiveSparseFocusIndex(l *typedIRLoader,entries map[string]*typedIRArchiveDiagnosticSourcePackage,
    physical map[string]map[*ast.File]typedIRArchiveDiagnosticPhysicalFile,cachedSHA map[*ast.File]string,main string,report *typedIRArchiveDiagnosticFocusedCalls)*typedIRArchiveSparseFocusIndex{
    return &typedIRArchiveSparseFocusIndex{l:l,entries:entries,physical:physical,cachedSHA:cachedSHA,main:main,report:report,
        owners:map[string]*typedIRArchiveSparseFocusOwner{},files:map[*token.File]*typedIRArchiveSparseFocusFile{},byOrigin:map[*types.Func]*typedIRArchiveFocusDecl{},byID:map[string]*typedIRArchiveFocusDecl{}}
}
func(s *typedIRArchiveSparseFocusIndex)probe(counter *int,max int,kind string)error{
    if *counter>=max{return fmt.Errorf("selected literal sparse %s probe budget exceeded",kind)}
    (*counter)++
    return nil
}
func(s *typedIRArchiveSparseFocusIndex)owner(name string)(*typedIRArchiveSparseFocusOwner,error){
    if v:=s.owners[name];v!=nil{return v,nil}
    if s.work.Owners>=typedIRArchiveFocusMaxOwners{return nil,fmt.Errorf("selected literal sparse checked owner budget exceeded")}
    p,row:=s.l.c.pkgs[name],s.entries[name]
    if p==nil||p.Type==nil||p.Type.Path()!=name||p.State!=2||p.Info==nil||row==nil||row.Package!=name||row.Status!="source_typechecked"||len(row.Sources)!=len(p.Files){
        return nil,fmt.Errorf("different selected literal sparse checked owner")
    }
    s.work.Owners++;s.report.IndexedOwners=s.work.Owners
    v:=&typedIRArchiveSparseFocusOwner{p,row};s.owners[name]=v
    return v,nil
}
func(s *typedIRArchiveSparseFocusIndex)declProbe(o *typedIRArchiveSparseFocusOwner,i int)(typedIRArchiveDiagnosticSourceDeclaration,error){
    if e:=s.probe(&s.work.DeclarationProbes,typedIRArchiveFocusMaxIndexRows,"checked declaration");e!=nil{return typedIRArchiveDiagnosticSourceDeclaration{},e}
    if i<0||i>=len(o.row.Declarations){return typedIRArchiveDiagnosticSourceDeclaration{},fmt.Errorf("different sparse checked declaration coordinate")}
    v:=o.row.Declarations[i];if v.ID==""{return typedIRArchiveDiagnosticSourceDeclaration{},fmt.Errorf("different sparse checked declaration identity")}
    return v,nil
}
// The independent base census constructs this ordered roster from actual
// checked declarations and sorts by stable ID. The sparse path checks the
// materialized row and its immediate ordering/uniqueness neighbors, never
// claiming it has independently re-indexed every unvisited declaration.
func(s *typedIRArchiveSparseFocusIndex)row(o *typedIRArchiveSparseFocusOwner,id string)(typedIRArchiveDiagnosticSourceDeclaration,error){
    lo,hi:=0,len(o.row.Declarations)
    for lo<hi{
        k:=lo+(hi-lo)/2
        v,e:=s.declProbe(o,k);if e!=nil{return v,e}
        if v.ID<id{lo=k+1}else{hi=k}
    }
    if lo>=len(o.row.Declarations){return typedIRArchiveDiagnosticSourceDeclaration{},fmt.Errorf("missing exact selected literal sparse checked declaration")}
    v,e:=s.declProbe(o,lo);if e!=nil{return v,e}
    if v.ID!=id{return typedIRArchiveDiagnosticSourceDeclaration{},fmt.Errorf("missing exact selected literal sparse checked declaration")}
    if lo>0{a,e:=s.declProbe(o,lo-1);if e!=nil{return v,e};if a.ID>=v.ID{return v,fmt.Errorf("different sparse checked declaration ordering/uniqueness")}}
    if lo+1<len(o.row.Declarations){b,e:=s.declProbe(o,lo+1);if e!=nil{return v,e};if b.ID<=v.ID{return v,fmt.Errorf("different sparse checked declaration ordering/uniqueness")}}
    return v,nil
}
func(s *typedIRArchiveSparseFocusIndex)fileProbe(o *typedIRArchiveSparseFocusOwner,i int)(*typedIRArchiveSparseFocusFile,error){
    if e:=s.probe(&s.work.FileProbes,typedIRArchiveFocusMaxFiles,"source file");e!=nil{return nil,e}
    return s.validateFile(o,i)
}
// Physical validation is separate from accounting. The root uniqueness
// scan has already charged its exact matching source coordinate once.
func(s *typedIRArchiveSparseFocusIndex)validateFile(o *typedIRArchiveSparseFocusOwner,i int)(*typedIRArchiveSparseFocusFile,error){
    if i<0||i>=len(o.p.Files)||i>=len(o.row.Sources){return nil,fmt.Errorf("different sparse checked source file coordinate")}
    f:=o.p.Files[i]
    if f==nil{return nil,fmt.Errorf("different sparse checked source file node")}
    tf:=s.l.c.fs.File(f.Pos());raw,ok:=s.physical[o.p.ImportPath][f];want:=o.row.Sources[i]
    sha:=s.cachedSHA[f]
    if tf==nil||!ok||raw.logical==""||tf.Size()!=len(raw.raw)||want.GoFile!=raw.logical||want.Bytes!=len(raw.raw)||sha==""||sha!=want.SHA256{
        return nil,fmt.Errorf("different exact sparse checked physical source file")
    }
    if previous:=s.files[tf];previous!=nil{
        if previous.owner!=o||previous.file!=f||previous.sha!=sha||previous.raw.logical!=raw.logical{return nil,fmt.Errorf("different cached sparse source file identity")}
        return previous,nil
    }
    v:=&typedIRArchiveSparseFocusFile{o,f,tf,raw,sha}
    s.files[tf]=v
    return v,nil
}
// Initial root lookup uses the actual already-checked source file rows.
// Charge each inspected row, including nonmatching ones. The root owner
// file roster is still bounded by the original focus file-probe cap.
func(s *typedIRArchiveSparseFocusIndex)rootFile(o *typedIRArchiveSparseFocusOwner,row typedIRArchiveDiagnosticSourceDeclaration)(*typedIRArchiveSparseFocusFile,error){
    found:=-1
    for i,r:=range o.row.Sources{
        if e:=s.probe(&s.work.FileProbes,typedIRArchiveFocusMaxFiles,"source file");e!=nil{return nil,e}
        if r.GoFile==row.GoFile{if found>=0{return nil,fmt.Errorf("ambiguous sparse checked root file")};found=i}
    }
    if found<0{return nil,fmt.Errorf("missing exact sparse checked root file")}
    return s.validateFile(o,found)
}
// Parsed files retain the actual source selection order; token file bases
// increase in parse order. Find the original checked object's token.File,
// authenticate the matching physical row, and never accept an adjacent
// same-name file or declaration as a substitute.
func(s *typedIRArchiveSparseFocusIndex)originFile(o *typedIRArchiveSparseFocusOwner,tf *token.File)(*typedIRArchiveSparseFocusFile,error){
    if tf==nil{return nil,fmt.Errorf("missing exact sparse target token file")}
    if f:=s.files[tf];f!=nil{if f.owner!=o{return nil,fmt.Errorf("different cached sparse target file owner")};return f,nil}
    lo,hi:=0,len(o.p.Files)
    for lo<hi{
        k:=lo+(hi-lo)/2
        f,e:=s.fileProbe(o,k);if e!=nil{return nil,e}
        if f.token.Base()<tf.Base(){lo=k+1}else{hi=k}
    }
    if lo>=len(o.p.Files){return nil,fmt.Errorf("missing exact checked sparse target source file")}
    f,e:=s.fileProbe(o,lo);if e!=nil{return nil,e}
    if f.token!=tf{return nil,fmt.Errorf("different exact checked sparse target token file")}
    if lo>0{a,e:=s.fileProbe(o,lo-1);if e!=nil{return nil,e};if a.token.Base()>=tf.Base(){return nil,fmt.Errorf("different sparse source file ordering")}}
    if lo+1<len(o.p.Files){b,e:=s.fileProbe(o,lo+1);if e!=nil{return nil,e};if b.token.Base()<=tf.Base(){return nil,fmt.Errorf("different sparse source file ordering")}}
    return f,nil
}
func(s *typedIRArchiveSparseFocusIndex)astProbe(f *typedIRArchiveSparseFocusFile,i int)(ast.Decl,error){
    if e:=s.probe(&s.work.ASTDeclarationProbes,typedIRArchiveFocusMaxIndexDecls,"AST declaration");e!=nil{return nil,e}
    if i<0||i>=len(f.file.Decls){return nil,fmt.Errorf("different sparse actual declaration node coordinate")}
    d:=f.file.Decls[i]
    if d==nil||d.Pos()>=d.End()||s.l.c.fs.File(d.Pos())!=f.token||s.l.c.fs.File(d.End())!=f.token{return nil,fmt.Errorf("different sparse actual declaration source extent")}
    return d,nil
}
// Probe ordered nonoverlapping top-level declaration spans. The exact
// checked object and declaration identity must still rejoin below.
func(s *typedIRArchiveSparseFocusIndex)declAt(f *typedIRArchiveSparseFocusFile,pos token.Pos)(*ast.FuncDecl,error){
    lo,hi:=0,len(f.file.Decls)
    for lo<hi{
        k:=lo+(hi-lo)/2
        d,e:=s.astProbe(f,k);if e!=nil{return nil,e}
        if d.End()<=pos{lo=k+1}else{hi=k}
    }
    if lo>=len(f.file.Decls){return nil,fmt.Errorf("missing sparse actual function declaration")}
    node,e:=s.astProbe(f,lo);if e!=nil{return nil,e}
    d,ok:=node.(*ast.FuncDecl)
    if !ok||d.Name==nil||d.Pos()>pos||d.End()<=pos{return nil,fmt.Errorf("different exact sparse actual function declaration")}
    if lo>0{a,e:=s.astProbe(f,lo-1);if e!=nil{return nil,e};if a.End()>d.Pos(){return nil,fmt.Errorf("overlapping sparse actual declaration source")}}
    if lo+1<len(f.file.Decls){b,e:=s.astProbe(f,lo+1);if e!=nil{return nil,e};if b.Pos()<d.End(){return nil,fmt.Errorf("overlapping sparse actual declaration source")}}
    return d,nil
}
func(s *typedIRArchiveSparseFocusIndex)materialize(f *typedIRArchiveSparseFocusFile,d *ast.FuncDecl,fn *types.Func,row typedIRArchiveDiagnosticSourceDeclaration)(*typedIRArchiveFocusDecl,error){
    if fn==nil||fn.Origin()!=fn||fn.Pkg()!=f.owner.p.Type||f.owner.p.Info.Defs[d.Name]!=fn||fn.Pos()!=d.Name.Pos(){return nil,fmt.Errorf("different exact sparse checked declaration origin")}
    identity,e:=typedIRArchiveDiagnosticSourceDeclarationIdentity(s.l,f.owner.p,f.file,f.raw,d,s.main,f.sha)
    if e!=nil{return nil,e}
    observed:=identity.row
    observed.DeclarationSHA256=row.DeclarationSHA256;observed.BodySHA256=row.BodySHA256;observed.Signature=row.Signature
    if row.ID==""||observed!=row||s.byID[row.ID]!=nil||s.byOrigin[fn]!=nil{return nil,fmt.Errorf("different sparse exact checked declaration row")}
    if s.work.MaterializedTargets>=typedIRArchiveFocusMaxIndexRows{return nil,fmt.Errorf("selected literal sparse materialized target budget exceeded")}
    v:=&typedIRArchiveFocusDecl{owner:f.owner.p,file:f.file,decl:d,origin:fn,raw:f.raw,fileSHA:f.sha,row:row}
    s.byOrigin[fn]=v;s.byID[row.ID]=v
    s.work.MaterializedTargets++;s.report.IndexedDeclarations=s.work.MaterializedTargets
    return v,nil
}
func(s *typedIRArchiveSparseFocusIndex)root(owner,id string)(*typedIRArchiveFocusDecl,error){
    o,e:=s.owner(owner);if e!=nil{return nil,e}
    row,e:=s.row(o,id);if e!=nil{return nil,e}
    f,e:=s.rootFile(o,row);if e!=nil{return nil,e}
    if row.GoSHA256!=f.sha||row.Start<0||row.End<=row.Start||row.End>f.token.Size(){return nil,fmt.Errorf("different exact sparse root source extent")}
    d,e:=s.declAt(f,f.token.Pos(row.Start));if e!=nil{return nil,e}
    if d.Pos()!=f.token.Pos(row.Start)||d.End()!=f.token.Pos(row.End){return nil,fmt.Errorf("different exact sparse root declaration source extent")}
    fn,ok:=o.p.Info.Defs[d.Name].(*types.Func);if !ok{return nil,fmt.Errorf("different exact sparse root callable origin")}
    return s.materialize(f,d,fn,row)
}
func(s *typedIRArchiveSparseFocusIndex)target(fn *types.Func)(*typedIRArchiveFocusDecl,error){
    if fn==nil||fn.Pkg()==nil||fn.Origin()!=fn{return nil,fmt.Errorf("different exact sparse target origin")}
    if old:=s.byOrigin[fn];old!=nil{return old,nil}
    o,e:=s.owner(fn.Pkg().Path());if e!=nil{return nil,e}
    if fn.Pkg()!=o.p.Type||!fn.Pos().IsValid(){return nil,fmt.Errorf("different exact sparse source target owner/position")}
    f,e:=s.originFile(o,s.l.c.fs.File(fn.Pos()));if e!=nil{return nil,e}
    d,e:=s.declAt(f,fn.Pos());if e!=nil{return nil,e}
    if d.Name.Pos()!=fn.Pos()||o.p.Info.Defs[d.Name]!=fn{return nil,fmt.Errorf("different exact sparse target source object")}
    identity,e:=typedIRArchiveDiagnosticSourceDeclarationIdentity(s.l,o.p,f.file,f.raw,d,s.main,f.sha)
    if e!=nil{return nil,e}
    row,e:=s.row(o,identity.row.ID);if e!=nil{return nil,e}
    return s.materialize(f,d,fn,row)
}
