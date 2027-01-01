package compiler

import (
 "bytes"
 "go/ast"
 "go/types"
 "os"
 "path/filepath"
 "testing"
)

func typedIRMixedPartitionProductionFixtures()[]struct{name,source string;want bool;stderr string}{
 return []struct{name,source string;want bool;stderr string}{
  {"mixed-assigned",`package main
func invoke(f func()) { defer func(){println("caught",recover()!=nil)}(); f() }
func read[T any](v any) T { return v.(T) }
func main(){
 var a any = true
 var b any = 17
 var c any = 31
 invoke(func(){read[int](a)})
 invoke(func(){println("before"); read[int](b); println("after leaf")})
 n:=read[int](c); println(n)
}
`,true,"caught true\nbefore\nafter leaf\ncaught false\n31\n"},
  {"mixed-nested",`package main
func invoke(f func()) { defer func(){println("caught",recover()!=nil)}(); f() }
func read[T any](v any) T { return v.(T) }
func main(){
 var a any = true
 var b any = 17
 var c any = 31
 invoke(func(){read[int](a)})
 invoke(func(){println("before"); read[int](b); println("after leaf")})
 println(read[int](c))
}
`,false,""},
  {"mixed-wrong-dynamic",`package main
func invoke(f func()) { defer func(){println("caught",recover()!=nil)}(); f() }
func read[T any](v any) T { return v.(T) }
func main(){
 var a any = true
 var b any = 17
 var c any = "wrong"
 invoke(func(){read[int](a)})
 invoke(func(){println("before"); read[int](b); println("after leaf")})
 n:=read[int](c); println(n)
}
`,false,""},
  {"mixed-other-specialization",`package main
func invoke(f func()) { defer func(){println("caught",recover()!=nil)}(); f() }
func read[T any](v any) T { return v.(T) }
func main(){
 var a any = true
 var b any = 17
 var c any = true
 invoke(func(){read[int](a)})
 invoke(func(){println("before"); read[int](b); println("after leaf")})
 n:=read[bool](c); println(n)
}
`,false,""},
  {"mixed-sibling-origin",`package main
func invoke(f func()) { defer func(){println("caught",recover()!=nil)}(); f() }
func read[T any](v any) T { return v.(T) }
func other[T any](v any)T{return v.(T)}
func main(){
 var a any = true
 var b any = 17
 var c any = 31
 invoke(func(){read[int](a)})
 invoke(func(){println("before"); read[int](b); println("after leaf")})
 n:=other[int](c); println(n)
}
`,false,""},
  {"mixed-repeat-ordinary",`package main
func invoke(f func()) { defer func(){println("caught",recover()!=nil)}(); f() }
func read[T any](v any) T { return v.(T) }
func main(){
 var a any = true
 var b any = 17
 var c any = 31
 invoke(func(){read[int](a)})
 invoke(func(){println("before"); read[int](b); println("after leaf")})
 n:=read[int](c); println(n); println(read[int](c))
}
`,false,""},
  {"mixed-late-store",`package main
func invoke(f func()) { defer func(){println("caught",recover()!=nil)}(); f() }
func read[T any](v any) T { return v.(T) }
func main(){
 var a any = true
 var b any = 17
 var c any = 31
 invoke(func(){read[int](a)})
 invoke(func(){println("before"); read[int](b); println("after leaf")})
 c=true; n:=read[int](c); println(n)
}
`,false,""},
  {"mixed-address",`package main
func invoke(f func()) { defer func(){println("caught",recover()!=nil)}(); f() }
func read[T any](v any) T { return v.(T) }
func main(){
 var a any = true
 var b any = 17
 var c any = 31
 invoke(func(){read[int](a)})
 invoke(func(){println("before"); read[int](b); println("after leaf")})
 d:=&c; n:=read[int](*d); println(n)
}
`,false,""},
  {"mixed-reused-closure",`package main
func invoke(f func()) { defer func(){println("caught",recover()!=nil)}(); f() }
func read[T any](v any) T { return v.(T) }
func main(){
 var a any = true; var b any = 17; var c any = 31; f:=func(){read[int](a)}; invoke(f); invoke(f); invoke(func(){println("before"); read[int](b); println("after leaf")}); n:=read[int](c); println(n)
}
`,false,""},
  {"mixed-observer-adjacent",`package main
func invoke(f func()) { defer func(){println("caught",recover()!=nil)}(); f() }
func read[T any](v any) T { return v.(T) }
func plain(f func()){f()}
func main(){
 var a any = true
 var b any = 17
 var c any = 31
 invoke(func(){read[int](a)})
 invoke(func(){println("before"); read[int](b); println("after leaf")})
 n:=read[int](c); println(n); plain(func(){read[int](a)})
}
`,false,""},
  {"new-reordered",`package main
func invoke(f func()) { defer func(){println("caught",recover()!=nil)}(); f() }
func read[T any](v any) T { return v.(T) }
func main(){
 var a any = true
 var b any = 17
 var c any = 31
 n:=read[int](c); println(n)
 invoke(func(){println("before"); read[int](b); println("after leaf")})
 invoke(func(){read[int](a)})
}
`,true,"31\nbefore\nafter leaf\ncaught false\ncaught true\n"},
  {"new-two-ordinary",`package main
func invoke(f func()) { defer func(){println("caught",recover()!=nil)}(); f() }
func read[T any](v any) T { return v.(T) }
func main(){
 var a any = true
 var b any = 17
 var c any = 31
 var d any = 45
 invoke(func(){read[int](a)})
 invoke(func(){println("before"); read[int](b); println("after leaf")})
 n:=read[int](c); println(n)
 m:=read[int](d); println(m)
}
`,true,"caught true\nbefore\nafter leaf\ncaught false\n31\n45\n"},
  {"held-out-bool-origin",`package main
func dispatch(job func()){defer func(){println("seen",recover()!=nil)}();job()}
func extract[T any](x any)T{return x.(T)}
func main(){
 var bad any = 17
 var good any = false
 var local any = true
 dispatch(func(){println("first");extract[bool](good);println("end")})
 answer:=extract[bool](local);println(answer)
 dispatch(func(){extract[bool](bad)})
}
`,true,"first\nend\nseen false\ntrue\nseen true\n"},
 }
}

func TestTypedIRCompleteMixedPartitionCentralSource(t *testing.T){
 t.Setenv("CGO_ENABLED","0")
 typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST")=="1")
 for _,c:=range typedIRMixedPartitionProductionFixtures(){
  layouts:=[]string{"default"};if c.want{layouts=append(layouts,"readable")}
  for _,layout:=range layouts{t.Run(c.name+"-"+layout,func(t *testing.T){
   dir:=t.TempDir();data:=map[string][]byte{"main.go":[]byte(c.source),"go.mod":[]byte("module example.test/mixedpartitionproduction\n\ngo 1.23\n")}
   for name,raw:=range data{if err:=os.WriteFile(filepath.Join(dir,name),raw,0600);err!=nil{t.Fatal(err)}}
   checkInput:=func(){
    t.Helper()
    real,e:=filepath.EvalSymlinks(dir);st,se:=os.Lstat(dir)
    if e!=nil||se!=nil||real!=dir||!filepath.IsAbs(dir)||!st.IsDir(){t.Fatal("exact canonical source/module root",e,se)}
    entries,e:=os.ReadDir(dir);if e!=nil||len(entries)!=2{t.Fatal("exact source/module inverse roster",e)}
    for name,want:=range data{path:=filepath.Join(dir,name);real,e:=filepath.EvalSymlinks(path);st,e1:=os.Lstat(path);if e!=nil||e1!=nil||real!=path||!st.Mode().IsRegular()||st.Mode().Perm()!=0600{t.Fatal("exact physical source/module custody",name,e,e1)};got,e2:=os.ReadFile(path);if e2!=nil||!bytes.Equal(got,want){t.Fatal("exact source/module bytes",name,e2)}}
   }
   t.Cleanup(func(){checkInput();t.Log("EXACT_CENTRAL_MIXED_SOURCE_MODULE_INVERSE")})
   checkInput()
   p,e:=loadTypedIR(dir,".","omit");if e!=nil||p==nil{t.Fatal("actual ordinary lower",e)}
   p.Compiler.typedIRReadableModules=layout=="readable";p.Compiler.typedIRReadableLocals=layout=="readable"
   q,stock,e:=typedIRErrorsJoinPrepareOrdinary(p);if e!=nil||q==nil||stock==nil||verifyTypedIR(p)!=nil{t.Fatal("actual ordinary prepare",e)}
   var stage string
   plan:=prepareTypedIRRecoverObserved(p,q,func(note string){stage=note})
   if !c.want{
    if plan!=nil&&plan.formals!=nil&&plan.formals.mixedAssigned!=nil{t.Fatal("adjacent unproved mixed partition acquired central plan",c.name)}
    if len(p.Compiler.files)!=0{t.Fatal("adjacent proof emitted files")}
    t.Log("EXACT_CENTRAL_MIXED_REFUSED",c.name,stage);return
   }
   wantOrdinary:=1;if c.name=="new-two-ordinary"{wantOrdinary=2}
   if plan==nil||plan.formals==nil||plan.transparent==nil||!plan.transparent.mixed||len(plan.formals.captured)!=2||
      len(plan.formals.mixedAssigned)!=wantOrdinary||len(plan.formals.incoming)!=2||len(plan.formals.calls)!=1||
      len(plan.transparent.transfers)!=2+wantOrdinary||len(plan.transparent.leaves)!=1||len(plan.transparent.callers)!=3||
      len(plan.literals)!=1||len(plan.registrations)!=1||len(plan.recoverCalls)!=1||len(plan.nilCalls)!=0||len(plan.panicCalls)!=0||
      !plan.formals.current(p,q)||!plan.transparent.current(p,q){t.Fatal("actual central mixed partition refused",stage)}
   owner:=p.Function(p.Entry)
   for at,r:=range plan.formals.mixedAssigned{
    edge:=plan.transparent.transfers[at]
    if r==nil||edge==nil||edge.target!=r.leaf||at.owner!=owner||plan.transparent.callers[owner]==nil{t.Fatal("different exact ordinary transfer")}
    if _,owned:=plan.transparent.callers[owner].operations[at];owned{t.Fatal("ordinary IRCall hidden from central call roster")}
   }
   if c.name=="mixed-assigned"&&layout=="default"{
    var ordinary *typedIRRecoverMixedAssignedReceipt
    for _,r:=range plan.formals.mixedAssigned{ordinary=r}
    old:=ordinary.descriptor;ordinary.descriptor=0
    if plan.formals.current(p,q){t.Fatal("copied ordinary role snapshot admitted")}
    ordinary.descriptor=old
    if !plan.formals.current(p,q){t.Fatal("restored ordinary role snapshot refused")}
    oldRow:=p.Types[old];p.Types[old].Go=types.Typ[types.Bool]
    if plan.formals.current(p,q)||plan.transparent.current(p,q){t.Fatal("copied ordinary descriptor physical identity admitted")}
    p.Types[old]=oldRow
    if !plan.formals.current(p,q)||!plan.transparent.current(p,q){t.Fatal("restored exact physical ordinary role refused")}
    // The newly selected mixed and old finite captured source routes
    // must preserve the predecessor's typed-nil rejection before Default.
    pkg:=p.SourcePackage(owner.Package)
    sources:=[]ast.Expr{ast.Unparen(ordinary.binding.Values[0])}
    for _,captured:=range plan.formals.captured{
     binding,ok:=captured.carrier.binding.(*ast.ValueSpec)
     if !ok||binding==nil||len(binding.Values)!=1{t.Fatal("actual mixed captured binding")}
     sources=append(sources,ast.Unparen(binding.Values[0]))
    }
    if len(sources)!=3{t.Fatal("actual mixed source roster")}
    var nilBasic *types.Basic
    for _,expr:=range sources{
     tv,ok:=pkg.Info.Types[expr];if !ok||tv.Value==nil||tv.Type==nil{t.Fatal("actual mixed typed sample")}
     copied:=tv;copied.Type=nilBasic;pkg.Info.Types[expr]=copied
     formalOK,transparentOK:=plan.formals.current(p,q),plan.transparent.current(p,q)
     fresh:=prepareTypedIRRecover(p,q)
     pkg.Info.Types[expr]=tv
     if formalOK||transparentOK||fresh!=nil{t.Fatal("copied mixed source typednil admitted")}
     if !plan.formals.current(p,q)||!plan.transparent.current(p,q)||verifyTypedIR(p)!=nil{t.Fatal("mixed typednil source identity restore")}
    }
    t.Log("EXACT_CENTRAL_MIXED_CURRENT_COPIES_RESTORED")
   }
   if e=emitTypedIR(p,q);e!=nil{t.Fatal("actual central mixed ordinary source refused",e)}
   if len(p.Files)!=2||!bytes.Equal(p.Files[1].Source,data["main.go"]){t.Fatal("different actual emitted source identity")}
   body:=p.Compiler.files["src/go/main.rs"]
   if bytes.Count(body,[]byte("crate::go_callable::Func::new(move"))!=2||
      bytes.Count(body,[]byte("crate::go_recover::recover_interface_assertion("))!=1||
      bytes.Count(body,[]byte("crate::go_recover::RecoveryLiteral::formed()"))!=1||
      bytes.Contains(body,[]byte("recover_nil_call")){t.Fatal("different exact mixed capture/leaf/observer source roster")}
   t.Logf("EXACT_CENTRAL_MIXED_SOURCE layout=%s ordinary=%d",layout,wantOrdinary)
  })}
 }
}

// Fresh source-first hosted parity; expected streams are predictions
// until independently measured by the existing native oracle. Both
// layouts Debug/Release and generated Go-free attestation are owned by
// the existing helper. No new test-only renderer or per-name grant.
func TestTypedIRCompleteMixedPartitionProductionParity(t *testing.T){
 count:=0
 for _,c:=range typedIRMixedPartitionProductionFixtures(){
  if !c.want{continue};count++
  t.Run(c.name,func(t *testing.T){
   const module="example.test/mixedpartitionproduction"
   typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
    layout:"readable",canonicalRecover:true,
    source:map[string]string{"go.mod":"module "+module+"\n\ngo 1.23\n","main.go":c.source},
    aliases:map[string]string{module:"mixedpartitionproduction"},packages:map[string]string{"main.go":module},expectedExit:0,expectedStderr:c.stderr,
    verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
     for _,dir:=range []string{plain,readable}{
      body:=readFile(dir,"src/go/main.rs")
      if bytes.Count(body,[]byte("crate::go_callable::Func::new(move"))!=2||
         bytes.Count(body,[]byte("crate::go_recover::recover_interface_assertion("))!=1||
         bytes.Count(body,[]byte("crate::go_recover::RecoveryLiteral::formed()"))!=1||
         bytes.Contains(body,[]byte("recover_nil_call")){t.Fatal("different exact mixed source roster")}
     }
    },
   })
  })
 }
 if count!=4{t.Fatal("different complete mixed parity fixture roster",count)}
}
