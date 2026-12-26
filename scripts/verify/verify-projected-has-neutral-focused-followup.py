#!/usr/bin/env python3
"""Current source-only neutral Has requalification plus one focused resource
discriminant unit on the retained actual emitted crate. No previous native,
generated application execution, debug/release workload or source replay.
"""
import argparse, hashlib, io, json, os, shutil, stat, subprocess, sys, tomllib, types, zipfile
from pathlib import Path

HISTORICAL_HOST="scripts/verify/verify-projected-has-neutral.py"
HISTORICAL_HOST_SHA="26ac01ba059fd1d00678085dd2b52a1c5379c0bdbdd442f6e1350f25269b117a"
PREVIOUS_ZIP=(4261173,"a87e6a88e3f3f07de53d93fce3d055eb58dde3846d8c884e9903353820db2d0f")
PREVIOUS_MEMBERS=92
PREVIOUS_EXPANDED=10407083
PREVIOUS_ROSTER_SHA="8f98ec6adfe2815be2e1fec90513fa35adf22a24cc7cfd64017f0619cec36a4c"
PREVIOUS_RESULT_SHA="7628d97dd66d6cf0f0571560541c7ea745667815ecf42520a9ad666af312fea0"
PREVIOUS_CENSUS_SHA="65c06b7b0c05e9dd6c04fbb561a20af16c0691ec068395760ee542095d25406f"
PREVIOUS_RECEIPT_SHA="a242206f8e47704e9ff01102c76da7cec1c3123df7b26b373ea8752a133fb866"
CURRENT_RESOURCE_PATH="internal/compiler/runtime/go_native_local_resource.rs"
CURRENT_RESOURCE_SHA="adf026b679b00f56f73a631f06522df1c9040db6c0fbeeac735124484d1d1e88"
BUSY_TEST="go_native_local_resource::tests::projected_owner_discriminant_distinguishes_nil_busy_and_retired"
PHASE="initial";PROOF=None

def req(ok,msg):
    if not ok:raise ValueError(msg)
def sha(raw):return hashlib.sha256(raw).hexdigest()

def historical_helpers(repo):
    p=repo/HISTORICAL_HOST
    req(p.resolve(strict=True)==p and stat.S_ISREG(p.lstat().st_mode)
        and sha(p.read_bytes())==HISTORICAL_HOST_SHA,"different exact previous qualified host helper source")
    old=types.ModuleType("historical_neutral_helpers_only");old.__file__=str(p)
    exec(compile(p.read_bytes(),str(p),"exec"),old.__dict__)
    return old,old.load_helpers(repo)

def restore_previous(old,nd,repo,fixture,proof,archive):
    raw=nd.raw(archive,PREVIOUS_ZIP)
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        entries=z.infolist();by_name={x.filename:x for x in entries}
        req(len(entries)==len(by_name)==PREVIOUS_MEMBERS and sum(x.file_size for x in entries)==PREVIOUS_EXPANDED,
            "different exact previous neutral raw member count or expanded size")
        records={}
        for name,row in by_name.items():
            p=Path(name);mode=row.external_attr>>16
            req(name and p.as_posix()==name and not p.is_absolute() and ".." not in p.parts and "." not in p.parts
                and "\\" not in name and not row.is_dir() and not row.flag_bits&1 and stat.S_IFMT(mode) in (0,stat.S_IFREG)
                and 0<=row.file_size<=16*1024*1024,"different exact prior neutral regular raw member")
            b=z.read(row);req(len(b)==row.file_size,"different exact expanded member extent");records[name]=nd.pin(b)
        req(sha("".join(f"{n} {p['bytes']} {p['sha256']}\n" for n,p in sorted(records.items())).encode())==PREVIOUS_ROSTER_SHA,
            "different exact independently authenticated complete raw prior neutral member hashes")
        result_raw=z.read(by_name["RESULT.json"]);census_raw=z.read(by_name["ACTUAL-GENERATED-NEUTRAL-PHYSICAL-CENSUS.json"])
        req(sha(result_raw)==PREVIOUS_RESULT_SHA and sha(census_raw)==PREVIOUS_CENSUS_SHA,
            "different exact prior actual neutral result/census")
        result=old.checked_json(result_raw);census=old.checked_json(census_raw)
        req(result["status"]=="PASS" and result["actual_generated_owner_child_methods"]==2
            and result["actual_native_new_run_count"]==1 and result["prior_native_or_rust_reexecution"] is False
            and result["generated_original_main"] is False and result["original_treedb_storage_claim"] is False
            and result["actual_component_census"]==census and result["actual_component_receipt"]["sha256"]==PREVIOUS_RECEIPT_SHA
            and len(census)==24 and sum(p.endswith(".rs") for p in census)==19,"different actual prior neutral scope")
        for mode,row in zip(("debug","release"),result["profiles"],strict=True):
            req(row["mode"]==mode and row["actual_linked_rust_source_count"]==19
                and row["actual_generated_owner_guard_and_lower_call_audit_pass"] is True
                and row["stderr"]=={"bytes":527,"sha256":"ce6dae63e80eb7c2f790db58dd8134bb8756f6203e455aa97445c59364dbe2c5"}
                and row["stdout"]==nd.pin(b""),"different actual prior executed neutral behavior evidence")
        root=proof/"retained-actual-neutral-component";root.mkdir()
        prefix="actual-generated-neutral-component/"
        req({n[len(prefix):] for n in by_name if n.startswith(prefix)}==set(census),
            "different actual prior emitted component member scope")
        for name,expected in census.items():
            data=z.read(by_name[prefix+name]);req(nd.pin(data)==expected,"different actual prior emitted source bytes")
            nd.write(root/name,data)
        req(nd.census(root)==census,"different actual restored neutral physical census")
    old.validate_emission(nd,fixture,census,root)
    req(sha(nd.raw(repo/CURRENT_RESOURCE_PATH))==CURRENT_RESOURCE_SHA
        and nd.raw(repo/CURRENT_RESOURCE_PATH)==nd.raw(root/"src/go_native_local_resource.rs"),
        "current runtime is not byte-identical to prior actual emitted resource unit source")
    nd.freeze(root);nd.write(proof/"RETAINED-ACTUAL-NEUTRAL-PROOF.zip",raw)
    nd.emit(proof/"RETAINED-ACTUAL-NEUTRAL-RAW-MEMBER-PINS.json",records)
    nd.emit(proof/"ACTUAL-PRIOR-NEUTRAL-COMPONENT-CUSTODY.json",{"archive":nd.pin(raw),"members":len(records),
        "physical_emitted_files":len(census),"previous_actual_result_sha256":PREVIOUS_RESULT_SHA,
        "previous_actual_runtime_source_sha256":CURRENT_RESOURCE_SHA,"prior_native_or_application_reexecution":False})
    return root,census

def run_busy_unit(old,nd,proof,work,root,census):
    rustup=Path(shutil.which("rustup") or "").resolve(strict=True)
    base={"PATH":"/usr/bin:/bin","HOME":os.environ["HOME"],"RUSTUP_TOOLCHAIN":"1.93.1"}
    rust=Path(nd.run(proof,"rustc-path",[rustup,"which","rustc"],work,base)[0].decode().strip()).resolve(strict=True)
    cargo=Path(nd.run(proof,"cargo-path",[rustup,"which","cargo"],work,base)[0].decode().strip()).resolve(strict=True)
    nd.raw(rust,old.RUST_PIN);nd.raw(cargo,old.CARGO_PIN)
    tools=work/"busy-rust-tools";home=work/"busy-home";tmp=work/"busy-tmp";target=work/"busy-target";cargo_home=work/"busy-cargo-home"
    for p in (tools,home,tmp,target,cargo_home):p.mkdir()
    for name in ("cargo","rustc","rustdoc","cc","gcc","ar","as","ld"):
        ex=rust.parent/name if name in ("cargo","rustc","rustdoc") else Path(shutil.which(name) or "").resolve(strict=True)
        req(ex.is_file() and os.access(ex,os.X_OK),"missing actual focused Rust build tool")
        (tools/name).symlink_to(ex)
    env={"PATH":str(tools),"HOME":str(home),"TMPDIR":str(tmp),"CARGO_HOME":str(cargo_home),"RUSTC":str(rust),
        "CARGO_TARGET_DIR":str(target),"CARGO_NET_OFFLINE":"true","RUSTUP_TOOLCHAIN":"1.93.1","LC_ALL":"C","TZ":"UTC"}
    req(not shutil.which("go",path=env["PATH"]),"unexpected Go environment in actual focused Rust unit")
    try:
        stdout,stderr=nd.run(proof,"actual-busy-retired-focused-unit",[cargo,"test","--bin",old.BIN,"--offline","--locked",
            "--",BUSY_TEST,"--exact","--test-threads=1"],root,env,timeout=600)
    finally:
        req(nd.census(root)==census,"different immutable prior emitted crate after focused actual test")
    req(stdout.count(b"running 1 test")==1 and (b"test "+BUSY_TEST.encode()+b" ... ok") in stdout
        and stdout.count(b"test result: ok. 1 passed; 0 failed;")==1,
        "different actual exactly-one focused resource discriminant test result")
    candidates=[p for p in (target/"debug/deps").iterdir() if p.name.startswith(old.BIN+"-") and p.is_file()
        and os.access(p,os.X_OK) and p.suffix==""]
    req(len(candidates)==1,"different actual focused test-only harness executable count")
    exe=candidates[0];binary=nd.raw(exe);req(binary.startswith(b"\x7fELF"),"different actual focused test ELF")
    dep=nd.raw(exe.with_suffix(".d"));rules=[line for line in dep.decode().splitlines() if line.startswith(str(exe)+": ")]
    req(len(rules)==1,"missing unique actual focused harness dependency rule")
    inputs=rules[0].split(": ",1)[1].split();linked=[]
    for name in inputs:
        p=Path(name)
        req(".." not in p.parts and "." not in p.parts,"noncanonical actual focused source dependency")
        physical=p if p.is_absolute() else root/p
        req(physical.resolve(strict=True)==physical and root in physical.parents and physical.suffix==".rs",
            "different actual focused physical dependency path")
        linked.append(str(physical))
    req(len(linked)==len(set(linked)) and set(linked)=={str(root/p) for p in census if p.endswith(".rs")},
        "different actual focused harness linked source prerequisite closure")
    nd.write(proof/"actual-focused-busy-retired-test-elf",binary);nd.write(proof/"actual-focused-busy-retired-test.d",dep)
    result={"actual_test_name":BUSY_TEST,"actual_one_unit_passed":True,"actual_prior_runtime_source_sha256":CURRENT_RESOURCE_SHA,
        "actual_linked_rust_sources":19,"actual_test_harness":nd.pin(binary),"actual_test_dep_info":nd.pin(dep),
        "stdout":nd.pin(stdout),"stderr":nd.pin(stderr),"previous_native_or_application_reexecution":False}
    nd.emit(proof/"ACTUAL-FOCUSED-BUSY-RETIRED-UNIT.json",result)
    return result

def emit_current_source_only(old,nd,repo,proof,work,fixture,fixture_before,source,source_census,prior):
    go=Path(shutil.which("go") or "").resolve(strict=True);nd.raw(go,old.GO_PIN)
    home=work/"current-go-home";tmp=work/"current-go-tmp";gcache=work/"current-go-cache";gopath=work/"current-go-path";modcache=work/"current-go-modcache"
    for p in (home,tmp,gcache,gopath,modcache):p.mkdir()
    env={"PATH":str(go.parent)+":/usr/bin:/bin","HOME":str(home),"TMPDIR":str(tmp),
        "GOPATH":str(gopath),"GOMODCACHE":str(modcache),"GOCACHE":str(gcache),
        "GOTOOLCHAIN":"local","GOENV":"off","GOWORK":"off","GOFLAGS":"","GOOS":"linux","GOARCH":"amd64",
        "GOAMD64":"v1","CGO_ENABLED":"0","GOMAXPROCS":"2","GOTELEMETRY":"off","GOEXPERIMENT":"",
        "GODEBUG":"","GOFIPS140":"off","GOCACHEPROG":"","GOPROXY":"off","GONOPROXY":"none","GOSUMDB":"off","GOVCS":"*:off",
        "LC_ALL":"C","TZ":"UTC"}
    nd.run(proof,"current-go-telemetry-off",[go,"telemetry","off"],repo,env)
    keys=sorted(k for k in env if (k.startswith("GO") and k!="GOMAXPROCS") or k=="CGO_ENABLED")+["GOVERSION","GOROOT"]
    observed=old.checked_json(nd.run(proof,"current-go-effective-env",[go,"env","-json",*keys],repo,env)[0])
    req(all(observed[k]==("go1.26.3" if k=="GOVERSION" else str(go.parent.parent) if k=="GOROOT"
        else "" if k=="GOENV" else env[k]) for k in keys),"different exact current Go profile")
    emitted=proof/"actual-current-neutral-source-only-component"
    nd.run(proof,"actual-current-compiler-projected-source-only",[go,"test","-buildvcs=false","-count=1","-v","./internal/compiler",
        "-run",old.TEST_FILTER],repo,dict(env,RG_PROJECTED_HAS_NEUTRAL_OUT=str(emitted)),timeout=900)
    req(nd.census(fixture)==fixture_before and nd.census(source)==source_census and emitted.resolve(strict=True)==emitted,
        "different exact current neutral source-only physical custody")
    census=nd.census(emitted);receipt,receipt_raw=old.validate_emission(nd,fixture,census,emitted)
    changed=[p for p in sorted(set(prior)|set(census)) if p!=old.RECEIPT and prior.get(p)!=census.get(p)]
    result={"actual_current_source_emitted":True,"actual_current_receipt":nd.pin(receipt_raw),
        "actual_current_physical_census":census,"prior_actual_nonreceipt_physical_equivalence":not changed,
        "actual_nonreceipt_changed_paths":changed,"actual_current_application_executed":False,
        "actual_current_native_executed":False,"previous_runtime_evidence_historical":True}
    nd.emit(proof/"ACTUAL-CURRENT-SOURCE-ONLY-EQUIVALENCE.json",result);nd.freeze(emitted)
    req(not changed,"current emitted physical source changed; prior historical runtime cannot establish current source equivalence")
    return result

def main():
    global PHASE,PROOF
    p=argparse.ArgumentParser();p.add_argument("--repository",type=Path,required=True);p.add_argument("--evidence",type=Path,required=True)
    p.add_argument("--prior-actual",type=Path,required=True)
    a=p.parse_args();repo=a.repository.resolve(strict=True);proof=a.evidence
    req(proof.is_absolute() and proof.parent.resolve(strict=True)==proof.parent and not os.path.lexists(proof),
        "different fresh current follow-up proof path")
    proof.mkdir();PROOF=proof;work=proof.with_name(proof.name+"-work");work.mkdir()
    old,nd=historical_helpers(repo)
    PHASE="restore_exact_prior_emitted_neutral_crate_for_focused_new_unit"
    fixture,fixture_before,source,source_census=old.source_inputs(nd,repo,proof,work)
    prior,census=restore_previous(old,nd,repo,fixture,proof,a.prior_actual)
    PHASE="one_actual_focused_busy_retired_unit_only"
    busy=run_busy_unit(old,nd,proof,work,prior,census)
    PHASE="actual_current_focused_source_only_emission_equivalence"
    current=emit_current_source_only(old,nd,repo,proof,work,fixture,fixture_before,source,source_census,census)
    req(nd.census(prior)==census and nd.census(fixture)==fixture_before,"different final immutable prior emitted or fixture source")
    nd.emit(proof/"RESULT.json",{"schema":"go2rust-neutral-projected-has-source-only-and-focused-unit/v1","status":"PASS",
        "focused_new_runtime_unit":busy,"current_source_only_equivalence":current,
        "previous_native_or_application_execution":False,"prior_full_neutral_runtime_reexecution":False,
        "current_generated_application_executed":False,"current_original_native_executed":False})

if __name__=="__main__":
    try:main()
    except (OSError,ValueError,KeyError,TypeError,AttributeError,RuntimeError,subprocess.TimeoutExpired,zipfile.BadZipFile) as e:
        if PROOF is not None:(PROOF/"STOP.json").write_text(json.dumps({"phase":PHASE,"reason":str(e),
            "prior_native_or_application_reexecution":False},indent=2)+"\n")
        print("STOP: "+str(e),file=sys.stderr);sys.exit(1)
