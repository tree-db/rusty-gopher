#!/usr/bin/env python3
"""Replay unchanged Go 1.26.3 test/typeparam/map.go and distinct positive formatting controls."""

import argparse
import json
import os
from pathlib import Path
import runpy
import shutil
import tempfile

HERE = Path(__file__).resolve().parent
OFFICIAL = runpy.run_path(str(HERE.parent.parent / "audits" / "go-testdir-run" / "run.py"))
SNAPSHOT = runpy.run_path(str(HERE / "verify-stock-slices-compact.py"))["preserve"]
sha = OFFICIAL["sha"]
CASE = "typeparam/map.go"
GO_REVISION = "2dc996f71b0ebafb77e64433e58333e049488a3c"
PINNED = {
    "test/typeparam/map.go": "5039b9533b90c887dbacbf78c0f05ff97760d08bc9dc5866d9729355bfdc647c",
    "src/cmd/internal/testdir/testdir_test.go": "a51e70082b44e158392dc4d99dfbd73b2abf2eb75caf17c8c99cd5f2035c781b",
    "LICENSE": "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad",
    "src/fmt/print.go": "57250462a0d06d61f124b4530493bcdd150e9de29600bd60347e1c74457ac8a1",
    "src/fmt/format.go": "a668c0d6bb23f6ac929b73ef661a65be2225a9f665052a2ce02c4c58339c3335",
}
WITNESS = r'''package main

import "fmt"

func joinViews(left, right []string) string {
	return fmt.Sprintf("left=<%s> %% right=<%s>", left, right)
}

func main() {
	var absent []string
	empty := []string{}
	fmt.Println(joinViews(absent, empty))

	backing := []string{"skip-left", "", "a b", "\xff\x00", "雪", "skip-right"}
	window := backing[1:5:5]
	other := []string{"last"}
	fmt.Println(joinViews(window, other))
	backing[3] = "\xfe\x00"
	fmt.Println(joinViews(window, absent))

	one := []string{""}
	fmt.Println(fmt.Sprintf("one=%s", one))
}
'''.encode()
EXPECTED = (
    b"left=<[]> % right=<[]>\n"
    b"left=<[ a b \xff\x00 \xe9\x9b\xaa]> % right=<[last]>\n"
    b"left=<[ a b \xfe\x00 \xe9\x9b\xaa]> % right=<[]>\n"
    b"one=[]\n"
)


def require(ok, reason):
    if not ok:
        raise ValueError(reason)


def record(directory, label, argv, cwd, env, timeout=90):
    p = OFFICIAL["run_recorded"](directory, label, argv, cwd, env, timeout=timeout)
    if p is None:
        raise RuntimeError(f"{label} timed out; raw receipts are retained")
    if p.returncode:
        raise RuntimeError(f"{label} failed ({p.returncode}); raw receipts are retained")
    return p.stdout, p.stderr


def write_private_crate(crate, frozen):
    crate.mkdir(mode=0o700)
    for parts, raw in frozen.items():
        # Keys come only from the bounded descriptor walk, never the manifest.
        require(parts and all(name not in (".", "..") and Path(name).name == name for name in parts),
                "unexpected path component in generated snapshot")
        dst = crate.joinpath(*parts)
        dst.parent.mkdir(mode=0o700, parents=True, exist_ok=True)
        with dst.open("xb") as output:
            require(output.write(raw) == len(raw), "incomplete private Rust copy")


def replay(compiler, work, evidence, name, source, expected, go, cargo, rust, runtime, label, calls):
    dest = evidence / label
    dest.mkdir()
    package = work / f"source-{label}"
    package.mkdir()
    original = package / name
    original.write_bytes(source)
    (package / "go.mod").write_text("module example.invalid/official-go-run-case\n\ngo 1.26.3\n")
    native = work / f"native-go-{label}"
    record(dest, "go-build", ["go", "build", "-p", "1", "-trimpath", "-buildvcs=false",
                              "-o", native, original], package, go)
    reference = record(dest, "go-runtime", [native], package, go, timeout=15)
    require(reference == (expected, b""), f"{label}: Go raw streams did not match the pinned oracle")
    native.unlink()

    crate = work / f"translated-{label}"
    record(dest, "translate", [compiler, "translate", "--source", package, "--package", ".",
                               "--tests", "omit", "--postprocess", "none", "--out", crate], work, go)
    # Known driver paths only. This is the existing bounded, no-follow,
    # single-link source/Cargo/provenance snapshot, before mapping assertions.
    frozen = SNAPSHOT(crate, dest / "generated")
    manifest = json.loads(frozen[("go2rust-manifest.json",)])
    require(manifest.get("schema") == "go2rust-manifest/v1", f"{label}: wrong manifest schema")
    row, = manifest["files"]
    mapped_parts = ("src", "ported", Path(name).with_suffix(".rs").name)
    require(row.get("go") == name and row.get("sha256") == sha(source)
            and row.get("package") == "example.invalid/official-go-run-case"
            and row.get("role") == "production" and row.get("rust") == "/".join(mapped_parts),
            f"{label}: exact production file mapping")
    with original.open("rb") as check:
        require(check.read(len(source) + 1) == source, f"{label}: translator modified the original bytes")
    rust_source = frozen[mapped_parts]
    require(rust_source.count(b"let _g_deq_a = ") == (2 if label == "stock" else 0),
            f"{label}: not the expected concrete DeepEqual calls")
    require(rust_source.count(b".extend_from_slice(item.bytes())") == calls,
            f"{label}: not the expected bare string-slice formatting calls")
    if label == "stock":
        require(rust_source.count(b"crate::go_string::format_i64_decimal") == 1,
                "stock mapper must pass the real typed Itoa reference")
    require(all((p,) in frozen for p in ("Cargo.toml", "Cargo.lock")), f"{label}: missing frozen Cargo contract")
    build_crate = work / f"build-input-{label}"
    write_private_crate(build_crate, frozen)
    mapped = build_crate.joinpath(*mapped_parts)
    shutil.rmtree(package)
    require(not package.exists() and not native.exists(), f"{label}: Go material left in the working directory")

    results = {}
    for profile, flags in (("debug", []), ("release", ["--release"])):
        target = work / f"target-{label}-{profile}"
        target.mkdir()
        build, _ = record(dest, profile + "-build",
                          [cargo, "build", "--offline", "--locked", "--message-format=json",
                           "--target-dir", target, *flags], build_crate, rust)
        exe, dep_info = OFFICIAL["freshly_compiled_rust_binary"](
            build.decode().splitlines(), target, profile, build_crate, mapped)
        (dest / (profile + ".rustc-dep-info")).write_bytes(dep_info)
        raw = record(dest, profile + "-runtime", [exe], work, runtime, timeout=15)
        require(raw == reference, f"{label}/{profile}: Rust runtime stdout/stderr differ from native Go")
        results[profile] = {"status": "pass", "dep_info_sha256": sha(dep_info),
                            "runtime_stdout_sha256": sha(raw[0]), "runtime_stderr_sha256": sha(raw[1])}
    return {"input_sha256": sha(source), "mapped_rust_sha256": sha(rust_source), "profiles": results}


def main():
    a = argparse.ArgumentParser(description=__doc__)
    a.add_argument("--binary", required=True, type=Path)
    a.add_argument("--evidence", required=True, type=Path)
    a.add_argument("--revision", required=True)
    a.add_argument("--tree", required=True)
    opt = a.parse_args()
    compiler = opt.binary.resolve(strict=True)
    evidence = opt.evidence.absolute()
    evidence.mkdir(mode=0o700)
    here = Path.cwd()
    go = os.environ | {
        "GOENV": "off", "GOTOOLCHAIN": "local", "GOWORK": "off", "GOTELEMETRY": "off",
        "GOFLAGS": "", "GOEXPERIMENT": "", "GOPROXY": "off", "GOSUMDB": "off",
        "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0",
        "GOMAXPROCS": "2",
    }
    for key in ("GODEBUG", "GOCOMPILEDEBUG", "GOGC", "GOMEMLIMIT", "GO111MODULE"):
        go.pop(key, None)
    version, _ = record(evidence, "go-version", ["go", "version"], here, go)
    require(version == b"go version go1.26.3 linux/amd64\n", "expected pinned Go")
    root, _ = record(evidence, "go-root", ["go", "env", "GOROOT"], here, go)
    goroot = Path(root.decode().strip()).resolve(strict=True)
    sysroot, _ = record(evidence, "rust-sysroot", ["rustc", "--print", "sysroot"], here, go)
    sysbin = Path(sysroot.decode().strip()).resolve(strict=True) / "bin"
    rustc, _ = record(evidence, "rust-version", [sysbin / "rustc", "-V"], here, go)
    require(rustc.decode().split()[1] == "1.93.1", "expected pinned Rust")
    pins = {path: (goroot / path).read_bytes() for path in PINNED}
    require({path: sha(blob) for path, blob in pins.items()} == PINNED, "stock source or Go licence changed")
    stock = pins["test/typeparam/map.go"]
    require(stock.startswith(b"// run\n") and not (goroot / "test/typeparam/map.out").exists(),
            "expected unchanged plain // run with empty native output")
    (evidence / "stock-map.go").write_bytes(stock)
    (evidence / "LICENSE-Go").write_bytes(pins["LICENSE"])
    (evidence / "witness.go.example").write_bytes(WITNESS)
    (evidence / "witness-expected.stdout").write_bytes(EXPECTED)
    (evidence / "provenance.json").write_text(json.dumps({
        "source_commit": GO_REVISION, "source_path": "test/" + CASE, "pins": PINNED,
        "compiler_commit": opt.revision, "compiler_tree": opt.tree,
        "compiler_sha256": sha(compiler.read_bytes()), "witness_sha256": sha(WITNESS),
        "witness_stdout_sha256": sha(EXPECTED), "fixed_cohort": False,
    }, indent=2) + "\n")

    runs, stderr = record(
        evidence, "official-testdir", ["go", "test", "-p", "1", "-parallel", "1", "-count=1", "-json",
                                      "-run", r"^Test$/^typeparam$/^map\.go$", "cmd/internal/testdir"],
        goroot / "src", go, timeout=300)
    require(not stderr, "unexpected canonical Go testdir stderr")
    OFFICIAL["assert_official_admission"](runs, [CASE])

    with tempfile.TemporaryDirectory(prefix="rusty-gopher-official-typed-map-") as temp:
        work = Path(temp).resolve(strict=True)
        tools, home, empty = (work / leaf for leaf in ("tools", "home", "runtime-path"))
        for d in (tools, home, empty):
            d.mkdir()
        for t in ("cargo", "rustc", "rustdoc", "cc", "gcc", "as", "ar", "ld"):
            executable = sysbin / t if t in ("cargo", "rustc", "rustdoc") else shutil.which(t)
            require(executable is not None, f"missing Rust build tool: {t}")
            (tools / t).symlink_to(Path(executable).resolve(strict=True))
        rust = {"HOME": str(home), "CARGO_HOME": str(home / "cargo"), "PATH": str(tools),
                "CARGO_INCREMENTAL": "0", "CARGO_BUILD_JOBS": "1", "CARGO_NET_OFFLINE": "true",
                "CARGO_PROFILE_DEV_DEBUG": "0"}
        runtime = rust | {"PATH": str(empty)}
        require(not shutil.which("go", path=rust["PATH"]) and not shutil.which("go", path=runtime["PATH"]),
                "Go on Rust build or runtime PATH")
        cargo = tools / "cargo"
        cargo_version, _ = record(evidence, "cargo-version", [cargo, "--version"], work, rust)
        require(cargo_version.decode().split()[1] == "1.93.1", "expected pinned Cargo")
        outcomes = {
            "stock": replay(compiler, work, evidence, "map.go", stock, b"", go, cargo, rust, runtime, "stock", 4),
            "witness": replay(compiler, work, evidence, "main.go", WITNESS, EXPECTED, go, cargo, rust, runtime, "witness", 3),
        }
    (evidence / "result.json").write_text(json.dumps(outcomes, indent=2) + "\n")
    print("PASS: unchanged Go typeparam/map.go; separate formatter-only raw-byte, nil/empty, offset and mutation control in Go and Go-free Rust debug/release")


if __name__ == "__main__":
    main()
