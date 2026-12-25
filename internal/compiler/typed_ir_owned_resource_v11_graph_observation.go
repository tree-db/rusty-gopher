package compiler

// Nonemitting observation of the real ordinary instance graph under
// an exact source/ABI-checked proposed hand cut. All source startup
// roots remain in the actual graph. A partial graph may be reported
// only as partial; it is never installed as an emitter or provider plan.
import(
 "fmt"
 "errors"
 "go/ast"
 "go/types"
 "sort"
)

type typedIROwnedV11GraphObservation struct{
 program *IRProgram
 rows map[*types.Func]typedIRDiagnosticDeclaration
 seen map[IRInstanceID]string
}
type typedIROwnedV11ObservedInstance struct{
 Instance IRInstanceID `json:"instance"`
 Package string `json:"package"`
 Function string `json:"function,omitempty"`
 Declaration string `json:"declaration,omitempty"`
 DeclarationCustodyRefusal string `json:"declaration_custody_refusal,omitempty"`
 Status string `json:"status"`
 CheckedCallableReferences int `json:"checked_callable_references"`
}
type typedIROwnedV11GraphReport struct{
 Schema string `json:"schema"`
 Status string `json:"status"`
 ActualMain string `json:"actual_main"`
 StartupPackages int `json:"checked_startup_packages"`
 VariableInitializers int `json:"checked_variable_initializers"`
 ExplicitInit int `json:"checked_explicit_init_functions"`
 ProposedHandCut []string `json:"proposed_hand_cut"`
 GeneratedSelected []string `json:"selected_original_generated"`
 Instances []typedIROwnedV11ObservedInstance `json:"observed_instances"`
 Expanded int `json:"expanded_instances"`
 Failure string `json:"failure,omitempty"`
 FailureSource *IRSpan `json:"failure_source,omitempty"`
 FailureFile string `json:"failure_file,omitempty"`
 FailureGoSHA256 string `json:"failure_go_sha256,omitempty"`
 FailureLine int `json:"failure_line,omitempty"`
 FailureColumn int `json:"failure_column,omitempty"`
}

func(c *typedIROwnedV11GraphObservation) observe(q *typedIRInstanceGraph,x *typedIRInstance)(bool,error){
 fail:=func()(bool,error){return false,fmt.Errorf("different actual nonemitting archived hand-cut instance")}
 if c==nil||q==nil||q.archiveCutObservation!=c||q.selectedSourceProgram!=c.program||q.manualPlan!=nil||x==nil{return fail()}
 if x.Origin==nil{return false,nil}
 row,selected:=c.rows[x.Origin]
 if !selected{return false,nil}
 actual,ok:=q.decls[x.Origin]
 if !ok||x.Origin!=row.origin||x.Origin.Origin()!=x.Origin||x.Decl!=row.decl||
 x.Package!=actual.p||x.Decl!=actual.decl||x.Decl==nil||x.Decl.Body==nil||x.External||x.InitOwner||
 x.Manual!=nil||x.LocalResource!=nil||len(x.Args)!=0||x.Signature==nil||!types.Identical(x.Signature,x.Origin.Type()){
  return fail()
 }
 if c.seen[x.ID]!=""||row.ID==""{return fail()}
 c.seen[x.ID]=row.ID
 return true,nil
}

func typedIROwnedV11ObserveGraph(p *IRProgram,m typedIROwnedV11Manifest)(*typedIROwnedV11GraphReport,error){
 fail:=func(reason string)(*typedIROwnedV11GraphReport,error){return nil,fmt.Errorf("unproved actual archived owned graph observation: %s",reason)}
 if p==nil||p.Compiler==nil||p.archiveSource==nil||p.archiveSource.graph==nil||p.archiveSource.graph.ownedSource==nil||
 p.ownedV7==nil||!p.ownedV7.archiveSourceIntent()||p.ownedV7.program!=nil||p.manualPlan!=nil{return fail("actual source-only original registry")}
 owner,err:=typedIROwnedV11CheckedNamed(p,m.Resource.Package,m.Resource.Type);if err!=nil{return nil,err}
 child,err:=typedIROwnedV11CheckedNamed(p,m.Child.Package,m.Child.Type);if err!=nil{return nil,err}
 cut:=&typedIROwnedV11GraphObservation{program:p,rows:map[*types.Func]typedIRDiagnosticDeclaration{},seen:map[IRInstanceID]string{}}
 out:=&typedIROwnedV11GraphReport{Schema:"go2rust-owned-archive-instance-graph-observation/v1",Status:"refused",ProposedHandCut:[]string{},GeneratedSelected:[]string{},Instances:[]typedIROwnedV11ObservedInstance{}}
 all:=map[*types.Func]bool{}
 for _,spec:=range m.Adapters{
  now,row,err:=typedIROwnedV11CheckedOperation(p,owner,child,spec);if err!=nil{return nil,err}
  if row==nil||row.origin==nil||all[row.origin]||now.ID!=spec.ID{return fail("exact distinct selected source operation")}
  all[row.origin]=true
  if spec.Mode=="generated_method"{out.GeneratedSelected=append(out.GeneratedSelected,row.ID);continue}
  cut.rows[row.origin]=*row;out.ProposedHandCut=append(out.ProposedHandCut,row.ID)
 }
 if len(cut.rows)==0||len(out.GeneratedSelected)==0{return fail("explicit hand cut and generated operation roster")}
 sort.Strings(out.ProposedHandCut);sort.Strings(out.GeneratedSelected)
 order:=[]*Package{};seen:=map[*types.Package]bool{}
 var entry *types.Func
 for _,pid:=range p.InitPackages{
  pkg:=p.SourcePackage(pid)
  if pkg==nil||pkg.Type==nil||pkg.Info==nil||seen[pkg.Type]{return fail("exact actual projected source startup package order")}
  seen[pkg.Type]=true;order=append(order,pkg)
  out.StartupPackages++;out.VariableInitializers+=len(pkg.Info.InitOrder)
  for _,f:=range pkg.Files{for _,d:=range f.Decls{if fn,ok:=d.(*ast.FuncDecl);ok&&fn.Recv==nil&&fn.Name.Name=="init"{out.ExplicitInit++}}}
  if pkg.Name=="main"&&!pkg.DepOnly{
   candidate,_:=pkg.Type.Scope().Lookup("main").(*types.Func)
   if candidate==nil||entry!=nil||candidate.Pkg()!=pkg.Type||candidate.Origin()!=candidate{return fail("unique actual main source root")}
   entry=candidate
  }
 }
 if entry==nil||len(order)!=len(p.Packages)-1{return fail("complete actual source startup/main graph roots")}
 _,file,decl,err:=typedIROwnedLifecycleSourceForMainObservation(p,entry);if err!=nil{return nil,err}
 row,err:=typedIRDiagnosticDeclarationFor(p,file,decl);if err!=nil{return nil,err}
 out.ActualMain=row.ID
 q,graphErr:=buildTypedIRInstanceGraphWithArchiveCutObservation(order,[]typedIRRoot{{Func:entry}},nil,p,cut)
 if graphErr!=nil{
  out.Failure=graphErr.Error()
  var lower irLowerFailure
  if errors.As(graphErr,&lower){
   span:=lower.span;out.FailureSource=&span;out.FailureLine=lower.source.Line;out.FailureColumn=lower.source.Column
   if span.File!=0&&int(span.File)<len(p.Files){f:=p.Files[span.File];out.FailureFile=f.Path;out.FailureGoSHA256=typedIRManualDigest(f.Source)}
  }
 }else{out.Status="complete_source_graph_observation_not_execution"}
 if q==nil{return out,nil}
 out.Expanded=q.expanded
 if graphErr!=nil{out.Status="partial_source_graph_refused"}
 for j,x:=range q.Instances(){
  if x==nil||x.ID!=IRInstanceID(j+1){return fail("actual ordered observed instance roster")}
  r:=typedIROwnedV11ObservedInstance{Instance:x.ID,Status:"queued_unexpanded",CheckedCallableReferences:len(q.refs[x.ID])}
  if x.Package!=nil&&x.Package.Type!=nil{r.Package=x.Package.Type.Path()}else if x.Origin!=nil&&x.Origin.Pkg()!=nil{r.Package=x.Origin.Pkg().Path()}
  if x.Origin!=nil{r.Function=x.Origin.Name()}
  if x.Decl!=nil{
   var fid IRFileID
   for _,f:=range p.Files[1:]{for _,d:=range f.AST.Decls{if d==x.Decl{fid=f.ID;break}};if fid!=0{break}}
   if fid==0{r.DeclarationCustodyRefusal="actual source declaration file unavailable"}else{
    d,e:=typedIRDiagnosticDeclarationFor(p,fid,x.Decl)
    if e!=nil{r.DeclarationCustodyRefusal=e.Error()}else{r.Declaration=d.ID}
   }
  }
  if j<q.expanded{
   switch{
   case cut.seen[x.ID]!="":r.Status="explicit_hand_body_cut_observed";r.Declaration=cut.seen[x.ID]
   case x.External:r.Status="opaque_external_unprobed"
   case x.InitOwner:r.Status="actual_startup_references_expanded"
   default:
    if r.DeclarationCustodyRefusal!=""{r.Status="expanded_frame_source_identity_unprobed"}else{r.Status="actual_source_references_expanded"}
   }
  }else if j==q.expanded&&graphErr!=nil{r.Status="partial_failed_frame"}
  if x.External&&j>=q.expanded&&r.Status=="queued_unexpanded"{r.Status="opaque_external_unprobed"}
  out.Instances=append(out.Instances,r)
 }
 return out,nil
}

func typedIROwnedLifecycleSourceForMainObservation(p *IRProgram,fn *types.Func)(*Package,IRFileID,*ast.FuncDecl,error){
 fail:=func()(*Package,IRFileID,*ast.FuncDecl,error){return nil,0,nil,fmt.Errorf("different actual observed main declaration")}
 if p==nil||fn==nil||fn.Pkg()==nil||fn.Name()!="main"||fn.Parent()!=fn.Pkg().Scope()||fn.Pkg().Scope().Lookup("main")!=fn{return fail()}
 pkg:=p.SourcePackage(p.packageIDs[fn.Pkg()])
 if pkg==nil||pkg.Info==nil||pkg.Type!=fn.Pkg(){return fail()}
 var decl *ast.FuncDecl;var file IRFileID
 for _,f:=range pkg.Files{for _,node:=range f.Decls{
  d,ok:=node.(*ast.FuncDecl);if !ok||d.Name==nil||pkg.Info.Defs[d.Name]!=fn{continue}
  if decl!=nil||d.Recv!=nil||d.Body==nil{return fail()}
  decl=d;file=p.fileIDs[f]
 }}
 if decl==nil||file==0||int(file)>=len(p.Files){return fail()}
 return pkg,file,decl,nil
}
