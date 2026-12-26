package compiler

// Source observer for an explicitly selected owned byte-result operation.
// Actual generated frame and consumer proofs come from the final ordinary
// graph; this helper never declares omitted source bodies unreachable.
import(
 "fmt"
 "go/ast"
 "go/token"
 "go/types"
 "sort"
)

type typedIROwnedObservedByteRegion struct{
 Source IRSpan `json:"source"`
 SHA256 string `json:"sha256"`
}
type typedIROwnedObservedByteUse struct{
 Kind string `json:"kind"`
 Region typedIROwnedObservedByteRegion `json:"region"`
}
type typedIROwnedObservedByteCall struct{
 Owner string `json:"generated_source_declaration"`
 GoFile string `json:"go_file"`
 GoSHA256 string `json:"go_sha256"`
 Call typedIROwnedObservedByteRegion `json:"call"`
 Discard bool `json:"discarded_result"`
 Uses []typedIROwnedObservedByteUse `json:"uses"`
 call *ast.CallExpr
 slot *types.Var
}
type typedIROwnedObservedByteSource struct{
 Read typedIRDiagnosticDeclaration `json:"read"`
 Consumer typedIRDiagnosticDeclaration `json:"consumer"`
 ReadonlyConsumer *typedIROwnedReadonlyByteConsumerSource `json:"readonly_consumer"`
 Calls []typedIROwnedObservedByteCall `json:"calls"`
 ProjectedReadGenerated bool `json:"actual_projected_read_generated,omitempty"`
 program *IRProgram
 frames map[*ast.FuncDecl]bool
}

// frames must be exact selected original function declarations. A later
// binder must join the complete converged generated instances and their
// closures/initializer frames; arbitrary caller-selected subset is not
// authority. The exact consumer's independent readonly source/IR proof is
// also mandatory before any runtime observer-only result policy.
func typedIROwnedObservedByteResultSource(p *IRProgram,read,consumer *types.Func,frames []*ast.FuncDecl)(*typedIROwnedObservedByteSource,error){
 return typedIROwnedObservedByteResultSourceScoped(p,read,consumer,frames,nil)
}

// The only positive generated read exception is the exact source-observed
// Get promotion already selected by the complete combined graph join.
// The actual read body remains in the full source frame census and must
// contain no self-read reference; all of its effects have a separate proof.
func typedIROwnedObservedByteResultSourceScoped(p *IRProgram,read,consumer *types.Func,frames []*ast.FuncDecl,projected *typedIRArchivedProjectedGetPlan)(*typedIROwnedObservedByteSource,error){
 fail:=func(reason string)(*typedIROwnedObservedByteSource,error){return nil,fmt.Errorf("unproved actual owned-byte source observer: %s",reason)}
 if p==nil||read==nil||consumer==nil||read==consumer||read.Origin()!=read||consumer.Origin()!=consumer||len(frames)==0{return fail("exact actual source roles and generated frames")}
 byteType:=types.NewSlice(types.Typ[types.Uint8]);errType:=types.Universe.Lookup("error").Type()
 rs,_:=read.Type().(*types.Signature);cs,_:=consumer.Type().(*types.Signature)
 if rs==nil||rs.Recv()==nil||rs.Results().Len()!=2||!types.Identical(rs.Results().At(0).Type(),byteType)||!types.Identical(rs.Results().At(1).Type(),errType)||
 cs==nil||cs.Recv()!=nil||cs.Variadic()||cs.Params().Len()!=1||!types.Identical(cs.Params().At(0).Type(),byteType)||cs.Results().Len()!=1||!types.Identical(cs.Results().At(0).Type(),types.Typ[types.String]){return fail("actual selected tuple bytes/error and readonly byte-to-string consumer signatures")}
 _,rf,rd,err:=typedIROwnedLifecycleSource(p,read);if err!=nil{return nil,err}
 rr,err:=typedIRDiagnosticDeclarationFor(p,rf,rd);if err!=nil{return nil,err}
 if projected!=nil&&(projected.source!=p||projected.SourceAuthority||projected.promote==nil||projected.promote.origin!=read||projected.promote.decl!=rd||projected.Promoted!=rr.ID||projected.SourceGuard==nil||projected.SourceGuard.source!=p||projected.SourceGuard.ParentDeclaration!=rr.ID||projected.SourceGuard.OwnershipAuthority||projected.SourceGuard.bytesShape==nil||projected.SourceGuard.BytesDelegation==nil||projected.SourceGuard.BytesDelegation.ExecutionAuthority){return fail("same exact separately checked generated original bytes read")}

 _,cf,cd,err:=typedIROwnedLifecycleSource(p,consumer);if err!=nil{return nil,err}
 cr,err:=typedIRDiagnosticDeclarationFor(p,cf,cd);if err!=nil{return nil,err}
 consumerProof,err:=typedIROwnedReadonlyByteConsumerSourceFor(p,consumer);if err!=nil{return nil,err}
 if consumerProof==nil||consumerProof.origin!=consumer||consumerProof.Declaration.ID!=cr.ID||consumerProof.Declaration.GoSHA256!=cr.GoSHA256||consumerProof.Declaration.BodySHA256!=cr.BodySHA256||consumerProof.Parameter!=cs.Params().At(0){return fail("missing exact checked readonly consumer source proof")}
 out:=&typedIROwnedObservedByteSource{Read:rr,Consumer:cr,ReadonlyConsumer:consumerProof,Calls:[]typedIROwnedObservedByteCall{},ProjectedReadGenerated:projected!=nil,program:p,frames:map[*ast.FuncDecl]bool{}}
 for _,f:=range frames{
  if f==nil||f.Body==nil||f==rd&&projected==nil||out.frames[f]{return fail("unique actual generated source frame")}
  var file IRFileID;var pkg *Package
  for _,row:=range p.Files[1:]{for _,d:=range row.AST.Decls{if d==f{if file!=0{return fail("duplicate actual source frame owner")};file=row.ID;pkg=p.SourcePackage(row.Package)}}}
  if file==0||pkg==nil||pkg.Info==nil{return fail("actual selected physical frame")}
  row,err:=typedIRDiagnosticDeclarationFor(p,file,f);if err!=nil{return nil,err}
  if row.origin==nil{return fail("actual checked generated frame origin")}
  out.frames[f]=true
  info:=pkg.Info;parents:=typedIRDiagnosticParents(p.Files[file].AST)
  climb:=func(n ast.Node)ast.Node{for{q,ok:=parents.parent[n].(*ast.ParenExpr);if !ok||q.X!=n{return n};n=q}}
  safe:=func(n ast.Node)bool{
   for par:=parents.parent[n];par!=nil;par=parents.parent[par]{
    if par==f{return true}
    switch par.(type){case *ast.FuncLit,*ast.GoStmt,*ast.DeferStmt:return false}
   }
   return false
  }
  region:=func(n ast.Node)(typedIROwnedObservedByteRegion,error){
   sha,e:=typedIRManualMaintenanceRegionSHA(p,file,n);return typedIROwnedObservedByteRegion{p.Span(file,n),sha},e
  }
  calls:=map[*ast.CallExpr]bool{}
  slots:=map[*types.Var]int{}
  var issue error
  reject:=func(reason string)bool{issue=fmt.Errorf("unproved actual owned-byte source observer: %s",reason);return false}
  ast.Inspect(f.Body,func(n ast.Node)bool{
   if n==nil||issue!=nil{return false}
   if _,ok:=n.(*ast.FuncLit);ok{return reject("nested generated closure needs its own actual frame")}
   id,ok:=n.(*ast.Ident);if !ok||info.Uses[id]!=read{return true}
   if f==rd{return reject("actual generated read must not refer to itself")}
   sel,ok:=parents.parent[id].(*ast.SelectorExpr)
   if !ok||sel.Sel!=id{return reject("actual selected direct method reference")}
   selection:=info.Selections[sel]
   if selection==nil||selection.Kind()!=types.MethodVal||len(selection.Index())!=1||selection.Obj()!=read||
    !types.Identical(selection.Recv(),rs.Recv().Type()){return reject("different actual direct selected receiver method")}
   node:=climb(sel);call,ok:=parents.parent[node].(*ast.CallExpr)
   if !ok||call.Fun!=node||call.Ellipsis.IsValid()||!safe(call)||calls[call]{return reject("indirect, deferred or repeated read reference")}
   callNode:=climb(call);a,ok:=parents.parent[callNode].(*ast.AssignStmt)
   if !ok||a.Tok!=token.DEFINE||len(a.Lhs)!=2||len(a.Rhs)!=1||a.Rhs[0]!=callNode{return reject("actual read tuple fresh local assignment")}
   first,ok:=ast.Unparen(a.Lhs[0]).(*ast.Ident);second,ok2:=ast.Unparen(a.Lhs[1]).(*ast.Ident)
   if !ok||!ok2||second.Name=="_"{return reject("actual local byte/error result slots")}
   errorSlot,_:=info.Defs[second].(*types.Var)
   if errorSlot==nil||errorSlot.Pkg()!=pkg.Type||errorSlot.Parent()==nil||errorSlot.Parent()==pkg.Type.Scope()||!types.Identical(errorSlot.Type(),errType){return reject("actual fresh local error slot")}
   pin,e:=region(call);if e!=nil{issue=e;return false}
   r:=typedIROwnedObservedByteCall{Owner:row.ID,GoFile:row.GoFile,GoSHA256:row.GoSHA256,Call:pin,Discard:first.Name=="_",Uses:[]typedIROwnedObservedByteUse{},call:call}
   if !r.Discard{
    v,_:=info.Defs[first].(*types.Var)
    if v==nil||v.Pkg()!=pkg.Type||v.Parent()==nil||v.Parent()==pkg.Type.Scope()||!types.Identical(v.Type(),byteType){return reject("actual fresh local byte result")}
    if _,exists:=slots[v];exists{return reject("duplicate actual result slot")}
    r.slot=v;slots[v]=len(out.Calls)
   }
   calls[call]=true;out.Calls=append(out.Calls,r)
   return true
  })
  if issue!=nil{return nil,issue}
  ast.Inspect(f.Body,func(n ast.Node)bool{
   if n==nil||issue!=nil{return false}
   id,ok:=n.(*ast.Ident);if !ok{return true}
   v,_:=info.Uses[id].(*types.Var);index,exists:=slots[v];if !exists{return true}
   if !safe(id){return reject("asynchronous or escaping byte observation")}
   node:=climb(id);use:=parents.parent[node];kind:=""
   switch x:=use.(type){
   case *ast.BinaryExpr:
    if x.Op!=token.EQL&&x.Op!=token.NEQ{return reject("non-nil byte identity comparison")}
    other:=x.X;if other==node{other=x.Y}else if x.Y!=node{return reject("different byte nil test")}
    if !typedIROwnedLifecycleNil(info,other){return reject("non-nil byte identity observation")};kind="nil_test"
   case *ast.CallExpr:
    if len(x.Args)!=1||x.Args[0]!=node||x.Ellipsis.IsValid(){return reject("noncanonical byte observer argument")}
    fn,ok:=ast.Unparen(x.Fun).(*ast.Ident)
    if !ok||info.Uses[fn]!=consumer{return reject("unknown or indirect byte observer")}
    kind="direct_checked_readonly_consumer"
   default:return reject("observed byte result alias, capacity, indexing, mutation, retention or escape")
   }
   pin,e:=region(use);if e!=nil{issue=e;return false}
   out.Calls[index].Uses=append(out.Calls[index].Uses,typedIROwnedObservedByteUse{kind,pin})
   return true
  })
  if issue!=nil{return nil,issue}
 }
 if projected!=nil&&!out.frames[rd]{return fail("missing exact generated read in complete source frame roster")}
 if len(out.Calls)==0{return fail("no actual selected source byte-result call")}
 for _,r:=range out.Calls{if !r.Discard&&len(r.Uses)==0{return fail("unobserved nonblank byte result local")}}
 sort.Slice(out.Calls,func(i,j int)bool{a,b:=out.Calls[i],out.Calls[j];if a.GoFile!=b.GoFile{return a.GoFile<b.GoFile};return a.Call.Source.Start<b.Call.Source.Start})
 return out,nil
}
