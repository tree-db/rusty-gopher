#!/usr/bin/env python3
"""Fresh current integrated compiler, source-only rejoin of the previously
actually qualified original projected Has. No historic compiler, source
translation, native, provider-unit or Rust application replay."""
import argparse,hashlib,json,os,stat,subprocess,sys,types,zipfile
from pathlib import Path
SHARED_SOURCE_SHA="0b01bdcaa1723ae1e2e861559b93137b9ad39c2a038078b04dd9de8cbeb02f82"
SHARED_RUNTIME_SHA="9458c96f0886f110f96a2b589f034e54dfbb4ae85f5ca020d29706fffb69a30c"
PRIOR_SOURCE=(112272185,"e046b30dcfaf0a47e0c98fd1aad972cf409eb6882e9e13604ca35e53a70ca436",928,
    "6f21dca8d99db036eb8cdbc4f5a834a9d0836f1ac02b76ecfb955857f7f35b74",269707795)
PRIOR_RUNTIME=(10128996,"24c97bec55b2feb33aa197037ecab895b3b78fabcd8580ab8959bbd235abe160",108,
    "47e230c4fff106e057e711e3beaff72cc5162d1c244ac79174b686cde3fe4e6e",52696945)
PRIOR_RUNTIME_RESULT="6fbd2e5ed0e2249238477334fcc919f47b505164375e84e8013b5511313c6af2"
PRIOR_CENSUS="3503c3a9f1bb2062efade6ab469ddcf104630ecb7ff33fe90687c719f0a6dcf8"
PRIMARY="go2rust-archived-owned-projected-methods-experiment.json"
PRIMARY_SHA="e792dff4752f3093328af28d032436d2def8aaa89ebde5c7611a1332b33e95b7"
LEDGER="go2rust-archived-owned-projected-methods-ownership.json"
LEDGER_SHA="1e7e8815822157f0efbbeef7102f31847446259f71b53985bad4b4e2f96d724d"
PRIOR_INPUT_FILES={"projected-v11-adapters.json","projected-library-adapters.json","projected-material-startup-adapters.json",
    "projected-startup-disposition.json","projected-observer-adapters.json","projected-methods-adapters.json",
    "projected-hand-operations.rs","projected-reader.rs","projected-startup-adapters.json","projected-startup-registrations.json"}
PRIOR_INPUT_PINS={
    "projected-hand-operations.rs": {
        "bytes": 7365,
        "sha256": "c4f07dbb744e19a9bf066ab3dd03cdcc27209bd9bea8082ed8c2097604659251"
    },
    "projected-library-adapters.json": {
        "bytes": 3833,
        "sha256": "775f2227177048c27f7b843df5dc9e5fb810f331ce13bf10d49511eb5986060d"
    },
    "projected-material-startup-adapters.json": {
        "bytes": 674,
        "sha256": "4a8bc3bd5661b5edab8c29cdfc8118018272cef283050ec53c73aee39c18527b"
    },
    "projected-methods-adapters.json": {
        "bytes": 3905,
        "sha256": "1f7f514339728862a4cd01e48dade51731178822cddbbd6ff6d74ee99191b0bc"
    },
    "projected-observer-adapters.json": {
        "bytes": 914,
        "sha256": "b8cebc361fbde2b152c5289423e6f1356052167781cfbf398f21f0c4942b552c"
    },
    "projected-reader.rs": {
        "bytes": 29053,
        "sha256": "357bb4404c10ad2b35b4b65dab414e578a06c4ecd64e40fa93e2bae78a03b8e2"
    },
    "projected-startup-adapters.json": {
        "bytes": 11269,
        "sha256": "0e7800e223c500488e75b4106b5184017efeb3fb1d2979b4c872a523c4281a2d"
    },
    "projected-startup-disposition.json": {
        "bytes": 269254,
        "sha256": "238e5a471f583d6cdae209b56713dface52dc769d1ba62ba6051cfcbff272eec"
    },
    "projected-startup-registrations.json": {
        "bytes": 3462,
        "sha256": "12ad681617531e89f71a1bc3e2b5281f4dc9e9ce4d05cbbc69738fad87cd60d1"
    },
    "projected-v11-adapters.json": {
        "bytes": 15151,
        "sha256": "7e616c828ed866566d852846e827c5ed61bfaa9a90038325412d7c7f3c2ee71e"
    }
}
PROJECTED_FIXTURE="testdata/typed_ir/treedb_readonly_original_projected_methods/"
PIN_SOURCE_SHA="13a1d1f459ec2acd72325988ac11be45acae6c4944fc51d5e623992dd64da379"
def req(ok,msg):
    if not ok:raise ValueError(msg)
def sha(raw):return hashlib.sha256(raw).hexdigest()
def load_helper(path,digest,name):
    req(path.is_absolute() and path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode),"different exact helper physical path")
    raw=path.read_bytes();req(sha(raw)==digest,"different exact helper bytes")
    m=types.ModuleType(name);m.__file__=str(path);exec(compile(raw,str(path),"exec"),m.__dict__)
    return m

def restore_actual_projected_source(shared,runtime,ctx,archive):
    nd=ctx.nd;proof=ctx.proof;prior=proof/"RETAINED-ACTUAL-PROJECTED-CRATE"
    with shared.exact_known_archive(archive,PRIOR_SOURCE) as z:
        ix,rows=shared.archive_index(z,PRIOR_SOURCE)
        census_raw=shared.member(z,ix,rows,"GENERATED-PROJECTED-METHODS-PHYSICAL-CENSUS.json",PRIOR_CENSUS)
        census=nd.object_json(census_raw);prefix="generated-projected-methods/"
        req(len(census)==178 and sum(name.endswith(".rs") for name in census)==171
            and {name[len(prefix):] for name in ix if name.startswith(prefix)}==set(census),
            "different exact original projected actual emitted crate roster")
        for name,pin in sorted(census.items()):
            data=shared.member(z,ix,rows,prefix+name);req(shared.pin(data)==pin,"different prior actual source leaf")
            nd.emit(prior/name,data)
        result=nd.object_json(shared.member(z,ix,rows,"RESULT.json","0ac3b67971e100d351bdb5fdb8ad71d44521292355946f7296ee5cbeb000022c"))
        req(result["status"]=="PROJECTED_METHODS_SOURCE_EMITTED_NOT_EXECUTED" and result["rust_emitted"] is True
            and result["actual_primary_receipt"]["sha256"]==PRIMARY_SHA and result["actual_ownership_ledger"]["sha256"]==LEDGER_SHA
            and result["actual_generated_census"]["sha256"]==PRIOR_CENSUS and result["actual_retained_manual_count"]==12
            and result["actual_projected_lower_hand"]=="go.method/v1:treedb.dev/internal/tree#Tree.GetEntry"
            and result["native_reexecution"] is False and result["prior_rust_reexecution"] is False,
            "different exact prior genuine projected source result scope")
        nd.emit(proof/"RETAINED-ACTUAL-PROJECTED-SOURCE-RESULT.json",shared.member(z,ix,rows,"RESULT.json"))
        current_inputs={}
        prefix="ACTUAL-NEW-EXPLICIT-PROJECTION-INPUTS/"
        metadata=nd.object_json(shared.member(z,ix,rows,"EXACT-PROJECTED-METHODS-INPUT-METADATA-PINS.json","2904d3d5199d70038c3700c6f27ad7c711e4f4917bb70cae5edb992036d956ad"))
        measured=nd.object_json(shared.member(z,ix,rows,"EXACT-MEASURED-PROJECTED-METADATA-CHAIN-CORRECTION.json","3d0013610bb7796862456a1e2de7de24a1190e890df539c3e9ed899744beba0a"))
        req(metadata["actual_new_inputs"]==PRIOR_INPUT_PINS and set(metadata["actual_new_inputs"])==PRIOR_INPUT_FILES and {n[len(prefix):] for n in ix if n.startswith(prefix)}==PRIOR_INPUT_FILES
            and metadata["no_prior_author_reexecution"] is True and measured["independent_physical_nested_manifest_and_asset_joins"] is True
            and measured["same_actual_v11_resource_path"]=="projected-v11-adapters.json"
            and measured["unchanged_startup_adapter_rows"]==4 and measured["unchanged_opaque_registration_rows"]==1,
            "different prior actual qualified corrected explicit nested input roster")
        for name in sorted(PRIOR_INPUT_FILES):
            data=shared.member(z,ix,rows,prefix+name)
            req(shared.pin(data)==metadata["actual_new_inputs"][name],"different exact prior qualified projected input raw member")
            current_inputs[name]=data;nd.emit(proof/"RETAINED-ACTUAL-QUALIFIED-PROJECTED-INPUTS"/name,data)
        for name in ("adapters.json","library-adapters.json","startup-adapters.json","startup-registrations.json","material-startup-adapters.json",
            "startup-disposition.json","observer-only-adapters.json","opaque-stock-source-snapshot.json"):
            req(shared.member(z,ix,rows,"ACTUAL-RETAINED-REVISION-INPUTS/"+name)==ctx.actual_inputs[name],
                "different unchanged prior exact qualified original input "+name)
        nd.emit_json(proof/"RETAINED-ACTUAL-PROJECTED-SOURCE-RAW-PINS.json",rows)
    req(nd.census(prior)==census,"different exact prior actual immutable source crate")
    runtime.validate_actual_runnable_source(prior,census,PRIMARY_SHA,LEDGER_SHA,True)
    nd.emit(proof/"RETAINED-ACTUAL-PROJECTED-CENSUS.json",census_raw)
    nd.readonly(prior)
    old=ctx.immutable_prior
    def immutable():
        old()
        req(nd.census(prior)==census,"different immutable prior actual projected source")
    ctx.immutable_prior=immutable;immutable();ctx.check_source()
    return prior,census,census_raw,current_inputs


def retain_qualified_projected_runtime(shared,ctx,prior,prior_census,census_raw,runtime_archive):
    nd=ctx.nd;proof=ctx.proof
    runtime_dir=proof/"RETAINED-ACTUAL-PROJECTED-RUNTIME"
    with shared.exact_known_archive(runtime_archive,PRIOR_RUNTIME) as z:
        ix,rows=shared.archive_index(z,PRIOR_RUNTIME)
        nd.emit_json(proof/"RETAINED-ACTUAL-PROJECTED-RUNTIME-RAW-PINS.json",rows)
        names=["RESULT.json","ACTUAL-EMITTED-RUNNABLE-CENSUS.json","ACTUAL-RUNNABLE-PRIMARY.json","ACTUAL-RUNNABLE-OWNERSHIP.json",
            "FULL-READONLY-INPUT-FREEZE.json","RETAINED-NATIVE-ALL-ITEM-PROOF.json"]
        for mode in ("debug","release"):
            names.extend(mode+"-"+name for name in ("actual-linked-runnable-source.json","detached-original-reader.request.json",
                "detached-original-reader.status.json","detached-original-reader.stdout","detached-original-reader.stderr","executable.bin",
                "independent-all-item-transcript-proof.json","runnable-build.request.json","runnable-build.status.json","runnable-build.stdout",
                "runnable-build.stderr","runnable.d"))
        for name in names:shared.copy_member(nd,z,ix,rows,name,runtime_dir/name,PRIOR_RUNTIME_RESULT if name=="RESULT.json" else None)
        runtime_result=nd.object_json(nd.raw(runtime_dir/"RESULT.json"))
        req(runtime_result["schema"]=="original-generated-archived-owned-projected-methods-experiment-offline-parity/v1"
            and runtime_result["status"]=="PASS" and runtime_result["native_reexecution"] is False
            and runtime_result["actual_runnable_compiled"] is True and runtime_result["rust_runtime_executed"] is True
            and runtime_result["original_runtime_parity"] is True and runtime_result["actual_frozen_database_immutable"] is True
            and runtime_result["source_startup_execution_authority"] is False and runtime_result["original_unentered_startup_executed"] is False
            and runtime_result["universal_original_startup_equivalence"] is False and runtime_result["trusted_primary_sha256"]==PRIMARY_SHA
            and runtime_result["trusted_ownership_sha256"]==LEDGER_SHA
            and nd.raw(runtime_dir/"ACTUAL-EMITTED-RUNNABLE-CENSUS.json")==census_raw
            and nd.raw(runtime_dir/"ACTUAL-RUNNABLE-PRIMARY.json")==nd.raw(prior/PRIMARY)
            and nd.raw(runtime_dir/"ACTUAL-RUNNABLE-OWNERSHIP.json")==nd.raw(prior/LEDGER),
            "different actual prior projected runtime qualification scope")
        actual_freeze=nd.object_json(nd.raw(runtime_dir/"FULL-READONLY-INPUT-FREEZE.json"))
        native_raw=shared.member(z,ix,rows,"retained-native/FULL-READONLY-INPUT-FREEZE.json","8b15ccb82e1ca9af41ec08b0f4f2c5944b3a4b531fd75de6a35e2a376c008038")
        req(len(native_raw)==2753,"different actual retained native freeze raw size")
        native_freeze=nd.object_json(native_raw)
        nd.emit(runtime_dir/"RETAINED-NATIVE-FULL-READONLY-INPUT-FREEZE.json",native_raw)
        for path,digest,length in (
            (proof/"retained-actual-baseline-observer-runtime/FULL-READONLY-INPUT-FREEZE.json","158331ae4f1346d06ef5a82026f97a3126d8f19b7b57060d021ea5522937026d",2743),
            (proof/"retained-actual-prior-revised-runtime/FULL-READONLY-INPUT-FREEZE.json","6266545191ab3ecdd1ac3e55feaf75c34844e6be447270480b585ef81523a33e",2779)):
            raw=nd.raw(path); req(len(raw)==length and sha(raw)==digest,"different actual earlier freeze raw bytes")
            earlier=nd.object_json(raw)
            req(earlier["actual_database"]==native_freeze["actual_database"] and earlier["actual_database_directories"]==native_freeze["actual_database_directories"],"different earlier actual frozen database")
        req(len(native_freeze["actual_database"])==11 and len(native_freeze["actual_database_directories"])==4,"different native actual DB census")
        req(actual_freeze["actual_database"]==native_freeze["actual_database"]
            and actual_freeze["actual_database_directories"]==native_freeze["actual_database_directories"],
            "different exact prior actual projected runtime frozen original DB")
        for mode,row in zip(("debug","release"),runtime_result["profiles"],strict=True):
            exe=runtime_dir/(mode+"-executable.bin");exe.chmod(0o400);binary=nd.raw(exe)
            linked=nd.object_json(nd.raw(runtime_dir/(mode+"-actual-linked-runnable-source.json")))
            req(row["mode"]==mode and binary.startswith(b"\x7fELF") and shared.pin(binary)==row["executable"]
                and nd.object_json(nd.raw(runtime_dir/(mode+"-runnable-build.status.json")))["exit"]==0
                and nd.object_json(nd.raw(runtime_dir/(mode+"-detached-original-reader.status.json")))["exit"]==0
                and nd.raw(runtime_dir/(mode+"-detached-original-reader.stdout"))==ctx.native["reader-proof/native-reference.stdout"]
                and nd.raw(runtime_dir/(mode+"-detached-original-reader.stderr"))==ctx.native["reader-proof/native-reference.stderr"]
                and nd.raw(runtime_dir/(mode+"-independent-all-item-transcript-proof.json"))==nd.raw(runtime_dir/"RETAINED-NATIVE-ALL-ITEM-PROOF.json")
                and row["actual_linked_generated_rust"]==171
                and linked["generated"]=={name:pin for name,pin in prior_census.items() if name.endswith(".rs")}
                and len(linked["retained_dependencies"])==50,
                "different exact prior actual projected ELF, source links or full retained native raw streams")
        unit_raw=shared.member(z,ix,rows,"ACTUAL-NEW-PROJECTED-ENTRY-PROVIDER-TESTS.json","c9785840031c254b42e76caeeabd163bbe685e2ddb104772738d1eb473a1eb3d")
        unit=nd.object_json(unit_raw)
        req(unit==runtime_result["actual_new_projected_entry_provider_tests"]
            and unit["schema"]=="treedb-projected-entry-provider-new-tests/v1"
            and unit["only_selected_leaf_record_reads"] is True and unit["user_value_record_read"] is False
            and unit["stored_tombstone_on_this_user_root_claimed"] is False
            and len(unit["actual_tests"])==2 and all(row["actual_one_unit_passed"] is True for row in unit["actual_tests"])
            and [row["actual_found_lookup_count"] for row in unit["actual_tests"]]==[0,8]
            and [row["actual_missing_lookup_count"] for row in unit["actual_tests"]]==[0,8],
            "different actual prior projected provider tests or physical leaf-read scope")
        nd.emit(runtime_dir/"ACTUAL-NEW-PROJECTED-ENTRY-PROVIDER-TESTS.json",unit_raw)
        for name in sorted(ix):
            if name.startswith("neutral-entry-flags.") or name.startswith("physical-entry-flags-read-trace."):
                nd.emit(runtime_dir/name,shared.member(z,ix,rows,name))
    nd.readonly(runtime_dir)
    old_immutable=ctx.immutable_prior;prior_run_census=nd.census(runtime_dir)
    def immutable():
        old_immutable()
        req(nd.census(runtime_dir)==prior_run_census,"different immutable prior actual projected runtime evidence")
    ctx.immutable_prior=immutable;immutable();ctx.check_source()
    return runtime_result

def stage_exact_current_inputs(shared,ctx,files):
    nd=ctx.nd;old=ctx.actual_inputs
    req(set(files)==PRIOR_INPUT_FILES,"different exact current projected authored raw input roster")
    source_pins=nd.raw(ctx.repo/(PROJECTED_FIXTURE+"projection-source-pins.json"),digest=PIN_SOURCE_SHA)
    pinned=nd.object_json(source_pins);outer=nd.object_json(files["projected-methods-adapters.json"])
    req(set(outer)-set(pinned)=={"observer_manifest_file","observer_manifest_sha256"}
        and {k:outer[k] for k in pinned}==pinned,"different actual current original projected source descriptor")
    for stage,repo_name in (("projected-hand-operations.rs","hand_operations.rs"),("projected-reader.rs","reader.rs")):
        req(nd.raw(ctx.repo/(PROJECTED_FIXTURE+repo_name))==files[stage],"different exact prior qualified current projected hand asset")
    shared.stage_additional_explicit_inputs(ctx,files)
    # Independent physical re-read of all manifest/asset/lock joins before
    # the first actual checked source acquisition.
    staged={**old,**files}
    def physical(name):
        req(name in staged and Path(name).name==name,"different exact nested manifest leaf path")
        path=ctx.stage/name;req(path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode)
            and nd.raw(path)==staged[name],"different exact staged nested physical bytes "+name)
        return staged[name]
    def joined(obj,file_key,sha_key):
        name=obj[file_key];data=physical(name)
        req(sha(data)==obj[sha_key],"different exact joined nested file digest "+name)
        return name,nd.object_json(data)
    outer_checked=nd.object_json(physical("projected-methods-adapters.json"))
    obs_name,obs=joined(outer_checked,"observer_manifest_file","observer_manifest_sha256")
    mat_name,mat=joined(obs,"material_manifest_file","material_manifest_sha256")
    disp_name,disp=joined(obs,"startup_disposition_file","startup_disposition_sha256")
    lib_name,lib=joined(mat,"library_manifest_file","library_manifest_sha256")
    reg_name,reg=joined(mat,"registration_manifest_file","registration_manifest_sha256")
    start_name,start=joined(reg,"startup_manifest_file","startup_manifest_sha256")
    library_resource,resource=joined(lib,"resource_manifest_file","resource_manifest_sha256")
    startup_resource,start_resource=joined(start,"source_manifest_file","source_manifest_sha256")
    req(library_resource==startup_resource=="projected-v11-adapters.json" and resource==start_resource
        and len({obs_name,mat_name,disp_name,lib_name,reg_name,start_name,library_resource})==7
        and disp["combined_input_sha256"]==sha(physical(mat_name))
        and disp["stock_source_snapshot_sha256"]==mat["opaque_source_snapshot_sha256"]
        and sha(physical(mat["opaque_source_snapshot_file"]))==mat["opaque_source_snapshot_sha256"]
        and sha(physical(lib["cargo_library_manifest_file"]))==lib["cargo_library_manifest_sha256"],
        "different exact common V11 physical path/bytes or downstream material/startup digest joins")
    for asset in resource["hand_assets"]+obs["startup_hand_modules"]+[row["hand"] for row in start["startup_adapters"]]:
        req(sha(physical(asset["rust_file"]))==asset["rust_sha256"],"different exact explicit joined hand asset")
    cargo=resource["cargo"];profile=disp["language_runtime_bootstrap_profile"]
    req(sha(physical(cargo["manifest_file"]))==cargo["manifest_sha256"] and sha(physical(cargo["lock_file"]))==cargo["lock_sha256"]
        and sha(physical(profile["native_reference_result_file"]))==profile["native_reference_result_sha256"]
        and sha(physical(profile["native_reference_process_receipt_file"]))==profile["native_reference_process_receipt_sha256"]
        and len({mat_name,lib_name,reg_name,start_name,library_resource,lib["cargo_library_manifest_file"],cargo["manifest_file"],cargo["lock_file"],mat["opaque_source_snapshot_file"]})==9,
        "different exact joined Cargo, native historical profile data or distinct compiler input paths")
    req(sha(physical(resource["resource"]["rust_file"]))==resource["resource"]["rust_sha256"]
        and sha(physical(outer_checked["hand_provider"]["rust_file"]))==outer_checked["hand_provider"]["rust_sha256"],
        "different exact shared owner/lower hand source")
    nd.emit_json(ctx.proof/"ACTUAL-QUALIFIED-PROJECTED-INPUTS-REJOIN.json",{
        "exact_prior_qualified_input_raw_files":{k:shared.pin(v) for k,v in sorted(files.items())},
        "same_actual_v11_resource_path":library_resource,"physical_nested_manifest_and_asset_joins":True,
        "prior_author_reexecution":False,"host_go_list_reexecution":False})
    return ctx.stage/"projected-methods-adapters.json"

def retain_measured_stop(shared,ctx,archive):
    expected=(29089813,"30190cf594866380194d9976d155bc9d0e3bdbd589ee59f5045807a71aa30bca",704,
        "63cee9ddd1d877b4eb42f0dcf42832c7fa6d23c2f789e0904e85ec0ad309a190",156012773)
    with shared.exact_known_archive(archive,expected) as z:
        ix,rows=shared.archive_index(z,expected)
        raw=shared.member(z,ix,rows,"STOP.json","a92a8642ce8a0332bfcd8f942061df3edb8e378b00099c242d3b97ad6f7f6d41")
        stop=ctx.nd.object_json(raw)
        req(len(raw)==154 and stop["phase"]=="retain_exact_prior_actual_projected_source_and_runtime"
            and stop["reason"]=="'FULL-READONLY-INPUT-FREEZE.json'" and stop["translation_launched"] is False
            and not any(x in ix for x in ("go2rust","translation.status.json","compiler-build.status.json")),
            "different exact measured previous source-only STOP")
        ctx.nd.emit(ctx.proof/"RETAINED-FIRST-MAINTAINED-SOURCE-ONLY-STOP.json",raw)
        ctx.nd.emit_json(ctx.proof/"RETAINED-FIRST-MAINTAINED-SOURCE-ONLY-RAW-PINS.json",rows)
    raw=archive.read_bytes();req(shared.pin(raw)=={"bytes":expected[0],"sha256":expected[1]},"different exact archived prior STOP")
    ctx.nd.emit(ctx.proof/"RETAINED-FIRST-MAINTAINED-SOURCE-ONLY-STOP.zip",raw)
    (ctx.proof/"RETAINED-FIRST-MAINTAINED-SOURCE-ONLY-STOP.zip").chmod(0o400)

def qualify(shared,runtime,a):
    ctx=shared.prepare_retained_observer_inputs(a)
    nd=ctx.nd;proof=ctx.proof
    retain_measured_stop(shared,ctx,a.previous_stop_artifact)
    shared.PHASE="retain_exact_prior_actual_projected_source_and_runtime"
    prior,prior_census,prior_census_raw,files=restore_actual_projected_source(shared,runtime,ctx,a.projected_source_artifact)
    retain_qualified_projected_runtime(shared,ctx,prior,prior_census,prior_census_raw,a.projected_runtime_artifact)
    shared.PHASE="restore_exact_qualified_projected_authored_bytes"
    outer=stage_exact_current_inputs(shared,ctx,files)
    compiler,compiler_pin=shared.build_fresh_integrated_compiler(ctx)
    output=proof/"generated-projected-methods-current-integrated"
    result=shared.run_fresh_integrated_translation(ctx,compiler,outer,output,"actual_new_integrated_compiler_projected_source_only_rejoin")
    if result.returncode!=0:
        req(not os.path.lexists(output),"refused current integrated output must not emit source")
        raise ValueError("actual current integrated projected source-only translation refused; raw diagnostic retained")
    req(not result.stderr and output.is_dir() and output.resolve(strict=True)==output and compiler_pin==nd.record(compiler)
        and nd.effective(proof,"go-env-after",ctx.go,ctx.root,ctx.env)==ctx.profile,"different current actual projected source-only result")
    shared.PHASE="compare_current_actual_integrated_source_to_prior_qualified_physical_output"
    census=nd.census(output);primary_raw=nd.raw(output/PRIMARY);ledger_raw=nd.raw(output/LEDGER)
    paths=sorted(set(census)|set(prior_census))
    changed=[{"path":p,"prior":prior_census.get(p),"current":census.get(p)} for p in paths if census.get(p)!=prior_census.get(p)]
    nonreceipt=[row for row in changed if row["path"] not in (PRIMARY,LEDGER)]
    nd.emit_json(proof/"ACTUAL-CURRENT-PROJECTED-PHYSICAL-SOURCE-COMPARISON.json",{
        "prior_physical_count":len(prior_census),"current_physical_count":len(census),
        "prior_actual_primary_sha256":PRIMARY_SHA,"prior_actual_ledger_sha256":LEDGER_SHA,
        "current_actual_primary_sha256":sha(primary_raw),"current_actual_ledger_sha256":sha(ledger_raw),
        "all_changed_physical_rows":changed,"nonreceipt_changed_physical_rows":nonreceipt,
        "all_nonreceipt_physical_source_identical":not nonreceipt,
        "prior_actual_runtime_evidence_historical":True,"current_runtime_executed":False})
    nd.emit_json(proof/"CURRENT-PROJECTED-PHYSICAL-CENSUS.json",census)
    runtime.validate_actual_runnable_source(output,census,sha(primary_raw),sha(ledger_raw),True)
    primary=nd.object_json(primary_raw);ledger=nd.object_json(ledger_raw)
    prior_primary=nd.object_json(nd.raw(prior/PRIMARY));prior_ledger=nd.object_json(nd.raw(prior/LEDGER))
    req(primary["request_sha256"]==prior_primary["request_sha256"]==sha(files["projected-observer-adapters.json"])
        and primary["projected_outer_request_sha256"]==prior_primary["projected_outer_request_sha256"]==sha(files["projected-methods-adapters.json"])
        and ledger["compiler_sha256"]==compiler_pin["sha256"],"different actual current integrated compiler/input identities")
    stable=lambda row:(row["source"],row["stable_checked_contract"],row["stable_hand_state_access"])
    req(sorted((stable(row) for row in ledger["manual_declarations"]),key=lambda row:row[0]["id"])
        ==sorted((stable(row) for row in prior_ledger["manual_declarations"]),key=lambda row:row[0]["id"])
        and ledger["user_owned_assets"]==prior_ledger["user_owned_assets"]
        and ledger["prior_manual_contract_custody_only"]==prior_ledger["prior_manual_contract_custody_only"]
        and ledger["projected_lower"]["source"]==prior_ledger["projected_lower"]["source"]
        and ledger["projected_lower"]["actual_checked_projected_hand_descriptor"]==prior_ledger["projected_lower"]["actual_checked_projected_hand_descriptor"]
        and ledger["stable_original_startup_adapter_contracts"]==prior_ledger["stable_original_startup_adapter_contracts"],
        "different stable actual projected hand ownership/source ABI identities")
    req(ledger["actual_archive_pin_sha256"]==prior_ledger["actual_archive_pin_sha256"]
        and ledger["actual_archive_native_input_sha256"]==prior_ledger["actual_archive_native_input_sha256"]
        and ledger["cargo_manifest_sha256"]==prior_ledger["cargo_manifest_sha256"] and ledger["cargo_lock_sha256"]==prior_ledger["cargo_lock_sha256"]
        and ledger["actual_source_files"]==prior_ledger["actual_source_files"],
        "different exact same original selected source/archive/Cargo ownership")
    ctx.check_source();ctx.immutable_prior()
    req(not nonreceipt,"current integrated physical source differs from previous actual qualified output; no current runtime claim")
    nd.emit_json(proof/"RESULT.json",{"schema":"treedb-current-integrated-projected-has-source-only-rejoin/v1",
        "status":"PASS_CURRENT_SOURCE_ONLY_EXACT_PRIOR_RUNTIME_SOURCE_EQUIVALENCE",
        "actual_new_integrated_compiler":compiler_pin,"actual_current_primary":nd.record(output/PRIMARY),
        "actual_current_ownership":nd.record(output/LEDGER),"actual_current_census":nd.record(proof/"CURRENT-PROJECTED-PHYSICAL-CENSUS.json"),
        "physical_nonreceipt_source_identical":True,"actual_current_rust_files":sum(n.endswith(".rs") for n in census),
        "actual_retained_manual_count":12,"actual_separate_projected_lower_count":1,
        "prior_source_and_runtime_immutable":True,"historical_original_runtime_parity_previously_verified":True,
        "current_native_executed":False,"current_rust_executed":False,"current_provider_tests_executed":False,"current_cargo_executed":False,
        "prior_native_reexecution":False,"prior_rust_reexecution":False,"host_go_list_reexecution":False,"manifest_author_reexecution":False,
        "source_startup_execution_authority":False,"original_unentered_startup_executed":False,"universal_original_startup_equivalence":False})

def main():
    p=argparse.ArgumentParser(description=__doc__);p.add_argument("--repository",type=Path,required=True)
    preliminary,_=p.parse_known_args();repo=preliminary.repository.resolve(strict=True);tools=repo/"scripts/verify"
    shared=load_helper(tools/"qualify-treedb-original-observer-maintained.py",SHARED_SOURCE_SHA,"source_custody")
    runtime=load_helper(tools/"verify-treedb-original-observer-only-rust.py",SHARED_RUNTIME_SHA,"prior_source_validation")
    p=argparse.ArgumentParser(description=__doc__);shared.add_retained_observer_source_arguments(p)
    p.add_argument("--projected-source-artifact",type=Path,required=True);p.add_argument("--projected-runtime-artifact",type=Path,required=True)
    p.add_argument("--previous-stop-artifact",type=Path,required=True)
    a=p.parse_args()
    try:qualify(shared,runtime,a)
    except (OSError,ValueError,TypeError,AttributeError,KeyError,RuntimeError,subprocess.TimeoutExpired,zipfile.BadZipFile) as e:
        if shared.PROOF is not None:(shared.PROOF/"STOP.json").write_text(json.dumps({"phase":shared.PHASE,"reason":str(e),"translation_launched":shared.LAUNCHED},indent=2)+"\n")
        print("STOP: "+str(e),file=sys.stderr);sys.exit(1)
if __name__=="__main__":main()
