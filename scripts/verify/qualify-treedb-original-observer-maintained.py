#!/usr/bin/env python3
"""Fresh integrated observer-only compiler qualification using exact retained revised caller, source custody and prior actual Rust receipts. No historical native, source author, compiler or Rust replay."""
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


CURRENT_SOURCE_ARCHIVE=(141465246,"776e5b2b3f918f2a64c822987d65ed86c41e388ce5c2d58c977e58d40638d10b",1054,"8e0a6e8b7c7c64c6d09323a11cf2aa0690242173771a633c0d42bd755b061ae6",1024*1024*1024)
CURRENT_RUNTIME_ARCHIVE=(9976996,"564d95455444677f3baf58ecbf09828facfe9b6027f8932281ca1c4d24826efb",99,"f0fc36f0ef622016f2e7111e9840c746b5701967d9935dfad43839c632378724",256*1024*1024)
PRIMARY="go2rust-archived-owned-observer-only-experiment.json"
LEDGER="go2rust-archived-owned-observer-only-ownership.json"
REGEN="go2rust-archived-owned-observer-only-regeneration.json"
SOURCE_ROOT="testdata/typed_ir/treedb_readonly_original_owned_hybrid/"
PRIOR_CENSUS="c8844b52257d052801209b287bc756297800ebe8ca5c5e7a3dd2a0560ba5a926"
PRIOR_PRIMARY="878555c02cc6205e611347a763ff5a317f2453d71a9841cd047e621f04a14f2b"
PRIOR_LEDGER="6f8f41e6a2186d2dee2901b2d0db1aba73ef11b79a01078d7b067a67db162f25"
REVISED_CENSUS="9a855309462610c3cf16fa2ed0655458025867400ea2df08fee1e235d9a15604"
REVISED_PRIMARY="71a96c5d778fe86bb82e1c59cdb7eb0f2fec4b0f46f52601e826b46dfc6a34b1"
REVISED_LEDGER="9826b8bab3af3e1085d280b8d20786f73d2d0a60581d8a5cf07897dd41e4e21c"
REVISED_REGEN="8d079237ca155645f1a8e558e416eb87500b8c96aaa22b0eb7532fb4380a4b24"
CALLER_SHA="79e5134f4c037e3601e0e29c130ee1e24a8dbade519ad6a81073574e75c5aa1a"
PRIOR_CALLER_SHA="a52613099eb9d238502df3829d3e5e347ee3a87e1553590c3ac4932bb1a97e65"
CURRENT_SNAPSHOT_SHA="bc1a78a5de5df6aa80a5f585841fbbe4f690617e88a0164eb7ef47d1db518a33"
CURRENT_OUTER_SHA="e331e195e7f00b924a49508df5f63946a94e592293aa66596a32a1350dc84620"
NATIVE_STREAM_SHA="ccf628c3001d7c48982834a12beb255959be9d7256223966bfd00417796e6363"
PRIOR_RUNTIME_RESULT_SHA="2b5b5ac4340bb7aebc82c7aa9beee619bad5fa118827c126478ff55a9a65cb3c"
REVISED_RUNTIME_RESULT_SHA="45d0d051b092a2c0400c85d25b6e725f49473f95ac1c65df485382fc40a52004"

def pin(data):return {"bytes":len(data),"sha256":sha(data)}
def exact_known_archive(path,spec):
    size,digest,_,_,_=spec
    req(path.is_absolute() and path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode),"different canonical exact historical actual archive")
    before=path.stat();req(before.st_size==size,"different exact known historical actual archive size")
    with path.open("rb") as f:data=f.read(size+1)
    after=path.stat()
    req(len(data)==size and sha(data)==digest and path.resolve(strict=True)==path
        and (before.st_dev,before.st_ino,before.st_size,before.st_mtime_ns)==(after.st_dev,after.st_ino,after.st_size,after.st_mtime_ns),
        "different exact known historical actual archive bytes and physical identity")
    return zipfile.ZipFile(io.BytesIO(data))
def archive_index(z,spec):
    _,_,count,roster_sha,expanded=spec
    rows=z.infolist();by_name={r.filename:r for r in rows}
    actual_expanded=sum(r.file_size for r in rows)
    req(len(rows)==len(by_name)==count and 0<actual_expanded<=expanded,
        "different exact known expanded archive size or unique member roster")
    records={}
    for name,row in by_name.items():
        p=Path(name)
        req(name and not p.is_absolute() and p.as_posix()==name and ".." not in p.parts and "." not in p.parts and "\\" not in name
            and not row.is_dir() and not row.flag_bits&1 and stat.S_IFMT(row.external_attr>>16) in (0,stat.S_IFREG)
            and 0<=row.file_size<=128*1024*1024,
            "different exact known regular bounded prior archive member")
        data=z.read(row);req(len(data)==row.file_size,"different exact actual expanded member length")
        records[name]=pin(data)
    req(sha("".join(f"{n} {p['bytes']} {p['sha256']}\n" for n,p in sorted(records.items())).encode())==roster_sha,
        "different exact independently authenticated full prior raw member roster")
    return by_name,records
def member(z,index,records,name,expected=None):
    data=z.read(index[name])
    req(pin(data)==records[name] and (expected is None or sha(data)==expected),"different exact prior raw member:"+name)
    return data
def copy_member(nd,z,index,records,name,out,expected=None):
    raw=member(z,index,records,name,expected);nd.emit(out,raw);return raw
def restore_crate(nd,z,index,records,prefix,root,census_name,census_sha,primary_sha,ledger_sha,count,regen_sha=None):
    census_raw=copy_member(nd,z,index,records,census_name,root.parent/"PHYSICAL-CENSUS.json",census_sha)
    census=nd.object_json(census_raw)
    req(len(census)==count and sum(n.endswith(".rs") for n in census)==172 and {n[len(prefix):] for n in index if n.startswith(prefix)}==set(census),
        "different complete actual prior generated crate physical paths")
    for name,row in sorted(census.items()):
        req(records[prefix+name]==row,"different exact prior actual physical generated source row")
        copy_member(nd,z,index,records,prefix+name,root/name,row["sha256"])
    req(nd.census(root)==census and census[PRIMARY]["sha256"]==primary_sha and census[LEDGER]["sha256"]==ledger_sha,
        "different exact prior generated source trust anchors")
    if regen_sha is not None:req(census[REGEN]["sha256"]==regen_sha,"different prior regenerated receipt")
    primary=nd.object_json(nd.raw(root/PRIMARY));ledger=nd.object_json(nd.raw(root/LEDGER))
    validate_physical(primary,ledger,census)
    nd.readonly(root)
    return census,census_raw,primary,ledger
def validate_physical(primary,ledger,census):
    req(primary["schema"]=="go2rust-archived-owned-observer-only-experiment/receipt-v1" and primary["runnable"] is True
        and primary["startup_authority"] is False and primary.get("runnable_startup_disposition") is None
        and ledger["schema"]=="go2rust-archived-owned-observer-only/ownership-v1" and ledger["runnable"] is True
        and ledger["startup_authority"] is False and ledger["observer_only_experiment"] is True
        and ledger["active_selected_startup_authority"] is True and ledger["original_unentered_startup_executed"] is False
        and ledger["universal_original_startup_equivalence"] is False and ledger["rust_runtime_executed"] is False
        and ledger["implicit_promotion"] is False and set(ledger["excluded_receipt_paths"])=={PRIMARY,LEDGER},
        "different bounded observer-only physical ownership profile")
    pr={r["path"]:r for r in primary["physical_files"]};lr={r["path"]:r for r in ledger["physical_files"]}
    req(len(pr)==len(primary["physical_files"]) and len(lr)==len(ledger["physical_files"])
        and set(pr)==set(census)-{PRIMARY} and set(lr)==set(census)-{PRIMARY,LEDGER}
        and all(census[n]=={"bytes":v["bytes"],"sha256":v["sha256"]} for n,v in pr.items()) and all(v==pr[n] for n,v in lr.items())
        and pr[LEDGER]["role"]=="compiler_generated_observer_only_runnable_ownership"
        and pr["src/main.rs"]["role"]=="compiler_generated_observer_only_experiment_root"
        and "src/lib.rs" not in census,
        "different complete actual current primary/ownership physical file roles")
    root=primary["observer_only_experiment"]
    req(root["status"]=="checked_actual_active_observer_closure_experiment_only_not_strict_startup_sealed"
        and root["startup_authority"] is False and root["strict_startup_sealed"] is False and root["universal_original_startup_equivalence"] is False
        and root["requires_actual_frozen_fixture_external_parity"] is True
        and root["all_original_source_root_count"]==len(root["all_original_source_root_dispositions"])==392
        and root["actual_selected_generated_original_root_count"]==266
        and root["original_unentered_source_startup_not_executed_count"]==126
        and root["original_opaque_startup_not_executed_count"]==len(root["all_original_opaque_startup_dispositions"])==114
        and len(primary["wrappers"])==len(ledger["manual_declarations"])==13,
        "different exact active/unentered original observer-only scope")
    return pr,lr

def preserve_runtime(nd,z,index,records,prefix,out,expected_result,crate,census_raw,primary_sha,ledger_sha,native):
    names=["RESULT.json","ACTUAL-EMITTED-RUNNABLE-CENSUS.json","ACTUAL-RUNNABLE-PRIMARY.json","ACTUAL-RUNNABLE-OWNERSHIP.json",
        "FULL-READONLY-INPUT-FREEZE.json","RETAINED-NATIVE-ALL-ITEM-PROOF.json"]
    for mode in ("debug","release"):
        names.extend(mode+"-"+n for n in ("actual-linked-runnable-source.json","detached-original-reader.request.json",
            "detached-original-reader.status.json","detached-original-reader.stdout","detached-original-reader.stderr",
            "executable.bin","independent-all-item-transcript-proof.json","runnable-build.request.json","runnable-build.status.json",
            "runnable-build.stdout","runnable-build.stderr","runnable.d"))
    for name in names:copy_member(nd,z,index,records,prefix+name,out/name)
    result_raw=nd.raw(out/"RESULT.json",digest=expected_result);actual=nd.object_json(result_raw)
    req(actual["status"]=="PASS" and actual["original_runtime_parity"] is True and actual["actual_frozen_database_immutable"] is True
        and actual["actual_runnable_compiled"] is True and actual["rust_runtime_executed"] is True
        and actual["native_reexecution"] is False and actual["source_startup_execution_authority"] is False
        and actual["original_unentered_startup_executed"] is False and actual["universal_original_startup_equivalence"] is False
        and actual["trusted_primary_sha256"]==primary_sha and actual["trusted_ownership_sha256"]==ledger_sha
        and nd.raw(out/"ACTUAL-EMITTED-RUNNABLE-CENSUS.json")==census_raw
        and nd.raw(out/"ACTUAL-RUNNABLE-PRIMARY.json")==nd.raw(crate/PRIMARY)
        and nd.raw(out/"ACTUAL-RUNNABLE-OWNERSHIP.json")==nd.raw(crate/LEDGER),
        "different actual prior source/runtime evidence and complete trusted identities")
    for mode,row in zip(("debug","release"),actual["profiles"],strict=True):
        exe=out/(mode+"-executable.bin");exe.chmod(0o400);raw=nd.raw(exe)
        req(row["mode"]==mode and raw.startswith(b"\x7fELF") and row["executable"]==pin(raw)
            and nd.object_json(nd.raw(out/(mode+"-runnable-build.status.json")))["exit"]==0
            and nd.object_json(nd.raw(out/(mode+"-detached-original-reader.status.json")))["exit"]==0
            and nd.raw(out/(mode+"-detached-original-reader.stdout"))==native["reader-proof/native-reference.stdout"]
            and nd.raw(out/(mode+"-detached-original-reader.stderr"))==native["reader-proof/native-reference.stderr"]
            and nd.raw(out/(mode+"-independent-all-item-transcript-proof.json"))==nd.raw(out/"RETAINED-NATIVE-ALL-ITEM-PROOF.json")
            and row["actual_linked_generated_rust"]==172,
            "different prior executed ELF or full retained native transcript")
    nd.readonly(out)
    return actual

def put_cache(nd,cache,path,digest,data):
    target=Path(path)
    req(target.is_absolute() and target==Path(os.path.normpath(target)) and cache in target.parents and len(digest)==64
        and all(c in "0123456789abcdef" for c in digest) and target==cache/digest[:2]/(digest+"-d")
        and 8<=len(data)<=128*1024*1024 and sha(data)==digest and data.startswith(b"!<arch>\n"),
        "different exact selected current cache archive proof")
    existed=os.path.lexists(target)
    if not existed:
        target.parent.mkdir(parents=True,exist_ok=True)
        req(target.parent.resolve(strict=True)==target.parent and not os.path.lexists(target),"different fresh canonical actual selected cache archive target")
        with target.open("xb") as f:f.write(data);f.flush();os.fsync(f.fileno())
        target.chmod(0o444)
    req(target.resolve(strict=True)==target and stat.S_ISREG(target.lstat().st_mode) and nd.raw(target)==data,
        "different exact actual previously selected physical cache archive bytes")
    return existed

def add_retained_observer_source_arguments(parser):
    for name in ("repository","native-artifact","latest-artifact","eight-artifact","preseed-artifact",
        "revised-source-artifact","revised-runtime-artifact","evidence"):parser.add_argument("--"+name,type=Path,required=True)

def prepare_retained_observer_inputs(a):
    global PHASE,PROOF,LAUNCHED
    req(sys.platform=="linux" and os.uname().machine=="x86_64","different pinned current integration host")
    repo=a.repository.resolve(strict=True);tools=repo/"scripts/verify";proof=a.evidence
    req(proof.is_absolute() and proof.parent.resolve(strict=True)==proof.parent and repo not in proof.parents
        and not os.path.lexists(proof),"different fresh actual integrated source evidence")
    proof.mkdir(mode=0o700);PROOF=proof
    nd_full=load_exact(tools/"capture-treedb-original597-full-readonly-native.py",FULL_NATIVE_DRIVER_SHA,"retained_source_custody")
    root_driver=load_exact(tools/"capture-treedb-root-record-native-baseline.py",nd_full.ROOT_DRIVER_SHA,"retained_writer_archive_helpers")
    nd=load_exact(tools/"capture-treedb-page-native-baseline.py",root_driver.NATIVE_SHA,"native_helpers")
    replay=load_exact(tools/"restore-treedb-original-writer-selection.py",root_driver.REPLAY_SHA,"source_restore_only")
    historical=load_exact(tools/"capture-treedb-original-597-native-writer.py",root_driver.WRITER_HELPER_SHA,"writer_custody_only")
    c=nd.module(tools/"capture-treedb-page-library-selection.py",replay.COLLECTOR_SHA,"actual_source_collector")
    writer=nd.module(tools/"capture-treedb-original-writer-selection.py",replay.WRITER_SHA,"original_source_census")
    restore=nd.module(tools/"restore-treedb-page-retained-preseed.py",replay.RESTORE_SHA,"old_preseed")
    eight=nd.module(tools/"prepare-treedb-writer-missing-module-cache.py",replay.EIGHT_SHA,"old_cache_custody_only")
    checker=load_exact(tools/"verify-treedb-original597-full-readonly-transcript.py",nd_full.CHECKER_SHA,"independent_transcript_checker")
    native=retained(nd,a,proof)
    historical_snapshot_raw=native["reader-proof/source.json"];historical_snapshot=nd.object_json(historical_snapshot_raw)
    historical_build=nd.object_json(native["reader-proof/build-receipt.json"]);old_profile=nd.object_json(native["reader-proof/go-env-before.stdout"])
    reference=native["expected-reference.tsv"];req(len(checker.reference_rows(reference))==597,"different exact historical fixture keys")
    old_root=Path(historical_snapshot["root"]);work=old_root.parent
    req(work.parent==proof.parent and work.name=="treedb-original597-full-readonly-native-proof-work" and work.resolve()==work,
        "different exact historical restored archive root")
    PHASE="restore_exact_original_source_and_pinned_sdk_no_native"
    root,go,go_pin,env,scope,expected,check_source=nd_full.source(nd,c,root_driver,replay,historical,writer,restore,eight,checker,repo,proof,work,a,reference)
    req(root==old_root and expected==historical_build["source_census"] and go_pin==historical_build["go"] and len(expected)==5704,
        "different exact historical source/cache/SDK custody")
    profile=nd.effective(proof,"go-env-before",go,root,env);req(profile==old_profile,"different actual historical pinned Go profile")
    PHASE="retain_actual_prior_baseline_and_regenerated_source_and_current_archive_inputs"
    with exact_known_archive(a.revised_source_artifact,CURRENT_SOURCE_ARCHIVE) as z:
        ix,rows=archive_index(z,CURRENT_SOURCE_ARCHIVE);nd.emit_json(proof/"RETAINED-ACTUAL-REVISED-SOURCE-RAW-MEMBER-PINS.json",rows)
        nd.emit_json(proof/"ACTUAL-PRIOR-REVISED-SOURCE-ARCHIVE-CUSTODY.json",{"raw_bytes":CURRENT_SOURCE_ARCHIVE[0],"sha256":CURRENT_SOURCE_ARCHIVE[1],
            "unique_members":len(rows),"member_roster_sha256":CURRENT_SOURCE_ARCHIVE[3],"actual_expanded_bytes":sum(r["bytes"] for r in rows.values()),"expanded_byte_ceiling":CURRENT_SOURCE_ARCHIVE[4]})
        base=proof/"retained-actual-baseline-observer";baseline_crate=base/"generated-observer-only"
        baseline_census,baseline_census_raw,base_primary,base_ledger=restore_crate(nd,z,ix,rows,
            "retained-actual-baseline-observer/generated-observer-only/",baseline_crate,
            "retained-actual-baseline-observer/GENERATED-OBSERVER-ONLY-PHYSICAL-CENSUS.json",PRIOR_CENSUS,PRIOR_PRIMARY,PRIOR_LEDGER,179)
        current_prior=proof/"retained-actual-prior-revised-observer";prior_revised_crate=current_prior/"generated-observer-only-regenerated"
        revised_census,revised_census_raw,revised_primary,revised_ledger=restore_crate(nd,z,ix,rows,
            "generated-observer-only-regenerated/",prior_revised_crate,"GENERATED-OBSERVER-ONLY-PHYSICAL-CENSUS.json",
            REVISED_CENSUS,REVISED_PRIMARY,REVISED_LEDGER,180,REVISED_REGEN)
        source_result=nd.object_json(member(z,ix,rows,"RESULT.json","b63a82d518eba43d1ca0282cfc8a28dd4619ce62012bf6a6eba3f448f4114cf4"))
        req(source_result["status"]=="OBSERVER_ONLY_SOURCE_EMITTED_NOT_EXECUTED" and source_result["actual_caller_only_regenerated"] is True
            and source_result["rust_emitted"] is True and source_result["runnable_entrypoint"] is True
            and source_result["source_startup_execution_authority"] is False and source_result["rust_runtime_executed"] is False
            and source_result["actual_primary_receipt"]["sha256"]==REVISED_PRIMARY and source_result["actual_ownership_ledger"]["sha256"]==REVISED_LEDGER
            and source_result["actual_regeneration_receipt"]["sha256"]==REVISED_REGEN,"different prior actual regenerated source result")
        for name in ("RESULT.json","translation.request.json","translation.status.json","translation.stdout","translation.stderr",
            "EXACT-CALLER-ONLY-REGENERATION-INPUT.json","ACTUAL-HISTORICAL-AND-CURRENT-CALLER-EXPORT-CUSTODY.json","RETAINED-SAME-CURRENT-COMPILER-REUSE.json"):
            copy_member(nd,z,ix,rows,name,current_prior/name)
        req(nd.object_json(nd.raw(current_prior/"translation.status.json"))["exit"]==0 and not nd.raw(current_prior/"translation.stderr"),
            "different actual previously emitted revised source process")
        baseline_runtime=proof/"retained-actual-baseline-observer-runtime"
        preserve_runtime(nd,z,ix,rows,"retained-actual-baseline-observer-runtime/",baseline_runtime,PRIOR_RUNTIME_RESULT_SHA,
            baseline_crate,baseline_census_raw,PRIOR_PRIMARY,PRIOR_LEDGER,native)
        actual_inputs={}
        for name,paths,digest in ASSET_SOURCES:
            data=member(z,ix,rows,"candidate-hand-assets/"+name,digest)
            req(data==b"".join(nd.raw(repo/p) for p in paths),"different integrated checked immutable hand source bytes "+name)
            actual_inputs[name]=data
        for name,digest in (("Cargo.toml","81c3c5e5d481fbf3224528618001ea7d66e1bb8980b278ea5ea237c8e93cccd6"),
            ("Cargo.lock","c157be8a712c1d6a6639b0fec225bd488c613110e2271c8cb2ddab4639dccbec")):
            actual_inputs[name]=member(z,ix,rows,"candidate-hand-assets/"+name,digest)
        for name,path,digest in (
            ("startup-adapters.json",STARTUP_SUPPLEMENT_PATH,STARTUP_SUPPLEMENT_SHA),
            ("startup-bmi-pair.rs",STARTUP_HAND_PATH,STARTUP_HAND_SHA),
            ("startup-lz4-capabilities.rs",STARTUP_LZ4_PATH,STARTUP_LZ4_SHA),
            ("startup-registrations.json",STARTUP_REGISTRATION_PATH,STARTUP_REGISTRATION_SHA)):
            data=member(z,ix,rows,"candidate-startup-assets/"+name,digest);req(nd.raw(repo/path)==data,"different integrated startup source/hand asset "+name)
            actual_inputs[name]=data
        for name,path,digest in (("library-adapters.json",LIBRARY_MANIFEST_PATH,LIBRARY_MANIFEST_SHA),("Cargo.library.toml",LIBRARY_CARGO_PATH,LIBRARY_CARGO_SHA)):
            data=member(z,ix,rows,"candidate-library-assets/"+name,digest);req(nd.raw(repo/path)==data,"different integrated library source input "+name);actual_inputs[name]=data
        actual_inputs["adapters.json"]=member(z,ix,rows,"actual-v11-manifest.json","8a42bf8f6b0f618e31ce8d55f83a2aa4ed0ed7236080c8c46e3d2a11df7ffecb")
        copy_member(nd,z,ix,rows,"actual-v11-author-report.json",proof/"retained-actual-original-v11-author.json","11f47ae5c2e662a2702a02a73450ba5c84787642f86f1d7eacf2e69a957508f3")
        for name,digest in (("native-reference-result.json","ab82476918ceb697a789b0d9d21898e93b87a6427cfd6f8e97484b1f976948d1"),
            ("native-reference-process-receipt.json","51c4d2888558075c4556232e815e27397806551aa71bf3250869d80d1ebc94ac")):
            actual_inputs[name]=member(z,ix,rows,"candidate-runnable-assets/"+name,digest)
        for name in ("material-startup-adapters.json","observer-only-adapters.json","observer-only-regeneration-adapters.json",
            "opaque-stock-source-snapshot.json","startup-disposition.json","prior-caller.go","prior-material-startup-adapters.json",
            "prior-observer-adapters.json","prior-source-snapshot.json","prior-startup-disposition.json"):
            actual_inputs[name]=member(z,ix,rows,"actual-caller-regeneration-inputs/"+name)
        req(sha(actual_inputs["observer-only-regeneration-adapters.json"])==CURRENT_OUTER_SHA
            and sha(actual_inputs["opaque-stock-source-snapshot.json"])==CURRENT_SNAPSHOT_SHA
            and actual_inputs["prior-source-snapshot.json"]==historical_snapshot_raw
            and actual_inputs["prior-material-startup-adapters.json"]==nd.raw(repo/MATERIAL_MANIFEST_PATH,digest=MATERIAL_MANIFEST_SHA)
            and actual_inputs["prior-observer-adapters.json"]==nd.raw(repo/(SOURCE_ROOT+"observer-only-adapters.json"),digest="59870acbb86cd26b35a24ffcc9289b1bb9e5952ca3ca589bf3496092e32f6951")
            and sha(actual_inputs["prior-caller.go"])==PRIOR_CALLER_SHA,
            "different exact prior/current authored revision input bytes")
        current_snapshot=nd.object_json(actual_inputs["opaque-stock-source-snapshot.json"])
        req(current_snapshot["root"]==str(root) and current_snapshot["main"]==historical_snapshot["main"]
            and len(current_snapshot["packages"])==len(historical_snapshot["packages"])==168,"different exact retained revised source snapshot graph")
        current_cache=Path(env["GOCACHE"]);req(current_cache.resolve(strict=True)==current_cache,"different canonical actual current cache root")
        current_exports={}
        for row in current_snapshot["packages"]:
            path,digest=row["export_path"],row["export_sha256"]
            if not path:req(not digest,"different empty current selected export");continue
            content="retained-previous-actual-caller-regeneration-refusal/selected-export-content/"+digest
            data=member(z,ix,rows,content,digest)
            req(path not in current_exports,"duplicate actual current selected cache export path")
            existed=put_cache(nd,current_cache,path,digest,data)
            req(not existed,"unexpected current cache archive before exact retained restore")
            current_exports[path]=pin(data)
        req(len(current_exports)==167,"different exact retained selected archive count")
        nd.emit_json(proof/"ACTUAL-RESTORED-CURRENT-SELECTED-EXPORTS.json",current_exports)
        copy_member(nd,z,ix,rows,"RETAINED-ACTUAL-REVISED-CALLER-SOURCE-SELECTION.stdout",proof/"RETAINED-ACTUAL-REVISED-CALLER-SOURCE-SELECTION.stdout",
            "28bb648302c7797a1081b7053da3ca054edbd6de0b694ea167b7db61ec8e5a9e")
    with exact_known_archive(a.revised_runtime_artifact,CURRENT_RUNTIME_ARCHIVE) as z:
        ix,rows=archive_index(z,CURRENT_RUNTIME_ARCHIVE);nd.emit_json(proof/"RETAINED-ACTUAL-REVISED-RUNTIME-RAW-MEMBER-PINS.json",rows)
        nd.emit_json(proof/"ACTUAL-PRIOR-REVISED-RUNTIME-ARCHIVE-CUSTODY.json",{"raw_bytes":CURRENT_RUNTIME_ARCHIVE[0],"sha256":CURRENT_RUNTIME_ARCHIVE[1],
            "unique_members":len(rows),"member_roster_sha256":CURRENT_RUNTIME_ARCHIVE[3],"actual_expanded_bytes":sum(r["bytes"] for r in rows.values()),"expanded_byte_ceiling":CURRENT_RUNTIME_ARCHIVE[4]})
        preserve_runtime(nd,z,ix,rows,"",proof/"retained-actual-prior-revised-runtime",REVISED_RUNTIME_RESULT_SHA,
            prior_revised_crate,revised_census_raw,REVISED_PRIMARY,REVISED_LEDGER,native)
    PHASE="exact_one_revised_caller_and_historical_current_export_source_custody"
    caller=root/"cmd/readonly_full_probe/main.go";old_caller=nd.raw(caller,3919,PRIOR_CALLER_SHA)
    new_caller=nd.raw(repo/(SOURCE_ROOT+"revised-caller-main.go"),3981,CALLER_SHA)
    old_tail=b'    println("reader_done", checked && unchecked)\n}\n'
    new_tail=b'    println("reader_done", checked && unchecked)\n    regenerationMarker := int64(7)\n    _ = regenerationMarker\n}\n'
    req(old_caller==actual_inputs["prior-caller.go"] and old_caller.endswith(old_tail) and old_caller[:-len(old_tail)]+new_tail==new_caller,
        "different exact retained marker-only original caller source revision")
    mode=stat.S_IMODE(caller.lstat().st_mode);caller.chmod(mode|stat.S_IWUSR)
    try:
        with caller.open("wb") as f:f.write(new_caller)
    finally:caller.chmod(mode)
    expected["cmd/readonly_full_probe/main.go"]=pin(new_caller);check_source()
    old_pkgs={p["path"]:p for p in historical_snapshot["packages"]};new_pkgs={p["path"]:p for p in current_snapshot["packages"]}
    main_owner=current_snapshot["main"]
    req(len(old_pkgs)==len(new_pkgs)==168 and set(old_pkgs)==set(new_pkgs) and all(old_pkgs[k]==new_pkgs[k] for k in old_pkgs if k!=main_owner),
        "different exact original noncaller selected source/export identity")
    old_main=old_pkgs[main_owner];new_main=new_pkgs[main_owner];expected_main=dict(old_main)
    expected_main["files"]=[dict(f) for f in old_main["files"]]
    changed=[f for f in expected_main["files"] if f["physical"]==str(caller)]
    req(len(changed)==1 and changed[0]["sha256"]==PRIOR_CALLER_SHA and changed[0]["bytes"]==len(old_caller),"different exact old caller selected source")
    changed[0]["sha256"]=CALLER_SHA;changed[0]["bytes"]=len(new_caller)
    expected_main["export_path"]=new_main["export_path"];expected_main["export_sha256"]=new_main["export_sha256"]
    req(new_main==expected_main and old_main["export_sha256"]=="c1b2a1e912d6a80f037d6939c99a9e6b0a4fedf3fa20d48b6e9f7054e95402fb"
        and new_main["export_sha256"]=="1d7e6f9693542a7b5a1a01438419c9157f7f7538fb1a056e6e3cc732d6e2fb6d"
        and new_main["export_path"] in current_exports,"different exact historical/revised main selected archive")
    oldsha=old_main["export_sha256"]
    with zipfile.ZipFile(io.BytesIO(nd.raw(a.native_artifact,*FULL_NATIVE_ZIP))) as z:
        raw_members=z.infolist();raw_index={m.filename:m for m in raw_members}
        req(len(raw_members)==len(raw_index)==4428,"different historical native source archive")
        m=raw_index["native-selected-content/"+oldsha]
        req(not m.is_dir() and not m.flag_bits&1 and stat.S_IFMT(m.external_attr>>16) in (0,stat.S_IFREG) and 8<=m.file_size<=128*1024*1024,
            "different historical selected caller Go archive content member")
        data=z.read(m);req(len(data)==m.file_size,"different historical selected archive length")
        old_existed=put_cache(nd,current_cache,old_main["export_path"],oldsha,data)
    for row in current_snapshot["packages"]:
        for f in row["files"]:nd.raw(Path(f["physical"]),f["bytes"],f["sha256"])
        if row["export_path"]:req(sha(nd.raw(Path(row["export_path"])))==row["export_sha256"],"different exact current selected export archive")
    nd.emit_json(proof/"ACTUAL-HISTORICAL-AND-CURRENT-CALLER-EXPORT-CUSTODY.json",{
        "prior_historical_export":nd.record(Path(old_main["export_path"])),"actual_retained_revised_export":nd.record(Path(new_main["export_path"])),
        "old_export_preexisted":old_existed,"actual_current_selected_exports":len(current_exports),
        "host_go_list_replayed":False,"old_go_compilation":False,"native_reexecution":False})
    stage=caller.parent/"owned-v11-inputs";parent_mode=stat.S_IMODE(caller.parent.lstat().st_mode);caller.parent.chmod(parent_mode|stat.S_IWUSR)
    try:
        stage.mkdir(mode=0o700)
        for name,data in sorted(actual_inputs.items()):
            req(Path(name).name==name,"different safe exact authored input path")
            target=stage/name;nd.emit(target,data);target.chmod(0o444);expected[target.relative_to(root).as_posix()]=pin(data)
            nd.emit(proof/"ACTUAL-RETAINED-REVISION-INPUTS"/name,data)
    finally:stage.chmod(0o500);caller.parent.chmod(parent_mode)
    outer=stage/"observer-only-regeneration-adapters.json";descriptor=nd.object_json(actual_inputs[outer.name])
    req(descriptor["previous_output_dir"]==str(baseline_crate) and descriptor["previous_primary_sha256"]==PRIOR_PRIMARY
        and descriptor["previous_ownership_sha256"]==PRIOR_LEDGER and descriptor["current_observer_manifest_sha256"]==sha(actual_inputs["observer-only-adapters.json"])
        and descriptor["prior_source_snapshot_sha256"]==sha(historical_snapshot_raw) and descriptor["current_go_sha256"]==CALLER_SHA,
        "different exact retained authored current regeneration descriptor and previous output path")
    check_source()
    prior_baseline_runtime_census=nd.census(baseline_runtime)
    prior_revised_runtime_census=nd.census(proof/"retained-actual-prior-revised-runtime")
    def immutable_prior():
        req(nd.census(baseline_crate)==baseline_census and nd.census(prior_revised_crate)==revised_census
            and nd.census(baseline_runtime)==prior_baseline_runtime_census
            and nd.census(proof/"retained-actual-prior-revised-runtime")==prior_revised_runtime_census,
            "different prior immutable actual source or executed ELF/receipt custody")
    immutable_prior()
    return types.SimpleNamespace(
        repo=repo,
        tools=tools,
        proof=proof,
        nd_full=nd_full,
        nd=nd,
        native=native,
        historical_snapshot_raw=historical_snapshot_raw,
        historical_snapshot=historical_snapshot,
        reference=reference,
        work=work,
        root=root,
        go=go,
        go_pin=go_pin,
        env=env,
        expected=expected,
        check_source=check_source,
        profile=profile,
        baseline_crate=baseline_crate,
        prior_revised_crate=prior_revised_crate,
        baseline_census=baseline_census,
        revised_census=revised_census,
        revised_ledger=revised_ledger,
        actual_inputs=actual_inputs,
        stage=stage,
        outer=outer,
        descriptor=descriptor,
        immutable_prior=immutable_prior,
    )


def stage_additional_explicit_inputs(ctx,files):
    """Exact additional projection assets only; existing retained inputs remain immutable."""
    req(isinstance(files,dict) and files and ctx.stage.is_absolute() and ctx.stage.resolve(strict=True)==ctx.stage
        and not ctx.stage.is_symlink(),"different explicit projection input staging root")
    ctx.check_source();ctx.immutable_prior()
    mode=stat.S_IMODE(ctx.stage.lstat().st_mode)
    req(mode==0o500,"different prior immutable explicit source input directory mode")
    for name,data in files.items():
        req(Path(name).name==name and name not in ctx.actual_inputs and isinstance(data,bytes) and data
            and not os.path.lexists(ctx.stage/name),"different fresh explicit input path or prior input overwrite")
    ctx.stage.chmod(mode|stat.S_IWUSR)
    try:
        for name,data in sorted(files.items()):
            target=ctx.stage/name;ctx.nd.emit(target,data);target.chmod(0o444)
            ctx.expected[target.relative_to(ctx.root).as_posix()]=pin(data)
            ctx.nd.emit(ctx.proof/"ACTUAL-NEW-EXPLICIT-PROJECTION-INPUTS"/name,data)
    finally:
        ctx.stage.chmod(mode)
    ctx.check_source();ctx.immutable_prior()

def build_fresh_integrated_compiler(ctx):
    global PHASE
    nd,proof,work,env,go,repo,check_source,immutable_prior=(ctx.nd,ctx.proof,ctx.work,ctx.env,ctx.go,ctx.repo,ctx.check_source,ctx.immutable_prior)
    PHASE="build_fresh_actual_integrated_compiler_under_pinned_sdk"
    for name in ("compiler-cache","compiler-gopath","compiler-modcache"):(work/name).mkdir()
    build_env=dict(env,GOCACHE=str(work/"compiler-cache"),GOPATH=str(work/"compiler-gopath"),GOMODCACHE=str(work/"compiler-modcache"))
    compiler=proof/"go2rust"
    nd.command(proof,"compiler-build",[go,"build","-p=2","-trimpath","-buildvcs=false","-mod=readonly","-o",compiler,"."],repo,build_env,timeout=600)
    compiler_pin=nd.record(compiler);check_source();immutable_prior()
    return compiler,compiler_pin

def run_fresh_integrated_translation(ctx,compiler,outer,output,phase):
    global PHASE,LAUNCHED
    nd,proof,env,root,nd_full,check_source,immutable_prior=(ctx.nd,ctx.proof,ctx.env,ctx.root,ctx.nd_full,ctx.check_source,ctx.immutable_prior)
    PHASE=phase
    argv=[str(x) for x in (compiler,"translate","--backend","typed-ir","--source",root,"--package",nd_full.SELECTOR,
        "--tests","omit","--postprocess","none","--manual-adapters",outer,"--out",output)]
    nd.emit_json(proof/"translation.request.json",{"argv":argv,"cwd":str(root),"environment":env})
    started=time.monotonic_ns();LAUNCHED=True
    try:result=subprocess.run(argv,cwd=root,env=env,stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=2700,check=False)
    except subprocess.TimeoutExpired as e:
        nd.emit(proof/"translation.stdout",e.stdout or b"");nd.emit(proof/"translation.stderr",e.stderr or b"")
        nd.emit_json(proof/"translation.status.json",{"timed_out":True,"elapsed_ns":time.monotonic_ns()-started});raise
    nd.emit(proof/"translation.stdout",result.stdout);nd.emit(proof/"translation.stderr",result.stderr)
    nd.emit_json(proof/"translation.status.json",{"exit":result.returncode,"elapsed_ns":time.monotonic_ns()-started,
        "stdout_sha256":sha(result.stdout),"stderr_sha256":sha(result.stderr)})
    check_source();immutable_prior()
    return result

def main():
    global PHASE,PROOF,LAUNCHED
    parser=argparse.ArgumentParser(description=__doc__)
    add_retained_observer_source_arguments(parser)
    a=parser.parse_args()
    ctx=prepare_retained_observer_inputs(a)
    proof=ctx.proof
    nd=ctx.nd
    nd_full=ctx.nd_full
    root=ctx.root
    env=ctx.env
    go=ctx.go
    profile=ctx.profile
    actual_inputs=ctx.actual_inputs
    descriptor=ctx.descriptor
    baseline_census=ctx.baseline_census
    revised_census=ctx.revised_census
    revised_ledger=ctx.revised_ledger
    baseline_crate=ctx.baseline_crate
    prior_revised_crate=ctx.prior_revised_crate
    immutable_prior=ctx.immutable_prior
    compiler,compiler_pin=build_fresh_integrated_compiler(ctx)
    output=proof/"generated-observer-only-integrated-revised"
    result=run_fresh_integrated_translation(ctx,compiler,ctx.outer,output,"actual_new_integrated_compiler_fresh_revised_observer_translation")
    if result.returncode!=0:
        req(not os.path.lexists(output),"refused actual integrated compiler output must not emit source")
        raise ValueError("actual new integrated compiler refused current revised source; see exact raw translation status/stderr")
    req(not result.stderr and output.is_dir() and output.resolve(strict=True)==output and compiler_pin==nd.record(compiler)
        and nd.effective(proof,"go-env-after",go,root,env)==profile,"different actual integrated revised source emission")
    PHASE="validate_fresh_integrated_revised_source_complete_ownership"
    census=nd.census(output);primary=nd.object_json(nd.raw(output/PRIMARY));ledger=nd.object_json(nd.raw(output/LEDGER))
    pr,lr=validate_physical(primary,ledger,census)
    req(primary["request_sha256"]==sha(actual_inputs["observer-only-adapters.json"]) and ledger["compiler_sha256"]==compiler_pin["sha256"]
        and REGEN in census and pr[REGEN]==lr[REGEN] and pr[REGEN]["role"]=="compiler_generated_observer_only_regeneration_receipt",
        "different actual integrated new compiler/request/current regeneration receipt")
    regen=nd.object_json(nd.raw(output/REGEN));changes=regen["actual_changed_generated_declarations"]
    req(regen["status"]=="actual_caller_only_regenerated_source_preserved_hand_ownership_not_yet_observed"
        and regen["trusted_prior_primary_sha256"]==PRIOR_PRIMARY and regen["trusted_prior_ownership_sha256"]==PRIOR_LEDGER
        and regen["prior_go_sha256"]==PRIOR_CALLER_SHA and regen["actual_revised_go_sha256"]==CALLER_SHA
        and regen["actual_prior_source_directory_immutable"] is True and regen["requires_actual_revised_frozen_fixture_external_parity"] is True
        and len(changes)==1 and changes[0]["generated_declaration"]==descriptor["changed_generated_declarations"][0]
        and changes[0]["prior_rust_path"]==changes[0]["current_rust_path"]
        and changes[0]["prior_rust_sha256"]==baseline_census[changes[0]["prior_rust_path"]]["sha256"]
        and changes[0]["current_rust_sha256"]==census[changes[0]["current_rust_path"]]["sha256"]
        and changes[0]["current_rust_sha256"]!=changes[0]["prior_rust_sha256"],
        "different exact fresh integrated actual changed mapped caller source receipt")
    def stable_hand(row):return (row["source"],row["stable_checked_contract"],row["stable_hand_state_access"])
    req(sorted((stable_hand(r) for r in ledger["manual_declarations"]),key=lambda row:row[0]["id"])
        ==sorted((stable_hand(r) for r in revised_ledger["manual_declarations"]),key=lambda row:row[0]["id"])
        and ledger["user_owned_assets"]==revised_ledger["user_owned_assets"] and len(ledger["user_owned_assets"])==10
        and ledger["stable_original_startup_adapter_contracts"]==revised_ledger["stable_original_startup_adapter_contracts"]
        and ledger["actual_source_files"]==revised_ledger["actual_source_files"],
        "different stable exact prior revised source/hand/startup ownership identities")
    for asset in ledger["user_owned_assets"]:
        path=asset["rust_path"];req(census[path]==baseline_census[path]==revised_census[path]
            and nd.raw(output/path)==nd.raw(baseline_crate/path)==nd.raw(prior_revised_crate/path),"different exact hand/source asset bytes across all three outputs")
    req(ledger["actual_archive_native_input_sha256"]==revised_ledger["actual_archive_native_input_sha256"]
        and ledger["actual_archive_pin_sha256"]==revised_ledger["actual_archive_pin_sha256"]
        and ledger["cargo_manifest_sha256"]==revised_ledger["cargo_manifest_sha256"] and ledger["cargo_lock_sha256"]==revised_ledger["cargo_lock_sha256"],
        "different exact same retained revised archive/native input and Cargo identities")
    immutable_prior()
    nd.emit_json(proof/"GENERATED-OBSERVER-ONLY-PHYSICAL-CENSUS.json",census)
    nd.emit_json(proof/"RESULT.json",{"schema":"treedb-original-observer-only-integrated-caller-qualification/v1",
        "status":"OBSERVER_ONLY_SOURCE_EMITTED_NOT_EXECUTED","actual_caller_only_regenerated":True,"runnable_entrypoint":True,"rust_emitted":True,
        "actual_new_integrated_compiler":compiler_pin,"actual_generated_census":nd.record(proof/"GENERATED-OBSERVER-ONLY-PHYSICAL-CENSUS.json"),
        "actual_primary_receipt":nd.record(output/PRIMARY),"actual_ownership_ledger":nd.record(output/LEDGER),"actual_regeneration_receipt":nd.record(output/REGEN),
        "actual_prior_baseline_primary_sha256":PRIOR_PRIMARY,"actual_prior_revised_primary_sha256":REVISED_PRIMARY,
        "actual_prior_revised_ownership_sha256":REVISED_LEDGER,"actual_prior_baseline_runtime_immutable":True,"actual_prior_revised_runtime_immutable":True,
        "source_startup_execution_authority":False,"original_unentered_startup_executed":False,"universal_original_startup_equivalence":False,
        "original_runtime_parity":False,"rust_runtime_executed":False,"native_reexecution":False,"prior_rust_reexecution":False,
        "prior_compiler_build_reexecution":False,"host_go_list_reexecution":False,"manifest_author_reexecution":False})

if __name__=="__main__":
    try:main()
    except (OSError,ValueError,TypeError,AttributeError,KeyError,RuntimeError,subprocess.TimeoutExpired,zipfile.BadZipFile) as e:
        if PROOF is not None:(PROOF/"STOP.json").write_text(json.dumps({"phase":PHASE,"reason":str(e),"translation_launched":LAUNCHED},indent=2)+"\n")
        print("STOP: "+str(e),file=sys.stderr);sys.exit(1)
