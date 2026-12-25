#!/usr/bin/env python3
"""Actual V10 derived caller-only ownership regeneration.
The exact prior actual 16-line native and D/R reference is retained; no old
native or old generated build is replayed when all physical executable
inputs rejoin. The revised ordinary caller adds only a discarded scalar.
"""
import argparse,hashlib,json,os,re,shutil,stat,subprocess,sys,types,zipfile
from pathlib import Path,PurePosixPath

V7_PATH="scripts/verify/verify-owned-v7-maintenance.py"
V7_SHA="4d39fd4c21fa9f239acdead7786089c6d89dc126bd9ab99e058aa706d4972f37"
V10_PATH="scripts/verify/verify-owned-v10-derived-ordinary-caller.py"
V10_SHA="3244f4bf66e20ab7cb01ae4758c9a510e71e1cf7935e8add1bb70d74eb9077e0"
REVISED_PATH="testdata/typed_ir/neutral_owned_resource/derived_maintenance_revision/main.go"
PRIOR_ZIP=(2548082,"d42700ddbf818079bfe923a6ac432d53900e34bd84d5acdff50db34dd725d962")
PRIOR_MANIFEST=(8889,"6b74828ebcece19ee81f6a7c38c6a760a3f18b37b46eb9230d4bea98b761be11")
PRIOR_CENSUS=(5381,"718824bc78b32ed991df681385121ba1dd9488f76bb05e5a2dde1864be5f2a80")
PRIOR_RESULT=(12816,"f61fa04a263c2e799fc15975f7ffe26b40b222b5594eaae76ea4e6b0cba138f3")
REPORT="go2rust-manual-maintenance.json"
MARKER="go2rust-generated-ownership.json"
RECEIPT="go2rust-manual-adapters.json"
PHASE="initial";PROOF=None

def req(ok,msg):
    if not ok:raise ValueError(msg)
def sha(b):return hashlib.sha256(b).hexdigest()
def pin(b):return {"bytes":len(b),"sha256":sha(b)}
def helper(path,digest):
    req(path.is_absolute() and path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode),"noncanonical exact helper")
    raw=path.read_bytes();req(sha(raw)==digest,"different exact helper bytes")
    m=types.ModuleType(path.stem);m.__file__=str(path);exec(compile(raw,str(path),"exec"),m.__dict__)
    return m

def retained(v7,v10,a,proof):
    v7.raw(a,PRIOR_ZIP)
    with zipfile.ZipFile(a) as z:
        rows=z.infolist();names=[i.filename for i in rows]
        req(len(names)==len(set(names))==123 and all(not i.is_dir() and not i.flag_bits&1
            and stat.S_IFMT(i.external_attr>>16) in (0,stat.S_IFREG)
            and not PurePosixPath(i.filename).is_absolute() and PurePosixPath(i.filename).as_posix()==i.filename
            and all(x not in (".","..") for x in PurePosixPath(i.filename).parts) and "\\" not in i.filename for i in rows),
            "different exact prior V10 archive member scope")
        def member(name,expected=None):
            b=z.read(name)
            if expected is not None:req((len(b),sha(b))==expected,"different exact prior member "+name)
            return b
        manifest=member("adapters.json",PRIOR_MANIFEST)
        prior=v7.strict_json(member("GENERATED-PHYSICAL-CENSUS.json",PRIOR_CENSUS))
        result=member("RESULT.json",PRIOR_RESULT)
        req(len(prior)==40 and {n[10:] for n in names if n.startswith("generated/")}==set(prior),"different prior full generated crate")
        for name,row in prior.items():req(pin(member("generated/"+name))==row,"different previous physical generated input "+name)
        links=v7.strict_json(member("release-ACTUAL-LINKED-RUST-SOURCE.json",(4485,"b80dbe8f51084373d28c3030ed81ccbf08f0ea6866e2afa7eeaeb495d1d00ab2")))
        req(links==v7.strict_json(member("debug-ACTUAL-LINKED-RUST-SOURCE.json",(4485,"b80dbe8f51084373d28c3030ed81ccbf08f0ea6866e2afa7eeaeb495d1d00ab2")))
            and len(links)==33 and all(prior[n]==r for n,r in links.items()),"different actual previous debug/release source prerequisites")
        statuses={"retained/native-run":"4d4774acce076fdcd7f94404c84592b9d4b08c9bb38ce0e1a1ec138964d8e1f6",
            "debug-application":"50b37cf1a57ff9d069c55b3dea7f24bf2c255be20fae9345bdadcc6c68b3ff81",
            "release-application":"b38ab75eb30f3280663134ce8f14540355814402a2df12067965ebc2f0e8b0f1"}
        req(pin(v10.EXPECTED)=={"bytes":448,"sha256":"33b35e9b1b680067eb148ccfd6c03815a16fc23417dbf6307ddbdec32019f255"},"different exact previous native")
        for tag,digest in statuses.items():
            status=member(tag+".status.json",(275,digest));out=member(tag+".stdout");err=member(tag+".stderr")
            j=v7.strict_json(status)
            req(j["exit"]==0 and j["stdout"]==pin(out) and j["stderr"]==pin(err) and out==b"" and err==v10.EXPECTED,
                "different previous actual native/Rust process")
            for suffix,b in (("status.json",status),("stdout",out),("stderr",err)):v7.write(proof/"retained"/(tag.replace("/","-")+"."+suffix),b)
        v7.write(proof/"retained"/"RESULT.json",result)
        v7.write(proof/"retained"/"adapters.json",manifest)
        v7.write(proof/"retained"/"GENERATED-PHYSICAL-CENSUS.json",member("GENERATED-PHYSICAL-CENSUS.json"))
        v7.emit(proof/"retained"/"LINKED-RUST.json",links)
        return manifest,prior,links

def check(v7,v10,out,manifest_bytes,source_data,compiler):
    actual=v7.census(out);manifest=v10.check_manifest(manifest_bytes)
    # Rejoin the actual current caller source and physical spans, rather than
    # treating the old caller's byte offsets/instance IDs as stable ABI.
    original_pin=v10.SOURCE_PINS["cmd/probe/main.go"]
    v10.SOURCE_PINS["cmd/probe/main.go"]=sha(source_data["cmd/probe/main.go"])
    try:v10.check_receipts(out,manifest,manifest_bytes,actual,source_data)
    finally:v10.SOURCE_PINS["cmd/probe/main.go"]=original_pin
    rr=v7.raw(out/RECEIPT);report=v7.strict_json(v7.raw(out/REPORT));ledger=v7.strict_json(v7.raw(out/MARKER));receipt=v7.strict_json(rr)
    g=report["derived_group"];owned=receipt["owned_resource"];child=owned["derived"]
    req(report["schema"]=="go2rust-manual-maintenance/owned-derived-v2" and report["manual_bodies"]==11 and report["generated_bodies"]>0
        and report["explicitly_promoted"]==[] and report["candidate_id"]==""
        and report["manual_manifest_sha256"]==sha(manifest_bytes) and report["compiler_sha256"]==compiler["sha256"]
        and report["actual_adapter_receipt_sha256"]==sha(rr),"different exact current derived maintenance report")
    req(g["manifest"]==manifest and g["owner_id"]==owned["id"]==v10.RESOURCE_ID and g["child_id"]==child["id"]==v10.CHILD_ID
        and g["interface"]==child["interface"] and g["derive_id"]==child["derive_declaration"] and g["parent_field"]==child["parent_field"]
        and g["hand_input"]=="hand_operations.rs" and g["hand_snapshot"]==owned["hand_path"]=="src/hand_operations.rs"
        and g["hand_sha256"]==owned["hand_sha256"]==v10.HAND_SHA==actual[g["hand_snapshot"]]["sha256"]
        and g["generated_method"]==child["generated_method"] and report["generated_counterpart_sha256"]==child["generated_method"]["original_rust_sha256"]
        and report["runtime_sha256"]==owned["runtime_sha256"]
        and set(g["error_roots"])=={x["id"] for x in owned["error_roots"]},
        "different exact derived stable source/hand/child/generated Copy report")
    rows=report["declarations"];by_id={x["declaration_id"]:x for x in receipt["adapters"]}
    specs={x["id"]:x for x in manifest["adapters"] if x["mode"]!="generated_method"}
    req(len(rows)==len(by_id)==len(specs)==11 and [r["id"] for r in rows]==sorted(specs)
        and set(by_id)==set(specs) and child["generated_method"]["declaration"] not in by_id,
        "different actual eleven manual operations vs original generated Copy")
    for row in rows:
        sp=specs[row["id"]];a=by_id[row["id"]]
        req(row["ownership"]=="manual" and row["signature_sha256"]==sp["abi_sha256"]==a["owned_abi_sha256"]
            and row["go_file"]==sp["go_file"] and row["go_sha256"]==sp["go_sha256"]==sha(source_data[sp["go_file"]])
            and row["declaration_sha256"]==sp["declaration_sha256"] and row["body_sha256"]==sp["body_sha256"]
            and row["rust_input"]==g["hand_input"] and row["rust_sha256"]==g["hand_sha256"]
            and row["snapshot_path"]==g["hand_snapshot"] and row["wrapper_path"]==a["wrapper_path"]
            and row["counterpart"]==a["original_rust"] and actual[a["wrapper_path"]]["sha256"]==a["wrapper_sha256"],
            "different actual per-function hand/counterpart ownership")
    req(ledger["schema"]=="go2rust-generated-ownership/owned-derived-v2" and ledger["child_id"]==g["child_id"]
        and ledger["generated_declaration"]==child["generated_method"]["declaration"]
        and ledger["generated_counterpart"]==child["generated_method"]["original_rust"]
        and ledger["actual_adapter_receipt_sha256"]==sha(rr),"different derived ownership role")
    physical={x["path"]:x for x in ledger["files"]}
    req(len(physical)==len(ledger["files"])==len(actual)-1 and set(physical)==set(actual)-{MARKER}
        and all({"bytes":x["bytes"],"sha256":x["sha256"]}==actual[n] for n,x in physical.items()),"different physical exact ownership ledger")
    req(ledger["group"]=={"id":g["owner_id"],"input":g["hand_input"],"snapshot":g["hand_snapshot"],"sha256":g["hand_sha256"],
        "members":[{"id":x["id"],"wrapper":x["wrapper_path"]} for x in rows]},"different exact shared group wrapper membership")
    req(physical[g["hand_snapshot"]]["role"]=="manual_resource_snapshot"
        and sum(x["role"]=="manual_resource_snapshot" for x in physical.values())==1
        and sum(x["role"]=="manual_resource_wrapper" for x in physical.values())==11
        and physical[ledger["generated_counterpart"]]["role"]=="go_counterpart",
        "different one shared hand snapshot and generated Copy counterpart roles")
    for row in rows:
        w=physical[row["wrapper_path"]];cp=physical[row["counterpart"]]
        req(w["role"]=="manual_resource_wrapper" and w["owner"]==row["id"] and w["input"]==g["hand_input"]
            and w["input_sha256"]==g["hand_sha256"] and cp["role"]=="go_counterpart" and cp["input"]==row["go_file"]
            and cp["input_sha256"]==row["go_sha256"],"different complete manual wrapper/counterpart ownership")
    main=physical["src/go/cmd/probe/main.rs"]
    req(main["role"]=="go_counterpart" and main["input"]=="cmd/probe/main.go" and main["input_sha256"]==sha(source_data["cmd/probe/main.go"]),
        "different actual generated ordinary caller ownership")
    return actual,report,ledger
def main():
    global PHASE,PROOF
    parser=argparse.ArgumentParser()
    parser.add_argument("--repository",type=Path,required=True)
    parser.add_argument("--evidence",type=Path,required=True)
    parser.add_argument("--retained-derived-proof",type=Path,required=True)
    a=parser.parse_args();repo=a.repository.resolve(strict=True);proof=a.evidence
    req(sys.platform=="linux" and os.uname().machine=="x86_64" and proof.is_absolute()
        and proof.parent.resolve(strict=True)==proof.parent and not proof.exists() and repo not in proof.parents,
        "different fresh pinned Linux scope")
    proof.mkdir();PROOF=proof;work=proof.with_name(proof.name+"-work");work.mkdir()
    v7=helper(repo/V7_PATH,V7_SHA);v10=helper(repo/V10_PATH,V10_SHA)
    raw=v7.raw;run=v7.run;emit=v7.emit;write=v7.write;freeze=v7.freeze;census=v7.census
    GO_PIN=v10.GO_PIN;RUST_PIN=v10.RUST_PIN;CARGO_PIN=v10.CARGO_PIN
    PHASE="retained_actual_derived_and_exact_caller_source"
    manifest_bytes,prior,prior_linked=retained(v7,v10,a.retained_derived_proof,proof)
    source_data={n:raw(repo/v10.FIXTURE/n) for n in v10.SOURCE_PINS}
    req(all(sha(source_data[n])==digest for n,digest in v10.SOURCE_PINS.items()),"different exact original source bytes")
    hand=raw(repo/v10.HAND_SOURCE);req(sha(hand)==v10.HAND_SHA,"different exact shared hand source")
    revised=raw(repo/REVISED_PATH);orig=source_data["cmd/probe/main.go"]
    req(sha(revised)=="2eed9741cbdb1934ece0d1a10749399a43a772e634dbcf4efad74ae738d38461"
        and orig.count(b"func main() {\n")==1
        and revised==orig.replace(b"func main() {\n",b"func main() {\n\tregenerationMarker := int64(7)\n\t_ = regenerationMarker\n",1),
        "different exact discarded scalar caller-only change")
    changed_data=dict(source_data,**{"cmd/probe/main.go":revised})
    def stage(name,data):
        root=work/name;root.mkdir()
        for n,b in data.items():write(root/n,b)
        write(root/"hand_operations.rs",hand);write(root/"adapters.json",manifest_bytes);freeze(root);return root
    original=stage("source-active",source_data);changed=stage("source-revised",changed_data)
    src_before=census(original);new_src=census(changed)
    req(set(src_before)==set(new_src) and {n for n in src_before if src_before[n]!=new_src[n]}=={"cmd/probe/main.go"},
        "different true caller-only input ownership")
    emit(proof/"ACTIVE-INPUTS.json",src_before);emit(proof/"REVISED-INPUTS.json",new_src)
    PHASE="actual_tools_and_compiler"
    go=Path(shutil.which("go") or "").resolve(strict=True);raw(go,GO_PIN)
    rustup=Path(shutil.which("rustup") or "").resolve(strict=True)
    launch={"PATH":"/usr/bin:/bin","HOME":os.environ["HOME"],"RUSTUP_TOOLCHAIN":"1.93.1"}
    rust=Path(run(proof,"rustc-path",[rustup,"which","rustc"],work,launch)[0].decode().strip()).resolve(strict=True)
    cargo=Path(run(proof,"cargo-path",[rustup,"which","cargo"],work,launch)[0].decode().strip()).resolve(strict=True)
    raw(rust,RUST_PIN);raw(cargo,CARGO_PIN)
    tools=work/"rust-tools";tools.mkdir();empty=work/"empty";empty.mkdir();home=work/"home";home.mkdir()
    tmp=work/"tmp";tmp.mkdir();gcache=work/"go-cache";gcache.mkdir();gopath=work/"go-path";gopath.mkdir()
    modcache=work/"module-cache";modcache.mkdir();cargo_home=work/"cargo-home";cargo_home.mkdir()
    target=work/"cargo-target";target.mkdir()
    for n in ("cargo","rustc","rustdoc","cc","gcc","ar","as","ld","ranlib","strip"):
        physical=rust.parent/n if n in ("cargo","rustc","rustdoc") else Path(shutil.which(n) or "").resolve(strict=True)
        req(physical.is_file() and os.access(physical,os.X_OK),"missing actual Rust build tool "+n)
        (tools/n).symlink_to(physical)
    go_env={"PATH":str(go.parent)+":/usr/bin:/bin","HOME":str(home),"TMPDIR":str(tmp),
        "GOPATH":str(gopath),"GOMODCACHE":str(modcache),"GOCACHE":str(gcache),
        "GOTOOLCHAIN":"local","GOENV":"off","GOWORK":"off","GOFLAGS":"","GOOS":"linux","GOARCH":"amd64",
        "GOAMD64":"v1","CGO_ENABLED":"0","GOMAXPROCS":"2","GOTELEMETRY":"off","GOEXPERIMENT":"",
        "GODEBUG":"","GOFIPS140":"off","GOCACHEPROG":"","GOPROXY":"off","GONOPROXY":"none","GOSUMDB":"off","GOVCS":"*:off",
        "LC_ALL":"C","TZ":"UTC"}
    run(proof,"go-telemetry-off",[go,"telemetry","off"],repo,go_env)
    keys=sorted(k for k in go_env if (k.startswith("GO") and k!="GOMAXPROCS") or k=="CGO_ENABLED")+["GOVERSION","GOROOT"]
    observed=json.loads(run(proof,"go-effective-env",[go,"env","-json",*keys],repo,go_env)[0])
    req(all(observed[k]==("go1.26.3" if k=="GOVERSION" else str(go.parent.parent) if k=="GOROOT"
        else "" if k=="GOENV" else go_env[k]) for k in keys),"different actual Go profile")
    rust_env={"PATH":str(tools),"HOME":str(home),"TMPDIR":str(tmp),"RUSTUP_TOOLCHAIN":"1.93.1",
        "RUSTC":str(rust),"CARGO_HOME":str(cargo_home),"CARGO_TARGET_DIR":str(target),
        "CARGO_NET_OFFLINE":"true","LC_ALL":"C","TZ":"UTC"}
    run_env=dict(rust_env,PATH=str(empty))
    req(not shutil.which("go",path=rust_env["PATH"]) and not shutil.which("go",path=run_env["PATH"]),"unexpected Go on Rust PATH")
    run(proof,"rustc-version",[rust,"--version","--verbose"],work,rust_env)
    run(proof,"cargo-version",[cargo,"--version","--verbose"],work,rust_env)

    run(proof,"actual-derived-maintenance-unit",[go,"test","-buildvcs=false","-count=1","./internal/compiler","-run","^TestTypedIROwnedDerivedMaintenanceOwnership$"],repo,go_env,timeout=300)
    compiler=work/"go2rust";run(proof,"compiler-build",[go,"build","-trimpath","-buildvcs=false","-o",compiler,"."],repo,go_env,timeout=300)
    compiler_pin=pin(raw(compiler));emit(proof/"ACTUAL-COMPILER.json",compiler_pin)
    compile_env=dict(go_env,PATH=str(go.parent)+":"+str(tools)+":/usr/bin:/bin")
    def translate(tag,src,out,previous=None,trusted=None,extra=(),want=0):
        args=[compiler,"translate","--backend","typed-ir","--source",src,"--package","./cmd/probe","--tests","omit","--postprocess","none",
            "--manual-adapters",src/"adapters.json","--manual-maintain","--out",out]
        if previous is not None:args+=["--manual-previous",previous]
        if trusted is not None:args+=["--manual-previous-ledger-sha256",trusted]
        args+=list(extra)
        return run(proof,tag,args,work,compile_env,timeout=300,want=want)
    PHASE="actual_active_derived_ownership"
    active=proof/"active";translate("active-maintained-translate",original,active)
    active_physical,active_report,active_ledger=check(v7,v10,active,manifest_bytes,source_data,compiler_pin)
    freeze(active)
    exact_link_rejoin=(all(active_physical.get(n)==row for n,row in prior_linked.items())
        and all(active_physical.get(n)==prior[n] for n in ("Cargo.toml","Cargo.lock"))
        and {n for n in active_physical if n.endswith(".rs")}=={n for n in prior if n.endswith(".rs")}
        and all(active_physical.get(n)==row for n,row in prior.items() if n.endswith(".rs")))
    baseline=None
    if not exact_link_rejoin:baseline=v7.build_run(proof,work,active,"active",v10.EXPECTED,active_physical,cargo,rust_env,run_env)
    req(census(active)==active_physical and census(original)==src_before,"active source/output mutated")
    # External trusted active export anchor, separate from its own ledger.
    emit(proof/"ACTIVE-IMMUTABLE-EXPORT.json",active_physical)
    trusted_ledger=active_physical[MARKER]["sha256"]
    req(not active_report.get("previous_ledger_sha256") and sha(raw(active/MARKER))==trusted_ledger,
        "different exact explicit trusted active ledger anchor")
    PHASE="actual_caller_only_derived_regeneration"
    fresh=proof/"regenerated";translate("caller-only-regenerate",changed,fresh,active,trusted_ledger)
    fresh_physical,fresh_report,fresh_ledger=check(v7,v10,fresh,manifest_bytes,changed_data,compiler_pin)
    old_group=json.loads(json.dumps(active_report["derived_group"]));new_group=json.loads(json.dumps(fresh_report["derived_group"]))
    # Generated counterpart bytes can be re-rendered by a new compiler;
    # current caller/dispatch IR IDs are not stable hand source contracts.
    old_group["generated_method"].pop("original_rust_sha256");new_group["generated_method"].pop("original_rust_sha256")
    req(old_group==new_group and fresh_report["declarations"]==active_report["declarations"]
        and fresh_report["previous_ledger_sha256"]==trusted_ledger
        and fresh_report["source_sha256"]!=active_report["source_sha256"]
        and fresh_physical["src/go/cmd/probe/main.rs"]!=active_physical["src/go/cmd/probe/main.rs"]
        and fresh_physical["src/hand_operations.rs"]==active_physical["src/hand_operations.rs"]
        and census(active)==active_physical,"different true regenerated caller/manual ownership")
    freeze(fresh)
    PHASE="actual_adverse_derived_ownership_controls"
    def mutable_copy(src,name):
        dst=work/name;shutil.copytree(src,dst,symlinks=True)
        for p in [dst,*dst.rglob("*")]:
            if not p.is_symlink():p.chmod(stat.S_IMODE(p.stat().st_mode)|0o200)
        return dst
    def loose(root):
        return {p.relative_to(root).as_posix():("symlink",os.readlink(p)) if p.is_symlink() else pin(raw(p))
            for p in root.rglob("*") if p.is_symlink() or p.is_file()}
    controls=[]
    for label in ("edited-hand","missing-hand","unowned-prior","symlink-hand","retagged-v7-ledger","wrong-child-ledger",
        "fake-copy-manual-member","wrong-child-operation-owner","wrong-receipt-abi","duplicate-root-symbol","stale-generated-counterpart"):
        old=mutable_copy(active,label);handfile=old/"src/hand_operations.rs"
        if label=="edited-hand":handfile.write_bytes(raw(handfile)+b"\n// edit")
        elif label=="missing-hand":handfile.unlink()
        elif label=="unowned-prior":write(old/"unmanaged.rs",b"do not delete")
        elif label=="symlink-hand":handfile.unlink();handfile.symlink_to(active/"src/hand_operations.rs")
        else:
            marker=old/MARKER;ledger=v7.strict_json(raw(marker))
            if label=="retagged-v7-ledger":ledger["schema"]="go2rust-generated-ownership/owned-resource-v1"
            elif label=="wrong-child-ledger":ledger["child_id"]+=".wrong"
            elif label=="fake-copy-manual-member":
                ledger["group"]["members"].append({"id":ledger["generated_declaration"],"wrapper":ledger["generated_counterpart"]})
            else:
                receipt=v7.strict_json(raw(old/RECEIPT));report=v7.strict_json(raw(old/REPORT))
                if label=="wrong-child-operation-owner":
                    row=next(x for x in receipt["adapters"] if x["operation_owner"]=="child");row["operation_owner"]="owner"
                elif label=="wrong-receipt-abi":receipt["adapters"][0]["owned_abi_sha256"]="a"*64
                elif label=="duplicate-root-symbol":receipt["owned_resource"]["error_roots"][1]["symbol"]=receipt["owned_resource"]["error_roots"][0]["symbol"]
                elif label=="stale-generated-counterpart":
                    receipt["owned_resource"]["derived"]["generated_method"]["original_rust_sha256"]="b"*64
                    report["derived_group"]["generated_method"]["original_rust_sha256"]="b"*64
                    report["generated_counterpart_sha256"]="b"*64
                rb=v7.canonical(receipt);(old/RECEIPT).write_bytes(rb)
                report["actual_adapter_receipt_sha256"]=sha(rb);ledger["actual_adapter_receipt_sha256"]=sha(rb)
                pb=v7.canonical(report);(old/REPORT).write_bytes(pb)
                for r in ledger["files"]:
                    if r["path"]==RECEIPT:r.update(pin(rb))
                    if r["path"]==REPORT:r.update(pin(pb))
            marker.write_bytes(v7.canonical(ledger))
        before=loose(old);out=work/(label+"-out")
        # Deliberately supply the mutated ledger digest to independently test
        # the structural join controls, distinct from the genuine trusted
        # original ledger rejection below.
        _,err=translate(label,changed,out,old,sha(raw(old/MARKER)),want=2)
        reasons={
            "edited-hand":(b"different previous regular output file",b"edited previous generated output"),
            "missing-hand":(b"missing owned files in previous generated output",),
            "unowned-prior":(b"unowned file in previous generated output",),
            "symlink-hand":(b"symlink in previous generated output",),
            "retagged-v7-ledger":(b"different explicit derived ownership",),
            "wrong-child-ledger":(b"different explicit derived report/physical ownership",),
            "fake-copy-manual-member":(b"different explicit derived ownership",),
            "wrong-child-operation-owner":(b"different physical owned derived emission/report join",),
            "wrong-receipt-abi":(b"different physical owned derived emission/report join",),
            "duplicate-root-symbol":(b"different physical owned derived emission/report join",),
            "stale-generated-counterpart":(b"different physical owned derived emission/report join",b"different actual generated Copy counterpart bytes")
        }[label]
        req(any(r in err for r in reasons) and not out.exists() and loose(old)==before and census(active)==active_physical,
            "different measured intended derived prior refusal or prior mutation "+label)
        controls.append(label)
    for label,anchor in (("missing-trusted-ledger",None),("wrong-trusted-ledger","a"*64)):
        out=work/(label+"-out")
        _,err=translate(label,changed,out,active,anchor,want=2)
        expected=b"requires explicit trusted previous ownership ledger SHA256" if anchor is None else b"differs from explicit trusted SHA256"
        req(expected in err and not out.exists() and census(active)==active_physical,"different trusted prior anchor refusal "+label)
        controls.append(label)
    forged=work/"wrong-child-ledger";out=work/"forged-old-anchor-out"
    _,err=translate("coherent-forged-ledger-original-trust",changed,out,forged,trusted_ledger,want=2)
    req(b"differs from explicit trusted SHA256" in err and not out.exists() and census(active)==active_physical,
        "coherent modified prior accepted against independent trusted original ledger")
    controls.append("coherent-forged-ledger-original-trust")
    out=work/"candidate-out"
    _,err=translate("individual-promotion-refused",changed,out,active,trusted_ledger,extra=("--manual-candidate",fresh_report["declarations"][0]["id"]),want=2)
    req((b"owned resource maintenance" in err or b"owned resources require" in err) and not out.exists() and census(active)==active_physical,
        "individual opaque derived operation implicit promotion admitted")
    controls.append("individual-promotion-refused")
    PHASE="actual_regenerated_go_free_debug_release_against_retained_native"
    profiles=v7.build_run(proof,work,fresh,"regenerated",v10.EXPECTED,fresh_physical,cargo,rust_env,run_env)
    req(census(active)==active_physical and census(fresh)==fresh_physical and census(original)==src_before and census(changed)==new_src
        and pin(raw(compiler))==compiler_pin and raw(repo/v10.HAND_SOURCE)==hand and raw(repo/REVISED_PATH)==revised
        and all(raw(repo/v10.FIXTURE/n)==b for n,b in source_data.items()),"different immutable prior/source/hand/compiler after regeneration")
    emit(proof/"RESULT.json",{"schema":"actual-v10-derived-resource-maintenance/v1","status":"PASS",
        "active_manifest":pin(manifest_bytes),"compiler":compiler_pin,"active_prior_runtime_rejoined":exact_link_rejoin,
        "active_actual_profiles":baseline,"old_native_replayed":False,"old_debug_release_replayed":False,
        "revised_native_replayed":False,"revised_stderr":pin(v10.EXPECTED),"profiles":profiles,"regenerated_prior_immutable":True,
        "trusted_previous_ledger_sha256":trusted_ledger,"manual_function_ownership_count":11,"generated_copy_owned_counterpart":True,"shared_hand_snapshot_count":1,
        "controls":controls,"original_TreeDB_execution":False})
if __name__=="__main__":
    try:main()
    except (OSError,ValueError,KeyError,TypeError,IndexError,AttributeError,RuntimeError,subprocess.TimeoutExpired) as e:
        if PROOF is not None:
            (PROOF/"STOP.json").write_text(json.dumps({"phase":PHASE,"reason":str(e)},indent=2)+"\n")
        print("STOP: "+str(e),file=sys.stderr);raise SystemExit(1)
