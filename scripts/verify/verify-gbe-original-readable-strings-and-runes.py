#!/usr/bin/env python3
"""Replay unchanged Go by Example Strings and Runes and a separate readable UTF-8 control."""

import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import stat
import sys
import tempfile
import time
import tomllib

HERE = Path(__file__).resolve().parent
PIN = "0383d41ee84bd75e07cd5603944af1613477f421"
ORIGINAL_BLOB = "9501c8a94f1eaff197972e27d3dfe996a89fdcaf"
ORIGINAL_SHA = "c368cb6e9c99f57b3a35a9f22730811a653d076c6eac36f3956ff65ac20d1c01"
NOTICE_BLOB = "7cf06157f80daea4a524ea3ddb0c2f90b566aaab"
NOTICE_SHA = "951d2f5d25baa1589afe03d91a989fc8662ca17508a2cec833483c36d7e01236"
ORIGINAL_STDOUT_SHA = "6d92a77cdaf49a4a3787ca9f538ce2b54635dd481cd0928a22eec687dba7b5ba"
CONTROL = """package main
import ("fmt"; scan "unicode/utf8")

func printText(s string) {
    fmt.Println("byte count:", len(s))
    for i := 0; i < len(s); i++ {
        fmt.Printf("%x ", s[i])
    }
    fmt.Println()
    fmt.Println("rune count:", scan.RuneCountInString(s))
    for index, runeValue := range s {
        fmt.Printf("%#U starts at %d\\n", runeValue, index)
    }
    for index, width := 0, 0; index < len(s); index += width {
        runeValue, size := scan.DecodeRuneInString(s[index:])
        fmt.Printf("%#U occupies %d bytes\\n", runeValue, size)
        width = size
    }
}

func main() {
    printText("Aé雪")
    printText("Ź")
}
""".encode("utf-8")


def check(good, message):
    if not good:
        raise SystemExit(message)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def blob(raw):
    return hashlib.sha1(f"blob {len(raw)}\0".encode() + raw).hexdigest()


def json_file(path, data):
    path.write_text(json.dumps(data, sort_keys=True, indent=2) + "\n", encoding="ascii")


def entry_chain(frozen, basename, module, source, original):
    pkg = basename.replace("-", "_")
    name = basename + ".go"
    leaf = Path("src", "ported", basename + ".rs")
    group = Path("src", pkg, "mod.rs")
    root = Path("src/main.rs")
    scaffold = {"name": "go2rust-output", "version": "0.0.0"}
    check(tomllib.loads(frozen[("Cargo.toml",)].decode()) ==
          {"package": dict(scaffold, edition="2021", publish=False)} and
          tomllib.loads(frozen[("Cargo.lock",)].decode()) == {"version": 4, "package": [scaffold]} and
          ("src", "lib.rs") not in frozen, "unqualified alternate entry / external dependency")
    manifest = json.loads(frozen[("go2rust-manifest.json",)])
    check(manifest["schema"] == "go2rust-manifest/v1" and not manifest.get("not_selected") and
          manifest["files"] == [{"go": name, "rust": leaf.as_posix(), "package": module,
                                 "role": "production", "sha256": sha(source)}], "wrong original physical map")
    plan = json.loads(frozen[("go2rust-rust-layout.json",)])
    check(plan["schema"] == "go2rust-rust-layout/v1" and plan["layout"] == "readable" and
          plan["packages"] == [{"go_package": module, "rust_module": pkg}] and
          plan["files"] == [{"go": name, "rust": leaf.as_posix(), "rust_module": pkg + "::" + pkg,
                             "go_package": module}], "wrong readable route")
    names = {(x["go_name"], x["rust_name"]) for x in plan["symbols"]}
    if original:
        helper = "examine_rune"
        expected_names = {("examineRune", helper), ("idx", "idx"), ("runeValue", "rune_value"),
                          ("i", "i"), ("w", "w"), ("width", "width"), ("r", "r")}
    else:
        helper = "print_text"
        expected_names = {("printText", helper), ("s", "s"), ("index", "index"),
                          ("runeValue", "rune_value"), ("width", "width"), ("size", "size"), ("i", "i")}
    check({("main", "main"), *expected_names} <= names, "readable symbols absent")
    facade = f'#[path="../ported/{leaf.name}"] mod {pkg};\npub use {pkg}::{{main}};\n'
    facade += f'#[allow(unused_imports)] use {pkg}::{{{helper}}};\n'
    check(frozen[group.parts] == facade.encode(), "group does not re-export the exact active Go leaf")
    lines = frozen[root.parts].decode("ascii").splitlines()
    header = ("#![allow(dead_code, unused_parens, unused_labels, non_snake_case, "
              "non_upper_case_globals, unreachable_code)]")
    route = f'#[path="{pkg}/mod.rs"] pub mod {pkg};'
    call = f"fn main() {{ crate::{pkg}::main(); }}"
    check(lines[:1] == [header] and len(set(lines)) == len(lines) and route in lines and call in lines and
          lines.index(route) < lines.index(call), "actual Rust entry not bound to the active group")
    runtimes = []
    for row in lines[1:]:
        if row in (route, call):
            continue
        match = re.fullmatch(r"(?:pub(?:\(crate\))? )?mod (go_[a-z0-9_]+);", row)
        check(match is not None, "unexpected crate declaration")
        p = Path("src", match[1] + ".rs")
        check(p.parts in frozen and p not in runtimes, "missing/duplicate linked support module")
        runtimes.append(p)
    check({Path("src/go_string.rs"), Path("src/go_string_cursor.rs")} <= set(runtimes),
          "missing real byte-string / UTF-8 cursor runtimes")
    lowered = frozen[leaf.parts]
    check(lowered.count(b"\npub fn main()") == 1 and b"g_main" not in lowered and
          lowered.count(b"crate::go_string_cursor::decode_first(") == 1 and
          b".char_indices()" in lowered and lowered.count(b"let _g_printf_bytes =") == 3,
          "expected real native UTF-8 traversal and direct formatter, not output replay")
    for _, local in expected_names:
        check(re.search(rb"\b" + local.encode() + rb"\b", lowered), "missing source-derived name " + local)
    return (root, group, leaf, *runtimes)


def actual_link(log, profile, target, crate, frozen, chain, shared):
    rows = [json.loads(line) for line in log.splitlines() if line]
    found = [r for r in rows if r["reason"] == "compiler-artifact" and r.get("executable")]
    binary = target / profile / "go2rust-output"
    deps = binary.parent / "deps"
    check(len(found) == 1 and found[0]["executable"] == str(binary) and found[0]["fresh"] is False and
          found[0]["target"]["kind"] == ["bin"], "wrong or cached Cargo-linked command")
    for path in (target, binary.parent, deps):
        check(stat.S_ISDIR(path.lstat().st_mode), "nonregular Cargo directory")
    identity = binary.lstat()
    check(stat.S_ISREG(identity.st_mode), "nonregular actual linked executable")
    linked = []
    fd = os.open(deps, os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW)
    try:
        with os.scandir(fd) as entries:
            for count, item in enumerate(entries, start=1):
                check(count <= 64, "unexpected Cargo dependency fanout")
                if re.fullmatch(r"go2rust_output-[0-9a-f]+", item.name):
                    row = os.stat(item.name, dir_fd=fd, follow_symlinks=False)
                    if stat.S_ISREG(row.st_mode) and os.path.samestat(identity, row):
                        linked.append(deps / item.name)
    finally:
        os.close(fd)
    check(len(linked) == 1, "missing exact cargo binary's rustc rule")
    raw = shared["regular_dep_info"](linked[0].with_suffix(".d"))
    rule = str(linked[0]).replace("\\", "\\\\").replace(" ", "\\ ") + ": "
    rule_matches = [line[len(rule):] for line in raw.decode().splitlines() if line.startswith(rule)]
    check(len(rule_matches) == 1, "missing unique rustc rule")
    tokens = re.findall(r"(?:\\[^\r\n]|[^\\\s])+", rule_matches[0])
    check(len(tokens) <= 32, "unexpected input count in derived Cargo rule")
    # No source path resolution before the exact readable group alias is
    # normalized lexically into the previously frozen, regular input map.
    _, group, mapped, *_ = chain
    exact = crate / mapped
    alternative = crate / group.parent / ".." / mapped.relative_to("src")
    allowed = {crate.joinpath(*p) for p in frozen}
    inputs = set()
    for token in tokens:
        value = crate / re.sub(r"\\(.)", r"\1", token)
        normal = exact if value == alternative else value
        check(normal in allowed, "physical dependency outside frozen inputs")
        inputs.add(normal)
    check({crate / p for p in chain} <= inputs, "source/group/runtime not actually linked")
    selected = shared["exact_binary"](log, profile, target, crate, frozen, chain, False, required_runtime=())
    check(selected == (binary, raw), "different actual native executable or dep-info")
    return selected


def replay(label, basename, source, ctx):
    go, rust, cargo, compiler, run, host, clean, empty, linker, proof, work, shared = ctx
    case, out = work / label, proof / label
    case.mkdir(mode=0o700)
    out.mkdir(mode=0o700)
    name = basename + ".go"
    module = "example.invalid/gbe/" + basename
    module_source = f"module {module}\n\ngo 1.26.3\n".encode()
    inputs, cwd = case / "go-input", case / "empty-run"
    inputs.mkdir(mode=0o700)
    cwd.mkdir(mode=0o700)
    (inputs / name).write_bytes(source)
    (inputs / "go.mod").write_bytes(module_source)
    (out / (name + ".source")).write_bytes(source)
    go_exe, emitted, archived = case / "native-go", case / "emitted", out / "generated"

    def sample(tag, exe, expected=None):
        result = run(tag, [exe], cwd, empty, out, 10, stdout_limit=4096)
        check(result.returncode == 0 and result.stdout and not result.stderr, tag + ": unexpected runtime status or streams")
        if expected is not None:
            check(result.stdout == expected, tag + ": actual native output differs")
        return result.stdout, {"status": result.returncode, "stdout_sha256": sha(result.stdout), "stderr_sha256": sha(result.stderr)}

    run("go-build", [go, "build", "-p", "1", "-trimpath", "-buildvcs=false", "-o", go_exe, "."], inputs, host, out, 90)
    expected, go_result = sample("go", go_exe)
    if label == "original":
        check(sha(expected) == ORIGINAL_STDOUT_SHA, "native original differs from pinned prior exact transcript")
    else:
        for token in ("byte count: 6\n", "byte count: 3\n", "rune count: 3\n", "rune count: 2\n",
                      "U+96EA '雪' starts at 3\n"):
            check(token.encode("utf-8") in expected, "native holdout did not exercise both UTF-8 byte/rune lengths")
    results = {"go": go_result}
    go_exe.unlink()
    run("translate", [compiler, "translate", "--source", inputs, "--package", ".", "--tests", "omit",
                      "--rust-layout", "readable", "--postprocess", "none", "--out", emitted],
        case, host, out, 90)
    read, archive = shared["read_project"], shared["archive_project"]
    frozen = read(emitted)
    check(0 < len(frozen) <= 24 and sum(map(len, frozen.values())) <= 2 * 1024 * 1024 and
          all(all(re.fullmatch(r"[a-zA-Z0-9_-]+(?:\.[a-zA-Z0-9_-]+)*", part) for part in rel) for rel in frozen),
          "unexpected generated Rust size or path")
    archive(archived, frozen)
    check(read(archived) == frozen, "source freeze readback differs")
    json_file(out / "snapshot.json", shared["snapshot_manifest"](frozen))
    chain = entry_chain(frozen, basename, module, source, label == "original")
    check((inputs / name).read_bytes() == source and (inputs / "go.mod").read_bytes() == module_source,
          "the translator changed the original input")
    shutil.rmtree(inputs)
    shutil.rmtree(emitted)
    deps = {}
    for profile in ("debug", "release"):
        crate, target = case / (profile + "-frozen"), case / (profile + "-target")
        archive(crate, frozen)
        check(read(crate) == read(archived) == frozen and not target.exists(), "Rust input differs or is cached")
        env = dict(clean, PATH=str(linker), RUSTC=str(rust), CARGO_HOME=str(case / (profile + "-cargo")),
                   CARGO_TARGET_DIR=str(target), CARGO_NET_OFFLINE="true", CARGO_BUILD_JOBS="1", CARGO_INCREMENTAL="0")
        opts = ["--release"] if profile == "release" else []
        try:
            build = run(profile + "-build", [cargo, "build", "--offline", "--locked", "--message-format=json",
                                             "--bin", "go2rust-output", *opts], crate, env, out, 90)
            exe, dep = actual_link(build.stdout, profile, target, crate, frozen, chain, shared)
            (out / (profile + ".rustc-dep-info")).write_bytes(dep)
            _, results[profile] = sample(profile, exe, expected)
            deps[profile] = sha(dep)
        finally:
            check(read(crate) == read(archived) == frozen, "generated crate changed")
    check(results["go"] == results["debug"] == results["release"], "Go/Rust parity differs")
    json_file(out / "receipt.json", {"source_blob": blob(source), "source_sha256": sha(source), "layout": "readable",
              "physical_linked_files": [p.as_posix() for p in chain], "profiles": results,
              "dep_info_sha256": deps, "default_layout_credit": False})


def main():
    check(__debug__ and len(sys.argv) == 5, "usage: verify-gbe-original-readable-strings-and-runes.py COMPILER COMPILER_SHA UPSTREAM EVIDENCE")
    compiler, compiler_sha = Path(sys.argv[1]).resolve(strict=True), sys.argv[2]
    source, out = Path(sys.argv[3]).resolve(strict=True), Path(sys.argv[4]).absolute()
    deadline = time.monotonic() + 240
    out.mkdir(mode=0o700)

    def current_compiler():
        with compiler.open("rb") as data:
            return hashlib.file_digest(data, "sha256").hexdigest()
    check(current_compiler() == compiler_sha, "wrong compiler identity")
    base_run = runpy.run_path(str(HERE / "verify-gbe-tcp-line-original.py"))["run"]
    shared = runpy.run_path(str(HERE / "verify-stock-slices-index.py"))

    def run(tag, args, cwd, env, log, cap, *, stdout_limit=2 * 1024 * 1024):
        left = deadline - time.monotonic()
        if left <= 0:
            (log / (tag + ".stdout")).write_bytes(b"")
            (log / (tag + ".stderr")).write_bytes(b"")
            (log / (tag + ".status")).write_text("124\n", encoding="ascii")
            raise SystemExit(tag + ": deadline exhausted before launch")
        return base_run(tag, args, cwd, env, log, min(cap, left), stdout_limit=stdout_limit)

    with tempfile.TemporaryDirectory(prefix="rg-gbe-readable-runes-") as tmp:
        work = Path(tmp).resolve(strict=True)
        empty_path, linker, inputs_log = work / "empty-path", work / "linker", work / "inputs-receipts"
        for p in (empty_path, linker, inputs_log):
            p.mkdir(mode=0o700)
        empty = {"HOME": str(empty_path), "TMPDIR": str(work), "PATH": str(empty_path), "LC_ALL": "C.UTF-8"}
        host = dict(empty, PATH=os.environ["PATH"], GOENV="off", GOWORK="off", GOTOOLCHAIN="local", GOPROXY="off",
                    GOSUMDB="off", GOFLAGS="", GOEXPERIMENT="", GOOS="linux", GOARCH="amd64", GOAMD64="v1",
                    CGO_ENABLED="0", GOCACHE=str(work / "go-cache"), GOMAXPROCS="2", GOTELEMETRY="off",
                    GIT_NO_LAZY_FETCH="1", RUSTUP_AUTO_INSTALL="0",
                    RUSTUP_HOME=os.environ.get("RUSTUP_HOME", str(Path.home() / ".rustup")))
        source_git = ["git", "--no-replace-objects", "-C", source]
        check(run("upstream-head", [*source_git, "rev-parse", "--verify", "HEAD"], work, host, out, 10).stdout.strip()
              == PIN.encode(), "wrong upstream commit")

        def original_bytes(path, expect_blob, expect_sha):
            data = run(Path(path).name, [*source_git, "show", PIN + ":" + path], work, host, inputs_log, 10,
                       stdout_limit=8192).stdout
            check(blob(data) == expect_blob and sha(data) == expect_sha, "wrong public upstream input")
            return data
        stock = original_bytes("examples/strings-and-runes/strings-and-runes.go", ORIGINAL_BLOB, ORIGINAL_SHA)
        notice = original_bytes("README.md", NOTICE_BLOB, NOTICE_SHA)
        (out / "upstream-README.md").write_bytes(notice)
        (out / "ATTRIBUTION.txt").write_text(f"Go by Example: Strings and Runes, Mark McGranaghan, CC BY 3.0 Unported.\n"
            f"https://github.com/mmcgrana/gobyexample/tree/{PIN}\nhttps://creativecommons.org/licenses/by/3.0/\n", encoding="ascii")

        go, rustup = (Path(shutil.which(n) or "").absolute() for n in ("go", "rustc"))
        check(go.is_file() and rustup.is_file(), "pinned Go and Rust commands unavailable")
        check(run("go-version", [go, "version"], work, host, out, 15).stdout.strip() ==
              b"go version go1.26.3 linux/amd64", "wrong Go")
        discovery = dict(host, RUSTUP_TOOLCHAIN="1.93.1")
        sysroot = Path(run("rust-sysroot", [rustup, "--print", "sysroot"], work, discovery, out, 15).stdout.decode().strip())
        rust, cargo = sysroot / "bin/rustc", sysroot / "bin/cargo"
        for tool in (rust, cargo):
            check(run(tool.name + "-version", [tool, "--version"], work, empty, out, 15).stdout.split()[1] == b"1.93.1",
                  "wrong Rust toolchain")
        for name in ("cc", "gcc", "ar", "as", "ld"):
            executable = shutil.which(name)
            check(executable is not None, "missing trusted linker")
            (linker / name).symlink_to(Path(executable).resolve(strict=True))
        check(shutil.which("go", path=str(linker)) is None, "Go leaked into Rust path")
        checked_git = ["git", "--no-replace-objects", "-C", HERE]
        commit = run("checkout-commit", [*checked_git, "rev-parse", "--verify", "HEAD"], work, host, out, 10).stdout.strip().decode()
        tree = run("checkout-tree", [*checked_git, "rev-parse", "--verify", "HEAD^{tree}"], work, host, out, 10).stdout.strip().decode()
        check(not os.environ.get("GITHUB_SHA") or os.environ["GITHUB_SHA"] == commit, "wrong synthetic checkout")
        json_file(out / "provenance.json", {"compiler_commit": commit, "compiler_tree": tree, "compiler_sha256": compiler_sha,
                  "original_commit": PIN, "original_path": "examples/strings-and-runes/strings-and-runes.go", "original_blob": ORIGINAL_BLOB,
                  "original_sha256": ORIGINAL_SHA, "notice_sha256": NOTICE_SHA, "authored_sha256": sha(CONTROL),
                  "scope": "unchanged readable Strings and Runes and separate runtime-valued UTF-8 control", "default_layout_credit": False})
        ctx = go, rust, cargo, compiler, run, host, empty, empty, linker, out, work, shared
        replay("original", "strings-and-runes", stock, ctx)
        check(current_compiler() == compiler_sha, "compiler changed during original")
        replay("authored", "rune-control", CONTROL, ctx)
        check(current_compiler() == compiler_sha, "compiler changed during control")
    print("PASS: unchanged readable Strings and Runes plus separate runtime-valued UTF-8 control; Go and Go-free Rust raw output matched")


if __name__ == "__main__":
    main()
