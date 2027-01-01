package compiler

// Checked immutable two-live-out capture transaction. The existing skip
// owner stays unchanged; this later owner may consume only its exactly
// installed asset, with exact source/physical proof rejoined at use.
import (
 "fmt"
 "go/ast"
 "go/token"
 "reflect"
 "strings"
)

type typedIRByteCaptureContact struct {
 proof *typedIRByteCaptureProof
 helperName,helper string
 markerOrder []IRSymbolID
 used bool
 prefix,oldTerm string
 recorded bool
 path string
 start,end int
 bodyDigest string
}
type typedIRByteCaptureEmission struct {
 p *IRProgram
 q *typedIRInterfacePlanner
 owner *IRFunction
 priorSkip *typedIRByteSkipEmission
 priorPrintf *typedIRDirectUnsignedPrintfEmission
 contacts []*typedIRByteCaptureContact
 predecessors map[string]string
}
func typedIRByteCaptureRender(p *typedIRByteCaptureProof,name string)(string,[]IRSymbolID,bool){
 if p==nil||p.typedIRByteSkipProof==nil||p.frame==nil||p.emissionAuthority||
  name!=fmt.Sprintf("checked_byte_capture_s%d_i%d_b%d",p.frame.Symbol,p.frame.Instance,p.preheader)||len(p.atoms)!=1||p.capture==p.index{return "",nil,false}
 markerNames:=map[IRSymbolID]string{};var order []IRSymbolID;var params []string
 var tests []string
 for _,a:=range []typedIRByteSkipAtom{p.atoms[0],p.marker}{
  var rhs string
  if a.formal==0{
   if a.literal<0||a.literal>255{return "",nil,false};rhs=fmt.Sprintf("%du8",a.literal)
  }else{
   rhs=markerNames[a.formal]
   if rhs==""{rhs=fmt.Sprintf("marker_%d",len(order));markerNames[a.formal]=rhs;order=append(order,a.formal);params=append(params,rhs+": u8")}
  }
  tests=append(tests,rhs)
 }
 var b strings.Builder
 fmt.Fprintf(&b,"\npub(crate) fn %s(view: &Slice<u8>, start: i64, prior: i64",name)
 for _,a:=range params{fmt.Fprintf(&b,", %s",a)}
 b.WriteString(") -> Option<(i64, i64)> {\n")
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
 b.WriteString("    let mut captured = prior;\n")
 fmt.Fprintf(&b,"    while index < data.len() && data[index] != %s {\n        if captured == 0 && data[index] == %s { captured = index as i64; }\n        index += 1;\n    }\n",tests[0],tests[1])
 b.WriteString("    Some((index as i64, captured))\n}\n")
 return b.String(),order,true
}
// Independently ask the existing caller-relay source/frame predicate with
// this candidate removed. Capture only owns its actual loop frame; a
// possible prior relay in that same frame vetoes capture, not the reverse.
// The reciprocal caller guard is frame-local, so other frames retain
// their existing relay proof and emitted row transaction.
func typedIRByteCaptureOtherOwnerFree(e irRustEmitter,f *IRFunction)bool{
 if !typedIRByteSkipOwnerFree(e,f)||e.p==nil||f==nil||e.p.Function(f.Symbol)!=f{return false}
 local:=e;local.fn=f;local.byteCapture=nil
 _,_,priorRelay:=typedIRCallerStringRelayFrame(local)
 return !priorRelay
}
// The ordinary scope rejects field/range demands; require the exact same
// preflight as the earlier independently checked skip owner.
func prepareTypedIRByteCaptureEmission(e irRustEmitter)*typedIRByteCaptureEmission{
 if e.fn!=nil||e.p==nil||e.interfaces==nil||!e.plainScalarEnabled||!typedIRPlainScalarCommand(e)||e.byteRegion!=nil||len(e.p.Functions)>512{return nil}
 type candidate struct{f *IRFunction;loop *ast.ForStmt}
 var candidates []candidate
 for _,f:=range e.p.Functions{
  if f==nil||f.Body==nil||f.Receiver!=0||f.Closure!=0{continue}
  ast.Inspect(f.Body,func(n ast.Node)bool{
   x,ok:=n.(*ast.ForStmt)
   if !ok||x.Init!=nil||x.Post!=nil||x.Cond==nil||x.Body==nil||len(x.Body.List)!=2{return true}
   _,qok:=x.Body.List[0].(*ast.IfStmt);inc,iok:=x.Body.List[1].(*ast.IncDecStmt)
   c,cok:=ast.Unparen(x.Cond).(*ast.BinaryExpr)
   if qok&&iok&&inc.Tok==token.INC&&cok&&c.Op==token.LAND{candidates=append(candidates,candidate{f,x})}
   return true
  })
  if len(candidates)>8{return nil}
 }
 if len(candidates)==0||!typedIRByteRegionScope(e.p,e.interfaces){return nil}
 before,ok:=typedIRByteSkipMemoryScope(e);if !ok{return nil}
 r:=&typedIRByteCaptureEmission{p:e.p,q:e.interfaces,priorSkip:e.byteSkip,priorPrintf:e.directUnsignedPrintf,predecessors:before}
 for _,c:=range candidates{
  if !typedIRByteCaptureOtherOwnerFree(e,c.f){continue}
  local:=typedIRByteSkipLocalOwner(e,c.f)
  x,_:=typedIRByteCaptureProofFor(local,c.loop);if x==nil{continue}
  if len(r.contacts)>=2{return nil}
  if r.owner==nil{r.owner=c.f}
  if r.owner!=c.f{return nil}
  name:=fmt.Sprintf("checked_byte_capture_s%d_i%d_b%d",x.frame.Symbol,x.frame.Instance,x.preheader)
  helper,order,ok:=typedIRByteCaptureRender(x,name);if !ok{return nil}
  r.contacts=append(r.contacts,&typedIRByteCaptureContact{proof:x,helperName:name,helper:helper,markerOrder:order})
 }
 if len(r.contacts)==0||!r.disjoint(){return nil}
 return r
}
// A nominally prepared stock Printf plan is not a source demand. The
// whole local-source proof excludes stock imports/actions; explicit
// reciprocal frame veto and no used Printf contact are still required.
func(r *typedIRByteCaptureEmission) printfUnused(e irRustEmitter)bool{
 return e.directUnsignedPrintf==r.priorPrintf&&(r.priorPrintf==nil||len(r.priorPrintf.used)==0)
}
func(r *typedIRByteCaptureEmission) disjoint()bool{
 if r==nil||r.owner==nil||len(r.contacts)<1||len(r.contacts)>2{return false}
 seen:=map[IRBlockID]bool{}
 add:=func(p *typedIRByteSkipProof)bool{
  if p==nil||p.frame!=r.owner||p.preheader==0||p.done==0{return false}
  for _,id:=range append(append([]IRBlockID(nil),p.region...),p.preheader,p.done){if id==0||seen[id]{return false};seen[id]=true}
  return true
 }
 if r.priorSkip!=nil&&!add(r.priorSkip.proof){return false}
 var first *typedIRByteCaptureProof
 for _,c:=range r.contacts{
  if c==nil||c.proof==nil||!add(c.proof.typedIRByteSkipProof){return false}
  p:=c.proof
  if first==nil{first=p}else if first.index!=p.index||first.data!=p.data||first.capture==p.capture{return false}
 }
 return true
}
func(r *typedIRByteCaptureEmission) term(e irRustEmitter,f *IRFunction,b IRBlockID,t IRTerminator,old string)(string,error){
 if r==nil||f!=r.owner{return old,nil}
 var c *typedIRByteCaptureContact
 for _,x:=range r.contacts{if x.proof.preheader==b{if c!=nil{return "",fmt.Errorf("duplicate actual capture preheader")};c=x}}
 if c==nil{return old,nil}
 p:=c.proof
 if c.used{return "",fmt.Errorf("duplicate actual checked byte capture dispatch")}
 if e.p!=r.p||e.interfaces!=r.q||e.fn!=f||e.byteCapture!=r||e.byteSkip!=r.priorSkip||!r.printfUnused(e)||!r.disjoint()||
  !typedIRByteCaptureOtherOwnerFree(e,f)||!p.recheck(e)||t.Kind!=IRJump||len(t.Targets)!=1||t.Targets[0]!=p.header||
  old!=fmt.Sprintf("pc = %d;\n",p.header){return old,nil}
 helper,order,ok:=typedIRByteCaptureRender(p,c.helperName)
 if !ok||helper!=c.helper||!reflect.DeepEqual(order,c.markerOrder){return old,nil}
 load:=func(id IRPlaceID,s IRSymbolID)(string,bool){x,err:=e.load(id);return x,err==nil&&x==e.local(s)+".clone()"}
 start,ok:=load(p.indexPlace,p.index);if !ok{return old,nil}
 view,ok:=load(p.dataPlace,p.data);if !ok{return old,nil}
 prior,ok:=load(p.capturePlace,p.capture);if !ok{return old,nil}
 var actual []string
 for _,id:=range order{v,ok:=load(p.markerPlaces[id],id);if !ok{return old,nil};actual=append(actual,v)}
 captureStore,err:=e.store(p.captureStore,"rg_capture_value")
 if err!=nil||captureStore!=e.local(p.capture)+" = rg_capture_value;\n"{return old,nil}
 indexStore,err:=e.store(p.indexStore,"rg_capture_end")
 if err!=nil||indexStore!=e.local(p.index)+" = rg_capture_end;\n"{return old,nil}
 var z strings.Builder
 fmt.Fprintf(&z,"let rg_capture_start = %s;\nlet rg_capture_view = %s;\n",start,view)
 z.WriteString("if rg_capture_start >= 0 && rg_capture_start < rg_capture_view.len() {\n")
 fmt.Fprintf(&z,"let rg_capture_prior = %s;\n",prior)
 for j,x:=range actual{fmt.Fprintf(&z,"let rg_capture_marker_%d = %s;\n",j,x)}
 fmt.Fprintf(&z,"if let Some((rg_capture_end, rg_capture_value)) = crate::go_memory::%s(&rg_capture_view, rg_capture_start, rg_capture_prior",c.helperName)
 for j:=range actual{fmt.Fprintf(&z,", rg_capture_marker_%d",j)}
 fmt.Fprintf(&z,") {\n%s%spc = %d;\ncontinue;\n}\n}\n",captureStore,indexStore,p.done)
 prefix:=z.String()
 if prefix==""||strings.Contains(old,c.helperName){return old,nil}
 c.used=true;c.prefix=prefix;c.oldTerm=old
 return prefix+old,nil
}
func(r *typedIRByteCaptureEmission) recordBody(f *IRFunction,path string,start int,body string)error{
 if r==nil||f!=r.owner{return nil}
 for _,c:=range r.contacts{
  if !c.used{continue}
  if c.recorded||path==""||start<0||c.prefix==""||strings.Count(body,c.prefix+c.oldTerm)!=1||
   strings.Count(body,"crate::go_memory::"+c.helperName+"(")!=1{return fmt.Errorf("different actual emitted capture body")}
 }
 for _,c:=range r.contacts{
  if !c.used{continue}
  c.recorded=true;c.path=path;c.start=start;c.end=start+len(body);c.bodyDigest=typedIRManualDigest([]byte(body))
 }
 return nil
}
func(r *typedIRByteCaptureEmission) finish(e irRustEmitter,out map[string][]byte)error{
 if r==nil{return nil}
 var used []*typedIRByteCaptureContact
 for _,c:=range r.contacts{if c.used{used=append(used,c)}}
 if len(used)==0{return nil}
 if e.p!=r.p||e.interfaces!=r.q||e.byteCapture!=r||e.byteSkip!=r.priorSkip||!r.printfUnused(e)||!r.disjoint()||!typedIRByteCaptureOtherOwnerFree(e,r.owner){return fmt.Errorf("different actual used capture transaction")}
 local:=typedIRByteSkipLocalOwner(e,r.owner)
 for _,c:=range used{
  if !c.recorded||c.prefix==""||c.helperName==""||c.helper==""||!c.proof.recheck(local){return fmt.Errorf("stale actual used capture source/physical proof")}
  helper,order,ok:=typedIRByteCaptureRender(c.proof,c.helperName)
  if !ok||helper!=c.helper||!reflect.DeepEqual(order,c.markerOrder){return fmt.Errorf("different fresh used capture helper")}
  body:=out[c.path]
  if c.start<0||c.end<=c.start||c.end>len(body)||typedIRManualDigest(body[c.start:c.end])!=c.bodyDigest||
   strings.Count(string(body[c.start:c.end]),c.prefix+c.oldTerm)!=1||
   strings.Count(string(body[c.start:c.end]),"crate::go_memory::"+c.helperName+"(")!=1{return fmt.Errorf("different final actual capture body contact")}
 }
 old:=string(out["src/go_memory.rs"]);next:=""
 if r.priorSkip!=nil&&r.priorSkip.used{
  s:=r.priorSkip
  if !s.recorded||s.helper==""||s.p!=r.p||s.q!=r.q{return fmt.Errorf("different actual prior used skip owner")}
  for base,extended:=range r.predecessors{
   fresh,ok:=typedIRByteRegionExtendMemory(base)
   if !ok||fresh!=extended{return fmt.Errorf("changed exact capture predecessor")}
   if old==extended+s.helper{if next!=""{return fmt.Errorf("ambiguous actual prior used skip asset")};next=old}
  }
 }else{
  extended,ok:=r.predecessors[old]
  fresh,fok:=typedIRByteRegionExtendMemory(old)
  if ok&&fok&&fresh==extended{next=extended}
 }
 if next==""{return fmt.Errorf("different final capture runtime predecessor")}
 for _,c:=range used{
  if strings.Contains(next,c.helperName){return fmt.Errorf("duplicate final capture helper")}
  next+=c.helper
 }
 out["src/go_memory.rs"]=[]byte(next)
 return nil
}
