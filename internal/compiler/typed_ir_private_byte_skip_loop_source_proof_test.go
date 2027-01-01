package compiler

// Private source/IR proof draft. No emitter hook, runtime authority, or source
// name admission. This first shape recognizes left-associated conjunctive
// skip loops only; everything else keeps the ordinary CFG.
import (
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "reflect"
 "sort"
)

type typedIRByteSkipAtom struct {
 node *ast.BinaryExpr
 index *ast.IndexExpr
 rhs ast.Expr
 formal IRSymbolID
 literal int64
}
type typedIRByteSkipShape struct {
 p *IRProgram
 f *IRFunction
 src *Package
 loop *ast.ForStmt
 inc *ast.IncDecStmt
 bound *ast.BinaryExpr
 length *ast.CallExpr
 index,data IRSymbolID
 atoms []typedIRByteSkipAtom
 joins []*ast.BinaryExpr
}
type typedIRByteSkipProof struct {
 frame *IRFunction
 program *IRProgram
 binding *typedIRInstanceBindings
 source *ast.FuncDecl
 loop *ast.ForStmt
 sourceBytes []byte
 signature IRTypeID
 params,locals,results []IRSymbolID
 values []IRValue
 places []IRPlace
 blocks []IRBlock
 index,data IRSymbolID
 atoms []typedIRByteSkipAtom
 preheader,header,body,latch,done IRBlockID
 region []IRBlockID
 indexPlace,dataPlace IRPlaceID
 markerPlaces map[IRSymbolID]IRPlaceID
 emissionAuthority bool
}
func typedIRByteSkipNeed(ok bool,msg string){typedIRByteRegionNeed(ok,msg)}
func (x *typedIRByteSkipShape) span(n ast.Node)IRSpan{return x.p.Span(x.f.File,n)}
func (x *typedIRByteSkipShape) ident(q *typedIRInterfacePlanner,n ast.Expr)IRSymbolID{
 id,ok:=ast.Unparen(n).(*ast.Ident);typedIRByteSkipNeed(ok,"not one checked source identifier")
 v,ok:=x.src.Info.Uses[id].(*types.Var);typedIRByteSkipNeed(ok&&typedIRPrivatePointerLocalLexical(x.src,id,v),"different checked lexical scalar or descriptor")
 s:=q.familyBindings.locals[x.f.Instance][v]
 typedIRByteSkipNeed(s!=0&&int(s)<len(x.p.Symbols)&&x.p.Symbols[s].ID==s&&x.p.Symbols[s].Object==v&&
  !x.p.Symbols[s].Global&&!x.p.Symbols[s].External&&x.p.Symbols[s].Kind==IRSymbolVar&&x.p.Symbols[s].Package==x.f.Package,"different local symbol binding")
 return s
}
func typedIRByteSkipContains(ids []IRSymbolID,id IRSymbolID)bool{for _,v:=range ids{if v==id{return true}};return false}
func typedIRByteSkipGoType(p *IRProgram,id IRTypeID)types.Type{
 typedIRByteSkipNeed(id!=0&&int(id)<len(p.Types)&&p.Types[id].ID==id&&p.Types[id].Go!=nil,"missing current physical type")
 return p.Types[id].Go
}
func typedIRByteSkipType(p *IRProgram,id IRSymbolID)types.Type{
 typedIRByteSkipNeed(id!=0&&int(id)<len(p.Symbols)&&p.Symbols[id].ID==id,"missing actual symbol")
 return typedIRByteSkipGoType(p,p.Symbols[id].Type)
}
func typedIRByteSkipShapeFor(e irRustEmitter,loop *ast.ForStmt)*typedIRByteSkipShape{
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
 found:=false;ast.Inspect(f.Body,func(n ast.Node)bool{if n==loop{found=true};return true})
 typedIRByteSkipNeed(found&&loop!=nil&&loop.Init==nil&&loop.Post==nil&&loop.Cond!=nil&&loop.Body!=nil&&len(loop.Body.List)==1,"different exact checked nested loop")
 inc,ok:=loop.Body.List[0].(*ast.IncDecStmt);typedIRByteSkipNeed(ok&&inc.Tok==token.INC,"different body increment")
 x:=&typedIRByteSkipShape{p:p,f:f,src:src,loop:loop,inc:inc}
 var atoms []*ast.BinaryExpr
 var flatten func(ast.Expr,int)
 flatten=func(a ast.Expr,depth int){
  typedIRByteSkipNeed(depth<=4,"outside bounded conjunction depth")
  b,ok:=ast.Unparen(a).(*ast.BinaryExpr);typedIRByteSkipNeed(ok,"different checked conjunctive expression")
  if b.Op!=token.LAND{atoms=append(atoms,b);return}
  typedIRByteSkipNeed(len(x.joins)<4,"outside bounded conjunctive shape")
  flatten(b.X,depth+1)
  r,ok:=ast.Unparen(b.Y).(*ast.BinaryExpr);typedIRByteSkipNeed(ok&&r.Op==token.NEQ,"different right-side inequality")
  atoms=append(atoms,r);x.joins=append(x.joins,b)
 }
 flatten(loop.Cond,0)
 typedIRByteSkipNeed(len(atoms)>=2&&len(atoms)<=5&&len(x.joins)==len(atoms)-1,"outside one to four skip comparisons")
 x.bound=atoms[0]
 typedIRByteSkipNeed(x.bound.Op==token.LSS,"different exact signed induction bound")
 x.index=x.ident(q,x.bound.X)
 typedIRByteSkipNeed(x.ident(q,inc.X)==x.index&&typedIRByteSkipContains(f.Locals,x.index)&&!typedIRByteSkipContains(f.Params,x.index)&&
  types.Identical(typedIRByteSkipType(p,x.index),types.Typ[types.Int])&&e.plainScalarSlots.owns(p,f,x.index),"unproved direct private induction slot")
 x.length,ok=ast.Unparen(x.bound.Y).(*ast.CallExpr)
 typedIRByteSkipNeed(ok&&len(x.length.Args)==1&&!x.length.Ellipsis.IsValid(),"different visible length source")
 fn,ok:=ast.Unparen(x.length.Fun).(*ast.Ident)
 typedIRByteSkipNeed(ok&&src.Info.Uses[fn]==types.Universe.Lookup("len"),"different checked builtin")
 x.data=x.ident(q,x.length.Args[0])
 sl,ok:=typedIRByteSkipType(p,x.data).(*types.Slice)
 typedIRByteSkipNeed(ok&&types.Identical(sl.Elem(),types.Typ[types.Uint8])&&typedIRByteSkipContains(f.Params,x.data)&&
  e.plainByteHeaderSlots.owns(p,f,x.data),"unproved direct byte descriptor formal")
 for _,a:=range atoms[1:]{
  idx,ok:=ast.Unparen(a.X).(*ast.IndexExpr)
  typedIRByteSkipNeed(a.Op==token.NEQ&&ok&&x.ident(q,idx.X)==x.data&&x.ident(q,idx.Index)==x.index&&
   types.Identical(src.Info.TypeOf(idx),types.Typ[types.Uint8]),"different exact sampled byte inequality")
  rhs:=ast.Unparen(a.Y)
  at:=typedIRByteSkipAtom{node:a,index:idx,rhs:rhs}
  switch rhs.(type){
  case *ast.BasicLit:
   tv:=src.Info.Types[rhs];typedIRByteSkipNeed(tv.Value!=nil&&tv.Value.Kind()==constant.Int&&types.Identical(tv.Type,types.Typ[types.Uint8]),"different checked byte literal")
   n,ok:=constant.Int64Val(tv.Value);typedIRByteSkipNeed(ok&&n>=0&&n<=255,"outside byte literal");at.literal=n
  case *ast.Ident:
   at.formal=x.ident(q,rhs);typedIRByteSkipNeed(typedIRByteSkipContains(f.Params,at.formal)&&types.Identical(typedIRByteSkipType(p,at.formal),types.Typ[types.Uint8])&&e.plainScalarSlots.owns(p,f,at.formal),"different direct byte formal")
  default:panic(typedIRByteRegionRefusal("different exact inequality operand"))
  }
  x.atoms=append(x.atoms,at)
 }
 return x
}

type typedIRByteSkipMatcher struct{
 x *typedIRByteSkipShape
 e irRustEmitter
 shared *typedIRSharedBoolTemps
 region map[IRBlockID]bool
 values map[IRValueID]bool
 places map[IRPlaceID]bool
 hidden map[IRSymbolID]bool
 block *IRBlock
 row int
}
func(m *typedIRByteSkipMatcher) pick(id IRBlockID){
 f:=m.x.f;typedIRByteSkipNeed(id!=0&&int(id)<len(f.Blocks)&&f.Blocks[id].ID==id&&!m.region[id],"different unique actual region block")
 m.region[id]=true;m.block=&f.Blocks[id];m.row=0
}
func(m *typedIRByteSkipMatcher) value(id IRValueID,t types.Type)bool{
 f,p:=m.x.f,m.x.p
 return id!=0&&int(id)<len(f.Values)&&f.Values[id].ID==id&&types.Identical(typedIRByteSkipGoType(p,f.Values[id].Type),t)
}
func(m *typedIRByteSkipMatcher) next(op IROp,span IRSpan,in []IRValueID,out,places int,sym IRSymbolID,tok token.Token)IRInstr{
 typedIRByteSkipNeed(m.row<len(m.block.Instrs),"missing actual ordered physical row")
 r:=m.block.Instrs[m.row];m.row++
 typedIRByteSkipNeed(r.Op==op&&r.Span==span&&len(r.Inputs)==len(in)&&len(r.Results)==out&&len(r.Places)==places&&
  r.Symbol==sym&&r.Token==tok&&r.Callee==0&&r.Instance==0&&r.Closure==0&&r.Receiver==IRReceiverNone&&r.DeclaringReceiver==0&&
  len(r.FieldPath)==0&&!r.Spread&&!r.Ellipsis&&r.BoundMask==0&&len(r.CompositeKeys)==0&&r.Index==0&&len(r.SelectCases)==0&&!r.SelectDefault&&
  (op==IRConst||r.Constant==nil),"different exact physical row/op metadata")
 for j,id:=range in{typedIRByteSkipNeed(r.Inputs[j]==id&&m.values[id],"different actual evaluated SSA operand ordinal")}
 return r
}
func(m *typedIRByteSkipMatcher) result(r IRInstr,t types.Type)IRValueID{
 f,p:=m.x.f,m.x.p;id:=r.Results[0]
 typedIRByteSkipNeed(m.value(id,t)&&!m.values[id]&&f.Values[id].Span==r.Span&&f.Values[id].Type==r.Type&&types.Identical(typedIRByteSkipGoType(p,r.Type),t),"different typed actual SSA destination")
 m.values[id]=true;return id
}
func(m *typedIRByteSkipMatcher) place(id IRPlaceID,span IRSpan,t types.Type)IRPlace{
 f,p:=m.x.f,m.x.p
 typedIRByteSkipNeed(id!=0&&int(id)<len(f.Places)&&f.Places[id].ID==id,"missing actual place")
 pl:=f.Places[id];typedIRByteSkipNeed(pl.Span==span&&pl.Parent==0&&len(pl.Field)==0&&types.Identical(typedIRByteSkipGoType(p,pl.Type),t),"different checked place shape/type")
 m.places[id]=true;return pl
}
func(m *typedIRByteSkipMatcher) symbolPlace(id IRPlaceID,span IRSpan,s IRSymbolID)IRPlace{
 pl:=m.place(id,span,typedIRByteSkipType(m.x.p,s))
 typedIRByteSkipNeed(pl.Kind==IRPlaceSymbol&&pl.Symbol==s&&pl.Base==0&&pl.Index==0,"different actual symbol Place")
 if m.hidden[s]{typedIRByteSkipNeed(m.shared.places[m.x.f][id],"different actual certified hidden bool Place")}
 return pl
}
func(m *typedIRByteSkipMatcher) load(span,placeSpan IRSpan,s IRSymbolID)(IRValueID,IRPlaceID){
 r:=m.next(IRLoad,span,nil,1,1,0,token.ILLEGAL);m.symbolPlace(r.Places[0],placeSpan,s)
 return m.result(r,typedIRByteSkipType(m.x.p,s)),r.Places[0]
}
func(m *typedIRByteSkipMatcher) constant(span IRSpan,n int64,t types.Type)IRValueID{
 r:=m.next(IRConst,span,nil,1,0,0,token.ILLEGAL)
 typedIRByteSkipNeed(r.Constant!=nil&&r.Constant.Kind()==constant.Int,"different actual integer constant")
 got,ok:=constant.Int64Val(r.Constant);typedIRByteSkipNeed(ok&&got==n,"different physical constant")
 return m.result(r,t)
}
func(m *typedIRByteSkipMatcher) binary(span IRSpan,op token.Token,a,b IRValueID,t types.Type)IRValueID{
 return m.result(m.next(IRBinary,span,[]IRValueID{a,b},1,0,0,op),t)
}
func(m *typedIRByteSkipMatcher) store(span,placeSpan IRSpan,s IRSymbolID,v IRValueID)IRPlaceID{
 r:=m.next(IRStore,span,[]IRValueID{v},0,1,0,token.ILLEGAL)
 typedIRByteSkipNeed(r.Type==0&&m.value(v,typedIRByteSkipType(m.x.p,s)),"different actual scalar transfer")
 m.symbolPlace(r.Places[0],placeSpan,s);return r.Places[0]
}
func(m *typedIRByteSkipMatcher) term(kind IRTermKind,span IRSpan,ins []IRValueID,n int)[]IRBlockID{
 t:=m.block.Term
 typedIRByteSkipNeed(m.row==len(m.block.Instrs)&&t.Kind==kind&&t.Span==span&&!t.UseResultSlots&&len(t.Inputs)==len(ins)&&len(t.Targets)==n,"different exact physical terminator or extra row")
 for j,id:=range ins{typedIRByteSkipNeed(t.Inputs[j]==id&&m.values[id],"different actual branch result")}
 for _,id:=range t.Targets{typedIRByteSkipNeed(id!=0&&int(id)<len(m.x.f.Blocks)&&m.x.f.Blocks[id].ID==id,"different actual branch target")}
 return t.Targets
}
func(m *typedIRByteSkipMatcher) newBool(span IRSpan)IRSymbolID{
 typedIRByteSkipNeed(m.row<len(m.block.Instrs),"missing actual private bool declaration")
 s:=m.block.Instrs[m.row].Symbol
 typedIRByteSkipNeed(s!=0&&int(s)<len(m.x.p.Symbols)&&!m.hidden[s]&&m.shared.slots[m.x.f][s]&&m.x.p.Symbols[s].Span==span&&
  types.Identical(typedIRByteSkipType(m.x.p,s),types.Typ[types.UntypedBool])&&m.e.plainScalarSlots.owns(m.x.p,m.x.f,s),"different actual certified hidden bool")
 m.hidden[s]=true
 d:=m.next(IRDeclare,span,nil,0,0,s,token.ILLEGAL);typedIRByteSkipNeed(d.Type==m.x.p.Symbols[s].Type,"different physical private bool declaration type")
 z:=m.result(m.next(IRZero,span,nil,1,0,0,token.ILLEGAL),types.Typ[types.UntypedBool]);m.store(span,span,s,z)
 return s
}
func typedIRByteSkipPhysical(e irRustEmitter,x *typedIRByteSkipShape)*typedIRByteSkipProof{
 p,f:=x.p,x.f
 typedIRByteSkipNeed(len(f.Blocks)>1&&len(f.Blocks)<=256&&len(f.Values)<=2048&&len(f.Places)<=4096,"outside bounded actual skip graph")
 m:=&typedIRByteSkipMatcher{x:x,e:e,shared:prepareTypedIRSharedBoolTemps(p,e.interfaces),region:map[IRBlockID]bool{},values:map[IRValueID]bool{},places:map[IRPlaceID]bool{},hidden:map[IRSymbolID]bool{}}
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
 inc:=x.span(x.inc);ipx:=x.span(ast.Unparen(x.inc.X))
 old,_:=m.load(inc,ipx,x.index);one:=m.constant(inc,1,types.Typ[types.Int]);next:=m.binary(inc,token.ADD,old,one,types.Typ[types.Int])
 m.store(inc,ipx,x.index,next);latch:=m.term(IRJump,sp,nil,1)[0]
 m.pick(latch);typedIRByteSkipNeed(m.term(IRJump,sp,nil,1)[0]==header&&!m.region[done],"different actual natural backedge")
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
 typedIRByteSkipNeed(pre!=0&&pre!=done&&len(m.region)==3+3*len(x.atoms),"different closed actual subregion")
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
 return proof
}
func typedIRByteSkipProofFor(e irRustEmitter,loop *ast.ForStmt)(proof *typedIRByteSkipProof,refusal string){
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
 x:=typedIRByteSkipShapeFor(fresh,loop)
 return typedIRByteSkipPhysical(fresh,x),""
}
func (p *typedIRByteSkipProof) recheck(e irRustEmitter)bool{
 if p==nil||p.frame!=e.fn{return false};fresh,_:=typedIRByteSkipProofFor(e,p.loop)
 return fresh!=nil&&reflect.DeepEqual(p,fresh)
}
