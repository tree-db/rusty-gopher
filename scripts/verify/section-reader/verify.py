#!/usr/bin/env python3
"""Qualify the untouched Go SectionReader examples and ordinary Size observation."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import shutil

HERE = Path(__file__).resolve().parent
BASE = runpy.run_path(str(HERE.parent / "scanner" / "verify.py"))
require, run, sha = BASE["require"], BASE["run"], BASE["sha"]
module, translate, counterpart = BASE["module"], BASE["translate"], BASE["counterpart"]
cargo_program = BASE["cargo_program"]
ROOTS = ("ExampleSectionReader_Read", "ExampleSectionReader_ReadAt", "ExampleSectionReader_Size")
ORIGINAL = "9699c87bc2a292f5fe70a3e864a769846d686a1a11dfb7adf7f6a9d726e551bf"
BLOB = "818020e9dec6dd1b11456d996f123403b8b9bcdf"
TRACE = b"4\n1 c true 4\n1 d true 4\n1 d true 4\n2 4\n0\n5\n"


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("compiler", type=Path)
    ap.add_argument("fresh_output", type=Path)
    args = ap.parse_args()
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
    require(shutil.which("go", path=no_go["PATH"]) is None, "Go in native build or runtime PATH")
    cargo = out / "tools" / "cargo"
    require(run([cargo, "--version"], out, no_go).stdout.startswith(b"cargo 1.93.1 "),
            "unexpected Cargo version")

    std = Path(run(["go", "env", "GOROOT"], out, env).stdout.decode().strip()) / "src" / "io"
    original = (std / "example_test.go").read_bytes()
    require(sha(original) == ORIGINAL and
            hashlib.sha1(b"blob " + str(len(original)).encode() + b"\0" + original).hexdigest() == BLOB,
            "full stock example file drifted")
    source = module(out / "io-input", "rg-io-section-examples", "io")
    (source / "example_test.go").write_bytes(original)
    pattern = "^(" + "|".join(ROOTS) + ")$"
    for label, selection in (("canonical", "io"), ("selected-file", ".")):
        result = run(["go", "test", "-count=1", "-p", "1", "-run", pattern, "-v", selection], source, env)
        passed = re.findall(rb"^--- PASS: (\S+) ", result.stdout, flags=re.MULTILINE)
        require(len(passed) == len(ROOTS) and set(passed) == {name.encode() for name in ROOTS}
                and result.stderr == b"", f"missing untouched Go examples: {passed}")
        (out / f"go-{label}.log").write_bytes(result.stdout)
    examples = out / "io-generated"
    selected = [part for name in ROOTS for part in ("--example-root", name)]
    translate(cli, source, examples, env, "examples", *selected)
    counterpart(examples, "example_test.go", ORIGINAL)
    meta = json.loads((examples / "go2rust-test-selection.json").read_text())
    supplied = [row["name"] for row in meta["roots"] if row["selected"]]
    require(len(supplied) == len(ROOTS) and set(supplied) == set(ROOTS), f"wrong retained examples: {supplied}")

    controls = module(out / "ordinary-input", "rg-io-section-size-observation")
    fixture = (HERE / "ordinary.go.txt").read_bytes()
    (controls / "main.go").write_bytes(fixture)
    go_exe = out / "go-ordinary"
    run(["go", "build", "-p", "1", "-o", go_exe, "."], controls, env)
    oracle = run([go_exe], out / "run", no_go)
    require((oracle.stdout, oracle.stderr) == (TRACE, b""), "ordinary Go observation differs")
    (out / "go-ordinary.stdout").write_bytes(oracle.stdout)
    generated = out / "ordinary-generated"
    translate(cli, controls, generated, env, "omit")
    counterpart(generated, "main.go", sha(fixture))
    source.rename(out / "io-source-evidence")
    controls.rename(out / "ordinary-source-evidence")

    receipts = {}
    for mode in ("debug", "release"):
        flags = ["--release"] if mode == "release" else []
        exe = cargo_program(cargo, ["test", "--no-run", "--offline", "--locked", *flags], examples, no_go, True)
        listed = run([exe, "--list", "--format", "terse"], out / "run", no_go).stdout.decode().splitlines()
        passed = []
        for root in ROOTS:
            names = [row[:-6] for row in listed if row.endswith(": test") and
                     row[:-6].rsplit("::", 1)[-1].lower() == ("g_" + root).lower()]
            require(len(names) == 1, f"{mode}: original example {root} absent/ambiguous: {listed}")
            test = run([exe, "--exact", names[0], "--test-threads=1"], out / "run", no_go)
            require(b"1 passed; 0 failed" in test.stdout and not test.stderr, f"{mode}: example failed: {root}")
            (out / f"rust-{mode}-{root}.log").write_bytes(test.stdout)
            passed.append(root)
        proof = cargo_program(cargo, ["build", "--offline", "--locked", *flags], generated, no_go, False)
        actual = run([proof], out / "run", no_go)
        require((actual.stdout, actual.stderr) == (oracle.stdout, oracle.stderr), f"{mode}: normal SectionReader trace differs")
        (out / f"rust-{mode}-ordinary.stdout").write_bytes(actual.stdout)
        receipts[mode] = {"original_examples": passed, "ordinary_rows": len(actual.stdout.splitlines()),
                          "ordinary_stdout_sha256": sha(actual.stdout)}
    report = {"original_file_sha256": ORIGINAL, "compiler_sha256": sha(cli.read_bytes()),
              "new_original_example": ROOTS[-1], "native": receipts}
    (out / "receipt.json").write_text(json.dumps(report, sort_keys=True, indent=2) + "\n")
    print(json.dumps(report, sort_keys=True))


if __name__ == "__main__":
    main()

