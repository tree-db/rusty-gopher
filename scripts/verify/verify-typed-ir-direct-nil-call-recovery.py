#!/usr/bin/env python3
"""Fresh authored checked ordinary nil-call bounded signal recovery.
No historical receipt dependency, previous native/Rust replay or arbitrary panic/signal parity.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import tomllib

MODULE = b"module example.invalid/direct-nil-recover\n\ngo 1.26.3\n"
RUNTIME_PINS = [
    {"path":"src/runtime/print.go","bytes":6615,"sha256":"28e2bbcd7e43215d955849acc00e9d65e7007ab12e061d853835cfb670ea2810","git":"d65e457a033aaa249227ad267095f5713c6ec6d4"},
    {"path":"src/cmd/compile/internal/walk/builtin.go","bytes":35683,"git":"c698caddce91f2da4bb4248af77d41973b9238bb","sha256":"25feb9dedc767bf2564fb4e83b49162a2da6d6ad35f8d817f53f3fd9807049f9"},
    {"path":"src/runtime/panic.go","bytes":49636,"git":"d467e9305d12e6c71dd32055f34601e0d0419432","sha256":"4951c11983710ee957881d230290aa8cb130a873d83c55c86a0e4c7ecd35d190"},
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
    need(m["schema"]=="rusty-gopher-ordinary-direct-nil-call-recovery-fresh/v1" and m["go"]=="go1.26.3"
         and m["target"]=="linux/amd64" and m["rust"]=="1.93.1",
         "different exact fresh direct nil recover manifest")
    rows=m["cases"]
    need([r["id"] for r in rows]==["direct-nil-same-frame-recovery","direct-nil-propagated-to-caller","ordinary-known-nonnil-call","nonzero-signature-nil-call-refused","callable-parameter-refused","multiple-ordinary-call-sites-refused","ordinary-nil-call-in-deferred-literal-refused"]
         and all("refusal" not in r for r in rows[:3]) and all("refusal" in r for r in rows[3:]),
         "different only-new direct nil recovery roster")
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
    license_path=sdk/"LICENSE"
    need(license_path.resolve(strict=True)==license_path and license_path.is_file(),"nonphysical Go license")
    license_raw=license_path.read_bytes()
    need(sha(license_raw)==m["license_sha256"],"different actual pinned Go license")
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
        native=run(root,"native-build",[go,"build","-p=2","-mod=readonly","-o",root/"native","."],cwd=src)
        oracle=run(root,"native",[root/"native"],e=runtime,expected=0)
        need(not oracle.stdout,row["id"]+": actual native stdout differs")
        if "refusal" not in row:
            need(oracle.stderr==row["expected_stderr"].encode(),row["id"]+": actual bounded nil-call recovery output differs")
        return native,oracle
    receipts=[]
    for row in rows:
        label=row["id"];root=out/label;root.mkdir()
        src=root/"source";src.mkdir()
        source=row["source"].encode();(src/"main.go").write_bytes(source);(src/"go.mod").write_bytes(MODULE)
        (src/"LICENSE-Go").write_bytes(license_raw)
        crate=root/"generated";batch=root/"batch-diagnostics.json"
        command=[compiler,"translate","--backend","typed-ir","--source",src,"--package",".",
                 "--out",crate,"--tests","omit","--postprocess","none","--diagnostics",batch,"--diagnostic-scope","reachable"]
        rec={"id":label,"source":pin(source),"module":pin(MODULE),"native_reexecution":False,"profiles":{}}
        if "refusal" in row:
            tr=run(root,"translate",command,expected=2)
            diagnostics=[json.loads(line) for line in tr.stderr.splitlines()]
            need(len(diagnostics)==1 and diagnostics[0]["code"]=="typed-ir-unsupported" and
                 row["refusal"]=="structured-unsupported" and not crate.exists() and batch.is_file(),
                 label+": wrong actual structured refusal or generated crate")
            report=json.loads(batch.read_bytes())
            need(report["schema"]=="go2rust-typed-ir-diagnostics/v1" and report["scope"]=="reachable" and
                 report["normal_failure"]==diagnostics[0],label+": different actual batch primary")
            native,oracle=native_oracle(root,src,row)
            rec.update(translation=status(tr),diagnostic=diagnostics[0],batch=pin(batch.read_bytes()),status="structured-refusal",
                       native_build=status(native),native=status(oracle),new_native_executed=True)
            receipts.append(rec)
            continue
        tr=run(root,"translate",command,expected=0)
        rec["translation"]=status(tr)
        need(not batch.exists() and not any(f.is_symlink() or f.suffix==".go" for f in crate.rglob("*")),"invalid actual Go-free emitted crate")
        cargo_manifest=tomllib.loads((crate/"Cargo.toml").read_text())
        cargo_lock=tomllib.loads((crate/"Cargo.lock").read_text())
        need(not any(cargo_manifest.get(k) for k in ("dependencies","build-dependencies","dev-dependencies","target","workspace")) and
             len(cargo_lock.get("package",[]))==1 and not cargo_lock["package"][0].get("dependencies")
             and not (crate/"build.rs").exists() and not (crate/".cargo").exists(),
             "unexpected generated build dependency/effect")
        notices={"LICENSE-Go":m["license_sha256"],
                 "PATENTS-Go":"96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc"}
        for leaf in crate.rglob("*"):
            if leaf.is_file():
                rel=leaf.relative_to(crate)
                if len(rel.parts)==1:
                    allowed=leaf.name in ("Cargo.toml","Cargo.lock","rustfmt.toml","LICENSE",*notices) or re.fullmatch(r"go2rust-[a-z0-9-]+\.json",leaf.name)
                    if leaf.name in notices:
                        need(sha(leaf.read_bytes())==notices[leaf.name],"different canonical attribution")
                else:
                    allowed=rel.parts[0]=="src" and leaf.suffix==".rs"
                need(allowed,"unexpected generated source leaf")
        report=json.loads((crate/"go2rust-typed-ir.json").read_bytes())
        mapping=json.loads((crate/"go2rust-manifest.json").read_bytes())
        entry,=mapping["files"]
        need(mapping["backend"]==report["backend"]=="typed-ir" and report["legacy_fallback"] is False and
             entry["go"]=="main.go" and entry["sha256"]==sha(source) and entry["rust"]=="src/go/main.rs" and
             entry["role"]=="production","different actual source mapping")
        mapped=crate/"src/go/main.rs"
        generated=mapped.read_bytes()
        need(all(marker.encode() in generated for marker in row["required_markers"]),
             label+": actual direct nil-call marker/recover renderer missing")
        runtime_source=Path(__file__).resolve().parents[2]/"internal/compiler/runtime/typed_ir_recover.rs"
        need((crate/"src/go_recover.rs").read_bytes()==runtime_source.read_bytes() and
             not (crate/"src/go_shared_memory.rs").exists(),label+": wrong actual ordinary bounded recover runtime")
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
                 (crate/"src/go_recover.rs").resolve() in dependencies and mapped.resolve() in dependencies,
                 label+": actual linked source roster differs")
            (root/(mode+"-actual-rustc.d")).write_bytes(dep)
            prepared[mode]=(binary,status(build),pin(binary.read_bytes()),pin(dep),
                            sorted(f.relative_to(crate).as_posix() for f in dependencies))
        native,oracle=native_oracle(root,src,row)
        rec.update(native_build=status(native),native=status(oracle),new_native_executed=True)
        for mode in ("debug","release"):
            binary,build_info,binary_pin,dep_pin,linked=prepared[mode]
            need(pin(binary.read_bytes())==binary_pin,label+"/"+mode+": linked executable changed before run")
            actual=run(root,mode,[binary],e=runtime,expected=0)
            need(actual.stdout==oracle.stdout and actual.stderr==oracle.stderr,
                 label+"/"+mode+": actual native/Rust exact bounded direct nil recovery streams differ")
            rec["profiles"][mode]={"build":build_info,"run":status(actual),"binary":binary_pin,
                "dependencies":dep_pin,"linked":linked}
        need(all(pin(path.read_bytes())==links[path.relative_to(crate).as_posix()] for path in physical.values()),
             label+": generated source changed after actual execution")
        receipts.append(rec)
    for row,rec in zip(rows,receipts):
        src=out/row["id"]/"source"
        need(pin((src/"main.go").read_bytes())==rec["source"] and (src/"go.mod").read_bytes()==MODULE and (src/"LICENSE-Go").read_bytes()==license_raw,
             row["id"]+": source changed")
    (out/"receipt.json").write_text(json.dumps({
        "schema":m["schema"],"compiler":pin(compiler.read_bytes()),"selection":pin(manifest_raw),
        "go":gv.decode().strip(),"rust":rv.decode(),"cargo":cv.decode(),
        "runtime_source_pins":RUNTIME_PINS,"runtime_GOTRACEBACK":"none",
        "native_reexecution":False,"historical_receipt_dependency":False,"escaping_signal_parity":False,
        "cases":receipts},sort_keys=True,indent=2)+"\n")

if __name__=="__main__":
    main()
