#!/usr/bin/env python3
"""Pure source/ABI extraction from the exact successful bounded lower-search artifact.
No old compiler/native/Rust/writer replay. No raw DB/vendor/binary/transcript export.
"""
import argparse,base64,hashlib,io,json,re,stat,zipfile
from pathlib import Path,PurePosixPath
ACTUAL=(152614,"20393c4cbd369c1130bedcd677a3ceaf3d70c773cd6daf64e9b70eca711e6fc8")
LOWER=(311328,"0757558e5926af50dcb5b1bf2bc6623f4e76ea3ee2055483d94d865980f9f6f8")
META=(297801,"e04cbdcf22ef2a7d37ced31a4e783633d8d583c05d8b3c32753da4fd9a6153f5")
NATIVE=(110537,"24bb21f20f23c4b50a349277d8017a5bb556442fdfd6120ff1b2480613005db8")
OBS=(4529,"8319dae63bb627fc04ac2a5135a714384c70e593143b942379aafcb2aa32f5f0")
PARENT="1ad26b859737c90b58f2a090293f5f10331e87cb"
LOWER_ROOT="go.method/v1:treedb.dev/internal/node#Node.searchLeafColumnarPrefixV2"
META_ROOT="go.method/v1:treedb.dev/internal/node#Node.leafColumnarPrefixV2EnsureMeta"
LOWER_PINS={"rust_sha256":"3dac51c53128a5604ab63ac6b9a2fd8432834cf3b137aa53187ca81eaf0e67f9","rust_types_sha256":"0c8f326754568eff741a602bd0741645a597afa5799da2df7c86758edefb9ba9","cut_trait_sha256":"3f229cf1f5dfa2a0aa128b077dfaedf0e4214369a99ce7cfce92e26a2e3ec0d5"}
META_PINS={"rust_sha256":"ba2c5205724691bdd8d736c54446aaa81db6f19dafaa5fe17bec47b39f9780cd","rust_types_sha256":"cf1fdf336f6efc351571e1629dddbffbd11ad5a6ab0a6c1a2d16332d415f30c4","cut_trait_sha256":"b519f9b5e6b8a067c4795e79bcbe9d40c30000fd9f1d918e91230a7888187e0b"}
RUNTIME_PINS={"go_memory.rs":"5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523","go_callable.rs":"c762a4579af4355b5392d1b4ba2e1aa5988bc5bfdd454cc69955a17d41544a90"}
SOURCES=("root.rs","metadata_root.rs","go_memory_types.rs","go_root_cut_abi.rs","metadata_cut_abi.rs","lower_adapter.rs")
LINKED=set(SOURCES)|set(RUNTIME_PINS)|{"reader.rs","vlog_read.rs","codec.rs","leaf_read.rs","root_read.rs","root_v1.rs","go_native_local_inventory.rs","main.rs"}
CUTS=["Count","leafEntryRevisions","getUint16At","selected lexicographic compareLeafKey","selected final BlockWithMeta","ErrCorruptedNode nilness"]
ENUM=b"#[derive(Clone, Copy, Default)]\npub enum RootCutError { #[default] Nil, NonNil }\nimpl RootCutError { pub fn is_nil(self) -> bool { matches!(self, Self::Nil) } }\n"
REEXPORT=b"pub use crate::go_root_cut_abi::RootCutError;\n"
TEMPLATE="3ff5ee84b38ef3d4e24afc321db73060270a1f06"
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
def source_receipt(data,result_sha,diag_sha,root,pins):
    need(set(data)=={"RESULT.json","diagnostics.json","translate.stdout","translate.stderr"} and
         sha(data["RESULT.json"])==result_sha and sha(data["diagnostics.json"])==diag_sha,"different actual retained original source receipt")
    result=json.loads(data["RESULT.json"]);cmd=result["compiler"]
    need(cmd["status"]==2 and result["native_original_executed"] is False and result["rust_application_built_or_executed"] is False and
         all(cmd[k+"_sha256"]==sha(data["translate."+k]) and cmd[k+"_bytes"]==len(data["translate."+k]) for k in ("stdout","stderr")) and
         json.loads(data["translate.stderr"])==result["first_reject"],"different actual original source-only command receipt")
    ir=json.loads(data["diagnostics.json"])["archive_source_admission"]["diagnostic_checked_source"]["focused_source_calls"]["root_cut_local_ir"]
    f=ir["fragment"]
    need(ir["root"]==f["root"]==root and ir["status"]=="local_ir_checked" and f["status"]=="fragment_rendered" and f["full_root_control"] and
         f["error_nilness_only"] and not f["full_go_layout"] and not f["cut_implementation_authority"] and not f["application_authority"],"different actual retained private source scope")
    for k,d in (("rust_fragment","rust_sha256"),("rust_types","rust_types_sha256"),("cut_trait_rust","cut_trait_sha256")):
        need(f[d]==pins[d]==sha(f[k].encode()),"different original emitted source/ABI bytes "+k)
    need(len(f["runtime_assets"])==2 and {r["path"]:r["sha256"] for r in f["runtime_assets"]}==RUNTIME_PINS,"different emitted shared runtime source pins")
    return f
def joined_sources(lower,meta,template):
    def records(f):
        out={r["go_type"]:r for r in f["records"]}
        need(len(f["records"])==len(out)==3 and set(out)=={"treedb.dev/internal/node."+v for v in ("Node","leafEntryLayout","internalBaseDeltaMeta")},"different actual nominal Node record roster")
        return out
    lr,mr=records(lower),records(meta)
    for name,row in lr.items():
        other=mr[name]
        if name.endswith(".Node"):
            need((other["type_id"],other["rust_name"],row["type_id"],row["rust_name"],len(row["fields"]))==(5,"Record_5",9,"Record_9",23),"different exact Node alias and field roster")
            for k in ("go_type","go_file","go_sha256","go_start","go_end","declaration_sha256","disposition","fields"):
                need(row[k]==other[k],"different actual source Nominal Node field identity "+k)
        else:need(row==other,"different unchanged nested source record")
    lt=lower["rust_types"].encode();mt=meta["rust_types"].encode()
    need(b"Record_9" not in mt and b"Record_5" not in lt and mt.replace(b"Record_5",b"Record_9")==lt and lt.replace(b"Record_9",b"Record_5")==mt,"different exact type module alias/inverse")
    def relocate(raw):
        need(b"Record_5" in raw and b"Record_9" not in raw and b"crate::metadata_cut_abi" not in raw,"different old metadata namespace")
        new=raw.replace(b"Record_5",b"Record_9").replace(b"crate::go_root_cut_abi",b"crate::metadata_cut_abi")
        need(new.replace(b"Record_9",b"Record_5").replace(b"crate::metadata_cut_abi",b"crate::go_root_cut_abi")==raw,"different metadata relocation inverse")
        return new
    lt_abi=lower["cut_trait_rust"].encode();mt_abi=relocate(meta["cut_trait_rust"].encode())
    need(lt_abi.count(ENUM)==mt_abi.count(ENUM)==1 and REEXPORT not in mt_abi,"different exact shared nilness carrier")
    new_abi=mt_abi.replace(ENUM,REEXPORT,1)
    need(new_abi.replace(REEXPORT,ENUM,1)==mt_abi,"different shared nilness carrier inverse")
    lc={r["declaration"]["function"]:r["rust_name"] for r in lower["cuts"]};mc={r["declaration"]["function"]:r["rust_name"] for r in meta["cuts"]}
    need(lc=={"leafColumnarPrefixV2EnsureMeta":"cut_8","Count":"cut_11","searchLeafColumnarPrefixV2BlockWithMeta":"cut_19","getUint16At":"cut_28","compareLeafKey":"cut_34"} and
         set(mc)=={"Count","leafEntryRevisions","getUint16At"} and len(lower["error_read_cuts"])==len(meta["error_read_cuts"])==1 and
         lower["error_read_cuts"][0]["rust_name"]=="read_error_16","different exact direct cut ABI")
    need(hashlib.sha1(b"blob "+str(len(template)).encode()+b"\x00"+template).hexdigest()==TEMPLATE,"different selected hand adapter template")
    replacements={b"@META_COUNT@":mc["Count"].encode(),b"@META_REVISIONS@":mc["leafEntryRevisions"].encode(),b"@META_GET16@":mc["getUint16At"].encode(),
        b"@META_ERROR@":meta["error_read_cuts"][0]["rust_name"].encode(),b"@META_ROOT@":meta["rust_symbol"].encode(),
        b"@COMPARE_BODY@":b"match left.to_vec().cmp(&right.to_vec()){std::cmp::Ordering::Less=>-1,std::cmp::Ordering::Equal=>0,std::cmp::Ordering::Greater=>1}"}
    adapter=template
    for before,after in replacements.items():
        need(adapter.count(before)==1,"different unique selected hand ABI placeholder")
        adapter=adapter.replace(before,after,1)
    need(re.search(rb"@[A-Z_]+@",adapter) is None,"unresolved exact linked adapter source")
    return {"root.rs":lower["rust_fragment"].encode(),"metadata_root.rs":relocate(meta["rust_fragment"].encode()),"go_memory_types.rs":lt,
        "go_root_cut_abi.rs":lt_abi,"metadata_cut_abi.rs":new_abi,"lower_adapter.rs":adapter}
def qualified(actual,expected):
    result=json.loads(actual["proof/RESULT.json"])
    need(result["status"]=="PASS" and result["native_rows"]==14 and result["old_oracle_mismatches"]==2 and result["independently_decoded_native_mismatch"]==0 and
        result["new_native_executed"] is False and result["historical_compiler_native_writer_replayed"] is False and result["rust_modes_executed"]==["debug","release"] and
        result["same_live_complete_Node"] is True and result["independently_decoded_actual_key_roster_and_selected_interval"] is True and result["error_read_unentered"] is True and
        result["no_general_go_layout_or_error_identity"] is True and result["explicit_hand_cuts"]==CUTS and tuple(result["retained_native_observations"])==OBS and
        result["generated_methods"]==["Node.searchLeafColumnarPrefixV2","Node.leafColumnarPrefixV2EnsureMeta"],"different actual successful first lower Rust-only outcome")
    native=json.loads(actual["proof/retained-native-diagnostic-reference.json"])
    scope=native["scope"]
    need(tuple(native["artifact"])==NATIVE and tuple(native["observations"])==OBS and native["new_native_executed"] is False and
        len(scope["actual_rows"])==14 and scope["prior_mismatches"]==2 and scope["decoded_mismatches"]==scope["data_mismatches"]==scope["errors"]==0,
        "different exact actual retained native summary")
    cust=json.loads(actual["proof/generated-lower-metadata-custody.json"])
    need(cust["same_live_complete_nominal_record"] is True and cust["node_type_alias"]==[5,9] and cust["nested_record_identity"] is True and cust["metadata_module_inverse"] is True and
        cust["nilness_carrier_shared"] is True and cust["general_go_layout"] is False and set(cust["sources"])==set(SOURCES)|set(RUNTIME_PINS),"different actual generated source/cut ABI custody")
    dep_cust=json.loads(actual["proof/rust-source-dependency-custody.json"])["source"]
    linked={key[4:]:tuple(value) for key,value in dep_cust.items() if key.startswith("src/")}
    need(set(linked)==LINKED and len(linked)==16,"different actual complete linked source custody roster")
    for name,want in RUNTIME_PINS.items():need(linked[name][1]==want and tuple(cust["sources"][name])==linked[name],"different exact shared runtime custody")
    actual_sources={name:actual["rust-live/src/"+name] for name in SOURCES}
    need({key for key in actual if key.startswith("rust-live/")}=={"rust-live/src/"+name for name in SOURCES},"different exact public source-only archive allowlist")
    for name,raw in actual_sources.items():
        need(raw==expected[name] and pin(raw)==linked[name]==tuple(cust["sources"][name]),"different actual linked original/relocated/adapter source "+name)
    modes={}
    streams=[]
    for mode in ("debug","release"):
        row=result["rust"][mode]
        tag="proof/rust-"+mode+"-lower-search"
        status=json.loads(actual[tag+".status.json"]);stdout=actual[tag+".stdout"];stderr=actual[tag+".stderr"]
        need(status["exit"]==0 and stdout==b"" and tuple(status["stdout"])==pin(stdout) and tuple(status["stderr"])==pin(stderr)==OBS and
             stderr.count(b"\n")==31 and stderr.endswith(b"summary rows=14 prior_mismatch=2 decoded_mismatch=0 data_mismatch=0 errors=0\n"),"different actual Rust-only status/complete stderr receipt")
        streams.append(stderr)
        dep=actual["proof/rust-"+mode+".d"]
        names={m.decode() for m in re.findall(rb"/rust-live/src/([A-Za-z0-9_]+\.rs)(?:\s|$)",dep)}
        need(names==LINKED and row["source_prerequisites"]==16 and row["minlz_prerequisites"]==50 and tuple(row["dep_info"])==pin(dep),
            "different actual physical Rust dep-info/mode roster")
        modes[mode]={"status":0,"stdout":pin(stdout),"stderr":pin(stderr),"linked_local_sources":16,"linked_minlz_sources":50,"dep_info":pin(dep)}
    need(streams[0]==streams[1],"different actual debug/release complete observation bytes")
    return actual_sources,linked,modes
def main():
    p=argparse.ArgumentParser(description=__doc__)
    for name in ("actual","lower","metadata","adapter"):p.add_argument("--"+name,type=Path,required=True)
    a=p.parse_args()
    actual=read_zip(a.actual,ACTUAL,47)
    lower=source_receipt(read_zip(a.lower,LOWER,4),"76638cdd2acb787bd9c795812364dc6e88ec12f4f6dd6f2dd111d6ededa94192","6be9faa15da12414b3e8b1228f6493a8d8f423c89c4fac115cd444d15b61d6a1",LOWER_ROOT,LOWER_PINS)
    meta=source_receipt(read_zip(a.metadata,META,4),"e6c8d962ba999aa988a2a66e145a6256daec6414c4fd88eaafca6e0879846c37","0da89eb6a2d02281b1b8d27829c1a9f3cf829a8178a2ebffbd5b49bd2485ac0b",META_ROOT,META_PINS)
    need(a.adapter.resolve(strict=True)==a.adapter and a.adapter.is_file(),"different physical exact selected adapter path")
    expected=joined_sources(lower,meta,a.adapter.read_bytes())
    source,linked,modes=qualified(actual,expected)
    # Copied source/ABI mutation cannot pass the exact immutable source join.
    fake=dict(actual);name="metadata_root.rs";key="rust-live/src/"+name;fake[key]+=b"\n"
    # Recompute both candidate-controlled source digests. Immutable
    # original metadata source + exact relocation still reject.
    for receipt,subkey in (("proof/generated-lower-metadata-custody.json",name),("proof/rust-source-dependency-custody.json","src/"+name)):
        changed=json.loads(fake[receipt]);field="sources" if receipt.endswith("generated-lower-metadata-custody.json") else "source"
        changed[field][subkey]=pin(fake[key]);fake[receipt]=json.dumps(changed,sort_keys=True).encode()
    try:qualified(fake,expected)
    except ValueError as e:need("linked original/relocated/adapter source" in str(e),"copied changed metadata source refused at different boundary")
    else:raise ValueError("copied changed source accepted")
    manifest={"schema":"bounded_lower_generated_source_v1","qualified_commit":PARENT,"actual_runtime_artifact":ACTUAL,
        "original_lower_source_artifact":LOWER,"original_meta_source_artifact":META,"retained_native_artifact":NATIVE,
        "original_lower_source_pins":LOWER_PINS,"original_meta_source_pins":META_PINS,
        "sources":{name:pin(raw) for name,raw in source.items()},"linked_source_pins":linked,"modes":modes,
        "retained_native_observations":OBS,"queries":14,"old_oracle_mismatches":2,"decoded_data_error_mismatches":0,
        "generated_methods":["Node.searchLeafColumnarPrefixV2","Node.leafColumnarPrefixV2EnsureMeta"],"explicit_hand_cuts":CUTS,
        "same_complete_live_Node":True,"node_alias":[5,9],"metadata_module_inverse":True,"shared_nilness_only_carrier":True,
        "hand_storage_and_selected_final_block":True,"error_read_unentered":True,"no_general_layout_or_error_identity":True,
        "copied_changed_source_refused":True,"historical_compiler_native_writer_replayed":False,"compiler_native_rust_executed_in_extraction":False}
    print("RG_LOWER_DURABLE_MANIFEST "+json.dumps(manifest,sort_keys=True,separators=(",",":")),flush=True)
    for name in SOURCES:
        raw=source[name];total=(len(raw)+3071)//3072
        need(0<total<=43,"different bounded public source chunk count")
        for i in range(total):
            part=raw[i*3072:(i+1)*3072]
            print("RG_LOWER_DURABLE_CHUNK "+json.dumps({"name":name,"index":i,"total":total,"whole":pin(raw),"chunk":pin(part),"base64":base64.b64encode(part).decode()},sort_keys=True,separators=(",",":")),flush=True)
if __name__=="__main__":main()
