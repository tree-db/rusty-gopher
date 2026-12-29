#!/usr/bin/env python3
"""Actual untouched original BlockWithMeta with retained generated dependencies; synthetic original Builder pages, no prior workload replay."""
import argparse
import ast
from collections import Counter
import hashlib
import io
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import types
import zipfile

# Exact previously qualified driver snapshot, not a module loader re-read.
# Its only transitive repository helper is itself pinned and authenticated.
prior_path=Path(__file__).resolve(strict=True).parent/"qualify-original-node-be-primitive-batch.py"
if prior_path.is_symlink() or prior_path.resolve(strict=True)!=prior_path:raise ValueError("different physical retained BE verifier path")
prior_bytes=prior_path.read_bytes()
if hashlib.sha1(b"blob "+str(len(prior_bytes)).encode()+b"\x00"+prior_bytes).hexdigest()!="6add379c5fdcb74f9b930ff3048c7b061bf854ef":raise ValueError("different retained exact BE verifier definitions")
BE=types.ModuleType("retained_exact_be_witness")
BE.__file__=str(prior_path)
exec(compile(prior_bytes,str(prior_path),"exec"),vars(BE))
need,physical,sha,git,call,save,original_receipt,full_custody,stream_json,selected_package,verify_selected_local_tree,first_reject,bounded_json,verify_external_pins,verify_admission_package_files,verify_compact_checked_census,verified_refusal_census,exclusive,safe_reason,norm_type=(
    getattr(BE,name) for name in ("need","physical","sha","git","call","save","original_receipt","full_custody","stream_json","selected_package","verify_selected_local_tree","first_reject","bounded_json","verify_external_pins","verify_admission_package_files","verify_compact_checked_census","verified_refusal_census","exclusive","safe_reason","norm_type"))
common=BE.common;ProbeError=BE.ProbeError;COMMAND,ADDITIONS=BE.COMMAND,BE.ADDITIONS

COMPILER_COMMIT="51f957d4f9f9985808e77c7fa9de7800c532632e"
COMPILER_TREE="9cd6e8f800d94c1d50ffb70ab81353b59c636905"
ORIGINAL_COMMIT=BE.ORIGINAL_COMMIT
# Reuse only exact previously authenticated source census definitions.
selected_path=Path(__file__).resolve(strict=True).parent/"qualify-treedb-original-node-selected-block-source.py"
need(not selected_path.is_symlink() and selected_path.resolve(strict=True)==selected_path,"different physical historical selected-block source witness")
selected_bytes=selected_path.read_bytes()
need(common.git_blob(selected_bytes)=="2990346929a41aea784e0020da530d43c2e4e668","different exact historical selected-block witness")
tree=ast.parse(selected_bytes)
want_defs={"exact_source_bytes","exactly_source","qualify_sites","graph_free_boundary"}
want_constants={"ORIGINAL","FILE_SHA","ORIGINAL_ID","ROOT_SHA","SITES"}
kept=[];seen=set()
for n in tree.body:
    if isinstance(n,ast.FunctionDef) and n.name in want_defs:
        need(n.name not in seen,"duplicate actual retained source definition");seen.add(n.name);kept.append(n)
    elif isinstance(n,ast.Assign) and len(n.targets)==1 and isinstance(n.targets[0],ast.Name) and n.targets[0].id in want_constants:
        name=n.targets[0].id;need(name not in seen,"duplicate actual retained source literal");ast.literal_eval(n.value);seen.add(name);kept.append(n)
need(seen==want_defs|want_constants,"different exact retained selected source definition roster")
exec(compile(ast.fix_missing_locations(ast.Module(body=kept,type_ignores=[])),"<authenticated selected-block definitions>","exec"),globals())

MATRIX=json.loads("{\"fixtures\":{\"numeric\":[\"6772700000000000000001\",\"6772700000000000000003\",\"6772700000000000000005\",\"6772700000000000000009\"],\"variable\":[\"6772700000000000000001\",\"677270000000000000000378\",\"6772700000000000000005\"],\"larger\":[\"6772700000000000000001\",\"6772700000000000000002\",\"6772700000000000000003\",\"6772700000000000000004\",\"6772700000000000000005\",\"6772700000000000000006\",\"6772700000000000000007\",\"6772700000000000000008\",\"6772700000000000000009\",\"677270000000000000000a\",\"677270000000000000000b\",\"677270000000000000000c\",\"677270000000000000000d\",\"677270000000000000000e\",\"677270000000000000000f\",\"6772700000000000000010\",\"6772700000000000000011\",\"6772700000000000000012\",\"6772700000000000000013\",\"6772700000000000000014\"],\"wide\":[\"6772700000000000000000\",\"6772700100000000000000\",\"6772700101000000000000\",\"6772700101010000000000\",\"6772700101010100000000\",\"6772700101010101000000\",\"6772700101010101010000\",\"6772700101010101010100\",\"6772700101010101010101\"]},\"cases\":[{\"name\":\"empty_interval\",\"fixture\":\"numeric\",\"start\":2,\"end\":2,\"target\":\"6772700000000000000003\",\"status\":\"ok\",\"index\":2,\"found\":false,\"path\":\"empty\",\"expectedRootCutCounts\":{\"get16\":0,\"compare\":0,\"BE64\":0,\"compose\":0,\"bytesEqual\":0,\"fallback\":0,\"compose_be16\":0,\"compose_be32\":0,\"compose_be64\":0,\"live_err\":0},\"expectedDescriptor\":{\"len\":4096,\"cap\":4096}},{\"name\":\"restart_before\",\"fixture\":\"numeric\",\"start\":0,\"end\":4,\"target\":\"6772700000000000000000\",\"status\":\"ok\",\"index\":0,\"found\":false,\"path\":\"restart\",\"expectedRootCutCounts\":{\"get16\":3,\"compare\":1,\"BE64\":0,\"compose\":0,\"bytesEqual\":0,\"fallback\":0,\"compose_be16\":0,\"compose_be32\":0,\"compose_be64\":0,\"live_err\":0},\"expectedDescriptor\":{\"len\":4096,\"cap\":4096}},{\"name\":\"restart_hit\",\"fixture\":\"numeric\",\"start\":0,\"end\":4,\"target\":\"6772700000000000000001\",\"status\":\"ok\",\"index\":0,\"found\":true,\"path\":\"restart\",\"expectedRootCutCounts\":{\"get16\":3,\"compare\":1,\"BE64\":0,\"compose\":0,\"bytesEqual\":0,\"fallback\":0,\"compose_be16\":0,\"compose_be32\":0,\"compose_be64\":0,\"live_err\":0},\"expectedDescriptor\":{\"len\":4096,\"cap\":4096}},{\"name\":\"fast_first_successor\",\"fixture\":\"numeric\",\"start\":0,\"end\":4,\"target\":\"6772700000000000000003\",\"status\":\"ok\",\"index\":1,\"found\":true,\"path\":\"fast\",\"expectedRootCutCounts\":{\"get16\":5,\"compare\":1,\"BE64\":2,\"compose\":1,\"bytesEqual\":1,\"fallback\":0,\"compose_be16\":0,\"compose_be32\":0,\"compose_be64\":0,\"live_err\":0},\"expectedDescriptor\":{\"len\":4096,\"cap\":4096}},{\"name\":\"fast_middle_insert\",\"fixture\":\"numeric\",\"start\":0,\"end\":4,\"target\":\"6772700000000000000004\",\"status\":\"ok\",\"index\":2,\"found\":false,\"path\":\"fast\",\"expectedRootCutCounts\":{\"get16\":7,\"compare\":1,\"BE64\":2,\"compose\":2,\"bytesEqual\":1,\"fallback\":0,\"compose_be16\":0,\"compose_be32\":0,\"compose_be64\":0,\"live_err\":0},\"expectedDescriptor\":{\"len\":4096,\"cap\":4096}},{\"name\":\"fast_last_successor\",\"fixture\":\"numeric\",\"start\":0,\"end\":4,\"target\":\"6772700000000000000009\",\"status\":\"ok\",\"index\":3,\"found\":true,\"path\":\"fast\",\"expectedRootCutCounts\":{\"get16\":8,\"compare\":1,\"BE64\":2,\"compose\":3,\"bytesEqual\":1,\"fallback\":0,\"compose_be16\":0,\"compose_be32\":0,\"compose_be64\":0,\"live_err\":0},\"expectedDescriptor\":{\"len\":4096,\"cap\":4096}},{\"name\":\"fast_after\",\"fixture\":\"numeric\",\"start\":0,\"end\":4,\"target\":\"677270000000000000000b\",\"status\":\"ok\",\"index\":4,\"found\":false,\"path\":\"fast\",\"expectedRootCutCounts\":{\"get16\":8,\"compare\":1,\"BE64\":2,\"compose\":3,\"bytesEqual\":1,\"fallback\":0,\"compose_be16\":0,\"compose_be32\":0,\"compose_be64\":0,\"live_err\":0},\"expectedDescriptor\":{\"len\":4096,\"cap\":4096}},{\"name\":\"fast_partial_limit\",\"fixture\":\"numeric\",\"start\":0,\"end\":3,\"target\":\"6772700000000000000008\",\"status\":\"ok\",\"index\":3,\"found\":false,\"path\":\"fast\",\"expectedRootCutCounts\":{\"get16\":7,\"compare\":1,\"BE64\":2,\"compose\":2,\"bytesEqual\":1,\"fallback\":0,\"compose_be16\":0,\"compose_be32\":0,\"compose_be64\":0,\"live_err\":0},\"expectedDescriptor\":{\"len\":4096,\"cap\":4096}},{\"name\":\"length_mismatch\",\"fixture\":\"numeric\",\"start\":0,\"end\":4,\"target\":\"677270000000000000000378\",\"status\":\"ok\",\"index\":2,\"found\":false,\"path\":\"fallback\",\"expectedRootCutCounts\":{\"get16\":3,\"compare\":1,\"BE64\":0,\"compose\":0,\"bytesEqual\":0,\"fallback\":1,\"compose_be16\":0,\"compose_be32\":0,\"compose_be64\":0,\"live_err\":0},\"expectedDescriptor\":{\"len\":4096,\"cap\":4096}},{\"name\":\"prefix_mismatch\",\"fixture\":\"numeric\",\"start\":0,\"end\":4,\"target\":\"6772710000000000000000\",\"status\":\"ok\",\"index\":4,\"found\":false,\"path\":\"fallback\",\"expectedRootCutCounts\":{\"get16\":3,\"compare\":1,\"BE64\":0,\"compose\":0,\"bytesEqual\":1,\"fallback\":1,\"compose_be16\":0,\"compose_be32\":0,\"compose_be64\":0,\"live_err\":0},\"expectedDescriptor\":{\"len\":4096,\"cap\":4096}},{\"name\":\"guarded_break_insert\",\"fixture\":\"variable\",\"start\":0,\"end\":3,\"target\":\"6772700000000000000003\",\"status\":\"ok\",\"index\":1,\"found\":false,\"path\":\"fallback\",\"expectedRootCutCounts\":{\"get16\":5,\"compare\":1,\"BE64\":2,\"compose\":0,\"bytesEqual\":1,\"fallback\":1,\"compose_be16\":0,\"compose_be32\":0,\"compose_be64\":0,\"live_err\":0},\"expectedDescriptor\":{\"len\":4096,\"cap\":4096}},{\"name\":\"guarded_break_hit\",\"fixture\":\"variable\",\"start\":0,\"end\":3,\"target\":\"6772700000000000000005\",\"status\":\"ok\",\"index\":2,\"found\":true,\"path\":\"fallback\",\"expectedRootCutCounts\":{\"get16\":5,\"compare\":1,\"BE64\":2,\"compose\":0,\"bytesEqual\":1,\"fallback\":1,\"compose_be16\":0,\"compose_be32\":0,\"compose_be64\":0,\"live_err\":0},\"expectedDescriptor\":{\"len\":4096,\"cap\":4096}},{\"name\":\"guarded_break_after\",\"fixture\":\"variable\",\"start\":0,\"end\":3,\"target\":\"6772700000000000000009\",\"status\":\"ok\",\"index\":3,\"found\":false,\"path\":\"fallback\",\"expectedRootCutCounts\":{\"get16\":5,\"compare\":1,\"BE64\":2,\"compose\":0,\"bytesEqual\":1,\"fallback\":1,\"compose_be16\":0,\"compose_be32\":0,\"compose_be64\":0,\"live_err\":0},\"expectedDescriptor\":{\"len\":4096,\"cap\":4096}},{\"name\":\"nonzero_restart_hit\",\"fixture\":\"larger\",\"start\":16,\"end\":20,\"target\":\"6772700000000000000011\",\"status\":\"ok\",\"index\":16,\"found\":true,\"path\":\"restart\",\"expectedRootCutCounts\":{\"get16\":3,\"compare\":1,\"BE64\":0,\"compose\":0,\"bytesEqual\":0,\"fallback\":0,\"compose_be16\":0,\"compose_be32\":0,\"compose_be64\":0,\"live_err\":0},\"expectedDescriptor\":{\"len\":4096,\"cap\":4096}},{\"name\":\"nonzero_fast_hit\",\"fixture\":\"larger\",\"start\":16,\"end\":20,\"target\":\"6772700000000000000013\",\"status\":\"ok\",\"index\":18,\"found\":true,\"path\":\"fast\",\"expectedRootCutCounts\":{\"get16\":7,\"compare\":1,\"BE64\":2,\"compose\":2,\"bytesEqual\":1,\"fallback\":0,\"compose_be16\":0,\"compose_be32\":0,\"compose_be64\":0,\"live_err\":0},\"expectedDescriptor\":{\"len\":4096,\"cap\":4096}},{\"name\":\"nonzero_fast_after\",\"fixture\":\"larger\",\"start\":16,\"end\":20,\"target\":\"6772700000000000000015\",\"status\":\"ok\",\"index\":20,\"found\":false,\"path\":\"fast\",\"expectedRootCutCounts\":{\"get16\":8,\"compare\":1,\"BE64\":2,\"compose\":3,\"bytesEqual\":1,\"fallback\":0,\"compose_be16\":0,\"compose_be32\":0,\"compose_be64\":0,\"live_err\":0},\"expectedDescriptor\":{\"len\":4096,\"cap\":4096}},{\"name\":\"key_directory_extent\",\"fixture\":\"numeric\",\"start\":0,\"end\":4,\"target\":\"6772700000000000000001\",\"status\":\"corrupt\",\"index\":0,\"found\":false,\"path\":\"none\",\"expectedRootCutCounts\":{\"get16\":0,\"compare\":0,\"BE64\":0,\"compose\":0,\"bytesEqual\":0,\"fallback\":0,\"compose_be16\":0,\"compose_be32\":0,\"compose_be64\":0,\"live_err\":1},\"expectedDescriptor\":{\"len\":17,\"cap\":4096}},{\"name\":\"prefix_directory_extent\",\"fixture\":\"numeric\",\"start\":0,\"end\":4,\"target\":\"6772700000000000000001\",\"status\":\"corrupt\",\"index\":0,\"found\":false,\"path\":\"none\",\"expectedRootCutCounts\":{\"get16\":0,\"compare\":0,\"BE64\":0,\"compose\":0,\"bytesEqual\":0,\"fallback\":0,\"compose_be16\":0,\"compose_be32\":0,\"compose_be64\":0,\"live_err\":1},\"expectedDescriptor\":{\"len\":4096,\"cap\":4096}},{\"name\":\"restart_directory_value\",\"fixture\":\"numeric\",\"start\":0,\"end\":4,\"target\":\"6772700000000000000001\",\"status\":\"corrupt\",\"index\":0,\"found\":false,\"path\":\"none\",\"expectedRootCutCounts\":{\"get16\":2,\"compare\":0,\"BE64\":0,\"compose\":0,\"bytesEqual\":0,\"fallback\":0,\"compose_be16\":0,\"compose_be32\":0,\"compose_be64\":0,\"live_err\":1},\"expectedDescriptor\":{\"len\":4096,\"cap\":4096}},{\"name\":\"nonzero_restart_prefix\",\"fixture\":\"numeric\",\"start\":0,\"end\":4,\"target\":\"6772700000000000000001\",\"status\":\"corrupt\",\"index\":0,\"found\":false,\"path\":\"none\",\"expectedRootCutCounts\":{\"get16\":3,\"compare\":0,\"BE64\":0,\"compose\":0,\"bytesEqual\":0,\"fallback\":0,\"compose_be16\":0,\"compose_be32\":0,\"compose_be64\":0,\"live_err\":1},\"expectedDescriptor\":{\"len\":4096,\"cap\":4096}},{\"name\":\"loop_directory_inversion\",\"fixture\":\"numeric\",\"start\":0,\"end\":4,\"target\":\"6772700000000000000009\",\"status\":\"corrupt\",\"index\":0,\"found\":false,\"path\":\"fast_before_compose\",\"expectedRootCutCounts\":{\"get16\":4,\"compare\":1,\"BE64\":2,\"compose\":0,\"bytesEqual\":1,\"fallback\":0,\"compose_be16\":0,\"compose_be32\":0,\"compose_be64\":0,\"live_err\":1},\"expectedDescriptor\":{\"len\":4096,\"cap\":4096}},{\"name\":\"wide_suffix_chain\",\"fixture\":\"wide\",\"start\":0,\"end\":9,\"target\":\"6772700101010101010101\",\"status\":\"ok\",\"index\":8,\"found\":true,\"path\":\"fast\",\"expectedRootCutCounts\":{\"get16\":18,\"compare\":1,\"BE64\":2,\"compose\":8,\"bytesEqual\":1,\"fallback\":0,\"compose_be16\":4,\"compose_be32\":4,\"compose_be64\":1,\"live_err\":0},\"expectedDescriptor\":{\"len\":4096,\"cap\":4096}}],\"corruptionPlan\":{\"key_directory_extent\":\"descriptor visible length 17, retain metadata baseline\",\"prefix_directory_extent\":\"use prefixStart=15, original data/metadata otherwise\",\"restart_directory_value\":\"replace selected initial key offset with baseline keysBlobBase-1\",\"nonzero_restart_prefix\":\"replace selected prefix length with 1; all other bytes unchanged\",\"loop_directory_inversion\":\"replace key offset for third item with baseline second key offset-1, retain initial restart offset/first end\"},\"boundary\":\"original native Builder creates synthetic page, independent decoder verifies each key directory/prefix and reconstructed expected keys; no DB; per-row fallback counters and generated direct cut counters are Rust-side only with independent expected path model, not native observable unless instrumentation explicitly scoped\"}")
NATIVE_OBSERVER="package node\n\n// Held native witness plan; selected original method and Builder remain unchanged.\n// Driver injects only this file into a private authenticated original checkout,\n// calls this probe from a temporary same-module program, and removes both files.\nimport (\n \"bytes\"\n \"encoding/binary\"\n \"encoding/hex\"\n \"fmt\"\n \"io\"\n \"treedb.dev/engine/page\"\n)\ntype dotBlockCase struct {\n name, fixture, target string\n start,end uint16\n}\nvar dotBlockCases = []dotBlockCase{\n {\"empty_interval\",\"numeric\",\"6772700000000000000003\",2,2},\n {\"restart_before\",\"numeric\",\"6772700000000000000000\",0,4},\n {\"restart_hit\",\"numeric\",\"6772700000000000000001\",0,4},\n {\"fast_first_successor\",\"numeric\",\"6772700000000000000003\",0,4},\n {\"fast_middle_insert\",\"numeric\",\"6772700000000000000004\",0,4},\n {\"fast_last_successor\",\"numeric\",\"6772700000000000000009\",0,4},\n {\"fast_after\",\"numeric\",\"677270000000000000000b\",0,4},\n {\"fast_partial_limit\",\"numeric\",\"6772700000000000000008\",0,3},\n {\"length_mismatch\",\"numeric\",\"677270000000000000000378\",0,4},\n {\"prefix_mismatch\",\"numeric\",\"6772710000000000000000\",0,4},\n {\"guarded_break_insert\",\"variable\",\"6772700000000000000003\",0,3},\n {\"guarded_break_hit\",\"variable\",\"6772700000000000000005\",0,3},\n {\"guarded_break_after\",\"variable\",\"6772700000000000000009\",0,3},\n {\"nonzero_restart_hit\",\"larger\",\"6772700000000000000011\",16,20},\n {\"nonzero_fast_hit\",\"larger\",\"6772700000000000000013\",16,20},\n {\"nonzero_fast_after\",\"larger\",\"6772700000000000000015\",16,20},\n {\"key_directory_extent\",\"numeric\",\"6772700000000000000001\",0,4},\n {\"prefix_directory_extent\",\"numeric\",\"6772700000000000000001\",0,4},\n {\"restart_directory_value\",\"numeric\",\"6772700000000000000001\",0,4},\n {\"nonzero_restart_prefix\",\"numeric\",\"6772700000000000000001\",0,4},\n {\"loop_directory_inversion\",\"numeric\",\"6772700000000000000009\",0,4},\n {\"wide_suffix_chain\",\"wide\",\"6772700101010101010101\",0,9},\n}\nvar dotBlockFixtures=map[string][]string{\n \"numeric\":{\"6772700000000000000001\",\"6772700000000000000003\",\"6772700000000000000005\",\"6772700000000000000009\"},\n \"variable\":{\"6772700000000000000001\",\"677270000000000000000378\",\"6772700000000000000005\"},\n \"wide\":{\"6772700000000000000000\",\"6772700100000000000000\",\"6772700101000000000000\",\"6772700101010000000000\",\"6772700101010100000000\",\"6772700101010101000000\",\"6772700101010101010000\",\"6772700101010101010100\",\"6772700101010101010101\"},\n \"larger\":{\"6772700000000000000001\",\"6772700000000000000002\",\"6772700000000000000003\",\"6772700000000000000004\",\"6772700000000000000005\",\"6772700000000000000006\",\"6772700000000000000007\",\"6772700000000000000008\",\"6772700000000000000009\",\"677270000000000000000a\",\"677270000000000000000b\",\"677270000000000000000c\",\"677270000000000000000d\",\"677270000000000000000e\",\"677270000000000000000f\",\"6772700000000000000010\",\"6772700000000000000011\",\"6772700000000000000012\",\"6772700000000000000013\",\"6772700000000000000014\"},\n}\nfunc dotBlockKey(s string) []byte {\n b,e:=hex.DecodeString(s); if e!=nil { panic(\"invalid synthetic key literal\") };return b\n}\nfunc dotBlockFixture(name string)(*Node,int,int,uint16){\n // Use untouched original Builder with actual prefix-columnar flags.\n data:=make([]byte,page.PageSize)\n b:=NewBuilderWithOptions(data,page.PageTypeLeaf,BuilderOptions{LeafPrefixCompression:true,LeafColumnar:true})\n for _,key:=range dotBlockFixtures[name] {\n  if err:=b.AddLeafEntry(dotBlockKey(key),[]byte(\"v\"),0,page.ValuePtr{});err!=nil {panic(\"synthetic original Builder rejected row\")}\n }\n n:=b.Finish()\n if n==nil||n.Count()!=uint16(len(dotBlockFixtures[name]))||n.Type()!=page.PageTypeLeaf {panic(\"different synthetic native leaf\")}\n if err:=n.leafColumnarPrefixV2EnsureMeta();err!=nil {panic(\"different synthetic prefix metadata\")}\n if n.leafColPrefixPrefixStart!=NodeHeaderSize+5*int(n.Count()) {panic(\"different native fixture prefix geometry\")}\n return n,n.leafColPrefixKeysBlobBase,n.leafColPrefixPrefixStart,n.Count()\n}\nfunc DotBlockWithMetaProbe(w io.Writer) error {\n // Exact fixture bytes are synthetic, but streams still owner-only; no raw\n // pages, row data or observation fingerprint included in public artifacts.\n fixtureRaw:=map[string][]byte{}\n for _,name:=range []string{\"numeric\",\"variable\",\"larger\",\"wide\"} {\n  n,k,p,c:=dotBlockFixture(name)\n  fixtureRaw[name]=append([]byte(nil),n.data...)\n  if _,e:=fmt.Fprintf(w,\"F %s %d %d %d %x\\n\",name,k,p,c,n.data);e!=nil{return e}\n }\n for _,r:=range dotBlockCases {\n  n,k,p,c:=dotBlockFixture(r.fixture)\n  if !bytes.Equal(n.data,fixtureRaw[r.fixture]) {panic(\"different per-row original Builder bytes\")}\n  data:=n.data\n  if r.name==\"restart_directory_value\"||r.name==\"nonzero_restart_prefix\"||r.name==\"loop_directory_inversion\" {data=make([]byte,len(n.data));copy(data,n.data)}\n  switch r.name {\n  case \"key_directory_extent\":data=data[:17]\n  case \"prefix_directory_extent\":p=15\n  case \"restart_directory_value\":binary.LittleEndian.PutUint16(data[NodeHeaderSize+int(r.start)*2:],uint16(k-1))\n  case \"nonzero_restart_prefix\":binary.LittleEndian.PutUint16(data[p+int(r.start)*2:],1)\n  case \"loop_directory_inversion\":\n   previous:=binary.LittleEndian.Uint16(data[NodeHeaderSize+2:])\n   binary.LittleEndian.PutUint16(data[NodeHeaderSize+4:],previous-1)\n  }\n  decodedTarget:=dotBlockKey(r.target);target:=make([]byte,len(decodedTarget));copy(target,decodedTarget)\n  inputBytes:=append([]byte(nil),data...); targetBytes:=append([]byte(nil),target...); receiverBytes:=append([]byte(nil),n.data...)\n  nilData,nilTarget:=data==nil,target==nil\n  ld,cd,lt,ct:=len(data),cap(data),len(target),cap(target)\n  typ,count,base,prefix:=n.ptype,n.count,n.leafColPrefixKeysBlobBase,n.leafColPrefixPrefixStart\n  idx,found,e:=n.searchLeafColumnarPrefixV2BlockWithMeta(data,c,k,p,r.start,r.end,target)\n  code:=0;if e==ErrCorruptedNode {code=1}else if e!=nil {code=2}\n  unchanged:=(data==nil)==nilData&&(target==nil)==nilTarget&&len(data)==ld&&cap(data)==cd&&len(target)==lt&&cap(target)==ct&&bytes.Equal(inputBytes,data)&&bytes.Equal(targetBytes,target)&&bytes.Equal(receiverBytes,n.data)&&n.ptype==typ&&n.count==count&&n.leafColPrefixKeysBlobBase==base&&n.leafColPrefixPrefixStart==prefix\n  if _,er:=fmt.Fprintf(w,\"R %s %d %t %d %t %d %d\\n\",r.name,idx,found,code,unchanged,ld,cd);er!=nil{return er}\n }\n return nil\n}\n"
RUST_DRIVER="#![allow(non_camel_case_types,non_snake_case,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]\nmod go_memory;\nmod go_memory_types;\nmod go_callable;\nmod go_interface;\nmod go_interface_std;\nmod go_fmt_scalar;\nmod go_root_cut_abi;\nmod go_root_observation_abi;\nmod leaf_compare_root;\nmod leaf_compare_types;\nmod node_get16_root;\nmod be16;\nmod be32;\nmod be64;\nmod compose_root;\n@RUNTIME@\nmod root;\nuse go_memory::{Ptr,Slice};\nuse go_memory_types::@NODE@ as Node;\nuse go_interface::{BoxBuilder,EqualityFault,InterfaceValue,TypeInfo,TypeKey,MethodKey};\nuse std::{cell::RefCell,rc::Rc};\ntype Marker=Option<Rc<u8>>;\nconst ERR_TYPE:TypeInfo=TypeInfo{key:TypeKey(0x381ac091),name:\"synthetic canonical corrupt marker\",comparable:true};\nconst ERR_METHOD:MethodKey=MethodKey(0x381ac092);\nfn marker()->InterfaceValue {\n BoxBuilder::new(ERR_TYPE,Some(Rc::new(1u8)),&[ERR_METHOD]).method(ERR_METHOD,|_:&Marker,():()|b\"corrupt\".to_vec())\n .comparable(|a,b|Ok::<bool,EqualityFault>(match(a,b){(None,None)=>true,(Some(x),Some(y))=>Rc::ptr_eq(x,y),_=>false}))\n .key_validator(|_|Ok::<(),EqualityFault>(())).finish()\n}\n#[derive(Clone,Default,Debug,PartialEq,Eq)]\nstruct Ledger{get16:u32,compare:u32,be64:u32,compose:u32,fallback:u32,live_err:u32,compose_be16:u32,compose_be32:u32,compose_be64:u32}\nthread_local!{\n static BAD:InterfaceValue=marker();\n static ROOT_LEDGER:RefCell<Ledger>=RefCell::new(Ledger::default());\n static ACTIVE:RefCell<Ptr<Node>>=RefCell::new(Ptr::default());\n}\nfn bad()->InterfaceValue{BAD.with(Clone::clone)}\nfn read16(a:&[u8],i:i64)->Option<usize>{let u=usize::try_from(i).ok()?;Some(u16::from_le_bytes([*a.get(u)?,*a.get(u.checked_add(1)?)?]) as usize)}\nfn fallback_decode(data:Slice<u8>,count:u16,base:i64,prefix:i64,start:u16,end:u16,restart_dir:i64,restart:Slice<u8>,restart_end:i64,target:Slice<u8>)->(u16,bool,InterfaceValue){\n // Explicit handwritten fallback: bounded independent decode of the\n // selected valid synthetic prefix block, not a generated original.\n // Its nested work is not counted as generated root cut invocations.\n let a=data.to_vec();let wanted=target.to_vec();let mut prev=restart.to_vec();\n let corrupt=||(0,false,bad());\n if prev.as_slice()>=wanted.as_slice(){return corrupt();}\n let mut cur_start=match usize::try_from(restart_end){Ok(v)=>v,Err(_)=>return corrupt()};\n let mut next_dir=match restart_dir.checked_add(4){Some(v)=>v,None=>return corrupt()};\n let mut pref_off=match prefix.checked_add(i64::from(start.wrapping_add(1))*2){Some(v)=>v,None=>return corrupt()};\n let mut idx=start.wrapping_add(1);\n while idx<end{\n  let cur_end=if idx.wrapping_add(1)<count{let v=match read16(&a,next_dir){Some(v)=>v,None=>return corrupt()};next_dir=match next_dir.checked_add(2){Some(v)=>v,None=>return corrupt()};v}else{a.len()};\n  if i64::try_from(cur_start).unwrap_or(i64::MAX)<base||cur_end<cur_start||cur_end>a.len(){return corrupt();}\n  let n=match read16(&a,pref_off){Some(v)=>v,None=>return corrupt()};\n  pref_off=match pref_off.checked_add(2){Some(v)=>v,None=>return corrupt()};\n  if n>prev.len(){return corrupt();}\n  let mut key=prev[..n].to_vec();key.extend_from_slice(&a[cur_start..cur_end]);cur_start=cur_end;\n  if key.as_slice()>=wanted.as_slice(){return(idx,key==wanted,InterfaceValue::nil())}\n  prev=key;idx=idx.wrapping_add(1);\n }\n (end,false,InterfaceValue::nil())\n}\nstruct ComposeCuts;\nimpl go_root_observation_abi::RootCuts for ComposeCuts{\n fn cut_g_getUint16BEAt_47eb89f7e92d9960(a:Slice<u8>,off:i64)->u16{ROOT_LEDGER.with(|x|x.borrow_mut().compose_be16+=1);be16::s_1_g_getUint16BEAt(a,off)}\n fn cut_g_getUint32BEAt_27f39c5d07f6c73e(a:Slice<u8>,off:i64)->u32{ROOT_LEDGER.with(|x|x.borrow_mut().compose_be32+=1);be32::s_1_g_getUint32BEAt(a,off)}\n fn cut_g_getUint64BEAt_ae75635e0b1bcfda(a:Slice<u8>,off:i64)->u64{ROOT_LEDGER.with(|x|x.borrow_mut().compose_be64+=1);be64::s_1_g_getUint64BEAt(a,off)}\n}\nstruct Cuts;\nimpl go_root_cut_abi::RootCuts for Cuts{\n fn @ERROR_CUT@()->InterfaceValue{ROOT_LEDGER.with(|x|x.borrow_mut().live_err+=1);bad()}\n fn @GET16_CUT@(a:Slice<u8>,off:i64)->u16{ROOT_LEDGER.with(|x|x.borrow_mut().get16+=1);node_get16_root::s_1_g_getUint16At(a,off)}\n fn @COMPARE_CUT@(a:Slice<u8>,b:Slice<u8>)->i64{ROOT_LEDGER.with(|x|x.borrow_mut().compare+=1);leaf_compare_root::s_1_g_compareLeafKey(a,b)}\n fn @BE64_CUT@(a:Slice<u8>,off:i64)->u64{ROOT_LEDGER.with(|x|x.borrow_mut().be64+=1);be64::s_1_g_getUint64BEAt(a,off)}\n fn @COMPOSE_CUT@(prev:u64,a:Slice<u8>,off:i64,suffix:i64)->u64{ROOT_LEDGER.with(|x|x.borrow_mut().compose+=1);compose_root::s_1_g_composePrefixVirtualKeyU64At::<ComposeCuts>(prev,a,off,suffix)}\n fn @FALLBACK_CUT@(n:Ptr<Node>,a:Slice<u8>,count:u16,base:i64,prefix:i64,start:u16,end:u16,restart_dir:i64,restart:Slice<u8>,restart_end:i64,target:Slice<u8>)->(u16,bool,InterfaceValue){\n  assert!(ACTIVE.with(|x|n.same(&*x.borrow())));\n  ROOT_LEDGER.with(|x|x.borrow_mut().fallback+=1);\n  fallback_decode(a,count,base,prefix,start,end,restart_dir,restart,restart_end,target)\n }\n}\n\nfn decode_hex(s:&str)->Vec<u8>{\n assert!(s.len()%2==0&&s.is_ascii());\n (0..s.len()).step_by(2).map(|i|u8::from_str_radix(&s[i..i+2],16).unwrap()).collect()\n}\nfn set16(a:&Slice<u8>,off:i64,v:u16){let b=v.to_le_bytes();a.set(off,b[0]);a.set(off+1,b[1]);}\nfn descriptor(x:&Slice<u8>)->(bool,i64,i64,Vec<u8>){(x.is_nil(),x.len(),x.cap(),x.to_vec())}\nfn main(){\n let fixture_path=std::env::args().nth(1).expect(\"private fixture input\");\n let input=std::fs::read_to_string(fixture_path).unwrap();\n let mut fixtures=std::collections::BTreeMap::new();\n for l in input.lines(){\n  let p:Vec<_>=l.split_ascii_whitespace().collect();assert_eq!(p.len(),6);assert_eq!(p[0],\"F\");\n  let base=p[2].parse::<i64>().unwrap();let prefix=p[3].parse::<i64>().unwrap();let count=p[4].parse::<u16>().unwrap();\n  let raw=decode_hex(p[5]);assert_eq!(raw.len(),4096);assert!(fixtures.insert(p[1].to_owned(),(base,prefix,count,raw)).is_none());\n }\n assert_eq!(fixtures.len(),4);\n let cases=[\n (\"empty_interval\",\"numeric\",\"6772700000000000000003\",2u16,2u16),\n (\"restart_before\",\"numeric\",\"6772700000000000000000\",0u16,4u16),\n (\"restart_hit\",\"numeric\",\"6772700000000000000001\",0u16,4u16),\n (\"fast_first_successor\",\"numeric\",\"6772700000000000000003\",0u16,4u16),\n (\"fast_middle_insert\",\"numeric\",\"6772700000000000000004\",0u16,4u16),\n (\"fast_last_successor\",\"numeric\",\"6772700000000000000009\",0u16,4u16),\n (\"fast_after\",\"numeric\",\"677270000000000000000b\",0u16,4u16),\n (\"fast_partial_limit\",\"numeric\",\"6772700000000000000008\",0u16,3u16),\n (\"length_mismatch\",\"numeric\",\"677270000000000000000378\",0u16,4u16),\n (\"prefix_mismatch\",\"numeric\",\"6772710000000000000000\",0u16,4u16),\n (\"guarded_break_insert\",\"variable\",\"6772700000000000000003\",0u16,3u16),\n (\"guarded_break_hit\",\"variable\",\"6772700000000000000005\",0u16,3u16),\n (\"guarded_break_after\",\"variable\",\"6772700000000000000009\",0u16,3u16),\n (\"nonzero_restart_hit\",\"larger\",\"6772700000000000000011\",16u16,20u16),\n (\"nonzero_fast_hit\",\"larger\",\"6772700000000000000013\",16u16,20u16),\n (\"nonzero_fast_after\",\"larger\",\"6772700000000000000015\",16u16,20u16),\n (\"key_directory_extent\",\"numeric\",\"6772700000000000000001\",0u16,4u16),\n (\"prefix_directory_extent\",\"numeric\",\"6772700000000000000001\",0u16,4u16),\n (\"restart_directory_value\",\"numeric\",\"6772700000000000000001\",0u16,4u16),\n (\"nonzero_restart_prefix\",\"numeric\",\"6772700000000000000001\",0u16,4u16),\n (\"loop_directory_inversion\",\"numeric\",\"6772700000000000000009\",0u16,4u16),\n (\"wide_suffix_chain\",\"wide\",\"6772700101010101010101\",0u16,9u16),\n ];\n for (label,fixture,target_hex,start,end) in cases{\n  let(base,prefix,count,raw)=fixtures.get(fixture).unwrap();let(base,prefix,count)=(*base,*prefix,*count);\n  let page=Slice::literal(raw.clone());let ptype=u16::from_le_bytes([raw[12],raw[13]])&0x003f;\n  // Prior complete checked Node record must be independently normalized\n  // against the newly emitted types before these exact field identifiers\n  // are substituted. Explicit hand construction, not generated Builder.\n  let n=Ptr::new(Node{\n   @DATA@:page.clone(),@COUNT@:count,@PTYPE@:ptype,@META_VALID@:true,@META_COUNT@:count,\n   @VAL_DIR@:16+i64::from(count)*2,@FLAGS_START@:16+i64::from(count)*4,@PREFIX_START@:prefix,\n   @REV_START@:16+i64::from(count)*7,@HEADER_END@:16+i64::from(count)*7,@KEY_BASE@:base,\n   ..Node::default()\n  });\n  ACTIVE.with(|x|*x.borrow_mut()=n.clone());\n  let mut data=if [\"restart_directory_value\",\"nonzero_restart_prefix\",\"loop_directory_inversion\"].contains(&label){Slice::literal(raw.clone())}else{page.clone()};\n  let mut prefix_arg=prefix;\n  match label{\n   \"key_directory_extent\"=>data=data.view(Some(0),Some(17),None),\n   \"prefix_directory_extent\"=>prefix_arg=15,\n   \"restart_directory_value\"=>set16(&data,16+i64::from(start)*2,u16::try_from(base-1).unwrap()),\n   \"nonzero_restart_prefix\"=>set16(&data,prefix+i64::from(start)*2,1),\n   \"loop_directory_inversion\"=>set16(&data,20,u16::from_le_bytes([raw[18],raw[19]])-1),\n   _=>{}\n  }\n  let target=Slice::literal(decode_hex(target_hex));\n  let before=(descriptor(&data),descriptor(&target),descriptor(&page));\n  let cached=n.deref_place().load();\n  ROOT_LEDGER.with(|x|*x.borrow_mut()=Ledger::default());\n  let(idx,found,e)=root::@ROOT@::<Cuts>(n.clone(),data.clone(),count,base,prefix_arg,start,end,target.clone());\n  let code=if e.is_nil(){0}else if BAD.with(|x|e.go_equal(x).unwrap()){1}else{2};\n  let got=n.deref_place().load();\n  let unchanged=before==(descriptor(&data),descriptor(&target),descriptor(&page))&&descriptor(&got.@DATA@)==descriptor(&cached.@DATA@)&&\n   got.@COUNT@==cached.@COUNT@&&got.@PTYPE@==cached.@PTYPE@&&got.@KEY_BASE@==cached.@KEY_BASE@&&got.@PREFIX_START@==cached.@PREFIX_START@&&\n   got.@META_VALID@==cached.@META_VALID@&&got.@META_COUNT@==cached.@META_COUNT@&&got.@VAL_DIR@==cached.@VAL_DIR@&&got.@FLAGS_START@==cached.@FLAGS_START@&&got.@REV_START@==cached.@REV_START@&&got.@HEADER_END@==cached.@HEADER_END@;\n  let calls=ROOT_LEDGER.with(|x|x.borrow().clone());\n  println!(\"R {} {} {} {} {} {} {} {} {} {} {} {} {} {} {} {}\",label,idx,found,code,unchanged,data.len(),data.cap(),calls.get16,calls.compare,calls.be64,calls.compose,calls.fallback,calls.live_err,calls.compose_be16,calls.compose_be32,calls.compose_be64);\n  ACTIVE.with(|x|*x.borrow_mut()=Ptr::default());\n }\n}\n"


# Held only: future emitted BlockWithMeta witness custody. These helpers
# must be composed with actual measured positive rows; no local-positive claim.
def bind_cut_target(local, r, op, producers, values, places):
    site=r["site"]
    if site["kind"]=="direct_function":
        need(not op.get("callee") and op.get("symbol")==r["symbol"] and
            op.get("instance")==r["instance"] and not r.get("method_value") and
            not r.get("receiver_value"),"different receiverless physical cut target")
        return
    need(site["kind"]=="direct_method" and site["go_start"]==66200 and
        site["go_end"]==66352 and not op.get("symbol") and not op.get("instance") and
        op.get("callee")==r["method_value"]>0 and r["receiver_value"]>0,
        "different exact fallback bound method invocation")
    method=producers[r["method_value"]];recv=producers[r["receiver_value"]]
    sel_span={"known":True,"go_start":66200,"go_end":66200+len("n.searchLeafColumnarPrefixV2BlockGeneric")}
    id_span={"known":True,"go_start":66200,"go_end":66201}
    need(method["op"]=="method_ref" and method.get("symbol")==r["symbol"] and
        method.get("instance")==r["instance"] and method["span"]==sel_span==values[r["method_value"]]["span"] and
        method["inputs"]==[r["receiver_value"]] and method["results"]==[r["method_value"]] and
        not method["places"] and not method.get("field_path") and
        recv["op"]=="load" and not recv["inputs"] and len(recv["places"])==1 and
        recv["results"]==[r["receiver_value"]] and recv["span"]==sel_span==values[r["receiver_value"]]["span"] and
        recv["block"]==method["block"]==op["block"] and recv["index"]<method["index"]<op["index"],
        "different exact bound method and receiver sample producers")
    place=places[recv["places"][0]]
    formals=[x for x in local["formal_rows"] if x["index"]==-1 and x["name"]=="n"]
    need(len(formals)==1 and place["symbol"]==formals[0]["symbol"] and
        place["kind"]=="symbol" and place["name"]=="n" and place["span"]==id_span and
        place["type"]==recv["type"]==values[r["receiver_value"]]["type"]==formals[0]["type"] and
        not place.get("parent") and not place.get("base") and not place.get("index") and not place.get("field_path"),
        "different exact canonical fallback receiver place")

def bind_error_load(r,op,places,values):
    place=places[r["place"]];value=values[r["value"]]
    need(op["op"]=="load" and op["span"]==r["span"]==place["span"]==value["span"] and
        not op["inputs"] and op["places"]==[r["place"]] and op["results"]==[r["value"]] and
        place["kind"]=="symbol" and place["symbol"]==r["symbol"] and place["name"]=="ErrCorruptedNode" and
        place["type"]==value["type"]==op["type"]=="error" and
        not place.get("parent") and not place.get("base") and not place.get("index") and not place.get("field_path"),
        "different exact same-owner error physical load source")

def bind_equal_predicate(row,ops,places,values,terms):
    # Closed independent join: complete temporary census plus exact branch input.
    # More complex left expression remains a separately verified source/CFG seam.
    head,skip,join,right=(row["logical_head"],row["logical_skip"],row["logical_join"],row["block"])
    slot=row["logical_slot"]
    def block(b):
        rr=sorted((r for (i,_),r in ops.items() if i==b),key=lambda r:r["index"])
        need([r["index"] for r in rr]==list(range(len(rr))),"different logical block instruction coordinates")
        return rr
    h,b,s,j=map(block,(head,right,skip,join))
    need(len(h)>=3 and len(b)==row["instruction"]+2 and len(s) in (1,2) and len(j)==1,
        "different exact logical temp initialization/right/skip/join shape")
    declare,zero,init=h[-3:]
    logical_span=declare["span"]
    def at_slot(p):
        return p["kind"]=="symbol" and p.get("symbol")==slot and p["type"]=="bool" and p["span"]==logical_span and not any(p.get(k) for k in ("parent","base","index","field_path"))
    def store(op,value):
        return op["op"]=="store" and op["inputs"]==[value] and not op["results"] and len(op["places"])==1 and at_slot(places[op["places"][0]]) and op["span"]==logical_span and not op.get("type")
    need(declare["op"]=="declare" and declare.get("symbol")==slot and declare["type"]=="bool" and
        not declare["inputs"] and not declare["results"] and not declare["places"] and
        zero["op"]=="zero" and zero["type"]=="bool" and zero["span"]==logical_span and len(zero["results"])==1 and
        store(init,zero["results"][0]) and store(b[-1],row["result"]) and
        len(terms[head]["inputs"])==1,"different exact logical initialization and Equal right result")
    lhs=terms[head]["inputs"][0]
    if len(s)==2:
        conv=s[0]
        need(conv["op"]=="convert" and conv["inputs"]==[lhs] and len(conv["results"])==1 and conv["type"]=="bool" and conv["span"]==logical_span,
            "different logical left conversion")
        lhs=conv["results"][0]
    need(store(s[-1],lhs),"different exact short-circuit skip store")
    load=j[0]
    need(load["op"]=="load" and not load["inputs"] and len(load["places"])==1 and at_slot(places[load["places"][0]]) and
        len(load["results"])==1 and load["type"]=="bool" and load["span"]==logical_span and
        values[load["results"][0]]["span"]==logical_span and terms[join]["inputs"]==load["results"],
        "different exact Equal logical join branch input")
    expected={(head,declare["index"]),(head,init["index"]),(right,b[-1]["index"]),(skip,s[-1]["index"]),(join,load["index"])}
    actual={k for k,x in ops.items() if x.get("symbol")==slot or any(places[p].get("symbol")==slot for p in x["places"])}
    need(actual==expected and all(at_slot(p) for p in places.values() if p.get("symbol")==slot),"different complete logical temporary storage")

def reject_contradictory_root_unavailable(raw,decls,focus):
    if focus["status"]=="root_unavailable" and ORIGINAL_ID in decls:
        # A genuine ineligible declaration is separate from the exact pinned root.
        # Do not silently turn a mismatched root row into unavailability.
        exactly_source(raw,decls)
        raise ProbeError("eligible exact checked root contradicts root_unavailable")

# Execute only against an actual positively verified local receipt once
# available; negative copies alone establish no actual compiler behavior.
def copied_future_controls(local, cuts, opaque, decls):
    def checked_copy(change, tester, reason):
        copy=json.loads(json.dumps(local))
        change(copy)
        try:tester(copy)
        except ProbeError as err:
            need(str(err)==reason,"different expected copied positive custody discriminator")
            return
        raise ProbeError("accepted copied positive custody mutation")
    def direct_target(x):
        r=next(r for r in x["calls"] if r["site"]["kind"]=="direct_function")
        op=next(i for i in x["instruction_rows"] if (i["block"],i["index"])==(r["block"],r["instruction"]))
        op["symbol"]=r["symbol"]+1
    def method_target(x):
        r=next(r for r in x["calls"] if r["site"]["kind"]=="direct_method")
        op=next(i for i in x["instruction_rows"] if r["method_value"] in i["results"])
        op["instance"]=r["instance"]+1
    def error_span(x):
        a,b=x["same_owner_error_reads"][:2]
        a["span"],b["span"]=b["span"],a["span"]
    def error_symbol(x):
        row=x["same_owner_error_reads"][0]
        place=next(p for p in x["place_rows"] if p["id"]==row["place"])
        place["symbol"]=row["symbol"]+1
    def equal_branch(x):
        r=x["canonical_bytes_equal_calls"][0]
        join=r["compound_guard"]["branch"] if r.get("compound_guard") else r["logical_join"]
        term=next(t for t in x["terminator_rows"] if t["block"]==join)
        term["inputs"]=[r["result"]]
    # Qualifier must dispatch independent direct/error/stock bind helpers,
    # separate from this copied control harness to avoid recursive controls.
    def tester(x):verify_positive_custody_only(x,cuts,opaque,decls)
    for mutate,reason in ((direct_target,"different receiverless physical cut target"),
                          (method_target,"different exact bound method and receiver sample producers"),
                          (error_span,"different exact same-owner error physical load source"),
                          (error_symbol,"different exact same-owner error physical load source"),
                          (equal_branch,"different chained actual Equal condition and final branch input")):
        checked_copy(mutate,tester,reason)
    return 5

# Future compound receipt: neutral actual ordinary serializer already emits
# Logical rows, but selected-block's structured region proof remains pending.
# Retain condition-only custody even if final structured guard uses a
# different outer continuation schema.
def bind_equal_compound_predicate(row,ops,places,values,terms):
    guard=row["compound_guard"]
    logical=guard["logical"]
    span=lambda a,b:{"known":True,"go_start":a,"go_end":b}
    expected={(65078,65121),(65078,65180)}
    by_span={(x["span"]["go_start"],x["span"]["go_end"]):x for x in logical}
    need(len(logical)==len(by_span)==2 and set(by_span)==expected,"different complete original compound Equal logical roster")
    def block(b):
        rr=sorted((r for (i,_),r in ops.items() if i==b),key=lambda r:r["index"])
        need([r["index"] for r in rr]==list(range(len(rr))),"different compound logical block coordinates")
        return rr
    def prove(x):
        head,rhs,skip,join,rx=(x[k] for k in ("head","rhs","skip","join","right_exit"))
        sp=x["span"];sid=x["slot"]
        need(terms[head]["kind"]=="branch" and terms[head]["inputs"]==[x["left_value"]] and
            terms[head]["targets"]==[rhs,skip] and terms[skip]["kind"]==terms[rx]["kind"]=="jump" and
            terms[skip]["targets"]==terms[rx]["targets"]==[join],"different exact original LAND polarity")
        predecessors=lambda v:{b for b,t in terms.items() if v in t["targets"]}
        need(predecessors(rhs)==predecessors(skip)=={head} and predecessors(join)=={skip,rx},"different exact logical arm/join predecessors")
        h,b,s,j=map(block,(head,rx,skip,join))
        need(len(h)>=3 and len(b)>=2 and len(s) in (1,2) and len(j)>=1,"different exact compound temporary geometry")
        declare,zero,init=h[-3:]
        def at_slot(p):
            return p["kind"]=="symbol" and p.get("symbol")==sid and p["type"]==declare["type"] and p["span"]==sp and not any(p.get(k) for k in ("parent","base","index","field_path"))
        def store(op,v):
            return op["op"]=="store" and op["inputs"]==[v] and not op["results"] and len(op["places"])==1 and at_slot(places[op["places"][0]]) and op["span"]==sp and not op.get("type")
        need(declare["op"]=="declare" and declare.get("symbol")==sid and declare["span"]==sp and
            not declare["inputs"] and not declare["results"] and not declare["places"] and
            zero["op"]=="zero" and zero["type"]==declare["type"] and zero["span"]==sp and len(zero["results"])==1 and store(init,zero["results"][0]),
            "different exact compound temporary initialization")
        def contextual(v,preceding):
            if preceding and preceding[-1]["op"]=="convert" and preceding[-1]["inputs"]==[v] and preceding[-1]["span"]==sp and len(preceding[-1]["results"])==1:
                return preceding[-1]["results"][0]
            return v
        lv=contextual(x["left_value"],s[:-1]);rv=contextual(x["right_value"],b[:-1])
        need(store(s[-1],lv) and store(b[-1],rv),"different exact compound right/skip value storage")
        load=j[0]
        need(load["op"]=="load" and not load["inputs"] and len(load["places"])==1 and at_slot(places[load["places"][0]]) and
            load["results"]==[x["result"]] and load["type"]==declare["type"] and load["span"]==sp==values[x["result"]]["span"],
            "different exact compound joined temporary load")
        expected_ops={(head,declare["index"]),(head,init["index"]),(rx,b[-1]["index"]),(skip,s[-1]["index"]),(join,load["index"])}
        actual={k for k,v in ops.items() if v.get("symbol")==sid or any(places[p].get("symbol")==sid for p in v["places"])}
        need(actual==expected_ops and all(at_slot(p) for p in places.values() if p.get("symbol")==sid),"different complete compound logical storage")
    inner,outer=by_span[(65078,65121)],by_span[(65078,65180)]
    prove(inner);prove(outer)
    need(inner["result"]==outer["left_value"] and inner["join"]==outer["head"] and outer["right_value"]==row["result"] and outer["right_exit"]==row["block"] and
        terms[outer["join"]]["kind"]=="branch" and terms[outer["join"]]["inputs"]==[outer["result"]] and
        guard["branch"]==outer["join"] and guard["condition"]==outer["result"],
        "different chained actual Equal condition and final branch input")
    return True


def qualify_structured_equal_operands(local,opaque):
    # Verify the serialized physical stock row from the actual checked root.
    # Canonical source and per-instance binding are independently checked
    # by the qualified generic compiler; this re-joins exact original sites.
    rows=local["instruction_rows"];values={r["id"]:r for r in local["value_rows"]};places={r["id"]:r for r in local["place_rows"]}
    ops={(r["block"],r["index"]):r for r in rows}
    producers={v:r for r in rows for v in r["results"]}
    need(len(producers)==sum(len(r["results"]) for r in rows),"duplicate stock value producer")
    stock=local["canonical_bytes_equal_calls"]
    need(len(stock)==1,"different actual canonical stock physical census")
    row=stock[0]
    signature=row["signature"].replace("[]uint8","[]byte").replace("a, b []byte","a []byte, b []byte")
    need(row["site"]==opaque and opaque["go_start"]==65125 and opaque["go_end"]==65180 and row["sdk_file"]=="bytes/bytes.go" and
        row["sdk_file_sha256"]=="2228844174e0f9b5e751bade463cb9ad5f0cd8ef209f5cabcb3cc18d8844438c" and
        row["sdk_declaration_sha256"]=="0c931a579a1fe01c38f46aaca9eebe552e26cfb8805ac844afa680147455bee5" and
        signature in ("func(a []byte, b []byte) bool","func([]byte, []byte) bool") and row["result_use"]=="compound_structured_guard" and
        row["provider_authority"] is False and row["execution_authority"] is False and row["instance"]>0 and row["symbol"]>0 and
        row.get("compound_guard") is not None,
        "different exact original canonical stock source/physical receipt")
    call=ops[(row["block"],row["instruction"])]
    span=lambda a,b:{"known":True,"go_start":a,"go_end":b}
    need(call["op"]=="call" and call["span"]==span(65125,65180) and call["symbol"]==row["symbol"] and call["instance"]==row["instance"] and
        call["type"].replace("[]uint8","[]byte").replace("a, b []byte","a []byte, b []byte")==signature and not call.get("callee") and not call.get("spread") and
        not call["places"] and not call["bound_mask"] and call["inputs"]==row["inputs"] and len(call["inputs"])==2 and
        call["results"]==[row["result"]] and values[row["result"]]["type"]=="bool" and values[row["result"]]["span"]==call["span"],
        "different actual canonical stock call instruction")
    def sample(value,start,end,name,kind):
        op=producers[value];v=values[value]
        need(op["op"]=="load" and op["results"]==[value] and len(op["places"])==1 and not op["inputs"] and
            op["span"]==span(start,end)==v["span"] and op["type"].replace("[]uint8","[]byte")==kind==v["type"].replace("[]uint8","[]byte") and
            op["block"]==call["block"],"different exact stock descriptor sample producer")
        place=places[op["places"][0]]
        need(place["kind"]=="symbol" and place["name"]==name and place["span"]==v["span"] and place["symbol"]>0 and
            place["type"].replace("[]uint8","[]byte")==kind and not place.get("parent") and not place.get("base") and not place.get("index") and
            not place.get("field_path"),"different exact original stock sample place")
        return op["index"],place["symbol"]
    floor=-1;bound_symbols=[];base_symbols=[]
    for v,a,b,bs,be,hs,he,name in ((call["inputs"][0],65137,65159,65137,65147,65149,65158,"restartKey"),
                                  (call["inputs"][1],65161,65179,65161,65167,65169,65178,"target")):
        view=producers[v];value=values[v]
        need(view["op"]=="slice_view" and view["span"]==span(a,b)==value["span"] and view["type"].replace("[]uint8","[]byte")=="[]byte"==value["type"].replace("[]uint8","[]byte") and
            view["results"]==[v] and view["bound_mask"]==2 and len(view["inputs"])==2 and not view["places"] and view["block"]==call["block"],
            "different exact original lexical stock slice view")
        bi,base=sample(view["inputs"][0],bs,be,name,"[]byte")
        hi,bound=sample(view["inputs"][1],hs,he,"commonLen","int")
        need(floor<bi<hi<view["index"]<call["index"],"different exact ordered stock view argument samples")
        floor=view["index"];base_symbols.append(base);bound_symbols.append(bound)
    target=[r for r in local["formal_rows"] if r["name"]=="target"]
    need(len(target)==1 and target[0]["symbol"]==base_symbols[1] and base_symbols[0]!=base_symbols[1] and
        bound_symbols[0]==bound_symbols[1] and bound_symbols[0] not in base_symbols,"different actual lexical stock argument symbol samples")
    return {"two_ordered_lexical_slice_views":True}




BLOCK_SOURCE_GEOMETRY=json.loads("{\"guard\":[{\"start\":63718,\"end\":63778,\"logical\":0,\"text\":\"if blockStart >= blockEnd\",\"logicalSpans\":[],\"logicalToken\":null},{\"start\":63887,\"end\":63931,\"logical\":0,\"text\":\"if blockEnd < count\",\"logicalSpans\":[],\"logicalToken\":null},{\"start\":63933,\"end\":64038,\"logical\":1,\"text\":\"if restartKeyDirOff < NodeHeaderSize || keyDirNeeded > len(data)\",\"logicalSpans\":[[63936,63997]],\"logicalToken\":\"||\"},{\"start\":64090,\"end\":64193,\"logical\":1,\"text\":\"if prefixStart < NodeHeaderSize || prefixDirNeeded > len(data)\",\"logicalSpans\":[[64093,64152]],\"logicalToken\":\"||\"},{\"start\":64278,\"end\":64364,\"logical\":0,\"text\":\"if blockStart+1 < count\",\"logicalSpans\":[],\"logicalToken\":null},{\"start\":64366,\"end\":64492,\"logical\":2,\"text\":\"if restartStart < keysBlobBase || restartEnd < restartStart || restartEnd > len(data)\",\"logicalSpans\":[[64369,64425],[64369,64451]],\"logicalToken\":\"||\"},{\"start\":64547,\"end\":64631,\"logical\":0,\"text\":\"if getUint16At(data, restartPrefixOff) != 0\",\"logicalSpans\":[],\"logicalToken\":null},{\"start\":64763,\"end\":64814,\"logical\":0,\"text\":\"if cmp >= 0\",\"logicalSpans\":[],\"logicalToken\":null},{\"start\":65075,\"end\":66190,\"logical\":2,\"text\":\"if commonLen >= 0 && len(target) == restartLen && bytes.Equal(restartKey[:commonLen], target[:commonLen])\",\"logicalSpans\":[[65078,65121],[65078,65180]],\"logicalToken\":\"&&\"},{\"start\":65516,\"end\":65613,\"logical\":0,\"text\":\"if idx+1 < count\",\"logicalSpans\":[],\"logicalToken\":null},{\"start\":65617,\"end\":65729,\"logical\":2,\"text\":\"if curStart < keysBlobBase || curEnd < curStart || curEnd > dataLen\",\"logicalSpans\":[[65620,65664],[65620,65684]],\"logicalToken\":\"||\"},{\"start\":65874,\"end\":65971,\"logical\":2,\"text\":\"if relPrefix < 0 || relPrefix > 8 || suffixLen != 8-relPrefix\",\"logicalSpans\":[[65877,65907],[65877,65935]],\"logicalToken\":\"||\"},{\"start\":66070,\"end\":66134,\"logical\":0,\"text\":\"if prevU >= targetU\",\"logicalSpans\":[],\"logicalToken\":null},{\"start\":66141,\"end\":66187,\"logical\":0,\"text\":\"if fastOK\",\"logicalSpans\":[],\"logicalToken\":null}],\"ret\":[[63748,63775],[64002,64035],[64157,64190],[64456,64489],[64595,64628],[64779,64811],[65691,65724],[66096,66129],[66156,66183],[66193,66352]],\"loop\":{\"start\":65441,\"end\":66138,\"logical\":0,\"text\":\"for idx := blockStart + 1; idx < blockEnd; idx++\"},\"statements\":55,\"breakSpan\":[65961,65966],\"initSpan\":[65452,65466]}")
def qualify_structured_block(local,cuts,opaque,decls):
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
    need(seen==set(cuts) and len(seen)==10,"different complete physical cut roster")
    errors=local["same_owner_error_reads"];want={(i,i+16) for i in (64019,64174,64473,64612,65708)}
    got=set();symbols=set();ep=set();ev=set()
    for r in errors:
        span=r["span"];p=(span["go_start"],span["go_end"]);decl=r["declaration"];op=ops[(r["block"],r["instruction"])]
        need(p in want and p not in got and decl["name"]=="ErrCorruptedNode" and decl["package"]=="treedb.dev/internal/node" and decl["go_type"]=="error" and
             decl["go_file"]=="internal/node/node.go" and decl["go_sha256"]=="44d48f9ca5df72f54efdc028e602ed933a13f366de6eec4d9768ba71dc0a4c33" and
             decl["go_start"]==421 and decl["go_end"]==499 and decl["declaration_sha256"]=="fce3ae37f815b79cc814e36a0b50904ba1ead96b7967de761cb8e1f08bacfcc6" and
             terms[r["block"]]["kind"]=="return" and len(terms[r["block"]]["inputs"])==3 and terms[r["block"]]["inputs"][2]==r["value"] and r["symbol"]>0,
             "different exact original returned same-owner error receipt")
        bind_error_load(r,op,places,values);got.add(p);symbols.add(r["symbol"]);ep.add(r["place"]);ev.add(r["value"])
    need(got==want and len(symbols)==1 and len(ep)==len(ev)==5,"different exact five independent error reads")
    stock=local["canonical_bytes_equal_calls"]
    need(len(stock)==1 and stock[0]["site"]==opaque and stock[0]["result_use"]=="compound_structured_guard",
         "different actual structured canonical Equal source")
    qualify_structured_equal_operands(local,opaque) # exact current prior source/view argument check, not legacy simple graph
    bind_equal_compound_predicate(stock[0],ops,places,values,terms)
    geom=BLOCK_SOURCE_GEOMETRY;struct=local["checked_structured_counted_tuple"]
    need(struct["statements"]==geom["statements"]==55 and struct["instructions"]==local["instructions"] and
         struct["terminators"]==local["blocks"] and struct["direct_cuts"]==10 and struct["stock_calls"]==1 and struct["live_error_reads"]==5 and
         struct["execution_authority"] is False and struct["provider_authority"] is False,
         "different exact complete generic structured receipt")
    guard_by={(r["span"]["go_start"],r["span"]["go_end"]):r for r in struct["guards"]}
    need(len(struct["guards"])==len(guard_by)==len(geom["guard"])==14,"different exact guard census")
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
            t=terms[x["head"]];expected=[x["rhs"],x["skip"]] if g["logicalToken"]=="&&" else [x["skip"],x["rhs"]]
            need(t["kind"]=="branch" and t["inputs"]==[x["left_value"]] and t["targets"]==expected and t["span"]==x["span"],
                 "different actual checked nested logical polarity")
    ret={r["block"]:r for r in local["returns"]};need(len(ret)==10 and set(ret)==set(struct["return_blocks"]) and
       {(r["span"]["go_start"],r["span"]["go_end"]) for r in ret.values()}=={tuple(x) for x in geom["ret"]} and
       all(terms[b]["kind"]=="return" and terms[b]["inputs"]==r["inputs"] and len(r["inputs"])==3 and not terms[b]["use_result_slots"] for b,r in ret.items()),
       "different exact complete actual tuple return source/ordinal census")
    loops=local["checked_root_loops"]
    need(len(loops)==1,"different exactly one actual structured counted loop")
    loop=loops[0];g=geom["loop"]
    need(loop["kind"]=="unsigned_count_tuple" and loop["span"]=={"known":True,"go_start":g["start"],"go_end":g["end"]} and not loop["continue_blocks"] and
       len(loop["break_blocks"])==1 and terms[loop["break_blocks"][0]]["targets"]==[loop["exit"]] and
       terms[loop["break_blocks"][0]]["span"]=={"known":True,"go_start":geom["breakSpan"][0],"go_end":geom["breakSpan"][1]} and
       terms[loop["header"]]["inputs"]==[loop["test"]] and terms[loop["header"]]["targets"]==[loop["body"],loop["exit"]] and
       terms[loop["latch"]]["targets"]==[loop["header"]] and terms[loop["natural_tail"]]["targets"]==[loop["latch"]],
       "different exact checked counted loop/break/continuation")
    initial=producers[loop["initial_value"]]
    need(initial["op"]=="binary" and initial["token"]=="+" and initial["span"]=={"known":True,"go_start":geom["initSpan"][0],"go_end":geom["initSpan"][1]} and
       values[loop["initial_value"]]["type"]=="uint16" and len(initial["inputs"])==2,"different actual checked uint16 start+1")
    return {"complete_structured_physical_receipt":True,"source_statements":55,"guards":14,"logical_rows":10,"returns":10,"cuts":10,"live_errors":5}

verify_positive_custody_only=qualify_structured_block


def observe_actual_block(diagnostics,reject,selection,receipt,report,source):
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
    report["focus"]={"status":focus["status"],"complete":True,"bodies":1,"sites":26,"checked_direct_cuts":len(cuts),"canonical_opaque_equal_source_sites":1,"transitive_graph_complete":False}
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
    report["structural_ir"]=qualify_structured_block(local,cuts,opaque,decls)
    report["copied_positive_controls"]=copied_future_controls(local,cuts,opaque,decls)
    frag=local.get("fragment")
    need(frag is not None and frag.get("status") in ("fragment_rendered","refused"),"missing exact actual requested fragment result")
    report["fragment_status"]=frag["status"];report["fragment_failure"]=frag.get("failure")
    if frag["status"]!="fragment_rendered":
        need(not any(frag.get(k) for k in ("rust_fragment","rust_types","cut_trait_rust","cuts","runtime_assets")),"refused actual fragment retained unqualified code")
        return None
    return local,cuts,opaque,decls



# Held synthetic page checker, no native/actual fixture was run yet.
def check_builder_fixture(raw,keys,base,prefix,count):
    need(len(raw)==4096 and count==len(keys) and prefix==16+5*count and
         16+7*count<=base<=len(raw),"different actual native Builder fixture geometry")
    u16=lambda i:int.from_bytes(raw[i:i+2],"little")
    need(u16(14)==count,"different actual synthetic header count")
    off=[u16(16+2*i) for i in range(count)]
    pref=[u16(prefix+2*i) for i in range(count)]
    val=[u16(16+2*count+2*i) for i in range(count)]
    need(off[0]==base and all(base<=k<=len(raw) for k in off) and
         off==sorted(off) and val[0]>=16+7*count and val==list(range(base-count,base)) and
         raw[base-count:base]==b"v"*count and raw[16+4*count:prefix]==bytes(count),
         "different actual native synthetic layout")
    out=[]
    for i,(start,p) in enumerate(zip(off,pref)):
        end=off[i+1] if i+1<count else len(raw)
        prev=out[-1] if out else b""
        expected=bytes.fromhex(keys[i])
        common=0
        if i%16:
            while common<min(len(prev),len(expected)) and prev[common]==expected[common]:
                common+=1
        need(p==common and p<=len(prev),"different actual native restart/prefix encoding")
        v=prev[:p]+raw[start:end]
        need(v==expected and (not out or out[-1]<v),"different independently decoded native ordered keys")
        out.append(v)
    return {"source_key_count":count,"metadata_validated":True}



# Future executable source helper (held, not deployed): only actual fresh
# authored files under exact isolated original source checkout.
def create_authored(source, rel, raw, created):
    path=source/rel
    need(physical(path.parent,directory=True)==path.parent and not path.exists() and not path.is_symlink(),
         "different fresh exact authored probe path")
    with path.open("xb") as h:
        identity=os.fstat(h.fileno())
        created.append((path,raw,identity.st_dev,identity.st_ino,identity.st_uid))
        h.write(raw)
    need(physical(path).read_bytes()==raw,"different completed exact authored probe")
    return path

def remove_authored(created,owned_dirs):
    for path,raw,dev,ino,uid in reversed(created):
        need(not path.is_symlink() and physical(path)==path,"different exact authored cleanup path")
        st=path.stat()
        need((st.st_dev,st.st_ino,st.st_uid)==(dev,ino,uid) and uid==os.getuid() and raw.startswith(path.read_bytes()),
             "different exact owned authored bytes before cleanup")
        path.unlink()
    for path,dev,ino,uid in reversed(owned_dirs):
        need(not path.is_symlink() and physical(path,directory=True)==path,"different exact authored cleanup directory")
        st=path.stat()
        need((st.st_dev,st.st_ino,st.st_uid)==(dev,ino,uid) and uid==os.getuid(),"different owned probe directory")
        path.rmdir()
    # caller immediately checks exact original receipt and clean git status
    # before reporting source/IR or runtime success.



# Future actual fixture driver: private bytes only; no public row/hash.
def exact_native_observations(raw,fixture_plan,case_plan,write_fixture):
    need(raw.isascii() and b"\r" not in raw and raw.endswith(b"\n") and b"\0" not in raw,
         "different exact owner-only native synthetic stream shape")
    rows=raw.decode("ascii").split("\n")[:-1]
    need(len(rows)==len(fixture_plan)+len(case_plan),"different exact native fixture/observation row census")
    fixtures={}
    fixture_output=[]
    for line in rows[:len(fixture_plan)]:
        p=line.split(" ")
        need(len(p)==6 and p[0]=="F" and p[1] in fixture_plan and p[1] not in fixtures,"different actual Builder fixture row")
        name=p[1];base,prefix,count=map(int,p[2:5]);data=bytes.fromhex(p[5])
        need(data.hex()==p[5],"noncanonical private fixture bytes")
        check_builder_fixture(data,fixture_plan[name],base,prefix,count)
        fixtures[name]=True;fixture_output.append(line)
    need(set(fixtures)==set(fixture_plan),"different actual complete independent fixture decode")
    expected=[]
    for actual,case in zip(rows[len(fixture_plan):],case_plan):
        d=case["expectedDescriptor"]
        row="R %s %d %s %d true %d %d"%(case["name"],case["index"],str(case["found"]).lower(),int(case["status"]=="corrupt"),d["len"],d["cap"])
        need(actual==row,"different actual native vs independent synthetic ordered-key oracle")
        expected.append(row)
    write_fixture(("\n".join(fixture_output)+"\n").encode("ascii"))
    return expected

def exact_rust_observations(raw,expected,case_plan):
    need(raw.isascii() and b"\r" not in raw and raw.endswith(b"\n") and b"\0" not in raw,
         "different exact owner-only generated Rust synthetic stream shape")
    rows=raw.decode("ascii").split("\n")[:-1]
    need(len(rows)==len(expected)==len(case_plan),"different actual Rust synthetic row census")
    for actual,wanted,case in zip(rows,expected,case_plan):
        c=case["expectedRootCutCounts"]
        # bytes.Equal is an inlined canonical stock operation, not an
        # instrumented manual cut. Only observable direct generated/fallback
        # cut counters are compared here, not hypothetical stock call counts.
        keys=("get16","compare","BE64","compose","fallback","live_err","compose_be16","compose_be32","compose_be64")
        row=wanted+" "+" ".join(str(c[k]) for k in keys)
        need(actual==row,"different actual Go/Rust exact row or generated root/nested cut ledger")
    return {"native_rows":len(expected),"rust_rows":len(rows),"per_row_cut_ledger":True,"descriptor_values_and_visible_bytes_unchanged":True}



def verify_block_dispatch(raw,local,fragment,cuts_by_symbol,error_names,node_rust):
    need(raw.isascii() and all(x==10 or 32<=x<=126 for x in raw),"non-ASCII/control actual generated public source")
    lines=[x.strip(" ") for x in raw.decode("ascii").split("\n") if x.strip(" ")]
    values={x["id"]:x for x in local["value_rows"]};places={x["id"]:x for x in local["place_rows"]}
    terms={x["block"]:x for x in local["terminator_rows"]}
    blocks={k:[] for k in terms}
    for x in local["instruction_rows"]:blocks[x["block"]].append(x)
    method=next(x for x in cuts_by_symbol.values() if x.get("receiver"))
    call_ty="crate::go_callable::Func<("+", ".join(x["rust_type"] for x in method["params"])+"), ("+", ".join(x["rust_type"] for x in method["results"])+")>"
    method_values={r["method_value"] for r in local["calls"] if r.get("method_value")}
    errtype="crate::go_interface::InterfaceValue";byte="crate::go_memory::Slice<u8>"
    def typ(x):
        t=x.replace("[]byte","[]uint8").replace("untyped ","")
        if t.startswith("func("):return call_ty
        return {"int":"i64","uint16":"u16","uint64":"u64","uint32":"u32","uint8":"u8","bool":"bool","[]uint8":byte,
                "error":errtype,"*treedb.dev/internal/node.Node":"crate::go_memory::Ptr<crate::go_memory_types::"+node_rust+">"}[t]
    def val(i):return "t_"+str(i)
    def clones(items):return ", ".join(val(v)+".clone()" for v in items)
    def slot(p):
        x=places[p]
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
    stock=local["canonical_bytes_equal_calls"][0]
    stock_site=(stock["block"],stock["instruction"])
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
        if k=="method_ref":
            cut=cuts_by_symbol[op["symbol"]]
            need(cut==method and v[0] in method_values and len(i)==1,"different exact original bound fallback renderer site")
            args=["_g_arg_"+str(j) for j in range(len(cut["params"]))]
            pat="("+", ".join(args)+"): ("+", ".join(p["rust_type"] for p in cut["params"])+")"
            expr="{ let _g_receiver = "+val(i[0])+".clone(); crate::go_callable::Func::new(move |"+pat+"| Cut::"+cut["rust_name"]+"(_g_receiver.clone(), "+", ".join(args)+")) }"
            return single(op,expr)
        if k=="call":
            if site==stock_site:
                a,b=map(val,i)
                expr="{ let __rg_a = ("+a+").clone(); let __rg_b = ("+b+").clone(); let __rg_na = __rg_a.len(); let __rg_nb = __rg_b.len(); if __rg_na != __rg_nb { false } else { let mut __rg_eq = true; for __rg_i in 0..__rg_na { if __rg_a.get(__rg_i) != __rg_b.get(__rg_i) { __rg_eq = false; break; } } __rg_eq } }"
                return single(op,expr)
            row=call_rows[site];cut=cuts_by_symbol[row["symbol"]]
            if not cut.get("receiver"):return single(op,"Cut::"+cut["rust_name"]+"("+clones(i)+")")
            need(cut==method and len(v)==3 and op["callee"]==row["method_value"],"different exact fallback expanded tuple renderer")
            names=["_g_call_result_"+str(j) for j in range(3)]
            return ["{ let ("+", ".join(names)+") = "+val(op["callee"])+".call_or(("+clones(i)+"), crate::go_callable::nil_call);"]+[val(x)+" = "+name+";" for x,name in zip(v,names)]+["}"]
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
        if t==call_ty:return "crate::go_callable::Func::default()"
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



def qualify_block_fragment(local,cuts,decls,source,baseline_types,report):
    frag=local["fragment"];e="crate::go_interface::InterfaceValue";b="crate::go_memory::Slice<u8>"
    need(frag["schema"]=="go2rust-focused-root-cut-rust-fragment/v1" and frag["root"]==ORIGINAL_ID and frag["status"]=="fragment_rendered" and
         not frag.get("failure") and frag["checked_structured_counted_tuple"]==local["checked_structured_counted_tuple"] and
         frag["full_root_control"] is True and frag["full_go_layout"] is False and frag["error_nilness_only"] is False and
         frag["application_authority"] is False and frag["cut_implementation_authority"] is False and frag["explicit_unsupported_panic_edges"]==0 and
         not frag.get("writes") and not frag.get("named_error_result") and not frag.get("caller_state") and not frag.get("readonly_metadata_abi") and
         not frag.get("checked_iteration") and not frag.get("checked_counted_tuple") and not frag.get("checked_compound_boolean"),
         "different exact isolated structured actual fragment authority")
    need(re.fullmatch(r"s_\d+_g_searchLeafColumnarPrefixV2BlockWithMeta",frag["rust_symbol"]) is not None,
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
    expected_params=[("[]byte",b),("uint16","u16"),("int","i64"),("int","i64"),("uint16","u16"),("uint16","u16"),("[]byte",b)]
    result=[("uint16","u16"),("bool","bool"),("error",e)]
    need(abi([frag["receiver"]])==[("*treedb.dev/internal/node.Node",ptr)] and abi(frag["params"])==expected_params and abi(frag["results"])==result,
         "different exact original selected-block root typed ABI")
    want_cuts={
      "getUint16At":([("[]byte",b),("int","i64")],[("uint16","u16")],5),
      "compareLeafKey":([("[]byte",b),("[]byte",b)],[("int","i64")],1),
      "getUint64BEAt":([("[]byte",b),("int","i64")],[("uint64","u64")],2),
      "composePrefixVirtualKeyU64At":([("uint64","u64"),("[]byte",b),("int","i64"),("int","i64")],[("uint64","u64")],1),
      "searchLeafColumnarPrefixV2BlockGeneric":(expected_params[:-1]+[("int","i64"),("[]byte",b),("int","i64"),("[]byte",b)],result,1)}
    # Fallback ABI has its extra restartDir/restartKey/restartEnd and target
    # after the same first six arguments, and exact selected receiver.
    got={};symbol_map={};expected_trait="pub trait RootCuts: 'static {\n"
    by_name={}
    for r in sorted(frag["cuts"],key=lambda x:x["symbol"]):
        decl=r["declaration"];name=decl["function"];key=decl["id"];symbol=r["symbol"]
        need(name in want_cuts and name not in got and key in decls and decl==decls[key] and symbol not in symbol_map and
             r["rust_name"]=="cut_"+str(symbol) and r["needs_independent_implementation"] is True,
             "different exact original typed cut identity")
        params,rets,n=want_cuts[name];method=name.endswith("BlockGeneric")
        if method:need(abi([r["receiver"]])==[("*treedb.dev/internal/node.Node",ptr)],"different actual canonical fallback receiver ABI")
        else:need(not r.get("receiver"),"different receiverless cut ABI")
        physical_calls=[x for x in local["calls"] if x["site"]["target"]==key]
        need(len(physical_calls)==n==r["calls"] and all((x["symbol"],x["instance"])==(symbol,r["instance"]) for x in physical_calls) and
             abi(r["params"])==params and abi(r["results"])==rets,"different exact checked direct cut ABI")
        args=(["receiver: "+ptr] if method else [])+["arg_"+str(j)+": "+x[1] for j,x in enumerate(params)]
        ret=rets[0][1] if len(rets)==1 else "("+", ".join(x[1] for x in rets)+")"
        expected_trait+="    fn "+r["rust_name"]+"("+", ".join(args)+") -> "+ret+";\n"
        got[name]=r["rust_name"];symbol_map[symbol]=r;by_name[name]=r
    need(set(got)==set(want_cuts) and len(frag["cuts"])==5,"different exact five distinct direct cut declarations")
    errors=frag["error_read_cuts"];need(len(errors)==1,"different exact canonical live error seam")
    error=errors[0];sym=error["symbol"];name=error["rust_name"]
    physical_errors=local["same_owner_error_reads"]
    need(len(physical_errors)==error["calls"]==5 and all(x["symbol"]==sym and x["declaration"]==error["declaration"] for x in physical_errors) and
         name=="read_error_"+str(sym) and abi([error["result"]])==[("error",e)] and error["needs_independent_implementation"] is True,
         "different exact five canonical same-owner live error read call ABI")
    expected_trait+="    fn "+name+"() -> "+e+";\n}\n"
    need(trait==expected_trait.encode("ascii"),"different exact complete ordinary generated explicit cut trait")
    report["dispatcher"]=verify_block_dispatch(raw,local,frag,symbol_map,{sym:name},node_rust)
    fields={f["go_name"]:f["rust_name"] for f in node["fields"]}
    out={"NODE":node_rust,"ROOT":frag["rust_symbol"],"ERROR_CUT":name,"GET16_CUT":got["getUint16At"],
         "COMPARE_CUT":got["compareLeafKey"],"BE64_CUT":got["getUint64BEAt"],"COMPOSE_CUT":got["composePrefixVirtualKeyU64At"],
         "FALLBACK_CUT":got["searchLeafColumnarPrefixV2BlockGeneric"]}
    for k,v in {"DATA":"data","COUNT":"count","PTYPE":"ptype","META_VALID":"leafColPrefixMetaValid","META_COUNT":"leafColPrefixMetaCount",
                "VAL_DIR":"leafColPrefixValDirStart","FLAGS_START":"leafColPrefixFlagsStart","PREFIX_START":"leafColPrefixPrefixStart",
                "REV_START":"leafColPrefixRevisionStart","HEADER_END":"leafColPrefixHeaderEnd","KEY_BASE":"leafColPrefixKeysBlobBase"}.items():out[k]=fields[v]
    return {"root.rs":raw,"go_memory_types.rs":types,"go_root_cut_abi.rs":trait},out,frag["runtime_assets"]



PUBLIC_DIR=Path("evidence/treedb-original-node-compose-executable-2026-12-28")
DURABLE_LOWER_COMMIT="2cbb08b1af47f1b7b563450771b6f93d9f9568db"
COMPOSE_PUBLIC_RECEIPT_SHA="3d958276e326b8893cadc1828c9dfc1092a93e5fc5109f8b54f5292df9103564"
COMPOSE_PINS={"root.rs":(9306,"03930c607006e6f6379f9a4a7d8f650b62716268a757434dfe94fbb9a117cf80"),
"go_root_observation_abi.rs":(326,"57bbf6a6a78b91cb0d90a83af76995a13afb885874b4ad93a86977e8db7850a2"),
"be16.rs":(1715,"7f50485d208cb8203e4d6868f95ddd89206394f35f84ba189669f01b7be2752f"),
"be32.rs":(3017,"36e151a5e7f52a05afccdc455dba27a9d49485588e86a48a55eaabad569d4adb"),
"be64.rs":(5621,"c8612c049db62fb912dcdf3d731406c489cdd797de21ad4455e72b7d0cfc52af")}
RUNTIME_PINS={
"go_memory.rs":(29410,"5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523"),
"go_callable.rs":(4908,"c762a4579af4355b5392d1b4ba2e1aa5988bc5bfdd454cc69955a17d41544a90"),
"go_interface.rs":(21738,"eff8c93f03585f9ab54bbb17414e7659bb4145c8df1ea8c3514c06166db5639a"),
"go_interface_std.rs":(27581,"8539d18acc30ee3c24755a7226fb1a6b1487a903f87783f80df5ec790c75e3e5"),
"go_fmt_scalar.rs":(77657,"4062d482d4a9953328e8ea13237871a3b87ceb3bddfc32afe29a3c3a258a897c")}
LOWER_PATHS={
"leaf_compare_root.rs":("evidence/treedb-original-lower-leaf-search-composed/leaf_compare_root.rs","66cdffd18dfe54419d26671690f1d08a9e193b11",36028,"ba46129af92c64b0ce4837a2cbb118677a81922a58bb9b3e5573763ffda610a1"),
"leaf_compare_types.rs":("evidence/treedb-original-lower-leaf-search-composed/leaf_compare_types.rs","5a28701506e477b8e910b9d7e897413d03595617",82,"58a6544b8fe85733bf83a2e4f411eb59bc356ebf6443a0623b84217061c0025d"),
"node_get16_root.rs":("evidence/treedb-original-lower-leaf-search-composed-get16/node_get16_root.rs","ce66abda3ffb027ea9d9ab94857c4f37fd67eb48",1713,"33e8cf0647f7b51c460d2a8da188ab42ef0acf347bb650aed4d2419643dd080f")}
LOWER_TYPES=("evidence/treedb-original-lower-leaf-search-composed/go_memory_types.rs",1717,"0c8f326754568eff741a602bd0741645a597afa5799da2df7c86758edefb9ba9")
RUNTIME_DONOR=Path("docs/evidence/treedb-valuelog-writer-summary-trailer-2026-12-28")
def check_blob(root,path,size,digest,known_blob=None):
    p=physical(root/path)
    need(p==root/path and p.is_relative_to(root),"different authenticated physical public source asset")
    data=p.read_bytes()
    blob=common.git_blob(data);recorded=git(root,"rev-parse","HEAD:"+str(path)).strip().decode()
    need(len(data)==size and sha(data)==digest and blob==recorded and (known_blob is None or blob==known_blob),
         "different authenticated immutable public asset bytes")
    return data
def retained_public(candidate,lower):
    need(git(lower,"rev-parse","HEAD").strip().decode()==DURABLE_LOWER_COMMIT and git(lower,"rev-parse","HEAD^{tree}").strip().decode()=="2e533fd0688d78b54ab2cbd0b7d06beb44fafcf0" and git(lower,"status","--porcelain=v1","--untracked-files=all")==b"",
         "different immutable prior lower public source checkout")
    receipt_raw=check_blob(candidate,PUBLIC_DIR/"PROVENANCE.json",3558,COMPOSE_PUBLIC_RECEIPT_SHA,"ef7b3c06707896d10d13da6d3d671de7c6d87a76")
    receipt=json.loads(receipt_raw)
    need(receipt["schema"]=="rg-retained-original-node-compose-public-provenance/v1" and receipt["historical"]["head"]=="3d2d38ba06e41aa9db380d571809d9d3d1b1c1d0" and
         receipt["historical"]["native_rows"]==receipt["historical"]["rust_rows_each"]==49 and receipt["historical"]["rust_modes"]==["debug","release"] and
         receipt["historical"]["native_matches_independent_oracle"] and receipt["historical"]["rust_per_observation_cut_trace_verified"] and
         receipt["historical"]["new_be_spare_cap_catch_only_rows"]==3 and receipt["historical"]["prior_be_rows_replayed"]==0 and
         receipt["historical"]["private_raw_exported"] is False and receipt["normal"]["roots_passed"]==1274 and receipt["normal"]["roots_skipped"]==0,
         "different exact retained historical public dependency provenance")
    for name,(n,h) in {**COMPOSE_PINS,"go_memory.rs":RUNTIME_PINS["go_memory.rs"]}.items():
        need(receipt["public_sources"][name]=={"bytes":n,"sha256":h},"different exact retained public dependency pin")
    assets={("compose_root.rs" if k=="root.rs" else k):check_blob(candidate,PUBLIC_DIR/k,*v) for k,v in COMPOSE_PINS.items()}
    for name,(path,blob,n,h) in LOWER_PATHS.items():assets[name]=check_blob(lower,Path(path),n,h,blob)
    baseline=check_blob(lower,Path(LOWER_TYPES[0]),LOWER_TYPES[1],LOWER_TYPES[2])
    return assets,baseline
def actual_caller_runtime(compiler_source,fragment):
    declared={x["path"]:x["sha256"] for x in fragment["runtime_assets"]}
    rows=fragment["caller_runtime_sources"];raw={x["path"]:x for x in rows}
    need(len(raw)==len(rows)==len(declared)==len(fragment["runtime_assets"]) and set(raw)==set(declared) and
         set(RUNTIME_PINS).issubset(raw) and set(raw)-set(RUNTIME_PINS)<={"typed_ir_runtime.rs"},
         "different actual generated private caller runtime asset roster")
    assets={}
    for name,(n,h) in RUNTIME_PINS.items():
        s=check_blob(compiler_source,RUNTIME_DONOR/name,n,h)
        need(raw[name]["sha256"]==declared[name]==h and raw[name]["source"].encode()==s,
             "different actual emitted runtime versus authenticated prior exact runtime donor")
        assets[name]=s
    if "typed_ir_runtime.rs" in raw:
        source=physical(compiler_source/"internal/compiler/typed_ir_rust.go").read_bytes()
        chunks=re.findall(rb"const typedIRRustRuntime = \x60([^\x60]*)\x60",source)
        need(len(chunks)==1 and chunks[0]==raw["typed_ir_runtime.rs"]["source"].encode() and
             sha(chunks[0])==raw["typed_ir_runtime.rs"]["sha256"]==declared["typed_ir_runtime.rs"],
             "different exact optional ordinary emitted runtime")
        assets["typed_ir_runtime.rs"]=chunks[0]
    return assets
def own_dir(path,owned_dirs):
    need(path.parent.resolve(strict=True)==path.parent and not path.exists() and not path.is_symlink(),"different exact fresh owned probe directory")
    path.mkdir(mode=0o700);st=path.stat();owned_dirs.append((path,st.st_dev,st.st_ino,st.st_uid))
    need(st.st_uid==os.getuid() and st.st_mode&0o777==0o700,"different owner-only authored directory")
def native_block_once(source,receipt,selection,private,go,env,report):
    full_custody(source,receipt)
    extra={"internal/node/rg_block_meta_native_probe.go":NATIVE_OBSERVER.encode(),
           "cmd/rg-original-block-meta-native-witness/main.go":b'package main\nimport ("os";"treedb.dev/internal/node")\nfunc main(){if err:=node.DotBlockWithMetaProbe(os.Stdout);err!=nil{panic("private native probe output")}}\n'}
    created=[];dirs=[];fixture=private/"synthetic-native-builder-pages.txt";expected=None
    try:
        own_dir((source/"cmd/rg-original-block-meta-native-witness"),dirs)
        for path,data in extra.items():create_authored(source,path,data,created)
        BE.native_source_custody(source,receipt,selection,extra)
        binary=private/"native-selected-block"
        built=call([go,"build","-mod=readonly","-trimpath","-buildvcs=false","-o",binary,"./cmd/rg-original-block-meta-native-witness"],source,env,900)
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
    expected_paths={"root.rs","go_memory_types.rs","go_root_cut_abi.rs","go_root_observation_abi.rs","leaf_compare_root.rs","leaf_compare_types.rs","node_get16_root.rs","compose_root.rs","be16.rs","be32.rs","be64.rs","main.rs",*RUNTIME_PINS}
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
        same_src();crate="original_node_block_meta_"+mode;binary=build/crate;dep=build/(crate+".d");report["process_stage"]="rust-"+mode+"-build"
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



def safe_status(value,compiler_source):
    if not isinstance(value,str):return None
    # Fixed literals only from exact authored driver or authenticated
    # ordinary compiler sources; unknown details never cross boundary.
    known=set(BE.SAFE_REASONS)
    tree=ast.parse(Path(__file__).resolve(strict=True).read_bytes())
    for n in ast.walk(tree):
        if isinstance(n,ast.Call) and isinstance(n.func,ast.Name):
            j=1 if n.func.id=="need" else 0
            if n.func.id in ("need","ProbeError") and len(n.args)>j and isinstance(n.args[j],ast.Constant) and isinstance(n.args[j].value,str):
                known.add(n.args[j].value)
    prefixes=("focused root-cut method source: ","focused root-cut method physical IR: ","unproved checked structured counted tuple source: ",
              "unproved checked structured counted tuple frame: ","unproved private structured counted tuple fragment: ",
              "unproved private root-cut Rust fragment: ","unproved checked boolean guard: ","unproved checked root loop: ",
              "unproved canonical bytes.Equal source: ","unproved canonical bytes.Equal physical: ")
    files=("typed_ir_diagnostic_archive_root_cut_ir.go","typed_ir_diagnostic_archive_root_cut_loops.go","typed_ir_diagnostic_archive_root_cut_boolean.go",
           "typed_ir_diagnostic_archive_root_cut_bytes_equal.go","typed_ir_diagnostic_archive_root_cut_structured.go",
           "typed_ir_focused_root_cut_fragment.go","typed_ir_focused_root_cut_structured.go")
    try:
        authenticated=(git(compiler_source,"rev-parse","HEAD").strip().decode()==COMPILER_COMMIT and
            git(compiler_source,"rev-parse","HEAD^{tree}").strip().decode()==COMPILER_TREE and
            git(compiler_source,"status","--porcelain=v1","--untracked-files=all")==b"")
    except (ProbeError,OSError,ValueError,UnicodeError):
        authenticated=False
    if authenticated:
        for name in files:
            path=compiler_source/"internal/compiler"/name
            try:
                if path.is_file() and not path.is_symlink():
                    data=physical(path).read_bytes()
                    want=git(compiler_source,"rev-parse","HEAD:internal/compiler/"+name).strip().decode()
                    if common.git_blob(data)==want:
                        known.update(re.findall(r'fail\("([A-Za-z0-9 .:;/_+()=\-]+)"\)',data.decode("utf-8")))
            except (ProbeError,OSError,ValueError,UnicodeError):
                continue
    # Only a small bounded exact prefix chain is accepted. No dynamic
    # path, raw compiler output, or observation bytes enter public JSON.
    original=value
    for _ in range(4):
        if value in known and len(original)<=450:return original
        prefix=next((p for p in prefixes if value.startswith(p)),None)
        if prefix is None:break
        value=value[len(prefix):]
    return BE.safe_reason(original)
def verify_root_unavailable_contradiction(diagnostics,reject,selection,receipt,source):
    typed,_=bounded_json(diagnostics,extent_report={})
    focus=typed["archive_source_admission"]["diagnostic_checked_source"]["focused_source_calls"]
    focus["status"]="root_unavailable";focus["failure"]="exact checked focus declaration not found"
    focus["complete_root_cut_census"]=False;focus["bodies"]=[];focus["sites"]=[]
    focus.pop("cut_declarations",None);focus.pop("root_cut_local_ir",None)
    path=diagnostics.parent/"copied-contradictory-eligible-root.json"
    exclusive(path,json.dumps(typed,sort_keys=True,separators=(",",":")).encode())
    try:
        try:observe_actual_block(path,reject,selection,receipt,{},source)
        except ProbeError as err:
            need(str(err)=="eligible exact checked root contradicts root_unavailable","different exact copied eligible-root contradiction discriminator")
        else:raise ProbeError("accepted contradictory copied eligible original root availability")
    finally:path.unlink()
    return True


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
    report={"schema":"rg-original-node-block-with-meta-executable/v1","outcome":"incomplete","original_commit":ORIGINAL_COMMIT,
        "compiler_source_commit":COMPILER_COMMIT,"compiler_source_tree":COMPILER_TREE,"compiler_source_authenticated":False,
        "compiler_build_from_exact_source":False,"compiler_observed_binary_sha256":None,
        "retained_compose_public_receipt_sha256":COMPOSE_PUBLIC_RECEIPT_SHA,"retained_compose_head":"3d2d38ba06e41aa9db380d571809d9d3d1b1c1d0",
        "retained_compose_rows_replayed":0,"prior_be_rows_replayed":0,"native_original_attempted":False,"native_original_executed":False,
        "native_matches_oracle":False,"rust_modes_attempted":[],"rust_modes_process_completed":[],"rust_modes_executed":[],"rust_linked_sources_per_mode":{},
        "synthetic_original_builder_only":True,"database_opened":False,"historical_workload_replayed":False,"private_raw_exported":False,
        "private_work_removed":False,"panic_identity_authority":False,"whole_node_or_application_authority":False,
        "fallback_handwritten_bounded_oracle":True,"inlined_equal_runtime_count_claimed":False,"process_stage":"setup"}
    setup_report={};created=[];owned_dirs=[];receipt=None;assets={};new_assets={};success=False;env=None
    def compiler_source_custody():
        need(git(compiler_source,"rev-parse","HEAD").strip().decode()==COMPILER_COMMIT and
            git(compiler_source,"rev-parse","HEAD^{tree}").strip().decode()==COMPILER_TREE and
            git(compiler_source,"status","--porcelain=v1","--untracked-files=all")==b"","different exact qualified compiler source checkout")
        report["compiler_source_authenticated"]=True
    try:
        compiler_source_custody()
        retained,baseline_types=retained_public(candidate,lower)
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
        new_assets,substitutions,expected_runtime=qualify_block_fragment(local,cuts,decls,source,baseline_types,report)
        runtime=actual_caller_runtime(compiler_source,local["fragment"])
        assets={**retained,**new_assets,**runtime}
        need(len(assets)==len(retained)+len(new_assets)+len(runtime),"different isolated actual generated module namespace")
        # Verify a rehashed public source overwrite in the actual copied
        # dispatcher locally, without running any copied generated code.
        raw=new_assets["root.rs"];changed=raw.replace(b"pc = ",b"pc = 999999; pc = ",1)
        need(changed!=raw,"missing actual generated dispatcher copied control site")
        # Actual ABI/dispatcher proof re-run on rehashed copy; unchanged
        # local source/IR remains the authority, not the altered digest.
        copied=json.loads(json.dumps(local));copied["fragment"]["rust_fragment"]=changed.decode("ascii");copied["fragment"]["rust_sha256"]=sha(changed)
        try:qualify_block_fragment(copied,cuts,decls,source,baseline_types,{})
        except ProbeError as err:need(str(err) in ("different exact ordinary dispatcher entry","different complete independently reconstructed selected-block ordinary dispatcher"),"different copied generated dispatcher refusal reason")
        else:raise ProbeError("accepted copied rehashed extra selected-block execution")
        report["copied_generated_dispatcher_refused"]=True
        nbsp=raw.replace(b"match pc {",b"\xc2\xa0match pc {",1)
        need(nbsp!=raw,"missing actual generated public non-ASCII copied site")
        copied=json.loads(json.dumps(local));copied["fragment"]["rust_fragment"]=nbsp.decode("utf-8");copied["fragment"]["rust_sha256"]=sha(nbsp)
        try:qualify_block_fragment(copied,cuts,decls,source,baseline_types,{})
        except ProbeError as err:need(str(err)=="different exact generated public source bytes/digests","different exact copied public non-ASCII refusal")
        else:raise ProbeError("accepted copied rehashed non-ASCII source")
        report["copied_rehashed_nonascii_refused"]=True
        report["process_stage"]="native-authentic-builder-matrix"
        fixture,expected=native_block_once(source,receipt,selection,out,go,env,report)
        rust_block_modes(out,rustc,assets,substitutions,fixture,expected,report)
        need(report["native_matches_oracle"] and report["native_rows"]==22 and report["rust_modes_executed"]==["debug","release"] and
             report["rust_rows_each"]==22 and report["rust_cut_trace_per_observation_verified"],"incomplete actual original selected-block parity")
        full_custody(source,receipt);compiler_custody()
        need(verify_selected_local_tree(source,selection["local_source_pins"])==local_tree and retained_public(candidate,lower)==(retained,baseline_types),
             "changed actual original source or authenticated retained public assets")
        report["public_new_sources"]={key:{"bytes":len(raw),"sha256":sha(raw)} for key,raw in sorted(new_assets.items())}
        report["synthetic_matrix"]={"rows":22,"legal":17,"canonical_corrupt":5,"wide_suffixes_8_through_1":True,"nested_be16":4,"nested_be32":4,"nested_be64":1,
                                    "fresh_native_builder_fixtures":4,"original_native_vs_independent_sorted_key_oracle":True}
        report["outcome"]="original_node_block_with_meta_generated_dependency_native_debug_release_parity";report["process_stage"]="complete";success=True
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
            shutil.rmtree(out);report["private_work_removed"]=not out.exists();need(report["private_work_removed"],"private generated execution cleanup failed")
            if success:
                for name,raw in new_assets.items():exclusive(public/name,raw)
        except Exception as error:
            report["outcome"]="cleanup_or_retention_failure";report["failure_type"]=type(error).__name__;report["failure_reason"]=safe_status(str(error),compiler_source);success=False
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
if __name__=="__main__":sys.exit(main())
