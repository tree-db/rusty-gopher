package compiler

// Source-only physical witnesses. These roots never install a native
// return provider, prepare stock, or emit Rust.
import (
 "go/ast"
 "go/types"
 "os"
 "path/filepath"
 "reflect"
 "strings"
 "testing"
)

const rgNumErrorUnitScalarLibrary = "package sample\nimport \"fmt\"\nfunc note(s string) {}\nfunc render(n uint64) string { return fmt.Sprintf(\"quantity=%X\", n) }\n"
const rgNumErrorUnitScalarTests = "package sample\nimport \"testing\"\nfunc TestSample(t *testing.T) { rows:=[]struct{left,right string; n uint64}{{\"input\",\"different\",7}}; for _,row:=range rows { other:=row; note(row.left); note(row.right); note(other.left); if render(row.n)!=\"quantity=7\" { t.Error(\"different result\") } } }\n"

func rgNumErrorUnitScalarFixture(t *testing.T,library string)(*IRProgram,*typedIRInterfacePlanner,*IRFunction,[]IRInstr){
 t.Helper()
 path:=t.TempDir()
 for n,src:=range map[string]string{"go.mod":"module example.invalid/test-scalar-sink\n\ngo 1.21\n","sample.go":library,"sample_test.go":rgNumErrorUnitScalarTests}{
  if e:=os.WriteFile(filepath.Join(path,n),[]byte(src),0600);e!=nil{t.Fatal(e)}
 }
 p,e:=loadTypedIR(path,".","unit")
 if e!=nil||p==nil||len(p.TestRoots)!=1{t.Fatal("actual selected unit source",e)}
 b,e:=prepareTypedIRReachableFunctions(p,typedIRRoot{Func:p.TestRoots[0].Object})
 if e!=nil||b==nil||b.Graph==nil{t.Fatal("actual selected unit graph",e)}
 if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal(e)}
 if e=bindTypedIRTestRoots(p,b);e!=nil{t.Fatal(e)}
 if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
 inv,e:=collectTypedIRInterfaceInventory(p,b)
 if e!=nil||inv==nil{t.Fatal("actual interface inventory",e)}
 r,e:=inv.localRoots()
 if e!=nil||len(r)!=0||inv.validate()!=nil||b.Graph.expanded!=len(b.Graph.instances){t.Fatal("complete actual provisional inventory",e)}
 q:=inv.q
 root:=p.Function(p.TestRoots[0].Symbol)
 if root==nil{t.Fatal("actual selected root")}
 var calls []IRInstr
 for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
  if op.Op==IRCall&&op.Symbol!=0&&int(op.Symbol)<len(p.Symbols){
   obj:=p.Symbols[op.Symbol].Object
   if obj!=nil&&obj.Name()=="Sprintf"&&obj.Pkg()!=nil&&obj.Pkg().Path()=="fmt"{calls=append(calls,op)}
  }
 }}}
 if len(calls)!=1{t.Fatal("actual sole Sprintf site",len(calls))}
 return p,q,root,calls
}
func rgNumErrorUnitScalarFormatter(t *testing.T,p *IRProgram,call IRInstr)*IRFunction{
 t.Helper()
 var owner *IRFunction
 for _,f:=range p.Functions{
  if _,ok:=typedIRNumErrorPrintfSite(f,call);ok{
   if owner!=nil{t.Fatal("multiple actual formatter owners")}
   owner=f
  }
 }
 if owner==nil{t.Fatal("missing actual formatter owner")}
 return owner
}
func TestTypedIRNumErrorUnitScalarSources(t *testing.T){
 typedIRTestingFmtRelativeRequireProfile(t)
 p,q,f,calls:=rgNumErrorUnitScalarFixture(t,rgNumErrorUnitScalarLibrary)
 src:=p.SourcePackage(f.Package)
 if src==nil{t.Fatal("actual selected unit source")}
 type field struct{expr *ast.SelectorExpr;v IRValueID;place IRPlaceID}
 fields:=map[string]field{}
 ast.Inspect(f.Body,func(n ast.Node)bool{
  x,ok:=n.(*ast.SelectorExpr);if !ok{return true}
  base,ok:=x.X.(*ast.Ident)
  if !ok||base.Name!="row"&&base.Name!="other"{return true}
  typ:=src.Info.TypeOf(x)
  if typ==nil||!types.Identical(typ,types.Typ[types.String])&&!types.Identical(typ,types.Typ[types.Uint64]){return true}
  key:=base.Name+"."+x.Sel.Name
  for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
   if op.Op==IRLoad&&len(op.Results)==1&&len(op.Places)==1&&op.Span==p.SpanNode(x){
    if _,found:=fields[key];found{t.Fatal("duplicate actual source field",key)}
    fields[key]=field{x,op.Results[0],op.Places[0]}
   }
  }}
  return true
 })
 if len(fields)!=4{t.Fatal("actual scalar field sample roster",len(fields))}
 for _,key:=range []string{"row.left","row.right","other.left","row.n"}{
  a,ok:=fields[key]
  if !ok||!typedIRNumErrorUnitSample(q,f,src,a.expr,a.v,src.Info.TypeOf(a.expr)){t.Fatal("actual independently checked scalar field sample",key)}
 }
 left,right,other:=fields["row.left"],fields["row.right"],fields["other.left"]
 original:=f.Places[left.place]
 changed:=original
 changed.Field=append([]int(nil),f.Places[right.place].Field...)
 f.Places[left.place]=changed
 if typedIRNumErrorUnitSample(q,f,src,left.expr,left.v,types.Typ[types.String]){
  t.Fatal("same-typed copied field ordinal received source witness")
 }
 f.Places[left.place]=original
 changed=original
 changed.Parent=f.Places[other.place].Parent
 f.Places[left.place]=changed
 if typedIRNumErrorUnitSample(q,f,src,left.expr,left.v,types.Typ[types.String]){
  t.Fatal("same-typed copied field root received source witness")
 }
 f.Places[left.place]=original
 if !typedIRNumErrorUnitSample(q,f,src,left.expr,left.v,types.Typ[types.String])||verifyTypedIR(p)!=nil{
  t.Fatal("exact original source and physical field restored")
 }
 owner:=rgNumErrorUnitScalarFormatter(t,p,calls[0])
 receipt,e:=typedIRNumErrorUnitSprintfSource(q,owner,calls[0])
 if e!=nil||receipt==nil||receipt.revalidateSource()!=nil||receipt.revalidatePrepared(nil)==nil{
  t.Fatal("actual scalar returned format source without stock authority",e)
 }
 box:=receipt.box
 unchanged:=owner.Blocks[box.block].Instrs[box.row]
 copied:=typedIRInterfaceInventoryCloneInstruction(unchanged)
 copied.Inputs[0]=receipt.format.op.Results[0] // wrong concrete sampled family
 owner.Blocks[box.block].Instrs[box.row]=copied
 stale:=receipt.revalidateSource()
 owner.Blocks[box.block].Instrs[box.row]=unchanged
 if stale==nil||receipt.revalidateSource()!=nil||!reflect.DeepEqual(owner.Blocks[box.block].Instrs[box.row],unchanged){
  t.Fatal("copied scalar box refused and exact restored")
 }
 if q.stock!=nil||len(q.fmtPieces)!=0||len(q.standardUses)!=0||len(p.Compiler.files)!=0{
  t.Fatal("private source witness installed final authority")
 }
}
func TestTypedIRNumErrorUnitScalarSprintfSourceRefusals(t *testing.T){
 typedIRTestingFmtRelativeRequireProfile(t)
 for _,row:=range []struct{name,library string}{
  {"explicit-index",strings.Replace(rgNumErrorUnitScalarLibrary,"quantity=%X","quantity=%[1]X",1)},
  {"format-flag",strings.Replace(rgNumErrorUnitScalarLibrary,"quantity=%X","quantity=%#X",1)},
  {"format-width",strings.Replace(rgNumErrorUnitScalarLibrary,"quantity=%X","quantity=%08X",1)},
  {"other-verb",strings.Replace(rgNumErrorUnitScalarLibrary,"quantity=%X","quantity=%v",1)},
  {"nonliteral",strings.Replace(rgNumErrorUnitScalarLibrary,"func render","const form=\"quantity=%X\"\nfunc render",1)},
  {"different-sample",strings.Replace(rgNumErrorUnitScalarLibrary,"quantity=%X\", n","quantity=%X\", n+1",1)},
 }{
  t.Run(row.name,func(t *testing.T){
   library:=row.library
   if row.name=="nonliteral"{library=strings.Replace(library,"fmt.Sprintf(\"quantity=%X\", n)","fmt.Sprintf(form, n)",1)}
   p,q,_,calls:=rgNumErrorUnitScalarFixture(t,library)
   if r,e:=typedIRNumErrorUnitSprintfSource(q,rgNumErrorUnitScalarFormatter(t,p,calls[0]),calls[0]);e==nil||r!=nil{
    t.Fatal("out-of-scope scalar source received witness")
   }
   if q.stock!=nil||len(q.fmtPieces)!=0||len(q.standardUses)!=0||len(p.Compiler.files)!=0{t.Fatal("private refusal installed final authority")}
  })
 }
}
