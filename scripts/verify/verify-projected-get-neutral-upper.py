#!/usr/bin/env python3
"""Distinct upper-bound projected Get component using exact historical actual emitted generated code. Only hand raw provider/driver and native source observations differ; no historical application or compiler replay."""
import argparse, hashlib, io, json, os, shutil, stat, subprocess, sys, tomllib, types, zipfile
from pathlib import Path

FIXTURE=Path("testdata/typed_ir/projected_get_neutral_upper")
HELPER=Path("scripts/verify/verify-neutral-owned-resource-lifecycle.py")
HELPER_SHA="e18915b375d7a9dc00cc88633880d46e59de0263811e1730f79a4a574c5f5139"
GO_PIN=(15434598,"d68b7abbc40d0844f673f6cf06ae3cded225c50437c6454fa37ef178d079fe65")
RUST_PIN=(656984,"bd1875234c27f9f0c9f9c700ade69f7e83d25e368f38407d32b4b0e2cbc2426d")
CARGO_PIN=(40754960,"6bbe4f5601b419b69ec2001b5e64c997770f620e1493ad7007b78e505457796f")
INPUT_PINS={
    "native-lookup.go.txt":(1758,"c259c0e241bd5fe1430ea4066d4930e62efc5475848c5fa155f537b4b8794ca1"),
    "native-main.go.txt":(1039,"f6f53bdb5e639177f41b57c48dc2da6530d49e0ded016147dd69f7e8a67d4058"),
    "neutral_hand.rs":(1996,"cec9dc96b87ee17300f217d94d2045a11645a16e3c09f5b64d7ca12a12db3732"),
    "neutral_driver.rs":(3899,"6f803b655e36bd62dcd0867279bb308ca25538416ece3e4f1e7562d478ea4652"),
}
OLD_FIXTURE=Path("testdata/typed_ir/projected_get_neutral")
OLD_PINS={"go.mod.txt":(40,"02bd87d7a09f1b974f57d6728df0a3ad53129f812415d06f2c15decc33c42735"),
    "gate/gate.go.txt":(1005,"65a17c72dd7cb4509ba81d19ff45a8207e80dd1778cb1048c1b78724584ad470")}
PRIOR=(4379573,"e063aedb1efc34c6edf8b68ac9de62a4e608041f7a242a78b34792db1edb32c1")
RECEIPT="go2rust-projected-get-neutral-emission.json"
BIN="projected_get_neutral"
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
    fixture=repo/FIXTURE;req(fixture.resolve(strict=True)==fixture,"different exact new upper fixture root")
    fixture_before=nd.census(fixture)
    req(fixture_before=={p:{"bytes":v[0],"sha256":v[1]} for p,v in INPUT_PINS.items()},
        "different exact upper source/hand fixture")
    source=work/"neutral-upper-go";source.mkdir()
    for fp,pin in sorted(OLD_PINS.items()):
        nd.write(source/fp.removesuffix(".txt"),nd.raw(repo/OLD_FIXTURE/fp,pin))
    for fp,rel in (("native-lookup.go.txt","lookup/lookup.go"),("native-main.go.txt","cmd/probe/main.go")):
        nd.write(source/rel,nd.raw(fixture/fp,INPUT_PINS[fp]))
    source_census=nd.census(source);req(len(source_census)==4,"different exact new native upper-source roster")
    nd.emit(proof/"ACTUAL-UPPER-NATIVE-SOURCE-CUSTODY.json",{"fixture":fixture_before,"source":source_census})
    nd.freeze(source)
    return fixture,fixture_before,source,source_census

def restore_prior_emitted_for_distinct_upper_component(nd,archive,proof,fixture,work):
    raw=nd.raw(archive,PRIOR);prior=proof/"RETAINED-PRIOR-QUALIFIED-NEUTRAL-GET-SOURCE";prior.mkdir()
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        rows=z.infolist();ix={r.filename:r for r in rows};req(len(rows)==len(ix)==93 and sum(r.file_size for r in rows)==11693336,
            "different exact qualified prior neutral raw member roster")
        pins={}
        for name,row in ix.items():
            p=Path(name);req(name and not p.is_absolute() and p.as_posix()==name and ".." not in p.parts and "." not in p.parts
                and "\\" not in name and not row.is_dir() and not row.flag_bits&1 and stat.S_IFMT(row.external_attr>>16) in (0,stat.S_IFREG)
                and 0<=row.file_size<=128*1024*1024,"different exact ordinary prior archive member")
            data=z.read(row);req(len(data)==row.file_size,"different actual prior expanded member size")
            pins[name]=nd.pin(data)
        req(sha("".join(f"{n} {p['bytes']} {p['sha256']}\n" for n,p in sorted(pins.items())).encode())=="f5d8a13dc3a36dbb11882473119c2301037458f0bee7b7a722c105bcc6e886f1",
            "different exact prior actual neutral complete raw roster hash")
        result=z.read("RESULT.json");req(len(result)==40898 and sha(result)=="c9855add59988b5abb07863eb62264380bf823a8eb715ea98e9e453c821c3430","different exact previous neutral actual result")
        result=checked_json(result);req(result["status"]=="PASS" and result["actual_native_new_run_count"]==1
            and result["prior_native_or_rust_reexecution"] is False,"different exact historical actual neutral proof scope")
        census_raw=z.read("ACTUAL-GENERATED-NEUTRAL-PHYSICAL-CENSUS.json")
        req(sha(census_raw)=="521122ae223609238e76f6b785b02d73632e5e85e9544edb12daf03e73d1adf9","different exact historical emitted physical source census")
        census=checked_json(census_raw);prefix="actual-generated-neutral-component/"
        req(census==result["actual_component_census"] and len(census)==25 and sum(n.endswith(".rs") for n in census)==20
            and {n[len(prefix):] for n in ix if n.startswith(prefix)}==set(census),
            "different actual historical neutral emitted physical source roster")
        for name,pin in sorted(census.items()):
            data=z.read(prefix+name);req(nd.pin(data)==pin,"different historical actual neutral source member")
            nd.write(prior/name,data)
        receipt_raw=nd.raw(prior/RECEIPT)
        req(len(receipt_raw)==15243 and sha(receipt_raw)=="0d9dc878b7e2372c3447cadf7f46f6137554e50f630c092e7d6036e9a2958536",
            "different exact historical actual source emission receipt")
        receipt=checked_json(receipt_raw);child=receipt["actual_generated_child"]
        code=nd.raw(prior/"src/go/lookup/lookup.rs")
        req(len(code)==7991 and sha(code)=="a60806d42cfab256f492e31aed1528f7a567e8825977049b42ede172084d7f17"
            and child["actual_raw_value_upper_bound"]==65536
            and child["actual_emitted_nil_only_lower_adapter_bytes"]==1591
            and sha(code[432:2023])=="2eecc41653cc3128af89aff7e6e9fd162ea66e605759278b8f4f468c801e9c95"
            and child["actual_emitted_nil_only_lower_adapter_sha256"]==sha(code[432:2023])
            and b"unsupported projected lower bytes or byte budget" in code[432:2023]
            and sha(nd.raw(prior/"src/go_native_nil_copy_classes.rs"))==child["actual_pinned_capacity_classes_sha256"],
            "different exact actual qualified generated upper-bound adapter source/capacity scope")
        nd.emit(proof/"RETAINED-PRIOR-NEUTRAL-RAW-PINS.json",pins)
    nd.freeze(prior)
    crate=proof/"derived-upper-neutral-rust-source";crate.mkdir()
    changed={"src/neutral_hand.rs","src/neutral_driver.rs"}
    for name,pin in sorted(census.items()):
        if name==RECEIPT:continue # historical receipt never mislabeled as current derived emitted source
        data=nd.raw(fixture/Path(name).name,INPUT_PINS[Path(name).name]) if name in changed else nd.raw(prior/name)
        nd.write(crate/name,data)
    derived=nd.census(crate)
    req(set(derived)==set(census)-{RECEIPT} and {n for n in derived if derived[n]!=census[n]}==changed
        and nd.census(prior)==census,"different exact derived upper component two hand assets; generated source must remain byte-identical")
    for name in set(derived)-changed:
        req(nd.raw(crate/name)==nd.raw(prior/name),"different exact prior generated source bytes")
    nd.emit(proof/"ACTUAL-DERIVED-UPPER-COMPONENT-CENSUS.json",derived)
    nd.emit(proof/"ACTUAL-DERIVED-UPPER-COMPONENT-SCOPE.json",{"historical_emission_receipt":nd.pin(receipt_raw),
        "historical_source":census,"derived_source":derived,"exact_changed_hand_assets":sorted(changed),
        "historical_receipt_copied_as_current":False,"compiler_reexecution":False,"prior_native_or_application_reexecution":False})
    nd.freeze(crate)
    return prior,census,crate,derived

def validate_neutral_transcript(stdout,stderr):
    req(stdout==b"","new upper native/derived Rust println must not use stdout")
    pos=0;observations=[]
    def line():
        nonlocal pos
        end=stderr.find(b"\n",pos);req(end>=pos,"truncated upper observation header")
        row=stderr[pos:end].decode("ascii");pos=end+1;return row
    req(line()=="open true true","different actual upper open")
    for n in (32768,65535,65536):
        for mode in ("lower","tree","owner"):
            parts=line().split(" ");req(len(parts)==8 and parts[0]==f"n{n}/{mode}" and parts[1]=="false"
                and parts[4:]==["true","false","false","false"] and int(parts[2])==n,
                "different exact admitted upper nil/len/error identity")
            cap=int(parts[3]);req(n<=cap<=65536 and (cap==n if mode!="lower" else cap==(32768 if n==32768 else 65536)),
                "different actual upper nil-spread/final normalization capacity")
            req(stderr[pos:pos+4]==b"raw " and stderr[pos+4+n:pos+5+n]==b"\n","truncated length-delimited actual upper bytes")
            raw=stderr[pos+4:pos+4+n];pos+=5+n
            req(raw==bytes((i*17+n*13)&255 for i in range(n)),"different exact upper raw provider value bytes")
            observations.append({"n":n,"op":mode,"nil":False,"len":n,"cap":cap,"sha256":sha(raw),"err_nil":True})
    req(line()=="close true" and pos==len(stderr),"different exact positive upper observation extent")
    return {"actual_rows":9,"actual_upper_admitted_observations":observations}

def run_new_neutral_native_reference(nd,proof,go,source,go_env,source_census):
    """Only after current genuine compiler output; exactly one new native run."""
    global NATIVE_STARTED
    req(nd.census(source)==source_census,"different actual neutral Go fixture before native build")
    binary=proof/"neutral-native"
    nd.run(proof,"native-build",[go,"build","-p=2","-trimpath","-buildvcs=false","-mod=readonly",
        "-o",binary,"./cmd/probe"],source,go_env,timeout=600)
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
    p=argparse.ArgumentParser();p.add_argument("--repository",type=Path,required=True);p.add_argument("--evidence",type=Path,required=True);p.add_argument("--qualified-neutral-artifact",type=Path,required=True)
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
    PHASE="derive_exact_prior_actual_generated_component_with_new_upper_hand_assets"
    prior,prior_census,emitted,census=restore_prior_emitted_for_distinct_upper_component(nd,a.qualified_neutral_artifact,proof,fixture,work)
    req(nd.census(prior)==prior_census and nd.census(emitted)==census and nd.census(prior)==prior_census and nd.census(source)==source_census
        and nd.census(fixture)==fixture_before,"different exact immutable prior and new source custody")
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
    req(len(built)==2 and nd.census(emitted)==census and nd.census(prior)==prior_census and nd.census(fixture)==fixture_before
        and nd.census(source)==source_census,"different exact fresh native prerequisites after both Rust builds")
    # New unsupported upper control is a separate test mode, not a Go
    # parity claim and never supplies expected data to the generated code.
    PHASE="actual_go_free_upper_bound_max_plus_one_refusal"
    for mode,exe,binary_pin,dep_raw,detached,rbin in built:
        rh=work/(mode+"-upper-refusal-home");rt=work/(mode+"-upper-refusal-tmp");rc=work/(mode+"-upper-refusal-cwd")
        for q in (rh,rt,rc):q.mkdir()
        renv={"PATH":str(empty),"HOME":str(rh),"TMPDIR":str(rt),"LC_ALL":"C","TZ":"UTC","RG_PROJECTED_GET_NEUTRAL_UPPER_REFUSAL":"1"}
        out,err=nd.run(proof,mode+"-max-plus-one-refusal",[rbin],rc,renv)
        req(out==b"" and err==b"max+1 explicitly refused\n" and nd.pin(nd.raw(rbin))==binary_pin
            and nd.census(prior)==prior_census and nd.census(emitted)==census,"different exact generated adapter upper refusal control")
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
                and nd.census(emitted)==census and nd.census(prior)==prior_census and nd.census(fixture)==fixture_before and nd.census(source)==source_census,
                "different actual immutable source/fixture/executable after neutral Rust execution")
        observed=validate_neutral_transcript(stdout,stderr)
        req(stdout==native_out and stderr==native_err,"actual fresh generated neutral Rust differs from independent original Go source")
        profiles.append({"mode":mode,"actual_linked_rust_source_count":len(linked),"binary":binary_pin,
            "dep_info":nd.pin(dep_raw),"stdout":nd.pin(stdout),"stderr":nd.pin(stderr),"observed":observed,
            "actual_upper_admitted_and_max_plus_one_new_controls":True})
    nd.emit(proof/"RESULT.json",{"schema":"typed-ir-derived-neutral-get-upper-bound-qualification/v1","status":"PASS",
        "prior_actual_generated_owner_child_and_nil_adapter_bytes_unchanged":True,"historical_emission_receipt_not_current":True,
        "new_explicit_hand_provider_driver":True,"actual_admitted_lengths":[32768,65535,65536],
        "actual_new_max_plus_one_refusal_not_native_parity":True,"actual_derived_component_census":census,
        "actual_native_new_run_count":1,"prior_native_or_rust_reexecution":False,"prior_compiler_reexecution":False,
        "expected_transcript_input":False,"profiles":profiles})

if __name__=="__main__":
    try:main()
    except (OSError,ValueError,KeyError,TypeError,IndexError,AttributeError,RuntimeError,subprocess.TimeoutExpired,zipfile.BadZipFile) as e:
        if PROOF is not None:
            (PROOF/"STOP.json").write_text(json.dumps({"phase":PHASE,"reason":str(e),"new_native_stage_started":NATIVE_STARTED,
                "prior_native_or_rust_reexecution":False},indent=2)+"\n")
        print("STOP: "+str(e),file=sys.stderr);sys.exit(1)
