#!/usr/bin/env python3
"""Pure extraction of exact linked source from the successful composed lower-search artifact."""
import argparse,base64,hashlib,io,json,re,stat,zipfile
from pathlib import Path,PurePosixPath
ACTUAL=(171813,"d68aec942eb64a255a3f83203eb1efe20064843a636e94db348874fdd653d1c5")
LOWER=(152614,"20393c4cbd369c1130bedcd677a3ceaf3d70c773cd6daf64e9b70eca711e6fc8")
COMPARE=(144991,"b2d016e82c4fb7235e900c370ebb7ccfbbad1b590cfcdf84c2d08eff605528b5")
NATIVE=(110537,"24bb21f20f23c4b50a349277d8017a5bb556442fdfd6120ff1b2480613005db8")
OBS=(4529,"8319dae63bb627fc04ac2a5135a714384c70e593143b942379aafcb2aa32f5f0")
COMPARE_OBS=(14985,"7b451cb842b12524c8b37fe71e82188b7e5c54ebbfcd09e37434bfa38f2615db")
PARENT="28f3b1eec7537f7f538c7ab649b8dd47eed28292"
SOURCES=("root.rs","metadata_root.rs","go_memory_types.rs","go_root_cut_abi.rs","metadata_cut_abi.rs","lower_adapter.rs","leaf_compare_root.rs","leaf_compare_types.rs")
RUNTIME=("go_memory.rs","go_callable.rs")
LINKED=json.loads('{"codec.rs":[4903,"15a2277e8537a34915a109bec97e27c6ab3991b9bd92aa014e2f771cf1c1c527"],"go_callable.rs":[4908,"c762a4579af4355b5392d1b4ba2e1aa5988bc5bfdd454cc69955a17d41544a90"],"go_memory.rs":[29410,"5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523"],"go_memory_types.rs":[1717,"0c8f326754568eff741a602bd0741645a597afa5799da2df7c86758edefb9ba9"],"go_native_local_inventory.rs":[22545,"ddce459b8edfb6ee41828bed2c9c48b370a6cc86524d46bb90f6891d4156c40f"],"go_root_cut_abi.rs":[898,"3f229cf1f5dfa2a0aa128b077dfaedf0e4214369a99ce7cfce92e26a2e3ec0d5"],"leaf_compare_root.rs":[36028,"ba46129af92c64b0ce4837a2cbb118677a81922a58bb9b3e5573763ffda610a1"],"leaf_compare_types.rs":[82,"58a6544b8fe85733bf83a2e4f411eb59bc356ebf6443a0623b84217061c0025d"],"leaf_read.rs":[8148,"9f8456d00e5cf54c23610f31387c527fe74d52ca78f79136b71cb53c50271120"],"lower_adapter.rs":[12851,"14b0be28b8b0578a2d551f1325cb1c050f01059acbbe6f63a1752913f4081283"],"main.rs":[651,"ad66e6d6d94508087e60b921a26ec00dfa8a1920c3ec72c55170cb7b8bed4946"],"metadata_cut_abi.rs":[391,"3255279627e42e3ef3a74f1c9dd2d48bf70e143a99bcc74facca11a9349bfe4a"],"metadata_root.rs":[15059,"c0b7d5a7a1d47f60e0f5bb8aa1b4f7dd23386018e8ee8aebc86a6c8bba6d3be0"],"reader.rs":[39444,"431be556ae918a5c2158f086ff83945c93bb7bc5da804f5b82249d7bf2b72c51"],"root.rs":[23289,"3dac51c53128a5604ab63ac6b9a2fd8432834cf3b137aa53187ca81eaf0e67f9"],"root_read.rs":[7974,"4c0e22db5c70b71a33d25033cf083a1cf36ae6091ca14d84382f440f4ef3fc9e"],"root_v1.rs":[10265,"874f0d340a9a60aa23e560934755a3cdd720866f644f0cf8fbb864e3184633c1"],"vlog_read.rs":[22181,"05fd498359d174cd3f2d2fba3f45d5d6dceb1bf20288f6d0f3b3898157340a9b"]}')
CUTS=["Count","leafEntryRevisions","getUint16At","selected final BlockWithMeta","ErrCorruptedNode nilness"]
METHODS=["Node.searchLeafColumnarPrefixV2","Node.leafColumnarPrefixV2EnsureMeta","compareLeafKey"]
OLD=b"match left.to_vec().cmp(&right.to_vec()){std::cmp::Ordering::Less=>-1,std::cmp::Ordering::Equal=>0,std::cmp::Ordering::Greater=>1}"
NEW=b"crate::leaf_compare_root::s_1_g_compareLeafKey(left,right)"
OLD_NS=b"crate::go_memory_types::"
NEW_NS=b"crate::leaf_compare_types::"
def need(ok,msg):
    if not ok:raise ValueError(msg)
def sha(raw):return hashlib.sha256(raw).hexdigest()
def pin(raw):return (len(raw),sha(raw))
def read_zip(path,expected,count):
    need(path.is_absolute() and path.resolve(strict=True)==path and path.is_file() and path.stat().st_size==expected[0],"different exact retained source archive path/extent")
    with path.open("rb") as f:raw=f.read(expected[0]+1)
    need(pin(raw)==expected,"different immutable retained source archive bytes")
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        rows=z.infolist()
        need(len(rows)==count and len({r.filename for r in rows})==count and
            all(not r.is_dir() and stat.S_IFMT(r.external_attr>>16) in (0,stat.S_IFREG) and not(r.flag_bits&1) and
                0<=r.file_size<=8<<20 and not PurePosixPath(r.filename).is_absolute() and ".." not in PurePosixPath(r.filename).parts and
                r.filename==PurePosixPath(r.filename).as_posix() and "\\" not in r.filename for r in rows) and
            sum(r.file_size for r in rows)<=32<<20,"different actual bounded regular source archive roster")
        out={r.filename:z.read(r) for r in rows}
        need(all(len(out[r.filename])==r.file_size for r in rows),"different actual archive member bytes")
    return out

def qualified(actual,lower,compare,native):
    result=json.loads(actual["RESULT.json"])
    need(pin(actual["RESULT.json"])==(3759,"09d1bfdc499f108fe6ffe76a7663c28962d55091fc15d2c34ee537f5aac94a59") and
        result["status"]=="PASS" and result["native_rows"]==14 and result["native_reference_prior_mismatch_count"]==2 and
        result["new_native_executed"] is False and result["historical_compiler_native_writer_replayed"] is False and
        result["rust_modes_executed"]==["debug","release"] and result["generated_methods"]==METHODS and result["explicit_hand_cuts"]==CUTS and
        result["same_live_complete_Node"] is True and result["source_namespace_inverse"] is True and result["error_read_unentered"] is True and
        result["hand_selected_final_block_and_storage_remain"] is True and result["general_application_authority"] is False and
        tuple(result["retained_native_observations"])==OBS and result["linked_source_pins"]==LINKED,
        "different exact actual composed qualification")
    old_result=json.loads(lower["proof/RESULT.json"])
    cmp_result=json.loads(compare["RESULT.json"])
    need(old_result["status"]=="PASS" and old_result["native_rows"]==14 and old_result["new_native_executed"] is False and
         old_result["generated_methods"]==METHODS[:2] and old_result["explicit_hand_cuts"]==CUTS[:3]+["selected lexicographic compareLeafKey"]+CUTS[3:] and
         tuple(old_result["retained_native_observations"])==OBS and cmp_result["status"]=="PASS" and
         pin(compare["RESULT.json"])==(2850,"a546bde692463d24a1a62aa9aeacbd2e8c6f46be1d4209df3d793cae2e5f970e") and
         cmp_result["actual_real_key_rows"]==478 and cmp_result["derived_rows"]==94 and cmp_result["native_original_executed"] is True and
         tuple(cmp_result["observations"])==COMPARE_OBS,"different exact prior lower/compare runtime qualification")
    transcript=native["native-original.stderr"]
    need(native["native-original.stdout"]==b"" and pin(transcript)==OBS and transcript.count(b"\n")==31 and
         transcript.endswith(b"summary rows=14 prior_mismatch=2 decoded_mismatch=0 data_mismatch=0 errors=0\n"),
         "different exact actual native reference transcript")
    cmp_obs=compare["native-original.stderr"]
    need(compare["native-original.stdout"]==b"" and pin(cmp_obs)==COMPARE_OBS and len(cmp_obs.splitlines())==572,
         "different exact original comparator native observations")
    cust=json.loads(actual["generated-compare-composition-custody.json"])
    need(cust["adapter_inverse_exact"] is True and cust["comparator_namespace_inverse"] is True and cust["copied_unrelated_adapter_change_refused"] is True and
         cust["typed_cut_abi"]=="cut_34(Slice<u8>, Slice<u8>) -> i64" and cust["direct_generated_symbol"]=="s_1_g_compareLeafKey" and
         cust["hand_selected_final_block_retained"] is True,"different actual source seam custody")
    prior={name:lower["rust-live/src/"+name] for name in SOURCES[:6]}
    need(cust["lower_original_sources"]=={name:list(pin(raw)) for name,raw in prior.items()} and
         cust["original_compare"]==list(pin(compare["root.rs"])) and cust["compare_types"]==list(pin(compare["go_memory_types.rs"])),
         "different actual prior source pin join")
    source={name:actual[name] for name in SOURCES}
    for name in SOURCES[:5]:need(source[name]==prior[name],"different previously linked original source "+name)
    adapter=source["lower_adapter.rs"]
    need(prior["lower_adapter.rs"].count(OLD)==1 and adapter.count(NEW)==1 and OLD not in adapter and
         adapter.replace(NEW,OLD,1)==prior["lower_adapter.rs"] and b"fn cut_34(left:Slice<u8>,right:Slice<u8>)->i64{" in adapter and
         b"add(3);require_restart_key(&left);require_query(&right);" in adapter and b"v[3]>=3&&v[3]<=4" in adapter and
         b"assert_eq!(v[2],3*v[3]);" in adapter,"different exact sole typed adapter substitution/inverse")
    comp=source["leaf_compare_root.rs"]
    need(compare["root.rs"].count(OLD_NS)==48 and comp.count(NEW_NS)==48 and OLD_NS not in comp and
         comp.replace(NEW_NS,OLD_NS)==compare["root.rs"] and comp.startswith(b"pub fn s_1_g_compareLeafKey(") and
         source["leaf_compare_types.rs"]==compare["go_memory_types.rs"] and
         cust["isolated_compare"]==list(pin(comp)),"different exact comparator source namespace inverse")
    for name in RUNTIME:
        need(actual[name]==compare[name] and list(pin(actual[name]))==LINKED[name]==cust["shared_runtime"][name],
             "different exact linked shared ordinary runtime "+name)
    for name,raw in source.items():need(list(pin(raw))==LINKED[name],"different exact actual linked public source bytes "+name)
    dep_rows=json.loads(actual["rust-source-dependency-custody.json"])["source"]
    linked={key[4:]:value for key,value in dep_rows.items() if key.startswith("src/")}
    need(linked==LINKED and len(linked)==18,"different exact actual linked source custody")
    old_dep=json.loads(lower["proof/rust-source-dependency-custody.json"])["source"]
    old_linked={key[4:]:value for key,value in old_dep.items() if key.startswith("src/")}
    need(set(old_linked)==set(LINKED)-set(SOURCES[-2:]) and len(old_linked)==16 and
         {name for name in old_linked if old_linked[name]!=LINKED[name]}=={"lower_adapter.rs","main.rs"},
         "different exactly unchanged fourteen linked sources")
    build=json.loads(actual["exact-build-definition-custody.json"])
    need(build["only_source_count_changed"]==[16,18] and build["exact_definition_inverse"] is True,"different exact build source census scope")
    modes={}
    for mode in ("debug","release"):
        tag="rust-"+mode+"-lower-search"
        status=json.loads(actual[tag+".status.json"]);stdout=actual[tag+".stdout"];stderr=actual[tag+".stderr"]
        need(status["exit"]==0 and stdout==b"" and stderr==transcript==lower["proof/"+tag+".stderr"] and
             lower["proof/"+tag+".stdout"]==b"" and tuple(status["stdout"])==pin(stdout) and tuple(status["stderr"])==OBS and
             compare["rust-"+mode+"-compare.stdout"]==b"" and compare["rust-"+mode+"-compare.stderr"]==cmp_obs,
             "different exact actual composed/prior native and Rust outputs")
        dep=actual["rust-"+mode+".d"]; row=result["rust"][mode]
        names={m.decode() for m in re.findall(rb"/rust-live/src/([A-Za-z0-9_]+\.rs)(?:\s|$)",dep)}
        need(names==set(LINKED) and row["source_prerequisites"]==18 and row["minlz_prerequisites"]==50 and tuple(row["dep_info"])==pin(dep),
             "different actual composed linked source census")
        modes[mode]={"status":0,"stdout":pin(stdout),"stderr":pin(stderr),"linked_local_sources":18,"retained_linked_minlz_count":50,"dep_info":pin(dep)}
    return source,{"schema":"bounded_lower_generated_compare_source_v1","qualified_commit":PARENT,
        "actual_runtime_artifact":ACTUAL,"prior_lower_runtime_artifact":LOWER,"prior_comparator_runtime_artifact":COMPARE,"retained_native_artifact":NATIVE,
        "sources":{name:pin(raw) for name,raw in source.items()},"linked_source_pins":LINKED,"modes":modes,
        "prior_original_comparator_source":pin(compare["root.rs"]),"prior_hand_adapter":pin(prior["lower_adapter.rs"]),
        "retained_native_observations":OBS,"queries":14,"prior_oracle_mismatches":2,"decoded_data_error_mismatches":0,
        "generated_methods":METHODS,"explicit_hand_cuts":CUTS,"generated_comparator_cut":"cut_34","adapter_inverse_exact":True,
        "comparator_namespace_inverse":True,"same_live_complete_Node":True,"hand_selected_final_block_and_storage_remain":True,
        "error_read_unentered":True,"general_application_authority":False,"historical_compiler_native_writer_replayed":False,
        "compiler_native_rust_executed_in_extraction":False}
def main():
    p=argparse.ArgumentParser(description=__doc__)
    for name in ("actual","lower","compare","native"):p.add_argument("--"+name,type=Path,required=True)
    a=p.parse_args()
    actual=read_zip(a.actual,ACTUAL,49);lower=read_zip(a.lower,LOWER,47);compare=read_zip(a.compare,COMPARE,53);native=read_zip(a.native,NATIVE,22)
    source,manifest=qualified(actual,lower,compare,native)
    print("RG_COMPOSED_DURABLE_MANIFEST "+json.dumps(manifest,sort_keys=True,separators=(",",":")),flush=True)
    for name in SOURCES:
        raw=source[name];total=(len(raw)+3071)//3072
        need(0<total<=16,"different bounded public source chunk count")
        for i in range(total):
            part=raw[i*3072:(i+1)*3072]
            print("RG_COMPOSED_DURABLE_CHUNK "+json.dumps({"name":name,"index":i,"total":total,"whole":pin(raw),"chunk":pin(part),"base64":base64.b64encode(part).decode()},sort_keys=True,separators=(",",":")),flush=True)
if __name__=="__main__":main()
