#!/usr/bin/env python3
"""Verify the unchanged Go by Example Pointers lesson, excluding only address identity."""
import argparse
import hashlib
import json
import os
import re
from pathlib import Path
import shutil
import subprocess
import tempfile

PIN = "0383d41ee84bd75e07cd5603944af1613477f421"
CASES = {
    "pointers": ("82f22e636367a166a45155c7629de04d74f32b77",
                 "6eb2e7177ce71a30a22246e4b63389a9d146414b7ea6d3f64ec8d61328417cfa"),
}
def digest(data):
    return hashlib.sha256(data).hexdigest()

def canonical(name, data):
    assert name == "pointers"
    rows = data.splitlines(keepends=True)
    assert len(rows) == 6, rows
    assert rows[:3] == [b"initial: 1\n", b"zeroval: 1\n", b"zeroptr: 0\n"], rows
    pointer = re.fullmatch(rb"pointer: 0x([1-9a-f][0-9a-f]{0,15})\n", rows[3])
    assert pointer is not None, rows
    assert rows[4:] == [b"value at *p: 42\n", b"value at *p: 0\n"], rows
    return b"".join(rows[:3] + [b"pointer: <nonzero native address>\n"] + rows[4:])

def check_pointer_oracle():
    sample=b"initial: 1\nzeroval: 1\nzeroptr: 0\npointer: 0x1234\nvalue at *p: 42\nvalue at *p: 0\n"
    assert canonical("pointers", sample) == canonical("pointers", sample.replace(b"1234", b"abcd"))
    for before,after in ((b"0x1234",b"0x0"),(b"0x1234",b"0Xgarbage"),
                         (b"zeroval: 1",b"zeroval: 0"),(b"zeroptr: 0",b"zeroptr: 1"),
                         (b"42\n",b"0\n")):
        try:
            canonical("pointers", sample.replace(before,after))
        except AssertionError:
            continue
        raise AssertionError("accepted an invalid pointer or value trace")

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
    (src / "go.mod").write_text("module example.invalid/gbepointers\ngo 1.26\n")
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
        return {"raw": [x.decode("ascii") for x in outputs],
                "semantic_sha256": [digest(canonical(name, x)) for x in outputs]}
    results = {"go": sample(native)}
    native.unlink()
    for profile in ["debug", "release"]:
        release = ["--release"] if profile == "release" else []
        run([tools["cargo"], "build", "--offline", "--locked", *release], clean, out)
        results["rust_" + profile] = sample(out / "target" / profile / "go2rust-output")
    comparisons = {d for val in results.values() for d in val["semantic_sha256"]}
    assert len(comparisons) == 1, comparisons
    assert digest(original.read_bytes()) == expected_hash
    return {"upstream_blob": blob, "source_sha256": expected_hash, "matched_runs_per_profile": repeat,
            "profiles": results, "generated_path": rows[0]["rust"],
            "comparison": "exact except validated nonzero process-specific pointer address"}

def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("compiler", type=Path)
    p.add_argument("checkout", type=Path)
    p.add_argument("receipt", type=Path)
    p.add_argument("--postprocess", choices=["none", "check"], default="check")
    p.add_argument("--repeat", type=int, default=12)
    p.add_argument("--case", action="append", choices=list(CASES))
    a = p.parse_args()
    assert a.repeat > 0
    check_pointer_oracle()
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
    with tempfile.TemporaryDirectory(prefix="rg-gbe-pointers-") as stage:
        work = Path(stage)
        for d in ("tools","home","tmp","cargo"): (work / d).mkdir()
        for tool in ("cargo","rustc","cc","ld","as"): (work / "tools" / tool).symlink_to(tools[tool])
        clean = {"PATH": str(work / "tools"), "HOME": str(work / "home"), "TMPDIR": str(work / "tmp"),
                 "CARGO_HOME": str(work / "cargo"), "CARGO_NET_OFFLINE": "true",
                 "CARGO_BUILD_JOBS": "1", "CARGO_INCREMENTAL": "0", "LC_ALL": "C"}
        assert shutil.which("go", path=clean["PATH"]) is None
        cases = {name: run_case(name,a.checkout.resolve(),a.compiler.resolve(),work,tools,env,clean,a.postprocess,a.repeat)
                 for name in (a.case or CASES)}
        a.receipt.write_text(json.dumps({"schema":"rg-gbe-pointers-v1","upstream_commit":PIN,
                                         "compiler_sha256":digest(a.compiler.read_bytes()),
                                         "postprocess":a.postprocess,"cases":cases}, indent=2) + "\n")
        print("PASS:", ", ".join(cases))

if __name__ == "__main__":
    main()
