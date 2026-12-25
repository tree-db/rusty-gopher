#!/usr/bin/env python3
"""Fresh narrow original BMI startup host oracle, never the original DB.

The two exact selected original CPU packages are authenticated from
retained #955 source/object custody. Their selected source bytes are
identical; the actual original klauspost package is compiled once with
a disclosed tiny caller and its original init runs once on this host.
The handwritten Rust kernel is tested and run debug/release on that
same pinned host. Prior original export objects remain metadata only.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import stat
import subprocess
import sys

OWNERS=[
 ("github.com/klauspost/compress/internal/cpuinfo","github.com/klauspost/compress","v1.20.5",13264,"02062e0d26f6d5abad5e7a2d7d0bc18e8352cae980c4d5914fa3f9527022a877",1447,"851eeec3befb74a13ab8777b5457587cf5d0e69bba5d553084f8defb92dec77d",438,"f32c6ab9f8b840e9887ab6be323a89ccaae34007e0909819cb03445fca555556"),
 ("github.com/tree-db/compress/internal/cpuinfo","github.com/tree-db/compress","v1.20.5-treedb.1",13232,"4d29885f68f4b085fd22bf5ddc371fe5a6c98600223e18786111746fe03c0476",1446,"9d0e88b77bbc6a43c924ddcf23e21af96f91a5c4ca967d279639d03771d8e17c",439,"25f335cf2d0152844a96015f580029c268add8116df85043a5d3b8a2e5673ac0"),
]
SOURCES={
 "cpuinfo.go":("go",820,"289da93be4624cb43edccb6126032f3dce2870f3bb8712c6aaba20515d08d48d"),
 "cpuinfo_amd64.go":("go",158,"658efd106048f250f3b5da1a3e7e9178537a8deeba76c3930f246ea45253649a"),
 "cpuinfo_amd64.s":("assembly",535,"9422b450916400e575ade7341e6e344bbf78716349da2013707168acd15b2988"),
}
HELPER_SHA="f8212dd3290c2e673ced420853734f8cab71403fb336b0641b720917efc741ab"

def req(ok,msg):
    if not ok:raise RuntimeError(msg)
def sha(raw):return hashlib.sha256(raw).hexdigest()
def record(raw):return {"bytes":len(raw),"sha256":sha(raw)}
def physical(path):
    req(path.is_absolute() and path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode),"noncanonical physical input: "+str(path))
    return path.read_bytes()
def write(path,data):
    path.parent.mkdir(parents=True,exist_ok=True)
    with path.open("xb") as out:out.write(data)
def emit(path,value):
    write(path,(json.dumps(value,indent=2,sort_keys=True)+"\n").encode())

def selected_names(row,key):
    names=[]
    for x in row[key]:
        p=Path(x)
        if p.is_absolute():req(p==Path(row["Dir"])/p.name,"different physical selected source path")
        else:req(x==p.name,"different canonical selected source basename")
        names.append(p.name)
    return sorted(names)

def main():
    ap=argparse.ArgumentParser()
    ap.add_argument("--repo",type=Path,required=True)
    ap.add_argument("--native-artifact",type=Path,required=True)
    ap.add_argument("--out",type=Path,required=True)
    args=ap.parse_args()
    repo=args.repo.resolve(strict=True);proof=args.out
    req(repo==args.repo and proof.is_absolute() and not proof.exists() and proof.resolve()==proof,
        "different fresh source-only witness paths")
    proof.mkdir()
    helper=repo/"scripts/verify/census-treedb-original-selected-foreign-objects.py"
    req(sha(physical(helper))==HELPER_SHA,"different reviewed retained original artifact reader")
    h=runpy.run_path(str(helper),run_name="retained_original_cpu_source_helpers")
    native=h["Retained"](args.native_artifact,h["NATIVE"])
    snap_raw=native.read("reader-proof/source.json",h["SOURCE_SNAPSHOT"])
    selection_raw=native.read("reader-proof/selection.stdout",h["SELECTION"])
    original=json.loads(snap_raw);selected=h["row_stream"](selection_raw)
    records={p["path"]:p for p in original["packages"]}
    req(len(selected)==len(records)==168 and set(selected)==set(records),"different original retained source package graph")
    captured={};owners=[]
    for index,(owner,module,version,archive_bytes,archive_sha,object_size,object_sha,old_nm_size,old_nm_sha) in enumerate(OWNERS):
        row=selected[owner];source=records[owner]
        req(row["Module"]["Path"]==module and row["Module"]["Version"]==version and not row["Module"].get("Replace")
            and sorted(row["GoFiles"])==["cpuinfo.go","cpuinfo_amd64.go"]
            and selected_names(row,"CompiledGoFiles")==["cpuinfo.go","cpuinfo_amd64.go"]
            and row["SFiles"]==["cpuinfo_amd64.s"] and row["Export"]==source["export_path"]
            and source["export_sha256"]==archive_sha,"different exact selected original BMI owner")
        d=proof/("original-owner-%d"%index)
        observed={"owner":owner,"module":module,"version":version,"selected_go_files":row["GoFiles"],
                  "selected_assembly_files":row["SFiles"],"files":{}}
        owners.append(observed)
        for name,(role,size,digest) in SOURCES.items():
            matches=[f for f in source["files"] if f["role"]==role and f["name"]==name]
            req(len(matches)==1 and matches[0]["sha256"]==digest and matches[0]["bytes"]==size,
                "different original selected BMI source pin: "+owner+"/"+name)
            raw=native.content(digest,size);write(d/name,raw);observed["files"][name]=record(raw)
            if index==0:captured[name]=raw
            else:req(raw==captured[name],"different two retained CPU source copies")
        body=native.content(archive_sha,archive_bytes);write(d/"selected-original-export.a",body)
        members=h["ar_members"](body)
        req({x["name"] for x in members}=={"__.PKGDEF","_go_.o","cpuinfo_amd64.o"} and len(members)==3,
            "different exact original selected BMI assembly member roster")
        member=next(x for x in members if x["name"]=="cpuinfo_amd64.o")
        object_bytes=body[member["offset"]:member["offset"]+member["bytes"]]
        req(record(object_bytes)=={"bytes":member["bytes"],"sha256":member["sha256"]}=={"bytes":object_size,"sha256":object_sha},"different exact prior/current original BMI assembly object extent")
        write(d/"selected-original-cpuinfo_amd64.o",object_bytes)
        observed.update({"archive":record(body),"object":record(object_bytes),"object_member":member["name"],
                         "prior_1022_nm_observation":{"bytes":old_nm_size,"sha256":old_nm_sha,"own_named_text":owner+".x86extensions","reexecuted":False},
                         "native_object_executed":False,"native_linkage_authority":False})
    emit(proof/"original-source-object-custody.json",{"owners":owners,"original_native_reexecution":False,
         "original_database_reexecution":False,"old_object_metadata_reexecution":False})
    # Selected source bytes are identical, but old archives remain
    # separate and are NOT linked for this fresh narrow host witness.
    fixture=repo/"testdata/typed_ir/archived_startup_bmi_host"
    app=proof/"fresh-go-host-witness";app.mkdir()
    pkg=app/"internal/cpuinfo"
    for name,raw in captured.items():write(pkg/name,raw)
    write(app/"go.mod",b"module github.com/klauspost/compress\n\ngo 1.26.3\n")
    original_main=physical(fixture/"main.go.txt");write(app/"cmd/probe/main.go",original_main)
    rust=proof/"fresh-rust-host-witness";rust.mkdir()
    for name in ("bmi_pair.rs","main.rs"):write(rust/name,physical(fixture/name))
    write(proof/"UPSTREAM-LICENSE",physical(fixture/"UPSTREAM-LICENSE"))
    emit(proof/"hand-inputs.json",{name:record(physical(rust/name)) for name in ("bmi_pair.rs","main.rs")})
    private=proof/"private-profile";private.mkdir()
    for name in ("home","tmp","gopath","modcache","gocache"):(private/name).mkdir()
    go=Path(shutil.which("go") or "").resolve(strict=True)
    rustup=Path(shutil.which("rustup") or "").resolve(strict=True)
    req(go.is_file() and rustup.is_file(),"missing actual pinned host toolchain")
    env={
      "PATH":str(go.parent)+":/usr/bin:/bin","HOME":str(private/"home"),"TMPDIR":str(private/"tmp"),
      "LANG":"C","LC_ALL":"C","GOTOOLCHAIN":"local","GOENV":"off","GOWORK":"off","GOTELEMETRY":"off",
      "GOOS":"linux","GOARCH":"amd64","GOAMD64":"v1","CGO_ENABLED":"0","GOFLAGS":"","GOEXPERIMENT":"",
      "GODEBUG":"","GOFIPS140":"off","GOCACHEPROG":"","GO111MODULE":"on","GOPATH":str(private/"gopath"),
      "GOMODCACHE":str(private/"modcache"),"GOCACHE":str(private/"gocache"),"GOPROXY":"off","GONOPROXY":"none",
      "GOSUMDB":"off","GOVCS":"*:off","GOMAXPROCS":"2",
    }
    run=h["bounded_process"]
    def command(tag,argv,cwd=app,timeout=180,limit=128<<20):
        return run(proof,tag,argv,cwd,env,timeout,limit)
    v,err,st=command("go-version",[go,"version"])
    req(st.get("exit")==0 and not err and v==b"go version go1.26.3 linux/amd64\n","different pinned actual Go host")
    emit(proof/"go-driver.json",record(physical(go)))
    _,err,st=command("go-telemetry-off",[go,"telemetry","off"])
    req(st.get("exit")==0 and not err,"different private Go telemetry profile")
    effective,err,st=command("go-effective-profile",[go,"env","-json","GOENV","GOTELEMETRY","GOVERSION","GOOS","GOARCH","GOAMD64","CGO_ENABLED","GOFLAGS","GOEXPERIMENT","GOCACHEPROG","GOFIPS140","GOPROXY","GONOPROXY","GOSUMDB","GOVCS"])
    req(st.get("exit")==0 and not err,"different actual narrow source witness Go profile")
    actual_env=json.loads(effective)
    want={"GOENV":"","GOTELEMETRY":"off","GOVERSION":"go1.26.3","GOOS":"linux","GOARCH":"amd64","GOAMD64":"v1","CGO_ENABLED":"0","GOFLAGS":"","GOEXPERIMENT":"","GOCACHEPROG":"","GOFIPS140":"off","GOPROXY":"off","GONOPROXY":"none","GOSUMDB":"off","GOVCS":"*:off"}
    req(actual_env==want,"different effective actual pinned Go profile")
    selection,err,st=command("fresh-go-list",[go,"list","-mod=readonly","-deps","-export","-compiled","-json","./cmd/probe"])
    req(st.get("exit")==0 and not err,"fresh narrow actual Go source selection refused")
    actual=h["row_stream"](selection)[OWNERS[0][0]]
    req(actual["Module"]["Path"]==OWNERS[0][1] and actual["Module"]["Main"] and not actual["Module"].get("Replace")
        and sorted(actual["GoFiles"])==["cpuinfo.go","cpuinfo_amd64.go"]
        and selected_names(actual,"CompiledGoFiles")==["cpuinfo.go","cpuinfo_amd64.go"]
        and actual["SFiles"]==["cpuinfo_amd64.s"],"different fresh exact original CPU source selection")
    for name,raw in captured.items():req(physical(pkg/name)==raw,"changed actual original BMI source before native host witness")
    native_out=proof/"fresh-host-native"
    _,err,st=command("fresh-go-build",[go,"build","-mod=readonly","-trimpath","-o",native_out,"./cmd/probe"])
    req(st.get("exit")==0 and not err,"fresh narrow actual Go native build refused")
    emit(proof/"fresh-go-binary.json",record(physical(native_out)))
    native_stdout,native_stderr,st=command("fresh-go-run",[native_out],timeout=20,limit=1<<20)
    req(st.get("exit")==0 and not native_stdout,"fresh narrow actual Go startup observer failed")
    result=re.fullmatch(rb"bmi1 (true|false) bmi2 (true|false) both (true|false)\n",native_stderr)
    req(result is not None and (result[3]==b"true")==((result[1]==b"true") and (result[2]==b"true")),
        "different actual original BMI startup observer result")
    # Resolve the requested Rust toolchain explicitly; never inherit an
    # ambient newer compiler just because it is the default.
    installed=subprocess.run([rustup,"which","--toolchain","1.93.1","rustc"],check=True,capture_output=True,text=True,timeout=30)
    compiler=Path(installed.stdout.strip()).resolve(strict=True)
    req(compiler.is_file() and not installed.stderr,"different actual pinned Rust executable")
    v,err,st=command("rust-version",[compiler,"--version","--verbose"],cwd=rust)
    req(st.get("exit")==0 and not err and v.startswith(b"rustc 1.93.1 ") and b"host: x86_64-unknown-linux-gnu\n" in v,
        "different actual pinned Rust host compiler")
    emit(proof/"rust-compiler.json",record(physical(compiler)))
    rust_env=dict(env,PATH="/usr/bin:/bin")
    run_env={"PATH":"","HOME":str(private/"home"),"TMPDIR":str(private/"tmp"),"LANG":"C","LC_ALL":"C"}
    runtime_dir=proof/"go-free-rust-run";runtime_dir.mkdir()
    original_hand={name:physical(rust/name) for name in ("bmi_pair.rs","main.rs")}
    def rust_build(tag,exe,extra):
        dep=proof/(tag+".d")
        _,err,st=run(proof,tag+"-build",[compiler,"--edition=2021",*extra,"--emit","link,dep-info="+str(dep),rust/"main.rs","-o",exe],rust,rust_env,180,128<<20)
        req(st.get("exit")==0,"actual Rust host capability build refused: "+tag)
        raw=physical(dep);text=raw.decode()
        # rustc's link prerequisite rule lists the two physical sources.
        # No dep-info path is accepted merely by basename or substring.
        rules=[line for line in text.splitlines() if line.startswith(str(exe)+": ")]
        req(len(rules)==1,"missing actual Rust executable dependency rule: "+tag)
        paths=[]
        for item in rules[0].split(": ",1)[1].split():
            f=Path(item);f=f if f.is_absolute() else rust/f
            req(f.resolve(strict=True)==f and stat.S_ISREG(f.lstat().st_mode),"different canonical Rust dependency")
            paths.append(f)
        req(len(paths)==2 and set(paths)=={rust/"main.rs",rust/"bmi_pair.rs"},"different actual Rust physical source dependencies: "+tag)
        return record(raw)
    unit=proof/"fresh-rust-controls"
    rust_build("rust-controls",unit,["--test"])
    _,_,st=run(proof,"rust-controls-run",[unit,"--test-threads=1"],runtime_dir,run_env,20,1<<20)
    req(st.get("exit")==0,"fresh Rust pure capability controls failed")
    observed={}
    for profile,opt in (("debug","0"),("release","3")):
        exe=proof/("fresh-rust-"+profile)
        deps=rust_build("rust-"+profile,exe,["-C","opt-level="+opt])
        stdout,stderr,st=run(proof,"rust-"+profile+"-run",[exe],runtime_dir,run_env,20,1<<20)
        req(st.get("exit")==0 and stdout==native_stdout and stderr==native_stderr,"different same-host original BMI tuple: "+profile)
        observed[profile]={"binary":record(physical(exe)),"stdout":record(stdout),"stderr":record(stderr),"dep_info":deps}
    for name,raw in original_hand.items():req(physical(rust/name)==raw,"changed actual qualified handwritten Rust source")
    for name,raw in captured.items():req(physical(pkg/name)==raw,"changed actual retained BMI source after narrow witness")
    emit(proof/"RESULT.json",{"schema":"go2rust-archived-startup-bmi-host-witness/v1","status":"PASS",
        "original_native_reexecution":False,"original_database_reexecution":False,"old_objects_executed":False,
        "fresh_narrow_go_native_run_count":1,"rust_debug_release_actual":observed,
        "native_stdout":record(native_stdout),"native_stderr":record(native_stderr),
        "source_owner":OWNERS[0][0],"other_identical_selected_source_owner":OWNERS[1][0],
        "hand_kernel":record(physical(rust/"bmi_pair.rs")),"source_bound_runtime_provider_grant":False,
        "limits":"same-host original selected CPU capability source versus handwritten Rust kernel only; no original generated app or startup omission, no cross-host feature-value inference"})
if __name__=="__main__":
    main()
