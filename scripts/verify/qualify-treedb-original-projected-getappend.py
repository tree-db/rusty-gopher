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

PROTECTED_GET_SOURCE=(195426606,"d7ceab1b7cd04c9b3f0be7dc97814d19a160efe02e265ffe793a7b5ba5f4455a",1563,
    "39c261ff90107d1cfadf17baef215c2f1dd658a4c253e0259f0f4641976adbb8",440115503)
PROTECTED_GET_PRIMARY="185db0ddb458b443315ea09b242aa472050fbb388ca63e11493f5c3c050bc8c9"
PROTECTED_GET_LEDGER="a82971c4229ae95b587867f9d1363f85994d2bf8fe24504317e044cc5d7fd222"
PROTECTED_GET_CENSUS="edc4b11d613dcac8fb274ce26632c74b4774557727d3768f4c79260cff99aa8f"
PROTECTED_GET_RESULT="7743fe9161b2378dab6e508a8fce0c3b43475f5810399a257133b8b5f455b525"
NEUTRAL_APPEND=(4321766,"a617e909872b716c257a78273febf84f768e65a3ce0a612fd0fbcb9edaf9c563",90,
    "d4233e9b01c7e3b4d74317fbadd6bc766c9ae0abfb5b8d7f404e769f6d573a29",10715842)
def retain_qualified_actual_get(a,shared,runtime,ctx):
    nd=ctx.nd;proof=ctx.proof;ASSETS=PRIOR_ASSETS
    GET_PRIMARY=PRIOR_GET_PRIMARY;GET_LEDGER=PRIOR_GET_LEDGER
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
        input_prefix="ACTUAL-NEW-EXPLICIT-PROJECTION-INPUTS/"
        input_meta=nd.object_json(shared.member(z,ix,rows,"ACTUAL-NEW-EXPLICIT-PROJECTED-GET-INPUTS.json"))
        previous={}
        req(len(input_meta["actual_current_get_inputs"])==12,"different exact historical actual staged Get input roster")
        for name,pin in sorted(input_meta["actual_current_get_inputs"].items()):
            data=shared.member(z,ix,rows,input_prefix+name);req(shared.pin(data)==pin,"different exact historical authored Get input")
            previous[name]=data;nd.emit(retained/"current-get-inputs"/name,data)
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
        for freeze in (nd.object_json(actual_freeze),):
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
    nd.readonly(retained);before=nd.census(retained);old=ctx.immutable_prior
    def immutable():
        old();req(nd.census(retained)==before and nd.census(prior)==prior_census,"different exact immutable historical Get source/runtime/input custody")
    ctx.immutable_prior=immutable;immutable();ctx.check_source()
    return prior,prior_census,previous

def retain_protected_current_get_source(a,shared,runtime,ctx,prior,prior_census,previous):
    nd=ctx.nd;proof=ctx.proof;dest=proof/"RETAINED-PREVIOUS-CURRENT-QUALIFIED-GET-SOURCE-ONLY";crate=dest/"source"
    with shared.exact_known_archive(a.maintained_get_source_artifact,PROTECTED_GET_SOURCE) as z:
        ix,rows=shared.archive_index(z,PROTECTED_GET_SOURCE)
        req(sum(r["bytes"] for r in rows.values())==PROTECTED_GET_SOURCE[4],"different exact previous current Get source-only expanded raw custody")
        raw=shared.copy_member(nd,z,ix,rows,"GENERATED-PROJECTED-METHODS-GET-PHYSICAL-CENSUS.json",dest/"CENSUS.json",PROTECTED_GET_CENSUS)
        census=nd.object_json(raw);prefix="generated-projected-methods-get/"
        req(len(census)==177 and sum(n.endswith(".rs") for n in census)==170
            and {n[len(prefix):] for n in ix if n.startswith(prefix)}==set(census)==set(prior_census),
            "different exact previous/current Get source-only physical roster")
        for name,pin in sorted(census.items()):
            data=shared.member(z,ix,rows,prefix+name);req(shared.pin(data)==pin,"different exact historical previous-current physical source")
            nd.emit(crate/name,data)
            if name not in (PRIOR_GET_PRIMARY,PRIOR_GET_LEDGER):
                req(pin==prior_census[name] and data==nd.raw(prior/name),
                    "different actual previous/current Get nonreceipt physical source")
        hand_pins={name:digest for name,stage,size,digest in PRIOR_ASSETS.values()}
        runtime.validate_actual_runnable_source(crate,census,PROTECTED_GET_PRIMARY,PROTECTED_GET_LEDGER,True,True,hand_pins)
        result=nd.object_json(shared.copy_member(nd,z,ix,rows,"GET-SOURCE-REJOIN-RESULT.json",dest/"RESULT.json",PROTECTED_GET_RESULT))
        req(result["schema"]=="treedb-current-integrated-projected-get-source-only-rejoin/v1"
            and result["status"]=="PASS_CURRENT_SOURCE_ONLY_EXACT_PRIOR_RUNTIME_SOURCE_EQUIVALENCE"
            and result["actual_current_primary"]["sha256"]==PROTECTED_GET_PRIMARY
            and result["actual_current_ownership"]["sha256"]==PROTECTED_GET_LEDGER
            and result["actual_current_census"]["sha256"]==PROTECTED_GET_CENSUS
            and result["actual_current_physical_files"]==177 and result["actual_current_rust_files"]==170
            and result["actual_retained_manual_count"]==11 and result["actual_separate_projected_lower_count"]==2
            and result["physical_nonreceipt_source_identical"] is True
            and result["prior_source_and_runtime_immutable"] is True
            and result["historical_original_runtime_parity_previously_verified"] is True
            and all(result[k] is False for k in ("current_native_executed","current_rust_executed","current_provider_tests_executed",
                "current_cargo_executed","host_go_list_reexecution","manifest_author_reexecution","prior_native_reexecution","prior_rust_reexecution",
                "source_startup_execution_authority","original_unentered_startup_executed","universal_original_startup_equivalence")),
            "different exact previous current source-only proof scope")
        comparison=nd.object_json(shared.copy_member(nd,z,ix,rows ,"ACTUAL-CURRENT-PROJECTED-GET-PHYSICAL-SOURCE-COMPARISON.json",dest/"COMPARISON.json"))
        req(comparison["all_nonreceipt_physical_source_identical"] is True
            and not comparison["nonreceipt_changed_physical_rows"]
            and {row["path"] for row in comparison["all_changed_physical_rows"]}=={PRIOR_GET_PRIMARY,PRIOR_GET_LEDGER},
            "different exact previous current source-only actual metadata-only comparison")
        for name in ("compiler-build.status.json","translation.status.json"):
            actual=shared.copy_member(nd,z,ix,rows,name,dest/name)
            req(nd.object_json(actual)["exit"]==0,"different previous actual source-only successful build/CLI status")
        meta=nd.object_json(shared.member(z,ix,rows,"ACTUAL-NEW-EXPLICIT-PROJECTED-GET-INPUTS.json"))
        req(meta["actual_current_get_inputs"]=={n:shared.pin(v) for n,v in previous.items()} and all(shared.member(z,ix,rows,"ACTUAL-NEW-EXPLICIT-PROJECTION-INPUTS/"+n)==data for n,data in previous.items()),"different actual protected vs historical exact 12 authored inputs")
        nd.emit_json(dest/"ACTUAL-RAW-PINS.json",rows)
    nd.readonly(dest);before=nd.census(dest);old=ctx.immutable_prior
    def immutable():
        old();req(nd.census(dest)==before and nd.census(crate)==census,"different immutable previous current source-only Get proof")
    ctx.immutable_prior=immutable;immutable();ctx.check_source()
    return crate,census

def retain_neutral_get_append_actual(shared,ctx,archive):
    nd=ctx.nd;proof=ctx.proof;retained=proof/"RETAINED-QUALIFIED-ACTUAL-NEUTRAL-GET-APPEND"
    with shared.exact_known_archive(archive,NEUTRAL_APPEND) as z:
        ix,rows=shared.archive_index(z,NEUTRAL_APPEND)
        req(sum(r["bytes"] for r in rows.values())==NEUTRAL_APPEND[4],"different exact prior neutral GetAppend raw expanded bytes")
        result=nd.object_json(shared.copy_member(nd,z,ix,rows,"RESULT.json",retained/"RESULT.json","3f4cf234f9a81bf9c4ac462105b35e5c64dcef3ba0ae6bbdb7a9dcb141fd81f0"))
        req(result["schema"]=="neutral-projected-get-append-actual-component-qualification/v1" and result["status"]=="PASS"
            and result["actual_native_new_run_count"]==1 and result["actual_generated_original_shaped_get_append"] is True
            and result["explicit_hand_owner_lookup_pointer_and_driver"] is True and result["actual_generated_disabled_stats"] is True
            and all(result[k] is False for k in ("prior_native_or_rust_reexecution","expected_transcript_input","generated_original_main","original_unentered_effects_executed","universal_equivalence","original_treedb_storage_claim")),"different prior genuine bounded neutral GetAppend scope")
        for stage in ("actual-compiler-projected-emission","debug-build","release-build","native-build","native-run","debug-generated-run","release-generated-run"):
            # The actual compiler stage name is taken from the exact neutral
            # host; no process from this historical archive is entered.
            raw=shared.copy_member(nd,z,ix,rows,stage+".status.json",retained/(stage+".status.json"))
            req(nd.object_json(raw)["exit"]==0,"different actual prior successful neutral compiler/native/Rust status")
        raw_census=shared.copy_member(nd,z,ix,rows,"ACTUAL-GENERATED-NEUTRAL-PHYSICAL-CENSUS.json",retained/"CENSUS.json","3f6817901bedf2a23bc012e6f1d079159147e255ff452e18b52c76034e5f6276")
        census=nd.object_json(raw_census);prefix="actual-generated-neutral-component/"
        req(len(raw_census)==3236 and census==result["actual_component_census"] and {n[len(prefix):] for n in ix if n.startswith(prefix)}==set(census),"different prior actual neutral complete emitted physical census")
        for name,pin in sorted(census.items()):
            data=shared.member(z,ix,rows,prefix+name);req(shared.pin(data)==pin,"different prior actual neutral source")
            nd.emit(retained/"source"/name,data)
        receipt=nd.object_json(nd.raw(retained/"source/go2rust-projected-get-append-neutral-emission.json",15915,"62f6cf46c0d7505bdb189d7cc0ab1a9efc0dd905d48ee5cb147a5d2dda7be401"))
        req(receipt["actual_generated_get_append"]["private_single_use_pointer_witness_not_go_value"] is True
            and len(receipt["actual_generated_get_append"]["actual_lookup_result_type_ids"])==6
            and receipt["actual_checked_pinned_nil_spread_capacity_source"]["CapacityAuthority"] is False,"different prior actual neutral checked source roles")
        native=shared.member(z,ix,rows,"neutral-native","a7e32ab13e34b3515a83cd8369b430081aa30b8777642f6bc076b46fabeef002")
        req(len(native)==1833901 and native.startswith(b"\x7fELF"),"different prior neutral actual native ELF")
        nd.emit(retained/"native-elf",native);(retained/"native-elf").chmod(0o400)
        native_out=shared.member(z,ix,rows,"native-run.stdout",sha(b""))
        native_err=shared.member(z,ix,rows,"native-run.stderr","1b291a7de0528801faa857d00b3bbbba089fe81f061b092bc6c452dc6e6e66f0")
        req(native_out==b"" and len(native_err)==555,"different raw actual prior neutral GetAppend stream")
        nd.emit(retained/"native.stdout",native_out);nd.emit(retained/"native.stderr",native_err)
        elfs={"debug":(6148440,"bbfcc0658e5c41d986b9a68d229524fd8ef01a6fb0aa87e157c6242f8653c49b"),
            "release":(589880,"5f0aa0649785f55e39e03c8b288e4e5abe07c3dd6488d16c2ad6eea92995dd73")}
        for mode,row in zip(("debug","release"),result["profiles"],strict=True):
            size,digest=elfs[mode];binary=shared.member(z,ix,rows,mode+"-generated-elf",digest)
            req(len(binary)==size and binary.startswith(b"\x7fELF") and row["mode"]==mode and row["binary"]==shared.pin(binary)
                and row["actual_linked_rust_source_count"]==sum(n.endswith(".rs") for n in census)
                and row["observed"]["actual_rows"]==12 and row["observed"]["actual_selected_lookup_count"]==12 and row["observed"]["actual_pointer_reads"]==1
                and row["actual_generated_get_append_and_pointer_effect_audit_pass"] is True
                and shared.member(z,ix,rows,mode+"-generated-run.stdout")==native_out and shared.member(z,ix,rows,mode+"-generated-run.stderr")==native_err,
                "different actual prior neutral GetAppend source-linked D/R raw stream/effects")
            nd.emit(retained/(mode+"-elf"),binary);(retained/(mode+"-elf")).chmod(0o400)
        nd.emit_json(retained/"ACTUAL-RAW-PINS.json",rows)
    nd.readonly(retained);before=nd.census(retained);old=ctx.immutable_prior
    def immutable():
        old();req(nd.census(retained)==before,"different exact immutable prior actual neutral GetAppend evidence")
    ctx.immutable_prior=immutable;immutable();ctx.check_source()

def explicit_projected_get_append_inputs(shared,ctx,previous,append_pins,asset_pins):
    import copy
    nd=ctx.nd;old=ctx.actual_inputs
    expected_prior={"projected-get-v11-adapters.json","projected-get-library-adapters.json","projected-get-startup-adapters.json",
        "projected-get-startup-registrations.json","projected-get-material-startup-adapters.json","projected-get-startup-disposition.json",
        "projected-get-observer-adapters.json","projected-get-has-methods-adapters.json","projected-get-methods-adapters.json",
        "projected-get-hand-operations.rs","projected-get-reader.rs","projected-get-vlog-read.rs"}
    req(set(previous)==expected_prior,"different exact previous qualified Get input roster")
    combined={**old,**previous};files={}
    def obj(name):return nd.object_json(combined[name])
    def encode(value):return (json.dumps(value,ensure_ascii=False,indent=2)+"\n").encode()
    def joins(row,file,key,target):
        req(row[file]==target and row[key]==sha(combined[target]),"different exact prior input chain "+target)
    def put(name,row):
        req(name not in combined and name not in files and Path(name).name==name,"different new explicit material path")
        files[name]=encode(row)
    def link(row,file,key,target):
        req(target in files,"different fresh exact chain target")
        row[file]=target;row[key]=sha(files[target])
    def changes(old_row,new_row,fields):
        req(set(old_row)==set(new_row) and {k for k in old_row if old_row[k]!=new_row[k]}==set(fields),
            "different exact explicit successor metadata-only fields")
    req(set(asset_pins)=={"hand_operations","reader"},"different exact current distinct hand asset roster")
    for module,name in (("hand_operations","projected-get-append-hand-operations.rs"),("reader","projected-get-append-reader.rs")):
        repo_file,pin=asset_pins[module];data=nd.raw(ctx.repo/repo_file)
        req(shared.pin(data)==pin and name not in combined and name not in files,"different exact separately pinned current raw selected lower asset")
        files[name]=data
    # VLog bounded selected value decoder is exactly the already-qualified Get
    # asset; stage its raw bytes unchanged under its previous explicit name.
    req("projected-get-vlog-read.rs" not in old,"different fresh stage for already qualified Get VLog asset")
    files["projected-get-vlog-read.rs"]=previous["projected-get-vlog-read.rs"]
    get_old=obj("projected-get-methods-adapters.json")
    req(get_old["schema"]=="go2rust-archived-owned-projected-methods-get-experiment/v1" and get_old["value_maximum"]==65536
        and get_old["hand_provider"]["function"]=="lookup_entry_bytes" and get_old["hand_provider"]["result_enum"]=="EntryBytesLookup","different exact previous actual Get nil-only hand lower contract custody")
    v11_old=obj("projected-get-v11-adapters.json");v11=copy.deepcopy(v11_old)
    adapters={r["id"]:r for r in v11["adapters"]}
    req(len(adapters)==len(v11["adapters"]) and get_old["promote_parent_id"] in adapters,"different checked prior source ABI")
    modules={r["module"]:r for r in v11["hand_assets"]};old_modules={r["module"]:r for r in v11_old["hand_assets"]}
    req(len(modules)==len(old_modules)==8 and modules["vlog_read"]["rust_file"]=="projected-get-vlog-read.rs"
        and modules["vlog_read"]["rust_sha256"]==sha(files["projected-get-vlog-read.rs"]),"different exact retained previous VLog asset and hand module roster")
    for module,old_name,new_name in (("hand_operations","projected-get-hand-operations.rs","projected-get-append-hand-operations.rs"),
        ("reader","projected-get-reader.rs","projected-get-append-reader.rs")):
        row=modules[module];req(row["rust_file"]==old_name and row["rust_sha256"]==sha(combined[old_name]),"different previous exact hand asset")
        row["rust_file"]=new_name;row["rust_sha256"]=sha(files[new_name]);changes(old_modules[module],row,("rust_file","rust_sha256"))
    req(v11_old["resource"]["rust_file"]=="projected-get-hand-operations.rs"
        and v11_old["resource"]["rust_sha256"]==sha(previous["projected-get-hand-operations.rs"]),"different exact previous owner hand asset")
    v11["resource"]["rust_file"]="projected-get-append-hand-operations.rs"
    v11["resource"]["rust_sha256"]=sha(files["projected-get-append-hand-operations.rs"])
    changes(v11_old["resource"],v11["resource"],("rust_file","rust_sha256"))
    changes(v11_old,v11,("resource","hand_assets"));put("projected-get-append-v11-adapters.json",v11)
    lib_old=obj("projected-get-library-adapters.json");lib=copy.deepcopy(lib_old)
    joins(lib,"resource_manifest_file","resource_manifest_sha256","projected-get-v11-adapters.json")
    link(lib,"resource_manifest_file","resource_manifest_sha256","projected-get-append-v11-adapters.json")
    changes(lib_old,lib,("resource_manifest_file","resource_manifest_sha256"));put("projected-get-append-library-adapters.json",lib)
    start_old=obj("projected-get-startup-adapters.json");start=copy.deepcopy(start_old)
    joins(start,"source_manifest_file","source_manifest_sha256","projected-get-v11-adapters.json")
    link(start,"source_manifest_file","source_manifest_sha256","projected-get-append-v11-adapters.json")
    changes(start_old,start,("source_manifest_file","source_manifest_sha256"));put("projected-get-append-startup-adapters.json",start)
    reg_old=obj("projected-get-startup-registrations.json");reg=copy.deepcopy(reg_old)
    joins(reg,"startup_manifest_file","startup_manifest_sha256","projected-get-startup-adapters.json")
    link(reg,"startup_manifest_file","startup_manifest_sha256","projected-get-append-startup-adapters.json")
    changes(reg_old,reg,("startup_manifest_file","startup_manifest_sha256"));put("projected-get-append-startup-registrations.json",reg)
    mat_old=obj("projected-get-material-startup-adapters.json");mat=copy.deepcopy(mat_old)
    joins(mat,"library_manifest_file","library_manifest_sha256","projected-get-library-adapters.json")
    joins(mat,"registration_manifest_file","registration_manifest_sha256","projected-get-startup-registrations.json")
    link(mat,"library_manifest_file","library_manifest_sha256","projected-get-append-library-adapters.json")
    link(mat,"registration_manifest_file","registration_manifest_sha256","projected-get-append-startup-registrations.json")
    changes(mat_old,mat,("library_manifest_file","library_manifest_sha256","registration_manifest_file","registration_manifest_sha256"))
    put("projected-get-append-material-startup-adapters.json",mat)
    disp_old=obj("projected-get-startup-disposition.json");disp=copy.deepcopy(disp_old)
    req(disp["combined_input_sha256"]==sha(previous["projected-get-material-startup-adapters.json"])
        and len(disp["original_root_dispositions"])==392 and len(disp["opaque_owner_dispositions"])==114,
        "different exact previous active original startup custody")
    disp["combined_input_sha256"]=sha(files["projected-get-append-material-startup-adapters.json"])
    changes(disp_old,disp,("combined_input_sha256",));put("projected-get-append-startup-disposition.json",disp)
    obs_old=obj("projected-get-observer-adapters.json");obs=copy.deepcopy(obs_old)
    joins(obs,"material_manifest_file","material_manifest_sha256","projected-get-material-startup-adapters.json")
    joins(obs,"startup_disposition_file","startup_disposition_sha256","projected-get-startup-disposition.json")
    link(obs,"material_manifest_file","material_manifest_sha256","projected-get-append-material-startup-adapters.json")
    link(obs,"startup_disposition_file","startup_disposition_sha256","projected-get-append-startup-disposition.json")
    changes(obs_old,obs,("material_manifest_file","material_manifest_sha256","startup_disposition_file","startup_disposition_sha256"))
    put("projected-get-append-observer-adapters.json",obs)
    has_old=obj("projected-get-has-methods-adapters.json");has=copy.deepcopy(has_old)
    joins(has,"observer_manifest_file","observer_manifest_sha256","projected-get-observer-adapters.json")
    link(has,"observer_manifest_file","observer_manifest_sha256","projected-get-append-observer-adapters.json")
    has["hand_provider"]["rust_file"]="projected-get-append-hand-operations.rs"
    has["hand_provider"]["rust_sha256"]=sha(files["projected-get-append-hand-operations.rs"])
    changes(has_old["hand_provider"],has["hand_provider"],("rust_file","rust_sha256"))
    changes(has_old,has,("observer_manifest_file","observer_manifest_sha256","hand_provider"))
    put("projected-get-append-has-methods-adapters.json",has)
    get=copy.deepcopy(get_old)
    joins(get,"has_manifest_file","has_manifest_sha256","projected-get-has-methods-adapters.json")
    link(get,"has_manifest_file","has_manifest_sha256","projected-get-append-has-methods-adapters.json")
    get["hand_provider"]["rust_file"]="projected-get-append-hand-operations.rs"
    get["hand_provider"]["rust_sha256"]=sha(files["projected-get-append-hand-operations.rs"])
    changes(get_old["hand_provider"],get["hand_provider"],("rust_file","rust_sha256"))
    changes(get_old,get,("has_manifest_file","has_manifest_sha256","hand_provider"))
    put("projected-get-append-get-methods-adapters.json",get)
    outer=copy.deepcopy(append_pins)
    req(outer["schema"]=="go2rust-archived-owned-projected-methods-get-append-experiment/v1"
        and outer["source_policy"]=="bounded-readonly-checked-owner-generated-nil-only-append/v1"
        and outer["value_maximum"]==65536 and outer["promote_lower_id"]==get["lower_method"]["id"]
        and outer["lookup_id"]==get["capacity_source"]["lookup"]["id"]
        and outer["pointer_id"]==get["capacity_source"]["pointer_append"]["id"]
        and outer["stats_id"]==get["capacity_source"]["stats_inline"]["id"]
        and outer["hand_provider"]=={"module":"hand_operations","lookup_function":"lookup_leaf_value_view",
            "lookup_enum":"LeafValueViewLookup","pointer_function":"append_pointer_value_for_key_raw",
            "raw_pointer_type":"RawOriginalValuePtr","witness_type":"SelectedPointerWitness",
            "rust_file":"projected-get-append-hand-operations.rs","rust_sha256":sha(files["projected-get-append-hand-operations.rs"]),"maximum":65536}
        and "get_manifest_file" not in outer and "get_manifest_sha256" not in outer,
        "different exact active GetAppend promotion and separate selected raw lower descriptors")
    link(outer,"get_manifest_file","get_manifest_sha256","projected-get-append-get-methods-adapters.json")
    put("projected-get-append-methods-adapters.json",outer)
    req(len(files)==13,"different complete fresh distinct GetAppend metadata and hand assets")
    shared.stage_additional_explicit_inputs(ctx,files)
    staged={**old,**files}
    def physical(name):
        req(name in staged and Path(name).name==name,"different physical current nested input leaf")
        path=ctx.stage/name
        req(path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode) and nd.raw(path)==staged[name],
            "different exact physical current nested input bytes")
        return staged[name]
    def joined(row,file,key):
        name=row[file];data=physical(name)
        req(sha(data)==row[key],"different physical current nested input digest")
        return name,nd.object_json(data)
    outer=nd.object_json(physical("projected-get-append-methods-adapters.json"))
    gn,get=joined(outer,"get_manifest_file","get_manifest_sha256")
    hn,has=joined(get,"has_manifest_file","has_manifest_sha256")
    on,obs=joined(has,"observer_manifest_file","observer_manifest_sha256")
    mn,mat=joined(obs,"material_manifest_file","material_manifest_sha256")
    dn,disp=joined(obs,"startup_disposition_file","startup_disposition_sha256")
    ln,lib=joined(mat,"library_manifest_file","library_manifest_sha256")
    rn,reg=joined(mat,"registration_manifest_file","registration_manifest_sha256")
    sn,start=joined(reg,"startup_manifest_file","startup_manifest_sha256")
    v11n,v11=joined(lib,"resource_manifest_file","resource_manifest_sha256")
    v11n2,resource=joined(start,"source_manifest_file","source_manifest_sha256")
    req(v11n==v11n2=="projected-get-append-v11-adapters.json" and v11==resource
        and len({gn,hn,on,mn,dn,ln,rn,sn,v11n})==9
        and disp["combined_input_sha256"]==sha(physical(mn))
        and disp["stock_source_snapshot_sha256"]==mat["opaque_source_snapshot_sha256"]
        and sha(physical(mat["opaque_source_snapshot_file"]))==mat["opaque_source_snapshot_sha256"]
        and sha(physical(lib["cargo_library_manifest_file"]))==lib["cargo_library_manifest_sha256"],
        "different exact common physical current GetAppend V11 and nested source joins")
    for row in v11["hand_assets"]+obs["startup_hand_modules"]+[r["hand"] for r in start["startup_adapters"]]+[v11["resource"],has["hand_provider"],get["hand_provider"],outer["hand_provider"]]:
        req(sha(physical(row["rust_file"]))==row["rust_sha256"],"different checked current user hand source hash")
    cargo=v11["cargo"];profile=disp["language_runtime_bootstrap_profile"]
    req(sha(physical(cargo["manifest_file"]))==cargo["manifest_sha256"] and sha(physical(cargo["lock_file"]))==cargo["lock_sha256"]
        and sha(physical(profile["native_reference_result_file"]))==profile["native_reference_result_sha256"]
        and sha(physical(profile["native_reference_process_receipt_file"]))==profile["native_reference_process_receipt_sha256"],
        "different exact original Cargo and historical native profile custody")
    req(outer["hand_provider"]["rust_file"]==get["hand_provider"]["rust_file"]==has["hand_provider"]["rust_file"]==v11["resource"]["rust_file"],
        "different exact shared projected hand source module")
    nd.emit_json(ctx.proof/"ACTUAL-NEW-EXPLICIT-PROJECTED-GET-APPEND-INPUTS.json",{
        "prior_actual_qualified_get_inputs":{k:shared.pin(v) for k,v in sorted(previous.items())},
        "actual_current_get_append_inputs":{k:shared.pin(v) for k,v in sorted(files.items())},
        "exact_current_physical_v11_joint":v11n,"all_nested_physical_source_and_manifest_joins":True,
        "prior_author_reexecution":False,"host_go_list_reexecution":False,"original_selected_source_changed":False})
    return ctx.stage/"projected-get-append-methods-adapters.json"

def qualify_projected_get_append_provider_tests(nd,proof,cargo,binname,crate,source,census,env,db,check_input):
    """Only the two new split GetAppend provider tests; no prior provider replay."""
    import re
    ref=proof/"retained-native/expected-reference.tsv"
    req(ref.resolve(strict=True)==ref and stat.S_ISREG(ref.lstat().st_mode),"different exact retained original writer reference")
    data=ref.read_bytes()
    req(len(data)==316975 and sha(data)=="7225013b1b75a151eb10541c787c5aeda1ab2cf8b60720bd5f305d9c814bbedd","different exact independent writer reference")
    lines=data.split(b"\n");req(len(lines)==599 and lines[0]==b"TREEDB_ORIGINAL_597_REFERENCE_V1\t597" and lines[-1]==b"","different exact writer reference envelope")
    live={}
    for row in lines[1:-1]:
        key,value,non_nil=row.split(b"\t");req(non_nil==b"0" and key not in live,"different exact canonical live writer row")
        live[key.decode("ascii")]=bytes.fromhex(value.decode("ascii"))
    req(len(live)==597,"different exact original writer reference roster")
    names=(("neutral-split-six-slot-projection","reader::public_reader_tests::selected_leaf_view_projection_preserves_raw_six_slot_roles",False),
        ("physical-selected-leaf-and-pointer-witness","reader::public_reader_tests::actual_leaf_view_and_selected_pointer_witness_reads_are_separate",True))
    req(all(k not in env for k in ("RG_PROJECTED_GETAPPEND_FIXTURE_DB","RG_PROJECTED_GET_FIXTURE_DB","RG_PROJECTED_HAS_FIXTURE_DB")),"unexpected actual provider test inputs")
    tests=[];observations=[]
    for label,test,physical in names:
        req(check_input() and nd.census(crate)==census and nd.census(source)==census,"different actual immutable provider test inputs")
        test_env=dict(env);flags=[]
        if physical:test_env["RG_PROJECTED_GETAPPEND_FIXTURE_DB"]=str(db);flags=["--ignored"]
        argv=[cargo,"test","--bin",binname,"--offline","--locked","--",test,"--exact","--test-threads=1","--nocapture",*flags]
        try:stdout,stderr=nd.run(proof,label,argv,crate,test_env,timeout=600)
        finally:req(check_input() and nd.census(crate)==census and nd.census(source)==census,"different actual immutable DB/source after new provider test")
        req(stdout.count(b"running 1 test")==1 and stdout.count(b"test result: ok. 1 passed; 0 failed;")==1,"different exact new provider test one-unit PASS")
        found=re.findall(rb"lookup_view checksum=(true|false) key_hex=([0-9a-f]*) kind=(empty|inline|pointer) flags=(\d+) revision=(\d+) row=(\d+) page=(\d+) len=(\d+) sha256=([0-9a-f]{64}) leaf_reads=1 value_reads=([01])(?: offset=(\d+) length=(\d+) file_id=(\d+))?(?:\r?\n)",stdout)
        missing=re.findall(rb"lookup_view_missing checksum=(true|false) key_hex=([0-9a-f]*) page=(\d+) leaf_reads=1 value_reads=0(?:\r?\n)",stdout)
        refused=re.findall(rb"lookup_witness_refused checksum=(true|false) role=(wrong-key|wrong-pointer|wrong-budget|closed|foreign-owner) value_reads=0(?:\r?\n)",stdout)
        if not physical:req(not found and not missing and not refused,"different neutral projection no actual stored database claim")
        else:
            kinds={b"alpha/0000".hex():b"inline",b"alpha/0001".hex():b"pointer",b"alpha/0002".hex():b"pointer",b"alpha/0003".hex():b"empty"}
            req(len(found)==8 and len(missing)==2 and len(refused)==10 and len({(x[0],x[1]) for x in found})==8
                and len({(x[0],x[1]) for x in missing})==2 and len({(x[0],x[1]) for x in refused})==10,"different exact actual physical live/miss/witness refusal roster")
            for values in (found,missing,refused):
                req(sorted(x[1:] for x in values if x[0]==b"false")==sorted(x[1:] for x in values if x[0]==b"true"),"different exact checksum-profile physical source/read observations")
            for profile in (b"false",b"true"):
                rows=[x for x in found if x[0]==profile];miss=[x for x in missing if x[0]==profile];reject=[x for x in refused if x[0]==profile]
                req({x[1].decode():x[2] for x in rows}==kinds and {x[1].decode() for x in miss}=={b"alpha/0005".hex()}
                    and {x[1] for x in reject}=={b"wrong-key",b"wrong-pointer",b"wrong-budget",b"closed",b"foreign-owner"},"different exact actual selected raw role/invalid private witness controls")
                for _,key,kind,flags,revision,row,page,length,digest,value_reads,offset,physical_len,file_id in rows:
                    v=live[key.decode()];pointer=kind==b"pointer"
                    req(int(length)==len(v) and digest.decode()==sha(v) and int(value_reads)==int(pointer)
                        and (int(flags)&3)==(1 if pointer else 0) and (len(v)==0 if kind==b"empty" else len(v)>0)
                        and bool(offset)==bool(physical_len)==bool(file_id)==pointer,
                        "different actual selected value bytes vs independently retained writer and split read trace")
                    physical_ptr=None
                    if pointer:
                        physical_ptr={"offset":int(offset),"length":int(physical_len),"file_id":int(file_id)}
                        req(0<=physical_ptr["offset"]<=0xffffffffffffffff and 0<=physical_ptr["length"]<=0xffffffff
                            and 0<=physical_ptr["file_id"]<=0xffffffff and (physical_ptr["file_id"]&0x7fffffff)>>23!=255,"different actual selected user-value pointer fields")
                    observations.append({"checksum":profile.decode(),"key_hex":key.decode(),"actual_kind":kind.decode(),"flags":int(flags),"revision":int(revision),
                        "row":int(row),"page":int(page),"length":len(v),"sha256":digest.decode(),"actual_selected_leaf_requests":1,
                        "actual_selected_value_requests":int(value_reads),"actual_selected_value_pointer":physical_ptr})
                req(all(x[1].decode() not in live for x in miss),"different actual selected physical searched miss")
        tests.append({"test":test,"test_label":label,"physical_database":physical,"stdout_bytes":len(stdout),"stdout_sha256":sha(stdout),
            "stderr_bytes":len(stderr),"stderr_sha256":sha(stderr),"actual_found_count":len(found),"actual_missing_count":len(missing),
            "actual_invalid_witness_refusals":len(refused),"actual_one_unit_passed":True})
    result={"schema":"treedb-projected-get-append-provider-new-tests/v1","actual_tests":tests,"actual_selected_value_observations":observations,
        "actual_raw_selected_value_digests_match_retained_writer":True,"actual_leaf_lookup_does_not_read_user_value":True,
        "actual_one_selected_pointer_read_later":True,"actual_invalid_private_witness_no_value_request":True,
        "actual_neutral_six_slot_tombstone_and_inline_roles_tested":True,"stored_tombstone_on_frozen_public_user_root_claimed":False,
        "prior_provider_native_or_rust_application_reexecution":False,"expected_values_or_transcript_supplied_to_tests":False,"database_and_emitted_source_immutable":True}
    nd.write(proof/"ACTUAL-NEW-PROJECTED-GET-APPEND-PROVIDER-TESTS.json",(json.dumps(result,sort_keys=True,indent=2)+"\n").encode())
    return result
PRIOR_APPEND_REFUSAL=(61077271,"9f10232ea49b97762b9ee3b7005f6b725fc438cd0312132cfb97173cabb246ed",965,
    "aa3251734ad867cd59570559d0ca2e84bd49285ceb595ceaeab23bc854175013",225390060)
def retain_actual_prior_get_append_refusal(shared,ctx,archive):
    nd=ctx.nd;proof=ctx.proof;retained=proof/"RETAINED-ACTUAL-FIRST-GET-APPEND-SOURCE-REFUSAL"
    with shared.exact_known_archive(archive,PRIOR_APPEND_REFUSAL) as z:
        ix,rows=shared.archive_index(z,PRIOR_APPEND_REFUSAL)
        req(sum(r["bytes"] for r in rows.values())==PRIOR_APPEND_REFUSAL[4],"different exact measured previous actual GetAppend expanded roster")
        stop=shared.copy_member(nd,z,ix,rows,"STOP.json",retained/"STOP.json","42151197504ae7a19bc74ad4c488d81f5c092dda742d1da437f19158b994c835")
        req(len(stop)==214 and nd.object_json(stop)["translation_launched"] is True,"different exact measured previous actual compiler CLI refusal")
        for stage,exitcode in (("compiler-build",0),("translation",2)):
            data=shared.copy_member(nd,z,ix,rows,stage+".status.json",retained/(stage+".status.json"))
            req(nd.object_json(data)["exit"]==exitcode,"different exact measured previous compiler/CLI statuses")
            for suff in ("request.json","stdout","stderr"):
                name=stage+"."+suff;shared.copy_member(nd,z,ix,rows,name,retained/name)
        stderr=nd.raw(retained/"translation.stderr");req(len(stderr)==361 and sha(stderr)=="cfabf2d3061f4a463a892fad99d4d5ed39bf784a8e7acdabc29cf6db9eb9efb3"
            and b"missing actual checked nominal treedb.dev/engine/page.EntryRevision" in stderr and not nd.raw(retained/"translation.stdout"),
            "different measured exact original GetAppend source missing nominal diagnostic")
        binary=shared.copy_member(nd,z,ix,rows,"go2rust",retained/"compiler-elf","046248ed9215ffc83cabc7a308405ca7bec4985a7563e47c05bf010f4f24f920")
        req(len(binary)==51591634 and binary.startswith(b"\x7fELF"),"different exact prior compiled but refused historical executable");(retained/"compiler-elf").chmod(0o400)
        meta=shared.copy_member(nd,z,ix,rows,"ACTUAL-NEW-EXPLICIT-PROJECTED-GET-APPEND-INPUTS.json",retained/"INPUTS.json","e9eccb1ab3d246fedcd0e6a4dc593e76d14b7ecb63fb891355c6af085a920c75")
        req(len(meta)==4332 and meta==nd.raw(proof/"ACTUAL-NEW-EXPLICIT-PROJECTED-GET-APPEND-INPUTS.json"),"different measured previous actual authored GetAppend input receipt")
        previous=nd.object_json(meta)["actual_current_get_append_inputs"]
        req(len(previous)==13,"different measured previous actual authored GetAppend input roster")
        for name,pin in previous.items():
            data=shared.member(z,ix,rows,"ACTUAL-NEW-EXPLICIT-PROJECTION-INPUTS/"+name)
            req(shared.pin(data)==pin and nd.raw(ctx.stage/name)==data,"different actual previous current authored input bytes")
        req(not any(n.startswith("generated-projected-methods-get-append/") for n in ix),"different measured actual no-emission refusal")
        nd.emit_json(retained/"ACTUAL-RAW-PINS.json",rows)
    nd.readonly(retained);before=nd.census(retained);old=ctx.immutable_prior
    def immutable():
        old();req(nd.census(retained)==before,"different immutable prior measured GetAppend refusal custody")
    ctx.immutable_prior=immutable;immutable();ctx.check_source()

def qualify_source(a,shared,runtime):
    ctx=shared.prepare_retained_observer_inputs(a);nd=ctx.nd;proof=ctx.proof
    shared.PHASE="retain_previous_actual_original_get_source_runtime_and_protected_source_only"
    prior,prior_census,previous=retain_qualified_actual_get(a,shared,runtime,ctx)
    current,current_census=retain_protected_current_get_source(a,shared,runtime,ctx,prior,prior_census,previous)
    retain_neutral_get_append_actual(shared,ctx,a.neutral_get_append_artifact)
    shared.PHASE="actual_new_explicit_get_append_input_chain_without_old_author_or_native"
    pins_raw=nd.raw(ctx.repo/(FIXTURE+"projection-source-pins.json"),1590,SOURCE_PINS_SHA);pins=nd.object_json(pins_raw)
    assets={m:(FIXTURE+name,{"bytes":size,"sha256":digest}) for m,(name,stage,size,digest) in APPEND_ASSETS.items()}
    outer=explicit_projected_get_append_inputs(shared,ctx,previous,pins,assets)
    shared.PHASE="retain_measured_previous_actual_get_append_nominal_refusal_without_execution"
    retain_actual_prior_get_append_refusal(shared,ctx,a.prior_get_append_refusal_artifact)
    compiler,compiler_pin=shared.build_fresh_integrated_compiler(ctx)
    output=proof/"generated-projected-methods-get-append"
    result=shared.run_fresh_integrated_translation(ctx,compiler,outer,output,"actual_new_original_projected_methods_get_append_translation")
    if result.returncode!=0:
        req(not os.path.lexists(output),"refused current actual projected GetAppend compiler must not emit partial source")
        raise ValueError("actual new projected GetAppend translation refused; exact raw status and stderr retained")
    req(not result.stderr and output.is_dir() and output.resolve(strict=True)==output and compiler_pin==nd.record(compiler)
        and nd.effective(proof,"go-env-after",ctx.go,ctx.root,ctx.env)==ctx.profile,"different actual new projected GetAppend source emission")
    shared.PHASE="validate_fresh_actual_projected_get_append_source_complete_ownership"
    census=nd.census(output);primary_raw=nd.raw(output/APPEND_PRIMARY);ledger_raw=nd.raw(output/APPEND_LEDGER)
    runtime.validate_actual_runnable_source(output,census,sha(primary_raw),sha(ledger_raw),True,True,append_hand_pins(),True)
    primary=nd.object_json(primary_raw);ledger=nd.object_json(ledger_raw)
    req(primary["request_sha256"]==sha(nd.raw(ctx.stage/"projected-get-append-observer-adapters.json"))
        and primary["projected_outer_request_sha256"]==sha(nd.raw(ctx.stage/"projected-get-append-has-methods-adapters.json"))
        and primary["projected_get_outer_request_sha256"]==sha(nd.raw(ctx.stage/"projected-get-append-get-methods-adapters.json"))
        and primary["projected_get_append_outer_request_sha256"]==sha(nd.raw(outer))
        and ledger["compiler_sha256"]==compiler_pin["sha256"] and shared.REGEN not in census,
        "different exact actual nested source request hashes or current compiler identity")
    append_id=pins["promote_lower_id"];stats=pins["stats_id"];lookup=pins["lookup_id"];pointer=pins["pointer_id"];plan=ledger["projected_get_append"]
    req(plan["original_generated_get_append_declaration"]==append_id and plan["original_generated_disabled_stats_declaration"]==stats
        and plan["explicit_six_result_lookup_hand_descriptor"]["declaration"]==lookup
        and plan["explicit_selected_pointer_hand_descriptor"]["declaration"]==pointer
        and ledger["projected_get_append_lookup_lower"]["source"]["id"]==lookup and ledger["projected_get_append_pointer_lower"]["source"]["id"]==pointer
        and primary.get("projected_get_nil_only_lower_hand_boundary") is None and "projected_get_lower" not in ledger,"different exact newly generated GetAppend/disabled stats and two separate current raw lower identities")
    old=nd.object_json(nd.raw(current/PRIOR_GET_LEDGER))
    stable=lambda row:(row["source"],row["stable_checked_contract"],row["stable_hand_state_access"])
    old_manual={r["source"]["id"]:r for r in old["manual_declarations"]};manual={r["source"]["id"]:r for r in ledger["manual_declarations"]}
    req(len(old_manual)==len(manual)==11 and set(manual)==set(old_manual)
        and all(stable(row)==stable(old_manual[ident]) for ident,row in manual.items()),"different exact retained eleven ordinary manual checked source/ABI identities")
    old_generated={r["source"]["id"]:r for r in old["generated_declarations"]};generated={r["source"]["id"]:r for r in ledger["generated_declarations"]}
    req(set(old_generated).issubset(generated) and set(generated)-set(old_generated)=={append_id,stats}
        and all(generated[ident]["source"]==row["source"] and generated[ident].get("stable_selected_generated_contract")==row.get("stable_selected_generated_contract")
            for ident,row in old_generated.items()) and generated[append_id]["source"]==old["projected_get_lower"]["source"],
        "different exact prior generated source identity roster plus two actual new generated methods/helper")
    req(ledger["prior_get_append_nil_only_lower_custody"]==old["projected_get_lower"]["actual_checked_projected_hand_descriptor"]
        and ledger["projected_lower"]["source"]==old["projected_lower"]["source"]
        and ledger["projected_lower"]["actual_checked_projected_hand_descriptor"]==old["projected_lower"]["actual_checked_projected_hand_descriptor"]
        and ledger["prior_manual_contract_custody_only"]==old["prior_manual_contract_custody_only"]
        and ledger["prior_get_manual_contract_custody_only"]==old["prior_get_manual_contract_custody_only"],
        "different exact prior Has lower, manual contract and promoted old GetAppend lower custody")
    old_assets={r["rust_path"]:r for r in old["user_owned_assets"]};current_assets={r["rust_path"]:r for r in ledger["user_owned_assets"]}
    changed={"src/hand_operations.rs","src/reader.rs"}
    req(len(old_assets)==len(current_assets)==10 and set(old_assets)==set(current_assets)
        and {path for path,row in current_assets.items() if row!=old_assets[path]}==changed,"different exact two intentional changed GetAppend raw hand assets")
    for module,(name,stage,size,digest) in APPEND_ASSETS.items():
        path="src/"+name
        req(census[path]=={"bytes":size,"sha256":digest} and nd.raw(output/path)==nd.raw(ctx.stage/stage),"different actual new raw hand source physical materialization")
    for path in set(current_assets)-changed:
        req(census[path]==current_census[path] and nd.raw(output/path)==nd.raw(current/path),"different exact unchanged previous hand/VLog/startup asset")
    for name in ("src/hand_operations.rs","src/reader.rs"):
        text=nd.raw(output/name);req(b"lookup_entry_bytes" not in text and b"EntryBytesLookup" not in text,"old collapsed raw byte lookup unexpectedly retained")
    req(all(b"_nil_only_projected(" not in nd.raw(output/name) for name in census if name.endswith(".rs")),"old private nil-only raw GetAppend adapter unexpectedly retained")
    old_sources={(row["package"],row["go_file"]):row["go_sha256"] for row in old["actual_source_files"]}
    sources={(row["package"],row["go_file"]):row["go_sha256"] for row in ledger["actual_source_files"]}
    req(sources==old_sources and ledger["actual_archive_pin_sha256"]==old["actual_archive_pin_sha256"]
        and ledger["actual_archive_native_input_sha256"]==old["actual_archive_native_input_sha256"]
        and ledger["stable_original_startup_adapter_contracts"]==old["stable_original_startup_adapter_contracts"]
        and ledger["cargo_manifest_sha256"]==old["cargo_manifest_sha256"] and ledger["cargo_lock_sha256"]==old["cargo_lock_sha256"],
        "different exact original archive/native/source/selected startup/Cargo custody")
    ctx.immutable_prior();ctx.check_source()
    nd.emit_json(proof/"GENERATED-PROJECTED-METHODS-GET-APPEND-PHYSICAL-CENSUS.json",census)
    nd.emit_json(proof/"RESULT.json",{"schema":"treedb-original-projected-methods-get-append-source-qualification/v1",
        "status":"PROJECTED_METHODS_GET_APPEND_SOURCE_EMITTED_NOT_EXECUTED","actual_generated_original_get_append":append_id,
        "actual_generated_original_disabled_stats":stats,"actual_six_result_lookup_hand":lookup,"actual_selected_pointer_hand":pointer,
        "actual_prior_generated_count":len(old_generated),"actual_current_generated_count":len(generated),
        "actual_retained_manual_count":11,"actual_separate_projected_lower_count":3,"actual_total_hand_logical_boundaries":14,
        "actual_deliberately_changed_hand_assets":sorted(changed),"actual_new_integrated_compiler":compiler_pin,
        "actual_generated_census":nd.record(proof/"GENERATED-PROJECTED-METHODS-GET-APPEND-PHYSICAL-CENSUS.json"),
        "actual_primary_receipt":nd.record(output/APPEND_PRIMARY),"actual_ownership_ledger":nd.record(output/APPEND_LEDGER),
        "actual_prior_protected_get_primary_sha256":PROTECTED_GET_PRIMARY,"actual_prior_protected_get_ownership_sha256":PROTECTED_GET_LEDGER,
        "actual_prior_source_and_runtime_immutable":True,"actual_prior_neutral_get_append_proof_retained":True,"runnable_entrypoint":True,"rust_emitted":True,
        "source_startup_execution_authority":False,"original_unentered_startup_executed":False,"universal_original_startup_equivalence":False,
        "original_runtime_parity":False,"rust_runtime_executed":False,"native_reexecution":False,"prior_rust_reexecution":False,
        "host_go_list_reexecution":False,"manifest_author_reexecution":False})
    return ctx,output,census

def main():
    bootstrap=argparse.ArgumentParser(add_help=False);bootstrap.add_argument("mode",choices=("source","runtime"));bootstrap.add_argument("--repository",type=Path,required=True)
    initial,_=bootstrap.parse_known_args();repo=initial.repository.resolve(strict=True);tools=repo/"scripts/verify"
    shared=load_helper(tools/"qualify-treedb-original-observer-maintained.py",SOURCE_HELPER_SHA,"retained_original_source_only")
    runtime=load_helper(tools/"verify-treedb-original-projected-getappend-rust.py",RUNTIME_HELPER_SHA,"retained_runtime_get_append")
    parser=argparse.ArgumentParser(description=__doc__);parser.add_argument("mode",choices=("source","runtime"))
    if initial.mode=="source":
        shared.add_retained_observer_source_arguments(parser)
        for name in ("qualified-get-source-artifact","qualified-get-runtime-artifact","maintained-get-source-artifact","neutral-get-append-artifact","prior-get-append-refusal-artifact"):
            parser.add_argument("--"+name,type=Path,required=True)
    else:runtime.add_frozen_runtime_arguments(parser)
    a=parser.parse_args()
    try:
        if a.mode=="source":qualify_source(a,shared,runtime)
        else:
            ctx=runtime.prepare_frozen_runtime_inputs(a)
            runtime.authenticate_observer_only_runtime_inputs(ctx,True,True,append_hand_pins(),True)
            runtime.run_prepared_frozen_observer_runtime(ctx,provider_tests=qualify_projected_get_append_provider_tests)
    except (OSError,ValueError,TypeError,AttributeError,KeyError,RuntimeError,subprocess.TimeoutExpired,zipfile.BadZipFile) as e:
        m=shared if a.mode=="source" else runtime
        if m.PROOF is not None:
            (m.PROOF/"STOP.json").write_text(json.dumps({"phase":m.PHASE,"reason":str(e),"translation_launched":getattr(m,"LAUNCHED",False)},indent=2)+"\n")
        print("STOP: "+str(e),file=sys.stderr);sys.exit(1)
if __name__=="__main__":main()
