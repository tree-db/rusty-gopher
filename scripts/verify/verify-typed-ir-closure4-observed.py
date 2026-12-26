#!/usr/bin/env python3
"""First current typed-IR unchanged closure4 candidate against prior recorded official native metadata only.
No prior raw output access, native replay or historical Rust execution.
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

MODULE = b"module example.invalid/official-ordinary/closure4\n\ngo 1.26.3\n"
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
    need(m["schema"]=="rusty-gopher-observed-recorded-native-original-candidate/v1" and m["go"]=="go1.26.3"
         and m["rust"]=="1.93.1" and m["target"]=="linux/amd64" and
         m["commit"]=="2dc996f71b0ebafb77e64433e58333e049488a3c",
         "different exact observed-native original candidate selection")
    observed=m["prior_recorded_row"];source_spec=m["source"]
    need(source_spec["id"]=="closure4" and source_spec["path"]=="test/closure4.go" and source_spec["output"] is None,
         "different unchanged original source selection")
    need(m["prior_native_reexecution"] is False and m["prior_raw_receipt_embedded"] is False and m["raw_transfer"] is False
         and observed["name"]=="closure4.go" and observed["role"]=="selected" and observed["source_sha256"]==source_spec["sha256"]
         and observed["official"]=="pass" and observed["status"]=="translator_refused" and observed["official_output_sha256"]==sha(b"")
         and observed["first_diagnostic"]=={"code":"unsupported","path":"closure4.go","line":12,"column":2,
             "detail":"defer/recover requires one leading typed string-error recovery into a named result"},
         "different prior recorded selected case")
    repo=Path(__file__).resolve().parents[2]
    expected_paths=["audits/official-go/cohorts/value-semantics.function-values.json",
                    "audits/official-go/cohorts/value-semantics.function-values.recorded.json"]
    need([x["path"] for x in m["prior_inventory"]]==expected_paths,"different tracked record roster")
    inventories=[]
    for spec in m["prior_inventory"]:
        raw=(repo/spec["path"]).read_bytes()
        need(len(raw)==spec["bytes"] and sha(raw)==spec["sha256"] and
             hashlib.sha1((f"blob {len(raw)}\0").encode()+raw).hexdigest()==spec["git"],
             "different already tracked prior metadata (not old raw output)")
        inventories.append(json.loads(raw))
    cohort,recorded=inventories
    need(cohort["version"]=="go1.26.3" and cohort["target"]=="linux/amd64" and
         recorded["manifest_sha256"]==m["prior_inventory"][0]["sha256"] and
         [x for x in cohort["cases"] if x["name"]=="closure4.go"]==
         [{"name":"closure4.go","role":"selected","directive":"run","sha256":source_spec["sha256"],"output_sha256":None}] and
         [x for x in recorded["results"] if x["name"]=="closure4.go"]==[observed],
         "different observed historical selection/result")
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
        if expected is not None:
            need(q.returncode==expected,f"{root.name}/{label}: expected {expected}, see exact streams")
        return q
    gv=run(out,"go-version",[go,"version"]).stdout
    rv=run(out,"rustc-version",[rustc,"-Vv"]).stdout
    cv=run(out,"cargo-version",[cargo,"-V"]).stdout
    need(gv==b"go version go1.26.3 linux/amd64\n" and b"\nrelease: 1.93.1\n" in rv and
         b"\nhost: x86_64-unknown-linux-gnu\n" in rv and cv.startswith(b"cargo 1.93.1 "),
         "incorrect actual pinned toolchain")
    sdk=Path(run(out,"goroot",[go,"env","GOROOT"]).stdout.decode().strip()).resolve(strict=True)
    license_path=sdk/"LICENSE"
    need(license_path.resolve(strict=True)==license_path and sha(license_path.read_bytes())==m["license_sha256"],"different pinned Go distribution license")
    source_path=sdk/source_spec["path"]
    need(source_path.resolve(strict=True)==source_path and source_path.is_file(),"different actual pinned original source")
    source=source_path.read_bytes()
    need(len(source)==source_spec["bytes"] and sha(source)==source_spec["sha256"] and
         hashlib.sha1((f"blob {len(source)}\0").encode()+source).hexdigest()==source_spec["git"],"different actual unchanged closure4 source")
    need(not (sdk/"test/closure4.out").exists(),"unexpected pinned upstream expected output")
    expected=b""
    license_raw=license_path.read_bytes()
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
    root=out/"closure4";root.mkdir()
    src=root/"source";src.mkdir()
    (src/"closure4.go").write_bytes(source);(src/"go.mod").write_bytes(MODULE)
    (src/"LICENSE-Go").write_bytes(license_raw)
    crate=root/"generated";batch=root/"batch-diagnostics.json"
    command=[compiler,"translate","--backend","typed-ir","--source",src,"--package",".",
             "--out",crate,"--tests","omit","--postprocess","none","--diagnostics",batch,"--diagnostic-scope","reachable"]
    tr=run(root,"translate",command,cwd=src,expected=None)
    rec={"id":"closure4","source":pin(source),"module":pin(MODULE),"native_reexecution":False,
         "native_executed":False,"prior_native_observed_metadata":observed,
         "prior_raw_receipt_embedded":False,"translation":status(tr),"profiles":{}}
    if tr.returncode!=0:
        need(tr.returncode==2 and not crate.exists() and not crate.is_symlink() and batch.is_file(),"not actual structured refusal")
        diagnostics=[json.loads(line) for line in tr.stderr.splitlines()]
        need(len(diagnostics)==1 and diagnostics[0]["code"].startswith("typed-ir"),"different actual current primary")
        report=json.loads(batch.read_bytes())
        need(report["schema"]=="go2rust-typed-ir-diagnostics/v1" and report["scope"]=="reachable" and
             report["normal_failure"]==diagnostics[0],"different actual current batch primary")
        rec.update(status="structured-refusal",diagnostic=diagnostics[0],batch=pin(batch.read_bytes()))
    else:
        need(not batch.exists() and not any(f.is_symlink() or f.suffix==".go" for f in crate.rglob("*")),"invalid actual Go-free emitted crate")
        cargo_manifest=tomllib.loads((crate/"Cargo.toml").read_text())
        cargo_lock=tomllib.loads((crate/"Cargo.lock").read_text())
        need(not any(cargo_manifest.get(k) for k in ("dependencies","build-dependencies","dev-dependencies","target","workspace")) and
             len(cargo_lock.get("package",[]))==1 and not cargo_lock["package"][0].get("dependencies")
             and not (crate/"build.rs").exists() and not (crate/".cargo").exists(),
             "unexpected external Cargo dependency or generated build effect")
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
             entry["go"]=="closure4.go" and entry["sha256"]==sha(source) and
             entry["rust"]=="src/go/closure4.rs" and entry["role"]=="production","different actual original mapping")
        label="closure4"
        mapped=crate/"src/go/closure4.rs"
        generated=mapped.read_bytes()
        physical={f.resolve():f for f in (crate/"src").rglob("*.rs") if f.is_file() and not f.is_symlink()}
        need(len(physical)==len(list((crate/"src").rglob("*.rs"))) and mapped.resolve() in physical,
             label+": invalid physical source inventory")
        links={f.relative_to(crate).as_posix():pin(f.read_bytes()) for f in physical.values()}
        rec.update(status="pass",mapped={"path":"src/go/closure4.rs",**pin(generated)},physical_links=links)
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
                 mapped.resolve() in dependencies,
                 label+": actual linked source roster differs")
            (root/(mode+"-actual-rustc.d")).write_bytes(dep)
            prepared[mode]=(binary,status(build),pin(binary.read_bytes()),pin(dep),
                            sorted(f.relative_to(crate).as_posix() for f in dependencies))
        for mode in ("debug","release"):
            binary,build_info,binary_pin,dep_pin,linked=prepared[mode]
            need(pin(binary.read_bytes())==binary_pin,label+"/"+mode+": linked executable changed before run")
            actual=run(root,mode,[binary],e=runtime,expected=0)
            need(not actual.stdout and actual.stderr==expected and status(actual)=={"exit":0,"stdout":pin(b""),"stderr":pin(expected)},
                 label+"/"+mode+": actual generated Rust does not match recorded prior official empty combined output")
            rec["profiles"][mode]={"build":build_info,"run":status(actual),"binary":binary_pin,
                "dependencies":dep_pin,"linked":linked}
        need(all(pin(path.read_bytes())==links[path.relative_to(crate).as_posix()] for path in physical.values()),
             label+": generated source changed after actual execution")
    need(pin((src/"closure4.go").read_bytes())==rec["source"] and (src/"go.mod").read_bytes()==MODULE and (src/"LICENSE-Go").read_bytes()==license_raw,
         "actual source changed")
    need(not (root/"native").exists() and not list(root.glob("native*")),"unexpected native workload")
    (out/"receipt.json").write_text(json.dumps({
        "schema":m["schema"],"compiler":pin(compiler.read_bytes()),"selection":pin(manifest_raw),
        "go":gv.decode().strip(),"rust":rv.decode(),"cargo":cv.decode(),
        "native_reexecution":False,"prior_raw_receipt_embedded":False,"raw_transfer":False,
        "comparison_scope":"actual current typed IR/Rust versus previously recorded official selected-case empty combined output metadata; no old raw output inspected",
        "cases":[rec]},sort_keys=True,indent=2)+"\n")
    print(label if tr.returncode==0 else "closure4",rec["status"],rec.get("diagnostic",""))

if __name__=="__main__":
    main()
