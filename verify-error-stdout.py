#!/usr/bin/env python3
"""Replay checked native error stdout: GO2RUST PINNED_GOBYEXAMPLE [EVIDENCE_DIR]."""
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

PIN = "ecd2400f24ccf59e03edef06ea3dd51990a5be1c3580a789ced64123fcaa1998"
FEATURE = "native builtin error stdout"


def run(args, cwd, env, status=0):
    got = subprocess.run(args, cwd=cwd, env=env, capture_output=True, timeout=120)
    if got.returncode != status:
        raise AssertionError((args, got.returncode, got.stdout, got.stderr))
    return got


def program(body, outside=""):
    return ('package main\nimport ("errors"; "fmt")\nfunc main() {\n' + body +
            '\n}\n' + outside + '\n').encode()


def main():
    if len(sys.argv) not in (3, 4):
        raise SystemExit(__doc__)
    compiler, upstream = (Path(x).resolve() for x in sys.argv[1:3])
    evidence = Path(sys.argv[3]).resolve() if len(sys.argv) == 4 else None
    if evidence is not None:
        evidence.mkdir()
    pinned = (upstream / "examples/errors/errors.go").read_bytes()
    assert hashlib.sha256(pinned).hexdigest() == PIN
    env = dict(os.environ, GOENV="off", GOWORK="off", GOOS="linux", GOARCH="amd64", GOAMD64="v1",
               GOFLAGS="", GOEXPERIMENT="", CGO_ENABLED="0", GOPROXY="off",
               GOTOOLCHAIN="local", GOSUMDB="off", GOMAXPROCS="1")
    for name in ("GODEBUG", "GOCOMPILEDEBUG"):
        env.pop(name, None)

    wrapped = program(r'''
        var absent error
        cause := errors.New("raw:\xff\x00")
        different := errors.New("raw:\xff\x00")
        joined := fmt.Errorf("outer[%w]", cause)
        same := errors.Is(joined, cause)
        other := errors.Is(joined, different)
        picked := errors.Unwrap(joined) == cause
        fmt.Println("nil:", absent)
        fmt.Printf("nil %% %s\n", absent)
        fmt.Println("wrapped:", joined, same, other, picked)
        fmt.Printf("cause: %s\n", cause)
    ''')
    plain = program(r'''
        var absent error
        plain := errors.New("plain:\xfe\x00")
        fmt.Println("plain", absent, plain, true, 17)
        fmt.Printf("plain %s\n", plain)
    ''')
    positives = [
        ("upstream", pinned, b"f worked: 10\nf failed: can't work with 42\n"
                             b"Tea is ready!\nTea is ready!\nWe should buy new tea!\nTea is ready!\nNow it is dark.\n"),
        ("wrapped", wrapped, b"nil: <nil>\nnil % %!s(<nil>)\nwrapped: outer[raw:\xff\x00] true false true\ncause: raw:\xff\x00\n"),
        ("plain", plain, b"plain <nil> plain:\xfe\x00 true 17\nplain plain:\xfe\x00\n"),
    ]
    bad = {
        "observed_return": (
            program('e := errors.New("x"); n, err := fmt.Println(e); fmt.Println(n, err == nil)'),
            "non-scalar or named type: error"),
        "unsupported_verb": (
            program('e := errors.New("x"); fmt.Printf("%d\\n", e)'),
            "native literal fmt.Printf stdout requires exact builtin formatting operands"),
        "custom_format_println": (
            program('e := errors.New("x"); e = Fault(1); fmt.Println(e)',
                    'type Fault int64\nfunc (f Fault) Error() string { return "text" }\n'
                    'func (f Fault) Format(s fmt.State, verb rune) {}'),
            FEATURE + " does not lower custom error Format methods"),
        "custom_format_printf": (
            program('e := errors.New("x"); e = Fault(1); fmt.Printf("%s\\n", e)',
                    'type Fault int64\nfunc (f Fault) Error() string { return "text" }\n'
                    'func (f Fault) Format(s fmt.State, verb rune) {}'),
            FEATURE + " does not lower custom error Format methods"),
        "sibling_trap": (
            program('e := errors.New("x"); d := 10; b := []byte{0}; fmt.Println(e, 3/d + touch(b))',
                    'func touch(b []byte) int {b[0]=1; return 4}'),
            FEATURE + " mixes calls with potentially trapping operands"),
        "grouped_builtin": (
            program('e := errors.New("x"); value := (len)([]int{1}); fmt.Println(e, value)'),
            "parenthesized builtin is not lowered with " + FEATURE),
        "unexpected_capacity": (
            program('e := errors.New("x"); v := spare("abcd"); fmt.Println(e, v)',
                    'func spare(s string) byte { b:=[]byte(s); b[0]=1; return b[:4][3]+b[0] }'),
            "unmodeled slice capacity in a graph using " + FEATURE),
    }
    with tempfile.TemporaryDirectory(prefix="error-stdout-") as temp:
        top = Path(temp)
        assert run(["go", "env", "GOVERSION"], top, env).stdout == b"go1.26.3\n"
        assert run(["rustc", "--version"], top, env).stdout.split()[1] == b"1.93.1"
        tools, home = top / "tools", top / "home"
        tools.mkdir()
        home.mkdir()
        sysroot = Path(os.fsdecode(run(["rustc", "--print", "sysroot"], top, env).stdout.strip())) / "bin"
        for name in ("cargo", "rustc", "rustdoc"):
            (tools / name).symlink_to((sysroot / name).resolve(strict=True))
        for name in ("cc", "gcc", "as", "ld", "ar"):
            (tools / name).symlink_to(Path(shutil.which(name)).resolve(strict=True))
        assert shutil.which("go", path=str(tools)) is None
        rust_env = dict(PATH=str(tools), HOME=str(home), CARGO_HOME=str(home / "cargo"),
                        CARGO_NET_OFFLINE="true", CARGO_INCREMENTAL="0", CARGO_PROFILE_DEV_DEBUG="0",
                        CARGO_BUILD_JOBS="1", RUSTFLAGS="-Awarnings")

        for label, raw, want in positives + [(name, *case) for name, case in bad.items()]:
            case = top / label
            src, out = case / "go", case / "rust"
            src.mkdir(parents=True)
            (src / "go.mod").write_text(f"module example.invalid/errorstdout/{label}\n\ngo 1.26.3\n")
            (src / "errors.go").write_bytes(raw)
            proof = None if evidence is None else evidence / label
            if proof is not None:
                proof.mkdir()
                (proof / "original-or-control.go.in").write_bytes(raw)
            args = [str(compiler), "translate", "--source", str(src), "--package", ".",
                    "--tests", "omit", "--postprocess", "none", "--out", str(out)]
            if isinstance(want, str):
                run(["go", "build", "-p", "1", "-buildvcs=false", "-o", str(case / "valid-go"), "."], src, env)
                reject = run(args, case, env, status=2)
                doc = json.loads(reject.stderr)
                assert doc["code"] == "unsupported" and doc["path"] == "errors.go" and want in doc["detail"], doc
                assert not os.path.lexists(out)
                if proof is not None:
                    (proof / "refusal.json").write_bytes(reject.stderr)
                shutil.rmtree(case)
                continue
            oracle = run(["go", "run", "-p", "1", "-buildvcs=false", "."], src, env)
            assert (oracle.stdout, oracle.stderr) == (want, b""), oracle
            run(args, case, env)
            files = json.loads((out / "go2rust-manifest.json").read_text())["files"]
            assert len(files) == 1 and files[0]["sha256"] == hashlib.sha256(raw).hexdigest(), files
            assert b"_g_error_stdout_" in (out / files[0]["rust"]).read_bytes()
            assert ((out / "src/go_error.rs").is_file()) == (label != "plain")
            shutil.rmtree(src)
            for profile in ("debug", "release"):
                flags = ["--release"] if profile == "release" else []
                native = run(["cargo", "run", "--offline", "--locked", "--quiet", *flags], out, rust_env)
                assert (native.stdout, native.stderr) == (want, b""), (label, profile, native)
                if proof is not None:
                    (proof / (profile + ".stdout")).write_bytes(native.stdout)
                    (proof / (profile + ".stderr")).write_bytes(native.stderr)
                shutil.rmtree(out / "target")
            if proof is not None:
                (proof / "go.stdout").write_bytes(oracle.stdout)
                (proof / "go.stderr").write_bytes(oracle.stderr)
                shutil.copytree(out, proof / "generated")
            shutil.rmtree(case)
    print("PASS: unchanged Errors, nil/raw wrapped identity and plain ABI controls, 7 Go-valid atomic refusals")


if __name__ == "__main__":
    main()
