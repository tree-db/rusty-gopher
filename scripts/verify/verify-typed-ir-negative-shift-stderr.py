#!/usr/bin/env python3
"""One fresh checked negative-shift command with deterministic failing fd2.
No historical case, native, Rust, or translation replay.
"""
import argparse
import errno
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import stat
import subprocess

MODULE = b"module example.invalid/negative-shift-stderr\n\ngo 1.26.3\n"
RUNTIME_PINS = [
    {"path":"src/runtime/error.go","bytes":10023,"sha256":"138957e6d2a126af0d6b2d032466fbe2bc3c95bb57b058a00987e814b2385e1f","git":"f95b14d7808189ef79ad6bd5747023f689a2b636"},
    {"path":"src/runtime/panic.go","bytes":49636,"sha256":"4951c11983710ee957881d230290aa8cb130a873d83c55c86a0e4c7ecd35d190","git":"d467e9305d12e6c71dd32055f34601e0d0419432"},
    {"path":"src/runtime/runtime.go","bytes":10002,"sha256":"fe478d164989b5cd5783c9820d99879623780ba353f836f499238e76efb24fd8","git":"016cbdae58ccb60fcb0e641aa773687efd1c6703"},
    {"path":"src/runtime/write_err.go","bytes":296,"sha256":"fb40f33137552d750419154b3a19a346328eeac38dc9186f6450040ceaf89686","git":"11ca6bbb94d90706f4f2a53f0ebc78febee28122"},
]

def need(ok, reason):
    if not ok:
        raise RuntimeError(reason)

def sha(raw):
    return hashlib.sha256(raw).hexdigest()

def pin(raw):
    return {"bytes":len(raw),"sha256":sha(raw)}

def status(q):
    return {"exit":q.returncode,"stdout":pin(q.stdout),"stderr":pin(q.stderr)}


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    for name in ("compiler","go","cargo","rustc","source","out"):
        parser.add_argument("--"+name,type=Path,required=True)
    a=parser.parse_args()
    compiler,go,cargo,rustc,source_file=(x.resolve(strict=True) for x in (a.compiler,a.go,a.cargo,a.rustc,a.source))
    out=a.out.resolve()
    out.mkdir()
    need(source_file.is_file() and not a.source.is_symlink(),"nonphysical fresh source")
    source=source_file.read_bytes()
    need(len(source)==135 and sha(source)=="dd62d3d9c9daeb9ab7ff2c6ab5f2478528c2a7e96ea751bfa3079c819f102b32","wrong fresh source")
    env={k:v for k,v in os.environ.items() if not k.startswith(("GO","CGO","RUST","CARGO"))}
    env.update(PATH=os.pathsep.join((str(go.parent),str(cargo.parent),env.get("PATH",""))),
        GOTOOLCHAIN="local",GOENV="off",GOWORK="off",GOFLAGS="",GOOS="linux",GOARCH="amd64",GOAMD64="v1",
        CGO_ENABLED="0",GOEXPERIMENT="",GODEBUG="",GOFIPS140="off",GOCACHEPROG="",GOTELEMETRY="off",
        GOMAXPROCS="2",GOPROXY="off",GOSUMDB="off",GONOPROXY="none",GOVCS="*:off")
    runtime={"PATH":"","HOME":str(out),"TZ":"UTC","GOTRACEBACK":"none","LC_ALL":"C"}
    def run(root,label,cmd,*,cwd=out,e=env,expected=0):
        q=subprocess.run(cmd,cwd=cwd,env=e,capture_output=True,timeout=180)
        for kind,raw in (("stdout",q.stdout),("stderr",q.stderr),("status",f"{q.returncode}\n".encode())):
            (root/(label+"."+kind)).write_bytes(raw)
        need(q.returncode==expected,f"{root.name}/{label}: expected {expected}, see exact streams")
        return q
    gv=run(out,"go-version",[go,"version"]).stdout
    rv=run(out,"rustc-version",[rustc,"-Vv"]).stdout
    cv=run(out,"cargo-version",[cargo,"-V"]).stdout
    need(gv==b"go version go1.26.3 linux/amd64\n" and b"\nrelease: 1.93.1\n" in rv and
         b"\nhost: x86_64-unknown-linux-gnu\n" in rv and cv.startswith(b"cargo 1.93.1 "),
         "incorrect actual pinned toolchain")
    sdk=Path(run(out,"goroot",[go,"env","GOROOT"]).stdout.decode().strip()).resolve(strict=True)
    for p in RUNTIME_PINS:
        file=sdk/p["path"];need(file.resolve(strict=True)==file and file.is_file(),"nonphysical Go runtime source")
        raw=file.read_bytes()
        need((len(raw),sha(raw),hashlib.sha1((f"blob {len(raw)}\0").encode()+raw).hexdigest())==
             (p["bytes"],p["sha256"],p["git"]),"different pinned Go runtime source")
    (out/"runtime-source-pins.json").write_text(json.dumps(RUNTIME_PINS,indent=2)+"\n")
    tools=out/"rust-link-tools";tools.mkdir()
    for name in ("cc","ld","as","ar","strip","ranlib","nm","objcopy","sh"):
        path=shutil.which(name,path="/usr/bin:/bin")
        if path:(tools/name).symlink_to(Path(path).resolve())
    need((tools/"cc").exists() and (tools/"ld").exists(),"missing actual link tools")
    home=out/"rust-home";home.mkdir()
    cargo_home=out/"cargo-home";cargo_home.mkdir()
    rust_env={"PATH":str(tools),"HOME":str(home),"CARGO_HOME":str(cargo_home),"RUSTC":str(rustc),
        "CARGO_NET_OFFLINE":"true","CARGO_INCREMENTAL":"0","LC_ALL":"C"}
    need(shutil.which("go",path=rust_env["PATH"]) is None,"Go exposed to Rust build")
    def failing_stderr_run(root,label,cmd):
        fd=os.open("/dev/full",os.O_WRONLY|os.O_CLOEXEC|os.O_NOFOLLOW)
        try:
            device=os.fstat(fd)
            need(stat.S_ISCHR(device.st_mode) and
                 (os.major(device.st_rdev),os.minor(device.st_rdev))==(1,7),
                 "fd2 sink is not the Linux full character device")
            try:
                os.write(fd,b"actual write-error probe")
            except OSError as error:
                need(error.errno==errno.ENOSPC,"unexpected failing fd2 result")
            else:
                raise RuntimeError("fd2 sink did not fail")
            q=subprocess.run(cmd,cwd=out,env=runtime,stdout=subprocess.PIPE,stderr=fd,timeout=20)
        finally:
            os.close(fd)
        (root/(label+".stdout")).write_bytes(q.stdout)
        (root/(label+".status")).write_bytes(f"{q.returncode}\n".encode())
        record={"exit":q.returncode,"stdout":pin(q.stdout),"stderr_captured":False,
                "stderr_sink":"/dev/full","sink_device":[1,7],"sink_write_probe_errno":errno.ENOSPC}
        (root/(label+"-stderr-sink.json")).write_text(json.dumps(record,sort_keys=True,indent=2)+"\n")
        need(q.stderr is None and q.returncode==2 and not q.stdout,
             label+": failing diagnostic output changed fatal process behavior")
        return record

    label="negative-shift-failing-stderr"
    root=out/label;root.mkdir()
    src=root/"source";src.mkdir()
    (src/"main.go").write_bytes(source);(src/"go.mod").write_bytes(MODULE)
    crate=root/"generated"
    command=[compiler,"translate","--backend","typed-ir","--source",src,"--package",".",
             "--out",crate,"--tests","omit","--postprocess","none"]
    tr=run(root,"translate",command)
    rec={"id":label,"source":pin(source),"module":pin(MODULE),"native_reexecution":False,
         "translation":status(tr),"profiles":{}}
    report=json.loads((crate/"go2rust-typed-ir.json").read_bytes())
    need(report["backend"]=="typed-ir" and report["legacy_fallback"] is False,"not actual typed IR")
    mapped=crate/"src/go/main.rs"
    generated=mapped.read_bytes()
    main=(crate/"src/main.rs").read_bytes()
    need(b"crate::typed_ir_goexit::negative_shift()" in generated and
         b"crate::typed_ir_goexit::run_negative_shift_command" in main and
         b"crate::typed_ir_goexit::with_defers" in generated,
         label+": actual marker/command/defer path missing")
    runtime_source=Path(__file__).resolve().parents[2]/"internal/compiler/runtime/typed_ir_goexit.rs"
    need((crate/"src/go_exit.rs").read_bytes()==runtime_source.read_bytes(),
         label+": wrong actual language marker runtime")
    physical={f.resolve():f for f in (crate/"src").rglob("*.rs") if f.is_file() and not f.is_symlink()}
    need(len(physical)==len(list((crate/"src").rglob("*.rs"))) and mapped.resolve() in physical,
         label+": invalid physical source inventory")
    links={f.relative_to(crate).as_posix():pin(f.read_bytes()) for f in physical.values()}
    rec.update(status="pass",mapped={"path":"src/go/main.rs",**pin(generated)},physical_links=links)
    prepared={}
    for mode in ("debug","release"):
        extra=["--release"] if mode=="release" else []
        build=run(root,mode+"-build",[cargo,"build","--offline","--locked","--jobs","1",
            "--message-format=json-render-diagnostics"]+extra,cwd=crate,e=rust_env)
        artifacts=[json.loads(line) for line in build.stdout.splitlines()]
        entry,=[x for x in artifacts if x.get("reason")=="compiler-artifact" and x.get("executable")
                and x.get("target",{}).get("kind")==["bin"]]
        binary=Path(entry["executable"])
        need(entry.get("fresh") is False and binary.parent==crate/"target"/mode and
             entry.get("manifest_path")==str(crate/"Cargo.toml") and binary.is_file() and
             not binary.is_symlink(),label+": not actual freshly linked executable")
        crate_name=entry["target"]["name"].replace("-","_")
        linked,=[p for p in (binary.parent/"deps").iterdir() if
                re.fullmatch(re.escape(crate_name)+r"-[0-9a-f]+",p.name) and
                p.is_file() and not p.is_symlink() and p.samefile(binary)]
        dep_path=linked.with_suffix(".d")
        need(dep_path.is_file() and not dep_path.is_symlink(),label+": missing actual link dep-info")
        dep=dep_path.read_bytes()
        target_rule=str(linked).replace("\\","\\\\").replace(" ","\\ ")+": "
        rules=[line[len(target_rule):] for line in dep.decode("utf-8","strict").splitlines()
               if line.startswith(target_rule)]
        need(len(rules)==1,label+": missing unique actual executable dependency rule")
        tokens=re.findall(r"(?:\\[^\r\n]|[^\\\s])+",rules[0])
        dependencies={(crate/Path(re.sub(r"\\(.)",r"\1",token))).resolve() for token in tokens}
        need(len(tokens)==len(dependencies) and dependencies==set(physical) and
             (crate/"src/typed_ir_runtime.rs").resolve() in dependencies and
             (crate/"src/go_exit.rs").resolve() in dependencies and mapped.resolve() in dependencies,
             label+": actual linked source roster differs")
        (root/(mode+"-actual-rustc.d")).write_bytes(dep)
        prepared[mode]=(binary,status(build),pin(binary.read_bytes()),pin(dep),
                        sorted(f.relative_to(crate).as_posix() for f in dependencies))
    native_build=run(root,"native-build",[go,"build","-p=2","-mod=readonly","-o",root/"native","."],cwd=src)
    native_binary=root/"native"
    need(native_binary.is_file() and not native_binary.is_symlink(),"wrong native binary")
    native_pin=pin(native_binary.read_bytes())
    oracle=failing_stderr_run(root,"native",[native_binary])
    rec.update(native_build=status(native_build),native=oracle,native_binary=native_pin,new_native_executed=True)
    need(pin(native_binary.read_bytes())==native_pin,"native binary changed")
    for mode in ("debug","release"):
        binary,build_info,binary_pin,dep_pin,linked=prepared[mode]
        need(pin(binary.read_bytes())==binary_pin,label+"/"+mode+": linked executable changed before run")
        actual=failing_stderr_run(root,mode,[binary])
        need(actual==oracle,label+"/"+mode+": actual native/Rust process observation differs")
        rec["profiles"][mode]={"build":build_info,"run":actual,"binary":binary_pin,
                              "dependencies":dep_pin,"linked":linked}
    need(all(pin(path.read_bytes())==links[path.relative_to(crate).as_posix()] for path in physical.values()),
         label+": generated source changed after actual execution")
    need((src/"main.go").read_bytes()==source and (src/"go.mod").read_bytes()==MODULE and source_file.read_bytes()==source,
         "fresh source changed")
    (out/"receipt.json").write_text(json.dumps({
        "schema":"rusty-gopher-ordinary-negative-shift-failing-stderr/v1",
        "compiler":pin(compiler.read_bytes()),"go":gv.decode().strip(),"rust":rv.decode(),"cargo":cv.decode(),
        "runtime_source_pins":RUNTIME_PINS,"runtime_GOTRACEBACK":"none",
        "native_reexecution":False,"stderr_bytes_claimed":False,"full_default_traceback_parity":False,
        "recover_or_general_unwind":False,"case":rec},sort_keys=True,indent=2)+"\n")

if __name__=="__main__":
    main()
