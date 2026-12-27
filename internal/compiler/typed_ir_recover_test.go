package compiler

import(
 "crypto/sha256"
 "fmt"
 "runtime"
 "strings"
 "testing"
)

// Recurring checked source/emitter scope only. New native/Rust behavior
// belongs to separate fresh qualification, not to historical replay.
func TestTypedIRBoundedVoidRecovery(t *testing.T){
 rows:=[]struct{name,source string;qualified,ordinary bool}{
  {"sampled-nil-and-nonnil",`package main
var state int
func note(n int){println(n)}
func target(){println(70)}
func crash(){
 var f func()
 defer note(11)
 defer f()
 f=target
 state=9
 println(10)
}
func caller(){
 defer note(1)
 defer func(){
  e:=recover()
  println(e!=nil,state)
  if e==nil{panic("missing")}
  if state!=9{panic("bad state")}
 }()
 crash()
 println(99)
}
func sample(){
 f:=target
 defer f()
 f=nil
 println(8)
}
func main(){caller();println(2);sample()}
`,true,false},
  {"direct-recover-only",`package main
func printNil(){println(recover()==nil)}
func trap(){println(20);panic("first");println(99)}
func note(n int){println(n)}
func owner(){
 defer note(21)
 defer func(){
  printNil()
  a:=recover()
  b:=recover()
  println(a!=nil,b==nil)
  if a==nil{panic("lost")}
 }()
 trap();println(98)
}
func main(){owner();println(22)}
`,true,false},
  {"normal-and-replacement",`package main
func normal(){defer func(){println(recover()==nil)}()}
func replace(){
 defer func(){println(recover()!=nil)}()
 defer func(){println(recover()!=nil);panic("again")}()
 panic("start")
}
func main(){normal();replace();println(3)}
`,true,false},
  {"payload-assertion",`package main
func main(){defer func(){x:=recover();if x!=nil{println(x.(string))}}()}
`,false,false},
  {"named-result",`package main
func f()(v int){defer func(){println(recover()==nil)}();return 1}
func main(){println(f())}
`,false,false},
  {"unproved-implicit-trap",`package main
func main(){defer func(){println(recover()==nil)}();n:=1;println(6/n)}
`,false,false},
  {"multiple-nil-capable",`package main
func note(){println(7)}
func main(){f:=note;defer f();defer f();defer func(){println(recover()==nil)}()}
`,false,false},
  {"named-deferred-recover",`package main
func note(){println(recover()==nil)}
func main(){defer note()}
`,true,false},
  {"escaped-literal",`package main
func main(){f:=func(){println(recover()==nil)};defer f()}
`,false,false},
  {"global-observation",`package main
var x any
func main(){defer func(){x=recover();println(x==nil)}()}
`,false,false},
  {"captured-literal",`package main
func main(){n:=1;defer func(){println(n,recover()==nil)}()}
`,false,false},
  {"panic-before-recover",`package main
var bad=false
func main(){defer func(){if bad{panic("bad")};println(recover()==nil)}()}
`,false,false},
  {"body-panic-with-nil-defer",`package main
func target(){}
func main(){
 f:=target
 defer f()
 defer func(){println(recover()!=nil)}()
 panic("first")
}
`,false,false},
  {"bare-direct-recover",`package main
func note(n int){println(n)}
func f(){
 defer note(1)
 defer func(){recover()}()
 println(2);panic("stop");println(9)
}
func main(){f();println(3)}
`,true,false},
  {"parenthesized-direct-literal",`package main
func note(n int){println(n)}
func f(){
 defer note(4)
 defer ((func(){println(recover()!=nil)}))()
 panic("stop")
}
func main(){f();println(5)}
`,true,false},
  {"parenthesized-escaped-literal",`package main
func main(){f:=((func(){recover()}));defer f()}
`,false,false},
  {"named-bare-deferred-recover",`package main
func f(){recover()}
func main(){defer f()}
`,true,false},
  {"escaped-replacement-history",`package main
func note(){println(7)}
func f(){
 defer note()
 defer func(){recover();recover();panic("second")}()
 panic("first")
}
func main(){f()}
`,true,false},
  {"distinct-constant-chain",`package main
const a="first"
const b="second"
func f(){defer func(){recover();panic(b)}();panic(a)}
func main(){f()}
`,true,false},
  {"unknown-replacement-identity",`package main
var s="second"
func main(){defer func(){recover();panic(s)}();panic("first")}
`,false,false},
  {"same-string-replacement-identity",`package main
func main(){defer func(){recover();panic("same")}();panic("same")}
`,false,false},
  {"reentered-replacement-registration",`package main
func main(){for n:=0;n<2;n++{defer func(){recover();panic("second")}()};panic("first")}
`,false,false},
  {"nil-defer-recovery-too-early",`package main
func main(){var f func();defer f();defer func(){println(recover()==nil)}()}
`,false,false},
  {"nil-defer-recovered-replacement-escapes",`package main
func invoke(){var f func();defer f()}
func main(){defer func(){recover();panic("replacement")}();invoke()}
`,false,false},
  {"nil-defer-earlier-recovery",`package main
func main(){defer func(){println(recover()!=nil)}();var f func();defer f()}
`,true,false},
  {"nil-defer-replacement-recovered-outer",`package main
func invoke(){var f func();defer f()}
func replace(){defer func(){recover();panic("later replacement")}();invoke()}
func main(){defer func(){println(recover()!=nil)}();replace()}
`,true,false},
  {"ordinary-no-recover",`package main
func note(){println(1)}
func main(){defer note()}
`,false,true},
 }
 for _,row:=range rows{
  t.Run(row.name,func(t *testing.T){
   p:=diagnosticCheckedCommand(t,row.source)
   p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
   b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
   if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
   inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
   roots,err:=inventory.localRoots();if err!=nil||len(roots)!=0{t.Fatalf("unexpected local dynamic roots: %v",err)}
   q,err:=inventory.finish();if err!=nil{t.Fatal(err)}
   if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
   roots,err=q.dynamicMethodRoots();if err!=nil||len(roots)!=0{t.Fatalf("unexpected dynamic method roots: %v",err)}
   if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
   if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
   if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
   if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
   plan:=prepareTypedIRRecover(p,q)
   if (plan!=nil)!=row.qualified{t.Fatalf("unexpected actual bounded recovery profile: %t",plan!=nil)}
   if row.qualified{
    if len(plan.literals)+len(plan.named)==0||len(plan.recoverCalls)==0||len(plan.defers)==0{t.Fatal("missing actual lexical recovery ownership")}
    for site,literal:=range plan.formations{
     actual:=site.owner.Blocks[site.block].Instrs[site.index]
     e:=irRustEmitter{p:p,fn:site.owner,interfaces:q,recoverPlan:plan,block:site.block,instructionIndex:site.index}
     code,handled,err:=e.recoverInstruction(actual)
     if err!=nil||!handled||!strings.Contains(code,"RecoveryLiteral::formed()"){t.Fatalf("different actual formation renderer: %v",err)}
     wrong:=actual;wrong.Results=append([]IRValueID(nil),actual.Results...);wrong.Results[0]=0
     if _,_,err=e.recoverInstruction(wrong);err==nil{t.Fatal("changed literal formation accepted")}
     if !plan.literalValue(site.owner,literal.value)||plan.literalValue(literal.target,literal.value){t.Fatal("different actual owner for formation token")}
     if row.name=="parenthesized-direct-literal"{
      closure:=q.familyBindings.Graph.Closure(actual.Closure)
      source:=typedIRRecoverSourceCall(p,site.owner,site.owner.Blocks[literal.registration.block].Instrs[literal.registration.index],true)
      if closure==nil||closure.Literal==nil||source==nil||p.SpanNode(closure.Literal)==actual.Span||p.SpanNode(source.Fun)!=actual.Span{t.Fatal("fixture did not exercise actual outer callee span")}
     }
    }
    for site:=range plan.recoverCalls{
     actual:=site.owner.Blocks[site.block].Instrs[site.index]
     e:=irRustEmitter{p:p,fn:site.owner,interfaces:q,recoverPlan:plan,block:site.block,instructionIndex:site.index}
     code,handled,err:=e.recoverInstruction(actual)
     if err!=nil||!handled{t.Fatalf("missing actual recover renderer: %v",err)}
     direct:=plan.directContext(site.owner)
     if direct!=strings.Contains(code,"observe_recovery(go_recovery)")||!direct&&!strings.Contains(code,"observe_no_recovery()"){t.Fatal("ordinary recover received direct permission or direct literal lost it")}
     if row.name=="bare-direct-recover"&&(len(actual.Results)!=0||!strings.Contains(code,"let _ = crate::go_recover::observe_recovery(go_recovery)")){t.Fatal("bare recovery call did not discard its one-shot observation")}

    }
    if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
    mapped:=string(p.Compiler.files["src/go/program.rs"]);main:=string(p.Compiler.files["src/main.rs"])
    marks:=[]string{"RecoverySlot","observe_recovery(go_recovery)","with_recover_defers"}
    if len(plan.literals)!=0{marks=append(marks,"RecoveryLiteral::formed()")}
    for _,mark:=range marks{
     if !strings.Contains(mapped,mark){t.Fatalf("missing actual recovery emission %s",mark)}
    }
    if row.name=="sampled-nil-and-nonnil"&&(!strings.Contains(mapped,"recover_nil_call")||!strings.Contains(mapped,".call_or(")){t.Fatal("nil deferred call did not use actual sampled callable and typed marker")}
    if row.name=="direct-recover-only"&&!strings.Contains(mapped,"observe_no_recovery()"){t.Fatal("ordinary helper lost nil recover")}
    if !strings.Contains(main,"run_recover_command")||string(p.Compiler.files["src/go_recover.rs"])!=typedIRRecoverRuntime{t.Fatal("missing actual optional recovery runtime")}
   }else if row.ordinary{
    if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
    if _,exists:=p.Compiler.files["src/go_recover.rs"];exists{t.Fatal("ordinary no-recover profile changed runtime roster")}
    if !strings.Contains(string(p.Compiler.files["src/go/program.rs"]),"typed_ir_goexit::with_defers"){t.Fatal("ordinary defer runtime path changed")}
   }else{
    if err=emitTypedIR(p,q);err==nil{t.Fatal("unqualified source emitted")}
    if _,exists:=p.Compiler.files["src/main.rs"];exists{t.Fatal("unqualified recovery published a command")}
   }
  })
 }
}

// Check the exact retained original's source/IR admission without
// invoking the emitter, building a crate, or running a native oracle.
// Original Go 1.26.3 source commit 2dc996f71b0ebafb77e64433e58333e049488a3c,
// test/defernil.go, Git blob 5be3abd2f508e64d2af4d159e73cb9982a4167c2.
func TestTypedIRRetainedDefernilPlannerSourceOnly(t *testing.T){
 const source=`// run

// Copyright 2019 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Check that deferring a nil function causes a proper
// panic when the deferred function is invoked (not
// when the function is deferred).
// See Issue #8047 and #34926.

package main

var x = 0

func main() {
	defer func() {
		err := recover()
		if err == nil {
			panic("did not panic")
		}
		if x != 1 {
			panic("FAIL")
		}
	}()
	f()
}

func f() {
	var nilf func()
	defer nilf()
	x = 1
}
`
 if fmt.Sprintf("%x",sha256.Sum256([]byte(source)))!="c71c2f98e6c7882c599d102b2dbd201aa29e413256f5ac38fcdf0abb8d2b3519"{t.Fatal("different retained defernil original source")}
 p:=diagnosticCheckedCommand(t,source)
 p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
 b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
 if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
 inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
 roots,err:=inventory.localRoots();if err!=nil||len(roots)!=0{t.Fatalf("unexpected local dynamic roots: %v",err)}
 q,err:=inventory.finish();if err!=nil{t.Fatal(err)}
 if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
 roots,err=q.dynamicMethodRoots();if err!=nil||len(roots)!=0{t.Fatalf("unexpected dynamic method roots: %v",err)}
 if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
 if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
 if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
 if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
 if prepareTypedIRRecover(p,q)==nil{t.Fatal("retained defernil original no longer passes checked bounded recovery proof")}
 if _,emitted:=p.Compiler.files["src/main.rs"];emitted{t.Fatal("source-only retained proof unexpectedly emitted a command")}
}
