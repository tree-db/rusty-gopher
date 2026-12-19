"""Check pinned unchanged Go by Example Recover and scoped Go/Rust controls."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import signal
import subprocess
import tempfile

PIN = "0383d41ee84bd75e07cd5603944af1613477f421"
SOURCE_SHA = "e31f5a9461feee5dfba8631ebda00c7faf6b84d76f4824a17e01c858ac799399"
RUST_SHA = "bd1875234c27f9f0c9f9c700ade69f7e83d25e368f38407d32b4b0e2cbc2426d"
REASON = "defer/recover requires one leading typed string-error recovery into a named result"
HANDLER = 'defer func() { if v := recover(); v != nil { fmt.Println("caught", v, v) } }()'
COMMON = '''package main
import "fmt"
func deepest(s string) {
    fmt.Println("at deepest")
    panic(s)
}
func stepping(s string, boom bool) {
    fmt.Println("at stepping")
    if boom { deepest(s); fmt.Println("UNREACHABLE helper") }
    fmt.Println("normal helper")
}
'''
LEADING = 'package main\nimport "fmt"\n'


def source(fragment):
    return (COMMON + 'func main() { ' + HANDLER + '; ' + fragment + ' }\n').encode()


def witness(table_source, out, err=b"", code=0, refuse=False):
    return (table_source, code, out, err, refuse)


CONTROLS = {
    "nested-with-effects": witness(
        source('stepping("a\\x00\\xff\\nb", true); fmt.Println("UNREACHABLE main")'),
        b"at stepping\nat deepest\ncaught a\x00\xff\nb a\x00\xff\nb\n"),
    "normal-no-panic": witness(
        source('stepping("unused", false); fmt.Println("normal main"); return'),
        b"at stepping\nnormal helper\nnormal main\n"),
    "empty-string-panic": witness(
        source('stepping("", true); fmt.Println("UNREACHABLE")'),
        b"at stepping\nat deepest\ncaught  \n"),
    "nil-panic-refusal": witness(
        (LEADING + 'func main() { ' + HANDLER + '; panic(nil) }\n').encode(),
        b"caught panic called with nil argument panic called with nil argument\n", refuse=True),
    "indirect-recover-refusal": witness(
        (LEADING + 'func main() { defer func(){ if r := indirect(); r != nil { fmt.Println("WRONG",r) } }();'
         'fmt.Println("before panic"); panic("indirect") }\n'
         'func indirect() any { return recover() }\n').encode(),
        b"before panic\n", b"panic: indirect\n", 2, True),
    "nonstring-payload-refusal": witness(
        (LEADING + 'func main() { ' + HANDLER + '; panic(17) }\n').encode(),
        b"caught 17 17\n", refuse=True),
}


def require(ok, problem):
    if not ok:
        raise ValueError(problem)


def digest(data):
    return hashlib.sha256(data).hexdigest()


def run(args, cwd, env, timeout=40, dispatch=True):
    p = subprocess.Popen([str(x) for x in args], cwd=cwd, env=env, stdin=subprocess.DEVNULL,
                         stdout=subprocess.PIPE, stderr=subprocess.PIPE, start_new_session=True)
    try:
        stdout, stderr = p.communicate(timeout=timeout)
    except subprocess.TimeoutExpired:
        try:
            os.killpg(p.pid, signal.SIGKILL)
        except ProcessLookupError:
            pass
        p.communicate()
        raise RuntimeError(f"timed out: {args[0]}")
    if dispatch:
        require(p.returncode == 0, (args, p.returncode, stdout, stderr))
    return p.returncode, stdout, stderr


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("pinned_snapshot", type=Path)
    ap.add_argument("compiler", type=Path)
    ap.add_argument("compiler_sha")
    ap.add_argument("new_output", type=Path)
    a = ap.parse_args()
    snapshot = a.pinned_snapshot.resolve(strict=True)
    compiler = a.compiler.resolve(strict=True)
    output = a.new_output.absolute()
    require(not os.path.lexists(output) and digest(compiler.read_bytes()) == a.compiler_sha, "new output and compiler SHA required")
    raw = (snapshot / "examples/recover/recover.go").read_bytes()
    require(digest(raw) == SOURCE_SHA, "pinned original source changed")
    original = witness(raw, b"Recovered. Error:\n a problem\n")
    go, rustup = (shutil.which(tool) for tool in ("go", "rustc"))
    require(go and rustup, "pinned Go and Rust required")
    go_env = {k: v for k, v in os.environ.items() if k in ("HOME", "PATH", "GOCACHE", "GOMODCACHE", "LD_LIBRARY_PATH")}
    # Explicit facility for a reviewer's already approved private read-through Go cache.
    if bridge := os.environ.get("RG_RECOVER_GOCACHEPROG"):
        go_env["GOCACHEPROG"] = bridge
    go_env.update(GOENV="off", GOWORK="off", GOFLAGS="", GOEXPERIMENT="", GOTOOLCHAIN="local",
                  GOPROXY="off", GOSUMDB="off", GOOS="linux", GOARCH="amd64", GOAMD64="v1",
                  GOMAXPROCS="1", CGO_ENABLED="0", GOTELEMETRY="off", GOTRACEBACK="none")
    require(run((go, "version"), snapshot, go_env)[1] == b"go version go1.26.3 linux/amd64\n", "Go compiler mismatch")
    require(b": go1.26.3\n" in run((go, "version", "-m", compiler), snapshot, go_env)[1].split(b"\t", 1)[0],
            "translator compiler must be built with Go 1.26.3")
    rustenv = dict(os.environ, RUSTUP_AUTO_INSTALL="0")
    rust = Path(run((rustup, "--print", "sysroot"), snapshot, rustenv)[1].decode().strip()) / "bin/rustc"
    require(digest(rust.read_bytes()) == RUST_SHA, "native rustc mismatch")
    output.mkdir()
    tools = output / "native-tools"
    tools.mkdir()
    for dep in ("cc", "gcc", "as", "ld", "ar"):
        if path := shutil.which(dep):
            (tools / dep).symlink_to(Path(path).resolve(strict=True))
    native = dict(PATH=str(tools), HOME=str(output), LANG="C.UTF-8", TZ="UTC", GOTRACEBACK="none")
    require(not shutil.which("go", path=native["PATH"]), "native PATH contains Go")
    report = []
    for slug, (data, code, stdout, stderr, refuse) in {"recover": original, **CONTROLS}.items():
        case = output / slug
        case.mkdir()
        generated = case / "generated"
        with tempfile.TemporaryDirectory(dir=case) as td:
            tmp = Path(td)
            gp = tmp / "source"
            gp.mkdir()
            name = "recover.go" if slug == "recover" else "main.go"
            (gp / name).write_bytes(data)
            (gp / "go.mod").write_text("module example.invalid/recoverproof\n\ngo 1.26.3\n")
            env = dict(go_env, TMPDIR=td, GOTMPDIR=td)
            bare = dict(native, TMPDIR=td)
            gbin = tmp / "reference"
            run((go, "build", "-p", "1", "-buildvcs=false", "-ldflags=-s -w", "-o", gbin, "."), gp, env)
            expected = (code, stdout, stderr)
            got = run((gbin,), tmp, bare, timeout=8, dispatch=False)
            require(got == expected, (slug, "Go oracle", got, expected))
            (case / "go.stdout").write_bytes(got[1])
            (case / "go.stderr").write_bytes(got[2])
            (case / "go.exit").write_text(str(got[0]) + "\n")
            rc, op, er = run((compiler, "translate", "--source", gp, "--package", ".", "--tests", "omit",
                              "--postprocess", "none", "--out", generated), gp, env, dispatch=False)
            if refuse:
                require(rc == 2 and not op and not os.path.lexists(generated), (slug, "atomic refusal", rc, op, er))
                why = json.loads(er)
                require(why["code"] == "unsupported" and why["detail"] == REASON and
                        why["path"] == name and why["line"] and why["column"], (slug, why))
                (case / "refusal.json").write_bytes(er)
                report.append(dict(case=slug, Go_exit=code, result="atomic refusal outside supported scope"))
                continue
            require(rc == 0, (slug, "translation", rc, op, er))
            manifest = json.loads((generated / "go2rust-manifest.json").read_bytes())
            files = manifest["files"]
            require(len(files) == 1 and files[0]["go"] == name and files[0]["sha256"] == digest(data) and
                    (generated / files[0]["rust"]).is_file(), (slug, "manifest"))
            shutil.rmtree(gp)
            gbin.unlink()
            re = dict(bare)
            if "LD_LIBRARY_PATH" in os.environ:
                re["LD_LIBRARY_PATH"] = os.environ["LD_LIBRARY_PATH"]
            for profile, level in (("debug", "0"), ("release", "3")):
                rbin = tmp / "native"
                run((rust, "--edition=2021", "-Awarnings", "-C", "debuginfo=0", "-C", f"opt-level={level}",
                     "-C", "panic=unwind", "--crate-name", "go2rust_output",
                     generated / "src/main.rs", "-o", rbin), tmp, re)
                got = run((rbin,), tmp, bare, timeout=8)
                require(got == expected, (slug, profile, got, expected))
                (case / f"{profile}.stdout").write_bytes(got[1])
                (case / f"{profile}.stderr").write_bytes(got[2])
                (case / f"{profile}.exit").write_text(str(got[0]) + "\n")
            report.append(dict(case=slug, Go_exit=code, result="exact stock Go / native Rust debug + release"))
    (output / "summary.json").write_text(json.dumps(dict(upstream=PIN, source_sha256=SOURCE_SHA,
        compiler_sha256=a.compiler_sha, rustc_sha256=RUST_SHA, results=report), indent=2) + "\n")


if __name__ == "__main__":
    main()
