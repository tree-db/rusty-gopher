#!/usr/bin/env python3
"""Fresh production initialized-library CLI explicit copied byte input and owned result qualification.
No manual adapters, prior workload replay or expected output inputs.
"""
import argparse, hashlib, io, json, os, re, shutil, stat, subprocess, sys, time, tomllib, types, zipfile
from pathlib import Path

FIXTURE=Path("testdata/typed_ir/ordinary_initialized_library_resource_factory_raw_string")
HELPER=Path("scripts/verify/verify-neutral-owned-resource-lifecycle.py")
HELPER_SHA="e18915b375d7a9dc00cc88633880d46e59de0263811e1730f79a4a574c5f5139"
GO_PIN=(15434598,"d68b7abbc40d0844f673f6cf06ae3cded225c50437c6454fa37ef178d079fe65")
RUST_PIN=(656984,"bd1875234c27f9f0c9f9c700ade69f7e83d25e368f38407d32b4b0e2cbc2426d")
CARGO_PIN=(40754960,"6bbe4f5601b419b69ec2001b5e64c997770f620e1493ad7007b78e505457796f")
INPUT_PINS={
    "go.mod.txt":(53,"ae8b6a19c4feb22b87d285fdb12facc85553a1196850c073328677a12bec76ca"),
    "lib/lib.go.txt":(1299,"e5c0f2ef87d9f463749d68ee58088dc140c96d1a8ed8bf816af6a3ab338a51ff"),
    "cmd/consumer/main.go.txt":(1407,"9d76dc112bb880f831364ed8880ba2059120b10d74db142039552987e24e8a8d"),
    "consumer.rs":(1683,"4100bd0fc91c2a96f4a702da0021a661f63950b8b79d7cc01544e027e9b1c008"),
    "poison.rs":(952,"604dd1b157b47fc27b5f3264497af33cb34249f752399c99c19756f3dc5384f9"),
    "negative-borrow.rs":(300,"1b666f1d031dee54e514b9b4d08388f5e09b1c6be0801e01d7f84133418e725a"),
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
        "go2rust-initialized-library-resource.json","go2rust-initialized-library-resource-factory-error-result.json"}<=set(census)
        and not ({"src/main.rs","go2rust-initialized-library-byte-snapshots.json","go2rust-initialized-library-byte-input-copies.json",
            "go2rust-initialized-library-byte-error-results.json","go2rust-initialized-library-resource-byte-error-results.json",
            "go2rust-initialized-library-errors.json"}&set(census)),
        "different actual raw Go string factory resource emission")
    raw_receipt=nd.raw(emitted/"go2rust-initialized-library.json")
    plan=checked_json(raw_receipt)
    resource_raw=nd.raw(emitted/"go2rust-initialized-library-resource.json")
    resource=checked_json(resource_raw)
    factory_raw=nd.raw(emitted/"go2rust-initialized-library-resource-factory-error-result.json")
    factory=checked_json(factory_raw)
    names=["Open","RawKey","RawTag","KeyLength","TagLength","First","Close"]
    req(plan["Schema"]=="go2rust-ordinary-initialized-library/v1"
        and plan["Status"]=="actual_checked_resource_session_emission_not_executed"
        and plan["Package"]=="example.org/resourcefactoryrawstring/lib"
        and [row["Name"] for row in plan["Exports"]]==names
        and [row.get("PointerErrorPair",False) for row in plan["Exports"]]==[True,False,False,False,False,False,False]
        and [row.get("StringInputParameters",[]) for row in plan["Exports"]]==[[0,2],[],[],[],[],[],[]]
        and all(not row.get("ByteInputParameters") for row in plan["Exports"])
        and [row.get("ByteSnapshot",False) for row in plan["Exports"]]==[False,True,True,False,False,False,False]
        and all(not row.get("ByteErrorTuple",False) for row in plan["Exports"])
        and plan["ResourceHandle"] is True and len(set(plan["InitPackages"]))==1
        and plan["PublicRawGeneratedFunctions"] is False and plan["ConcurrentSession"] is False and plan["RetryAfterFailure"] is False,
        "different actual selected raw Go string factory and receiver API roots")
    req(resource["Schema"]=="go2rust-ordinary-initialized-library-resource/v5"
        and resource["Status"]=="actual_checked_raw_string_input_local_pointer_error_factory_and_receiver_emission_not_executed"
        and resource["Package"]==plan["Package"] and resource["Nominal"]=="Reader"
        and [resource["Factory"],*resource["Methods"]]==plan["Exports"]
        and resource["InitPackages"]==plan["InitPackages"]
        and all(resource[k] is True for k in ("PrivateGoPointerCarrier","BorrowsInitializedSession","PreservesNilPointer","ActualPointerReceiverCopies","PreservesPointerAndError",
            "IndependentFactoryRawStringInputCopies","FactoryRawStringBytes"))
        and all(resource[k] is False for k in ("PublicRawGoPointer","PublicClone","ImplicitCloseOnDrop","UniqueGoAliasClaim","ConcurrentSession","RetryAfterFailure"))
        and not resource.get("IndependentFactoryByteInputCopies",False) and not resource.get("PreservesFactoryInputNilEmpty",False),
        "different actual independent raw string input factory resource contract")
    req(factory["Schema"]=="go2rust-initialized-library-resource-factory-error-result/v3"
        and factory["Factory"]==resource["Factory"] and factory["Package"]==resource["Package"] and factory["Nominal"]=="Reader"
        and len(factory["Returns"])==3
        and [(r["Package"],r["Variable"]) for r in factory["SingletonRoots"]]==[(plan["Package"],"Missing"),(plan["Package"],"Other")]
        and all(factory[k] is True for k in ("PreservesSimultaneousPointerAndError","PreservesNilPointer","ActualErrorIdentity","PrivateGoPointerCarrier","BorrowsInitializedSession",
            "IndependentFactoryRawStringInputCopies","FactoryRawStringBytes"))
        and all(factory[k] is False for k in ("PublicRawGoErrors","PublicRawGoPointer"))
        and not factory.get("IndependentFactoryByteInputCopies",False) and not factory.get("PreservesFactoryInputNilEmpty",False),
        "different actual checked raw string factory result membership")
    root_ids={r["Variable"]:r["Symbol"] for r in factory["SingletonRoots"]}
    req(sorted(r["Root"] for r in factory["Returns"])==sorted([0,root_ids["Missing"],root_ids["Other"]]),
        "different actual checked factory null/singleton result alternatives")
    manifest=checked_json(nd.raw(emitted/"go2rust-manifest.json"))
    req(manifest["schema"]=="go2rust-manifest/v1" and manifest["backend"]=="typed-ir" and len(manifest["files"])==1,
        "different actual original raw string factory source file roster")
    entry=manifest["files"][0]
    req(entry["go"]=="lib/lib.go" and entry["rust"]=="src/go/lib/lib.rs" and entry["package"]==plan["Package"]
        and entry["sha256"]==source_files["lib/lib.go"]["sha256"],"different actual selected original raw string factory source pin")
    root=nd.raw(emitted/"src/lib.rs").decode("utf-8")
    req(len(re.findall(r"^mod (ir_pkg_[A-Za-z0-9_]+);$",root,re.MULTILINE))==1
        and not re.search(r"^pub mod ",root,re.MULTILINE)
        and all(want in root for want in ("pub struct GoLibraryHandle<'session>","session: &'session mut GoLibrarySession",
            "receiver: crate::go_memory::Ptr<","pub fn open_raw_string_error_Open(","arg_0: &[u8]","arg_2: &[u8]",
            "let arg_0 = arg_0.to_vec();","let arg_2 = arg_2.to_vec();","-> (Option<GoLibraryHandle<'_>>, Option<GoLibraryErrorClass>)",
            "let (receiver, error) =","error.go_equal(","receiver.is_nil()","(handle, error)","self.ready = false;",
            "pub fn snapshot_RawKey(","pub fn snapshot_RawTag(","pub fn call_KeyLength(","pub fn call_First(","pub fn call_Close("))
        and all(bad not in root for bad in ("pub receiver:","impl Drop for GoLibraryHandle","impl Clone for GoLibraryHandle","pub fn open_Open(","pub fn open_error_Open(","pub fn open_copy_in_error_Open(")),
        "different actual raw Go string private pointer/error factory API")
    body=root.split("pub fn open_raw_string_error_Open(",1)[1].split("\n    }",1)[0]
    req(all(bad not in body for bad in ("Option<&[u8]>","from_utf8","Slice::<u8>")),
        "raw Go string factory must not claim nil byte-slice or UTF8")
    positions=[body.index(needle) for needle in ("self.ready = false;","let arg_0 = arg_0.to_vec();","let arg_2 = arg_2.to_vec();","let (receiver, error) =","self.ready = true;")]
    req(positions==sorted(set(positions)),"different actual ordered raw Go string copies and original call under poison")
    return raw_receipt,resource_raw,factory_raw

def validate_neutral_transcript(stdout,stderr):
    lines=stderr.decode("ascii").splitlines()
    req(stdout==b"" and stderr.endswith(b"\n") and lines==[
        "open 0 true Missing","open 1 false Other","caller false ff0080","key false ff0080","tag false ff0080",
        "length 3 3","first 255","caller changed false 4d0080","retained key false ff0080","retained tag false ff0080",
        "close true false","closed key true ","open 2 false nil","empty key false ","new tag false 00fe","length 0 2",
        "empty first 0","held key false ff0080","held tag false ff0080","new close true"],
        "different actual raw Go string bytes, byte length/first, empty and caller/snapshot independence")
    return {"actual_rows":len(lines),"actual_raw_go_string_bytes":True,"actual_invalid_utf8_and_nul":True,
        "actual_string_byte_length":True,"actual_empty_string_and_closed_nil_result":True,"actual_simultaneous_pointer_and_error":True,
        "actual_retained_caller_and_snapshot_ownership":True,"actual_explicit_close":True,"public_raw_pointer_or_clone":False}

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
    nd.run(proof,"actual-compiler-cli-emission",cli+["--initialized-library-resource-raw-string-input-error-factory","Open","--initialized-library-resource-method","RawKey","--initialized-library-resource-method","RawTag",
        "--initialized-library-resource-method","KeyLength","--initialized-library-resource-method","TagLength","--initialized-library-resource-method","First","--initialized-library-resource-method","Close","--out",emitted],work,go_env,timeout=900)
    req(emitted.is_dir() and emitted.resolve(strict=True)==emitted and nd.census(fixture)==fixture_before
        and nd.census(source)==source_census,"different actual CLI emitted output/source custody")
    census=nd.census(emitted);raw_receipt,resource_raw,factory_raw=validate_emission(nd,source_census,census,emitted)
    nd.emit(proof/"ACTUAL-GENERATED-NEUTRAL-PHYSICAL-CENSUS.json",census);nd.freeze(emitted)
    PHASE="actual_cli_explicit_byte_input_refusals"
    for tag,args,detail in [
        ("named-string",["--initialized-library-resource-raw-string-input-error-factory","NamedKey","--initialized-library-resource-method","RawKey"],"actual fixed scalar or explicitly copied raw Go string resource factory parameters"),
        ("byte-slice",["--initialized-library-resource-raw-string-input-error-factory","ByteKey","--initialized-library-resource-method","RawKey"],"actual fixed scalar or explicitly copied raw Go string resource factory parameters"),
        ("no-strings",["--initialized-library-resource-raw-string-input-error-factory","NoStrings","--initialized-library-resource-method","RawKey"],"explicit resource raw-string factory requires at least one actual string parameter"),
        ("bad-result",["--initialized-library-resource-raw-string-input-error-factory","BadResult","--initialized-library-resource-method","RawKey"],"actual fixed scalar factory with one unnamed local pointer and canonical error result"),
        ("dynamic-new",["--initialized-library-resource-raw-string-input-error-factory","Dynamic","--initialized-library-resource-method","RawKey"],"only exact initialized text-error roots"),
        ("unknown",["--initialized-library-resource-raw-string-input-error-factory","UnknownFactory","--initialized-library-resource-method","RawKey"],"only actual direct initialized text-error singleton or nil return"),
        ("mutation",["--initialized-library-resource-raw-string-input-error-factory","Mutated","--initialized-library-resource-method","RawKey"],"immutable returned singleton"),
        ("implicit-scalar",["--initialized-library-resource-error-factory","Open","--initialized-library-resource-method","RawKey"],"actual fixed scalar factory with one unnamed pointer result"),
        ("implicit-byte-copy",["--initialized-library-resource-byte-input-error-factory","Open","--initialized-library-resource-method","RawKey"],"actual fixed scalar or explicitly copied-byte resource factory parameters"),
        ("conflicting-factories",["--initialized-library-resource-raw-string-input-error-factory","Open","--initialized-library-resource-byte-input-error-factory","Open","--initialized-library-resource-method","RawKey"],"choose exactly one initialized library resource factory selector")]:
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
    nd.write(consumer/"src/bin/poison.rs",nd.raw(fixture/"poison.rs",INPUT_PINS["poison.rs"]))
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
    lib_meta,consumer_meta=packages["go2rust-output"],packages["initialized-library-consumer"]
    req(lib_meta["manifest_path"]==str(library/"Cargo.toml") and len(lib_meta["targets"])==1
        and lib_meta["targets"][0]["kind"]==["lib"] and lib_meta["targets"][0]["src_path"]==str(library/"src/lib.rs")
        and consumer_meta["manifest_path"]==str(consumer/"Cargo.toml"),"different actual local generated library / external crate target")
    BIN="initialized-library-consumer";POISON="poison"
    sources={BIN:str(consumer/"src/main.rs"),POISON:str(consumer/"src/bin/poison.rs")}
    req({r["name"]:r["src_path"] for r in consumer_meta["targets"]}==sources
        and all(r["kind"]==["bin"] for r in consumer_meta["targets"]),"different actual two fresh external Rust targets")
    library_links={str(library/p) for p in census if p.endswith(".rs")}
    linked=library_links|{sources[BIN]}
    profiles=[];built=[];poison_built=[];extern=None
    for mode in ("debug","release"):
        flags=["--release"] if mode=="release" else []
        events_raw,_=nd.run(proof,mode+"-build",[cargo,"build","--bins","--offline","--locked",
            "--message-format=json-render-diagnostics",*flags],consumer,env,timeout=600)
        events=[checked_json(line) for line in events_raw.splitlines()]
        arts=[e for e in events if e.get("reason")=="compiler-artifact" and e.get("manifest_path")==str(consumer/"Cargo.toml")]
        libs=[e for e in events if e.get("reason")=="compiler-artifact" and e.get("manifest_path")==str(library/"Cargo.toml")]
        req(len(arts)==2 and {e["target"]["name"] for e in arts}=={BIN,POISON}
            and all(e["executable"]==str(target/mode/e["target"]["name"]) and e["fresh"] is False for e in arts)
            and len(libs)==1 and libs[0]["target"]["kind"]==["lib"] and libs[0]["fresh"] is False,
            "different actual fresh external consumer and factory-poison compiler artifacts")
        rlibs=[Path(x) for x in libs[0]["filenames"] if x.endswith(".rlib")]
        req(len(rlibs)==1 and rlibs[0].is_file() and target/mode in rlibs[0].parents,"different linked actual generated library artifact")
        if mode=="debug":extern=rlibs[0]
        for name,records,tag in ((BIN,built,"generated"),(POISON,poison_built,"poison")):
            exe=target/mode/name
            dep=target/mode/(name+".d");dep_raw=nd.raw(dep)
            rules=[line for line in dep_raw.decode().splitlines() if line.startswith(str(exe)+": ")]
            req(len(rules)==1 and set(rules[0].split(": ",1)[1].split())==library_links|{sources[name]},
                "different actual external consumer and full generated library physical source links")
            nd.write(proof/(mode+"-"+tag+"-executable.d"),dep_raw)
            binary=nd.raw(exe);req(binary.startswith(b"\x7fELF"),"different actual external consumer ELF")
            binary_pin=nd.pin(binary);nd.write(proof/(mode+"-"+tag+"-elf"),binary)
            detached=work/(mode+"-"+tag+"-detached");detached.mkdir();rbin=detached/name
            nd.write(rbin,binary);rbin.chmod(0o500)
            records.append((mode,exe,binary_pin,dep_raw,detached,rbin))
    req(len(built)==2 and len(poison_built)==2 and extern is not None and nd.census(emitted)==census and nd.raw(emitted/"go2rust-initialized-library.json")==raw_receipt
        and nd.census(library)==census and nd.census(consumer)==consumer_before and nd.census(fixture)==fixture_before
        and nd.census(source)==source_census,"different exact native prerequisites after both external Rust builds")
    # Independent external rustc compile negatives are actual public
    # API consumers of the fresh linked debug library, not source matching.
    PHASE="actual_external_resource_handle_compile_negative_controls"
    negative=work/"negative-controls";negative.mkdir()
    for name,code in [("borrow","E0499")]:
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
    PHASE="actual_go_free_rust_only_factory_panic_poison_control"
    poison_profiles=[]
    for mode,exe,binary_pin,dep_raw,detached,rbin in poison_built:
        run_home=work/(mode+"-poison-home");run_tmp=work/(mode+"-poison-tmp");run_cwd=work/(mode+"-poison-cwd")
        for q in (run_home,run_tmp,run_cwd):q.mkdir()
        run_env={"PATH":str(empty),"HOME":str(run_home),"TMPDIR":str(run_tmp),"LC_ALL":"C","TZ":"UTC"}
        req(not shutil.which("go",path=run_env["PATH"]) and not shutil.which("cargo",path=run_env["PATH"])
            and set(x.name for x in detached.iterdir())=={POISON},"different detached factory originating panic control")
        stdout,stderr=nd.run(proof,mode+"-poison-run",[rbin],run_cwd,run_env)
        req(stdout==b"" and stderr==b"factory raw string division body\nfactory division panic true\nnext factory poisoned true\n",
            "different actual original factory body marker / division payload / next factory poison")
        req(nd.pin(nd.raw(rbin))==binary_pin and nd.pin(nd.raw(exe))==binary_pin and nd.census(emitted)==census
            and nd.census(library)==census and nd.census(consumer)==consumer_before and nd.census(fixture)==fixture_before
            and nd.census(source)==source_census,"different immutable actual factory poison source or executable")
        poison_profiles.append({"mode":mode,"binary":binary_pin,"dep_info":nd.pin(dep_raw),
            "actual_linked_rust_source_count":len(library_links|{sources[POISON]}),
            "stdout":nd.pin(stdout),"stderr":nd.pin(stderr),"actual_factory_body_marker_and_division_payload_next_poison":True})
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
    nd.emit(proof/"RESULT.json",{"schema":"typed-ir-ordinary-initialized-library-resource-factory-raw-string-actual-qualification/v1","status":"PASS",
        "ordinary_generated_library":True,"external_rust_consumer":True,"manual_hand_adapter":False,"actual_production_compiler":compiler_pin,"actual_cli_refusal_controls":10,
        "universal_equivalence":False,"actual_component_receipt":nd.pin(raw_receipt),"actual_resource_scope_receipt":nd.pin(resource_raw),"actual_resource_error_scope_receipt":nd.pin(factory_raw),"actual_external_compile_negative_controls":1,"actual_component_census":census,
        "actual_native_new_run_count":1,"prior_native_or_rust_reexecution":False,"expected_transcript_input":False,"profiles":profiles,"rust_only_poison_profiles":poison_profiles})

if __name__=="__main__":
    try:main()
    except (OSError,ValueError,KeyError,TypeError,IndexError,AttributeError,RuntimeError,subprocess.TimeoutExpired,zipfile.BadZipFile) as e:
        if PROOF is not None:
            (PROOF/"STOP.json").write_text(json.dumps({"phase":PHASE,"reason":str(e),"new_native_stage_started":NATIVE_STARTED,
                "prior_native_or_rust_reexecution":False},indent=2)+"\n")
        print("STOP: "+str(e),file=sys.stderr);sys.exit(1)
