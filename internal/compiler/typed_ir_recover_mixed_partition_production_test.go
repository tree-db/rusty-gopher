package compiler

import (
 "bytes"
 "go/ast"
 "go/token"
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
  {"mixed-unrelated-interface-member",`package main
type Marker interface{ read() }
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
  {"mixed-unrelated-interface-member-renamed",`package main
type Marker interface{ unrelatedRead() }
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
  {"mixed-shadowed-owner-print",`package main
func invoke(f func()) { defer func(){println("caught",recover()!=nil)}(); f() }
func read[T any](v any) T { return v.(T) }
func main(){
 var a any = true
 var b any = 17
 var c any = 31
 invoke(func(){read[int](a)})
 invoke(func(){println("before"); read[int](b); println("after leaf")})
 read:=read[int](c); println(read)
 println(1, "owner", true)
}
`,true,"caught true\nbefore\nafter leaf\ncaught false\n31\n1 owner true\n"},
  {"held-out-current-lexical",`package main
func invoke(work func()) { defer func(){println("caught",recover()!=nil)}(); work() }
func read[T any](v any) T { return v.(T) }
func main(){
 var a any = true
 var b any = 17
 var c any = 31
 invoke(func(){read[int](a)})
 invoke(func(){print("before\n"); read[int](b); println("after leaf")})
 n:=read[int](c); println(n)
}
`,true,"caught true\nbefore\nafter leaf\ncaught false\n31\n"},
  {"mixed-unrelated-member",`package main
type Marker struct{ read int }
type OtherMarker struct{ read int }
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
  {"held-out-constant-observer-owner",`package main
const (
 seq = iota
 next
)
const stem = "caught"
const label = stem + string('0'+next)
func invoke(work func()) { defer func(){println(label,recover()!=nil)}(); work() }
func read[T any](v any) T { return v.(T) }
func main(){
 var a any = true
 var b any = 17
 var c any = 31
 invoke(func(){read[int](a)})
 invoke(func(){println("before"); read[int](b); println("after leaf")})
 n:=read[int](c); println(n)
}
`,true,"caught1 true\nbefore\nafter leaf\ncaught1 false\n31\n"},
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

// Copy a source literal with its exact old span and checked TypeAndValue;
// the actual original AST path, not lexical spelling or cached metadata,
// must decide ownership after the program's source receipt is already warm.
func typedIRRecoverMixedCloneLiteral(t *testing.T,pkg *Package,slot *ast.Expr)func(){
 t.Helper()
 if pkg==nil||pkg.Info==nil||slot==nil{t.Fatal("missing actual copied literal slot")}
 original:=*slot
 literal,ok:=original.(*ast.BasicLit)
 tv,known:=pkg.Info.Types[original]
 if !ok||literal==nil||!known||tv.Value==nil{t.Fatal("missing actual checked literal")}
 borrowed:=*literal
 pkg.Info.Types[&borrowed]=tv
 *slot=&borrowed
 return func(){*slot=original;delete(pkg.Info.Types,&borrowed)}
}
// Move (not just add) every original checked identifier row to a new
// same-spelling/same-span occurrence in the exact parent expression slot.
// Lexical, checked type and unchanged IR must not authorize this copy.
func typedIRRecoverMixedCloneIdent(t *testing.T,pkg *Package,slot *ast.Expr)func(){
 t.Helper()
 if pkg==nil||pkg.Info==nil||slot==nil{t.Fatal("missing actual copied identifier slot")}
 original,ok:=(*slot).(*ast.Ident)
 if !ok||original==nil{t.Fatal("missing exact original identifier")}
 info:=pkg.Info
 def,defOK:=info.Defs[original];use,useOK:=info.Uses[original]
 tv,tvOK:=info.Types[original]
 if def==nil&&use==nil{t.Fatal("missing actual checked identifier row")}
 borrowed:=*original
 if defOK{delete(info.Defs,original);info.Defs[&borrowed]=def}
 if useOK{delete(info.Uses,original);info.Uses[&borrowed]=use}
 if tvOK{delete(info.Types,original);info.Types[&borrowed]=tv}
 *slot=&borrowed
 return func(){
  *slot=original
  delete(info.Defs,&borrowed);delete(info.Uses,&borrowed);delete(info.Types,&borrowed)
  if defOK{info.Defs[original]=def}
  if useOK{info.Uses[original]=use}
  if tvOK{info.Types[original]=tv}
 }
}
func typedIRRecoverMixedLiteralArgument(t *testing.T,body ast.Node,literal *ast.BasicLit)*ast.Expr{
 t.Helper();var slot *ast.Expr
 ast.Inspect(body,func(node ast.Node)bool{
  if call,ok:=node.(*ast.CallExpr);ok{for j,arg:=range call.Args{if arg==literal{if slot!=nil{t.Fatal("duplicate actual literal argument slot")};slot=&call.Args[j]}}}
  return true
 })
 if slot==nil{t.Fatal("missing actual literal argument slot")}
 return slot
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
   if c.name=="held-out-constant-observer-owner"&&layout=="default"{
    // A same-source clone before the first original-byte reparse is not
    // the actual checker-owned occurrence captured at program creation.
    owner:=p.Function(p.Entry)
    if owner==nil{t.Fatal("actual first-use source owner")}
    pkg:=p.SourcePackage(owner.Package)
    var helper *IRFunction
    for _,f:=range p.Functions{if f!=nil&&f.Decl!=nil&&f.Decl.Name.Name=="invoke"{if helper!=nil{t.Fatal("duplicate first-use helper")};helper=f}}
    if helper==nil||helper.Decl.Type==nil||p.recoverSourceOwners==nil{t.Fatal("actual eager checked source owner")}
    file:=p.SpanNode(helper.Decl.Type).File
    original:=p.recoverSourceOwners.files[file]
    if original==nil||original.parsed!=nil{t.Fatal("original pointer snapshot must precede first independent parse")}
    originalType:=helper.Decl.Type
    clone:=*originalType;helper.Decl.Type=&clone
    if typedIRRecoverCurrentSourceRole(p,pkg,helper.Decl.Type)||original.parsed!=nil{t.Fatal("first-use borrowed same-span source pointer acquired authority")}
    helper.Decl.Type=originalType
    if !typedIRRecoverCurrentSourceRole(p,pkg,originalType){t.Fatal("first-use original checker-owned source pointer refusal")}
    t.Log("EXACT_CENTRAL_MIXED_FIRST_USE_SOURCE_OWNER_RESTORED")
   }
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
   if c.name=="mixed-unrelated-member"&&layout=="default"{
    pkg:=p.SourcePackage(owner.Package)
    var members []*ast.Ident
    for _,file:=range pkg.Files{ast.Inspect(file,func(node ast.Node)bool{
     id,ok:=node.(*ast.Ident);if !ok||id.Name!="read"{return true}
     v,ok:=pkg.Info.Defs[id].(*types.Var)
     if ok&&v!=nil&&v.IsField(){members=append(members,id)}
     return true
    })}
    if len(members)!=2||pkg.Info.Defs[members[0]]==pkg.Info.Defs[members[1]]{t.Fatal("actual independent same-name struct fields")}
    for _,id:=range members{if !typedIRRecoverCurrentStructMemberDef(p,pkg,id,pkg.Info.Defs[id]){t.Fatal("actual same-name nonlexical field rejected")}}
    a,b:=members[0],members[1];original:=pkg.Info.Defs[a]
    pkg.Info.Defs[a]=pkg.Info.Defs[b]
    if typedIRRecoverCurrentStructMemberDef(p,pkg,a,pkg.Info.Defs[a])||plan.formals.current(p,q)||plan.transparent.current(p,q)||prepareTypedIRRecover(p,q)!=nil{t.Fatal("copied same-name member acquired lexical source authority")}
    pkg.Info.Defs[a]=original
    if !typedIRRecoverCurrentStructMemberDef(p,pkg,a,original)||!plan.formals.current(p,q)||!plan.transparent.current(p,q)||prepareTypedIRRecover(p,q)==nil||verifyTypedIR(p)!=nil{t.Fatal("actual same-name member restored")}
    t.Log("EXACT_CENTRAL_MIXED_UNRELATED_MEMBER_DEF_RESTORED")
   }
   if c.name=="mixed-unrelated-interface-member"&&layout=="default"{
    pkg:=p.SourcePackage(owner.Package)
    if pkg==nil||pkg.Info==nil||pkg.Type==nil{t.Fatal("actual checked interface member owner")}
    marker,ok:=pkg.Type.Scope().Lookup("Marker").(*types.TypeName)
    if !ok||marker==nil{t.Fatal("actual named interface owner")}
    var shell *ast.InterfaceType;var field *ast.Field
    for _,file:=range pkg.Files{ast.Inspect(file,func(node ast.Node)bool{
     if spec,ok:=node.(*ast.TypeSpec);ok&&pkg.Info.Defs[spec.Name]==marker{
      candidate,yes:=spec.Type.(*ast.InterfaceType)
      if !yes||shell!=nil||candidate.Methods==nil||len(candidate.Methods.List)!=1{t.Fatal("actual original interface owner path")}
      shell=candidate;field=candidate.Methods.List[0]
     }
     return true
    })}
    if shell==nil||field==nil||len(field.Names)!=1{t.Fatal("actual original interface member field")}
    id:=field.Names[0];method,ok:=pkg.Info.Defs[id].(*types.Func)
    if !ok||method==nil||method.Parent()!=nil{t.Fatal("actual explicit checked nonlexical method")}
    current:=func()bool{return typedIRRecoverCurrentInterfaceMemberDef(p,pkg,field.Names[0],pkg.Info.Defs[field.Names[0]])}
    restore:=func(){
     t.Helper()
     if !current()||!plan.formals.current(p,q)||!plan.transparent.current(p,q)||prepareTypedIRRecover(p,q)==nil||verifyTypedIR(p)!=nil{t.Fatal("actual interface member ownership inverse failed")}
    }
    refuse:=func(){
     t.Helper()
     if current()||plan.formals.current(p,q)||plan.transparent.current(p,q)||prepareTypedIRRecover(p,q)!=nil{t.Fatal("copied interface member acquired ordinary source authority")}
    }
    restore()
    borrowed:=*id;delete(pkg.Info.Defs,id);pkg.Info.Defs[&borrowed]=method;field.Names[0]=&borrowed
    refuse()
    field.Names[0]=id;delete(pkg.Info.Defs,&borrowed);pkg.Info.Defs[id]=method;restore()
    // A fabricated same-name/same-position checked object is not the
    // original Def even if its signature and owner package match.
    sig,ok:=method.Type().(*types.Signature)
    if !ok||sig==nil{t.Fatal("actual method signature")}
    copied:=types.NewFunc(method.Pos(),pkg.Type,method.Name(),sig)
    pkg.Info.Defs[id]=copied;refuse();pkg.Info.Defs[id]=method;restore()
    // Retarget only the interface's cached Type row to an independent
    // same-shaped interface with a different explicit method object.
    tv,known:=pkg.Info.Types[shell];if !known||!tv.IsType(){t.Fatal("actual interface Type row")}
    otherSig:=types.NewSignatureType(nil,nil,nil,types.NewTuple(),types.NewTuple(),false)
    otherMethod:=types.NewFunc(method.Pos(),pkg.Type,method.Name(),otherSig)
    other:=types.NewInterfaceType([]*types.Func{otherMethod},nil).Complete()
    otherTV:=tv;otherTV.Type=other;pkg.Info.Types[shell]=otherTV
    refuse();pkg.Info.Types[shell]=tv;restore()
    t.Log("EXACT_CENTRAL_MIXED_UNRELATED_INTERFACE_MEMBER_DEF_RESTORED")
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
    // The shared leaf is also the independent current source/type gate
    // for both ordinary assigned proof entry points and the whole owner.
    var leaf *typedIRRecoverTransparentLeaf
    var assignedAt typedIRRecoverSite
    for _,value:=range plan.transparent.leaves{leaf=value}
    for at:=range plan.formals.mixedAssigned{assignedAt=at}
    if leaf==nil||assignedAt.owner==nil||leaf.owner.Decl.Type.TypeParams==nil{t.Fatal("actual mixed leaf/ordinary witness")}
    ret,ok:=leaf.owner.Body.List[0].(*ast.ReturnStmt)
    if !ok||len(ret.Results)!=1{t.Fatal("actual mixed assertion return")}
    assertion,ok:=ast.Unparen(ret.Results[0]).(*ast.TypeAssertExpr)
    if !ok{t.Fatal("actual mixed assertion")}
    operand,ok:=ast.Unparen(assertion.X).(*ast.Ident)
    constraint,ck:=ast.Unparen(leaf.owner.Decl.Type.TypeParams.List[0].Type).(*ast.Ident)
    if !ok||!ck||operand.Name!="v"||constraint.Name!="any"{t.Fatal("actual mixed operand and constraint")}
    matched:=func(want bool){
     t.Helper()
     direct,dok:=typedIRRecoverTransparentLeafProof(p,q,leaf.owner)
     assigned,aok:=typedIRRecoverMixedAssignedOccurrence(p,q,assignedAt)
     explicit,_,_,eok:=typedIRRecoverMixedPartitionExplicitLeaf(p,q,assignedAt)
     if verifyTypedIR(p)!=nil||dok!=want||(direct!=nil)!=want||aok!=want||(assigned!=nil)!=want||
        eok!=want||(explicit!=nil)!=want||plan.formals.current(p,q)!=want||plan.transparent.current(p,q)!=want||
        (prepareTypedIRRecover(p,q)!=nil)!=want{t.Fatal("different current mixed leaf/ordinary/whole proof",want)}
    }
    matched(true)
    // The independent source receipt is already warm. A shallow copy
    // preserving every checked child is not the original leaf signature.
    originalSignature:=leaf.owner.Decl.Type
    borrowedSignature:=*originalSignature;leaf.owner.Decl.Type=&borrowedSignature
    matched(false);leaf.owner.Decl.Type=originalSignature;matched(true)
    originalRestore:=func(){t.Helper();if verifyTypedIR(p)!=nil||!plan.formals.current(p,q)||!plan.transparent.current(p,q)||prepareTypedIRRecover(p,q)==nil{t.Fatal("actual original occurrence inverse failed")}}
    originalRefused:=func(){t.Helper();if verifyTypedIR(p)!=nil||plan.formals.current(p,q)||plan.transparent.current(p,q)||prepareTypedIRRecover(p,q)!=nil{t.Fatal("borrowed same-span original occurrence admitted")}}
    restoreLeafOperand:=typedIRRecoverMixedCloneIdent(t,pkg,&assertion.X)
    matched(false);restoreLeafOperand();matched(true)
    t.Log("EXACT_CENTRAL_MIXED_ORIGINAL_ASSERTION_OPERAND_RESTORED")
    if ordinary.assignment==nil||len(ordinary.assignment.Lhs)!=1||ordinary.print==nil||len(ordinary.print.Args)!=1{t.Fatal("actual assigned result and print")}
    restoreAssignedResult:=typedIRRecoverMixedCloneIdent(t,pkg,&ordinary.assignment.Lhs[0])
    if proof,ok:=typedIRRecoverMixedAssignedOccurrence(p,q,assignedAt);ok||proof!=nil{t.Fatal("borrowed assigned result acquired independent witness")}
    originalRefused();restoreAssignedResult();originalRestore()
    t.Log("EXACT_CENTRAL_MIXED_ORIGINAL_ASSIGNED_RESULT_RESTORED")
    restoreAssignedPrint:=typedIRRecoverMixedCloneIdent(t,pkg,&ordinary.print.Args[0])
    if proof,ok:=typedIRRecoverMixedAssignedOccurrence(p,q,assignedAt);ok||proof!=nil{t.Fatal("borrowed result print acquired independent witness")}
    originalRefused();restoreAssignedPrint();originalRestore()
    t.Log("EXACT_CENTRAL_MIXED_ORIGINAL_ASSIGNED_PRINT_RESTORED")
    restoreOrdinary:=typedIRRecoverMixedCloneLiteral(t,pkg,&ordinary.binding.Values[0])
    if proof,ok:=typedIRRecoverMixedAssignedOccurrence(p,q,assignedAt);ok||proof!=nil{t.Fatal("borrowed ordinary initializer acquired independent witness")}
    originalRefused();restoreOrdinary();originalRestore()
    var capturedBinding *ast.ValueSpec
    for _,captured:=range plan.formals.captured{
     if at,ok:=captured.carrier.binding.(*ast.ValueSpec);ok&&len(at.Values)==1{
      if _,literal:=at.Values[0].(*ast.BasicLit);literal{if capturedBinding!=nil{t.Fatal("duplicate actual captured literal initializer")};capturedBinding=at}
     }
    }
    if capturedBinding==nil{t.Fatal("actual captured literal initializer")}
    restoreCaptured:=typedIRRecoverMixedCloneLiteral(t,pkg,&capturedBinding.Values[0])
    if typedIRRecoverCurrentScalarConstant(p,pkg,capturedBinding.Values[0]){t.Fatal("borrowed captured initializer acquired independent constant proof")}
    originalRefused();restoreCaptured();originalRestore()
    var callback *ast.FuncLit
    for _,captured:=range plan.formals.captured{callback=captured.literal;break}
    if callback==nil||callback.Type==nil||callback.Type.Params==nil||len(callback.Type.Params.List)!=0{t.Fatal("actual zero-argument captured callback")}
    oldCallbackType:=callback.Type
    borrowedCallbackType:=*oldCallbackType;callback.Type=&borrowedCallbackType
    originalRefused();callback.Type=oldCallbackType;originalRestore()
    t.Log("EXACT_CENTRAL_MIXED_TRANSFERRED_CALLBACK_SIGNATURE_RESTORED")
    t.Log("EXACT_CENTRAL_MIXED_ORIGINAL_INITIALIZER_AND_LEAF_SIGNATURE_RESTORED")
    formalType,fo:=ast.Unparen(leaf.owner.Decl.Type.Params.List[0].Type).(*ast.Ident)
    resultType,ro:=ast.Unparen(leaf.owner.Decl.Type.Results.List[0].Type).(*ast.Ident)
    if !fo||!ro||formalType.Name!="any"||resultType.Name!="T"{t.Fatal("actual raw leaf signature declaration")}
    for _,row:=range []struct{id *ast.Ident;copy string}{{operand,"x"},{constraint,"int"},{formalType,"int"},{resultType,"v"}}{
     original:=row.id.Name;if len(original)!=len(row.copy){t.Fatal("different same-span source control")}
     row.id.Name=row.copy;matched(false);row.id.Name=original;matched(true)
    }
    var incoming *ast.Ident
    for at,op:=range plan.formals.incoming{
     call:=typedIRRecoverSourceCall(p,at.owner,op,false)
     if call==nil{t.Fatal("actual mixed incoming source")}
     id,ok:=ast.Unparen(call.Fun).(*ast.Ident)
     if !ok||id.Name!="invoke"{t.Fatal("actual mixed incoming helper")}
     incoming=id;break
    }
    if incoming==nil{t.Fatal("missing actual mixed incoming helper")}
    incoming.Name="ignore"
    if verifyTypedIR(p)!=nil||plan.formals.current(p,q)||plan.transparent.current(p,q)||prepareTypedIRRecover(p,q)!=nil{t.Fatal("same-span stale mixed incoming helper admitted")}
    incoming.Name="invoke";matched(true)
    t.Log("EXACT_CENTRAL_MIXED_INCOMING_OPERAND_CONSTRAINT_RESTORED")
    t.Log("EXACT_CENTRAL_MIXED_FORMAL_AND_RESULT_DECLARATION_RESTORED")
    // The captured closure's own source print is independently current,
    // not just checker and physical copies with an unchanged span.
    var before *ast.BasicLit
    for _,captured:=range plan.formals.captured{
     ast.Inspect(captured.target.Body,func(node ast.Node)bool{
      if _,nested:=node.(*ast.FuncLit);nested{return false}
      if lit,ok:=node.(*ast.BasicLit);ok&&lit.Kind==token.STRING&&lit.Value=="\"before\""{if before!=nil{t.Fatal("duplicate actual closure print")};before=lit}
      return true
     })
    }
    if before==nil{t.Fatal("actual captured closure print")}
    oldBefore:=before.Value;before.Value="\"BEFORE\""
    formalOK,transparentOK:=plan.formals.current(p,q),plan.transparent.current(p,q)
    fresh:=prepareTypedIRRecover(p,q);before.Value=oldBefore
    if formalOK||transparentOK||fresh!=nil{t.Fatal("same-width stale captured closure print admitted")}
    if !plan.formals.current(p,q)||!plan.transparent.current(p,q)||verifyTypedIR(p)!=nil{t.Fatal("restored closure print refused")}
    t.Log("EXACT_CENTRAL_MIXED_CAPTURE_PRINT_LEXICAL_RESTORED")
    var capturePrintBody ast.Node
    for _,captured:=range plan.formals.captured{
     ast.Inspect(captured.target.Body,func(node ast.Node)bool{if node==before{if capturePrintBody!=nil{t.Fatal("duplicate actual captured literal owner")};capturePrintBody=captured.target.Body};return true})
    }
    if capturePrintBody==nil{t.Fatal("actual captured print body")}
    capturedPrintSlot:=typedIRRecoverMixedLiteralArgument(t,capturePrintBody,before)
    restorePrint:=typedIRRecoverMixedCloneLiteral(t,pkg,capturedPrintSlot)
    if typedIRRecoverCurrentScalarConstant(p,pkg,*capturedPrintSlot){t.Fatal("borrowed captured print acquired original constant proof")}
    originalRefused();restorePrint();originalRestore()
    t.Log("EXACT_CENTRAL_MIXED_ORIGINAL_CAPTURED_PRINT_RESTORED")
   }
   if c.name=="held-out-current-lexical"&&layout=="default"{
    pkg:=p.SourcePackage(owner.Package)
    var observer *IRFunction
    for _,literal:=range plan.literals{observer=literal.target}
    if pkg==nil||pkg.Info==nil||observer==nil||observer.Body==nil||len(observer.Body.List)!=1{t.Fatal("actual shared observer")}
    stmt,ok:=observer.Body.List[0].(*ast.ExprStmt);if !ok{t.Fatal("actual observer statement")}
    printCall,ok:=ast.Unparen(stmt.X).(*ast.CallExpr);if !ok||len(printCall.Args)!=2{t.Fatal("actual observer print")}
    label,ok:=ast.Unparen(printCall.Args[0]).(*ast.BasicLit)
    observerPrint,po:=ast.Unparen(printCall.Fun).(*ast.Ident)
    compare,co:=ast.Unparen(printCall.Args[1]).(*ast.BinaryExpr)
    if !ok||!po||!co||label.Value!="\"caught\""||observerPrint.Name!="println"{t.Fatal("actual observer source roles")}
    recoverCall,ro:=ast.Unparen(compare.X).(*ast.CallExpr)
    nilID,no:=ast.Unparen(compare.Y).(*ast.Ident)
    if !ro||!no||nilID.Name!="nil"{t.Fatal("actual observer recover/nil")}
    recoverID,ok:=ast.Unparen(recoverCall.Fun).(*ast.Ident)
    if !ok||recoverID.Name!="recover"{t.Fatal("actual observer recover builtin")}
    var callback *ast.Ident
    for at,op:=range plan.formals.calls{
     call:=typedIRRecoverSourceCall(p,at.owner,op,false)
     if call==nil{t.Fatal("actual helper callback call")}
     id,ok:=ast.Unparen(call.Fun).(*ast.Ident)
     formal,known:=plan.formals.owners[at.owner]
     if !ok||!known||formal.variable==nil||pkg.Info.Uses[id]!=formal.variable||id.Name!="work"||callback!=nil{t.Fatal("actual helper callback lexical binding")}
     callback=id
    }
    var capturedPrint *ast.Ident
    for _,captured:=range plan.formals.captured{
     ast.Inspect(captured.target.Body,func(node ast.Node)bool{
      if _,nested:=node.(*ast.FuncLit);nested{return false}
      x,ok:=node.(*ast.CallExpr);if !ok{return true}
      id,ok:=ast.Unparen(x.Fun).(*ast.Ident)
      if ok&&pkg.Info.Uses[id]==types.Universe.Lookup("print") {
       if capturedPrint!=nil||id.Name!="print"{t.Fatal("actual unique captured print")}
       capturedPrint=id
      }
      return true
     })
    }
    if callback==nil||capturedPrint==nil{t.Fatal("actual helper/captured current identities")}
    refuse:=func(){
     t.Helper()
     if verifyTypedIR(p)!=nil{t.Fatal("copied lexical mutation changed ordinary physical validity")}
     if plan.formals.current(p,q)||plan.transparent.current(p,q)||prepareTypedIRRecover(p,q)!=nil{t.Fatal("same-span stale lexical binding admitted")}
    }
    restore:=func(){
     t.Helper()
     if verifyTypedIR(p)!=nil||!plan.formals.current(p,q)||!plan.transparent.current(p,q)||prepareTypedIRRecover(p,q)==nil{t.Fatal("restored exact lexical binding refused")}
    }
    originalLabel:=label.Value;label.Value="\"missed\"";refuse();label.Value=originalLabel;restore()
    restoreLabel:=typedIRRecoverMixedCloneLiteral(t,pkg,&printCall.Args[0])
    if typedIRRecoverCurrentScalarConstant(p,pkg,printCall.Args[0]){t.Fatal("borrowed observer label acquired original constant proof")}
    refuse();restoreLabel();restore()
    t.Log("EXACT_CENTRAL_MIXED_ORIGINAL_OBSERVER_LABEL_RESTORED")
    for _,copy:=range []struct{id *ast.Ident;name string}{
     {capturedPrint,"panic"},{callback,"main"},{observerPrint,"recover"},{recoverID,"println"},{nilID,"bad"},
    }{
     before:=copy.id.Name
     if len(before)!=len(copy.name){t.Fatal("different copied source span")}
     copy.id.Name=copy.name;refuse();copy.id.Name=before;restore()
    }
    t.Log("EXACT_CENTRAL_MIXED_OBSERVER_AND_CALLBACK_LEXICAL_RESTORED")
   }
   if c.name=="held-out-constant-observer-owner"&&layout=="default"{
    pkg:=p.SourcePackage(owner.Package)
    var helper,observer *IRFunction
    for at:=range plan.formals.calls{if helper!=nil&&helper!=at.owner{t.Fatal("different actual callback owner")};helper=at.owner}
    for _,literal:=range plan.literals{observer=literal.target}
    if pkg==nil||helper==nil||helper.Decl==nil||observer==nil||observer.Body==nil||len(observer.Body.List)!=1{t.Fatal("actual original role source owners")}
    callback:=helper.Decl.Type.Params.List[0].Names[0]
    if callback.Name!="work"{t.Fatal("actual helper source declaration")}
    var observerLiteral *ast.FuncLit
    ast.Inspect(helper.Body,func(n ast.Node)bool{if lit,ok:=n.(*ast.FuncLit);ok{if lit.Body==observer.Body{if observerLiteral!=nil{t.Fatal("duplicate live observer literal")};observerLiteral=lit};return false};return true})
    if observerLiteral==nil||observerLiteral.Type==nil||observerLiteral.Type.Params==nil||len(observerLiteral.Type.Params.List)!=0{t.Fatal("actual observer source signature")}
    statement,ok:=observer.Body.List[0].(*ast.ExprStmt);if !ok{t.Fatal("actual original observer statement")}
    call,ok:=ast.Unparen(statement.X).(*ast.CallExpr);if !ok||len(call.Args)!=2{t.Fatal("actual original observer call")}
    label,ok:=ast.Unparen(call.Args[0]).(*ast.Ident)
    if !ok||label.Name!="label"||!typedIRRecoverOriginalConstantDependencies(p,pkg,label){t.Fatal("actual named observer source dependency")}
    var stem *ast.BasicLit
    var iotaUse *ast.Ident
    for _,file:=range pkg.Files{
     ast.Inspect(file,func(n ast.Node)bool{
      if lit,ok:=n.(*ast.BasicLit);ok&&lit.Kind==token.STRING&&lit.Value=="\"caught\""{if stem!=nil{t.Fatal("duplicate actual stem")};stem=lit}
      if id,ok:=n.(*ast.Ident);ok&&id.Name=="iota"&&pkg.Info.Uses[id]==types.Universe.Lookup("iota"){if iotaUse!=nil{t.Fatal("duplicate actual iota")};iotaUse=id}
      return true
     })
    }
    if stem==nil||iotaUse==nil{t.Fatal("actual transitive constant and inherited iota declarations")}
    refuse:=func(){t.Helper();if verifyTypedIR(p)!=nil||plan.formals.current(p,q)||plan.transparent.current(p,q)||prepareTypedIRRecover(p,q)!=nil{t.Fatal("copied original declaration admitted")}}
    restore:=func(){t.Helper();if verifyTypedIR(p)!=nil||!plan.formals.current(p,q)||!plan.transparent.current(p,q)||prepareTypedIRRecover(p,q)==nil{t.Fatal("exact original declaration refused after inverse")}}
    callback.Name="skip"
    if typedIRRecoverCurrentSourceRole(p,pkg,helper.Decl.Type){t.Fatal("copied callback parameter declaration")}
    refuse();callback.Name="work";restore()
    params:=observerLiteral.Type.Params
    before:=params.List
    params.List=[]*ast.Field{{Type:&ast.Ident{Name:"int",NamePos:params.Opening+1}}}
    if typedIRRecoverCurrentSourceRole(p,pkg,observerLiteral.Type){t.Fatal("copied observer signature")}
    refuse();params.List=before;restore()
    stem.Value="\"missed\""
    if typedIRRecoverOriginalConstantDependencies(p,pkg,label){t.Fatal("copied transitive named constant declaration")}
    refuse();stem.Value="\"caught\"";restore()
    iotaUse.Name="zero"
    if typedIRRecoverOriginalConstantDependencies(p,pkg,label){t.Fatal("copied inherited iota declaration")}
    refuse();iotaUse.Name="iota";restore()
    currentType:=helper.Decl.Type;borrowedType:=*currentType;helper.Decl.Type=&borrowedType
    if typedIRRecoverCurrentSourceRole(p,pkg,helper.Decl.Type){t.Fatal("borrowed same-source signature pointer")}
    refuse();helper.Decl.Type=currentType;restore()
    t.Log("EXACT_CENTRAL_MIXED_ORIGINAL_ROLE_DECLARATIONS_AND_CONSTANT_DEPENDENCIES_RESTORED")
   }
   if c.name=="mixed-shadowed-owner-print"&&layout=="default"{
    var ordinary *typedIRRecoverMixedAssignedReceipt
    for _,r:=range plan.formals.mixedAssigned{ordinary=r}
    if ordinary==nil||ordinary.assignment==nil||ordinary.print==nil||len(ordinary.assignment.Lhs)!=1||len(ordinary.print.Args)!=1{t.Fatal("actual shadowed assignment/print")}
    definition,ok:=ast.Unparen(ordinary.assignment.Lhs[0]).(*ast.Ident)
    shadowUse,useOK:=ast.Unparen(ordinary.print.Args[0]).(*ast.Ident)
    pkg:=p.SourcePackage(owner.Package)
    if !ok||!useOK||pkg==nil||pkg.Info==nil||definition==nil||shadowUse==nil{t.Fatal("actual shadow binding")}
    shadow,ok:=pkg.Info.Defs[definition].(*types.Var)
    if !ok||shadow==nil||definition.Name!="read"||shadowUse.Name!=definition.Name||pkg.Info.Uses[shadowUse]!=shadow{t.Fatal("actual distinct checked local shadow")}
    delete(pkg.Info.Uses,shadowUse)
    formalOK,transparentOK:=plan.formals.current(p,q),plan.transparent.current(p,q)
    fresh:=prepareTypedIRRecover(p,q)
    pkg.Info.Uses[shadowUse]=shadow
    if formalOK||transparentOK||fresh!=nil{t.Fatal("missing checked shadow use admitted")}
    if !plan.formals.current(p,q)||!plan.transparent.current(p,q){t.Fatal("restored checked shadow use refused")}
    var typedNilShadow *types.Var
    pkg.Info.Uses[shadowUse]=typedNilShadow
    formalOK,transparentOK=plan.formals.current(p,q),plan.transparent.current(p,q)
    fresh=prepareTypedIRRecover(p,q)
    pkg.Info.Uses[shadowUse]=shadow
    if formalOK||transparentOK||fresh!=nil{t.Fatal("typed-nil checked shadow use admitted")}
    if !plan.formals.current(p,q)||!plan.transparent.current(p,q){t.Fatal("restored typed-nil shadow use refused")}
    var literal *ast.BasicLit;count:=0
    ast.Inspect(owner.Body,func(node ast.Node)bool{
     if _,nested:=node.(*ast.FuncLit);nested{return false}
     if x,yes:=node.(*ast.BasicLit);yes&&x.Kind==token.INT&&x.Value=="1"{literal=x;count++}
     return true
    })
    if count!=1||literal==nil||pkg.Info.Types[literal].Value==nil{t.Fatal("actual owner integer print literal")}
    previous:=literal.Value;literal.Value="2"
    formalOK,transparentOK=plan.formals.current(p,q),plan.transparent.current(p,q)
    fresh=prepareTypedIRRecover(p,q)
    literal.Value=previous
    if formalOK||transparentOK||fresh!=nil{t.Fatal("same-width stale checked/physical print literal admitted")}
    if !plan.formals.current(p,q)||!plan.transparent.current(p,q)||verifyTypedIR(p)!=nil{t.Fatal("restored owner lexical print refused")}
    t.Log("EXACT_CENTRAL_MIXED_SHADOW_AND_LEXICAL_PRINT_RESTORED")
    ownerSlot:=typedIRRecoverMixedLiteralArgument(t,owner.Body,literal)
    restoreOwner:=typedIRRecoverMixedCloneLiteral(t,pkg,ownerSlot)
    if typedIRRecoverCurrentScalarConstant(p,pkg,*ownerSlot)||verifyTypedIR(p)!=nil||plan.formals.current(p,q)||plan.transparent.current(p,q)||prepareTypedIRRecover(p,q)!=nil{t.Fatal("borrowed standalone print literal admitted")}
    restoreOwner()
    if verifyTypedIR(p)!=nil||!plan.formals.current(p,q)||!plan.transparent.current(p,q)||prepareTypedIRRecover(p,q)==nil{t.Fatal("actual standalone print original source inverse failed")}
    t.Log("EXACT_CENTRAL_MIXED_ORIGINAL_OWNER_PRINT_RESTORED")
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
 if count!=10{t.Fatal("different complete mixed parity fixture roster",count)}
}
