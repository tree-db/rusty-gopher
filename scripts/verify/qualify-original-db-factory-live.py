#!/usr/bin/env python3
"""Fresh actual original factory wrapper selection and scoped private runtime.

Native original public forward/reverse factories run first on the approved
immutable synthetic DB, using an exact private original module snapshot.
Only after exact native success are the two physically generated private
source bodies compiled and exercised in Go-free Rust debug and release.
No old Valid/KeyCopy/ValueCopy application, alternate-class claim, public
Go interface-box/error identity, or after-Close behavior is admitted.
"""
import argparse
import importlib.util
import json
import os
from pathlib import Path
import shutil

FOLDER=Path(__file__).resolve(strict=True).parent
def load_sibling(name,file):
    spec=importlib.util.spec_from_file_location(name,FOLDER/file)
    if spec is None or spec.loader is None:raise ValueError("missing exact factory helper "+file)
    module=importlib.util.module_from_spec(spec);spec.loader.exec_module(module);return module
native=load_sibling("owned_factory_native_snapshot","owned-observer-native-snapshot.py")
deps=load_sibling("owned_factory_dependency_custody","qualify-owned-observer-dependency-custody.py")
shared=native.shared;old=native.old
require,sha,pin,physical,write,jsonfile,source_pin,tracked,census,run=(
    getattr(shared,name) for name in ("require","sha","pin","physical","write","jsonfile","source_pin","tracked","census","run"))
FIXTURE="testdata/typed_ir/treedb_original_db_factory_component/"
ROOT_NAME="original-db-factory-component"
GENERATED_PATH="src/go/readonly/readonly.rs"
RECEIPT=(62519,"169b7c94b6a564616288750d1d7dd8f448d89992defe6be7a3d1f86f04113244")
PACKAGE="example.invalid/go2rust/internal/compiler"
TEST="TestTypedIRActualOriginalIteratorValidFreshSourceProfile"
ROWS=[
    ("Iterator","iterator","98ab6fe2264694e1cccea71c879ad04ec7d4f85ad35a2217fc7908894d4bf31f",
     "fab8793dfeef6b16b8cc6a9e7783ecc29551d2bb4419c14a1643530575255f3c",
     "e2b6968a96ba3c031e7e187d4645a5c66031d7fd96e364be5f04864dd10cc936",
     "2a8be604b724e2c8f4c6c4ab4c67a117979a983457db5f364ab9896e13fd03a6",
     "61cb5d746b60313b1cef51ca3301e082d334172b2e6c2824f84220c24e59d52a"),
    ("ReverseIterator","reverse_iterator","78879375b85447948cfbfd0c5f3ae68f9854a22cff0019bbb456f89e7935c53e",
     "a59210319a72b834d106c1a2cfb3c444fc6dfbcc99a338b3db005fca76371291",
     "e165a82a1f9d434daaf8b9736641e548825bb529c9b8bd8b337a52d32a90d63c",
     "a9e3e42066f81f71af71e8d7a421db1fc56321135e90c21817303de737806cb4",
     "754c2d1b969abaec618578973ba2f57b958f72f3f1ba017aa77415f17b378096"),
]
CLASS_ABI="46d058516c2c6b9cb96e9f3468db51f775b08511928d9c3fd979f7cf40e1166f"
CANDIDATE_PINS={"root_read":"0a52b96dc95b15096c6743761c6c67edea3b05d2d7fba82e47814246427b3807",
    "reader":"078d478a359e9099d9f05fd01ee744c025f832fb30c87836a49787275c0cd157",
    "hand_operations":"cc11c40f96af75ee23ca0c6683c70ed45d8ab28630879081906d1675fd7e323d"}
EXPECTED=b"forward alpha/0000 true\nreverse alpha/0002 true\ndistinct true\nforward-step alpha/0001 alpha/0002\nreverse-step alpha/0001 alpha/0001\nnil-bounds alpha/0000 true\nempty-upper false true\n"

def checked_factory_receipt(overlay,source_json,proof):
    raw=physical(overlay/"forwarded-factory-source.json")
    require(pin(raw)==RECEIPT,"different exact actual published source factory receipt")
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
    marker="ACTUAL checked original DB forward/reverse exact published factory receipt SHA256="+RECEIPT[1]+" bytes="+str(RECEIPT[0])
    require(output.count(marker)==1,"different actual source test published factory receipt digest")
    rows=json.loads(raw)
    require(len(rows)==2,"different exact actual forward/reverse candidate receipt roster")
    bodies=[]
    for row,seen in zip(rows,ROWS,strict=True):
        direction,hand,old_abi,abi,closed,lower,body_sha=seen
        candidate=row["candidate"];rendered=row["rendered"]
        id_="go.method/v1:treedb.dev/readonly#DB."+direction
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
            rendered["generated_abi"]==abi and rendered["closed_observation_abi"]==closed and rendered["class_observation_abi"]==CLASS_ABI and rendered["selected_lower_abi"]==lower and
            all(rendered[x] is True for x in ("needs_independent_retained_fresh_bound_admission","needs_independent_public_interface_box","needs_independent_original_error_identity","needs_independent_live_owner_and_class")) and
            rendered["executable_owner_admission"] is False,"different exact independent source factory ABI/ownership "+direction)
        body=rendered["private_generated_body"].encode()
        require(sha(body)==body_sha and ("candidate body SHA256="+body_sha) in output,"different actual private generated factory body")
        bodies.append(body)
    write(proof/"actual-factory-source-test.jsonl",events_raw)
    write(proof/"forwarded-factory-source.json",raw)
    return bodies

def candidate_hand_sources(repo,stage):
    base={name:physical(stage/"src"/(name+".rs")) for name in CANDIDATE_PINS}
    for name,raw in base.items():require(sha(raw)==shared.HAND_SOURCE_PINS[name],"different independently authenticated prior hand module "+name)
    root=base["root_read"]+tracked(repo,FIXTURE+"root_factory.rs")
    reader=base["reader"]
    edits=[
        (b"use crate::root_read::{Child,RootFault,decode_children};",b"use crate::root_read::{Child,RootFault,decode_factory_children,CheckedFactoryRootClass};"),
        (b"opts:OpenOptions,children:Vec<Child>,frontiers:BTreeMap<u32,u64>,closed:bool,",b"opts:OpenOptions,children:Vec<Child>,frontiers:BTreeMap<u32,u64>,factory_root_class:CheckedFactoryRootClass,closed:bool,"),
        (b"let children=decode_children(&index,checked.selected,opts.max_key_bytes).map_err(ReaderError::Layout)?;",b"let (children,factory_root_class)=decode_factory_children(&index,checked.selected,opts.max_key_bytes).map_err(ReaderError::Layout)?;"),
        (b"children,frontiers:checked.frontiers,closed:false,",b"children,frontiers:checked.frontiers,factory_root_class,closed:false,"),
    ]
    for before,after in edits:
        require(reader.count(before)==1 and after not in reader,"different exact factory Reader source seam")
        reader=reader.replace(before,after,1)
    inverse=reader
    for before,after in reversed(edits):
        require(inverse.count(after)==1,"different exact new Reader source seam");inverse=inverse.replace(after,before,1)
    require(inverse==base["reader"],"unrelated Reader source rewrite")
    reader+=tracked(repo,FIXTURE+"reader_factory.rs")
    hand=base["hand_operations"]+tracked(repo,FIXTURE+"hand_factory.rs")
    result={"root_read":root,"reader":reader,"hand_operations":hand}
    require(all(sha(result[name])==digest for name,digest in CANDIDATE_PINS.items()),"different exact factory hand/class source candidate")
    return result

def prepare_stage(repo,overlay,copied,work,proof,bodies):
    # The original source stage helper is qualified for exactly its prior
    # overlay roster; independently verify the one new receipt and exclude
    # it only from that private prior-source assembly input.
    filtered=work/"verified-source-overlay";filtered.mkdir()
    before=census(overlay)
    require("forwarded-factory-source.json" in before and before["forwarded-factory-source.json"]==RECEIPT,
        "different independently verified source overlay factory addition")
    for name,p in before.items():
        if name=="forwarded-factory-source.json":continue
        raw=physical(overlay/name);require(pin(raw)==p,"changed actual source overlay")
        write(filtered/name,raw)
    require(census(overlay)==before,"changed actual original source overlay during staging")
    stage=work/"source-stage";stage.mkdir();sp=work/"source-stage-proof";sp.mkdir()
    old_generated=shared.assemble(repo,filtered,copied,stage,sp)
    require(pin(old_generated)==shared.VALID_GENERATED,"different independently preserved prior source counterpart")
    data=candidate_hand_sources(repo,stage)
    module=b"""use crate::go_native_local_resource::LocalResourceHandle;
use crate::go_native_owned_resource_lifecycle::{DerivedHandle,Outcome,ReceiverErrorPolicy,construct_derived_resource};
use crate::go_native_readonly_snapshot::LocalResourceOperationFault;
use crate::generated_resource::RootRole;
pub(crate) type Parent = LocalResourceHandle<crate::hand_operations::Database>;
pub(crate) type Child = DerivedHandle<crate::hand_operations::Database,crate::hand_operations::Cursor>;
"""+bodies[0]+bodies[1]
    write(proof/"actual-generated-original-readonly.rs",module)
    for name in ("physical-source-overlay.json","source-authored-candidate-profile.json","source-authored-manifest.json"):
        write(proof/name,physical(sp/name))
    jsonfile(proof/"factory-effective-source-candidate.json",{"counterpart":GENERATED_PATH,"generated":pin(module),
        "body_pins":[pin(b) for b in bodies],"physical_hand_class_modules":{name:pin(raw) for name,raw in data.items()},
        "prior_source_counterpart_not_linked":True,"public_interface_box_admitted":False,"full_owner_admission":False})
    return stage,module,data

def rust_factory(repo,original,overlay,minlz,work,db,proof,bodies):
    copied=work/"minlz-source";minlz_rows=deps.copy_minlz(minlz,copied,proof)
    stage,generated,modified=prepare_stage(repo,overlay,copied,work,proof,bodies)
    crate=work/"rust-live";crate.mkdir()
    for name in sorted(census(stage/"src")):
        if name=="lib.rs" or (Path("src")/name).as_posix()==shared.RUST_PATH:continue
        module=name.removesuffix(".rs")
        raw=modified.get(module)
        write(crate/"src"/name,raw if raw is not None else physical(stage/"src"/name))
    write(crate/GENERATED_PATH,generated)
    visible=tracked(repo,"internal/compiler/runtime/go_native_visible_byte_input.rs","040ea4fb4b8b26585b7988abf373300d017df023")
    write(crate/"src/go_native_visible_byte_input.rs",visible)
    source=tracked(repo,FIXTURE+"rust_factory_main.rs")
    write(crate/"src/main.rs",source);write(proof/"fresh-rust-factory-source.rs",source)
    paths=sorted((crate/"src").rglob("*.rs"))
    require(len(paths)==15 and all(p.resolve(strict=True)==p and p.is_file() for p in paths) and
        not (crate/shared.RUST_PATH).exists() and physical(crate/GENERATED_PATH)==generated,
        "different actual new factory-only linked source roster")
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
        "licenses":licenses,"generated_readonly":pin(generated)})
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
        run(proof,"rust-"+mode+"-factory",[binary,db],crate,env,timeout=60,expect=(b"",EXPECTED))
        old.check_db(db);source_pin(original,old.ORIGINAL,old.ORIGINAL_TREE)
        deps.no_inherited_cargo(crate,copied);deps.verify_copy(copied,minlz_rows)
        require(pin(physical(binary))==bp and census(crate)==before and census(vendor)==vendor_before and
            pin(physical(Path(linked["library"])))==tuple(linked["library_pin"]) and pin(physical(Path(linked["dep_info"])))==tuple(linked["dep_info_pin"]),
            "changed actual linked factory source/dependency/binary custody")
        results[mode]={"binary_pin":bp,"dep_info_pin":pin(dep),"source_prerequisites":len(paths),
            "actual_minlz_linked_prerequisites":len(linked["prerequisites"]),"minlz_dep_info":linked["dep_info_pin"]}
        print("ACTUAL "+mode+" ORIGINAL FACTORY LINKED COMPONENT "+json.dumps(results[mode],sort_keys=True),flush=True)
    return pin(generated),results

def main():
    parser=argparse.ArgumentParser(description=__doc__)
    for name in ("repo","original","overlay","minlz","writer","source-json","work"):parser.add_argument("--"+name,type=Path,required=True)
    a=parser.parse_args()
    for path in (a.repo,a.original,a.overlay,a.minlz):
        require(path.is_absolute() and path.resolve(strict=True)==path and path.is_dir(),"different factory actual canonical source path")
    require(a.work.is_absolute() and not a.work.exists() and a.work.parent.resolve(strict=True)==a.work.parent,"different fresh factory output")
    for helper in ("owned-observer-native-snapshot.py","owned-observer-native-input.py","owned-observer-component-custody.py",
                   "qualify-owned-observer-dependency-custody.py","verify-typed-ir.py"):
        require(physical(FOLDER/helper)==tracked(a.repo,"scripts/verify/"+helper),"different actual factory qualification helper "+helper)
    a.work.mkdir();proof=a.work/"proof";proof.mkdir()
    bodies=checked_factory_receipt(a.overlay,a.source_json,proof)
    old.restore_original_checkout(a.original)
    env={k:v for k,v in os.environ.items() if k not in {"RUSTY_GOPHER_ORIGINAL_VALID_FRESH_SOURCE","RUSTY_GOPHER_ORIGINAL_VALID_FRESH_PROOF",
        "RUSTY_GOPHER_ORIGINAL_DB_FACTORY_CHECKED_SOURCE","RUSTY_GOPHER_ORIGINAL_DB_FACTORY_GENERATED_SOURCE","GH_TOKEN","GITHUB_TOKEN"}}
    env.update(GOENV="off",GOWORK="off",GOTOOLCHAIN="local",GOOS="linux",GOARCH="amd64",GOAMD64="v1",CGO_ENABLED="0",
        GOFLAGS="",GOEXPERIMENT="",GOPROXY="off",GONOPROXY="none",GOSUMDB="off",GOVCS="*:off",GOPRIVATE="")
    go_tool=Path(shutil.which("go") or "").resolve(strict=True)
    shared.check_toml_paths();shared.check_standalone_custody();shared.check_dependency_and_tool_paths();shared.check_go_module_path()
    native.check_snapshot_inputs()
    db=a.work/"database";old.restore_db(a.writer,db,proof)
    native_binary=native.native_snapshot_probe(a.repo,a.original,a.work,db,proof,env,go_tool,
        fixture=FIXTURE,native="native_factory_probe.go",module="treedb.dev/factory-probe",binary_name="native-original-factory",
        expected=EXPECTED,tag="native-original-factory")
    generated,results=rust_factory(a.repo,a.original,a.overlay,a.minlz,a.work,db,proof,bodies)
    old.check_db(db)
    for tag in ("native-original-factory","rust-debug-factory","rust-release-factory"):
        err=physical(proof/(tag+".stderr"));out=physical(proof/(tag+".stdout"))
        require(err==EXPECTED and out==b"","different actual exact native/factory transcript")
        print("ACTUAL "+tag+" stderr_sha256="+sha(err)+" stdout_sha256="+sha(out),flush=True)
        print(err.decode(),end="",flush=True)
    result={"status":"PASS","native_binary":native_binary,"physical_generated_original":generated,"rust":results,
        "actual_generated_factory_callers":["original_readonly::generated_iterator","original_readonly::generated_reverse_iterator"],
        "native_concrete_type":"*treedb.dev/internal/tree.Iterator","selected_physical_root":[9,0x9083,0x0003],"observations":EXPECTED.decode(),
        "same_live_parent":True,"distinct_live_children":True,"native_original_source_snapshot":True,
        "old_valid_key_copy_value_copy_runtime_replayed":False,"old_writer_reexecuted":False,"alternate_class_observed":False,
        "after_close_tested":False,"source_error_identity_claim":False,"public_interface_box_claim":False,"full_owner_admission":False}
    jsonfile(proof/"RESULT.json",result);print(json.dumps(result,sort_keys=True),flush=True)
if __name__=="__main__":
    main()
