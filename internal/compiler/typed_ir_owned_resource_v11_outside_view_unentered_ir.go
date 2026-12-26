package compiler

// Discharge only an exact outside-observer source reference in an
// actually unentered ordinary declaration. A separate final concrete
// interface/binder proof must establish dynamic type/method-set scope;
// this helper never treats syntactic absence as dispatch authority or
// grants a blanket private package/primary iterator omission.
import (
 "fmt"
 "go/types"
)

func typedIROwnedArchivedOutsideViewUnentered(p *IRProgram,b *typedIRInstanceBindings,x typedIROwnedSingleViewOutsideUse)error{
 if b==nil||b.Graph==nil||b.Graph.archiveCutObservation!=nil&&(b.Graph.archiveCutObservation.entryOnly||b.Graph.archiveCutObservation.combinedStartup!=nil){return fmt.Errorf("entry-only observation cannot discharge final outside source")}
 return typedIROwnedArchivedOutsideViewUnenteredCore(p,b,x)
}

// This exact source/instance census is only an entry diagnostic. It
// cannot assert full startup or executable unentered source scope.
func typedIROwnedArchivedOutsideViewEntryUnentered(p *IRProgram,b *typedIRInstanceBindings,x typedIROwnedSingleViewOutsideUse)error{
 if p==nil||b==nil||b.Program!=p||b.Graph==nil{return fmt.Errorf("missing actual disposable entry graph")}
 q:=b.Graph
 if q.selectedSourceProgram==nil||q.selectedSourceProgram==p||q.archiveCutObservation==nil||
 q.archiveCutObservation.program!=q.selectedSourceProgram||!q.archiveCutObservation.entryOnly||
 q.archiveCutObservation.startup!=nil||q.manualPlan!=nil||q.expanded!=len(q.instances){return fmt.Errorf("actual entry-only source graph required")}
 return typedIROwnedArchivedOutsideViewUnenteredCore(p,b,x)
}
// The combined candidate includes actual selected retained startup frames and
// dynamic receiver dictionary. This is an explicit no-entry observation of
// the complete private graph, not proof that an unentered source root can be
// omitted or that an opaque provider/hand body cannot invoke it at runtime.
func typedIROwnedArchivedOutsideViewCombinedUnentered(p *IRProgram,b *typedIRInstanceBindings,source *IRProgram,x typedIROwnedSingleViewOutsideUse)error{
 fail:=func(reason string)error{return fmt.Errorf("unproved actual combined outside-observer source disposition: %s",reason)}
 if !typedIROwnedArchivedCombinedIRScope(p,b,source)||source==nil||x.origin==nil{return fail("exact combined source/IR credential")}
 planner:=typedIROwnedArchivedCombinedIRPlanner(p,b,source)
 if planner==nil||planner.program!=p{return fail("actual complete bound dynamic method dictionary")}
 origin:=x.origin
 same:=func(fn *types.Func)bool{return fn!=nil&&(fn==origin||fn.Origin()==origin)}
 // Independently inspect every concrete method in the actual final
 // dictionary and every bound method selection. A same-shaped alternate
 // implementation or a demand-only method may not be labelled unentered.
 for _,dynamic:=range planner.dynamic{
  if dynamic==nil||dynamic.Go==nil||dynamic.ID==0{return fail("different actual concrete dictionary roster")}
  for _,method:=range dynamic.Methods{
   if method.Method==nil||method.Selection==nil||method.Selection.Obj()!=method.Method{return fail("different actual checked concrete method binding")}
   if same(method.Method){return fail("outside source concrete method is in actual dynamic dictionary")}
  }
 }
 for selected,id:=range planner.methodSymbols{
  if selected==nil||id==0||int(id)>=len(p.Symbols){return fail("different actual bound method symbol")}
  fn,ok:=selected.Obj().(*types.Func);if !ok||fn==nil{return fail("different actual selected method function")}
  symOrigin,_:=p.Symbols[id].Object.(*types.Func)
  if symOrigin==nil||symOrigin.Origin()!=fn.Origin(){return fail("different actual bound method source identity")}
  if same(fn)||same(symOrigin){return fail("outside source concrete method is actually bound")}
 }
 // The retained region/graph/IR/closure census includes every actual
 // selected init frame; no special startup exemption for outside references.
 return typedIROwnedArchivedOutsideViewUnenteredCore(p,b,x)
}
func typedIROwnedArchivedOutsideViewUnenteredCore(p *IRProgram,b *typedIRInstanceBindings,x typedIROwnedSingleViewOutsideUse)error{
 fail:=func(reason string)error{return fmt.Errorf("unproved actual outside-observer source disposition: %s",reason)}
 if p==nil||b==nil||b.Program!=p||b.Graph==nil||x.origin==nil||x.node==nil||
 x.Kind!="outside_observer_declaration"||!typedIRManualCanonicalDigest(x.GoSHA256)||!typedIRManualCanonicalDigest(x.SHA256){
  return fail("exact ordinary source declaration; unknown startup/closure remains unresolved")
 }
 origin:=x.origin
 pkg,fid,decl,e:=typedIROwnedLifecycleSource(p,origin);if e!=nil{return e}
 if pkg==nil||pkg.Info==nil||fid==0||int(fid)>=len(p.Files)||decl==nil||decl.Body==nil||origin.Origin()!=origin{
  return fail("actual checked source declaration")
 }
 row,e:=typedIRDiagnosticDeclarationFor(p,fid,decl);if e!=nil{return e}
 file:=p.Files[fid]
 if row.origin!=origin||row.ID!=x.Declaration||file.Path!=x.GoFile||typedIRManualDigest(file.Source)!=x.GoSHA256||
 p.SpanNode(x.node)!=x.Span||x.Span.File!=fid{return fail("exact actual outside source extent")}
 digest,e:=typedIRManualMaintenanceRegionSHA(p,fid,x.node);if e!=nil{return e}
 extent:=p.SpanNode(decl)
 if digest!=x.SHA256||extent.File!=fid||x.Span.Start<extent.Start||x.Span.End>extent.End{return fail("actual outside source physical span")}
 // The actual final common graph and references are inspected after
 // dynamic roots/materialized instances are fixed; not the separate
 // diagnostic-only entry graph. Final binder must authenticate this
 // same b.Graph and its dynamic concrete receiver inventory.
 same:=func(fn *types.Func)bool{return fn!=nil&&(fn==origin||fn.Origin()==origin)}
 for _,inst:=range b.Graph.Instances(){
  if inst==nil{return fail("different actual final instance roster")}
  if same(inst.Origin)||inst.Decl==decl{return fail("outside source declaration is actually entered")}
  for _,ref:=range b.Graph.refs[inst.ID]{
   if same(ref.Origin){return fail("outside source declaration has actual callable reference")}
  }
 }
 for _,f:=range p.Functions{
  if f==nil{continue}
  if f.Decl==decl||f.Body==decl.Body{return fail("outside source body materialized")}
  if f.File==fid&&f.Body!=nil{
   span:=p.SpanNode(f.Body)
   if span.File==fid&&span.Start>=extent.Start&&span.End<=extent.End{return fail("outside source synthetic closure/body materialized")}
  }
  symOrigin:=func(id IRSymbolID)(bool,error){
   if id==0{return false,nil}
   if int(id)>=len(p.Symbols){return false,fmt.Errorf("invalid final source symbol")}
   fn,_:=p.Symbols[id].Object.(*types.Func)
   return same(fn),nil
  }
  if yes,e:=symOrigin(f.Symbol);e!=nil{return e}else if yes{return fail("outside source callable symbol materialized")}
  if len(f.Blocks)==0{continue}
  for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
   if yes,e:=symOrigin(i.Symbol);e!=nil{return e}else if yes{return fail("outside source actual final IR callable symbol")}
   if i.Instance!=0{
    inst:=b.Graph.Instance(i.Instance)
    if inst==nil{return fail("invalid actual final IR call instance")}
    if same(inst.Origin){return fail("outside source actual final IR call instance")}
   }
  }}
 }
 return nil
}
