package compiler
import(
 "strings"
 "testing"
)
const rgRecursiveCaptureOriginal=`// run

// Copyright 2021 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

type Constraint[T any] interface {
	~func() T
}

func Foo[T Constraint[T]]() T {
	var t T

	t = func() T {
		return t
	}
	return t
}

func main() {
	type Bar func() Bar
	Foo[Bar]()
}
`
const rgRecursiveCaptureNeutral=`package main
type Factory[T any] interface { ~func() T }
func makeLink[T Factory[T]](reset bool) T {
 var current T
 current = func() T { return current }
 snapshot := current
 if reset { current = nil }
 return snapshot
}
func main(){
 type Link func() Link
 a:=makeLink[Link](false)
 b:=makeLink[Link](true)
 println(a!=nil,a()!=nil,a()()!=nil,b!=nil,b()==nil)
}
`
const rgRecursiveCaptureOrdinary=`package main
type F func()F
func f()F{return F(f)}
func main(){x:=F(f);g:=func()F{return x};println(g()!=nil)}
`

func TestTypedIRRecursiveCallableCaptureSource(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,c:=range []struct{name,source string;context bool}{
  {"original",rgRecursiveCaptureOriginal,true},
  {"renamed-shared-cell-rebind",rgRecursiveCaptureNeutral,true},
  {"ordinary-captured-callable",rgRecursiveCaptureOrdinary,false},
 }{t.Run(c.name,func(t *testing.T){
  p:=readableStraightActualSource(t,c.source)
  q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
  if err!=nil||q==nil||q.familyBindings==nil||verifyTypedIR(p)!=nil{t.Fatal("actual checked ordinary graph",err)}
  plan,err:=prepareTypedIRRecursiveCallables(p,q.familyBindings)
  if c.context{
   if err==nil||plan!=nil||!strings.Contains(err.Error(),"directly retains its own shared capture cell"){t.Fatal("actual known direct self-retaining closure must be refused",err)}
   if len(p.Compiler.files)!=0{t.Fatal("source-only refusal emitted files")}
   t.Logf("ACTUAL_RECURSIVE_DIRECT_SELF_CAPTURE_REFUSAL case=%s layout=default",c.name)
   return
  }
  if err!=nil||plan==nil||len(plan.members)!=1{t.Fatal("actual recursive nominal closure family",err)}
  formation,context,samples:=0,0,0
  for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
   if op.Op==IRMakeClosure{
    target,_,err:=typedIRWorkerLocalClosure(q.familyBindings,f,op)
    if err!=nil||target==nil||!plan.literalFrame(target)||!typedIRWorkerLocalCells(q.familyBindings,f){t.Fatal("actual ordinary shared capture formation",err)}
    formation++
   }
   if op.Op==IRConvert&&len(op.Inputs)==1&&len(op.Results)==1{
    a,z:=typedIRRecursiveCallableType(p,f.Values[op.Inputs[0]].Type),typedIRRecursiveCallableType(p,f.Values[op.Results[0]].Type)
    if plan.assignmentConvert(f,op,a,z){context++}
   }
   if op.Op==IRLoad&&len(op.Places)==1{
    pl:=f.Places[op.Places[0]]
    for _,id:=range f.Captures{if id==pl.Symbol&&plan.related[pl.Type]{
     if !plan.relatedCapturedLoad(f,op){t.Fatal("missing original specialized captured local sample")}
     samples++
    }}
   }
  }}}
  if formation==0||samples==0||c.context!=(context>0){t.Fatal("different actual closure family operations",formation,context,samples)}
  if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary recursive captured callable emission",err)}
  var carrier,make,owned bool
  for _,raw:=range p.Compiler.files{
   body:=string(raw)
   carrier=carrier||strings.Contains(body,"pub struct RecursiveCallable_")
   make=make||strings.Contains(body,"crate::go_callable::Func::new(move |")
   owned=owned||strings.Contains(body,"::from_target(")
  }
  if !carrier||!make||!owned{t.Fatal("missing actual carrier/formation/conversion")}
  t.Logf("ACTUAL_RECURSIVE_CAPTURE_PRODUCT case=%s formations=%d conversions=%d samples=%d",c.name,formation,context,samples)
 })}
}

// The previously measured original and conditional-reset cycle cases are
// retained above as source-only refusals. Their historical linked behavior
// did not establish cyclic reclamation; do not rerun them as parity cases.
