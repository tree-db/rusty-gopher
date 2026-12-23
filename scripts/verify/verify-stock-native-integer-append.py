#!/usr/bin/env python3
"""Replay unchanged stock AppendInt/AppendUint Examples and one separate byte-header witness."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import shlex
import shutil
import signal
import tempfile
import time

if not __debug__:
    raise SystemExit("integer append qualification requires assertions")

HERE = Path(__file__).resolve().parent
BASE = runpy.run_path(str(HERE / "verify-stock-immediate-fresh-receiver.py"))
PriorCapture, pin = BASE["Capture"], BASE["pin_input"]
snapshot, restore = BASE["read_project"], BASE["archive_project"]
GO_REVISION = "2dc996f71b0ebafb77e64433e58333e049488a3c"
PINS = {
    "src/strconv/example_test.go": "fe5f44f9ef37e00f67331812c16acb194e64bc35eeee4a14b24e9058645ccac1",
    "src/strconv/number.go": "dda43e8c91d95f9dea0c46b2fec6637e5520cae099e40c5965dca0e41bbaab9e",
    "src/internal/strconv/itoa.go": "cfda0d39152dc8ad8e2eb0407682c399ea0a321796211e015096fa57b17a35d5",
    "src/runtime/malloc.go": "67e74184452cc6cb5bedee04fbbd6f395822e1cffbb4f91ad4a484796d7f021f",
    "src/runtime/slice.go": "90e3cf05f3c055780fe5b8b9b1cdda27dbc5a4956c49c152fd8935b0c96375e0",
    "src/runtime/msize.go": "0164d15295726608812842b429e241f553a314985a7c6aa48cb1ad24346a52dd",
    "src/log/log.go": "57ac96bed54d29c3ed472f6af3001a6258021d123363068d3630875b7704ecf0",
    "LICENSE": "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad",
    "PATENTS": "96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc",
}
class ScopedCapture(PriorCapture):
    """Inherit only the stable file receipt budget, never legacy child capture."""

    def __init__(self, scratch, sessions):
        super().__init__(scratch)
        self.sessions = sessions

    def run(self, argv, cwd, env, stem):
        assert not stem.suffix and stem.parent.is_dir()
        # Both streams have a strict live-byte cap. Budget for two streams,
        # and retain space for the existing exact per-stage receipt.
        limit = min(256 * 1024, max(0, self.remaining - 2048) // 2)
        status, out, err = self.sessions.command(stem.name, argv, cwd, env, stem.parent,
                                                 limit=limit, timeout=90)
        spent = len(out) + len(err) + (stem.with_suffix(".receipt.json")).stat().st_size
        assert spent <= self.remaining
        self.remaining -= spent
        self.keep(stem.with_suffix(".exit-status"), (str(status) + "\n").encode())
        if status:
            raise SystemExit(status if status > 0 else 128 - status)
        return out, err



PROFILE = "go1.26.3-linux-amd64-v1-heap"
STUB = b"package strconv\n"
CONTROL = b"""package strconv_test

import (
	"fmt"
	"strconv"
)

func Example() {
	signedBacking := []byte("Ax")
	signed := signedBacking[:1:2]
	signed = strconv.AppendInt(signed, -42, 16)
	fmt.Println(string(signed))
	fmt.Println(string(signedBacking))

	unsignedBacking := []byte("Bxy")
	unsigned := unsignedBacking[:1:3]
	unsigned = strconv.AppendUint(unsigned, 48879, 16)
	fmt.Println(string(unsigned))
	fmt.Println(string(unsignedBacking))

	unsignedFitBacking := []byte("Cwxyz")
	unsignedFit := unsignedFitBacking[:1:5]
	unsignedFit = strconv.AppendUint(unsignedFit, 48879, 16)
	fmt.Println(string(unsignedFit))
	fmt.Println(string(unsignedFitBacking))

	wide := []byte("")
	wide = strconv.AppendInt(wide, -9223372036854775808, 2)
	fmt.Println(string(wide))

	maximum := []byte("")
	maximum = strconv.AppendUint(maximum, 18446744073709551615, 36)
	fmt.Println(string(maximum))

	// Output:
	// A-2a
	// A-
	// Bbeef
	// Bxy
	// Cbeef
	// Cbeef
	// -1000000000000000000000000000000000000000000000000000000000000000
	// 3w5e11264sgsf
}
"""
ROOT = {"stock-signed": "ExampleAppendInt", "stock-unsigned": "ExampleAppendUint", "authored": "Example"}
EXPECT = {"stock-signed": b"int (base 10):-42\nint (base 16):-2a\n",
          "stock-unsigned": b"uint (base 10):42\nuint (base 16):2a\n",
          "authored": b"A-2a\nA-\nBbeef\nBxy\nCbeef\nCbeef\n-" + b"1" + b"0"*63 + b"\n3w5e11264sgsf\n"}
SITES = {"stock-signed": (1, 1, 0), "stock-unsigned": (0, 0, 2), "authored": (0, 2, 3)}
RUNTIME_SHA = "a8d3e698ee8a0c81e93f0d8ee74448696e36f059775838c03176fca38b8c5d73"

def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def receipt(capture, path, value):
    capture.keep(path, (json.dumps(value, sort_keys=True, indent=2) + "\n").encode())


def assert_original_golden(raw, name, golden):
    [body] = re.findall(rb"(?m)^func " + name.encode() + rb"\(\) \{\n(.*?)^\}$", raw, re.S)
    actual = body.split(b"\t// Output:\n")[1].splitlines()
    assert b"".join(x.removeprefix(b"\t// ") + b"\n" for x in actual) == golden
    assert all(x.startswith(b"\t// ") for x in actual)


def physical_test(files, module, raw, name, expected, sites):
    manifest = json.loads(files[("go2rust-manifest.json",)])
    external = module + "_test [" + module + ".test]"
    assert manifest["schema"] == "go2rust-manifest/v1" and manifest["test_only_packages"] == [external]
    rows = {r["go"]: r for r in manifest["files"]}
    assert len(manifest["files"]) == 2 and set(rows) == {"stock.go", "example_test.go"}
    declarations, aliases = set(), {}
    chain = {Path("src/lib.rs"), Path("src/go_example.rs")}
    for go_path, pkg, gate, source, kind in (
        ("stock.go", module, "", STUB, "production"),
        ("example_test.go", external, "#[cfg(test)] ", raw, "test"),
    ):
        mapped = Path("src/ported", Path(go_path).stem + ".rs")
        assert rows[go_path] == {"go": go_path, "rust": mapped.as_posix(), "package": pkg,
                                 "role": kind, "sha256": sha(source)}
        tag = "p_" + sha(pkg.encode())[:16]
        leaf = "f_" + sha(go_path.encode())[:16]
        g = Path("src/groups", tag, "mod.rs")
        assert files[g.parts] == (f'{gate}#[path="../../{mapped.relative_to("src").as_posix()}"] mod {leaf};\n').encode()
        declarations.add(f'{gate}#[path="groups/{tag}/mod.rs"] pub mod {tag};'.encode())
        chain.update((g, mapped))
        aliases[g.parent / "../.." / mapped.relative_to("src")] = mapped
        if kind == "test":
            test = f"{tag}::{leaf}::g_{name}"
            body = files[mapped.parts]
            assert body.startswith(f"// Generated by go2rust. Do not edit.\n#[test]\nfn g_{name}() {{\n".encode())
            assert (body.count(b"crate::go_slice::append_int_decimal("),
                    body.count(b"crate::go_native_append_integer::append_int("),
                    body.count(b"crate::go_native_append_integer::append_uint(")) == sites
            assert body.count(b"crate::go_example::run(|| {") == 1
            [digits] = re.findall(rb"(?m)^[ \t]*\},[ \t]*&\[([0-9,\s]+)\]\);[ \t]*$", body)
            assert bytes(int(x) for x in digits.split(b",") if x.strip()) == expected[:-1]
        else:
            assert files[mapped.parts] == b"// Generated by go2rust. Do not edit.\n"
    roots = json.loads(files[("go2rust-test-selection.json",)])["roots"]
    assert [(a["name"], a["go"], a["kind"]) for a in roots if a["selected"]] == [(name, "example_test.go", "example")]
    assert files[("Cargo.toml",)] == (b'[package]\nname = "go2rust-output"\nversion = "0.0.0"\n'
                                     b'edition = "2021"\npublish = false\n')
    crate = files[("src", "lib.rs")]
    native_module = b"#[cfg(test)]" + b"\nmod go_native_append_integer;\n"
    assert crate.count(native_module) == 1
    crate = crate.replace(native_module, b"")
    [header, *lines] = [line for line in crate.splitlines() if line]
    assert header == (b"#![allow(dead_code, unused_parens, unused_labels, non_snake_case, "
                      b"non_upper_case_globals, unreachable_code)]")
    known = declarations | {b"#[cfg(test)] mod go_example;"}
    assert len(lines) == len(set(lines))
    assert known | {b"pub mod go_string;", b"pub mod go_slice;"} <= set(lines)
    for x in set(lines) - known:
        m = re.fullmatch(rb"(?:pub(?:\(crate\))? )?mod (go_[a-z0-9_]+);", x)
        assert m
        path = Path("src", m[1].decode() + ".rs")
        assert path.parts in files
        chain.add(path)
    provider = Path("src", "go_native_append_integer.rs")
    assert sha(files[provider.parts]) == RUNTIME_SHA
    chain.add(provider)
    assert b"pub fn append_values" in files[("src", "go_slice.rs")]
    return chain, aliases, test


def linked_test(log, target, mode, crate, frozen, required, aliases):
    events = [json.loads(x) for x in log.splitlines()]
    assert [a["success"] for a in events if a["reason"] == "build-finished"] == [True]
    [a] = [x for x in events if x["reason"] == "compiler-artifact" and x.get("executable")]
    assert (a["manifest_path"], a["target"]["kind"], a["profile"]["test"], a["fresh"]) == (
        str(crate / "Cargo.toml"), ["lib"], True, False)
    assert Path(a["target"]["src_path"]) == crate / "src/lib.rs"
    exe = Path(a["executable"])
    assert exe.parent == target / mode / "deps" and exe.resolve(strict=True) == exe and exe.is_file()
    assert re.fullmatch("go2rust_output-[a-f0-9]{16}", exe.name)
    dep = exe.with_suffix(".d")
    assert dep.resolve(strict=True) == dep
    raw = pin(dep)
    prefix = str(exe) + ": "
    [rule] = [x[len(prefix):] for x in raw.decode().replace("\\\n", " ").splitlines() if x.startswith(prefix)]
    linked = {}
    for part in shlex.split(rule):
        q = Path(part)
        assert q.suffix == ".rs"
        spelling = q.relative_to(crate) if q.is_absolute() else q
        rel = aliases.get(spelling, spelling)
        assert (".." not in spelling.parts or spelling in aliases) and rel.parts in frozen
        source = crate / rel
        assert rel not in linked and source.resolve(strict=True) == source
        assert (crate / spelling).resolve(strict=True) == source and pin(source) == frozen[rel.parts]
        linked[rel] = sha(frozen[rel.parts])
    assert required <= set(linked)
    return exe, raw, {k.as_posix(): v for k, v in linked.items()}


def qualify(a, sessions):
    compiler, evidence = a.binary.resolve(strict=True), a.evidence.resolve()
    evidence.mkdir(mode=0o700)
    with tempfile.TemporaryDirectory(prefix="rg-stock-append-integer-") as tmp:
        work = Path(tmp).resolve()
        cap = ScopedCapture(work, sessions)
        for n in ("home", "tools", "empty", "tmp"):
            (work / n).mkdir(mode=0o700)
        clean = dict(HOME=str(work / "home"), TMPDIR=str(work / "tmp"), LC_ALL="C")
        host = clean | {"PATH": os.environ["PATH"]}
        go, git = (shutil.which(n, path=host["PATH"]) for n in ("go", "git"))
        assert go and git
        go_env = host | dict(GOENV="off", GOWORK="off", GOTOOLCHAIN="local", GOFLAGS="", GOEXPERIMENT="",
                             GOOS="linux", GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0", GOPROXY="off",
                             GOSUMDB="off", GOTELEMETRY="off", GOMAXPROCS="2",
                             GOCACHE=str(work / "go-cache"), GOMODCACHE=str(work / "go-modcache"))
        direct = clean | {"PATH": str(work / "empty")}
        out, err = cap.run([go, "version"], work, go_env, evidence / "go-version")
        assert not err and out == b"go version go1.26.3 linux/amd64\n"
        out, err = cap.run([go, "env", "GOROOT"], work, go_env, evidence / "go-root")
        assert not err
        root = Path(out.decode().strip()).resolve(strict=True)
        inputs = {n: pin(root / n, h) for n, h in PINS.items()}
        for n, raw in inputs.items():
            cap.keep(evidence / ("stock-" + Path(n).name + ".source"), raw)
        private = work / "go-sdk"
        shutil.copytree(root, private, symlinks=True)
        assert all(pin(private / n, h) == inputs[n] for n, h in PINS.items())
        go = private / "bin" / "go"
        assert go.resolve(strict=True) == go and os.access(go, os.X_OK)
        go_env |= {"GOROOT": str(private), "PATH": str(private / "bin") + os.pathsep + host["PATH"]}
        # Use only the provider already installed by the repository toolchain
        # action. Invoking a rustup proxy can install into the private HOME.
        configured = os.environ.get("RUSTUP_HOME")
        rustup = Path(configured) if configured else Path(os.environ["HOME"]) / ".rustup"
        assert rustup.is_absolute()
        sysroot = (rustup / "toolchains" / "1.93.1-x86_64-unknown-linux-gnu").resolve(strict=True)
        sysbin = (sysroot / "bin").resolve(strict=True)
        tools = work / "tools"
        for n in ("rustc", "cargo", "rustdoc"):
            real = (sysbin / n).resolve(strict=True)
            assert real == sysbin / n and real.is_file() and os.access(real, os.X_OK)
            (tools / n).symlink_to(real)
        for n in ("cc", "gcc", "ar", "as", "ld"):
            tool = shutil.which(n, path=host["PATH"])
            assert tool
            (tools / n).symlink_to(Path(tool).resolve(strict=True))
        rust = clean | dict(PATH=str(tools), CARGO_NET_OFFLINE="true", CARGO_BUILD_JOBS="2", CARGO_INCREMENTAL="0")
        assert not shutil.which("go", path=rust["PATH"]) and not shutil.which("go", path=direct["PATH"])
        out, err = cap.run([tools / "rustc", "--print", "sysroot"], work, rust, evidence / "rust-sysroot")
        assert not err and Path(out.decode().strip()).resolve(strict=True) == sysroot
        for n in ("cargo", "rustc"):
            out, err = cap.run([tools / n, "--version"], work, rust, evidence / (n + "-version"))
            assert not err and out.startswith((n + " 1.93.1 ").encode())
        commit, tree = [cap.run([git, "--no-replace-objects", "rev-parse", rev], HERE.parents[1],
                                host, evidence / tag)[0].decode().strip()
                        for rev, tag in (("HEAD", "commit"), ("HEAD^{tree}", "tree"))]
        assert os.environ.get("GITHUB_SHA", commit) == commit
        with compiler.open("rb") as handle:
            digest = hashlib.file_digest(handle, "sha256").hexdigest()
        assert re.fullmatch(r"[0-9a-f]{64}", a.compiler_sha) and digest == a.compiler_sha
        receipt(cap, evidence / "provenance.json", {"commit": commit, "tree": tree, "compiler_sha256": digest,
                "go_revision": GO_REVISION, "pinned_go_sources": PINS, "append_profile": PROFILE,
                "scope": "two unchanged original stock Examples and separate small authored alias control"})
        pending = {}
        for label in ROOT:
            raw = CONTROL if label == "authored" else inputs["src/strconv/example_test.go"]
            name, expected = ROOT[label], EXPECT[label]
            assert_original_golden(raw, name, expected)
            proof = evidence / label
            proof.mkdir(mode=0o700)
            cap.keep(proof / "example_test.go.source", raw)
            cap.keep(proof / "expected.stdout", expected)
            module = "example.invalid/native-append-integer-" + label
            source, emitted, exe = (work / (label + "-" + n) for n in ("source", "emitted", "go"))
            source.mkdir(mode=0o700)
            (source / "go.mod").write_text(f"module {module}\n\ngo 1.26.3\n")
            (source / "stock.go").write_bytes(STUB)
            (source / "example_test.go").write_bytes(raw)
            where, target = (source, ".") if label == "authored" else (work, "strconv")
            cap.run([go, "test", "-gcflags=all=-d=variablemakethreshold=0", "-p=1", "-c", "-o", exe, target],
                    where, go_env, proof / "go-build")
            out, err = cap.run([exe, "-test.run", "^" + name + "$", "-test.v", "-test.count=1"], work, direct, proof / "go-run")
            assert not err and re.findall(rb"(?m)^=== RUN   (\w+)$", out) == [name.encode()]
            assert re.findall(rb"(?m)^--- PASS: (\w+) ", out) == [name.encode()]
            exe.unlink()
            cap.run([compiler, "translate", "--source", source, "--package", ".", "--tests", "examples",
                     "--example-root", name, "--append-profile", PROFILE, "--rust-layout", "legacy",
                     "--postprocess", "none", "--out", emitted], work, go_env, proof / "translate")
            frozen = snapshot(emitted)
            archive = proof / "generated"
            restore(archive, frozen)
            assert snapshot(archive) == frozen
            receipt(cap, proof / "generated.json", {"/".join(k): sha(v) for k, v in frozen.items()})
            chain, aliases, test = physical_test(frozen, module, raw, name, expected, SITES[label])
            assert (source / "example_test.go").read_bytes() == raw
            shutil.rmtree(source)
            shutil.rmtree(emitted)
            assert not (source.exists() or emitted.exists() or exe.exists())
            pending[label] = archive, frozen, chain, aliases, test, proof
        assert all(pin(private / n, h) == inputs[n] for n, h in PINS.items())
        for name in ("go-sdk", "go-cache", "go-modcache"):
            if (work / name).exists():
                shutil.rmtree(work / name)
            assert not (work / name).exists()
        for label, (archive, frozen, chain, aliases, test, proofs) in pending.items():
            for mode in ("debug", "release"):
                target, crate, cargo_home = (work / (label + "-" + mode + "-" + n) for n in ("target", "crate", "cargo"))
                cargo_home.mkdir(mode=0o700)
                restore(crate, frozen)
                proof = proofs / mode
                proof.mkdir(mode=0o700)
                flags = ["--release"] if mode == "release" else []
                out, _ = cap.run([tools / "cargo", "test", "--no-run", "--lib", "--offline", "--locked",
                                  "--message-format=json", *flags], crate,
                                 rust | dict(CARGO_HOME=str(cargo_home), CARGO_TARGET_DIR=str(target)), proof / "build")
                binary, raw, links = linked_test(out, target, mode, crate, frozen, chain, aliases)
                cap.keep(proof / "rustc-dep-info.txt", raw)
                out, err = cap.run([binary, "--list", "--format", "terse"], work, direct, proof / "list")
                assert not err and out == (test + ": test\n").encode()
                out, err = cap.run([binary, "--exact", test, "--test-threads", "1", "--nocapture"], work, direct, proof / "rust")
                assert not err and b"1 passed; 0 failed" in out
                assert re.findall(rb"(?m)^test (.+) \.\.\. ok$", out) == [test.encode()]
                assert snapshot(crate) == snapshot(archive) == frozen
                receipt(cap, proof / "receipt.json", {"root": test, "mode": mode, "exit": 0, "no_go_path": True,
                        "retired_go_working_source": True, "dep_sha256": sha(raw), "linked": links})
        receipt(cap, evidence / "result.json", {
            "native_and_direct_rust_profiles": "pass",
            "originals": [ROOT["stock-signed"], ROOT["stock-unsigned"]],
            "original_rows": 4, "authored": ROOT["authored"], "authored_rows": 8,
            "fixed_cohort_credit": 0, "whole_strconv": False})

def main():
    cli = argparse.ArgumentParser(description=__doc__)
    cli.add_argument("--binary", type=Path, required=True)
    cli.add_argument("--compiler-sha", required=True)
    cli.add_argument("--evidence", type=Path, required=True)
    cli.add_argument("--cleanup-marker", type=Path, required=True)
    args = cli.parse_args()
    marker = args.cleanup_marker.absolute()
    assert marker.parent.resolve(strict=True) == marker.parent
    assert marker.parent != args.evidence.absolute() and args.evidence.absolute() not in marker.parents
    assert not marker.exists() and not marker.is_symlink()
    custody = runpy.run_path(str(HERE / "private-replay-sessions.py"))
    sessions = custody["ProcessSessions"]()
    sessions.deadline = min(sessions.deadline, time.monotonic() + 330)
    previous = signal.signal(signal.SIGTERM, sessions.request_stop)
    try:
        qualify(args, sessions)
    finally:
        signal.signal(signal.SIGTERM, previous)
        if not sessions.active and not sessions.interrupted:
            custody["put"](marker.parent, marker.name, custody["CHILD_SESSIONS_REAPED"])

if __name__ == "__main__":
    main()
