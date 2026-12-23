#!/usr/bin/env python3
"""Replay both unchanged Go by Example flag commands in explicit readable Rust."""

import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import selectors
import shutil
import signal
import stat
import subprocess
import sys
import tempfile
import time
import tomllib

HERE = Path(__file__).resolve().parent
PIN = "0383d41ee84bd75e07cd5603944af1613477f421"
LEGACY_CORPUS_BLOB = "792d846dd07b923f63e7f20bef798d1be7170b40"
NOTICE_BLOB = "7cf06157f80daea4a524ea3ddb0c2f90b566aaab"
NOTICE_SHA = "951d2f5d25baa1589afe03d91a989fc8662ca17508a2cec833483c36d7e01236"
NAMES = {
    "command-line-flags": {"wordPtr": "word_ptr", "numbPtr": "numb_ptr", "forkPtr": "fork_ptr", "svar": "svar"},
    "command-line-subcommands": {"fooCmd": "foo_cmd", "barCmd": "bar_cmd", "fooEnable": "foo_enable",
                                 "fooName": "foo_name", "barLevel": "bar_level"},
}
COUNT = {"command-line-flags": 201, "command-line-subcommands": 198}
CAP = 8192


def check(good, message):
    if not good:
        raise SystemExit(message)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def blob(raw):
    return hashlib.sha1(f"blob {len(raw)}\0".encode() + raw).hexdigest()


def json_file(path, value):
    path.write_text(json.dumps(value, sort_keys=True, indent=2) + "\n", encoding="ascii")


def own_argv(binary, cases, cwd, proof, deadline):
    # Only the known bounded original argv rows may run. They are raw argv,
    # not command text; the actual binary and empty environment are fixed.
    result = []
    with proof.open("x", encoding="ascii") as out:
        for i, (argv0, rest) in enumerate(cases):
            argv = [argv0, *rest]
            check(len(argv) <= 24 and all(isinstance(a, bytes) and len(a) <= 512 and b"\0" not in a for a in argv),
                  f"bad pinned argv row {i}")
            until = min(deadline, time.monotonic() + 5)
            process, status = None, "not-started"
            data = {"stdout": bytearray(), "stderr": bytearray()}
            try:
                check(time.monotonic() < until, "shared flag replay deadline before next row")
                process = subprocess.Popen(argv, executable=binary, cwd=cwd, env={}, stdin=subprocess.DEVNULL,
                                           stdout=subprocess.PIPE, stderr=subprocess.PIPE, start_new_session=True)
                status = "reading"
                with selectors.DefaultSelector() as reads:
                    for name in data:
                        stream = getattr(process, name)
                        os.set_blocking(stream.fileno(), False)
                        reads.register(stream, selectors.EVENT_READ, name)
                    while reads.get_map():
                        left = until - time.monotonic()
                        check(left > 0, f"argv row {i} exceeded its replay budget")
                        for fd, _ in reads.select(left):
                            cell = data[fd.data]
                            try:
                                chunk = os.read(fd.fd, min(4096, CAP - len(cell) + 1))
                            except BlockingIOError:
                                continue
                            if not chunk:
                                reads.unregister(fd.fileobj)
                            elif len(cell) + len(chunk) <= CAP:
                                cell.extend(chunk)
                            else:
                                cell.extend(chunk[:CAP - len(cell)])
                                status = "stream-bound"
                                raise SystemExit(f"argv row {i} exceeded {fd.data} bound")
                status = process.wait(timeout=max(0, until - time.monotonic()))
                check(status in (0, 1, 2), f"unexpected process status for original argv row {i}: {status}")
            finally:
                try:
                    if process is not None:
                        try:
                            if process.returncode is None:
                                try:
                                    os.killpg(process.pid, signal.SIGKILL)
                                except ProcessLookupError:
                                    pass
                                process.wait(timeout=3)
                        finally:
                            process.stdout.close()
                            process.stderr.close()
                finally:
                    row = {"row": i, "argv": [a.hex() for a in argv], "status": status,
                           "stdout": bytes(data["stdout"]).hex(), "stderr": bytes(data["stderr"]).hex()}
                    out.write(json.dumps(row, sort_keys=True, separators=(",", ":")) + "\n")
                    out.flush()
            result.append(row)
    return result


def original_chain(frozen, module, name, source, slug):
    key = ("src", "ported", slug + ".rs")
    leaf = Path(*key)
    scaffold = {"name": "go2rust-output", "version": "0.0.0"}
    manifest = json.loads(frozen[("go2rust-manifest.json",)])
    check(manifest["schema"] == "go2rust-manifest/v1" and not manifest.get("not_selected") and
          manifest["files"] == [{"go": name, "rust": leaf.as_posix(), "package": module,
                                 "role": "production", "sha256": sha(source)}],
          "not one physically mapped unchanged source")
    check(tomllib.loads(frozen[("Cargo.toml",)].decode()) ==
          {"package": dict(scaffold, edition="2021", publish=False)} and
          tomllib.loads(frozen[("Cargo.lock",)].decode()) == {"version": 4, "package": [scaffold]} and
          ("src", "lib.rs") not in frozen, "unexpected external dependency or alternate entry")
    plan = json.loads(frozen[("go2rust-rust-layout.json",)])
    pkg = slug.replace("-", "_")
    check(plan["layout"] == "readable" and plan["packages"] == [{"go_package": module, "rust_module": pkg}] and
          plan["files"] == [{"go": name, "rust": leaf.as_posix(), "rust_module": pkg + "::" + pkg, "go_package": module}],
          "unexpected readable layout")
    check({item["go_name"]: item["rust_name"] for item in plan["symbols"]} == {"main": "main", **NAMES[slug]}
          and len(plan["symbols"]) == len(NAMES[slug]) + 1, "source-derived names not complete and exact")
    group = Path("src", pkg, "mod.rs")
    root = Path("src/main.rs")
    check(frozen[group.parts] == (f'#[path="../ported/{leaf.name}"] mod {pkg};\npub use {pkg}::{{main}};\n').encode(),
          "package facade does not re-export the mapped original")
    core = frozen[root.parts].decode("ascii").splitlines()
    header = ("#![allow(dead_code, unused_parens, unused_labels, non_snake_case, "
              "non_upper_case_globals, unreachable_code)]")
    route = f'#[path="{pkg}/mod.rs"] pub mod {pkg};'
    call = f"fn main() {{ crate::{pkg}::main(); }}"
    check(core[:1] == [header] and len(set(core)) == len(core) and route in core and call in core and
          core.index(route) < core.index(call), "not the actual readable Rust executable")
    runtimes = []
    for row in core[1:]:
        if row in (route, call):
            continue
        match = re.fullmatch(r"(?:pub(?:\(crate\))? )?mod (go_[a-z0-9_]+);", row)
        check(match is not None, "unexpected crate declaration")
        p = Path("src", match[1] + ".rs")
        check(p.parts in frozen and p not in runtimes, "missing/duplicate support module")
        runtimes.append(p)
    check(Path("src/go_native_flag.rs") in runtimes and Path("src/go_string.rs") in runtimes,
          "actual command runtime not linked in root")
    text = frozen[key]
    check(text.startswith(b"// Generated by go2rust. Do not edit.\npub fn main() {\n") and
          b"g_main" not in text and b"::argv()" in text and
          text.count(b".bind(") == (4 if slug == "command-line-flags" else 3),
          "not readable slot handles for every actual registered flag")
    for source_name, rust in NAMES[slug].items():
        check(re.search(rb"\blet (?:mut )?" + rust.encode() + rb"\b", text), f"no emitted named binding for {source_name}")
    check(b"fn bind(&mut self," in frozen[("src", "go_native_flag.rs")], "missing actual slot runtime")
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


def replay(slug, original, argv, ctx):
    go, rust, cargo, compiler, build, deadline, host, sample, linker, proof, work, shared = ctx
    case, out = work / slug, proof / slug
    case.mkdir(mode=0o700)
    out.mkdir(mode=0o700)
    name = slug + ".go"
    module = "example.invalid/gbe/" + slug
    module_data = f"module {module}\n\ngo 1.26.3\n".encode()
    source, runtime = case / "original", case / "run"
    source.mkdir(mode=0o700)
    runtime.mkdir(mode=0o700)
    (source / name).write_bytes(original)
    (source / "go.mod").write_bytes(module_data)
    (out / (name + ".source")).write_bytes(original)
    native = case / "stock-go"
    build("go-build", [go, "build", "-p", "1", "-trimpath", "-buildvcs=false", "-o", native, "."],
          source, host, out, 90)
    reference = own_argv(native, argv, runtime, out / "go.jsonl", deadline)
    native.unlink()

    crate, saved = case / "emitted", out / "generated"
    build("translate", [compiler, "translate", "--source", source, "--package", ".", "--out", crate,
                        "--rust-layout", "readable", "--tests", "omit", "--postprocess", "none"],
          case, host, out, 90)
    read, archive = shared["read_project"], shared["archive_project"]
    frozen = read(crate)
    check(0 < len(frozen) <= 24 and sum(map(len, frozen.values())) <= 2 * 1024 * 1024 and
          all(all(re.fullmatch(r"[a-zA-Z0-9_-]+(?:\.[a-zA-Z0-9_-]+)*", part) for part in rel) for rel in frozen),
          "unexpected generated Rust size or path")
    archive(saved, frozen)
    check(read(saved) == frozen, "source freeze readback differs")
    json_file(out / "snapshot.json", shared["snapshot_manifest"](frozen))
    chain = original_chain(frozen, module, name, original, slug)
    check((source / name).read_bytes() == original and (source / "go.mod").read_bytes() == module_data,
          "the translator changed the original Go input")
    shutil.rmtree(source)
    shutil.rmtree(crate)

    reports = {}
    for profile in ("debug", "release"):
        fresh, target = case / (profile + "-crate"), case / (profile + "-target")
        archive(fresh, frozen)
        check(read(fresh) == read(saved) == frozen and not target.exists(), "unexpected writable/cached native profile")
        build_env = dict(sample, PATH=str(linker), RUSTC=str(rust), CARGO_HOME=str(case / (profile + "-cargo")),
                         CARGO_TARGET_DIR=str(target), CARGO_NET_OFFLINE="true",
                         CARGO_BUILD_JOBS="1", CARGO_INCREMENTAL="0")
        opts = ["--release"] if profile == "release" else []
        try:
            b = build(profile + "-build", [cargo, "build", "--offline", "--locked", "--message-format=json",
                                           "--bin", "go2rust-output", *opts], fresh, build_env, out, 90)
            exe, dep = actual_link(b.stdout, profile, target, fresh, frozen, chain, shared)
            (out / (profile + ".rustc-dep-info")).write_bytes(dep)
            actual = own_argv(exe, argv, runtime, out / (profile + ".jsonl"), deadline)
            check(actual == reference, f"{slug} {profile}: stdout/stderr/status differs from Go")
        finally:
            check(read(fresh) == read(saved) == frozen, "sealed original sources changed during replay")
        reports[profile] = {"rows": len(actual), "raw_rows_sha256": sha((out / (profile + ".jsonl")).read_bytes()),
                            "rustc_dep_info_sha256": sha(dep)}
    json_file(out / "receipt.json", {"layout": "readable", "source_blob": blob(original), "source_sha256": sha(original),
              "original_rows": len(reference), "go_raw_rows_sha256": sha((out / "go.jsonl").read_bytes()),
              "profiles": reports, "physical_files": [p.as_posix() for p in chain], "default_count_credit": False})


def main():
    check(__debug__ and len(sys.argv) == 5, "usage: verify-gbe-readable-command-flags.py COMPILER COMPILER_SHA GOBYEXAMPLE EVIDENCE")
    end = time.monotonic() + 240
    compiler, compiler_digest = Path(sys.argv[1]).resolve(strict=True), sys.argv[2]
    source, out = Path(sys.argv[3]).resolve(strict=True), Path(sys.argv[4]).absolute()
    out.mkdir(mode=0o700)
    with compiler.open("rb") as f:
        check(hashlib.file_digest(f, "sha256").hexdigest() == compiler_digest, "wrong compiler")
    corpus = HERE / "verify-gbe-command-flags.py"
    check(blob(corpus.read_bytes()) == LEGACY_CORPUS_BLOB, "wrong pinned legacy argv corpus")
    old = runpy.run_path(str(corpus))
    check(set(old["ORIGINALS"]) == set(NAMES) and old["PIN"] == PIN, "changed archived corpus source selection")
    all_args = old["argv_rows"]()
    for slug, count in COUNT.items():
        check(len(all_args[slug]) == count, "the original common argv matrix must not change scope")
    base = runpy.run_path(str(HERE / "verify-gbe-tcp-line-original.py"))
    shared = runpy.run_path(str(HERE / "verify-stock-slices-index.py"))
    raw_run = base["run"]
    def build(name, args, cwd, env, record, cap, *, stdout_limit=2 * 1024 * 1024):
        left = end - time.monotonic()
        if left <= 0:
            (record / (name + ".stdout")).write_bytes(b"")
            (record / (name + ".stderr")).write_bytes(b"")
            (record / (name + ".status")).write_text("124\n", encoding="ascii")
            raise SystemExit(f"{name}: shared proof deadline exhausted before launch")
        return raw_run(name, args, cwd, env, record, min(cap, left), stdout_limit=stdout_limit)

    with tempfile.TemporaryDirectory(prefix="rg-readable-flags-") as tmp:
        work = Path(tmp).resolve(strict=True)
        empty, linker = work / "empty", work / "linker"
        empty.mkdir(mode=0o700)
        linker.mkdir(mode=0o700)
        sample = {"PATH": str(empty), "HOME": str(empty), "TMPDIR": str(work), "LC_ALL": "C.UTF-8"}
        host = dict(sample, PATH=os.environ["PATH"], GOENV="off", GOWORK="off", GOFLAGS="", GOEXPERIMENT="",
                    GOTOOLCHAIN="local", GOPROXY="off", GOSUMDB="off", GOOS="linux", GOARCH="amd64",
                    GOAMD64="v1", CGO_ENABLED="0", GOMAXPROCS="2", GOTELEMETRY="off",
                    GOCACHE=str(work / "go-cache"), GIT_NO_LAZY_FETCH="1",
                    RUSTUP_AUTO_INSTALL="0", RUSTUP_HOME=os.environ.get("RUSTUP_HOME", str(Path.home() / ".rustup")))
        source_git = ["git", "--no-replace-objects", "-C", str(source)]
        commit = build("upstream-head", [*source_git, "rev-parse", "--verify", "HEAD"], work, host, out, 10).stdout.strip()
        check(commit == PIN.encode(), "wrong pinned Go by Example revision")
        source_receipts = work / "upstream-reads"
        source_receipts.mkdir(mode=0o700)

        def approved_source(path, want_blob, want_sha):
            # Git supplies only already authenticated public bytes from
            # the fixed upstream checkout, not generated project paths.
            read = build("input-" + Path(path).name, [*source_git, "show", PIN + ":" + path], work, host,
                         source_receipts, 10, stdout_limit=8192).stdout
            check(blob(read) == want_blob and sha(read) == want_sha, "wrong pinned original or attribution")
            return read
        notice = approved_source("README.md", NOTICE_BLOB, NOTICE_SHA)
        (out / "upstream-README.md").write_bytes(notice)
        (out / "ATTRIBUTION.txt").write_text(
            f"Original Go by Example Command-Line Flags and Subcommands, Mark McGranaghan, CC BY 3.0 Unported.\n"
            f"https://github.com/mmcgrana/gobyexample/tree/{PIN}\nhttps://creativecommons.org/licenses/by/3.0/\n",
            encoding="ascii")
        go, rustup = (Path(shutil.which(name) or "").absolute() for name in ("go", "rustc"))
        check(go.is_file() and rustup.is_file(), "pinned Go/Rust tool commands unavailable")
        check(build("go-version", [go, "version"], work, host, out, 15).stdout.strip() ==
              b"go version go1.26.3 linux/amd64", "wrong Go")
        # The hosted setup installs Rust but may leave a different rustup default.
        rust_discovery = dict(host, RUSTUP_TOOLCHAIN="1.93.1")
        sysroot = Path(build("rust-sysroot", [rustup, "--print", "sysroot"], work, rust_discovery, out, 15).stdout.decode().strip())
        rust, cargo = sysroot / "bin/rustc", sysroot / "bin/cargo"
        for bin in (rust, cargo):
            check(build(bin.name + "-version", [bin, "--version"], work, sample, out, 15).stdout.split()[1] == b"1.93.1",
                  "wrong Rust toolchain")
        for name in ("cc", "gcc", "as", "ar", "ld"):
            found = shutil.which(name)
            check(found is not None, "missing trusted linker")
            (linker / name).symlink_to(Path(found).resolve(strict=True))
        checkout_git = ["git", "--no-replace-objects", "-C", str(HERE)]
        checked = build("checked-commit", [*checkout_git, "rev-parse", "--verify", "HEAD"], work, host, out, 10).stdout.strip().decode()
        tree = build("checked-tree", [*checkout_git, "rev-parse", "--verify", "HEAD^{tree}"], work, host, out, 10).stdout.strip().decode()
        check(not os.environ.get("GITHUB_SHA") or os.environ["GITHUB_SHA"] == checked, "wrong hosted synthetic checkout")
        json_file(out / "provenance.json", {"compiler_commit": checked, "compiler_tree": tree, "compiler_sha256": compiler_digest,
                  "upstream": PIN, "notice_sha256": sha(notice), "layout": "readable", "case_counts": COUNT,
                  "scope": "two unchanged Go by Example programs, full historical argv matrix, no default count"})
        ctx = go, rust, cargo, compiler, build, end, host, sample, linker, out, work, shared
        for slug in NAMES:
            source_sha, oid = old["ORIGINALS"][slug]
            original = approved_source(f"examples/{slug}/{slug}.go", oid, source_sha)
            replay(slug, original, all_args[slug], ctx)
            with compiler.open("rb") as f:
                check(hashlib.file_digest(f, "sha256").hexdigest() == compiler_digest, "compiler changed during proof")
    print("PASS: both unchanged readable flag commands and all 399 original argv/status/raw output rows per mode")


if __name__ == "__main__":
    main()
