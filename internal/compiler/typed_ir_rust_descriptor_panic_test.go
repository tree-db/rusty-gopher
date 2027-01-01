package compiler

import (
 "bytes"
 "go/ast"
 "go/types"
 "regexp"
 "runtime"
 "strings"
 "testing"
)

const typedIRDescriptorPanicSliceSource=`package main

type Recv <-chan int

var calls int

func payload(s []Recv) []Recv {
 calls++
 println("eval", calls, len(s), cap(s), s[0] != nil)
 return s
}

func main() {
 c := make(Recv)
 s := []Recv{c}
 panic(payload(s))
}
`
const typedIRDescriptorPanicChannelSource=`package main

type Send chan<- int

var calls int

func payload(c Send) Send {
 calls++
 println("eval", calls, c == nil)
 return c
}

func main() {
 var c Send
 panic(payload(c))
}
`

func typedIRDescriptorPanicObservation(raw []byte,side,name string,nonzero bool)bool{
 prefix:=[]byte(side+"panic: ("+name+") ")
 if !bytes.HasPrefix(raw,prefix){return false}
 suffix:=raw[len(prefix):]
 if !regexp.MustCompile(`^0x[0-9a-f]+\n$`).Match(suffix){return false}
 digits:=suffix[2:len(suffix)-1]
 return (len(bytes.Trim(digits,"0"))!=0)==nonzero
}

func TestTypedIRDescriptorPanicClassOracle(t *testing.T){
 if !typedIRDescriptorPanicObservation([]byte("eval 1 1 1 true\npanic: ([]main.Recv) 0x1234\n"),"eval 1 1 1 true\n","[]main.Recv",true)||
    !typedIRDescriptorPanicObservation([]byte("eval 1 true\npanic: (main.Send) 0x0\n"),"eval 1 true\n","main.Send",false){t.Fatal("different stable class oracle")}
 for _,raw:=range []string{"eval 1 1 1 true\npanic: ([]main.Recv) 0x0\n","eval 1 1 1 true\npanic: ([]main.Send) 0x1234\n","eval 1 1 1 true\neval 1 1 1 true\npanic: ([]main.Recv) 0x1234\n","eval 1 1 1 true\npanic: ([]main.Recv) 1234\n","eval 1 1 1 true\npanic: ([]main.Recv) 0x1234\nextra\n"}{
  if typedIRDescriptorPanicObservation([]byte(raw),"eval 1 1 1 true\n","[]main.Recv",true){t.Fatal("wrong class/type/evaluation/census accepted")}
 }
}

func typedIRDescriptorPanicActual(t *testing.T,source string)(*IRProgram,*typedIRInterfacePlanner,*IRFunction,IRInstr,IRSymbol,*ast.CallExpr){
 t.Helper()
 p:=readableStraightActualSource(t,source)
 _,q:=typedIRLocalReusablePrepare(t,p)
 var fn *IRFunction;var op IRInstr;var sym IRSymbol
 for _,f:=range p.Functions{
  if f==nil||len(f.Blocks)<2{t.Fatal("missing checked actual frame")}
  for _,b:=range f.Blocks[1:]{for _,i:=range b.Instrs{
   if i.Op!=IRCall||i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||p.Symbols[i.Symbol].Object!=types.Universe.Lookup("panic"){continue}
   if fn!=nil{t.Fatal("different actual panic census")}
   fn,op,sym=f,i,p.Symbols[i.Symbol]
  }}
 }
 if fn==nil{t.Fatal("missing actual checked panic")}
 call:=typedIRRecoverSourceCall(p,fn,op,false)
 if call==nil||len(call.Args)!=1{t.Fatal("missing canonical actual source panic")}
 return p,q,fn,op,sym,call
}

func TestTypedIRDescriptorPanicActualSource(t *testing.T){
 if runtime.GOOS!="linux"||runtime.GOARCH!="amd64"||runtime.Version()!="go1.26.3"{t.Skip("requires exact ordinary Go1.26.3 Linux/amd64 diagnostics")}
 for _,row:=range []struct{name,source,spelling,marker string}{
  {"slice",typedIRDescriptorPanicSliceSource,"[]main.Recv","Box::new("},
  {"channel",typedIRDescriptorPanicChannelSource,"main.Send",".terminal_panic_data_pointer()"},
  {"unnamed_channel_elements",`package main
func main(){var v []chan<- int; panic(v)}
`,"[]chan<- int","Box::new("},
  {"nested_direction",`package main
func main(){var v chan (<-chan int); panic(v)}
`,"chan (<-chan int)",".terminal_panic_data_pointer()"},
  {"named_slice_alias",`package main
type Pack []uint8
type Alias = Pack
func main(){var v Alias; panic(v)}
`,"main.Pack","Box::new("},
 }{
  t.Run(row.name,func(t *testing.T){
   p,q,f,i,s,call:=typedIRDescriptorPanicActual(t,row.source)
   e:=irRustEmitter{p:p,fn:f,interfaces:q}
   code,err:=e.plainStringPanicCall(i,s)
   if err!=nil||strings.Count(code,row.marker)!=1||strings.Count(code,"std::process::exit(2)")!=1||
      !strings.Contains(code,irByteString("panic: ("+row.spelling+") "))||strings.Count(code,e.value(i.Inputs[0]))!=1||
      !strings.Contains(code,`format!("{:p}", go_panic_pointer)`)||strings.Contains(code,"diagnostic_data_address")||strings.Contains(code,"to_vec()).clone"){
    t.Fatal("different actual checked terminal descriptor route",err,code)
   }
   if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary descriptor panic source emission",err)}
   body:=readableStraightFunctionText(t,p,f)
   if !strings.Contains(body,row.marker)||!strings.Contains(body,irByteString("panic: ("+row.spelling+") ")){t.Fatal("different actual emitted terminal descriptor route")}
   if !typedIRDescriptorPanicSDK(p){t.Fatal("missing actual exact panic ABI SDK pins")}
   pins:=typedIRDescriptorPanicPins();pins["runtime/iface.go"]=strings.Repeat("0",64)
   if typedIRDescriptorPanicSDKWithPins(p,pins){t.Fatal("changed descriptor SDK pin acquired authority")}
   if !typedIRDescriptorPanicSDK(p){t.Fatal("restored exact pin set refused")}
   pkg:=p.SourcePackage(f.Package);builtin:=ast.Unparen(call.Fun).(*ast.Ident)
   oldUse:=pkg.Info.Uses[builtin];delete(pkg.Info.Uses,builtin)
   _,copiedErr:=e.plainStringPanicCall(i,s);pkg.Info.Uses[builtin]=oldUse
   if copiedErr==nil||!strings.Contains(copiedErr.Error(),"exact checked source/physical operand"){t.Fatal("copied omitted source builtin acquired authority",copiedErr)}
   id:=f.Values[i.Inputs[0]].Type;old:=p.Types[id].Go
   // Wrong nominal/type direction even with the same physical SSA ID.
   // This deliberately malformed copy is not claimed ordinary-valid.
   if _,yes:=old.Underlying().(*types.Chan);yes {p.Types[id].Go=types.NewChan(types.RecvOnly,types.Typ[types.Int])}else{p.Types[id].Go=types.NewSlice(types.Typ[types.String])}
   _,copiedErr=e.plainStringPanicCall(i,s);p.Types[id].Go=old
   if copiedErr==nil{t.Fatal("copied wrong direction/element type acquired authority")}
   if err=verifyTypedIR(p);err!=nil{t.Fatal("restored actual verified graph",err)}
   if _,err=e.plainStringPanicCall(i,s);err!=nil{t.Fatal("restored exact actual site refused",err)}
   e.recoverPlan=&typedIRRecoverPlan{}
   if _,err=e.plainStringPanicCall(i,s);err==nil||!strings.Contains(err.Error(),"same-thread no-unwind owner"){t.Fatal("descriptor terminal acquired recovery authority",err)}
  })
 }
 for _,row:=range []struct{name,source,reason string}{
  {"callback",`package main
type Pack []int
func (p Pack) String()string{return "callback"}
func main(){var p Pack;panic(p)}
`,"possible Error/String callback"},
  {"error_callback",`package main
type Send chan<- int
func (s Send) Error()string{return "error"}
func main(){var s Send;panic(s)}
`,"possible Error/String callback"},
  {"defer",`package main
func done(){}
func main(){var s []int;defer done();panic(s)}
`,"unwind owner"},
  {"opaque_import",`package main
import _ "encoding"
func main(){var s []int;panic(s)}
`,"opaque imported package encoding"},
  {"interface_payload",`package main
func main(){var s any;panic(s)}
`,"exact ordinary string operand"},
 }{
  t.Run(row.name,func(t *testing.T){
   p,q,f,i,s,_:=typedIRDescriptorPanicActual(t,row.source)
   e:=irRustEmitter{p:p,fn:f,interfaces:q}
   if _,err:=e.plainStringPanicCall(i,s);err==nil||!strings.Contains(err.Error(),row.reason){t.Fatal("different adjacent source refusal",err)}
  })
 }
}
