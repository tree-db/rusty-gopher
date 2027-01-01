package compiler

// Conditional product draft. Requires actual checked-source/IR proof gate,
// then separately reviewed direct activation and native/Go-free parity.
// No new source names, startup permission, or borrowed-reference ABI.
import (
 "fmt"
 "go/ast"
 "go/token"
 "reflect"
 "strings"
)

type typedIRByteSkipEmission struct {
 p *IRProgram
 q *typedIRInterfacePlanner
 owner *IRFunction
 proof *typedIRByteSkipProof
 helperName,helper string
 markerOrder []IRSymbolID
 predecessors map[string]string
 used bool
 prefix,oldTerm string
 recorded bool
 path string
 start,end int
 bodyDigest string
}
func typedIRByteSkipMemoryScope(e irRustEmitter)(map[string]string,bool){
 if e.p==nil||e.interfaces==nil||e.byteRegion!=nil||e.immediateSliceReads==nil||e.immediateSliceReads.program!=e.p{return nil,false}
 // First measured memory scope: actual raw or immediate value read only.
 // A nonnil ordinary Identity/projected plan is NOT itself a demand.
 // Conservatively decline genuine field projections and range syntax
 // anywhere in the selected source graph; preserve those earlier owners.
 for _,f:=range e.p.Functions{
  if f==nil{return nil,false}
  for _,pl:=range f.Places[1:]{if pl.Kind==IRPlaceField{return nil,false}}
 }
 for _,f:=range e.p.Files[1:]{
  if f.AST==nil{return nil,false}
  rangeSeen:=false
  ast.Inspect(f.AST,func(n ast.Node)bool{if _,ok:=n.(*ast.RangeStmt);ok{rangeSeen=true;return false};return true})
  if rangeSeen{return nil,false}
 }
 direct,ok:=typedIRImmediateSliceReadRuntime(genericMemoryRuntime)
 if !ok||direct!=e.immediateSliceReads.runtime{return nil,false}
 known:=map[string]string{}
 for _,old:=range []string{genericMemoryRuntime,direct}{
  next,ok:=typedIRByteRegionExtendMemory(old);if !ok||next==old{return nil,false}
  if _,duplicate:=known[old];duplicate{return nil,false}
  known[old]=next
 }
 return known,true
}
func typedIRByteSkipOwnerFree(e irRustEmitter,f *IRFunction)bool{
 if f==nil||e.byteRegion!=nil||e.ordinaryRegion||e.sharedPointers!=nil||
  e.readableLocals||e.localTemplate!=nil||e.recoverPlan!=nil||e.fmtRecovery!=nil||
  e.archiveLibrary!=nil||e.archiveRunnable!=nil||e.ordinaryResource!=nil||
  e.privateAppend!=nil||e.privateAppendPhases!=nil||e.recursiveSlices!=nil||e.recursiveCallables!=nil||
  e.frozenArrays!=nil||e.sharedScalarArrays!=nil||e.complexScalars||e.negativeShift!=nil{return false}
 if e.readonlyPointerFormals!=nil&&len(e.readonlyPointerFormals.frames[f])!=0{return false}
 if e.privatePointerLocals!=nil&&len(e.privatePointerLocals.frames[f])!=0{return false}
 if e.privateCallableLocals!=nil&&len(e.privateCallableLocals.frames[f])!=0{return false}
 return true
}
func typedIRByteSkipLocalOwner(e irRustEmitter,f *IRFunction)irRustEmitter{
 e.fn=f
 e.plainScalarSlots=prepareTypedIRPlainScalarSlots(e)
 e.plainByteHeaderSlots=prepareTypedIRPlainByteHeaderSlots(e)
 return e
}
func typedIRByteSkipRender(p *typedIRByteSkipProof,name string)(string,[]IRSymbolID,bool){
 if p==nil||p.frame==nil||p.emissionAuthority||name!=fmt.Sprintf("checked_byte_skip_s%d_i%d",p.frame.Symbol,p.frame.Instance)||len(p.atoms)<1||len(p.atoms)>4{return "",nil,false}
 markerNames:=map[IRSymbolID]string{};var order []IRSymbolID;var params []string;var comparisons []string
 for _,a:=range p.atoms{
  var rhs string
  if a.formal==0{
   if a.literal<0||a.literal>255{return "",nil,false};rhs=fmt.Sprintf("%du8",a.literal)
  }else{
   rhs=markerNames[a.formal]
   if rhs==""{
    rhs=fmt.Sprintf("marker_%d",len(order));markerNames[a.formal]=rhs;order=append(order,a.formal);params=append(params,rhs+": u8")
   }
  }
  // Preserve the ordered checked source comparisons. Do not algebraically
  // reorder or replace the dynamic marker with a fixture constant.
  comparisons=append(comparisons,"data[index] != "+rhs)
 }
 var b strings.Builder
 fmt.Fprintf(&b,"\npub(crate) fn %s(view: &Slice<u8>, start: i64",name)
 for _,a:=range params{fmt.Fprintf(&b,", %s",a)}
 b.WriteString(") -> Option<i64> {\n")
 b.WriteString("    let mut index = usize::try_from(start).ok()?;\n")
 b.WriteString("    if view.len > view.cap || i64::try_from(view.len).is_err() || i64::try_from(view.cap).is_err() || i64::try_from(view.offset).is_err() || index >= view.len { return None; }\n")
 b.WriteString("    let end = view.offset.checked_add(view.len)?;\n")
 b.WriteString("    let cap = view.offset.checked_add(view.cap)?;\n")
 b.WriteString("    if i64::try_from(cap).is_err() { return None; }\n")
 b.WriteString("    let slot = view.backing.as_ref()?.checked_byte_region_vec_slot()?;\n")
 b.WriteString("    let cell = slot.location.checked_byte_region_root()?;\n")
 b.WriteString("    let lease = cell.try_borrow().ok()?;\n")
 b.WriteString("    if i64::try_from(lease.len()).is_err() || cap > lease.len() { return None; }\n")
 b.WriteString("    let data = &lease[view.offset..end];\n")
 fmt.Fprintf(&b,"    while index < data.len() && %s { index += 1; }\n",strings.Join(comparisons," && "))
 b.WriteString("    Some(index as i64)\n}\n")
 return b.String(),order,true
}
func prepareTypedIRByteSkipEmission(e irRustEmitter)*typedIRByteSkipEmission{
 if e.fn!=nil||e.p==nil||e.interfaces==nil||!e.plainScalarEnabled||
  !typedIRPlainScalarCommand(e)||e.byteRegion!=nil||len(e.p.Functions)>512{return nil}
 // Cheap checked-source census before expensive actual source rejoin.
 type candidate struct{ f *IRFunction;loop *ast.ForStmt }
 var candidates []candidate
 for _,f:=range e.p.Functions{
  if f==nil||f.Body==nil||f.Receiver!=0||f.Closure!=0{continue}
  ast.Inspect(f.Body,func(n ast.Node)bool{
   x,ok:=n.(*ast.ForStmt)
   if !ok||x.Init!=nil||x.Post!=nil||x.Cond==nil||x.Body==nil||len(x.Body.List)!=1{return true}
   inc,ok:=x.Body.List[0].(*ast.IncDecStmt);c,cok:=ast.Unparen(x.Cond).(*ast.BinaryExpr)
   if ok&&inc.Tok==token.INC&&cok&&c.Op==token.LAND{candidates=append(candidates,candidate{f,x})}
   return true
  })
  if len(candidates)>8{return nil}
 }
 if len(candidates)==0{return nil}
 if !typedIRByteRegionScope(e.p,e.interfaces){return nil}
 before,ok:=typedIRByteSkipMemoryScope(e);if !ok{return nil}
 var proof *typedIRByteSkipProof
 for _,c:=range candidates{
  if !typedIRByteSkipOwnerFree(e,c.f){continue}
  local:=typedIRByteSkipLocalOwner(e,c.f)
  x,_:=typedIRByteSkipProofFor(local,c.loop)
  if x==nil{continue}
  if proof!=nil{return nil} // one selected natural region per command
  proof=x
 }
 if proof==nil{return nil}
 name:=fmt.Sprintf("checked_byte_skip_s%d_i%d",proof.frame.Symbol,proof.frame.Instance)
 helper,order,ok:=typedIRByteSkipRender(proof,name);if !ok{return nil}
 return &typedIRByteSkipEmission{p:e.p,q:e.interfaces,owner:proof.frame,proof:proof,helperName:name,helper:helper,markerOrder:order,predecessors:before}
}
func(r *typedIRByteSkipEmission) term(e irRustEmitter,f *IRFunction,b IRBlockID,t IRTerminator,old string)(string,error){
 if r==nil||f!=r.owner||b!=r.proof.preheader{return old,nil}
 if r.used{return "",fmt.Errorf("duplicate actual checked byte skip dispatch")}
 if e.p!=r.p||e.interfaces!=r.q||e.fn!=f||!typedIRByteSkipOwnerFree(e,f)||
  !r.proof.recheck(e)||t.Kind!=IRJump||len(t.Targets)!=1||t.Targets[0]!=r.proof.header||
  old!=fmt.Sprintf("pc = %d;\n",r.proof.header){return old,nil}
 helper,order,ok:=typedIRByteSkipRender(r.proof,r.helperName)
 if !ok||helper!=r.helper||!reflect.DeepEqual(order,r.markerOrder){return old,nil}
 // Use the same proved scalar/header carriers at this actual preheader.
 // They are direct values: copying the descriptor increments Rc only and
 // copying integer/byte formals cannot access backing or call Go code.
 load:=func(id IRPlaceID,s IRSymbolID)(string,bool){
  x,err:=e.load(id)
  return x,err==nil&&x==e.local(s)+".clone()"
 }
 start,ok:=load(r.proof.indexPlace,r.proof.index);if !ok{return old,nil}
 view,ok:=load(r.proof.dataPlace,r.proof.data);if !ok{return old,nil}
 var actual []string
 for _,id:=range order{
  v,ok:=load(r.proof.markerPlaces[id],id);if !ok{return old,nil};actual=append(actual,v)
 }
 body:=r.proof.blocks[r.proof.body]
 if len(body.Instrs)!=4{return old,nil}
 final:=body.Instrs[3]
 if final.Op!=IRStore||len(final.Places)!=1||len(final.Inputs)!=1{return old,nil}
 store,err:=e.store(final.Places[0],"rg_skip_end")
 if err!=nil||store!=e.local(r.proof.index)+" = rg_skip_end;\n"{return old,nil}
 var z strings.Builder
 fmt.Fprintf(&z,"let rg_skip_start = %s;\nlet rg_skip_view = %s;\n",start,view)
 z.WriteString("if rg_skip_start >= 0 && rg_skip_start < rg_skip_view.len() {\n")
 for j,x:=range actual{fmt.Fprintf(&z,"let rg_skip_marker_%d = %s;\n",j,x)}
 fmt.Fprintf(&z,"if let Some(rg_skip_end) = crate::go_memory::%s(&rg_skip_view, rg_skip_start",r.helperName)
 for j:=range actual{fmt.Fprintf(&z,", rg_skip_marker_%d",j)}
 fmt.Fprintf(&z,") {\n%spc = %d;\ncontinue;\n}\n}\n",store,r.proof.done)
 prefix:=z.String()
 if prefix==""||strings.Contains(old,r.helperName){return old,nil}
 r.used=true;r.prefix=prefix;r.oldTerm=old
 return prefix+old,nil
}
func(r *typedIRByteSkipEmission) recordBody(f *IRFunction,path string,start int,body string)error{
 if r==nil||f!=r.owner||!r.used{return nil}
 if r.recorded||path==""||start<0||r.prefix==""||strings.Count(body,r.prefix+r.oldTerm)!=1||
  strings.Count(body,"crate::go_memory::"+r.helperName+"(")!=1{return fmt.Errorf("different actual emitted byte skip body")}
 r.recorded=true;r.path=path;r.start=start;r.end=start+len(body);r.bodyDigest=typedIRManualDigest([]byte(body))
 return nil
}
func(r *typedIRByteSkipEmission) finish(e irRustEmitter,out map[string][]byte)error{
 if r==nil||!r.used{return nil}
 if r.p!=e.p||r.q!=e.interfaces||r.owner==nil||!r.recorded||r.prefix==""||r.helperName==""||r.helper==""||
  !typedIRByteSkipOwnerFree(e,r.owner){return fmt.Errorf("different actual used byte skip transaction")}
 local:=typedIRByteSkipLocalOwner(e,r.owner)
 if !r.proof.recheck(local){return fmt.Errorf("stale actual used byte skip source/physical proof")}
 body:=out[r.path]
 if r.start<0||r.end<=r.start||r.end>len(body)||typedIRManualDigest(body[r.start:r.end])!=r.bodyDigest||
  strings.Count(string(body[r.start:r.end]),r.prefix+r.oldTerm)!=1{return fmt.Errorf("different final actual byte skip body contact")}
 // Earlier demand owners still run exactly as before. Only these two
 // exact preflighted prior assets can receive the private extension.
 old:=string(out["src/go_memory.rs"]);next,ok:=r.predecessors[old]
 if !ok||strings.Contains(old,r.helperName){return fmt.Errorf("different final byte skip runtime predecessor")}
 fresh,ok:=typedIRByteRegionExtendMemory(old)
 if !ok||fresh!=next{return fmt.Errorf("changed exact private byte skip runtime extension")}
 out["src/go_memory.rs"]=[]byte(next+r.helper)
 return nil
}
