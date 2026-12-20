#!/usr/bin/env python3
"""Replay four unchanged Go by Example ambient process and synchronization commands."""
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
    "environment-variables": ("f1d3dc1639120f2e68a8c3f095ebf3d4c09f3eed",
                              "1c8d6019811e77ed15c09a95913e3e60361382c6a8255af2c7a7c4ce3c522f21"),
    "command-line-subcommands": ("e2d41edc6ada1263f05342f9b3449f60c61ee516",
                                 "31712b78e12412b679bc86e038fa3356e74494c70a0455e5a6ee1137471cc6d8"),
    "atomic-counters": ("be80aca62ec0f393e1a38779ae958a2813a859fe",
                        "77f8807f9aef698f9f459ba4d9da3db32ebc66be80ad264055ec28237310b600"),
    "mutexes": ("b6e5a14d4947cefe4cb438c7bdbbf0bdcc5e9780",
                "288acf44044d532f12ead0d173a521d7a67f272f9d4ce611c90dcdcafe0221f7"),
}

def digest(data):
    return hashlib.sha256(data).hexdigest()

def scenarios(name):
    if name == "environment-variables":
        return [("minimal", (), {}, 0, b"FOO: 1\nBAR: \n\nFOO\n"),
                ("populated", (), {"FOO":"overwritten","BAR":"a=b","UNRELATED":"kept"}, 0,
                 b"FOO: 1\nBAR: a=b\n\nBAR\nFOO\nUNRELATED\n")]
    if name == "command-line-subcommands":
        err = b"expected 'foo' or 'bar' subcommands\n"
        return [("missing", (), {}, 1, err), ("unknown", ("other",), {}, 1, err),
                ("foo-default",("foo",),{},0,b"subcommand 'foo'\n  enable: false\n  name: \n  tail: []\n"),
                ("foo-with-args",("foo","-enable","-name","a=b","tail1","tail2"),{},0,
                 b"subcommand 'foo'\n  enable: true\n  name: a=b\n  tail: [tail1 tail2]\n"),
                ("bar",("bar","-level=-7","tail"),{},0,b"subcommand 'bar'\n  level: -7\n  tail: [tail]\n")]
    if name == "atomic-counters":
        return [("joined", (), {}, 0,b"ops: 50000\n")]
    return [("joined", (), {}, 0,b"map[a:20000 b:10000]\n")]

def canonical(name, data):
    if name != "environment-variables":
        return data
    a = data.splitlines(keepends=True)
    return b"".join(a[:3] + sorted(a[3:]))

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
    (src / "go.mod").write_text("module example.invalid/gbepractical\ngo 1.26\n")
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
        outputs = {}
        for case, args, supplied_env, status, expected in scenarios(name):
            records = []
            for _ in range(repeat):
                p = subprocess.run([binary,*args], cwd=scratch, env=supplied_env,
                                   capture_output=True, timeout=15)
                assert p.returncode == status and p.stderr == b"", (name, case, p.returncode, p.stderr)
                assert canonical(name,p.stdout) == expected, (name, case, p.stdout, expected)
                records.append({"status":p.returncode,"stdout_hex":p.stdout.hex(),"stderr_hex":p.stderr.hex()})
            outputs[case] = {"args":args,"env":supplied_env,"rows":records}
        return outputs
    results = {"go": sample(native)}
    native.unlink()
    for profile in ["debug", "release"]:
        release = ["--release"] if profile == "release" else []
        run([tools["cargo"], "build", "--offline", "--locked", *release], clean, out)
        results["rust_" + profile] = sample(out / "target" / profile / "go2rust-output")
    assert digest(original.read_bytes()) == expected_hash
    return {"upstream_blob":blob,"source_sha256":expected_hash,"runs_per_scenario_per_profile":repeat,
            "profiles":results,"generated_path":rows[0]["rust"],
            "comparison":"exact output except environment key ordering" if name=="environment-variables"
                         else "exact split output and exit"}

def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("compiler", type=Path)
    p.add_argument("checkout", type=Path)
    p.add_argument("receipt", type=Path)
    p.add_argument("--postprocess", choices=["none", "check"], default="check")
    p.add_argument("--repeat", type=int, default=8)
    p.add_argument("--case", action="append", choices=list(CASES))
    a = p.parse_args()
    assert a.repeat > 0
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
    with tempfile.TemporaryDirectory(prefix="rg-gbe-practical-") as stage:
        work = Path(stage)
        for d in ("tools","home","tmp","cargo"): (work / d).mkdir()
        for tool in ("cargo","rustc","cc","ld","as"): (work / "tools" / tool).symlink_to(tools[tool])
        clean = {"PATH": str(work / "tools"), "HOME": str(work / "home"), "TMPDIR": str(work / "tmp"),
                 "CARGO_HOME": str(work / "cargo"), "CARGO_NET_OFFLINE": "true",
                 "CARGO_BUILD_JOBS": "1", "CARGO_INCREMENTAL": "0", "LC_ALL": "C"}
        assert shutil.which("go", path=clean["PATH"]) is None
        cases = {name: run_case(name,a.checkout.resolve(),a.compiler.resolve(),work,tools,env,clean,a.postprocess,a.repeat)
                 for name in (a.case or CASES)}
        a.receipt.write_text(json.dumps({"schema":"rg-gbe-practical-v1","upstream_commit":PIN,
                                         "compiler_sha256":digest(a.compiler.read_bytes()),
                                         "postprocess":a.postprocess,"cases":cases}, indent=2) + "\n")
        print("PASS:", ", ".join(cases))

if __name__ == "__main__":
    main()
