#!/usr/bin/env python3
"""Assembly only; selected exact original state, bounded generated range consumer.
No Go/Cargo/native execution, dependency acquisition or runtime qualification.
The caller must supply the authenticated exact source/generated receipt.
"""
import argparse,hashlib,importlib.util,json,re,stat,sys
from pathlib import Path
DIR="testdata/typed_ir/treedb_readonly_generated_combined_scan"
OLD="scripts/verify/qualify-treedb-original-generated-root-long.py"
OLD_SHA="5c843edd268099337c28a47a47f36fa10ae61bfbedc4d982a9b7ba9a8041ce0e"
PROFILE_SHA="f58518d4f11c8faade3aeb6788e9462f19a6c48799ca4206756e9efb924472c6"
PACKAGE="treedb-readonly-generated-combined-scan"
HOST_PINS={
  "generated_keyflags.rs": "0a1f92100ceb550325f5ed87a0e68f181986d9b9b89e5f2369e37ebbc156a348",
  "generated_root.rs": "ca73bdf0ca8788dcc26976054fb4ae9739a53d2fb135db026dce0f55d84bd89b",
  "root_read.rs": "f566e9a71ac861ac14f24cf0ea77d8be1ab79b46a8d8208cbf1643c87a5678fb",
  "generated_combined.rs": "c482bce6933378f622a30137d5e10c5dd8dd403cfa5fdd1608a844f61e5a2622",
  "reader.rs": "39cb2cb6742d0491234aa4afba6d19846ba9994f15df817a8d7171bb60b33e28",
  "leaf_read.rs": "db3a7ec3c9684762a62ed269f30c43882a7ea470c96ff2bd848cc36139925897",
  "reader_driver.rs": "72fdad49561a9aadd3286a5b7ff146453989f922ef99beba8d8760ea1ad04c79"
}
ACTUAL_ABI={
 "record":"Record_8","packed_record":"Record_27",
 "new":"crate::ir_pkg_3_g_node::s_22_g_NewNode",
 "get":"crate::ir_pkg_3_g_node::s_25_g_GetLeafKeyFlagsView",
 "meta":"crate::ir_pkg_3_g_node::s_42_g_ObserveValueMeta",
 "revision":"crate::ir_pkg_3_g_node::s_49_g_ObserveValueRevision",
 "packed":"crate::ir_pkg_2_g_page::s_54_g_DecodePackedValuePtr",
 "search":"crate::ir_pkg_3_g_node::s_144_g_ObserveLeafSearch",
}
STATE_METHODS={
 "s_166_g_QualificationNewCombinedState":b"() -> crate::go_memory::Ptr<crate::go_memory_types::Record_60> {",
 "s_281_g_QualificationCombinedStateFacts":b"(mut v_282_g_s: crate::go_memory::Ptr<crate::go_memory_types::Record_60>) -> crate::go_memory_types::Record_88 {",
 "s_284_g_QualificationInitCombinedState":b"(mut v_285_g_s: crate::go_memory::Ptr<crate::go_memory_types::Record_60>, mut v_286_g_ref: crate::go_memory_types::Record_32, mut v_287_g_n: crate::go_memory::Ptr<crate::go_memory_types::Record_8>) -> (bool, crate::go_interface::InterfaceValue) {",
 "s_294_g_QualificationCombinedKeyFlags":b"(mut v_295_g_s: crate::go_memory::Ptr<crate::go_memory_types::Record_60>, mut v_296_g_index: u16) -> (crate::go_memory::Slice<u8>, u8, crate::go_interface::InterfaceValue) {",
}
def req(x,msg):
    if not x:raise ValueError(msg)
def sha(b):return hashlib.sha256(b).hexdigest()
def load_prior(repo):
    p=repo/OLD
    req(p.resolve(strict=True)==p and stat.S_ISREG(p.lstat().st_mode) and sha(p.read_bytes())==OLD_SHA,"different prior qualified root reader assembler")
    sys.dont_write_bytecode=True
    spec=importlib.util.spec_from_file_location("qualified_prior_root_source",p)
    mod=importlib.util.module_from_spec(spec);spec.loader.exec_module(mod)
    req(sha(p.read_bytes())==OLD_SHA,"changed prior root assembler")
    return mod,mod.load_base(repo)
def check_source(old,base,repo,source):
    prior=old.source_map(base,repo)
    actual=base.snapshot(source)
    req(set(actual)==set(prior)|{"internal/tree/combined_leaf_state.go","internal/tree/combined_leaf_bridge.go"} and len(actual)==19,"different exact selected state source set")
    for k,v in prior.items():
        if k not in ("main.go","internal/node/node.go"):
            req(actual[k]["sha256"]==sha(v),"changed prior original source")
    req(base.raw(source/"internal/node/node.go")==prior["internal/node/node.go"]+b"\n"+base.checked(repo,DIR+"/node-data-original.txt","719da81d66b55dba6bd8ac588f83ca4eedab69ae25d5f6631d64e65ffb8f8bc0"),"different original Node.Data appendix")
    req(actual["internal/tree/combined_leaf_state.go"]["sha256"]=="33ec335d9c4ec0a5a217857be3b845990eb0c29aac836f4456215d1809f83eca" and actual["internal/tree/combined_leaf_bridge.go"]["sha256"]=="4f06c5f54fa5231dd1f3e61427502966841faf78f65b46486b3f27259f13c81c","different authentic selected state/bridge")
    # Private main is independently filled from actual native capture by the
    # source filler. Require source/receipt inverse in the caller; never
    # allow a supplied expected answer or literal private page in public assets.
    return actual
def exact_abi(base,generated,root):
    abi=base.actual_abi(generated,root)
    req(all(abi[k].decode()==v for k,v in ACTUAL_ABI.items()),"different actual old reader operation ABI")
    types=base.raw(generated/"src/go_memory_types.rs")
    for block in (
      b"pub struct Record_32 {\n    pub f_0_g_Kind: u8,\n    pub f_1_g_Page: u64,\n    pub f_2_g_Log: crate::go_memory_types::Record_35,\n}\n",
      b"pub struct Record_35 {\n    pub f_0_g_FileID: u32,\n    pub f_1_g_Offset: u64,\n    pub f_2_g_RecordLengthHint: u32,\n    pub f_3_g_SubIndex: u16,\n}\n",
      b"pub struct Record_88 {\n    pub f_0_g_Valid: bool,\n    pub f_1_g_KeyValid: bool,\n    pub f_2_g_KeyInScratch: bool,\n    pub f_3_g_Index: u16,\n    pub f_4_g_Count: u16,\n    pub f_5_g_KeyLen: i64,\n    pub f_6_g_KeyCap: i64,\n    pub f_7_g_ScratchLen: i64,\n    pub f_8_g_ScratchCap: i64,\n    pub f_9_g_Data: crate::go_memory::Slice<u8>,\n    pub f_10_g_Scratch: crate::go_memory::Slice<u8>,\n    pub f_11_g_CurrentKey: crate::go_memory::Slice<u8>,\n}\n",
    ):
        req(types.count(block)==1,"different actual physical original carrier")
    rootbridge=base.raw(generated/"src/go/internal/node/root_bridge.rs")
    for name,shape in (
      (b"s_60_g_ObserveInternalRootEntry",rb"\(mut "+base.IDENT+rb": crate::go_memory::Ptr<crate::go_memory_types::Record_8>, mut "+base.IDENT+rb": u16\) -> \(crate::go_memory::Slice<u8>, crate::go_memory_types::Record_32, crate::go_interface::InterfaceValue\) \{$"),
      (b"s_66_g_ObserveRootValuePtr",rb"\(mut "+base.IDENT+rb": crate::go_memory_types::Record_35\) -> crate::go_memory_types::Record_27 \{$"),
      (b"s_69_g_ObserveInternalRootSearch",rb"\(mut "+base.IDENT+rb": crate::go_memory::Ptr<crate::go_memory_types::Record_8>, mut "+base.IDENT+rb": crate::go_memory::Slice<u8>\) -> \(u16, crate::go_memory_types::Record_32, bool, crate::go_interface::InterfaceValue\) \{$"),
    ):
        req(len(re.findall(rb"^pub fn "+name+shape,rootbridge,re.M))==1 and base.exported(generated,root,"go/internal/node/root_bridge.rs",name)==b"crate::ir_pkg_3_g_node::"+name,"different root operation ABI")
        abi[name.decode()]=b"crate::ir_pkg_3_g_node::"+name
    statebridge=base.raw(generated/"src/go/internal/tree/combined_leaf_bridge.rs")
    for n,shape in STATE_METHODS.items():
        name=n.encode()
        req(statebridge.count(b"pub fn "+name+shape)==1 and base.exported(generated,root,"go/internal/tree/combined_leaf_bridge.rs",name)==b"crate::ir_pkg_4_g_tree::"+name,"different exact combined state operation ABI")
        abi[n]=b"crate::ir_pkg_4_g_tree::"+name
    # Caller also requires previously reviewed complete balanced body gates
    # for state/bridge call control and source/native proof pins, not token-only authority.
    return abi
def assemble(old,base,repo,source,generated,out,receipt):
    sc=check_source(old,base,repo,source)
    before=base.snapshot(generated)
    req(len(before)==42 and sum(k.endswith(".rs") for k in before)==34,"different actual emitted roster")
    m=json.loads(base.raw(generated/"go2rust-manifest.json"))
    expected={k:v for k,v in sc.items() if k.endswith(".go")}
    req(len(expected)==18 and m["schema"]=="go2rust-manifest/v1" and m["backend"]=="typed-ir" and m.get("not_selected")==[] and len(m["files"])==18 and {r["go"] for r in m["files"]}==set(expected),"different actual selected state manifest")
    for r in m["files"]:
        k=r["go"];pkg="treedb.dev" if k=="main.go" else "treedb.dev/"+str(Path(k).parent);rust="src/go/"+k.removesuffix(".go")+".rs"
        req(r=={"go":k,"rust":rust,"package":pkg,"role":"production","sha256":expected[k]["sha256"]} and rust in before,"different generated source counterpart")
    profile=base.raw(generated/"go2rust-append-profile.json")
    req(sha(profile)==PROFILE_SHA,"different explicit heap profile")
    root=base.raw(generated/"src/main.rs");abi=exact_abi(base,generated,root)
    composed,init=base.outer_main(generated,root,abi)
    mods=b"mod generated_keyflags;\nmod reader_driver;\n"
    augmented=b"mod generated_keyflags;\nmod generated_root;\nmod generated_combined;\nmod reader_driver;\n"
    composed=base.once(composed,mods,augmented)
    prior_main,_=base.outer_main(generated,root,abi)
    req(base.once(composed,augmented,mods)==prior_main,"new module outer inverse")
    req(sha(base.raw(generated/"src/go_memory.rs"))==base.ASSETS["internal/compiler/runtime/go_memory.rs"],"different emitted memory carrier")
    old_cargo=base.raw(generated/"Cargo.toml");old_lock=base.raw(generated/"Cargo.lock")
    req(old_cargo==b'[package]\nname = "go2rust-output"\nversion = "0.0.0"\nedition = "2021"\npublish = false\n' and old_lock==b'# Generated by go2rust.\nversion = 4\n\n[[package]]\nname = "go2rust-output"\nversion = "0.0.0"\n',"unexpected default generated dependency scope")
    cargo=(f'[package]\nname = "{PACKAGE}"\nversion = "0.1.0"\nedition = "2021"\npublish = false\n\n'
      '[dependencies]\nminlz = { package = "minio-minlz", version = "=1.3.0", path = "../minlz/crates/minlz" }\n'
      'zstd = "=0.13.3"\nserde_json = "=1.0.145"\nsha2 = "=0.10.9"\n').encode()
    old_bound_lock=base.checked(repo,base.LOCK_PATH,base.LOCK_SHA)
    old_name=('name = "'+base.OLD_PACKAGE+'"\n').encode();new_name=('name = "'+PACKAGE+'"\n').encode()
    lock=base.once(old_bound_lock,old_name,new_name)
    req(base.once(lock,new_name,old_name)==old_bound_lock,"locked dependency inverse")
    assets={k:base.checked(repo,k,v) for k,v in base.ASSETS.items()}
    host={"src/go_native_local_inventory.rs":assets["internal/compiler/runtime/go_native_local_inventory.rs"]+assets["internal/compiler/runtime/go_native_local_inventory_read.rs"],
      "src/codec.rs":assets["testdata/typed_ir/treedb_readonly_codec_dict0/codec.rs"],"src/vlog_read.rs":assets["testdata/typed_ir/treedb_readonly_vlog_owned_read/vlog_read.rs"],
      "src/root_v1.rs":assets["testdata/typed_ir/treedb_readonly_public_bounded/root_v1.rs"]}
    host.update({"src/"+k:base.checked(repo,DIR+"/"+k,v) for k,v in HOST_PINS.items()})
    req(len(host)==11 and not set(host)&set(before),"would overwrite generated file")
    base.fresh(out)
    for k,pin in before.items():
        data=base.raw(generated/k);req(base.pin(data)==pin,"changed emitted byte")
        if k=="src/main.rs":data=composed
        elif k=="Cargo.toml":data=cargo
        elif k=="Cargo.lock":data=lock
        base.write(out/k,data)
    for k,v in host.items():base.write(out/k,v)
    actual=base.snapshot(out);kept=set(before)-{"src/main.rs","Cargo.toml","Cargo.lock"}
    req(len(actual)==53 and len(kept)==39 and set(actual)==set(before)|set(host) and all(actual[k]==before[k] for k in kept) and base.snapshot(generated)==before and base.snapshot(source)==sc,"generated/source inverse")
    base.write(receipt,(json.dumps({"schema":"combined-range-default-assembly/v1","runtime_qualified":False,"selected_source":sc,"generated_original":before,"assembled":actual,"exact_retained_generated_files":sorted(kept),"actual_abi":{k:v.decode() for k,v in abi.items()},"startup":init.decode(),"host_assets":{k:base.pin(v) for k,v in host.items()},"locked_dependency_union_before":base.pin(old_bound_lock),"locked_dependency_union_after":base.pin(lock)},indent=2,sort_keys=True)+"\n").encode())
def main():
    p=argparse.ArgumentParser()
    for k in ("repository","source","generated","out","receipt"):p.add_argument("--"+k,type=Path,required=True)
    a=p.parse_args();repo=a.repository
    for x in (repo,a.source,a.generated,a.out,a.receipt):req(x.is_absolute(),"absolute path required")
    req(len({repo,a.source,a.generated,a.out,a.receipt})==5 and repo.resolve(strict=True)==repo and a.source.resolve(strict=True)==a.source and a.generated.resolve(strict=True)==a.generated and all(x not in y.parents and x!=y for x in (repo,a.source,a.generated,a.out,a.receipt) for y in (repo,a.source,a.generated,a.out,a.receipt) if x!=y),"distinct private roots")
    old,base=load_prior(repo);assemble(old,base,repo,a.source,a.generated,a.out,a.receipt)
if __name__=="__main__":main()
