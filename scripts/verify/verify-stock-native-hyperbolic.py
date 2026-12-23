#!/usr/bin/env python3
"""Three untouched stock hyperbolic Examples and a separate exact-bit differential."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import shlex
import shutil
import struct
import tempfile

if not __debug__:
    raise SystemExit("stock hyperbolic qualification requires assertions")
HERE = Path(__file__).resolve().parent
SHARED = HERE / "verify-stock-native-exp-examples.py"
assert not SHARED.is_symlink() and hashlib.sha256(SHARED.read_bytes()).hexdigest() == "ec19de213d741d5e1052b7b800b52144d2a6cf287bf1d8f68c3c87789dffab3c"
base = runpy.run_path(str(SHARED))
Capture, pin, read_generated, restore, linked_test, receipt, sha = (
    base[k] for k in ("Capture", "pin", "snapshot", "restore", "linked_test", "receipt", "sha")
)
PINS = base["PINS"] | {
    "src/math/sinh.go": "325a233cb3a9f01b214a82a47ad438795122cf88f2f9e04e9fdf6819f394acda",
    "src/math/tanh.go": "a80f128fa85ddc9e94983b53f4a928f6811b96174e7920032e3e1a4367b96591",
}
RUNTIMES = base["RUNTIMES"] | {"go_native_hyperbolic": "104ae64e8f74d5fbf83e81bb4569a92a338844376f0a14a65623ebd06e797e21"}
ROOTS = {
    "ExampleCosh": ("cosh", b"1.00\n"),
    "ExampleSinh": ("sinh", b"0.00\n"),
    "ExampleTanh": ("tanh", b"0.00\n"),
}
NOTICE = "adb86e17a66b9c549974ab4ae2db8f4adc1cf7bde7d9e1074085d5bd010293ab"
PROFILE, STUB, MODES = (base[k] for k in ("PROFILE", "STUB", "MODES"))

GO_GRID = b"""package main
import ("bufio"; "fmt"; "math"; "os"; "strconv"; "strings")
func main() {
    f,err:=os.Open(os.Args[1]); if err!=nil { panic(err) }; defer f.Close()
    s:=bufio.NewScanner(f)
    w:=bufio.NewWriter(os.Stdout); defer w.Flush()
    for s.Scan() {
        row:=strings.Fields(s.Text()); if len(row)!=2 { panic("bad hyperbolic row") }
        value,err:=strconv.ParseUint(row[1],16,64); if err!=nil { panic(err) }
        x:=math.Float64frombits(value)
        var y float64
        switch row[0] {
        case "s": y=math.Sinh(x)
        case "c": y=math.Cosh(x)
        case "t": y=math.Tanh(x)
        default: panic("bad hyperbolic operation")
        }
        fmt.Fprintf(w,"%016x\\n",math.Float64bits(y))
    }
    if s.Err()!=nil { panic(s.Err()) }
}
"""

RUST_GRID = br"""
mod go_ieee_scalar;
mod go_native_exponential;
mod go_native_hyperbolic;
mod go_native_log;
fn main() {
    let cpu = go_native_exponential::ExpStartupMode::capture_example_start();
    let exp = |x| cpu.exp(x);
    let source = std::fs::read_to_string(std::env::args_os().nth(1).unwrap()).unwrap();
    for line in source.lines() {
        let (op, text) = line.split_once(' ').unwrap();
        let x = f64::from_bits(u64::from_str_radix(text, 16).unwrap());
        let y = match op {
            "s" => go_native_hyperbolic::sinh(x, exp),
            "c" => go_native_hyperbolic::cosh(x, exp),
            "t" => go_native_hyperbolic::tanh(x, exp),
            _ => panic!("bad hyperbolic operation"),
        };
        println!("{:016x}", y.to_bits());
    }
}
"""


def snapshot(root):
    # The shared reader deliberately omits licenses. Admit exactly this
    # provider's pinned notice in both the original output and each clone.
    files = read_generated(root)
    license_dir = root / "licenses"
    assert license_dir.is_dir() and license_dir.resolve(strict=True) == license_dir
    [notice] = list(license_dir.iterdir())
    assert notice.name == "GO-STOCK-HYPERBOLIC.txt"
    key = ("licenses", notice.name)
    assert key not in files
    files[key] = pin(notice, NOTICE)
    return files


def grid_rows():
    bits = {0x0, 0x1, 0x000fffffffffffff, 0x0010000000000000, 0x0010000000000001,
            0x7ff0000000000000, 0x7fefffffffffffff, 0x7ff0000000000001,
            0x7ff8000000000042, 0x7fffffffffffffff}
    for value in (0.125, 0.5, 0.625, 1., 2., 4., 10., 21., 44.014845965556527, 500., 709.782712893384, 710., 720.):
        center = struct.unpack(">Q", struct.pack(">d", value))[0]
        bits.update(range(center - 2, center + 3))
    for exponent in range(0x3e0, 0x410):
        bits.add(exponent << 52 | ((exponent * 0x9e3779b97f4a7c15) & ((1 << 52) - 1)))
    inputs = sorted(bits | {b | (1 << 63) for b in bits})
    return b"".join(f"{op} {b:016x}\n".encode() for op in "sct" for b in inputs)


def linked_layout(files, module, original, name, op, expected):
    ext = module + "_test [" + module + ".test]"
    manifest = json.loads(files[("go2rust-manifest.json",)])
    assert manifest["schema"] == "go2rust-manifest/v1" and manifest["test_only_packages"] == [ext]
    rows = {r["go"]: r for r in manifest["files"]}
    assert len(manifest["files"]) == 2 and set(rows) == {"stock.go", "example_test.go"}
    assert files[("Cargo.toml",)] == (b'[package]\nname = "go2rust-output"\nversion = "0.0.0"\n'
                                     b'edition = "2021"\npublish = false\n')
    required = {Path(*k) for k in files if k[0] == "src" and k[-1].endswith(".rs")}
    aliases, top = {}, files[("src", "lib.rs")].splitlines()
    for path, pkg, raw, gate, role in (("stock.go", module, STUB, "", "production"),
                                      ("example_test.go", ext, original, "#[cfg(test)] ", "test")):
        mapped = Path("src/ported", Path(path).stem + ".rs")
        assert rows[path] == {"go": path, "rust": mapped.as_posix(), "package": pkg, "role": role, "sha256": sha(raw)}
        group_tag, leaf_tag = "p_" + sha(pkg.encode())[:16], "f_" + sha(path.encode())[:16]
        group = Path("src/groups", group_tag, "mod.rs")
        tail = mapped.relative_to("src")
        assert f'{gate}#[path="groups/{group_tag}/mod.rs"] pub mod {group_tag};'.encode() in top
        assert files[group.parts] == f'{gate}#[path="../../{tail.as_posix()}"] mod {leaf_tag};\n'.encode()
        aliases[group.parent / "../.." / tail] = mapped
        if role == "test":
            body = files[mapped.parts]
            test = f"{group_tag}::{leaf_tag}::g_{name}"
    assert body.startswith(f"// Generated by go2rust. Do not edit.\n#[test]\nfn g_{name}() {{\n".encode())
    startup = b"crate::go_native_exponential::ExpStartupMode::capture_example_start()"
    assert body.count(startup) == 1 and body.count(b"crate::go_example::run(|| {") == 1
    assert body.index(startup) < body.index(b"crate::go_example::run(|| {") < body.index(
        f"crate::go_native_hyperbolic::{op}(".encode())
    assert body.count(b"|_g_stock_exp_argument| _g_stock_exp_startup.exp(_g_stock_exp_argument)") == 1
    [digits] = re.findall(rb"(?m)^[ \t]*\},[ \t]*&\[([0-9,\s]+)\]\);[ \t]*$", body)
    assert bytes(int(x) for x in digits.split(b",") if x.strip()) == expected[:-1]
    examples = json.loads(files[("go2rust-test-selection.json",)])["roots"]
    assert [(row["name"], row["go"], row["kind"]) for row in examples if row["selected"]] == [
        (name, "example_test.go", "example")]
    assert sha(files[("licenses", "GO-STOCK-HYPERBOLIC.txt")]) == NOTICE
    assert {name: sha(files[("src", name + ".rs")]) for name in RUNTIMES} == RUNTIMES
    for runtime in RUNTIMES:
        assert f"#[cfg(test)] mod {runtime};".encode() in top
    profile = json.loads(files[("go2rust-float-profile.json",)])
    assert profile["go_profile"] == "go1.26.3-linux-amd64-v1" and profile["test_only"] is True
    assert ("math." + op.capitalize() + " (pinned Go kernel with startup-selected Exp)") in profile["adapters"]
    assert {Path("src/lib.rs"), Path("src/go_example.rs"), *aliases.values()} <= required
    return required, aliases, test


def stage_grid(work, proof, cap, go, goenv, direct):
    proof.mkdir(mode=0o700)
    rows = grid_rows()
    for path, raw in (("grid.rows", rows), ("native.go.source", GO_GRID), ("witness.rs.source", RUST_GRID)):
        cap.keep(proof / path, raw)
    src, native = work / "grid.go", work / "grid-go"
    src.write_bytes(GO_GRID)
    cap.run([go, "build", "-p=1", "-trimpath", "-o", native, src], work, goenv, proof / "native-build")
    expected = {}
    for mode, cpu_env in MODES.items():
        out, err = cap.run([native, proof / "grid.rows"], work, direct | {"GODEBUG": cpu_env}, proof / ("go-" + mode))
        assert not err and len(out.splitlines()) == len(rows.splitlines())
        assert all(re.fullmatch(rb"[a-f0-9]{16}", line) for line in out.splitlines())
        expected[mode] = out
    src.unlink()
    native.unlink()
    return expected


def prove_grid(work, proof, cap, rust, direct, tools, frozen, expected):
    modules = {m + ".rs": frozen[("src", m + ".rs")] for m in RUNTIMES}
    mapping = {"main.rs": RUST_GRID, **modules}
    for profile, level in (("debug", "0"), ("release", "3")):
        place = work / ("grid-" + profile)
        place.mkdir(mode=0o700)
        archive = proof / profile
        archive.mkdir(mode=0o700)
        for p, raw in mapping.items():
            (place / p).write_bytes(raw)
        source, dep, exe = place / "main.rs", place / "probe.d", place / "probe"
        assert not exe.exists() and not dep.exists()
        cap.run([tools / "rustc", "--edition=2021", "-C", "opt-level=" + level,
                 f"--emit=link={exe},dep-info={dep}", source], place, rust, archive / "build")
        assert exe.is_file() and not exe.is_symlink()
        raw = pin(dep)
        cap.keep(archive / "rustc-dep-info.txt", raw)
        [rule] = [line.split(": ", 1)[1] for line in raw.decode().replace("\\\n", " ").splitlines()
                  if line.startswith(str(exe) + ": ")]
        linked = {}
        for token in shlex.split(rule):
            path = Path(token)
            path = path if path.is_absolute() else place / path
            assert path.parent == place and path.resolve(strict=True) == path
            assert path.name not in linked and pin(path) == mapping[path.name]
            linked[path.name] = sha(mapping[path.name])
        assert set(linked) == set(mapping)
        for cpu, cpu_env in MODES.items():
            out, err = cap.run([exe, proof / "grid.rows"], work, direct | {"GODEBUG": cpu_env}, archive / ("rust-" + cpu))
            assert not err and out == expected[cpu]
        receipt(cap, archive / "receipt.json", {"linked": linked, "cpu_modes": MODES, "same_output_bits": True})
    return len(expected["host-default"].splitlines())


def main():
    args = argparse.ArgumentParser(description=__doc__)
    args.add_argument("--binary", required=True, type=Path)
    args.add_argument("--expected-compiler-sha", required=True)
    args.add_argument("--evidence", required=True, type=Path)
    opt = args.parse_args()
    compiler, evidence = opt.binary.resolve(strict=True), opt.evidence.absolute()
    with compiler.open("rb") as f:
        assert hashlib.file_digest(f, "sha256").hexdigest() == opt.expected_compiler_sha
    evidence.mkdir(mode=0o700)
    with tempfile.TemporaryDirectory(prefix="rg-stock-hyperbolic-") as tmp:
        work = Path(tmp).resolve()
        cap = Capture(work)
        for name in ("home", "tools", "empty", "tmp"):
            (work / name).mkdir(mode=0o700)
        clean = {"HOME": str(work / "home"), "TMPDIR": str(work / "tmp"), "LC_ALL": "C"}
        host = clean | {"PATH": os.environ["PATH"]}
        go, git = (shutil.which(n, path=host["PATH"]) for n in ("go", "git"))
        assert go and git
        goenv = host | dict(GOENV="off", GOWORK="off", GOTOOLCHAIN="local", GOFLAGS="", GOEXPERIMENT="",
                            GOOS="linux", GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0", GOPROXY="off",
                            GOSUMDB="off", GOTELEMETRY="off", GOMAXPROCS="2", GOCACHE=str(work / "go-cache"),
                            GOMODCACHE=str(work / "go-modcache"))
        direct = clean | {"PATH": str(work / "empty")}
        out, err = cap.run([go, "version"], work, goenv, evidence / "go-version")
        assert not err and out == b"go version go1.26.3 linux/amd64\n"
        out, err = cap.run([go, "env", "GOROOT"], work, goenv, evidence / "go-root")
        assert not err
        goroot = Path(out.decode().strip()).resolve(strict=True)
        inputs = {n: pin(goroot / n, digest) for n, digest in PINS.items()}
        for name, raw in inputs.items():
            dest = evidence / "stock-source" / name
            dest.parent.mkdir(mode=0o700, parents=True, exist_ok=True)
            cap.keep(dest, raw)
        original = inputs["src/math/example_test.go"]
        for name, (_, expected) in ROOTS.items():
            base["assert_original_golden"](original, name, expected)
        paths = (os.environ.get("RUSTUP_HOME") or str(Path(os.environ["HOME"]) / ".rustup"))
        assert Path(paths).is_absolute()
        sysroot = (Path(paths) / "toolchains/1.93.1-x86_64-unknown-linux-gnu").resolve(strict=True)
        tools = work / "tools"
        for name in ("cargo", "rustc", "rustdoc"):
            binary = sysroot / "bin" / name
            assert binary.resolve(strict=True) == binary and binary.is_file() and os.access(binary, os.X_OK)
            (tools / name).symlink_to(binary)
        for name in ("cc", "gcc", "as", "ar", "ld"):
            location = shutil.which(name, path=host["PATH"])
            assert location
            (tools / name).symlink_to(Path(location).resolve(strict=True))
        rust = clean | dict(PATH=str(tools), CARGO_NET_OFFLINE="true", CARGO_BUILD_JOBS="2", CARGO_INCREMENTAL="0")
        assert not shutil.which("go", path=rust["PATH"]) and not shutil.which("go", path=direct["PATH"])
        out, err = cap.run([tools / "rustc", "--print", "sysroot"], work, rust, evidence / "rust-sysroot")
        assert not err and Path(out.decode().strip()).resolve(strict=True) == sysroot
        for name in ("cargo", "rustc"):
            out, err = cap.run([tools / name, "--version"], work, rust, evidence / (name + "-version"))
            assert not err and out.startswith((name + " 1.93.1 ").encode())
        commit, tree = [cap.run([git, "--no-replace-objects", "rev-parse", rev], HERE.parents[1], host,
                                evidence / tag)[0].decode().strip()
                        for rev, tag in (("HEAD", "commit"), ("HEAD^{tree}", "tree"))]
        assert os.environ.get("GITHUB_SHA", commit) == commit
        receipt(cap, evidence / "provenance.json", {"commit": commit, "tree": tree,
                "compiler_sha256": opt.expected_compiler_sha, "stock_source": PINS,
                "append_profile": PROFILE, "cpu_modes": MODES})
        native = work / "stock-go"
        cap.run([go, "test", "-gcflags=all=-d=variablemakethreshold=0", "-p=1", "-c", "-o", native, "math"], work,
                goenv, evidence / "go-build")
        exact = "^(" + "|".join(ROOTS) + ")$"
        for cpu, cpu_env in MODES.items():
            out, err = cap.run([native, "-test.run", exact, "-test.v", "-test.count=1"], work,
                               direct | {"GODEBUG": cpu_env}, evidence / ("go-" + cpu))
            assert not err and re.findall(rb"(?m)^=== RUN   (\w+)$", out) == [n.encode() for n in ROOTS]
            assert re.findall(rb"(?m)^--- PASS: (\w+) ", out) == [n.encode() for n in ROOTS]
        native.unlink()
        expected_grid = stage_grid(work, evidence / "separate-binary64-grid", cap, go, goenv, direct)
        pending = {}
        for name, (op, expected) in ROOTS.items():
            case = evidence / name
            case.mkdir(mode=0o700)
            cap.keep(case / "expected.stdout", expected)
            source, generated = (work / (op + "-" + x) for x in ("source", "generated"))
            source.mkdir(mode=0o700)
            module = "example.invalid/native-hyperbolic-" + op
            (source / "go.mod").write_text(f"module {module}\n\ngo 1.26.3\n", encoding="ascii")
            (source / "stock.go").write_bytes(STUB)
            (source / "example_test.go").write_bytes(original)
            cap.run([compiler, "translate", "--source", source, "--package", ".", "--tests", "examples",
                     "--example-root", name, "--append-profile", PROFILE, "--rust-layout", "legacy",
                     "--postprocess", "none", "--out", generated], work, goenv, case / "translate")
            frozen = snapshot(generated)
            archive = case / "generated"
            restore(archive, frozen)
            assert snapshot(archive) == frozen
            receipt(cap, case / "generated.json", {"/".join(k): sha(v) for k, v in frozen.items()})
            required, aliases, target_test = linked_layout(frozen, module, original, name, op, expected)
            assert (source / "example_test.go").read_bytes() == original
            shutil.rmtree(source)
            shutil.rmtree(generated)
            assert not source.exists() and not generated.exists()
            pending[name] = case, frozen, archive, required, aliases, target_test
        for key in ("go-cache", "go-modcache"):
            if (work / key).exists():
                shutil.rmtree(work / key)
        for name, (case, frozen, archive, required, aliases, target_test) in pending.items():
            for profile in ("debug", "release"):
                scope = case / profile
                scope.mkdir(mode=0o700)
                target, source, cargo = (work / f"{name}-{profile}-{key}" for key in ("target", "source", "cargo"))
                cargo.mkdir(mode=0o700)
                restore(source, frozen)
                assert snapshot(source) == snapshot(archive) == frozen
                flags = ["--release"] if profile == "release" else []
                out, _ = cap.run([tools / "cargo", "test", "--no-run", "--offline", "--locked", "--lib",
                                  "--message-format=json", *flags], source,
                                 rust | dict(CARGO_HOME=str(cargo), CARGO_TARGET_DIR=str(target)), scope / "build")
                exe, dep, links = linked_test(out, target, profile, source, frozen, required, aliases)
                assert set(links) == {p.as_posix() for p in required}
                cap.keep(scope / "rustc-dep-info.txt", dep)
                out, err = cap.run([exe, "--list", "--format", "terse"], work, direct, scope / "list")
                assert not err and out == (target_test + ": test\n").encode()
                for cpu, cpu_env in MODES.items():
                    out, err = cap.run([exe, "--exact", target_test, "--test-threads", "1", "--nocapture"], work,
                                       direct | {"GODEBUG": cpu_env}, scope / ("rust-" + cpu))
                    assert not err and b"1 passed; 0 failed" in out
                    assert re.findall(rb"(?m)^test (.+) \.\.\. ok$", out) == [target_test.encode()]
                    assert snapshot(source) == snapshot(archive) == frozen
                receipt(cap, scope / "linked.json", {"root": target_test, "linked": links, "dep_hash": sha(dep),
                        "cold_go_source_retired": True, "cpu_modes": MODES, "empty_runtime_path": True})
        frames = prove_grid(work, evidence / "separate-binary64-grid", cap, rust, direct, tools,
                            pending["ExampleSinh"][1], expected_grid)
        assert all(pin(goroot / name, PINS[name]) == raw for name, raw in inputs.items())
        receipt(cap, evidence / "result.json", {"unchanged_stock_roots": list(ROOTS),
                "go_free_rust_modes": ["debug", "release"], "cpu_modes": MODES, "authored_rows": frames,
                "gojq_executed": False})
    with compiler.open("rb") as f:
        assert hashlib.file_digest(f, "sha256").hexdigest() == opt.expected_compiler_sha


if __name__ == "__main__":
    main()
