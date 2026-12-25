package compiler

// Compile-only root slot census. These are actual generated observed
// global Go source objects with their original startup assignments
// retained as unexecuted. No sentinel value or root initialization is
// fabricated. A private compile-only library slot must explicitly
// refuse access until a separate executable startup transaction.
import(
 "fmt"
 "go/types"
 "sort"
)

type typedIROwnedArchiveLibraryGlobal struct{
 Source typedIRArchiveDiagnosticGlobalDeclaration `json:"source"`
 Symbol IRSymbolID `json:"symbol"`
 Type IRTypeID `json:"type"`
 Startup *typedIRArchiveDiagnosticInitRoot `json:"original_startup_root,omitempty"`
 Status string `json:"status"`
 Places int `json:"actual_generated_places"`
}
type typedIROwnedArchiveLibraryGlobalPlan struct{
 binding *typedIROwnedArchiveLibraryBinding
 Rows []typedIROwnedArchiveLibraryGlobal `json:"global_slots"`
 Startup *typedIRArchiveDiagnosticStartupRoots `json:"all_original_startup_roots_unexecuted"`
 OpaquePackageCount int `json:"opaque_startup_packages_unprobed"`
}

func typedIROwnedArchiveLibraryGlobals(b *typedIROwnedArchiveLibraryBinding)(*typedIROwnedArchiveLibraryGlobalPlan,error){
 fail:=func(reason string)(*typedIROwnedArchiveLibraryGlobalPlan,error){return nil,fmt.Errorf("unproved actual compile-only original global slots: %s",reason)}
 if b==nil||b.Status!="actual_compile_only_source_and_shell_binding_not_executable"||b.source==nil||b.scratch==nil||b.bindings==nil||
 b.bindings.Program!=b.scratch||b.source.archiveSource==nil||b.source.archiveSource.graph==nil||b.source.archiveSource.graph.ownedSource==nil||
 b.scratch.archiveDisposableTerminal==nil||b.scratch.archiveDisposableTerminal.graph!=b.bindings.Graph{return fail("actual compile-only source and terminal binding")}
 p,scratch:=b.source,b.scratch
 report:=p.archiveSource.graph.ownedSource.report
 if report==nil||report.SourceReferences==nil||!report.SourceReferences.Complete||report.StartupRoots==nil||!report.StartupRoots.Complete{return fail("complete actual checked original source global/startup inventory")}
 out:=&typedIROwnedArchiveLibraryGlobalPlan{binding:b,Rows:[]typedIROwnedArchiveLibraryGlobal{},Startup:report.StartupRoots,OpaquePackageCount:len(p.StockPaths)}
 sourceRows:=map[string]typedIRArchiveDiagnosticGlobalDeclaration{}
 for _,row:=range report.SourceReferences.Globals{if row.ID==""||sourceRows[row.ID].ID!=""{return fail("unique actual physical source global identity")};sourceRows[row.ID]=row}
 slots:=map[IRSymbolID]int{}
 for _,f:=range scratch.Functions{
  if f==nil||f.InitOwner||f.Closure!=0{return fail("actual private generated library frame census")}
  if b.bindings.Graph.archiveCutObservation.seen[f.Instance]!=""{continue}
  for _,place:=range f.Places[1:]{
   if place.Kind!=IRPlaceSymbol{if place.Symbol!=0{return fail("unexpected symbol-bearing non-symbol place")};continue}
   if place.Symbol==0||int(place.Symbol)>=len(scratch.Symbols){return fail("invalid actual symbol place")}
   sym:=scratch.Symbols[place.Symbol]
   if sym.External{return fail("unresolved actual external storage place")}
   if !sym.Global{continue}
   if sym.External||sym.Kind!=IRSymbolVar||sym.Type!=place.Type||place.Parent!=0||place.Base!=0||place.Index!=0{return fail("actual direct generated global slot identity")}
   slots[place.Symbol]++
  }
  for _,block:=range f.Blocks[1:]{
   for _,i:=range block.Instrs{
    if len(i.SelectCases)!=0{return fail("unproved nested select storage operands in compile-only library")}
    if i.Symbol!=0{
     if int(i.Symbol)>=len(scratch.Symbols){return fail("invalid actual instruction symbol")}
     x:=scratch.Symbols[i.Symbol]
     if x.Kind==IRSymbolVar&&(x.Global||x.External){return fail("unproved direct symbolic global/external storage operation")}
    }
    for _,id:=range i.Places{if id==0||int(id)>=len(f.Places){return fail("invalid actual instruction place reference")}}
   }
   for _,id:=range block.Term.Inputs{if id==0||int(id)>=len(f.Values){return fail("invalid actual terminator value reference")}}
  }
 }
 if len(slots)==0{return fail("actual nonempty generated source global slot census")}
 for id,count:=range slots{
  sym:=scratch.Symbols[id];obj,ok:=sym.Object.(*types.Var)
  if !ok||obj==nil||sym.Type==0||int(sym.Type)>=len(scratch.Types)||!types.Identical(scratch.Types[sym.Type].Go,obj.Type()){return fail("actual checked original global type carrier")}
  stable:=typedIRArchiveDiagnosticGlobalID(obj);row,ok:=sourceRows[stable]
  if stable==""||!ok||row.Package!=obj.Pkg().Path()||row.Name!=obj.Name()||sym.Package==0||int(sym.Package)>=len(p.Packages){return fail("actual exact original source global row")}
  pkg:=p.SourcePackage(sym.Package)
  if pkg==nil||pkg.Type!=obj.Pkg()||pkg.Info==nil||pkg.Type.Scope().Lookup(obj.Name())!=obj{return fail("actual source package/global object")}
  if sym.Span.File==0||int(sym.Span.File)>=len(p.Files){return fail("actual physical global declaration")}
  file:=p.Files[sym.Span.File]
  if file.Path!=row.GoFile||typedIRManualDigest(file.Source)!=row.GoSHA256||row.Start<0||row.End<=row.Start||row.End>len(file.Source)||
  typedIRManualDigest(file.Source[row.Start:row.End])!=row.SHA256{return fail("actual exact source global declaration bytes")}
  var ordinal int=-1
  for j,init:=range pkg.Info.InitOrder{for _,lhs:=range init.Lhs{if lhs==obj{if ordinal!=-1{return fail("duplicate actual checker initializer for global")};ordinal=j}}}
  var startup *typedIRArchiveDiagnosticInitRoot
  if ordinal>=0{
   for _,rootPkg:=range report.StartupRoots.Packages{if rootPkg.Package!=pkg.Type.Path(){continue};for _,root:=range rootPkg.Initializers{
    if root.Index!=ordinal{continue}
    if startup!=nil{return fail("duplicate actual source startup root")}
    found:=false;for _,lhs:=range root.LHS{if lhs.Name==obj.Name(){found=true;break}}
    if !found{return fail("actual original startup assignment does not bind global")}
    copy:=root;startup=&copy
   }}
   if startup==nil{return fail("actual checked source startup assignment missing")}
  }
  out.Rows=append(out.Rows,typedIROwnedArchiveLibraryGlobal{Source:row,Symbol:id,Type:sym.Type,Startup:startup,Status:"actual_source_slot_uninitialized_compile_only_no_startup_authority",Places:count})
 }
 sort.Slice(out.Rows,func(i,j int)bool{return out.Rows[i].Source.ID<out.Rows[j].Source.ID})
 return out,nil
}
