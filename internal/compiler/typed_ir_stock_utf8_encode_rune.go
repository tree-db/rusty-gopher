package compiler

import (
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "reflect"
)

// Only the observed ordinary fresh local descriptor is admitted. Its visible
// length is a checked constant >=4, and the one actual descriptor store
// dominates the sampled direct load in this same physical block. Descriptor
// copies may share its backing bytes; they cannot rebind the local slot.
func (u *typedIRUTF8Provider) encodeRune(f *IRFunction,i IRInstr,obj *types.Func)(string,error){
 fail:=func()(string,error){return "",irUnsupported(i.Span,"unicode/utf8 EncodeRune requires a proved fresh local four-visible-byte buffer")}
 if u==nil||u.transaction==nil||obj==nil||f==nil{return fail()}
 s:=u.transaction;p:=s.program;b:=s.bindings
 if p==nil||b==nil||b.Program!=p||b.Graph==nil||obj.Name()!="EncodeRune"||obj.Pkg()!=u.owner||u.owner.Scope().Lookup("EncodeRune")!=obj||
  f.Decl==nil||f.Decl.Type==nil||f.Decl.Type.TypeParams!=nil||f.Body==nil||f.Closure!=0||f.Receiver!=0||f.InitOwner||len(f.Captures)!=0||len(f.CapturedCells)!=0||
  len(i.Inputs)!=2||len(i.Results)!=1||i.Type==0||int(i.Type)>=len(p.Types){return fail()}
 byteSlice:=types.NewSlice(types.Typ[types.Byte]);runeType:=types.Typ[types.Int32];intType:=types.Typ[types.Int]
 declared,callable:=typedIRStockFunctionSignatures(obj,p.Types[i.Type].Go)
 if !irStdSignature(declared,false,[]types.Type{byteSlice,runeType},[]types.Type{intType})||!types.Identical(declared,callable)||typedIRParamLen(declared.TypeParams())!=0{return fail()}
 for n,want:=range []types.Type{byteSlice,runeType,intType}{
  id:=i.Results[0];if n<2{id=i.Inputs[n]}
  t,e:=irInterfaceValueType(p,f,id);if e!=nil||!types.Identical(t,want){return fail()}
 }
 if e:=s.checkExternalInstance(i);e!=nil{return "",e}
 source:=p.SourcePackage(f.Package);if source==nil||source.Info==nil||source.Type==nil{return fail()}
 var call *ast.CallExpr
 callCount:=0
 ast.Inspect(f.Body,func(n ast.Node)bool{
  if _,nested:=n.(*ast.FuncLit);nested{return false}
  c,ok:=n.(*ast.CallExpr);if !ok||p.SpanNode(c)!=i.Span{return true}
  callCount++;call=c;return true
 })
 if callCount!=1||call==nil||len(call.Args)!=2||call.Ellipsis.IsValid(){return fail()}
 sel,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr);if !ok||source.Info.Uses[sel.Sel]!=obj{return fail()}
 ref,ok:=b.Graph.Resolve(f.Instance,call.Fun);if !ok||ref.Origin!=obj||ref.Instance!=i.Instance{return fail()}
 id,ok:=ast.Unparen(call.Args[0]).(*ast.Ident);if !ok{return fail()}
 v,ok:=source.Info.Uses[id].(*types.Var);if !ok||v.Pkg()!=source.Type||!types.Identical(v.Type(),byteSlice)||!types.Identical(source.Info.TypeOf(call.Args[1]),runeType){return fail()}
 slot:=b.locals[f.Instance][v]
 if slot==0||int(slot)>=len(p.Symbols)||p.Symbols[slot].Object!=v{return fail()}
 var declaration *ast.AssignStmt
 var makeCall *ast.CallExpr
 var lhs *ast.Ident
 fresh:=true
 // Never permit a nested closure or an address of this descriptor slot.
 // Direct value copies (including the ordinary alias from the neutral
 // witness) preserve backing identity and cannot change this header.
 ast.Inspect(f.Body,func(n ast.Node)bool{
  if !fresh{return false}
  if nested,ok:=n.(*ast.FuncLit);ok{
   ast.Inspect(nested,func(q ast.Node)bool{if x,ok:=q.(*ast.Ident);ok&&source.Info.Uses[x]==v{fresh=false};return fresh})
   return false
  }
  if un,ok:=n.(*ast.UnaryExpr);ok&&un.Op==token.AND{
   if x,ok:=ast.Unparen(un.X).(*ast.Ident);ok&&source.Info.Uses[x]==v{fresh=false;return false}
  }
  a,ok:=n.(*ast.AssignStmt);if !ok{return true}
  for _,x:=range a.Lhs{
   target,ok:=ast.Unparen(x).(*ast.Ident);if !ok||source.Info.Uses[target]!=v&&source.Info.Defs[target]!=v{continue}
   if declaration!=nil||a.Tok!=token.DEFINE||source.Info.Defs[target]!=v||len(a.Lhs)!=1||len(a.Rhs)!=1{fresh=false;return false}
   c,ok:=ast.Unparen(a.Rhs[0]).(*ast.CallExpr);if !ok||len(c.Args)!=2||c.Ellipsis.IsValid(){fresh=false;return false}
   builtin,ok:=c.Fun.(*ast.Ident);if !ok||source.Info.Uses[builtin]!=types.Universe.Lookup("make")||!types.Identical(source.Info.TypeOf(c),byteSlice){fresh=false;return false}
   if _,ok:=ast.Unparen(c.Args[1]).(*ast.BasicLit);!ok{fresh=false;return false}
   declaration,makeCall,lhs=a,c,target
  }
  return true
 })
 if !fresh||declaration==nil||makeCall==nil||lhs==nil{return fail()}
 val:=source.Info.Types[ast.Unparen(makeCall.Args[1])].Value
 if val==nil||val.Kind()!=constant.Int{return fail()}
 length,ok:=constant.Int64Val(val);if !ok||length<4{return fail()}

 // Exact actual call location, not an independently constructed or
 // retargeted instruction with a similar signature.
 callBlock:=IRBlockID(0);callRow:=-1;count:=0
 for _,bb:=range f.Blocks[1:]{for row,op:=range bb.Instrs{
  if reflect.DeepEqual(op,i){callBlock=bb.ID;callRow=row;count++}
 }}
 if count!=1||callBlock==0{return fail()}
 load,lp,ok:=typedIRStockSearchProducer(f,i.Inputs[0])
 if !ok||load.Op!=IRLoad||len(load.Inputs)!=0||len(load.Places)!=1||load.Span!=p.SpanNode(id)||lp.block!=callBlock||lp.index>=callRow{return fail()}
 rid,ok:=ast.Unparen(call.Args[1]).(*ast.Ident);if !ok{return fail()}
 rv,ok:=source.Info.Uses[rid].(*types.Var);if !ok||rv.Pkg()!=source.Type||!types.Identical(rv.Type(),runeType){return fail()}
 runeSlot:=b.locals[f.Instance][rv];if runeSlot==0||int(runeSlot)>=len(p.Symbols)||p.Symbols[runeSlot].Object!=rv{return fail()}
 rune,rp,ok:=typedIRStockSearchProducer(f,i.Inputs[1]);if !ok||rune.Op!=IRLoad||len(rune.Inputs)!=0||len(rune.Places)!=1||rune.Span!=p.SpanNode(rid)||rp.block!=callBlock||rp.index<=lp.index||rp.index>=callRow{return fail()}
 ridPlace:=rune.Places[0];if ridPlace==0||int(ridPlace)>=len(f.Places){return fail()};rpl:=f.Places[ridPlace]
 if rpl.ID!=ridPlace||rpl.Kind!=IRPlaceSymbol||rpl.Symbol!=runeSlot||rpl.Parent!=0||rpl.Base!=0||rpl.Index!=0||len(rpl.Field)!=0||rpl.Span!=p.SpanNode(rid)||rpl.Type==0||int(rpl.Type)>=len(p.Types)||!types.Identical(p.Types[rpl.Type].Go,runeType){return fail()}
 plainPlace:=func(pid IRPlaceID)bool{
  if pid==0||int(pid)>=len(f.Places){return false};pl:=f.Places[pid]
  return pl.ID==pid&&pl.Kind==IRPlaceSymbol&&pl.Symbol==slot&&pl.Parent==0&&pl.Base==0&&pl.Index==0&&len(pl.Field)==0&&pl.Type!=0&&int(pl.Type)<len(p.Types)&&types.Identical(p.Types[pl.Type].Go,byteSlice)
 }
 if !plainPlace(load.Places[0])||f.Places[load.Places[0]].Span!=p.SpanNode(id){return fail()}
 // The checked lexical slot is distinct from loads of its backing
 // descriptor. Reject every alternate physical use of the slot,
 // including addresses, rebinds, projections and captures.
 related:=map[IRPlaceID]bool{}
 for _,pl:=range f.Places[1:]{if pl.Symbol==slot{if !plainPlace(pl.ID){return fail()};related[pl.ID]=true}}
 for _,pl:=range f.Places[1:]{if related[pl.Parent]{return fail()}}
 if !related[load.Places[0]]{return fail()}
 declareRow,storeRow:=-1,-1
 var store IRInstr
 for _,bb:=range f.Blocks[1:]{for row,op:=range bb.Instrs{
  if op.Symbol==slot{
   if op.Op!=IRDeclare||declareRow>=0||bb.ID!=callBlock||op.Span!=p.SpanNode(declaration)||op.Type!=load.Type||len(op.Inputs)+len(op.Results)+len(op.Places)!=0{return fail()}
   declareRow=row
  }
  for _,place:=range op.Places{if !related[place]{continue}
   switch op.Op{
   case IRLoad:
    if len(op.Places)!=1||len(op.Results)!=1||len(op.Inputs)!=0{return fail()}
   case IRStore:
    if storeRow>=0||bb.ID!=callBlock||len(op.Places)!=1||len(op.Inputs)!=1||len(op.Results)!=0||op.Span!=p.SpanNode(declaration)||f.Places[place].Span!=p.SpanNode(lhs){return fail()}
    storeRow=row;store=op
   default:return fail()
   }
  }
 }}
 if declareRow<0||storeRow<=declareRow||storeRow>=lp.index{return fail()}
 mk,mp,ok:=typedIRStockSearchProducer(f,store.Inputs[0])
 if !ok||mk.Op!=IRMake||mk.Span!=p.SpanNode(makeCall)||mp.block!=callBlock||mp.index>=declareRow||len(mk.Inputs)!=1||len(mk.Places)!=0||mk.Symbol==0||int(mk.Symbol)>=len(p.Symbols)||p.Symbols[mk.Symbol].Object!=types.Universe.Lookup("make")||mk.Type==0||int(mk.Type)>=len(p.Types)||!types.Identical(p.Types[mk.Type].Go,byteSlice){return fail()}
 lit,cp,ok:=typedIRStockSearchProducer(f,mk.Inputs[0])
 if !ok||lit.Op!=IRConst||lit.Span!=p.SpanNode(makeCall.Args[1])||cp.block!=callBlock||cp.index>=mp.index||lit.Constant==nil||lit.Constant.Kind()!=constant.Int||len(lit.Inputs)+len(lit.Places)!=0{return fail()}
 value,ok:=constant.Int64Val(lit.Constant);if !ok||value!=length{return fail()}
 return "encode_rune",nil
}

// Exact selected Go EncodeRune + encodeRuneNonASCII width/byte operations.
// The existing shared Slice::set stores in visible backing positions; the
// fresh descriptor proof guarantees four accessible bytes, and no writes
// are made beyond the returned width. A copied descriptor sees each store.
const typedIRUTF8EncodeRuneRuntime = `
pub(crate) fn encode_rune(bytes: &crate::go_memory::Slice<u8>, rune: i32) -> i64 {
    let i = rune as u32;
    if i <= 0x7f {
        bytes.set(0, i as u8);
        return 1;
    }
    if i <= 0x7ff {
        bytes.set(0, 0xc0 | (i >> 6) as u8);
        bytes.set(1, 0x80 | (i as u8 & 0x3f));
        return 2;
    }
    if i < 0xd800 || (i > 0xdfff && i <= 0xffff) {
        bytes.set(0, 0xe0 | (i >> 12) as u8);
        bytes.set(1, 0x80 | ((i >> 6) as u8 & 0x3f));
        bytes.set(2, 0x80 | (i as u8 & 0x3f));
        return 3;
    }
    if i > 0xffff && i <= 0x10ffff {
        bytes.set(0, 0xf0 | (i >> 18) as u8);
        bytes.set(1, 0x80 | ((i >> 12) as u8 & 0x3f));
        bytes.set(2, 0x80 | ((i >> 6) as u8 & 0x3f));
        bytes.set(3, 0x80 | (i as u8 & 0x3f));
        return 4;
    }
    bytes.set(0, 0xef);
    bytes.set(1, 0xbf);
    bytes.set(2, 0xbd);
    3
}
`
