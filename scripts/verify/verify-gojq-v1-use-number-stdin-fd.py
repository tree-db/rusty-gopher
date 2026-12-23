#!/usr/bin/env python3
"""Compare real blocking/delayed nonblocking stdin pipes and a redirected regular file."""

import argparse
import fcntl
import json
import os
from pathlib import Path
import re
import runpy
import select
import shutil
import subprocess
import time

BASE = runpy.run_path(str(Path(__file__).resolve().with_name("verify-stock-io-string-reader-seek.py")))
require, run, sha, capture = (BASE[k] for k in ("require", "run", "sha", "capture"))
read_project, archive_project, rust_env = (BASE[k] for k in ("read_project", "archive_project", "rust_env"))
linked_binary = BASE["STD_PROOF"]["rune_boundary_binary"]
NAME = "example.invalid/live-v1-use-number-stdin"
HEAP = "go1.26.3-linux-amd64-v1-heap"
GO_HEAP = "-gcflags=all=-d=variablemakethreshold=0"
FEATURE = "encoding/json.Decoder.UseNumber (live closed v1 recursive values)"
STD = {
    "encoding/json/stream.go": "bb26b2442db6a686fc7f823ea9cc89babe26ac988ec7d8caf4a157aeb60d92f2",
    "encoding/json/scanner.go": "2b16dd215274dfa8e0806b53cca144684d5b9c8a02319cf5ce10120c50e6eef2",
    "encoding/json/decode.go": "a91535f18f9a2c8380448b1c84c4c2017dbe3d530a10faf8babf03494042da48",
    "strings/reader.go": "cceec92b1c65a8b3b2b5fc2991ea0a54b1bf6c5fb75981de5fa91c7b2dadbb6d",
}
SOURCE = r"""package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

func render(x any) {
	switch v := x.(type) {
	case json.Number:
		s := v.String()
		fmt.Println(s)
	case []any:
		n := len(v)
		room := cap(v)
		fmt.Println(n)
		fmt.Println(room)
		for _, entry := range v {
			render(entry)
		}
	case map[string]any:
		child := v["v"]
		render(child)
	case nil:
		fmt.Println("null")
	default:
		fmt.Println("unexpected tag")
	}
}

func main() {
	d := json.NewDecoder(os.Stdin)
	d.UseNumber()
	var out any
	err := d.Decode(&out)
	fmt.Println(err == nil)
	render(out)

	err = d.Decode(&out)
	fmt.Println(err == nil)
	render(out)

	err = d.Decode(&out)
	fmt.Println(err == nil)
	render(out)

	err = d.Decode(&out)
	fmt.Println(err == nil)
	render(out)

	err = d.Decode(&out)
	fmt.Println(err == io.EOF)
	render(out)
}
""".encode()
SRC_SHA = "3496c3fe924a37b1858514c7fb7124e40b924b91769ffde69aae055c925fa428"
STREAMS = {
    "pipe": ("                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             9007199254740993\n{\"v\":[0],\"v\":[-0,1e+2,1.00]}\nnull\n-9007199254740984".encode(), "true\n9007199254740993\ntrue\n3\n4\n-0\n1e+2\n1.00\ntrue\nnull\ntrue\n-9007199254740984\ntrue\n-9007199254740984\n".encode()),
    "regular": ("                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           9007199254740997\n{\"v\":[17],\"v\":[-0,3.50e-5,1e002]}\nnull\n42".encode(), "true\n9007199254740997\ntrue\n3\n4\n-0\n3.50e-5\n1e002\ntrue\nnull\ntrue\n42\ntrue\n42\n".encode()),
}
STREAM_PINS = {
    "pipe": ("8657faaffc0090fe248152dae089130c79654465de4815cde2748113087621fe", "1030f17d63f506dd1b2c37f945f1da0d313e7d0270c4fa6d112a9c0158e232cd"),
    "regular": ("29baa823cd0178634536b2693b18f3f360fd2c0cf3c6a4a459591353c22f5ed8", "4df8285eea945a16184e54acf1acb9b0dacf48995a7ebdb718a79dad588b7f70"),
}


def jwrite(path, value):
    path.write_text(json.dumps(value, sort_keys=True, indent=2) + "\n", encoding="ascii")


def checked_chain(frozen):
    manifest = json.loads(frozen[("go2rust-manifest.json",)])
    rows = manifest["files"]
    require(manifest["schema"] == "go2rust-manifest/v1" and
            len(rows) == 1 and not manifest.get("test_only_packages"), "unexpected witness scope")
    entry, leaf = Path("src/main.rs"), Path("src/ported/main.rs")
    group_name = "p_" + sha(NAME.encode())[:16]
    file_name = "f_" + sha(b"main.go")[:16]
    group = Path("src/groups", group_name, "mod.rs")
    row = rows[0]
    require((row["go"], row["package"], row["role"], row["rust"], row["sha256"]) ==
            ("main.go", NAME, "production", leaf.as_posix(), SRC_SHA), "lost the exact authored source")
    relative = "../../ported/main.rs"
    gd = frozen[group.parts].splitlines()
    require(len(gd) == 2 and gd[0] == f'#[path="{relative}"] mod {file_name};'.encode() and
            gd[1] in (f"pub use {file_name}::{{g_render,g_main}};".encode(),
                      f"pub use {file_name}::{{g_main,g_render}};".encode()),
            "wrong physical witness module")
    active = f'#[path="groups/{group_name}/mod.rs"] pub mod {group_name};'.encode()
    dispatch = f"fn main() {{ crate::{group_name}::g_main(); }}".encode()
    rs = [r for r in frozen[entry.parts].splitlines() if r]
    require(len(set(rs)) == len(rs) and active in rs and dispatch in rs and
            b"mod go_json_v1_stream;" in rs and b"pub mod go_closed_any;" in rs,
            "missing active native witness entry/JSON/Any linkage")
    require(("src", "lib.rs") not in frozen and frozen[("Cargo.toml",)] ==
            b'[package]\nname = "go2rust-output"\nversion = "0.0.0"\nedition = "2021"\npublish = false\n',
            "unexpected alternate native target")
    chain = {entry.parts, group.parts, leaf.parts}
    for declaration in rs[1:]:
        if declaration in {active, dispatch}:
            continue
        m = re.fullmatch(rb"(?:pub(?:\(crate\))? )?mod (go_[a-z0-9_]+);", declaration)
        require(m is not None, "non-runtime top-level code in narrow witness")
        path = "src", m[1].decode() + ".rs"
        require(path in frozen, "runtime module not in frozen snapshot")
        chain.add(path)
    require(chain == {p for p in frozen if p[-1].endswith(".rs")},
            "witness must either link every emitted Rust input or be explicitly re-audited")
    generated = frozen[leaf.parts]
    require(generated.count(b"NumberedDecoder::new_stdio_numbered(") == 1 and
            generated.count(b".set_use_number()") == 1 and
            generated.count(b".decode_into(&mut ") == 5, "native typed calls not physically emitted")
    runtime = frozen[("src", "go_json_v1_stream.rs")]
    require(runtime.count(b"self.refill_confirmed_fd(spare)") == 1 and
            b"self.reader.checked_os_file()" in runtime and
            b"file.read(&mut self.fd_refill[..spare])" in runtime and
            b"self.buffer.extend_from_slice(&self.fd_refill[..n])" in runtime and
            b"self.reader.read(dst.clone())" in runtime and b"NumberedWindow::Stdin" in runtime and
            b"ScalarAny::JsonNumber(JsonNumber(Str::new(&data[start..i])))" in runtime and
            b".append_values(vec![value], 16, true)" in runtime, "shared refilling/number/capacity runtime missing")
    require(json.loads(frozen[("go2rust-json-v1-records-profile.json",)]) ==
            {"feature": FEATURE, "go_source_sha256": STD}, "wrong pinned decoder profile")
    require(json.loads(frozen[("go2rust-append-profile.json",)])["profile"] == HEAP,
            "wrong native Go capacity oracle")
    handles = frozen[("src", "go_live_input_file.rs")]
    require(b".as_fd().try_clone_to_owned()" in handles and b"file.read(dst)" in handles,
            "actual safe process descriptor operations are not linked")
    for payload, _ in STREAMS.values():
        require(all(payload not in content for content in frozen.values()), "input leaked into transpiled sources")
    return chain, {group.parent.as_posix() + "/" + relative: leaf.parts}


def direct(exe, env, work, proof, role, kind):
    payload, expected = STREAMS[kind]
    label = role + "-" + kind
    base = work / "run"
    cursor = None
    if kind == "pipe":
        result = subprocess.run([str(exe)], cwd=base, env=env, input=payload,
                                capture_output=True, timeout=30)
    else:
        target = work / "stdin-regular-file"
        with target.open("rb", buffering=0) as source:
            require(source.read() == payload, "private regular stdin bytes changed")
            source.seek(0)
            result = subprocess.run([str(exe)], cwd=base, env=env, stdin=source,
                                    capture_output=True, timeout=30)
            cursor = source.tell()
            require(cursor == len(payload), "the actual shared regular-file cursor did not reach EOF")
    (proof / (label + ".stdout")).write_bytes(result.stdout)
    (proof / (label + ".stderr")).write_bytes(result.stderr)
    (proof / (label + ".exit-status")).write_text(str(result.returncode) + "\n", encoding="ascii")
    require(result.returncode == 0 and result.stderr == b"" and result.stdout == expected,
            label + ": real process descriptor observation differs")
    return {"status": 0, "stderr_bytes": 0, "stdout_sha256": sha(result.stdout), "regular_fd_end": cursor}


def run_delayed_pipe(exe, env, work, proof, label):
    payload, expected = STREAMS["pipe"]
    first, marker, rest = payload.partition(b"\n")
    first += marker
    lines = expected.splitlines(keepends=True)
    prefix = b"".join(lines[:2])
    require(marker == b"\n" and first and rest and len(rest) < 512, "wrong staged JSON input boundary")
    read_fd, writer_fd = os.pipe()
    prefix_stdout = bytearray()
    tail_stdout, stderr = b"", b""
    child = None
    issue = None
    flags = None
    pause = 0.15
    state = {"prefix_observed": False, "held_open_without_output": False}

    def flags_unchanged(label):
        current = fcntl.fcntl(read_fd, fcntl.F_GETFL)
        state[label] = current
        require(flags == current and current & os.O_NONBLOCK, "inherited stdin flags changed")

    try:
        os.set_blocking(read_fd, False)
        flags = fcntl.fcntl(read_fd, fcntl.F_GETFL)
        state["initial_flags"] = flags
        require(flags & os.O_NONBLOCK, "private pipe is not nonblocking")
        require(os.write(writer_fd, first) == len(first), "initial private frame was not fully written")
        child = subprocess.Popen([str(exe)], cwd=work / "run", env=env, stdin=read_fd,
                                 stdout=subprocess.PIPE, stderr=subprocess.PIPE)
        until = time.monotonic() + 8.0
        while len(prefix_stdout) < len(prefix):
            left = until - time.monotonic()
            require(left > 0 and select.select([child.stdout], [], [], left)[0],
                    "missing initial decoded frame before delayed input")
            chunk = os.read(child.stdout.fileno(), 4096)
            require(chunk, "program exited before the initial frame completed")
            prefix_stdout.extend(chunk)
        require(bytes(prefix_stdout) == prefix, "emitted an extra result before the delayed input")
        state["prefix_observed"] = True
        flags_unchanged("warm_flags")
        # A real frame was decoded, the reader has no buffered following
        # data, and the writer stays open. No generated fallback or EOF
        # is acceptable while the next value has not arrived.
        events = select.select([child.stdout, child.stderr], [], [], pause)[0]
        require(not events and child.poll() is None, "decoder did not wait for the next private frame")
        state["held_open_without_output"] = True
        flags_unchanged("waiting_flags")
        require(os.write(writer_fd, rest) == len(rest), "delayed private frame was not fully written")
        os.close(writer_fd)
        writer_fd = None
        tail_stdout, stderr = child.communicate(timeout=12.0)
        flags_unchanged("terminal_flags")
    except (OSError, ValueError, AssertionError, subprocess.TimeoutExpired) as exc:
        issue = str(exc)
    finally:
        if writer_fd is not None:
            os.close(writer_fd)
        if child is not None and issue is not None:
            if child.poll() is None:
                child.kill()
            tail_stdout, stderr = child.communicate(timeout=3.0)
        os.close(read_fd)
    recorded = bytes(prefix_stdout) + tail_stdout
    status = child.returncode if child is not None else 1
    state["hold_seconds"] = pause
    state["attempt_status"] = status
    if issue is not None:
        state["issue"] = issue
    (proof / (label + ".stdout")).write_bytes(recorded)
    (proof / (label + ".stderr")).write_bytes(stderr)
    (proof / (label + ".exit-status")).write_text(str(status) + "\n", encoding="ascii")
    jwrite(proof / (label + ".readiness.json"), state)
    require(issue is None and status == 0 and stderr == b"" and recorded == expected,
            label + ": delayed nonblocking process descriptor observation differs")
    return {"status": 0, "stderr_bytes": 0, "stdout_sha256": sha(recorded),
            "regular_fd_end": None, "readiness": state}


def typed_status_identity(cargo, rust, runner, clone, work, proof, frozen, chain, aliases):
    # A compiler-owned data-only Rust unit, not an adverse JSON/file run.
    # It exercises the pointer stored by the shared status ledger directly.
    target = work / "identity-fresh-target"
    require(not target.exists(), "identity harness target was already used")
    log = capture([cargo, "test", "--no-run", "--bin", "go2rust-output", "--offline", "--locked",
                   "--message-format=json"], clone, rust | {"CARGO_TARGET_DIR": str(target)},
                  proof, "identity-build")
    rows = [json.loads(line) for line in log.splitlines() if line]
    require([r["success"] for r in rows if r["reason"] == "build-finished"] == [True],
            "identity binary did not build exactly once")
    hit = [r for r in rows if r["reason"] == "compiler-artifact" and r.get("executable")]
    require(len(hit) == 1, "exact identity binary missing")
    row = hit[0]
    exe = Path(row["executable"])
    require(row["fresh"] is False and row["profile"]["test"] is True and
            row["target"]["kind"] == ["bin"] and row["target"]["name"] == "go2rust-output" and
            row["target"]["src_path"] == str(clone / "src" / "main.rs") and
            row["manifest_path"] == str(clone / "Cargo.toml") and exe.parent == target / "debug" / "deps" and
            re.fullmatch(r"go2rust_output-[0-9a-f]+", exe.name) and
            exe.is_file() and not exe.is_symlink() and exe.resolve(strict=True) == exe,
            "identity binary is not bound to frozen native source")
    dep = BASE["regular_dep_info"](exe.with_suffix(".d"))
    BASE["lexical_linked_inputs"](dep, exe, frozen, aliases, chain)
    (proof / "identity.rustc-dep-info").write_bytes(dep)
    name = "go_json_v1_stream::live_window::typed_status_tests::shared_status_identity_and_offset"
    listing = capture([exe, "--list", "--format", "terse"], work / "run", runner, proof,
                      "identity-list", direct=True).decode().splitlines()
    require(listing in ([name + ": test"], [name + ": test", "", "1 test, 0 benchmarks"]),
            "expected exactly the requested data-only unit")
    report = capture([exe, "--exact", name, "--test-threads", "1", "--nocapture"],
                     work / "run", runner, proof, "identity-direct", direct=True)
    require(b"1 passed; 0 failed" in report and
            re.findall(rb"(?m)^test (.+) \.\.\. ok$", report) == [name.encode()],
            "typed status pointer identity/offset did not qualify exactly")
    return {"root": name, "status": 0, "stderr_bytes": 0, "linked_dep_info_sha256": sha(dep)}


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("compiler", type=Path)
    p.add_argument("proof", type=Path)
    p.add_argument("work", type=Path)
    a = p.parse_args()
    cli = a.compiler.absolute()
    require(cli.resolve(strict=True) == cli and cli.is_file(), "expected verified actual compiler")
    digest = sha(cli.read_bytes())
    proof, work = a.proof.absolute(), a.work.absolute()
    require(proof.parent == work.parent and proof != work, "evidence and private scratch must be siblings")
    proof.mkdir(mode=0o700)
    work.mkdir(mode=0o700)
    for name in ("tmp", "tools", "run", "empty-path", "cargo-home", "go-source"):
        (work / name).mkdir()
    require(sha(SOURCE) == SRC_SHA and {k: (sha(p), sha(o)) for k, (p, o) in STREAMS.items()} == STREAM_PINS,
            "authored input or oracle pins changed")
    (proof / "authored-main.go.source").write_bytes(SOURCE)
    go = os.environ | {
        "GOENV": "off", "GOTOOLCHAIN": "local", "GOWORK": "off", "GOTELEMETRY": "off",
        "GOFLAGS": "", "GOEXPERIMENT": "", "GOPROXY": "off", "GOSUMDB": "off", "GOVCS": "*:off",
        "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0", "GOTMPDIR": str(work / "tmp"),
    }
    provider = go | {"RUSTUP_TOOLCHAIN": "1.93.1"}
    require(run(["go", "version"], work, go).stdout == b"go version go1.26.3 linux/amd64\n" and
            run(["rustc", "--version"], work, provider).stdout.startswith(b"rustc 1.93.1 "), "wrong native tools")
    goroot = Path(run(["go", "env", "GOROOT"], work, go).stdout.decode().strip())
    require({name: sha((goroot / "src" / name).read_bytes()) for name in STD} == STD,
            "wrong exact Go stream source")
    rust, runner = rust_env(work, provider)
    cargo = work / "tools" / "cargo"
    require(run([cargo, "--version"], work, rust).stdout.startswith(b"cargo 1.93.1 "), "wrong Cargo")
    gohome = work / "go-source"
    (gohome / "go.mod").write_text(f"module {NAME}\n\ngo 1.26.3\n", encoding="ascii")
    native_source = gohome / "main.go"
    native_source.write_bytes(SOURCE)
    exe = work / "run" / "oracle"
    capture(["go", "build", "-p=1", GO_HEAP, "-o", exe, "."], gohome, go, proof, "go-build")
    out = work / "emitted"
    capture([cli, "translate", "--source", gohome, "--package", ".", "--tests", "omit", "--rust-layout",
             "legacy", "--postprocess", "none", "--append-profile", HEAP, "--out", out], gohome, go, proof, "translate")
    require(native_source.read_bytes() == SOURCE, "translation rewrote the authored input")
    frozen = read_project(out)
    snapshot = proof / "generated"
    archive_project(snapshot, frozen)
    require(read_project(snapshot) == frozen, "emitted snapshot bytes differ")
    jwrite(proof / "generated.json", {"/".join(p): sha(v) for p, v in sorted(frozen.items())})
    chain, aliases = checked_chain(frozen)
    shutil.rmtree(gohome)
    shutil.rmtree(out)
    for kind, (payload, expected) in STREAMS.items():
        (proof / (kind + ".input")).write_bytes(payload)
        (proof / (kind + ".expected.stdout")).write_bytes(expected)
    file = work / "stdin-regular-file"
    file.write_bytes(STREAMS["regular"][0])
    require(file.is_file() and not file.is_symlink(), "real regular descriptor required")
    go_rows = {k: direct(exe, go, work, proof, "go-direct", k) for k in STREAMS}
    delayed = {"go": run_delayed_pipe(exe, go, work, proof, "go-direct-delayed-pipe")}
    exe.unlink()
    rows = {}
    identity = None
    for profile in ("debug", "release"):
        clone, target = work / f"{profile}-private", work / f"{profile}-fresh-target"
        archive_project(clone, frozen)
        require(read_project(clone) == frozen and not target.exists(), "nonfresh Rust build inputs")
        try:
            options = ["--release"] if profile == "release" else []
            log = capture([cargo, "build", "--offline", "--locked", "--message-format=json", *options],
                          clone, rust | {"CARGO_TARGET_DIR": str(target)}, proof, f"{profile}-build")
            out_exe, dep = linked_binary(log, target, profile, clone, frozen, chain, aliases)
            (proof / f"{profile}.rustc-dep-info").write_bytes(dep)
            rows[profile] = {"dep_info_sha256": sha(dep), "streams": {
                k: direct(out_exe, runner, work, proof, profile + "-direct", k) for k in STREAMS}}
            delayed[profile] = run_delayed_pipe(out_exe, runner, work, proof, profile + "-direct-delayed-pipe")
            if profile == "debug":
                identity = typed_status_identity(cargo, rust, runner, clone, work, proof, frozen, chain, aliases)
        finally:
            require(read_project(clone) == frozen and read_project(snapshot) == frozen,
                    "linked Rust source changed")
            shutil.rmtree(clone)
    require(sha(cli.read_bytes()) == digest, "translator changed during qualification")
    receipt = {"scope": "authored real blocking and delayed nonblocking stdin pipes and redirected regular fd; no Go os.Open or unchanged GoJQ",
               "compiler_sha256": digest, "source_sha256": SRC_SHA, "go_flags": GO_HEAP,
               "go": go_rows, "rust": rows, "input_pins": STREAM_PINS,
               "typed_status_identity": identity, "nonblocking_delayed_pipe": delayed,
               "nonblocking_delayed_input_pins": STREAM_PINS["pipe"]}
    jwrite(proof / "receipt.json", receipt)
    print(json.dumps(receipt, sort_keys=True))


if __name__ == "__main__":
    main()
