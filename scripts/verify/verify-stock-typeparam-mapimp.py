#!/usr/bin/env python3
"""Replay the exact official Go 1.26.3 mapimp rundir graph in Go and Go-free Rust."""

import argparse
import json
import os
from pathlib import Path
import runpy
import shutil
import tempfile

HERE = Path(__file__).resolve().parent
STOCK = runpy.run_path(str(HERE / "verify-stock-typeparam-map.py"))
OFFICIAL = STOCK["OFFICIAL"]
SNAPSHOT = STOCK["SNAPSHOT"]
record, require, sha, write_private_crate = (STOCK[name] for name in (
    "record", "require", "sha", "write_private_crate"
))
CASE = "typeparam/mapimp.go"
GO_REVISION = "2dc996f71b0ebafb77e64433e58333e049488a3c"
PINNED = {
    "test/typeparam/mapimp.go": "a9479d7c22dbe82085d58f275f1d94aa1b9caab62b8d5507762a10a3696a4e4b",
    "test/typeparam/mapimp.dir/a.go": "d9dfe22b24f37f9c13deba535fbf9d8678d90c19a8f3badb6ffdf599eedfa38c",
    "test/typeparam/mapimp.dir/main.go": "5374640d71e85320865712051c73795a107d26b07d580f74b9d2541b8088c95a",
    "src/cmd/internal/testdir/testdir_test.go": "a51e70082b44e158392dc4d99dfbd73b2abf2eb75caf17c8c99cd5f2035c781b",
    "LICENSE": "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad",
}
ORIGINALS = {
    "mapimp.dir/a.go": "test/a",
    "mapimp.dir/main.go": "main",
}


def check_frozen_mapping(frozen):
    manifest = json.loads(frozen[("go2rust-manifest.json",)])
    require(manifest.get("schema") == "go2rust-manifest/v1", "unexpected mapping schema")
    rows = manifest["files"]
    require(len(rows) == len(ORIGINALS) and {r["go"] for r in rows} == set(ORIGINALS),
            "the unchanged rundir graph must map both original Go sources")
    sources = {}
    for row in rows:
        name = row["go"]
        parts = ("src", "ported", "mapimp.dir", Path(name).with_suffix(".rs").name)
        require(row["rust"] == "/".join(parts) and row["package"] == ORIGINALS[name]
                and row["role"] == "production" and row["sha256"] == PINNED["test/typeparam/" + name],
                f"wrong native source map for {name}")
        sources[name] = parts
    lib, main = (frozen[sources["mapimp.dir/" + name]] for name in ("a.go", "main.go"))
    require(lib.count(b"pub fn g_Mapper") == 1 and main.count(b"::g_Mapper(") == 2,
            "the actual imported mapper must be emitted and called twice")
    require(main.count(b"let _g_deq_a = ") == 2 and main.count(b".extend_from_slice(item.bytes())") == 4,
            "the original comparisons and latent normal formatting expressions must both transpile")
    require(main.count(b"crate::go_string::format_i64_decimal") == 1
            and main.count(b"append_go_shortest_fixed_f64") == 1,
            "the two stock callback paths must be retained")
    return sources


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--binary", type=Path, required=True)
    parser.add_argument("--evidence", type=Path, required=True)
    parser.add_argument("--revision", required=True)
    parser.add_argument("--tree", required=True)
    a = parser.parse_args()
    cli = a.binary.resolve(strict=True)
    evidence = a.evidence.absolute()
    evidence.mkdir(mode=0o700)
    repo = Path.cwd()
    go_env = os.environ | {
        "GOENV": "off", "GOWORK": "off", "GOTOOLCHAIN": "local", "GOTELEMETRY": "off",
        "CGO_ENABLED": "0", "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1",
        "GOFLAGS": "", "GOEXPERIMENT": "", "GOPROXY": "off", "GOSUMDB": "off", "GOMAXPROCS": "2",
    }
    for key in ("GO111MODULE", "GODEBUG", "GOCOMPILEDEBUG", "GOGC", "GOMEMLIMIT"):
        go_env.pop(key, None)
    version = record(evidence, "go-version", ["go", "version"], repo, go_env)[0]
    require(version == b"go version go1.26.3 linux/amd64\n", "expected pinned Go")
    root = record(evidence, "go-root", ["go", "env", "GOROOT"], repo, go_env)[0]
    goroot = Path(root.decode().strip()).resolve(strict=True)
    stock = {p: (goroot / p).read_bytes() for p in PINNED}
    require({p: sha(b) for p, b in stock.items()} == PINNED, "official driver, graph, harness or BSD notice changed")
    require(stock["test/typeparam/mapimp.go"].startswith(b"// rundir\n")
            and not os.path.lexists(goroot / "test/typeparam/mapimp.out"),
            "expected the untouched plain rundir driver and absent output sibling")
    for path in ("test/" + CASE, *("test/typeparam/" + name for name in ORIGINALS)):
        target = evidence / "original" / path
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_bytes(stock[path])
    (evidence / "LICENSE-Go").write_bytes(stock["LICENSE"])
    (evidence / "provenance.json").write_text(json.dumps({
        "go_source_commit": GO_REVISION, "source_path": "test/" + CASE, "pins": PINNED,
        "compiler_commit": a.revision, "compiler_tree": a.tree, "compiler_sha256": sha(cli.read_bytes()),
        "fixed_cohort": False,
    }, indent=2) + "\n")
    logs, stderr = record(evidence, "official-testdir",
                          ["go", "test", "-p", "1", "-parallel", "1", "-count=1", "-json",
                           "-run", r"^Test$/^typeparam$/^mapimp\.go$", "cmd/internal/testdir"],
                          goroot / "src", go_env, timeout=300)
    require(not stderr, "unexpected testdir stderr")
    OFFICIAL["assert_official_admission"](logs, [CASE])

    sysroot = record(evidence, "rust-sysroot", ["rustc", "--print", "sysroot"], repo, go_env)[0]
    sysbin = Path(sysroot.decode().strip()).resolve(strict=True) / "bin"
    rustv = record(evidence, "rust-version", [sysbin / "rustc", "-V"], repo, go_env)[0]
    require(rustv.decode().split()[1] == "1.93.1", "expected pinned Rust")
    with tempfile.TemporaryDirectory(prefix="rusty-gopher-stock-mapimp-") as tmp:
        work = Path(tmp).resolve(strict=True)
        source = work / "native-source"
        (source / "a").mkdir(parents=True)
        (source / "a/a.go").write_bytes(stock["test/typeparam/mapimp.dir/a.go"])
        (source / "main.go").write_bytes(stock["test/typeparam/mapimp.dir/main.go"])
        native = work / "native-go"
        record(evidence, "native-build", ["go", "build", "-p", "1", "-trimpath", "-buildvcs=false",
                                         "-o", native, "."], source, go_env | {"GO111MODULE": "off"})
        reference = record(evidence, "native-runtime", [native], source, go_env, timeout=15)
        require(reference == (b"", b""), "native direct mapimp streams differ from the official empty result")
        native.unlink()
        shutil.rmtree(source)

        live = work / "translated-stock"  # The snapshot helper admits this fixed crate name.
        record(evidence, "translate", [cli, "translate", "--source", goroot / "test/typeparam",
                                       "--official-rundir", "mapimp", "--postprocess", "none",
                                       "--out", live], work, go_env, timeout=150)
        frozen = SNAPSHOT(live, evidence / "generated")
        mapping = check_frozen_mapping(frozen)
        require(all((p,) in frozen for p in ("Cargo.toml", "Cargo.lock")), "missing frozen Cargo files")
        private = work / "build-private"
        write_private_crate(private, frozen)

        tools, home, empty = (work / name for name in ("tools", "home", "runtime-path"))
        for path in (tools, home, empty):
            path.mkdir()
        for name in ("cargo", "rustc", "rustdoc", "cc", "gcc", "as", "ar", "ld"):
            tool = sysbin / name if name in ("cargo", "rustc", "rustdoc") else shutil.which(name)
            require(tool is not None, f"missing build tool: {name}")
            (tools / name).symlink_to(Path(tool).resolve(strict=True))
        rust = {"HOME": str(home), "CARGO_HOME": str(home / "cargo"), "PATH": str(tools),
                "CARGO_INCREMENTAL": "0", "CARGO_BUILD_JOBS": "1", "CARGO_NET_OFFLINE": "true",
                "CARGO_PROFILE_DEV_DEBUG": "0"}
        runtime = rust | {"PATH": str(empty)}
        require(not shutil.which("go", path=rust["PATH"]) and not shutil.which("go", path=runtime["PATH"]),
                "Go is on the Rust build or runtime PATH")
        cargo = tools / "cargo"
        require(record(evidence, "cargo-version", [cargo, "--version"], work, rust)[0].decode().split()[1] == "1.93.1",
                "expected pinned Cargo")
        results = {}
        for profile, flags in (("debug", []), ("release", ["--release"])):
            target = work / f"target-{profile}"
            target.mkdir()
            build, _ = record(evidence, profile + "-build", [cargo, "build", "--offline", "--locked",
                              "--message-format=json", "--target-dir", target, *flags], private, rust)
            trace = build.decode().splitlines()
            bound = [
                OFFICIAL["freshly_compiled_rust_binary"](trace, target, profile, private, private.joinpath(*parts))
                for parts in mapping.values()
            ]
            require(len(bound) == 2 and bound[0] == bound[1], "both exact originals must feed the same new Rust binary")
            exe, dep_info = bound[0]
            (evidence / (profile + ".rustc-dep-info")).write_bytes(dep_info)
            output = record(evidence, profile + "-runtime", [exe], work, runtime, timeout=15)
            require(output == reference, f"{profile}: direct Go-free Rust stdout/stderr differ from native Go")
            results[profile] = {"status": "pass", "linked_originals": sorted(mapping),
                                "dep_info_sha256": sha(dep_info), "stdout_sha256": sha(output[0]),
                                "stderr_sha256": sha(output[1])}
    (evidence / "result.json").write_text(json.dumps(results, indent=2) + "\n")
    print("PASS: complete unchanged Go typeparam/mapimp.go rundir graph, direct Go and Go-free Rust debug/release")


if __name__ == "__main__":
    main()
