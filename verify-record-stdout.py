#!/usr/bin/env python3
"""Replay methodless Structs stdout: GO2RUST PINNED_GOBYEXAMPLE [EVIDENCE_DIR]."""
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
GO_PATH = "examples/structs/structs.go"
BLOB = "e226675dc47858415bd2fa893534b8f0adcea8fb"
PIN = "5adab3a76d613688906e4d5e45478659539aa16bb0e28cb0c2e259230e0f9de4"
FEATURE = "native flat record stdout"


def run(args, cwd, env, status=0):
    got = subprocess.run(args, cwd=cwd, env=env, capture_output=True, timeout=120)
    if got.returncode != status:
        raise AssertionError((args, got.returncode, got.stdout, got.stderr))
    return got


def program(body, declarations=""):
    return ('package main\nimport "fmt"\nfunc main() {\n' + body + '\n}\n' + declarations + '\n').encode()


def main():
    if not __debug__:
        raise SystemExit("record stdout verifier requires Python assertions; do not use -O or PYTHONOPTIMIZE")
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
               GOTOOLCHAIN="local", GOSUMDB="off", GOTELEMETRY="off", GOMAXPROCS="1")
    for name in ("GOCACHEPROG", "GODEBUG", "GOCOMPILEDEBUG"):
        env.pop(name, None)
    bridge = env.pop("RG_RECORD_STDOUT_GOCACHEPROG", None)
    if bridge:
        env["GOCACHEPROG"] = bridge

    card = "type card struct { text string; amount int; alive bool }"
    live = program(r'''
        var empty *card
        seed := card{"old", 1, false}
        current := &seed
        alias := current
        snapshot := seed
        // The checked read call snapshots *current in this very
        // argument list before change. The pointer still renders
        // the same object's new fields after change, not a snapshot.
        fmt.Println("pair", read(current), current, change(alias))
        fmt.Println("later", snapshot, alias, empty, card{})
        fmt.Println(struct{ note string; valid bool }{"raw:\xfe", true})
    ''', card + r'''
    func read(rec *card) card { return *rec }
    func change(rec *card) int {
        rec.text = "new:\xff\x00"
        rec.amount = 7
        rec.alive = true
        return 23
    }
    ''')
    positives = [
        ("upstream", pinned, b"{Bob 20}\n{Alice 30}\n{Fred 0}\n&{Ann 40}\n&{Jon 42}\n"
                             b"Sean\n{Sean 51}\n52\n{Rex true}\n"),
        ("live", live, b"pair {old 1 false} &{new:\xff\x00 7 true} 23\n"
                        b"later {old 1 false} &{new:\xff\x00 7 true} <nil> { 0 false}\n{raw:\xfe true}\n"),
    ]
    bad = {
        "value_stringer": (
            program('fmt.Println(card{amount: 7})',
                    card + '\nfunc (c card) String() string {return "override"}'),
            "non-scalar or named type:"),
        "pointer_stringer": (
            program('fmt.Println(&card{amount: 7})',
                    card + '\nfunc (c *card) String() string {return "override"}'),
            "non-scalar or named type:"),
        "embedded_field": (
            program('fmt.Println(wrapped{})', card + '\ntype wrapped struct{ card }'),
            "non-scalar or named type:"),
        "container_field": (
            program('fmt.Println(record{items: []int{1}})', 'type record struct { items []int }'),
            "non-scalar or named type:"),
        "observed_return": (
            program('n, e := fmt.Println(card{}); fmt.Println(n, e == nil)', card),
            "non-scalar or named type:"),
        # Unlike the ordered read(current) call above, reading an
        # address-taken variable beside a call may see an ambiguous
        # ordinary read ordering. Keep this neighboring graph refused.
        "addressed_value_with_mutating_call": (
            program('seed := card{amount: 7}; current := &seed; fmt.Println(seed, change(current))',
                    card + '\nfunc change(rec *card) int { rec.amount = 9; return 23 }'),
            "separate a map, pointer or slice read from sibling calls into separate statements"),
        "sibling_trap": (
            program('r := card{}; d := 10; b := []byte{0}; fmt.Println(r, 3/d + touch(b))',
                    card + '\nfunc touch(b []byte) int { b[0]=1; return 4 }'),
            FEATURE + " mixes calls with potentially trapping operands"),
        "grouped_builtin": (
            program('r := card{}; n := (len)([]int{1}); fmt.Println(r, n)', card),
            "parenthesized builtin is not lowered with " + FEATURE),
        "unexpected_capacity": (
            program('r := card{}; v := spare("abcd"); fmt.Println(r, v)',
                    card + '\nfunc spare(s string) byte { b:=[]byte(s); b[0]=1; return b[:4][3]+b[0] }'),
            "unmodeled slice capacity in a graph using " + FEATURE),
    }
    with tempfile.TemporaryDirectory(prefix="record-stdout-") as temp:
        top = Path(temp)
        assert run(["go", "env", "GOVERSION"], top, env).stdout == b"go1.26.3\n"
        compiler_go = run(["go", "version", "-m", str(compiler)], top, env).stdout.splitlines()[0].split()[-1]
        assert compiler_go == b"go1.26.3", compiler_go
        assert run(["rustc", "--version"], top, env).stdout.split()[1] == b"1.93.1"
        checkout = (upstream / ".git").exists()
        if checkout:
            assert run(["git", "rev-parse", "HEAD"], upstream, env).stdout.strip().decode() == COMMIT
            assert run(["git", "rev-parse", "HEAD:" + GO_PATH], upstream, env).stdout.strip().decode() == BLOB
        if evidence is not None:
            data = {"repository": UPSTREAM, "commit": COMMIT, "path": GO_PATH, "git_blob": BLOB, "sha256": PIN,
                    "verification": "git-and-bytes" if checkout else "pinned-snapshot-bytes",
                    "compiler_go": compiler_go.decode(), "compiler_sha256": hashlib.sha256(compiler.read_bytes()).hexdigest()}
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
                        CARGO_BUILD_JOBS="1", RUSTFLAGS="-Awarnings")

        for label, raw, want in positives + [(name, *case) for name, case in bad.items()]:
            case = top / label
            src, out = case / "go", case / "rust"
            src.mkdir(parents=True)
            (src / "go.mod").write_text(f"module example.invalid/recordstdout/{label}\n\ngo 1.26.3\n")
            (src / "structs.go").write_bytes(raw)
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
                assert doc["code"] == "unsupported" and doc["path"] == "structs.go" and want in doc["detail"], doc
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
            assert b"_g_record_out" in (out / files[0]["rust"]).read_bytes()
            assert (out / "src/go_ptr.rs").is_file()
            shutil.rmtree(src)
            assert not os.path.lexists(src) and not list(out.rglob("*.go"))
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
    print("PASS: unchanged Structs, same-call record snapshot/live pointee/nil/raw-byte control, 9 Go-valid atomic refusals")


if __name__ == "__main__":
    main()
