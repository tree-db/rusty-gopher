package compiler

// Real ordinary source-first command tests. The same authored native
// controls previously measured independently are unchanged; the
// compiler-produced checked region (not a manual overlay) must emit
// and execute. These source names are assertions only, never admission.
import (
 "bytes"
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "go/token"
 "os"
 "path/filepath"
 "regexp"
 "sort"
 "strings"
 "testing"
)

const typedIRByteRegionProductAMain = `package main
func FoldPair(dst, observe []byte, rounds int, carry uint64) uint64 {
 for i:=0;i<rounds;i++ {
  j:=i&7
  word:=uint32(i)*37+0x91
  dst[j+1]=byte(word)
  dst[j+3]=byte(word>>8)
  carry+=uint64(observe[j+2])<<8+uint64(observe[j])
 }
 return carry
}

func rgNewBytes() []byte { return []byte{0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31} }
func rgReport(label string, result uint64, a,b []byte) {
 println(label,result,len(a),len(b))
 for i:=0;i<len(a);i++{println(a[i])}
 for i:=0;i<len(b);i++{println(b[i])}
}
func main(){
 {
  a:=rgNewBytes()
  result:=FoldPair(a[5:21:29],a[4:24:30],9,3)
  rgReport("overlap",result,a,nil)
 }
 {
  a:=rgNewBytes()
  result:=FoldPair(a[0:11:11],a[16:26:26],9,3)
  rgReport("disjoint",result,a,nil)
 }
 {
  a:=rgNewBytes()
  b:=rgNewBytes()
  result:=FoldPair(a[5:21:29],b[4:24:30],9,3)
  rgReport("distinct",result,a,b)
 }
 {
  a:=rgNewBytes()
  result:=FoldPair(a[5:21:29],a[4:24:30],9,18446744073709551500)
  rgReport("wrap-seed",result,a,nil)
 }
 {
  backing:=[32]byte{0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31}
  a:=backing[:]
  result:=FoldPair(a[5:21:29],a[4:24:30],9,3)
  rgReport("array",result,a,nil)
 }
 {
  var z []byte
  rgReport("nil-zero",FoldPair(z,z,0,19),z,z)
 }
 {
  a:=rgNewBytes()
  result:=FoldPair(a[5:21:29],a[4:24:30],-1,5)
  rgReport("negative",result,a,nil)
 }
 {
  a:=rgNewBytes()
  result:=FoldPair(a[5:9:29],a[4:7:30],1,3)
  rgReport("short-visible-valid",result,a,nil)
 }
 {
  a:=rgNewBytes()
  result:=FoldPair(a[5:16:16],a[4:14:14],9,3)
  rgReport("exact-visible-cap",result,a,nil)
 }
}
`
const typedIRByteRegionProductAGoMod = `module example.test/region-proof

go 1.26.0
`
const typedIRByteRegionProductATape = `overlap 282529 32 0
0
1
2
3
4
5
185
182
1
0
37
74
111
148
1
1
16
17
18
19
20
21
22
23
24
25
26
27
28
29
30
31
disjoint 48815 32 0
0
185
182
1
0
37
74
111
148
1
1
11
12
13
14
15
16
17
18
19
20
21
22
23
24
25
26
27
28
29
30
31
distinct 21059 32 32
0
1
2
3
4
5
185
182
1
0
37
74
111
148
1
1
16
17
18
19
20
21
22
23
24
25
26
27
28
29
30
31
0
1
2
3
4
5
6
7
8
9
10
11
12
13
14
15
16
17
18
19
20
21
22
23
24
25
26
27
28
29
30
31
wrap-seed 282410 32 0
0
1
2
3
4
5
185
182
1
0
37
74
111
148
1
1
16
17
18
19
20
21
22
23
24
25
26
27
28
29
30
31
array 282529 32 0
0
1
2
3
4
5
185
182
1
0
37
74
111
148
1
1
16
17
18
19
20
21
22
23
24
25
26
27
28
29
30
31
nil-zero 19 0 0
negative 5 32 0
0
1
2
3
4
5
6
7
8
9
10
11
12
13
14
15
16
17
18
19
20
21
22
23
24
25
26
27
28
29
30
31
short-visible-valid 37127 32 0
0
1
2
3
4
5
145
7
0
9
10
11
12
13
14
15
16
17
18
19
20
21
22
23
24
25
26
27
28
29
30
31
exact-visible-cap 282529 32 0
0
1
2
3
4
5
185
182
1
0
37
74
111
148
1
1
16
17
18
19
20
21
22
23
24
25
26
27
28
29
30
31
`
const typedIRByteRegionProductDMain = `package main
import "example.test/region-cross-proof/writer"
func FoldCross(w,v []byte,n int,total uint64)uint64{
 for i:=0;i<n;i++{
  k:=i&1
  word:=uint32(i)*73+0x1a9b
  writer.PutPair(w,k,word)
  total+=uint64(v[k+3])<<8+uint64(v[k+1])
 }
 return total
}

func rgNewBytes() []byte { return []byte{0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31} }
func rgReport(label string, result uint64, a,b []byte) {
 println(label,result,len(a),len(b))
 for i:=0;i<len(a);i++{println(a[i])}
 for i:=0;i<len(b);i++{println(b[i])}
}
func main(){
 {
  a:=rgNewBytes()
  result:=FoldCross(a[5:15:18],a[4:20:23],3,3)
  rgReport("overlap",result,a,nil)
 }
 {
  a:=rgNewBytes()
  result:=FoldCross(a[5:9:9],a[20:25:25],3,3)
  rgReport("disjoint",result,a,nil)
 }
 {
  a:=rgNewBytes()
  b:=rgNewBytes()
  result:=FoldCross(a[5:15:18],b[4:20:23],3,3)
  rgReport("distinct",result,a,b)
 }
 {
  a:=rgNewBytes()
  result:=FoldCross(a[5:15:18],a[4:20:23],3,18446744073709551500)
  rgReport("wrap-seed",result,a,nil)
 }
 {
  backing:=[32]byte{0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31}
  a:=backing[:]
  result:=FoldCross(a[5:15:18],a[4:20:23],3,3)
  rgReport("array",result,a,nil)
 }
 {
  var z []byte
  rgReport("nil-zero",FoldCross(z,z,0,19),z,z)
 }
 {
  a:=rgNewBytes()
  result:=FoldCross(a[5:15:18],a[4:20:23],-1,5)
  rgReport("negative",result,a,nil)
 }
 {
  a:=rgNewBytes()
  result:=FoldCross(a[5:8:18],a[4:8:23],1,3)
  rgReport("short-visible-valid",result,a,nil)
 }
 {
  a:=rgNewBytes()
  result:=FoldCross(a[5:9:9],a[4:9:9],3,3)
  rgReport("exact-visible-cap",result,a,nil)
 }
}
`
const typedIRByteRegionProductDGoMod = `module example.test/region-cross-proof

go 1.26.0
`
const typedIRByteRegionProductDTape = `overlap 109650 32 0
0
1
2
3
4
27
26
45
228
9
10
11
12
13
14
15
16
17
18
19
20
21
22
23
24
25
26
27
28
29
30
31
disjoint 17987 32 0
0
1
2
3
4
27
26
45
228
9
10
11
12
13
14
15
16
17
18
19
20
21
22
23
24
25
26
27
28
29
30
31
distinct 5651 32 32
0
1
2
3
4
27
26
45
228
9
10
11
12
13
14
15
16
17
18
19
20
21
22
23
24
25
26
27
28
29
30
31
0
1
2
3
4
5
6
7
8
9
10
11
12
13
14
15
16
17
18
19
20
21
22
23
24
25
26
27
28
29
30
31
wrap-seed 109531 32 0
0
1
2
3
4
27
26
45
228
9
10
11
12
13
14
15
16
17
18
19
20
21
22
23
24
25
26
27
28
29
30
31
array 109650 32 0
0
1
2
3
4
27
26
45
228
9
10
11
12
13
14
15
16
17
18
19
20
21
22
23
24
25
26
27
28
29
30
31
nil-zero 19 0 0
negative 5 32 0
0
1
2
3
4
5
6
7
8
9
10
11
12
13
14
15
16
17
18
19
20
21
22
23
24
25
26
27
28
29
30
31
short-visible-valid 39709 32 0
0
1
2
3
4
26
6
155
8
9
10
11
12
13
14
15
16
17
18
19
20
21
22
23
24
25
26
27
28
29
30
31
exact-visible-cap 109650 32 0
0
1
2
3
4
27
26
45
228
9
10
11
12
13
14
15
16
17
18
19
20
21
22
23
24
25
26
27
28
29
30
31
`
const typedIRByteRegionProductCMain = `package main
func SweepCarry(dst,observe []byte,rounds int,carry uint64)uint64{
 for i:=0;i<rounds;i++{
  j:=i&3
  word:=uint32(i)*19+0x53
  dst[j+1]=byte(word)
  probe:=int(carry)
  carry+=uint64(observe[probe])
  dst[j+2]=byte(word>>8)
 }
 return carry
}

func rgNewBytes() []byte { return []byte{0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31} }
func rgReport(label string, result uint64, a,b []byte) {
 println(label,result,len(a),len(b))
 for i:=0;i<len(a);i++{println(a[i])}
 for i:=0;i<len(b);i++{println(b[i])}
}
func main(){
 {
  a:=rgNewBytes()
  result:=SweepCarry(a[3:7:8],a[4:12:16],1,0)
  rgReport("overlap",result,a,nil)
 }
 {
  a:=rgNewBytes()
  result:=SweepCarry(a[3:7:8],a[20:28:32],1,0)
  rgReport("disjoint",result,a,nil)
 }
 {
  a:=rgNewBytes()
  b:=rgNewBytes()
  result:=SweepCarry(a[3:7:8],b[4:12:16],1,0)
  rgReport("distinct",result,a,b)
 }
 {
  backing:=[32]byte{0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31}
  a:=backing[:]
  result:=SweepCarry(a[3:7:8],a[4:12:16],1,0)
  rgReport("array",result,a,nil)
 }
 {
  var z []byte
  rgReport("nil-zero",SweepCarry(z,z,0,19),z,z)
 }
 {
  a:=rgNewBytes()
  result:=SweepCarry(a[3:7:8],a[4:12:16],-1,5)
  rgReport("negative",result,a,nil)
 }
}
`
const typedIRByteRegionProductCGoMod = `module example.test/region-proof

go 1.26.0
`
const typedIRByteRegionProductCTape = `overlap 83 32 0
0
1
2
3
83
0
6
7
8
9
10
11
12
13
14
15
16
17
18
19
20
21
22
23
24
25
26
27
28
29
30
31
disjoint 20 32 0
0
1
2
3
83
0
6
7
8
9
10
11
12
13
14
15
16
17
18
19
20
21
22
23
24
25
26
27
28
29
30
31
distinct 4 32 32
0
1
2
3
83
0
6
7
8
9
10
11
12
13
14
15
16
17
18
19
20
21
22
23
24
25
26
27
28
29
30
31
0
1
2
3
4
5
6
7
8
9
10
11
12
13
14
15
16
17
18
19
20
21
22
23
24
25
26
27
28
29
30
31
array 83 32 0
0
1
2
3
83
0
6
7
8
9
10
11
12
13
14
15
16
17
18
19
20
21
22
23
24
25
26
27
28
29
30
31
nil-zero 19 0 0
negative 5 32 0
0
1
2
3
4
5
6
7
8
9
10
11
12
13
14
15
16
17
18
19
20
21
22
23
24
25
26
27
28
29
30
31
`
const typedIRByteRegionProductWriter = `package writer
func PutPair(dst []byte,pos int,value uint32){putPair(dst,pos,value)}
func putPair(dst []byte,pos int,value uint32){
 _=dst[pos+2]
 dst[pos]=byte(value>>8)
 dst[pos+2]=byte(value)
}
`
func typedIRByteRegionProductFixture(t *testing.T,files map[string]string,mainModule,target string,active bool,extents [2]int64)typedIRNumericParityArchiveFixture{
 t.Helper()
 root,err:=filepath.EvalSymlinks(t.TempDir());if err!=nil||!filepath.IsAbs(root){t.Fatal("noncanonical checked region fixture root",err)}
 inputs:=map[string][]byte{};linked:=[]string{}
 for k,v:=range files{
  if k==""||!filepath.IsLocal(k)||v==""{t.Fatal("different checked region input",k)}
  name:=filepath.Join(root,k);if err:=os.MkdirAll(filepath.Dir(name),0700);err!=nil{t.Fatal(err)}
  if err:=os.WriteFile(name,[]byte(v),0600);err!=nil{t.Fatal(err)}
  inputs[name]=[]byte(v)
  if k!="go.mod"{linked=append(linked,"src/go/"+strings.TrimSuffix(k,".go")+".rs")}
 }
 sort.Strings(linked)
 return typedIRNumericParityLinkedFixture{root:root,inputs:inputs,mainRust:"src/go/main.rs",linkedRust:linked,verifyEmission:func(t *testing.T,generated string){
  read:=func(path string)[]byte{t.Helper();p:=filepath.Join(generated,path);st,err:=os.Lstat(p);if err!=nil||!st.Mode().IsRegular(){t.Fatal("missing actual regular source counterpart",p,err)};b,err:=os.ReadFile(p);if err!=nil{t.Fatal(err)};return b}
  var m struct{Schema,Backend string;Files []Entry}
  if err:=json.Unmarshal(read("go2rust-manifest.json"),&m);err!=nil||m.Schema!="go2rust-manifest/v1"||m.Backend!="typed-ir"||len(m.Files)!=len(files)-1{t.Fatal("different actual checked region manifest",err)}
  seen:=map[string]bool{}
  for _,row:=range m.Files{
   source,ok:=files[row.Go];wantPackage:=mainModule
   if d:=filepath.Dir(row.Go);d!="."{wantPackage+="/"+filepath.ToSlash(d)}
   if !ok||row.Go=="go.mod"||seen[row.Go]||row.Rust!="src/go/"+strings.TrimSuffix(row.Go,".go")+".rs"||row.Package!=wantPackage||row.Role!="production"||row.SHA256!=fmt.Sprintf("%x",sha256.Sum256([]byte(source))){t.Fatal("different actual selected region source counterpart",row)}
   _=read(row.Rust);seen[row.Go]=true
  }
  main:=string(read("src/go/main.rs"));memory:=string(read("src/go_memory.rs"))
  if !active{
   if strings.Contains(main,"checked_byte_region_")||strings.Contains(memory,"checked_byte_region_"){t.Fatal("unsupported source received checked byte region lowering")}
   return
  }
  // The checked ABI is dynamically generated from the actual symbol
  // and instance. Pin no fixture-specific Rust ID in product eligibility.
  signature:=regexp.MustCompile("(?m)^pub fn s_[0-9]+_g_"+regexp.QuoteMeta(target)+"\\([^\\n]+\\) -> u64 \\{\\n")
  locs:=signature.FindAllStringIndex(main,-1)
  if len(locs)!=1{t.Fatal("different actual checked region function signature",target)}
  body:=main[locs[0][1]:]
  dispatch:=regexp.MustCompile("^if let Some\\(checked_region_result\\) = crate::go_memory::(checked_byte_region_s[0-9]+_i[0-9]+)\\(&v_[^,]+, &v_[^,]+, v_[^,]+, v_[^)]+\\) \\{ return checked_region_result; \\}\\n")
  row:=dispatch.FindStringSubmatch(body)
  if len(row)!=2||strings.Count(main,"checked_byte_region_")!=1||strings.Count(memory,"pub(crate) fn "+row[1]+"(")!=1{t.Fatal("missing or multiple actual pre-Place checked region dispatch",target)}
  fnStart:=strings.Index(memory,"pub(crate) fn "+row[1]+"(")
  helper:=memory[fnStart:]
  if !strings.Contains(helper,"if rg_n <= 0 || rg_n > 1000000i64 { return None; }")||
   !strings.Contains(helper,"Rc::ptr_eq(rg_b0, rg_b1)")||!strings.Contains(helper,"try_borrow_mut().ok()?")||
   !strings.Contains(helper,fmt.Sprintf("if rg_w0.len < %dusize || rg_w1.len < %dusize { return None; }",extents[0],extents[1]))||
   !strings.Contains(helper,"let rg_data: &mut [u8] = rg_lease.as_mut_slice();")||
   !strings.Contains(helper,"for rg_i in 0i64..rg_n")||!strings.Contains(helper,"Some(rg_sum)")||strings.Contains(helper,"unsafe"){
    t.Fatal("different actual scoped runtime lease and bounds",target)
  }
  if strings.Contains(memory,"#[cfg(test)]\npub(crate) fn "+row[1]){t.Fatal("test-only helper did not prove production lowering")}
  // The actual ordinary fallback body is retained after the dispatch.
  ordinary:=body[len(row[0]):]
  if !strings.Contains(ordinary,"let mut ")||!strings.Contains(ordinary,"loop {"){t.Fatal("missing ordinary checked region fallback",target)}
  t.Logf("actual product checked region dispatch %s, two extents %v and ordinary fallback",row[1],extents)
 }}
}

func TestTypedIRCheckedByteRegionNativeRustParity(t *testing.T){
 cases:=[]struct{name,module,target,tape string;files map[string]string;active bool;extent [2]int64}{
  {"direct","example.test/region-proof","FoldPair",typedIRByteRegionProductATape,map[string]string{"go.mod":typedIRByteRegionProductAGoMod,"main.go":typedIRByteRegionProductAMain},true,[2]int64{11,10}},
  {"qualified","example.test/region-cross-proof","FoldCross",typedIRByteRegionProductDTape,map[string]string{"go.mod":typedIRByteRegionProductDGoMod,"main.go":typedIRByteRegionProductDMain,"writer/pair.go":typedIRByteRegionProductWriter},true,[2]int64{4,5}},
  {"dynamic-index-refusal","example.test/region-proof","SweepCarry",typedIRByteRegionProductCTape,map[string]string{"go.mod":typedIRByteRegionProductCGoMod,"main.go":typedIRByteRegionProductCMain},false,[2]int64{}},
 }
 for _,tc:=range cases{t.Run(tc.name,func(t *testing.T){
  typedIRNumericProductionParityCheckedFixtureMode(t,"","",nil,strings.Count(tc.tape,"\n"),"",&tc.tape,true,func(t *testing.T)typedIRNumericParityArchiveFixture{
   return typedIRByteRegionProductFixture(t,tc.files,tc.module,tc.target,tc.active,tc.extent)
  })
 })}
}

// Actual source proof, real ordinary renderer and independent map are
// also exercised by the full normal source-map gate; these small direct
// inverses prevent a test fixture from altering expected data.
func TestTypedIRCheckedByteRegionExactAuthoredSources(t *testing.T){
 for _,row:=range []struct{raw,sha string}{
  {typedIRByteRegionProductAMain,"17d4bcbeb2569804ae13bc2083b83185638fcf7d63f3c1360515763e1af34a2f"},{typedIRByteRegionProductATape,"70be6d10ee8db1a8511c65c44f10d780e66da4627908533fb870f50b7eca6fe0"},
  {typedIRByteRegionProductDMain,"737966bb46bd43cbe2f774d981d4ed63c52fe9f43dffee41a08b01a887548474"},{typedIRByteRegionProductDTape,"29ee41ff4a267ef36e579a67c09b64af3f15c13c44f093ab33b12b84d4ec67d6"},
  {typedIRByteRegionProductWriter,"0a70f03a76384c5d58685fc67b1ae9784fea5193cee2042b01aafedae4eef2d3"},
  {typedIRByteRegionProductCMain,"53badcbc1ca968f82ce752cebe9cf0c6ff4900cc0826ca5726d399661687c833"},{typedIRByteRegionProductCTape,"0d4f428a0e7881d967a0a8e428b59b97dfe1e38fa54f55ebc38503ae0e37060a"},
 }{if fmt.Sprintf("%x",sha256.Sum256([]byte(row.raw)))!=row.sha||bytes.IndexByte([]byte(row.raw),'\r')>=0{t.Fatal("changed independent region source/tape")}}
}

// A separate actual fresh source/map observation proves insertion at the
// real current ABI boundary (including the current plain-byte-header
// carrier, if selected). The entire ordinary renderer is directly
// invoked with no region transaction for the same actual checked frame.
func typedIRByteRegionProductOrdinaryEmitter(p *IRProgram,q *typedIRInterfacePlanner)irRustEmitter{
 e:=irRustEmitter{p:p,interfaces:q,sprintPhase:newTypedIRDirectSprintPhase(q),
  panicDeferContext:&typedIRPanicDeferContextTransaction{program:p,bindings:q.familyBindings,planner:q},
  defaultGlobalAppend:&typedIRDefaultGlobalAppendTransaction{program:p}}
 e.immediateSliceReads=newTypedIRImmediateSliceReadPlan(e)
 e.immediateFieldReads=newTypedIRImmediateFieldReadPlan(e)
 e.immediateFieldStores=newTypedIRImmediateFieldStorePlan(e)
 e.plainScalarEnabled=typedIRPlainScalarCommand(e)
 e.plainScalarBoolTemps=prepareTypedIRPlainScalarBoolTemps(e)
 return e
}
func TestTypedIRCheckedByteRegionSourceMapFallbackInverse(t *testing.T){
 t.Setenv("CGO_ENABLED","0")
 typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST")=="1")
 for _,tc:=range []struct{name,source,writer string;active bool}{
  {"direct",typedIRByteRegionA,"",true},
  {"qualified",typedIRByteRegionCrossMain,typedIRByteRegionCrossWriter,true},
  {"dynamic-index",typedIRByteRegionDynamic,"",false},
 }{t.Run(tc.name,func(t *testing.T){
  plain,pq:=typedIRByteRegionProgram(t,tc.source,tc.writer)
  if err:=emitTypedIR(plain,pq);err!=nil{t.Fatal("actual ordinary generated source",err)}
  p,q:=typedIRByteRegionProgram(t,tc.source,tc.writer)
  capture,err:=newTypedIRRustSourceMapCapture(p,q.familyBindings);if err!=nil{t.Fatal(err)}
  if err:=emitTypedIR(p,q,capture);err!=nil{t.Fatal("actual ordinary mapped source",err)}
  if !capture.finished||capture.p!=p||capture.b!=q.familyBindings||len(p.Compiler.files)!=len(plain.Compiler.files)+1||len(p.Compiler.files[typedIRRustSourceMapPath])==0{t.Fatal("different actual source-map census")}
  for k,v:=range plain.Compiler.files{if !bytes.Equal(v,p.Compiler.files[k]){t.Fatal("source map changed emitted bytes",k)}}
  var fn *IRFunction
  for _,f:=range p.Functions{if typedIRByteRegionCandidate(p,f){if fn!=nil{t.Fatal("multiple actual candidate frames")};fn=f}}
  if fn==nil{t.Fatal("missing actual candidate")}
  path:="src/go/"+strings.TrimSuffix(p.Files[fn.File].Path,".go")+".rs"
  var row *typedIRRustSourceMapInterval
  for i:=range capture.intervals[path]{x:=&capture.intervals[path][i];if x.fn==fn{if row!=nil{t.Fatal("duplicate actual mapped frame")};row=x}}
  raw:=p.Compiler.files[path]
  if row==nil||row.start<0||row.end<=row.start||row.end>len(raw)||typedIRManualDigest(raw[row.start:row.end])!=row.digest{t.Fatal("different actual mapped frame bytes")}
  e:=typedIRByteRegionProductOrdinaryEmitter(p,q)
  ordinary,err:=e.function(fn);if err!=nil{t.Fatal("ordinary fallback renderer",err)}
  actual:=string(raw[row.start:row.end])
  if !tc.active{
   if actual!=ordinary||strings.Contains(actual,"checked_byte_region_")||strings.Contains(string(p.Compiler.files["src/go_memory.rs"]),"checked_byte_region_"){t.Fatal("no-plan source changed ordinary body or runtime")}
   return
  }
  plan:=prepareTypedIRByteRegionEmission(e)
  if plan==nil||plan.owner!=fn||plan.used{t.Fatal("missing independent exact same-program transaction")}
  endHeader:=strings.IndexByte(actual,'\n')
  if endHeader<0||endHeader+1>=len(actual){t.Fatal("missing actual signature")}
  tail:=actual[endHeader+1:];endGuard:=strings.IndexByte(tail,'\n')
  if endGuard<0||!strings.HasPrefix(tail,"if let Some(checked_region_result) = crate::go_memory::"+plan.helperName+"("){t.Fatal("dispatch not immediately after actual ABI")}
  inverse:=actual[:endHeader+1]+tail[endGuard+1:]
  if inverse!=ordinary{t.Fatal("checked dispatch changed exact ordinary fallback bytes")}
  memory:=string(p.Compiler.files["src/go_memory.rs"]);owned:=0
  for _,next:=range plan.predecessors{if memory==next+plan.helper{owned++}}
  if owned!=1||strings.Count(plan.helper,".try_borrow_mut()")!=1||strings.Count(plan.helper,"&mut [u8]")!=1||strings.Contains(plan.helper,"unsafe"){t.Fatal("different actual exclusively owned runtime extension")}
  names:=[]string{}
  for _,id:=range fn.Params{sym,err:=e.symbolRow(id);if err!=nil{t.Fatal(err)};typ,err:=e.rustType(sym.Type);if err!=nil{t.Fatal(err)};names=append(names,"mut "+e.local(id)+": "+typ)}
  e.fn=fn
  stale:=*plan;certificate:=*plan.proof
  certificate.transitionTerm=&typedIRByteRegionTerm{kind:"atom",typ:"u64",atom:"sum"}
  stale.proof=&certificate
  if stale.dispatch(e,fn,names,[]string{"u64"},"")!=""||stale.used{t.Fatal("different copied proof acquired dispatch")}
  // A runtime asset outside every exact current predecessor declines
  // before any function dispatch is admitted. This is a source control,
  // not a mutated executable or verified-IR claim.
  bad:=typedIRByteRegionProductOrdinaryEmitter(p,q)
  copied:=*bad.immediateSliceReads;copied.runtime+="\n";bad.immediateSliceReads=&copied
  if prepareTypedIRByteRegionEmission(bad)!=nil{t.Fatal("changed ordinary runtime acquired region transaction")}
 })}
}

// A small arithmetic-only budget test: no large source, no stress
 // construction, and no runtime or optimizer performance measurement.
func TestTypedIRCheckedByteRegionExpressionBudget(t *testing.T){
 reserve:=func(limit int,sizes ...int)(refused bool){
  defer func(){if v:=recover();v!=nil{
   reason,ok:=v.(typedIRByteRegionRefusal)
   if !ok||string(reason)!="excessive symbolic scalar expression"{panic(v)}
   refused=true
  }}()
  typedIRByteRegionReserveExpr(limit,sizes...)
  return false
 }
 for _,row:=range []struct{name string;limit int;sizes []int;refused bool}{
  {"under",8,[]int{2,3,2},false},
  {"exact",8,[]int{2,3,3},false},
  {"over",8,[]int{2,3,4},true},
  {"empty",0,[]int{0},false},
  {"invalid",8,[]int{-1},true},
  {"invalid-limit",-1,nil,true},
  {"large-count-only",8,[]int{int(^uint(0)>>1),1},true},
 }{t.Run(row.name,func(t *testing.T){
  if reserve(row.limit,row.sizes...)!=row.refused{t.Fatal("different symbolic expression budget")}
 })}
 // Exercise the production constructor byte limit with two bounded
 // diagnostic strings, not recursively expanded terms. The scalar type
 // and term are ordinary supported constants; only the diagnostic text
 // is synthetic to isolate the constructors' byte accounting.
 limit:=typedIRByteRegionExprByteLimit
 checkBoundary:=func(name string, overhead int, build func(typedIRByteRegionValue)typedIRByteRegionValue, check func(typedIRByteRegionValue,typedIRByteRegionValue)){
  t.Run(name,func(t *testing.T){
   input:=typedIRByteRegionConst("u32",3)
   input.expr=strings.Repeat("x",limit-overhead)
   out:=build(input)
   if len(out.expr)!=limit{t.Fatalf("constructor expression size %d, want %d",len(out.expr),limit)}
   check(input,out)
   input.expr+="x"
   refused:=false
   func(){
    defer func(){if v:=recover();v!=nil{
     reason,ok:=v.(typedIRByteRegionRefusal)
     if !ok||string(reason)!="excessive symbolic scalar expression"{panic(v)}
     refused=true
    }}()
    _=build(input)
   }()
   if !refused{t.Fatal("constructor accepted one byte over the expression budget")}
  })
 }
 checkBoundary("conversion-production-limit",len("byte()"),
  func(in typedIRByteRegionValue)typedIRByteRegionValue{return typedIRByteRegionConvert(in,"byte",&typedIRByteRegionExprBudget{remaining:typedIRByteRegionProofExprByteLimit})},
  func(in,out typedIRByteRegionValue){
   if out.expr!="byte("+in.expr+")"||out.term==nil||out.term.left!=in.term{t.Fatal("different conversion diagnostic or term")}
  })
 rhs:=typedIRByteRegionConst("u32",4)
 checkBoundary("binary-production-limit",len("(+c4:u32)"),
  func(in typedIRByteRegionValue)typedIRByteRegionValue{return typedIRByteRegionBin(token.ADD,in,rhs,"u32",&typedIRByteRegionExprBudget{remaining:typedIRByteRegionProofExprByteLimit})},
  func(in,out typedIRByteRegionValue){
   if out.expr!="("+in.expr+"+c4:u32)"||out.term==nil||out.term.left!=in.term||out.term.right!=rhs.term{t.Fatal("different binary diagnostic or term")}
  })
 // Existing supported constructor semantics and exact canonical
 // diagnostics stay unchanged for tiny actual typed operands.
 a:=typedIRByteRegionConst("int",3)
 budget:=&typedIRByteRegionExprBudget{remaining:typedIRByteRegionProofExprByteLimit}
 b:=typedIRByteRegionConvert(a,"u32",budget)
 c:=typedIRByteRegionBin(token.ADD,b,typedIRByteRegionConst("u32",4),"u32",budget)
 if b.expr!="u32(c3)"||b.term==nil||b.term.left!=a.term||
    c.expr!="(u32(c3)+c4:u32)"||c.term==nil||c.term.left!=b.term||
    c.term.right==nil||c.term.right.literal!=4{t.Fatal("different small typed expression")}
}

func TestTypedIRCheckedByteRegionProofExpressionBudget(t *testing.T){
 // Two independently legal tiny compositions share one allowance
 // (as do the source and physical proof). No recursive expression
 // construction, source stress, or runtime invocation.
 a:=typedIRByteRegionConst("u32",3)
 rhs:=typedIRByteRegionConst("u32",4)
 convertBytes:=len("byte(c3)")
 binaryBytes:=len("(c3+c4:u32)")
 budget:=&typedIRByteRegionExprBudget{remaining:convertBytes+binaryBytes}
 if got:=typedIRByteRegionConvert(a,"byte",budget);got.expr!="byte(c3)"||budget.remaining!=binaryBytes{t.Fatal("different first shared reservation")}
 if got:=typedIRByteRegionBin(token.ADD,a,rhs,"u32",budget);got.expr!="(c3+c4:u32)"||budget.remaining!=0{t.Fatal("different exact cumulative reservation")}
 refused:=false
 func(){
  defer func(){if v:=recover();v!=nil{
   e,ok:=v.(typedIRByteRegionRefusal)
   if !ok||string(e)!="excessive symbolic scalar expression"{panic(v)}
   refused=true
  }}()
  _=typedIRByteRegionBin(token.ADD,a,rhs,"u32",budget)
 }()
 if !refused||budget.remaining!=0{t.Fatal("individually valid composition exceeded shared cumulative budget")}
 fresh:=&typedIRByteRegionExprBudget{remaining:binaryBytes}
 if got:=typedIRByteRegionBin(token.ADD,a,rhs,"u32",fresh);got.expr!="(c3+c4:u32)"||fresh.remaining!=0{t.Fatal("independent proof budget not reset")}
}
