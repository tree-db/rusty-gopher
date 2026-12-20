#!/usr/bin/env python3
"""Causal replay of the unchanged Go by Example Goroutines command."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile

PIN = "0383d41ee84bd75e07cd5603944af1613477f421"
CASES = {
    "goroutines": ("2b9e26c1e48258a45c45e6002591d674796d23e0",
                   "5340052f4894c443597e177c515a104988b95d57a0ce1ac17475e8a6cad858d4"),
}
def digest(data):
    return hashlib.sha256(data).hexdigest()

def causal(data):
    # main prints all three original direct lines before either go statement.
    lines=data.splitlines(keepends=True)
    direct=[f"direct : {i}\n".encode() for i in range(3)]
    worker=[f"goroutine : {i}\n".encode() for i in range(3)]
    launch=b"going\n"
    done=b"done\n"
    rest=lines[3:]
    assert lines[:3]==direct, lines
    assert all(x in worker+[launch,done] for x in rest), lines
    assert rest.count(done)==1 and rest.count(launch)<=1, lines
    worker_trace=[x for x in rest if x in worker]
    assert worker_trace==worker[:len(worker_trace)], lines
    # Sleep isn't a join. A background print may be absent or after done.
    # Each profile must still observe at least one full execution below.
    return len(worker_trace)==3 and launch in rest

def check_oracle():
    prefix=b"direct : 0\ndirect : 1\ndirect : 2\n"
    assert causal(prefix+b"going\ngoroutine : 0\ngoroutine : 1\ndone\ngoroutine : 2\n")
    assert not causal(prefix+b"goroutine : 0\ndone\n")
    for edited in (prefix+b"goroutine : 1\ndone\n",prefix+b"going\ngoing\ndone\n",
                   prefix+b"going\ndone\ndone\n",b"going\n"+prefix+b"done\n"):
        try:
            causal(edited)
        except AssertionError:
            continue
        raise AssertionError("invalid causal payload accepted")

def run(args, env=None, cwd=None):
    p = subprocess.run(args, env=env, cwd=cwd, capture_output=True, timeout=90)
    assert p.returncode == 0, (args, p.returncode, p.stdout, p.stderr)
    return p

def run_case(name, pin, compiler, work, tools, env, clean, postprocess, repeat):
    rel = f"examples/{name}/{name}.go"
    original = pin / rel
    blob, expected_hash = CASES[name]
    assert run(["git", "-C", pin, "rev-parse", f"{PIN}:{rel}"]).stdout.decode().strip() == blob
    assert digest(original.read_bytes()) == expected_hash
    scratch = work / name
    src = scratch / "source"
    src.mkdir(parents=True)
    (src / "go.mod").write_text("module example.invalid/gbegoroutines\ngo 1.26\n")
    (src / (name + ".go")).write_bytes(original.read_bytes())
    native = scratch / "native"
    out = scratch / "rust"
    run([tools["go"], "build", "-p", "1", "-buildvcs=false", "-trimpath", "-o", native, "."], env, src)
    run([compiler, "translate", "--source", src, "--package", ".", "--postprocess", postprocess, "--out", out], env)
    manifest = json.loads((out / "go2rust-manifest.json").read_text())
    rows = [r for r in manifest["files"] if r["go"] == name + ".go"]
    assert len(rows) == 1 and rows[0]["sha256"] == expected_hash and rows[0]["role"] == "production"
    assert (out / rows[0]["rust"]).is_file()
    assert (src / (name + ".go")).read_bytes() == original.read_bytes()
    shutil.rmtree(src)
    def sample(binary):
        outputs = []
        for _ in range(repeat):
            p = run([binary], clean, scratch)
            assert p.stderr == b"", p.stderr
            outputs.append(p.stdout)
        full = [causal(x) for x in outputs]
        assert any(full), "no trace exercised both real background bodies"
        return {"raw": [x.decode("ascii") for x in outputs], "complete_workers": full}
    results = {"go": sample(native)}
    native.unlink()
    for profile in ["debug", "release"]:
        release = ["--release"] if profile == "release" else []
        run([tools["cargo"], "build", "--offline", "--locked", *release], clean, out)
        results["rust_" + profile] = sample(out / "target" / profile / "go2rust-output")
    assert digest(original.read_bytes()) == expected_hash
    return {"upstream_blob": blob, "source_sha256": expected_hash, "matched_runs_per_profile": repeat,
            "profiles": results, "generated_path": rows[0]["rust"],
            "comparison": "causal output; at least one complete-worker trace per profile"}

def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("compiler", type=Path)
    p.add_argument("checkout", type=Path)
    p.add_argument("receipt", type=Path)
    p.add_argument("--postprocess", choices=["none", "check"], default="check")
    p.add_argument("--repeat", type=int, default=5)
    p.add_argument("--case", action="append", choices=list(CASES))
    a = p.parse_args()
    assert a.repeat > 0
    check_oracle()
    tools = {k: Path(shutil.which(k)).resolve() for k in ("go", "cc", "ld", "as")}
    # rustup proxies can be symlinks or hard links and cannot run under
    # the fresh HOME used below. Ask the active compiler for its real bin.
    rust_bin = Path(run(["rustc", "--print", "sysroot"]).stdout.decode().strip()) / "bin"
    for tool in ("cargo", "rustc"):
        tools[tool] = (rust_bin / tool).resolve(strict=True)
        assert tools[tool].is_file() and os.access(tools[tool], os.X_OK), tools[tool]
    env = dict(os.environ, GOENV="off", GOWORK="off", GOTOOLCHAIN="local", GOCOMPILEDEBUG="", GOFLAGS="",
               GOPROXY="off", GOSUMDB="off", GOOS="linux", GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0",
               GOEXPERIMENT="", GOMAXPROCS="1")
    assert "go1.26.3 linux/amd64" in run([tools["go"], "version"], env).stdout.decode()
    assert run([tools["rustc"], "--version"], env).stdout.split()[1] == b"1.93.1"
    assert run([tools["cargo"], "--version"], env).stdout.split()[1] == b"1.93.1"
    assert run(["git", "-C", a.checkout, "rev-parse", "HEAD"]).stdout.decode().strip() == PIN
    with tempfile.TemporaryDirectory(prefix="rg-gbe-goroutines-") as stage:
        work = Path(stage)
        for d in ("tools","home","tmp","cargo"): (work / d).mkdir()
        for tool in ("cargo","rustc","cc","ld","as"): (work / "tools" / tool).symlink_to(tools[tool])
        clean = {"PATH": str(work / "tools"), "HOME": str(work / "home"), "TMPDIR": str(work / "tmp"),
                 "CARGO_HOME": str(work / "cargo"), "CARGO_NET_OFFLINE": "true",
                 "CARGO_BUILD_JOBS": "1", "CARGO_INCREMENTAL": "0", "LC_ALL": "C"}
        assert shutil.which("go", path=clean["PATH"]) is None
        cases = {name: run_case(name,a.checkout.resolve(),a.compiler.resolve(),work,tools,env,clean,a.postprocess,a.repeat)
                 for name in (a.case or CASES)}
        a.receipt.write_text(json.dumps({"schema":"rg-gbe-goroutines-v1","upstream_commit":PIN,
                                         "compiler_sha256":digest(a.compiler.read_bytes()),
                                         "postprocess":a.postprocess,"cases":cases}, indent=2) + "\n")
        print("PASS:", ", ".join(cases))

if __name__ == "__main__":
    main()
