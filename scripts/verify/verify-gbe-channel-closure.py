#!/usr/bin/env python3
"""Verify unchanged Go by Example channel closure and inactive select behavior."""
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
    "non-blocking-channel-operations": ("2429da187ad280483e4875fe138e84ad358df514",
                                       "6a00893632b9026bc6c2540f89fd6f09f723e2350912cebf6a7837c15feb40f4"),
    "closing-channels": ("9abc84373f8b950363269ffd9051a13ede8ff844",
                         "b2ddb4aa5bce6a532fc9bc29e67800e1a31f8da7fb7131f4ee8bde7eecfbe15c"),
    "range-over-channels": ("356c1289c85440255c6af3d98a0318ddb0af4b10",
                            "28b0c821c5abab03d502954325bec2ba75af27474973be9dcf5bcb9210c2fd24"),
}
def digest(data):
    return hashlib.sha256(data).hexdigest()

def canonical(name, data):
    if name == "non-blocking-channel-operations":
        assert data == b"no message received\nno message sent\nno activity\n", data
        return data
    if name == "range-over-channels":
        assert data == b"one\ntwo\n",data
        return data
    # Channel sends are before their matching sends' print statement and
    # receives, so neither print is required to precede the other.
    sent = [f"sent job {i}\n".encode() for i in (1,2,3)] + [b"sent all jobs\n"]
    received = [f"received job {i}\n".encode() for i in (1,2,3)] + [b"received all jobs\n"]
    footer = b"received more jobs: false\n"
    lines=data.splitlines(keepends=True)
    assert len(lines)==9 and lines[-1]==footer, lines
    assert [line for line in lines if line in sent]==sent, lines
    assert [line for line in lines if line in received]==received, lines
    # Printing "sent job i" precedes sending job i+1, and the third
    # sender print precedes close. The corresponding receive prints follow.
    assert all(lines.index(before) < lines.index(after)
               for before, after in zip(sent[:3], received[1:])), lines
    return b"".join(sent+received+[footer])

def check_closing_causal_oracle():
    s = [f"sent job {i}\n".encode() for i in (1,2,3)] + [b"sent all jobs\n"]
    r = [f"received job {i}\n".encode() for i in (1,2,3)] + [b"received all jobs\n"]
    valid = [r[0],s[0],r[1],s[1],r[2],s[2],r[3],s[3],b"received more jobs: false\n"]
    # Each receiver may print before the sender of that very job.
    assert canonical("closing-channels", b"".join(valid)) == b"".join(s+r+valid[-1:])
    for k in (1,3,5):
        # Move receive(i+1) (or receive-closed) before the preceding sender
        # print, preserving the exact order within both independent lanes.
        mutant = valid.copy()
        mutant[k], mutant[k+1] = mutant[k+1], mutant[k]
        try:
            canonical("closing-channels", b"".join(mutant))
        except AssertionError:
            continue
        raise AssertionError("accepted impossible Closing Channels cross-edge")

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
    (src / "go.mod").write_text("module example.invalid/gbechannelclosure\ngo 1.26\n")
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
            "comparison": "causal sender/receiver chains with final join" if name == "closing-channels" else "exact"}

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
    check_closing_causal_oracle()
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
    with tempfile.TemporaryDirectory(prefix="rg-gbe-channel-closure-") as stage:
        work = Path(stage)
        for d in ("tools","home","tmp","cargo"): (work / d).mkdir()
        for tool in ("cargo","rustc","cc","ld","as"): (work / "tools" / tool).symlink_to(tools[tool])
        clean = {"PATH": str(work / "tools"), "HOME": str(work / "home"), "TMPDIR": str(work / "tmp"),
                 "CARGO_HOME": str(work / "cargo"), "CARGO_NET_OFFLINE": "true",
                 "CARGO_BUILD_JOBS": "1", "CARGO_INCREMENTAL": "0", "LC_ALL": "C"}
        assert shutil.which("go", path=clean["PATH"]) is None
        cases = {name: run_case(name,a.checkout.resolve(),a.compiler.resolve(),work,tools,env,clean,a.postprocess,a.repeat)
                 for name in (a.case or CASES)}
        a.receipt.write_text(json.dumps({"schema":"rg-gbe-channel-closure-v1","upstream_commit":PIN,
                                         "compiler_sha256":digest(a.compiler.read_bytes()),
                                         "postprocess":a.postprocess,"cases":cases}, indent=2) + "\n")
        print("PASS:", ", ".join(cases))

if __name__ == "__main__":
    main()
