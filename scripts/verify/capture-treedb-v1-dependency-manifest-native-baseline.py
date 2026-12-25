#!/usr/bin/env python3
"""Observe the two previously accepted frozen original V1 dependency manifests once.

The same actual original source and full original writer input are
rejoined from the prior physical root-record/root-page evidence. Only the
two independently authored scratch observer files change. The new
observer calls the original private validator using the real original
local value-log store scanned in original order. No selected root,
DB.Open, previous native application run, V2 directory traversal, value
read, Rust or inferred provider grant.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import subprocess
import sys
import types
import zipfile

ROOT_DRIVER_SHA="02c04efd98f28af77364cbf524fe9bb7904830524b5156fe9b6c50c334ed55ce"
PRIOR_RESTORE_SHA="93010f77d64e737dc07c3863e9f2cadb8f351f53efeff50ccb9ca3e8901209b0"
ROOT_PAGE_DRIVER_SHA="7866691d972f8cdb03739faa04a1ac8abbe36a1f140fae8feaa38ba4d9e9dfff"
ROOT_PAGE_RESTORE_SHA="40c19264f61955bf777e6ffe33dce255721177904f790d8feb00aece51083d97"
ROOT_PAGE_CHECKER_SHA="aaa9ab72d4b14f83f11d3383077cc2725914a2bdbb0fbf3f1beba6e37865a738"
MANIFEST_CHECKER_SHA="bf8f621eb53d3b18413e203347deb22ef8d4aab8a98ff245de9ad4288cc981da"
CANDIDATE_HELPER_SHA="ac1de487bbd9fda2060e925237d28f48f5d8caab4f8e6ef9c4b754f27c8e06d4"
MAIN="treedb.dev/cmd/page_manifest_probe"
SELECTOR="./cmd/page_manifest_probe"
FIXTURE_SOURCE={
    "readonly/zz_go2rust_manifest_v1_probe.go":(3873,"ca203709ff531334ce953223d7590ce484d5a77a","111930b5c51d4e6d83bf5d347c17b10112f5343a8295f6505e9b9c294a11e27f"),
    "cmd/page_manifest_probe/main.go":(234,"1a5189f510c1e578b4574cf7b17e46287a4a49e6","0d99ef6870ffe2674435120e37a89ce07cd6915d94aee0f04fb2f54f7bb0f590"),
}
ORIGINAL_PATHS=("readonly/readonly.go","readonly/vlog.go","engine/page/page.go","engine/page/value_log.go")
_PHASE,_PROOF,_NEW_ORACLE_LAUNCHED="prerequisite",None,False

def req(ok,reason):
    if not ok:raise ValueError(reason)

def sha(raw):
    return hashlib.sha256(raw).hexdigest()

def load_exact(path,digest,name):
    req(path.is_absolute() and path.resolve(strict=True)==path and path.is_file() and not path.is_symlink(),
        "noncanonical exact prior source helper")
    raw=path.read_bytes()
    req(sha(raw)==digest,"different exact prior source helper: "+str(path))
    obj=types.ModuleType(name);obj.__file__=str(path)
    exec(compile(raw,str(path),"exec"),obj.__dict__)
    return obj

def source_owners(new,old,old_main):
    req(new["schema"]==old["schema"]=="go2rust-dependency-capsules/source-snapshot-v1"
        and new["root"]==old["root"] and new["main"]==MAIN and old["main"]==old_main,
        "different ordinary original selected source snapshot")
    prior={x["path"]:x for x in old["packages"]}
    actual={x["path"]:x for x in new["packages"]}
    req(len(prior)==len(old["packages"]) and len(actual)==len(new["packages"])
        and set(prior)-{old_main}==set(actual)-{MAIN},"different actual selected dependency owners")
    readonly="treedb.dev/readonly"
    for name,row in prior.items():
        if name==old_main:continue
        now=actual[name]
        if name!=readonly:
            # No original package source/export/import row, including Node,
            # may change just because the new observer calls another body.
            req(now==row,"different actual original selected source owner: "+name)
            continue
        old_added="zz_go2rust_root_page_probe.go"
        new_added="zz_go2rust_manifest_v1_probe.go"
        for key in ("go_files","compiled_go_files"):
            req(old_added in row[key] and new_added not in row[key]
                and new_added in now[key] and old_added not in now[key]
                and sorted(x for x in row[key] if x!=old_added)==sorted(x for x in now[key] if x!=new_added),
                "different original selected readonly file roster")
        req([x for x in row["files"] if x["name"]!=old_added]==[x for x in now["files"] if x["name"]!=new_added]
            and {k:v for k,v in row.items() if k not in ("go_files","compiled_go_files","files","export_path","export_sha256")}
            =={k:v for k,v in now.items() if k not in ("go_files","compiled_go_files","files","export_path","export_sha256")},
            "different original readonly source/import custody beyond separate observer")
        actual_added=[x for x in now["files"] if x["name"]==new_added]
        req(len(actual_added)==1 and actual_added[0]["role"]=="go"
            and (actual_added[0]["bytes"],actual_added[0]["sha256"])==(FIXTURE_SOURCE["readonly/"+new_added][0],FIXTURE_SOURCE["readonly/"+new_added][2]),
            "different selected authored manifest observer")
    main=actual[MAIN]
    req(main["go_files"]==main["compiled_go_files"]==["main.go"] and main["imports"]==[readonly]
        and len(main["files"])==1 and main["files"][0]["role"]=="go"
        and (main["files"][0]["bytes"],main["files"][0]["sha256"])==(FIXTURE_SOURCE["cmd/page_manifest_probe/main.go"][0],FIXTURE_SOURCE["cmd/page_manifest_probe/main.go"][2]),
        "different new ordinary manifest command")
    return actual

def restore_frozen_writer_database(nd,root_driver,prior,collector,old,proof,native_artifact):
    # The prior Rust-oriented restore intentionally materializes only its
    # individually pinned index/record evidence. Restore the separately
    # authenticated compact writer database from the same exact old archive;
    # never mutate the already checked work/freeze custody or run an old binary.
    prior_freeze_path=old["work"]/"freeze/ROOT-RECORD-INPUT-FREEZE.json"
    prior_freeze_raw=nd.raw(prior_freeze_path,*prior.PINS["freeze/ROOT-RECORD-INPUT-FREEZE.json"])
    prior_freeze=nd.object_json(prior_freeze_raw)
    req(prior_freeze["schema"]=="treedb-original597-root-record-candidate-input/v1"
        and prior_freeze["full_database_custody"]==root_driver.DB_FILES
        and prior_freeze["database_directories"]==root_driver.DB_DIRS
        and (prior_freeze["writer_artifact"]["bytes"],prior_freeze["writer_artifact"]["sha256"])==root_driver.WRITER_ARTIFACT
        and prior_freeze["original_index"]["bytes"]==root_driver.INDEX[0]
        and prior_freeze["original_index"]["sha256"]==root_driver.INDEX[1]
        and prior_freeze["native_writer_reexecution"] is False,
        "different exact prior original writer freeze receipt")
    archive_pin=nd.record(native_artifact)
    req((archive_pin["bytes"],archive_pin["sha256"])==prior.NATIVE_ARTIFACT,
        "different actual retained root-record archive for original writer database")
    compact=proof/"frozen-writer-custody"
    compact.mkdir(mode=0o700)
    database=compact/"database"
    database.mkdir()
    for name in root_driver.DB_DIRS:
        (database/nd.rel(name)).mkdir()
    prefix="freeze/frozen-writer-custody/"
    database_members={"database/"+name for name in root_driver.DB_FILES}
    metadata_members={"FROZEN-ORIGINAL-597.json","expected-reference.tsv","WRITER-SOURCE.json"}
    with zipfile.ZipFile(native_artifact) as z:
        rows=root_driver.archive_rows(nd,z,prior.NATIVE_COUNT,prior.NATIVE_EXPANDED)
        req({name[len(prefix):] for name in rows if name.startswith(prefix)}==database_members|metadata_members,
            "different exact prior compact writer database archive roster")
        # The reference table is not a runtime input; only its recorded
        # custody is rejoined. Do not extract it or any original executable.
        ref_pin=root_driver.WRITER_MEMBERS["expected-reference.tsv"]
        req(rows[prefix+"expected-reference.tsv"].file_size==ref_pin[0]
            and (prior_freeze["writer_reference_separate"]["bytes"],prior_freeze["writer_reference_separate"]["sha256"])==tuple(ref_pin),
            "different separate original writer reference custody")
        writer_frozen=root_driver.take(nd,collector,z,rows,prefix+"FROZEN-ORIGINAL-597.json",
                                       root_driver.WRITER_MEMBERS["FROZEN-ORIGINAL-597.json"])
        frozen=nd.object_json(writer_frozen)
        req(frozen["schema"]=="treedb-original-597-frozen-writer/v1"
            and frozen["original_commit"]==nd.ORIGINAL_COMMIT and frozen["original_tree"]==nd.ORIGINAL_TREE
            and frozen["actual_database"]==root_driver.DB_FILES
            and frozen["actual_database_directories"]==root_driver.DB_DIRS
            and frozen["one_targeted_native_writer"] is True and frozen["native_reader_execution"] is False
            and frozen["new_module_acquisition"] is False,
            "different same original frozen writer database identity")
        nd.emit(compact/"FROZEN-ORIGINAL-597.json",writer_frozen)
        for name,pin in sorted(root_driver.DB_FILES.items()):
            member="database/"+name
            expected=(pin["bytes"],pin["sha256"])
            req(tuple(root_driver.WRITER_MEMBERS[member])==expected,"different original database member byte pin")
            nd.emit(database/nd.rel(name),root_driver.take(nd,collector,z,rows,prefix+member,expected))
    nd.readonly(compact)
    compact_census=nd.census(compact)
    req(compact_census=={"FROZEN-ORIGINAL-597.json":{
            "bytes":len(writer_frozen),"sha256":sha(writer_frozen)}}
        |{"database/"+name:pin for name,pin in root_driver.DB_FILES.items()},
        "different restored compact actual frozen database custody")
    nd.emit_json(proof/"FROZEN-WRITER-DATABASE-CUSTODY.json",{
        "schema":"treedb-original597-v1-manifest-restored-writer-database/v1",
        "prior_root_record_archive":archive_pin,"prior_root_record_freeze":nd.record(prior_freeze_path),
        "archive_prefix":prefix,"frozen_original_writer":nd.record(compact/"FROZEN-ORIGINAL-597.json"),
        "complete_database":root_driver.DB_FILES,"database_directories":root_driver.DB_DIRS,
        "writer_reference_or_old_binary_extracted":False,"native_reexecuted":False})
    receipt=proof/"FROZEN-WRITER-DATABASE-CUSTODY.json"; receipt_pin=nd.record(receipt)
    def check_database():
        req(nd.census(compact)==compact_census
            and nd.census(database)==root_driver.DB_FILES and root_driver.physical_dirs(database)==root_driver.DB_DIRS
            and nd.raw(prior_freeze_path)==prior_freeze_raw and nd.record(native_artifact)==archive_pin
            and nd.record(receipt)==receipt_pin,
            "changed actual complete restored original frozen writer database custody")
    check_database()
    return database,check_database,receipt_pin

def freeze_manifest_inputs(nd,root_driver,prior,collector,old,proof,native_artifact,root_page_artifact):
    work=old["work"]
    database,check_database,database_receipt=restore_frozen_writer_database(
        nd,root_driver,prior,collector,old,proof,native_artifact)
    prior_run=old["run_root"]
    index=nd.raw(prior_run/"index.db",*root_driver.INDEX)
    req(index==old["index"]==nd.raw(database/"index.db",*root_driver.INDEX),
        "different same actual frozen original index")
    run_root=proof/"frozen-manifest-input"
    run_root.mkdir(mode=0o700)
    dirs=["leaf_vlog","value_vlog"]
    for name in dirs:(run_root/name).mkdir()
    selected={name:pin for name,pin in root_driver.DB_FILES.items()
              if name=="index.db" or name.split("/",1)[0] in dirs}
    req(set(selected)=={"index.db","leaf_vlog/manifest.durable.0000000000000001.json",
        "leaf_vlog/manifest.durable.0000000000000002.json","leaf_vlog/value-l255-000001.log",
        "value_vlog/value-l0-000001.log"},"different actual complete original local log directory input")
    frozen_files={}
    for name,pin in sorted(selected.items()):
        raw=nd.raw(database/nd.rel(name),pin["bytes"],pin["sha256"])
        nd.emit(run_root/nd.rel(name),raw);frozen_files[name]=raw
    nd.readonly(run_root)
    prior_observation=old["prior_root_record_observation"]
    prior_page_observation=old["original_observation"]
    req(prior_observation["accepted_record_candidates"]==2 and prior_observation["pager_closed"] is True
        and prior_observation["selected_root_claim"] is False
        and prior_page_observation["root_page_checks"]==prior_page_observation["valid_root_page_checks"]==4
        and prior_page_observation["pager_closed"] is True and prior_page_observation["selected_root_claim"] is False,
        "different actual prior original candidate and root-page proof")
    nd.emit_json(proof/"ACTUAL-PRIOR-ROOT-RECORD-OBSERVATION.json",prior_observation)
    nd.emit_json(proof/"ACTUAL-PRIOR-ROOT-PAGE-OBSERVATION.json",prior_page_observation)
    pages=set()
    for row in prior_observation["candidate_records"]:
        req(row["accepted"] is True,"different prior actual candidate acceptance")
        fields=row["fields"];limit=fields["total_pages"] or len(index)//4096
        first,count=fields["manifest_first_page"],fields["manifest_pages"]
        req(type(first) is int and type(count) is int and 2<=first<limit<=len(index)//4096
            and 0<count<=limit-first and fields["dir_root_page_id"]==0,
            "different actual prior V1 manifest candidate extent")
        pages.update(range(first,first+count))
    page_pins={}
    for page in sorted(pages):
        path=proof/"candidate-manifest-pages"/f"page-{page}.bin"
        nd.emit(path,index[page*4096:(page+1)*4096])
        page_pins[str(page)]=nd.record(path)
    nd.readonly(proof/"candidate-manifest-pages")
    nd.emit_json(proof/"MANIFEST-INPUT-FREEZE.json",{
        "schema":"treedb-original597-v1-dependency-manifest-input-freeze/v1",
        "prior_native_root_records":nd.record(native_artifact),"prior_native_root_pages":nd.record(root_page_artifact),
        "prior_writer_freeze":nd.record(work/"freeze/ROOT-RECORD-INPUT-FREEZE.json"),
        "restored_complete_writer_database":database_receipt,
        "prior_candidate_observation":nd.record(proof/"ACTUAL-PRIOR-ROOT-RECORD-OBSERVATION.json"),
        "prior_root_page_observation":nd.record(proof/"ACTUAL-PRIOR-ROOT-PAGE-OBSERVATION.json"),
        "same_previous_index_only":nd.record(prior_run/"index.db"),
        "index":nd.record(run_root/"index.db"),"process_cwd":str(run_root),"directories":dirs,
        "files":selected,"candidate_manifest_page_images":page_pins,
        "selected_root_claim":False,"prior_native_reexecuted":False,"new_source_acquisition":False})
    pin=nd.record(proof/"MANIFEST-INPUT-FREEZE.json")
    def check_input():
        check_database()
        req(nd.census(run_root)==selected and root_driver.physical_dirs(run_root)==dirs
            and nd.raw(prior_run/"index.db",*root_driver.INDEX)==index
            and nd.record(proof/"MANIFEST-INPUT-FREEZE.json")==pin
            and {str(page):nd.record(proof/"candidate-manifest-pages"/f"page-{page}.bin") for page in sorted(pages)}==page_pins,
            "changed actual original frozen database or isolated manifest input custody")
    check_input()
    return run_root,index,frozen_files,prior_observation,check_input

def main():
    global _PHASE,_PROOF,_NEW_ORACLE_LAUNCHED
    parser=argparse.ArgumentParser(description=__doc__)
    for name in ("repository","native-artifact","root-page-artifact","latest-artifact","eight-artifact","preseed-artifact","evidence"):
        parser.add_argument("--"+name,required=True,type=Path)
    a=parser.parse_args()
    req(sys.platform=="linux" and os.uname().machine=="x86_64","different pinned ordinary native host")
    repo=a.repository.resolve(strict=True);tools=repo/"scripts/verify"
    root_driver=load_exact(tools/"capture-treedb-root-record-native-baseline.py",ROOT_DRIVER_SHA,"prior_root_custody")
    page_driver=load_exact(tools/"capture-treedb-root-page-native-baseline.py",ROOT_PAGE_DRIVER_SHA,"prior_original_root_page_custody")
    nd=load_exact(tools/"capture-treedb-page-native-baseline.py",root_driver.NATIVE_SHA,"native_helpers")
    replay=load_exact(tools/"restore-treedb-original-writer-selection.py",root_driver.REPLAY_SHA,"source_restore_only")
    historical=load_exact(tools/"capture-treedb-original-597-native-writer.py",root_driver.WRITER_HELPER_SHA,"writer_custody_only")
    collector=nd.module(tools/"capture-treedb-page-library-selection.py",replay.COLLECTOR_SHA,"actual_source_collector")
    writer=nd.module(tools/"capture-treedb-original-writer-selection.py",replay.WRITER_SHA,"original_source_census")
    restore=nd.module(tools/"restore-treedb-page-retained-preseed.py",replay.RESTORE_SHA,"old_preseed")
    eight=nd.module(tools/"prepare-treedb-writer-missing-module-cache.py",replay.EIGHT_SHA,"old_eight_cache_only")
    prior_checker=nd.module(tools/"verify-treedb-root-record-native-transcript.py",root_driver.RECORD_CHECKER_SHA,"prior_record_checker")
    prior=load_exact(tools/"restore-treedb-root-record-rust-source-custody.py",PRIOR_RESTORE_SHA,"immutable_root_record_custody")
    page_checker_path=tools/"verify-treedb-root-page-native-transcript.py"
    page_checker=load_exact(page_checker_path,ROOT_PAGE_CHECKER_SHA,"prior_root_page_independent_checker")
    page_restore=load_exact(tools/"restore-treedb-root-page-rust-source-custody.py",ROOT_PAGE_RESTORE_SHA,"immutable_prior_root_page_custody")
    checker=load_exact(tools/"verify-treedb-v1-manifest-native-transcript.py",MANIFEST_CHECKER_SHA,"manifest_independent_checker")
    nd.directory(repo)
    proof=a.evidence
    req(proof.is_absolute() and proof.parent==proof.parent.resolve(strict=True) and repo not in proof.parents
        and not os.path.lexists(proof) and not os.path.lexists(prior.WORK),"expected fresh native manifest evidence")
    proof.mkdir(mode=0o700);_PROOF=proof
    _PHASE="rejoin_same_prior_original_source_and_frozen_candidates_no_old_native"
    old=page_restore.restore_root_page_native_inputs(nd,root_driver,page_driver,prior,replay,historical,collector,writer,
        restore,eight,prior_checker,page_checker,repo,a.native_artifact,a.root_page_artifact,
        a.latest_artifact,a.eight_artifact,a.preseed_artifact,proof)
    old["check_root_page_custody"]()
    work,root,go,env=old["work"],old["root"],old["go"],old["env"]
    prior_record=old["prior_root_record"]
    prior_freeze=nd.census(work/"freeze")
    def check_old_custody():
        req(nd.census(old["run_root"])==old["run_census"]
            and nd.census(work/"freeze")==prior_freeze and nd.census(old["native_proof"])==old["native_census"]
            and nd.census(old["root_page_retained"])==old["root_page_retained_census"]
            and nd.census(prior_record["native_proof"])==prior_record["native_census"]
            and not os.access(old["native_proof"]/"native.bin",os.X_OK)
            and not os.access(prior_record["native_proof"]/"native.bin",os.X_OK)
            and nd.raw(a.native_artifact,*prior.NATIVE_ARTIFACT)
            and nd.raw(a.root_page_artifact,*page_restore.CURRENT_ARTIFACT),
            "changed exact prior original writer, root-record or root-page static evidence")
    check_old_custody()
    _PHASE="stage_actual_original_complete_local_vlog_directories_and_index_no_old_native"
    run_root,index,frozen_files,prior_observation,check_new_input_receipt=freeze_manifest_inputs(
        nd,root_driver,prior,collector,old,proof,a.native_artifact,a.root_page_artifact)
    _PHASE="replace_only_prior_authored_root_page_scratch_observer_with_new_two_files"
    expected=dict(old["source_census"])
    removed={}
    for name,(size,git,digest) in page_driver.FIXTURE_SOURCE.items():
        path=root/nd.rel(name)
        raw=nd.raw(path,size,digest)
        req(nd.git_blob(raw)==git and expected[name]=={"bytes":size,"sha256":digest}
            and nd.raw(old["root_page_retained"]/"authored-source"/nd.rel(name),size,digest)==raw,
            "different prior explicitly authored root-page scratch observer")
        removed[name]=expected.pop(name)
        path.unlink()
    old_command=root/"cmd/page_root_page_probe"
    if old_command.exists() and not any(old_command.iterdir()):old_command.rmdir()
    req(len(expected)==5702 and nd.census(root)==expected,"different restored original tracked source")
    original_sources={name:nd.raw(root/nd.rel(name)) for name in ORIGINAL_PATHS}
    anchors={name:nd.record(root/nd.rel(name)) for name in ORIGINAL_PATHS}
    assets=repo/"testdata/typed_ir/treedb_page_manifest_native"
    for name,pin in FIXTURE_SOURCE.items():
        dest=root/nd.rel(name)
        req(not os.path.lexists(dest),"new observer conflicts with original source")
        nd.pinned_asset(assets,name,pin,dest);nd.emit(proof/"authored-source"/nd.rel(name),nd.raw(dest))
        expected[name]={"bytes":pin[0],"sha256":pin[2]}
    req(len(expected)==5704 and nd.census(root)==expected,"original source changed beyond new two authored additions")
    replay.check_source_modes(root,old["source_modes"]);nd.readonly(root)
    nd.emit_json(proof/"ACTUAL-MANIFEST-SOURCE-ANCHORS.json",{
        "schema":"treedb-original597-manifest-source-anchors/v1","original":anchors,
        "removed_only_prior_authored_scratch":removed,"new_authored_additions":{name:expected[name] for name in FIXTURE_SOURCE},
        "original_upstream_files_modified":False})
    for name in ("reader-proof","native-selected-content","metadata-tool","metadata-cache","metadata-gopath","candidate-tool","candidate-cache","candidate-gopath"):
        (proof/name).mkdir()
    reader=proof/"reader-proof"
    def check_source_custody():
        req(nd.census(root)==expected and nd.census(old["combined"])==old["cache_files"]
            and old["check_modules"]()==old["checked_modules"] and nd.record(go)==old["go_pin"]
            and all(nd.raw(root/nd.rel(name))==raw for name,raw in original_sources.items()),
            "changed same exact original source/cache/toolchain")
    _PHASE="actual_new_cache_only_source_and_export_selection"
    profile=nd.effective(reader,"go-env-before",go,root,env)
    req(profile==nd.object_json(nd.raw(old["native_proof"]/"go-env-before.stdout"))
        and nd.command(reader,"go-version",[go,"version"],root,env)[0]==b"go version go1.26.3 linux/amd64\n",
        "different same retained native Go profile/version")
    argv=[go,"list","-mod=readonly","-deps","-export","-compiled","-json",SELECTOR]
    listed_before=nd.command(reader,"selection-before",argv,root,env,timeout=600)[0]
    before=nd.snapshot(proof,old["scope"],listed_before,root,SELECTOR,env)
    owners=source_owners(before,old["source"],page_driver.MAIN)
    req(len(owners)==168,"different actual complete selected original owner roster")
    original_source_receipt=checker.authenticate_manifest_source(original_sources)
    nd.emit_json(proof/"ACTUAL-ORIGINAL-MANIFEST-SOURCE-PROOF.json",original_source_receipt)
    check_source_custody();check_old_custody();check_new_input_receipt()
    _PHASE="build_one_new_v1_dependency_manifest_native_oracle"
    exe=reader/"native.bin"
    nd.command(reader,"build",[go,"build","-p=2","-mod=readonly","-o",exe,SELECTOR],root,env,timeout=600)
    binary=nd.record(exe)
    nd.command(reader,"native-buildinfo",[go,"version","-m",exe],root,env)
    listed=nd.command(reader,"selection",argv,root,env,timeout=600)[0]
    selected=nd.snapshot(proof,old["scope"],listed,root,SELECTOR,env)
    req(selected==before,"different actual new native selected source after build")
    check_source_custody();check_old_custody()
    nd.emit_json(reader/"source.json",selected)
    nd.emit_json(reader/"build-receipt.json",{
        "schema":"treedb-v1-manifest-native-build/v1","root":str(root),"selector":SELECTOR,
        "source_census":expected,"effective_go_profile":profile,"source_snapshot":nd.record(reader/"source.json"),
        "selection":nd.record(reader/"selection.stdout"),"binary":binary,"go":old["go_pin"],
        "build_status":nd.record(reader/"build.status.json"),"build_request":nd.record(reader/"build.request.json"),
        "buildinfo":nd.record(reader/"native-buildinfo.stdout")})
    _PHASE="execute_one_new_original_v1_dependency_manifest_observer"
    run_env={"PATH":"/usr/bin:/bin","HOME":env["HOME"],"TMPDIR":env["TMPDIR"],"LC_ALL":"C","TZ":"UTC"}
    check_old_custody();check_new_input_receipt();_NEW_ORACLE_LAUNCHED=True
    try:
        stdout,stderr=nd.command(reader,"process",[exe],run_root,run_env,timeout=60,silent=False)
    finally:
        check_old_custody();check_new_input_receipt()
    nd.emit(reader/"native-reference.stdout",stdout);nd.emit(reader/"native-reference.stderr",stderr)
    _PHASE="independent_actual_original_v1_dependency_manifest_transcript"
    native_status=nd.object_json(nd.raw(reader/"process.status.json"))
    req(native_status["exit"]==0 and native_status["stdout_sha256"]==sha(stdout)
        and native_status["stderr_sha256"]==sha(stderr),
        "different actual new native process exit/raw streams")
    observed=checker.verify(index,prior_observation,stdout,stderr,original_sources=original_sources,
        frozen_files=frozen_files,prior_checker_path=page_checker_path,native_exit=native_status["exit"])
    # The separately exact independent checker verifies complete actual
    # stdout/stderr, original manifest fields and both real closes.
    req(observed["schema"]=="treedb-original597-native-v1-dependency-manifest-transcript-proof/v1"
        and observed["decoded_meta_slots"]==observed["accepted_record_candidates"]==2
        and observed["manifest_validation_calls"]==observed["valid_manifest_candidates"]==2
        and observed["actual_vlog_closed"] is True and observed["actual_pager_closed"] is True
        and observed["actual_complete_transcript_equal"] is True
        and all(observed[k] is False for k in ("selected_root_claim","root_closure_validation","full_root_closure_validation",
            "v2_dependency_directory_validation","database_open_claim","node_traversal","value_log_record_reads","remote_segments","native_execution_by_verifier")),
        "different independent actual two original V1 manifest candidate proof")
    nd.emit_json(proof/"MANIFEST-NATIVE-TRANSCRIPT-PROOF.json",observed)
    req(nd.record(exe)==binary and nd.effective(reader,"go-env-after",go,root,env)==profile
        and nd.snapshot(proof,old["scope"],listed,root,SELECTOR,env)==selected,
        "different same actual native binary/source/profile")
    check_source_custody();check_old_custody()
    nd.emit_json(reader/"process-receipt.json",{
        "schema":"treedb-v1-manifest-native-process/v1","binary":binary,"root":str(root),"process_cwd":str(run_root),
        "effective_go_profile":profile,"process_environment":run_env,"input_freeze":nd.record(proof/"MANIFEST-INPUT-FREEZE.json"),
        "process_request":nd.record(reader/"process.request.json"),"process_status":nd.record(reader/"process.status.json"),
        "stdout":nd.record(reader/"process.stdout"),"stderr":nd.record(reader/"process.stderr"),
        "source_census":expected,"exit":0})
    _PHASE="pure_actual_native_linked_source_and_symbol_inventory"
    elf_source=nd.raw(repo/"internal/compiler/typed_ir_native_linked_init_elf.go",digest=nd.ELF_SOURCE_SHA)
    req(elf_source.count(b"package compiler\n")==1 and elf_source.startswith(b"package compiler\n"),"different previous pure ELF source")
    derived=elf_source.replace(b"package compiler\n",b"package main\n",1)
    req(sha(derived)==nd.DERIVED_ELF_SHA,"different pure standalone ELF source")
    standalone=proof/"metadata-tool/linked.go";main_go=proof/"metadata-tool/main.go"
    nd.emit(standalone,derived)
    nd.emit(main_go,nd.raw(repo/"testdata/typed_ir/treedb_page_wire_native/native-init-metadata/main.go",digest=nd.ELF_MAIN_SHA))
    tool_env=dict(env,GO111MODULE="off",GOCACHE=str(proof/"metadata-cache"),GOPATH=str(proof/"metadata-gopath"))
    inspector=proof/"metadata-tool/inspect"
    nd.command(proof,"metadata-build",[go,"build","-buildvcs=false","-o",inspector,standalone,main_go],proof/"metadata-tool",tool_env)
    inspector_pin=nd.record(inspector)
    linked_raw=nd.command(reader,"linked-native-init",[inspector,exe,MAIN],proof/"metadata-tool",tool_env,timeout=60)[0]
    linked=nd.object_json(linked_raw)
    req(linked["binary_sha256"]==binary["sha256"] and linked["binary_bytes"]==binary["bytes"]
        and linked["build_path"]==MAIN and linked["go_version"]=="go1.26.3" and nd.record(inspector)==inspector_pin,
        "different same-executable actual native init metadata")
    nm=nd.command(reader,"native-symbols",[go,"tool","nm","-size",exe],root,env,timeout=60)[0]
    req(nm and nd.record(exe)==binary,"different actual native symbol evidence")
    _PHASE="source_only_checked_candidate_inventory_no_grant"
    candidate_src=proof/"candidate-tool/main.go"
    nd.emit(candidate_src,nd.raw(tools/"capsule-native-candidate-inventory/main.go",digest=CANDIDATE_HELPER_SHA))
    candidate_bin=proof/"candidate-tool/inspect"
    candidate_env=dict(env,GO111MODULE="off",GOCACHE=str(proof/"candidate-cache"),GOPATH=str(proof/"candidate-gopath"))
    nd.command(proof,"candidate-build",[go,"build","-trimpath","-buildvcs=false","-o",candidate_bin,candidate_src],
        proof/"candidate-tool",candidate_env,timeout=600)
    candidate_pin=nd.record(candidate_bin)
    candidate_raw,candidate_stderr=nd.command(proof,"actual-source-candidates",[candidate_bin,
        "--go-list",reader/"selection.stdout","--go-list-sha256",sha(listed),
        "--source",reader/"source.json","--source-sha256",sha(nd.raw(reader/"source.json")),
        "--content-dir",proof/"native-selected-content"],proof/"candidate-tool",candidate_env,timeout=180)
    inventory=nd.object_json(candidate_raw)
    content_names={obj["sha256"] for owner in selected["packages"] for obj in owner["files"]}
    content_names.update(owner["export_sha256"] for owner in selected["packages"] if owner["export_sha256"])
    actual_content=nd.census(proof/"native-selected-content")
    req(set(actual_content)==content_names and all(name==pin["sha256"] for name,pin in actual_content.items()),
        "different actual new selected source content-addressed custody")
    req(candidate_stderr==b"" and inventory["schema"]=="go2rust-dependency-capsules/native-selected-candidates-v1"
        and inventory["package_count"]==len(selected["packages"]) and inventory["physical_content_count"]==len(content_names)
        and inventory["go_list_sha256"]==sha(listed) and inventory["source_snapshot_sha256"]==sha(nd.raw(reader/"source.json"))
        and inventory["source_effect_authority"] is False and inventory["no_provider_grant"] is True
        and inventory["program_execution"] is False and nd.record(candidate_bin)==candidate_pin,
        "different actual new selected source-only candidate scope")
    nd.emit(proof/"CANDIDATES.json",candidate_raw)
    req(nd.snapshot(proof,old["scope"],listed,root,SELECTOR,env)==selected and nd.record(exe)==binary,
        "different actual source/native evidence after pure inspection")
    check_source_custody();check_old_custody();check_new_input_receipt()
    replay.check_source_modes(root,old["source_modes"])
    spec={"schema":"treedb-v1-manifest-native-artifact/v1","main_package":MAIN,"process_cwd":str(run_root),
          "input_freeze_sha256":nd.record(proof/"MANIFEST-INPUT-FREEZE.json")["sha256"]}
    for key,name in (("selection","selection.stdout"),("source","source.json"),("binary","native.bin"),
                     ("build_receipt","build-receipt.json"),("process_receipt","process-receipt.json"),
                     ("linked_metadata","linked-native-init.stdout")):
        spec[key+"_file"]=name;spec[key+"_sha256"]=nd.record(reader/name)["sha256"]
    nd.emit_json(reader/"native-artifact.json",spec)
    nd.emit_json(proof/"MANIFEST-NATIVE-BASELINE.json",{
        "schema":"treedb-original597-native-v1-dependency-manifest-candidates/v1","original_commit":nd.ORIGINAL_COMMIT,
        "original_tree":nd.ORIGINAL_TREE,"prior_native_root_records":nd.record(a.native_artifact),
        "prior_native_root_pages":nd.record(a.root_page_artifact),
        "input_freeze":nd.record(proof/"MANIFEST-INPUT-FREEZE.json"),"native_oracle":binary,
        "native_manifest":nd.record(reader/"native-artifact.json"),"linked_metadata":nd.record(reader/"linked-native-init.stdout"),
        "native_symbols":nd.record(reader/"native-symbols.stdout"),"source_candidates":nd.record(proof/"CANDIDATES.json"),
        "native_stdout":nd.record(reader/"native-reference.stdout"),"native_stderr":nd.record(reader/"native-reference.stderr"),
        "independent_transcript":nd.record(proof/"MANIFEST-NATIVE-TRANSCRIPT-PROOF.json"),
        "selected_rows":len(selected["packages"]),"new_native_oracle_run_count":1,
        "native_writer_reexecution":False,"prior_native_meta_reexecution":False,"prior_native_root_record_reexecution":False,"prior_native_root_page_reexecution":False,
        "selected_root_claim":False,"root_closure_validation":False,"v1_manifest_candidate_validation":True,"v2_directory_validation":False,"database_open":False,
        "node_traversal":False,"startup_effect_authority":False,"rust_translation":False,
        "new_original_checkout":False,"new_dependency_acquisition":False})

if __name__=="__main__":
    try:
        main()
    except (OSError,ValueError,KeyError,TypeError,RuntimeError,subprocess.TimeoutExpired,zipfile.BadZipFile,zipfile.LargeZipFile) as exc:
        stop={"schema":"treedb-original597-native-v1-dependency-manifest-candidates/stop-v1","phase":_PHASE,
              "reason":str(exc),"new_native_oracle_launch_attempted":_NEW_ORACLE_LAUNCHED,
              "prior_native_root_record_reexecution":False,"native_writer_reexecution":False,"prior_native_meta_reexecution":False,
              "database_open":False,"root_closure_validation":False,"selected_root_claim":False,"rust_translation":False,
              "new_source_acquisition":False}
        if _PROOF is not None:
            with (_PROOF/"STOP.json").open("x",encoding="utf-8") as out:
                json.dump(stop,out,sort_keys=True);out.write("\n")
        print(json.dumps(stop,sort_keys=True),file=sys.stderr);raise SystemExit(1)
