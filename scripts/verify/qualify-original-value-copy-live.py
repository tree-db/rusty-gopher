#!/usr/bin/env python3
"""Fresh real original ValueCopy caller with explicit mutable lower.

Use the exact source-authored checked upper, separate typed mutable snapshot,
fresh native first and selected exact stream, then Go-free locked Rust D/R.
No earlier Value/KeyCopy/Valid executable, writer, invalid/closed cursor,
borrowed view or broader source-error/owner activation.
"""
import argparse
import importlib.util
import json
import os
from pathlib import Path
import re
import shutil
import sys

FOLDER=Path(__file__).resolve(strict=True).parent
spec=importlib.util.spec_from_file_location("owned_key_copy_qualified_source_helpers",FOLDER/"owned-observer-copy-source.py")
if spec is None or spec.loader is None:raise ValueError("missing exact byte-copy source helper")
key=importlib.util.module_from_spec(spec);spec.loader.exec_module(key)
old=key.old;shared=key.shared;deps=key.deps
require,sha,pin,physical,blob,write,jsonfile,git,source_pin,tracked,census,run=(
    getattr(shared,name) for name in ("require","sha","pin","physical","blob","write","jsonfile","git","source_pin","tracked","census","run"))
VALUE="go.method/v1:treedb.dev/internal/tree#Iterator.ValueCopy"
VIEW="go.method/v1:treedb.dev/internal/tree#Iterator.UnsafeValue"
VALUE_DECL="80a727b148959182e76ec46b82e52e99ad920c07c3c9f47e37bebe7d471e5f9a"
VALUE_BODY="d56f0c38f6f5f95a43d4afa8ce8b8340b29e4a1c58765839c38a3f7f8c60cb77"
VIEW_DECL="fac6e3579023d87c3065b4e16d7a48bc8346fdc17389edb5b9777a03164ed9df"
VIEW_BODY="b2df003abb43b81e78e177f07032a35f7d00b1522b23142c7a923955eb399e2d"
GENERATED_ABI="50a319f9a3a76530cf1f627b2650364f7a682778ca44f27c1bf950604203cf4d"
SNAPSHOT_ABI="4e4107928da607fc5b6a01dd9c620181ebe6fd9c8ae4a4df8ee77a9e1c188dbf"
LOWER_ABI="ffe9c802390b87eeb23cd05dfe7080b58ca6260fb9414eba7018eabc151ba295"
LOWER_ACCESS="parent_read_child_write"
LIBRARY_SHA="f8c90c3d76c2c91a54883c245f549c1285aba2baf1dc3c1a1c22fa7562aefc23"
RENDERED_PIN=(2083,"6c6dbf5fc177dbaece9dd3398047f00d205dc811c089d34ba7fe24f5a88d5e30")
KEY_COUNTERPART=(4275,"1726588d4ef73ca6e819f1e7968203927d868cdae7f34700b08c50dde202adb6")
ROOT_NAME="original-value-copy-component"
FIXTURE="testdata/typed_ir/treedb_original_iterator_value_copy_component/"
TEST="TestTypedIRActualOriginalIteratorValidFreshSourceProfile"
PACKAGE="example.invalid/go2rust/internal/compiler"
# Both possible empty-source distinctions are explicitly allowed for native
# only; the actual observed native stream is then the sole Rust oracle.
CHOICES=(
    b"inline 10 16 1bd71daad41b84dbbbd7d7c7e358d1a961c234bf584f8816b098eb7fcaa1fbb0\ncompressed 500 512 3a1f768ab3f29f0252a14418ae62a268c34d197514cee98abab81f13198de980\npointer 512 1024 3 1024 1298593bd0f79ff0afcab1c3010a61c97f45b21be827a31b01b04e5df3d3ae44 165\nalias 171 165 c8dbf9175399f71e5a62ae604d89c147e8a0e0caf81355fdb2dc7d4e32458a7e 1298593bd0f79ff0afcab1c3010a61c97f45b21be827a31b01b04e5df3d3ae44\nempty true false 0 1024 true 90 90\nsaved 1bd71daad41b84dbbbd7d7c7e358d1a961c234bf584f8816b098eb7fcaa1fbb0 3a1f768ab3f29f0252a14418ae62a268c34d197514cee98abab81f13198de980 c8dbf9175399f71e5a62ae604d89c147e8a0e0caf81355fdb2dc7d4e32458a7e 1298593bd0f79ff0afcab1c3010a61c97f45b21be827a31b01b04e5df3d3ae44 171 165\n",
    b"inline 10 16 1bd71daad41b84dbbbd7d7c7e358d1a961c234bf584f8816b098eb7fcaa1fbb0\ncompressed 500 512 3a1f768ab3f29f0252a14418ae62a268c34d197514cee98abab81f13198de980\npointer 512 1024 3 1024 1298593bd0f79ff0afcab1c3010a61c97f45b21be827a31b01b04e5df3d3ae44 165\nalias 171 165 c8dbf9175399f71e5a62ae604d89c147e8a0e0caf81355fdb2dc7d4e32458a7e 1298593bd0f79ff0afcab1c3010a61c97f45b21be827a31b01b04e5df3d3ae44\nempty true true 0 0 false 90 90\nsaved 1bd71daad41b84dbbbd7d7c7e358d1a961c234bf584f8816b098eb7fcaa1fbb0 3a1f768ab3f29f0252a14418ae62a268c34d197514cee98abab81f13198de980 c8dbf9175399f71e5a62ae604d89c147e8a0e0caf81355fdb2dc7d4e32458a7e 1298593bd0f79ff0afcab1c3010a61c97f45b21be827a31b01b04e5df3d3ae44 171 165\n",
)

def checked_source_events(raw):
    events=[json.loads(line) for line in raw.splitlines()]
    pkg=[r for r in events if r.get("Package")==PACKAGE and not r.get("Test")]
    rows=[r for r in events if r.get("Package")==PACKAGE and r.get("Test")==TEST]
    require(sum(r.get("Action")=="start" for r in pkg)==1 and pkg[0].get("Action")=="start" and
        sum(r.get("Action")=="pass" for r in pkg)==1 and pkg[-1].get("Action")=="pass" and
        not any(r.get("Action") in ("fail","skip") for r in pkg) and
        sum(r.get("Action")=="run" for r in rows)==1 and rows[0].get("Action")=="run" and
        sum(r.get("Action")=="pass" for r in rows)==1 and rows[-1].get("Action")=="pass" and
        not any(r.get("Action") in ("fail","skip") for r in rows) and not any(r.get("Action")=="fail" for r in events),
        "different actual source-only ValueCopy source test/package outcome")
    require(events.index(pkg[0])<events.index(rows[0]) and events.index(pkg[-1])>events.index(rows[-1]),
        "different actual ordered source package/test completion")
    return rows

def check_receipt_events():
    # Pure complete package/test framing control, no original source or app.
    start={"Package":PACKAGE,"Action":"start"}
    run={"Package":PACKAGE,"Test":TEST,"Action":"run"}
    test_pass={"Package":PACKAGE,"Test":TEST,"Action":"pass"}
    package_pass={"Package":PACKAGE,"Action":"pass"}
    encode=lambda rows:("\n".join(json.dumps(r) for r in rows)+"\n").encode()
    require(checked_source_events(encode([start,run,test_pass,package_pass]))==[run,test_pass],
        "different complete source package framing control")
    for rows in ([start,run,test_pass],[start,run,test_pass,{"Package":PACKAGE,"Action":"fail"}],
                 [start,start,run,test_pass,package_pass],[start,run,test_pass,package_pass,package_pass],
                 [run,test_pass,package_pass]):
        try: checked_source_events(encode(rows))
        except ValueError: continue
        raise ValueError("accepted truncated or contradictory source package completion")

def checked_receipts(source_json,proof):
    raw=physical(source_json)
    rows=checked_source_events(raw)
    text="".join(r["Output"] for r in rows if r.get("Action")=="output")
    def receipt(label):
        lines=[line for line in text.splitlines() if label in line]
        require(len(lines)==1 and lines[0].endswith(" (no original app or lower behavior executed)"),"different complete actual source receipt "+label)
        data=lines[0].split(label,1)[1].removesuffix(" (no original app or lower behavior executed)")
        return json.loads(data)
    prior=receipt("ACTUAL preserved original KeyCopy source-only receipt=")
    value=receipt("ACTUAL checked original ValueCopy source-only mutable lower receipt=")
    key.validate_key_candidate(prior)
    require(value["Declaration"]==VALUE and value["ViewDeclaration"]==VIEW and value["FileSHA256"]==value["ViewFileSHA256"]==key.FILE_SHA and
        value["DeclarationSHA256"]==VALUE_DECL and value["BodySHA256"]==VALUE_BODY and value["ViewDeclarationSHA256"]==VIEW_DECL and value["ViewBodySHA256"]==VIEW_BODY and
        value["GeneratedABI"]==GENERATED_ABI and value["SnapshotABI"]==SNAPSHOT_ABI and value["LowerSourceABI"]==LOWER_ABI and
        value["LowerStateAccess"]==LOWER_ACCESS and value["LowerDescriptorSHA256"]==LIBRARY_SHA and
        value["GoVersion"]==value["ViewGoVersion"]=="go1.26.0" and value["ByteGrowthProfile"]=="independent-go1.26.3-linux-amd64-v1-stock-byte-heap-classes" and
        value["ViewField"]=="" and value["ViewOrdinal"]==-1 and value["NeedsIndependentLiveOwnerSnapshot"] is True and
        value["NeedsQualifiedByteGrowth"] is True and value["NeedsIndependentLowerEffectAdmission"] is True and pin(value["Rust"].encode())==RENDERED_PIN,
        "different independently checked ValueCopy/UnsafeValue source effect and ABI")
    write(proof/"actual-value-copy-source-test.jsonl",raw)
    jsonfile(proof/"checked-preserved-key-copy-candidate.json",prior);jsonfile(proof/"checked-value-copy-candidate.json",value)
    return prior,value

def compose_value_source(repo,overlay,copied,stage,stage_proof,proof,receipts,classes):
    prior,value=receipts
    # Compose the previously read-only KeyCopy candidate as independently
    # rechecked original source only. Its prior executable is not built or run.
    previous=key.compose_source(repo,overlay,copied,stage,stage_proof,proof,prior,classes)
    require(pin(previous)==KEY_COUNTERPART,"different exact prior physically bound original counterpart")
    profile=json.loads(physical(stage_proof/"source-authored-candidate-profile.json"))
    rows={x["Source"]["id"]:x for x in profile["Rows"]}
    upper,lower=rows[VALUE],rows[VIEW]
    def exact(row,id,decl,body,mode,hand,policy):
        x=row["Source"]
        require(x["id"]==id and x["owner"]=="child" and x["go_file"]=="internal/tree/iterator.go" and x["go_sha256"]==key.FILE_SHA and
            x["declaration_sha256"]==decl and x["body_sha256"]==body and x["mode"]==mode and x["hand"]==hand and x["result_policy"]==policy and
            re.fullmatch("[a-f0-9]{64}",x["abi_sha256"]) and row["Active"] is False and row["Disposition"]=="retained_source_only_nonactivated",
            "different separately checked actual authored source row "+id)
    exact(upper,VALUE,VALUE_DECL,VALUE_BODY,"generated_method","","original_generated_owned_copy")
    exact(lower,VIEW,VIEW_DECL,VIEW_BODY,"read_view_single","unsafe_value","transient_readonly_observer")
    descriptors={x["declaration"]:x for x in profile["Candidate"]["UnchangedPriorDescriptorCustody"]}
    descriptor=descriptors[VIEW]
    require(upper["Source"]["abi_sha256"] not in (GENERATED_ABI,SNAPSHOT_ABI) and lower["Source"]["abi_sha256"]==descriptor["checked_source_abi_sha256"]==LOWER_ABI and
        descriptor["hand"]=="unsafe_value" and descriptor["state_access"]==LOWER_ACCESS,"different independent mutable original hand read-view ABI")
    hand=physical(stage/"src/hand_operations.rs")
    require(sha(hand)==shared.HAND_SOURCE_PINS["hand_operations"] and hand.count(b"pub(crate) fn unsafe_value(")==1 and b"pub(crate) fn value_copy(" not in hand,
        "different explicit valid-only mutable hand view or unexpected copy override")
    imports=b"\nuse crate::go_native_owned_resource_lifecycle::checked_derived_write;\n"
    body=value["Rust"].encode()
    caller=b"""pub(crate) fn invoke_value_copy(receiver: Child, dst: Slice<u8>) -> Slice<u8> {
    match generated_iterator_value_copy(&receiver, dst, QUALIFIED_BYTE_CLASSES) {
        Outcome::Success(value) => value,
        Outcome::SourceError(_) => panic!("unsupported handwritten copy source error role"),
        Outcome::Unsupported(fault) => panic!("unsupported explicit handwritten copy operation: {:?}", fault),
    }
}
"""
    require(previous.count(b"pub(crate) fn invoke_key_copy(")==1 and previous.count(b"const QUALIFIED_BYTE_CLASSES:")==1 and
        b"generated_iterator_value_copy" not in previous,"different preserved original KeyCopy source counterpart")
    generated=previous+imports+body+caller
    start=len(previous)+len(imports)
    write(proof/"actual-generated-original-value-copy.rs",generated)
    jsonfile(proof/"value-copy-effective-source-candidate.json",{"schema":"go2rust-original-value-copy-component-source-candidate/v1",
        "path":shared.RUST_PATH,"original_value_copy":upper["Source"],"original_mutating_view":lower["Source"],"prior_hand_descriptor":descriptor,
        "checked_generated_abi":GENERATED_ABI,"independent_snapshot_abi":SNAPSHOT_ABI,"mutable_parent_child_access":LOWER_ACCESS,
        "generated_body":{"start":start,"end":start+len(body),"pin":pin(body)},
        "generated_caller":{"start":len(generated)-len(caller),"end":len(generated),"pin":pin(caller)},
        "preserved_prior_generated_source":pin(previous),"physical_counterpart":pin(generated),
        "handoff":{"module":"hand_operations","function":"unsafe_value","pin":pin(hand),"view_escapes":False},
        "all_other_source_rows_unchanged":True,"full_owner_admission":False})
    return generated

def main():
    if sys.argv[1:]==["--check-receipt-events"]:
        check_receipt_events();print("PASS exact source package/test receipt completion");return
    p=argparse.ArgumentParser(description=__doc__)
    for name in ("repo","original","overlay","minlz","writer","source-json","work"):p.add_argument("--"+name,type=Path,required=True)
    a=p.parse_args()
    check_receipt_events()
    for path in (a.repo,a.original,a.overlay,a.minlz):
        require(path.is_absolute() and path.resolve(strict=True)==path and path.is_dir(),"different actual canonical source path")
    require(a.work.is_absolute() and not a.work.exists() and a.work.parent.resolve(strict=True)==a.work.parent,"different fresh ValueCopy output")
    for helper in ("owned-observer-copy-source.py","owned-observer-native-input.py","owned-observer-component-custody.py","qualify-owned-observer-dependency-custody.py","verify-typed-ir.py"):
        require(physical(FOLDER/helper)==tracked(a.repo,"scripts/verify/"+helper),"different actual maintained qualification helper "+helper)
    a.work.mkdir();proof=a.work/"proof";proof.mkdir()
    receipts=checked_receipts(a.source_json,proof)
    old.restore_original_checkout(a.original)
    env={k:v for k,v in os.environ.items() if k not in {"RUSTY_GOPHER_ORIGINAL_VALID_FRESH_SOURCE","RUSTY_GOPHER_ORIGINAL_VALID_FRESH_PROOF","RUSTY_GOPHER_ORIGINAL_VALUE_COPY_CHECKED_SOURCE","GH_TOKEN","GITHUB_TOKEN"}}
    env.update(GOENV="off",GOWORK="off",GOTOOLCHAIN="local",GOOS="linux",GOARCH="amd64",GOAMD64="v1",CGO_ENABLED="0",
        GOFLAGS="",GOEXPERIMENT="",GOPROXY="off",GONOPROXY="none",GOSUMDB="off",GOVCS="*:off",GOPRIVATE="")
    go_tool=Path(shutil.which("go") or "").resolve(strict=True)
    classes=key.checked_classes(a.repo,proof,env,go_tool)
    shared.check_toml_paths();shared.check_standalone_custody();shared.check_dependency_and_tool_paths();shared.check_go_module_path()
    db=a.work/"database";old.restore_db(a.writer,db,proof)
    native=old.native_probe(a.repo,a.original,a.work,db,proof,env,go_tool,
        fixture=FIXTURE,native="native_value_copy_probe.go",module="treedb.dev/value-copy-probe",binary_name="native-original-value-copy",
        expected=CHOICES,tag="native-original-value-copy",source_proof="fresh-native-value-copy-source.go")
    actual=physical(proof/"native-original-value-copy.stderr")
    require(actual in CHOICES and physical(proof/"native-original-value-copy.stdout")==b"","different actual original native stream")
    print("ACTUAL native ValueCopy selected exact observed empty result "+("nonnil reused" if actual==CHOICES[0] else "nil"),flush=True)
    generated,results=key.rust_copy(a.repo,a.original,a.overlay,a.minlz,a.work,db,proof,receipts,classes,root_name=ROOT_NAME,
        fixture=FIXTURE,rust="rust_value_copy_main.rs",expected=actual,tag="value-copy",compose=compose_value_source)
    old.check_db(db)
    for tag in ("native-original-value-copy","rust-debug-value-copy","rust-release-value-copy"):
        err=physical(proof/(tag+".stderr"));out=physical(proof/(tag+".stdout"))
        require(err==actual and out==b"","different exact retained native-selected ValueCopy stream")
        print("ACTUAL "+tag+" stderr_sha256="+sha(err)+" stdout_sha256="+sha(out),flush=True)
        print(err.decode(),end="",flush=True)
    result={"status":"PASS","native_binary":native,"physical_generated_original":generated,"rust":results,"actual_original_generated_caller":"original_iterator::invoke_value_copy",
        "native_concrete_type":"*treedb.dev/internal/tree.Iterator","observations":actual.decode(),"native_empty_destination_reused":actual==CHOICES[0],
        "lower_mutable_access":LOWER_ACCESS,"old_valid_or_key_copy_runtime_replayed":False,"old_writer_reexecuted":False,"escaping_view":False,
        "after_close_or_invalid_cursor_tested":False,"source_error_identity_claim":False,"full_owner_admission":False}
    jsonfile(proof/"RESULT.json",result);print(json.dumps(result,sort_keys=True),flush=True)
if __name__=="__main__":
    main()
