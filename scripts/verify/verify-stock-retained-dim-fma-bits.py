#!/usr/bin/env python3
"""Fixed authored raw-bit observations of stock Go Dim/FMA retained values and separate Rust kernels.

No original math test is replaced or credited here; no generated app or
translator runtime is claimed. The first comparison freezes one fixed
Rust operand-order candidate and the actual Go portable symbol, not
a choice of implementation fitted to the observed outputs.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import shlex
import shutil
import stat
import tempfile
import time

if not __debug__:
    raise SystemExit("retained numerical verification requires assertions")

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
BASE = HERE / "verify-stock-binary64-existing.py"
BASE_SHA = "55343c3e285c3d2488a7a7086d6c1c1cc6425ef1fad703c32492113d8c07e6a3"
RUNTIME = ROOT / "internal/compiler/runtime"
KERNEL_SHA = "0ffbae429688addcf778826af3e06619ec4d07bd466cd33be9b47f5e6fd9bc2d"
FINITE_KERNEL_SHA = "e4a8f91fe3de2fa5333b9056a4e578af22e2d69eb7c241cfd4a430d70f53b0ea"
STOCK_PINS = {
    "LICENSE": "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad",
    "PATENTS": "96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc",
    "src/math/dim.go": "d9861a32bf027b42a280c161ef764794c8437ec028706e8db316bcf56cd023e0",
    "src/math/fma.go": "e73845c65d1cfc98669fe58d2af47269727d41b554475056f66c41a4f21d0669",
    "src/math/bits.go": "eaf5a27831d55da48238beb6a86b08e8ce209cd36a535a24a457f7546ca031f7",
    "src/math/const.go": "859fedd369b0359b356ee4c54345a8d528e8a19f69c2eb93e7256a073689fe5c",
    "src/math/unsafe.go": "dfe6fe17844c02c370d06d7d7ca824ce167f8dc010ef79b692f4a14fa1ffa896",
    "src/math/bits/bits.go": "694e0114bda396589e8c993a3d7880a0b461da23ee64c272929a3a5b69c2acf2",
    "src/cmd/compile/internal/amd64/ssa.go": "ec36daa5c90a20e71c7dcfb3ff866fc7459cf9ea23579a73ac3de3aa08aed862",
    "src/cmd/compile/internal/ssa/_gen/AMD64.rules": "ec81165464b683213b377da1c6b9be24abc630c463894b10196a77de8d970571",
    "src/cmd/compile/internal/ssagen/intrinsics.go": "009eb448d5738f4c3bd8e7de927563f4c2c848d9d969f11c23b08c3905aae99e",
    "src/internal/cpu/cpu_x86.go": "d1071bde37c203929b294beb870c7a3d6d6cb0f3ee2ae45eba3a2b15beb84a50",
}

# The sequence is intentionally fixed before either executable is built.
VALUES = (
    0x0000000000000000, 0x8000000000000000,
    0x3ff0000000000000, 0xbff0000000000000,
    0x0000000000000001, 0x8000000000000001,
    0x7fefffffffffffff, 0xffefffffffffffff,
    0x7ff0000000000000, 0xfff0000000000000,
    0x7ff8000000000001, 0xfff8000000000002,
    0x7ff0000000000001, 0xfff0000000000002,
)
EXTRA_DIM = (
    (0x0010000000000000, 0x000fffffffffffff),
    (0x000fffffffffffff, 0x0010000000000000),
    (0x3ff0000000000001, 0x3ff0000000000000),
    (0x3ff0000000000000, 0x3ff0000000000001),
)
EXTRA_FMA = (
    (0x3ff0000000000001, 0x3ff0000000000001, 0xbff0000000000002),
    (0x3fefffffffffffff, 0x3ff0000000000001, 0xbff0000000000000),
    (0x0010000000000000, 0x3ca0000000000000, 0x0000000000000000),
    (0x8010000000000000, 0x3ca0000000000000, 0x0000000000000000),
    (0x0010000000000000, 0x3ca0000000000000, 0x0000000000000001),
    (0x7fefffffffffffff, 0x3ff0000000000001, 0xffefffffffffffff),
    (0xffefffffffffffff, 0x3ff0000000000001, 0x7fefffffffffffff),
    (0x3ff0000000000001, 0xbff0000000000001, 0x3ff0000000000002),
)


def sha(data):
    return hashlib.sha256(data).hexdigest()


def verify_base():
    st = BASE.lstat()
    assert stat.S_ISREG(st.st_mode) and st.st_nlink == 1 and 0 < st.st_size <= 128 * 1024
    assert sha(BASE.read_bytes()) == BASE_SHA
    # This exact helper itself pins the transitive offline replay helpers
    # and provides the live-capped ProcessSessions adapter and GOROOT/toolchain proof.
    return runpy.run_path(str(BASE))


def matrix():
    rows = [("D", a, b) for a in VALUES for b in VALUES]
    rows.extend(("D", a, b) for a, b in EXTRA_DIM)
    rows.extend(("F", a, b, z) for a in VALUES for b in VALUES for z in VALUES)
    rows.extend(("F", a, b, z) for a, b, z in EXTRA_FMA)
    assert len(rows) == 2952 and len(set(rows)) == len(rows)
    return rows


def raw_sources():
    values = ", ".join(f"0x{x:016x}" for x in VALUES)
    extra_go_dim = ", ".join("{" + ", ".join(f"0x{x:016x}" for x in row) + "}" for row in EXTRA_DIM)
    extra_go_fma = ", ".join("{" + ", ".join(f"0x{x:016x}" for x in row) + "}" for row in EXTRA_FMA)
    go = """package main

import ("fmt"; "math")

type dimFn func(float64, float64) float64
type fmaFn func(float64, float64, float64) float64
var dimSlot dimFn = math.Dim
var fmaSlot fmaFn = math.FMA

//go:noinline
func invokeDim(f dimFn, x, y float64) float64 { return f(x, y) }

//go:noinline
func invokeFMA(f fmaFn, x, y, z float64) float64 { return f(x, y, z) }

var values = [...]uint64{VALUES}
var extraDim = [...][2]uint64{EXTRA_DIM}
var extraFMA = [...][3]uint64{EXTRA_FMA}

func dim(a, b uint64) {
    v := invokeDim(dimSlot, math.Float64frombits(a), math.Float64frombits(b))
    fmt.Printf("D %016x %016x %016x\\n", a, b, math.Float64bits(v))
}
func fma(a, b, z uint64) {
    v := invokeFMA(fmaSlot, math.Float64frombits(a), math.Float64frombits(b), math.Float64frombits(z))
    fmt.Printf("F %016x %016x %016x %016x\\n", a, b, z, math.Float64bits(v))
}
func main() {
    for _, a := range values { for _, b := range values { dim(a, b) } }
    for _, r := range extraDim { dim(r[0], r[1]) }
    for _, a := range values { for _, b := range values { for _, z := range values { fma(a, b, z) } } }
    for _, r := range extraFMA { fma(r[0], r[1], r[2]) }
}
"""
    go = go.replace("VALUES", values).replace("EXTRA_DIM", extra_go_dim).replace("EXTRA_FMA", extra_go_fma)
    extra_rs_dim = ", ".join("[" + ", ".join(f"0x{x:016x}" for x in row) + "]" for row in EXTRA_DIM)
    extra_rs_fma = ", ".join("[" + ", ".join(f"0x{x:016x}" for x in row) + "]" for row in EXTRA_FMA)
    rust = """mod go_native_mod_fma;
mod go_native_retained_dim_fma;

const VALUES: [u64; 14] = [VALUES_LITERAL];
const EXTRA_DIM: [[u64; 2]; 4] = [EXTRA_DIM_LITERAL];
const EXTRA_FMA: [[u64; 3]; 8] = [EXTRA_FMA_LITERAL];

#[inline(never)]
fn invoke_dim(f: fn(f64, f64) -> f64, x: f64, y: f64) -> f64 { f(x, y) }
#[inline(never)]
fn invoke_fma(f: fn(f64, f64, f64) -> f64, x: f64, y: f64, z: f64) -> f64 { f(x, y, z) }
fn dim(a: u64, b: u64) {
    let v = invoke_dim(go_native_retained_dim_fma::dim, f64::from_bits(a), f64::from_bits(b));
    println!("D {:016x} {:016x} {:016x}", a, b, v.to_bits());
}
fn fma(a: u64, b: u64, z: u64) {
    let v = invoke_fma(go_native_retained_dim_fma::fma, f64::from_bits(a), f64::from_bits(b), f64::from_bits(z));
    println!("F {:016x} {:016x} {:016x} {:016x}", a, b, z, v.to_bits());
}
fn main() {
    for a in VALUES { for b in VALUES { dim(a,b); } }
    for r in EXTRA_DIM { dim(r[0],r[1]); }
    for a in VALUES { for b in VALUES { for z in VALUES { fma(a,b,z); } } }
    for r in EXTRA_FMA { fma(r[0],r[1],r[2]); }
}
"""
    rust = rust.replace("VALUES_LITERAL", values).replace("EXTRA_DIM_LITERAL", extra_rs_dim).replace("EXTRA_FMA_LITERAL", extra_rs_fma)
    return go.encode(), rust.encode()


def output_rows(raw, rows):
    assert raw.endswith(b"\n") and len(raw) < 240 * 1024
    lines = raw.splitlines()
    assert len(lines) == len(rows)
    values = []
    for line, expected in zip(lines, rows):
        cols = line.split(b" ")
        assert cols[0] == expected[0].encode() and len(cols) == len(expected) + 1
        assert all(re.fullmatch(rb"[0-9a-f]{16}", col) for col in cols[1:])
        assert tuple(int(col, 16) for col in cols[1:-1]) == expected[1:]
        values.append(int(cols[-1], 16))
    return values


def symbol_receipt(raw):
    # Preserve the entire actual disassembly as raw captured command output.
    # This structural check does not choose an operand-order candidate from it.
    matches = list(re.finditer(rb"(?m)^TEXT ([^(\s]+)\(SB\)[^\n]*$", raw))
    bodies = {m.group(1).decode(): raw[m.end():matches[i+1].start() if i+1<len(matches) else len(raw)]
              for i,m in enumerate(matches)}
    assert len(matches) == len(bodies) == 4 and set(bodies) == {
        "math.Dim", "math.FMA", "main.invokeDim", "main.invokeFMA"}
    for key in ("main.invokeDim", "main.invokeFMA"):
        body = bodies[key]
        indirect = re.findall(rb"(?m)^.*\bCALL\s+(?:AX|BX|CX|DX|SI|DI|R(?:8|9|1[0-5]))\s*$", body)
        assert len(indirect) == 1 and not re.search(rb"\bCALL\s+math\.(?:Dim|FMA)\(SB\)", body)
    ops = {}
    for name, wanted in (("math.Dim", ("SUBSD",)), ("math.FMA", ("MULSD", "ADDSD"))):
        body = bodies[name]
        ops[name] = {}
        for op in wanted:
            lines = re.findall(rb"(?m)^.*\b" + op.encode() + rb"\b.*$", body)
            assert lines, (name, op)
            ops[name][op] = [line.decode() for line in lines]
    assert not re.search(rb"\bVFMADD", bodies["math.FMA"])
    return ops


def executable_sha(path):
    with os.fdopen(os.open(path, os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK), "rb") as stream:
        before = os.fstat(stream.fileno())
        assert stat.S_ISREG(before.st_mode) and before.st_nlink == 1 and 0 < before.st_size <= 16 * 1024 * 1024
        result = hashlib.file_digest(stream, "sha256").hexdigest()
        after = os.fstat(stream.fileno())
        assert (before.st_dev, before.st_ino, before.st_size, before.st_mtime_ns) == (
            after.st_dev, after.st_ino, after.st_size, after.st_mtime_ns)
        return result


def mismatch(rows, expected, got):
    indices = [i for i,(a,b) in enumerate(zip(expected, got)) if a != b]
    return {"count": len(indices), "first": [
        {"row": rows[i][0], "input": [f"{x:016x}" for x in rows[i][1:]],
         "go_bits": f"{expected[i]:016x}", "rust_bits": f"{got[i]:016x}"}
        for i in indices[:12]]}


def qualify(opt, sessions, base):
    cap_type, pin, direct_dep_rule = (base[x] for x in ("Capture", "pin", "direct_dep_rule"))
    out = opt.evidence
    rows = matrix()
    with tempfile.TemporaryDirectory(prefix="rg-retained-math-bits-") as tmp:
        work = Path(tmp).resolve()
        for name in ("home", "tmp", "tools", "empty"):
            (work / name).mkdir(mode=0o700)
        cap = cap_type(work, sessions)
        go, go_env, stock, rust, clean, identity = base["stock_environment"](cap, work, out)
        for name, digest in STOCK_PINS.items():
            body = pin(stock / name, digest)
            cap.keep(out / ("stock-" + name.replace("/", "_") + ".source"), body)
        values = "".join(row[0] + " " + " ".join(f"{v:016x}" for v in row[1:]) + "\n" for row in rows).encode()
        cap.keep(out / "fixed-inputs.tsv", values)

        native_source, rust_source = raw_sources()
        native_file, native = work / "witness.go", work / "witness-go"
        native_file.write_bytes(native_source)
        cap.keep(out / "witness.go.source", native_source)
        cap.run([go, "build", "-p=1", "-gcflags=all=-d=variablemakethreshold=0",
                 "-trimpath", "-buildvcs=false", "-o", native, native_file],
                work, go_env, out / "native-build")
        assert pin(native_file, sha(native_source)) == native_source
        native_hash = executable_sha(native)
        objdump, err = cap.run([go, "tool", "objdump", "-s", r"^(math\.(Dim|FMA)|main\.invoke(Dim|FMA))$", native],
                               work, go_env, out / "actual-go-symbols")
        assert not err
        ops = symbol_receipt(objdump)
        assert not shutil.which("go", path=clean["PATH"])
        expected = {}
        for label, debug in (("go-default", ""), ("go-fma-off", "cpu.fma=off")):
            result, err = cap.run([native], work, clean | {"GODEBUG": debug}, out / label)
            assert not err and executable_sha(native) == native_hash
            expected[label] = output_rows(result, rows)

        rust_root = work / "rust-src"
        rust_root.mkdir(mode=0o700)
        frozen = {
            "witness.rs": rust_source,
            "go_native_mod_fma.rs": pin(RUNTIME / "go_native_mod_fma.rs", FINITE_KERNEL_SHA),
            "go_native_retained_dim_fma.rs": pin(RUNTIME / "go_native_retained_dim_fma.rs", KERNEL_SHA),
        }
        for name, raw in frozen.items():
            (rust_root / name).write_bytes(raw)
            cap.keep(out / (name + ".source"), raw)
        profiles = {}
        for mode, level in (("debug", "0"), ("release", "3")):
            proof = out / mode
            proof.mkdir(mode=0o700)
            binary, dep_path = work / ("witness-rust-" + mode), work / ("witness-rust-" + mode + ".d")
            cap.run([work / "tools/rustc", "--edition=2021", "--crate-name", "retained_scalar_bits",
                     "-Awarnings", "-C", "opt-level=" + level,
                     f"--emit=dep-info={dep_path},link={binary}", rust_root / "witness.rs"],
                    rust_root, rust, proof / "build")
            dep = pin(dep_path)
            cap.keep(proof / "rustc-dep-info.txt", dep)
            linked = {}
            for token in shlex.split(direct_dep_rule(dep, dep_path)):
                physical = Path(token)
                physical = physical if physical.is_absolute() else rust_root / physical
                item = physical.resolve(strict=True)
                assert item.parent == rust_root and item.name in frozen and item.name not in linked
                assert pin(item, sha(frozen[item.name])) == frozen[item.name]
                linked[item.name] = sha(frozen[item.name])
            assert set(linked) == set(frozen)
            runtime_hash = executable_sha(binary)
            raw, err = cap.run([binary], rust_root, clean, proof / "rust-bits")
            assert not err and executable_sha(binary) == runtime_hash
            got = output_rows(raw, rows)
            profiles[mode] = {"linked": linked, "go_free": True,
                              "executable_sha256": runtime_hash, "dep_info_target": str(dep_path),
                              "stdout_sha256": sha(raw),
                              "differences": {label: mismatch(rows, exp, got) for label, exp in expected.items()}}
        receipt = {"head": identity[0], "tree": identity[1], "scope": "authored fixed retained stock bit witness",
                   "stock_revision": base["GOREV"], "native_go_executable_sha256": native_hash,
                   "source_pins": STOCK_PINS, "native_symbol_sha256": sha(objdump), "native_scalar_instructions": ops,
                   "fixed_dim_rows": len(VALUES)**2 + len(EXTRA_DIM), "fixed_fma_rows": len(VALUES)**3 + len(EXTRA_FMA),
                   "go_mode_equal": expected["go-default"] == expected["go-fma-off"],
                   "rust_profiles": profiles, "actual_original_test_credit": False,
                   "translator_runtime": False, "whole_app": False}
        base["write_json"](cap, out / "result.json", receipt)
        assert receipt["go_mode_equal"] and all(
            d["count"] == 0 for profile in profiles.values() for d in profile["differences"].values())


def main():
    cli = argparse.ArgumentParser(description=__doc__)
    cli.add_argument("--evidence", required=True, type=Path)
    cli.add_argument("--cleanup-marker", required=True, type=Path)
    opt = cli.parse_args()
    assert opt.evidence == opt.evidence.absolute() and not opt.evidence.exists()
    assert opt.cleanup_marker == opt.cleanup_marker.absolute()
    assert opt.cleanup_marker.parent.resolve(strict=True) == opt.cleanup_marker.parent
    assert opt.cleanup_marker.parent != opt.evidence and opt.evidence not in opt.cleanup_marker.parents
    assert not opt.cleanup_marker.exists() and not opt.cleanup_marker.is_symlink()
    base = verify_base()
    custody = base["custody"]
    opt.evidence.mkdir(mode=0o700)
    def owned(opt, sessions):
        sessions.deadline = min(sessions.deadline, time.monotonic() + 330)
        try:
            qualify(opt, sessions, base)
        except BaseException:
            custody["record"](opt.evidence, "status.json", {"all_proofs_passed": False})
            raise
        else:
            custody["record"](opt.evidence, "status.json", {"all_proofs_passed": True})
    custody["replay_with_custody"](opt, owned)


if __name__ == "__main__":
    main()
