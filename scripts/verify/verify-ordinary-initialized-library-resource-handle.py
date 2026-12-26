#!/usr/bin/env python3
"""Fresh production initialized-library CLI explicit copied byte input and owned result qualification.
No manual adapters, prior workload replay or expected output inputs.
"""
import argparse, hashlib, io, json, os, re, shutil, stat, subprocess, sys, time, tomllib, types, zipfile
from pathlib import Path

FIXTURE=Path("testdata/typed_ir/ordinary_initialized_library_resource_handle")
HELPER=Path("scripts/verify/verify-neutral-owned-resource-lifecycle.py")
HELPER_SHA="e18915b375d7a9dc00cc88633880d46e59de0263811e1730f79a4a574c5f5139"
GO_PIN=(15434598,"d68b7abbc40d0844f673f6cf06ae3cded225c50437c6454fa37ef178d079fe65")
RUST_PIN=(656984,"bd1875234c27f9f0c9f9c700ade69f7e83d25e368f38407d32b4b0e2cbc2426d")
CARGO_PIN=(40754960,"6bbe4f5601b419b69ec2001b5e64c997770f620e1493ad7007b78e505457796f")
INPUT_PINS={
    "go.mod.txt":(43,"8023fd67981bad456a2b3c48cddcacf15ab131e135b3356c0965a3d9d0b680af"),
    "lib/lib.go.txt":(905,"9d29121b0cf8c30cd74210dea3692cb1163dbc2d05919bdd9ecbae3667123470"),
    "cmd/consumer/main.go.txt":(1185,"292261b76a93998198a6ab5da9e6c349e1f69b2c80b80a46f0468aa0654e0076"),
    "consumer.rs":(1333,"62aa0a44d1c68553739327cfd6404e0dab05eae26087090ebdb0d2f9d7e723df"),
    "negative-borrow.rs":(231,"06f4e1d06c4c148615c5195249124627fb0c31e7d2135629b30d08efbc214c3b"),
    "negative-send.rs":(237,"ec550a4aebaabbb9479f165eb97c7f3ece7671c8053c9e7d8ecfa66319219f5c"),
    "negative-raw.rs":(172,"9873a3af24caf78673ad0f8dab561c4273af12d4542f7f9124f205fedeb9b69a"),
}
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
        "different exact ordinary initialized-library source fixture roster")
    source=work/"neutral-go";source.mkdir();source_files={}
    for fp,pin in sorted(INPUT_PINS.items()):
        raw=nd.raw(fixture/fp,pin)
        if not fp.endswith(".txt"):continue
        rel=fp.removesuffix(".txt")
        nd.write(source/rel,raw);source_files[rel]=nd.pin(raw)
    req(nd.census(source)==source_files,"different exact native source copy")
    nd.emit(proof/"ACTUAL-NEUTRAL-SOURCE-CUSTODY.json",{"fixture":fixture_before,"source":source_files})
    nd.freeze(source)
    return fixture,fixture_before,source,source_files

def validate_emission(nd,source_files,census,emitted):
    req({"Cargo.toml","Cargo.lock","src/lib.rs","go2rust-manifest.json","go2rust-initialized-library.json",
        "go2rust-initialized-library-resource.json"}<=set(census)
        and not ({"src/main.rs","go2rust-initialized-library-byte-snapshots.json",
                  "go2rust-initialized-library-byte-input-copies.json","go2rust-initialized-library-byte-error-results.json",
                  "go2rust-initialized-library-errors.json"}&set(census)),
        "different actual local resource library physical emission")
    raw_receipt=nd.raw(emitted/"go2rust-initialized-library.json")
    plan=checked_json(raw_receipt)
    resource_raw=nd.raw(emitted/"go2rust-initialized-library-resource.json")
    resource=checked_json(resource_raw)
    names=["Open","Set","Read","Close","Epoch"]
    req(plan["Schema"]=="go2rust-ordinary-initialized-library/v1"
        and plan["Status"]=="actual_checked_resource_session_emission_not_executed"
        and plan["Package"]=="example.test/libraryhandle/lib"
        and [row["Name"] for row in plan["Exports"]]==names
        and [row.get("ByteSnapshot",False) for row in plan["Exports"]]==[False,False,True,False,False]
        and plan["ResourceHandle"] is True and len(set(plan["InitPackages"]))==1
        and plan["PublicRawGeneratedFunctions"] is False and plan["ConcurrentSession"] is False
        and plan["RetryAfterFailure"] is False,"different actual selected local resource API roots")
    req(resource["Schema"]=="go2rust-ordinary-initialized-library-resource/v1"
        and resource["Status"]=="actual_checked_local_pointer_factory_and_receiver_emission_not_executed"
        and resource["Package"]==plan["Package"] and resource["Nominal"]=="Reader"
        and [resource["Factory"],*resource["Methods"]]==plan["Exports"]
        and resource["InitPackages"]==plan["InitPackages"]
        and all(resource[k] is True for k in ("PrivateGoPointerCarrier","BorrowsInitializedSession","PreservesNilPointer","ActualPointerReceiverCopies"))
        and all(resource[k] is False for k in ("PublicRawGoPointer","PublicClone","ImplicitCloseOnDrop",
            "UniqueGoAliasClaim","ConcurrentSession","RetryAfterFailure")),
        "different actual private session-borrowed resource contract")
    manifest=checked_json(nd.raw(emitted/"go2rust-manifest.json"))
    req(manifest["schema"]=="go2rust-manifest/v1" and manifest["backend"]=="typed-ir"
        and len(manifest["files"])==1,"different actual original resource source file roster")
    entry=manifest["files"][0]
    req(entry["go"]=="lib/lib.go" and entry["rust"]=="src/go/lib/lib.rs"
        and entry["package"]=="example.test/libraryhandle/lib"
        and entry["sha256"]==source_files["lib/lib.go"]["sha256"],"different actual selected original resource source pin")
    root=nd.raw(emitted/"src/lib.rs").decode("utf-8")
    req(len(re.findall(r"^mod (ir_pkg_[A-Za-z0-9_]+);$",root,re.MULTILINE))==1
        and not re.search(r"^pub mod ",root,re.MULTILINE)
        and all(want in root for want in ("pub struct GoLibraryHandle<'session>","session: &'session mut GoLibrarySession",
            "receiver: crate::go_memory::Ptr<","pub fn open_Open(","-> Option<GoLibraryHandle<'_>>","receiver.is_nil()",
            "self.receiver.clone()","self.session.ready = false;","pub fn call_Set(","pub fn snapshot_Read(",
            "pub fn call_Close(","pub fn call_Epoch("))
        and all(bad not in root for bad in ("pub receiver:","impl Drop for GoLibraryHandle","impl Clone for GoLibraryHandle","pub fn call_Raw(")),
        "different actual private resource receiver and explicit lifecycle API")
    return raw_receipt,resource_raw

def validate_neutral_transcript(stdout,stderr):
    lines=stderr.decode("ascii").splitlines()
    req(stdout==b"" and stderr.endswith(b"\n") and lines==[
        "nil-open true",
        "first-epoch 0",
        "held-before nil=false len=2 bytes=07ff",
        "set true",
        "new-after nil=false len=2 bytes=2aff",
        "held-after nil=false len=2 bytes=07ff",
        "close true false",
        "post-close nil=true len=0 bytes=",
        "set-closed false",
        "second-epoch 1",
        "second nil=false len=2 bytes=08ff",
        "third-epoch 1",
        "third nil=false len=2 bytes=09ff",
        "third-close true"],
        "different actual receiver mutation, explicit close, post-close and no-implicit-close observations")
    return {"actual_rows":len(lines),"actual_nil_pointer_distinction":True,
        "actual_receiver_mutation_and_snapshot":True,"actual_explicit_close_post_close":True,
        "actual_no_implicit_go_close_on_handle_drop":True,"public_raw_pointer_or_clone":False}

def run_cli_refusal(nd,proof,tag,argv,cwd,env,detail,dst):
    argv=[str(x) for x in argv]
    nd.emit(proof/(tag+".request.json"),{"argv":argv,"cwd":str(cwd),"environment":env,"expected_cli_refusal":True})
    start=time.monotonic_ns()
    result=subprocess.run(argv,cwd=cwd,env=env,stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=180)
    nd.write(proof/(tag+".stdout"),result.stdout);nd.write(proof/(tag+".stderr"),result.stderr)
    nd.emit(proof/(tag+".status.json"),{"exit":result.returncode,"elapsed_ns":time.monotonic_ns()-start,
        "stdout":nd.pin(result.stdout),"stderr":nd.pin(result.stderr)})
    refusal=checked_json(result.stderr)
    req(result.returncode==2 and result.stdout==b"" and not os.path.lexists(dst)
        and set(refusal)=={"code","path","line","column","detail"}
        and detail in refusal["detail"],"actual CLI did not refuse exact selected unsupported scope "+tag)

def run_new_neutral_native_reference(nd,proof,go,source,go_env,source_census):
    """Only after current genuine compiler output; exactly one new native run."""
    global NATIVE_STARTED
    req(nd.census(source)==source_census,"different actual neutral Go fixture before native build")
    binary=proof/"neutral-native"
    nd.run(proof,"native-build",[go,"build","-p=2","-trimpath","-buildvcs=false","-mod=readonly",
        "-o",binary,"./cmd/consumer"],source,go_env,timeout=600)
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
    PHASE="actual_production_compiler_cli_build_and_selected_exports"
    compiler=proof/"go2rust-current-compiler"
    nd.run(proof,"actual-compiler-build",[go,"build","-p=2","-trimpath","-buildvcs=false","-mod=readonly","-o",compiler,"."],repo,go_env,timeout=900)
    compiler_raw=nd.raw(compiler);req(compiler_raw.startswith(b"\x7fELF"),"actual compiler CLI ELF")
    compiler_pin=nd.pin(compiler_raw)
    cli=[compiler,"translate","--source",source,"--package","./lib","--backend","typed-ir","--tests","omit","--postprocess","none"]
    emitted=proof/"actual-generated-neutral-crate"
    nd.run(proof,"actual-compiler-cli-emission",cli+["--initialized-library-resource-factory","Open","--initialized-library-resource-method","Set","--initialized-library-resource-method","Read",
        "--initialized-library-resource-method","Close","--initialized-library-resource-method","Epoch","--out",emitted],work,go_env,timeout=900)
    req(emitted.is_dir() and emitted.resolve(strict=True)==emitted and nd.census(fixture)==fixture_before
        and nd.census(source)==source_census,"different actual CLI emitted output/source custody")
    census=nd.census(emitted);raw_receipt,resource_raw=validate_emission(nd,source_census,census,emitted)
    nd.emit(proof/"ACTUAL-GENERATED-NEUTRAL-PHYSICAL-CENSUS.json",census);nd.freeze(emitted)
    PHASE="actual_cli_explicit_byte_input_refusals"
    for tag,args,detail in [
        ("missing",["--initialized-library-resource-factory","Missing","--initialized-library-resource-method","Read"],"actual checked exported package factory"),
        ("non-pointer",["--initialized-library-resource-factory","NotPointer","--initialized-library-resource-method","Read"],"actual local concrete pointer factory result"),
        ("bad-pointer",["--initialized-library-resource-factory","BadPointer","--initialized-library-resource-method","Read"],"actual exported local nongeneric nominal receiver"),
        ("value-receiver",["--initialized-library-resource-factory","Open","--initialized-library-resource-method","ValueReceiver"],"actual fixed scalar direct pointer receiver method"),
        ("promoted",["--initialized-library-resource-factory","OpenPromoted","--initialized-library-resource-method","Promoted"],"actual direct checked pointer receiver method"),
        ("raw-result",["--initialized-library-resource-factory","Open","--initialized-library-resource-method","Raw"],"actual scalar or single owned-byte method result"),
        ("duplicate",["--initialized-library-resource-factory","Open","--initialized-library-resource-method","Read","--initialized-library-resource-method","Read"],"distinct actual resource method names"),
        ("mixed",["--initialized-library-resource-factory","Open","--initialized-library-resource-method","Read","--initialized-library-export","NotPointer"],"resource handle selection is separate")]:
        dst=work/("refused-"+tag)
        run_cli_refusal(nd,proof,"cli-refusal-"+tag,cli+args+["--out",dst],work,go_env,detail,dst)
    req(nd.pin(nd.raw(compiler))==compiler_pin and nd.census(source)==source_census and nd.census(emitted)==census,
        "different actual compiler/source/input copy output after explicit refusal controls")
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
    # The generated library and new external Rust consumer are distinct
    # local crates. The consumer has only the actual public session API.
    library=work/"actual-ordinary-library-build";library.mkdir()
    for rel,pin in sorted(census.items()):
        raw=nd.raw(emitted/rel);req(nd.pin(raw)==pin,"different exact actual generated library file")
        nd.write(library/rel,raw)
    req(nd.census(library)==census,"different exact generated library build source")
    manifest=tomllib.loads(nd.raw(library/"Cargo.toml").decode("utf-8"))
    req(manifest["package"]["name"]=="go2rust-output" and not manifest.get("dependencies")
        and not manifest.get("dev-dependencies") and not manifest.get("build-dependencies")
        and "workspace" not in manifest and "target" not in manifest,"different local generated library manifest")
    nd.freeze(library)
    consumer=work/"actual-external-consumer";consumer.mkdir()
    driver=nd.raw(fixture/"consumer.rs",INPUT_PINS["consumer.rs"])
    nd.write(consumer/"src/main.rs",driver)
    nd.write(consumer/"Cargo.toml",b'[package]\nname = "initialized-library-consumer"\nversion = "0.0.0"\nedition = "2021"\n[dependencies]\ngo2rust-output = { path = "../actual-ordinary-library-build" }\n')
    nd.run(proof,"cargo-generate-lockfile",[cargo,"generate-lockfile","--offline"],consumer,env)
    lock=tomllib.loads(nd.raw(consumer/"Cargo.lock").decode("utf-8"))
    req({r["name"] for r in lock["package"]}=={"go2rust-output","initialized-library-consumer"}
        and all("source" not in r for r in lock["package"]),"different local-only Rust consumer dependency graph")
    consumer_before=nd.census(consumer);nd.freeze(consumer)
    meta=checked_json(nd.run(proof,"cargo-metadata",[cargo,"metadata","--offline","--locked","--format-version","1"],consumer,env)[0])
    packages={x["name"]:x for x in meta["packages"]}
    req(set(packages)=={"go2rust-output","initialized-library-consumer"} and
        all(x["source"] is None for x in packages.values()),"different exact local two-crate metadata")
    for name,path,kind,source_path in [("go2rust-output",library,"lib","src/lib.rs"),
        ("initialized-library-consumer",consumer,"bin","src/main.rs")]:
        row=packages[name]
        req(row["manifest_path"]==str(path/"Cargo.toml") and len(row["targets"])==1
            and row["targets"][0]["kind"]==[kind] and row["targets"][0]["src_path"]==str(path/source_path),
            "different actual generated library/external consumer target")
    BIN="initialized-library-consumer"
    linked={str(library/p) for p in census if p.endswith(".rs")}|{str(consumer/"src/main.rs")}
    profiles=[];built=[];extern=None
    for mode in ("debug","release"):
        flags=["--release"] if mode=="release" else []
        events_raw,_=nd.run(proof,mode+"-build",[cargo,"build","--bin",BIN,"--offline","--locked",
            "--message-format=json-render-diagnostics",*flags],consumer,env,timeout=600)
        events=[checked_json(line) for line in events_raw.splitlines()]
        exe=target/mode/BIN
        arts=[e for e in events if e.get("reason")=="compiler-artifact" and e.get("manifest_path")==str(consumer/"Cargo.toml")]
        libs=[e for e in events if e.get("reason")=="compiler-artifact" and e.get("manifest_path")==str(library/"Cargo.toml")]
        req(len(arts)==1 and arts[0]["target"]["name"]==BIN and arts[0]["executable"]==str(exe) and arts[0]["fresh"] is False
            and len(libs)==1 and libs[0]["target"]["kind"]==["lib"] and libs[0]["fresh"] is False,
            "different actual fresh external consumer and generated library compiler artifacts")
        rlibs=[Path(x) for x in libs[0]["filenames"] if x.endswith(".rlib")]
        req(len(rlibs)==1 and rlibs[0].is_file() and target/mode in rlibs[0].parents,"different actual linked generated library artifact")
        if mode=="debug":extern=rlibs[0]
        dep=target/mode/(BIN+".d");dep_raw=nd.raw(dep)
        rules=[line for line in dep_raw.decode().splitlines() if line.startswith(str(exe)+": ")]
        req(len(rules)==1 and set(rules[0].split(": ",1)[1].split())==linked,
            "different actual external consumer and full generated library physical source links")
        nd.write(proof/(mode+"-generated-executable.d"),dep_raw)
        binary=nd.raw(exe);req(binary.startswith(b"\x7fELF"),"different actual external consumer ELF")
        binary_pin=nd.pin(binary);nd.write(proof/(mode+"-generated-elf"),binary)
        detached=work/(mode+"-detached");detached.mkdir();rbin=detached/BIN;nd.write(rbin,binary);rbin.chmod(0o500)
        built.append((mode,exe,binary_pin,dep_raw,detached,rbin))
    req(len(built)==2 and extern is not None and nd.census(emitted)==census and nd.raw(emitted/"go2rust-initialized-library.json")==raw_receipt
        and nd.census(library)==census and nd.census(consumer)==consumer_before and nd.census(fixture)==fixture_before
        and nd.census(source)==source_census,"different exact native prerequisites after both external Rust builds")
    # Independent external rustc compile negatives are actual public
    # API consumers of the fresh linked debug library, not source matching.
    PHASE="actual_external_resource_handle_compile_negative_controls"
    negative=work/"negative-controls";negative.mkdir()
    for name,code in [("borrow","E0499"),("send","E0277"),("raw","E0616")]:
        rel="negative-"+name+".rs"
        src=negative/rel;nd.write(src,nd.raw(fixture/rel,INPUT_PINS[rel]))
        dst=negative/(name+".rmeta")
        argv=[str(rust),"--edition=2021","--crate-name","resource_negative_"+name,
              "--emit=metadata","--extern","go2rust_output="+str(extern),"-L","dependency="+str(extern.parent),
              "-o",str(dst),str(src)]
        nd.emit(proof/("negative-"+name+".request.json"),{"argv":argv,"cwd":str(negative),"environment":env,"expected_compile_refusal":code})
        result=subprocess.run(argv,cwd=negative,env=env,stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=120)
        nd.write(proof/("negative-"+name+".stdout"),result.stdout)
        nd.write(proof/("negative-"+name+".stderr"),result.stderr)
        nd.emit(proof/("negative-"+name+".status.json"),{"exit":result.returncode,"stdout":nd.pin(result.stdout),"stderr":nd.pin(result.stderr)})
        req(result.returncode==1 and result.stdout==b"" and ("error["+code+"]").encode() in result.stderr
            and not os.path.lexists(dst) and nd.pin(nd.raw(src))==nd.pin(nd.raw(fixture/rel,INPUT_PINS[rel])),
            "actual external resource compile negative did not prove "+name)
    req(nd.census(emitted)==census and nd.census(library)==census and nd.census(consumer)==consumer_before
        and nd.census(fixture)==fixture_before and nd.census(source)==source_census,
        "different exact source after external negative controls")
    # Both genuine external Rust profiles build before the one new native.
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
                and nd.census(emitted)==census and nd.raw(emitted/"go2rust-initialized-library.json")==raw_receipt and nd.census(library)==census and nd.census(consumer)==consumer_before and nd.census(fixture)==fixture_before and nd.census(source)==source_census,
                "different actual immutable source/fixture/executable after neutral Rust execution")
        observed=validate_neutral_transcript(stdout,stderr)
        req(stdout==native_out and stderr==native_err,"actual fresh generated neutral Rust differs from independent original Go source")
        profiles.append({"mode":mode,"actual_linked_rust_source_count":len(linked),"binary":binary_pin,
            "dep_info":nd.pin(dep_raw),"stdout":nd.pin(stdout),"stderr":nd.pin(stderr),"observed":observed,
            "actual_public_initialized_library_consumer_observations":True})
    nd.emit(proof/"RESULT.json",{"schema":"typed-ir-ordinary-initialized-library-resource-handle-actual-qualification/v1","status":"PASS",
        "ordinary_generated_library":True,"external_rust_consumer":True,"manual_hand_adapter":False,"actual_production_compiler":compiler_pin,"actual_cli_refusal_controls":8,
        "universal_equivalence":False,"actual_component_receipt":nd.pin(raw_receipt),"actual_resource_scope_receipt":nd.pin(resource_raw),"actual_external_compile_negative_controls":3,"actual_component_census":census,
        "actual_native_new_run_count":1,"prior_native_or_rust_reexecution":False,"expected_transcript_input":False,"profiles":profiles})

if __name__=="__main__":
    try:main()
    except (OSError,ValueError,KeyError,TypeError,IndexError,AttributeError,RuntimeError,subprocess.TimeoutExpired,zipfile.BadZipFile) as e:
        if PROOF is not None:
            (PROOF/"STOP.json").write_text(json.dumps({"phase":PHASE,"reason":str(e),"new_native_stage_started":NATIVE_STARTED,
                "prior_native_or_rust_reexecution":False},indent=2)+"\n")
        print("STOP: "+str(e),file=sys.stderr);sys.exit(1)
