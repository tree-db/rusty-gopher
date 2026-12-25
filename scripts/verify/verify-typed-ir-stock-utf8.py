#!/usr/bin/env python3
"""Offline actual-command proof for the typed stock UTF-8 static startup slice."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess

REPO = Path(__file__).resolve().parents[2]
SOURCE_PIN = "3c145ee25fd7631ebbc670fd1236e8c163ca30ae8913c796489efbf3f267ad54"
TEST_PIN = "e2ead5deda366af6a63227244f4a5f17a4dc7b25d6fc67a6f296809be19225d6"
MARKER = b"altered utf8 startup ran\n"


def digest(raw):
    return hashlib.sha256(raw).hexdigest()


def need(ok, why):
    if not ok:
        raise RuntimeError(why)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ("compiler", "go", "cargo", "rustc", "out"):
        parser.add_argument("--" + name, type=Path, required=True)
    parser.add_argument("--baseline", type=Path)
    parser.add_argument("--local-feedback", action="store_true")
    a = parser.parse_args()
    go, cargo, rustc, compiler = (p.absolute() for p in (a.go, a.cargo, a.rustc, a.compiler))
    out = a.out.resolve()
    out.mkdir()
    env = {k: v for k, v in os.environ.items() if not k.startswith(("GO", "CGO", "RUST", "CARGO"))}
    env.update(PATH=os.pathsep.join((str(go.parent), str(cargo.parent), env.get("PATH", ""))),
               GOENV="off", GOWORK="off", GOTOOLCHAIN="local", GOFLAGS="", GOPROXY="off",
               CGO_ENABLED="0", RUSTC=str(rustc), CARGO_NET_OFFLINE="true")

    def run(label, cmd, *, cwd=out, e=env, status=0):
        r = subprocess.run(cmd, env=e, cwd=cwd, capture_output=True, timeout=180)
        for kind, data in (("stdout", r.stdout), ("stderr", r.stderr), ("status", f"{r.returncode}\n".encode())):
            (out / f"{label}.{kind}").write_bytes(data)
        need(r.returncode == status, f"{label}: expected exit {status}, see retained stderr")
        return r

    go_version = run("go-version", [go, "version"]).stdout.decode().strip()
    rust_version = run("rustc-version", [rustc, "-Vv"]).stdout.decode()
    linux = (go_version == "go version go1.26.3 linux/amd64" and
             "\nrelease: 1.93.1\n" in rust_version and "\nhost: x86_64-unknown-linux-gnu\n" in rust_version)
    mac = (go_version == "go version go1.26.3 darwin/arm64" and a.local_feedback and
           "\nhost: aarch64-apple-darwin\n" in rust_version)
    need(linux or mac, "require pinned Linux toolchains or explicit Darwin local feedback")
    root = Path(run("go-root", [go, "env", "GOROOT"]).stdout.decode().strip()).resolve()
    env["GOROOT"] = str(root)
    target = {**env, "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1"}
    production = root / "src/unicode/utf8/utf8.go"
    need(digest(production.read_bytes()) == SOURCE_PIN and
         digest(production.with_name("utf8_test.go").read_bytes()) == TEST_PIN, "wrong unchanged Go UTF-8 source/tests")
    selected = json.loads(run("stock-selected", [go, "list", "-json", "-compiled", "-export", "unicode/utf8"], e=target).stdout)
    need(selected["GoFiles"] == selected["CompiledGoFiles"] == ["utf8.go"] and not selected.get("Imports"),
         "different actual stock files or dependencies")
    nm = run("stock-nm", [go, "tool", "nm", selected["Export"]]).stdout
    need(b"unicode/utf8.first" in nm and b"unicode/utf8.acceptRanges" in nm and b"..inittask" not in nm,
         "unexpected compiled stock startup or missing private static data")
    stock = run("stock-original-tests", [go, "test", "-p=2", "-json", "-count=1",
                                         "-run", "^(TestValid|TestRuneCount)$", "unicode/utf8"])
    need({x["Test"] for line in stock.stdout.splitlines() if (x := json.loads(line))["Action"] == "pass" and "Test" in x}
         == {"TestValid", "TestRuneCount"}, "missing original stock test; not translated")

    src = out / "ordinary"
    shutil.copytree(REPO / "testdata/typed_ir/utf8-string-startup", src)
    source = (src / "main.go").read_bytes()
    run("native-build", [go, "build", "-p=2", "-o", out / "native", "."], cwd=src)
    runtime_env = {"PATH": "", "HOME": str(out), "TZ": "UTC"}
    native = run("native", [out / "native"], e=runtime_env)
    need(not native.stdout and native.stderr.startswith(b"once\ninit 4 true\n") and
         native.stderr.endswith(b"pairs 18304 1920 63616\n") and len(native.stderr.splitlines()) == 65547, "wrong stock startup or complete byte-pair domain")

    def translate(label, cli, source_dir, e, *, fail=None):
        dest = out / (label + "-crate")
        result = run(label, [cli, "translate", "--backend", "typed-ir", "--source", source_dir,
                             "--out", dest, "--tests", "omit", "--postprocess", "none"],
                     e=e, status=2 if fail else 0)
        if fail:
            need(not result.stdout and not dest.exists() and fail in result.stderr,
                 f"{label}: not the expected atomic refusal")
        return dest

    if a.baseline:
        translate("baseline", a.baseline.absolute(), src, target,
                  fail=b"typed-ir external package initialization not yet lowered: unicode/utf8")
    crate = translate("candidate", compiler, src, target)
    ir = json.loads((crate / "go2rust-typed-ir.json").read_bytes())
    need(ir["backend"] == "typed-ir" and ir["legacy_fallback"] is False, "not actual typed IR")
    emitted = b"\n".join(p.read_bytes() for p in (crate / "src/go").rglob("*.rs"))
    need(all(b"crate::go_native_utf8_string::" + op in emitted for op in (b"valid(", b"count(")),
         "native provider is not on actual translated paths")
    # A CI runner can expose Go even on /usr/bin:/bin. Give the
    # absolute Cargo/rustc only explicitly selected system link tools,
    # rather than assuming a system bin directory is Go-free.
    link_tools = out / "rust-link-tools"
    link_tools.mkdir()
    for name in ("cc", "ld", "as", "ar", "strip", "ranlib", "nm", "objcopy",
                 "xcrun", "dsymutil", "install_name_tool", "sh"):
        path = shutil.which(name, path="/usr/bin:/bin")
        if path is not None:
            (link_tools / name).symlink_to(Path(path).resolve())
    need((link_tools / "cc").exists() and (link_tools / "ld").exists(), "system C linker unavailable")
    rust_env = {**env, "PATH": str(link_tools)}
    del rust_env["GOROOT"]
    need(shutil.which("go", path=rust_env["PATH"]) is None, "Rust build PATH contains Go")
    for mode in ("debug", "release"):
        run(mode + "-build", [cargo, "build", "--offline", "--locked", "--jobs", "1"] +
            (["--release"] if mode == "release" else []), cwd=crate, e=rust_env)
        dep = (crate / "target" / mode / "go2rust-output.d").read_bytes()
        need(all(x in dep for x in (b"src/go/main.rs", b"src/go_native_utf8_string.rs", b"src/go_string_range.rs")),
             "mapped source and runtime dependencies missing from actual Rust executable")
        rust = run(mode, [crate / "target" / mode / "go2rust-output"], e=runtime_env)
        need(rust.stdout == native.stdout and rust.stderr == native.stderr, f"{mode}: runtime stream mismatch")
    need((src / "main.go").read_bytes() == source, "original input modified")

    # Test an actual selected production file with the same types and new
    # startup work, without modifying the user's Go distribution.
    alternate = out / "altered-goroot"
    altpkg = alternate / "src/unicode/utf8"
    altpkg.mkdir(parents=True)
    for rel, keep in (("", "src"), ("src", "unicode"), ("src/unicode", "utf8")):
        for sibling in (root / rel).iterdir():
            if sibling.name != keep:
                (alternate / rel / sibling.name).symlink_to(sibling)
    (altpkg / "utf8.go").write_bytes(production.read_bytes() +
                                   b'\nfunc init() { println("altered utf8 startup ran") }\n')
    run("altered-native-build", [go, "build", "-p=2", "-o", out / "altered", "."],
        cwd=src, e={**env, "GOROOT": str(alternate)})
    altered = run("altered-native", [out / "altered"], e=runtime_env)
    need(altered.stderr == MARKER + native.stderr and altered.stdout == native.stdout, "startup mutant was not live")
    translate("altered", compiler, src, {**target, "GOROOT": str(alternate)},
              fail=b"static stock startup has an initializer or foreign function")

    for label, main, fail in (
        ("unsupported", 'package main\nimport u "unicode/utf8"\nfunc main(){println(u.RuneLen(65))}\n',
         b"unicode/utf8 provider only supports direct canonical"),
        ("blank", 'package main\nimport _ "unicode/utf8"\nfunc main(){}\n',
         b"typed-ir external package initialization not yet lowered: unicode/utf8"),
    ):
        ctrl = out / label
        ctrl.mkdir()
        (ctrl / "go.mod").write_bytes((src / "go.mod").read_bytes())
        (ctrl / "main.go").write_text(main)
        run(label + "-native-build", [go, "build", "-p=2", "-o", out / (label + "-native"), "."], cwd=ctrl)
        translate(label, compiler, ctrl, target, fail=fail)

    # A transitive utf8 export reference can be an incomplete package
    # object. It is not a direct source import or a reason to disturb
    # the already admitted strings.Reader program.
    transitive = out / "transitive"
    transitive.mkdir()
    (transitive / "go.mod").write_bytes((src / "go.mod").read_bytes())
    (transitive / "main.go").write_text(
        'package main\nimport text "strings"\nvar r = text.NewReader("xyz")\n'
        'func init(){println("reader init",r.Len())}\nfunc main(){println(r.Size())}\n')
    safe = translate("reader-transitive", compiler, transitive, target)
    need(not (safe / "src/go_native_utf8_string.rs").exists(),
         "transitive utf8 unexpectedly claimed a runtime provider")
    if a.baseline:
        old = translate("reader-baseline", a.baseline.absolute(), transitive, target)
        all_files = lambda d: {str(p.relative_to(d)): digest(p.read_bytes()) for p in d.rglob("*") if p.is_file()}
        need(all_files(safe) == all_files(old), "existing strings.Reader translation changed")

    receipt = {"scope": "canonical ValidString and RuneCountInString only; no general strings or Uni startup",
               "platform": "Linux/amd64" if linux else "Darwin/arm64 local feedback only",
               "go_version": go_version, "rust_version": rust_version, "compiler_sha256": digest(compiler.read_bytes()),
               "stock_source_sha256": SOURCE_PIN, "stock_test_source_sha256": TEST_PIN, "ordinary_source_sha256": digest(source),
               "native_streams": {"stdout": digest(native.stdout), "stderr": digest(native.stderr)},
               "stock_original_tests_only": ["TestValid", "TestRuneCount"],
               "evaluated_byte_pairs": 65536,
               "refused": ["source initializer", "unsupported canonical API", "blank import"],
               "baseline_checked": bool(a.baseline), "strings_reader_transitive_provider_unused": True}
    (out / "receipt.json").write_text(json.dumps(receipt, indent=2, sort_keys=True) + "\n")
    print(f"{receipt['platform']}: Go and Go-free Rust debug/release match; {out}")


if __name__ == "__main__":
    main()
