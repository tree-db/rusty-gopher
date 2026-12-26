package compiler

import ("go/types";"runtime";"strings";"testing")

func TestTypedIRParentMethodMembership(t *testing.T){
 rows:=[]struct{name,source string;refuse bool;globals int}{
  {"parent-nonempty-membership-rebox",`package main
type Badge interface{Mark()}
type Red uint32
type Blue uint32
func (Red) Mark(){}
func (Blue) Mark(){}
func check(n uint32)uint32{
 var tagged Badge=Red(n)
 var erased any=tagged
 restored,ok:=erased.(Badge)
 if !ok{return 1}
 r,isRed:=restored.(Red)
 if !isRed{return 2}
 if tagged==Blue(n){return 3}
 if tagged!=Red(n){return 4}
 if erased!=r{return 5}
 return uint32(r)
}
func worker(c chan any){c<-uint16(9)}
func main(){c:=make(chan any,1);go worker(c);println(check(71),(<-c).(uint16))}
`,false,0},
  {"parent-only-methodful-global-header",`package main
type Tagged interface{mark()}
type Item uint16
func (Item) mark(){}
var token=Item(13)
var tagged Tagged=token
func check(n uint16)uint16{
 v,ok:=tagged.(Item);if !ok{return 1}
 var e any=tagged
 z,yes:=e.(Tagged);if !yes{return 2}
 if z==Item(n){return uint16(v)}
 return 3
}
func worker(c chan any){c<-int16(-7)}
func main(){c:=make(chan any,1);go worker(c);println(check(13),(<-c).(int16))}
`,false,2},
  {"parent-local-typed-nil-methodful-pointer",`package main
type Marker interface{Mark()}
type Token int
func (*Token) Mark(){}
func check(n int)int{
 var p *Token
 var m Marker=p
 if m==nil{return 1}
 q,ok:=m.(*Token);if !ok{return 2};if q!=nil{return 3}
 v:=Token(n);m=&v
 q,ok=m.(*Token);if !ok{return 4};if q!=&v{return 5}
 *q+=2
 return int(v)
}
func worker(c chan any){c<-uint16(6)}
func main(){c:=make(chan any,1);go worker(c);println(check(19),(<-c).(uint16))}
`,false,0},
  {"actual-local-dynamic-method-invocation-ordinary",`package main
type Badge interface{Code()int}
type Red int
func(r Red) Code()int{return int(r)+1}
func check(n int)int{var v Badge=Red(n);return v.Code()}
func worker(c chan any){c<-uint16(3)}
func main(){c:=make(chan any,1);go worker(c);println(check(8),(<-c).(uint16))}
`,false,0},
  {"worker-local-nonnil-dynamic-invocation-stays-shared",`package main
type Badge interface{Code()int}
type Red int
func(r Red) Code()int{return int(r)+2}
func worker(c chan any){var v Badge=Red(9);c<-v.Code()}
func main(){c:=make(chan any,1);go worker(c);println((<-c).(int))}
`,true,0},
  {"worker-methodful-assertion-stays-separate",`package main
type Badge interface{Mark()}
type Red uint16
func(Red) Mark(){}
func worker(c chan any,done chan bool){x:=<-c;_,ok:=x.(Badge);done<-ok}
func main(){c:=make(chan any,1);done:=make(chan bool,1);go worker(c,done);c<-Red(8);println(<-done)}
`,true,0},
  {"returned-methodful-header-actually-enters-worker-transport",`package main
type Badge interface{Mark()}
type Red uint16
func(Red) Mark(){}
func choose(n uint16)Badge{return Red(n)}
func worker(c chan any,done chan uint16){x:=<-c;v,ok:=x.(Red);if ok{done<-uint16(v)}else{done<-0}}
func main(){c:=make(chan any,1);done:=make(chan uint16,1);go worker(c,done);item:=choose(8);c<-item;println(<-done)}
`,true,0},
  {"methodful-reference-boundary-stays-separate",`package main
type Badge interface{Mark()}
type Red uint16
func(Red) Mark(){}
func choose(n uint16)Badge{return Red(n)}
func worker(c chan any){c<-uint16(3)}
func main(){c:=make(chan any,1);go worker(c);item:=choose(8);_,ok:=item.(Red);println(ok,(<-c).(uint16))}
`,true,0},
 }
 for _,row:=range rows{t.Run(row.name,func(t *testing.T){
   dynamicLocal:=row.name=="actual-local-dynamic-method-invocation-ordinary"
   dynamicWorker:=row.name=="worker-local-nonnil-dynamic-invocation-stays-shared"
   p:=frozenArrayCheckedPhysicalCommand(t,row.source)
   p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
   b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
   if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
   inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
   roots,err:=inventory.localRoots();if err!=nil{t.Fatal(err)}
   if len(roots)!=0&&!row.refuse&&!dynamicLocal{t.Fatal("membership-only value demanded local method roots")}
   q,err:=inventory.finish();if err!=nil{t.Fatal(err)}
   if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
   roots,err=q.dynamicMethodRoots();if err!=nil{t.Fatal(err)}
   if len(roots)!=0&&!row.refuse&&!dynamicLocal{t.Fatal("ordinary membership is not dynamic invocation")}
   if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
   if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
   // The actual invocation adverse demands new concrete method shells.
   // Lower these real bodies before the common checked IR verifier.
   if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
   if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
   if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
   shared,err:=prepareTypedIRSharedPointers(p,q)
   if row.name=="methodful-reference-boundary-stays-separate"||row.name=="returned-methodful-header-actually-enters-worker-transport"{
    // The older value-only helper certificate still cannot represent this
    // reference result. The new closed region can own both actual sides
    // of the ABI only when the returned header stays inside the parent.
    var choose *IRFunction
    entry:=p.Function(p.Entry)
    for _,fn:=range p.Functions{if name,ok:=p.Symbols[fn.Symbol].Object.(*types.Func);ok&&name.Name()=="choose"{if choose!=nil{t.Fatal("duplicate checked helper")};choose=fn}}
    if choose==nil{t.Fatal("missing checked helper")}
    if old:=prepareTypedIRParentCalls(p,q);old.owns(choose){t.Fatal("old value ABI proof broadened")}
    if row.name=="returned-methodful-header-actually-enters-worker-transport"{
     proof:=prepareTypedIRParentRegion(p,q,true)
     if proof.owns(choose)||err==nil||shared!=nil{t.Fatal("actual returned methodful header crossed worker transport")}
     return
    }
    if err!=nil||shared==nil||shared.region==nil||!shared.region.owns(choose){t.Fatalf("ordinary parent reference ABI not proved: %v",err)}
    proof:=shared.region
    called,asserted:=false,false
    for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
     if i.Op==IRCall{
      if target,ok:=typedIRRegionDirectTarget(b,entry,i);ok&&target==choose{
       if len(i.Results)!=1||!proof.at(entry,block.ID,j,i)||!proof.value(entry,i.Results[0]){t.Fatal("wrong actual ordinary reference call/result carrier")}
       v,e:=irInterfaceValueType(p,entry,i.Results[0]);if e!=nil{t.Fatal(e)}
       in,ok:=typedIRRuntimeInterface(v);if !ok||in.NumMethods()!=1{t.Fatal("actual methodful result missing")}
       called=true
      }
     }
     if i.Op==IRTypeAssert&&len(i.Inputs)==1&&len(i.Results)==2{
      source,e:=irInterfaceValueType(p,entry,i.Inputs[0]);if e!=nil{t.Fatal(e)}
      in,ok:=typedIRRuntimeInterface(source);if !ok||in.NumMethods()!=1{continue}
      if !proof.at(entry,block.ID,j,i)||!proof.value(entry,i.Inputs[0]){t.Fatal("actual methodful assertion escaped ordinary region")}
      asserted=true
     }
    }}
    if !called||!asserted{t.Fatal("actual parent reference call/assertion missing")}
    for _,needed:=range q.demanded{if needed{t.Fatal("membership became dynamic method invocation")}}
    if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
    rs:=string(p.Compiler.files["src/go/program.rs"])
    for _,part:=range []string{"crate::go_interface::InterfaceValue","crate::go_shared_empty_interface::SharedInterface","std::thread::spawn(move ||"}{if !strings.Contains(rs,part){t.Fatal("missing ordinary/shared carrier "+part)}}
    return
   }
   if dynamicLocal||dynamicWorker{
    // The original check body has always been parent-only; its former
    // refusal was the local interface load, not shared method authority.
    // Validate the actual new must-nonnil certificate and exact method
    // effect rather than treating a successful planner as sufficient.
    // An otherwise identical local nonnil receiver in a real worker
    // must not gain ordinary representation or shared dynamic dispatch.
    methods,ok:=prepareTypedIRRegionDynamicEffects(b,q)
    if !ok||methods==nil||len(methods.targets)!=1||len(methods.edges)!=2{t.Fatal("actual one concrete method/box/call proof missing")}
    origins:=prepareTypedIRParentDynamicOrigins(p,q)
    if origins==nil{t.Fatal("missing actual original dynamic may-tag analysis")}
    local:=newTypedIRRegionLocalNonnil(b,origins)
    if local==nil{t.Fatal("missing actual local receiver must proof")}
    keys:=map[typedIRMethodID]typedIRMethodIdentity{}
    demands:=0
    for _,k:=range q.methods{keys[k.ID]=k;if q.demanded[k.ID]{demands++}}
    if demands!=1{t.Fatal("actual one demanded method key differs")}
    red:=p.SourcePackage(1).Type.Scope().Lookup("Red")
    if red==nil{t.Fatal("missing actual concrete Red descriptor")}
    proof:=prepareTypedIRParentRegion(p,q,true)
    expectedOwner:="check";if dynamicWorker{expectedOwner="worker"}
    boxes,calls:=0,0
    for site,targets:=range methods.edges{
     if len(targets)!=1||site.f.Decl==nil||site.f.Decl.Name==nil||site.f.Decl.Name.Name!=expectedOwner{t.Fatal("actual local box/call owner differs")}
     target:=targets[0]
     if target==nil||!methods.targets[target]||target.Decl==nil||target.Decl.Name==nil||target.Decl.Name.Name!="Code"||target.Receiver==0||
        !types.Identical(typedIRMethodSiteType(p,p.Symbols[target.Receiver].Type),red.Type()){
      t.Fatal("actual concrete local method target differs")
     }
     if old:=prepareTypedIRParentCalls(p,q);old.owns(site.f){t.Fatal("membership-only helper proof independently broadened")}
     if dynamicLocal&&(!proof.owns(site.f)||!proof.owns(target)){t.Fatal("actual parent helper/method not wholly ordinary")}
     if dynamicWorker&&(proof.owns(site.f)||proof.owns(target)){t.Fatal("worker local receiver donated ordinary target ownership")}
     i:=site.f.Blocks[site.b].Instrs[site.j]
     switch i.Op{
     case IRBox:
      boxes++
      node:=origins.node(site.f,i.Results[0]);tag:=origins.concreteBoxes[node]
      d:=origins.boxed[tag]
      if d==nil||!types.Identical(d.Go,red.Type()){t.Fatal("actual Red box missing")}
     case IRCallInterface:
      calls++
      node:=origins.node(site.f,i.Inputs[0]);row:=origins.rows[node]
      prod:=origins.producer[node]
      if row==nil||row.top||!row.tags[0]||len(row.tags)!=2||prod.Op!=IRLoad||len(prod.Places)!=1{
       t.Fatal("actual source local receiver must retain original may-nil and Red tag")
      }
      pl:=site.f.Places[prod.Places[0]]
      if pl.Kind!=IRPlaceSymbol||pl.Symbol==0||p.Symbols[pl.Symbol].Object==nil||p.Symbols[pl.Symbol].Object.Name()!="v"{
       t.Fatal("actual whole local receiver variable differs")
      }
      key,tags,ok:=typedIRRegionDynamicCall(b,q,origins,local,site.f,i,keys)
      if !ok||key==0||!q.demanded[key]||keys[key].IDName!="Code"||len(tags)!=1||tags[0]||!row.tags[0]{
       t.Fatal("actual local CFG receiver proof did not remove only nil")
      }
      for tag:=range row.tags{if tag!=0&&(!tags[tag]||origins.boxed[tag]==nil||!types.Identical(origins.boxed[tag].Go,red.Type())){
       t.Fatal("actual concrete may-tag was changed")
      }}
     default:t.Fatal("unrelated site in actual dynamic effect graph")
     }
    }
    if boxes!=1||calls!=1{t.Fatal("actual one box/one dynamic invocation differs")}
    if dynamicWorker{
     if proof!=nil||err==nil||shared!=nil{t.Fatal("local nonnil worker method crossed ordinary/shared effect cut")}
     if err=emitTypedIR(p,q);err==nil{t.Fatal("actual worker-local dynamic invocation emitted")}
     return
    }
    if err!=nil||shared==nil||shared.region==nil||proof==nil||!shared.emptyInterface{t.Fatalf("actual ordinary local receiver/shared worker proof lost: %v",err)}
    for _,fn:=range p.Functions{for _,block:=range fn.Blocks[1:]{for j,i:=range block.Instrs{
     if (i.Op==IRGo||i.Op==IRChanSend||i.Op==IRChanRecv)&&(proof.owns(fn)||proof.at(fn,block.ID,j,i)){t.Fatal("ordinary dynamic proof captured shared worker effect")}
    }}}
    if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
    rs:=string(p.Compiler.files["src/go/program.rs"])
    for _,marker:=range []string{"crate::go_interface::BoxBuilder",".bind_method::<",".method::<","crate::go_shared_empty_interface::SharedInterface","std::thread::spawn(move ||"}{
     if !strings.Contains(rs,marker){t.Fatal("actual proved ordinary dynamic receiver/carrier missing "+marker)}
    }
    return
   }
   if row.refuse{if err==nil||shared!=nil{t.Fatal("unsupported methodful shared effect granted")};return}
   if err!=nil||shared==nil||shared.parentCalls==nil{t.Fatalf("missing ordinary method-set state: %v",err)}
   for _,needed:=range q.demanded{if needed{t.Fatal("actual dynamic method unexpectedly demanded")}}
   h:=shared.parentCalls
   if len(h.exclusive)!=row.globals{t.Fatal("wrong parent-only package storage")}
   nonempty:=0
   for _,fn:=range p.Functions{for _,v:=range fn.Values[1:]{
    if v.Type==0||int(v.Type)>=len(p.Types)||p.Types[v.Type].Go==nil{continue}
    lt,ok:=p.Types[v.Type].Go.Underlying().(*types.Interface)
    if !ok||lt.NumMethods()==0{continue}
    nonempty++
    if !h.owns(fn){t.Fatal("methodful header not in certified ordinary frame")}
    if typedIRParentPureType(p.Types[v.Type].Go,map[types.Type]bool{})||!typedIRParentPureTypeMembership(p.Types[v.Type].Go,map[types.Type]bool{},true){t.Fatal("membership-only type proof is not distinct")}
   }}
   if nonempty==0{t.Fatal("no actual methodful value")}
   if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
   rs:=string(p.Compiler.files["src/go/program.rs"])
   for _,s:=range []string{"crate::go_interface::InterfaceValue","crate::go_shared_empty_interface::SharedInterface","std::thread::spawn(move ||"}{if !strings.Contains(rs,s){t.Fatalf("missing actual carrier %s",s)}}
   for id:=range h.exclusive{
    if !h.ordinaryGlobal(id){t.Fatal("ordinary global membership missing")}
    e:=irRustEmitter{p:p};if !strings.Contains(rs,"pub static "+e.unqualified(id)+": crate::go_memory::Place<"){t.Fatal("global did not retain ordinary carrier")}
   }
 })}
}
