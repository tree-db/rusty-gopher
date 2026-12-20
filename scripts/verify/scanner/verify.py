#!/usr/bin/env python3
"""Pinned stock Scanner Example and native generated Scanner behavior."""
import argparse
import hashlib
import json
from pathlib import Path
import os
import shutil
import subprocess

HERE = Path(__file__).resolve().parent
EXAMPLE = "ExampleScanner_Bytes"
GO_SCAN = "67ad04ac41a859798cb26e112d52ac15ec2fb11b4948293e20c0f7983d029c0b"
GO_EXAMPLE = "6be5652e8a8b3e5de234a078f82aec40a6d992249b143331f071396995dfa163"
GO_SOURCE = "7d4f0c1c28dce2d27f7d74b974e5f4746818d716"
STDLIB_FEATURE = "bufio.Scanner (typed Reader and stock ScanLines/ScanBytes/ScanWords)"
EXPECT = b"true\nxy\nzy\n122\nlast\n\ntrue\nA\n\xff\ntrue 4096 false\ntrue 65535 false\ntrue 65535 false\nfalse 0 true\nfalse 0 true\n"
CONTROL_NAMES = {
    "scanner_control_shared_bytes_and_stable_text",
    "scanner_control_boundary_and_split",
    "scanner_control_partial_error_and_empty_reads",
}

def require(ok, message):
    if not ok:
        raise ValueError(message)

def sha(data):
    return hashlib.sha256(data).hexdigest()

def run(args, cwd, env, status=0, timeout=125):
    result = subprocess.run([str(a) for a in args], cwd=cwd, env=env,
                            capture_output=True, timeout=timeout)
    require(result.returncode == status,
            f"{args!r}: wanted exit {status}, got {result.returncode}\n"
            f"stdout={result.stdout[-4000:]!r}\nstderr={result.stderr[-4000:]!r}")
    return result

def cargo_program(cargo, cargo_args, base, env, is_test):
    results = run([cargo, *cargo_args, "--message-format=json"], base, env)
    matches = set()
    for line in results.stdout.splitlines():
        item = json.loads(line)
        if item.get("reason") == "compiler-artifact" and item.get("executable") and item["profile"]["test"] == is_test:
            matches.add(Path(item["executable"]).resolve(strict=True))
    require(len(matches) == 1, f"expected one built executable, found {matches}")
    return matches.pop()

def module(root, name, package=""):
    root.mkdir()
    (root / "go.mod").write_text(f"module example.invalid/{name}\n\ngo 1.26.3\n")
    if package:
        (root / "doc.go").write_text(f"package {package}\n")
    return root

def counterpart(out, go_name, sha256):
    manifest = json.loads((out / "go2rust-manifest.json").read_text())
    rows = [r for r in manifest["files"] if r["go"] == go_name]
    require(len(rows) == 1 and rows[0]["sha256"] == sha256, "original file identity lost")
    rel = Path(rows[0]["rust"])
    require(not rel.is_absolute() and ".." not in rel.parts and (out / rel).is_file(), "invalid Rust counterpart")

def translate(cli, source, dst, env, test_mode, *extra, status=0):
    return run([cli, "translate", "--source", source, "--package", ".",
                "--out", dst, "--tests", test_mode, "--postprocess", "none", *extra],
               source, env, status=status)

def main():
    args = argparse.ArgumentParser(description=__doc__)
    args.add_argument("compiler", type=Path)
    args.add_argument("fresh_output", type=Path)
    opts = args.parse_args()
    cli = opts.compiler.resolve(strict=True)
    dst = opts.fresh_output.absolute()
    dst.mkdir()
    for d in ("empty-path", "tmp"):
        (dst / d).mkdir()
    no_go = {"PATH": str(dst / "empty-path"), "LANG": "C", "HOME": str(dst), "RUST_BACKTRACE": "0"}
    require(shutil.which("go", path=no_go["PATH"]) is None, "unexpected Go on native runtime PATH")
    keep = {"GOENV":"off", "GOTOOLCHAIN":"local", "GOWORK":"off", "GOEXPERIMENT":"",
            "GOFLAGS":"", "GOPROXY":"off", "GOOS":"linux", "GOARCH":"amd64", "GOAMD64":"v1",
            "CGO_ENABLED":"0", "CARGO_NET_OFFLINE":"true", "CARGO_INCREMENTAL":"0",
            "CARGO_TARGET_DIR":str(dst / "target"), "GOTMPDIR":str(dst / "tmp")}
    env = os.environ | keep
    go = shutil.which("go", path=env["PATH"])
    cargo = shutil.which("cargo", path=env["PATH"])
    require(go and cargo, "pinned Go and Cargo must be installed")
    require(run([go, "version"], dst, env).stdout.strip() == b"go version go1.26.3 linux/amd64",
            "unexpected Go version")
    require(run(["rustc", "--version"], dst, env).stdout.startswith(b"rustc 1.93.1 "), "unexpected Rust version")
    require(run([cargo, "--version"], dst, env).stdout.startswith(b"cargo 1.93.1 "), "unexpected Cargo version")
    std = Path(run([go, "env", "GOROOT"], dst, env).stdout.decode().strip()) / "src" / "bufio"
    original = (std / "example_test.go").read_bytes()
    require(sha(original) == GO_EXAMPLE and sha((std / "scan.go").read_bytes()) == GO_SCAN, "stock Go bytes drifted")
    require(hashlib.sha1(b"blob "+str(len(original)).encode()+b"\x00"+original).hexdigest() == GO_SOURCE, "stock example blob drifted")

    source = module(dst / "example-input", "rg-scanner-stock-examples", "bufio")
    (source / "example_test.go").write_bytes(original)
    go_example = run([go, "test", "-p", "2", "-run", f"^{EXAMPLE}$", "-v", "."], source, env)
    require(f"--- PASS: {EXAMPLE} ".encode() in go_example.stdout, "stock Go example did not run")
    example = dst / "example-generated"
    translate(cli, source, example, env, "examples", "--example-root", EXAMPLE)
    counterpart(example, "example_test.go", GO_EXAMPLE)
    selection = json.loads((example / "go2rust-test-selection.json").read_text())
    admitted = [row["name"] for row in selection["roots"] if row["selected"]]
    require(admitted == [EXAMPLE], f"unexpected stock roots: {admitted}")
    doc_only = [r for r in selection.get("omitted_example_helpers", [])
                if r["name"] == "ExampleScanner_lines" and r["kind"] == "example-doc-only"]
    require(len(doc_only) == 1 and not doc_only[0]["selected"] and doc_only[0]["go"] == "example_test.go",
            "unchanged docs-only scanner sibling was not accounted for")
    require(b"func ExampleScanner_lines()" in (source / "example_test.go").read_bytes(),
            "original docs-only sibling was removed before translation")
    require(all(b"examplescanner_lines" not in b.lower() and b"example_scanner_lines" not in b.lower()
                for b in (r.read_bytes() for r in (example / "src").rglob("*.rs"))),
            "docs-only scanner sibling still emitted Rust")
    require(STDLIB_FEATURE in json.loads((example / "go2rust-stdlib-adapters.json").read_text())["provided"],
            "could not verify stock root used general Scanner backend")

    # A genuine reference retains the documented sibling and every live
    # use of its os alias. Compile the altered Go package but never execute
    # its deliberate os.Stdin-reading example.
    live_source = module(dst / "example-live-doc-input", "rg-scanner-live-doc-example", "bufio")
    stem = b"func ExampleScanner_Bytes() {"
    require(original.count(stem) == 1, "unchanged selected Example marker drifted")
    (live_source / "example_test.go").write_bytes(
        original.replace(stem, stem + b"\n\tExampleScanner_lines()", 1))
    run([go, "test", "-p", "2", "-run", "^$", "."], live_source, env)
    live_denied = dst / "live-doc-must-not-exist"
    live_err = translate(cli, live_source, live_denied, env, "examples", "--example-root", EXAMPLE, status=2)
    require(not live_denied.exists() and b"unsupported import os" in live_err.stderr,
            "live unproved OS use was pruned or admitted")

    control = module(dst / "probe-input", "rg-scanner-controlled")
    source_bytes = (HERE / "probe.go.txt").read_bytes()
    (control / "main.go").write_bytes(source_bytes)
    go_native = dst / "go-native"
    run([go, "build", "-p", "2", "-o", go_native, "."], control, env)
    reference = run([go_native], dst, no_go)
    require((reference.stdout, reference.stderr) == (EXPECT, b""), "pinned Go Scanner behavior differed")
    probe = dst / "probe-generated"
    translate(cli, control, probe, env, "omit")
    counterpart(probe, "main.go", sha(source_bytes))

    # Hold every other source byte fixed across this typed boundary.
    # Putting a separate helper calling ScanLines ahead of main would
    # first exercise unsupported standalone ScanLines, not Scanner.Split.
    direct_source = b"""package main
import ("bufio"; "strings")
func main() {
    s := bufio.NewScanner(strings.NewReader("x"))
    s.Split(bufio.ScanLines)
    s.Scan()
}
"""
    stock_split = b"    s.Split(bufio.ScanLines)"
    custom_split = b"    s.Split(func(data []byte, atEOF bool) (int, []byte, error) { return len(data), nil, nil })"
    require(direct_source.count(stock_split) == 1, "ambiguous Scanner.Split control")
    direct = module(dst / "direct-split-input", "rg-scanner-direct-split")
    (direct / "main.go").write_bytes(direct_source)
    direct_output = dst / "direct-split-generated"
    translate(cli, direct, direct_output, env, "omit")
    counterpart(direct_output, "main.go", sha(direct_source))

    refused = module(dst / "refused-input", "rg-scanner-custom-split")
    negative_source = direct_source.replace(stock_split, custom_split, 1)
    (refused / "main.go").write_bytes(negative_source)
    run([go, "build", "-p", "2", "-o", dst / "go-valid-refusal", "."], refused, env)
    denied = dst / "must-not-exist"
    diagnostic = translate(cli, refused, denied, env, "omit", status=2)
    expect_line = negative_source.splitlines().index(custom_split) + 1
    expected = ("unsupported", "main.go", expect_line,
                "requires direct stock bufio.ScanLines, bufio.ScanBytes or bufio.ScanWords")
    try:
        detail = json.loads(diagnostic.stderr)
        actual = tuple(detail.get(k) for k in ("code", "path", "line", "detail"))
    except (ValueError, AttributeError):
        actual = None
    require(not denied.exists() and actual == expected,
            f"wrong custom-split refusal: wanted {expected!r}; got {actual!r}; "
            f"output_exists={denied.exists()}; stdout={diagnostic.stdout[-4000:]!r}; "
            f"stderr={diagnostic.stderr[-4000:]!r}")

    native = {}
    for profile in ("debug", "release"):
        flag = ["--release"] if profile == "release" else []
        stock = cargo_program(cargo, ["test", "--no-run", "--offline", "--locked", *flag], example, env, True)
        listed = run([stock, "--list", "--format", "terse"], dst, no_go).stdout.decode().splitlines()
        tests = [line[:-6] for line in listed if line.endswith(": test")]
        controls = [name for name in tests if name.rsplit("::",1)[-1] in CONTROL_NAMES]
        original_tests = [name for name in tests if "examplescanner_bytes" in name.lower()
                          or "example_scanner_bytes" in name.lower()]
        require(len(controls) == 3 and len(original_tests) == 1, f"unexpected native tests: {tests}")
        for name in original_tests + controls:
            row = run([stock, "--exact", name, "--test-threads=1"], dst, no_go)
            require(b"1 passed; 0 failed" in row.stdout, f"native test did not run: {name}")
        program = cargo_program(cargo, ["build", "--offline", "--locked", *flag], probe, env, False)
        tested = run([program], dst, no_go)
        require((tested.stdout, tested.stderr) == (reference.stdout, reference.stderr), f"{profile}: probe bytes differ")
        native[profile] = {"stock":original_tests[0], "pure_runtime_controls":len(controls),
                           "controlled_rows":len(tested.stdout.splitlines()), "stdout_sha256":sha(tested.stdout)}
    receipt = {"scope":"One unchanged stock Example on general typed Scanner; not full bufio package",
               "go_example":EXAMPLE, "source_sha256":GO_EXAMPLE, "source_blob":GO_SOURCE,
               "native":native, "compiler_sha256":sha(cli.read_bytes()), "custom_split_refused":True,
               "unreferenced_doc_example_omitted":True, "referenced_doc_example_os_refused":True}
    (dst / "receipt.json").write_text(json.dumps(receipt, sort_keys=True, indent=2)+"\n")
    print(json.dumps(receipt, sort_keys=True))

if __name__ == "__main__":
    main()
