#!/usr/bin/env python3
"""Qualify the unchanged Go math ExampleDim plus one distinct binary64 observer."""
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
    raise SystemExit("native Dim qualification requires assertions")

HERE = Path(__file__).resolve().parent
BASE = runpy.run_path(str(HERE / "verify-stock-append-float.py"))
Capture, pin = BASE["Capture"], BASE["pin"]
snapshot, restore, linked_test = BASE["snapshot"], BASE["restore"], BASE["linked_test"]
GO_REVISION = "2dc996f71b0ebafb77e64433e58333e049488a3c"
PINS = {
    "LICENSE": "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad",
    "PATENTS": "96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc",
    "src/cmd/compile/internal/amd64/ssa.go": "ec36daa5c90a20e71c7dcfb3ff866fc7459cf9ea23579a73ac3de3aa08aed862",
    "src/cmd/compile/internal/ssa/_gen/AMD64.rules": "ec81165464b683213b377da1c6b9be24abc630c463894b10196a77de8d970571",
    "src/cmd/compile/internal/ssagen/intrinsics.go": "009eb448d5738f4c3bd8e7de927563f4c2c848d9d969f11c23b08c3905aae99e",
    "src/math/dim.go": "d9861a32bf027b42a280c161ef764794c8437ec028706e8db316bcf56cd023e0",
    "src/math/example_test.go": "7ffe540ede6a96ce2ad442b87eeee1179730893abde72ff2b05c5d2effdbd95b",
}
PROFILE = "go1.26.3-linux-amd64-v1-heap"
RUNTIME = "e9a34c02b223bae8d3232d045db39bbebcddc1e5c8d94104338a6ea4c66df40b"
STUB = b"package math\n"
CONTROL = b"""package math_test

import (
	"fmt"
	"math"
)

func Example() {
	z := 0.0
	negative := -z
	plusInf, minusInf := math.Inf(1), math.Inf(-1)
	nan := math.NaN()
	show(4, -2, 6)
	show(3.25, 1.5, 1.75)
	show(-4, 2, z)
	show(z, negative, z)
	show(negative, z, z)
	show(negative, negative, z)
	show(z, z, z)
	show(math.SmallestNonzeroFloat64, z, math.SmallestNonzeroFloat64)
	show(z, -math.SmallestNonzeroFloat64, math.SmallestNonzeroFloat64)
	show(-math.SmallestNonzeroFloat64, z, z)
	show(1, 0x1.fffffffffffffp-1, 0x1p-53)
	show(math.MaxFloat64, -math.MaxFloat64, plusInf)
	show(-math.MaxFloat64, math.MaxFloat64, z)
	show(plusInf, minusInf, plusInf)
	show(minusInf, plusInf, z)
	show(minusInf, 1, z)
	show(1, minusInf, plusInf)
	show(plusInf, plusInf, nan)
	show(minusInf, minusInf, nan)
	show(nan, 1, nan)
	show(1, nan, nan)
	// Output:
	// true
	// true
	// true
	// true
	// true
	// true
	// true
	// true
	// true
	// true
	// true
	// true
	// true
	// true
	// true
	// true
	// true
	// true
	// true
	// true
	// true
}

func show(left, right, want float64) {
	got := math.Dim(left, right)
	if math.IsNaN(want) {
		fmt.Println(math.IsNaN(got))
		return
	}
	if want == 0 && got == 0 {
		fmt.Println(1/got == 1/want)
		return
	}
	fmt.Println(got == want)
}
"""
ROOT = {"dim": "ExampleDim", "authored": "Example"}
EXPECT = {"dim": b"6.00\n0.00\n", "authored": b"true\n" * 21}
SITES = {"dim": {"dim": 2}, "authored": {"dim": 1}}


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def receipt(capture, path, value):
    capture.keep(path, (json.dumps(value, sort_keys=True, indent=2) + "\n").encode())


def assert_original_golden(raw, name, golden):
    [body] = re.findall(rb"(?m)^func " + name.encode() + rb"\(\) \{\n(.*?)^\}$", raw, re.S)
    lines = body.split(b"\t// Output:", 1)[1].splitlines()
    if lines[0].startswith(b" "):
        assert len(lines) == 1 and lines[0][1:] + b"\n" == golden
        return
    assert lines[0] == b"" and lines[1:]
    assert all(x.startswith(b"\t// ") for x in lines[1:])
    assert b"".join(x.removeprefix(b"\t// ") + b"\n" for x in lines[1:]) == golden


def physical_test(files, module, raw, name, expected, sites):
    manifest = json.loads(files[("go2rust-manifest.json",)])
    external = module + "_test [" + module + ".test]"
    assert manifest["schema"] == "go2rust-manifest/v1" and manifest["test_only_packages"] == [external]
    rows = {r["go"]: r for r in manifest["files"]}
    assert len(manifest["files"]) == 2 and set(rows) == {"stock.go", "example_test.go"}
    declarations, aliases = set(), {}
    chain = {Path("src/lib.rs"), Path("src/go_example.rs"), Path("src/go_native_dim.rs")}
    for go_path, pkg, gate, source, kind in (
        ("stock.go", module, "", STUB, "production"),
        ("example_test.go", external, "#[cfg(test)] ", raw, "test"),
    ):
        mapped = Path("src/ported", Path(go_path).stem + ".rs")
        assert rows[go_path] == {"go": go_path, "rust": mapped.as_posix(), "package": pkg,
                                 "role": kind, "sha256": sha(source)}
        tag = "p_" + sha(pkg.encode())[:16]
        leaf = "f_" + sha(go_path.encode())[:16]
        g = Path("src/groups", tag, "mod.rs")
        group = f'{gate}#[path="../../{mapped.relative_to("src").as_posix()}"] mod {leaf};\n'
        if kind == "test" and name == "Example" and raw == CONTROL:
            group += f"{gate}pub use {leaf}::{{g_show}};\n"
        assert files[g.parts] == group.encode()
        declarations.add(f'{gate}#[path="groups/{tag}/mod.rs"] pub mod {tag};'.encode())
        chain.update((g, mapped))
        aliases[g.parent / "../.." / mapped.relative_to("src")] = mapped
        if kind == "test":
            test = f"{tag}::{leaf}::g_{name}"
            body = files[mapped.parts]
            assert body.startswith(f"// Generated by go2rust. Do not edit.\n#[test]\nfn g_{name}() {{\n".encode())
            actual = re.findall(rb"crate::go_native_dim::([a-z_]+)\(", body)
            assert {n.decode(): actual.count(n) for n in actual} == sites
            assert body.count(b"crate::go_example::run(|| {") == 1
            [digits] = re.findall(rb"(?m)^[ \t]*\},[ \t]*&\[([0-9,\s]+)\]\);[ \t]*$", body)
            assert bytes(int(x) for x in digits.split(b",") if x.strip()) == expected[:-1]
        else:
            assert files[mapped.parts] == b"// Generated by go2rust. Do not edit.\n"
    roots = json.loads(files[("go2rust-test-selection.json",)])["roots"]
    assert [(a["name"], a["go"], a["kind"]) for a in roots if a["selected"]] == [(name, "example_test.go", "example")]
    assert files[("Cargo.toml",)] == (b'[package]\nname = "go2rust-output"\nversion = "0.0.0"\n'
                                     b'edition = "2021"\npublish = false\n')
    crate = files[("src", "lib.rs")]
    normal = b'#[cfg(test)]\n#[cfg(not(all(target_arch="x86_64",target_os="linux")))] compile_error!("Go '
    acceptable = [normal + mode + b' profile requires x86_64 Linux");\n'
                  for mode in (b"binary64", b"floating-point")]
    assert sum(crate.count(rule) for rule in acceptable) == 1
    for rule in acceptable:
        crate = crate.replace(rule, b"")
    [header, *lines] = [line for line in crate.splitlines() if line]
    assert header == (b"#![allow(dead_code, unused_parens, unused_labels, non_snake_case, "
                      b"non_upper_case_globals, unreachable_code)]")
    known = declarations | {b"#[cfg(test)] mod go_example;", b"#[cfg(test)] mod go_native_dim;"}
    lines = [line for line in crate.replace(b"#[cfg(test)]\nmod go_native_dim;",
                                           b"#[cfg(test)] mod go_native_dim;").splitlines() if line][1:]
    assert len(lines) == len(set(lines))
    assert known <= set(lines)
    for x in set(lines) - known:
        m = re.fullmatch(rb"(?:pub(?:\(crate\))? )?mod (go_[a-z0-9_]+);", x)
        assert m
        path = Path("src", m[1].decode() + ".rs")
        assert path.parts in files
        chain.add(path)
    assert sha(files[("src", "go_native_dim.rs")]) == RUNTIME
    profile = json.loads(files[("go2rust-float-profile.json",)])
    assert profile["go_profile"] == "go1.26.3-linux-amd64-v1" and profile["test_only"] is True
    assert "math.Dim" in profile["adapters"]
    return chain, aliases, test



def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--binary", type=Path, required=True)
    p.add_argument("--evidence", type=Path, required=True)
    a = p.parse_args()
    compiler, evidence = a.binary.resolve(strict=True), a.evidence.resolve()
    evidence.mkdir(mode=0o700)
    with tempfile.TemporaryDirectory(prefix="rg-stock-dim-") as tmp:
        work = Path(tmp).resolve()
        cap = Capture(work)
        for n in ("home", "tools", "empty", "tmp"):
            (work / n).mkdir(mode=0o700)
        clean = dict(HOME=str(work / "home"), TMPDIR=str(work / "tmp"), LC_ALL="C")
        host = clean | {"PATH": os.environ["PATH"]}
        go, git = (shutil.which(n, path=host["PATH"]) for n in ("go", "git"))
        assert go and git
        go_env = host | dict(GOENV="off", GOWORK="off", GOTOOLCHAIN="local", GOFLAGS="", GOEXPERIMENT="",
                             GOOS="linux", GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0", GOPROXY="off",
                             GOSUMDB="off", GOTELEMETRY="off", GOMAXPROCS="2",
                             GOCACHE=str(work / "go-cache"), GOMODCACHE=str(work / "go-modcache"))
        direct = clean | {"PATH": str(work / "empty")}
        out, err = cap.run([go, "version"], work, go_env, evidence / "go-version")
        assert not err and out == b"go version go1.26.3 linux/amd64\n"
        out, err = cap.run([go, "env", "GOROOT"], work, go_env, evidence / "go-root")
        assert not err
        root = Path(out.decode().strip()).resolve(strict=True)
        inputs = {n: pin(root / n, h) for n, h in PINS.items()}
        for n, raw in inputs.items():
            cap.keep(evidence / ("stock-" + Path(n).name + ".source"), raw)
        # Use only the provider already installed by the repository toolchain
        # action. Invoking a rustup proxy can install into the private HOME.
        configured = os.environ.get("RUSTUP_HOME")
        rustup = Path(configured) if configured else Path(os.environ["HOME"]) / ".rustup"
        assert rustup.is_absolute()
        sysroot = (rustup / "toolchains" / "1.93.1-x86_64-unknown-linux-gnu").resolve(strict=True)
        sysbin = (sysroot / "bin").resolve(strict=True)
        tools = work / "tools"
        for n in ("rustc", "cargo", "rustdoc"):
            real = (sysbin / n).resolve(strict=True)
            assert real == sysbin / n and real.is_file() and os.access(real, os.X_OK)
            (tools / n).symlink_to(real)
        for n in ("cc", "gcc", "ar", "as", "ld"):
            tool = shutil.which(n, path=host["PATH"])
            assert tool
            (tools / n).symlink_to(Path(tool).resolve(strict=True))
        rust = clean | dict(PATH=str(tools), CARGO_NET_OFFLINE="true", CARGO_BUILD_JOBS="2", CARGO_INCREMENTAL="0")
        assert not shutil.which("go", path=rust["PATH"]) and not shutil.which("go", path=direct["PATH"])
        out, err = cap.run([tools / "rustc", "--print", "sysroot"], work, rust, evidence / "rust-sysroot")
        assert not err and Path(out.decode().strip()).resolve(strict=True) == sysroot
        for n in ("cargo", "rustc"):
            out, err = cap.run([tools / n, "--version"], work, rust, evidence / (n + "-version"))
            assert not err and out.startswith((n + " 1.93.1 ").encode())
        commit, tree = [cap.run([git, "--no-replace-objects", "rev-parse", rev], HERE.parents[1],
                                host, evidence / tag)[0].decode().strip()
                        for rev, tag in (("HEAD", "commit"), ("HEAD^{tree}", "tree"))]
        assert os.environ.get("GITHUB_SHA", commit) == commit
        with compiler.open("rb") as handle:
            digest = hashlib.file_digest(handle, "sha256").hexdigest()
        receipt(cap, evidence / "provenance.json", {"commit": commit, "tree": tree, "compiler_sha256": digest,
                "go_revision": GO_REVISION, "pinned_go_sources": PINS, "append_profile": PROFILE,
                "scope": "one unchanged original stock math ExampleDim; separate binary64 Dim observer"})
        stock_exe = work / "stock-math-native"
        cap.run([go, "test", "-gcflags=all=-d=variablemakethreshold=0", "-p=1", "-c",
                 "-o", stock_exe, "math"], work, go_env, evidence / "stock-go-build")
        pending = {}
        for label in ROOT:
            raw = CONTROL if label == "authored" else inputs["src/math/example_test.go"]
            name, expected = ROOT[label], EXPECT[label]
            assert_original_golden(raw, name, expected)
            proof = evidence / label
            proof.mkdir(mode=0o700)
            cap.keep(proof / "example_test.go.source", raw)
            cap.keep(proof / "expected.stdout", expected)
            module = "example.invalid/native-dim-" + label
            source, emitted, exe = (work / (label + "-" + n) for n in ("source", "emitted", "go"))
            source.mkdir(mode=0o700)
            (source / "go.mod").write_text(f"module {module}\n\ngo 1.26.3\n")
            (source / "stock.go").write_bytes(STUB)
            (source / "example_test.go").write_bytes(raw)
            oracle = stock_exe
            if label == "authored":
                cap.run([go, "test", "-gcflags=all=-d=variablemakethreshold=0", "-p=1",
                         "-c", "-o", exe, "."], source, go_env, proof / "go-build")
                oracle = exe
            out, err = cap.run([oracle, "-test.run", "^" + name + "$", "-test.v", "-test.count=1"],
                               work, direct, proof / "go-default")
            assert not err and re.findall(rb"(?m)^=== RUN   (\w+)$", out) == [name.encode()]
            assert re.findall(rb"(?m)^--- PASS: (\w+) ", out) == [name.encode()]
            if label == "authored":
                exe.unlink()
            cap.run([compiler, "translate", "--source", source, "--package", ".", "--tests", "examples",
                     "--example-root", name, "--append-profile", PROFILE, "--rust-layout", "legacy",
                     "--postprocess", "none", "--out", emitted], work, go_env, proof / "translate")
            frozen = snapshot(emitted)
            archive = proof / "generated"
            restore(archive, frozen)
            assert snapshot(archive) == frozen
            receipt(cap, proof / "generated.json", {"/".join(k): sha(v) for k, v in frozen.items()})
            chain, aliases, test = physical_test(frozen, module, raw, name, expected, SITES[label])
            assert (source / "example_test.go").read_bytes() == raw
            shutil.rmtree(source)
            shutil.rmtree(emitted)
            assert not (source.exists() or emitted.exists() or exe.exists())
            pending[label] = archive, frozen, chain, aliases, test, proof
        stock_exe.unlink()
        for name in ("go-cache", "go-modcache"):
            if (work / name).exists():
                shutil.rmtree(work / name)
        for label, (archive, frozen, chain, aliases, test, proofs) in pending.items():
            for mode in ("debug", "release"):
                target, crate, cargo_home = (work / (label + "-" + mode + "-" + n) for n in ("target", "crate", "cargo"))
                cargo_home.mkdir(mode=0o700)
                restore(crate, frozen)
                proof = proofs / mode
                proof.mkdir(mode=0o700)
                flags = ["--release"] if mode == "release" else []
                out, _ = cap.run([tools / "cargo", "test", "--no-run", "--lib", "--offline", "--locked",
                                  "--message-format=json", *flags], crate,
                                 rust | dict(CARGO_HOME=str(cargo_home), CARGO_TARGET_DIR=str(target)), proof / "build")
                binary, raw, links = linked_test(out, target, mode, crate, frozen, chain, aliases)
                cap.keep(proof / "rustc-dep-info.txt", raw)
                out, err = cap.run([binary, "--list", "--format", "terse"], work, direct, proof / "list")
                assert not err and out == (test + ": test\n").encode()
                out, err = cap.run([binary, "--exact", test, "--test-threads", "1", "--nocapture"], work, direct, proof / "rust")
                assert not err and b"1 passed; 0 failed" in out
                assert re.findall(rb"(?m)^test (.+) \.\.\. ok$", out) == [test.encode()]
                assert snapshot(crate) == snapshot(archive) == frozen
                receipt(cap, proof / "receipt.json", {"root": test, "mode": mode, "exit": 0, "no_go_path": True,
                        "retired_go_working_source": True, "dep_sha256": sha(raw), "linked": links})
        receipt(cap, evidence / "result.json", {"native_and_direct_rust_profiles": "pass",
                "native_modes": ["default"],
                "stock": [ROOT[k] for k in ROOT if k != "authored"], "authored": ROOT["authored"],
                "authored_rows": 21, "claims_whole_math": False, "fixed_cohort_credit": 0})


if __name__ == "__main__":
    main()
