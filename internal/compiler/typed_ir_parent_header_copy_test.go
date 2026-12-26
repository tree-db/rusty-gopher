package compiler

import (
    "go/token"
    "go/types"
    "runtime"
    "strings"
    "testing"
)

// Exercise the ownership proof using physical Go -> typed IR before running the
// whole procedures. Names of Go source symbols do not participate in this cut.
func TestTypedIRMapIndependentParentHeader(t *testing.T) {
 rows:=[]struct{name,source string;copies int}{
  {"mapless-array-dynamic-copy",`package main
type Curve [2]int32
func sample(c chan any){c<-uint8(9)}
func main(){
 c:=make(chan any);go sample(c);points:=Curve{-3,5};var first any=points
 points[0]=4;var other any=Curve{-3,5};saved,ok:=first.(Curve)
 println(first==other,ok,saved[0],points[0],(<-c).(uint8))
}
`,0},
  {"mapless-named-pointer-identity",`package main
type Label interface{};type Stamp interface{}
func send(c chan any){c<-int16(15)}
func main(){
 c:=make(chan any);go send(c);n:=6
 var ordinary any=&n;var a Label=ordinary;var b Stamp=a
 p,ok:=b.(*int);*p=11;var again any=&n;println(b==again,ok,n,(<-c).(int16))
}
`,3},
  {"named-local-map-rebox",`package main
type Sample interface{}
func task(c chan any){c<-int32(7)}
func main(){
 c:=make(chan any);go task(c);table:=map[int]int{4:8}
 var a any=table;var b Sample=a;alias,ok:=b.(map[int]int);alias[4]+=9
 println(ok,table[4],(<-c).(int32))
}
`,1},
  {"escapes-named-box-in-send",`package main
type Label interface{}
func main(){
 c:=make(chan any,2);go func(){c<-uint32(3)}()
 n:=2;var a any=&n;var b Label=a;c<-b
 for i:=0;i<2;i++{<-c}
}
`,-1},
  {"map-equality-through-named-copy",`package main
type Key interface{}
func compare(c chan any){c<-uint64(3)}
func main(){
 c:=make(chan any);go compare(c);m:=map[int]int{1:9};var a any=m;var b Key=a
 // Go specifies dynamic map equality panics for two equal dynamic types.
 // The unequal dynamic type comparison below is safe but this component's
 // blanket map-equality rejection must stay closed.
 var other any=int(1);println(b==other,(<-c).(uint64))
}
`,-1},
  {"map-equality-same-tag-through-named-copy",`package main
type Key interface{}
func compare(c chan any){c<-uint64(3)}
func main(){
 c:=make(chan any);go compare(c);m:=map[int]int{1:9};var a any=m;var b Key=a
 var other any=map[int]int{2:8}
 n:=1;if n<0{println(b==other)}
 println((<-c).(uint64))
}
`,-1},
  {"capture-reboxed-map",`package main
type Local interface{}
func main(){
 m:=map[int]int{3:8};var v any=m;var h Local=v;c:=make(chan any)
 go func(){t,ok:=h.(map[int]int);if ok{c<-t[3]}else{c<-0}}()
 println((<-c).(int))
}
`,-1},
  {"named-local-map-enters-channel",`package main
type ChannelValue interface{}
var dictionary=map[int]int{2:7}
func pop(c chan any){<-c;c<-int(7)}
func main(){x:=any(dictionary);var selected ChannelValue=x;c:=make(chan any);go pop(c);c<-selected;println((<-c).(int),dictionary[2])}
`,-1},
 }
 for _,row:=range rows {t.Run(row.name,func(t *testing.T){
   p:=frozenArrayCheckedPhysicalCommand(t,row.source)
   p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
   b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
   err=lowerTypedIRInstances(p,b)
   if row.name=="capture-reboxed-map" {
     if err==nil||!strings.Contains(err.Error(),"go closure capture is not a checked immutable Send value"){t.Fatalf("missing exact earlier checked-capture refusal: %v",err)}
     return
   }
   if err!=nil{t.Fatal(err)}

   inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
   roots,err:=inventory.localRoots();if err!=nil||len(roots)!=0{t.Fatalf("unexpected local dynamic roots: %v",err)}
   q,err:=inventory.finish();if err!=nil{t.Fatal(err)}
   if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
   roots,err=q.dynamicMethodRoots();if err!=nil||len(roots)!=0{t.Fatalf("unexpected dynamic method roots: %v",err)}
   if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
   if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
   if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
   if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
   shared,err:=prepareTypedIRSharedPointers(p,q)

   if row.copies<0 {
     root:=p.Function(p.Entry);cert:=prepareTypedIRParentHeaders(p,q,root)
     if cert==nil||len(cert.sites)!=0||len(cert.slots)!=0||len(cert.values)!=0 {t.Fatal("unconfined or dynamically incomparable old value selected the ordinary interface representation")}
     if row.name=="escapes-named-box-in-send" {
       // Existing all-shared pointer carrier can carry this value. We must
       // not downgrade it to Rc or reject an already accepted program.
       if err!=nil||shared==nil{t.Fatalf("existing independent shared pointer transport lost: %v",err)}
       if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
       out:=string(p.Compiler.files["src/go/program.rs"])
       if !strings.Contains(out,"crate::go_shared_empty_interface::SharedInterface::boxed")||strings.Contains(out,"crate::go_interface::BoxBuilder::<"){t.Fatal("map-free pointer send did not stay on shared carrier")}
       return
     }
     if row.name=="map-equality-through-named-copy"||row.name=="map-equality-same-tag-through-named-copy"{
       // The older isolated header certificate still refuses both inputs.
       // The new ordinary representation region may admit only a proved
       // different dynamic tag comparison, not map equality itself.
       origins:=prepareTypedIRParentDynamicOrigins(p,q)
       if origins==nil{t.Fatal("missing actual directional origin proof")}
       same:=row.name=="map-equality-same-tag-through-named-copy"
       mapT:=types.NewMap(types.Typ[types.Int],types.Typ[types.Int])
       rightT:=types.Type(types.Typ[types.Int]);if same{rightT=mapT}
       precise:=func(v IRValueID,want types.Type)bool{
         actual:=origins.rows[origins.node(root,v)]
         if actual==nil||actual.top{return false}
         found:=0
         for id,set:=range actual.tags{if !set||id==0{continue};d:=origins.boxed[id];if d==nil||!types.Identical(d.Go,want){return false};found++}
         return found==1
       }
       countEq,mapBox,rebox:=0,false,false
       for _,block:=range root.Blocks[1:]{for j,i:=range block.Instrs{
         if i.Op==IRBox&&len(i.Inputs)==1&&len(i.Results)==1{
           src,e:=irInterfaceValueType(p,root,i.Inputs[0]);if e!=nil{t.Fatal(e)}
           if types.Identical(src,mapT){mapBox=true
             if !same&&(shared==nil||shared.region==nil||!shared.region.at(root,block.ID,j,i)||!shared.region.value(root,i.Results[0])){t.Fatal("map box not ordinary-confined")}
           }
           if typedIRSharedEmptyInterface(src){
             dst,e:=irInterfaceValueType(p,root,i.Results[0]);if e!=nil{t.Fatal(e)}
             box,e:=q.Box(src,dst);if e!=nil||box==nil||!box.ReuseDynamic{t.Fatal("checked named header reuse lost")}
             rebox=true
             if !same&&(shared==nil||shared.region==nil||!shared.region.at(root,block.ID,j,i)||!shared.region.value(root,i.Results[0])){t.Fatal("rebox not ordinary-confined")}
           }
         }
         if i.Op!=IRBinary||i.Token!=token.EQL||len(i.Inputs)!=2{continue}
         countEq++
         if !precise(i.Inputs[0],mapT)||!precise(i.Inputs[1],rightT){t.Fatal("expected actual finite operand tags")}
         common,ok:=origins.common(root,i);if !ok{t.Fatal("comparison not joined")}
         if same{
           if len(common)!=1||types.Comparable(common[0]){t.Fatal("actual common incomparable map tag lost")}
         }else{
           if len(common)!=0||shared==nil||shared.region==nil||!shared.region.at(root,block.ID,j,i){t.Fatal("different tag equality not confined to ordinary region")}
         }
       }}
       if countEq!=1||!mapBox||!rebox||typedIRParentEqualityProof(p,q,root)==same{t.Fatal("wrong actual map comparison proof")}
       if same{
         if prepareTypedIRParentRegion(p,q,true)!=nil||err==nil||shared!=nil{t.Fatal("same dynamic map equality granted")}
         return
       }
       if err!=nil||shared==nil||shared.region==nil{t.Fatalf("safe different-tag region refused: %v",err)}
       if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
       out:=string(p.Compiler.files["src/go/program.rs"])
       for _,part:=range []string{"crate::go_interface::BoxBuilder::<",".rebox_interface()",".go_equal(","crate::go_shared_empty_interface::SharedInterface::boxed"}{if !strings.Contains(out,part){t.Fatal("missing proved local/shared carrier "+part)}}
       return
     }
     if err==nil||shared!=nil{t.Fatal("unsupported boxed map crossed worker/equality boundary")}

     return
   }
   if err!=nil||shared==nil||shared.parentMaps==nil||shared.headers()==nil{t.Fatalf("missing exact local header certificate: %v",err)}
   cert,f:=shared.headers(),p.Function(p.Entry)
   if row.copies!=1&&len(shared.parentMaps.slots)!=0{t.Fatal("map-free evidence has a spurious map slot")}
   if len(cert.sites)==0||len(cert.values)==0||len(cert.slots)==0||shared.parentMaps.sendCount!=1||len(shared.parentMaps.cases)!=1{t.Fatal("local/transport component census changed")}
   copies:=0
   for site,op:=range cert.sites{
     if op!=IRBox{continue};i:=f.Blocks[site.block].Instrs[site.index]
     if len(i.Inputs)!=1||len(i.Results)!=1{t.Fatal("corrupt physical box")}
     src,err:=irInterfaceValueType(p,f,i.Inputs[0]);if err!=nil{t.Fatal(err)}
     if !typedIRSharedEmptyInterface(src){continue}
     dst,err:=irInterfaceValueType(p,f,i.Results[0]);if err!=nil{t.Fatal(err)}
     box,err:=q.Box(src,dst)
     if err!=nil||box==nil||!box.ReuseDynamic||len(box.Required)!=0||box.Dynamic!=nil||box.Nil||!cert.value(f,i.Inputs[0])||!cert.value(f,i.Results[0]){t.Fatal("empty-interface copy changed dynamic evidence")}
     copies++
   }
   if copies!=row.copies{t.Fatalf("actual reused empty-interface boxes %d, want %d",copies,row.copies)}
   if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
   out:=string(p.Compiler.files["src/go/program.rs"])
   if !strings.Contains(out,"crate::go_interface::BoxBuilder::<")||!strings.Contains(out,"crate::go_shared_empty_interface::SharedInterface::boxed")||strings.Contains(out,"SharedPlace<crate::go_interface::InterfaceValue>"){t.Fatal("local/shared runtime split lost")}
   if copies>0&&!strings.Contains(out,".rebox_interface()"){t.Fatal("missing ordinary reusable dynamic copy")}
 })}
}
