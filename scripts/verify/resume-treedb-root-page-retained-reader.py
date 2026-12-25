#!/usr/bin/env python3
"""First Rust qualification of the already completed #892 corrected translation.

Exactly four fixed previously authenticated artifacts. Only one original
textflag.h header is read from the prior Go tar; no historical Go toolchain
or cache restoration, Go list, compiler or native replay.
The complete corrected independent physical verifier sees the same original
selected local checked files from authenticated native source-content rows.
Only after that succeeds are the original local source bytes detached and the
same retained emitted crates qualified in actual offline Rust debug/release.
"""
import argparse
import hashlib
import io
import json
import os
from pathlib import Path
import re
import stat
import sys
import tarfile
import types
import zipfile

TRANSLATIONS=(47100596,"98d99518a5103d59d2a242e52538c47d45b7b3b415a8a1a26c4aecb2ac6a9664")
TRANSLATION_LEDGER=(27926,"20b86fc12f1512ff22eb7d5f36086a1ea3aa8153f79ef2701be93f9221acd3a1")
CORRECTED_COMPILER=(40102985,"6ccbe92d2b087d410b6e568901c28acc1fcae91abcf28925a78b82de1036d502")
NO_GRANT_COMPILER=(40061634,"442484502b09085aa5a6922edc85a52d7fab0561ac2e874d5b5790f9305689d1")
EMPTY=(6683448,"bc2d2d98026d2629d6734b37184f741617b1046ed7d4a2d2f6d4134602c43096")
FINAL=(6690753,"57f21b48664d1db051e53186892982f2a64356ad2fd6b0f12da4d4150c661b8a")
CENSUS=(2894,"fbbc65ee4bb854b464974a6d715203bf170b4d5fbea51f40ba30aa0bb8d92108")
ROLE_ROWS=(7307,"2fbf35d1557a14d23eef0966a13c9dbd362a890659085568561bc12c813fca36")
ROOT_QUALIFIER_SHA="aca01721c7bb4ef918ec8dabd8adb69bf41f31a5047936ddd5b5d380523d4bde"
PAGE_DRIVER_SHA="7866691d972f8cdb03739faa04a1ac8abbe36a1f140fae8feaa38ba4d9e9dfff"
PAGE_RESTORE_SHA="40c19264f61955bf777e6ffe33dce255721177904f790d8feb00aece51083d97"
BINDER_SHA="5b1f56b3ea4383a8285e18f77d2525a68f9696c6df78e32881e6e27274555817"
SCOPE_SHA="6c252bc0304a9e8d9694ceab840d5903257cb0b6132b29793429628ff81e3dfd"
EMISSION_SHA="cc1aefb124ffa9c634210bcd8437dfb699a6f5270c58e155ffc16917ae18a4e9"
NODE_CHECKER_SHA="afe15c78a9d702fe6f2d4d618ecbf9af16d28e40992784426409b67b3c5da204"
NODE_EVIDENCE_SHA="cc88bb4a169b53033b3581f494614c9bc5e80c9c5b12f05b009a358e9d4f4a81"
RUST_STAGE_SHA="77059746818d8f3d514d7a364dc6273c947ece8ebb659e01522a356f24b80ac5"
LOCAL_MANIFEST=(4067,"ec2434135eaed44f037d9d82df8c9007f7f9a72dcc31b76c4055b41ce3530912")
NODE_HAND=(94,"475af27c635b747b6b04a8558ba8e37b1848cefaefebac5f8779ade9eeb96706")
CURRENT_NATIVE=(43402166,"c6bc026b935e0c200bb76cc42edae5ec61b6e943b0526460357d0ef234eeed48")
CARGO_SOURCE=(2258282,"51a58da132c4f72c5c4a4e7357c91aab2e9b5bb4086ceb718aad4855abe94918")
HEADER_PRESEED=(89017249,"a8a51576fb2b7d9991801fb9d03103ec2cf2663c3d79b595ef449c0125a7f7e1")
HEADER_GO_TAR=("toolchain/go1.26.3.linux-amd64.tar.gz",66862230,"2b2cfc7148493da5e73981bffbf3353af381d5f93e789c82c79aff64962eb556")
HEADER_MEMBER="go/pkg/include/textflag.h"
_PHASE,_PROOF="prerequisites",None

def req(ok,reason):
    if not ok:raise ValueError(reason)

def sha(raw):return hashlib.sha256(raw).hexdigest()

def phase(name):
    global _PHASE
    _PHASE=name

def exact_file(path,size,digest):
    req(path.is_absolute() and path.resolve(strict=True)==path and path.is_file() and not path.is_symlink(),"different canonical retained regular file")
    raw=path.read_bytes()
    req(len(raw)==size and sha(raw)==digest,"different retained exact file: "+str(path))
    return raw

def module(path,digest,name):
    req(path.is_absolute() and path.resolve(strict=True)==path and path.is_file() and not path.is_symlink(),"different canonical pure helper")
    raw=path.read_bytes();req(sha(raw)==digest,"different exact pure helper: "+str(path))
    obj=types.ModuleType(name);obj.__file__=str(path)
    exec(compile(raw,str(path),"exec"),obj.__dict__)
    return obj

def restore_only_textflag_header(nd,artifact,generated,repeat,proof):
    # The historical preseed's ordinary restore selected the same exact
    # GO_TAR tuple. Here no Go archive or other tar member is materialized.
    sidecar=nd.raw(generated/"go2rust-dependency-capsules.json")
    req(sidecar==nd.raw(repeat/"go2rust-dependency-capsules.json"),
        "different historical generated/repeat foreign source receipt")
    header=nd.object_json(sidecar)["selected_subset_foreign_source"]["textflag_header"]
    req(header["file"]=="pkg/include/textflag.h" and type(header["bytes"]) is int
        and 0<header["bytes"]<=65536 and re.fullmatch(r"[0-9a-f]{64}",header["sha256"]) is not None,
        "different exact measured textflag header identity")
    outer=exact_file(artifact,*HEADER_PRESEED)
    name,size,digest=HEADER_GO_TAR
    with zipfile.ZipFile(io.BytesIO(outer)) as archive:
        rows=[item for item in archive.infolist() if item.filename==name]
        req(len(rows)==1 and nd.rel(name).as_posix()==name,"different singular historical Go tar member")
        row=rows[0]
        req(not row.is_dir() and not row.flag_bits&1 and stat.S_ISREG(row.external_attr>>16)
            and row.file_size==size,"different regular historical Go tar member")
        compressed=archive.read(row)
    req(len(compressed)==size and sha(compressed)==digest,"different exact historical Go tar bytes")
    raw=None
    with tarfile.open(fileobj=io.BytesIO(compressed),mode="r|gz") as archive:
        for member in archive:
            if member.name!=HEADER_MEMBER:
                continue
            req(raw is None and member.isfile() and not member.issym() and not member.islnk()
                and member.size==header["bytes"],"different singular original regular textflag header")
            handle=archive.extractfile(member)
            req(handle is not None,"missing exact original textflag header data")
            with handle:
                raw=handle.read(header["bytes"]+1)
    req(raw is not None and len(raw)==header["bytes"] and sha(raw)==header["sha256"]
        and re.search(rb"(?m)^#define[ \t]+NOSPLIT[ \t]+4(?:[ \t]|$)",raw) is not None,
        "different exact original textflag bytes or NOSPLIT declaration")
    exact_file(artifact,*HEADER_PRESEED)
    dest=proof/"retained-textflag/textflag.h"
    nd.emit(dest,raw);dest.chmod(0o444)
    exact_file(dest,header["bytes"],header["sha256"])
    nd.emit_json(proof/"RETAINED-TEXTFLAG-HEADER.json",{
        "schema":"retained-original-textflag-header-only/v1",
        "historical_preseed_artifact_id":17777774358,"historical_preseed":nd.record(artifact),
        "historical_tar":{"member":name,"bytes":size,"sha256":digest},
        "historical_header_member":HEADER_MEMBER,"actual_emitted_header":header,
        "retained_header":nd.record(dest),"other_tar_members_materialized":0,
        "go_toolchain_restored":False,"go_executed":False})
    return dest

def restore_translations(nd,artifact,ledger_path,proof):
    ledger=json.loads(exact_file(ledger_path,*TRANSLATION_LEDGER))
    req(type(ledger) is list and len(ledger)==223,"different actual historical corrected translation roster")
    expected={}
    for name,size,digest,mode in ledger:
        req(name not in expected and type(size) is int and size>=0 and re.fullmatch(r"[0-9a-f]{64}",digest) is not None
            and stat.S_ISREG(int(mode,8)) and nd.rel(name).as_posix()==name,"different exact translation member ledger")
        expected[name]=(size,digest,int(mode,8))
    retained=proof/"retained-corrected-output"
    req(not os.path.lexists(retained),"different fresh retained corrected output")
    retained.mkdir(mode=0o700)
    exact_file(artifact,*TRANSLATIONS);seen=set();expanded=0
    with zipfile.ZipFile(artifact) as z:
        req(len(z.infolist())==len(expected),"different exact corrected output ZIP roster")
        for info in z.infolist():
            name=info.filename
            req(name in expected and name not in seen and not info.is_dir() and not info.flag_bits&1,
                "unexpected or duplicate corrected output ZIP member")
            size,digest,mode=expected[name]
            req(info.file_size==size and info.external_attr>>16==mode,"different retained raw member extent/mode")
            body=z.read(info);expanded+=len(body)
            req(expanded<=256*1024*1024 and len(body)==size and sha(body)==digest,"different exact raw corrected output member")
            dest=retained/nd.rel(name);nd.emit(dest,body);dest.chmod(0o444)
            seen.add(name)
    req(seen==set(expected),"incomplete actual corrected output member ledger")
    exact_file(artifact,*TRANSLATIONS)
    req(not os.access(retained/"go2rust",os.X_OK) and not os.access(retained/"retained-actual-no-grant/go2rust",os.X_OK),
        "historical compiler must remain hash-only")
    exact_file(retained/"go2rust",*CORRECTED_COMPILER)
    exact_file(retained/"retained-actual-no-grant/go2rust",*NO_GRANT_COMPILER)
    exact_file(retained/"PRE-EMISSION-SOURCE-MANIFEST.json",*EMPTY)
    exact_file(retained/"FINAL-DEPENDENCY-CAPSULE-MANIFEST.json",*FINAL)
    exact_file(retained/"ACTUAL-ROOT-PAGE-OBSERVER-CENSUS.json",*CENSUS)
    stop=nd.object_json(nd.raw(retained/"STOP.json"))
    req(stop["phase"]=="actual_independent_physical_original_root_page_emission_and_effect_scope"
        and stop["reason"]=="different exact explicit generated subset foreign declarations"
        and stop["native_reexecution"] is False and stop["new_source_acquisition"] is False,
        "different exact historical physical checker STOP")
    for ordinal in (1,2):
        stem="translate-"+str(ordinal)
        status=nd.object_json(nd.raw(retained/(stem+".status.json")))
        req(status["exit"]==0 and status["timeout_seconds"]==1800
            and status["stdout_sha256"]==sha(nd.raw(retained/(stem+".stdout")))
            and status["stderr_sha256"]==sha(nd.raw(retained/(stem+".stderr"))),
            "different actual retained successful translation status/streams")
        # Full raw progress log has already been independently pinned by
        # the exact 223 member ledger. No reconstruction or rerun.
        nd.raw(retained/(stem+".phase-progress.json"))
    generated,repeat=retained/"generated",retained/"repeat"
    req(len(nd.census(generated))==len(nd.census(repeat))==82 and nd.census(generated)==nd.census(repeat),
        "different 82+82 actual independently retained generated/repeat files")
    nd.readonly(retained)
    nd.emit_json(proof/"RETAINED-CORRECTED-TRANSLATIONS.json",{
        "run":51695731900,"job":159804812859,"artifact":17814894828,"outer":nd.record(artifact),
        "ledger":nd.record(ledger_path),"raw_members":223,"generated_files":82,"repeat_files":82,
        "actual_generated_repeat_equal":True,"actual_translation_exits":[0,0],"new_translation_count":0,
        "compiler_hash_only":nd.record(retained/"go2rust"),"prior_no_grant_compiler_hash_only":nd.record(retained/"retained-actual-no-grant/go2rust")})
    return retained

def main():
    global _PROOF
    parser=argparse.ArgumentParser(description=__doc__)
    for name in ("translation-artifact","root-page-artifact","sha-artifact","header-artifact","repository","evidence"):
        parser.add_argument("--"+name,type=Path,required=True)
    a=parser.parse_args()
    req(sys.platform=="linux" and os.uname().machine=="x86_64","different exact original runner target")
    repo=a.repository.resolve(strict=True);tools=repo/"scripts/verify";assets=repo/"testdata/typed_ir/treedb_root_page_capsule_policy"
    proof=a.evidence
    req(proof.is_absolute() and proof.parent.resolve(strict=True)==proof.parent and not os.path.lexists(proof),"expected new retained Rust proof")
    proof.mkdir(mode=0o700);_PROOF=proof
    phase("pure_authenticate_retained_corrected_two_translation_raw_ledger")
    qual=module(tools/"qualify-treedb-root-record-frozen-reader.py",ROOT_QUALIFIER_SHA,"prior_original_helpers_only")
    root_driver=module(tools/"capture-treedb-root-record-native-baseline.py",qual.ROOT_DRIVER_SHA,"prior_root_record_custody")
    page_driver=module(tools/"capture-treedb-root-page-native-baseline.py",PAGE_DRIVER_SHA,"prior_root_page_custody")
    nd=module(tools/"capture-treedb-page-native-baseline.py",root_driver.NATIVE_SHA,"pure_native_custody_helpers")
    page_restore=module(tools/"restore-treedb-root-page-rust-source-custody.py",PAGE_RESTORE_SHA,"pure_current_archive_only")
    wire=module(tools/"qualify-treedb-page-frozen-reader.py",qual.WIRE_VERIFIER_SHA,"prior_wire_pure")
    prior=module(tools/"qualify-treedb-page-meta-frozen-reader.py",qual.META_QUALIFIER_SHA,"prior_cargo_pure")
    resume=module(tools/"resume-treedb-page-meta-frozen-reader-rust.py",qual.META_RESUME_SHA,"prior_rust_tool_identity")
    author=module(tools/"verify-typed-ir.py",wire.AUTHOR_SHA,"independent_author_helpers")
    manual=module(tools/"verify-typed-ir-manual.py",wire.MANUAL_VERIFIER_SHA,"independent_manual_helpers")
    cargo_source=module(tools/"restore-treedb-meta-sha256-cargo-custody.py",prior.CARGO_RESTORE_SHA,"locked_cargo_source")
    page_checker_path=tools/"verify-treedb-root-page-native-transcript.py"
    page_checker=module(page_checker_path,page_driver.ROOT_PAGE_CHECKER_SHA,"prior_native_pure_transcript")
    node_checker=module(tools/"verify-treedb-root-page-node-physical.py",NODE_CHECKER_SHA,"independent_actual_node")
    emission=module(tools/"verify-treedb-root-page-emitted-physical.py",EMISSION_SHA,"corrected_independent_emission")
    prior_emission=module(tools/"verify-treedb-root-record-emitted-physical.py",qual.EMISSION_VERIFIER_SHA,"prior_physical_helpers")
    binder=module(tools/"bind-treedb-root-page-capsule-observers.py",BINDER_SHA,"exact_reviewed_observer_rows")
    rust_stage=module(tools/"resume-treedb-root-page-retained-go-free-rust.py",RUST_STAGE_SHA,"retained_first_rust_only")
    source_evidence=assets/"node-physical-source-evidence.json";scope=assets/"reviewed-observer-scope.json"
    nd.raw(source_evidence,digest=NODE_EVIDENCE_SHA);nd.raw(scope,digest=SCOPE_SHA)
    retained=restore_translations(nd,a.translation_artifact,assets/"actual-completed-translation-member-ledger.json",proof)
    generated,repeat=retained/"generated",retained/"repeat"
    compiler=retained/"go2rust";compiler_pin=nd.record(compiler)
    request=nd.object_json(nd.raw(retained/"translate-1.request.json"))
    request2=nd.object_json(nd.raw(retained/"translate-2.request.json"))
    req(request["cwd"]==request2["cwd"] and request["environment"]==request2["environment"],
        "different actual prior corrected translation source profile")

    phase("pure_restore_authenticated_original_root_page_native_and_selected_local_source")
    exact_file(a.root_page_artifact,*CURRENT_NATIVE)
    temp=Path(os.environ["RUNNER_TEMP"]).resolve(strict=True)
    root=Path(request["cwd"]);work=root.parent
    req(work==temp/"tree-db-root-record-native-proof" and root==work/"original-source" and not os.path.lexists(work),
        "different original physical source-root identity")
    work.mkdir(mode=0o700);root.mkdir(mode=0o700)
    native_retained=work/"root-page-retained-custody"
    content,materialized,expanded=page_restore.restore_current_archive(nd,a.root_page_artifact,native_retained)
    native=native_retained/"reader-proof";content_dir=native_retained/"native-selected-content"
    source_raw=nd.raw(native/"source.json",digest=page_restore.CURRENT_SOURCE_SHA256)
    source=nd.object_json(source_raw)
    candidate=native_retained/"CANDIDATES.json"
    candidate_raw=nd.raw(candidate,digest=page_restore.CURRENT_CANDIDATE_SHA256)
    linked_raw=nd.raw(native/"linked-native-init.stdout",digest=page_restore.CURRENT_LINKED_SHA256)
    listed=nd.raw(native/"selection.stdout")
    req(source["root"]==str(root) and source["main"]==page_driver.MAIN and len(source["packages"])==168
        and len(content)==3063 and not os.access(native/"native.bin",os.X_OK),
        "different retained actual root-page source/export/native custody")
    names={f["sha256"] for owner in source["packages"] for f in owner["files"]}
    names.update(owner["export_sha256"] for owner in source["packages"] if owner["export_sha256"])
    req(names==set(content) and nd.census(content_dir)=={k:{"bytes":v,"sha256":k} for k,v in content.items()},
        "different all actual selected physical source/export content")
    policy_raw=nd.raw(retained/"FINAL-DEPENDENCY-CAPSULE-MANIFEST.json",*FINAL)
    policy=nd.object_json(policy_raw)
    local={row["path"] for row in policy["local_packages"]}
    req(len(local)==18 and policy["schema"]=="go2rust-dependency-capsules/v4","different exact retained current local source roles")
    expected_source={};go_count=assembly_count=0
    for owner in source["packages"]:
        if owner["path"] not in local:continue
        for file in owner["files"]:
            role=file["role"]
            if role!="go" and not (owner["path"]=="treedb.dev/internal/node" and role=="assembly"):continue
            physical=Path(file["physical"])
            req(physical.is_absolute() and physical.is_relative_to(root) and physical==root/nd.rel(physical.relative_to(root).as_posix()),
                "different actual selected local physical source path")
            rel=physical.relative_to(root).as_posix()
            req(rel not in expected_source and content[file["sha256"]]==file["bytes"],"duplicate or changed actual selected local source pin")
            data=nd.raw(content_dir/file["sha256"],file["bytes"],file["sha256"])
            nd.emit(physical,data);expected_source[rel]={"bytes":len(data),"sha256":sha(data)}
            if role=="go":go_count+=1
            else:assembly_count+=1
    req((go_count,assembly_count)==(107,1) and nd.census(root)==expected_source,
        "different exact selected local Go/assembly source census")
    fixture=repo/"testdata/typed_ir/treedb_page_root_page_native"
    for name,(size,git,digest) in page_driver.FIXTURE_SOURCE.items():
        req(nd.raw(root/nd.rel(name),size,digest)==nd.raw(fixture/nd.rel(name),size,digest)
            and nd.raw(native_retained/"authored-source"/nd.rel(name),size,digest)==nd.raw(root/nd.rel(name))
            and nd.git_blob(nd.raw(root/nd.rel(name)))==git,
            "different retained original authored root-page observer input")
    nd.emit(proof/"LICENSE-TreeDB",nd.raw(native_retained/"LICENSE-TreeDB"))

    phase("pure_rejoin_historical_native_index_transcript_and_reviewed_observer_scope")
    spec=nd.object_json(nd.raw(native/"native-artifact.json",digest=page_restore.CURRENT_SPEC_SHA256))
    freeze_raw=nd.raw(native_retained/"ROOT-PAGE-INPUT-FREEZE.json",digest=page_restore.CURRENT_FREEZE_SHA256)
    freeze=nd.object_json(freeze_raw)
    index=nd.raw(native_retained/"frozen-index.db",*root_driver.INDEX)
    run_root=Path(spec["process_cwd"])
    req(run_root.is_absolute() and run_root.is_relative_to(work) and run_root!=work and run_root!=root
        and not os.path.lexists(run_root),"different actual original frozen process cwd")
    run_root.mkdir(parents=True,mode=0o700)
    nd.emit(run_root/"index.db",index);nd.readonly(run_root);run_census=nd.census(run_root)
    req(run_census=={"index.db":{"bytes":len(index),"sha256":sha(index)}},"different exact frozen runtime input")
    prior_obs=nd.object_json(nd.raw(native_retained/"ACTUAL-PRIOR-ROOT-RECORD-OBSERVATION.json"))
    req(freeze["schema"]=="treedb-original597-root-page-input-freeze/v1" and freeze["selected_root_claim"] is False
        and freeze["prior_native_reexecuted"] is False and freeze["new_source_acquisition"] is False
        and freeze["index"]["sha256"]==freeze["same_frozen_run_index"]["sha256"]==sha(index)
        and freeze["index"]["bytes"]==freeze["same_frozen_run_index"]["bytes"]==len(index),
        "different actual frozen current candidate input receipt")
    pages=set()
    for row in prior_obs["candidate_records"]:
        req(row["accepted"] is True,"different prior record candidate")
        fields=row["fields"];limit=fields["total_pages"] or len(index)//4096
        for page in (fields["user_root_page_id"],fields["system_root_page_id"]):
            req(type(page) is int and 0<page<limit<=len(index)//4096,"different prior root-page extent");pages.add(page)
    req(set(freeze["candidate_root_page_images"])=={str(p) for p in pages},"different original candidate page census")
    for page in pages:
        pin=freeze["candidate_root_page_images"][str(page)]
        req(nd.raw(native_retained/"candidate-pages"/f"page-{page}.bin",pin["bytes"],pin["sha256"])==index[page*4096:(page+1)*4096],
            "different exact retained physical candidate page")
    stdout=nd.raw(native/"native-reference.stdout");stderr=nd.raw(native/"native-reference.stderr",digest=page_restore.CURRENT_STDERR_SHA256)
    process=nd.object_json(nd.raw(native/"process-receipt.json"));status=nd.object_json(nd.raw(native/"process.status.json"))
    req(stdout==nd.raw(native/"process.stdout")==b"" and stderr==nd.raw(native/"process.stderr")
        and process["root"]==str(root) and process["process_cwd"]==str(run_root) and process["exit"]==0
        and status=={"exit":0,"stderr_sha256":sha(stderr),"stdout_sha256":sha(stdout)}
        and process["binary"]["sha256"]==page_restore.CURRENT_NATIVE_SHA256
        and process["input_freeze"]["bytes"]==len(freeze_raw) and process["input_freeze"]["sha256"]==sha(freeze_raw),
        "different exact retained actual original native process/status/raw stream")
    node=next(x for x in source["packages"] if x["path"]=="treedb.dev/internal/node")
    node_sources={f["name"]:nd.raw(Path(f["physical"]),f["bytes"],f["sha256"]) for f in node["files"] if f["role"]=="go"}
    req(len(node_sources)==16 and page_checker.authenticate_node_source(node_sources)==
        nd.object_json(nd.raw(native_retained/"ACTUAL-ORIGINAL-NODE-ROOT-PAGE-SOURCE-PROOF.json")),
        "different exact original Node source proof")
    observed=page_checker.verify(index,prior_obs,stdout,stderr,node_sources=node_sources)
    req(observed==nd.object_json(nd.raw(native_retained/"ROOT-PAGE-NATIVE-TRANSCRIPT-PROOF.json"))
        and observed["root_page_checks"]==observed["valid_root_page_checks"]==4 and observed["pager_closed"] is True
        and observed["actual_complete_transcript_equal"] is True and observed["selected_root_claim"] is False,
        "different independent historical native root-page observation")
    nd.emit(native/"ROOT-PAGE-INPUT-FREEZE.json",freeze_raw)
    generic=dict(spec);generic.update(schema="go2rust-fixed-native-artifact/v2",input_freeze_file="ROOT-PAGE-INPUT-FREEZE.json",
        original_manifest_file="native-artifact.json",original_manifest_sha256=page_restore.CURRENT_SPEC_SHA256)
    native_manifest=native/"fixed-native-artifact-v2.json";nd.emit_json(native_manifest,generic)
    historical_custody=nd.object_json(nd.raw(retained/"ACTUAL-PRIOR-ROOT-PAGE-CUSTODY.json"))
    req(historical_custody["source_snapshot"]==nd.record(native/"source.json")
        and historical_custody["candidate_json"]==nd.record(candidate)
        and historical_custody["generic_native_manifest"]==nd.record(native_manifest)
        and historical_custody["actual_prior_root_page_observation"]==observed
        and historical_custody["selected_content_census_sha256"]==page_restore.CURRENT_CONTENT_CENSUS_SHA256
        and historical_custody["all_regular_count"]==page_restore.CURRENT_REGULAR_COUNT
        and historical_custody["retained_noncontent_members"]==materialized
        and historical_custody["artifact"]==nd.record(a.root_page_artifact),
        "different exact historical original native custody")
    empty_raw=nd.raw(retained/"PRE-EMISSION-SOURCE-MANIFEST.json",*EMPTY)
    census_raw=nd.raw(retained/"ACTUAL-ROOT-PAGE-OBSERVER-CENSUS.json",*CENSUS)
    specs=binder.bind_root_page_observers(census_raw,scope,empty_raw,compiler_sha256=NO_GRANT_COMPILER[1],
        native_source=source_raw,native_candidates=candidate_raw,native_listed=listed,native_linked=linked_raw,
        native_binary_sha256=nd.record(native/"native.bin")["sha256"])
    role_raw=binder.canonical(specs)
    req(len(specs)==25 and (len(role_raw),sha(role_raw))==ROLE_ROWS and empty_raw.count(b'"provider_observers":[]')==1
        and empty_raw.replace(b'"provider_observers":[]',b'"provider_observers":'+role_raw,1)==policy_raw
        and specs==policy["provider_observers"],"different exact reviewed actual retained observer rows")

    phase("pure_stage_exact_original_manual_inputs_and_full_corrected_physical_verifier")
    target=root/"cmd/page_root_page_probe";current_assets=fixture/"cmd/page_root_page_probe"
    old_wire=repo/"testdata/typed_ir/treedb_page_wire_native/cmd/page_wire_probe"
    old_root=repo/"testdata/typed_ir/treedb_page_root_record_native/cmd/page_root_record_probe"
    staged={}
    def stage(name,data):
        path=target/nd.rel(name)
        req(not os.path.lexists(path),"unexpected local source/adapter overwrite")
        nd.emit(path,data);staged[path.relative_to(root).as_posix()]={"bytes":len(data),"sha256":sha(data)};return path
    local_manifest=stage("page-local-adapters.json",nd.raw(current_assets/"page-local-adapters.json",*LOCAL_MANIFEST))
    for name in ("page_decode_header.rs","page_target_endian.rs"):stage(name,nd.raw(old_wire/name,*prior.HAND_INPUTS[name]))
    stage("node_target_endian.rs",nd.raw(current_assets/"node_target_endian.rs",*NODE_HAND))
    for name,pin in qual.RESOURCE_HAND.items():stage(name,nd.raw(old_root/name,*pin))
    manifest=stage("dependency-capsules.json",policy_raw)
    nd.readonly(root);nd.readonly(native_retained)
    native_census=nd.census(native);retained_census=nd.census(native_retained)
    generated_selected=manual.generated_snapshot(generated)
    req(len(generated_selected)==82 and generated_selected==manual.generated_snapshot(repeat),"changed retained generated source")
    historical_paths=tuple(Path(request["environment"][k]) for k in ("GOROOT","GOMODCACHE","GOCACHE"))
    req(len(set(historical_paths))==3 and all(p.is_absolute() and not os.path.lexists(p) for p in historical_paths),
        "historical Go toolchain/cache paths unexpectedly materialized")
    def check_custody(staged_files):
        expected=dict(expected_source)
        for name,pin in staged_files.items():req(name not in expected,"different original source/adapter ownership");expected[name]=pin
        req(nd.census(root)==expected and nd.census(native)==native_census and nd.census(native_retained)==retained_census
            and nd.census(run_root)==run_census and not os.access(native/"native.bin",os.X_OK)
            and not os.access(compiler,os.X_OK) and nd.record(compiler)==compiler_pin and
            all(not os.path.lexists(p) for p in historical_paths),"different selected original source/native/index/retained hash-only custody")
    check_custody(staged)
    retained_header=restore_only_textflag_header(nd,a.header_artifact,generated,repeat,proof)
    retained_header_pin=nd.record(retained_header)
    summary=emission.validate_root_page_emission(generated,root,native/"source.json",native/"linked-native-init.stdout",
        native_manifest,manifest,local_manifest,candidate,manual,node_checker,source_evidence,prior_emission,
        retained_textflag_header=retained_header)
    nd.emit_json(proof/"INDEPENDENT-ROOT-PAGE-EMISSION.json",summary)
    nd.emit_json(proof/"GENERATED-SNAPSHOT.json",generated_selected)
    nd.emit_json(proof/"RETAINED-SELECTED-LOCAL-SOURCE.json",{"schema":"retained-root-page-selected-local-source/v1",
        "source_snapshot_sha256":page_restore.CURRENT_SOURCE_SHA256,"actual_selected_local_go":107,"selected_assembly":1,
        "source":expected_source,"explicit_staged_hand_and_manifests":staged,"full_original_source_tree_restored":False,
        "native_archive":nd.record(a.root_page_artifact),"native_observation":observed,"go_toolchain_or_cache_restored":False})
    check_custody(staged)

    phase("pure_restore_same_locked_rust_cargo_source")
    exact_file(a.sha_artifact,*CARGO_SOURCE)
    cargo_custody=cargo_source.restore_sha256_cargo_custody(a.sha_artifact,proof/"locked-sha-source")
    for name in ("SHA256-LOCKED-SOURCES.json","SHA256-LOCKED-TARGET.json",
                 "logs/cargo-metadata.status.json","logs/cargo-metadata.stdout","logs/cargo-metadata.stderr"):
        req(nd.raw(cargo_custody["root"]/nd.rel(name))==nd.raw(retained/"locked-sha-source"/nd.rel(name)),
            "different exact prior corrected translation Cargo source receipt: "+name)
    actual={"root":root,"work":work,"native_proof":native,"native_census":native_census,"source_census":expected_source,
        "run_root":run_root,"run_census":run_census,"native_stdout":stdout,"native_stderr":stderr,
        "prior_root_record_observation":prior_obs,"original_observation":observed,"historical_go_paths":historical_paths,
        "check_root_page_custody":check_custody}
    prepared={"actual":actual,"root":root,"work":work,"staged":staged,"page_restore":page_restore}
    outputs=rust_stage.qualify_root_page_rust(nd,root_driver,manual,prior,resume,author,cargo_source,node_checker,page_checker_path,
        proof,prepared,compiler,compiler_pin,None,generated,repeat,generated_selected,summary,cargo_custody,phase)
    req(set(outputs)=={"debug","release"} and nd.record(compiler)==compiler_pin and not os.access(compiler,os.X_OK)
        and nd.record(retained_header)==retained_header_pin,
        "different final immutable retained compiler and first Rust outputs")
    nd.emit_json(proof/"RESULT.json",{"schema":"treedb-original597-root-page-candidate-go-free-rust/v1","status":"PASS",
        "actual_corrected_translation_artifact":nd.record(a.translation_artifact),"compiler_hash_only":compiler_pin,
        "actual_prior_generated_translations":2,"actual_repeated_generated_equal":True,"new_translation_count":0,
        "actual_reviewed_observer_roles":25,"final_manifest_sha256":FINAL[1],
        "actual_checked_source_sha256":page_restore.CURRENT_SOURCE_SHA256,"actual_original_native_sha256":page_restore.CURRENT_NATIVE_SHA256,
        "physical_emission":nd.record(proof/"INDEPENDENT-ROOT-PAGE-EMISSION.json"),"rust_outputs":outputs,
        "retained_textflag_header":retained_header_pin,"retained_textflag_header_receipt":nd.record(proof/"RETAINED-TEXTFLAG-HEADER.json"),
        "actual_original_native_root_page_checks":4,"compiler_rebuilt":False,"prior_no_grant_reexecuted":False,
        "native_reexecution":False,"new_source_acquisition":False,"selected_root_claim":False,
        "root_closure_validation":False,"node_traversal":False,"database_open":False,"manifest_validation":False})

if __name__=="__main__":
    try:main()
    except (OSError,ValueError,TypeError,KeyError,RuntimeError,zipfile.BadZipFile,tarfile.TarError) as exc:
        if _PROOF is not None:
            with (_PROOF/"STOP.json").open("x",encoding="utf-8") as out:
                json.dump({"schema":"treedb-root-page-retained-first-rust/stop-v1","phase":_PHASE,"reason":str(exc),
                    "new_translation_count":0,"compiler_rebuilt":False,"native_reexecution":False,
                    "new_source_acquisition":False,"selected_root_claim":False,"database_open":False},out,sort_keys=True);out.write("\n")
        print("STOP: "+str(exc),file=sys.stderr);raise SystemExit(1)
