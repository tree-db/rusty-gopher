#!/usr/bin/env python3
"""Fresh canonical errors.Join checked spread source-owner qualification.
Distinct authored initializer/named/range-assignment spread source-owner control. No prior Join runtime workload.
"""
import argparse, hashlib, io, json, os, shutil, stat, subprocess, sys, tomllib, types, zipfile
from pathlib import Path

FIXTURE=Path("testdata/typed_ir/errors_join_spread_owners")
HELPER=Path("scripts/verify/verify-neutral-owned-resource-lifecycle.py")
HELPER_SHA="e18915b375d7a9dc00cc88633880d46e59de0263811e1730f79a4a574c5f5139"
GO_PIN=(15434598,"d68b7abbc40d0844f673f6cf06ae3cded225c50437c6454fa37ef178d079fe65")
RUST_PIN=(656984,"bd1875234c27f9f0c9f9c700ade69f7e83d25e368f38407d32b4b0e2cbc2426d")
CARGO_PIN=(40754960,"6bbe4f5601b419b69ec2001b5e64c997770f620e1493ad7007b78e505457796f")
INPUT_PINS={
    "go.mod.txt":(42,"c3fa6cbb8d7815c526ecc75a735e145ef3cfa023bad97665498a0d4dacfe5682"),
    "main.go.txt":(789,"ecd8a921f03a30c1e4f94d904c8b46564a0a0d42f0a7997d699f17b638ae94c4"),
}
TEST_FILTER="^TestTypedIRErrorsJoinSpreadOwnersActualSource$"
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
    req(receipt["Schema"]=="typed-ir-ordinary-errors-join-spread-owners-source-ir-emission/v1"
        and receipt["Status"]=="checked_actual_ordinary_errors_join_spread_owners_source_graph_ir_emitted_not_executed"
        and receipt["SourceFiles"]==source_files and receipt["PhysicalFiles"]==census
        and receipt["ActualCanonicalStockJoin"] is True and receipt["RuntimeExecuted"] is False
        and receipt["Counts"]=={"Join":4,"Is":1}
        and receipt["OwnerRoles"]=={"package_initializer":1,"ordinary_named_slice":1,"ordinary_canonical_nil":1,"range_assignment_callback":1},
        "different actual checked canonical Join spread-owner source/IR/receipt")
    sites=receipt["Sites"];req(len(sites)==5 and len({(x["Frame"],x["Block"],x["Instruction"]) for x in sites})==5,
        "different actual canonical spread owner site roster")
    counts={}
    for row in sites:
        kind=row["Kind"];counts[kind]=counts.get(kind,0)+1
        req(row["ExplicitSpread"] is (kind=="Join") and row["Frame"]>0 and row["Block"]>0
            and row["Instruction"]>=0 and row["Symbol"]>0 and row["Span"]["File"]>0
            and row["Span"]["End"]>row["Span"]["Start"] and row["ErrorMethod"]>0 and row["UnwrapManyMethod"]>0
            and len(row["Arguments"])==(2 if kind=="Is" else 1) and len(row["Results"])==1,
            "different actual source-owner canonical stock ABI or source span")
    req(counts==receipt["Counts"],"different exact source-owner stock operation counts")
    req("Cargo.toml" in census and "src/main.rs" in census and "go2rust-manifest.json" in census
        and all(nd.pin(nd.raw(emitted/n))==p for n,p in census.items()),"different complete actual ordinary compiler output")
    rust={name:nd.raw(emitted/name) for name in census if name.endswith(".rs")}
    req(sum(raw.count(b"crate::go_interface_std::join_errors(") for raw in rust.values())==4
        and sum(b"pub fn join_errors(" in raw for raw in rust.values())==1
        and sum(sha(raw)=="a26e0b84215238163579255bf56a5d6b3bbe2d2b331b3c374f0a90080c52e092" for raw in rust.values())==1,
        "actual emitted canonical Join source-owner callers and exact iterative ordinary runtime")
    return receipt,raw_receipt

def validate_neutral_transcript(stdout,stderr):
    req(stdout==b"","unexpected actual Join spread owners stdout")
    wanted=[b"init init",b"named named true",b"nilspread true",b"range payload true 1"]
    req(stderr==b"\n".join(wanted)+b"\n","different actual package initializer/named slice/range assignment target source observations")
    return {"rows":[x.decode("ascii") for x in wanted],"actual_package_initializer_spread":True,
            "actual_named_assignable_spread":True,"actual_canonical_nil_spread":True,"actual_range_assignment_target_spread_once":True,
            "canonical_join_only":True,"custom_multi_unwrap_admitted":False,
            "prior_ordinary_19_row_runtime_reexecuted":False,"prior_deep_runtime_reexecuted":False}

def run_new_neutral_native_reference(nd,proof,go,source,go_env,source_census):
    """Only after current genuine compiler output; exactly one new native run."""
    global NATIVE_STARTED
    req(nd.census(source)==source_census,"different actual neutral Go fixture before native build")
    binary=proof/"neutral-native"
    nd.run(proof,"native-build",[go,"build","-p=2","-trimpath","-buildvcs=false","-mod=readonly",
        "-o",binary,"."],source,go_env,timeout=600)
    native_raw=nd.raw(binary);req(native_raw.startswith(b"\x7fELF"),"different actual fresh native ELF")
    native_pin=nd.pin(native_raw)
    detached=proof/"neutral-native-detached";detached.mkdir()
    native=detached/binary.name;nd.write(native,nd.raw(binary));native.chmod(0o500)
    home=proof/"neutral-native-home";tmp=proof/"neutral-native-tmp";cwd=proof/"neutral-native-cwd"
    for path in (home,tmp,cwd):path.mkdir()
    runtime_env={"PATH":"/usr/bin:/bin","HOME":str(home),"TMPDIR":str(tmp),"LC_ALL":"C","TZ":"UTC"}
    req(set(p.name for p in detached.iterdir())=={binary.name},"unexpected actual neutral native detached input")
    try:
        NATIVE_STARTED=True
        stdout,stderr=nd.run(proof,"native-run",[native],cwd,runtime_env,timeout=120)
    finally:
        req(nd.pin(nd.raw(native))==native_pin and nd.pin(nd.raw(binary))==native_pin
            and nd.census(source)==source_census,"different immutable neutral native/source custody")
    observed=validate_neutral_transcript(stdout,stderr)
    nd.emit(proof/"ACTUAL-NEUTRAL-NATIVE-OBSERVATION.json",{"binary":native_pin,"stdout":nd.pin(stdout),
        "stderr":nd.pin(stderr),"observed":observed,"new_native_process_count":1,
        "prior_native_or_rust_reexecution":False,"expected_transcript_input":False})
    return stdout,stderr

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
    PHASE="actual_current_ordinary_compiler_test_emits_spread_owner_errors_join"
    emitted=proof/"actual-generated-neutral-crate"
    nd.run(proof,"actual-compiler-ordinary-emission",[go,"test","-buildvcs=false","-count=1","-v","./internal/compiler",
        "-run",TEST_FILTER],repo,dict(go_env,RG_ERRORS_JOIN_SPREAD_OWNERS_OUT=str(emitted)),timeout=900)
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
    # Build both genuine current Rust executables before the one new native
    # oracle, so a measured Rust compiler refusal cannot waste the native run.
    PHASE="build_and_execute_one_new_neutral_original_go_source_oracle"
    native_out,native_err=run_new_neutral_native_reference(nd,proof,go,source,go_env,source_census)
    PHASE="actual_go_free_neutral_generated_debug_release_detached_runs"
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
        req(stdout==native_out and stderr==native_err,"actual fresh generated neutral Rust differs from independent original Go source")
        profiles.append({"mode":mode,"actual_linked_rust_source_count":len(linked),"binary":binary_pin,
            "dep_info":nd.pin(dep_raw),"stdout":nd.pin(stdout),"stderr":nd.pin(stderr),"observed":observed,
            "actual_checked_ordinary_spread_owner_errors_join_observations":True})
    nd.emit(proof/"RESULT.json",{"schema":"typed-ir-ordinary-errors-join-spread-owners-actual-qualification/v1","status":"PASS",
        "ordinary_generated_original_main":True,"manual_hand_adapter":False,"custom_multi_unwrap_admitted":False,
        "prior_deep_runtime_reexecuted":False,"prior_ordinary_19_row_runtime_reexecuted":False,
        "universal_equivalence":False,"actual_component_receipt":nd.pin(raw_receipt),"actual_component_census":census,
        "actual_native_new_run_count":1,"prior_native_or_rust_reexecution":False,"expected_transcript_input":False,"profiles":profiles})

if __name__=="__main__":
    try:main()
    except (OSError,ValueError,KeyError,TypeError,IndexError,AttributeError,RuntimeError,subprocess.TimeoutExpired,zipfile.BadZipFile) as e:
        if PROOF is not None:
            (PROOF/"STOP.json").write_text(json.dumps({"phase":PHASE,"reason":str(e),"new_native_stage_started":NATIVE_STARTED,
                "prior_native_or_rust_reexecution":False},indent=2)+"\n")
        print("STOP: "+str(e),file=sys.stderr);sys.exit(1)
