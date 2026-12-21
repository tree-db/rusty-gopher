#!/usr/bin/env python3
"""Replay the unchanged stock word scanner and normal in-memory chunk behavior."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import runpy
import shutil

HERE = Path(__file__).resolve().parent
BASE = runpy.run_path(str(HERE / "verify.py"))
require, run, sha = BASE["require"], BASE["run"], BASE["sha"]
module, translate, counterpart = BASE["module"], BASE["translate"], BASE["counterpart"]
cargo_program = BASE["cargo_program"]
ROOTS = ("ExampleScanner_Bytes", "ExampleScanner_words")
WORD = ROOTS[1]
STDERR_EXAMPLE = "Example_stderrValue"
PROFILE = "go1.26.3-linux-amd64-v1-heap"


def verify_effectful_stderr_argument(cli, out, env, stderr_fixture):
    direct = (b'\tmarker = io.EOF\n\tfmt.Fprintln(os.Stderr, "marker:", marker)\n'
              b'\tfmt.Println(s.Text())\n\t// Output: ready')
    require(stderr_fixture.count(direct) == 1, "ordinary stderr witness drifted")
    effectful = (b'\tpayload := []string{s.Text()}\n\tmarker = io.EOF\n'
                 b'\tfmt.Fprintln(os.Stderr, "marker:", observeMarker(marker, payload))\n'
                 b'\tfmt.Println(payload[0])\n\t// Output: observed')
    mutated = stderr_fixture.replace(direct, effectful, 1) + (
        b'\nfunc observeMarker(e error, payload []string) error {\n'
        b'\tpayload[0] = "observed"\n\treturn e\n}\n'
    )
    source = module(out / "stderr-effectful-input", "rg-scanner-stderr-effectful", "stderrprobe")
    (source / "stderr_test.go").write_bytes(mutated)
    # Compile only. Never run this Example or execute observeMarker.
    run(["go", "test", "-p", "1", "-c", "-o", out / "go-stderr-effectful-compile-only", "."], source, env)
    denied = out / "stderr-effectful-must-not-exist"
    refusal = translate(cli, source, denied, env, "examples", "--example-root", STDERR_EXAMPLE, status=2)
    detail = json.loads(refusal.stderr)
    expected = ("unsupported", "stderr_test.go", mutated.splitlines().index(b'\t"os"') + 1,
                2, "unsupported import os")
    observed = tuple(detail.get(key) for key in ("code", "path", "line", "column", "detail"))
    require(observed == expected and not denied.exists() and not denied.is_symlink(),
            f"effectful stderr argument not refused by the exact import check: {observed}")
    (out / "stderr-effectful-refusal.json").write_bytes(refusal.stderr)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("compiler", type=Path)
    parser.add_argument("fresh_output", type=Path)
    args = parser.parse_args()
    cli = args.compiler.resolve(strict=True)
    out = args.fresh_output.absolute()
    out.mkdir()
    for name in ("tmp", "run", "tools", "cargo-home"):
        (out / name).mkdir()
    env = os.environ | {
        "GOENV": "off", "GOTOOLCHAIN": "local", "GOWORK": "off", "GOEXPERIMENT": "",
        "GOFLAGS": "", "GOPROXY": "off", "GOSUMDB": "off", "GOTELEMETRY": "off",
        "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0",
        "GOTMPDIR": str(out / "tmp"),
    }
    require(run(["go", "version"], out, env).stdout.strip() == b"go version go1.26.3 linux/amd64",
            "unexpected Go version")
    require(run(["rustc", "--version"], out, env).stdout.startswith(b"rustc 1.93.1 "),
            "unexpected Rust version")
    sys_bin = Path(run(["rustc", "--print", "sysroot"], out, env).stdout.decode().strip()) / "bin"
    for name in ("cargo", "rustc", "rustdoc"):
        (out / "tools" / name).symlink_to((sys_bin / name).resolve(strict=True))
    for name in ("gcc", "cc", "ld", "as", "ar"):
        (out / "tools" / name).symlink_to(Path(shutil.which(name)).resolve(strict=True))
    no_go = {
        "PATH": str(out / "tools"), "HOME": str(out / "run"), "LANG": "C",
        "TMPDIR": str(out / "tmp"), "CARGO_HOME": str(out / "cargo-home"),
        "CARGO_TARGET_DIR": str(out / "target"), "CARGO_NET_OFFLINE": "true",
        "CARGO_BUILD_JOBS": "1", "CARGO_INCREMENTAL": "0", "CARGO_PROFILE_DEV_DEBUG": "0",
    }
    require(shutil.which("go", path=no_go["PATH"]) is None, "unexpected Go in native Rust build or runtime")
    cargo = out / "tools" / "cargo"
    require(run([cargo, "--version"], out, no_go).stdout.startswith(b"cargo 1.93.1 "),
            "unexpected Cargo version")
    std = Path(run(["go", "env", "GOROOT"], out, env).stdout.decode().strip()) / "src" / "bufio"
    original = (std / "example_test.go").read_bytes()
    require(sha(original) == BASE["GO_EXAMPLE"] and sha((std / "scan.go").read_bytes()) == BASE["GO_SCAN"],
            "original stock source bytes drifted")
    require(hashlib.sha1(b"blob " + str(len(original)).encode() + b"\0" + original).hexdigest() == BASE["GO_SOURCE"],
            "stock example blob drifted")
    package = module(out / "example-input", "rg-scanner-words-original", "bufio")
    (package / "example_test.go").write_bytes(original)
    for target, selected in (("canonical", "bufio"), ("named", ".")):
        trace = run(["go", "test", "-p", "1", "-count=1", "-run", f"^{WORD}$", "-v", selected], package, env)
        require(f"--- PASS: {WORD} ".encode() in trace.stdout and trace.stderr == b"", "original Go target did not pass")
        (out / f"go-{target}.log").write_bytes(trace.stdout)
    sample = out / "example-generated"
    choose = [word for name in ROOTS for word in ("--example-root", name)]
    translate(cli, package, sample, env, "examples", *choose)
    counterpart(sample, "example_test.go", BASE["GO_EXAMPLE"])
    selected = json.loads((sample / "go2rust-test-selection.json").read_text())
    names = [x["name"] for x in selected["roots"] if x["selected"]]
    require(len(names) == len(ROOTS) and set(names) == set(ROOTS), f"wrong selected example roots: {names}")
    lowered = b"\n".join(p.read_bytes() for p in (sample / "src").rglob("*.rs") if p.name != "go_io.rs")
    require(b".set_word_split()" in lowered, "unchanged example never called native ScanWords")
    raw_prefix = b"&[" + b"".join(f"{b},".encode() for b in b"reading input:") + b"]"
    require(b"std::io::stderr()" in lowered and b"let _rg_error" in lowered and
            (b"reading input:" in lowered or raw_prefix in lowered), "original exact stderr call was removed")

    source = module(out / "control-input", "rg-scanner-words-valid")
    contents = (HERE / "words.go.txt").read_bytes()
    (source / "main.go").write_bytes(contents)
    go_ref = out / "go-control"
    run(["go", "build", "-p", "1", "-gcflags=all=-d=variablemakethreshold=0", "-o", go_ref, "."], source, env)
    reference = run([go_ref], out / "run", no_go)
    require(not reference.stderr and len(reference.stdout.splitlines()) == 120 and
            reference.stdout.endswith(b"red Red   Red 14\n"), "normal Go control did not exercise expected rows")
    (out / "go-control.stdout").write_bytes(reference.stdout)
    controlled = out / "control-generated"
    translate(cli, source, controlled, env, "omit", "--append-profile", PROFILE)
    counterpart(controlled, "main.go", sha(contents))
    package.rename(out / "example-source-evidence")
    source.rename(out / "control-source-evidence")

    stderr_src = module(out / "stderr-input", "rg-scanner-stderr-value", "stderrprobe")
    stderr_fixture = (HERE / "stderr-value.go.txt").read_bytes()
    (stderr_src / "stderr_test.go").write_bytes(stderr_fixture)
    go_stderr = out / "go-stderr-example"
    run(["go", "test", "-p", "1", "-c", "-o", go_stderr, "."], stderr_src, env)
    reference_stderr = run([go_stderr, "-test.run", f"^{STDERR_EXAMPLE}$", "-test.v"], out / "run", no_go)
    require(f"--- PASS: {STDERR_EXAMPLE} ".encode() in reference_stderr.stdout and
            reference_stderr.stderr == b"marker: <nil>\nmarker: EOF\n", "Go stderr value example differed")
    (out / "go-stderr-example.stderr").write_bytes(reference_stderr.stderr)
    stderr_rust = out / "stderr-generated"
    translate(cli, stderr_src, stderr_rust, env, "examples", "--example-root", STDERR_EXAMPLE)
    counterpart(stderr_rust, "stderr_test.go", sha(stderr_fixture))
    stderr_src.rename(out / "stderr-source-evidence")

    verify_effectful_stderr_argument(cli, out, env, stderr_fixture)

    results = {}
    for mode in ("debug", "release"):
        flags = ["--release"] if mode == "release" else []
        test = cargo_program(cargo, ["test", "--no-run", "--offline", "--locked", *flags], sample, no_go, True)
        listed = run([test, "--list", "--format", "terse"], out / "run", no_go).stdout.decode().splitlines()
        expected, passed = ["examplescanner_bytes", "examplescanner_words"], []
        for target in expected:
            rows = [row[:-6] for row in listed if row.endswith(": test") and
                    target in row[:-6].lower().replace("example_scanner", "examplescanner")]
            require(len(rows) == 1, f"{mode}: can't find {target} in {listed}")
            proof = run([test, "--exact", rows[0], "--test-threads=1"], out / "run", no_go)
            require(b"1 passed; 0 failed" in proof.stdout and not proof.stderr, f"{mode}: original failed: {target}")
            passed.append(rows[0])
            (out / f"rust-{mode}-{target}.log").write_bytes(proof.stdout)
        exe = cargo_program(cargo, ["build", "--offline", "--locked", *flags], controlled, no_go, False)
        checked = run([exe], out / "run", no_go)
        require((checked.stdout, checked.stderr) == (reference.stdout, reference.stderr), f"{mode}: control stdout or stderr differs")
        results[mode] = {"examples_passed": passed, "normal_rows": len(checked.stdout.splitlines()),
                         "normal_stdout_sha256": sha(checked.stdout)}
        (out / f"rust-{mode}-control.stdout").write_bytes(checked.stdout)

        stderr_exe = cargo_program(cargo, ["test", "--no-run", "--offline", "--locked", *flags], stderr_rust, no_go, True)
        stderr_tests = run([stderr_exe, "--list", "--format", "terse"], out / "run", no_go).stdout.decode().splitlines()
        wanted_name = STDERR_EXAMPLE.replace("_", "").lower()
        stderr_names = [row[:-6] for row in stderr_tests if row.endswith(": test") and
                        wanted_name in row[:-6].rsplit("::", 1)[-1].replace("_", "").lower()]
        require(len(stderr_names) == 1, f"{mode}: can't locate {STDERR_EXAMPLE}: {stderr_tests}")
        stderr_run = run([stderr_exe, "--exact", stderr_names[0], "--test-threads=1", "--nocapture"], out / "run", no_go)
        require(b"1 passed; 0 failed" in stderr_run.stdout and stderr_run.stderr == reference_stderr.stderr,
                f"{mode}: stderr value example mismatch: {stderr_run.stderr!r}")
        (out / f"rust-{mode}-stderr-example.stderr").write_bytes(stderr_run.stderr)
        results[mode]["stderr_example_sha256"] = sha(stderr_run.stderr)

    receipt = {"new_original_example": WORD, "unchanged_original_sha256": BASE["GO_EXAMPLE"],
               "compiler_sha256": sha(cli.read_bytes()), "scope": "One added stock bufio example, not the full bufio package",
               "native": results, "effectful_stderr_argument_refused_without_execution": True}
    (out / "receipt.json").write_text(json.dumps(receipt, sort_keys=True, indent=2) + "\n")
    print(json.dumps(receipt, sort_keys=True))


if __name__ == "__main__":
    main()

