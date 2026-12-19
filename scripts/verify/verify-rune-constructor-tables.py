#!/usr/bin/env python3
"""Exact stock-Go/Go-free-Rust parity for selected private immutable rune rows."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import tempfile

if not __debug__:
    raise SystemExit("verifier requires enabled assertions")

REV = "5ccd90ef52e1e632236f7326478d4faa74f99438"
PINS = {
    "LICENSE": "9d4735cad9f434ef007101e065ff31b01c47b539",
    "util/runes/runes.go": "a72355641072ee6111e8ddbde4eff8a3cf9a539b",
    "util/runes/runes_test.go": "54498eb8e518c0fa35c86c292d48b94a3097a0d7",
}
ROOTS = {"TestIndex", "TestLastIndex", "TestIndexAny", "TestEqual"}
NATIVE = re.compile(rb"(?m)^test .*::g_(Test[A-Za-z0-9]+) \.\.\. ok$")
GO = re.compile(rb"(?m)^--- PASS: (Test[A-Za-z0-9]+) ")
QUOTE_MARKER = b"RUNE-DIAG|"
CONTROL = r"""package fixture
import "testing"

type sample struct { values []rune; size int }
func create(input string, n int) sample {
    return sample{size: n, values: []rune(input)}
}
var seed = "\x00\x07\x08\x0b\x0c\r\t\n'\"\\\x7f\xff\xc0\xaf\u0085\U000f0000😀"
var table = []sample{create(seed+"", 18), create("", 0)}
func measure(a []rune) int {
    if len(a) > 0 && a[0] == -1000 { return -1 }
    return len(a)
}
func measureIndirect(a []rune) int { return measure(a) }
func apply(t *testing.T, f func([]rune) int, rows []sample) {
    for _, row := range rows {
        if got := f(row.values); got != row.size {
            t.Errorf("wanted %d got %d (%q)", row.size, got, row.values)
        }
    }
}
func TestHeld(t *testing.T) { apply(t, measure, table); apply(t, measureIndirect, table) }
"""
DIAG = r"""
func TestDiagnostic(t *testing.T) {
    for i, row := range table {
        if i == 0 { t.Errorf("RUNE-DIAG|%q", row.values) }
    }
}
"""
NEGATIVES = {
    "slot-write": ("if len(a) > 0 && a[0] == -1000 { return -1 }", "if len(a)>0 { a[0]=88 }", "callback must only observe rune contents"),
    "capacity": ("return len(a)", "return cap(a)", "callback must only observe rune contents"),
    "row-capacity": ("if got := f(row.values);", "if got := cap(row.values);", "table fields must only observe rune contents"),
    "address": ("if len(a) > 0 && a[0] == -1000 { return -1 }", "if len(a)>0 { _ = &a[0] }", "callback must only observe rune contents"),
    "closure": ("if len(a) > 0 && a[0] == -1000 { return -1 }", "if len(a)>0 { _ = func() rune { return a[0] } }", "callback must only observe rune contents"),
    "alternate-mutator": ("return measure(a)", "if len(a)>0 { a[0]=88 }; return measure(a)", "callback must only observe rune contents"),
    "constructor-side-effect": ("return sample{", "println(n); return sample{", "requires a total scalar-to-row constructor"),
    "unstable-string": ("apply(t, measure, table);", "seed += \"x\"; apply(t, measure, table);", "arguments must be stable scalar values"),
    "constructor-escape": ("apply(t, measure, table);", "_ = create(\"\", 0); apply(t, measure, table);", "constructor may only initialize proved tables"),
    "table-escape": ("apply(t, measure, table);", "_ = table; apply(t, measure, table);", "permits only fresh ranges"),
}


EXPECTED_REFUSALS = {'address': (22, 40, 'rune test helper callback must only observe rune contents'), 'alternate-mutator': (22, 66, 'rune test helper callback must only observe rune contents'), 'capacity': (22, 40, 'rune test helper callback must only observe rune contents'), 'closure': (22, 40, 'rune test helper callback must only observe rune contents'), 'constructor-escape': (22, 35, 'rune table constructor may only initialize proved tables'), 'constructor-side-effect': (9, 22, 'rune constructor table requires a total scalar-to-row constructor'), 'row-capacity': (17, 23, 'rune constructor table fields must only observe rune contents'), 'slot-write': (22, 40, 'rune test helper callback must only observe rune contents'), 'table-escape': (22, 35, 'rune constructor table permits only fresh ranges or a proved test-helper argument'), 'unstable-string': (9, 29, 'rune constructor table arguments must be stable scalar values')}

def run(argv, env, cwd, expect=None, timeout=100):
    p = subprocess.run([str(a) for a in argv], env=env, cwd=cwd, capture_output=True, timeout=timeout)
    if expect is not None and p.returncode != expect:
        raise SystemExit(f"{Path(argv[0]).name}: expected status {expect}, observed {p.returncode}\n"
                         + (p.stdout + p.stderr).decode("utf-8", "backslashreplace"))
    return p


def sha(data):
    return hashlib.sha256(data).hexdigest()


def checkout(src, dest):
    for n, expected in PINS.items():
        data = (src / n).read_bytes()
        assert hashlib.sha1(b"blob " + str(len(data)).encode() + b"\0" + data, usedforsecurity=False).hexdigest() == expected, n
        f = dest / n
        f.parent.mkdir(exist_ok=True, parents=True)
        f.write_bytes(data)
    (dest / "go.mod").write_text("module github.com/gobwas/glob\ngo 1.26\n")


def record(p):
    return {"status": p.returncode, "stdout_sha256": sha(p.stdout), "stderr_sha256": sha(p.stderr)}


def native_tools(work):
    rustc = Path(shutil.which("rustc")).resolve()
    sys = Path(subprocess.check_output([rustc, "--print", "sysroot"], text=True).strip()) / "bin"
    tools = work / "tools"
    tools.mkdir()
    for n in ("rustc", "rustdoc", "cargo"):
        (tools / n).symlink_to(sys / n)
    for n in ("cc", "gcc", "ar", "as", "ld"):
        (tools / n).symlink_to(Path(shutil.which(n)).resolve())
    home = work / "home"
    home.mkdir()
    env = {"PATH": str(tools), "HOME": str(home), "CARGO_HOME": str(home),
           "CARGO_BUILD_JOBS": "1", "CARGO_INCREMENTAL": "0", "CARGO_PROFILE_DEV_DEBUG": "0",
           "RUSTFLAGS": "-Awarnings", "LC_ALL": "C"}
    assert shutil.which("go", path=str(tools)) is None
    return tools / "cargo", env


def evidence_run(args, work):
    go = Path(shutil.which("go")).resolve()
    compiler = args.compiler.resolve(strict=True)
    assert sha(compiler.read_bytes()) == args.compiler_sha
    env = os.environ.copy()
    for k in ("GODEBUG", "GOEXPERIMENT", "GOCOMPILEDEBUG", "GOCACHEPROG"):
        env.pop(k, None)
    if bridge := env.pop("RG_RUNE_CONSTRUCTOR_GOCACHEPROG", ""):
        env["GOCACHEPROG"] = bridge
    env.update(GOENV="off", GOWORK="off", GOFLAGS="", GOPROXY="off", GOSUMDB="off",
               GOTOOLCHAIN="local", GOOS="linux", GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0",
               GOTELEMETRY="off", GOMAXPROCS="1", LC_ALL="C")
    assert run([go, "env", "GOVERSION", "GOOS", "GOARCH", "GOAMD64", "GOEXPERIMENT"], env, work, 0).stdout.splitlines() == [
        b"go1.26.3", b"linux", b"amd64", b"v1", b""]
    assert run([go, "version", "-m", compiler], env, work, 0).stdout.splitlines()[0].endswith(b": go1.26.3")
    cargo, rust_env = native_tools(work)
    rust = run([work / "tools" / "rustc", "-vV"], rust_env, work, 0).stdout
    assert b"release: 1.93.1\n" in rust and b"host: x86_64-unknown-linux-gnu\n" in rust
    summary = {"upstream": REV, "go_blobs": PINS, "compiler_sha256": args.compiler_sha,
               "rust": rust.decode(), "positive": {}, "negative": {}}
    cases = {"original": None, "held": CONTROL, "diagnostic": CONTROL + DIAG}
    for name, content in cases.items():
        case = work / name
        source, generated = case / "source", case / "generated"
        if content is None:
            checkout(args.upstream, source)
            pkg, expected = "./util/runes", ROOTS
        else:
            source.mkdir(parents=True)
            (source / "go.mod").write_text("module replay.invalid/rune-fixtures\ngo 1.26\n")
            (source / "source.go").write_text("package fixture\n")
            (source / "fixture_test.go").write_text(content)
            pkg, expected = ".", {"TestHeld"}
        q = run([go, "test", "-p=1", "-buildvcs=false", "-count=1", "-v", "-run",
                 "^TestDiagnostic$" if name == "diagnostic" else ".", pkg], env, source, int(name == "diagnostic"))
        if name != "diagnostic":
            assert {m.decode() for m in GO.findall(q.stdout)} == expected
        r = run([compiler, "translate", "--source", source, "--package", pkg, "--tests", "unit-examples",
                 "--postprocess", "none", "--out", generated], env, case, 0)
        if name == "original":
            inv = json.loads((generated / "go2rust-test-selection.json").read_bytes())
            selected = {n["name"] for n in inv["roots"] if n["selected"]}
            excluded = {n["name"] for n in inv["roots"] if n["kind"] == "benchmark" and not n["selected"]}
            assert selected == ROOTS and len(excluded) == 12 and len(inv["roots"]) == 16
            manifest = json.loads((generated / "go2rust-manifest.json").read_bytes())
            assert {n["go"] for n in manifest["files"]} == {"util/runes/runes.go", "util/runes/runes_test.go"}
            assert all((generated / n["rust"]).stat().st_size > 0 for n in manifest["files"])
        # The Rust tests cannot consult the Go source or invoke a Go tool.
        source.rename(case / "not-on-native-path")
        record_set = {"go": record(q), "emitter": record(r)}
        for mode in ("debug", "release"):
            command = [cargo, "test", "--lib", "--offline", "--locked", "--no-fail-fast"]
            if mode == "release":
                command.append("--release")
            if name == "diagnostic":
                command += ["--", "TestDiagnostic", "--nocapture"]
            p = run(command, rust_env, generated, None)
            if name != "diagnostic":
                assert p.returncode == 0, (p.stdout + p.stderr).decode("utf-8", "backslashreplace")
                assert {m.decode() for m in NATIVE.findall(p.stdout)} == expected
            else:
                assert p.returncode == 101, (p.stdout + p.stderr).decode("utf-8", "backslashreplace")
                def markers(result):
                    s = re.findall(rb"(?m)RUNE-DIAG\|[^\r\n]*", result.stdout + result.stderr)
                    assert len(s) == 1, s
                    return s[0]
                raw = markers(p)
                assert raw == markers(q), (raw, markers(q))
                record_set["diagnostic_sha256"] = sha(raw)
                (args.evidence / "quote-marker.bin").write_bytes(raw)
            record_set[mode] = record(p)
        summary["positive"][name] = record_set
        # Keep all generated source, not temporary executable objects.
        evidence = args.evidence / name
        evidence.mkdir()
        for path in sorted(generated.iterdir()):
            if path.name == "src":
                shutil.copytree(path, evidence / "src")
            elif path.is_file():
                shutil.copyfile(path, evidence / path.name)
        shutil.rmtree(generated / "target")
    for name, (old, new, expected) in NEGATIVES.items():
        assert CONTROL.count(old) == 1
        source = work / ("negative-" + name)
        source.mkdir()
        (source / "go.mod").write_text("module replay.invalid/rune-fixture-refusal\ngo 1.26\n")
        (source / "source.go").write_text("package fixture\n")
        (source / "fixture_test.go").write_text(CONTROL.replace(old, new))
        q = run([go, "test", "-c", "-p=1", "-buildvcs=false", "-vet=off", "-o", source / "go-test", "."], env, source, 0)
        (source / "go-test").unlink()
        out = source / "must-not-exist"
        r = run([compiler, "translate", "--source", source, "--package", ".", "--tests", "unit-examples",
                 "--postprocess", "none", "--out", out], env, source, 2)
        assert not out.exists()
        why = json.loads(r.stderr)
        assert (why["code"],why["path"])==("unsupported","fixture_test.go") and (why["line"],why["column"],why["detail"])==EXPECTED_REFUSALS[name] and expected in why["detail"], why
        summary["negative"][name] = {"go": record(q), "refusal": why}
    (args.evidence / "summary.json").write_text(json.dumps(summary, sort_keys=True, indent=2) + "\n")


cli = argparse.ArgumentParser()
cli.add_argument("compiler", type=Path)
cli.add_argument("compiler_sha")
cli.add_argument("upstream", type=Path)
cli.add_argument("evidence", type=Path)
a = cli.parse_args()
assert len(a.compiler_sha) == 64 and re.fullmatch("[a-f0-9]+", a.compiler_sha)
a.evidence.mkdir()
a.evidence = a.evidence.resolve()
with tempfile.TemporaryDirectory(prefix="rune-table-verify-") as d:
    evidence_run(a, Path(d))
