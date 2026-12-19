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

UPSTREAM = "https://github.com/mmcgrana/gobyexample"
COMMIT = "0383d41ee84bd75e07cd5603944af1613477f421"
GO_PATH = "examples/errors/errors.go"
BLOB = "23d84c66d78e3be30d7840067c523a6eb362b2f5"
PIN = "ecd2400f24ccf59e03edef06ea3dd51990a5be1c3580a789ced64123fcaa1998"
PANIC = b"stdout argument stopped"
PANIC_CASES = {"panic_println", "panic_printf"}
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
    if not __debug__:
        raise SystemExit("error stdout verifier requires Python assertions; do not use -O or PYTHONOPTIMIZE")
    if len(sys.argv) not in (3, 4):
        raise SystemExit(__doc__)
    compiler, upstream = (Path(x).resolve() for x in sys.argv[1:3])
    evidence = Path(sys.argv[3]).resolve() if len(sys.argv) == 4 else None
    if evidence is not None:
        evidence.mkdir()
    pinned = (upstream / GO_PATH).read_bytes()
    assert hashlib.sha256(pinned).hexdigest() == PIN
    assert hashlib.sha1(b"blob " + str(len(pinned)).encode() + b"\0" + pinned).hexdigest() == BLOB
    env = dict(os.environ, GOENV="off", GOWORK="off", GOOS="linux", GOARCH="amd64", GOAMD64="v1",
               GOFLAGS="", GOEXPERIMENT="", CGO_ENABLED="0", GOPROXY="off",
               GOTOOLCHAIN="local", GOSUMDB="off", GOMAXPROCS="1")
    for name in ("GOCACHEPROG", "GODEBUG", "GOCOMPILEDEBUG"):
        env.pop(name, None)
    # Caller must opt in to its trusted local pinned cache helper.
    bridge = env.pop("RG_ERROR_STDOUT_GOCACHEPROG", None)
    if bridge:
        env["GOCACHEPROG"] = bridge
    env["GOTELEMETRY"] = "off"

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
    helpers = """
        func note(s string) error { fmt.Println(s); return errors.New(s + " error") }
        func stop(s string) error { fmt.Println(s); panic("stdout argument stopped") }
    """
    ordered = program(r'''
        fmt.Println("line:", note("first"), note("second"))
        fmt.Printf("format: %s then %s\n", note("third"), note("fourth"))
    ''', helpers)
    panic_println = program('fmt.Println("not a partial line:", note("before"), stop("stop"))', helpers)
    panic_printf = program(r'fmt.Printf("not a partial format: %s %s\n", note("before"), stop("stop"))', helpers)
    positives = [
        ("upstream", pinned, b"f worked: 10\nf failed: can't work with 42\n"
                             b"Tea is ready!\nTea is ready!\nWe should buy new tea!\nTea is ready!\nNow it is dark.\n"),
        ("wrapped", wrapped, b"nil: <nil>\nnil % %!s(<nil>)\nwrapped: outer[raw:\xff\x00] true false true\ncause: raw:\xff\x00\n"),
        ("plain", plain, b"plain <nil> plain:\xfe\x00 true 17\nplain plain:\xfe\x00\n"),
        ("ordered", ordered, b"first\nsecond\nline: first error second error\n"
                             b"third\nfourth\nformat: third error then fourth error\n"),
        ("panic_println", panic_println, b"before\nstop\n"),
        ("panic_printf", panic_printf, b"before\nstop\n"),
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
        compiler_version = run(["go", "version", "-m", str(compiler)], top, env).stdout.splitlines()[0].split()[-1]
        assert compiler_version == b"go1.26.3", compiler_version
        assert run(["rustc", "--version"], top, env).stdout.split()[1] == b"1.93.1"
        checkout = (upstream / ".git").exists()
        if checkout:
            assert run(["git", "rev-parse", "HEAD"], upstream, env).stdout.strip().decode() == COMMIT
            assert run(["git", "rev-parse", "HEAD:" + GO_PATH], upstream, env).stdout.strip().decode() == BLOB
        if evidence is not None:
            data = {"repository": UPSTREAM, "commit": COMMIT, "path": GO_PATH, "git_blob": BLOB,
                    "sha256": PIN, "verification": "git-and-bytes" if checkout else "pinned-snapshot-bytes",
                    "compiler_go": compiler_version.decode(), "compiler_sha256": hashlib.sha256(compiler.read_bytes()).hexdigest()}
            (evidence / "provenance.json").write_text(json.dumps(data, indent=2, sort_keys=True) + "\n")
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
                        CARGO_BUILD_JOBS="1", RUSTFLAGS="-Awarnings", RUST_BACKTRACE="0")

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
            panics = label in PANIC_CASES
            if panics:
                executable = case / "go-oracle"
                run(["go", "build", "-p", "1", "-buildvcs=false", "-o", str(executable), "."], src, env)
                oracle = run([str(executable)], src, env, status=2)
                assert oracle.stdout == want and PANIC in oracle.stderr, oracle
                executable.unlink()
            else:
                oracle = run(["go", "run", "-p", "1", "-buildvcs=false", "."], src, env)
                assert (oracle.stdout, oracle.stderr) == (want, b""), oracle
            run(args, case, env)
            files = json.loads((out / "go2rust-manifest.json").read_text())["files"]
            assert len(files) == 1 and files[0]["sha256"] == hashlib.sha256(raw).hexdigest(), files
            marker = b"_g_printf_bytes" if label == "panic_printf" else b"_g_error_stdout_"
            assert marker in (out / files[0]["rust"]).read_bytes()
            assert (out / "src/go_error.rs").is_file() == (label in {"upstream", "wrapped"})
            shutil.rmtree(src)
            assert not os.path.lexists(src) and not list(out.rglob("*.go"))
            for profile in ("debug", "release"):
                flags = ["--release"] if profile == "release" else []
                run(["cargo", "build", "--offline", "--locked", "--quiet", *flags], out, rust_env)
                native = run([str(out / "target" / profile / "go2rust-output")], out, rust_env,
                             status=101 if panics else 0)
                if panics:
                    assert native.stdout == want and PANIC in native.stderr, (label, profile, native)
                else:
                    assert (native.stdout, native.stderr) == (want, b""), (label, profile, native)
                if proof is not None:
                    (proof / (profile + ".stdout")).write_bytes(native.stdout)
                    if not panics:
                        (proof / (profile + ".stderr")).write_bytes(native.stderr)
                shutil.rmtree(out / "target")
            if proof is not None:
                (proof / "go.stdout").write_bytes(oracle.stdout)
                if panics:
                    note = {"guarantee": "same stdout, argument panics before the print emits any bytes",
                            "expected_panic_marker": PANIC.decode(), "go_status": 2, "rust_status": 101}
                    (proof / "panic-control.json").write_text(json.dumps(note, indent=2) + "\n")
                else:
                    (proof / "go.stderr").write_bytes(oracle.stderr)
                shutil.copytree(out, proof / "generated")
            shutil.rmtree(case)
    print("PASS: unchanged Errors, nil/raw wrapped identity and plain ABI, operand order, panic-before-write for both printers, 7 Go-valid atomic refusals")


if __name__ == "__main__":
    main()
