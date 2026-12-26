#!/usr/bin/env python3
"""Fresh Rust-only canonical Join teardown correction against previously observed native output.
No native run or historical artifact acquisition. Actual complete process exits and fresh bounded Weak-owner test required.
"""
import argparse, hashlib, io, json, os, shutil, stat, subprocess, sys, tomllib, types, zipfile
from pathlib import Path

FIXTURE=Path("testdata/typed_ir/errors_join_deep_neutral")
HELPER=Path("scripts/verify/verify-neutral-owned-resource-lifecycle.py")
HELPER_SHA="e18915b375d7a9dc00cc88633880d46e59de0263811e1730f79a4a574c5f5139"
GO_PIN=(15434598,"d68b7abbc40d0844f673f6cf06ae3cded225c50437c6454fa37ef178d079fe65")
RUST_PIN=(656984,"bd1875234c27f9f0c9f9c700ade69f7e83d25e368f38407d32b4b0e2cbc2426d")
CARGO_PIN=(40754960,"6bbe4f5601b419b69ec2001b5e64c997770f620e1493ad7007b78e505457796f")
INPUT_PINS={
    "go.mod.txt":(45,"6189490657dae0a2e021f181c0550be11ed58cdd8ec26aa4ed3710872813c610"),
    "main.go.txt":(1751,"e873647d3e5a3b8b57a9712b1315afa39cbe2f6d3b22a0fd0254f72dfdf517bd"),
}
TEST_FILTER="^TestTypedIRErrorsJoinDeepOrdinaryActualSource$"
OBSERVED_NATIVE_STDERR=(124,"19883393f7a712b75c7e5528817f13d35e87dd27b6d81190fcfda9248849929b")
UNIT="go_interface_std::tests::native_join_last_owner_deep_reclamation_preserves_shared_unwrap"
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
        "different complete exact ordinary errors.Join source fixture roster")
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
    req(receipt["Schema"]=="typed-ir-ordinary-errors-join-deep-source-ir-emission/v1"
        and receipt["Status"]=="checked_actual_ordinary_deep_errors_join_source_graph_ir_emitted_not_executed"
        and receipt["SourceFiles"]==source_files and receipt["PhysicalFiles"]==census
        and receipt["ActualCanonicalStockJoin"] is True and receipt["RuntimeExecuted"] is False
        and receipt["Counts"]=={"Join":2,"Is":5},
        "different actual deep ordinary canonical errors.Join source/IR/physical receipt")
    sites=receipt["Sites"];req(len(sites)==7 and len({(x["Frame"],x["Block"],x["Instruction"]) for x in sites})==7,
        "different actual canonical deep stock operation roster")
    counts={}
    for row in sites:
        kind=row["Kind"];counts[kind]=counts.get(kind,0)+1
        req(row["ExplicitSpread"] is False and row["Frame"]>0 and row["Block"]>0 and row["Instruction"]>=0 and row["Symbol"]>0
            and row["Span"]["File"]>0 and row["Span"]["End"]>row["Span"]["Start"]
            and row["ErrorMethod"]>0 and row["UnwrapManyMethod"]>0
            and len(row["Arguments"])==(2 if kind=="Is" else 1) and len(row["Results"])==1,
            "different actual deep stock operation ABI or source span")
    req(counts==receipt["Counts"],"different exact final deep stock operation counts")
    req("Cargo.toml" in census and "src/main.rs" in census and "go2rust-manifest.json" in census
        and all(nd.pin(nd.raw(emitted/n))==p for n,p in census.items()),"different complete actual ordinary compiler output")
    rust={name:nd.raw(emitted/name) for name in census if name.endswith(".rs")}
    req(sum(raw.count(b"crate::go_interface_std::join_errors(") for raw in rust.values())==2
        and sum(b"pub fn join_errors(" in raw for raw in rust.values())==1
        and sum(sha(raw)=="a26e0b84215238163579255bf56a5d6b3bbe2d2b331b3c374f0a90080c52e092" for raw in rust.values())==1,
        "actual emitted two canonical Join callers and exact updated iterative runtime bytes")
    return receipt,raw_receipt

def validate_neutral_transcript(stdout,stderr):
    req(stdout==b"","unexpected actual deep errors.Join stdout")
    wanted=[b"depth 16384 4 true true false true",b"released true true true",
        b"before 0 true",b"render 9 true 1 true",b"late true 2 true",b"short true 2"]
    req(stderr==b"\n".join(wanted)+b"\n","different actual finite deep traversal, late child sampling or short circuit observation")
    return {"rows":[x.decode("ascii") for x in wanted],"deep_finite_join_depth":16384,
            "actual_held_owners_released_top_down":True,"late_sibling_error_and_is_callback_observed":True,
            "canonical_join_only":True,"custom_multi_unwrap_admitted":False,
            "general_recursive_destruction_parity_claim":False,"cycle_parity_claim":False}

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
    PHASE="actual_current_ordinary_compiler_test_emits_deep_errors_join"
    emitted=proof/"actual-generated-neutral-crate"
    nd.run(proof,"actual-compiler-ordinary-emission",[go,"test","-buildvcs=false","-count=1","-v","./internal/compiler",
        "-run",TEST_FILTER],repo,dict(go_env,RG_ERRORS_JOIN_DEEP_OUT=str(emitted)),timeout=900)
    req(emitted.is_dir() and emitted.resolve(strict=True)==emitted and nd.census(fixture)==fixture_before
        and nd.census(source)==source_census,"different actual emitted neutral output/source custody")
    census=nd.census(emitted);receipt,raw_receipt=validate_emission(nd,source,source_census,census,emitted)
    nd.emit(proof/"ACTUAL-GENERATED-NEUTRAL-PHYSICAL-CENSUS.json",census);nd.freeze(emitted)
    PHASE="actual_go_free_ordinary_generated_debug_release_build"
    rustup=Path(shutil.which("rustup") or "").resolve(strict=True)
    base={"PATH":"/usr/bin:/bin","HOME":os.environ["HOME"],"RUSTUP_TOOLCHAIN":"1.93.1"}
    rust=Path(nd.run(proof,"rustc-path",[rustup,"which","rustc"],work,base)[0].decode().strip()).resolve(strict=True)
    cargo=Path(nd.run(proof,"cargo-path",[rustup,"which","cargo"],work,base)[0].decode().strip()).resolve(strict=True)
    nd.raw(rust,RUST_PIN);nd.raw(cargo,CARGO_PIN)
    tools=work/"rust-tools";tools.mkdir();empty=work/"empty-path";empty.mkdir();cargo_home=work/"cargo-home";cargo_home.mkdir()
    target=work/"cargo-target";target.mkdir()
    for n in ("cargo","rustc","rustdoc","cc","gcc","ar","as","ld"):
        actual=rust.parent/n if n in ("cargo","rustc","rustdoc") else Path(shutil.which(n) or "").resolve(strict=True)
        req(actual.is_file() and os.access(actual,os.X_OK),"missing actual Rust build tool "+n)
        (tools/n).symlink_to(actual)
    env={"PATH":str(tools),"HOME":str(home),"TMPDIR":str(tmp),"CARGO_HOME":str(cargo_home),"RUSTC":str(rust),
        "CARGO_TARGET_DIR":str(target),"CARGO_NET_OFFLINE":"true","RUSTUP_TOOLCHAIN":"1.93.1","LC_ALL":"C","TZ":"UTC"}
    req(not shutil.which("go",path=env["PATH"]),"Go in actual Rust build path")
    nd.run(proof,"rustc-version",[rust,"--version","--verbose"],work,env)
    nd.run(proof,"cargo-version",[cargo,"--version","--verbose"],work,env)
    # Retain immutable exact compiler output. Cargo may need to create a
    # lockfile when no lockfile is part of the ordinary emitted files.
    crate=work/"actual-ordinary-crate-build";crate.mkdir()
    for rel,pin in sorted(census.items()):
        raw=nd.raw(emitted/rel);req(nd.pin(raw)==pin,"different exact ordinary emitted physical file")
        nd.write(crate/rel,raw)
    req(nd.census(crate)==census,"different exact fresh ordinary build crate")
    manifest=tomllib.loads(nd.raw(crate/"Cargo.toml").decode("utf-8"))
    package_name=manifest["package"]["name"]
    req(isinstance(package_name,str) and package_name and all(c in "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_-" for c in package_name)
        and not manifest.get("dependencies") and not manifest.get("dev-dependencies") and not manifest.get("build-dependencies")
        and "workspace" not in manifest and "target" not in manifest,
        "different bounded ordinary standalone no-external-dependency Cargo manifest")
    if "Cargo.lock" not in census:
        nd.run(proof,"cargo-generate-lockfile",[cargo,"generate-lockfile","--offline"],crate,env)
    lock=tomllib.loads(nd.raw(crate/"Cargo.lock").decode("utf-8"))
    req(len(lock["package"])==1 and lock["package"][0]["name"]==package_name
        and not lock["package"][0].get("dependencies"),"different no-external-dependency Cargo lock")
    build_before=nd.census(crate)
    req(set(build_before)==set(census)|{"Cargo.lock"} and all(build_before[p]==row for p,row in census.items()),
        "different ordinary immutable physical build source plus optional Cargo lock")
    nd.write(proof/"ACTUAL-ORDINARY-CARGO.lock",nd.raw(crate/"Cargo.lock"))
    meta=checked_json(nd.run(proof,"cargo-metadata",[cargo,"metadata","--offline","--locked","--format-version","1"],crate,env)[0])
    req(len(meta["packages"])==1 and meta["packages"][0]["name"]==package_name
        and meta["packages"][0]["manifest_path"]==str(crate/"Cargo.toml")
        and len(meta["packages"][0]["targets"])==1 and meta["packages"][0]["targets"][0]["kind"]==["bin"]
        and meta["packages"][0]["targets"][0]["src_path"]==str(crate/"src/main.rs"),
        "different actual ordinary single-target offline metadata closure")
    BIN=meta["packages"][0]["targets"][0]["name"]
    req(isinstance(BIN,str) and BIN and all(c in "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_-" for c in BIN),
        "different actual safe ordinary emitted bin target")
    linked={str(crate/p) for p in census if p.endswith(".rs")}
    nd.freeze(crate)
    profiles=[];built=[]
    for mode in ("debug","release"):
        flags=["--release"] if mode=="release" else []
        events_raw,_=nd.run(proof,mode+"-build",[cargo,"build","--bin",BIN,"--offline","--locked",
            "--message-format=json-render-diagnostics",*flags],crate,env,timeout=600)
        events=[checked_json(line) for line in events_raw.splitlines()]
        exe=target/mode/BIN
        arts=[e for e in events if e.get("reason")=="compiler-artifact" and e.get("manifest_path")==str(crate/"Cargo.toml")]
        req(len(arts)==1 and arts[0]["target"]["name"]==BIN and arts[0]["executable"]==str(exe) and arts[0]["fresh"] is False,
            "different actual fresh current neutral compiler executable")
        dep=target/mode/(BIN+".d");dep_raw=nd.raw(dep)
        rules=[line for line in dep_raw.decode().splitlines() if line.startswith(str(exe)+": ")]
        req(len(rules)==1 and set(rules[0].split(": ",1)[1].split())==linked,
            "different actual linked physical generated/runtime/hand source prerequisite roster")
        nd.write(proof/(mode+"-generated-executable.d"),dep_raw)
        binary=nd.raw(exe);req(binary.startswith(b"\x7fELF"),"different actual current ELF")
        binary_pin=nd.pin(binary);nd.write(proof/(mode+"-generated-elf"),binary)
        detached=work/(mode+"-detached");detached.mkdir();rbin=detached/BIN;nd.write(rbin,binary);rbin.chmod(0o500)
        built.append((mode,exe,binary_pin,dep_raw,detached,rbin))
    req(len(built)==2 and nd.census(emitted)==census and nd.raw(emitted.with_suffix(".receipt.json"))==raw_receipt and nd.census(crate)==build_before and nd.census(fixture)==fixture_before
        and nd.census(source)==source_census,"different exact fresh native prerequisites after both Rust builds")
    # The exact deep native ran once on the preceding candidate. Only
    # its separately observed raw size/hash are rejoined here; do not
    # access the historical artifact, build Go application, or run it.
    nd.emit(proof/"RETAINED-OBSERVED-NATIVE-PIN.json",{"previous_head":"9d4cfec44090bd930468821fd796aa552e2b0cef",
        "previous_run":51919102337,"observed_native_stdout_bytes":0,
        "observed_native_stderr":{"bytes":OBSERVED_NATIVE_STDERR[0],"sha256":OBSERVED_NATIVE_STDERR[1]},
        "previous_native_exit":0,"previous_debug_exit":-6,"previous_debug_logical_prefix_matches_native":True,
        "previous_native_run_consumed":True,"historical_artifact_access":False,"native_reexecution":False})
    PHASE="actual_go_free_deep_reclamation_corrected_debug_release_detached_runs"
    for mode,exe,binary_pin,dep_raw,detached,rbin in built:
        run_home=work/(mode+"-run-home");run_tmp=work/(mode+"-run-tmp");run_cwd=work/(mode+"-run-cwd")
        for q in (run_home,run_tmp,run_cwd):q.mkdir()
        run_env={"PATH":str(empty),"HOME":str(run_home),"TMPDIR":str(run_tmp),"LC_ALL":"C","TZ":"UTC"}
        req(not shutil.which("go",path=run_env["PATH"]) and not shutil.which("cargo",path=run_env["PATH"])
            and set(x.name for x in detached.iterdir())=={BIN},"different detached actual neutral Rust input")
        try:
            stdout,stderr=nd.run(proof,mode+"-generated-run",[rbin],run_cwd,run_env)
        finally:
            req(nd.pin(nd.raw(rbin))==binary_pin and nd.pin(nd.raw(exe))==binary_pin
                and nd.census(emitted)==census and nd.raw(emitted.with_suffix(".receipt.json"))==raw_receipt and nd.census(crate)==build_before and nd.census(fixture)==fixture_before and nd.census(source)==source_census,
                "different actual immutable source/fixture/executable after neutral Rust execution")
        observed=validate_neutral_transcript(stdout,stderr)
        req(stdout==b"" and (len(stderr),sha(stderr))==OBSERVED_NATIVE_STDERR,"actual complete corrected deep Rust stdout/stderr differs from observed independent native pin")
        profiles.append({"mode":mode,"actual_linked_rust_source_count":len(linked),"binary":binary_pin,
            "dep_info":nd.pin(dep_raw),"stdout":nd.pin(stdout),"stderr":nd.pin(stderr),"observed":observed,
            "actual_checked_ordinary_deep_errors_join_observations":True})
    # New Rust-only direct reclamation control: no older Rust unit is
    # executed. Each actual generated test harness links the exact same
    # ordinary crate and runs the one new focused test while detached.
    PHASE="actual_new_focused_native_join_weak_owner_reclamation_unit"
    units=[]
    for mode in ("debug","release"):
        flags=["--release"] if mode=="release" else []
        events_raw,_=nd.run(proof,mode+"-reclamation-unit-build",[cargo,"test","--bin",BIN,"--no-run","--offline","--locked",
            "--message-format=json-render-diagnostics",*flags],crate,env,timeout=600)
        events=[checked_json(line) for line in events_raw.splitlines()]
        arts=[e for e in events if e.get("reason")=="compiler-artifact" and e.get("manifest_path")==str(crate/"Cargo.toml")
            and e.get("profile",{}).get("test") is True and e.get("target",{}).get("name")==BIN and e.get("executable")]
        req(len(arts)==1 and arts[0]["fresh"] is False,"different actual fresh current Rust reclamation test harness")
        exe=Path(arts[0]["executable"])
        req(exe.is_absolute() and exe.parent==target/mode/"deps" and exe.resolve(strict=True)==exe,
            "different exact actual linked reclamation unit executable")
        dep_raw=nd.raw(exe.with_suffix(".d"))
        rules=[line for line in dep_raw.decode().splitlines() if line.startswith(str(exe)+": ")]
        req(len(rules)==1,"missing unique actual reclamation executable dependency rule")
        actual=set()
        for raw_path in rules[0].split(": ",1)[1].split():
            path=Path(raw_path)
            if not path.is_absolute():path=crate/path
            req(path.resolve(strict=True)==path and str(path) in linked,
                "different exact physical reclamation source prerequisite")
            actual.add(str(path))
        req(actual==linked,"different actual complete reclamation test Rust prerequisite roster")
        nd.write(proof/(mode+"-reclamation-unit.d"),dep_raw)
        binary=nd.raw(exe);req(binary.startswith(b"\x7fELF"),"different exact actual reclamation unit ELF")
        binary_pin=nd.pin(binary);nd.write(proof/(mode+"-reclamation-unit-elf"),binary)
        detached=work/(mode+"-unit-detached");detached.mkdir();rbin=detached/exe.name;nd.write(rbin,binary);rbin.chmod(0o500)
        unit_home=work/(mode+"-unit-home");unit_tmp=work/(mode+"-unit-tmp");unit_cwd=work/(mode+"-unit-cwd")
        for q in (unit_home,unit_tmp,unit_cwd):q.mkdir()
        run_env={"PATH":str(empty),"HOME":str(unit_home),"TMPDIR":str(unit_tmp),"LC_ALL":"C","TZ":"UTC"}
        req(not shutil.which("go",path=run_env["PATH"]) and not shutil.which("cargo",path=run_env["PATH"]),
            "unexpected Go/Cargo path in detached reclamation unit")
        try:
            out,err=nd.run(proof,mode+"-reclamation-unit-run",[rbin,"--exact",UNIT],unit_cwd,run_env,timeout=180)
        finally:
            req(nd.pin(nd.raw(rbin))==binary_pin and nd.pin(nd.raw(exe))==binary_pin and
                nd.census(emitted)==census and nd.census(crate)==build_before and nd.census(fixture)==fixture_before and nd.census(source)==source_census,
                "different immutable current reclamation test executable/source")
        req(err==b"" and b"running 1 test" in out and ("test "+UNIT+" ... ok").encode() in out
            and b"test result: ok. 1 passed; 0 failed;" in out,
            "new exact Weak owner reclamation unit failed or extra old tests executed")
        units.append({"mode":mode,"unit":UNIT,"binary":binary_pin,"dep_info":nd.pin(dep_raw),"stdout":nd.pin(out),"stderr":nd.pin(err),
            "actual_unaliased_16384_payloads_reclaimed":True,"actual_weak_probes_all_dead":True,
            "actual_unwrap_alias_survives_parent_drop_and_mutation":True,"actual_queue_drained":True})
    nd.emit(proof/"RESULT.json",{"schema":"typed-ir-ordinary-errors-join-deep-reclamation-rust-only/v1","status":"PASS",
        "ordinary_generated_original_main":True,"manual_hand_adapter":False,"custom_multi_unwrap_admitted":False,
        "general_recursive_destruction_parity_claim":False,"prior_ordinary_19_row_runtime_reexecuted":False,"prior_deep_native_reexecuted":False,
        "universal_equivalence":False,"actual_component_receipt":nd.pin(raw_receipt),"actual_component_census":census,
        "actual_native_new_run_count":0,"observed_prior_native_stderr":{"bytes":OBSERVED_NATIVE_STDERR[0],"sha256":OBSERVED_NATIVE_STDERR[1]},
        "actual_current_rust_complete_process_exits":True,"previous_failed_debug_reexecuted":False,"actual_new_focused_reclamation_units":units,"prior_native_or_rust_reexecution":False,"expected_transcript_input":False,"profiles":profiles})

if __name__=="__main__":
    try:main()
    except (OSError,ValueError,KeyError,TypeError,IndexError,AttributeError,RuntimeError,subprocess.TimeoutExpired,zipfile.BadZipFile) as e:
        if PROOF is not None:
            (PROOF/"STOP.json").write_text(json.dumps({"phase":PHASE,"reason":str(e),"new_native_stage_started":NATIVE_STARTED,
                "prior_native_or_rust_reexecution":False},indent=2)+"\n")
        print("STOP: "+str(e),file=sys.stderr);sys.exit(1)
