#!/usr/bin/env python3
"""Actual ordinary opaque resource maintenance and independent regeneration.
The old native/Debug/Release run is retained. Only an actual changed caller
gets a new native reference. Never overwrite, adopt or alter prior output.
"""
import argparse,hashlib,json,os,re,shutil,stat,subprocess,sys,time,zipfile
from pathlib import Path,PurePosixPath

SOURCES={
  "testdata/typed_ir/direct_owner_catalog/go.mod": [
    "ec63772eb3825187a3450c10f43c7ade3586f88cb573f85d60845e7c656fc3f4",
    "original_go",
    "go.mod"
  ],
  "testdata/typed_ir/direct_owner_catalog/catalog/catalog.go": [
    "08135682db90ee82cd46fad2d9290512b2311428e5abd494ff0d63838a473493",
    "original_go",
    "catalog/catalog.go"
  ],
  "testdata/typed_ir/direct_owner_catalog/cmd/probe/main.go": [
    "3c200ce56bcbe6b81be16abcfa8e6e6404ad5a9a4d4fa14770f94692a6a72425",
    "original_go",
    "cmd/probe/main.go"
  ],
  "testdata/typed_ir/direct_owner_catalog/hand_operations.rs": [
    "b1871d07db9cf51c76989a9f0e75c3c46b645ca7931336fc9053872e62131062",
    "hand_source",
    "hand_operations.rs"
  ]
}
GO_PIN=(15434598,"d68b7abbc40d0844f673f6cf06ae3cded225c50437c6454fa37ef178d079fe65")
RUST_PIN=(656984,"bd1875234c27f9f0c9f9c700ade69f7e83d25e368f38407d32b4b0e2cbc2426d")
CARGO_PIN=(40754960,"6bbe4f5601b419b69ec2001b5e64c997770f620e1493ad7007b78e505457796f")

RETAINED_ZIP=(455377,"baa7e9821198999d2f90e894877ac8744a4e02d1d73fc467aa1dc01ee06f9050")
PRIOR_MANIFEST=(3526,"65220bdca23cf551315d95a4ec3ca0ac1c41d3baeb3faa06016fb4013faf37b9")
PRIOR_CENSUS=(4150,"cdd33db276c9b131e22a3ee8da2225ce1e00ab7210fbb4afe9b994232cd93a5a")
PRIOR_RESULT=(5848,"61c6443237b9a3c6034118ed50a43a0bbce59ac298629fbbb815d533cacb56d8")
REVISED_SOURCE_PATH="testdata/typed_ir/direct_owner_catalog_revision/main.go"
REVISED_SOURCE_SHA="0709d6c5ad5decb31a7b239c94b891f8c9233fa04cbbb2b48eb220d56f4bec5d"
EXPECTED=b"""disabled true true false
nil-owner true true false true
owners true true true false
first true true 2 2 41 42
fresh true 41 false
empty-missing true true 0 0 true true true true false true
last true 1 43
retired true true true true false true
independent true 53 true
root-identity false
"""
REVISED_EXPECTED=EXPECTED.replace(b"2 2 41 42",b"2 2 67 68").replace(b"fresh true 41",b"fresh true 67").replace(b"last true 1 43",b"last true 1 69").replace(b"independent true 53",b"independent true 79")
MARKER="go2rust-generated-ownership.json"
REPORT="go2rust-manual-maintenance.json"
RECEIPT="go2rust-manual-adapters.json"
PHASE="initial";PROOF=None
def req(ok,msg):
    if not ok:raise ValueError(msg)
def sha(b):return hashlib.sha256(b).hexdigest()
def pin(b):return {"bytes":len(b),"sha256":sha(b)}
def raw(p,expected=None):
    req(p.is_absolute() and p.resolve(strict=True)==p and stat.S_ISREG(p.lstat().st_mode),
        "different physical exact source/input "+str(p))
    b=p.read_bytes()
    if expected is not None:req((len(b),sha(b))==expected,"different exact physical binary "+str(p))
    return b
def write(p,b):
    p.parent.mkdir(parents=True,exist_ok=True)
    with p.open("xb") as f:f.write(b)
def emit(p,v):write(p,(json.dumps(v,indent=2,sort_keys=True)+"\n").encode())
def census(root):
    result={}
    for p in sorted(root.rglob("*")):
        req(not p.is_symlink(),"unexpected source symlink")
        if p.is_dir():continue
        result[p.relative_to(root).as_posix()]=pin(raw(p))
    return result
def freeze(root):
    for p in root.rglob("*"):p.chmod(stat.S_IMODE(p.stat().st_mode)&~0o222)
    root.chmod(stat.S_IMODE(root.stat().st_mode)&~0o222)
def run(proof,tag,argv,cwd,env,timeout=180,want=None):
    argv=[str(x) for x in argv]
    emit(proof/(tag+".request.json"),{"argv":argv,"cwd":str(cwd),"environment":env})
    start=time.monotonic_ns()
    try:r=subprocess.run(argv,cwd=cwd,env=env,stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,stderr=subprocess.PIPE,check=False,timeout=timeout)
    except subprocess.TimeoutExpired as exc:
        write(proof/(tag+".stdout"),exc.stdout or b"");write(proof/(tag+".stderr"),exc.stderr or b"")
        emit(proof/(tag+".status.json"),{"timed_out":True});raise
    write(proof/(tag+".stdout"),r.stdout);write(proof/(tag+".stderr"),r.stderr)
    emit(proof/(tag+".status.json"),{"exit":r.returncode,"elapsed_ns":time.monotonic_ns()-start,
        "stdout":pin(r.stdout),"stderr":pin(r.stderr)})
    req(r.returncode==(0 if want is None else want),"different actual process exit "+tag)
    return r.stdout,r.stderr


def strict_json(b):
    def object_from_pairs(pairs):
        obj={}
        for k,v in pairs:
            req(k not in obj,"duplicate JSON object key "+k)
            obj[k]=v
        return obj
    return json.loads(b,object_pairs_hook=object_from_pairs)


def canonical(v):
    return (json.dumps(v,indent=2,ensure_ascii=False).replace("<","\\u003c").replace(">","\\u003e").replace("&","\\u0026")+"\n").encode()

def open_prior(file):
    raw(file,RETAINED_ZIP)
    with zipfile.ZipFile(file) as z:
        entries=z.infolist();names=[i.filename for i in entries]
        req(len(names)==len(set(names))==153 and all(not i.is_dir() and not i.flag_bits&1
            and stat.S_IFMT(i.external_attr>>16) in (0,stat.S_IFREG)
            and not PurePosixPath(i.filename).is_absolute()
            and PurePosixPath(i.filename).as_posix()==i.filename
            and all(x not in (".","..") for x in PurePosixPath(i.filename).parts) and "\\" not in i.filename for i in entries),
            "different prior exact artifact member scope")
        def member(name,pin_value=None):
            data=z.read(name)
            if pin_value is not None:req((len(data),sha(data))==pin_value,"different prior exact member "+name)
            return data
        manifest=member("retained/adapters.json",PRIOR_MANIFEST)
        result=member("RESULT.json",PRIOR_RESULT)
        prior=strict_json(member("GENERATED-PHYSICAL-CENSUS.json",PRIOR_CENSUS))
        req(len(prior)==31 and {n[10:] for n in names if n.startswith("generated/")}==set(prior),"different retained whole physical crate")
        for name,row in prior.items():req(pin(member("generated/"+name))==row,"different previous emitted input "+name)
        status_pins={"retained/native-run":"89945e02a54f49fe782a4a96adcff7db552acb72ec25adefabf570bb3b070e78",
            "retained/debug-application":"129c484037380e79369476df008d9b4555b3e1aef9595088f8cf31240498b9ce",
            "release-application":"4a542e926929cb58f19e8741c62145609f0c1c369692fca603c7773346b61d8e"}
        streams={}
        for tag,digest in status_pins.items():
            status=member(tag+".status.json");req(sha(status)==digest,"different retained status "+tag)
            stdout=member(tag+".stdout");stderr=member(tag+".stderr");j=strict_json(status)
            req(j["exit"]==0 and j["stdout"]==pin(stdout) and j["stderr"]==pin(stderr)
                and stdout==b"" and stderr==EXPECTED,"different actual retained transcript")
            streams[tag]=(status,stdout,stderr)
        req(sha(EXPECTED)=="d47f21c85fd99a18222922964d8c8436d8a9000fb132a3fecf9a10c62c92b146","different independent retained oracle")
        # Use exact prior physical build inputs, not mere source manifest.
        linked=strict_json(member("release-ACTUAL-LINKED-RUST-SOURCE.json"))
        req(len(linked)==24 and all(prior[name]==row for name,row in linked.items()),"different retained linked source roster")
        return manifest,prior,linked,result,streams

def check_owned(out,manifest_bytes,source_rows,compiler_pin):
    manifest=strict_json(manifest_bytes);actual=census(out)
    report=strict_json(raw(out/REPORT));ledger=strict_json(raw(out/MARKER));receipt=strict_json(raw(out/RECEIPT))
    req(report["schema"]=="go2rust-manual-maintenance/owned-resource-v1" and report["manual_bodies"]==4
        and report["generated_bodies"]>0 and report["explicitly_promoted"]==[] and report["candidate_id"]==""
        and report["manual_manifest_sha256"]==sha(manifest_bytes) and report["compiler_sha256"]==compiler_pin["sha256"],
        "different actual maintenance report/source ownership")
    g=report["owned_resource"];res=manifest["resource"];a=receipt["owned_resource"]
    req(g["id"]==a["id"]=="go.resource/v1:"+res["package"]+"#"+res["type"]
        and g["manifest"]==manifest and g["input"]==res["rust_file"]=="hand_operations.rs"
        and g["snapshot"]==a["hand_path"]=="src/hand_operations.rs"
        and g["hand_sha256"]==a["hand_sha256"]==res["rust_sha256"]==actual[g["snapshot"]]["sha256"]
        and g["root_module"]==a["root_module_path"]=="src/generated_resource.rs"
        and g["root_module_sha256"]==a["root_module_sha256"]==actual[g["root_module"]]["sha256"]
        and g["runtime_sha256"]==a["runtime_sha256"]
        and all(actual[n]["sha256"]==digest for n,digest in g["runtime_sha256"].items()),
        "different actual group/source/hand/runtime relationship")
    expected={x["id"]:x for x in manifest["adapters"]}
    emitted={x["declaration_id"]:x for x in receipt["adapters"]}
    rows=report["declarations"]
    req(len(rows)==len({x["id"] for x in rows})==len(expected)==len(emitted)==4 and
        [x["id"] for x in rows]==sorted(expected),"different checked function ownership roster")
    for row in rows:
        src=expected[row["id"]];emitrow=emitted[row["id"]]
        req(row["ownership"]=="manual" and row["signature_sha256"]==src["abi_sha256"]==emitrow["owned_abi_sha256"]
            and row["go_file"]==src["go_file"] and row["go_sha256"]==src["go_sha256"]==source_rows[src["go_file"]]["sha256"]
            and row["declaration_sha256"]==src["declaration_sha256"] and row["body_sha256"]==src["body_sha256"]
            and row["rust_input"]==g["input"] and row["rust_sha256"]==g["hand_sha256"] and row["snapshot_path"]==g["snapshot"]
            and row["wrapper_path"]==emitrow["wrapper_path"]
            and row["counterpart"]==emitrow["original_rust"] and emitrow["source_path"]==g["snapshot"]
            and actual[row["wrapper_path"]]["sha256"]==emitrow["wrapper_sha256"]
            and emitrow["hand_symbol"]==src["hand"] and emitrow["owned_operation"]==src["mode"],
            "different actual per-function checked manual ownership")
    req(receipt["schema"]=="go2rust-manual-adapters/receipt-v6" and receipt["manifest_sha256"]==sha(manifest_bytes)
        and receipt["generated_package_initializers"]>0 and len(a["error_roots"])==2 and
        {x["id"]:x["source"] for x in a["error_roots"]}=={res["package"]+"#"+x["variable"]:x for x in manifest["error_roots"]},
        "different protected generated source error roots")
    req(ledger["schema"]=="go2rust-generated-ownership/owned-resource-v1" and len(ledger["files"])==len(actual)-1,
        "different explicit project ledger schema/count")
    owned={x["path"]:x for x in ledger["files"]}
    req(len(owned)==len(ledger["files"]) and set(owned)==set(actual)-{MARKER},"different physical complete project inventory")
    req(all({"bytes":x["bytes"],"sha256":x["sha256"]}==actual[n] for n,x in owned.items()),"different ledger physical digest")
    lg=ledger["group"]
    req(lg=={"id":g["id"],"input":g["input"],"snapshot":g["snapshot"],"sha256":g["hand_sha256"],"members":
        [{"id":row["id"],"wrapper":row["wrapper_path"]} for row in rows]},"different exact shared group wrapper index")
    snap=owned[g["snapshot"]]
    req(snap["role"]=="manual_resource_snapshot" and snap["owner"]==g["id"] and snap["input"]==g["input"]
        and snap["input_sha256"]==g["hand_sha256"] and sum(x["role"]=="manual_resource_snapshot" for x in owned.values())==1,
        "shared handwritten asset not exactly one physical snapshot")
    for row in rows:
        w=owned[row["wrapper_path"]];cp=owned[row["counterpart"]]
        req(w["role"]=="manual_resource_wrapper" and w["owner"]==row["id"] and w["input"]==g["input"]
            and w["input_sha256"]==g["hand_sha256"] and cp["role"]=="go_counterpart" and cp["input"]==row["go_file"]
            and cp["input_sha256"]==row["go_sha256"],"different actual wrapper/counterpart ownership")
    req(sum(x["role"]=="manual_resource_wrapper" for x in owned.values())==4,"different exact wrapper count")
    main=owned["src/go/cmd/probe/main.rs"]
    req(main["role"]=="go_counterpart" and main["input"]=="cmd/probe/main.go" and
        main["input_sha256"]==source_rows["cmd/probe/main.go"]["sha256"],"different actual generated source caller origin")
    return actual,report,ledger

def build_run(proof,work,out,prefix,expected,physical,cargo,rust_env,run_env):
    env=dict(rust_env,CARGO_TARGET_DIR=str(work/(prefix+"-target")))
    target=Path(env["CARGO_TARGET_DIR"]);target.mkdir()
    meta=strict_json(run(proof,prefix+"-cargo-metadata",[cargo,"metadata","--offline","--locked","--format-version","1"],out,env)[0])
    req(len(meta["packages"])==1 and len(meta["workspace_members"])==1,"unexpected external dependency")
    bins=[t for t in meta["packages"][0]["targets"] if t["kind"]==["bin"]];req(len(bins)==1,"different generated binary")
    name=bins[0]["name"];results={}
    required={n for n in physical if n.endswith(".rs") and (n.startswith("src/go/") or n.startswith("src/manual_adapter_") or n in ("src/hand_operations.rs","src/generated_resource.rs") or n.startswith("src/go_native_"))}
    freeze(out)
    for mode in ("debug","release"):
        tag=prefix+"-"+mode
        build,_=run(proof,tag+"-cargo-build",[cargo,"build","--offline","--locked","--message-format=json-render-diagnostics",
            *(["--release"] if mode=="release" else [])],out,env,timeout=300)
        records=[strict_json(line) for line in build.splitlines() if line.startswith(b"{")]
        matches=[x for x in records if x.get("reason")=="compiler-artifact" and x.get("executable") and x["target"]["kind"]==["bin"] and x["target"]["name"]==name]
        req(len(matches)==1 and any(x.get("reason")=="build-finished" and x.get("success") for x in records),"different actual generated Cargo target")
        exe=Path(matches[0]["executable"]).resolve(strict=True)
        req(exe==target/mode/name and Path(matches[0]["manifest_path"])==out/"Cargo.toml","different actual executable target")
        dep=raw(target/mode/(name+".d"));rules=[x for x in dep.decode().splitlines() if x.startswith(str(exe)+": ")]
        req(len(rules)==1,"missing actual executable dependency rule")
        inputs=rules[0].split(": ",1)[1].split()
        req(len(inputs)==len(set(inputs)),"duplicate actual executable inputs")
        linked={}
        for target_source in inputs:
            path=Path(target_source)
            if path.suffix!=".rs":continue
            req(path.is_absolute() and out in path.parents and path.resolve(strict=True)==path,"outside generated Rust source")
            rel=path.relative_to(out).as_posix()
            req(rel in physical and pin(raw(path))==physical[rel],"different actual linked source")
            linked[rel]=physical[rel]
        req(required<=set(linked),"missing actual linked caller/wrapper/hand/runtime source")
        emit(proof/(tag+"-ACTUAL-LINKED-RUST-SOURCE.json"),linked)
        write(proof/(tag+"-executable.d"),dep)
        ep=pin(raw(exe));stdout,stderr=run(proof,tag+"-application",[exe],work,run_env)
        req(stdout==b"" and stderr==expected and ep==pin(raw(exe)) and census(out)==physical,"different actual generated behavior/source")
        write(proof/(tag+"-application"),raw(exe))
        results[mode]={"linked":linked,"binary":ep,"stderr":pin(stderr)}
    req(results["debug"]["linked"]==results["release"]["linked"],"different actual D/R source inputs")
    return results

def main():
    global PHASE,PROOF
    parser=argparse.ArgumentParser()
    parser.add_argument("--repository",type=Path,required=True);parser.add_argument("--evidence",type=Path,required=True)
    parser.add_argument("--retained-direct-proof",type=Path,required=True)
    a=parser.parse_args();repo=a.repository.resolve(strict=True);proof=a.evidence
    req(sys.platform=="linux" and os.uname().machine=="x86_64" and proof.is_absolute() and proof.parent.resolve(strict=True)==proof.parent
        and not proof.exists() and repo not in proof.parents,"different fresh pinned Linux scope")
    proof.mkdir();PROOF=proof;work=proof.with_name(proof.name+"-work");work.mkdir()
    PHASE="retained_source_custody"
    manifest_bytes,prior,prior_linked,prior_result,streams=open_prior(a.retained_direct_proof)
    write(proof/"RETAINED-1007-RESULT.json",prior_result);write(proof/"RETAINED-MANIFEST.json",manifest_bytes)
    for tag,(status,stdout,stderr) in streams.items():
        for suffix,b in (("status.json",status),("stdout",stdout),("stderr",stderr)):write(proof/("prior-"+tag.replace("/","-")+"."+suffix),b)
    data={p:raw(repo/p) for p in SOURCES};req(all(sha(data[p])==SOURCES[p][0] for p in data),"different original source pins")
    revised=raw(repo/REVISED_SOURCE_PATH)
    orig=data["testdata/typed_ir/direct_owner_catalog/cmd/probe/main.go"]
    req(sha(revised)==REVISED_SOURCE_SHA and revised==orig.replace(b"Seed: 41",b"Seed: 67").replace(b"Seed: 53",b"Seed: 79"),"different caller-only change")
    def source_root(name,body):
        root=work/name;root.mkdir()
        for path,(_,_,relative) in SOURCES.items():write(root/relative,body if relative=="cmd/probe/main.go" else data[path])
        write(root/"adapters.json",manifest_bytes);freeze(root);return root
    original=source_root("source-active",orig);changed=source_root("source-revised",revised)
    src_before=census(original);new_src=census(changed)
    req({k for k in src_before if src_before[k]!=new_src[k]}=={"cmd/probe/main.go"},"different caller-only source delta")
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

    run(proof,"actual-shared-resource-maintenance-unit",[go,"test","-buildvcs=false","-count=1","./internal/compiler","-run","^TestTypedIROwnedMaintenance(SharedSnapshot|ReceiptRejectsMixedSemantics)$"],repo,go_env,timeout=300)
    compiler=work/"go2rust";run(proof,"compiler-build",[go,"build","-trimpath","-buildvcs=false","-o",compiler,"."],repo,go_env,timeout=300)
    compiler_pin=pin(raw(compiler));emit(proof/"ACTUAL-COMPILER.json",compiler_pin)
    compile_env=dict(go_env,PATH=str(go.parent)+":"+str(tools)+":/usr/bin:/bin")
    def translate(tag,src,out,previous=None,extra=(),want=0):
        args=[compiler,"translate","--backend","typed-ir","--source",src,"--package","./cmd/probe","--tests","omit","--postprocess","none",
            "--manual-adapters",src/"adapters.json","--manual-maintain","--out",out]
        if previous is not None:args+=["--manual-previous",previous]
        args+=list(extra)
        return run(proof,tag,args,work,compile_env,timeout=300,want=want)
    PHASE="fresh_actual_owned_resource_maintenance"
    active=proof/"active";translate("active-maintained-translate",original,active)
    active_physical,active_report,active_ledger=check_owned(active,manifest_bytes,src_before,compiler_pin);freeze(active)
    # Existing native and D/R are reusable only if all actual build-input
    # bytes (not just caller or hand file) exactly rejoin. No old native.
    exact_link_rejoin=(all(active_physical.get(n)==row for n,row in prior_linked.items()) and all(active_physical.get(n)==prior[n] for n in ("Cargo.toml","Cargo.lock")) and
        {n for n in active_physical if n.endswith(".rs")}=={n for n in prior if n.endswith(".rs")})
    # The actual prior full Rust source surface is also held exact.
    exact_link_rejoin=exact_link_rejoin and all(active_physical.get(n)==row for n,row in prior.items() if n.endswith(".rs"))
    baseline_profiles=None
    if not exact_link_rejoin:baseline_profiles=build_run(proof,work,active,"active",EXPECTED,active_physical,cargo,rust_env,run_env)
    req(census(active)==active_physical and census(original)==src_before,"active source/output mutated")
    PHASE="actual_caller_only_regeneration"
    fresh=proof/"regenerated";translate("caller-only-regenerate",changed,fresh,active)
    fresh_physical,fresh_report,fresh_ledger=check_owned(fresh,manifest_bytes,new_src,compiler_pin)
    req(fresh_report["declarations"]==active_report["declarations"]
        and fresh_report["owned_resource"]==active_report["owned_resource"] and fresh_report["source_sha256"]!=active_report["source_sha256"]
        and fresh_physical["src/go/cmd/probe/main.rs"]!=active_physical["src/go/cmd/probe/main.rs"]
        and fresh_physical["src/hand_operations.rs"]==active_physical["src/hand_operations.rs"]
        and census(active)==active_physical,"previous manual operation ownership/hand source changed")
    freeze(fresh)
    PHASE="actual_negative_regeneration_controls"
    controls=[]
    def mutable_copy(src,name):
        dst=work/name;shutil.copytree(src,dst,symlinks=True)
        for p in [dst,*dst.rglob("*")]:
            if not p.is_symlink():p.chmod(stat.S_IMODE(p.stat().st_mode)|0o200)
        return dst
    for label in ("edited-prior","missing-prior","unowned-prior","symlink-prior","retagged-old-ledger","wrong-shared-group","wrong-receipt-symbol","wrong-receipt-abi"):
        prior_copy=mutable_copy(active,label);hand=prior_copy/"src/hand_operations.rs"
        if label=="edited-prior":hand.write_bytes(raw(hand)+b"\n// edit")
        elif label=="missing-prior":hand.unlink()
        elif label=="unowned-prior":write(prior_copy/"unmanaged.rs",b"must not delete")
        elif label=="symlink-prior":hand.unlink();hand.symlink_to(active/"src/hand_operations.rs")
        else:
            marker=prior_copy/MARKER;ledger=strict_json(raw(marker))
            if label=="retagged-old-ledger":ledger["schema"]="go2rust-generated-ownership/v1"
            elif label=="wrong-shared-group":
                ledger["group"]["id"]+=".wrong"
                for row in ledger["files"]:
                    if row["role"]=="manual_resource_snapshot":row["owner"]=ledger["group"]["id"]
            else:
                receipt_file=prior_copy/RECEIPT;receipt=strict_json(raw(receipt_file))
                if label=="wrong-receipt-symbol":receipt["adapters"][1]["symbol"]=receipt["adapters"][0]["symbol"]
                else:receipt["adapters"][1]["owned_abi_sha256"]="a"*64
                body=canonical(receipt);receipt_file.write_bytes(body)
                for row in ledger["files"]:
                    if row["path"]==RECEIPT:row.update(pin(body))
            marker.write_bytes(canonical(ledger))
        def loose_census(root):
            return {p.relative_to(root).as_posix():("symlink",os.readlink(p)) if p.is_symlink() else pin(raw(p))
                for p in root.rglob("*") if p.is_symlink() or p.is_file()}
        before=loose_census(prior_copy);out=work/(label+"-out")
        _,err=translate(label,changed,out,prior_copy,want=2)
        expected_reason={
            "edited-prior":(b"different previous regular output file",b"edited previous generated output"),
            "missing-prior":(b"missing owned files in previous generated output",),
            "unowned-prior":(b"unowned file in previous generated output",),
            "symlink-prior":(b"symlink in previous generated output",),
            "retagged-old-ledger":(b"different explicit shared resource ownership",),
            "wrong-shared-group":(b"different shared resource ledger/report group",),
            "wrong-receipt-symbol":(b"different physical owned resource emission/report join",),
            "wrong-receipt-abi":(b"different physical owned resource emission/report join",)
        }[label]
        req(any(needle in err for needle in expected_reason) and not out.exists() and loose_census(prior_copy)==before and census(active)==active_physical,
            "different intended previous corrupt-output refusal or modified source: "+label)
        controls.append(label)
    for label in ("edited-hand-source","stale-owner-type","wrong-source-root"):
        source_copy=mutable_copy(changed,label)
        if label=="edited-hand-source":
            file=source_copy/"hand_operations.rs";file.write_bytes(raw(file)+b"\n// edit")
        elif label=="stale-owner-type":
            file=source_copy/"catalog/catalog.go";body=raw(file);needle=b"type Catalog struct {"
            req(body.count(needle)==1,"different actual owner type source")
            file.write_bytes(body.replace(needle,needle+b"\n\textra bool",1))
        else:
            file=source_copy/"go.mod";file.write_bytes(raw(file).replace(b"example.com/catalogownerprobe",b"example.com/wrongowner",1))
        before=census(source_copy);out=work/(label+"-out")
        _,err=translate(label,source_copy,out,active,want=2)
        expected_reason={
            "edited-hand-source":(b"exact shared user hand asset",),
            "stale-owner-type":(b"exact original nominal source file",b"exact original nominal TypeSpec pin"),
            "wrong-source-root":(b"no required module provides package",b"outside selected main module",b"actual checked resource package",b"cannot find module")
        }[label]
        req(any(needle in err for needle in expected_reason) and not out.exists() and census(source_copy)==before and census(active)==active_physical,
            "different intended stale-source refusal or modified source: "+label)
        controls.append(label)
    out=work/"candidate-out"
    _,err=translate("individual-promotion-refused",changed,out,active,extra=("--manual-candidate",fresh_report["declarations"][0]["id"]),want=2)
    req((b"owned resources require fresh ordinary direct command or explicit v7 maintenance" in err or b"owned resource maintenance requires explicit v7 report/regeneration only" in err) and not out.exists() and census(active)==active_physical,"opaque group individual promotion accepted or different guard")
    controls.append("individual-promotion-refused")
    PHASE="sole_revised_native_and_actual_regenerated_go_free_rust"
    native=work/"revised-native"
    run(proof,"revised-go-build",[go,"build","-trimpath","-buildvcs=false","-o",native,"./cmd/probe"],changed,go_env,timeout=180)
    native_pin=pin(raw(native));native_out,native_err=run(proof,"revised-native-run",[native],work,run_env)
    req(native_out==b"" and native_err==REVISED_EXPECTED and pin(raw(native))==native_pin,"different actual new caller native")
    write(proof/"revised-native-executable",raw(native))
    profiles=build_run(proof,work,fresh,"regenerated",native_err,fresh_physical,cargo,rust_env,run_env)
    req(census(active)==active_physical and census(fresh)==fresh_physical and census(original)==src_before and census(changed)==new_src
        and pin(raw(compiler))==compiler_pin and all(raw(repo/p)==data[p] for p in data) and raw(repo/REVISED_SOURCE_PATH)==revised,
        "prior/original/hand/compiler changed")
    emit(proof/"RESULT.json",{"schema":"actual-v7-owned-resource-maintenance/v1","status":"PASS",
        "active_manifest":pin(manifest_bytes),"compiler":compiler_pin,"active_prior_runtime_rejoined":exact_link_rejoin,
        "active_actual_profiles":baseline_profiles,"old_native_replayed":False,"old_debug_release_replayed":False,
        "revised_native":native_pin,"revised_stderr":pin(native_err),"profiles":profiles,"regenerated_prior_immutable":True,
        "function_ownership_count":4,"shared_hand_snapshot_count":1,"controls":controls,"original_TreeDB_execution":False})
    print("PASS explicit v7 resource function ownership and caller-only regeneration, prior and hand source preserved")

if __name__=="__main__":
    try:main()
    except (OSError,ValueError,KeyError,TypeError,IndexError,AttributeError,RuntimeError,subprocess.TimeoutExpired) as e:
        if PROOF is not None:emit(PROOF/"STOP.json",{"phase":PHASE,"reason":str(e)})
        print("STOP: "+str(e),file=sys.stderr);raise SystemExit(1)
