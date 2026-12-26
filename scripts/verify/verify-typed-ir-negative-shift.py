#!/usr/bin/env python3
"""Fresh exact ordinary negative-shift language-trap qualifications.
No previous source/native/Rust execution or historical receipt replay.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import runpy

MODULE = b"module example.invalid/negative-shift-context\n\ngo 1.26.3\n"
RUNTIME_PINS = [
    {"path":"src/runtime/error.go","bytes":10023,"sha256":"138957e6d2a126af0d6b2d032466fbe2bc3c95bb57b058a00987e814b2385e1f","git":"f95b14d7808189ef79ad6bd5747023f689a2b636"},
    {"path":"src/runtime/panic.go","bytes":49636,"sha256":"4951c11983710ee957881d230290aa8cb130a873d83c55c86a0e4c7ecd35d190","git":"d467e9305d12e6c71dd32055f34601e0d0419432"},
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
    for name in ("compiler","go","cargo","rustc","manifest","out"):
        parser.add_argument("--"+name,type=Path,required=True)
    a=parser.parse_args()
    compiler,go,cargo,rustc,manifest=(x.resolve(strict=True) for x in (a.compiler,a.go,a.cargo,a.rustc,a.manifest))
    out=a.out.resolve()
    out.mkdir()
    manifest_raw=manifest.read_bytes()
    (out/"selection.json").write_bytes(manifest_raw)
    m=json.loads(manifest_raw)
    need(m["schema"] in ("rusty-gopher-ordinary-negative-shift/v1","rusty-gopher-ordinary-compound-shift/v1") and
         m["go"]=="go1.26.3" and m["target"]=="linux/amd64" and m["rust"]=="1.93.1" and m["runtime_GOTRACEBACK"]=="none",
         "different exact fresh language-trap manifest")
    rows=m["cases"]
    if m["schema"]=="rusty-gopher-ordinary-negative-shift/v1":
        need([r["id"] for r in rows]==["nested","registration","named-right","normal","deferred-shift",
             "deferred-division","dynamic-defer","deferred-recursion","pointer-storage"] and
             all(("refusal" in r)==(j>=4) and r["exit"]==(0 if j==3 else 2) for j,r in enumerate(rows)),
             "different only-new neutral roster")
    else:
        need([r["id"] for r in rows]==["compound-left-global-order","compound-right-named-count",
             "compound-dynamic-deferred-count-refusal","compound-addressed-slot-refusal"] and
             all(("refusal" in r)==(j>=2) and r["exit"]==2 for j,r in enumerate(rows)),
             "different only-new compound neutral roster")
    # Reuse only the existing pure report formatter, not its main or
    # previous candidate/retained workload definitions.
    format_report=runpy.run_path(str(Path(__file__).with_name("verify-typed-ir-panic-defer-context.py")))["render_batch_summary"]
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
    def native_oracle(root,src,row):
        # Do not spend a fresh native run until the current structured
        # refusal, or both actual generated Rust builds, is established.
        native=run(root,"native-build",[go,"build","-p=2","-mod=readonly","-o",root/"native","."],cwd=src)
        oracle=run(root,"native",[root/"native"],e=runtime,expected=row["exit"])
        need(not oracle.stdout and oracle.stderr==row["stderr"].encode(),row["id"]+": actual native bytes differ")
        return native,oracle
    receipts=[]
    for row in rows:
        label=row["id"];root=out/label;root.mkdir()
        src=root/"source";src.mkdir()
        source=row["source"].encode();(src/"main.go").write_bytes(source);(src/"go.mod").write_bytes(MODULE)
        crate=root/"generated"
        command=[compiler,"translate","--backend","typed-ir","--source",src,"--package",".",
                 "--out",crate,"--tests","omit","--postprocess","none"]
        tr=run(root,"translate",command,expected=2 if "refusal" in row else 0)
        rec={"id":label,"source":pin(source),"module":pin(MODULE),"native_reexecution":False,
             "translation":status(tr),"profiles":{}}
        if "refusal" in row:
            need(not crate.exists(),label+": refusal generated output")
            reject=json.loads(tr.stderr)
            need(isinstance(reject,dict) and reject["code"]=="typed-ir-unsupported" and
                 reject["detail"]==row["refusal"],label+": different actual refusal")
            batch_crate=root/"batch-generated";batch=root/"batch.json"
            probe=run(root,"batch",[compiler,"translate","--backend","typed-ir","--source",src,"--package",".",
                "--out",batch_crate,"--tests","omit","--postprocess","none","--diagnostics",batch,
                "--diagnostic-scope","reachable"],expected=2)
            need(probe.stderr==tr.stderr and batch.is_file() and not batch.is_symlink() and
                 not batch_crate.exists(),label+": diagnostic mode changed actual refusal/output")
            report_raw=batch.read_bytes();report=json.loads(report_raw)
            need(report["normal_failure"]==reject and probe.stdout==format_report(report,batch),
                 label+": different actual structured primary or reporter summary")
            native,oracle=native_oracle(root,src,row)
            rec.update(native_build=status(native),native=status(oracle),new_native_executed=True,
                       status="structured-refusal",diagnostic=reject,batch=pin(report_raw),batch_process=status(probe))
            receipts.append(rec)
            continue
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
        native,oracle=native_oracle(root,src,row)
        rec.update(native_build=status(native),native=status(oracle),new_native_executed=True)
        for mode in ("debug","release"):
            binary,build_info,binary_pin,dep_pin,linked=prepared[mode]
            need(pin(binary.read_bytes())==binary_pin,label+"/"+mode+": linked executable changed before run")
            actual=run(root,mode,[binary],e=runtime,expected=row["exit"])
            need((actual.stdout,actual.stderr)==(oracle.stdout,oracle.stderr),
                 label+"/"+mode+": actual native/Rust bytes differ")
            rec["profiles"][mode]={"build":build_info,"run":status(actual),"binary":binary_pin,
                "dependencies":dep_pin,"linked":linked}
        need(all(pin(path.read_bytes())==links[path.relative_to(crate).as_posix()] for path in physical.values()),
             label+": generated source changed after actual execution")
        receipts.append(rec)
    for row,rec in zip(rows,receipts):
        src=out/row["id"]/"source"
        need(pin((src/"main.go").read_bytes())==rec["source"] and (src/"go.mod").read_bytes()==MODULE,
             row["id"]+": source changed")
    (out/"receipt.json").write_text(json.dumps({
        "schema":m["schema"],"compiler":pin(compiler.read_bytes()),"selection":pin(manifest_raw),
        "go":gv.decode().strip(),"rust":rv.decode(),"cargo":cv.decode(),
        "runtime_source_pins":RUNTIME_PINS,"runtime_GOTRACEBACK":"none",
        "native_reexecution":False,"full_default_traceback_parity":False,"recover_or_general_unwind":False,
        "cases":receipts},sort_keys=True,indent=2)+"\n")

if __name__=="__main__":
    main()
