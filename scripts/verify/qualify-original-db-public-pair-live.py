#!/usr/bin/env python3
"""Fresh actual selected public caller on both two-key bounded directions.

The native source is the exact freshly checked public-method caller, built
against private original Git-object source. Rust exercises generated factory,
Valid, KeyCopy and the checked private selected-success-only caller, with
explicit hand Next and independent boolean error-nil observation. No old executable/app, general box,
non-nil error identity, alternate class or after-Close admission.
"""
import argparse
import importlib.util
import json
import os
from pathlib import Path
import shutil
import re
import subprocess

FOLDER=Path(__file__).resolve(strict=True).parent
def load_sibling(name,file):
    spec=importlib.util.spec_from_file_location(name,FOLDER/file)
    if spec is None or spec.loader is None:raise ValueError("missing exact factory helper "+file)
    module=importlib.util.module_from_spec(spec);spec.loader.exec_module(module);return module
factory=load_sibling("prior_factory_source_composition_only","qualify-original-db-factory-live.py")
# Import existing independently checked source/dependency helpers only;
# the old driver or application main is never called.
native=factory.native;deps=factory.deps;shared=factory.shared;old=factory.old
require,sha,pin,physical,blob,write,jsonfile,git,source_pin,tracked,census,run=(
    getattr(shared,name) for name in ("require","sha","pin","physical","blob","write","jsonfile","git","source_pin","tracked","census","run"))
FIXTURE="testdata/typed_ir/treedb_original_db_public_pair_component/"
ROOT_NAME="original-db-public-pair-component"
GENERATED_PATH="src/go/readonly/readonly.rs"
CALLER_PATH="src/go/cmd/rustygopher_source_author_valid/main.rs"
NATIVE_SHA="7a0a46d96feddfc19b43e7c9d27e1dc1cecee451b3faf9bcb2a348e9c4fb7fc2"
CALLER_RUST=(3204,"e66154195f108f92e349561a1afe123be7f6eafbac054a82106175b02b735576")
FACTORY_SOURCE=(3195,"0bfd665cace346403e02babfae6b789e8045f47f2621f28da63e97cc4ebad5cd")
PACKAGE="example.invalid/go2rust/internal/compiler"
TEST="TestTypedIRActualOriginalIteratorValidFreshSourceProfile"
ROWS=[
    ("Iterator","iterator","98ab6fe2264694e1cccea71c879ad04ec7d4f85ad35a2217fc7908894d4bf31f",
     "e2b6968a96ba3c031e7e187d4645a5c66031d7fd96e364be5f04864dd10cc936",
     "61cb5d746b60313b1cef51ca3301e082d334172b2e6c2824f84220c24e59d52a"),
    ("ReverseIterator","reverse_iterator","78879375b85447948cfbfd0c5f3ae68f9854a22cff0019bbb456f89e7935c53e",
     "e165a82a1f9d434daaf8b9736641e548825bb529c9b8bd8b337a52d32a90d63c",
     "754c2d1b969abaec618578973ba2f57b958f72f3f1ba017aa77415f17b378096"),
]
CANDIDATE_PINS={"root_read":"0a52b96dc95b15096c6743761c6c67edea3b05d2d7fba82e47814246427b3807",
    "reader":"078d478a359e9099d9f05fd01ee744c025f832fb30c87836a49787275c0cd157",
    "hand_operations":"cc11c40f96af75ee23ca0c6683c70ed45d8ab28630879081906d1675fd7e323d"}
EXPECTED=b"distinct true\nforward true alpha/0001 10 16 true alpha/0002 10 16 false true true\nreverse true alpha/0002 10 16 true alpha/0001 10 16 false true true\n"

KEY="go.method/v1:treedb.dev/internal/tree#Iterator.KeyCopy"
VIEW="go.method/v1:treedb.dev/internal/tree#Iterator.UnsafeKey"
FILE_SHA="39b864102630b7156cc07590a100b818d6b730c4e3743b057816559d52f20e6c"
KEY_DECL="384c4a585b8480f92a58601c4c52593d8a22821c9d4308d3983badfecdbd03cd"
KEY_BODY="405a6118a9caeeb055090e6e42950d1090ad8a1c3bfab6a3e9acf21919be0ac4"
VIEW_DECL="e8d68c619c1755de4ebb55dc2c8b36789a67072c7449cb0129db58fb678e8b71"
VIEW_BODY="65660e2a5c6ba70c2d6197c4e552e27826f78941b4aba3f73c297445a4ce43fa"
GENERATED_ABI="b56a2741058684f7e0ac44948d7e81e215b4b6f81bf7eda0a19c76e499a8ab91"
SNAPSHOT_ABI="c9c4b6a358d3e0ccbbbbf4fd505bfd6047a8823b9f7a90cb2d96aaf2025b936a"
BODY_SHA="7b2885e57df2fad922e4432333e8afd3d76607876e978481501b79d1b4134604"
CLASSES_SOURCE=(9532,"7626b00bbb416c25c5279b29aa73a072d74ace3444e58b178a6ff855a2deec2c")
CLASSES_GIT="befba425cc3bd52048b7997f78f4e5292c77add7"
CLASSES=[0,8,16,24,32,48,64,80,96,112,128,144,160,176,192,208,224,240,256,288,320,352,384,416,448,480,512,576,640,704,768,896,1024,1152,1280,1408,1536,1792,2048,2304,2688,3072,3200,3456,4096,4864,5376,6144,6528,6784,6912,8192,9472,9728,10240,10880,12288,13568,14336,16384,18432,19072,20480,21760,24576,27264,28672,32768]
MEMORY_SHA="5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523"
def checked_json_digest(parts):
    # The source-ABI serializer is Go encoding/json's exact compact,
    # HTML-escaping JSON for these ASCII source identity primitives.
    raw=json.dumps(parts,ensure_ascii=False,separators=(",",":"))
    require(raw.isascii(),"different candidate ABI JSON string domain")
    raw=raw.replace("&","\\u0026").replace("<","\\u003c").replace(">","\\u003e")
    return sha(raw.encode())

def checked_source_receipt(repo,overlay,source_json,proof):
    raw=physical(overlay/"forwarded-factory-source.json")
    factory_pin=pin(raw)
    events_raw=physical(source_json)
    events=[json.loads(line) for line in events_raw.splitlines()]
    pkg=[r for r in events if r.get("Package")==PACKAGE and not r.get("Test")]
    test=[r for r in events if r.get("Package")==PACKAGE and r.get("Test")==TEST]
    require(sum(r.get("Action")=="start" for r in pkg)==1 and pkg[0]["Action"]=="start" and
        sum(r.get("Action")=="pass" for r in pkg)==1 and pkg[-1]["Action"]=="pass" and
        sum(r.get("Action")=="run" for r in test)==1 and test[0]["Action"]=="run" and
        sum(r.get("Action")=="pass" for r in test)==1 and test[-1]["Action"]=="pass" and
        not any(r.get("Action") in ("fail","skip") for r in pkg+test) and not any(r.get("Action")=="fail" for r in events) and
        events.index(pkg[0])<events.index(test[0]) and events.index(pkg[-1])>events.index(test[-1]),
        "different completed actual factory source test and package receipt")
    output="".join(r["Output"] for r in test if r.get("Action")=="output")
    marker="ACTUAL checked original DB forward/reverse exact published factory receipt SHA256="+factory_pin[1]+" bytes="+str(factory_pin[0])
    require(output.count(marker)==1,"different actual source test published factory receipt digest")
    rows=json.loads(raw)
    require(len(rows)==2,"different exact actual forward/reverse candidate receipt roster")
    bodies=[];projection_abis=[];generated_abis=[];class_abis=[]
    for row,seen in zip(rows,ROWS,strict=True):
        direction,hand,old_abi,closed,body_sha=seen
        candidate=row["candidate"];rendered=row["rendered"]
        id_="go.method/v1:treedb.dev/readonly#DB."+direction
        factory_source=candidate["factory_alternatives"]
        gate=factory_source["alternate_root_gate"]
        guard=candidate["source_guard"]
        coverage=candidate["alternate_gate_proof"]
        proof_kinds={x["kind"] for x in coverage}
        require(coverage and {"first_root_gate","direct_gated_local_nonnil"}<=proof_kinds and
            proof_kinds<={"first_root_gate","concrete_tuple_gate_forward","direct_gated_local_nonnil"} and
            factory_source["excluded_root_class_value"]=="11","different actual checked alternate gate coverage/value")
        inventory=factory_source["inventory"]
        chain_sha=checked_json_digest([inventory["declarations"],inventory["returns"],inventory["selected_calls"]])
        require(candidate["factory_chain_sha256"]==chain_sha and inventory["declarations"] and inventory["returns"] and inventory["selected_calls"],"different complete checked intermediate source chain")
        source_abi=checked_json_digest(["go2rust-checked-forwarded-interface-factory-source/v3",candidate["source_abi"],guard["abi_sha256"],
            candidate["forwarded_declaration"],candidate["forwarded_body_sha256"],candidate["field_ordinal"],candidate["argument_ordinals"],
            candidate["public_interface"],candidate["lower_interface"],gate["declaration"]["id"],gate["declaration"]["body_sha256"],gate["checked_root_class_method"],
            gate["guard_sha256"],gate["root_parameter"],gate["checked_excluded_class"],factory_source["excluded_root_class_value"],coverage,chain_sha])
        require(candidate["candidate_abi"]==source_abi,"different exact candidate root-gate ABI")
        names=rendered["private_names"]
        require(names["HandModule"]=="hand_operations","different authorized original resource hand module")
        hand_prefix="crate::"+names["HandModule"]+"::"
        class_abi=checked_json_digest(["go2rust-forwarded-factory-class-observer/v1",gate["guard_sha256"],gate["checked_root_class_method"],source_abi,
            factory_source["excluded_root_class_value"],factory_source["selected_concrete"],factory_source["inventory"]["concrete_alternatives"],hand_prefix+names["SelectedClassObserver"]])
        lower_abi=checked_json_digest(["go2rust-forwarded-factory-selected-lower/v1",old_abi,candidate["forwarded_declaration"],candidate["forwarded_body_sha256"],
            factory_source["selected_concrete"],rendered["prior_source"]["byte_inputs"],rendered["prior_descriptor"],hand_prefix+names["LowerFactory"],class_abi])
        generated_abi=checked_json_digest(["go2rust-forwarded-factory-private-render/v1",source_abi,candidate["public_interface"],factory_source["selected_concrete"],old_abi,
            rendered["original_error_root"],names,closed,class_abi,lower_abi,shared.SOURCE_MANIFEST,row["prior_descriptor_sha256"]])
        generated_abis.append(generated_abi);class_abis.append(class_abi)
        require(row["prior_descriptor_abi"]==old_abi and row["prior_descriptor_sha256"]=="f8c90c3d76c2c91a54883c245f549c1285aba2baf1dc3c1a1c22fa7562aefc23" and
            row["authored_manifest_sha256"]==shared.SOURCE_MANIFEST and rendered["checked_source"]==candidate and
            candidate["declaration"]==id_ and candidate["forwarded_declaration"]=="go.method/v1:treedb.dev/internal/tree#Tree."+direction and
            candidate["public_interface"]=="treedb.dev/engine/iterator#Iterator" and candidate["field_ordinal"]==3 and candidate["argument_ordinals"]==[0,1] and
            candidate["factory_alternatives"]["selected_concrete"]=="treedb.dev/internal/tree#Iterator" and
            candidate["factory_alternatives"]["inventory"]["concrete_alternatives"]==["treedb.dev/internal/tree#Iterator","treedb.dev/internal/tree#primaryIterator"] and
            rendered["prior_descriptor"]=={"declaration":id_,"checked_source_abi_sha256":old_abi,"hand":hand,"state_access":"owner_read_derive"} and
            rendered["prior_source"]["abi_sha256"]==old_abi and rendered["prior_source"]["id"]==id_ and
            rendered["prior_source"]["byte_inputs"]==[{"parameter":0,"mode":"retained_fresh_bound","maximum":65536},{"parameter":1,"mode":"retained_fresh_bound","maximum":65536}] and
            rendered["original_error_root"]["variable"]=="ErrClosed" and
            rendered["generated_abi"]==generated_abi and rendered["closed_observation_abi"]==closed and rendered["class_observation_abi"]==class_abi and rendered["selected_lower_abi"]==lower_abi and
            rendered["prior_manifest_sha256"]==shared.SOURCE_MANIFEST and rendered["prior_library_sha256"]==row["prior_descriptor_sha256"] and
            all(rendered[x] is True for x in ("needs_independent_retained_fresh_bound_admission","needs_independent_public_interface_box","needs_independent_original_error_identity","needs_independent_live_owner_and_class")) and
            rendered["executable_owner_admission"] is False,"different exact independent source factory ABI/ownership "+direction)
        projection=row["public_projection"]
        require(projection["factory_source_abi"]==candidate["candidate_abi"] and
            projection["public"]["nominal"]==candidate["public_interface"] and len(projection["public"]["members"])==9 and
            projection["lower"]["nominal"]=="treedb.dev/internal/iterator#UnsafeIterator" and len(projection["lower"]["members"])==14 and
            len(projection["classes"])==2 and all(projection[x] is True for x in
                ("needs_independent_live_class","needs_independent_public_box","needs_independent_member_abi_and_effects","needs_independent_error_and_lifetime")),
            "different actual private factory public source projection")
        projection_abis.append(projection["projection_abi"])
        body=rendered["private_generated_body"].encode()
        require(sha(body)==body_sha and ("candidate body SHA256="+body_sha) in output,"different actual private generated factory body")
        bodies.append(body)
    require(len(set(generated_abis))==2 and len(set(class_abis))==2,"different direction-specific root-gate candidate ABIs")
    write(proof/"actual-factory-source-test.jsonl",events_raw)
    write(proof/"forwarded-factory-source.json",raw)
    caller_raw=physical(overlay/"selected-public-caller-source.json");caller_pin=pin(caller_raw)
    caller_marker="ACTUAL checked selected public caller published receipt SHA256="+caller_pin[1]+" bytes="+str(caller_pin[0])
    require(output.count(caller_marker)==1,"different actual completed source caller published receipt digest")
    c=json.loads(caller_raw);src=c["source"];key=c["key_copy"]
    native_source=tracked(repo,FIXTURE+"native_public_probe.go")
    require(sha(native_source)==NATIVE_SHA and src["go_sha256"]==NATIVE_SHA and
        src["declaration_sha256"]=="6a6b15a061dfd0f0f65e5b05fabbcdb627165f75f20410f43fbbaa90b99f0397" and
        src["body_sha256"]=="146811605a9f9c0d30316bbab09e6b986749305d07c5be0a0172bad63fc00200" and
        src["public_interface"]=="treedb.dev/engine/iterator#Iterator" and src["selected_concrete"]=="treedb.dev/internal/tree#Iterator" and
        src["samples"]==2 and src["error_field"]=="err" and src["error_ordinal"]==12 and re.fullmatch("[a-f0-9]{64}",src["error_nil_snapshot_abi"]) and re.fullmatch("[a-f0-9]{64}",src["caller_abi"]) and src["general_interface_box"] is False and
        all(src[x] is True for x in ("needs_independent_live_selected_class","needs_independent_member_implementations","needs_independent_error_nil_observation")) and
        c["general_interface_box"] is False and c["prior_descriptor_sha256"]=="f8c90c3d76c2c91a54883c245f549c1285aba2baf1dc3c1a1c22fa7562aefc23" and
        c["authored_manifest_sha256"]==shared.SOURCE_MANIFEST and c["factory_projection_abis"]==projection_abis and len(set(projection_abis))==2 and
        c["valid_abi"]=="4069f6678f503993263aeb346fffca804d63dfad5a1c87b2ff2662b978839f05",
        "different actual selected public local caller source/independent obligations")
    profile=json.loads(physical(overlay/"source-authored-candidate-profile.json"))
    authored={x["Source"]["id"]:x["Source"] for x in profile["Rows"]}
    roles=[("Valid","observe_scalar"),("KeyCopy","generated_method"),("Next","operate_void"),("Error","observe_error")]
    require(len(src["members"])==len(roles),"different actual bounded public caller demand roster")
    for member,(name,mode) in zip(src["members"],roles,strict=True):
        id_="go.method/v1:treedb.dev/internal/tree#Iterator."+name
        row=authored[id_]
        require(member["name"]==name and member["mode"]==mode and member["concrete_declaration"]==id_ and
            member["checked_source_abi_sha256"]==row["abi_sha256"] and member["source"]["id"]==id_ and
            member["source"]["declaration_sha256"]==row["declaration_sha256"] and member["source"]["body_sha256"]==row["body_sha256"],
            "different actual authored selected method source identity "+name)
    error_member=src["members"][3]
    error_nil_abi=checked_json_digest(["go2rust-private-error-interface-nil-observation/v1",src["selected_concrete"],
        error_member["concrete_declaration"],error_member["checked_source_abi_sha256"],error_member["source"]["body_sha256"],"err",12,"checked_read->Outcome<bool>"])
    require(src["error_nil_snapshot_abi"]==error_nil_abi and error_nil_abi!=error_member["checked_source_abi_sha256"],"different independently typed bool nilness ABI")
    binding_symbol="crate::hand_operations::observe_error_nil"
    binding_sha=checked_json_digest(["go2rust-private-error-nil-observer-binding/v1",error_nil_abi,binding_symbol])
    require(c["error_nil_qualified_symbol"]==binding_symbol and c["error_nil_binding_sha256"]==binding_sha,
        "different independently authorized qualified bool nilness binding")
    caller_abi=checked_json_digest(["go2rust-checked-selected-public-caller/v3",src["declaration"],src["declaration_sha256"],src["body_sha256"],
        src["public_interface"],src["selected_concrete"],src["members"],src["error_field"],src["error_ordinal"],error_nil_abi,2])
    require(src["caller_abi"]==caller_abi,"different sampled public caller ABI")
    require(key["Declaration"]==KEY and key["ViewDeclaration"]==VIEW and key["FileSHA256"]==FILE_SHA and
        key["DeclarationSHA256"]==KEY_DECL and key["BodySHA256"]==KEY_BODY and key["ViewDeclarationSHA256"]==VIEW_DECL and key["ViewBodySHA256"]==VIEW_BODY and
        key["GeneratedABI"]==GENERATED_ABI and key["SnapshotABI"]==SNAPSHOT_ABI and
        key["ByteGrowthProfile"]=="independent-go1.26.3-linux-amd64-v1-stock-byte-heap-classes" and
        key["NeedsIndependentLiveOwnerSnapshot"] is True and key["NeedsQualifiedByteGrowth"] is True and
        key.get("NeedsIndependentLowerEffectAdmission",False) is False and not key.get("LowerSourceABI") and not key.get("LowerStateAccess") and not key.get("LowerDescriptorSHA256") and
        key["ViewFileSHA256"]==FILE_SHA and key["ViewField"]=="currKey" and key["ViewOrdinal"]==13 and sha(key["Rust"].encode())==BODY_SHA,
        "different exact original generated key-copy candidate source")
    caller=c["rust"].encode();require(pin(caller)==CALLER_RUST and c["rust_sha256"]==CALLER_RUST[1],"different exact source-selected private caller body")
    write(proof/"selected-public-caller-source.json",caller_raw)
    return bodies,c,{"forwarded-factory-source.json":factory_pin,"selected-public-caller-source.json":caller_pin}

def checked_classes(repo,proof,env,go_tool):
    require(subprocess.check_output([str(go_tool),"env","GOVERSION","GOOS","GOARCH","GOAMD64","CGO_ENABLED"],env=env)==b"go1.26.3\nlinux\namd64\nv1\n0\n",
        "different actual Go growth tool profile")
    goroot=Path(subprocess.check_output([str(go_tool),"env","GOROOT"],env=env,text=True).strip())
    source=goroot/"src/internal/runtime/gc/sizeclasses.go"
    data=physical(source)
    require(pin(data)==CLASSES_SOURCE and blob(data)==CLASSES_GIT,"different pinned Go SDK byte size class source")
    match=re.findall(rb"var SizeClassToSize = \[NumSizeClasses\]uint16\{([^}]+)\}",data)
    require(len(match)==1 and [int(x.strip()) for x in match[0].split(b",")]==CLASSES and len(CLASSES)==68,
        "different actual Go byte allocation size class table")
    memory=tracked(repo,"internal/compiler/runtime/go_memory.rs",shared.RUNTIME_ROWS["go_memory"])
    require(sha(memory)==MEMORY_SHA,"different actual qualified memory kernel")
    write(proof/"actual-go-sizeclasses.go",data)
    jsonfile(proof/"qualified-byte-growth.json",{"go_tool":pin(physical(go_tool)),"go_sizeclass_source":pin(data),"go_sizeclass_blob":blob(data),
        "classes":CLASSES,"memory_kernel":pin(memory),"width":1,"scan":False,"original_old_profile":"not reused","active_byte_growth_only":True})
    return CLASSES

def restore_exact_public_selector(original,source):
    require(git(original,"rev-parse","HEAD")==old.ORIGINAL and git(original,"rev-parse","HEAD^{tree}")==old.ORIGINAL_TREE and
        git(original,"status","--porcelain","--untracked-files=all")=="?? "+old.SOURCE_SELECTOR,
        "different actual pinned original and unique fresh public source selector")
    selector=original/old.SOURCE_SELECTOR
    require(physical(selector)==source and sha(source)==NATIVE_SHA,"different exact checked native caller source")
    selector.unlink();selector.parent.rmdir()
    source_pin(original,old.ORIGINAL,old.ORIGINAL_TREE)

def prepare_stage(repo,overlay,copied,work,proof,bodies,caller,pins,classes):
    # The original source stage helper is qualified for exactly its prior
    # overlay roster; independently verify the one new receipt and exclude
    # it only from that private prior-source assembly input.
    filtered=work/"verified-source-overlay";filtered.mkdir()
    before=census(overlay)
    require(all(before.get(name)==p for name,p in pins.items()),"different independently verified fresh source overlay receipt additions")
    for name,p in before.items():
        if name in pins:continue
        raw=physical(overlay/name);require(pin(raw)==p,"changed actual source overlay")
        write(filtered/name,raw)
    require(census(overlay)==before,"changed actual original source overlay during staging")
    stage=work/"source-stage";stage.mkdir();sp=work/"source-stage-proof";sp.mkdir()
    old_generated=shared.assemble(repo,filtered,copied,stage,sp)
    require(pin(old_generated)==shared.VALID_GENERATED,"different independently preserved prior source counterpart")
    data=factory.candidate_hand_sources(repo,stage)
    for name,leaf,digest in (("reader","reader_error_nil.rs","70e0fc37d4265641654df68afa2531b47e14893f2414f2b88bf6323796ba357f"),
                            ("hand_operations","hand_error_nil.rs","854e12f277fb97ffd97794634f46dfa5842c11a7becebbbf1980ef22c88b3891")):
        raw=tracked(repo,FIXTURE+leaf)
        require(sha(data[name])==CANDIDATE_PINS[name] and sha(raw)==digest and raw not in data[name],"different actual independent bool nilness lower source append")
        data[name]+=raw
        write(proof/leaf,raw)
    module=b"""use crate::go_native_local_resource::LocalResourceHandle;
use crate::go_native_owned_resource_lifecycle::{DerivedHandle,Outcome,ReceiverErrorPolicy,construct_derived_resource};
use crate::go_native_readonly_snapshot::LocalResourceOperationFault;
use crate::generated_resource::RootRole;
pub(crate) type Parent = LocalResourceHandle<crate::hand_operations::Database>;
pub(crate) type Child = DerivedHandle<crate::hand_operations::Database,crate::hand_operations::Cursor>;
"""+bodies[0]+bodies[1]
    require(pin(module)==FACTORY_SOURCE,"different prior exact generated original private factory source")
    write(proof/"actual-generated-original-readonly.rs",module)
    table=("pub(crate) const QUALIFIED_BYTE_CLASSES: &[usize] = &["+", ".join(str(x) for x in classes)+"];\n").encode()
    iterator=old_generated+b"\nuse crate::go_memory::Slice;\n"+caller["key_copy"]["Rust"].encode()+table
    write(proof/"actual-generated-original-iterator.rs",iterator)
    public=caller["rust"].encode();require(pin(public)==CALLER_RUST,"different exact generated selected caller")
    write(proof/"actual-generated-selected-public-caller.rs",public)
    for name in ("physical-source-overlay.json","source-authored-candidate-profile.json","source-authored-manifest.json"):
        write(proof/name,physical(sp/name))
    jsonfile(proof/"factory-effective-source-candidate.json",{"counterpart":GENERATED_PATH,"generated":pin(module),
        "body_pins":[pin(b) for b in bodies],"physical_hand_class_modules":{name:pin(raw) for name,raw in data.items()},
        "generated_iterator":pin(iterator),"private_selected_public_caller":pin(public),"public_interface_box_admitted":False,"full_owner_admission":False})
    return stage,module,iterator,public,data

def rust_public(repo,original,overlay,minlz,work,db,proof,bodies,caller,pins,classes):
    copied=work/"minlz-source";minlz_rows=deps.copy_minlz(minlz,copied,proof)
    stage,generated,iterator,public,modified=prepare_stage(repo,overlay,copied,work,proof,bodies,caller,pins,classes)
    crate=work/"rust-live";crate.mkdir()
    for name in sorted(census(stage/"src")):
        if name=="lib.rs" or (Path("src")/name).as_posix()==shared.RUST_PATH:continue
        module=name.removesuffix(".rs")
        raw=modified.get(module)
        write(crate/"src"/name,raw if raw is not None else physical(stage/"src"/name))
    write(crate/GENERATED_PATH,generated);write(crate/shared.RUST_PATH,iterator);write(crate/CALLER_PATH,public)
    visible=tracked(repo,"internal/compiler/runtime/go_native_visible_byte_input.rs","040ea4fb4b8b26585b7988abf373300d017df023")
    write(crate/"src/go_native_visible_byte_input.rs",visible)
    source=tracked(repo,FIXTURE+"rust_public_main.rs")
    write(crate/"src/main.rs",source);write(proof/"fresh-rust-public-source.rs",source)
    paths=sorted((crate/"src").rglob("*.rs"))
    require(len(paths)==17 and all(p.resolve(strict=True)==p and p.is_file() for p in paths) and
        physical(crate/shared.RUST_PATH)==iterator and physical(crate/CALLER_PATH)==public and physical(crate/GENERATED_PATH)==generated,
        "different actual new selected public caller linked source roster")
    template=physical(stage/"Cargo.toml")
    oldname=b'name = "'+shared.ROOT_NAME.encode()+b'"';newname=b'name = "'+ROOT_NAME.encode()+b'"'
    lib=b'[lib]\npath = "src/lib.rs"\n';target=b'[[bin]]\nname = "'+ROOT_NAME.encode()+b'"\npath = "src/main.rs"\n'
    require(template.count(oldname)==1 and template.count(lib)==1,"different exact source dependency template")
    manifest=template.replace(oldname,newname,1).replace(lib,target,1)
    write(crate/"Cargo.toml",manifest);write(proof/"actual-Cargo.toml",manifest)
    deps.no_inherited_cargo(crate,copied);deps.verify_copy(copied,minlz_rows)
    cargo,env,target_dir,vendor,registry,active,licenses,lock=shared.prepare_rust_build(crate,copied,work,proof,ROOT_NAME)
    deps.no_inherited_cargo(crate,copied);deps.verify_copy(copied,minlz_rows)
    before=census(crate);vendor_before=census(vendor)
    jsonfile(proof/"rust-source-dependency-custody.json",{"source":before,"lock":pin(lock),"vendor":vendor_before,"registry":registry,
        "minlz_commit":deps.MINLZ,"minlz_tree":deps.MINLZ_TREE,"active_registry":sorted(active),"inactive_lock_registry":sorted(set(registry)-set(active)),
        "licenses":licenses,"generated_readonly":pin(generated),"generated_iterator":pin(iterator),"selected_public":pin(public)})
    write(proof/"fresh-Cargo.lock",lock)
    results={};parser=shared.dependency_parsers(repo)
    for mode,flag in [("debug",[]),("release",["--release"])]:
        deps.no_inherited_cargo(crate,copied);deps.verify_copy(copied,minlz_rows)
        raw=run(proof,"rust-"+mode+"-build",[cargo,"build","--bin",ROOT_NAME,"--offline","--locked","--message-format=json-render-diagnostics",*flag],crate,env,timeout=600)
        messages=[json.loads(x) for x in raw.splitlines()]
        linked=deps.minlz_dep_info(messages,crate,copied,target_dir,mode,minlz_rows,proof,parser)
        bins=[x for x in messages if x.get("reason")=="compiler-artifact" and x.get("executable") and
            x.get("target",{}).get("kind")==["bin"] and x.get("manifest_path")==str(crate/"Cargo.toml")]
        require(len(bins)==1,"different actual fresh factory executable")
        binary=Path(bins[0]["executable"])
        require(binary==target_dir/mode/ROOT_NAME and os.access(binary,os.X_OK),"different exact selected factory binary")
        bp=pin(physical(binary));dependency=binary.with_suffix(".d");dep=physical(dependency)
        require(set(paths)<=parser.bound_dependency_sources(dep,dependency,binary,crate),"missing actual linked factory generated/hand/runtime source")
        write(proof/("rust-"+mode+".d"),dep)
        require(census(crate)==before and census(vendor)==vendor_before,"changed actual Rust factory source/dependencies")
        deps.no_inherited_cargo(crate,copied);deps.verify_copy(copied,minlz_rows)
        old.check_db(db);source_pin(original,old.ORIGINAL,old.ORIGINAL_TREE)
        run(proof,"rust-"+mode+"-public",[binary,db],crate,env,timeout=60,expect=(b"",EXPECTED))
        old.check_db(db);source_pin(original,old.ORIGINAL,old.ORIGINAL_TREE)
        deps.no_inherited_cargo(crate,copied);deps.verify_copy(copied,minlz_rows)
        require(pin(physical(binary))==bp and census(crate)==before and census(vendor)==vendor_before and
            pin(physical(Path(linked["library"])))==tuple(linked["library_pin"]) and pin(physical(Path(linked["dep_info"])))==tuple(linked["dep_info_pin"]),
            "changed actual linked factory source/dependency/binary custody")
        results[mode]={"binary_pin":bp,"dep_info_pin":pin(dep),"source_prerequisites":len(paths),
            "actual_minlz_linked_prerequisites":len(linked["prerequisites"]),"minlz_dep_info":linked["dep_info_pin"]}
        print("ACTUAL "+mode+" ORIGINAL SELECTED PUBLIC CALLER LINKED COMPONENT "+json.dumps(results[mode],sort_keys=True),flush=True)
    return {"readonly":pin(generated),"iterator":pin(iterator),"selected_public":pin(public)},results

def main():
    parser=argparse.ArgumentParser(description=__doc__)
    for name in ("repo","original","overlay","minlz","writer","source-json","work"):parser.add_argument("--"+name,type=Path,required=True)
    a=parser.parse_args()
    for path in (a.repo,a.original,a.overlay,a.minlz):
        require(path.is_absolute() and path.resolve(strict=True)==path and path.is_dir(),"different factory actual canonical source path")
    require(a.work.is_absolute() and not a.work.exists() and a.work.parent.resolve(strict=True)==a.work.parent,"different fresh factory output")
    for helper in ("owned-observer-native-snapshot.py","owned-observer-native-input.py","owned-observer-component-custody.py",
                   "qualify-owned-observer-dependency-custody.py","qualify-original-db-factory-live.py","verify-typed-ir.py"):
        require(physical(FOLDER/helper)==tracked(a.repo,"scripts/verify/"+helper),"different actual factory qualification helper "+helper)
    a.work.mkdir();proof=a.work/"proof";proof.mkdir()
    bodies,caller,pins=checked_source_receipt(a.repo,a.overlay,a.source_json,proof)
    source=tracked(a.repo,FIXTURE+"native_public_probe.go");restore_exact_public_selector(a.original,source)
    env={k:v for k,v in os.environ.items() if k not in {"RUSTY_GOPHER_ORIGINAL_VALID_FRESH_SOURCE","RUSTY_GOPHER_ORIGINAL_VALID_FRESH_PROOF",
        "RUSTY_GOPHER_ORIGINAL_DB_FACTORY_CHECKED_SOURCE","RUSTY_GOPHER_ORIGINAL_DB_FACTORY_GENERATED_SOURCE","RUSTY_GOPHER_ORIGINAL_DB_FACTORY_PUBLIC_PROJECTION","RUSTY_GOPHER_ORIGINAL_DB_FACTORY_PUBLIC_CALLER","GH_TOKEN","GITHUB_TOKEN"}}
    env.update(GOENV="off",GOWORK="off",GOTOOLCHAIN="local",GOOS="linux",GOARCH="amd64",GOAMD64="v1",CGO_ENABLED="0",
        GOFLAGS="",GOEXPERIMENT="",GOPROXY="off",GONOPROXY="none",GOSUMDB="off",GOVCS="*:off",GOPRIVATE="")
    go_tool=Path(shutil.which("go") or "").resolve(strict=True)
    shared.check_toml_paths();shared.check_standalone_custody();shared.check_dependency_and_tool_paths();shared.check_go_module_path()
    native.check_snapshot_inputs();classes=checked_classes(a.repo,proof,env,go_tool)
    db=a.work/"database";old.restore_db(a.writer,db,proof)
    native_binary=native.native_snapshot_probe(a.repo,a.original,a.work,db,proof,env,go_tool,
        fixture=FIXTURE,native="native_public_probe.go",module="treedb.dev/public-factory-probe",binary_name="native-original-public",
        expected=EXPECTED,tag="native-original-public")
    generated,results=rust_public(a.repo,a.original,a.overlay,a.minlz,a.work,db,proof,bodies,caller,pins,classes)
    old.check_db(db)
    for tag in ("native-original-public","rust-debug-public","rust-release-public"):
        err=physical(proof/(tag+".stderr"));out=physical(proof/(tag+".stdout"))
        require(err==EXPECTED and out==b"","different actual exact native/factory transcript")
        print("ACTUAL "+tag+" stderr_sha256="+sha(err)+" stdout_sha256="+sha(out),flush=True)
        print(err.decode(),end="",flush=True)
    result={"status":"PASS","native_binary":native_binary,"physical_generated_original":generated,"rust":results,
        "actual_generated_factory_callers":["original_readonly::generated_iterator","original_readonly::generated_reverse_iterator"],
        "checked_public_selected_only_caller":"public_caller::observe_public","nonzero_inclusive_lower":"alpha/0001","exclusive_upper":"alpha/0003","both_directions_exhausted_error_nil":True,
        "native_concrete_type":"*treedb.dev/internal/tree.Iterator","selected_physical_root":[9,0x9083,0x0003],"observations":EXPECTED.decode(),
        "same_live_parent":True,"distinct_live_children":True,"native_original_source_snapshot":True,
        "old_valid_key_copy_value_copy_runtime_replayed":False,"old_writer_reexecuted":False,"alternate_class_observed":False,
        "after_close_tested":False,"source_error_identity_claim":False,"public_interface_box_claim":False,"full_owner_admission":False}
    jsonfile(proof/"RESULT.json",result);print(json.dumps(result,sort_keys=True),flush=True)
if __name__=="__main__":
    main()
