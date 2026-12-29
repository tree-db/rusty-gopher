#!/usr/bin/env python3
"""Actual original BlockGeneric on distinct Builder fixtures, including retained generated BlockMeta short-restart caller.
The earlier real14/source proof is retained public source evidence only, never replayed.
"""
import argparse,ast,hashlib,io,json,os,re,shutil,subprocess,sys,types,zipfile
from collections import Counter
from pathlib import Path
# Exact prior independently qualified source/helper snapshot. The prior
# top-level definitions load authenticated helpers but do not run main.
prior=Path(__file__).resolve(strict=True).parent/"qualify-original-node-selected-block-executable.py"
if prior.is_symlink() or prior.resolve(strict=True)!=prior:raise ValueError("different exact physical retained BlockMeta verifier")
prior_bytes=prior.read_bytes()
if hashlib.sha1(b"blob "+str(len(prior_bytes)).encode()+b"\x00"+prior_bytes).hexdigest()!="6504c3c38baa0a295221d25d6e0ef73fb5a47de5":raise ValueError("different exact retained BlockMeta verifier")
B=types.ModuleType("authenticated_block_meta_definitions")
B.__file__=str(prior)
exec(compile(prior_bytes,str(prior),"exec"),vars(B))
for name in ("need","physical","sha","git","call","save","original_receipt","full_custody","stream_json","selected_package","verify_selected_local_tree","first_reject","bounded_json","verify_external_pins","verify_admission_package_files","verify_compact_checked_census","verified_refusal_census","exclusive","safe_reason","norm_type","common","ProbeError","COMMAND","ADDITIONS","BE","ORIGINAL_COMMIT","COMPOSE_PUBLIC_RECEIPT_SHA","RUNTIME_PINS","graph_free_boundary","bind_cut_target","bind_error_load","reject_contradictory_root_unavailable","verify_root_unavailable_contradiction","check_builder_fixture","create_authored","remove_authored","retained_public","actual_caller_runtime","check_blob","own_dir","safe_status"):
    globals()[name]=getattr(B,name)
COMPILER_COMMIT="209564fc697689f86e63417d9e89635db7aa9e29"
COMPILER_TREE="fde8400fd66941c252963fb2475fb5302379f26d"
ORIGINAL="internal/node/leaf.go"
FILE_SHA="a44ac8d7febe22c1e43b72370db5089d855f072af3b50477694dff11000859e0"
ORIGINAL_ID="go.method/v1:treedb.dev/internal/node#Node.searchLeafColumnarPrefixV2BlockGeneric"
ROOT_SHA="c93f8dce26ae100a798045f695227db3551c044c2d5490a556525a4415f02eaf"
SITES=json.loads("[{\"name\":\"len\",\"start\":67035,\"end\":67050,\"text\":\"len(restartKey)\"},{\"name\":\"sharedPrefixLen\",\"start\":67066,\"end\":67101,\"text\":\"sharedPrefixLen(restartKey, target)\"},{\"name\":\"int\",\"start\":67193,\"end\":67210,\"text\":\"int(blockStart+1)\"},{\"name\":\"len\",\"start\":67277,\"end\":67286,\"text\":\"len(data)\"},{\"name\":\"len\",\"start\":67332,\"end\":67341,\"text\":\"len(data)\"},{\"name\":\"int\",\"start\":67399,\"end\":67436,\"text\":\"int(getUint16At(data, nextKeyDirOff))\"},{\"name\":\"getUint16At\",\"start\":67403,\"end\":67435,\"text\":\"getUint16At(data, nextKeyDirOff)\"},{\"name\":\"len\",\"start\":67525,\"end\":67534,\"text\":\"len(data)\"},{\"name\":\"len\",\"start\":67597,\"end\":67606,\"text\":\"len(data)\"},{\"name\":\"int\",\"start\":67665,\"end\":67698,\"text\":\"int(getUint16At(data, prefixOff))\"},{\"name\":\"getUint16At\",\"start\":67669,\"end\":67697,\"text\":\"getUint16At(data, prefixOff)\"},{\"name\":\"len\",\"start\":68095,\"end\":68106,\"text\":\"len(suffix)\"},{\"name\":\"sharedPrefixLen\",\"start\":68235,\"end\":68265,\"text\":\"sharedPrefixLen(suffix, tTail)\"},{\"name\":\"len\",\"start\":68278,\"end\":68289,\"text\":\"len(suffix)\"},{\"name\":\"len\",\"start\":68305,\"end\":68315,\"text\":\"len(tTail)\"},{\"name\":\"len\",\"start\":68409,\"end\":68420,\"text\":\"len(suffix)\"},{\"name\":\"len\",\"start\":68449,\"end\":68459,\"text\":\"len(tTail)\"},{\"name\":\"len\",\"start\":68584,\"end\":68595,\"text\":\"len(suffix)\"}]")
GENERIC_SOURCE_GEOMETRY=json.loads("{\"guards\":[{\"start\":66598,\"end\":66660,\"text\":\"if blockStart+1 >= blockEnd\"},{\"start\":67289,\"end\":67462,\"text\":\"if idx+1 < count\"},{\"start\":67311,\"end\":67386,\"text\":\"if nextKeyDirOff+2 > len(data)\"},{\"start\":67465,\"end\":67577,\"text\":\"if curStart < keysBlobBase || curEnd < curStart || curEnd > len(data)\"},{\"start\":67580,\"end\":67649,\"text\":\"if prefixOff+2 > len(data)\"},{\"start\":67773,\"end\":67841,\"text\":\"if prefixLen > prevKeyLen\"},{\"start\":67844,\"end\":68122,\"text\":\"if prefixLen > matchedLen\"},{\"start\":68268,\"end\":68436,\"text\":\"if lcp == len(suffix)\"},{\"start\":68295,\"end\":68348,\"text\":\"if lcp == len(tTail)\"},{\"start\":68439,\"end\":68491,\"text\":\"if lcp == len(tTail)\"},{\"start\":68494,\"end\":68611,\"text\":\"if suffix[lcp] < tTail[lcp]\"}],\"ret\":[[66630,66657],[67348,67381],[67540,67573],[67612,67645],[67804,67837],[68322,68343],[68465,68487],[68614,68636],[68642,68669]],\"cont\":[68110,68424,68599],\"loop\":{\"start\":67214,\"end\":68639},\"guard\":[{\"start\":66598,\"end\":66660,\"text\":\"if blockStart+1 >= blockEnd\",\"logical\":0,\"logicalSpans\":[],\"logicalToken\":null},{\"start\":67289,\"end\":67462,\"text\":\"if idx+1 < count\",\"logical\":0,\"logicalSpans\":[],\"logicalToken\":null},{\"start\":67311,\"end\":67386,\"text\":\"if nextKeyDirOff+2 > len(data)\",\"logical\":0,\"logicalSpans\":[],\"logicalToken\":null},{\"start\":67465,\"end\":67577,\"text\":\"if curStart < keysBlobBase || curEnd < curStart || curEnd > len(data)\",\"logical\":2,\"logicalSpans\":[[67468,67512],[67468,67534]],\"logicalToken\":\"||\"},{\"start\":67580,\"end\":67649,\"text\":\"if prefixOff+2 > len(data)\",\"logical\":0,\"logicalSpans\":[],\"logicalToken\":null},{\"start\":67773,\"end\":67841,\"text\":\"if prefixLen > prevKeyLen\",\"logical\":0,\"logicalSpans\":[],\"logicalToken\":null},{\"start\":67844,\"end\":68122,\"text\":\"if prefixLen > matchedLen\",\"logical\":0,\"logicalSpans\":[],\"logicalToken\":null},{\"start\":68268,\"end\":68436,\"text\":\"if lcp == len(suffix)\",\"logical\":0,\"logicalSpans\":[],\"logicalToken\":null},{\"start\":68295,\"end\":68348,\"text\":\"if lcp == len(tTail)\",\"logical\":0,\"logicalSpans\":[],\"logicalToken\":null},{\"start\":68439,\"end\":68491,\"text\":\"if lcp == len(tTail)\",\"logical\":0,\"logicalSpans\":[],\"logicalToken\":null},{\"start\":68494,\"end\":68611,\"text\":\"if suffix[lcp] < tTail[lcp]\",\"logical\":0,\"logicalSpans\":[],\"logicalToken\":null}],\"initSpan\":[67225,67239],\"statements\":43}")
MATRIX=json.loads("{\"fixtures\":{\"variable\":[\"616130\",\"61613030\",\"6161303178\",\"616132\",\"6162\",\"62\",\"6261\"],\"higher\":[\"616100\",\"61617f\",\"616180\",\"6161ff\",\"6162\"],\"larger\":[\"702f3030\",\"702f3031\",\"702f3032\",\"702f3033\",\"702f3034\",\"702f3035\",\"702f3036\",\"702f3037\",\"702f3038\",\"702f3039\",\"702f3130\",\"702f3131\",\"702f3132\",\"702f3133\",\"702f3134\",\"702f3135\",\"702f3136\",\"702f3137\",\"702f3138\",\"702f3139\"]},\"cases\":[{\"name\":\"empty_single\",\"fixture\":\"variable\",\"target\":\"616131\",\"start\":0,\"end\":1},{\"name\":\"prefix_continues\",\"fixture\":\"variable\",\"target\":\"616131\",\"start\":0,\"end\":7},{\"name\":\"first_exact\",\"fixture\":\"variable\",\"target\":\"61613030\",\"start\":0,\"end\":7},{\"name\":\"suffix_exhaustion_continue\",\"fixture\":\"variable\",\"target\":\"6161303030\",\"start\":0,\"end\":7},{\"name\":\"byte_less_continue\",\"fixture\":\"variable\",\"target\":\"61613032\",\"start\":0,\"end\":7},{\"name\":\"target_tail_exhausted\",\"fixture\":\"variable\",\"target\":\"61613031\",\"start\":0,\"end\":7},{\"name\":\"next_greater\",\"fixture\":\"variable\",\"target\":\"616133\",\"start\":0,\"end\":7},{\"name\":\"selected_exhaustion\",\"fixture\":\"variable\",\"target\":\"7a\",\"start\":0,\"end\":7},{\"name\":\"unsigned_byte_before\",\"fixture\":\"higher\",\"target\":\"61617e\",\"start\":0,\"end\":5},{\"name\":\"unsigned_byte_after\",\"fixture\":\"higher\",\"target\":\"616181\",\"start\":0,\"end\":5},{\"name\":\"nonzero_restart_exact\",\"fixture\":\"larger\",\"target\":\"702f3137\",\"start\":16,\"end\":20},{\"name\":\"nonzero_restart_insert\",\"fixture\":\"larger\",\"target\":\"702f313778\",\"start\":16,\"end\":20},{\"name\":\"nonzero_restart_exhaust\",\"fixture\":\"larger\",\"target\":\"702f3230\",\"start\":16,\"end\":20},{\"name\":\"directory_extent\",\"fixture\":\"variable\",\"target\":\"616131\",\"start\":0,\"end\":7},{\"name\":\"directory_inversion\",\"fixture\":\"variable\",\"target\":\"616131\",\"start\":0,\"end\":7},{\"name\":\"directory_end_outside_page\",\"fixture\":\"variable\",\"target\":\"616131\",\"start\":0,\"end\":7},{\"name\":\"prefix_extent\",\"fixture\":\"variable\",\"target\":\"616131\",\"start\":0,\"end\":7},{\"name\":\"prefix_excess\",\"fixture\":\"variable\",\"target\":\"616131\",\"start\":0,\"end\":7},{\"name\":\"short_restart_BlockWithMeta\",\"fixture\":\"variable\",\"target\":\"616131\",\"start\":0,\"end\":7}]}")
NATIVE_OBSERVER="package node\n// Held future native witness, only after root scope. Original Builder and\n// both selected original methods are called unmodified; streams private.\nimport (\n \"bytes\"\n \"encoding/binary\"\n \"encoding/hex\"\n \"fmt\"\n \"io\"\n \"treedb.dev/engine/page\"\n)\ntype dotGenericCase struct {name,fixture,target string;start,end uint16}\nvar dotGenericCases=[]dotGenericCase{\n {\"empty_single\",\"variable\",\"616131\",0,1},\n {\"prefix_continues\",\"variable\",\"616131\",0,7},\n {\"first_exact\",\"variable\",\"61613030\",0,7},\n {\"suffix_exhaustion_continue\",\"variable\",\"6161303030\",0,7},\n {\"byte_less_continue\",\"variable\",\"61613032\",0,7},\n {\"target_tail_exhausted\",\"variable\",\"61613031\",0,7},\n {\"next_greater\",\"variable\",\"616133\",0,7},\n {\"selected_exhaustion\",\"variable\",\"7a\",0,7},\n {\"unsigned_byte_before\",\"higher\",\"61617e\",0,5},\n {\"unsigned_byte_after\",\"higher\",\"616181\",0,5},\n {\"nonzero_restart_exact\",\"larger\",\"702f3137\",16,20},\n {\"nonzero_restart_insert\",\"larger\",\"702f313778\",16,20},\n {\"nonzero_restart_exhaust\",\"larger\",\"702f3230\",16,20},\n {\"directory_extent\",\"variable\",\"616131\",0,7},\n {\"directory_inversion\",\"variable\",\"616131\",0,7},\n {\"directory_end_outside_page\",\"variable\",\"616131\",0,7},\n {\"prefix_extent\",\"variable\",\"616131\",0,7},\n {\"prefix_excess\",\"variable\",\"616131\",0,7},\n {\"short_restart_BlockWithMeta\",\"variable\",\"616131\",0,7},\n}\nvar dotGenericFixtures=map[string][]string{\n \"variable\":{\"616130\",\"61613030\",\"6161303178\",\"616132\",\"6162\",\"62\",\"6261\"},\n \"higher\":{\"616100\",\"61617f\",\"616180\",\"6161ff\",\"6162\"},\n \"larger\":{\"702f3030\",\"702f3031\",\"702f3032\",\"702f3033\",\"702f3034\",\"702f3035\",\"702f3036\",\"702f3037\",\"702f3038\",\"702f3039\",\"702f3130\",\"702f3131\",\"702f3132\",\"702f3133\",\"702f3134\",\"702f3135\",\"702f3136\",\"702f3137\",\"702f3138\",\"702f3139\"},\n}\nfunc dotGenericKey(s string) []byte {\n b,e:=hex.DecodeString(s); if e!=nil { panic(\"invalid synthetic key literal\") };return b\n}\nfunc dotGenericFixture(name string)(*Node,int,int,uint16){\n // Use untouched original Builder with actual prefix-columnar flags.\n data:=make([]byte,page.PageSize)\n b:=NewBuilderWithOptions(data,page.PageTypeLeaf,BuilderOptions{LeafPrefixCompression:true,LeafColumnar:true})\n for _,key:=range dotGenericFixtures[name] {\n  if err:=b.AddLeafEntry(dotGenericKey(key),[]byte(\"v\"),0,page.ValuePtr{});err!=nil {panic(\"synthetic original Builder rejected row\")}\n }\n n:=b.Finish()\n if n==nil||n.Count()!=uint16(len(dotGenericFixtures[name]))||n.Type()!=page.PageTypeLeaf {panic(\"different synthetic native leaf\")}\n if err:=n.leafColumnarPrefixV2EnsureMeta();err!=nil {panic(\"different synthetic prefix metadata\")}\n if n.leafColPrefixPrefixStart!=NodeHeaderSize+5*int(n.Count()) {panic(\"different native fixture prefix geometry\")}\n return n,n.leafColPrefixKeysBlobBase,n.leafColPrefixPrefixStart,n.Count()\n}\n\nfunc DotBlockGenericProbe(w io.Writer)error{\n raws:=map[string][]byte{}\n for _,name:=range []string{\"variable\",\"higher\",\"larger\"}{\n  n,k,p,c:=dotGenericFixture(name);raws[name]=append([]byte(nil),n.data...)\n  if _,e:=fmt.Fprintf(w,\"F %s %d %d %d %x\\n\",name,k,p,c,n.data);e!=nil{return e}\n }\n for _,r:=range dotGenericCases{\n  n,k,p,c:=dotGenericFixture(r.fixture);if !bytes.Equal(n.data,raws[r.fixture]){panic(\"different original fixture\")}\n  data:=n.data\n  if r.name==\"directory_inversion\"||r.name==\"directory_end_outside_page\"||r.name==\"prefix_excess\"{data=make([]byte,len(n.data));copy(data,n.data)}\n  dir:=NodeHeaderSize+2*int(r.start)\n  begin:=int(binary.LittleEndian.Uint16(data[dir:]))\n  restartEnd:=len(data);if r.start+1<c{restartEnd=int(binary.LittleEndian.Uint16(data[dir+2:]))}\n  restart:=data[begin:restartEnd]\n  decodedTarget:=dotGenericKey(r.target);target:=make([]byte,len(decodedTarget));copy(target,decodedTarget)\n  if bytes.Compare(restart,target)>=0{panic(\"invalid synthetic fallback precondition\")}\n  switch r.name{\n  case \"directory_extent\":dir=len(data)-4\n  case \"directory_inversion\":\n   binary.LittleEndian.PutUint16(data[dir+4:],uint16(restartEnd-1))\n  case \"directory_end_outside_page\":\n   if restartEnd>len(data)||restartEnd<k{panic(\"wrong preceding corruption guard operands\")}\n   binary.LittleEndian.PutUint16(data[dir+4:],uint16(len(data)+1))\n  case \"prefix_extent\":p=len(data)\n  case \"prefix_excess\":binary.LittleEndian.PutUint16(data[p+2*int(r.start+1):],uint16(len(restart)+1))\n  }\n  db,tb,rb,nb:=append([]byte(nil),data...),append([]byte(nil),target...),append([]byte(nil),restart...),append([]byte(nil),n.data...)\n  ld,cd,lt,ct,lr,cr:=len(data),cap(data),len(target),cap(target),len(restart),cap(restart)\n  typ,count,base,prefix:=n.ptype,n.count,n.leafColPrefixKeysBlobBase,n.leafColPrefixPrefixStart\n  var idx uint16;var found bool;var e error\n  if r.name==\"short_restart_BlockWithMeta\"{\n   if len(restart)>=8||len(restart)!=len(target){panic(\"different negative common-length control\")}\n   idx,found,e=n.searchLeafColumnarPrefixV2BlockWithMeta(data,c,k,p,r.start,r.end,target)\n  }else{idx,found,e=n.searchLeafColumnarPrefixV2BlockGeneric(data,c,k,p,r.start,r.end,dir,restart,restartEnd,target)}\n  code:=0;if e==ErrCorruptedNode{code=1}else if e!=nil{code=2}\n  unchanged:=len(data)==ld&&cap(data)==cd&&len(target)==lt&&cap(target)==ct&&len(restart)==lr&&cap(restart)==cr&&\n   bytes.Equal(db,data)&&bytes.Equal(tb,target)&&bytes.Equal(rb,restart)&&bytes.Equal(nb,n.data)&&n.ptype==typ&&n.count==count&&\n   n.leafColPrefixKeysBlobBase==base&&n.leafColPrefixPrefixStart==prefix\n  if _,er:=fmt.Fprintf(w,\"R %s %d %t %d %t %d %d\\n\",r.name,idx,found,code,unchanged,ld,cd);er!=nil{return er}\n }\n return nil\n}\n"
RUST_DRIVER="#![allow(non_camel_case_types,non_snake_case,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]\nmod go_memory;\nmod go_memory_types;\nmod go_callable;\nmod go_interface;\nmod go_interface_std;\nmod go_fmt_scalar;\nmod go_root_cut_abi;\nmod go_root_observation_abi;\nmod leaf_compare_root;\nmod leaf_compare_types;\nmod node_get16_root;\nmod be16;\nmod be32;\nmod be64;\nmod compose_root;\n@RUNTIME@\nmod root;\nmod block_meta_root;\nmod block_meta_cut_abi;\nuse go_memory::{Ptr,Slice};\nuse go_memory_types::@NODE@ as Node;\nuse go_interface::{BoxBuilder,EqualityFault,InterfaceValue,TypeInfo,TypeKey,MethodKey};\nuse std::{cell::RefCell,rc::Rc};\ntype Marker=Option<Rc<u8>>;\nconst ERR_TYPE:TypeInfo=TypeInfo{key:TypeKey(0x381ac091),name:\"synthetic canonical corrupt marker\",comparable:true};\nconst ERR_METHOD:MethodKey=MethodKey(0x381ac092);\nfn marker()->InterfaceValue {\n BoxBuilder::new(ERR_TYPE,Some(Rc::new(1u8)),&[ERR_METHOD]).method(ERR_METHOD,|_:&Marker,():()|b\"corrupt\".to_vec())\n .comparable(|a,b|Ok::<bool,EqualityFault>(match(a,b){(None,None)=>true,(Some(x),Some(y))=>Rc::ptr_eq(x,y),_=>false}))\n .key_validator(|_|Ok::<(),EqualityFault>(())).finish()\n}\n#[derive(Clone,Default,Debug,PartialEq,Eq)]\nstruct Ledger{get16:u32,compare:u32,be64:u32,compose:u32,fallback:u32,live_err:u32,compose_be16:u32,compose_be32:u32,compose_be64:u32}\nthread_local!{\n static BAD:InterfaceValue=marker();\n static ROOT_LEDGER:RefCell<Ledger>=RefCell::new(Ledger::default());\n static GENERIC_LEDGER:RefCell<[u32;3]>=RefCell::new([0;3]);\n static ACTIVE:RefCell<Ptr<Node>>=RefCell::new(Ptr::default());\n static ACTIVE_DATA:RefCell<Option<Slice<u8>>>=RefCell::new(None);\n static ACTIVE_QUERY:RefCell<Option<Slice<u8>>>=RefCell::new(None);\n}\nfn bad()->InterfaceValue{BAD.with(Clone::clone)}\nstruct ComposeCuts;\nimpl go_root_observation_abi::RootCuts for ComposeCuts{\n fn cut_g_getUint16BEAt_47eb89f7e92d9960(a:Slice<u8>,off:i64)->u16{ROOT_LEDGER.with(|x|x.borrow_mut().compose_be16+=1);be16::s_1_g_getUint16BEAt(a,off)}\n fn cut_g_getUint32BEAt_27f39c5d07f6c73e(a:Slice<u8>,off:i64)->u32{ROOT_LEDGER.with(|x|x.borrow_mut().compose_be32+=1);be32::s_1_g_getUint32BEAt(a,off)}\n fn cut_g_getUint64BEAt_ae75635e0b1bcfda(a:Slice<u8>,off:i64)->u64{ROOT_LEDGER.with(|x|x.borrow_mut().compose_be64+=1);be64::s_1_g_getUint64BEAt(a,off)}\n}\n\nfn require_same(a:&Slice<u8>,b:&Slice<u8>){\n assert_eq!(descriptor(a),descriptor(b));if a.len()>0{assert!(a.index_place(0).address().same(&b.index_place(0).address()));}\n}\nfn require_view(a:&Slice<u8>,b:&Slice<u8>){\n assert!(!a.is_nil()&&!b.is_nil()&&a.len()>=0&&a.cap()>=a.len()&&a.cap()<=b.cap());\n let off=b.cap()-a.cap();assert!(off<=b.len()&&off+a.len()<=b.len());\n assert_eq!(a.to_vec(),b.view(Some(off),Some(off+a.len()),None).to_vec());\n if a.len()>0{assert!(a.index_place(0).address().same(&b.index_place(off).address()));}\n}\nfn require_data(a:&Slice<u8>){ACTIVE_DATA.with(|x|require_same(a,x.borrow().as_ref().unwrap()));}\nfn require_query(a:&Slice<u8>){ACTIVE_QUERY.with(|x|require_same(a,x.borrow().as_ref().unwrap()));}\nstruct GenericCuts;\nimpl go_root_cut_abi::RootCuts for GenericCuts{\n fn @GET16_CUT@(a:Slice<u8>,off:i64)->u16{require_data(&a);GENERIC_LEDGER.with(|x|x.borrow_mut()[0]+=1);node_get16_root::s_1_g_getUint16At(a,off)}\n fn @PREFIX_CUT@(a:Slice<u8>,b:Slice<u8>)->i64{\n  ACTIVE_DATA.with(|x|require_view(&a,x.borrow().as_ref().unwrap()));ACTIVE_QUERY.with(|x|require_view(&b,x.borrow().as_ref().unwrap()));\n  GENERIC_LEDGER.with(|x|x.borrow_mut()[1]+=1);\n  // Explicit bounded hand sharedPrefixLen: read-only lexical comparison.\n  let n=a.len().min(b.len());for i in 0..n{if a.get(i)!=b.get(i){return i;}}n\n }\n fn @ERROR_CUT@()->InterfaceValue{GENERIC_LEDGER.with(|x|x.borrow_mut()[2]+=1);bad()}\n}\nstruct MetaCuts;\nimpl block_meta_cut_abi::RootCuts for MetaCuts{\n fn read_error_17()->InterfaceValue{ROOT_LEDGER.with(|x|x.borrow_mut().live_err+=1);bad()}\n fn cut_21(a:Slice<u8>,off:i64)->u16{require_data(&a);ROOT_LEDGER.with(|x|x.borrow_mut().get16+=1);node_get16_root::s_1_g_getUint16At(a,off)}\n fn cut_29(a:Slice<u8>,b:Slice<u8>)->i64{ACTIVE_DATA.with(|x|require_view(&a,x.borrow().as_ref().unwrap()));require_query(&b);ROOT_LEDGER.with(|x|x.borrow_mut().compare+=1);leaf_compare_root::s_1_g_compareLeafKey(a,b)}\n fn cut_35(a:Slice<u8>,off:i64)->u64{ROOT_LEDGER.with(|x|x.borrow_mut().be64+=1);be64::s_1_g_getUint64BEAt(a,off)}\n fn cut_51(prev:u64,a:Slice<u8>,off:i64,suffix:i64)->u64{ROOT_LEDGER.with(|x|x.borrow_mut().compose+=1);compose_root::s_1_g_composePrefixVirtualKeyU64At::<ComposeCuts>(prev,a,off,suffix)}\n fn cut_52(n:Ptr<Node>,a:Slice<u8>,count:u16,base:i64,prefix:i64,start:u16,end:u16,restart_dir:i64,restart:Slice<u8>,restart_end:i64,target:Slice<u8>)->(u16,bool,InterfaceValue){\n  assert!(ACTIVE.with(|x|n.same(&*x.borrow())));require_data(&a);require_query(&target);require_view(&restart,&a);\n  ROOT_LEDGER.with(|x|x.borrow_mut().fallback+=1);\n  root::@ROOT@::<GenericCuts>(n,a,count,base,prefix,start,end,restart_dir,restart,restart_end,target)\n }\n}\nfn decode_hex(s:&str)->Vec<u8>{\n assert!(s.len()%2==0&&s.is_ascii());\n (0..s.len()).step_by(2).map(|i|u8::from_str_radix(&s[i..i+2],16).unwrap()).collect()\n}\nfn set16(a:&Slice<u8>,off:i64,v:u16){let b=v.to_le_bytes();a.set(off,b[0]);a.set(off+1,b[1]);}\nfn read16(a:&Slice<u8>,off:i64)->u16{u16::from_le_bytes([a.get(off),a.get(off+1)])}\nfn descriptor(x:&Slice<u8>)->(bool,i64,i64,Vec<u8>){(x.is_nil(),x.len(),x.cap(),x.to_vec())}\nfn main(){\n let fixture_path=std::env::args().nth(1).expect(\"private fixture input\");\n let input=std::fs::read_to_string(fixture_path).unwrap();\n let mut fixtures=std::collections::BTreeMap::new();\n for l in input.lines(){\n  let p:Vec<_>=l.split_ascii_whitespace().collect();assert_eq!(p.len(),6);assert_eq!(p[0],\"F\");\n  let base=p[2].parse::<i64>().unwrap();let prefix=p[3].parse::<i64>().unwrap();let count=p[4].parse::<u16>().unwrap();\n  let raw=decode_hex(p[5]);assert_eq!(raw.len(),4096);assert!(fixtures.insert(p[1].to_owned(),(base,prefix,count,raw)).is_none());\n }\n assert_eq!(fixtures.len(),3);\n let cases=[\n (\"empty_single\",\"variable\",\"616131\",0u16,1u16),\n (\"prefix_continues\",\"variable\",\"616131\",0u16,7u16),\n (\"first_exact\",\"variable\",\"61613030\",0u16,7u16),\n (\"suffix_exhaustion_continue\",\"variable\",\"6161303030\",0u16,7u16),\n (\"byte_less_continue\",\"variable\",\"61613032\",0u16,7u16),\n (\"target_tail_exhausted\",\"variable\",\"61613031\",0u16,7u16),\n (\"next_greater\",\"variable\",\"616133\",0u16,7u16),\n (\"selected_exhaustion\",\"variable\",\"7a\",0u16,7u16),\n (\"unsigned_byte_before\",\"higher\",\"61617e\",0u16,5u16),\n (\"unsigned_byte_after\",\"higher\",\"616181\",0u16,5u16),\n (\"nonzero_restart_exact\",\"larger\",\"702f3137\",16u16,20u16),\n (\"nonzero_restart_insert\",\"larger\",\"702f313778\",16u16,20u16),\n (\"nonzero_restart_exhaust\",\"larger\",\"702f3230\",16u16,20u16),\n (\"directory_extent\",\"variable\",\"616131\",0u16,7u16),\n (\"directory_inversion\",\"variable\",\"616131\",0u16,7u16),\n (\"directory_end_outside_page\",\"variable\",\"616131\",0u16,7u16),\n (\"prefix_extent\",\"variable\",\"616131\",0u16,7u16),\n (\"prefix_excess\",\"variable\",\"616131\",0u16,7u16),\n (\"short_restart_BlockWithMeta\",\"variable\",\"616131\",0u16,7u16),\n ];\n for (label,fixture,target_hex,start,end) in cases{\n  let(base,prefix,count,raw)=fixtures.get(fixture).unwrap();let(base,prefix,count)=(*base,*prefix,*count);\n  let page=Slice::literal(raw.clone());let ptype=u16::from_le_bytes([raw[12],raw[13]])&0x003f;\n  let n=Ptr::new(Node{\n   f_0_g_data:page.clone(),f_1_g_count:count,f_2_g_ptype:ptype,f_11_g_leafColPrefixMetaValid:true,f_12_g_leafColPrefixMetaCount:count,\n   f_13_g_leafColPrefixValDirStart:16+i64::from(count)*2,f_14_g_leafColPrefixFlagsStart:16+i64::from(count)*4,f_15_g_leafColPrefixPrefixStart:prefix,\n   f_16_g_leafColPrefixRevisionStart:16+i64::from(count)*7,f_17_g_leafColPrefixHeaderEnd:16+i64::from(count)*7,f_18_g_leafColPrefixKeysBlobBase:base,\n   ..Node::default()\n  });\n  ACTIVE.with(|x|*x.borrow_mut()=n.clone());\n  let data=if [\"directory_inversion\",\"directory_end_outside_page\",\"prefix_excess\"].contains(&label){Slice::literal(raw.clone())}else{page.clone()};\n  let mut dir=16+2*i64::from(start);let mut prefix_arg=prefix;\n  let begin=i64::from(read16(&data,dir));let restart_end=if start+1<count{i64::from(read16(&data,dir+2))}else{data.len()};\n  let restart=data.view(Some(begin),Some(restart_end),None);let target=Slice::literal(decode_hex(target_hex));\n  assert!(restart.to_vec()<target.to_vec());\n  match label{\n   \"directory_extent\"=>dir=data.len()-4,\n   \"directory_inversion\"=>set16(&data,dir+4,u16::try_from(restart_end-1).unwrap()),\n   \"directory_end_outside_page\"=>{assert!(restart_end>=base&&restart_end<=data.len());set16(&data,dir+4,u16::try_from(data.len()+1).unwrap());},\n   \"prefix_extent\"=>prefix_arg=data.len(),\n   \"prefix_excess\"=>set16(&data,prefix+2*i64::from(start+1),u16::try_from(restart.len()+1).unwrap()),\n   _=>{}\n  }\n  let before=(descriptor(&data),descriptor(&target),descriptor(&restart),descriptor(&page));\n  let cached=n.deref_place().load();\n  ACTIVE_DATA.with(|x|*x.borrow_mut()=Some(data.clone()));ACTIVE_QUERY.with(|x|*x.borrow_mut()=Some(target.clone()));\n  ROOT_LEDGER.with(|x|*x.borrow_mut()=Ledger::default());GENERIC_LEDGER.with(|x|*x.borrow_mut()=[0;3]);\n  let(idx,found,e)=if label==\"short_restart_BlockWithMeta\"{\n   assert!(restart.len()<8&&restart.len()==target.len());\n   block_meta_root::s_1_g_searchLeafColumnarPrefixV2BlockWithMeta::<MetaCuts>(n.clone(),data.clone(),count,base,prefix_arg,start,end,target.clone())\n  }else{root::@ROOT@::<GenericCuts>(n.clone(),data.clone(),count,base,prefix_arg,start,end,dir,restart.clone(),restart_end,target.clone())};\n  let code=if e.is_nil(){0}else if BAD.with(|x|e.go_equal(x).unwrap()){1}else{2};\n  let got=n.deref_place().load();\n  let unchanged=before==(descriptor(&data),descriptor(&target),descriptor(&restart),descriptor(&page))&&descriptor(&got.f_0_g_data)==descriptor(&cached.f_0_g_data)&&\n   got.f_1_g_count==cached.f_1_g_count&&got.f_2_g_ptype==cached.f_2_g_ptype&&got.f_18_g_leafColPrefixKeysBlobBase==cached.f_18_g_leafColPrefixKeysBlobBase&&got.f_15_g_leafColPrefixPrefixStart==cached.f_15_g_leafColPrefixPrefixStart&&\n   got.f_11_g_leafColPrefixMetaValid==cached.f_11_g_leafColPrefixMetaValid&&got.f_12_g_leafColPrefixMetaCount==cached.f_12_g_leafColPrefixMetaCount&&got.f_13_g_leafColPrefixValDirStart==cached.f_13_g_leafColPrefixValDirStart&&got.f_14_g_leafColPrefixFlagsStart==cached.f_14_g_leafColPrefixFlagsStart&&got.f_16_g_leafColPrefixRevisionStart==cached.f_16_g_leafColPrefixRevisionStart&&got.f_17_g_leafColPrefixHeaderEnd==cached.f_17_g_leafColPrefixHeaderEnd;\n  let g=GENERIC_LEDGER.with(|x|*x.borrow());let m=ROOT_LEDGER.with(|x|x.borrow().clone());\n  println!(\"R {} {} {} {} {} {} {} {} {} {} {} {} {} {} {} {} {} {} {}\",label,idx,found,code,unchanged,data.len(),data.cap(),g[0],g[1],g[2],m.get16,m.compare,m.be64,m.compose,m.fallback,m.live_err,m.compose_be16,m.compose_be32,m.compose_be64);\n  ACTIVE.with(|x|*x.borrow_mut()=Ptr::default());ACTIVE_DATA.with(|x|assert!(x.borrow_mut().take().is_some()));ACTIVE_QUERY.with(|x|assert!(x.borrow_mut().take().is_some()));\n }\n}\n"
REAL14_DIR=Path("evidence/treedb-original-lower-generated-block-with-meta-2026-12-29")
BLOCK_META_DIR=Path("evidence/treedb-original-node-block-with-meta-executable-2026-12-29")
REAL14_PROVENANCE_PIN=("12446","a463436e4eb9860953818ac1f625513bc81dbd0b5eb235f54c91cbae474aeeb7")
REAL14_PINS=json.loads("{\"lower_adapter.rs\":[22033,\"fe697fd8b197302c6a352c08f86aa65894dab485af410a7a968bef9cb5934503\"],\"node_leaf_revisions_root.rs\":[1562,\"403fab688d42841952dc86a772d7a694f527f976f03e64c3c6737788ddfe3862\"],\"leaf_revisions_cut_abi.rs\":[281,\"f62c1ac63ee45f420ccd844104f8138ac0690aca40655104fb889f9ecbc600df\"],\"node_rawflags_root.rs\":[849,\"7e8e60f2a848c580de95a9fa810013a673d2d0d80fc782212e96871918d32188\"],\"rawflags_cut_abi.rs\":[262,\"435421778bb08f17a42497574dd24292bdd9489e28c1418ea0240d01fa99c1ee\"],\"RESULT.json\":[1718,\"888d356d62caa754b0c5d905e9c798a36be7588868f9f1162f8aa4e1c8989ea6\"],\"composition-source-custody.json\":[7964,\"23ea6c359b579dd08cbd41edb232bafe47aa5147a703898d99bee076b58fa24a\"]}")
BLOCK_META_PINS={"root.rs":(29939,"55a72f5570e7227c3606481d90fe4c7702ebae938fde46e62eccd83cf7e4b807"),
 "go_root_cut_abi.rs":(750,"dcd268645ca7ae8be4fbd9970b37fd38af2ebfcb6147af7ddbd93da4346bb327"),
 "go_memory_types.rs":(1718,"eae72aa2fcbdaa6933ac966855da8794ea7d09c33c46d20bc531bfa25ccb114b"),
 "PUBLIC_RESULT.json":(6264,"97ac001c12e98313bfc13ed9e6203c2d41e632395c5faa065aac1cdcbec54620")}
def verify_real14_public(candidate):
    assets={name:check_blob(candidate,REAL14_DIR/name,*pin) for name,pin in REAL14_PINS.items()}
    provenance=check_blob(candidate,REAL14_DIR/"PROVENANCE.json",int(REAL14_PROVENANCE_PIN[0]),REAL14_PROVENANCE_PIN[1])
    proof=json.loads(provenance);result=json.loads(assets["RESULT.json"]);custody=json.loads(assets["composition-source-custody.json"])
    need(proof["schema"]=="rg-original-real14-public-source-custody/v1" and proof["historical_actual"]["head"]=="27323cae864f5548169551c235bf01c7360f0d6c" and
         proof["historical_actual"]["run"]==52427207098 and proof["historical_actual"]["job"]==162177559478 and proof["retained_public_files"]==REAL14_PINS and
         proof["linked_public_source_pins"]==custody["linked_public_source_pins"] and len(custody["linked_public_source_pins"])==34 and
         result["status"]=="PASS" and result["actual_generated_selected_block_answer"] is True and result["native_reference_rows"]==14 and
         result["all_private_rows_match_retained_native_oracle"] is True and result["rust_modes_executed"]==["debug","release"] and result["generated_cut_totals_each_mode"]["fallback"]==3 and
         result["private_work_removed"] is True and result["private_raw_observations_or_fingerprints_exported"] is False and
         result["authenticated_exact_Cargo_lock_staged_before_vendoring"] is True and proof["private_historical_inputs"]["old_archive_regenerated"] is False and
         proof["private_historical_inputs"]["raw_private_data_committed"] is False and proof["future_fresh_private_recipe"]["recipe_not_executed"] is True,
         "different exact prior actual real14 public-only receipt")
    for name,pin in REAL14_PINS.items():
        if name.endswith(".rs"):need(custody["linked_public_source_pins"][name]==pin,"different prior linked public source pin")
    return {"source_files":len(assets),"exact_public_receipt_sha256":sha(provenance),"historic_real14_rows":14,"actual_old_native_fixture_replayed":False}
def retained_meta_for_generic(candidate,node_name,report):
    need(re.fullmatch(r"Record_\d+",node_name) is not None,"different exact current emitted Node record name")
    old={name:check_blob(candidate,BLOCK_META_DIR/name,n,h) for name,(n,h) in BLOCK_META_PINS.items()}
    result=json.loads(old["PUBLIC_RESULT.json"])
    need(result["native_rows"]==22 and result["native_matches_oracle"] is True and result["synthetic_original_builder_only"] is True and result["rust_modes_executed"]==["debug","release"] and
         result["private_work_removed"] is True and result["dispatcher"]["exact_complete_ordered_dispatcher"] is True,"different prior actual BlockWithMeta compact source/runtime proof")
    historic=json.loads(check_blob(candidate,REAL14_DIR/"composition-source-custody.json",7964,"23ea6c359b579dd08cbd41edb232bafe47aa5147a703898d99bee076b58fa24a"))
    orig=b"crate::go_memory_types::Record_10";oldabi=b"crate::go_root_cut_abi::";newabi=b"crate::block_meta_cut_abi::";target=("crate::go_memory_types::"+node_name).encode()
    links={}
    for name,dest,count,abi in (("root.rs","block_meta_root.rs",3,True),("go_root_cut_abi.rs","block_meta_cut_abi.rs",1,False)):
        raw=old[name];need(raw.count(orig)==count and raw.count(oldabi)==int(abi) and newabi not in raw and (target==orig or target not in raw),"different exact retained BlockMeta namespace extent")
        old_link=raw.replace(orig,b"crate::go_memory_types::Record_9")
        if abi:old_link=old_link.replace(oldabi,newabi,1)
        need([len(old_link),sha(old_link)]==historic["linked_public_source_pins"][dest],"different prior actual real14 linked BlockMeta assets")
        cooked=raw.replace(orig,target)
        if abi:cooked=cooked.replace(oldabi,newabi,1)
        inverse=cooked.replace(target,orig)
        if abi:inverse=inverse.replace(newabi,oldabi,1)
        need(inverse==raw and cooked.count(target)==count and all(x==10 or 32<=x<=126 for x in cooked),"different exact retained BlockMeta namespace inverse")
        links[dest]=cooked
    report["retained_BlockMeta_original_source_and_real14_namespace_inverse"]=True
    return links
def actual_generic_runtime(candidate,compiler_source,fragment,report):
    # This checked root has only receiverless direct cuts. Its own
    # real-error runtime must not invent a callable asset. The separately
    # authenticated prior generated BlockMeta includes an actual bound
    # method call and therefore genuinely needs the callable runtime.
    code=fragment["rust_fragment"]+fragment["rust_types"]+fragment["cut_trait_rust"]
    need("crate::go_callable::" not in code,"unexpected callable reference in original direct generic fragment")
    own=set(RUNTIME_PINS)-{"go_callable.rs"}
    if "crate::typed_ir_runtime::" in code:own.add("typed_ir_runtime.rs")
    rows=fragment["caller_runtime_sources"];raw={r["path"]:r for r in rows}
    declared={r["path"]:r["sha256"] for r in fragment["runtime_assets"]}
    need(len(raw)==len(rows)==len(declared)==len(fragment["runtime_assets"]) and set(raw)==set(declared)==own,
         "different exact actual receiverless generic runtime asset roster")
    assets={}
    for name in sorted(own-{"typed_ir_runtime.rs"}):
        n,h=RUNTIME_PINS[name];data=check_blob(compiler_source,B.RUNTIME_DONOR/name,n,h)
        need(raw[name]["sha256"]==declared[name]==h and raw[name]["source"].encode()==data,
            "different exact actual receiverless runtime versus authenticated public donor")
        assets[name]=data
    if "typed_ir_runtime.rs" in own:
        source=physical(compiler_source/"internal/compiler/typed_ir_rust.go").read_bytes()
        chunks=re.findall(rb"const typedIRRustRuntime = \x60([^\x60]*)\x60",source)
        need(len(chunks)==1 and chunks[0]==raw["typed_ir_runtime.rs"]["source"].encode() and
            sha(chunks[0])==raw["typed_ir_runtime.rs"]["sha256"]==declared["typed_ir_runtime.rs"],"different exact optional emitted runtime")
        assets["typed_ir_runtime.rs"]=chunks[0]
    prior=json.loads(check_blob(candidate,BLOCK_META_DIR/"PUBLIC_RESULT.json",*BLOCK_META_PINS["PUBLIC_RESULT.json"]))
    n,h=RUNTIME_PINS["go_callable.rs"];pin=prior["linked_public_sources"]["go_callable.rs"]
    need(prior["native_rows"]==22 and prior["native_matches_oracle"] is True and prior["rust_modes_executed"]==["debug","release"] and
         pin=={"bytes":n,"sha256":h},"different actual prior bound-method BlockMeta callable runtime proof")
    assets["go_callable.rs"]=check_blob(compiler_source,B.RUNTIME_DONOR/"go_callable.rs",n,h)
    report["actual_generic_own_runtime_assets"]=sorted(own)
    report["retained_BlockMeta_bound_method_callable_runtime"]={"bytes":n,"sha256":h}
    return assets

def exact_source_bytes(raw,node,selection):
    need(len(raw)==82913 and sha(raw)==FILE_SHA==selection["local_source_pins"][ORIGINAL] and
        common.git_blob(raw)=="913593ff4c8dfe486f62f51879f3d9b9e090bce6" and sha(raw[66356:68671])==ROOT_SHA,"different exact original selected generic block source")
    need(len(node)==17532 and common.git_blob(node)=="19d2e66ed14bf807759a152419c17c4abf7fd0e1" and sha(node)=="44d48f9ca5df72f54efdc028e602ed933a13f366de6eec4d9768ba71dc0a4c33"==selection["local_source_pins"]["internal/node/node.go"] and sha(node[421:499])=="fce3ae37f815b79cc814e36a0b50904ba1ead96b7967de761cb8e1f08bacfcc6","different exact selected same-owner error declaration source")
def exactly_source(raw,decls):
    root=decls[ORIGINAL_ID]
    need(root["id"]==ORIGINAL_ID and root["go_file"]==ORIGINAL and root["go_sha256"]==FILE_SHA and
        root["go_start"]==66356 and root["go_end"]==68671 and root["declaration_sha256"]==ROOT_SHA and
        root["body_sha256"]==sha(raw[66356:68671][raw[66356:68671].index(b"{"):]) and root["function"]=="searchLeafColumnarPrefixV2BlockGeneric" and root["role"]=="method" and root["status"]=="source_checked_unprobed" and not root.get("generic"),
        "different exact checked selected block declaration")
    need(root["go_signature"].replace("blockStart, blockEnd uint16","blockStart uint16, blockEnd uint16")==
        "func(data []byte, count uint16, keysBlobBase int, prefixStart int, blockStart uint16, blockEnd uint16, restartKeyDirOff int, restartKey []byte, restartEnd int, target []byte) (uint16, bool, error)",
        "different exact checked selected block signature")
    return root
def qualify_sites(raw,focus,decls):
    expected={(r["start"],r["end"]):r for r in SITES}
    seen=set();cuts={}
    for edge in focus["sites"]:
        site=edge["site"];key=(site["go_start"],site["go_end"]);r=expected.get(key)
        need(r is not None and key not in seen and raw[key[0]:key[1]]==r["text"].encode() and
            site["owner"]==ORIGINAL_ID and site["go_file"]==ORIGINAL and site["go_sha256"]==FILE_SHA and
            site["call_sha256"]==sha(raw[key[0]:key[1]]) and site["invocation"]=="call" and not site.get("generic") and not site.get("closure_depth"),
            "different exact checked BlockGeneric source call roster")
        seen.add(key);name=r["name"];target=site.get("target","")
        if name in ("int","len"):
            need(site["kind"]==("conversion" if name=="int" else "builtin") and not target and not edge.get("boundary"),"different exact ordinary conversion or builtin")
        else:
            owner="treedb.dev/internal/node";ident="go.func/v1:"+owner+"#"+name
            need(name in ("sharedPrefixLen","getUint16At") and site["kind"]=="direct_function" and site["target_name"]==name and site["target_package"]==owner and
                target==ident and edge["boundary"]=="explicit_root_cut" and target in decls,"different exact checked BlockGeneric direct source cut")
            cuts[key]=site
    need(seen==set(expected) and len(seen)==18 and len(cuts)==4,"different complete actual BlockGeneric lexical census")
    want={s["target"] for s in cuts.values()};rows=focus["cut_declarations"]
    need(len(rows)==len(want)==2 and {r["id"] for r in rows}==want and all(r==decls[r["id"]] for r in rows),"different exact checked cut declarations")
    return cuts,None

def observe_actual_generic(diagnostics,reject,selection,receipt,report,source):
    typed,digest=bounded_json(diagnostics,extent_report=report)
    report["diagnostics_sha256"]=digest;report["compiler_stage"]=typed.get("stage")
    need(typed["schema"]=="go2rust-typed-ir-diagnostics/v1" and typed["status"]=="failed" and typed["scope"]=="selected" and
        typed["normal_failure"]==reject and typed["stage"]=="source" and reject["code"]=="typed-ir-source" and
        typed.get("archived_source_input") is None and typed["graph_state"]=="not_built" and typed["functions"]==[] and typed["override_candidates"]==[],
        "nonqualifying actual source-only private-root observation")
    admission=typed["archive_source_admission"]
    need(admission["schema"]=="go2rust-archive-source-admission/v1" and admission["source_preflight_complete"] is True and
        admission["normal_failure"]==reject["detail"] and admission["archive_module_limit"]==24 and
        admission["diagnostic_census_only"] is True and admission["diagnostic_focus"]==ORIGINAL_ID and
        not admission.get("diagnostic_local_body") and not admission.get("diagnostic_local_fragment") and
        not admission.get("diagnostic_focus_cuts_only") and admission["diagnostic_focus_cut_local_ir"] is True and
        admission.get("diagnostic_focus_cut_fragment") is True and admission["typecheck_started"] is False and
        admission["selected_package_rows"]==selection["package_count"] and admission["external_module_pins"]==selection["external_module_count"] and
        admission["external_package_rows"]==selection["external_package_rows"],"different actual selected source preflight profile")
    verify_external_pins(admission["selected_source_input"],selection,receipt,diagnostic=True)
    modules,packages=admission["modules"],admission["packages"]
    verify_admission_package_files(packages,selection)
    need([r["package"] for r in packages]==sorted(r["import"] for r in selection["roster"] if not r["standard"]) and
        [(r["path"],r["version"],r["language"]) for r in modules]==[(p["Path"],p["Version"],p["Language"]) for p in selection["external_pins"]],
        "different actual source preflight owner roster")
    for row in modules:
        need(row["status"] in ("refused","manifest_authenticated"),"unknown actual module admission status")
        if row["status"]=="manifest_authenticated":
            pin=next(x for x in selection["external_pins"] if x["Path"]==row["path"]);manifest=row.get("manifest") or {}
            need(row.get("archive_h1")==pin["Sum"] and row.get("go_mod_sha256") and manifest.get("sha256")==row["go_mod_sha256"] and manifest.get("language")==pin["Language"],"different actual authenticated module receipt")
    need(all(r["status"] in ("blocked_by_module","refused","source_preflight_checked") for r in packages),"different actual package admission status")
    verified_refusal_census(modules,packages)
    first=next((r for r in modules if r["status"]=="refused"),None)
    if first is None:first=next((r for r in packages if r["status"]=="refused"),None)
    if admission.get("diagnostic_focus_cuts_only_stop"):
        need(first is None and reject["detail"]=="explicit root cuts-only checked source report stop" and all(r["status"]=="manifest_authenticated" for r in modules) and all(r["status"]=="source_preflight_checked" for r in packages),"different clean explicit source-only stop")
    else:need(first is not None and first["failure"]==reject["detail"],"different actual first ordered preflight refusal")
    checked=admission["diagnostic_checked_source"]
    rows=verify_compact_checked_census(checked,selection)
    report["checked_source"]={"packages":checked.get("typechecked_packages",0),"declarations":checked.get("checked_declarations",0),
        "complete":checked["diagnostic_roster_complete"],"root":None}
    if not checked["diagnostic_roster_complete"]:
        outcome,report["focus"]=graph_free_boundary(checked,None,None)
        return None
    decls={}
    for pkg in rows:
        for row in pkg.get("declarations",[]):
            need(row["id"] not in decls,"duplicate actual checked declaration")
            decls[row["id"]]=row
    raw=physical(source/ORIGINAL).read_bytes()
    exact_source_bytes(raw,physical(source/"internal/node/node.go").read_bytes(),selection)
    focus=checked["focused_source_calls"]
    need(focus["root"]==ORIGINAL_ID and focus["root_cuts_only"] is True and focus["root_cut_local_ir_requested"] is True and
        focus.get("root_cut_fragment_requested") is True and not focus.get("local_body_requested") and not focus.get("local_body") and
        focus["complete_direct_static_census"] is False,"different exact source-only selected-block route")
    reject_contradictory_root_unavailable(raw,decls,focus)
    boundary=graph_free_boundary(checked,focus,None)
    if boundary is not None:
        outcome,report["focus"]=boundary;return None
    root=exactly_source(raw,decls)
    report["checked_source"]["root"]=root
    need(focus["status"]=="complete_root_cut_census" and focus["bodies"]==[root],"different exact selected block root")
    cuts,opaque=qualify_sites(raw,focus,decls)
    report["focus"]={"status":focus["status"],"complete":True,"bodies":1,"sites":18,"checked_direct_cuts":len(cuts),"canonical_opaque_equal_source_sites":0,"transitive_graph_complete":False}
    local=focus["root_cut_local_ir"]
    need(local["schema"]=="go2rust-archive-diagnostic-root-cut-local-ir/v1" and local["root"]==ORIGINAL_ID and local["declaration"]==root and
        local["startup_expanded"] is False and local["emission_authority"] is False and local["provider_authority"] is False and local.get("provider_authority") is False,
        "different source-only selected block local scope")
    report["local_status"]=local["status"];report["local_failure"]=local.get("failure")
    if local["status"]=="refused":
        counts=("type_rows","blocks","instructions","values","places")
        payload=("operations","calls","fields","formal_rows","value_rows","place_rows","instruction_rows","returns")
        core={"schema","root","status","failure","declaration","startup_expanded","emission_authority","provider_authority",*counts,*payload}
        # A requested fragment may carry only the fixed blocked-local-IR receipt;
        # no rendered text/ABI or contradictory positive local rows.
        fragment=local.get("fragment")
        if fragment is not None:
            need(fragment.get("status") in ("blocked_by_local_ir","refused") and not any(fragment.get(k) for k in ("rust_fragment","rust_types","cut_trait_rust","cuts","runtime_assets")),
                 "source-refused local invented a generated fragment")
            core.add("fragment")
        need(set(local)==core and isinstance(local["failure"],str) and 0<len(local["failure"])<=4096 and
            all(type(local[k]) is int and local[k]==0 for k in counts) and all(local[k] is None for k in payload),
            "refused actual root invented physical evidence")
        return None
    need(local["status"]=="local_ir_checked" and not local.get("failure") and local["type_rows"]>0,"different actual checked local status")
    report["local_ir"]={k:local[k] for k in ("type_rows","blocks","instructions","values","places","operations")}
    report["structural_ir"]=qualify_structured_generic(local,cuts,opaque,decls)
    report["copied_positive_controls"]=copied_generic_controls(local,cuts,opaque,decls)
    frag=local.get("fragment")
    need(frag is not None and frag.get("status") in ("fragment_rendered","refused"),"missing exact actual requested fragment result")
    report["fragment_status"]=frag["status"];report["fragment_failure"]=frag.get("failure")
    if frag["status"]!="fragment_rendered":
        need(not any(frag.get(k) for k in ("rust_fragment","rust_types","cut_trait_rust","cuts","runtime_assets")),"refused actual fragment retained unqualified code")
        return None
    return local,cuts,opaque,decls



# Held synthetic page checker, no native/actual fixture was run yet.
def qualify_structured_generic(local,cuts,opaque,decls):
    rows=local["instruction_rows"];values={r["id"]:r for r in local["value_rows"]};places={r["id"]:r for r in local["place_rows"]}
    terms={r["block"]:r for r in local["terminator_rows"]}
    ops={(r["block"],r["index"]):r for r in rows}
    producers={v:r for r in rows for v in r["results"]}
    need(len(rows)==len(ops)==local["instructions"] and len(values)==len(local["value_rows"])==local["values"] and
         len(places)==len(local["place_rows"])==local["places"] and len(terms)==len(local["terminator_rows"])==local["blocks"] and
         set(values)==set(producers)==set(range(1,local["values"]+1)) and len(producers)==sum(len(x["results"]) for x in rows) and
         set(places)==set(range(1,local["places"]+1)) and set(terms)==set(range(1,local["blocks"]+1)) and local["entry"] in terms and
         Counter(r["op"] for r in rows)==local["operations"],"different complete actual structured physical census")
    seen=set();coords=set()
    for r in local["calls"]:
        site=r["site"];p=(site["go_start"],site["go_end"]);k=(r["block"],r["instruction"])
        need(p in cuts and p not in seen and k not in coords and site==cuts[p] and r["declaration"]==decls[site["target"]] and
             r["symbol"]>0 and r["instance"]>0,"different exact direct cut source/coordinate")
        op=ops[k]
        need(op["op"]=="call" and op["span"]=={"known":True,"go_start":p[0],"go_end":p[1]} and op["inputs"]==r["inputs"] and op["results"]==r["results"] and
             not op.get("places") and not op.get("spread"),"different exact actual physical direct call")
        bind_cut_target(local,r,op,producers,values,places);seen.add(p);coords.add(k)
    need(seen==set(cuts) and len(seen)==4,"different complete physical cut roster")
    errors=local["same_owner_error_reads"];want={(i,i+16) for i in (67365,67557,67629,67821)}
    got=set();symbols=set();ep=set();ev=set()
    for r in errors:
        span=r["span"];p=(span["go_start"],span["go_end"]);decl=r["declaration"];op=ops[(r["block"],r["instruction"])]
        need(p in want and p not in got and decl["name"]=="ErrCorruptedNode" and decl["package"]=="treedb.dev/internal/node" and decl["go_type"]=="error" and
             decl["go_file"]=="internal/node/node.go" and decl["go_sha256"]=="44d48f9ca5df72f54efdc028e602ed933a13f366de6eec4d9768ba71dc0a4c33" and
             decl["go_start"]==421 and decl["go_end"]==499 and decl["declaration_sha256"]=="fce3ae37f815b79cc814e36a0b50904ba1ead96b7967de761cb8e1f08bacfcc6" and
             terms[r["block"]]["kind"]=="return" and len(terms[r["block"]]["inputs"])==3 and terms[r["block"]]["inputs"][2]==r["value"] and r["symbol"]>0,
             "different exact original returned same-owner error receipt")
        bind_error_load(r,op,places,values);got.add(p);symbols.add(r["symbol"]);ep.add(r["place"]);ev.add(r["value"])
    need(got==want and len(symbols)==1 and len(ep)==len(ev)==4,"different exact four independent error reads")

    need(not local.get("canonical_bytes_equal_calls") and opaque is None,"different exact no-stock structured generic root")
    geom=GENERIC_SOURCE_GEOMETRY;struct=local["checked_structured_counted_tuple"]
    need(struct["statements"]==geom["statements"]==43 and struct["instructions"]==local["instructions"] and
         struct["terminators"]==local["blocks"] and struct["direct_cuts"]==4 and struct["stock_calls"]==0 and struct["live_error_reads"]==4 and struct["byte_indexes"]==2 and
         struct["execution_authority"] is False and struct["provider_authority"] is False,
         "different exact complete generic structured receipt")
    guard_by={(r["span"]["go_start"],r["span"]["go_end"]):r for r in struct["guards"]}
    need(len(struct["guards"])==len(guard_by)==len(geom["guard"])==11,"different exact guard census")
    for g in geom["guard"]:
        r=guard_by[(g["start"],g["end"])]
        term=terms[r["branch"]]
        need(term["kind"]=="branch" and term["inputs"]==[r["condition"]] and term["targets"]==[r["true"],r["false"]] and
             term["span"]==r["span"] and r["join"] in terms and terms[r["false"]]["kind"]=="jump" and terms[r["false"]]["targets"]==[r["join"]],
             "different actual structured lexical branch receipt")
        logical=r.get("logical") or []
        need(len(logical)==g["logical"] and {(x["span"]["go_start"],x["span"]["go_end"]) for x in logical}=={tuple(x) for x in g["logicalSpans"]},
             "different actual checked nested logical source spans")
        for x in logical:
            t=terms[x["head"]];need(g["logicalToken"]=="||" and t["kind"]=="branch" and t["inputs"]==[x["left_value"]] and t["targets"]==[x["skip"],x["rhs"]] and t["span"]==x["span"],
                 "different exact checked OR polarity")
    ret={r["block"]:r for r in local["returns"]};need(len(ret)==9==len(local["returns"]) and set(ret)==set(struct["return_blocks"]) and
       {(r["span"]["go_start"],r["span"]["go_end"]) for r in ret.values()}=={tuple(x) for x in geom["ret"]} and
       all(terms[b]["kind"]=="return" and terms[b]["inputs"]==r["inputs"] and len(r["inputs"])==3 and not terms[b]["use_result_slots"] for b,r in ret.items()),
       "different exact complete actual generic tuple returns")
    def span(a,z):return {"known":True,"go_start":a,"go_end":z}
    def sample(v,name,sid,opspan,placespan,typ):
        op=producers[v];need(op["op"]=="load" and not op["inputs"] and op["results"]==[v] and len(op["places"])==1 and
            op["span"]==opspan==values[v]["span"] and op["type"]==values[v]["type"]==typ,"different exact canonical sampled value")
        place=places[op["places"][0]];need(place["kind"]=="symbol" and place["symbol"]==sid and place["name"]==name and
            place["span"]==placespan and place["type"]==typ and not any(place.get(k) for k in ("parent","base","index","field_path")),
            "different exact canonical sample slot")
        return op
    def literal(v,typ,value,extent):
        op=producers[v]
        need(values[v]["type"]==typ and op["results"]==[v] and not op["places"],"different exact checked loop constant type")
        if op["op"]=="convert":
            need(len(op["inputs"])==1 and op["span"]==extent,"different exact checked contextual constant conversion")
            op=producers[op["inputs"][0]]
        need(op["op"]=="const" and op["scalar_constant"]==value and op["span"]==extent and not op["inputs"],"different exact checked loop unit literal")
    formals={r["name"]:r["symbol"] for r in local["formal_rows"]}
    decls_by_name={}
    for op in rows:
        if op["op"]=="declare" and op["name"] in ("idx","suffix","tTail","lcp","curStart","curEnd"):
            old=decls_by_name.get(op["name"],op["symbol"])
            need(old==op["symbol"],"different exact canonical declaration slot");decls_by_name[op["name"]]=op["symbol"]
    # Original compound corruption guard has three checked scalar
    # comparisons, left-associated OR. Bind their physical producers
    # independently of generated Rust and of the serialized guard IDs.
    corruption=guard_by[(67465,67577)]
    logical={(x["span"]["go_start"],x["span"]["go_end"]):x for x in corruption["logical"]}
    need(set(logical)=={(67468,67512),(67468,67534)} and len(corruption["logical"])==2,"different exact nested corruption OR source")
    inner,outer=logical[(67468,67512)],logical[(67468,67534)]
    def exact_block(b):
        block=sorted((op for (bid,_),op in ops.items() if bid==b),key=lambda op:op["index"])
        need([op["index"] for op in block]==list(range(len(block))),"different exact corruption guard block coordinates")
        return block
    def comparison(v,a,z,token):
        op=producers[v]
        need(op["op"]=="binary" and op["token"]==token and op["span"]==values[v]["span"]==span(a,z) and
            op["results"]==[v] and len(op["inputs"])==2 and not op["places"] and
            op["type"]==values[v]["type"] and values[v]["type"] in ("bool","untyped bool"),
            "different exact original corruption comparison producer")
        return op
    def lexical(v,name,symbol,a,z,typ):
        return sample(v,name,symbol,span(a,z),span(a,z),typ)
    one=comparison(inner["left_value"],67468,67491,"<");a,b=one["inputs"]
    l=lexical(a,"curStart",decls_by_name["curStart"],67468,67476,"int")
    r=lexical(b,"keysBlobBase",formals["keysBlobBase"],67479,67491,"int")
    need(l["block"]==r["block"]==one["block"]==inner["head"] and l["index"]+1==r["index"] and r["index"]+1==one["index"],
        "different exact first corruption comparison operand order")
    two=comparison(inner["right_value"],67495,67512,"<");a,b=two["inputs"]
    l=lexical(a,"curEnd",decls_by_name["curEnd"],67495,67501,"int")
    r=lexical(b,"curStart",decls_by_name["curStart"],67504,67512,"int")
    need(l["block"]==r["block"]==two["block"]==inner["right_exit"]==inner["rhs"] and l["index"]+1==r["index"] and r["index"]+1==two["index"],
        "different exact second corruption comparison operand order")
    three=comparison(outer["right_value"],67516,67534,">");a,b=three["inputs"]
    l=lexical(a,"curEnd",decls_by_name["curEnd"],67516,67522,"int");ln=producers[b]
    need(ln["op"]=="len" and ln["span"]==values[b]["span"]==span(67525,67534) and ln["results"]==[b] and len(ln["inputs"])==1 and
        not ln["places"] and ln["type"]==values[b]["type"]=="int","different exact original corruption len(data) producer")
    sv=ln["inputs"][0];need(norm_type(values[sv]["type"])=="[]uint8","different exact corruption data descriptor type")
    rr=lexical(sv,"data",formals["data"],67529,67533,values[sv]["type"])
    need(l["block"]==rr["block"]==ln["block"]==three["block"]==outer["right_exit"]==outer["rhs"] and
        l["index"]+1==rr["index"] and rr["index"]+1==ln["index"] and ln["index"]+1==three["index"],"different exact third corruption comparison operand order")
    def seal_or(x):
        head,rhs,skip,join,rx=(x[k] for k in ("head","rhs","skip","join","right_exit"));sp=x["span"];sid=x["slot"]
        need(terms[head]["kind"]=="branch" and terms[head]["inputs"]==[x["left_value"]] and terms[head]["targets"]==[skip,rhs] and
            terms[skip]["kind"]==terms[rx]["kind"]=="jump" and terms[skip]["targets"]==terms[rx]["targets"]==[join],
            "different exact corruption OR branch result edge")
        pred=lambda v:{b for b,t in terms.items() if v in t["targets"]}
        need(pred(rhs)==pred(skip)=={head} and pred(join)=={skip,rx},"different exact corruption OR arm/join predecessors")
        h,b,s,j=map(exact_block,(head,rx,skip,join))
        need(len(h)>=3 and len(b)>=2 and len(s) in (1,2) and len(j)>=1,"different exact corruption OR temporary geometry")
        declare,zero,init=h[-3:]
        left_op=producers[x["left_value"]];right_op=producers[x["right_value"]]
        need(left_op["block"]==head and left_op["index"]==len(h)-4 and right_op["block"]==rx,
            "different exact corruption OR producer chronology")
        def at_slot(p):
            return p["kind"]=="symbol" and p.get("symbol")==sid and p["type"]==declare["type"] and p["span"]==sp and not any(p.get(k) for k in ("parent","base","index","field_path"))
        def store_value(op,v):
            return op["op"]=="store" and op["inputs"]==[v] and not op["results"] and len(op["places"])==1 and at_slot(places[op["places"][0]]) and op["span"]==sp and not op.get("type")
        need(declare["op"]=="declare" and declare.get("symbol")==sid and declare["span"]==sp and declare["type"] in ("bool","untyped bool") and
            not declare["inputs"] and not declare["results"] and not declare["places"] and zero["op"]=="zero" and zero["type"]==declare["type"] and
            zero["span"]==sp and len(zero["results"])==1 and store_value(init,zero["results"][0]),"different exact corruption OR temporary initialization")
        def contextual(v,preceding):
            if preceding and preceding[-1]["op"]=="convert" and preceding[-1]["inputs"]==[v] and preceding[-1]["span"]==sp and len(preceding[-1]["results"])==1:
                op=preceding[-1];new=op["results"][0]
                need(op["type"]==values[new]["type"]==declare["type"] and values[new]["span"]==sp and not op["places"],
                    "different exact corruption OR contextual storage")
                return new
            return v
        lv=contextual(x["left_value"],s[:-1]);rv=contextual(x["right_value"],b[:-1])
        need(store_value(s[-1],lv) and store_value(b[-1],rv) and right_op["index"]==len(b)-(2 if rv==x["right_value"] else 3),
            "different exact corruption OR skip/right value storage")
        load=j[0]
        need(load["op"]=="load" and not load["inputs"] and len(load["places"])==1 and at_slot(places[load["places"][0]]) and
            load["results"]==[x["result"]] and load["type"]==declare["type"]==values[x["result"]]["type"] and load["span"]==sp==values[x["result"]]["span"],
            "different exact corruption OR join value load")
        expected_ops={(head,declare["index"]),(head,init["index"]),(rx,b[-1]["index"]),(skip,s[-1]["index"]),(join,load["index"])}
        actual_ops={k for k,v in ops.items() if v.get("symbol")==sid or any(places[p].get("symbol")==sid for p in v["places"])}
        used_places={pid for op in ops.values() for pid in op["places"] if places[pid].get("symbol")==sid}
        all_places={pid for pid,place in places.items() if place.get("symbol")==sid}
        need(actual_ops==expected_ops and used_places==all_places=={init["places"][0],load["places"][0]} and
            len(used_places)==2 and s[-1]["places"]==b[-1]["places"]==load["places"] and
            all(at_slot(places[pid]) for pid in all_places),"different complete corruption OR logical storage")
    seal_or(inner);seal_or(outer)
    need(inner["result"]==outer["left_value"] and inner["join"]==outer["head"] and
        corruption["branch"]==outer["join"] and corruption["condition"]==outer["result"] and terms[outer["join"]]["kind"]=="branch" and
        terms[outer["join"]]["inputs"]==[outer["result"]],"different exact chained corruption OR final branch input")
    loops=local["checked_root_loops"];need(len(loops)==1,"different exact one generic counted loop")
    loop=loops[0];g=geom["loop"];loop_span=span(g["start"],g["end"]);cont=loop["continue_blocks"]
    need(loop["kind"]=="unsigned_count_tuple" and loop["span"]==loop_span and len(cont)==3 and not loop.get("break_blocks") and
        loop["natural_tail"]==0 and loop["start_symbol"]==formals["blockStart"] and loop["key_symbol"]==decls_by_name["idx"] and
        {(terms[b]["span"]["go_start"],terms[b]["span"]["go_end"]) for b in cont}=={(x,x+8) for x in geom["cont"]} and
        all(terms[b]["kind"]=="jump" and terms[b]["targets"]==[loop["latch"]] for b in cont) and
        terms[loop["header"]]["inputs"]==[loop["test"]] and terms[loop["header"]]["targets"]==[loop["body"],loop["exit"]] and
        terms[loop["latch"]]["targets"]==[loop["header"]],"different exact generic counted loop continue roster")
    iv=loop["initial_value"];initial=producers[iv]
    need(initial["op"]=="binary" and initial["token"]=="+" and initial["span"]==span(*geom["initSpan"]) and
        values[iv]["type"]=="uint16" and len(initial["inputs"])==2,"different exact checked uint16 start+1")
    lhs,rhs=initial["inputs"];sample(lhs,"blockStart",formals["blockStart"],span(67225,67235),span(67225,67235),"uint16")
    literal(rhs,"uint16","1",span(67238,67239))
    pre=sorted((op for op in rows if op["block"]==loop["preheader"]),key=lambda x:x["index"])
    need(len(pre)>=5 and pre[-3]==initial and pre[-2]["op"]=="declare" and pre[-2]["symbol"]==loop["key_symbol"] and
        pre[-2]["span"]==span(67218,67239) and pre[-1]["op"]=="store" and pre[-1]["span"]==span(67218,67239) and
        pre[-1]["inputs"]==[iv] and len(pre[-1]["places"])==1 and places[pre[-1]["places"][0]]["symbol"]==loop["key_symbol"] and
        places[pre[-1]["places"][0]]["name"]=="idx" and places[pre[-1]["places"][0]]["span"]==span(67218,67221),
        "different exact source counted initial storage")
    test=producers[loop["test"]]
    need(test["op"]=="binary" and test["token"]=="<" and test["span"]==span(67241,67255) and len(test["inputs"])==2,
        "different exact counted header comparison")
    l,r=test["inputs"];sample(l,"idx",loop["key_symbol"],span(67241,67244),span(67241,67244),"uint16")
    sample(r,"blockEnd",formals["blockEnd"],span(67247,67255),span(67247,67255),"uint16")
    latch=sorted((op for op in rows if op["block"]==loop["latch"]),key=lambda x:x["index"]);need(len(latch)==7,"different exact fresh counted latch")
    need(latch[0]["op"]=="load" and latch[1]["op"]=="declare" and latch[1]["symbol"]==loop["key_symbol"] and latch[2]["op"]=="store" and
        latch[2]["inputs"]==latch[0]["results"] and places[latch[2]["places"][0]]["symbol"]==loop["key_symbol"] and latch[3]["op"]=="load" and
        latch[4]["op"]=="const" and latch[5]["op"]=="binary" and latch[5]["token"]=="+" and latch[5]["inputs"]==latch[3]["results"]+latch[4]["results"] and
        latch[6]["op"]=="store" and latch[6]["inputs"]==latch[5]["results"] and places[latch[6]["places"][0]]["symbol"]==loop["key_symbol"],
        "different exact fresh counted latch unit store")
    sample(latch[0]["results"][0],"idx",loop["key_symbol"],loop_span,loop_span,"uint16")
    sample(latch[3]["results"][0],"idx",loop["key_symbol"],span(67257,67262),span(67257,67260),"uint16")
    literal(latch[4]["results"][0],"uint16","1",span(67257,67262))
    indexes=local["read_indexes"];index_by={(r["span"]["go_start"],r["span"]["go_end"]):r for r in indexes}
    need(len(indexes)==len(index_by)==2,"different exact two checked byte indexes")
    ids=[]
    for a,z,base,bz,idx,iz in ((68497,68508,"suffix",68503,68504,68507),(68511,68521,"tTail",68516,68517,68520)):
        r=index_by[(a,z)];op=ops[(r["block"],r["instruction"])];place=places[r["place"]];ids.append(r["value"])
        need(op["op"]=="load" and op["span"]==place["span"]==values[r["value"]]["span"]==span(a,z) and
            op["results"]==[r["value"]] and op["places"]==[r["place"]] and not op["inputs"] and
            place["kind"]=="index" and place["base"]==r["base"] and place["index"]==r["index"] and
            norm_type(place["type"])==norm_type(op["type"])==norm_type(values[r["value"]]["type"])=="uint8" and not place.get("parent"),
            "different exact checked byte-index load row")
        need(norm_type(values[r["base"]]["type"])=="[]uint8","different exact checked byte descriptor type")
        sample(r["base"],base,decls_by_name[base],span(a,bz),span(a,bz),values[r["base"]]["type"])
        sample(r["index"],"lcp",decls_by_name["lcp"],span(idx,iz),span(idx,iz),"int")
    byte_cmp=[op for op in rows if op["op"]=="binary" and op["span"]==span(68497,68521)]
    need(len(byte_cmp)==1 and byte_cmp[0]["token"]=="<" and byte_cmp[0]["inputs"]==ids,"different exact ordered unsigned byte comparison")
    return {"complete_structured_physical_receipt":True,"source_statements":43,"guards":11,"logical_rows":2,"returns":9,"cuts":4,"live_errors":4,"byte_indexes":2,"continue_blocks":3,"independent_unit_loop_proof":True,"independent_compound_corruption_guard_operands":True}
def copied_generic_controls(local,cuts,opaque,decls):
    tests=[]
    def copied(change,reason=None):
        copy=json.loads(json.dumps(local));change(copy)
        try:qualify_structured_generic(copy,cuts,opaque,decls)
        except ProbeError as e:
            if reason is not None:need(str(e)==reason,"different copied exact generic refusal")
        else:raise ProbeError("copied invalid generic physical frame accepted")
        tests.append(True)
    def wrong_cut(x):
        row=x["calls"][0];op=next(o for o in x["instruction_rows"] if (o["block"],o["index"])==(row["block"],row["instruction"]));op["symbol"]+=1
    copied(wrong_cut,"different receiverless physical cut target")
    def wrong_error(x):
        row=x["same_owner_error_reads"][0];p=next(p for p in x["place_rows"] if p["id"]==row["place"]);p["symbol"]+=1
    copied(wrong_error,"different exact same-owner error physical load source")
    def wrong_continue(x):
        loop=x["checked_root_loops"][0];t=next(t for t in x["terminator_rows"] if t["block"]==loop["continue_blocks"][0]);t["targets"]=[loop["exit"]]
    copied(wrong_continue,"different exact generic counted loop continue roster")
    def wrong_initial(x):
        loop=x["checked_root_loops"][0];op=next(o for o in x["instruction_rows"] if loop["initial_value"] in o["results"]);op["token"]="-"
    copied(wrong_initial,"different exact checked uint16 start+1")
    def wrong_index(x):
        row=x["read_indexes"][0];p=next(p for p in x["place_rows"] if p["id"]==row["place"]);p["base"]=x["read_indexes"][1]["base"];row["base"]=p["base"]
    copied(wrong_index,"different exact canonical sampled value")
    def wrong_latch(x):
        loop=x["checked_root_loops"][0];op=next(o for o in x["instruction_rows"] if o["block"]==loop["latch"] and o["index"]==4);op["scalar_constant"]="2"
    copied(wrong_latch,"different exact checked loop unit literal")
    def wrong_header(x):
        loop=x["checked_root_loops"][0];op=next(o for o in x["instruction_rows"] if loop["test"] in o["results"]);op["token"]=">"
    copied(wrong_header,"different exact counted header comparison")
    def wrong_initial_store(x):
        loop=x["checked_root_loops"][0];ops=sorted((o for o in x["instruction_rows"] if o["block"]==loop["preheader"]),key=lambda o:o["index"])
        ops[-1]["inputs"]=ops[-3]["inputs"][:1]
    copied(wrong_initial_store,"different exact source counted initial storage")
    def wrong_corruption_compare(x):
        op=next(o for o in x["instruction_rows"] if o["op"]=="binary" and o["span"]=={"known":True,"go_start":67516,"go_end":67534})
        op["token"]="<"
    copied(wrong_corruption_compare,"different exact original corruption comparison producer")
    def wrong_corruption_operand(x):
        op=next(o for o in x["instruction_rows"] if o["op"]=="binary" and o["span"]=={"known":True,"go_start":67516,"go_end":67534})
        op["inputs"].reverse()
    copied(wrong_corruption_operand,"different exact canonical sampled value")
    return len(tests)

def verify_generic_dispatch(raw,local,fragment,cuts_by_symbol,error_names,node_rust):
    need(raw.isascii() and all(x==10 or 32<=x<=126 for x in raw),"non-ASCII/control actual generated public source")
    lines=[x.strip(" ") for x in raw.decode("ascii").split("\n") if x.strip(" ")]
    values={x["id"]:x for x in local["value_rows"]};places={x["id"]:x for x in local["place_rows"]}
    terms={x["block"]:x for x in local["terminator_rows"]}
    blocks={k:[] for k in terms}
    for x in local["instruction_rows"]:blocks[x["block"]].append(x)
    errtype="crate::go_interface::InterfaceValue";byte="crate::go_memory::Slice<u8>"
    def typ(x):
        t=norm_type(x.replace("untyped ",""))
        need(not t.startswith("func("),"unexpected callable in receiverless generic direct-cut dispatcher")
        return {"int":"i64","uint16":"u16","uint64":"u64","uint32":"u32","uint8":"u8","bool":"bool","[]uint8":byte,
                "error":errtype,"*treedb.dev/internal/node.Node":"crate::go_memory::Ptr<crate::go_memory_types::"+node_rust+">"}[t]
    def val(i):return "t_"+str(i)
    def clones(items):return ", ".join(val(v)+".clone()" for v in items)
    def slot(p):
        x=places[p]
        if x["kind"]=="index":
            need(not x.get("parent") and x["base"] in values and x["index"] in values and norm_type(x["type"])=="uint8","different exact ordinary byte-index place")
            return "("+val(x["base"])+").index_place(i64::try_from("+val(x["index"])+".clone()).unwrap_or(-1))"
        need(x["kind"]=="symbol" and re.fullmatch(r"[A-Za-z_][A-Za-z0-9_]*",x["name"]) is not None,"different actual ordinary lexical place")
        return "v_"+str(x["symbol"])+"_g_"+x["name"]
    def zero(t):
        if t==errtype:return errtype+"::nil()"
        if t=="bool":return "false"
        if t in ("i64","u16","u64","u32","u8"):return "0"
        return "<"+t+">::default()"
    def single(op,expr):
        need(len(op["results"])==1,"different expected ordinary one-result instruction")
        return [val(op["results"][0])+" = "+expr+";"]
    call_rows={(r["block"],r["instruction"]):r for r in local["calls"]}
    error_sites={(r["block"],r["instruction"]):r["symbol"] for r in local["same_owner_error_reads"]}
    def instruction(op):
        k=op["op"];i=op["inputs"];v=op["results"];site=(op["block"],op["index"])
        if k=="declare":
            need(re.fullmatch(r"[A-Za-z_][A-Za-z0-9_]*",op["name"]) is not None,"different actual declared lexical slot")
            return ["v_"+str(op["symbol"])+"_g_"+op["name"]+" = crate::go_memory::Place::new(<"+typ(op["type"])+">::default());"]
        if k=="zero":return single(op,zero(typ(values[v[0]]["type"])))
        if k=="const":
            t=typ(values[v[0]]["type"]);c=op["scalar_constant"]
            if t=="bool":need(c in ("true","false"),"different ordinary bool constant");return single(op,c)
            need(t in ("i64","u16","u64","u32","u8") and re.fullmatch(r"-?\d+",c),"different ordinary integer constant")
            return single(op,"("+c+t+")")
        if k=="load":
            if site in error_sites:return single(op,"Cut::"+error_names[error_sites[site]]+"()")
            return single(op,"("+slot(op["places"][0])+").load()")
        if k=="store":return ["("+slot(op["places"][0])+").store(("+val(i[0])+").clone());"]
        if k=="len":return single(op,"("+val(i[0])+").len()")
        if k=="convert":
            a,b=typ(values[i[0]]["type"]),typ(values[v[0]]["type"])
            return single(op,val(i[0])+".clone()" if a==b else "("+val(i[0])+" as "+b+")")
        if k=="binary":
            a,b=map(val,i);token=op["token"]
            if token in ("+","-","*"):return single(op,a+".wrapping_"+{"+":"add","-":"sub","*":"mul"}[token]+"("+b+")")
            need(token in ("==","!=","<","<=",">",">="),"different exact ordinary binary operator")
            return single(op,"("+a+" "+token+" "+b+")")
        if k=="slice_view":
            b=["None","None","None"];at=1;mask=op["bound_mask"]
            need(mask in (0,1,2,3),"different ordinary two-index view")
            for j in range(2):
                if mask&(1<<j):
                    b[j]="Some(i64::try_from("+val(i[at])+".clone()).unwrap_or(-1))";at+=1
            need(at==len(i),"different exact sampled slice bound roster")
            return single(op,"("+val(i[0])+").view("+", ".join(b)+")")
        if k=="call":
            row=call_rows[site];cut=cuts_by_symbol[row["symbol"]]
            need(not cut.get("receiver") and not op.get("callee"),"different receiverless direct cut dispatch")
            return single(op,"Cut::"+cut["rust_name"]+"("+clones(i)+")")
        raise ProbeError("unproved actual ordinary generated instruction in selected block witness")
    def term(t):
        if t["kind"]=="jump":return "pc = "+str(t["targets"][0])+";"
        if t["kind"]=="branch":return "pc = if "+val(t["inputs"][0])+" { "+str(t["targets"][0])+" } else { "+str(t["targets"][1])+" };"
        if t["kind"]=="return":return "return ("+clones(t["inputs"])+");"
        raise ProbeError("different actual ordinary selected-block terminator")
    need(lines.count("match pc {")==1 and lines.count("loop {")==1,"different exact ordinary dispatcher outer control")
    start=lines.index("match pc {")
    need(lines[start-2:start]==["let mut pc: u32 = "+str(local["entry"])+";","loop {"],"different exact ordinary dispatcher entry")
    expected=[]
    for b in range(1,local["blocks"]+1):
        expected.append(str(b)+" => {")
        ops=sorted(blocks[b],key=lambda x:x["index"])
        need([x["index"] for x in ops]==list(range(len(ops))),"different actual ordinary block operation order")
        for op in ops:expected.extend(instruction(op))
        expected.extend([term(terms[b]),"}"])
    expected.extend(['_ => unreachable!("invalid Go IR program counter"),',"}","}","}"])
    need(lines[start+1:]==expected,"different complete independently reconstructed selected-block ordinary dispatcher")
    # Exact prelude values, formal shadowing, checked local slots and
    # three unused unnamed result places; no unqualified extra code.
    formals=sorted(local["formal_rows"],key=lambda r:r["index"])
    formal_names=["v_"+str(x["symbol"])+"_g_"+x["name"] for x in formals]
    param_signature=", ".join("mut "+n+": "+typ(x["type"]) for n,x in zip(formal_names,formals))
    need(lines[0]=="pub fn "+fragment["rust_symbol"]+"<Cut: crate::go_root_cut_abi::RootCuts>("+param_signature+") -> (u16, bool, "+errtype+") {",
         "different exact ordinary Rust root signature")
    pre=lines[1:start-2]
    formal_lines=["let mut "+n+" = crate::go_memory::Place::new("+n+");" for n in formal_names]
    need(pre[:len(formal_lines)]==formal_lines,"different exact ordinary parameter carrier initialization")
    def prezero(t):
        return zero(t)
    expected_values=["let mut "+val(k)+": "+typ(values[k]["type"])+" = "+prezero(typ(values[k]["type"]))+";" for k in sorted(values)]
    need(pre[-len(expected_values):]==expected_values,"different complete exact ordinary SSA prelude declaration/initialization")
    middle=pre[len(formal_lines):len(pre)-len(expected_values)]
    declared={}
    for op in local["instruction_rows"]:
        if op["op"]=="declare":
            key=op["symbol"];row=(op["name"],typ(op["type"]))
            need(key not in declared or declared[key]==row,"different actual repeated declaration slot")
            declared[key]=row
    want={"let mut v_"+str(k)+"_g_"+n+": crate::go_memory::Place<"+t+"> = crate::go_memory::Place::new("+prezero(t)+");" for k,(n,t) in declared.items()}
    need(len(middle)==len(want)+3 and len(set(middle))==len(middle) and want.issubset(middle),"different complete exact ordinary lexical prelude declaration roster")
    result_lines=[x for x in middle if x not in want]
    result_types=[]
    for x in result_lines:
        m=re.fullmatch(r"let mut v_(\d+)_g_: crate::go_memory::Place<(.+)> = crate::go_memory::Place::new\((.+)\);",x)
        need(m is not None and m[3]==prezero(m[2]) and int(m[1]) not in declared and int(m[1]) not in {r["symbol"] for r in formals},
             "different ordinary unused unnamed result slot declaration")
        result_types.append(m[2])
    need(result_types==["u16","bool",errtype],"different exact three unnamed result slots")
    return {"exact_complete_ordered_dispatcher":True,"actual_blocks":local["blocks"],"actual_instruction_rows":local["instructions"]}



def qualify_generic_fragment(local,cuts,decls,source,baseline_types,report):
    frag=local["fragment"];e="crate::go_interface::InterfaceValue";b="crate::go_memory::Slice<u8>"
    need(frag["schema"]=="go2rust-focused-root-cut-rust-fragment/v1" and frag["root"]==ORIGINAL_ID and frag["status"]=="fragment_rendered" and
         not frag.get("failure") and frag["checked_structured_counted_tuple"]==local["checked_structured_counted_tuple"] and
         frag["full_root_control"] is True and frag["full_go_layout"] is False and frag["error_nilness_only"] is False and
         frag["application_authority"] is False and frag["cut_implementation_authority"] is False and frag["explicit_unsupported_panic_edges"]==0 and
         not frag.get("writes") and not frag.get("named_error_result") and not frag.get("caller_state") and not frag.get("readonly_metadata_abi") and
         not frag.get("checked_iteration") and not frag.get("checked_counted_tuple") and not frag.get("checked_compound_boolean"),
         "different exact isolated structured actual fragment authority")
    need(re.fullmatch(r"s_\d+_g_searchLeafColumnarPrefixV2BlockGeneric",frag["rust_symbol"]) is not None,
         "different exact generated original root symbol")
    raw=frag["rust_fragment"].encode("utf-8");types=frag["rust_types"].encode("utf-8");trait=frag["cut_trait_rust"].encode("utf-8")
    need([sha(x) for x in (raw,types,trait)]==[frag["rust_sha256"],frag["rust_types_sha256"],frag["cut_trait_sha256"]] and
         all(all(c==10 or 32<=c<=126 for c in x) for x in (raw,types,trait)),"different exact generated public source bytes/digests")
    # Exact complete source-derived Node data record: normalize only
    # actual generated record names to prior authenticated full layout.
    want={"treedb.dev/internal/node.Node":"Record_9","treedb.dev/internal/node.leafEntryLayout":"Record_12",
          "treedb.dev/internal/node.internalBaseDeltaMeta":"Record_17"}
    records={r["go_type"]:r for r in frag["records"]}
    need(len(records)==len(frag["records"])==3 and set(records)==set(want),"different exact complete Node record roster")
    names={}
    for name,row in records.items():
        need(row["disposition"]=="complete_checked_data_record" and re.fullmatch(r"Record_\d+",row["rust_name"]) and row["rust_name"] not in names,
             "different actual complete checked Node record")
        names[row["rust_name"]]=want[name]
        path=row["go_file"];need(path in ("internal/node/node.go","internal/node/leaf.go","internal/node/internal.go"),"different exact original record source path")
        go=physical(source/path).read_bytes();a,z=row["go_start"],row["go_end"]
        need(sha(go)==row["go_sha256"] and 0<=a<z<=len(go) and sha(go[a:z])==row["declaration_sha256"],
             "different exact actual record declaration bytes")
        need([f["ordinal"] for f in row["fields"]]==list(range(len(row["fields"]))) and
             all(f["disposition"]=="complete_checked_data" and f["rust_name"] and f["rust_type"] for f in row["fields"]),
             "different complete actual record fields")
    normalized=re.sub(rb"\bRecord_\d+\b",lambda m:names[m.group().decode()].encode(),types)
    # Record order may vary solely with independently distinct checked
    # type IDs; compare complete declarations after exact name relocation.
    pattern=rb"#\[allow\(non_camel_case_types\)\]\n#\[derive\(Clone, Default\)\]\npub struct (Record_\d+) \{\n[^}]*\}\n"
    def record_parts(raw):
        ms=list(re.finditer(pattern,raw));need(len(ms)==3 and b"".join(m[0]+b"\n" for m in ms)==raw,"different complete readable Rust record source")
        return {m[1]:m[0] for m in ms}
    need(record_parts(normalized)==record_parts(baseline_types),"different full same checked Node layout after exact record ID relocation")
    node=records["treedb.dev/internal/node.Node"];node_rust=node["rust_name"]
    ptr="crate::go_memory::Ptr<crate::go_memory_types::"+node_rust+">"
    def abi(rows):return [(x["go_type"].replace("[]uint8","[]byte"),x["rust_type"]) for x in rows]
    # Join every checked field metadata row to its exact emitted declaration,
    # including fixed ordinal and source Go identifier. No unchecked field map.
    actual_parts=record_parts(types)
    for name,row in records.items():
        raw_fields=actual_parts[row["rust_name"].encode()].split(b"\n")[3:-2]
        need(len(raw_fields)==len(row["fields"]),"different exact field declaration count")
        for field,line in zip(row["fields"],raw_fields):
            ordinal=field["ordinal"];go_name=field["go_name"];rust_name="f_"+str(ordinal)+"_g_"+go_name
            need(re.fullmatch(r"[A-Za-z_][A-Za-z0-9_]*",go_name) and field["rust_name"]==rust_name and
                line==("    pub "+rust_name+": "+field["rust_type"]+",").encode("ascii"),"different exact checked field row and emitted declaration")
    expected_params=[("[]byte",b),("uint16","u16"),("int","i64"),("int","i64"),("uint16","u16"),("uint16","u16"),("int","i64"),("[]byte",b),("int","i64"),("[]byte",b)]
    result=[("uint16","u16"),("bool","bool"),("error",e)]
    need(abi([frag["receiver"]])==[("*treedb.dev/internal/node.Node",ptr)] and abi(frag["params"])==expected_params and abi(frag["results"])==result,
         "different exact original BlockGeneric typed ABI")
    want_cuts={"getUint16At":([("[]byte",b),("int","i64")],[("uint16","u16")],2),
        "sharedPrefixLen":([("[]byte",b),("[]byte",b)],[("int","i64")],2)}
    got={};symbol_map={};expected_trait="pub trait RootCuts: 'static {\n"
    for row in sorted(frag["cuts"],key=lambda x:x["symbol"]):
        decl=row["declaration"];name=decl["function"];key=decl["id"];symbol=row["symbol"]
        need(name in want_cuts and name not in got and key in decls and decl==decls[key] and symbol not in symbol_map and
            row["rust_name"]=="cut_"+str(symbol) and row["needs_independent_implementation"] is True and not row.get("receiver"),
            "different exact original typed generic cut identity")
        params,rets,n=want_cuts[name]
        calls=[x for x in local["calls"] if x["site"]["target"]==key]
        need(len(calls)==n==row["calls"] and all((x["symbol"],x["instance"])==(symbol,row["instance"]) for x in calls) and
            abi(row["params"])==params and abi(row["results"])==rets,"different exact two checked generic direct cut ABIs")
        args=["arg_"+str(j)+": "+x[1] for j,x in enumerate(params)]
        expected_trait+="    fn "+row["rust_name"]+"("+", ".join(args)+") -> "+rets[0][1]+";\n"
        got[name]=row["rust_name"];symbol_map[symbol]=row
    need(set(got)==set(want_cuts) and len(frag["cuts"])==2,"different exact two distinct generic direct cut declarations")
    errors=frag["error_read_cuts"];need(len(errors)==1,"different exact canonical live error seam")
    error=errors[0];sym=error["symbol"];name=error["rust_name"]
    physical_errors=local["same_owner_error_reads"]
    need(len(physical_errors)==error["calls"]==4 and all(x["symbol"]==sym and x["declaration"]==error["declaration"] for x in physical_errors) and
         name=="read_error_"+str(sym) and abi([error["result"]])==[("error",e)] and error["needs_independent_implementation"] is True,
         "different exact four canonical same-owner live error read call ABI")
    expected_trait+="    fn "+name+"() -> "+e+";\n}\n"
    need(trait==expected_trait.encode("ascii"),"different exact complete ordinary generated explicit cut trait")
    report["dispatcher"]=verify_generic_dispatch(raw,local,frag,symbol_map,{sym:name},node_rust)
    return {"root.rs":raw,"go_memory_types.rs":types,"go_root_cut_abi.rs":trait},{"NODE":node_rust,"ROOT":frag["rust_symbol"],"ERROR_CUT":name,"GET16_CUT":got["getUint16At"],"PREFIX_CUT":got["sharedPrefixLen"]},frag["runtime_assets"]

def exact_native_observations(raw,fixture_plan,case_plan,write_fixture):
    need(raw.isascii() and b"\r" not in raw and raw.endswith(b"\n") and b"\0" not in raw,"different exact owner-only native synthetic stream")
    rows=raw.decode("ascii").split("\n")[:-1];need(len(rows)==len(fixture_plan)+len(case_plan),"different exact native fixture/observation census")
    fixtures={};fixture_output=[]
    for line in rows[:len(fixture_plan)]:
        p=line.split(" ");need(len(p)==6 and p[0]=="F" and p[1] in fixture_plan and p[1] not in fixtures,"different actual original fixture row")
        name=p[1];base,prefix,count=map(int,p[2:5]);data=bytes.fromhex(p[5]);need(data.hex()==p[5],"noncanonical private fixture bytes")
        check_builder_fixture(data,fixture_plan[name],base,prefix,count)
        fixtures[name]=(data,base,prefix,count);fixture_output.append(line)
    need(set(fixtures)==set(fixture_plan),"different complete independent Builder decode")
    expected=[]
    for actual,case in zip(rows[len(fixture_plan):],case_plan):
        name=case["name"];data,base,prefix,count=fixtures[case["fixture"]];start,end=case["start"],case["end"];target=bytes.fromhex(case["target"])
        keys=[bytes.fromhex(k) for k in fixture_plan[case["fixture"]]]
        need(len(keys)==count and 0<=start<end<=count and keys[start]<target,"different valid independent generic selected range")
        # Independent sorted-key answer, not the generated algorithm.
        answer=next((i for i in range(start+1,end) if keys[i]>=target),end);found=answer<end and keys[answer]==target
        corrupt=name in ("directory_extent","directory_inversion","directory_end_outside_page","prefix_extent","prefix_excess")
        if corrupt:answer,found=0,False
        row="R %s %d %s %d true 4096 4096"%(name,answer,str(found).lower(),int(corrupt))
        need(actual==row,"different actual native vs independent synthetic sorted-key result")
        g=[0,0,0];meta=[0]*9
        if start+1<end:
            g[1]=1
            for idx in range(start+1,end):
                # Decode only the invariant prefix directory and sorted
                # prior key; do not use generated values/trace as expected.
                if corrupt and name=="directory_extent":g[2]=1;break
                g[0]+=int(idx+1<count)
                if corrupt and name in ("directory_inversion","directory_end_outside_page","prefix_extent"):g[2]=1;break
                g[0]+=1
                if corrupt and name=="prefix_excess":g[2]=1;break
                pref=int.from_bytes(data[prefix+2*idx:prefix+2*idx+2],"little")
                matched=0;prev=keys[idx-1]
                while matched<min(len(prev),len(target)) and prev[matched]==target[matched]:matched+=1
                need(pref<=len(prev),"different valid independently decoded prefix length")
                if pref<=matched:g[1]+=1
                if keys[idx]>=target:break
        if name=="short_restart_BlockWithMeta":
            need(len(keys[start])==len(target)<8,"different first-fast-guard control")
            meta=[3,1,0,0,1,0,0,0,0]
        expected.append(row+" "+" ".join(map(str,g+meta)))
    need(len(expected)==19,"different complete expected matrix")
    write_fixture(("\n".join(fixture_output)+"\n").encode("ascii"))
    return expected
def exact_rust_observations(raw,expected,case_plan):
    need(raw.isascii() and b"\r" not in raw and raw.endswith(b"\n") and b"\0" not in raw,"different private Rust observation shape")
    rows=raw.decode("ascii").split("\n")[:-1]
    need(len(rows)==len(expected)==len(case_plan)==19 and rows==expected,"different actual generic Rust result or independent per-observation cut trace")

def native_block_once(source,receipt,selection,private,go,env,report):
    full_custody(source,receipt)
    extra={"internal/node/rg_block_generic_native_probe.go":NATIVE_OBSERVER.encode(),
           "cmd/rg-original-block-generic-native-witness/main.go":b'package main\nimport ("os";"treedb.dev/internal/node")\nfunc main(){if err:=node.DotBlockGenericProbe(os.Stdout);err!=nil{panic("private native probe output")}}\n'}
    created=[];dirs=[];fixture=private/"synthetic-native-builder-pages.txt";expected=None
    try:
        own_dir((source/"cmd/rg-original-block-generic-native-witness"),dirs)
        for path,data in extra.items():create_authored(source,path,data,created)
        BE.native_source_custody(source,receipt,selection,extra)
        binary=private/"native-selected-block-generic"
        built=call([go,"build","-mod=readonly","-trimpath","-buildvcs=false","-o",binary,"./cmd/rg-original-block-generic-native-witness"],source,env,900)
        BE.safe_process_failure(built,"native-build",report)
        bp=sha(physical(binary).read_bytes());BE.native_source_custody(source,receipt,selection,extra)
        report["native_original_attempted"]=True
        run=call([binary],source,env,120);BE.safe_process_failure(run,"native-run",report)
        report["native_original_executed"]=True
        need(not run.stderr and sha(physical(binary).read_bytes())==bp,"different exact native observation process/binary")
        expected=exact_native_observations(run.stdout,MATRIX["fixtures"],MATRIX["cases"],lambda data:exclusive(fixture,data))
        BE.native_source_custody(source,receipt,selection,extra)
        report["native_rows"]=len(expected);report["native_matches_oracle"]=True
    finally:remove_authored(created,dirs)
    full_custody(source,receipt)
    return fixture,expected


def rust_block_modes(private,rustc,assets,substitutions,fixture,expected,report):
    src=private/"rust-src";src.mkdir(mode=0o700);build=private/"rust-build";build.mkdir(mode=0o700)
    driver=RUST_DRIVER
    substitutes=dict(substitutions);substitutes["RUNTIME"]="mod typed_ir_runtime;" if "typed_ir_runtime.rs" in assets else ""
    need(set(re.findall(r"@([A-Z0-9_]+)@",driver))==set(substitutes),"different exact qualified generated caller substitutions")
    for name,value in substitutes.items():driver=driver.replace("@"+name+"@",value)
    need("@" not in driver,"unresolved exact generated selected-block caller")
    exact={**assets,"main.rs":driver.encode("ascii")}
    expected_paths={"block_meta_root.rs","block_meta_cut_abi.rs","root.rs","go_memory_types.rs","go_root_cut_abi.rs","go_root_observation_abi.rs","leaf_compare_root.rs","leaf_compare_types.rs","node_get16_root.rs","compose_root.rs","be16.rs","be32.rs","be64.rs","main.rs",*RUNTIME_PINS}
    if "typed_ir_runtime.rs" in assets:expected_paths.add("typed_ir_runtime.rs")
    need(set(exact)==expected_paths,"different exact selected-block linked public source assets")
    report["linked_public_sources"]={name:{"bytes":len(raw),"sha256":sha(raw)} for name,raw in sorted(exact.items())}
    for name,data in exact.items():exclusive(src/name,data)
    paths={src/name for name in exact}
    def same_src():
        need(set(src.iterdir())==paths and all(physical(src/name).read_bytes()==data for name,data in exact.items()),"changed exact Rust compose sources")
    home=private/"rust-home";home.mkdir(mode=0o700);tmp=private/"rust-tmp";tmp.mkdir(mode=0o700);tools=private/"rust-tools";tools.mkdir(mode=0o700)
    for name in ("rustc","cc","gcc","ar","as","ld","ranlib","strip","sh","uname"):
        chosen=str(rustc) if name=="rustc" else shutil.which(name)
        need(chosen is not None,"different selected Rust linker tool")
        target=Path(chosen).resolve(strict=True);need(target.is_file() and os.access(target,os.X_OK),"different selected executable Rust tool")
        (tools/name).symlink_to(target)
    need(shutil.which("go",path=str(tools)) is None and shutil.which("cc",path=str(tools))==str(tools/"cc"),"different Go-free Rust tool PATH")
    rust_raw=physical(rustc).read_bytes()
    need(len(rust_raw)==656984 and sha(rust_raw)=="bd1875234c27f9f0c9f9c700ade69f7e83d25e368f38407d32b4b0e2cbc2426d","different exact pinned Rust compiler")
    env={"PATH":str(tools),"HOME":str(home),"TMPDIR":str(tmp),"LC_ALL":"C","TZ":"UTC"}
    version=call([rustc,"--version","--verbose"],src,env,120)
    need(version.returncode==0 and b"release: 1.93.1" in version.stdout and b"host: x86_64-unknown-linux-gnu" in version.stdout,"different exact Rust toolchain")
    mp=sha(physical(fixture).read_bytes())
    for mode,level,debug in (("debug","0","yes"),("release","3","no")):
        same_src();crate="original_node_block_generic_"+mode;binary=build/crate;dep=build/(crate+".d");report["process_stage"]="rust-"+mode+"-build"
        result=call([rustc,"--edition=2021","--crate-name="+crate,"-C","opt-level="+level,"-C","debug-assertions="+debug,
            "-C","panic=unwind","-C","linker="+str(tools/"cc"),"--out-dir",build,"--emit=link,dep-info","--error-format=json","main.rs"],src,env,240)
        BE.safe_process_failure(result,"rust-"+mode+"-build",report)
        bp=sha(physical(binary).read_bytes());dr=physical(dep).read_bytes();rules={}
        for line in dr.decode().splitlines():
            lhs,sep,rhs=line.partition(": ")
            if sep and lhs in (str(binary),str(dep)):
                need(lhs not in rules,"duplicate actual Rust dependency rule");rules[lhs]=rhs.split(" ")
        need(set(rules)=={str(binary),str(dep)} and rules[str(binary)]==rules[str(dep)],"different exact Rust dependency rules")
        linked=[]
        for item in rules[str(binary)]:
            path=Path(item);path=Path(os.path.abspath(path if path.is_absolute() else src/path))
            need(path.resolve(strict=True)==path and path.is_file(),"different actual linked compose source");linked.append(path)
        need(len(linked)==len(set(linked))==len(paths) and set(linked)==paths,"different exact seven linked compose sources")
        same_src();report["rust_modes_attempted"].append(mode)
        run=call([binary,fixture],src,env,120);BE.safe_process_failure(run,"rust-"+mode+"-run",report)
        report["rust_modes_process_completed"].append(mode)
        need(not run.stderr and sha(physical(binary).read_bytes())==bp and sha(physical(fixture).read_bytes())==mp,"different Rust compose binary/matrix custody")
        report["process_stage"]="rust-"+mode+"-observation";exact_rust_observations(run.stdout,expected,MATRIX["cases"]);same_src()
        report["rust_modes_executed"].append(mode);report["rust_linked_sources_per_mode"][mode]=len(linked)
    report["rust_cut_trace_per_observation_verified"]=True
    report["rust_rows_each"]=len(expected)



def main():
    os.umask(0o077)
    parser=argparse.ArgumentParser()
    for name in ("source","compiler-source","retained-lower-source","go","rustc","out"):parser.add_argument("--"+name,required=True)
    args=parser.parse_args()
    source=physical(Path(args.source),directory=True);compiler_source=physical(Path(args.compiler_source),directory=True);lower=physical(Path(args.retained_lower_source),directory=True)
    candidate=Path(__file__).resolve(strict=True).parents[2]
    go=physical(Path(args.go));rustc=physical(Path(args.rustc));public=Path(args.out)
    need(public.is_absolute() and public.parent.resolve(strict=True)==public.parent and not public.exists() and
        all(not public.is_relative_to(p) for p in (source,compiler_source,lower,candidate)),"different fresh private selected-block proof output")
    public.mkdir(mode=0o700);out=public/"private";out.mkdir(mode=0o700)
    report={"schema":"rg-original-node-block-generic-executable/v1","outcome":"incomplete","original_commit":ORIGINAL_COMMIT,
        "compiler_source_commit":COMPILER_COMMIT,"compiler_source_tree":COMPILER_TREE,"compiler_source_authenticated":False,
        "compiler_build_from_exact_source":False,"compiler_observed_binary_sha256":None,
        "retained_compose_public_receipt_sha256":COMPOSE_PUBLIC_RECEIPT_SHA,"retained_compose_head":"3d2d38ba06e41aa9db380d571809d9d3d1b1c1d0",
        "retained_compose_rows_replayed":0,"prior_be_rows_replayed":0,"native_original_attempted":False,"native_original_executed":False,
        "native_matches_oracle":False,"rust_modes_attempted":[],"rust_modes_process_completed":[],"rust_modes_executed":[],"rust_linked_sources_per_mode":{},
        "synthetic_original_builder_only":True,"database_opened":False,"historical_workload_replayed":False,"private_raw_exported":False,
        "private_work_removed":False,"panic_identity_authority":False,"whole_node_or_application_authority":False,
        "sharedPrefixLen_handwritten_bounded_oracle":True,"short_restart_BlockWithMeta_retained_generated_only":True,"process_stage":"setup"}
    setup_report={};created=[];owned_dirs=[];receipt=None;assets={};new_assets={};success=False;env=None
    def compiler_source_custody():
        need(git(compiler_source,"rev-parse","HEAD").strip().decode()==COMPILER_COMMIT and
            git(compiler_source,"rev-parse","HEAD^{tree}").strip().decode()==COMPILER_TREE and
            git(compiler_source,"status","--porcelain=v1","--untracked-files=all")==b"","different exact qualified compiler source checkout")
        report["compiler_source_authenticated"]=True
    try:
        compiler_source_custody()
        retained,baseline_types=retained_public(candidate,lower)
        retained_real14=verify_real14_public(candidate);report["retained_real14_public_source_custody"]=retained_real14
        receipt = original_receipt(source)
        need(git(source, "status", "--porcelain=v1", "--untracked-files=all") == b"", "original not initially clean")
        setup_report["original"] = receipt
        setup_report["reachability_additions"] = {path:sha(raw) for path,raw in ADDITIONS.items()}
        need(not (source / COMMAND).exists() and
             not (source / COMMAND).parent.exists(), "reachability paths not fresh")
        own_dir((source / COMMAND).parent,owned_dirs)
        for path,data in ADDITIONS.items():create_authored(source,path,data,created)
        full_custody(source, receipt)
        for name in ("home", "gopath", "gocache", "gomodcache", "tmp"):
            (out / name).mkdir(mode=0o700)
        env = {
            "PATH": os.environ["PATH"],
            "HOME": str(out / "home"), "GOPATH": str(out / "gopath"),
            "GOCACHE": str(out / "gocache"), "GOMODCACHE": str(out / "gomodcache"),
            "TMPDIR": str(out / "tmp"), "GOTMPDIR": str(out / "tmp"),
            "GOENV": "off", "GOWORK": "off", "GOFLAGS": "", "GOEXPERIMENT": "",
            "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0",
            "GOTOOLCHAIN": "local", "GOTELEMETRY": "off",
            "GOPROXY": "off", "GONOPROXY": "none", "GOSUMDB": "off",
            "GOVCS": "*:off", "GOPRIVATE": "", "GONOSUMDB": "none", "GOINSECURE": "",
            "LC_ALL": "C", "TZ": "UTC",
        }
        actual_root=call([go,"env","GOROOT"],source,env,120)
        need(actual_root.returncode==0 and actual_root.stdout.strip() and not actual_root.stderr,"actual pinned Go root unavailable")
        stock_root=Path(actual_root.stdout.strip().decode()).resolve(strict=True)
        need((stock_root/"bin/go").resolve(strict=True)==go,"different actual selected stock Go toolchain")
        chosen_go = shutil.which("go", path=env["PATH"])
        need(chosen_go is not None and Path(chosen_go).resolve(strict=True) == go, "compiler Go path differs from checked tool")
        keys = ["GOVERSION", "GOOS", "GOARCH", "GOAMD64", "CGO_ENABLED", "GOTOOLCHAIN",
                "GOPROXY", "GOSUMDB", "GOWORK", "GOENV"]
        version = call([go, "env", "-json", *keys], source, env, 120)
        setup_report["profile_command"] = save(version, out, "profile")
        need(version.returncode == 0, "actual Go profile unavailable")
        profile = json.loads(version.stdout)
        # Go 1.26.3 envcmd reports cfg.EnvFile() as an empty path when
        # the process GOENV is explicitly off; the launch env above stays off.
        expected_profile = {"GOVERSION": "go1.26.3", "GOOS": "linux", "GOARCH": "amd64",
                            "GOAMD64": "v1", "CGO_ENABLED": "0", "GOTOOLCHAIN": "local",
                            "GOPROXY": "off", "GOSUMDB": "off", "GOWORK": "off", "GOENV": ""}
        need(isinstance(profile, dict), "different actual profile JSON shape")
        # Measurement-only: preserve strict equality and the exact
        # requested configuration. Expose only the fixed public profile
        # fields; never print an unexpected path, URL, or other value.
        def public_profile_value(key, value):
            if value is None:
                return None
            if key in {"GOPROXY", "GOSUMDB", "GOWORK", "GOENV"}:
                return value if value in ("", "off") else "<non-off-value>"
            if not isinstance(value, str) or not re.fullmatch(r"[A-Za-z0-9_.+-]{0,40}", value):
                return "<noncanonical-value>"
            return value
        observed = {key: public_profile_value(key, profile.get(key)) for key in expected_profile}
        setup_report["profile_observed"] = observed
        setup_report["profile_expected"] = expected_profile
        setup_report["profile_unexpected_key_count"] = len(set(profile) - set(expected_profile))
        need(profile == expected_profile, "different actual ordinary cache-only profile: " +
             json.dumps({"expected": expected_profile, "observed": observed,
                         "unexpected_key_count": setup_report["profile_unexpected_key_count"]}, sort_keys=True))
        setup_report["profile"] = profile
        # The compiler always keeps its cache-only policy. Only this
        # separately authorized setup obtains pinned module source from
        # the ordinary public Go proxy/checksum service, no direct VCS.
        setup = dict(env, GOPROXY="https://proxy.golang.org", GOSUMDB="sum.golang.org")
        downloaded = call([go, "mod", "download", "-json"], source, setup, 900)
        setup_report["cache_setup"] = save(downloaded, out, "cache")
        full_custody(source, receipt)
        if downloaded.returncode != 0:
            # A failed setup has no verified pinned checksum receipt. Never
            # classify it as an ordinary checked-source blocker, regardless
            # of the text of a downloader or checksum error.
            reason = downloaded.stderr.decode(errors="replace")
            if not reason:
                try:
                    reason = next((row["Error"] for row in stream_json(downloaded.stdout) if row.get("Error")), "")
                except (ProbeError, ValueError, UnicodeDecodeError):
                    reason = downloaded.stdout.decode(errors="replace")
            setup_report["cache_setup_failure_detail"] = reason
            raise ProbeError("module cache setup failed before verified pinned checksum receipts")
        pins = {tuple(line.split()) for line in (source / "go.sum").read_text().splitlines()}
        need(all(len(pin) == 3 for pin in pins), "invalid pinned Go checksum rows")
        cache_rows = []
        for row in stream_json(downloaded.stdout):
            path, version = row.get("Path"), row.get("Version")
            need(isinstance(path, str) and isinstance(version, str) and not row.get("Error"),
                 "invalid actual module cache receipt")
            for file_key, sum_key, pinned_version in (
                ("Zip", "Sum", version), ("GoMod", "GoModSum", version + "/go.mod")
            ):
                digest = row.get(sum_key)
                if row.get(file_key) or digest:
                    need(isinstance(digest, str) and (path, pinned_version, digest) in pins,
                         f"downloaded module receipt is absent from pinned go.sum: {path}@{pinned_version}")
            zip_relative = None
            if row.get("Zip"):
                cache = physical(Path(env["GOMODCACHE"]), directory=True)
                selected_zip = physical(Path(row["Zip"]))
                need(selected_zip.is_relative_to(cache), "downloaded pinned ZIP outside selected private cache")
                zip_relative = selected_zip.relative_to(cache).as_posix()
            cache_rows.append({"path": path, "version": version, "zip_relative": zip_relative,
                               "sum": row.get("Sum", ""), "go_mod_sum": row.get("GoModSum", "")})
        setup_report["cache_modules"] = cache_rows
        listed = call([go, "list", "-deps", "-json", "-mod=readonly", "./cmd/rg-iterator-next-source-probe"],
                      source, env, 900)
        setup_report["go_list"] = save(listed, out, "go-list")
        full_custody(source, receipt)
        if listed.returncode != 0:
            setup_report["outcome"] = "go_list_blocked"
            setup_report["first_reason"] = listed.stderr.decode(errors="replace")
            raise ProbeError("actual selected Go source roster unavailable")
        setup_report["selection"] = selected_package(stream_json(listed.stdout), source)
        setup_report["selected_local_tree"] = verify_selected_local_tree(source, setup_report["selection"]["local_source_pins"])


        selection=setup_report["selection"];local_tree=setup_report["selected_local_tree"]
        report["process_stage"]="compiler-build"
        compiler=out/"qualified-block-compiler"
        compiler_source_custody()
        compiled=call([go,"build","-mod=readonly","-trimpath","-buildvcs=false","-o",compiler,"."],compiler_source,env,900)
        BE.safe_process_failure(compiled,"compiler-build",report)
        compiler_source_custody();compiler_hash=sha(physical(compiler).read_bytes())
        report["compiler_observed_binary_sha256"]=compiler_hash;report["compiler_build_from_exact_source"]=True
        def compiler_custody():
            compiler_source_custody()
            need(sha(physical(compiler).read_bytes())==compiler_hash,"changed actual observed qualified compiler binary")
        report["process_stage"]="original-structured-source-ir-emission"
        unit=out/"selected-block";unit.mkdir(mode=0o700);project=unit/"generated";diagnostics=unit/"diagnostics.json"
        translated=call([compiler,"translate","--source",source,"--package","./cmd/rg-iterator-next-source-probe","--backend","typed-ir",
            "--tests","omit","--postprocess","none","--out",project,"--diagnostics",diagnostics,"--diagnostic-scope","selected","--archive-source-module-limit","24",
            "--archive-admission-census-only","--archive-admission-focus",ORIGINAL_ID,"--archive-admission-focus-cut-local-ir","--archive-admission-focus-cut-fragment","--rust-source-map"],source,env,1200)
        report["compiler_process_status"]=translated.returncode
        full_custody(source,receipt);compiler_custody()
        need(verify_selected_local_tree(source,selection["local_source_pins"])==local_tree,"changed actual original selected source during observation")
        reject=first_reject(translated)
        need(translated.returncode==2 and reject is not None and not project.exists() and not project.is_symlink(),"different expected original selected-block private stop")
        observed=observe_actual_block(diagnostics,reject,selection,receipt,report,source)
        need(sha(physical(diagnostics).read_bytes())==report["diagnostics_sha256"],"changed actual original diagnostic bytes")
        need(observed is not None,"original selected-block source/IR/fragment did not reach qualification")
        local,cuts,opaque,decls=observed
        report["copied_eligible_root_unavailable_refused"]=verify_root_unavailable_contradiction(diagnostics,reject,selection,receipt,source)
        report["process_stage"]="actual-emitted-abi-dispatch"
        new_assets,substitutions,expected_runtime=qualify_generic_fragment(local,cuts,decls,source,baseline_types,report)
        runtime=actual_generic_runtime(candidate,compiler_source,local["fragment"],report)
        meta_assets=retained_meta_for_generic(candidate,substitutions["NODE"],report)
        assets={**retained,**new_assets,**runtime,**meta_assets}
        need(len(assets)==len(retained)+len(new_assets)+len(runtime)+len(meta_assets),"different isolated actual generated module namespace")
        # Verify a rehashed public source overwrite in the actual copied
        # dispatcher locally, without running any copied generated code.
        raw=new_assets["root.rs"];changed=raw.replace(b"pc = ",b"pc = 999999; pc = ",1)
        need(changed!=raw,"missing actual generated dispatcher copied control site")
        # Actual ABI/dispatcher proof re-run on rehashed copy; unchanged
        # local source/IR remains the authority, not the altered digest.
        copied=json.loads(json.dumps(local));copied["fragment"]["rust_fragment"]=changed.decode("ascii");copied["fragment"]["rust_sha256"]=sha(changed)
        try:qualify_generic_fragment(copied,cuts,decls,source,baseline_types,{})
        except ProbeError as err:need(str(err) in ("different exact ordinary dispatcher entry","different complete independently reconstructed selected-block ordinary dispatcher"),"different copied generated dispatcher refusal reason")
        else:raise ProbeError("accepted copied rehashed extra selected-block execution")
        report["copied_generated_dispatcher_refused"]=True
        nbsp=raw.replace(b"match pc {",b"\xc2\xa0match pc {",1)
        need(nbsp!=raw,"missing actual generated public non-ASCII copied site")
        copied=json.loads(json.dumps(local));copied["fragment"]["rust_fragment"]=nbsp.decode("utf-8");copied["fragment"]["rust_sha256"]=sha(nbsp)
        try:qualify_generic_fragment(copied,cuts,decls,source,baseline_types,{})
        except ProbeError as err:need(str(err)=="different exact generated public source bytes/digests","different exact copied public non-ASCII refusal")
        else:raise ProbeError("accepted copied rehashed non-ASCII source")
        report["copied_rehashed_nonascii_refused"]=True
        # A copied field map can preserve actual emitted declaration
        # bytes; the independent field row join must reject the swap.
        copied=json.loads(json.dumps(local));node=next(x for x in copied["fragment"]["records"] if x["go_type"]=="treedb.dev/internal/node.Node")
        one,two=node["fields"][1],node["fields"][12]
        need(one["rust_type"]==two["rust_type"]=="u16","different exact adjacent same-typed field control")
        one["rust_name"],two["rust_name"]=two["rust_name"],one["rust_name"]
        try:qualify_generic_fragment(copied,cuts,decls,source,baseline_types,{})
        except ProbeError as err:need(str(err)=="different exact checked field row and emitted declaration","different exact copied field refusal")
        else:raise ProbeError("accepted copied same-typed field metadata swap")
        report["copied_same_typed_field_map_swap_refused"]=True
        report["process_stage"]="native-authentic-builder-matrix"
        fixture,expected=native_block_once(source,receipt,selection,out,go,env,report)
        rust_block_modes(out,rustc,assets,substitutions,fixture,expected,report)
        need(report["native_matches_oracle"] and report["native_rows"]==19 and report["rust_modes_executed"]==["debug","release"] and
             report["rust_rows_each"]==19 and report["rust_cut_trace_per_observation_verified"],"incomplete actual original selected-block parity")
        full_custody(source,receipt);compiler_custody()
        need(verify_selected_local_tree(source,selection["local_source_pins"])==local_tree and retained_public(candidate,lower)==(retained,baseline_types) and verify_real14_public(candidate)==retained_real14 and retained_meta_for_generic(candidate,substitutions["NODE"],{})==meta_assets,
             "changed actual original source or authenticated retained public assets")
        report["public_new_sources"]={key:{"bytes":len(raw),"sha256":sha(raw)} for key,raw in sorted(new_assets.items())}
        report["synthetic_matrix"]={"rows":19,"legal":14,"canonical_corrupt":5,"directory_end_above_page_control":True,"short_restart_first_fast_guard_control":True,
                                    "short_restart_generic_fallback_count":1,"short_restart_fast_BE_and_compose_count":0,
                                    "fresh_native_builder_fixtures":3,"original_native_vs_independent_sorted_key_oracle":True}
        report["outcome"]="original_node_block_generic_generated_dependency_native_debug_release_parity";report["process_stage"]="complete";success=True
    except Exception as error:
        report["outcome"]="qualification_failure";report["failure_type"]=type(error).__name__;report["failure_reason"]=safe_status(str(error),compiler_source);success=False
    finally:
        try:
            remove_authored(created,owned_dirs)
            if receipt is not None:need(original_receipt(source)==receipt and git(source,"status","--porcelain=v1","--untracked-files=all")==b"","different clean original source after exact authored cleanup")
            cache=out/"gomodcache"
            if cache.exists() and env is not None:
                need(physical(out,directory=True)==out and out.stat().st_uid==os.getuid() and out.stat().st_mode&0o777==0o700 and
                    not cache.is_symlink() and physical(cache,directory=True)==cache and cache.stat().st_uid==os.getuid() and
                    env["GOMODCACHE"]==str(cache) and cache.parent==out,"different owned private module cache cleanup target")
                cleaned=call([go,"clean","-modcache"],source,env,240);report["private_go_modcache_cleanup_status"]=cleaned.returncode
                need(cleaned.returncode==0 and not cache.exists() and not cache.is_symlink(),"private Go module cache cleanup failed")
        except Exception as error:
            report["cleanup_failure_type"]=type(error).__name__;report["cleanup_failure_reason"]=safe_status(str(error),compiler_source)
            if success:report["outcome"]="cleanup_or_retention_failure"
            success=False
        finally:
            try:
                if out.exists():
                    need(physical(out,directory=True)==out and out.stat().st_uid==os.getuid() and out.stat().st_mode&0o777==0o700,
                        "different exact owned private fallback cleanup root")
                    for root,dirs,files in os.walk(out,topdown=True,followlinks=False):
                        directory=Path(root)
                        need(directory.is_relative_to(out) and not directory.is_symlink() and directory.stat().st_uid==os.getuid(),"different owned private cleanup directory")
                        directory.chmod(0o700)
                    shutil.rmtree(out)
                report["private_work_removed"]=not out.exists();need(report["private_work_removed"],"private generated execution cleanup failed")
                if success:
                    for name,raw in new_assets.items():exclusive(public/name,raw)
            except Exception as error:
                report["cleanup_removal_failure_type"]=type(error).__name__;report["cleanup_removal_failure_reason"]=safe_status(str(error),compiler_source)
                if success:report["outcome"]="cleanup_or_retention_failure"
                success=False
        # Raw diagnostics and private observation streams never enter
        # retained public JSON. Keep fixed statuses, counts, public code
        # source hashes and bounded static failure vocabulary only.
        report.pop("diagnostics_sha256",None)
        if isinstance(report.get("checked_source"),dict):report["checked_source"].pop("root",None)
        if isinstance(report.get("focus"),dict) and "failure" in report["focus"]:
            report["focus"]["failure"]=safe_status(report["focus"]["failure"],compiler_source)
        for name in ("local_failure","fragment_failure"):
            if name in report:report[name]=safe_status(report[name],compiler_source)
        result=json.dumps(report,sort_keys=True,indent=2).encode()+b"\n";exclusive(public/"PUBLIC_RESULT.json",result)
        print(json.dumps({"outcome":report["outcome"],"process_stage":report["process_stage"],"native_original_executed":report["native_original_executed"],
            "native_matches_oracle":report["native_matches_oracle"],"rust_modes_executed":report["rust_modes_executed"],"synthetic_matrix":report.get("synthetic_matrix"),
            "local_status":report.get("local_status"),"fragment_status":report.get("fragment_status"),"private_work_removed":report["private_work_removed"],
            "result_sha256":sha(result)},sort_keys=True))
    return int(not success)

# Only the actual new root identity and proof callbacks are used by the
# retained generic root-unavailable contradiction helper. No old main executes.
observe_actual_block=observe_actual_generic
for name in ("COMPILER_COMMIT","COMPILER_TREE","ORIGINAL_ID","ORIGINAL","FILE_SHA","ROOT_SHA","exactly_source","exact_source_bytes","qualify_sites","observe_actual_block"):
    setattr(B,name,globals()[name])
if __name__=="__main__":sys.exit(main())
