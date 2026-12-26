#!/usr/bin/env python3
"""Distinct Rust-only malformed-provider Found65537 control with exact prior generated adapter. No historical execution."""
import argparse, hashlib, io, json, os, shutil, stat, subprocess, sys, tomllib, types, zipfile
from pathlib import Path

FIXTURE=Path("testdata/typed_ir/projected_get_neutral_upper_generated_negative")
HELPER=Path("scripts/verify/verify-neutral-owned-resource-lifecycle.py")
HELPER_SHA="e18915b375d7a9dc00cc88633880d46e59de0263811e1730f79a4a574c5f5139"
GO_PIN=(15434598,"d68b7abbc40d0844f673f6cf06ae3cded225c50437c6454fa37ef178d079fe65")
RUST_PIN=(656984,"bd1875234c27f9f0c9f9c700ade69f7e83d25e368f38407d32b4b0e2cbc2426d")
CARGO_PIN=(40754960,"6bbe4f5601b419b69ec2001b5e64c997770f620e1493ad7007b78e505457796f")
INPUT_PINS={"neutral_hand.rs":(1938,"147771c9c070cf443d1a562d5d2ea3993411b6af94f53ff23c45d62f1d15d75f"),"neutral_driver.rs":(1460,"e3a533216393a14a5f08883ff01c810b5d3ff2ab9e01ef00244f20ffe59e34c2")}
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
    fixture=repo/FIXTURE;req(fixture.resolve(strict=True)==fixture,"different exact hostile provider fixture root")
    fixture_before=nd.census(fixture);req(fixture_before=={p:{"bytes":v[0],"sha256":v[1]} for p,v in INPUT_PINS.items()},"different actual malformed provider fixture")
    nd.emit(proof/"ACTUAL-HOSTILE-PROVIDER-SOURCE-CUSTODY.json",fixture_before)
    return fixture,fixture_before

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

def retain_upper_actual_without_execution(nd,proof,archive):
    raw=nd.raw(archive,(4475028,"9c106c8a008f998059c9bb61117da484b3c803e125f730550081a1f7a927a228"))
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        rows=z.infolist();ix={r.filename:r for r in rows}
        req(len(rows)==len(ix)==121 and sum(r.file_size for r in rows)==12539782,"different exact prior upper raw roster")
        pins={}
        for name,row in ix.items():
            p=Path(name);req(name and not p.is_absolute() and p.as_posix()==name and ".." not in p.parts and "." not in p.parts and "\\" not in name and not row.is_dir() and not row.flag_bits&1 and stat.S_IFMT(row.external_attr>>16) in (0,stat.S_IFREG) and 0<=row.file_size<=128*1024*1024,"different prior upper regular archive member")
            data=z.read(row);req(len(data)==row.file_size,"different prior raw expanded size");pins[name]=nd.pin(data)
        req(sha("".join(f"{n} {p['bytes']} {p['sha256']}\n" for n,p in sorted(pins.items())).encode())=="713be72c3a44c648a20b32171ab2b39f56d06602cc1a8d540d0f9f9317c5be9f","different exact independently qualified upper roster")
        result=checked_json(z.read("RESULT.json"))
        req(result["status"]=="PASS" and result["actual_native_new_run_count"]==1 and result["actual_admitted_lengths"]==[32768,65535,65536] and result["prior_native_or_rust_reexecution"] is False,"different exact prior actual upper qualification")
        for name in ("native-run","debug-generated-run","release-generated-run"):
            req(checked_json(z.read(name+".status.json"))["exit"]==0 and z.read(name+".stdout")==b"" and nd.pin(z.read(name+".stderr"))=={"bytes":492071,"sha256":"75236cb0c8dddd01a73bbc3d1f7a4e56632d5eb4915722cfd21738c99abfe1f6"},"different prior positive raw observation")
    nd.write(proof/"RETAINED-PRIOR-ACTUAL-UPPER-QUALIFICATION.zip",raw)

def retain_measured_generated_refusal_stop(nd,proof,archive):
    raw=nd.raw(archive,(6536758,"9cbf783017485a1f20a1d194553a57be26d819a77ce62c19b314d406c2d44851"))
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        rows=z.infolist();ix={r.filename:r for r in rows}
        req(len(rows)==len(ix)==91 and sum(r.file_size for r in rows)==11418471,"different exact prior generated refusal raw roster")
        pins={}
        for name,row in ix.items():
            p=Path(name);req(name and not p.is_absolute() and p.as_posix()==name and ".." not in p.parts and "." not in p.parts and "\\" not in name and not row.is_dir() and not row.flag_bits&1 and stat.S_IFMT(row.external_attr>>16) in (0,stat.S_IFREG) and 0<=row.file_size<=128*1024*1024,"different prior refusal regular archive member")
            data=z.read(row);req(len(data)==row.file_size,"different prior raw expanded size");pins[name]=nd.pin(data)
        req(sha("".join(f"{n} {p['bytes']} {p['sha256']}\n" for n,p in sorted(pins.items())).encode())=="1965912fc8fc140d0013c0c88e54fc726d51fb361fec7eaa4cfc933292d12ecf","different authenticated actual prior generated refusal raw roster")
        req(checked_json(z.read("STOP.json"))["new_native_stage_started"] is False and all(checked_json(z.read(n+"-build.status.json"))["exit"]==0 for n in ("debug","release")),
            "different actual prior two Rust builds and no native")
        prefix="debug-generated-found-max-plus-one-refusal"
        req(checked_json(z.read(prefix+".status.json"))["exit"]==101
            and b"unsupported projected value bound" in z.read(prefix+".stderr")
            and b"unsupported projected lower bytes or byte budget" in z.read(prefix+".stderr")
            and "release-generated-found-max-plus-one-refusal.status.json" not in ix,"different measured diagnostic mismatch after actual generated adapter bound rejection")
        req(z.read("RETAINED-PRIOR-ACTUAL-UPPER-QUALIFICATION.zip")==nd.raw(proof/"RETAINED-PRIOR-ACTUAL-UPPER-QUALIFICATION.zip"),"different actual prior positive evidence")
    nd.write(proof/"RETAINED-PRIOR-ACTUAL-GENERATED-REFUSAL-STOP.zip",raw)

def main():
    global PHASE,PROOF,NATIVE_STARTED
    p=argparse.ArgumentParser();p.add_argument("--repository",type=Path,required=True);p.add_argument("--evidence",type=Path,required=True);p.add_argument("--qualified-neutral-artifact",type=Path,required=True);p.add_argument("--qualified-upper-artifact",type=Path,required=True);p.add_argument("--measured-negative-stop-artifact",type=Path,required=True)
    a=p.parse_args();repo=a.repository.resolve(strict=True);proof=a.evidence
    req(sys.platform=="linux" and os.uname().machine=="x86_64" and proof.is_absolute()
        and proof.parent.resolve(strict=True)==proof.parent and not os.path.lexists(proof),"different exact fresh neutral qualification host")
    proof.mkdir();PROOF=proof;work=proof.with_name(proof.name+"-work");work.mkdir()
    nd=load_helpers(repo)
    retain_upper_actual_without_execution(nd,proof,a.qualified_upper_artifact)
    retain_measured_generated_refusal_stop(nd,proof,a.measured_negative_stop_artifact)
    PHASE="authenticate_exact_current_neutral_source_and_hand_assets"
    fixture,fixture_before=source_inputs(nd,repo,proof,work)
    home=work/"home";tmp=work/"tmp"
    home.mkdir();tmp.mkdir()
    PHASE="derive_exact_prior_actual_generated_component_with_new_upper_hand_assets"
    prior,prior_census,emitted,census=restore_prior_emitted_for_distinct_upper_component(nd,a.qualified_neutral_artifact,proof,fixture,work)
    req(nd.census(prior)==prior_census and nd.census(emitted)==census and nd.census(prior)==prior_census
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
        ,"different exact current Rust physical prerequisites after both builds")
    PHASE="actual_generated_adapter_malformed_provider_found_max_plus_one_refusal"
    for mode,exe,binary_pin,dep_raw,detached,rbin in built:
        rh=work/(mode+"-hostile-home");rt=work/(mode+"-hostile-tmp");rc=work/(mode+"-hostile-cwd")
        for q in (rh,rt,rc):q.mkdir()
        renv={"PATH":str(empty),"HOME":str(rh),"TMPDIR":str(rt),"LC_ALL":"C","TZ":"UTC"}
        out,err=nd.run(proof,mode+"-generated-found-max-plus-one-refusal",[rbin],rc,renv)
        req(out==b"" and err==b"generated adapter refused Found65537\n" and nd.pin(nd.raw(rbin))==binary_pin==nd.pin(nd.raw(exe))
            and nd.census(prior)==prior_census and nd.census(emitted)==census and nd.census(fixture)==fixture_before,"different actual generated adapter hostile provider control")
        profiles.append({"mode":mode,"binary":binary_pin,"dep_info":nd.pin(dep_raw),"stdout":nd.pin(out),"stderr":nd.pin(err)})
    nd.emit(proof/"RESULT.json",{"schema":"typed-ir-neutral-generated-get-adapter-malformed-provider-refusal/v1","status":"PASS",
        "actual_hand_provider_returned_found_bytes":65537,"actual_checked_generated_adapter_value_maximum":65536,
        "actual_generated_adapter_rejected_found":True,"historical_generated_source_unchanged":True,
        "actual_native_new_run_count":0,"prior_native_or_rust_reexecution":False,"prior_compiler_reexecution":False,
        "actual_derived_component_census":census,"profiles":profiles})

if __name__=="__main__":
    try:main()
    except (OSError,ValueError,KeyError,TypeError,IndexError,AttributeError,RuntimeError,subprocess.TimeoutExpired,zipfile.BadZipFile) as e:
        if PROOF is not None:
            (PROOF/"STOP.json").write_text(json.dumps({"phase":PHASE,"reason":str(e),"new_native_stage_started":NATIVE_STARTED,
                "prior_native_or_rust_reexecution":False},indent=2)+"\n")
        print("STOP: "+str(e),file=sys.stderr);sys.exit(1)
