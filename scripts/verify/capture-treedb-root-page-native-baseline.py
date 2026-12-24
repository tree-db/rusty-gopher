#!/usr/bin/env python3
"""Observe both accepted frozen candidates' original B-tree root pages once.

Only the two separately authored probe files change in a disposable original
source reconstruction. The prior Go writer, Meta and root-record executables
are never rerun; the new original private validator is invoked by the new
native observer on exactly the old read-only index. No chosen root, manifest,
full closure, point lookup, iteration, DB.Open, Rust or provider grant.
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
ROOT_PAGE_CHECKER_SHA="6750a9175b16c49a2d7d7e01ba82845ae12b64b6cc2b78ba679dff54292426a9"
CANDIDATE_HELPER_SHA="ac1de487bbd9fda2060e925237d28f48f5d8caab4f8e6ef9c4b754f27c8e06d4"
MAIN="treedb.dev/cmd/page_root_page_probe"
SELECTOR="./cmd/page_root_page_probe"
FIXTURE_SOURCE={
    "readonly/zz_go2rust_root_page_probe.go":(3171,"5763ca2164f0673a6fb98b4364ce675fb5ee5e19","7c1c334b3b639b5fe10fcb335d4d4600f7b43ed3329e28deaf48182a6df52b5b"),
    "cmd/page_root_page_probe/main.go":(199,"45afd653f020d8028adc3b28c04acd9d9cb0e538","ac00d3a723d522147ce623975431aef33d9f915709d219c6548c96a3d0cc85f2"),
}
ORIGINAL_SOURCE={
    "readonly/readonly.go":(28688,"3f07c20009144a8a7d7e374b6f2476afefa46247f0db5d0f75b7502cda505761"),
    "internal/node/node.go":(17532,"44d48f9ca5df72f54efdc028e602ed933a13f366de6eec4d9768ba71dc0a4c33"),
    "internal/node/leaf_search_asm_amd64.go":(921,"60cd586846a6e477947aedf4b375a6e3c825969dd0a70da33879abe71a45eef9"),
    "internal/node/leaf_search_asm_amd64.s":(19662,"e4a05dc6b34b735e8c149d0898b639a0d182c14ccb4c0b3bff9370152c29bf36"),
}
PRIVATE_DECLARATIONS={
    "loadDurableRootRecordV1":(20613,23768,"b79cd2b81dab51d49c576335e39482445c7fd660d1648c1d729ba60cb4a81298"),
    "validateBTreeRootPage":(12879,13558,"179a2779fa77b445bc03ed04d4ec0638b49c184f2c98c975a746bb1ad0e4d8a5"),
}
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
        old_added="zz_go2rust_root_record_probe.go"
        new_added="zz_go2rust_root_page_probe.go"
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
            "different selected authored root-page observer")
    main=actual[MAIN]
    req(main["go_files"]==main["compiled_go_files"]==["main.go"] and main["imports"]==[readonly]
        and len(main["files"])==1 and main["files"][0]["role"]=="go"
        and (main["files"][0]["bytes"],main["files"][0]["sha256"])==(FIXTURE_SOURCE["cmd/page_root_page_probe/main.go"][0],FIXTURE_SOURCE["cmd/page_root_page_probe/main.go"][2]),
        "different new ordinary root-page command")
    return actual

def main():
    global _PHASE,_PROOF,_NEW_ORACLE_LAUNCHED
    parser=argparse.ArgumentParser(description=__doc__)
    for name in ("repository","native-artifact","latest-artifact","eight-artifact","preseed-artifact","evidence"):
        parser.add_argument("--"+name,required=True,type=Path)
    a=parser.parse_args()
    req(sys.platform=="linux" and os.uname().machine=="x86_64","different pinned ordinary native host")
    repo=a.repository.resolve(strict=True);tools=repo/"scripts/verify"
    root_driver=load_exact(tools/"capture-treedb-root-record-native-baseline.py",ROOT_DRIVER_SHA,"prior_root_custody")
    nd=load_exact(tools/"capture-treedb-page-native-baseline.py",root_driver.NATIVE_SHA,"native_helpers")
    replay=load_exact(tools/"restore-treedb-original-writer-selection.py",root_driver.REPLAY_SHA,"source_restore_only")
    historical=load_exact(tools/"capture-treedb-original-597-native-writer.py",root_driver.WRITER_HELPER_SHA,"writer_custody_only")
    collector=nd.module(tools/"capture-treedb-page-library-selection.py",replay.COLLECTOR_SHA,"actual_source_collector")
    writer=nd.module(tools/"capture-treedb-original-writer-selection.py",replay.WRITER_SHA,"original_source_census")
    restore=nd.module(tools/"restore-treedb-page-retained-preseed.py",replay.RESTORE_SHA,"old_preseed")
    eight=nd.module(tools/"prepare-treedb-writer-missing-module-cache.py",replay.EIGHT_SHA,"old_eight_cache_only")
    prior_checker=nd.module(tools/"verify-treedb-root-record-native-transcript.py",root_driver.RECORD_CHECKER_SHA,"prior_record_checker")
    prior=load_exact(tools/"restore-treedb-root-record-rust-source-custody.py",PRIOR_RESTORE_SHA,"immutable_root_record_custody")
    checker=load_exact(tools/"verify-treedb-root-page-native-transcript.py",ROOT_PAGE_CHECKER_SHA,"root_page_independent_checker")
    nd.directory(repo)
    proof=a.evidence
    req(proof.is_absolute() and proof.parent==proof.parent.resolve(strict=True) and repo not in proof.parents
        and not os.path.lexists(proof) and not os.path.lexists(prior.WORK),"expected fresh native root-page evidence")
    proof.mkdir(mode=0o700);_PROOF=proof
    _PHASE="rejoin_same_prior_original_source_and_frozen_candidates_no_old_native"
    old=prior.restore_root_record_native_inputs(nd,root_driver,replay,historical,collector,writer,restore,eight,prior_checker,
        repo,a.native_artifact,a.latest_artifact,a.eight_artifact,a.preseed_artifact,proof)
    work,root,go,env=old["work"],old["root"],old["go"],old["env"]
    run_root,index=old["run_root"],old["index"]
    prior_observation=old["original_observation"]
    req(prior_observation["accepted_record_candidates"]==2 and prior_observation["pager_closed"] is True
        and prior_observation["selected_root_claim"] is False and not os.access(old["native_proof"]/"native.bin",os.X_OK),
        "different prior actual candidate-only source/input proof")
    prior_freeze=nd.census(work/"freeze")
    def check_old_custody():
        req(nd.census(run_root)==old["run_census"] and nd.raw(run_root/"index.db",*root_driver.INDEX)==index
            and nd.census(work/"freeze")==prior_freeze and nd.census(old["native_proof"])==old["native_census"]
            and not os.access(old["native_proof"]/"native.bin",os.X_OK) and nd.raw(a.native_artifact,*prior.NATIVE_ARTIFACT),
            "changed same prior frozen index or native source/oracle custody")
    check_old_custody()
    nd.emit_json(proof/"ACTUAL-PRIOR-ROOT-RECORD-OBSERVATION.json",prior_observation)
    nd.emit(proof/"frozen-index.db",index)
    pages=set()
    for row in prior_observation["candidate_records"]:
        req(row["accepted"] is True,"different prior actual accepted candidate")
        fields=row["fields"];limit=fields["total_pages"] or len(index)//4096
        for page in (fields["user_root_page_id"],fields["system_root_page_id"]):
            req(type(page) is int and 0<page<limit<=len(index)//4096,"different prior candidate root-page extent")
            pages.add(page)
    page_pins={}
    for page in sorted(pages):
        path=proof/"candidate-pages"/f"page-{page}.bin"
        nd.emit(path,index[page*4096:(page+1)*4096])
        page_pins[str(page)]=nd.record(path)
    (proof/"frozen-index.db").chmod(0o444)
    nd.readonly(proof/"candidate-pages")
    nd.emit_json(proof/"ROOT-PAGE-INPUT-FREEZE.json",{
        "schema":"treedb-original597-root-page-input-freeze/v1","prior_native_artifact":nd.record(a.native_artifact),
        "prior_input_freeze":nd.record(work/"freeze/ROOT-RECORD-INPUT-FREEZE.json"),
        "prior_candidate_observation":nd.record(proof/"ACTUAL-PRIOR-ROOT-RECORD-OBSERVATION.json"),
        "index":nd.record(proof/"frozen-index.db"),"same_frozen_run_index":nd.record(run_root/"index.db"),
        "candidate_root_page_images":page_pins,"selected_root_claim":False,
        "prior_native_reexecuted":False,"new_source_acquisition":False})
    input_freeze_pin=nd.record(proof/"ROOT-PAGE-INPUT-FREEZE.json")
    def check_new_input_receipt():
        req(nd.raw(proof/"frozen-index.db",*root_driver.INDEX)==index
            and nd.record(proof/"ROOT-PAGE-INPUT-FREEZE.json")==input_freeze_pin
            and {str(page):nd.record(proof/"candidate-pages"/f"page-{page}.bin") for page in sorted(pages)}==page_pins,
            "changed independently retained root-page input receipt")
    check_new_input_receipt()
    _PHASE="replace_only_prior_authored_scratch_observer_with_new_two_files"
    expected=dict(old["source_census"])
    removed={}
    for name,(size,git,digest) in root_driver.FIXTURE_SOURCE.items():
        path=root/nd.rel(name)
        raw=nd.raw(path,size,digest)
        req(nd.git_blob(raw)==git and expected[name]=={"bytes":size,"sha256":digest}
            and nd.raw(work/"authored-source"/nd.rel(name),size,digest)==raw,
            "different prior explicitly authored scratch observer")
        removed[name]=expected.pop(name)
        path.unlink()
    old_command=root/"cmd/page_root_record_probe"
    if old_command.exists() and not any(old_command.iterdir()):old_command.rmdir()
    req(len(expected)==5702 and nd.census(root)==expected,"different restored original tracked source")
    anchors={}
    for name,(size,digest) in ORIGINAL_SOURCE.items():
        nd.raw(root/nd.rel(name),size,digest);anchors[name]=nd.record(root/nd.rel(name))
    raw=nd.raw(root/"readonly/readonly.go")
    for name,(start,end,digest) in PRIVATE_DECLARATIONS.items():
        req(sha(raw[start:end])==digest,"different actual original private source: "+name)
    assets=repo/"testdata/typed_ir/treedb_page_root_page_native"
    for name,pin in FIXTURE_SOURCE.items():
        dest=root/nd.rel(name)
        req(not os.path.lexists(dest),"new observer conflicts with original source")
        nd.pinned_asset(assets,name,pin,dest);nd.emit(proof/"authored-source"/nd.rel(name),nd.raw(dest))
        expected[name]={"bytes":pin[0],"sha256":pin[2]}
    req(len(expected)==5704 and nd.census(root)==expected,"original source changed beyond new two authored additions")
    replay.check_source_modes(root,old["source_modes"]);nd.readonly(root)
    nd.emit_json(proof/"ACTUAL-ROOT-PAGE-SOURCE-ANCHORS.json",{
        "schema":"treedb-original597-root-page-source-anchors/v1","original":anchors,
        "private_declarations":{name:{"file":"readonly/readonly.go","start":start,"end":end,"sha256":digest}
                                for name,(start,end,digest) in PRIVATE_DECLARATIONS.items()},
        "removed_only_prior_authored_scratch":removed,"new_authored_additions":{name:expected[name] for name in FIXTURE_SOURCE},
        "original_upstream_files_modified":False})
    for name in ("reader-proof","native-selected-content","metadata-tool","metadata-cache","metadata-gopath","candidate-tool","candidate-cache","candidate-gopath"):
        (proof/name).mkdir()
    reader=proof/"reader-proof"
    def check_source_custody():
        req(nd.census(root)==expected and nd.census(old["combined"])==old["cache_files"]
            and old["check_modules"]()==old["checked_modules"] and nd.record(go)==old["go_pin"],
            "changed same exact original source/cache/toolchain")
    _PHASE="actual_new_cache_only_source_and_export_selection"
    profile=nd.effective(reader,"go-env-before",go,root,env)
    req(profile==nd.object_json(nd.raw(old["native_proof"]/"go-env-before.stdout"))
        and nd.command(reader,"go-version",[go,"version"],root,env)[0]==b"go version go1.26.3 linux/amd64\n",
        "different same retained native Go profile/version")
    argv=[go,"list","-mod=readonly","-deps","-export","-compiled","-json",SELECTOR]
    listed_before=nd.command(reader,"selection-before",argv,root,env,timeout=600)[0]
    before=nd.snapshot(proof,old["scope"],listed_before,root,SELECTOR,env)
    owners=source_owners(before,old["source"],root_driver.MAIN)
    node=owners["treedb.dev/internal/node"]
    node_sources={f["name"]:nd.raw(Path(f["physical"]),f["bytes"],f["sha256"])
                  for f in node["files"] if f["role"]=="go"}
    req(len(node_sources)==16 and len([f for f in node["files"] if f["role"]=="assembly"])==1,
        "different selected original Node Go/assembly source roster")
    node_source_receipt=checker.authenticate_node_source(node_sources)
    nd.emit_json(proof/"ACTUAL-ORIGINAL-NODE-ROOT-PAGE-SOURCE-PROOF.json",node_source_receipt)
    check_source_custody();check_old_custody();check_new_input_receipt()
    _PHASE="build_one_new_root_page_native_oracle"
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
        "schema":"treedb-root-page-native-build/v1","root":str(root),"selector":SELECTOR,
        "source_census":expected,"effective_go_profile":profile,"source_snapshot":nd.record(reader/"source.json"),
        "selection":nd.record(reader/"selection.stdout"),"binary":binary,"go":old["go_pin"],
        "build_status":nd.record(reader/"build.status.json"),"build_request":nd.record(reader/"build.request.json"),
        "buildinfo":nd.record(reader/"native-buildinfo.stdout")})
    _PHASE="execute_one_new_original_root_page_validator_observer"
    run_env={"PATH":"/usr/bin:/bin","HOME":env["HOME"],"TMPDIR":env["TMPDIR"],"LC_ALL":"C","TZ":"UTC"}
    check_old_custody();check_new_input_receipt();_NEW_ORACLE_LAUNCHED=True
    try:
        stdout,stderr=nd.command(reader,"process",[exe],run_root,run_env,timeout=60,silent=False)
    finally:
        check_old_custody();check_new_input_receipt()
    nd.emit(reader/"native-reference.stdout",stdout);nd.emit(reader/"native-reference.stderr",stderr)
    _PHASE="independent_actual_original_root_page_transcript"
    observed=checker.verify(index,prior_observation,stdout,stderr,node_sources=node_sources)
    req(observed["schema"]=="treedb-original597-native-root-page-transcript-proof/v1"
        and observed["root_page_checks"]==observed["valid_root_page_checks"]==4
        and observed["pager_closed"] is True and observed["actual_complete_transcript_equal"] is True
        and all(observed[key] is False for key in ("selected_root_claim","root_closure_validation",
            "database_open_claim","node_traversal","manifest_directory_validation")),
        "different independent actual candidate-root-page proof")
    nd.emit_json(proof/"ROOT-PAGE-NATIVE-TRANSCRIPT-PROOF.json",observed)
    req(nd.record(exe)==binary and nd.effective(reader,"go-env-after",go,root,env)==profile
        and nd.snapshot(proof,old["scope"],listed,root,SELECTOR,env)==selected,
        "different same actual native binary/source/profile")
    check_source_custody();check_old_custody()
    nd.emit_json(reader/"process-receipt.json",{
        "schema":"treedb-root-page-native-process/v1","binary":binary,"root":str(root),"process_cwd":str(run_root),
        "effective_go_profile":profile,"process_environment":run_env,"input_freeze":nd.record(proof/"ROOT-PAGE-INPUT-FREEZE.json"),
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
    spec={"schema":"treedb-root-page-native-artifact/v1","main_package":MAIN,"process_cwd":str(run_root),
          "input_freeze_sha256":nd.record(proof/"ROOT-PAGE-INPUT-FREEZE.json")["sha256"]}
    for key,name in (("selection","selection.stdout"),("source","source.json"),("binary","native.bin"),
                     ("build_receipt","build-receipt.json"),("process_receipt","process-receipt.json"),
                     ("linked_metadata","linked-native-init.stdout")):
        spec[key+"_file"]=name;spec[key+"_sha256"]=nd.record(reader/name)["sha256"]
    nd.emit_json(reader/"native-artifact.json",spec)
    nd.emit_json(proof/"ROOT-PAGE-NATIVE-BASELINE.json",{
        "schema":"treedb-original597-native-root-page-candidates/v1","original_commit":nd.ORIGINAL_COMMIT,
        "original_tree":nd.ORIGINAL_TREE,"prior_native_root_records":nd.record(a.native_artifact),
        "input_freeze":nd.record(proof/"ROOT-PAGE-INPUT-FREEZE.json"),"native_oracle":binary,
        "native_manifest":nd.record(reader/"native-artifact.json"),"linked_metadata":nd.record(reader/"linked-native-init.stdout"),
        "native_symbols":nd.record(reader/"native-symbols.stdout"),"source_candidates":nd.record(proof/"CANDIDATES.json"),
        "native_stdout":nd.record(reader/"native-reference.stdout"),"native_stderr":nd.record(reader/"native-reference.stderr"),
        "independent_transcript":nd.record(proof/"ROOT-PAGE-NATIVE-TRANSCRIPT-PROOF.json"),
        "selected_rows":len(selected["packages"]),"new_native_oracle_run_count":1,
        "native_writer_reexecution":False,"prior_native_meta_reexecution":False,"prior_native_root_record_reexecution":False,
        "selected_root_claim":False,"root_closure_validation":False,"manifest_validation":False,"database_open":False,
        "node_traversal":False,"startup_effect_authority":False,"rust_translation":False,
        "new_original_checkout":False,"new_dependency_acquisition":False})

if __name__=="__main__":
    try:
        main()
    except (OSError,ValueError,KeyError,TypeError,RuntimeError,subprocess.TimeoutExpired,zipfile.BadZipFile,zipfile.LargeZipFile) as exc:
        stop={"schema":"treedb-original597-native-root-page-candidates/stop-v1","phase":_PHASE,
              "reason":str(exc),"new_native_oracle_launch_attempted":_NEW_ORACLE_LAUNCHED,
              "prior_native_root_record_reexecution":False,"native_writer_reexecution":False,"prior_native_meta_reexecution":False,
              "database_open":False,"root_closure_validation":False,"selected_root_claim":False,"rust_translation":False,
              "new_source_acquisition":False}
        if _PROOF is not None:
            with (_PROOF/"STOP.json").open("x",encoding="utf-8") as out:
                json.dump(stop,out,sort_keys=True);out.write("\n")
        print(json.dumps(stop,sort_keys=True),file=sys.stderr);raise SystemExit(1)
