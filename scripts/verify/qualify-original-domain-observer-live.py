#!/usr/bin/env python3
"""Fresh selected concrete original Domain nonescaping observer.

Native exact original source snapshot runs first against the immutable
synthetic DB. Only after source-bound input nilness/len/cap and raw bytes
agree with the independently specified cap==len fresh-input profile do we
build and run the private observer in Go-free Rust debug/release. No old
application, full Domain slice return, alias, public box or lifecycle grant.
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
FIXTURE="testdata/typed_ir/treedb_original_domain_observer_component/"
ROOT_NAME="original-domain-observer-component"
GENERATED_PATH="src/go/readonly/readonly.rs"
CALLER_PATH="src/go/cmd/rustygopher_source_author_valid/main.rs"
NATIVE_SHA="949e275f2aaa04fa639b31a08d5650d32973419624a6063d09318e0477f2f5fc"
DOMAIN_BODY=(1516,"a30cc0bd3039f853a26846e4a58931061748998cf420647a5c62d12c9f4a5df5")
DOMAIN_MODULE=(1762,"8cf6fc97b6256354db0cb384ad57be740d29dea772faa3a9e9a9903f7a9e9bb2")
FACTORY_RECEIPT=(93923,"486920afbc1ca28cd5c4fd5b80c97575da7c969474641ad19f694b68b44213a4")
RUST_FIXTURE_SHA="8b2a4742372226a64f7b4a11ffc13631fe8b03c0c4138b15b09467bfa47a9c1a"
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
EXPECTED=b"nil-before true 0 0 \"\" true 0 0 \"\"\nnil-after true 0 0 \"\" true 0 0 \"\"\nempty-start-before false 0 0 \"\" false 10 10 \"alpha/0002\"\nempty-start-after false 0 0 \"\" false 10 10 \"alpha/0002\"\nreverse-before false 10 10 \"alpha/0001\" false 10 10 \"alpha/0003\"\nreverse-after false 10 10 \"alpha/0001\" false 10 10 \"alpha/0003\"\nempty-end-before true 0 0 \"\" false 0 0 \"\"\n"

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
    require(factory_pin==FACTORY_RECEIPT,"different independently measured exact v4/v2 factory source receipt")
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
        getter=candidate["checked_root_class_method_source"]
        require(getter["id"]=="go.method/v1:treedb.dev/internal/node#Node.Type" and getter["go_sha256"]=="44d48f9ca5df72f54efdc028e602ed933a13f366de6eec4d9768ba71dc0a4c33" and
            getter["declaration_sha256"]=="77f7e506adb48e0bb2893da311dcb43ab81480cafe75e0284d64950fe1861cd6" and getter["body_sha256"]=="b50f8d1bf4ac7dfed3ec670d94c2c33b54c916d40e358a9e52fc31f66ffd0420" and getter["id"]==gate["checked_root_class_method"],
            "different exact pinned checked root class accessor")
        source_abi=checked_json_digest(["go2rust-checked-forwarded-interface-factory-source/v4",candidate["source_abi"],guard["abi_sha256"],
            candidate["forwarded_declaration"],candidate["forwarded_body_sha256"],candidate["field_ordinal"],candidate["argument_ordinals"],
            candidate["public_interface"],candidate["lower_interface"],gate["declaration"]["id"],gate["declaration"]["body_sha256"],gate["checked_root_class_method"],
            gate["guard_sha256"],gate["root_parameter"],gate["checked_excluded_class"],factory_source["excluded_root_class_value"],coverage,chain_sha,getter["id"],getter["go_sha256"],getter["declaration_sha256"],getter["body_sha256"]])
        require(candidate["candidate_abi"]==source_abi,"different exact candidate root-gate ABI")
        names=rendered["private_names"]
        require(names["HandModule"]=="hand_operations","different authorized original resource hand module")
        hand_prefix="crate::"+names["HandModule"]+"::"
        class_abi=checked_json_digest(["go2rust-forwarded-factory-class-observer/v2",gate["guard_sha256"],gate["checked_root_class_method"],getter["id"],getter["go_sha256"],getter["declaration_sha256"],getter["body_sha256"],source_abi,
            factory_source["excluded_root_class_value"],factory_source["selected_concrete"],factory_source["inventory"]["concrete_alternatives"],hand_prefix+names["SelectedClassObserver"]])
        lower_abi=checked_json_digest(["go2rust-forwarded-factory-selected-lower/v1",old_abi,candidate["forwarded_declaration"],candidate["forwarded_body_sha256"],
            factory_source["selected_concrete"],rendered["prior_source"]["byte_inputs"],rendered["prior_descriptor"],hand_prefix+names["LowerFactory"],class_abi])
        generated_abi=checked_json_digest(["go2rust-forwarded-factory-private-render/v1",source_abi,candidate["public_interface"],factory_source["selected_concrete"],old_abi,
            rendered["original_error_root"],names,closed,class_abi,lower_abi,shared.SOURCE_MANIFEST,row["prior_descriptor_sha256"]])
        measured={
            "Iterator":("4fff7465ce2d58ffa8b1dee243e9785059a6a8c1a7fe086aa84189bd857bd267","873670200393edb11de8691214b44830ac204c4308e197c9500e327764cf80aa","f870dc85d11cdbc805ac58ae60142c76001759b96f6ab1966ac639ec72168cf0"),
            "ReverseIterator":("b55e4bd3c1632095b118a486d3c94c3b42e84dc1708b46ef7af850f0c41ffbc3","6ba2185dd8b103b3171d2ef3b38ffdb342885be477fe30b079ff080ac80b3ba0","b7e723b7b0f4b98cd0802458ecf8614e73c41da13b80b42fa8430d447d8a4caf"),
        }
        require((generated_abi,class_abi,lower_abi)==measured[direction],"different independently measured v4/v2 factory ABIs")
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
    domain_raw=physical(overlay/"selected-domain-observer-source.json");domain_pin=pin(domain_raw)
    marker="ACTUAL checked selected concrete wider-only Domain observer published receipt SHA256="+domain_pin[1]+" bytes="+str(domain_pin[0])
    require(output.count(marker)==1,"different exact completed source Domain receipt")
    d=json.loads(domain_raw);src=d["source"];method=src["Method"];caller=src["Caller"]
    source=tracked(repo,FIXTURE+"native_domain_probe.go")
    fields=[{"name":"start","ordinal":9},{"name":"end","ordinal":10}]
    require(sha(source)==NATIVE_SHA and caller["go_sha256"]==NATIVE_SHA and
        caller["declaration_sha256"]=="bbad911eb1c0bd96749fe235ca89f150aa965cb03763bfe8ab8ef9939177f7bb" and caller["body_sha256"]=="776744657d277b708e8420e450222af02c2a4be4a3fb9464018904d6cfd8950c" and
        method["id"]=="go.method/v1:treedb.dev/internal/tree#Iterator.Domain" and method["go_sha256"]=="39b864102630b7156cc07590a100b818d6b730c4e3743b057816559d52f20e6c" and
        method["declaration_sha256"]=="e0a7d4d8fe20d3af84d77e6810fdba7bfbe5dc7652c458951cd535607d0d8e17" and method["body_sha256"]=="e0630c3c0686503099161c694f7d089fe45a85215e3dbe59c9beed9febb7b089" and
        src["selected_concrete"]=="treedb.dev/internal/tree#Iterator" and src["fields"]==fields and src["full_slice_return_admission"] is False and
        all(src[x] is True for x in ("needs_independent_live_owner","needs_independent_retained_descriptor_observation","needs_independent_raw_string_bytes","needs_independent_source_bound_input_receipt")),
        "different actual selected concrete Domain and observer source")
    srcabi=checked_json_digest(["go2rust-checked-original-retained-bound-fields/v1",src["selected_concrete"],method["id"],method["declaration_sha256"],method["body_sha256"],
        caller["id"],caller["declaration_sha256"],caller["body_sha256"],fields])
    observer=checked_json_digest(["go2rust-private-retained-bound-observation/v2",srcabi,fields,
        "checked_derived_read+independent_source_bound_input_receipt->Outcome<(Option<(owned_bytes,source_cap)>,Option<(owned_bytes,source_cap)>)>"])
    binding={"ObserverABI":observer,"QualifiedSymbol":"crate::hand_operations::observe_retained_bounds","QualifiedInputReceipt":"crate::hand_operations::RetainedBoundInputReceipt","Maximum":65536}
    binding_sha=checked_json_digest(["go2rust-retained-bounds-private-provider-binding/v2",observer,binding["QualifiedSymbol"],binding["QualifiedInputReceipt"],65536])
    names={"Wrapper":"generated_bounds_observer","Child":"Child","RootRole":"RootRole","HandModule":"hand_operations","Snapshot":"observe_retained_bounds","InputReceipt":"RetainedBoundInputReceipt"}
    generated=checked_json_digest(["go2rust-private-generated-retained-bounds-observation/v2",srcabi,observer,names,binding,binding_sha])
    require(src["source_abi"]==srcabi and src["observer_abi"]==observer and d["independent_binding"]==binding and
        d["binding_sha256"]==binding_sha and d["generated_abi"]==generated and len({srcabi,observer,binding_sha,generated})==4,
        "different independently authorized explicit source descriptor input ABI")
    for row in rows:
        classes=row["public_projection"]["classes"]
        members=[m for c in classes if c["selected_for_candidate"] and c["nominal"]==src["selected_concrete"] for m in c["methods"] if m["name"]=="Domain"]
        require(len(members)==1 and members[0]["public"] is False and members[0]["declaration"]==method["id"] and
            members[0]["declaration_sha256"]==method["declaration_sha256"] and members[0]["body_sha256"]==method["body_sha256"],"different actual wider-only Domain source roster")
    body=d["rust"].encode()
    require(pin(body)==DOMAIN_BODY,"different exact checked generated Domain observer body")
    write(proof/"selected-domain-observer-source.json",domain_raw)
    return bodies,d,{"forwarded-factory-source.json":factory_pin,"selected-domain-observer-source.json":domain_pin}

def restore_exact_domain_selector(original,source):
    require(git(original,"rev-parse","HEAD")==old.ORIGINAL and git(original,"rev-parse","HEAD^{tree}")==old.ORIGINAL_TREE and
        git(original,"status","--porcelain","--untracked-files=all")=="?? "+old.SOURCE_SELECTOR,
        "different actual pinned original and unique fresh public source selector")
    selector=original/old.SOURCE_SELECTOR
    require(physical(selector)==source and sha(source)==NATIVE_SHA,"different exact checked native caller source")
    selector.unlink();selector.parent.rmdir()
    source_pin(original,old.ORIGINAL,old.ORIGINAL_TREE)

def prepare_stage(repo,overlay,copied,work,proof,bodies,caller,pins):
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
    for name,leaf,digest in (("reader","reader_domain.rs","759c659c970de98d7af041597560a2856bb69f216b2cda7a03d0800e1c366c5f"),
                            ("hand_operations","hand_domain.rs","9eae00c1c63aa124e2cd67868bf97282df73cbdf6d146e9f0d578154ebfb3911")):
        raw=tracked(repo,FIXTURE+leaf)
        require(sha(data[name])==CANDIDATE_PINS[name] and sha(raw)==digest and raw not in data[name],"different actual independent source metadata Domain lower append")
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
    iterator=old_generated
    write(proof/"actual-generated-original-iterator.rs",iterator)
    public=b"""use crate::original_readonly::Child;
use crate::generated_resource::RootRole;
use crate::go_native_owned_resource_lifecycle::{Outcome,ReceiverErrorPolicy,checked_derived_read};
use crate::go_native_readonly_snapshot::LocalResourceOperationFault;
"""+caller["rust"].encode()
    require(pin(public)==DOMAIN_MODULE,"different exact generated nonescaping Domain caller source module")
    write(proof/"actual-generated-selected-domain-caller.rs",public)
    for name in ("physical-source-overlay.json","source-authored-candidate-profile.json","source-authored-manifest.json"):
        write(proof/name,physical(sp/name))
    jsonfile(proof/"factory-effective-source-candidate.json",{"counterpart":GENERATED_PATH,"generated":pin(module),
        "body_pins":[pin(b) for b in bodies],"physical_hand_class_modules":{name:pin(raw) for name,raw in data.items()},
        "generated_iterator":pin(iterator),"private_selected_domain_caller":pin(public),"public_interface_box_admitted":False,"full_owner_admission":False})
    return stage,module,iterator,public,data

def rust_domain(repo,original,overlay,minlz,work,db,proof,bodies,caller,pins):
    copied=work/"minlz-source";minlz_rows=deps.copy_minlz(minlz,copied,proof)
    stage,generated,iterator,public,modified=prepare_stage(repo,overlay,copied,work,proof,bodies,caller,pins)
    crate=work/"rust-live";crate.mkdir()
    for name in sorted(census(stage/"src")):
        if name=="lib.rs" or (Path("src")/name).as_posix()==shared.RUST_PATH:continue
        module=name.removesuffix(".rs")
        raw=modified.get(module)
        write(crate/"src"/name,raw if raw is not None else physical(stage/"src"/name))
    write(crate/GENERATED_PATH,generated);write(crate/shared.RUST_PATH,iterator);write(crate/CALLER_PATH,public)
    visible=tracked(repo,"internal/compiler/runtime/go_native_visible_byte_input.rs","040ea4fb4b8b26585b7988abf373300d017df023")
    write(crate/"src/go_native_visible_byte_input.rs",visible)
    source=tracked(repo,FIXTURE+"rust_domain_main.rs")
    require(sha(source)==RUST_FIXTURE_SHA,"different independently pinned Domain Rust input caller")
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
        "licenses":licenses,"generated_readonly":pin(generated),"generated_iterator":pin(iterator),"selected_domain":pin(public)})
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
        run(proof,"rust-"+mode+"-domain",[binary,db],crate,env,timeout=60,expect=(b"",EXPECTED))
        old.check_db(db);source_pin(original,old.ORIGINAL,old.ORIGINAL_TREE)
        deps.no_inherited_cargo(crate,copied);deps.verify_copy(copied,minlz_rows)
        require(pin(physical(binary))==bp and census(crate)==before and census(vendor)==vendor_before and
            pin(physical(Path(linked["library"])))==tuple(linked["library_pin"]) and pin(physical(Path(linked["dep_info"])))==tuple(linked["dep_info_pin"]),
            "changed actual linked factory source/dependency/binary custody")
        results[mode]={"binary_pin":bp,"dep_info_pin":pin(dep),"source_prerequisites":len(paths),
            "actual_minlz_linked_prerequisites":len(linked["prerequisites"]),"minlz_dep_info":linked["dep_info_pin"]}
        print("ACTUAL "+mode+" ORIGINAL SELECTED DOMAIN OBSERVER LINKED COMPONENT "+json.dumps(results[mode],sort_keys=True),flush=True)
    return {"readonly":pin(generated),"iterator":pin(iterator),"selected_domain":pin(public)},results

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
    source=tracked(a.repo,FIXTURE+"native_domain_probe.go")
    rust_source=tracked(a.repo,FIXTURE+"rust_domain_main.rs")
    require(sha(source)==NATIVE_SHA and sha(rust_source)==RUST_FIXTURE_SHA,"different independently pinned paired source input fixtures")
    # This is the explicit input descriptor profile, fixed before native
    # execution, not copied from a native observer output or Rust Vec cap.
    jsonfile(proof/"independent-source-bound-input-profile.json",{
        "profile":"fresh nil or nonnil exact source length==capacity; no backing alias, extra capacity or mutation",
        "native_source":pin(source),"rust_input_source":pin(rust_source),
        "rows":[["nil",None,None,False],["empty-start",["",0,0],["alpha/0002",10,10],False],
                ["reverse",["alpha/0001",10,10],["alpha/0003",10,10],True],["empty-end",None,["",0,0],False]],
        "fixed_before_native":True,"native_observer_output_used_as_input":False})
    restore_exact_domain_selector(a.original,source)
    env={k:v for k,v in os.environ.items() if k not in {"RUSTY_GOPHER_ORIGINAL_VALID_FRESH_SOURCE","RUSTY_GOPHER_ORIGINAL_VALID_FRESH_PROOF",
        "RUSTY_GOPHER_ORIGINAL_DB_FACTORY_CHECKED_SOURCE","RUSTY_GOPHER_ORIGINAL_DB_FACTORY_GENERATED_SOURCE","RUSTY_GOPHER_ORIGINAL_DB_FACTORY_PUBLIC_PROJECTION","RUSTY_GOPHER_ORIGINAL_DB_FACTORY_PUBLIC_CALLER","RUSTY_GOPHER_ORIGINAL_DOMAIN_SOURCE","GH_TOKEN","GITHUB_TOKEN"}}
    env.update(GOENV="off",GOWORK="off",GOTOOLCHAIN="local",GOOS="linux",GOARCH="amd64",GOAMD64="v1",CGO_ENABLED="0",
        GOFLAGS="",GOEXPERIMENT="",GOPROXY="off",GONOPROXY="none",GOSUMDB="off",GOVCS="*:off",GOPRIVATE="")
    go_tool=Path(shutil.which("go") or "").resolve(strict=True)
    shared.check_toml_paths();shared.check_standalone_custody();shared.check_dependency_and_tool_paths();shared.check_go_module_path()
    native.check_snapshot_inputs()
    db=a.work/"database";old.restore_db(a.writer,db,proof)
    native_binary=native.native_snapshot_probe(a.repo,a.original,a.work,db,proof,env,go_tool,
        fixture=FIXTURE,native="native_domain_probe.go",module="treedb.dev/domain-observer-probe",binary_name="native-original-domain",
        expected=EXPECTED,tag="native-original-domain")
    generated,results=rust_domain(a.repo,a.original,a.overlay,a.minlz,a.work,db,proof,bodies,caller,pins)
    old.check_db(db)
    for tag in ("native-original-domain","rust-debug-domain","rust-release-domain"):
        err=physical(proof/(tag+".stderr"));out=physical(proof/(tag+".stdout"))
        require(err==EXPECTED and out==b"","different actual exact native/factory transcript")
        print("ACTUAL "+tag+" stderr_sha256="+sha(err)+" stdout_sha256="+sha(out),flush=True)
        print(err.decode(),end="",flush=True)
    result={"status":"PASS","native_binary":native_binary,"physical_generated_original":generated,"rust":results,
        "actual_generated_factory_callers":["original_readonly::generated_iterator","original_readonly::generated_reverse_iterator"],
        "checked_concrete_wider_only_caller":"domain_caller::generated_bounds_observer","public_interface_member":False,
        "source_bound_input_descriptor_profile":"independently specified exact fresh nil/bytes/len==cap before native, same retained child hand bytes checked",
        "private_extra_capacity_and_wrong_receipt_refused":True,"full_domain_slice_return_admission":False,
        "native_concrete_type":"*treedb.dev/internal/tree.Iterator","selected_physical_root":[9,0x9083,0x0003],"observations":EXPECTED.decode(),
        "same_live_parent":True,"native_original_source_snapshot":True,
        "old_valid_key_copy_value_copy_runtime_replayed":False,"old_writer_reexecuted":False,"alternate_class_observed":False,
        "after_close_tested":False,"source_error_identity_claim":False,"public_interface_box_claim":False,"full_owner_admission":False}
    jsonfile(proof/"RESULT.json",result);print(json.dumps(result,sort_keys=True),flush=True)
if __name__=="__main__":
    main()
