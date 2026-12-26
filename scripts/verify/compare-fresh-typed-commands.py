"""Focused Go → typed IR → Go-free Rust parity; no previous workload input or execution."""
import hashlib,json,os,pathlib,re,shutil,subprocess,sys,time
from pathlib import Path

if not __debug__:
    raise RuntimeError("parity qualification requires Python assertions enabled")

def invoke(args, cwd, env, timeout=120):
    t=time.monotonic_ns()
    p=subprocess.run(list(map(str,args)),cwd=cwd,env=env,capture_output=True,timeout=timeout)
    return p,round((time.monotonic_ns()-t)/1e6,3)

def interface_header_shape(raw):
    # These are the sampled builtin diagnostic header addresses of the
    # program under test, not a cross-process pointer comparison.
    # Normalize type and data identity partitions independently within
    # each labeled row. Preserve nil/non-nil syntax and alias relations,
    # while not demanding equality of actually different numeric addresses.
    text=raw.decode("ascii","strict")
    assert text.endswith("\n"),"interface header diagnostic needs a newline"
    shape=[]
    header=re.compile(r"\((0x(?:0|[1-9a-f][0-9a-f]*)),(0x(?:0|[1-9a-f][0-9a-f]*))\)")
    for line in text.splitlines():
        label,*values=line.split(" ")
        assert re.fullmatch(r"[a-z-]+",label) and values,"invalid interface header row"
        type_ids,data_ids={},{}
        type_shape,data_shape=[],[]
        for value in values:
            match=header.fullmatch(value)
            assert match is not None,"invalid actual interface header syntax"
            typ,data=match.groups()
            assert typ!="0x0" or data=="0x0","nil interface has nonnil data"
            type_shape.append(0 if typ=="0x0" else type_ids.setdefault(typ,len(type_ids)+1))
            data_shape.append(0 if data=="0x0" else data_ids.setdefault(data,len(data_ids)+1))
        shape.append([label,type_shape,data_shape])
    return shape

def main():
    compiler,go,cargo,rustc=(Path(a).resolve(strict=True) for a in sys.argv[1:5])
    temp=Path(sys.argv[5]).resolve();temp.mkdir()
    manifest=Path(sys.argv[6]).resolve(strict=True)
    cases=json.loads(manifest.read_text())["cases"]
    if not cases or len(cases)>50 or len({x["id"] for x in cases})!=len(cases):raise ValueError("invalid case inventory")
    controls=temp/"link-tools";controls.mkdir()
    for name in ("cc","gcc","ld","as","ar","strip","ranlib","nm","objcopy","sh"):
        target=shutil.which(name,path="/usr/bin:/bin")
        if target:(controls/name).symlink_to(Path(target).resolve())
    assert (controls/"cc").exists() and (controls/"ld").exists() and not shutil.which("go",path=str(controls))
    compile_env=dict(os.environ);compile_env.update({"GOPROXY":"off","GOSUMDB":"off","GOWORK":"off","GOTOOLCHAIN":"local","GOENV":"off","GOFLAGS":""})
    report={"compiler_sha256":hashlib.sha256(compiler.read_bytes()).hexdigest(),"cases":[]}
    try:
        for case in cases:
            cid=case["id"];assert cid and all(c in "abcdefghijklmnopqrstuvwxyz0123456789-" for c in cid)
            root=temp/cid;src=root/"source";src.mkdir(parents=True)
            body=case["source"].encode();(src/"main.go").write_bytes(body)
            (src/"go.mod").write_text(f"module example.invalid/finite-dynamic/{cid}\n\ngo 1.26.3\n")
            home=root/"blank";home.mkdir();chome=root/"cargo-home";chome.mkdir()
            runenv={"HOME":str(home),"PATH":"","LC_ALL":"C","TZ":"UTC"}
            native=root/"native"
            item={"id":cid,"source_sha256":hashlib.sha256(body).hexdigest(),"profiles":{},"status":"incomplete"}
            report["cases"].append(item)
            p,ng=invoke([go,"build","-p=2","-trimpath","-o",native,"."],src,compile_env)
            item.update({"go_build_ms":ng,"go_build_exit":p.returncode})
            assert p.returncode==0,(cid,p.stderr.decode(errors="replace"))
            oracle,nr=invoke([native],home,runenv,12)
            item.update({"go_run_ms":nr,"native_exit":oracle.returncode})
            assert oracle.returncode==0,cid
            dest=root/"generated";diag=root/"diagnostics.json"
            tr,translation_ms=invoke([compiler,"translate","--backend","typed-ir","--source",src,"--package",".","--out",dest,"--tests","omit","--postprocess","none","--diagnostics",diag,"--diagnostic-scope","reachable"],src,compile_env)
            item.update({"translation_ms":translation_ms,"translate_exit":tr.returncode})
            if case.get("refuse"):
                assert tr.returncode==2 and not dest.exists() and diag.is_file(),(cid,tr.returncode,tr.stderr.decode(errors="replace"))
                assert "typed-ir" in diag.read_text(),cid
                item["status"]="refused";print(cid,"refused",flush=True);continue
            assert tr.returncode==0 and dest.is_dir(),(cid,tr.stderr.decode(errors="replace"))
            header_rows=case.get("interface_header_rows")
            checked=oracle.stderr.decode("ascii")
            if header_rows is not None:
                assert "expected" not in case and isinstance(header_rows,list) and header_rows,cid
                assert not oracle.stdout and interface_header_shape(oracle.stderr)==header_rows,(cid,interface_header_shape(oracle.stderr))
            else:
                assert not oracle.stdout and checked==case["expected"],(cid,checked)
            mapping=json.loads((dest/"go2rust-manifest.json").read_bytes());ir=json.loads((dest/"go2rust-typed-ir.json").read_bytes());row,=mapping["files"]
            assert mapping["backend"]==ir["backend"]=="typed-ir" and ir["legacy_fallback"] is False
            assert row["go"]=="main.go" and row["sha256"]==item["source_sha256"] and row["role"]=="production" and row["rust"]=="src/go/main.rs"
            mapped=(dest/row["rust"]).read_bytes()
            assert all(m.encode() in mapped for m in case.get("markers",[])),cid
            import tomllib
            manifest=tomllib.loads((dest/"Cargo.toml").read_text())
            assert not any(manifest.get(k) for k in ("dependencies","build-dependencies","dev-dependencies","target","workspace"))
            assert not (dest/"build.rs").exists() and not (dest/".cargo").exists()
            cargoenv={"HOME":str(home),"PATH":str(controls),"CARGO_HOME":str(chome),"RUSTC":str(rustc),"CARGO_NET_OFFLINE":"true","CARGO_INCREMENTAL":"0","LC_ALL":"C"}
            for mode in ("debug","release"):
                build,dt=invoke([cargo,"build","--locked","--offline","--jobs","1","--message-format=json-render-diagnostics"]+(["--release"] if mode=="release" else []),dest,cargoenv)
                item["profiles"][mode]={"rust_build_ms":dt,"rust_build_exit":build.returncode}
                assert build.returncode==0,(cid,mode,build.stderr.decode(errors="replace"),build.stdout.decode(errors="replace")[-3000:])
                artifacts=[json.loads(l) for l in build.stdout.splitlines() if l]
                (a,)=[a for a in artifacts if a.get("reason")=="compiler-artifact" and a.get("executable") and a.get("target",{}).get("kind")==["bin"]]
                exe=Path(a["executable"])
                assert not a["fresh"] and exe.parent==dest/"target"/mode and a["manifest_path"]==str(dest/"Cargo.toml"),cid
                dep=exe.with_suffix(".d").read_bytes();assert row["rust"].encode() in dep and all(x.encode() in dep for x in case.get("linked_runtime",[]))
                ran,rt=invoke([exe],home,runenv,12)
                item["profiles"][mode].update({"rust_run_ms":rt,"exit":ran.returncode})
                if header_rows is not None:
                    assert (ran.returncode,ran.stdout)==(oracle.returncode,oracle.stdout),(cid,mode,ran.returncode)
                    assert interface_header_shape(ran.stderr)==header_rows,(cid,mode,interface_header_shape(ran.stderr))
                else:
                    assert (ran.returncode,ran.stdout,ran.stderr)==(oracle.returncode,oracle.stdout,oracle.stderr),(cid,mode,ran.stderr)
            if header_rows is not None:
                item.update({"status":"pass","comparison":"implementation-specific-interface-header-address-relations","header_rows":header_rows})
                print(cid,"Go = Rust D/R header relations:",json.dumps(header_rows),flush=True)
            else:
                item.update({"status":"pass","output":checked});print(cid,"Go = Rust D/R:",checked.strip(),flush=True)
    finally:
        (temp/"summary.json").write_text(json.dumps(report,indent=2)+"\n")

if __name__=="__main__":main()
