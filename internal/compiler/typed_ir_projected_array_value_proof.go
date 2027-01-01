package compiler

// Checked structural proof for one terminal projected fixed-array value read.
// No emitter/runtime mutation or broad memory-access authority is acquired here.
import (
 "fmt"
 "go/ast"
 "go/types"
 "reflect"
 "strings"
)

type typedIRProjectedArrayProof struct{
 frame *IRFunction
 owner *types.Var
 selector *ast.SelectorExpr
 outer *ast.IndexExpr
 receiver IRSymbolID
 deref, field, terminal IRPlaceID
 result, pointer, index IRValueID
 receiverRow, priorRow, priorReceiverRow, terminalRow typedIRStaticCallablePosition
 nested bool
 innerPlace IRPlaceID
 indexRow, innerBaseRow, innerIndexRow typedIRStaticCallablePosition
 fieldNumber int
 fieldName,indexText,legacy string
}

type typedIRProjectedArrayCheck struct{
 e irRustEmitter
 src *Package
 b *typedIRInstanceBindings
}
func(w typedIRProjectedArrayCheck) place(id IRPlaceID)(IRPlace,bool){
 f:=w.e.fn
 if id==0||int(id)>=len(f.Places)||f.Places[id].ID!=id{return IRPlace{},false}
 return f.Places[id],true
}
func(w typedIRProjectedArrayCheck) typ(id IRTypeID)(types.Type,bool){
 p:=w.e.p
 if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id||p.Types[id].Go==nil{return nil,false}
 return p.Types[id].Go,true
}
func(w typedIRProjectedArrayCheck) value(v IRValueID,t IRTypeID,n ast.Node)bool{
 f,p:=w.e.fn,w.e.p
 return n!=nil&&v!=0&&int(v)<len(f.Values)&&f.Values[v].ID==v&&f.Values[v].Type==t&&f.Values[v].Span==p.SpanNode(n)
}
func(w typedIRProjectedArrayCheck) row(pos typedIRStaticCallablePosition)(IRInstr,bool){
 f:=w.e.fn
 if pos.block==0||int(pos.block)>=len(f.Blocks)||f.Blocks[pos.block].ID!=pos.block||pos.index<0||pos.index>=len(f.Blocks[pos.block].Instrs){return IRInstr{},false}
 return f.Blocks[pos.block].Instrs[pos.index],true
}
func(w typedIRProjectedArrayCheck) load(pos typedIRStaticCallablePosition,id IRPlaceID,v IRValueID,t IRTypeID,n ast.Node)bool{
 i,ok:=w.row(pos)
 return ok&&i.Op==IRLoad&&typedIRFieldStoreNoExtras(i)&&i.Type==t&&len(i.Inputs)==0&&len(i.Places)==1&&i.Places[0]==id&&len(i.Results)==1&&i.Results[0]==v&&i.Span==w.e.p.SpanNode(n)&&w.value(v,t,n)
}
// A discarded place must have only the enumerated direct child, or
// exactly the one terminal operation. No second projection or address.
func(w typedIRProjectedArrayCheck) contact(id,child IRPlaceID,pos typedIRStaticCallablePosition)bool{
 f:=w.e.fn
 children,refs:=0,0
 for _,pl:=range f.Places[1:]{
  if pl.Parent==id{children++;if child==0||pl.ID!=child{return false}}
 }
 for _,b:=range f.Blocks[1:]{for at,i:=range b.Instrs{for j,p:=range i.Places{
  if p==id{refs++;if child!=0||b.ID!=pos.block||at!=pos.index||j!=0{return false}}
 }}}
 if child!=0{return children==1&&refs==0}
 return children==0&&refs==1
}
// Exact unique producer and the only actual sampled Place contact. Count
// every possible physical SSA reference, including callee/select/term.
func(w typedIRProjectedArrayCheck) sampled(v IRValueID,def typedIRStaticCallablePosition,sink IRPlaceID,index bool)bool{
 f:=w.e.fn;defs,uses:=0,0
 for _,b:=range f.Blocks[1:]{
  for at,i:=range b.Instrs{
   for _,x:=range i.Results{if x==v{defs++;if b.ID!=def.block||at!=def.index{return false}}}
   for _,x:=range i.Inputs{if x==v{return false}}
   if i.Callee==v{return false}
   for _,c:=range i.SelectCases{if c.Channel==v||c.Send==v{return false}}
  }
  for _,x:=range b.Term.Inputs{if x==v{return false}}
 }
 for _,p:=range f.Places[1:]{
  if p.Base==v{uses++;if index||p.ID!=sink{return false}}
  if p.Index==v{uses++;if !index||p.ID!=sink{return false}}
 }
 return defs==1&&uses==1
}
func(w typedIRProjectedArrayCheck) result(v IRValueID,def typedIRStaticCallablePosition)bool{
 f:=w.e.fn;defs:=0
 for _,b:=range f.Blocks[1:]{for at,i:=range b.Instrs{for _,x:=range i.Results{
  if x==v{defs++;if b.ID!=def.block||at!=def.index{return false}}
 }}}
 // The sampled callable is a VALUE; existing source may retain/copy it.
 // Only the projected Place is discarded. Do not prohibit value escape.
 return defs==1
}
func(w typedIRProjectedArrayCheck) localLoad(n *ast.Ident,pos typedIRStaticCallablePosition,v IRValueID,t IRTypeID,sink IRPlaceID,index bool)(IRSymbolID,bool){
 if n==nil{return 0,false}
 p,f:=w.e.p,w.e.fn
 obj,ok:=w.src.Info.Uses[n].(*types.Var)
 if !ok||obj==nil||!typedIRPrivatePointerLocalLexical(w.src,n,obj){return 0,false}
 id:=w.b.locals[f.Instance][obj]
 if id==0||int(id)>=len(p.Symbols){return 0,false}
 sym:=p.Symbols[id];gt,tok:=w.typ(t)
 if !tok||sym.ID!=id||sym.Kind!=IRSymbolVar||sym.Global||sym.External||sym.Object!=obj||sym.Package!=f.Package||sym.Type!=t||
   !types.Identical(obj.Type(),gt)||!types.Identical(w.src.Info.TypeOf(n),gt){return 0,false}
 member:=f.Receiver==id
 for _,group:=range [][]IRSymbolID{f.Params,f.Locals}{for _,i:=range group{if i==id{member=true}}}
 if !member{return 0,false}
 i,ok:=w.row(pos);if !ok||len(i.Places)!=1{return 0,false}
 pl,ok:=w.place(i.Places[0])
 if !ok||pl.Kind!=IRPlaceSymbol||pl.Symbol!=id||pl.Type!=t||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0||pl.Span!=p.SpanNode(n)||
  !w.load(pos,pl.ID,v,t,n)||!w.contact(pl.ID,0,pos)||!w.sampled(v,pos,sink,index){return 0,false}
 return id,true
}
// A receiver by value is not its pointee. A callback may receive the
// sampled pointer and mutate its fields. No source/IR path may rebind,
// address or capture this *lexical variable* itself.
func(w typedIRProjectedArrayCheck) readonly(c *typedIRReadonlyPointerFormal)bool{
 p,f:=w.e.p,w.e.fn
 if c==nil||c.frame!=f||c.id==0||c.object==nil||w.b.Graph.captured[f.Instance][c.object]{return false}
 uses:=map[IRSpan]*ast.Ident{};ok:=true
 ast.Inspect(f.Body,func(n ast.Node)bool{
  if !ok{return false}
  switch x:=n.(type){
  case *ast.FuncLit,*ast.GoStmt,*ast.DeferStmt:ok=false;return false
  case *ast.RangeStmt:if w.b.Graph.RangeClosure(f.Instance,x)!=nil{ok=false;return false}
  case *ast.Ident:
   if w.src.Info.Uses[x]==c.object{
    sp:=p.SpanNode(x)
    if sp.File!=f.File||sp.Start>=sp.End||uses[sp]!=nil||!typedIRPrivatePointerLocalLexical(w.src,x,c.object){ok=false;return false}
    uses[sp]=x
   }
  }
  return true
 })
 if !ok||len(uses)==0{return false}
 formal:=0
 if f.Receiver==c.id{formal++}
 for _,x:=range f.Params{if x==c.id{formal++}}
 if formal!=1{return false}
 for _,frame:=range p.Functions{
  if frame==nil{return false}
  if frame!=f{
   if frame.Receiver==c.id{return false}
   for _,g:=range [][]IRSymbolID{frame.Params,frame.Results,frame.Locals,frame.Captures,frame.CapturedCells}{for _,x:=range g{if x==c.id{return false}}}
  }else{
   for _,g:=range [][]IRSymbolID{frame.Results,frame.Locals,frame.Captures,frame.CapturedCells}{for _,x:=range g{if x==c.id{return false}}}
  }
  for _,pl:=range frame.Places[1:]{if pl.Symbol==c.id&&frame!=f{return false}}
  for _,b:=range frame.Blocks[1:]{for _,i:=range b.Instrs{if i.Symbol==c.id{return false}}}
 }
 for _,captured:=range w.b.Graph.captured{if captured[c.object]{return false}}
 seen:=map[IRSpan]bool{}
 for _,pl:=range f.Places[1:]{
  if pl.Symbol!=c.id{continue}
  id:=uses[pl.Span]
  if pl.Kind!=IRPlaceSymbol||pl.Type!=c.typ||pl.Base!=0||pl.Index!=0||pl.Parent!=0||len(pl.Field)!=0||id==nil||seen[pl.Span]{return false}
  count:=0
  for _,b:=range f.Blocks[1:]{for at,i:=range b.Instrs{for _,x:=range i.Places{if x==pl.ID{
   pos:=typedIRStaticCallablePosition{b.ID,at}
   if len(i.Results)!=1||!w.load(pos,pl.ID,i.Results[0],c.typ,id)||!w.contact(pl.ID,0,pos){return false}
   count++
  }}}}
  if count!=1{return false}
  seen[pl.Span]=true
 }
 return len(seen)==len(uses)
}
// Rejoin actual one-field Go selection to the physical deref+field
// chain. The field selector is not the full outer index source span.
func(w typedIRProjectedArrayCheck) selector(s *ast.SelectorExpr,field,parent IRPlace,c *typedIRReadonlyPointerFormal)bool{
 p:=w.e.p
 id,ok:=s.X.(*ast.Ident)
 if !ok||c==nil||w.src.Info.Uses[id]!=c.object||!types.Identical(w.src.Info.TypeOf(id),c.pointer){return false}
 sel:=w.src.Info.Selections[s]
 if sel==nil||sel.Kind()!=types.FieldVal||!sel.Indirect()||!types.Identical(sel.Recv(),c.pointer)||len(sel.Index())!=1||
  field.Kind!=IRPlaceField||field.Parent!=parent.ID||field.Parent>=field.ID||field.Base!=0||field.Index!=0||field.Symbol!=0||len(field.Field)!=1||
  parent.Kind!=IRPlaceDeref||parent.Parent!=0||parent.Symbol!=0||parent.Index!=0||parent.Base==0||len(parent.Field)!=0||
  field.Span!=p.SpanNode(s)||parent.Span!=field.Span{return false}
 k:=field.Field[0]
 if k<0||k>=c.record.NumFields()||k!=sel.Index()[0]{return false}
 o:=c.record.Field(k);record,rok:=w.e.memoryShape(parent.Type)
 t,tok:=w.typ(parent.Type);ft,fok:=w.typ(field.Type)
 return o!=nil&&!o.Embedded()&&sel.Obj()==o&&w.src.Info.Uses[s.Sel]==o&&rok&&record.Kind==IRTypeStruct&&record.Go!=nil&&types.Identical(record.Go,c.record)&&
  k<len(record.Fields)&&record.Fields[k].Go==o&&!record.Fields[k].Embedded&&record.Fields[k].Type==field.Type&&tok&&types.Identical(t,c.pointer.Elem())&&
  fok&&types.Identical(ft,o.Type())&&types.Identical(w.src.Info.TypeOf(s),ft)
}
func(w typedIRProjectedArrayCheck) selectorAt(sp IRSpan)*ast.SelectorExpr{
 var x *ast.SelectorExpr;count:=0
 ast.Inspect(w.e.fn.Body,func(n ast.Node)bool{if a,ok:=n.(*ast.SelectorExpr);ok&&w.e.p.SpanNode(a)==sp{x=a;count++};return true})
 if count!=1{return nil};return x
}

func typedIRProjectedArrayValueProof(e irRustEmitter,i IRInstr,legacy string)*typedIRProjectedArrayProof{
 p,f,q:=e.p,e.fn,e.interfaces
 // Cheap structural rejection before any whole-program/source proof.
 if p==nil||p.Compiler==nil||f==nil||q==nil||i.Op!=IRLoad||len(i.Places)!=1||i.Places[0]==0||int(i.Places[0])>=len(f.Places){return nil}
 candidate:=f.Places[i.Places[0]]
 if candidate.Kind!=IRPlaceIndex||candidate.Parent==0||int(candidate.Parent)>=len(f.Places)||f.Places[candidate.Parent].Kind!=IRPlaceField{return nil}
 if !typedIRImmediateFieldStoreOrdinary(e)||len(p.Functions)>128||len(p.Compiler.files)!=0||
  e.byteRegion!=nil&&e.byteRegion.owner==f||e.sharedPointers!=nil||e.frozenArrays!=nil||e.sharedScalarArrays!=nil||e.recursiveSlices!=nil||e.recursiveCallables!=nil||
  e.complexScalars||e.fmtRecovery!=nil||e.recoverPlan!=nil||e.negativeShift!=nil||e.functionHasDefer()||
  p.checkSourceSnapshot()!=nil||verifyTypedIR(p)!=nil{return nil}
 b:=q.familyBindings
 src,candidates:=typedIRReadonlyPointerCandidates(e,b,f)
 if src==nil||len(candidates)==0{return nil}
 w:=typedIRProjectedArrayCheck{e,src,b}
 pos:=typedIRStaticCallablePosition{e.block,e.instructionIndex}
 actual,ok:=w.row(pos)
 if !ok||!reflect.DeepEqual(actual,i)||i.Op!=IRLoad||!typedIRFieldStoreNoExtras(i)||len(i.Inputs)!=0||len(i.Places)!=1||len(i.Results)!=1{return nil}
 outer,ok:=w.place(i.Places[0])
 if !ok||outer.Kind!=IRPlaceIndex||outer.Parent==0||outer.Parent>=outer.ID||outer.Base!=0||outer.Index==0||outer.Symbol!=0||len(outer.Field)!=0||i.Type!=outer.Type{return nil}
 field,ok:=w.place(outer.Parent);if !ok{return nil}
 parent,ok:=w.place(field.Parent);if !ok{return nil}
 var x *ast.IndexExpr;count:=0
 ast.Inspect(f.Body,func(n ast.Node)bool{if a,ok:=n.(*ast.IndexExpr);ok&&p.SpanNode(a)==i.Span{x=a;count++};return true})
 if count!=1||x==nil||outer.Span!=i.Span||!w.load(pos,outer.ID,i.Results[0],outer.Type,x)||!w.result(i.Results[0],pos){return nil}
 s,ok:=x.X.(*ast.SelectorExpr);if !ok{return nil}
 id,ok:=s.X.(*ast.Ident);if !ok{return nil}
 obj,ok:=src.Info.Uses[id].(*types.Var);if !ok{return nil}
 c:=candidates[b.locals[f.Instance][obj]]
 if c==nil||!w.selector(s,field,parent,c)||!w.readonly(c){return nil}
 arrType,ok:=w.typ(field.Type);if !ok{return nil}
 arr,ok:=types.Unalias(arrType).(*types.Array);if !ok||arr.Len()!=256{return nil}
 if _,ok:=arr.Elem().Underlying().(*types.Signature);!ok{return nil}
 arrIR,ok:=e.memoryShape(field.Type);elemType,eok:=w.typ(outer.Type)
 elemShape,eshape:=e.memoryShape(outer.Type);rust,rerr:=e.rustType(outer.Type)
 if !ok||arrIR.Kind!=IRTypeArray||arrIR.Len!=256||arrIR.Elem!=outer.Type||!eok||!types.Identical(elemType,arr.Elem())||!types.Identical(src.Info.TypeOf(x),elemType)||
  !eshape||elemShape.Kind!=IRTypeSignature||rerr!=nil||!strings.HasPrefix(rust,"crate::go_callable::Func<"){return nil}
 if int(outer.Index)>=len(f.Values)||int(parent.Base)>=len(f.Values)||!types.Identical(src.Info.TypeOf(x.Index),types.Typ[types.Uint8]){return nil}
 bt:=f.Values[outer.Index].Type
 checked,bok:=w.typ(bt);if !bok||!types.Identical(checked,types.Typ[types.Uint8])||!w.value(outer.Index,bt,x.Index){return nil}
 a:=&typedIRProjectedArrayProof{frame:f,owner:obj,selector:s,outer:x,receiver:c.id,deref:parent.ID,field:field.ID,terminal:outer.ID,result:i.Results[0],pointer:parent.Base,index:outer.Index,terminalRow:pos,fieldNumber:field.Field[0]}
 prev:=func(n int)typedIRStaticCallablePosition{return typedIRStaticCallablePosition{pos.block,pos.index-n}}
 switch y:=x.Index.(type){
 case *ast.Ident:
  if _,ok:=w.localLoad(y,prev(1),outer.Index,bt,outer.ID,true);!ok{return nil}
  a.indexRow=prev(1);a.receiverRow=prev(2)
 case *ast.IndexExpr:
  // Preserve the actual earlier potentially faulting []byte sample.
  // No arbitrary subscript evaluation or resampling in this profile.
  data,dok:=y.X.(*ast.Ident);ix,iok:=y.Index.(*ast.Ident)
  op,rok:=w.row(prev(1))
  if !dok||!iok||!rok||len(op.Places)!=1{return nil}
  in,ok:=w.place(op.Places[0])
  if !ok||in.Kind!=IRPlaceIndex||in.Parent!=0||in.Base==0||in.Index==0||in.Symbol!=0||len(in.Field)!=0||in.Type!=bt||
   in.Span!=p.SpanNode(y)||!w.load(prev(1),in.ID,outer.Index,bt,y)||!w.contact(in.ID,0,prev(1))||
   !w.sampled(outer.Index,prev(1),outer.ID,true)||int(in.Base)>=len(f.Values)||int(in.Index)>=len(f.Values){return nil}
  dt,it:=f.Values[in.Base].Type,f.Values[in.Index].Type
  dgt,dok:=w.typ(dt);igt,iok:=w.typ(it)
  sl,sok:=types.Unalias(dgt).(*types.Slice)
  if !dok||!iok||!sok||!types.Identical(sl.Elem(),types.Typ[types.Uint8])||!types.Identical(igt,types.Typ[types.Int]){return nil}
  if _,ok:=w.localLoad(data,prev(3),in.Base,dt,in.ID,false);!ok{return nil}
  if _,ok:=w.localLoad(ix,prev(2),in.Index,it,in.ID,true);!ok{return nil}
  a.nested=true;a.innerPlace=in.ID;a.indexRow=prev(1);a.innerBaseRow=prev(3);a.innerIndexRow=prev(2);a.receiverRow=prev(4)
 default:return nil
 }
 if n,ok:=w.localLoad(id,a.receiverRow,parent.Base,c.typ,parent.ID,false);!ok||n!=c.id{return nil}
 if !w.contact(parent.ID,field.ID,pos)||!w.contact(field.ID,outer.ID,pos)||!w.contact(outer.ID,0,pos){return nil}
 // A different nil-versus-index-fault ordering must never be legalized
 // by the new runtime read. Require one *successful* original physical
 // int-field load of this very readonly receiver on every entry path
 // to the sampled outer receiver (in both direct and nested cases).
 found:=false
 for _,bl:=range f.Blocks[1:]{for at,r:=range bl.Instrs{
  prior:=typedIRStaticCallablePosition{bl.ID,at}
  if r.Op!=IRLoad||len(r.Places)!=1||len(r.Results)!=1||at<1||!typedIRStaticCallableDominates(f,prior,a.receiverRow){continue}
  pl,ok:=w.place(r.Places[0]);if !ok||pl.Kind!=IRPlaceField||pl.Parent==0{continue}
  deref,ok:=w.place(pl.Parent);if !ok{continue}
  t,ok:=w.typ(pl.Type);if !ok||!types.Identical(t,types.Typ[types.Int]){continue}
  priorSel:=w.selectorAt(r.Span)
  if priorSel==nil||!w.selector(priorSel,pl,deref,c)||!w.load(prior,pl.ID,r.Results[0],pl.Type,priorSel)||
   !w.contact(deref.ID,pl.ID,prior)||!w.contact(pl.ID,0,prior){continue}
  pr,ok:=priorSel.X.(*ast.Ident);if !ok{continue}
  sample:=typedIRStaticCallablePosition{bl.ID,at-1}
  if n,ok:=w.localLoad(pr,sample,deref.Base,c.typ,deref.ID,false);!ok||n!=c.id{continue}
  if !found{a.priorRow=prior;a.priorReceiverRow=sample;found=true}
 }}
 if !found{return nil}
 // Check the actual ordinary renderer without granting any new output.
 index,err:=e.memoryIndex(outer.Index);if err!=nil{return nil}
 record,ok:=e.memoryShape(parent.Type);if !ok||a.fieldNumber>=len(record.Fields){return nil}
 name:=e.memoryFieldName(a.fieldNumber,record.Fields[a.fieldNumber].Name)
 ptr:="("+e.value(parent.Base)+").deref_place()"
 wantLegacy:=fmt.Sprintf("(crate::go_memory::Array::index_place(&((%s).field(%d, |v| &v.%s, |v| &mut v.%s)), %s)).load()",ptr,a.fieldNumber,name,name,index)
 if legacy!=wantLegacy||p.checkSourceSnapshot()!=nil||verifyTypedIR(p)!=nil||len(p.Compiler.files)!=0{return nil}
 a.fieldName=name;a.indexText=index;a.legacy=legacy
 return a
}

