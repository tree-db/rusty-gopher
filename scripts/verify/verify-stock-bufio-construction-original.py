#!/usr/bin/env python3
"""Qualify a named suite of unchanged external stock bufio roots with one compiler."""

import argparse
from collections import Counter
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import subprocess
from types import SimpleNamespace

HERE = Path(__file__).resolve().parent
BASE = runpy.run_path(str(HERE / "verify-stock-io-original-read-at-least-unit.py"))
KEEP = runpy.run_path(str(HERE / "retain-stock-io-string-reader-seek.py"))
require, sha, rust_env = (BASE[k] for k in ("require", "sha", "rust_env"))
read_project, archive_project, exact_linked_test, write_json = (
    BASE[k] for k in ("read_project", "archive_project", "exact_linked_test", "write_json")
)
directory, names, exact_read, need = (KEEP[k] for k in ("directory", "names", "exact_read", "need"))
HEADER = BASE["HEADER"]
EXTERNAL = "bufio_test [bufio.test]"
INPUT = "bufio/bufio_test.go"
PARTITION = {
    "GoFiles": ["bufio.go", "scan.go"],
    "TestGoFiles": ["export_test.go"],
    "XTestGoFiles": ["bufio_test.go", "example_test.go", "net_test.go", "scan_test.go"],
}
FILES = {"bufio/" + name for name in PARTITION["XTestGoFiles"]}
GOROOT_VENDOR_EDGES = {"net:golang.org/x/net/dns/dnsmessage": "vendor/golang.org/x/net/dns/dnsmessage"}
NOTICES = {
    "LICENSE-Go-Website": ("LICENSE", 1453, "2a7cf70da6e498df9c11ab6a5eaa2ddd7af34da4",
        "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad"),
    "LICENSE-Go-x-net": ("src/vendor/golang.org/x/net/LICENSE", 1453, "2a7cf70da6e498df9c11ab6a5eaa2ddd7af34da4",
        "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad"),
    "PATENTS-Go-x-net": ("src/vendor/golang.org/x/net/PATENTS", 1303, "733099041f84fa1e58611ab2e11af51c1f26d1d2",
        "96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc"),
}
PINS = {
    "bufio/bufio_test.go": (52799, "742e195425690332dcf32487df3834e04a4a38ea",
        "f34c817d711870da85d379e0bb2cee8a214eb506731485f51aa9670a1630fd52"),
    "bufio/bufio.go": (22499, "141a9a1a2a2305f070ec7ecf38ca16152ee2aeb9",
        "0393162eb1732d74ec5efe88760df58186f6847c525e577b297e8649c679580b"),
    "bufio/example_test.go": (5623, "7d4f0c1c28dce2d27f7d74b974e5f4746818d716",
        "6be5652e8a8b3e5de234a078f82aec40a6d992249b143331f071396995dfa163"),
    "bufio/export_test.go": (597, "1667f01a841e07cba04c62e8cf7da7ab3593ca2b",
        "a04b314337223f5319724347ebb2c499dbe099a79f2eba56b12f7df180173a05"),
    "bufio/net_test.go": (1917, "d3b47e4cb99a39264b3f26ecd5ac1cdd3bc7b188",
        "7afb1901253befb32d42de77f107799ed57658a53e15c2f4bee8a026368bffaf"),
    "bufio/scan_test.go": (14597, "6b64f7ba9c5d896356a4a3a7e2646de30e6837e0",
        "1999905bcc900211a79ecdcfc401eecc4135a37a015b8d73a87c68834307b639"),
    "bufio/scan.go": (14585, "1a0a3907c9eb8584ebbafa5bbd9dc34511080691",
        "67ad04ac41a859798cb26e112d52ac15ec2fb11b4948293e20c0f7983d029c0b"),
    "bytes/buffer.go": (16922, "6cb4d6a8f66ebf556eb4543f495ec8d537889fd9",
        "4457385c174f963728d57902c5b474dacf5c2b7226f103045371a2b4cde7f119"),
    "errors/errors.go": (3091, "8b926cfe148c448696750baa12b4ce175d4dc033",
        "865b9cce008bf68d4d2cc4146455a9c5692756bbe57be29ee1ef0de345dafe1e"),
    "net/dnsclient_unix.go": (25265, "40f76062944f465fc05e7c2d690477565a261e5c",
        "97e1643224272588e5161f0572d3a36d80c4a636c1f6226ce7bc5b610144b630"),
    "strings/reader.go": (3940, "f12c9b18b36d43bbae252e260d9893ffd9fe01aa",
        "cceec92b1c65a8b3b2b5fc2991ea0a54b1bf6c5fb75981de5fa91c7b2dadbb6d"),
    "vendor/golang.org/x/net/dns/dnsmessage/message.go": (71689, "7a978b47f666cf6105932d99361eb8d26cb54058",
        "e1cc3e8ed316b1b3e0153f5f3b6ee5ed2e0045d9ab3abf7eba7e00daadb773e6"),
    "vendor/golang.org/x/net/dns/dnsmessage/svcb.go": (9369, "4840516a7f88e5c6a344715e4bafd1d254f19a19",
        "b413325ec6bc9a8c95333e6da55be7f0f27473e3e6b1f5d317b8d0f0bd21a7b3"),
}
CASES = {
    "TestNewReaderSizeIdempotent": ("BufferedReader", 0, 3, 0, 2),
    "TestNewWriterSizeIdempotent": ("BufferedWriter", 0, 3, 0, 2),
    "TestReaderSize": ("BufferedReader", 1, 1, 2, 0),
    "TestWriterSize": ("BufferedWriter", 1, 1, 2, 0),
}
LIVE = {
    # Sized constructors, live ReadSlice, live Peek, live Read, inlined original Reader, diagnostics.
    "TestBufferFull": (1, 2, 0, 0, 0, 2),
    "TestPeek": (2, 0, 11, 5, 1, 16),
}
READLINE = {
    # Default, sized, reports, fixture rows, dynamic observations from the original literal table.
    "TestReadEmptyBuffer": (0, 1, 1, 0, 0),
    "TestReadLineNonNilLineOrError": (1, 0, 1, 0, 0),
    "TestReadLineNewlines": (0, 1, 3, 2, 9),
}
AFTER_ALL = {"TestLinesAfterRead": (0, 1, 2, 0, 0)}
SUITES = {"construction": tuple(CASES), "live-buffer": tuple(LIVE), "read-line": tuple(READLINE),
          "read-line-after-all": tuple(AFTER_ALL)}
LINE_PINS = {
    "bytes/bytes.go": (36356, "87183c01955829a05b0bcde67757af945244ff1f",
                      "2228844174e0f9b5e751bade463cb9ad5f0cd8ef209f5cabcb3cc18d8844438c"),
    "bytes/reader.go": (3977, "d4c3066e0620d058c5648b72bf8322cb6b169594",
                       "5b42a3100971836c10b1e0d3699b46cffd41c8be23d09e1642ee42ff795dc6ab"),
    "io/io.go": (23003, "5b039e985789b77ddfdbbd75e9962b1c29293b86",
                 "3945d328a9072e4f5970b7d4bc0eb834eec29fd22889a1ed9f3fb76ad41c3274"),
}
SCOPES = {
    "construction": "four unchanged stock bufio construction or Size tests; no other original runtime or full package claim",
    "live-buffer": "two unchanged stock bufio live byte-buffer tests; no Unread, other original runtime or full package claim",
    "read-line": "three unchanged stock bufio ReadLine tests including the original CRLF table; no Unread or full package claim",
    "read-line-after-all": "one unchanged stock bufio TestLinesAfterRead; same ReadAll cursor then ReadLine, no full package claim",
}
ALL_ROOTS = set(CASES) | set(LIVE) | set(READLINE) | set(AFTER_ALL)
INITIALIZERS = sorted("""
readMakers bufreaders bufsizes segmentList errorWriterTests testOutput testInput
testInputrn readLineNewlinesTests errorWriterToTests errorReaderFromTests errFake
scanTests wordScanTests testError
""".split())
PROFILES = ("debug", "release")
SUFFIX = ("stdout", "stderr", "exit-status")
DRIVER = {f"verifier.{s}" for s in SUFFIX}
HEAP_MODE = "go1.26.3-linux-amd64-v1-heap"
HEAP_FLAG = "-gcflags=all=-d=variablemakethreshold=0"
HEAP_PINS = {
    "runtime/slice.go": (18967, "2a44297754288815bdee82cf3db6f533937f403a",
        "90e3cf05f3c055780fe5b8b9b1cdda27dbc5a4956c49c152fd8935b0c96375e0"),
    "runtime/msize.go": (1383, "09da7459b24745d02bb52cb6f0a1e41d415f3d24",
        "0164d15295726608812842b429e241f553a314985a7c6aa48cb1ad24346a52dd"),
    "runtime/malloc.go": (90694, "6a4ee5bd42007cfcf377901be3dc69d61b27c611",
        "67e74184452cc6cb5bedee04fbbd6f395822e1cffbb4f91ad4a484796d7f021f"),
    "internal/runtime/gc/sizeclasses.go": (9532, "befba425cc3bd52048b7997f78f4e5292c77add7",
        "7626b00bbb416c25c5279b29aa73a072d74ace3444e58b178a6ff855a2deec2c"),
    "internal/runtime/gc/malloc.go": (2397, "7c36a6bfbe942aaac1bbcba19223f330ce78fa79",
        "889e4ee48345fd246b261a9352a0f8b9deb2c595ab59629c0ca70f7eaf06462c"),
    "cmd/compile/internal/ssagen/ssa.go": (269878, "3da43e715e7df6116c3b0df898b6283b8f2bdefa",
        "d83c6e8be402c91de44bd628edf3246478d4dc67ac08a11593c034e39355adbe"),
    "cmd/compile/internal/base/flag.go": (22262, "4a2b7c5434f210dcae99603c606c58fb8dce0c21",
        "796554ec94a3b6eae434ba0cacb4b5cf74c15b6323c593e71e4c818b44015c73"),
}

def suite_pins(suite):
    return PINS | LINE_PINS | (HEAP_PINS if suite == "read-line-after-all" else {})


def named_sources(pins):
    return {name.replace("/", "_") + ".source": name for name in pins}


TOP_STAGES = ("go-compile", "go-census")
LIVE_REPORTS = ("rust-sysroot", "go-version", "rustc-version", "cargo-version", "goroot")
LIVE_MARKER = b"private-replay-child-sessions-reaped-v1\n"
CAPS = {
    **dict.fromkeys(LIVE_REPORTS, 4 * 1024),
    "go-compile": 128 * 1024, "go-census": 8 * 1024,
    "go-direct": 16 * 1024, "translate": 64 * 1024,
    **{f"{p}-{op}": cap * 1024 for p in PROFILES for op, cap in
       (("compile", 256), ("listing", 4), ("direct", 16))},
}
CASE_STAGES = ("go-direct", "translate", *(f"{pr}-{op}" for pr in PROFILES for op in ("compile", "listing", "direct")))
CASE_FILES = {f"{label}.{s}" for label in CASE_STAGES for s in SUFFIX} | {
    "generated.json", "physical.json", "result.json",
    "debug.rustc-dep-info", "release.rustc-dep-info",
}


def git_blob(value):
    return hashlib.sha1(f"blob {len(value)}\0".encode("ascii") + value).hexdigest()


def frozen_originals(goroot, pins):
    source = goroot / "src"
    require(source.resolve(strict=True) == source, "compiler source root is not physical")
    values = {}
    for file, (size, blob, digest) in pins.items():
        path = source / file
        require(path.parent.resolve(strict=True) == path.parent, f"nonphysical source parent: {file}")
        with directory(path.parent) as fd:
            raw = exact_read(fd, path.name)
        require((len(raw), git_blob(raw), sha(raw)) == (size, blob, digest),
                f"wrong canonical Go 1.26.3 bytes: {file}")
        values[file] = raw
    notices = {}
    for name, (file, size, blob, digest) in NOTICES.items():
        path = goroot / file
        require(path.parent.resolve(strict=True) == path.parent, f"nonphysical notice parent: {file}")
        with directory(path.parent) as fd:
            body = exact_read(fd, path.name)
        require((len(body), git_blob(body), sha(body)) == (size, blob, digest), "wrong exact Go provider notice")
        notices[name] = body
    return source, values, notices


def census(originals):
    """Independent physical function names/lines in these exact pinned files."""
    found = set()
    for file in sorted(FILES):
        for item in re.finditer(rb"(?m)^func ((?:Test|Benchmark|Example)[A-Za-z0-9_]+)\(([^)]*)\) \{",
                                originals[file]):
            name, param = (item.group(j).decode("ascii") for j in (1, 2))
            if name.startswith("Example"):
                body = originals[file][item.end():].split(b"\n}", 1)[0]
                if not re.search(rb"(?mi)^\t// (?:unordered )?output:", body):
                    require(name == "ExampleScanner_lines", "unexpected documentation-only Go example")
                    continue
                require(not param, "example takes a parameter")
                kind = "example"
            elif name.startswith("Benchmark"):
                require(param.endswith(" *testing.B"), "unknown original benchmark authority")
                kind = "benchmark"
            else:
                require(param.endswith(" *testing.T"), "unknown original test authority")
                kind = "unit"
            found.add((kind, name, file, originals[file].count(b"\n", 0, item.start()) + 1))
    require(Counter(row[0] for row in found) == {"unit": 80, "example": 8, "benchmark": 11}
            and len({row[1] for row in found}) == len(found)
            and {(row[1], row[2]) for row in found if row[1] in ALL_ROOTS} == {(r, INPUT) for r in ALL_ROOTS},
            "external Bufio source census does not match the active pinned partition")
    return found


def assert_go_list(listing, roots):
    actual = listing.decode("ascii").splitlines()
    require(len(actual) == len(roots) and set(actual) == {r[1] for r in roots},
            "native test launcher names differ from physical source census")


def assert_go_unit(out, err, root):
    target = root.encode("ascii")
    require(not err and re.findall(rb"(?m)^=== RUN   (\S+)$", out) == [target]
            and re.findall(rb"(?m)^--- PASS: (\S+) \(", out) == [target],
            "only the exact unchanged native Go unit must run and pass")


def assert_rust(out, err, listing, name):
    n = name.encode("ascii")
    require(not err and listing.splitlines() == [n + b": test"]
            and re.findall(rb"(?m)^test (\S+) \.\.\. ok$", out) == [n]
            and b"1 passed; 0 failed" in out, "the sole physical Go-free Rust root did not pass")


def diagnostic_literal_prefix(raw):
    # The formatter emits ordinary text as real byte pushes. A raw
    # Rust string/token search cannot attest this diagnostic.
    return b"".join(f"_g_error_line.push({byte}); ".encode("ascii") for byte in raw)


def check_read_slice_diagnostics(data):
    lines = data.splitlines()
    prefixes = [diagnostic_literal_prefix(raw) for raw in
                (b"first ReadSlice(,) = ", b"second ReadSlice(,) = ")]
    indexes = []
    for prefix in prefixes:
        found = [i for i, line in enumerate(lines) if prefix in line]
        require(len(found) == 1 and found[0] > 0, "missing faithful ReadSlice diagnostic prefix")
        indexes.append(found[0])
        line = lines[found[0]]
        require(all(part in line for part in (
            b"let _g_format_arg_2 = (g_line).clone();",
            b"let _g_format_arg_3 = (g_err).clone();",
            b"crate::go_string::go_quote(&crate::go_string::Str::new(&(_g_format_arg_2).to_vec()))",
            b"match &_g_format_arg_3 { Some(e)=>_g_error_line.extend_from_slice(e.bytes())",
            b"_g_failed = true;",
        )), "the ReadSlice report no longer formats its actual byte window and error")
    first, second = indexes
    require(first < second and data.count(b".read_slice((33u8))") == 2
            and data.count(b"crate::go_native_bufio::buffer_full()") == 1
            and b"crate::go_native_bufio::buffer_full()" in lines[first - 1]
            and b"std::rc::Rc::ptr_eq(l,r)" in lines[first - 1]
            and b"((g_err).clone()).is_some()" in lines[second - 1],
            "both original ReadSlice status/diagnostic branches must remain")



def original_live_observations(source, root):
    name = root.encode("ascii")
    block = re.search(rb"(?ms)^func " + name + rb"\(t \*testing.T\) \{\n(.*?)^\}\n", source)
    require(block is not None, "missing pinned original live Bufio root")
    body = block.group(1)
    if root == "TestBufferFull":
        rows = re.findall(
            rb"(?m)^\tline, err :?= buf\.(ReadSlice)\('(!)'\)\n"
            rb"\tif string\((line)\) != \"([^\"\\\n]*)\" \|\| err != (\w+) \{\n"
            rb"\t\tt\.(Errorf)\(", body)
        require(len(rows) == 2, "missing original live ReadSlice byte comparisons")
    else:
        rows = re.findall(
            rb"(?m)^\tif [s_n], err := buf\.(Read|Peek)\((-?\d+|p\[0:\d*\])\); "
            rb"(?:string\((s|p\[0:(?:\d+|n)?\])\) != \"([^\"\\\n]*)\" \|\| )?"
            rb"err != (nil|ErrNegativeCount|ErrBufferFull|io\.EOF) \{\n"
            rb"\t\tt\.(Fatalf|Errorf)\(", body)
        require(len(rows) == 16 and sum(bool(view) for _, _, view, _, _, _ in rows) == 14,
                "missing original Peek/Read returned-byte or status-only comparison")
    return rows


def live_window(bound):
    start = b'{let _g_view_host = &((g_p).clone()); let _g_view_bound0 = (0i64); '
    check = b'Some(usize::try_from(_g_view_bound0).expect("slice bound out of range"))'
    if not bound:
        return start + b'_g_view_host.view(' + check + b', None, None)}'
    value = b'g_n' if bound == b'n' else b'(' + bound + b'i64)'
    start += b'let _g_view_bound1 = ' + value + b'; '
    end = b'Some(usize::try_from(_g_view_bound1).expect("slice bound out of range"))'
    return start + b'_g_view_host.view(' + check + b', ' + end + b', None)}'


def live_error_guard(want):
    if want == b'nil':
        return b'((g_err).clone()).is_some()'
    singleton = {
        b'ErrBufferFull': b'crate::go_native_bufio::buffer_full()',
        b'ErrNegativeCount': b'crate::go_native_bufio::stock_negative_count()',
        b'io.EOF': b'crate::go_io::eof()',
    }
    require(want in singleton, "unknown original live Bufio error identity")
    return (b'!{ let _g_err_l = (g_err).clone(); let _g_err_r = ' + singleton[want] +
            b'; match (&_g_err_l,&_g_err_r) { (None,None)=>true, '
            b'(Some(l),Some(r))=>std::rc::Rc::ptr_eq(l,r), _=>false } }')


def check_live_observations(data, source, root):
    rows = original_live_observations(source, root)
    lines = data.splitlines()
    calls = [i for i, text in enumerate(lines) if b'let (_gr0, _gr1)' in text
             and any(op in text for op in (b'.read_slice(', b'.stock_peek_no_unread(', b'.read('))]
    require(len(calls) == len(rows), "live Bufio call to original comparison count mismatch")
    for i, (operation, argument, observed, expected, error, report) in enumerate(rows):
        at = calls[i]
        after = calls[i + 1] if i + 1 < len(calls) else len(lines)
        if operation == b'ReadSlice':
            call = b'((g_buf).clone()).read_slice((' + str(argument[0]).encode("ascii") + b'u8))'
        elif operation == b'Peek':
            call = b'(g_buf).stock_peek_no_unread((' + argument + b'i64))'
        else:
            require(re.fullmatch(rb'p\[0:\d*\]', argument) is not None, "unknown original Read destination")
            call = b'((g_buf).clone()).read(' + live_window(argument[4:-1]) + b')'
        require(lines[at].strip() == b'let (_gr0, _gr1) = ' + call + b';',
                "emitted live Bufio call lost its original receiver/request window")
        condition = live_error_guard(error)
        if observed:
            if observed in (b's', b'line'):
                view = b'((g_' + observed + b').clone())'
            else:
                require(re.fullmatch(rb'p\[0:(?:\d+|n)?\]', observed) is not None,
                        "unknown live read returned byte view")
                view = b'(' + live_window(observed[4:-1]) + b')'
            literal = b''.join(str(k).encode("ascii") + b',' for k in expected)
            condition = (b'((' + view + b'.with_values(crate::go_string::Str::new) != '
                         b'crate::go_string::Str::new(&[' + literal + b'])) || ' + condition + b')')
        guards = [j for j in range(at + 1, after) if lines[j].lstrip().startswith(b'if ')]
        require(len(guards) == 1 and lines[guards[0]].strip() == b'if ' + condition + b' {',
                "a live Bufio failure branch lost its original actual byte view, expected bytes, or status")
        before_guard = [line.strip() for line in lines[at + 1:guards[0]]]
        err_slots = (b'let mut g_err: Option<std::rc::Rc<crate::go_string::Str>> = _gr1;', b'g_err = _gr1;')
        require(sum(before_guard.count(slot) for slot in err_slots) == 1,
                "Bufio guard must observe the actual returned error slot")
        if observed in (b's', b'line'):
            field = b'g_' + observed
            slots = (b'let mut ' + field + b': crate::go_slice::Slice<u8> = _gr0;', field + b' = _gr0;')
            require(sum(before_guard.count(slot) for slot in slots) == 1,
                    "Bufio guard must observe the actual returned byte slot")
        if observed == b'p[0:n]':
            require(before_guard.count(b'let mut g_n: i64 = _gr0;') == 1,
                    "Bufio guard must use the actual returned read count")
        report_body = b'\n'.join(lines[guards[0] + 1:after])
        require(report_body.count(b'_g_failed = true;') == 1 and
                ((b'"Go test Fatalf"' in report_body) == (report == b'Fatalf')),
                "the returned-byte/status guard no longer reaches the selected original diagnostic")


def check_after_all_reader_source(lines, start, source, root):
    # Derive the exact expected constructor operands from the pinned original
    # source, not an independent substitute payload or replacement test.
    block = re.search(rb"(?ms)^func " + root.encode("ascii") +
                      rb"\(t \*testing.T\) \{\n(.*?)^\}\n", source)
    require(block is not None, "missing original ReadAll/ReadLine source")
    match = re.match(rb'\t(l) := NewReaderSize\(bytes\.NewReader\(\[\]byte\("([^"\\\n]+)"\)\), (\w+)\)\n',
                     block.group(1))
    require(match is not None, "missing original nonempty sized byte-reader constructor")
    local, payload, constant = match.groups()
    sizes = re.findall(rb"(?m)^const " + re.escape(constant) + rb" = ([0-9]+)$", source)
    require(len(sizes) == 1 and int(sizes[0]) > 0, "missing original concrete buffer size")
    literal = b"".join(str(byte).encode("ascii") + b"," for byte in payload)
    prefix = (b"let mut g_" + local + b": crate::go_io::BufferedReader = "
              b"crate::go_io::BufferedReader::new_size((crate::go_io::new_bytes_reader("
              b"crate::go_slice::Slice::literal((crate::go_string::Str::new(&[")
    suffix = b"])).bytes().to_vec()))).as_reader(), (" + sizes[0] + b"i64));"
    expected = prefix + literal + suffix
    def matches(candidate):
        return (start >= 4 and candidate[start-4:start] == [
            b"fn g_" + root.encode("ascii") + b"() {", b"let mut _g_failed = false;",
            b"(|| {", expected,
        ] and candidate.count(expected) == 1)
    require(matches(lines), "original bytes and size must reach the exact reader being drained")
    # Negative control stays entirely inside the verifier: never edit,
    # compile or run the frozen Rust, or modify the original Go test.
    detached = lines.copy()
    detached[start-1] = prefix + suffix
    require(detached[start-1] != lines[start-1] and not matches(detached),
            "reader-source verifier must reject an empty replacement payload")


def active_chain(frozen, root, roots, source, heap_inputs=None):
    plan = json.loads(frozen[("go2rust-stock-external-bufio.json",)])
    selected = plan["roots"]
    read_lines = fixture_rows = fixture_observations = 0
    read_all_before = int(root in AFTER_ALL)
    heap_receipt = ("go2rust-append-profile.json",)
    require((heap_receipt in frozen) == bool(read_all_before), "unexpected append profile in original Bufio scope")
    if read_all_before:
        require(json.loads(frozen[heap_receipt]) == {"profile": HEAP_MODE, "oracle_go_flag": HEAP_FLAG,
                "go_source_sha256": {path: pin[2] for path, pin in HEAP_PINS.items()}} and
                heap_inputs is not None and all(sha(heap_inputs[path]) == pin[2] for path, pin in HEAP_PINS.items()),
                "ReadAll must retain the exact native oracle heap profile and source authority")
    if root in CASES:
        native, default_count, sized_count, sizes, identities = CASES[root]
        read_slices = peeks = reads = readers = 0
        diagnostics = 2
    elif root in LIVE:
        native, default_count, sizes, identities = "BufferedReader", 0, 0, 0
        sized_count, read_slices, peeks, reads, readers, diagnostics = LIVE[root]
    else:
        native, sizes, identities = "BufferedReader", 0, 0
        read_slices = peeks = reads = readers = 0
        read_lines = 1
        default_count, sized_count, diagnostics, fixture_rows, fixture_observations = (READLINE | AFTER_ALL)[root]
    expected_inactive = [key for key in INITIALIZERS if not fixture_rows or key != "readLineNewlinesTests"]
    require(plan["schema"] == "go2rust-stock-external-bufio/v1"
            and [(r["kind"], r["name"], r["go"]) for r in selected if r["selected"]] == [("unit", root, INPUT)]
            and len(selected) == len(roots) and
            {(r["kind"], r["name"], r["go"], r["line"]) for r in selected} == roots
            and all(r["package"] == EXTERNAL and (r["selected"] or r["reason"]) for r in selected)
            and plan["stock_goroot_vendor_edges"] == GOROOT_VENDOR_EDGES
            and plan["native_buffer_constructors"] == default_count + sized_count
            and plan["native_live_sizes"] == sizes and plan["native_identity_comparisons"] == identities
            and plan.get("native_live_read_slice_sites", 0) == read_slices
            and plan.get("native_live_peek_sites", 0) == peeks
            and plan.get("native_live_peek_read_sites", 0) == reads
            and plan.get("inline_original_data_plus_eof_readers", 0) == readers
            and plan.get("native_live_read_line_sites", 0) == read_lines
            and plan.get("native_read_all_before_line_sites", 0) == read_all_before
            and plan.get("native_read_line_fixture_rows", 0) == fixture_rows
            and plan.get("native_read_line_fixture_observations", 0) == fixture_observations
            and sorted(plan["omitted_private_inert_initializers"]) == expected_inactive
            and re.fullmatch(r"[a-f0-9]{64}", plan["ordinary_stock_dependency_sources_sha256"]),
            "original typed archive census or native adapter sites differ")
    manifest = json.loads(frozen[("go2rust-manifest.json",)])
    mapped = {r["go"]: r for r in manifest["files"]}
    require(manifest["schema"] == "go2rust-manifest/v1" and set(mapped) == FILES and len(manifest["files"]) == len(FILES)
            and manifest.get("test_only_packages") == [EXTERNAL], "unexpected original source mapping")
    package = "p_" + sha(EXTERNAL.encode("ascii"))[:16]
    entry, group = Path("src/lib.rs"), Path("src/groups", package, "mod.rs")
    lines = frozen[entry.parts].splitlines()
    require(("src", "main.rs") not in frozen and frozen[("Cargo.toml",)] ==
            b'[package]\nname = "go2rust-output"\nversion = "0.0.0"\nedition = "2021"\npublish = false\n'
            and lines.count(f'#[cfg(test)] #[path="groups/{package}/mod.rs"] pub mod {package};'.encode("ascii")) == 1
            and sum(b'#[path="groups/' in l for l in lines) == 1
            and lines.count(b"pub mod go_io;") == lines.count(b"pub mod go_native_bufio;") == 1,
            "wrong physical library test entry")
    aliases, chain, mods = {}, [entry, group], []
    actual_leaf_id = None
    for file in sorted(FILES):
        leaf = Path("src/ported", file.removesuffix(".go") + ".rs")
        leaf_id = "f_" + sha(file.encode("ascii"))[:16]
        row = mapped[file]
        require(row["package"] == EXTERNAL and row["role"] == "test"
                and row["rust"] == leaf.as_posix() and row["sha256"] == PINS[file][2],
                f"wrong physical counterpart: {file}")
        rel = leaf.relative_to("src").as_posix()
        mods.append(f'#[cfg(test)] #[path="../../{rel}"] mod {leaf_id};'.encode("ascii"))
        aliases[f"{group.parent.as_posix()}/../../{rel}"] = leaf.parts
        chain.append(leaf)
        data = frozen[leaf.parts]
        if file != INPUT:
            require(data == HEADER, "unselected external Bufio counterpart is not inert")
            continue
        qualified = f"{package}::{leaf_id}::g_{root}"
        actual_leaf_id = leaf_id
        token = f"crate::go_io::{native}::".encode("ascii")
        prefix = HEADER
        if root in LIVE or root in ("TestReadEmptyBuffer", "TestReadLineNewlines") or root in AFTER_ALL:
            # The original live methods can observe this exact declared size.
            # Do not mistake the active test's real constant for an extra test.
            declaration = re.match(rb"pub const g_minReadBufferSize: i64 = \(?16i64\)?;\n", data[len(HEADER):])
            require(declaration is not None, "missing exact original minimum reader size constant")
            prefix += declaration.group()
            mods.append(f'#[cfg(test)] pub use {leaf_id}::{{g_minReadBufferSize}};'.encode("ascii"))
        root_decl = f"#[test]\nfn g_{root}() {{\n".encode("ascii")
        if fixture_rows:
            # An original initialized private table is retained before
            # the selected root, in addition to the already-proved const.
            require(data.startswith(prefix) and data.count(root_decl) == 1
                    and data.index(root_decl) > data.index(b"_g_stock_bufio_lines_g_readLineNewlinesTests"),
                    "the physical original table and library test root must remain")
            require(data.count(b"::StockReadLineCase {g_input:") == fixture_rows
                    and data.count(b"::StockReadLineWant {g_line:") == fixture_observations
                    and data.count(b"fn g_testReadLineNewlines(") == 1
                    and data.count(b"g_testReadLineNewlines(") == 2
                    and data.count(b"crate::go_std::equal_bytes(") == 1,
                    "actual readonly rows, same TLS window, private helper, or byte comparison lost")
        else:
            require(data.startswith(prefix + root_decl), "wrong physical original Bufio test declaration")
        require(data.startswith(HEADER)
                and data.count(b"#[test]") == 1 and data.count(token + b"new(") == default_count
                and data.count(token + b"new_size(") == sized_count
                and data.count(b".size()") == sizes and data.count(b".same_handle(") == identities
                and data.count(b".read_slice(") == read_slices and data.count(b".stock_peek_no_unread(") == peeks
                and data.count(b".read(") == reads and data.count(b"::stock_data_and_eof_reader(") == readers
                and data.count(b".stock_read_line_no_unread(") == read_lines
                and data.count(b"crate::go_io::read_all(") == read_all_before
                and (data.count(b"_g_failed = true;") == diagnostics or
                     fixture_rows and data.count(b"std::io::stderr().lock().write_all(&_g_error_line)") == diagnostics),
                "real selected method construction or original live predicates lost")
        if read_slices or peeks:
            check_live_observations(data, source, root)
        if read_slices:
            check_read_slice_diagnostics(data)
        if peeks:
            require(data.count(b"crate::go_native_bufio::stock_negative_count()") == 1
                    and data.count(b"crate::go_native_bufio::buffer_full()") == 1
                    and data.count(b"crate::go_io::eof()") == 2
                    and data.count(b'"Go test Fatalf"') == 14,
                    "original Peek short-read and diagnostics must remain")
        if identities:
            require(data.count(b".as_reader(" if native == "BufferedReader" else b".as_writer(") >= 2,
                    "idempotence root no longer rewraps the existing native handle")
        if read_lines and not fixture_rows:
            text = b"expected EOF from ReadLine, got '" if root == "TestReadEmptyBuffer" or root in AFTER_ALL else b"on line "
            require(data.count(diagnostic_literal_prefix(text)) == 1, "original ReadLine report lost")
        if read_all_before:
            before = data.index(b"crate::go_io::read_all(")
            after = data.index(b".stock_read_line_no_unread(")
            require(0 < before < after and
                    data.count(b"crate::go_io::new_bytes_reader(") == 1 and
                    data.index(b"crate::go_io::new_bytes_reader(") < before and
                    b"g_l" in data[before:data.index(b"\n", before)] and
                    b"g_l" in data[data.rfind(b"\n", before, after):after] and
                    b".as_reader()" in data[before:data.index(b"\n", before)],
                    "ReadAll must drain the exact original live reader before ReadLine")
            # The exact original discarded ReadAll payload, live error
            # tuple slot, guard/early return and subsequent ReadLine's
            # three returned slots must remain bound in source order.
            # A diagnostic containing the right words is not a guard.
            lines = data.splitlines()
            start = [i for i, line in enumerate(lines) if line ==
                     b"let (_gr0, _gr1) = crate::go_io::read_all(((g_l).clone()).as_reader());"]
            next_line = [i for i, line in enumerate(lines) if line ==
                         b"let (_gr0, _gr1, _gr2) = (g_l).stock_read_line_no_unread();"]
            require(len(start) == len(next_line) == 1 and next_line[0] == start[0] + 8,
                    "ReadAll and ReadLine must use the actual same ordered tuple calls")
            check_after_all_reader_source(lines, start[0], source, root)
            drain = lines[start[0]:next_line[0]]
            require(drain[1:4] == [
                        b"let mut g_err: Option<std::rc::Rc<crate::go_string::Str>> = _gr1;",
                        b"{", b"if ((g_err).clone()).is_some() {",
                    ] and drain[5:] == [b"return;", b"}", b"}"]
                    and all(part in drain[4] for part in (b"let _g_test_arg_0 = (g_err).clone();", b"_g_failed = true;",
                                                          b"std::io::stderr().lock().write_all(&_g_error_line)")),
                    "the real ReadAll error must be tested and reported before its early return")
            line = lines[next_line[0]:next_line[0]+9]
            require(len(line) == 9 and line[1:6] == [
                        b"let mut g_line: crate::go_slice::Slice<u8> = _gr0;",
                        b"let mut g_isPrefix: bool = _gr1;", b"g_err = _gr2;", b"{",
                        b"if !{ let _g_err_l = (g_err).clone(); let _g_err_r = crate::go_io::eof(); match (&_g_err_l,&_g_err_r) { (None,None)=>true, (Some(l),Some(r))=>std::rc::Rc::ptr_eq(l,r), _=>false } } {",
                    ] and line[7:]==[b"}",b"}"] and all(part in line[6] for part in (
                        b"let _g_format_arg_2 = (g_line).clone();", b"let _g_format_arg_3 = g_isPrefix;",
                        b"let _g_format_arg_4 = (g_err).clone();", b"_g_failed = true;",
                        b"std::io::stderr().lock().write_all(&_g_error_line)",
                    )), "the real ReadLine result must reach its exact original EOF identity diagnostic")
        if fixture_rows:
            for text in (b", line == ", b", isPrefix == ", b", err == "):
                require(data.count(diagnostic_literal_prefix(text)) == 1,
                        "one original ReadLine table failure guard or its formatter is absent")
    group_lines = frozen[group.parts].splitlines()
    if fixture_rows:
        retained = [line for line in group_lines if line not in mods]
        marker = b"_g_stock_bufio_lines_g_readLineNewlinesTests as g_readLineNewlinesTests"
        base_reexport = re.compile(rb"#\[cfg\(test\)\] (?:#\[allow\(unused_imports\)\] )?"
                                   rb"(?:pub(?:\(crate\))? )?use " + actual_leaf_id.encode("ascii") + rb"::\{([^}]+)\};")
        symbols = []
        for line in retained:
            match = base_reexport.fullmatch(line)
            require(match is not None, "unproved retained Bufio fixture export")
            symbols.extend(match.group(1).split(b","))
        # The constant may share the same line with a retained helper.
        const_export = f'#[cfg(test)] pub use {actual_leaf_id}::{{g_minReadBufferSize}};'.encode("ascii")
        mods = [line for line in mods if line != const_export]
        require(all(group_lines.count(line) == 1 for line in mods)
                and all(s in {marker, b"g_testReadLineNewlines", b"g_minReadBufferSize"} for s in symbols)
                and symbols.count(marker) == 1
                and symbols.count(b"g_minReadBufferSize") + group_lines.count(const_export) == 1
                and len(symbols) == len(set(symbols)),
                "exact constant and readonly table exports must retain the physical root")
        chain.append(Path("src/go_std.rs"))
    else:
        require(group_lines == mods, "alternative executable declarations in Bufio group")
    chain.extend(Path("src", mod + ".rs") for mod in ("go_io", "go_native_bufio", "go_ptr", "go_slice", "go_string"))
    runtime = frozen[("src", "go_native_bufio.rs")]
    if read_all_before:
        io_runtime = frozen[("src", "go_io.rs")]
        require(io_runtime.count(b"pub fn read_all(reader: Reader)") == 1 and
                b"reader.read(current.view(Some(used), Some(cap), None))" in io_runtime and
                b"Reader::from_fn(move|buf|owned.read(buf)).with_identity(self.clone())" in runtime,
                "the selected ReadAll did not physically retain the native live Reader cursor")
    if read_lines:
        require(runtime.count(b"fn stock_read_line_no_unread(") == 1
                and b"q.r -= 1;" in runtime and b"line.get(len - 1) == b'\\r'" in runtime
                and runtime.count(b"struct StockReadLineWant") == bool(fixture_rows),
                "live native ReadLine cursor, CR replay or fixture row ABI absent")
    require(runtime.count(b".identity::<Self>()") == 2 and runtime.count(b"Rc::ptr_eq(a,b)") == 2,
            "physical native Bufio rewrap/identity adapter absent")
    require(runtime.count(b"fn stock_peek_no_unread(") == bool(peeks)
            and runtime.count(b"fn stock_data_and_eof_reader(") == bool(readers)
            and (not peeks or (b".copy_from(Slice::literal(text.bytes().to_vec()))" in runtime
                               and b"(copied, crate::go_io::eof())" in runtime
                               and b"q.err.take().or_else(buffer_full)" in runtime)),
            "the physical inlined Reader and live Peek runtime are required only in this original")
    return tuple(chain), qualified, aliases


def stamp(frozen):
    return [{"path": "/".join(k), "bytes": len(v), "sha256": sha(v)} for k, v in sorted(frozen.items())]


def physical(frozen, chain, qualified):
    return {"root": qualified, "source": INPUT, "chain": {p.as_posix(): sha(frozen[p.parts]) for p in chain}}


def execute(args, cwd, env, evidence, stage, timeout):
    """Retain status and streams, including a bounded failed command."""
    def save(out, err, status):
        for key, data in (("stdout", out or b""), ("stderr", err or b""), ("exit-status", f"{status}\n".encode("ascii"))):
            (evidence / f"{stage}.{key}").write_bytes(data)

    try:
        child = subprocess.run([str(a) for a in args], cwd=cwd, env=env, capture_output=True, timeout=timeout)
    except subprocess.TimeoutExpired as error:
        save(error.stdout, error.stderr, "timeout")
        raise
    save(child.stdout, child.stderr, child.returncode)
    require(child.returncode == 0, f"{stage}: nonzero status {child.returncode}")
    return child.stdout, child.stderr


def execute_bounded(sessions, args, cwd, env, evidence, stage, timeout):
    limit = CAPS[stage]
    try:
        status, out, err = sessions.command(stage, args, cwd, env, evidence, limit=limit, timeout=timeout)
    except RuntimeError:
        # The shared helper already reaped this child group and kept
        # exactly the stream prefix and overflow receipt.
        with directory(evidence) as fd:
            raw = exact_read(fd, stage + ".receipt.json")
        receipt = json.loads(raw)
        require(receipt["exit_status"] == 125 and receipt["truncated"], "unexpected process failure")
        (evidence / f"{stage}.exit-status").write_bytes(b"125\n")
        raise
    (evidence / f"{stage}.exit-status").write_bytes(f"{status}\n".encode("ascii"))
    require(status == 0, f"{stage}: nonzero status {status}")
    return out, err


def bounded_rust_env(work, sysroot):
    # Keep the original installed toolchain and Go-free paths. The
    # caller already discovered the physical sysroot inside custody.
    require(sysroot.is_absolute() and sysroot.resolve(strict=True) == sysroot,
            "nonphysical pinned Rust sysroot")
    for name in ("cargo", "rustc", "rustdoc"):
        (work / "tools" / name).symlink_to((sysroot / "bin" / name).resolve(strict=True))
    for name in ("cc", "gcc", "as", "ar", "ld"):
        binary = shutil.which(name)
        require(binary is not None, f"missing linker tool: {name}")
        (work / "tools" / name).symlink_to(Path(binary).resolve(strict=True))
    env = {
        "PATH": str(work / "tools"), "HOME": str(work / "run"), "LANG": "C",
        "TMPDIR": str(work / "tmp"), "CARGO_HOME": str(work / "cargo-home"),
        "CARGO_NET_OFFLINE": "true", "CARGO_BUILD_JOBS": "1",
        "CARGO_INCREMENTAL": "0", "CARGO_PROFILE_DEV_DEBUG": "0",
    }
    runner = env | {"PATH": str(work / "empty-path")}
    require(not shutil.which("go", path=env["PATH"]) and not shutil.which("go", path=runner["PATH"]),
            "Go must not be on either protected Rust tool path")
    return env, runner


def replay(compiler, work, proof, suite, sessions=None):
    cases = SUITES[suite]
    require((sessions is not None) == (suite != "construction"), "wrong Bufio replay capture mode")
    pins = suite_pins(suite)
    sources = named_sources(pins)
    require(compiler.resolve(strict=True) == compiler and compiler.is_file() and not compiler.is_symlink()
            and work.parent == proof.parent and work != proof, "expected physical compiler and fresh sibling roots")
    work.mkdir()
    proof.mkdir()
    for name in ("tools", "empty-path", "tmp", "run", "cargo-home", "go-cache", "go-mod"):
        (work / name).mkdir()
    go = {
        "PATH": os.environ["PATH"], "HOME": str(work / "run"), "LANG": "C",
        "GOENV": "off", "GOTOOLCHAIN": "local", "GOWORK": "off", "GOFLAGS": "",
        "GOTELEMETRY": "off", "GOEXPERIMENT": "", "GOPROXY": "off", "GOSUMDB": "off",
        "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0",
        "GOVCS": "*:off", "GOMAXPROCS": "2", "GOTMPDIR": str(work / "tmp"),
        "GOCACHE": str(work / "go-cache"), "GOMODCACHE": str(work / "go-mod"),
    }
    host = go | {"HOME": os.environ["HOME"], "RUSTUP_TOOLCHAIN": "1.93.1"}
    if actual := os.environ.get("RUSTUP_HOME"):
        host["RUSTUP_HOME"] = actual
    def command(args, cwd, env, evidence, stage, timeout):
        if sessions is not None:
            return execute_bounded(sessions, args, cwd, env, evidence, stage, timeout)
        return execute(args, cwd, env, evidence, stage, timeout)

    def report(args, env, stage):
        if sessions is not None:
            out, err = command(args, work, env, proof, stage, 8)
            require(not err, f"unexpected {stage} stderr")
            return out.decode("ascii").strip()
        return subprocess.run([str(a) for a in args], check=True, cwd=work, env=env, capture_output=True,
                              timeout=8).stdout.decode("ascii").strip()

    if sessions is None:
        rust, runner = rust_env(work, host)
    else:
        sysroot = Path(report(["rustc", "--print", "sysroot"], host, "rust-sysroot"))
        rust, runner = bounded_rust_env(work, sysroot)
    versions = {
        "go": report(["go", "version"], go, "go-version"),
        "rustc": report([work / "tools/rustc", "--version"], rust, "rustc-version"),
        "cargo": report([work / "tools/cargo", "--version"], rust, "cargo-version"),
    }
    require(versions["go"] == "go version go1.26.3 linux/amd64" and versions["rustc"].startswith("rustc 1.93.1 ")
            and versions["cargo"].startswith("cargo 1.93.1 "), "wrong original comparison toolchain")
    goroot = Path(report(["go", "env", "GOROOT"], go, "goroot"))
    source, inputs, notices = frozen_originals(goroot, pins)
    roots = census(inputs)
    for alias, orig in sources.items():
        (proof / alias).write_bytes(inputs[orig])
    for name, original in notices.items():
        (proof / name).write_bytes(original)
    sha_compiler = sha(compiler.read_bytes())
    binary = work / "run" / "direct-bufio.test"
    heap_flags = [HEAP_FLAG] if suite == "read-line-after-all" else []
    command(["go", "test", "-c", "-p", "2", "-o", binary, *heap_flags, "bufio"], work, go, proof, "go-compile",
            180 if heap_flags else 150)
    require(binary.resolve(strict=True) == binary and binary.is_file() and not binary.is_symlink(),
            "missing physical original Go test binary")
    listed, err = command([binary, "-test.list=."], work / "run", go, proof, "go-census", 10)
    require(not err, "unexpected native test launcher stderr")
    assert_go_list(listed, roots)
    checked = {}
    for root in cases:
        scratch, case = work / root, proof / root
        scratch.mkdir()
        case.mkdir()
        phase = "go-direct"
        per_profile = {}
        try:
            go_out, err = command([binary, "-test.count=1", f"-test.run=^{root}$", "-test.v"],
                                  work / "run", go, case, phase, 10)
            assert_go_unit(go_out, err, root)
            phase = "translate"
            emitted = scratch / "emitted"
            append_profile = ["--append-profile", HEAP_MODE] if root in AFTER_ALL else []
            command([compiler, "translate", "--source", source, "--package", "./bufio", "--stock-stdlib",
                     "--tests", "stock-external-unit", "--stock-external-root", root, "--rust-layout", "legacy",
                     *append_profile, "--postprocess", "none", "--out", emitted], work, go, case, phase, 48)
            frozen = read_project(emitted)
            if sessions is not None:
                require(len(frozen) <= 48 and sum(map(len, frozen.values())) <= 2 * 1024 * 1024
                        and all(len(raw) <= 1024 * 1024 for raw in frozen.values()),
                        "live Bufio generated project exceeds the per-root proof budget")
            snapshot = case / "generated"
            archive_project(snapshot, frozen)
            require(read_project(snapshot) == frozen, "frozen source changed")
            write_json(case / "generated.json", stamp(frozen))
            chain, qualified, aliases = active_chain(frozen, root, roots, inputs[INPUT], inputs)
            write_json(case / "physical.json", physical(frozen, chain, qualified))
            shutil.rmtree(emitted)
            for profile in PROFILES:
                crate, target = scratch / (profile + "-crate"), scratch / (profile + "-target")
                archive_project(crate, frozen)
                require(read_project(crate) == frozen and not target.exists() and not target.is_symlink(),
                        "Rust build is not backed by a fresh frozen project")
                env = rust | {"CARGO_TARGET_DIR": str(target)}
                phase = f"{profile}-compile"
                args = [work / "tools/cargo", "test", "--no-run", "--lib", "--offline", "--locked", "--message-format=json"]
                if profile == "release":
                    args.append("--release")
                log, _ = command(args, crate, env, case, phase, 43)
                exe, deps = exact_linked_test(log, target, profile, crate, frozen, chain, aliases)
                if sessions is not None:
                    require(len(deps) <= 64 * 1024, "live Bufio linked dep-info exceeds the per-root budget")
                (case / f"{profile}.rustc-dep-info").write_bytes(deps)
                phase = f"{profile}-listing"
                listing, err = command([exe, "--list", "--format", "terse"], work / "run", runner, case, phase, 7)
                require(not err, "unexpected Rust listing stderr")
                phase = f"{profile}-direct"
                out, err = command([exe, "--exact", qualified, "--test-threads", "1", "--nocapture"],
                                   work / "run", runner, case, phase, 7)
                assert_rust(out, err, listing, qualified)
                require(read_project(crate) == frozen and read_project(snapshot) == frozen, "linked source changed")
                per_profile[profile] = {"root": qualified, "dep_info_sha256": sha(deps)}
            result = {"root": root, "ok": True, "rust": per_profile}
        except (AssertionError, ValueError, OSError, KeyError, RuntimeError, subprocess.TimeoutExpired) as err:
            # A failing sibling does not erase this or any other original.
            result = {"root": root, "ok": False, "failure_stage": phase, "message": str(err)[:400],
                      "rust": per_profile}
        checked[root] = result
        write_json(case / "result.json", result | {"compiler_sha256": sha_compiler})
    binary.unlink()
    require(frozen_originals(goroot, pins)[1:] == (inputs, notices) and sha(compiler.read_bytes()) == sha_compiler,
            "original source or compiler changed during replay")
    write_json(proof / "receipt.json", {
        "scope": SCOPES[suite], "compiler_sha256": sha_compiler, "source_partition": PARTITION,
        "versions": versions, "selected": checked, "source_pins": pins,
        "excluded": {"other_units": 80 - len(cases), "runnable_examples": 8, "documentation_only_examples": 1, "benchmarks": 11},
    })
    require(all(result["ok"] for result in checked.values()), "one or more selected original Bufio roots failed")


def replay_bound_live(compiler, work, proof, marker, suite):
    require(marker is not None and marker.parent.resolve(strict=True) == marker.parent
            and marker.name == "children-reaped" and not os.path.lexists(marker)
            and not os.path.lexists(work) and not os.path.lexists(proof),
            "expected fresh private live Bufio proof, work and cleanup marker")
    shared = runpy.run_path(str(HERE / "private-replay-sessions.py"))
    require(shared["CHILD_SESSIONS_REAPED"] == LIVE_MARKER, "unexpected shared child-custody marker")

    def drive(opt, sessions):
        complete = False
        try:
            replay(compiler, work, proof, suite, sessions)
            complete = True
        finally:
            if proof.is_dir() and not proof.is_symlink():
                shared["record"](proof, "status.json", {"suite": suite, "ok": complete})

    shared["replay_with_custody"](SimpleNamespace(evidence=proof, cleanup_marker=marker), drive)


def required_capture(stage):
    return {f"{stage}.{kind}" for kind in (*SUFFIX, "receipt.json")}


def check_capture(raw, stage, *, success):
    receipt = json.loads(raw(stage + ".receipt.json"))
    status = int(raw(stage + ".exit-status"))
    need(type(receipt["truncated"]) is bool and receipt["exit_status"] == status,
         "wrong bounded capture status")
    for stream in ("stdout", "stderr"):
        output = raw(f"{stage}.{stream}")
        observed = receipt[stream + "_bytes"]
        need(type(observed) is int and len(output) <= CAPS[stage] and
             receipt[f"captured_{stream}_sha256"] == sha(output), "bad bounded raw stream length or digest")
        if receipt.get(stream + "_bytes_exact", True):
            need(observed == len(output), "exact received stream count does not match")
        else:
            need(observed == len(output) + (receipt.get("overflowed_stream") == stream),
                 "capped stream lower bound does not match")
    if success:
        need(status == 0 and not receipt["truncated"] and
             receipt.get("stdout_bytes_exact", True) and receipt.get("stderr_bytes_exact", True),
             "successful live suite requires both exact uncapped streams")


def check_capture_attempt(available, raw, stage, *, success):
    expected = required_capture(stage)
    seen = available & expected
    if not seen:
        need(not success, "missing bounded capture of a successful stage")
        return
    name = stage + ".receipt.json"
    if seen == {name} and not success:
        # The pinned helper positively classified an exec/chdir failure
        # after its failed child had been reaped. No command stream,
        # integer exit status or successful stage may be synthesized.
        receipt = json.loads(raw(name))
        need(set(receipt) == {"launched", "launch_errno", "exit_status", "elapsed_nanoseconds"}
             and receipt["launched"] is False and receipt["exit_status"] is None
             and type(receipt["launch_errno"]) is int and receipt["launch_errno"] > 0
             and type(receipt["elapsed_nanoseconds"]) is int and receipt["elapsed_nanoseconds"] >= 0,
             "unexpected launch-failure receipt")
        return
    need(seen == expected, "incomplete selected-stage bounded receipt")
    check_capture(raw, stage, success=success)


def freeze(proof, driver, destination, compiler_sha, suite):
    cases = set(SUITES[suite])
    live = suite != "construction"
    pins = suite_pins(suite)
    sources = named_sources(pins)
    expected_driver = DRIVER | ({"children-reaped"} if live else set())
    live_top = {*LIVE_REPORTS, *TOP_STAGES}
    case_files = CASE_FILES | ({stage + ".receipt.json" for stage in CASE_STAGES} if live else set())
    max_members, max_total = (230, 8 * 1024 * 1024) if suite == "live-buffer" else (330, 12 * 1024 * 1024)
    need(re.fullmatch(r"[a-f0-9]{64}", compiler_sha), "missing exact compiler digest")
    members, total = {}, 0

    def retain(parts, body):
        nonlocal total
        total += len(body)
        need(parts not in members and len(members) < max_members and len(body) <= 1024 * 1024 and total <= max_total,
             "stock Bufio archive exceeds the bounded regular-file scope")
        members[parts] = body

    with directory(driver) as fd:
        need(names(fd) == expected_driver, "unexpected verifier driver directory or incomplete child custody")
        for n in sorted(expected_driver):
            retain(("driver", n), exact_read(fd, n))
    rc = members["driver", "verifier.exit-status"]
    need(re.fullmatch(rb"[0-9]{1,3}\n", rc), "invalid verifier status")
    if live:
        need(members["driver", "children-reaped"] == LIVE_MARKER, "live Bufio child sessions not reaped")
    top = set(sources) | set(NOTICES) | {"receipt.json"} | {f"{n}.{s}" for n in TOP_STAGES for s in SUFFIX}
    if live:
        top |= {"status.json"} | set().union(*(required_capture(n) for n in live_top))
    seen, completed = set(), {}
    if os.path.lexists(proof):
        with directory(proof) as fd:
            seen = names(fd)
            need(seen <= top | cases, "unexpected stock Bufio proof member")
            for n in sorted(seen & top):
                retain(("replay", n), exact_read(fd, n))
        if live:
            need(json.loads(members["replay", "status.json"]) == {"suite": suite, "ok": rc == b"0\n"},
                 "live child-group completion and verifier status disagree")
            for stage in live_top:
                check_capture_attempt(seen, lambda name: members["replay", name], stage, success=rc == b"0\n")
        frozen_inputs = {}
        for n, path in sources.items():
            if ("replay", n) in members:
                data = members["replay", n]
                need((len(data), git_blob(data), sha(data)) == pins[path], "original provider bytes changed")
                frozen_inputs[path] = data
        for name, (_, size, blob, digest) in NOTICES.items():
            if ("replay", name) in members:
                original = members["replay", name]
                need((len(original), git_blob(original), sha(original)) == (size, blob, digest), "original notice changed")
        for root in sorted(seen & cases):
            group = proof / root
            with directory(group) as fd:
                leaf = names(fd)
                need(leaf <= case_files | {"generated"}, "unexpected stock Bufio case member")
                for n in sorted(leaf & case_files):
                    retain(("replay", root, n), exact_read(fd, n))
            raw = lambda n: members["replay", root, n]
            if live:
                for stage in CASE_STAGES:
                    check_capture_attempt(leaf, raw, stage, success=False)
            snapshot = None
            if "generated" in leaf and "generated.json" in leaf:
                snapshot = read_project(group / "generated")
                need(json.loads(raw("generated.json")) == stamp(snapshot), "frozen stock Bufio snapshot differs")
                for parts, data in sorted(snapshot.items()):
                    retain(("replay", root, "generated", *parts), data)
            if "result.json" not in leaf:
                continue
            row = json.loads(raw("result.json"))
            need(row.pop("compiler_sha256") == compiler_sha and row["root"] == root, "wrong root/compiler receipt")
            completed[root] = row
            if not row["ok"]:
                continue
            need(len(frozen_inputs) == len(pins) and snapshot is not None and leaf == case_files | {"generated"},
                 "claimed original success without complete raw scope")
            chain, qualified, _ = active_chain(snapshot, root, census(frozen_inputs), frozen_inputs[INPUT], frozen_inputs)
            need(json.loads(raw("physical.json")) == physical(snapshot, chain, qualified)
                 and all(raw(n + ".exit-status") == b"0\n" for n in CASE_STAGES),
                 "stale physical source or failed stage of selected Bufio root")
            if live:
                for stage in CASE_STAGES:
                    check_capture_attempt(leaf, raw, stage, success=True)
            assert_go_unit(raw("go-direct.stdout"), raw("go-direct.stderr"), root)
            for p in PROFILES:
                need(row["rust"][p] == {"root": qualified, "dep_info_sha256": sha(raw(f"{p}.rustc-dep-info"))},
                     "the claimed Rust root lacks physical linkage custody")
                assert_rust(raw(f"{p}-direct.stdout"), raw(f"{p}-direct.stderr"), raw(f"{p}-listing.stdout"), qualified)
        if rc == b"0\n":
            need(seen == top | cases and all(members["replay", n + ".exit-status"] == b"0\n" for n in TOP_STAGES)
                 and set(completed) == cases and all(r["ok"] for r in completed.values()),
                 "whole selected scope did not pass")
            receipt = json.loads(members["replay", "receipt.json"])
            need(receipt["compiler_sha256"] == compiler_sha and receipt["source_partition"] == PARTITION
                 and receipt["scope"] == SCOPES[suite] and receipt["selected"] == completed
                 and receipt["source_pins"] == {k: list(v) for k, v in pins.items()},
                 "claimed successful Bufio receipt mismatch")
            assert_go_list(members["replay", "go-census.stdout"], census(frozen_inputs))
    else:
        need(rc != b"0\n", "verifier claimed a successful run with no raw evidence")
    archive = destination / "proof"
    archive.mkdir(mode=0o700)
    for parts, raw in sorted(members.items()):
        path = archive.joinpath(*parts)
        path.parent.mkdir(mode=0o700, parents=True, exist_ok=True)
        with path.open("xb") as stream:
            need(stream.write(raw) == len(raw), "incomplete bounded proof write")
    print(json.dumps({"complete": rc == b"0\n", "bytes": total, "roots": completed,
                      "files": [{"path": "proof/" + "/".join(k), "bytes": len(v), "sha256": sha(v)}
                                for k, v in sorted(members.items())]}, sort_keys=True, indent=2))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    stages = parser.add_subparsers(dest="action", required=True)
    replay_cmd = stages.add_parser("replay")
    for name in ("compiler", "work", "proof"):
        replay_cmd.add_argument(name, type=Path)
    freeze_cmd = stages.add_parser("freeze")
    for name in ("proof", "driver", "destination"):
        freeze_cmd.add_argument(name, type=Path)
    freeze_cmd.add_argument("compiler_sha")
    replay_cmd.add_argument("--cleanup-marker", type=Path)
    for command in (replay_cmd, freeze_cmd):
        command.add_argument("--suite", choices=tuple(SUITES), default="construction")
    cfg = parser.parse_args()
    if cfg.action == "replay":
        compiler, work, proof = (part.absolute() for part in (cfg.compiler, cfg.work, cfg.proof))
        if cfg.suite != "construction":
            marker = cfg.cleanup_marker.absolute() if cfg.cleanup_marker is not None else None
            replay_bound_live(compiler, work, proof, marker, cfg.suite)
        else:
            require(cfg.cleanup_marker is None, "construction mode does not use the live child-custody path")
            replay(compiler, work, proof, cfg.suite)
    else:
        freeze(cfg.proof.absolute(), cfg.driver.absolute(), cfg.destination.absolute(), cfg.compiler_sha, cfg.suite)


if __name__ == "__main__":
    main()
