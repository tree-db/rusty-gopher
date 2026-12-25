package compiler

// Explicit actual checked startup-root selection for a nonemitting
// retained-root projection. All original source roots and opaque owners
// remain in the full original inventory. A selection is not a no-observer
// or effect disposition; it cannot omit or execute an original root.
import(
 "fmt"
 "go/ast"
 "go/types"
 "sort"
)

type typedIROwnedArchivedRetainedRootRequest struct{
 Package string `json:"package"`
 Kind string `json:"kind"`
 Ordinal int `json:"ordinal"`
 Owner string `json:"owner"`
 GoFile string `json:"go_file"`
 GoSHA256 string `json:"go_sha256"`
 RootSHA256 string `json:"root_sha256"`
}
type typedIROwnedArchivedRetainedRoot struct{
 Request typedIROwnedArchivedRetainedRootRequest `json:"source"`
 NativePackageIndex int `json:"native_package_index"`
 Status string `json:"status"`
 pkg *Package
 initializer *types.Initializer
 explicit *types.Func
 decl *ast.FuncDecl
}
type typedIROwnedArchivedRetainedStartupSelection struct{
 program *IRProgram
 full *typedIRArchiveDiagnosticStartupRoots
 AllOriginalRoots *typedIRArchiveDiagnosticStartupRoots `json:"all_original_startup_roots_retained"`
 UnselectedDisposition string `json:"all_unselected_roots_disposition"`
 Rows []typedIROwnedArchivedRetainedRoot `json:"selected_roots"`
 allInitializers map[*types.Initializer]typedIROwnedArchivedRetainedRoot
 allExplicit map[*types.Func]typedIROwnedArchivedRetainedRoot
 byPackage map[*types.Package][]*types.Initializer
 explicitByPackage map[*types.Package][]*types.Func
 SelectedInitializers int `json:"selected_variable_initializers"`
 SelectedExplicit int `json:"selected_explicit_init_functions"`
 AllVariableInitializers int `json:"all_original_variable_initializers"`
 AllExplicitInits int `json:"all_original_explicit_init_functions"`
 Status string `json:"status"`
}
func typedIROwnedArchivedRetainedStartupSelect(p *IRProgram,requests []typedIROwnedArchivedRetainedRootRequest)(*typedIROwnedArchivedRetainedStartupSelection,error){
 fail:=func(reason string)(*typedIROwnedArchivedRetainedStartupSelection,error){return nil,fmt.Errorf("unproved actual retained-root source projection: %s",reason)}
 if p==nil||p.ownedV7==nil||!p.ownedV7.archiveSourceIntent()||p.ownedV7.program!=nil||p.archiveSource==nil||
 p.archiveSource.graph==nil||p.archiveSource.graph.ownedSource==nil||len(requests)==0{return fail("actual complete archived source registry and explicit retained root requests")}
 if err:=typedIROwnedV11RecheckSourceOnly(p.ownedV7,p);err!=nil{return nil,err}
 report:=p.archiveSource.graph.ownedSource.report
 if report==nil||report.StartupRoots==nil||!report.StartupRoots.Complete{return fail("actual complete original startup source inventory")}
 out:=&typedIROwnedArchivedRetainedStartupSelection{program:p,full:report.StartupRoots,AllOriginalRoots:report.StartupRoots,UnselectedDisposition:"all_not_selected_in_preview_original_roots_remain_retained_unexecuted",Rows:[]typedIROwnedArchivedRetainedRoot{},
 allInitializers:map[*types.Initializer]typedIROwnedArchivedRetainedRoot{},allExplicit:map[*types.Func]typedIROwnedArchivedRetainedRoot{},byPackage:map[*types.Package][]*types.Initializer{},explicitByPackage:map[*types.Package][]*types.Func{},
 AllVariableInitializers:report.StartupRoots.VariableInitializers,AllExplicitInits:report.StartupRoots.ExplicitInitFunctions,Status:"source_only_retained_root_projection_no_omission_or_execution_authority"}
 type key struct{pkg,kind string;ordinal int}
 wanted:=map[key]typedIROwnedArchivedRetainedRootRequest{}
 for _,req:=range requests{
  k:=key{req.Package,req.Kind,req.Ordinal}
  if req.Package==""||req.Ordinal<0||req.Owner==""||req.GoFile==""||!typedIRManualCanonicalDigest(req.GoSHA256)||!typedIRManualCanonicalDigest(req.RootSHA256)||
  (req.Kind!="variable_initializer"&&req.Kind!="explicit_init_function")||wanted[k].Owner!=""{return fail("canonical unique explicit retained source root request")}
  wanted[k]=req
 }
 sourcePackages:=map[string]*Package{}
 for _,pid:=range p.InitPackages{
  pkg:=p.SourcePackage(pid)
  if pkg==nil||pkg.Type==nil||pkg.Info==nil||sourcePackages[pkg.Type.Path()]!=nil{return fail("complete actual checked source startup package registry")}
  sourcePackages[pkg.Type.Path()]=pkg
 }
 seenSource:=map[*Package]bool{}
 if len(report.StartupRoots.Packages)==0{return fail("nonempty full native startup order")}
 for native,record:=range report.StartupRoots.Packages{
  if record.Index!=native{return fail("exact native startup package ordinal")}
  pkg:=sourcePackages[record.Package]
  if pkg==nil{if record.Status!="opaque_startup_unprobed"||len(record.Initializers)!=0||len(record.InitFunctions)!=0{return fail("actual opaque startup package remains unresolved")};continue}
  if seenSource[pkg]||record.Status!="source_startup_roots_checked"||len(record.Initializers)!=len(pkg.Info.InitOrder){return fail("actual checked source startup package root count")}
  seenSource[pkg]=true
  for ordinal,x:=range pkg.Info.InitOrder{
   original:=record.Initializers[ordinal]
   if x==nil||x.Rhs==nil||len(x.Lhs)==0||original.Index!=ordinal||len(original.LHS)!=len(x.Lhs)||out.allInitializers[x].pkg!=nil{return fail("actual original InitOrder unit identity")}
   span:=p.SpanNode(x.Rhs)
   if span.File==0||int(span.File)>=len(p.Files)||span.Start!=original.Start||span.End!=original.End{return fail("actual physical original initializer extent")}
   file:=p.Files[span.File]
   if file.Path!=original.GoFile||typedIRManualDigest(file.Source)!=original.GoSHA256||int(span.End)>len(file.Source)||
   typedIRManualDigest(file.Source[span.Start:span.End])!=original.SHA256{return fail("actual original initializer physical source bytes")}
   var spec *ast.ValueSpec
   for _,node:=range file.AST.Decls{gen,ok:=node.(*ast.GenDecl);if !ok{continue};for _,raw:=range gen.Specs{candidate,ok:=raw.(*ast.ValueSpec);if !ok{continue};for _,rhs:=range candidate.Values{
    if rhs==x.Rhs{if spec!=nil{return fail("duplicate actual original initializer source unit")};spec=candidate}
   }}}
   if spec==nil||original.Owner!=fmt.Sprintf("go.source-region/v1:%s#%s:%d",record.Package,file.Path,p.SpanNode(spec).Start){return fail("exact actual original ValueSpec owner")}
   tf:=p.Compiler.fs.File(file.AST.Pos())
   if tf==nil||tf.Size()!=len(file.Source){return fail("actual physical initializer token file")}
   for j,v:=range x.Lhs{
    lhs:=original.LHS[j]
    if v==nil||v.Pkg()!=pkg.Type||v.Name()!=lhs.Name||v.Type()==nil||typedIRDiagnosticTypeDisplay(v.Type())!=lhs.Type||
    p.Compiler.fs.File(v.Pos())!=tf||tf.Offset(v.Pos())!=lhs.GoStart||lhs.GoEnd<=lhs.GoStart||lhs.GoEnd>len(file.Source)||
    string(file.Source[lhs.GoStart:lhs.GoEnd])!=v.Name(){return fail("actual original checked initializer LHS")}
    found:=0;for _,name:=range spec.Names{if pkg.Info.Defs[name]==v&&name.Pos()==v.Pos(){found++}}
    if found!=1{return fail("exact actual original ValueSpec LHS object")}
   }
   req:=typedIROwnedArchivedRetainedRootRequest{record.Package,"variable_initializer",ordinal,original.Owner,original.GoFile,original.GoSHA256,original.SHA256}
   row:=typedIROwnedArchivedRetainedRoot{Request:req,NativePackageIndex:native,Status:"original_root_unselected_unexecuted",pkg:pkg,initializer:x}
   k:=key{req.Package,req.Kind,req.Ordinal}
   if selected,ok:=wanted[k];ok{
    if selected!=req{return fail("different exact retained original initializer request")}
    row.Status="selected_for_nonemitting_retained_root_projection"
    out.Rows=append(out.Rows,row);out.byPackage[pkg.Type]=append(out.byPackage[pkg.Type],x);out.SelectedInitializers++;delete(wanted,k)
   }
   out.allInitializers[x]=row
  }
  ordinal:=0
  for _,astFile:=range pkg.Files{for _,node:=range astFile.Decls{
   decl,ok:=node.(*ast.FuncDecl);if !ok||decl.Recv!=nil||decl.Name==nil||decl.Name.Name!="init"{continue}
   fn,_:=pkg.Info.Defs[decl.Name].(*types.Func);file:=p.fileIDs[astFile]
   if fn==nil||fn.Origin()!=fn||decl.Body==nil||file==0||ordinal>=len(record.InitFunctions)||out.allExplicit[fn].pkg!=nil{return fail("actual original explicit init declaration")}
   source,e:=typedIRDiagnosticDeclarationFor(p,file,decl);if e!=nil{return nil,e}
   if source.ID!=record.InitFunctions[ordinal]{return fail("same actual original explicit init source identity")}
   req:=typedIROwnedArchivedRetainedRootRequest{record.Package,"explicit_init_function",ordinal,source.ID,source.GoFile,source.GoSHA256,source.DeclarationSHA256}
   row:=typedIROwnedArchivedRetainedRoot{Request:req,NativePackageIndex:native,Status:"original_root_unselected_unexecuted",pkg:pkg,explicit:fn,decl:decl}
   k:=key{req.Package,req.Kind,req.Ordinal}
   if selected,ok:=wanted[k];ok{
    if selected!=req{return fail("different exact original explicit init request")}
    row.Status="selected_for_nonemitting_retained_root_projection"
    out.Rows=append(out.Rows,row);out.explicitByPackage[pkg.Type]=append(out.explicitByPackage[pkg.Type],fn);out.SelectedExplicit++;delete(wanted,k)
   }
   out.allExplicit[fn]=row;ordinal++
  }}
  if ordinal!=len(record.InitFunctions){return fail("complete original explicit init root roster")}
 }
 if len(wanted)!=0||len(seenSource)!=len(sourcePackages)||len(out.allInitializers)!=out.AllVariableInitializers||len(out.allExplicit)!=out.AllExplicitInits||
 len(out.Rows)!=len(requests){return fail("exact complete original source startup inventory and selected roots")}
 sort.SliceStable(out.Rows,func(i,j int)bool{
  a,b:=out.Rows[i],out.Rows[j];if a.NativePackageIndex!=b.NativePackageIndex{return a.NativePackageIndex<b.NativePackageIndex}
  if a.Request.Kind!=b.Request.Kind{return a.Request.Kind=="variable_initializer"}
  return a.Request.Ordinal<b.Request.Ordinal
 })
 return out,nil
}
func(s *typedIROwnedArchivedRetainedStartupSelection) checkedInitializer(pkg *Package,ordinal int,x *types.Initializer)(bool,error){
 if s==nil||s.program==nil||s.Status!="source_only_retained_root_projection_no_omission_or_execution_authority"||
 pkg==nil||pkg.Type==nil||pkg.Info==nil||s.program.SourcePackage(s.program.packageIDs[pkg.Type])!=pkg||ordinal<0||ordinal>=len(pkg.Info.InitOrder)||pkg.Info.InitOrder[ordinal]!=x||x==nil{return false,fmt.Errorf("different actual original retained InitOrder query")}
 row,ok:=s.allInitializers[x]
 if !ok||row.initializer!=x||row.pkg!=pkg||row.Request.Ordinal!=ordinal||(row.Status!="selected_for_nonemitting_retained_root_projection"&&row.Status!="original_root_unselected_unexecuted"){return false,fmt.Errorf("unregistered actual original initializer")}
 return row.Status=="selected_for_nonemitting_retained_root_projection",nil
}
func(s *typedIROwnedArchivedRetainedStartupSelection) checkedExplicit(pkg *Package,ordinal int,fn *types.Func,decl *ast.FuncDecl)(bool,error){
 if s==nil||s.program==nil||s.Status!="source_only_retained_root_projection_no_omission_or_execution_authority"||
 pkg==nil||pkg.Type==nil||pkg.Info==nil||s.program.SourcePackage(s.program.packageIDs[pkg.Type])!=pkg||fn==nil||fn.Pkg()!=pkg.Type||fn.Origin()!=fn||decl==nil||decl.Name==nil||decl.Name.Name!="init"||decl.Recv!=nil||pkg.Info.Defs[decl.Name]!=fn{return false,fmt.Errorf("different actual original explicit init query")}
 row,ok:=s.allExplicit[fn]
 if !ok||row.explicit!=fn||row.decl!=decl||row.pkg!=pkg||row.Request.Ordinal!=ordinal||(row.Status!="selected_for_nonemitting_retained_root_projection"&&row.Status!="original_root_unselected_unexecuted"){return false,fmt.Errorf("unregistered actual original explicit init")}
 return row.Status=="selected_for_nonemitting_retained_root_projection",nil
}
