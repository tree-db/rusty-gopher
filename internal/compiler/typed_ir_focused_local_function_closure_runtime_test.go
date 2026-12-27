package compiler

import (
 "bytes"
 "fmt"
 "regexp"
 "strings"
 "testing"
)

// Execute only the exact neutral checked declarations and the returned
// generated private fragments through the maintained shared tool runner.
const typedIRNeutralCrossOwnerGoDriver = `package main
import(
 "fmt"
 "example.test/base/child"
 "example.test/base"
)
type spec struct { id int; root bool; mode,n,lo,hi,max int; fileID uint32; frameOffset uint64 }
var cases=[]spec{
 {0,true,-1,0,0,0,0,0,0},
 {1,true,0,0,0,0,0,1,2},
 {2,true,1,48,5,5,48,305419896,72623859790382856},
 {3,true,1,42,4,9,34,4294967295,18446744073709551615},
 {4,true,1,24,2,6,19,16909060,1234605616436508552},
 {5,true,1,14,3,9,12,7,9},
 {6,false,1,24,2,6,19,4294967295,1},
 {7,false,1,14,3,9,12,0,18446744073709551615},
 {8,false,1,40,7,12,36,2864434397,1161981756646125696},
 {9,true,1,40,2,6,34,2147483648,9223372036854775808},
}
func header(s []byte) string { return fmt.Sprintf("%t,%d,%d,%x",s==nil,len(s),cap(s),s) }
func main(){
 for _,label:=range []string{"fragment_heap","fragment_heap_clean"}{
 for _,c:=range cases{
  var arena,dst []byte
  if c.mode==0{arena=make([]byte,0);dst=arena[:0:0]}
  if c.mode==1{arena=make([]byte,c.n);for i:=range arena{arena[i]=byte(i*17+c.id*13)};dst=arena[c.lo:c.hi:c.max]}
  before,arenaBefore:=header(dst),fmt.Sprintf("%x",arena)
  var out []byte
  kind:="child"
  if c.root{kind="root";out=base.Join(dst,c.fileID,c.frameOffset)}else{out=child.Build(dst,c.fileID,c.frameOffset)}
  outBefore,dstAfter,arenaAfter:=header(out),header(dst),fmt.Sprintf("%x",arena)
  initialTail:=fmt.Sprintf("%x",out[len(out):cap(out)])
  if len(arena)>c.lo{arena[c.lo]=0xa1}
  outAfterOld,dstAfterOld,arenaAfterOld:=header(out),header(dst),fmt.Sprintf("%x",arena)
  if len(out)>0{out[0]=0xb2}
  if cap(out)>len(out){out[:cap(out)][len(out)]=0xc3}
  fmt.Printf("%s|%d|%s|%s|%s|%s|%s|%s|%s|%s|%s|%s|%s|%s|%x|%x\n",label,c.id,kind,before,arenaBefore,outBefore,initialTail,dstAfter,arenaAfter,outAfterOld,dstAfterOld,arenaAfterOld,header(out),header(dst),arena,out[:cap(out)])
 }
 }
}
`
const typedIRNeutralCrossOwnerRustDriver = `#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]
mod go_memory;
mod go_memory_types;
mod go_callable;
@RUNTIME_MODULE@
mod @ROOT_MODULE@ { include!("root.rs"); }
mod @CHILD_MODULE@ { include!("child.rs"); }
use go_memory::Slice;
use std::fmt::Write;
struct Spec {id:i64,root:bool,mode:i64,n:i64,lo:i64,hi:i64,max:i64,file_id:u32,frame_offset:u64}
const CASES:&[Spec]=&[
 Spec{id:0,root:true,mode:-1,n:0,lo:0,hi:0,max:0,file_id:0,frame_offset:0},
 Spec{id:1,root:true,mode:0,n:0,lo:0,hi:0,max:0,file_id:1,frame_offset:2},
 Spec{id:2,root:true,mode:1,n:48,lo:5,hi:5,max:48,file_id:305419896,frame_offset:72623859790382856},
 Spec{id:3,root:true,mode:1,n:42,lo:4,hi:9,max:34,file_id:4294967295,frame_offset:18446744073709551615},
 Spec{id:4,root:true,mode:1,n:24,lo:2,hi:6,max:19,file_id:16909060,frame_offset:1234605616436508552},
 Spec{id:5,root:true,mode:1,n:14,lo:3,hi:9,max:12,file_id:7,frame_offset:9},
 Spec{id:6,root:false,mode:1,n:24,lo:2,hi:6,max:19,file_id:4294967295,frame_offset:1},
 Spec{id:7,root:false,mode:1,n:14,lo:3,hi:9,max:12,file_id:0,frame_offset:18446744073709551615},
 Spec{id:8,root:false,mode:1,n:40,lo:7,hi:12,max:36,file_id:2864434397,frame_offset:1161981756646125696},
 Spec{id:9,root:true,mode:1,n:40,lo:2,hi:6,max:34,file_id:2147483648,frame_offset:9223372036854775808},
];
fn hex(s:&Slice<u8>)->String { let mut out=String::new();for i in 0..s.len(){write!(&mut out,"{:02x}",s.get(i)).unwrap();}out }
fn header(s:&Slice<u8>)->String{format!("{},{},{},{}",s.is_nil(),s.len(),s.cap(),hex(s))}
fn main(){
 for c in CASES{
  let (arena,dst)=if c.mode==0{let a=Slice::<u8>::literal(vec![]);let d=a.view(Some(0),Some(0),Some(0));(a,d)}
  else if c.mode==1{let a=Slice::literal((0..c.n).map(|i|(i*17+c.id*13) as u8).collect());let d=a.view(Some(c.lo),Some(c.hi),Some(c.max));(a,d)}
  else{(Slice::<u8>::default(),Slice::<u8>::default())};
  let before=header(&dst);let arena_before=hex(&arena);
  let (kind,out)=if c.root{("root",@ROOT_MODULE@::@ROOT_SYMBOL@(dst.clone(),c.file_id,c.frame_offset))}
  else{("child",@CHILD_MODULE@::@CHILD_SYMBOL@(dst.clone(),c.file_id,c.frame_offset))};
  let out_before=header(&out);let dst_after=header(&dst);let arena_after=hex(&arena);
  let initial_tail=hex(&out.view(Some(out.len()),Some(out.cap()),None));
  if arena.len()>c.lo{arena.set(c.lo,0xa1)}
  let out_after_old=header(&out);let dst_after_old=header(&dst);let arena_after_old=hex(&arena);
  if out.len()>0{out.set(0,0xb2)}
  if out.cap()>out.len(){out.view(None,Some(out.cap()),None).set(out.len(),0xc3)}
  let out_cap=out.view(None,Some(out.cap()),None);
  println!("{}|{}|{}|{}|{}|{}|{}|{}|{}|{}|{}|{}|{}|{}|{}|{}","@LABEL@",c.id,kind,before,arena_before,out_before,initial_tail,dst_after,arena_after,out_after_old,dst_after_old,arena_after_old,header(&out),header(&dst),hex(&arena),hex(&out_cap))
 }
}
`
const typedIRNeutralCrossOwnerExpected = `0|root|true,0,0,||false,28,32,71000000000000000000000000626f756e6465642d6e65757472616c|00000000|true,0,0,||false,28,32,71000000000000000000000000626f756e6465642d6e65757472616c|true,0,0,||false,28,32,b2000000000000000000000000626f756e6465642d6e65757472616c|true,0,0,||b2000000000000000000000000626f756e6465642d6e65757472616cc3000000
1|root|false,0,0,||false,28,32,71000000010200000000000000626f756e6465642d6e65757472616c|00000000|false,0,0,||false,28,32,71000000010200000000000000626f756e6465642d6e65757472616c|false,0,0,||false,28,32,b2000000010200000000000000626f756e6465642d6e65757472616c|false,0,0,||b2000000010200000000000000626f756e6465642d6e65757472616cc3000000
2|root|false,0,43,|1a2b3c4d5e6f8091a2b3c4d5e6f708192a3b4c5d6e7f90a1b2c3d4e5f60718293a4b5c6d7e8fa0b1c2d3e4f506172839|false,28,43,71123456780807060504030201626f756e6465642d6e65757472616c|4b5c6d7e8fa0b1c2d3e4f506172839|false,0,43,|1a2b3c4d5e71123456780807060504030201626f756e6465642d6e65757472616c4b5c6d7e8fa0b1c2d3e4f506172839|false,28,43,a1123456780807060504030201626f756e6465642d6e65757472616c|false,0,43,|1a2b3c4d5ea1123456780807060504030201626f756e6465642d6e65757472616c4b5c6d7e8fa0b1c2d3e4f506172839|false,28,43,b2123456780807060504030201626f756e6465642d6e65757472616c|false,0,43,|1a2b3c4d5eb2123456780807060504030201626f756e6465642d6e65757472616cc35c6d7e8fa0b1c2d3e4f506172839|b2123456780807060504030201626f756e6465642d6e65757472616cc35c6d7e8fa0b1c2d3e4f506172839
3|root|false,5,30,6b7c8d9eaf|2738495a6b7c8d9eafc0d1e2f30415263748596a7b8c9daebfd0e1f2031425364758697a8b9cadbecfe0|false,33,64,6b7c8d9eaf71ffffffffffffffffffffffff626f756e6465642d6e65757472616c|00000000000000000000000000000000000000000000000000000000000000|false,5,30,6b7c8d9eaf|2738495a6b7c8d9eaf71ffffffffffffffffffffffff9daebfd0e1f2031425364758697a8b9cadbecfe0|false,33,64,6b7c8d9eaf71ffffffffffffffffffffffff626f756e6465642d6e65757472616c|false,5,30,a17c8d9eaf|2738495aa17c8d9eaf71ffffffffffffffffffffffff9daebfd0e1f2031425364758697a8b9cadbecfe0|false,33,64,b27c8d9eaf71ffffffffffffffffffffffff626f756e6465642d6e65757472616c|false,5,30,a17c8d9eaf|2738495aa17c8d9eaf71ffffffffffffffffffffffff9daebfd0e1f2031425364758697a8b9cadbecfe0|b27c8d9eaf71ffffffffffffffffffffffff626f756e6465642d6e65757472616cc3000000000000000000000000000000000000000000000000000000000000
4|root|false,4,17,56677889|3445566778899aabbccddeef00112233445566778899aabb|false,32,48,5667788971010203048877665544332211626f756e6465642d6e65757472616c|00000000000000000000000000000000|false,4,17,56677889|34455667788971010203048877665544332211778899aabb|false,32,48,5667788971010203048877665544332211626f756e6465642d6e65757472616c|false,4,17,a1677889|3445a167788971010203048877665544332211778899aabb|false,32,48,b267788971010203048877665544332211626f756e6465642d6e65757472616c|false,4,17,a1677889|3445a167788971010203048877665544332211778899aabb|b267788971010203048877665544332211626f756e6465642d6e65757472616cc3000000000000000000000000000000
5|root|false,6,9,748596a7b8c9|415263748596a7b8c9daebfc0d1e|false,34,48,748596a7b8c971000000070900000000000000626f756e6465642d6e65757472616c|0000000000000000000000000000|false,6,9,748596a7b8c9|415263748596a7b8c9daebfc0d1e|false,34,48,748596a7b8c971000000070900000000000000626f756e6465642d6e65757472616c|false,6,9,a18596a7b8c9|415263a18596a7b8c9daebfc0d1e|false,34,48,b28596a7b8c971000000070900000000000000626f756e6465642d6e65757472616c|false,6,9,a18596a7b8c9|415263a18596a7b8c9daebfc0d1e|b28596a7b8c971000000070900000000000000626f756e6465642d6e65757472616cc300000000000000000000000000
6|child|false,4,17,708192a3|4e5f708192a3b4c5d6e7f8091a2b3c4d5e6f8091a2b3c4d5|false,17,17,708192a371ffffffff0100000000000000||false,4,17,708192a3|4e5f708192a371ffffffff010000000000000091a2b3c4d5|false,17,17,a18192a371ffffffff0100000000000000|false,4,17,a18192a3|4e5fa18192a371ffffffff010000000000000091a2b3c4d5|false,17,17,b28192a371ffffffff0100000000000000|false,4,17,b28192a3|4e5fb28192a371ffffffff010000000000000091a2b3c4d5|b28192a371ffffffff0100000000000000
7|child|false,6,9,8e9fb0c1d2e3|5b6c7d8e9fb0c1d2e3f405162738|false,19,19,8e9fb0c1d2e37100000000ffffffffffffffff||false,6,9,8e9fb0c1d2e3|5b6c7d8e9fb0c1d2e3f405162738|false,19,19,8e9fb0c1d2e37100000000ffffffffffffffff|false,6,9,a19fb0c1d2e3|5b6c7da19fb0c1d2e3f405162738|false,19,19,b29fb0c1d2e37100000000ffffffffffffffff|false,6,9,a19fb0c1d2e3|5b6c7da19fb0c1d2e3f405162738|b29fb0c1d2e37100000000ffffffffffffffff
8|child|false,5,29,dff0011223|68798a9bacbdcedff00112233445566778899aabbccddeef00112233445566778899aabbccddeeff|false,18,29,dff001122371aabbccdd8070605040302010|112233445566778899aabb|false,5,29,dff0011223|68798a9bacbdcedff001122371aabbccdd8070605040302010112233445566778899aabbccddeeff|false,18,29,a1f001122371aabbccdd8070605040302010|false,5,29,a1f0011223|68798a9bacbdcea1f001122371aabbccdd8070605040302010112233445566778899aabbccddeeff|false,18,29,b2f001122371aabbccdd8070605040302010|false,5,29,b2f0011223|68798a9bacbdceb2f001122371aabbccdd8070605040302010c32233445566778899aabbccddeeff|b2f001122371aabbccdd8070605040302010c32233445566778899aabb
9|root|false,4,32,97a8b9ca|758697a8b9cadbecfd0e1f30415263748596a7b8c9daebfc0d1e2f405162738495a6b7c8d9eafb0c|false,32,32,97a8b9ca71800000000000000000000080626f756e6465642d6e65757472616c||false,4,32,97a8b9ca|758697a8b9ca71800000000000000000000080626f756e6465642d6e65757472616cb7c8d9eafb0c|false,32,32,a1a8b9ca71800000000000000000000080626f756e6465642d6e65757472616c|false,4,32,a1a8b9ca|7586a1a8b9ca71800000000000000000000080626f756e6465642d6e65757472616cb7c8d9eafb0c|false,32,32,b2a8b9ca71800000000000000000000080626f756e6465642d6e65757472616c|false,4,32,b2a8b9ca|7586b2a8b9ca71800000000000000000000080626f756e6465642d6e65757472616cb7c8d9eafb0c|b2a8b9ca71800000000000000000000080626f756e6465642d6e65757472616c
`

func typedIRPrepareNeutralCrossOwnerRuntime(t *testing.T, workspace,parent,child string)*typedIRNeutralFragmentRuntime{
 t.Helper()
 q:=typedIRPrepareNeutralFragmentRuntime(t,workspace,"neutral-cross-owner-runtime")
 if q==nil{return nil}
 labels:=[]string{"fragment_heap","fragment_heap_clean"}
 expected:=map[string]string{}
 for _,label:=range labels{
  var b strings.Builder
  for _,line:=range strings.Split(strings.TrimSuffix(typedIRNeutralCrossOwnerExpected,"\n"),"\n"){fmt.Fprintln(&b,label+"|"+line)}
  expected[label]=b.String()
 }
 q.prepareNative(t,map[string][]byte{
  "go.mod":[]byte("module example.test/base\n\ngo 1.26.3\n"),
  "cross_owner_root.go":[]byte(parent),
  "child/child.go":[]byte(child),
  "cmd/neutral/main.go":[]byte(typedIRNeutralCrossOwnerGoDriver),
 },[]string{heapBuildFlag},labels,expected)
 return q
}

func(q *typedIRNeutralFragmentRuntime)runCrossOwner(t *testing.T,label string,r *typedIRFocusedLocalFunctionClosureFragmentReceipt){
 t.Helper()
 if r==nil||r.StartupAuthority||r.ApplicationAuthority||r.HeapProfile!=heapMode||len(r.Bodies)!=2||len(r.Records)!=2||
    r.TypesRustSHA256!=externalSHA([]byte(r.TypesRust)){t.Fatal("different exact neutral cross-owner generated fragment")}
 abi:="crate::go_memory::Slice<u8>"
 local:="mut [A-Za-z_][A-Za-z0-9_]*: "
 modulePattern:=regexp.MustCompile("^ir_pkg_[0-9]+_g_[A-Za-z0-9_]+$")
 symbolPattern:=regexp.MustCompile("^s_[0-9]+_g_[A-Za-z0-9_]+$")
 for i,body:=range r.Bodies{
  expectedDecl:=[]string{"go.func/v1:example.test/base#Join","go.func/v1:example.test/base/child#Build"}[i]
  if body.Declaration.ID!=expectedDecl||!modulePattern.MatchString(body.PackageModule)||!symbolPattern.MatchString(body.Symbol)||body.SHA256!=externalSHA([]byte(body.Rust)){t.Fatal("different exact neutral generated owner/symbol/source")}
  sig:="^pub fn "+regexp.QuoteMeta(body.Symbol)+"\\("+local+regexp.QuoteMeta(abi)+", "+local+"u32, "+local+"u64\\) -> "+regexp.QuoteMeta(abi)+" \\{$"
  first,_,_:=strings.Cut(body.Rust,"\n")
  if !regexp.MustCompile(sig).MatchString(first){t.Fatal("different exact independent neutral byte function ABI")}
 }
 root,child:=r.Bodies[0],r.Bodies[1]
 if root.PackageModule==child.PackageModule||strings.Count(root.Rust,"crate::"+child.PackageModule+"::"+child.Symbol+"(")!=1||
    strings.Count(root.Rust,".append_values(")!=1||strings.Count(root.Rust,"crate::go_memory::qualified_heap_capacity")!=1||
    strings.Count(child.Rust,".to_be_bytes()")!=1||strings.Count(child.Rust,".to_le_bytes()")!=1||
    strings.Count(child.Rust,"args.0.set(i as i64, byte)")!=2{t.Fatal("different exact neutral direct/heap/endian renderer")}
 seen:=map[string]bool{}
 owner:=map[string]bool{"encoding/binary.bigEndian":true,"encoding/binary.littleEndian":true}
 var types strings.Builder
 for _,record:=range r.Records{
  if !owner[record.GoType]||record.GoOwner!="encoding/binary"||seen[record.RustName]||!regexp.MustCompile("^Record_[0-9]+$").MatchString(record.RustName){t.Fatal("different independently expected neutral stock record")}
  delete(owner,record.GoType);seen[record.RustName]=true
  raw:="#[allow(non_camel_case_types)]\n#[derive(Clone, Default)]\npub struct "+record.RustName+" {\n}\n"
  if record.RustSHA256!=externalSHA([]byte(raw)){t.Fatal("different exact empty neutral stock record")}
  types.WriteString(raw)
 }
 // The checked renderer orders actual records. Reconstruct both
 // independently from the receipt and require the complete module.
 if len(owner)!=0||types.String()!=r.TypesRust{t.Fatal("different exact complete neutral nominal type module")}
 files:=map[string][]byte{"root.rs":[]byte(root.Rust),"child.rs":[]byte(child.Rust),"go_memory_types.rs":[]byte(r.TypesRust)}
 actual:=map[string][]byte{"go_memory.rs":[]byte(genericMemoryRuntime),"go_callable.rs":typedIRCallableRuntime(),"typed_ir_runtime.rs":[]byte(typedIRRustRuntime)}
 extra:=""
 for _,asset:=range r.RuntimeAssets{
  raw,ok:=actual[asset.Path]
  if !ok||externalSHA(raw)!=asset.SHA256||files[asset.Path]!=nil{t.Fatal("different actual returned neutral runtime asset bytes")}
  files[asset.Path]=raw
  if asset.Path=="typed_ir_runtime.rs"{extra="mod typed_ir_runtime;"}
 }
 if len(files)<5||files["go_memory.rs"]==nil||files["go_callable.rs"]==nil||((extra!="")!=bytes.Contains([]byte(root.Rust+child.Rust),[]byte("crate::typed_ir_runtime::"))){t.Fatal("different exact required neutral runtime asset roster")}
 driver:=strings.NewReplacer("@ROOT_MODULE@",root.PackageModule,"@ROOT_SYMBOL@",root.Symbol,"@CHILD_MODULE@",child.PackageModule,"@CHILD_SYMBOL@",child.Symbol,"@RUNTIME_MODULE@",extra,"@LABEL@",label).Replace(typedIRNeutralCrossOwnerRustDriver)
 if strings.Contains(driver,"@"){t.Fatal("unresolved exact neutral cross-owner ABI")}
 files["main.rs"]=[]byte(driver)
 q.runFragment(t,label,files)
}
