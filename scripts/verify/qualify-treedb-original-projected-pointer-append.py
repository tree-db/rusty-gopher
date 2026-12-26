#!/usr/bin/env python3
"""Actual original generated GetAppend nil-only component with two explicit selected raw lower boundaries. Reuse all frozen historical native/Get proofs without executing them."""
import argparse,hashlib,json,os,stat,subprocess,sys,types,zipfile
from pathlib import Path
SOURCE_HELPER_SHA="0b01bdcaa1723ae1e2e861559b93137b9ad39c2a038078b04dd9de8cbeb02f82"
RUNTIME_HELPER_SHA="b3909d505086671f4ff993829efaa3552edc206be5b60c02cfcc55570414a3f3"
PRIOR_GET_PRIMARY="go2rust-archived-owned-projected-methods-get-experiment.json"
PRIOR_GET_LEDGER="go2rust-archived-owned-projected-methods-get-ownership.json"
PRIOR_FIXTURE="testdata/typed_ir/treedb_readonly_original_projected_get/"
FIXTURE="testdata/typed_ir/treedb_readonly_original_projected_get_append/"
APPEND_PRIMARY="go2rust-archived-owned-projected-methods-get-append-experiment.json"
APPEND_LEDGER="go2rust-archived-owned-projected-methods-get-append-ownership.json"
SOURCE_PINS_SHA="2119dc7febfe2a25334d25921f1dc93224f96640074a749d879c5ff0ded0908a"
PRIOR_ASSETS={
    "hand_operations":("hand_operations.rs","projected-get-hand-operations.rs",7524,"22a770a77627e465972dad0c1081af3fceb28c5d18220d7a1ad78a949d361de8"),
    "reader":("reader.rs","projected-get-reader.rs",37634,"21feb000745679441b40b4b2079f81f06248ff82f9f4f9173641a932f7138d16"),
    "vlog_read":("vlog_read.rs","projected-get-vlog-read.rs",22181,"05fd498359d174cd3f2d2fba3f45d5d6dceb1bf20288f6d0f3b3898157340a9b"),
}
def req(ok,msg):
    if not ok:raise ValueError(msg)
def sha(raw):return hashlib.sha256(raw).hexdigest()
def load_helper(path,digest,name):
    req(path.is_absolute() and path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode),"different exact ordinary helper path")
    raw=path.read_bytes();req(sha(raw)==digest,"different exact authenticated current helper bytes")
    m=types.ModuleType(name);m.__file__=str(path);exec(compile(raw,str(path),"exec"),m.__dict__)
    return m
APPEND_ASSETS={
    "hand_operations":("hand_operations.rs","projected-get-append-hand-operations.rs",8251,"a2cd87f039bb9d366dc64f0b8b7261b5f7083e1e528a30dc493f7ead26766a7c"),
    "reader":("reader.rs","projected-get-append-reader.rs",44954,"7549c710eded56ddc9bd566657eff2077de98fd090464026bdc1e7a19d47daaa"),
}
def append_hand_pins():
    return {**{name:digest for name,stage,size,digest in APPEND_ASSETS.values()},"vlog_read.rs":PRIOR_ASSETS["vlog_read"][3]}

POINTER_RUNTIME_HELPER_SHA="5bc006cf011a60e5b91293af182cbafb5f0fb4c31313e6ee422e6b86e7512432"
POINTER_FIXTURE="testdata/typed_ir/treedb_readonly_original_projected_pointer_append/"
POINTER_PINS_SHA="e448118818ced178aa553dc5c539c6c18f61b5c812dd4d3822e468428b50ec9e"
POINTER_PRIMARY="go2rust-archived-owned-projected-methods-pointer-append-experiment.json"
POINTER_LEDGER="go2rust-archived-owned-projected-methods-pointer-append-ownership.json"
QUALIFIED_APPEND_SOURCE=(89514905,"4642541c89547c018e0a30eea4db91c17f6312e6cd132975a953b21b0881c9ce",1159,"5062a9ef7ac1f594c379cf684bb7610f486ace65b88df65c0681e25f5807d4af",282956972)
QUALIFIED_APPEND_RUNTIME=(10248567,"ae36f2f2968cacdc5b92329b475744af0645d98775f6da7ae6f12e10fd783456",108,"b454db3c947f054692ece4518c5bf4dbee0b46181806b9a6feef9eca8485e902",53197671)
QUALIFIED_APPEND_PRIMARY="b31817bb511d2fd852314908419f6122b9c09b814c4705c031626a3fa6bbc5fa"
QUALIFIED_APPEND_LEDGER="468617896756ac2bc21617ec6a939413f595728f6d10440864a018071c26cb12"
QUALIFIED_APPEND_CENSUS="576e9e288bed21f1793294a78e97cdfebaaa2bdc74cede935baffbfec3693c86"
QUALIFIED_APPEND_SOURCE_RESULT="9fdd1d84a1e7f5b6ce6d2d5a1df10d441a2a343b19ba38f3acad013069efee13"
QUALIFIED_APPEND_RUNTIME_RESULT="aab1973dcd81cab8d5820b306a1ed43675a1d2a5d2c0ce9364c547fdf683d39e"
QUALIFIED_APPEND_ELFS={"debug":(26830256,"6a5a3e41e29c6baa300ccf0ee62555584de62fd021b35b44d6be7cab2176aadd"),"release":(6413824,"b6fce78aa5177f46425502c09e3fc1bb18dc62ccd946c5f9f54f4a260e5df84e")}
QUALIFIED_APPEND_DEPS={"debug":(30846,"1a37ea697ca7538171fabd094a460cc2888a204bcd4b67e9c23650e50a0dd164"),"release":(30848,"8f4c94ef58fc99ff6c11b60bb6a7af18a53f03f161142516d3b6c6f34e350eb7")}
NEUTRAL_POINTER=(4286163,"0a915233e0c3654140a05d947949eee6808f8d0b27cf789ae9d0d6a90a2f1dbd",90,"a9b4281581b4057618987a7eb1c24d81546585658d78a33cef08ad654b868bcc",10589099)
def retain_qualified_actual_get_append(a,shared,runtime,ctx):
    nd=ctx.nd;proof=ctx.proof;ASSETS=APPEND_ASSETS
    GET_PRIMARY=APPEND_PRIMARY;GET_LEDGER=APPEND_LEDGER
    retained=proof/"RETAINED-QUALIFIED-ACTUAL-ORIGINAL-GET-APPEND"
    prior=retained/"source";runtime_dir=retained/"runtime"
    with shared.exact_known_archive(a.qualified_get_append_source_artifact,QUALIFIED_APPEND_SOURCE) as z:
        ix,rows=shared.archive_index(z,QUALIFIED_APPEND_SOURCE)
        req(sum(r["bytes"] for r in rows.values())==QUALIFIED_APPEND_SOURCE[4],"different historical actual qualified Get expanded source custody")
        raw_census=shared.copy_member(nd,z,ix,rows,"GENERATED-PROJECTED-METHODS-GET-APPEND-PHYSICAL-CENSUS.json",retained/"SOURCE-CENSUS.json",QUALIFIED_APPEND_CENSUS)
        prior_census=nd.object_json(raw_census);prefix="generated-projected-methods-get-append/"
        req(sum(n.endswith(".rs") for n in prior_census)==170
            and {n[len(prefix):] for n in ix if n.startswith(prefix)}==set(prior_census),
            "different exact previously qualified actual Get source roster")
        for name,pin in sorted(prior_census.items()):
            actual=shared.member(z,ix,rows,prefix+name);req(shared.pin(actual)==pin,"different exact historical qualified Get physical source")
            nd.emit(prior/name,actual)
        hand_pins=append_hand_pins()
        runtime.validate_actual_runnable_source(prior,prior_census,QUALIFIED_APPEND_PRIMARY,QUALIFIED_APPEND_LEDGER,True,True,hand_pins,True)
        raw_result=shared.copy_member(nd,z,ix,rows,"RESULT.json",retained/"SOURCE-RESULT.json",QUALIFIED_APPEND_SOURCE_RESULT)
        prior_source_result=nd.object_json(raw_result)
        req(prior_source_result["schema"]=="treedb-original-projected-methods-get-append-source-qualification/v1"
            and prior_source_result["status"]=="PROJECTED_METHODS_GET_APPEND_SOURCE_EMITTED_NOT_EXECUTED"
            and prior_source_result["actual_primary_receipt"]["sha256"]==QUALIFIED_APPEND_PRIMARY
            and prior_source_result["actual_ownership_ledger"]["sha256"]==QUALIFIED_APPEND_LEDGER
            and prior_source_result["actual_generated_census"]["sha256"]==QUALIFIED_APPEND_CENSUS
            and prior_source_result["actual_retained_manual_count"]==11 and prior_source_result["actual_separate_projected_lower_count"]==3 and prior_source_result["actual_current_generated_count"]==16
            and prior_source_result["rust_emitted"] is True and prior_source_result["runnable_entrypoint"] is True
            and all(prior_source_result[k] is False for k in ("rust_runtime_executed","native_reexecution","prior_rust_reexecution","original_runtime_parity",
                "source_startup_execution_authority","original_unentered_startup_executed","universal_original_startup_equivalence")),
            "different exact historical qualified Get source-only emission scope")
        for name in ("compiler-build.status.json","translation.status.json"):
            data=shared.copy_member(nd,z,ix,rows,name,retained/name)
            req(nd.object_json(data)["exit"]==0,"different historical actual Get successful compiler/CLI status")
        input_prefix="ACTUAL-NEW-EXPLICIT-PROJECTION-INPUTS/"
        input_meta=nd.object_json(shared.member(z,ix,rows,"ACTUAL-NEW-EXPLICIT-PROJECTED-GET-APPEND-INPUTS.json"))
        previous={}
        req(len(input_meta["actual_current_get_append_inputs"])==13,"different exact historical actual staged Get input roster")
        for name,pin in sorted(input_meta["actual_current_get_append_inputs"].items()):
            data=shared.member(z,ix,rows,input_prefix+name);req(shared.pin(data)==pin,"different exact historical authored Get input")
            previous[name]=data;nd.emit(retained/"current-get-inputs"/name,data)
        nd.emit_json(retained/"ACTUAL-SOURCE-RAW-PINS.json",rows)
    with shared.exact_known_archive(a.qualified_get_append_runtime_artifact,QUALIFIED_APPEND_RUNTIME) as z:
        ix,rows=shared.archive_index(z,QUALIFIED_APPEND_RUNTIME)
        req(sum(r["bytes"] for r in rows.values())==QUALIFIED_APPEND_RUNTIME[4],"different historical actual qualified Get expanded runtime custody")
        names=["RESULT.json","ACTUAL-EMITTED-RUNNABLE-CENSUS.json","ACTUAL-RUNNABLE-PRIMARY.json","ACTUAL-RUNNABLE-OWNERSHIP.json",
            "FULL-READONLY-INPUT-FREEZE.json","RETAINED-NATIVE-ALL-ITEM-PROOF.json"]
        for mode in ("debug","release"):
            names.extend(mode+"-"+name for name in ("actual-linked-runnable-source.json","detached-original-reader.request.json",
                "detached-original-reader.status.json","detached-original-reader.stdout","detached-original-reader.stderr","executable.bin",
                "independent-all-item-transcript-proof.json","runnable-build.request.json","runnable-build.status.json","runnable-build.stdout",
                "runnable-build.stderr","runnable.d"))
        for name in names:shared.copy_member(nd,z,ix,rows,name,runtime_dir/name,QUALIFIED_APPEND_RUNTIME_RESULT if name=="RESULT.json" else None)
        result=nd.object_json(nd.raw(runtime_dir/"RESULT.json"))
        req(result["schema"]=="original-generated-archived-owned-projected-methods-get-append-experiment-offline-parity/v1"
            and result["status"]=="PASS" and result["actual_runnable_compiled"] is True
            and result["rust_runtime_executed"] is True and result["original_runtime_parity"] is True
            and result["actual_frozen_database_immutable"] is True and result["trusted_primary_sha256"]==QUALIFIED_APPEND_PRIMARY
            and result["trusted_ownership_sha256"]==QUALIFIED_APPEND_LEDGER
            and result["actual_emitted_census_sha256"]==QUALIFIED_APPEND_CENSUS
            and all(result[k] is False for k in ("native_reexecution","source_startup_execution_authority",
                "original_unentered_startup_executed","universal_original_startup_equivalence","new_dependency_acquisition","implicit_promotion"))
            and nd.raw(runtime_dir/"ACTUAL-EMITTED-RUNNABLE-CENSUS.json")==raw_census
            and nd.raw(runtime_dir/"ACTUAL-RUNNABLE-PRIMARY.json")==nd.raw(prior/GET_PRIMARY)
            and nd.raw(runtime_dir/"ACTUAL-RUNNABLE-OWNERSHIP.json")==nd.raw(prior/GET_LEDGER),
            "different exact prior qualified actual Get runtime/source join and bounded execution scope")
        native_freeze=shared.member(z,ix,rows,"retained-native/FULL-READONLY-INPUT-FREEZE.json","8b15ccb82e1ca9af41ec08b0f4f2c5944b3a4b531fd75de6a35e2a376c008038")
        req(len(native_freeze)==2753,"different actual retained original native frozen DB raw receipt")
        nd.emit(runtime_dir/"RETAINED-NATIVE-FULL-READONLY-INPUT-FREEZE.json",native_freeze)
        native_map=nd.object_json(native_freeze)
        actual_freeze=nd.raw(runtime_dir/"FULL-READONLY-INPUT-FREEZE.json")
        req(len(actual_freeze)==2752 and sha(actual_freeze)=="a845ff9a5a457cd25a11ec1770e54a55396ac49f75c83733d90edb609f1fd0c4"
            and len(native_map["actual_database"])==11 and len(native_map["actual_database_directories"])==4,
            "different exact actual prior Get frozen DB physical census")
        for freeze in (nd.object_json(actual_freeze),):
            req(freeze["actual_database"]==native_map["actual_database"]
                and freeze["actual_database_directories"]==native_map["actual_database_directories"],
                "different actual original native/Has/Get frozen DB")
        for mode,row in zip(("debug","release"),result["profiles"],strict=True):
            exe=runtime_dir/(mode+"-executable.bin");exe.chmod(0o400);binary=nd.raw(exe)
            linked=nd.object_json(nd.raw(runtime_dir/(mode+"-actual-linked-runnable-source.json")))
            dep=nd.raw(runtime_dir/(mode+"-runnable.d"))
            req(row["mode"]==mode and binary.startswith(b"\x7fELF") and shared.pin(binary)==row["executable"]
                and (len(binary),sha(binary))==QUALIFIED_APPEND_ELFS[mode] and (len(dep),sha(dep))==QUALIFIED_APPEND_DEPS[mode]
                and nd.object_json(nd.raw(runtime_dir/(mode+"-runnable-build.status.json")))["exit"]==0
                and nd.object_json(nd.raw(runtime_dir/(mode+"-detached-original-reader.status.json")))["exit"]==0
                and nd.raw(runtime_dir/(mode+"-detached-original-reader.stdout"))==ctx.native["reader-proof/native-reference.stdout"]
                and nd.raw(runtime_dir/(mode+"-detached-original-reader.stderr"))==ctx.native["reader-proof/native-reference.stderr"]
                and nd.raw(runtime_dir/(mode+"-independent-all-item-transcript-proof.json"))==nd.raw(runtime_dir/"RETAINED-NATIVE-ALL-ITEM-PROOF.json")
                and row["actual_linked_generated_rust"]==170
                and linked["generated"]=={name:pin for name,pin in prior_census.items() if name.endswith(".rs")}
                and len(linked["retained_dependencies"])==50,
                "different actual qualified original Get Go-free D/R ELF, source links or complete retained native streams")
        unit=result["actual_new_projected_get_append_provider_tests"]
        req(unit["schema"]=="treedb-projected-get-append-provider-new-tests/v1" and len(unit["actual_tests"])==2
            and all(t["actual_one_unit_passed"] is True for t in unit["actual_tests"]) and len(unit["actual_selected_value_observations"])==8
            and all(unit[k] is True for k in ("actual_raw_selected_value_digests_match_retained_writer","actual_leaf_lookup_does_not_read_user_value",
                "actual_one_selected_pointer_read_later","actual_invalid_private_witness_no_value_request","actual_neutral_six_slot_tombstone_and_inline_roles_tested","database_and_emitted_source_immutable"))
            and all(unit[k] is False for k in ("stored_tombstone_on_frozen_public_user_root_claimed","prior_provider_native_or_rust_application_reexecution","expected_values_or_transcript_supplied_to_tests")),
            "different exact previously qualified unchanged raw provider proof")
        req({t["test_label"] for t in unit["actual_tests"]}=={"neutral-split-six-slot-projection","physical-selected-leaf-and-pointer-witness"},"different two previous provider tests")
        for row in unit["actual_tests"]:
            label=row["test_label"]
            for suffix in ("request.json","status.json","stdout","stderr"):
                name=label+"."+suffix;data=shared.copy_member(nd,z,ix,rows,name,runtime_dir/name)
                if suffix=="status.json":req(nd.object_json(data)["exit"]==0,"different previous actual provider process success")
                elif suffix=="stdout":req((len(data),sha(data))==(row["stdout_bytes"],row["stdout_sha256"]),"different actual previous provider stdout")
                elif suffix=="stderr":req((len(data),sha(data))==(row["stderr_bytes"],row["stderr_sha256"]),"different actual previous provider stderr")
        nd.emit_json(retained/"ACTUAL-RUNTIME-RAW-PINS.json",rows)
    nd.readonly(retained);before=nd.census(retained);old=ctx.immutable_prior
    def immutable():
        old();req(nd.census(retained)==before and nd.census(prior)==prior_census,"different exact immutable historical Get source/runtime/input custody")
    ctx.immutable_prior=immutable;immutable();ctx.check_source()
    return prior,prior_census,previous

def retain_neutral_pointer_actual(shared,ctx,archive):
    nd=ctx.nd;proof=ctx.proof;retained=proof/"RETAINED-QUALIFIED-ACTUAL-NEUTRAL-POINTER-APPEND"
    with shared.exact_known_archive(archive,NEUTRAL_POINTER) as z:
        ix,rows=shared.archive_index(z,NEUTRAL_POINTER)
        req(sum(r["bytes"] for r in rows.values())==NEUTRAL_POINTER[4],"different exact prior neutral GetAppend raw expanded bytes")
        result=nd.object_json(shared.copy_member(nd,z,ix,rows,"RESULT.json",retained/"RESULT.json","347e683ec1c37b5ed6755d11760f891dac620ef0cdaa4ea4967eb240fd747b00"))
        req(result["schema"]=="neutral-projected-pointer-append-actual-component-qualification/v1" and result["status"]=="PASS"
            and result["actual_native_new_run_count"]==1 and result["actual_generated_original_shaped_pointer_append"] is True
            and result["explicit_hand_owner_concrete_pointer_and_driver"] is True and result["actual_generated_disabled_stats"] is True
            and all(result[k] is False for k in ("prior_native_or_rust_reexecution","expected_transcript_input","generated_original_main","original_unentered_effects_executed","universal_equivalence","original_treedb_storage_claim")),"different prior genuine bounded neutral GetAppend scope")
        for stage in ("actual-compiler-projected-emission","debug-build","release-build","native-build","native-run","debug-generated-run","release-generated-run"):
            # The actual compiler stage name is taken from the exact neutral
            # host; no process from this historical archive is entered.
            raw=shared.copy_member(nd,z,ix,rows,stage+".status.json",retained/(stage+".status.json"))
            req(nd.object_json(raw)["exit"]==0,"different actual prior successful neutral compiler/native/Rust status")
        raw_census=shared.copy_member(nd,z,ix,rows,"ACTUAL-GENERATED-NEUTRAL-PHYSICAL-CENSUS.json",retained/"CENSUS.json","1b68aa2f5e0100d9158355a79a45fb4dbc30a4810cffb58be0eae612f17fbe7d")
        census=nd.object_json(raw_census);prefix="actual-generated-neutral-component/"
        req(len(raw_census)==3239 and census==result["actual_component_census"] and {n[len(prefix):] for n in ix if n.startswith(prefix)}==set(census),"different prior actual neutral complete emitted physical census")
        for name,pin in sorted(census.items()):
            data=shared.member(z,ix,rows,prefix+name);req(shared.pin(data)==pin,"different prior actual neutral source")
            nd.emit(retained/"source"/name,data)
        receipt=nd.object_json(nd.raw(retained/"source/go2rust-projected-pointer-append-neutral-emission.json",18224,"ada497332be4f4b9d19f73110f826099b2e82817678dc3fc8b0fb382420a87cc"))
        req(receipt["actual_generated_pointer_append"]["WitnessPrivate"] is True
            and receipt["actual_generated_pointer_append"]["ConditionalOnly"] is True
            and receipt["actual_checked_pinned_nil_spread_capacity_source"]["CapacityAuthority"] is False,"different prior actual neutral checked source roles")
        native_out=shared.member(z,ix,rows,"native-run.stdout",sha(b""))
        native_err=shared.member(z,ix,rows,"native-run.stderr","3c3a2f354704fff71d69d53c83acbb7c0bd693aac1d641a1b192f7c5a65ee8e9")
        req(native_out==b"" and len(native_err)==103,"different exact prior actual neutral pointer raw stream")
        for mode,row in zip(("debug","release"),result["profiles"],strict=True):
            req(row["mode"]==mode and row["actual_generated_pointer_append_and_error_effect_audit_pass"] is True
                and shared.member(z,ix,rows,mode+"-generated-run.stdout")==native_out and shared.member(z,ix,rows,mode+"-generated-run.stderr")==native_err,
                "different prior actual neutral pointer raw D/R")
        nd.emit_json(retained/"ACTUAL-RAW-PINS.json",rows)
    nd.readonly(retained);before=nd.census(retained);old=ctx.immutable_prior
    def immutable():
        old();req(nd.census(retained)==before,"different exact immutable prior actual neutral GetAppend evidence")
    ctx.immutable_prior=immutable;immutable();ctx.check_source()


APPEND_INPUT="projected-get-append-methods-adapters.json"
POINTER_INPUT="projected-pointer-append-methods-adapters.json"
def explicit_pointer_inputs(shared,ctx,previous):
    nd=ctx.nd
    expected={APPEND_INPUT,"projected-get-append-v11-adapters.json","projected-get-append-library-adapters.json",
        "projected-get-append-startup-adapters.json","projected-get-append-startup-registrations.json",
        "projected-get-append-material-startup-adapters.json","projected-get-append-startup-disposition.json","projected-get-append-observer-adapters.json",
        "projected-get-append-has-methods-adapters.json","projected-get-append-get-methods-adapters.json",
        "projected-get-append-hand-operations.rs","projected-get-append-reader.rs","projected-get-vlog-read.rs"}
    req(set(previous)==expected,"different exact 13 prior actual qualified GetAppend source input names")
    for name,stage,size,digest in APPEND_ASSETS.values():
        req(previous[stage]==nd.raw(ctx.repo/(FIXTURE+name),size,digest),"different unchanged actual raw hand source")
    req(sha(previous["projected-get-vlog-read.rs"])==PRIOR_ASSETS["vlog_read"][3],"different unchanged VLog hand source")
    outer=nd.object_json(nd.raw(ctx.repo/(POINTER_FIXTURE+"projection-source-pins.json"),932,POINTER_PINS_SHA))
    old=nd.object_json(previous[APPEND_INPUT]);get_name=old["get_manifest_file"]
    req(get_name=="projected-get-append-get-methods-adapters.json" and sha(previous[get_name])==old["get_manifest_sha256"],"different prior exact nested Get input")
    capacity=nd.object_json(previous[get_name])["capacity_source"]
    req(outer["promote_pointer_id"]==old["pointer_id"] and outer["provider_id"]==capacity["store_append"]["id"]
        and outer["stats_id"]==capacity["stats_pointer"]["id"] and outer["hand_provider"]==old["hand_provider"]
        and outer["value_maximum"]==old["value_maximum"]==65536 and outer["hand_provider"]["rust_sha256"]==sha(previous[outer["hand_provider"]["rust_file"]])
        and "get_append_manifest_file" not in outer and "get_append_manifest_sha256" not in outer,"different exact new source-only pointer overlay")
    outer["get_append_manifest_file"]=APPEND_INPUT;outer["get_append_manifest_sha256"]=sha(previous[APPEND_INPUT])
    current={**previous,POINTER_INPUT:(json.dumps(outer,ensure_ascii=False,indent=2)+"\n").encode()}
    req(len(current)==14,"different exact unchanged prior13 and new one outer descriptor")
    shared.stage_additional_explicit_inputs(ctx,current)
    req(all(nd.raw(ctx.stage/n)==v for n,v in previous.items()) and nd.raw(ctx.stage/POINTER_INPUT)==current[POINTER_INPUT],"different actual prior input bytes and new outer")
    nd.emit_json(ctx.proof/"ACTUAL-NEW-EXPLICIT-PROJECTED-POINTER-APPEND-INPUTS.json",{"exact_prior_actual_qualified_get_append_inputs":{n:shared.pin(v) for n,v in sorted(previous.items())},
        "new_outer":shared.pin(current[POINTER_INPUT]),"no_previous_author_or_source_discovery_reexecution":True,"raw_provider_assets_unchanged":True})
    return ctx.stage/POINTER_INPUT,outer

def qualify_source(a,shared,old_runtime,new_runtime):
    ctx=shared.prepare_retained_observer_inputs(a);nd=ctx.nd;proof=ctx.proof
    shared.PHASE="retain_exact_prior_original_get_append_and_neutral_pointer_proofs"
    prior,prior_census,previous=retain_qualified_actual_get_append(a,shared,old_runtime,ctx)
    retain_neutral_pointer_actual(shared,ctx,a.neutral_pointer_append_artifact)
    shared.PHASE="exact_current_distinct_pointer_overlay_and_same_physical_hand_inputs"
    outer,pins=explicit_pointer_inputs(shared,ctx,previous)
    compiler,compiler_pin=shared.build_fresh_integrated_compiler(ctx)
    output=proof/"generated-projected-methods-pointer-append"
    result=shared.run_fresh_integrated_translation(ctx,compiler,outer,output,"actual_new_original_projected_methods_pointer_append_translation")
    if result.returncode!=0:
        req(not os.path.lexists(output),"refused current pointer append cannot emit partial source")
        raise ValueError("actual new original pointer append translation refused; raw status/stdout/stderr retained")
    req(not result.stderr and output.is_dir() and output.resolve(strict=True)==output and compiler_pin==nd.record(compiler)
        and nd.effective(proof,"go-env-after",ctx.go,ctx.root,ctx.env)==ctx.profile,"different actual new projected pointer source emission")
    shared.PHASE="validate_actual_generated_pointer_append_source"
    census=nd.census(output);primary_raw=nd.raw(output/POINTER_PRIMARY);ledger_raw=nd.raw(output/POINTER_LEDGER)
    new_runtime.validate_actual_runnable_source(output,census,sha(primary_raw),sha(ledger_raw),True,True,append_hand_pins(),True,True)
    primary=nd.object_json(primary_raw);ledger=nd.object_json(ledger_raw);old=nd.object_json(nd.raw(prior/APPEND_LEDGER))
    req(primary["request_sha256"]==sha(previous["projected-get-append-observer-adapters.json"])
        and primary["projected_outer_request_sha256"]==sha(previous["projected-get-append-has-methods-adapters.json"])
        and primary["projected_get_outer_request_sha256"]==sha(previous["projected-get-append-get-methods-adapters.json"])
        and primary["projected_get_append_outer_request_sha256"]==sha(previous[APPEND_INPUT])
        and primary["projected_pointer_append_outer_request_sha256"]==sha(nd.raw(outer)) and ledger["compiler_sha256"]==compiler_pin["sha256"],
        "different actual nested source request hashes/current compiler")
    plan=ledger["projected_pointer_append"];pointer_id=pins["promote_pointer_id"];stats=pins["stats_id"];provider=pins["provider_id"]
    req(plan["original_generated_pointer_append_declaration"]==pointer_id and plan["original_generated_disabled_pointer_stats_declaration"]==stats
        and ledger["projected_pointer_append_concrete_lower"]["source"]["id"]==provider
        and ledger["prior_pointer_append_selected_lower_custody"]==old["projected_get_append_pointer_lower"]["actual_checked_projected_hand_descriptor"]
        and ledger["projected_get_append_lookup_lower"]["source"]==old["projected_get_append_lookup_lower"]["source"],
        "different actual exact generated helper and concrete provider source role")
    gen={r["source"]["id"]:r for r in ledger["generated_declarations"]};old_gen={r["source"]["id"]:r for r in old["generated_declarations"]}
    req(set(gen)==set(old_gen)|{pointer_id,stats} and len(old_gen)==16 and len(gen)==18
        and all(gen[k]["source"]==v["source"] for k,v in old_gen.items()),"different exact two newly generated source declaration roles")
    hand={r["source"]["id"]:r for r in ledger["manual_declarations"]};old_hand={r["source"]["id"]:r for r in old["manual_declarations"]}
    req(len(hand)==len(old_hand)==11 and set(hand)==set(old_hand)
        and all(hand[k]["source"]==v["source"] and hand[k]["stable_checked_contract"]==v["stable_checked_contract"]
            and hand[k]["stable_hand_state_access"]==v["stable_hand_state_access"] for k,v in old_hand.items()),"different retained full ordinary hand boundaries")
    assets={x["rust_path"]:x for x in ledger["user_owned_assets"]};old_assets={x["rust_path"]:x for x in old["user_owned_assets"]}
    req(assets==old_assets and all(census[n]==prior_census[n] and nd.raw(output/n)==nd.raw(prior/n) for n in assets)
        and ledger["cargo_manifest_sha256"]==old["cargo_manifest_sha256"] and ledger["cargo_lock_sha256"]==old["cargo_lock_sha256"],
        "different exact unchanged physical raw provider/assets/Cargo inputs")
    ctx.check_source();ctx.immutable_prior()
    nd.emit_json(proof/"GENERATED-PROJECTED-METHODS-POINTER-APPEND-PHYSICAL-CENSUS.json",census)
    nd.emit_json(proof/"RESULT.json",{"schema":"treedb-original-projected-methods-pointer-append-source-qualification/v1",
        "status":"PROJECTED_METHODS_POINTER_APPEND_SOURCE_EMITTED_NOT_EXECUTED","actual_generated_original_pointer_append":pointer_id,
        "actual_generated_original_disabled_pointer_stats":stats,"actual_selected_concrete_interface_hand_provider":provider,
        "actual_prior_generated_count":16,"actual_current_generated_count":18,"actual_retained_manual_count":11,"actual_separate_projected_lower_count":3,
        "actual_total_hand_logical_boundaries":14,"actual_all_existing_hand_assets_byte_identical":True,"retained_exact_unchanged_get_append_provider_proof":True,
        "actual_new_integrated_compiler":compiler_pin,"actual_generated_census":nd.record(proof/"GENERATED-PROJECTED-METHODS-POINTER-APPEND-PHYSICAL-CENSUS.json"),
        "actual_primary_receipt":nd.record(output/POINTER_PRIMARY),"actual_ownership_ledger":nd.record(output/POINTER_LEDGER),
        "actual_prior_source_runtime_inputs_immutable":True,"actual_prior_neutral_pointer_proof_retained":True,"runnable_entrypoint":True,"rust_emitted":True,
        "source_startup_execution_authority":False,"original_unentered_startup_executed":False,"universal_original_startup_equivalence":False,
        "original_runtime_parity":False,"rust_runtime_executed":False,"native_reexecution":False,"prior_rust_reexecution":False,
        "host_go_list_reexecution":False,"manifest_author_reexecution":False,"prior_provider_test_reexecution":False})
    return ctx,output,census

def main():
    bootstrap=argparse.ArgumentParser(add_help=False);bootstrap.add_argument("mode",choices=("source","runtime"));bootstrap.add_argument("--repository",type=Path,required=True)
    initial,_=bootstrap.parse_known_args();repo=initial.repository.resolve(strict=True);tools=repo/"scripts/verify"
    shared=load_helper(tools/"qualify-treedb-original-observer-maintained.py",SOURCE_HELPER_SHA,"retained_original_source_only")
    old_runtime=load_helper(tools/"verify-treedb-original-projected-getappend-rust.py",RUNTIME_HELPER_SHA,"retained_runtime_get_append")
    new_runtime=load_helper(tools/"verify-treedb-original-projected-pointer-append-rust.py",POINTER_RUNTIME_HELPER_SHA,"current_pointer_append_runtime")
    parser=argparse.ArgumentParser(description=__doc__);parser.add_argument("mode",choices=("source","runtime"))
    if initial.mode=="source":
        shared.add_retained_observer_source_arguments(parser)
        for name in ("qualified-get-append-source-artifact","qualified-get-append-runtime-artifact","neutral-pointer-append-artifact"):
            parser.add_argument("--"+name,type=Path,required=True)
    else:
        new_runtime.add_frozen_runtime_arguments(parser)
        parser.add_argument("--qualified-source-result",type=Path,required=True);parser.add_argument("--qualified-source-result-sha256",required=True)
    a=parser.parse_args()
    try:
        if a.mode=="source":qualify_source(a,shared,old_runtime,new_runtime)
        else:
            ctx=new_runtime.prepare_frozen_runtime_inputs(a)
            raw=new_runtime.raw(a.qualified_source_result);req(sha(raw)==a.qualified_source_result_sha256,"different actual current source qualification")
            sr=json.loads(raw)
            req(sr["schema"]=="treedb-original-projected-methods-pointer-append-source-qualification/v1"
                and sr["status"]=="PROJECTED_METHODS_POINTER_APPEND_SOURCE_EMITTED_NOT_EXECUTED"
                and sr["retained_exact_unchanged_get_append_provider_proof"] is True and sr["actual_all_existing_hand_assets_byte_identical"] is True
                and sr["actual_primary_receipt"]["sha256"]==a.trusted_primary_sha256 and sr["actual_ownership_ledger"]["sha256"]==a.trusted_ownership_sha256
                and sr["actual_generated_census"]["sha256"]==a.census_sha256 and sr["prior_provider_test_reexecution"] is False,
                "different actual source-only provider custody/current emitted source")
            new_runtime.authenticate_observer_only_runtime_inputs(ctx,True,True,append_hand_pins(),True,True)
            ctx.retained_get_append_provider_proof=True
            new_runtime.run_prepared_frozen_observer_runtime(ctx)
    except (OSError,ValueError,TypeError,AttributeError,KeyError,RuntimeError,subprocess.TimeoutExpired,zipfile.BadZipFile) as e:
        m=shared if a.mode=="source" else new_runtime
        if m.PROOF is not None:
            (m.PROOF/"STOP.json").write_text(json.dumps({"phase":m.PHASE,"reason":str(e),"translation_launched":getattr(m,"LAUNCHED",False)},indent=2)+"\n")
        print("STOP: "+str(e),file=sys.stderr);sys.exit(1)
if __name__=="__main__":main()
