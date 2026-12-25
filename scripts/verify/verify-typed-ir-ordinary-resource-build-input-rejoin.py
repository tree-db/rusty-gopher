#!/usr/bin/env python3
"""Current ordinary translation vs independently qualified #897 build-input bytes.

No historical binary, native Go application, generated Rust app, rustc or Cargo
is executed. The old exact fixture is restaged from its pinned protected source
and the current translator runs once for each old retained variant. Equality
of actual build-input bytes under the same checked Go profile permits rejoining
the earlier actual Go-free debug/release execution evidence; a difference is
a STOP, not a new runtime result.
"""
import argparse
import hashlib
import importlib.util
import json
import os
from pathlib import Path
import stat
import subprocess
import sys
import zipfile

LEDGER_REL = "testdata/typed_ir/dual_local_resource_neutral/verify/historical-pr897-sixth-ordinary-positive-member-ledger.json"
LEDGER_PIN = (67091, "e97631de915ea21ecf05801c2ee01d59818ba3e3479019a434266e0519e182e6")
ARCHIVE_ID = 17820775881
ARCHIVE_PIN = (30637759, "c1d56ac65a4c1a0c57dfd218e135611c11877c2041ef88b081c4dcb706d0884c")
PREFIX = "ordinary-local-resources-proof/"
TOOL_PATH = PREFIX + "TOOL-CUSTODY.json"
HELPERS = {
    "neutral-dual-local-resource-custody.py": "778468a4603aee37ee323f07225fa4731a9b744f1177a623769cb89969e4b16a",
    "neutral-dual-local-resource-process.py": "3e0b2b7f5acadbfc4fc6352583183d6eb7eed65c8642087fdf6aa5e892ceee80",
    "neutral-dual-local-resource-typed-use.py": "946f342cca7bd8754904d7cea7381c2f92687323bea5fe546ab767a81edd30f0",
    "neutral-dual-local-resource-physical.py": "a8ca84c431831cf34666a6a350240fd1cd465a9d6c59e2688c10137a4b3852d5",
}
GO_PRESEED = {"artifact_id":17777774358,"artifact_bytes":89017249,
    "artifact_sha256":"a8a51576fb2b7d9991801fb9d03103ec2cf2663c3d79b595ef449c0125a7f7e1",
    "tar_member":"toolchain/go1.26.3.linux-amd64.tar.gz","tar_bytes":66862230,
    "tar_sha256":"2b2cfc7148493da5e73981bffbf3353af381d5f93e789c82c79aff64962eb556",
    "actual_go_bytes":15434598,"actual_go_sha256":"d68b7abbc40d0844f673f6cf06ae3cded225c50437c6454fa37ef178d079fe65"}
PROFILE_KEYS = ("GOOS","GOARCH","GOAMD64","CGO_ENABLED","GOTOOLCHAIN","GOENV","GOFLAGS",
                "GOEXPERIMENT","GODEBUG","GOCACHEPROG","GOFIPS140","GOWORK","GOPROXY",
                "GOSUMDB","GONOPROXY","GOVCS")
VARIANTS = ("baseline","revised")

def require(ok, message):
    if not ok:
        raise ValueError(message)

def sha(data):
    return hashlib.sha256(data).hexdigest()

def pin(data):
    return {"bytes":len(data), "sha256":sha(data)}

def read_regular(path):
    require(path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode),
            "noncanonical ordinary rejoin input: "+str(path))
    return path.read_bytes()

def write_json(path, value):
    path.write_text(json.dumps(value,indent=2,sort_keys=True)+"\n",encoding="utf-8")

def load_helper(repo, name):
    path=repo/"scripts/verify"/name
    require(sha(read_regular(path))==HELPERS[name],"different previously qualified helper: "+name)
    spec=importlib.util.spec_from_file_location("ordinary_rejoin_"+name.replace("-","_").replace(".py",""),path)
    mod=importlib.util.module_from_spec(spec)
    spec.loader.exec_module(mod)
    return mod

def retained_process(work, label, argv, cwd, env):
    start=subprocess.run([str(x) for x in argv],cwd=cwd,env=env,stdin=subprocess.DEVNULL,
                         stdout=subprocess.PIPE,stderr=subprocess.PIPE,check=False,timeout=300)
    (work/(label+".stdout")).write_bytes(start.stdout)
    (work/(label+".stderr")).write_bytes(start.stderr)
    (work/(label+".status")).write_text(str(start.returncode)+"\n")
    require(start.returncode==0 and start.stderr==b"",
            "current ordinary rejoin process refused or emitted stderr: "+label)
    return start.stdout

def ledger_files(rows, prefix):
    return {name[len(prefix):]:{"bytes":row["bytes"],"sha256":row["sha256"]}
            for name,row in rows.items() if name.startswith(prefix)}

def build_inputs(rows):
    return {name:row for name,row in rows.items()
            if name.startswith("src/") or name in {"Cargo.toml","Cargo.lock"}}

def changes(previous, current):
    return [{"path":name,"prior":previous.get(name),"current":current.get(name)}
            for name in sorted(set(previous)|set(current)) if previous.get(name)!=current.get(name)]

def run(a):
    repo=a.repository.resolve(strict=True)
    require(a.repository==repo and a.evidence.is_absolute()
            and a.evidence.parent.resolve(strict=True)==a.evidence.parent
            and not os.path.lexists(a.evidence) and repo not in a.evidence.parents,
            "expected exact physical checkout and fresh external evidence root")
    # Prevent imports of the already checked helper modules from creating
    # untracked Python bytecode inside the repository.
    sys.dont_write_bytecode=True
    ledger_raw=read_regular(repo/LEDGER_REL)
    require((len(ledger_raw),sha(ledger_raw))==LEDGER_PIN,"different independent actual #897 ledger")
    ledger=json.loads(ledger_raw)
    require(ledger["artifact"]=={"id":ARCHIVE_ID,"bytes":ARCHIVE_PIN[0],"sha256":ARCHIVE_PIN[1]}
            and ledger["ordinary_complete_positive"] is True and len(ledger["members"])==250,
            "different completed actual ordinary proof")
    rows={row["path"]:row for row in ledger["members"]}
    require(len(rows)==250 and rows[TOOL_PATH]["dir"] is False,"different retained member roster")
    # Accept a previously retained exact single JSON member to avoid
    # another large archive fetch. If only the pinned archive is available,
    # verify its bytes once and read this small regular member without
    # extracting any historical executable, source tree or workload.
    if a.historical_tool_custody is not None:
        tool_raw=read_regular(a.historical_tool_custody.resolve(strict=True))
    else:
        artifact=a.historical_artifact.resolve(strict=True)
        raw=read_regular(artifact)
        require((len(raw),sha(raw))==ARCHIVE_PIN,"different exact historical ordinary archive")
        with zipfile.ZipFile(artifact) as archive:
            matches=[info for info in archive.infolist() if info.filename==TOOL_PATH]
            require(len(matches)==1 and not matches[0].is_dir()
                    and matches[0].file_size==rows[TOOL_PATH]["bytes"],
                    "different exact historical tool custody member")
            tool_raw=archive.read(matches[0])
    require(pin(tool_raw)=={"bytes":rows[TOOL_PATH]["bytes"],"sha256":rows[TOOL_PATH]["sha256"]},
            "different independently authenticated historical tool custody")
    prior_tools=json.loads(tool_raw)
    go=a.go.resolve(strict=True)
    compiler=a.compiler.resolve(strict=True)
    go_pin=pin(read_regular(go))
    compiler_pin=pin(read_regular(compiler))
    # The current workflow must have restored the entire pinned Go SDK
    # tar with the existing exact source-custody helper, not substituted
    # a same-version shell binary with different GOROOT contents.
    goroot=go.parent.parent
    sdk_receipt=a.go_toolchain_custody.resolve(strict=True)
    sdk_raw=read_regular(sdk_receipt)
    sdk=json.loads(sdk_raw)
    require(goroot.resolve(strict=True)==goroot and sdk_receipt==goroot.parent/"TOOLCHAIN-CUSTODY.json"
            and sdk["schema"]=="go2rust-v1-current-compiler-retained-go-toolchain/v1"
            and all(sdk[k]==v for k,v in GO_PRESEED.items())
            and sdk["actual_go_binary"]==str(go) and go_pin=={"bytes":GO_PRESEED["actual_go_bytes"],
                "sha256":GO_PRESEED["actual_go_sha256"]}
            and all(sdk[k] is False for k in ("toolchain_acquired","old_native_execution","rust_execution",
                "executable_invoked_by_restore")),"different exact restored Go SDK/tree custody")
    require(os.access(go,os.X_OK) and os.access(compiler,os.X_OK)
            and go_pin["sha256"]==prior_tools["go"]["sha256"],
            "different actual Go binary from prior qualification")
    custody=load_helper(repo,"neutral-dual-local-resource-custody.py")
    process=load_helper(repo,"neutral-dual-local-resource-process.py")
    typed=load_helper(repo,"neutral-dual-local-resource-typed-use.py")
    physical=load_helper(repo,"neutral-dual-local-resource-physical.py")
    output=a.evidence
    output.mkdir(mode=0o700)
    (output/"HISTORICAL-TOOL-CUSTODY.json").write_bytes(tool_raw)
    (output/"CURRENT-GO-SDK-CUSTODY.json").write_bytes(sdk_raw)
    tools, home, tmp=(output/name for name in ("go-tools","go-home","go-tmp"))
    for d in (tools,home,tmp):
        d.mkdir()
    (tools/"go").symlink_to(go)
    old_env=prior_tools["go_profile"]
    go_env={k:v for k,v in old_env.items() if k not in ("PATH","HOME","TMPDIR")}
    go_env.update(PATH=str(tools),HOME=str(home),TMPDIR=str(tmp),GOROOT=str(goroot))
    require(all(go_env[k]==old_env[k] for k in PROFILE_KEYS)
            and go_env["GOENV"]=="off" and go_env["GOTOOLCHAIN"]=="local"
            and go_env["GOPROXY"]=="off" and go_env["GOSUMDB"]=="off"
            and go_env["CGO_ENABLED"]=="0","different exact historical selected Go profile")
    actual_variants={}
    for variant in VARIANTS:
        work=output/variant
        work.mkdir()
        source=work/"source"
        generated=work/"generated"
        staged=custody.stage_source(repo,source,variant,process.MANIFEST_NAME)
        expected_source=ledger_files(rows,PREFIX+variant+"/source/")
        require(len(expected_source)==14 and staged["source_snapshot"]["files"]==expected_source,
                "current staged input different from exact prior checked source: "+variant)
        cache=work/"go-cache"
        cache.mkdir()
        env=dict(go_env)
        for key,name in (("GOCACHE","build"),("GOPATH","path"),("GOMODCACHE","mod")):
            p=cache/name
            p.mkdir()
            env[key]=str(p)
        require(retained_process(work,"go-version",[go,"version"],source,env)
                ==b"go version go1.26.3 linux/amd64\n","different exact current Go version")
        profile=json.loads(retained_process(work,"go-profile",
                           [go,"env","-json",*PROFILE_KEYS,"GOROOT","GOCACHE","GOPATH","GOMODCACHE"],source,env))
        require(profile["GOENV"]=="" and profile["GOROOT"]==str(goroot)
                and all(profile[k]==old_env[k] for k in PROFILE_KEYS if k!="GOENV")
                and all(profile[k]==env[k] for k in ("GOCACHE","GOPATH","GOMODCACHE")),
                "different actual current effective Go profile")
        argv=[compiler,"translate","--backend","typed-ir","--source",source,"--package",custody.ENTRY,
              "--tests","omit","--postprocess","none","--manual-local-resources",source/process.MANIFEST_NAME,
              "--out",generated]
        write_json(work/"REQUEST.json",{"argv":[str(x) for x in argv],"environment":env,
                   "compiler":compiler_pin,"go":go_pin})
        retained_process(work,"translate",argv,source,env)
        require(custody.inventory(source)==staged["source_snapshot"],"current translator mutated source")
        checked=process.ordinary_physical_project(source,generated,custody,staged)
        verified=physical.verify_generated(source,generated,variant,staged["manifest"],checked,typed)
        require(len(verified["required_linked_sources"])==28 and len(verified["physical_sites"])==77
                and len(verified["body_ranges"])==15 and len(verified["root_ranges"])==3
                and len(verified["assets"])==22,"different current actual physical ordinary resource proof")
        write_json(work/"VERIFIED-PHYSICAL-RESOURCE.json",verified)
        expected=ledger_files(rows,PREFIX+variant+"/generated/")
        actual=checked["inventory"]["files"]
        previous_build,current_build=build_inputs(expected),build_inputs(actual)
        require(len(expected)==48 and len(previous_build)==42,
                "different independently qualified historical executable source roster")
        diff=changes(previous_build,current_build)
        metadata_diff=changes({k:v for k,v in expected.items() if k not in previous_build},
                              {k:v for k,v in actual.items() if k not in current_build})
        receipt={"source_files":len(expected_source),"historical_generated_files":len(expected),
                 "current_generated_files":len(actual),"historical_build_input_count":len(previous_build),
                 "current_build_input_count":len(current_build),"build_input_differences":diff,
                 "metadata_differences":metadata_diff,"current_generated_inventory":actual,
                 "exact_prior_build_inputs":not diff,"new_native_execution":False,
                 "new_rust_execution":False,"new_cargo_execution":False}
        write_json(work/"REJOIN.json",receipt)
        require(not diff,"current emitted ordinary build input differs; prior runtime proof cannot be reused: "+variant)
        actual_variants[variant]=receipt
    require(pin(read_regular(go))==go_pin and pin(read_regular(compiler))==compiler_pin
            and read_regular(sdk_receipt)==sdk_raw and read_regular(repo/LEDGER_REL)==ledger_raw,
            "current tool/SDK custody/prior ledger changed during rejoin")
    custody.recheck_original(repo)
    write_json(output/"RESULT.json",{"schema":"go2rust-current-ordinary-build-input-retained-rejoin/v1",
        "status":"PASS","historical_artifact_id":ARCHIVE_ID,"historical_artifact_sha256":ARCHIVE_PIN[1],
        "historical_tool_custody":pin(tool_raw),"current_go":go_pin,"current_compiler":compiler_pin,
        "current_go_sdk_custody":pin(sdk_raw),"effective_goroot":str(goroot),
        "actual_current_translations":len(VARIANTS),"exact_prior_build_input_variants":actual_variants,
        "historical_native_rust_evidence_rejoined":True,"historical_binary_executed":False,
        "current_native_app_executed":False,"current_rust_app_executed":False,
        "current_cargo_executed":False,"new_tree_db_provider_grant":False})

if __name__=="__main__":
    parser=argparse.ArgumentParser(description=__doc__)
    for flag in ("repository","compiler","go","go-toolchain-custody","evidence"):
        parser.add_argument("--"+flag,required=True,type=Path)
    prior=parser.add_mutually_exclusive_group(required=True)
    prior.add_argument("--historical-tool-custody",type=Path)
    prior.add_argument("--historical-artifact",type=Path)
    try:
        run(parser.parse_args())
    except (OSError,ValueError,TypeError,KeyError,IndexError,RuntimeError,subprocess.TimeoutExpired,zipfile.BadZipFile) as exc:
        print("STOP: "+str(exc),file=sys.stderr)
        raise SystemExit(1)
