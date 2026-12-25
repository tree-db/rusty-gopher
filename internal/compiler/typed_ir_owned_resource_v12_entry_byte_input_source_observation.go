package compiler

// Source-only exact byte input crossing census for the actual complete
// entry-only common graph. A fresh caller argument does not prove the
// opaque original implementation readonly or the emitted runtime ABI.
// Explicit hand responsibility, actual IR evaluation and retained bounds
// lifetime proof are still required before a scoped resource wrapper.
import(
 "fmt"
 "go/ast"
 "go/types"
 "sort"
)

type typedIROwnedV11ByteInputSourceArg struct{
 Parameter int `json:"parameter"`
 Mode string `json:"mode"`
 Maximum int `json:"maximum"`
 Kind string `json:"kind"`
 Span IRSpan `json:"source"`
 SHA256 string `json:"source_sha256"`
}
type typedIROwnedV11ByteInputSourceSite struct{
 Declaration string `json:"operation"`
 Caller string `json:"caller"`
 GoFile string `json:"go_file"`
 GoSHA256 string `json:"go_sha256"`
 Call IRSpan `json:"call"`
 CallSHA256 string `json:"call_sha256"`
 Arguments []typedIROwnedV11ByteInputSourceArg `json:"arguments"`
}
type typedIROwnedV11ByteInputSourceReport struct{
 Sites []typedIROwnedV11ByteInputSourceSite `json:"sites"`
 Unobserved []string `json:"unobserved_selected_input_operations"`
 ForwardedBounds *typedIROwnedForwardedBoundsSource `json:"forwarded_bounds,omitempty"`
}

func typedIROwnedV11ObserveByteInputs(p *IRProgram,m typedIROwnedV11Manifest,q *typedIRInstanceGraph)(*typedIROwnedV11ByteInputSourceReport,error){
 fail:=func(reason string)(*typedIROwnedV11ByteInputSourceReport,error){return nil,fmt.Errorf("unproved actual entry-only byte input source: %s",reason)}
 if p==nil||q==nil||q.selectedSourceProgram!=p||q.archiveCutObservation==nil||q.archiveCutObservation.program!=p||
 (!q.archiveCutObservation.entryOnly&&!typedIROwnedArchivedCombinedSourceScope(p,q))||q.manualPlan!=nil||q.expanded!=len(q.instances){return fail("actual complete entry-only graph observation")}
 if err:=typedIROwnedV11RecheckSourceOnly(p.ownedV7,p);err!=nil{return nil,err}
 owner,err:=typedIROwnedV11CheckedNamed(p,m.Resource.Package,m.Resource.Type);if err!=nil{return nil,err}
 child,err:=typedIROwnedV11CheckedNamed(p,m.Child.Package,m.Child.Type);if err!=nil{return nil,err}
 roster,err:=typedIROwnedV11CheckedInterfaceRoster(p,m);if err!=nil{return nil,err}
 selected:=map[*types.Func]typedIROwnedV11AdapterSpec{}
 factories:=[]*types.Func{}
 for _,spec:=range m.Adapters{
  if len(spec.ByteInputs)==0{continue}
  now,row,err:=typedIROwnedV11CheckedOperation(p,owner,child,spec);if err!=nil{return nil,err}
  if row==nil||row.origin==nil||now.ID!=spec.ID||now.ABISHA256!=spec.ABISHA256||selected[row.origin].ID!=""{return fail("actual distinct selected byte operation")}
  selected[row.origin]=spec
  if spec.Mode=="derive_interface"{factories=append(factories,row.origin)}
 }
 if len(selected)==0{return fail("explicit selected byte input roster")}
 out:=&typedIROwnedV11ByteInputSourceReport{Sites:[]typedIROwnedV11ByteInputSourceSite{},Unobserved:[]string{}}
 observed:=map[string]bool{}
 seenFrames:=map[*ast.FuncDecl]bool{}
 var helper *types.Func;ownerFormal:=-1;boundFormals:=[]int{}
 for _,x:=range q.Instances(){
  if x==nil{return fail("actual ordinary source frames")}
  if x.InitOwner{if e:=typedIROwnedArchivedCombinedSyntheticResourceSourceFence(p,q,x);e!=nil{return nil,e};continue}
  if x.External||q.archiveCutObservation.seen[x.ID]!=""{continue}
  if x.Decl==nil||x.Origin==nil||x.Package==nil||x.Package.Info==nil||x.Signature==nil||len(x.Args)!=0{return fail("actual direct nongeneric generated entry source frame")}
  if seenFrames[x.Decl]{continue};seenFrames[x.Decl]=true
  // The actual main declaration has its own root identity helper.
  var file IRFileID
  for _,f:=range x.Package.Files{for _,d:=range f.Decls{if d==x.Decl{file=p.fileIDs[f];break}};if file!=0{break}}
  if file==0||int(file)>=len(p.Files){return fail("actual generated frame physical source")}
  caller,err:=typedIRDiagnosticDeclarationFor(p,file,x.Decl);if err!=nil{return nil,err}
  info:=x.Package.Info;parents:=typedIRDiagnosticParents(p.Files[file].AST)
  climb:=func(n ast.Node)ast.Node{for{z,ok:=parents.parent[n].(*ast.ParenExpr);if !ok||z.X!=n{return n};n=z}}
  var issue error
  reject:=func(reason string)bool{issue=fmt.Errorf("unproved actual entry-only byte input source: %s",reason);return false}
  ast.Inspect(x.Decl.Body,func(n ast.Node)bool{
   if n==nil||issue!=nil{return false}
   if _,ok:=n.(*ast.FuncLit);ok{return reject("nested closure source needs actual separate frame")}
   sel,ok:=n.(*ast.SelectorExpr);if !ok{return true}
   selection:=info.Selections[sel];if selection==nil{return true}
   method,_:=selection.Obj().(*types.Func);if method==nil{return true}
   fn:=method.Origin()
   if concrete:=roster.byMethod[fn];concrete!=nil{fn=concrete}
   spec,ok:=selected[fn];if !ok{return true}
   if selection.Kind()!=types.MethodVal||len(selection.Index())!=1{return reject("actual selected direct byte-operation method value")}
   node:=climb(sel);call,ok:=parents.parent[node].(*ast.CallExpr)
   if !ok||call.Fun!=node||call.Ellipsis.IsValid(){return reject("selected byte operation not an immediate actual source call")}
   for z:=parents.parent[call];z!=nil;z=parents.parent[z]{switch z.(type){case *ast.GoStmt,*ast.DeferStmt,*ast.FuncLit:return reject("concurrent/deferred/closure byte operation")}}
   sig:=fn.Type().(*types.Signature)
   if len(call.Args)!=sig.Params().Len(){return reject("actual checked byte operation source arguments")}
   sha,e:=typedIRManualMaintenanceRegionSHA(p,file,call);if e!=nil{issue=e;return false}
   site:=typedIROwnedV11ByteInputSourceSite{spec.ID,caller.ID,caller.GoFile,caller.GoSHA256,p.Span(file,call),sha,[]typedIROwnedV11ByteInputSourceArg{}}
   forwarded:=[]int{}
   for _,input:=range spec.ByteInputs{
    if input.Parameter<0||input.Parameter>=len(call.Args){return reject("actual selected byte argument index")}
    arg:=call.Args[input.Parameter]
    kind,fresh:=typedIROwnedVisibleByteArgument(info,arg)
    if !fresh{
     if input.Mode!="retained_fresh_bound"||spec.Mode!="derive_interface"||x.Signature.Recv()!=nil{return reject("actual synchronous byte argument not fresh or canonical nil")}
     id,ok:=ast.Unparen(arg).(*ast.Ident);if !ok{return reject("actual direct forwarded byte-bound formal")}
     v,_:=info.Uses[id].(*types.Var);index:=-1
     for j:=0;j<x.Signature.Params().Len();j++{
      original:=x.Origin.Type().(*types.Signature).Params().At(j)
      if original==v&&types.Identical(original.Type(),types.NewSlice(types.Typ[types.Uint8])){index=j}
     }
     if index<0{return reject("actual retained byte argument not exact helper formal")}
     forwarded=append(forwarded,index);kind="forwarded_exact_helper_formal_candidate"
    }
    sha,e:=typedIRManualMaintenanceRegionSHA(p,file,arg);if e!=nil{issue=e;return false}
    site.Arguments=append(site.Arguments,typedIROwnedV11ByteInputSourceArg{input.Parameter,input.Mode,input.Maximum,kind,p.Span(file,arg),sha})
   }
   if len(forwarded)!=0{
    if len(forwarded)!=len(spec.ByteInputs)||len(forwarded)!=2{return reject("mixed or incomplete forwarded byte-bound formals")}
    recv,ok:=ast.Unparen(sel.X).(*ast.Ident);if !ok{return reject("actual direct forwarded owner formal")}
    v,_:=info.Uses[recv].(*types.Var);idx:=-1
    for j:=0;j<x.Signature.Params().Len();j++{
     original:=x.Origin.Type().(*types.Signature).Params().At(j)
     if original==v&&types.Identical(original.Type(),types.NewPointer(owner)){idx=j}
    }
    if idx<0{return reject("actual exact forwarded owner parameter")}
    if helper==nil{helper=x.Origin;ownerFormal=idx;boundFormals=append([]int(nil),forwarded...)}else if helper!=x.Origin||ownerFormal!=idx||boundFormals[0]!=forwarded[0]||boundFormals[1]!=forwarded[1]{return reject("different forwarded owner helper or byte lineage")}
   }
   observed[spec.ID]=true;out.Sites=append(out.Sites,site)
   return true
  })
  if issue!=nil{return nil,issue}
 }
 if helper!=nil{
  proof,err:=typedIROwnedForwardedBoundsSourceWithArchiveObservation(p,owner,helper,ownerFormal,boundFormals,factories,true)
  if err!=nil{return nil,err}
  out.ForwardedBounds=proof
 }
 for _,row:=range selected{if !observed[row.ID]{out.Unobserved=append(out.Unobserved,row.ID)}}
 sort.Strings(out.Unobserved)
 sort.Slice(out.Sites,func(i,j int)bool{a,b:=out.Sites[i],out.Sites[j];if a.GoFile!=b.GoFile{return a.GoFile<b.GoFile};return a.Call.Start<b.Call.Start})
 if err:=typedIROwnedV11RecheckSourceOnly(p.ownedV7,p);err!=nil{return nil,err}
 return out,nil
}
