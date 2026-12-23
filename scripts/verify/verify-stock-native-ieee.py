#!/usr/bin/env python3
"""Qualify unchanged Go math Examples and a separate live IEEE boundary control."""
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
    raise SystemExit("native IEEE qualification requires assertions")

HERE = Path(__file__).resolve().parent
BASE = runpy.run_path(str(HERE / "verify-stock-append-float.py"))
Capture, pin = BASE["Capture"], BASE["pin"]
snapshot, restore, linked_test = BASE["snapshot"], BASE["restore"], BASE["linked_test"]
GO_REVISION = "2dc996f71b0ebafb77e64433e58333e049488a3c"
PINS = {
    "src/math/example_test.go": "7ffe540ede6a96ce2ad442b87eeee1179730893abde72ff2b05c5d2effdbd95b",
    "src/math/abs.go": "9608d0f0e20d941025c2bf268e8541dbecaf7e9b1524e030c390166384a7da96",
    "src/math/bits.go": "eaf5a27831d55da48238beb6a86b08e8ce209cd36a535a24a457f7546ca031f7",
    "src/math/copysign.go": "9d7e6179f8bf2df156b1bd054de7ef12afe26205c1b786e3ec059b1a80284bda",
    "src/math/floor.go": "86315519ca54caa22134e79c02126704a67c00f68dd25ea8289e958278060033",
    "src/math/floor_amd64.s": "73cbaf1ac9f05bb7989a50fc82cce01f6ab20162ba03c8862819416cb2a270fe",
    "src/math/floor_asm.go": "8f537d2f130c98357554f7b7aca14c5dfa89614e76c8a10cfdf0bdfba8056afd",
    "src/math/frexp.go": "5f11ebcb154799d67e2d15c13673c8812557994be6141500edf0358550cffab7",
    "src/math/ldexp.go": "d928bbad23be48527ee0c7255fd9ce5f35b60dc958d60289b5fcdfa8066524b4",
    "src/math/modf.go": "03f1cdef8c6a368d60a88a90edf5e0b1720f3789a068a6b74b840c28c9bb037d",
    "src/math/remainder.go": "b86740c9a71e4144feec5e728c13f18b157744151d55eeaada90c9c9f26cefef",
    "src/math/stubs.go": "191ed067c7368ec75c25d1f7298720e14bbe7280230aa4d6ae5f791a77452015",
    "src/math/unsafe.go": "dfe6fe17844c02c370d06d7d7ca824ce167f8dc010ef79b692f4a14fa1ffa896",
    "LICENSE": "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad",
    "PATENTS": "96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc",
}
PROFILE = "go1.26.3-linux-amd64-v1-heap"
RUNTIME = "9f8ea5f164df71a8ea36023a7590691272152de4f5fe4f0d84e82c9b97a9fe55"
STUB = b"package math\n"
CONTROL = b"""package math_test

import (
	"fmt"
	"math"
)

func Example() {
	z := math.Copysign(0, -1)
	f, e := math.Frexp(z)
	fmt.Println(f == 0, 1/f == math.Inf(-1), e == 0)
	f, e = math.Frexp(math.Ldexp(1, -1074))
	fmt.Println(f == 0.5, e == -1073, math.Ldexp(f, e) == math.SmallestNonzeroFloat64)
	f, e = math.Frexp(math.Inf(-1))
	fmt.Println(f == math.Inf(-1), e == 0)
	v := -2.5
	i, frac := math.Modf(v)
	fmt.Println(i == -2, frac == -0.5)
	v = -2
	i, frac = math.Modf(v)
	fmt.Println(i == -2, frac == 0, 1/frac == math.Inf(-1))
	i, frac = math.Modf(math.Inf(1))
	fmt.Println(i == math.Inf(1), math.IsNaN(frac))
	fmt.Println(math.Ldexp(1, -1075) == 0, 1/math.Ldexp(-1, -1075) == math.Inf(-1))
	fmt.Println(math.Ldexp(1.5, -1075) == math.SmallestNonzeroFloat64,
		math.Ldexp(1.5, -1074) == 2*math.SmallestNonzeroFloat64)
	fmt.Println(math.Ldexp(2, math.MaxInt) == 0, math.Ldexp(0.5, math.MinInt) == math.Inf(1))
	fmt.Println(math.IsNaN(math.Ldexp(math.NaN(), -10000)))
	left := -4.0
	sign := left / 2.0
	rem := math.Remainder(sign, 1)
	copied := false
	if rem == 0 {
		copied = 1/math.Copysign(rem, sign) == math.Inf(-1)
	}
	fmt.Println(copied, math.IsNaN(math.Remainder(math.NaN(), 1)))
	// Output:
	// true true true
	// true true true
	// true true
	// true true
	// true true true
	// true true
	// true true
	// true true
	// true true
	// true
	// true true
}
"""
ROOT = {"stock-copysign": "ExampleCopysign", "stock-modf": "ExampleModf", "authored": "Example"}
EXPECT = {"stock-copysign": b"-3.20\n", "stock-modf": b"3.00, 0.14\n-2.00, -0.71\n",
          "authored": b"true true true\ntrue true true\ntrue true\ntrue true\ntrue true true\n"
                      b"true true\ntrue true\ntrue true\ntrue true\ntrue\ntrue true\n"}
SITES = {"stock-copysign": {"copysign": 1}, "stock-modf": {"modf": 2},
         "authored": {"copysign": 2, "frexp": 3, "ldexp": 9, "modf": 3}}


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
    chain = {Path("src/lib.rs"), Path("src/go_example.rs"), Path("src/go_ieee_scalar.rs")}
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
        assert files[g.parts] == (f'{gate}#[path="../../{mapped.relative_to("src").as_posix()}"] mod {leaf};\n').encode()
        declarations.add(f'{gate}#[path="groups/{tag}/mod.rs"] pub mod {tag};'.encode())
        chain.update((g, mapped))
        aliases[g.parent / "../.." / mapped.relative_to("src")] = mapped
        if kind == "test":
            test = f"{tag}::{leaf}::g_{name}"
            body = files[mapped.parts]
            assert body.startswith(f"// Generated by go2rust. Do not edit.\n#[test]\nfn g_{name}() {{\n".encode())
            actual = re.findall(rb"crate::go_ieee_scalar::([a-z]+)\(", body)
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
    known = declarations | {b"#[cfg(test)] mod go_example;", b"#[cfg(test)] mod go_ieee_scalar;"}
    lines = [line for line in crate.replace(b"#[cfg(test)]\nmod go_ieee_scalar;",
                                           b"#[cfg(test)] mod go_ieee_scalar;").splitlines() if line][1:]
    assert len(lines) == len(set(lines))
    assert known <= set(lines)
    for x in set(lines) - known:
        m = re.fullmatch(rb"(?:pub(?:\(crate\))? )?mod (go_[a-z0-9_]+);", x)
        assert m
        path = Path("src", m[1].decode() + ".rs")
        assert path.parts in files
        chain.add(path)
    assert sha(files[("src", "go_ieee_scalar.rs")]) == RUNTIME
    profile = json.loads(files[("go2rust-float-profile.json",)])
    assert profile["go_profile"] == "go1.26.3-linux-amd64-v1" and profile["test_only"] is True
    assert {"math." + {"copysign": "Copysign", "frexp": "Frexp", "ldexp": "Ldexp", "modf": "Modf"}[op]
            for op in sites} <= set(profile["adapters"])
    return chain, aliases, test



def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--binary", type=Path, required=True)
    p.add_argument("--evidence", type=Path, required=True)
    a = p.parse_args()
    compiler, evidence = a.binary.resolve(strict=True), a.evidence.resolve()
    evidence.mkdir(mode=0o700)
    with tempfile.TemporaryDirectory(prefix="rg-stock-ieee-") as tmp:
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
                "scope": "two unchanged original stock math Examples; separate IEEE boundary control"})
        pending = {}
        for label in ROOT:
            raw = CONTROL if label == "authored" else inputs["src/math/example_test.go"]
            name, expected = ROOT[label], EXPECT[label]
            assert_original_golden(raw, name, expected)
            proof = evidence / label
            proof.mkdir(mode=0o700)
            cap.keep(proof / "example_test.go.source", raw)
            cap.keep(proof / "expected.stdout", expected)
            module = "example.invalid/native-ieee-" + label
            source, emitted, exe = (work / (label + "-" + n) for n in ("source", "emitted", "go"))
            source.mkdir(mode=0o700)
            (source / "go.mod").write_text(f"module {module}\n\ngo 1.26.3\n")
            (source / "stock.go").write_bytes(STUB)
            (source / "example_test.go").write_bytes(raw)
            where, target = (source, ".") if label == "authored" else (work, "math")
            cap.run([go, "test", "-gcflags=all=-d=variablemakethreshold=0", "-p=1", "-c", "-o", exe, target],
                    where, go_env, proof / "go-build")
            out, err = cap.run([exe, "-test.run", "^" + name + "$", "-test.v", "-test.count=1"], work, direct, proof / "go-run")
            assert not err and re.findall(rb"(?m)^=== RUN   (\w+)$", out) == [name.encode()]
            assert re.findall(rb"(?m)^--- PASS: (\w+) ", out) == [name.encode()]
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
                "stock": [ROOT["stock-copysign"], ROOT["stock-modf"]], "authored": ROOT["authored"], "fixed_cohort_credit": 0})


if __name__ == "__main__":
    main()
