package compiler

// Private checked source/IR proof. This record alone grants no emission or runtime authority.
import (
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "reflect"
 "sort"
)

type typedIRByteCaptureShape struct {
 typedIRByteSkipShape
 capture IRSymbolID
 captureIf *ast.IfStmt
 captureCond,captureZero *ast.BinaryExpr
 captureAssign *ast.AssignStmt
 marker typedIRByteSkipAtom
}
type typedIRByteCaptureProof struct {
 *typedIRByteSkipProof
 capture IRSymbolID
 captureIf *ast.IfStmt
 captureCond,captureZero *ast.BinaryExpr
 captureAssign *ast.AssignStmt
 marker typedIRByteSkipAtom
 capturePlace,captureStore,indexStore IRPlaceID
}

func typedIRByteCaptureShapeFor(e irRustEmitter,loop *ast.ForStmt)*typedIRByteCaptureShape{
 p,q,f:=e.p,e.interfaces,e.fn
 typedIRByteSkipNeed(p!=nil&&q!=nil&&f!=nil&&p.Function(f.Symbol)==f&&f.Decl!=nil&&f.Decl.Body==f.Body&&
  f.Receiver==0&&f.Decl.Recv==nil&&!f.InitOwner&&f.Closure==0&&f.RangeDeferOwner==0&&
  f.ManualAdapter==0&&f.localResource==nil&&len(f.Captures)==0&&len(f.CapturedCells)==0&&
  f.File!=0&&int(f.File)<len(p.Files),"outside actual ordinary skip frame")
 src,inst,roots:=typedIRMethodSiteSourceRoots(q.familyBindings,f)
 typedIRByteSkipNeed(src!=nil&&src.Info!=nil&&inst!=nil&&inst.ID==f.Instance&&!inst.External&&inst.Origin!=nil&&inst.Decl==f.Decl&&
  inst.Signature!=nil&&len(inst.Args)==0&&len(roots)==1&&roots[0]==f.Body&&p.SourcePackage(f.Package)==src&&
  p.Symbols[f.Symbol].Object==inst.Origin&&q.familyBindings.functions[f.Instance]==f.Symbol&&src.Info.Defs[f.Decl.Name]==inst.Origin&&
  inst.Origin.Origin()==inst.Origin&&types.Identical(typedIRByteSkipGoType(p,f.Signature),inst.Signature),"different checked source frame")
 file:=p.Files[f.File];owned:=false
 for _,d:=range file.AST.Decls{if d==f.Decl{owned=true}}
 typedIRByteSkipNeed(owned&&file.Package==f.Package&&p.fileIDs[file.AST]==f.File,"different exact physical declaration owner")
 sig,ok:=inst.Origin.Type().(*types.Signature)
 typedIRByteSkipNeed(ok&&sig.Recv()==nil&&!sig.Variadic()&&(sig.TypeParams()==nil||sig.TypeParams().Len()==0)&&
  sig.Params().Len()==len(f.Params)&&len(f.Params)<=16&&sig.Results().Len()==len(f.Results),"different checked signature")
 for i,id:=range f.Params{typedIRByteSkipNeed(p.Symbols[id].Object==sig.Params().At(i)&&q.familyBindings.locals[f.Instance][sig.Params().At(i)]==id,"different actual formal ordinal")}

 found:=false
 ast.Inspect(f.Body,func(n ast.Node)bool{if n==loop{found=true};return true})
 typedIRByteSkipNeed(found&&loop!=nil&&loop.Init==nil&&loop.Post==nil&&loop.Cond!=nil&&loop.Body!=nil&&len(loop.Body.List)==2,"different exact nested capture loop")
 inc,ok:=loop.Body.List[1].(*ast.IncDecStmt)
 typedIRByteSkipNeed(ok&&inc.Tok==token.INC,"different capture increment")
 qi,ok:=loop.Body.List[0].(*ast.IfStmt)
 typedIRByteSkipNeed(ok&&qi.Init==nil&&qi.Else==nil&&qi.Body!=nil&&len(qi.Body.List)==1,"different exact capture conditional")
 as,ok:=qi.Body.List[0].(*ast.AssignStmt)
 typedIRByteSkipNeed(ok&&as.Tok==token.ASSIGN&&len(as.Lhs)==1&&len(as.Rhs)==1,"different exact capture assignment")
 x:=&typedIRByteCaptureShape{typedIRByteSkipShape:typedIRByteSkipShape{p:p,f:f,src:src,loop:loop,inc:inc},captureIf:qi,captureAssign:as}
 h,ok:=ast.Unparen(loop.Cond).(*ast.BinaryExpr)
 typedIRByteSkipNeed(ok&&h.Op==token.LAND,"different exact capture header conjunction")
 x.joins=[]*ast.BinaryExpr{h}
 x.bound,ok=ast.Unparen(h.X).(*ast.BinaryExpr)
 typedIRByteSkipNeed(ok&&x.bound.Op==token.LSS,"different exact signed capture bound")
 x.index=x.ident(q,x.bound.X)
 typedIRByteSkipNeed(x.ident(q,inc.X)==x.index&&typedIRByteSkipContains(f.Locals,x.index)&&!typedIRByteSkipContains(f.Params,x.index)&&!typedIRByteSkipContains(f.Results,x.index)&&types.Identical(typedIRByteSkipType(p,x.index),types.Typ[types.Int])&&e.plainScalarSlots.owns(p,f,x.index),"unproved direct private capture induction slot")
 x.length,ok=ast.Unparen(x.bound.Y).(*ast.CallExpr)
 typedIRByteSkipNeed(ok&&len(x.length.Args)==1&&!x.length.Ellipsis.IsValid(),"different visible capture length source")
 fn,ok:=ast.Unparen(x.length.Fun).(*ast.Ident)
 typedIRByteSkipNeed(ok&&src.Info.Uses[fn]==types.Universe.Lookup("len"),"different checked capture builtin")
 x.data=x.ident(q,x.length.Args[0])
 sl,ok:=typedIRByteSkipType(p,x.data).(*types.Slice)
 typedIRByteSkipNeed(ok&&types.Identical(sl.Elem(),types.Typ[types.Uint8])&&typedIRByteSkipContains(f.Params,x.data)&&e.plainByteHeaderSlots.owns(p,f,x.data),"unproved direct capture descriptor formal")
 var atom func(ast.Expr,token.Token)typedIRByteSkipAtom
 atom=func(expr ast.Expr,op token.Token)typedIRByteSkipAtom{
  a,ok:=ast.Unparen(expr).(*ast.BinaryExpr)
  typedIRByteSkipNeed(ok&&a.Op==op,"different exact capture byte comparison")
  idx,ok:=ast.Unparen(a.X).(*ast.IndexExpr)
  typedIRByteSkipNeed(ok&&x.ident(q,idx.X)==x.data&&x.ident(q,idx.Index)==x.index&&types.Identical(src.Info.TypeOf(idx),types.Typ[types.Uint8]),"different exact sampled capture byte")
  rhs:=ast.Unparen(a.Y);at:=typedIRByteSkipAtom{node:a,index:idx,rhs:rhs}
  switch rhs.(type){
  case *ast.BasicLit:
   tv:=src.Info.Types[rhs];typedIRByteSkipNeed(tv.Value!=nil&&tv.Value.Kind()==constant.Int&&types.Identical(tv.Type,types.Typ[types.Uint8]),"different checked capture byte literal")
   n,ok:=constant.Int64Val(tv.Value);typedIRByteSkipNeed(ok&&n>=0&&n<=255,"outside capture byte literal");at.literal=n
  case *ast.Ident:
   at.formal=x.ident(q,rhs);typedIRByteSkipNeed(typedIRByteSkipContains(f.Params,at.formal)&&types.Identical(typedIRByteSkipType(p,at.formal),types.Typ[types.Uint8])&&e.plainScalarSlots.owns(p,f,at.formal),"different direct capture byte formal")
  default:panic(typedIRByteRegionRefusal("different exact capture byte operand"))
  }
  return at
 }
 x.atoms=[]typedIRByteSkipAtom{atom(h.Y,token.NEQ)}
 x.captureCond,ok=ast.Unparen(qi.Cond).(*ast.BinaryExpr)
 typedIRByteSkipNeed(ok&&x.captureCond.Op==token.LAND,"different exact capture body conjunction")
 x.captureZero,ok=ast.Unparen(x.captureCond.X).(*ast.BinaryExpr)
 typedIRByteSkipNeed(ok&&x.captureZero.Op==token.EQL,"different exact capture zero check")
 x.capture=x.ident(q,x.captureZero.X)
 typedIRByteSkipNeed(x.capture!=x.index&&typedIRByteSkipContains(f.Locals,x.capture)&&!typedIRByteSkipContains(f.Params,x.capture)&&!typedIRByteSkipContains(f.Results,x.capture)&&types.Identical(typedIRByteSkipType(p,x.capture),types.Typ[types.Int])&&e.plainScalarSlots.owns(p,f,x.capture),"unproved direct private capture slot")
 z:=ast.Unparen(x.captureZero.Y)
 _,ok=z.(*ast.BasicLit)
 tv:=src.Info.Types[z]
 typedIRByteSkipNeed(ok&&types.Identical(tv.Type,types.Typ[types.Int])&&tv.Value!=nil&&tv.Value.Kind()==constant.Int&&constant.Sign(tv.Value)==0,"different contextual exact capture zero")
 typedIRByteSkipNeed(x.ident(q,as.Lhs[0])==x.capture&&x.ident(q,as.Rhs[0])==x.index,"different exact capture transfer")
 x.marker=atom(x.captureCond.Y,token.EQL)
 return x
}
func typedIRByteCapturePhysical(e irRustEmitter,x *typedIRByteCaptureShape)*typedIRByteCaptureProof{
 p,f:=x.p,x.f
 typedIRByteSkipNeed(len(f.Blocks)>1&&len(f.Blocks)<=256&&len(f.Values)<=2048&&len(f.Places)<=4096,"outside bounded actual skip graph")
 m:=&typedIRByteSkipMatcher{x:&x.typedIRByteSkipShape,e:e,shared:prepareTypedIRSharedBoolTemps(p,e.interfaces),region:map[IRBlockID]bool{},values:map[IRValueID]bool{},places:map[IRPlaceID]bool{},hidden:map[IRSymbolID]bool{}}
 var header IRBlockID
 for k,b:=range f.Blocks[1:]{
  typedIRByteSkipNeed(b.ID==IRBlockID(k+1),"different actual block ordinal")
  for _,r:=range b.Instrs{if r.Op==IRBinary&&r.Span==x.span(x.bound){typedIRByteSkipNeed(header==0,"duplicate physical signed bound");header=b.ID}}
 }
 typedIRByteSkipNeed(header!=0&&header!=f.Entry,"missing actual nonentry skip header")
 m.pick(header)
 i,ip:=m.load(x.span(ast.Unparen(x.bound.X)),x.span(ast.Unparen(x.bound.X)),x.index)
 d,dp:=m.load(x.span(ast.Unparen(x.length.Args[0])),x.span(ast.Unparen(x.length.Args[0])),x.data)
 typedIRByteSkipNeed(m.row<len(m.block.Instrs),"missing physical len")
 ls:=m.block.Instrs[m.row].Symbol
 typedIRByteSkipNeed(ls!=0&&int(ls)<len(p.Symbols)&&p.Symbols[ls].Object==types.Universe.Lookup("len")&&p.Symbols[ls].Kind==IRSymbolBuiltin,"different physical len builtin")
 ln:=m.result(m.next(IRLen,x.span(x.length),[]IRValueID{d},1,0,ls,token.ILLEGAL),types.Typ[types.Int])
 left:=m.binary(x.span(x.bound),token.LSS,i,ln,types.Typ[types.UntypedBool])
 markers:=map[IRSymbolID]IRPlaceID{}
 for j,a:=range x.atoms{
  sp:=x.span(x.joins[j]);s:=m.newBool(sp)
  branch:=m.term(IRBranch,sp,[]IRValueID{left},2)
  typedIRByteSkipNeed(branch[0]!=branch[1],"different actual ordered short-circuit arms")
  m.pick(branch[1]);m.store(sp,sp,s,left);join:=m.term(IRJump,sp,nil,1)[0]
  m.pick(branch[0])
  bv,_:=m.load(x.span(ast.Unparen(a.index.X)),x.span(ast.Unparen(a.index.X)),x.data)
  ix,_:=m.load(x.span(ast.Unparen(a.index.Index)),x.span(ast.Unparen(a.index.Index)),x.index)
  r:=m.next(IRLoad,x.span(a.index),nil,1,1,0,token.ILLEGAL)
  pl:=m.place(r.Places[0],x.span(a.index),types.Typ[types.Uint8])
  typedIRByteSkipNeed(pl.Kind==IRPlaceIndex&&pl.Symbol==0&&pl.Base==bv&&pl.Index==ix,"different exact evaluated byte descriptor/index operands")
  value:=m.result(r,types.Typ[types.Uint8])
  var rhs IRValueID
  if a.formal==0{rhs=m.constant(x.span(a.rhs),a.literal,types.Typ[types.Uint8])}else{
   var place IRPlaceID;rhs,place=m.load(x.span(a.rhs),x.span(a.rhs),a.formal);if markers[a.formal]==0{markers[a.formal]=place}
  }
  right:=m.binary(x.span(a.node),token.NEQ,value,rhs,types.Typ[types.UntypedBool])
  m.store(sp,sp,s,right);typedIRByteSkipNeed(m.term(IRJump,sp,nil,1)[0]==join,"different actual short-circuit common join")
  m.pick(join);left,_=m.load(sp,sp,s)
 }
 sp:=x.span(x.loop);last:=m.term(IRBranch,sp,[]IRValueID{left},2);body,done:=last[0],last[1]
 typedIRByteSkipNeed(body!=done&&!m.region[done],"different actual natural exit")
 m.pick(body)
 qs:=x.span(x.captureCond)
 j,jp:=m.load(x.span(ast.Unparen(x.captureZero.X)),x.span(ast.Unparen(x.captureZero.X)),x.capture)
 zero:=m.constant(x.span(ast.Unparen(x.captureZero.Y)),0,types.Typ[types.Int])
 jz:=m.binary(x.span(x.captureZero),token.EQL,j,zero,types.Typ[types.UntypedBool])
 cell:=m.newBool(qs)
 br:=m.term(IRBranch,qs,[]IRValueID{jz},2)
 typedIRByteSkipNeed(br[0]!=br[1],"different exact capture short-circuit arms")
 m.pick(br[1]);m.store(qs,qs,cell,jz);join:=m.term(IRJump,qs,nil,1)[0]
 m.pick(br[0])
 a:=x.marker
 bv,_:=m.load(x.span(ast.Unparen(a.index.X)),x.span(ast.Unparen(a.index.X)),x.data)
 ix,_:=m.load(x.span(ast.Unparen(a.index.Index)),x.span(ast.Unparen(a.index.Index)),x.index)
 row:=m.next(IRLoad,x.span(a.index),nil,1,1,0,token.ILLEGAL)
 pl:=m.place(row.Places[0],x.span(a.index),types.Typ[types.Uint8])
 typedIRByteSkipNeed(pl.Kind==IRPlaceIndex&&pl.Symbol==0&&pl.Base==bv&&pl.Index==ix,"different second exact evaluated capture operands")
 value:=m.result(row,types.Typ[types.Uint8])
 var rhs IRValueID
 if a.formal==0{rhs=m.constant(x.span(a.rhs),a.literal,types.Typ[types.Uint8])}else{
  var place IRPlaceID;rhs,place=m.load(x.span(a.rhs),x.span(a.rhs),a.formal);if markers[a.formal]==0{markers[a.formal]=place}
 }
 right:=m.binary(x.span(a.node),token.EQL,value,rhs,types.Typ[types.UntypedBool])
 m.store(qs,qs,cell,right)
 typedIRByteSkipNeed(m.term(IRJump,qs,nil,1)[0]==join,"different exact capture common join")
 m.pick(join);cond,_:=m.load(qs,qs,cell)
 is:=x.span(x.captureIf)
 arms:=m.term(IRBranch,is,[]IRValueID{cond},2)
 typedIRByteSkipNeed(arms[0]!=arms[1],"different actual capture conditional arms")
 m.pick(arms[0])
 ai:=ast.Unparen(x.captureAssign.Rhs[0])
 av,_:=m.load(x.span(ai),x.span(ai),x.index)
 captureStore:=m.store(x.span(x.captureAssign),x.span(ast.Unparen(x.captureAssign.Lhs[0])),x.capture,av)
 merge:=m.term(IRJump,is,nil,1)[0]
 m.pick(arms[1]);typedIRByteSkipNeed(m.term(IRJump,is,nil,1)[0]==merge,"different capture assignment join")
 m.pick(merge)
 inc:=x.span(x.inc);ipx:=x.span(ast.Unparen(x.inc.X))
 old,_:=m.load(inc,ipx,x.index);one:=m.constant(inc,1,types.Typ[types.Int]);next:=m.binary(inc,token.ADD,old,one,types.Typ[types.Int])
 indexStore:=m.store(inc,ipx,x.index,next);latch:=m.term(IRJump,sp,nil,1)[0]
 m.pick(latch);typedIRByteSkipNeed(m.term(IRJump,sp,nil,1)[0]==header&&!m.region[done],"different exact capture natural backedge")
 // Independently census the exact physical comparison and induction rows;
 // matching one region does not permit another same-span stale row.
 spans:=map[IRSpan]int{x.span(x.bound):0,x.span(x.atoms[0].node):0,x.span(x.captureZero):0,x.span(x.marker.node):0,inc:0}
 typedIRByteSkipNeed(len(spans)==5,"different distinct checked capture source spans")
 rows:=0
 for _,b:=range f.Blocks[1:]{
  if m.region[b.ID]{rows+=len(b.Instrs)}
  for _,r:=range b.Instrs{if r.Op==IRBinary{if n,ok:=spans[r.Span];ok{typedIRByteSkipNeed(m.region[b.ID],"capture binary outside actual region");spans[r.Span]=n+1}}}
 }
 typedIRByteSkipNeed(rows==35,"different exact capture row census")
 for _,n:=range spans{typedIRByteSkipNeed(n==1,"different unique capture binary span")}
 // The only external ingress must be one ordinary exact source For jump to
 // header, and the sole exit the actual final false branch to done.
 var pre IRBlockID
 for _,b:=range f.Blocks[1:]{for j,id:=range b.Term.Targets{
  if !m.region[b.ID]&&m.region[id]{
   typedIRByteSkipNeed(pre==0&&id==header&&b.Term.Kind==IRJump&&len(b.Term.Targets)==1&&len(b.Term.Inputs)==0&&!b.Term.UseResultSlots&&b.Term.Span==sp,"different external skip ingress")
   pre=b.ID
  }
  if m.region[b.ID]&&!m.region[id]{typedIRByteSkipNeed(b.ID!=body&&id==done&&b.Term.Kind==IRBranch&&b.Term.Span==sp&&j==1,"different region exit")}
  if m.region[b.ID]&&id==header{typedIRByteSkipNeed(b.ID==latch,"different additional backedge")}
 }}
 typedIRByteSkipNeed(pre!=0&&pre!=done&&len(m.region)==12&&len(m.values)==25,"different closed actual subregion")
 // Complete value/use census, including outside instruction operands,
 // captured place operands and branch terms. No skipped SSA/hidden cell
 // may be observed by the ordinary continuation.
 def:=map[IRValueID]int{}
 for _,b:=range f.Blocks[1:]{for _,r:=range b.Instrs{
  for _,id:=range r.Results{if m.values[id]{def[id]++;typedIRByteSkipNeed(m.region[b.ID],"region SSA defined outside")}}
  if !m.region[b.ID]{
   for _,id:=range r.Inputs{typedIRByteSkipNeed(!m.values[id],"region SSA used outside")}
   typedIRByteSkipNeed(!m.values[r.Callee]&&!m.hidden[r.Symbol],"region hidden operand used outside")
   for _,id:=range r.Places{
    typedIRByteSkipNeed(id!=0&&int(id)<len(f.Places),"different outside physical place")
    pl:=f.Places[id];typedIRByteSkipNeed(!m.values[pl.Base]&&!m.values[pl.Index]&&!m.hidden[pl.Symbol],"region place operand used outside")
   }
  }
 };if !m.region[b.ID]{for _,id:=range b.Term.Inputs{typedIRByteSkipNeed(!m.values[id],"region SSA used by outside term")}}}
 for id:=range m.values{typedIRByteSkipNeed(def[id]==1,"different actual region SSA definition")}
 for _,pl:=range f.Places[1:]{
  typedIRByteSkipNeed(!m.places[pl.Parent],"unproved projected child of selected region place")
  if m.values[pl.Base]||m.values[pl.Index]||m.hidden[pl.Symbol]{typedIRByteSkipNeed(m.places[pl.ID],"unjoined region physical place")}
 }
 // Direct scalar/header slot proofs independently veto address, capture,
 // projection, and incompatible storage uses. No helper body is rendered.
 proof:=&typedIRByteSkipProof{frame:f,program:p,binding:e.interfaces.familyBindings,source:f.Decl,loop:x.loop,
  sourceBytes:append([]byte(nil),p.Files[f.File].Source...),signature:f.Signature,params:append([]IRSymbolID(nil),f.Params...),locals:append([]IRSymbolID(nil),f.Locals...),results:append([]IRSymbolID(nil),f.Results...),
  values:append([]IRValue(nil),f.Values...),places:append([]IRPlace(nil),f.Places...),blocks:append([]IRBlock(nil),f.Blocks...),
  index:x.index,data:x.data,atoms:append([]typedIRByteSkipAtom(nil),x.atoms...),preheader:pre,header:header,body:body,latch:latch,done:done,indexPlace:ip,dataPlace:dp,markerPlaces:markers}
 for id:=range m.region{proof.region=append(proof.region,id)};sort.Slice(proof.region,func(i,j int)bool{return proof.region[i]<proof.region[j]})
 for j:=range proof.places{proof.places[j].Field=append([]int(nil),f.Places[j].Field...)}
 for j,b:=range f.Blocks{
  z:=&proof.blocks[j];z.Term.Inputs=append([]IRValueID(nil),b.Term.Inputs...);z.Term.Targets=append([]IRBlockID(nil),b.Term.Targets...)
  z.Instrs=append([]IRInstr(nil),b.Instrs...)
  for k,r:=range b.Instrs{d:=&z.Instrs[k];d.Inputs=append([]IRValueID(nil),r.Inputs...);d.Results=append([]IRValueID(nil),r.Results...);d.Places=append([]IRPlaceID(nil),r.Places...);d.FieldPath=append([]int(nil),r.FieldPath...);typedIRByteSkipNeed(len(r.SelectCases)==0,"outside physical snapshot scope");d.CompositeKeys=append([][]int(nil),r.CompositeKeys...);for l:=range d.CompositeKeys{d.CompositeKeys[l]=append([]int(nil),r.CompositeKeys[l]...)}}
 }
 return &typedIRByteCaptureProof{typedIRByteSkipProof:proof,capture:x.capture,captureIf:x.captureIf,captureCond:x.captureCond,captureZero:x.captureZero,captureAssign:x.captureAssign,marker:x.marker,capturePlace:jp,captureStore:captureStore,indexStore:indexStore}
}
func typedIRByteCaptureProofFor(e irRustEmitter,loop *ast.ForStmt)(proof *typedIRByteCaptureProof,refusal string){
 defer func(){if v:=recover();v!=nil{if r,ok:=v.(typedIRByteRegionRefusal);ok{proof=nil;refusal=string(r)}else{panic(v)}}}()
 typedIRByteSkipNeed(e.p!=nil&&e.interfaces!=nil&&e.fn!=nil&&typedIRByteRegionScope(e.p,e.interfaces)&&verifyTypedIR(e.p)==nil&&e.p.checkSourceSnapshot()==nil,"outside exact ordinary source/physical scope")
 typedIRByteSkipNeed(e.byteRegion==nil&&e.recoverPlan==nil&&e.sharedPointers==nil&&!e.ordinaryRegion&&e.plainScalarEnabled,"other region or scalar owner")
 // Re-derive current owner proofs rather than letting a copied carrier
 // map manufacture private storage authority. Keep independent ordinary
 // owners intact and use only fresh same-frame proved slot identities.
 fresh:=e
 typedIRByteSkipNeed(typedIRPlainScalarCommand(fresh),"different actual ordinary scalar command")
 fresh.plainScalarBoolTemps=prepareTypedIRPlainScalarBoolTemps(fresh)
 fresh.plainScalarSlots=prepareTypedIRPlainScalarSlots(fresh)
 fresh.plainByteHeaderSlots=prepareTypedIRPlainByteHeaderSlots(fresh)
 typedIRByteSkipNeed(reflect.DeepEqual(e.plainScalarBoolTemps,fresh.plainScalarBoolTemps)&&reflect.DeepEqual(e.plainScalarSlots,fresh.plainScalarSlots)&&
  reflect.DeepEqual(e.plainByteHeaderSlots,fresh.plainByteHeaderSlots),"different actual private scalar/header owner proof")
 x:=typedIRByteCaptureShapeFor(fresh,loop)
 return typedIRByteCapturePhysical(fresh,x),""
}
func (p *typedIRByteCaptureProof) recheck(e irRustEmitter)bool{
 if p==nil||p.frame!=e.fn{return false};fresh,_:=typedIRByteCaptureProofFor(e,p.loop)
 return fresh!=nil&&reflect.DeepEqual(p,fresh)
}
