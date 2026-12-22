#!/usr/bin/env python3
"""Qualify stock io.ExampleSeeker_Seek and a separate signed/tagged/fan-out witness."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import subprocess

SHARED = runpy.run_path(str(Path(__file__).resolve().with_name("verify-stock-io-section-reader-copy.py")))
require, run, sha, module = (SHARED[k] for k in ("require", "run", "sha", "module"))
capture = SHARED["capture"]
STD_PROOF = runpy.run_path(str(Path(__file__).resolve().with_name("verify-buffruneio-original.py")))
lexical_linked_inputs, regular_dep_info = (
    STD_PROOF[k] for k in ("lexical_linked_inputs", "DEP_INFO"))
read_project, archive_project = (SHARED[k] for k in ("read_project", "archive_project"))
PINS = {
    "io/example_test.go": "9699c87bc2a292f5fe70a3e864a769846d686a1a11dfb7adf7f6a9d726e551bf",
    "io/io.go": "3945d328a9072e4f5970b7d4bc0eb834eec29fd22889a1ed9f3fb76ad41c3274",
    "strings/reader.go": "cceec92b1c65a8b3b2b5fc2991ea0a54b1bf6c5fb75981de5fa91c7b2dadbb6d",
    "testing/run_example.go": "eb8b54a7ebab3c437dd5ac67b56fdb4ee11ac2aa6796f5a8ce362730f276ad38"
}
STOCK_BLOB = "818020e9dec6dd1b11456d996f123403b8b9bcdf"
STOCK_ROOT = "ExampleSeeker_Seek"
CONTROL_ROOT = "Example_closedStringSeekCursor"
HEAP = "go1.26.3-linux-amd64-v1-heap"
GO_HEAP = "-gcflags=all=-d=variablemakethreshold=0"
STOCK_CAPTURE = b"io.Reader stream to be read\nread"
CONTROL_CAPTURE = "start 1 true é 2 true\npast 8589934592 true 8589934593 true\neof 0 true 0 true\nat 3 true A 1 true\n猫z| 4 true\nend 7 true\ninvalid 0 strings.Reader.Seek: invalid whence 7 true\nnegative 0 strings.Reader.Seek: negative position 7 true\nnamed true named seek marker\nfanout 1 true 5 true 6 true\nleft é猫é猫\nright é猫".encode()
CONTROL = r"""package bounded_test

import (
	"fmt"
	"io"
	"os"
	"strings"
)

type seekWitnessError int64

func (e seekWitnessError) Error() string { return "named seek marker" }

func Example_closedStringSeekCursor() {
	r := strings.NewReader("Aé猫z")
	first, firstErr := r.Seek(1, io.SeekStart)
	part := make([]byte, 2)
	n, readErr := r.Read(part)
	taken := string(part)
	fmt.Println("start", first, firstErr == nil, taken, n, readErr == nil)

	past, pastErr := r.Seek(1<<33, io.SeekStart)
	none, eofErr := r.Read(make([]byte, 2))
	atEnd := eofErr == io.EOF
	empty, emptyErr := io.Copy(os.Stdout, r)
	current, currentErr := r.Seek(1, io.SeekCurrent)
	fmt.Println("past", past, pastErr == nil, current, currentErr == nil)
	fmt.Println("eof", none, atEnd, empty, emptyErr == nil)

	near, nearErr := r.Seek(-4, io.SeekEnd)
	peek := make([]byte, 1)
	each, atErr := r.ReadAt(peek, 0)
	head := string(peek)
	fmt.Println("at", near, nearErr == nil, head, each, atErr == nil)
	copied, copyErr := io.Copy(os.Stdout, r)
	fmt.Println("|", copied, copyErr == nil)
	end, endErr := r.Seek(0, io.SeekCurrent)
	fmt.Println("end", end, endErr == nil)

	badPos, badErr := r.Seek(0, 99)
	badText := badErr.Error()
	afterBad, afterBadErr := r.Seek(0, io.SeekCurrent)
	fmt.Println("invalid", badPos, badText, afterBad, afterBadErr == nil)

	negPos, negErr := r.Seek(-8, io.SeekCurrent)
	negText := negErr.Error()
	afterNeg, afterNegErr := r.Seek(0, io.SeekCurrent)
	fmt.Println("negative", negPos, negText, afterNeg, afterNegErr == nil)

	named := seekWitnessError(7)
	direct := named.Error()
	var boxed error = named
	namedText := boxed.Error()
	fmt.Println("named", direct == namedText, namedText)

	var left strings.Builder
	var right strings.Builder
	fan := io.MultiWriter(&left, &right, &left)
	source := strings.NewReader("xé猫")
	fanStart, fanStartErr := source.Seek(1, io.SeekStart)
	fanN, fanErr := io.Copy(fan, source)
	fanEnd, fanEndErr := source.Seek(0, io.SeekCurrent)
	fmt.Println("fanout", fanStart, fanStartErr == nil, fanN, fanErr == nil, fanEnd, fanEndErr == nil)
	leftOut := left.String()
	rightOut := right.String()
	fmt.Println("left", leftOut)
	fmt.Println("right", rightOut)

	// Output:
	// start 1 true é 2 true
	// past 8589934592 true 8589934593 true
	// eof 0 true 0 true
	// at 3 true A 1 true
	// 猫z| 4 true
	// end 7 true
	// invalid 0 strings.Reader.Seek: invalid whence 7 true
	// negative 0 strings.Reader.Seek: negative position 7 true
	// named true named seek marker
	// fanout 1 true 5 true 6 true
	// left é猫é猫
	// right é猫
}
""".encode()




# A two-result Seek is forwarded as the sole argument to first. Its side call
# still competes with the earlier division in sink's surrounding argument list.
ORDER_SOURCE = b"""package main

import "strings"

func side() int64 { panic("seek-side") }
func first(pos int64, err error) int64 { return pos }
func sink(x int, y int64) {}

func main() {
	z := 0
	r := strings.NewReader("abc")
	sink(1/z, first(r.Seek(side(), 0)))
}
"""
ORDER_DIAGNOSTIC = {
    "code": "unsupported", "path": "main.go", "line": 12, "column": 7,
    "detail": "separate buffered I/O or Unicode adapter operands that mix calls with a possible trap",
}


def prove_seek_order(compiler, host, runner, dest, work):
    src = module(work / "order-input", "closed-string-reader-seek-order")
    generated, binary = work / "order-refused", work / "order-go"
    (src / "main.go").write_bytes(ORDER_SOURCE)
    (dest / "order-main.go.source").write_bytes(ORDER_SOURCE)
    capture(["go", "build", "-p", "1", "-o", binary, "."], src, host, dest, "go-order-compile")

    def observe(command, cwd, env, tag):
        result = subprocess.run([str(a) for a in command], cwd=cwd, env=env,
                                capture_output=True, timeout=110)
        for suffix, raw in (("stdout", result.stdout), ("stderr", result.stderr),
                            ("exit-status", f"{result.returncode}\n".encode())):
            (dest / f"{tag}.{suffix}").write_bytes(raw)
        return result

    oracle = observe([binary], work / "run", runner, "go-order")
    require(oracle.returncode == 2 and not oracle.stdout and oracle.stderr.startswith(b"panic: seek-side\n"),
            "pinned Go did not reach the Seek argument call first")
    binary.unlink()
    lowered = observe([compiler, "translate", "--source", src, "--package", ".", "--tests", "omit",
                       "--rust-layout", "legacy", "--postprocess", "none", "--out", generated],
                      work, host, "translate-order")
    require(lowered.returncode == 2 and not lowered.stdout and not os.path.lexists(generated) and
            json.loads(lowered.stderr) == ORDER_DIAGNOSTIC,
            "outer Seek argument order must refuse before creating Rust files")
    return {"source_sha256": sha(ORDER_SOURCE), "go_exit": 2, "translate_exit": 2,
            "generated": False, "diagnostic": ORDER_DIAGNOSTIC}


HELPER_ORDER = {
    "transitive": b"""package main

import "strings"

func side() int64 { panic("seek-side") }
func first(pos int64, err error) int64 { return pos }
func sink(x int, y int64) {}
func seekLeaf() int64 {
	r := strings.NewReader("abc")
	return first(r.Seek(side(), 0))
}
func helper() int64 { return seekLeaf() }

func main() {
	z := 0
	sink(1/z, helper())
}
""",
    "recursive": b"""package main

import "strings"

func side() int64 { panic("seek-side") }
func first(pos int64, err error) int64 { return pos }
func sink(x int, y int64) {}
func seekLeaf() int64 {
	r := strings.NewReader("abc")
	return first(r.Seek(side(), 0))
}
func helper(depth int) int64 {
	if depth > 0 { return hop(depth - 1) }
	return seekLeaf()
}
func hop(depth int) int64 { return helper(depth) }

func main() {
	z := 0
	sink(1/z, helper(1))
}
""",
    "opaque": b"""package main

import "strings"

func side() int64 { panic("seek-side") }
func first(pos int64, err error) int64 { return pos }
func sink(x int, y int64) {}
func seekLeaf() int64 {
	r := strings.NewReader("abc")
	return first(r.Seek(side(), 0))
}
type callback func(int) int64
func call(f callback) int64 { return f(0) }
func opaque(n int) int64 { return seekLeaf() }

func main() {
	z := 0
	var f callback = opaque
	sink(1/z, call(f))
}
""",
    "detached": b"""package main

import "strings"

func side() int64 { return 2 }
func first(pos int64, err error) int64 { return pos }
func sink(x int, y int64) {}
func seekLeaf() int64 {
	r := strings.NewReader("abc")
	return first(r.Seek(side(), 0))
}
func helper() int64 { return seekLeaf() }

func main() {
	pos := helper()
	println(pos)
}
""",
    "unrelated-stock": b"""package main

import "strings"

func detached() int64 {
	r := strings.NewReader("abc")
	pos, err := r.Seek(1, 0)
	if err != nil { panic("detached seek failed") }
	return pos
}
func sink(n int, r *strings.Reader) {
	b := make([]byte, 1)
	count, err := r.ReadAt(b, 0)
	if n != 1 || count != 1 || err != nil || b[0] != 120 { panic("unexpected constructor") }
}

func readerOnly() int {
	r := strings.NewReader("abc")
	b := make([]byte, 1)
	n, err := r.Read(b)
	if n != 1 || err != nil || b[0] != 97 { panic("Read changed") }
	n, err = r.ReadAt(b, 2)
	if n != 1 || err != nil || b[0] != 99 { panic("ReadAt changed") }
	n, err = r.Read(b)
	if n != 1 || err != nil || b[0] != 98 { panic("ReadAt moved the cursor") }
	return n
}
func checkCount(a, b int) {
	if a != 1 || b != 1 { panic("unexpected count") }
}
func main() {
	if detached() != 1 { panic("unexpected position") }
	z := 1
	sink(1/z, strings.NewReader("x"))
	checkCount(1/z, readerOnly())
}
""",
}

def prove_helper_order(compiler, host, rust, runner, cargo, dest, work):
    records = {}
    for label, source in HELPER_ORDER.items():
        prefix = "helper-" + label
        src = module(work / (prefix + "-input"), "closed-seek-" + label)
        binary, output = work / (prefix + "-go"), work / (prefix + "-rust")
        (src / "main.go").write_bytes(source)
        (dest / (prefix + ".go.source")).write_bytes(source)
        run(["go", "build", "-p", "1", "-o", binary, "."], src, host)

        def observe(command, cwd, env, stage):
            p = subprocess.run([str(a) for a in command], cwd=cwd, env=env, capture_output=True, timeout=110)
            for suffix, raw in (("stdout", p.stdout), ("stderr", p.stderr), ("exit-status", f"{p.returncode}\n".encode())):
                (dest / f"{prefix}-{stage}.{suffix}").write_bytes(raw)
            return p

        reference = observe([binary], work / "run", runner, "go")
        binary.unlink()
        command = [compiler, "translate", "--source", src, "--package", ".", "--tests", "omit",
                   "--rust-layout", "legacy", "--postprocess", "none", "--out", output]
        if label not in ("detached", "unrelated-stock"):
            require(reference.returncode == 2 and not reference.stdout and reference.stderr.startswith(b"panic: seek-side\n"),
                    prefix + ": stock Go did not call through to Seek before the division")
            failure = observe(command, work, host, "translate")
            [line] = [i for i, row in enumerate(source.splitlines(), 1) if b"sink(1/z" in row]
            diagnostic = ORDER_DIAGNOSTIC | {"line": line}
            require(failure.returncode == 2 and not failure.stdout and not os.path.lexists(output)
                    and json.loads(failure.stderr) == diagnostic, prefix + ": expected atomic enclosing-order refusal")
            records[label] = {"source_sha256": sha(source), "generated": False, "diagnostic": diagnostic}
            continue
        expected = (0, b"", b"2\n" if label == "detached" else b"")
        require((reference.returncode, reference.stdout, reference.stderr) == expected,
                prefix + ": Go did not execute the independent successful caller")
        run(command, work, host)
        row = json.loads((output / "go2rust-manifest.json").read_bytes())["files"]
        require(len(row) == 1 and row[0]["sha256"] == sha(source), prefix + ": mapped source changed")
        for profile in ("debug", "release"):
            args = ["--release"] if profile == "release" else []
            run([cargo, "build", "--locked", "--offline", *args], output, rust)
            result = observe([output / "target" / profile / "go2rust-output"], work / "run", runner, profile)
            require((result.returncode, result.stdout, result.stderr) == expected,
                    prefix + ": Rust result differs in " + profile)
        records[label] = {"source_sha256": sha(source), "profiles": ["debug", "release"], "stderr": expected[2].decode()}
    return records


STARTUP_ORDER_HEADER = b"""package main

import "strings"

type cell struct { n int }
var anchor = &cell{n: 7}

"""
STARTUP_ORDER = {
    "trap": STARTUP_ORDER_HEADER + b"""func zero() int { return 0 }
func combine(a int, b int64) int64 { return int64(a) + b }
func seekHelper() int64 {
	r := strings.NewReader("abc")
	println("seek-call")
	pos, err := r.Seek(1, 0)
	if err != nil { return -1 }
	return pos
}
var _ = combine(1/zero(), seekHelper())
func main() { println(anchor.n) }
""",
    "tuple": STARTUP_ORDER_HEADER + b"""func zero() int { return 0 }
func combine(a int, b int64) int64 { return int64(a) + b }
func seekHelper() int64 {
	r := strings.NewReader("abc")
	println("seek-call")
	pos, err := r.Seek(1, 0)
	if err != nil { return -1 }
	return pos
}
func pair(a int,b int64) (int,int64) { return a,b }
var a,b = pair(1/zero(), seekHelper())
func main() { println(anchor.n) }
""",
    "receiver": b"""package main
import "strings"
type cell struct { n int }
var anchor = &cell{n: 7}
func zero() int { return 0 }
func combine(a,b int) int { return a+b }
func normalize(n int, err error) int { if err!=nil { return -1 }; return n }
func seekReceiver() *strings.Reader {
	r := strings.NewReader("abc")
	println("seek-call")
	pos, err := r.Seek(1,0)
	if err != nil || pos != 1 { return nil }
	return r
}
var _ = combine(1/zero(), normalize(seekReceiver().ReadAt(make([]byte, 1), 0)))
func main() { println(anchor.n) }
""",
    "safe": STARTUP_ORDER_HEADER + b"""func one() int { return 1 }
func combine(a, b int) int { return a+b }
func detached() int64 {
	r := strings.NewReader("abc")
	pos, err := r.Seek(1, 0)
	if err != nil { return -1 }
	return pos
}
func readAtOnly() int {
	r := strings.NewReader("abc")
	b := make([]byte, 1)
	n, err := r.ReadAt(b, 2)
	if n != 1 || err != nil || b[0] != 99 { return -1 }
	return n
}
var result = combine(1/one(), readAtOnly())
func main() { got := detached(); n := anchor.n; val := result; println(n, val, got) }
""",
    "ordered": STARTUP_ORDER_HEADER + b"""func zero() int { println("first-call"); return 4 }
func combine(a int, b int64) int64 { return int64(a) + b }
func seekHelper() int64 {
	r := strings.NewReader("abc")
	println("seek-call")
	pos, err := r.Seek(1, 0)
	if err != nil { return -1 }
	return pos
}
var result = combine(zero(), seekHelper())
func main() { n := anchor.n; got := result; println(n, got) }
""",
}


def prove_closed_init_order(compiler, host, rust, runner, cargo, work):
    # Keep these authored process logs in scratch, not in the bounded
    # original Example inventory; the final receipt records their exact
    # input hashes, statuses and successful byte comparisons separately.
    evidence = work / "closed-init-evidence"
    evidence.mkdir()
    records = {}
    for label, source in STARTUP_ORDER.items():
        src = module(work / ("init-" + label + "-input"), "init-seek-order")
        binary = work / ("init-" + label + "-go")
        output = work / ("init-" + label + "-rust")
        (src / "main.go").write_bytes(source)
        run(["go", "build", "-p", "1", "-o", binary, "."], src, host)

        def observe(command, cwd, env, tag):
            p = subprocess.run([str(a) for a in command], cwd=cwd, env=env, capture_output=True, timeout=110)
            for suffix, raw in (("stdout", p.stdout), ("stderr", p.stderr), ("exit-status", f"{p.returncode}\n".encode())):
                (evidence / f"{label}-{tag}.{suffix}").write_bytes(raw)
            return p

        native = observe([binary], work / "run", runner, "go")
        binary.unlink()
        command = [compiler, "translate", "--source", src, "--package", ".", "--tests", "omit",
                   "--rust-layout", "legacy", "--closed-package-init", "--postprocess", "none", "--out", output]
        if label not in ("safe", "ordered"):
            need_lines = b"seek-call\npanic: runtime error: integer divide by zero\n"
            require(native.returncode == 2 and not native.stdout and native.stderr.startswith(need_lines),
                    label + ": Go must execute Seek before the division traps")
            failure = observe(command, work, host, "translate")
            [line] = [i for i, text in enumerate(source.splitlines(), 1) if b"1/zero()" in text]
            column = source.splitlines()[line - 1].index(b"1/zero()") + 1
            expected = ORDER_DIAGNOSTIC | {"line": line, "column": column}
            require(failure.returncode == 2 and not failure.stdout and not os.path.lexists(output) and
                    json.loads(failure.stderr) == expected, label + ": no atomic initializer order refusal")
            records[label] = {"source_sha256": sha(source), "go_exit": 2,
                              "go_first_line": "seek-call", "translate_exit": 2,
                              "generated": False, "diagnostic": expected}
            continue

        stderr = b"7 2 1\n" if label == "safe" else b"first-call\nseek-call\n7 5\n"
        expected = (0, b"", stderr)
        require((native.returncode, native.stdout, native.stderr) == expected,
                label + ": successful startup reference changed")
        run(command, work, host)
        rows = json.loads((output / "go2rust-manifest.json").read_bytes())["files"]
        require(len(rows) == 1 and rows[0]["sha256"] == sha(source), label + ": mapped startup input changed")
        for profile in ("debug", "release"):
            flags = ["--release"] if profile == "release" else []
            run([cargo, "build", "--locked", "--offline", *flags], output, rust)
            observed = observe([output / "target" / profile / "go2rust-output"], work / "run", runner, profile)
            require((observed.returncode, observed.stdout, observed.stderr) == expected,
                    label + ": generated " + profile + " startup result changed")
        records[label] = {"source_sha256": sha(source), "profiles": ["debug", "release"],
                          "go_exit": 0, "stderr": stderr.decode()}
    return records

def rust_env(dest, host):
    sysroot = Path(run(["rustc", "--print", "sysroot"], dest, host).stdout.decode().strip())
    for name in ("cargo", "rustc", "rustdoc"):
        (dest / "tools" / name).symlink_to((sysroot / "bin" / name).resolve(strict=True))
    for name in ("cc", "gcc", "as", "ar", "ld"):
        binary = shutil.which(name)
        require(binary is not None, f"missing linker tool: {name}")
        (dest / "tools" / name).symlink_to(Path(binary).resolve(strict=True))
    env = {
        "PATH": str(dest / "tools"), "HOME": str(dest / "run"), "LANG": "C",
        "TMPDIR": str(dest / "tmp"), "CARGO_HOME": str(dest / "cargo-home"),
        "CARGO_NET_OFFLINE": "true", "CARGO_BUILD_JOBS": "1",
        "CARGO_INCREMENTAL": "0", "CARGO_PROFILE_DEV_DEBUG": "0",
    }
    runner = env | {"PATH": str(dest / "empty-path")}
    require(not shutil.which("go", path=env["PATH"]) and not shutil.which("go", path=runner["PATH"]),
            "Go must not be on either protected Rust tool path")
    return env, runner


def prove_legacy_chain(frozen, manifest, mapped, label, package_name, root):
    """Prove the source/computed module path of this exact native test."""
    require(frozen[("Cargo.toml",)] == (b'[package]\nname = "go2rust-output"\nversion = "0.0.0"\n'
                                        b'edition = "2021"\npublish = false\n'),
            f"{label}: unexpected Cargo target manifest")
    require(("src", "main.rs") not in frozen, f"{label}: legacy test may not have an alternate executable")
    module_name = f"example.invalid/closed-string-reader-seek-{label}"
    external = f"{module_name}_test [{module_name}.test]"
    rows = {row["go"]: row for row in manifest["files"]}
    require(set(rows) == {"doc.go", "example_test.go"} and len(manifest["files"]) == 2
            and manifest.get("test_only_packages", []) == [external],
            f"{label}: expected only the authenticated external test and inert package scaffold")
    empty_leaf_header = b"// Generated by go2rust. Do not edit.\n"
    declared_groups, aliases = {}, {}
    test_group = qualified = None
    for name, row in rows.items():
        is_test = name == "example_test.go"
        pkg = external if is_test else module_name
        leaf_path = Path("src/ported", name.removesuffix(".go") + ".rs")
        require(row["package"] == pkg and row["rust"] == leaf_path.as_posix()
                and row["role"] == ("test" if is_test else "production"),
                f"{label}: physical counterpart not in the exact generated package")
        group_name, leaf_name = "p_" + sha(pkg.encode())[:16], "f_" + sha(name.encode())[:16]
        group_path = Path("src/groups", group_name, "mod.rs")
        gate = "#[cfg(test)] " if is_test else ""
        declared_groups[f'{gate}#[path="groups/{group_name}/mod.rs"] pub mod {group_name};'.encode()] = group_path
        expected_group = f'{gate}#[path="../../{leaf_path.relative_to("src").as_posix()}"] mod {leaf_name};\n'.encode()
        aliases[group_path.parent.as_posix() + "/../../" + leaf_path.relative_to("src").as_posix()] = leaf_path.parts
        tagged_author = is_test and label == "control"
        if tagged_author:
            error_method = "_g_scalar_" + b"seekWitnessError".hex() + "_" + b"Error".hex()
            expected_group += f"{gate}pub use {leaf_name}::{{g_seekWitnessError,{error_method}}};\n".encode()
        require(frozen[group_path.parts] == expected_group,
                f"{label}: active group does not point to the exact mapped Rust leaf")
        if is_test:
            test_body = frozen[leaf_path.parts]
            test_entry = f"#[test]\nfn g_{root}() {{\n".encode()
            if tagged_author:
                require(test_body.startswith(empty_leaf_header) and test_body.count(test_entry) == 1
                        and b"pub fn " + error_method.encode() + b"(" in test_body,
                        f"{label}: authored named Error renderer or exact test missing from mapped leaf")
            else:
                require(test_body.startswith(empty_leaf_header + test_entry),
                        f"{label}: unchanged stock test function not present in exact mapped leaf")
            require(mapped == leaf_path, f"{label}: wrong physically mapped test")
            test_group = group_path
            qualified = f"{group_name}::{leaf_name}::g_{root}"
        else:
            require(row["sha256"] == sha(f"package {package_name}\n".encode())
                    and frozen[leaf_path.parts] == empty_leaf_header,
                    f"{label}: ordinary library scaffold was not inert or exact")

    entry = Path("src/lib.rs")
    header, *decls = [line for line in frozen[entry.parts].splitlines() if line]
    capture_decl = b"#[cfg(test)] mod go_example;"
    header_expected = (b"#![allow(dead_code, unused_parens, unused_labels, non_snake_case, "
                       b"non_upper_case_globals, unreachable_code)]")
    needed = {capture_decl, b"pub mod go_io;", b"pub mod go_slice;", b"pub mod go_string;"}
    if label == "control":
        needed.add(b"pub mod go_error;")
    else:
        require(b"pub mod go_error;" not in decls, f"{label}: stock case no longer proves the plain error ABI")
    require(header == header_expected and len(decls) == len(set(decls))
            and (set(declared_groups) | needed) <= set(decls),
            f"{label}: exact library entry did not open the active test group and runtime")
    for line in set(decls) - set(declared_groups) - {capture_decl}:
        other = re.fullmatch(rb"(?:pub(?:\(crate\))? )?mod (go_[a-z0-9_]+);", line)
        require(other and ("src", other[1].decode() + ".rs") in frozen,
                f"{label}: unrelated entry code or unavailable runtime module")
    require(test_group is not None and qualified is not None, f"{label}: missing active test module")
    chain = (entry, test_group, mapped, Path("src/go_io.rs"), Path("src/go_example.rs"),
             Path("src/go_slice.rs"), Path("src/go_string.rs"))
    if label == "control":
        chain += (Path("src/go_error.rs"),)
    return chain, qualified, aliases


def exact_linked_test(log, target, profile, crate, frozen, chain, aliases):
    events = [json.loads(line) for line in log.splitlines() if line]
    require([row["success"] for row in events if row["reason"] == "build-finished"] == [True],
            "string Reader Seek build did not finish successfully exactly once")
    found = [row for row in events if row["reason"] == "compiler-artifact" and row.get("executable")]
    require(len(found) == 1, "expected one actual native test executable")
    row = found[0]
    exe = Path(row["executable"])
    require(row["fresh"] is False and row["profile"]["test"] is True and
            row["target"]["kind"] == ["lib"] and row["target"]["src_path"] == str(crate / chain[0]) and
            row["manifest_path"] == str(crate / "Cargo.toml") and
            exe.parent == target / profile / "deps" and re.fullmatch(r"go2rust_output-[0-9a-f]+", exe.name) and
            exe.is_file() and not exe.is_symlink() and exe.resolve(strict=True) == exe,
            "native test executable has no exact frozen source linkage")
    raw = regular_dep_info(exe.with_suffix(".d"))
    lexical_linked_inputs(raw, exe, frozen, aliases, {p.parts for p in chain})
    return exe, raw


def go_selected(cwd, env, work, evidence, label, pkg, root, output_label):
    binary = work / "run" / f"{label}.go-test"
    capture(["go", "test", "-c", "-p", "1", "-o", binary, pkg],
            cwd, env, evidence, f"{label}-compile")
    require(binary.is_file() and not binary.is_symlink(), f"{label}: no exact compiled Go test binary")
    try:
        report = capture([binary, "-test.count=1", f"-test.run=^{root}$", "-test.v"],
                         work / "run", env, evidence, output_label, direct=True)
    finally:
        binary.unlink()
    require(re.findall(rb"(?m)^=== RUN   (\S+)$", report) == [root.encode()]
            and re.findall(rb"(?m)^--- PASS: (\S+) \(", report) == [root.encode()],
            f"{label}: exact native Go root did not pass")
    return report


def prove(label, pkg, root, source, expected, compiler, host, cargo, rust, runner, dest, work):
    leaf_name = "example_test.go"
    (dest / f"{label}-example_test.go.source").write_bytes(source)
    cwd = module(work / f"{label}-input", f"closed-string-reader-seek-{label}", pkg)
    leaf = cwd / leaf_name
    leaf.write_bytes(source)
    go_selected(cwd, host | {"GOFLAGS": GO_HEAP}, work, dest, f"go-{label}", ".", root, f"go-{label}-selected")

    out = work / f"{label}-rust"
    capture([compiler, "translate", "--source", cwd, "--package", ".", "--out", out,
             "--tests", "examples", "--rust-layout", "legacy", "--postprocess", "none",
             "--example-root", root, "--append-profile", HEAP],
            cwd, host, dest, f"translate-{label}")
    frozen = read_project(out)
    snapshot = dest / f"{label}-generated"
    archive_project(snapshot, frozen)
    require(read_project(snapshot) == frozen, f"{label}: retained snapshot differs from emitted bytes")
    inventory = [{"path": "/".join(parts), "bytes": len(raw), "sha256": sha(raw)}
                 for parts, raw in sorted(frozen.items())]
    (dest / f"{label}-generated.json").write_text(json.dumps(inventory, indent=2, sort_keys=True) + "\n")
    manifest = json.loads(frozen[("go2rust-manifest.json",)])
    entries = manifest["files"]
    match = [r for r in entries if r["go"] == leaf_name]
    require(len(match) == 1 and match[0]["role"] == "test" and match[0]["sha256"] == sha(source),
            f"{label}: lost physical untouched test identity")
    row = match[0]
    mapped = Path(row["rust"])
    require(not mapped.is_absolute() and ".." not in mapped.parts and mapped.parts[:1] == ("src",)
            and mapped.as_posix() == row["rust"] and mapped.suffix == ".rs" and mapped.parts in frozen,
            f"{label}: invalid mapped Rust test path")
    source_chain, qualified, aliases = prove_legacy_chain(frozen, manifest, mapped, label, pkg, root)
    chain_receipt = {"qualified_root": qualified,
                     "source_sha256": {p.as_posix(): sha(frozen[p.parts]) for p in source_chain}}
    (dest / f"{label}-source-chain.json").write_text(json.dumps(chain_receipt, indent=2, sort_keys=True) + "\n")
    body = frozen[mapped.parts]
    expectations = re.findall(rb"(?m)^[ \t]*\},[ \t]*&\[([0-9,\s]+)\]\);[ \t]*$", body)
    require(len(expectations) == 1 and
            bytes(int(part) for part in expectations[0].split(b",") if part.strip()) == expected,
            f"{label}: physical counterpart's test capture expectation differs")
    selection = json.loads(frozen[("go2rust-test-selection.json",)])
    require([(r["kind"], r["name"], r["go"]) for r in selection["roots"] if r["selected"]]
            == [("example", root, leaf_name)], f"{label}: narrowed proof lost the exact selected original")
    provided = json.loads(frozen[("go2rust-stdlib-adapters.json",)])["provided"]
    runtime = frozen[("src", "go_io.rs")]
    seeks = 2 if label == "stock" else 11
    require("strings.Reader.Seek (exact direct method with live signed cursor)" in provided
            and "io.Copy (strings.Reader WriterTo to captured Example stdout)" in provided
            and body.count(b".seek(") == seeks
            and body.count(b".copy_to_captured_example_stdout()") == 2
            and body.count(b".read(") == (0 if label == "stock" else 2)
            and body.count(b".read_at(") == (0 if label == "stock" else 1)
            and b"1 => s.pos.wrapping_add(offset)" in runtime
            and b"s.pos = absolute;" in runtime
            and b"if self.pos >= self.data.len() as i64 {" in runtime,
            f"{label}: missing direct Seek, live signed cursor, or expected Reader/Capture dispatch")
    errors = (b"strings.Reader.Seek: invalid whence", b"strings.Reader.Seek: negative position")
    if label == "control":
        named_runtime = frozen[("src", "go_error.rs")]
        require(b"pub type GError = crate::go_error::GoError;" in runtime
                and b"seekWitnessError" in named_runtime and b"crate::go_error::new_int(" in body
                and body.count(b".copy_from(&(") == 1
                and all(b'crate::go_error::new_text(Str::new(b"' + msg + b'"))' in runtime for msg in errors),
                f"{label}: missing real tagged error construction or concrete post-seek fan-out")
    else:
        require(b"pub type GError = Option<Rc<Str>>;" in runtime
                and all(b'Some(Rc::new(Str::new(b"' + msg + b'")))' in runtime for msg in errors),
                f"{label}: missing unchanged stock plain ABI")
    require(leaf.read_bytes() == source and (dest / f"{label}-example_test.go.source").read_bytes() == source,
            f"{label}: exact Go input or its named source evidence changed")
    shutil.rmtree(out)
    shutil.rmtree(cwd)
    require(not cwd.exists() and not out.exists(), f"{label}: original Go/translation working tree remains")

    native = {}
    for profile in ("debug", "release"):
        prefix = f"rust-{label}-{profile}"
        workspace = work / f"{prefix}-verified-rust"
        target = work / f"{prefix}-target"
        archive_project(workspace, frozen)
        require(not target.exists() and not target.is_symlink(),
                f"{prefix}: expected a fresh disjoint Cargo target")
        require(read_project(workspace) == frozen and read_project(snapshot) == frozen,
                f"{prefix}: fresh clone/retained snapshot does not match")
        flags = ["--release"] if profile == "release" else []
        try:
            build = capture([cargo, "test", "--no-run", "--lib", "--offline", "--locked",
                             "--message-format=json", *flags], workspace,
                            rust | {"CARGO_TARGET_DIR": str(target)}, dest, prefix + "-compile")
        finally:
            require(read_project(workspace) == frozen and read_project(snapshot) == frozen,
                    f"{prefix}: compiling changed archived or compiled source bytes")
        exe, dep = exact_linked_test(build, target, profile, workspace, frozen, source_chain, aliases)
        (dest / f"{prefix}.rustc-dep-info").write_bytes(dep)
        listing = capture([exe, "--list", "--format", "terse"], work / "run", runner, dest,
                          prefix + "-listing", direct=True).decode().splitlines()
        named = [line for line in listing if line.endswith(": test") or line.endswith(": benchmark")]
        other = [line for line in listing if line and line not in named]
        require(len(named) == 1 and named[0].endswith(": test")
                and other in ([], ["1 test, 0 benchmarks"]),
                f"{prefix}: expected one full native libtest root and no benches")
        actual = named[0][:-6]
        require(actual == qualified, f"{prefix}: full selected Rust test name differs from physical chain")
        out = capture([exe, "--exact", qualified, "--nocapture", "--test-threads", "1"],
                      work / "run", runner, dest, prefix, direct=True)
        require(b"1 passed; 0 failed" in out
                and re.findall(rb"(?m)^test (.+) \.\.\. ok$", out) == [qualified.encode()],
                f"{prefix}: the single mapped Rust Example did not pass its capture")
        require(read_project(workspace) == frozen and read_project(snapshot) == frozen,
                f"{prefix}: running changed archived or compiled source")
        native[profile] = {"root": actual, "run_stream_prefix": prefix, "compile_stream_prefix": prefix + "-compile",
                           "rustc_dep_info_file": prefix + ".rustc-dep-info", "rustc_dep_info_sha256": sha(dep),
                           "fresh_private_clone_for_profile": True, "exit_status": 0, "stderr_bytes": 0}
    return {"root": root, "original": label == "stock", "source_sha256": sha(source),
            "go_selected": {"run_stream_prefix": f"go-{label}-selected", "compile_stream_prefix": f"go-{label}-compile",
                            "exit_status": 0, "stderr_bytes": 0},
            "physical_test": {"row": row, "rust_sha256": sha(body)},
            "native": native, "files": entries, "generated_snapshot": inventory, "required_source_chain": chain_receipt,
            "expected_capture": expected.decode(), "expected_capture_sha256": sha(expected)}


def main():
    arg = argparse.ArgumentParser(description=__doc__)
    arg.add_argument("compiler", type=Path)
    arg.add_argument("fresh_output", type=Path)
    arg.add_argument("private_work", type=Path)
    opts = arg.parse_args()
    compiler = opts.compiler.resolve(strict=True)
    dest, work = opts.fresh_output.absolute(), opts.private_work.absolute()
    require(dest != work and dest.parent == work.parent,
            "fresh evidence and scratch must be disjoint sibling paths")
    dest.mkdir(mode=0o700)
    work.mkdir(mode=0o700)
    dest, work = dest.resolve(strict=True), work.resolve(strict=True)
    require(dest != work and dest.parent == work.parent,
            "real proof and scratch roots must be disjoint siblings")
    for name in ("run", "tmp", "tools", "cargo-home", "empty-path"):
        (work / name).mkdir(mode=0o700)
    host = os.environ | {
        "GOENV": "off", "GOTOOLCHAIN": "local", "GOWORK": "off", "GOTELEMETRY": "off",
        "GOEXPERIMENT": "", "GOFLAGS": "", "GOPROXY": "off", "GOSUMDB": "off", "GOVCS": "*:off",
        "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0",
        "GOTMPDIR": str(work / "tmp"),
    }
    versions = {tool: run([tool, "version" if tool == "go" else "--version"], work, host).stdout.decode().strip()
                for tool in ("go", "rustc")}
    require(versions["go"] == "go version go1.26.3 linux/amd64"
            and versions["rustc"].startswith("rustc 1.93.1 "), "unexpected Go or Rust toolchain")
    rust, runner = rust_env(work, host)
    cargo = work / "tools" / "cargo"
    versions["cargo"] = run([cargo, "--version"], work, rust).stdout.decode().strip()
    require(versions["cargo"].startswith("cargo 1.93.1 "), "unpinned Cargo")
    goroot = Path(run(["go", "env", "GOROOT"], work, host).stdout.decode().strip())
    original_sources = {file: (goroot / "src" / file).read_bytes() for file in PINS}
    require({file: sha(raw) for file, raw in original_sources.items()} == PINS,
            "actual Go strings.Reader, io.Seek origins, or capture source differs from pinned toolchain")
    original = original_sources["io/example_test.go"]
    blob = hashlib.sha1(f"blob {len(original)}\0".encode() + original).hexdigest()
    require(blob == STOCK_BLOB and len(original) == 5668, "not exact original Go file")
    license_bytes = (goroot / "LICENSE").read_bytes()
    require(sha(license_bytes) == SHARED["LICENSE_SHA256"], "stock Go BSD notice differs")
    (dest / "LICENSE-Go-Website").write_bytes(license_bytes)

    go_selected(work, host | {"GOFLAGS": GO_HEAP}, work, dest, "go-stock-canonical", "io",
                STOCK_ROOT, "go-stock-canonical")
    examples = {}
    for label, pkg, root, source, expected in (
        ("stock", "io", STOCK_ROOT, original, STOCK_CAPTURE),
        ("control", "bounded", CONTROL_ROOT, CONTROL, CONTROL_CAPTURE),
    ):
        examples[label] = prove(label, pkg, root, source, expected, compiler, host, cargo, rust, runner, dest, work)
    order = prove_seek_order(compiler, host, runner, dest, work)
    helpers = prove_helper_order(compiler, host, rust, runner, cargo, dest, work)
    startup = prove_closed_init_order(compiler, host, rust, runner, cargo, work)
    suite = {
        "compiler_sha256": sha(compiler.read_bytes()), "stock_original_blob": blob,
        "stock_donor_commit": SHARED["STOCK_DONOR"], "stock_sources": PINS, "tools": versions,
        "claim": "One unchanged stock io.ExampleSeeker_Seek in the plain ABI; the separately authored Unicode, cursor, named errors and duplicate fan-out witness uses the tagged ABI and is not upstream coverage.",
        "control_sha256": sha(CONTROL), "go_bsd_notice_sha256": SHARED["LICENSE_SHA256"],
        "go_gcflags": GO_HEAP, "append_profile": HEAP,
        "canonical_go_original": {"run_stream_prefix": "go-stock-canonical",
                                  "compile_stream_prefix": "go-stock-canonical-compile",
                                  "exit_status": 0, "stderr_bytes": 0},
        "output_scope": "Each Example checks its own stock-normalized capture; raw process stdout is the test report.",
        "examples": examples, "separate_order_refusal": order, "helper_order": helpers, "closed_init_order": startup,
    }
    (dest / "receipt.json").write_text(json.dumps(suite, indent=2, sort_keys=True) + "\n")
    print(json.dumps(suite, sort_keys=True))


if __name__ == "__main__":
    main()
