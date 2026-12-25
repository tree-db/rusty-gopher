#!/usr/bin/env python3
"""One previously unexecuted full original 597-key local readonly native oracle.

Restore the actual complete frozen writer database and exact original source,
Go SDK and eleven-module cache from retained authenticated artifacts. Do not
materialize or run an old writer/reader binary. The new ordinary command calls
public readonly.Open/Get/Has/Iterator/ReverseIterator/Close, using only the
key list mechanically generated from the retained writer reference. The
actual raw transcript is independently compared to the original writer values.
"""
import argparse
import hashlib
import io
import json
import os
from pathlib import Path
import stat
import subprocess
import sys
import time
import types
import zipfile

ROOT_DRIVER_SHA="02c04efd98f28af77364cbf524fe9bb7904830524b5156fe9b6c50c334ed55ce"
CHECKER_SHA="3c480e3ccd58dab5d40ee1eacf41daf74ecd08a079961decae6381d5a44d1a65"
MAIN_SOURCE_PIN=(3919,"a52613099eb9d238502df3829d3e5e347ee3a87e1553590c3ac4932bb1a97e65")
CANDIDATE_HELPER_SHA="ac1de487bbd9fda2060e925237d28f48f5d8caab4f8e6ef9c4b754f27c8e06d4"
GO_PIN=(15434598,"d68b7abbc40d0844f673f6cf06ae3cded225c50437c6454fa37ef178d079fe65")
WRITER_ARTIFACT=(23347868,"90b15a64a47f676f4ae3be940fef336cb9b2964acbdbce39c5e725b89998a9c6")
FREEZE_PIN=(3291,"c973125e58d4b37eab8b3e1c01d2940e9e3d03adc1c173d72ac6f16839468005")
DB_PINS={
    "INIT.LOCK": [
        9,
        "b5bcbf63777023257776a8a68b7f9d6bef11ab18b29e5f2c3be5e785367338b7",
        256
    ],
    "LOCK": [
        9,
        "b5bcbf63777023257776a8a68b7f9d6bef11ab18b29e5f2c3be5e785367338b7",
        256
    ],
    "format.json": [
        552,
        "18740044b3108800dcbfb9f3b2580a1b65cea2b36d71eefe654b850beeec218e",
        256
    ],
    "index.db": [
        262144,
        "d19d5b5c143afb5b6f70bb90cb51e618bdc70328e1de14d18e8effd345016931",
        256
    ],
    "leaf_vlog/manifest.durable.0000000000000001.json": [
        343,
        "fc73005dc6143cf238211581e75869ef08d794fd4749e1b00f8a418a5426e9a5",
        256
    ],
    "leaf_vlog/manifest.durable.0000000000000002.json": [
        391,
        "3763dc6308dc6e66797a11a9305165f1b692e36526e2e857cd1cb1925b1148b4",
        256
    ],
    "leaf_vlog/value-l255-000001.log": [
        12049,
        "fe079df09fa02985315da095f2067d469b9624071ae7478c9dc71e3432230fa4",
        256
    ],
    "value_vlog/value-l0-000001.log": [
        62650,
        "2cb8c17b023cb492ea7f1597cfd3495d45f6f46c34517b5fb9cddae65a3bc2f0",
        256
    ],
    "vlog_ref_counts.meta": [
        156,
        "8be2b9ce30421dfbb6d7d47ef322e0086c1e6b06090854838c9b8bc6e448f9f6",
        292
    ],
    "vlog_rid_watermark.json": [
        357,
        "a9ae71352c5d2381ff23d1e6a1afacd8310112228290c4e61f62ec6614f1c6fd",
        256
    ],
    "vlog_seg_ledger.meta": [
        208,
        "a1280b8f234b24981683271147e28cf43604c82f29d4409248f4b7f67cea90c9",
        256
    ]
}
DB_DIRS=["column_assets","leaf_vlog","value_vlog","wal"]
MAIN="treedb.dev/cmd/readonly_full_probe"
SELECTOR="./cmd/readonly_full_probe"
ASSETS="testdata/typed_ir/treedb_readonly_full_native"
PHASE="authenticate_exact_original_writer_fixture_and_source"
PROOF=None
LAUNCHED=False

def req(ok,reason):
    if not ok:
        raise ValueError(reason)

def sha(raw):
    return hashlib.sha256(raw).hexdigest()

def load_exact(path,digest,name):
    req(path.is_absolute() and path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode),
        "different exact helper physical path")
    raw=path.read_bytes()
    req(sha(raw)==digest,"different exact retained helper:"+str(path))
    m=types.ModuleType(name)
    m.__file__=str(path)
    exec(compile(raw,str(path),"exec"),m.__dict__)
    return m

def physical_dirs(db):
    return sorted(x.relative_to(db).as_posix() for x in db.rglob("*") if x.is_dir() and not x.is_symlink())

def fixture(nd,c,root_driver,checker,artifact,proof):
    raw=nd.raw(artifact,*WRITER_ARTIFACT)
    frozen_db=proof/"frozen-readonly-database"
    frozen_db.mkdir(mode=0o700)
    for name in DB_DIRS:
        (frozen_db/nd.rel(name)).mkdir(mode=0o700)
    expected={name:{"bytes":pin[0],"sha256":pin[1]} for name,pin in DB_PINS.items()}
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        rows=root_driver.archive_rows(nd,z,59,50749815)
        req(set(rows)==set(root_driver.WRITER_MEMBERS),"different actual historical original writer member roster")
        frozen_raw=root_driver.take(nd,c,z,rows,"FROZEN-ORIGINAL-597.json",FREEZE_PIN)
        freeze=nd.object_json(frozen_raw)
        req(freeze["schema"]=="treedb-original-597-frozen-writer/v1"
            and freeze["original_commit"]==nd.ORIGINAL_COMMIT and freeze["original_tree"]==nd.ORIGINAL_TREE
            and freeze["actual_database"]==expected and freeze["actual_database_directories"]==DB_DIRS
            and freeze["one_targeted_native_writer"] is True and freeze["native_reader_execution"] is False
            and freeze["rust_translation"] is False and freeze["new_original_checkout"] is False
            and freeze["new_module_acquisition"] is False,
            "different actual original complete frozen writer identity")
        ref=root_driver.take(nd,c,z,rows,"expected-reference.tsv",checker.REFERENCE_PIN)
        req(freeze["actual_reference"]["bytes"]==len(ref)
            and freeze["actual_reference"]["sha256"]==sha(ref)
            and len(checker.reference_rows(ref))==597,
            "different actual original independent writer reference")
        writer_status=nd.object_json(root_driver.take(nd,c,z,rows,"run-native-writer.status.json",
                                     root_driver.WRITER_MEMBERS["run-native-writer.status.json"]))
        req(writer_status["exit"]==0,"different retained original writer process status")
        for name,pin in DB_PINS.items():
            member="database/"+name
            req(stat.S_IFMT(rows[member].external_attr>>16)==stat.S_IFREG
                and stat.S_IMODE(rows[member].external_attr>>16)==pin[2],
                "different exact frozen writer physical file mode:"+name)
            dst=frozen_db/nd.rel(name)
            nd.emit(dst,root_driver.take(nd,c,z,rows,member,pin[:2]))
            dst.chmod(pin[2])
    # Empty directories are actual frozen writer state, even if the
    # historical artifact did not store explicit directory ZIP entries.
    for name in DB_DIRS:
        (frozen_db/nd.rel(name)).chmod(0o500)
    frozen_db.chmod(0o500)
    def check():
        req(nd.census(frozen_db)==expected and physical_dirs(frozen_db)==DB_DIRS
            and all(stat.S_IMODE((frozen_db/nd.rel(name)).lstat().st_mode)==pin[2]
                    for name,pin in DB_PINS.items())
            and all(stat.S_IMODE((frozen_db/nd.rel(name)).lstat().st_mode)==0o500 for name in DB_DIRS)
            and stat.S_IMODE(frozen_db.lstat().st_mode)==0o500,
            "different actual complete frozen database contents/directories or modes")
    check()
    nd.emit(proof/"RETAINED-FROZEN-ORIGINAL-597.json",frozen_raw)
    nd.emit(proof/"expected-reference.tsv",ref)
    (proof/"expected-reference.tsv").chmod(0o400)
    nd.emit_json(proof/"FULL-READONLY-INPUT-FREEZE.json",{
        "schema":"treedb-original597-full-local-native-input-freeze/v1",
        "writer_artifact":nd.record(artifact),"original_freeze":nd.record(proof/"RETAINED-FROZEN-ORIGINAL-597.json"),
        "actual_database":expected,"actual_database_directories":DB_DIRS,
        "actual_reference":nd.record(proof/"expected-reference.tsv"),"process_cwd":str(frozen_db),
        "original_writer_binary_materialized":False,"native_writer_reexecuted":False,
        "prior_native_reexecuted":False,"new_source_acquisition":False})
    freeze_pin=nd.record(proof/"FULL-READONLY-INPUT-FREEZE.json")
    def recheck():
        check()
        req(nd.record(proof/"FULL-READONLY-INPUT-FREEZE.json")==freeze_pin
            and nd.raw(proof/"expected-reference.tsv",*checker.REFERENCE_PIN)==ref,
            "different exact writer oracle or complete frozen input receipt")
        return True
    return frozen_db,ref,recheck

def source(nd,c,root_driver,replay,historical,writer,restore,eight,checker,repo,proof,work,a,reference):
    req(not os.path.lexists(work) and work.parent.resolve(strict=True)==work.parent,
        "expected fresh original source/cache workspace")
    work.mkdir(mode=0o700)
    # Pure retained source/cache custodians reused from existing reader
    # proof. No previous native source selection or application is run.
    root,original_files,modes,selector,retained8,_,prior=replay.restore_source(nd,c,writer,eight,a.eight_artifact,work)
    one_cache,actual_cache_files,_,_=historical.restore_latest(nd,c,replay,a.latest_artifact,work)
    restore.ARTIFACT_ID,restore.SOURCE_RUN,restore.SOURCE_HEAD=nd.ARTIFACT_ID,nd.SOURCE_RUN,nd.SOURCE_HEAD
    restore.ARTIFACT_BYTES,restore.ARTIFACT_SHA256,restore.ARTIFACT_MEMBERS=nd.ARTIFACT_BYTES,nd.ARTIFACT_SHA,nd.ARTIFACT_MEMBERS
    old=work/"old-custody"
    restore.restore(types.SimpleNamespace(artifact=a.preseed_artifact,original=root,out=old),c)
    goroot,old_cache=old/"toolchain/go",old/"preseed/modcache"
    go=goroot/"bin/go"
    nd.raw(go,*GO_PIN)
    go_pin=nd.record(go)
    nd.readonly(goroot,allow_authenticated_toolchain_links=True)
    for path in (old_cache,retained8,one_cache):nd.readonly(path)
    combined=work/"combined-modcache"
    cache_files=replay.cache_union(nd,(old_cache,retained8,one_cache),combined)
    req(cache_files==actual_cache_files and len(cache_files)==3290,"different exact prior eleven-module cache")
    sums,pins=c.module_sums(root),tuple(c.KNOWN_CACHE_MODULES)+tuple(eight.MISSING)+(replay.ONE_PIN,)
    req(len(pins)==11 and len({p[:2] for p in pins})==11 and selector=="treedb.dev",
        "different exact prior original source/module scope")
    def check_modules():
        return [c.check_cached_module({"Path":path,"Version":ver,"Sum":module_sum,"GoModSum":mod_sum,
            "Dir":str(combined/(c.escape_module(path)+"@"+c.escape_module(ver)))},
            combined,sums) for path,ver,module_sum,mod_sum in pins]
    checked_modules=check_modules()
    nd.readonly(combined)
    scope=types.SimpleNamespace(decode_rows=c.decode_rows,KNOWN_CACHE_MODULES=pins)
    for name in ("home","tmp","gopath","gocache"):(work/name).mkdir()
    env={"PATH":str(goroot/"bin")+":/usr/bin:/bin","HOME":str(work/"home"),
         "TMPDIR":str(work/"tmp"),"LC_ALL":"C","TZ":"UTC",
         "GOENV":"off","GOWORK":"off","GOTOOLCHAIN":"local","GO111MODULE":"",
         "GOROOT":str(goroot),"GOPATH":str(work/"gopath"),"GOMODCACHE":str(combined),
         "GOCACHE":str(work/"gocache"),"GOCACHEPROG":"","GOOS":"linux","GOARCH":"amd64",
         "GOAMD64":"v1","CGO_ENABLED":"0","GOEXPERIMENT":"","GOFLAGS":"","GOFIPS140":"off",
         "GODEBUG":"","GOPROXY":"off","GONOPROXY":"none","GOSUMDB":"off",
         "GOVCS":"*:off","GOPRIVATE":"","GONOSUMDB":"none","GOINSECURE":""}
    expected=dict(original_files)
    req(len(expected)==5702 and nd.census(root)==expected,"different actual restored original tracked source tree")
    original_paths=("readonly/readonly.go","readonly/readonly_test.go","readonly/vlog.go",
                    "internal/tree/tree.go","internal/tree/iterator.go","internal/lockfile/lockfile.go")
    anchors={name:nd.record(root/nd.rel(name)) for name in original_paths}
    main=nd.raw(repo/ASSETS/"cmd/readonly_full_probe/main.go",*MAIN_SOURCE_PIN)
    keys=checker.key_source(reference)
    staged={"cmd/readonly_full_probe/main.go":main,"cmd/readonly_full_probe/keys.go":keys}
    for name,data in staged.items():
        path=root/nd.rel(name)
        req(not os.path.lexists(path) and name not in expected,"new ordinary observer overlaps original source")
        nd.emit(path,data);nd.emit(proof/"authored-source"/nd.rel(name),data)
        expected[name]={"bytes":len(data),"sha256":sha(data)}
    req(len(expected)==5704 and nd.census(root)==expected,"different exact two authored source additions")
    replay.check_source_modes(root,modes)
    nd.readonly(root)
    nd.emit_json(proof/"ACTUAL-FULL-READONLY-SOURCE-ANCHORS.json",{
        "schema":"treedb-original597-full-local-native-source-anchors/v1",
        "original":anchors,"actual_authored_additions":{name:expected[name] for name in staged},
        "live_key_source_contains_expected_values":False,"original_upstream_files_modified":False})
    def check():
        req(nd.census(root)==expected and nd.census(combined)==cache_files
            and check_modules()==checked_modules and nd.record(go)==go_pin,
            "different exact original source/cache/toolchain after actual reader")
        replay.check_source_modes(root,modes)
        return True
    check()
    return root,go,go_pin,env,scope,expected,check

def main():
    global PHASE,PROOF,LAUNCHED
    parser=argparse.ArgumentParser(description=__doc__)
    for name in ("repository","writer-artifact","latest-artifact","eight-artifact","preseed-artifact","evidence"):
        parser.add_argument("--"+name,type=Path,required=True)
    a=parser.parse_args()
    req(sys.platform=="linux" and os.uname().machine=="x86_64","different pinned native reader host")
    repo=a.repository.resolve(strict=True);tools=repo/"scripts/verify";proof=a.evidence
    req(proof.is_absolute() and proof.parent.resolve(strict=True)==proof.parent
        and repo not in proof.parents and not os.path.lexists(proof),"different fresh native full reader evidence")
    proof.mkdir(mode=0o700);PROOF=proof
    work=proof.with_name(proof.name+"-work")
    root_driver=load_exact(tools/"capture-treedb-root-record-native-baseline.py",ROOT_DRIVER_SHA,"prior_writer_archive_helpers")
    nd=load_exact(tools/"capture-treedb-page-native-baseline.py",root_driver.NATIVE_SHA,"native_helpers")
    replay=load_exact(tools/"restore-treedb-original-writer-selection.py",root_driver.REPLAY_SHA,"source_restore_only")
    historical=load_exact(tools/"capture-treedb-original-597-native-writer.py",root_driver.WRITER_HELPER_SHA,"writer_custody_only")
    c=nd.module(tools/"capture-treedb-page-library-selection.py",replay.COLLECTOR_SHA,"actual_source_collector")
    writer=nd.module(tools/"capture-treedb-original-writer-selection.py",replay.WRITER_SHA,"original_source_census")
    restore=nd.module(tools/"restore-treedb-page-retained-preseed.py",replay.RESTORE_SHA,"old_preseed")
    eight=nd.module(tools/"prepare-treedb-writer-missing-module-cache.py",replay.EIGHT_SHA,"old_eight_cache_only")
    checker=load_exact(tools/"verify-treedb-original597-full-readonly-transcript.py",CHECKER_SHA,"independent_full_reader_checker")
    PHASE="restore_exact_complete_frozen_original_writer_input"
    db,reference,check_input=fixture(nd,c,root_driver,checker,a.writer_artifact,proof)
    PHASE="restore_exact_original_source_sdk_and_eleven_module_cache"
    root,go,go_pin,env,scope,expected,check_source=source(nd,c,root_driver,replay,historical,writer,restore,eight,
        checker,repo,proof,work,a,reference)
    for name in ("reader-proof","native-selected-content","metadata-tool","metadata-cache","metadata-gopath",
                 "candidate-tool","candidate-cache","candidate-gopath"):
        (proof/name).mkdir()
    reader=proof/"reader-proof"
    profile=nd.effective(reader,"go-env-before",go,root,env)
    req(nd.command(reader,"go-version",[go,"version"],root,env)[0]==b"go version go1.26.3 linux/amd64\n",
        "different exact native Go version")
    PHASE="build_one_new_original_full_readonly_native_oracle"
    exe=reader/"native.bin"
    started=time.monotonic_ns()
    nd.command(reader,"build",[go,"build","-p=2","-mod=readonly","-o",exe,SELECTOR],root,env,timeout=900)
    build_ns=time.monotonic_ns()-started
    binary=nd.record(exe)
    nd.command(reader,"native-buildinfo",[go,"version","-m",exe],root,env)
    check_source();check_input()
    PHASE="actual_native_selected_source_and_export_census"
    argv=[go,"list","-mod=readonly","-deps","-export","-compiled","-json",SELECTOR]
    listed=nd.command(reader,"selection",argv,root,env,timeout=900)[0]
    selected=nd.snapshot(proof,scope,listed,root,SELECTOR,env)
    req(selected["main"]==MAIN and selected["root"]==str(root) and selected["packages"],
        "different actual full original native selected source")
    nd.emit_json(reader/"source.json",selected)
    nd.emit_json(reader/"build-receipt.json",{
        "schema":"treedb-original597-full-local-native-build/v1","root":str(root),"selector":SELECTOR,
        "source_census":expected,"effective_go_profile":profile,"source_snapshot":nd.record(reader/"source.json"),
        "selection":nd.record(reader/"selection.stdout"),"binary":binary,"go":go_pin,
        "build_status":nd.record(reader/"build.status.json"),"build_request":nd.record(reader/"build.request.json"),
        "buildinfo":nd.record(reader/"native-buildinfo.stdout"),"elapsed_ns":build_ns})
    check_source();check_input()
    PHASE="execute_one_new_original_public_readonly_api_reference"
    run_env={"PATH":"/usr/bin:/bin","HOME":env["HOME"],"TMPDIR":env["TMPDIR"],"LC_ALL":"C","TZ":"UTC"}
    LAUNCHED=True
    started=time.monotonic_ns()
    try:
        stdout,stderr=nd.command(reader,"process",[exe],db,run_env,timeout=180,silent=False)
        process_ns=time.monotonic_ns()-started
    finally:
        exe.chmod(0o444)
        check_source();check_input()
    nd.emit(reader/"native-reference.stdout",stdout)
    nd.emit(reader/"native-reference.stderr",stderr)
    PHASE="exact_independent_all_item_writer_reference_comparison"
    status=nd.object_json(nd.raw(reader/"process.status.json"))
    req(status["stdout_sha256"]==sha(stdout) and status["stderr_sha256"]==sha(stderr),
        "different actual full reader process raw result")
    observed=checker.verify(reference,stdout,stderr,status["exit"])
    nd.emit_json(proof/"FULL-READONLY-NATIVE-TRANSCRIPT-PROOF.json",observed)
    req(nd.record(exe)==binary and not os.access(exe,os.X_OK)
        and nd.effective(reader,"go-env-after",go,root,env)==profile,
        "different actual single native executable or source profile")
    check_source();check_input()
    nd.emit_json(reader/"process-receipt.json",{
        "schema":"treedb-original597-full-local-native-process/v1","binary":binary,"root":str(root),"process_cwd":str(db),
        "effective_go_profile":profile,"process_environment":run_env,
        "input_freeze":nd.record(proof/"FULL-READONLY-INPUT-FREEZE.json"),
        "process_request":nd.record(reader/"process.request.json"),"process_status":nd.record(reader/"process.status.json"),
        "stdout":nd.record(reader/"process.stdout"),"stderr":nd.record(reader/"process.stderr"),
        "source_census":expected,"exit":0,"elapsed_ns":process_ns})
    PHASE="pure_actual_native_linked_source_and_symbol_inventory"
    elf_source=nd.raw(repo/"internal/compiler/typed_ir_native_linked_init_elf.go",digest=nd.ELF_SOURCE_SHA)
    req(elf_source.count(b"package compiler\n")==1 and elf_source.startswith(b"package compiler\n"),
        "different exact pure ELF metadata source")
    derived=elf_source.replace(b"package compiler\n",b"package main\n",1)
    req(sha(derived)==nd.DERIVED_ELF_SHA,"different exact pure standalone ELF source")
    standalone=proof/"metadata-tool/linked.go";main_go=proof/"metadata-tool/main.go"
    nd.emit(standalone,derived)
    nd.emit(main_go,nd.raw(repo/"testdata/typed_ir/treedb_page_wire_native/native-init-metadata/main.go",digest=nd.ELF_MAIN_SHA))
    tool_env=dict(env,GO111MODULE="off",GOCACHE=str(proof/"metadata-cache"),GOPATH=str(proof/"metadata-gopath"))
    inspector=proof/"metadata-tool/inspect"
    nd.command(proof,"metadata-build",[go,"build","-buildvcs=false","-o",inspector,standalone,main_go],
        proof/"metadata-tool",tool_env)
    inspector_pin=nd.record(inspector)
    linked_raw=nd.command(reader,"linked-native-init",[inspector,exe,MAIN],proof/"metadata-tool",tool_env,timeout=60)[0]
    linked=nd.object_json(linked_raw)
    req(linked["binary_sha256"]==binary["sha256"] and linked["binary_bytes"]==binary["bytes"]
        and linked["build_path"]==MAIN and linked["go_version"]=="go1.26.3"
        and nd.record(inspector)==inspector_pin,"different actual native linked init metadata")
    nm=nd.command(reader,"native-symbols",[go,"tool","nm","-size",exe],root,env,timeout=60)[0]
    req(nm and nd.record(exe)==binary and not os.access(exe,os.X_OK),"different actual native symbol evidence")
    PHASE="source_only_checked_candidate_inventory_no_grant"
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
        "--content-dir",proof/"native-selected-content"],proof/"candidate-tool",candidate_env,timeout=300)
    inventory=nd.object_json(candidate_raw)
    content_names={obj["sha256"] for owner in selected["packages"] for obj in owner["files"]}
    content_names.update(owner["export_sha256"] for owner in selected["packages"] if owner["export_sha256"])
    actual_content=nd.census(proof/"native-selected-content")
    req(set(actual_content)==content_names and all(name==pin["sha256"] for name,pin in actual_content.items()),
        "different actual full selected source content-addressed custody")
    req(candidate_stderr==b"" and inventory["schema"]=="go2rust-dependency-capsules/native-selected-candidates-v1"
        and inventory["package_count"]==len(selected["packages"]) and inventory["physical_content_count"]==len(content_names)
        and inventory["go_list_sha256"]==sha(listed) and inventory["source_snapshot_sha256"]==sha(nd.raw(reader/"source.json"))
        and inventory["source_effect_authority"] is False and inventory["no_provider_grant"] is True
        and inventory["program_execution"] is False and nd.record(candidate_bin)==candidate_pin,
        "different actual full reader source-only candidate scope")
    nd.emit(proof/"CANDIDATES.json",candidate_raw)
    check_source();check_input()
    req(nd.record(exe)==binary and not os.access(exe,os.X_OK),"different actual sole native reference binary")
    spec={"schema":"treedb-original597-full-local-native-artifact/v1","main_package":MAIN,
          "process_cwd":str(db),"input_freeze_sha256":nd.record(proof/"FULL-READONLY-INPUT-FREEZE.json")["sha256"]}
    for key,name in (("selection","selection.stdout"),("source","source.json"),("binary","native.bin"),
                     ("build_receipt","build-receipt.json"),("process_receipt","process-receipt.json"),
                     ("linked_metadata","linked-native-init.stdout")):
        spec[key+"_file"]=name;spec[key+"_sha256"]=nd.record(reader/name)["sha256"]
    nd.emit_json(reader/"native-artifact.json",spec)
    nd.emit(reader/"FULL-READONLY-INPUT-FREEZE.json",nd.raw(proof/"FULL-READONLY-INPUT-FREEZE.json"))
    generic=dict(spec,schema="go2rust-fixed-native-artifact/v2",input_freeze_file="FULL-READONLY-INPUT-FREEZE.json",
        original_manifest_file="native-artifact.json",original_manifest_sha256=nd.record(reader/"native-artifact.json")["sha256"])
    nd.emit_json(reader/"fixed-native-artifact-v2.json",generic)
    nd.emit_json(proof/"RESULT.json",{
        "schema":"treedb-original597-full-local-native-reference/v1","status":"PASS",
        "original_commit":nd.ORIGINAL_COMMIT,"original_tree":nd.ORIGINAL_TREE,
        "writer_artifact":nd.record(a.writer_artifact),"input_freeze":nd.record(proof/"FULL-READONLY-INPUT-FREEZE.json"),
        "native_reference":binary,"native_manifest":nd.record(reader/"fixed-native-artifact-v2.json"),
        "source_snapshot":nd.record(reader/"source.json"),"linked_metadata":nd.record(reader/"linked-native-init.stdout"),
        "source_candidates":nd.record(proof/"CANDIDATES.json"),"actual_selected_packages":len(selected["packages"]),
        "actual_source_content_objects":len(content_names),
        "native_stdout":nd.record(reader/"native-reference.stdout"),"native_stderr":nd.record(reader/"native-reference.stderr"),
        "independent_transcript":nd.record(proof/"FULL-READONLY-NATIVE-TRANSCRIPT-PROOF.json"),
        "native_build_elapsed_ns":build_ns,"actual_native_process_elapsed_ns":process_ns,
        "actual_native_full_reader_run_count":1,"actual_database_open":True,
        "native_writer_reexecution":False,"prior_native_reexecution":False,"new_original_checkout":False,
        "new_module_acquisition":False,"source_effect_authority":False,"provider_grant":False,"rust_translation":False})

if __name__=="__main__":
    try:
        main()
    except (OSError,ValueError,KeyError,TypeError,IndexError,AttributeError,RuntimeError,
            subprocess.TimeoutExpired,zipfile.BadZipFile,zipfile.LargeZipFile) as exc:
        if PROOF is not None:
            with (PROOF/"STOP.json").open("x",encoding="utf-8") as out:
                json.dump({"schema":"treedb-original597-full-local-native-reference/stop-v1","phase":PHASE,
                    "reason":str(exc),"new_native_full_reader_launch_attempted":LAUNCHED,
                    "native_writer_reexecution":False,"prior_native_reexecution":False,
                    "new_module_acquisition":False,"rust_translation":False},out,sort_keys=True)
                out.write("\n")
        print("STOP: "+str(exc),file=sys.stderr)
        raise SystemExit(1)
