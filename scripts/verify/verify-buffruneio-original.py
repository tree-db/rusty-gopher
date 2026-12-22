#!/usr/bin/env python3
"""Positive-only paired replay for selected, untouched buffruneio v0.3.0 units."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import stat

HERE = Path(__file__).resolve().parent
SHARED = runpy.run_path(str(HERE / "verify-stock-io-tee-reader.py"))
capture, require, run, rust_env = (
    SHARED[k] for k in ("capture", "require", "run", "rust_env"))
archive_project, bounded_source_project = (
    SHARED[k] for k in ("archive_project", "read_project"))
DEP_INFO = runpy.run_path(str(HERE / "verify-stock-slices-index.py"))["regular_dep_info"]

COMMIT = "25c428535bd3f55a16f149a9daebd3fa4c5a562b"
TREE = "98c274917c5838f5f64b52305e8f5f46460629cb"
MODULE = "github.com/pelletier/go-buffruneio"
PINS = {
    "buffruneio.go": (
        3735, "1e6a5221167f32efefe7354124c75ee0c076d889",
        "954affc968d3f8c837ce76a313024943f17c982ed328f15678ac503bcc48fe93"),
    "buffruneio_test.go": (
        7608, "e97c73ae8b07b397d74bc9f7ad981cc91d96dfc2",
        "b78e23c3cfa1e1b1f347814f89ad7899f4c762154b06bb850ba0b997000bb950"),
    "LICENSE": (
        1073, "c93f4c5660e09c4b833557ea3a3758a61b0cf9c0",
        "e791eb357ed009edd297206d62bd82089d77c67a38a40f86af44721b6b6180ed"),
}
ROOTS = {"TestReadString", "TestMultipleEOF", "TestForget", "TestForgetEmpty",
         "TestPeekEmpty", "TestPeek", "TestPeekLarge"}
OMIT = {
    "TestBadRunes", "TestUnread", "TestUnreadEOF",
    "TestForgetAfterUnread", "TestReadFails",
}
BENCH = {"BenchmarkRead16K", "BenchmarkReadForget16K", "BenchmarkReadRewind16K"}
STD = {
    "bufio/bufio.go": "0393162eb1732d74ec5efe88760df58186f6847c525e577b297e8649c679580b",
    "unicode/utf8/utf8.go": "3c145ee25fd7631ebbc670fd1236e8c163ca30ae8913c796489efbf3f267ad54",
}
HEAP = "go1.26.3-linux-amd64-v1-heap"
HEAP_GO = "-gcflags=all=-d=variablemakethreshold=0"
QUOTE_OBSERVATIONS = (
    65, 233, 29483, 128512, 34, 39, 92, 10, 9, 0, 127, 8232,
    1114111, -1, 55296, 1114112,
)
OBS_NAME = "rg_observe_test_scalar_rune_quote"
REPEAT_SHA = "8414f4a6ad22f93eb803223f2dbcb5f357975aa760bc870dcf9014b5fdc834c2"
REPEAT_FILE = ("go2rust-external-init-data", REPEAT_SHA + ".bin")
REPEAT_BYTES = 16_384

RUNE_BOUNDARY_MODULE = "example.invalid/buffered-rune-boundary"
RUNE_BOUNDARY_STD = {
    "io/io.go": "3945d328a9072e4f5970b7d4bc0eb834eec29fd22889a1ed9f3fb76ad41c3274",
    "strings/reader.go": "cceec92b1c65a8b3b2b5fc2991ea0a54b1bf6c5fb75981de5fa91c7b2dadbb6d",
}
RUNE_BOUNDARY_GO = r"""package main

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

func runeRow(label string, r *bufio.Reader) {
	value, width, err := r.ReadRune()
	ok := err == nil
	end := err == io.EOF
	fmt.Println(label, int(value), width, ok, end)
}

func main() {
	// The 16-byte fill ends two bytes into the four-byte rune.
	input := strings.NewReader("abcdefghijklmn🙂Z\xff\xe2\x82")
	split := bufio.NewReaderSize(input, 16)
	for i := 0; i < 14; i++ {
		runeRow("warm", split)
	}
	buffered := split.Buffered()
	fmt.Println("unread-before-refill", buffered)
	runeRow("split", split)
	for i := 0; i < 6; i++ {
		runeRow("suffix", split)
	}

	// A short ReaderAt result naturally returns data and EOF together.
	// The probe and buffered reader have independent section cursors.
	at := strings.NewReader("éQ\xe2\x82")
	probe := io.NewSectionReader(at, 0, 16)
	sample := make([]byte, 16)
	n, err := probe.Read(sample)
	ok := err == nil
	end := err == io.EOF
	fmt.Println("section-fill", n, ok, end)

	section := io.NewSectionReader(at, 0, 16)
	pending := bufio.NewReaderSize(section, 16)
	for i := 0; i < 6; i++ {
		runeRow("pending", pending)
	}
}
""".encode()
RUNE_BOUNDARY_GO_SHA = "0c60b428290dc412cb2c04b8683a1f1fb01c0855ea37b546bfe4ba5c5c894c50"
RUNE_BOUNDARY_STDOUT = b"""warm 97 1 true false
warm 98 1 true false
warm 99 1 true false
warm 100 1 true false
warm 101 1 true false
warm 102 1 true false
warm 103 1 true false
warm 104 1 true false
warm 105 1 true false
warm 106 1 true false
warm 107 1 true false
warm 108 1 true false
warm 109 1 true false
warm 110 1 true false
unread-before-refill 2
split 128578 4 true false
suffix 90 1 true false
suffix 65533 1 true false
suffix 65533 1 true false
suffix 65533 1 true false
suffix 0 0 false true
suffix 0 0 false true
section-fill 5 false true
pending 233 2 true false
pending 81 1 true false
pending 65533 1 true false
pending 65533 1 true false
pending 0 0 false true
pending 0 0 false true
"""


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def git_blob(raw):
    return hashlib.sha1(f"blob {len(raw)}\0".encode() + raw).hexdigest()


def write_json(path, data):
    path.write_text(json.dumps(data, indent=2, sort_keys=True) + "\n", encoding="utf-8")


def trusted_original(src, host):
    # Read three exact blobs from the authenticated bare donor object store.
    # Never checkout or execute something from the upstream repository.
    base = ["git", "--no-replace-objects"]
    identity = run([*base, "rev-parse", "HEAD", "HEAD^{tree}"], src, host)
    bare = run([*base, "rev-parse", "--is-bare-repository"], src, host).stdout.strip()
    require(identity.stdout.splitlines() == [COMMIT.encode(), TREE.encode()] and bare == b"true",
            "wrong canonical upstream object store")
    result = {}
    for path, pin in PINS.items():
        tracked = run([*base, "ls-tree", "HEAD", "--", path], src, host)
        require(tracked.stdout.strip() == f"100644 blob {pin[1]}\t{path}".encode(),
                f"wrong upstream tracked source role: {path}")
        size = run([*base, "cat-file", "-s", pin[1]], src, host).stdout.strip()
        require(size == str(pin[0]).encode(), f"unexpected original blob size: {path}")
        raw = run([*base, "cat-file", "blob", pin[1]], src, host).stdout
        require((len(raw), git_blob(raw), sha(raw)) == pin, f"wrong exact original content: {path}")
        result[path] = raw
    require(not run([*base, "ls-tree", "HEAD", "--", "go.mod"], src, host).stdout,
            "published tag has no module file")
    return result


def repeat_payload(project):
    """Capture the one bounded data sidecar without assuming semantic success."""
    directory = os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW
    child = os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK
    root = os.open(project, directory)
    try:
        try:
            nested = os.open(REPEAT_FILE[0], directory, dir_fd=root)
        except FileNotFoundError:
            return {}
        try:
            with os.scandir(nested) as scan:
                one = next(scan, None)
                require(one is not None and re.fullmatch(r"[0-9a-f]{64}\.bin", one.name) and
                        next(scan, None) is None, "unexpected Repeat payload shape")
            name = one.name
            before = os.stat(name, dir_fd=nested, follow_symlinks=False)
            with os.fdopen(os.open(name, child, dir_fd=nested), "rb") as file:
                opened = os.fstat(file.fileno())
                signature = lambda s: (s.st_dev, s.st_ino, s.st_nlink, s.st_size, s.st_mtime_ns, s.st_ctime_ns)
                require(stat.S_ISREG(opened.st_mode) and opened.st_nlink == 1 and
                        0 <= opened.st_size <= 256 * 1024 and signature(before) == signature(opened),
                        "Repeat payload must be exactly one bounded regular file")
                raw = file.read(opened.st_size + 1)
                require(signature(opened) == signature(os.fstat(file.fileno())) and
                        len(raw) == opened.st_size, "Repeat payload changed during read")
        finally:
            os.close(nested)
    finally:
        os.close(root)
    return {(REPEAT_FILE[0], name): raw}


def read_project(project):
    return bounded_source_project(project) | repeat_payload(project)


def freeze_emitted(project, archive):
    # Preserve authenticated regular generated Rust before the test-root,
    # profile, linkage, payload value, or semantic assertions. If an unsafe
    # sidecar has to be refused, the source snapshot is already in custody.
    sources = bounded_source_project(project)
    archive_project(archive, sources)
    extra = repeat_payload(project)
    for parts, raw in extra.items():
        leaf = archive.joinpath(*parts)
        leaf.parent.mkdir(mode=0o700)
        with leaf.open("xb") as file:
            file.write(raw)
    return sources | extra


def go_original(src, work, host, dest):
    env = host | {"GOFLAGS": HEAP_GO}
    exe = work / "run" / "upstream-go-test"
    capture(["go", "test", "-c", "-p", "1", "-o", exe, "."], src, env, dest, "go-upstream-build")
    require(exe.is_file() and not exe.is_symlink(), "native canonical test executable unavailable")
    try:
        output = capture([exe, "-test.count=1", "-test.v", "-test.timeout=15s",
                          "-test.run=^(" + "|".join(sorted(ROOTS)) + ")$"],
                         work / "run", env, dest, "go-upstream", direct=True)
    finally:
        exe.unlink()
    starts = re.findall(rb"(?m)^=== RUN   (\S+)$", output)
    passes = re.findall(rb"(?m)^--- PASS: (\S+) \(", output)
    expected = sorted(x.encode() for x in ROOTS)
    require(sorted(starts) == sorted(passes) == expected, "wrong exact normal original Go tests")


def project_chain(frozen, generated):
    payloads = {key: value for key, value in frozen.items() if key[0] == REPEAT_FILE[0]}
    require(set(payloads) == {REPEAT_FILE} and len(payloads[REPEAT_FILE]) == REPEAT_BYTES and
            sha(payloads[REPEAT_FILE]) == REPEAT_SHA, "wrong dormant Repeat initializer bytes")
    manifest = json.loads(frozen[("go2rust-manifest.json",)])
    rows = {r["go"]: r for r in manifest["files"]}
    require(len(rows) == 2 == len(manifest["files"]) and
            set(rows) == {"buffruneio.go", "buffruneio_test.go"}, "original mapping is incomplete")
    entry = Path("src/lib.rs")
    require(("src", "main.rs") not in frozen, "unexpected alternate entry point")
    p_id = "p_" + sha(MODULE.encode())[:16]
    group = Path("src/groups", p_id, "mod.rs")
    require(re.search(rb'(?m)^#\[path="groups/' + p_id.encode() + rb'/mod\.rs"\] pub mod ' +
                      p_id.encode() + rb';$', frozen[entry.parts]), "physical library group is not active")
    source_chain = [entry, group]
    rust_names = {}
    active_aliases = {}
    for name, row in rows.items():
        rust_path = Path("src/ported", name.removesuffix(".go") + ".rs")
        test = name.endswith("_test.go")
        role = "test" if test else "production"
        require(row["package"] == MODULE and row["role"] == role and
                row["sha256"] == sha(generated[name]) and row["rust"] == rust_path.as_posix()
                and rust_path.parts in frozen, f"wrong physical file identity: {name}")
        leaf = "f_" + sha(name.encode())[:16]
        gate = "#[cfg(test)] " if test else ""
        declared_path = "../../" + rust_path.relative_to("src").as_posix()
        line = f'{gate}#[path="{declared_path}"] mod {leaf};'.encode()
        require(frozen[group.parts].splitlines().count(line) == 1, "physical leaf is not linked once")
        active_aliases[group.parent.as_posix() + "/" + declared_path] = rust_path.parts
        source_chain.append(rust_path)
        if test:
            text = frozen[rust_path.parts].decode()
            for name in ROOTS:
                require(re.search(r"\bfn g_" + re.escape(name) + r"\(\)", text),
                        f"no original Rust counterpart for {name}")
                rust_names[name] = f"{p_id}::{leaf}::g_{name}"
    for p in ("go_native_bufio.rs", "go_io.rs", "go_utf8_rune.rs", "go_string.rs", "go_slice.rs"):
        source_chain.append(Path("src", p))
    require(all(x.parts in frozen for x in source_chain), "missing actual dependency target")
    select = json.loads(frozen[("go2rust-test-selection.json",)])
    active, inactive, benches = set(), set(), set()
    for row in select["roots"]:
        if row["kind"] in {"unit", "benchmark"}:
            require(row["go"] == "buffruneio_test.go", "foreign test source")
        if row["kind"] == "unit":
            (active if row["selected"] else inactive).add(row["name"])
        elif row["kind"] == "benchmark":
            require(not row["selected"], "unexpected original benchmark workload")
            benches.add(row["name"])
    require((active, inactive, benches) == (ROOTS, OMIT, BENCH), "unexpected test selection surface")
    profile = json.loads(frozen[("go2rust-buffered-read-rune-profile.json",)])
    require(profile == {"go_version": "go1.26.3", "sources": STD}, "wrong exact rune runtime sources")
    prod = frozen[("src", "ported", "buffruneio.rs")]
    test = frozen[("src", "ported", "buffruneio_test.rs")]
    require(b".read_rune(" in prod and b"crate::go_utf8_rune::rune_len(" in prod and
            b"crate::go_string::append_test_scalar_rune_quote(" in test and
            b"fn append_test_scalar_rune_quote(" in frozen[("src", "go_string.rs")],
            "typed read, width and original rune diagnostics must all be genuinely emitted")
    marker = b"fn g_TestPeekLarge() {\n"
    require(test.count(marker) == 1, "missing single physically mapped original TestPeekLarge")
    peek = test.split(marker, 1)[1].split(b"\n#[test]", 1)[0]
    require(b"_g_deq_a.is_nil() == _g_deq_b.is_nil()" in peek and
            b"_g_deq_a.with_values(" in peek and b"_g_deq_b.with_values(" in peek and
            peek.count(b"crate::go_string::append_rune_fixture_quote(") == 2,
            "original local []rune comparison and both preserved %q diagnostics not emitted")
    require(("/" + "/".join(REPEAT_FILE)).encode() in test and
            b"include_bytes!" in test and b"_g_external_string_g_bigString" in test,
            "dormant fixture was not preserved in the original physical Rust test file")
    return source_chain, rust_names, active_aliases


def make_word(path):
    return path.replace("\\", "\\\\").replace(" ", "\\ ")


def lexical_linked_inputs(dep, exe, files, active_aliases, required, include=None):
    # Never resolve, stat, open, or normalize a pathname from .d.
    # Rust paths are exact frozen-relative spellings, including only the
    # verified #[path] aliases from the actual active group. An explicitly
    # authenticated include can add only one exact spelling.
    rust_sources = {p for p in files if p[-1].endswith(".rs")}
    allowed = {make_word("/".join(p)): p for p in rust_sources}
    for alias, parts in active_aliases.items():
        word = make_word(alias)
        require(parts in rust_sources and word not in allowed, "unbound active Rust source alias")
        allowed[word] = parts
    if include is not None:
        word, parts = include
        require(parts in files and word not in allowed, "unbound frozen binary include")
        allowed[word] = parts

    text = dep.decode("utf-8")
    require("\r" not in text and "\0" not in text, "unexpected dep-info control bytes")
    prefix = make_word(exe.as_posix()) + ": "
    rows = [line[len(prefix):] for line in text.replace("\\\n", " ").split("\n")
            if line.startswith(prefix)]
    require(len(rows) == 1, "missing exact linked-executable dep-info rule")
    row = rows[0]
    token = re.compile(r"(?:\\[ \\]|[^\\ \t])+")
    consumed = set()
    offset = 0
    while offset < len(row):
        if row[offset] in " \t":
            offset += 1
            continue
        match = token.match(row, offset)
        require(match is not None and (match.end() == len(row) or row[match.end()] in " \t"),
                "unsupported or partially consumed linked dep-info token")
        pieces = allowed.get(match.group())
        require(pieces is not None, "linked dependency is not an authenticated frozen input")
        consumed.add(pieces)
        offset = match.end()
    require(required <= consumed, "missing physically linked frozen input")


def linked_frozen_inputs(dep, exe, crate, files, chain, active_aliases):
    # The upstream test and quote observer retain exactly the old stock
    # Rust chain and the absolute include_bytes! path within their clone.
    require(crate.is_absolute() and REPEAT_FILE in files,
            "Repeat fixture needs an exact absolute private clone and frozen data")
    word = make_word(crate.joinpath(*REPEAT_FILE).as_posix())
    lexical_linked_inputs(dep, exe, files, active_aliases,
                          {p.parts for p in chain} | {REPEAT_FILE}, (word, REPEAT_FILE))


def native_test_binary(log, target, profile, crate, files, chain, active_aliases):
    records = [json.loads(line) for line in log.splitlines() if line]
    require([r["success"] for r in records if r["reason"] == "build-finished"] == [True],
            "native build was not successful")
    matches = [r for r in records if r["reason"] == "compiler-artifact" and r.get("executable")
               and r["profile"]["test"] is True and r["target"]["kind"] == ["lib"]]
    require(len(matches) == 1, "missing sole libtest binary")
    record = matches[0]
    exe = Path(record["executable"])
    entry = crate / chain[0]
    require(record["fresh"] is False and record["manifest_path"] == str(crate / "Cargo.toml") and
            record["target"]["src_path"] == str(entry) and exe.parent == target / profile / "deps" and
            re.fullmatch(r"go2rust_output-[0-9a-f]+", exe.name) and exe.is_file() and
            not exe.is_symlink() and exe.resolve(strict=True) == exe, "unbound native unit executable")
    dep = DEP_INFO(exe.with_suffix(".d"))
    linked_frozen_inputs(dep, exe, crate, files, chain, active_aliases)
    return exe, dep


def rust_primary(files, archive, chain, active_aliases, roots, cargo, env, runner, work, dest, profile):
    name = "rust-primary-" + profile
    clone = work / (name + "-clone")
    target = work / (name + "-target")
    require(not target.exists() and not target.is_symlink(), "primary target not independently fresh")
    archive_project(clone, files)
    require(read_project(clone) == files == read_project(archive), "fresh primary clone changed")
    flags = ["--release"] if profile == "release" else []
    try:
        g = capture([cargo, "test", "--no-run", "--lib", "--offline", "--locked",
                     "--message-format=json", *flags], clone, env | {"CARGO_TARGET_DIR": str(target)},
                    dest, name + "-build")
    finally:
        require(read_project(clone) == files == read_project(archive), "primary input changed while building")
    exe, dep = native_test_binary(g, target, profile, clone, files, chain, active_aliases)
    (dest / (name + ".rustc-dep-info")).write_bytes(dep)
    listing = capture([exe, "--list", "--format", "terse"], work / "run", runner, dest,
                      name + "-list", direct=True).decode().splitlines()
    all_rows = [row for row in listing if row and row != f"{len(roots)} tests, 0 benchmarks"]
    require(len(all_rows) == len(roots) and set(all_rows) == {x + ": test" for x in roots.values()},
            "full listing differs from the physical named test roots")
    for source, actual in sorted(roots.items()):
        result = capture([exe, "--exact", actual, "--nocapture", "--test-threads", "1"],
                         work / "run", runner, dest, f"{name}-{source}", direct=True)
        require(re.findall(rb"(?m)^test (.+) \.\.\. ok$", result) == [actual.encode()]
                and b"1 passed; 0 failed" in result, "mapped original test did not pass")
    require(read_project(clone) == files == read_project(archive), "primary input changed during replay")
    return {"profile": profile, "root_names": roots, "rustc_dep_info_sha256": sha(dep),
            "actual_stderr_bytes": 0, "all_original_untouched_selected_pass": True}


def not_original_quote_observer(files, archive, chain, active_aliases, cargo, env, runner, host, work, dest):
    """Independently observe the emitted quoted-rune helper, never fail an upstream test."""
    ints = ", ".join(map(str, QUOTE_OBSERVATIONS))
    upstream = work / "quote-oracle"
    upstream.mkdir()
    (upstream / "go.mod").write_text("module example.invalid/positive-rune-quote\n\ngo 1.26.3\n")
    go_src = (
        'package main\nimport "fmt"\nfunc main() {\n'
        f'for _, x := range []rune{{{ints}}} {{fmt.Printf("RG_SCALAR_QUOTE %q\\n", x)}}\n'
        '}\n'
    ).encode()
    (upstream / "main.go").write_bytes(go_src)
    (dest / "quote-oracle.go.source").write_bytes(go_src)
    go_binary = upstream / "quote-observer-go"
    capture(["go", "build", "-p", "1", "-o", go_binary, "."], upstream, host, dest, "quote-go-observer-build")
    try:
        native = capture([go_binary], work / "run", host, dest, "quote-go-observer", direct=True)
    finally:
        go_binary.unlink()
        shutil.rmtree(upstream)
    addition = (
        "\n#[cfg(test)]\n#[test]\nfn " + OBS_NAME + "() {\n"
        '    println!("");\n'
        f"    for word in [{ints}] {{\n"
        "        let mut out = Vec::new();\n"
        "        crate::go_string::append_test_scalar_rune_quote(&mut out, word);\n"
        '        println!("RG_SCALAR_QUOTE {}", std::str::from_utf8(&out).unwrap());\n'
        "    }\n}\n"
    ).encode()
    changed = dict(files)
    key = chain[0].parts
    changed[key] += addition
    require(set(files) == set(changed) and {key} == {k for k in files if files[k] != changed[k]},
            "quote observer may only add to the separate Rust entry")
    (dest / "quote-observer-lib.rs").write_bytes(changed[key])
    clone = work / "quote-observer-clone"
    target = work / "quote-observer-target"
    archive_project(clone, changed)
    require(read_project(clone) == changed and read_project(archive) == files and not target.exists(),
            "observer snapshot not isolated")
    g = capture([cargo, "test", "--no-run", "--lib", "--offline", "--locked", "--message-format=json"],
                clone, env | {"CARGO_TARGET_DIR": str(target)}, dest, "quote-rust-observer-build")
    exe, dep = native_test_binary(g, target, "debug", clone, changed, chain, active_aliases)
    (dest / "quote-rust-observer.rustc-dep-info").write_bytes(dep)
    actual = capture([exe, "--exact", OBS_NAME, "--nocapture", "--test-threads", "1"],
                     work / "run", runner, dest, "quote-rust-observer", direct=True)
    seen = re.findall(rb"(?m)^RG_SCALAR_QUOTE [^\n]*\n", actual)
    require(len(seen) == len(QUOTE_OBSERVATIONS) and b"".join(seen) == native and
            f"test {OBS_NAME} ...".encode() in actual and b"1 passed; 0 failed" in actual,
            "separate ordinary quoted rune observations did not match Go")
    require(read_project(clone) == changed and read_project(archive) == files,
            "observer or original archive changed")
    return {"not_upstream_coverage": True, "only_changed_file": chain[0].as_posix(),
            "changed_sha256": sha(changed[key]), "generated_unchanged_sha256": sha(files[key]),
            "statuses": [0, 0], "actual_stderr_bytes": 0, "rustc_dep_info_sha256": sha(dep),
            "formatted_builtin_scalar_observations": len(seen)}


def rune_boundary_chain(files):
    manifest = json.loads(files[("go2rust-manifest.json",)])
    require(manifest["schema"] == "go2rust-manifest/v1" and not manifest.get("test_only_packages"),
            "rune boundary control must be a standalone binary")
    rows = manifest["files"]
    require(len(rows) == 1, "unexpected rune boundary source map")
    row = rows[0]
    entry = Path("src/main.rs")
    leaf = Path("src/ported/main.rs")
    package = "p_" + sha(RUNE_BOUNDARY_MODULE.encode())[:16]
    group = Path("src/groups", package, "mod.rs")
    file = "f_" + sha(b"main.go")[:16]
    require((row["go"], row["package"], row["role"], row["rust"], row["sha256"]) ==
            ("main.go", RUNE_BOUNDARY_MODULE, "production", leaf.as_posix(), RUNE_BOUNDARY_GO_SHA),
            "rune boundary translation did not map the exact authored input")
    require(files[("Cargo.toml",)] ==
            b'[package]\nname = "go2rust-output"\nversion = "0.0.0"\nedition = "2021"\npublish = false\n'
            and ("src", "lib.rs") not in files and not any(p[0] == REPEAT_FILE[0] for p in files),
            "unexpected alternate Cargo target or sidecar")
    relative = "../../ported/main.rs"
    require(files[group.parts] ==
            (f'#[path="{relative}"] mod {file};\npub use {file}::{{g_runeRow,g_main}};\n').encode(),
            "wrong physical rune boundary source link")
    header, *declarations = [line for line in files[entry.parts].splitlines() if line]
    active = f'#[path="groups/{package}/mod.rs"] pub mod {package};'.encode()
    dispatch = f"fn main() {{ crate::{package}::g_main(); }}".encode()
    runtimes = {"go_io", "go_native_bufio", "go_string", "go_slice"}
    require(header == (b"#![allow(dead_code, unused_parens, unused_labels, non_snake_case, "
                       b"non_upper_case_globals, unreachable_code)]")
            and len(set(declarations)) == len(declarations)
            and {active, dispatch} | {f"pub mod {p};".encode() for p in runtimes} <= set(declarations),
            "rune boundary main does not select the authenticated Rust source")
    for line in set(declarations) - {active, dispatch}:
        match = re.fullmatch(rb"(?:pub(?:\(crate\))? )?mod (go_[a-z0-9_]+);", line)
        require(match and ("src", match[1].decode() + ".rs") in files, "unexpected control runtime link")
    body = files[leaf.parts]
    require(body.count(b".read_rune(") == 1 and b".buffered(" in body and
            body.count(b"::new_section_reader(") == 2 and body.count(b"::BufferedReader::new_size(") == 2,
            "control did not link the intended typed reads, live buffer, and independent cursors")
    profile = json.loads(files[("go2rust-buffered-read-rune-profile.json",)])
    require(profile == {"go_version": "go1.26.3", "sources": STD},
            "control did not emit the pinned buffered rune adapter")
    chain = {entry.parts, group.parts, leaf.parts} | {("src", p + ".rs") for p in runtimes}
    return chain, {group.parent.as_posix() + "/" + relative: leaf.parts}


def rune_boundary_binary(log, target, profile, crate, files, chain, aliases):
    records = [json.loads(line) for line in log.splitlines() if line]
    require([r["success"] for r in records if r["reason"] == "build-finished"] == [True],
            "rune boundary build was not successful")
    matches = [r for r in records if r["reason"] == "compiler-artifact" and r.get("executable")]
    require(len(matches) == 1, "rune boundary build must produce only one executable")
    row = matches[0]
    exe = target / profile / "go2rust-output"
    deps = exe.parent / "deps"
    require(row["fresh"] is False and row["profile"]["test"] is False and
            row["target"]["kind"] == ["bin"] and row["target"]["name"] == "go2rust-output" and
            row["target"]["src_path"] == str(crate / "src" / "main.rs") and
            row["manifest_path"] == str(crate / "Cargo.toml") and row["executable"] == str(exe) and
            exe.is_file() and not exe.is_symlink() and exe.resolve(strict=True) == exe and
            deps.resolve(strict=True) == deps, "unbound rune boundary executable")
    hits = []
    with os.scandir(deps) as scan:
        for index, item in enumerate(scan):
            require(index < 64, "rune boundary target dep inventory is too large")
            if re.fullmatch(r"go2rust_output-[0-9a-f]+", item.name) and item.is_file(follow_symlinks=False):
                linked = deps / item.name
                if linked.samefile(exe):
                    hits.append(linked)
    require(len(hits) == 1, "missing sole dependency record for the linked rune boundary binary")
    dep = DEP_INFO(hits[0].with_suffix(".d"))
    lexical_linked_inputs(dep, hits[0], files, aliases, chain)
    return exe, dep


def not_original_rune_boundary(compiler, cargo, env, runner, host, goroot, work, dest):
    """Go-vs-translated proof only; no upstream root added or changed."""
    require({p: sha((goroot / "src" / p).read_bytes()) for p in RUNE_BOUNDARY_STD} == RUNE_BOUNDARY_STD,
            "wrong stock SectionReader or strings.Reader sources for the boundary control")
    require(sha(RUNE_BOUNDARY_GO) == RUNE_BOUNDARY_GO_SHA, "wrong authored rune-boundary input")
    source = work / "rune-boundary-input"
    emitted = work / "rune-boundary-emitted"
    source.mkdir()
    scaffold = f"module {RUNE_BOUNDARY_MODULE}\n\ngo 1.26.3\n".encode()
    (source / "go.mod").write_bytes(scaffold)
    (source / "main.go").write_bytes(RUNE_BOUNDARY_GO)
    (dest / "rune-boundary-main.go.source").write_bytes(RUNE_BOUNDARY_GO)
    (dest / "rune-boundary-scaffold.go.mod").write_bytes(scaffold)
    go_binary = work / "rune-boundary-go-binary"
    capture(["go", "build", "-p", "1", "-trimpath", "-buildvcs=false", "-o", go_binary, "."],
            source, host | {"GOFLAGS": HEAP_GO}, dest, "rune-boundary-go-build")
    try:
        baseline = capture([go_binary], work / "run", runner, dest, "rune-boundary-go", direct=True)
    finally:
        go_binary.unlink()
    require(baseline == RUNE_BOUNDARY_STDOUT, "stock Go boundary observations differ from the fixed oracle")
    capture([compiler, "translate", "--source", source, "--package", ".", "--out", emitted,
             "--tests", "omit", "--rust-layout", "legacy", "--postprocess", "none", "--append-profile", HEAP],
            source, host, dest, "rune-boundary-translate")
    archive = dest / "rust-rune-boundary"
    files = bounded_source_project(emitted)
    archive_project(archive, files)
    write_json(dest / "rune-boundary-frozen.json", [
        {"path": "/".join(p), "bytes": len(raw), "sha256": sha(raw)} for p, raw in sorted(files.items())])
    require(not repeat_payload(emitted) and read_project(archive) == files and
            (source / "main.go").read_bytes() == RUNE_BOUNDARY_GO and
            (source / "go.mod").read_bytes() == scaffold, "rune boundary source or snapshot changed")
    chain, aliases = rune_boundary_chain(files)
    shutil.rmtree(source)
    shutil.rmtree(emitted)
    require(not source.exists() and not emitted.exists(), "rune boundary build may only see frozen Rust")
    results = {}
    for profile in ("debug", "release"):
        label = "rune-boundary-rust-" + profile
        crate, target = work / (label + "-clone"), work / (label + "-target")
        archive_project(crate, files)
        require(read_project(crate) == files == read_project(archive) and not os.path.lexists(target),
                "rune boundary clone or fresh target changed")
        flags = ["--release"] if profile == "release" else []
        try:
            log = capture([cargo, "build", "--bin", "go2rust-output", "--offline", "--locked",
                           "--message-format=json", *flags], crate, env | {"CARGO_TARGET_DIR": str(target)},
                          dest, label + "-build")
        finally:
            require(read_project(crate) == files == read_project(archive), "rune boundary clone changed in build")
        exe, dep = rune_boundary_binary(log, target, profile, crate, files, chain, aliases)
        (dest / (label + ".rustc-dep-info")).write_bytes(dep)
        result = capture([exe], work / "run", runner, dest, label, direct=True)
        require(result == baseline and read_project(crate) == files == read_project(archive),
                "rune boundary result or evidence differs from verified Go")
        results[profile] = {"stdout_sha256": sha(result), "exit_status": 0, "actual_stderr_bytes": 0,
                            "rustc_dep_info_sha256": sha(dep)}
    return {"not_upstream_coverage": True, "source_sha256": RUNE_BOUNDARY_GO_SHA,
            "working_module_scaffold": sha(scaffold), "stdlib_sources": STD | RUNE_BOUNDARY_STD,
            "stdout_sha256": sha(baseline), "stdout_lines": len(baseline.splitlines()),
            "go_exit_status": 0, "go_actual_stderr_bytes": 0, "rust": results}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("compiler", type=Path)
    parser.add_argument("authenticated_upstream", type=Path)
    parser.add_argument("fresh_output", type=Path)
    parser.add_argument("private_work", type=Path)
    args = parser.parse_args()
    compiler, upstream = args.compiler.resolve(strict=True), args.authenticated_upstream.resolve(strict=True)
    dest, work = args.fresh_output.absolute(), args.private_work.absolute()
    require(dest != work and dest.parent == work.parent, "scratch and evidence must be disjoint siblings")
    dest.mkdir(mode=0o700)
    work.mkdir(mode=0o700)
    dest, work = dest.resolve(strict=True), work.resolve(strict=True)
    require(dest != work and dest.parent == work.parent, "canonical scratch/evidence not disjoint")
    for name in ("run", "tmp", "tools", "cargo-home", "empty-path"):
        (work / name).mkdir(mode=0o700)
    host = os.environ | {
        "GOENV": "off", "GOTOOLCHAIN": "local", "GOWORK": "off", "GOTELEMETRY": "off",
        "GOEXPERIMENT": "", "GOFLAGS": "", "GOPROXY": "off", "GOSUMDB": "off", "GOVCS": "*:off",
        "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0",
        "GOTMPDIR": str(work / "tmp"), "GO111MODULE": "on",
        "GIT_NO_LAZY_FETCH": "1", "GIT_TERMINAL_PROMPT": "0",
    }
    os.umask(0o077)
    go = run(["go", "version"], work, host).stdout.strip()
    require(go == b"go version go1.26.3 linux/amd64", "wrong Go toolchain")
    goroot = Path(run(["go", "env", "GOROOT"], work, host).stdout.decode().strip())
    require({p: sha((goroot / "src" / p).read_bytes()) for p in STD} == STD, "wrong Go stdlib sources")
    rust, runner = rust_env(work, host)
    cargo = work / "tools" / "cargo"
    require(run([cargo, "--version"], work, rust).stdout.startswith(b"cargo 1.93.1 ") and
            run([work / "tools" / "rustc", "--version"], work, rust).stdout.startswith(b"rustc 1.93.1 "),
            "wrong Rust tools")
    original = trusted_original(upstream, host)
    archive_go = dest / "go-original"
    archive_go.mkdir()
    for name, raw in original.items():
        (archive_go / name).write_bytes(raw)
    canonical = work / "gopath" / "src" / MODULE
    canonical.mkdir(parents=True)
    workspace = work / "go-translation-input"
    workspace.mkdir()
    for leaf, content in original.items():
        (canonical / leaf).write_bytes(content)
        (workspace / leaf).write_bytes(content)
    go_original(canonical, work, host | {"GO111MODULE": "off", "GOPATH": str(work / "gopath")}, dest)
    scaffold = f"module {MODULE}\n\ngo 1.26.3\n".encode()
    (workspace / "go.mod").write_bytes(scaffold)
    (dest / "translation-scaffold.go.mod").write_bytes(scaffold)
    translated = work / "emitted"
    translate = [
        compiler, "translate", "--source", workspace, "--package", ".", "--out", translated,
        "--tests", "unit-examples", "--rust-layout", "legacy", "--postprocess", "none", "--append-profile", HEAP,
    ]
    for test in sorted(OMIT):
        translate.extend(("--omit-unit-root", test))
    capture(translate, workspace, host, dest, "translate")
    archive = dest / "rust-original"
    frozen = freeze_emitted(translated, archive)
    inventory = [{"path": "/".join(p), "bytes": len(raw), "sha256": sha(raw)}
                 for p, raw in sorted(frozen.items())]
    write_json(dest / "frozen-generated.json", inventory)
    require(read_project(archive) == frozen and
            all((workspace / p).read_bytes() == (archive_go / p).read_bytes() == raw
                for p, raw in original.items()), "source or generated snapshot changed")
    chain, named, active_aliases = project_chain(frozen, original)
    shutil.rmtree(translated)
    shutil.rmtree(workspace)
    shutil.rmtree(canonical)
    require(not workspace.exists() and not canonical.exists() and not translated.exists(),
            "original Go source workspace still accessible to the intended native replay")
    outcome = [rust_primary(frozen, archive, chain, active_aliases, named, cargo, rust, runner, work, dest, profile)
               for profile in ("debug", "release")]
    diagnostic = not_original_quote_observer(frozen, archive, chain, active_aliases, cargo, rust, runner,
                                                host, work, dest)
    write_json(dest / "receipt.json", {
        "upstream_commit": COMMIT, "upstream_tree": TREE, "append_profile": HEAP,
        "compiler_sha256": sha(compiler.read_bytes()), "working_module_scaffold": sha(scaffold),
        "upstream_files": {p: {"sha256": sha(x), "git_blob": git_blob(x)} for p, x in original.items()},
        "roots": sorted(ROOTS), "omitted_units": sorted(OMIT), "omitted_benchmarks": sorted(BENCH),
        "stock_go_entire_files": True, "whole_original_suite": False,
        "dormant_benchmark_initializer": {"sha256": REPEAT_SHA, "bytes": REPEAT_BYTES,
            "rust_path": "/".join(REPEAT_FILE), "executed_benchmark_workload": False},
        "go_exit_status": 0, "go_actual_stderr_bytes": 0, "rust_primary": outcome,
        "observable_quote_helper_control": diagnostic,
        "generated": inventory,
    })
    print("Verified seven unchanged ordinary buffruneio units in Go and Go-free Rust debug/release; "
          "separate ordinary scalar-rune quote control matched Go.")
    boundary = not_original_rune_boundary(compiler, cargo, rust, runner, host, goroot, work, dest)
    write_json(dest / "rune-boundary-receipt.json", boundary)
    print("Separate authored buffered-rune boundary program matched Go in native Rust debug/release.")


if __name__ == "__main__":
    main()
