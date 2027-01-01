package compiler

// Private finite call-state observation over actual checked ordinary unit
// graphs. This file has no compiler hook, provider or execution path.
import (
 "bytes"
 "fmt"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "os"
 "reflect"
 "strings"
 "testing"
)

type rgFiniteID struct { Instance IRInstanceID; Block IRBlockID; Instr int; Frame,Ordinal int }
type rgFiniteV struct {
 T IRTypeID
 Kind byte // u unknown, b bool, i int, s string, p pointer, r record, c sampled callable
 N int64
 S string
 P rgFiniteID
 Fields []rgFiniteV
 Target IRSymbolID
 Recv *rgFiniteV
}
type rgFiniteCall struct { Parent int; Block IRBlockID; Instr int; Child int; Target IRSymbolID }
type rgFiniteSlot struct { id rgFiniteID; sym IRSymbolID; path []int }
type rgFiniteF struct {
 id int
 f *IRFunction
 v map[IRValueID]rgFiniteV
 cells map[IRSymbolID]rgFiniteV
 visits map[IRBlockID]int
 allocs map[[2]int]int
}
type rgFiniteFrameProof struct {
 f *IRFunction
 nodes map[IRSpan][]ast.Node
 source *Package
}
type rgFiniteMachine struct {
 p *IRProgram
 q *typedIRInterfacePlanner
 b *typedIRInstanceBindings
 frames map[IRSymbolID]rgFiniteFrameProof
 physical string
 heap map[rgFiniteID]rgFiniteV
 calls,steps int
 rows []rgFiniteID // actual dynamic allocation occurrence order
 edges []rgFiniteCall
 incoming,observed map[string]IRSymbolID
 used bool
 entered map[IRSymbolID]int
 sites map[string]bool
}
func rgFiniteBad(s string){ panic(rgFiniteStop(s)) }
type rgFiniteStop string
func rgFiniteNeed(ok bool,s string){if !ok{rgFiniteBad(s)}}
func rgFiniteSameType(p *IRProgram,a,b IRTypeID)bool{
 return a!=0&&b!=0&&int(a)<len(p.Types)&&int(b)<len(p.Types)&&p.Types[a].Go!=nil&&p.Types[b].Go!=nil&&types.Identical(p.Types[a].Go,p.Types[b].Go)
}
func rgFiniteType(p *IRProgram,id IRTypeID)types.Type{
 rgFiniteNeed(id!=0&&int(id)<len(p.Types)&&p.Types[id].ID==id&&p.Types[id].Go!=nil,"unowned actual type")
 return p.Types[id].Go
}
func rgFiniteTypeID(p *IRProgram,t types.Type)IRTypeID{
 // Type table is already finalized, never intern another semantic type.
 for n,x:=range p.Types[1:]{if x.Go!=nil&&types.Identical(t,x.Go){return IRTypeID(n+1)}}
 rgFiniteBad("unowned member type");return 0
}
func rgFiniteCopy(v rgFiniteV)rgFiniteV{
 if len(v.Fields)!=0{
  v.Fields=append([]rgFiniteV(nil),v.Fields...)
  for i:=range v.Fields{v.Fields[i]=rgFiniteCopy(v.Fields[i])}
 }
 return v // pointer and already sampled callable identities preserve alias
}
func(m *rgFiniteMachine) zero(id IRTypeID)rgFiniteV{
 v:=rgFiniteV{T:id}
 switch t:=types.Unalias(rgFiniteType(m.p,id)).Underlying().(type){
 case *types.Pointer:v.Kind='p'
 case *types.Basic:
  switch t.Kind(){case types.Bool:v.Kind='b';case types.Int:v.Kind='i';case types.String:v.Kind='s';default:rgFiniteBad("unmodeled scalar zero")}
 case *types.Struct:
  rgFiniteNeed(t.NumFields()<=16,"record field budget")
  v.Kind='r';for i:=0;i<t.NumFields();i++{v.Fields=append(v.Fields,m.zero(rgFiniteTypeID(m.p,t.Field(i).Type())))}
 default:rgFiniteBad("unmodeled zero")
 }
 return v
}
func(m *rgFiniteMachine) cloneSlot(v rgFiniteV,path []int,replace *rgFiniteV)rgFiniteV{
 if len(path)==0{
  if replace!=nil{rgFiniteNeed(rgFiniteSameType(m.p,v.T,replace.T),"store type changed");return rgFiniteCopy(*replace)}
  return rgFiniteCopy(v)
 }
 n:=path[0];rgFiniteNeed(v.Kind=='r'&&n>=0&&n<len(v.Fields),"not a checked record slot")
 v=rgFiniteCopy(v);v.Fields[n]=m.cloneSlot(v.Fields[n],path[1:],replace);return v
}
func(m *rgFiniteMachine) readSlot(f *rgFiniteF,s rgFiniteSlot)rgFiniteV{
 var v rgFiniteV;var ok bool
 if s.sym!=0{v,ok=f.cells[s.sym]}else{v,ok=m.heap[s.id]}
 rgFiniteNeed(ok,"uninitialized or dead slot")
 for _,n:=range s.path{rgFiniteNeed(v.Kind=='r'&&n>=0&&n<len(v.Fields),"unknown field");v=v.Fields[n]}
 return rgFiniteCopy(v)
}
func(m *rgFiniteMachine) storeSlot(f *rgFiniteF,s rgFiniteSlot,v rgFiniteV){
 if s.sym!=0{base,ok:=f.cells[s.sym];rgFiniteNeed(ok,"undeclared store");f.cells[s.sym]=m.cloneSlot(base,s.path,&v);return}
 base,ok:=m.heap[s.id];rgFiniteNeed(ok,"unowned allocation");m.heap[s.id]=m.cloneSlot(base,s.path,&v)
}
func(m *rgFiniteMachine) val(f *rgFiniteF,id IRValueID)rgFiniteV{
 v,ok:=f.v[id];rgFiniteNeed(id!=0&&int(id)<len(f.f.Values)&&ok&&rgFiniteSameType(m.p,v.T,f.f.Values[id].Type),"missing physical value sample");return rgFiniteCopy(v)
}
func(m *rgFiniteMachine) place(f *rgFiniteF,id IRPlaceID,depth int)rgFiniteSlot{
 rgFiniteNeed(depth<16&&id!=0&&int(id)<len(f.f.Places),"place bound")
 x:=f.f.Places[id];rgFiniteNeed(x.ID==id,"different physical place")
 var slot rgFiniteSlot
 switch x.Kind{
 case IRPlaceSymbol:
  rgFiniteNeed(x.Symbol!=0&&x.Parent==0&&x.Base==0&&x.Index==0&&len(x.Field)==0,"invalid symbol place")
  m.local(f.f,x.Symbol);slot.sym=x.Symbol
 case IRPlaceDeref:
  rgFiniteNeed(x.Symbol==0&&x.Parent==0&&x.Base!=0&&x.Index==0&&len(x.Field)==0,"invalid sampled dereference")
  v:=m.val(f,x.Base);rgFiniteNeed(v.Kind=='p'&&v.P!=(rgFiniteID{}),"nil or unknown dereference")
  slot.id=v.P
 case IRPlaceField:
  rgFiniteNeed(x.Symbol==0&&x.Parent!=0&&x.Base==0&&x.Index==0&&len(x.Field)==1,"unsupported field place")
  slot=m.place(f,x.Parent,depth+1);v:=m.readSlot(f,slot)
  n:=x.Field[0];rgFiniteNeed(v.Kind=='r'&&n>=0&&n<len(v.Fields),"unowned field ordinal")
  fp:=m.frames[f.f.Symbol];matched:=false
  for _,node:=range fp.nodes[x.Span]{
   sel,ok:=node.(*ast.SelectorExpr);if !ok{continue}
   goSel:=fp.source.Info.Selections[sel]
   if goSel!=nil&&goSel.Kind()==types.FieldVal&&len(goSel.Index())==1&&goSel.Index()[0]==n{matched=true}
  }
  rgFiniteNeed(matched,"different checked source field")
  slot.path=append(append([]int(nil),slot.path...),n)
 default:rgFiniteBad("unsupported place")
 }
 rgFiniteNeed(rgFiniteSameType(m.p,m.readSlot(f,slot).T,x.Type),"slot type discrepancy")
 return slot
}
func(m *rgFiniteMachine) local(f *IRFunction,id IRSymbolID)IRSymbol{
 rgFiniteNeed(id!=0&&int(id)<len(m.p.Symbols),"local id out of range")
 s:=m.p.Symbols[id];v,ok:=s.Object.(*types.Var)
 rgFiniteNeed(ok&&v!=nil&&s.ID==id&&s.Kind==IRSymbolVar&&!s.Global&&!s.External&&s.Package==f.Package&&m.b.locals[f.Instance][v]==id,"different checked local binding")
 return s
}
func(m *rgFiniteMachine) sourceCall(f *IRFunction,span IRSpan,target IRSymbolID,method bool)bool{
 fp:=m.frames[f.Symbol]
 obj,_:=m.p.Symbols[target].Object.(*types.Func)
 if obj==nil{return false}
 for _,n:=range fp.nodes[span]{
  if method{
   sel,ok:=n.(*ast.SelectorExpr);if !ok{continue};s:=fp.source.Info.Selections[sel]
   if s!=nil&&s.Kind()==types.MethodVal&&len(s.Index())==1{
    fn,ok:=s.Obj().(*types.Func);if ok&&fn.Origin()==obj.Origin(){return true}
   }
  }else{
   c,ok:=n.(*ast.CallExpr);if !ok{continue};e:=ast.Unparen(c.Fun)
   switch x:=e.(type){case *ast.IndexExpr:e=ast.Unparen(x.X);case *ast.IndexListExpr:e=ast.Unparen(x.X)}
   var goObj types.Object
   switch x:=e.(type){case *ast.Ident:goObj=fp.source.Info.Uses[x];case *ast.SelectorExpr:
    if fp.source.Info.Selections[x]!=nil{goObj=fp.source.Info.Selections[x].Obj()}else{goObj=fp.source.Info.Uses[x.Sel]}
   }
   if fn,ok:=goObj.(*types.Func);ok&&fn.Origin()==obj.Origin(){return true}
  }
 }
 return false
}
func(m *rgFiniteMachine) panicSite(f *IRFunction,i IRInstr)bool{
 if i.Symbol==0||int(i.Symbol)>=len(m.p.Symbols){return false}
 if m.p.Symbols[i.Symbol].Object!=types.Universe.Lookup("panic"){return false}
 fp:=m.frames[f.Symbol]
 for _,node:=range fp.nodes[i.Span]{
  call,ok:=node.(*ast.CallExpr);if !ok||len(call.Args)!=1{continue}
  id,ok:=ast.Unparen(call.Fun).(*ast.Ident)
  if !ok||fp.source.Info.Uses[id]!=types.Universe.Lookup("panic"){continue}
  c:=fp.source.Info.Types[call.Args[0]].Value
  if c!=nil&&c.Kind()==constant.String{return true}
 }
 return false
}
func(m *rgFiniteMachine) put(f *rgFiniteF,i IRInstr,v rgFiniteV){
 rgFiniteNeed(len(i.Results)==1&&i.Results[0]!=0&&int(i.Results[0])<len(f.f.Values),"expected one actual result")
 id:=i.Results[0];rgFiniteNeed(rgFiniteSameType(m.p,v.T,f.f.Values[id].Type),"result type discrepancy");f.v[id]=rgFiniteCopy(v)
}
func(m *rgFiniteMachine) inst(f *rgFiniteF,block IRBlockID,n int,i IRInstr,depth int){
 m.steps++;rgFiniteNeed(m.steps<=20000,"step budget")
 rgFiniteNeed(!i.Spread&&!i.Ellipsis&&len(i.SelectCases)==0&&!i.SelectDefault&&i.Closure==0&&i.BoundMask==0&&i.DeclaringReceiver==0&&len(i.FieldPath)==0,"unsupported instruction metadata")
 resultType:=func()IRTypeID{rgFiniteNeed(len(i.Results)==1&&i.Results[0]!=0&&int(i.Results[0])<len(f.f.Values),"expected actual result");return f.f.Values[i.Results[0]].Type}
 input:=func(n int)rgFiniteV{rgFiniteNeed(n<len(i.Inputs),"input count");return m.val(f,i.Inputs[n])}
 if i.Op!=IRCall&&i.Op!=IRMethodRef{rgFiniteNeed(i.Callee==0&&i.Instance==0&&i.Receiver==IRReceiverNone,"unmodeled call metadata")}
 switch i.Op{
 case IRDeclare:
  rgFiniteNeed(len(i.Inputs)==0&&len(i.Results)==0&&len(i.Places)==0,"declare shape")
  s:=m.local(f.f,i.Symbol);f.cells[s.ID]=m.zero(s.Type)
 case IRZero:
  rgFiniteNeed(len(i.Inputs)==0&&len(i.Places)==0,"zero shape");m.put(f,i,m.zero(resultType()))
 case IRConst:
  rgFiniteNeed(len(i.Inputs)==0&&len(i.Places)==0&&i.Constant!=nil,"constant shape")
  v:=rgFiniteV{T:resultType()}
  switch i.Constant.Kind(){
  case constant.Int:v.Kind='i';var ok bool;v.N,ok=constant.Int64Val(i.Constant);rgFiniteNeed(ok,"int64 constant")
  case constant.Bool:v.Kind='b';if constant.BoolVal(i.Constant){v.N=1}
  case constant.String:v.Kind='s';v.S=constant.StringVal(i.Constant)
  default:rgFiniteBad("unmodeled constant")
  }
  m.put(f,i,v)
 case IRConvert:
  rgFiniteNeed(len(i.Inputs)==1&&len(i.Places)==0,"conversion shape")
  v:=input(0);old,ok:=rgFiniteType(m.p,v.T).Underlying().(*types.Basic);rgFiniteNeed(ok,"unsupported conversion origin")
  target,ok:=rgFiniteType(m.p,resultType()).Underlying().(*types.Basic);rgFiniteNeed(ok,"unsupported conversion destination")
  valid:=old.Kind()==types.UntypedInt&&target.Kind()==types.Int&&v.Kind=='i'||
   old.Kind()==types.UntypedBool&&target.Kind()==types.Bool&&v.Kind=='b'||
   old.Kind()==types.UntypedString&&target.Kind()==types.String&&v.Kind=='s'
  rgFiniteNeed(valid,"unmodeled conversion");v.T=resultType();m.put(f,i,v)
 case IRLoad:
  rgFiniteNeed(len(i.Inputs)==0&&len(i.Places)==1,"load shape");m.put(f,i,m.readSlot(f,m.place(f,i.Places[0],0)))
 case IRStore:
  rgFiniteNeed(len(i.Inputs)==1&&len(i.Places)==1&&len(i.Results)==0,"store shape")
  m.storeSlot(f,m.place(f,i.Places[0],0),input(0))
 case IRComposite:
  rgFiniteNeed(len(i.Places)==0&&len(i.Inputs)==len(i.CompositeKeys)&&i.Index==0,"literal shape")
  id:=resultType();ptr,ok:=rgFiniteType(m.p,id).Underlying().(*types.Pointer)
  rgFiniteNeed(ok,"Stage A only pointer record composite")
  record,ok:=ptr.Elem().Underlying().(*types.Struct);rgFiniteNeed(ok,"not pointer to record")
  fp:=m.frames[f.f.Symbol];sourceLiteral:=false
  for _,node:=range fp.nodes[i.Span]{
   u,ok:=node.(*ast.UnaryExpr);if !ok||u.Op!=token.AND{continue}
   if lit,ok:=ast.Unparen(u.X).(*ast.CompositeLit);ok&&len(lit.Elts)==len(i.Inputs){
    keysOK:=true
    for j,el:=range lit.Elts{
     pos:=j
     if kv,ok:=el.(*ast.KeyValueExpr);ok{
      k,ok:=ast.Unparen(kv.Key).(*ast.Ident);if !ok{keysOK=false;break}
      field,ok:=fp.source.Info.Uses[k].(*types.Var);if !ok||!field.IsField(){keysOK=false;break}
      pos=-1;for a:=0;a<record.NumFields();a++{if record.Field(a).Origin()==field.Origin(){pos=a;break}}
     }
     if pos<0||len(i.CompositeKeys[j])!=1||i.CompositeKeys[j][0]!=pos{keysOK=false;break}
    }
    if keysOK{sourceLiteral=true}
   }
  }
  rgFiniteNeed(sourceLiteral,"different actual checked pointer literal fields")
  v:=m.zero(rgFiniteTypeID(m.p,ptr.Elem()))
  used:=map[int]bool{}
  for j,path:=range i.CompositeKeys{
   rgFiniteNeed(len(path)==1&&path[0]>=0&&path[0]<len(v.Fields)&&!used[path[0]],"duplicate literal field")
   k:=path[0];used[k]=true;sample:=input(j);rgFiniteNeed(rgFiniteSameType(m.p,v.Fields[k].T,sample.T),"literal field type");v.Fields[k]=sample
  }
  site:=[2]int{int(block),n};f.allocs[site]++
  allocation:=rgFiniteID{f.f.Instance,block,n,f.id,f.allocs[site]}
  _,exists:=m.heap[allocation];rgFiniteNeed(!exists&&len(m.heap)<256,"allocation identity or budget")
  m.heap[allocation]=v;m.rows=append(m.rows,allocation)
  m.put(f,i,rgFiniteV{T:id,Kind:'p',P:allocation})
 case IRIsNil:
  rgFiniteNeed(len(i.Inputs)==1&&len(i.Places)==0&&(i.Token==token.EQL||i.Token==token.NEQ),"nil test shape")
  v:=input(0);rgFiniteNeed(v.Kind=='p',"unknown nil branch")
  b:=v.P==(rgFiniteID{});if i.Token==token.NEQ{b=!b}
  out:=rgFiniteV{T:resultType(),Kind:'b'};if b{out.N=1};m.put(f,i,out)
 case IRBinary:
  rgFiniteNeed(len(i.Inputs)==2&&len(i.Places)==0,"binary shape")
  a,b:=input(0),input(1);out:=rgFiniteV{T:resultType()}
  rgFiniteNeed(a.Kind=='i'&&b.Kind=='i'&&rgFiniteSameType(m.p,a.T,b.T),"unmodeled binary")
  switch i.Token{
  case token.ADD:
   rgFiniteNeed(a.N>=-1000000&&a.N<=1000000&&b.N>=-1000000&&b.N<=1000000,"addition bound")
   out.Kind='i';out.N=a.N+b.N
  case token.LSS,token.EQL,token.NEQ:
   out.Kind='b';if i.Token==token.LSS&&a.N<b.N||i.Token==token.EQL&&a.N==b.N||i.Token==token.NEQ&&a.N!=b.N{out.N=1}
  default:rgFiniteBad("unmodeled binary operator")
  }
  m.put(f,i,out)
 case IRMethodRef:
  rgFiniteNeed(i.Symbol!=0&&i.Callee==0&&i.Instance!=0&&i.Receiver==IRReceiverPointer&&len(i.Inputs)==1&&len(i.Places)==0,"unsupported sampled method")
  target,ok:=m.frames[i.Symbol];rgFiniteNeed(ok&&target.f.Instance==i.Instance&&target.f.Receiver!=0&&m.sourceCall(f.f,i.Span,i.Symbol,true),"different concrete source method")
  recv:=input(0);rgFiniteNeed(recv.Kind=='p'&&rgFiniteSameType(m.p,recv.T,m.local(target.f,target.f.Receiver).Type),"actual sampled receiver type")
  m.put(f,i,rgFiniteV{T:resultType(),Kind:'c',Target:i.Symbol,Recv:&recv})
 case IRCall:
  rgFiniteNeed(len(i.Places)==0&&i.Receiver==IRReceiverNone,"native/unsupported call")
  if m.panicSite(f.f,i){rgFiniteBad("reached actual canonical explicit panic")}
  var target IRSymbolID; var recv *rgFiniteV
  if i.Callee!=0{
   rgFiniteNeed(i.Symbol==0&&i.Instance==0,"indirect metadata")
   cb:=m.val(f,i.Callee);rgFiniteNeed(cb.Kind=='c'&&cb.Recv!=nil,"unknown callable")
   target,recv=cb.Target,cb.Recv
  }else{
   target=i.Symbol
   tf,ok:=m.frames[target];rgFiniteNeed(ok&&i.Instance==tf.f.Instance&&tf.f.Receiver==0&&m.sourceCall(f.f,i.Span,target,false),"unowned source direct call")
  }
  args:=[]rgFiniteV{};for j:=range i.Inputs{args=append(args,input(j))}
  key:=fmt.Sprintf("%d/%d/%d",f.f.Symbol,block,n)
  rgFiniteNeed(m.incoming[key]==target,"unowned or retargeted actual call edge")
  m.observed[key]=target
  result:=m.call(target,recv,args,depth+1,f.id,block,n)
  rgFiniteNeed(len(result)==len(i.Results)||len(i.Results)==0,"call arity")
  if len(i.Results)!=0{
   rgFiniteNeed(len(result)==1,"Stage A only one unnamed result");m.put(f,i,result[0])
  }
 default:rgFiniteBad(fmt.Sprintf("unmodeled op %d",i.Op))
 }
}
func(m *rgFiniteMachine) call(symbol IRSymbolID,recv *rgFiniteV,args []rgFiniteV,depth,parent int,callerBlock IRBlockID,callerInstr int)[]rgFiniteV{
 m.calls++;rgFiniteNeed(depth<=32&&m.calls<=512,"call budget")
 proof,ok:=m.frames[symbol];rgFiniteNeed(ok,"unowned target");fn:=proof.f
 m.entered[symbol]++
 m.edges=append(m.edges,rgFiniteCall{parent,callerBlock,callerInstr,m.calls,symbol})
 f:=&rgFiniteF{id:m.calls,f:fn,v:map[IRValueID]rgFiniteV{},cells:map[IRSymbolID]rgFiniteV{},visits:map[IRBlockID]int{},allocs:map[[2]int]int{}}
 bind:=func(id IRSymbolID,v rgFiniteV){s:=m.local(fn,id);rgFiniteNeed(rgFiniteSameType(m.p,s.Type,v.T),"formal type");f.cells[id]=rgFiniteCopy(v)}
 rgFiniteNeed((recv!=nil)==(fn.Receiver!=0)&&len(args)==len(fn.Params),"actual formal arity")
 if recv!=nil{bind(fn.Receiver,*recv)}
 for j,id:=range fn.Params{bind(id,args[j])}
 block:=fn.Entry
 for {
  rgFiniteNeed(block!=0&&int(block)<len(fn.Blocks)&&fn.Blocks[block].ID==block,"physical branch target")
  f.visits[block]++;rgFiniteNeed(f.visits[block]<=64,"loop budget")
  b:=fn.Blocks[block];for n,i:=range b.Instrs{m.inst(f,block,n,i,depth)}
  term:=b.Term;rgFiniteNeed(!term.UseResultSlots,"named result slots")
  switch term.Kind{
  case IRJump:
   rgFiniteNeed(len(term.Targets)==1&&len(term.Inputs)==0,"jump shape");block=term.Targets[0]
  case IRBranch:
   rgFiniteNeed(len(term.Targets)==2&&len(term.Inputs)==1,"branch shape")
   v:=m.val(f,term.Inputs[0]);rgFiniteNeed(v.Kind=='b'&&(v.N==0||v.N==1),"unknown branch")
   block=term.Targets[1];if v.N==1{block=term.Targets[0]}
  case IRReturn:
   rgFiniteNeed(len(term.Targets)==0&&len(term.Inputs)==len(fn.Results),"return shape")
   out:=[]rgFiniteV{};for _,id:=range term.Inputs{out=append(out,m.val(f,id))};return out
  default:rgFiniteBad("unmodeled terminator")
  }
 }
}

// This is a private same-process transaction fingerprint (not a portable
// serialized proof, and not an emission authority).
func rgFiniteSnapshot(p *IRProgram,b *typedIRInstanceBindings)string{
 var s strings.Builder
 fmt.Fprintf(&s,"%p/%p/%p/%d\n",p,b,b.Graph,b.Graph.expanded)
 for _,root:=range p.TestRoots{fmt.Fprintf(&s,"%p/%#v\n",root.Object,root)}
 for _,x:=range p.Files[1:]{fmt.Fprintf(&s,"%d/%s/%s/%p/%s\n",x.ID,x.Path,x.Physical,x.AST,externalSHA(x.Source))}
 for _,x:=range p.Types[1:]{fmt.Fprintf(&s,"%d/%#v\n",x.ID,x)}
 for _,x:=range p.Symbols[1:]{fmt.Fprintf(&s,"%d/%p/%#v\n",x.ID,x.Object,x)}
 for _,x:=range b.Graph.instances{
  fmt.Fprintf(&s,"%p/%d/%p/%p/%p/%p/%v/%v\n",x,x.ID,x.Origin,x.Package,x.Decl,x.Signature,x.External,x.InitOwner)
 }
 for _,f:=range p.Functions{
  fmt.Fprintf(&s,"%p/%p/%p/%d/%d/%d/%d/%d/%d/%v/%v/%v\n",f,f.Decl,f.Body,f.Symbol,f.Instance,f.Package,f.File,f.Entry,f.Receiver,f.Params,f.Results,f.Locals)
  fmt.Fprintf(&s,"%#v/%#v\n",f.Values,f.Places)
  for _,block:=range f.Blocks[1:]{
   fmt.Fprintf(&s,"%d/%#v\n",block.ID,block.Term)
   for _,i:=range block.Instrs{
    fmt.Fprintf(&s,"%#v",i);if i.Constant!=nil{fmt.Fprintf(&s,"/%d/%s",i.Constant.Kind(),i.Constant.ExactString())};s.WriteByte('\n')
   }
  }
 }
 return externalSHA([]byte(s.String()))
}
func rgFinitePrepare(p *IRProgram)(*typedIRInterfacePlanner,error){
 roots:=[]typedIRRoot{};for _,r:=range p.TestRoots{roots=append(roots,typedIRRoot{Func:r.Object})}
 b,e:=prepareTypedIRReachableFunctions(p,roots...);if e!=nil{return nil,e}
 for rounds:=0;rounds<16;rounds++{
  if e=lowerTypedIRInstances(p,b);e!=nil{return nil,e}
  inv,e:=collectTypedIRInterfaceInventory(p,b);if e!=nil{return nil,e}
  local,e:=inv.localRoots();if e!=nil{return nil,e}
  ni,nc:=len(b.Graph.instances),len(b.Graph.closures)
  if b.Graph.expanded!=ni{return nil,fmt.Errorf("incomplete actual graph")}
  if e=b.Graph.AddRoots(local);e!=nil{return nil,e}
  if ni!=len(b.Graph.instances)||nc!=len(b.Graph.closures){if e=b.AddConcreteBodies();e!=nil{return nil,e};continue}
  q,e:=inv.finish();if e!=nil{return nil,e}
  if e=bindTypedIRTestRoots(p,b);e!=nil{return nil,e}
  if _,e=prepareTypedIRStockWithStringIndexDiscovery(q,b,true);e!=nil{return nil,e}
  for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{if _,e=testingNativeFormatPlan(q,f,i);e!=nil{return nil,e}}}}
  more,e:=q.dynamicMethodRoots();if e!=nil{return nil,e}
  ni,nc=len(b.Graph.instances),len(b.Graph.closures)
  if e=b.Graph.AddRoots(more);e!=nil{return nil,e}
  if e=b.AddConcreteBodies();e!=nil{return nil,e}
  if ni!=len(b.Graph.instances)||nc!=len(b.Graph.closures){continue}
  if e=q.bindDynamicMethods(b);e!=nil{return nil,e}
  if e=bindTypedIRTestRoots(p,b);e!=nil{return nil,e}
  if e=prepareTypedIRTestingShort(q,b,typedIRTestingDefaultFlags);e!=nil{return nil,e}
  return q,verifyTypedIR(p)
 }
 return nil,fmt.Errorf("finite graph saturation budget")
}
func rgFiniteNew(p *IRProgram,q *typedIRInterfacePlanner)(m *rgFiniteMachine,err error){
 defer func(){if x:=recover();x!=nil{if stop,ok:=x.(rgFiniteStop);ok{m=nil;err=fmt.Errorf("%s",stop)}else{panic(x)}}}()
 rgFiniteNeed(p!=nil&&p.Compiler!=nil&&q!=nil&&q.program==p&&!q.inventoryPending&&q.familyBindings!=nil&&q.familyBindings.Program==p&&q.familyBindings.Graph!=nil&&q.stock!=nil&&q.stock.bindings==q.familyBindings&&q.stock.matches(p,q),"different finalized source/check transaction")
 rgFiniteNeed(p.Entry==0&&p.TestingPackage!=nil&&p.TestingType!=nil&&len(p.TestRoots)>0&&p.IntBits==64&&p.StockProfile!=nil&&p.StockProfile.GoVersion=="go1.26.3"&&p.StockProfile.GoOS=="linux"&&p.StockProfile.GoArch=="amd64"&&p.StockProfile.GoAMD64=="v1"&&p.StockProfile.GoFlags==""&&p.StockProfile.GoExperiment=="","different ordinary unit profile")
 rgFiniteNeed(!p.exampleSourceProofMode&&p.exampleSourceRoot==nil&&p.exampleCapture==nil&&p.archiveSource==nil&&p.archiveDisposableTerminal==nil&&p.archiveStartupPreview==nil&&p.ownedV7==nil&&p.pureSDKDiagnostic==nil&&p.readableModulePlan==nil&&p.manualPlan==nil&&p.externalPlan==nil&&p.externalManualProvider==nil&&p.externalValueStartup==nil&&p.externalValueEmission==nil&&len(p.externalManualEmissions)==0&&p.dependencyCapsuleInput==nil&&p.dependencyCapsuleProgram==nil&&p.capsuleProgress==nil&&p.manualResourcePlan==nil&&p.manualOrdinaryResources==nil&&p.manualLocalResourceSource==nil&&p.manualLocalResourcePlan==nil&&len(p.manualBodies)==0&&len(p.manualInitializers)==0&&len(p.manualInitializerOwners)==0&&p.manualManifestPath==""&&p.manualUnsafeRegions==nil&&p.selectedSourceDispositions==nil&&p.selectedSourceModules==nil&&p.selectedSourceUse==nil&&p.localSourceDisposition==nil&&p.selectedSubsetUse==nil&&p.selectedSubsetEndian==nil&&p.privateInitializerPartition==nil&&p.privateBoundedValueAppend==nil&&p.privateBoundedValueAppendPhases==nil&&p.boundedSpreadAppend==nil&&!p.constantEarlyReturnExplicitAppend&&p.Compiler.heapProfileName==""&&p.Compiler.heapClasses=="","unsupported source/effect profile")
 b:=q.familyBindings;g:=b.Graph
 rgFiniteNeed(g.archiveCutObservation==nil&&g.selectedSourceProgram==nil&&g.manualPlan==nil&&g.constantEarlyReturnProgram==nil&&g.expanded==len(g.instances)&&len(g.closures)==0&&len(g.instances)<=64,"not complete unreduced direct unit graph")
 for _,row:=range p.Packages[1:]{rgFiniteNeed(row.Source!=nil&&row.Source.Info!=nil&&len(row.Globals)==0&&len(row.InitOrder)==0&&len(row.InitFuncs)==0&&row.InitFunction==0&&len(row.Source.Info.InitOrder)==0,"unmodeled local startup")}
 for n,x:=range p.Files[1:]{
  rgFiniteNeed(x.ID==IRFileID(n+1)&&x.AST!=nil&&len(x.Source)>0,"unbound physical source")
  raw,e:=os.ReadFile(x.Physical);rgFiniteNeed(e==nil&&bytes.Equal(raw,x.Source),"different actual source bytes")
 }
 if e:=verifyTypedIR(p);e!=nil{return nil,e}
 m=&rgFiniteMachine{p:p,q:q,b:b,frames:map[IRSymbolID]rgFiniteFrameProof{},heap:map[rgFiniteID]rgFiniteV{},entered:map[IRSymbolID]int{},sites:map[string]bool{},incoming:map[string]IRSymbolID{},observed:map[string]IRSymbolID{}}
 for n,x:=range g.instances{
  rgFiniteNeed(x!=nil&&x.ID==IRInstanceID(n+1)&&!x.External&&!x.InitOwner&&x.constantEarlyReturn==nil&&x.Decl!=nil&&x.Origin!=nil&&x.Signature!=nil&&x.Package!=nil&&x.Package.Info!=nil&&x.Package.Info.Defs[x.Decl.Name]==x.Origin,"unmodeled concrete instance")
  sym:=b.functions[x.ID];f:=p.Function(sym)
  rgFiniteNeed(f!=nil&&f.Symbol==sym&&f.Instance==x.ID&&f.Decl==x.Decl&&f.Body==x.Decl.Body&&p.SourcePackage(f.Package)==x.Package&&p.Symbols[sym].Object==x.Origin&&f.Closure==0&&!f.InitOwner&&f.ManualAdapter==0&&f.localResource==nil&&f.RangeDeferOwner==0&&len(f.Captures)==0&&len(f.CapturedCells)==0&&len(f.Params)<=8&&len(f.Locals)<=32&&len(f.Blocks)<=64&&!x.Signature.Variadic(),"different actual source body")
  _,duplicate:=m.frames[sym];rgFiniteNeed(!duplicate,"duplicate actual body")
  nodes:=map[IRSpan][]ast.Node{};ast.Inspect(f.Decl,func(n ast.Node)bool{if n!=nil{span:=p.SpanNode(n);nodes[span]=append(nodes[span],n)};return true})
  m.frames[sym]=rgFiniteFrameProof{f,nodes,x.Package}
 }
 rgFiniteNeed(len(m.frames)==len(p.Functions),"actual concrete body roster")
 for sym,proof:=range m.frames{
  f:=proof.f;refs:=map[IRValueID]IRSymbolID{};used:=map[IRValueID]int{}
  for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
   if i.Op==IRMethodRef{
    rgFiniteNeed(len(i.Results)==1&&i.Results[0]!=0&&i.Symbol!=0&&m.sourceCall(f,i.Span,i.Symbol,true),"unowned method formation")
    rgFiniteNeed(refs[i.Results[0]]==0,"duplicate callable result");refs[i.Results[0]]=i.Symbol
   }
  }}
  // Exhaustive use census: no callable copy, storage, alias, place or
  // terminator escape. This subset supports solely sampled method calls.
  for _,pl:=range f.Places[1:]{rgFiniteNeed(refs[pl.Base]==0&&refs[pl.Index]==0,"callable in place")}
  for _,block:=range f.Blocks[1:]{
   for _,v:=range block.Term.Inputs{rgFiniteNeed(refs[v]==0,"callable in terminator")}
   for n,i:=range block.Instrs{
    for _,v:=range i.Inputs{rgFiniteNeed(refs[v]==0,"callable input escape")}
    for _,c:=range i.SelectCases{rgFiniteNeed(refs[c.Channel]==0&&refs[c.Send]==0,"callable in select")}
    if i.Callee!=0{rgFiniteNeed(i.Op==IRCall&&refs[i.Callee]!=0,"unknown callable use");used[i.Callee]++}
    if i.Op!=IRCall{continue}
    key:=fmt.Sprintf("%d/%d/%d",sym,block.ID,n)
    if m.panicSite(f,i){m.sites[key]=true;continue}
    target:=i.Symbol
    if i.Callee!=0{target=refs[i.Callee]}else{rgFiniteNeed(target!=0&&m.sourceCall(f,i.Span,target,false),"unowned direct physical call")}
    _,ok:=m.frames[target];rgFiniteNeed(ok,"unowned physical call target")
    m.incoming[key]=target
   }
  }
  for v:=range refs{rgFiniteNeed(used[v]==1,"not sole sampled callable use")}
 }
 rgFiniteNeed(len(m.sites)>0,"no actual explicit panic candidate")
 m.physical=rgFiniteSnapshot(p,b)
 return m,nil
}
func(m *rgFiniteMachine) prove()(stop string){
 defer func(){if x:=recover();x!=nil{if what,ok:=x.(rgFiniteStop);ok{stop=string(what)}else{panic(x)}}}()
 rgFiniteNeed(m.q.stock.matches(m.p,m.q)&&m.q.familyBindings==m.b&&m.physical==rgFiniteSnapshot(m.p,m.b),"stale physical source graph")
 for _,x:=range m.p.Files[1:]{raw,e:=os.ReadFile(x.Physical);rgFiniteNeed(e==nil&&bytes.Equal(raw,x.Source),"stale source bytes")}
 rgFiniteNeed(!m.used,"consumed finite proof")
 m.used=true
 rgFiniteNeed(verifyTypedIR(m.p)==nil,"different checked IR")
 // Stage A intentionally accepts only one real root per machine. No
 // cross-root heap state or startup theorem, no dropped second root.
 rgFiniteNeed(len(m.p.TestRoots)==1,"Stage A root count")
 r:=m.p.TestRoots[0];proof,ok:=m.frames[r.Symbol]
 rgFiniteNeed(ok&&proof.source.Info.Defs[proof.f.Decl.Name]==r.Object&&len(proof.f.Params)==1&&proof.f.Receiver==0&&len(proof.f.Results)==0,"different actual Test root")
 formal:=m.local(proof.f,proof.f.Params[0])
 rgFiniteNeed(types.Identical(rgFiniteType(m.p,formal.Type),types.NewPointer(m.p.TestingType)),"different canonical T formal")
 m.call(r.Symbol,nil,[]rgFiniteV{{T:formal.Type,Kind:'u'}},0,0,0,-1)
 rgFiniteNeed(reflect.DeepEqual(m.incoming,m.observed),"unobserved physical local callsite")
 // Never conflate unentered concrete functions with no-panic. All
 // closed actual bodies must have some physical dynamic invocation.
 rgFiniteNeed(len(m.entered)==len(m.frames),"unentered concrete body")
 for sym:=range m.frames{rgFiniteNeed(m.entered[sym]>0,"unentered graph row")}
 rgFiniteNeed(m.physical==rgFiniteSnapshot(m.p,m.b),"changed physical graph during proof")
 return ""
}
const rgFiniteProduction = `package link

type Cell[T any] struct { Value T; Next *Cell[T] }
func New[T any](v T) *Cell[T] { return &Cell[T]{v,nil} }
func Swap[T any](c,next *Cell[T]) *Cell[T] { c.Next=next; return next }
func (c *Cell[T]) Step(ignored *Cell[T]) *Cell[T] {
 if c==nil { panic("empty cell") }
 return c.Next
}
`
const rgFiniteUnit = `package trace
import ("testing"; "example.invalid/finite-callstate/link")
func TestTrace(t *testing.T) {
 a:=link.New(1)
 b:=link.New(2)
 alias:=a
 alias.Next=b
 cur:=a
 for i:=0;i<2;i++ { cur=cur.Step(nil) }
 if cur!=nil { panic("not exhausted") }
}
`
func rgFiniteLoad(t *testing.T,source string)(*IRProgram,*rgFiniteMachine){
 t.Helper()
 files:=map[string][]byte{"go.mod":[]byte("module example.invalid/finite-callstate\n\ngo 1.18\n"),"link/link.go":[]byte(rgFiniteProduction),"trace/trace.go":[]byte("package trace\n"),"trace/trace_test.go":[]byte(source)}
 root,_:=typedIRTestingFmtRelativeFixture(t,files)
 p,e:=loadTypedIR(root,"./trace","unit");if e!=nil{t.Fatal("actual source selection",e)}
 q,e:=rgFinitePrepare(p);if e!=nil{t.Fatal("actual finite ordinary graph",e)}
 m,e:=rgFiniteNew(p,q);if e!=nil{t.Fatal("actual finite proof source/graph fence",e)}
 typedIRExampleCoreRequireTree(t,root,files)
 return p,m
}
func TestTypedIRPrivateFiniteCallstateStageA(t *testing.T){
 typedIRTestingFmtRelativeRequireProfile(t)
 p,m:=rgFiniteLoad(t,rgFiniteUnit)
 stop:=m.prove();if stop!=""{t.Fatal("actual selected bounded source refused",stop)}
 if len(m.rows)!=2||m.rows[0].Instance!=m.rows[1].Instance||m.rows[0].Block!=m.rows[1].Block||m.rows[0].Instr!=m.rows[1].Instr||m.rows[0].Frame==m.rows[1].Frame||m.rows[0]==m.rows[1]||m.calls!=5||len(m.edges)!=5||len(m.incoming)!=3||len(m.sites)!=2{t.Fatal("different actual calls/allocations",m.rows,m.calls,m.sites)}
 first,second:=m.heap[m.rows[0]],m.heap[m.rows[1]]
 // Observe actual record state by typed actual field positions in this
 // authored fixture, not as a premise or general verifier inference.
 if len(first.Fields)!=2||len(second.Fields)!=2||first.Fields[0].N!=1||second.Fields[0].N!=2||first.Fields[1].P!=m.rows[1]||second.Fields[1].P!=(rgFiniteID{}){t.Fatal("different actual live alias state",first,second)}
 t.Logf("actual source-only finite record: roots=%d bodies=%d calls=%d alloc=%v sites=%d; no emitted or runtime authority",len(p.TestRoots),len(m.frames),m.calls,m.rows,len(m.sites))
 // Independent copied physical loop guard. Real alternate source
 // tests below are freshly selected; this is a stale-transaction control.
 var changed *IRInstr
 for _,f:=range p.Functions{for bi:=range f.Blocks[1:]{for j:=range f.Blocks[bi+1].Instrs{
  i:=&f.Blocks[bi+1].Instrs[j];if i.Op==IRBinary&&i.Token==token.LSS{changed=i}
 }}}
 if changed==nil{t.Fatal("missing actual loop guard")}
 old:=changed.Token;changed.Token=token.LEQ
 if e:=verifyTypedIR(p);e!=nil{changed.Token=old;t.Fatal("copied typed guard generic verifier",e)}
 if got:=m.prove();got!="stale physical source graph"{changed.Token=old;t.Fatal("copied guard reused source proof",got)}
 changed.Token=old
 if e:=verifyTypedIR(p);e!=nil{t.Fatal("restored graph",e)}
 fresh,e:=rgFiniteNew(p,m.q);if e!=nil||fresh.prove()!=""||!reflect.DeepEqual(fresh.rows,m.rows){t.Fatal("restored exact finite proof",e)}
}
func TestTypedIRPrivateFiniteCallstateStageASampledReceiver(t *testing.T){
 typedIRTestingFmtRelativeRequireProfile(t)
 source:=`package trace
import ("testing"; "example.invalid/finite-callstate/link")
func TestTrace(t *testing.T){
 a:=link.New(1); b:=link.New(2); h:=link.New(3)
 a.Next=b
 h.Next=a
 cur:=h.Next.Step(link.Swap(h, nil))
 if cur==nil {panic("missing sampled receiver")}
 cur=cur.Step(nil)
 if cur!=nil {panic("not exhausted")}
}
`
 _,m:=rgFiniteLoad(t,source)
 if stop:=m.prove();stop!=""{t.Fatal("actual sampled receiver/control declined",stop)}
 if len(m.rows)!=3||m.calls!=7||len(m.edges)!=7||len(m.incoming)!=6||len(m.sites)!=3{t.Fatal("different sampled receiver actual path",m.rows,m.edges,m.incoming,m.sites)}
 if m.heap[m.rows[2]].Fields[1].P!=(rgFiniteID{})||m.heap[m.rows[0]].Fields[1].P!=m.rows[1]{t.Fatal("argument mutation or captured receiver state lost")}
 // Source variant genuinely dereferences the now nil live field after
 // the argument mutation; never treat that as the sampled former value.
 const actual="cur:=h.Next.Step(link.Swap(h, nil))"
 const later="_=link.Swap(h, nil); cur:=h.Next.Step(nil)"
 if strings.Count(source,actual)!=1{t.Fatal("ambiguous actual sample")}
 _,bad:=rgFiniteLoad(t,strings.Replace(source,actual,later,1))
 if stop:=bad.prove();stop==""{t.Fatal("later nil receiver accepted")}
}
func TestTypedIRPrivateFiniteCallstateStageAAdverse(t *testing.T){
 typedIRTestingFmtRelativeRequireProfile(t)
 for _,tc:=range []struct{name,old,replacement string}{
  {"third-consume","i<2","i<3"},
  {"same-nominal-aliased-cycle","alias.Next=b","alias.Next=b; b.Next=a"},
  {"nil-first-link","alias.Next=b","alias.Next=b; alias.Next=nil"},
  {"unknown-external-handle","cur:=a","cur:=a; if t==nil {cur=b}"},
 }{
  t.Run(tc.name,func(t *testing.T){
   if strings.Count(rgFiniteUnit,tc.old)!=1{t.Fatal("ambiguous authored adverse source")}
   _,m:=rgFiniteLoad(t,strings.Replace(rgFiniteUnit,tc.old,tc.replacement,1))
   stop:=m.prove();if stop==""{t.Fatal("different actual adverse source accepted")}
   if tc.name=="unknown-external-handle"&&!strings.Contains(stop,"unknown"){t.Fatal("adverse unknown branch not observed",stop)}
   t.Logf("actual selected adverse HOLD: %s",stop)
  })
 }
}
