#!/usr/bin/env python3
"""Current integrated projected Get source-only rejoin against exact prior
actual runtime-qualified generated source. No old application replay."""
import argparse,hashlib,json,os,stat,subprocess,sys,types,zipfile
from pathlib import Path
GET_HELPER_SHA="da84ebe32d15b9a8b0c0f05b191e14736f99fca5bb59524c84dfbc9a6b8fb499"
def req(ok,msg):
    if not ok:raise ValueError(msg)
def sha(raw):return hashlib.sha256(raw).hexdigest()
def load_get_helper(repo):
    path=repo/"scripts/verify/qualify-treedb-original-projected-get.py"
    req(path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode),"different ordinary exact Get qualifier path")
    raw=path.read_bytes();req(sha(raw)==GET_HELPER_SHA,"different exact tested current Get source qualifier bytes")
    m=types.ModuleType("actual_projected_get_source_only_core");m.__file__=str(path);exec(compile(raw,str(path),"exec"),m.__dict__)
    return m

# Explicit maintained-source-only mode: authenticate the qualified actual Get
# source/runtime evidence and compare a newly emitted current candidate. No
# historical compiler, provider unit, Go native, Cargo or application is run.
QUALIFIED_GET_SOURCE=(185070312,"4de8d82a5c3d951fd6460f09a9db8a5cfb927c65d28b7d3933f53999c93c01a6",1152,
    "07ed77346f126440f697a135492212cb1a59f8ef02ca60eb7c307d9c2399dcc4",382783856)
QUALIFIED_GET_RUNTIME=(10229651,"6e193d15a3b6d58cb41b6fb41930420ac67c2a0747fd67298e928f2828991edc",112,
    "e1975eab8076384be0b2802723d76f9ac4b550a3083a116f4b3e259ddead5772",53620583)
QUALIFIED_GET_PRIMARY="7bf77a7473accf1426218c37f73dac515beaf091100717d5db6e64212e20cb91"
QUALIFIED_GET_LEDGER="ab54f5a6429d38fed8d49de06bd2dc8c91a2a9f441567bc55e5881f48484d417"
QUALIFIED_GET_CENSUS="352cd3819de7edc873ad77d02d05dc3fccd5cbb3dcf34e767d7ee2df3ed89459"
QUALIFIED_GET_SOURCE_RESULT="94021f97e4b41720440f4833e7249c59f1945a05208662a5c9b67a3068b19234"
QUALIFIED_GET_RUNTIME_RESULT="6a8157dcb2650162c41e0d35623f3746daef1fbf15fad11fc3a54d603d2a28ab"
QUALIFIED_GET_ELFS={"debug":(26685480,"91646dc09d45c165c305d05f538e036944036134a8b75b1c1f3cb90fa8d3a45b"),
    "release":(6382408,"a0e17c87a00368e96552c11428a3c2ebf26654a46a0461161dc6310938c66874")}
QUALIFIED_GET_DEPS={"debug":(29520,"d060b152467298d02c72d58c29906f5cadbd5a603e6b829c1fb6181966d161d9"),
    "release":(29522,"7508ab7a8e7f9e32f02559dc58f1d6ba79a1411dbb9be3ec917c049240718b5a")}

# Preserve the immediately previous current source-only positive as historical
# evidence while a narrow source proof correction is qualified by a new
# current compiler. No previous compiler, original/native app, Rust or
# provider unit is entered.
PREVIOUS_CURRENT_GET_SOURCE_ONLY=(194583071,"7f8b568efa0636baab171c489740ec0a4c37b32e4b67b218892cb53ac132c06e",1380,
    "b7f93700baddaddbff6016ff5063ee70cf97fae97d257395609c96ef7f4b407e",434112011)
PREVIOUS_CURRENT_GET_PRIMARY="524dac9ec4bf71aa064afa5e88a53e1f2ac5abbb562cda6d624f3dfc68d1207f"
PREVIOUS_CURRENT_GET_LEDGER="ddc42023a874ea901c0b9de2b00669ea462dfc3b2c6100f55ba4982fecf59bf6"
PREVIOUS_CURRENT_GET_CENSUS="5bf0f53bf1f862b579e910ef2c4199e494bc5b8e4f17d0aff64ed5a28a7c1a54"
PREVIOUS_CURRENT_GET_RESULT="d74bc889efe3812cb6509e66ce6ae35e0d4e3b94ca66cfc3b0934bb8a43a459f"
def retain_exact_previous_current_source_only(a,get,shared,ctx,output,current_census,runtime):
    nd=ctx.nd;proof=ctx.proof;dest=proof/"RETAINED-PREVIOUS-CURRENT-QUALIFIED-GET-SOURCE-ONLY";crate=dest/"source"
    with shared.exact_known_archive(a.previous_current_get_source_only_artifact,PREVIOUS_CURRENT_GET_SOURCE_ONLY) as z:
        ix,rows=shared.archive_index(z,PREVIOUS_CURRENT_GET_SOURCE_ONLY)
        req(sum(r["bytes"] for r in rows.values())==PREVIOUS_CURRENT_GET_SOURCE_ONLY[4],"different exact previous current Get source-only expanded raw custody")
        raw=shared.copy_member(nd,z,ix,rows,"GENERATED-PROJECTED-METHODS-GET-PHYSICAL-CENSUS.json",dest/"CENSUS.json",PREVIOUS_CURRENT_GET_CENSUS)
        census=nd.object_json(raw);prefix="generated-projected-methods-get/"
        req(len(census)==177 and sum(n.endswith(".rs") for n in census)==170
            and {n[len(prefix):] for n in ix if n.startswith(prefix)}==set(census)==set(current_census),
            "different exact previous/current Get source-only physical roster")
        for name,pin in sorted(census.items()):
            data=shared.member(z,ix,rows,prefix+name);req(shared.pin(data)==pin,"different exact historical previous-current physical source")
            nd.emit(crate/name,data)
            if name not in (get.GET_PRIMARY,get.GET_LEDGER):
                req(pin==current_census[name] and data==nd.raw(output/name),
                    "different actual previous/current Get nonreceipt physical source")
        hand_pins={name:digest for name,stage,size,digest in get.ASSETS.values()}
        runtime.validate_actual_runnable_source(crate,census,PREVIOUS_CURRENT_GET_PRIMARY,PREVIOUS_CURRENT_GET_LEDGER,True,True,hand_pins)
        result=nd.object_json(shared.copy_member(nd,z,ix,rows,"GET-SOURCE-REJOIN-RESULT.json",dest/"RESULT.json",PREVIOUS_CURRENT_GET_RESULT))
        req(result["schema"]=="treedb-current-integrated-projected-get-source-only-rejoin/v1"
            and result["status"]=="PASS_CURRENT_SOURCE_ONLY_EXACT_PRIOR_RUNTIME_SOURCE_EQUIVALENCE"
            and result["actual_current_primary"]["sha256"]==PREVIOUS_CURRENT_GET_PRIMARY
            and result["actual_current_ownership"]["sha256"]==PREVIOUS_CURRENT_GET_LEDGER
            and result["actual_current_census"]["sha256"]==PREVIOUS_CURRENT_GET_CENSUS
            and result["actual_current_physical_files"]==177 and result["actual_current_rust_files"]==170
            and result["actual_retained_manual_count"]==11 and result["actual_separate_projected_lower_count"]==2
            and result["physical_nonreceipt_source_identical"] is True
            and result["prior_source_and_runtime_immutable"] is True
            and result["historical_original_runtime_parity_previously_verified"] is True
            and all(result[k] is False for k in ("current_native_executed","current_rust_executed","current_provider_tests_executed",
                "current_cargo_executed","host_go_list_reexecution","manifest_author_reexecution","prior_native_reexecution","prior_rust_reexecution",
                "source_startup_execution_authority","original_unentered_startup_executed","universal_original_startup_equivalence")),
            "different exact previous current source-only proof scope")
        comparison=nd.object_json(shared.copy_member(nd,z,ix,rows,"ACTUAL-CURRENT-PROJECTED-GET-PHYSICAL-SOURCE-COMPARISON.json",dest/"COMPARISON.json",
            "e776fbd3bed5adae6b9064dfce387c09fba9639cf0f03cf518e7e55ca2547e33"))
        req(comparison["all_nonreceipt_physical_source_identical"] is True
            and not comparison["nonreceipt_changed_physical_rows"]
            and {row["path"] for row in comparison["all_changed_physical_rows"]}=={get.GET_PRIMARY,get.GET_LEDGER},
            "different exact previous current source-only actual metadata-only comparison")
        for name in ("compiler-build.status.json","translation.status.json"):
            actual=shared.copy_member(nd,z,ix,rows,name,dest/name)
            req(nd.object_json(actual)["exit"]==0,"different previous actual source-only successful build/CLI status")
        nd.emit_json(dest/"ACTUAL-RAW-PINS.json",rows)
    nd.readonly(dest);before=nd.census(dest);old=ctx.immutable_prior
    def immutable():
        old();req(nd.census(dest)==before and nd.census(crate)==census,"different immutable previous current source-only Get proof")
    ctx.immutable_prior=immutable;immutable();ctx.check_source()

def qualify_current_source_rejoin(a,get,shared,has,runtime):
    ASSETS=get.ASSETS;GET_PRIMARY=get.GET_PRIMARY;GET_LEDGER=get.GET_LEDGER
    ctx,output,current_census=get.qualify_source(a,shared,has,runtime)
    nd=ctx.nd;proof=ctx.proof
    shared.PHASE="retain_previous_current_actual_source_only_without_execution"
    retain_exact_previous_current_source_only(a,get,shared,ctx,output,current_census,runtime)
    shared.PHASE="authenticate_historical_qualified_actual_get_source_and_runtime"
    retained=proof/"RETAINED-QUALIFIED-ACTUAL-ORIGINAL-GET"
    prior=retained/"source";runtime_dir=retained/"runtime"
    with shared.exact_known_archive(a.qualified_get_source_artifact,QUALIFIED_GET_SOURCE) as z:
        ix,rows=shared.archive_index(z,QUALIFIED_GET_SOURCE)
        req(sum(r["bytes"] for r in rows.values())==QUALIFIED_GET_SOURCE[4],"different historical actual qualified Get expanded source custody")
        raw_census=shared.copy_member(nd,z,ix,rows,"GENERATED-PROJECTED-METHODS-GET-PHYSICAL-CENSUS.json",retained/"SOURCE-CENSUS.json",QUALIFIED_GET_CENSUS)
        prior_census=nd.object_json(raw_census);prefix="generated-projected-methods-get/"
        req(len(prior_census)==177 and sum(n.endswith(".rs") for n in prior_census)==170
            and {n[len(prefix):] for n in ix if n.startswith(prefix)}==set(prior_census),
            "different exact previously qualified actual Get source roster")
        for name,pin in sorted(prior_census.items()):
            actual=shared.member(z,ix,rows,prefix+name);req(shared.pin(actual)==pin,"different exact historical qualified Get physical source")
            nd.emit(prior/name,actual)
        hand_pins={name:digest for name,stage,size,digest in ASSETS.values()}
        runtime.validate_actual_runnable_source(prior,prior_census,QUALIFIED_GET_PRIMARY,QUALIFIED_GET_LEDGER,True,True,hand_pins)
        raw_result=shared.copy_member(nd,z,ix,rows,"RESULT.json",retained/"SOURCE-RESULT.json",QUALIFIED_GET_SOURCE_RESULT)
        prior_source_result=nd.object_json(raw_result)
        req(prior_source_result["schema"]=="treedb-original-projected-methods-get-source-qualification/v1"
            and prior_source_result["status"]=="PROJECTED_METHODS_GET_SOURCE_EMITTED_NOT_EXECUTED"
            and prior_source_result["actual_primary_receipt"]["sha256"]==QUALIFIED_GET_PRIMARY
            and prior_source_result["actual_ownership_ledger"]["sha256"]==QUALIFIED_GET_LEDGER
            and prior_source_result["actual_generated_census"]["sha256"]==QUALIFIED_GET_CENSUS
            and prior_source_result["actual_retained_manual_count"]==11 and prior_source_result["actual_separate_projected_lower_count"]==2
            and prior_source_result["rust_emitted"] is True and prior_source_result["runnable_entrypoint"] is True
            and all(prior_source_result[k] is False for k in ("rust_runtime_executed","native_reexecution","prior_rust_reexecution","original_runtime_parity",
                "source_startup_execution_authority","original_unentered_startup_executed","universal_original_startup_equivalence")),
            "different exact historical qualified Get source-only emission scope")
        for name in ("compiler-build.status.json","translation.status.json"):
            data=shared.copy_member(nd,z,ix,rows,name,retained/name)
            req(nd.object_json(data)["exit"]==0,"different historical actual Get successful compiler/CLI status")
        nd.emit_json(retained/"ACTUAL-SOURCE-RAW-PINS.json",rows)
    with shared.exact_known_archive(a.qualified_get_runtime_artifact,QUALIFIED_GET_RUNTIME) as z:
        ix,rows=shared.archive_index(z,QUALIFIED_GET_RUNTIME)
        req(sum(r["bytes"] for r in rows.values())==QUALIFIED_GET_RUNTIME[4],"different historical actual qualified Get expanded runtime custody")
        names=["RESULT.json","ACTUAL-EMITTED-RUNNABLE-CENSUS.json","ACTUAL-RUNNABLE-PRIMARY.json","ACTUAL-RUNNABLE-OWNERSHIP.json",
            "FULL-READONLY-INPUT-FREEZE.json","RETAINED-NATIVE-ALL-ITEM-PROOF.json"]
        for mode in ("debug","release"):
            names.extend(mode+"-"+name for name in ("actual-linked-runnable-source.json","detached-original-reader.request.json",
                "detached-original-reader.status.json","detached-original-reader.stdout","detached-original-reader.stderr","executable.bin",
                "independent-all-item-transcript-proof.json","runnable-build.request.json","runnable-build.status.json","runnable-build.stdout",
                "runnable-build.stderr","runnable.d"))
        for name in names:shared.copy_member(nd,z,ix,rows,name,runtime_dir/name,QUALIFIED_GET_RUNTIME_RESULT if name=="RESULT.json" else None)
        result=nd.object_json(nd.raw(runtime_dir/"RESULT.json"))
        req(result["schema"]=="original-generated-archived-owned-projected-methods-get-experiment-offline-parity/v1"
            and result["status"]=="PASS" and result["actual_runnable_compiled"] is True
            and result["rust_runtime_executed"] is True and result["original_runtime_parity"] is True
            and result["actual_frozen_database_immutable"] is True and result["trusted_primary_sha256"]==QUALIFIED_GET_PRIMARY
            and result["trusted_ownership_sha256"]==QUALIFIED_GET_LEDGER
            and result["actual_emitted_census_sha256"]==QUALIFIED_GET_CENSUS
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
        req(len(actual_freeze)==2734 and sha(actual_freeze)=="9f0bc755d33999aadf6f2f9b1890d48e09515ce2e0b1a5649b5d6d20c8da0a24"
            and len(native_map["actual_database"])==11 and len(native_map["actual_database_directories"])==4,
            "different exact actual prior Get frozen DB physical census")
        for freeze in (nd.object_json(actual_freeze),
            nd.object_json(nd.raw(proof/"RETAINED-ACTUAL-PROJECTED-RUNTIME/FULL-READONLY-INPUT-FREEZE.json"))):
            req(freeze["actual_database"]==native_map["actual_database"]
                and freeze["actual_database_directories"]==native_map["actual_database_directories"],
                "different actual original native/Has/Get frozen DB")
        for mode,row in zip(("debug","release"),result["profiles"],strict=True):
            exe=runtime_dir/(mode+"-executable.bin");exe.chmod(0o400);binary=nd.raw(exe)
            linked=nd.object_json(nd.raw(runtime_dir/(mode+"-actual-linked-runnable-source.json")))
            dep=nd.raw(runtime_dir/(mode+"-runnable.d"))
            req(row["mode"]==mode and binary.startswith(b"\x7fELF") and shared.pin(binary)==row["executable"]
                and (len(binary),sha(binary))==QUALIFIED_GET_ELFS[mode] and (len(dep),sha(dep))==QUALIFIED_GET_DEPS[mode]
                and nd.object_json(nd.raw(runtime_dir/(mode+"-runnable-build.status.json")))["exit"]==0
                and nd.object_json(nd.raw(runtime_dir/(mode+"-detached-original-reader.status.json")))["exit"]==0
                and nd.raw(runtime_dir/(mode+"-detached-original-reader.stdout"))==ctx.native["reader-proof/native-reference.stdout"]
                and nd.raw(runtime_dir/(mode+"-detached-original-reader.stderr"))==ctx.native["reader-proof/native-reference.stderr"]
                and nd.raw(runtime_dir/(mode+"-independent-all-item-transcript-proof.json"))==nd.raw(runtime_dir/"RETAINED-NATIVE-ALL-ITEM-PROOF.json")
                and row["actual_linked_generated_rust"]==170
                and linked["generated"]=={name:pin for name,pin in prior_census.items() if name.endswith(".rs")}
                and len(linked["retained_dependencies"])==50,
                "different actual qualified original Get Go-free D/R ELF, source links or complete retained native streams")
        unit=result["actual_new_projected_get_provider_tests"]
        req(unit["schema"]=="treedb-projected-get-provider-new-tests/v1" and len(unit["actual_tests"])==3
            and all(row["actual_one_unit_passed"] is True for row in unit["actual_tests"])
            and len(unit["actual_selected_value_observations"])==8
            and all(unit[k] is True for k in ("actual_full_raw_selected_value_digests_match_independent_retained_writer",
                "actual_selected_leaf_request_one_inline_empty_and_miss","actual_selected_value_pointer_record_request_one_additional_only_for_pointer",
                "actual_retired_and_zero_budget_no_record_request","actual_new_raw_value_budget_controls",
                "actual_no_prior_has_provider_unit_reexecution","database_and_emitted_source_immutable"))
            and all(unit[k] is False for k in ("stored_tombstone_on_this_user_root_claimed","prior_native_or_rust_application_reexecution",
                "expected_values_or_transcript_supplied_to_tests")),
            "different actual qualified prior Get raw provider evidence or physical scope")
        status_pins={
            "physical-selected-value-read-trace":(282,"9b329c31f39bab53c214f10966a9ba389dfa7d4339868dbf4cd2b69a8a434dea"),
            "selected-group-value-bound":(284,"997783309a828d8b28c3586ea52b4320d61e21448204f28b34bcd0e96f1a83c1"),
            "selected-single-value-bound":(281,"d219fc264129e77d7d77800466f06054e5a5c1532190a8fe216c4d37ef65fd10")}
        stdout_pins={
            "physical-selected-value-read-trace":(2877,"31f06864e721f5ceb4c7264043f9fd2a697bd88cdcd54bf33f7fc29c8f0eae78"),
            "selected-group-value-bound":(215,"66c24eb0862e05523bc018c3e3cf0fb6cf628daad3c8f664cb94b66fe847ae7f"),
            "selected-single-value-bound":(207,"0b15a32a5f7bde67b4ecc1416966ab0d9d14689e068479c6e1e3b19f87d3088c")}
        actual_units={row["test_label"]:row for row in unit["actual_tests"]}
        req(set(actual_units)==set(status_pins)==set(stdout_pins),"different exact three new prior Get provider test labels")
        for label,row in sorted(actual_units.items()):
            for suffix in ("request.json","status.json","stdout","stderr"):
                name=label+"."+suffix
                data=shared.copy_member(nd,z,ix,rows,name,runtime_dir/name)
                if suffix=="status.json":
                    req((len(data),sha(data))==status_pins[label] and nd.object_json(data)["exit"]==0,"different actual prior new provider unit successful process status")
                elif suffix=="stdout":
                    req((len(data),sha(data))==stdout_pins[label]==(row["stdout_bytes"],row["stdout_sha256"]),
                        "different exact actual prior provider unit stdout")
                elif suffix=="stderr":
                    req((len(data),sha(data))==(row["stderr_bytes"],row["stderr_sha256"]),"different actual prior unit stderr")
        nd.emit_json(retained/"ACTUAL-RUNTIME-RAW-PINS.json",rows)
    nd.readonly(retained);retained_before=nd.census(retained);ctx.immutable_prior();ctx.check_source()
    shared.PHASE="actual_current_get_source_only_physical_comparison"
    req(nd.census(prior)==prior_census and nd.census(output)==current_census
        and set(prior_census)==set(current_census),"different exact current vs historically qualified Get physical source roster")
    changed=[{"path":n,"prior":prior_census[n],"current":current_census[n]}
        for n in sorted(current_census) if current_census[n]!=prior_census[n]]
    nonreceipt=[row for row in changed if row["path"] not in (GET_PRIMARY,GET_LEDGER)]
    for name in sorted(set(current_census)-{GET_PRIMARY,GET_LEDGER}):
        if not any(row["path"]==name for row in nonreceipt):
            req(nd.raw(output/name)==nd.raw(prior/name),"different actual equal-pin nonreceipt source bytes")
    nd.emit_json(proof/"ACTUAL-CURRENT-PROJECTED-GET-PHYSICAL-SOURCE-COMPARISON.json",
        {"all_nonreceipt_physical_source_identical":not nonreceipt,"all_changed_physical_rows":changed,"nonreceipt_changed_physical_rows":nonreceipt})
    req(not nonreceipt,"current actual Get nonreceipt source bytes differ from prior runtime-qualified source; no replay or implicit promotion")
    old=nd.object_json(nd.raw(prior/GET_LEDGER));cur=nd.object_json(nd.raw(output/GET_LEDGER))
    stable=lambda row:(row["source"],row.get("stable_checked_contract"),row.get("stable_hand_state_access"),row.get("stable_selected_generated_contract"))
    for key,expected in (("manual_declarations",11),("generated_declarations",14)):
        a_rows={r["source"]["id"]:stable(r) for r in old[key]};b_rows={r["source"]["id"]:stable(r) for r in cur[key]}
        req(len(a_rows)==len(b_rows)==expected and a_rows==b_rows,"different exact current vs prior checked source/ABI ownership")
    old_source={(r["package"],r["go_file"]):r["go_sha256"] for r in old["actual_source_files"]}
    current_source={(r["package"],r["go_file"]):r["go_sha256"] for r in cur["actual_source_files"]}
    req(old_source==current_source,"different exact original selected Go source file identities")
    for key in ("actual_archive_pin_sha256","actual_archive_native_input_sha256","stable_original_startup_adapter_contracts",
        "cargo_manifest_sha256","cargo_lock_sha256","user_owned_assets","prior_manual_contract_custody_only","prior_get_manual_contract_custody_only"):
        req(old[key]==cur[key],"different exact retained source/hand/ABI ownership "+key)
    for key in ("projected_lower","projected_get_lower"):
        req(old[key]["source"]==cur[key]["source"]
            and old[key]["actual_checked_projected_hand_descriptor"]==cur[key]["actual_checked_projected_hand_descriptor"]
            and old[key]["hand_path"]==cur[key]["hand_path"] and old[key]["hand_sha256"]==cur[key]["hand_sha256"],
            "different exact prior/current explicit lower source and checked hand ABI identity")
    for key in ("nil_destination_only","complete_original_body_emitted","actual_emitted_nil_only_lower_adapter_sha256",
        "actual_emitted_nil_only_lower_adapter_bytes","explicit_selected_value_maximum","actual_emitted_capacity_class_sha256"):
        req(old["projected_get_lower"][key]==cur["projected_get_lower"][key],"different exact current/prior nil-only lower source/capacity scope")
    req(nd.census(retained)==retained_before and nd.census(output)==current_census,
        "different immutable prior actual runtime/source or current emitted output after comparison")
    ctx.immutable_prior();ctx.check_source()
    nd.emit_json(proof/"GET-SOURCE-REJOIN-RESULT.json",{"schema":"treedb-current-integrated-projected-get-source-only-rejoin/v1",
        "status":"PASS_CURRENT_SOURCE_ONLY_EXACT_PRIOR_RUNTIME_SOURCE_EQUIVALENCE","actual_current_primary":nd.record(output/GET_PRIMARY),
        "actual_current_ownership":nd.record(output/GET_LEDGER),"actual_current_census":nd.record(proof/"GENERATED-PROJECTED-METHODS-GET-PHYSICAL-CENSUS.json"),
        "actual_current_rust_files":170,"actual_current_physical_files":177,"actual_retained_manual_count":11,"actual_separate_projected_lower_count":2,
        "physical_nonreceipt_source_identical":True,"prior_source_and_runtime_immutable":True,"previous_current_source_only_proof_retained":True,"historical_original_runtime_parity_previously_verified":True,
        "actual_prior_primary_sha256":QUALIFIED_GET_PRIMARY,"actual_prior_ownership_sha256":QUALIFIED_GET_LEDGER,"actual_prior_census_sha256":QUALIFIED_GET_CENSUS,
        "current_native_executed":False,"current_rust_executed":False,"current_provider_tests_executed":False,"current_cargo_executed":False,
        "host_go_list_reexecution":False,"manifest_author_reexecution":False,"prior_native_reexecution":False,"prior_rust_reexecution":False,
        "source_startup_execution_authority":False,"original_unentered_startup_executed":False,"universal_original_startup_equivalence":False})

def main():
    bootstrap=argparse.ArgumentParser(add_help=False);bootstrap.add_argument("--repository",type=Path,required=True)
    initial,_=bootstrap.parse_known_args();repo=initial.repository.resolve(strict=True);tools=repo/"scripts/verify"
    get=load_get_helper(repo)
    shared=get.load_helper(tools/"qualify-treedb-original-observer-maintained.py",get.SOURCE_HELPER_SHA,"retained_source_only")
    has=get.load_helper(tools/"qualify-treedb-original-projected-has-maintained.py",get.HAS_HELPER_SHA,"retained_has_source_and_runtime_custody")
    runtime=get.load_helper(tools/"verify-treedb-original-projected-get-rust.py",get.RUNTIME_HELPER_SHA,"retained_get_runtime_source_validation_only")
    parser=argparse.ArgumentParser(description=__doc__);shared.add_retained_observer_source_arguments(parser)
    for name in ("projected-source-artifact","projected-runtime-artifact","maintained-has-source-artifact","neutral-get-artifact",
        "prior-get-refusal-artifact","qualified-get-source-artifact","qualified-get-runtime-artifact","previous-current-get-source-only-artifact"):
        parser.add_argument("--"+name,type=Path,required=True)
    a=parser.parse_args()
    try:qualify_current_source_rejoin(a,get,shared,has,runtime)
    except (OSError,ValueError,TypeError,AttributeError,KeyError,RuntimeError,subprocess.TimeoutExpired,zipfile.BadZipFile) as e:
        if shared.PROOF is not None:
            (shared.PROOF/"STOP.json").write_text(json.dumps({"phase":shared.PHASE,"reason":str(e),"translation_launched":getattr(shared,"LAUNCHED",False)},indent=2)+"\n")
        print("STOP: "+str(e),file=sys.stderr);sys.exit(1)
if __name__=="__main__":main()
