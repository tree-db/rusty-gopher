package compiler

import (
 "encoding/json"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

// An independent ordinary source exercising direct and nested byte samples,
// the original guard and retained callable values after both table slots
// change. It does not depend on a particular original package or field name.
const typedIRProjectedArrayProductSource=`package main

type Hook func(int) int
type Table struct {
 seen int
 hooks [256]Hook
}

func add(v int) int { return v+7 }
func twice(v int) int { return v*2 }

func (p *Table) fromSlice(d []byte, i int) Hook {
 if p.seen<0{return nil}
 return p.hooks[d[i]]
}

func (p *Table) fromByte(i byte) Hook {
 if p.seen<0{return nil}
 return p.hooks[i]
}

func main(){
 p:=&Table{seen:1}
 p.hooks[0]=add
 p.hooks[255]=twice
 a:=p.fromSlice([]byte{255,0},0)
 b:=p.fromByte(0)
 p.hooks[255]=nil
 p.hooks[0]=nil
 println(a(5),b(5),p.fromByte(0)==nil,p.fromSlice([]byte{255},0)==nil)
}
`
const typedIRProjectedArrayProductTape="10 12 true true\n"

// No projected-array owner: exact legacy Identity asset and all emitted
// bytes are still independently owned by the existing ordinary path.
const typedIRProjectedArrayNoDemandSource=`package main
func main(){println(7)}
`

// The earlier proved dereference is deliberately absent. Native valid
// inputs still run, but ordinary emission must retain the old projection.
const typedIRProjectedArrayUnguardedSource=`package main
type Hook func(int)int
type Table struct{hooks [256]Hook}
func add(v int)int{return v+7}
func (p *Table) pick(d []byte,i int) Hook{return p.hooks[d[i]]}
func main(){p:=&Table{};p.hooks[0]=add;h:=p.pick([]byte{0},0);println(h(5))}
`

func TestTypedIRProjectedArrayRuntimeDerivations(t *testing.T){
 direct,ok:=typedIRImmediateSliceReadRuntime(genericMemoryRuntime);if !ok{t.Fatal("missing direct predecessor")}
 ranged,ok:=typedIRImmediateSliceRangeReadRuntime(direct);if !ok{t.Fatal("missing range predecessor")}
 seen:=map[string]bool{}
 for _,base:=range []string{genericMemoryRuntime,direct,ranged}{
  field,ok:=typedIRImmediateFieldReadRuntime(base);if !ok{t.Fatal("missing field predecessor")}
  store,ok:=typedIRImmediateFieldStoreRuntime(base);if !ok{t.Fatal("missing Store predecessor")}
  both,ok:=typedIRImmediateFieldStoreRuntime(field);if !ok{t.Fatal("missing field/Store predecessor")}
  for _,raw:=range []string{base,field,store,both}{
   identity,ok:=typedIRIdentityPathRuntime(raw);if !ok{t.Fatal("missing exact Identity predecessor")}
   for _,before:=range []string{raw,identity}{
    key:=typedIRManualDigest([]byte(before))
    after,ok:=typedIRProjectedArrayRuntime(before)
    if seen[key]||!ok||len(after)!=len(before)+len(typedIRProjectedArrayRuntimeAddition)||
     strings.Count(after,typedIRProjectedArrayRuntimeAddition)!=1||
     strings.Replace(after,typedIRProjectedArrayRuntimeAddition,"",1)!=before||
     typedIRManualDigest([]byte(after))!=typedIRProjectedArrayRuntimeAssets[key]{t.Fatal("different exact projected array derivation")}
    if _,ok:=typedIRProjectedArrayRuntime(before+"\n");ok{t.Fatal("unreviewed projected array predecessor admitted")}
    if _,ok:=typedIRProjectedArrayRuntime(after);ok{t.Fatal("duplicate projected array helper admitted")}
    seen[key]=true
   }
  }
 }
 if len(seen)!=24{t.Fatal("different actual current predecessor roster")}
}

// The selected terminal IRLoad is rendered by memoryInstruction.bind,
// then by the outer instruction dispatcher. The actual recorder must own
// both line feeds, and must refuse even a one-byte-short row atomically.
func TestTypedIRProjectedArrayPhysicalRowReceipt(t *testing.T){
 for _,name:=range []string{"fromByte","fromSlice"}{t.Run(name,func(t *testing.T){
  p:=typedIRStringIndexTestProgram(t,typedIRProjectedArrayProductSource)
  q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
  if err!=nil||q==nil{t.Fatal("actual ordinary projected array source",err)}
  e,i:=rgProjectedArrayTestFrame(t,p,q,name)
  e.identityPaths=newTypedIRIdentityPathPlan(e)
  e.projectedArrayReads=prepareTypedIRProjectedArrayEmission(e)
  s:=e.projectedArrayReads
  if s==nil{t.Fatal("missing actual projected array owner")}
  row,err:=e.instruction(i)
  site:=typedIRProjectedArraySite{e.fn,e.block,e.instructionIndex}
  r:=s.rows[site]
  if err!=nil||len(s.rows)!=1||r==nil||r.expected!=row||
   strings.Count(row,".read_array_field_value(")!=1||!strings.HasSuffix(row,";\n\n")||strings.HasSuffix(row,";\n\n\n"){
   t.Fatal("different actual terminal instruction row",err)
  }
  short:=strings.TrimSuffix(row,"\n")
  if err=s.record(e,e.block,e.instructionIndex,i,17,short);err==nil||r.start!=-1||r.end!=-1{
   t.Fatal("short copied physical row was admitted",err)
  }
  if err=s.record(e,e.block,e.instructionIndex,i,17,row);err!=nil||r.start!=17||r.end!=17+len(row){
   t.Fatal("actual full physical row not recorded",err)
  }
  if len(p.Compiler.files)!=0{t.Fatal("row receipt test emitted a file")}
 })}
}

// Inspect the actual final linked source bytes, not the isolated renderer.
func typedIRProjectedArrayHasExactPhysicalRows(body string,want int)bool{
 actual:=0
 const needle=".read_array_field_value("
 for start:=0;start<len(body);{
  off:=strings.Index(body[start:],needle)
  if off<0{break}
  at:=start+off
  end:=strings.IndexByte(body[at:],'\n')
  if end<0{return false}
  end+=at
  if end==0||body[end-1]!=';'||end+1>=len(body)||body[end+1]!='\n'||end+2<len(body)&&body[end+2]=='\n'{return false}
  actual++
  start=end+2
 }
 return actual==want
}

func TestTypedIRProjectedArrayOrdinaryMappedInverse(t *testing.T){
 for _,row:=range []struct{name,source string;contact int}{
  {"active",typedIRProjectedArrayProductSource,2},
  {"no-demand",typedIRProjectedArrayNoDemandSource,0},
  {"identity-only",typedIRIdentityPathNestedSource,0},
  {"unguarded",typedIRProjectedArrayUnguardedSource,0},
 }{t.Run(row.name,func(t *testing.T){
  emit:=func(mapped bool)map[string][]byte{
   p:=typedIRStringIndexTestProgram(t,row.source)
   q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
   if err!=nil||q==nil{t.Fatal("actual ordinary projected array source",err)}
   if mapped{
    capture,err:=newTypedIRRustSourceMapCapture(p,q.familyBindings);if err!=nil{t.Fatal(err)}
    if err=emitTypedIR(p,q,capture);err!=nil{t.Fatal(err)}
   }else if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
   return p.Compiler.files
  }
  plain,mapped:=emit(false),emit(true)
  if len(mapped)!=len(plain)+1||len(mapped[typedIRRustSourceMapPath])==0||plain[typedIRRustSourceMapPath]!=nil{
   t.Fatal("different optional projected array map roster")
  }
  for path,raw:=range plain{if string(mapped[path])!=string(raw){t.Fatal("ordinary projected array bytes changed with map",path)}}
  contacts:=0
  for path,raw:=range plain{if strings.HasSuffix(path,".rs")&&path!="src/go_memory.rs"{contacts+=strings.Count(string(raw),".read_array_field_value(")}}
  if contacts!=row.contact{t.Fatal("different actual projected array row census",contacts)}
  if !typedIRProjectedArrayHasExactPhysicalRows(string(plain["src/go/main.rs"]),row.contact){
   t.Fatal("different exact emitted projected array physical rows")
  }
  runtime:=string(plain["src/go_memory.rs"])
  if row.contact==0{
   if strings.Contains(runtime,typedIRProjectedArrayRuntimeAddition){t.Fatal("zero demand selected new asset")}
   if row.name=="no-demand"&&runtime!=genericMemoryRuntime{t.Fatal("different original no-demand asset")}
   if row.name=="unguarded"{
    body:=string(plain["src/go/main.rs"])
    if !strings.Contains(body,"crate::go_memory::Array::index_place(&(")||!strings.Contains(body,".field(0, |v| &v.f_0_g_hooks, |v| &mut v.f_0_g_hooks)),"){
     t.Fatal("unguarded source lost actual legacy projection")
    }
   }
   if row.name=="identity-only"{
    before,ok:=typedIRIdentityPathRuntime(genericMemoryRuntime)
    if !ok||runtime!=before{t.Fatal("different independent Identity-only asset")}
   }
  }else{
   if strings.Count(runtime,typedIRProjectedArrayRuntimeAddition)!=1{t.Fatal("missing actual projected array runtime")}
   before:=strings.Replace(runtime,typedIRProjectedArrayRuntimeAddition,"",1)
   after,ok:=typedIRProjectedArrayRuntime(before)
   if !ok||after!=runtime||!strings.Contains(before,"enum IdentityPath {"){
    t.Fatal("different actual coexisting residual Identity owner")
   }
  }
  m,err:=typedIRRustSourceMapDecode(mapped[typedIRRustSourceMapPath])
  if err!=nil||m.Scope!="emitted"||len(m.Ownership.Files)!=len(plain){t.Fatal("different actual projected array source-map receipt",err)}
  seen:=false
  for _,owner:=range m.Ownership.Files{if owner.Path=="src/go_memory.rs"{seen=owner.SHA256==typedIRManualDigest([]byte(runtime))}}
  if !seen{t.Fatal("missing final projected array runtime map ownership")}
 })}
}

func TestTypedIRProjectedArrayOrdinaryProductParity(t *testing.T){
 for _,tc:=range []struct{name,source,tape string;contacts int}{
  {"active",typedIRProjectedArrayProductSource,typedIRProjectedArrayProductTape,2},
  {"unguarded",typedIRProjectedArrayUnguardedSource,"12\n",0},
 }{t.Run(tc.name,func(t *testing.T){
  typedIRNumericProductionParityCheckedFixtureMode(t,"","",nil,strings.Count(tc.tape,"\n"),"",&tc.tape,true,func(t *testing.T)typedIRNumericParityArchiveFixture{
   const module="example.invalid/ordinary-raw-string-index"
   root,err:=filepath.EvalSymlinks(t.TempDir());if err!=nil||!filepath.IsAbs(root){t.Fatal("noncanonical projected array fixture",err)}
   inputs:=map[string][]byte{filepath.Join(root,"go.mod"):[]byte("module "+module+"\n\ngo 1.23\n"),filepath.Join(root,"main.go"):[]byte(tc.source)}
   for path,raw:=range inputs{if err:=os.WriteFile(path,raw,0600);err!=nil{t.Fatal(err)}}
   return typedIRNumericParityLinkedFixture{root:root,inputs:inputs,mainRust:"src/go/main.rs",linkedRust:[]string{"src/go/main.rs"},verifyEmission:func(t *testing.T,generated string){
    raw,err:=os.ReadFile(filepath.Join(generated,"go2rust-manifest.json"))
    var m struct{Schema,Backend string;Files []Entry}
    if err!=nil||json.Unmarshal(raw,&m)!=nil||m.Schema!="go2rust-manifest/v1"||m.Backend!="typed-ir"||len(m.Files)!=1{
     t.Fatal("different actual linked projected array source manifestation",err)
    }
    f:=m.Files[0]
    if f.Go!="main.go"||f.Package!=module||f.Role!="production"||f.Rust!="src/go/main.rs"||f.SHA256!=typedIRManualDigest([]byte(tc.source)){
     t.Fatal("different actual linked projected array source role")
    }
    raw,err=os.ReadFile(filepath.Join(generated,f.Rust));if err!=nil{t.Fatal(err)}
    body:=string(raw)
    if !typedIRProjectedArrayHasExactPhysicalRows(body,tc.contacts){t.Fatal("different actual linked projected array physical activation")}
    raw,err=os.ReadFile(filepath.Join(generated,"src/go_memory.rs"));if err!=nil{t.Fatal(err)}
    runtime:=string(raw)
    if tc.contacts==0{
     if strings.Contains(runtime,typedIRProjectedArrayRuntimeAddition)||
      !strings.Contains(body,"crate::go_memory::Array::index_place(&(")||
      !strings.Contains(body,".field(0, |v| &v.f_0_g_hooks, |v| &mut v.f_0_g_hooks)),"){
      t.Fatal("different actual linked unguarded fallback")
     }
    }else{
     if strings.Count(runtime,typedIRProjectedArrayRuntimeAddition)!=1{t.Fatal("missing actual linked projected array runtime")}
     before:=strings.Replace(runtime,typedIRProjectedArrayRuntimeAddition,"",1);after,ok:=typedIRProjectedArrayRuntime(before)
     if !ok||runtime!=after||!strings.Contains(before,"enum IdentityPath {"){t.Fatal("different actual linked projected array predecessor")}
    }
   }}
  })
 })}
}
