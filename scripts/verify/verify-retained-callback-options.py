#!/usr/bin/env python3
"""Retained callback/option replay with separately scoped untouched GoJQ native evidence."""
import argparse
import hashlib
import json
import os
from pathlib import Path, PurePosixPath
import re
import runpy
import shutil
import stat
import subprocess
import tempfile

if not __debug__:
    raise SystemExit("qualification assertions must remain enabled")

HERE = Path(__file__).resolve().parent
support = runpy.run_path(str(HERE / "verify-stock-immediate-fresh-receiver.py"))
numeric = runpy.run_path(str(HERE / "verify-gojq-numbered-int64.py"))
Capture, archive_project, read_project, pin_input, sha, note = (
    support[k] for k in ("Capture", "archive_project", "read_project", "pin_input", "sha", "write_json")
)
PIN = "f4c2cfe4c7ef54436cc791250bc66cf33dc44c7b"
ORIGINAL_TEST = "TestWithFunctionDuplicateName"
ORIGINAL_PINS = {
    "option.go": "f1a110fae3d549fd1973a62595fde1c04afc6dd6",
    "option_test.go": "75bbf4fcb91716b7f0bd7bab1e9a8b6df51743a9",
}
MODULE = "example.invalid/retained-options"
WITNESS = "d6009a5ea5cee58bcb4727f38ea456d336f5fee242226fe7decb1267d56a23ed"
WITNESS_MAIN = "7401806015b20cde80d2e812b441ae0513713bc94f7b71bf0c0ebe45ef76dc9b"
EXPECTED = (b"2 9 13 260 4\ntrue true true\n9 2 2 11 true true\n67\n18 true true false true\ntrue\n", b"")
GIT_SCOPE = {
    "GIT_CONFIG_GLOBAL": "/dev/null", "GIT_CONFIG_NOSYSTEM": "1",
    "GIT_NO_LAZY_FETCH": "1", "GIT_NO_REPLACE_OBJECTS": "1",
    "GIT_OPTIONAL_LOCKS": "0", "GIT_TERMINAL_PROMPT": "0",
}


def git_blob(data):
    return hashlib.sha1(f"blob {len(data)}\0".encode() + data).hexdigest()


def original_snapshot(cap, work, out, checkout, env):
    folder = work / "gojq-original"
    folder.mkdir(mode=0o700)
    command = ["git", "--no-replace-objects", "-C", checkout]
    scoped = env | GIT_SCOPE
    rev, err = cap.run(command + ["rev-parse", "HEAD"], work, scoped, out / "upstream-head")
    assert rev == PIN.encode() + b"\n" and not err
    raw, err = cap.run(command + ["ls-tree", "-rz", "--full-tree", PIN],
                       work, scoped, out / "upstream-tree")
    assert raw.endswith(b"\0") and not err
    rows = []
    known = set()
    for entry in raw[:-1].split(b"\0"):
        mode, kind, oid_path = entry.split(b" ", 2)
        oid, name = oid_path.split(b"\t", 1)
        assert mode in (b"100644", b"100755") and kind == b"blob" and re.fullmatch(rb"[0-9a-f]{40}", oid)
        name = name.decode("utf-8", "strict")
        path = PurePosixPath(name)
        assert not path.is_absolute() and path.as_posix() == name
        assert all(x not in ("", ".", "..", ".git") for x in path.parts) and name not in known
        known.add(name)
        rows.append((name, oid, mode))
    assert 0 < len(rows) <= 256 and set(ORIGINAL_PINS) | {"go.mod", "go.sum", "LICENSE"} <= known
    # Read Git object bytes, not an arbitrary working tree, overlay, filter
    # or archive extractor. The sole batch stdout is a private bounded file.
    maximum = 16 * 1024 * 1024
    material = {}
    with tempfile.TemporaryFile(dir=work) as stream:
        subprocess.run(command + ["cat-file", "--batch"], input=b"\n".join(x[1] for x in rows) + b"\n",
                       cwd=work, env=scoped, stdout=stream, stderr=subprocess.DEVNULL,
                       timeout=60, check=True)
        before = os.fstat(stream.fileno())
        assert stat.S_ISREG(before.st_mode) and before.st_nlink == 0 and 0 < before.st_size <= maximum
        stream.seek(0)
        for name, oid, mode in rows:
            tag, kind, n = stream.readline(128).rstrip(b"\n").split()
            length = int(n)
            assert tag == oid and kind == b"blob" and 0 <= length <= 2 * 1024 * 1024
            data = stream.read(length)
            assert len(data) == length and stream.read(1) == b"\n" and git_blob(data) == oid.decode()
            dst = folder / name
            dst.parent.mkdir(mode=0o700, parents=True, exist_ok=True)
            assert dst.parent.resolve(strict=True) == dst.parent
            with dst.open("xb") as file:
                assert file.write(data) == len(data)
            os.chmod(dst, 0o700 if mode == b"100755" else 0o600)
            material[name] = sha(data)
            if name in ORIGINAL_PINS or name in ("go.mod", "go.sum", "LICENSE"):
                assert ORIGINAL_PINS.get(name, oid.decode()) == oid.decode()
                cap.keep(out / name, data)
        after = os.fstat(stream.fileno())
        assert stream.read(1) == b"" and support["identity"](before) == support["identity"](after)
    return folder, material


def verify_original_native(cap, work, out, go, checkout, env):
    out.mkdir(mode=0o700)
    source, material = original_snapshot(cap, work, out, checkout, env)
    root = "^" + ORIGINAL_TEST + "$"
    flags = ["-mod=readonly", "-p=1", "-buildvcs=false"]
    log, err = cap.run([go, "test", *flags, "-count=1", "-json", "-run", root, "."],
                       source, env, out / "native-go-json")
    assert not err
    events = [json.loads(line) for line in log.splitlines()]
    assert [row["Test"] for row in events if row.get("Action") == "run" and row.get("Test")] == [ORIGINAL_TEST]
    assert [row["Test"] for row in events if row.get("Action") == "pass" and row.get("Test")] == [ORIGINAL_TEST]
    assert not any(row.get("Action") in ("skip", "fail") and row.get("Test") for row in events)
    binary = work / "gojq-original-selected.test"
    cap.run([go, "test", *flags, "-c", "-o", binary, "."], source, env, out / "native-go-build")
    assert binary.is_file() and binary.resolve(strict=True) == binary
    empty = work / "original-empty-path"
    empty.mkdir(mode=0o700)
    direct = {"PATH": str(empty), "HOME": str(work), "LANG": "C"}
    assert cap.run([binary, "-test.list", root], source, direct, out / "native-go-list") == (
        ORIGINAL_TEST.encode() + b"\n", b"")
    run, stderr = cap.run([binary, "-test.run", root, "-test.v"], source, direct, out / "native-go-runtime")
    [start, end, pass_line] = run.splitlines()
    assert start == b"=== RUN   " + ORIGINAL_TEST.encode() and pass_line == b"PASS" and not stderr
    assert re.fullmatch(rb"--- PASS: " + ORIGINAL_TEST.encode() + rb" \([0-9.]+s\)", end)
    assert all(sha(pin_input(source / name)) == material[name] for name in ORIGINAL_PINS)
    binary.unlink()
    note(out / "scope.json", {
        "pin": PIN, "original_native": ORIGINAL_TEST, "archived_checkout": False,
        "verified_source_files": material, "original_rust": "not executed; distinct runtime lane",
    })


def authored_chain(frozen, originals):
    snapshot = {"/".join(k): v for k, v in frozen.items()}
    entry = "src/main.rs"
    actual, aliases, declarations, leaves, groups = {entry}, {}, set(), {}, {}
    top = snapshot[entry].decode().splitlines()
    manifest = json.loads(snapshot["go2rust-manifest.json"])
    assert manifest["schema"] == "go2rust-manifest/v1" and not manifest.get("test_only_packages")
    rows = manifest["files"]
    assert len(rows) == 2 and {r["go"] for r in rows} == set(originals)
    for r in rows:
        source_name = r["go"]
        package_name = MODULE if source_name == "main.go" else MODULE + "/cases"
        group = "p_" + sha(package_name.encode())[:16]
        unit = "f_" + sha(source_name.encode())[:16]
        leaf = "src/ported/" + source_name.removesuffix(".go") + ".rs"
        group_file = f"src/groups/{group}/mod.rs"
        declared = f'#[path="groups/{group}/mod.rs"] pub mod {group};'
        module = snapshot[group_file].decode().splitlines()
        assert top.count(declared) == 1
        assert module.count(f'#[path="../../{leaf.removeprefix("src/")}"] mod {unit};') == 1
        exports = ("g_main",) if source_name == "main.go" else ("g_Run", "g_Absent")
        for export in exports:
            assert len([s for s in module if s.startswith(f"pub use {unit}::") and
                        re.search(r"\b" + export + r"\b", s)]) == 1
        assert (r["rust"], r["sha256"], r["package"], r["role"]) == (
            leaf, sha(originals[source_name]), package_name, "production")
        declarations.add(declared)
        actual.update((leaf, group_file))
        aliases[Path(f"src/groups/{group}/../../{leaf.removeprefix('src/')}")] = Path(leaf)
        leaves[source_name], groups[source_name] = leaf, group
    assert len(declarations) == 2
    assert top.count(f"fn main() {{ crate::{groups['main.go']}::g_main(); }}") == 1
    assert snapshot["Cargo.toml"] == (b'[package]\nname = "go2rust-output"\nversion = "0.0.0"\n'
                                     b'edition = "2021"\npublish = false\n')
    for line in top:
        if line in declarations or not re.search(r"\bmod\s", line):
            continue
        m = re.fullmatch(r"(?:pub(?:\(crate\))? )?mod (go_[a-z0-9_]+);", line)
        assert m
        actual.add("src/" + m[1] + ".rs")
    assert {"src/go_retained_callback.rs", "src/go_closed_any.rs", "src/go_map.rs",
            "src/go_slice.rs", "src/go_ptr.rs"} <= actual
    assert actual == {name for name in snapshot if name.endswith(".rs")}
    provider = "cases/callbacks.go"
    body = snapshot[leaves[provider]]
    assert body.count(b"crate::go_retained_callback::merge(") == 1
    assert body.count(b"crate::go_retained_callback::OptionHandle::new(") == 7
    assert b"g_late" in body
    holder = ("#[derive(Clone, Debug, Default)]\npub struct g_holder {\n"
              "pub g_run: crate::go_retained_callback::Callback,\n"
              f"pub g_opt: crate::{groups[provider]}::g_option,\n"
              "}\n").encode()
    assert body.count(holder) == 1
    caller = snapshot[leaves["main.go"]]
    assert caller.count(f"crate::{groups[provider]}::g_Absent(None)".encode()) == 1
    assert b"crate::go_retained_callback" not in caller
    runtime = snapshot["src/go_retained_callback.rs"]
    assert b"Option<Box<[Leaf; 64]>>" in runtime and b"otherwise: pick(previous, 64)" in runtime
    return Path(entry), {Path(s) for s in actual}, aliases

def replay_authored(cap, work, out, compiler, go, host):
    out.mkdir(mode=0o700)
    originals = {
        "main.go": pin_input(HERE / "retained-callback-options-main.go.txt", WITNESS_MAIN),
        "cases/callbacks.go": pin_input(HERE / "retained-callback-options-witness.go.txt", WITNESS),
    }
    module = work / "source"
    module.mkdir(mode=0o700)
    (module / "cases").mkdir(mode=0o700)
    all_inputs = originals | {"go.mod": f"module {MODULE}\n\ngo 1.26.3\n".encode()}
    for name, data in all_inputs.items():
        (module / name).write_bytes(data)
        cap.keep(out / (name.replace("/", "-") + ".source"), data)
    bin_go = work / "authored-native"
    cap.run([go, "build", "-p=1", "-mod=readonly", "-buildvcs=false", "-o", bin_go, "."],
            module, host, out / "go-build")
    tools, empty, home = (work / n for n in ("tools", "empty", "rust-home"))
    for folder in (tools, empty, home):
        folder.mkdir(mode=0o700)
    direct = {"PATH": str(empty), "HOME": str(home), "LANG": "C"}
    assert cap.run([bin_go], work, direct, out / "go-runtime") == EXPECTED
    bin_go.unlink()

    output = work / "translation"
    cap.run([compiler, "translate", "--source", module, "--package", ".", "--tests", "omit",
             "--postprocess", "none", "--out", output], work, host, out / "translate")
    frozen = read_project(output)
    assert len(frozen) <= 48 and sum(map(len, frozen.values())) <= 1024 * 1024
    archive = out / "generated"
    archive_project(archive, frozen)
    assert read_project(archive) == frozen
    entry, chain, aliases = authored_chain(frozen, originals)
    for name, raw in all_inputs.items():
        assert pin_input(module / name) == raw
    note(out / "snapshot.json", {"/".join(p): sha(v) for p, v in sorted(frozen.items())})
    shutil.rmtree(output)
    shutil.rmtree(module)

    p = host | {k: os.environ[k] for k in ("RUSTUP_HOME", "RUSTUP_TOOLCHAIN") if k in os.environ}
    p.setdefault("RUSTUP_TOOLCHAIN", "1.93.1")
    assert p["RUSTUP_TOOLCHAIN"] == "1.93.1"
    rustc = shutil.which("rustc", path=host["PATH"])
    assert rustc
    sysroot, err = cap.run([rustc, "--print", "sysroot"], work, p, out / "rust-sysroot")
    assert not err
    sysbin = Path(sysroot.decode().strip()).resolve(strict=True) / "bin"
    for n in ("cargo", "rustc", "rustdoc", "cc", "gcc", "as", "ar", "ld"):
        path = sysbin / n if n.startswith(("cargo", "rust")) else shutil.which(n, path=host["PATH"])
        assert path
        (tools / n).symlink_to(Path(path).resolve(strict=True))
    rust = {"PATH": str(tools), "HOME": str(home), "CARGO_HOME": str(home / "cargo"),
            "CARGO_NET_OFFLINE": "true", "CARGO_BUILD_JOBS": "1", "CARGO_INCREMENTAL": "0", "LANG": "C"}
    assert all(shutil.which("go", path=e["PATH"]) is None for e in (rust, direct))
    for n in ("cargo", "rustc"):
        v, e = cap.run([n, "--version"], work, rust, out / (n + "-version"))
        assert not e and v.split()[1] == b"1.93.1"
    for profile in ("debug", "release"):
        scope, crate, target = out / profile, work / ("sealed-" + profile), work / ("target-" + profile)
        scope.mkdir(mode=0o700)
        assert not os.path.lexists(target) and not module.exists() and not bin_go.exists()
        archive_project(crate, frozen)
        assert read_project(crate) == read_project(archive) == frozen
        try:
            flags = ["--release"] if profile == "release" else []
            log, _ = cap.run(["cargo", "build", "--offline", "--locked", "--message-format=json", *flags],
                             crate, rust | {"CARGO_TARGET_DIR": str(target)}, scope / "cargo")
            binary, deps = numeric["linked"](log, target, profile, crate, chain, entry, aliases)
            cap.keep(scope / "rustc-dep-info.txt", deps)
            assert cap.run([binary], work, direct, scope / "rust-runtime") == EXPECTED
        finally:
            assert read_project(crate) == read_project(archive) == frozen
        note(scope / "receipt.json", {"profile": profile, "matched": True, "go_absent": True,
                                     "dep_info_sha256": sha(deps)})


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--compiler", type=Path, required=True)
    parser.add_argument("--evidence", type=Path, required=True)
    parser.add_argument("--original-checkout", type=Path)
    parser.add_argument("--module-cache", type=Path)
    args = parser.parse_args()
    assert bool(args.original_checkout) == bool(args.module_cache)
    cli, out = args.compiler.resolve(strict=True), args.evidence.absolute()
    assert cli.is_file() and os.access(cli, os.X_OK) and out.parent.resolve(strict=True) == out.parent
    out.mkdir(mode=0o700)
    host = {"PATH": os.environ["PATH"], "HOME": os.environ["HOME"], "LANG": "C",
            "GOENV": "off", "GOWORK": "off", "GOFLAGS": "", "GOTOOLCHAIN": "local",
            "GOEXPERIMENT": "", "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0",
            "GOPROXY": "off", "GOSUMDB": "off", "GOVCS": "*:off", "GOTELEMETRY": "off", "GOMAXPROCS": "1"}
    go = shutil.which("go", path=host["PATH"])
    assert go
    with tempfile.TemporaryDirectory(prefix="rg-retained-options-") as temp:
        work = Path(temp).resolve()
        cap = Capture(work)
        host |= {"GOCACHE": str(work / "go-cache"), "GOMODCACHE": str(work / "go-mod-cache")}
        assert cap.run([go, "version"], work, host, out / "go-version") == (b"go version go1.26.3 linux/amd64\n", b"")
        rev, err = cap.run(["git", "--no-replace-objects", "-C", HERE, "rev-parse", "HEAD"],
                           work, host | GIT_SCOPE, out / "compiler-revision")
        tree, terr = cap.run(["git", "--no-replace-objects", "-C", HERE, "rev-parse", "HEAD^{tree}"],
                             work, host | GIT_SCOPE, out / "compiler-tree")
        assert not err and not terr and os.environ.get("GITHUB_SHA", rev.decode().strip()) == rev.decode().strip()
        with cli.open("rb") as file:
            compiler_digest = hashlib.file_digest(file, "sha256").hexdigest()
        note(out / "scope.json", {"compiler_commit": rev.decode().strip(), "compiler_tree": tree.decode().strip(),
                                 "compiler_sha256": compiler_digest, "authored": "native plus Rust",
                                 "original_native_requested": bool(args.original_checkout),
                                 "original_rust": "not executed; independent original target remains unqualified"})
        if args.original_checkout:
            verify_original_native(cap, work, out / "original-native", go, args.original_checkout.resolve(strict=True),
                                   host | {"GOMODCACHE": str(args.module_cache.resolve(strict=True))})
        replay_authored(cap, work, out / "authored", cli, go, host)


if __name__ == "__main__":
    main()
