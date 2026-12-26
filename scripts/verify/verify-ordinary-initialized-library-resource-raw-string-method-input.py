#!/usr/bin/env python3
"""Fresh production initialized-library CLI raw Go string receiver input qualification.
No manual adapters, prior workload replay or expected output inputs.
"""
import argparse, hashlib, io, json, os, re, shutil, stat, subprocess, sys, time, tomllib, types, zipfile
from pathlib import Path

FIXTURE=Path("testdata/typed_ir/ordinary_initialized_library_resource_raw_string_method_input")
HELPER=Path("scripts/verify/verify-neutral-owned-resource-lifecycle.py")
HELPER_SHA="e18915b375d7a9dc00cc88633880d46e59de0263811e1730f79a4a574c5f5139"
GO_PIN=(15434598,"d68b7abbc40d0844f673f6cf06ae3cded225c50437c6454fa37ef178d079fe65")
RUST_PIN=(656984,"bd1875234c27f9f0c9f9c700ade69f7e83d25e368f38407d32b4b0e2cbc2426d")
CARGO_PIN=(40754960,"6bbe4f5601b419b69ec2001b5e64c997770f620e1493ad7007b78e505457796f")
INPUT_PINS={
    "go.mod.txt":(58,"9fab3120d274eb21dc67dc64a239fec3c817b9ebaa26049836652e6020489214"),
    "lib/lib.go.txt":(991,"307cb21b0bb3f9069a28857caa329de44527ffcf32755cb06dcc34542453e372"),
    "cmd/consumer/main.go.txt":(1125,"0861faf130a027e49bbf576563046a9a5120f3047643cf4fec8f1f3d126d82c0"),
    "consumer.rs":(1401,"2b1a3a06a4989276e51398af01a59d7286ba5d7de69d5696ac20c05969f76b12"),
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
    names=["Open","Put","Match","Key","Tag","Revision"]
    req(plan["Schema"]=="go2rust-ordinary-initialized-library/v1"
        and plan["Status"]=="actual_checked_resource_session_emission_not_executed"
        and plan["Package"]=="example.org/resourcerawstringmethodinputs/lib"
        and [row["Name"] for row in plan["Exports"]]==names
        and [row.get("PointerErrorPair",False) for row in plan["Exports"]]==[True,False,False,False,False,False]
        and [row.get("StringInputParameters",[]) for row in plan["Exports"]]==[[0],[0,2],[0,1],[],[],[]]
        and all(not row.get("ByteInputParameters") for row in plan["Exports"])
        and all(not row.get("ByteSnapshot",False) for row in plan["Exports"])
        and [row.get("RawStringResult",False) for row in plan["Exports"]]==[False,True,False,True,True,False]
        and all(not row.get("ByteErrorTuple",False) for row in plan["Exports"])
        and plan["ResourceHandle"] is True and len(set(plan["InitPackages"]))==1
        and plan["PublicRawGeneratedFunctions"] is False and plan["ConcurrentSession"] is False and plan["RetryAfterFailure"] is False,
        "different actual selected raw Go string factory and receiver API roots")
    req(resource["Schema"]=="go2rust-ordinary-initialized-library-resource/v7"
        and resource["Status"]=="actual_checked_raw_string_input_local_pointer_error_factory_and_copied_string_receiver_emission_not_executed"
        and resource["Package"]==plan["Package"] and resource["Nominal"]=="Record"
        and [resource["Factory"],*resource["Methods"]]==plan["Exports"]
        and resource["InitPackages"]==plan["InitPackages"]
        and all(resource[k] is True for k in ("PrivateGoPointerCarrier","BorrowsInitializedSession","PreservesNilPointer","ActualPointerReceiverCopies","PreservesPointerAndError",
            "IndependentFactoryRawStringInputCopies","FactoryRawStringBytes","OwnedRawStringResults","IndependentMethodRawStringInputCopies"))
        and all(resource[k] is False for k in ("PublicRawGoPointer","PublicClone","ImplicitCloseOnDrop","UniqueGoAliasClaim","ConcurrentSession","RetryAfterFailure"))
        and not resource.get("IndependentFactoryByteInputCopies",False) and not resource.get("PreservesFactoryInputNilEmpty",False),
        "different actual independent raw string input factory resource contract")
    req(factory["Schema"]=="go2rust-initialized-library-resource-factory-error-result/v3"
        and factory["Factory"]==resource["Factory"] and factory["Package"]==resource["Package"] and factory["Nominal"]=="Record"
        and len(factory["Returns"])==2
        and [(r["Package"],r["Variable"]) for r in factory["SingletonRoots"]]==[(plan["Package"],"Missing")]
        and all(factory[k] is True for k in ("PreservesSimultaneousPointerAndError","PreservesNilPointer","ActualErrorIdentity","PrivateGoPointerCarrier","BorrowsInitializedSession",
            "IndependentFactoryRawStringInputCopies","FactoryRawStringBytes"))
        and all(factory[k] is False for k in ("PublicRawGoErrors","PublicRawGoPointer"))
        and not factory.get("IndependentFactoryByteInputCopies",False) and not factory.get("PreservesFactoryInputNilEmpty",False),
        "different actual checked raw string factory result membership")
    root_ids={r["Variable"]:r["Symbol"] for r in factory["SingletonRoots"]}
    req(sorted(r["Root"] for r in factory["Returns"])==sorted([0,root_ids["Missing"]]),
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
            "receiver: crate::go_memory::Ptr<","pub fn open_raw_string_error_Open(","arg_0: &[u8]",
            "let arg_0 = arg_0.to_vec();","-> (Option<GoLibraryHandle<'_>>, Option<GoLibraryErrorClass>)",
            "let (receiver, error) =","error.go_equal(","receiver.is_nil()","(handle, error)","self.ready = false;",
            "pub fn raw_string_in_Put(&mut self, arg_0: &[u8], arg_1: i64, arg_2: &[u8]) -> Vec<u8> {",
            "pub fn raw_string_in_Match(&mut self, arg_0: &[u8], arg_1: &[u8]) -> bool {","pub fn raw_string_Key(","pub fn raw_string_Tag(","pub fn call_Revision("))
        and all(bad not in root for bad in ("pub receiver:","impl Drop for GoLibraryHandle","impl Clone for GoLibraryHandle","pub fn open_Open(","pub fn open_error_Open(","pub fn open_copy_in_error_Open(")),
        "different actual raw Go string private pointer/error factory API")
    body=root.split("pub fn open_raw_string_error_Open(",1)[1].split("\n    }",1)[0]
    req(all(bad not in body for bad in ("Option<&[u8]>","from_utf8","Slice::<u8>")),
        "raw Go string factory must not claim nil byte-slice or UTF8")
    positions=[body.index(needle) for needle in ("self.ready = false;","let arg_0 = arg_0.to_vec();","let (receiver, error) =","self.ready = true;")]
    req(positions==sorted(set(positions)),"different actual ordered raw Go string copies and original call under poison")
    for method,second in (("Put","arg_2"),("Match","arg_1")):
        body=root.split("pub fn raw_string_in_"+method+"(",1)[1].split("\n    }",1)[0]
        seq=[body.index(x) for x in ("self.session.ready = false;","let arg_0 = arg_0.to_vec();",
            "let "+second+" = "+second+".to_vec();","let result = ","self.session.ready = true;")]
        req(seq==sorted(set(seq)) and "self.receiver.clone()" in body and
            all(x not in body for x in ("from_utf8","result.is_nil()","result.to_vec()")),
            "different independent ordered raw Go string method input copies under poison")
    return raw_receipt,resource_raw,factory_raw

def validate_neutral_transcript(stdout,stderr):
    lines=stderr.decode("ascii").splitlines()
    req(stdout==b"" and stderr.endswith(b"\n") and lines==[
        "put old d600f1 key 906d00ff tag 906d00ff revision 17",
        "caller 336d00ff old 4400f1 retained 906d00ff 906d00ff",
        "match true false","replace old 906d00ff keylen 0 tag 8200fd revision 22",
        "after 820011 held 905500ff tag 8200fd","match empty true false",
        "copy 6600fd retained 8200fd original old 4400f1"],
        "different actual independent raw string receiver input and result ownership")
    return {"actual_rows":len(lines),"actual_raw_go_string_method_inputs":True,"actual_invalid_utf8_and_nul":True,
        "actual_plain_and_alias_string_parameters":True,"actual_empty_string_input":True,
        "actual_same_borrow_two_input_positions":True,"actual_caller_and_returned_vector_independence":True,
        "actual_go_string_equality":True,"public_raw_pointer_or_clone":False}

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
    nd.run(proof,"actual-compiler-cli-emission",cli+["--initialized-library-resource-raw-string-input-error-factory","Open",
        "--initialized-library-resource-method","Put","--initialized-library-resource-method","Match",
        "--initialized-library-resource-method","Key","--initialized-library-resource-method","Tag",
        "--initialized-library-resource-method","Revision","--out",emitted],work,go_env,timeout=900)
    req(emitted.is_dir() and emitted.resolve(strict=True)==emitted and nd.census(fixture)==fixture_before
        and nd.census(source)==source_census,"different actual CLI emitted output/source custody")
    census=nd.census(emitted);raw_receipt,resource_raw,factory_raw=validate_emission(nd,source_census,census,emitted)
    nd.emit(proof/"ACTUAL-GENERATED-NEUTRAL-PHYSICAL-CENSUS.json",census);nd.freeze(emitted)
    PHASE="actual_cli_raw_string_method_input_refusals"
    for tag,args,detail in [
        ("named-input",["--initialized-library-resource-raw-string-input-error-factory","Open","--initialized-library-resource-method","NamedInput"],"actual fixed scalar or explicitly copied raw Go string pointer receiver parameters"),
        ("mixed-input",["--initialized-library-resource-raw-string-input-error-factory","Open","--initialized-library-resource-method","Mixed"],"actual fixed scalar or explicitly copied raw Go string pointer receiver parameters"),
        ("byte-output",["--initialized-library-resource-raw-string-input-error-factory","Open","--initialized-library-resource-method","ByteOutput"],"raw Go string input method requires fixed scalar or single raw Go string result"),
        ("non-opt-in",["--initialized-library-resource-error-factory","ScalarOpen","--initialized-library-resource-method","Put"],"actual fixed scalar or explicitly copied-byte direct pointer receiver parameters"),
        ("byte-error-method",["--initialized-library-resource-raw-string-input-error-factory","Open","--initialized-library-resource-method","Key","--initialized-library-resource-byte-error-method","ErrorOutput"],"actual fixed scalar or explicitly copied-byte direct pointer receiver parameters")]:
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
    lib_meta,consumer_meta=packages["go2rust-output"],packages["initialized-library-consumer"]
    req(lib_meta["manifest_path"]==str(library/"Cargo.toml") and len(lib_meta["targets"])==1
        and lib_meta["targets"][0]["kind"]==["lib"] and lib_meta["targets"][0]["src_path"]==str(library/"src/lib.rs")
        and consumer_meta["manifest_path"]==str(consumer/"Cargo.toml"),"different actual local generated library / external crate target")
    BIN="initialized-library-consumer"
    sources={BIN:str(consumer/"src/main.rs")}
    req({r["name"]:r["src_path"] for r in consumer_meta["targets"]}==sources
        and all(r["kind"]==["bin"] for r in consumer_meta["targets"]),"different actual single fresh external Rust target")
    library_links={str(library/p) for p in census if p.endswith(".rs")}
    linked=library_links|{sources[BIN]}
    profiles=[];built=[]
    for mode in ("debug","release"):
        flags=["--release"] if mode=="release" else []
        events_raw,_=nd.run(proof,mode+"-build",[cargo,"build","--bins","--offline","--locked",
            "--message-format=json-render-diagnostics",*flags],consumer,env,timeout=600)
        events=[checked_json(line) for line in events_raw.splitlines()]
        arts=[e for e in events if e.get("reason")=="compiler-artifact" and e.get("manifest_path")==str(consumer/"Cargo.toml")]
        libs=[e for e in events if e.get("reason")=="compiler-artifact" and e.get("manifest_path")==str(library/"Cargo.toml")]
        req(len(arts)==1 and {e["target"]["name"] for e in arts}=={BIN}
            and all(e["executable"]==str(target/mode/e["target"]["name"]) and e["fresh"] is False for e in arts)
            and len(libs)==1 and libs[0]["target"]["kind"]==["lib"] and libs[0]["fresh"] is False,
            "different actual fresh external raw string method input consumer compiler artifacts")
        rlibs=[Path(x) for x in libs[0]["filenames"] if x.endswith(".rlib")]
        req(len(rlibs)==1 and rlibs[0].is_file() and target/mode in rlibs[0].parents,"different linked actual generated library artifact")
        for name,records,tag in ((BIN,built,"generated"),):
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
    req(len(built)==2 and nd.census(emitted)==census and nd.raw(emitted/"go2rust-initialized-library.json")==raw_receipt
        and nd.census(library)==census and nd.census(consumer)==consumer_before and nd.census(fixture)==fixture_before
        and nd.census(source)==source_census,"different exact native prerequisites after both external Rust builds")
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
    nd.emit(proof/"RESULT.json",{"schema":"typed-ir-ordinary-initialized-library-resource-raw-string-method-input-actual-qualification/v1","status":"PASS",
        "ordinary_generated_library":True,"external_rust_consumer":True,"manual_hand_adapter":False,"actual_production_compiler":compiler_pin,"actual_cli_refusal_controls":5,
        "universal_equivalence":False,"actual_component_receipt":nd.pin(raw_receipt),"actual_resource_scope_receipt":nd.pin(resource_raw),"actual_resource_error_scope_receipt":nd.pin(factory_raw),"actual_component_census":census,
        "actual_native_new_run_count":1,"prior_native_or_rust_reexecution":False,"expected_transcript_input":False,"profiles":profiles})

if __name__=="__main__":
    try:main()
    except (OSError,ValueError,KeyError,TypeError,IndexError,AttributeError,RuntimeError,subprocess.TimeoutExpired,zipfile.BadZipFile) as e:
        if PROOF is not None:
            (PROOF/"STOP.json").write_text(json.dumps({"phase":PHASE,"reason":str(e),"new_native_stage_started":NATIVE_STARTED,
                "prior_native_or_rust_reexecution":False},indent=2)+"\n")
        print("STOP: "+str(e),file=sys.stderr);sys.exit(1)
