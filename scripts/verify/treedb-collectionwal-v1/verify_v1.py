#!/usr/bin/env python3
"""Qualify pinned, unchanged TreeDB WAL unit-test file slices."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import tempfile

if not __debug__:
    raise SystemExit("qualification requires Python assertions enabled")

PIN = "22da88099fea4148bbf2580222b52508132bce8b"
PACKAGE = "internal/collectionwal"
FILES = {
    "errors.go": "ef2d1f83fa15d44fc4ee1ae3952923046f6e04ab",
    "limits.go": "fbc59ca4732381843262792b60e85aebf4031e8e",
    "limits_test.go": "ab5de31b04fb4ef1a66cc107f87883f8548946fd",
    "refclass.go": "619dbe30eeacf81931884b0e5f4d974576fa6190",
    "refclass_test.go": "0ce2f4a62cc5e94d4fe76dcb9fe79da130ff6d21",
}
LICENSE_BLOB = "07cffb13c363a57d469614df63f9550342380416"
ROOTS = {
    "TestV1Limits",
    "TestValidateEncodedTransactionSize",
    "TestValidateFramePayloadSize",
    "TestValidateV1RefClass",
}
CAPABILITY_FILES = {
    "capability.go": "ee79026f7b4e97f9a2ca9722c59b1702a50a40ce",
    "capability_test.go": "c23a59c8b8c69761bf1d728cf3d1ca3c53041583",
}
CAPABILITY_ROOTS = {"TestDurableAckCapabilityNames", "TestDurableAckCapabilityEnabled"}
LIFECYCLE_FILES = {
    "errors.go": FILES["errors.go"],
    "refclass.go": FILES["refclass.go"],
    "lifecycle.go": "886c04eba69028907034d7e2739d7449a73fe52e",
    "lifecycle_test.go": "a71786d014c31fb1271a487dd83fb3b6a119e591",
}
LIFECYCLE_ROOTS = {
    "TestSideRefLifecycleStateNames", "TestProtectionReasonNames",
    "TestBackupModeNames", "TestMaintenanceBarrierSnapshotCanMutate",
}
TRAPPING_CONTROL = "package diagnostic\nimport \"testing\"\ntype Code uint8\nfunc (c Code) String() string {\n if c==0 { panic(\"zero has no name\") }\n return \"known\"\n}\nfunc TestPotentialTrapIsNotProvedPure(t *testing.T) {\n c:=Code(1); m:=map[Code]string{1:\"known\"}\n if c.String()!=m[c] { t.Fatal(\"unexpected comparison\") }\n}\n"
TRAPPING_DIAGNOSTIC = {
    "code": "unsupported",
    "path": "check_test.go",
    "line": 10,
    "column": 5,
    "detail": "separate a map, pointer or slice read from sibling calls into separate statements",
}


def sha256(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def from_pinned(repo, name, expected_blob):
    raw = subprocess.check_output(
        ["git", "-C", str(repo), "show", f"{PIN}:{name}"], timeout=20
    )
    blob = hashlib.sha1(f"blob {len(raw)}\0".encode() + raw).hexdigest()
    assert blob == expected_blob, (name, blob, expected_blob)
    return raw


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--binary", required=True, type=Path)
    parser.add_argument("--compiler-head", required=True)
    parser.add_argument("--compiler-tree", required=True)
    parser.add_argument("--treedb", required=True, type=Path)
    parser.add_argument("--out", required=True, type=Path)
    parser.add_argument("--suite", choices=("v1", "capability", "lifecycle"), default="v1")
    args = parser.parse_args()
    lifecycle = args.suite == "lifecycle"
    v1 = args.suite == "v1"
    files, roots = {
        "v1": (FILES, ROOTS),
        "capability": (CAPABILITY_FILES, CAPABILITY_ROOTS),
        "lifecycle": (LIFECYCLE_FILES, LIFECYCLE_ROOTS),
    }[args.suite]
    args.binary = args.binary.resolve()
    repo = args.treedb.resolve()
    out = args.out.resolve()
    out.mkdir(mode=0o700, exist_ok=False)
    receipts = out / "receipts"
    receipts.mkdir()

    assert subprocess.check_output(
        ["git", "-C", str(repo), "rev-parse", "HEAD"], timeout=20
    ).decode().strip() == PIN, "wrong source checkout"
    (out / "LICENSE").write_bytes(from_pinned(repo, "LICENSE", LICENSE_BLOB))
    source = out / "original-source"
    folder = source / PACKAGE
    folder.mkdir(parents=True)
    (source / "go.mod").write_text("module treedb.dev\n\ngo 1.26\n")
    for name, blob in files.items():
        (folder / name).write_bytes(from_pinned(repo, f"{PACKAGE}/{name}", blob))

    control = out / "trapping-control"
    if v1:
        control.mkdir()
        (control / "go.mod").write_text("module example.org/chkfmt\n\ngo 1.26\n")
        (control / "check_test.go").write_text(TRAPPING_CONTROL)
    generated = out / "generated-rust"
    env = dict(
        os.environ, GOTOOLCHAIN="local", GOPROXY="off", GOWORK="off",
        GOAMD64="v1", GOEXPERIMENT="", GOCOMPILEDEBUG="", GOMAXPROCS="1",
        CARGO_INCREMENTAL="0", CARGO_NET_OFFLINE="true",
    )
    env.pop("GOFLAGS", None)

    def run(tag, cmd, *, cwd=None, returncode=0, run_env=None):
        result = subprocess.run(
            list(map(str, cmd)), cwd=cwd, env=env if run_env is None else run_env,
            stdout=subprocess.PIPE, stderr=subprocess.PIPE, timeout=120,
        )
        for suffix, raw in (("stdout", result.stdout), ("stderr", result.stderr)):
            (receipts / f"{tag}.{suffix}").write_bytes(raw)
        if result.returncode != returncode:
            raise SystemExit(
                f"{tag}: exit {result.returncode}, expected {returncode}: "
                f"{result.stderr[-900:]!r} {result.stdout[-700:]!r}"
            )
        return result.stdout.decode(), result.stderr.decode()

    def go_roots(text, expected):
        got = re.findall(r"^--- PASS: (Test\w+) ", text, re.M)
        assert sorted(got) == sorted(expected), (got, expected)
        return sorted(got)

    def translate(tag, src, pkg, target, *, returncode=0):
        cmd = [args.binary, "translate", "--source", src, "--package", pkg,
               "--out", target, "--rust-layout", "legacy", "--tests", "unit-examples"]
        if v1:
            cmd += ["--postprocess", "none"]
        return run(f"{tag}-translate", cmd, returncode=returncode)

    go_version = run("go-version", ["go", "version"])[0].strip()
    assert go_version == "go version go1.26.3 linux/amd64", go_version
    rust_version = run("rust-version", ["rustc", "-Vv"])[0].strip()
    cargo_version = run("cargo-version", ["cargo", "-V"])[0].strip()
    raw_go, _ = run("original-go", ["go", "test", "-count=1", "-v", f"./{PACKAGE}"], cwd=source)
    passed_go = go_roots(raw_go, roots)

    translate("original", source, f"./{PACKAGE}", generated)
    if not v1:
        postprocess = json.loads((generated / "go2rust-postprocess.json").read_text())
        assert postprocess["schema"] == "go2rust-postprocess/v1", postprocess
        assert postprocess["mode"] == "fix", postprocess
        assert postprocess["rustfmt"].startswith("rustfmt "), postprocess
    manifest = json.loads((generated / "go2rust-manifest.json").read_text())
    entries = manifest["files"]
    assert manifest["schema"] == "go2rust-manifest/v1"
    assert len(entries) == len(files) and {x["go"] for x in entries} == {
        f"{PACKAGE}/{name}" for name in files
    }
    assert len({x["rust"] for x in entries}) == len(files)
    for x in entries:
        p = (generated / x["rust"]).resolve()
        assert p.is_relative_to(generated) and p.is_file() and p.suffix == ".rs", x
        assert p.read_bytes().startswith(b"// Generated by go2rust. Do not edit.\n"), x
        assert x["package"] == f"treedb.dev/{PACKAGE}", x
        assert x["role"] == ("test" if x["go"].endswith("_test.go") else "production"), x
        assert x["sha256"] == sha256(source / x["go"]), x

    if lifecycle:
        # Remove the only Go source used by translation from the build.
        # Reconstruct the archived original from pinned Git bytes afterward.
        shutil.rmtree(source)
        assert not source.exists()

    rust_records = {}
    with tempfile.TemporaryDirectory(prefix="collectionwal-build-", dir=out.parent) as tmp:
        tmp = Path(tmp)
        empty = tmp / "empty-path"
        empty.mkdir()
        no_go = dict(env, PATH=str(empty))
        for key in ("GOROOT", "GOPATH"):
            no_go.pop(key, None)
        assert shutil.which("go", path=no_go["PATH"]) is None
        build_env = dict(env, CARGO_TARGET_DIR=str(tmp / "cargo-target"))
        if not v1:
            rust_tools = tmp / "rust-tools"
            rust_tools.mkdir()
            for name in ("cargo", "rustc", "rustdoc", "cc", "gcc", "as", "ld", "ar"):
                tool = shutil.which(name, path=env["PATH"])
                assert tool is not None, name
                (rust_tools / name).symlink_to(tool)
            build_env["PATH"] = str(rust_tools)
            for key in ("GOROOT", "GOPATH"):
                build_env.pop(key, None)
            assert shutil.which("go", path=build_env["PATH"]) is None
        if lifecycle:
            cargo_home = tmp / "cargo-home"
            cargo_home.mkdir()
            build_env["CARGO_HOME"] = str(cargo_home)
            for isolated_env in (build_env, no_go):
                for key in ("GOMODCACHE", "GOCACHE", "GOENV"):
                    isolated_env.pop(key, None)
            assert not source.exists()
        for profile in ("debug", "release"):
            cmd = ["cargo", "test", "--no-run", "--lib", "--locked", "--offline",
                   "--message-format=json", "--manifest-path", generated / "Cargo.toml"]
            if profile == "release":
                cmd.append("--release")
            build, _ = run(f"rust-{profile}-build", cmd, cwd=generated, run_env=build_env)
            events = [json.loads(line) for line in build.splitlines()]
            [exe] = [x["executable"] for x in events if x.get("reason") == "compiler-artifact"
                     and x.get("profile", {}).get("test") and x.get("executable")]
            listing, _ = run(f"rust-{profile}-list", [exe, "--list", "--format", "terse"], run_env=no_go)
            listed = [symbol.rsplit("::", 1)[-1] for symbol in re.findall(r"^(\S+): test$", listing, re.M)]
            assert sorted(listed) == sorted("g_" + v for v in roots), listed
            raw_rust, _ = run(f"rust-{profile}-run", [exe, "--test-threads", "1"], run_env=no_go)
            passed = re.findall(r"^test (\S+) \.\.\. ok$", raw_rust, re.M)
            passed = sorted(x.rsplit("::", 1)[-1][2:] for x in passed)
            assert passed == passed_go
            assert f"test result: ok. {len(roots)} passed; 0 failed; 0 ignored;" in raw_rust
            rust_records[profile] = {"original_roots": passed, "go_on_runtime_path": False}
            if lifecycle:
                assert not source.exists()
                rust_records[profile].update(
                    original_root_count=len(passed), go_on_build_path=False,
                    original_source_absent=True,
                )

        if v1:
            negative_go, _ = run("trapping-control-go", ["go", "test", "-count=1", "-v", "."], cwd=control)
            go_roots(negative_go, {"TestPotentialTrapIsNotProvedPure"})
            negative_out = tmp / "must-not-exist"
            negative_stdout, negative_stderr = translate(
                "trapping-control", control, ".", negative_out, returncode=2
            )
            assert not negative_out.exists(), "an atomic refusal left an output crate"
            diagnostics = []
            for line in (negative_stderr + "\n" + negative_stdout).splitlines():
                try:
                    row = json.loads(line)
                except ValueError:
                    continue
                if isinstance(row, dict) and "code" in row:
                    diagnostics.append(row)
            assert diagnostics == [TRAPPING_DIAGNOSTIC], diagnostics

    if lifecycle:
        folder.mkdir(parents=True)
        (source / "go.mod").write_text("module treedb.dev\n\ngo 1.26\n")
        for name, blob in files.items():
            (folder / name).write_bytes(from_pinned(repo, f"{PACKAGE}/{name}", blob))

    results = {
        "compiler_head": args.compiler_head,
        "compiler_tree": args.compiler_tree,
        "compiler_sha256": sha256(args.binary),
        "verifier_sha256": sha256(Path(__file__).resolve()),
        "treedb": PIN,
        "source_blobs": {f"{PACKAGE}/{name}": blob for name, blob in files.items()},
        "license_blob": LICENSE_BLOB,
        "go_version": go_version,
        "rust_version": rust_version,
        "cargo_version": cargo_version,
        "stock_go_original_roots": passed_go,
        "generated_rust": rust_records,
    }
    if not v1:
        results["suite"] = f"{args.suite}-file-slice"
        results["default_postprocess"] = postprocess
    else:
        results["trapping_control"] = {
            "native_go": "passed", "rust_translation": "exact atomic refusal",
            "diagnostic": TRAPPING_DIAGNOSTIC,
        }
    if lifecycle:
        results["stock_go_original_root_count"] = len(passed_go)
    data = json.dumps(results, indent=2, sort_keys=True) + "\n"
    (out / "results.json").write_text(data)
    assert not (generated / "target").exists()
    checksums = [
        f"{sha256(p)}  ./{p.relative_to(out).as_posix()}\n"
        for p in sorted(out.rglob("*")) if p.is_file()
    ]
    (out / "SHA256SUMS").write_text("".join(checksums))
    print(data, end="")


if __name__ == "__main__":
    main()
