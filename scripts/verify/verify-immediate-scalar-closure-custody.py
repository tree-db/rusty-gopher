#!/usr/bin/env python3
"""Retain only the three immediate-closure positive crates and linked-source evidence."""
from contextlib import ExitStack
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import stat
import sys

if not __debug__:
    raise SystemExit("qualification assertions must be enabled; do not use Python -O")


HERE = Path(__file__).resolve().parent
snap = runpy.run_path(str(HERE / "verify-gbe-original-builtins.py"))
read_project = snap["readable_project_files"]
archive_project = snap["archive_readable_project"]
pins = {
    "original": ("closure1.go", "708393f8219fe46d577a9dee9bfe48f323205c03fad7e4405f0bd27dffc419cb"),
    "nested": ("main.go", "d415e1424380503d5e6b1a61508e146efaf6945df7cf7374caef5eb8a3c2c3c1"),
    "nested-live": ("main.go", "aa8f74545411d374d0ed14691eef3971223080982fe440e4e4beb83cc4607689"),
}
sha = lambda data: hashlib.sha256(data).hexdigest()
RAW_LIMIT = 256 * 1024
RAW_TOTAL_LIMIT = 4 * 1024 * 1024
INPUT_LIMIT = 64 * 1024
PROFILES = ("debug", "release")


class Omission(ValueError):
    pass


def single_regular(info):
    return stat.S_ISREG(info.st_mode) and info.st_nlink == 1


def identity(info):
    return info.st_dev, info.st_ino, info.st_size, info.st_mtime_ns, info.st_ctime_ns


def read_regular(path, maximum):
    """Never read an unbounded stream or follow a file or ancestor link."""
    path = path.absolute()
    parts = path.parts
    assert ".." not in parts and len(parts) >= 2
    directory_flags = os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW
    input_flags = os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK
    with ExitStack() as close:
        fd = os.open(parts[0], directory_flags)
        close.callback(os.close, fd)
        for part in parts[1:-1]:
            fd = os.open(part, directory_flags, dir_fd=fd)
            close.callback(os.close, fd)
        before = os.stat(parts[-1], dir_fd=fd, follow_symlinks=False)
        if not single_regular(before):
            raise Omission("not a single-link regular file")
        if not 0 <= before.st_size <= maximum:
            raise Omission("per-file or aggregate byte limit exceeded")
        with os.fdopen(os.open(parts[-1], input_flags, dir_fd=fd), "rb") as source:
            opened = os.fstat(source.fileno())
            if not single_regular(opened) or identity(opened) != identity(before):
                raise Omission("changed before read")
            data = source.read(opened.st_size + 1)
            after = os.fstat(source.fileno())
        if not single_regular(after) or identity(after) != identity(opened) or len(data) != before.st_size:
            raise Omission("changed during read")
    return data


def put(path, data):
    handle = path.open("xb")
    try:
        with handle:
            written = handle.write(data)
            if written != len(data):
                raise OSError("short write to bounded custody receipt")
    except (OSError, AssertionError):
        path.unlink(missing_ok=True)
        raise


def named_records(root):
    records = {}
    for label in pins:
        case = root / label
        records[case] = ("go-build", "go-runtime", "translate")
        for mode in PROFILES:
            records[case / mode] = ("cargo-build", "runtime")
    return records


def raw_paths(root):
    for directory, records in named_records(root).items():
        for record in records:
            for stream in ("stdout", "stderr"):
                yield directory / (record + "." + stream)
        if directory.name in PROFILES:
            yield directory / "rustc-dep-info.txt"


def retain_raw(root, destination, source):
    names = set(raw_paths(root))
    assert destination in names
    total = 0
    for path in names:
        try:
            info = path.lstat()
        except FileNotFoundError:
            continue
        if not single_regular(info) or not 0 <= info.st_size <= RAW_LIMIT:
            raise Omission("existing scoped evidence is not a bounded regular file")
        total += info.st_size
    data = read_regular(source, min(RAW_LIMIT, RAW_TOTAL_LIMIT - total))
    put(destination, data)
    return data


def reason(err):
    if isinstance(err, Omission):
        return str(err)
    return "read or retain failed (errno %s)" % err.errno


def streams(root, destination, record, status, stdout, stderr):
    assert record in named_records(root)[destination] and 0 <= int(status) <= 255
    put(destination / (record + ".exit-status"), (str(int(status)) + "\n").encode())
    omitted = {}
    for name, source in (("stdout", stdout), ("stderr", stderr)):
        try:
            retain_raw(root, destination / (record + "." + name), source)
        except (Omission, OSError) as err:
            omitted[name] = reason(err)
    if omitted:
        put(destination / (record + ".omitted.json"), (json.dumps(omitted, sort_keys=True) + "\n").encode())
        print(f"{record}: omitted {', '.join(omitted)}; see its scoped status and omission record", file=sys.stderr)
        return 1
    return 0


def chain(frozen, label, source):
    name, digest = pins[label]
    assert sha(source) == digest
    manifest = json.loads(frozen[("go2rust-manifest.json",)])
    assert manifest["schema"] == "go2rust-manifest/v1"
    [row] = manifest["files"]
    pkg = "example.invalid/immediate-closure"
    leaf = Path("src", "ported", name.removesuffix(".go") + ".rs")
    assert (row["go"], row["sha256"], row["package"], row["role"], row["rust"]) == (
        name, digest, pkg, "production", leaf.as_posix())
    entry = Path("src/main.rs")
    mod = "p_" + sha(pkg.encode())[:16]
    unit = "f_" + sha(name.encode())[:16]
    group = Path("src", "groups", mod, "mod.rs")
    top = frozen[entry.parts].decode().splitlines()
    block = frozen[group.parts].decode().splitlines()
    group_declaration = f'#[path="groups/{mod}/mod.rs"] pub mod {mod};'
    selected = (entry, group, leaf)
    if label == "original":
        # closure1 has the certified terminal text-panic wrapper even on
        # its successful path. Require the exact emitted stock scaffold.
        wrapper = Path("src/go_terminal_text_panic.rs")
        assert top == [
            "#![allow(dead_code, unused_parens, unused_labels, non_snake_case, "
            "non_upper_case_globals, unreachable_code)]",
            "pub mod go_string;",
            group_declaration,
            "mod go_terminal_text_panic;",
            f"fn main() {{ crate::go_terminal_text_panic::run(crate::{mod}::g_main); }}",
        ]
        assert wrapper.parts in frozen
        selected += (wrapper,)
    else:
        assert group_declaration in top
        assert [line for line in top if line.startswith("fn main(")] == [
            f"fn main() {{ crate::{mod}::g_main(); }}",
        ]
    assert f'#[path="../../{leaf.relative_to("src")}"] mod {unit};' in block
    # The legacy group also re-exports the fixture's second ordinary function.
    names = "g_main,g_loopControl" if label == "nested-live" else "g_main"
    assert f"pub use {unit}::{{{names}}};" in block
    assert frozen[leaf.parts].startswith(b"// Generated by go2rust. Do not edit.\npub fn g_main() {\n")
    return selected


def frozen_inventory(frozen):
    return [{"path": "/".join(k), "bytes": len(v), "sha256": sha(v)} for k, v in sorted(frozen.items())]


def main():
    action, *args = sys.argv[1:]
    if action == "notices":
        evidence, goroot = map(Path, args)
        for name, digest in (
            ("LICENSE", "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad"),
            ("PATENTS", "96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc"),
        ):
            data = read_regular(goroot / name, INPUT_LIMIT)
            assert sha(data) == digest
            put(evidence / name, data)
        return
    if action == "inputs":
        directory, label, source, module = args
        directory = Path(directory)
        assert directory.name == label
        _, digest = pins[label]
        data = read_regular(Path(source), INPUT_LIMIT)
        assert sha(data) == digest
        put(directory / "input.go.source", data)
        module_bytes = read_regular(Path(module), INPUT_LIMIT)
        assert module_bytes == b"module example.invalid/immediate-closure\n\ngo 1.26.3\n"
        put(directory / "input.go.mod", module_bytes)
        return
    if action == "streams":
        root, directory, record, status, stdout, stderr = args
        raise SystemExit(streams(Path(root), Path(directory), record, status, Path(stdout), Path(stderr)))
    if action == "seal":
        generated, evidence = map(Path, args[:2])
        label, = args[2:]
        frozen = read_project(generated)
        archive_project(evidence / "generated", frozen)
        inventory = (json.dumps(frozen_inventory(frozen), indent=2) + "\n").encode()
        assert len(inventory) <= RAW_LIMIT
        put(evidence / "snapshot.json", inventory)
        assert read_project(evidence / "generated") == frozen
        selected = chain(frozen, label, read_regular(evidence / "input.go.source", INPUT_LIMIT))
        report = {k.as_posix(): sha(frozen[k.parts]) for k in selected}
        put(evidence / "source-chain.json", (json.dumps(report, indent=2) + "\n").encode())
        return
    if action == "linked":
        root = Path(args.pop(0))
    evidence, private = map(Path, args[:2])
    archive = evidence / "generated"
    frozen = read_project(archive)
    assert json.loads(read_regular(evidence / "snapshot.json", RAW_LIMIT)) == frozen_inventory(frozen)
    if action == "clone":
        assert len(args) == 2
        archive_project(private, frozen)
    assert read_project(private) == frozen
    if action in {"clone", "check"}:
        assert len(args) == 2
        return
    assert action == "linked"
    target, proof = map(Path, args[2:4])
    mode, label = args[4:]
    assert label in pins and mode in PROFILES and evidence == root / label and proof == evidence / mode
    selected = chain(frozen, label, read_regular(evidence / "input.go.source", INPUT_LIMIT))
    entry = selected[0]
    log = read_regular(proof / "cargo-build.stdout", RAW_LIMIT)
    records = [json.loads(line) for line in log.splitlines()]
    assert [r["success"] for r in records if r["reason"] == "build-finished"] == [True]
    [row] = [r for r in records if r["reason"] == "compiler-artifact" and r.get("executable")]
    assert row["target"]["kind"] == ["bin"] and row["profile"]["test"] is False
    assert Path(row["target"]["src_path"]) == private / entry
    assert row["fresh"] is False and row["manifest_path"] == str(private / "Cargo.toml")
    executable = Path(row["executable"])
    assert row["target"]["name"] == "go2rust-output" and executable == target / mode / "go2rust-output"
    assert executable.is_file() and executable.resolve(strict=True) == executable
    # Require the exact fresh Cargo binary's matching rustc dep-info,
    # but stat and bound it before reading even on a failing proof.
    deps = executable.parent / "deps"
    assert deps.resolve(strict=True) == deps
    matching = []
    for index, path in enumerate(deps.iterdir()):
        assert index < 256, "scoped rustc dependency directory exceeds 256 entries"
        if (re.fullmatch(r"go2rust_output-[0-9a-f]+", path.name)
                and not path.is_symlink() and path.is_file() and path.samefile(executable)):
            matching.append(path)
    [linked] = matching
    try:
        raw = retain_raw(root, proof / "rustc-dep-info.txt", linked.with_suffix(".d"))
    except (Omission, OSError) as err:
        omission = json.dumps({"rustc-dep-info.txt": reason(err)}) + "\n"
        put(proof / "rustc-dep-info.omitted.json", omission.encode())
        raise ValueError("rustc dep-info omitted; see its scoped omission record") from None
    assert raw
    rule = str(linked).replace("\\", "\\\\").replace(" ", "\\ ") + ": "
    [inputs] = [l[len(rule):] for l in raw.decode().splitlines() if l.startswith(rule)]
    sources = {(private / re.sub(r"\\(.)", r"\1", token)).resolve(strict=True)
               for token in re.findall(r"(?:\\[^\r\n]|[^\\\s])+", inputs)}
    assert {private / path for path in selected} <= sources
    assert {p for p in sources if p.suffix == ".rs"} <= {
        private.joinpath(*k) for k in frozen if k[-1].endswith(".rs")
    }
    print(executable)


if __name__ == "__main__":
    main()
