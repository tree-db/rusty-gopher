#!/usr/bin/env python3
"""Private source-only assembler for explicit default-layout heap root + prior generated leaf reader.
No generation, native run, Cargo, network or proof of integrated runtime occurs here.
"""
import argparse,importlib.util,json,re,sys
from pathlib import Path

BASE="scripts/verify/qualify-treedb-original-generated-keyflags.py"
BASE_SHA="9e1cda07de98910dd22c39952f8612e6b5d1eaf032531b31dce51e27d97a2114"
DIR="testdata/typed_ir/treedb_readonly_generated_root_long"
EXT_SHA="1bf6b0c0cc2d17d292bddd7d822abaf2158afca4a89b931944519a8f458b66e8"
ROOT_BRIDGE_SHA="bc0062e73cd4e5c999e7defe392dae4abb4ded4da736aa4eb72b6af07db192eb"
ROOT_READ_SHA="b258128b8547fb6feb8ae2711bfc6a4deb51913d496b1ad97028b37f17bc0c1e"
DRIVER_SHA="fa4b7f987a16e5eb01b2e2386c4840e5083c2fc26eeeebd51bd86d2cb0644df5"
PROFILE_SHA="f58518d4f11c8faade3aeb6788e9462f19a6c48799ca4206756e9efb924472c6"
PACKAGE="treedb-readonly-generated-root-long"
PINS={
  "go.mod": "9ffc0dca4dbff083c4b1f29c8aa65a275ea2176efa868138ff9a7613ac1f2cf2",
  "engine/page/page.go": "920204f9a331bd39db78a3d257cfd9b2b4f85f51eafe45ed2ac21e7278ac9dff",
  "internal/node/node.go": "38c41690394708d3940676d0b6bed7658e1bb06eeb9d17e7f7d9f1410f93e737",
  "internal/node/internal.go": "d9839a8251ea856635f93f15fa53838924a7fc32850f3b63764df3f23d311de0",
  "internal/node/leaf.go": "347506c0f13572e8378a897dbee8c6c4e703c52ec00c108f3e7d32a32af117ce",
  "main.go": "2baf0ff8a6b6890407a4907de400e72f58f34c764f51e9f3da92a1278966487c",
  "internal/node/leaf_prefix_v2.go": "c23f1ac75921a51ca9c9adee5ef2e62b785e699ba54f4f3c9eb693177c5a81d3",
  "internal/node/leaf_columnar.go": "fe86ffaa72f474af60f74267e86a55e31c88d22d671d3ed36924e0d3348ee5c7",
  "internal/node/leaf_valueptr.go": "98f2c11c12cfd386409e02d5308cd7dddfa27a827a53f173175595ff2de3910f",
  "internal/node/value_bridge.go": "338cacc7e530fb9b2dda5935a38c60e282ea0dfffe1a03e2f8e0108a6b2142d1",
  "internal/node/builder.go": "0256b6783ea7eb027fc04c99eb9836c46cf35a72a34bb8408759bae0a256a49b",
  "internal/node/search_bridge.go": "fd8897700c43f2d575446acf73abd0f25aa276f50ab49ec924ceb6188b3b1823",
  "internal/node/internal_prefix.go": "7762e7d89c9b0a806fa02930d2948f697f89f798aa5274dd8aad329d8496786a",
  "engine/page/child_ref.go": "7dfdc51c569213a6fe2334dec56097077cc52347bbac39451286f39a298d02e2",
  "engine/page/value_ptr_flags.go": "cc54e83e652c842ec4b084b4a4da56b1a8de241a71f23b8b38cfc01b05b3e205",
  "engine/page/value_log.go": "d947904e44d8fbf4031448e820c05901a2b27bbf11215061211897a1c5a0f4e9",
  "internal/node/root_bridge.go": "fd09d0e7d2b0f64577ca14b36ebfdba45ef571cad24c7f43163c74ae365dde27"
}

def req(x,why):
    if not x:raise ValueError(why)
def load_base(repo):
    # The prior exact ordinary reader source-only qualifier is unchanged.
    # Import only its checked read/ABI/derivation helpers with -B.
    import hashlib,stat
    p=repo/BASE
    req(p.resolve(strict=True)==p and stat.S_ISREG(p.lstat().st_mode) and hashlib.sha256(p.read_bytes()).hexdigest()==BASE_SHA,"different prior qualified ordinary reader assembler")
    sys.dont_write_bytecode=True
    spec=importlib.util.spec_from_file_location("qualified_prior_reader_source",p)
    mod=importlib.util.module_from_spec(spec);spec.loader.exec_module(mod)
    req(hashlib.sha256(p.read_bytes()).hexdigest()==BASE_SHA,"changed prior assembler")
    return mod
def source_map(base,repo):
    s=base.source_map(repo)
    req({k:base.sha(v) for k,v in s.items()}==base.SOURCE_PINS,"different old exact qualified ordinary restart source")
    e=json.loads(base.checked(repo,DIR+"/root-source.json",EXT_SHA))
    req(e["schema"]=="treedb-original-generated-root-extension/v2" and e["original"]=="2981ed978647a4c197912596e2581eec663cd9fd"
        and e["original_tree"]=="71db458e2a0bdf346cfcc62423a7fa4d40a7d608"
        and e["original_blobs"]=={"internal_prefix":"2616c0bb4cf48f4638a657f0d2219faf375b9a5c","node":"19d2e66ed14bf807759a152419c17c4abf7fd0e1","child_ref":"b67896ef0819271935013d5bd0bf0ca0c1935eeb","value_ptr_flags":"b0ae9af515fd01ba4c42b30161f87af6f26c7f83","value_log":"ab4b274c28c386ede931f045b0a6dafb9d8bd70c"} and e["native_builder_page_sha256"]=="4de81f5fb22bc98ccd43dea420c521c70999790a9469d75a01a5c44af3ae7a31",
        "different exact original root declaration provenance")
    old=dict(s)
    node=e["node_append"].encode();main=e["main_append"].encode()
    req(node.startswith(b"\nfunc (n *Node) internalLeafLogRefs()") and main.startswith(b"\nfunc internalRootProbe()"),"different exact root appendix")
    s["internal/node/node.go"]+=node
    s["main.go"]=base.once(s["main.go"],b";searchBridgeSmallProbe()}",b";searchBridgeSmallProbe();internalRootProbe()}")+main
    req(s["internal/node/node.go"][:-len(node)]==old["internal/node/node.go"]
        and base.once(s["main.go"][:-len(main)],b";searchBridgeSmallProbe();internalRootProbe()}",b";searchBridgeSmallProbe()}")==old["main.go"],"noninvertible exact root source append")
    req(set(e["files"])==set(PINS)-set(old),"different five added original root source files")
    for k,v in e["files"].items():
        req(k not in s,"root extension overwrote old source");s[k]=v.encode()
    req({k:base.sha(v) for k,v in s.items()}==PINS and len(s)==17,"different authenticated actual source union")
    return s
def prepare(base,repo,out,receipt):
    s=source_map(base,repo);base.fresh(out)
    for k,v in s.items():base.write(out/k,v)
    base.write(receipt,(json.dumps({"schema":"root-long-explicit-default-source/v1","selected_source":base.snapshot(out),"runtime_qualified":False,"append_profile":"go1.26.3-linux-amd64-v1-heap"},sort_keys=True,indent=2)+"\n").encode())

def exact_root_abi(base,generated,root,abi):
    b=base.raw(generated/"src/go/internal/node/root_bridge.rs");types=base.raw(generated/"src/go_memory_types.rs")
    req(abi["record"]==b"Record_8" and abi["new"]==b"crate::ir_pkg_3_g_node::s_21_g_NewNode" and abi["packed_record"]==b"Record_27","different actual generated Node/ValuePtr")
    get,receiver,child=base.unique(re.findall(rb"^pub fn (s_[0-9]+_g_ObserveInternalRootEntry)\(mut "+base.IDENT+rb": crate::go_memory::Ptr<crate::go_memory_types::("+base.RECORD+rb")>, mut "+base.IDENT+rb": u16\) -> \(crate::go_memory::Slice<u8>, crate::go_memory_types::("+base.RECORD+rb"), crate::go_interface::InterfaceValue\) \{$",b,re.M),"original root entry bridge ABI")
    ptr,log,value=base.unique(re.findall(rb"^pub fn (s_[0-9]+_g_ObserveRootValuePtr)\(mut "+base.IDENT+rb": crate::go_memory_types::("+base.RECORD+rb")\) -> crate::go_memory_types::("+base.RECORD+rb") \{$",b,re.M),"original root ValuePtr bridge ABI")
    req(receiver==abi["record"] and child==b"Record_32" and log==b"Record_35" and value==abi["packed_record"],"different generated root carriers")
    req(types.count(b"pub struct Record_32 {\n    pub f_0_g_Kind: u8,\n    pub f_1_g_Page: u64,\n    pub f_2_g_Log: crate::go_memory_types::Record_35,\n}\n")==1
        and types.count(b"pub struct Record_35 {\n    pub f_0_g_FileID: u32,\n    pub f_1_g_Offset: u64,\n    pub f_2_g_RecordLengthHint: u32,\n    pub f_3_g_SubIndex: u16,\n}\n")==1
        and types.count(b"pub struct Record_27 {\n    pub f_0_g_Offset: u64,\n    pub f_1_g_Length: u32,\n    pub f_2_g_FileID: u32,\n}\n")==1,"different physical root record field ABI")
    get_export=base.exported(generated,root,"go/internal/node/root_bridge.rs",get)
    ptr_export=base.exported(generated,root,"go/internal/node/root_bridge.rs",ptr)
    req(get_export==b"crate::ir_pkg_3_g_node::s_59_g_ObserveInternalRootEntry" and ptr_export==b"crate::ir_pkg_3_g_node::s_65_g_ObserveRootValuePtr","different exact emitted bridge symbols; require fresh review, no guessing")
    # Physical original declarations, not the synthetic wrappers alone.
    orig=base.raw(generated/"src/go/internal/node/internal_prefix.rs")
    page=base.raw(generated/"src/go/engine/page/child_ref.rs")
    req(re.search(rb"^pub fn s_147_g_getInternalPrefixEntryRefView\(",orig,re.M) is not None and re.search(rb"^pub fn s_153_g_ValuePtr\(",page,re.M) is not None
        and b.count(b"crate::ir_pkg_3_g_node::s_147_g_getInternalPrefixEntryRefView(")==1
        and b.count(b"crate::ir_pkg_2_g_page::s_153_g_ValuePtr(")==1
        and base.exported(generated,root,"go/internal/node/internal_prefix.rs",b"s_147_g_getInternalPrefixEntryRefView")==b"crate::ir_pkg_3_g_node::s_147_g_getInternalPrefixEntryRefView"
        and base.exported(generated,root,"go/engine/page/child_ref.rs",b"s_153_g_ValuePtr")==b"crate::ir_pkg_2_g_page::s_153_g_ValuePtr","different selected original physical root operations")
    search_shape=rb"\(mut "+base.IDENT+rb": crate::go_memory::Ptr<crate::go_memory_types::("+base.RECORD+rb")>, mut "+base.IDENT+rb": crate::go_memory::Slice<u8>\) -> \(u16, crate::go_memory_types::("+base.RECORD+rb"), bool, crate::go_interface::InterfaceValue\) \{$"
    search,snode,sref=base.unique(re.findall(rb"^pub fn (s_[0-9]+_g_ObserveInternalRootSearch)"+search_shape,b,re.M),"actual root search bridge")
    original,onode,oref=base.unique(re.findall(rb"^pub fn (s_[0-9]+_g_searchInternalPrefix)"+search_shape,orig,re.M),"actual original root search")
    search_export=base.exported(generated,root,"go/internal/node/root_bridge.rs",search)
    original_export=base.exported(generated,root,"go/internal/node/internal_prefix.rs",original)
    req(snode==onode==receiver and sref==oref==child and search_export==b"crate::ir_pkg_3_g_node::s_68_g_ObserveInternalRootSearch"
        and original_export==b"crate::ir_pkg_3_g_node::s_156_g_searchInternalPrefix" and b.count(original_export+b"(")==1,"different selected original root search ABI/owner")
    abi["root_entry"]=get_export;abi["root_value_ptr"]=ptr_export;abi["root_child_record"]=child;abi["root_log_record"]=log;abi["root_search"]=search_export
    return abi

def assemble(base,repo,source,generated,out,receipt):
    s=source_map(base,repo)
    req(base.snapshot(source)=={k:base.pin(v) for k,v in s.items()},"different actual source")
    original=base.snapshot(generated)
    m=json.loads(base.raw(generated/"go2rust-manifest.json"));expected={k:v for k,v in s.items() if k.endswith(".go")}
    req(len(expected)==16 and m["schema"]=="go2rust-manifest/v1" and m["backend"]=="typed-ir" and m.get("not_selected")==[] and len(m["files"])==len(expected) and {row["go"] for row in m["files"]}==set(expected),"different actual selected source manifest")
    for row in m["files"]:
        k=row["go"];pkg="treedb.dev" if k=="main.go" else "treedb.dev/"+str(Path(k).parent)
        rust="src/go/"+k.removesuffix(".go")+".rs"
        req(row=={"go":k,"rust":rust,"package":pkg,"role":"production","sha256":base.sha(expected[k])} and rust in original,"different generated source counterpart "+k)
    profile=base.raw(generated/"go2rust-append-profile.json")
    req(base.sha(profile)==PROFILE_SHA and json.loads(profile)["profile"]=="go1.26.3-linux-amd64-v1-heap" and json.loads(profile)["oracle_go_flag"]=="-gcflags=all=-d=variablemakethreshold=0","missing exact explicit heap receipt")
    root=base.raw(generated/"src/main.rs")
    abi=exact_root_abi(base,generated,root,base.actual_abi(generated,root))
    composed,init=base.outer_main(generated,root,abi)
    old_composed=composed
    # Exact augmentation of the existing checked module roster only,
    # preserve both original initializers and source-probe branch.
    composed=base.once(composed,b"mod generated_keyflags;\nmod reader_driver;\n",b"mod generated_keyflags;\nmod generated_root;\nmod reader_driver;\n")
    req(base.once(composed,b"mod generated_keyflags;\nmod generated_root;\nmod reader_driver;\n",b"mod generated_keyflags;\nmod reader_driver;\n")==old_composed,"root outer module inverse")
    req(base.sha(base.raw(generated/"src/go_memory.rs"))==base.ASSETS["internal/compiler/runtime/go_memory.rs"],"different emitted memory carrier")
    old_cargo=base.raw(generated/"Cargo.toml");old_lock=base.raw(generated/"Cargo.lock")
    req(old_cargo==b'[package]\nname = "go2rust-output"\nversion = "0.0.0"\nedition = "2021"\npublish = false\n' and old_lock==b'# Generated by go2rust.\nversion = 4\n\n[[package]]\nname = "go2rust-output"\nversion = "0.0.0"\n',"unexpected generated dependency scope")
    cargo=(f'[package]\nname = "{PACKAGE}"\nversion = "0.1.0"\nedition = "2021"\npublish = false\n\n'
        '[dependencies]\nminlz = { package = "minio-minlz", version = "=1.3.0", path = "../minlz/crates/minlz" }\n'
        'zstd = "=0.13.3"\nserde_json = "=1.0.145"\nsha2 = "=0.10.9"\n').encode()
    old_bound_lock=base.checked(repo,base.LOCK_PATH,base.LOCK_SHA)
    old_name=('name = "'+base.OLD_PACKAGE+'"\n').encode();new_name=('name = "'+PACKAGE+'"\n').encode()
    lock=base.once(old_bound_lock,old_name,new_name)
    expected_root=b'[[package]]\nname = "original-node-lower-search-live"\nversion = "0.1.0"\ndependencies = [\n "minio-minlz",\n "serde_json",\n "sha2",\n "zstd",\n]\n'
    req(old_bound_lock.count(expected_root)==1 and lock.count(base.once(expected_root,old_name,new_name))==1 and base.once(lock,new_name,old_name)==old_bound_lock,"different exact locked dependency union/inverse")
    assets={k:base.checked(repo,k,v) for k,v in base.ASSETS.items()}
    leaf=base.leaf_derived(assets[base.BASE_LEAF]);reader=base.reader_derived(assets[base.BASE_READER])
    req(base.sha(leaf)=="94f2460934e603e67135210a995e2c508f7ee16c6d58435bc94e19b2ff8dd1d6" and base.sha(reader)=="90b4db699c2ff7baaf454b7c825061c8022e7283429910a4513eec959d907f72","different prior leaf or reader derivation")
    # Root-specific accepted point route: preserve prior derived reader and
    # mechanically replace only point search, ownership, pointer handoff.
    old_reader=reader
    changes=[
      (b"opts:OpenOptions,children:Vec<Child>,frontiers:",b"opts:OpenOptions,children:Vec<Child>,root_search:Option<crate::generated_root::ValidatedRootSearch>,frontiers:"),
      (b"let children=decode_children(&index,checked.selected,opts.max_key_bytes).map_err(ReaderError::Layout)?;",b"let (children,root_search)=decode_children(&index,checked.selected,opts.max_key_bytes).map_err(ReaderError::Layout)?;"),
      (b"owner,opts,children,frontiers:checked.frontiers,closed:false",b"owner,opts,children,root_search:Some(root_search),frontiers:checked.frontiers,closed:false"),
      (b"self.load_leaf_query(i,None)?",b"self.load_leaf_query(i,None,None)?"),
      (b"fn load_leaf_query(&self,i:usize,target:Option<&[u8]>)->R<(Vec<Row>,Option<(usize,bool)>)>{",b"fn load_leaf_query(&self,i:usize,target:Option<&[u8]>,point_pointer:Option<ReadPtr>)->R<(Vec<Row>,Option<(usize,bool)>)>{"),
      (b"        let page=self.read(child.pointer)?;",b"        let pointer=match (target,point_pointer){\n            (Some(_),Some(p))=>{\n                if p.file_id!=child.pointer.file_id||p.offset!=child.pointer.offset||p.length!=child.pointer.length{return Err(ReaderError::InvalidFormat);}\n                p\n            },\n            (None,None)=>child.pointer,\n            _=>return Err(ReaderError::InvalidFormat),\n        };\n        let page=self.read(pointer)?;"),
      (b"let (rows,search)=self.load_leaf_query(self.child_index(key),Some(key))?;",b"let (index,pointer)=self.root_search.as_ref().ok_or(ReaderError::InvalidFormat)?.search(key).map_err(ReaderError::Layout)?;\n        let (rows,search)=self.load_leaf_query(index,Some(key),Some(pointer))?;"),
      (b"self.children.clear();self.frontiers.clear();a.and(b)",b"self.root_search.take();self.children.clear();self.frontiers.clear();a.and(b)"),
    ]
    for before,after in changes:reader=base.once(reader,before,after)
    inv=reader
    for before,after in reversed(changes):inv=base.once(inv,after,before)
    req(inv==old_reader,"noninvertible accepted generated root point route")
    # Qualification-only observation at the actual validated point-search call.
    # The original generated search, accepted result and downstream checks are unchanged.
    old_leaf=leaf
    anchor=b"        Some(key) if sorted=>Some(keys.search(key,&entries)?),"
    hook=b"        Some(key) if sorted=>{crate::reader_driver::observe_tagged_page(key,page)?;Some(keys.search(key,&entries)?)},"
    leaf=base.once(leaf,anchor,hook)
    req(base.once(leaf,hook,anchor)==old_leaf,"noninvertible qualification-only leaf route observation")
    bridge=base.checked(repo,base.BRIDGE_PATH,base.BRIDGE_SHA)
    req(bridge.count(b"@NODE_RECORD@")==2,"different prior leaf bridge record placeholders")
    bridge=bridge.replace(b"@NODE_RECORD@",abi["record"])
    for tag,k in ((b"@NEW_NODE@","new"),(b"@GET_KEYFLAGS@","get"),(b"@GET_VALUE_META@","meta"),(b"@GET_VALUE_REVISION@","revision"),(b"@DECODE_PACKED@","packed"),(b"@GET_LEAF_SEARCH@","search")):
        bridge=base.once(bridge,tag,abi[k])
    req(b"@" not in bridge,"unresolved leaf ABI")
    rootbridge=base.checked(repo,DIR+"/generated-root.rs",ROOT_BRIDGE_SHA)
    rootread=base.checked(repo,DIR+"/root-read-derived.rs",ROOT_READ_SHA)
    driver=base.checked(repo,DIR+"/reader-driver.rs",DRIVER_SHA)
    # Independent root host inverse: all historical source prefix and
    # tests remain exact outside the old decode_children region.
    oldroot=assets["testdata/typed_ir/treedb_readonly_selected_root/root_read.rs"]
    old_start=oldroot.index(b"/// Original prefix restart, key prefix, file-table and compact child stream,\n")
    new_start=rootread.index(b"/// Checked raw structural preflight, not accepted key or pointer decoding.\n")
    # Sole independently reviewed test addition; exact inverse preserves
    # all historical root tests and the original candidate guards.
    ta=rootread.index(b"    #[test]fn compact_root_preflight_before_generated_node(){\n")
    tb=rootread.index(b"    #[test]fn no_unproved_index(){",ta)
    test=rootread[ta:tb]
    req(base.sha(test)=="25ebb2391ab1cd708c5d0f0e2a63a53ade1831c778ba4b3f232aa5dad73043cb","different compact-root preflight regression")
    without_test=base.once(rootread,test,b"")
    old_tail=oldroot.index(b"#[cfg(test)]",old_start);new_tail=without_test.index(b"#[cfg(test)]",new_start)
    req(oldroot[:old_start]==without_test[:new_start] and oldroot[old_tail:]==without_test[new_tail:]
        and base.once(without_test,without_test[new_start:new_tail],oldroot[old_start:old_tail])==oldroot,
        "different historical root preflight/candidate guard/test outside checked transform")
    req(b"key.extend_from_slice" not in rootread and b"generated.observe(i,raw.key_len)" in rootread and b"pointer:observed.accepted_pointer()" in rootread
        and rootread.count(b"pointer(raw.file,raw.offset,raw.raw_hint,raw.sub_index)")==1,
        "handwritten accepted root key or pointer remains")
    req(b"binary_search_by" not in reader and b"self.load_leaf_query(self.child_index(key),Some(key))" not in reader and b"self.load_leaf_query(index,Some(key),Some(pointer))" in reader and b"let page=self.read(pointer)?;" in reader and b"keys.search(key,&entries)" in leaf,"different accepted generated root/leaf point-search route")
    host={"src/go_native_local_inventory.rs":assets["internal/compiler/runtime/go_native_local_inventory.rs"]+assets["internal/compiler/runtime/go_native_local_inventory_read.rs"],
          "src/codec.rs":assets["testdata/typed_ir/treedb_readonly_codec_dict0/codec.rs"],
          "src/vlog_read.rs":assets["testdata/typed_ir/treedb_readonly_vlog_owned_read/vlog_read.rs"],
          "src/leaf_read.rs":leaf,"src/root_read.rs":rootread,"src/root_v1.rs":assets["testdata/typed_ir/treedb_readonly_public_bounded/root_v1.rs"],
          "src/reader.rs":reader,"src/generated_keyflags.rs":bridge,"src/generated_root.rs":rootbridge,"src/reader_driver.rs":driver}
    req(not set(host)&set(original),"generated files would be overwritten")
    base.fresh(out)
    for k,pin in original.items():
        data=base.raw(generated/k);req(base.pin(data)==pin,"actual generated file changed")
        if k=="src/main.rs":data=composed
        elif k=="Cargo.toml":data=cargo
        elif k=="Cargo.lock":data=lock
        base.write(out/k,data)
    for k,v in host.items():base.write(out/k,v)
    actual=base.snapshot(out);retained=set(original)-{"src/main.rs","Cargo.toml","Cargo.lock"}
    req(set(actual)==set(original)|set(host) and all(actual[k]==original[k] for k in retained) and base.snapshot(generated)==original,"actual emitted module/source inverse")
    base.write(receipt,(json.dumps({"schema":"root-long-explicit-default-assembly/v1","runtime_qualified":False,"append_profile":base.pin(profile),
        "generated_original":original,"assembled":actual,"exact_retained_generated_files":sorted(retained),"outer_main_before":base.pin(root),"outer_main_after":base.pin(composed),
        "preserved_initializers_utf8":init.decode(),"actual_abi":{k:v.decode() for k,v in abi.items()},"host_assets":{k:base.pin(v) for k,v in host.items()},
        "locked_dependency_union_before":base.pin(old_bound_lock),"locked_dependency_union_after":base.pin(lock),
        "qualification_only_original_source_entry":"--qualify-original-source-probe","no_handwritten_accepted_root_key_or_pointer":True,"no_handwritten_accepted_point_root_route":True,
        "scope":"default explicit heap root+ordinary prior leaf reader only; no readable or whole TreeDB claim"},sort_keys=True,indent=2)+"\n").encode())
def main():
    p=argparse.ArgumentParser(description=__doc__);p.add_argument("phase",choices=["prepare","assemble"])
    for k in ("repository","out","receipt"):p.add_argument("--"+k,type=Path,required=True)
    p.add_argument("--source",type=Path);p.add_argument("--generated",type=Path)
    a=p.parse_args();repo=a.repository
    req(repo.is_absolute() and repo.resolve(strict=True)==repo and a.out.is_absolute() and a.receipt.is_absolute() and repo not in a.out.parents and repo not in a.receipt.parents,"private out/receipt only")
    req(a.out not in a.receipt.parents and a.out!=a.receipt,"separate fresh receipt")
    base=load_base(repo)
    if a.phase=="prepare":
        req(a.source is None and a.generated is None,"unexpected source or generated for prepare");prepare(base,repo,a.out,a.receipt)
    else:
        req(a.source is not None and a.generated is not None and a.source.is_absolute() and a.generated.is_absolute()
            and a.out not in (a.source,a.generated) and a.source not in a.out.parents and a.generated not in a.out.parents,
            "distinct source/generated/output roots")
        assemble(base,repo,a.source,a.generated,a.out,a.receipt)
if __name__=="__main__":main()
