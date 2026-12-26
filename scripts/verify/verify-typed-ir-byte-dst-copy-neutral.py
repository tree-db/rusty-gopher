#!/usr/bin/env python3
"""Fresh source-first ordinary typed-IR byte destination/copy qualification."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys

PINS = {
    "go.mod.txt": ("5381628296ab08c52d7ca0f0c1cce9d0faf03562", 39),
    "main.go.txt": ("c86bd4175cfc785e0e301f55069eec8a31053a6e", 3060),
}
SCHEMA = "typed-ir-byte-dst-copy-ordinary-qualification/v1"

def require(ok, reason):
    if not ok:
        raise RuntimeError(reason)

def digest(raw):
    return {"bytes": len(raw), "sha256": hashlib.sha256(raw).hexdigest()}

def git_blob(raw):
    return hashlib.sha1(("blob %d\0" % len(raw)).encode() + raw).hexdigest()

def write(path, raw):
    path = Path(path)
    require(not path.exists(), "unexpected prior output: " + str(path))
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_bytes(raw)

def emit(path, value):
    write(path, (json.dumps(value, sort_keys=True, indent=2)+"\n").encode())

def capture(proof, name, argv, cwd, env, timeout=180):
    emit(proof/(name+".request.json"), {"argv": [str(x) for x in argv], "cwd": str(cwd), "environment": env})
    try:
        done = subprocess.run([str(x) for x in argv], cwd=cwd, env=env,
                              stdout=subprocess.PIPE, stderr=subprocess.PIPE, check=False, timeout=timeout)
        out, err, status = done.stdout, done.stderr, done.returncode
    except subprocess.TimeoutExpired as e:
        out, err, status = e.stdout or b"", e.stderr or b"", 124
    write(proof/(name+".stdout"), out)
    write(proof/(name+".stderr"), err)
    emit(proof/(name+".status.json"), {"exit": status, "stdout": digest(out), "stderr": digest(err)})
    return status, out, err

def enforce(result, name):
    code, out, err = result
    require(code == 0, name + " exit " + str(code) + " (raw evidence retained): " + err[-2000:].decode(errors="replace"))
    return out, err

def census(root):
    root = root.resolve(strict=True)
    rows = {}
    for p in sorted(root.rglob("*")):
        require(not p.is_symlink(), "unexpected symlink in current emitted/source tree: " + str(p))
        if p.is_dir():
            continue
        require(p.is_file(), "unexpected nonregular emitted/source path")
        rows[p.relative_to(root).as_posix()] = digest(p.read_bytes())
    return rows

def go_environment():
    env = dict(os.environ)
    # A fixed ordinary source environment, not a hidden append profile.
    env.update({"GOENV":"off", "GOWORK":"off", "GOFLAGS":"", "GOEXPERIMENT":"",
                "GOTOOLCHAIN":"local", "GOTELEMETRY":"off", "GOOS":"linux", "GOARCH":"amd64", "GOAMD64":"v1",
                "CGO_ENABLED":"0", "GOPROXY":"off", "GOSUMDB":"off", "LC_ALL":"C", "TZ":"UTC"})
    # Requests store only this explicit harmless subset, never runner tokens.
    return {k:env[k] for k in ("PATH","HOME","TMPDIR","GOENV","GOWORK","GOFLAGS","GOEXPERIMENT","GOTOOLCHAIN",
                               "GOTELEMETRY","GOOS","GOARCH","GOAMD64","CGO_ENABLED","GOPROXY","GOSUMDB","LC_ALL","TZ") if k in env}

def source_stage(repo, proof, work):
    require(not proof.exists() and not work.exists(), "source proof must be fresh")
    proof.mkdir(); work.mkdir()
    src = work/"source"; src.mkdir()
    for name, (git, size) in PINS.items():
        path = repo/"testdata"/"typed_ir"/"byte_dst_copy_neutral"/name
        require(path.is_file() and not path.is_symlink(), "actual regular pinned input")
        raw = path.read_bytes()
        require(len(raw)==size and git_blob(raw)==git, "different actual source fixture bytes: "+name)
        write(src/name[:-4], raw)
        write(proof/"original"/name[:-4], raw)
    source_before = census(src)
    emit(proof/"SOURCE-INPUTS.json", source_before)
    env=go_environment()
    go=Path(shutil.which("go", path=env["PATH"]) or "").resolve(strict=True)
    raw,_=enforce(capture(proof,"go-version",[go,"version"],repo,env),"Go version")
    require(raw==b"go version go1.26.3 linux/amd64\n","different actual pinned Go executable")
    raw,_=enforce(capture(proof,"go-profile",[go,"env","-json","GOVERSION","GOOS","GOARCH","GOAMD64","GOFLAGS","GOEXPERIMENT","CGO_ENABLED"],repo,env),"Go profile")
    profile=json.loads(raw)
    require(profile=={"GOVERSION":"go1.26.3","GOOS":"linux","GOARCH":"amd64","GOAMD64":"v1","GOFLAGS":"","GOEXPERIMENT":"","CGO_ENABLED":"0"},"different actual Go profile")
    compiler=work/"go2rust"
    enforce(capture(proof,"compiler-build",[go,"build","-trimpath","-buildvcs=false","-o",compiler,"."],repo,env,timeout=300),"current compiler build")
    compiler_pin=digest(compiler.read_bytes())
    emit(proof/"COMPILER.json",compiler_pin)
    enforce(capture(proof,"compiler-build-info",[go,"version","-m",compiler],repo,env),"compiler build info")
    out=proof/"emitted"
    diagnostics=proof/"SOURCE-DIAGNOSTICS.json"
    code,_,err=capture(proof,"translate",[compiler,"translate","--source",src,"--package",".","--backend","typed-ir","--tests","omit","--postprocess","none","--diagnostics",diagnostics,"--diagnostic-scope","reachable","--out",out],repo,env,timeout=300)
    require(census(src)==source_before,"actual immutable source input changed")
    if code != 0:
        emit(proof/"STOP.json",{"schema":SCHEMA,"status":"SOURCE_REFUSED","stage":"actual_checked_ordinary_typed_ir_source","exit":code,
                                  "compiler":compiler_pin,"source":source_before,"emitted_output_exists":out.exists(),
                                  "native_started":False,"rust_started":False,"stderr":digest(err)})
        raise RuntimeError("actual source refused; no native/Rust work: "+err[-2000:].decode(errors="replace"))
    require(out.is_dir() and (out/"Cargo.toml").is_file() and (out/"Cargo.lock").is_file()
            and (out/"src"/"main.rs").is_file() and (out/"go2rust-manifest.json").is_file(),"genuine ordinary generated crate missing")
    manifest=json.loads((out/"go2rust-manifest.json").read_bytes())
    require(manifest.get("backend")=="typed-ir","different actual typed-IR backend receipt")
    emitted=census(out)
    require(any(n.endswith(".rs") for n in emitted),"actual generated Rust missing")
    emit(proof/"EMITTED-CENSUS.json",emitted)
    emit(proof/"SOURCE-RESULT.json",{"schema":SCHEMA,"status":"ACTUAL_ORDINARY_SOURCE_EMITTED","compiler":compiler_pin,"source":source_before,
                                        "emitted":emitted,"native_started":False,"rust_started":False,"authored_ordinary_byte_slice_scope":True,
                                        "storage_claim":False,"default_append_allocator_claim":False})

def runtime_stage(repo, proof, work):
    require((proof/"SOURCE-RESULT.json").is_file() and not (proof/"STOP.json").exists(),"actual source emission is mandatory")
    result=json.loads((proof/"SOURCE-RESULT.json").read_bytes())
    require(result.get("schema")==SCHEMA and result.get("status")=="ACTUAL_ORDINARY_SOURCE_EMITTED","different actual source result")
    src=work/"source"; out=proof/"emitted"
    source_before=result["source"]; emitted=result["emitted"]
    require(census(src)==source_before and census(out)==emitted,"different actual source or emitted bytes")
    rustup=Path(shutil.which("rustup") or "").resolve(strict=True)
    env={"PATH":"/usr/bin:/bin","HOME":os.environ["HOME"],"LC_ALL":"C","TZ":"UTC","RUSTUP_TOOLCHAIN":"1.93.1"}
    raw,_=enforce(capture(proof,"rustc-path",[rustup,"which","--toolchain","1.93.1","rustc"],work,env),"rustc path")
    rustc=Path(raw.decode().strip()).resolve(strict=True)
    raw,_=enforce(capture(proof,"cargo-path",[rustup,"which","--toolchain","1.93.1","cargo"],work,env),"cargo path")
    cargo=Path(raw.decode().strip()).resolve(strict=True)
    require(cargo.parent==rustc.parent,"different actual Rust toolchain")
    build_home=work/"rust-home"; build_home.mkdir()
    cargo_home=work/"cargo-home"; cargo_home.mkdir()
    tmp=work/"rust-tmp"; tmp.mkdir()
    target=work/"target"
    # The hosted /usr/bin and its /bin alias may contain Go. Supply
    # only the actual C linker driver and binutils needed for a stock
    # dependency-free Rust executable; keep all general system paths out.
    native_tools=work/"rust-native-tools"; native_tools.mkdir()
    native_tool_receipt={}
    for name in ("cc","as","ld"):
        original=Path("/usr/bin")/name
        tool=original.resolve(strict=True)
        require(tool.is_file() and os.access(tool,os.X_OK),"required actual native linker tool unavailable")
        (native_tools/name).symlink_to(tool)
        native_tool_receipt[name]={"path":str(tool),"sha256":digest(tool.read_bytes())}
    emit(proof/"rust-native-tools.json",native_tool_receipt)
    build_env={"PATH":str(rustc.parent)+":"+str(native_tools),"HOME":str(build_home),"CARGO_HOME":str(cargo_home),"RUSTC":str(rustc),
               "CARGO_TARGET_DIR":str(target),"CARGO_NET_OFFLINE":"true","TMPDIR":str(tmp),"LC_ALL":"C","TZ":"UTC"}
    require(shutil.which("go",path=build_env["PATH"]) is None,"Go present in Rust build PATH")
    raw,_=enforce(capture(proof,"rust-version",[rustc,"--version"],work,build_env),"Rust version")
    require(raw.startswith(b"rustc 1.93.1 "),"different actual Rust compiler")
    raw,_=enforce(capture(proof,"cargo-metadata",[cargo,"metadata","--offline","--locked","--format-version","1","--manifest-path",out/"Cargo.toml"],work,build_env),"Cargo metadata")
    meta=json.loads(raw)
    packages=meta["packages"]
    require(len(packages)==1 and packages[0]["name"]=="go2rust-output","unexpected dependency or crate target")
    targets=packages[0]["targets"]
    require(len(targets)==1 and targets[0]["kind"]==["bin"] and targets[0]["name"]=="go2rust-output"
            and Path(targets[0]["src_path"]).resolve()==(out/"src"/"main.rs").resolve(),"different actual single emitted binary")
    bins={}
    for mode in ("debug","release"):
        flags=["--release"] if mode=="release" else []
        enforce(capture(proof,mode+"-build",[cargo,"build","--offline","--locked","--bin","go2rust-output","--manifest-path",out/"Cargo.toml",*flags],work,build_env,timeout=300),mode+" fresh Rust build")
        elf=target/mode/"go2rust-output"; dep=target/mode/"go2rust-output.d"
        raw=elf.read_bytes(); require(raw.startswith(b"\x7fELF") and dep.is_file(),"actual Rust ELF and dep-info mandatory")
        write(proof/(mode+"-executable.bin"),raw)
        depraw=dep.read_bytes(); write(proof/(mode+".d"),depraw)
        prefix=str(elf)+": "
        matching=[line for line in depraw.decode().splitlines() if line.startswith(prefix)]
        require(len(matching)==1,"actual unique executable dep-info rule")
        linked={}
        for name in matching[0][len(prefix):].split():
            path=Path(name).resolve(strict=True)
            require(out.resolve() in path.parents,"unexpected linked source outside ordinary generated crate")
            rel=path.relative_to(out.resolve()).as_posix()
            require(rel in emitted and digest(path.read_bytes())==emitted[rel] and rel not in linked,"different actual linked generated file")
            linked[rel]=emitted[rel]
        require("src/main.rs" in linked,"actual emitted main is linked")
        emit(proof/(mode+"-linked.json"),linked)
        detached=work/(mode+"-detached"); detached.mkdir()
        exe=detached/"observer"; write(exe,raw); exe.chmod(0o500)
        bins[mode]=exe
    require(census(src)==source_before and census(out)==emitted,"actual immutable source or generated bytes changed")
    # Only now, after both genuine Rust builds, build and run the one new
    # authored Go fixture. No previously recorded native program is run.
    go_env=go_environment()
    go=Path(shutil.which("go",path=go_env["PATH"]) or "").resolve(strict=True)
    native=work/"native"
    enforce(capture(proof,"native-build",[go,"build","-trimpath","-buildvcs=false","-o",native,"."],src,go_env),"one fresh native build")
    write(proof/"native-executable.bin",native.read_bytes())
    run_home=work/"run-home"; run_home.mkdir()
    run_tmp=work/"run-tmp"; run_tmp.mkdir()
    empty=work/"empty-path"; empty.mkdir()
    run_env={"PATH":str(empty),"HOME":str(run_home),"TMPDIR":str(run_tmp),"LC_ALL":"C","TZ":"UTC"}
    native_out,native_err=enforce(capture(proof,"native-run",[native],work,run_env,timeout=30),"one fresh native observation")
    require(native_out==b"" and len(native_err.split(b"\n"))==49 and native_err.endswith(b"\n"),"actual sixteen complete binary-safe ordinary observation triples")
    for mode,exe in bins.items():
        actual_out,actual_err=enforce(capture(proof,mode+"-run",[exe],exe.parent,run_env,timeout=30),mode+" detached Go-free observation")
        require(actual_out==native_out and actual_err==native_err,"actual "+mode+" differs from one new native ordinary baseline")
    # Independent source-level semantic checks, including exact caller
    # backing aliases and binary clear/copy bytes. Native output remains
    # the actual parity oracle, not this separately specified check.
    expected=[
      ("nil true 0 0 false true false false -1 -1 -1","after -1 -1 -1",[]),
      ("value-empty false 0 0 false true false false -1 -1 -1","after -1 -1 -1",[]),
      ("reuse-empty false 0 0 true true false false -1 -1 -1","after -1 -1 -1",[]),
      ("copy-empty false 0 0 false true false false -1 -1 -1","after -1 -1 -1",[]),
      ("alias false 3 3 false true false false 1 1 -1","after 99 99 -1",[99,2,3]),
      ("copy false 3 3 false true false false 4 4 -1","after 99 4 -1",[99,5,6]),
      ("reuse-cap false 3 5 true true false false 7 7 7","after 99 7 99",[99,8,9]),
      ("small-alias false 4 4 false true false false 1 1 18","after 99 99 18",[99,2,3,4]),
      ("small-copy false 4 4 false true false false 4 4 19","after 99 4 19",[99,3,2,1]),
      ("overlap false 3 5 true true false false 12 13 12","after 99 13 99",[99,13,14]),
      ("packed-new false 16 16 false true false false 21 209 -1","after 99 209 -1",[99,22,23]+[0]*11+[31,32]),
      ("packed-reuse false 16 20 true true false false 21 209 21","after 99 209 99",[99,22,23]+[0]*11+[31,32]),
      ("packed-corrupt true 0 0 false false true false -1 209 -1","after -1 209 -1",[]),
      ("template true 0 0 false false false true -1 84 -1","after -1 84 -1",[]),
      ("packed-disabled false 13 13 false true false false 209 209 -1","after 99 99 -1",[99,160,0,0,3,0,2,0,21,22,23,31,32]),
      ("packed-bounds true 0 0 false false true false -1 209 -1","after -1 209 -1",[]),
    ]
    exact=b"".join(row.encode()+b"\n"+after.encode()+b"\nraw "+bytes(payload)+b"\n" for row,after,payload in expected)
    require(native_err==exact,"actual source semantic control differs (dst reuse/copy/alias/clear/error)")
    require(census(src)==source_before and census(out)==emitted,"actual immutable source and emitted crate changed")
    emit(proof/"RESULT.json",{"schema":SCHEMA,"status":"PASS_ACTUAL_ORDINARY_BYTE_DST_COPY","source":source_before,
                              "emitted":emitted,"raw_stdout":digest(native_out),"raw_stderr":digest(native_err),"observations":len(expected),
                              "fresh_native_runs":1,"fresh_rust_debug_release_runs":2,"default_append_allocator_claim":False,"storage_claim":False})

def main():
    parser=argparse.ArgumentParser()
    parser.add_argument("stage",choices=("source","runtime"))
    parser.add_argument("--repository",type=Path,required=True)
    parser.add_argument("--proof",type=Path,required=True)
    parser.add_argument("--work",type=Path,required=True)
    a=parser.parse_args()
    repo=a.repository.resolve(strict=True); proof=a.proof.absolute(); work=a.work.absolute()
    require(repo not in proof.parents and repo not in work.parents and proof!=work and proof not in work.parents and work not in proof.parents,
            "distinct out-of-repository fresh work and proof roots")
    if a.stage=="source":source_stage(repo,proof,work)
    else:runtime_stage(repo,proof,work)
if __name__=="__main__":
    main()
