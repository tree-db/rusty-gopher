#!/usr/bin/env python3
"""Independent ordinary deferred testing Log/Logf payload receipt.

Consumes the actual existing authored replay's Go JSON events and Rust
debug/release original-test receipts. Does not execute any program.
Only the known testing framework root framing and actual filename/line
indentation are removed; the five original log payloads stay raw bytes.
"""
import argparse
import hashlib
import json
from pathlib import Path
import re
import stat

ROOT = "TestDeferredLogging"
PACKAGE = "example.com/testing_deferred_logging"
SOURCE = "deferred_test.go"
SOURCE_SHA256 = "66d0c3a8c976ab76f987f2baa205d96bb65142f36e5ec2d019f874caa2cdb1e3"
EXPECTED = [
    b"body 121212\n",
    b"formatted 2 \"before\"\n",
    b"formatted 1 \"before\"\n",
    b"plain 0 first\n",
    b"after\n",
]
LIMIT = 16 * 1024 * 1024


def require(ok, reason):
    if not ok:
        raise ValueError(reason)


def physical(path):
    require(path.is_absolute() and path.resolve(strict=True) == path
            and stat.S_ISREG(path.lstat().st_mode), "noncanonical physical proof input")
    require(path.stat().st_size <= LIMIT, "ordinary log proof input exceeds bound")
    raw = path.read_bytes()
    require(len(raw) == path.stat().st_size, "different physical proof input")
    return raw


def digest(raw):
    return hashlib.sha256(raw).hexdigest()


def unique(pairs):
    out = {}
    for key, value in pairs:
        require(key not in out, "duplicate actual proof object field")
        out[key] = value
    return out


def object_of(raw):
    out = json.loads(raw, object_pairs_hook=unique)
    require(isinstance(out, dict), "different actual proof object")
    return out


def hex_bytes(value):
    require(isinstance(value, str) and re.fullmatch(r"(?:[0-9a-f]{2})*", value),
            "noncanonical actual Rust log payload")
    return bytes.fromhex(value)


def native_logs(raw, line_count):
    root_events, package_events, output = [], [], []
    for line in raw.split(b"\n"):
        if not line:
            continue
        row = object_of(line)
        if row.get("Test") is None:
            if row.get("Action") in ("start", "pass", "fail", "skip"):
                require(row.get("Package") == PACKAGE, "different actual native package event")
                package_events.append(row["Action"])
            continue
        require(row.get("Test") == ROOT and row.get("Package") == PACKAGE,
                "unexpected actual original test identity")
        action = row.get("Action")
        if action == "output":
            data = row.get("Output")
            require(isinstance(data, str), "missing actual Go root output payload")
            output.append(data.encode("utf-8", "strict"))
        else:
            root_events.append(action)
    require(root_events == ["run", "pass"] and package_events == ["start", "pass"],
            "original native Test did not complete exactly")
    # test2json may split output events; concatenate only this actual
    # root's payloads in chronological order before interpreting LF.
    joined = b"".join(output)
    require(joined.endswith(b"\n"), "native root output has incomplete final line")
    logs, locations, starts, terminals = [], [], 0, 0
    for line in joined.splitlines(keepends=True):
        if line == b"=== RUN   TestDeferredLogging\n":
            require(starts == 0 and terminals == 0 and not logs,
                    "unexpected actual native RUN framing")
            starts += 1
            continue
        if line == b"=== NAME  TestDeferredLogging\n":
            require(starts == 1 and terminals == 0, "unexpected actual native NAME framing")
            continue
        if re.fullmatch(rb"--- PASS: TestDeferredLogging \([0-9]+\.[0-9]+s\)\n", line):
            require(starts == 1 and terminals == 0 and len(logs) == len(EXPECTED),
                    "unexpected actual native PASS framing")
            terminals += 1
            continue
        require(starts == 1 and terminals == 0, "native log outside actual root output")
        match = re.fullmatch(rb"    deferred_test\.go:([1-9][0-9]*): ([^\r\n]*\n)", line)
        require(match is not None, "unexpected actual native root output framing")
        location = int(match[1])
        require(1 <= location <= line_count, "native log lacks actual original source location")
        logs.append(match[2])
        locations.append(location)
    require(starts == terminals == 1 and logs == EXPECTED
            and locations[0] == 31 and locations[-1] == 36,
            "original native deferred log payload/order differs")
    return logs, locations


def rust_logs(raw, symbol):
    doc = object_of(raw)
    require(doc.get("schema") == "go2rust-generic-tests/v1"
            and isinstance(doc.get("roots"), list) and len(doc["roots"]) == 1
            and doc.get("events") == [
                {"name_hex": ROOT.encode().hex(), "action": "run"},
                {"name_hex": ROOT.encode().hex(), "action": "pass"}],
            "different actual Rust root completion")
    row = doc["roots"][0]
    require(isinstance(row, dict) and row.get("symbol") == symbol
            and hex_bytes(row.get("declared_name_hex")) == ROOT.encode()
            and hex_bytes(row.get("package_hex")) == PACKAGE.encode()
            and hex_bytes(row.get("source_hex")) == SOURCE.encode(),
            "different actual original Rust root identity")
    report = row.get("report")
    require(isinstance(report, dict) and hex_bytes(report.get("name_hex")) == ROOT.encode()
            and report.get("finished") is True and report.get("failed") is False
            and report.get("skipped") is False and report.get("children") == []
            and isinstance(report.get("logs"), list), "different completed original Rust log report")
    result = []
    for log in report["logs"]:
        require(isinstance(log, dict) and set(log) == {"symbol", "file", "offset", "text_hex"}
                and all(type(log[k]) is int and log[k] >= 0 for k in ("symbol", "file", "offset")),
                "different actual Rust original log record")
        result.append(hex_bytes(log["text_hex"]))
    require(result == EXPECTED, "original Rust deferred log payload/order differs")
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--proof", required=True, type=Path)
    parser.add_argument("--source", required=True, type=Path)
    args = parser.parse_args()
    proof, source = args.proof.resolve(strict=True), args.source.resolve(strict=True)
    require(proof.is_dir() and source.is_dir(), "missing actual ordinary replay or source root")
    source_raw = physical(source / SOURCE)
    require(digest(source_raw) == SOURCE_SHA256, "different exact original deferred log source")
    summary = object_of(physical(proof / "RESULT.json"))
    require(summary.get("status") == "PASS" and summary.get("native") == 0
            and summary.get("debug") == 0 and summary.get("release") == 0
            and summary.get("original_test_roots") == 1
            and summary.get("native_test_package") == PACKAGE
            and summary.get("original_test_runs") == [ROOT]
            and summary.get("original_test_events") == [[ROOT, "pass"]],
            "missing actual successful ordinary differential")
    root_doc = object_of(physical(proof / "generated" / "go2rust-original-test-roots.json"))
    roots = root_doc.get("roots")
    require(isinstance(roots, list) and len(roots) == 1
            and isinstance(roots[0], dict) and roots[0].get("name") == ROOT
            and roots[0].get("package") == PACKAGE and roots[0].get("go") == SOURCE
            and type(roots[0].get("symbol")) is int and roots[0]["symbol"] > 0,
            "missing actual checked original test root")
    manifests = object_of(physical(proof / "generated" / "go2rust-manifest.json")).get("files")
    require(isinstance(manifests, list), "missing actual physical source receipt")
    matches = [row for row in manifests if isinstance(row, dict) and row.get("go") == SOURCE]
    require(len(matches) == 1 and matches[0].get("role") == "test"
            and matches[0].get("package") == PACKAGE and matches[0].get("sha256") == SOURCE_SHA256,
            "different actual typed source counterpart")
    native_raw = physical(proof / "native-test.stdout")
    require(summary.get("stdout_sha256") == digest(native_raw),
            "different actual native stdout from successful ordinary differential")
    native, locations = native_logs(native_raw, len(source_raw.splitlines()))
    digests = {"native_test_stdout_sha256": digest(native_raw)}
    for mode in ("debug", "release"):
        raw = physical(proof / (mode + "-original-tests.json"))
        require(rust_logs(raw, roots[0]["symbol"]) == native,
                mode + ": actual original deferred log payload differs from Go")
        digests[mode + "_original_tests_sha256"] = digest(raw)
    receipt = {
        "schema": "go2rust-deferred-testing-log-positive/v1",
        "package": PACKAGE, "root": ROOT, "root_symbol": roots[0]["symbol"],
        "source": SOURCE, "source_sha256": SOURCE_SHA256,
        "actual_native_source_lines": locations, "logs_hex": [log.hex() for log in native],
        "actual_original_completion": "pass", "same_native_debug_release_log_payloads": True,
        **digests,
    }
    with (proof / "DEFERRED-LOG-POSITIVE-PROOF.json").open("x", encoding="utf-8") as file:
        json.dump(receipt, file, indent=2)
        file.write("\n")


if __name__ == "__main__":
    main()
