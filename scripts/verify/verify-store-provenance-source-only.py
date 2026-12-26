#!/usr/bin/env python3
"""Current source-only ordinary Store terminal receiver/argument provenance qualification.
No Rust/Cargo/native run or prior workload; no physical Store claim.
"""
import argparse, hashlib, io, json, os, shutil, stat, subprocess, sys, tomllib, types, zipfile
from pathlib import Path

FIXTURE=Path("testdata/typed_ir/store_readunsafeappend_neutral")
HELPER=Path("scripts/verify/verify-neutral-owned-resource-lifecycle.py")
HELPER_SHA="e18915b375d7a9dc00cc88633880d46e59de0263811e1730f79a4a574c5f5139"
GO_PIN=(15434598,"d68b7abbc40d0844f673f6cf06ae3cded225c50437c6454fa37ef178d079fe65")
INPUT_PINS={
    "go.mod.txt":(43,"7e454ebd47eead8b556f4c3f7a8f2862a16abd9a9f4b4c41655b9625f2ffe84f"),
    "main.go.txt":(2464,"5bdfb4035c5360b2c027a7028b4e29e618d369b41ad62053bb7ad5dd5bcc25c8"),
}
HEAP_PROFILE="go1.26.3-linux-amd64-v1-heap"
HEAP_GO_FLAG="-gcflags=all=-d=variablemakethreshold=0"
HEAP_SOURCES={"runtime/slice.go":"90e3cf05f3c055780fe5b8b9b1cdda27dbc5a4956c49c152fd8935b0c96375e0","runtime/msize.go":"0164d15295726608812842b429e241f553a314985a7c6aa48cb1ad24346a52dd","runtime/malloc.go":"67e74184452cc6cb5bedee04fbbd6f395822e1cffbb4f91ad4a484796d7f021f","internal/runtime/gc/sizeclasses.go":"7626b00bbb416c25c5279b29aa73a072d74ace3444e58b178a6ff855a2deec2c","internal/runtime/gc/malloc.go":"889e4ee48345fd246b261a9352a0f8b9deb2c595ab59629c0ca70f7eaf06462c","cmd/compile/internal/ssagen/ssa.go":"d83c6e8be402c91de44bd628edf3246478d4dc67ac08a11593c034e39355adbe","cmd/compile/internal/base/flag.go":"796554ec94a3b6eae434ba0cacb4b5cf74c15b6323c593e71e4c818b44015c73"}
TEST_FILTER="^(TestTypedIRStoreReadUnsafeAppendOrdinaryActualSource|TestTypedIRStoreReadUnsafeAppendNilCallerOperandProvenance)$"
PHASE="initial";PROOF=None;NATIVE_STARTED=False

def req(ok,msg):
    if not ok:raise ValueError(msg)
def sha(raw):return hashlib.sha256(raw).hexdigest()
def checked_json(raw):
    def unique(pairs):
        out={}
        for k,v in pairs:
            req(k not in out,"duplicate JSON key in actual evidence")
            out[k]=v
        return out
    return json.loads(raw,object_pairs_hook=unique)

def load_helpers(repo):
    source=repo/HELPER
    req(source.resolve(strict=True)==source and stat.S_ISREG(source.lstat().st_mode)
        and sha(source.read_bytes())==HELPER_SHA,"different exact existing generic process/census helper source")
    nd=types.ModuleType("neutral_process_helpers_only");nd.__file__=str(source)
    exec(compile(source.read_bytes(),str(source),"exec"),nd.__dict__)
    return nd

def source_inputs(nd,repo,proof,work):
    fixture=repo/FIXTURE;req(fixture.resolve(strict=True)==fixture,"different exact fixture root")
    fixture_before=nd.census(fixture)
    req(fixture_before=={p:{"bytes":v[0],"sha256":v[1]} for p,v in INPUT_PINS.items()},
        "different complete exact ordinary Store source fixture roster")
    source=work/"neutral-go";source.mkdir();source_files={}
    for fp,pin in sorted(INPUT_PINS.items()):
        rel=fp.removesuffix(".txt");raw=nd.raw(fixture/fp,pin)
        nd.write(source/rel,raw);source_files[rel]=nd.pin(raw)
    req(nd.census(source)==source_files,"different exact native source copy")
    nd.emit(proof/"ACTUAL-NEUTRAL-SOURCE-CUSTODY.json",{"fixture":fixture_before,"source":source_files})
    nd.freeze(source)
    return fixture,fixture_before,source,source_files

def validate_emission(nd,source,source_files,census,emitted):
    raw_receipt=nd.raw(emitted.with_suffix(".receipt.json"));receipt=checked_json(raw_receipt)
    req(receipt["Schema"]=="typed-ir-ordinary-store-readunsafeappend-neutral-source-ir-emission/v1"
        and receipt["Status"]=="checked_actual_ordinary_store_tuple_error_append_source_ir_emitted_not_executed"
        and receipt["SourceFiles"]==source_files and receipt["PhysicalFiles"]==census
        and receipt["GeneratedWholeNeutral"] is True and receipt["RuntimeExecuted"] is False
        and receipt["OtherSliceNilRefused"] is True and receipt["NonliteralSliceRefused"] is True,
        "different actual checked ordinary Store source/IR/emitted physical receipt")
    tuple=receipt["Tuple"];method=tuple["Method"]
    req(tuple["Status"]=="checked_actual_evaluated_tuple_blank_assignment_ir_no_provider_authority"
        and tuple["SourceAuthority"] is False and tuple["BlankIndex"]==1
        and len(tuple["Slots"])==3 and tuple["Slots"][0]>0 and tuple["Slots"][1]==0 and tuple["Slots"][2]>0
        and len(method["Results"])==len(method["ResultTypes"])==len(method["Arguments"])==3
        and method["Results"][1]==tuple["BlankValue"] and len(set(method["Results"]))==3
        and method["Caller"]>0 and method["Target"]>0 and method["Caller"]!=method["Target"]
        and receipt["ErrorReturn"]>0 and receipt["SuccessReturn"]>0 and receipt["ErrorReturn"]!=receipt["SuccessReturn"]
        and receipt["Append"]["Block"]==receipt["SuccessReturn"],"different actual tuple/discarded bool/error/append IR identities")
    terminal=receipt["TerminalProof"];nil_caller=receipt["NilCaller"]
    req(terminal["Status"]=="checked_actual_terminal_byte_spread_ir_only_no_capacity_authority"
        and terminal["Caller"]==method["Caller"] and terminal["Lower"]==method["Target"]
        and terminal["Tuple"]==tuple and terminal["Append"]==receipt["Append"]
        and terminal["ErrorReturn"]==receipt["ErrorReturn"] and terminal["SuccessReturn"]==receipt["SuccessReturn"]
        and terminal["ConditionalNilDestination"] is True and terminal["SourceAuthority"] is False and terminal["CapacityAuthority"] is False
        and nil_caller["Status"]=="checked_actual_selected_literal_nil_byte_spread_caller_only_no_capacity_authority"
        and nil_caller["Target"]==method["Caller"] and nil_caller["Caller"]>0 and nil_caller["Caller"]!=nil_caller["Target"]
        and nil_caller["SourceAuthority"] is False and nil_caller["CapacityAuthority"] is False,
        "different actual complete shared terminal byte-spread source/IR and selected literal nil caller proof")
    heap=receipt["HeapProfile"];heap_raw=nd.raw(emitted/"go2rust-append-profile.json")
    req(heap==checked_json(heap_raw) and heap["profile"]==HEAP_PROFILE and heap["oracle_go_flag"]==HEAP_GO_FLAG
        and heap["go_source_sha256"]==HEAP_SOURCES and "go2rust-append-profile.json" in census
        and nd.pin(heap_raw)==census["go2rust-append-profile.json"],"different exact checked heap profile source and physical receipt")
    req("Cargo.toml" in census and "src/main.rs" in census and "go2rust-manifest.json" in census
        and all(nd.pin(nd.raw(emitted/n))==p for n,p in census.items()),"different complete actual ordinary compiler output")
    return receipt,raw_receipt

def main():
    global PHASE,PROOF,NATIVE_STARTED
    p=argparse.ArgumentParser();p.add_argument("--repository",type=Path,required=True);p.add_argument("--evidence",type=Path,required=True)
    a=p.parse_args();repo=a.repository.resolve(strict=True);proof=a.evidence
    req(sys.platform=="linux" and os.uname().machine=="x86_64" and proof.is_absolute()
        and proof.parent.resolve(strict=True)==proof.parent and not os.path.lexists(proof),"different exact fresh neutral qualification host")
    proof.mkdir();PROOF=proof;work=proof.with_name(proof.name+"-work");work.mkdir()
    nd=load_helpers(repo)
    PHASE="authenticate_exact_current_ordinary_neutral_source"
    fixture,fixture_before,source,source_census=source_inputs(nd,repo,proof,work)
    go=Path(shutil.which("go") or "").resolve(strict=True);nd.raw(go,GO_PIN)
    home=work/"home";tmp=work/"tmp";gcache=work/"go-cache";gopath=work/"go-path";modcache=work/"go-modcache"
    for path in (home,tmp,gcache,gopath,modcache):path.mkdir()
    go_env={"PATH":str(go.parent)+":/usr/bin:/bin","HOME":str(home),"TMPDIR":str(tmp),
        "GOPATH":str(gopath),"GOMODCACHE":str(modcache),"GOCACHE":str(gcache),
        "GOTOOLCHAIN":"local","GOENV":"off","GOWORK":"off","GOFLAGS":"","GOOS":"linux","GOARCH":"amd64",
        "GOAMD64":"v1","CGO_ENABLED":"0","GOMAXPROCS":"2","GOTELEMETRY":"off","GOEXPERIMENT":"",
        "GODEBUG":"","GOFIPS140":"off","GOCACHEPROG":"","GOPROXY":"off","GONOPROXY":"none","GOSUMDB":"off","GOVCS":"*:off",
        "LC_ALL":"C","TZ":"UTC"}
    nd.run(proof,"go-telemetry-off",[go,"telemetry","off"],repo,go_env)
    keys=sorted(k for k in go_env if (k.startswith("GO") and k!="GOMAXPROCS") or k=="CGO_ENABLED")+["GOVERSION","GOROOT"]
    observed=checked_json(nd.run(proof,"go-effective-env",[go,"env","-json",*keys],repo,go_env)[0])
    req(all(observed[k]==("go1.26.3" if k=="GOVERSION" else str(go.parent.parent) if k=="GOROOT"
        else "" if k=="GOENV" else go_env[k]) for k in keys),"different exact current Go profile")
    req(all(sha(nd.raw(go.parent.parent/"src"/rel))==pin for rel,pin in HEAP_SOURCES.items()),"different actual SDK heap source pins")
    PHASE="actual_current_ordinary_compiler_test_emits_checked_store_append"
    emitted=proof/"actual-generated-neutral-crate"
    test_stdout,test_stderr=nd.run(proof,"actual-compiler-ordinary-emission",[go,"test","-buildvcs=false","-count=1","-v","./internal/compiler",
        "-run",TEST_FILTER],repo,dict(go_env,RG_STORE_READUNSAFEAPPEND_OUT=str(emitted)),timeout=900)
    for name in ("TestTypedIRStoreReadUnsafeAppendOrdinaryActualSource","TestTypedIRStoreReadUnsafeAppendNilCallerOperandProvenance",
        "TestTypedIRStoreReadUnsafeAppendNilCallerOperandProvenance/receiver",
        "TestTypedIRStoreReadUnsafeAppendNilCallerOperandProvenance/forwarded",
        "TestTypedIRStoreReadUnsafeAppendNilCallerOperandProvenance/same_receiver_load_moved_across_reaching_write",
        "TestTypedIRStoreReadUnsafeAppendNilCallerOperandProvenance/same_type_receiver_parameter_ordinal",
        "TestTypedIRStoreReadUnsafeAppendNilCallerOperandProvenance/same_type_forwarded_parameter_ordinal",
        "TestTypedIRStoreReadUnsafeAppendNilCallerOperandProvenance/separate_method_receiver_ordinal"):
        req(("--- PASS: "+name).encode() in test_stdout,"missing actual focused source test PASS "+name)
    req(test_stderr==b"","unexpected actual current ordinary source test stderr")
    req(emitted.is_dir() and emitted.resolve(strict=True)==emitted and nd.census(fixture)==fixture_before
        and nd.census(source)==source_census,"different actual emitted neutral output/source custody")
    census=nd.census(emitted);receipt,raw_receipt=validate_emission(nd,source,source_census,census,emitted)
    nd.emit(proof/"ACTUAL-GENERATED-NEUTRAL-PHYSICAL-CENSUS.json",census);nd.freeze(emitted)
    req(census.get("src/go/main.rs")=={"bytes":27397,"sha256":"feaee5fbcc44c640bf5ed34adcdec7076cf4eecc3077af2ba4109afa14892d45"},
        "different actual current physical generated original main from retained measured pin")
    req(nd.census(emitted)==census and nd.census(source)==source_census and nd.census(fixture)==fixture_before,
        "different source-only current physical compilation")
    nd.emit(proof/"RESULT.json",{"schema":"typed-ir-ordinary-store-append-provenance-source-only/v1","status":"PASS",
        "actual_positive_source_ir_emitted":True,"actual_adverse_receiver_and_argument_substitution_tests":True,
        "actual_adverse_identical_receiver_load_moved_across_write_test":True,
        "ordinary_source_assertions_profile_independent":True,
        "actual_adverse_same_type_parameter_ordinal_and_separate_receiver_tests":True,
        "actual_current_emitted_census":census,"actual_positive_receipt":nd.pin(raw_receipt),
        "retained_independent_prior_main_member_matched":True,"complete_prior_physical_census_comparison":False,
        "previous_native_and_rust_qualification_reference":"#1168 original head 4691f6c887f13b813ed512b05fc2b7d247a1f69d",
        "new_runtime_execution":False,"new_native_execution":False,"new_rust_build":False,
        "prior_native_or_rust_reexecution":False})

if __name__=="__main__":
    try:main()
    except (OSError,ValueError,KeyError,TypeError,IndexError,AttributeError,RuntimeError,subprocess.TimeoutExpired) as e:
        if PROOF is not None:
            (PROOF/"STOP.json").write_text(json.dumps({"phase":PHASE,"reason":str(e),"new_native_stage_started":False,
                "prior_native_or_rust_reexecution":False},indent=2)+"\n")
        print("STOP: "+str(e),file=sys.stderr);sys.exit(1)
