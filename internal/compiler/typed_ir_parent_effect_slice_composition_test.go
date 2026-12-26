package compiler

import ("go/ast";"go/constant";"go/token";"go/types";"runtime";"strings";"testing")

func TestTypedIRParentEffectAndDirectionalSliceComposition(t *testing.T){
 rows:=[]struct{name,source string;positive bool}{
  {"post-launch-ordinary-variadic-distinct-dynamic-tags",`package main
type Left []int
type Right []int
func pick(values ...any)any{return values[1]}
func worker(c chan any,p *int){*p+=2;c<-*p}
func main(){
 shared:=4;c:=make(chan any,1);go worker(c,&shared)
 values:=[]any{map[int]int{1:9},Left{3}}
 got:=pick(values...);var other any=Right{7}
 if got==other{println(0);return}
 v:=(<-c).(int);println(v,shared)
}
`,true},
  {"post-launch-ordinary-variadic-mutated-backing-refused",`package main
type Left []int
type Right []int
func pick(values ...any)any{return values[1]}
func worker(c chan any,p *int){*p+=2;c<-*p}
func main(){
 shared:=4;c:=make(chan any,1);go worker(c,&shared)
 values:=[]any{map[int]int{1:9},Left{3}};alias:=values;alias[1]=Right{7}
 got:=pick(values...);var other any=Right{8}
 n:=1;if n<0{if got==other{println(0)}}
 v:=(<-c).(int);println(v,shared)
}
`,false},
 }
 for _,row:=range rows{t.Run(row.name,func(t *testing.T){
  p:=frozenArrayCheckedPhysicalCommand(t,row.source)
  p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
  b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
  if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
  inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
  roots,err:=inventory.localRoots();if err!=nil||len(roots)!=0{t.Fatal("unexpected callable roots",err)}
  q,err:=inventory.finish();if err!=nil{t.Fatal(err)}
  if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
  roots,err=q.dynamicMethodRoots();if err!=nil||len(roots)!=0{t.Fatal("unexpected actual dynamic methods",err)}
  if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
  if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
  if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
  if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
  if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
  entry:=p.Function(p.Entry)
  o:=prepareTypedIRParentDynamicOrigins(p,q);if o==nil{t.Fatal("missing actual closed tag proof")}
  src:=p.SourcePackage(1)
  wantType:=func(name string)types.Type{v,ok:=src.Type.Scope().Lookup(name).(*types.TypeName);if !ok{t.Fatal("missing actual named slice",name)};return v.Type()}
  wantSingle:=func(r *typedIRParentOriginRow,want types.Type){
   if r==nil||r.top{t.Fatal("expected exact finite tagged value")}
   count:=0
   for id,set:=range r.tags{if !set||id==0{continue};d:=o.boxed[id];if d==nil||!types.Identical(d.Go,want){t.Fatal("different actual named dynamic type")};count++}
   if count!=1{t.Fatal("expected exactly one nonnil actual dynamic tag")}
  }
  leftTag,rightTag:=wantType("Left"),wantType("Right")
  eq:=0
  for _,block:=range entry.Blocks[1:]{for _,i:=range block.Instrs{
   if i.Op!=IRBinary||i.Token!=token.EQL||len(i.Inputs)!=2{continue}
   common,ok:=o.common(entry,i);if !ok{t.Fatal("actual comparison not joined to checked source")};eq++
   left,right:=o.rows[o.node(entry,i.Inputs[0])],o.rows[o.node(entry,i.Inputs[1])]
   if left==nil||right==nil||right.top{t.Fatal("unproved exact comparison operand")}
   if row.positive{if len(common)!=0{t.Fatal("read-only indexed variadic origin did not compose")};wantSingle(left,leftTag);wantSingle(right,rightTag)
   }else if !left.top||len(common)!=1||types.Comparable(common[0]){t.Fatal("actual mutated backing not widened")}
  }}
  if eq!=1||typedIRParentEqualityProof(p,q,entry)!=row.positive{t.Fatal("different actual directional equality result")}
  region:=prepareTypedIRParentRegion(p,q,true)
  plan,err:=prepareTypedIRSharedPointers(p,q)
  if !row.positive{
   if region!=nil||err==nil||plan!=nil{t.Fatal("mutated backing entered ordinary region")};return
  }
  if region==nil||err!=nil||plan==nil||plan.region==nil{t.Fatalf("missing combined actual ordinary region: %v",err)}
  before,ok:=typedIRRegionBeforeLaunch(entry);if !ok{t.Fatal("actual launch control flow missing")}
  postVariadic,sharedRoot:=false,false
  for site,ins:=range region.sites{
   if before[site]||ins.Op!=IRCall||!ins.Ellipsis{continue}
   if target,ok:=typedIRRegionDirectTarget(b,entry,ins);ok&&region.owns(target){
    obj,ok:=p.Symbols[target.Symbol].Object.(*types.Func)
    if !ok||obj!=src.Type.Scope().Lookup("pick")||len(ins.Results)!=1||postVariadic{t.Fatal("different actual checked variadic reference edge")}
    wantSingle(o.rows[o.node(entry,ins.Results[0])],leftTag)
    indexed:=0
    for _,block:=range target.Blocks[1:]{for _,load:=range block.Instrs{
     if load.Op!=IRLoad||len(load.Places)!=1||len(load.Results)!=1{continue}
     _,index,ok:=typedIRParentSliceElementPlace(p,target,load.Places[0]);if !ok{continue}
     indexed++
     wantSingle(o.rows[o.node(target,load.Results[0])],leftTag)
     expr,owner,_,ok:=typedIRWorkerLocalSource(b,target,load.Span,func(e ast.Expr)bool{_,ok:=e.(*ast.IndexExpr);return ok})
     if !ok||owner!=src||owner.Info==nil{t.Fatal("actual checked indexed load source missing")}
     checked:=owner.Info.Types[expr.(*ast.IndexExpr).Index].Value
     if checked==nil||checked.Kind()!=constant.Int{t.Fatal("missing actual checked constant index")}
     n,ok:=constant.Int64Val(checked);if !ok||n!=1{t.Fatal("wrong checked source element index")}
     producers:=0
     for _,b:=range target.Blocks[1:]{for _,i:=range b.Instrs{for _,v:=range i.Results{
      if v!=index{continue};producers++
      if i.Op!=IRConst||len(i.Results)!=1||len(i.Inputs)!=0||len(i.Places)!=0||i.Constant==nil||i.Constant.Kind()!=constant.Int{t.Fatal("wrong actual indexed operand producer")}
      n,ok:=constant.Int64Val(i.Constant);if !ok||n!=1{t.Fatal("wrong physical constant index")}
     }}}}
     if producers!=1{t.Fatal("actual index must have one producer")}
    }}
    if indexed!=1{t.Fatal("actual pick must have one checked indexed load")}
    postVariadic=true
   }
  }
  for _,id:=range entry.Locals{
   if v,ok:=p.Symbols[id].Object.(*types.Var);ok&&v.Name()=="shared"{
    sharedRoot=true;if region.slot(entry,id)||plan.region.slot(entry,id){t.Fatal("actual worker pointer root made ordinary")}
   }
  }
  if !postVariadic||!sharedRoot{t.Fatal("fixture lacks actual post-launch variadic reference / shared root")}
  if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
  rs:=string(p.Compiler.files["src/go/program.rs"])
  for _,m:=range []string{"crate::go_memory::Slice<","crate::go_interface::InterfaceValue",".go_equal(","crate::go_shared_memory::SharedPtr<","std::thread::spawn(move ||"}{if !strings.Contains(rs,m){t.Fatal("missing actual combined emitted carrier "+m)}}
 })}
}
