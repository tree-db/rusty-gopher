#!/usr/bin/env python3
"""Pinned Linux ordinary typed-IR string-to-rune conversion qualification."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess

DIAGNOSTIC = b"typed memory: string to rune slice requires capacity-blind direct index, length, or range uses"
MODULE = b"module example.com/runeview\n\ngo 1.26.3\n"
POSITIVE = {
    "direct": (
        r'''package main
func main() {
    println([]rune("é界")[0])
    println([]rune("\xff\xc3")[1])
    println([]rune("\x00")[0])
    println(len([]rune("")))
}
''', b"233\n65533\n0\n0\n"),
    "named-range": (
        r'''package main
type text string
type runes []rune
func read(s text) {
    println(len(runes(s)))
    for i, r := range runes(s) { println(i, r) }
}
func main() { read(text("aé界\xff\x00")) }
''', b"5\n0 97\n1 233\n2 30028\n3 65533\n4 0\n"),
}
NEGATIVE = {
    "capacity": '''package main
func main() { println(cap([]rune("abc"))) }
''',
    "retained-header": '''package main
func main() { r := []rune("abc"); println(r[0]) }
''',
    "successor-header": '''package main
func inspect(s string, branch bool) {
    r := []rune(s)
    if branch { println(len(r)) } else { println(cap(r)) }
}
func main() { inspect("abc", true); inspect("abc", false) }
''',
    "reslice": '''package main
func main() { println(len([]rune("abc")[1:])) }
''',
    "mutation": '''package main
func main() { []rune("abc")[0] = 'x'; println("done") }
''',
    "address": '''package main
func main() { println(*(&[]rune("abc")[0])) }
''',
    "returned-header": '''package main
func makeRunes(s string) []rune { return []rune(s) }
func main() { println(len(makeRunes("abc"))) }
''',
}
PANIC = '''package main
func main() { println("before"); println([]rune("")[0]); println("after") }
'''


def digest(raw):
    return hashlib.sha256(raw).hexdigest()


def need(cond, reason):
    if not cond:
        raise RuntimeError(reason)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ("compiler", "baseline", "go", "cargo", "rustc", "out"):
        parser.add_argument("--" + name, type=Path, required=True)
    a = parser.parse_args()
    compiler, baseline, go, cargo, rustc = (p.absolute() for p in (
        a.compiler, a.baseline, a.go, a.cargo, a.rustc))
    out = a.out.resolve()
    out.mkdir()
    env = {k: v for k, v in os.environ.items()
           if not k.startswith(("GO", "CGO", "RUST", "CARGO"))}
    env.update(PATH=os.pathsep.join((str(go.parent), str(cargo.parent), env.get("PATH", ""))),
               GOENV="off", GOWORK="off", GOTOOLCHAIN="local", GOFLAGS="", GOPROXY="off",
               GOSUMDB="off", GOOS="linux", GOARCH="amd64", GOAMD64="v1",
               CGO_ENABLED="0", RUSTC=str(rustc), CARGO_NET_OFFLINE="true")
    runtime = {"PATH": "", "HOME": str(out), "TZ": "UTC"}

    def run(label, cmd, *, cwd=out, e=env, status=0):
        r = subprocess.run(cmd, cwd=cwd, env=e, capture_output=True, timeout=180)
        for kind, data in (("stdout", r.stdout), ("stderr", r.stderr),
                           ("status", f"{r.returncode}\n".encode())):
            (out / f"{label}.{kind}").write_bytes(data)
        need(r.returncode == status, f"{label}: expected exit {status}, see retained streams")
        return r

    go_version = run("go-version", [go, "version"]).stdout.decode().strip()
    rust_version = run("rustc-version", [rustc, "-Vv"]).stdout.decode()
    need(go_version == "go version go1.26.3 linux/amd64" and
         "\nrelease: 1.93.1\n" in rust_version and "\nhost: x86_64-unknown-linux-gnu\n" in rust_version,
         "wrong pinned Go/Rust host toolchains")
    # Rust has only explicit system link tools in PATH, never Go.
    link_tools = out / "rust-link-tools"
    link_tools.mkdir()
    for name in ("cc", "ld", "as", "ar", "strip", "ranlib", "nm", "objcopy", "sh"):
        path = shutil.which(name, path="/usr/bin:/bin")
        if path:
            (link_tools / name).symlink_to(Path(path).resolve())
    need((link_tools / "cc").exists() and (link_tools / "ld").exists(), "missing linker")
    rust_env = {**env, "PATH": str(link_tools)}
    need(shutil.which("go", path=rust_env["PATH"]) is None, "Rust build PATH exposes Go")
    receipts = {}

    def source(label, text):
        src = out / (label + "-source")
        src.mkdir()
        (src / "go.mod").write_bytes(MODULE)
        (src / "main.go").write_bytes(text.encode("utf-8"))
        return src

    def translate(label, cli, src, dest, status):
        return run(label, [cli, "translate", "--backend", "typed-ir", "--source", src,
                           "--out", dest, "--tests", "omit", "--postprocess", "none"], status=status)

    def native(label, src, status=0):
        exe = out / (label + "-native")
        run(label + "-native-build", [go, "build", "-p=2", "-mod=readonly", "-o", exe, "."], cwd=src)
        return run(label + "-native", [exe], e=runtime, status=status)

    def streams(result):
        return {"stdout": digest(result.stdout), "stderr": digest(result.stderr),
                "exit": result.returncode}

    def rust(label, src, *, panic=False):
        crate = out / (label + "-crate")
        translate(label + "-translate", compiler, src, crate, 0)
        ir = json.loads((crate / "go2rust-typed-ir.json").read_bytes())
        need(ir["backend"] == "typed-ir" and ir["legacy_fallback"] is False,
             label + ": not actual typed IR")
        generated = (crate / "src/go/main.rs").read_bytes()
        need(b"crate::go_string_range::StringRange::new" in generated,
             label + ": generated source does not actually use common decoder")
        results = {}
        for mode in ("debug", "release"):
            extra = ["--release"] if mode == "release" else []
            run(label + "-" + mode + "-build",
                [cargo, "build", "--offline", "--locked", "--jobs", "1"] + extra,
                cwd=crate, e=rust_env)
            dep = (crate / "target" / mode / "go2rust-output.d").read_bytes()
            need(all(x in dep for x in (b"src/go/main.rs", b"src/go_string_range.rs",
                                       b"src/go_memory.rs")), label + ": compiled source dependency missing")
            results[mode] = run(label + "-" + mode,
                [crate / "target" / mode / "go2rust-output"], e=runtime,
                status=101 if panic else 0)
        return results

    for label, (text, expected) in POSITIVE.items():
        src = source(label, text)
        oracle = native(label, src)
        need(not oracle.stdout and oracle.stderr == expected, label + ": native output mismatch")
        if label == "direct":
            old = out / "baseline-crate"
            refused = translate("baseline", baseline, src, old, 2)
            need(not refused.stdout and not old.exists() and
                 b"typed-ir conversion" in refused.stderr, "baseline did not refuse this conversion atomically")
        outcomes = rust(label, src)
        for mode, actual in outcomes.items():
            need((actual.stdout, actual.stderr) == (oracle.stdout, oracle.stderr),
                 label + "/" + mode + ": output mismatch")
        receipts[label] = {"source_sha256": digest(text.encode()), "native": streams(oracle),
                           **{mode: streams(actual) for mode, actual in outcomes.items()}}

    for label, text in NEGATIVE.items():
        src = source(label, text)
        oracle = native(label, src)
        refused = out / (label + "-crate")
        result = translate(label + "-translate", compiler, src, refused, 2)
        need(not result.stdout and not refused.exists() and DIAGNOSTIC in result.stderr,
             label + ": did not refuse specifically at capacity-blind use proof")
        receipts[label] = {"source_sha256": digest(text.encode()), "native": streams(oracle),
                           "translation": streams(result), "atomic_refusal": True}

    src = source("panic", PANIC)
    oracle = native("panic", src, 2)
    outcomes = rust("panic", src, panic=True)
    need(not oracle.stdout and oracle.stderr.startswith(b"before\npanic:") and
         b"\nafter\n" not in oracle.stderr, "unexpected Go panic chronology")
    for mode, actual in outcomes.items():
        need(not actual.stdout and actual.stderr.startswith(b"before\n") and
             b"\nafter\n" not in actual.stderr, mode + ": panic chronology mismatch")
    receipts["panic"] = {"source_sha256": digest(PANIC.encode()), "native": streams(oracle),
                         **{mode: streams(actual) for mode, actual in outcomes.items()},
                         "panic_chronology_only": True}
    for label, row in receipts.items():
        raw = (out / (label + "-source") / "main.go").read_bytes()
        need(digest(raw) == row["source_sha256"] and
             (out / (label + "-source") / "go.mod").read_bytes() == MODULE,
             label + ": source was modified")
    (out / "receipt.json").write_text(json.dumps({
        "scope": "private capacity-blind string-to-rune conversion; no general header/startup or panic parity",
        "go_version": go_version, "rust_version": rust_version,
        "compiler_sha256": digest(compiler.read_bytes()), "baseline_sha256": digest(baseline.read_bytes()),
        "cases": receipts,
    }, sort_keys=True, indent=2) + "\n")
    print("Pinned Linux two positive whole programs matched debug/release, seven native-valid controls refused, panic chronology matched.")


if __name__ == "__main__":
    main()
