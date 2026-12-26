"""Focused Go → typed IR → Go-free Rust parity; no previous workload input or execution."""
import hashlib,json,os,pathlib,shutil,subprocess,sys,time
from pathlib import Path

def invoke(args, cwd, env, timeout=120):
    t=time.monotonic_ns()
    p=subprocess.run(list(map(str,args)),cwd=cwd,env=env,capture_output=True,timeout=timeout)
    return p,round((time.monotonic_ns()-t)/1e6,3)

def main(manifest=None,expected_case_count=9,required_markers=()):
    compiler,go,cargo,rustc=(Path(a).resolve(strict=True) for a in sys.argv[1:5])
    temp=Path(sys.argv[5]);temp.mkdir()
    if manifest is None:manifest=Path(__file__).with_name("manifest.json")
    cases=json.loads(manifest.read_text())["cases"]
    if len(cases)!=expected_case_count or len({x["id"] for x in cases})!=expected_case_count:raise ValueError("unexpected case inventory")
    if len(sys.argv)>6:
        selected=set(sys.argv[6:]);cases=[x for x in cases if x["id"] in selected]
        if len(cases)!=len(selected):raise ValueError("unknown fresh case")
    controls=temp/"link-tools";controls.mkdir()
    for name in ("cc","gcc","ld","as","ar","strip","ranlib","nm","objcopy","sh"):
        target=shutil.which(name,path="/usr/bin:/bin")
        if target:(controls/name).symlink_to(Path(target).resolve())
    assert (controls/"cc").exists() and (controls/"ld").exists() and not shutil.which("go",path=str(controls))
    compile_env=dict(os.environ);compile_env.update({"GOPROXY":"off","GOSUMDB":"off","GOWORK":"off","GOTOOLCHAIN":"local"})
    report={"compiler_sha256":hashlib.sha256(compiler.read_bytes()).hexdigest(),"cases":[]}
    for case in cases:
        cid=case["id"];root=temp/cid;src=root/"source";src.mkdir(parents=True)
        body=case["source"].encode();(src/"main.go").write_bytes(body)
        (src/"go.mod").write_text(f"module example.invalid/finite-dynamic/{cid}\n\ngo 1.26.3\n")
        home=root/"blank";home.mkdir();chome=root/"cargo-home";chome.mkdir()
        runenv={"HOME":str(home),"PATH":"","LC_ALL":"C","TZ":"UTC"}
        native=root/"native"
        p,ng=invoke([go,"build","-p=2","-trimpath","-o",native,"."],src,compile_env)
        assert p.returncode==0,(cid,p.stderr.decode(errors="replace"))
        oracle,nr=invoke([native],home,runenv,12)
        assert oracle.returncode==0,cid
        dest=root/"generated";diag=root/"diagnostics.json"
        tr,translation_ms=invoke([compiler,"translate","--backend","typed-ir","--source",src,"--package",".","--out",dest,"--tests","omit","--postprocess","none","--diagnostics",diag,"--diagnostic-scope","reachable"],src,compile_env)
        item={"id":cid,"source_sha256":hashlib.sha256(body).hexdigest(),"go_build_ms":ng,"go_run_ms":nr,"translation_ms":translation_ms,"translate_exit":tr.returncode,"native_exit":oracle.returncode,"profiles":{}}
        report["cases"].append(item)
        if case.get("refuse"):
            assert tr.returncode==2 and not dest.exists() and diag.is_file(),(cid,tr.returncode,tr.stderr.decode(errors="replace"))
            assert "typed-ir" in diag.read_text(),cid
            item["status"]="refused";print(cid,"refused",flush=True);continue
        assert tr.returncode==0 and dest.is_dir(),(cid,tr.stderr.decode(errors="replace"))
        checked=oracle.stderr.decode("ascii")
        assert not oracle.stdout and checked==case["expected"],(cid,checked)
        mapping=json.loads((dest/"go2rust-manifest.json").read_bytes());ir=json.loads((dest/"go2rust-typed-ir.json").read_bytes());row,=mapping["files"]
        assert mapping["backend"]==ir["backend"]=="typed-ir" and ir["legacy_fallback"] is False
        assert row["go"]=="main.go" and row["sha256"]==item["source_sha256"] and row["role"]=="production" and row["rust"]=="src/go/main.rs"
        mapped=(dest/row["rust"]).read_bytes()
        assert all(m in mapped for m in (b".equal_concrete::<",b".tag()",b"std::thread::spawn(move ||")+tuple(required_markers)),cid
        import tomllib
        manifest=tomllib.loads((dest/"Cargo.toml").read_text())
        assert not any(manifest.get(k) for k in ("dependencies","build-dependencies","dev-dependencies","target","workspace"))
        assert not (dest/"build.rs").exists() and not (dest/".cargo").exists()
        cargoenv={"HOME":str(home),"PATH":str(controls),"CARGO_HOME":str(chome),"RUSTC":str(rustc),"CARGO_NET_OFFLINE":"true","CARGO_INCREMENTAL":"0","LC_ALL":"C"}
        for mode in ("debug","release"):
            build,dt=invoke([cargo,"build","--locked","--offline","--jobs","1","--message-format=json-render-diagnostics"]+(["--release"] if mode=="release" else []),dest,cargoenv)
            assert build.returncode==0,(cid,mode,build.stderr.decode(errors="replace"),build.stdout.decode(errors="replace")[-3000:])
            artifacts=[json.loads(l) for l in build.stdout.splitlines() if l]
            (a,)=[a for a in artifacts if a.get("reason")=="compiler-artifact" and a.get("executable") and a.get("target",{}).get("kind")==["bin"]]
            exe=Path(a["executable"])
            assert not a["fresh"] and exe.parent==dest/"target"/mode and a["manifest_path"]==str(dest/"Cargo.toml"),cid
            dep=exe.with_suffix(".d").read_bytes();assert b"go_shared_empty_interface.rs" in dep and row["rust"].encode() in dep
            ran,rt=invoke([exe],home,runenv,12)
            assert (ran.returncode,ran.stdout,ran.stderr)==(oracle.returncode,oracle.stdout,oracle.stderr),(cid,mode,ran.stderr)
            item["profiles"][mode]={"rust_build_ms":dt,"rust_run_ms":rt,"exit":ran.returncode}
        item.update({"status":"pass","output":checked});print(cid,"Go = Rust D/R:",checked.strip(),flush=True)
    (temp/"summary.json").write_text(json.dumps(report,indent=2)+"\n")

if __name__=="__main__":main()
