#!/usr/bin/env python3
"""Replay official math/big.ExampleInt_SetString and a separate alias oracle."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import stat
import subprocess
import tempfile


if not __debug__:
    raise SystemExit("qualification assertions must be enabled")

HERE = Path(__file__).resolve().parent
BASE = runpy.run_path(str(HERE / "verify-stock-sort-search.py"))
Capture, pin, sha = BASE["Capture"], BASE["pin_input"], BASE["sha"]
read, freeze, write_json = BASE["read_project"], BASE["archive_project"], BASE["write_json"]

REVISION = "2dc996f71b0ebafb77e64433e58333e049488a3c"
STOCK_SOURCE = "src/math/big/example_test.go"
PINS = {
    STOCK_SOURCE: "61cd73006436c5a6e3367d1719f684e897714d4fc1eb18532ec51ffd19c6a3b7",
    "src/log/log.go": "57ac96bed54d29c3ed472f6af3001a6258021d123363068d3630875b7704ecf0",
    "LICENSE": "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad",
    "PATENTS": "96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc",
}
ROOT = "ExampleInt_SetString"
GOLDEN = b"420"
STUB = b"package big\n"
CONTROL = b"""package big_test
import (
	"fmt"
	integers "math/big"
)
func Example() {
	i := new(integers.Int)
	alias := i
	fmt.Println(i)
	i.SetString("644", 8)
	fmt.Println(alias)
	alias.SetString("-1844674407370955161600000000001", 10)
	fmt.Println(i)
	j := integers.NewInt(-9223372036854775808)
	fmt.Println(j)
	low := i.Cmp(j)
	high := j.Cmp(i)
	same := i.Cmp(alias)
	fmt.Println(low)
	fmt.Println(high)
	fmt.Println(same)
	distinct := new(integers.Int)
	distinct.SetString("-1844674407370955161600000000001", 10)
	equal := i.Cmp(distinct)
	fmt.Println(equal)
	distinct.SetString("+00014", 10)
	fmt.Println(distinct)
	fmt.Println(i)
	// Output:
	// 0
	// 420
	// -1844674407370955161600000000001
	// -9223372036854775808
	// -1
	// 1
	// 0
	// 0
	// 14
	// -1844674407370955161600000000001
}
"""
CONTROL_GOLDEN = b"0\n420\n-1844674407370955161600000000001\n-9223372036854775808\n-1\n1\n0\n0\n14\n-1844674407370955161600000000001"
CRATES = {
    "autocfg-1.5.0": "c08606f8c3cbf4ce6ec8e28fb0014a2c086708fe954eaa885384a6165172e7e8",
    "num-bigint-0.4.6": "a5e44f723f1133c9deac646763579fdb3ac745e418f2a7af9cd0c431da1f20b9",
    "num-integer-0.1.46": "7969661fd2958a5cb096e56c8e1ad0444ac2bbcd0061bd28660485a44879858f",
    "num-traits-0.2.19": "071dfc062690e90b734c0b2273ce72ad0ffa95f0c74596bc250dcfd960262841",
}
CARGO_SHA = "01ee31f684425f5e8fa757b2f6e4f660bc9c0e2ea4a24b049b7ca3ade7db8d4d"
LOCK_SHA = "f5f02ec34b8fa960f2ccc2a460142d17b72d6655c3117cadeb7d453f544fd14f"


def stock_golden(raw):
    pattern = rb"(?m)^func ExampleInt_SetString\(\) \{\n(.*?)^\}$"
    [body] = re.findall(pattern, raw, re.DOTALL)
    [value] = re.findall(rb"(?m)^\t// Output: ([^\r\n]+)$", body)
    return value


def project_chain(frozen, name, raw, scope, root, golden, sites):
    assert sha(frozen["Cargo.toml",]) == CARGO_SHA and sha(frozen["Cargo.lock",]) == LOCK_SHA
    manifest = json.loads(frozen["go2rust-manifest.json",])
    select = json.loads(frozen["go2rust-test-selection.json",])
    external = scope + "_test [" + scope + ".test]"
    assert manifest["schema"] == "go2rust-manifest/v1" and manifest["test_only_packages"] == [external]
    assert (select["schema"], select["mode"], select["package"]) == (
        "go2rust-test-selection/v1", "examples", scope)
    names = re.findall(rb"(?m)^func (Example\w*)\(\) \{$", raw)
    assert names.count(root.encode()) == 1
    assert sorted((x["name"].encode(), x["kind"], x["go"], x["package"], x["selected"])
                  for x in select["roots"]) == sorted(
        (x, "example", name, external, x == root.encode()) for x in names)
    files = {r["go"]: r for r in manifest["files"]}
    assert len(manifest["files"]) == 2 and set(files) == {"stock.go", name}
    entry = {"pub mod go_string;", "#[cfg(test)] mod go_example;",
             "#[cfg(test)] mod go_big_int;", "pub mod go_ptr;"}
    required = {Path("src", name + ".rs") for name in ("lib", "go_string", "go_ptr", "go_example", "go_big_int")}
    aliases = {}
    for go, owner, is_test, digest in ((name, external, True, sha(raw)), ("stock.go", scope, False, sha(STUB))):
        leaf = Path("src", "ported", Path(go).stem + ".rs")
        group = Path("src", "groups", "p_" + sha(owner.encode())[:16], "mod.rs")
        unit = "f_" + sha(go.encode())[:16]
        gate = "#[cfg(test)] " if is_test else ""
        row = files[go]
        assert (row["sha256"], row["role"], row["package"], row["rust"]) == (
            digest, "test" if is_test else "production", owner, leaf.as_posix())
        assert frozen[group.parts] == (f'{gate}#[path="../../{leaf.relative_to("src").as_posix()}"] mod {unit};\n').encode()
        entry.add(f'{gate}#[path="{group.relative_to("src").as_posix()}"] pub mod {group.parent.name};')
        required.update((leaf, group))
        aliases[group.parent / "../.." / leaf.relative_to("src")] = leaf
        if is_test:
            body = frozen[leaf.parts]
            test_name = f"{group.parent.name}::{unit}::g_{root}"
        else:
            assert frozen[leaf.parts] == b"// Generated by go2rust. Do not edit.\n"
    [header, *decl] = frozen["src", "lib.rs"].decode().splitlines()
    assert header == ("#![allow(dead_code, unused_parens, unused_labels, non_snake_case, "
                      "non_upper_case_globals, unreachable_code)]")
    assert len(decl) == len(set(decl)) == len(entry) and set(decl) == entry, decl
    assert re.findall(rb"(?m)^#\[test\]\nfn g_(Example\w*)\(\) \{$", body) == [root.encode()]
    for op, expected in sites.items():
        assert body.count(f"crate::go_big_int::{op}(".encode()) == expected
    [digits] = BASE["GOLDEN_BYTES"].findall(body)
    assert bytes(int(d) for d in digits.split(b",") if d.strip()) == golden
    runtime = frozen["src", "go_big_int.rs"]
    for token in (b"use num_bigint::BigInt;", b"type Handle = Ptr<BigInt>;", b"BigInt::parse_bytes(",
                  b"v.with_mut(|dst| *dst = n);", b"a.cmp(b)", b"n.to_str_radix(10)"):
        assert runtime.count(token) == 1
    return required, aliases, test_name


def vendor_inventory(vendor):
    assert vendor.is_dir() and not vendor.is_symlink()
    assert {p.name for p in vendor.iterdir()} == set(CRATES)
    inventory = {}
    total = 0
    for folder, digest in CRATES.items():
        root = vendor / folder
        assert root.is_dir() and not root.is_symlink()
        raw = pin(root / ".cargo-checksum.json")
        sums = json.loads(raw)
        assert set(sums) == {"files", "package"} and sums["package"] == digest
        actual = set()
        for path in root.rglob("*"):
            assert not path.is_symlink()
            if path.is_dir():
                continue
            rel = path.relative_to(root).as_posix()
            if rel == ".cargo-checksum.json":
                continue
            assert rel in sums["files"]
            info = path.lstat()
            assert stat.S_ISREG(info.st_mode) and info.st_nlink == 1 and 0 <= info.st_size <= 1 << 20
            total += info.st_size
            assert total <= 8 << 20
            pin(path, sums["files"][rel])
            actual.add(rel)
        assert actual == set(sums["files"]), folder
        inventory[folder] = {"registry_sha256": digest, "installed_file_count": len(actual),
                             "inventory_sha256": sha(raw)}
    return inventory


def retire_go(work):
    shutil.rmtree(work / "go-source")
    shutil.rmtree(work / "emitted")
    (work / "go-executable").unlink()
    assert not any((work / name).exists() for name in ("go-source", "emitted", "go-executable"))


def build_rust(record, capture, work, mode, rust, direct, frozen, archive, proof):
    required, aliases, test_name = proof
    build, target = work / (mode + "-frozen"), work / (mode + "-target")
    assert not build.exists() and not target.exists()
    freeze(build, frozen)
    assert read(archive) == read(build) == frozen
    record.mkdir(mode=0o700)
    argv = ["cargo", "test", "--no-run", "--lib", "--locked", "--offline", "--message-format=json"]
    if mode == "release":
        argv += ["--release"]
    try:
        raw, _ = capture.run(argv, build, rust | {"CARGO_TARGET_DIR": str(target)}, record / "cargo")
    finally:
        assert read(archive) == read(build) == frozen
    items = [json.loads(x) for x in raw.splitlines()]
    events = [x for x in items if x["reason"] == "compiler-artifact"]
    # The only package with our bin as a test executable must be the
    # frozen local project. Cargo also builds the vendored num-traits
    # build script; it cannot be mistaken for the Go-free test executable.
    chosen = [x for x in events if x.get("executable") and x["target"]["kind"] == ["lib"]]
    assert len(chosen) == 1
    for x in events:
        assert x["fresh"] is False
        if x.get("executable") and x not in chosen:
            assert x["target"]["kind"] == ["custom-build"]
            assert Path(x["manifest_path"]) == work.parent / "vendor" / "num-traits-0.2.19" / "Cargo.toml"
    filtered = [*chosen, *(x for x in items if x["reason"] == "build-finished")]
    binary, dep, bound = BASE["linked_test"](b"\n".join(json.dumps(x).encode() for x in filtered),
                                             target, mode, build, frozen, required, aliases)
    capture.keep(record / "rustc-dep-info.txt", dep)
    listing, err = capture.run([binary, "--list", "--format", "terse"], work, direct, record / "list")
    assert not err and listing.decode().splitlines() == [test_name + ": test"]
    raw, err = capture.run([binary, "--exact", test_name, "--test-threads", "1", "--nocapture"],
                           work, direct, record / "rust")
    assert not err and b"1 passed; 0 failed" in raw
    assert re.findall(rb"(?m)^test (.+) \.\.\. ok$", raw) == [test_name.encode()]
    assert read(archive) == read(build) == frozen
    write_json(record / "receipt.json", {"profile": mode, "test": test_name, "exit": 0,
               "no_go_path": True, "retired_go_source": True, "dep_sha256": sha(dep),
               "linked": {str(x): sha(frozen[x.parts]) for x in sorted(bound)}})


def check_default_cold_cache(work, record, capture, cli, env, tools, src, root):
    cargo_home, out = work / "cargo-cold", work / "default-cold-output"
    cargo_home.mkdir(mode=0o700)
    assert not any(cargo_home.iterdir()) and not out.exists() and not out.is_symlink()
    env = env | {"CARGO_HOME": str(cargo_home), "CARGO_NET_OFFLINE": "true",
                 "PATH": str(tools) + os.pathsep + env["PATH"]}
    assert Path(shutil.which("cargo", path=env["PATH"])) == tools / "cargo"
    # No explicit --postprocess option: this tests the ordinary default fix
    # transaction from an empty private cache, never a corrupted crate.
    argv = [cli, "translate", "--source", src, "--package", ".", "--tests", "examples",
            "--example-root", root, "--out", out]
    with tempfile.TemporaryFile(dir=work) as stdout, tempfile.TemporaryFile(dir=work) as stderr:
        try:
            proc = subprocess.run(argv, cwd=work, env=env, stdin=subprocess.DEVNULL,
                                  stdout=stdout, stderr=stderr, timeout=60, check=False)
            status, record_status = proc.returncode, str(proc.returncode)
        except subprocess.TimeoutExpired:
            status, record_status = 124, "timeout"
        except OSError:
            status, record_status = 125, "launch-error"
        capture.keep(record / "default-cold.exit-status", (record_status + "\n").encode())
        packets = {}
        for name, stream in (("stdout", stdout), ("stderr", stderr)):
            before = os.fstat(stream.fileno())
            assert stat.S_ISREG(before.st_mode) and before.st_nlink == 0 and 0 <= before.st_size <= 65536
            stream.seek(0)
            data = stream.read(before.st_size + 1)
            after = os.fstat(stream.fileno())
            assert len(data) == before.st_size and before.st_size == after.st_size and before.st_mtime_ns == after.st_mtime_ns
            capture.keep(record / ("default-cold." + name), data)
            packets[name] = data
    assert status == 2 and not packets["stdout"], status
    diag = packets["stderr"]
    for wanted in (b"postprocess resolve locked BigInt dependencies",
                   b"no matching package named \x60num-bigint\x60 found",
                   b"num-bigint 0.4.6",
                   b"use a prefilled Cargo cache or vendor configuration", b"--postprocess none",
                   b"cargo fetch --locked", b"cargo vendor --locked"):
        assert wanted in diag, diag
    assert not out.exists() and not out.is_symlink()
    assert not any(work.glob(".go2rust-stage-*"))
    write_json(record / "default-cold.json", {"initial_cargo_cache_empty": True, "mode": "default fix",
               "exit": status, "output_published": False, "stderr_sha256": sha(diag)})


def check_default_vendored(work, evidence, capture, cli, host, tools, home, sysbin, config, raw, seed, versions):
    # Reuse the sealed vendor, not the earlier build cache. The original
    # and authored runtime evidence is complete before this default check.
    evidence.mkdir(mode=0o700)
    cargo_fmt = (sysbin / "cargo-fmt").resolve(strict=True)
    assert cargo_fmt.is_file() and os.access(cargo_fmt, os.X_OK)
    (tools / "cargo-fmt").symlink_to(cargo_fmt)
    with tempfile.TemporaryDirectory(dir=work, prefix="default-vendored-") as temp:
        scratch = Path(temp).resolve()
        src, out, cargo_home = (scratch / item for item in ("go-source", "published", "cargo-home"))
        for d in (src, cargo_home, scratch / "tmp"):
            d.mkdir(mode=0o700)
        assert not any(cargo_home.iterdir()) and not os.path.lexists(out)
        name = Path(STOCK_SOURCE).name
        (src / name).write_bytes(raw)
        (src / "stock.go").write_bytes(STUB)
        (src / "go.mod").write_bytes(b"module example.invalid/stock-big-int-original\n\ngo 1.26.3\n")
        (cargo_home / "config.toml").write_bytes(config)
        capture.keep(evidence / "cargo-config.toml", config)
        env = host | {"PATH": str(tools) + os.pathsep + host["PATH"], "HOME": str(home),
                      "CARGO_HOME": str(cargo_home), "CARGO_NET_OFFLINE": "true", "CARGO_BUILD_JOBS": "2",
                      "CARGO_INCREMENTAL": "0", "TMPDIR": str(scratch / "tmp"),
                      "GOCACHE": str(scratch / "go-cache"), "GOMODCACHE": str(scratch / "go-mod-cache")}
        for tool in ("cargo", "cargo-fmt", "rustfmt", "rustc"):
            assert shutil.which(tool, path=env["PATH"]) == str(tools / tool)
        # No --postprocess flag: exercise metadata, format, fix and check
        # from the postprocessor's own cwd, not a standalone Cargo build.
        _, err = capture.run([cli, "translate", "--source", src, "--package", ".", "--tests", "examples",
                              "--example-root", ROOT, "--out", out], scratch, env, evidence / "translate")
        assert not err and not any(scratch.glob(".go2rust-stage-*"))
        assert pin(src / name, PINS[STOCK_SOURCE]) == raw and pin(cargo_home / "config.toml") == config
        published = read(out)
        for leaf in ("Cargo.toml", "Cargo.lock"):
            assert published[(leaf,)] == seed[(leaf,)]
            capture.keep(evidence / leaf, published[(leaf,)])
        key = ("go2rust-test-selection.json",)
        assert published[key] == seed[key]
        metadata = published[("go2rust-postprocess.json",)]
        receipt = json.loads(metadata)
        assert receipt["schema"] == "go2rust-postprocess/v1" and receipt["mode"] == "fix"
        assert (receipt["rustc"], receipt["cargo"]) == (versions["rustc"], versions["cargo"])
        assert receipt["rustfmt"] == subprocess.check_output(
            [tools / "rustfmt", "--version"], cwd=scratch, env=env, timeout=10).decode().strip()
        capture.keep(evidence / "postprocess.json", metadata)
        manifest = published[("go2rust-manifest.json",)]
        mapping = json.loads(manifest)
        assert mapping["schema"] == "go2rust-manifest/v1"
        [row] = [r for r in mapping["files"] if r["go"] == name]
        assert row["sha256"] == sha(raw) and row["role"] == "test"
        assert tuple(Path(row["rust"]).parts) in published
        capture.keep(evidence / "manifest.json", manifest)
        write_json(evidence / "result.json", {"exit": 0, "published": True, "mode": "default fix",
                   "config_sha256": sha(config), "lock_sha256": sha(published[("Cargo.lock",)]),
                   "manifest_sha256": sha(manifest), "postprocess_sha256": sha(metadata)})


def stage(work, record, capture, go, host, direct, tools, cli, raw, name, root, expected, sites, stock):
    work.mkdir(mode=0o700)
    record.mkdir(mode=0o700)
    src, exe, out = (work / n for n in ("go-source", "go-executable", "emitted"))
    src.mkdir(mode=0o700)
    c = "original" if stock else "control"
    scope = "example.invalid/stock-big-int-" + c
    mod = f"module {scope}\n\ngo 1.26.3\n".encode()
    (src / "go.mod").write_bytes(mod)
    (src / "stock.go").write_bytes(STUB)
    (src / name).write_bytes(raw)
    for filename, data in ((name + ".source", raw), ("go.mod.source", mod), ("stock.go.stub", STUB),
                           ("expected.stdout", expected + b"\n")):
        capture.keep(record / filename, data)
    native_env = host | {"GOCACHE": str(work.parent / "go-cache"), "GOMODCACHE": str(work.parent / "go-mod-cache")}
    capture.run([go, "test", "-c", "-p", "2", "-o", exe, "math/big" if stock else "."],
                work if stock else src, native_env, record / "go-build")
    out_go, err = capture.run([exe, "-test.run", f"^{root}$", "-test.count=1", "-test.v"],
                              work, direct, record / "go-run")
    assert not err and re.findall(rb"(?m)^=== RUN   (\w+)$", out_go) == [root.encode()]
    assert re.findall(rb"(?m)^--- PASS: (\w+) ", out_go) == [root.encode()]
    if stock:
        check_default_cold_cache(work, record, capture, cli, native_env, tools, src, root)
    capture.run([cli, "translate", "--source", src, "--package", ".", "--tests", "examples",
                 "--example-root", root, "--postprocess", "none", "--out", out],
                work, native_env, record / "translate")
    frozen = read(out)
    archive = record / "generated"
    freeze(archive, frozen)
    write_json(record / "snapshot.json", {"/".join(k): sha(v) for k, v in sorted(frozen.items())})
    proof = project_chain(frozen, name, raw, scope, root, expected, sites)
    assert pin(src / name, sha(raw)) == raw and pin(src / "stock.go") == STUB and pin(src / "go.mod") == mod
    retire_go(work)
    return frozen, archive, proof


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--binary", type=Path, required=True)
    parser.add_argument("--evidence", type=Path, required=True)
    args = parser.parse_args()
    cli, out = args.binary.resolve(strict=True), args.evidence.resolve()
    out.mkdir(mode=0o700)
    host = {"PATH": os.environ["PATH"], "HOME": os.environ["HOME"], "LC_ALL": "C",
            "GOENV": "off", "GOWORK": "off", "GOFLAGS": "", "GOEXPERIMENT": "", "GOTOOLCHAIN": "local",
            "GOARCH": "amd64", "GOAMD64": "v1", "GOOS": "linux", "CGO_ENABLED": "0",
            "GOPROXY": "off", "GOSUMDB": "off", "GOTELEMETRY": "off", "GOMAXPROCS": "2"}
    go, proxy = (shutil.which(x, path=host["PATH"]) for x in ("go", "rustc"))
    assert go and proxy
    assert subprocess.check_output([go, "version"], env=host, timeout=10) == b"go version go1.26.3 linux/amd64\n"
    goroot = Path(subprocess.check_output([go, "env", "GOROOT"], env=host, timeout=10).decode().strip()).resolve(strict=True)
    provider = host | {"RUSTUP_TOOLCHAIN": "1.93.1"}
    if os.environ.get("RUSTUP_HOME"):
        provider["RUSTUP_HOME"] = os.environ["RUSTUP_HOME"]
    sysbin = Path(subprocess.check_output([proxy, "--print", "sysroot"], env=provider,
                                          timeout=10).decode().strip()).resolve(strict=True) / "bin"
    versions = {x: subprocess.check_output([sysbin / x, "--version"], env=host, timeout=10).decode().strip()
                for x in ("rustc", "cargo")}
    assert all(v.startswith(x + " 1.93.1 ") for x, v in versions.items())
    commit, tree = (subprocess.check_output(["git", "-C", HERE, "--no-replace-objects", "rev-parse", x],
                                          timeout=10).decode().strip() for x in ("HEAD", "HEAD^{tree}"))
    assert os.environ.get("GITHUB_SHA", commit) == commit
    with cli.open("rb") as stream:
        fingerprint = hashlib.file_digest(stream, "sha256").hexdigest()
    write_json(out / "provenance.json", {"commit": commit, "tree": tree, "compiler_sha256": fingerprint,
               "go_revision": REVISION, "pinned_go_files": PINS, "pinned_rust_dependencies": CRATES,
               "rust_versions": versions, "original": "math/big." + ROOT,
               "scope": "one unchanged external stock Example plus separate author control; not all math/big or GoJQ"})
    with tempfile.TemporaryDirectory(prefix="rg-stock-big-int-") as temp:
        work = Path(temp).resolve()
        capture = Capture(work)
        pinned = {path: pin(goroot / path, digest) for path, digest in PINS.items()}
        for path in sorted(pinned):
            if path != STOCK_SOURCE:
                capture.keep(out / (Path(path).name + ".source"), pinned[path])
        raw = pinned[STOCK_SOURCE]
        assert stock_golden(raw) == GOLDEN and BASE["expected_output"](CONTROL, "Example") == CONTROL_GOLDEN
        tools, home = work / "tools", work / "home"
        tools.mkdir(mode=0o700)
        home.mkdir(mode=0o700)
        for name in ("cargo", "rustc", "rustdoc", "rustfmt"):
            (tools / name).symlink_to((sysbin / name).resolve(strict=True))
        for name in ("cc", "gcc", "as", "ar", "ld"):
            p = shutil.which(name, path=host["PATH"])
            assert p
            (tools / name).symlink_to(Path(p).resolve(strict=True))
        assert not shutil.which("go", path=str(tools))
        direct = {"PATH": "", "HOME": str(home), "LC_ALL": "C"}
        scopes = [
            ("original", raw, Path(STOCK_SOURCE).name, ROOT, GOLDEN,
             {"new_zero": 1, "new_i64": 0, "set_string": 1, "cmp": 0, "decimal": 1}, True),
            ("authored", CONTROL, "big_int_control_test.go", "Example", CONTROL_GOLDEN,
             {"new_zero": 2, "new_i64": 1, "set_string": 4, "cmp": 4, "decimal": 6}, False),
        ]
        records = {label: stage(work / label, out / label, capture, go, host, direct, tools, cli,
                                source, name, root, expected, sites, stock)
                   for label, source, name, root, expected, sites, stock in scopes}
        for cache in (work / "go-cache", work / "go-mod-cache"):
            if cache.exists():
                shutil.rmtree(cache)
            assert not cache.exists()

        # Only dependency acquisition can consult the registry. The name,
        # version and registry digest of all four crates are locked. Offline
        # qualification then uses the verified private vendor directory only.
        acquisition = work / "acquisition"
        vendor, checked, scratch = work / "vendor", work / "offline-cargo", work / "fetch-cargo"
        seed = records["original"][0]
        freeze(acquisition, {("Cargo.toml",): seed["Cargo.toml",], ("Cargo.lock",): seed["Cargo.lock",],
                             ("src", "lib.rs"): b""})
        vendor_env = {"PATH": str(tools), "HOME": str(home), "CARGO_HOME": str(scratch), "LC_ALL": "C",
                      "CARGO_REGISTRIES_CRATES_IO_PROTOCOL": "sparse", "CARGO_HTTP_TIMEOUT": "20", "CARGO_NET_RETRY": "1"}
        capture.run(["cargo", "vendor", "--locked", "--versioned-dirs", vendor],
                    acquisition, vendor_env, out / "vendor-fetch")
        assert pin(acquisition / "Cargo.toml", CARGO_SHA) == seed["Cargo.toml",]
        assert pin(acquisition / "Cargo.lock", LOCK_SHA) == seed["Cargo.lock",]
        shutil.rmtree(scratch)
        shutil.rmtree(acquisition)
        initial = vendor_inventory(vendor)
        write_json(out / "vendored-inventory.json", initial)
        checked.mkdir(mode=0o700)
        (checked / "config.toml").write_text(
            '[source.crates-io]\nreplace-with = "sealed-qualification-vendor"\n'
            '[source.sealed-qualification-vendor]\ndirectory = ' + json.dumps(str(vendor)) + "\n")
        rust = {"PATH": str(tools), "HOME": str(home), "CARGO_HOME": str(checked), "CARGO_NET_OFFLINE": "true",
                "CARGO_BUILD_JOBS": "2", "CARGO_INCREMENTAL": "0", "CARGO_PROFILE_DEV_DEBUG": "0",
                "RUSTFLAGS": "-Awarnings", "LC_ALL": "C"}
        try:
            for label, *_ in scopes:
                for mode in ("debug", "release"):
                    build_rust(out / label / mode, capture, work / label, mode, rust, direct, *records[label])
            check_default_vendored(work, out / "default-vendored", capture, cli, host, tools, home,
                                   sysbin, pin(checked / "config.toml"), raw, seed, versions)
        finally:
            assert vendor_inventory(vendor) == initial
    write_json(out / "result.json", {"roots": {"original": ROOT, "authored": "Example"},
               "profile_status": {"Go-native": "pass", "Go-free Rust debug": "pass", "Go-free Rust release": "pass"},
               "fixed_cohort_credit": 0})


if __name__ == "__main__":
    main()
