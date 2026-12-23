#!/usr/bin/env python3
"""Replay fourteen unchanged stock math Examples and a separate raw bit grid."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import random
import re
import runpy
import shutil
import stat
import struct
import tempfile

if not __debug__:
    raise SystemExit("qualification assertions must be enabled")

HERE = Path(__file__).resolve().parent
REPO = HERE.parents[1]
ROOTS = ("ExampleAcos", "ExampleAcosh", "ExampleAsin", "ExampleAsinh", "ExampleAtan", "ExampleAtan2",
         "ExampleAtanh", "ExampleCbrt", "ExampleCos", "ExampleExp2", "ExampleExpm1", "ExampleSin", "ExampleSincos", "ExampleTan")
NATIVE_ONLY = ("TestAcosh", "TestAsinh", "TestAtanh", "TestCbrt", "TestExp2", "TestExpm1", "TestLog1p")
INVERSE = {"Acos", "Asin", "Atan", "Atan2"}
LOG_NEAR = {"Acosh", "Asinh"}
NEAR = {"Atanh", "Cbrt", "Expm1", "Log1p"} | LOG_NEAR
MODULE = "example.invalid/stock-go-trig"
PROFILE = "go1.26.3-linux-amd64-v1-heap"
STOCK_LOG_RUNTIME = "5cfade408f4d43ad15a43d361338167f58a2b416191f7f7188bfcddc57a807ae"
SOURCE = "example_test.go"
STUB = b"package math\n"
ROOT_RE = "^(" + "|".join(ROOTS) + ")$"
GO_COMMIT = "2dc996f71b0ebafb77e64433e58333e049488a3c"
HELPER_PINS = {
    "verify-stock-sort-ints-example.py": "081928903d81bf018e879a05122fb844a7ae60fa6f9607bf1502afd515385fc8",
    "verify-stock-immediate-fresh-receiver.py": "9507669c772c0201b00a08506b61579b58c9701664a4c416ebbed833394a5889",
    "verify-stock-slices-index.py": "74900a6e35245bd4eef89696f9d7ca8b315d030098752c072645c32bcff411f4",
    "verify-zero-channel.py": "e02091a053ea22dcf7922fa2a1c0881116ef28b016933bf929984e1f95533350",
    "verify-gbe-original-builtins.py": "7c40e8407cf0afe5203394c20428272dd3949fa76225282a338dd55b70eba88c",
}
STOCK = {
    "src/math/all_test.go": "2f41152dfdfbb35f8a043198294f6dc6132f0c028063b85475b03a47e2ef4dfe",
    "src/math/expm1.go": "b05c184f92e2e4bdfb09eb34e6d2474fe4570a4eaf5eb1e128d2b6904908d63c",
    "src/math/log1p.go": "10cb153951ada1c8c5ed3897caded00d90a7314c0640812847c3064a0c5f4b06",
    "src/math/atanh.go": "2afbcd791957596e7af481c3d23640f15e2d1149d8ed70fc108ddd1d5ab79430",
    "src/math/asinh.go": "7bd3753d8bb94eb86682c9215c6266efccd75a66701aad16fc94d9fbfb89ccb1",
    "src/math/acosh.go": "e1b20885bef3ccb7763ae868d23120194cf38faef70f1af45d2870ccb1a00140",
    "src/math/cbrt.go": "de08f8225477bd143bd5318c5f46b7e26bdb008db8e4d174c6130e751e66e335",
    "src/math/exp.go": "75d415ac8eca1afc796cd621b393153ff82d342c24f5b391dfdd6a6e70303f2b",
    "src/math/exp2_noasm.go": "199345cbae2f94fed9a9a2160d8e1a15389daa958ae92621c6adab22208e114a",
    "src/math/ldexp.go": "d928bbad23be48527ee0c7255fd9ce5f35b60dc958d60289b5fcdfa8066524b4",
    "src/math/log.go": "d8675d3d9c665ec0db5cc15478c03efb244301bfa1268d02ae1861bf6f2812ab",
    "src/math/log_asm.go": "92751cae986507de5d497b53d6d5459e84b4afc22e83cdd504e13d99997dfb74",
    "src/math/log_amd64.s": "5764160fdc45d72cc258a67034fefda930857a34d68d667dbb0bf73fd0e0e88b",
    "src/math/asin.go": "846e55289485807288cf67f40a20c7f16c246dd831a784fec3e88e7af9c96a4c",
    "src/math/atan.go": "777b61ebf72d42b754004fe6a5e9a4ac7fb85fb95cd5e6fef396540ce6c42ee1",
    "src/math/atan2.go": "5a928623ed08c894f79463e5941671cf889b925c1d44eb69842f4cb5fa65406e",
    "src/math/sqrt.go": "c7e036d1511bea94992014f9b8c9259e5737c385cdd5135db9092369250d4a94",
    "src/math/copysign.go": "9d7e6179f8bf2df156b1bd054de7ef12afe26205c1b786e3ec059b1a80284bda",
    "src/cmd/compile/internal/ssagen/intrinsics.go": "009eb448d5738f4c3bd8e7de927563f4c2c848d9d969f11c23b08c3905aae99e",
    "src/cmd/compile/internal/ssa/_gen/AMD64.rules": "ec81165464b683213b377da1c6b9be24abc630c463894b10196a77de8d970571",
    "src/math/example_test.go": "7ffe540ede6a96ce2ad442b87eeee1179730893abde72ff2b05c5d2effdbd95b",
    "src/math/sin.go": "913640c10f5093e8cdaafa1ebebbf5175b5a156bdc0fa89d77350dd4dad3be9b",
    "src/math/sincos.go": "d1a9614979455110d808aa194fa6e2451cbfe837b11584311fbb356a664a52e5",
    "src/math/tan.go": "b1a549f6d267acf37399b29827ecc4cc152cfb655d8a2ed6dfe56a67e58f8e60",
    "src/math/trig_reduce.go": "fa54b4e9e792707630cd402f19e742ba23c574dc6255867a395e737494a61595",
    "src/math/stubs.go": "191ed067c7368ec75c25d1f7298720e14bbe7280230aa4d6ae5f791a77452015",
    "src/math/bits.go": "eaf5a27831d55da48238beb6a86b08e8ce209cd36a535a24a457f7546ca031f7",
    "src/math/bits/bits.go": "694e0114bda396589e8c993a3d7880a0b461da23ee64c272929a3a5b69c2acf2",
    "src/math/const.go": "859fedd369b0359b356ee4c54345a8d528e8a19f69c2eb93e7256a073689fe5c",
    "src/math/unsafe.go": "dfe6fe17844c02c370d06d7d7ca824ce167f8dc010ef79b692f4a14fa1ffa896",
    "LICENSE": "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad",
}
GO_WITNESS = "stock-trig-bits.go.txt"
RS_WITNESS = "stock-trig-bits.rs.txt"
WITNESS_PINS = {
    GO_WITNESS: "232215baa76bbf99cc7861cb14d03af35f3a5c35d8166fad64656ece944e972e",
    RS_WITNESS: "4583a8f4629d4e68468c0e8d1b380206083407fb455bc0145b8571236e94ac77",
}


def sha(data):
    return hashlib.sha256(data).hexdigest()


for filename, digest in HELPER_PINS.items():
    helper = HERE / filename
    assert not helper.is_symlink() and sha(helper.read_bytes()) == digest
scope = runpy.run_path(str(HERE / "verify-stock-sort-ints-example.py"))
support = runpy.run_path(str(HERE / "verify-stock-immediate-fresh-receiver.py"))
Capture, pin_input, write_json = (support[k] for k in ("Capture", "pin_input", "write_json"))
read_sources, archive_project, exact_binary, lexical_deps, regular_dep_info = (
    scope[k] for k in ("read_project", "archive_project", "exact_binary",
                       "lexical_linked_dependencies", "regular_dep_info")
)


def read_project(crate):
    # The inherited bounded reader intentionally ignores general ancillary
    # directories. Keep this one exact generated redistribution notice as
    # an additional separately pinned regular file in every frozen copy.
    files = read_sources(crate)
    directory = crate / "licenses"
    assert stat.S_ISDIR(directory.lstat().st_mode) and directory.resolve(strict=True) == directory
    notices = {
        "GO-STOCK-TRIG.txt": "c0a2e4830caa8fef514b3f10507248c81ae863435acde2e6ac1e114ba328ea9e",
        "GO-STOCK-EXP2.txt": "75de0e314024e3008ad5c1725f6b99dfce9fb748433d00d4574a625d31c8cbad",
        "GO-STOCK-NEAR-ZERO.txt": "649d080af4d4563055d9daabe9ed7fe0b72e5bb8650835d6131fb6c02fa48f65",
    }
    assert {entry.name for entry in directory.iterdir()} == set(notices)
    for name, digest in notices.items():
        key = ("licenses", name)
        files[key] = pin_input(crate.joinpath(*key), digest)
    return files


def binary_hash(path):
    before_path = path.lstat()
    assert stat.S_ISREG(before_path.st_mode) and before_path.st_nlink == 1
    with path.open("rb") as f:
        before = os.fstat(f.fileno())
        assert stat.S_ISREG(before.st_mode) and 0 < before.st_size < 64 * 1024 * 1024
        assert support["identity"](before_path) == support["identity"](before)
        out = hashlib.file_digest(f, "sha256").hexdigest()
        assert support["identity"](before) == support["identity"](os.fstat(f.fileno()))
        assert os.path.samefile(path, f.fileno())
        return out


def stock_inputs(root):
    return {relative: pin_input(root / relative, digest) for relative, digest in STOCK.items()}


def check_examples(original):
    names = [x.decode() for x in re.findall(rb"(?m)^func (Example\w+)\(\) \{$", original)]
    assert len(names) == len(set(names)) and set(ROOTS) < set(names)
    for name in ROOTS:
        [body] = re.findall(rb"(?ms)^func " + name.encode() + rb"\(\) \{\n(.*?)^\}$", original)
        assert body.count(b"fmt.Printf(") == (2 if name in {"ExampleCbrt", "ExampleExp2", "ExampleExpm1"} else 1)
        assert b"math." + name[7:].encode() + b"(" in body
        if name == "ExampleExpm1":
            assert body.endswith(b"\t// Output:\n\t// 0.010050\n\t// -0.632121\n")
        elif name == "ExampleCbrt":
            assert body.endswith(b"\t// Output:\n\t// 2.00\n\t// 3.00\n")
        elif name == "ExampleExp2":
            assert body.endswith(b"\t// Output:\n\t// 2.00\n\t// 0.12\n")
        else:
            expected = {"ExampleSincos": b"0.00, 1.00"}.get(name, b"0.00")
            assert body.endswith(b"\t// Output: " + expected + b"\n")
    return names


def mapped(frozen, original, all_roots):
    m = json.loads(frozen[("go2rust-manifest.json",)])
    s = json.loads(frozen[("go2rust-test-selection.json",)])
    ep = MODULE + "_test [" + MODULE + ".test]"
    assert m["schema"] == "go2rust-manifest/v1" and m["test_only_packages"] == [ep]
    assert (s["schema"], s["package"], s["mode"]) == ("go2rust-test-selection/v1", MODULE, "examples")
    assert sorted((r["kind"], r["name"], r["go"], r["package"], r["selected"]) for r in s["roots"]) == sorted(
        ("example", n, SOURCE, ep, n in ROOTS) for n in all_roots
    )
    rows = {r["go"]: r for r in m["files"]}
    expected = {
        SOURCE: (ep, "test", sha(original), "src/ported/example_test.rs"),
        "stock.go": (MODULE, "production", sha(STUB), "src/ported/stock.rs"),
    }
    assert len(m["files"]) == 2 and rows.keys() == expected.keys()
    for file, (pkg, role, digest, rs) in expected.items():
        row = rows[file]
        assert (row["package"], row["role"], row["sha256"], row["rust"]) == (pkg, role, digest, rs)
    assert frozen[("src", "ported", "stock.rs")] == b"// Generated by go2rust. Do not edit.\n"
    top_p, test_p = "p_" + sha(MODULE.encode())[:16], "p_" + sha(ep.encode())[:16]
    top_f, test_f = "f_" + sha(b"stock.go")[:16], "f_" + sha(SOURCE.encode())[:16]
    entry, runtime = Path("src/lib.rs"), Path("src/go_native_trig.rs")
    pgroup, tgroup = Path("src/groups", top_p, "mod.rs"), Path("src/groups", test_p, "mod.rs")
    pl, tl = Path("src/ported/stock.rs"), Path("src/ported/example_test.rs")
    lines = frozen[entry.parts].splitlines()
    assert f'#[path="groups/{top_p}/mod.rs"] pub mod {top_p};'.encode() in lines
    assert f'#[cfg(test)] #[path="groups/{test_p}/mod.rs"] pub mod {test_p};'.encode() in lines
    for runtime_name in ("go_native_trig", "go_native_near_zero", "go_native_log", "go_ieee_scalar", "go_native_exp2"):
        i = lines.index(f"mod {runtime_name};".encode())
        assert lines[i - 1] == b"#[cfg(test)]"
    assert frozen[pgroup.parts] == f'#[path="../../ported/stock.rs"] mod {top_f};\n'.encode()
    assert frozen[tgroup.parts] == f'#[cfg(test)] #[path="../../ported/example_test.rs"] mod {test_f};\n'.encode()
    leaf = frozen[tl.parts]
    assert sha(frozen[("src", "go_native_log.rs")]) == STOCK_LOG_RUNTIME
    assert leaf.count(b", crate::go_native_log::log_amd64)") == len(LOG_NEAR)
    assert sorted(re.findall(rb"(?m)^#\[test\]\nfn g_(Example\w+)\(\) \{$", leaf)) == sorted(n.encode() for n in ROOTS)
    profile = json.loads(frozen[("go2rust-float-profile.json",)])
    assert profile["go_profile"] == "go1.26.3-linux-amd64-v1" and profile.get("test_only") is True
    assert not profile.get("host_trig_not_go_bit_identical")
    for name in ROOTS:
        n = name[7:]
        module_name = (b"go_native_exp2" if n == "Exp2" else
                       b"go_native_near_zero" if n in NEAR else b"go_native_trig")
        count = 2 if n in {"Cbrt", "Exp2", "Expm1"} else 1
        assert leaf.count(b"crate::" + module_name + b"::" + n.lower().encode() + b"(") == count
        kind = ("kernel with stock Ldexp" if n == "Exp2" else
                "bit-seeded cube-root refinement" if n == "Cbrt" else
                "inverse hyperbolic kernel with Log and Log1p" if n in LOG_NEAR else
                "cancellation-stable kernel" if n in NEAR else
                "inverse trigonometric kernel" if n in INVERSE else "split/large argument reduction")
        assert profile["adapters"].count(f"math.{n} (pinned Go {kind})") == 1
    notice = frozen[("licenses", "GO-STOCK-TRIG.txt")]
    assert notice.startswith(b"Copyright 2009 The Go Authors.") and b"Stephen L. Moshier" in notice
    required = {entry, pgroup, tgroup, pl, tl, runtime, Path("src/go_native_near_zero.rs"), Path("src/go_native_log.rs"),
                Path("src/go_string.rs"), Path("src/go_example.rs")}
    for line in lines:
        declared = re.fullmatch(rb"(?:pub(?:\(crate\))? )?mod (go_[a-z0-9_]+);", line.strip())
        if declared:
            required.add(Path("src", declared[1].decode() + ".rs"))
    assert all(p.parts in frozen for p in required)
    # The shared executable binder takes the physical crate entry first.
    # Sorting the dependency set alone puts a runtime file before lib.rs.
    chain = (entry, *sorted(required - {entry}))
    return chain, ((pgroup, pl), (tgroup, tl)), {n: f"{test_p}::{test_f}::g_{n}" for n in ROOTS}


def bits_grid():
    # Both sides of the split/large reduction threshold, each large-table
    # word boundary and its neighbors, standard signed exceptional encodings,
    # subnormals and ordinary seeded finite exponents. No network or faults.
    words = {
        0, 1, 0x000fffffffffffff, 0x0010000000000000, 0x3ff0000000000000,
        0x3ff921fb54442d18, 0x400921fb54442d18, 0x4012d97c7f3321d2,
        0x41c0000000000000, 0x7fefffffffffffff, 0x7ff0000000000000,
        0x7ff0000000000001, 0x7ff8000000000001, 0x7ff8000000001234,
    }
    for x in (0x3ff921fb54442d18, 0x400921fb54442d18, 0x41c0000000000000, 0x7fefffffffffffff):
        words.update(y for y in (x - 1, x + 1) if y < 0x7ff0000000000000)
    for e in range(3, 967, 64):  # exponent + 61 divisible by 64
        x = (e + 1075) << 52
        words.update((x - 1, x, x | 0x123456789abc0, x + 1))
    for x in (0x3fe51eb851eb851f, 0x3fe6666666666666, 0x3ff0000000000000, 0x4003504f333f9de6,
              0x3c90000000000000, 0x3e20000000000000, 0x3e30000000000000,
              0x3fd2bec333018867, 0x3fda827999fcef32, 0x3fe0000000000000,
              0x3fd62e42fefa39ef, 0x3ff0a2b23f3bab73, 0x4043687a9f1af2b1,
              0x40862e42fefa39ef, 0x4000000000000000, 0x41b0000000000000, 0x4330000000000000, 0x4340000000000000):
        words.update((x - 1, x, x + 1))
    # Signed mirror is applied after these exact powers and their neighbors.
    # Include both Cbrt seeds and scale extremes in the same authored grid.
    for e in (-1023, -1022, -1021, -999, -333, -3, 0, 3, 333, 999, 1022, 1023):
        x = 1 << 51 if e == -1023 else (e + 1023) << 52
        words.update((x - 1, x, x + 1))
    for x in (0x4020000000000000, 0x403b000000000000, 0x4050000000000000):
        words.update((x - 1, x, x + 1))
    rng = random.Random(326003)
    words.update(rng.getrandbits(63) for _ in range(96))
    sign = 1 << 63
    rows = sorted(words | {w | sign for w in words})
    pairs = {(x, rows[(i * 73 + 19) % len(rows)]) for i, x in enumerate(rows)}
    # Atan2 is not a unary value with a synthetic constant second input.
    # Exercise both go-origin operand orders, zero normalization and finite
    # quotients that round to signed zero on a negative x side.
    special = (0, sign, 1, 1 | sign, 0x3ff0000000000000, 0xbff0000000000000,
               0x7fefffffffffffff, 0xffefffffffffffff, 0x7ff0000000000000, 0xfff0000000000000,
               0x7ff0000000000001, 0xfff8000000001234)
    pairs.update((x, y) for x in special for y in special)
    # Redirect only these extra Exp2 words to a constant second operand.
    # Preserve every pre-existing trig/binary pair, the exact Go boundary
    # neighbors and both sides of the half-integer reduction.
    for a in (-1076.0, -1075.0, -1074.0, -1073.0, -1022.0, -1021.0,
              -1020.5, -533.5, -1.5, -0.5, 0.5, 1.5, 2.5, 16.5, 511.5,
              1021.5, 1022.0, 1023.0, 1023.5, 1024.0, 1025.0):
        anchor = int.from_bytes(struct.pack(">d", a), "big")
        pairs.update((x, 0) for x in (anchor - 1, anchor, anchor + 1))
    assert len(pairs) * 18 * 17 <= 256 * 1024
    return b"".join(f"{x:016x} {y:016x}\n".encode() for x, y in sorted(pairs))


def direct_raw(capture, scratch, out, tools, direct, frozen, witness, rows, expected, mode):
    stage = scratch / f"separate-bit-grid-{mode}"
    stage.mkdir()
    paths = {Path(n): frozen[("src", n)] for n in ("go_native_trig.rs", "go_native_near_zero.rs", "go_native_log.rs",
                                                          "go_ieee_scalar.rs", "go_native_exp2.rs")}
    paths[Path("probe.rs")] = witness
    for p, raw in paths.items():
        (stage / p).write_bytes(raw)
    capture.run(["rustc", "--edition=2021", "-C", f"opt-level={0 if mode == 'debug' else 3}",
                 "--crate-name", "stock_trig_grid", "--emit=link=probe,dep-info=probe.d", "probe.rs"],
                stage, tools, out / f"bits-{mode}-build")
    dep = regular_dep_info(stage / "probe.d")
    lines = dep.decode("utf-8").splitlines()
    links = [l.split(": ", 1)[1].split() for l in lines if l.startswith(("probe: ", "probe.d: "))]
    assert links and all(len(x) == len(paths) and set(x) == {p.name for p in paths} for x in links)
    capture.keep(out / f"bits-{mode}.d", dep)
    binary = stage / "probe"
    assert not binary.is_symlink() and binary.stat().st_nlink == 1 and os.access(binary, os.X_OK)
    stdout, stderr = capture.run([binary, rows], stage, direct, out / f"bits-{mode}-run")
    assert not stderr and stdout == expected
    for p, raw in paths.items():
        assert pin_input(stage / p, sha(raw)) == raw


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--binary", type=Path, required=True)
    parser.add_argument("--expected-compiler-sha", required=True)
    parser.add_argument("--evidence", type=Path, required=True)
    args = parser.parse_args()
    compiler = args.binary.resolve(strict=True)
    out = args.evidence.absolute()
    out.mkdir(mode=0o700)
    assert binary_hash(compiler) == args.expected_compiler_sha
    go = dict(os.environ, GOENV="off", GOWORK="off", GOFLAGS="", GOEXPERIMENT="",
              GOOS="linux", GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0",
              GOTOOLCHAIN="local", GOPROXY="off", GOSUMDB="off", GOTELEMETRY="off", GOMAXPROCS="2")
    for key in ("GODEBUG", "GOCOMPILEDEBUG", "GOCACHEPROG", "RUSTFLAGS", "RUSTC_WRAPPER", "RUSTC_WORKSPACE_WRAPPER"):
        go.pop(key, None)
    witness = {n: pin_input(HERE / n, digest) for n, digest in WITNESS_PINS.items()}
    with tempfile.TemporaryDirectory(prefix="stock-go-trig-") as tmp:
        work = Path(tmp).resolve(strict=True)
        capture = Capture(work)
        def run(argv, cwd, env, name):
            return capture.run(list(map(str, argv)), cwd, env, out / name)
        assert run(["go", "version"], REPO, go, "go-version")[0] == b"go version go1.26.3 linux/amd64\n"
        goroot = Path(run(["go", "env", "GOROOT"], REPO, go, "goroot")[0].decode().strip()).resolve(strict=True)
        original = stock_inputs(goroot)
        names = check_examples(original["src/math/example_test.go"])
        for file, data in original.items():
            path = out / "original" / file
            path.parent.mkdir(parents=True, exist_ok=True)
            capture.keep(path, data)
        commit = run(["git", "--no-replace-objects", "rev-parse", "HEAD"], REPO, go, "compiler-commit")[0].decode().strip()
        tree = run(["git", "--no-replace-objects", "rev-parse", "HEAD^{tree}"], REPO, go, "compiler-tree")[0].decode().strip()
        assert not os.environ.get("GITHUB_SHA") or commit == os.environ["GITHUB_SHA"]
        write_json(out / "scope.json", {"go_commit": GO_COMMIT, "compiler_commit": commit, "compiler_tree": tree,
                   "compiler_binary_sha256": args.expected_compiler_sha, "stock_examples": ROOTS,
                   "excluded_examples_in_same_file": sorted(set(names)-set(ROOTS)),
                   "stock_pins": STOCK, "witness_pins": WITNESS_PINS, "native_only_go_tests": NATIVE_ONLY,
                   "gojq": "not run by this qualification"})
        sysbin = Path(run(["rustc", "--print", "sysroot"], REPO, go, "rustc-sysroot")[0].decode().strip()) / "bin"
        rust, home, empty = (work / p for p in ("rust-tools", "rust-home", "empty-path"))
        for d in (rust, home, empty):
            d.mkdir()
        for name in ("rustc", "rustdoc", "cargo"):
            (rust / name).symlink_to((sysbin / name).resolve(strict=True))
        for name in ("cc", "gcc", "ld", "as", "ar"):
            found = shutil.which(name)
            assert found
            (rust / name).symlink_to(Path(found).resolve(strict=True))
        tools = {"PATH": str(rust), "HOME": str(home), "LANG": "C", "CARGO_HOME": str(home / "cargo"),
                 "CARGO_BUILD_JOBS": "1", "CARGO_INCREMENTAL": "0", "CARGO_NET_OFFLINE": "true"}
        direct = {"PATH": str(empty), "HOME": str(home), "LANG": "C"}
        assert not shutil.which("go", path=tools["PATH"]) and not shutil.which("go", path=direct["PATH"])
        rustc = run(["rustc", "-vV"], work, tools, "rustc-version")[0]
        assert b"release: 1.93.1\n" in rustc and b"host: x86_64-unknown-linux-gnu\n" in rustc
        assert run(["cargo", "--version"], work, tools, "cargo-version")[0].split()[1] == b"1.93.1"

        data, err = run(["go", "test", "-p", "1", "-count=1", "-json", "-run", ROOT_RE, "math"], work, go, "go-original-json")
        assert not err
        events = [json.loads(line) for line in data.splitlines()]
        assert sorted(r["Test"] for r in events if r.get("Test") and r["Action"] == "pass") == list(ROOTS)
        native_only_re = "^(" + "|".join(NATIVE_ONLY) + ")$"
        data, err = run(["go", "test", "-p", "1", "-count=1", "-json", "-run", native_only_re, "math"],
                        work, go, "go-original-native-only-json")
        assert not err
        native_only_events = [json.loads(line) for line in data.splitlines()]
        assert sorted(r["Test"] for r in native_only_events if r.get("Test") and r["Action"] == "pass") == list(NATIVE_ONLY)
        native_go = work / "canonical-math.test"
        run(["go", "test", "-p", "1", "-c", "-o", native_go, "math"], work, go, "go-original-binary-build")
        for name in ROOTS:
            stdout, stderr = run([native_go, "-test.run", "^" + name + "$", "-test.v"], work, direct,
                                 "go-original-" + name)
            assert not stderr and re.findall(rb"(?m)^=== RUN   (\S+)$", stdout) == [name.encode()]
            assert re.findall(rb"(?m)^--- PASS: (\S+) \(", stdout) == [name.encode()]
        native_go.unlink()

        source, generated = work / "unchanged-example", work / "live-generated"
        source.mkdir()
        text = original["src/math/example_test.go"]
        (source / "go.mod").write_text(f"module {MODULE}\n\ngo 1.26.3\n", encoding="ascii")
        (source / SOURCE).write_bytes(text)
        (source / "stock.go").write_bytes(STUB)
        selection = [arg for root in ROOTS for arg in ("--example-root", root)]
        stdout, err = run([compiler, "translate", "--source", source, "--package", ".", "--tests", "examples",
                           *selection, "--rust-layout", "legacy", "--append-profile", PROFILE,
                           "--postprocess", "none", "--out", generated], work, go, "translate-doc-examples")
        assert not err and (source / SOURCE).read_bytes() == text
        frozen = read_project(generated)
        archive = out / "frozen-original-example-crate"
        archive_project(archive, frozen)
        assert read_project(archive) == frozen
        chain, aliases, roots = mapped(frozen, text, names)
        assert frozen[("licenses", "GO-STOCK-TRIG.txt")].startswith(original["LICENSE"])
        assert frozen[("licenses", "GO-STOCK-NEAR-ZERO.txt")].startswith(original["LICENSE"])
        assert frozen[("licenses", "GO-STOCK-EXP2.txt")].startswith(original["LICENSE"])
        write_json(out / "frozen-files.json", {"/".join(p): sha(x) for p, x in frozen.items()})
        shutil.rmtree(source)
        shutil.rmtree(generated)

        bits = bits_grid()
        rows = work / "grid.txt"
        rows.write_bytes(bits)
        capture.keep(out / "authored-bit-inputs.txt", bits)
        for name, source_body in witness.items():
            capture.keep(out / name, source_body)
        raw_go = work / "raw-math.go"
        raw_go.write_bytes(witness[GO_WITNESS])
        grid_go = work / "native-grid"
        run(["go", "build", "-p", "1", "-buildvcs=false", "-o", grid_go, raw_go], work, go, "authored-go-bit-build")
        expected, err = run([grid_go, rows], work, direct, "authored-go-bit-run")
        assert not err
        assert len(expected.splitlines()) == len(bits.splitlines())
        for input_line, output_line in zip(bits.splitlines(), expected.splitlines(), strict=True):
            assert re.fullmatch(rb"[0-9a-f]{16}(?: [0-9a-f]{16}){17}", output_line)
            assert b" ".join(output_line.split(b" ")[:2]) == input_line

        for mode in ("debug", "release"):
            project, target = work / f"original-{mode}-project", work / f"original-{mode}-target"
            archive_project(project, frozen)
            assert read_project(project) == frozen and read_project(archive) == frozen
            flags = ["--release"] if mode == "release" else []
            log, _ = run(["cargo", "test", "--no-run", "--lib", "--offline", "--locked",
                          "--message-format=json", *flags], project,
                         tools | {"CARGO_TARGET_DIR": str(target)}, f"rust-{mode}-build")
            assert read_project(project) == frozen and read_project(archive) == frozen
            expected_dep = lexical_deps(log, mode, target, project, frozen, chain, aliases)
            runtime = (Path("src/go_example.rs"), Path("src/go_string.rs"), Path("src/go_native_trig.rs"),
                       Path("src/go_native_near_zero.rs"), Path("src/go_native_log.rs"),
                       Path("src/go_ieee_scalar.rs"), Path("src/go_native_exp2.rs"))
            exe, dep = exact_binary(log, mode, target, project, frozen, chain, True, required_runtime=runtime)
            assert dep == expected_dep
            capture.keep(out / f"rust-{mode}.d", dep)
            listing, err = run([exe, "--list", "--format", "terse"], work, direct, f"rust-{mode}-list")
            assert not err and sorted(listing.decode().splitlines()) == sorted(n + ": test" for n in roots.values())
            for name, native in roots.items():
                stdout, stderr = run([exe, "--exact", native, "--test-threads", "1", "--nocapture"], work,
                                     direct, f"rust-{mode}-{name}")
                assert not stderr and re.findall(rb"(?m)^test (.+) \.\.\. ok$", stdout) == [native.encode()]
                assert b"1 passed; 0 failed; 0 ignored" in stdout
                assert read_project(project) == frozen and read_project(archive) == frozen
            direct_raw(capture, work, out, tools, direct, frozen,
                       witness[RS_WITNESS], rows, expected, mode)

        assert rows.read_bytes() == bits and raw_go.read_bytes() == witness[GO_WITNESS]
        assert {n: pin_input(out / n, WITNESS_PINS[n]) for n in witness} == witness
        assert stock_inputs(goroot) == original and binary_hash(compiler) == args.expected_compiler_sha
        assert read_project(archive) == frozen
        for file, data in original.items():
            assert pin_input(out / "original" / file, sha(data)) == data
        write_json(out / "qualified.json", {"unchanged_stock_examples": ROOTS, "rust_profiles": ["debug", "release"],
                   "separate_authored_exact_bit_rows_per_profile": len(bits.splitlines()), "gojq": "not run"})
    print("PASS: fourteen unchanged stock math examples and separate bit grid in native Go and Go-free Rust")


if __name__ == "__main__":
    main()
