#!/usr/bin/env python3
"""Verify pinned Go by Example Variadic Functions via the real compiler."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import select
import shutil
import subprocess
import tempfile
import time

PIN_SHA = "e60f1e36e235b84e43aed7528bc74cb145cfd9a825e4bac1f9d3196143335c00"
PIN_GIT = "f2c88ce986d885002fb6cb255ba6b6d327040541"
ORIGINAL = b"[1 2] 3\n[1 2 3] 6\n[1 2 3 4] 10\n"
TRAP = b"[1 2]:before\0\xff"
LIVE = b"[9 -5]:live\0\xff"
LIVE_REACHED = b"completed Print writer\n"
CONTROLS = (
    b"[]/true\n[]/true\n[]/false\n[7 8]/false\n11 8\n"
    b"[11 8]/false\n11 8\n[42 4]:\0\xffe\xcc\x811 11 42\n"
)
GO_ENV = dict(
    GOENV="off", GOWORK="off", GOTOOLCHAIN="local", GOOS="linux", GOARCH="amd64",
    GOAMD64="v1", CGO_ENABLED="0", GOFLAGS="", GOEXPERIMENT="", GOMAXPROCS="1",
    GOTELEMETRY="off", GOPROXY="off", GOSUMDB="off",
)


def run(argv, env, *, where=None, status=0):
    p = subprocess.run(argv, cwd=where, env=env, capture_output=True, timeout=90)
    assert p.returncode == status, (list(map(str, argv)), p.returncode, p.stdout, p.stderr)
    return p


def digest(data):
    return hashlib.sha256(data).hexdigest()


def module(root, name, filename, data):
    src = root / name / "go"
    src.mkdir(parents=True)
    mod = "variadic-functions" if name == "original" else name
    (src / "go.mod").write_text(f"module example.invalid/gobyexample/{mod}\n\ngo 1.26.3\n")
    (src / filename).write_bytes(data)
    return src


def command(body, declarations=""):
    return f'package main\nimport "fmt"\n{declarations}\nfunc main() {{ {body} }}\n'.encode()


def observe_live(argv, env, expect, *, reached=None, immediate=True):
    # This deliberately non-exiting child never reaches a process-exit flush.
    # For the instrumented pair stderr separately proves completion of the
    # writer, so a slow child cannot give a false-positive no-flush verdict.
    assert immediate or reached is not None
    p = subprocess.Popen(argv, env=env, stdout=subprocess.PIPE, stderr=subprocess.PIPE)
    assert p.stdout is not None and p.stderr is not None

    def read_exact_or_end(pipe, size, seconds):
        data = b""
        deadline = time.monotonic() + seconds
        while len(data) < size:
            remaining = deadline - time.monotonic()
            if remaining <= 0 or not select.select([pipe], [], [], remaining)[0]:
                break
            chunk = os.read(pipe.fileno(), size - len(data))
            if not chunk:
                break
            data += chunk
        return data

    try:
        if reached is not None:
            signal = read_exact_or_end(p.stderr, len(reached), 5)
            assert signal == reached, (argv, signal, reached)
        bytes_read = read_exact_or_end(p.stdout, len(expect), 5) if immediate else b""
        # Read one extra byte if any is pending, even if the prefix already
        # matches. After the optional handshake the single Print has fully
        # returned from its output/flush statements and there are no later
        # writes in the program. The uninstrumented positives additionally
        # get a bounded drain check while the child remains running.
        if select.select([p.stdout], [], [], 0.1 if reached is None else 0)[0]:
            bytes_read += os.read(p.stdout.fileno(), 1)
        assert p.poll() is None, (argv, p.returncode, bytes_read)
        assert bytes_read == (expect if immediate else b""), (argv, bytes_read, expect, immediate)
        return bytes_read
    finally:
        if p.poll() is None:
            p.kill()
        p.communicate(timeout=10)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("compiler", type=Path)
    parser.add_argument("pinned_variadic_functions_go", type=Path)
    parser.add_argument("evidence", type=Path, nargs="?")
    args = parser.parse_args()
    c = args.compiler.resolve(strict=True)
    original = args.pinned_variadic_functions_go.read_bytes()
    assert digest(original) == PIN_SHA
    assert hashlib.sha1(b"blob " + str(len(original)).encode() + b"\0" + original).hexdigest() == PIN_GIT
    env = os.environ.copy()
    env.update(GO_ENV)
    assert b"go1.26.3 linux/amd64" in run(["go", "version"], env).stdout
    assert run(["rustc", "--version"], env).stdout.split()[1] == b"1.93.1"
    sysroot = Path(os.fsdecode(run(["rustc", "--print", "sysroot"], env).stdout.strip())) / "bin"
    if args.evidence:
        assert not args.evidence.exists() and not args.evidence.is_symlink()

    pos = {
        "original": ("variadic-functions.go", original, ORIGINAL),
        "controls": (
            "main.go",
            command(
                r"""
                    visit()
                    var nilInts []int
                    visit(nilInts...)
                    empty := []int{}
                    visit(empty...)
                    spread := []int{7,8}
                    visit(spread...)
                    fmt.Println(spread[0],spread[1])
                    visit(spread[0],spread[1])
                    fmt.Println(spread[0],spread[1])
                    v := []int{3,4}
                    log := []int{0,0}
                    fmt.Print(head(log,v), tail(log,v))
                    fmt.Println(log[0],log[1],v[0])
                """,
                r"""
                    func visit(nums ...int) {
                        fmt.Print(nums,"/")
                        fmt.Println(nums == nil)
                        if len(nums) != 0 { nums[0] = 11 }
                    }
                    func head(log,v []int) []int { log[0]++; return v }
                    func tail(log,v []int) string {
                        log[1] = log[0]*10+1
                        v[0] = 42
                        return ":\x00\xffe\u0301"
                    }
                """,
            ),
            CONTROLS,
        ),
        "combined-string-functions": (
            "main.go",
            b'package main\nimport ("fmt"; "strings")\nvar line=fmt.Println\n'
            b'func main(){v:=[]int{3}; s:=strings.ToUpper("hi"); fmt.Print(v,":"); line(s)}\n',
            b"[3]:HI\n",
        ),
        "trap": ("main.go", command(r'v:=[]int{1,2}; fmt.Print(v,":before\x00\xff"); i:=len(v); x:=v[i]; fmt.Println(x)'), TRAP),
        "live": ("main.go", command(r'v:=[]int{9,-5}; fmt.Print(v,":live\x00\xff"); for {}'), LIVE),
    }
    no = {
        "named": (command('v:=named{2}; fmt.Print(v,"x")','type named []int'), ("nonlocal selector", "defined slice", "named slice")),
        "interface": (command('fmt.Print(any([]int{2}),"x")'), ("nonlocal selector",)),
        "count": (command('n,_:=fmt.Print([]int{2},"x"); fmt.Println(n)'), ("nonlocal selector",)),
        "wrongtail": (command('fmt.Print([]int{2},3)'), ("nonlocal selector",)),
        "variadic": (command('fmt.Print([]any{[]int{2},"x"}...)'), ("variadic spread requires a translated direct function or method",)),
        "rebind": (
            b'package main\nimport "fmt"\nfunc main(){v:=[]int{2}; fmt.Print(v,rebind(&v))}\n'
            b'func rebind(p *[]int)string{*p=[]int{9}; return "x"}\n',
            ("native int-slice Print with sibling calls requires stable local operands or direct calls over them",),
        ),
        "grouped": (command('fmt.Print([]int{2},"x"); fmt.Println(wrap("x"))','func wrap(s string)int{return (len)(s)}'), ("parenthesized builtin is not lowered with native int-slice Print",)),
        "capacity": (command('fmt.Print([]int{2},"x"); fmt.Println(spare("use"))','//go:noinline\nfunc spare(s string)byte{b:=[]byte(s); b[0]=7; return b[:4][3]+b[0]}'), ("unmodeled slice capacity",)),
        "order": (command('fmt.Print([]int{2},"x"); fmt.Println(order(2,[]byte{0}))','func mark(b []byte)int{b[0]=7; return 1}\nfunc order(d int,b []byte)int{return 10/d+mark(b)}'), ("native int-slice Print mixes calls with potentially trapping operands",)),
    }

    with tempfile.TemporaryDirectory(prefix="go2rust-variadic-") as tmp:
        w = Path(tmp)
        tools, home = w / "tools", w / "home"
        tools.mkdir()
        home.mkdir()
        for n in ("cargo", "rustc", "rustdoc"):
            (tools / n).symlink_to(sysroot / n)
        for n in ("cc", "gcc", "as", "ar", "ld"):
            path = shutil.which(n)
            assert path is not None, n
            (tools / n).symlink_to(Path(path).resolve(strict=True))
        rust_env = dict(
            PATH=str(tools), HOME=str(home), CARGO_HOME=str(home / "cargo"),
            CARGO_BUILD_JOBS="1", CARGO_INCREMENTAL="0", CARGO_PROFILE_DEV_DEBUG="0", RUSTFLAGS="-Awarnings",
        )
        assert shutil.which("go", path=rust_env["PATH"]) is None
        observations = w / "observations"
        observations.mkdir()
        rust_crates = {}

        def rust_build(crate, profile):
            flags = [] if profile == "debug" else ["--release"]
            run([tools / "cargo", "build", "--offline", "--locked", "--quiet", *flags], rust_env, where=crate)
            return crate / "target" / profile / "go2rust-output"

        for k, (filename, data, want) in pos.items():
            src = module(w, k, filename, data)
            base = src.parent
            go_prog, crate, repeat = base / "go-bin", base / "native", base / "repeat"
            run(["go", "build", "-p", "1", "-buildvcs=false", "-o", go_prog, "."], env, where=src)
            for out in [crate] + ([repeat] if k == "original" else []):
                run([c, "translate", "--source", src, "--package", ".", "--tests", "omit", "--postprocess", "none", "--out", out], env)
            shutil.rmtree(src)
            if k == "original":
                first = {p.relative_to(crate):p.read_bytes() for p in crate.rglob("*") if p.is_file()}
                second = {p.relative_to(repeat):p.read_bytes() for p in repeat.rglob("*") if p.is_file()}
                assert first == second
                files = json.loads((crate / "go2rust-manifest.json").read_bytes())["files"]
                assert len(files) == 1 and files[0]["go"] == filename and files[0]["sha256"] == PIN_SHA
                assert files[0]["rust"] == "src/ported/variadic-functions.rs"
                assert (crate / files[0]["rust"]).is_file()
            if k == "live":
                seen = observe_live([go_prog], env, want)
            else:
                g = run([go_prog], env, status=2 if k == "trap" else 0)
                assert (b"panic:" in g.stderr) if k == "trap" else not g.stderr
                seen = g.stdout
            assert seen == want, (k, seen, want)
            (observations / f"{k}-go.stdout").write_bytes(seen)
            for profile in ("debug", "release"):
                exe = rust_build(crate, profile)
                if k == "live":
                    seen = observe_live([exe], rust_env, want)
                else:
                    r = run([exe], rust_env, status=101 if k == "trap" else 0)
                    assert (b"panicked" in r.stderr) if k == "trap" else not r.stderr
                    seen = r.stdout
                assert seen == want, (k, profile, seen, want)
                (observations / f"{k}-rust-{profile}.stdout").write_bytes(seen)
                shutil.rmtree(crate / "target")
            rust_crates[k] = crate

        # Identical instrumented crates, except that the mutant removes
        # the single stdout flush. Both signal completion on a separate
        # pipe only after their output operations; the original native
        # runs above remain uninstrumented.
        instrumented = w / "live" / "instrumented"
        mutant = w / "live" / "mutant"
        shutil.copytree(rust_crates["live"], instrumented)
        layer = instrumented / "src/go_slice.rs"
        original_layer = layer.read_bytes()
        name = b"pub(crate) fn flush_variadic_int_stdout"
        flush = b"    let _ = out.flush();\n"
        handshake = (
            b"    let mut witness = std::io::stderr().lock();\n"
            b'    let _ = witness.write_all(b"completed Print writer\\n");\n'
            b"    let _ = witness.flush();\n"
        )
        assert original_layer.count(name) == 1
        before, after = original_layer.split(name, 1)
        assert after.count(flush) == 1
        layer.write_bytes(before + name + after.replace(flush, flush + handshake, 1))
        shutil.copytree(instrumented, mutant)
        mutant_layer = mutant / "src/go_slice.rs"
        mutant_layer.write_bytes(before + name + after.replace(flush, handshake, 1))
        for key, crate, immediate in (
            ("instrumented", instrumented, True), ("missing-flush", mutant, False),
        ):
            exe = rust_build(crate, "release")
            seen = observe_live([exe], rust_env, LIVE, reached=LIVE_REACHED, immediate=immediate)
            (observations / f"live-{key}.stdout").write_bytes(seen)
            (observations / f"live-{key}.reached-writer").write_bytes(LIVE_REACHED)
            shutil.rmtree(crate / "target")

        for k, (data, alternatives) in no.items():
            src = module(w, k, "main.go", data)
            base = src.parent
            go_prog, dest = base / "go-bin", base / "denied"
            run(["go", "build", "-p", "1", "-buildvcs=false", "-o", go_prog, "."], env, where=src)
            go_prog.unlink()
            refusal = run([c, "translate", "--source", src, "--package", ".", "--tests", "omit", "--postprocess", "none", "--out", dest], env, status=2)
            assert not dest.exists() and not dest.is_symlink(), (k, dest)
            err = json.loads(refusal.stderr)
            assert err["code"] == "unsupported" and err["path"] == "main.go", (k, err)
            assert any(want in err["detail"] for want in alternatives), (k, err)
            (observations / f"{k}.refusal.json").write_text(json.dumps(err, sort_keys=True) + "\n")

        if args.evidence:
            args.evidence.mkdir()
            for k, crate in rust_crates.items():
                shutil.copytree(crate, args.evidence / k)
            shutil.copytree(observations, args.evidence / "receipts")
    print("Variadic Functions: unchanged original and focused controls match Go/native debug + release")
    print("Verified raw no-newline stdout before both bounds traps and a live blocked child; missing-flush mutant caught.")
    print(f"{len(no)} Go-valid unproved graphs refused atomically.")


if __name__ == "__main__":
    main()
