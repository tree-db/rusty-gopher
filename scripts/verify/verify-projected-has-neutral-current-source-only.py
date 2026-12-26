#!/usr/bin/env python3
"""Current source-only neutral Has requalification. Exact prior focused Busy unit and prior actual neutral source/ELFs retained, never run again.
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

def restore_focused_actual(old,nd,repo,fixture,proof,archive):
    raw=nd.raw(archive,(7236051,"8061cd4fc6d651c24fc3de80f9de4d8abafbe8ee8f3ccaed7176d1cc8857d853"))
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        entries=z.infolist();by_name={x.filename:x for x in entries};records={}
        req(len(entries)==len(by_name)==81 and sum(x.file_size for x in entries)==14646532,
            "different exact prior focused actual count or expanded size")
        for name,row in by_name.items():
            p=Path(name);mode=row.external_attr>>16
            req(name and p.as_posix()==name and not p.is_absolute() and ".." not in p.parts and "." not in p.parts
                and "\\" not in name and not row.is_dir() and not row.flag_bits&1 and stat.S_IFMT(mode) in (0,stat.S_IFREG)
                and 0<=row.file_size<=16*1024*1024,"different exact prior focused regular raw member")
            data=z.read(row);req(len(data)==row.file_size,"different prior exact expanded member extent");records[name]=nd.pin(data)
        req(sha("".join(f"{n} {p['bytes']} {p['sha256']}\n" for n,p in sorted(records.items())).encode())
            =="ec0533ce93d1895c7bce1d6efaa1859956a9db9a2276260b76b1ca0a0fa9e62b","different exact prior focused raw roster")
        result_raw=z.read(by_name["RESULT.json"]);unit_raw=z.read(by_name["ACTUAL-FOCUSED-BUSY-RETIRED-UNIT.json"])
        req(sha(result_raw)=="0b059f6966e9c06d6067b42157c6060562529324630a8ab1791d7f70554b3170"
            and sha(unit_raw)=="8b9e47e95eb348200ade86dcd88aa88060ca60bdf3e62021794d1ecaad2bb690","different prior actual focused result/unit receipt")
        result=old.checked_json(result_raw);unit=old.checked_json(unit_raw)
        req(result["status"]=="PASS" and result["focused_new_runtime_unit"]==unit
            and unit["actual_test_name"]==BUSY_TEST and unit["actual_one_unit_passed"] is True
            and unit["previous_native_or_application_reexecution"] is False and result["prior_full_neutral_runtime_reexecution"] is False
            and result["current_source_only_equivalence"]["prior_actual_nonreceipt_physical_equivalence"] is True
            and not result["current_source_only_equivalence"]["actual_nonreceipt_changed_paths"],
            "different previously actual focused Busy and source-equivalence scope")
        nested=proof.with_name(proof.name+"-work")/"prior-neutral-raw-for-restore.zip"
        nd.write(nested,z.read(by_name["RETAINED-ACTUAL-NEUTRAL-PROOF.zip"]));nested.chmod(0o444)
    prior,census=restore_previous(old,nd,repo,fixture,proof,nested)
    req(result["current_source_only_equivalence"]["actual_current_physical_census"]==census,
        "different previously checked physical current/old source equality")
    nd.write(proof/"RETAINED-ACTUAL-FOCUSED-NEUTRAL-PROOF.zip",raw)
    nd.emit(proof/"RETAINED-ACTUAL-FOCUSED-NEUTRAL-RAW-PINS.json",records)
    nd.write(proof/"RETAINED-ACTUAL-FOCUSED-BUSY-UNIT.json",unit_raw)
    return prior,census,result

def restore_latest_source_only_actual(old,nd,repo,fixture,proof,archive):
    raw=nd.raw(archive,(11646434,"ef125bf21de8fe65f97fc0617128cb89481458b5e742a1582176dad0687bcc8b"))
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        entries=z.infolist();by_name={x.filename:x for x in entries};records={}
        req(len(entries)==len(by_name)==69 and sum(x.file_size for x in entries)==12002431,
            "different exact most recent source-only actual count or expanded size")
        for name,row in by_name.items():
            p=Path(name);mode=row.external_attr>>16
            req(name and p.as_posix()==name and not p.is_absolute() and ".." not in p.parts and "." not in p.parts
                and "\\" not in name and not row.is_dir() and not row.flag_bits&1 and stat.S_IFMT(mode) in (0,stat.S_IFREG)
                and 0<=row.file_size<=16*1024*1024,"different exact latest prior source-only raw member")
            data=z.read(row);req(len(data)==row.file_size,"different exact latest prior expanded member extent");records[name]=nd.pin(data)
        req(sha("".join(f"{n} {p['bytes']} {p['sha256']}\n" for n,p in sorted(records.items())).encode())
            =="ca095c998e94bd58278b35a77f130e16b4c8e64e4da5b39b47de65a2af7f2bd0",
            "different exact latest actual source-only raw roster")
        latest_raw=z.read(by_name["RESULT.json"]);equivalence_raw=z.read(by_name["ACTUAL-CURRENT-SOURCE-ONLY-EQUIVALENCE.json"])
        req(sha(latest_raw)=="09e16efb2eb66440bd29c1eaf565af25ba0b6b27ec4c83aa9ddadc58abf35fe5"
            and sha(equivalence_raw)=="7249f2de9e5e39811f80209442da9d32593cd43f26a4c56cd9cf9dba291870bd",
            "different prior latest actual source-only raw result/equivalence")
        latest=old.checked_json(latest_raw);eq=old.checked_json(equivalence_raw)
        req(latest["schema"]=="go2rust-neutral-projected-has-current-source-only-equivalence/v1" and latest["status"]=="PASS"
            and latest["current_source_only_equivalence"]==eq and eq["actual_current_source_emitted"] is True
            and eq["prior_actual_nonreceipt_physical_equivalence"] is True and not eq["actual_nonreceipt_changed_paths"]
            and latest["prior_focused_busy_unit_reexecution"] is False and latest["previous_native_or_application_execution"] is False
            and latest["prior_full_neutral_runtime_reexecution"] is False
            and latest["current_generated_application_executed"] is False and latest["current_original_native_executed"] is False,
            "different latest previous actual source-only no replay scope")
        census=eq["actual_current_physical_census"];prefix="actual-current-neutral-source-only-component/"
        req(len(census)==24 and {n[len(prefix):] for n in by_name if n.startswith(prefix)}==set(census),
            "different exact latest emitted actual source census")
        for name,pinrow in census.items():
            req(nd.pin(z.read(by_name[prefix+name]))==pinrow,"different exact latest actual emitted source bytes")
        nested=proof.with_name(proof.name+"-work")/"prior-focused-raw-for-restore.zip"
        nd.write(nested,z.read(by_name["RETAINED-ACTUAL-FOCUSED-NEUTRAL-PROOF.zip"]));nested.chmod(0o444)
    prior,prior_census,previous=restore_focused_actual(old,nd,repo,fixture,proof,nested)
    req(census==prior_census and latest["prior_actual_focused_runtime_unit_retained_not_reexecuted"]==previous["focused_new_runtime_unit"],
        "different latest actual source physical equality or prior exact Busy receipt")
    nd.write(proof/"RETAINED-LATEST-ACTUAL-NEUTRAL-SOURCE-ONLY-PROOF.zip",raw)
    nd.emit(proof/"RETAINED-LATEST-ACTUAL-NEUTRAL-SOURCE-ONLY-RAW-PINS.json",records)
    nd.write(proof/"RETAINED-LATEST-ACTUAL-NEUTRAL-SOURCE-ONLY-RESULT.json",latest_raw)
    return prior,prior_census,previous,latest

def main():
    global PHASE,PROOF
    p=argparse.ArgumentParser();p.add_argument("--repository",type=Path,required=True);p.add_argument("--evidence",type=Path,required=True)
    p.add_argument("--prior-current-source-only-actual",type=Path,required=True)
    a=p.parse_args();repo=a.repository.resolve(strict=True);proof=a.evidence
    req(proof.is_absolute() and proof.parent.resolve(strict=True)==proof.parent and not os.path.lexists(proof),
        "different fresh current source-only follow-up proof path")
    proof.mkdir();PROOF=proof;work=proof.with_name(proof.name+"-work");work.mkdir()
    old,nd=historical_helpers(repo)
    PHASE="restore_exact_prior_actual_focused_unit_and_emitted_neutral_crate"
    fixture,fixture_before,source,source_census=old.source_inputs(nd,repo,proof,work)
    prior,census,previous,latest=restore_latest_source_only_actual(old,nd,repo,fixture,proof,a.prior_current_source_only_actual)
    PHASE="actual_current_focused_source_only_emission_equivalence"
    current=emit_current_source_only(old,nd,repo,proof,work,fixture,fixture_before,source,source_census,census)
    req(nd.census(prior)==census and nd.census(fixture)==fixture_before,"different final immutable prior emitted or fixture source")
    nd.emit(proof/"RESULT.json",{"schema":"go2rust-neutral-projected-has-current-source-only-equivalence/v1","status":"PASS",
        "prior_actual_focused_runtime_unit_retained_not_reexecuted":previous["focused_new_runtime_unit"],"current_source_only_equivalence":current,
        "prior_latest_actual_source_only_proof_retained_not_reexecuted":True,
        "previous_native_or_application_execution":False,"prior_full_neutral_runtime_reexecution":False,
        "prior_focused_busy_unit_reexecution":False,"current_generated_application_executed":False,"current_original_native_executed":False})

if __name__=="__main__":
    try:main()
    except (OSError,ValueError,KeyError,TypeError,AttributeError,RuntimeError,subprocess.TimeoutExpired,zipfile.BadZipFile) as e:
        if PROOF is not None:(PROOF/"STOP.json").write_text(json.dumps({"phase":PHASE,"reason":str(e),
            "prior_native_or_application_reexecution":False},indent=2)+"\n")
        print("STOP: "+str(e),file=sys.stderr);sys.exit(1)
