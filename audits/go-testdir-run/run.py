#!/usr/bin/env python3
"""Replay a fixed cohort of unchanged official Go testdir plain run cases."""
import argparse
import collections
import concurrent.futures
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import tempfile

def sha(b):
    return hashlib.sha256(b).hexdigest()

def canonical(data):
    # The pinned testdir checkExpectedOutput only normalizes CRLF in actual output.
    return data.replace(b"\r\n", b"\n")

def run(cmd, cwd, env, combine=False, timeout=90):
    cmd = [str(p) for p in cmd]
    return subprocess.run(cmd, cwd=cwd, env=env, stdout=subprocess.PIPE,
                          stderr=subprocess.STDOUT if combine else subprocess.PIPE,
                          timeout=timeout, check=False)

def checked(cmd, cwd, env, combine=False, timeout=90):
    p = run(cmd, cwd, env, combine, timeout)
    if p.returncode:
        raise RuntimeError(f"{cmd!r} -> {p.returncode}\n{p.stdout.decode(errors='replace')}\n"
                           + (p.stderr or b"").decode(errors="replace"))
    return p.stdout

def write_proc(d, label, p):
    (d / (label + ".stdout")).write_bytes(p.stdout)
    if p.stderr is not None:
        (d / (label + ".stderr")).write_bytes(p.stderr)
    (d / (label + ".status")).write_text(str(p.returncode) + "\n")

def verify_source(root, row):
    name = row["name"]
    if not re.fullmatch(r"[a-zA-Z0-9_]+\.go", name):
        raise SystemExit(f"not a top-level Go source: {name}")
    p = root / "test" / name
    q = p.with_suffix(".out")
    s = p.read_bytes()
    if not s.startswith(b"// run\n") or sha(s) != row["sha256"]:
        raise SystemExit(f"source pin or exact plain run directive mismatch: {name}")
    if re.search(rb"(?m)^//(?:go:build| \+build) ", s):
        raise SystemExit(f"build constraints unsupported by this cohort: {name}")
    b = q.read_bytes() if q.exists() else None
    if (sha(b) if b is not None else None) != row["output_sha256"]:
        raise SystemExit(f"output pin mismatch: {name}")
    return s, b or b""

def rust_binary(log):
    binaries = []
    for line in log:
        row = json.loads(line)
        if row.get("reason") == "compiler-artifact" and row.get("executable") and "bin" in row["target"]["kind"]:
            binaries.append(Path(row["executable"]))
    binary, = binaries
    return binary

def clean_refusal(proc, generated, name):
    """Only one complete CLI unsupported-language diagnostic is an audit refusal."""
    if proc.returncode != 2 or generated.exists() or generated.is_symlink() or proc.stdout:
        return None
    try:
        diagnostic = json.loads(proc.stderr)
    except (ValueError, TypeError):
        return None
    if (not isinstance(diagnostic, dict) or diagnostic.get("code") != "unsupported"
            or diagnostic.get("path") != name
            or not all(type(diagnostic.get(key)) is int and diagnostic[key] > 0
                       for key in ("line", "column"))
            or not isinstance(diagnostic.get("detail"), str) or not diagnostic["detail"].strip()):
        return None
    return diagnostic

def qualification_failed(results):
    return not results or any(row["status"] not in {"pass", "translator_refused"} for row in results)

def replay_case(row, source, reference, root, compiler, go, rustenv, out):
    name = row["name"]
    d = out / name.removesuffix(".go")
    d.mkdir()
    (d / "official.out").write_bytes(reference)
    result = {"name": name, "role": row["role"], "source_sha256": row["sha256"],
              "official_output_sha256": sha(reference), "official": "pass"}
    with tempfile.TemporaryDirectory(prefix="case-", dir=root) as temp:
        w = Path(temp)
        src = w / "source"
        src.mkdir()
        original = src / name
        original.write_bytes(source)
        (src / "go.mod").write_text("module example.invalid/official-go-run-case\n\ngo 1.26.3\n")
        g = w / "native-go"
        p = run(["go", "build", "-p", "1", "-trimpath", "-buildvcs=false", "-o", g, original], src, go)
        write_proc(d, "go-build", p)
        if p.returncode:
            return result | {"status": "native_go_build_failed"}
        p = run([g], src, go, combine=True, timeout=15)
        write_proc(d, "go-combined", p)
        if p.returncode or canonical(p.stdout) != reference:
            return result | {"status": "native_go_direct_oracle_mismatch"}
        gp = run([g], src, go, timeout=15)
        write_proc(d, "go-split", gp)
        if gp.returncode:
            return result | {"status": "native_go_split_execution_failed"}
        gen = w / "rust"
        p = run([compiler, "translate", "--source", src, "--package", ".", "--tests",
                 "omit", "--postprocess", "none", "--out", gen], src, go)
        write_proc(d, "translate", p)
        if p.returncode:
            diagnostic = clean_refusal(p, gen, name)
            if diagnostic is not None:
                return result | {"status": "translator_refused", "first_diagnostic": diagnostic}
            return result | {"status": "translator_failure",
                             "first_diagnostic": p.stderr.decode(errors="replace").strip()}
        manifest_bytes = (gen / "go2rust-manifest.json").read_bytes()
        (d / "go2rust-manifest.json").write_bytes(manifest_bytes)
        rows = json.loads(manifest_bytes)["files"]
        if len(rows) != 1 or rows[0]["go"] != name or rows[0]["sha256"] != row["sha256"] or (
                sha(original.read_bytes()) != row["sha256"]) or list(gen.rglob("*.go")) or not (
                gen / rows[0]["rust"]).is_file():
            return result | {"status": "source_mapping_or_purity_failed"}
        result["rust_source_sha256"] = sha((gen / rows[0]["rust"]).read_bytes())
        # The generated executable is not allowed access to the original source.
        shutil.rmtree(src)
        profiles = {}
        for profile in ("debug", "release"):
            opt = ["--release"] if profile == "release" else []
            p = run(["cargo", "build", "--offline", "--locked", "--message-format=json", *opt],
                    gen, rustenv)
            write_proc(d, profile + "-build", p)
            if p.returncode:
                profiles[profile] = {"status": "rust_build_failed"}
                continue
            exe = rust_binary(p.stdout.decode().splitlines())
            p = run([exe], gen, rustenv, combine=True, timeout=15)
            write_proc(d, profile + "-combined", p)
            if p.returncode:
                profiles[profile] = {"status": "rust_execution_failed"}
                continue
            if canonical(p.stdout) != reference:
                profiles[profile] = {"status": "rust_combined_output_mismatch"}
                continue
            p = run([exe], gen, rustenv, timeout=15)
            write_proc(d, profile + "-split", p)
            same_streams = p.stdout == gp.stdout and p.stderr == gp.stderr
            status = ("rust_split_execution_failed" if p.returncode else
                      "pass" if same_streams else "rust_split_output_mismatch")
            profiles[profile] = {"status": status, "streams_also_equal": same_streams}
        ok = all(p["status"] == "pass" for p in profiles.values())
        return result | {"profiles": profiles, "status": "pass" if ok else "rust_profile_failed"}

def main():
    if not __debug__:
        raise SystemExit("assertions must remain enabled")
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--manifest", type=Path, required=True)
    p.add_argument("--compiler", type=Path, required=True)
    p.add_argument("--compiler-revision", required=True, help="exact externally verified compiler source revision")
    p.add_argument("--out", type=Path, required=True)
    p.add_argument("--jobs", type=int, choices=range(1, 5), default=2)
    p.add_argument("--official-log", type=Path,
                   help="reuse exact stock testdir JSON from the same pinned manifest and toolchain")
    a = p.parse_args()
    out = a.out.resolve()
    out.mkdir()
    compiler = a.compiler.resolve(strict=True)
    env = dict(os.environ, GOENV="off", GOWORK="off", GOFLAGS="", GOEXPERIMENT="", GOOS="linux",
               GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0", GOPROXY="off", GOSUMDB="off",
               GOMAXPROCS=str(a.jobs), GOTOOLCHAIN="local")
    for key in ("GODEBUG", "GOCOMPILEDEBUG", "GOGC", "GOMEMLIMIT", "CARGO_TARGET_DIR",
                "CARGO_ENCODED_RUSTFLAGS", "RUSTFLAGS"):
        env.pop(key, None)
    here = Path.cwd()
    v = checked(["go", "version"], here, env).decode().split()
    r = checked(["rustc", "--version"], here, env).decode().split()
    if v[2:] != ["go1.26.3", "linux/amd64"] or r[1] != "1.93.1":
        raise SystemExit("expected Go1.26.3 Linux amd64 and Rust1.93.1")
    goroot = Path(checked(["go", "env", "GOROOT"], here, env).decode().strip()).resolve()
    m = json.loads(a.manifest.read_text())
    assert m["version"] == v[2] and m["target"] == v[3]
    assert sha((goroot / "LICENSE").read_bytes()) == m["goroot_license_sha256"]
    assert sha((goroot / "src/cmd/internal/testdir/testdir_test.go").read_bytes()) == m["testdir_harness_sha256"]
    selected = [row for row in m["cases"] if row["role"] == "selected"]
    holdout = [row for row in m["cases"] if row["role"] == "holdout"]
    cases = [(row, *verify_source(goroot, row)) for row in selected]
    for row in holdout:
        verify_source(goroot, row)
    (out / "cohort.json").write_bytes(a.manifest.read_bytes())
    regex = "^Test$/^(" + "|".join(re.escape(row["name"]) for row in selected) + ")$"
    if a.official_log:
        logs = a.official_log.read_bytes()
    else:
        logs = checked(["go", "test", "-p", "1", "-parallel", str(a.jobs), "-count=1",
                        "-json", "-run", regex, "cmd/internal/testdir"],
                       goroot / "src", env, timeout=300)
    (out / "official.jsonl").write_bytes(logs)
    records = [json.loads(line) for line in logs.splitlines()]
    actual = {ev["Test"] for ev in records if ev["Action"] == "pass" and ev.get("Test", "").startswith("Test/")}
    expected = {"Test/" + row["name"] for row in selected}
    if actual != expected or not any(ev["Action"] == "pass" and ev.get("Package") == "cmd/internal/testdir"
                                      and not ev.get("Test") for ev in records):
        raise SystemExit(f"missing or unexpected official admission: {actual ^ expected}")
    sysroot = Path(checked(["rustc", "--print", "sysroot"], here, env).decode().strip()) / "bin"
    with tempfile.TemporaryDirectory(prefix="testdir-", dir=env.get("TMPDIR")) as temp:
        temp = Path(temp)
        tools, home = temp / "tools", temp / "home"
        tools.mkdir()
        home.mkdir()
        for name in ("cargo", "rustc", "rustdoc", "cc", "gcc", "as", "ar", "ld"):
            pth = sysroot / name if name in ("cargo", "rustc", "rustdoc") else shutil.which(name)
            if not pth:
                raise SystemExit(f"missing required tool: {name}")
            (tools / name).symlink_to(pth)
        rustenv = {"HOME": str(home), "PATH": str(tools), "CARGO_HOME": str(home / "cargo"),
                   "CARGO_INCREMENTAL": "0", "CARGO_BUILD_JOBS": "1", "CARGO_PROFILE_DEV_DEBUG": "0",
                   "RUSTFLAGS": "-Awarnings"}
        assert not shutil.which("go", path=rustenv["PATH"])
        def worker(case):
            row, src, expect = case
            try:
                return replay_case(row, src, expect, temp, compiler, env, rustenv, out)
            except subprocess.TimeoutExpired as exc:
                return {"name": row["name"], "official": "pass", "status": "timeout", "diagnostic": str(exc)}
            except (OSError, ValueError, KeyError, RuntimeError) as exc:
                return {"name": row["name"], "official": "pass", "status": "runner_failure", "diagnostic": str(exc)}
        with concurrent.futures.ThreadPoolExecutor(max_workers=a.jobs) as pool:
            results = list(pool.map(worker, cases))
    counts = dict(sorted(collections.Counter(row["status"] for row in results).items()))
    summary = {"go": " ".join(v), "rustc": " ".join(r), "compiler_source_revision": a.compiler_revision,
               "compiler_sha256": sha(compiler.read_bytes()), "official_regex": regex,
               "manifest_sha256": sha(a.manifest.read_bytes()), "official_log_sha256": sha(logs),
               "top_level_go_files": len(list((goroot / "test").glob("*.go"))),
               "top_level_plain_run": sum(p.read_bytes().startswith(b"// run\n") for p in (goroot / "test").glob("*.go")),
               "selected": len(cases), "unexecuted_holdout": [row["name"] for row in holdout],
               "counts": counts, "results": results}
    (out / "summary.json").write_text(json.dumps(summary, indent=2) + "\n")
    print(json.dumps(counts, sort_keys=True))
    for row in results:
        print(row["name"], row["status"], row.get("first_diagnostic", ""))

    return 1 if qualification_failed(results) else 0

if __name__ == "__main__":
    raise SystemExit(main())
