#!/usr/bin/env python3
"""Fresh archived projected original DB.Has/Tree.Has experiment. Exact prior evidence retained, no historical native, author, compiler or Rust replay."""
import argparse, hashlib, json, os, stat, subprocess, sys, types, zipfile
from pathlib import Path
SOURCE_HELPER_SHA="0b01bdcaa1723ae1e2e861559b93137b9ad39c2a038078b04dd9de8cbeb02f82"
RUNTIME_HELPER_SHA="9458c96f0886f110f96a2b589f034e54dfbb4ae85f5ca020d29706fffb69a30c"
PROJECTED_PRIMARY="go2rust-archived-owned-projected-methods-experiment.json"
PROJECTED_OWNERSHIP="go2rust-archived-owned-projected-methods-ownership.json"
PIN_SOURCE_SHA="13a1d1f459ec2acd72325988ac11be45acae6c4944fc51d5e623992dd64da379"
def req(ok,msg):
    if not ok:raise ValueError(msg)
def sha(raw):return hashlib.sha256(raw).hexdigest()
def load_helper(path,digest,name):
    req(path.is_absolute() and path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode),"different exact helper physical path")
    data=path.read_bytes();req(sha(data)==digest,"different exact helper bytes")
    m=types.ModuleType(name);m.__file__=str(path)
    exec(compile(data,str(path),"exec"),m.__dict__)
    return m

# Current actual #1087 prior integrated source + runtime custody, no execution.
INTEGRATED_SOURCE=(46992023,"f356a97baea2e08ecea7795e753e50122a9736ed710b84c49b341b742856c8dd",676,
    "83b6c8078a89a3f413eac205175e34fb78aede51cbb938aeda312e32d113e48e",161644481)
INTEGRATED_RUNTIME=(9985617,"c483f64495bf31f19b6f7768b5b82934bdee7c58e7c768711de178f1fb523e95",99,
    "28bab5b1146421e3237aa80f5f4eb4787d8498b83ccfb0163cd4a4b5d61e7536",51277821)
INTEGRATED_PRIMARY="fe54f9b38e824625fcb01b1cc63f8df358e7a89cf70b5397841e0dc2a2e8628a"
INTEGRATED_LEDGER="f96ab5a9719f058668b68521f5d3dd4f4a17ff28990ddbed87a2e9a62540aa5a"
INTEGRATED_REGEN="8d079237ca155645f1a8e558e416eb87500b8c96aaa22b0eb7532fb4380a4b24"
INTEGRATED_CENSUS="54595e01f76fd70a5454483538d6f418a46fb491014334e3d20e4ab636705984"
INTEGRATED_SOURCE_RESULT="27ff55d33f876acc0ee976c778571734b8453ff2cc6208397729cbde387e8cfb"
INTEGRATED_RUNTIME_RESULT="6d22a57ff9f5b9f4110a8eab4249d3001290a0d8475610391e29355ebc4434df"

def retain_current_actual_integrated_observer_baseline(shared,ctx,source_archive,runtime_archive):
    nd=ctx.nd;proof=ctx.proof
    old_immutable=ctx.immutable_prior
    old_immutable();ctx.check_source()
    custody=proof/"retained-actual-integrated-observer-baseline"
    crate=custody/"generated-observer-only-integrated-revised"
    with shared.exact_known_archive(source_archive,INTEGRATED_SOURCE) as z:
        ix,rows=shared.archive_index(z,INTEGRATED_SOURCE)
        nd.emit_json(proof/"RETAINED-ACTUAL-INTEGRATED-SOURCE-RAW-MEMBER-PINS.json",rows)
        census,census_raw,primary,ledger=shared.restore_crate(nd,z,ix,rows,
            "generated-observer-only-integrated-revised/",crate,"GENERATED-OBSERVER-ONLY-PHYSICAL-CENSUS.json",
            INTEGRATED_CENSUS,INTEGRATED_PRIMARY,INTEGRATED_LEDGER,180,INTEGRATED_REGEN)
        result=nd.object_json(shared.copy_member(nd,z,ix,rows,"RESULT.json",custody/"RESULT.json",INTEGRATED_SOURCE_RESULT))
        shared.req(result["status"]=="OBSERVER_ONLY_SOURCE_EMITTED_NOT_EXECUTED"
            and result["actual_caller_only_regenerated"] is True and result["rust_emitted"] is True
            and result["runnable_entrypoint"] is True and result["rust_runtime_executed"] is False
            and result["native_reexecution"] is False and result["prior_rust_reexecution"] is False
            and result["actual_primary_receipt"]["sha256"]==INTEGRATED_PRIMARY
            and result["actual_ownership_ledger"]["sha256"]==INTEGRATED_LEDGER
            and result["actual_regeneration_receipt"]["sha256"]==INTEGRATED_REGEN
            and result["actual_generated_census"]["sha256"]==INTEGRATED_CENSUS,
            "different independently qualified exact integrated prior source receipt")
        shared.req(set(census)==set(ctx.revised_census)
            and all(census[p]==ctx.revised_census[p] for p in census if p not in (shared.PRIMARY,shared.LEDGER)),
            "different exact prior integrated vs historical regenerated nonreceipt bytes")
        shared.req(ledger["actual_archive_pin_sha256"]==ctx.revised_ledger["actual_archive_pin_sha256"]
            and ledger["actual_archive_native_input_sha256"]==ctx.revised_ledger["actual_archive_native_input_sha256"]
            and sorted([(r["source"],r["stable_checked_contract"],r["stable_hand_state_access"]) for r in ledger["manual_declarations"]],key=lambda r:r[0]["id"])
                ==sorted([(r["source"],r["stable_checked_contract"],r["stable_hand_state_access"]) for r in ctx.revised_ledger["manual_declarations"]],key=lambda r:r[0]["id"])
            and ledger["user_owned_assets"]==ctx.revised_ledger["user_owned_assets"],
            "different integrated prior stable original archive and hand ownership")
    runtime=custody/"actual-go-free-runtime"
    with shared.exact_known_archive(runtime_archive,INTEGRATED_RUNTIME) as z:
        ix,rows=shared.archive_index(z,INTEGRATED_RUNTIME)
        nd.emit_json(proof/"RETAINED-ACTUAL-INTEGRATED-RUNTIME-RAW-MEMBER-PINS.json",rows)
        shared.preserve_runtime(nd,z,ix,rows,"",runtime,INTEGRATED_RUNTIME_RESULT,crate,census_raw,
            INTEGRATED_PRIMARY,INTEGRATED_LEDGER,ctx.native)
    runtime_census=nd.census(runtime)
    def immutable_all():
        old_immutable()
        shared.req(nd.census(crate)==census and nd.census(runtime)==runtime_census,
            "different prior integrated actual emitted source or executed ELF/receipt custody")
    ctx.immutable_prior=immutable_all;immutable_all();ctx.check_source()
    return {"crate":crate,"census":census,"primary":primary,"ledger":ledger,
        "actual_runtime_directory":runtime,"actual_runtime_census":runtime_census}

# Pure explicit source metadata re-pin. No original author, compiler, native
# or runtime invocation; only supplied new user-owned hand assets and selected
# source declaration pins change current descriptor identity.
PROJECTED_FIXTURE="testdata/typed_ir/treedb_readonly_original_projected_methods/"
PROJECTED_HAND_FILES={
    "hand_operations":("hand_operations.rs","projected-hand-operations.rs","c4f07dbb744e19a9bf066ab3dd03cdcc27209bd9bea8082ed8c2097604659251",7365),
    "reader":("reader.rs","projected-reader.rs","357bb4404c10ad2b35b4b65dab414e578a06c4ecd64e40fa93e2bae78a03b8e2",29053),
}
OLD_HAND_PINS={
    "hand_operations":("hand_operations.rs","729bd6142e1ecec4cc9585ea4e91781746cb0507735678facc14bed060e7e7ac"),
    "reader":("reader.rs","34927b9670b71e191c08cae96063860dba4e9d13ce9b55dc7dc7f73bb488b8a9"),
}
def explicit_projected_inputs(shared,ctx,projection_pins):
    import copy
    nd=ctx.nd;old=ctx.actual_inputs;repo=ctx.repo
    req=shared.req;sha=shared.sha
    def exact_keys(obj,keys,where):
        req(isinstance(obj,dict) and set(obj)==set(keys), "different exact "+where+" object keys")
        return obj
    def parse(name,keys):
        return exact_keys(nd.object_json(old[name]),keys,name)
    def encoded(obj):
        return (json.dumps(obj,ensure_ascii=False,indent=2)+"\n").encode()
    def reference(obj,file_key,sha_key,name):
        req(obj[file_key]==name and obj[sha_key]==sha(old[name]),"different exact prior nested descriptor ref "+name)
    def repin(obj,file_key,sha_key,name,raw):
        obj[file_key]=name;obj[sha_key]=sha(raw)
    files={}
    for module,(repo_name,stage_name,digest,size) in PROJECTED_HAND_FILES.items():
        data=nd.raw(repo/(PROJECTED_FIXTURE+repo_name),size,digest);files[stage_name]=data
        req(len(data)==size and sha(data)==digest,"different exact explicit projected hand asset "+module)
    v11=parse("adapters.json",("schema","source_policy","resource","child","hand_assets","cargo","adapters","error_roots"))
    req(v11["schema"]=="go2rust-manual-adapters/v11" and v11["source_policy"]=="ordinary-archived-owned-cut-v1"
        and sha(old["adapters.json"])=="8a42bf8f6b0f618e31ce8d55f83a2aa4ed0ed7236080c8c46e3d2a11df7ffecb",
        "different exact actual previous authored V11 custody")
    promoted=[r for r in v11["adapters"] if r["id"]==projection_pins["promote_parent_id"]]
    req(len(promoted)==1 and promoted[0]["mode"]=="read_scalar_error" and promoted[0]["abi_sha256"]=="1ae7d4a1f443f151e20eb0999b5175413bf656bab9214e04116616d900f64523"
        and promoted[0]["byte_inputs"]==[{"maximum":65536,"mode":"synchronous_readonly","parameter":0}],
        "different exact prior promoted parent checked synchronous byte input")
    new_v11=copy.deepcopy(v11)
    rows={r["module"]:r for r in new_v11["hand_assets"]}
    req(len(rows)==len(new_v11["hand_assets"])==8,"different exact previous hand module roster")
    for module,(old_file,old_sha) in OLD_HAND_PINS.items():
        row=exact_keys(rows[module],("rust_file","rust_sha256","module"),"previous hand module")
        req((row["rust_file"],row["rust_sha256"])==(old_file,old_sha),"different prior hand asset "+module)
        _,new_file,new_sha,_=PROJECTED_HAND_FILES[module]
        row["rust_file"]=new_file;row["rust_sha256"]=new_sha
    old_file,old_sha=OLD_HAND_PINS["hand_operations"]
    _,new_file,new_sha,_=PROJECTED_HAND_FILES["hand_operations"]
    req((new_v11["resource"]["rust_file"],new_v11["resource"]["rust_sha256"])==(old_file,old_sha),
        "different base owner hand source identity")
    new_v11["resource"]["rust_file"]=new_file;new_v11["resource"]["rust_sha256"]=new_sha
    req(new_v11["adapters"]==v11["adapters"] and new_v11["error_roots"]==v11["error_roots"]
        and new_v11["child"]==v11["child"] and new_v11["cargo"]==v11["cargo"],
        "different actual old source ABI/child/error/Cargo custody rows")
    files["projected-v11-adapters.json"]=encoded(new_v11)
    library=parse("library-adapters.json",("schema","source_policy","resource_manifest_file","resource_manifest_sha256",
        "cargo_library_manifest_file","cargo_library_manifest_sha256","nil_copy_maximum","operations"))
    req(library["schema"]=="go2rust-archived-owned-library/v1","different base library source custody")
    reference(library,"resource_manifest_file","resource_manifest_sha256","adapters.json")
    new_library=copy.deepcopy(library);repin(new_library,"resource_manifest_file","resource_manifest_sha256",
        "projected-v11-adapters.json",files["projected-v11-adapters.json"])
    req(new_library["operations"]==library["operations"],"different base selected hand operation ABI rows")
    files["projected-library-adapters.json"]=encoded(new_library)
    material=parse("material-startup-adapters.json",("schema","source_policy","library_manifest_file","library_manifest_sha256",
        "registration_manifest_file","registration_manifest_sha256","opaque_source_snapshot_file","opaque_source_snapshot_sha256"))
    req(material["schema"]=="go2rust-archived-owned-material-startup-candidate/v1","different base material source scope")
    reference(material,"library_manifest_file","library_manifest_sha256","library-adapters.json")
    reference(material,"registration_manifest_file","registration_manifest_sha256","startup-registrations.json")
    reference(material,"opaque_source_snapshot_file","opaque_source_snapshot_sha256","opaque-stock-source-snapshot.json")
    new_material=copy.deepcopy(material);repin(new_material,"library_manifest_file","library_manifest_sha256",
        "projected-library-adapters.json",files["projected-library-adapters.json"])
    files["projected-material-startup-adapters.json"]=encoded(new_material)
    startup=parse("startup-disposition.json",("schema","policy","combined_input_sha256","stock_source_snapshot_sha256",
        "original_root_dispositions","opaque_owner_dispositions","language_runtime_bootstrap_profile"))
    req(startup["schema"]=="go2rust-archived-original-startup-dispositions/v2"
        and startup["combined_input_sha256"]==sha(old["material-startup-adapters.json"])
        and startup["stock_source_snapshot_sha256"]==sha(old["opaque-stock-source-snapshot.json"])
        and len(startup["original_root_dispositions"])==392 and len(startup["opaque_owner_dispositions"])==114,
        "different exact old original root/opaque startup identity-only custody")
    missing_rows=[r for r in startup["original_root_dispositions"] if r["source"]["owner"]=="go.source-region/v1:treedb.dev/internal/tree#internal/tree/tree.go:249"]
    req(len(missing_rows)==1 and missing_rows[0]["source"]["package"]==projection_pins["missing_error_root"]["package"]
        and missing_rows[0]["source"]["go_file"]==projection_pins["missing_error_root"]["go_file"]
        and missing_rows[0]["source"]["go_sha256"]==projection_pins["missing_error_root"]["go_sha256"]
        and missing_rows[0]["source"]["root_sha256"]==projection_pins["missing_error_root"]["rhs_sha256"]
        and missing_rows[0]["source"]["kind"]=="variable_initializer" and missing_rows[0]["source"]["ordinal"]==15
        and missing_rows[0]["native_package_index"]==165
        and missing_rows[0]["mode"]=="generated_original_root" and not missing_rows[0].get("contract_id"),
        "different exact existing selected original ErrKeyNotFound initializer; no implicit root activation")
    new_startup=copy.deepcopy(startup)
    new_startup["combined_input_sha256"]=sha(files["projected-material-startup-adapters.json"])
    req(new_startup["original_root_dispositions"]==startup["original_root_dispositions"]
        and new_startup["opaque_owner_dispositions"]==startup["opaque_owner_dispositions"]
        and new_startup["language_runtime_bootstrap_profile"]==startup["language_runtime_bootstrap_profile"],
        "different original startup rows or historical language profile")
    files["projected-startup-disposition.json"]=encoded(new_startup)
    observer=parse("observer-only-adapters.json",("schema","source_policy","material_manifest_file","material_manifest_sha256",
        "startup_disposition_file","startup_disposition_sha256","startup_hand_modules"))
    req(observer["schema"]=="go2rust-archived-owned-observer-only-experiment/v1","different base observer-only custody")
    reference(observer,"material_manifest_file","material_manifest_sha256","material-startup-adapters.json")
    reference(observer,"startup_disposition_file","startup_disposition_sha256","startup-disposition.json")
    new_observer=copy.deepcopy(observer);repin(new_observer,"material_manifest_file","material_manifest_sha256",
        "projected-material-startup-adapters.json",files["projected-material-startup-adapters.json"])
    repin(new_observer,"startup_disposition_file","startup_disposition_sha256",
        "projected-startup-disposition.json",files["projected-startup-disposition.json"])
    req(new_observer["startup_hand_modules"]==observer["startup_hand_modules"],"different exact unchanged startup hand assets")
    files["projected-observer-adapters.json"]=encoded(new_observer)
    outer=copy.deepcopy(projection_pins)
    exact_keys(outer,("schema","source_policy","promote_parent_id","constructor_id","retire_id","closed_error_root",
        "closed_field","retirement_mutex_field","projected_child","owner_field","generated_method","lower_method",
        "result_record","result_field","missing_error_root","factories","hand_provider"),"new explicit projected source pins")
    req(outer["schema"]=="go2rust-archived-owned-projected-methods-experiment/v1"
        and outer["source_policy"]=="bounded-readonly-checked-owner-result-projections/v1"
        and outer["hand_provider"]=={"module":"hand_operations","function":"lookup_entry_flags","result_enum":"EntryFlagsLookup",
            "rust_file":new_file,"rust_sha256":new_sha,"maximum":65536},
        "different exact new explicit projected raw provider selection")
    outer["observer_manifest_file"]="projected-observer-adapters.json"
    outer["observer_manifest_sha256"]=sha(files["projected-observer-adapters.json"])
    files["projected-methods-adapters.json"]=encoded(outer)
    shared.stage_additional_explicit_inputs(ctx,files)
    nd.emit_json(ctx.proof/"EXACT-PROJECTED-METHODS-INPUT-METADATA-PINS.json",{
        "historical_actual_source_manifest_unchanged":True,"no_prior_author_reexecution":True,
        "new_physical_hand_assets_only":["hand_operations","reader"],
        "original_root_identity_rows_unchanged":392,"original_opaque_owner_identity_rows_unchanged":114,
        "startup_disposition_input_role":"historical_source_identity_custody_only_no_equivalence",
        "retained_nested_inputs":{name:shared.pin(old[name]) for name in ("adapters.json","library-adapters.json",
            "material-startup-adapters.json","startup-disposition.json","observer-only-adapters.json")},
        "actual_new_inputs":{name:shared.pin(raw) for name,raw in sorted(files.items())}})
    return ctx.stage/"projected-methods-adapters.json",files

def qualify_projected_entry_provider_tests(nd,proof,cargo,binname,crate,source,census,env,db,check_input):
    """Execute exactly the two new provider tests in the actual freshly emitted crate."""
    neutral="reader::public_reader_tests::entry_flags_projection_never_reads_values_and_distinguishes_missing"
    physical="reader::public_reader_tests::actual_entry_flags_lookup_reads_only_selected_leaf_record"
    req("RG_PROJECTED_HAS_FIXTURE_DB" not in env,"unexpected projected fixture input in ordinary build environment")
    tests=[]
    for label,test,flags,test_env in (
        ("neutral-entry-flags",neutral,[],dict(env)),
        ("physical-entry-flags-read-trace",physical,["--ignored"],dict(env,RG_PROJECTED_HAS_FIXTURE_DB=str(db))),
    ):
        req(check_input() and nd.census(crate)==census and nd.census(source)==census,
            "different immutable DB or current emitted source before projected provider test")
        argv=[cargo,"test","--bin",binname,"--offline","--locked", "--",test,"--exact","--test-threads=1","--nocapture",*flags]
        try:
            stdout,stderr=nd.run(proof,label,argv,crate,test_env,timeout=600)
        finally:
            req(check_input() and nd.census(crate)==census and nd.census(source)==census,
                "different immutable DB or current emitted source after projected provider test")
        req(stdout.count(b"running 1 test")==1 and stdout.count(b"test result: ok. 1 passed; 0 failed;")==1,
            "actual projected provider test did not execute exactly one newly selected unit")
        found=stdout.count(b"lookup_flags checksum=");miss=stdout.count(b"lookup_missing checksum=")
        if test==physical:
            req(found==miss==8 and stdout.count(b"checksum=true")==8 and stdout.count(b"checksum=false")==8,
                "different actual new frozen physical projected lookup observations")
        else:
            req(found==miss==0,"neutral projected row test unexpectedly claimed physical lookup observations")
        tests.append({"test":test,"test_label":label,"category":"actual_frozen_user_root_leaf_request_trace" if test==physical else "neutral_checked_rows_no_storage_owner",
            "stdout_bytes":len(stdout),"stdout_sha256":sha(stdout),"stderr_bytes":len(stderr),"stderr_sha256":sha(stderr),
            "actual_found_lookup_count":found,"actual_missing_lookup_count":miss,"actual_one_unit_passed":True})
    result={"schema":"treedb-projected-entry-provider-new-tests/v1","actual_tests":tests,
        "physical_test_expectation_source":"pinned_original_writer_key_cases_and_pointer_threshold_not_prior_raw_row_pins",
        "actual_user_root_lookup_scope":"frozen_original_user_root_live_missing_only",
        "stored_tombstone_on_this_user_root_claimed":False,"only_selected_leaf_record_reads":True,"user_value_record_read":False,
        "retired_reader_no_read":True,"original_native_or_previous_rust_reexecution":False,
        "expected_transcript_supplied_to_test":False,"database_and_emitted_source_immutable":True}
    nd.write(proof/"ACTUAL-NEW-PROJECTED-ENTRY-PROVIDER-TESTS.json",(json.dumps(result,sort_keys=True,indent=2)+"\n").encode())
    return result


def qualify_source(a,shared,runtime):
    ctx=shared.prepare_retained_observer_inputs(a)
    nd=ctx.nd;proof=ctx.proof
    prior=retain_current_actual_integrated_observer_baseline(shared,ctx,a.integrated_source_artifact,a.integrated_runtime_artifact)
    pins_raw=nd.raw(ctx.repo/(PROJECTED_FIXTURE+"projection-source-pins.json"))
    req(sha(pins_raw)==PIN_SOURCE_SHA,"different exact projected original source declaration pins")
    pins=nd.object_json(pins_raw)
    outer,files=explicit_projected_inputs(shared,ctx,pins)
    compiler,compiler_pin=shared.build_fresh_integrated_compiler(ctx)
    output=proof/"generated-projected-methods"
    result=shared.run_fresh_integrated_translation(ctx,compiler,outer,output,"actual_new_original_projected_methods_translation")
    if result.returncode!=0:
        req(not os.path.lexists(output),"refused actual projected compiler output must not emit source")
        raise ValueError("actual new projected methods translation refused; exact raw status and stderr retained")
    req(not result.stderr and output.is_dir() and output.resolve(strict=True)==output and compiler_pin==nd.record(compiler)
        and nd.effective(proof,"go-env-after",ctx.go,ctx.root,ctx.env)==ctx.profile,"different actual projected source emission")
    shared.PHASE="validate_fresh_projected_source_complete_ownership"
    census=nd.census(output)
    primary_raw=nd.raw(output/PROJECTED_PRIMARY);ledger_raw=nd.raw(output/PROJECTED_OWNERSHIP)
    runtime.validate_actual_runnable_source(output,census,sha(primary_raw),sha(ledger_raw),True)
    primary=nd.object_json(primary_raw);ledger=nd.object_json(ledger_raw)
    req(primary["request_sha256"]==sha(files["projected-observer-adapters.json"])
        and primary["projected_outer_request_sha256"]==sha(files["projected-methods-adapters.json"])
        and ledger["compiler_sha256"]==compiler_pin["sha256"]
        and shared.REGEN not in census,"different current explicit projected request, compiler or inappropriate caller-only receipt")
    parent=pins["promote_parent_id"];child=pins["generated_method"]["id"];lower=pins["lower_method"]["id"]
    plan=ledger["projected_methods"]
    req(plan["promoted_original_parent_declaration"]==parent and plan["original_generated_projected_child_declaration"]==child
        and plan["explicit_projected_lower_hand_descriptor"]["declaration"]==lower
        and ledger["projected_lower"]["source"]["id"]==lower,"different exact explicit projected source declarations")
    old=prior["ledger"]
    stable=lambda row:(row["source"],row["stable_checked_contract"],row["stable_hand_state_access"])
    old_manual={r["source"]["id"]:r for r in old["manual_declarations"]}
    manual={r["source"]["id"]:r for r in ledger["manual_declarations"]}
    req(len(old_manual)==13 and len(manual)==12 and set(manual)==set(old_manual)-{parent}
        and parent in old_manual and ledger["prior_manual_contract_custody_only"]==old_manual[parent]["stable_checked_contract"]
        and all(stable(row)==stable(old_manual[ident]) for ident,row in manual.items()),
        "different exact retained twelve manual source and ABI identities or promoted parent custody")
    old_generated={r["source"]["id"]:r for r in old["generated_declarations"]}
    generated={r["source"]["id"]:r for r in ledger["generated_declarations"]}
    req(set(old_generated).issubset(generated) and set(generated)-set(old_generated)=={parent,child}
        and all(generated[ident]["source"]==row["source"] and generated[ident].get("stable_selected_generated_contract")==row.get("stable_selected_generated_contract")
            for ident,row in old_generated.items()),"different exact original generated source roster plus two newly projected declarations")
    old_assets={row["rust_path"]:row for row in old["user_owned_assets"]};assets={row["rust_path"]:row for row in ledger["user_owned_assets"]}
    changed={"src/hand_operations.rs","src/reader.rs"}
    req(len(assets)==len(old_assets)==10 and set(assets)==set(old_assets)
        and {path for path,row in assets.items() if row!=old_assets[path]}==changed,"different exact two deliberately changed user-owned assets")
    for module,(_repo_name,stage_name,digest,size) in PROJECTED_HAND_FILES.items():
        path="src/"+module+".rs"
        req(census[path]=={"bytes":size,"sha256":digest} and nd.raw(output/path)==files[stage_name],
            "different actual new projected hand materialized asset")
    for path in set(assets)-changed:
        req(census[path]==prior["census"][path] and nd.raw(output/path)==nd.raw(prior["crate"]/path),
            "different unchanged prior physical hand/startup source asset")
    old_sources={(row["package"],row["go_file"]):row["go_sha256"] for row in old["actual_source_files"]}
    sources={(row["package"],row["go_file"]):row["go_sha256"] for row in ledger["actual_source_files"]}
    req(sources==old_sources and ledger["actual_archive_pin_sha256"]==old["actual_archive_pin_sha256"]
        and ledger["actual_archive_native_input_sha256"]==old["actual_archive_native_input_sha256"]
        and ledger["stable_original_startup_adapter_contracts"]==old["stable_original_startup_adapter_contracts"]
        and ledger["cargo_manifest_sha256"]==old["cargo_manifest_sha256"] and ledger["cargo_lock_sha256"]==old["cargo_lock_sha256"],
        "different same prior original archived source/native and stable startup adapter/Cargo identities")
    ctx.immutable_prior();ctx.check_source()
    nd.emit_json(proof/"GENERATED-PROJECTED-METHODS-PHYSICAL-CENSUS.json",census)
    nd.emit_json(proof/"RESULT.json",{"schema":"treedb-original-projected-methods-source-qualification/v1",
        "status":"PROJECTED_METHODS_SOURCE_EMITTED_NOT_EXECUTED","actual_generated_original_parent":parent,
        "actual_generated_original_child":child,"actual_projected_lower_hand":lower,"actual_retained_manual_count":12,
        "actual_previous_manual_count":13,"actual_deliberately_changed_hand_assets":sorted(changed),
        "actual_new_integrated_compiler":compiler_pin,"actual_generated_census":nd.record(proof/"GENERATED-PROJECTED-METHODS-PHYSICAL-CENSUS.json"),
        "actual_primary_receipt":nd.record(output/PROJECTED_PRIMARY),"actual_ownership_ledger":nd.record(output/PROJECTED_OWNERSHIP),
        "actual_prior_integrated_primary_sha256":INTEGRATED_PRIMARY,"actual_prior_integrated_ownership_sha256":INTEGRATED_LEDGER,
        "actual_prior_source_and_runtime_immutable":True,"runnable_entrypoint":True,"rust_emitted":True,
        "source_startup_execution_authority":False,"original_unentered_startup_executed":False,"universal_original_startup_equivalence":False,
        "original_runtime_parity":False,"rust_runtime_executed":False,"native_reexecution":False,"prior_rust_reexecution":False,
        "prior_compiler_build_reexecution":False,"host_go_list_reexecution":False,"manifest_author_reexecution":False})

def main():
    bootstrap=argparse.ArgumentParser(add_help=False)
    bootstrap.add_argument("mode",choices=("source","runtime"))
    bootstrap.add_argument("--repository",type=Path,required=True)
    initial,_=bootstrap.parse_known_args()
    repo=initial.repository.resolve(strict=True);tools=repo/"scripts/verify"
    shared=load_helper(tools/"qualify-treedb-original-observer-maintained.py",SOURCE_HELPER_SHA,"retained_source_only")
    runtime=load_helper(tools/"verify-treedb-original-observer-only-rust.py",RUNTIME_HELPER_SHA,"retained_runtime_shared")
    parser=argparse.ArgumentParser(description=__doc__);parser.add_argument("mode",choices=("source","runtime"))
    if initial.mode=="source":
        shared.add_retained_observer_source_arguments(parser)
        parser.add_argument("--integrated-source-artifact",type=Path,required=True)
        parser.add_argument("--integrated-runtime-artifact",type=Path,required=True)
    else:runtime.add_frozen_runtime_arguments(parser)
    a=parser.parse_args()
    try:
        if a.mode=="source":qualify_source(a,shared,runtime)
        else:
            ctx=runtime.prepare_frozen_runtime_inputs(a)
            runtime.authenticate_observer_only_runtime_inputs(ctx,True)
            runtime.run_prepared_frozen_observer_runtime(ctx,provider_tests=qualify_projected_entry_provider_tests)
    except (OSError,ValueError,TypeError,AttributeError,KeyError,RuntimeError,subprocess.TimeoutExpired,zipfile.BadZipFile) as e:
        m=shared if a.mode=="source" else runtime
        if m.PROOF is not None:
            (m.PROOF/"STOP.json").write_text(json.dumps({"phase":m.PHASE,"reason":str(e),"translation_launched":getattr(m,"LAUNCHED",False)},indent=2)+"\n")
        print("STOP: "+str(e),file=sys.stderr);sys.exit(1)

if __name__=="__main__":main()
