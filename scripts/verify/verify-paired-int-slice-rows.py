#!/usr/bin/env python3
"""Replay two unchanged production programs exercising paired integer row stores."""
import argparse
import hashlib
import json
from math import comb
import os
from pathlib import Path
import re
import shutil
import subprocess
import urllib.request
from urllib.parse import quote

PASCAL = {
    "repo": "TheAlgorithms/Go",
    "commit": "5ba447ec5ff3d1213de65b92e726ee74c5d5cc19",
    "go_path": "math/pascal/pascaltriangle.go",
    "files": {
        "go.mod": "7e371862c2309929d7917464badc04283e53e8b9c426ca07883207d8c52f9515",
        "math/pascal/pascaltriangle.go": "9bb2e62523b4c01b0ae06f1e0d5e4723aee06af9c61c9a375dad5242f7185f50",
    },
}
ARITHMETIC = {
    "repo": "NOMADxzy/tryHard",
    "commit": "91935af27becf30e3e9d7c434d16c82ad7ed9af9",
    "go_path": "main.go",
    "files": {"动态规划/1218/main.go": "8db717bf9921b825201794460483418e118205e9cd892c3795103faa1e534580"},
}
# The Pascal source is a library; this separate caller reports full rows,
# never relying on its unchanged original test file or a capacity observation.
PASCAL_CALLER = b"""package main

import (
    "fmt"
    "github.com/TheAlgorithms/Go/math/pascal"
)

func main() {
    for _, n := range []int{0, 1, 3, 7, 17} {
        triangle := pascal.GenerateTriangle(n)
        fmt.Println(n, len(triangle))
        for _, row := range triangle {
            fmt.Println(len(row), row)
        }
    }
}
"""
# The arithmetic problem directory has no upstream go.mod.
ARITHMETIC_MODULE = b"module example.invalid/arithmetic-subsequence-original\n\ngo 1.26\n"


def require(ok, why):
    if not ok:
        raise RuntimeError(why)


def sha(data):
    return hashlib.sha256(data).hexdigest()


def run(label, argv, cwd, env, out):
    stdout, stderr = out/(label+".stdout"), out/(label+".stderr")
    try:
        p = subprocess.run(list(map(str, argv)), cwd=cwd, env=env, capture_output=True, timeout=60)
    except subprocess.TimeoutExpired as timeout:
        stdout.write_bytes(timeout.stdout or b"")
        stderr.write_bytes(timeout.stderr or b"")
        raise
    stdout.write_bytes(p.stdout)
    stderr.write_bytes(p.stderr)
    require(p.returncode == 0, f"{label} exited {p.returncode}\n"
            f"{p.stdout.decode(errors='replace')[-1200:]}\n{p.stderr.decode(errors='replace')[-1200:]}")
    return p


def source(label, spec, out, inputs):
    dest = out/(label+"-source")
    for path, digest in spec["files"].items():
        if inputs:
            original = inputs/label/path
            require(original.resolve(strict=True) == original and original.is_file()
                    and original.is_relative_to(inputs), "noncanonical pinned local source input: " + path)
            raw = original.read_bytes()
        else:
            url = f"https://raw.githubusercontent.com/{spec['repo']}/{spec['commit']}/{quote(path)}"
            with urllib.request.urlopen(url, timeout=15) as response:
                require(response.geturl() == url, "unexpected raw-source redirect")
                raw = response.read(16385)
        require(len(raw) <= 16384 and sha(raw) == digest, "pinned source differs: " + path)
        dst = dest/(spec["go_path"] if label == "arithmetic" else path)
        dst.parent.mkdir(parents=True, exist_ok=True)
        dst.write_bytes(raw)
    if label == "pascal":
        call = dest/"cmd/rows/main.go"
        call.parent.mkdir(parents=True)
        call.write_bytes(PASCAL_CALLER)
    else:
        (dest/"go.mod").write_bytes(ARITHMETIC_MODULE)
    return dest


def pascal_output():
    lines = []
    for n in (0, 1, 3, 7, 17):
        lines.append(f"{n} {n}")
        for i in range(n):
            cells = " ".join(str(comb(i, j)) for j in range(i+1))
            lines.append(f"{i+1} [{cells}]")
    return ("\n".join(lines)+"\n").encode()


def arithmetic_output():
    vals, difference = [1, 5, 7, 8, 5, 3, 4, 2, 1], -2
    best = [1] * len(vals)
    for i, v in enumerate(vals):
        best[i] = max((1 + best[j] for j in range(i) if v - vals[j] == difference), default=1)
    return (str(max(best))+"\n").encode()


def verify(label, spec, compiler, out, go_env, rust_env, inputs):
    root = source(label, spec, out, inputs)
    target = "./cmd/rows" if label == "pascal" else "."
    expected = pascal_output() if label == "pascal" else arithmetic_output()
    native = out/(label+"-go")
    run(label+"-go-build", ["go", "build", "-mod=readonly", "-p=1", "-o", native, target], root, go_env, out)
    n = run(label+"-go-run", [native], root, go_env, out)
    require(n.stdout == expected and n.stderr == b"", "native original differs: " + label)
    generated = out/(label+"-rust")
    run(label+"-translate", [compiler, "translate", "--source", root, "--package", target,
                            "--tests", "omit", "--postprocess", "none", "--out", generated], root, go_env, out)
    manifest = json.loads((generated/"go2rust-manifest.json").read_bytes())["files"]
    wanted = {"cmd/rows/main.go", spec["go_path"]} if label == "pascal" else {spec["go_path"]}
    nested_store = None
    require(len(manifest) == len(wanted) and {item["go"] for item in manifest} == wanted, "wrong generated file list")
    for item in manifest:
        path = (generated/item["rust"]).resolve()
        require(item["role"] == "production" and item["sha256"] == sha((root/item["go"]).read_bytes())
                and path.is_relative_to(generated) and path.is_file(), "generated source-to-target mismatch")
        if item["go"] == spec["go_path"]:
            nested_store = path.read_bytes()
    require(nested_store is not None and not any(generated.rglob("*.go"))
            and not (generated/"go2rust-append-profile.json").exists(), "not a stock Go-free output")
    # Both row header reads, then all RHS values, then the original stores.
    order = [b"let _g_pshost0", b"let _g_pshost1", b"let (_g_psv0, _g_psv1)", b"_g_pshost0.set", b"_g_pshost1.set"]
    require(all(nested_store.count(t) == 1 for t in order)
            and all(nested_store.index(a) < nested_store.index(b) for a, b in zip(order, order[1:])),
            "missing ordered paired nested stores in unchanged production code")
    root.rename(root.with_name(root.name+"-retired"))
    require(not root.exists(), "original Go input still at build path")
    rust_target = out/(label+"-target")
    cargo_env = rust_env | {"CARGO_TARGET_DIR": str(rust_target)}
    common = ["--offline", "--locked"]
    data = run(label+"-cargo-metadata", ["cargo", "metadata", "--format-version", "1", "--no-deps", *common],
               generated, cargo_env, out)
    targets = [t["name"] for p in json.loads(data.stdout)["packages"] for t in p["targets"] if "bin" in t["kind"]]
    require(len(targets) == 1, "expected one generated CLI")
    profiles = {}
    for mode in ("debug", "release"):
        release = ["--release"] if mode == "release" else []
        run(label+"-"+mode+"-build", ["cargo", "build", *common, *release], generated, cargo_env, out)
        bin = rust_target/mode/targets[0]
        p = run(label+"-"+mode+"-run", [bin], generated, cargo_env, out)
        require(p.stdout == n.stdout and p.stderr == n.stderr, "Go/Rust output differs: "+label+"/"+mode)
        profiles[mode] = dict(stdout_sha256=sha(p.stdout), stderr_sha256=sha(p.stderr),
                              exit_code=p.returncode, binary_sha256=sha(bin.read_bytes()))
    return dict(upstream=spec, input_manifest=manifest, nested_store_rust_sha256=sha(nested_store),
                native_go_stdout_sha256=sha(n.stdout), profiles=profiles, original_tests_run=False,
                observed_scope="188 Pascal coefficients with shape" if label == "pascal" else
                               "original CLI stdout 4, eight paired row writes")


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("compiler", type=Path)
    p.add_argument("output", type=Path)
    p.add_argument("--inputs", type=Path, help="optional local original source snapshots for an offline replay")
    p.add_argument("--compiler-sha256", required=True)
    p.add_argument("--ci-checkout", action="store_true")
    a = p.parse_args()
    compiler, out = a.compiler.resolve(strict=True), a.output.absolute()
    if a.ci_checkout:
        require(a.inputs is not None and a.inputs.is_absolute()
                and a.inputs.resolve(strict=True) == a.inputs and a.inputs.is_dir(),
                "CI requires the verified local original source custody cache")
    if a.inputs is not None:
        a.inputs = a.inputs.resolve(strict=True)
    require(sha(compiler.read_bytes()) == a.compiler_sha256, "compiler does not match the independent digest")
    out.mkdir()
    for name in ("home", "tools", "tmp", "cargo-home"):
        (out/name).mkdir()
    go = os.environ | dict(GOENV="off", GOWORK="off", GOFLAGS="", GOEXPERIMENT="", GOCOMPILEDEBUG="",
                           GOTOOLCHAIN="local", GOTELEMETRY="off", GOPROXY="off", GOSUMDB="off",
                           GOOS="linux", GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0", GOMAXPROCS="2",
                           TMPDIR=str(out/"tmp"), GOTMPDIR=str(out/"tmp"), LC_ALL="C")
    gv = run("go-version", ["go", "version"], out, go, out).stdout
    require(gv == b"go version go1.26.3 linux/amd64\n", "wrong Go version")
    meta = run("compiler-info", ["go", "version", "-m", compiler], out, go, out).stdout
    require(meta.splitlines()[0].endswith(b": go1.26.3") and all(b"build\t"+p in meta for p in
            (b"GOOS=linux", b"GOARCH=amd64", b"GOAMD64=v1", b"CGO_ENABLED=0")), "wrong compiler build profile")
    provenance = None
    if a.ci_checkout:
        g = run("compiler-source", ["git", "show", "-s", "--format=%H%n%T", "HEAD"], Path.cwd(), go, out).stdout
        provenance = g.decode().splitlines()
        require(len(provenance) == 2 and all(re.fullmatch("[0-9a-f]{40}", h) for h in provenance)
                and provenance[0] == os.environ.get("GITHUB_SHA") and b"build\tvcs." not in meta,
                "wrong exact CI checkout or compiler build mode")
    r = run("rust-sysroot", ["rustc", "--print", "sysroot"], out, go, out).stdout
    rustbin = Path(r.decode().strip())/"bin"
    for tool in ("cargo", "rustc", "rustdoc"):
        (out/"tools"/tool).symlink_to((rustbin/tool).resolve(strict=True))
    for tool in ("cc", "gcc", "as", "ld", "ar"):
        (out/"tools"/tool).symlink_to(Path(shutil.which(tool)).resolve(strict=True))
    rust = dict(PATH=str(out/"tools"), HOME=str(out/"home"), TMPDIR=str(out/"tmp"), LC_ALL="C",
                CARGO_HOME=str(out/"cargo-home"), CARGO_NET_OFFLINE="true", CARGO_BUILD_JOBS="1",
                CARGO_INCREMENTAL="0")
    require(shutil.which("go", path=rust["PATH"]) is None, "Go on Rust-only PATH")
    for tool in ("cargo", "rustc"):
        o = run(tool+"-version", [tool, "--version"], out, rust, out).stdout
        require(o.split()[:2] == [tool.encode(), b"1.93.1"], "wrong Rust tool version")
    results = {name: verify(name, spec, compiler, out, go, rust, a.inputs)
               for name, spec in (("pascal", PASCAL), ("arithmetic", ARITHMETIC))}
    require(sha(compiler.read_bytes()) == a.compiler_sha256, "compiler changed during replay")
    data = dict(compiler_sha256=a.compiler_sha256, provenance=provenance, profile="default",
                go_free_rust=True, pascal_qualification_caller_sha256=sha(PASCAL_CALLER),
                arithmetic_module_envelope_sha256=sha(ARITHMETIC_MODULE), results=results)
    (out/"receipt.json").write_text(json.dumps(data, indent=2, sort_keys=True)+"\n")
    print(json.dumps(data, sort_keys=True))


if __name__ == "__main__":
    main()
