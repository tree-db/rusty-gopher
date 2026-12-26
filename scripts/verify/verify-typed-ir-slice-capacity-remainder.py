#!/usr/bin/env python3
"""Only a newly authored, previously unexecuted mutable call-return control.
No prior receipt/raw transfer, completed native/Rust replay or numeric address parity.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess

MODULE=b"module example.invalid/slice-capacity-remainder\n\ngo 1.26.3\n"
SDK_PINS=[
 {"path":"src/runtime/print.go","bytes":6615,"sha256":"28e2bbcd7e43215d955849acc00e9d65e7007ab12e061d853835cfb670ea2810","git":"d65e457a033aaa249227ad267095f5713c6ec6d4"},
 {"path":"src/runtime/string.go","bytes":13936,"git":"15b3868cbc0fc68fc3269fb5f19f9e243fd20ae6","sha256":"ba5aca9b7febcacdbe0e49c308768d79e09da1b2ddd4184e973d9f0c33b95c75"}
]

def need(ok,why):
    if not ok:
        raise RuntimeError(why)

def sha(raw):
    return hashlib.sha256(raw).hexdigest()

def pin(raw):
    return {"bytes":len(raw),"sha256":sha(raw)}

def status(q):
    return {"exit":q.returncode,"stdout":pin(q.stdout),"stderr":pin(q.stderr)}

def main():
    parser=argparse.ArgumentParser(description=__doc__)
    for name in ("compiler","go","manifest","out"):
        parser.add_argument("--"+name,type=Path,required=True)
    a=parser.parse_args()
    compiler,go,manifest=(x.resolve(strict=True) for x in (a.compiler,a.go,a.manifest))
    out=a.out.resolve()
    out.mkdir()
    raw=manifest.read_bytes();(out/"selection.json").write_bytes(raw)
    m=json.loads(raw)
    need(m["schema"]=="rusty-gopher-ordinary-slice-capacity-remaining-fresh/v1" and m["go"]=="go1.26.3" and m["target"]=="linux/amd64","different exact fresh remainder")
    row=m["case"]
    need(row["id"]=="mutable-escaped-string-converted-call-view" and row["native_reexecution"] is False and row["rust_execution"] is False and row["expected_length"]==33 and row["label"]=="returned","different only-new mutable control")
    env={k:v for k,v in os.environ.items() if not k.startswith(("GO","CGO","RUST","CARGO"))}
    env.update(PATH=os.pathsep.join((str(go.parent),env.get("PATH",""))),
        GOTOOLCHAIN="local",GOENV="off",GOWORK="off",GOFLAGS="",GOOS="linux",GOARCH="amd64",GOAMD64="v1",
        CGO_ENABLED="0",GOEXPERIMENT="",GODEBUG="",GOFIPS140="off",GOCACHEPROG="",GOTELEMETRY="off",
        GOMAXPROCS="2",GOPROXY="off",GOSUMDB="off",GONOPROXY="none",GOVCS="*:off")
    runtime={"PATH":"","HOME":str(out),"TZ":"UTC","GOTRACEBACK":"none","LC_ALL":"C"}
    def run(root,label,cmd,*,cwd=out,e=env,expected=0):
        q=subprocess.run(cmd,cwd=cwd,env=e,capture_output=True,timeout=180)
        for kind,b in (("stdout",q.stdout),("stderr",q.stderr),("status",f"{q.returncode}\n".encode())):
            (root/(label+"."+kind)).write_bytes(b)
        need(q.returncode==expected,f"{root.name}/{label}: expected {expected}, see actual streams")
        return q
    gv=run(out,"go-version",[go,"version"]).stdout
    need(gv==b"go version go1.26.3 linux/amd64\n","different Go compiler version")
    actual_target=run(out,"go-target",[go,"env","GOOS","GOARCH","GOAMD64"]).stdout
    need(actual_target==b"linux\namd64\nv1\n","different actual Go compiler target")
    sdk=Path(run(out,"goroot",[go,"env","GOROOT"]).stdout.decode().strip()).resolve(strict=True)
    for p in SDK_PINS:
        file=sdk/p["path"];need(file.resolve(strict=True)==file and file.is_file(),"nonphysical Go runtime source")
        b=file.read_bytes()
        need((len(b),sha(b),hashlib.sha1((f"blob {len(b)}\0").encode()+b).hexdigest())==(p["bytes"],p["sha256"],p["git"]),"different pinned Go runtime source")
    (out/"runtime-source-pins.json").write_text(json.dumps(SDK_PINS,indent=2)+"\n")
    lic=sdk/"LICENSE";need(lic.resolve(strict=True)==lic and lic.is_file(),"nonphysical SDK license")
    license_raw=lic.read_bytes()
    need(sha(license_raw)==m["license_sha256"],"different verified SDK LICENSE")
    root=out/row["id"];root.mkdir()
    src=root/"source";src.mkdir()
    source=row["source"].encode()
    (src/"main.go").write_bytes(source);(src/"go.mod").write_bytes(MODULE);(src/"LICENSE-Go").write_bytes(license_raw)
    crate=root/"generated";batch=root/"batch-diagnostics.json"
    tr=run(root,"translate",[compiler,"translate","--backend","typed-ir","--source",src,"--package",".",
          "--out",crate,"--tests","omit","--postprocess","none","--diagnostics",batch,
          "--diagnostic-scope","reachable"],expected=2)
    diagnostics=[json.loads(line) for line in tr.stderr.splitlines()]
    need(len(diagnostics)==1 and diagnostics[0]["code"]=="typed-ir-unsupported" and diagnostics[0]["detail"]==row["refusal"] and not crate.exists() and batch.is_file(),"different actual capacity refusal or output emitted")
    report=json.loads(batch.read_bytes())
    need(report["schema"]=="go2rust-typed-ir-diagnostics/v1" and report["scope"]=="reachable" and report["normal_failure"]==diagnostics[0],"different actual batch primary")
    native_build=run(root,"native-build",[go,"build","-p=2","-mod=readonly","-o",root/"native","."],cwd=src)
    oracle=run(root,"native",[root/"native"],e=runtime,expected=0)
    need(not oracle.stdout,"unexpected native stdout")
    match=re.fullmatch(rb"returned \[([0-9]+)/([0-9]+)\]0x([1-9a-f][0-9a-f]*)\n",oracle.stderr)
    need(match is not None,"different actual native nonnil header form")
    length,capacity=map(int,match.groups()[:2])
    need(length==33 and capacity>=length,"different actual native descriptor length/cap shape")
    need((src/"main.go").read_bytes()==source and (src/"go.mod").read_bytes()==MODULE and (src/"LICENSE-Go").read_bytes()==license_raw,"source changed")
    rec={"schema":m["schema"],"compiler":pin(compiler.read_bytes()),"selection":pin(raw),
         "go":gv.decode().strip(),"runtime_source_pins":SDK_PINS,"native_reexecution":False,
         "historical_receipt_dependency":False,"rust_executed":False,"cross_process_address_equality":False,
         "case":{"id":row["id"],"source":pin(source),"module":pin(MODULE),"license":pin(license_raw),
                 "translation":status(tr),"diagnostic":diagnostics[0],"batch":pin(batch.read_bytes()),
                 "status":"structured-refusal","native_build":status(native_build),"native":status(oracle),
                 "new_native_executed":True,"native_observed_header":{"label":"returned","length":length,"capacity":capacity,"nonnil":True}}}
    (out/"receipt.json").write_text(json.dumps(rec,sort_keys=True,indent=2)+"\n")
    print("actual native mutable call-return header length",length,"capacity",capacity,"current structured refusal; no old workload")

if __name__=="__main__":
    main()
