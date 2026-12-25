#!/usr/bin/env python3
"""Exact retained-source slices CPUID register tuple host witness.

A closed explicit profile pins selected original source subset/old object
custody, an authored observer and handwritten Rust. Exactly one fresh
narrow Go native observer, pure Rust tests and same-host D/R Rust.
Never execute/link an old selected object or an original DB/application.
"""
import argparse
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import stat
import subprocess

BMI_HELPER_SHA="efbc4e419e67f56593b4ceb480ee09be0d8c6d97d8f125bd729edc26b3fa8bfd"
SOURCE_HELPER_SHA="f8212dd3290c2e673ced420853734f8cab71403fb336b0641b720917efc741ab"

def main():
    ap=argparse.ArgumentParser()
    ap.add_argument("--repo",type=Path,required=True)
    ap.add_argument("--fixture",type=Path,required=True)
    ap.add_argument("--native-artifact",type=Path,required=True)
    ap.add_argument("--out",type=Path,required=True)
    args=ap.parse_args()
    import hashlib
    sha=lambda raw:hashlib.sha256(raw).hexdigest()
    repo=args.repo.resolve(strict=True)
    def req(ok,msg):
        if not ok:raise RuntimeError(msg)
    req(repo==args.repo and args.fixture.resolve(strict=True)==args.fixture and args.fixture.is_relative_to(repo),
        "different exact source subset fixture path")
    bmi=repo/"scripts/verify/qualify-archived-startup-bmi-host.py"
    sourcehelper=repo/"scripts/verify/census-treedb-original-selected-foreign-objects.py"
    req(sha(bmi.read_bytes())==BMI_HELPER_SHA and sha(sourcehelper.read_bytes())==SOURCE_HELPER_SHA,
        "different exact reviewed prior host/source custody helpers")
    b=runpy.run_path(str(bmi),run_name="prior_cpu_host_witness_helpers")
    h=runpy.run_path(str(sourcehelper),run_name="retained_cpu_source_helpers")
    physical,write,emit,record,selected_names=(b[n] for n in ("physical","write","emit","record","selected_names"))
    proof=args.out
    req(proof.is_absolute() and not proof.exists() and proof.resolve()==proof,"different fresh source subset witness path")
    proof.mkdir()
    profile_raw=physical(args.fixture/"profile.json")
    def closed_pairs(items):
        out={}
        for k,v in items:
            req(k not in out,"duplicate explicit source subset profile key")
            out[k]=v
        return out
    profile=json.loads(profile_raw,object_pairs_hook=closed_pairs)
    def keys(obj,want):
        req(type(obj)==dict and set(obj)==set(want),"different closed explicit source subset profile fields")
    keys(profile,["schema","owner","module","version","go_language","source_subset","source_slices","object","historical_manifest","authored","scope"])
    req(profile["schema"]=="go2rust-retained-startup-cpuid-source-slices/v1","different witness source subset schema")
    owner,module,version,language=(profile[k] for k in ("owner","module","version","go_language"))
    req(owner==module and re.fullmatch(r"[a-zA-Z0-9._/-]+",owner) and
        re.fullmatch(r"v[0-9][a-zA-Z0-9.\-]*",version) and re.fullmatch(r"1\.[0-9]+(?:\.[0-9]+)?",language),
        "different explicit original source owner/version/language")
    source_rows=profile["source_subset"]
    req(type(source_rows)==list and 1<=len(source_rows)<=32,"different bounded source subset roster")
    source_names={}
    for r in source_rows:
        keys(r,["name","role","bytes","sha256"])
        name=r["name"]
        req(Path(name).name==name and name not in source_names and r["role"] in ("go","assembly") and
            name.endswith(".go" if r["role"]=="go" else ".s") and type(r["bytes"])==int and 0<r["bytes"]<=8<<20 and
            re.fullmatch(r"[0-9a-f]{64}",r["sha256"]),"different exact selected source subset file pin")
        source_names[name]=r
    obj=profile["object"]
    keys(obj,["source","member","archive_bytes","archive_sha256","object_bytes","object_sha256","prior_nm_bytes","prior_nm_sha256"])
    req(obj["source"] in source_names and source_names[obj["source"]]["role"]=="assembly" and
        obj["member"]==h["member_name"](obj["source"]),"different explicit selected assembly object member")
    for k,cap in (("archive_bytes",128<<20),("object_bytes",32<<20),("prior_nm_bytes",4<<20)):
        req(type(obj[k])==int and 0<obj[k]<=cap,"different bounded original object extent")
    for k in ("archive_sha256","object_sha256","prior_nm_sha256"):
        req(re.fullmatch(r"[0-9a-f]{64}",obj[k]),"different explicit original object digest")
    authored=profile["authored"]
    keys(authored,["go_main","rust_kernel","rust_main","license"])
    authored_raw={}
    for kind,r in authored.items():
        keys(r,["file","sha256"])
        req(Path(r["file"]).name==r["file"] and re.fullmatch(r"[0-9a-f]{64}",r["sha256"]),"different authored witness source pin")
        raw=physical(args.fixture/r["file"])
        req(sha(raw)==r["sha256"],"different authored witness source bytes: "+kind)
        authored_raw[kind]=raw
    req(profile["scope"]=="fresh_exact_source_slices_two_cpuid_register_tuple_functions_same_logical_cpu_no_detect_or_other_foreign_calls",
        "different explicit narrow CPUID witness scope")
    keys(profile["historical_manifest"],["go_mod_sha256","module_h1","go_mod_sum"])
    slices=profile["source_slices"]
    req(type(slices)==list and len(slices)==3,"different bounded original source slices")
    for x in slices:
        keys(x,["file","start","end","sha256","role"])
        req(x["file"] in source_names and source_names[x["file"]]["role"]=="go" and type(x["start"])==int and type(x["end"])==int and
            0<=x["start"]<x["end"]<=source_names[x["file"]]["bytes"] and re.fullmatch(r"[0-9a-f]{64}",x["sha256"]),"different exact original source slice extent")
    req([x["role"] for x in slices]==["bodyless_declarations","private_callable_globals","original_registration_helper"],
        "different explicit original source slice roles")
    write(proof/"exact-profile.json",profile_raw)
    native=h["Retained"](args.native_artifact,h["NATIVE"])
    source_raw=native.read("reader-proof/source.json",h["SOURCE_SNAPSHOT"])
    selection_raw=native.read("reader-proof/selection.stdout",h["SELECTION"])
    original=json.loads(source_raw);selected=h["row_stream"](selection_raw)
    records={p["path"]:p for p in original["packages"]}
    req(len(selected)==len(records)==168 and set(selected)==set(records),"different actual original retained source graph")
    row=selected[owner];prior=records[owner]
    req(row["Module"]["Path"]==module and row["Module"]["Version"]==version and row["Module"]["GoVersion"]==language and
        not row["Module"].get("Replace") and row["Export"]==prior["export_path"] and prior["export_sha256"]==obj["archive_sha256"],
        "different exact original source/selected export ownership")
    original_dir=proof/"retained-original-source-subset";original_dir.mkdir()
    captured={}
    for name,r in source_names.items():
        selected_role=row["GoFiles"] if r["role"]=="go" else row["SFiles"]
        req(name in selected_role,"source subset file absent from actual selected driver")
        f=[x for x in prior["files"] if x["role"]==r["role"] and x["name"]==name]
        req(len(f)==1 and f[0]["sha256"]==r["sha256"] and f[0]["bytes"]==r["bytes"],"different exact selected source subset file")
        raw=native.content(r["sha256"],r["bytes"]);captured[name]=raw;write(original_dir/name,raw)
    archive=native.content(obj["archive_sha256"],obj["archive_bytes"])
    write(original_dir/"selected-original-export.a",archive)
    members=h["ar_members"](archive)
    expected={h["member_name"](name) for name in row["SFiles"]}|{"__.PKGDEF","_go_.o"}
    req(len(members)==len(expected)==len(row["SFiles"])+2 and {x["name"] for x in members}==expected,"different exact original assembly member roster")
    member=next(x for x in members if x["name"]==obj["member"])
    data=archive[member["offset"]:member["offset"]+member["bytes"]]
    req(record(data)=={"bytes":obj["object_bytes"],"sha256":obj["object_sha256"]},"different exact retained original object")
    write(original_dir/obj["member"],data)
    emit(proof/"source-object-custody.json",{"historical_manifest_pins_not_recomputed":profile["historical_manifest"],"owner":owner,"module":module,"version":version,"go_language":language,
         "original_selected_go_files":row["GoFiles"],"original_selected_assembly_files":row["SFiles"],
         "selected_source_subset":{k:record(v) for k,v in captured.items()},"archive":record(archive),"object":record(data),
         "prior_nm":{"bytes":obj["prior_nm_bytes"],"sha256":obj["prior_nm_sha256"],"reexecuted":False},
         "original_native_app_executed":False,"old_object_linked_or_executed":False,"provider_grant":False})
    extracted=[]
    for x in slices:
        data=captured[x["file"]][x["start"]:x["end"]]
        req(sha(data)==x["sha256"],"different original source slice bytes")
        extracted.append(data);write(original_dir/(x["role"]+".bin"),data)
    prefix=b"package main\n\n"+extracted[0]+extracted[1]+b"\n"+extracted[2]
    req(authored_raw["go_main"].startswith(prefix+b"\nfunc init() { initCPU() }\n"),
        "different exact original declaration/global/registration source slices")
    # The old complete source files are custody-only. The new Go main
    # combines the disclosed three exact slices and the new observer; the
    # full original selected assembly file (all five definitions) is
    # reassembled as fresh source. No original Detect execution.
    app=proof/"fresh-go-host-witness";app.mkdir()
    write(app/"main.go",authored_raw["go_main"])
    write(app/obj["source"],captured[obj["source"]])
    write(app/"go.mod",("module "+module+"\n\ngo "+language+"\n").encode())
    allowed=sorted(os.sched_getaffinity(0))
    req(bool(allowed),"no actual allowed CPU affinity")
    cpu=allowed[0];os.sched_setaffinity(0,{cpu})
    req(os.sched_getaffinity(0)=={cpu},"different exact inherited same-logical-CPU affinity")
    emit(proof/"cpu-affinity.json",{"prior_allowed":allowed,"selected":cpu,"actual":sorted(os.sched_getaffinity(0)),"all_children_inherit_single_cpu":True})
    rust=proof/"fresh-rust-host-witness";rust.mkdir()
    kernel=authored["rust_kernel"]["file"]
    req(kernel.endswith(".rs") and kernel!="main.rs","different actual handwritten module source")
    write(rust/kernel,authored_raw["rust_kernel"]);write(rust/"main.rs",authored_raw["rust_main"])
    write(proof/"UPSTREAM-LICENSE",authored_raw["license"])
    emit(proof/"hand-inputs.json",{kernel:record(authored_raw["rust_kernel"]),"main.rs":record(authored_raw["rust_main"])})
    private=proof/"private-profile";private.mkdir()
    for name in ("home","tmp","gopath","modcache","gocache"):(private/name).mkdir()
    go=Path(shutil.which("go") or "").resolve(strict=True);rustup=Path(shutil.which("rustup") or "").resolve(strict=True)
    env={"PATH":str(go.parent)+":/usr/bin:/bin","HOME":str(private/"home"),"TMPDIR":str(private/"tmp"),"LANG":"C","LC_ALL":"C",
      "GOTOOLCHAIN":"local","GOENV":"off","GOWORK":"off","GOTELEMETRY":"off","GOOS":"linux","GOARCH":"amd64",
      "GOAMD64":"v1","CGO_ENABLED":"0","GOFLAGS":"","GOEXPERIMENT":"","GODEBUG":"","GOFIPS140":"off","GOCACHEPROG":"",
      "GO111MODULE":"on","GOPATH":str(private/"gopath"),"GOMODCACHE":str(private/"modcache"),"GOCACHE":str(private/"gocache"),
      "GOPROXY":"off","GONOPROXY":"none","GOSUMDB":"off","GOVCS":"*:off","GOMAXPROCS":"2"}
    run=h["bounded_process"]
    def command(tag,argv,cwd=app,timeout=180,limit=128<<20):
        return run(proof,tag,argv,cwd,env,timeout,limit)
    v,err,st=command("go-version",[go,"version"])
    req(st.get("exit")==0 and not err and v==b"go version go1.26.3 linux/amd64\n","different actual pinned Go host")
    emit(proof/"go-driver.json",record(physical(go)))
    _,err,st=command("go-telemetry-off",[go,"telemetry","off"]);req(st.get("exit")==0 and not err,"different private Go telemetry profile")
    want={"GOENV":"","GOTELEMETRY":"off","GOVERSION":"go1.26.3","GOOS":"linux","GOARCH":"amd64","GOAMD64":"v1",
      "CGO_ENABLED":"0","GOFLAGS":"","GOEXPERIMENT":"","GOCACHEPROG":"","GOFIPS140":"off","GOPROXY":"off","GONOPROXY":"none","GOSUMDB":"off","GOVCS":"*:off"}
    actual_env,err,st=command("go-effective-profile",[go,"env","-json",*want])
    req(st.get("exit")==0 and not err and json.loads(actual_env)==want,"different actual effective Go source subset profile")
    selection,err,st=command("fresh-go-list",[go,"list","-mod=readonly","-deps","-export","-compiled","-json","."])
    req(st.get("exit")==0 and not err,"fresh narrow source subset selection refused")
    current=h["row_stream"](selection)[owner]
    req(current["Name"]=="main" and current["Module"]["Path"]==module and current["Module"]["Main"] and
        current["Module"]["GoVersion"]==language and not current["Module"].get("Replace") and current["GoFiles"]==["main.go"] and
        selected_names(current,"CompiledGoFiles")==["main.go"] and current["SFiles"]==[obj["source"]],
        "different actual fresh narrow CPUID source slices/module language")
    req(physical(app/"main.go")==authored_raw["go_main"] and physical(app/obj["source"])==captured[obj["source"]],
        "changed selected original source slices before native oracle")
    executable=proof/"fresh-host-native"
    _,err,st=command("fresh-go-build",[go,"build","-mod=readonly","-trimpath","-o",executable,"."])
    req(st.get("exit")==0 and not err,"fresh native source subset host build refused")
    emit(proof/"fresh-go-binary.json",record(physical(executable)))
    native_stdout,native_stderr,st=command("fresh-go-run",[executable],timeout=20,limit=1<<20)
    req(st.get("exit")==0 and not native_stdout and os.sched_getaffinity(0)=={cpu},"fresh actual native raw CPUID observer refused")
    lines=native_stderr.splitlines()
    claims=[]
    for line in lines:
        m=re.fullmatch(rb"(cpuid|cpuidex) ([0-9]+) ([0-9]+) ([0-9]+) ([0-9]+) ([0-9]+) ([0-9]+)",line)
        req(m is not None,"different actual raw CPUID register tuple text")
        x=[int(y) for y in m.groups()[1:]]
        req(all(0<=v<=0xffffffff for v in x),"different unsigned CPUID register extent")
        claims.append((m.group(1).decode(),*x))
    req(3<=len(claims)<=9 and claims[0][:3]==("cpuid",0,0) and claims[1][:3]==("cpuidex",0,0) and claims[0][3:]==claims[1][3:],
        "different exact actual CPUID zero-subleaf source equivalence")
    expected=[("cpuid",0,0),("cpuidex",0,0)]
    idx=2
    if claims[0][3]>=7:
        req(len(claims)>idx+1 and claims[idx][:3]==("cpuid",7,0) and claims[idx+1][:3]==("cpuidex",7,0) and claims[idx][3:]==claims[idx+1][3:],
            "different actual CPUID leaf7 zero-subleaf source equivalence")
        expected.extend([("cpuid",7,0),("cpuidex",7,0)])
        max_sub=claims[idx+1][3];idx+=2
        if max_sub>=1:expected.append(("cpuidex",7,1));idx+=1
    req(len(claims)>idx and claims[idx][:3]==("cpuid",0x80000000,0),"different actual extended maximum leaf")
    expected.append(("cpuid",0x80000000,0))
    if claims[idx][3]>=0x80000004:expected.extend(("cpuid",leaf,0) for leaf in (0x80000002,0x80000003,0x80000004))
    req([x[:3] for x in claims]==expected,"different exact actual supported deterministic CPUID leaf/subleaf roster")
    req(native_stderr.endswith(b"\n"),"different actual raw CPUID stream framing")
    installed=subprocess.run([rustup,"which","--toolchain","1.93.1","rustc"],check=True,capture_output=True,text=True,timeout=30)
    compiler=Path(installed.stdout.strip()).resolve(strict=True)
    req(compiler.is_file() and not installed.stderr,"different actual pinned Rust executable")
    v,err,st=command("rust-version",[compiler,"--version","--verbose"],cwd=rust)
    req(st.get("exit")==0 and not err and v.startswith(b"rustc 1.93.1 ") and b"host: x86_64-unknown-linux-gnu\n" in v,"different pinned Rust host")
    emit(proof/"rust-compiler.json",record(physical(compiler)))
    rust_env=dict(env,PATH="/usr/bin:/bin")
    run_env={"PATH":"","HOME":str(private/"home"),"TMPDIR":str(private/"tmp"),"LANG":"C","LC_ALL":"C"}
    runtime=proof/"go-free-rust-run";runtime.mkdir()
    def rust_build(tag,exe,extra):
        dep=proof/(tag+".d")
        _,_,st=run(proof,tag+"-build",[compiler,"--edition=2021",*extra,"--emit","link,dep-info="+str(dep),rust/"main.rs","-o",exe],rust,rust_env,180,128<<20)
        req(st.get("exit")==0,"actual Rust host capability build refused: "+tag)
        raw=physical(dep);rules=[line for line in raw.decode().splitlines() if line.startswith(str(exe)+": ")]
        req(len(rules)==1,"missing actual Rust executable dependency rule")
        paths=[]
        for item in rules[0].split(": ",1)[1].split():
            f=Path(item);f=f if f.is_absolute() else rust/f
            req(f.resolve(strict=True)==f and stat.S_ISREG(f.lstat().st_mode),"different canonical Rust dependency")
            paths.append(f)
        req(len(paths)==2 and set(paths)=={rust/"main.rs",rust/kernel},"different actual Rust physical hand source dependency set")
        return record(raw)
    controls=proof/"fresh-rust-controls"
    rust_build("rust-controls",controls,["--test"])
    _,_,st=run(proof,"rust-controls-run",[controls,"--test-threads=1"],runtime,run_env,20,1<<20)
    req(st.get("exit")==0,"fresh Rust pure capability controls failed")
    observed={}
    for mode,opt in (("debug","0"),("release","3")):
        exe=proof/("fresh-rust-"+mode);deps=rust_build("rust-"+mode,exe,["-C","opt-level="+opt])
        stdout,stderr,st=run(proof,"rust-"+mode+"-run",[exe],runtime,run_env,20,1<<20)
        req(st.get("exit")==0 and stdout==native_stdout and stderr==native_stderr and os.sched_getaffinity(0)=={cpu},"different actual same-logical-CPU raw register tuple")
        observed[mode]={"binary":record(physical(exe)),"stdout":record(stdout),"stderr":record(stderr),"dep_info":deps}
    for name,raw in captured.items():req(physical(original_dir/name)==raw,"changed retained original source subset")
    req(physical(app/"main.go")==authored_raw["go_main"] and physical(app/obj["source"])==captured[obj["source"]],"changed exact physical source slices or assembly")
    req(physical(rust/kernel)==authored_raw["rust_kernel"] and physical(rust/"main.rs")==authored_raw["rust_main"],"changed explicit hand source")
    emit(proof/"RESULT.json",{"schema":"go2rust-retained-startup-cpuid-source-slices-witness/v1","status":"PASS",
        "fresh_native_run_count":1,"source_subset_only":True,"original_detect_executed":False,"selected_cpu":cpu,"actual_register_rows":claims,"original_native_reexecution":False,"original_database_reexecution":False,
        "old_object_executed":False,"old_nm_reexecuted":False,"actual_rust_debug_release":observed,"native_stdout":record(native_stdout),
        "native_stderr":record(native_stderr),"hand_kernel":record(physical(rust/kernel)),"source_bound_provider_grant":False,"other_bodyless_functions_invoked":False})
if __name__=="__main__":
    main()
