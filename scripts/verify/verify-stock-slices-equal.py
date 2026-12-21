#!/usr/bin/env python3
"""Replay unchanged stock Go 1.26.3 slices.ExampleEqual, not the slices package."""
import hashlib
import json
import os
from contextlib import contextmanager
from pathlib import Path
import re
import shutil
import stat
import subprocess
import sys
import tempfile


ROOT = "ExampleEqual"
GO_COMMIT = "2dc996f71b0ebafb77e64433e58333e049488a3c"
PINS = {
    "src/slices/example_test.go": "8eb8bbd5ea66aa8c63fcfbb9ca4c1f961a30f4f202f36c175fad993adc7cc3d2",
    "src/slices/slices.go": "8f2f5990f2189d57e530ddb8bf8224bab3e28e12d5da9f44e6d082c94228adcf",
    "LICENSE": "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad",
    "PATENTS": "96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc",
}
MODULE = b"module example.invalid/stock-slices-equal-probe\n\ngo 1.26.3\n"
ANCHOR = b"package slices\n"
DIR = os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW
FILE = os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK


def digest(data):
    return hashlib.sha256(data).hexdigest()


def write_json(path, obj):
    path.write_text(json.dumps(obj, indent=2, sort_keys=True) + "\n", encoding="utf-8")


def run(out, name, argv, cwd, env, timeout=15):
    with (out / f"{name}.stdout").open("xb") as stdout, (out / f"{name}.stderr").open("xb") as stderr:
        try:
            code = subprocess.run(argv, cwd=cwd, env=env, stdin=subprocess.DEVNULL,
                                  stdout=stdout, stderr=stderr, timeout=timeout).returncode
        except subprocess.TimeoutExpired:
            code = 124
        except OSError as error:
            stderr.write(f"{error}\n".encode())
            code = 126
    (out / f"{name}.exit-status").write_text(f"{code}\n", encoding="ascii")
    if code != 0:
        raise RuntimeError(f"{name} exited {code}; see raw evidence")
    return (out / f"{name}.stdout").read_bytes()


@contextmanager
def directory(path, parent=None):
    fd = os.open(path, DIR, dir_fd=parent)
    try:
        yield fd
    finally:
        os.close(fd)


def regular(meta):
    return stat.S_ISREG(meta.st_mode) and meta.st_nlink == 1


def ident(meta):
    return meta.st_dev, meta.st_ino, meta.st_size, meta.st_ctime_ns, meta.st_mtime_ns


def leaf(parent, name, cap):
    old = os.stat(name, dir_fd=parent, follow_symlinks=False)
    if not regular(old) or not 0 <= old.st_size <= cap:
        raise ValueError(f"not a bounded single-link regular file: {name!r}")
    with os.fdopen(os.open(name, FILE, dir_fd=parent), "rb") as source:
        before = os.fstat(source.fileno())
        if not regular(before) or ident(before) != ident(old):
            raise ValueError(f"file changed before archive read: {name!r}")
        data = source.read(before.st_size + 1)
        after = os.fstat(source.fileno())
        if not regular(after) or ident(after) != ident(before) or len(data) != before.st_size:
            raise ValueError(f"file changed during archive read: {name!r}")
    return data


def snapshot(work, dest):
    visited = used = 0
    selected = {}

    def names(fd):
        nonlocal visited
        result = []
        with os.scandir(fd) as entries:
            for item in entries:
                visited += 1
                if visited > 256:
                    raise ValueError("generated archive exceeds 256 entries")
                result.append(item.name)
        return sorted(result)

    def add(fd, name, parts):
        nonlocal used
        data = leaf(fd, name, min(4 * 1024**2, 16 * 1024**2 - used))
        selected[parts] = data
        used += len(data)

    def rust_tree(fd, parts):
        if len(parts) > 12:
            raise ValueError("generated Rust source depth exceeds 12")
        for name in names(fd):
            kind = os.stat(name, dir_fd=fd, follow_symlinks=False)
            if stat.S_ISDIR(kind.st_mode):
                with directory(name, fd) as child:
                    rust_tree(child, (*parts, name))
            elif not regular(kind):
                raise ValueError(f"not a regular generated source entry: {name!r}")
            elif name.endswith(".rs"):
                add(fd, name, (*parts, name))

    with directory(work) as parent, directory("rust", parent) as crate:
        for name in names(crate):
            if name in {"Cargo.toml", "Cargo.lock"} or (name.startswith("go2rust-") and name.endswith(".json")):
                add(crate, name, (name,))
        with directory("src", crate) as rust:
            rust_tree(rust, ("src",))

    dest.mkdir(mode=0o700)
    made = {()}
    for parts, data in selected.items():
        for i in range(1, len(parts)):
            directory_parts = parts[:i]
            if directory_parts not in made:
                dest.joinpath(*directory_parts).mkdir(mode=0o700)
                made.add(directory_parts)
        with dest.joinpath(*parts).open("xb") as target:
            target.write(data)


def runtime_env(work):
    paths = {name: work / leaf for name, leaf in (
        ("PATH", "empty-path"), ("HOME", "home"), ("TMPDIR", "tmp"),
    )}
    for path in paths.values():
        path.mkdir()
    cwd = work / "run"
    cwd.mkdir()
    env = {name: str(path) for name, path in paths.items()}
    assert shutil.which("go", path=env["PATH"]) is None
    return cwd, env


def cargo_test_executable(build_stdout, target, mode):
    events = [json.loads(line) for line in build_stdout.splitlines() if line]
    assert [row["success"] for row in events if row["reason"] == "build-finished"] == [True]
    [exe] = [Path(row["executable"]) for row in events if row["reason"] == "compiler-artifact"
             and row.get("executable") and row["profile"]["test"] and row["target"]["kind"] == ["lib"]]
    actual = exe.resolve(strict=True)
    assert exe.is_absolute() and not exe.is_symlink() and actual.is_file()
    assert actual.is_relative_to(target.resolve(strict=True) / mode / "deps")
    return actual


def verify(out, binary):
    goenv = dict(os.environ, GOENV="off", GOWORK="off", GOFLAGS="", GOEXPERIMENT="",
                 GOTOOLCHAIN="local", GOPROXY="off", GOSUMDB="off", GOOS="linux", GOARCH="amd64",
                 GOAMD64="v1", CGO_ENABLED="0", GOMAXPROCS="2", GOTELEMETRY="off")
    for name in ("GODEBUG", "GOCOMPILEDEBUG", "GOCACHEPROG", "GOROOT"):
        goenv.pop(name, None)
    assert run(out, "go-version", ["go", "version"], Path.cwd(), goenv) == b"go version go1.26.3 linux/amd64\n"
    goroot = Path(run(out, "go-root", ["go", "env", "GOROOT"], Path.cwd(), goenv).decode().strip()).resolve(strict=True)

    original = out / "original"
    original.mkdir(mode=0o700)
    for rel, expected in PINS.items():
        p = goroot / rel
        with directory(p.parent) as parent:
            data = leaf(parent, p.name, 1024**2)
        assert digest(data) == expected, rel
        (original / p.name).write_bytes(data)
    example = (original / "example_test.go").read_bytes()
    roots = re.findall(rb"^func (Example[A-Za-z0-9_]+)\(\) \{$", example, re.M)
    expected_roots = {name.decode("ascii") for name in roots}
    assert len(roots) == len(expected_roots) == 41 and ROOT in expected_roots
    write_json(out / "source.json", {"go_commit": GO_COMMIT, "goroot": str(goroot), "pins": PINS,
                                    "native_package": "slices", "selected": [ROOT],
                                    "not_selected": sorted(expected_roots - {ROOT}),
                                    "bridge_anchor_sha256": digest(ANCHOR),
                                    "compiler_sha256": digest(binary.read_bytes()),
                                    "scope": "stdout example only; the stock slices implementation is not ported"})
    run(out, "compiler-build-info", ["go", "version", "-m", binary], Path.cwd(), goenv)
    # Build diagnostics have their own streams. Go's original Example
    # wrapper checks the stdout fixture; its direct process stderr remains raw.
    with tempfile.TemporaryDirectory(prefix="go2rust-stock-slices-equal-native-") as tmp:
        work = Path(tmp)
        cwd, empty = runtime_env(work)
        native = work / "example.test"
        run(out, "go-example-build", ["go", "test", "-p", "1", "-c", "-o", native, "slices"],
            goroot, goenv, timeout=70)
        assert not native.is_symlink() and native.is_file()
        result = run(out, "go-example-runtime", [native, "-test.run", "^" + ROOT + "$",
                                                "-test.v", "-test.count=1"], cwd, empty).decode()
        assert re.findall(r"^=== RUN   (.+)$", result, re.M) == [ROOT], result
        assert re.findall(r"^--- PASS: (\S+) \(", result, re.M) == [ROOT], result
        assert result.splitlines()[-1] == "PASS", result
        assert (out / "go-example-runtime.stderr").read_bytes() == b""

    rustbin = Path(run(out, "rust-sysroot", ["rustc", "--print", "sysroot"], Path.cwd(), os.environ).decode().strip()) / "bin"
    version = run(out, "rust-version", [rustbin / "rustc", "-vV"], Path.cwd(), os.environ)
    assert b"release: 1.93.1\n" in version and b"host: x86_64-unknown-linux-gnu\n" in version

    with tempfile.TemporaryDirectory(prefix="go2rust-stock-slices-equal-") as tmp:
        work = Path(tmp)
        bridge = work / "bridge"
        bridge.mkdir()
        (bridge / "example_test.go").write_bytes(example)
        (bridge / "go.mod").write_bytes(MODULE)
        (bridge / "stock.go").write_bytes(ANCHOR)
        crate = work / "rust"
        run(out, "translate", [binary, "translate", "--source", bridge, "--package", ".", "--rust-layout", "legacy",
                                "--tests", "examples", "--example-root", ROOT, "--postprocess", "none",
                                "--out", crate], work, goenv, timeout=80)
        evidence = out / "generated"
        snapshot(work, evidence)
        assert (bridge / "example_test.go").read_bytes() == example
        shutil.rmtree(bridge)
        selection = json.loads((evidence / "go2rust-test-selection.json").read_bytes())
        rows = selection["roots"]
        assert selection["mode"] == "examples" and len(rows) == 41
        assert {row["name"] for row in rows} == expected_roots
        assert all(row["go"] == "example_test.go" and row["kind"] == "example" for row in rows)
        assert [row["name"] for row in rows if row["selected"]] == [ROOT]
        assert all(row["reason"] == "stdout example not selected by --example-root" for row in rows if not row["selected"])
        pairs = json.loads((evidence / "go2rust-manifest.json").read_bytes())["files"]
        assert len(pairs) == 2 and {p["go"] for p in pairs} == {"stock.go", "example_test.go"}
        original_row = next(p for p in pairs if p["go"] == "example_test.go")
        anchor_row = next(p for p in pairs if p["go"] == "stock.go")
        assert original_row["role"] == "test" and original_row["sha256"] == digest(example)
        assert anchor_row["role"] == "production" and anchor_row["sha256"] == digest(ANCHOR)
        test_file = (evidence / original_row["rust"]).resolve(strict=True)
        assert test_file.is_relative_to((evidence / "src").resolve(strict=True))
        code = test_file.read_bytes()
        assert code.count(b"crate::go_slices::equal(") == 2 and b"fn g_ExampleEqual" in code
        adapter = json.loads((evidence / "go2rust-stdlib-adapters.json").read_bytes())
        assert "slices.Equal (string/int)" in adapter["provided"]

        tools = work / "tools"
        tools.mkdir()
        for name in ("rustc", "rustdoc", "cargo"):
            (tools / name).symlink_to((rustbin / name).resolve(strict=True))
        for name in ("cc", "gcc", "ld", "as", "ar"):
            (tools / name).symlink_to(Path(shutil.which(name)).resolve(strict=True))
        assert shutil.which("go", path=str(tools)) is None
        cwd, empty = runtime_env(work)
        for mode in ("debug", "release"):
            target = work / f"target-{mode}"
            build_env = dict(empty, PATH=str(tools), CARGO_HOME=str(Path(empty["HOME"]) / "cargo"),
                             CARGO_NET_OFFLINE="true", CARGO_BUILD_JOBS="1", CARGO_INCREMENTAL="0",
                             CARGO_TARGET_DIR=str(target))
            flags = ["--release"] if mode == "release" else []
            build = run(out, f"rust-{mode}-build", [tools / "cargo", "test", "--offline", "--locked",
                        "--lib", "--no-run", "--message-format=json", *flags], crate, build_env, timeout=60)
            exe = cargo_test_executable(build, target, mode)
            listing = run(out, f"rust-{mode}-list", [exe, "--list", "--format", "terse"],
                          cwd, empty, timeout=8).decode()
            [root] = [line.removesuffix(": test") for line in listing.splitlines() if line.endswith(": test")]
            assert re.fullmatch(r"(?:[A-Za-z_]\w*::)*g_ExampleEqual", root), root
            assert not any(line.endswith(": benchmark") for line in listing.splitlines())
            # Preserve stderr instead of letting libtest capture it, while
            # the generated Go Example wrapper still asserts original stdout.
            result = run(out, f"rust-{mode}-runtime", [exe, "--exact", root, "--nocapture", "--test-threads=1"],
                         cwd, empty, timeout=10).decode()
            assert re.findall(r"^test ([^\n]+) \.\.\. ok$", result, re.M) == [root], result
            assert "test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out" in result
            assert (out / f"rust-{mode}-runtime.stderr").read_bytes() == b""


def main():
    if not __debug__ or len(sys.argv) != 3:
        raise SystemExit("usage: python3 -IB verify-stock-slices-equal.py BUILT_COMPILER NEW_EVIDENCE_DIR")
    compiler = Path(sys.argv[1]).resolve(strict=True)
    out = Path(sys.argv[2]).absolute()
    out.mkdir(mode=0o700)
    try:
        verify(out, compiler)
    except Exception:
        write_json(out / "status.json", {"status": "failed", "scope": ROOT})
        raise
    write_json(out / "status.json", {"status": "pass", "scope": ROOT, "profiles": ["Go", "Rust debug", "Rust release"]})
    print("PASS: authentic slices.ExampleEqual stdout assertions and empty runtime stderr, Go and Go-free Rust debug/release")


if __name__ == "__main__":
    main()
