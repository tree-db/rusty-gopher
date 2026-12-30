package compiler

import(
 "bytes"
 "strings"
 "testing"
)

const typedIRPlainPanicDecimalInterfaceProgram=`package main
import "fmt"
type Label interface{}
func scalar[T any](v T) any{return v}
func pair[T any](v T) any{return []T{v,v}}
func named[T any](v T) Label{return v}
func main(){
 if left,right:=scalar[int](31),pair[int](4);left==0{
  panic(fmt.Sprintf("first %d second %d",left,right))
 }
 if got,want:=named[int](7),[]int{1,-3};got==0{
  panic(fmt.Sprintf("named %d concrete %d",got,want))
 }
 println("complete")
}
`

func TestTypedIRPlainPanicDecimalInterfaceBothLayouts(t *testing.T){
 const module="example.test/plain-panic-decimal-interface"
 for _,row:=range []struct{name,source,stderr string;status int}{
  {"normal",typedIRPlainPanicDecimalInterfaceProgram,"complete\n",0},
  {"fatal-unboxed",strings.Replace(typedIRPlainPanicDecimalInterfaceProgram,"left==0","left!=0",1),"panic: first 31 second [4 4]\n",2},
  {"fatal-converted",strings.Replace(typedIRPlainPanicDecimalInterfaceProgram,"got==0","got!=0",1),"panic: named 7 concrete [1 -3]\n",2},
 }{
  t.Run(row.name,func(t *testing.T){
   typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
    layout:"readable",canonicalStockFmt:true,
    source:map[string]string{"go.mod":"module "+module+"\n\ngo 1.23\n","main.go":row.source},
    aliases:map[string]string{module:"plain_panic_decimal_interface"},packages:map[string]string{"main.go":module},
    expectedStderr:row.stderr,expectedExit:row.status,
    verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
     t.Helper()
     for _,dir:=range []string{plain,readable}{
      raw:=readFile(dir,"src/go/main.rs")
      if bytes.Count(raw,[]byte("crate::typed_ir_runtime::write_bytes(&go_panic_message)"))!=2||
       !bytes.Contains(raw,[]byte("aggregate_signed_decimal(i64::from(item), spec)")){
       t.Fatal("different actual dynamic decimal/panic source markers",dir)
      }
     }
    },
   })
  })
 }
}

func TestTypedIRPlainPanicDecimalInterfaceCopiedReceipt(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p:=readableStraightActualSource(t,typedIRPlainPanicDecimalInterfaceProgram)
 q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||verifyTypedIR(p)!=nil{t.Fatal("different actual decimal interface frame",err)}
 f:=p.Function(p.Entry)
 if f==nil{t.Fatal("missing actual entry frame")}
 src:=p.SourcePackage(f.Package)
 imported,err:=q.actualStockPackage("fmt")
 if err!=nil||src==nil||imported==nil||!typedIRPlainPanicTotalFmtLeaf(p,q,src.Type,imported){t.Fatal("actual whole decimal no-unwind receipt",err)}
 d,e:=q.nativeFmtDomainCensus(f)
 if e!=nil{t.Fatal(e)}
 type site struct{call IRInstr;packed []IRValueID}
 sites:=map[string]site{}
 for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
  if i.Op!=IRCall||len(i.Inputs)!=2{continue}
  plan,e:=q.standardInterfaceCall(i.Symbol)
  if e!=nil{t.Fatal(e)}
  if plan==nil||plan.kind!=typedIRStdSprintf{continue}
  format,e:=d.formatLiteral(i.Inputs[0],map[IRValueID]bool{})
  if e!=nil{t.Fatal(e)}
  if _,ok:=sites[format];ok{t.Fatal("different actual per-site source census")}
  packed,e:=d.packedValues(i.Inputs[1])
  if e!=nil||len(packed)!=2{t.Fatal("different actual packed decimal site",e)}
  sites[format]=site{i,packed}
 }}
 first,second:=sites["first %d second %d"],sites["named %d concrete %d"]
 if len(sites)!=2||len(first.packed)!=2||len(second.packed)!=2{t.Fatal("missing exact mixed contextual box modes")}
 find:=func(id IRValueID)*IRInstr{
  var result *IRInstr
  for b:=1;b<len(f.Blocks);b++{for j:=range f.Blocks[b].Instrs{
   op:=&f.Blocks[b].Instrs[j]
   for _,v:=range op.Results{if v==id{if result!=nil{t.Fatal("duplicate actual producer")};result=op}}
  }}
  if result==nil{t.Fatal("missing actual source producer",id)}
  return result
 }
 a,b:=find(first.packed[0]),find(first.packed[1])
 x,y:=find(second.packed[0]),find(second.packed[1])
 pack:=find(first.call.Inputs[1])
 if a.Op!=IRLoad||b.Op!=IRLoad||len(a.Places)!=1||len(b.Places)!=1||a.Type!=b.Type||
  x.Op!=IRBox||y.Op!=IRBox||len(x.Inputs)!=1||len(y.Inputs)!=1||
  pack.Op!=IRComposite||len(pack.Inputs)!=2{t.Fatal("different real absent/present contextual boxes")}
 check:=func(label string,restore func()){
  t.Helper()
  ordinary:=verifyTypedIR(p)
  fresh:=typedIRPlainPanicTotalFmtLeaf(p,q,src.Type,imported)
  restore()
  if ordinary!=nil||fresh||verifyTypedIR(p)!=nil||!typedIRPlainPanicTotalFmtLeaf(p,q,src.Type,imported){
   t.Fatal(label,ordinary,fresh)
  }
 }
 // The two already-any samples require no contextual boxes. The
 // ordinary verifier accepts their swapped packed SSA values.
 savedPack:=*pack
 swapped:=typedIRMethodSiteCloneInstruction(savedPack)
 swapped.Inputs[0],swapped.Inputs[1]=swapped.Inputs[1],swapped.Inputs[0]
 *pack=swapped
 check("copied unboxed source order",func(){*pack=savedPack})
 // A same-type whole Place substitution preserves the selected
 // physical load span but not the actual checked source variable.
 pa,pb:=&f.Places[a.Places[0]],&f.Places[b.Places[0]]
 if pa.Symbol==pb.Symbol||pa.Type!=pb.Type{t.Fatal("no distinct checked interface operands")}
 oldPlace:=*pa;pa.Symbol=pb.Symbol
 check("copied interface slot",func(){*pa=oldPlace})
 // The contextual conversion of a named empty interface must reuse
 // that precise sample, not the later separately evaluated []int,
 // even though either is assignable to the same any result type.
 oldBox:=*x
 copied:=typedIRMethodSiteCloneInstruction(oldBox)
 copied.Inputs[0]=y.Inputs[0];*x=copied
 check("copied contextual conversion operand",func(){*x=oldBox})
}

func TestTypedIRPlainPanicDecimalInterfaceAdjacentFamily(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,row:=range []struct{name,source string}{
  {"named-scalar",`package main
import "fmt"
type Number int
func value() any{return Number(7)}
func main(){if got,guard:=value(),true;guard{panic(fmt.Sprintf("%d",got))}}
`},
  {"nil-default",`package main
import "fmt"
func value() any{return nil}
func main(){if got,guard:=value(),true;guard{panic(fmt.Sprintf("%v",got))}}
`},
 }{
  t.Run(row.name,func(t *testing.T){
   // These adjacent cases have ordinary formatter source proof;
   // they must not receive the new specialized whole-import leaf.
   p:=readableStraightActualSource(t,row.source)
   q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
   if err!=nil||q==nil||verifyTypedIR(p)!=nil{t.Fatal("missing independent ordinary formatter domain",err)}
   f:=p.Function(p.Entry)
   if f==nil{t.Fatal("missing actual adjacent entry frame")}
   src:=p.SourcePackage(f.Package)
   imported,e:=q.actualStockPackage("fmt")
   if e!=nil||src==nil||imported==nil{t.Fatal("missing actual formatter import",e)}
   if typedIRPlainPanicTotalFmtLeaf(p,q,src.Type,imported){t.Fatal("unproved dynamic family acquired specialized no-unwind authority")}
  })
 }
}

func TestTypedIROfficialIfaceconvWholeCommandBothLayouts(t *testing.T){
 const module="example.test/official-ifaceconv"
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",canonicalStockFmt:true,
  sourceLoader:func(t *testing.T)map[string]string{
   t.Helper()
   raw:=typedIRReadablePinnedOfficialSource(t,"typeparam/ifaceconv.go","4dfc68f6e4e71efa1a3b8200c0d255233f0707e2")
   if len(raw)!=1712{t.Fatal("different unchanged official ifaceconv source length",len(raw))}
   return map[string]string{"go.mod":"module "+module+"\n\ngo 1.23\n","main.go":string(raw)}
  },
  aliases:map[string]string{module:"official_ifaceconv"},packages:map[string]string{"main.go":module},
  expectedStderr:"",expectedExit:0,
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   t.Helper()
   for _,dir:=range []string{plain,readable}{
    raw:=readFile(dir,"src/go/main.rs")
    if bytes.Count(raw,[]byte("crate::typed_ir_runtime::write_bytes(&go_panic_message)"))!=7||
     bytes.Count(raw,[]byte("aggregate_signed_decimal(i64::from(item), spec)"))!=4{
     t.Fatal("different official ifaceconv checked decimal and panic source markers",dir)
    }
   }
  },
 })
}

 // Independently admitted complete recursive generic interface command,
 // preserved as the untouched SDK source and its own source-first oracle.
func TestTypedIROfficialConsWholeCommandBothLayouts(t *testing.T){
 const module="example.invalid/official-typeparam-cons"
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",canonicalStockFmt:true,
  sourceLoader:func(t *testing.T)map[string]string{
   t.Helper()
   raw:=typedIRReadablePinnedOfficialSource(t,"typeparam/cons.go","733e5793b16dbc30f939d53df365117fcfd95ab7")
   if len(raw)!=2032{t.Fatal("different unchanged official cons source length",len(raw))}
   return map[string]string{"go.mod":"module "+module+"\n\ngo 1.23\n","main.go":string(raw)}
  },
  aliases:map[string]string{module:"official_typeparam_cons"},packages:map[string]string{"main.go":module},
  expectedStderr:"",expectedExit:0,
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   t.Helper()
   for _,dir:=range []string{plain,readable}{
    if bytes.Count(readFile(dir,"src/go/main.rs"),[]byte("crate::typed_ir_runtime::write_bytes(&go_panic_message)"))!=1{
     t.Fatal("different original recursive generic command diagnostic branch",dir)
    }
   }
  },
 })
}

 // Independent generic interface composition rather than a linear list
 // Match/Map: two heterogeneous instantiations recursively evaluate
 // binary expression trees through interface-valued child and operator
 // fields. The native and both generated layouts must observe the same
 // nested dynamic calls and concrete integer/string results.
func TestTypedIRGenericRecursiveExpressionTreeBothLayouts(t *testing.T){
 const module="example.test/generic-recursive-expression-tree"
 const program=`package main
type Eval[A any] interface{ Eval() A }
type Join[A any] interface{ Join(A,A) A }
type Value[A any] struct{ Item A }
func(v Value[A])Eval() A{return v.Item}
type Branch[A any] struct{ Left,Right Eval[A]; Operation Join[A] }
func(b Branch[A])Eval() A{
 left:=b.Left.Eval()
 right:=b.Right.Eval()
 return b.Operation.Join(left,right)
}
type Add struct{}
func(Add)Join(a,b int)int{return a+b}
type Dash struct{}
func(Dash)Join(a,b string)string{return a+"-"+b}
func main(){
 var ints Eval[int]=Branch[int]{Value[int]{3},Branch[int]{Value[int]{5},Value[int]{7},Add{}},Add{}}
 var texts Eval[string]=Branch[string]{Branch[string]{Value[string]{"red"},Value[string]{"blue"},Dash{}},Value[string]{"green"},Dash{}}
 n:=ints.Eval()
 s:=texts.Eval()
 println(n,s)
 if n!=15||s!="red-blue-green"{panic("different recursive generic expression")}
}
`
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",
  source:map[string]string{"go.mod":"module "+module+"\n\ngo 1.23\n","main.go":program},
  aliases:map[string]string{module:"generic_recursive_expression_tree"},packages:map[string]string{"main.go":module},
  expectedStderr:"15 red-blue-green\n",
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   t.Helper()
   for _,dir:=range []string{plain,readable}{
    if len(readFile(dir,"src/go/main.rs"))==0{t.Fatal("missing exact recursive generic source counterpart",dir)}
   }
  },
 })
}
