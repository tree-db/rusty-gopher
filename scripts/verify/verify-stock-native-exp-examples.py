#!/usr/bin/env python3
"""Replay unchanged stock Exp/Pow Examples and a distinct native startup control."""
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
    raise SystemExit("native Exp/Pow qualification requires assertions")

HERE = Path(__file__).resolve().parent
BASE = runpy.run_path(str(HERE / "verify-stock-append-float.py"))
Capture, pin = BASE["Capture"], BASE["pin"]
snapshot, restore, linked_test = BASE["snapshot"], BASE["restore"], BASE["linked_test"]
GO_REVISION = "2dc996f71b0ebafb77e64433e58333e049488a3c"
PINS = {
    "LICENSE": "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad",
    "PATENTS": "96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc",
    "src/internal/cpu/cpu.go": "926a074453853ebcd5a16754d716a1a2fa3af30906ae32198cf06b13a8dd911b",
    "src/internal/cpu/cpu_x86.go": "d1071bde37c203929b294beb870c7a3d6d6cb0f3ee2ae45eba3a2b15beb84a50",
    "src/internal/cpu/cpu_x86.s": "ee4dca9916b29475e600d85f71f0dfd134496d153c77d20a643b139cc6e18fed",
    "src/math/abs.go": "9608d0f0e20d941025c2bf268e8541dbecaf7e9b1524e030c390166384a7da96",
    "src/math/bits.go": "eaf5a27831d55da48238beb6a86b08e8ce209cd36a535a24a457f7546ca031f7",
    "src/math/copysign.go": "9d7e6179f8bf2df156b1bd054de7ef12afe26205c1b786e3ec059b1a80284bda",
    "src/math/example_test.go": "7ffe540ede6a96ce2ad442b87eeee1179730893abde72ff2b05c5d2effdbd95b",
    "src/math/exp.go": "75d415ac8eca1afc796cd621b393153ff82d342c24f5b391dfdd6a6e70303f2b",
    "src/math/exp_amd64.go": "4c01fe9e09324bf28d617f81ace0ad03f3bf1cbd72930a772d18762fbffb32a5",
    "src/math/exp_amd64.s": "6b0b9ca5b73d27e457fa3ce283dec9fdbc8411ac3b28afe262059330c32e9980",
    "src/math/exp_asm.go": "152874757ad993e65449015bcc5e7a494c8b5139e6774f89b9c6c43a15414cda",
    "src/math/floor.go": "86315519ca54caa22134e79c02126704a67c00f68dd25ea8289e958278060033",
    "src/math/floor_amd64.s": "73cbaf1ac9f05bb7989a50fc82cce01f6ab20162ba03c8862819416cb2a270fe",
    "src/math/floor_asm.go": "8f537d2f130c98357554f7b7aca14c5dfa89614e76c8a10cfdf0bdfba8056afd",
    "src/math/frexp.go": "5f11ebcb154799d67e2d15c13673c8812557994be6141500edf0358550cffab7",
    "src/math/ldexp.go": "d928bbad23be48527ee0c7255fd9ce5f35b60dc958d60289b5fcdfa8066524b4",
    "src/math/log.go": "d8675d3d9c665ec0db5cc15478c03efb244301bfa1268d02ae1861bf6f2812ab",
    "src/math/log_amd64.s": "5764160fdc45d72cc258a67034fefda930857a34d68d667dbb0bf73fd0e0e88b",
    "src/math/log_asm.go": "92751cae986507de5d497b53d6d5459e84b4afc22e83cdd504e13d99997dfb74",
    "src/math/modf.go": "03f1cdef8c6a368d60a88a90edf5e0b1720f3789a068a6b74b840c28c9bb037d",
    "src/math/pow.go": "848a205994a0a507046a91a02ad4a95172af2fa5f6f11847acb8cb634471b670",
    "src/math/remainder.go": "b86740c9a71e4144feec5e728c13f18b157744151d55eeaada90c9c9f26cefef",
    "src/math/stubs.go": "191ed067c7368ec75c25d1f7298720e14bbe7280230aa4d6ae5f791a77452015",
    "src/math/unsafe.go": "dfe6fe17844c02c370d06d7d7ca824ce167f8dc010ef79b692f4a14fa1ffa896",
    "src/runtime/proc.go": "b0ea864c1dd251cd9146644863ae9126ca57761dff05862dc80ab0799925fec6",
}
PROFILE = "go1.26.3-linux-amd64-v1-heap"
RUNTIMES = {
    "go_ieee_scalar": "9f8ea5f164df71a8ea36023a7590691272152de4f5fe4f0d84e82c9b97a9fe55",
    "go_native_log": "5cfade408f4d43ad15a43d361338167f58a2b416191f7f7188bfcddc57a807ae",
    "go_native_exponential": "0e1f2eb7d7ed7e118d2d7481c040938cde57153cfab8772f7db40f54b9464766"
}
STUB = b"package math\n"
CONTROL = br"""package math_test

import (
	"fmt"
	"math"
)

func Example() {
	fmt.Println(math.Exp(0) == 1, math.Exp(-1000) == 0, math.Exp(-745) == math.SmallestNonzeroFloat64)
	fmt.Println(math.Exp(math.Inf(-1)) == 0, math.Exp(math.Inf(1)) == math.Inf(1), math.IsNaN(math.Exp(math.NaN())))
	fmt.Println(math.Pow(0, 0) == 1, math.Pow(-2, 3) == -8, math.Pow(10, 2) == 100)
	z := 1 / math.Inf(-1)
	fmt.Println(math.Pow(z, -3) == math.Inf(-1), 1/math.Pow(z, 3) == math.Inf(-1))
	fmt.Println(math.IsNaN(math.Pow(-2, 0.5)), math.Pow(4, -0.5) == 0.5, math.Pow(math.NaN(), 0) == 1)
	fmt.Printf("%.12f\n", math.Exp(1))
	fmt.Printf("%.12f\n", math.Pow(10, 0.125))
	// Output:
	// true true true
	// true true true
	// true true true
	// true true
	// true true true
	// 2.718281828459
	// 1.333521432163
}
"""
ROOT = {"stock-exp": "ExampleExp", "stock-pow": "ExamplePow", "authored": "Example"}
EXPECT = {"stock-exp": b"2.72\n7.39\n0.37\n", "stock-pow": b"8.0\n",
          "authored": b"true true true\ntrue true true\ntrue true true\ntrue true\ntrue true true\n"
                      b"2.718281828459\n1.333521432163\n"}
SITES = {"stock-exp": {"exp": 3}, "stock-pow": {"pow": 1}, "authored": {"exp": 7, "pow": 9}}
MODES = {"host-default": "", "forced-split": "cpu.fma=off"}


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
    chain = {Path("src/lib.rs"), Path("src/go_example.rs")} | {Path("src", n + ".rs") for n in RUNTIMES}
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
            actual = re.findall(rb"_g_stock_exp_startup\.([a-z]+)\(", body)
            [prelude] = re.findall(rb"crate::go_native_exponential::ExpStartupMode::capture_example_start\(\)", body)
            assert body.index(prelude) < body.index(b"crate::go_example::run(|| {")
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
    known = declarations | {b"#[cfg(test)] mod go_example;"} | {f"#[cfg(test)] mod {n};".encode() for n in RUNTIMES}
    assert len(lines) == len(set(lines))
    assert known <= set(lines)
    for x in set(lines) - known:
        m = re.fullmatch(rb"(?:pub(?:\(crate\))? )?mod (go_[a-z0-9_]+);", x)
        assert m
        path = Path("src", m[1].decode() + ".rs")
        assert path.parts in files
        chain.add(path)
    assert {n: sha(files[("src", n + ".rs")]) for n in RUNTIMES} == RUNTIMES
    profile = json.loads(files[("go2rust-float-profile.json",)])
    assert profile["go_profile"] == "go1.26.3-linux-amd64-v1" and profile["test_only"] is True
    assert {"math." + op.capitalize() for op in sites} <= set(profile["adapters"])
    return chain, aliases, test



NATIVE_GRID = br"""package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

func main() {
	f, err := os.Open(os.Args[1])
	if err != nil { panic(err) }
	defer f.Close()
	r := bufio.NewScanner(f)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()
	for r.Scan() {
		row := strings.Fields(r.Text())
		if len(row) != 3 { panic("bad numeric grid") }
		xb, xerr := strconv.ParseUint(row[1], 16, 64)
		yb, yerr := strconv.ParseUint(row[2], 16, 64)
		if xerr != nil || yerr != nil { panic("bad numeric input bits") }
		x, y := math.Float64frombits(xb), math.Float64frombits(yb)
		var got float64
		switch row[0] {
		case "E": got = math.Exp(x)
		case "L": got = math.Log(x)
		case "P": got = math.Pow(x, y)
		default: panic("bad numeric operation")
		}
		if math.IsNaN(got) { fmt.Fprintln(out, "nan") } else {
			fmt.Fprintf(out, "%016x\n", math.Float64bits(got))
		}
	}
	if err := r.Err(); err != nil { panic(err) }
}
"""
RUST_GRID = br"""mod go_ieee_scalar;
mod go_native_log;
mod go_native_exponential;

fn main() {
    use std::io::{self, Write};
    let mode = go_native_exponential::ExpStartupMode::capture_example_start();
    let path = std::env::args_os().nth(1).expect("raw grid path");
    let rows = std::fs::read_to_string(path).expect("read raw grid");
    let mut out = io::BufWriter::new(io::stdout().lock());
    for row in rows.lines() {
        let mut fields = row.split_ascii_whitespace();
        let op = fields.next().expect("numeric operation");
        let x = f64::from_bits(u64::from_str_radix(fields.next().expect("x bits"), 16).expect("hex x"));
        let y = f64::from_bits(u64::from_str_radix(fields.next().expect("y bits"), 16).expect("hex y"));
        assert!(fields.next().is_none());
        let got = match op {
            "E" => mode.exp(x),
            "L" => go_native_log::log_amd64(x),
            "P" => mode.pow(x, y),
            _ => panic!("bad numeric operation"),
        };
        if got.is_nan() {
            writeln!(out, "nan").unwrap();
        } else {
            writeln!(out, "{:016x}", got.to_bits()).unwrap();
        }
    }
    out.flush().unwrap();
}
"""


def raw_grid():
    import struct
    def bits(v):
        return struct.unpack(">Q", struct.pack(">d", v))[0]
    values = [0, 0x8000000000000000, 1, 0x8000000000000001, 0x000fffffffffffff, 0x0010000000000000,
              0x7fefffffffffffff, 0xffefffffffffffff, 0x7ff0000000000000, 0xfff0000000000000,
              0x7ff8000000000001, 0xfff8000000000001, 0x7ff0000000000001]
    vals = (-1000.0, -745.1332191019411, -745.133219101941, -745.0, -744.4400719213812,
            -708.3964185322641, -709.0, -1.0, -0.5, -2**-53, 2**-53, 0.5, 1.0,
            1.0000000000000002, 1.414213562373095, 1.4142135623730951, 1.4142135623730954,
            10.0, 709.7827128933839, 709.782712893384, 709.7827128933841, 1000.0)
    edge = values + [bits(v) for v in vals]
    rows = [(op, x, 0) for op in ("E", "L") for x in edge]
    exponents = edge + [bits(float(y)) for y in (-1023, -9, -4, -3, 2, 3, 17, 64, 1024, 2**53, 2**63)]
    rows += [("P", x, y) for x in edge for y in exponents]
    initial = 0x123787AB19
    for _ in range(768):
        initial = (initial * 6364136223846793005 + 1442695040888963407) % (1 << 64)
        rows.append(("E", bits((initial % 1500000) / 1024.0 - 750.0), 0))
        rows.append(("L", initial & ((1 << 63) - 1), 0))
        rows.append(("P", bits((initial % 90000) / 8192.0 + 2**-20), bits((initial % 9000) / 64.0 - 70.0)))
    out = b"".join(f"{op} {x:016x} {y:016x}\n".encode() for op, x, y in rows)
    assert len(out) < 220 * 1024 and len(rows) == len(out.splitlines())
    return out, len(rows)


def stage_native_raw_grid(cap, work, evidence, go, goenv, direct):
    case = evidence / "authored-raw-kernel-grid"
    case.mkdir(mode=0o700)
    rows, count = raw_grid()
    cap.keep(case / "grid.rows", rows)
    cap.keep(case / "native.go.source", NATIVE_GRID)
    cap.keep(case / "witness.rs.source", RUST_GRID)
    source, native = work / "raw-kernel-ref.go", work / "raw-kernel-native"
    source.write_bytes(NATIVE_GRID)
    cap.run([go, "build", "-p=1", "-trimpath", "-o", native, source], work, goenv, case / "native-build")
    expected = {}
    for cpu, gd in MODES.items():
        out, err = cap.run([native, case / "grid.rows"], work, direct | {"GODEBUG": gd}, case / ("native-" + cpu))
        assert not err and len(out.splitlines()) == count
        assert all(re.fullmatch(rb"(?:[a-f0-9]{16}|nan)", x) for x in out.splitlines())
        expected[cpu] = out
    source.unlink()
    native.unlink()
    return case, count, expected


def prove_rust_raw_grid(cap, work, tools, rust, direct, frozen, ready):
    case, count, expected = ready
    children = {n + ".rs": frozen[("src", n + ".rs")] for n in RUNTIMES}
    for name, raw in children.items():
        assert sha(raw) == RUNTIMES[Path(name).stem]
    mapping = {"main.rs": RUST_GRID, **children}
    for mode, level in (("debug", "0"), ("release", "3")):
        folder = work / ("raw-kernel-" + mode)
        folder.mkdir(mode=0o700)
        proof = case / mode
        proof.mkdir(mode=0o700)
        for name, raw in mapping.items():
            (folder / name).write_bytes(raw)
        source, rawdep, result = folder / "main.rs", folder / "probe.d", folder / "probe"
        cap.run([tools / "rustc", "--edition=2021", "-C", "opt-level=" + level,
                 f"--emit=link={result},dep-info={rawdep}", source], folder, rust, proof / "rustc")
        dep = pin(rawdep)
        cap.keep(proof / "rustc-dep-info.txt", dep)
        import shlex
        [paths] = [x.split(": ", 1)[1] for x in dep.decode().replace("\\\n", " ").splitlines()
                   if x.startswith(str(result) + ": ")]
        linked = {}
        for name in shlex.split(paths):
            path = Path(name)
            if not path.is_absolute():
                path = folder / path
            assert path.parent == folder and path.resolve(strict=True) == path
            assert path.name not in linked and path.name in mapping and pin(path) == mapping[path.name]
            linked[path.name] = sha(mapping[path.name])
        assert set(linked) == set(mapping)
        for cpu, gd in MODES.items():
            out, err = cap.run([result, case / "grid.rows"], work, direct | {"GODEBUG": gd}, proof / ("rust-" + cpu))
            assert not err and out == expected[cpu]
        receipt(cap, proof / "receipt.json", {"rows": count, "linked": linked,
                "deps_sha256": sha(dep), "CPU_modes": MODES, "exact_bits_except_nan_class": True})
    changed = sum(a != b for a, b in zip(expected["host-default"].splitlines(),
                                        expected["forced-split"].splitlines()))
    receipt(cap, case / "result.json", {"rows": count, "distinct_modes_rows": changed,
            "native_and_rust_debug_release": True, "original_credit": 0})


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--binary", type=Path, required=True)
    p.add_argument("--evidence", type=Path, required=True)
    a = p.parse_args()
    compiler, evidence = a.binary.resolve(strict=True), a.evidence.resolve()
    evidence.mkdir(mode=0o700)
    with tempfile.TemporaryDirectory(prefix="rg-stock-exp-pow-") as tmp:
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
                "scope": "two unchanged original stock math Exp/Pow Examples; separate exact CPU-snapshot control"})
        pending = {}
        for label in ROOT:
            raw = CONTROL if label == "authored" else inputs["src/math/example_test.go"]
            name, expected = ROOT[label], EXPECT[label]
            assert_original_golden(raw, name, expected)
            proof = evidence / label
            proof.mkdir(mode=0o700)
            cap.keep(proof / "example_test.go.source", raw)
            cap.keep(proof / "expected.stdout", expected)
            module = "example.invalid/native-exp-pow-" + label
            source, emitted, exe = (work / (label + "-" + n) for n in ("source", "emitted", "go"))
            source.mkdir(mode=0o700)
            (source / "go.mod").write_text(f"module {module}\n\ngo 1.26.3\n")
            (source / "stock.go").write_bytes(STUB)
            (source / "example_test.go").write_bytes(raw)
            where, target = (source, ".") if label == "authored" else (work, "math")
            cap.run([go, "test", "-gcflags=all=-d=variablemakethreshold=0", "-p=1", "-c", "-o", exe, target],
                    where, go_env, proof / "go-build")
            for cpu, gd in MODES.items():
                out, err = cap.run([exe, "-test.run", "^" + name + "$", "-test.v", "-test.count=1"],
                                   work, direct | {"GODEBUG": gd}, proof / ("go-" + cpu))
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
        grid_ready = stage_native_raw_grid(cap, work, evidence, go, go_env, direct)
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
                for cpu, gd in MODES.items():
                    out, err = cap.run([binary, "--exact", test, "--test-threads", "1", "--nocapture"],
                                       work, direct | {"GODEBUG": gd}, proof / ("rust-" + cpu))
                    assert not err and b"1 passed; 0 failed" in out
                    assert re.findall(rb"(?m)^test (.+) \.\.\. ok$", out) == [test.encode()]
                    assert snapshot(crate) == snapshot(archive) == frozen
                receipt(cap, proof / "receipt.json", {"root": test, "mode": mode, "exit": 0, "no_go_path": True,
                        "retired_go_working_source": True, "CPU_modes": MODES, "dep_sha256": sha(raw), "linked": links})
        prove_rust_raw_grid(cap, work, tools, rust, direct, pending["authored"][1], grid_ready)
        receipt(cap, evidence / "result.json", {"native_and_direct_rust_profiles": "pass",
                "stock": [ROOT["stock-exp"], ROOT["stock-pow"]], "authored": ROOT["authored"],
                "separate_raw_kernel_grid": True, "fixed_cohort_credit": 0})


if __name__ == "__main__":
    main()
