#!/usr/bin/env python3
"""Actual distinct bounded observer-only runnable source attempt. Preserve prior strict partial actual source/effect evidence and byte-exact V2 all-row identity custody. No old native/author/source workload replay; Rust only after genuine separately scoped emitted source."""
import argparse, hashlib, io, json, os, stat, subprocess, sys, time, types, zipfile
from pathlib import Path

FULL_NATIVE_DRIVER_SHA="972c19b609f445f1fc92a5f291c7fe373ab1544131079a7dcb82ca3f59ff0d8a"
FULL_NATIVE_ZIP=(73612657,"ceb5af461c62d5996dee7e213cd7f70a7bc7052dc9bc23a5e1f185a450155ba4")
PHASE="authenticate_prior_full_native_source"
PROOF=None
LAUNCHED=False
ASSET_SOURCES=[
  [
    "hand_operations.rs",
    [
      "testdata/typed_ir/treedb_readonly_original_owned_hybrid/hand_operations.rs"
    ],
    "729bd6142e1ecec4cc9585ea4e91781746cb0507735678facc14bed060e7e7ac"
  ],
  [
    "reader.rs",
    [
      "testdata/typed_ir/treedb_readonly_original_owned_hybrid/reader.rs"
    ],
    "34927b9670b71e191c08cae96063860dba4e9d13ce9b55dc7dc7f73bb488b8a9"
  ],
  [
    "codec.rs",
    [
      "testdata/typed_ir/treedb_readonly_codec_dict0/codec.rs"
    ],
    "15a2277e8537a34915a109bec97e27c6ab3991b9bd92aa014e2f771cf1c1c527"
  ],
  [
    "vlog_read.rs",
    [
      "testdata/typed_ir/treedb_readonly_vlog_owned_read/vlog_read.rs"
    ],
    "56b27e3092dc5bfd0d8f06824c185c1db39de71c1ba2ffea1f564368f2af3f71"
  ],
  [
    "leaf_read.rs",
    [
      "testdata/typed_ir/treedb_readonly_stored_leaf_read/leaf_read.rs"
    ],
    "9f8456d00e5cf54c23610f31387c527fe74d52ca78f79136b71cb53c50271120"
  ],
  [
    "root_read.rs",
    [
      "testdata/typed_ir/treedb_readonly_selected_root/root_read.rs"
    ],
    "4c0e22db5c70b71a33d25033cf083a1cf36ae6091ca14d84382f440f4ef3fc9e"
  ],
  [
    "root_v1.rs",
    [
      "testdata/typed_ir/treedb_readonly_public_bounded/root_v1.rs"
    ],
    "874f0d340a9a60aa23e560934755a3cdd720866f644f0cf8fbb864e3184633c1"
  ],
  [
    "go_native_local_inventory.rs",
    [
      "internal/compiler/runtime/go_native_local_inventory.rs",
      "internal/compiler/runtime/go_native_local_inventory_read.rs"
    ],
    "ddce459b8edfb6ee41828bed2c9c48b370a6cc86524d46bb90f6891d4156c40f"
  ]
]
INTENT_PATH="testdata/typed_ir/treedb_readonly_original_owned_hybrid/intent.json"
INTENT_SHA="b793e8d54d9d0a61a6616c9d947b20446ac0edbdf52c842d845da176ea62f946"
STARTUP_SUPPLEMENT_PATH="testdata/typed_ir/treedb_readonly_original_owned_hybrid/startup-adapters.json"
STARTUP_SUPPLEMENT_SHA="af2b86558cee0c2bb15ce7d2a487eaeb82032b28c0680302ad2ebe78ce32a9aa"
STARTUP_REGISTRATION_PATH="testdata/typed_ir/treedb_readonly_original_owned_hybrid/startup-registrations.json"
STARTUP_REGISTRATION_SHA="da9c5f7ba4fac5d3879c464898a7820cd8aa944a89bc84f0a177ac57c76b57b3"
LIBRARY_MANIFEST_PATH="testdata/typed_ir/treedb_readonly_original_owned_hybrid/library-adapters.json"
LIBRARY_MANIFEST_SHA="f8c90c3d76c2c91a54883c245f549c1285aba2baf1dc3c1a1c22fa7562aefc23"
MATERIAL_MANIFEST_PATH="testdata/typed_ir/treedb_readonly_original_owned_hybrid/material-startup-adapters.json"
MATERIAL_MANIFEST_SHA="7e2961094c3843be69a97a6d3d498ae587025cfa8df029046eba6f962296c24a"
OPAQUE_SOURCE_SNAPSHOT_SHA="4c54a81fcee0541bd7c3370e18612f46bad9f4fc711890f193bb06208d9a000b"
COMBINED_MANIFEST_PATH="testdata/typed_ir/treedb_readonly_original_owned_hybrid/combined-adapters.json"
COMBINED_MANIFEST_SHA="e9d5907c9697b7bb61418bfd2712f9993eb3b6d193ed3de52e83fc415f7fd14c"
LIBRARY_CARGO_PATH="testdata/typed_ir/treedb_readonly_original_owned_hybrid/Cargo.library.toml"
LIBRARY_CARGO_SHA="9623497bc846da1b210925a985c812d76ff01dacf92a2b5750889652d5410e2d"
STARTUP_HAND_PATH="testdata/typed_ir/archived_startup_bmi_host/bmi_pair.rs"
STARTUP_HAND_SHA="b068c3edd5e1a7ef87f92b928892b2128861847f4cf9e4a7c876badc92d1e823"
STARTUP_LZ4_PATH="testdata/typed_ir/archived_startup_lz4_cpu_host/cpu_capabilities.rs"
STARTUP_LZ4_SHA="26493153056d5f9069561f17488c8947a6cfe39c845ebd639a31807c7577bbac"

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


def retained(nd,a,proof):
    names={
        "RESULT.json": (3137,"ab82476918ceb697a789b0d9d21898e93b87a6427cfd6f8e97484b1f976948d1"),
        "expected-reference.tsv":(316975,"7225013b1b75a151eb10541c787c5aeda1ab2cf8b60720bd5f305d9c814bbedd"),
        "reader-proof/source.json":(1287008,"4c54a81fcee0541bd7c3370e18612f46bad9f4fc711890f193bb06208d9a000b"),
        "reader-proof/selection.stdout":(451632,"8aba354fae323cc064e5412209baa97b306155bad2fd2dbc2bd5c7b64562a5ef"),
        "reader-proof/build-receipt.json":(928766,"139e095c5a676b3eed7760a3d6c6174998aa013e93162070e1584ca5765e7543"),
        "reader-proof/go-env-before.stdout":(834,"f31ff352757fcdbd5d593a65529ba52faf7d25193cde74a855600a5cedcb9acc"),
        "reader-proof/native-reference.stderr":(2013481,"ccf628c3001d7c48982834a12beb255959be9d7256223966bfd00417796e6363"),
        "reader-proof/native-reference.stdout":(0,sha(b""))}
    out={}
    with zipfile.ZipFile(io.BytesIO(nd.raw(a.native_artifact,*FULL_NATIVE_ZIP))) as z:
        rows=z.infolist();lookup={x.filename:x for x in rows}
        req(len(rows)==len(lookup)==4428,"different retained full native archive census")
        for name,pin in names.items():
            row=lookup[name]
            req(not row.is_dir() and stat.S_IFMT(row.external_attr>>16) in (0,stat.S_IFREG)
                and not row.flag_bits&1 and row.file_size<=128*1024*1024,"different retained member:"+name)
            data=z.read(row)
            req(len(data)==row.file_size and (pin is None or pin==(len(data),sha(data))),"different retained member bytes:"+name)
            nd.emit(proof/"retained"/name,data);out[name]=data
    result=nd.object_json(out["RESULT.json"])
    req(result["status"]=="PASS" and result["actual_native_full_reader_run_count"]==1
        and result["actual_database_open"] is True and result["rust_translation"] is False
        and result["actual_selected_packages"]==168 and result["actual_source_content_objects"]==3063,
        "different retained full native reference")
    return out

def rejoin_provisional_original_startup_disposition(nd,actual_material,material_raw,snapshot_raw,retained_raw,retained_outer_raw):
    """Validate exact already-authored explicit provisional rows against retained actual material. Do not reauthor or alter bytes."""
    req(actual_material["schema"]=="go2rust-archived-owned-material-startup-observation/v1"
        and actual_material["status"]=="checked_actual_material_combined_source_ir_candidate_no_execution_or_omission_authority"
        and not actual_material.get("refusals",[])
        and actual_material["combined_input_sha256"]==sha(material_raw),
        "different actual complete latest material candidate")
    source=actual_material["actual_combined_source_root_effect_candidates"]
    opaque=actual_material["actual_original_opaque_stock_local_source_candidates"]
    source_rows=source["all_original_source_root_effect_candidates"]
    opaque_rows=opaque["all_original_opaque_startup_rows"]
    req(source["execution_authority"] is False and source["omission_authority"] is False
        and opaque["execution_authority"] is False and opaque["omission_authority"] is False
        and opaque["retained_original_source_snapshot_sha256"]==sha(snapshot_raw)
        and len(source_rows)==source["all_original_source_root_count"]==392
        and len(opaque_rows)==source["opaque_startup_owners_unresolved"]==114,
        "different actual complete original startup and opaque source owner row scope")
    req(len({(row["source"]["package"],row["source"]["kind"],row["source"]["ordinal"],row["source"]["owner"]) for row in source_rows})==392
        and len({row["original_opaque_owner"]["package"] for row in opaque_rows})==114
        and all(type(row["selected_in_actual_combined_graph"]) is bool for row in source_rows)
        and all(type(row["exact_selected_source_no_local_work_candidate"]) is bool for row in opaque_rows),
        "duplicate or ambiguous original startup source/opaque owner row")
    roots=[{"source":row["source"],"native_package_index":row["native_package_index"],
        "mode":"generated_original_root" if row["selected_in_actual_combined_graph"] else "unresolved_retained_refuse"}
        for row in source_rows]
    owners=[{"package":row["original_opaque_owner"]["package"],
        "native_package_index":row["original_opaque_owner"]["native_package_index"],
        "mode":"checked_selected_source_no_local_startup_action" if row["exact_selected_source_no_local_work_candidate"] else "unresolved_retained_refuse"}
        for row in opaque_rows]
    req(sum(row["mode"]=="generated_original_root" for row in roots)==source["actual_selected_original_roots"]
        and sum(row["mode"]=="checked_selected_source_no_local_startup_action" for row in owners)==opaque["local_no_work_source_candidate_count"]
        and any(row["mode"]=="unresolved_retained_refuse" for row in roots+owners),
        "provisional author must retain all still unresolved source/opaque owners explicitly")
    spec={"schema":"go2rust-archived-original-startup-dispositions/v1",
        "policy":"bounded-readonly-observer-explicit-original-startup-ownership/v1",
        "combined_input_sha256":sha(material_raw),"stock_source_snapshot_sha256":sha(snapshot_raw),
        "original_root_dispositions":roots,"opaque_owner_dispositions":owners}
    req(nd.object_json(retained_raw)==spec,"different existing exact authored provisional startup disposition rows")
    raw=retained_raw
    outer={"schema":"go2rust-archived-owned-readonly-observer/v1",
        "source_policy":"bounded-readonly-observer-explicit-original-startup-ownership/v1",
        "material_manifest_file":"material-startup-adapters.json","material_manifest_sha256":sha(material_raw),
        "startup_disposition_file":"startup-disposition.json","startup_disposition_sha256":sha(raw),
        "startup_hand_modules":[
            {"rust_file":"startup-bmi-pair.rs","rust_sha256":STARTUP_HAND_SHA,"module":"startup_bmi_pair"},
            {"rust_file":"startup-lz4-capabilities.rs","rust_sha256":STARTUP_LZ4_SHA,"module":"startup_lz4_capabilities"},
        ]}
    req(nd.object_json(retained_outer_raw)==outer,"different existing exact authored runnable wrapper")
    return retained_raw,retained_outer_raw

def selected_original_startup_disposition(nd,proof,prior_manifest_raw,prior_route_detail_raw,selection_raw,material_raw,snapshot_raw):
    """Apply only the explicit reviewed candidate IDs to previous unresolved original rows.
    Current final compiler rederives each private source/IR/provider proof; this host does not grant effects.
    """
    prior=nd.object_json(prior_manifest_raw);detail=nd.object_json(prior_route_detail_raw)
    chosen=nd.object_json(selection_raw)
    req(set(chosen)=={"schema","actual_provisional_detail_sha256","prior_provisional_manifest_sha256",
        "private_root_contracts","opaque_owner_contracts","builtin_pseudo_no_native_startup_owners","prepared_stock_actions"}
        and chosen["schema"]=="go2rust-original-bounded-startup-selection/v1"
        and chosen["actual_provisional_detail_sha256"]==sha(prior_route_detail_raw)
        and chosen["prior_provisional_manifest_sha256"]==sha(prior_manifest_raw)
        and prior["schema"]=="go2rust-archived-original-startup-dispositions/v1"
        and prior["policy"]=="bounded-readonly-observer-explicit-original-startup-ownership/v1"
        and prior["combined_input_sha256"]==sha(material_raw) and prior["stock_source_snapshot_sha256"]==sha(snapshot_raw)
        and detail["schema"]=="go2rust-archived-owned-readonly-observer-refusal/v1"
        and detail["emission"]=="refused_no_runnable_output",
        "different exact prior actual provisional candidate and reviewed selection input")
    roots=prior["original_root_dispositions"];owners=prior["opaque_owner_dispositions"]
    req(len(roots)==392 and len(owners)==114,"different complete original startup disposition census")
    def root_key(r):
        s=r["source"]
        return s["package"],s["kind"],s["ordinal"],s["owner"],r["native_package_index"]
    def owner_key(r):return r["package"],r["native_package_index"]
    target_roots={root_key(r):r for r in roots};target_owners={owner_key(r):r for r in owners}
    req(len(target_roots)==392 and len(target_owners)==114,"duplicate actual original disposition rows")
    candidates=detail["checked_bounded_ownership_candidates"]
    by_id={r["contract_id"]:r["checked_contract"] for r in candidates}
    req(isinstance(candidates,list) and len(by_id)==len(candidates) and all(r["contract_id"] and r["checked_contract"]["mode"]
        and r["contract_id"].startswith(r["checked_contract"]["mode"]+":") for r in candidates),
        "different exact actual independently checked candidate contract roster")
    used_contracts=set();changed_roots=set();changed_owners=set()
    def contract(contract_id,allowed):
        candidate=by_id.get(contract_id);req(candidate is not None and contract_id not in used_contracts
            and candidate["mode"] in allowed,"missing duplicate or incompatible exact reviewed candidate ID")
        used_contracts.add(contract_id);return candidate
    for row in chosen["private_root_contracts"]:
        req(set(row)=={"source","contract_id"},"invalid reviewed private root selection shape")
        c=contract(row["contract_id"],{"hand-private-finite-value/v1","hand-private-source-construction-replaced-dependency/v1"})
        actual=c["actual_private_root"]
        key=root_key(actual);target=target_roots.get(key)
        req(target is not None and target["mode"]=="unresolved_retained_refuse" and key not in changed_roots
            and actual["source"]==row["source"]==target["source"]
            and actual["native_package_index"]==target["native_package_index"] and actual["selected_in_actual_combined_graph"] is False,
            "reviewed exact candidate must own one previously unresolved actual original private root")
        target["mode"]="explicit_hand_owned_private_source_effect";target["contract_id"]=row["contract_id"];changed_roots.add(key)
    for row in chosen["opaque_owner_contracts"]:
        req(set(row)=={"package","native_package_index","contract_id"},"invalid reviewed opaque owner selection shape")
        key=owner_key(row);target=target_owners.get(key)
        c=contract(row["contract_id"],{"runtime-canonical-text-error-local-allocation/v1","runtime-zero-local-storage-replaced-dependency/v1",
            "runtime-local-value-construction-replaced-dependency/v1"})
        actual=c["actual_private_opaque_local_storage"]["original_opaque_owner"]
        req(target is not None and target["mode"]=="unresolved_retained_refuse" and key not in changed_owners
            and owner_key(actual)==key,"reviewed exact candidate must own one previously unresolved actual opaque owner")
        target["mode"]="explicit_runtime_owned_opaque_startup";target["contract_id"]=row["contract_id"];changed_owners.add(key)
    opaque_observation=detail["source_observation"]["combined_candidate"]["actual_original_opaque_stock_local_source_candidates"]
    actual_opaque={owner_key(r["original_opaque_owner"]):r for r in opaque_observation["all_original_opaque_startup_rows"]}
    req(len(actual_opaque)==114,"different current actual checked opaque source owner census")
    for row in chosen["builtin_pseudo_no_native_startup_owners"]:
        req(set(row)=={"package","native_package_index"},"invalid reviewed builtin pseudo owner selection shape")
        key=owner_key(row);target=target_owners.get(key);observed=actual_opaque.get(key)
        req(target is not None and target["mode"]=="unresolved_retained_refuse" and key not in changed_owners
            and observed is not None and observed.get("exact_builtin_pseudo_no_native_startup_candidate") is True,
            "reviewed builtin pseudo owner must have exact actual candidate evidence")
        target["mode"]="checked_builtin_pseudo_no_native_startup_action";changed_owners.add(key)
    # Any future exact stock action contract needs its own independent
    # authenticated actual action roster from this compiler route. Do not
    # accept or choose it from other opaque/source candidate identities.
    req(chosen["prepared_stock_actions"]==[],"prepared stock action requires separate exact actual action evidence admission")
    req(len(used_contracts)==len(by_id)==53
        and len(changed_roots)==42 and sum(1 for k in changed_owners if target_owners[k]["mode"]=="explicit_runtime_owned_opaque_startup")==11
        and len(used_contracts)==len(changed_roots)+sum(1 for k in changed_owners if target_owners[k]["mode"]=="explicit_runtime_owned_opaque_startup"),
        "different explicit selected ownership contract count")
    remaining=sum(r["mode"]=="unresolved_retained_refuse" for r in roots+owners)
    req(len(changed_roots)+len(changed_owners)>0,"no actual reviewed selection changes")
    raw=(json.dumps(prior,indent=2,ensure_ascii=False)+"\n").encode("utf-8")
    outer={"schema":"go2rust-archived-owned-readonly-observer/v1",
        "source_policy":"bounded-readonly-observer-explicit-original-startup-ownership/v1",
        "material_manifest_file":"material-startup-adapters.json","material_manifest_sha256":sha(material_raw),
        "startup_disposition_file":"startup-disposition.json","startup_disposition_sha256":sha(raw),
        "startup_hand_modules":[
            {"rust_file":"startup-bmi-pair.rs","rust_sha256":STARTUP_HAND_SHA,"module":"startup_bmi_pair"},
            {"rust_file":"startup-lz4-capabilities.rs","rust_sha256":STARTUP_LZ4_SHA,"module":"startup_lz4_capabilities"},
        ]}
    outer_raw=(json.dumps(outer,indent=2,ensure_ascii=False)+"\n").encode("utf-8")
    return raw,outer_raw,remaining

def rejoin_explicit_language_runtime_bootstrap_profile(nd,old,provisional_raw,runnable_raw,retained_raw,retained_outer_raw,retained_result,retained_process):
    """Rejoin existing exact authored v2 metadata and prior explicitly reviewed root/opaque rows. Do not author or change bytes."""
    result=old["RESULT.json"]
    req((len(result),sha(result))==(3137,"ab82476918ceb697a789b0d9d21898e93b87a6427cfd6f8e97484b1f976948d1"),
        "different exact retained native reference RESULT")
    req(retained_result==result,"different prior actually staged native RESULT")
    process=retained_process
    req((len(process),sha(process))==(928886,"51c4d2888558075c4556232e815e27397806551aa71bf3250869d80d1ebc94ac"),
        "different exact prior actually staged native process receipt")
    parsed=nd.object_json(process)
    req(parsed["schema"]=="treedb-original597-full-local-native-process/v1" and parsed["exit"]==0
        and parsed["process_environment"]=={"PATH":"/usr/bin:/bin","HOME":"/home/runner/work/_temp/treedb-original597-full-readonly-native-proof-work/home",
            "TMPDIR":"/home/runner/work/_temp/treedb-original597-full-readonly-native-proof-work/tmp","LC_ALL":"C","TZ":"UTC"}
        and parsed["stdout"]["bytes"]==0 and parsed["stdout"]["sha256"]==sha(b"")
        and parsed["stderr"]["bytes"]==2013481 and parsed["stderr"]["sha256"]=="ccf628c3001d7c48982834a12beb255959be9d7256223966bfd00417796e6363",
        "different exact retained closed original native process profile")
    spec=nd.object_json(provisional_raw);outer=nd.object_json(runnable_raw)
    req(spec["schema"]=="go2rust-archived-original-startup-dispositions/v1"
        and spec["policy"]=="bounded-readonly-observer-explicit-original-startup-ownership/v1"
        and len(spec["original_root_dispositions"])==392 and len(spec["opaque_owner_dispositions"])==114
        and outer["startup_disposition_sha256"]==sha(provisional_raw)
        and outer["schema"]=="go2rust-archived-owned-readonly-observer/v1",
        "different exact original explicit v1 disposition and runnable wrapper")
    spec["schema"]="go2rust-archived-original-startup-dispositions/v2"
    spec["language_runtime_bootstrap_profile"]={"schema":"go2rust-bounded-language-runtime-bootstrap-profile/v1",
        "native_reference_result_file":"native-reference-result.json","native_reference_result_sha256":sha(result),
        "native_reference_process_receipt_file":"native-reference-process-receipt.json","native_reference_process_receipt_sha256":sha(process),
        "rust_process_environment_policy":"closed-go-free-path-empty-isolated-home-tmp-c-utc/v1"}
    req(nd.object_json(retained_raw)==spec,"different existing exact authored reviewed v2 startup disposition")
    outer["startup_disposition_sha256"]=sha(retained_raw)
    req(nd.object_json(retained_outer_raw)==outer,"different existing exact authored reviewed v2 runnable wrapper")
    return retained_raw,retained_outer_raw,retained_result,retained_process

def exact_candidate_list(raw,expected_count=53):
    def unique(pairs):
        out={}
        for key,value in pairs:
            req(key not in out,"duplicate actual retained candidate JSON key")
            out[key]=value
        return out
    rows=json.loads(raw,object_pairs_hook=unique)
    req(isinstance(rows,list) and len(rows)==expected_count
        and all(isinstance(row,dict) and set(row)=={"contract_id","checked_contract"}
            and isinstance(row["contract_id"],str) and row["contract_id"]
            and isinstance(row["checked_contract"],dict) for row in rows)
        and len({row["contract_id"] for row in rows})==expected_count,
        "different exact actual prior checked candidate list")
    return rows

def main():
    global PHASE,PROOF,LAUNCHED
    parser=argparse.ArgumentParser(description=__doc__)
    for name in ("repository","native-artifact","latest-artifact","eight-artifact","preseed-artifact","reader-artifact","prior-attempt","prior-runtime-artifact","prior-archive-bound-stop","evidence"):
        parser.add_argument("--"+name,type=Path,required=True)
    a=parser.parse_args()
    req(sys.platform=="linux" and os.uname().machine=="x86_64","different pinned native reader host")
    repo=a.repository.resolve(strict=True);tools=repo/"scripts/verify";proof=a.evidence
    req(proof.is_absolute() and proof.parent.resolve(strict=True)==proof.parent
        and repo not in proof.parents and not os.path.lexists(proof),"different fresh native full reader evidence")
    proof.mkdir(mode=0o700);PROOF=proof
    nd_full=load_exact(tools/"capture-treedb-original597-full-readonly-native.py",FULL_NATIVE_DRIVER_SHA,"full_source_custody")
    ROOT_DRIVER_SHA=nd_full.ROOT_DRIVER_SHA
    CHECKER_SHA=nd_full.CHECKER_SHA
    root_driver=load_exact(tools/"capture-treedb-root-record-native-baseline.py",ROOT_DRIVER_SHA,"prior_writer_archive_helpers")
    nd=load_exact(tools/"capture-treedb-page-native-baseline.py",root_driver.NATIVE_SHA,"native_helpers")
    replay=load_exact(tools/"restore-treedb-original-writer-selection.py",root_driver.REPLAY_SHA,"source_restore_only")
    historical=load_exact(tools/"capture-treedb-original-597-native-writer.py",root_driver.WRITER_HELPER_SHA,"writer_custody_only")
    c=nd.module(tools/"capture-treedb-page-library-selection.py",replay.COLLECTOR_SHA,"actual_source_collector")
    writer=nd.module(tools/"capture-treedb-original-writer-selection.py",replay.WRITER_SHA,"original_source_census")
    restore=nd.module(tools/"restore-treedb-page-retained-preseed.py",replay.RESTORE_SHA,"old_preseed")
    eight=nd.module(tools/"prepare-treedb-writer-missing-module-cache.py",replay.EIGHT_SHA,"old_eight_cache_only")
    checker=load_exact(tools/"verify-treedb-original597-full-readonly-transcript.py",CHECKER_SHA,"independent_full_reader_checker")

    old=retained(nd,a,proof)
    reference=old["expected-reference.tsv"]
    req(len(checker.reference_rows(reference))==597,"different actual writer reference")
    selected=nd.object_json(old["reader-proof/source.json"])
    prior=nd.object_json(old["reader-proof/build-receipt.json"])
    old_profile=nd.object_json(old["reader-proof/go-env-before.stdout"])
    req(selected["main"]==nd_full.MAIN and len(selected["packages"])==168
        and prior["source_snapshot"]["sha256"]==sha(old["reader-proof/source.json"])
        and prior["selection"]["sha256"]==sha(old["reader-proof/selection.stdout"])
        and prior["effective_go_profile"]==old_profile,"different retained source/profile joins")
    old_root=Path(selected["root"]);work=old_root.parent
    req(work.parent==proof.parent and work.name=="treedb-original597-full-readonly-native-proof-work"
        and work.resolve()==work,"different retained source location")
    PHASE="restore_exact_original_full_source_profile"
    root,go,go_pin,env,scope,expected,check_source=nd_full.source(nd,c,root_driver,replay,historical,writer,
        restore,eight,checker,repo,proof,work,a,reference)
    req(root==old_root and expected==prior["source_census"] and go_pin==prior["go"],
        "different actual prior source/SDK custody")
    profile=nd.effective(proof,"go-env-before",go,root,env)
    req(profile==old_profile,"different actual prior effective Go profile")
    count=0
    for package in selected["packages"]:
        for row in package["files"]:
            nd.raw(Path(row["physical"]),row["bytes"],row["sha256"]);count+=1
    nd.emit_json(proof/"RETAINED-SOURCE-REJOIN.json",{
        "selected_packages":168,"physical_source_rows":count,"effective_go_profile":profile,
        "source_snapshot":nd.record(proof/"retained/reader-proof/source.json"),
        "prior_native_result":nd.record(proof/"retained/RESULT.json"),"native_execution":False,"export_rebuilt":False})
    check_source()
    req(len(expected)==5704,"different actual original unchanged full source roster")
    PHASE="stage_explicit_original_owned_resource_candidate_inputs"
    # Candidate Rust assets are separate from the original Go files. Preserve
    # the actual previous original source census and only add named assets.
    cmd=root/"cmd/readonly_full_probe"
    stage=cmd/"owned-v11-inputs"
    previous=dict(expected)
    mode=stat.S_IMODE(cmd.lstat().st_mode);cmd.chmod(mode|stat.S_IWUSR)
    try:
        stage.mkdir(mode=0o700)
        staged={}
        for name,paths,pin in ASSET_SOURCES:
            data=b"".join(nd.raw(repo/path) for path in paths)
            req(sha(data)==pin,"different exact candidate hand asset "+name)
            target=stage/name
            req(not os.path.lexists(target),"hand asset path overlaps original source")
            nd.emit(target,data);target.chmod(0o444)
            rel=target.relative_to(root).as_posix()
            expected[rel]={"bytes":len(data),"sha256":sha(data)};staged[name]=expected[rel]
            nd.emit(proof/"candidate-hand-assets"/name,data)
        # Exact prior Rust dependency metadata only; no vendor/source extraction.
        with zipfile.ZipFile(io.BytesIO(nd.raw(a.reader_artifact,1487847,"3e9731bae0fa9198a678926a211fb06f22dc2640e602aba150f5bde379ad961c"))) as z:
            members=z.infolist();names={x.filename:x for x in members}
            req(len(members)==len(names)==152,"different prior exact bounded reader archive")
            for member,name,size,digest in (
                ("PUBLIC-Cargo.toml","Cargo.toml",358,"81c3c5e5d481fbf3224528618001ea7d66e1bb8980b278ea5ea237c8e93cccd6"),
                ("ACTUAL-COMBINED-Cargo.lock","Cargo.lock",7155,"c157be8a712c1d6a6639b0fec225bd488c613110e2271c8cb2ddab4639dccbec"),
            ):
                zi=names[member];req(not zi.is_dir() and not zi.flag_bits&1 and stat.S_IFMT(zi.external_attr>>16) in (0,stat.S_IFREG) and zi.file_size==size,"different prior Cargo metadata member")
                data=z.read(zi);req((len(data),sha(data))==(size,digest),"different prior Cargo metadata bytes")
                target=stage/name;req(not os.path.lexists(target),"Cargo metadata overlaps candidate hand assets")
                nd.emit(target,data);target.chmod(0o444)
                expected[target.relative_to(root).as_posix()]={"bytes":size,"sha256":digest};staged[name]=expected[target.relative_to(root).as_posix()]
                nd.emit(proof/"candidate-hand-assets"/name,data)
        # Exact intent is declarations and requested modes only; checked
        # compiler author computes current real ABI, no host ABI invention.
        intent_data=nd.raw(repo/INTENT_PATH,digest=INTENT_SHA)
        intent=stage/"intent.json";nd.emit(intent,intent_data);intent.chmod(0o444)
        expected[intent.relative_to(root).as_posix()]={"bytes":len(intent_data),"sha256":sha(intent_data)}
    finally:
        stage.chmod(0o500);cmd.chmod(mode)
    req(all(expected[k]==v for k,v in previous.items()) and len(expected)==len(previous)+len(ASSET_SOURCES)+3
        and nd.census(root)==expected,"different original source and candidate asset inventory")
    check_source()
    nd.emit_json(proof/"EXACT-ORIGINAL-HAND-ASSETS.json",{"original_source":prior["source_census"],"added_candidate_inputs":staged,
        "intent_sha256":INTENT_SHA,"native_execution":False,"runtime_grant":False})

    PHASE="reuse_exact_actual_checked_archived_owned_cut_manifest"
    # Exact previous actual author success is retained as evidence only.
    # The new actual compiler independently checks the manifest/source ABI
    # and reaches/refuses the new material executable contract. Never replay
    # the old author, original native reader, or old compiler binary.
    prior_pins={
    "EXACT-ORIGINAL-HAND-ASSETS.json": [
        927433,
        "f67a758a1b1cf7959086c82f84cea1978c3af41d26fbeb0af8632b75cb133480"
    ],
    "RETAINED-SOURCE-REJOIN.json": [
        1539,
        "29912ee68a29981ef69b3b796ccfaae8b43c520a3d8749877a89d250a642bb47"
    ],
    "RESULT.json": [
        1278,
        "cb92550e0bb87f32e91fb4b82d7c82467e6947b01e2d7587a2a6fc3d058a83a6"
    ],
    "actual-v11-author-report.json": [
        47458,
        "11f47ae5c2e662a2702a02a73450ba5c84787642f86f1d7eacf2e69a957508f3"
    ],
    "actual-v11-manifest.json": [
        15121,
        "8a42bf8f6b0f618e31ce8d55f83a2aa4ed0ed7236080c8c46e3d2a11df7ffecb"
    ],
    "author.request.json": [
        2282,
        "2f4977274aac89e03dc475aafba9f002c46e846dbfb57ea35c5e7fc56a9849b6"
    ],
    "author.status.json": [
        219,
        "274a986f10e59f76e3e65a85a360778e32f41759ca540c8d12090c84abe75b7d"
    ],
    "author.stderr": [
        0,
        "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
    ],
    "author.stdout": [
        54,
        "5daf5fe6a7ef9c94e30e6f0e052fe6ca52cf4f927f08aa426e1d32a137edd90f"
    ],
    "translation.request.json": [
        2016,
        "cc925b6cd91defc3ce67bd4d8476f6346b83ac2c898ad466d8902337d4a9acf4"
    ],
    "translation.status.json": [
        218,
        "cbdec370f36793f03902d1ddaaf62e8e706aca64ce1339a02900fbdf374ce8ea"
    ],
    "translation.stderr": [
        57619,
        "0b67f71894587270e6f9e2c15f3c32d4ab3c8edff807c9983494d5f644a770da"
    ],
    "translation.stdout": [
        0,
        "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
    ],
    "ACTUAL-V11-BOUNDARY-REFUSAL.json": [
        70594,
        "f44d2ef899de5b2ddf00fabd8828e78672c8820658b85a2d5076e4b8bd2cc97a"
    ]
}
    # Latest exact graph attempt embeds all fourteen first-author raw
    # members. Authenticate that whole archive once, then retain both
    # generations of actual source evidence without executing either.
    graph_pins={
        "actual-v11-selected-diagnostics.json":(33489442,"9c762a690e2aac15116c74a3adc1fa8d6deff107b77ba1e15f1648d2971e0723"),
        "ACTUAL-V11-BOUNDARY-REFUSAL.json":(103131,"da04cc1c2ccdcf5ef6d3744523b43dfa4b768184c404faf3ecd7f4e3307d9cfa"),
        "translation.status.json":(219,"99cfbaa20488f9e107b13761fd30d840a43b4e20ad99898d7d6bb0e322dd1a74"),
        "translation.stderr":(80428,"19a6556bf640c0cce6948de0b5eea2bda92428395208dd39aaf20e27b83b2955"),
        "translation.stdout":(74134,"c447384b4b7df4e8e39734e79e465c3e1bfbc8066d82fd21782e142b97522fb9"),
        "translation.request.json":(2190,"6b10ee8e74601afc26e77d3613ff7696364ad0fd77ddd319499b3c5c531a9718"),
        "RESULT.json":(1582,"45615ab9b91a6fff907a17645317fef06c826c66734169dd72d73951bc2a7fa9"),
    }
    paired_pins={
        "actual-v11-selected-diagnostics.json":(33621553,"9f36e1d4b54676ea28e88d84cc81e02caa55e9bedbf126b61416bbd62b497629"),
        "ACTUAL-V11-BOUNDARY-REFUSAL.json":(161698,"05412bfb86803a77215d49f447e016dd219b4d416ac6af553afe4ccd80fd6667"),
        "translation.status.json":(219,"cf281832dcb2ea010084bf303c2d1c4de418f3cc53fec7253d9e0570fbe01494"),
        "translation.stderr":(124465,"1371c96e47f41dd74becf59b504339ce0c1980aa773564bbbb46899bda9f49b4"),
        "translation.stdout":(114835,"e5b693a6f057aa1a67a60b3cd4c5497bf19dd71725697b1d98bcdd1424bad057"),
        "translation.request.json":(2198,"4713cfdb64bba67dc1ad662e8da690e3244de11ea7bd12472622e079008bd4c1"),
        "RESULT.json":(1893,"7337f175b2b927c01540f9bfbd34934912c67c74abb47d603c4a91801834787c"),
        "EXACT-V12-STARTUP-SUPPLEMENT.json":(1172,"8e4501b64e111ed2ad196f4c2d051783becfa73ede1e1547805fe15065e43437"),
        "candidate-startup-assets/startup-adapters.json":(5859,"34615d4c897f5a46a21672034bae2daad77b8adf19d514aef1c20965c976d5e2"),
        "candidate-startup-assets/startup-bmi-pair.rs":(2290,STARTUP_HAND_SHA)
    }
    four_pins={
        "actual-v11-selected-diagnostics.json":(33839695,"0ffa15e53e06cfbb302471f4a108a377086ff5ce631fffb9f9b002c0c3b89e09"),
        "ACTUAL-V11-BOUNDARY-REFUSAL.json":(271716,"a1c91af4727ebc8dbad2189b5f680a04cf53baf4295554fa220c305e4e6a16c8"),
        "translation.status.json":(219,"597ac1fb0492b689773dd632743275844f5f693b5671eb64982ac6a8d584328e"),
        "translation.stderr":(197179,"e6ae5cfc4c3374df015823ec311d08a9fd378fad650021966a0a4fd659e82114"),
        "translation.stdout":(181771,"508614d5dc51f7598f4001564cca9b3996170dbbca70fc6e9d1acad4e7db46be"),
        "translation.request.json":(2198,"4713cfdb64bba67dc1ad662e8da690e3244de11ea7bd12472622e079008bd4c1"),
        "RESULT.json":(1894,"46222eae5623a91f3383efd354cc9d6139192c24bd8dc5eb808ab48f5703dd42"),
        "EXACT-V12-STARTUP-SUPPLEMENT.json":(1628,"8547f1cd3ca864a57eac6fa8cf50043a0a5af6686dfdfb948bc654291a8b4bb4"),
        "candidate-startup-assets/startup-adapters.json":(11255,"af2b86558cee0c2bb15ce7d2a487eaeb82032b28c0680302ad2ebe78ce32a9aa"),
        "candidate-startup-assets/startup-bmi-pair.rs":(2290,"b068c3edd5e1a7ef87f92b928892b2128861847f4cf9e4a7c876badc92d1e823"),
        "candidate-startup-assets/startup-lz4-capabilities.rs":(4143,"26493153056d5f9069561f17488c8947a6cfe39c845ebd639a31807c7577bbac"),
    }
    v13_pins={
        "actual-v11-selected-diagnostics.json":(33887299,"0c621d29d3b62455d434533eba6e0d772b21b8e1a45fc2d0ed94b1171b1bff52"),
        "translation.status.json":(219,"2987b89dd22a21bead33d39031f52b6c7172d3da966224bc7ae10f689645a674"),
        "translation.stderr":(213047,"e69b1091adc41430f4e2d39e712a5e2254f4850223bbf0731438362ef108a693"),
        "translation.stdout":(196461,"c43c647af673b0e2ce279bdbb4ec0430b3e0d81b347651348dce306ed0e637c8"),
        "translation.request.json":(2203,"242e29c27969d625a56a3016c1b23dbcef5252b5c582fe5067c0474a1e146e31"),
        "STOP.json":(181,"71b98c15e7e3c2a9d8a91467c9aa9c366d26f76c1169941f2281a6e0f6e46210"),
        "EXACT-V12-STARTUP-SUPPLEMENT.json":(1940,"779e92c4d346b60d3759f2485b40c991152dc025715c4c642cb03a2629594e3c"),
        "candidate-startup-assets/startup-adapters.json":(11255,"af2b86558cee0c2bb15ce7d2a487eaeb82032b28c0680302ad2ebe78ce32a9aa"),
        "candidate-startup-assets/startup-bmi-pair.rs":(2290,"b068c3edd5e1a7ef87f92b928892b2128861847f4cf9e4a7c876badc92d1e823"),
        "candidate-startup-assets/startup-lz4-capabilities.rs":(4143,"26493153056d5f9069561f17488c8947a6cfe39c845ebd639a31807c7577bbac"),
        "candidate-startup-assets/startup-registrations.json":(3452,"da9c5f7ba4fac5d3879c464898a7820cd8aa944a89bc84f0a177ac57c76b57b3"),
        "compiler-build.request.json":(1655,"aa252e3be24ecff45f2a2b5c3a7b696e510845392256c9cf09c857072391fec1"),
        "compiler-build.status.json":(190,"cb233e98d61327609367ce482aebd9efa1c657721f56d86f54038563404a6895"),
        "compiler-build.stdout":(0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"),
        "compiler-build.stderr":(0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"),
    }
    dynamic_pins={
        "actual-v11-selected-diagnostics.json":(34006261,"34a74fbca5aaf9d9c84e14c2c62dbe1a9139659fad7dcc3544453a6e24e29d6b"),
        "ACTUAL-V11-BOUNDARY-REFUSAL.json":(354420,"1341d963596443126ec8bc68b281fc4340f5b9c75582f2c7b0d673863cc35383"),
        "translation.status.json":(219,"16013472511455e24c6ea6fbe14b037c8aa4025d60df5414397fb5d10e247ee5"),
        "translation.stderr":(252701,"2cc92de8961e71247781349a7138b4f90a485478131a38a36b7093d77aebb05d"),
        "translation.stdout":(232879,"10a8972dcb367663f0b62a52e98609ab5066bca601ae656e6e5660c88d2b3cce"),
        "translation.request.json":(2203,"242e29c27969d625a56a3016c1b23dbcef5252b5c582fe5067c0474a1e146e31"),
        "RESULT.json":(2212,"f02b596631d1262d7fbf125c3fe96053f68807ec451d039c2f963cda389be947"),
        "EXACT-V12-STARTUP-SUPPLEMENT.json":(1940,"779e92c4d346b60d3759f2485b40c991152dc025715c4c642cb03a2629594e3c"),
        "candidate-startup-assets/startup-adapters.json":(11255,"af2b86558cee0c2bb15ce7d2a487eaeb82032b28c0680302ad2ebe78ce32a9aa"),
        "candidate-startup-assets/startup-bmi-pair.rs":(2290,"b068c3edd5e1a7ef87f92b928892b2128861847f4cf9e4a7c876badc92d1e823"),
        "candidate-startup-assets/startup-lz4-capabilities.rs":(4143,"26493153056d5f9069561f17488c8947a6cfe39c845ebd639a31807c7577bbac"),
        "candidate-startup-assets/startup-registrations.json":(3452,"da9c5f7ba4fac5d3879c464898a7820cd8aa944a89bc84f0a177ac57c76b57b3"),
    }
    compile_stop_pins={
        "EXACT-COMPILE-ONLY-LIBRARY-INPUT.json":(2033,"f70707c1d406121e7b7e39f09457421dc548e3a08d958c9c81e675ec77d77050"),
        "candidate-library-assets/Cargo.library.toml":(315,"9623497bc846da1b210925a985c812d76ff01dacf92a2b5750889652d5410e2d"),
        "candidate-library-assets/library-adapters.json":(3819,"f8c90c3d76c2c91a54883c245f549c1285aba2baf1dc3c1a1c22fa7562aefc23"),
        "compiler-build.request.json":(1655,"aa252e3be24ecff45f2a2b5c3a7b696e510845392256c9cf09c857072391fec1"),
        "compiler-build.status.json":(190,"042ddf351520955a527bc8b5f19977d1bb3e6ab709f4e65f37d92b65dd939a56"),
        "compiler-build.stderr":(130,"130c2922874715ce1c46850d6a2b0bca0cc0bf953bca601eee684f8b0437dd80"),
        "compiler-build.stdout":(0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"),
        "STOP.json":(154,"d54a65dcd0e880b49b5ae7b8e4a1bee37edeb066070808745919d89c5add2a1a"),
    }
    emission_refusal_pins={
        "ACTUAL-COMPILE-ONLY-LIBRARY-REFUSAL.json":(220665,"e43422d748d8defc220a63a6844d38adf44065205b6e7972151f01ce1e20850b"),
        "ACTUAL-COMPILE-ONLY-LIBRARY-REFUSAL-DETAIL-RAW.json":(202594,"5caf9c0b03aa2874caf9e5233f7219d25eb9b8cd722369e574b1a2c5fbbacad2"),
        "RESULT.json":(1748,"ba2df8cae6104a03ce69f77f18898152065f32753e5a63b1fd4ad3a0771ae255"),
        "translation.request.json":(2032,"e8a0f2f9ba5583c514147a66ee46ecc9815289c74b2c3fd31c8980b204ccb7e2"),
        "translation.status.json":(219,"c3e1456e9945d6f98eec1f48a2bed0baaa58663f6aa21614d249ed149dd8d7d0"),
        "translation.stderr":(220644,"c33089e34ffdb1431feecea1807fd74dd8fc5fd879cc8e4997eede4844d0f27e"),
        "translation.stdout":(0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"),
        "EXACT-COMPILE-ONLY-LIBRARY-INPUT.json":(2033,"f70707c1d406121e7b7e39f09457421dc548e3a08d958c9c81e675ec77d77050"),
        "candidate-library-assets/Cargo.library.toml":(315,"9623497bc846da1b210925a985c812d76ff01dacf92a2b5750889652d5410e2d"),
        "candidate-library-assets/library-adapters.json":(3819,"f8c90c3d76c2c91a54883c245f549c1285aba2baf1dc3c1a1c22fa7562aefc23"),
        "compiler-build.request.json":(1655,"aa252e3be24ecff45f2a2b5c3a7b696e510845392256c9cf09c857072391fec1"),
        "compiler-build.status.json":(190,"cb233e98d61327609367ce482aebd9efa1c657721f56d86f54038563404a6895"),
        "compiler-build.stderr":(0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"),
        "compiler-build.stdout":(0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"),
    }
    # Retain the actual prior measured host-only STOP: normal physical
    # source/metadata raw() stays 128 MiB, while this one exact known
    # original prior archive is 147,956,515 bytes and has its own pin.
    with zipfile.ZipFile(io.BytesIO(nd.raw(a.prior_archive_bound_stop,911030,"1e28bdc4f4aed195ec1c4ff580f9d94e3bb7f0af277df1dbb559fd83752ef6c8"))) as z:
        rows=z.infolist();members={x.filename:x for x in rows}
        req(len(rows)==len(members)==28,"different exact previous actual archive-bound STOP raw roster")
        stop_roster={}
        for name,row in members.items():
            req(name and not name.startswith("/") and ".." not in Path(name).parts and not row.is_dir()
                and not row.flag_bits&1 and stat.S_IFMT(row.external_attr>>16) in (0,stat.S_IFREG),"different exact previous archive-bound STOP regular raw member")
            data=z.read(row);req(len(data)==row.file_size,"different previous archive-bound STOP member length")
            stop_roster[name]={"bytes":len(data),"sha256":sha(data)}
        req(sha("".join(f"{n} {p['bytes']} {p['sha256']}\n" for n,p in sorted(stop_roster.items())).encode("utf-8"))=="8def70b46e52f9e5f1e17bf7317563e399a7ee8852a164ac038c4494c1233668"
            and "STOP.json" in members and "RESULT.json" not in members and "translation.status.json" not in members,
            "different exact previous pretranslation archive-bound STOP raw roster")
        stop_data=z.read(members["STOP.json"])
        req((len(stop_data),sha(stop_data))==(151,"f266ab6836f82fe09715461abd6642b0fe0231142888491f869b15c35b59c516")
            and nd.object_json(stop_data)=={"phase":"reuse_exact_actual_checked_archived_owned_cut_manifest","reason":"physical source/metadata bound","translation_launched":False},
            "different actual previous pretranslation bound refusal")
        nd.emit(proof/"retained-prior-archive-bound-STOP.json",stop_data)
        nd.emit_json(proof/"RETAINED-PRIOR-ARCHIVE-BOUND-STOP-MEMBER-PINS.json",stop_roster)
    pinned_archive=a.prior_attempt
    req(pinned_archive.is_absolute() and pinned_archive.resolve(strict=True)==pinned_archive
        and stat.S_ISREG(pinned_archive.lstat().st_mode),"different exact known prior caller archive canonical regular file")
    before=pinned_archive.stat()
    req(before.st_size==147956515,"different exact known large prior current source archive size")
    with pinned_archive.open("rb") as f:
        prior_combined_zip=f.read(147956516)
    after=pinned_archive.stat()
    req(len(prior_combined_zip)==147956515 and sha(prior_combined_zip)=="aaaf0b619e1d7e0a84c6a752a74a27dc48b0ba6086054cc20547551b9bbf11f3"
        and (before.st_dev,before.st_ino,before.st_size,before.st_mtime_ns)==(after.st_dev,after.st_ino,after.st_size,after.st_mtime_ns)
        and pinned_archive.resolve(strict=True)==pinned_archive,
        "different exact known large prior current archive raw bytes/physical identity")
    with zipfile.ZipFile(io.BytesIO(prior_combined_zip)) as z:
        rows=z.infolist();all_members={x.filename:x for x in rows}
        req(len(rows)==len(all_members)==3745,"different exact previous actual combined source/IR archive")
        roster={}
        for name,zi in all_members.items():
            req(name and not name.startswith("/") and ".." not in Path(name).parts and not zi.is_dir()
                and not zi.flag_bits&1 and stat.S_IFMT(zi.external_attr>>16) in (0,stat.S_IFREG),
                "different complete prior actual source/IR raw member")
            data=z.read(zi);req(len(data)==zi.file_size,"different complete prior raw member size")
            roster[name]={"bytes":len(data),"sha256":sha(data)}
        roster_digest=sha("".join(f"{name} {row['bytes']} {row['sha256']}\n" for name,row in sorted(roster.items())).encode("utf-8"))
        req(roster_digest=="3f254c51e5fa65a5b03ed570ad2ba7e94d27f3bd2b56cfc30e0d0e7d4c948796",
            "different independent exact previous current caller regeneration 3745-member raw roster")
        nd.emit_json(proof/"RETAINED-PREVIOUS-COMBINED-RAW-MEMBER-PINS.json",roster)
        lookup=all_members
        prefix="retained-actual-private-library/"
        library_lookup={n[len(prefix):]:x for n,x in all_members.items() if n.startswith(prefix)}
        req("translation.status.json" in library_lookup and len(library_lookup)==58
            and sum(n.startswith("generated-library/") for n in library_lookup)==52,
            "different prior independently qualified exact private library emission/source census")
        def retained_member(zi,pin):
            req(not zi.is_dir() and not zi.flag_bits&1 and stat.S_IFMT(zi.external_attr>>16) in (0,stat.S_IFREG)
                and zi.file_size==pin[0],"different exact prior retained member")
            data=z.read(zi);req((len(data),sha(data))==pin,"different exact prior retained member bytes");return data
        kept=proof/"retained-actual-private-library"
        for name,pin in (("RESULT.json",(2906,"6ec0c1f71571b5883b18089f021d5fe72d64d9915108477ecda45ec961b8a020")),
            ("GENERATED-LIBRARY-PHYSICAL-CENSUS.json",(7062,"c4b80ac88847f7d9cdace32e1bb11139c1dca0136273d5476cf6cf76387d279c")),
            ("RETAINED-EMISSION-ARCHIVE-MEMBER-PINS.json",(31488,"c61f7d67b9fbe1948d58d13e154f2c2dd29f99aacacd957a46c4675d1a425919"))):
            nd.emit(kept/name,retained_member(library_lookup[name],pin))
        verified=nd.object_json(nd.raw(kept/"RESULT.json"))
        actual_census=nd.object_json(nd.raw(kept/"GENERATED-LIBRARY-PHYSICAL-CENSUS.json"))
        req(verified["status"]=="LIBRARY_EMITTED" and verified["actual_original_library_reemitted"] is False
            and verified["actual_compiler_rebuilt"] is False and verified["native_reexecution"] is False
            and verified["manifest_author_reexecution"] is False and verified["runnable_entrypoint"] is False
            and verified["source_startup_execution_authority"] is False and verified["generated_source_files"]==52
            and len(actual_census)==52 and sum(n.endswith(".rs") for n in actual_census)==46,
            "different independently qualified actual previous private library emission")
        req(set(n[len("generated-library/"):] for n in library_lookup if n.startswith("generated-library/"))==set(actual_census),
            "different exact prior physical crate file set")
        for name,pin in sorted(actual_census.items()):
            req(name and not name.startswith("/") and ".." not in Path(name).parts,"different prior actual physical source path")
            nd.emit(kept/"generated-library"/name,retained_member(library_lookup["generated-library/"+name],(pin["bytes"],pin["sha256"])))
        req(nd.census(kept/"generated-library")==actual_census,
            "different exact prior preserved actual private library source bytes")
        prior_library_receipt=nd.object_json(nd.raw(kept/"generated-library/go2rust-archived-owned-library.json"))
        req(prior_library_receipt["schema"]=="go2rust-archived-owned-library/receipt-v1"
            and prior_library_receipt["runnable"] is False and prior_library_receipt["startup_authority"] is False
            and len(prior_library_receipt["binding"]["generated"])==8 and len(prior_library_receipt["wrappers"])==13,
            "different exact actual prior private library checked source/hand ownership")
        for name,pin in (("translation.status.json",(219,"a5342441d87c71efe3fec162a607996d109a58b163d9b9437ceb7c56f8157597")),
            ("translation.stdout",(143,"41c4cb35e4081ea44aa0775044e15993f07bdc82c94ca9e46b874a1cb5c8a544")),
            ("translation.stderr",(0,sha(b"")))):
            nd.emit(kept/name,retained_member(library_lookup[name],pin))
        req(nd.object_json(nd.raw(kept/"translation.status.json"))["exit"]==0,"different previous actual successful library emission")
        prior_combined=proof/"retained-previous-combined-candidate"
        for name,pin in (
            ("ACTUAL-COMBINED-CANDIDATE-DETAIL-RAW.json",(2978791,"404ceb4b580a8cc690ba886dffbbb01d17f1bf638054b53b0638c9dfac7d16d6")),
            ("ACTUAL-COMBINED-CANDIDATE-OBSERVATION.json",(3742333,"04b371cdca46da12eac9d0d13f86cabd37a3a17c7f18701a8abdd1fd5f8108f8")),
            ("ACTUAL-COMBINED-CANDIDATE-REFUSAL.json",(3198747,"71df1ddecc74457db83c6d7a6e4f96de4880e3ca813a7b6d077792a4ab5e3ebe")),
            ("EXACT-COMBINED-CANDIDATE-INPUT.json",(1592,"4e7e280a205f01008e64da493f6e406002bdfef93212fdd78ceaa4533c6df639")),
            ("RESULT.json",(1908,"0b08237e3d07c202cda0abd5f5e943853a9263dd2f5bc65a3ff17d59421e4d2b")),
            ("compiler-build.request.json",(1655,"aa252e3be24ecff45f2a2b5c3a7b696e510845392256c9cf09c857072391fec1")),
            ("compiler-build.status.json",(190,"cb233e98d61327609367ce482aebd9efa1c657721f56d86f54038563404a6895")),
            ("compiler-build.stderr",(0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855")),
            ("compiler-build.stdout",(0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855")),
            ("translation.request.json",(2031,"efb6061ba4b8a8c05c9e2988de208ccd9fe142588b753f3c2b96e1a54e5fb6ee")),
            ("translation.status.json",(220,"c5a8d4dc2bf5d8f0c7d094d5b2dad71444197039fc58c736db53fac3221490e2")),
            ("translation.stderr",(3198726,"36ee16e44b5927bed16943ec2c7e4db8e40f32dfb0d41e5d2f13101f1189a7b7")),
            ("translation.stdout",(0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855")),
        ):
            nd.emit(prior_combined/name,retained_member(lookup["retained-previous-combined-candidate/"+name],pin))
        nd.emit(prior_combined/"combined-adapters.json",retained_member(lookup["retained-previous-combined-candidate/combined-adapters.json"],(468,COMBINED_MANIFEST_SHA)))
        prev_combined_result=nd.object_json(nd.raw(prior_combined/"RESULT.json"))
        prev_combined_status=nd.object_json(nd.raw(prior_combined/"translation.status.json"))
        prev_combined_outer=nd.object_json(nd.raw(prior_combined/"translation.stderr"))
        prev_combined_raw=nd.raw(prior_combined/"ACTUAL-COMBINED-CANDIDATE-DETAIL-RAW.json")
        req(prev_combined_result["status"]=="ACTUAL_COMBINED_CANDIDATE_REFUSED_NO_EMISSION"
            and prev_combined_result["native_reexecution"] is False and prev_combined_result["rust_emitted"] is False
            and prev_combined_status["exit"]==2 and prev_combined_status["stderr_sha256"]==sha(nd.raw(prior_combined/"translation.stderr"))
            and prev_combined_status["stdout_sha256"]==sha(nd.raw(prior_combined/"translation.stdout"))
            and prev_combined_outer==nd.object_json(nd.raw(prior_combined/"ACTUAL-COMBINED-CANDIDATE-REFUSAL.json"))
            and prev_combined_outer["code"]=="typed-ir-owned-combined" and prev_combined_outer["detail"].encode("utf-8")==prev_combined_raw,
            "different exact previous actual combined refusal status and raw detail")
        prev_detail=nd.object_json(prev_combined_raw)
        previous_combined=prev_detail["source_observation"]["combined_candidate"]
        req(prev_detail["schema"]=="go2rust-archived-owned-combined-refusal/v1"
            and prev_detail["stage"]=="combined_graph_source_ir_candidate" and prev_detail["emission"]=="refused_no_runnable_or_library_output"
            and previous_combined==nd.object_json(nd.raw(prior_combined/"ACTUAL-COMBINED-CANDIDATE-OBSERVATION.json"))
            and previous_combined["status"]=="refused"
            and previous_combined["actual_combined_graph"]["status"]=="complete_combined_source_graph_observation_not_execution"
            and previous_combined["actual_combined_graph"]["expanded_instances"]==32
            and previous_combined["actual_combined_graph"]["selected_original_startup_roots"]==6
            and previous_combined["actual_combined_graph"]["startup_adapter_observations_complete"] is True
            and previous_combined["actual_combined_dynamic_ir"]["status"]=="actual_provisional_dynamic_combined_cfg_bound_not_executable"
            and previous_combined["actual_combined_dynamic_ir"]["ir"]["blocks"]==89
            and previous_combined["actual_combined_dynamic_ir"]["ir"]["operations"]==1088
            and previous_combined["refusals"]==["unproved actual combined synthetic initializer resource IR separation: actual synthetic initializer operation type"]*6,
            "different exact measured six sibling synthetic initializer separation frontier")
        prior_material=proof/"retained-previous-combined-M2-candidate"
        for name,pin in (
            ("ACTUAL-COMBINED-CANDIDATE-DETAIL-RAW.json",(2987889,"5de7f354a14facf608a0bbe4e6a1211a915aa97b6b15e46bae947d312bded17c")),
            ("ACTUAL-COMBINED-CANDIDATE-OBSERVATION.json",(3758978,"855e3b7adba12f5685a3cb055b1083e960044fd69101b7db75492f2706385aa1")),
            ("ACTUAL-COMBINED-CANDIDATE-REFUSAL.json",(3208941,"1ab435ad8ef62497dca23f72e4fab8c85088f8695cf5fe918b5b14c6eea4edb4")),
            ("EXACT-COMBINED-CANDIDATE-INPUT.json",(1907,"ed52e0f78ea30b04e377db6c28bd3170bfd5254f4d330527a4c07a9ee65009ed")),
            ("RESULT.json",(2223,"bd3a1dfe7e8aa86753986e32a0852e6341353a79a7078fa4e7d67c9eb118c4d0")),
            ("RETAINED-PREVIOUS-COMBINED-RAW-MEMBER-PINS.json",(47126,"4029625a4a67a41b7b817dfc403dad3e17669235a687c57007dae2d91a61ddce")),
            ("candidate-combined-assets/combined-adapters.json",(468,"e9d5907c9697b7bb61418bfd2712f9993eb3b6d193ed3de52e83fc415f7fd14c")),
            ("compiler-build.request.json",(1655,"aa252e3be24ecff45f2a2b5c3a7b696e510845392256c9cf09c857072391fec1")),
            ("compiler-build.status.json",(190,"cb233e98d61327609367ce482aebd9efa1c657721f56d86f54038563404a6895")),
            ("compiler-build.stderr",(0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855")),
            ("compiler-build.stdout",(0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855")),
            ("translation.request.json",(2031,"efb6061ba4b8a8c05c9e2988de208ccd9fe142588b753f3c2b96e1a54e5fb6ee")),
            ("translation.status.json",(220,"a208867f887f6f1cfc018cea84f517ca8c6671faeed5e892498d000a72b42329")),
            ("translation.stderr",(3208920,"7446f1ce2031e8c2c4114d9f57cccb69047d2789493044c65283bdfc939097c8")),
            ("translation.stdout",(0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855")),
        ):
            nd.emit(prior_material/name,retained_member(lookup["retained-previous-combined-M2-candidate/"+name],pin))
        m2_result=nd.object_json(nd.raw(prior_material/"RESULT.json"))
        m2_status=nd.object_json(nd.raw(prior_material/"translation.status.json"))
        m2_outer=nd.object_json(nd.raw(prior_material/"translation.stderr"))
        m2_detail_bytes=nd.raw(prior_material/"ACTUAL-COMBINED-CANDIDATE-DETAIL-RAW.json")
        req(m2_result["status"]=="ACTUAL_COMBINED_CANDIDATE_REFUSED_NO_EMISSION" and m2_result["native_reexecution"] is False
            and m2_result["rust_emitted"] is False and m2_status["exit"]==2
            and m2_status["stderr_sha256"]==sha(nd.raw(prior_material/"translation.stderr"))
            and m2_status["stdout_sha256"]==sha(nd.raw(prior_material/"translation.stdout"))
            and m2_outer==nd.object_json(nd.raw(prior_material/"ACTUAL-COMBINED-CANDIDATE-REFUSAL.json"))
            and m2_outer["code"]=="typed-ir-owned-combined" and m2_outer["detail"].encode("utf-8")==m2_detail_bytes,
            "different exact actual prior M2 combined source/IR diagnostic bytes")
        m2_detail=nd.object_json(m2_detail_bytes)
        m2=m2_detail["source_observation"]["combined_candidate"]
        req(m2_detail["schema"]=="go2rust-archived-owned-combined-refusal/v1"
            and m2_detail["emission"]=="refused_no_runnable_or_library_output"
            and m2==nd.object_json(nd.raw(prior_material/"ACTUAL-COMBINED-CANDIDATE-OBSERVATION.json"))
            and m2["status"]=="refused" and m2["actual_combined_graph"]["expanded_instances"]==32
            and m2["actual_combined_graph"]["status"]=="complete_combined_source_graph_observation_not_execution"
            and m2["actual_combined_dynamic_ir"]["ir"]["blocks"]==89 and m2["actual_combined_dynamic_ir"]["ir"]["operations"]==1088
            and m2["actual_combined_byte_input_ir"]["status"]=="checked_combined_byte_input_ir_only"
            and len(m2["actual_combined_byte_input_ir"]["sites"])==9 and len(m2["actual_combined_byte_input_ir"]["forwarded_caller_sites"])==4
            and len(m2["actual_combined_observed_bytes_ir"])==1 and len(m2["actual_combined_observed_bytes_ir"][0]["sites"])==3
            and m2["actual_combined_readonly_consumer_ir"][0]["status"]=="checked_combined_readonly_consumer_ir_only"
            and len(m2["actual_combined_single_view_ir"])==2
            and all(x["policy"]=="combined-source-and-ir-nil-copy-checked-observer-no-execution" and x["outside_discharged"]==0
                and x["copy_append_site"] and x["copy_view_site"] for x in m2["actual_combined_single_view_ir"])
            and sorted(x["outside_combined_unentered"] for x in m2["actual_combined_single_view_ir"])==[1,2]
            and m2["refusals"]==["unproved actual disposable entry handle IR: nonlocal or aggregate handle place"],
            "different exact previous actual combined M2 proof improvements and sole handle place refusal")
        previous_actual_material=proof/"retained-previous-actual-material"
        for name,pin in (
            ("ACTUAL-COMBINED-CANDIDATE-DETAIL-RAW.json",(4496557,"5c5a56f7c2c36d4ee4c6555d6bcb565775bc1619542349c5ca07ab21b71adcb1")),
            ("ACTUAL-COMBINED-CANDIDATE-OBSERVATION.json",(5896494,"e9f68bf55510ccc5d1172660c8a166c95a8a7079281afae07fd74f3c84728520")),
            ("ACTUAL-COMBINED-CANDIDATE-REFUSAL.json",(4827032,"3a67f0a6e4eeeec4e6d38aa7c7c9793d38d80257dc492ae5a89bf4e57228c54c")),
            ("EXACT-MATERIAL-STARTUP-CANDIDATE-INPUT.json",(1120,"0fe0ba192e471a18735dbfe9f94d806060dd129146af761c5bbbf2902f9930b8")),
            ("RESULT.json",(2563,"b182298788c978d1d7bd82357c9b270ab74d34e3f55c761c9f7a14f052c8e119")),
            ("compiler-build.request.json",(1655,"aa252e3be24ecff45f2a2b5c3a7b696e510845392256c9cf09c857072391fec1")),
            ("compiler-build.status.json",(190,"cb233e98d61327609367ce482aebd9efa1c657721f56d86f54038563404a6895")),
            ("compiler-build.stderr",(0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855")),
            ("compiler-build.stdout",(0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855")),
            ("translation.request.json",(2039,"3fcee4cdf1a1bcb5ce5e53b30b371e784e4585fe54e7222009eecb3ce0a5e5cc")),
            ("translation.status.json",(220,"57ac9d63efa48c645ec5a5ade751c1b817732b8feca7865691c9bdd6d0729c84")),
            ("translation.stderr",(4827011,"c37607d72c35409df1ab28a071274cee3f91abc78c0ad54581736d9ff7d63b39")),
            ("translation.stdout",(0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855")),
            ("RETAINED-PREVIOUS-COMBINED-RAW-MEMBER-PINS.json",(49754,"d2a5e152293ce7ecfc4c0b16b4f7823b541760be59c77a3b4aff9d840510e4b2")),
            ("candidate-material-assets/material-startup-adapters.json",(654,"7e2961094c3843be69a97a6d3d498ae587025cfa8df029046eba6f962296c24a")),
            ("candidate-material-assets/opaque-stock-source-snapshot.json",(1287008,"4c54a81fcee0541bd7c3370e18612f46bad9f4fc711890f193bb06208d9a000b")),
        ):
            nd.emit(previous_actual_material/name,retained_member(lookup["retained-previous-actual-material/"+name],pin))
        actual_material_result=nd.object_json(nd.raw(previous_actual_material/"RESULT.json"))
        actual_material_status=nd.object_json(nd.raw(previous_actual_material/"translation.status.json"))
        actual_material_out=nd.raw(previous_actual_material/"translation.stdout")
        actual_material_err=nd.raw(previous_actual_material/"translation.stderr")
        actual_material_outer=nd.object_json(actual_material_err)
        actual_material_detail_raw=nd.raw(previous_actual_material/"ACTUAL-COMBINED-CANDIDATE-DETAIL-RAW.json")
        actual_material_detail=nd.object_json(actual_material_detail_raw)
        actual_material=actual_material_detail["source_observation"]["combined_candidate"]
        req(actual_material_result["status"]=="ACTUAL_MATERIAL_STARTUP_CANDIDATE_REFUSED_NO_EMISSION"
            and actual_material_result["native_reexecution"] is False and actual_material_result["manifest_author_reexecution"] is False
            and actual_material_result["prior_library_reemission"] is False and actual_material_result["prior_graph_reexecution"] is False
            and actual_material_result["rust_emitted"] is False and actual_material_status["exit"]==2
            and actual_material_status["stderr_sha256"]==sha(actual_material_err)
            and actual_material_status["stdout_sha256"]==sha(actual_material_out) and not actual_material_out
            and actual_material_outer==nd.object_json(nd.raw(previous_actual_material/"ACTUAL-COMBINED-CANDIDATE-REFUSAL.json"))
            and actual_material_outer["code"]=="typed-ir-owned-combined"
            and actual_material_outer["detail"].encode("utf-8")==actual_material_detail_raw
            and actual_material_detail["schema"]=="go2rust-archived-owned-combined-refusal/v1"
            and actual_material_detail["emission"]=="refused_no_runnable_or_library_output"
            and actual_material==nd.object_json(nd.raw(previous_actual_material/"ACTUAL-COMBINED-CANDIDATE-OBSERVATION.json"))
            and actual_material["schema"]=="go2rust-archived-owned-material-startup-observation/v1"
            and actual_material["status"]=="refused"
            and actual_material["actual_combined_graph"]["expanded_instances"]==61
            and actual_material["actual_combined_graph"]["status"]=="complete_combined_source_graph_observation_not_execution"
            and actual_material["actual_combined_dynamic_ir"]["ir"]["blocks"]==118
            and actual_material["actual_combined_dynamic_ir"]["ir"]["operations"]==3290
            and actual_material["refusals"]==["unproved actual combined generated child receiver go.method/v1:treedb.dev/internal/tree#Iterator.Value: unique same actual direct generated child view/copy site"],
            "different exact previous material actual measured whole-source/combined IR frontier")
        latest_material_dir=proof/"retained-complete-actual-material"
        for name,pin in (
            ("ACTUAL-COMBINED-CANDIDATE-DETAIL-RAW.json",(4503608,"df6773884ca2f8496d6724900164dc421e1fee1ccee18c7923e2f2809fa11994")),
            ("ACTUAL-COMBINED-CANDIDATE-OBSERVATION.json",(5906619,"4ed101f73ba45a6b15f2f4a1e82048edee69ead0ebc11fd36f5fe7ad0d029336")),
            ("ACTUAL-COMBINED-CANDIDATE-REFUSAL.json",(4834703,"ec9f89c7dba050e5f513c397c83c5b2fb1d09d8ab3b8fec67d24683885b923dd")),
            ("EXACT-MATERIAL-STARTUP-CANDIDATE-INPUT.json",(1427,"e8d1e93a9191c5b62560f9bdad376e79a5f9bd0e5973e6121c56d520b0011587")),
            ("RESULT.json",(2870,"d053f8eee04fc18d4b72e6f6fad95b4a48b9d1fa05abf89464dfa30fb20e234e")),
            ("compiler-build.request.json",(1655,"aa252e3be24ecff45f2a2b5c3a7b696e510845392256c9cf09c857072391fec1")),
            ("compiler-build.status.json",(190,"cb233e98d61327609367ce482aebd9efa1c657721f56d86f54038563404a6895")),
            ("compiler-build.stderr",(0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855")),
            ("compiler-build.stdout",(0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855")),
            ("translation.request.json",(2039,"3fcee4cdf1a1bcb5ce5e53b30b371e784e4585fe54e7222009eecb3ce0a5e5cc")),
            ("translation.status.json",(220,"a946c96982b9c44f9f91d74915d91746b58530e166643901661ed1a8b74202d4")),
            ("translation.stderr",(4834682,"0d3ce6b665b83d8e3f3a3f46e110c33c9955a5e9fecd84f171d08b7c2fb90ad7")),
            ("translation.stdout",(0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855")),
            ("RETAINED-PREVIOUS-COMBINED-RAW-MEMBER-PINS.json",(52989,"dcb33d23388b60a203c895ab94cb829248d9a1472c45773c8890d3ed52646a9d")),
            ("candidate-material-assets/material-startup-adapters.json",(654,"7e2961094c3843be69a97a6d3d498ae587025cfa8df029046eba6f962296c24a")),
            ("candidate-material-assets/opaque-stock-source-snapshot.json",(1287008,"4c54a81fcee0541bd7c3370e18612f46bad9f4fc711890f193bb06208d9a000b")),
        ):
            nd.emit(latest_material_dir/name,retained_member(lookup["retained-complete-actual-material/"+name],pin))
        latest_result=nd.object_json(nd.raw(latest_material_dir/"RESULT.json"))
        latest_status=nd.object_json(nd.raw(latest_material_dir/"translation.status.json"))
        latest_stdout=nd.raw(latest_material_dir/"translation.stdout")
        latest_stderr=nd.raw(latest_material_dir/"translation.stderr")
        latest_outer=nd.object_json(latest_stderr)
        latest_detail_raw=nd.raw(latest_material_dir/"ACTUAL-COMBINED-CANDIDATE-DETAIL-RAW.json")
        latest_detail=nd.object_json(latest_detail_raw)
        actual_latest_material=latest_detail["source_observation"]["combined_candidate"]
        req(latest_result["status"]=="ACTUAL_MATERIAL_STARTUP_CANDIDATE_REFUSED_NO_EMISSION"
            and latest_result["native_reexecution"] is False and latest_result["manifest_author_reexecution"] is False
            and latest_result["prior_library_reemission"] is False and latest_result["prior_graph_reexecution"] is False
            and latest_result["prior_library_rust_reexecution"] is False
            and latest_result["rust_emitted"] is False and latest_status["exit"]==2
            and latest_status["stderr_sha256"]==sha(latest_stderr) and latest_status["stdout_sha256"]==sha(latest_stdout)
            and not latest_stdout
            and latest_outer==nd.object_json(nd.raw(latest_material_dir/"ACTUAL-COMBINED-CANDIDATE-REFUSAL.json"))
            and latest_outer["code"]=="typed-ir-owned-combined" and latest_outer["detail"].encode("utf-8")==latest_detail_raw
            and latest_detail["schema"]=="go2rust-archived-owned-combined-refusal/v1"
            and latest_detail["emission"]=="refused_no_runnable_or_library_output"
            and actual_latest_material==nd.object_json(nd.raw(latest_material_dir/"ACTUAL-COMBINED-CANDIDATE-OBSERVATION.json"))
            and actual_latest_material["schema"]=="go2rust-archived-owned-material-startup-observation/v1"
            and actual_latest_material["status"]=="checked_actual_material_combined_source_ir_candidate_no_execution_or_omission_authority"
            and actual_latest_material["refusals"]==[] and actual_latest_material["combined_input_sha256"]==MATERIAL_MANIFEST_SHA
            and actual_latest_material["actual_combined_graph"]["expanded_instances"]==61
            and actual_latest_material["actual_combined_graph"]["selected_original_startup_roots"]==266
            and actual_latest_material["actual_combined_graph"]["status"]=="complete_combined_source_graph_observation_not_execution"
            and actual_latest_material["actual_combined_dynamic_ir"]["ir"]["blocks"]==118
            and actual_latest_material["actual_combined_dynamic_ir"]["ir"]["operations"]==3290,
            "different exact retained actual complete material same graph/source/IR proof")
        previous_provisional_stop=proof/"retained-provisional-compiler-stop"
        for name,pin in (
            ("STOP.json",(163,"3d82cd9ae932326d68f0d82528c46897dd41e9733fd3e187c5c6742d2fd461c6")),
            ("EXACT-PROVISIONAL-RUNNABLE-INPUT.json",(1430,"c7232179f560abe6b4a1f054b1adfef3666c796091e3cff6664f951af418c70d")),
            ("candidate-runnable-assets/startup-disposition.json",(260234,"131a73d3addca4588d89da5d4714131119bd7608d5a654b561f18005418fd34f")),
            ("candidate-runnable-assets/runnable-adapters.json",(873,"e7baaab33d1206eb673ad5519d8f2431d595c5fdf4c88d9e4f431b256b20e90f")),
            ("compiler-build.request.json",(1655,"aa252e3be24ecff45f2a2b5c3a7b696e510845392256c9cf09c857072391fec1")),
            ("compiler-build.status.json",(190,"83e76d7eed8b2bf7e6a5b26efad15922248a6c14fa617602e57edbf3d97913df")),
            ("compiler-build.stderr",(155,"42b499470468525f40dffaed331a4b2372c3886d74631a84072d6617cd3a255b")),
            ("compiler-build.stdout",(0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855")),
            ("RETAINED-PREVIOUS-COMBINED-RAW-MEMBER-PINS.json",(55860,"98662fd950fc22d43827ff9237eca46823931bce53a5cde48cbf028420ba9650")),
        ):
            nd.emit(previous_provisional_stop/name,retained_member(lookup["retained-provisional-compiler-stop/"+name],pin))
        previous_stop=nd.object_json(nd.raw(previous_provisional_stop/"STOP.json"))
        previous_status=nd.object_json(nd.raw(previous_provisional_stop/"compiler-build.status.json"))
        previous_err=nd.raw(previous_provisional_stop/"compiler-build.stderr")
        previous_out=nd.raw(previous_provisional_stop/"compiler-build.stdout")
        req(previous_stop=={"phase":"build_current_explicit_archive_owned_runnable_compiler",
            "reason":"failed actual native stage: compiler-build","translation_launched":False}
            and previous_status["exit"]==1 and previous_status["stderr_sha256"]==sha(previous_err)
            and previous_status["stdout_sha256"]==sha(previous_out) and not previous_out
            and previous_err==b"# example.invalid/go2rust/internal/compiler\ninternal/compiler/typed_ir_archived_owned_runnable_render.go:146:23: undefined: typedIROwnedArchivedActionStep\n"
            and not any("retained-provisional-compiler-stop/"+name in lookup for name in ("RESULT.json","translation.request.json","translation.status.json","translation.stdout","translation.stderr"))
            and not any(name.startswith("retained-provisional-compiler-stop/generated-runnable/") for name in lookup),
            "different exact measured prior compiler-only STOP or previous translation unexpectedly executed")
        retained_provisional_raw=nd.raw(previous_provisional_stop/"candidate-runnable-assets/startup-disposition.json")
        retained_runnable_raw=nd.raw(previous_provisional_stop/"candidate-runnable-assets/runnable-adapters.json")
        retained_input_receipt_raw=nd.raw(previous_provisional_stop/"EXACT-PROVISIONAL-RUNNABLE-INPUT.json")
        retained_input_receipt=nd.object_json(retained_input_receipt_raw)
        req(retained_input_receipt["input"]["bytes"]==len(retained_runnable_raw)
            and retained_input_receipt["input"]["sha256"]==sha(retained_runnable_raw)
            and retained_input_receipt["disposition"]["bytes"]==len(retained_provisional_raw)
            and retained_input_receipt["disposition"]["sha256"]==sha(retained_provisional_raw)
            and retained_input_receipt["actual_original_material"]==nd.record(latest_material_dir/"ACTUAL-COMBINED-CANDIDATE-DETAIL-RAW.json")
            and retained_input_receipt["native_reexecution"] is False and retained_input_receipt["manifest_author_reexecution"] is False
            and retained_input_receipt["prior_graph_reexecution"] is False and retained_input_receipt["prior_library_reexecution"] is False
            and retained_input_receipt["provisional_ownership_only"] is True,
            "different exact previously authored provisional startup ownership input and actual material custody")
        retained_actual_provisional=proof/"retained-actual-provisional-ownership"
        for name,pin in (
            ("ACTUAL-RUNNABLE-OWNERSHIP-DETAIL-RAW.json",(8390330,"abecbf00e3523380bc5a519c5e82e5520827c629e0217b4661917fe6785688ac")),
            ("ACTUAL-RUNNABLE-OWNERSHIP-REFUSAL.json",(8973100,"c49ddf7e3907aa02eccc1df169f9ff30d3b44b7183dae9cb8bd2adc3ef30e609")),
            ("ACTUAL-RUNNABLE-OWNERSHIP-SOURCE-OBSERVATION.json",(7820783,"d2e4201bad5d6c5f2c6639c614030607240dbddb0fa921eaaba6ec688bc3c147")),
            ("ACTUAL-CHECKED-BOUNDED-OWNERSHIP-CANDIDATES.json",(1014589,"afa6429a6efa388a32bff34b2e9d32af4d7336a444a50164d979482b6b62d44c")),
            ("ACTUAL-PROVISIONAL-STARTUP-DISPOSITION.json",(3018625,"1efc2792e08e5e11aa40a1dee48d696063d7222ac9b8253d6aab9a5f826de3cf")),
            ("EXACT-PROVISIONAL-RUNNABLE-INPUT.json",(1430,"c7232179f560abe6b4a1f054b1adfef3666c796091e3cff6664f951af418c70d")),
            ("RESULT.json",(3355,"f6eeec5e35eff6e101d656201ee4eb7927db0534d7f8c61b4aa5bf40d4308e2d")),
            ("compiler-build.request.json",(1655,"aa252e3be24ecff45f2a2b5c3a7b696e510845392256c9cf09c857072391fec1")),
            ("compiler-build.status.json",(190,"cb233e98d61327609367ce482aebd9efa1c657721f56d86f54038563404a6895")),
            ("compiler-build.stderr",(0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855")),
            ("compiler-build.stdout",(0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855")),
            ("translation.request.json",(2034,"86d363928a557640131048bc08af79ee56e12c3e42954306a1c565b75483967e")),
            ("translation.status.json",(220,"2bc111373e7a2b440d20c41edf4c89618581c4e095778f245d6f2af1611fe653")),
            ("translation.stderr",(8973079,"56e7ade40b23e1c51c368096af9c8ac8b962c6d2c8df0859a23b62d1c4316ac8")),
            ("translation.stdout",(0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855")),
            ("RETAINED-PREVIOUS-COMBINED-RAW-MEMBER-PINS.json",(57544,"442f03cfe526f0a7ec09607f8fb3409ed135a84c9adf949cd18b2c7d3a518d22")),
            ("candidate-runnable-assets/startup-disposition.json",(260234,"131a73d3addca4588d89da5d4714131119bd7608d5a654b561f18005418fd34f")),
            ("candidate-runnable-assets/runnable-adapters.json",(873,"e7baaab33d1206eb673ad5519d8f2431d595c5fdf4c88d9e4f431b256b20e90f")),
        ):
            nd.emit(retained_actual_provisional/name,retained_member(lookup["retained-actual-provisional-ownership/"+name],pin))
        actual_provisional_result=nd.object_json(nd.raw(retained_actual_provisional/"RESULT.json"))
        actual_provisional_status=nd.object_json(nd.raw(retained_actual_provisional/"translation.status.json"))
        actual_provisional_compiler_status=nd.object_json(nd.raw(retained_actual_provisional/"compiler-build.status.json"))
        actual_provisional_stdout=nd.raw(retained_actual_provisional/"translation.stdout")
        actual_provisional_stderr=nd.raw(retained_actual_provisional/"translation.stderr")
        actual_provisional_outer=nd.object_json(actual_provisional_stderr)
        actual_provisional_detail_raw=nd.raw(retained_actual_provisional/"ACTUAL-RUNNABLE-OWNERSHIP-DETAIL-RAW.json")
        actual_provisional_detail=nd.object_json(actual_provisional_detail_raw)
        actual_provisional_candidates=exact_candidate_list(nd.raw(retained_actual_provisional/"ACTUAL-CHECKED-BOUNDED-OWNERSHIP-CANDIDATES.json"))
        actual_provisional_plan=nd.object_json(nd.raw(retained_actual_provisional/"ACTUAL-PROVISIONAL-STARTUP-DISPOSITION.json"))
        actual_provisional_source=actual_provisional_detail["source_observation"]["combined_candidate"]
        req(actual_provisional_result["status"]=="ACTUAL_PROVISIONAL_FINAL_ROUTE_REFUSED_NO_EMISSION"
            and actual_provisional_result["actual_refusal_stage"]=="final_startup_effect_disposition"
            and actual_provisional_result["native_reexecution"] is False and actual_provisional_result["manifest_author_reexecution"] is False
            and actual_provisional_result["prior_library_reemission"] is False and actual_provisional_result["prior_graph_reexecution"] is False
            and actual_provisional_result["prior_library_rust_reexecution"] is False
            and actual_provisional_result["provisional_ownership_manifest_reauthored"] is False
            and actual_provisional_result["rust_emitted"] is False
            and actual_provisional_compiler_status["exit"]==0 and actual_provisional_status["exit"]==2
            and actual_provisional_status["stderr_sha256"]==sha(actual_provisional_stderr)
            and actual_provisional_status["stdout_sha256"]==sha(actual_provisional_stdout) and not actual_provisional_stdout
            and actual_provisional_outer==nd.object_json(nd.raw(retained_actual_provisional/"ACTUAL-RUNNABLE-OWNERSHIP-REFUSAL.json"))
            and actual_provisional_outer["code"]=="typed-ir-owned-runnable"
            and actual_provisional_outer["detail"].encode("utf-8")==actual_provisional_detail_raw
            and actual_provisional_detail["schema"]=="go2rust-archived-owned-readonly-observer-refusal/v1"
            and actual_provisional_detail["emission"]=="refused_no_runnable_output"
            and actual_provisional_detail["stage"]=="final_startup_effect_disposition"
            and actual_provisional_detail["source_observation"]==nd.object_json(nd.raw(retained_actual_provisional/"ACTUAL-RUNNABLE-OWNERSHIP-SOURCE-OBSERVATION.json"))
            and actual_provisional_source["status"]=="checked_actual_material_combined_source_ir_candidate_no_execution_or_omission_authority"
            and actual_provisional_source["refusals"]==[]
            and actual_provisional_detail["checked_bounded_ownership_candidates"]==actual_provisional_candidates
            and actual_provisional_result["actual_bounded_ownership_candidate_count"]==len(actual_provisional_candidates)==53
            and actual_provisional_detail["startup_disposition"]==actual_provisional_plan
            and actual_provisional_plan["manifest_sha256"]==sha(retained_provisional_raw)
            and len(actual_provisional_plan["all_original_source_root_dispositions"])==392
            and len(actual_provisional_plan["all_original_opaque_startup_dispositions"])==114
            and len(actual_provisional_plan["unresolved_original_startup_effects"])==218
            and nd.raw(retained_actual_provisional/"candidate-runnable-assets/startup-disposition.json")==retained_provisional_raw
            and nd.raw(retained_actual_provisional/"candidate-runnable-assets/runnable-adapters.json")==retained_runnable_raw
            and nd.raw(retained_actual_provisional/"EXACT-PROVISIONAL-RUNNABLE-INPUT.json")==retained_input_receipt_raw,
            "different exact actual prior final-route 53 candidate ownership list/source and retained v1 provisional raw")
        retained_v2_host_stop=proof/"retained-previous-v2-host-stop"
        for name,pin in (
            ("STOP.json",(151,"8901c9f311351800cb2816ca72863e2ccd22e52c4f53f92340447c03c252985e")),
            ("RAW-MEMBER-PINS.json",(30822,"3920eefb6f7429c47e1b9255c15ec312e02340e796ba9a77d3a56c6bab972648")),
            ("CUSTODY.json",(564,"0fd9c6705ab6429c2f158edab43e1bd53a112b0c61416831c69925411888814c")),
        ):
            nd.emit(retained_v2_host_stop/name,retained_member(lookup["retained-previous-v2-host-stop/"+name],pin))
        host_stop=nd.object_json(nd.raw(retained_v2_host_stop/"STOP.json"))
        host_stop_roster=nd.object_json(nd.raw(retained_v2_host_stop/"RAW-MEMBER-PINS.json"))
        host_stop_custody=nd.object_json(nd.raw(retained_v2_host_stop/"CUSTODY.json"))
        req(host_stop=={"phase":"reuse_exact_actual_checked_archived_owned_cut_manifest",
            "reason":"different retained JSON object","translation_launched":False}
            and len(host_stop_roster)==175
            and sha("".join(f"{name} {row['bytes']} {row['sha256']}\n" for name,row in sorted(host_stop_roster.items())).encode("utf-8"))
                =="ad17571540d07b41d4678c5b96132f46b579189e81ec7ffa589b31fbec5b6978"
            and host_stop_custody["artifact"]["bytes"]==10882194
            and host_stop_custody["artifact"]["sha256"]=="ee40af9adc69065279cb79513d20f2c9b063968d92f2ef1213b8a98a411caf4a"
            and host_stop_custody["actual_compiler_or_translation_launched"] is False
            and host_stop_custody["actual_selected_v2_manifest_authored"] is False,
            "different exact retained prior V2 host STOP custody and no prior compiler/author/translation")
        prior_actual_v2=proof/"retained-actual-reviewed-v2-registration-refusal"
        for name,pin in (
            ("ACTUAL-RUNNABLE-OWNERSHIP-DETAIL-RAW.json",(5430478,"8b1ee5dc46f1f7db34e387cd2b9b93610aac8d7b5f03cf08b3b80c522f15fe65")),
            ("ACTUAL-RUNNABLE-OWNERSHIP-REFUSAL.json",(5819769,"37f7643af640855506b8e634d9978034c53b01fd073d5b11993d20fe689ffce8")),
            ("ACTUAL-RUNNABLE-OWNERSHIP-SOURCE-OBSERVATION.json",(7822202,"99c650910a10f5e6aceeb72664f97763bcfb53c1c49fd25aec6b4c2fac163969")),
            ("EXACT-REVIEWED-V2-RUNNABLE-INPUT.json",(2789,"7b574c032ae9b461076b9a0c7957a73a10388ef225141abcc03587fe48a0e459")),
            ("RESULT.json",(4061,"7663bfe1f3b2d6ebbbbb1041627561e627fc92636ae5af9b4a0f455fef8b1c24")),
            ("compiler-build.request.json",(1655,"aa252e3be24ecff45f2a2b5c3a7b696e510845392256c9cf09c857072391fec1")),
            ("compiler-build.status.json",(190,"cb233e98d61327609367ce482aebd9efa1c657721f56d86f54038563404a6895")),
            ("compiler-build.stderr",(0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855")),
            ("compiler-build.stdout",(0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855")),
            ("translation.request.json",(2034,"86d363928a557640131048bc08af79ee56e12c3e42954306a1c565b75483967e")),
            ("translation.status.json",(220,"018376ea78f15f82aededb7d735bd219f9d372fdf529f83cf9323e445fb1f63d")),
            ("translation.stderr",(5819748,"bbe12092efb00268ea3241bca929d11237df7597093b53ec3706def4771ee08c")),
            ("translation.stdout",(0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855")),
            ("RETAINED-PREVIOUS-COMBINED-RAW-MEMBER-PINS.json",(61150,"972eeaf66468e8021a172d20dc847593211b36ef92f7b6101631d91ef4a37f7d")),
            ("candidate-runnable-assets/startup-disposition.json",(269254,"9941f8bdbb5476c95a34863fe61ae40f7060f1d667bb8f57790af0ed0ef1fd5a")),
            ("candidate-runnable-assets/runnable-adapters.json",(873,"43a47812ec527dba76cf20c390036ebf20a0f2db67e920b459b67f9fe755b28f")),
            ("candidate-runnable-assets/native-reference-result.json",(3137,"ab82476918ceb697a789b0d9d21898e93b87a6427cfd6f8e97484b1f976948d1")),
            ("candidate-runnable-assets/native-reference-process-receipt.json",(928886,"51c4d2888558075c4556232e815e27397806551aa71bf3250869d80d1ebc94ac")),
            ("candidate-runnable-assets/reviewed-startup-selection.json",(32282,"bcdb45e47783918cf9f7c10d6feb0e1ecbb7d3524ee0969d7016c6b2fa32db36")),
        ):
            nd.emit(prior_actual_v2/name,retained_member(lookup["retained-actual-reviewed-v2-registration-refusal/"+name],pin))
        prior_v2_result=nd.object_json(nd.raw(prior_actual_v2/"RESULT.json"))
        prior_v2_status=nd.object_json(nd.raw(prior_actual_v2/"translation.status.json"))
        prior_v2_compiler_status=nd.object_json(nd.raw(prior_actual_v2/"compiler-build.status.json"))
        prior_v2_out=nd.raw(prior_actual_v2/"translation.stdout")
        prior_v2_err=nd.raw(prior_actual_v2/"translation.stderr")
        prior_v2_outer=nd.object_json(prior_v2_err)
        prior_v2_detail_raw=nd.raw(prior_actual_v2/"ACTUAL-RUNNABLE-OWNERSHIP-DETAIL-RAW.json")
        prior_v2_detail=nd.object_json(prior_v2_detail_raw)
        prior_v2_source=prior_v2_detail["source_observation"]["combined_candidate"]
        prior_v2_manifest_raw=nd.raw(prior_actual_v2/"candidate-runnable-assets/startup-disposition.json")
        prior_v2_wrapper_raw=nd.raw(prior_actual_v2/"candidate-runnable-assets/runnable-adapters.json")
        prior_v2_native_result=nd.raw(prior_actual_v2/"candidate-runnable-assets/native-reference-result.json")
        prior_v2_native_process=nd.raw(prior_actual_v2/"candidate-runnable-assets/native-reference-process-receipt.json")
        prior_v2_selection=nd.raw(prior_actual_v2/"candidate-runnable-assets/reviewed-startup-selection.json")
        prior_v2_input_raw=nd.raw(prior_actual_v2/"EXACT-REVIEWED-V2-RUNNABLE-INPUT.json")
        prior_v2_input=nd.object_json(prior_v2_input_raw)
        req(prior_v2_result["status"]=="ACTUAL_REVIEWED_V2_FINAL_ROUTE_REFUSED_NO_EMISSION"
            and prior_v2_result["actual_refusal_stage"]=="checked_bounded_ownership_candidates"
            and prior_v2_result["actual_bounded_ownership_candidate_count"] is None
            and prior_v2_result["actual_startup_disposition_present"] is False
            and prior_v2_result["new_explicit_v2_profile_authored"] is True
            and prior_v2_result["explicit_reviewed_candidate_ids"]==53 and prior_v2_result["explicit_unresolved_remaining"]==164
            and prior_v2_result["native_reexecution"] is False and prior_v2_result["manifest_author_reexecution"] is False
            and prior_v2_result["prior_graph_reexecution"] is False and prior_v2_result["prior_library_reemission"] is False
            and prior_v2_result["prior_library_rust_reexecution"] is False and prior_v2_result["rust_emitted"] is False
            and prior_v2_compiler_status["exit"]==0 and prior_v2_status["exit"]==2
            and prior_v2_status["stderr_sha256"]==sha(prior_v2_err) and prior_v2_status["stdout_sha256"]==sha(prior_v2_out) and not prior_v2_out
            and prior_v2_outer==nd.object_json(nd.raw(prior_actual_v2/"ACTUAL-RUNNABLE-OWNERSHIP-REFUSAL.json"))
            and prior_v2_outer["code"]=="typed-ir-owned-runnable" and prior_v2_outer["detail"].encode("utf-8")==prior_v2_detail_raw
            and prior_v2_detail["schema"]=="go2rust-archived-owned-readonly-observer-refusal/v1"
            and prior_v2_detail["stage"]=="checked_bounded_ownership_candidates" and prior_v2_detail["emission"]=="refused_no_runnable_output"
            and prior_v2_detail["failure"]=="unproved exact bounded private startup callable registration: actual exact combined generated/retained source registry and V13 plan"
            and "checked_bounded_ownership_candidates" not in prior_v2_detail and "startup_disposition" not in prior_v2_detail
            and prior_v2_detail["source_observation"]==nd.object_json(nd.raw(prior_actual_v2/"ACTUAL-RUNNABLE-OWNERSHIP-SOURCE-OBSERVATION.json"))
            and prior_v2_source["status"]=="checked_actual_material_combined_source_ir_candidate_no_execution_or_omission_authority"
            and prior_v2_source["refusals"]==[],
            "different exact previously authored actual v2 input and measured next registry refusal")
        previous_registry_compiler_stop=proof/"retained-v2-registry-compiler-stop"
        for name,pin in (
            ("STOP.json",(163,"3d82cd9ae932326d68f0d82528c46897dd41e9733fd3e187c5c6742d2fd461c6")),
            ("EXACT-REVIEWED-V2-RUNNABLE-INPUT.json",(2789,"7b574c032ae9b461076b9a0c7957a73a10388ef225141abcc03587fe48a0e459")),
            ("candidate-runnable-assets/startup-disposition.json",(269254,"9941f8bdbb5476c95a34863fe61ae40f7060f1d667bb8f57790af0ed0ef1fd5a")),
            ("candidate-runnable-assets/runnable-adapters.json",(873,"43a47812ec527dba76cf20c390036ebf20a0f2db67e920b459b67f9fe755b28f")),
            ("candidate-runnable-assets/native-reference-result.json",(3137,"ab82476918ceb697a789b0d9d21898e93b87a6427cfd6f8e97484b1f976948d1")),
            ("candidate-runnable-assets/native-reference-process-receipt.json",(928886,"51c4d2888558075c4556232e815e27397806551aa71bf3250869d80d1ebc94ac")),
            ("candidate-runnable-assets/reviewed-startup-selection.json",(32282,"bcdb45e47783918cf9f7c10d6feb0e1ecbb7d3524ee0969d7016c6b2fa32db36")),
            ("compiler-build.request.json",(1655,"aa252e3be24ecff45f2a2b5c3a7b696e510845392256c9cf09c857072391fec1")),
            ("compiler-build.status.json",(190,"e4c5fa8e736a668fb1a2bb3aade34ae02ffefedfee3b22d0a0b12215e0c8a4d8")),
            ("compiler-build.stderr",(290,"42f7b2bc383bced7aec80c9c0c5e5efed703a6097fa646e6667cf63b20917976")),
            ("compiler-build.stdout",(0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855")),
            ("RETAINED-PREVIOUS-COMBINED-RAW-MEMBER-PINS.json",(65132,"c8b121a4f1008e820d7ffd870d693dd9ee99fae4a1c0cfeeed0474616d813584")),
        ):
            nd.emit(previous_registry_compiler_stop/name,retained_member(lookup["retained-v2-registry-compiler-stop/"+name],pin))
        stop=nd.object_json(nd.raw(previous_registry_compiler_stop/"STOP.json"))
        stop_status=nd.object_json(nd.raw(previous_registry_compiler_stop/"compiler-build.status.json"))
        stop_err=nd.raw(previous_registry_compiler_stop/"compiler-build.stderr")
        stop_out=nd.raw(previous_registry_compiler_stop/"compiler-build.stdout")
        req(stop=={"phase":"build_current_explicit_archive_owned_runnable_compiler",
            "reason":"failed actual native stage: compiler-build","translation_launched":False}
            and stop_status["exit"]==1 and stop_status["stderr_sha256"]==sha(stop_err)
            and stop_status["stdout_sha256"]==sha(stop_out) and not stop_out
            and stop_err==b"# example.invalid/go2rust/internal/compiler\ninternal/compiler/typed_ir_archived_original_closed_env_default_source.go:76:22: cannot use source.Compiler.ext.Import(owner) (value of interface type error) as ast.Expr value in assignment: error does not implement ast.Expr (missing method End)\n"
            and not any("retained-v2-registry-compiler-stop/"+name in lookup for name in ("RESULT.json","translation.request.json","translation.status.json","translation.stdout","translation.stderr"))
            and not any(name.startswith("retained-v2-registry-compiler-stop/generated-runnable/") for name in lookup),
            "different exact measured prior registry compiler-only STOP scope")
        req(nd.raw(previous_registry_compiler_stop/"EXACT-REVIEWED-V2-RUNNABLE-INPUT.json")==prior_v2_input_raw
            and nd.raw(previous_registry_compiler_stop/"candidate-runnable-assets/startup-disposition.json")==prior_v2_manifest_raw
            and nd.raw(previous_registry_compiler_stop/"candidate-runnable-assets/runnable-adapters.json")==prior_v2_wrapper_raw
            and nd.raw(previous_registry_compiler_stop/"candidate-runnable-assets/native-reference-result.json")==prior_v2_native_result
            and nd.raw(previous_registry_compiler_stop/"candidate-runnable-assets/native-reference-process-receipt.json")==prior_v2_native_process
            and nd.raw(previous_registry_compiler_stop/"candidate-runnable-assets/reviewed-startup-selection.json")==prior_v2_selection,
            "different exact retained prior V2 input bytes before measured registry compiler STOP")
        last_strict=proof/"retained-final-strict-v2-partial-proof"
        for name,pin in (
            ("ACTUAL-RUNNABLE-OWNERSHIP-DETAIL-RAW.json",(6443132,"13b330205afde7fa28cded94a23366a69d762a716c7815fc5a6a463a585e4583")),
            ("ACTUAL-RUNNABLE-OWNERSHIP-REFUSAL.json",(6897011,"0783daf2d43150eb31ac4d1f0532f61ea82fe5225dfabf0baac7301d6ddc7b7d")),
            ("ACTUAL-RUNNABLE-OWNERSHIP-SOURCE-OBSERVATION.json",(7857529,"5722d99447f39cacc6a7b78559c6400fb421a7a0b81896077865946b5697876b")),
            ("ACTUAL-CHECKED-BOUNDED-OWNERSHIP-CANDIDATES.json",(1368882,"c75685921808e2d202fffe86e841cebb03339cfe590d17559c4069a967d3c099")),
            ("EXACT-REVIEWED-V2-RUNNABLE-INPUT.json",(2789,"7b574c032ae9b461076b9a0c7957a73a10388ef225141abcc03587fe48a0e459")),
            ("RESULT.json",(4673,"e3e7e794abe31d23a0f48bfe9250ca14e6a337671b980dbfd2bef40982a985cc")),
            ("compiler-build.request.json",(1655,"aa252e3be24ecff45f2a2b5c3a7b696e510845392256c9cf09c857072391fec1")),
            ("compiler-build.status.json",(190,"cb233e98d61327609367ce482aebd9efa1c657721f56d86f54038563404a6895")),
            ("compiler-build.stderr",(0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855")),
            ("compiler-build.stdout",(0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855")),
            ("translation.request.json",(2034,"86d363928a557640131048bc08af79ee56e12c3e42954306a1c565b75483967e")),
            ("translation.status.json",(220,"93ae627b641d08889f26943b0353ea1f9ca11a8970879ae94759c8157df29583")),
            ("translation.stderr",(6896990,"c648bd7430d9325e3f36b31ce08babee453ff5784e6ec5003330e9a21a4661bb")),
            ("translation.stdout",(0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855")),
            ("RETAINED-PREVIOUS-COMBINED-RAW-MEMBER-PINS.json",(67220,"7b232c0bddc7553b45377c4cd2df67a440fe2c05ca8a423dce5158db4e9f5173")),
            ("candidate-runnable-assets/startup-disposition.json",(269254,"9941f8bdbb5476c95a34863fe61ae40f7060f1d667bb8f57790af0ed0ef1fd5a")),
            ("candidate-runnable-assets/runnable-adapters.json",(873,"43a47812ec527dba76cf20c390036ebf20a0f2db67e920b459b67f9fe755b28f")),
            ("candidate-runnable-assets/native-reference-result.json",(3137,"ab82476918ceb697a789b0d9d21898e93b87a6427cfd6f8e97484b1f976948d1")),
            ("candidate-runnable-assets/native-reference-process-receipt.json",(928886,"51c4d2888558075c4556232e815e27397806551aa71bf3250869d80d1ebc94ac")),
            ("candidate-runnable-assets/reviewed-startup-selection.json",(32282,"bcdb45e47783918cf9f7c10d6feb0e1ecbb7d3524ee0969d7016c6b2fa32db36")),
        ):
            nd.emit(last_strict/name,retained_member(lookup["retained-final-strict-v2-partial-proof/"+name],pin))
        last_result=nd.object_json(nd.raw(last_strict/"RESULT.json"))
        last_status=nd.object_json(nd.raw(last_strict/"translation.status.json"))
        last_compiler=nd.object_json(nd.raw(last_strict/"compiler-build.status.json"))
        last_stdout=nd.raw(last_strict/"translation.stdout")
        last_stderr=nd.raw(last_strict/"translation.stderr")
        last_outer=nd.object_json(last_stderr)
        last_detail_raw=nd.raw(last_strict/"ACTUAL-RUNNABLE-OWNERSHIP-DETAIL-RAW.json")
        last_detail=nd.object_json(last_detail_raw)
        last_source=last_detail["source_observation"]["combined_candidate"]
        last_candidates=exact_candidate_list(nd.raw(last_strict/"ACTUAL-CHECKED-BOUNDED-OWNERSHIP-CANDIDATES.json"),100)
        req(last_result["status"]=="ACTUAL_REVIEWED_V2_FINAL_ROUTE_REFUSED_NO_EMISSION"
            and last_result["actual_refusal_stage"]=="checked_bounded_ownership_candidates"
            and last_result["native_reexecution"] is False and last_result["manifest_author_reexecution"] is False
            and last_result["prior_graph_reexecution"] is False and last_result["prior_library_reemission"] is False
            and last_result["prior_library_rust_reexecution"] is False and last_result["rust_emitted"] is False
            and last_result["new_explicit_v2_profile_authored"] is False
            and last_result["actual_startup_disposition_present"] is False and last_result["actual_bounded_ownership_candidate_count"]==100
            and last_compiler["exit"]==0 and last_status["exit"]==2
            and last_status["stderr_sha256"]==sha(last_stderr) and last_status["stdout_sha256"]==sha(last_stdout) and not last_stdout
            and last_outer==nd.object_json(nd.raw(last_strict/"ACTUAL-RUNNABLE-OWNERSHIP-REFUSAL.json"))
            and last_outer["code"]=="typed-ir-owned-runnable" and last_outer["detail"].encode("utf-8")==last_detail_raw
            and last_detail["schema"]=="go2rust-archived-owned-readonly-observer-refusal/v1"
            and last_detail["stage"]=="checked_bounded_ownership_candidates" and last_detail["emission"]=="refused_no_runnable_output"
            and last_detail["failure"]=="unproved independent bounded startup ownership categories: duplicate or invalid manual adapter key"
            and last_detail["source_observation"]==nd.object_json(nd.raw(last_strict/"ACTUAL-RUNNABLE-OWNERSHIP-SOURCE-OBSERVATION.json"))
            and last_detail["checked_bounded_ownership_candidates"]==last_candidates and "startup_disposition" not in last_detail
            and last_source["status"]=="checked_actual_material_combined_source_ir_candidate_no_execution_or_omission_authority"
            and last_source["refusals"]==[]
            and {r["contract_id"] for r in actual_provisional_candidates}<={r["contract_id"] for r in last_candidates}
            and nd.raw(last_strict/"EXACT-REVIEWED-V2-RUNNABLE-INPUT.json")==prior_v2_input_raw
            and nd.raw(last_strict/"candidate-runnable-assets/startup-disposition.json")==prior_v2_manifest_raw
            and nd.raw(last_strict/"candidate-runnable-assets/runnable-adapters.json")==prior_v2_wrapper_raw
            and nd.raw(last_strict/"candidate-runnable-assets/native-reference-result.json")==prior_v2_native_result
            and nd.raw(last_strict/"candidate-runnable-assets/native-reference-process-receipt.json")==prior_v2_native_process
            and nd.raw(last_strict/"candidate-runnable-assets/reviewed-startup-selection.json")==prior_v2_selection,
            "different exact final prior strict partial100 proof and same V2 custody (not current observer-only authority)")
        previous_observer=proof/"retained-previous-observer-only-refusal"
        for name,pin in (
            ("ACTUAL-OBSERVER-ONLY-DETAIL-RAW.json",(7713052,"6f9f687da2620c7a931d4477789bce0cc06d15c58dc28501f9ecb963d7cec8df")),
            ("ACTUAL-OBSERVER-ONLY-REFUSAL.json",(8248421,"9df5f2ce76c4507c144d900aa049f7fe8d17214b1a557a0b142be763720d03e0")),
            ("EXACT-OBSERVER-ONLY-INPUT.json",(1926,"dee4a7ce9d8122db87682ed67976bc0732e6eb55e4264090e3d612dab86558e3")),
            ("RESULT.json",(3066,"4fa19525b710aad6e6fd16ebe2de23e49865ecb3ccd759a52e843cf9d6756633")),
            ("compiler-build.request.json",(1655,"aa252e3be24ecff45f2a2b5c3a7b696e510845392256c9cf09c857072391fec1")),
            ("compiler-build.status.json",(190,"cb233e98d61327609367ce482aebd9efa1c657721f56d86f54038563404a6895")),
            ("compiler-build.stdout",(0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855")),
            ("compiler-build.stderr",(0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855")),
            ("translation.request.json",(2044,"055917fb32d9c94f7a2ba94b994df1a494bcc1ffd144da3bcd4d8daf0380edd8")),
            ("translation.status.json",(220,"ef9feca0e88e12e24ace4a128bfc9066f99b7d8d2c7b1e71c7ba4d8f0f8264ca")),
            ("translation.stdout",(0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855")),
            ("translation.stderr",(8248400,"57b718b3974254ab81758b008e0a749f3183468c758194933e854e42db99d9c9")),
            ("candidate-observer-only-assets/observer-only-adapters.json",(894,"59870acbb86cd26b35a24ffcc9289b1bb9e5952ca3ca589bf3496092e32f6951")),
            ("RETAINED-PREVIOUS-COMBINED-RAW-MEMBER-PINS.json",(71288,"4402afc500842ab3877ee2c8614fd0daaa2991d0fde80ac7e8c6ca3f0fb4ecd9")),
        ):
            nd.emit(previous_observer/name,retained_member(lookup["retained-previous-observer-only-refusal/"+name],pin))
        previous_result=nd.object_json(nd.raw(previous_observer/"RESULT.json"))
        previous_compiler=nd.object_json(nd.raw(previous_observer/"compiler-build.status.json"))
        previous_status=nd.object_json(nd.raw(previous_observer/"translation.status.json"))
        previous_stdout=nd.raw(previous_observer/"translation.stdout")
        previous_stderr=nd.raw(previous_observer/"translation.stderr")
        previous_outer=nd.object_json(previous_stderr)
        previous_detail_raw=nd.raw(previous_observer/"ACTUAL-OBSERVER-ONLY-DETAIL-RAW.json")
        previous_detail=nd.object_json(previous_detail_raw)
        previous_plan=previous_detail["observer_only_experiment"]
        previous_source=previous_detail["source_observation"]["combined_candidate"]
        req(previous_result["status"]=="OBSERVER_ONLY_SOURCE_REFUSED_NO_EMISSION"
            and previous_result["actual_refusal_stage"]=="observer_only_runnable_binding"
            and previous_result["compiler"]["bytes"]==49193817
            and previous_result["compiler"]["sha256"]=="d04273b3864929f158acc5af24f385fd3b1593d10587511ff90e98e54e9d5b39"
            and previous_compiler["exit"]==0 and previous_status["exit"]==2
            and previous_status["stderr_sha256"]==sha(previous_stderr) and previous_status["stdout_sha256"]==sha(previous_stdout) and not previous_stdout
            and previous_outer==nd.object_json(nd.raw(previous_observer/"ACTUAL-OBSERVER-ONLY-REFUSAL.json"))
            and previous_outer["code"]=="typed-ir-owned-observer-only" and previous_outer["detail"].encode("utf-8")==previous_detail_raw
            and previous_detail["schema"]=="go2rust-archived-owned-observer-only-experiment-refusal/v1"
            and previous_detail["stage"]=="observer_only_runnable_binding" and previous_detail["emission"]=="refused_no_observer_only_output"
            and previous_detail["failure"]=="unproved actual combined original source startup order: complete actual source startup root census"
            and previous_source["status"]=="checked_actual_material_combined_source_ir_candidate_no_execution_or_omission_authority"
            and previous_source["refusals"]==[]
            and previous_result["source_startup_execution_authority"] is False
            and previous_result["native_reexecution"] is False and previous_result["manifest_author_reexecution"] is False
            and previous_result["prior_graph_reexecution"] is False and previous_result["prior_library_reemission"] is False
            and previous_result["prior_library_rust_reexecution"] is False and previous_result["prior_v2_profile_reauthored"] is False
            and previous_result["runnable_entrypoint"] is False and previous_result["rust_emitted"] is False
            and previous_result["rust_runtime_executed"] is False and previous_result["original_runtime_parity"] is False
            and previous_plan["status"]=="checked_actual_active_observer_closure_experiment_only_not_strict_startup_sealed"
            and previous_plan["startup_authority"] is False and previous_plan["strict_startup_sealed"] is False
            and previous_plan["universal_original_startup_equivalence"] is False and previous_plan["requires_actual_frozen_fixture_external_parity"] is True
            and previous_plan["all_original_source_root_count"]==len(previous_plan["all_original_source_root_dispositions"])==392
            and previous_plan["actual_selected_generated_original_root_count"]==266
            and previous_plan["original_unentered_source_startup_not_executed_count"]==126
            and previous_plan["original_opaque_startup_not_executed_count"]==len(previous_plan["all_original_opaque_startup_dispositions"])==114
            and previous_plan["actual_bound_hand_source_operations"]==13
            and previous_plan["actual_bound_interface_sites"]==9
            and not any(n.startswith("retained-previous-observer-only-refusal/generated-observer-only/") or n.startswith("retained-previous-observer-only-refusal/generated-runnable/") for n in lookup),
            "different previous actual observer-only active plan or exact measured scheduler refusal, no output or runtime")
        baseline=proof/"retained-actual-baseline-observer"
        for name,pin in (
            ("RESULT.json",(4206,"68382620fd4c56522b14f5d650a72e196e7467a033893bc0ccbb5143149fcfcc")),
            ("GENERATED-OBSERVER-ONLY-PHYSICAL-CENSUS.json",(28349,"c8844b52257d052801209b287bc756297800ebe8ca5c5e7a3dd2a0560ba5a926")),
            ("EXACT-OBSERVER-ONLY-INPUT.json",(1926,"dee4a7ce9d8122db87682ed67976bc0732e6eb55e4264090e3d612dab86558e3")),
            ("compiler-build.request.json",(1655,"aa252e3be24ecff45f2a2b5c3a7b696e510845392256c9cf09c857072391fec1")),
            ("compiler-build.status.json",(190,"cb233e98d61327609367ce482aebd9efa1c657721f56d86f54038563404a6895")),
            ("compiler-build.stdout",(0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855")),
            ("compiler-build.stderr",(0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855")),
            ("translation.request.json",(2044,"055917fb32d9c94f7a2ba94b994df1a494bcc1ffd144da3bcd4d8daf0380edd8")),
            ("translation.status.json",(220,"3d104b206259a5088710341119ba4d181b36750e365b9bd05b1db7cd954bb713")),
            ("translation.stdout",(177,"3097b43586da3999eb64c546e35fd9e0262ed4fb29ae22b3b703b0b2100f3f42")),
            ("translation.stderr",(0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855")),
            ("candidate-observer-only-assets/observer-only-adapters.json",(894,"59870acbb86cd26b35a24ffcc9289b1bb9e5952ca3ca589bf3496092e32f6951")),
        ):
            nd.emit(baseline/name,retained_member(lookup["retained-actual-baseline-observer/"+name],pin))
        baseline_result=nd.object_json(nd.raw(baseline/"RESULT.json"))
        baseline_census=nd.object_json(nd.raw(baseline/"GENERATED-OBSERVER-ONLY-PHYSICAL-CENSUS.json"))
        baseline_crate=baseline/"generated-observer-only"
        req(baseline_result["status"]=="OBSERVER_ONLY_SOURCE_EMITTED_NOT_EXECUTED"
            and baseline_result["runnable_entrypoint"] is True and baseline_result["rust_emitted"] is True
            and baseline_result["source_startup_execution_authority"] is False and baseline_result["rust_runtime_executed"] is False
            and baseline_result["original_unentered_startup_executed"] is False and baseline_result["universal_original_startup_equivalence"] is False
            and baseline_result["actual_source_files"]==len(baseline_census)==179
            and baseline_result["actual_rust_source_files"]==sum(n.endswith(".rs") for n in baseline_census)==172
            and nd.object_json(nd.raw(baseline/"compiler-build.status.json"))["exit"]==0
            and nd.object_json(nd.raw(baseline/"translation.status.json"))["exit"]==0
            and not nd.raw(baseline/"translation.stderr")
            and set(n[len("retained-actual-baseline-observer/generated-observer-only/"):] for n in lookup if n.startswith("retained-actual-baseline-observer/generated-observer-only/"))==set(baseline_census),
            "different exact prior genuine observer-only emitted source")
        for name,pin in sorted(baseline_census.items()):
            nd.emit(baseline_crate/name,retained_member(lookup["retained-actual-baseline-observer/generated-observer-only/"+name],(pin["bytes"],pin["sha256"])))
        req(nd.census(baseline_crate)==baseline_census,"different exact immutable previous emitted observer-only crate")
        baseline_primary=baseline_crate/"go2rust-archived-owned-observer-only-experiment.json"
        baseline_ledger=baseline_crate/"go2rust-archived-owned-observer-only-ownership.json"
        req(sha(nd.raw(baseline_primary))=="878555c02cc6205e611347a763ff5a317f2453d71a9841cd047e621f04a14f2b"
            and sha(nd.raw(baseline_ledger))=="6f8f41e6a2186d2dee2901b2d0db1aba73ef11b79a01078d7b067a67db162f25",
            "different exact previous actual primary and ownership trust anchors")
        nd.readonly(baseline_crate)
        previous_regen=proof/"retained-previous-actual-caller-regeneration-refusal"
        for name,pin in (
            ("RESULT.json",(4332,"d48b91da2cfe32708d62cd3d44d4d293e6fbfdf9c67e6f72b3c1feadfae5e992")),
            ("translation.status.json",(218,"5ccc2269f3c125098975cd5ddcfaacd033d83409f6d37ab7fa3eefb29fdc5b42")),
            ("EXACT-CALLER-ONLY-REGENERATION-INPUT.json",(2961,"e071b7512943a2c91f749fc84598e7d80c553edbf91c47a54911d6c36f844c92")),
            ("ACTUAL-OBSERVER-ONLY-DETAIL-RAW.json",(225,"31cf951140106dd8731a25b43afe67d6d38e47b76f66fae55a390299f9143810")),
            ("ACTUAL-OBSERVER-ONLY-REFUSAL.json",(344,"c8ca5387e0602926b31dc678fdfdff862848886ffb297db221f9dff6c1363995")),
            ("ACTUAL-REVISED-CALLER-SOURCE-SNAPSHOT.json",(1287008,"bc1a78a5de5df6aa80a5f585841fbbe4f690617e88a0164eb7ef47d1db518a33")),
            ("actual-caller-regeneration-inputs/material-startup-adapters.json",(654,"b5f3f5b6154e5671166d48cddf8b2dad2113d9f30902f6fd6aea9252bba1cdbd")),
            ("actual-caller-regeneration-inputs/observer-only-adapters.json",(894,"842947749b113965f5085de848953b5d949306a8a28554e858284d0aaa573377")),
            ("actual-caller-regeneration-inputs/observer-only-regeneration-adapters.json",(1727,"e331e195e7f00b924a49508df5f63946a94e592293aa66596a32a1350dc84620")),
            ("actual-caller-regeneration-inputs/opaque-stock-source-snapshot.json",(1287008,"bc1a78a5de5df6aa80a5f585841fbbe4f690617e88a0164eb7ef47d1db518a33")),
            ("actual-caller-regeneration-inputs/prior-caller.go",(3919,"a52613099eb9d238502df3829d3e5e347ee3a87e1553590c3ac4932bb1a97e65")),
            ("actual-caller-regeneration-inputs/prior-material-startup-adapters.json",(654,"7e2961094c3843be69a97a6d3d498ae587025cfa8df029046eba6f962296c24a")),
            ("actual-caller-regeneration-inputs/prior-observer-adapters.json",(894,"59870acbb86cd26b35a24ffcc9289b1bb9e5952ca3ca589bf3496092e32f6951")),
            ("actual-caller-regeneration-inputs/prior-source-snapshot.json",(1287008,"4c54a81fcee0541bd7c3370e18612f46bad9f4fc711890f193bb06208d9a000b")),
            ("actual-caller-regeneration-inputs/prior-startup-disposition.json",(269254,"9941f8bdbb5476c95a34863fe61ae40f7060f1d667bb8f57790af0ed0ef1fd5a")),
            ("actual-caller-regeneration-inputs/startup-disposition.json",(269254,"8a473d2947e70c5f830142a2471644a047f9d5790973dd8dbe148483a2f361a8")),
            ("actual-revised-caller-source-selection.request.json",(1623,"4fd17271e20127121ecce75bdb140c0a0e2ea89a619067f2817d640a4020a6b9")),
            ("actual-revised-caller-source-selection.status.json",(190,"bd66dc7a8fa08f82118f269ad058071c6052b00954ec4a31ee3796c92c2e1bcf")),
            ("actual-revised-caller-source-selection.stderr",(0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855")),
            ("actual-revised-caller-source-selection.stdout",(462451,"28bb648302c7797a1081b7053da3ca054edbd6de0b694ea167b7db61ec8e5a9e")),
            ("actual-revised-go-caller/main.go",(3981,"79e5134f4c037e3601e0e29c130ee1e24a8dbade519ad6a81073574e75c5aa1a")),
            ("compiler-build.request.json",(1655,"aa252e3be24ecff45f2a2b5c3a7b696e510845392256c9cf09c857072391fec1")),
            ("compiler-build.status.json",(190,"cb233e98d61327609367ce482aebd9efa1c657721f56d86f54038563404a6895")),
            ("compiler-build.stderr",(0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855")),
            ("compiler-build.stdout",(0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855")),
            ("translation.request.json",(2069,"8e6f74783f803a7353575620271a053d6ca0e7b097abf0485a6230c0a7d67fe2")),
            ("translation.stderr",(323,"d0a43f5e564a386b995ed3209d2500c97da8cb7d30caa7baac207c81417be000")),
            ("translation.stdout",(0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855")),
        ):
            nd.emit(previous_regen/name,retained_member(lookup[name],pin))
        previous_regen_result=nd.object_json(nd.raw(previous_regen/"RESULT.json"))
        previous_regen_status=nd.object_json(nd.raw(previous_regen/"translation.status.json"))
        previous_regen_outer=nd.object_json(nd.raw(previous_regen/"translation.stderr"))
        previous_regen_detail_raw=nd.raw(previous_regen/"ACTUAL-OBSERVER-ONLY-DETAIL-RAW.json")
        previous_regen_detail=nd.object_json(previous_regen_detail_raw)
        req(previous_regen_result["status"]=="OBSERVER_ONLY_SOURCE_REFUSED_NO_EMISSION"
            and previous_regen_result["actual_refusal_stage"]=="caller_regeneration_archive_source_custody"
            and previous_regen_result["native_reexecution"] is False and previous_regen_result["prior_baseline_rust_reexecution"] is False
            and previous_regen_result["runnable_entrypoint"] is False and previous_regen_result["rust_emitted"] is False
            and previous_regen_status["exit"]==2 and previous_regen_status["stderr_sha256"]==sha(nd.raw(previous_regen/"translation.stderr"))
            and previous_regen_status["stdout_sha256"]==sha(nd.raw(previous_regen/"translation.stdout")) and not nd.raw(previous_regen/"translation.stdout")
            and nd.object_json(nd.raw(previous_regen/"compiler-build.status.json"))["exit"]==0
            and previous_regen_outer==nd.object_json(nd.raw(previous_regen/"ACTUAL-OBSERVER-ONLY-REFUSAL.json"))
            and previous_regen_outer["code"]=="typed-ir-owned-observer-only"
            and previous_regen_outer["detail"].encode("utf-8")==previous_regen_detail_raw
            and previous_regen_detail=={"schema":"go2rust-archived-owned-observer-only-experiment-refusal/v1",
                "stage":"caller_regeneration_archive_source_custody","failure":"different canonical selected export archive","emission":"refused_no_observer_only_output"}
            and nd.object_json(nd.raw(previous_regen/"actual-revised-caller-source-selection.status.json"))["exit"]==0
            and not nd.raw(previous_regen/"actual-revised-caller-source-selection.stderr")
            and not any(n.startswith("generated-observer-only-regenerated/") for n in lookup),
            "different actual previous current caller-only early archive refusal with successful fresh source selection")
        previous_current_snapshot=nd.raw(previous_regen/"ACTUAL-REVISED-CALLER-SOURCE-SNAPSHOT.json")
        req(previous_current_snapshot==nd.raw(previous_regen/"actual-caller-regeneration-inputs/opaque-stock-source-snapshot.json"),
            "different actual retained current selected-source snapshot raw bytes")
        prior_current_selected=nd.object_json(previous_current_snapshot)
        cache_root=Path(env["GOCACHE"])
        req(cache_root.is_absolute() and cache_root.resolve(strict=True)==cache_root and prior_current_selected["root"]==str(root),
            "different actual restored current selected cache physical root")
        restored_current_exports={}
        for row in prior_current_selected["packages"]:
            epath=row["export_path"];digest=row["export_sha256"]
            if not epath:
                req(not digest,"different current selected archive empty export identity");continue
            target=Path(epath)
            req(target.is_absolute() and cache_root in target.parents and target==Path(os.path.normpath(target))
                and digest and len(digest)==64,"different canonical exact current selected cache export target")
            member_name="native-selected-content/"+digest
            member=lookup[member_name];data=z.read(member)
            req(len(data)==member.file_size and sha(data)==digest and data.startswith(b"!<arch>\n"),
                "different actual previously selected current cache archive bytes")
            req(str(target) not in restored_current_exports,"duplicate actual current selected export path")
            target.parent.mkdir(parents=True,exist_ok=True)
            req(target.parent.resolve(strict=True)==target.parent and not os.path.lexists(target),"different fresh actual selected current cache export path")
            nd.emit(target,data);target.chmod(0o444)
            req(target.resolve(strict=True)==target and nd.raw(target)==data,"different actual restored current selected cache export physical bytes")
            kept=previous_regen/"selected-export-content"/digest
            if os.path.lexists(kept):req(nd.raw(kept)==data,"different repeated selected export content identity")
            else:nd.emit(kept,data)
            restored_current_exports[str(target)]={"bytes":len(data),"sha256":digest,"package":row["path"]}
        req(restored_current_exports,"no exact actual retained current selected export archives restored")
        nd.emit_json(previous_regen/"ACTUAL-RESTORED-CURRENT-SELECTED-EXPORTS.json",restored_current_exports)
        prior_compiler_data=retained_member(lookup["go2rust"],(49375183,"73b25ce46198901d7582d5b2a75e890fd8d53d786cc2ef4e7ea7d312badee427"))
        req(prior_compiler_data.startswith(b"\x7fELF"),"different exact same-current actual previously built compiler executable")
        nd.emit(proof/"go2rust",prior_compiler_data);(proof/"go2rust").chmod(0o500)
        for name,pin in emission_refusal_pins.items():
            item=lookup["retained-library-emission-refusal/"+name]
            req(not item.is_dir() and not item.flag_bits&1 and stat.S_IFMT(item.external_attr>>16) in (0,stat.S_IFREG) and item.file_size==pin[0],
                "different exact previous actual library emission-refusal raw member")
            data=z.read(item);req((len(data),sha(data))==pin,"different actual library emission-refusal raw member bytes")
            nd.emit(proof/"retained-library-emission-refusal"/name,data)
        for name,pin in compile_stop_pins.items():
            item=lookup["retained-library-compile-stop/"+name]
            req(not item.is_dir() and not item.flag_bits&1 and stat.S_IFMT(item.external_attr>>16) in (0,stat.S_IFREG) and item.file_size==pin[0],
                "different exact previous compile-only compiler-build raw member")
            data=z.read(item);req((len(data),sha(data))==pin,"different previous actual compiler-build STOP raw member bytes")
            nd.emit(proof/"retained-library-compile-stop"/name,data)
        for name,pin in dynamic_pins.items():
            item=lookup["retained-v13-dynamic-attempt/"+name]
            req(not item.is_dir() and not item.flag_bits&1 and stat.S_IFMT(item.external_attr>>16) in (0,stat.S_IFREG) and item.file_size==pin[0],
                "different previous actual dynamic entry proof member")
            data=z.read(item);req((len(data),sha(data))==pin,"different previous actual dynamic entry proof member bytes")
            nd.emit(proof/"retained-v13-dynamic-attempt"/name,data)
        for name,pin in v13_pins.items():
            item=lookup["retained-v13-attempt/"+name]
            req(not item.is_dir() and not item.flag_bits&1 and stat.S_IFMT(item.external_attr>>16) in (0,stat.S_IFREG) and item.file_size==pin[0],
                "different exact previous actual V13 raw member")
            data=z.read(item);req((len(data),sha(data))==pin,"different previous actual V13 raw member bytes")
            nd.emit(proof/"retained-v13-attempt"/name,data)
        for name,pin in four_pins.items():
            item=lookup["retained-v12-four-entry-attempt/"+name]
            req(not item.is_dir() and not item.flag_bits&1 and stat.S_IFMT(item.external_attr>>16) in (0,stat.S_IFREG) and item.file_size==pin[0],
                "different previous actual V12 four-entry source/IR member")
            data=z.read(item);req((len(data),sha(data))==pin,"different previous actual V12 four-entry source/IR member bytes")
            nd.emit(proof/"retained-v12-four-entry-attempt"/name,data)
        for name,pin in paired_pins.items():
            item=lookup["retained-v12-paired-attempt/"+name]
            req(not item.is_dir() and not item.flag_bits&1 and stat.S_IFMT(item.external_attr>>16) in (0,stat.S_IFREG) and item.file_size==pin[0],
                "different previous actual V12 paired graph member")
            data=z.read(item);req((len(data),sha(data))==pin,"different previous actual V12 paired graph member bytes")
            nd.emit(proof/"retained-v12-paired-attempt"/name,data)
        for name,pin in graph_pins.items():
            item=lookup["retained-v11-graph-attempt/"+name]
            req(not item.is_dir() and not item.flag_bits&1 and stat.S_IFMT(item.external_attr>>16) in (0,stat.S_IFREG) and item.file_size==pin[0],
                "different previous actual V11 graph member")
            data=z.read(item);req((len(data),sha(data))==pin,"different previous actual V11 graph member bytes")
            nd.emit(proof/"retained-v11-graph-attempt"/name,data)
        for name,pin in prior_pins.items():
            item=lookup["retained-v11-attempt/"+name]
            req(not item.is_dir() and not item.flag_bits&1 and stat.S_IFMT(item.external_attr>>16) in (0,stat.S_IFREG) and item.file_size==pin[0],
                "different previous actual V11 physical member")
            data=z.read(item);req((len(data),sha(data))==tuple(pin),"different previous actual V11 member bytes")
            nd.emit(proof/"retained-v11-attempt"/name,data)
    previous_graph=proof/"retained-v11-graph-attempt"
    graph_status=nd.object_json(nd.raw(previous_graph/"translation.status.json"))
    req(graph_status["exit"]==2 and graph_status["stdout_sha256"]==sha(nd.raw(previous_graph/"translation.stdout"))
        and graph_status["stderr_sha256"]==sha(nd.raw(previous_graph/"translation.stderr")),
        "different retained previous actual graph translation process")
    prior_graph=nd.object_json(nd.raw(previous_graph/"ACTUAL-V11-BOUNDARY-REFUSAL.json"))
    req(prior_graph["schema"]=="go2rust-owned-archive-cut-refusal/v1" and prior_graph["stage"]=="instance_graph_observation"
        and prior_graph["instance_graph"]["status"]=="partial_source_graph_refused"
        and prior_graph["instance_graph"]["expanded_instances"]==0
        and len(prior_graph["instance_graph"]["observed_instances"])==44
        and "github.com/klauspost/compress/internal/cpuinfo#x86extensions" in prior_graph["instance_graph"]["failure"],
        "different retained previous actual startup/instance graph refusal")
    req(nd.object_json(nd.raw(previous_graph/"RESULT.json"))["status"]=="TRANSLATION_REFUSED","different retained actual graph result")
    previous_paired=proof/"retained-v12-paired-attempt"
    paired_status=nd.object_json(nd.raw(previous_paired/"translation.status.json"))
    req(paired_status["exit"]==2 and paired_status["stdout_sha256"]==sha(nd.raw(previous_paired/"translation.stdout"))
        and paired_status["stderr_sha256"]==sha(nd.raw(previous_paired/"translation.stderr")),
        "different exact previous actual V12 paired process")
    paired=nd.object_json(nd.raw(previous_paired/"ACTUAL-V11-BOUNDARY-REFUSAL.json"))
    req(paired["schema"]=="go2rust-owned-archive-cut-refusal/v1" and paired["stage"]=="instance_graph_observation"
        and paired["instance_graph"]["status"]=="partial_source_graph_refused"
        and paired["instance_graph"]["expanded_instances"]==10 and len(paired["instance_graph"]["observed_instances"])==57
        and "github.com/pierrec/lz4/v4/internal/lz4block#cpuHasAVX2" in paired["instance_graph"]["failure"]
        and paired["entry_only_graph"]["status"]=="complete_source_graph_observation_not_execution"
        and paired["entry_only_graph"]["expanded_instances"]==11 and not paired["entry_only_graph"]["startup_roots_queued"]
        and not paired["entry_only_source_refusals"] and len(paired["entry_only_single_view_sources"]["observations"])==2,
        "different exact previous actual whole/entry source observation")
    req(nd.object_json(nd.raw(previous_paired/"RESULT.json"))["status"]=="TRANSLATION_REFUSED",
        "different previous exact paired V12 result")
    previous_four=proof/"retained-v12-four-entry-attempt"
    four_status=nd.object_json(nd.raw(previous_four/"translation.status.json"))
    req(four_status["exit"]==2 and four_status["stdout_sha256"]==sha(nd.raw(previous_four/"translation.stdout"))
        and four_status["stderr_sha256"]==sha(nd.raw(previous_four/"translation.stderr")),
        "different exact previous actual V12 four-entry process")
    four=nd.object_json(nd.raw(previous_four/"ACTUAL-V11-BOUNDARY-REFUSAL.json"))
    req(four["schema"]=="go2rust-owned-archive-cut-refusal/v1" and four["stage"]=="instance_graph_observation"
        and four["instance_graph"]["status"]=="partial_source_graph_refused"
        and four["instance_graph"]["expanded_instances"]==20 and len(four["instance_graph"]["observed_instances"])==68
        and "golang.org/x/sys/cpu#runtime_getAuxv" in four["instance_graph"]["failure"]
        and four["instance_graph"]["startup_adapters_selected"]==4
        and len(four["instance_graph"]["startup_adapter_source_operands_observed"])==4
        and len(four["instance_graph"]["startup_adapters_interned"])==4
        and not four["instance_graph"]["startup_adapters_observed"]
        and four["entry_only_graph"]["status"]=="complete_source_graph_observation_not_execution"
        and four["entry_only_graph"]["expanded_instances"]==11 and not four["entry_only_graph"]["startup_roots_queued"]
        and four["entry_only_ir"]["status"]=="complete_entry_cfg_observation_not_execution"
        and four["entry_only_ir"]["blocks"]==74 and four["entry_only_ir"]["operations"]==444
        and len(four["entry_only_ir"]["frames"])==4 and not four["entry_only_source_refusals"]
        and len(four["entry_only_readonly_consumer_ir"])==1 and four["entry_only_readonly_consumer_ir"][0]["status"]=="refused"
        and "actual checked readonly source/parameter rejoin" in four["entry_only_readonly_consumer_ir"][0]["detail"],
        "different previous exact four-entry source/IR and startup observation")
    req(nd.object_json(nd.raw(previous_four/"RESULT.json"))["status"]=="TRANSLATION_REFUSED",
        "different previous exact four-entry result")
    previous_v13=proof/"retained-v13-attempt"
    v13_status=nd.object_json(nd.raw(previous_v13/"translation.status.json"))
    v13_stderr=nd.raw(previous_v13/"translation.stderr")
    req(v13_status["exit"]==2 and v13_status["stdout_sha256"]==sha(nd.raw(previous_v13/"translation.stdout"))
        and v13_status["stderr_sha256"]==sha(v13_stderr),"different exact previous actual V13 compiler process")
    v13_stop=nd.object_json(nd.raw(previous_v13/"STOP.json"))
    req(v13_stop=={"phase":"actual_original_archived_owned_cut_ordinary_translation",
        "reason":"entry-only handle IR without actual provisional source graph","translation_launched":True},
        "different actual previous V13 host-only validation stop")
    v13_outer=[]
    for line in v13_stderr.splitlines():
        try:row=nd.object_json(line)
        except (ValueError,TypeError):continue
        if isinstance(row,dict) and set(row)=={"code","path","line","column","detail"} and isinstance(row["detail"],str):
            v13_outer.append(row)
    req(len(v13_outer)==1,"missing exact previous actual structured CLI refusal")
    v13_boundary_raw=v13_outer[0]["detail"].encode("utf-8")
    v13=nd.object_json(v13_boundary_raw)
    req(v13["schema"]=="go2rust-owned-archive-cut-refusal/v1" and v13["stage"]=="instance_graph_observation"
        and v13["emission"]=="refused_before_terminal_or_ir_grant"
        and v13["instance_graph"]["status"]=="partial_source_graph_refused"
        and v13["instance_graph"]["expanded_instances"]==48 and len(v13["instance_graph"]["observed_instances"])==89
        and "Syscall6" in v13["instance_graph"]["failure"]
        and v13["entry_only_graph"]["status"]=="complete_source_graph_observation_not_execution"
        and v13["entry_only_graph"]["expanded_instances"]==11 and v13["entry_only_ir"]["blocks"]==74
        and v13["entry_only_ir"]["operations"]==444
        and v13["entry_only_handle_ir"]["status"]=="checked_disposable_entry_handle_ir_observer_only"
        and v13.get("entry_only_provisional_dynamic") is None
        and any("unexpected actual checked dynamic source call" in x for x in v13["entry_only_ir_refusals"])
        and len(v13["entry_only_readonly_consumer_ir"])==1 and v13["entry_only_readonly_consumer_ir"][0]["status"]=="refused"
        and "actual unsupported consumer projected load" in v13["entry_only_readonly_consumer_ir"][0]["detail"],
        "different measured exact previous V13 source/IR/registration frontier")
    selected_v13=nd.object_json(nd.raw(previous_v13/"actual-v11-selected-diagnostics.json"))
    req(selected_v13["normal_failure"]==selected_v13["global_failure"]==v13_outer[0],
        "different previous actual V13 selected diagnostic join")
    # Preserve exact original JSON detail bytes directly from the actual
    # retained CLI stderr, not a synthetic reserialized boundary.
    nd.emit(previous_v13/"ACTUAL-BOUNDARY-DETAIL-RAW.json",v13_boundary_raw)
    previous_dynamic=proof/"retained-v13-dynamic-attempt"
    dynamic_status=nd.object_json(nd.raw(previous_dynamic/"translation.status.json"))
    req(dynamic_status["exit"]==2 and dynamic_status["stdout_sha256"]==sha(nd.raw(previous_dynamic/"translation.stdout"))
        and dynamic_status["stderr_sha256"]==sha(nd.raw(previous_dynamic/"translation.stderr")),
        "different exact previous actual V13 dynamic process")
    prior_dynamic=nd.object_json(nd.raw(previous_dynamic/"ACTUAL-V11-BOUNDARY-REFUSAL.json"))
    pd=prior_dynamic["entry_only_provisional_dynamic"]
    req(prior_dynamic["schema"]=="go2rust-owned-archive-cut-refusal/v1"
        and prior_dynamic["stage"]=="instance_graph_observation" and prior_dynamic["emission"]=="refused_before_terminal_or_ir_grant"
        and prior_dynamic["instance_graph"]["expanded_instances"]==48 and len(prior_dynamic["instance_graph"]["observed_instances"])==89
        and "Syscall6" in prior_dynamic["instance_graph"]["failure"]
        and prior_dynamic["entry_only_graph"]["status"]=="complete_source_graph_observation_not_execution"
        and prior_dynamic["entry_only_handle_ir"]["status"]=="checked_disposable_entry_handle_ir_observer_only"
        and len(prior_dynamic["entry_only_readonly_consumer_ir"])==1
        and prior_dynamic["entry_only_readonly_consumer_ir"][0]["status"]=="checked_entry_readonly_consumer_ir_only"
        and pd["status"]=="actual_provisional_dynamic_entry_cfg_bound_not_executable"
        and pd["graph"]["expanded_instances"]==22 and len(pd["graph"]["observed_instances"])==22
        and pd["ir"]["status"]=="complete_entry_cfg_observation_not_execution"
        and pd["ir"]["blocks"]==84 and pd["ir"]["operations"]==476 and len(pd["ir"]["frames"])==8
        and len(pd["provisional_checked_hand_shells"])==13 and len(pd["methods"])==9 and len(pd["sites"])==7
        and len(pd["opaque_builtin_error_interface_sites"])==2
        and pd["owner_terminal_type"]==29 and pd["child_terminal_type"]==6
        and prior_dynamic["entry_only_ir_refusals"]==["different actual provisional direct internal view dispatch"]*2
        and not prior_dynamic.get("entry_only_single_view_ir"),
        "different measured exact previous V13 provisional dynamic/readonly observation")
    req(nd.object_json(nd.raw(previous_dynamic/"RESULT.json"))["status"]=="TRANSLATION_REFUSED",
        "different prior diagnostic-only V13 result")
    previous_emission=proof/"retained-library-emission-refusal"
    emission_status=nd.object_json(nd.raw(previous_emission/"translation.status.json"))
    emission_stderr=nd.raw(previous_emission/"translation.stderr")
    emission_outer=nd.object_json(emission_stderr)
    emission_raw=nd.raw(previous_emission/"ACTUAL-COMPILE-ONLY-LIBRARY-REFUSAL-DETAIL-RAW.json")
    req(emission_status["exit"]==2 and nd.raw(previous_emission/"translation.stdout")==b""
        and emission_status["stdout_sha256"]==sha(nd.raw(previous_emission/"translation.stdout"))
        and emission_status["stderr_sha256"]==sha(emission_stderr)
        and emission_outer==nd.object_json(nd.raw(previous_emission/"ACTUAL-COMPILE-ONLY-LIBRARY-REFUSAL.json"))
        and emission_outer["code"]=="typed-ir-owned-library"
        and emission_outer["detail"].encode("utf-8")==emission_raw,
        "different exact prior actual private library translation refusal bytes")
    emission_refusal=nd.object_json(emission_raw)
    es=emission_refusal["source_observation"]
    ed=es["entry_only_provisional_dynamic"]
    views=es["entry_only_single_view_ir"]
    req(emission_refusal["schema"]=="go2rust-archived-owned-library-refusal/v1"
        and emission_refusal["stage"]=="rust_library_emission"
        and emission_refusal["failure"]=="typed memory: indexed descriptor is not a slice or array value"
        and emission_refusal["emission"]=="refused_no_private_library_output"
        and not es.get("instance_graph") and not es["entry_only_source_refusals"] and not es["entry_only_ir_refusals"]
        and es["entry_only_readonly_consumer_ir"][0]["status"]=="checked_entry_readonly_consumer_ir_only"
        and es["entry_only_handle_ir"]["status"]=="checked_disposable_entry_handle_ir_observer_only"
        and ed["status"]=="actual_provisional_dynamic_entry_cfg_bound_not_executable"
        and len(ed["methods"])==9 and len(ed["sites"])==7 and len(ed["provisional_checked_hand_shells"])==13
        and len(ed["opaque_builtin_error_interface_sites"])==2
        and len(views)==2 and all(x["policy"]=="entry-only-disposable-source-and-ir-nil-copy-observation-not-execution"
            and x["outside_discharged"]==0 and x["copy_append_site"] and x["copy_view_site"] for x in views)
        and {x["copy_append_site"]["declaration"] for x in views}
            =={"go.method/v1:treedb.dev/internal/tree#Iterator.KeyCopy","go.method/v1:treedb.dev/internal/tree#Iterator.ValueCopy"},
        "different exact actual source/IR passed and measured prior library renderer refusal")
    req(nd.object_json(nd.raw(previous_emission/"RESULT.json"))["status"]=="LIBRARY_TRANSLATION_REFUSED",
        "different previous actual private library emission refusal result")
    prev=proof/"retained-v11-attempt"
    req(nd.raw(prev/"EXACT-ORIGINAL-HAND-ASSETS.json")==nd.raw(proof/"EXACT-ORIGINAL-HAND-ASSETS.json")
        and nd.raw(prev/"RETAINED-SOURCE-REJOIN.json")==nd.raw(proof/"RETAINED-SOURCE-REJOIN.json"),
        "different exact prior original source/candidate hand/native custody")
    for tag,code in (("author",0),("translation",2)):
        status=nd.object_json(nd.raw(prev/(tag+".status.json")))
        req(status["exit"]==code and status["stdout_sha256"]==sha(nd.raw(prev/(tag+".stdout")))
            and status["stderr_sha256"]==sha(nd.raw(prev/(tag+".stderr"))),"different previous actual process status")
    req(nd.object_json(nd.raw(prev/"RESULT.json"))["status"]=="TRANSLATION_REFUSED","different previous actual boundary result")
    report=proof/"actual-v11-author-report.json";nd.emit(report,nd.raw(prev/"actual-v11-author-report.json"))
    manifest=stage/"adapters.json";data=nd.raw(prev/"actual-v11-manifest.json")
    old_stage_mode=stat.S_IMODE(stage.lstat().st_mode);stage.chmod(old_stage_mode|stat.S_IWUSR)
    try:
        req(not os.path.lexists(manifest),"candidate manifest already exists")
        nd.emit(manifest,data);manifest.chmod(0o444)
        expected[manifest.relative_to(root).as_posix()]={"bytes":len(data),"sha256":sha(data)}
        nd.emit(proof/"actual-v11-manifest.json",data)
    finally:stage.chmod(old_stage_mode)
    check_source()
    result=types.SimpleNamespace(returncode=nd.object_json(nd.raw(prev/"author.status.json"))["exit"])
    req(nd.effective(proof,"go-env-after-retained-author",go,root,env)==profile,"different actual retained Go profile")
    authored=nd.object_json(nd.raw(report))
    req(authored["schema"]=="go2rust-owned-archive-cut-author-report/v1" and isinstance(authored["operations"],list)
        and isinstance(authored["startup"],list) and isinstance(authored["refusals"],list),"different actual checked archive author report")
    intent_doc=nd.object_json(intent_data)
    specs={x["id"]:x for x in intent_doc["adapters"]}
    rows=authored["operations"];seen=set()
    for row in rows:
        ident=row["id"];spec=specs.get(ident)
        req(spec is not None and ident not in seen and row["owner"]==spec["owner"] and row["function"]==spec["function"]
            and row["status"] in ("checked_source_abi_shape_only","refused","not_probed_source_acquisition_refused") and isinstance(row.get("detail",""),str),"different exact requested operation row")
        seen.add(ident)
        if row.get("source") is not None:
            actual_source=row["source"]
            req(all(actual_source[k]==spec[k] for k in ("id","function","go_file","go_sha256","declaration_sha256","body_sha256")),
                "different actual rejoined original declaration source row")
        if row["status"]=="checked_source_abi_shape_only":
            req(row.get("source") is not None and re.fullmatch(r"[0-9a-f]{64}",row.get("abi_sha256","")) is not None,
                "missing actual checked source/ABI receipt")
        elif row["status"]=="not_probed_source_acquisition_refused":
            req(row.get("source") is None and not row.get("abi_sha256"),"unprobed source row carries fake source/ABI")
    req(seen==set(specs),"missing independently requested operation in actual author report")
    startup=authored["startup"]
    if startup:
        checked=[x for x in startup if x["status"]=="checked_roster_not_execution_authority"]
        opaque=[x for x in startup if x["status"]=="opaque_export_startup_unprobed"]
        req(len(startup)==168 and len({x["package"] for x in startup})==168 and len(checked)==54 and len(opaque)==114
            and sum(x["checked_initializers"] for x in checked)==384 and sum(x["explicit_init_functions"] for x in checked)==8
            and all(x["checked_initializers"]==x["explicit_init_functions"]==0 for x in opaque),
            "different actual previously checked original startup roster; no execution authority")
    else:
        req(bool(authored["refusals"]) and all(x["status"]=="not_probed_source_acquisition_refused" for x in rows),
            "missing explicit global source acquisition refusal and unprobed roster")
    if not manifest.exists():
        # Exact measured source-stage refusal is valuable, but no IR,
        # generated output, startup authorization or caller parity follows.
        req(not authored.get("manifest_sha256") and bool(authored["refusals"]) and result.returncode==1,"different actual source-only refusal")
        nd.emit_json(proof/"RESULT.json",{"status":"AUTHOR_REFUSED","schema":"treedb-original-v11-owned-hybrid-attempt/v1",
            "actual_author_report":nd.record(report),"actual_requested_operations":len(specs),"rust_emitted":False,
            "native_reexecution":False,"original_source_rejoined":True,"provider_grant":False})
        return
    req(result.returncode==0 and not authored["refusals"] and all(x["status"]=="checked_source_abi_shape_only" for x in rows) and authored.get("manifest_sha256")==sha(nd.raw(manifest)),"different exact actual manifest author result")
    m=nd.object_json(nd.raw(manifest))
    actual={x["id"]:x for x in m["adapters"]}
    req(m["schema"]=="go2rust-manual-adapters/v11" and m["source_policy"]=="ordinary-archived-owned-cut-v1"
        and len(actual)==len(m["adapters"])==len(specs) and set(actual)==set(specs),"different actual V11 manifest operation roster")
    for ident,spec in specs.items():
        row=actual[ident]
        req(all(row[k]==spec[k] for k in spec if k!="abi_sha256") and re.fullmatch(r"[0-9a-f]{64}",row["abi_sha256"]) is not None,
            "different exact checked source/operation policy for "+ident)
    PHASE="stage_explicit_v12_startup_supplement_preserving_v11"
    startup_raw=nd.raw(repo/STARTUP_SUPPLEMENT_PATH,digest=STARTUP_SUPPLEMENT_SHA)
    startup_hand=nd.raw(repo/STARTUP_HAND_PATH,digest=STARTUP_HAND_SHA)
    lz4_hand=nd.raw(repo/STARTUP_LZ4_PATH,digest=STARTUP_LZ4_SHA)
    supplement=nd.object_json(startup_raw)
    req(supplement["schema"]=="go2rust-manual-adapters/v12"
        and supplement["source_policy"]=="ordinary-archived-owned-cut-with-startup-v1"
        and supplement["source_manifest_file"]=="adapters.json"
        and supplement["source_manifest_sha256"]==sha(nd.raw(manifest))
        and len(supplement["startup_adapters"])==4,"different exact explicit startup supplement")
    selected_startup={x["source"]["bodyless_id"]:x for x in supplement["startup_adapters"]}
    old_supplement=nd.object_json(nd.raw(previous_paired/"candidate-startup-assets/startup-adapters.json"))
    req(supplement["startup_adapters"][:2]==old_supplement["startup_adapters"] and len(selected_startup)==4
        and nd.raw(previous_paired/"candidate-startup-assets/startup-bmi-pair.rs")==startup_hand,
        "different retained exact two compressor startup rows/qualified hand bytes")
    req(all(x["source"]["root_kind"]=="explicit_init_function" and x["source"]["root_ordinal"]==0
        and x["source"]["bool_result_count"]==2
        and x["hand"]=={"rust_file":"startup-bmi-pair.rs","rust_sha256":STARTUP_HAND_SHA,"rust_symbol":"bmi_pair"}
        for x in supplement["startup_adapters"][:2]),"different exact prior startup source ABI/hand roster")
    req({x["source"]["root_ordinal"] for x in supplement["startup_adapters"][2:]}=={13,14}
        and {x["hand"]["rust_symbol"] for x in supplement["startup_adapters"][2:]}=={"avx2_available","prefetchw_available"}
        and all(x["source"]["root_kind"]=="variable_initializer" and x["source"]["bool_result_count"]==1
            and x["hand"]["rust_file"]=="startup-lz4-capabilities.rs" and x["hand"]["rust_sha256"]==STARTUP_LZ4_SHA
            for x in supplement["startup_adapters"][2:]),"different explicit new LZ4 startup source ABI/hand roster")
    registration_raw=nd.raw(repo/STARTUP_REGISTRATION_PATH,digest=STARTUP_REGISTRATION_SHA)
    registration=nd.object_json(registration_raw)
    req(registration["schema"]=="go2rust-manual-adapters/v13"
        and registration["source_policy"]=="ordinary-archived-owned-cut-with-startup-registrations-v1"
        and registration["startup_manifest_file"]=="startup-adapters.json"
        and registration["startup_manifest_sha256"]==sha(startup_raw)
        and len(registration["opaque_callable_registrations"])==1,"different explicit V13 opaque source registration")
    selected_registration=registration["opaque_callable_registrations"][0]
    req(selected_registration["package"]=="golang.org/x/sys/cpu"
        and selected_registration["bodyless_id"]=="go.func/v1:golang.org/x/sys/cpu#runtime_getAuxv"
        and selected_registration["global_id"]=="go.global/v1:golang.org/x/sys/cpu#getAuxvFn"
        and selected_registration["link_package"]=="runtime" and selected_registration["link_name"]=="getAuxv"
        and len(selected_registration["global_references"])==3,"different exact prior source-only opaque callable registration")
    req(nd.raw(previous_four/"candidate-startup-assets/startup-adapters.json")==startup_raw
        and nd.raw(previous_four/"candidate-startup-assets/startup-bmi-pair.rs")==startup_hand
        and nd.raw(previous_four/"candidate-startup-assets/startup-lz4-capabilities.rs")==lz4_hand,
        "different retained exact four startup rows and previously qualified hand bytes")
    req(nd.raw(previous_v13/"candidate-startup-assets/startup-adapters.json")==startup_raw
        and nd.raw(previous_v13/"candidate-startup-assets/startup-bmi-pair.rs")==startup_hand
        and nd.raw(previous_v13/"candidate-startup-assets/startup-lz4-capabilities.rs")==lz4_hand
        and nd.raw(previous_v13/"candidate-startup-assets/startup-registrations.json")==registration_raw,
        "different retained exact V13 registration and four qualified startup hand rows")
    unchanged=dict(expected)
    old_stage_mode=stat.S_IMODE(stage.lstat().st_mode);stage.chmod(old_stage_mode|stat.S_IWUSR)
    try:
        for name,raw_bytes in (("startup-adapters.json",startup_raw),("startup-bmi-pair.rs",startup_hand),("startup-lz4-capabilities.rs",lz4_hand),("startup-registrations.json",registration_raw)):
            p=stage/name;req(not os.path.lexists(p),"startup supplement overlaps prior source/hand input")
            nd.emit(p,raw_bytes);p.chmod(0o444)
            expected[p.relative_to(root).as_posix()]={"bytes":len(raw_bytes),"sha256":sha(raw_bytes)}
            nd.emit(proof/"candidate-startup-assets"/name,raw_bytes)
    finally:stage.chmod(old_stage_mode)
    req(all(expected[n]==v for n,v in unchanged.items()) and len(expected)==len(unchanged)+4
        and sha(nd.raw(manifest))==supplement["source_manifest_sha256"],"V12 changed prior original/source/hand manifest custody")
    check_source()
    startup_manifest=stage/"startup-adapters.json"
    cli_manifest=stage/"startup-registrations.json"
    nd.emit_json(proof/"EXACT-V12-STARTUP-SUPPLEMENT.json",{
        "retained_v11_manifest":nd.record(manifest),"explicit_v12_supplement":nd.record(startup_manifest),"explicit_v13_registration":nd.record(cli_manifest),
        "startup_hand":nd.record(stage/"startup-bmi-pair.rs"),"startup_lz4_hand":nd.record(stage/"startup-lz4-capabilities.rs"),"selected_source_adapter_ids":sorted(selected_startup),
        "native_reexecution":False,"source_or_startup_execution_authority":False})
    PHASE="stage_exact_compile_only_private_original_caller_library"
    library_raw=nd.raw(repo/LIBRARY_MANIFEST_PATH,digest=LIBRARY_MANIFEST_SHA)
    library_cargo=nd.raw(repo/LIBRARY_CARGO_PATH,digest=LIBRARY_CARGO_SHA)
    previous_library=proof/"retained-library-compile-stop"
    old_build=nd.object_json(nd.raw(previous_library/"compiler-build.status.json"))
    old_stop=nd.object_json(nd.raw(previous_library/"STOP.json"))
    old_error=nd.raw(previous_library/"compiler-build.stderr")
    req(old_build["exit"]==1 and nd.raw(previous_library/"compiler-build.stdout")==b""
        and old_build["stdout_sha256"]==sha(nd.raw(previous_library/"compiler-build.stdout"))
        and old_build["stderr_sha256"]==sha(old_error)
        and old_error==b"# example.invalid/go2rust/internal/compiler\ninternal/compiler/typed_ir_archived_owned_library_emitter.go:124:58: undefined: types\n"
        and old_stop=={"phase":"build_current_explicit_archive_owned_compiler",
            "reason":"failed actual native stage: compiler-build","translation_launched":False}
        and nd.raw(previous_library/"candidate-library-assets/library-adapters.json")==library_raw
        and nd.raw(previous_library/"candidate-library-assets/Cargo.library.toml")==library_cargo
        and nd.raw(previous_emission/"candidate-library-assets/library-adapters.json")==library_raw
        and nd.raw(previous_emission/"candidate-library-assets/Cargo.library.toml")==library_cargo,
        "different actual prior compile-only failures or exact unchanged current input")
    library=nd.object_json(library_raw)
    req(library["schema"]=="go2rust-archived-owned-library/v1"
        and library["source_policy"]=="compile-only-private-entry-no-startup-authority/v1"
        and library["resource_manifest_file"]=="adapters.json"
        and library["resource_manifest_sha256"]==sha(nd.raw(manifest))
        and library["cargo_library_manifest_file"]=="Cargo.library.toml"
        and library["cargo_library_manifest_sha256"]==sha(library_cargo)
        and library["nil_copy_maximum"]==67108864,"different explicit compile-only source/profile input")
    expected_hand={x["id"]:x for x in m["adapters"] if x["mode"]!="generated_method"}
    lib_ops={x["declaration"]:x for x in library["operations"]}
    req(len(lib_ops)==len(library["operations"])==13 and set(lib_ops)==set(expected_hand)
        and all(x["hand"]==expected_hand[k]["hand"] and x["checked_source_abi_sha256"]==expected_hand[k]["abi_sha256"]
            and x["state_access"] in ("construct_owner","owner_read","owner_read_derive","owner_retire","parent_read_child_read","parent_read_child_write","child_retire")
            for k,x in lib_ops.items()),"different actual retained declaration ABI/explicit hand library roster")
    old_stage_mode=stat.S_IMODE(stage.lstat().st_mode);stage.chmod(old_stage_mode|stat.S_IWUSR)
    try:
        for name,raw_bytes in (("library-adapters.json",library_raw),("Cargo.library.toml",library_cargo)):
            p=stage/name;req(not os.path.lexists(p),"compile-only input overlaps original source/hand")
            nd.emit(p,raw_bytes);p.chmod(0o444)
            expected[p.relative_to(root).as_posix()]={"bytes":len(raw_bytes),"sha256":sha(raw_bytes)}
            nd.emit(proof/"candidate-library-assets"/name,raw_bytes)
    finally:stage.chmod(old_stage_mode)
    check_source()
    lib_manifest=stage/"library-adapters.json"
    nd.emit_json(proof/"EXACT-COMPILE-ONLY-LIBRARY-INPUT.json",{
        "actual_original_v11":nd.record(manifest),"explicit_compile_only":nd.record(lib_manifest),
        "explicit_library_Cargo":nd.record(stage/"Cargo.library.toml"),"actual_hand_declarations":sorted(lib_ops),
        "retained_normal_original_refusal":nd.record(previous_dynamic/"ACTUAL-V11-BOUNDARY-REFUSAL.json"),
        "native_reexecution":False,"source_or_startup_execution_authority":False})
    req(nd.raw(proof/"EXACT-COMPILE-ONLY-LIBRARY-INPUT.json")==nd.raw(previous_library/"EXACT-COMPILE-ONLY-LIBRARY-INPUT.json")
        ==nd.raw(previous_emission/"EXACT-COMPILE-ONLY-LIBRARY-INPUT.json"),
        "different exact previously staged compile-only reader/manifest/physical source custody")

    PHASE="rejoin_actual_previous_private_library_rust_build_and_projected_startup_without_reexecution"
    retained_build=proof/"retained-actual-private-library-rust-build"
    with zipfile.ZipFile(io.BytesIO(prior_combined_zip)) as z:
        prefix="retained-actual-private-library-rust-build/"
        rows=[x for x in z.infolist() if x.filename.startswith(prefix)]
        lookup={x.filename[len(prefix):]:x for x in rows}
        req(len(rows)==len(lookup)==61,"different retained prior actual library D/R raw archive member census")
        for row in rows:
            name=row.filename[len(prefix):]
            req(name and not name.startswith("/") and ".." not in Path(name).parts and not row.is_dir()
                and not row.flag_bits&1 and stat.S_IFMT(row.external_attr>>16) in (0,stat.S_IFREG)
                and 0<=row.file_size<=64*1024*1024,"different exact prior Rust build archive member")
            data=z.read(row);req(len(data)==row.file_size,"different actual prior Rust build member size")
            nd.emit(retained_build/name,data)
    previous_build=nd.object_json(nd.raw(retained_build/"RESULT.json",1196,"6c9da133e3dcfb1d2adc36cca131dbf023a96c060ef0446bdecd23251fa25755"))
    prior_library=proof/"retained-actual-private-library"
    req(previous_build["schema"]=="original-generated-archived-owned-library-offline-build/v1"
        and previous_build["status"]=="PASS" and previous_build["actual_library_compiled"] is True
        and previous_build["original_runtime_parity"] is False and previous_build["native_reexecution"] is False
        and previous_build["new_dependency_acquisition"] is False and previous_build["runnable_entrypoint"] is False
        and previous_build["rust_runtime_executed"] is False and previous_build["source_startup_execution_authority"] is False
        and previous_build["actual_emitted_census_sha256"]=="c4b80ac88847f7d9cdace32e1bb11139c1dca0136273d5476cf6cf76387d279c"
        and nd.raw(retained_build/"ACTUAL-EMITTED-LIBRARY-CENSUS.json")==nd.raw(prior_library/"GENERATED-LIBRARY-PHYSICAL-CENSUS.json"),
        "different actual retained private library source and D/R custody")
    for mode_row,mode in zip(previous_build["profiles"],("debug","release")):
        dep=nd.raw(retained_build/(mode+"-library.d"))
        status=nd.object_json(nd.raw(retained_build/(mode+"-library-build.status.json")))
        linked=nd.object_json(nd.raw(retained_build/(mode+"-actual-linked-library-source.json")))["generated"]
        req(mode_row["mode"]==mode and mode_row["actual_linked_generated_rust"]==46
            and mode_row["actual_dep_info"]=={"bytes":len(dep),"sha256":sha(dep)} and status["exit"]==0
            and set(linked)=={n for n in actual_census if n.endswith(".rs")} and all(linked[n]==actual_census[n] for n in linked),
            "different exact retained actual D/R linked source/build evidence")
    req(len(previous_build["profiles"])==2,"different exact two retained private library builds")
    projected_dir=proof/"retained-actual-projected-startup"
    with zipfile.ZipFile(io.BytesIO(prior_combined_zip)) as z:
        prefix="retained-actual-projected-startup/"
        rows=[x for x in z.infolist() if x.filename.startswith(prefix)]
        lookup={x.filename[len(prefix):]:x for x in rows}
        req(len(rows)==len(lookup)==5 and {"PREVIOUS-ACTUAL.zip","RESULT.json"}<=set(lookup),"different exact retained prior projected source/CFG raw custody")
        for name,pin in (("PREVIOUS-ACTUAL.zip",(43909813,"c76d6a3eee6c358cf5c760b36185a799f197ff02ce6cafbec54e054a541941e7")),
            ("RESULT.json",(2026,"f431d3ab4aeb14c1dd689c934b28ce74bb15cb87b2d0f2871826d0821cb0f82d"))):
            zi=lookup[name]
            req(not zi.is_dir() and not zi.flag_bits&1 and stat.S_IFMT(zi.external_attr>>16) in (0,stat.S_IFREG) and zi.file_size==pin[0],
                "different exact prior projected source/CFG member")
            data=z.read(zi);req((len(data),sha(data))==pin,"different exact prior projected source/CFG member bytes")
            nd.emit(projected_dir/name,data)
    retained_projection=nd.object_json(nd.raw(projected_dir/"RESULT.json"))
    req(retained_projection["schema"]=="treedb-original-startup-projected-source-cfg-retained/v1"
        and retained_projection["status"]=="PASS_RETAINED_ACTUAL_SOURCE_OBSERVATION"
        and retained_projection["prior_zip"]=={"bytes":43909813,"sha256":"c76d6a3eee6c358cf5c760b36185a799f197ff02ce6cafbec54e054a541941e7","members":125}
        and retained_projection["execution_or_omission_authority"] is False,
        "different exact prior artifact-only projected source/CFG proof")
    with zipfile.ZipFile(io.BytesIO(nd.raw(projected_dir/"PREVIOUS-ACTUAL.zip"))) as z:
        rows=z.infolist();lookup={x.filename:x for x in rows}
        req(len(rows)==len(lookup)==125,"different exact projected actual source/CFG archive census")
        for name,pin in (("PROJECTED-STARTUP-RESULT.json",(704512,"527818fc60f4748a1c5354e5d87e96844677daab25ebc7136c18f76fb8b23c52")),
            ("ACTUAL-V11-BOUNDARY-REFUSAL.json",(1422606,"ddab74cdd8a0cfce024b88076a20f1556c4bea4c6265ef83053ffd40b182ee07")),
            ("actual-v11-selected-diagnostics.json",(36240304,"94da714a5ce56797602725228dc47a52e3a8cb2cf08afed385a2f7b8c6e1a34d"))):
            zi=lookup[name]
            req(not zi.is_dir() and not zi.flag_bits&1 and stat.S_IFMT(zi.external_attr>>16) in (0,stat.S_IFREG) and zi.file_size==pin[0],
                "different exact projected startup source observation raw member")
            data=z.read(zi);req((len(data),sha(data))==pin,"different exact projected startup source raw bytes")
            nd.emit(projected_dir/name,data)
    prior_projection=nd.object_json(nd.raw(projected_dir/"PROJECTED-STARTUP-RESULT.json"))
    req(prior_projection["schema"]=="treedb-original-startup-projected-source-cfg/v1"
        and prior_projection["status"]=="ACTUAL_NONEMITTING_SOURCE_OBSERVATION_ATTEMPT"
        and prior_projection["native_reexecution"] is False and prior_projection["manifest_author_reexecution"] is False
        and prior_projection["execution_or_omission_authority"] is False
        and prior_projection["projected"]["root_scope"]=="projected_source_demand_all_startup_roots_no_execution_authority"
        and "asmCpuid" in prior_projection["projected"]["failure"]
        and prior_projection["retained_cfg_preview"]["status"]=="actual_retained_startup_cfg_observation_no_execution_or_omission_authority"
        and {x["global_id"] for x in prior_projection["retained_cfg_preview"]["actual_original_initializer_stores"]}
            =={"go.global/v1:treedb.dev/cmd/readonly_full_probe#liveKeys","go.global/v1:treedb.dev/readonly#ErrClosed"},
        "different retained separately actual projected startup and two visible stores; no execution authority")
    PHASE="stage_exact_explicit_combined_source_ir_candidate"
    combined_raw=nd.raw(repo/COMBINED_MANIFEST_PATH,digest=COMBINED_MANIFEST_SHA)
    req(nd.raw(prior_combined/"combined-adapters.json")==combined_raw,"different exact actual previous combined input")
    combined=nd.object_json(combined_raw)
    req(combined=={"schema":"go2rust-archived-owned-combined-candidate/v1",
        "source_policy":"original-caller-retained-startup-combined-observation-no-execution/v1",
        "library_manifest_file":"library-adapters.json","library_manifest_sha256":sha(library_raw),
        "registration_manifest_file":"startup-registrations.json","registration_manifest_sha256":sha(nd.raw(cli_manifest))},
        "different explicit combined original immutable input envelope")
    old_stage_mode=stat.S_IMODE(stage.lstat().st_mode);stage.chmod(old_stage_mode|stat.S_IWUSR)
    try:
        combined_manifest=stage/"combined-adapters.json"
        req(not os.path.lexists(combined_manifest),"combined input overlaps previously checked original/hand source")
        nd.emit(combined_manifest,combined_raw);combined_manifest.chmod(0o444)
        expected[combined_manifest.relative_to(root).as_posix()]={"bytes":len(combined_raw),"sha256":sha(combined_raw)}
        nd.emit(proof/"candidate-combined-assets/combined-adapters.json",combined_raw)
    finally:stage.chmod(old_stage_mode)
    check_source()
    nd.emit_json(proof/"EXACT-COMBINED-CANDIDATE-INPUT.json",{"input":nd.record(combined_manifest),
        "retained_actual_library_result":nd.record(prior_library/"RESULT.json"),
        "retained_actual_library_rust_result":nd.record(retained_build/"RESULT.json"),
        "retained_actual_projected_result":nd.record(projected_dir/"RESULT.json"),
        "retained_previous_combined_raw_refusal":nd.record(prior_combined/"ACTUAL-COMBINED-CANDIDATE-DETAIL-RAW.json"),
        "actual_original_v11":nd.record(manifest),"original_source_rejoined":True,"native_reexecution":False,
        "manifest_author_reexecution":False,"prior_library_reexecution":False,"prior_graph_reexecution":False})
    PHASE="stage_exact_retained_opaque_source_snapshot_and_material_candidate"
    snapshot=old["reader-proof/source.json"]
    req((len(snapshot),sha(snapshot))==(1287008,OPAQUE_SOURCE_SNAPSHOT_SHA)
        and nd.object_json(snapshot)["root"]==str(root),
        "different actual retained native source snapshot or physical restored original root")
    material_raw=nd.raw(repo/MATERIAL_MANIFEST_PATH,digest=MATERIAL_MANIFEST_SHA)
    material=nd.object_json(material_raw)
    req(material=={"schema":"go2rust-archived-owned-material-startup-candidate/v1",
        "source_policy":"original-caller-generated-source-value-startup-observation-no-execution/v1",
        "library_manifest_file":"library-adapters.json","library_manifest_sha256":sha(library_raw),
        "registration_manifest_file":"startup-registrations.json","registration_manifest_sha256":sha(nd.raw(cli_manifest)),
        "opaque_source_snapshot_file":"opaque-stock-source-snapshot.json","opaque_source_snapshot_sha256":sha(snapshot)},
        "different explicit immutable material startup source/opaque stock snapshot input")
    old_stage_mode=stat.S_IMODE(stage.lstat().st_mode);stage.chmod(old_stage_mode|stat.S_IWUSR)
    try:
        for name,data in (("opaque-stock-source-snapshot.json",snapshot),("material-startup-adapters.json",material_raw)):
            target=stage/name
            req(not os.path.lexists(target),"material source snapshot/input overlap")
            nd.emit(target,data);target.chmod(0o444)
            expected[target.relative_to(root).as_posix()]={"bytes":len(data),"sha256":sha(data)}
            nd.emit(proof/"candidate-material-assets"/name,data)
    finally:stage.chmod(old_stage_mode)
    material_manifest=stage/"material-startup-adapters.json"
    check_source()
    nd.emit_json(proof/"EXACT-MATERIAL-STARTUP-CANDIDATE-INPUT.json",{"input":nd.record(material_manifest),
        "opaque_stock_source_snapshot":nd.record(stage/"opaque-stock-source-snapshot.json"),
        "retained_actual_previous_combined_M2":nd.record(prior_material/"ACTUAL-COMBINED-CANDIDATE-DETAIL-RAW.json"),
        "retained_actual_previous_material":nd.record(previous_actual_material/"ACTUAL-COMBINED-CANDIDATE-DETAIL-RAW.json"),
        "original_source_rejoined":True,"native_reexecution":False,"manifest_author_reexecution":False,
        "prior_library_reexecution":False,"prior_graph_reexecution":False})
    PHASE="restore_exact_previously_authored_reviewed_v2_ownership_profile_no_reauthor"
    prior_raw,prior_outer=rejoin_provisional_original_startup_disposition(nd,actual_latest_material,material_raw,snapshot,retained_provisional_raw,retained_runnable_raw)
    selection_raw=nd.raw(repo/"testdata/typed_ir/treedb_readonly_original_owned_hybrid/reviewed-startup-selection.json",
        digest="bcdb45e47783918cf9f7c10d6feb0e1ecbb7d3524ee0969d7016c6b2fa32db36")
    selected_raw,selected_outer,remaining=selected_original_startup_disposition(nd,proof,prior_raw,actual_provisional_detail_raw,selection_raw,material_raw,snapshot)
    req(remaining==164,"different exact explicit reviewed 53 candidates plus one checked builtin pseudo owner and remaining unresolved count")
    req(selection_raw==prior_v2_selection,"different existing exact prior reviewed 53/builtin selection bytes")
    provisional_raw,runnable_raw,native_result_raw,native_process_raw=rejoin_explicit_language_runtime_bootstrap_profile(nd,old,selected_raw,selected_outer,
        prior_v2_manifest_raw,prior_v2_wrapper_raw,prior_v2_native_result,prior_v2_native_process)
    nd.emit(proof/"candidate-runnable-assets/reviewed-startup-selection.json",selection_raw)
    old_stage_mode=stat.S_IMODE(stage.lstat().st_mode);stage.chmod(old_stage_mode|stat.S_IWUSR)
    try:
        for name,data in (("startup-disposition.json",provisional_raw),("runnable-adapters.json",runnable_raw),
            ("native-reference-result.json",native_result_raw),("native-reference-process-receipt.json",native_process_raw)):
            target=stage/name
            req(not os.path.lexists(target),"explicit reviewed v2 ownership profile input overlap")
            nd.emit(target,data);target.chmod(0o444)
            expected[target.relative_to(root).as_posix()]={"bytes":len(data),"sha256":sha(data)}
            nd.emit(proof/"candidate-runnable-assets"/name,data)
    finally:stage.chmod(old_stage_mode)
    runnable_manifest=stage/"runnable-adapters.json";check_source()
    req(prior_v2_input=={"input":nd.record(runnable_manifest),
        "disposition":nd.record(stage/"startup-disposition.json"),"opaque_stock_source_snapshot":nd.record(stage/"opaque-stock-source-snapshot.json"),
        "native_reference_result":nd.record(stage/"native-reference-result.json"),
        "native_reference_process_receipt":nd.record(stage/"native-reference-process-receipt.json"),
        "actual_original_material":nd.record(latest_material_dir/"ACTUAL-COMBINED-CANDIDATE-DETAIL-RAW.json"),
        "actual_prior_provisional_detail":nd.record(retained_actual_provisional/"ACTUAL-RUNNABLE-OWNERSHIP-DETAIL-RAW.json"),
        "exact_reviewed_selection":nd.record(proof/"candidate-runnable-assets/reviewed-startup-selection.json"),
        "explicit_reviewed_candidate_ids":53,"explicit_checked_builtin_pseudo_owners":1,"explicit_unresolved_remaining":remaining,
        "original_source_rejoined":True,"native_reexecution":False,"manifest_author_reexecution":False,
        "prior_graph_reexecution":False,"prior_library_reexecution":False,"provisional_ownership_only":True},
        "different exact previously authored v2 startup profile physical input receipt")
    nd.emit(proof/"EXACT-REVIEWED-V2-RUNNABLE-INPUT.json",prior_v2_input_raw)
    PHASE="stage_exact_explicit_observer_only_experiment_wrapper"
    observer_raw=nd.raw(repo/"testdata/typed_ir/treedb_readonly_original_owned_hybrid/observer-only-adapters.json",
        digest="59870acbb86cd26b35a24ffcc9289b1bb9e5952ca3ca589bf3496092e32f6951")
    observer=nd.object_json(observer_raw);prior_wrapper=nd.object_json(runnable_raw)
    expected_observer=dict(prior_wrapper)
    expected_observer["schema"]="go2rust-archived-owned-observer-only-experiment/v1"
    expected_observer["source_policy"]="bounded-readonly-observer-selected-generated-startup-unentered-not-executed/v1"
    req(observer==expected_observer,"different new explicit observer-only wrapper or previous V2 identity/hand inputs")
    old_stage_mode=stat.S_IMODE(stage.lstat().st_mode);stage.chmod(old_stage_mode|stat.S_IWUSR)
    try:
        observer_manifest=stage/"observer-only-adapters.json"
        req(not os.path.lexists(observer_manifest),"observer-only explicit input overlap")
        nd.emit(observer_manifest,observer_raw);observer_manifest.chmod(0o444)
        expected[observer_manifest.relative_to(root).as_posix()]={"bytes":len(observer_raw),"sha256":sha(observer_raw)}
        nd.emit(proof/"candidate-observer-only-assets/observer-only-adapters.json",observer_raw)
    finally:stage.chmod(old_stage_mode)
    req(observer_raw==nd.raw(previous_observer/"candidate-observer-only-assets/observer-only-adapters.json"),"different exact previously attempted observer-only wrapper bytes")
    check_source()
    nd.emit_json(proof/"EXACT-OBSERVER-ONLY-INPUT.json",{"input":nd.record(observer_manifest),
        "prior_v2_all_row_identity_custody":nd.record(stage/"startup-disposition.json"),
        "native_reference_result":nd.record(stage/"native-reference-result.json"),
        "native_reference_process_receipt":nd.record(stage/"native-reference-process-receipt.json"),
        "actual_prior_final_strict_detail":nd.record(last_strict/"ACTUAL-RUNNABLE-OWNERSHIP-DETAIL-RAW.json"),
        "original_source_rejoined":True,"native_reexecution":False,"manifest_author_reexecution":False,
        "prior_graph_reexecution":False,"prior_library_reexecution":False,"prior_v2_profile_reauthored":False,
        "observer_only_experiment":True,"original_unentered_startup_executed":False,"universal_original_startup_equivalence":False})
    req(nd.raw(proof/"EXACT-OBSERVER-ONLY-INPUT.json")==nd.raw(previous_observer/"EXACT-OBSERVER-ONLY-INPUT.json"),"different exact previous actual observer-only physical input receipt")
    PHASE="retain_exact_prior_actual_observer_runtime_no_replay"
    baseline_runtime=proof/"retained-actual-baseline-observer-runtime"
    with zipfile.ZipFile(io.BytesIO(nd.raw(a.prior_runtime_artifact,9975659,"e06bc0b291d4c8a29b085d495da4f7878878676aa027bfe8a9562cd1e95caa8e"))) as z:
        rr=z.infolist();rm={x.filename:x for x in rr}
        req(len(rr)==len(rm)==99,"different previous actual observer-only runtime raw archive roster")
        runtime_roster={}
        for name,member in rm.items():
            req(name and not name.startswith("/") and ".." not in Path(name).parts and not member.is_dir()
                and not member.flag_bits&1 and stat.S_IFMT(member.external_attr>>16) in (0,stat.S_IFREG),"different actual prior runtime regular raw member")
            data=z.read(member);req(len(data)==member.file_size,"different actual prior runtime raw member length")
            runtime_roster[name]={"bytes":len(data),"sha256":sha(data)}
        raw_digest=sha("".join(f"{n} {p['bytes']} {p['sha256']}\n" for n,p in sorted(runtime_roster.items())).encode("utf-8"))
        req(raw_digest=="5c999b3833a5842e22eee7cb0b86b9304ec33fa38c37c6d527838d8f0ef9e12f","different independent exact actual prior runtime 99 raw roster")
        nd.emit_json(baseline_runtime/"RETAINED-PRIOR-RUNTIME-RAW-MEMBER-PINS.json",runtime_roster)
        for name,pin in (
            ("RESULT.json",(2261,"2b5b5ac4340bb7aebc82c7aa9beee619bad5fa118827c126478ff55a9a65cb3c")),
            ("ACTUAL-EMITTED-RUNNABLE-CENSUS.json",(28349,"c8844b52257d052801209b287bc756297800ebe8ca5c5e7a3dd2a0560ba5a926")),
            ("ACTUAL-RUNNABLE-PRIMARY.json",(4282856,"878555c02cc6205e611347a763ff5a317f2453d71a9841cd047e621f04a14f2b")),
            ("ACTUAL-RUNNABLE-OWNERSHIP.json",(239247,"6f8f41e6a2186d2dee2901b2d0db1aba73ef11b79a01078d7b067a67db162f25")),
            ("FULL-READONLY-INPUT-FREEZE.json",(2743,"158331ae4f1346d06ef5a82026f97a3126d8f19b7b57060d021ea5522937026d")),
            ("RETAINED-NATIVE-ALL-ITEM-PROOF.json",(1001,"ef0acafc9175e61ffea0c0f1d241d7f7a8df75a1ff094f911f811b37e031ca75")),
            ("debug-actual-linked-runnable-source.json",(40958,"f094f4478528ddfc059de604876cb09a73ae6c4b828cf934990fdfc065a3cbad")),
            ("debug-detached-original-reader.request.json",(636,"cf4ec2bb7d597cb66d5aab1c74970eb271044cada5eb83982ab655867c090d39")),
            ("debug-detached-original-reader.status.json",(282,"ccfa4177ce74f74c91c4dca3d83f9aa88e21ca837c89bf98480c4d7b0f502407")),
            ("debug-detached-original-reader.stderr",(2013481,"ccf628c3001d7c48982834a12beb255959be9d7256223966bfd00417796e6363")),
            ("debug-detached-original-reader.stdout",(0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855")),
            ("debug-executable.bin",(26576264,"06d5cf3c95a6b733387040b710812741476fed71a70328c0b7eadcb0adec2e46")),
            ("debug-independent-all-item-transcript-proof.json",(1001,"ef0acafc9175e61ffea0c0f1d241d7f7a8df75a1ff094f911f811b37e031ca75")),
            ("debug-runnable-build.request.json",(1067,"075b0ba13c18a998382a32a83ba45f0428226c99363fb12ebcf707e4631f8d7b")),
            ("debug-runnable-build.status.json",(285,"d77d15c4fee54a41cc2b2ec5d2f2b98e33f79c238a5bcc28048166be7c064819")),
            ("debug-runnable-build.stderr",(636942,"7f6c0193660acba7fa8f9ac25dd6a50e8963a78efa75057688c52981c37511e9")),
            ("debug-runnable-build.stdout",(31614,"890aa25ec283d198d31269fad09d1e9d62209894f38c67efd8100867d6451732")),
            ("debug-runnable.d",(30419,"fa136929498acfa31c640aeaba6e92f666cd72d4fa379686d033b959724b3bd3")),
            ("release-actual-linked-runnable-source.json",(40958,"f094f4478528ddfc059de604876cb09a73ae6c4b828cf934990fdfc065a3cbad")),
            ("release-detached-original-reader.request.json",(644,"adfa3c8d8f2f0541194a7a5cc930ffb95a52147fa39ac884ab7e8f87ce172267")),
            ("release-detached-original-reader.status.json",(281,"8ce635607f55d4926b7eb339a4cfd78cafd480fb5b88027407daf384282b8f20")),
            ("release-detached-original-reader.stderr",(2013481,"ccf628c3001d7c48982834a12beb255959be9d7256223966bfd00417796e6363")),
            ("release-detached-original-reader.stdout",(0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855")),
            ("release-executable.bin",(6338680,"a08ca6943f6ee3d711543b8522c7719ead10e127afb06d9055da86cfda524ed3")),
            ("release-independent-all-item-transcript-proof.json",(1001,"ef0acafc9175e61ffea0c0f1d241d7f7a8df75a1ff094f911f811b37e031ca75")),
            ("release-runnable-build.request.json",(1084,"95f9aaeb3cae5716ad3fa4fdb70f9e6d40bdd1e2d8db1bf38735774019e7b79b")),
            ("release-runnable-build.status.json",(286,"e547b9793840576b2f03a25edb28c2c4efe252f43654acb6177be35d6fa83c0e")),
            ("release-runnable-build.stderr",(636933,"c474215f22924f8b0811163c45eff0b0c40db305bf801b30722255bd6edff0ad")),
            ("release-runnable-build.stdout",(31808,"17d07a0f4968cd7f08b8100daa27e1f30e49cdc0b72987c08c32757ef70aedee")),
            ("release-runnable.d",(30421,"9408d1a4ef51fdc8423f95323057b5319e9b9188a337f1f77364129e6ef4b9e6")),
        ):
            member=rm[name];data=z.read(member);req((len(data),sha(data))==pin,"different exact prior actual executed Rust receipt or executable bytes")
            nd.emit(baseline_runtime/name,data)
    baseline_runtime_result=nd.object_json(nd.raw(baseline_runtime/"RESULT.json"))
    req(baseline_runtime_result["status"]=="PASS" and baseline_runtime_result["actual_runnable_compiled"] is True
        and baseline_runtime_result["rust_runtime_executed"] is True and baseline_runtime_result["original_runtime_parity"] is True
        and baseline_runtime_result["actual_frozen_database_immutable"] is True and baseline_runtime_result["native_reexecution"] is False
        and baseline_runtime_result["source_startup_execution_authority"] is False
        and baseline_runtime_result["original_unentered_startup_executed"] is False
        and baseline_runtime_result["universal_original_startup_equivalence"] is False
        and nd.raw(baseline_runtime/"ACTUAL-EMITTED-RUNNABLE-CENSUS.json")==nd.raw(baseline/"GENERATED-OBSERVER-ONLY-PHYSICAL-CENSUS.json")
        and nd.raw(baseline_runtime/"ACTUAL-RUNNABLE-PRIMARY.json")==nd.raw(baseline_primary)
        and nd.raw(baseline_runtime/"ACTUAL-RUNNABLE-OWNERSHIP.json")==nd.raw(baseline_ledger),
        "different prior actual observer-only source/runtime/fixture evidence")
    for mode,row in zip(("debug","release"),baseline_runtime_result["profiles"],strict=True):
        executable=baseline_runtime/(mode+"-executable.bin");executable.chmod(0o400)
        exe=nd.raw(executable)
        req(row["mode"]==mode and exe.startswith(b"\x7fELF") and row["executable"]=={"bytes":len(exe),"sha256":sha(exe)}
            and nd.object_json(nd.raw(baseline_runtime/(mode+"-runnable-build.status.json")))["exit"]==0
            and nd.object_json(nd.raw(baseline_runtime/(mode+"-detached-original-reader.status.json")))["exit"]==0
            and nd.raw(baseline_runtime/(mode+"-detached-original-reader.stdout"))==old["reader-proof/native-reference.stdout"]
            and nd.raw(baseline_runtime/(mode+"-detached-original-reader.stderr"))==old["reader-proof/native-reference.stderr"]
            and nd.raw(baseline_runtime/(mode+"-independent-all-item-transcript-proof.json"))==nd.raw(baseline_runtime/"RETAINED-NATIVE-ALL-ITEM-PROOF.json"),
            "different prior actual successful executed Rust ELF and complete frozen native transcript")
    nd.readonly(baseline_runtime)
    PHASE="actual_fresh_caller_only_checked_archive_source_revision"
    # Historical native selection stays immutable evidence. The fresh
    # current archive selection is actual cache-only go list -export;
    # never invoke the old or revised Go application.
    go_file="cmd/readonly_full_probe/main.go"
    caller=root/go_file
    old_caller=nd.raw(caller,3919,"a52613099eb9d238502df3829d3e5e347ee3a87e1553590c3ac4932bb1a97e65")
    new_caller=nd.raw(repo/"testdata/typed_ir/treedb_readonly_original_owned_hybrid/revised-caller-main.go",3981,
        "79e5134f4c037e3601e0e29c130ee1e24a8dbade519ad6a81073574e75c5aa1a")
    old_tail=b'    println("reader_done", checked && unchecked)\n}\n'
    new_tail=b'    println("reader_done", checked && unchecked)\n    regenerationMarker := int64(7)\n    _ = regenerationMarker\n}\n'
    req(old_caller.endswith(old_tail) and old_caller[:-len(old_tail)]+new_tail==new_caller
        and nd.census(baseline_crate)==baseline_census,"different exact one caller-only marker revision or previous immutable output")
    old_caller_mode=stat.S_IMODE(caller.lstat().st_mode);caller.chmod(old_caller_mode|stat.S_IWUSR)
    try:
        with caller.open("wb") as current:
            current.write(new_caller)
    finally:caller.chmod(old_caller_mode)
    expected[go_file]={"bytes":len(new_caller),"sha256":sha(new_caller)}
    nd.emit(proof/"actual-revised-go-caller/main.go",new_caller)
    check_source()
    # Reuse exact actual successful current selection/custody from the
    # measured prior attempt, not a second host Go list or source author.
    current_selection_raw=nd.raw(previous_regen/"actual-revised-caller-source-selection.stdout")
    expected_go_list=[str(x) for x in (go,"list","-mod=readonly","-deps","-export","-compiled","-json",nd_full.SELECTOR)]
    selection_request=nd.object_json(nd.raw(previous_regen/"actual-revised-caller-source-selection.request.json"))
    req(selection_request["argv"]==expected_go_list and selection_request["cwd"]==str(root) and selection_request["environment"]==env,
        "different exact actual previous successfully selected current caller request")
    current_selected=nd.object_json(previous_current_snapshot)
    for row in current_selected["packages"]:
        for file in row["files"]:
            nd.raw(Path(file["physical"]),file["bytes"],file["sha256"])
        if row["export_path"]:
            req(row["export_path"] in restored_current_exports and sha(nd.raw(Path(row["export_path"])))==row["export_sha256"],
                "different exact restored actual current selected export archive")
    nd.emit(proof/"RETAINED-ACTUAL-REVISED-CALLER-SOURCE-SELECTION.stdout",current_selection_raw)
    req(current_selected["root"]==selected["root"] and current_selected["main"]==selected["main"] and len(current_selected["packages"])==len(selected["packages"])==168,
        "different actual revised caller selected archive package roster")
    old_pkgs={row["path"]:row for row in selected["packages"]};current_pkgs={row["path"]:row for row in current_selected["packages"]}
    req(len(old_pkgs)==len(current_pkgs)==168 and set(old_pkgs)==set(current_pkgs),"different actual revised selected package identities")
    main_owner=selected["main"];old_main=old_pkgs[main_owner];new_main=current_pkgs[main_owner]
    req(all(old_pkgs[name]==current_pkgs[name] for name in old_pkgs if name!=main_owner),
        "different noncaller original source/export/archive receipt")
    expected_main=dict(old_main)
    expected_main["files"]=[dict(row) for row in old_main["files"]]
    changed_rows=[row for row in expected_main["files"] if row["physical"]==str(caller)]
    req(len(changed_rows)==1 and changed_rows[0]["role"]=="go" and changed_rows[0]["bytes"]==len(old_caller)
        and changed_rows[0]["sha256"]==sha(old_caller),"different exact original selected caller source row")
    changed_rows[0]["bytes"]=len(new_caller);changed_rows[0]["sha256"]=sha(new_caller)
    if old_main["export_path"]:
        req(new_main["export_path"] and new_main["export_sha256"] and new_main["export_sha256"]!=old_main["export_sha256"],
            "different actual fresh changed caller export archive")
        expected_main["export_path"]=new_main["export_path"];expected_main["export_sha256"]=new_main["export_sha256"]
    req(new_main==expected_main,"different revised main package outside one caller source/export change")
    # Only the old original main export differs from current selected
    # archives. Rejoin the exact historical raw original export if it is
    # not physically present; neither old nor revised Go application runs.
    old_export=Path(old_main["export_path"]);new_export=Path(new_main["export_path"])
    old_export_sha=old_main["export_sha256"];new_export_sha=new_main["export_sha256"]
    req(old_export_sha=="c1b2a1e912d6a80f037d6939c99a9e6b0a4fedf3fa20d48b6e9f7054e95402fb"
        and new_export_sha=="1d7e6f9693542a7b5a1a01438419c9157f7f7538fb1a056e6e3cc732d6e2fb6d"
        and old_export!=new_export and old_export==cache_root/"c1"/(old_export_sha+"-d")
        and new_export==cache_root/"1d"/(new_export_sha+"-d") and new_export.resolve(strict=True)==new_export
        and sha(nd.raw(new_export))==new_export_sha and new_export.as_posix() in restored_current_exports,
        "different exact independently measured historical/current caller export identities")
    old_export_existed=os.path.lexists(old_export)
    if not old_export_existed:
        with zipfile.ZipFile(io.BytesIO(nd.raw(a.native_artifact,*FULL_NATIVE_ZIP))) as archive:
            raw_members=archive.infolist();lookup_old={m.filename:m for m in raw_members}
            req(len(raw_members)==len(lookup_old)==4428,"different exact historical native source archive roster")
            old_member=lookup_old["native-selected-content/"+old_export_sha]
            req(not old_member.is_dir() and not old_member.flag_bits&1 and stat.S_IFMT(old_member.external_attr>>16) in (0,stat.S_IFREG)
                and 8<=old_member.file_size<=128*1024*1024,"different exact historical caller Go archive content member")
            historical_export=archive.read(old_member)
            req(len(historical_export)==old_member.file_size and sha(historical_export)==old_export_sha
                and historical_export.startswith(b"!<arch>\n"),"different exact historical caller export raw bytes")
        old_export.parent.mkdir(parents=True,exist_ok=True)
        req(old_export.parent.resolve(strict=True)==old_export.parent and not os.path.lexists(old_export),
            "different fresh canonical historical caller export target")
        with old_export.open("xb") as f:
            f.write(historical_export);f.flush();os.fsync(f.fileno())
        old_export.chmod(0o444)
    req(old_export.resolve(strict=True)==old_export and stat.S_ISREG(old_export.lstat().st_mode)
        and sha(nd.raw(old_export))==old_export_sha and nd.raw(old_export).startswith(b"!<arch>\n")
        and new_export.resolve(strict=True)==new_export and sha(nd.raw(new_export))==new_export_sha,
        "different physical historical/current caller export bytes before actual revised CLI")
    nd.emit_json(proof/"ACTUAL-HISTORICAL-AND-CURRENT-CALLER-EXPORT-CUSTODY.json",{
        "previous_actual_old_export_existed_in_current_fresh_cache_before_restore":old_export_existed,
        "prior_historical_export":nd.record(old_export),"actual_retained_revised_export":nd.record(new_export),
        "current_selected_export_count":len(restored_current_exports),"previous_historical_export_copied_from_original_native_content":not old_export_existed,
        "old_go_compilation":False,"current_source_selection_replayed":False,"native_execution":False})
    nd.emit(proof/"ACTUAL-REVISED-CALLER-SOURCE-SNAPSHOT.json",previous_current_snapshot)
    current_snapshot=nd.raw(proof/"ACTUAL-REVISED-CALLER-SOURCE-SNAPSHOT.json")
    req(sha(current_snapshot)!=sha(snapshot),"different actual revised checked caller source snapshot")
    old_material_raw=nd.raw(material_manifest);old_disposition_raw=nd.raw(stage/"startup-disposition.json")
    old_observer_raw=nd.raw(observer_manifest)
    req(old_material_raw==material_raw and old_disposition_raw==provisional_raw and old_observer_raw==observer_raw
        and nd.raw(stage/"opaque-stock-source-snapshot.json")==snapshot,
        "different exact prior manifest/source generation inputs")
    def encoded(obj):
        return (json.dumps(obj,indent=2,sort_keys=True)+"\n").encode("utf-8")
    new_material=nd.object_json(old_material_raw);new_material["opaque_source_snapshot_sha256"]=sha(current_snapshot)
    new_material_raw=nd.raw(previous_regen/"actual-caller-regeneration-inputs/material-startup-adapters.json")
    req(nd.object_json(new_material_raw)==new_material,"different exact retained actual current material descriptor")
    new_disposition=nd.object_json(old_disposition_raw)
    new_disposition["combined_input_sha256"]=sha(new_material_raw)
    new_disposition["stock_source_snapshot_sha256"]=sha(current_snapshot)
    new_disposition_raw=nd.raw(previous_regen/"actual-caller-regeneration-inputs/startup-disposition.json")
    req(nd.object_json(new_disposition_raw)==new_disposition,"different exact retained actual current startup identity descriptor")
    new_observer=nd.object_json(old_observer_raw)
    new_observer["material_manifest_sha256"]=sha(new_material_raw)
    new_observer["startup_disposition_sha256"]=sha(new_disposition_raw)
    new_observer_raw=nd.raw(previous_regen/"actual-caller-regeneration-inputs/observer-only-adapters.json")
    req(nd.object_json(new_observer_raw)==new_observer,"different exact retained actual current observer descriptor")
    prior_files={"prior-observer-adapters.json":old_observer_raw,"prior-material-startup-adapters.json":old_material_raw,
        "prior-startup-disposition.json":old_disposition_raw,"prior-source-snapshot.json":snapshot,"prior-caller.go":old_caller}
    revision={"schema":"go2rust-archived-owned-observer-only-regeneration/v1",
        "source_policy":"bounded-readonly-observer-caller-only-regeneration/v1",
        "current_observer_manifest_file":"observer-only-adapters.json","current_observer_manifest_sha256":sha(new_observer_raw),
        "previous_output_dir":str(baseline_crate),"previous_primary_sha256":sha(nd.raw(baseline_primary)),
        "previous_ownership_sha256":sha(nd.raw(baseline_ledger)),
        "prior_observer_manifest_file":"prior-observer-adapters.json","prior_observer_manifest_sha256":sha(old_observer_raw),
        "prior_material_manifest_file":"prior-material-startup-adapters.json","prior_material_manifest_sha256":sha(old_material_raw),
        "prior_startup_disposition_file":"prior-startup-disposition.json","prior_startup_disposition_sha256":sha(old_disposition_raw),
        "prior_source_snapshot_file":"prior-source-snapshot.json","prior_source_snapshot_sha256":sha(snapshot),
        "prior_caller_file":"prior-caller.go","go_file":go_file,"prior_go_sha256":sha(old_caller),"current_go_sha256":sha(new_caller),
        "changed_generated_declarations":["go.func/v1:treedb.dev/cmd/readonly_full_probe#main"]}
    regeneration_raw=nd.raw(previous_regen/"actual-caller-regeneration-inputs/observer-only-regeneration-adapters.json")
    req(nd.object_json(regeneration_raw)==revision,"different exact retained actual outer caller regeneration descriptor")
    regeneration_manifest=stage/"observer-only-regeneration-adapters.json"
    stage_mode=stat.S_IMODE(stage.lstat().st_mode);stage.chmod(stage_mode|stat.S_IWUSR)
    try:
        for name,data in prior_files.items():
            target=stage/name;req(not os.path.lexists(target),"previous input custody overlaps current revision")
            nd.emit(target,data);target.chmod(0o444)
            expected[target.relative_to(root).as_posix()]={"bytes":len(data),"sha256":sha(data)}
            nd.emit(proof/"actual-caller-regeneration-inputs"/name,data)
        for name,data in (("opaque-stock-source-snapshot.json",current_snapshot),("material-startup-adapters.json",new_material_raw),
            ("startup-disposition.json",new_disposition_raw),("observer-only-adapters.json",new_observer_raw)):
            target=stage/name;mode=stat.S_IMODE(target.lstat().st_mode);target.chmod(mode|stat.S_IWUSR)
            try:
                with target.open("wb") as f:f.write(data)
            finally:target.chmod(mode)
            expected[target.relative_to(root).as_posix()]={"bytes":len(data),"sha256":sha(data)}
            nd.emit(proof/"actual-caller-regeneration-inputs"/name,data)
        nd.emit(regeneration_manifest,regeneration_raw);regeneration_manifest.chmod(0o444)
        expected[regeneration_manifest.relative_to(root).as_posix()]={"bytes":len(regeneration_raw),"sha256":sha(regeneration_raw)}
        nd.emit(proof/"actual-caller-regeneration-inputs"/regeneration_manifest.name,regeneration_raw)
    finally:stage.chmod(stage_mode)
    check_source()
    req(nd.census(baseline_crate)==baseline_census,"different prior immutable actual baseline after revised archive source staging")
    nd.emit_json(proof/"EXACT-CALLER-ONLY-REGENERATION-INPUT.json",{"schema":"actual-original-observer-only-caller-revision-input/v1",
        "regeneration_manifest":nd.record(regeneration_manifest),"current_material":nd.record(material_manifest),
        "current_startup_disposition":nd.record(stage/"startup-disposition.json"),"current_observer":nd.record(observer_manifest),
        "previous_source_snapshot_sha256":sha(snapshot),"current_actual_source_snapshot_sha256":sha(current_snapshot),
        "actual_changed_original_go_file":go_file,"prior_go_sha256":sha(old_caller),"current_go_sha256":sha(new_caller),
        "actual_checked_source_package_count":168,"actual_changed_selected_packages":[main_owner],
        "prior_actual_primary":nd.record(baseline_primary),"prior_actual_ownership":nd.record(baseline_ledger),
        "prior_actual_runtime":nd.record(baseline_runtime/"RESULT.json"),"native_reexecution":False,
        "prior_rust_runtime_reexecution":False,"prior_translation_reexecution":False})
    req(nd.raw(proof/"EXACT-CALLER-ONLY-REGENERATION-INPUT.json")==nd.raw(previous_regen/"EXACT-CALLER-ONLY-REGENERATION-INPUT.json"),"different exact retained actual current revision physical input receipt")
    PHASE="reuse_exact_same_current_actual_previous_compiler_no_rebuild"
    build_env=dict(env,GOCACHE=str(work/"compiler-cache"),GOPATH=str(work/"compiler-gopath"),GOMODCACHE=str(work/"compiler-modcache"))
    compiler=proof/"go2rust"
    expected_build=[str(x) for x in (go,"build","-p=2","-trimpath","-buildvcs=false","-mod=readonly","-o",compiler,".")]
    old_build_request=nd.object_json(nd.raw(previous_regen/"compiler-build.request.json"))
    old_build_status=nd.object_json(nd.raw(previous_regen/"compiler-build.status.json"))
    compiler_pin=nd.record(compiler);check_source()
    req(old_build_request["argv"]==expected_build and old_build_request["cwd"]==str(repo) and old_build_request["environment"]==build_env
        and old_build_status["exit"]==0 and not nd.raw(previous_regen/"compiler-build.stdout") and not nd.raw(previous_regen/"compiler-build.stderr")
        and compiler_pin["bytes"]==49375183 and compiler_pin["sha256"]=="73b25ce46198901d7582d5b2a75e890fd8d53d786cc2ef4e7ea7d312badee427"
        and previous_regen_result["compiler"]==compiler_pin and nd.record(go)==go_pin,
        "different exact previous successfully built same-current compiler request/binary/SDK")
    nd.emit_json(proof/"RETAINED-SAME-CURRENT-COMPILER-REUSE.json",{"actual_prior_compiler_build_request":nd.record(previous_regen/"compiler-build.request.json"),
        "actual_prior_compiler_build_status":nd.record(previous_regen/"compiler-build.status.json"),"actual_current_compiler":compiler_pin,
        "actual_checked_sdk":go_pin,"current_compiler_build_replayed":False,"current_translation_replayed":False})
    PHASE="actual_distinct_observer_only_original_runnable_source_attempt"
    output=proof/"generated-observer-only-regenerated"
    argv=[str(x) for x in (compiler,"translate","--backend","typed-ir","--source",root,"--package",nd_full.SELECTOR,
        "--tests","omit","--postprocess","none","--manual-adapters",regeneration_manifest,"--out",output)]
    nd.emit_json(proof/"translation.request.json",{"argv":argv,"cwd":str(root),"environment":env})
    started=time.monotonic_ns();LAUNCHED=True
    try:
        result=subprocess.run(argv,cwd=root,env=env,stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=2700,check=False)
    except subprocess.TimeoutExpired as exc:
        nd.emit(proof/"translation.stdout",exc.stdout or b"");nd.emit(proof/"translation.stderr",exc.stderr or b"")
        nd.emit_json(proof/"translation.status.json",{"timed_out":True,"elapsed_ns":time.monotonic_ns()-started});raise
    nd.emit(proof/"translation.stdout",result.stdout);nd.emit(proof/"translation.stderr",result.stderr)
    nd.emit_json(proof/"translation.status.json",{"exit":result.returncode,"elapsed_ns":time.monotonic_ns()-started,
        "stdout_sha256":sha(result.stdout),"stderr_sha256":sha(result.stderr)})
    check_source();req(nd.census(baseline_crate)==baseline_census,"different prior immutable observer-only source after current translation")
    req(nd.record(compiler)==compiler_pin and nd.effective(proof,"go-env-after",go,root,env)==profile,
        "different actual current compiler/original source profile")
    common={"schema":"treedb-original-observer-only-runnable-source-attempt/v1",
        "actual_original_v11_manifest":nd.record(manifest),"actual_material_input":nd.record(material_manifest),
        "actual_observer_only_input":nd.record(observer_manifest),"prior_v2_all_row_identity_custody":nd.record(stage/"startup-disposition.json"),
        "actual_prior_final_strict_refusal":nd.record(last_strict/"ACTUAL-RUNNABLE-OWNERSHIP-DETAIL-RAW.json"),
        "actual_previous_observer_refusal":nd.record(previous_observer/"ACTUAL-OBSERVER-ONLY-DETAIL-RAW.json"),
        "actual_regeneration_input":nd.record(regeneration_manifest),"actual_previous_regeneration_refusal":nd.record(previous_regen/"ACTUAL-OBSERVER-ONLY-DETAIL-RAW.json"),
        "current_caller_source_selection_replayed":False,"current_regeneration_manifest_reauthored":False,"current_compiler_build_replayed":False,"actual_prior_baseline_runtime":nd.record(baseline_runtime/"RESULT.json"),
        "actual_prior_baseline_census":nd.record(baseline/"GENERATED-OBSERVER-ONLY-PHYSICAL-CENSUS.json"),"prior_baseline_rust_reexecution":False,
        "actual_author_report":nd.record(report),"actual_requested_operations":len(specs),"compiler":compiler_pin,
        "native_reexecution":False,"manifest_author_reexecution":False,"original_source_rejoined":True,
        "prior_library_reemission":False,"prior_library_rust_reexecution":False,"prior_graph_reexecution":False,
        "prior_v2_profile_reauthored":False,"source_startup_execution_authority":False,"observer_only_experiment":True,
        "original_unentered_startup_executed":False,"universal_original_startup_equivalence":False,
        "original_runtime_parity":False,"rust_runtime_executed":False}
    if result.returncode==2:
        req(not os.path.lexists(output),"actual observer-only refusal must not emit output")
        diagnostics=[]
        for line in result.stderr.splitlines():
            try:row=nd.object_json(line)
            except (ValueError,TypeError):continue
            if isinstance(row,dict) and set(row)=={"code","path","line","column","detail"} and isinstance(row["detail"],str):
                diagnostics.append(row)
        req(len(diagnostics)==1 and diagnostics[0]["code"]=="typed-ir-owned-observer-only",
            "missing actual structured observer-only source/active-effect refusal")
        refusal=nd.object_json(diagnostics[0]["detail"].encode("utf-8"))
        req(refusal["schema"]=="go2rust-archived-owned-observer-only-experiment-refusal/v1"
            and refusal["emission"]=="refused_no_observer_only_output" and refusal["stage"] and refusal["failure"],
            "different actual observer-only source/active-effect refusal")
        nd.emit_json(proof/"ACTUAL-OBSERVER-ONLY-REFUSAL.json",diagnostics[0])
        nd.emit(proof/"ACTUAL-OBSERVER-ONLY-DETAIL-RAW.json",diagnostics[0]["detail"].encode("utf-8"))
        common.update({"status":"OBSERVER_ONLY_SOURCE_REFUSED_NO_EMISSION","actual_refusal_stage":refusal["stage"],
            "actual_refusal":nd.record(proof/"ACTUAL-OBSERVER-ONLY-REFUSAL.json"),"runnable_entrypoint":False,"rust_emitted":False})
        nd.emit_json(proof/"RESULT.json",common);return
    req(result.returncode==0 and not result.stderr and output.is_dir() and output.resolve(strict=True)==output,
        "different actual observer-only source emission status")
    PHASE="validate_actual_distinct_observer_only_emitted_source_ownership"
    census=nd.census(output)
    primary_name="go2rust-archived-owned-observer-only-experiment.json"
    ledger_name="go2rust-archived-owned-observer-only-ownership.json"
    req(primary_name in census and ledger_name in census and "src/main.rs" in census and "src/lib.rs" not in census
        and sha(nd.raw(output/"Cargo.toml"))=="81c3c5e5d481fbf3224528618001ea7d66e1bb8980b278ea5ea237c8e93cccd6"
        and sha(nd.raw(output/"Cargo.lock"))=="c157be8a712c1d6a6639b0fec225bd488c613110e2271c8cb2ddab4639dccbec",
        "different actual observer-only binary source/ownership and original exact Cargo assets")
    primary_raw=nd.raw(output/primary_name);ledger_raw=nd.raw(output/ledger_name)
    primary=nd.object_json(primary_raw);ledger=nd.object_json(ledger_raw)
    req(primary["schema"]=="go2rust-archived-owned-observer-only-experiment/receipt-v1"
        and primary["status"]=="generated_observer_only_experiment_unentered_original_startup_not_executed_not_yet_observed"
        and primary["runnable"] is True and primary["startup_authority"] is False
        and primary["root_path"]=="src/main.rs" and primary["request_sha256"]==sha(new_observer_raw)
        and primary["receipt_excludes_self"] is True and primary.get("runnable_startup_disposition") is None
        and ledger["schema"]=="go2rust-archived-owned-observer-only/ownership-v1"
        and ledger["status"]=="actual_observer_only_source_ownership_unentered_startup_not_executed_not_yet_observed"
        and ledger["runnable"] is True and ledger["startup_authority"] is False
        and ledger["observer_only_experiment"] is True and ledger["active_selected_startup_authority"] is True
        and ledger["original_unentered_startup_executed"] is False and ledger["universal_original_startup_equivalence"] is False
        and ledger["rust_runtime_executed"] is False and ledger["implicit_promotion"] is False
        and set(ledger["excluded_receipt_paths"])=={primary_name,ledger_name},
        "different explicit actual observer-only emitted primary/ledger scope")
    primary_rows={r["path"]:r for r in primary["physical_files"]}
    owned_rows={r["path"]:r for r in ledger["physical_files"]}
    req(len(primary_rows)==len(primary["physical_files"]) and set(primary_rows)==set(census)-{primary_name}
        and len(owned_rows)==len(ledger["physical_files"]) and set(owned_rows)==set(census)-{primary_name,ledger_name}
        and primary_rows[ledger_name]["role"]=="compiler_generated_observer_only_runnable_ownership"
        and primary_rows["src/main.rs"]["role"]=="compiler_generated_observer_only_experiment_root"
        and all({"bytes":r["bytes"],"sha256":r["sha256"]}==census[n] for n,r in primary_rows.items())
        and all(r==primary_rows[n] for n,r in owned_rows.items()),
        "different emitted actual physical ownership census or primary receipt ledger pin")
    plan=primary["observer_only_experiment"];roots=plan["all_original_source_root_dispositions"];opaque=plan["all_original_opaque_startup_dispositions"]
    active_status="observer_experiment_actual_generated_original_root_checked_same_registry";unentered_status="original_source_startup_NOT_EXECUTED_unentered_no_equivalence"
    opaque_status="original_opaque_startup_NOT_EXECUTED_no_equivalence";provider_status="original_opaque_startup_NOT_EXECUTED_canonical_rust_operations_only_no_equivalence"
    active=[r for r in roots if r["status"]==active_status];unentered=[r for r in roots if r["status"]==unentered_status]
    provider_owners=[r["opaque_owner_disposition"]["package"] for r in opaque if r["status"]==provider_status]
    req(plan["status"]=="checked_actual_active_observer_closure_experiment_only_not_strict_startup_sealed"
        and plan["prior_startup_disposition_manifest_sha256_custody_only"]==sha(new_disposition_raw)
        and plan["startup_authority"] is False and plan["strict_startup_sealed"] is False
        and plan["universal_original_startup_equivalence"] is False and plan["requires_actual_frozen_fixture_external_parity"] is True
        and plan["explicit_observer_only_runnable_experiment"] is True
        and len(roots)==plan["all_original_source_root_count"]==ledger["original_source_root_count"]==392
        and len(opaque)==plan["original_opaque_startup_not_executed_count"]==ledger["original_unentered_opaque_owner_count"]==114
        and len(active)==plan["actual_selected_generated_original_root_count"]==ledger["active_selected_source_root_count"]
        and len(unentered)==plan["original_unentered_source_startup_not_executed_count"]==ledger["original_unentered_source_root_count"]
        and len(active)+len(unentered)==392 and active and unentered
        and all(r["status"] in (opaque_status,provider_status) for r in opaque)
        and provider_owners==plan["actual_bound_active_stock_operation_owners"]
        and len(provider_owners)==ledger["canonical_active_stock_operation_owner_count"]
        and all(not r.get("checked_explicit_ownership_contract") for r in roots+opaque)
        and len(primary["wrappers"])==len(ledger["manual_declarations"])==13,
        "different exact actual active generated proof or unentered original startup NOT EXECUTED identity roster")
    regeneration_name="go2rust-archived-owned-observer-only-regeneration.json"
    req(regeneration_name in census and primary_rows[regeneration_name]["role"]=="compiler_generated_observer_only_regeneration_receipt"
        and owned_rows[regeneration_name]==primary_rows[regeneration_name],"different actual separate regeneration receipt physical ownership")
    actual_regeneration=nd.object_json(nd.raw(output/regeneration_name))
    req(actual_regeneration["schema"]=="go2rust-archived-owned-observer-only-regeneration/receipt-v1"
        and actual_regeneration["status"]=="actual_caller_only_regenerated_source_preserved_hand_ownership_not_yet_observed"
        and actual_regeneration["trusted_prior_primary_sha256"]==sha(nd.raw(baseline_primary))
        and actual_regeneration["trusted_prior_ownership_sha256"]==sha(nd.raw(baseline_ledger))
        and actual_regeneration["revised_go_file"]==go_file and actual_regeneration["prior_go_sha256"]==sha(old_caller)
        and actual_regeneration["actual_revised_go_sha256"]==sha(new_caller)
        and actual_regeneration["actual_prior_source_directory_immutable"] is True
        and actual_regeneration["startup_authority"] is False and actual_regeneration["original_unentered_startup_executed"] is False
        and actual_regeneration["universal_original_startup_equivalence"] is False and actual_regeneration["rust_runtime_executed"] is False
        and actual_regeneration["implicit_promotion"] is False and actual_regeneration["requires_actual_revised_frozen_fixture_external_parity"] is True
        and len(actual_regeneration["stable_manual_declaration_ids"])==13 and len(actual_regeneration["stable_actual_hand_source_assets"])==10,
        "different current exact caller-only regeneration and stable hand ownership receipt")
    changes=actual_regeneration["actual_changed_generated_declarations"]
    req(len(changes)==1 and changes[0]["generated_declaration"]==revision["changed_generated_declarations"][0]
        and changes[0]["prior_rust_path"]==changes[0]["current_rust_path"]
        and changes[0]["prior_rust_sha256"]==baseline_census[changes[0]["prior_rust_path"]]["sha256"]
        and changes[0]["current_rust_sha256"]==census[changes[0]["current_rust_path"]]["sha256"]
        and changes[0]["prior_rust_sha256"]!=changes[0]["current_rust_sha256"]
        and changes[0]["prior_declaration_sha256"]!=changes[0]["current_declaration_sha256"]
        and changes[0]["prior_body_sha256"]!=changes[0]["current_body_sha256"],
        "different actual regenerated mapped caller counterpart not just launcher")
    for asset in actual_regeneration["stable_actual_hand_source_assets"]:
        path=asset["rust_path"]
        req(baseline_census[path]==census[path] and nd.raw(baseline_crate/path)==nd.raw(output/path),"different actual immutable prior and revised handwritten asset")
    req(nd.census(baseline_crate)==baseline_census,"different immutable previous emitted crate after actual current source")
    nd.emit_json(proof/"GENERATED-OBSERVER-ONLY-PHYSICAL-CENSUS.json",census)
    common.update({"status":"OBSERVER_ONLY_SOURCE_EMITTED_NOT_EXECUTED","actual_caller_only_regenerated":True,"actual_regeneration_receipt":nd.record(output/regeneration_name),"runnable_entrypoint":True,"rust_emitted":True,
        "actual_source_files":len(census),"actual_rust_source_files":sum(n.endswith(".rs") for n in census),
        "actual_generated_census":nd.record(proof/"GENERATED-OBSERVER-ONLY-PHYSICAL-CENSUS.json"),
        "actual_primary_receipt":nd.record(output/primary_name),"actual_ownership_ledger":nd.record(output/ledger_name),
        "actual_active_selected_source_root_count":len(active),"actual_original_unentered_source_root_count":len(unentered),
        "actual_original_unentered_opaque_owner_count":len(opaque),"requires_actual_frozen_fixture_external_parity":True})
    nd.emit_json(proof/"RESULT.json",common)

if __name__=="__main__":
    import re
    try:main()
    except (OSError,ValueError,TypeError,KeyError,AttributeError,RuntimeError,subprocess.TimeoutExpired,zipfile.BadZipFile) as exc:
        if PROOF is not None:
            (PROOF/"STOP.json").write_text(json.dumps({"phase":PHASE,"reason":str(exc),"translation_launched":LAUNCHED},indent=2)+"\n")
        print("STOP: "+str(exc),file=sys.stderr);sys.exit(1)
