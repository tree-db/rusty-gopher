package compiler

import (
 "go/ast"
 "go/token"
 "go/types"
 "reflect"
 "testing"
)

// An actual synthetic initializer, ordinary declaration and lifted
// closure all keep their original source-frame ownership proof. The
// index narrows only span candidates, never substitutes frame identity.
func TestTypedIRRegionDynamicIndexedSourceEquivalence(t *testing.T){
 p,b,_:=typedIRCheckedParentDynamicRegionCommand(t,`package main
type Strategy interface{ Eval(int)int }
type Mark int
func(m Mark) Eval(k int)int{return int(m)+k}
func choose()Strategy{return Mark(3)}
var started=choose().Eval(2)
func main(){invoke:=func(){println(choose().Eval(4))};invoke();println(choose().Eval(started))}
`)
 files:=newTypedIRRecursiveMethodFileIndex(p)
 roles:=map[string]int{}
 for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
  if i.Op!=IRCallInterface{continue}
  role:="ordinary";if f.InitOwner{role="startup"}else if f.Closure!=0{role="closure"}
  roles[role]++
  accept:=func(e ast.Expr)bool{_,ok:=e.(*ast.CallExpr);return ok}
  a,s,owner,ok:=typedIRWorkerLocalSource(b,f,i.Span,accept)
  got,src,inst,indexed:=typedIRWorkerLocalSourceWithFileIndex(b,f,i.Span,accept,files)
  if !ok||!indexed||a!=got||s!=src||owner!=inst{t.Fatal("indexed source changed actual owner",role)}
  spans:=files.expressions(p,i.Span.File)
  exact:=spans[i.Span]
  // Deliberately duplicate an actual matching expression in the
  // private index, then restore. The uniqueness fence must still hold.
  spans[i.Span]=append(append([]ast.Expr(nil),exact...),a)
  _,_,_,accepted:=typedIRWorkerLocalSourceWithFileIndex(b,f,i.Span,accept,files)
  spans[i.Span]=exact
  if accepted{t.Fatal("indexed source accepted ambiguous physical candidate",role)}
  // A different program's index cannot donate source authority.
  foreign:=newTypedIRRecursiveMethodFileIndex(&IRProgram{})
  a2,s2,i2,ok2:=typedIRWorkerLocalSourceWithFileIndex(b,f,i.Span,accept,foreign)
  if !ok2||a2!=a||s2!=s||i2!=owner{t.Fatal("unavailable index did not retain original lookup",role)}
 }}}
 if roles["ordinary"]!=1||roles["startup"]!=1||roles["closure"]!=1{t.Fatal("actual source role roster differs",roles)}
}

func typedIRParentOriginLinearBoxedTag(boxed map[IRTypeID]*typedIRDynamicType,t types.Type)IRTypeID{
 var id IRTypeID
 for k,d:=range boxed{if d!=nil&&d.Go!=nil&&types.Identical(d.Go,t){if id!=0{return 0};id=k}}
 return id
}

func TestTypedIRParentOriginCanonicalTypeIndexEquivalence(t *testing.T){
 p,_,q:=typedIRCheckedParentDynamicRegionCommand(t,`package main
type Alias = []int
type Wrapped[T any] struct{ Value T }
func main(){
 var a any=Alias{1,2}
 var b any=Wrapped[int]{Value:3}
 var c any=Wrapped[uint16]{Value:4}
 var d any=[2]int{5,6}
 var e any=map[int]int{7:8}
 var f any=struct{ X int }{X:9}
 println(a==nil,b==nil,c==nil,d==nil,e==nil,f==nil)
}
`)
 origins:=prepareTypedIRParentDynamicOrigins(p,q)
 if origins==nil||len(origins.concreteBoxes)!=6||len(origins.boxed)!=6{t.Fatal("actual canonical concrete box roster differs")}
 index:=newTypedIRParentOriginTypeIndex(origins.boxed)
 for _,typ:=range p.Types[1:]{if typ.Go==nil{continue};actual:=types.Default(typ.Go)
  if index.lookup(actual)!=typedIRParentOriginLinearBoxedTag(origins.boxed,actual){t.Fatal("indexed actual checked type identity differs",actual)}
 }
 alias:=p.SourcePackage(1).Type.Scope().Lookup("Alias")
 if alias==nil||index.lookup(alias.Type())==0||index.lookup(alias.Type())!=index.lookup(types.NewSlice(types.Typ[types.Int])){
  t.Fatal("actual alias and structurally identical slice lost canonical tag")
 }
 seen:=map[IRTypeID]bool{}
 for node,id:=range origins.concreteBoxes{
  row:=origins.rows[node];d:=origins.boxed[id];prod:=origins.producer[node]
  if row==nil||row.top||len(row.tags)!=1||!row.tags[id]||d==nil||prod.Op!=IRBox||
     index.lookup(d.Go)!=id{t.Fatal("actual concrete box producer/tag changed")}
  seen[id]=true
 }
 if len(seen)!=6{t.Fatal("actual concrete box tags not distinct")}

 // Separate exact identity/ambiguity controls, without mutating the
 // actual planner's checked inventory. Buckets are not identity.
 ip:=types.Typ[types.Int];leftPkg:=types.NewPackage("example.org/left","p");rightPkg:=types.NewPackage("example.org/right","p")
 record:=func(pkg *types.Package,tag string)types.Type{return types.NewStruct([]*types.Var{types.NewField(token.NoPos,pkg,"hidden",ip,false)},[]string{tag})}
 r1,r2,r3,r4:=record(leftPkg,"a"),record(leftPkg,"a"),record(rightPkg,"a"),record(leftPkg,"b")
 sig:=func(name string)*types.Signature{return types.NewSignatureType(nil,nil,nil,types.NewTuple(types.NewVar(token.NoPos,nil,name,ip)),types.NewTuple(),false)}
 f1,f2:=sig("a"),sig("b")
 s1,s2:=types.NewSlice(ip),types.NewSlice(ip)
 boxed:=map[IRTypeID]*typedIRDynamicType{
  1:{ID:1,Go:r1},2:{ID:2,Go:r3},3:{ID:3,Go:r4},
  4:{ID:4,Go:f1},5:{ID:5,Go:s1},
 }
 x:=newTypedIRParentOriginTypeIndex(boxed)
 for _,typ:=range []types.Type{r1,r2,r3,r4,f1,f2,s1,s2,types.NewArray(ip,3),types.NewChan(types.SendOnly,ip)}{
  if x.lookup(typ)!=typedIRParentOriginLinearBoxedTag(boxed,typ){t.Fatal("exact bucket/fallback comparison differs",typ)}
 }
 if x.lookup(r2)!=1||x.lookup(r3)!=2||x.lookup(r4)!=3||x.lookup(f2)!=4||x.lookup(s2)!=5||x.fingerprint(f2,0)!=0{
  t.Fatal("exact anonymous record identity or signature fallback not exercised")
 }
 boxed[6]=&typedIRDynamicType{ID:6,Go:s2}
 boxed[7]=&typedIRDynamicType{ID:7,Go:f2}
 duplicate:=newTypedIRParentOriginTypeIndex(boxed)
 if duplicate.lookup(s1)!=0||duplicate.lookup(f1)!=0{t.Fatal("ambiguous indexed or fallback identity selected")}
 // Simulate an identical indexed descriptor falling back on a
 // bounded walk. The ordinary indexed lookup must still scan that
 // fallback row and reject ambiguity rather than pick the first.
 k:=duplicate.fingerprint(s1,0)
 duplicate.buckets[k]=[]IRTypeID{5}
 duplicate.fallback=append(duplicate.fallback,6)
 if duplicate.lookup(s1)!=0{t.Fatal("indexed lookup ignored ambiguous fallback descriptor")}
}

func TestTypedIRRegionDynamicEffectsTransactionRecordRetry(t *testing.T){
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,`package main
type Packet struct{ C chan int }
type Strategy interface{ Eval(int)int }
type Left struct{ Values []int }
func(l Left) Eval(k int)int{return l.Values[0]+k}
type Right struct{ Values map[int]int }
func(r Right) Eval(k int)int{return r.Values[k]}
func choose(flag bool)Strategy{if flag{return Left{Values:[]int{3}}};return Right{Values:map[int]int{7:9}}}
func worker(out chan any){var p Packet;copy:=p;_=copy;out<-uint16(7)}
func main(){out:=make(chan any,1);go worker(out);var p Packet;copy:=p;_=copy;n:=int((<-out).(uint16));println(choose(n>3).Eval(n))}
`)
 var packet IRTypeID
 obj:=p.SourcePackage(1).Type.Scope().Lookup("Packet")
 if obj==nil{t.Fatal("missing actual record")}
 for _,row:=range p.Types[1:]{if row.Go!=nil&&types.Identical(row.Go,obj.Type()){if packet!=0{t.Fatal("duplicate actual record")};packet=row.ID}}
 if packet==0{t.Fatal("missing canonical record")}
 evidence:=&typedIRRegionMethodEvidence{}
 records:=map[IRTypeID]bool{}
 first:=prepareTypedIRParentRegionCandidateWithMethods(p,q,true,records,evidence)
 if first!=nil||!records[packet]||!evidence.dynamicBound||!evidence.dynamicOK||evidence.dynamic==nil{
  t.Fatal("actual first dual-record conflict/dynamic evidence missing")
 }
 cached:=evidence.dynamic
 changed:=map[IRTypeID]bool{};for id,on:=range records{changed[id]=on}
 second:=prepareTypedIRParentRegionCandidateWithMethods(p,q,true,records,evidence)
 fresh:=prepareTypedIRParentRegionCandidate(p,q,true,changed)
 if second==nil||fresh==nil||evidence.dynamic!=cached||!reflect.DeepEqual(second,fresh)||
    second.record(packet){t.Fatal("cached retry did not recompute exact changed record ownership")}
 count:=0
 for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
  if i.Op==IRCallInterface{count++;if !second.dynamicCall(f,block.ID,j,i){t.Fatal("independent actual dynamic call lost ordinary custody")}}
 }}}
 if count!=1{t.Fatal("actual dynamic call roster differs")}
 qcopy:=*q
 if got,ok:=evidence.resolveDynamic(b,&qcopy);ok||got!=nil{t.Fatal("dynamic evidence lent to another planner")}
 if got,ok:=evidence.resolveDynamic(b,q);!ok||got!=cached{t.Fatal("exact transaction did not reuse immutable evidence")}
 if err:=emitTypedIR(p,q);err!=nil{t.Fatal(err)}

 // Distinct nil-receiver source: cache the existing refusal, never
 // authorize it or borrow a success from a separate transaction.
 p2,b2,q2:=typedIRCheckedParentDynamicRegionCommand(t,`package main
type Strategy interface{Eval(int)int}
type Mark int
func(m Mark) Eval(k int)int{return int(m)+k}
func maybe(flag bool)Strategy{if flag{return Mark(8)};return nil}
func worker(out chan any){out<-uint16(2)}
func main(){out:=make(chan any,1);go worker(out);n:=int((<-out).(uint16));println(maybe(n>0).Eval(n))}
`)
 _=p2
 failed:=&typedIRRegionMethodEvidence{}
 if _,_,ok:=failed.resolve(b2);!ok{t.Fatal("unexpected static method refusal")}
 if got,ok:=failed.resolveDynamic(b2,q2);ok||got!=nil||!failed.dynamicBound||failed.dynamicOK{t.Fatal("actual nil receiver failure not retained")}
 if got,ok:=failed.resolveDynamic(b2,q2);ok||got!=nil{t.Fatal("cached nil receiver refusal changed")}
 if got,ok:=evidence.resolveDynamic(b2,q2);ok||got!=nil{t.Fatal("dynamic evidence crossed checked program")}
}
