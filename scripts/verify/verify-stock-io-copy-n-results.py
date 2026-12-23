#!/usr/bin/env python3
"""Authored CopyN result witness over the exact unedited generated runtime."""

import argparse
import json
import os
from pathlib import Path
import re
import runpy

COPY = runpy.run_path(str(Path(__file__).resolve().with_name("verify-stock-io-copy-original-units.py")))
require, run, capture, sha, rust_env = (COPY[n] for n in ("require", "run", "capture", "sha", "rust_env"))
directory, names, exact_read, need = (COPY[n] for n in ("directory", "names", "exact_read", "need"))
ROOT = "TestCopyNReadFrom"
MODULES = {"go_io.rs", "go_ptr.rs", "go_slice.rs", "go_string.rs"}
KINDS = ("exact", "short", "zero", "negative")
LABELS = ('4 nil "abcd" "z"', '3 EOF "abc" ""', '0 nil "" "remain"', '0 nil "" "remain"')
EXPECTED = "".join(f"{mode} {case} {value}\n" for mode in ("ordinary", "read-from")
                   for case, value in zip(KINDS, LABELS)).encode()
GO_SOURCE = b'''package main

import (
	"bytes"
	"fmt"
	"io"
)

type writerOnly struct{ io.Writer }

func main() {
	for _, mode := range []string{"ordinary", "read-from"} {
		for _, tc := range []struct{name, src string; limit int64}{
			{"exact", "abcdz", 4}, {"short", "abc", 5},
			{"zero", "remain", 0}, {"negative", "remain", -1},
		} {
			src := bytes.NewBufferString(tc.src)
			alias := src
			var dest bytes.Buffer
			var writer io.Writer = &dest
			if mode == "ordinary" { writer = writerOnly{writer} }
			n, err := io.CopyN(writer, src, tc.limit)
			status := "unexpected"
			if err == nil { status = "nil" } else if err == io.EOF { status = "EOF" }
			fmt.Printf("%s %s %d %s %q %q\\n", mode, tc.name, n, status, dest.String(), alias.String())
		}
	}
}
'''
RUST_SOURCE = b'''#[path="src/go_io.rs"] mod go_io;
#[path="src/go_ptr.rs"] mod go_ptr;
#[path="src/go_slice.rs"] mod go_slice;
#[path="src/go_string.rs"] mod go_string;

use go_io::{BytesBuffer, copy_n_from_private_limited_reader, eof};
use go_string::Str;
use std::rc::Rc;

fn main() {
    for mode in ["ordinary", "read-from"] {
        for (name, seed, n) in [("exact", "abcdz", 4), ("short", "abc", 5),
                                 ("zero", "remain", 0), ("negative", "remain", -1)] {
            let src = BytesBuffer::new();
            let alias = src.clone();
            let dst = BytesBuffer::new();
            src.write_copy_text(Str::new(seed.as_bytes()));
            let (written, error) = if mode == "ordinary" {
                copy_n_from_private_limited_reader(dst.as_writer(), src.as_reader(), n)
            } else {
                dst.copy_n_from_private_limited_reader(src.as_reader(), n)
            };
            let end = eof();
            let status = match (error.as_ref(), end.as_ref()) {
                (None, _) => "nil",
                (Some(e), Some(expected)) if Rc::ptr_eq(e, expected) => "EOF",
                _ => "unexpected",
            };
            let observed = dst.string();
            let unread = alias.string();
            println!("{} {} {} {} {:?} {:?}", mode, name, written, status,
                std::str::from_utf8(observed.bytes()).unwrap(),
                std::str::from_utf8(unread.bytes()).unwrap());
        }
    }
}
'''
STAGES = {"go-build", "go-direct", "debug-build", "debug-direct", "release-build", "release-direct"}
STREAMS = {f"{stage}.{suffix}" for stage in STAGES for suffix in ("stdout", "stderr", "exit-status")}
EVIDENCE = STREAMS | {"authored.go", "authored.rs", "receipt.json", "debug.rustc-dep-info", "release.rustc-dep-info"} | MODULES


def proof_linkage(dep, crate):
    atoms = dep.decode().splitlines()[0].split(": ", 1)[1].split()
    expected = {crate / "authored.rs"} | {crate / "src" / n for n in MODULES}
    require(len(atoms) == len(expected) and
            all(".." not in Path(n).parts for n in atoms) and
            {crate / n for n in atoms} == expected,
            "authored Rust executable did not physically link the exact four frozen modules")


def replay(anchor, work, proof, compiler):
    require(work.parent == proof.parent and work != proof and re.fullmatch(r"[a-f0-9]{64}", compiler),
            "expected fresh separate roots and exact compiler digest")
    work.mkdir(mode=0o700)
    proof.mkdir(mode=0o700)
    for n in ("go-cache", "go-mod", "tools", "empty-path", "tmp", "run", "cargo-home", "src"):
        (work / n).mkdir()
    with directory(anchor) as fd:
        selected = json.loads(exact_read(fd, "receipt.json"))
        inventory = json.loads(exact_read(fd, "generated.json"))
    require(selected["original_root"] == ROOT and selected["compiler_sha256"] == compiler and
            selected["dispatch"] == "reader-from-limited", "stale original translation")
    frozen = COPY["read_project"](anchor / "generated")
    require(inventory == COPY["snapshot_rows"](frozen), "original generated source custody differs")
    COPY["active_chain"](frozen, ROOT, COPY["LIMITED_CASES"])
    modules = {n: frozen["src", n] for n in MODULES}
    for n, data in modules.items():
        (work / "src" / n).write_bytes(data)
        (proof / n).write_bytes(data)
    (proof / "authored.go").write_bytes(GO_SOURCE)
    (proof / "authored.rs").write_bytes(RUST_SOURCE)
    (work / "authored.go").write_bytes(GO_SOURCE)
    (work / "authored.rs").write_bytes(RUST_SOURCE)
    go = {"PATH": os.environ["PATH"], "HOME": str(work / "run"), "LANG": "C",
          "GOENV": "off", "GOTOOLCHAIN": "local", "GOWORK": "off", "GOTELEMETRY": "off",
          "GOMAXPROCS": "2", "GOEXPERIMENT": "", "GOFLAGS": "", "GOPROXY": "off", "GOSUMDB": "off",
          "GOVCS": "*:off", "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0",
          "GOTMPDIR": str(work / "tmp"), "GOCACHE": str(work / "go-cache"), "GOMODCACHE": str(work / "go-mod")}
    provider = go | {"HOME": os.environ.get("HOME", str(work / "run")), "RUSTUP_TOOLCHAIN": "1.93.1"}
    if rustup := os.environ.get("RUSTUP_HOME"):
        provider["RUSTUP_HOME"] = rustup
    require(run(["go", "version"], work, go).stdout.strip() == b"go version go1.26.3 linux/amd64" and
            run(["rustc", "--version"], work, provider).stdout.startswith(b"rustc 1.93.1 "), "wrong tool providers")
    rust, runner = rust_env(work, provider)
    source = Path(run(["go", "env", "GOROOT"], work, go).stdout.decode().strip())
    COPY["pinned_source_files"](source)
    native = work / "run" / "go-copy-n-results"
    capture(["go", "build", "-p", "2", "-trimpath", "-buildvcs=false", "-o", native, "authored.go"],
            work, go, proof, "go-build")
    deps = {}

    def direct(binary, env, stage):
        require(binary.is_file() and binary.resolve(strict=True) == binary, "not the actual authored executable")
        raw = capture([binary], work / "run", env, proof, stage, direct=True)
        require(raw == EXPECTED and (proof / f"{stage}.stderr").read_bytes() == b"",
                "exact count, EOF identity or live source/destination bytes disagree")
        binary.unlink()

    direct(native, go, "go-direct")
    for profile, opt in (("debug", "0"), ("release", "3")):
        out = work / profile
        out.mkdir()
        capture([work / "tools/rustc", "--edition=2021", "--crate-name", "copy_n_results", "--emit=dep-info,link",
                 "-C", f"opt-level={opt}", "--out-dir", out, "authored.rs"], work, rust, proof, f"{profile}-build")
        with directory(out) as fd:
            dep = exact_read(fd, "copy_n_results.d")
        proof_linkage(dep, work)
        (proof / f"{profile}.rustc-dep-info").write_bytes(dep)
        deps[profile] = sha(dep)
        direct(out / "copy_n_results", runner, f"{profile}-direct")
    require(all((work / "src" / n).read_bytes() == data for n, data in modules.items()) and
            COPY["read_project"](anchor / "generated") == frozen, "a generated module was edited")
    COPY["write_json"](proof / "receipt.json", {"scope": "authored results only; no extra original unit credit",
                       "original_anchor": ROOT, "compiler_sha256": compiler, "result_sha256": sha(EXPECTED),
                       "module_sha256": {n: sha(data) for n, data in modules.items()},
                       "dep_info_sha256": deps, "source_cwd": str(work)})


def freeze(proof, driver, dest, compiler):
    files = {}
    with directory(driver) as fd:
        need(names(fd) == COPY["DRIVER"], "missing exact driver state")
        for n in sorted(COPY["DRIVER"]):
            files["driver", n] = exact_read(fd, n)
    status = files["driver", "verifier.exit-status"]
    need(re.fullmatch(rb"[0-9]{1,3}\n", status), "invalid verifier status")
    complete = status == b"0\n"
    found = set()
    if os.path.lexists(proof):
        with directory(proof) as fd:
            found = names(fd)
            need(found <= EVIDENCE, "unrecognized authored result observation")
            for n in sorted(found):
                files["replay", n] = exact_read(fd, n)
    raw = lambda name: files["replay", name]
    if complete:
        need(found == EVIDENCE and all(raw(f"{n}.exit-status") == b"0\n" for n in STAGES) and
             raw("authored.go") == GO_SOURCE and raw("authored.rs") == RUST_SOURCE,
             "authored result replay incomplete")
        q = json.loads(raw("receipt.json"))
        need(q["original_anchor"] == ROOT and q["compiler_sha256"] == compiler and
             q["module_sha256"] == {n: sha(raw(n)) for n in MODULES} and q["result_sha256"] == sha(EXPECTED),
             "wrong actual result module/signature receipt")
        for profile in ("go", "debug", "release"):
            need(raw(f"{profile}-direct.stdout") == EXPECTED and raw(f"{profile}-direct.stderr") == b"",
                 "actual CopyN observation record differs")
            if profile != "go":
                dep = raw(f"{profile}.rustc-dep-info")
                need(q["dep_info_sha256"][profile] == sha(dep), "physical Rust linkage checksum differs")
                proof_linkage(dep, Path(q["source_cwd"]))
    total = sum(map(len, files.values()))
    need(len(files) <= 32 and total <= 4 * 1024 * 1024, "bounded authored result capture exceeded")
    for parts, data in files.items():
        path = dest.joinpath(*parts)
        path.parent.mkdir(mode=0o700, parents=True, exist_ok=True)
        with path.open("xb") as f:
            need(f.write(data) == len(data), "incomplete authored result file")
    print(json.dumps({"complete": complete, "files": [
        {"path": "/".join(p), "bytes": len(d), "sha256": sha(d)} for p, d in sorted(files.items())]}, indent=2))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("action", choices=("replay", "freeze"))
    parser.add_argument("one", type=Path)
    parser.add_argument("two", type=Path)
    parser.add_argument("three", type=Path)
    parser.add_argument("compiler")
    a = parser.parse_args()
    (replay if a.action == "replay" else freeze)(a.one.absolute(), a.two.absolute(), a.three.absolute(), a.compiler)


if __name__ == "__main__":
    main()
