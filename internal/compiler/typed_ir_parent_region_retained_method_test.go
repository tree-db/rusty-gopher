package compiler

import (
 "go/ast"
 "go/token"
 "go/types"
 "strings"
 "testing"
)

// These are new source-only command shapes. They do not execute any Go
// application or generated Rust, and do not merge the isolated measured
// old refusal baseline as a permanent regression.
func TestTypedIRParentRetainedConcreteMethodRegion(t *testing.T){
 rows:=[]struct{name,source string;edges int;positive bool;empty bool}{
  {"value-map-two-local-loads",`package main
type Till struct{ Rows map[int]int }
func(t Till) Add(k int)int{t.Rows[2]+=k;return t.Rows[2]}
func worker(out chan any){out<-uint16(7)}
func main(){t:=Till{Rows:map[int]int{2:4}};op:=t.Add;out:=make(chan any,1);go worker(out);a:=op(3);b:=op(5);println(a,b,t.Rows[2],(<-out).(uint16))}
`,3,true,true},
  {"explicit-pointer-slice-repeated-call-after-one-sample",`package main
type Rack struct{ Cells []int }
func(r *Rack) Add(i int)int{r.Cells[i]+=3;return r.Cells[i]}
func worker(out chan any){out<-uint16(8)}
func main(){r:=new(Rack);r.Cells=[]int{1,2};op:=r.Add;out:=make(chan any,1);go worker(out);sum:=0;for j:=0;j<2;j++{sum+=op(j)};last:=op(1);println(sum,last,r.Cells[1],(<-out).(uint16))}
`,3,true,true},
  {"whole-helper-private-sample-and-frozen-independent-root",`package main
var seed int=9
var entries=map[int]int{1:2}
type Unit struct{ N int }
func(u Unit) Add(i int)int{entries[i]+=u.N;return entries[i]}
func compute(n int)int{u:=Unit{N:n};op:=u.Add;a:=op(1);return a+op(1)}
func worker(out chan any){out<-uint16(seed)}
func main(){out:=make(chan any,1);go worker(out);println(compute(3),entries[1],(<-out).(uint16))}
`,3,true,true},
  {"discarded-result-statement-call",`package main
type Cart struct{ Count map[int]int }
func(c Cart) Add(n int)int{c.Count[3]+=n;return c.Count[3]}
func worker(out chan any){out<-uint16(6)}
func main(){c:=Cart{Count:map[int]int{3:8}};op:=c.Add;out:=make(chan any,1);go worker(out);op(4);println(c.Count[3],(<-out).(uint16))}
`,2,true,true},
  {"short-circuit-argument-after-callee-load",`package main
type Toggle struct{ Count map[int]int }
func(t Toggle) Apply(flag bool)int{if flag{t.Count[1]++};return t.Count[1]}
func worker(out chan any){out<-uint16(3)}
func main(){t:=Toggle{Count:map[int]int{1:5}};op:=t.Apply;out:=make(chan any,1);go worker(out);n:=int((<-out).(uint16));a,b:=n>0,n<9;result:=op(a&&b);println(result,t.Count[1])}
`,2,true,true},
  {"parenthesized-method-value-initializer",`package main
type Ledger struct{ Rows map[int]int }
func(l Ledger) Add(k int)int{l.Rows[1]+=k;return l.Rows[1]}
func worker(out chan any){out<-uint16(2)}
func main(){l:=Ledger{Rows:map[int]int{1:6}};op:=(l.Add);out:=make(chan any,1);go worker(out);println(op(3),l.Rows[1],(<-out).(uint16))}
`,2,true,true},
  {"parenthesized-retained-callable-expression",`package main
type Bundle struct{ Rows []int }
func(b *Bundle) Add(k int)int{b.Rows[0]+=k;return b.Rows[0]}
func worker(out chan any){out<-uint16(4)}
func main(){b:=new(Bundle);b.Rows=[]int{7};op:=b.Add;out:=make(chan any,1);go worker(out);println((op)(2),b.Rows[0],(<-out).(uint16))}
`,2,true,true},
  {"reassigned-local-not-immutable",`package main
type Till struct{ Rows map[int]int }
func(t Till) Add(k int)int{t.Rows[2]+=k;return t.Rows[2]}
func worker(out chan any){out<-uint16(7)}
func main(){t:=Till{Rows:map[int]int{2:4}};other:=Till{Rows:map[int]int{2:9}};op:=t.Add;op=other.Add;out:=make(chan any,1);go worker(out);println(op(3),(<-out).(uint16))}
`,0,false,true},
  {"copied-local-callable",`package main
type Till struct{ Rows map[int]int }
func(t Till) Add(k int)int{t.Rows[2]+=k;return t.Rows[2]}
func worker(out chan any){out<-uint16(7)}
func main(){t:=Till{Rows:map[int]int{2:4}};op:=t.Add;copyOp:=op;out:=make(chan any,1);go worker(out);println(copyOp(3),(<-out).(uint16))}
`,2,true,true},
  {"actual-stored-callable-private-formal",`package main
type Till struct{ Rows map[int]int }
func(t Till) Add(k int)int{t.Rows[2]+=k;return t.Rows[2]}
func apply(op func(int)int)int{return op(2)}
func worker(out chan any){out<-uint16(7)}
func main(){t:=Till{Rows:map[int]int{2:4}};op:=t.Add;out:=make(chan any,1);go worker(out);println(apply(op),(<-out).(uint16))}
`,2,true,true},
  {"actual-loop-reentered-method-initializer-held",`package main
type Till struct{ Rows map[int]int }
func(t Till) Add(k int)int{t.Rows[2]+=k;return t.Rows[2]}
func worker(out chan any){out<-uint16(7)}
func main(){t:=Till{Rows:map[int]int{2:4}};out:=make(chan any,1);go worker(out);sum:=0;for j:=0;j<2;j++{op:=t.Add;sum+=op(j)};println(sum,(<-out).(uint16))}
`,0,false,true},
  {"implicit-address-sample-held",`package main
type Rack struct{ Cells []int }
func(r *Rack) Add(i int)int{r.Cells[i]+=3;return r.Cells[i]}
func worker(out chan any){out<-uint16(8)}
func main(){r:=Rack{Cells:[]int{1,2}};op:=r.Add;out:=make(chan any,1);go worker(out);println(op(1),(<-out).(uint16))}
`,0,false,true},
  {"same-method-target-actually-worker-visible-held",`package main
type Count struct{ N int }
func(p *Count) Add(n int)int{p.N+=n;return p.N}
func worker(out chan int,p *Count){out<-p.Add(5)}
func main(){p:=new(Count);q:=new(Count);local:=map[int]int{1:3};op:=q.Add;out:=make(chan int,1);go worker(out,p);println(op(2),<-out,local[1])}
`,4,false,false},
 }
 for _,row:=range rows{t.Run(row.name,func(t *testing.T){
  p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,row.source)
  edges,targets,ok:=typedIRRegionImmediateMethods(b)
  if ok!=(row.edges!=0)||len(edges)!=row.edges{t.Fatal("actual retained/immediate formation and complete call effect roster differs",ok,len(edges))}
  region:=prepareTypedIRParentRegion(p,q,row.empty)
  var transferred *typedIRRetainedLocalCallableReceipt
  if row.name=="actual-stored-callable-private-formal"{
   closures,ok:=prepareTypedIRRegionImmediateClosures(b)
   if !ok||closures==nil{t.Fatal("actual separate closure inventory differs")}
   actual,selected,ok:=typedIRRegionImmediateMethodsWithClosures(b,closures)
   if !ok||len(actual)!=2||len(selected)!=1||len(closures.retainedMethodCopies)!=1||region==nil{t.Fatal("actual formerly refused private formal transfer missing")}
   for site,receipt:=range closures.retainedMethodCopies{
    if receipt==nil||receipt.transfer==nil||actual[site]!=receipt.target||edges[site]!=receipt.target||
       len(receipt.storage)!=1||len(receipt.calls)!=0||len(receipt.transfer.graph.storage)!=1||
       !receipt.transfer.graph.storage[0].formal||len(receipt.transfer.graph.calls)!=1{
     t.Fatal("actual singleton stored-root to immutable private formal graph differs")
    }
    transferred=receipt
   }
  }
  retainedCalls,retainedFormations,discardedCalls,crossBlockCalls,parenthesizedInit,parenthesizedCall:=0,0,0,0,0,0
  files:=newTypedIRRecursiveMethodFileIndex(p);census:=newTypedIRRetainedMethodCensus(p)
  for _,f:=range p.Functions{
   index:=newTypedIRStaticCallableIndex(b,f,files)
   frame:=newTypedIRRetainedMethodFrame(index,census)
   for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
    site:=typedIRParentRegionSite{f,block.ID,j}
    if frame!=nil&&i.Op==IRMethodRef&&len(i.Results)==1&&index.base.uses[i.Results[0]].forbidden{
     if row.name=="actual-stored-callable-private-formal"{
      if transferred==nil||transferred.owner!=f||transferred.formation!=(typedIRStaticCallablePosition{block.ID,j})||
         edges[site]!=transferred.target||!region.owns(transferred.target)||!region.slot(f,transferred.slot){
       t.Fatal("actual original bound method sample or private source slot differs")
      }
      edge:=transferred.transfer;helper:=edge.helper
      if helper==nil||len(helper.Params)==0||edge.graph==nil||len(edge.graph.storage)!=1||len(edge.graph.calls)!=1{
       t.Fatal("actual private helper formal receipt absent")
      }
      call:=f.Blocks[edge.call.block].Instrs[edge.call.index]
      formal:=edge.graph.storage[0]
      at:=edge.graph.calls[0];callee:=helper.Blocks[at.block].Instrs[at.index]
      if helper==nil||helper.Decl==nil||helper.Decl.Name.Name!="apply"||!region.owns(helper)||edge.formal!=helper.Params[0]||
         formal.slot!=edge.formal||call.Op!=IRCall||call.Callee!=0||call.Symbol!=helper.Symbol||
         !region.at(f,edge.call.block,edge.call.index,call)||callee.Op!=IRCall||callee.Callee==0||
         edges[typedIRParentRegionSite{helper,at.block,at.index}]!=transferred.target{
       t.Fatal("actual real private helper transfer and original terminal target differ")
      }
      // The old local-only receipt remains separate from a complete
      // region transaction carrying a verified formal transfer.
      if local,_,pass:=frame.prove(i,typedIRStaticCallablePosition{block.ID,j});pass||local!=nil{
       t.Fatal("local-only source receipt must not infer cross-frame formal authority")
      }
      retainedFormations++;retainedCalls++;continue
     }
     target,sites,pass:=frame.prove(i,typedIRStaticCallablePosition{block.ID,j})
     if row.edges!=0{
      if !pass||target==nil||len(sites)<2||edges[site]!=target||!targets[target]{t.Fatal("exact retained storage receipt missing")}
      retainedFormations++
      if row.name=="copied-local-callable"{
       graph,ok:=frame.proveMethod(i,typedIRStaticCallablePosition{block.ID,j})
       if !ok||graph==nil||len(graph.storage)!=2||len(graph.calls)!=1||len(graph.loads)!=1||
          graph.storage[0].from!=0||graph.storage[1].from!=graph.storage[0].slot||
          p.Symbols[graph.storage[0].slot].Object.Name()!="op"||p.Symbols[graph.storage[1].slot].Object.Name()!="copyOp"||
          !region.slot(f,graph.storage[0].slot)||!region.slot(f,graph.storage[1].slot){
        t.Fatal("actual formerly refused copied bound method did not retain exact private graph and ordinary storage")
       }
       load,ok:=frame.instruction(graph.loads[0])
       if !ok||load.Op!=IRLoad||len(load.Places)!=1||f.Places[load.Places[0]].Symbol!=graph.storage[1].slot{
        t.Fatal("actual formerly refused copied call did not invoke destination slot")
       }
      }
      if row.name=="parenthesized-method-value-initializer"{
       uses:=frame.inputUses[i.Results[0]]
       if len(uses)!=1{t.Fatal("actual parenthesized initializer store missing")}
       st,ok:=frame.instruction(uses[0])
       if !ok||len(st.Places)!=1{t.Fatal("actual parenthesized method value storage differs")}
       slot:=f.Places[st.Places[0]].Symbol
       decls:=frame.declarations[p.Symbols[slot].Object]
       if len(decls)!=1{t.Fatal("actual parenthesized source declaration missing")}
       rhs,ok:=decls[0].Rhs[0].(*ast.ParenExpr)
       if !ok||p.SpanNode(ast.Unparen(rhs))!=i.Span{t.Fatal("actual method formation must use the unparenthesized checked RHS")}
       parenthesizedInit++
      }
      for _,other:=range sites[1:]{
       if other.f!=f||edges[other]!=target{t.Fatal("retained call effect not exact same target")}
       call:=f.Blocks[other.b].Instrs[other.j]
       producer,yes:=index.producer(call.Callee)
       if call.Op!=IRCall||!yes||producer.Op!=IRLoad||len(producer.Places)!=1{t.Fatal("actual retained call does not use whole local load")}
       if direct,e:=typedIRCheckedStaticCallableEdgeWithIndex(b,f,call,index);direct!=nil||e==nil{t.Fatal("direct-only receipt must stay distinct from retained slot receipt")}
       if row.name=="parenthesized-retained-callable-expression"{
        expr,src,_,ok:=index.base.sourceLookup(call.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
        if !ok||src==nil{t.Fatal("actual parenthesized call source missing")}
        fun,ok:=expr.(*ast.CallExpr).Fun.(*ast.ParenExpr)
        if !ok{t.Fatal("actual retained call source must have parenthesized callee")}
        ident,ok:=ast.Unparen(fun).(*ast.Ident)
        slot:=f.Places[producer.Places[0]].Symbol
        if !ok||src.Info.Uses[ident]!=p.Symbols[slot].Object||p.SpanNode(ident)!=producer.Span{t.Fatal("actual local callable object/unparenthesized load differs")}
        parenthesizedCall++
       }
       if row.name=="discarded-result-statement-call"{
        sig:=directFamilySignature(p,target.Signature)
        if len(call.Results)!=0||sig==nil||sig.Results().Len()!=1{t.Fatal("actual statement call must discard its checked nonempty result")}
        discardedCalls++
       }
       if row.name=="short-circuit-argument-after-callee-load"{
        loadPos:=index.positions[call.Callee];callPos:=typedIRStaticCallablePosition{other.b,other.j}
        if loadPos.block==callPos.block||!index.dominates(loadPos,callPos)||len(call.Inputs)!=1{
         t.Fatal("actual retained callee load must dominate across argument evaluation CFG blocks")
        }
        expr,src,_,ok:=index.base.sourceLookup(call.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
        if !ok||src==nil{t.Fatal("actual checked short-circuit call missing")}
        original:=expr.(*ast.CallExpr)
        if len(original.Args)!=1{t.Fatal("actual short-circuit argument arity differs")}
        bin,ok:=original.Args[0].(*ast.BinaryExpr)
        if !ok||bin.Op!=token.LAND||src.Info.Types[bin].Value!=nil||src.Info.Types[bin.X].Value!=nil||src.Info.Types[bin.Y].Value!=nil{
         t.Fatal("actual source argument must be a dynamic short-circuit expression")
        }
        crossBlockCalls++
       }
       if row.positive&&(!region.owns(f)&&(!region.at(f,other.b,other.j,call)||!region.value(f,call.Callee))){t.Fatal("actual retained callable load/call escaped ordinary component")}
       retainedCalls++
      }
     }else if pass{t.Fatal("adjacent unsupported stored callable obtained local receipt")}
    }
    if target:=edges[site];target!=nil{
     if !targets[target]||target.Receiver==0{t.Fatal("actual target receiver missing")}
     if row.positive&&(!region.owns(target)||!region.owns(f)&&!region.at(f,block.ID,j,i)){t.Fatal("actual retained target or site not ordinary")}
     if !row.positive&&region.owns(target){t.Fatal("actual mixed target gained ordinary receiver ABI")}
    }
    if (i.Op==IRGo||i.Op==IRChanSend||i.Op==IRChanRecv)&&region.at(f,block.ID,j,i){t.Fatal("ordinary retained region captured actual worker transport")}
   }}
  }
  if row.edges!=0&&(retainedFormations!=1||retainedCalls<1){t.Fatal("actual sampled retained callable/call sites missing")}
  if row.name=="discarded-result-statement-call"&&discardedCalls!=1{t.Fatal("actual discarded retained call missing")}
  if row.name=="short-circuit-argument-after-callee-load"&&crossBlockCalls!=1{t.Fatal("actual retained load crossing argument CFG missing")}
  if row.name=="parenthesized-method-value-initializer"&&parenthesizedInit!=1{t.Fatal("actual parenthesized initializer proof missing")}
  if row.name=="parenthesized-retained-callable-expression"&&parenthesizedCall!=1{t.Fatal("actual parenthesized callee proof missing")}
  plan,err:=prepareTypedIRSharedPointers(p,q)
  if !row.positive{
   if err==nil||plan!=nil||emitTypedIR(p,q)==nil{t.Fatal("unsupported retained/adapted/shared callable gained mixed carrier")}
   return
  }
  if region==nil||plan==nil||plan.region==nil||err!=nil{t.Fatal("actual ordinary retained component and independent worker missing",err)}
  for _,f:=range p.Functions{if f.Decl!=nil&&f.Decl.Name.Name=="worker"&&region.owns(f){t.Fatal("worker frame granted ordinary callable region")}}
  if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
  rs:=string(p.Compiler.files["src/go/program.rs"])
  for _,marker:=range []string{"crate::go_callable::Func<","_g_receiver","std::thread::spawn(move ||","crate::go_shared_empty_interface"}{
   if !strings.Contains(rs,marker){t.Fatal("actual ordinary retained/shared emission missing "+marker)}
  }
  if row.name=="whole-helper-private-sample-and-frozen-independent-root"{
   var seed,entries IRSymbolID
   for _,sy:=range p.Symbols[1:]{if !sy.Global||sy.Object==nil{continue};switch sy.Object.Name(){case "seed":seed=sy.ID;case "entries":entries=sy.ID}}
   if seed==0||entries==0||!plan.region.globalSlot(entries)||plan.region.globalSlot(seed)||plan.workerGlobals==nil||!plan.workerGlobals.allows(seed)||plan.workerGlobals.allows(entries){t.Fatal("actual independent retained method global/frozen worker partition lost")}
  }
 })}
}

// The source/IR proof is intentionally independent of type equality.
// Retaining a callable by a whole valid local cannot grant it if the
// actual physical owner is captured by another frame.
func TestTypedIRRetainedMethodCensusRejectsForeignSlot(t *testing.T){
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,`package main
type Item struct{ Rows map[int]int }
func(i Item) Add(k int)int{i.Rows[3]+=k;return i.Rows[3]}
func worker(out chan any){out<-uint16(2)}
func main(){i:=Item{Rows:map[int]int{3:9}};op:=i.Add;out:=make(chan any,1);go worker(out);println(op(4),(<-out).(uint16))}
`)
 entry:=p.Function(p.Entry);var worker *IRFunction;var slot IRSymbolID
 for _,id:=range entry.Locals{if v,ok:=p.Symbols[id].Object.(*types.Var);ok&&v.Name()=="op"{slot=id}}
 for _,f:=range p.Functions{if f.Decl!=nil&&f.Decl.Name.Name=="worker"{worker=f}}
 if slot==0||worker==nil||!newTypedIRRetainedMethodCensus(p).owns(entry,slot){t.Fatal("actual independent checked callable slot missing")}
 old:=worker.Captures;worker.Captures=append(append([]IRSymbolID(nil),old...),slot)
 bad:=newTypedIRRetainedMethodCensus(p).owns(entry,slot)
 _,_,grant:=typedIRRegionImmediateMethods(b)
 worker.Captures=old
 if bad||grant{t.Fatal("counterfeit foreign capture retained ordinary callable authority")}
 if err:=verifyTypedIR(p);err!=nil{t.Fatal(err)}
 if err:=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
}
