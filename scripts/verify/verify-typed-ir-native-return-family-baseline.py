#!/usr/bin/env python3
"""Independent native-valid formatter return-family baseline; no grant to a new provider."""
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import tempfile
import time

CASES = [
  {
    "id": "parseuint-direct",
    "source": "package main\n\nimport (\n \"fmt\"\n \"strconv\"\n)\n\nfunc main() {\n v, err := strconv.ParseUint(\"x\", 10, 8)\n fmt.Println(v, err)\n v, err = strconv.ParseUint(\"256\", 10, 8)\n fmt.Println(v, err)\n v, err = strconv.ParseUint(\"42\", 10, 8)\n fmt.Println(v, err)\n}\n"
  },
  {
    "id": "parseuint-forwarded",
    "source": "package main\n\nimport (\n \"fmt\"\n \"strconv\"\n)\n\nfunc parse(s string) (uint64, error) {\n return strconv.ParseUint(s, 10, 8)\n}\n\nfunc main() {\n v, err := parse(\"x\")\n fmt.Println(v, err)\n v, err = parse(\"256\")\n fmt.Println(v, err)\n v, err = parse(\"42\")\n fmt.Println(v, err)\n}\n"
  }
]
SOURCE_SHA = {
    "parseuint-direct":"2e022926f17bf5dee48c448cd3f8cbc6c49036fbc976b049408848bcd452dc1f",
    "parseuint-forwarded":"62874a0137196a60dfc17bd5ed36fbe0193e43906f980b98892829e52b8724a3",
}
EXPECTED = b"0 strconv.ParseUint: parsing \"x\": invalid syntax\n255 strconv.ParseUint: parsing \"256\": value out of range\n42 <nil>\n"
EXPECTED_SHA = "518275fa1e220f37aafdb8a59e488d928a34ef529dbcc46412f746ce42512773"

def need(ok, detail):
    if not ok:
        raise RuntimeError(detail)

def sha(raw):
    return hashlib.sha256(raw).hexdigest()

def jsonfile(path, value):
    path.write_text(json.dumps(value, sort_keys=True, indent=2)+"\n")

def main():
    need(len(sys.argv)==3, "usage: verifier compiler fresh-evidence")
    compiler = Path(sys.argv[1]).resolve(strict=True)
    evidence = Path(sys.argv[2])
    need(evidence.is_absolute() and not evidence.exists(), "fresh absolute evidence")
    evidence.mkdir()
    need(sha(EXPECTED)==EXPECTED_SHA, "different independent frozen native expectation")
    env={k:v for k,v in os.environ.items() if not k.startswith(("GO","CGO","RUST","CARGO"))}
    env.update(GOENV="off",GOWORK="off",GOTOOLCHAIN="local",GOFLAGS="",GOOS="linux",GOARCH="amd64",
               GOAMD64="v1",CGO_ENABLED="0",GOPROXY="off",GOSUMDB="off",GOEXPERIMENT="",GODEBUG="",
               GOFIPS140="off",GOCACHEPROG="",GOMAXPROCS="2",GOTELEMETRY="off",LC_ALL="C")
    go=Path(shutil.which("go",path=env["PATH"])).resolve(strict=True)
    rustup=Path(shutil.which("rustup",path=env["PATH"])).resolve(strict=True)
    state={"schema":"rg-native-return-family-baseline/v1","compiler_sha256":sha(compiler.read_bytes()),"cases":{}}
    jsonfile(evidence/"result.json",state)
    def run(folder,label,args,cwd,e,timeout=180):
        start=time.monotonic()
        p=subprocess.run(args,cwd=cwd,env=e,capture_output=True,timeout=timeout)
        (folder/(label+".stdout")).write_bytes(p.stdout)
        (folder/(label+".stderr")).write_bytes(p.stderr)
        (folder/(label+".status")).write_text(f"{p.returncode}\n")
        receipt={"status":p.returncode,"stdout_sha256":sha(p.stdout),"stderr_sha256":sha(p.stderr),
                 "stdout_bytes":len(p.stdout),"stderr_bytes":len(p.stderr),"elapsed_seconds":time.monotonic()-start}
        jsonfile(folder/(label+".json"),receipt)
        return p,receipt
    with tempfile.TemporaryDirectory(prefix="rg-native-return-family-") as tmp:
        root=Path(tmp).resolve(strict=True)
        empty,tools,home=root/"empty",root/"rust-tools",root/"cargo-home"
        for p in (empty,tools,home):
            p.mkdir()
        gv,_=run(evidence,"go-version",[go,"version"],root,env)
        need(gv.returncode==0 and gv.stdout==b"go version go1.26.3 linux/amd64\n","different actual Go toolchain")
        rustbin=Path(subprocess.check_output([rustup,"which","--toolchain","1.93.1","rustc"],env=env).decode().strip()).parent
        for name in ("cargo","rustc","rustdoc","cc","gcc","as","ar","ld","strip","ranlib"):
            src=rustbin/name if name in {"cargo","rustc","rustdoc"} else Path(shutil.which(name,path="/usr/bin:/bin") or "")
            need(src.is_file() and src.is_absolute(),f"missing actual linker/tool {name}")
            (tools/name).symlink_to(src.resolve())
        need(shutil.which("go",path=str(tools)) is None,"Rust build PATH leaked Go")
        rust_env={"PATH":str(tools),"HOME":str(empty),"CARGO_HOME":str(home),"CARGO_NET_OFFLINE":"true",
                  "CARGO_INCREMENTAL":"0","CARGO_BUILD_JOBS":"1","LC_ALL":"C"}
        bare={"PATH":"","HOME":str(empty),"LC_ALL":"C"}
        rv,_=run(evidence,"rust-version",[tools/"rustc","-vV"],root,rust_env)
        need(rv.returncode==0 and b"release: 1.93.1\n" in rv.stdout and b"host: x86_64-unknown-linux-gnu\n" in rv.stdout,
             "different actual Rust toolchain")
        for case in CASES:
            name=case["id"]; source=case["source"].encode()
            need(sha(source)==SOURCE_SHA[name],"different frozen neutral original")
            case_root,folder=root/name,evidence/name
            case_root.mkdir();folder.mkdir()
            app=case_root/"source";app.mkdir()
            mod=f"module example.test/{name}\n\ngo 1.26.3\n".encode()
            (app/"main.go").write_bytes(source);(app/"go.mod").write_bytes(mod)
            (folder/"main.go").write_bytes(source);(folder/"go.mod").write_bytes(mod)
            exe=case_root/"native"
            build,brec=run(folder,"native-build",[go,"build","-p=2","-mod=readonly","-trimpath","-buildvcs=false","-o",exe,"."],app,env)
            need(build.returncode==0,"actual native failed build "+name)
            native,nrec=run(folder,"native",[exe],empty,bare,30)
            need(native.returncode==0 and native.stdout==EXPECTED and native.stderr==b"","actual frozen native oracle differs "+name)
            crate=case_root/"generated"
            tr,trec=run(folder,"translate",[compiler,"translate","--backend","typed-ir","--source",app,"--package",".",
                "--tests","omit","--postprocess","none","--out",crate],case_root,env)
            need((app/"main.go").read_bytes()==source and (app/"go.mod").read_bytes()==mod,"original changed")
            outcome={"source_sha256":sha(source),"native_build":brec,"native":nrec,"translation":trec}
            state["cases"][name]=outcome
            if tr.returncode:
                need(tr.returncode==2 and not tr.stdout and not crate.exists() and not crate.is_symlink(),
                     "non-atomic or wrong actual translator failure")
                refusal=json.loads(tr.stderr)
                need(refusal.get("code") and refusal.get("detail"),"no actual translator diagnostic")
                outcome.update(status="structured-refusal",diagnostic=refusal)
                print(name,"MEASURED_TRANSLATION_REFUSAL",json.dumps(refusal,sort_keys=True))
                jsonfile(evidence/"result.json",state)
                continue
            need(not tr.stderr and crate.is_dir(),"unexpected translator output")
            manifest=json.loads((crate/"go2rust-manifest.json").read_bytes())
            need(len(manifest["files"])==1 and manifest["files"][0]["go"]=="main.go" and
                 manifest["files"][0]["sha256"]==sha(source) and manifest["files"][0]["rust"]=="src/go/main.rs",
                 "different actual source counterpart")
            need((crate/"Cargo.toml").read_text()=='[package]\nname = "go2rust-output"\nversion = "0.0.0"\nedition = "2021"\npublish = false\n' and
                 (crate/"Cargo.lock").read_text()=='# Generated by go2rust.\nversion = 4\n\n[[package]]\nname = "go2rust-output"\nversion = "0.0.0"\n',
                 "unexpected Rust project build authority")
            for parent in [crate,*crate.parents]:
                need(not (parent/".cargo").exists(),"unexpected Cargo parent config")
            for notice,digest in {"LICENSE-Go":"911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad",
                                  "PATENTS-Go":"96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc"}.items():
                path=crate/notice
                need(path.is_file() and not path.is_symlink() and sha(path.read_bytes())==digest,
                     "different actual canonical Go notice")
            leafs=[]; retained=folder/"crate";retained.mkdir()
            for p in sorted(crate.rglob("*")):
                rel=p.relative_to(crate).as_posix()
                need(not p.is_symlink() and p.resolve(strict=True)==p,"unexpected generated symlink")
                if p.is_dir():
                    need(rel=="src" or rel.startswith("src/"),"unexpected crate dir")
                    continue
                if rel.startswith("src/"):
                    need(rel.endswith(".rs"),"unexpected generated source")
                    leafs.append(rel)
                else:
                    need("/" not in rel and (rel in {"Cargo.toml","Cargo.lock","LICENSE-Go","PATENTS-Go","rustfmt.toml"} or
                         rel.startswith("go2rust-") and rel.endswith(".json")),"unexpected generated build input")
                need(p.is_file(),"unexpected generated nonregular file")
                body=p.read_bytes()
                if rel=="rustfmt.toml":
                    need(body==b'edition = "2021"\nstyle_edition = "2021"\n',"different canonical rustfmt configuration")
                dest=retained/rel;dest.parent.mkdir(parents=True,exist_ok=True);dest.write_bytes(body)
            need("src/main.rs" in leafs and "src/go/main.rs" in leafs,"missing actual Rust source")
            exe.unlink()
            app.rename(case_root/"detached-source")
            outcome["profiles"]={}
            for profile in ("debug","release"):
                target=case_root/("target-"+profile)
                args=[tools/"cargo","build","--offline","--locked","--target-dir",target,"--message-format=json"]
                if profile=="release":args.append("--release")
                built,br=run(folder,profile+"-cargo",args,crate,rust_env)
                pp={"build":br}
                outcome["profiles"][profile]=pp
                if built.returncode:
                    outcome["status"]="rust-build-failed";break
                msgs=[json.loads(line) for line in built.stdout.splitlines()]
                need([m["success"] for m in msgs if m.get("reason")=="build-finished"]==[True],"actual build-finished absent")
                record,=[m for m in msgs if m.get("reason")=="compiler-artifact" and m.get("executable")]
                rex=target/profile/"go2rust-output"
                need(record["target"]["kind"]==["bin"] and record["fresh"] is False and
                     Path(record["manifest_path"])==crate/"Cargo.toml" and Path(record["executable"])==rex,
                     "different actual Rust executable receipt")
                linked,=[p for p in rex.parent.joinpath("deps").iterdir() if re.fullmatch(r"go2rust_output-[0-9a-f]+",p.name)
                         and p.is_file() and not p.is_symlink() and p.samefile(rex)]
                dep=linked.with_suffix(".d").read_bytes();(folder/(profile+".rustc-dep-info")).write_bytes(dep)
                prefix=str(linked).replace("\\","\\\\").replace(" ","\\ ")+": "
                rule,=[line[len(prefix):] for line in dep.decode().splitlines() if line.startswith(prefix)]
                deps=[(crate/re.sub(r"\\(.)",r"\1",p)).resolve(strict=True).relative_to(crate).as_posix()
                      for p in re.findall(r"(?:\\[^\r\n]|[^\\\s])+",rule)]
                need(sorted(deps)==sorted(leafs),"different exact linked Rust leaf inventory")
                execution,xr=run(folder,profile,[rex],empty,bare,30)
                pp["execution"]=xr
                need(execution.returncode==native.returncode and execution.stdout==native.stdout and execution.stderr==native.stderr,
                     "actual Rust differs from frozen native")
            if "status" not in outcome:
                outcome["status"]="native-rust-parity"
            jsonfile(evidence/"result.json",state)
    print(json.dumps({k:v["status"] for k,v in state["cases"].items()},sort_keys=True))

if __name__=="__main__":
    main()
