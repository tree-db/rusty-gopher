#!/usr/bin/env python3
"""Exact bounded ordinary string-panic semantics, no stack-trace parity claim."""
import argparse
import hashlib
import json
import os
import re
from pathlib import Path
import shutil
import subprocess

MODULE = b"module example.com/plainpanic\n\ngo 1.26.3\n"
CASES = {
    "ordinary-return": (r'''package main
func check(n int) { if n < 0 { panic("negative") }; println(n) }
func main() { check(7) }
''', 0, b"7\n"),
    "raw-panic": (r'''package main
func message() string { println("argument"); return "first\nsecond\xff\x00" }
func main() { println("before"); panic(message()); println("after") }
''', 2, b"before\nargument\npanic: first\n\tsecond\xff\x00\n"),
    "alias-panic": (r'''package main
type Alias = string
func payload() Alias { return "alias" }
func main() { panic(payload()) }
''', 2, b"panic: alias\n"),
}
REFUSALS = {
    "deferred-caller": ('''package main
func deferred(){ println("deferred") }
func fail(){ panic("bad") }
func main(){ defer deferred(); fail() }
''', 2, (b"unwind owner",)),
    "named-string": ('''package main
type Named string
func main(){ panic(Named("not plain")) }
''', 2, (b"exact ordinary string operand",)),
    "nil": ('''package main
func main(){ panic(nil) }
''', 2, (b"panic",)),
    "opaque-import": ('''package main
import "fmt"
func main(){ fmt.Println("before"); panic("bad") }
''', 2, (b"opaque imported package",)),
    "recover": ('''package main
func main(){ defer func(){ if recover()!=nil { println("recovered") } }(); panic("bad") }
''', 0, (b"unwind owner", b"recover")),
}

def need(ok, reason):
    if not ok:
        raise RuntimeError(reason)

def sha(raw):
    return hashlib.sha256(raw).hexdigest()

def main():
    p = argparse.ArgumentParser(description=__doc__)
    for name in ("compiler", "go", "cargo", "rustc", "out"):
        p.add_argument("--" + name, type=Path, required=True)
    a = p.parse_args()
    compiler, go, cargo, rustc = (x.absolute() for x in (a.compiler, a.go, a.cargo, a.rustc))
    out = a.out.absolute()
    out.mkdir()
    env = {k: v for k, v in os.environ.items()
           if not k.startswith(("GO", "CGO", "RUST", "CARGO"))}
    env.update(PATH=os.pathsep.join((str(go.parent), str(cargo.parent), env.get("PATH", ""))),
               GOENV="off", GOWORK="off", GOTOOLCHAIN="local", GOFLAGS="", GOPROXY="off",
               GOSUMDB="off", GOOS="linux", GOARCH="amd64", GOAMD64="v1",
               CGO_ENABLED="0", RUSTC=str(rustc), CARGO_NET_OFFLINE="true")
    runtime = {"PATH": "", "HOME": str(out), "TZ": "UTC", "GOTRACEBACK": "none"}
    receipts = {}

    def run(label, cmd, *, cwd=out, e=env, status=0):
        q = subprocess.run(cmd, cwd=cwd, env=e, capture_output=True, timeout=180)
        for kind, raw in (("stdout", q.stdout), ("stderr", q.stderr),
                          ("status", f"{q.returncode}\n".encode())):
            (out / f"{label}.{kind}").write_bytes(raw)
        need(q.returncode == status, f"{label}: expected {status}, see exact streams")
        return q

    version = run("go-version", [go, "version"]).stdout
    rust_version = run("rustc-version", [rustc, "-Vv"]).stdout
    need(version == b"go version go1.26.3 linux/amd64\n" and
         b"\nrelease: 1.93.1\n" in rust_version and b"\nhost: x86_64-unknown-linux-gnu\n" in rust_version,
         "incorrect pinned host/toolchain")
    tools = out / "rust-link-tools"
    tools.mkdir()
    for name in ("cc", "ld", "as", "ar", "strip", "ranlib", "nm", "objcopy", "sh"):
        path = shutil.which(name, path="/usr/bin:/bin")
        if path:
            (tools / name).symlink_to(Path(path).resolve())
    need((tools / "cc").exists() and (tools / "ld").exists(), "missing link tools")
    rust_env = {**env, "PATH": str(tools)}
    need(shutil.which("go", path=rust_env["PATH"]) is None, "Rust build exposes Go")
    def input_source(label, text):
        src = out / (label + "-source")
        src.mkdir()
        (src / "go.mod").write_bytes(MODULE)
        (src / "main.go").write_bytes(text.encode())
        return src
    def native(label, src, status):
        exe = out / (label + "-native")
        run(label + "-native-build", [go, "build", "-p=2", "-mod=readonly", "-o", exe, "."], cwd=src)
        return run(label + "-native", [exe], e=runtime, status=status)
    def translate(label, src, crate, status):
        return run(label + "-translate", [compiler, "translate", "--backend", "typed-ir",
                    "--source", src, "--out", crate, "--tests", "omit", "--postprocess", "none"], status=status)
    def streams(q):
        return {"stdout": sha(q.stdout), "stderr": sha(q.stderr), "exit": q.returncode}

    for label, (text, status, expected) in CASES.items():
        src = input_source(label, text)
        oracle = native(label, src, status)
        need(not oracle.stdout and oracle.stderr == expected, label + ": native semantics differ")
        crate = out / (label + "-crate")
        translate(label, src, crate, 0)
        report = json.loads((crate / "go2rust-typed-ir.json").read_bytes())
        need(report["backend"] == "typed-ir" and report["legacy_fallback"] is False, "not typed IR")
        generated = (crate / "src/go/main.rs").read_bytes()
        need(b"std::process::exit(2)" in generated and b"go_panic_message" in generated,
             label + ": real lowered panic instruction missing")
        row = {"source_sha256": sha(text.encode()), "native": streams(oracle)}
        for mode in ("debug", "release"):
            extra = ["--release"] if mode == "release" else []
            build = run(label + "-" + mode + "-build",
                [cargo, "build", "--offline", "--locked", "--jobs", "1", "--message-format=json-render-diagnostics"] + extra,
                cwd=crate, e=rust_env)
            artifacts = [json.loads(line) for line in build.stdout.splitlines()]
            binaries = [x for x in artifacts if x.get("reason") == "compiler-artifact" and
                        x.get("executable") and x.get("target", {}).get("kind") == ["bin"]]
            entry, = binaries
            binary = Path(entry["executable"])
            need(entry.get("fresh") is False and binary.parent == crate / "target" / mode and
                 entry.get("manifest_path") == str(crate / "Cargo.toml") and binary.is_file() and
                 not binary.is_symlink(), label + ": not actual newly linked executable")
            crate_name = entry["target"]["name"].replace("-", "_")
            linked, = [p for p in (binary.parent / "deps").iterdir()
                       if re.fullmatch(re.escape(crate_name) + r"-[0-9a-f]+", p.name) and
                       p.is_file() and not p.is_symlink() and p.samefile(binary)]
            dep_path = linked.with_suffix(".d")
            need(dep_path.is_file() and not dep_path.is_symlink(), label + ": missing linked dep-info")
            dep = dep_path.read_bytes()
            target_rule = str(linked).replace("\\", "\\\\").replace(" ", "\\ ") + ": "
            rules = [line[len(target_rule):] for line in dep.decode("utf-8", "strict").splitlines()
                     if line.startswith(target_rule)]
            need(len(rules) == 1, label + ": missing unique actual executable dependency rule")
            dependencies = {(crate / Path(re.sub(r"\\(.)", r"\1", token))).resolve()
                            for token in re.findall(r"(?:\\[^\r\n]|[^\\\s])+", rules[0])}
            need((crate / "src/go/main.rs").resolve() in dependencies and
                 (crate / "src/typed_ir_runtime.rs").resolve() in dependencies,
                 label + ": actual mapped Go leaf or runtime absent from linked binary")
            (out / (label + "-" + mode + "-rustc-dependencies.d")).write_bytes(dep)
            actual = run(label + "-" + mode, [binary], e=runtime, status=status)
            need((actual.stdout, actual.stderr) == (oracle.stdout, oracle.stderr),
                 label + "/" + mode + ": scope output/status mismatch")
            row[mode] = {"build": streams(build), "binary_sha256": sha(binary.read_bytes()),
                         "dependencies_sha256": sha(dep), "run": streams(actual)}
        receipts[label] = row

    for label, (text, status, reasons) in REFUSALS.items():
        src = input_source(label, text)
        oracle = native(label, src, status)
        crate = out / (label + "-crate")
        result = translate(label, src, crate, 2)
        need(not result.stdout and not crate.exists() and any(x in result.stderr for x in reasons),
             label + ": expected precise atomic scope refusal")
        receipts[label] = {"source_sha256": sha(text.encode()),
                           "native": streams(oracle), "translation": streams(result),
                           "atomic_refusal": True}
    for label, row in receipts.items():
        src = out / (label + "-source")
        need(sha((src / "main.go").read_bytes()) == row["source_sha256"] and
             (src / "go.mod").read_bytes() == MODULE, label + ": source changed")
    (out / "receipt.json").write_text(json.dumps(
        {"compiler_sha256": sha(compiler.read_bytes()), "runtime_GOTRACEBACK": "none",
         "full_default_traceback_parity": False, "cases": receipts}, indent=2) + "\n")
    print("PASS: exact bounded plain string panic message/exit under GOTRACEBACK=none; 3 Go/Rust D/R cases, 5 atomic scope refusals")

if __name__ == "__main__":
    main()
