#!/usr/bin/env python3
"""Replay typed Maps consumers: GO2RUST PINNED_GOBYEXAMPLE [EVIDENCE_DIR]."""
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
GO_PATH = "examples/maps/maps.go"
BLOB = "40f7c5873b5b4c15abf246d76cd138fc4f204d03"
PIN = "b5f6887155dfba0a2d017049b6c3d73a4eb2c347d17b38503b5c83a3f31e1138"
FEATURE = "native scalar map consumers"


def run(args, cwd, env, status=0):
    got = subprocess.run(args, cwd=cwd, env=env, capture_output=True, timeout=120)
    if got.returncode != status:
        raise AssertionError((args, got.returncode, got.stdout, got.stderr))
    return got


def program(body, declarations="", use_maps=True):
    imports = 'import ("fmt"; "maps")' if use_maps else 'import "fmt"'
    return ("package main\n" + imports + "\nfunc main() {\n" + body + "\n}\n" + declarations + "\n").encode()


def main():
    if not __debug__:
        raise SystemExit("map verifier requires Python assertions; do not use -O or PYTHONOPTIMIZE")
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
    bridge = env.pop("RG_MAP_CONSUMERS_GOCACHEPROG", None)
    if bridge:
        env["GOCACHEPROG"] = bridge

    control = program(r'''
        var absent map[string]int
        empty := make(map[string]int)
        zero1 := map[string]int{"a": 0}
        zero2 := map[string]int{"b": 0}
        equalNil := maps.Equal(absent, empty)
        bothNil := maps.Equal(absent, absent)
        different := maps.Equal(zero1, zero2)
        same := maps.Equal(zero1, zero1)
        generic := maps.Equal(map[int]string{-2: "raw:\xff"}, map[int]string{-2: "raw:\xff"})
        fmt.Println("nils", absent, empty, equalNil, bothNil, different, same, generic)
        target := map[string]int{"\xff": 3, "é": 4, "\x00": 0, "z": 2}
        wanted := map[string]int{"\xff": 3, "é": 4, "\x00": 0, "z": 7}
        aliased := target
        sameAfter := maps.Equal(target, shift(aliased, wanted))
        fmt.Println("equal after change:", sameAfter)
        fmt.Println("ordered:", target, change(aliased))
        raw := "prefix\xff\x00suffix"
        subview := raw[6:8]
        visible := make(map[string]int)
        visible[subview] = 9
        sameView := maps.Equal(visible, map[string]int{"\xff\x00": 9})
        boolKey := maps.Equal(map[bool]uint64{true: 1<<64 - 1}, map[bool]uint64{true: 1<<64 - 1})
        uintKey := maps.Equal(map[uint64]bool{1<<64 - 1: false}, map[uint64]bool{0: false})
        fmt.Println("subview:", visible, sameView, boolKey, uintKey)
        hints := []int{1, 2, 3}
        hinted := make(map[string]int, len(hints))
        hinted["ok"] = 6
        sameHint := maps.Equal(hinted, map[string]int{"ok": 6})
        fmt.Println("hinted:", hinted, sameHint)
    ''', '''
    func shift(alias, want map[string]int) map[string]int { alias["z"] = 7; return want }
    func change(alias map[string]int) int { alias["z"] = 17; return 5 }
    ''')
    # All three use only string keys and the same eligible len(localSlice)
    # hint and 12 distinct inserts. The baseline must retain the hinted
    # HashMap storage. Exactly one new operation changes each other crate.
    hinted_setup = """
        hints := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}
        hinted := make(map[string]int, len(hints))
    """ + "".join(f'    hinted["k{i:02d}"] = {i}\n' for i in range(11, -1, -1))
    spare_scalar_output = 'size := len(hinted); ten := hinted["k10"]; fmt.Println("baseline:", size, ten)'
    equal_pairs = ", ".join(f'"k{i:02d}": {i}' for i in range(12))
    hint_baseline = program(hinted_setup + spare_scalar_output, use_maps=False)
    hint_equal = program(hinted_setup + 'w := map[string]int{' + equal_pairs +
                         '}; same := maps.Equal(hinted,w); size := len(hinted); ten := hinted["k10"]; '
                         'fmt.Println("equal-only:", size, ten, same)')
    hint_print = program(hinted_setup +
                         'size := len(hinted); fmt.Println("print-only:", hinted, size)', use_maps=False)
    printed_keys = " ".join(f"k{i:02d}:{i}" for i in range(12)).encode()

    positives = [
        ("upstream", pinned, b"map: map[k1:7 k2:13]\nv1: 7\nv3: 0\nlen: 2\n"
                             b"map: map[k1:7]\nmap: map[]\nprs: false\n"
                             b"map: map[bar:2 foo:1]\nn == n2\n"),
        ("controls", control, b"nils map[] map[] true true false true true\nequal after change: true\n"
                              b"ordered: map[\x00:0 z:17 \xc3\xa9:4 \xff:3] 5\n"
                              b"subview: map[\xff\x00:9] true true false\nhinted: map[ok:6] true\n"),
        ("hint_baseline", hint_baseline, b"baseline: 12 10\n"),
        ("hint_equal_only", hint_equal, b"equal-only: 12 10 true\n"),
        ("hint_print_only", hint_print, b"print-only: map[" + printed_keys + b"] 12\n"),
    ]
    bad = {
        "float_equality": (
            program('m := map[string]float64{"a": 0}; fmt.Println(maps.Equal(m,m))'),
            "maps.Equal requires matching exact unnamed maps"),
        "named_equality": (
            program('m := labels{"a": 0}; fmt.Println(maps.Equal(m,m))', 'type labels map[string]int'),
            "maps.Equal requires matching exact unnamed maps"),
        "first_class_equal": (
            program('m := map[string]int{"a": 0}; f := maps.Equal[map[string]int,map[string]int,string,int]; fmt.Println(f(m,m))'),
            "generic function values are not lowered"),
        "unsupported_map_display": (
            program('m := map[string]string{"a":"x"}; fmt.Println(m)', use_maps=False),
            "non-scalar or named type:"),
        "named_map_stringer": (
            program('m := labels{"a":1}; fmt.Println(m)',
                    'type labels map[string]int\nfunc (m labels) String() string {return "override"}', use_maps=False),
            "non-scalar or named type:"),
        "observed_return": (
            program('m := map[string]int{"a":0}; n,e := fmt.Println(m); fmt.Println(n,e==nil)', use_maps=False),
            "non-scalar or named type:"),
        "sibling_trap": (
            program('m := map[string]int{"a":0}; d := 10; b := []byte{0}; fmt.Println(m, 3/d + touch(b))',
                    'func touch(b []byte) int { b[0]=1; return 4 }', use_maps=False),
            FEATURE + " mixes calls with potentially trapping operands"),
        "grouped_builtin": (
            program('m := map[string]int{"a":0}; same := maps.Equal(m,m); n := (len)(m); fmt.Println(same,n)'),
            "parenthesized builtin is not lowered with " + FEATURE),
        "unexpected_capacity": (
            program('m := map[string]int{"a":0}; same := maps.Equal(m,m); v := spare("abcd"); fmt.Println(same, v)',
                    'func spare(s string) byte { b:=[]byte(s); b[0]=1; return b[:4][3]+b[0] }'),
            "unmodeled slice capacity in a graph using " + FEATURE),
    }
    with tempfile.TemporaryDirectory(prefix="map-consumers-") as temp:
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
            (src / "go.mod").write_text(f"module example.invalid/mapconsumers/{label}\n\ngo 1.26.3\n")
            (src / "maps.go").write_bytes(raw)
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
                assert doc["code"] == "unsupported" and doc["path"] == "maps.go" and want in doc["detail"], doc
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
            rust_source = (out / files[0]["rust"]).read_bytes()
            map_runtime = (out / "src/go_map.rs").read_bytes()
            want_equal = label in {"upstream", "controls", "hint_equal_only"}
            want_print = label in {"upstream", "controls", "hint_print_only"}
            assert (b".equal_contents(" in rust_source) == want_equal
            assert (b".append_print_map(" in rust_source) == want_print
            assert (b"fn equal_contents(" in map_runtime) == want_equal
            assert (b"fn append_print_map(" in map_runtime) == want_print
            if label.startswith("hint_"):
                assert b"::with_slice_len_hint(" in rust_source, rust_source
                assert b"fn with_slice_len_hint(" in map_runtime, map_runtime
                has_hash = b"HashMap" in map_runtime and b"Store::Hashed" in map_runtime
                assert has_hash == (label == "hint_baseline"), map_runtime
                if label != "hint_baseline":
                    assert b"HashMap" not in map_runtime and b"Store::Hashed" not in map_runtime, map_runtime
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
    print("PASS: unchanged Maps, nil/presence/raw-byte subviews/live effects and isolated hint-backend controls, 9 Go-valid atomic refusals")


if __name__ == "__main__":
    main()
