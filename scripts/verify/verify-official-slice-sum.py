"""Qualify only the unchanged Go testdir typeparam/sum.go and a separate positive fold control."""
import argparse
import hashlib
import importlib.util
import json
import os
from pathlib import Path, PurePosixPath
import re
import shutil
import tempfile


ROOT = Path(__file__).resolve().parents[2]
ORIGINAL = "typeparam/sum.go"
ORIGINAL_BLOB = "25bac181aa9d969ef3f3906cf0788d20c484e31c"
ORIGINAL_SHA = "5a3aa6628de3b6e7c4908a61d2c1d56366da93bd5bf0d4a3ec63b99e07ecba5e"
LICENSE_SHA = "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad"
HARNESS_SHA = "a51e70082b44e158392dc4d99dfbd73b2abf2eb75caf17c8c99cd5f2035c781b"
CANONICAL_FILTER = r"^Test$/^typeparam$/^sum\.go$"
CONTROL = b"""package main

func Fold[N interface{ float64 | int }](input []N) N {
	var total N
	for _, element := range input {
		total = total + element
	}
	return total
}

func main() {
	numbers := []int{9223372036854775807, 1}
	decimals := []float64{10000000000000000.0, 1.0, -10000000000000000.0}
	emptyInts := []int{}
	emptyFloats := []float64{}
	a := Fold[int](numbers)
	b := Fold(numbers)
	x := Fold[float64](decimals)
	y := Fold(decimals)
	zi := Fold(emptyInts)
	zf := Fold(emptyFloats)
	println(a == -9223372036854775808, b == a, x == 0.0, y == x, zi == 0, zf == 0.0)
}
"""
CONTROL_STDERR = b"true true true true true true\n"


def load_helper(name, relative):
    spec = importlib.util.spec_from_file_location(name, ROOT / relative)
    if spec is None or spec.loader is None:
        raise RuntimeError(f"missing verifier helper: {relative}")
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def checked(harness, out, label, args, cwd, env, timeout=90):
    p = harness.run_recorded(out, label, args, cwd, env, timeout=timeout)
    if p is None:
        raise RuntimeError(f"{label} timed out")
    if p.returncode:
        raise RuntimeError(f"{label} exited {p.returncode}: {p.stderr.decode(errors='replace')}")
    return p


def authenticate_generated(snapshot, rel, raw, function, calls_per_type):
    ledger = json.loads(snapshot[("go2rust-specializations.json",)])
    manifest = json.loads(snapshot[("go2rust-manifest.json",)])
    [row] = manifest["files"]
    assert (row["go"], row["role"], row["sha256"]) == (rel, "production", hashlib.sha256(raw).hexdigest()), row
    rust_path = PurePosixPath(row["rust"])
    assert not rust_path.is_absolute() and ".." not in rust_path.parts and rust_path.parts[0] == "src"
    code = snapshot[rust_path.parts].decode()
    assert len(ledger) == 2 and all(item["function"] == function and not item.get("test_only") for item in ledger)
    specs = {tuple(item["go_type_args"]): item["rust_symbol"] for item in ledger}
    assert set(specs) == {("int",), ("float64",)} and len(set(specs.values())) == 2, ledger
    for symbol in specs.values():
        assert re.fullmatch(r"_g_spec_[0-9a-f]{64}", symbol), symbol
        assert len(re.findall(r"\bfn\s+" + symbol + r"\s*\(", code)) == 1, symbol
        assert len(re.findall(r"\b" + symbol + r"\s*\(", code)) == calls_per_type + 1, symbol
    return Path(*rust_path.parts), {key[0]: value for key, value in specs.items()}


def replay(name, raw, filename, function, calls_per_type, wanted, cli, evidence,
           work, env, native_env, rust_env, harness, snapshots):
    out = evidence / name
    out.mkdir()
    source = work / "source"
    generated = work / "generated"
    run_dir = work / "run"
    (source / "lesson").mkdir(parents=True)
    run_dir.mkdir()
    (source / "go.mod").write_text("module upstream.invalid/closed-slice-sum\n\ngo 1.26.3\n")
    rel = f"lesson/{filename}"
    (source / rel).write_bytes(raw)
    (out / "source.go.source").write_bytes(raw)
    executable = work / "native"
    checked(harness, out, "go-build", ["go", "build", "-trimpath", "-buildvcs=false", "-o", executable, "./" + rel],
            source, env)
    native = checked(harness, out, "go", [executable], run_dir, native_env)
    assert (native.stdout, native.stderr) == wanted, (name, native.stdout, native.stderr)
    checked(harness, out, "translate", [cli, "translate", "--source", source, "--entry-file",
                                       "./" + rel, "--postprocess", "none", "--out", generated], source, env)
    # Retain only bounded regular Rust source and manifest bytes before any further checks.
    snapshot = snapshots.readable_project_files(generated)
    snapshots.archive_readable_project(out / "generated", snapshot)
    counterpart, symbols = authenticate_generated(snapshot, rel, raw, function, calls_per_type)
    (out / "typed-specializations.json").write_text(json.dumps(symbols, indent=2) + "\n")
    assert (source / rel).read_bytes() == raw
    shutil.rmtree(source)
    assert not list(generated.rglob("*.go"))
    receipt = {}
    for profile in ("debug", "release"):
        build_dir = work / ("target-" + profile)
        isolated = rust_env | {"CARGO_TARGET_DIR": str(build_dir)}
        args = ["cargo", "build", "--offline", "--locked", "--message-format=json"]
        if profile == "release":
            args.append("--release")
        build = checked(harness, out, profile + "-build", args, generated, isolated)
        binary, dependency = harness.freshly_compiled_rust_binary(
            build.stdout.splitlines(), build_dir, profile, generated, generated / counterpart)
        (out / (profile + ".rustc-dep-info")).write_bytes(dependency)
        p = checked(harness, out, profile, [binary], run_dir, native_env)
        assert (p.stdout, p.stderr) == (native.stdout, native.stderr), (name, profile, p.stdout, p.stderr)
        receipt[profile] = dict(status=0, stdout_bytes=len(p.stdout), stderr_bytes=len(p.stderr),
                                rustc_dep_info_sha256=harness.sha(dependency))
    return dict(native_status=0, source_sha256=harness.sha(raw),
                probe_scope=name, specialization_calls_per_type=calls_per_type, rust=receipt)


def verify(cli, evidence):
    if not __debug__:
        raise RuntimeError("assertions must remain enabled")
    harness = load_helper("pinned_go_testdir_harness", "audits/go-testdir-run/run.py")
    snapshots = load_helper("bounded_rust_artifact_snapshot", "scripts/verify/verify-gbe-original-builtins.py")
    evidence.mkdir()
    env = dict(os.environ, GOENV="off", GOWORK="off", GOFLAGS="", GOEXPERIMENT="", GOTOOLCHAIN="local",
               GOOS="linux", GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0", GOPROXY="off",
               GOSUMDB="off", GOTELEMETRY="off", GOMAXPROCS="2")
    for key in ("GODEBUG", "GOCOMPILEDEBUG", "GOGC", "GOMEMLIMIT", "RUSTFLAGS", "CARGO_ENCODED_RUSTFLAGS",
                "CARGO_TARGET_DIR", "GOCACHEPROG"):
        env.pop(key, None)
    command = lambda label, args, timeout=90: checked(harness, evidence, label, args, ROOT, env, timeout)
    gov = command("go-version", ["go", "version"]).stdout
    assert gov == b"go version go1.26.3 linux/amd64\n", gov
    goroot = Path(os.fsdecode(command("goroot", ["go", "env", "GOROOT"]).stdout.strip())).resolve(strict=True)
    raw, reference = harness.verify_source(goroot, dict(name=ORIGINAL, sha256=ORIGINAL_SHA, output_sha256=None))
    assert reference == b""
    assert hashlib.sha1(f"blob {len(raw)}\0".encode() + raw).hexdigest() == ORIGINAL_BLOB
    license_raw = (goroot / "LICENSE").read_bytes()
    assert harness.sha(license_raw) == LICENSE_SHA
    assert harness.sha((goroot / "src/cmd/internal/testdir/testdir_test.go").read_bytes()) == HARNESS_SHA
    (evidence / "sum.go.source").write_bytes(raw)
    (evidence / "GO-LICENSE").write_bytes(license_raw)
    commit, tree = command("checkout", ["git", "--no-replace-objects", "show", "-s", "--format=%H%n%T", "HEAD"]).stdout.decode().splitlines()
    (evidence / "PROVENANCE.json").write_text(json.dumps(
        dict(commit=commit, tree=tree, compiler_sha256=harness.sha(cli.read_bytes()), original=ORIGINAL,
             original_blob=ORIGINAL_BLOB, original_sha256=ORIGINAL_SHA, license_sha256=LICENSE_SHA,
             go_harness_sha256=HARNESS_SHA, canonical_filter=CANONICAL_FILTER,
             run_id=os.getenv("GITHUB_RUN_ID"), run_attempt=os.getenv("GITHUB_RUN_ATTEMPT")), indent=2) + "\n")
    canonical = checked(harness, evidence, "canonical", ["go", "test", "-p", "1", "-parallel", "2", "-count=1",
                        "-json", "-run", CANONICAL_FILTER, harness.TESTDIR_PACKAGE], goroot / "src", env, 300)
    harness.assert_official_admission(canonical.stdout, [ORIGINAL])
    sysroot = Path(os.fsdecode(command("rust-sysroot", ["rustc", "--print", "sysroot"]).stdout.strip())) / "bin"
    rv = command("rust-version", [sysroot / "rustc", "-vV"]).stdout.splitlines()
    assert b"release: 1.93.1" in rv and b"host: x86_64-unknown-linux-gnu" in rv, rv
    with tempfile.TemporaryDirectory(prefix="rg-official-sum-") as temp:
        work = Path(temp)
        tools, home, empty_path = (work / leaf for leaf in ("tools", "home", "empty-path"))
        for directory in (tools, home, empty_path):
            directory.mkdir()
        for name in ("cargo", "rustc", "rustdoc", "cc", "gcc", "as", "ar", "ld"):
            tool = sysroot / name if name in ("cargo", "rustc", "rustdoc") else shutil.which(name)
            if not tool:
                raise RuntimeError(f"missing required tool: {name}")
            (tools / name).symlink_to(tool)
        assert shutil.which("go", path=str(tools)) is None
        native_env = {"PATH": str(empty_path), "HOME": str(home), "LC_ALL": "C"}
        rust_env = {"PATH": str(tools), "HOME": str(home), "CARGO_HOME": str(home / "cargo"),
                    "CARGO_NET_OFFLINE": "true", "CARGO_BUILD_JOBS": "1", "CARGO_INCREMENTAL": "0"}
        original = replay("original", raw, "sum.go", "Sum", 2, (b"", b""), cli, evidence,
                          work / "official", env, native_env, rust_env, harness, snapshots)
        control = replay("control", CONTROL, "fold.go", "Fold", 3, (b"", CONTROL_STDERR), cli, evidence,
                         work / "positive", env, native_env, rust_env, harness, snapshots)
    (evidence / "receipt.json").write_text(json.dumps(dict(canonical="pass", original=original, control=control),
                                                       indent=2) + "\n")
    print("PASS: canonical unchanged typeparam/sum.go and a separate positive wrap/left-fold control in Go and Go-free Rust debug/release")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("compiler", type=Path)
    parser.add_argument("evidence", type=Path)
    args = parser.parse_args()
    verify(args.compiler.resolve(strict=True), args.evidence.resolve())
