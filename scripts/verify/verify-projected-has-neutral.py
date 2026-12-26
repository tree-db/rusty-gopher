#!/usr/bin/env python3
"""Fresh bounded neutral projected Has qualification.
Actual compiler-emitted owner/child methods and selected singleton init; explicit
hand construction, retirement, lower result boundary and observation driver.
No original neutral main emission, TreeDB storage claim, or old workload replay.
"""
import argparse, hashlib, io, json, os, shutil, stat, subprocess, sys, tomllib, types, zipfile
from pathlib import Path

FIXTURE=Path("testdata/typed_ir/projected_has_neutral")
HELPER=Path("scripts/verify/verify-neutral-owned-resource-lifecycle.py")
HELPER_SHA="e18915b375d7a9dc00cc88633880d46e59de0263811e1730f79a4a574c5f5139"
GO_PIN=(15434598,"d68b7abbc40d0844f673f6cf06ae3cded225c50437c6454fa37ef178d079fe65")
RUST_PIN=(656984,"bd1875234c27f9f0c9f9c700ade69f7e83d25e368f38407d32b4b0e2cbc2426d")
CARGO_PIN=(40754960,"6bbe4f5601b419b69ec2001b5e64c997770f620e1493ad7007b78e505457796f")
INPUT_PINS={
    "go.mod.txt":(42,"83c9d5f1e8457a41dfa3f75e9b608e919bdfcef2ea4a3dc9ce8ba639ca2ea98a"),
    "lookup/lookup.go.txt":(1693,"c5a4e140e660d9b9401d8f7fcdf15cdd4c70021f2d7d37c953c29ace550c0361"),
    "gate/gate.go.txt":(855,"a0faf370a49716086e9eb7abbcff2b0cd2b6a16c9ea8981d08a632cf95a78da3"),
    "cmd/probe/main.go.txt":(1023,"a51f3a50b22bec20b55542e6121d379641a17ceaaf7d554766dabf076474947f"),
    "source-custody.json":(7953,"8453cea45e8dda8ee850042663e01b62ea2476428fce6088c776ec551755bbc9"),
    "neutral_hand.rs":(1884,"33e7b9896769cb62fbec97f0513d0b62fee41ff28400a03a755254d69f7da2ba"),
    "neutral_driver.rs":(3477,"81a298a2571fe3da1acccdf9fcfe52dffe19fd79a7df1879e792ffaac6998f2f"),
}
PREVIOUS_STOP_ZIP=(17811,"d0b24249c2507ff81c82635cff69bc5e4c6ec35fed51632ebeb5201ba9e98ded")
PREVIOUS_STOP_MEMBERS={
    "ACTUAL-NEUTRAL-SOURCE-CUSTODY.json":(1534,"9164db7a7e32111198b1d2ee3575a248cd693b95522e632ae941a25d9591ba28"),
    "ACTUAL-PRIOR-NEUTRAL-COMPILER-STOP-CUSTODY.json":(336,"3ac76cc8f1718f8358259f83136efb3db6277ea00349bd3908990f86e6230de8"),
    "RETAINED-THIRD-NEUTRAL-COMPILER-STOP.zip":(13704,"72a7fe7f574684669dac65a622d046f003dcd7f572fc306e333a982af8ec53c9"),
    "STOP.json":(237,"a044790c5914e3e9b28b6e6e3d2744f6f36a240e5a6ce50261e7ad3d7dbbbfe7"),
    "actual-compiler-projected-emission.request.json":(1422,"9e1d7d0b3b8afeae738837eb912b321098d16ec5b00dfb70db8da41d340a7ec2"),
    "actual-compiler-projected-emission.status.json":(279,"753aa05bca546339518d5063b49f8c4348e3871bc336869c6fac0573c7e5dcae"),
    "actual-compiler-projected-emission.stderr":(0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"),
    "actual-compiler-projected-emission.stdout":(538,"90b3969e467e83933a08472a3ed5c015b707cd9bdfbef4163efb1573b74d38dd"),
    "go-effective-env.request.json":(1477,"8ad762812f4b1dfed2413c8836d206d2a42f06ec11765b1d80925e824a9f5c19"),
    "go-effective-env.status.json":(275,"20654eb4ea4d4aaa408dea7f4941732084063e0b7161128ad2d3b3ce359435fd"),
    "go-effective-env.stderr":(0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"),
    "go-effective-env.stdout":(676,"06de08b24cbf41ddfa25ee65065ccb328a582242fe0f149b5fe20e47e4c8f92a"),
    "go-telemetry-off.request.json":(1132,"b9ff47129199bd4eda0050cda27031a6b60a3edc5e857092c1c4f1d4fb478bc6"),
    "go-telemetry-off.status.json":(273,"7178390c8ee61aa835eb972ec873da84734ede25723ff19af9391d2e58bd23d5"),
    "go-telemetry-off.stderr":(0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"),
    "go-telemetry-off.stdout":(0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"),
}
RECEIPT="go2rust-projected-has-neutral-emission.json"
BIN="projected_has_neutral"
TEST_FILTER="^TestTypedIRProjectedHasNeutralActualSource$/^actual-ordinary-q-p-projection$"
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

# Held neutral projected Has host helper; actual renderer invocation pending.
# Reuses only generic process/census helpers from the existing exact verifier,
# never its old main, retained native oracle, or old fixture executable.

def validate_neutral_transcript(stdout,stderr):
    req(stdout==b"","neutral original println must not use stdout")
    rows=stderr.decode("ascii").splitlines()
    labels=("nil","open","nil-key","empty-key","live","pointer","other-flag",
        "tombstone","mixed","missing","other","binary-hit","binary-reversed-miss","close","closed","repeated-close")
    req(stderr.endswith(b"\n") and len(rows)==len(labels),"different actual neutral transcript extent")
    tokens=[]
    for label,row in zip(labels,rows):
        parts=row.split(" ")
        req(parts[0]==label and all(x in {"true","false"} for x in parts[1:]),
            "different actual neutral transcript role/typed bool row")
        tokens.append(tuple(x=="true" for x in parts[1:]))
    ordinary_live=(True,True,False,False,False)
    ordinary_absent=(False,True,False,False,False)
    closed=(False,False,True,False,False)
    other=(False,False,False,False,True)
    want=(closed,(True,),ordinary_live,ordinary_live,ordinary_live,ordinary_live,
        ordinary_live,ordinary_absent,ordinary_absent,ordinary_absent,other,ordinary_live,ordinary_absent,(True,),closed,(True,))
    req(tuple(tokens)==want,"different original neutral owner/flags/singleton semantics")
    return {"actual_rows":len(rows),"actual_labels":list(labels),"exact_closed_missing_other_identity":True,
        "raw_flags_observer_cases":5,"scope":"neutral_generated_owner_child_methods_only_not_TreeDB_storage"}

def run_new_neutral_native_reference(nd,proof,go,source,go_env,source_census):
    """Only after current genuine compiler output; exactly one new native run."""
    req(nd.census(source)==source_census,"different actual neutral Go fixture before native build")
    binary=proof/"neutral-native"
    nd.run(proof,"native-build",[go,"build","-p=2","-trimpath","-buildvcs=false","-mod=readonly",
        "-o",binary,"./cmd/probe"],source,go_env,timeout=600)
    native_pin=nd.pin(nd.raw(binary))
    detached=proof/"neutral-native-detached";detached.mkdir()
    native=detached/binary.name;nd.write(native,nd.raw(binary));native.chmod(0o500)
    home=proof/"neutral-native-home";tmp=proof/"neutral-native-tmp";cwd=proof/"neutral-native-cwd"
    for path in (home,tmp,cwd):path.mkdir()
    runtime_env={"PATH":"/usr/bin:/bin","HOME":str(home),"TMPDIR":str(tmp),"LC_ALL":"C","TZ":"UTC"}
    req(set(p.name for p in detached.iterdir())=={binary.name},"unexpected actual neutral native detached input")
    try:
        stdout,stderr=nd.run(proof,"native-run",[native],cwd,runtime_env,timeout=120)
    finally:
        req(nd.pin(nd.raw(native))==native_pin and nd.pin(nd.raw(binary))==native_pin
            and nd.census(source)==source_census,"different immutable neutral native/source custody")
    observed=validate_neutral_transcript(stdout,stderr)
    nd.emit(proof/"ACTUAL-NEUTRAL-NATIVE-OBSERVATION.json",{"binary":native_pin,"stdout":nd.pin(stdout),
        "stderr":nd.pin(stderr),"observed":observed,"new_native_process_count":1,
        "prior_native_or_rust_reexecution":False,"expected_transcript_input":False})
    return stdout,stderr

def retain_exact_previous_compiler_stop(nd,proof,path):
    raw=nd.raw(path,PREVIOUS_STOP_ZIP)
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        rows=z.infolist()
        req(len(rows)==len(PREVIOUS_STOP_MEMBERS) and {x.filename for x in rows}==set(PREVIOUS_STOP_MEMBERS),
            "different exact previous compiler-stop raw member roster")
        values={}
        for x in rows:
            n=x.filename;pin=PREVIOUS_STOP_MEMBERS[n];mode=x.external_attr>>16
            req(not x.is_dir() and not (x.flag_bits&1) and stat.S_IFMT(mode) in (0,stat.S_IFREG)
                and x.file_size==pin[0],"different exact previous compiler-stop regular member")
            b=z.read(x)
            req((len(b),sha(b))==pin,"different exact previous compiler-stop member bytes")
            values[n]=b
    stop=checked_json(values["STOP.json"]);status=checked_json(values["actual-compiler-projected-emission.status.json"])
    req(stop=={"phase":"actual_current_compiler_test_emits_two_original_projected_methods",
        "reason":"failed actual process actual-compiler-projected-emission","new_native_stage_started":False,
        "prior_native_or_rust_reexecution":False} and status["exit"]==1
        and not values["actual-compiler-projected-emission.stderr"]
        and b"actual canonical stock assets: missing actual runtime target constant receipt" in values["actual-compiler-projected-emission.stdout"],
        "different actual measured prior test compile refusal")
    prior_stop=checked_json(values["ACTUAL-PRIOR-NEUTRAL-COMPILER-STOP-CUSTODY.json"])
    req(prior_stop["archive"]==nd.pin(values["RETAINED-THIRD-NEUTRAL-COMPILER-STOP.zip"])
        and prior_stop["unique_members"]==16 and prior_stop["actual_prior_test_exit"]==1
        and prior_stop["actual_prior_test_body_ran"] is True
        and prior_stop["actual_prior_source_emitted"] is False and prior_stop["actual_prior_cargo_started"] is False
        and prior_stop["actual_prior_native_started"] is False,"different exact nested third measured compiler STOP custody")
    nd.write(proof/"RETAINED-FIRST-FRESH-PR-NEUTRAL-COMPILER-STOP.zip",raw)
    nd.emit(proof/"ACTUAL-PRIOR-NEUTRAL-COMPILER-STOP-CUSTODY.json",{"archive":nd.pin(raw),
        "unique_members":len(values),"actual_prior_test_exit":1,"actual_prior_test_body_ran":True,"actual_prior_source_emitted":False,
        "actual_prior_cargo_started":False,"actual_prior_native_started":False})
    return values

def source_inputs(nd,repo,proof,work):
    fixture=repo/FIXTURE
    req(fixture.resolve(strict=True)==fixture,"different exact fixture root")
    fixture_before=nd.census(fixture)
    req(fixture_before=={p:{"bytes":v[0],"sha256":v[1]} for p,v in INPUT_PINS.items()},
        "different complete exact neutral source/hand fixture roster")
    custody=checked_json(nd.raw(fixture/"source-custody.json",INPUT_PINS["source-custody.json"]))
    req(custody["schema"]=="go2rust-neutral-projected-has-source-custody/v1"
        and custody["module"]=="example.test/ownedprobe" and custody["entry"]=="./cmd/probe",
        "different exact neutral source custody identity")
    source=work/"neutral-go";source.mkdir()
    source_files={}
    for row in custody["files"]:
        rel=row["path"];fp=row["fixture_path"]
        req(rel in {"go.mod","lookup/lookup.go","gate/gate.go","cmd/probe/main.go"} and rel not in source_files
            and fp==rel+".txt" and (row["bytes"],row["sha256"])==INPUT_PINS[fp],
            "different exact closed neutral source manifest row")
        raw=nd.raw(fixture/fp,INPUT_PINS[fp]);nd.write(source/rel,raw);source_files[rel]=nd.pin(raw)
    req(len(source_files)==4 and nd.census(source)==source_files,"different actual native source copy")
    nd.emit(proof/"ACTUAL-NEUTRAL-SOURCE-CUSTODY.json",{"fixture":fixture_before,"source":source_files})
    nd.freeze(source)
    return fixture,fixture_before,source,source_files

def validate_emission(nd,fixture,census,emitted):
    raw_receipt=nd.raw(emitted/RECEIPT);receipt=checked_json(raw_receipt)
    req(receipt["schema"]=="go2rust-neutral-projected-has-actual-emission/v1"
        and receipt["status"]=="actual_checked_two_original_methods_emitted_neutral_test_driver_not_executed"
        and receipt["generated_original_main"] is False
        and receipt["explicit_hand_construction_and_retirement"] is True
        and receipt["explicit_hand_observation_driver"] is True
        and receipt["explicit_hand_lower_projected_result"] is True
        and receipt["original_unentered_effects_executed"] is False
        and receipt["rust_executed_by_compiler_test"] is False and receipt["universal_equivalence"] is False
        and receipt["canonical_stock_scope"]=="exact_selected_canonical_errors_New_embedded_runtime_only_no_full_ordinary_stock_assets"
        and receipt["full_ordinary_stock_assets"] is False,
        "different actual neutral component emission authority")
    req(isinstance(receipt["actual_generated_owner"],dict) and receipt["actual_generated_owner"]
        and isinstance(receipt["actual_generated_child"],dict) and receipt["actual_generated_child"]
        and isinstance(receipt["actual_missing_identity_comparison"],dict) and receipt["actual_missing_identity_comparison"]
        and len(receipt["actual_selected_original_singleton_roots"])==3,
        "missing actual generated owner/child/source singleton evidence")
    source_rows={r["path"]:r for r in receipt["actual_checked_source_files"]}
    req(len(source_rows)==len(receipt["actual_checked_source_files"]),"duplicate actual checked source path")
    for rel in ("lookup/lookup.go","gate/gate.go","cmd/probe/main.go"):
        row=source_rows[rel]
        req((row["bytes"],row["sha256"])==INPUT_PINS[rel+".txt"] and row["role"]=="actual_checked_go_source",
            "different actual checked original neutral source bytes")
    rows={r["path"]:r for r in receipt["physical_emitted_files"]}
    req(len(rows)==len(receipt["physical_emitted_files"]) and set(rows)==set(census)-{RECEIPT},
        "different complete actual component physical receipt census")
    allowed={"compiler_runtime","compiler_runtime_license",
        "explicit_hand_neutral_asset","compiler_generated_selected_original_source",
        "compiler_generated_selected_type_layouts","compiler_generated_explicit_neutral_hand_driver_bridge",
        "neutral_component_cargo_manifest","neutral_component_cargo_lock"}
    for path,row in rows.items():
        req(set(row)=={"path","sha256","bytes","role"} and row["role"] in allowed
            and nd.pin(nd.raw(emitted/path))==census[path]=={"bytes":row["bytes"],"sha256":row["sha256"]},
            "different actual physical emitted component row")
    exact_roles={"Cargo.toml":"neutral_component_cargo_manifest","Cargo.lock":"neutral_component_cargo_lock",
        "src/main.rs":"compiler_generated_explicit_neutral_hand_driver_bridge",
        "src/go/gate/gate.rs":"compiler_generated_selected_original_source",
        "src/go/lookup/lookup.rs":"compiler_generated_selected_original_source",
        "src/go_memory_types.rs":"compiler_generated_selected_type_layouts",
        "src/neutral_hand.rs":"explicit_hand_neutral_asset","src/neutral_driver.rs":"explicit_hand_neutral_asset",
        "LICENSE-Go":"compiler_runtime_license","PATENTS-Go":"compiler_runtime_license"}
    req(all(rows[p]["role"]==role for p,role in exact_roles.items()),"different actual physical generated source/hand role")
    req({p for p,r in rows.items() if r["role"]=="compiler_generated_selected_original_source"}
        =={"src/go/gate/gate.rs","src/go/lookup/lookup.rs"}
        and {p for p,r in rows.items() if r["role"]=="explicit_hand_neutral_asset"}
        =={"src/neutral_hand.rs","src/neutral_driver.rs"},"different actual selected generated method/hand source roster")
    for name in ("neutral_hand.rs","neutral_driver.rs"):
        req(nd.raw(emitted/"src"/name)==nd.raw(fixture/name,INPUT_PINS[name]),"different actual emitted explicit hand bytes")
    manifest=tomllib.loads(nd.raw(emitted/"Cargo.toml").decode("utf-8"))
    req(manifest=={"package":{"name":BIN,"version":"0.0.0","edition":"2021","autobins":False},
        "bin":[{"name":BIN,"path":"src/main.rs"}]},
        "different exact emitted neutral one-bin no-dependency Cargo manifest")
    lock=tomllib.loads(nd.raw(emitted/"Cargo.lock").decode("utf-8"))
    req(lock=={"version":4,"package":[{"name":BIN,"version":"0.0.0"}]},"different actual neutral locked no-dependency closure")
    return receipt,raw_receipt

def main():
    global PHASE,PROOF,NATIVE_STARTED
    p=argparse.ArgumentParser();p.add_argument("--repository",type=Path,required=True);p.add_argument("--evidence",type=Path,required=True);p.add_argument("--retained-stop",type=Path,required=True)
    a=p.parse_args();repo=a.repository.resolve(strict=True);proof=a.evidence
    req(sys.platform=="linux" and os.uname().machine=="x86_64" and proof.is_absolute()
        and proof.parent.resolve(strict=True)==proof.parent and not os.path.lexists(proof),"different exact fresh neutral qualification host")
    proof.mkdir();PROOF=proof;work=proof.with_name(proof.name+"-work");work.mkdir()
    nd=load_helpers(repo)
    PHASE="retain_exact_previous_neutral_compiler_test_stop"
    previous=retain_exact_previous_compiler_stop(nd,proof,a.retained_stop)
    PHASE="authenticate_exact_current_neutral_source_and_hand_assets"
    fixture,fixture_before,source,source_census=source_inputs(nd,repo,proof,work)
    req(nd.raw(proof/"ACTUAL-NEUTRAL-SOURCE-CUSTODY.json")==previous["ACTUAL-NEUTRAL-SOURCE-CUSTODY.json"],
        "different exact unchanged previously attempted neutral fixture/source bytes")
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
    PHASE="actual_current_compiler_test_emits_two_original_projected_methods"
    emitted=proof/"actual-generated-neutral-component"
    nd.run(proof,"actual-compiler-projected-emission",[go,"test","-buildvcs=false","-count=1","-v","./internal/compiler",
        "-run",TEST_FILTER],repo,dict(go_env,RG_PROJECTED_HAS_NEUTRAL_OUT=str(emitted)),timeout=900)
    req(emitted.is_dir() and emitted.resolve(strict=True)==emitted and nd.census(fixture)==fixture_before
        and nd.census(source)==source_census,"different actual emitted neutral output/source custody")
    census=nd.census(emitted);receipt,raw_receipt=validate_emission(nd,fixture,census,emitted)
    nd.emit(proof/"ACTUAL-GENERATED-NEUTRAL-PHYSICAL-CENSUS.json",census);nd.freeze(emitted)
    PHASE="actual_go_free_neutral_generated_debug_release_build"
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
    meta=checked_json(nd.run(proof,"cargo-metadata",[cargo,"metadata","--offline","--locked","--format-version","1"],emitted,env)[0])
    req(len(meta["packages"])==1 and meta["packages"][0]["name"]==BIN
        and meta["packages"][0]["manifest_path"]==str(emitted/"Cargo.toml")
        and len(meta["packages"][0]["targets"])==1 and meta["packages"][0]["targets"][0]["kind"]==["bin"]
        and meta["packages"][0]["targets"][0]["src_path"]==str(emitted/"src/main.rs"),
        "different actual neutral single-target offline metadata closure")
    linked={str(emitted/p) for p in census if p.endswith(".rs")}
    profiles=[];built=[]
    for mode in ("debug","release"):
        flags=["--release"] if mode=="release" else []
        events_raw,_=nd.run(proof,mode+"-build",[cargo,"build","--bin",BIN,"--offline","--locked",
            "--message-format=json-render-diagnostics",*flags],emitted,env,timeout=600)
        events=[checked_json(line) for line in events_raw.splitlines()]
        exe=target/mode/BIN
        arts=[e for e in events if e.get("reason")=="compiler-artifact" and e.get("manifest_path")==str(emitted/"Cargo.toml")]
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
    req(len(built)==2 and nd.census(emitted)==census and nd.census(fixture)==fixture_before
        and nd.census(source)==source_census,"different exact fresh native prerequisites after both Rust builds")
    # Build both genuine current Rust executables before the one new native
    # oracle, so a measured Rust compiler refusal cannot waste the native run.
    PHASE="build_and_execute_one_new_neutral_original_go_source_oracle"
    NATIVE_STARTED=True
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
                and nd.census(emitted)==census and nd.census(fixture)==fixture_before and nd.census(source)==source_census,
                "different actual immutable source/fixture/executable after neutral Rust execution")
        observed=validate_neutral_transcript(stdout,stderr)
        req(stdout==native_out and stderr==native_err,"actual fresh generated neutral Rust differs from independent original Go source")
        profiles.append({"mode":mode,"actual_linked_rust_source_count":len(linked),"binary":binary_pin,
            "dep_info":nd.pin(dep_raw),"stdout":nd.pin(stdout),"stderr":nd.pin(stderr),"observed":observed,
            "actual_generated_owner_guard_and_lower_call_audit_pass":True})
    nd.emit(proof/"RESULT.json",{"schema":"treedb-neutral-projected-has-actual-component-qualification/v1","status":"PASS",
        "actual_generated_owner_child_methods":2,"explicit_hand_construction_retirement_lower_and_driver":True,
        "generated_original_main":False,"original_unentered_effects_executed":False,"universal_equivalence":False,
        "original_treedb_storage_claim":False,"actual_component_receipt":nd.pin(raw_receipt),"actual_component_census":census,
        "actual_native_new_run_count":1,"prior_native_or_rust_reexecution":False,"expected_transcript_input":False,"profiles":profiles})

if __name__=="__main__":
    try:main()
    except (OSError,ValueError,KeyError,TypeError,IndexError,AttributeError,RuntimeError,subprocess.TimeoutExpired,zipfile.BadZipFile) as e:
        if PROOF is not None:
            (PROOF/"STOP.json").write_text(json.dumps({"phase":PHASE,"reason":str(e),"new_native_stage_started":NATIVE_STARTED,
                "prior_native_or_rust_reexecution":False},indent=2)+"\n")
        print("STOP: "+str(e),file=sys.stderr);sys.exit(1)
