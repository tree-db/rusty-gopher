#!/usr/bin/env python3
"""Replay pinned Go by Example File Paths and lexical Linux adapter guards.

Usage: verify-lexical-filepaths.py /path/to/go2rust /path/to/gobyexample [--go-only]
Requires Go 1.26.3 Linux/amd64 v1, Rust 1.93.1, and the system C linker.
"""
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

UPSTREAM_SHA = "c36d61ae8a805c0c36f3c41f0d68e4f03128a026b0f74de5751d9d162f13bd7b"
FEATURE = "Linux lexical filepath"
PROFILE = "go1.26.3-linux-amd64-v1"
PROFILE_FIELDS = ["GOVERSION", "GOOS", "GOARCH", "GOAMD64", "GOEXPERIMENT", "GOFLAGS"]
EXPECTED = (b"p: dir1/dir2/filename\ndir1/filename\ndir1/filename\n"
            b"Dir(p): dir1/dir2\nBase(p): filename\nfalse\ntrue\n.json\nconfig\nt/file\n../c/t/file\n")


def run(argv, cwd, env, status=0):
    proc = subprocess.run(argv, cwd=cwd, env=env, capture_output=True, timeout=120)
    if proc.returncode != status:
        raise AssertionError((argv, proc.returncode, proc.stdout, proc.stderr))
    return proc


def rust_env(base, env):
    assert run(["rustc", "--version"], base, env).stdout.split()[1] == b"1.93.1"
    root = Path(os.fsdecode(run(["rustc", "--print", "sysroot"], base, env).stdout.strip())) / "bin"
    tools, home = base / "tools", base / "home"
    tools.mkdir()
    home.mkdir()
    for tool in ("cargo", "rustc", "rustdoc"):
        (tools / tool).symlink_to((root / tool).resolve(strict=True))
    for tool in ("cc", "gcc", "as", "ld", "ar"):
        found = shutil.which(tool)
        if found is None:
            raise AssertionError(f"no linker tool: {tool}")
        (tools / tool).symlink_to(Path(found).resolve(strict=True))
    assert shutil.which("go", path=str(tools)) is None
    rs = dict(env, PATH=str(tools), HOME=str(home), RUSTFLAGS="-Awarnings")
    rs.pop("GOROOT", None)
    return rs


def profile_shim(directory, env, field, reported):
    # Delegate all real compiler work to the pinned Go binary. Change only
    # one 'go env' result to test the adapter gate, not an older Go runtime.
    directory.mkdir()
    real_go = shutil.which("go", path=env["PATH"])
    assert real_go
    shim = directory / "go"
    shim.write_text(f"""#!{sys.executable}
import json, os, subprocess, sys
argv = [{real_go!r}, *sys.argv[1:]]
if sys.argv[1:] == {["env", "-json", *PROFILE_FIELDS]!r}:
    fields = json.loads(subprocess.check_output(argv))
    fields[{field!r}] = {reported!r}
    print(json.dumps(fields))
else:
    os.execv(argv[0], argv)
""")
    shim.chmod(0o755)
    return dict(env, PATH=str(directory) + os.pathsep + env["PATH"])


def goquote(path):
    return '"' + "".join(f"\\x{v:02x}" for v in path) + '"'


def matrix():
    paths = [
        b"", b".", b"..", b"/", b"///", b"//./", b"../../", b"/../../", b"./.",
        b"a", b"ab", b"a/b", b"a/../b", b"b/../a/", b"a//b/", b"///a//b",
        b"../a", b"../../b", b"../..", b"../../a/../", b"/a/../b/.",
        b".hidden", b"dir/.hidden", b"dir/file.tar.gz", b"trailing.",
        b"ending.../", b"a.b/dir", b"foo\\bar\\a.exe", b"C:\\Windows",
        b"a/\x00.txt", b"/\xff/\x80.", b"../\xff", b"\xc0\x80.a", "ä/.é".encode(),
    ]
    return ('''package main
import (
	"fmt"
	fp "path/filepath"
	st "strings"
)

func unary(a string) {
	suffix := fp.Ext(a)
	fmt.Println("u", fp.Dir(a), fp.Base(a), fp.IsAbs(a), suffix, st.TrimSuffix(a, suffix))
}
func binary(a,b string) {
	fmt.Println("join:", fp.Join(a,b))
	got, err := fp.Rel(a,b)
	if err == nil {
		fmt.Println("rel:", got)
	} else {
		fmt.Println("error:", got, err.Error())
	}
}
func pairOfFailures() {
	_, e1 := fp.Rel("/x", "m")
	_, e2 := fp.Rel("/x", "m")
	e3 := e1
	fmt.Println(e1 == e2, e1 == e3, e1.Error())
}
func main() {
	fmt.Println("empty:", fp.Join(), fp.Join("", "", ""), fp.Join("", "/b"))
	fmt.Println("later root:", (fp.Join)("a", "/b"), fp.Join("/a", "/b"))
	fmt.Println("explicit suffix:", st.TrimSuffix("x\\xff", "\\xff"), st.TrimSuffix("x\\xff", "y"), st.TrimSuffix("x", ""))
	pairOfFailures()
''' + "\n".join(f"unary({goquote(p)})" for p in paths) + "\n" +
            "\n".join(f"binary({goquote(a)}, {goquote(b)})" for a in paths for b in paths) +
            "\n}\n").encode(), len(paths)


def file(code):
    return code.encode()


def main():
    go_only = len(sys.argv) == 4 and sys.argv[-1] == "--go-only"
    if not go_only and len(sys.argv) != 3:
        raise SystemExit(__doc__)
    binary, upstream = (Path(a).resolve() for a in sys.argv[1:3])
    original = (upstream / "examples/file-paths/file-paths.go").read_bytes()
    assert hashlib.sha256(original).hexdigest() == UPSTREAM_SHA
    env = dict(os.environ, GOENV="off", GOWORK="off", GOFLAGS="", GOEXPERIMENT="",
               GOTOOLCHAIN="local", GOPROXY="off", GOSUMDB="off", GOOS="linux",
               GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0", GOMAXPROCS="1",
               CARGO_NET_OFFLINE="true")
    for name in ("GODEBUG", "GOCOMPILEDEBUG", "CARGO_HOME", "CARGO_TARGET_DIR",
                 "RUSTC", "RUSTDOC", "RUSTUP_HOME", "RUSTFLAGS", "RUSTC_WRAPPER",
                 "RUSTC_WORKSPACE_WRAPPER", "CARGO_ENCODED_RUSTFLAGS",
                 "RUSTDOCFLAGS", "CARGO_BUILD_TARGET"):
        env.pop(name, None)
    assert run(["go", "env", "GOVERSION"], Path.cwd(), env).stdout == b"go1.26.3\n"
    matrix_source, path_count = matrix()
    positives = {"original": ("file-paths.go", original, 2), "matrix": ("matrix.go", matrix_source, 0)}

    def simple(body, extra=""):
        return file('package main\nimport fp "path/filepath"\n' + extra + "\nfunc main() { " + body + " }\n")

    proof = FEATURE + " does not lower reachable or unproved panic(error)"
    shared = {"z_main.go": simple('_ = fp.Join("a","b")')}
    negatives = {
        "dynamic_panic": ({"main.go": simple('attempt("a")', '''
func attempt(s string) { _, e := fp.Rel(s,"/x"); if e != nil { panic(e) } }
''')}, "main.go", proof),
        "constant_failed_panic": ({"main.go": simple('_, e := fp.Rel("a","/x"); if e != nil { panic(e) }')},
                                  "main.go", proof),
        "overwritten_panic": ({"main.go": simple(
            '_, e := fp.Rel("a","a/b"); _, e = fp.Rel("/x","a"); if e != nil { panic(e) }')}, "main.go", proof),
        "separate_statement": ({"main.go": simple(
            '_, e := fp.Rel("a","a/b"); _ = fp.Join("u","v"); if e != nil { panic(e) }')}, "main.go", proof),
        "join_spread": ({"main.go": simple('_ = fp.Join([]string{"a","/b"}...)')},
                        "main.go", "not an ellipsis"),
        "join_tuple": ({"main.go": simple('_ = fp.Join(pair())', '''
func pair() (string,string) { return "a","b" }
''')}, "main.go", "not a tuple"),
        "no_filesystem_abs": ({"main.go": simple('_ = fp.Join("u","v"); _, _ = fp.Abs("relative")')},
                              "main.go", "nonlocal selector"),
        "no_function_value": ({"main.go": simple('_ = fp.Join("u","v"); f := fp.Ext; _ = f("a.t")')},
                              "main.go", "nonlocal selector"),
        "early_grouped_len": (dict(shared, **{"a_prior.go": file('package main\nfunc prior(s string) int { return (len)(s) }')}),
                              "a_prior.go", "parenthesized builtin is not lowered with " + FEATURE),
        "early_dynamic_cap": (dict(shared, **{"a_prior.go": file('package main\nfunc prior(s string) int { return cap([]byte(s)) }')}),
                              "a_prior.go", "dynamic string-to-byte conversion may expose unmodeled slice capacity"),
        "early_sibling_order": (dict(shared, **{"a_prior.go": file('''package main
func poke(b []byte) int { b[0] = 7; return 3 }
func prior(n int, b []byte) int { return 10/n + poke(b) }
''')}), "a_prior.go", FEATURE + " graph mixes calls with potentially trapping operands"),
    }
    profiles = {"GOVERSION": "go1.25.1", "GOOS": "darwin", "GOARCH": "arm64",
                "GOAMD64": "v3", "GOEXPERIMENT": "loopvar", "GOFLAGS": "-trimpath"}
    with tempfile.TemporaryDirectory(prefix="lexical-paths-") as tmp:
        work = Path(tmp)
        native = None if go_only else rust_env(work, env)
        if not go_only:
            for field, reported in profiles.items():
                base = work / ("profile-" + field.lower())
                source, out = base / "go", base / "rust"
                source.mkdir(parents=True)
                (source / "go.mod").write_text("module example.invalid/lexpaths/profile\n\ngo 1.26.3\n")
                (source / "main.go").write_bytes(simple('_ = fp.Join("a","b")'))
                options = [str(binary), "translate", "--source", str(source), "--package", ".",
                           "--tests", "omit", "--postprocess", "none", "--out", str(out)]
                proc = run(options, base, profile_shim(base / "bin", env, field, reported), status=2)
                diag = json.loads(proc.stderr)
                assert diag["code"] == "unsupported" and diag["path"] == "main.go", diag
                assert FEATURE + " requires profile " + PROFILE in diag["detail"], diag
                assert f"want {field}=" in diag["detail"] and f"got {json.dumps(reported)}" in diag["detail"], diag
                assert not os.path.lexists(out)
        cases = [(k, {filename: source}, (filename, guards), None)
                 for k, (filename, source, guards) in positives.items()]
        cases += [(k, files, None, (path, reason)) for k, (files, path, reason) in negatives.items()]
        for key, files, pos, neg in cases:
            base = work / key
            source, out = base / "go", base / "rust"
            source.mkdir(parents=True)
            (source / "go.mod").write_text(f"module example.invalid/lexpaths/{key}\n\ngo 1.26.3\n")
            for filename, data in files.items():
                (source / filename).write_bytes(data)
            translate = [str(binary), "translate", "--source", str(source), "--package", ".",
                         "--tests", "omit", "--postprocess", "none", "--out", str(out)]
            if neg is not None:
                run(["go", "build", "-buildvcs=false", "-o", str(base / "go-valid"), "."], source, env)
                if go_only:
                    continue
                path, reason = neg
                proc = run(translate, base, env, status=2)
                diag = json.loads(proc.stderr)
                assert diag["code"] == "unsupported" and diag["path"] == path and reason in diag["detail"], diag
                assert not os.path.lexists(out)
                continue
            go = run(["go", "run", "-buildvcs=false", "."], source, env)
            assert not go.stderr
            if key == "original":
                assert go.stdout == EXPECTED, go.stdout
            else:
                assert go.stdout.count(b"join:") == path_count ** 2
                assert b"later root: a/b /a/b\n" in go.stdout
                assert b"false true Rel: can't make m relative to /x\n" in go.stdout
                assert b"\xff" in go.stdout and b"\x00" in go.stdout
            if go_only:
                continue
            run(translate, base, env)
            filename, guards = pos
            manifest = json.loads((out / "go2rust-manifest.json").read_text())["files"]
            assert len(manifest) == 1 and manifest[0]["go"] == filename
            assert manifest[0]["sha256"] == hashlib.sha256(files[filename]).hexdigest()
            assert (out / manifest[0]["rust"]).is_file()
            receipt = json.loads((out / "go2rust-lexical-filepath.json").read_text())
            assert receipt["profile"] == PROFILE, receipt
            assert receipt["constant_rel_nil_error_guards"] == guards, receipt
            assert receipt["operations"] == ["join", "dir", "is_abs", "ext", "rel", "trim_suffix"], receipt
            shutil.rmtree(source)
            for flags in ([], ["--release"]):
                rust = run(["cargo", "run", "--offline", "--locked", "--quiet", *flags], out, native)
                assert (go.stdout, go.stderr) == (rust.stdout, rust.stderr), (key, flags, go, rust)
    qualifier = "Go only" if go_only else "Go and Go-free Rust debug/release"
    fences = "" if go_only else f"; {len(profiles)} profile metadata refusals"
    print(f"PASS ({qualifier}): unchanged File Paths; {path_count} unary and {path_count**2} path pairs; {len(negatives)} valid-Go boundaries{fences}")


if __name__ == "__main__":
    main()
