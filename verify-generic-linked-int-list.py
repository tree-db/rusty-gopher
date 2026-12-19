#!/usr/bin/env python3
"""Replay the unmodified Generics lesson in both default and qualified heap profiles.

Usage: verify-generic-linked-int-list.py GO2RUST PINNED_GOBYEXAMPLE [EVIDENCE_DIR]
Requires Go 1.26.3 Linux/amd64 v1 and Rust 1.93.1. No Go on Cargo's PATH.
"""
import hashlib
import json
import os
from pathlib import Path
import resource
import shutil
import subprocess
import sys
import tempfile

SHA = "d070bee32f553632b83695063238193edb07d29ba609d12fb478d461dc352563"
HEAP = "go1.26.3-linux-amd64-v1-heap"
FLAG = "-gcflags=all=-d=variablemakethreshold=0"
SCOPE = "admits only local int headers, shallow copies and direct methods"
DEFAULT_USE = "checked generic linked List[int] default AllElements results must only be printed directly by stock fmt.Println"


def bounded_stack():
    # Set the executable's main-thread stack without constraining Cargo
    # or rustc. The old recursive drop aborts against this limit.
    _, hard = resource.getrlimit(resource.RLIMIT_STACK)
    needed = 512 * 1024
    assert hard == resource.RLIM_INFINITY or hard >= needed, hard
    resource.setrlimit(resource.RLIMIT_STACK, (needed, hard))


def run(args, where, env, rc=0, stack=False):
    got = subprocess.run(args, cwd=where, env=env, capture_output=True, timeout=120,
                         preexec_fn=bounded_stack if stack else None)
    if got.returncode != rc:
        raise AssertionError((args, got.returncode, got.stdout, got.stderr))
    return got


def main():
    if not __debug__:
        raise SystemExit("verification requires assertions; remove Python -O")
    if len(sys.argv) not in (3, 4):
        raise SystemExit(__doc__)
    binary, upstream = (Path(x).resolve() for x in sys.argv[1:3])
    evidence = Path(sys.argv[3]).resolve() if len(sys.argv) == 4 else None
    if evidence is not None:
        evidence.mkdir()
    original = (upstream / "examples/generics/generics.go").read_bytes()
    assert hashlib.sha256(original).hexdigest() == SHA
    env = dict(os.environ, GOENV="off", GOWORK="off", GOOS="linux", GOARCH="amd64",
               GOAMD64="v1", GOFLAGS="", GOEXPERIMENT="", CGO_ENABLED="0", GOPROXY="off",
               GOTOOLCHAIN="local", GOSUMDB="off", GOMAXPROCS="1")
    for key in ("GODEBUG", "GOCOMPILEDEBUG"):
        env.pop(key, None)
    assert run(["go", "env", "GOVERSION"], Path.cwd(), env).stdout == b"go1.26.3\n"
    assert run(["rustc", "--version"], Path.cwd(), env).stdout.split()[1] == b"1.93.1"

    prefix = original.split(b"func main()", 1)[0].replace(b"List[T]", b"Chain[T]").replace(
        b"type List[", b"type Chain[").replace(b"element", b"link")
    def wrap(body):
        return prefix + b"func main() {\n    _ = SlicesIndex([]int{7}, 7)\n" + body.encode() + b"\n}\n"

    aliases = wrap('''
    var empty Chain[int]
    z := empty.AllElements()
    fmt.Println("zero:", z == nil, len(z), cap(z))
    fmt.Println("empty:", empty.AllElements())

    left := Chain[int]{}
    left.Push(10)
    right := left
    left.Push(13)
    right.Push(23)
    fmt.Println("left shares overwritten link:", left.AllElements())
    fmt.Println("right:", right.AllElements())
    left.Push(99)
    fmt.Println("detached tail is not healed:", left.AllElements())
    right.Push(37)
    fmt.Println("both heads see common chain:", left.AllElements())

    a := left.AllElements()
    b := left.AllElements()
    a[0] = -1
    fmt.Println("new backing each time:", a[0], b[0])
    copy := right
    left = copy
    copy.Push(51)
    fmt.Println("assignment also shallow:", left.AllElements())

    var bulk Chain[int]
    for i := 0; i < 1025; i++ { bulk.Push(i - 2) }
    grown := bulk.AllElements()
    fmt.Println("growth:", grown == nil, len(grown), cap(grown), grown[0], grown[1024])
''')
    prefix_expected = (
        b"zero: true 0 0\nempty: []\nleft shares overwritten link: [10 23]\nright: [10 23]\n"
        b"detached tail is not healed: [10 23]\nboth heads see common chain: [10 23 37]\n"
        b"new backing each time: -1 10\nassignment also shallow: [10 23 37 51]\n"
    )
    drops = wrap('''
    // Overwrite a live shared link whose old value owns a deep chain.
    // The detached last node is still reachable through the other header.
    seed := Chain[int]{}
    seed.Push(7)
    branch := seed
    for i := 0; i < 65536; i++ { branch.Push(i) }
    mirror := branch
    seed.Push(99)
    branch = Chain[int]{}
    mirror.Push(101)
    fmt.Println("overwritten branch:", mirror.AllElements())
    seed.Push(100)
    fmt.Println("live branch:", mirror.AllElements())

    // First release a non-final header and see the remaining one still work.
    // Then reset the last one, forcing a bounded-stack free of the spine.
    var spine Chain[int]
    for i := 0; i < 65536; i++ { spine.Push(i + 1) }
    only := spine
    spine = Chain[int]{}
    only.Push(65537)
    values := only.AllElements()
    fmt.Println("retained:", len(values), values[0], values[65536])
    only = Chain[int]{}
    fmt.Println("freed:", only.AllElements())

    // Leave an independent deep spine for ordinary scope-exit destruction.
    var exit Chain[int]
    for i := 0; i < 65536; i++ { exit.Push(i) }
    ended := exit.AllElements()
    fmt.Println("scope exit:", len(ended), ended[65535])
''')
    drop_expected = (b"overwritten branch: [7 99]\nlive branch: [7 99 100]\n"
                     b"retained: 65537 1 65537\nfreed: []\nscope exit: 65536 65535\n")
    direct_default = wrap('''
    var empty Chain[int]
    fmt.Println("empty:", (empty.AllElements()))
    left := Chain[int]{}
    left.Push(10)
    right := left
    left.Push(13)
    right.Push(23)
    fmt.Println("shared:", (left.AllElements()))
    left.Push(99)
    right.Push(37)
    fmt.Println("detached:", right.AllElements())
    fmt.Println(right.AllElements())
''')
    direct_expected = (b"empty: []\nshared: [10 23]\n"
                       b"detached: [10 23 37]\n[10 23 37]\n")
    default_bad = {
        "default_cap": wrap("x := Chain[int]{}; fmt.Println(cap(x.AllElements()))"),
        "default_len": wrap("x := Chain[int]{}; fmt.Println(len(x.AllElements()))"),
        "default_local": wrap("x := Chain[int]{}; v := x.AllElements(); fmt.Println(v)"),
        "default_reslice": wrap("x := Chain[int]{}; fmt.Println(x.AllElements()[:0:0])"),
        "default_escape": wrap("x := Chain[int]{}; var v any = x.AllElements(); fmt.Println(v)"),
        "default_named_prefix": (prefix + b'type Label string\nfunc (Label) String() string { return "method" }\n'
                                 + b'func main() { _ = SlicesIndex([]int{7}, 7); x := Chain[int]{}; '
                                   b'fmt.Println(Label("literal"), x.AllElements()) }\n'),
        "default_partial_coverage": wrap("x := Chain[int]{}; fmt.Println(x.AllElements()); "
                                         "fmt.Println(cap(x.AllElements()))"),
    }
    bad = {
        "explicit_header_pointer": (wrap('x := Chain[int]{}; p := &x; p.Push(4); fmt.Println(0)'), SCOPE),
        "node_exposes_parent": (wrap('x := Chain[int]{}; n := x.head; fmt.Println(n == nil)'), SCOPE),
        "non_int_instance": (wrap('x := Chain[string]{}; x.Push("a"); fmt.Println(0)'), SCOPE),
        "method_value": (wrap('x := Chain[int]{}; push := x.Push; push(4); fmt.Println(0)'), SCOPE),
        "closure_capture": (wrap('x := Chain[int]{}; f := func() int { return len(x.AllElements()) }; fmt.Println(f())'), SCOPE),
        "wrong_link_mutation": (
            original.replace(b"lst.tail = lst.tail.next", b"lst.tail = lst.head"),
            "requires exact typed Push and AllElements bodies",
        ),
    }

    with tempfile.TemporaryDirectory(prefix="linked-int-list-") as temp:
        work = Path(temp)
        sysroot = Path(os.fsdecode(run(["rustc", "--print", "sysroot"], work, env).stdout.strip())) / "bin"
        tools, home = work / "tools", work / "home"
        tools.mkdir()
        home.mkdir()
        for name in ("cargo", "rustc", "rustdoc"):
            (tools / name).symlink_to((sysroot / name).resolve(strict=True))
        for name in ("cc", "gcc", "as", "ld", "ar"):
            (tools / name).symlink_to(Path(shutil.which(name)).resolve(strict=True))
        assert shutil.which("go", path=str(tools)) is None
        rust_env = dict(PATH=str(tools), HOME=str(home), CARGO_HOME=str(home / "cargo"),
                        CARGO_NET_OFFLINE="true", CARGO_INCREMENTAL="0", CARGO_PROFILE_DEV_DEBUG="0",
                        CARGO_BUILD_JOBS="1", RUSTFLAGS="-Awarnings")
        fixtures = [
            ("upstream", original, "positive"), ("aliases_and_heap", aliases, "positive"),
            ("long_drop", drops, "positive"), ("upstream_default", original, "positive"),
            ("direct_default", direct_default, "positive"),
            *((key, source, reason) for key, (source, reason) in bad.items()),
            *((key, source, DEFAULT_USE) for key, source in default_bad.items()),
        ]
        for key, source, reason in fixtures:
            base = work / key
            src, out = base / "go", base / "rust"
            src.mkdir(parents=True)
            (src / "go.mod").write_text(f"module example.invalid/linkedlist/{key}\n\ngo 1.26.3\n")
            (src / "generics.go").write_bytes(source)
            translate = [str(binary), "translate", "--source", str(src), "--package", ".",
                         "--tests", "omit", "--postprocess", "none", "--out", str(out)]
            default_case = key in ("upstream_default", "direct_default") or key in default_bad
            go_flags = [] if default_case else [FLAG]
            if not default_case:
                translate += ["--append-profile", HEAP]
            receipt = None if evidence is None else evidence / key
            if receipt is not None:
                receipt.mkdir()
                (receipt / "pinned-or-variant.go.in").write_bytes(source)
            if reason != "positive":
                run(["go", "build", *go_flags, "-buildvcs=false", "-o", str(base / "go-valid"), "."], src, env)
                result = run(translate, base, env, rc=2)
                d = json.loads(result.stderr)
                assert d["code"] == "unsupported" and d["path"] == "generics.go" and reason in d["detail"], d
                assert not os.path.lexists(out)
                if default_case:
                    assert d["detail"] == DEFAULT_USE and d["line"] >= 61 and d["column"] > 0, d
                if receipt is not None:
                    (receipt / "refusal.json").write_bytes(result.stderr)
                shutil.rmtree(base)
                continue
            result_go = run(["go", "run", *go_flags, "-buildvcs=false", "."], src, env)
            assert not result_go.stderr
            if receipt is not None:
                (receipt / "go.stdout").write_bytes(result_go.stdout)
                (receipt / "go.stderr").write_bytes(result_go.stderr)
            if key in ("upstream", "upstream_default"):
                assert result_go.stdout == b"index of zoo: 2\nlist: [10 13 23]\n", result_go.stdout
            elif key == "direct_default":
                assert result_go.stdout == direct_expected, result_go.stdout
            elif key == "long_drop":
                assert result_go.stdout == drop_expected, result_go.stdout
            else:
                assert result_go.stdout.startswith(prefix_expected), result_go.stdout
                growth = result_go.stdout[len(prefix_expected):].split()
                assert growth[:3] == [b"growth:", b"false", b"1025"] and growth[-2:] == [b"-2", b"1022"], growth
                assert int(growth[3]) >= 1025, growth
            run(translate, base, env)
            stamps = json.loads((out / "go2rust-manifest.json").read_text())["files"]
            assert len(stamps) == 1 and stamps[0]["go"] == "generics.go"
            assert stamps[0]["sha256"] == hashlib.sha256(source).hexdigest()
            list_rt = (out / "src/go_linked_int_list.rs").read_bytes()
            slice_rt = (out / "src/go_slice.rs").read_bytes()
            leaf = (out / stamps[0]["rust"]).read_bytes()
            if default_case:
                assert b"Slice::literal(data)" in list_rt and b"append_values" not in list_rt
                assert b"const GO_CLASSES" not in slice_rt and b"append_test_int_slice" in leaf
            else:
                assert b"result.append_values(vec![node.value], 8, false)" in list_rt
                assert b"const GO_CLASSES" in slice_rt
            shutil.rmtree(src)
            for flags in ([], ["--release"]):
                if key == "long_drop":
                    built = run(["cargo", "build", "--offline", "--locked", "--message-format=json", *flags],
                                out, rust_env)
                    artifacts = [json.loads(line) for line in built.stdout.splitlines()]
                    executables = [a["executable"] for a in artifacts
                                   if a["reason"] == "compiler-artifact" and a["executable"]]
                    assert len(executables) == 1, executables
                    rust = run(executables, out, rust_env, stack=True)
                else:
                    rust = run(["cargo", "run", "--offline", "--locked", "--quiet", *flags], out, rust_env)
                assert (rust.stdout, rust.stderr) == (result_go.stdout, result_go.stderr), (key, flags, rust, result_go)
                if receipt is not None:
                    profile = "release" if flags else "debug"
                    (receipt / (profile + ".stdout")).write_bytes(rust.stdout)
                    (receipt / (profile + ".stderr")).write_bytes(rust.stderr)
                shutil.rmtree(out / "target")
            if receipt is not None:
                shutil.copytree(out, receipt / "generated")
            shutil.rmtree(base)
    print("PASS: unchanged Generics in default and heap profiles; contents-only shared-link stdout, original heap capacity and long-drop controls, "
          "and 13 valid-Go output-free refusals")


if __name__ == "__main__":
    main()
