#!/usr/bin/env python3
"""Fresh checked original-shaped GetAppend neutral qualification.
Actual generated GetAppend and disabled stats/source singleton init; explicit
hand owner, six-slot lookup, selected pointer and observation driver. No old
workload or original TreeDB storage claim.
"""
import argparse, hashlib, io, json, os, shutil, stat, subprocess, sys, tomllib, types, zipfile
from pathlib import Path

FIXTURE=Path("testdata/typed_ir/projected_get_append_neutral")
HELPER=Path("scripts/verify/verify-neutral-owned-resource-lifecycle.py")
HELPER_SHA="e18915b375d7a9dc00cc88633880d46e59de0263811e1730f79a4a574c5f5139"
GO_PIN=(15434598,"d68b7abbc40d0844f673f6cf06ae3cded225c50437c6454fa37ef178d079fe65")
RUST_PIN=(656984,"bd1875234c27f9f0c9f9c700ade69f7e83d25e368f38407d32b4b0e2cbc2426d")
CARGO_PIN=(40754960,"6bbe4f5601b419b69ec2001b5e64c997770f620e1493ad7007b78e505457796f")
INPUT_PINS={
    "go.mod.txt":(43,"bda6867357317d9f8cd6246be72083bdec5cced54281769cceb323ca505a80e5"),
    "main.go.txt":(2905,"a3cd32e2e36f655f270d72d8b975ed735a0069a13195c079bc46841187911097"),
    "source-custody.json":(4822,"cdd23beb4fed557f9d45985df143988f2a23024c83b847854ceddd4a3080d62e"),
    "neutral_hand.rs":(4060,"9f3843b2b142ddf27b252ffbbeefbd7c6db438417c7f4b3fd9022d9caf50f2b1"),
    "neutral_driver.rs":(2138,"763992181aa9b27f5faa42aa5ba0bd907e7d21cffd7996089f730eb37b6373cc"),
}
RECEIPT="go2rust-projected-get-append-neutral-emission.json"
BIN="projected_get_append_neutral"
TEST_FILTER="^TestTypedIRProjectedGetAppendNeutralActualSource$"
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
    fixture=repo/FIXTURE;req(fixture.resolve(strict=True)==fixture,"different exact GetAppend neutral fixture root")
    fixture_before=nd.census(fixture)
    req(fixture_before=={p:{"bytes":v[0],"sha256":v[1]} for p,v in INPUT_PINS.items()},
        "different complete exact GetAppend neutral fixture/hand assets")
    manifest=checked_json(nd.raw(fixture/"source-custody.json",INPUT_PINS["source-custody.json"]))
    req(manifest["schema"]=="go2rust-neutral-projected-get-append-source-custody/v1" and manifest["module"]=="example.test/appendprobe"
        and manifest["entry"]=="." and manifest["runtime_authority"] is False and manifest["application_executed"] is False
        and manifest["observation_scope"]=={"literal_nil_destination_only":True,"raw_value_maximum":65536,
            "wrapped_error_provider":False,"other_destination_supported":False,"source_only_no_expected_output":True}
        and {r["fixture_path"]:(r["path"],r["bytes"],r["sha256"]) for r in manifest["files"]}=={
            fp:(fp.removesuffix(".txt"),*INPUT_PINS[fp]) for fp in ("go.mod.txt","main.go.txt")},
        "different exact ordinary neutral source manifest/authority/physical pins")
    source=work/"neutral-go";source.mkdir();source_files={}
    for fp in ("go.mod.txt","main.go.txt"):
        raw=nd.raw(fixture/fp,INPUT_PINS[fp]);rel=fp.removesuffix(".txt");nd.write(source/rel,raw);source_files[rel]=nd.pin(raw)
    req(nd.census(source)==source_files,"different exact original source copy")
    nd.emit(proof/"ACTUAL-NEUTRAL-SOURCE-CUSTODY.json",{"fixture":fixture_before,"source":source_files})
    nd.freeze(source)
    return fixture,fixture_before,source,source_files

def validate_emission(nd,fixture,census,emitted):
    raw_receipt=nd.raw(emitted/RECEIPT);receipt=checked_json(raw_receipt)
    req(receipt["schema"]=="go2rust-neutral-projected-get-append-actual-emission/v1"
        and receipt["status"]=="actual_checked_original_get_append_emitted_neutral_test_driver_not_executed"
        and all(receipt[k] is True for k in ("explicit_hand_owner_construction","explicit_hand_observation_driver",
            "explicit_hand_six_result_lookup_lower","explicit_hand_selected_pointer_lower"))
        and all(receipt[k] is False for k in ("generated_original_main","rust_executed_by_compiler_test","universal_equivalence",
            "full_ordinary_stock_assets"))
        and receipt["canonical_stock_scope"]=="exact_selected_canonical_errors_New_embedded_runtime_only_no_full_ordinary_stock_assets",
        "different bounded actual GetAppend neutral component authority")
    append=receipt["actual_generated_get_append"];cfg=receipt["actual_checked_get_append_cfg"];roots=receipt["actual_selected_original_singleton_roots"]
    req(cfg["SourceAuthority"] is False and len(roots)==2
        and append["private_single_use_pointer_witness_not_go_value"] is True
        and append["actual_raw_value_upper_bound"]==65536 and len(append["actual_lookup_result_type_ids"])==6
        and all(append[k] for k in ("actual_generated_get_append_instance","actual_selected_six_result_lower_instance",
            "actual_selected_pointer_lower_instance","actual_generated_disabled_stats_instance","actual_discarded_revision_result",
            "actual_forwarded_nominal_record_type","actual_original_missing_root_symbol"))
        and isinstance(append["actual_final_nil_spread"],dict) and {"Block","Instruction","Span"}<=set(append["actual_final_nil_spread"]),
        "different actual checked GetAppend CFG/six-slot nominal pointer/witness/nil-spread proof")
    rows={r["path"]:r for r in receipt["actual_checked_source_files"]}
    req(len(rows)==len(receipt["actual_checked_source_files"]) and set(rows)=={"main.go"}
        and (rows["main.go"]["bytes"],rows["main.go"]["sha256"])==INPUT_PINS["main.go.txt"]
        and rows["main.go"]["role"]=="actual_checked_go_source","different exact actual checked original neutral source")
    files={r["path"]:r for r in receipt["physical_emitted_files"]}
    req(len(files)==len(receipt["physical_emitted_files"]) and set(files)==set(census)-{RECEIPT},"different complete actual emitted physical census")
    allowed={"compiler_runtime","compiler_runtime_license","explicit_hand_neutral_asset","compiler_generated_selected_original_source",
        "compiler_generated_selected_type_layouts","compiler_generated_explicit_neutral_hand_driver_bridge",
        "neutral_component_cargo_manifest","neutral_component_cargo_lock","compiler_generated_checked_nil_capacity_classes"}
    for path,row in files.items():
        req(set(row)=={"path","sha256","bytes","role"} and row["role"] in allowed
            and nd.pin(nd.raw(emitted/path))==census[path]=={"bytes":row["bytes"],"sha256":row["sha256"]},
            "different exact physical emitted component row")
    exact_roles={"Cargo.toml":"neutral_component_cargo_manifest","Cargo.lock":"neutral_component_cargo_lock",
        "src/main.rs":"compiler_generated_explicit_neutral_hand_driver_bridge","src/go/main.rs":"compiler_generated_selected_original_source",
        "src/go_memory_types.rs":"compiler_generated_selected_type_layouts","src/neutral_hand.rs":"explicit_hand_neutral_asset",
        "src/neutral_driver.rs":"explicit_hand_neutral_asset","LICENSE-Go":"compiler_runtime_license","PATENTS-Go":"compiler_runtime_license",
        "src/go_native_nil_copy_classes.rs":"compiler_generated_checked_nil_capacity_classes"}
    req(all(files[p]["role"]==role for p,role in exact_roles.items())
        and {p for p,r in files.items() if r["role"]=="compiler_generated_selected_original_source"}=={"src/go/main.rs"}
        and {p for p,r in files.items() if r["role"]=="explicit_hand_neutral_asset"}=={"src/neutral_hand.rs","src/neutral_driver.rs"},
        "different exact selected original GetAppend/stats/init/hand roles")
    for name in ("neutral_hand.rs","neutral_driver.rs"):
        req(nd.raw(emitted/"src"/name)==nd.raw(fixture/name,INPUT_PINS[name]),"different exact actual explicit hand physical bytes")
    module=nd.raw(emitted/"src/go/main.rs")
    spans=[]
    for row,digest in ((receipt["actual_generated_disabled_stats_rust_span"],receipt["actual_generated_disabled_stats_rust_sha256"]),
        (receipt["actual_generated_get_append_rust_span"],append["actual_emitted_rust_sha256"])):
        req(row["rust_path"]=="src/go/main.rs" and type(row["start"]) is int and type(row["end"]) is int
            and 0<=row["start"]<row["end"]<=len(module)
            and sha(module[row["start"]:row["end"]])==digest,"different exact actual emitted Rust source function byte span")
        spans.append((row["start"],row["end"]))
    req(spans[0][1]==spans[1][0],"different exact adjacent stats/GetAppend source spans")
    cap=receipt["actual_checked_pinned_nil_spread_capacity_source"]
    req(cap["CapacityAuthority"] is False and cap["Maximum"]==65536 and cap["GoVersion"]=="go1.26.3"
        and cap["GoOS"]=="linux" and cap["GoArch"]=="amd64" and cap["GoAMD64"]=="v1"
        and cap["GoFlags"]=="" and cap["GoExperiment"]==""
        and isinstance(cap["SizeClasses"],list) and len(cap["SizeClasses"])>1 and cap["SizeClasses"][0]==0
        and all(type(x) is int and x>=0 for x in cap["SizeClasses"])
        and all(a<b for a,b in zip(cap["SizeClasses"],cap["SizeClasses"][1:]))
        and cap["Status"]=="checked_pinned_default_nil_byte_spread_allocator_source_only_no_lower_or_runtime_authority",
        "different exact actual pinned default nil-byte-spread SDK source/size classes")
    classes=("pub const GO_CLASSES:&[usize]=&["+(",".join(str(x) for x in cap["SizeClasses"]))+"];\n").encode("ascii")
    req(nd.raw(emitted/"src/go_native_nil_copy_classes.rs")==classes
        and sha(classes)=="2866a9b74822af7a31ae75ad9e9307ddc76990873f58330d78e07388b44df291",
        "different exact actual compiler-emitted physical SDK capacity classes")
    manifest=tomllib.loads(nd.raw(emitted/"Cargo.toml").decode("utf-8"))
    req(manifest=={"package":{"name":BIN,"version":"0.0.0","edition":"2021","autobins":False},
        "bin":[{"name":BIN,"path":"src/main.rs"}]},"different exact one-target no-external-dep neutral Cargo manifest")
    lock=tomllib.loads(nd.raw(emitted/"Cargo.lock").decode("utf-8"))
    req(lock=={"version":4,"package":[{"name":BIN,"version":"0.0.0"}]},"different exact neutral offline lock closure")
    return receipt,raw_receipt

def validate_neutral_transcript(stdout,stderr):
    req(stdout==b"","original neutral println must not use stdout")
    cases=[("nil-key",b"","Missing"),("empty-key",b"","nil"),("direct",bytes([255,0,7]),"nil"),
        ("direct-empty",b"","nil"),("fallback",bytes([9,0,255]),"nil"),("fallback-empty",b"","nil"),
        ("ptr",bytes([5,0,9]),"nil"),("tomb",b"","Missing"),("missing",b"","Missing"),("other",b"","Other"),
        ("binary-hit",bytes([0,255]),"nil"),("binary-reversed-miss",b"","Missing")]
    pos=0;rows=[]
    for i,(label,want,role) in enumerate(cases,1):
        end=stderr.find(b"\n",pos);req(end>=pos,"truncated actual GetAppend observation header")
        fields=stderr[pos:end].decode("ascii").split(" ");pos=end+1
        req(len(fields)==9 and fields[0]==label and fields[1] in ("true","false")
            and all(x in ("true","false") for x in fields[4:7]),"different actual nil/header/singleton row format")
        n,cap,lookups,pointers=int(fields[2]),int(fields[3]),int(fields[7]),int(fields[8])
        req(n==len(want) and cap==(8 if n else 0) and (fields[1]=="true")== (n==0)
            and tuple(x=="true" for x in fields[4:7])==tuple(role==x for x in ("nil","Missing","Other"))
            and lookups==i and pointers==(1 if i>=7 else 0),"different actual GetAppend direct/fallback/error/capacity/same-reader effect")
        req(stderr[pos:pos+4]==b"raw " and stderr[pos+4:pos+4+n]==want and stderr[pos+4+n:pos+5+n]==b"\n",
            "different actual binary raw value observation")
        pos+=5+n;rows.append({"label":label,"nil":n==0,"len":n,"cap":cap,"error_role":role,
            "lookups":lookups,"pointer_reads":pointers,"raw_sha256":sha(want)})
    req(pos==len(stderr) and len(rows)==12,"different exact twelve actual GetAppend observations")
    return {"actual_rows":12,"actual_observations":rows,"actual_selected_lookup_count":12,"actual_pointer_reads":1,
        "direct_and_fallback_nil_spread":True,"tombstone_precedes_pointer":True,"asymmetric_binary_hit_and_reversed_miss":True}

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
    PHASE="authenticate_exact_current_neutral_source_and_hand_assets"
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
    PHASE="actual_current_compiler_test_emits_original_checked_get_append"
    emitted=proof/"actual-generated-neutral-component"
    nd.run(proof,"actual-compiler-projected-emission",[go,"test","-buildvcs=false","-count=1","-v","./internal/compiler",
        "-run",TEST_FILTER],repo,dict(go_env,RG_PROJECTED_GET_APPEND_NEUTRAL_OUT=str(emitted)),timeout=900)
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
            "actual_generated_get_append_and_pointer_effect_audit_pass":True})
    nd.emit(proof/"RESULT.json",{"schema":"neutral-projected-get-append-actual-component-qualification/v1","status":"PASS",
        "actual_generated_original_shaped_get_append":True,"actual_generated_disabled_stats":True,
        "explicit_hand_owner_lookup_pointer_and_driver":True,"generated_original_main":False,"original_unentered_effects_executed":False,
        "universal_equivalence":False,"original_treedb_storage_claim":False,
        "actual_component_receipt":nd.pin(raw_receipt),"actual_component_census":census,
        "actual_native_new_run_count":1,"prior_native_or_rust_reexecution":False,"expected_transcript_input":False,"profiles":profiles})

if __name__=="__main__":
    try:main()
    except (OSError,ValueError,KeyError,TypeError,IndexError,AttributeError,RuntimeError,subprocess.TimeoutExpired,zipfile.BadZipFile) as e:
        if PROOF is not None:
            (PROOF/"STOP.json").write_text(json.dumps({"phase":PHASE,"reason":str(e),"new_native_stage_started":NATIVE_STARTED,
                "prior_native_or_rust_reexecution":False},indent=2)+"\n")
        print("STOP: "+str(e),file=sys.stderr);sys.exit(1)
