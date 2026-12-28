#!/usr/bin/env python3
"""Verify changed generated Count composition assets and actual fresh Cargo lock.
No historical compiler/native/Rust execution, raw DB/transcript/archive publication.
"""
import argparse,hashlib,io,json,stat,subprocess,zipfile
from pathlib import Path,PurePosixPath
ARCHIVE=(34204,"d990b64147285d2418cfd5b37045133f4d9f6c9b4e12d79f77ebf769f6521abd")
RESULT=(2179,"176c3edbaf6f74c20a3526dce619c9568f322215334b230d0a7a22a7b8ba24e3")
CUSTODY=(7640,"68d5a04f74b88b7c9966526953b0774f6c42915ee0c3f8bcc67385de0d1d66cf")
LOCK=(7158,"f2f6e094121c56f367500824b035afee295d2299b44a4297beac4f5c99e6c09a")
PRIOR="25fbe3b8c8c320cc9812f0297e6510e6c9308751"
PRIOR_TREE="f41b16c3d468610ee49e0436993f564e5c69e150"
PRIOR_MANIFEST=(4618,"b7b129b55b506a181917ba22c287a36b5cc4e5e050488a73966f38028751a69b")
PRIOR_DIR="evidence/treedb-original-lower-leaf-search-composed/"
GET16="2cbb08b1af47f1b7b563450771b6f93d9f9568db"
GET16_TREE="2e533fd0688d78b54ab2cbd0b7d06beb44fafcf0"
GET16_MANIFEST=(5716,"ba2f639eae1fd86d3079d4b888d3f9f6053d7c38619418092da90dda1b83369d")
GET16_DIR="evidence/treedb-original-lower-leaf-search-composed-get16/"
QUALIFIED="3dd2123088c662221e43de88301144b43b7ae08f"
CHANGED={"lower_adapter.rs","node_count_root.rs","Cargo.lock"}
PREVIOUS={"root.rs","metadata_root.rs","go_memory_types.rs","go_root_cut_abi.rs","metadata_cut_abi.rs","leaf_compare_root.rs","leaf_compare_types.rs"}
UNCHANGED=PREVIOUS|{"node_get16_root.rs"}
RUNTIME={"go_memory.rs","go_callable.rs"}
OBS=(4529,"8319dae63bb627fc04ac2a5135a714384c70e593143b942379aafcb2aa32f5f0")
ORIGINAL_COUNT=(641,"533989b4be1f3cbb66f61fe68d7b81d12c4651dce63ff79c6f586ac5859c5132")
def need(ok,msg):
    if not ok:raise ValueError(msg)
def pin(raw):return len(raw),hashlib.sha256(raw).hexdigest()
def physical(p):
    need(p.is_absolute() and p.resolve(strict=True)==p and stat.S_ISREG(p.lstat().st_mode),"different exact regular source evidence path")
    return p.read_bytes()
def canonical(obj):return (json.dumps(obj,sort_keys=True,separators=(",",":"))+"\n").encode()
def git(repo,*args):
    result=subprocess.run(["git","--no-replace-objects","-C",str(repo),*args],capture_output=True,timeout=120)
    need(result.returncode==0,"different prior exact source Git custody")
    return result.stdout.decode().strip()
def archive_source(path):
    raw=physical(path);need(pin(raw)==ARCHIVE,"different exact immutable Count composed runtime archive")
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        rows=z.infolist()
        need(len(rows)==15 and len({r.filename for r in rows})==15 and
            all(not r.is_dir() and stat.S_IFMT(r.external_attr>>16) in (0,stat.S_IFREG) and not r.flag_bits&1 and
                0<=r.file_size<=8<<20 and not PurePosixPath(r.filename).is_absolute() and
                ".." not in PurePosixPath(r.filename).parts and r.filename==PurePosixPath(r.filename).as_posix() and "\\" not in r.filename for r in rows) and
            sum(r.file_size for r in rows)<=16<<20,"different bounded Count composed source archive roster")
        files={r.filename:z.read(r) for r in rows}
    need(set(files)==CHANGED|UNCHANGED|RUNTIME|{"RESULT.json","composition-source-custody.json"} and
        pin(files["RESULT.json"])==RESULT and pin(files["composition-source-custody.json"])==CUSTODY and pin(files["Cargo.lock"])==LOCK,
        "different exact actual compact Count composed source/lock receipt")
    result=json.loads(files["RESULT.json"]);cust=json.loads(files["composition-source-custody.json"])
    need(result["status"]=="PASS" and result["native_rows"]==14 and result["Count_calls"]==28 and result["native_reference_prior_mismatch_count"]==2 and
        result["new_native_executed"] is False and result["historical_compiler_native_writer_replayed"] is False and result["private_work_removed"] is True and
        result["private_observation_export"] is False and result["rust_modes_executed"]==["debug","release"] and
        tuple(result["retained_native_observations"])==OBS and result["same_live_complete_Node"] is True and result["error_read_unentered"] is True and
        result["generated_get16_cuts"]==["MetaCuts::cut_16","LowerCuts::cut_28"] and result["generated_Count_cuts"]==["MetaCuts::cut_5","LowerCuts::cut_11"] and
        result["existing_alias_and_counter_assertions_retained"] is True and result["other_hand_read16_sites_unchanged"] is True and
        result["hand_storage_and_selected_final_block_remain"] is True and result["hand_initialization_read16_unchanged"] is True and result["general_application_authority"] is False and
        result["generated_methods"]==["Node.searchLeafColumnarPrefixV2","Node.leafColumnarPrefixV2EnsureMeta","compareLeafKey","getUint16At","Node.Count"] and
        result["explicit_hand_cuts"]==["leafEntryRevisions (hand rawFlags/read16)","selected final BlockWithMeta (hand read16)","ErrCorruptedNode nilness"] and
        all(result["rust"][m]["source_prerequisites"]==20 and result["rust"][m]["minlz_prerequisites"]==50 for m in ("debug","release")) and
        tuple(result["fresh_cargo_lock"])==tuple(cust["fresh_cargo_lock"])==LOCK,
        "different actual qualified Count composed runtime scope")
    source=(CHANGED-{"Cargo.lock"})|UNCHANGED|RUNTIME
    need(len(cust["linked_source_pins"])==20 and set(cust["generated_source_pins"])==source and
        all(list(pin(files[name]))==cust["generated_source_pins"][name]==cust["linked_source_pins"][name] for name in source) and
        cust["adapter"]["adapter_inverse_exact"] is True and cust["adapter"]["copied_unrelated_change_refused"] is True and
        cust["adapter"]["counter_guards_unchanged"] is True and cust["adapter"]["other_hand_read16_sites_unchanged"] is True and
        cust["helpers"]["only_source_count_changed"]==[16,20] and cust["helpers"]["exact_definition_inverse"] is True,
        "different actual composed source/adapter/build custody")
    type_custody=cust["count_type_custody"];root=files["node_count_root.rs"]
    need(type_custody["root_namespace_inverse_exact"] is True and type_custody["record_source_equal_after_rename"] is True and
        type_custody["complete_named_record_normalization"]=={"Record_4":"Record_9","Record_10":"Record_12","Record_15":"Record_17"} and
        root.count(b"crate::go_memory_types::Record_9")==3 and b"crate::go_memory_types::Record_4" not in root and
        pin(root.replace(b"crate::go_memory_types::Record_9",b"crate::go_memory_types::Record_4"))==ORIGINAL_COUNT==tuple(type_custody["original_root"]) and
        tuple(type_custody["linked_root"])==pin(root) and tuple(type_custody["linked_types"])==pin(files["go_memory_types.rs"]),
        "different exact actual Count nominal receiver inverse")
    return files,result,cust
def source_checkout(repo,commit,tree):
    need(repo.is_absolute() and repo.resolve(strict=True)==repo and git(repo,"rev-parse","HEAD")==commit and
        git(repo,"rev-parse","HEAD^{tree}")==tree and not git(repo,"status","--porcelain","--untracked-files=normal"),"different prior immutable source checkout")
def previous_refs(prior,get16,files,cust):
    source_checkout(prior,PRIOR,PRIOR_TREE);source_checkout(get16,GET16,GET16_TREE)
    p=physical(prior/(PRIOR_DIR+"manifest.json"));g=physical(get16/(GET16_DIR+"manifest.json"))
    need(pin(p)==PRIOR_MANIFEST and pin(g)==GET16_MANIFEST,"different prior exact compact source manifests")
    pm,gm=json.loads(p),json.loads(g);refs={}
    need(set(pm["sources"])==PREVIOUS|{"lower_adapter.rs"} and set(gm["unchanged_source_refs"])==PREVIOUS and
        set(gm["changed_sources"])=={"lower_adapter.rs","node_get16_root.rs"},"different prior exact public source roster")
    for name in sorted(UNCHANGED):
        if name in PREVIOUS:
            repo,commit,path=prior,PRIOR,PRIOR_DIR+name
            wanted=pm["sources"][name]
        else:
            repo,commit,path=get16,GET16,GET16_DIR+name
            wanted=gm["changed_sources"][name]
        raw=physical(repo/path);git_blob=git(repo,"rev-parse","HEAD:"+path)
        need(git(repo,"hash-object","--",path)==git_blob and raw==files[name] and list(pin(raw))==wanted==cust["linked_source_pins"][name],
            "different unchanged actual linked prior source "+name)
        if name in PREVIOUS:
            need(gm["unchanged_source_refs"][name]=={"commit":commit,"path":path,"git_blob":git_blob,"pin":wanted},
                "different prior exact immutable source reference "+name)
        refs[name]={"commit":commit,"path":path,"git_blob":git_blob,"pin":pin(raw)}
    old=physical(get16/(GET16_DIR+"lower_adapter.rs"));linked=files["lower_adapter.rs"]
    need(list(pin(old))==gm["changed_sources"]["lower_adapter.rs"]==cust["adapter"]["prior_adapter"] and list(pin(linked))==cust["adapter"]["linked_adapter"],
        "different exact prior/new Count adapter pins")
    for counter in (5,1):
        before=("add(%d);require_live(&receiver);receiver.deref_place().load().f_1_g_count"%counter).encode()
        after=("add(%d);require_live(&receiver);crate::node_count_root::s_1_g_Count(receiver)"%counter).encode()
        need(old.count(before)==linked.count(after)==1 and after not in old and before not in linked,"different exact generated Count seam")
        linked=linked.replace(after,before,1)
    need(linked==old,"different exact two Count adapter substitution inverse")
    return refs
def manifest_for(files,result,cust,refs):
    return {"schema":"bounded_lower_generated_count_source_v1","qualified_commit":QUALIFIED,"actual_runtime_artifact":ARCHIVE,
        "actual_result":RESULT,"actual_custody":CUSTODY,"prior_source_commit":PRIOR,"prior_source_manifest":PRIOR_MANIFEST,
        "get16_source_commit":GET16,"get16_source_manifest":GET16_MANIFEST,"unchanged_source_refs":refs,
        "changed_assets":{name:pin(files[name]) for name in sorted(CHANGED)},
        "linked_source_pins":cust["linked_source_pins"],"fresh_cargo_lock":LOCK,"retained_native_observations":OBS,"queries":14,"Count_calls":28,
        "native_reference_prior_mismatch_count":2,"generated_methods":result["generated_methods"],"generated_get16_cuts":result["generated_get16_cuts"],
        "generated_Count_cuts":result["generated_Count_cuts"],"explicit_hand_cuts":result["explicit_hand_cuts"],"count_type_custody":cust["count_type_custody"],
        "existing_alias_and_counter_assertions_retained":True,"other_hand_read16_sites_unchanged":True,"hand_storage_and_selected_final_block_remain":True,
        "error_read_unentered":True,"same_live_complete_Node":True,"general_application_authority":False,"historical_compiler_native_writer_replayed":False,
        "private_observation_export":False,"modes":{mode:{"linked_local_sources":20,"retained_linked_minlz_count":50,"dep_info":result["rust"][mode]["dep_info"]}
        for mode in ("debug","release")}}
def verify(files,expected,raw_manifest,new_files):
    manifest=json.loads(raw_manifest)
    need(set(new_files)==set(manifest["changed_assets"])==CHANGED,"different changed public source/lock roster")
    for name,raw in new_files.items():
        need(list(pin(raw))==manifest["changed_assets"][name],"different candidate changed source/lock pin")
        if name!="Cargo.lock":need(list(pin(raw))==manifest["linked_source_pins"][name],"different exact linked source pin")
        else:need(list(pin(raw))==manifest["fresh_cargo_lock"],"different exact actual fresh Cargo lock pin")
        need(raw==files[name],"different exact immutable actual changed asset bytes "+name)
    need(raw_manifest==canonical(expected),"different exact actual compact changed-source manifest or immutable prior refs")
def main():
    p=argparse.ArgumentParser(description=__doc__)
    for name in ("archive","prior","get16","snapshot"):p.add_argument("--"+name,type=Path,required=True)
    a=p.parse_args()
    need(a.snapshot.is_absolute() and a.snapshot.resolve(strict=True)==a.snapshot and a.snapshot.is_dir() and
        {p.name for p in a.snapshot.iterdir()}==CHANGED|{"manifest.json"},"different exact minimal changed source/lock snapshot")
    files,result,cust=archive_source(a.archive);refs=previous_refs(a.prior,a.get16,files,cust);expected=manifest_for(files,result,cust,refs)
    new={name:physical(a.snapshot/name) for name in CHANGED};raw=physical(a.snapshot/"manifest.json")
    verify(files,expected,raw,new)
    for name in ("lower_adapter.rs","Cargo.lock"):
        fake=dict(new);fake[name]+=b"\n"
        changed=json.loads(raw);changed["changed_assets"][name]=pin(fake[name])
        if name=="Cargo.lock":changed["fresh_cargo_lock"]=pin(fake[name])
        else:changed["linked_source_pins"][name]=pin(fake[name])
        try:verify(files,expected,canonical(changed),fake)
        except ValueError as e:need("immutable actual changed asset bytes" in str(e),"copied changed asset refused at different boundary")
        else:raise ValueError("copied changed asset rehash accepted")
    changed=json.loads(raw);changed["Count_calls"]=0
    try:verify(files,expected,canonical(changed),new)
    except ValueError as e:need("compact changed-source manifest" in str(e),"copied false Count scope refused at different boundary")
    else:raise ValueError("copied false Count scope accepted")
    print("RG_COMPOSED_COUNT_DURABLE_VERIFIED "+json.dumps({"archive":ARCHIVE,"manifest":pin(raw),"changed_assets":expected["changed_assets"],
        "immutable_prior_source_refs":len(refs),"native_reference_rows":14,"native_reference_observations":OBS,"Count_calls":28,
        "copied_source_and_lock_recomputed_manifest_refused":True,"copied_false_scope_refused":True,"compiler_native_rust_executed":False},sort_keys=True),flush=True)
if __name__=="__main__":main()
