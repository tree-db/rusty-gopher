#!/usr/bin/env python3
"""Replay two untouched upstream files; all writes go to a fresh evidence directory."""
import argparse
import hashlib
import itertools
import json
import os
import random
import re
import shutil
import subprocess
from pathlib import Path

HERE = Path(__file__).resolve().parent
SOURCE = HERE.parents[2] / "upstream/jsonparser-v112-decimal"
PACKAGE = "github.com/buger/jsonparser"
ROOT = "TestBytesParseInt"
U64 = (1 << 64) - 1
I64 = (1 << 63) - 1


def require(truth, msg):
    if not truth:
        raise SystemExit(msg)


def sha(data):
    return hashlib.sha256(data).hexdigest()


def records():
    rows = {bytes([byte]) for byte in range(256)}
    for n in range(5):
        rows.update(map(bytes, itertools.product(b"01-+x9", repeat=n)))
    for center in (0, I64 // 10, I64, U64 // 10, U64, U64 * 10):
        for offset in range(-20, 21):
            digits = str(max(0, center + offset)).encode()
            for lead, tail in itertools.product((b"", b"-", b"000", b"-000"),
                                                (b"", b"x", b"0x", b"\x00")):
                rows.add(lead + digits + tail)
    rng = random.Random(557)
    for _ in range(1024):
        digits = bytes(rng.choice(b"0123456789") for _ in range(rng.randrange(1, 65)))
        rows.add(rng.choice((b"", b"-")) + digits + rng.choice((b"", b"", b"x")))
    return sorted(rows)


def reference(raw):
    # This models the *leaf*, not the JSON grammar. Use unlimited-precision
    # arithmetic on the longest initial decimal prefix rather than reproducing
    # the implementation's per-digit multiplication/addition overflow guards.
    neg = raw.startswith(b"-")
    unsigned = raw[1:] if neg else raw
    prefix = re.match(b"[0-9]*", unsigned)[0]
    value = int(prefix or b"0")
    if value > U64:
        return "0 false true"
    if not raw or prefix != unsigned:
        return "0 false false"
    n = -value if neg else value
    return f"{n} true false" if -(1 << 63) <= n <= I64 else "0 false true"


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--binary", type=Path, required=True)
    parser.add_argument("--out", type=Path, required=True)
    args = parser.parse_args()
    binary, work = args.binary.resolve(strict=True), args.out.resolve()
    work.mkdir(mode=0o700, exist_ok=False)
    empty = work / "empty-path"
    empty.mkdir()
    native = {"PATH": str(empty)}
    env = {**os.environ, "GOENV": "off", "GOTOOLCHAIN": "local", "GOPROXY": "off",
           "GOWORK": "off", "GOFLAGS": "", "GOEXPERIMENT": "", "GOMAXPROCS": "2",
           "GOAMD64": "v1", "CGO_ENABLED": "0", "CARGO_BUILD_JOBS": "1",
           "CARGO_INCREMENTAL": "0", "CARGO_TARGET_DIR": str(work / "target")}
    for k in ("GOOS", "GOARCH", "RUSTFLAGS", "RUSTC_WRAPPER", "GOCOMPILEDEBUG", "GODEBUG"):
        env.pop(k, None)

    def run(tag, cmd, *, cwd=work, e=env, stdin=None, expected_status=0):
        proc = subprocess.run([str(x) for x in cmd], cwd=cwd, env=e, input=stdin,
                              capture_output=True, timeout=240)
        (work / (tag + ".out")).write_bytes(proc.stdout)
        (work / (tag + ".err")).write_bytes(proc.stderr)
        require(proc.returncode == expected_status, f"{tag} returned {proc.returncode}; see {work}")
        return proc.stdout

    go_version = run("go-version", ["go", "version"]).decode().strip()
    rust_version = run("rust-version", ["rustc", "--version"]).decode().strip()
    require(go_version == "go version go1.26.3 linux/amd64", go_version)
    require(rust_version.split()[1] == "1.93.1", rust_version)
    hashes = {name: digest for digest, name in
              (line.split() for line in (SOURCE / "SHA256SUMS").read_text().splitlines())}
    require(set(hashes) == {"LICENSE", "bytes.go", "bytes_test.go", "go.mod"}, "source inventory")
    src = work / "original"
    src.mkdir()
    for name, digest in hashes.items():
        data = (SOURCE / name).read_bytes()
        require(sha(data) == digest, "source hash: " + name)
        (src / name).write_bytes(data)
    go_tests = run("go-original", ["go", "test", "-count=1", "-v", "."], cwd=src)
    require(re.findall(rb"^--- PASS: (\w+)", go_tests, re.M) == [ROOT.encode()], "wrong Go roots")

    crate = work / "generated"
    run("translate", [binary, "translate", "--source", src, "--package", ".", "--out", crate,
                      "--rust-layout", "legacy", "--tests", "unit-examples", "--postprocess", "none"])
    manifest = json.loads((crate / "go2rust-manifest.json").read_bytes())["files"]
    require(len(manifest) == 2 and {row["go"] for row in manifest} == {"bytes.go", "bytes_test.go"}
            and all(row["package"] == PACKAGE and row["sha256"] == hashes[row["go"]]
                    for row in manifest), "wrong mapped package or source")
    roots = json.loads((crate / "go2rust-test-selection.json").read_bytes())["roots"]
    require([(r["name"], r["kind"]) for r in roots if r["selected"]] == [(ROOT, "unit")],
            "wrong translated roots")
    require(not list(crate.rglob("*.go")), "unexpected Go in generated crate")

    inputs = records()
    tape = b"".join(raw.hex().encode() + b"\n" for raw in inputs)
    require(len(inputs) == 6325 and sha(tape) ==
            "56faf26c5b330467d3fafd12d2749eb31f2a43311434c554939291694ba3bd6a",
            "review the changed input corpus, then update its receipt")
    expected = "".join(reference(raw) + "\n" for raw in inputs).encode()
    (work / "inputs.hex").write_bytes(tape)
    (work / "expected.txt").write_bytes(expected)
    observer = work / "go-observer"
    shutil.copytree(src, observer)
    shutil.copyfile(HERE / "probe_test.go.in", observer / "observer_test.go")
    go_out = work / "go-observed.txt"
    run("go-observer", ["go", "test", "-count=1", "-run", "^TestProbe$", "."], cwd=observer,
        e={**env, "DECIMAL_TAPE": str(work / "inputs.hex"), "DECIMAL_OBSERVED": str(go_out)})
    require(go_out.read_bytes() == expected, "Go disagrees with independent reference")

    def cargo_bin(tag, directory, cargo_args, release):
        cmd = ["cargo", *cargo_args, "--locked", "--offline", "--message-format=json"]
        if release:
            cmd.append("--release")
        events = [json.loads(line) for line in run(tag, cmd, cwd=directory).splitlines()]
        bins = [event["executable"] for event in events
                if event.get("reason") == "compiler-artifact" and event.get("executable")]
        require(len(bins) == 1, f"{tag} expected exactly one binary")
        return Path(bins[0]).resolve(strict=True)

    def replay(tag, directory, release):
        tests = cargo_bin(tag + "-test-build", directory, ["test", "--no-run", "--lib"], release)
        output = run(tag + "-unit", [tests, "--test-threads=1"], e=native)
        require(b"::g_TestBytesParseInt ... ok" in output and
                b"1 passed; 0 failed; 0 ignored" in output, "wrong native unit result")
        probe = cargo_bin(tag + "-probe-build", directory, ["build", "--example", "probe"], release)
        return run(tag + "-native", [probe], e=native, stdin=tape)

    (crate / "examples").mkdir()
    shutil.copyfile(HERE / "probe.rs.in", crate / "examples/probe.rs")
    for release in (False, True):
        name = "release" if release else "debug"
        require(replay(name, crate, release) == expected, f"{name} disagrees with reference and Go")
    # Independent anti-vacuity sentinel for the translated original test.
    # In a separate copy change exactly one expected result, not parseInt.
    unit_mutant = work / "wrong-expected"
    shutil.copytree(crate, unit_mutant)
    unit_body = unit_mutant / "src/ported/bytes_test.rs"
    row = "g_in: crate::go_string::Str::new(&[49,]), g_out: (1i64)"
    data = unit_body.read_text()
    require(data.count(row) == 1, "expected exactly one upstream input=1 output=1 row")
    unit_body.write_text(data.replace(row, row.replace("(1i64)", "(2i64)")))
    env["CARGO_TARGET_DIR"] = str(work / "wrong-expected-target")
    for release in (False, True):
        tag = "wrong-expected-" + ("release" if release else "debug")
        tests = cargo_bin(tag + "-build", unit_mutant, ["test", "--no-run", "--lib"], release)
        stdout = run(tag, [tests, "--test-threads=1"], e=native, expected_status=101)
        log = stdout + (work / (tag + ".err")).read_bytes()
        require(b"::g_TestBytesParseInt ... FAILED" in log and
                b"0 passed; 1 failed; 0 ignored" in log and
                b"Test '1' did not return the expected value (obtained 1, expected 2)" in log,
                "wrong failure for original-unit expectation sentinel")

    mutant = work / "mutant"
    shutil.copytree(crate, mutant)
    body = mutant / "src/ported/bytes.rs"
    before = "g_n > (1844674407370955161u64)"
    data = body.read_text()
    require(data.count(before) == 1, "mutation site changed; review qualification")
    body.write_text(data.replace(before, before.replace(" > ", " >= ")))
    env["CARGO_TARGET_DIR"] = str(work / "mutant-target")
    changed = replay("mutant", mutant, True).splitlines()
    desired = expected.splitlines()
    require(len(changed) == len(inputs), "incomplete mutant output")
    witness = inputs.index(b"18446744073709551615x")
    require(changed[witness] == b"0 false true" and desired[witness] == b"0 false false",
            "mutation failed to distinguish overflow from malformed trailing byte")
    result = dict(go=go_version, rust=rust_version, source=hashes["bytes.go"],
                  original_test=hashes["bytes_test.go"], compiler_sha256=sha(binary.read_bytes()),
                  inputs=len(inputs), tape_sha256=sha(tape), result_sha256=sha(expected),
                  changed_by_mutant=sum(a != b for a, b in zip(changed, desired)),
                  original_unit=ROOT, original_expectation_mutation="failed in both profiles",
                  profiles=["debug", "release"], native_PATH_empty=True)
    (work / "result.json").write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(result))


if __name__ == "__main__":
    main()
