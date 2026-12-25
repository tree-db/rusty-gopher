#!/usr/bin/env python3
"""Restore exact retained source and the original V1 native evidence.

Pure archive authentication and fixed cache-only Go source/export selection.
No new native reader, earlier native replay, compiler build, translation,
Rust run, external source acquisition, observer grant or effect authority.
The caller separately performs the explicitly authorized first no-grant
checked-source preflight after this exact input transaction.
"""
import hashlib
import io
import json
import os
from pathlib import Path
import stat
import types
import zipfile

ROOT_QUALIFIER_SHA="aca01721c7bb4ef918ec8dabd8adb69bf41f31a5047936ddd5b5d380523d4bde"
V1_RETAINED_SHA="50893426d94bcc0d6bfb5c9d8c648f52eadc5e946c717a8e8f1c33959825f7e7"
V1_CAPTURE_SHA="c784aa36ed3f35b335fd2b836cc1df11696abbc7f5f6fdf9c52112c6910f0e5f"
MATERIALIZER_SHA="5167dfee6240fb5722d4bab87ca71869e4ac1b3a3de1322dad7f398ef79d1a80"
SELECTOR="./cmd/page_manifest_probe"
MANIFEST_REL="cmd/page_manifest_probe/dependency-capsules.json"
CURRENT_POLICY_INDEX="testdata/typed_ir/treedb_manifest_v1_capsule_policy/index.json"
PRIOR_POLICY_INDEX="testdata/typed_ir/treedb_page_root_record_native/policy/index.json"

def req(ok,reason):
    if not ok:
        raise ValueError(reason)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def load_exact(path,digest,name):
    req(path.is_absolute() and path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode),
        "different exact V1 source helper")
    raw=path.read_bytes()
    req(sha(raw)==digest,"different pinned V1 source helper: "+str(path))
    module=types.ModuleType(name)
    module.__file__=str(path)
    exec(compile(raw,str(path),"exec"),module.__dict__)
    return module


def restore_current_raw(nd,v,repository,artifact,evidence):
    # Reuse the existing independent retained-positive verifier exactly.
    # It authenticates the original source, both V1 checks, real segment
    # frontiers, five immutable inputs, both closes, raw process receipts,
    # complete 168 owners and all 3063 source/export content objects.
    verification=evidence/"retained-v1-native-positive"
    v.verify(repository,artifact,verification)
    report_path=verification/"RESULT.json"
    result=nd.object_json(nd.raw(report_path))
    req(result["status"]=="PASS" and result["historical_artifact_sha256"]==v.ARTIFACT_SHA
        and result["source_snapshot_sha256"]==v.SOURCE_SHA
        and result["source_candidate_sha256"]==v.CANDIDATE_SHA
        and result["actual_original_manifest_candidates"]==2
        and result["native_binary_sha256"]==v.NATIVE_SHA and result["historical_native_exit"]==0
        and all(result[k] is False for k in ("new_native_execution","new_translation","new_rust_execution",
               "new_source_acquisition","startup_effect_authority","provider_grant","database_open",
               "selected_root_claim","root_closure_validation","v2_directory_validation","node_traversal")),
        "different exact retained original V1 native positive authority")
    # Same immutable outer bytes, locally reopened only to materialize
    # authenticated physical content. No raw archive extraction routine
    # and no historical executable tool is materialized or invoked.
    raw=v.raw_file(artifact,v.ARTIFACT_BYTES,v.ARTIFACT_SHA)
    pins=v.load_pins(repository)
    omitted={v.P+"candidate-tool/inspect",v.P+"candidate-tool/main.go",
             v.P+"metadata-tool/inspect",v.P+"metadata-tool/linked.go",v.P+"metadata-tool/main.go",
             "tree-db-root-record-native-proof/LICENSE-TreeDB"}
    req(omitted<=set(pins) and len(pins)==101,"different fixed retained tool-only exclusion roster")
    selected=set(pins)-omitted
    req(len(selected)==95 and all(name.startswith(v.P) for name in selected),
        "different exact current native proof member roster")
    current=Path(str(v.HISTORICAL_ROOT))
    req(current.is_absolute() and current.parent.resolve(strict=True)==current.parent
        and not os.path.lexists(current),"different fresh historical V1 evidence root")
    current.mkdir(mode=0o700)
    content=current/"native-selected-content"
    content.mkdir()
    historical_native=current/"reader-proof"/"native.bin"
    retained={}
    sizes={}
    seen=set()
    with zipfile.ZipFile(io.BytesIO(raw)) as archive:
        for info in archive.infolist():
            name=info.filename
            req(name not in seen and info.orig_filename==name and not (info.flag_bits&1),
                "different exact authenticated V1 archive member")
            seen.add(name)
            if info.is_dir():
                continue # already checked by the exact retained verifier
            mode=info.external_attr>>16
            req(stat.S_IFMT(mode)==stat.S_IFREG,"different retained regular V1 member")
            if name.startswith(v.CONTENT):
                address=name[len(v.CONTENT):]
                req(v.digest_ok(address) and address not in sizes
                    and 0<=info.file_size<=256*1024*1024,"different exact content address")
                body=archive.read(info)
                req(len(body)==info.file_size and sha(body)==address,"different retained actual content bytes")
                nd.emit(content/address,body)
                sizes[address]=len(body)
                continue
            req(name in pins,"different actual retained noncontent member")
            size,digest,wanted_mode=pins[name]
            req(info.file_size==size and oct(mode)==wanted_mode,"different exact retained noncontent extent/mode")
            if name in omitted:
                continue # hash-only verification already completed above
            body=archive.read(info)
            req(len(body)==size and sha(body)==digest,"different actual retained raw member")
            dest=current/nd.rel(name[len(v.P):])
            nd.emit(dest,body)
            # The actual original binary is only a file for native
            # evidence custody, never an executable in this stage.
            if dest==historical_native:
                dest.chmod(0o444)
            retained[name]=nd.record(dest)
    req(set(retained)==selected and set(pins)<=seen and len(sizes)==v.CONTENT_COUNT
        and not os.access(historical_native,os.X_OK),
        "different exact restored current native/content roster")
    census=json.dumps(sorted([[address,size] for address,size in sizes.items()]),
                      separators=(",",":")).encode("ascii")
    req(sha(census)==v.CONTENT_CENSUS_SHA and
        nd.census(content)=={address:{"bytes":size,"sha256":address} for address,size in sizes.items()},
        "different complete physical retained source/export content census")
    for name,pin in v.FROZEN.items():
        nd.raw(current/"frozen-manifest-input"/nd.rel(name),*pin)
    req(set(nd.census(current/"frozen-manifest-input"))==set(v.FROZEN),
        "different exact frozen five original inputs")
    reader=current/"reader-proof"
    original_manifest=reader/"native-artifact.json"
    original_raw=nd.raw(original_manifest,*pins[v.R+"native-artifact.json"][:2])
    native=nd.object_json(original_raw)
    req(native["schema"]=="treedb-v1-manifest-native-artifact/v1"
        and native["main_package"]==v.MAIN and native["process_cwd"]==str(v.PROCESS_CWD)
        and native["binary_sha256"]==v.NATIVE_SHA and native["source_sha256"]==v.SOURCE_SHA,
        "different exact retained native manifest")
    freeze="MANIFEST-INPUT-FREEZE.json"
    freeze_raw=nd.raw(current/freeze,*pins[v.P+freeze][:2])
    req(sha(freeze_raw)==native["input_freeze_sha256"],"different exact input freeze binding")
    nd.emit(reader/freeze,freeze_raw)
    envelope=dict(native)
    envelope["schema"]="go2rust-fixed-native-artifact/v2"
    envelope["input_freeze_file"]=freeze
    envelope["original_manifest_file"]="native-artifact.json"
    envelope["original_manifest_sha256"]=sha(original_raw)
    generic=reader/"fixed-native-artifact-v2.json"
    nd.emit_json(generic,envelope)
    nd.readonly(content)
    nd.readonly(current/"frozen-manifest-input")
    nd.readonly(reader)
    return {"current":current,"reader":reader,"content":content,"native":historical_native,
            "native_manifest":generic,"candidate":current/"CANDIDATES.json",
            "result_path":report_path,"result":result,"retained":retained,
            "source":nd.object_json(nd.raw(reader/"source.json",digest=v.SOURCE_SHA)),
            "linked":nd.object_json(nd.raw(reader/"linked-native-init.stdout")),
            "native_stdout":nd.raw(reader/"native-reference.stdout"),
            "native_stderr":nd.raw(reader/"native-reference.stderr",digest=v.STDERR_SHA)}


def prepare_manifest_v1_inputs(repository,evidence,*,native_artifact,manifest_artifact,
                               latest_artifact,eight_artifact,preseed_artifact,candidate_artifact,
                               runtime_manifest_builder=None):
    req(repository.is_absolute() and repository.resolve(strict=True)==repository
        and evidence.is_absolute() and evidence.resolve(strict=True)==evidence
        and evidence.is_dir() and repository not in evidence.parents and evidence!=repository,
        "different fresh independent V1 source evidence context")
    tools=repository/"scripts/verify"
    qual=load_exact(tools/"qualify-treedb-root-record-frozen-reader.py",ROOT_QUALIFIER_SHA,"old_root_record_custody")
    root_driver=load_exact(tools/"capture-treedb-root-record-native-baseline.py",qual.ROOT_DRIVER_SHA,"old_root_record_driver")
    nd=load_exact(tools/"capture-treedb-page-native-baseline.py",root_driver.NATIVE_SHA,"old_exact_source_helpers")
    replay=nd.module(tools/"restore-treedb-original-writer-selection.py",root_driver.REPLAY_SHA,"old_source_restore_only")
    historical=nd.module(tools/"capture-treedb-original-597-native-writer.py",root_driver.WRITER_HELPER_SHA,"old_writer_custody_only")
    collector=nd.module(tools/"capture-treedb-page-library-selection.py",replay.COLLECTOR_SHA,"old_source_collector")
    writer=nd.module(tools/"capture-treedb-original-writer-selection.py",replay.WRITER_SHA,"old_source_census")
    restore=nd.module(tools/"restore-treedb-page-retained-preseed.py",replay.RESTORE_SHA,"old_preseed")
    eight=nd.module(tools/"prepare-treedb-writer-missing-module-cache.py",replay.EIGHT_SHA,"old_eight_cache_only")
    checker=nd.module(tools/"verify-treedb-root-record-native-transcript.py",root_driver.RECORD_CHECKER_SHA,"old_record_transcript")
    prior_restore=load_exact(tools/"restore-treedb-root-record-rust-source-custody.py",qual.NATIVE_RESTORE_SHA,"old_native_source_only")
    prior_manual=load_exact(tools/"qualify-treedb-page-meta-frozen-reader.py",qual.META_QUALIFIER_SHA,"old_exact_local_hand_pins")
    v=load_exact(tools/"verify-treedb-retained-manifest-native-proof.py",V1_RETAINED_SHA,"current_v1_retained_positive")
    capture=load_exact(tools/"capture-treedb-v1-dependency-manifest-native-baseline.py",V1_CAPTURE_SHA,"current_v1_authored_source_pins")
    materializer=load_exact(tools/"prepare-treedb-manifest-v1-capsule-policy.py",MATERIALIZER_SHA,"current_v1_empty_observer_candidate")
    old=prior_restore.restore_root_record_native_inputs(nd,root_driver,replay,historical,collector,
        writer,restore,eight,checker,repository,native_artifact,latest_artifact,eight_artifact,preseed_artifact,evidence)
    previous_candidate=qual.candidate_input(nd,root_driver,collector,candidate_artifact,evidence)
    current=restore_current_raw(nd,v,repository,manifest_artifact,evidence)
    work,root,go,env=old["work"],old["root"],old["go"],old["env"]
    req(nd.object_json(nd.raw(current["current"]/"ACTUAL-PRIOR-ROOT-RECORD-OBSERVATION.json"))==old["original_observation"]
        and nd.raw(current["current"]/"frozen-manifest-input/index.db",*v.FROZEN["index.db"])==old["index"],
        "different current frozen inputs and prior actual root-record candidate observation")
    selected_root=Path(str(v.ORIGINAL_ROOT))
    req(root==selected_root and current["source"]["root"]==str(root)
        and current["source"]["main"]==v.MAIN and capture.MAIN==v.MAIN and capture.SELECTOR==SELECTOR
        and old["source"]["main"]==root_driver.MAIN,
        "different actual same physically retained original source root")
    # Exact previous original tracked source plus two prior authored
    # scratch files. Replace only those two known additions, not a
    # whole package or any original readonly function or input data.
    expected=dict(old["source_census"])
    req(len(expected)==5704 and nd.census(root)==expected,"different prior original source before V1 stage")
    removed={}
    for name,(size,git,digest) in root_driver.FIXTURE_SOURCE.items():
        path=root/nd.rel(name)
        body=nd.raw(path,size,digest)
        req(nd.git_blob(body)==git and body==nd.raw(work/"authored-source"/nd.rel(name),size,digest)
            and expected[name]=={"bytes":size,"sha256":digest},
            "different exact prior authored scratch observer")
        removed[name]=expected.pop(name)
        path.unlink()
    old_dir=root/"cmd/page_root_record_probe"
    req(old_dir.is_dir() and not any(old_dir.iterdir()),"different prior scratch command directory")
    old_dir.rmdir()
    req(len(removed)==2 and len(expected)==5702 and nd.census(root)==expected,
        "different exact original tracked source after only prior scratch removal")
    assets=repository/v.ASSETS
    added={}
    req(set(capture.FIXTURE_SOURCE)==set(v.AUTHORED),"different exact authored V1 source roster")
    for name,(size,git,digest) in capture.FIXTURE_SOURCE.items():
        dst=root/nd.rel(name)
        req((size,digest)==v.AUTHORED[name] and not os.path.lexists(dst),
            "different current original scratch source identity")
        body=nd.raw(assets/nd.rel(name),size,digest)
        req(body==nd.raw(current["current"]/"authored-source"/nd.rel(name),size,digest)
            and nd.git_blob(body)==git,"different exact historical V1 authored observation source")
        nd.emit(dst,body)
        added[name]=expected[name]={"bytes":size,"sha256":digest}
    reader=current["reader"]
    historical_build=nd.object_json(nd.raw(reader/"build-receipt.json"))
    historical_process=nd.object_json(nd.raw(reader/"process-receipt.json"))
    req(len(expected)==5704 and len(added)==2 and nd.census(root)==expected
        and expected==historical_build["source_census"]==historical_process["source_census"],
        "different complete current original source and exact prior actual V1 native build input")
    replay.check_source_modes(root,old["source_modes"])
    for name,pin in v.ORIGINAL.items():
        nd.raw(root/nd.rel(name),*pin)
    # Same exact physical Go toolchain/cache profile, original source
    # root and selected original command, no native or metadata tools.
    profile=nd.effective(evidence,"actual-v1-rejoin-go-env",go,root,env)
    req(profile==nd.object_json(nd.raw(reader/"go-env-before.stdout"))
        ==nd.object_json(nd.raw(reader/"go-env-after.stdout"))
        ==nd.object_json(nd.raw(old["native_proof"]/"go-env-before.stdout")),
        "different exact actual historical cache-only Go profile")
    argv=[go,"list","-mod=readonly","-deps","-export","-compiled","-json",SELECTOR]
    listed=nd.command(evidence,"actual-v1-rejoin-go-list",argv,root,env,timeout=600)[0]
    current_snapshot=nd.snapshot(current["current"],old["scope"],listed,root,SELECTOR,env)
    req(current_snapshot==current["source"] and len(current_snapshot["packages"])==168
        and nd.census(root)==expected and nd.census(old["combined"])==old["cache_files"]
        and old["check_modules"]()==old["checked_modules"] and nd.record(go)==old["go_pin"],
        "different actual current selected source/export/cache custody")
    # Authenticate actual previous and current native/candidate/content
    # identities and derive a fresh explicit *empty* observer input.
    previous=old["native_proof"]
    policy=materializer.materialize_no_grant_candidate(nd.raw(current["candidate"],digest=v.CANDIDATE_SHA),
        nd.raw(reader/"source.json",digest=v.SOURCE_SHA),nd.raw(reader/"selection.stdout"),
        nd.raw(reader/"linked-native-init.stdout"),current["content"],repository/CURRENT_POLICY_INDEX,
        nd.raw(previous_candidate),nd.raw(previous/"source.json"),nd.raw(previous/"linked-native-init.stdout"),
        work/"native-selected-content",repository/PRIOR_POLICY_INDEX,repository)
    manifest_helper=materializer.old_helper()
    data=manifest_helper.canonical(policy["manifest"])
    delta=policy["filepath_lexical_role_delta"]
    delta_raw=manifest_helper.canonical(delta)
    req(materializer.verify_measured_filepath_role_delta(manifest_helper,policy["manifest"],delta,current["content"])==delta,
        "different measured source-only lexical manifest role delta")
    req(policy["schema"]=="treedb-v1-manifest-no-grant-candidate-materialization/v1"
        and policy["manifest_relative_path"]==MANIFEST_REL and policy["manifest"]["schema"]=="go2rust-dependency-capsules/v5"
        and policy["manifest"]["provider_observers"]==[] and policy["requires_first_actual_checked_preflight"] is True
        and all(policy[k] is False for k in ("provider_grant","source_effect_authority","native_reexecution","rust_translation"))
        and len(data)==policy["manifest_bytes"] and sha(data)==policy["manifest_sha256"],
        "different exact first empty-observer source/IR input (no grant)")
    target=root/"cmd/page_manifest_probe"
    staged={}
    def stage(dst,body):
        rel=dst.relative_to(root).as_posix()
        req(dst.parent==target and rel not in expected and not os.path.lexists(dst),
            "different explicit manifest-relative hand/source input")
        nd.emit(dst,body)
        staged[rel]=expected[rel]={"bytes":len(body),"sha256":sha(body)}
    old_assets=repository/"testdata/typed_ir/treedb_page_root_record_native/cmd/page_root_record_probe"
    meta_assets=repository/"testdata/typed_ir/treedb_page_meta_native/cmd/page_meta_probe"
    wire_assets=repository/"testdata/typed_ir/treedb_page_wire_native/cmd/page_wire_probe"
    for name,pin in prior_manual.HAND_INPUTS.items():
        stage(target/name,nd.raw((meta_assets if name.endswith(".json") else wire_assets)/name,*pin))
    for name,pin in qual.RESOURCE_HAND.items():
        stage(target/name,nd.raw(old_assets/name,*pin))
    local=policy["source_candidate"]["local_resource_input_candidate"]
    req(local["actual_checked_source_ownership_authority"] is False
        and local["actual_checked_signature_authority"] is False and local["source_effect_authority"] is False
        and len(local["exact_hand_inputs"])==4,
        "different source-only explicit local hand candidate scope")
    for row in local["exact_hand_inputs"]:
        dst=root/nd.rel(row["staged_go_module_path"])
        req(dst==target/row["manifest_relative_rust_file"] and dst.parent==target,
            "different selected manifest-relative handwritten source")
        stage(dst,nd.raw(repository/nd.rel(row["repository_path"]),row["bytes"],row["sha256"]))
    manifest=root/nd.rel(MANIFEST_REL)
    stage(manifest,data)
    # Optional separately authenticated runtime request. The original no-grant
    # input and measured lexical delta remain immutable even in this case.
    runtime_manifest=None
    runtime_raw=None
    if runtime_manifest_builder is not None:
        runtime_manifest=target/"dependency-capsules-runtime.json"
        runtime_raw=runtime_manifest_builder(data)
        req(type(runtime_raw) is bytes and runtime_raw!=data,
            "different explicit runtime request bytes")
        stage(runtime_manifest,runtime_raw)
        nd.emit(evidence/"RUNTIME-REQUEST-MANIFEST.json",runtime_raw)
    local_manifest=target/"page-local-adapters.json"
    extra=int(runtime_manifest is not None)
    req(len(staged)==13+extra and len(expected)==5717+extra and nd.census(root)==expected,
        "different exact current 5704 original source plus thirteen explicit source/hand manifests and assets")
    replay.check_source_modes(root,old["source_modes"])
    nd.emit(evidence/"PRE-EMISSION-SOURCE-MANIFEST.json",data)
    nd.emit_json(evidence/"CURRENT-LOCAL-SOURCE-CANDIDATE.json",policy["source_candidate"])
    delta_path=evidence/"FILEPATH-LEXICAL-ROLE-DELTA.json"
    nd.emit(delta_path,delta_raw)
    # Read-only original source and every retained raw native member.
    nd.readonly(root)
    nd.readonly(current["current"])
    current_census=nd.census(current["current"])
    prior_selection_census=nd.census(previous_candidate.parent)
    positive_record=nd.record(current["result_path"])
    def recheck():
        req(nd.census(root)==expected and nd.census(old["combined"])==old["cache_files"]
            and old["check_modules"]()==old["checked_modules"] and nd.record(go)==old["go_pin"]
            and nd.census(previous)==old["native_census"]
            and nd.census(old["run_root"])==old["run_census"]
            and nd.census(previous_candidate.parent)==prior_selection_census
            and nd.census(current["current"])==current_census
            and nd.record(current["result_path"])==positive_record
            and nd.raw(manifest)==data and nd.raw(delta_path)==delta_raw
            and (runtime_manifest is None or nd.raw(runtime_manifest)==runtime_raw
                 and nd.raw(evidence/"RUNTIME-REQUEST-MANIFEST.json")==runtime_raw)
            and not os.access(current["native"],os.X_OK),
            "different original retained source/cache/native/manifest custody")
        req(materializer.verify_measured_filepath_role_delta(manifest_helper,manifest_helper.decode(nd.raw(manifest)),
            manifest_helper.decode(nd.raw(delta_path)),current["content"])==delta,
            "different retained source/manifest lexical role delta custody")
        replay.check_source_modes(root,old["source_modes"])
        for name,pin in v.ORIGINAL.items():
            nd.raw(root/nd.rel(name),*pin)
        return True
    recheck()
    custody={"schema":"treedb-original597-v1-manifest-no-grant-source-custody/v1",
             "prior_native":nd.record(native_artifact),"prior_candidate":nd.record(candidate_artifact),
             "current_native":nd.record(manifest_artifact),"prior_source":nd.record(previous/"source.json"),
             "current_source":nd.record(reader/"source.json"),"current_candidate":nd.record(current["candidate"]),
             "current_linked":nd.record(reader/"linked-native-init.stdout"),"current_selection":nd.record(reader/"selection.stdout"),
             "current_native_binary":nd.record(current["native"]),"current_native_transcript":nd.record(reader/"native-reference.stderr"),
             "current_native_positive":positive_record,"current_frozen_input_census":nd.census(current["current"]/"frozen-manifest-input"),
             "current_selected_source_content_count":3063,"current_selected_package_count":168,
             "removed_only_prior_authored_scratch":removed,"added_only_current_authored_scratch":added,
             "original_source_before_hand_count":5704,"actual_staged_explicit_hand_and_manifest_inputs":staged,
             "manifest_sha256":sha(data),"manifest_bytes":len(data),"manifest_schema":policy["manifest"]["schema"],
             "filepath_lexical_role_delta":{"bytes":len(delta_raw),"sha256":sha(delta_raw)},
             "local_manifest":nd.record(local_manifest),"generic_native_manifest":nd.record(current["native_manifest"]),
             "provider_observers":[],"provider_grant":False,"source_effect_authority":False,
             "requires_first_actual_checked_preflight":True,"native_executed":False,"rust_translation_by_helper":False,
             "new_source_acquisition":False}
    nd.emit_json(evidence/"ACTUAL-V1-NO-GRANT-SOURCE-CUSTODY.json",custody)
    return {"nd":nd,"root":root,"work":work,"go":go,"go_pin":old["go_pin"],"env":env,
            "selector":SELECTOR,"local_manifest":local_manifest,"manifest":manifest,
            "native_manifest":current["native_manifest"],"native_proof":reader,
            "native_binary":current["native"],"native_stdout":current["native_stdout"],"native_stderr":current["native_stderr"],
            "current_candidate":current["candidate"],"source":current["source"],"linked":current["linked"],"listed":listed,
            "content_dir":current["content"],"source_candidate":policy["source_candidate"],"policy_receipt":policy,
            "source_sha256":v.SOURCE_SHA,"candidate_sha256":v.CANDIDATE_SHA,"native_binary_sha256":v.NATIVE_SHA,
            "manifest_sha256":sha(data),"manifest_bytes":len(data),"custody":custody,"recheck":recheck,
            "filepath_lexical_role_delta":delta,"filepath_lexical_role_delta_path":delta_path,
            "runtime_manifest":runtime_manifest,"runtime_manifest_bytes":runtime_raw}
