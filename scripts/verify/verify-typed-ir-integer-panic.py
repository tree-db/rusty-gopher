#!/usr/bin/env python3
"""Exact bounded ordinary integer-panic semantics, no stack-trace parity claim."""
import argparse
import hashlib
import json
import os
import re
from pathlib import Path
import shutil
import subprocess

ROOT = Path(__file__).resolve().parents[2]
RETAINED_SHA = "395de44c34a76830bbfd2ec02c2f924c272d4d5ede3cbdf1e47a1cc49a7106fb"
RETAINED_BYTES = 5141
MODULE = b"module example.com/integerpanic\n\ngo 1.26.3\n"
CASES = {
    "ordinary-return": ('''package main
type Count int
func check(n Count) { if n < 0 { panic(n) }; println(n) }
func main() { check(7) }
''', 0, b"7\n"),
    "named-signed-boundary": ('''package main
type Measure int64
func payload() Measure { println("operand"); return -9223372036854775808 }
func main(){ println("before"); panic(payload()); println("after") }
''', 2, b"before\noperand\npanic: main.Measure(-9223372036854775808)\n"),
    "named-unsigned-boundary": ('''package main
type Counter uint64
func main(){ panic(Counter(18446744073709551615)) }
''', 2, b"panic: main.Counter(18446744073709551615)\n"),
    "alias-value-identity": ('''package main
type Count int8
type Alias = Count
func main(){ var n Alias = -128; panic(n) }
''', 2, b"panic: main.Count(-128)\n"),
    "plain-integer": ('''package main
func main(){ panic(uint32(4294967295)) }
''', 2, b"panic: 4294967295\n"),
    "pointer-only-string": ('''package main
type Count int
func (n *Count) String() string { return "not called" }
func main(){ panic(Count(21)) }
''', 2, b"panic: main.Count(21)\n"),
    "untyped": ('''package main
func main(){ panic(-17) }
''', 2, b"panic: -17\n"),
}
REFUSALS = {
    "value-string-callback": ('''package main
type Count int
func (n Count) String() string { println("callback"); return "string" }
func main(){ panic(Count(1)) }
''', 2, (b"possible String/Error callback",)),
    "value-error-callback": ('''package main
type Count int
func (n Count) Error() string { println("callback"); return "error" }
func main(){ panic(Count(1)) }
''', 2, (b"possible String/Error callback",)),
    "local-named": ('''package main
func main(){ type Local int; panic(Local(1)) }
''', 2, (b"package-scope nongeneric named integer",)),
    "uintptr": ('''package main
func main(){ panic(uintptr(21)) }
''', 2, (b"checked decimal integer representation",)),
    "deferred": ('''package main
func deferred(){ println("deferred") }
func fail(){ panic(17) }
func main(){ defer deferred(); fail() }
''', 2, (b"unwind owner",)),
    "recover": ('''package main
func main(){ defer func(){ if recover()!=nil { println("recovered") } }(); panic(17) }
''', 0, (b"unwind owner", b"recover")),
    "interface-payload": ('''package main
func main(){ var x any = 17; panic(x) }
''', 2, (b"exact ordinary string operand",)),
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
               CGO_ENABLED="0", GOEXPERIMENT="", GODEBUG="", GOFIPS140="off", GOCACHEPROG="", GOMAXPROCS="2", RUSTC=str(rustc), CARGO_NET_OFFLINE="true")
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
    sdk = Path(run("goroot", [go, "env", "GOROOT"]).stdout.decode().strip()).resolve(strict=True)
    pins = [{"path":"src/runtime/error.go","bytes":10023,"sha256":"138957e6d2a126af0d6b2d032466fbe2bc3c95bb57b058a00987e814b2385e1f","git":"f95b14d7808189ef79ad6bd5747023f689a2b636"},{"path":"src/runtime/panic.go","bytes":49636,"sha256":"4951c11983710ee957881d230290aa8cb130a873d83c55c86a0e4c7ecd35d190","git":"d467e9305d12e6c71dd32055f34601e0d0419432"}]
    for pin in pins:
        physical = sdk / pin["path"]
        need(physical.resolve(strict=True) == physical, "nonphysical runtime selection")
        raw = physical.read_bytes()
        need((len(raw), sha(raw), hashlib.sha1((f"blob {len(raw)}\0").encode()+raw).hexdigest()) == (pin["bytes"], pin["sha256"], pin["git"]), "different pinned actual Go runtime source")
    (out / "runtime-source-pins.json").write_text(json.dumps(pins, indent=2)+"\n")
    tools = out / "rust-link-tools"
    tools.mkdir()
    for name in ("cc", "ld", "as", "ar", "strip", "ranlib", "nm", "objcopy", "sh"):
        path = shutil.which(name, path="/usr/bin:/bin")
        if path:
            (tools / name).symlink_to(Path(path).resolve())
    need((tools / "cc").exists() and (tools / "ld").exists(), "missing link tools")
    home=out/"empty-home"; home.mkdir(); cargo_home=out/"cargo-home";cargo_home.mkdir()
    rust_env = {"PATH":str(tools),"HOME":str(home),"CARGO_HOME":str(cargo_home),"RUSTC":str(rustc),"CARGO_NET_OFFLINE":"true","CARGO_INCREMENTAL":"0","LC_ALL":"C"}
    need(shutil.which("go", path=rust_env["PATH"]) is None, "Rust build exposes Go")
    def input_source(label, text):
        src = out / (label + "-source")
        src.mkdir()
        (src / "go.mod").write_bytes(MODULE)
        (src / "main.go").write_bytes(text.encode())
        return src
    def native(label, src, status):
        if label == "ordinary-return":
            hold_path = ROOT / "testdata/typed_ir/integer-panic/retained-stopped-1029.json"
            raw = hold_path.read_bytes()
            need(sha(raw) == RETAINED_SHA and len(raw) == RETAINED_BYTES, "different retained stopped ordinary evidence")
            receipt = json.loads(raw)
            need(receipt["artifact"] == 17860639895 and receipt["artifact_sha256"] == "742561fdc8c03e110787582c08b1419a6382377b1d5d0783f150f10d15eedf93", "different retained artifact owner")
            data = {}
            for name, record in receipt["rows"].items():
                b = record["raw"].encode()
                need((len(b), sha(b)) == (record["bytes"], record["sha256"]), "damaged stopped raw member "+name)
                data[name] = b
            need(data["source/main.go"] == (src/"main.go").read_bytes() and data["source/go.mod"] == (src/"go.mod").read_bytes(), "different retained source or module")
            need(data["native-build.status"] == data["native.status"] == data["translate.status"] == b"0\n" and data["debug-build.status"] == b"101\n", "not exact stopped native and Rust build failure")
            need(data["debug-build.stderr"].count(b"error[E0308]") == 1 and b"extend_from_slice" in data["debug-build.stderr"] and b"found `Vec<u8>`" in data["debug-build.stderr"], "different stopped Cargo error")
            need(data["native.stdout"] == b"" and data["native.stderr"] == b"7\n" and status == 0, "different retained native oracle")
            (out / "retained-stopped-1029.json").write_bytes(raw)
            (out / "ordinary-return-native-retained.json").write_text(json.dumps({"exit":0,"stdout":sha(data["native.stdout"]),"stderr":sha(data["native.stderr"]),"native_reexecution":False},indent=2)+"\n")
            return subprocess.CompletedProcess([],0,data["native.stdout"],data["native.stderr"])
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
        translated = translate(label, src, crate, 0)
        report = json.loads((crate / "go2rust-typed-ir.json").read_bytes())
        need(report["backend"] == "typed-ir" and report["legacy_fallback"] is False, "not typed IR")
        generated = (crate / "src/go/main.rs").read_bytes()
        if label == "ordinary-return":
            prior_map=json.loads((out/"retained-stopped-1029.json").read_bytes())["mapped"]
            need(prior_map["path"]=="src/go/main.rs" and sha(generated)!=prior_map["sha256"],"corrected mapping unexpectedly unchanged")
        need(b"std::process::exit(2)" in generated and b"go_panic_message" in generated,
             label + ": real lowered panic instruction missing")
        row = {"source_sha256": sha(text.encode()), "native": streams(oracle), "native_reexecution": False, "new_native_executed": label != "ordinary-return", "translation": streams(translated),
               "mapped": {"path": "src/go/main.rs", "sha256": sha(generated)}}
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
            tokens = re.findall(r"(?:\\[^\r\n]|[^\\\s])+", rules[0])
            dependencies = {(crate / Path(re.sub(r"\\(.)", r"\1", token))).resolve() for token in tokens}
            expected_links = {x.resolve() for x in (crate/"src").rglob("*.rs")}
            need(len(tokens)==len(dependencies) and dependencies==expected_links, "linked physical .rs roster differs")
            need((crate / "src/go/main.rs").resolve() in dependencies and
                 (crate / "src/typed_ir_runtime.rs").resolve() in dependencies,
                 label + ": actual mapped Go leaf or runtime absent from linked binary")
            (out / (label + "-" + mode + "-rustc-dependencies.d")).write_bytes(dep)
            actual = run(label + "-" + mode, [binary], e=runtime, status=status)
            need((actual.stdout, actual.stderr) == (oracle.stdout, oracle.stderr),
                 label + "/" + mode + ": scope output/status mismatch")
            row[mode] = {"build": streams(build), "binary_sha256": sha(binary.read_bytes()),
                         "dependencies_sha256": sha(dep), "linked": sorted(x.relative_to(crate).as_posix() for x in dependencies), "run": streams(actual)}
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
         "full_default_traceback_parity": False, "runtime_source_pins": pins, "cases": receipts}, indent=2) + "\n")
    print("PASS: bounded integer fatal message/status under GOTRACEBACK=none; seven Go/Rust D/R cases, seven atomic scope refusals")

if __name__ == "__main__":
    main()
