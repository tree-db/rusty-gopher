#!/usr/bin/env python3
"""Execute the verified actual original Node iteration fragment on synthetic native-built in-memory pages.
No original compiler replay, Go runtime in Rust, database startup/open or persistent production I/O.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys

HERE=Path(__file__).resolve(strict=True).parent
REPO=HERE.parents[1]
EVIDENCE=REPO/"docs/evidence/treedb-node-foreach-leaf-value-ptr-iteration-2026-12-28"
DONOR=REPO/"docs/evidence/treedb-valuelog-writer-summary-trailer-2026-12-28"
ORIGINAL="2981ed978647a4c197912596e2581eec663cd9fd"
EMITTED="2473944496b92f9316ecc438d64376361d407f7b"
ROOT="go.method/v1:treedb.dev/internal/node#Node.ForEachLeafValuePtr"
ORIGINAL_FILES={
 "go.mod":(1613,"679b967af91fa4bd4ddcbe4da953fb069c840d9d1abc07e39c4bdfaa13154bdd"),
 "go.sum":(10487,"ca4e8b410ea126783110158097733d1343d66c62de721501074d60849cdf1a35"),
 "internal/node/leaf.go":(82913,"a44ac8d7febe22c1e43b72370db5089d855f072af3b50477694dff11000859e0"),
 "internal/node/node.go":(17532,"44d48f9ca5df72f54efdc028e602ed933a13f366de6eec4d9768ba71dc0a4c33"),
 "internal/node/internal.go":(51574,"39a8a95407aa89633bd18f7d61101c5227eb2423e99a38b3c9317e6da3e7c59d"),
 "internal/node/builder.go":(63502,"305c92b87be83af6f5d210281294fe69ec905cbe9ece1c86dc840c788b3d0c7d"),
 "engine/page/page.go":(11054,"912cd9d5f5c9a4d6e32b0bdcdaf9d81522b5501b6ba79503ca25bfba57013a40"),
}
MANIFEST_PIN={"bytes":53450,"sha256":"75ac8bb66019d59523ed28b16cf3c900cb49453684fae316e3e096f7e78adaa3"}
ASSETS={
 "root.rs":{"bytes":34707,"sha256":"1e8faa3d53cdad207acbe613689894eb390ab2add5d7909a3ca69e7075bacf6e"},
 "go_memory_types.rs":{"bytes":1881,"sha256":"0a72fd158c4dd23384c3e04226a11244b68c0f5cf3c7e9c362f78038956109d1"},
 "go_root_cut_abi.rs":{"bytes":1482,"sha256":"ee64c5a476d9cb9024e90c610ca67b3d782da90ec1fdeb53a8d994e96affebce"},
 "go_memory.rs":{"bytes":29410,"sha256":"5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523"},
 "go_callable.rs":{"bytes":4908,"sha256":"c762a4579af4355b5392d1b4ba2e1aa5988bc5bfdd454cc69955a17d41544a90"},
 "go_interface.rs":{"bytes":21738,"sha256":"eff8c93f03585f9ab54bbb17414e7659bb4145c8df1ea8c3514c06166db5639a"},
 "go_interface_std.rs":{"bytes":27581,"sha256":"8539d18acc30ee3c24755a7226fb1a6b1487a903f87783f80df5ec790c75e3e5"},
 "go_fmt_scalar.rs":{"bytes":77657,"sha256":"4062d482d4a9953328e8ea13237871a3b87ceb3bddfc32afe29a3c3a258a897c"},
}
DONOR_FILES={"go_memory.rs","go_callable.rs","go_interface.rs","go_interface_std.rs","go_fmt_scalar.rs"}
LOCAL_DIGEST={"bytes":143166,"sha256":"6d21886e9c8180122614da0e42d63d7d9d6dd973b0ec4fb355b2871971322847"}
FRAGMENT_DIGEST={"bytes":234076,"sha256":"432e11f411974b1f04cb9cdd1129548db4a0b411d3e38ef5a9038cd1d4f7adb9"}
PROVENANCE_SHA="28fbfe76ebd5457d69b398b204ad84069141093d6e62064a7b2aeb6a903b62b8"
NATIVE_WRAPPER="internal/node/zz_rg_iteration_fixture.go"
NATIVE_COMMAND="cmd/rg-node-iteration-fixture/main.go"
NATIVE_SOURCE=r'''package node

import (
 "encoding/binary"
 "encoding/hex"
 "fmt"
 "os"
 "path/filepath"
 "strings"
 "treedb.dev/engine/page"
)

type rgIterationMarker struct{value int}
func (*rgIterationMarker) Error() string{return "iteration callback"}
var rgIterationStop=&rgIterationMarker{1}
var rgIterationTyped *rgIterationMarker
type rgIterationCase struct{label,layout,callback,damage string;packed bool;mutate bool}

func RGIterationFixture(dir string) error{
 cases:=[]rgIterationCase{
  {label:"invalid",layout:"invalid"},
  {label:"empty",layout:"empty"},
 }
 for _,layout:=range []string{"legacy","columnar","prefix"}{
  for _,packed:=range []bool{false,true}{
   prefix:=layout+"-full";if packed{prefix=layout+"-packed"}
   for _,callback:=range []string{"all","stop","typed"}{cases=append(cases,rgIterationCase{label:prefix+"-"+callback,layout:layout,callback:callback,packed:packed})}
   if layout!="legacy"{cases=append(cases,rgIterationCase{label:prefix+"-alias",layout:layout,callback:"all",packed:packed,mutate:true})}
   switch layout{
   case "legacy":cases=append(cases,rgIterationCase{label:prefix+"-bad-dir",layout:layout,callback:"all",packed:packed,damage:"dir"})
   case "columnar":for _,damage:=range []string{"key","value"}{cases=append(cases,rgIterationCase{label:prefix+"-bad-"+damage,layout:layout,callback:"all",packed:packed,damage:damage})}
   case "prefix":cases=append(cases,rgIterationCase{label:prefix+"-bad-meta",layout:layout,callback:"all",packed:packed,damage:"meta"})
   }
  }
 }
 if len(cases)!=32{return fmt.Errorf("different exact synthetic case count %d",len(cases))}
 src,err:=os.OpenFile(filepath.Join(dir,"INPUT.tsv"),os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600);if err!=nil{return err}
 defer src.Close()
 dst,err:=os.OpenFile(filepath.Join(dir,"NATIVE.tsv"),os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600);if err!=nil{return err}
 defer dst.Close()
 for _,c:=range cases{
  data:=make([]byte,page.PageSize);n:=NewNode(data)
  if c.layout=="invalid"{
   n.SetType(page.PageTypeInternal)
  }else{
   n.SetType(page.PageTypeLeaf)
   if c.layout!="empty"{
    if c.layout=="columnar"||c.layout=="prefix"{n.setLeafColumnar(true);n.setLeafColumnarV2(true)}
    if c.layout=="prefix"{n.setLeafPrefixCompressed(true);n.setLeafPrefixV2(true)}
    if c.packed{n.setLeafPackedValuePtr(true)}
    ptrs:=[]page.ValuePtr{
     {Offset:0x12345678,Length:123,FileID:0x11111111},
     {},
     {Offset:0x87654321,Length:456,FileID:0x80000001},
     {Offset:0x11111111,Length:999,FileID:0x22222222},
     {Offset:0xfedcba98,Length:789,FileID:0xfffffffe},
    }
    if !c.packed{ptrs[2].Offset+=1<<32;ptrs[4].Offset+=2<<32}
    flags:=[]byte{FlagPointer,0,FlagPointer,FlagPointer|FlagTombstone,FlagPointer}
    // Sorted distinct keys with common prefix and varying suffix.
    keys:=[]string{"shared-prefix-00","shared-prefix-01","shared-prefix-02","shared-prefix-03","shared-prefix-04"}
    for i,key:=range keys{
     var value []byte;if i==1{value=[]byte{0,255,7}}
     if e:=n.AddLeafEntry([]byte(key),value,flags[i],ptrs[i]);e!=nil{return fmt.Errorf("synthetic page builder %s at %d: %w",c.label,i,e)}
    }
    if n.Count()!=5{return fmt.Errorf("different actual builder count %s",c.label)}
   }
  }
  // Rewrap the real builder bytes in a fresh original Node, so cache
  // state is the exact native NewNode state for both profiles.
  switch c.damage{
  case "dir":binary.LittleEndian.PutUint16(data[NodeHeaderSize+2*2:NodeHeaderSize+2*2+2],uint16(len(data)))
  case "key","meta":binary.LittleEndian.PutUint16(data[NodeHeaderSize:NodeHeaderSize+2],0)
  case "value":valDirStart:=NodeHeaderSize+int(n.Count())*DirectoryEntrySize;binary.LittleEndian.PutUint16(data[valDirStart:valDirStart+2],0)
  case "":
  default:return fmt.Errorf("unexpected synthetic damage")
  }
  n=NewNode(data)
  mutateAt:=-1
  if c.mutate{mutateAt=NodeHeaderSize+int(n.Count())*DirectoryEntrySize*2+2;if data[mutateAt]&FlagPointer==0{return fmt.Errorf("different synthetic mutable flag source %s",c.label)}}
  // Exact native-produced pre-call page bytes, consumed by both Go-free
  // Rust profiles. No production path, store, database or persistent IO.
  if _,e:=fmt.Fprintf(src,"%s\t%s\t%t\t%s\t%d\t%s\n",c.label,c.layout,c.packed,c.callback,mutateAt,hex.EncodeToString(data));e!=nil{return e}
  hits:=[]string{}
  got:=n.ForEachLeafValuePtr(func(p page.ValuePtr) error{
   hits=append(hits,fmt.Sprintf("%016x/%08x/%08x",p.Offset,p.Length,p.FileID))
   if c.callback=="stop"&&len(hits)==1{return rgIterationStop}
   if c.callback=="typed"&&len(hits)==2{return rgIterationTyped}
   if mutateAt>=0&&len(hits)==1{data[mutateAt]|=FlagTombstone}
   return nil
  })
  klass:="unknown"
  switch got{case nil:klass="nil";case ErrInvalidType:klass="invalid";case ErrCorruptedNode:klass="corrupt";case rgIterationStop:klass="stop";case rgIterationTyped:klass="typed"}
  if klass=="unknown"{return fmt.Errorf("unrecognized native original error identity in %s",c.label)}
  post:=-1;if mutateAt>=0{post=int(data[mutateAt])}
  if _,e:=fmt.Fprintf(dst,"%s|%s|%s|%d|%t/%d/%d/%d/%d/%d/%d/%d\n",c.label,klass,strings.Join(hits,","),post,n.leafColPrefixMetaValid,n.leafColPrefixMetaCount,n.leafColPrefixValDirStart,n.leafColPrefixFlagsStart,n.leafColPrefixPrefixStart,n.leafColPrefixRevisionStart,n.leafColPrefixHeaderEnd,n.leafColPrefixKeysBlobBase);e!=nil{return e}
 }
 if err:=src.Sync();err!=nil{return err};return dst.Sync()
}
'''
NATIVE_MAIN=r'''package main
import("fmt";"os";"treedb.dev/internal/node")
func main(){if len(os.Args)!=2{panic("fixture output directory required")};if err:=node.RGIterationFixture(os.Args[1]);err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}}
'''
RUST_DRIVER=r'''#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]
mod go_memory;
mod go_memory_types;
mod go_callable;
mod go_interface;
mod go_interface_std;
mod go_fmt_scalar;
mod go_root_cut_abi;
@RUNTIME@
mod root;
use go_memory::{Slice,Ptr};
use go_memory_types::{@NODE@ as Node,@VALUEPTR@ as ValuePtr};
use go_interface::{BoxBuilder,EqualityFault,InterfaceValue,TypeInfo,TypeKey,MethodKey};
use std::{cell::RefCell,rc::Rc,io::Write,fs::OpenOptions};
type Marker=Option<Rc<u8>>;
const FAULT:TypeInfo=TypeInfo{key:TypeKey(0x55125501),name:"bounded iteration fixture error",comparable:true};
const ERROR:MethodKey=MethodKey(0x55125502);
fn marker(v:Marker)->InterfaceValue{
 BoxBuilder::new(FAULT,v,&[ERROR]).method(ERROR,|_:&Marker,():()|b"same".to_vec())
 .comparable(|a,b|Ok::<bool,EqualityFault>(match(a,b){(None,None)=>true,(Some(x),Some(y))=>Rc::ptr_eq(x,y),_=>false}))
 .key_validator(|_|Ok::<(),EqualityFault>(())).finish()
}
thread_local!{
 static INVALID:InterfaceValue=marker(Some(Rc::new(1)));
 static CORRUPT:InterfaceValue=marker(Some(Rc::new(2)));
 static STOP:InterfaceValue=marker(Some(Rc::new(3)));
 static TYPED:InterfaceValue=marker(None);
 static TRACE:RefCell<Vec<&'static str>>=RefCell::new(Vec::new());
}
fn mark(s:&'static str){TRACE.with(|x|x.borrow_mut().push(s))}
fn invalid()->InterfaceValue{INVALID.with(Clone::clone)}
fn corrupt()->InterfaceValue{CORRUPT.with(Clone::clone)}
fn get16(d:&Slice<u8>,at:i64)->u16{u16::from_le_bytes([d.get(at),d.get(at+1)])}
fn get32(d:&Slice<u8>,at:i64)->u32{let mut b=[0u8;4];for j in 0..4{b[j]=d.get(at+j as i64)}u32::from_le_bytes(b)}
fn get64(d:&Slice<u8>,at:i64)->u64{let mut b=[0u8;8];for j in 0..8{b[j]=d.get(at+j as i64)}u64::from_le_bytes(b)}
fn flags(n:&Node,bit:u16)->bool{n.@PTYPE@==4&&(get16(&n.@DATA@,12)&bit)!=0}
fn decode(d:&Slice<u8>,packed:bool)->ValuePtr{
 if packed{assert!(d.len()>=12);ValuePtr{@OFFSET@:get32(d,0) as u64,@LENGTH@:get32(d,4),@FILEID@:get32(d,8)}}
 else{assert!(d.len()>=16);ValuePtr{@OFFSET@:get64(d,0),@LENGTH@:get32(d,8),@FILEID@:get32(d,12)}}
}
struct Cuts;
impl go_root_cut_abi::RootCuts for Cuts{
 fn @TYPE@(receiver:Ptr<Node>)->u16{mark("T");receiver.deref_place().load().@PTYPE@}
 fn @COUNT_CUT@(receiver:Ptr<Node>)->u16{mark("C");receiver.deref_place().load().@COUNT_FIELD@}
 fn @COLUMNAR@(receiver:Ptr<Node>)->bool{mark("M");flags(&receiver.deref_place().load(),0x4000)}
 fn @PREFIX_COMP@(receiver:Ptr<Node>)->bool{mark("P");flags(&receiver.deref_place().load(),0x8000)}
 fn @PREFIX_V2@(receiver:Ptr<Node>)->bool{mark("V");flags(&receiver.deref_place().load(),0x2000)}
 fn @COLUMNAR_V2@(receiver:Ptr<Node>)->bool{mark("W");flags(&receiver.deref_place().load(),0x0400)}
 fn @PACKED@(receiver:Ptr<Node>)->bool{mark("K");flags(&receiver.deref_place().load(),0x1000)}
 fn @META_OFFSETS@(receiver:Ptr<Node>,count:u16)->(i64,i64,i64,i64,i64){
  mark("O");let n=receiver.deref_place().load();let c=count as i64;
  let key=16;let value=key+c*2;let flag=value+c*2;let rev=flag+c;let end=rev+if flags(&n,0x0040){c*8}else{0};
  (key,value,flag,rev,end)
 }
 fn @ENSURE@(receiver:Ptr<Node>)->InterfaceValue{
  mark("E");let place=receiver.deref_place();let mut n=place.load();let count=n.@COUNT_FIELD@;
  // Exact original selected metadata cut, using the complete checked
  // structural carrier, not a cast to a Go memory layout.
  if count==0{
   n.@META_VALID@=true;n.@META_COUNT@=0;n.@META_VALDIR@=16;n.@META_FLAGS@=16;n.@META_PREFIX@=16;n.@META_REVISION@=16;n.@META_END@=16;n.@META_KEYS@=n.@DATA@.len();place.store(n);return InterfaceValue::nil()
  }
  if n.@META_VALID@&&n.@META_COUNT@==count{return InterfaceValue::nil()}
  let c=count as i64;let value=16+c*2;let flag=value+c*2;let prefix=flag+c;let rev=prefix+c*2;let end=rev+if flags(&n,0x0040){c*8}else{0};
  if end>n.@DATA@.len(){return corrupt()}
  let keys=get16(&n.@DATA@,16) as i64;if keys<end||keys>n.@DATA@.len(){return corrupt()}
  n.@META_VALID@=true;n.@META_COUNT@=count;n.@META_VALDIR@=value;n.@META_FLAGS@=flag;n.@META_PREFIX@=prefix;n.@META_REVISION@=rev;n.@META_END@=end;n.@META_KEYS@=keys;place.store(n);
  InterfaceValue::nil()
 }
 fn @U16@(data:Slice<u8>,off:i64)->u16{mark("U");get16(&data,off)}
 fn @DECODE@(data:Slice<u8>)->ValuePtr{mark("D");decode(&data,false)}
 fn @DECODE_PACKED@(data:Slice<u8>)->ValuePtr{mark("Q");decode(&data,true)}
 fn @GET_VIEW@(receiver:Ptr<Node>,index:u16)->(Slice<u8>,ValuePtr,u8,InterfaceValue){
  mark("G");let n=receiver.deref_place().load();let d=&n.@DATA@;
  let bad=|| (Slice::default(),ValuePtr::default(),0,corrupt());
  if n.@PTYPE@!=4{return(Slice::default(),ValuePtr::default(),0,invalid())}
  // The actual original fallback path is legacy (noncolumnar,
  // nonprefix). Other encodings are deliberately unsupported by this
  // hand cut and are tested on the generated root's columnar paths.
  assert!(!flags(&n,0x4000)&&!flags(&n,0x8000));
  assert!(index<n.@COUNT_FIELD@,"fixture should not reach invalid index");
  let entry=get16(d,16+2*(index as i64)) as i64;
  if entry>=d.len()||entry<16||entry+7>d.len(){return bad()}
  let keylen=get16(d,entry) as i64;let flag=d.get(entry+6);let start=entry+7+keylen;
  if start<16||start>d.len(){return bad()}
  let packed=flags(&n,0x1000);let sz=if packed{12}else{16};let rev=flags(&n,0x0040);
  if flag&2!=0{
   if rev{let at=start+if flag&1!=0{sz}else{0};if at>d.len()||d.len()-at<8{return bad()}}
   return(Slice::default(),ValuePtr::default(),flag,InterfaceValue::nil())
  }
  if flag&1!=0{
   let end=start+sz;if end>d.len()||(rev&&d.len()-end<8){return bad()}
   return(Slice::default(),decode(&d.view(Some(start),Some(end),None),packed),flag,InterfaceValue::nil())
  }
  let len=get32(d,entry+2) as i64;if len>d.len()-start{return bad()}
  let end=start+len;if rev&&d.len()-end<8{return bad()}
  (d.view(Some(start),Some(end),None),ValuePtr::default(),flag,InterfaceValue::nil())
 }
 fn @READ_INVALID@()->InterfaceValue{mark("I");invalid()}
 fn @READ_CORRUPT@()->InterfaceValue{mark("R");corrupt()}
}
fn fromhex(raw:&str)->Vec<u8>{
 assert!(raw.len()%2==0);let bytes=raw.as_bytes();let n=|x:u8|->u8{match x{b'0'..=b'9'=>x-b'0',b'a'..=b'f'=>x-b'a'+10,_=>panic!("noncanonical fixture hex")}};
 (0..bytes.len()).step_by(2).map(|i|(n(bytes[i])<<4)|n(bytes[i+1])).collect()
}
fn main(){
 let args:Vec<_>=std::env::args().collect();assert_eq!(args.len(),3);
 let input=std::fs::read_to_string(&args[1]).unwrap();
 let mut ledger=OpenOptions::new().write(true).create_new(true).open(&args[2]).unwrap();
 let mut rows=0;
 for line in input.lines(){
  let a:Vec<_>=line.split('\t').collect();assert_eq!(a.len(),6);
  let label=a[0];let callback=a[3].to_string();let mutate=a[4].parse::<i64>().unwrap();
  let data=Slice::literal(fromhex(a[5]));assert_eq!(data.len(),4096);
  let mut n=Node::default();n.@DATA@=data.clone();n.@COUNT_FIELD@=get16(&data,14);n.@PTYPE@=get16(&data,12)&0x003f;
  let ptr=Ptr::new(n);let hits=Rc::new(RefCell::new(Vec::<String>::new()));let h=hits.clone();let d=data.clone();
  TRACE.with(|x|x.borrow_mut().clear());
  let f=go_callable::Func::new(move |(x,):(ValuePtr,)|{
   mark("F");let mut events=h.borrow_mut();
   events.push(format!("{:016x}/{:08x}/{:08x}",x.@OFFSET@,x.@LENGTH@,x.@FILEID@));
   if callback=="stop"&&events.len()==1{return STOP.with(Clone::clone)}
   if callback=="typed"&&events.len()==2{return TYPED.with(Clone::clone)}
   if mutate>=0&&events.len()==1{d.set(mutate,d.get(mutate)|2)}
   InterfaceValue::nil()
  });
  let e=root::@ROOT@::<Cuts>(ptr.clone(),f);
  let k=if e.is_nil(){"nil"}else if INVALID.with(|x|e.go_equal(x).unwrap()){"invalid"}else if CORRUPT.with(|x|e.go_equal(x).unwrap()){"corrupt"}else if STOP.with(|x|e.go_equal(x).unwrap()){"stop"}else if TYPED.with(|x|e.go_equal(x).unwrap()){"typed"}else{panic!("unrecognized error identity")};
  let n=ptr.deref_place().load();let post=if mutate>=0{data.get(mutate) as i64}else{-1};
  println!("{}|{}|{}|{}|{}/{}/{}/{}/{}/{}/{}/{}",label,k,hits.borrow().join(","),post,n.@META_VALID@,n.@META_COUNT@,n.@META_VALDIR@,n.@META_FLAGS@,n.@META_PREFIX@,n.@META_REVISION@,n.@META_END@,n.@META_KEYS@);
  writeln!(&mut ledger,"{}|{}",label,TRACE.with(|x|x.borrow().join(","))).unwrap();rows+=1;
 }
 assert_eq!(rows,32);ledger.sync_all().unwrap();
}
'''

def require(ok,why):
    if not ok:raise RuntimeError(why)
def sha(raw):return hashlib.sha256(raw).hexdigest()
def pin(raw):return {"bytes":len(raw),"sha256":sha(raw)}
def canonical(obj):return json.dumps(obj,sort_keys=True,separators=(",",":"),ensure_ascii=False).encode()
def physical(path,dir=False):
    path=Path(path)
    require(path.is_absolute() and path.resolve(strict=True)==path and not path.is_symlink() and (path.is_dir() if dir else path.is_file()),"different exact physical path")
    return path
def read(path):
    return physical(path).read_bytes()
def put(path,raw):
    require(not path.exists() and not path.is_symlink(),"different fresh private evidence path")
    with path.open("xb") as handle:handle.write(raw)
def command(args,cwd,env,timeout=1200):
    return subprocess.run([str(x) for x in args],cwd=cwd,env=env,stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,stderr=subprocess.PIPE,check=False,timeout=timeout)
def git(source,*args):
    r=command(["git","--no-replace-objects","-C",source,*args],source,{"PATH":"/usr/bin:/bin","LC_ALL":"C","GIT_CONFIG_NOSYSTEM":"1"},120)
    require(r.returncode==0 and not r.stderr,"different actual pinned Git source custody")
    return r.stdout
def check_original(source,added=False):
    require(git(source,"rev-parse","HEAD").strip().decode()==ORIGINAL,"different pinned original commit")
    require(not git(source,"diff","--name-only") and not git(source,"diff","--cached","--name-only"),"original tracked source changed")
    expected=sorted([("?? "+NATIVE_WRAPPER).encode(),("?? "+NATIVE_COMMAND).encode()]) if added else []
    actual=sorted(x for x in git(source,"status","--porcelain=v1","-z","--untracked-files=all").split(b"\0") if x)
    require(actual==expected,"different exact native test-only source additions")
    for name,(size,digest) in ORIGINAL_FILES.items():
        b=read(source/name);require(pin(b)=={"bytes":size,"sha256":digest},"different exact original selected source file")
    if added:
        require(read(source/NATIVE_WRAPPER)==NATIVE_SOURCE.encode() and read(source/NATIVE_COMMAND)==NATIVE_MAIN.encode(),"different exact native fixture wrapper source")
def verify_asset_tree():
    manifest_raw=read(EVIDENCE/"manifest.json")
    require(pin(manifest_raw)==MANIFEST_PIN and sha(read(EVIDENCE/"PROVENANCE.json"))==PROVENANCE_SHA,"different exact immutable source manifest/provenance")
    m=json.loads(manifest_raw);f=m["fragment"]
    require(m["schema"]=="rg-original-node-foreach-leaf-value-ptr-iteration-fragment/v1" and m["root"]==ROOT and m["compiler_parent"]=="ab4d4e5db1dc66ea8b690cff79157cf21c37965e" and
        m["local_ir_digest"]==LOCAL_DIGEST and m["prior_rendered_fragment_digest"]==FRAGMENT_DIGEST and m["assets"]==ASSETS and len(m["controls"])==7 and all(m["controls"].values()) and
        all(m[k] is False for k in ("native_executed","rust_executed","application_authority")) and all(f[k] is False for k in ("full_go_layout","error_nilness_only","cut_implementation_authority","application_authority")) and
        f["full_root_control"] is True and f["status"]=="fragment_rendered" and len(f["cuts"])==13 and len(f["error_read_cuts"])==2 and len(f["records"])==4,
        "different actual independent original iteration source receipt")
    require(len(m["source_receipt"]["source_calls"])==31 and len(m["source_receipt"]["direct_cuts"])==13 and len(m["source_receipt"]["receipt_controls"])==5 and all(m["source_receipt"]["receipt_controls"].values()),"different exact original source call receipt")
    assets={}
    for name,digest in ASSETS.items():
        path=(DONOR if name in DONOR_FILES else EVIDENCE)/name
        raw=read(path);require(pin(raw)==digest,"different exact actual retained Rust asset")
        assets[name]=raw
    license=read(DONOR/"LICENSE-Go");require(license==read(REPO/"licenses/go-1.26.3/LICENSE") and pin(license)=={"bytes":1453,"sha256":"911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad"},"different exact reused Go SDK source license")
    return m,assets
def rust_adapter(m):
    f=m["fragment"];records={x["go_type"]:x for x in f["records"]}
    node=records["treedb.dev/internal/node.Node"];vp=records["treedb.dev/engine/page.ValuePtr"]
    require(len(node["fields"])==23 and len(vp["fields"])==3 and node["disposition"]==vp["disposition"]=="complete_checked_data_record","different complete checked logical record ABI")
    pairs={"@NODE@":node["rust_name"],"@VALUEPTR@":vp["rust_name"],"@ROOT@":f["rust_symbol"],"@RUNTIME@":""}
    names={x["go_name"]:x["rust_name"] for x in node["fields"]}
    for label,name in {"DATA":"data","PTYPE":"ptype","COUNT_FIELD":"count","META_VALID":"leafColPrefixMetaValid","META_COUNT":"leafColPrefixMetaCount","META_VALDIR":"leafColPrefixValDirStart","META_FLAGS":"leafColPrefixFlagsStart","META_PREFIX":"leafColPrefixPrefixStart","META_REVISION":"leafColPrefixRevisionStart","META_END":"leafColPrefixHeaderEnd","META_KEYS":"leafColPrefixKeysBlobBase"}.items():
        pairs["@"+label+"@"]=names[name]
    for x in vp["fields"]:pairs["@"+x["go_name"].upper()+"@"]=x["rust_name"]
    role={"Type":"TYPE","Count":"COUNT_CUT","leafColumnar":"COLUMNAR","leafPrefixCompressed":"PREFIX_COMP","leafPrefixV2":"PREFIX_V2","leafColumnarV2":"COLUMNAR_V2","leafPackedValuePtr":"PACKED","leafColumnarV2MetaOffsets":"META_OFFSETS","leafColumnarPrefixV2EnsureMeta":"ENSURE","getUint16At":"U16","DecodeValuePtr":"DECODE","DecodePackedValuePtr":"DECODE_PACKED","GetLeafValueView":"GET_VIEW"}
    require({x["declaration"]["function"] for x in f["cuts"]}==set(role),"different exact declared direct cut roster")
    for c in f["cuts"]:
        require(c["needs_independent_implementation"] is True,"different explicit caller cut boundary")
        pairs["@"+role[c["declaration"]["function"]]+"@"]=c["rust_name"]
    er={x["declaration"]["name"]:x for x in f["error_read_cuts"]}
    require(set(er)=={"ErrInvalidType","ErrCorruptedNode"} and all(x["needs_independent_implementation"] is True for x in er.values()),"different exact live error sentinel ABI")
    pairs["@READ_INVALID@"]=er["ErrInvalidType"]["rust_name"];pairs["@READ_CORRUPT@"]=er["ErrCorruptedNode"]["rust_name"]
    require(f["params"]==[{"go_type":"func(treedb.dev/engine/page.ValuePtr) error","rust_type":"crate::go_callable::Func<(crate::go_memory_types::"+vp["rust_name"]+",), crate::go_interface::InterfaceValue>"}] and
            f["results"]==[{"go_type":"error","rust_type":"crate::go_interface::InterfaceValue"}],"different exact caller callback/result ABI")
    text=RUST_DRIVER
    for key,val in pairs.items():require(key in text,"missing exact fixture ABI substitution");text=text.replace(key,val)
    require("@" not in text,"unresolved actual fixture ABI")
    return text.encode()
def cases():
    rows=[("invalid","invalid",False,"","",False),("empty","empty",False,"","",False)]
    for layout in ("legacy","columnar","prefix"):
        for packed in (False,True):
            p=layout+("-packed" if packed else "-full")
            for cb in ("all","stop","typed"):rows.append((p+"-"+cb,layout,packed,cb,"",False))
            if layout!="legacy":rows.append((p+"-alias",layout,packed,"all","",True))
            if layout=="legacy":rows.append((p+"-bad-dir",layout,packed,"all","dir",False))
            elif layout=="columnar":
                for damage in ("key","value"):rows.append((p+"-bad-"+damage,layout,packed,"all",damage,False))
            else:rows.append((p+"-bad-meta",layout,packed,"all","meta",False))
    require(len(rows)==32,"different independent synthetic case count")
    return rows
def expected(raw):
    # Independent oracle: fixed page builder inputs and isolated
    # original source branch/callback order, not native output.
    lines=raw.decode("ascii").splitlines();rows=cases()
    require(len(lines)==len(rows),"different actual synthetic 32-row input")
    output=[];ledger=[];input_pins=[]
    for line,(label,layout,packed,cb,damage,mutate) in zip(lines,rows):
        a=line.split("\t");require(len(a)==6 and a[:4]==[label,layout,str(packed).lower(),cb],"different exact synthetic native fixture row identity")
        at=int(a[4]);data=bytes.fromhex(a[5]);require(len(data)==4096 and a[5]==data.hex(),"different exact synthetic native page bytes")
        mask=int.from_bytes(data[12:14],"little");cnt=int.from_bytes(data[14:16],"little")
        n=0 if layout in ("invalid","empty") else 5
        want_type=3 if layout=="invalid" else 4
        want_flags=(0x1000 if packed else 0)|(0x4400 if layout=="columnar" else 0xe000 if layout=="prefix" else 0)
        require(mask==want_type|want_flags and cnt==n,"different actual native synthetic page format/count")
        require(at==(38 if mutate else -1),"different exact synthetic later flag mutation location")
        if mutate:require(data[at]==1,"different actual pointer flag before live alias mutation")
        input_pins.append({"label":label,**pin(data)})
        ptrs=[(0x12345678,123,0x11111111),(0x87654321+(0 if packed else 1<<32),456,0x80000001),(0xfedcba98+(0 if packed else 2<<32),789,0xfffffffe)]
        hit=[];trace=["T"];kind="nil";meta="false/0/0/0/0/0/0/0";post=-1
        if layout=="invalid":kind="invalid";trace.append("I")
        else:
            trace.append("C")
            if layout!="empty":
                trace.append("M")
                if layout=="legacy":
                    for idx in range(5):
                        trace.append("G")
                        if damage=="dir" and idx==2:kind="corrupt";break
                        if idx not in (0,2,4):continue
                        hit.append(ptrs[idx//2]);trace.append("F")
                        if cb=="stop" and len(hit)==1:kind="stop";break
                        if cb=="typed" and len(hit)==2:kind="typed";break
                else:
                    if layout=="columnar":
                        trace+=["P","W","P","O","U"]
                        if damage=="key":kind="corrupt";trace.append("R")
                    else:
                        trace+=["P","V","E"]
                        if damage=="meta":kind="corrupt"
                        else:
                            keys=int.from_bytes(data[16:18],"little");require(51<=keys<=4096,"different actual valid synthetic prefix key base")
                            meta=f"true/5/26/36/41/51/51/{keys}"
                    if kind=="nil":
                        trace.append("K")
                        for idx in (0,2,4):
                            if mutate and idx==2:continue
                            trace.append("U")
                            if idx<4:trace.append("U")
                            if damage=="value" and idx==0:kind="corrupt";trace.append("R");break
                            trace.append("Q" if packed else "D");hit.append(ptrs[idx//2]);trace.append("F")
                            if cb=="stop" and len(hit)==1:kind="stop";break
                            if cb=="typed" and len(hit)==2:kind="typed";break
                if mutate:post=3
        events=",".join(f"{x:016x}/{y:08x}/{z:08x}" for x,y,z in hit)
        output.append(f"{label}|{kind}|{events}|{post}|{meta}")
        ledger.append(label+"|"+",".join(trace))
    return ("\n".join(output)+"\n").encode(),("\n".join(ledger)+"\n").encode(),input_pins

def json_stream(raw):
    text=raw.decode("utf-8");decoder=json.JSONDecoder();i=0;rows=[]
    while i<len(text):
        while i<len(text) and text[i].isspace():i+=1
        if i==len(text):break
        obj,i=decoder.raw_decode(text,i);require(isinstance(obj,dict),"different actual Go package row");rows.append(obj)
    return rows
def go_environment(go,work):
    path=str(go.parent)+":/usr/bin:/bin"
    env={"PATH":path,"HOME":str(work/"home"),"GOPATH":str(work/"gopath"),"GOCACHE":str(work/"gocache"),"GOMODCACHE":str(work/"gomodcache"),
         "TMPDIR":str(work/"tmp"),"GOTMPDIR":str(work/"tmp"),"GOENV":"off","GOWORK":"off","GOFLAGS":"","GOEXPERIMENT":"",
         "GOOS":"linux","GOARCH":"amd64","GOAMD64":"v1","CGO_ENABLED":"0","GOTOOLCHAIN":"local","GOTELEMETRY":"off",
         "GOPROXY":"https://proxy.golang.org","GOSUMDB":"sum.golang.org","GOVCS":"*:off","GONOPROXY":"none","GOPRIVATE":"","GONOSUMDB":"","GOINSECURE":"",
         "LC_ALL":"C","TZ":"UTC"}
    for item in ("home","gopath","gocache","gomodcache","tmp"):(work/item).mkdir(mode=0o700)
    return env
def pinned_download_progress(stderr,sumrows):
    # A fresh actual module cache logs standard Go download progress.
    # Only exact path/version pairs authenticated by the original go.sum
    # may appear; a diagnostic, unknown module or warning still fails.
    if not stderr:return True
    try:lines=stderr.decode("utf-8").splitlines()
    except UnicodeDecodeError:return False
    for line in lines:
        m=re.fullmatch(r"go: downloading ([A-Za-z0-9_./!~-]+) (v[A-Za-z0-9.+~-]+)",line)
        if m is None:return False
        path,version=m.groups()
        if not any(len(row)==3 and row[0]==path and row[1] in (version,version+"/go.mod") and re.fullmatch(r"h1:[A-Za-z0-9+/]+={0,2}",row[2]) for row in sumrows):return False
    return bool(lines)
def checked_go_list(go,source,env,report):
    r=command([go,"env","GOVERSION","GOROOT"],source,env,60)
    require(r.returncode==0 and not r.stderr and r.stdout.splitlines()[0]==b"go1.26.3","different actual native Go SDK")
    goroot=physical(Path(r.stdout.splitlines()[1].decode()),True)
    require((goroot/"bin/go").resolve(strict=True)==go and Path(shutil.which("go",path=env["PATH"])).resolve(strict=True)==go,"different actual selected native Go executable")
    sumrows={tuple(x.split()) for x in read(source/"go.sum").decode().splitlines()}
    # Actual fixed receipt controls: known pinned progress passes, a
    # same path with a different version or arbitrary warning does not.
    require(pinned_download_progress(b"go: downloading github.com/tree-db/go-crc32-asm v0.1.0\n",sumrows) and not pinned_download_progress(b"go: downloading github.com/tree-db/go-crc32-asm v0.1.1\n",sumrows) and not pinned_download_progress(b"go: unexpected warning\n",sumrows),"different pinned native module progress controls")
    r=command([go,"list","-deps","-json","-mod=readonly","./cmd/rg-node-iteration-fixture"],source,env)
    report["go_list"]={"status":r.returncode,"stdout":pin(r.stdout),"stderr":pin(r.stderr)}
    require(r.returncode==0 and pinned_download_progress(r.stderr,sumrows),"native selected original package list failed")
    rows=json_stream(r.stdout)
    require(len(rows)>0 and len({x["ImportPath"] for x in rows})==len(rows) and all(not x.get("Error") and not x.get("Incomplete") and not x.get("DepsErrors") for x in rows),"different actual complete native package roster")
    by={x["ImportPath"]:x for x in rows}
    node=by["treedb.dev/internal/node"];page=by["treedb.dev/engine/page"];cmd=by["treedb.dev/cmd/rg-node-iteration-fixture"]
    require({"leaf.go","node.go","internal.go","builder.go","zz_rg_iteration_fixture.go"}<=set(node.get("GoFiles",[])) and "page.go" in page.get("GoFiles",[]) and cmd.get("GoFiles")==["main.go"],
            "different actual selected original native source files")
    modules={}
    for x in rows:
        if x.get("Standard"):
            require(x.get("Goroot") is True and Path(x["Dir"]).resolve(strict=True).is_relative_to(goroot),"different actual standard package source owner")
            continue
        m=x.get("Module");require(isinstance(m,dict) and not m.get("Replace"),"different actual selected module owner")
        if m.get("Main"):
            require(m.get("Path")=="treedb.dev" and Path(m["Dir"]).resolve(strict=True)==source and Path(x["Dir"]).resolve(strict=True).is_relative_to(source),"different actual original module owner")
        else:
            p,v=m.get("Path"),m.get("Version");require(isinstance(p,str) and isinstance(v,str) and Path(m["Dir"]).resolve(strict=True).is_relative_to(Path(env["GOMODCACHE"]).resolve(strict=True)) and
                Path(x["Dir"]).resolve(strict=True).is_relative_to(Path(m["Dir"]).resolve(strict=True)),"different actual external pinned module owner")
            sums=[line[2] for line in sumrows if len(line)==3 and line[0]==p and line[1]==v and line[2].startswith("h1:")]
            require(len(sums)==1,"different exact original go.sum external module receipt")
            modules[p+"@"+v]=sums[0]
    checked=command([go,"mod","verify"],source,env)
    report["go_mod_verify"]={"status":checked.returncode,"stdout":pin(checked.stdout),"stderr":pin(checked.stderr)}
    require(checked.returncode==0 and checked.stdout.strip()==b"all modules verified" and pinned_download_progress(checked.stderr,sumrows),"different native pinned module source verification")
    report["native_package_count"]=len(rows);report["native_external_modules"]=modules
def rust_environment(rustc,out):
    # Same isolated linker-tool PATH used in the qualified actual
    # writer/encoder runtime. No system directory enters either Rust
    # profile PATH (the hosted runner has Go in /usr/bin).
    link=out/"rust-linker";link.mkdir(mode=0o700);tools={}
    for name in ("cc","ld","as","gcc","ar","nm","ranlib","strip","objcopy"):
        found=shutil.which(name)
        if found is None and name not in ("cc","ld","as"):continue
        require(found is not None,"missing actual linker tool")
        p=Path(found).resolve(strict=True)
        require(p.is_file() and os.access(p,os.X_OK),"different actual linker executable")
        (link/name).symlink_to(p);tools[name]={"target":p,"digest":pin(p.read_bytes())}
    for name in ("rust-home","rust-tmp"):(out/name).mkdir(mode=0o700)
    env={"PATH":str(link),"HOME":str(out/"rust-home"),"TMPDIR":str(out/"rust-tmp"),"LC_ALL":"C","TZ":"UTC"}
    check_rust_linker(env,tools)
    return env,tools
def check_rust_linker(env,tools):
    link=Path(env["PATH"])
    require(shutil.which("go",path=str(link)) is None and {x.name for x in link.iterdir()}==set(tools),"Rust profile PATH unexpectedly resolves Go or different linker roster")
    for name,item in tools.items():
        p=link/name
        require(p.is_symlink() and p.resolve(strict=True)==item["target"] and pin(p.resolve(strict=True).read_bytes())==item["digest"],"different exact Rust linker tool custody")
def exact_depinfo(path,stage,expected):
    raw=read(path);first=raw.decode("utf-8").splitlines()[0]
    require(": " in first,"different exact Rust dep-info shape")
    dep=first.split(": ",1)[1].split()
    require(len(dep)==len(expected) and {str((stage/x).resolve(strict=True)) if not Path(x).is_absolute() else str(Path(x).resolve(strict=True)) for x in dep}=={str(stage/x) for x in expected},
            "different actual Go-free Rust linked source roster")
    return {"dependency_source_count":len(dep),"dep_info":pin(raw),"sources":sorted(expected)}
def check_stage(stage,assets):
    require({x.name for x in stage.iterdir()}==set(assets),"different exact staged Rust source inventory")
    for name,b in assets.items():require(read(stage/name)==b,"changed exact staged Rust source")
def checked_run(report,phase,args,cwd,env):
    r=command(args,cwd,env)
    report[phase]={"status":r.returncode,"stdout":pin(r.stdout),"stderr":pin(r.stderr)}
    return r
def main():
    parser=argparse.ArgumentParser()
    parser.add_argument("--source",required=True);parser.add_argument("--go",required=True);parser.add_argument("--rustc",required=True);parser.add_argument("--out",required=True)
    args=parser.parse_args();os.umask(0o077)
    source=physical(Path(args.source),True);go=physical(Path(args.go));rustc=physical(Path(args.rustc))
    out=Path(args.out);require(out.is_absolute() and out.parent.resolve(strict=True)==out.parent and not out.exists() and not out.is_relative_to(source),"different fresh isolated runtime work area")
    out.mkdir(mode=0o700)
    report={"schema":"rg-original-node-foreach-leaf-value-ptr-actual-runtime/v1","emitted_compiler_head":EMITTED,"original":ORIGINAL,"case_count":32,
            "outcome":"incomplete","original_compiler_replayed":False,"native_attempted":False,"native_actual_once":False,"rust_debug_executed":False,"rust_release_executed":False,
            "production_database_executed":False,"persistent_production_io":False,"full_go_layout":False,"all_direct_cut_implementations_generated":False}
    phase="asset_custody"
    try:
        m,assets=verify_asset_tree();assets=dict(assets);assets["main.rs"]=rust_adapter(m)
        stage=out/"rust-source";stage.mkdir(mode=0o700)
        for name,b in assets.items():put(stage/name,b)
        check_stage(stage,assets);report["rust_sources"]={k:pin(v) for k,v in sorted(assets.items())}
        renv,linker_tools=rust_environment(rustc,out);report["rust_path_has_go"]=False
        report["rust_linker_tools"]={n:x["digest"] for n,x in sorted(linker_tools.items())}
        version=checked_run(report,"rustc_version",[rustc,"--version"],stage,renv)
        require(version.returncode==0 and not version.stderr,"actual Rust compiler unavailable")
        bins={}
        # Build both profiles before consuming the sole native reference.
        for name,level,checks in (("debug","0","yes"),("release","3","no")):
            phase="rust_"+name+"_preflight"
            check_rust_linker(renv,linker_tools)
            binary=out/("rust-"+name);dep=out/("rust-"+name+".d")
            r=checked_run(report,phase,[rustc,"--edition=2021","-C","opt-level="+level,"-C","overflow-checks="+checks,"--emit=link,dep-info="+str(dep),"-o",binary,"main.rs"],stage,renv)
            require(r.returncode==0 and binary.is_file(),"actual Go-free Rust preflight failed")
            bins[name]=(binary,pin(read(binary)));report[phase]["binary"]=bins[name][1];report[phase].update(exact_depinfo(dep,stage,set(assets)))
        check_stage(stage,assets)
        require(all(pin(read(b))==digest for b,digest in bins.values()),"changed actual Rust preflight binaries")
        phase="original_native_source_custody";check_original(source)
        require(not (source/NATIVE_WRAPPER).exists() and not (source/NATIVE_COMMAND).parent.exists(),"different fresh native fixture additions")
        (source/NATIVE_COMMAND).parent.mkdir(mode=0o700)
        put(source/NATIVE_WRAPPER,NATIVE_SOURCE.encode());put(source/NATIVE_COMMAND,NATIVE_MAIN.encode())
        check_original(source,True)
        work=out/"native-work";work.mkdir(mode=0o700);genv=go_environment(go,work)
        phase="native_selected_package_list";checked_go_list(go,source,genv,report)
        phase="native_build";native=out/"native-reference"
        r=checked_run(report,phase,[go,"build","-mod=readonly","-trimpath","-buildvcs=false","-o",native,"./cmd/rg-node-iteration-fixture"],source,genv)
        require(r.returncode==0 and native.is_file(),"actual native original package build failed")
        report["native_binary"]=pin(read(native))
        check_original(source,True);check_stage(stage,assets)
        require(all(pin(read(b))==digest for b,digest in bins.values()),"changed preflight binaries before native execution")
        phase="native_actual_reference";fixture=out/"fixture";fixture.mkdir(mode=0o700)
        report["native_attempted"]=True
        r=checked_run(report,phase,[native,fixture],source,genv)
        require(r.returncode==0 and not r.stdout and not r.stderr,"actual native original in-memory fixture failed")
        report["native_actual_once"]=True
        input_raw=read(fixture/"INPUT.tsv");native_raw=read(fixture/"NATIVE.tsv")
        require({x.name for x in fixture.iterdir()}=={"INPUT.tsv","NATIVE.tsv"},"different actual private fixture output roster")
        require(pin(read(native))==report["native_binary"],"changed actual native binary")
        check_original(source,True)
        expect,expect_ledger,input_pins=expected(input_raw)
        report["synthetic_page_input"]=pin(input_raw);report["synthetic_pages"]=input_pins
        report["expected_output"]=pin(expect);report["native_output"]=pin(native_raw);report["expected_rust_cut_ledger"]=pin(expect_ledger)
        require(native_raw==expect,"actual native pointer order/error/cache differs from independent expected")
        check_stage(stage,assets);require(all(pin(read(b))==digest for b,digest in bins.values()),"changed Rust preflight binaries before actual execution")
        completed=[]
        for name in ("debug","release"):
            phase="rust_"+name+"_actual";binary,digest=bins[name]
            check_rust_linker(renv,linker_tools)
            require(pin(read(binary))==digest and pin(read(fixture/"INPUT.tsv"))==report["synthetic_page_input"],"changed authenticated exact Rust binary or synthetic pages")
            ledger_path=out/("rust-"+name+"-ledger.tsv")
            report["rust_"+name+"_attempted"]=True
            r=checked_run(report,phase,[binary,fixture/"INPUT.tsv",ledger_path],stage,renv)
            report["rust_"+name+"_executed"]=True
            actual_ledger=read(ledger_path) if ledger_path.is_file() and not ledger_path.is_symlink() else b""
            report[phase]["cut_ledger"]=pin(actual_ledger)
            completed.append(r.returncode==0 and not r.stderr and r.stdout==expect and actual_ledger==expect_ledger)
            require(pin(read(binary))==digest and pin(read(fixture/"INPUT.tsv"))==report["synthetic_page_input"],"changed actual Rust binary or fixture after execution")
        require(completed==[True,True],"actual Go-free Rust output or cut reach differs from independent expected/native")
        check_stage(stage,assets);check_original(source,True)
        require(pin(read(native))==report["native_binary"] and pin(read(fixture/"NATIVE.tsv"))==report["native_output"],"changed native output/reference after Rust execution")
        report["outcome"]="actual_original_node_iteration_native_and_go_free_rust_parity"
        report["all32_rows_equal"]=True;report["rust_only_cut_reach_equal"]=True;report["all_source_assets_rejoined"]=True
        # Only verified synthetic observations are public; the actual
        # native-built page bytes and all raw subprocess outputs remain private.
        report["verified_synthetic_transcript"]=native_raw.decode("ascii")
        report["verified_rust_only_cut_ledger"]=actual_ledger.decode("ascii")
        return 0
    except (RuntimeError,OSError,ValueError,KeyError,subprocess.TimeoutExpired) as e:
        report["outcome"]="bounded_fixture_integrity_or_runtime_failure"
        report["failed_phase"]=phase
        # Never publish arbitrary subprocess stderr, source paths or page
        # bytes. Fixed wrapper-level reason only, unknown digest-only.
        reason=str(e)
        if isinstance(e,RuntimeError) and re.fullmatch(r"[A-Za-z0-9 _./-]{1,160}",reason) and (reason.startswith("different exact ") or reason.startswith("different actual ") or reason.startswith("changed ") or reason.startswith("actual ") or reason.startswith("Rust profile ") or reason.startswith("native selected ") or reason.startswith("missing exact ") or reason.startswith("unresolved ")):
            report["reason"]=reason
        else:report["reason"]={**pin(reason.encode()),"omitted":True}
        return 1
    finally:
        encoded=canonical(report)+b"\n";put(out/"RESULT.json",encoded)
        print(json.dumps({"outcome":report["outcome"],"result":pin(encoded),"failed_phase":report.get("failed_phase"),"reason":report.get("reason"),
                          "native_actual_once":report["native_actual_once"],"rust_debug_executed":report["rust_debug_executed"],"rust_release_executed":report["rust_release_executed"]},sort_keys=True),flush=True)
if __name__=="__main__":sys.exit(main())
