package compiler

import (
 "os"
 "strings"
 "testing"
)

// Exact separately measured shared source, not an application grant.
// Product evidence still requires actual current ordinary native/Go-free D/R.
const typedIRIdentityPathMethodSource=`package main

type Counter struct {
	value int
	next *Counter
}

func (c *Counter) bump() int {
	c.value++
	return c.value
}

func (c *Counter) read() int {
	if c == nil {
		return -1
	}
	return c.value
}

func (c Counter) copyRead() int {
	return c.value
}

func step(c *Counter) int {
	return c.next.bump()
}

func relay(f func() int) int {
	return f()
}

func main() {
	p := &Counter{value: 4}
	q := &Counter{value: 7}
	p.next = q
	a := p.bump()
	b := step(p)
	c := p.read()
	var none *Counter
	d := none.read()
	old := p
	saved := p.bump
	p = q
	e := relay(saved)
	z := q.copyRead()
	original, current := old.value, p.value
	println(a, b, c, d, e, z, original, current)
	println(repeated(3), repeatedNil(3), repeatedRetained(3))
}

func repeated(n int) int {
	p := &Counter{value: 4}
	q := &Counter{value: 7}
	p.next = q
	total := 0
	for i := 0; i < n; i++ {
		total += step(p)
	}
	return total
}

func repeatedNil(n int) int {
	var none *Counter
	total := 0
	for i := 0; i < n; i++ {
		total += none.read()
	}
	return total
}

func repeatedRetained(n int) int {
	p := &Counter{value: 4}
	q := &Counter{value: 7}
	old := p
	saved := p.bump
	p = q
	total := 0
	for i := 0; i < n; i++ {
		total += saved()
	}
	return total + old.value + p.value
}
`
const typedIRIdentityPathMethodTape="5 8 5 -1 6 8 6 8\n27 -3 32\n"

// Independent nested typed field/array path and live array-window identity.
// The current ordinary baseline must admit this exact source before product.
const typedIRIdentityPathNestedSource=`package main

type Box struct {
 slots [4]int
 keep int
}
type Outer struct {
 box Box
 marker int
}
func main() {
 p:=&Outer{box:Box{slots:[4]int{10,20,30,40},keep:99},marker:7}
 a:=&p.box.slots[2]
 b:=&p.box.slots[2]
 c:=&p.box.slots[1]
 *a=31
 println(a==b,a==c,*b,p.box.keep,p.marker)
 view:=p.box.slots[1:3]
 partial:=(*[2]int)(view)
 full:=(*[4]int)(p.box.slots[:])
 println(&partial[1]==a,full==&p.box.slots,len(view),cap(view))
 partial[0]=21
 view[1]=32
 println(*c,*a,p.box.slots[1],p.box.slots[2])
 old:=p
 p=&Outer{}
 *a=33
 println(old.box.slots[2],p.box.slots[2],a==&old.box.slots[2],a==&p.box.slots[2])
 copied:=old.box
 copied.slots[2]=90
 println(copied.slots[2],*a,old.box.keep)
}
`
const typedIRIdentityPathNestedTape=`true false 31 99 7
true true 2 3
21 32 21 32
33 0 true false
90 33 99
`

func typedIRIdentityPathTestEmitter(t *testing.T,p *IRProgram,q *typedIRInterfacePlanner)irRustEmitter{
 t.Helper()
 e:=irRustEmitter{p:p,interfaces:q}
 e.immediateSliceReads=newTypedIRImmediateSliceReadPlan(e)
 e.immediateFieldReads=newTypedIRImmediateFieldReadPlan(e)
 e.immediateFieldStores=newTypedIRImmediateFieldStorePlan(e)
 e.identityPaths=newTypedIRIdentityPathPlan(e)
 e.plainScalarEnabled=typedIRPlainScalarCommand(e)
 e.plainScalarBoolTemps=prepareTypedIRPlainScalarBoolTemps(e)
 return e
}

func TestTypedIRIdentityPathRuntimeDerivations(t *testing.T){
 direct,ok:=typedIRImmediateSliceReadRuntime(genericMemoryRuntime);if !ok{t.Fatal("missing current direct predecessor")}
 ranged,ok:=typedIRImmediateSliceRangeReadRuntime(direct);if !ok{t.Fatal("missing current range predecessor")}
 seen:=map[string]bool{}
 for _,base:=range []string{genericMemoryRuntime,direct,ranged}{
  field,ok:=typedIRImmediateFieldReadRuntime(base);if !ok{t.Fatal("missing current field predecessor")}
  store,ok:=typedIRImmediateFieldStoreRuntime(base);if !ok{t.Fatal("missing current Store predecessor")}
  both,ok:=typedIRImmediateFieldStoreRuntime(field);if !ok{t.Fatal("missing current field/Store predecessor")}
  for _,before:=range []string{base,field,store,both}{
   key:=typedIRManualDigest([]byte(before))
   after,ok:=typedIRIdentityPathRuntime(before)
   if !ok||seen[key]||len(after)!=len(before)+2429||
    typedIRManualDigest([]byte(before[1053:2307]))!="dd691cd3f46bf93bd8317066659d68b3d5c825d23724fdf7c2d30dab3724f0be"||
    typedIRManualDigest([]byte(after[1053:4736]))!="90f156dd037d6999fd9d52c3ebe95d0310ef43418ce809938ae2e7af5b4adc53"||
    before[:1053]!=after[:1053]||before[2307:]!=after[4736:]{t.Fatal("different exact one-block Identity derivation")}
   if _,ok:=typedIRIdentityPathRuntime(before+"\n");ok{t.Fatal("modified old asset admitted")}
   if _,ok:=typedIRIdentityPathRuntime(after);ok{t.Fatal("double Identity derivation admitted")}
   seen[key]=true
  }
 }
 if len(seen)!=12{t.Fatal("different protected Identity predecessor roster")}
}

func TestTypedIRIdentityPathOrdinarySourceScope(t *testing.T){
 for _,row:=range []struct{name,source,wantSHA string;active bool}{
  {"measured-shallow",typedIRIdentityPathMethodSource,"93fe7dd13ecb9bc96624eda27d5ddb5eb9b77ee86498b363c62e838a39a4a816",true},
  {"nested-array-window",typedIRIdentityPathNestedSource,"bbca6cf30267dc169171cf37f7a39e3e709f97ec155b9467be231e9cab972c10",true},
  {"no-identity-field-demand",`package main
func main(){x:=7;println(x)}
`,"5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523",false},
  {"index-only",typedIRImmediateSliceReadFixture,"375ad39fc1059fea7076ba17b669177f4b64c0b7c032e718cf86a11d00eb098f",false},
  {"already-elided-pointer-store",`package main
type N struct{Next *N}
func put(a,b *N){a.Next=b}
func main(){put(&N{},&N{});println(1)}
`,"42366c0c59579eb94971b14eff0b958c1e9bf41855b99c782b0562e39e81a2e3",false},
  {"already-elided-pointer-read",`package main
type N struct{Next *N}
func get(a *N)*N{return a.Next}
func main(){println(get(&N{})==nil)}
`,"2c712e64a4d58f2cd38e69ba3466bb80bd92bde65593bb0acc88c805d4afb681",false},
 }{t.Run(row.name,func(t *testing.T){
  p:=typedIRStringIndexTestProgram(t,row.source)
  q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
  if err!=nil||q==nil{t.Fatal("actual ordinary Identity source",err)}
  e:=typedIRIdentityPathTestEmitter(t,p,q)
  if e.identityPaths==nil{t.Fatal("missing exact ordinary Identity asset profile")}
  old:=p.pureSDKDiagnostic;p.pureSDKDiagnostic=&typedIRPureSDKDiagnosticSource{}
  if newTypedIRIdentityPathPlan(e)!=nil{p.pureSDKDiagnostic=old;t.Fatal("selected SDK source Identity asset admitted")}
  p.pureSDKDiagnostic=old
  g:=q.familyBindings.Graph;previous:=g.constantEarlyReturnProgram;g.constantEarlyReturnProgram=nil
  if newTypedIRIdentityPathPlan(e)!=nil{g.constantEarlyReturnProgram=previous;t.Fatal("missing actual checked graph admitted")}
  g.constantEarlyReturnProgram=previous
  if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary Identity source emission",err)}
  runtime:=p.Compiler.files["src/go_memory.rs"]
  if typedIRManualDigest(runtime)!=row.wantSHA||
   strings.Contains(string(runtime),"enum IdentityPath {")!=row.active{t.Fatal("different exact actual demand-selected Identity asset",row.name)}
  if !row.active&&row.name=="already-elided-pointer-store"&&
   len(typedIRImmediateFieldStoreRow.FindAllIndex(p.Compiler.files["src/go/main.rs"],-1))!=1{t.Fatal("missing actual old direct Store")}
  if !row.active&&row.name=="already-elided-pointer-read"&&
   len(typedIRImmediateFieldReadRow.FindAllIndex(p.Compiler.files["src/go/main.rs"],-1))!=1{t.Fatal("missing actual old direct field read")}
 })}
 // An actual checked early-return reduction in a sibling must keep the
 // old runtime even when a genuine projected scalar field remains.
 reduced:=typedIRStringIndexTestProgram(t,`package main
 type N struct{Count int}
 func dormant(){if true{return};println(77)}
 func get(p *N)int{return p.Count}
 func main(){dormant();println(get(&N{}))}
 `)
 rq,_,err:=typedIRErrorsJoinPrepareOrdinary(reduced)
 if err!=nil||rq==nil{t.Fatal("actual reduced sibling source",err)}
 actualReduction:=false
 for _,x:=range rq.familyBindings.Graph.instances{if x!=nil&&x.constantEarlyReturn!=nil{actualReduction=true}}
 if !actualReduction||typedIRIdentityPathTestEmitter(t,reduced,rq).identityPaths!=nil{t.Fatal("actual reduced sibling Identity asset admitted")}
 if err=emitTypedIR(reduced,rq);err!=nil||string(reduced.Compiler.files["src/go_memory.rs"])!=genericMemoryRuntime{t.Fatal("different actual reduced sibling old asset",err)}
}

// The optional source map cannot choose a different runtime or body.
// Actual two activated shapes and a no-demand source must have exact inverse.
func TestTypedIRIdentityPathMappedOrdinaryInverse(t *testing.T){
 for _,row:=range []struct{name,source,wantSHA string}{
  {"measured-shallow",typedIRIdentityPathMethodSource,"93fe7dd13ecb9bc96624eda27d5ddb5eb9b77ee86498b363c62e838a39a4a816"},
  {"nested-array-window",typedIRIdentityPathNestedSource,"bbca6cf30267dc169171cf37f7a39e3e709f97ec155b9467be231e9cab972c10"},
  {"no-demand",`package main
func main(){x:=7;println(x)}
`,"5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523"},
 }{t.Run(row.name,func(t *testing.T){
  emit:=func(mapped bool)map[string][]byte{
   p:=typedIRStringIndexTestProgram(t,row.source)
   q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
   if err!=nil||q==nil{t.Fatal("actual ordinary Identity map source",err)}
   if mapped{
    capture,err:=newTypedIRRustSourceMapCapture(p,q.familyBindings)
    if err!=nil{t.Fatal(err)}
    if err=emitTypedIR(p,q,capture);err!=nil{t.Fatal(err)}
   }else if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
   return p.Compiler.files
  }
  plain,mapped:=emit(false),emit(true)
  raw,ok:=mapped[typedIRRustSourceMapPath]
  if !ok||len(raw)==0||len(mapped)!=len(plain)+1||
   plain[typedIRRustSourceMapPath]!=nil{t.Fatal("different optional Identity source-map outputs")}
  for path,body:=range plain{
   if string(mapped[path])!=string(body){t.Fatal("ordinary Identity output changed with map",path)}
  }
  if typedIRManualDigest(plain["src/go_memory.rs"])!=row.wantSHA{t.Fatal("different exact Identity map asset")}
  m,err:=typedIRRustSourceMapDecode(raw)
  if err!=nil||m.Scope!="emitted"||len(m.Ownership.Files)!=len(plain){t.Fatal("different actual Identity source-map receipt",err)}
  seen:=false
  for _,owner:=range m.Ownership.Files{
   if owner.Path=="src/go_memory.rs"{seen=owner.SHA256==row.wantSHA}
  }
  if !seen{t.Fatal("missing final exact memory runtime ownership in actual map")}
 })}
}

// Two genuine ordinary optimization demands in one program. The byte
// region transaction takes priority at preparation, not after a helper
// or asset has already been emitted. Identity may not select a conflicting
// predecessor even while the actual region plan is still unused.
func TestTypedIRIdentityPathRegionPriorityMappedInverse(t *testing.T){
 t.Setenv("CGO_ENABLED","0")
 typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST")=="1")
 const anchor="func main(){a:="
 if strings.Count(typedIRByteRegionA,anchor)!=1{t.Fatal("different actual region source control")}
 source:=strings.Replace(typedIRByteRegionA,anchor,"type Cell struct{ Count int }\nfunc main(){p:=&Cell{Count:7};println(p.Count);a:=",1)
 prepare:=func()(*IRProgram,*typedIRInterfacePlanner){
  return typedIRByteRegionProgram(t,source,"")
 }
 probe,pq:=prepare()
 // Counterfactual same ordinary renderer before Region preparation.
 // This is not emitted or run; retain the actual residual scalar row.
 old:=typedIRByteRegionProductOrdinaryEmitter(probe,pq)
 old.identityPaths=newTypedIRIdentityPathPlan(old)
 if old.identityPaths==nil{t.Fatal("missing independent ordinary Identity profile")}
 main:=probe.Function(probe.Entry)
 if main==nil{t.Fatal("missing actual ordinary main")}
 raw,err:=old.function(main)
 if err!=nil||len(raw)==0||len(old.identityPaths.rows)!=1{
  t.Fatal("missing genuine conflicting residual Identity demand",err)
 }
 e:=typedIRByteRegionProductOrdinaryEmitter(probe,pq)
 e.byteRegion=prepareTypedIRByteRegionEmission(e)
 if e.byteRegion==nil||e.byteRegion.used||newTypedIRIdentityPathPlan(e)!=nil{
  t.Fatal("prepared genuine Region did not exclusively own transaction")
 }
 // A fresh normal and a fresh mapped graph both emit through the
 // actual dispatcher and exact Region runtime extension, no Identity.
 plain,pq:=prepare()
 if err=emitTypedIR(plain,pq);err!=nil{t.Fatal("actual plain mixed demand",err)}
 mapped,mq:=prepare()
 capture,err:=newTypedIRRustSourceMapCapture(mapped,mq.familyBindings)
 if err!=nil{t.Fatal(err)}
 if err=emitTypedIR(mapped,mq,capture);err!=nil{t.Fatal("actual mapped mixed demand",err)}
 a,b:=plain.Compiler.files,mapped.Compiler.files
 if len(b)!=len(a)+1||len(b[typedIRRustSourceMapPath])==0||a[typedIRRustSourceMapPath]!=nil{t.Fatal("different mixed optional map roster")}
 for path,body:=range a{if string(b[path])!=string(body){t.Fatal("mixed optional source map changed ordinary bytes",path)}}
 if strings.Contains(string(a["src/go_memory.rs"]),"enum IdentityPath {")||
  !strings.Contains(string(a["src/go_memory.rs"]),e.byteRegion.helperName)||
  !strings.Contains(string(a["src/go/main.rs"]),"if let Some(checked_region_result)"){
  t.Fatal("mixed output did not retain exact Region priority")
 }
 matches:=0
 for _,next:=range e.byteRegion.predecessors{if string(a["src/go_memory.rs"])==next+e.byteRegion.helper{matches++}}
 if matches!=1{t.Fatal("different actual mixed Region runtime extension")}
 m,err:=typedIRRustSourceMapDecode(b[typedIRRustSourceMapPath])
 if err!=nil||m.Scope!="emitted"||len(m.Ownership.Files)!=len(a){t.Fatal("different actual mixed map ownership",err)}
 found:=false
 for _,owner:=range m.Ownership.Files{
  if owner.Path=="src/go_memory.rs"{found=owner.SHA256==typedIRManualDigest(a[owner.Path])}
 }
 if !found{t.Fatal("missing actual Region-priority runtime ownership digest")}
}

// Actual same ordinary function has a readonly by-value pointer carrier
// and a surviving addressable scalar Field projection. The independent
// pointer optimization changes only how the original receiver is sampled;
// the Identity proof must observe the actual final projected row.
func TestTypedIRIdentityPathReadonlyPointerCoexistence(t *testing.T){
 const source=`package main
type N struct{ Count int }
func get(p *N)int{return p.Count}
func main(){p:=&N{Count:9};println(get(p))}
`
 p,q,e,carrier:=typedIRReadonlyPointerTestPlan(t,source)
 if carrier==nil{t.Fatal("missing actual readonly carrier transaction")}
 var fn *IRFunction
 for _,f:=range p.Functions{if f.Decl!=nil&&f.Decl.Name.Name=="get"{if fn!=nil{t.Fatal("multiple actual get bodies")};fn=f}}
 if fn==nil||len(fn.Params)!=1{t.Fatal("missing actual readonly get")}
 e.readonlyPointerFormals=carrier
 e.byteRegion=prepareTypedIRByteRegionEmission(e)
 if e.byteRegion!=nil{t.Fatal("unrelated Region transaction in actual pointer source")}
 e.identityPaths=newTypedIRIdentityPathPlan(e)
 if e.identityPaths==nil{t.Fatal("missing actual independent Identity plan")}
 slot:=e;slot.fn=fn
 formal:=carrier.formal(slot,fn.Params[0])
 if formal==nil||len(formal.samples)!=1{t.Fatal("different actual pointer carrier sample census")}
 body,err:=e.function(fn)
 if err!=nil||len(e.identityPaths.rows)!=1{t.Fatal("missing actual residual scalar field after carrier sample",err)}
 name:=slot.local(fn.Params[0]);shadow:="let mut "+name+" = "+name+";\n"
 if strings.Count(body,shadow)!=1{t.Fatal("missing actual readonly carrier prologue")}
 for _,sample:=range formal.samples{
  if strings.Count(body,slot.value(sample.load.Results[0])+" = "+name+".clone();\n")!=1{t.Fatal("missing actual readonly carrier sample")}
 }
 if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary combined source emission",err)}
 plain:=p.Compiler.files
 if strings.Count(string(plain["src/go/main.rs"]),body)!=1||
  typedIRManualDigest(plain["src/go_memory.rs"])!="bbca6cf30267dc169171cf37f7a39e3e709f97ec155b9467be231e9cab972c10"{
  t.Fatal("different actual combined source or exact Identity asset")
 }
 mp,mq,_,_:=typedIRReadonlyPointerTestPlan(t,source)
 capture,err:=newTypedIRRustSourceMapCapture(mp,mq.familyBindings)
 if err!=nil{t.Fatal(err)}
 if err=emitTypedIR(mp,mq,capture);err!=nil{t.Fatal("actual mapped combined source emission",err)}
 mapped:=mp.Compiler.files
 if len(mapped)!=len(plain)+1||len(mapped[typedIRRustSourceMapPath])==0||plain[typedIRRustSourceMapPath]!=nil{t.Fatal("different combined mapped roster")}
 for path,raw:=range plain{if string(mapped[path])!=string(raw){t.Fatal("combined optional source map changed ordinary bytes",path)}}
}

func TestTypedIRIdentityPathPhysicalReceiptRefusals(t *testing.T){
 const source=`package main
type P struct{A,B int}
func main(){p:=&P{A:5,B:6};println(p.A,p.B)}
`
 p:=typedIRStringIndexTestProgram(t,source)
 q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil{t.Fatal("actual checked Identity source",err)}
 if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual complete ordinary emission",err)}
 full:=p.Compiler.files
 e:=typedIRIdentityPathTestEmitter(t,p,q);plan:=e.identityPaths
 if plan==nil{t.Fatal("missing actual ordinary source plan")}
 // Independently retain receipts from the exact actual rendered functions
 // and join their real ranges to the already emitted full source file.
 for _,f:=range p.Functions{
  raw,err:=e.function(f);if err!=nil{t.Fatal("actual ordinary body",err)}
  path:="src/go/"+strings.TrimSuffix(p.Files[f.File].Path,".go")+".rs"
  before:=string(full[path])
  start:=strings.Index(before,raw)
  if start<0||strings.Count(before,raw)!=1{t.Fatal("missing actual complete source body")}
  if err=plan.recordBody(f,path,start,raw);err!=nil{t.Fatal("actual body receipt",err)}
 }
 if len(plan.rows)!=2{t.Fatal("different actual two residual scalar field demands",len(plan.rows))}
 copyOut:=func()map[string][]byte{
  out:=map[string][]byte{};for k,v:=range full{out[k]=append([]byte(nil),v...)}
  out["src/go_memory.rs"]=[]byte(genericMemoryRuntime)
  return out
 }
 good:=copyOut()
 if err=plan.finish(e,good);err!=nil||string(good["src/go_memory.rs"])!=string(full["src/go_memory.rs"]){t.Fatal("actual full physical receipt rejoin",err)}
 var row *typedIRIdentityPathRow
 for _,r:=range plan.rows{if r.chain[0].place.Kind==IRPlaceField&&r.chain[0].place.Field[0]==0{row=r}}
 if row==nil{t.Fatal("missing actual first same-type field receipt")}
 f:=row.site.f;id:=row.instruction.Places[0]
 place:=&f.Places[id];original:=*place
 changed:=original;changed.Field=append([]int(nil),original.Field...);changed.Field[0]=1;*place=changed
 ordinary:=verifyTypedIR(p);bad:=plan.finish(e,copyOut());*place=original
 if ordinary!=nil||bad==nil||verifyTypedIR(p)!=nil||plan.finish(e,copyOut())!=nil{t.Fatal("copied same-type field not rejected or restored",ordinary,bad)}
 altered:=copyOut();body:=plan.bodies[f];at:=body.start+row.start
 altered[body.path][at]^=1
 if plan.finish(e,altered)==nil||plan.finish(e,copyOut())!=nil{t.Fatal("changed exact final physical row not refused/restored")}
 wrong:=copyOut();wrong["src/go_memory.rs"]=append(wrong["src/go_memory.rs"],'\n')
 if plan.finish(e,wrong)==nil||plan.finish(e,copyOut())!=nil{t.Fatal("different old Identity predecessor not refused/restored")}
}

func TestTypedIRIdentityPathOrdinaryNestedParity(t *testing.T){
 typedIRNumericProductionParityExactSourceFirst(t,"example.invalid/ordinary-identity-inline-measured-method",
  func(*testing.T)string{return typedIRIdentityPathMethodSource},"",typedIRIdentityPathMethodTape)
 typedIRNumericProductionParityExactSourceFirst(t,"example.invalid/ordinary-identity-inline-nested-window",
  func(*testing.T)string{return typedIRIdentityPathNestedSource},"",typedIRIdentityPathNestedTape)
}

// This unchanged authored source was independently measured on the exact
// ordinary e903/a144315 compiler pair. The map implements key equality,
// not a claim that the generated map uses a hash table.
const typedIRIdentityPathPointerKeySource=`package main
type Box struct{ slots [4]int; keep int }
type Outer struct{ box Box }
func main() {
 p:=&Outer{box:Box{slots:[4]int{10,20,30,40},keep:9}}
 q:=&Outer{box:Box{slots:[4]int{10,20,30,40},keep:9}}
 a:=&p.box.slots[2]
 first:=(*[3]int)(p.box.slots[1:4])
 view:=first[1:3]
 second:=(*[2]int)(view)
 b:=&second[0]
 c:=&p.box.slots[1]
 d:=&q.box.slots[2]
 m:=make(map[*int]int)
 m[a]=17
 println(a==b,a==c,a==d,m[b],m[c],m[d],len(m))
 m[b]=23
 m[c]=41
 m[d]=57
 println(m[a],m[c],m[d],len(m))
 delete(m,b)
 v,ok:=m[a]
 println(ok,v,m[c],m[d],len(m))
 println(p.box.keep)
}
`
const typedIRIdentityPathPointerKeyTape=`true false false 17 0 0 1
23 41 57 3
false 0 41 57 2
9
`

func TestTypedIRIdentityPathOrdinaryPointerKeyParity(t *testing.T){
 typedIRNumericProductionParityExactSourceFirst(t,"example.invalid/ordinary-identity-inline-pointer-key",
  func(*testing.T)string{return typedIRIdentityPathPointerKeySource},"",typedIRIdentityPathPointerKeyTape)
 // Also ensure the actual ordinary source selects the derived runtime:
 // equality parity alone must not pass through an inactive old asset.
 p:=typedIRStringIndexTestProgram(t,typedIRIdentityPathPointerKeySource)
 q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil{t.Fatal("actual ordinary pointer-key source",err)}
 if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary pointer-key emission",err)}
 runtime:=p.Compiler.files["src/go_memory.rs"]
 if typedIRManualDigest(runtime)!="bbca6cf30267dc169171cf37f7a39e3e709f97ec155b9467be231e9cab972c10"||
  !strings.Contains(string(runtime),"enum IdentityPath {"){t.Fatal("actual pointer-key source did not select exact Identity runtime")}
}


// The prior V5 source-selected runtime is not a fresh predecessor. The
// exact inverse removes only the two new short-path branches; longer
// path fallback, checked Window normalization, Eq/Hash and Step stay exact.
func TestTypedIRIdentityPathShortSharedProofSpecificRefusals(t *testing.T){
 const merge=`                match steps {
                    [first, _] => return Self::Shared(Rc::new([first.clone(), merged])),
                    [first, second, _] => return Self::Shared(Rc::new([first.clone(), second.clone(), merged])),
                    _ => {}
                }
`
 const appendShort=`            match steps {
                [first] => return Self::Shared(Rc::new([first.clone(), step])),
                [first, second] => return Self::Shared(Rc::new([first.clone(), second.clone(), step])),
                _ => {}
            }
`
 prior:=map[string]string{
  "375ad39fc1059fea7076ba17b669177f4b64c0b7c032e718cf86a11d00eb098f":"af7946723948cd02d1c4993282b2dbb373045b5407ff370b17943f75fc0abcec", // direct
  "cfd74297e7117220c3ee2141bf98e6a69381eacae9b98de3b983c8bef6a35322":"f77376c3e1b370b95d931e47891e7e9501f237ce01dd15ab2f6bcc239478bc18", // direct+field
  "209316fc2186b4799cbba089821f2802368d069fe1682df19f8ae618e67457e3":"08ab40c6c1181289ad41cf324426d3a2151544ba364ba46b4d8c349d5ac02fc3", // direct+field+store
  "c169614665a3780234fa337e1d16b24c201943ba8da8ee5c71b2435a83c21356":"54b39e2c8da4b0a878b3b0853253756cae6259408f3030219e41ef0d26f70b57", // direct+store
  "0d8042aa61cf2f64632301854bef36851dc1b5e7db12ef0bfec7a55bfe1bea11":"6e8d3a7062639d49b5f3b54ad79e4090866ca7d0ef94f2112439938925161e57", // range
  "622c967312b0c9bcce006f24d877206c59720cee508aa8e73e33664cbe2d0e55":"397e70a36516e81a59cce1730479f01d8ee2c1cd4b24a0400c1ae37e08ea9d7e", // range+field
  "7d4531051f67dae6d9b7d4a20bca220f4d39c9f97cb275ca9cd9d83c3b4f8e4f":"efbeca119d3244826b818a910a3c32364e29cc63b5cdd69743728c749335a4ce", // range+field+store
  "7b91923bc8ccff9a3728f854e03c2b2b80406c84f8623b93048eee6a52b2883e":"b5b343eab05df2d97c4678cc87142a8c38d93d518b3b05af5702bc5b05fa6b3f", // range+store
  "5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523":"1613404501c05e63b321bcee37d5021eeae404f3d33f1ec639aec5d19829a170", // raw
  "2c712e64a4d58f2cd38e69ba3466bb80bd92bde65593bb0acc88c805d4afb681":"d7ed66382ac2d9b8c7c559fe16bf05b51061735ccbf72e645ccb8810ab985484", // raw+field
  "be1c7c2bc49d8604a409d366ad358df943175a12e508c5b3d1267818fe80b456":"c80ae641d151f0290ba09b1dcc75729fc19c5138ad7473920c34fa0750c6072b", // raw+field+store
  "42366c0c59579eb94971b14eff0b958c1e9bf41855b99c782b0562e39e81a2e3":"df0edabaced931f07fe0442d8e0a3e1865f3782bd8636d70b62e06626d7d0a5d", // raw+store
 }
 direct,ok:=typedIRImmediateSliceReadRuntime(genericMemoryRuntime);if !ok{t.Fatal("missing actual direct predecessor")}
 ranged,ok:=typedIRImmediateSliceRangeReadRuntime(direct);if !ok{t.Fatal("missing actual range predecessor")}
 for _,base:=range []string{genericMemoryRuntime,direct,ranged}{
  field,ok:=typedIRImmediateFieldReadRuntime(base);if !ok{t.Fatal("missing actual field predecessor")}
  store,ok:=typedIRImmediateFieldStoreRuntime(base);if !ok{t.Fatal("missing actual Store predecessor")}
  both,ok:=typedIRImmediateFieldStoreRuntime(field);if !ok{t.Fatal("missing actual combined predecessor")}
  for _,before:=range []string{base,field,store,both}{
   key:=typedIRManualDigest([]byte(before))
   want:=prior[key];if want==""{t.Fatal("different actual prior V5 predecessor")}
   delete(prior,key)
   after,ok:=typedIRIdentityPathRuntime(before)
   if !ok||strings.Count(after,merge)!=1||strings.Count(after,appendShort)!=1{t.Fatal("different exact two-branch short Shared runtime")}
   old:=strings.Replace(strings.Replace(after,merge,"",1),appendShort,"",1)
   if len(old)!=len(before)+1903||typedIRManualDigest([]byte(old))!=want||
    typedIRManualDigest([]byte(old[1053:4210]))!="63ca47377e0809c252799482db88a50273fbd79daac81fe5044d0369e65210fc"||
    old[:1053]!=before[:1053]||old[4210:]!=before[2307:]{t.Fatal("different exact prior V5 runtime inverse")}
   if got,ok:=typedIRIdentityPathRuntime(old);ok||got!=""{t.Fatal("prior V5 output accepted as fresh predecessor")}
   if strings.Count(before,"    Field(u32),\n")!=1{t.Fatal("missing exact trivial Step field")}
   changed:=strings.Replace(before,"    Field(u32),\n","    Field(u64),\n",1)
   if len(changed)!=len(before){t.Fatal("different same-size Step representation adverse")}
   if got,ok:=typedIRIdentityPathRuntime(changed);ok||got!=""{t.Fatal("different Step representation admitted")}
   if got,ok:=typedIRIdentityPathRuntime(before);!ok||got!=after{t.Fatal("actual source derivation not restored")}
  }
 }
 if len(prior)!=0{t.Fatal("incomplete prior V5 predecessor inverse")}
}

// Neutral deeper-than-short path control. It must first pass unchanged on
// the protected V5 baseline before this conditional follow-up can qualify.
const typedIRIdentityPathShortSharedDeepSource=`package main
type Inner struct{ values [4]int; sentinel int }
type Mid struct{ inner Inner }
type Outer struct{ mid Mid }
func main(){
 p:=&Outer{mid:Mid{inner:Inner{values:[4]int{4,8,12,16},sentinel:99}}}
 q:=&Outer{mid:Mid{inner:Inner{values:[4]int{4,8,12,16},sentinel:99}}}
 a:=&p.mid.inner.values[2]
 first:=(*[3]int)(p.mid.inner.values[1:4])
 second:=(*[2]int)(first[1:3])
 b:=&second[0]
 c:=&p.mid.inner.values[1]
 d:=&q.mid.inner.values[2]
 println(a==b,a==c,a==d,*a,*c,*d,p.mid.inner.sentinel)
 *b=23
 *c=19
 println(*a,p.mid.inner.values[1],*d)
 old:=p
 p=&Outer{}
 *a=31
 println(old.mid.inner.values[2],p.mid.inner.values[2],*b,a==&old.mid.inner.values[2],a==&p.mid.inner.values[2])
 copied:=old.mid
 copied.inner.values[2]=41
 println(copied.inner.values[2],*a,old.mid.inner.sentinel)
}
`
const typedIRIdentityPathShortSharedDeepTape=`true false false 12 8 12 99
23 19 12
31 0 31 true false
41 31 99
`

func TestTypedIRIdentityPathShortSharedDeepParity(t *testing.T){
 typedIRNumericProductionParityExactSourceFirst(t,"example.invalid/ordinary-identity-short-shared-deep",
  func(*testing.T)string{return typedIRIdentityPathShortSharedDeepSource},"",typedIRIdentityPathShortSharedDeepTape)
 p:=typedIRStringIndexTestProgram(t,typedIRIdentityPathShortSharedDeepSource)
 q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil{t.Fatal("actual ordinary deeper identity source",err)}
 if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary deeper identity emission",err)}
 runtime:=p.Compiler.files["src/go_memory.rs"]
 if typedIRManualDigest(runtime)!="bbca6cf30267dc169171cf37f7a39e3e709f97ec155b9467be231e9cab972c10"||
  !strings.Contains(string(runtime),"enum IdentityPath {"){t.Fatal("actual deeper identity source did not select short Shared runtime")}
 // A directly nested physical Index under three field nodes must remain
 // present. Its length-four fallback is not counted as a new short branch.
 found:=false
 for _,fn:=range p.Functions{
  for _,pl:=range fn.Places[1:]{
   if pl.Kind!=IRPlaceIndex{continue}
   chain,ok:=typedIRIdentityPathChain(p,fn,pl.ID)
   if !ok||len(chain)<4{continue}
   fields:=0
   for _,part:=range chain{if part.place.Kind==IRPlaceField{fields++}}
   if fields>=3{found=true}
  }
 }
 if !found{t.Fatal("missing actual deeper-than-short place chain")}
}
