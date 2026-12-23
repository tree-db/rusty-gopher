"""Verify the exact optional native BigInt provider for the unchanged command.

No network or ambient Cargo home is used here. The input is a separately
authenticated Cargo 1.93.1 --versioned-dirs preseed. Copy only regular,
inventoried bytes into the app job's private Rust build area.
"""

import hashlib
import json
import os
from pathlib import Path, PurePosixPath
import re
import stat

if not __debug__:
    raise SystemExit("sealed app Rust provider requires assertions")

PRODUCTION_CARGO = (b'[package]\nname = "go2rust-output"\nversion = "0.0.0"\n'
                    b'edition = "2021"\npublish = false\n\n[dependencies]\nnum-bigint = "=0.4.6"\n')
LOCK_SHA = "f5f02ec34b8fa960f2ccc2a460142d17b72d6655c3117cadeb7d453f544fd14f"
# Exact official crates and real Cargo checksum-table byte digests from the
# previously authenticated 1.93.1 archive. Checking only the table's declared
# 'package' field would not authenticate its file entries.
CRATE_PINS = {
    "autocfg-1.5.0": ("c08606f8c3cbf4ce6ec8e28fb0014a2c086708fe954eaa885384a6165172e7e8", "e294f403fe87f13d9ef5b5fe39444ca8665a55b4356a4679a140fdf2703c1ce9", 23),
    "num-bigint-0.4.6": ("a5e44f723f1133c9deac646763579fdb3ac745e418f2a7af9cd0c431da1f20b9", "5de58f41d99fee8e7c111e8a336effccaed1b59fc9d451e9cf6150909b1e7174", 50),
    "num-integer-0.1.46": ("7969661fd2958a5cb096e56c8e1ad0444ac2bbcd0061bd28660485a44879858f", "48fdeb5353505a558f6732f489f64393580e719a8cfd49cf455d765d8e5d9685", 15),
    "num-traits-0.2.19": ("071dfc062690e90b734c0b2273ce72ad0ffa95f0c74596bc250dcfd960262841", "f3a71413c6fbec0b5a94a407c1d2ccc80807a6f511d1823b7204ea3627b7f27e", 28),
}
DIR_FLAGS = os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW
FILE_FLAGS = os.O_RDONLY | os.O_NONBLOCK | os.O_NOFOLLOW
LEAF_LIMIT = 1 << 20
TOTAL_LIMIT = 8 << 20


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def check_project(frozen):
    assert frozen["Cargo.toml"] == PRODUCTION_CARGO, "unexpected native GoJQ production Cargo profile"
    assert sha(frozen["Cargo.lock"]) == LOCK_SHA, "unexpected native GoJQ BigInt Cargo lock"
    assert "src/go_big_int.rs" in frozen, "locked provider must have its emitted active runtime module"


def file_tag(status):
    return (status.st_dev, status.st_ino, status.st_mode, status.st_nlink, status.st_size,
            status.st_mtime_ns, status.st_ctime_ns)


def read_regular(parent, name):
    first = os.stat(name, dir_fd=parent, follow_symlinks=False)
    assert stat.S_ISREG(first.st_mode) and first.st_nlink == 1 and 0 <= first.st_size <= LEAF_LIMIT, name
    with os.fdopen(os.open(name, FILE_FLAGS, dir_fd=parent), "rb") as stream:
        assert file_tag(os.fstat(stream.fileno())) == file_tag(first), name
        raw = stream.read(LEAF_LIMIT + 1)
        assert len(raw) == first.st_size and file_tag(os.fstat(stream.fileno())) == file_tag(first), name
    return raw


def open_dir(parent, name):
    first = os.stat(name, dir_fd=parent, follow_symlinks=False)
    assert stat.S_ISDIR(first.st_mode), name
    fd = os.open(name, DIR_FLAGS, dir_fd=parent)
    live = os.fstat(fd)
    if (live.st_dev, live.st_ino) != (first.st_dev, first.st_ino):
        os.close(fd)
        raise AssertionError("changed provider directory: " + name)
    return fd


def exact_entries(fd, names):
    seen = set()
    with os.scandir(fd) as scan:
        for child in scan:
            assert child.name in names and child.name not in seen, child.name
            seen.add(child.name)
    assert seen == set(names)


def crate_bytes(fd, pkg_sha, table_sha, count, budget):
    raw = read_regular(fd, ".cargo-checksum.json")
    assert sha(raw) == table_sha
    inv = json.loads(raw)
    assert set(inv) == {"files", "package"} and inv["package"] == pkg_sha
    expected = dict(inv["files"])
    assert len(expected) == count and ".cargo-checksum.json" not in expected and "Cargo.toml" in expected
    expected[".cargo-checksum.json"] = table_sha
    tree = {}
    for rel, checksum in expected.items():
        p = PurePosixPath(rel)
        assert p.as_posix() == rel and not p.is_absolute() and 1 <= len(p.parts) <= 8
        assert all(re.fullmatch(r"[A-Za-z0-9_.-]+", k) and k not in (".", "..") for k in p.parts)
        assert re.fullmatch(r"[0-9a-f]{64}", checksum)
        node = tree
        for component in p.parts[:-1]:
            node = node.setdefault(component, {})
            assert isinstance(node, dict)
        assert p.name not in node
        node[p.name] = checksum

    result = {}

    def walk(current, entries, parent):
        nonlocal budget
        exact_entries(current, entries)
        for name, entry in sorted(entries.items()):
            if isinstance(entry, dict):
                child = open_dir(current, name)
                try:
                    walk(child, entry, (*parent, name))
                finally:
                    os.close(child)
            else:
                value = read_regular(current, name)
                budget -= len(value)
                assert budget >= 0 and sha(value) == entry, name
                result["/".join((*parent, name))] = value

    walk(fd, tree, ())
    assert set(result) == set(expected)
    return result


def exact_inventory(seed):
    assert seed.is_absolute() and seed.resolve(strict=True) == seed, "native provider seed is not a physical absolute directory"
    fd = os.open(seed, DIR_FLAGS)
    result = {}
    total = 0
    try:
        exact_entries(fd, CRATE_PINS)
        for name, pin in sorted(CRATE_PINS.items()):
            child = open_dir(fd, name)
            try:
                files = crate_bytes(child, *pin, TOTAL_LIMIT - total)
            finally:
                os.close(child)
            total += sum(len(v) for v in files.values())
            assert total <= TOTAL_LIMIT, name
            result[name] = files
    finally:
        os.close(fd)
    return result


def freeze_vendor(seed, destination):
    assert seed is not None, "native GoJQ BigInt requires an explicitly supplied pinned Rust vendor preseed"
    vendor = exact_inventory(seed)
    destination.mkdir(mode=0o700)
    for name, entries in sorted(vendor.items()):
        for leaf, raw in sorted(entries.items()):
            f = destination / name / leaf
            f.parent.mkdir(mode=0o700, parents=True, exist_ok=True)
            with f.open("xb") as stream:
                wrote = stream.write(raw)
            assert wrote == len(raw)
    assert exact_inventory(destination) == vendor
    summary = {name: {"registry_sha256": p[0], "inventory_sha256": p[1], "installed_file_count": p[2]}
               for name, p in sorted(CRATE_PINS.items())}
    config = ('[source.crates-io]\nreplace-with = "sealed-gojq-vendor"\n'
              '[source.sealed-gojq-vendor]\ndirectory = ' + json.dumps(str(destination)) + '\n').encode()
    return vendor, summary, config


def fresh_executable(log, target, mode, crate, vendor, digest):
    rows = [json.loads(line) for line in log.splitlines()]
    assert [r.get("success") for r in rows if r["reason"] == "build-finished"] == [True]
    artifacts = [r for r in rows if r["reason"] == "compiler-artifact"]
    assert artifacts and all(r["fresh"] is False for r in artifacts)
    local = crate / "Cargo.toml"
    manifest_of = {vendor / name / "Cargo.toml": name for name in CRATE_PINS}
    providers = set()
    build_scripts = 0
    root = []
    for item in artifacts:
        p = Path(item["manifest_path"])
        assert p.resolve(strict=True) == p
        k = item["target"]["kind"]
        if p == local:
            assert (k == ["bin"] and item["target"]["name"] == "go2rust-output" and
                    Path(item["target"]["src_path"]) == crate / "src/main.rs" and item["profile"]["test"] is False)
            root.append(item)
        else:
            assert p in manifest_of and k in (["lib"], ["custom-build"]) and item["executable"] is None
            name, version = manifest_of[p].rsplit("-", 1)
            assert item["package_id"] == "registry+https://github.com/rust-lang/crates.io-index#" + name + "@" + version
            if k == ["lib"]:
                assert manifest_of[p] not in providers
                providers.add(manifest_of[p])
            else:
                # The authenticated Cargo JSON marks the custom-build as a
                # separately linked file, not as the selected app executable.
                assert manifest_of[p] == "num-traits-0.2.19" and item["target"]["name"] == "build-script-build"
                assert Path(item["target"]["src_path"]) == p.parent / "build.rs"
                [filename] = item["filenames"]
                script = Path(filename)
                rel = script.relative_to(target / mode / "build")
                assert re.fullmatch(r"num-traits-[0-9a-f]{16}/build-script-build", rel.as_posix())
                assert script.resolve(strict=True) == script and script.is_file()
                build_scripts += 1
    assert providers == set(CRATE_PINS) and build_scripts == 1
    [app] = root
    exe = target / mode / "go2rust-output"
    assert app["executable"] == str(exe) and str(exe) in app["filenames"]
    deps = target / mode / "deps"
    assert deps.resolve(strict=True) == deps and deps.is_dir()
    [dep] = [p for p in deps.iterdir() if re.fullmatch(r"go2rust_output-[0-9a-f]{16}\.d", p.name)]
    linked_exe = dep.with_suffix("")
    for p in (exe, linked_exe):
        info = p.lstat()
        assert p.resolve(strict=True) == p and stat.S_ISREG(info.st_mode) and 0 < info.st_size <= 256 << 20
        assert os.access(p, os.X_OK)
    assert digest(linked_exe) == digest(exe), "Cargo executable differs from the fresh rustc link"
    return exe, dep, linked_exe
