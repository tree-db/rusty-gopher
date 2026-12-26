package compiler

import (
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "testing"
)

// Preserve the actual checked receiver expression/whole place identity
// across the new direct explicit receipt. Each mutant retains the same
// checked source span and Go type, and (except the explicit swapped
// address instruction control) the original physical place ID. Restore
// the actual program before rechecking/emission.
func TestTypedIRExplicitMethodReceiverStorageIdentity(t *testing.T){
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,`package main
type Ledger struct{ Rows map[int]int }
func(l Ledger) Add(n int)int{l.Rows[1]+=n;return l.Rows[1]}
type Holder struct{ Left,Right Ledger }
type LedgerPtr *Ledger
type HolderPtr *Holder
type LedgerArrayPtr *[2]Ledger
type Buffer struct{ Items []int }
func(b *Buffer) Shift(n int)int{b.Items[0]+=n;return b.Items[0]}
func worker(out chan any){out<-uint16(6)}
func main(){
 first:=Ledger{Rows:map[int]int{1:2}}
 other:=Ledger{Rows:map[int]int{1:4}}
 h:=Holder{Left:first,Right:other}
 seq:=[]Ledger{first,other}
 indexA,indexB:=0,1
 table:=map[int]Ledger{1:first,2:other}
 holderPtr:=&h
 arr:=[2]Ledger{first,other};arrPtr:=&arr
 ptr:=&first; alternate:=&other
 namedPtr:=LedgerPtr(&first); namedAlternate:=LedgerPtr(&other)
 namedHolder:=HolderPtr(&h)
 namedArray:=LedgerArrayPtr(&arr)
 buf1:=Buffer{Items:[]int{3}}
 buf2:=Buffer{Items:[]int{5}}
 bufs:=[]Buffer{{Items:[]int{7}},{Items:[]int{9}}}
 out:=make(chan any,1);go worker(out)
 a:=Ledger.Add(first,1)
 b:=Ledger.Add(other,1)
 c:=Ledger.Add(h.Left,1)
 d:=Ledger.Add(seq[0],1)
 e:=Ledger.Add(*ptr,1)
 f:=Ledger.Add(*alternate,1)
 g:=(*Buffer).Shift(&buf1,1)
 h2:=(*Buffer).Shift(&buf2,1)
 i:=(*Buffer).Shift(&bufs[0],1)
 j:=Ledger.Add(seq[indexA],1)
 k:=Ledger.Add(seq[indexB],1)
 m:=Ledger.Add(table[1],1)
 n:=Ledger.Add(holderPtr.Right,1)
 o:=Ledger.Add(arr[0],1)
 z:=Ledger.Add(arrPtr[1],1)
 np:=Ledger.Add(*namedPtr,1)
 na:=Ledger.Add(*namedAlternate,1)
 nh:=Ledger.Add(namedHolder.Right,1)
 ni:=Ledger.Add(namedArray[0],1)
 println(a,b,c,d,e,f,g,h2,i,j,k,m,n,o,z,np,na,nh,ni,(<-out).(uint16))
}
`)
 entry:=p.Function(p.Entry)
 if entry==nil{t.Fatal("actual entry missing")}
 newIndex:=func()*typedIRStaticCallableIndex{
  x:=newTypedIRStaticCallableIndex(b,entry,newTypedIRRecursiveMethodFileIndex(p))
  if x==nil{t.Fatal("actual checked entry index missing")};return x
 }
 index:=newIndex()
 source:=index.base.source
 slots:=map[string]IRSymbolID{}
 for _,id:=range entry.Locals{if obj,ok:=p.Symbols[id].Object.(*types.Var);ok{if slots[obj.Name()]!=0{t.Fatal("duplicate source local")};slots[obj.Name()]=id}}
 type actualCall struct{
  call,receiver IRInstr
  at,receiverAt typedIRStaticCallablePosition
  place IRPlaceID
 }
 calls:=map[string]actualCall{}
 for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
  if i.Op!=IRCall||i.Callee==0{continue}
  edge,ok:=typedIRRegionImmediateExplicitMethod(b,entry,i,index)
  if !ok||edge==nil||edge.target==nil||edge.invocation!=(typedIRStaticCallablePosition{block.ID,j}){t.Fatal("authentic explicit receiver projection not proved")}
  arg:=ast.Unparen(edge.source.Args[0]);key:=""
  checkedIdent:=func(e ast.Expr)*ast.Ident{
   id,ok:=ast.Unparen(e).(*ast.Ident)
   if !ok||slots[id.Name]==0||source.Info.Uses[id]!=p.Symbols[slots[id.Name]].Object{t.Fatal("actual checked source receiver object differs")}
   return id
  }
  indexName:=func(e ast.Expr)string{
   switch v:=ast.Unparen(e).(type){
   case *ast.BasicLit:return v.Value
   case *ast.Ident:return checkedIdent(v).Name
   }
   t.Fatal("unexpected actual receiver index");return ""
  }
  switch e:=arg.(type){
  case *ast.Ident:key=checkedIdent(e).Name
  case *ast.SelectorExpr:key=checkedIdent(e.X).Name+"."+e.Sel.Name
  case *ast.IndexExpr:key=checkedIdent(e.X).Name+"["+indexName(e.Index)+"]"
  case *ast.StarExpr:key="*"+checkedIdent(e.X).Name
  case *ast.UnaryExpr:
   if e.Op!=token.AND{t.Fatal("actual explicit address source differs")}
   switch a:=ast.Unparen(e.X).(type){
   case *ast.Ident:key="&"+checkedIdent(a).Name
   case *ast.IndexExpr:key="&"+checkedIdent(a.X).Name+"["+indexName(a.Index)+"]"
   default:t.Fatal("unexpected actual explicit address operand")}
  default:t.Fatal("unexpected actual checked storage expression")
  }
  v:=i.Inputs[0];producer,ok:=index.producer(v)
  if !ok||len(producer.Places)!=1||key==""||calls[key].place!=0{t.Fatal("actual exact receiver producer/physical place missing",key)}
  calls[key]=actualCall{call:i,receiver:producer,at:edge.invocation,receiverAt:index.positions[v],place:producer.Places[0]}
 }}
 want:=[]string{"first","other","h.Left","seq[0]","*ptr","*alternate","&buf1","&buf2","&bufs[0]",
  "seq[indexA]","seq[indexB]","table[1]","holderPtr.Right","arr[0]","arrPtr[1]",
  "*namedPtr","*namedAlternate","namedHolder.Right","namedArray[0]"}
 if len(calls)!=len(want){t.Fatal("actual complete positive storage-projection source roster differs",len(calls))}
 for _,key:=range want{if calls[key].place==0{t.Fatal("actual positive receiver expression missing",key)}}
 // Defined-pointer source types retain their nominal identity on
 // the evaluated base SSA even though their physical projection uses
 // the underlying pointer shape.
 for _,row:=range []struct{key,slot string;parent bool}{
  {"*namedPtr","namedPtr",false},{"*namedAlternate","namedAlternate",false},
  {"namedHolder.Right","namedHolder",true},{"namedArray[0]","namedArray",true},
 }{
  pl:=entry.Places[calls[row.key].place]
  if row.parent{if pl.Parent==0{t.Fatal("actual defined-pointer parent projection missing",row.key)};pl=entry.Places[pl.Parent]}
  if pl.Kind!=IRPlaceDeref||pl.Base==0{t.Fatal("actual defined-pointer deref projection missing",row.key)}
  wantType:=typedIRMethodSiteType(p,p.Symbols[slots[row.slot]].Type)
  named,ok:=types.Unalias(wantType).(*types.Named)
  if !ok{t.Fatal("actual source pointer type is not defined",row.slot)}
  if _,ok:=named.Underlying().(*types.Pointer);!ok{t.Fatal("actual defined pointer shape missing",row.slot)}
  base,ok:=index.producer(pl.Base)
  if !ok||base.Op!=IRLoad||len(base.Places)!=1||entry.Places[base.Places[0]].Symbol!=slots[row.slot]||
     !types.Identical(typedIRMethodSiteValueType(p,entry,pl.Base),wantType){
   t.Fatal("actual nominal defined-pointer base lost checked storage/type identity",row.slot)
  }
 }
 // All authentic actual expression sites must independently obtain
 // ordinary effect authority, not merely a correctly shaped operand.
 edges,targets,ok:=typedIRRegionImmediateMethods(b)
 if !ok||len(edges)!=38||len(targets)!=2{t.Fatal("actual original explicit projection effects missing")}
 plan,e:=prepareTypedIRSharedPointers(p,q)
 if e!=nil||plan==nil||plan.region==nil||!plan.emptyInterface{t.Fatal("actual ordinary projection/shared worker split missing",e)}
 for _,c:=range calls{if !plan.region.at(entry,c.at.block,c.at.index,c.call){t.Fatal("actual authentic receiver site not ordinary")}}
 // Every deliberately altered proof is tested using a new actual
 // producer/source index, with original complete physical rows
 // restored before any assertion, verifier or later case.
 rejected:=func(name,key string,mutate func()func()){
  t.Helper()
  restore:=mutate()
  badIndex:=newTypedIRStaticCallableIndex(b,entry,newTypedIRRecursiveMethodFileIndex(p))
  edge,pass:=typedIRRegionImmediateExplicitMethod(b,entry,calls[key].call,badIndex)
  restore()
  if badIndex==nil{t.Fatal("same typed/span mutation unexpectedly broke unrelated physical census",name)}
  if pass||edge!=nil{t.Fatal("wrong same-typed source receiver storage gained explicit method authority",name)}
  if err:=verifyTypedIR(p);err!=nil{t.Fatal("actual original physical program not restored",name,err)}
  clean,ok:=typedIRRegionImmediateExplicitMethod(b,entry,calls[key].call,newIndex())
  if !ok||clean==nil{t.Fatal("authentic original receipt lost after restoration",name)}
 }
 symbolSwap:=func(id IRPlaceID,other IRSymbolID)func(){
  if id==0||int(id)>=len(entry.Places)||other==0{t.Fatal("invalid actual same-type symbol control")}
  old:=entry.Places[id]
  if old.Kind!=IRPlaceSymbol||old.Symbol==0||old.Symbol==other||old.Type!=p.Symbols[other].Type||
     !types.Identical(typedIRMethodSiteType(p,p.Symbols[old.Symbol].Type),typedIRMethodSiteType(p,p.Symbols[other].Type)){
   t.Fatal("mutation must substitute a different same-typed actual source object")
  }
  bad:=old;bad.Symbol=other;entry.Places[id]=bad
  return func(){entry.Places[id]=old}
 }
 rejected("other-same-typed-original-local","first",func()func(){return symbolSwap(calls["first"].place,slots["other"])})
 // Preserve the exact address producer span and original place ID,
 // but substitute another original same-typed local object.
 rejected("other-same-typed-explicit-address-root","&buf1",func()func(){return symbolSwap(calls["&buf1"].place,slots["buf2"])})
 rejected("different-actual-address-place-same-producer-span","&buf1",func()func(){
  c:=calls["&buf1"];pos:=c.receiverAt;old:=entry.Blocks[pos.block].Instrs[pos.index]
  other:=calls["&buf2"].place
  if old.Op!=IRAddress||len(old.Places)!=1||other==old.Places[0]||entry.Places[other].Type!=entry.Places[old.Places[0]].Type{
   t.Fatal("actual alternate same-typed address place missing")
  }
  bad:=old;bad.Places=[]IRPlaceID{other};entry.Blocks[pos.block].Instrs[pos.index]=bad
  return func(){entry.Blocks[pos.block].Instrs[pos.index]=old}
 })
 fieldSwap:=func(id IRPlaceID,want,badIndex int)func(){
  old:=entry.Places[id]
  if old.Kind!=IRPlaceField||len(old.Field)!=1||old.Field[0]!=want||old.Parent==0{t.Fatal("actual direct field projection missing")}
  base:=typedIRMethodSiteType(p,entry.Places[old.Parent].Type)
  record,ok:=types.Unalias(base).Underlying().(*types.Struct)
  if !ok||record.NumFields()!=2||!types.Identical(record.Field(0).Type(),record.Field(1).Type()){t.Fatal("actual neighboring same-typed field missing")}
  bad:=old;bad.Field=[]int{badIndex};entry.Places[id]=bad
  return func(){entry.Places[id]=old}
 }
 rejected("different-same-typed-field-projection","h.Left",func()func(){return fieldSwap(calls["h.Left"].place,0,1)})
 rejected("different-field-through-exact-implicit-pointer-dereference","holderPtr.Right",func()func(){return fieldSwap(calls["holderPtr.Right"].place,1,0)})
 indexSwap:=func(id IRPlaceID,want,badValue int64)func(){
  pl:=entry.Places[id]
  if pl.Kind!=IRPlaceIndex||pl.Index==0{t.Fatal("actual index projection missing")}
  fresh:=newIndex();pos:=fresh.positions[pl.Index];old,ok:=fresh.producer(pl.Index)
  if !ok||old.Op!=IRConst||old.Constant==nil{t.Fatal("actual checked constant index control missing")}
  n,ok:=constant.Int64Val(old.Constant)
  if !ok||n!=want{t.Fatal("actual original index differs")}
  bad:=old;bad.Constant=constant.MakeInt64(badValue)
  entry.Blocks[pos.block].Instrs[pos.index]=bad
  return func(){entry.Blocks[pos.block].Instrs[pos.index]=old}
 }
 rejected("different-same-type-index-constant","seq[0]",func()func(){return indexSwap(calls["seq[0]"].place,0,1)})
 rejected("different-explicit-address-index-constant","&bufs[0]",func()func(){return indexSwap(calls["&bufs[0]"].place,0,1)})
 rejected("different-map-key-constant","table[1]",func()func(){return indexSwap(calls["table[1]"].place,1,2)})
 rejected("different-array-index-constant","arr[0]",func()func(){return indexSwap(calls["arr[0]"].place,0,1)})
 rejected("different-pointer-array-index-constant","arrPtr[1]",func()func(){return indexSwap(calls["arrPtr[1]"].place,1,0)})
 rejected("different-same-typed-index-variable","seq[indexA]",func()func(){
  pl:=entry.Places[calls["seq[indexA]"].place]
  fresh:=newIndex();op,ok:=fresh.producer(pl.Index)
  if !ok||op.Op!=IRLoad||len(op.Places)!=1{t.Fatal("actual index variable load missing")}
  return symbolSwap(op.Places[0],slots["indexB"])
 })
 rejected("different-same-typed-dereference-base","*ptr",func()func(){
  pl:=entry.Places[calls["*ptr"].place]
  if pl.Kind!=IRPlaceDeref||pl.Base==0{t.Fatal("actual original dereference place missing")}
  fresh:=newIndex();op,ok:=fresh.producer(pl.Base)
  if !ok||op.Op!=IRLoad||len(op.Places)!=1{t.Fatal("actual pointer base load missing")}
  return symbolSwap(op.Places[0],slots["alternate"])
 })
 rejected("different-same-nominal-defined-pointer-dereference","*namedPtr",func()func(){
  pl:=entry.Places[calls["*namedPtr"].place]
  if pl.Kind!=IRPlaceDeref||pl.Base==0{t.Fatal("actual defined-pointer deref place missing")}
  fresh:=newIndex();op,ok:=fresh.producer(pl.Base)
  if !ok||op.Op!=IRLoad||len(op.Places)!=1{t.Fatal("actual defined pointer base load missing")}
  return symbolSwap(op.Places[0],slots["namedAlternate"])
 })
 repaired,targets,ok:=typedIRRegionImmediateMethods(b)
 if !ok||len(repaired)!=38||len(targets)!=2{t.Fatal("restored actual explicit effect roster differs")}
 if err:=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
}
