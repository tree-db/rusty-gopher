package compiler

// The ordinary returned-tuple source receipt retains its original exact
// source controls; the narrowly composed Printf path must also rejoin the
// genuine final native provider. These tests do not execute Rust.
import (
 "fmt"
 "go/ast"
 "go/types"
 "os"
 "path/filepath"
 "reflect"
 "strings"
 "testing"
)

const rgPrivateTupleModule="example.invalid/native-tuple-source"
const rgPrivateTupleLibrary=`package radix
import "strconv"
func Decode(s string)(uint64,error){ return strconv.ParseUint(s,7,64) }
`
const rgPrivateTupleMain=`package main
import (
 "fmt"
 "example.invalid/native-tuple-source/radix"
)
func main(){
 before := "other"
 _, spare := radix.Decode(before)
 _ = spare
 input := "invalid"
 number, err := radix.Decode(input)
 if err != nil {
  fmt.Println(err)
  return
 }
 fmt.Println(number)
}
`

func rgPrivateTupleLoad(t *testing.T,main,lib string)*IRProgram{
 t.Helper()
 dir:=t.TempDir()
 if err:=os.Mkdir(filepath.Join(dir,"radix"),0700);err!=nil{t.Fatal(err)}
 for n,s:=range map[string]string{"go.mod":"module "+rgPrivateTupleModule+"\n\ngo 1.26.0\n","main.go":main,"radix/radix.go":lib}{
  if err:=os.WriteFile(filepath.Join(dir,n),[]byte(s),0600);err!=nil{t.Fatal(err)}
 }
 p,err:=loadTypedIR(dir,".","omit")
 if err!=nil||p==nil{t.Fatal("actual checked private source",err)}
 return p
}
func rgPrivateTupleProvisional(t *testing.T,main,lib string)(*IRProgram,*typedIRInterfaceInventory,IRInstr,IRValueID){
 t.Helper();p:=rgPrivateTupleLoad(t,main,lib)
 b,err:=prepareTypedIRReachableFunctions(p);if err!=nil||b==nil||b.Graph==nil{t.Fatal("actual graph",err)}
 if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
 if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
 inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
 roots,err:=inventory.localRoots();if err!=nil||len(roots)!=0||inventory.validate()!=nil{t.Fatal("complete actual bounded interface inventory",err)}
 f:=p.Function(p.Entry);source:=p.SourcePackage(f.Package)
 var sample *ast.Ident
 ast.Inspect(f.Body,func(n ast.Node)bool{
  c,ok:=n.(*ast.CallExpr);if !ok{return true}
  for _,a:=range c.Args{if id,ok:=ast.Unparen(a).(*ast.Ident);ok&&id.Name=="err"{
   if sample!=nil{t.Fatal("multiple actual test sink samples")};sample=id
  }}
  return true
 })
 if sample==nil||source.Info.Uses[sample]==nil{t.Fatal("actual test sink lexical sample")}
 var load IRInstr
 for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
  if op.Op==IRLoad&&len(op.Results)==1&&op.Span==p.SpanNode(sample){
   if len(load.Results)!=0{t.Fatal("duplicate actual sample")};load=op
  }
 }}
 if len(load.Results)!=1{t.Fatal("missing actual error load")}
 return p,inventory,load,load.Results[0]
}
func TestTypedIRPrivateDirectNumErrorTupleSourceAndClosedEffects(t *testing.T){
 typedIRFlagOrdinaryRequireProfile(t)
 for _,row:=range []struct{name,main string;admitted bool}{
  {"existing-println",rgPrivateTupleMain,true},
  {"returned-error-printf",strings.Replace(rgPrivateTupleMain,"fmt.Println(err)","fmt.Printf(\"error: %v\\n\", err)",1),true},
  {"scalar-printf",strings.Replace(rgPrivateTupleMain,"fmt.Println(number)","fmt.Printf(\"%d\\n\", number)",1),false},
 }{t.Run(row.name,func(t *testing.T){
  p,inventory,load,v:=rgPrivateTupleProvisional(t,row.main,rgPrivateTupleLibrary)
  q:=inventory.q;caller:=p.Function(p.Entry)
  r,err:=typedIRDirectNumErrorTupleSource(q,caller,load,v)
  if err!=nil||r==nil||r.base!=7||r.bitSize!=64{t.Fatal("actual exact local source tuple",err)}
  if err=q.withNativeReturnFamilyProof(func()error{
   family,owned,e:=q.nativeReturnedFamily(r.callee,r.inner.op,1)
   if !owned{return fmt.Errorf("canonical actual native return factory not selected")}
   if row.admitted{
    if e!=nil||q.nativeReturned==nil||len(q.nativeReturned.receipts)!=1{return fmt.Errorf("existing actual provisional family: %v",e)}
    if !family[typedIRDirectAtom{kind:directFamilyNil}]||len(family)!=2{return fmt.Errorf("actual maybe-nil native family")}
    contract:=q.nativeReturned.receipts[0].contract
    native,ok:=contract.provider.(*typedIRNumErrorReturnFamily)
    if !ok||native==nil||(native.printf!=nil)!=(row.name=="returned-error-printf"){return fmt.Errorf("different exact provisional Printf family owner")}
   }else if e==nil||!strings.Contains(e.Error(),"unproved opaque interface operation")||q.nativeReturned!=nil{return fmt.Errorf("actual early family closed effect failure: %v",e)}
   s:=prepareTypedIRDirectFamilies(q)
   target:=s.target(caller,r.outer.op)
   if target==nil||target.f!=r.callee||len(target.returns)!=2||s.functions[caller]==nil{return fmt.Errorf("actual generic direct target")}
   calleeFamily:=target.returns[1]
   callerFamily:=s.value(s.functions[caller],r.outer.op.Results[1])
   if !reflect.DeepEqual(calleeFamily,callerFamily){return fmt.Errorf("different actual returned ordinal family and caller sample")}
   if row.admitted{
    if !reflect.DeepEqual(family,calleeFamily)||len(target.returns[0])!=0{return fmt.Errorf("different actual preserved native result ordinal")}
   }else if !reflect.DeepEqual(calleeFamily,directFamilyAtom(directFamilyUnknown))||q.nativeReturned!=nil{return fmt.Errorf("actual existing family Unknown not closed")}
   return nil
  });err!=nil{t.Fatal("actual provisional direct family classification",err)}
  if q.stock!=nil||len(q.standardUses)!=0||len(q.fmtPieces)!=0||len(p.Compiler.files)!=0{t.Fatal("private provisional probe gained final authority")}
  // Independently prepare genuine ordinary final ownership; never reuse
  // the provisional q and retain the unrelated scalar-only refusal.
  p=rgPrivateTupleLoad(t,row.main,rgPrivateTupleLibrary)
  final,stock,e:=typedIRErrorsJoinPrepareOrdinary(p)
  if row.admitted{
   if e!=nil||final==nil||stock==nil||final.nativeReturned==nil||final.nativeNumError==nil||len(final.nativeReturned.receipts)!=1||
    final.nativeReturned.revalidate(stock)!=nil||verifyTypedIR(p)!=nil{t.Fatal("actual final native family",e)}
   actual,ok:=final.nativeReturned.receipts[0].contract.provider.(*typedIRNumErrorReturnFamily)
   if !ok||actual==nil||(actual.printf!=nil)!=(row.name=="returned-error-printf"){t.Fatal("different actual final Printf family owner")}
  }else if e==nil||!strings.Contains(e.Error(),"native fmt direct result 2 has an unresolved dynamic family"){
   t.Fatal("different existing actual family refusal",e)
  }
  if len(p.Compiler.files)!=0{t.Fatal("private proof emitted code")}
 })}
}
func TestTypedIRPrivateDirectNumErrorTupleCopiedStore(t *testing.T){
 typedIRFlagOrdinaryRequireProfile(t)
 p,inventory,load,v:=rgPrivateTupleProvisional(t,rgPrivateTupleMain,rgPrivateTupleLibrary);q:=inventory.q
 f:=p.Function(p.Entry)
 r,err:=typedIRDirectNumErrorTupleSource(q,f,load,v)
 if err!=nil||r==nil{t.Fatal("actual source tuple",err)}
 var alternate IRValueID
 for j,op:=range f.Blocks[r.outer.block].Instrs{
  if j<r.outer.row&&op.Op==IRCall&&op.Symbol==r.outer.op.Symbol&&len(op.Results)==2&&op.Results[1]!=r.outer.op.Results[1]{
   if alternate!=0{t.Fatal("multiple actual earlier same-callee calls")};alternate=op.Results[1]
  }
 }
 if alternate==0||!typedIRNumErrorTupleType(p,f,alternate,types.Universe.Lookup("error").Type()){t.Fatal("missing actual earlier same-type ordinal")}
 store:=&f.Blocks[r.write.Block].Instrs[r.write.Row]
 old:=typedIRInterfaceInventoryCloneInstruction(*store)
 copied:=typedIRInterfaceInventoryCloneInstruction(old);copied.Inputs[r.write.Ordinal]=alternate;*store=copied
 ordinary:=verifyTypedIR(p);other,e:=typedIRDirectNumErrorTupleSource(q,f,load,v)
 *store=old
 restored,re:=typedIRDirectNumErrorTupleSource(q,f,load,v)
 if ordinary!=nil||other!=nil||e==nil||!strings.Contains(e.Error(),"exact source assignment local result ordinal")||re!=nil||
  !reflect.DeepEqual(r,restored)||inventory.validate()!=nil||verifyTypedIR(p)!=nil{t.Fatal("same-type copied other-call result did not fail source join and restore",ordinary,e,re)}
 // Legal distinct radix source, not an invitation to broaden this
 // operation or the existing stock runtime.
 bad:=strings.Replace(rgPrivateTupleLibrary,",7,64",",0,64",1)
 pp,ii,ll,vv:=rgPrivateTupleProvisional(t,rgPrivateTupleMain,bad)
 if got,e:=typedIRDirectNumErrorTupleSource(ii.q,pp.Function(pp.Entry),ll,vv);got!=nil||e==nil||
  !strings.Contains(e.Error(),"actual sampled admitted radix and bit size"){t.Fatal("adjacent exact source radix",e)}
}
