package compiler

import (
 "fmt"
 "go/ast"
 "go/token"
 "go/types"
 "sort"
 "slices"
 "strings"
)

// A comparison is owned by its actual checked Go expression and the two
// evaluated IR values. Do not install equality on every erased Rust value.
// Calls/captures/global headers, unbounded aggregate/nested/reference values,
// and even locally comparable pointers stay outside this first direct proof.
type typedIRSharedEqualKey struct{f *IRFunction; b IRBlockID; j int}
type typedIRSharedEqualSite struct{ins IRInstr; common []IRTypeID}
type typedIRSharedEqualPlan struct{sites map[typedIRSharedEqualKey]typedIRSharedEqualSite}
type typedIRSharedEqualAtom struct{tags map[IRTypeID]bool;recv bool}
func typedIREqUnion(a *typedIRSharedEqualAtom,b typedIRSharedEqualAtom){
 if a.tags==nil{a.tags=map[IRTypeID]bool{}};a.recv=a.recv||b.recv
 for id:=range b.tags{a.tags[id]=true}
}
func (e *typedIRSharedEqualPlan) at(f *IRFunction,block IRBlockID,j int,i IRInstr)(typedIRSharedEqualSite,bool){
 if e==nil{return typedIRSharedEqualSite{},false};s,ok:=e.sites[typedIRSharedEqualKey{f,block,j}]
 if !ok||i.Op!=IRBinary||s.ins.Token!=i.Token||s.ins.Span!=i.Span||s.ins.Type!=i.Type||len(i.Inputs)!=2||len(i.Results)!=1||s.ins.Inputs[0]!=i.Inputs[0]||s.ins.Inputs[1]!=i.Inputs[1]||s.ins.Results[0]!=i.Results[0]{return typedIRSharedEqualSite{},false};return s,true
}

// The equality planner runs before the carrier census seals selectSites. Rejoin
// the same checked physical broker without mutating that ledger or permitting
// any mixed row. The returned channel belongs only to the requested receive
// value; the choice, comma-ok flag, and send rows have no dynamic payload.
func typedIRSharedSelectedReceiveChannel(s *typedIRSharedPointerPlan,f *IRFunction,i IRInstr,v IRValueID)(IRValueID,bool){
 if s==nil||s.program==nil||!s.emptyInterface||f==nil||s.program.Function(f.Symbol)!=f||
  v==0||len(i.SelectCases)==0||verifyTypedIRSelectCommitCandidate(s.program,f,i)!=nil{return 0,false}
 p:=s.program
 // The general verifier already tests the count and order, but explicitly
 // rule out duplicate produced IDs before claiming exactly one payload.
 seen:=map[IRValueID]bool{}
 for _,r:=range i.Results{if r==0||seen[r]{return 0,false};seen[r]=true}
 cursor:=1
 var found IRValueID
 for _,row:=range i.SelectCases{
  if row.ChannelType==0||int(row.ChannelType)>=len(p.Types){return 0,false}
  t:=p.Types[row.ChannelType].Go
  if t==nil{return 0,false}
  ch,ok:=t.Underlying().(*types.Chan)
  if !ok||!typedIRSharedEmptyInterface(ch.Elem())||!s.permits(t,true){return 0,false}
  if row.Send!=0{continue}
  if cursor+1>=len(i.Results){return 0,false}
  if i.Results[cursor]==v{found=row.Channel}
  cursor+=2
 }
 if cursor!=len(i.Results)||found==0{return 0,false}
 return found,true
}

func prepareTypedIRSharedEqual(s *typedIRSharedPointerPlan,q *typedIRInterfacePlanner)*typedIRSharedEqualPlan{
 if s==nil||s.program==nil||!s.emptyInterface||q==nil||q.program!=s.program||q.inventoryPending||q.familyBindings==nil||q.familyBindings.Program!=s.program{return nil}
 p:=s.program
 type key struct{f *IRFunction;v IRValueID}
 type prod struct{i IRInstr; b IRBlockID;j int}
 type slot struct{load map[IRPlaceID]IRSymbolID;stores map[IRSymbolID][]IRValueID;bad map[IRSymbolID]bool}
 producers:=map[key]prod{};slots:=map[*IRFunction]*slot{}
 // A captured lexical object belongs to its enclosing function even when
 // described only on the nested frame. Do not infer confinement per frame.
 captured:=map[IRSymbolID]bool{}
 for _,f:=range p.Functions{if f==nil||p.Function(f.Symbol)!=f{return nil};for _,ids:=range [][]IRSymbolID{f.Captures,f.CapturedCells}{for _,id:=range ids{if id!=0{captured[id]=true}}}}
 td:=func(f *IRFunction,v IRValueID)types.Type{t,err:=irInterfaceValueType(p,f,v);if err!=nil{return nil};return t}
 isHeader:=func(f *IRFunction,v IRValueID)bool{return typedIRSharedEmptyInterface(td(f,v))}
 for _,f:=range p.Functions{
  if f==nil||p.Function(f.Symbol)!=f{return nil};st:=&slot{map[IRPlaceID]IRSymbolID{},map[IRSymbolID][]IRValueID{},map[IRSymbolID]bool{}};slots[f]=st
  own:=map[IRSymbolID]bool{}
  for _,id:=range f.Locals{if id==0||int(id)>=len(p.Symbols){return nil};sym:=p.Symbols[id];if sym.ID==id&&sym.Kind==IRSymbolVar&&!sym.Global&&!sym.External&&!captured[id]&&typedIRSharedEmptyInterface(typedIRMethodSiteType(p,sym.Type)){own[id]=true}}
  for _,ids:=range [][]IRSymbolID{f.Params,f.Results,f.Captures,f.CapturedCells}{for _,id:=range ids{st.bad[id]=true}}
  for _,pl:=range f.Places[1:]{
   if own[pl.Symbol] {
    if pl.Kind!=IRPlaceSymbol||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0||pl.Type!=p.Symbols[pl.Symbol].Type{st.bad[pl.Symbol]=true}else{st.load[pl.ID]=pl.Symbol}
   }
   if id:=st.load[pl.Parent];id!=0{st.bad[id]=true}
  }
  for _,pl:=range f.Places[1:]{if id:=st.load[pl.Parent];id!=0{st.bad[id]=true}}
  for _,b:=range f.Blocks[1:]{for at,i:=range b.Instrs{
   for _,r:=range i.Results{if isHeader(f,r){k:=key{f,r};if _,dup:=producers[k];dup{return nil};producers[k]=prod{i,b.ID,at}}}
   if own[i.Symbol]&&i.Op!=IRDeclare{st.bad[i.Symbol]=true}
   for _,pl:=range i.Places{if id:=st.load[pl];id!=0{
     switch{
     case i.Op==IRLoad&&len(i.Places)==1&&len(i.Inputs)==0&&len(i.Results)==1&&isHeader(f,i.Results[0]):
     case i.Op==IRStore&&len(i.Places)==1&&len(i.Inputs)==1&&len(i.Results)==0&&isHeader(f,i.Inputs[0]):st.stores[id]=append(st.stores[id],i.Inputs[0])
     default: st.bad[id]=true
     }
   }}
  }}
 }
 // Union all real sends of the same static empty-interface element as a safe
 // overestimate. No MPSC assumption, channel naming, timing, or fixture key.
 type transport struct{elem types.Type;origin typedIRSharedEqualAtom;bad bool;sends int}
 var channels []*transport
 channel:=func(f *IRFunction,v IRValueID)*transport{
   t:=td(f,v);if t==nil{return nil};ch,ok:=t.Underlying().(*types.Chan);if !ok||!typedIRSharedEmptyInterface(ch.Elem()){return nil}
   for _,a:=range channels{if types.Identical(ch.Elem(),a.elem){return a}}
   a:=&transport{elem:ch.Elem(),origin:typedIRSharedEqualAtom{tags:map[IRTypeID]bool{0:true}}};channels=append(channels,a);return a
 }
 // The checked source nil-send proof also recognizes its exact named
 // empty-interface zero followed by a preserving rebox into the actual
 // channel element. It does not certify a loaded or opaque header.
 var nilSends map[typedIRSharedInterfaceSite]bool
 if len(p.Packages)==2{if pkg:=p.SourcePackage(1);pkg!=nil&&pkg.Info!=nil{nilSends=typedIRParentDirectNilHeaders(p,pkg)}}
 // Return exact pre-existing Go descriptor; q.Box is not used to enroll a
 // new dynamic type. IRZero here is an actual empty header, not typed nil.
 direct:=func(f *IRFunction,v IRValueID)(IRTypeID,bool){
   src,ok:=producers[key{f,v}];if !ok{return 0,false};i:=src.i
   if len(i.Results)!=1||i.Results[0]!=v||len(i.Places)!=0||i.Symbol!=0||i.Callee!=0||i.Type!=f.Values[v].Type||!isHeader(f,v){return 0,false}
   if nilSends[typedIRSharedInterfaceSite{f,v}]{return 0,true}
   if i.Op==IRZero&&len(i.Inputs)==0{return 0,true}
   if i.Op!=IRBox||len(i.Inputs)!=1{return 0,false};actual:=td(f,i.Inputs[0]);dst:=td(f,v)
   if actual==nil||dst==nil||!types.AssignableTo(actual,dst){return 0,false}
   if types.Identical(actual,types.Typ[types.UntypedNil]){return 0,true}
   t:=types.Default(actual);if _,_,ok:=typedIRWorkerPlainGlobal(p,t);!ok||!types.Comparable(t){return 0,false}
   var d *typedIRDynamicType
   for _,x:=range q.dynamic{if x!=nil&&types.Identical(x.Go,t){if d!=nil{return 0,false};d=x}}
   if d==nil||!q.boxed[d.ID]||!s.concreteInterfaceValue(q,d,t){return 0,false}
   return d.ID,true
 }
 for _,f:=range p.Functions {for _,b:=range f.Blocks[1:]{for _,i:=range b.Instrs{
   sent:=func(ch,v IRValueID){a:=channel(f,ch);if a==nil{return};a.sends++;id,ok:=direct(f,v);if !ok{a.bad=true}else{a.origin.tags[id]=true}}
   if i.Op==IRChanSend{if len(i.Inputs)!=2{return nil};sent(i.Inputs[0],i.Inputs[1])}
   if i.Op==IRSelectCommit{for _,sc:=range i.SelectCases{if sc.Send!=0{sent(sc.Channel,sc.Send)}}}
 }}}
 type result struct{val typedIRSharedEqualAtom;ok bool}
 cache:=map[key]result{};active:=map[key]bool{}
 var gather func(*IRFunction,IRValueID,int)(typedIRSharedEqualAtom,bool)
 gather=func(f *IRFunction,v IRValueID,depth int)(typedIRSharedEqualAtom,bool){
  fail:=typedIRSharedEqualAtom{};k:=key{f,v};if row,ok:=cache[k];ok{return row.val,row.ok}
  if depth>=256||active[k]||!isHeader(f,v)||s.headers().value(f,v){return fail,false};active[k]=true;defer delete(active,k)
  z:=typedIRSharedEqualAtom{tags:map[IRTypeID]bool{}}
  src,ok:=producers[k];if !ok{return fail,false};i:=src.i
  if id,known:=direct(f,v);known{z.tags[id]=true;cache[k]=result{z,true};return z,true}
  switch i.Op{
  case IRChanRecv:
   if len(i.Inputs)!=1||len(i.Results)<1||len(i.Results)>2||i.Results[0]!=v||len(i.Places)!=0{return fail,false}
   a:=channel(f,i.Inputs[0]);if a==nil||a.bad||a.sends==0||!types.Identical(a.elem,td(f,v)){return fail,false};typedIREqUnion(&z,a.origin);z.recv=true
  case IRSelectCommit:
   ch,ok:=typedIRSharedSelectedReceiveChannel(s,f,i,v);if !ok{return fail,false}
   a:=channel(f,ch);if a==nil||a.bad||a.sends==0||!types.Identical(a.elem,td(f,v)){return fail,false}
   // The source CFG samples only its selected row. The closed-channel
   // zero and initial unused payload are nil; a residual payload from
   // an earlier execution of this row has the same origin inventory.
   typedIREqUnion(&z,a.origin);z.recv=true
  case IRLoad:
   st:=slots[f];if st==nil||len(i.Places)!=1||len(i.Inputs)!=0||len(i.Results)!=1{return fail,false};id:=st.load[i.Places[0]]
   if id==0||st.bad[id]||s.headers().slot(id){return fail,false}
   z.tags[0]=true
   for _,val:=range st.stores[id]{w,ok:=gather(f,val,depth+1);if !ok{return fail,false};typedIREqUnion(&z,w)}
  case IRBox,IRConvert:
   if len(i.Inputs)!=1||len(i.Results)!=1||len(i.Places)!=0||i.Type!=f.Values[v].Type{return fail,false};from,to:=td(f,i.Inputs[0]),td(f,v)
   if !typedIRSharedEmptyInterface(from)||!typedIRSharedEmptyInterface(to)||i.Op==IRBox&&!types.AssignableTo(from,to)||i.Op==IRConvert&&!types.ConvertibleTo(from,to){return fail,false}
   w,ok:=gather(f,i.Inputs[0],depth+1);if !ok{return fail,false};typedIREqUnion(&z,w)
  default:return fail,false
  }
  cache[k]=result{z,true};return z,true
 }
 out:=&typedIRSharedEqualPlan{sites:map[typedIRSharedEqualKey]typedIRSharedEqualSite{}}
 for _,f:=range p.Functions{for _,b:=range f.Blocks[1:]{for j,i:=range b.Instrs{
  if i.Op!=IRBinary||(i.Token!=token.EQL&&i.Token!=token.NEQ)||len(i.Inputs)!=2||len(i.Results)!=1||len(i.Places)!=0||s.headers().site(f,b.ID,j,IRBinary){continue}
  a,c:=td(f,i.Inputs[0]),td(f,i.Inputs[1]);if !typedIRSharedEmptyInterface(a)||!typedIRSharedEmptyInterface(c)||(!types.AssignableTo(a,c)&&!types.AssignableTo(c,a)){continue}
  resultT:=td(f,i.Results[0]);if resultT==nil{continue};flag,yes:=resultT.Underlying().(*types.Basic);if !yes||flag.Info()&types.IsBoolean==0{continue}
  expr,src,_,ok:=typedIRWorkerLocalSource(q.familyBindings,f,i.Span,func(e ast.Expr)bool{node,ok:=e.(*ast.BinaryExpr);return ok&&node.Op==i.Token});if !ok||expr==nil||src==nil||src.Info==nil{continue}
  orig:=expr.(*ast.BinaryExpr);checkedResult:=src.Info.TypeOf(orig)
  if checkedResult==nil||!types.Identical(checkedResult,resultT){continue}
  operand:=func(orig ast.Expr,v IRValueID)bool{
    source:=src.Info.TypeOf(orig);target:=td(f,v);if source==nil||target==nil{return false}
    if typedIRSharedEmptyInterface(source){return types.Identical(source,target)||types.AssignableTo(source,target)}
    prod,yes:=producers[key{f,v}];if !yes||prod.i.Op!=IRBox||prod.i.Span!=p.SpanNode(orig)||len(prod.i.Inputs)!=1{return false}
    t:=td(f,prod.i.Inputs[0]);return t!=nil&&types.Identical(types.Default(source),types.Default(t))&&types.AssignableTo(t,target)
  }
  if !operand(orig.X,i.Inputs[0])||!operand(orig.Y,i.Inputs[1]){continue}
  left,ok:=gather(f,i.Inputs[0],0);if !ok{continue};right,ok:=gather(f,i.Inputs[1],0);if !ok||!left.recv&&!right.recv{continue}
  copied:=i;copied.Inputs=slices.Clone(i.Inputs);copied.Results=slices.Clone(i.Results)
  row:=typedIRSharedEqualSite{ins:copied};for id:=range left.tags{if id!=0&&right.tags[id]{row.common=append(row.common,id)}};sort.Slice(row.common,func(a,b int)bool{return row.common[a]<row.common[b]})
  out.sites[typedIRSharedEqualKey{f,b.ID,j}]=row
 }}}
 if len(out.sites)==0{return nil};return out
}

// Dispatch only after both actual dynamic Go tags match. Equal Rust element
// types are insufficient for named Go types. Never use Arc identity (including
// when comparing a NaN-containing value to precisely the same header).
func(e irRustEmitter) sharedEqualInstruction(i IRInstr)(string,bool,error){
 if e.parentHeader||e.sharedPointers==nil||i.Op!=IRBinary{return "",false,nil}
 row,ok:=e.sharedPointers.equal.at(e.fn,e.block,e.instructionIndex,i);if !ok{return "",false,nil}
 a,b:=e.value(i.Inputs[0]),e.value(i.Inputs[1])
 var arms strings.Builder
 for _,id:=range row.common{t,err:=e.rustType(id);if err!=nil{return "",true,err};cmp,err:=e.memoryComparableExpr(id,"actual_left","actual_right");if err!=nil{return "",true,err};fmt.Fprintf(&arms,"%d => (%s).equal_concrete::<%s>(&%s,%d,|actual_left,actual_right| %s),",id,a,t,b,id,cmp)}
 expr:=fmt.Sprintf("match ((%s).tag(),(%s).tag()){(None,None)=>true,(Some(x),Some(y)) if x==y=>match x{%s _=>unreachable!(\"uncertified shared comparison tag\")},_=>false}",a,b,arms.String())
 if i.Token==token.NEQ{expr="!("+expr+")"}
 return e.value(i.Results[0])+" = "+expr+";",true,nil
}
