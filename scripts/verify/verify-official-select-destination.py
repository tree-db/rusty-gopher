"""Qualify stock Go chan/select4.go, not a modified or extracted branch."""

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
ORIGINAL = "chan/select4.go"
GO_DONOR = "2dc996f71b0ebafb77e64433e58333e049488a3c"
AUTHENTIC = {
  "test/chan/select4.go": [
    "500364038566baba9a65f953a01dabde30171212",
    "81c76a2927b32797f15ba99c8895f787890060dafea570845ad9f6e3be8e5b9f",
    513
  ],
  "LICENSE": [
    "2a7cf70da6e498df9c11ab6a5eaa2ddd7af34da4",
    "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad",
    1453
  ],
  "PATENTS": [
    "733099041f84fa1e58611ab2e11af51c1f26d1d2",
    "96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc",
    1303
  ],
  "src/cmd/internal/testdir/testdir_test.go": [
    "c7060898778c8875fff13401873fdaa64e4c078e",
    "a51e70082b44e158392dc4d99dfbd73b2abf2eb75caf17c8c99cd5f2035c781b",
    60874
  ]
}
FILTER = r"^Test$/^chan$/^select4\.go$"
CONTROL_SHA256 = "5c21834a505ea39e2924754b3f93458f477c752ef9d0682abe0edad3c92bbde9"
CONTROL = b"""package main

func target() *int {
	println("target")
	return new(int)
}

func main() {
	ready := make(chan int, 2)
	var cell struct {
		value int
	}
	later := make(chan int, 1)
	ready <- 7
	select {
	case cell.value = <-later:
		println("field", cell.value)
	case *target() = <-ready:
		println("received")
	}
	println("between")
	later <- 9
	select {
	case *target() = <-ready:
		println("pointer again")
	case cell.value = <-later:
		println("field", cell.value)
	}
}
"""


def load(name, rel):
    spec = importlib.util.spec_from_file_location(name, ROOT / rel)
    assert spec and spec.loader
    mod = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(mod)
    return mod


def check_run(probe, out, name, args, cwd, env, timeout=90):
    p = probe.run_recorded(out, name, args, cwd, env, timeout=timeout)
    assert p is not None and p.returncode == 0, name
    return p


def replay(work, out, raw, filename, expected, pointer_indices, compiler, probe, snap, env, build_env, run_env):
    out.mkdir()
    source, generated, proved, run_dir = (work / name for name in ("src", "translated", "verified-rust", "empty"))
    source.mkdir(parents=True)
    run_dir.mkdir()
    (source / "go.mod").write_text("module upstream.invalid/select-destination\n\ngo 1.26.3\n")
    (source / filename).write_bytes(raw)
    (out / (filename + ".source")).write_bytes(raw)
    native_binary = work / "go-oracle"
    check_run(probe, out, "go-build", ["go", "build", "-trimpath", "-buildvcs=false", "-o",
              native_binary, "./" + filename], source, env)
    native = check_run(probe, out, "go", [native_binary], run_dir, run_env)
    assert (native.stdout, native.stderr) == (b"", expected)
    check_run(probe, out, "translate", [compiler, "translate", "--source", source,
              "--entry-file", "./" + filename, "--postprocess", "none", "--out", generated], source, env)
    files = snap.readable_project_files(generated)
    archive = out / "generated"
    snap.archive_readable_project(archive, files)
    assert snap.readable_project_files(archive) == files
    (out / "generated-index.json").write_text(json.dumps({
        "/".join(parts): {"bytes": len(data), "sha256": probe.sha(data)}
        for parts, data in sorted(files.items())
    }, indent=2) + "\n")
    row, = json.loads(files[("go2rust-manifest.json",)])["files"]
    assert (row["go"], row["role"], row["sha256"]) == (filename, "production", probe.sha(raw))
    rel = PurePosixPath(row["rust"])
    assert not rel.is_absolute() and rel.parts[0] == "src" and ".." not in rel.parts and rel.suffix == ".rs"
    code = files[rel.parts].decode()
    pieces = code.split("let _g_dest_channel_0 = ")
    assert len(pieces) == 1 + len(pointer_indices)
    for block, pointer_index in zip(pieces[1:], pointer_indices):
        assert re.match(r"_g_ch_var_\d+\.clone\(\);\s*let _g_dest_channel_1 = _g_ch_var_\d+\.clone\(\);"
                        r"\s*if _g_dest_channel_0\.can_recv\(\)", block), block
        candidates = list(re.finditer(r"if _g_dest_channel_([01])\.can_recv\(\) \{\s*"
                                      r"let _g_selected_value = _g_dest_channel_\1\.recv\(\);", block))
        assert [item[1] for item in candidates] == ["0", "1"]
        ptr, = re.finditer(r"let _g_selected_place = ([A-Za-z_][A-Za-z_0-9]*)\(\);"
                           r"\s*_g_selected_place\.with_mut\(\|place\| \*place = _g_selected_value\);", block)
        index = candidates[pointer_index]
        assert ptr.start() >= index.end() and not block[index.end():ptr.start()].strip(), block
        assert re.search(r"\bfn " + ptr[1] + r"\(\)", code)
        assert len(re.findall(r"\.\w+ = _g_selected_value;", block)) == 1
    snap.archive_readable_project(proved, files)
    assert snap.readable_project_files(proved) == files
    shutil.rmtree(source)
    shutil.rmtree(generated)
    native_binary.unlink()
    receipt = {"go": {"exit": native.returncode, "stdout": len(native.stdout), "stderr": len(native.stderr)}}
    for mode in ("debug", "release"):
        assert snap.readable_project_files(proved) == files
        dest = work / ("target-" + mode)
        args = ["cargo", "build", "--offline", "--locked", "--message-format=json"]
        if mode == "release":
            args.append("--release")
        p = check_run(probe, out, mode + "-build", args, proved, build_env | {"CARGO_TARGET_DIR": str(dest)})
        binary, rule = probe.freshly_compiled_rust_binary(
            p.stdout.splitlines(), dest, mode, proved, proved.joinpath(*rel.parts)
        )
        (out / (mode + ".rustc-dep-info")).write_bytes(rule)
        assert snap.readable_project_files(proved) == files
        run = check_run(probe, out, mode, [binary], run_dir, run_env)
        assert (run.stdout, run.stderr) == (native.stdout, native.stderr), mode
        receipt[mode] = {"exit": run.returncode, "stdout": len(run.stdout), "stderr": len(run.stderr),
                         "mapped_dependency_sha256": probe.sha(rule)}
    return receipt


def check_original(root, file, metadata):
    expected_blob, expected_sha, expected_len = metadata
    raw = (root / file).read_bytes()
    assert len(raw) == expected_len and hashlib.sha256(raw).hexdigest() == expected_sha
    assert hashlib.sha1(f"blob {len(raw)}\0".encode() + raw).hexdigest() == expected_blob
    return raw


def verify_control_source():
    typed_test = ROOT / "internal/compiler/bounded_receive_destinations_test.go"
    source, = re.findall(rb"(?m)^func TestBoundedReceiveDestinationLexicalLedger[^\n]*\n"
                         rb"[ \t]+const source = \x60([^\x60]+)\x60", typed_test.read_bytes())
    if source != CONTROL or hashlib.sha256(CONTROL).hexdigest() != CONTROL_SHA256:
        raise ValueError("positive control differs from the typed Go test or pinned bytes")


def verify(compiler, out):
    assert __debug__
    verify_control_source()
    probe = load("canonical_go_testdir", "audits/go-testdir-run/run.py")
    snap = load("bounded_generated_snapshot", "scripts/verify/verify-gbe-original-builtins.py")
    out.mkdir()
    env = dict(os.environ, GOENV="off", GOWORK="off", GOFLAGS="", GOEXPERIMENT="", GOTOOLCHAIN="local",
               GOOS="linux", GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0", GOPROXY="off",
               GOSUMDB="off", GOTELEMETRY="off", GOMAXPROCS="2")
    for key in ("GODEBUG", "GOCOMPILEDEBUG", "RUSTFLAGS", "RUSTC", "RUSTC_WRAPPER", "CARGO_ENCODED_RUSTFLAGS",
                "CARGO_TARGET_DIR"):
        env.pop(key, None)

    def command(name, args):
        return check_run(probe, out, name, args, ROOT, env, timeout=30).stdout

    revision, tree = command("checkout", ["git", "--no-replace-objects", "show", "-s",
                                          "--format=%H%n%T", "HEAD"]).decode().splitlines()
    (out / "provenance.json").write_text(json.dumps(
        dict(commit=revision, tree=tree, compiler_sha256=probe.sha(compiler.read_bytes()), go_donor=GO_DONOR,
             canonical_filter=FILTER, original=ORIGINAL, pins=AUTHENTIC, control_sha256=CONTROL_SHA256,
             run=os.getenv("GITHUB_RUN_ID"),
             attempt=os.getenv("GITHUB_RUN_ATTEMPT")), indent=2) + "\n")
    assert command("go-version", ["go", "version"]) == b"go version go1.26.3 linux/amd64\n"
    goroot = Path(os.fsdecode(command("go-root", ["go", "env", "GOROOT"]).strip())).resolve(strict=True)
    original = check_original(goroot, "test/" + ORIGINAL, AUTHENTIC["test/" + ORIGINAL])
    verify_source, stdout = probe.verify_source(goroot, dict(
        name=ORIGINAL, sha256=AUTHENTIC["test/" + ORIGINAL][1], output_sha256=None
    ))
    assert verify_source == original and stdout == b""
    check_original(goroot, "src/cmd/internal/testdir/testdir_test.go", AUTHENTIC["src/cmd/internal/testdir/testdir_test.go"])
    for file in ("LICENSE", "PATENTS"):
        (out / ("GO-" + file)).write_bytes(check_original(goroot, file, AUTHENTIC[file]))
    (out / "select4.go.source").write_bytes(original)
    canonical = check_run(probe, out, "canonical", ["go", "test", "-p", "1", "-parallel", "2", "-count=1",
                    "-json", "-run", FILTER, probe.TESTDIR_PACKAGE], goroot / "src", env, timeout=300)
    probe.assert_official_admission(canonical.stdout, [ORIGINAL])
    rust = Path(os.fsdecode(command("rust-sysroot", ["rustc", "--print", "sysroot"]).strip())).resolve() / "bin"
    rv = command("rust-version", [rust / "rustc", "-vV"])
    assert b"release: 1.93.1" in rv.splitlines() and b"host: x86_64-unknown-linux-gnu" in rv.splitlines()
    with tempfile.TemporaryDirectory(prefix="rg-stock-select4-") as tmp:
        work = Path(tmp)
        tools, home, empty = (work / name for name in ("tools", "home", "empty-path"))
        for path in (tools, home, empty):
            path.mkdir()
        for name in ("cargo", "rustc", "rustdoc", "cc", "gcc", "as", "ar", "ld"):
            path = rust / name if name in ("cargo", "rustc", "rustdoc") else shutil.which(name)
            assert path
            (tools / name).symlink_to(path)
        assert shutil.which("go", path=str(tools)) is None
        run_env = {"PATH": str(empty), "HOME": str(home), "LC_ALL": "C"}
        build_env = {"PATH": str(tools), "HOME": str(home), "CARGO_HOME": str(home / "cargo"),
                     "CARGO_NET_OFFLINE": "true", "CARGO_BUILD_JOBS": "1", "CARGO_INCREMENTAL": "0"}
        native_source = replay(work / "original", out / "original", original, "select4.go", b"", (0,),
                               compiler, probe, snap, env, build_env, run_env)
        witness = replay(work / "control", out / "control", CONTROL, "pointer-ready.go", b"target\nreceived\nbetween\nfield 9\n", (1, 0),
                         compiler, probe, snap, env, build_env, run_env)
    (out / "receipt.json").write_text(json.dumps(
        dict(stock=native_source, authored_control=witness, fixed_cohort=False), indent=2) + "\n")
    print("PASS: unchanged stock chan/select4.go and a separate positive ready-pointer witness.")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("compiler", type=Path)
    parser.add_argument("evidence", type=Path)
    opts = parser.parse_args()
    verify(opts.compiler.resolve(strict=True), opts.evidence.resolve())
