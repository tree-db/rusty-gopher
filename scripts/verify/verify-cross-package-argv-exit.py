#!/usr/bin/env python3
"""Authored multi-package argv/exit prerequisite, not the original gojq CLI."""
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
import sys
import tempfile
import time
from types import FunctionType

if sys.flags.optimize:
    raise SystemExit("proof must run with assertions enabled")

HERE = Path(__file__).resolve().parent
SUPPORT = runpy.run_path(str(HERE / "verify-stock-immediate-fresh-receiver.py"))
Capture, pin_input, read_project, archive_project, write_json, linked_binary = (
    SUPPORT[k] for k in ("Capture", "pin_input", "read_project", "archive_project", "write_json", "linked_binary")
)
MODULE = "example.invalid/closed-argv-witness"
MAIN = "cmd/inspect/main.go"
WORKER = "internal/worker/worker.go"
SOURCES = {
    MAIN: b"""package main

import (
    "os"
    worker "example.invalid/closed-argv-witness/internal/worker"
)

func main() { os.Exit(worker.Run()) }
""",
    WORKER: b"""package worker

import (
    "fmt"
    "os"
)

func Run() int { return relay(os.Args[1:]) }
func relay(args []string) int { return inspect(args) }

func inspect(args []string) int {
    fmt.Println(len(args))
    for _, word := range args {
        fmt.Println(word)
    }
    return len(args)
}
""",
}
CASES = {
    "empty-tail": ([b"inspect"], 0, b"0\n"),
    "empty-and-unicode-elements": ([b"inspect", b"", "é".encode("utf-8"), b"second"], 3, b"3\n\n\xc3\xa9\nsecond\n"),
    "raw-unix-byte": ([b"inspect", b"\xff-tail"], 1, b"1\n\xff-tail\n"),
}


ENV_SOURCES = SOURCES | {WORKER: b"""package worker

import (
    "fmt"
    "os"
)

func Run() int {
    n := len(os.Args[1:])
    var seed any = os.Getenv("RG_WITNESS")
    switch value := seed.(type) {
    case string:
        fmt.Println(value, os.Getenv("RG_MISSING"))
    default:
        return 90
    }
    if os.Getenv("TERM") == "dumb" || os.Getenv("NO_COLOR") != "" {
        fmt.Println("plain")
        return n + 1
    }
    fmt.Println("default")
    return n
}
"""}
ENV_CASES = {
    "missing-and-present-empty": ([b"inspect"], 0, b" \ndefault\n"),
    "term-dumb-and-raw": ([b"inspect", b""], 2, b"\xff=\xc3\xa9 \nplain\n"),
    "no-color-with-ordinary-term": ([b"inspect", b"x", b"y"], 3, b"present \nplain\n"),
}
ENV_SEEDS = {
    "missing-and-present-empty": {b"NO_COLOR": b""},
    "term-dumb-and-raw": {b"TERM": b"dumb", b"RG_WITNESS": b"\xff=\xc3\xa9"},
    "no-color-with-ordinary-term": {b"TERM": b"xterm", b"NO_COLOR": b"1", b"RG_WITNESS": b"present"},
}


def digest(raw):
    return hashlib.sha256(raw).hexdigest()


def literal_runtime(cap, out, work, binary, env, name, argv):
    # Retain raw split streams independently of expected status. Use exact
    # exec argv (including argv[0]) and no shell or environment lookup.
    with tempfile.TemporaryFile(dir=work) as stdout, tempfile.TemporaryFile(dir=work) as stderr:
        status = None
        start = time.monotonic_ns()
        try:
            p = subprocess.run(argv, executable=binary, cwd=work, env=env, stdin=subprocess.DEVNULL,
                               stdout=stdout, stderr=stderr, check=False, timeout=10)
            status = p.returncode
        finally:
            write_json(out / (name + ".status.json"), {"status": status, "argv_hex": [x.hex() for x in argv],
                       "observed_wall_ns": time.monotonic_ns() - start, "timing_scope": "single command; informational"})
            observed = []
            for label, handle in (("stdout", stdout), ("stderr", stderr)):
                n = os.fstat(handle.fileno())
                assert stat.S_ISREG(n.st_mode) and n.st_nlink == 0 and n.st_size <= 4096
                handle.seek(0)
                raw = handle.read(n.st_size + 1)
                assert len(raw) == n.st_size
                cap.keep(out / (name + "." + label), raw)
                observed.append(raw)
    return (status, *observed)


def source_chain(snapshot, sources, env_witness):
    intro = Path("src/main.rs")
    mans = json.loads(snapshot[("go2rust-manifest.json",)])["files"]
    by_go = {x["go"]: x for x in mans}
    assert len(mans) == 2 and by_go.keys() == sources.keys()
    root = snapshot[intro.parts].decode().splitlines()
    chain, aliases, leaves = [intro], {}, {}
    for name, stem, exported in ((MAIN, "cmd/inspect", "g_main"), (WORKER, "internal/worker", "g_Run")):
        pkg = MODULE + "/" + stem
        group = "p_" + digest(pkg.encode())[:16]
        leaf = Path("src/ported", name).with_suffix(".rs")
        row = by_go[name]
        assert (row["package"], row["role"], row["rust"], row["sha256"]) == (
            pkg, "production", leaf.as_posix(), digest(sources[name]))
        mod = Path("src/groups", group, "mod.rs")
        rel = "../../" + leaf.relative_to("src").as_posix()
        assert root.count(f'#[path="groups/{group}/mod.rs"] pub mod {group};') == 1
        lines = snapshot[mod.parts].decode().splitlines()
        [u] = [m[1] for line in lines if (m := re.fullmatch(re.escape(f'#[path="{rel}"] mod ') +
                                                           r"(f_[a-f0-9]{16});", line))]
        exports = [line.split("::{", 1)[1].removesuffix("};").split(",")
                   for line in lines if line.startswith(f"pub use {u}::{{")]
        assert sum(members.count(exported) for members in exports) == 1
        if name == MAIN:
            assert root.count(f"fn main() {{ crate::{group}::g_main(); }}") == 1
        leaves[name] = (group, snapshot[leaf.parts])
        chain.extend([mod, leaf])
        aliases[(mod.parent / rel).as_posix()] = leaf
    worker_group, body = leaves[WORKER]
    assert body.count(b"crate::go_process_input::args()") == 1
    assert body.count(b"crate::go_process_input::getenv(") == (4 if env_witness else 0)
    entry_body = leaves[MAIN][1].decode()
    assert entry_body.count(f"let _go_exit_status: i64 = crate::{worker_group}::g_Run();") == 1
    assert entry_body.count("::std::process::exit(_go_exit_status as i32);") == 1
    assert root.count("mod go_process_input;") == 1
    chain.append(Path("src/go_process_input.rs"))
    assert chain[-1].parts in snapshot
    if env_witness:
        assert body.count(b"crate::go_closed_any::ScalarAny::Str(crate::go_process_input::getenv(") == 1
        assert root.count("pub mod go_closed_any;") == 1
        chain.append(Path("src/go_closed_any.rs"))
        assert chain[-1].parts in snapshot
    return chain, aliases


def checked_link(log, target, mode, crate, frozen, chain, aliases):
    accepted = {"/".join(p): Path(*p) for p in frozen if p[0] == "src" and p[-1].endswith(".rs")}
    assert not accepted.keys() & aliases.keys()
    assert set(aliases.values()) <= set(accepted.values())
    accepted.update(aliases)
    observed = []

    def read_scoped(path):
        assert not observed
        dep = SUPPORT["read_deps"](path)
        escape = lambda s: str(s).replace("\\", "\\\\").replace(" ", "\\ ")
        rule = escape(path.with_suffix("")) + ": "
        [words] = [line[len(rule):] for line in dep.decode().splitlines() if line.startswith(rule)]
        tokens = re.findall(r"(?:\\[ \\]|[^\\\s])+", words)
        assert tokens and " ".join(tokens) == words
        leaders = [re.sub(r"\\([ \\])", r"\1", token).removeprefix(crate.as_posix() + "/") for token in tokens]
        assert all(t in accepted for t in leaders)
        assert set(chain) <= {accepted[t] for t in leaders}
        observed.append(dep)
        return dep

    scoped = FunctionType(linked_binary.__code__, linked_binary.__globals__ | {"read_deps": read_scoped},
                          linked_binary.__name__, linked_binary.__defaults__, linked_binary.__closure__)
    exe, payload = scoped(log, target, mode, crate, frozen, chain)
    assert observed == [payload]
    return exe, payload


def main():
    parse = argparse.ArgumentParser(description=__doc__)
    parse.add_argument("--binary", required=True, type=Path)
    parse.add_argument("--evidence", required=True, type=Path)
    parse.add_argument("--read-process-env", action="store_true",
                       help="run only the authored controlled native getenv comparison")
    args = parse.parse_args()
    sources, cases = (ENV_SOURCES, ENV_CASES) if args.read_process_env else (SOURCES, CASES)
    seeds = ENV_SEEDS if args.read_process_env else {}
    compiler, out = args.binary.absolute(), args.evidence.absolute()
    assert compiler.is_file() and not compiler.is_symlink() and os.access(compiler, os.X_OK)
    out.mkdir(mode=0o700)
    with tempfile.TemporaryDirectory(prefix="rg-closed-argv-cross-pkg-") as td:
        work = Path(td).resolve(strict=True)
        cap = Capture(work)
        go = os.environ | {"GOENV": "off", "GOWORK": "off", "GOTOOLCHAIN": "local",
                           "GOFLAGS": "", "GOEXPERIMENT": "", "GOPROXY": "off", "GOSUMDB": "off",
                           "CGO_ENABLED": "0", "GOMAXPROCS": "1", "GOTELEMETRY": "off",
                           "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1"}
        for var in ("GO111MODULE", "GODEBUG", "GOCOMPILEDEBUG", "GIT_DIR", "GIT_WORK_TREE",
                    "GIT_INDEX_FILE", "GIT_OBJECT_DIRECTORY", "GIT_ALTERNATE_OBJECT_DIRECTORIES"):
            go.pop(var, None)

        def run(args, label, pwd=HERE.parents[1], env=None):
            return cap.run(args, pwd, go if env is None else env, out / label)[0]

        revision, tree = run(["git", "--no-replace-objects", "show", "-s", "--format=%H%n%T", "HEAD"],
                             "compiler-checkout").decode().splitlines()
        assert not os.getenv("GITHUB_SHA") or os.environ["GITHUB_SHA"] == revision
        with compiler.open("rb") as binary:
            sha = hashlib.file_digest(binary, "sha256").hexdigest()
        write_json(out / "provenance.json", {"scope": ("authored controlled process getenv and exit comparison"
                                                     if args.read_process_env else "authored generic argv/exit prerequisite only"),
                    "actual_gojq": False, "original_tutorial_counts": False, "compiler_commit": revision,
                    "compiler_tree": tree, "compiler_sha256": sha, "sources": {n: digest(b) for n, b in sources.items()},
                    "authored_environment_hex": {case: {k.hex(): v.hex() for k, v in items.items()}
                                                 for case, items in seeds.items()}})
        assert run(["go", "version"], "go-version") == b"go version go1.26.3 linux/amd64\n"

        rustroot = Path(os.fsdecode(run(["rustc", "--print", "sysroot"], "rust-sysroot",
                                        env=go | {"RUSTUP_TOOLCHAIN": "1.93.1"}).strip())).resolve(strict=True) / "bin"
        tools, home, runtime_path, program_cwd = [work / n for n in ("tools", "home", "runtime-path", "runtime-cwd")]
        for folder in (tools, home, runtime_path, program_cwd):
            folder.mkdir(mode=0o700)
        for name in ("cargo", "rustc", "rustdoc", "cc", "gcc", "as", "ar", "ld"):
            real = rustroot / name if name in ("cargo", "rustc", "rustdoc") else shutil.which(name)
            assert real is not None
            (tools / name).symlink_to(Path(real).resolve(strict=True))
        assert not shutil.which("go", path=str(tools)) and not shutil.which("go", path=str(runtime_path))
        version = run([rustroot / "rustc", "-vV"], "rust-version")
        assert b"release: 1.93.1" in version.splitlines() and b"host: x86_64-unknown-linux-gnu" in version.splitlines()
        assert run([rustroot / "cargo", "--version"], "cargo-version").startswith(b"cargo 1.93.1 ")
        rust = {"PATH": str(tools), "HOME": str(home), "CARGO_HOME": str(home / "cargo"),
                "LANG": "C", "CARGO_BUILD_JOBS": "1", "CARGO_NET_OFFLINE": "true", "CARGO_INCREMENTAL": "0"}
        direct = {"PATH": str(runtime_path), "HOME": str(home), "LANG": "C"}

        def launch_env(name):
            if not seeds:
                return direct
            child = {os.fsencode(k): os.fsencode(v) for k, v in direct.items()}
            assert not child.keys() & seeds[name].keys()
            return child | seeds[name]

        project, live = work / "go-source", work / "live-rust"
        project.mkdir()
        (project / "go.mod").write_text(f"module {MODULE}\n\ngo 1.26.3\n")
        for rel, source in sources.items():
            p = project / rel
            p.parent.mkdir(exist_ok=True, parents=True)
            p.write_bytes(source)
            cap.keep(out / (rel.replace("/", "-") + ".source"), source)
        native = work / "native-witness"
        run(["go", "build", "-trimpath", "-buildvcs=false", "-o", native, "./cmd/inspect"], "go-build", project)
        reference = {}
        for name, (argv, status, expected) in cases.items():
            actual = literal_runtime(cap, out, program_cwd, native, launch_env(name), "go-" + name, argv)
            assert actual == (status, expected, b"")
            reference[name] = actual
        run([compiler, "translate", "--source", project, "--package", "./cmd/inspect", "--tests", "omit",
             "--postprocess", "none", "--out", live], "translate", project)
        frozen = read_project(live)
        archived = out / "generated"
        archive_project(archived, frozen)
        assert read_project(archived) == frozen
        write_json(out / "snapshot.json", {"/".join(parts): digest(data) for parts, data in frozen.items()})
        chain, aliases = source_chain(frozen, sources, args.read_process_env)
        native.unlink()
        shutil.rmtree(live)
        shutil.rmtree(project)
        for mode in ("debug", "release"):
            crate, dest = work / ("immutable-" + mode), work / ("target-" + mode)
            archive_project(crate, frozen)
            assert read_project(crate) == read_project(archived) == frozen
            flags = ["--release"] if mode == "release" else []
            try:
                raw = run(["cargo", "build", "--locked", "--offline", "--message-format=json", *flags],
                          mode + "-build", crate, rust | {"CARGO_TARGET_DIR": str(dest)})
                exe, dep = checked_link(raw, dest, mode, crate, frozen, chain, aliases)
                cap.keep(out / (mode + ".rustc-dep-info"), dep)
                for name, (argv, _, _) in cases.items():
                    assert literal_runtime(cap, out, program_cwd, exe, launch_env(name), mode + "-" + name, argv) == reference[name]
            finally:
                assert read_project(crate) == read_project(archived) == frozen
            write_json(out / (mode + "-receipt.json"), {"profile": mode, "runtime_cases": {
                n: {"status": a[0], "stdout_sha256": digest(a[1]), "stderr_bytes": len(a[2])} for n, a in reference.items()},
                "dep_info_sha256": digest(dep), "linked_source_chain": {p.as_posix(): digest(frozen[p.parts]) for p in chain}})
    print("Authored multi-package argv/exit proof matched actual direct Go and generated Rust: no gojq or tutorial credit.")


if __name__ == "__main__":
    main()
