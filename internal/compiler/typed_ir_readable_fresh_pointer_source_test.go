package compiler

import(
 "bytes"
 "go/ast"
 "go/token"
 "strings"
 "testing"
)

// Source-only generic fresh local record pointer controls. The
// existing renderer is not changed; pointer aliases, escapes and
// rebinds retain ordinary dispatcher presentation.
func TestTypedIRReadableFreshScalarRecordPointerActualSource(t *testing.T){
 const source=`package main
type record struct{left int;right int;flag bool}
func Record(n int,flag bool)int{var x *record;x=new(record);x.left=n+1;x.right=x.left+2;x.flag=flag;if x.flag{x.left=x.left+x.right};return x.left}
func Scalar(n int)int{var x int=n;return x+1}
func Alias(n int)int{var x *record;x=new(record);y:=x;y.left=n;return x.left}
func Rebind(n int)int{var x *record;x=new(record);x.left=n;x=new(record);return x.left}
func Address(n int)int{var x *record;x=new(record);p:=&x.left;*p=n;return x.left}
func Escape(n int)*record{var x *record;x=new(record);x.left=n;return x}
func main(){println(Record(3,true),Record(-2,false),Scalar(7),Alias(4),Rebind(8),Address(5),Escape(2)!=nil)}
`
 profiles:=[]struct{locals,modules bool}{{false,false},{true,false},{false,true},{true,true}}
 var programs []*IRProgram
 var owners []*typedIRReadableModulePlan
 for _,profile:=range profiles{
  p,owner:=readableStraightActualOutput(t,source,profile.locals,profile.modules)
  if len(p.Compiler.files["go2rust-manifest.json"])==0{t.Fatal("missing actual source manifest")}
  programs=append(programs,p);owners=append(owners,owner)
 }
 p,owner:=programs[3],owners[3]
 for _,prior:=range programs[:3]{
  if !bytes.Equal(prior.Compiler.files["go2rust-manifest.json"],p.Compiler.files["go2rust-manifest.json"]){t.Fatal("different actual source ownership")}
 }
 for _,row:=range []struct{name string;region,emitted bool}{
  // The memory emitter entry gate still retains dispatcher even
  // with a separately authenticated internal pointer region proof.
  {"Record",true,false},{"Scalar",true,true},{"Alias",false,false},{"Rebind",false,false},{"Address",false,false},{"Escape",false,false},
 }{
  fn:=readableStraightActualFunction(t,p,row.name)
  body:=readableStraightFunctionText(t,p,fn)
  if (typedIRReadableRegions(p,fn,owner)!=nil)!=row.region||
   strings.Contains(body,"match pc {")==row.emitted||readableLocalRawControl(body){
   t.Fatal("different actual fresh local pointer presentation",row.name,body)
  }
  for _,prior:=range programs[:3]{
   oldFn:=readableStraightActualFunction(t,prior,row.name)
   if oldFn.readableGlobalOrigin!=nil||!strings.Contains(readableStraightFunctionText(t,prior,oldFn),"match pc {"){
    t.Fatal("unexpected earlier option pointer capture/presentation",row.name)
   }
  }
  if !row.region{
   if receipt,ok:=typedIRReadablePointers(p,fn,owner);ok&&receipt!=nil{t.Fatal("unexpected pointer escape/rebind authority",row.name)}
  }
 }
 scalar:=readableStraightActualFunction(t,p,"Scalar")
 scalarSlots,ok:=typedIRReadablePresentationStorage(p,scalar,nil,nil,nil)
 if !ok||len(scalarSlots)==0{t.Fatal("missing separate ordinary scalar storage positive control")}
 for _,id:=range scalar.Params{if !scalarSlots[id]{t.Fatal("missing original scalar formal slot")}}
 for _,id:=range scalar.Locals{if !scalarSlots[id]{t.Fatal("missing original scalar local slot")}}
 fn:=readableStraightActualFunction(t,p,"Record")
 graph:=typedIRReadablePhysicalGraph(p,fn)
 if graph==nil||!typedIRReadableTopological(graph,fn.Entry){t.Fatal("different actual pointer graph")}
 dom:=typedIRReadableAncestorTree(graph,false)
 receipt,ok:=typedIRReadablePointers(p,fn,owner)
 if !ok||receipt==nil||dom==nil||!receipt.valid(p,fn,owner,dom)||fn.readableGlobalOrigin==nil||!fn.readableGlobalOrigin.pointer{
  t.Fatal("missing actual fresh pointer receipt")
 }
 plan:=typedIRReadableRegions(p,fn,owner)
 condition:=false
 if plan!=nil{for _,event:=range plan.events{if event.kind==typedIRReadableRegionIf{condition=true}}}
 if !condition{t.Fatal("missing actual internal checked pointer conditional region")}
 origin:=fn.readableGlobalOrigin
 pkg:=p.SourcePackage(fn.Package)
 var selector *ast.SelectorExpr
 var operand *ast.BinaryExpr
 ast.Inspect(fn.Body,func(node ast.Node)bool{
  if assignment,ok:=node.(*ast.AssignStmt);ok&&len(assignment.Lhs)==1&&len(assignment.Rhs)==1{
   sel,ok:=ast.Unparen(assignment.Lhs[0]).(*ast.SelectorExpr)
   if !ok||sel.Sel.Name!="left"{return true}
   if rhs,ok:=ast.Unparen(assignment.Rhs[0]).(*ast.BinaryExpr);ok&&rhs.Op==token.ADD&&selector==nil{
    selector,operand=sel,rhs
   }
  }
  return true
 })
 if selector==nil||operand==nil||pkg==nil||pkg.Info==nil||pkg.Info.Selections[selector]==nil{t.Fatal("missing actual first field store source")}
 // Source-only field name change with unchanged checker object and
 // physical origin; independent source/field receipt must refuse.
 oldName:=selector.Sel.Name
 selector.Sel.Name="right"
 verification:=verifyTypedIR(p)
 fresh,allowed:=typedIRReadablePointers(p,fn,owner)
 refused:=origin.valid(p,fn)&&!allowed&&fresh==nil&&!receipt.valid(p,fn,owner,dom)&&typedIRReadableRegions(p,fn,owner)==nil
 selector.Sel.Name=oldName
 if verification!=nil||!refused||!receipt.valid(p,fn,owner,dom){t.Fatal("different source field identity retained authority",verification)}
 // Source-only RHS operator mutation also leaves exact origin intact.
 oldToken:=operand.Op;operand.Op=token.SUB
 verification=verifyTypedIR(p)
 fresh,allowed=typedIRReadablePointers(p,fn,owner)
 refused=origin.valid(p,fn)&&!allowed&&fresh==nil&&!receipt.valid(p,fn,owner,dom)&&typedIRReadableRegions(p,fn,owner)==nil
 operand.Op=oldToken
 if verification!=nil||!refused||!receipt.valid(p,fn,owner,dom){t.Fatal("different source field RHS retained authority",verification)}
 // Verifier-valid physical field index change between two int fields
 // must not alter the independently cloned original field path.
 fieldID:=IRPlaceID(0)
 span:=p.Span(fn.File,selector)
 for _,place:=range fn.Places[1:]{
  if place.Kind==IRPlaceField&&place.Span==span{
   if fieldID!=0{t.Fatal("duplicate actual field place")};fieldID=place.ID
  }
 }
 if fieldID==0||len(fn.Places[fieldID].Field)!=1||fn.Places[fieldID].Field[0]!=0{t.Fatal("missing physical first scalar field index")}
 fn.Places[fieldID].Field[0]=1
 verification=verifyTypedIR(p)
 fresh,allowed=typedIRReadablePointers(p,fn,owner)
 refused=!origin.valid(p,fn)&&!allowed&&fresh==nil&&!receipt.valid(p,fn,owner,dom)&&typedIRReadableRegions(p,fn,owner)==nil
 fn.Places[fieldID].Field[0]=0
 if verification!=nil||!refused||!receipt.valid(p,fn,owner,dom){t.Fatal("different physical field index retained authority",verification)}
 // Two actual same-block root loads of the same pointer. Reusing
 // the earlier SSA value at the later dereference is verifier valid
 // but violates original physical sole-use custody.
 var first,second IRPlaceID
 for _,place:=range fn.Places[1:]{
  if place.Kind!=IRPlaceDeref||!receipt.place(p,fn,place.ID){continue}
  if first==0{first=place.ID;continue}
  a,b:=receipt.loads[fn.Places[first].Base],receipt.loads[place.Base]
  if a.block==b.block&&a.index<b.index{second=place.ID;break}
 }
 if first==0||second==0{t.Fatal("missing actual ordered pointer root loads")}
 oldBase:=fn.Places[second].Base;fn.Places[second].Base=fn.Places[first].Base
 verification=verifyTypedIR(p)
 fresh,allowed=typedIRReadablePointers(p,fn,owner)
 refused=!origin.valid(p,fn)&&!allowed&&fresh==nil&&!receipt.valid(p,fn,owner,dom)&&typedIRReadableRegions(p,fn,owner)==nil
 fn.Places[second].Base=oldBase
 if verification!=nil||!refused||!receipt.valid(p,fn,owner,dom){t.Fatal("different physical pointer use retained authority",verification)}
}
