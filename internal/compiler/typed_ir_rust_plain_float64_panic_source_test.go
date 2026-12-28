package compiler

import(
 "go/ast"
 "go/types"
 "runtime"
 "strings"
 "testing"
)

// Actual ordinary checked source, no new runtime execution. Exact
// float32/float64 inherits the existing no-unwind scope and pinned shortest
// diagnostic renderer; all adjacent payload/owner cases still refuse.
func TestTypedIRPlainFloat64PanicActualSource(t *testing.T){
 if runtime.GOOS!="linux"||runtime.GOARCH!="amd64"||runtime.Version()!="go1.26.3"{
  t.Skip("ordinary exact Go1.26.3 Linux/amd64 float diagnostics")
 }
 prepare:=func(source string)(*IRProgram,*typedIRInterfacePlanner,*IRFunction,IRInstr,IRSymbol){
  t.Helper()
  p:=readableStraightActualSource(t,source)
  _,planner:=typedIRLocalReusablePrepare(t,p)
  fn:=readableStraightActualFunction(t,p,"fail")
  pkg:=p.SourcePackage(fn.Package)
  if pkg==nil||pkg.Info==nil{t.Fatal("missing actual checked panic source")}
  var call *ast.CallExpr
  ast.Inspect(fn.Body,func(node ast.Node)bool{
   if c,ok:=node.(*ast.CallExpr);ok&&typedIRReadableCallObject(pkg.Info,c.Fun)==types.Universe.Lookup("panic"){
    if call!=nil{t.Fatal("multiple actual panic calls")};call=c
   }
   return true
  })
  if call==nil||len(call.Args)!=1{t.Fatal("different actual checked panic call")}
  var found IRInstr
  var symbol IRSymbol
  for _,block:=range fn.Blocks[1:]{
   for _,op:=range block.Instrs{
    if op.Op!=IRCall||op.Span!=p.Span(fn.File,call){continue}
    if found.Symbol!=0||op.Symbol==0||int(op.Symbol)>=len(p.Symbols)||len(op.Inputs)!=1||len(op.Results)!=0{
     t.Fatal("different actual physical panic call")
    }
    symbol=p.Symbols[op.Symbol]
    if symbol.Object!=types.Universe.Lookup("panic")||symbol.Kind!=IRSymbolBuiltin||op.Inputs[0]==0||
     int(op.Inputs[0])>=len(fn.Values)||fn.Values[op.Inputs[0]].Span!=p.Span(fn.File,ast.Unparen(call.Args[0]))||
     !types.Identical(typedIRReadableCallType(p,fn.Values[op.Inputs[0]].Type),pkg.Info.TypeOf(call.Args[0])){
     t.Fatal("different exact checked panic operand")
    }
    found=op
   }
  }
  if found.Symbol==0{t.Fatal("missing actual physical panic")}
  return p,planner,fn,found,symbol
 }
 for _,row:=range []struct{name,source,helper string;typ types.Type}{
  {"float64",`package main
func fail(v float64){panic(v)}
func main(){fail(1.25)}
`,"shortest_f64",types.Typ[types.Float64]},
  {"float32",`package main
func fail(v float32){panic(v)}
func main(){fail(1.25)}
`,"shortest_f32",types.Typ[types.Float32]},
 }{
  t.Run(row.name,func(t *testing.T){
   p,planner,fn,op,sym:=prepare(row.source)
   if !types.Identical(typedIRReadableCallType(p,fn.Values[op.Inputs[0]].Type),row.typ){
    t.Fatal("different predeclared floating-point operand")
   }
   e:=irRustEmitter{p:p,fn:fn,interfaces:planner}
   operand:="crate::go_fmt_scalar::"+row.helper+"(&"+e.value(op.Inputs[0])+").as_slice()"
   code,err:=e.plainStringPanicCall(op,sym)
   if err!=nil||strings.Count(code,operand)!=1||!strings.Contains(code,"b\"panic: \".to_vec()")||
    !strings.Contains(code,"go_panic_message.push(b'\\n')")||!strings.Contains(code,"crate::typed_ir_runtime::write_bytes(&go_panic_message)")||
    strings.Count(code,"std::process::exit(2)")!=1{t.Fatal("different actual exact ordinary floating-point panic emission",code,err)}
   if err=emitTypedIR(p,planner);err!=nil{t.Fatal("actual ordinary floating-point panic source emission",err)}
   body:=readableStraightFunctionText(t,p,fn)
   if strings.Count(body,operand)!=1||strings.Count(body,"std::process::exit(2)")!=1||len(p.Compiler.files["src/go_fmt_scalar.rs"])==0{
    t.Fatal("different emitted ordinary floating-point panic formatter custody",body)
   }
   if p.StockProfile==nil{t.Fatal("missing actual pinned float diagnostic profile")}
   oldVersion:=p.StockProfile.GoVersion
   p.StockProfile.GoVersion="go1.25.0"
   _,profileErr:=e.plainStringPanicCall(op,sym)
   p.StockProfile.GoVersion=oldVersion
   if profileErr==nil||!strings.Contains(profileErr.Error(),"builtin float print requires Go 1.26.3 Linux/amd64 shortest diagnostic profile"){
    t.Fatal("floating-point panic retained authority without exact diagnostic profile",profileErr)
   }
   e.recoverPlan=&typedIRRecoverPlan{}
   if _,err=e.plainStringPanicCall(op,sym);err==nil||!strings.Contains(err.Error(),"ordinary no-unwind scalar owner"){
    t.Fatal("plain floating-point panic acquired a recovery payload owner",err)
   }
   e.recoverPlan=nil
  })
 }
 for _,row:=range []struct{source,reason string}{
  {`package main
type Named float32
func fail(v Named){panic(v)}
func main(){fail(1.25)}
`,"exact ordinary string operand"},
  {`package main
func cleanup(){}
func fail(v float32){defer cleanup();panic(v)}
func main(){fail(1.25)}
`,"unwind owner"},
  {`package main
type Named float64
func fail(v Named){panic(v)}
func main(){fail(1.25)}
`,"exact ordinary string operand"},
  {`package main
func cleanup(){}
func fail(v float64){defer cleanup();panic(v)}
func main(){fail(1.25)}
`,"unwind owner"},
 }{
  actual,q,target,actualOp,actualSym:=prepare(row.source)
  emitter:=irRustEmitter{p:actual,fn:target,interfaces:q}
  if _,err:=emitter.plainStringPanicCall(actualOp,actualSym);err==nil||!strings.Contains(err.Error(),row.reason){
   t.Fatal("adjacent actual panic payload/owner unexpectedly admitted",row.reason,err)
  }
 }
}
