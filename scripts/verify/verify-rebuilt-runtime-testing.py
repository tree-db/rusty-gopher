#!/usr/bin/env python3
"""Exercise the rebuilt runtime/testing boundary on unchanged stock tests."""

import argparse
from collections import Counter
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import shlex
import shutil
import subprocess
import sys
import tempfile


PROFILE = "go1.26.3-linux-amd64-v1-heap"
FEATURE = "external-rebuilt-runtime-testing"
OWNER = "math/bits"
SUFFIX = f" [{OWNER}.test]"


def go_proxy():
    """Modify only the compiler's real mixed Go export listing."""
    go = os.environ["RG_REBUILT_REAL_GO"]
    args = sys.argv[1:]
    if args[0] != "list" or not {"-export", "-test"}.issubset(args):
        os.execv(go, [go, *args])
    raw = subprocess.check_output([go, *args], text=True)
    decoder = json.JSONDecoder()
    rows = []
    rest = raw.lstrip()
    while rest:
        row, end = decoder.raw_decode(rest)
        rows.append(row)
        rest = rest[end:].lstrip()

    control = os.environ["RG_REBUILT_CONTROL"]
    if control in ("ordinary-runtime", "ordinary-testing", "pair-runtime", "pair-testing"):
        path = control.split("-", 1)[1]
        row = next(row for row in rows if row["ImportPath"] == path + SUFFIX)
        flags = [flag for flag in args if flag.startswith("-gcflags=")]
        plain = json.loads(subprocess.check_output([go, "list", "-export", "-json", *flags, path]))
        assert plain["BuildID"] != row["BuildID"] and plain["Export"] != row["Export"]
        row["Export"] = plain["Export"]
        if control.startswith("pair-"):
            row["BuildID"] = plain["BuildID"]
    elif control == "changed-definition":
        row = next(row for row in rows if row["ImportPath"] == "runtime" + SUFFIX)
        # Leave the real SDK cache untouched. Preserve both the listing
        # and embedded build ID, but change the exported data in our copy.
        copy = Path(sys.argv[0]).parent / "changed.a"
        archive = bytearray(Path(row["Export"]).read_bytes())
        assert archive[8:24].rstrip() == b"__.PKGDEF"
        size = int(archive[56:66])
        assert size > 256 and row["BuildID"].encode() in archive[68:68+size]
        archive[68 + size - 1] ^= 1
        copy.write_bytes(archive)
        row["Export"] = str(copy)
    elif control in ("missing-build-id", "missing-export"):
        row = next(row for row in rows if row["ImportPath"] == "runtime" + SUFFIX)
        del row["BuildID" if control == "missing-build-id" else "Export"]
    elif control == "ordinary-testing-edge":
        row = next(row for row in rows if row["ImportPath"] == "testing" + SUFFIX)
        assert row["ImportMap"].pop("runtime") == "runtime" + SUFFIX
        row["Imports"][row["Imports"].index("runtime" + SUFFIX)] = "runtime"
    else:
        raise AssertionError(f"unexpected Go export control {control}")
    for row in rows:
        print(json.dumps(row))


def refuse(command, env, code, detail, path="", line=0, column=0):
    result = subprocess.run(command, env=env, text=True, capture_output=True, check=False)
    observed = json.loads(result.stderr)
    expected = {"code": code, "path": path, "line": line, "column": column, "detail": detail}
    if result.returncode != 2 or result.stdout or observed != expected or Path(command[-1]).exists():
        raise AssertionError((command, result.returncode, result.stdout, observed, expected))
    print(f"{shlex.join(map(str, command))}\nexit 2 {result.stderr.strip()}", flush=True)


def original_sources(stock):
    return {file.name: hashlib.sha256(file.read_bytes()).hexdigest() for file in (stock / OWNER).glob("*.go")}


def original_command(compiler, stock):
    return [compiler, "translate", "--source", stock, "--stock-stdlib", "--package", f"./{OWNER}",
            "--tests", "unit-examples", "--append-profile", PROFILE, "--postprocess", "none", "--out"]


def replay_original(compiler, stock, output, go, env, rust_env):
    helpers = runpy.run_path(str(Path(__file__).with_name("verify-external-unit-sizeof.py")))
    run = helpers["run"]
    assert run(["rustc", "--version"], env).stdout.split()[1] == "1.93.1"
    assert run(["cargo", "--version"], env).stdout.split()[1] == "1.93.1"
    run([*original_command(compiler, stock), output], env)

    native_env = dict(env, GOFLAGS="-gcflags=all=-d=variablemakethreshold=0")
    native = run([go, "test", "-p", "1", "-count=1", "-v", "-run", "^(Test|Example)", OWNER], native_env)
    print(native.stdout, end="")
    # Go and Rust each check the examples' captured output against their
    # original Output comments. The unchanged roots have no other stdout.
    go_root = r"^=== RUN   (\w+)\n--- PASS: \1 \([^\n]+\)$"
    expected = Counter(re.findall(go_root, native.stdout, re.MULTILINE))
    assert len(expected) == 62 and sum(expected.values()) == 62, expected
    assert sum(name.startswith("Test") for name in expected) == 26, expected
    assert sum(name.startswith("Example") for name in expected) == 36, expected
    go_summary = re.sub(go_root, "", native.stdout, flags=re.MULTILINE).strip()
    assert re.fullmatch(r"PASS\nok +\tmath/bits\t[0-9.]+s", go_summary), go_summary
    for flags in ([], ["--release"]):
        rust = run(["cargo", "test", "--lib", "--offline", "--locked", *flags,
                    "--", "--nocapture", "--test-threads=1"], rust_env, cwd=output)
        print(rust.stdout, end="")
        rust_root = r"^test \S+::g_(\w+) \.\.\. ok\n"
        observed = Counter(re.findall(rust_root, rust.stdout, re.MULTILINE))
        assert observed == expected, (expected - observed, observed - expected)
        rust_summary = re.sub(rust_root, "", rust.stdout, flags=re.MULTILINE).strip()
        assert re.fullmatch(r"running 62 tests\n\ntest result: ok\. 62 passed; 0 failed; 0 ignored; 0 measured; "
                            r"0 filtered out; finished in [0-9.]+s", rust_summary), rust_summary


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("compiler", type=lambda value: Path(value).resolve(strict=True))
    args = parser.parse_args()
    env = os.environ.copy()
    for name in ("GOFLAGS", "GOEXPERIMENT", "GODEBUG", "GOCOMPILEDEBUG"):
        env.pop(name, None)
    env.update(GOENV="off", GOWORK="off", GOTOOLCHAIN="local", GOPROXY="off", GOSUMDB="off",
               GOOS="linux", GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0", GOMAXPROCS="1")
    go = shutil.which("go")
    if not go:
        raise SystemExit("Go 1.26.3 is required")
    assert subprocess.check_output([go, "version"], env=env, text=True).split()[2:] == ["go1.26.3", "linux/amd64"]
    stock = Path(subprocess.check_output([go, "env", "GOROOT"], env=env, text=True).strip()).resolve() / "src"
    before = original_sources(stock)
    assert before
    with tempfile.TemporaryDirectory(prefix="rg-rebuilt-graph-") as temp:
        work = Path(temp)
        helpers = runpy.run_path(str(Path(__file__).with_name("verify-external-unit-sizeof.py")))
        rust_env = helpers["rust_environment"](work, env)
        replay_original(args.compiler, stock, work / "original", go, env, rust_env)
        argv = original_command(args.compiler, stock)

        proxy = work / "go"
        proxy.write_bytes(Path(__file__).read_bytes())
        proxy.chmod(0o700)
        controls = {
            "ordinary-runtime": "missing or mismatched Go build ID for rebuilt export: runtime" + SUFFIX,
            "ordinary-testing": "missing or mismatched Go build ID for rebuilt export: testing" + SUFFIX,
            "pair-runtime": "missing or mismatched Go build ID for rebuilt export: runtime" + SUFFIX,
            "pair-testing": "missing or mismatched Go build ID for rebuilt export: testing" + SUFFIX,
            "missing-build-id": "missing or mismatched Go build ID for rebuilt export: runtime" + SUFFIX,
            "changed-definition": "missing or mismatched Go build ID for rebuilt export: runtime" + SUFFIX,
            "missing-export": "missing or mismatched Go build ID for rebuilt export: runtime" + SUFFIX,
            "ordinary-testing-edge": "runtime/testing variant changes active dependency edges: testing" + SUFFIX,
        }
        for control, detail in controls.items():
            proxy_env = dict(env, PATH=f"{work}{os.pathsep}{env['PATH']}",
                             RG_REBUILT_REAL_GO=go, RG_REBUILT_CONTROL=control)
            refuse([*argv, work / control], proxy_env, FEATURE, detail)

        # Keep the selected files and import edges. A comment changes only
        # the bytes pinned by the stock source proof. Never edit the SDK.
        private = work / "private-go"
        shutil.copytree(stock.parent, private, symlinks=True)
        testing = private / "src" / "testing" / "testing.go"
        if testing.resolve(strict=True) != testing.absolute():
            raise AssertionError("expected a physical testing source in the private Go tree")
        testing.chmod(0o600)
        with testing.open("ab") as handle:
            handle.write(b"\n// source drift control\n")
        changed = [private / "src" if arg == stock else arg for arg in argv]
        refuse([*changed, work / "changed-source"], dict(env, GOROOT=str(private)), FEATURE,
               "active runtime/testing dependency sources differ from the pinned stock closure")
    assert original_sources(stock) == before
    print("PASS: 62 original roots matched native Go in both Rust profiles; export, edge and source drift refused")


if __name__ == "__main__":
    if Path(sys.argv[0]).name == "go":
        go_proxy()
    else:
        main()
