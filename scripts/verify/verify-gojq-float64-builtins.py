#!/usr/bin/env python3
"""Replay authored Number.Float64, builtin min/max and separate signed Copysign controls."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import tempfile

if not __debug__:
    raise SystemExit("qualification assertions must be enabled")

HERE = Path(__file__).resolve().parent
support = runpy.run_path(str(HERE / "verify-stock-immediate-fresh-receiver.py"))
Capture, read_project, archive_project, pin_input, sha, record = (
    support[k] for k in ("Capture", "read_project", "archive_project", "pin_input", "sha", "write_json")
)
linked = runpy.run_path(str(HERE / "verify-gojq-numbered-int64.py"))["linked"]

MODULE = "example.invalid/gojq-float64-builtins"
HEAP = "go1.26.3-linux-amd64-v1-heap"
GO_GC = "-gcflags=all=-d=variablemakethreshold=0"
EXPECTED = (b"""zero 0 true
negative-zero 9223372036854775808 true
halfway 4607182418800017408 true
above-halfway 4607182418800017409 true
long-sticky 4607182418800017409 true
min-subnormal 1 true
under-half 0 true
hex-subnormal 1 true
range+ 9218868437227405312 false
range- 18442240474082181120 false
explicit-inf 9218868437227405312 true
invalid-exponent 0 false
invalid-separator 0 false
invalid-trailing 0 false
zero-extrema 9223372036854775808 0 9223372036854775808
nan-extrema true true
clip 18442240474082181119 9218868437227405311 4612811918334230528
first
second
third
variadic 4611686018427387904
binary32 9223372036854775808 0
""", b"")
COPYSIGN_STDOUT = b"copysign-nan-signs 1 -1 -1\ncopysign-zero-signs -0 0 -1\n"
COPYSIGN_RUST_SHA = "9f8ea5f164df71a8ea36023a7590691272152de4f5fe4f0d84e82c9b97a9fe55"


def source_chain(frozen, source):
    snapshot = {"/".join(p): data for p, data in frozen.items()}
    entry, leaf = "src/main.rs", "src/ported/main.rs"
    group, unit = "p_" + sha(MODULE.encode())[:16], "f_" + sha(b"main.go")[:16]
    package = "src/groups/" + group + "/mod.rs"
    manifest = json.loads(snapshot["go2rust-manifest.json"])
    [row] = manifest["files"]
    assert manifest["schema"] == "go2rust-manifest/v1" and not manifest.get("test_only_packages")
    assert (row["go"], row["rust"], row["sha256"], row["package"], row["role"]) == (
        "main.go", leaf, sha(source), MODULE, "production")
    assert snapshot["Cargo.toml"] == (b'[package]\nname = "go2rust-output"\nversion = "0.0.0"\n'
                                     b'edition = "2021"\npublish = false\n')
    top = snapshot[entry].decode().splitlines()
    decl = f'#[path="groups/{group}/mod.rs"] pub mod {group};'
    assert top.count(decl) == top.count(f"fn main() {{ crate::{group}::g_main(); }}") == 1
    lines = snapshot[package].decode().splitlines()
    assert lines.count(f'#[path="../../ported/main.rs"] mod {unit};') == 1
    assert len([x for x in lines if x.startswith(f"pub use {unit}::") and re.search(r"\bg_main\b", x)]) == 1
    modules = []
    for line in top:
        if line == decl or not re.search(r"\bmod\s", line):
            continue
        m = re.fullmatch(r"(?:pub(?:\(crate\))? )?mod (go_[a-z0-9_]+);", line)
        assert m, line
        modules.append("src/" + m[1] + ".rs")
    assert len(set(modules)) == len(modules)
    assert {"src/go_closed_any.rs", "src/go_string.rs", "src/go_ieee_scalar.rs"} <= set(modules)
    assert sha(snapshot["src/go_ieee_scalar.rs"]) == COPYSIGN_RUST_SHA
    body = snapshot[leaf]
    assert body.count(b"crate::go_ieee_scalar::copysign(") == 7
    assert body.count(b"pub fn g_main()") == 1
    assert body.count(b".float64_result()") == 2
    assert body.count(b"let _g_fmm_pair = ") == 9 and b"let _g_fmm_arg2: f64" in body
    assert b"let _g_fmm_arg0: f32" in body
    assert b"pub(crate) fn float64_result" in snapshot["src/go_closed_any.rs"]
    assert b"fn parse_go_number_f64(" in snapshot["src/go_string.rs"]
    float_profile = json.loads(snapshot["go2rust-float-profile.json"])
    assert float_profile["go_profile"] == "go1.26.3-linux-amd64-v1"
    assert not float_profile.get("test_only") and not float_profile.get("host_trig_not_go_bit_identical")
    assert {"math.Copysign", "math.Float64bits",
            "Go builtin floating min/max (binary32/binary64, signed zero and NaN classification)"} <= set(
        float_profile["adapters"])
    number_profile = json.loads(snapshot["go2rust-json-number-float64-profile.json"])
    assert "encoding/json.Number.Float64" in number_profile["scope"]
    assert set(number_profile["compiler_source_sha256"]) == {
        "encoding/json/decode.go", "internal/strconv/atof.go", "internal/strconv/atofeisel.go",
        "internal/strconv/atoi.go", "internal/strconv/decimal.go", "internal/strconv/deps.go",
        "internal/strconv/math.go", "internal/strconv/pow10tab.go", "strconv/number.go",
    }
    actual = {entry, package, leaf, *modules}
    assert actual == {name for name in snapshot if name.endswith(".rs")}
    return entry, actual, {str(Path(package).parent / "../../ported/main.rs"): leaf}

def main():
    p = argparse.ArgumentParser(description=__doc__)
    for name in ("compiler", "evidence"):
        p.add_argument(name, type=Path)
    p.add_argument("--compiler-sha256", required=True)
    p.add_argument("--rust-bin", type=Path, required=True,
                   help="physical bin directory of the already installed Rust 1.93.1 provider")
    op = p.parse_args()
    assert re.fullmatch(r"[0-9a-f]{64}", op.compiler_sha256)
    cli = op.compiler.resolve(strict=True)
    sysbin = op.rust_bin.resolve(strict=True)
    assert sysbin.name == "bin" and sysbin.is_dir()
    assert all((sysbin / name).resolve(strict=True) == sysbin / name for name in ("cargo", "rustc", "rustdoc"))
    out = op.evidence.absolute()
    assert out.parent.resolve(strict=True) == out.parent and cli.is_file() and os.access(cli, os.X_OK)
    out.mkdir(mode=0o700)
    host = {"PATH": os.environ["PATH"], "HOME": os.environ["HOME"], "LANG": "C", "GOENV": "off",
            "GOWORK": "off", "GOFLAGS": "", "GOTOOLCHAIN": "local", "GOEXPERIMENT": "",
            "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0",
            "GOPROXY": "off", "GOSUMDB": "off", "GOVCS": "*:off", "GOTELEMETRY": "off", "GOMAXPROCS": "2"}
    go = shutil.which("go", path=host["PATH"])
    assert go
    source = pin_input(HERE / "gojq-float64-builtins-witness.go.txt", "e3950abbcbadf45f5937e3e7c38e905ef496757d45509d71963f25bd6cb37047")
    with tempfile.TemporaryDirectory(prefix="rg-gojq-float64-builtins-") as tmp:
        work = Path(tmp).resolve(strict=True)
        cap = Capture(work)
        host |= {"GOCACHE": str(work / "go-cache"), "GOMODCACHE": str(work / "go-mod-cache")}
        rev, err = cap.run(["git", "--no-replace-objects", "-C", HERE, "rev-parse", "HEAD"],
                           work, host, out / "revision")
        tree, terr = cap.run(["git", "--no-replace-objects", "-C", HERE, "rev-parse", "HEAD^{tree}"],
                             work, host, out / "tree")
        assert not err and not terr and os.environ.get("GITHUB_SHA", rev.decode().strip()) == rev.decode().strip()
        with cli.open("rb") as handle:
            compiler = hashlib.file_digest(handle, "sha256").hexdigest()
        assert compiler == op.compiler_sha256
        record(out / "provenance.json", {"compiler_commit": rev.decode().strip(), "compiler_tree": tree.decode().strip(),
               "compiler_sha256": compiler, "native": "go1.26.3/linux/amd64/v1", "rust": "1.93.1", "heap": HEAP,
               "scope": "authored Number.Float64 and min/max plus signed Copysign; no original GoJQ or stock coverage credit",
               "witness": sha(source)})
        assert cap.run([go, "version"], work, host, out / "go-version") == (b"go version go1.26.3 linux/amd64\n", b"")
        goroot, err = cap.run([go, "env", "GOROOT"], work, host, out / "go-root")
        assert not err
        for n in ("LICENSE", "PATENTS"):
            cap.keep(out / (n + "-Go"), pin_input(Path(goroot.decode().strip()) / n, support["PINS"][n]))
        root = Path(goroot.decode().strip()).resolve(strict=True)

        # Call the already resolved physical provider, not a rustup proxy.
        # Missing provider bytes must fail closed without a late install.
        sysroot, err = cap.run([sysbin / "rustc", "--print", "sysroot"], work, host, out / "rust-sysroot")
        assert not err and Path(sysroot.decode().strip()).resolve(strict=True) == sysbin.parent
        bins, home, empty = (work / n for n in ("tools", "home", "empty"))
        for x in (bins, home, empty):
            x.mkdir(mode=0o700)
        for name in ("cargo", "rustc", "rustdoc", "cc", "gcc", "as", "ar", "ld"):
            p = sysbin / name if name.startswith(("rust", "cargo")) else shutil.which(name)
            assert p
            (bins / name).symlink_to(Path(p).resolve(strict=True))
        rust = {"PATH": str(bins), "HOME": str(home), "CARGO_HOME": str(home / "cargo"), "LANG": "C",
                "CARGO_BUILD_JOBS": "1", "CARGO_INCREMENTAL": "0", "CARGO_NET_OFFLINE": "true"}
        direct = {"PATH": str(empty), "HOME": str(home), "LANG": "C"}
        assert all(shutil.which("go", path=e["PATH"]) is None for e in (rust, direct))
        for name in ("cargo", "rustc"):
            ver, err = cap.run([name, "--version"], work, rust, out / (name + "-version"))
            assert not err and ver.split()[1] == b"1.93.1"

        lab = out / "authored"
        lab.mkdir(mode=0o700)
        source_dir = work / "source"
        source_dir.mkdir(mode=0o700)
        mod = f"module {MODULE}\n\ngo 1.26.3\n".encode()
        for name, raw in (("main.go", source), ("go.mod", mod)):
            (source_dir / name).write_bytes(raw)
            cap.keep(lab / (name + ".source"), raw)
        native = work / "native-go"
        cap.run([go, "build", "-p", "1", "-buildvcs=false", GO_GC, "-o", native, "."],
                source_dir, host, lab / "go-build")
        measured_go = cap.run([native], work, direct, lab / "go-runtime")
        assert measured_go == (EXPECTED[0] + COPYSIGN_STDOUT, EXPECTED[1])
        assert EXPECTED[0].count(b"\n") == 22 and COPYSIGN_STDOUT.count(b"\n") == 2
        cap.keep(lab / "copysign-go.stdout", measured_go[0][len(EXPECTED[0]):])
        native.unlink()
        live = work / "live-generated"
        cap.run([cli, "translate", "--source", source_dir, "--package", ".", "--tests", "omit", "--rust-layout",
                 "legacy", "--append-profile", HEAP, "--postprocess", "none", "--out", live],
                work, host, lab / "translate")
        frozen = read_project(live)
        assert len(frozen) <= 48 and sum(map(len, frozen.values())) <= 1024 * 1024
        archive = lab / "generated"
        archive_project(archive, frozen)
        record(lab / "snapshot.json", {"/".join(path): sha(data) for path, data in sorted(frozen.items())})
        entry, chain, aliases = source_chain(frozen, source)
        assert pin_input(source_dir / "main.go") == source and pin_input(source_dir / "go.mod") == mod
        shutil.rmtree(live)
        shutil.rmtree(source_dir)
        assert not any(x.exists() for x in (live, source_dir, native))
        assert all((frozen[(n + "-Go",)] == pin_input(root / n, support["PINS"][n])) for n in ("LICENSE", "PATENTS"))
        for mode in ("debug", "release"):
            r, crate, target = lab / mode, work / (mode + "-sealed"), work / (mode + "-target")
            r.mkdir(mode=0o700)
            assert not os.path.lexists(target)
            archive_project(crate, frozen)
            def stable():
                assert read_project(crate) == read_project(archive) == frozen
            stable()
            try:
                flags = ["--release"] if mode == "release" else []
                log, _ = cap.run(["cargo", "build", "--offline", "--locked", "--message-format=json", *flags],
                                 crate, rust | {"CARGO_TARGET_DIR": str(target)}, r / "cargo")
                actual, deps = linked(log, target, mode, crate, chain, entry, aliases)
                cap.keep(r / "rustc-dep-info.txt", deps)
                measured_rust = cap.run([actual], work, direct, r / "rust-runtime")
                assert measured_rust == measured_go
                cap.keep(r / "copysign-rust.stdout", measured_rust[0][len(EXPECTED[0]):])
            finally:
                stable()
            record(r / "receipt.json", {"profile": mode, "exit_status": 0, "exact_native_streams": True,
                   "go_absent": True, "dep_info_sha256": sha(deps), "previous_numeric_rows": 22,
                   "authored_signed_copysign_rows": 2, "signed_copysign_stdout_sha256": sha(COPYSIGN_STDOUT),
                   "physical_inputs": {name: sha(frozen[tuple(name.split("/"))]) for name in sorted(chain)}})
    with cli.open("rb") as handle:
        assert hashlib.file_digest(handle, "sha256").hexdigest() == compiler
    print("22 preserved numeric rows and 2 authored signed Copysign rows matched Go and Go-free Rust debug/release.")

if __name__ == "__main__":
    main()
