#!/usr/bin/env python3
"""Unchanged Go 1.26.3 ExampleCompact and a separate positive slice-alias witness."""

import argparse
from contextlib import contextmanager
import hashlib
import json
import os
from pathlib import Path
import shutil
import stat
import subprocess
import tempfile

EXAMPLE = "ExampleCompact"
EXAMPLE_SHA256 = "8eb8bbd5ea66aa8c63fcfbb9ca4c1f961a30f4f202f36c175fad993adc7cc3d2"
SLICES_SHA256 = "8f2f5990f2189d57e530ddb8bf8224bab3e28e12d5da9f44e6d082c94228adcf"
PROFILE = "go2rust-slices-compact-profile.json"
WITNESS = "package main\n\nimport (\n\t\"fmt\"\n\tseq \"slices\"\n)\n\nfunc takeWindow(values, calls []int) []int {\n\tcalls[0]++\n\treturn values[1:7:9]\n}\n\nfunc main() {\n\tvalues := []int{111, 1, 1, 2, 2, 1, 1, 333, 444}\n\tcalls := []int{0}\n\twindow := values[1:7:9]\n\tresult := seq.Compact(takeWindow(values, calls))\n\tfmt.Println(len(window), cap(window), len(result), cap(result), calls[0])\n\tfmt.Println(values[0], values[1], values[2], values[3], values[4], values[5], values[6], values[7], values[8])\n\tresult[1] = 42\n\tfmt.Println(values[2], window[1])\n\n\tvar absent []int\n\tpresent := []int{}\n\tabsentResult := seq.Compact(absent)\n\tpresentResult := seq.Compact[[]int, int](present)\n\tfmt.Println(absentResult == nil, len(absentResult), cap(absentResult), presentResult == nil, len(presentResult), cap(presentResult))\n\n\tseparated := []int{9, 2, 9}\n\tunchanged := seq.Compact(separated)\n\tunchanged[2] = 90\n\tfmt.Println(len(unchanged), cap(unchanged), separated[0], separated[1], separated[2])\n\n\tall := []int{-4, -4, -4}\n\tone := seq.Compact(all)\n\tfmt.Println(len(one), cap(one), all[0], all[1], all[2])\n}\n".encode()
EXPECTED = "6 8 3 8 1\n111 1 2 1 0 0 0 333 444\n42 42\ntrue 0 0 false 0 0\n3 3 9 2 90\n1 3 -4 0 0\n".encode()


def digest(raw):
    return hashlib.sha256(raw).hexdigest()


def run(argv, cwd, env, receipt):
    try:
        result = subprocess.run(argv, cwd=cwd, env=env, capture_output=True, timeout=100)
    except subprocess.TimeoutExpired as exc:
        receipt.with_suffix(".stdout").write_bytes(exc.stdout or b"")
        receipt.with_suffix(".stderr").write_bytes(exc.stderr or b"")
        receipt.with_suffix(".exit-status").write_text("timeout\n")
        raise
    receipt.with_suffix(".stdout").write_bytes(result.stdout)
    receipt.with_suffix(".stderr").write_bytes(result.stderr)
    receipt.with_suffix(".exit-status").write_text(f"{result.returncode}\n")
    if result.returncode:
        raise RuntimeError(f"{argv[0]} failed ({result.returncode}); see {receipt.name}")
    return result.stdout, result.stderr


def preserve(crate, evidence):
    # Path choices come from this driver, never from the emitted map.
    # Walk open directory descriptors; stage only stable single-link
    # regular bytes from these fixed generated crates before assertions.
    if crate.name not in ("translated-stock", "translated-witness"):
        raise ValueError("unexpected generated Compact crate")
    dir_flags = os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW
    file_flags = os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK
    max_entries, max_depth = 256, 12
    max_file, max_total = 4 * 1024 * 1024, 16 * 1024 * 1024
    visited = total = 0
    files = {}

    @contextmanager
    def directory(name, parent=None):
        fd = os.open(name, dir_flags, dir_fd=parent)
        try:
            yield fd
        finally:
            os.close(fd)

    def entries(fd):
        nonlocal visited
        names = []
        with os.scandir(fd) as listing:
            for entry in listing:
                visited += 1
                if visited > max_entries:
                    raise ValueError("Compact archive exceeds 256 entries")
                names.append(entry.name)
        return sorted(names)

    def regular(info):
        return stat.S_ISREG(info.st_mode) and info.st_nlink == 1

    def identity(info):
        return (info.st_dev, info.st_ino, info.st_mode, info.st_nlink,
                info.st_size, info.st_mtime_ns, info.st_ctime_ns)

    def read_regular(fd, name):
        nonlocal total
        before = os.stat(name, dir_fd=fd, follow_symlinks=False)
        if not regular(before) or not 0 <= before.st_size <= min(max_file, max_total - total):
            raise ValueError(f"invalid or oversized Compact archive entry: {name!r}")
        with os.fdopen(os.open(name, file_flags, dir_fd=fd), "rb") as source:
            opened = os.fstat(source.fileno())
            if not regular(opened) or identity(opened) != identity(before):
                raise ValueError(f"Compact archive entry changed before read: {name!r}")
            raw = source.read(opened.st_size + 1)
            after = os.fstat(source.fileno())
            current = os.stat(name, dir_fd=fd, follow_symlinks=False)
            if (not regular(after) or identity(after) != identity(opened)
                    or identity(current) != identity(opened) or len(raw) != opened.st_size):
                raise ValueError(f"Compact archive entry changed during read: {name!r}")
        total += len(raw)
        return raw

    def rust_sources(fd, prefix):
        if len(prefix) > max_depth:
            raise ValueError("Compact archive exceeds 12 source directory levels")
        for name in entries(fd):
            info = os.stat(name, dir_fd=fd, follow_symlinks=False)
            if stat.S_ISDIR(info.st_mode):
                with directory(name, fd) as child:
                    rust_sources(child, (*prefix, name))
            elif not regular(info):
                raise ValueError(f"invalid Compact archive source entry: {name!r}")
            elif name.endswith(".rs"):
                files[(*prefix, name)] = read_regular(fd, name)

    known = {"Cargo.toml", "Cargo.lock", "LICENSE-Go", "PATENTS-Go", PROFILE,
             "go2rust-manifest.json", "go2rust-test-selection.json", "go2rust-stdlib-adapters.json"}
    with directory(crate.parent) as work, directory(crate.name, work) as root:
        for name in entries(root):
            if name in known:
                files[(name,)] = read_regular(root, name)
        with directory("src", root) as source:
            rust_sources(source, ("src",))

    evidence.mkdir(mode=0o700)
    created = {()}
    for parts, raw in files.items():
        for depth in range(1, len(parts)):
            parent = parts[:depth]
            if parent not in created:
                evidence.joinpath(*parent).mkdir(mode=0o700)
                created.add(parent)
        with evidence.joinpath(*parts).open("xb") as output:
            output.write(raw)
    return files


def verify(crate, source, original):
    profile = json.loads((crate / PROFILE).read_bytes())
    assert profile == dict(source="src/slices/slices.go", sha256=SLICES_SHA256, go_profile="go1.26.3-linux-amd64-v1")
    assert (crate / "LICENSE-Go").is_file() and (crate / "PATENTS-Go").is_file()
    rows = json.loads((crate / "go2rust-manifest.json").read_bytes())["files"]
    [row] = [row for row in rows if row["go"] == ("example_test.go" if original else "main.go")]
    assert row["role"] == ("test" if original else "production") and row["sha256"] == digest(source)
    target = (crate / row["rust"]).resolve(strict=True)
    assert target.is_relative_to(crate / "src") and target.suffix == ".rs"
    assert b"crate::go_slices::compact_adjacent_ints(" in target.read_bytes()
    assert b"fn compact_adjacent_ints" in (crate / "src/go_slices.rs").read_bytes()
    adapter = json.loads((crate / "go2rust-stdlib-adapters.json").read_bytes())
    assert "slices.Compact (Go 1.26.3, exact []int live adjacent compaction)" in adapter["provided"]
    if original:
        roots = json.loads((crate / "go2rust-test-selection.json").read_bytes())["roots"]
        assert [(row["kind"], row["name"]) for row in roots if row["selected"]] == [("example", EXAMPLE)]


def main():
    arg = argparse.ArgumentParser(description=__doc__)
    arg.add_argument("--binary", required=True, type=Path)
    arg.add_argument("--evidence", required=True, type=Path)
    args = arg.parse_args()
    binary = args.binary.resolve(strict=True)
    evidence = args.evidence.resolve()
    evidence.mkdir()
    (evidence / "compiler.sha256").write_text(digest(binary.read_bytes()) + "\n")
    here = Path.cwd()
    go = os.environ | {
        "GOENV": "off", "GOTOOLCHAIN": "local", "GOWORK": "off", "GOTELEMETRY": "off",
        "GOEXPERIMENT": "", "GOFLAGS": "", "GOPROXY": "off", "GOSUMDB": "off",
        "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0",
    }
    for name in ("GODEBUG", "GOCOMPILEDEBUG", "GO111MODULE", "RUSTFLAGS", "RUSTC_WRAPPER", "RUSTC_WORKSPACE_WRAPPER"):
        go.pop(name, None)
    assert run(["go", "version"], here, go, evidence / "go-version")[0] == b"go version go1.26.3 linux/amd64\n"
    goroot = Path(run(["go", "env", "GOROOT"], here, go, evidence / "go-root")[0].decode().strip())
    sysbin = Path(run(["rustc", "--print", "sysroot"], here, go, evidence / "rust-sysroot")[0].decode().strip()) / "bin"
    assert run([sysbin / "rustc", "-V"], here, go, evidence / "rust-version")[0].split()[1] == b"1.93.1"

    original = (goroot / "src/slices/example_test.go").read_bytes()
    assert digest(original) == EXAMPLE_SHA256
    assert digest((goroot / "src/slices/slices.go").read_bytes()) == SLICES_SHA256
    (evidence / "stock-example_test.go").write_bytes(original)
    (evidence / "stock-LICENSE").write_bytes((goroot / "LICENSE").read_bytes())
    (evidence / "witness.go.example").write_bytes(WITNESS)
    (evidence / "witness.expected.stdout").write_bytes(EXPECTED)
    (evidence / "INPUTS.sha256").write_text(
        f"{EXAMPLE_SHA256}  stock-example_test.go\n{digest(WITNESS)}  witness.go.example\n")
    canonical = run(["go", "test", "-p", "1", "-v", "-count=1", "-run", "^ExampleCompact$", "slices"],
                    here, go, evidence / "go-stock")
    assert b"--- PASS: ExampleCompact " in canonical[0] and not canonical[1]

    with tempfile.TemporaryDirectory(prefix="rusty-gopher-stock-compact-") as tmp:
        work = Path(tmp)
        stock, witness = work / "stock", work / "witness"
        stock.mkdir()
        witness.mkdir()
        (stock / "example_test.go").write_bytes(original)
        (stock / "stock.go").write_text("package slices\n")
        (witness / "main.go").write_bytes(WITNESS)
        for root in (stock, witness):
            (root / "go.mod").write_text(f"module example.invalid/stock-compact-{root.name}\n\ngo 1.26.3\n")
        go_witness = run(["go", "run", "-p", "1", "."], witness, go, evidence / "go-witness")
        assert go_witness == (EXPECTED, b"")

        out = {}
        for label, source, testmode, original_bytes in (
            ("stock", stock, ("examples", "--example-root", EXAMPLE), original),
            ("witness", witness, ("omit",), WITNESS),
        ):
            translated = work / f"translated-{label}"
            run([binary, "translate", "--source", source, "--package", ".", "--rust-layout", "legacy",
                 "--tests", *testmode, "--postprocess", "none", "--out", translated],
                work, go, evidence / f"translate-{label}")
            preserve(translated, evidence / f"generated-{label}")
            verify(translated, original_bytes, label == "stock")
            out[label] = translated
            shutil.rmtree(source)

        bin_dir, home = work / "bin", work / "home"
        bin_dir.mkdir()
        home.mkdir()
        for name in ("cargo", "rustc", "rustdoc"):
            (bin_dir / name).symlink_to((sysbin / name).resolve(strict=True))
        for name in ("cc", "gcc", "as", "ar", "ld"):
            tool = shutil.which(name)
            assert tool is not None
            (bin_dir / name).symlink_to(Path(tool).resolve(strict=True))
        assert not shutil.which("go", path=str(bin_dir)) and not stock.exists() and not witness.exists()
        rust = dict(PATH=str(bin_dir), HOME=str(home), CARGO_HOME=str(home / "cargo"),
                    CARGO_BUILD_JOBS="1", CARGO_INCREMENTAL="0", CARGO_NET_OFFLINE="true")
        assert run(["cargo", "--version"], work, rust, evidence / "cargo-version")[0].split()[1] == b"1.93.1"
        meta = json.loads(run(["cargo", "metadata", "--offline", "--locked", "--no-deps", "--format-version", "1"],
                              out["witness"], rust, evidence / "rust-witness-bin")[0])
        [program] = [t["name"] for pkg in meta["packages"] for t in pkg["targets"] if "bin" in t["kind"]]
        for mode, flags in (("debug", []), ("release", ["--release"])):
            go_free = rust | {"CARGO_TARGET_DIR": str(work / "stock-target")}
            log, _ = run(["cargo", "test", "--offline", "--locked", "--quiet", "--lib", *flags],
                         out["stock"], go_free, evidence / f"rust-stock-{mode}")
            assert b"1 passed; 0 failed" in log
            dest = work / "witness-target"
            run(["cargo", "build", "--offline", "--locked", "--quiet", *flags], out["witness"],
                rust | {"CARGO_TARGET_DIR": str(dest)}, evidence / f"build-witness-{mode}")
            result = run([dest / mode / program], out["witness"], rust, evidence / f"rust-witness-{mode}")
            assert result == go_witness
    print("PASS: untouched stock ExampleCompact; independent normal alias, tail, nil and count witness")


if __name__ == "__main__":
    main()
