#!/usr/bin/env python3
"""Fresh ordinary constant-return source/graph/IR/emitted Rust qualification.
No manual adapters, prior workload replay or expected output inputs.
"""
import argparse, hashlib, io, json, os, shutil, stat, subprocess, sys, tomllib, types, zipfile
from pathlib import Path

FIXTURE=Path("testdata/typed_ir/constant_early_return_atomic_startup_neutral")
HELPER=Path("scripts/verify/verify-neutral-owned-resource-lifecycle.py")
HELPER_SHA="e18915b375d7a9dc00cc88633880d46e59de0263811e1730f79a4a574c5f5139"
GO_PIN=(15434598,"d68b7abbc40d0844f673f6cf06ae3cded225c50437c6454fa37ef178d079fe65")
RUST_PIN=(656984,"bd1875234c27f9f0c9f9c700ade69f7e83d25e368f38407d32b4b0e2cbc2426d")
CARGO_PIN=(40754960,"6bbe4f5601b419b69ec2001b5e64c997770f620e1493ad7007b78e505457796f")
INPUT_PINS={
    "go.mod.txt":(44,"94c5f9f018e934b71f08d397b4d731305231f53b4d742c2254dd6b152325fa0b"),
    "main.go.txt":(369,"b7746bb51e8efa4e8488f34006494563a10254a4d2b7000f29bdbdfce60ac6d3"),
}
TEST_FILTER="^(TestTypedIRCheckedConstantEarlyReturnAtomicStartupOnlyActualEmit|TestTypedIRCheckedConstantEarlyReturnPlainArchiveKeepsExpansion)$"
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

# The earlier distinct ordinary control was already actually qualified.
# Preserve exact raw evidence; never re-enter its compiler or application.
PREVIOUS_ORDINARY=(3818304,"31be1ea9ffdbf78016f8cad3c49e8a3bd370a89fb4042a4bd82e3ea5b39006c6")
def retain_previous_ordinary_actual(nd,proof,archive):
    raw=nd.raw(archive,PREVIOUS_ORDINARY)
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        members=z.infolist();ix={m.filename:m for m in members}
        req(len(members)==len(ix)==89 and sum(m.file_size for m in members)==8822138,"different exact prior ordinary raw member count and expanded bytes")
        pins={}
        for name,row in ix.items():
            path=Path(name)
            req(name and not path.is_absolute() and path.as_posix()==name and ".." not in path.parts and "." not in path.parts
                and "\\" not in name and not row.is_dir() and not row.flag_bits&1 and stat.S_IFMT(row.external_attr>>16) in (0,stat.S_IFREG)
                and 0<=row.file_size<=128*1024*1024,"different exact ordinary prior raw member")
            data=z.read(row);req(len(data)==row.file_size,"different actual prior expanded member size");pins[name]=nd.pin(data)
        req(sha("".join(f"{n} {p['bytes']} {p['sha256']}\n" for n,p in sorted(pins.items())).encode())=="8fc3a07277663b5ee538d6ec9ef75e965ad74b48a2480f6397ce57334059f0b7",
            "different exact previous actual ordinary raw roster")
        result_raw=z.read(ix["RESULT.json"]);req(len(result_raw)==5342 and sha(result_raw)=="41a0eca97831055fc360d07d090edbbb68c87f20e7c8cb7471bfc1ee26d6659c","different exact prior actual RESULT")
        receipt=z.read(ix["actual-generated-neutral-crate.receipt.json"])
        req(len(receipt)==8018 and sha(receipt)=="a43d6229c51f20598ac9c97033136264fcde4bc08846daaf27b1d34b018ff194","different exact actual prior ordinary source receipt")
        result=checked_json(result_raw)
        req(result["schema"]=="typed-ir-ordinary-constant-return-actual-qualification/v1"
            and result["status"]=="PASS" and result["ordinary_generated_original_main"] is True
            and result["manual_hand_adapter"] is False and result["original_unreachable_tail_executed"] is False
            and result["actual_native_new_run_count"]==1 and result["prior_native_or_rust_reexecution"] is False
            and result["expected_transcript_input"] is False and len(result["profiles"])==2,
            "different exact prior actual ordinary qualification result")
        for name in ("actual-compiler-ordinary-emission","debug-build","release-build","native-build","native-run","debug-generated-run","release-generated-run"):
            req(checked_json(z.read(ix[name+".status.json"]))["exit"]==0,"different actual prior successful process status")
        req(z.read(ix["native-run.stdout"])==z.read(ix["debug-generated-run.stdout"])==z.read(ix["release-generated-run.stdout"])==b""
            and len(z.read(ix["native-run.stderr"]))==140
            and z.read(ix["native-run.stderr"])==z.read(ix["debug-generated-run.stderr"])==z.read(ix["release-generated-run.stderr"]),
            "different exact prior actual ordinary native/Rust observation streams")
    nd.write(proof/"RETAINED-PRIOR-ACTUAL-ORDINARY-PROOF.zip",raw)
    nd.emit(proof/"RETAINED-PRIOR-ACTUAL-ORDINARY-RAW-PINS.json",pins)
    nd.write(proof/"RETAINED-PRIOR-ACTUAL-ORDINARY-RESULT.json",result_raw)
    for name in ("RETAINED-PRIOR-ACTUAL-ORDINARY-PROOF.zip","RETAINED-PRIOR-ACTUAL-ORDINARY-RAW-PINS.json","RETAINED-PRIOR-ACTUAL-ORDINARY-RESULT.json"):
        (proof/name).chmod(0o400)

PREVIOUS_STARTUP_REFUSAL=(3818901,"b97ac3ec059f2287709e385d8a3e3f5295bdeacb4db2d90e508ea333073c0394")
def retain_previous_startup_refusal(nd,proof,archive):
    raw=nd.raw(archive,PREVIOUS_STARTUP_REFUSAL)
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        members=z.infolist();ix={m.filename:m for m in members}
        req(len(members)==len(ix)==17 and sum(m.file_size for m in members)==3843502,"different exact prior startup-only refusal raw roster")
        pins={}
        for name,row in ix.items():
            path=Path(name);req(name and not path.is_absolute() and path.as_posix()==name and ".." not in path.parts
                and "." not in path.parts and "\\" not in name and not row.is_dir() and not row.flag_bits&1
                and stat.S_IFMT(row.external_attr>>16) in (0,stat.S_IFREG) and 0<=row.file_size<=128*1024*1024,
                "different exact previous startup refusal archive member")
            data=z.read(row);req(len(data)==row.file_size,"different exact previous startup expanded member");pins[name]=nd.pin(data)
        req(sha("".join(f"{n} {p['bytes']} {p['sha256']}\n" for n,p in sorted(pins.items())).encode())=="21ceab1f7f01f11ce286f4d7941e36c6ea636e6e8d01f763ee3310e58fe8c88c",
            "different exact previous startup-only raw roster")
        stop=z.read(ix["STOP.json"]);status=z.read(ix["actual-compiler-ordinary-emission.status.json"])
        stdout=z.read(ix["actual-compiler-ordinary-emission.stdout"])
        req(len(stop)==238 and sha(stop)=="30a44c57b2ba4f15d6e5fcec78636513f76462de6f641bc4978e1f0e6c885e18"
            and checked_json(stop)["new_native_stage_started"] is False
            and len(status)==279 and sha(status)=="696f55301df2a56d3777eb5f1256fc0de86442ad024979b8dc54f1a6ff5a5b7a"
            and checked_json(status)["exit"]==1 and len(stdout)==416 and sha(stdout)=="a5a05cf554e76a929c51ffb056a9284a7ec91df68ec46ce93677c9c9a0f7a5f7"
            and b"typed-ir external package initialization not yet lowered: sync/atomic" in stdout
            and z.read(ix["actual-compiler-ordinary-emission.stderr"])==b""
            and not any(n.startswith("actual-generated-neutral-crate/") for n in ix),
            "different exact prior actual startup-only compiler source refusal with no generated crate or native")
        req(z.read(ix["RETAINED-PRIOR-ACTUAL-ORDINARY-PROOF.zip"])==nd.raw(proof/"RETAINED-PRIOR-ACTUAL-ORDINARY-PROOF.zip",PREVIOUS_ORDINARY)
            and z.read(ix["ACTUAL-NEUTRAL-SOURCE-CUSTODY.json"])==nd.raw(proof/"ACTUAL-NEUTRAL-SOURCE-CUSTODY.json"),
            "different exact prior actual source-only startup fixture or prior qualified ordinary raw evidence")
    nd.write(proof/"RETAINED-PREVIOUS-STARTUP-ONLY-SOURCE-REFUSAL.zip",raw)
    nd.emit(proof/"RETAINED-PREVIOUS-STARTUP-ONLY-SOURCE-REFUSAL-RAW-PINS.json",pins)
    (proof/"RETAINED-PREVIOUS-STARTUP-ONLY-SOURCE-REFUSAL.zip").chmod(0o400)
    (proof/"RETAINED-PREVIOUS-STARTUP-ONLY-SOURCE-REFUSAL-RAW-PINS.json").chmod(0o400)

def source_inputs(nd,repo,proof,work):
    fixture=repo/FIXTURE;req(fixture.resolve(strict=True)==fixture,"different exact fixture root")
    fixture_before=nd.census(fixture)
    req(fixture_before=={p:{"bytes":v[0],"sha256":v[1]} for p,v in INPUT_PINS.items()},
        "different complete exact ordinary constant-return source fixture roster")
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
    req(receipt["schema"]=="typed-ir-ordinary-atomic-startup-only-neutral-source-ir-emission/v1"
        and receipt["status"]=="checked_actual_ordinary_constant_tail_and_atomic_startup_only_import_no_runtime_operation"
        and receipt["runtime_executed"] is False and receipt["actual_checked_source_files"]==source_files
        and receipt["actual_atomic_startup_only_owners"]==1 and receipt["actual_atomic_runtime_owners"]==0
        and receipt["actual_atomic_runtime_uses"]==0,
        "different actual ordinary startup-only stock import vs runtime operation proof")
    row=receipt["actual_constant_return_ir"]
    source_raw=nd.raw(source/"main.go",INPUT_PINS["main.go.txt"])
    req(row["Status"]=="checked_actual_ordinary_constant_return_source_graph_ir_unreachable_tail"
        and row["TailUnreachable"] is True and row["TailOperationsEmitted"] is False
        and row["GoSHA256"]==sha(source_raw) and row["Instance"] and row["Declaration"]
        and len(row["UnreachableTail"])==1,
        "different exact actual ordinary checked startup-only unreachable source tail")
    spans=[row["Guard"],row["Return"],*row["UnreachableTail"]]
    for pin in spans:
        span=pin["Span"];start=span["Start"];end=span["End"]
        req(span["File"]==spans[0]["Span"]["File"] and type(start) is int and type(end) is int
            and 0<=start<end<=len(source_raw) and sha(source_raw[start:end])==pin["SHA256"],
            "different exact physical guard/return/unreachable atomic tail source span")
    req(census==receipt["actual_emitted_rust_files"] and "Cargo.toml" in census and "src/main.rs" in census
        and "go2rust-manifest.json" in census,"different complete actual ordinary emitted source census")
    return receipt,raw_receipt

def validate_neutral_transcript(stdout,stderr):
    req(stdout==b"" and stderr==b"before 9\nafter 9\n",
        "different exact startup-only import and unentered atomic call observations")
    return {"actual_rows":2,"actual_unreachable_tail_absent":True,"actual_atomic_runtime_operation_observed":False}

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

def retain_previous_startup_census_stop(nd,proof,archive):
    raw=nd.raw(archive,(7638488,"81b429fdefe828dbcb474e71ff4d9237790a9d529c38619cd4540447ba942ab2"))
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        members=z.infolist();ix={m.filename:m for m in members}
        req(len(members)==len(ix)==19 and sum(m.file_size for m in members)==7665014,"different exact previous startup census STOP roster")
        pins={}
        for name,row in ix.items():
            path=Path(name);req(name and not path.is_absolute() and path.as_posix()==name and ".." not in path.parts and "." not in path.parts and "\\" not in name and not row.is_dir() and not row.flag_bits&1 and stat.S_IFMT(row.external_attr>>16) in (0,stat.S_IFREG) and 0<=row.file_size<=128*1024*1024,"different prior regular archive member")
            data=z.read(row);req(len(data)==row.file_size,"different prior expanded size");pins[name]=nd.pin(data)
        req(sha("".join(f"{n} {p['bytes']} {p['sha256']}\n" for n,p in sorted(pins.items())).encode())=="e4703f9e1e1e8851d53504e93ca6615e089845b89fc98ef8bc4deb3445e2a046","different prior actual raw roster")
        stop=z.read(ix["STOP.json"]);status=z.read(ix["actual-compiler-ordinary-emission.status.json"]);stdout=z.read(ix["actual-compiler-ordinary-emission.stdout"])
        req(len(stop)==238 and sha(stop)=="30a44c57b2ba4f15d6e5fcec78636513f76462de6f641bc4978e1f0e6c885e18" and checked_json(stop)["new_native_stage_started"] is False
            and len(status)==279 and sha(status)=="ee772077ce1c2f973373312ca7ac24479c600370f0f97853fee3d564c49c7366" and checked_json(status)["exit"]==1
            and len(stdout)==506 and sha(stdout)=="5e1bca33ec1ebd93230a3ed39ae3eac1fabfd5c541ecc363dac7227eb0fc31b0"
            and b"different actual emitted file path src/go_memory_types.rs" in stdout and z.read(ix["actual-compiler-ordinary-emission.stderr"])==b""
            and not any(n.startswith("actual-generated-neutral-crate/") for n in ix),"different previous startup census refusal before any Rust/native")
        for name in ("RETAINED-PRIOR-ACTUAL-ORDINARY-PROOF.zip","RETAINED-PREVIOUS-STARTUP-ONLY-SOURCE-REFUSAL.zip","ACTUAL-NEUTRAL-SOURCE-CUSTODY.json"):
            req(z.read(ix[name])==nd.raw(proof/name),"different exact previous nested source/proof custody "+name)
    nd.write(proof/"RETAINED-PREVIOUS-STARTUP-CENSUS-STOP.zip",raw)
    nd.emit(proof/"RETAINED-PREVIOUS-STARTUP-CENSUS-STOP-RAW-PINS.json",pins)

def main():
    global PHASE,PROOF,NATIVE_STARTED
    p=argparse.ArgumentParser();p.add_argument("--repository",type=Path,required=True);p.add_argument("--evidence",type=Path,required=True);p.add_argument("--previous-ordinary-artifact",type=Path,required=True);p.add_argument("--previous-startup-refusal-artifact",type=Path,required=True);p.add_argument("--previous-startup-census-stop-artifact",type=Path,required=True)
    a=p.parse_args();repo=a.repository.resolve(strict=True);proof=a.evidence
    req(sys.platform=="linux" and os.uname().machine=="x86_64" and proof.is_absolute()
        and proof.parent.resolve(strict=True)==proof.parent and not os.path.lexists(proof),"different exact fresh neutral qualification host")
    proof.mkdir();PROOF=proof;work=proof.with_name(proof.name+"-work");work.mkdir()
    nd=load_helpers(repo)
    PHASE="retain_historical_actual_ordinary_control_without_execution"
    retain_previous_ordinary_actual(nd,proof,a.previous_ordinary_artifact)
    PHASE="authenticate_exact_current_ordinary_neutral_source"
    fixture,fixture_before,source,source_census=source_inputs(nd,repo,proof,work)
    PHASE="retain_previous_actual_startup_only_compiler_refusal_without_execution"
    retain_previous_startup_refusal(nd,proof,a.previous_startup_refusal_artifact)
    retain_previous_startup_census_stop(nd,proof,a.previous_startup_census_stop_artifact)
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
    PHASE="actual_current_ordinary_compiler_test_emits_checked_constant_return"
    emitted=proof/"actual-generated-neutral-crate"
    compiler_stdout,_=nd.run(proof,"actual-compiler-ordinary-emission",[go,"test","-buildvcs=false","-count=1","-v","./internal/compiler",
        "-run",TEST_FILTER],repo,dict(go_env,RG_CONSTANT_EARLY_RETURN_STARTUP_OUT=str(emitted)),timeout=900)
    req(all(compiler_stdout.count(b"--- PASS: "+name+b" ")==1 for name in (b"TestTypedIRCheckedConstantEarlyReturnAtomicStartupOnlyActualEmit",
        b"TestTypedIRCheckedConstantEarlyReturnPlainArchiveKeepsExpansion")),"different actual two focused source/IR test pass identities")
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
            "actual_checked_ordinary_atomic_startup_only_observations":True})
    req(nd.raw(proof/"RETAINED-PRIOR-ACTUAL-ORDINARY-PROOF.zip",PREVIOUS_ORDINARY)==nd.raw(a.previous_ordinary_artifact,PREVIOUS_ORDINARY),
        "different immutable retained prior actual ordinary source/runtime raw proof")
    nd.emit(proof/"RESULT.json",{"schema":"typed-ir-ordinary-atomic-startup-only-actual-qualification/v1","status":"PASS",
        "ordinary_generated_original_main":True,"manual_hand_adapter":False,"actual_atomic_runtime_operation_observed":False,"historical_ordinary_actual_proof_retained":True,"previous_startup_only_source_refusal_retained":True,"original_unreachable_tail_executed":False,
        "universal_equivalence":False,"actual_component_receipt":nd.pin(raw_receipt),"actual_component_census":census,
        "actual_native_new_run_count":1,"prior_native_or_rust_reexecution":False,"expected_transcript_input":False,"profiles":profiles})

if __name__=="__main__":
    try:main()
    except (OSError,ValueError,KeyError,TypeError,IndexError,AttributeError,RuntimeError,subprocess.TimeoutExpired,zipfile.BadZipFile) as e:
        if PROOF is not None:
            (PROOF/"STOP.json").write_text(json.dumps({"phase":PHASE,"reason":str(e),"new_native_stage_started":NATIVE_STARTED,
                "prior_native_or_rust_reexecution":False},indent=2)+"\n")
        print("STOP: "+str(e),file=sys.stderr);sys.exit(1)
