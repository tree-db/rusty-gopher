#!/usr/bin/env python3
"""Qualify an unchanged official Go original; keep constructed controls separate."""
import json
import os
from pathlib import Path
import runpy
import shutil
import subprocess
import sys
import tempfile

HERE = Path(__file__).resolve().parent
AUDIT = HERE.parents[2] / "audits/go-testdir-run/run.py"
a = runpy.run_path(str(AUDIT))


def require(ok, detail):
    if not ok:
        raise SystemExit(detail)


def check_pass(row):
    require(row["status"] == "pass" and row["source_mapping"] == "pass", str(row))
    require(set(row["profiles"]) == {"debug", "release"}, "missing Rust profile")
    for v in row["profiles"].values():
        require(v["compiled_as_rust"] == "proved" and v["status"] == "pass"
                and v["combined_output_equal"] is True and v["streams_also_equal"] is True,
                "incomplete compiled/executed Rust proof")


def main():
    binary, revision, out = Path(sys.argv[1]).resolve(strict=True), sys.argv[2], Path(sys.argv[3]).resolve()
    out.mkdir()
    native = dict(os.environ, GOTOOLCHAIN="local", GOENV="off", GOWORK="off", GOFLAGS="",
                  GOEXPERIMENT="", GOPROXY="off", GOSUMDB="off", CGO_ENABLED="0", GOMAXPROCS="2",
                  GOOS="linux", GOARCH="amd64", GOAMD64="v1")
    for key in ("GODEBUG", "GOCOMPILEDEBUG", "RUSTFLAGS", "CARGO_ENCODED_RUSTFLAGS", "CARGO_TARGET_DIR"):
        native.pop(key, None)
    original = out / "original"
    manifest = HERE / "manifest.json"
    subprocess.run([sys.executable, "-IB", AUDIT, "--compiler", binary, "--compiler-revision", revision,
                    "--manifest", manifest, "--out", original, "--jobs", "1"], env=native, check=True)
    s = json.loads((original / "summary.json").read_bytes())
    require(s["compiler_source_revision"] == revision and s["manifest_sha256"] == a["sha"](manifest.read_bytes())
            and s["selected"] == 1 and s["unexecuted_holdout"] == ["iota.go"]
            and s["counts"] == {"pass": 1}, "incorrect official original qualification")
    case, = s["results"]
    require(case["name"] == "const3.go" and case["role"] == "selected" and case["official"] == "pass"
            and case["source_sha256"] == json.loads(manifest.read_bytes())["cases"][0]["sha256"]
            and case["official_output_sha256"] == a["sha"](b""), "wrong original input or oracle")
    check_pass(case)

    with tempfile.TemporaryDirectory() as scratch:
        w = Path(scratch)
        bins, home = w / "bin", w / "home"
        bins.mkdir()
        home.mkdir()
        sysbin = Path(subprocess.check_output(["rustc", "--print", "sysroot"], text=True).strip()) / "bin"
        for name in ("cargo", "rustc", "rustdoc", "cc", "gcc", "as", "ar", "ld"):
            (bins / name).symlink_to(sysbin / name if name in ("cargo", "rustc", "rustdoc") else shutil.which(name))
        rust = dict(PATH=str(bins), HOME=str(home), CARGO_HOME=str(home / "cargo"),
                    CARGO_INCREMENTAL="0", CARGO_BUILD_JOBS="1", CARGO_PROFILE_DEV_DEBUG="0", RUSTFLAGS="-Awarnings")
        require(shutil.which("go", path=rust["PATH"]) is None, "Go present in native Rust path")
        source = (HERE / "taken.go.txt").read_bytes()
        expected = b"\xffitem%:-11/\xffitem%:38/%\ncheck -0 0 1.25e-300 -6.75e+209 +Inf -Inf NaN\n"
        row = a["replay_case"]({"name": "taken.go", "role": "control", "sha256": a["sha"](source)},
                               source, expected, w, binary, native, rust, out)
        check_pass(row)
        for prefix in ("go", "debug", "release"):
            require((out / "taken" / (prefix + "-split.stdout")).read_bytes() == b""
                    and (out / "taken" / (prefix + "-split.stderr")).read_bytes() == expected,
                    "taken witness did not reach stderr byte-for-byte: " + prefix)

        # Separate valid Go controls, never changes to const3.go. Unsupported fmt
        # hooks, non-constant operands and other print families remain refused.
        base = 'package main\nimport "fmt"\ntype ID int\nfunc(v ID) String() string {return fmt.Sprintf("id:%d",int(v))}\n'
        controls = {
            "error-precedes-string": base + 'func(ID) Error()string{return "different"}\nfunc main(){println(fmt.Sprintf("%v",ID(3)))}',
            "format-width": base + 'func main(){println(fmt.Sprintf("%03v",ID(3)))}',
            "dynamic": base + 'func main(){v:=ID(3);println(fmt.Sprintf("%v",v))}',
            "effectful": base.replace('return fmt.Sprintf', 'println("effect");return fmt.Sprintf') + 'func main(){println(fmt.Sprintf("%v",ID(3)))}',
            "float-print": 'package main\nfunc main(){x:=float64(1);print(x)}',
            "float32-println": 'package main\nfunc main(){x:=float32(1);println(x)}',
        }
        for label, body in controls.items():
            src, gen = w / label, w / (label + "-rs")
            src.mkdir()
            (src / "main.go").write_text(body)
            (src / "go.mod").write_text("module example.invalid/negative\n\ngo 1.26.3\n")
            subprocess.run(["go", "build", "-o", w / "native-negative", "."], cwd=src, env=native, check=True)
            q = subprocess.run([binary, "translate", "--source", src, "--package", ".", "--tests", "omit",
                                "--postprocess", "none", "--out", gen], stdout=subprocess.PIPE,
                               stderr=subprocess.PIPE, env=native, check=False)
            require(a["clean_refusal"](q, gen, "main.go") is not None, f"{label}: not a clean refusal: {q.stderr!r}")
    print("const3 original 1/1; iota held out; taken stderr and six clean refusal controls verified")


if __name__ == "__main__":
    main()
