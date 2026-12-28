#!/usr/bin/env python3
"""Verify two changed actual composed get16 assets plus immutable prior source references.
No old native/compiler/Rust execution, raw database, transcript or archive publication.
"""
import argparse,hashlib,io,json,stat,subprocess,zipfile
from pathlib import Path,PurePosixPath
ARCHIVE=(31255,"d39e48040254c9664c3e6d25da2a8e37c6707a950642cd070b1699bd4ad883d1")
RESULT=(1963,"0e6c95ac6d00e3dc344530498fe47b5e8ff5b45744a91486db9201ad0fdd431e")
CUSTODY=(6550,"a36aa94b38a9ef647a7113b0ada0fae70d4f09584cd6a5fb0d4a20bf2496e239")
PRIOR="25fbe3b8c8c320cc9812f0297e6510e6c9308751"
PRIOR_TREE="f41b16c3d468610ee49e0436993f564e5c69e150"
PRIOR_MANIFEST=(4618,"b7b129b55b506a181917ba22c287a36b5cc4e5e050488a73966f38028751a69b")
PRIOR_DIR="evidence/treedb-original-lower-leaf-search-composed/"
QUALIFIED="b9ad8bb8941d348d0c83169dbe9edc1ac78f3419"
CHANGED={"lower_adapter.rs","node_get16_root.rs"}
UNCHANGED={"root.rs","metadata_root.rs","go_memory_types.rs","go_root_cut_abi.rs","metadata_cut_abi.rs","leaf_compare_root.rs","leaf_compare_types.rs"}
RUNTIME={"go_memory.rs","go_callable.rs"}
OBS=(4529,"8319dae63bb627fc04ac2a5135a714384c70e593143b942379aafcb2aa32f5f0")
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
    raw=physical(path);need(pin(raw)==ARCHIVE,"different exact immutable composed runtime archive")
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        rows=z.infolist()
        need(len(rows)==13 and len({r.filename for r in rows})==13 and
            all(not r.is_dir() and stat.S_IFMT(r.external_attr>>16) in (0,stat.S_IFREG) and not r.flag_bits&1 and
                0<=r.file_size<=8<<20 and not PurePosixPath(r.filename).is_absolute() and
                ".." not in PurePosixPath(r.filename).parts and r.filename==PurePosixPath(r.filename).as_posix() and "\\" not in r.filename for r in rows) and
            sum(r.file_size for r in rows)<=16<<20,"different bounded composed source archive roster")
        files={r.filename:z.read(r) for r in rows}
    need(set(files)==CHANGED|UNCHANGED|RUNTIME|{"RESULT.json","composition-source-custody.json"} and
        pin(files["RESULT.json"])==RESULT and pin(files["composition-source-custody.json"])==CUSTODY,"different exact actual compact composed source receipt")
    result=json.loads(files["RESULT.json"]);cust=json.loads(files["composition-source-custody.json"])
    need(result["status"]=="PASS" and result["native_rows"]==14 and result["native_reference_prior_mismatch_count"]==2 and
        result["new_native_executed"] is False and result["historical_compiler_native_writer_replayed"] is False and result["private_work_removed"] is True and
        result["private_observation_export"] is False and result["rust_modes_executed"]==["debug","release"] and
        tuple(result["retained_native_observations"])==OBS and result["same_live_complete_Node"] is True and result["error_read_unentered"] is True and
        result["generated_get16_cuts"]==["MetaCuts::cut_16","LowerCuts::cut_28"] and result["existing_alias_and_counter_assertions_retained"] is True and
        result["other_hand_read16_sites_unchanged"] is True and result["hand_storage_and_selected_final_block_remain"] is True and
        result["hand_initialization_read16_unchanged"] is True and result["general_application_authority"] is False and
        result["generated_methods"]==["Node.searchLeafColumnarPrefixV2","Node.leafColumnarPrefixV2EnsureMeta","compareLeafKey","getUint16At"] and
        result["explicit_hand_cuts"]==["Count","leafEntryRevisions (hand rawFlags/read16)","selected final BlockWithMeta (hand read16)","ErrCorruptedNode nilness"] and
        all(result["rust"][m]["source_prerequisites"]==19 and result["rust"][m]["minlz_prerequisites"]==50 for m in ("debug","release")),
        "different actual qualified composed runtime scope")
    need(len(cust["linked_source_pins"])==19 and set(cust["generated_source_pins"])==CHANGED|UNCHANGED|RUNTIME and
        all(list(pin(files[name]))==cust["generated_source_pins"][name]==cust["linked_source_pins"][name] for name in CHANGED|UNCHANGED|RUNTIME) and
        cust["adapter"]["adapter_inverse_exact"] is True and cust["adapter"]["copied_unrelated_change_refused"] is True and
        cust["adapter"]["other_hand_read16_sites_unchanged"] is True and cust["helpers"]["only_source_count_changed"]==[16,19] and
        cust["helpers"]["exact_definition_inverse"] is True,"different actual composed source/adapter/build custody")
    return files,result,cust
def previous_refs(prior,files,cust):
    need(prior.is_absolute() and prior.resolve(strict=True)==prior and git(prior,"rev-parse","HEAD")==PRIOR and
        git(prior,"rev-parse","HEAD^{tree}")==PRIOR_TREE and not git(prior,"status","--porcelain","--untracked-files=normal"),
        "different prior immutable source checkout")
    previous=physical(prior/(PRIOR_DIR+"manifest.json"));need(pin(previous)==PRIOR_MANIFEST,"different prior exact compact source manifest")
    manifest=json.loads(previous);refs={}
    need(set(manifest["sources"])==UNCHANGED|{"lower_adapter.rs"},"different prior public source roster")
    for name in sorted(UNCHANGED):
        path=PRIOR_DIR+name;raw=physical(prior/path)
        git_blob=git(prior,"rev-parse","HEAD:"+path)
        need(git(prior,"hash-object","--",path)==git_blob and raw==files[name] and list(pin(raw))==manifest["sources"][name]==cust["linked_source_pins"][name],
            "different unchanged actual linked prior source "+name)
        refs[name]={"commit":PRIOR,"path":path,"git_blob":git_blob,"pin":pin(raw)}
    old=physical(prior/(PRIOR_DIR+"lower_adapter.rs"));linked=files["lower_adapter.rs"]
    need(list(pin(old))==manifest["sources"]["lower_adapter.rs"]==cust["adapter"]["prior_adapter"] and list(pin(linked))==cust["adapter"]["linked_adapter"],
        "different exact prior/new adapter pins")
    for counter in (7,2):
        before=("add(%d);require_data(&data);read16(&data,offset)"%counter).encode()
        after=("add(%d);require_data(&data);crate::node_get16_root::s_1_g_getUint16At(data,offset)"%counter).encode()
        need(old.count(before)==linked.count(after)==1 and after not in old and before not in linked,"different exact generated primitive seam")
        linked=linked.replace(after,before,1)
    need(linked==old,"different exact two-adapter substitution inverse")
    return refs
def manifest_for(files,result,cust,refs):
    return {"schema":"bounded_lower_generated_get16_source_v1","qualified_commit":QUALIFIED,"actual_runtime_artifact":ARCHIVE,
        "actual_result":RESULT,"actual_custody":CUSTODY,"prior_source_commit":PRIOR,"prior_source_manifest":PRIOR_MANIFEST,
        "unchanged_source_refs":refs,"changed_sources":{name:pin(files[name]) for name in sorted(CHANGED)},
        "linked_source_pins":cust["linked_source_pins"],"retained_native_observations":OBS,"queries":14,
        "native_reference_prior_mismatch_count":2,"generated_methods":result["generated_methods"],"generated_get16_cuts":result["generated_get16_cuts"],
        "explicit_hand_cuts":result["explicit_hand_cuts"],"existing_alias_and_counter_assertions_retained":True,"other_hand_read16_sites_unchanged":True,
        "hand_storage_and_selected_final_block_remain":True,"error_read_unentered":True,"same_live_complete_Node":True,
        "general_application_authority":False,"historical_compiler_native_writer_replayed":False,"private_observation_export":False,
        "modes":{mode:{"linked_local_sources":19,"retained_linked_minlz_count":50,"dep_info":result["rust"][mode]["dep_info"]} for mode in ("debug","release")}}
def verify(files,expected,raw_manifest,new_files):
    manifest=json.loads(raw_manifest)
    need(set(new_files)==set(manifest["changed_sources"])==CHANGED,"different changed public source roster")
    for name,raw in new_files.items():
        need(list(pin(raw))==manifest["changed_sources"][name]==manifest["linked_source_pins"][name],"different candidate changed source pin")
        need(raw==files[name],"different exact immutable actual changed source bytes "+name)
    need(raw_manifest==canonical(expected),"different exact actual compact changed-source manifest or immutable prior refs")
def main():
    p=argparse.ArgumentParser(description=__doc__)
    for name in ("archive","prior","snapshot"):p.add_argument("--"+name,type=Path,required=True)
    a=p.parse_args()
    need(a.snapshot.is_absolute() and a.snapshot.resolve(strict=True)==a.snapshot and a.snapshot.is_dir() and
         {p.name for p in a.snapshot.iterdir()}==CHANGED|{"manifest.json"},"different exact minimal changed source snapshot")
    files,result,cust=archive_source(a.archive);refs=previous_refs(a.prior,files,cust);expected=manifest_for(files,result,cust,refs)
    new={name:physical(a.snapshot/name) for name in CHANGED};raw=physical(a.snapshot/"manifest.json")
    verify(files,expected,raw,new)
    fake=dict(new);name="lower_adapter.rs";fake[name]+=b"\n"
    changed=json.loads(raw);changed["changed_sources"][name]=pin(fake[name]);changed["linked_source_pins"][name]=pin(fake[name])
    try:verify(files,expected,canonical(changed),fake)
    except ValueError as e:need("immutable actual changed source bytes" in str(e),"copied changed source refused at different boundary")
    else:raise ValueError("copied changed source rehash accepted")
    changed=json.loads(raw);changed["other_hand_read16_sites_unchanged"]=False
    try:verify(files,expected,canonical(changed),new)
    except ValueError as e:need("compact changed-source manifest" in str(e),"copied false-scope manifest refused at different boundary")
    else:raise ValueError("copied false hand-read scope accepted")
    print("RG_COMPOSED_GET16_DURABLE_VERIFIED "+json.dumps({"archive":ARCHIVE,"manifest":pin(raw),"changed_sources":expected["changed_sources"],
        "immutable_prior_source_refs":len(refs),"native_reference_rows":14,"native_reference_observations":OBS,
        "copied_source_and_recomputed_manifest_refused":True,"copied_false_scope_refused":True,"compiler_native_rust_executed":False},sort_keys=True),flush=True)
if __name__=="__main__":main()
