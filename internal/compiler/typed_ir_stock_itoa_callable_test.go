package compiler

import (
 "go/ast"
 "strings"
 "testing"
)

// Independent ordinary generic terminal invocation in a loop. The
// actual canonical function value and a distinct local reference use
// the ordinary callable representation; direct Itoa stays independent.
const typedIRRetainedItoaNeutral=`package main
import "strconv"
func apply[T any](xs []T,f func(T)string){
 for i:=0;i<len(xs);i++ { println(f(xs[i])) }
}
func local(x int)string{return "local"}
func main(){
 g:=local
 println(g(5))
 println("direct",strconv.Itoa(-19))
 xs:=[]int{-9223372036854775808,-7,0,9223372036854775807}
 apply(xs,strconv.Itoa)
}
`
const typedIRRetainedItoaOracle="local\ndirect -19\n-9223372036854775808\n-7\n0\n9223372036854775807\n"

func TestTypedIRRetainedItoaActualSource(t *testing.T){
 p:=typedIRStringIndexTestProgram(t,typedIRRetainedItoaNeutral)
 q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||stock==nil||q.nativeNumError==nil||verifyTypedIR(p)!=nil{t.Fatal("actual checked retained ordinary Itoa",err)}
 o:=q.nativeNumError
 if len(o.itoaReferences)!=1||o.unitItoa!=nil||o.revalidateItoaReferences()!=nil{t.Fatal("different retained Itoa receipt")}
 row:=o.itoaReferences[0];site:=row.ref
 if row.ordinal!=1||row.formal!=row.helper.Params[1]||len(row.terminals)!=1||
  !o.owns(p,site.source.Type,o.stock)||!q.ownsStandardImport(site.source.Type,o.stock){t.Fatal("different actual incoming formal or owner")}
 f:=site.caller
 op:=f.Blocks[site.block].Instrs[site.index]
 code,handled,err:=o.itoaReferenceInstruction(irRustEmitter{p:p,fn:f,interfaces:q},op)
 if err!=nil||!handled||!strings.Contains(code,"crate::go_callable::Func::direct")||
  !strings.Contains(code,`format!("{}",`){t.Fatal("different actual retained callable raw decimal kernel",code,err)}

 // Ordinary-valid different same-signature generated function
 // descriptor cannot borrow the checked canonical stock occurrence.
 var alternative IRInstr
 for _,block:=range f.Blocks{for _,i:=range block.Instrs{
  if i.Op==IRFuncRef&&i.Symbol!=0&&int(i.Symbol)<len(p.Symbols)&&p.Symbols[i.Symbol].Object==site.source.Type.Scope().Lookup("local"){alternative=i}
 }}
 if alternative.Symbol==0||alternative.Type!=op.Type{t.Fatal("missing same-signature local callable control")}
 edited:=typedIRMethodSiteCloneInstruction(op)
 edited.Symbol,edited.Instance=alternative.Symbol,alternative.Instance
 f.Blocks[site.block].Instrs[site.index]=edited
 ordinary:=verifyTypedIR(p)
 _,freshErr:=o.proveItoaReference(f,site.block,site.index)
 retainedErr:=o.revalidateItoaReferences()
 f.Blocks[site.block].Instrs[site.index]=op
 if ordinary!=nil||freshErr==nil||retainedErr==nil||verifyTypedIR(p)!=nil||o.revalidateItoaReferences()!=nil{
  t.Fatal("different copied reference accepted",ordinary,freshErr,retainedErr)
 }

 // Same lexical terminal use must still name the exact formal, not
 // an available distinct same-signature function. The physical load
 // and call have not changed.
 terminal:=row.terminals[0]
 id,ok:=ast.Unparen(terminal.source.Fun).(*ast.Ident)
 if !ok{t.Fatal("missing exact formal source use")}
 old:=site.source.Info.Uses[id]
 site.source.Info.Uses[id]=site.source.Type.Scope().Lookup("local")
 ordinary=verifyTypedIR(p)
 _,freshErr=o.proveItoaReference(f,site.block,site.index)
 retainedErr=o.revalidateItoaReferences()
 site.source.Info.Uses[id]=old
 if ordinary!=nil||freshErr==nil||retainedErr==nil||verifyTypedIR(p)!=nil||o.revalidateItoaReferences()!=nil{
  t.Fatal("different copied terminal source accepted",ordinary,freshErr,retainedErr)
 }

 // The physical selected body census is independent of the source
 // target record. Missing selected helper must not look like a
 // dormant source call. Do not require this damaged IR to verify.
 oldFunctions:=p.Functions
 kept:=make([]*IRFunction,0,len(oldFunctions)-1)
 for _,actual:=range oldFunctions{if actual!=row.helper{kept=append(kept,actual)}}
 if len(kept)!=len(oldFunctions)-1{t.Fatal("missing actual concrete helper row")}
 p.Functions=kept
 _,freshErr=o.proveItoaReference(f,site.block,site.index)
 retainedErr=o.revalidateItoaReferences()
 p.Functions=oldFunctions
 if freshErr==nil||retainedErr==nil||verifyTypedIR(p)!=nil||o.revalidateItoaReferences()!=nil{
  t.Fatal("missing selected helper accepted",freshErr,retainedErr)
 }
 if err:=emitTypedIR(p,q);err!=nil{t.Fatal("actual checked retained Itoa emission",err)}
}
func TestTypedIRRetainedItoaAdjacent(t *testing.T){
 const direct=`package main
import "strconv"
func main(){println(strconv.Itoa(19))}
`
 p:=typedIRStringIndexTestProgram(t,direct)
 q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||q.nativeNumError==nil||len(q.nativeNumError.itoaReferences)!=0||q.nativeNumError.revalidateItoaReferences()!=nil{
  t.Fatal("existing direct Itoa altered",err)
 }
 if err=emitTypedIR(p,q);err!=nil{t.Fatal("existing direct Itoa emission",err)}
 for _,row:=range []struct{name,source string}{
  {"stored",`package main
import "strconv"
func main(){f:=strconv.Itoa;println(f(5))}
`},
  {"alias-formal",`package main
import "strconv"
func apply(f func(int)string){g:=f;println(g(5))}
func main(){apply(strconv.Itoa)}
`},
  {"forwarded",`package main
import "strconv"
func call(f func(int)string){println(f(5))}
func apply(f func(int)string){call(f)}
func main(){apply(strconv.Itoa)}
`},
  {"retained-return",`package main
import "strconv"
func apply(f func(int)string)func(int)string{return f}
func main(){g:=apply(strconv.Itoa);println(g(5))}
`},
  {"multiple-incoming",`package main
import "strconv"
func local(x int)string{return "local"}
func apply(f func(int)string){println(f(5))}
func main(){apply(strconv.Itoa);apply(local)}
`},
  {"dormant-incoming",`package main
import "strconv"
func local(x int)string{return "local"}
func apply(f func(int)string){println(f(5))}
func dormant(){apply(local)}
func main(){apply(strconv.Itoa)}
`},
  {"deferred",`package main
import "strconv"
func apply(f func(int)string){defer f(5)}
func main(){apply(strconv.Itoa)}
`},
  {"worker",`package main
import "strconv"
func apply(f func(int)string){go f(5)}
func main(){apply(strconv.Itoa)}
`},
 }{t.Run(row.name,func(t *testing.T){
  p:=typedIRStringIndexTestProgram(t,row.source)
  _,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
  if err==nil{t.Fatal("unproved retained stock Itoa use acquired authority")}
 })}
}
func TestTypedIRRetainedItoaProductionParity(t *testing.T){
 typedIRNumericProductionParityExactSourceFirst(t,"example.test/retained-canonical-itoa",func(*testing.T)string{return typedIRRetainedItoaNeutral},"",typedIRRetainedItoaOracle)
}
