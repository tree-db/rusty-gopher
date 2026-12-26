#!/usr/bin/env python3
"""Fresh Rust-only canonical Join late TLS last-owner runtime test.
No prior native, application, deep fixture or historical runtime test run.
"""
import argparse, hashlib, json, os, shutil, stat, subprocess, sys, types
from pathlib import Path

HELPER=Path("scripts/verify/verify-neutral-owned-resource-lifecycle.py")
HELPER_SHA="e18915b375d7a9dc00cc88633880d46e59de0263811e1730f79a4a574c5f5139"
GO_PIN=(15434598,"d68b7abbc40d0844f673f6cf06ae3cded225c50437c6454fa37ef178d079fe65")
RUST_PIN=(656984,"bd1875234c27f9f0c9f9c700ade69f7e83d25e368f38407d32b4b0e2cbc2426d")
MODULES={
    "go_interface.rs":(21738,"eff8c93f03585f9ab54bbb17414e7659bb4145c8df1ea8c3514c06166db5639a"),
    "go_memory.rs":(26913,"996f4daefea2a27b565920eb9d21f172a0ae46d55a6a660c54e17841d127bd79"),
    "go_fmt_scalar.rs":(22045,"ed18ca3fab5704d9b64739c98069c5cd07b6a6c60fa9f1c01e7378f45bd98b69"),
    "go_interface_std.rs":(24339,"93c1009aadf69b346321e83be2bf0a41ce685d09eb18ddb64d9be3e8f5acb443"),
}
TEST="go_interface_std::tests::native_join_late_thread_local_last_owner_reclamation"
MAIN=b"mod go_fmt_scalar;\nmod go_interface;\nmod go_memory;\nmod go_interface_std;\n"
PHASE="initial";PROOF=None
def req(ok,msg):
    if not ok:raise ValueError(msg)
def load_helpers(repo):
    source=repo/HELPER
    req(source.resolve(strict=True)==source and stat.S_ISREG(source.lstat().st_mode)
        and hashlib.sha256(source.read_bytes()).hexdigest()==HELPER_SHA,"different exact ordinary process helper")
    nd=types.ModuleType("neutral_process_helpers_only");nd.__file__=str(source)
    exec(compile(source.read_bytes(),str(source),"exec"),nd.__dict__)
    return nd
def main():
    global PHASE,PROOF
    p=argparse.ArgumentParser();p.add_argument("--repository",type=Path,required=True);p.add_argument("--evidence",type=Path,required=True)
    a=p.parse_args();repo=a.repository.resolve(strict=True);proof=a.evidence
    req(sys.platform=="linux" and os.uname().machine=="x86_64" and proof.is_absolute()
        and proof.parent.resolve(strict=True)==proof.parent and not os.path.lexists(proof),"different exact new Linux test host")
    proof.mkdir();PROOF=proof;work=proof.with_name(proof.name+"-work");work.mkdir()
    nd=load_helpers(repo)
    PHASE="actual_current_runtime_source"
    go=Path(shutil.which("go") or "").resolve(strict=True);nd.raw(go,GO_PIN)
    go_home=work/"go-home";go_tmp=work/"go-tmp";gcache=work/"go-cache";gopath=work/"go-path";modcache=work/"go-modcache"
    for path in (go_home,go_tmp,gcache,gopath,modcache):path.mkdir()
    go_env={"PATH":str(go.parent)+":/usr/bin:/bin","HOME":str(go_home),"TMPDIR":str(go_tmp),
        "GOPATH":str(gopath),"GOMODCACHE":str(modcache),"GOCACHE":str(gcache),
        "GOTOOLCHAIN":"local","GOENV":"off","GOWORK":"off","GOFLAGS":"","GOOS":"linux","GOARCH":"amd64",
        "GOAMD64":"v1","CGO_ENABLED":"0","GOMAXPROCS":"2","GOTELEMETRY":"off","GOEXPERIMENT":"",
        "GODEBUG":"","GOFIPS140":"off","GOCACHEPROG":"","GOPROXY":"off","GONOPROXY":"none","GOSUMDB":"off","GOVCS":"*:off",
        "LC_ALL":"C","TZ":"UTC"}
    nd.run(proof,"go-telemetry-off",[go,"telemetry","off"],repo,go_env)
    keys=sorted(k for k in go_env if (k.startswith("GO") and k!="GOMAXPROCS") or k=="CGO_ENABLED")+["GOVERSION","GOROOT"]
    observed=json.loads(nd.run(proof,"go-effective-env",[go,"env","-json",*keys],repo,go_env)[0])
    req(all(observed[k]==("go1.26.3" if k=="GOVERSION" else str(go.parent.parent) if k=="GOROOT"
        else "" if k=="GOENV" else go_env[k]) for k in keys),"different exact current Go profile")
    PHASE="actual_current_fresh_ordinary_runtime_materialization"
    emitted=proof/"actual-generated-runtime-materialization"
    nd.run(proof,"actual-compiler-runtime-materialization",[go,"test","-buildvcs=false","-count=1","-v","./internal/compiler",
        "-run","^TestTypedIRNativeJoinLateTLSRuntimeModulesActualEmission$"],repo,
        dict(go_env,RG_NATIVE_JOIN_LATE_TLS_RUNTIME_OUT=str(emitted)),timeout=900)
    raw_receipt=nd.raw(emitted.with_suffix(".receipt.json"));receipt=json.loads(raw_receipt)
    emitted_census=nd.census(emitted)
    expected_source={"go.mod":{"bytes":51,"sha256":"d12594a03f9333622f1ce485c2dfc33d187557c4634d3fe8e74f0d94f03055f5"},
        "main.go":{"bytes":126,"sha256":"c95a66493af46d0020357c451ce6b3b6f571a6943c09756970d002ee2b6c2af8"}}
    req(receipt["Schema"]=="typed-ir-native-join-late-tls-runtime-materialization/v1"
        and receipt["Status"]=="actual_fresh_ordinary_source_emitted_current_runtime_without_execution"
        and receipt["SourceFiles"]==expected_source and receipt["PhysicalFiles"]==emitted_census
        and receipt["ActualJoinSites"]==1 and receipt["OriginalGeneratedMainExecuted"] is False
        and receipt["RustExecuted"] is False
        and receipt["ActualRuntimeModules"]=={"src/"+name:emitted_census["src/"+name] for name in MODULES},
        "different actual fresh ordinary emitted runtime material")
    nd.emit(proof/"ACTUAL-GENERATED-RUNTIME-MATERIALIZATION-CENSUS.json",emitted_census);nd.freeze(emitted)
    runtime=repo/"internal/compiler/runtime";source=proof/"actual-current-runtime-unit-source";source.mkdir()
    for name,pin in sorted(MODULES.items()):
        path=runtime/name
        req(path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode),"different actual source file "+name)
        template=nd.raw(path,pin)
        actual=nd.raw(emitted/"src"/name)
        req(nd.pin(actual)==emitted_census["src/"+name],"different actual materialized runtime source")
        if name=="go_fmt_scalar.rs":
            req(actual.startswith(template) and len(actual)>len(template)
                and all(marker in actual[len(template):] for marker in (b"GO_FMT_PRINT_RANGES",b"fn append_go_shortest_f32",b"fn append_go_shortest_f64")),
                "different actual compiler-generated formatter continuation")
        else:
            req(actual==template,"different actual emitted generic runtime module")
        nd.write(source/name,actual)
    nd.write(source/"main.rs",MAIN)
    census=nd.census(source)
    req(set(census)==set(MODULES)|{"main.rs"},"different actual complete direct test source")
    nd.emit(proof/"ACTUAL-RUNTIME-SOURCE-CENSUS.json",census);nd.freeze(source)
    rustup=Path(shutil.which("rustup") or "").resolve(strict=True)
    base={"PATH":"/usr/bin:/bin","HOME":os.environ["HOME"],"RUSTUP_TOOLCHAIN":"1.93.1"}
    rust=Path(nd.run(proof,"rustc-path",[rustup,"which","rustc"],work,base)[0].decode().strip()).resolve(strict=True)
    nd.raw(rust,RUST_PIN)
    tools=work/"rust-tools";tools.mkdir();empty=work/"empty-path";empty.mkdir()
    home=work/"home";home.mkdir();tmp=work/"tmp";tmp.mkdir()
    for name in ("rustc","cc","gcc","ar","as","ld"):
        actual=rust if name=="rustc" else Path(shutil.which(name) or "").resolve(strict=True)
        req(actual.is_file() and os.access(actual,os.X_OK),"missing actual Rust build tool")
        (tools/name).symlink_to(actual)
    env={"PATH":str(tools),"HOME":str(home),"TMPDIR":str(tmp),"LC_ALL":"C","TZ":"UTC"}
    req(not shutil.which("go",path=env["PATH"]),"Go in actual Rust build path")
    nd.run(proof,"rustc-version",[rust,"--version","--verbose"],work,env)
    PHASE="fresh_debug_release_exact_runtime_unit_builds"
    built=[];expected_links={str(source/p) for p in census}
    for mode,opt in (("debug","0"),("release","3")):
        out=work/mode;out.mkdir();exe=out/"join-tls-runtime-unit";dep=out/"join-tls-runtime-unit.d"
        nd.run(proof,mode+"-build",[rust,"--edition=2021","--test","--crate-name","join_tls_runtime_unit",
            "--emit=dep-info="+str(dep)+",link="+str(exe),"-C","opt-level="+opt,
            "-C","debug-assertions="+("yes" if mode=="debug" else "no"),
            "-C","overflow-checks="+("yes" if mode=="debug" else "no"),source/"main.rs"],work,env,timeout=600)
        dep_raw=nd.raw(dep);rules=[line for line in dep_raw.decode().splitlines() if line.startswith(str(exe)+": ")]
        req(len(rules)==1 and set(rules[0].split(": ",1)[1].split())==expected_links,
            "different actual linked exact current runtime test source roster")
        binary=nd.raw(exe);req(binary.startswith(b"\x7fELF"),"different actual Rust-only test ELF")
        nd.write(proof/(mode+"-unit.d"),dep_raw);nd.write(proof/(mode+"-unit-elf"),binary)
        det=work/(mode+"-detached");det.mkdir();test_bin=det/exe.name;nd.write(test_bin,binary);test_bin.chmod(0o500)
        built.append((mode,exe,dep_raw,det,test_bin,nd.pin(binary)))
    req(nd.census(source)==census and nd.census(emitted)==emitted_census and nd.raw(emitted.with_suffix(".receipt.json"))==raw_receipt and len(built)==2,"different actual immutable test source before execution")
    PHASE="one_new_exact_unit_in_each_profile"
    results=[]
    for mode,exe,dep_raw,det,test_bin,pin in built:
        run_cwd=work/(mode+"-cwd");run_cwd.mkdir()
        run_home=work/(mode+"-home");run_home.mkdir()
        run_tmp=work/(mode+"-tmp");run_tmp.mkdir()
        run_env={"PATH":str(empty),"HOME":str(run_home),"TMPDIR":str(run_tmp),"LC_ALL":"C","TZ":"UTC"}
        req(set(p.name for p in det.iterdir())=={test_bin.name} and not shutil.which("go",path=run_env["PATH"]),"different detached exact Rust-only test")
        stdout,stderr=nd.run(proof,mode+"-unit-run",[test_bin,TEST,"--exact","--test-threads=1"],run_cwd,run_env,timeout=120)
        req(stderr==b"" and b"running 1 test" in stdout and (b"test "+TEST.encode()+b" ... ok") in stdout
            and b"test result: ok. 1 passed; 0 failed; 0 ignored;" in stdout,
            "different actual focused fresh TLS reclamation unit result")
        req(nd.census(source)==census and nd.census(emitted)==emitted_census and nd.raw(emitted.with_suffix(".receipt.json"))==raw_receipt and nd.pin(nd.raw(exe))==pin and nd.pin(nd.raw(test_bin))==pin,
            "different actual immutable runtime source or Rust unit ELF")
        results.append({"profile":mode,"binary":pin,"dep_info":nd.pin(dep_raw),"stdout":nd.pin(stdout),"stderr":nd.pin(stderr)})
    req(all(nd.pin(nd.raw(runtime/name,expected))=={"bytes":expected[0],"sha256":expected[1]} for name,expected in MODULES.items()),
        "different actual current raw runtime templates after new focused unit")
    nd.emit(proof/"RESULT.json",{"schema":"typed-ir-native-join-late-tls-reclamation-rust-only/v1","status":"PASS",
        "actual_exact_test":TEST,"actual_last_owner_weak_probes":16384,"actual_late_tls_release":True,
        "actual_unwrap_alias_preserved_and_mutable":True,"actual_queue_empty_and_allocation_released":True,
        "actual_current_runtime_source":census,"actual_materialized_source_receipt":nd.pin(raw_receipt),"actual_original_generated_main_executed":False,"profiles":results,"go_native_execution":False,
        "prior_application_or_runtime_test_reexecution":False,"general_go_concurrency_or_cycle_claim":False})
if __name__=="__main__":
    try:main()
    except (OSError,ValueError,KeyError,TypeError,IndexError,AttributeError,RuntimeError,subprocess.TimeoutExpired) as e:
        if PROOF is not None:
            (PROOF/"STOP.json").write_text(json.dumps({"phase":PHASE,"reason":str(e),"go_native_execution":False},indent=2)+"\n")
        print("STOP: "+str(e),file=sys.stderr);sys.exit(1)
