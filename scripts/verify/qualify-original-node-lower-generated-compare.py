#!/usr/bin/env python3
"""First Rust-only generated lower+metadata+actual leaf comparator composition.
Retained actual original native reference; no original compiler, Writer or
old native workload replay. The selected final-block hand cut remains explicit.
"""
import argparse,hashlib,importlib.util,inspect,json,re
from pathlib import Path
LOWER_RUNTIME=(152614,"20393c4cbd369c1130bedcd677a3ceaf3d70c773cd6daf64e9b70eca711e6fc8")
COMPARE_RUNTIME=(144991,"b2d016e82c4fb7235e900c370ebb7ccfbbad1b590cfcdf84c2d08eff605528b5")
COMPARE_RESULT=(2850,"a546bde692463d24a1a62aa9aeacbd2e8c6f46be1d4209df3d793cae2e5f970e")
COMPARE_OBS=(14985,"7b451cb842b12524c8b37fe71e82188b7e5c54ebbfcd09e37434bfa38f2615db")
COMPARE_SOURCE={"root.rs":(35884,"56b49512c703c4c8c9452746e1906c61406dafd4566f29e660689b123224bbb7"),
                "go_memory_types.rs":(82,"58a6544b8fe85733bf83a2e4f411eb59bc356ebf6443a0623b84217061c0025d")}
DURABLE_HEAD="b1a3a44489bf1b5082272cac464984a07d44dadd"
DURABLE_TREE="cd3c3c07631b2bb4aaab5e7624e252ab041e011e"
DURABLE_MANIFEST=(4609,"6999b3c6fcea27bd25365f79d79a6b1ddb4182be0b5edce3fa4c45b3397a5406")
DURABLE_PATH="evidence/treedb-original-lower-leaf-search/"
PRIOR_HEAD="1ad26b859737c90b58f2a090293f5f10331e87cb"
PRIOR_TREE="6a3122dbad9e9ec1cb6f9dce563abd2c9bac643e"
PRIOR_DRIVER="4841b3b9e45d30c3a9d81988c77e93ee621a1b50"
PRIOR_RETAINED="f9887cf1271fecadf5030faf3a1662b330f62bff"
PRIOR_DIAGNOSTIC="11db2ce7d00c0b91ba698af93eeea1d5f96b2edb"
OLD_COMPARE=b"match left.to_vec().cmp(&right.to_vec()){std::cmp::Ordering::Less=>-1,std::cmp::Ordering::Equal=>0,std::cmp::Ordering::Greater=>1}"
NEW_COMPARE=b"crate::leaf_compare_root::s_1_g_compareLeafKey(left,right)"
OLD_NAMESPACE=b"crate::go_memory_types::"
NEW_NAMESPACE=b"crate::leaf_compare_types::"

def exact_module(path,name,digest):
    raw=path.read_bytes()
    if path.is_symlink() or hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\x00"+raw).hexdigest()!=digest:raise ValueError("different exact prior definition-only helper "+name)
    spec=importlib.util.spec_from_file_location(name,path)
    if spec is None or spec.loader is None:raise ValueError("unavailable prior definition-only helper")
    module=importlib.util.module_from_spec(spec);spec.loader.exec_module(module)
    if path.read_bytes()!=raw:raise ValueError("changed exact prior definition-only helper")
    return module

def retained_lower(prior,durable,archive,expected):
    require,pin=prior.require,prior.pin
    raw=prior.tracked(durable,DURABLE_PATH+"manifest.json","c331315f3bf4dd6f072d2bba1a012e61b37793cf")
    require(tuple(pin(raw))==DURABLE_MANIFEST,"different actual durable lower source manifest")
    manifest=json.loads(raw)
    require(manifest["qualified_commit"]==PRIOR_HEAD and tuple(manifest["actual_runtime_artifact"])==LOWER_RUNTIME and
        tuple(manifest["retained_native_observations"])==tuple(pin(expected)) and manifest["queries"]==14 and
        manifest["generated_methods"]==["Node.searchLeafColumnarPrefixV2","Node.leafColumnarPrefixV2EnsureMeta"] and
        manifest["explicit_hand_cuts"]==["Count","leafEntryRevisions","getUint16At","selected lexicographic compareLeafKey","selected final BlockWithMeta","ErrCorruptedNode nilness"] and
        manifest["same_complete_live_Node"] is True and manifest["metadata_module_inverse"] is True and manifest["shared_nilness_only_carrier"] is True,
        "different actual independently qualified lower source/hand boundary")
    files=prior.read_zip(archive,LOWER_RUNTIME,max_members=47)
    require(len(files)==47 and "proof/RESULT.json" in files,"different exact prior lower runtime archive roster")
    result=json.loads(files["proof/RESULT.json"])
    require(result["status"]=="PASS" and result["new_native_executed"] is False and
        result["historical_compiler_native_writer_replayed"] is False and result["native_rows"]==14 and
        result["rust_modes_executed"]==["debug","release"] and result["generated_methods"]==manifest["generated_methods"] and
        result["explicit_hand_cuts"]==manifest["explicit_hand_cuts"] and tuple(result["retained_native_observations"])==tuple(pin(expected)),
        "different actual prior generated lower native reference")
    for mode in ("debug","release"):
        require(files["proof/rust-"+mode+"-lower-search.stdout"]==b"" and files["proof/rust-"+mode+"-lower-search.stderr"]==expected and
            manifest["modes"][mode]["status"]==0 and manifest["modes"][mode]["linked_local_sources"]==16 and manifest["modes"][mode]["linked_minlz_sources"]==50,
            "different exact prior actual lower Rust/native transcript")
    names={"root.rs","metadata_root.rs","go_memory_types.rs","go_root_cut_abi.rs","metadata_cut_abi.rs","lower_adapter.rs"}
    require(set(manifest["sources"])==names and len(manifest["linked_source_pins"])==16,"different exact durable lower source roster")
    sources={}
    for name in names:
        body=prior.tracked(durable,DURABLE_PATH+name)
        require(body==files["rust-live/src/"+name] and tuple(pin(body))==tuple(manifest["sources"][name])==tuple(manifest["linked_source_pins"][name]),
            "different immutable actual lower durable source bytes: "+name)
        sources[name]=body
    return sources,manifest

def retained_compare(prior,archive,manifest):
    require,pin=prior.require,prior.pin
    files=prior.read_zip(archive,COMPARE_RUNTIME,max_members=53)
    require(len(files)==53 and tuple(pin(files["RESULT.json"]))==COMPARE_RESULT,"different exact actual original comparator archive RESULT")
    result=json.loads(files["RESULT.json"])
    require(result["status"]=="PASS" and result["original_method"]=="compareLeafKey" and result["actual_real_key_rows"]==478 and
        result["derived_rows"]==94 and result["native_original_executed"] is True and result["rust_modes_executed"]==["debug","release"] and
        tuple(result["observations"])==COMPARE_OBS and result["old_native_lower_or_writer_replayed"] is False and
        result["original_compiler_replayed"] is False and result["new_stock_provider"] is False and result["general_application_authority"] is False,
        "different actual independently qualified original comparator runtime scope")
    native=files["native-original.stderr"]
    require(files["native-original.stdout"]==b"" and tuple(pin(native))==COMPARE_OBS and len(native.splitlines())==572,
        "different exact native actual original comparator observations")
    for mode in ("debug","release"):
        require(files["rust-"+mode+"-compare.stdout"]==b"" and files["rust-"+mode+"-compare.stderr"]==native and
            result["rust"][mode]["source_prerequisites"]==5 and tuple(result["rust"][mode]["observations"])==COMPARE_OBS,
            "different exact prior original comparator actual Rust/native parity")
    for name,want in COMPARE_SOURCE.items():require(tuple(pin(files[name]))==want,"different exact actual comparator source pin")
    runtime={name:files[name] for name in ("go_memory.rs","go_callable.rs")}
    require(all(tuple(pin(raw))==tuple(manifest["linked_source_pins"][name]) for name,raw in runtime.items()),
        "different shared exact ordinary runtime source between comparator and lower")
    return files["root.rs"],files["go_memory_types.rs"],runtime

def compose(prior,lower,compare,types_source,runtime,proof):
    require,pin=prior.require,prior.pin
    old=lower["lower_adapter.rs"]
    require(old.count(OLD_COMPARE)==1 and NEW_COMPARE not in old and
        b"fn cut_34(left:Slice<u8>,right:Slice<u8>)->i64{" in old and
        b"add(3);require_restart_key(&left);require_query(&right);" in old,
        "different exact prior handwritten comparator cut/typed ABI")
    new=old.replace(OLD_COMPARE,NEW_COMPARE,1)
    def adapter_inverse(candidate):
        require(candidate.count(NEW_COMPARE)==1 and OLD_COMPARE not in candidate and candidate.replace(NEW_COMPARE,OLD_COMPARE,1)==old,
            "different exact sole generated comparator adapter substitution")
    adapter_inverse(new)
    wrong=new.replace(b"add(4);require_live",b"add(5);require_live",1)
    require(wrong!=new,"missing adjacent copied adapter control")
    try:adapter_inverse(wrong)
    except ValueError:pass
    else:raise ValueError("accepted copied unrelated lower cut mutation")
    # Both programs independently use local Record_9; one is the complete
    # Node, the other only the checked stateless stock endian record.
    require(types_source==b"#[allow(non_camel_case_types)]\n#[derive(Clone, Default)]\npub struct Record_9 {\n}\n\n",
        "different exact stateless comparator record source shape")
    require(b"pub struct Record_9 {" in lower["go_memory_types.rs"] and lower["go_memory_types.rs"]!=types_source and
        compare.startswith(b"pub fn s_1_g_compareLeafKey(") and NEW_NAMESPACE not in compare and compare.count(OLD_NAMESPACE)>0 and
        set(re.findall(rb"crate::go_memory_types::([A-Za-z0-9_]+)",compare))=={b"Record_9"} and
        compare.count(b"Record_9")==compare.count(OLD_NAMESPACE),
        "different exact isolated original comparator stateless type namespace")
    moved=compare.replace(OLD_NAMESPACE,NEW_NAMESPACE)
    require(OLD_NAMESPACE not in moved and moved.replace(NEW_NAMESPACE,OLD_NAMESPACE)==compare,
        "different exact comparator module namespace inverse")
    generated={**lower,**runtime,"lower_adapter.rs":new,"leaf_compare_root.rs":moved,"leaf_compare_types.rs":types_source}
    require(len(generated)==10,"different exact retained lower/comparator generated/runtime source roster")
    for name,raw in generated.items():prior.write(proof/name,raw)
    prior.jsonfile(proof/"generated-compare-composition-custody.json",{"lower_original_sources":{k:pin(v) for k,v in lower.items()},
        "original_compare":pin(compare),"isolated_compare":pin(moved),"compare_types":pin(types_source),"shared_runtime":{k:pin(v) for k,v in runtime.items()},
        "adapter_inverse_exact":True,"copied_unrelated_adapter_change_refused":True,"comparator_namespace_inverse":True,
        "typed_cut_abi":"cut_34(Slice<u8>, Slice<u8>) -> i64","direct_generated_symbol":"s_1_g_compareLeafKey",
        "hand_selected_final_block_retained":True})
    return generated

def selected_build(prior):
    # Reuse the exact previously qualified definition, retaining every
    # storage/dependency/linker/runtime/observation check. The only
    # changed bound is the exact linked-source count for the two extra
    # isolated generated comparator modules. No main or native helper
    # is invoked from a prior workflow.
    source=inspect.getsource(prior.build_and_run)
    old="len(paths)==16";new="len(paths)==18"
    prior.require(source.count(old)==1 and new not in source,"different exact prior linked source census definition")
    changed=source.replace(old,new,1)
    prior.require(changed.replace(new,old,1)==source,"different exact linked census definition inverse")
    namespace=dict(vars(prior));exec(compile(changed,"<qualified lower build with exact eighteen linked paths>","exec"),namespace)
    return namespace["build_and_run"],prior.pin(source.encode()),prior.pin(changed.encode())

def linked_custody(prior,work,generated,manifest):
    src=work/"rust-live/src";require,pin=prior.require,prior.pin
    require({p.name for p in src.iterdir()}==set(manifest["linked_source_pins"])|{"leaf_compare_root.rs","leaf_compare_types.rs"},
        "different exact actual eighteen linked source files")
    old_pins=manifest["linked_source_pins"]
    for name,want in old_pins.items():
        raw=prior.physical(src/name)
        if name=="lower_adapter.rs":
            require(raw==generated[name] and tuple(pin(raw.replace(NEW_COMPARE,OLD_COMPARE,1)))==tuple(want),"different linked exact original adapter inverse")
        elif name=="main.rs":
            for module in (b"mod leaf_compare_root;\n",b"mod leaf_compare_types;\n"):
                require(raw.count(module)==1,"different exact additional generated module declaration")
                raw=raw.replace(module,b"",1)
            require(tuple(pin(raw))==tuple(want),"different exact original linked main inverse")
        else:require(tuple(pin(raw))==tuple(want),"changed previously qualified linked source "+name)
    for name in ("leaf_compare_root.rs","leaf_compare_types.rs"):
        require(prior.physical(src/name)==generated[name],"different linked isolated comparator source")
    return {p.name:pin(prior.physical(p)) for p in sorted(src.iterdir())}

def main():
    p=argparse.ArgumentParser(description=__doc__)
    for name in ("repo","prior-repo","durable","original","minlz","writer","lower-runtime","compare-runtime","native-diagnostic","work"):
        p.add_argument("--"+name,type=Path,required=True)
    a=p.parse_args()
    for path in (a.repo,a.prior_repo,a.durable,a.original,a.minlz,a.writer,a.lower_runtime,a.compare_runtime,a.native_diagnostic):
        if not path.is_absolute() or path.resolve(strict=True)!=path:raise ValueError("different physical composition input")
    prior=exact_module(a.prior_repo/"scripts/verify/qualify-original-node-lower-search-live.py","qualified_lower_storage_build_definitions",PRIOR_DRIVER)
    replay=exact_module(a.prior_repo/"scripts/verify/qualify-original-node-lower-retained-native-rust.py","qualified_retained_native_reference_definition",PRIOR_RETAINED)
    diag=exact_module(a.prior_repo/"scripts/verify/measure-original-node-lower-native-diagnostic.py","qualified_actual_native_diagnostic_definition",PRIOR_DIAGNOSTIC)
    require=prior.require;old=prior.old
    def custody():
        for repo,head,tree in ((a.prior_repo,PRIOR_HEAD,PRIOR_TREE),(a.durable,DURABLE_HEAD,DURABLE_TREE),
            (prior.fifth_repo,prior.FIFTH_COMMIT,prior.FIFTH_TREE),(prior.compare_repo,prior.COMPARE_HEAD,prior.COMPARE_TREE),(a.original,old.ORIGINAL,old.ORIGINAL_TREE)):
            prior.source_pin(repo,head,tree)
    custody()
    work=a.work;require(work.is_absolute() and work.parent.resolve(strict=True)==work.parent and not work.exists(),"different fresh Rust-only composition work")
    work.mkdir();proof=work/"proof";proof.mkdir();db=work/"db"
    outcome={"status":"failed","new_native_executed":False,"historical_compiler_native_writer_replayed":False,"rust_modes_executed":[]}
    try:
        expected,native=replay.retained_native(prior,diag,a.native_diagnostic)
        lower,manifest=retained_lower(prior,a.durable,a.lower_runtime,expected)
        compare,types_source,runtime=retained_compare(prior,a.compare_runtime,manifest)
        generated=compose(prior,lower,compare,types_source,runtime,proof)
        build,original_definition,new_definition=selected_build(prior)
        prior.jsonfile(proof/"exact-build-definition-custody.json",{"prior":original_definition,"adapted":new_definition,
            "only_source_count_changed":[16,18],"exact_definition_inverse":True})
        old.restore_db(a.writer,db,proof)
        print("RETAINED ORIGINAL NATIVE LOWER QUERY OBSERVATIONS:\n"+expected.decode(),end="",flush=True)
        results=build(a.repo,a.original,a.minlz,work,db,proof,generated,expected)
        linked=linked_custody(prior,work,generated,manifest)
        require(set(results)=={"debug","release"} and all(results[m]["source_prerequisites"]==18 and results[m]["minlz_prerequisites"]==50 for m in results),
            "different actual linked lower plus generated comparator source/dependency count")
        for mode in ("debug","release"):
            require(prior.physical(proof/("rust-"+mode+"-lower-search.stderr"))==expected and
                    prior.physical(proof/("rust-"+mode+"-lower-search.stdout"))==b"","different actual original lower native transcript with generated comparator")
            print("ACTUAL "+mode+" GENERATED LOWER + METADATA + LEAF COMPARATOR:\n"+expected.decode(),end="",flush=True)
        old.check_db(db);custody()
        require(tuple(prior.pin(prior.physical(a.lower_runtime)))==LOWER_RUNTIME and tuple(prior.pin(prior.physical(a.compare_runtime)))==COMPARE_RUNTIME and
            tuple(prior.pin(prior.physical(a.native_diagnostic)))==replay.DIAGNOSTIC_ARTIFACT,"changed exact authenticated prior archives")
        outcome.update({"status":"PASS","retained_native_observations":prior.pin(expected),"native_rows":14,"rust_modes_executed":["debug","release"],"rust":results,
            "generated_methods":["Node.searchLeafColumnarPrefixV2","Node.leafColumnarPrefixV2EnsureMeta","compareLeafKey"],
            "explicit_hand_cuts":["Count","leafEntryRevisions","getUint16At","selected final BlockWithMeta","ErrCorruptedNode nilness"],
            "generated_comparator_cut":"cut_34 direct exact generated symbol only; existing per-query call counters 3-4",
            "same_live_complete_Node":True,"source_namespace_inverse":True,"linked_source_pins":linked,"native_reference_prior_mismatch_count":2,
            "hand_selected_final_block_and_storage_remain":True,"error_read_unentered":True,"general_application_authority":False})
    except Exception as error:
        raw=str(error).encode(errors="replace")
        outcome["failure"]={"bytes":len(raw),"sha256":hashlib.sha256(raw).hexdigest(),"excerpt":raw[:4096].decode(errors="replace"),"truncated":len(raw)>4096}
        raise
    finally:
        if outcome["status"]!="PASS":
            rows=[];logs=sorted(proof.glob("*.stderr"))
            for path in logs[:32]:
                require(path.resolve(strict=True)==path and path.is_file(),"different private failure stream path")
                digest=hashlib.sha256();n=0;excerpt=b""
                with path.open("rb") as stream:
                    for chunk in iter(lambda:stream.read(65536),b""):
                        n+=len(chunk);digest.update(chunk)
                        if len(excerpt)<4096:excerpt=(excerpt+chunk)[:4096]
                rows.append({"name":path.name,"bytes":n,"sha256":digest.hexdigest(),"excerpt":excerpt.decode(errors="replace"),"truncated":n>4096})
            prior.jsonfile(proof/"failure-diagnostics.json",{"streams":rows,"stream_count":len(logs),"truncated_stream_count":len(logs)>32})
        prior.jsonfile(proof/"RESULT.json",outcome);print("RG_ORIGINAL_LOWER_GENERATED_COMPARE "+json.dumps(outcome,sort_keys=True),flush=True)
if __name__=="__main__":main()
