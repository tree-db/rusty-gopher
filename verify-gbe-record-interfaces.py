#!/usr/bin/env python3
"""One paired replay for the pinned unchanged record/interface lessons."""
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

if not __debug__:
    raise SystemExit("record-interface verifier requires active Python assertions")

PINS = {
    "custom-errors": ("de76d14d3b33cef9130806d03eed7b4b0313d5c2", "88886635c0867df55b7fcc2680e2c5d346799129b3ea258e0b717d9170a40c3f", 42, "generic function values are not lowered"),
    "interfaces": ("b6844f3769888c5041b5b1f07b54c85f0b6fa618", "87e2b22c1f64bf33ac25a8ae109769745d9153a666d7ae2a8a7c1dcc43cef8a4", 49, "non-scalar or named type"),
    "struct-embedding": ("d86709e28b1c9e89cc1a22621f68de286b8856ee", "01fbc16e4bdf89569b9045bbe28f14eaf2e93276edfd06d8d6b1ed3054d06847", 16, "unsupported format verb for this value"),
}
SCOPE = b'''package main

import "fmt"

type face interface { Describe() string }
type base struct { num int; label string }
func (b base) Describe() string { return fmt.Sprintf("%v:%v", b.num, b.label) }
type outer struct {base; code bool}
type alternate struct {label string}
func (a alternate) Describe() string { return a.label }

func main(){
    b := outer{base{3, "raw\\x00\\xff"}, true}
    var d face = b
    b.num = 7
    b.label = "changed"
    fmt.Println(d)
    typed, yes := d.(outer)
    other, no := d.(alternate)
    fmt.Println(yes, typed.num, no, other.label)
    fmt.Println(b.Describe())
    d = alternate{"second"}
    fmt.Println(d.Describe())
    var empty face
    fmt.Println(empty)
    _, ok := empty.(outer)
    fmt.Println(ok)
    type lexical interface { Describe() string }
    var local lexical = b
    fmt.Println(local.Describe())
}
'''
NEG_BASE = b'''package main

import "fmt"

type face interface { Name() string }
type item struct {label string}
func (i item) Name() string { return i.label }
'''
DENIALS = {
    "assert-one": (
        NEG_BASE.replace(b'import "fmt"\n', b'') + b'func main() { var x face = item{"yes"}; _ = x.(item) }\n',
        b"record-value interface assertion requires comma-ok form",
    ),
    "custom-fmt": (
        NEG_BASE + b'func (i item) String() string { return "custom" }\nfunc main() { var x face = item{"yes"}; fmt.Println(x) }\n',
        b"does not dispatch Format, String, Error or GoString",
    ),
    "embedding-pointer": (
        NEG_BASE + b'type outer struct {*item}\nfunc main() { var x face = item{"yes"}; y := outer{&item{"no"}}; fmt.Println(x.Name(), y.Name()) }\n',
        b"embedded or tagged field",
    ),
    "grouped-builtin": (
        NEG_BASE + b'func n(s string) int { return (len)(s) }\nfunc main() { var x face = item{"yes"}; fmt.Println(x.Name(), n("x")) }\n',
        b"parenthesized builtin is not lowered with closed record-value interfaces",
    ),
    "spare-capacity": (
        NEG_BASE + b'//go:noinline\nfunc spare(s string) byte { b:=[]byte(s); b[0]=7; return b[:4][3]+b[0] }\nfunc main(){ var x face = item{"yes"}; fmt.Println(x.Name(), spare("x")) }\n',
        b"unmodeled slice capacity",
    ),
}
ERROR_SCOPE = b'''package main

import ("errors"; "fmt")

type issue struct { number int; text string }
func (i *issue) Error() string { return fmt.Sprintf("%d:%s", i.number, i.text) }

func main() {
    issuePtr := &issue{3, "raw\\x00\\xff"}
    var err error = issuePtr
    wrapped := fmt.Errorf("outer: %w", err)
    issuePtr.number = 7
    got, ok := errors.AsType[*issue](wrapped)
    fmt.Println(ok)
    fmt.Println(got.number)
    fmt.Println(err)
    fmt.Println(wrapped)
    var typedNil *issue
    var boxedNil error = typedNil
    p, yes := errors.AsType[*issue](boxedNil)
    fmt.Println(yes, p == nil, boxedNil == nil)
    fmt.Println(boxedNil)
    var nilErr error
    _, no := errors.AsType[*issue](nilErr)
    fmt.Println(no)
    _, miss := errors.AsType[*issue](errors.New("other"))
    fmt.Println(miss)
}
'''
NIL_ERROR_FIELD = b'''package main

import ("errors"; "fmt")
type issue struct { number int }
func (i *issue) Error() string { return fmt.Sprintf("%d", i.number) }

func main() {
    var ptr *issue
    var err error = ptr
    p, hit := errors.AsType[*issue](err)
    fmt.Println(hit, p == nil)
    fmt.Println(err)
}
'''
DENIALS["nil-safe-error"] = (
    NIL_ERROR_FIELD.replace(b'fmt.Sprintf("%d", i.number)', b'fmt.Sprintf("constant")'),
    b"with an evaluated receiver field",
)
DENIALS["custom-as-hook"] = (
    b'''package main

import ("errors"; "fmt")
type issue struct { number int }
func (i *issue) Error() string { return fmt.Sprintf("%d", i.number) }
func (i *issue) As(target any) bool { return false }
func main(){ var err error = &issue{3}; _, ok := errors.AsType[*issue](err); fmt.Println(ok) }
''',
    b"errors.AsType requires a direct scalar-field Error method without custom hooks",
)
DENIALS["live-table-error"] = (
    b'''package main

import ("errors"; "fmt")
type Issue struct { Number int }
func (i *Issue) Error() string { return fmt.Sprintf("%d", i.Number) }
var Rows = []Issue{{Number: 1}, {Number: 1}}

func main() {
    var a error = &Rows[0]
    var b error = &Rows[1]
    var sameRow error = &Rows[0]
    var p *Issue
    var boxedNil error = p
    _, hit := errors.AsType[*Issue](a)
    fmt.Println(hit, a == b, a == boxedNil, a == sameRow)
}
''',
    b"errors.AsType record-pointer graphs cannot compare live record-table pointer identities",
)
DENIALS["first-class-as-type"] = (
    b'''package main

import ("errors"; "fmt")
type issue struct { number int }
func (i *issue) Error() string { return fmt.Sprintf("%d", i.number) }

func main() {
    var e error = &issue{3}
    _, direct := errors.AsType[*issue](e)
    saved := errors.AsType[*issue]
    _, indirect := saved(e)
    fmt.Println(direct, indirect)
}
''',
    b"generic function values are not lowered",
)
PINNED_UPSTREAM = "0383d41ee84bd75e07cd5603944af1613477f421"


def run(*args, cwd=None, env=None, timeout=50, check=True):
    p = subprocess.run(args, cwd=cwd, env=env, stdout=subprocess.PIPE, stderr=subprocess.PIPE, timeout=timeout)
    if check and p.returncode:
        raise AssertionError((args, p.returncode, p.stdout[-4000:], p.stderr[-4000:]))
    return p


def sha(b):
    return hashlib.sha256(b).hexdigest()


def emit(c, src, out, env, check=True):
    return run(str(c), "translate", "--source", str(src), "--package", ".", "--tests", "omit",
               "--postprocess", "none", "--out", str(out), env=env, check=check)


def check_refusal(p, out, name, detail, line=None):
    assert p.returncode == 2 and not out.exists() and not out.is_symlink(), p
    diag = json.loads(p.stderr or p.stdout)
    assert diag["code"] == "unsupported" and diag["path"] == name, diag
    assert detail in diag["detail"].encode(), diag
    if line:
        assert diag["line"] == line, diag
    return diag


def main():
    assert len(sys.argv) in (4, 5), "usage: verify-gbe-record-interfaces.py OLD NEW PINNED_UPSTREAM [EVIDENCE]"
    old, new, upstream = [Path(s).resolve(strict=True) for s in sys.argv[1:4]]
    dest = Path(sys.argv[4]).absolute() if len(sys.argv) == 5 else None
    assert dest is None or not (dest.exists() or dest.is_symlink())
    env = dict(os.environ)
    for v in ("GOROOT", "GOCACHEPROG", "GODEBUG", "GOCOMPILEDEBUG", "GOTMPDIR", "GOTOOLDIR"):
        env.pop(v, None)
    env.update(GOENV="off", GOWORK="off", GOOS="linux", GOARCH="amd64", GOAMD64="v1",
               CGO_ENABLED="0", GOTOOLCHAIN="local", GOFLAGS="", GOEXPERIMENT="", GOMAXPROCS="1",
               GOTELEMETRY="off", GOPROXY="off", GOSUMDB="off", RUSTUP_AUTO_INSTALL="0")
    if helper := env.get("RG_RECORD_INTERFACES_GOCACHEPROG"):
        env["GOCACHEPROG"] = helper
    assert run("go", "version", env=env).stdout.split()[2:4] == [b"go1.26.3", b"linux/amd64"]
    for c in (old, new):
        assert run("go", "version", "-m", str(c), env=env).stdout.splitlines()[0].split()[-1] == b"go1.26.3"
    rust = Path(run("rustc", "--print", "sysroot", env=env).stdout.decode().strip()) / "bin"
    assert run(str(rust / "rustc"), "--version", env=env).stdout.split()[1] == b"1.93.1"
    receipt = {"upstream": PINNED_UPSTREAM, "old": sha(old.read_bytes()), "new": sha(new.read_bytes()), "originals": {}, "controls": {}}
    with tempfile.TemporaryDirectory(prefix="rg-record-iface-") as td:
        w = Path(td)
        tools = w / "tools"
        tools.mkdir()
        home = w / "home"
        home.mkdir()
        for t in ("cargo", "rustc", "rustdoc"):
            (tools / t).symlink_to((rust / t).resolve(strict=True))
        for t in ("cc", "gcc", "as", "ar", "ld"):
            (tools / t).symlink_to(Path(shutil.which(t, path=env["PATH"])).resolve(strict=True))
        rust_env = {"PATH": str(tools), "HOME": str(home), "CARGO_HOME": str(home / "cargo"),
                    "CARGO_INCREMENTAL": "0", "CARGO_BUILD_JOBS": "1", "CARGO_PROFILE_DEV_DEBUG": "0", "RUSTFLAGS": "-Awarnings"}
        assert shutil.which("go", path=rust_env["PATH"]) is None
        generated = w / "generated"
        generated.mkdir()
        def program(slug, name, data, good=True, expected=None, baseline=None):
            base = w / slug
            base.mkdir()
            src = base / "go"
            src.mkdir()
            (src / "go.mod").write_text(f"module example.invalid/gobyexample/{slug}\n\ngo 1.26.3\n")
            (src / name).write_bytes(data)
            app = base / "oracle"
            run("go", "build", "-buildvcs=false", "-p", "1", "-o", str(app), ".", cwd=src, env=env)
            if baseline:
                reject = base / "old-refused"
                pre = check_refusal(emit(old, src, reject, env, False), reject, name, baseline[1], baseline[0])
            out = generated / slug
            oracle = run(str(app), cwd=base, env={})
            assert oracle.stderr == b"", oracle.stderr
            if slug == "error-nil-field":
                assert oracle.stdout == b"true true\n<nil>\n", (slug, oracle.stdout)
            if not good:
                if slug == "first-class-as-type":
                    assert oracle.stdout == b"true true\n", (slug, oracle.stdout)
                if slug == "nil-safe-error":
                    assert oracle.stdout == b"true true\nconstant\n", (slug, oracle.stdout)
                if slug == "live-table-error":
                    assert oracle.stdout == b"true false false true\n", (slug, oracle.stdout)
                if slug == "spare-capacity":
                    assert oracle.stdout == b"yes 7\n", (slug, oracle.stdout)
                diag = check_refusal(emit(new, src, out, env, False), out, name, expected)
                return {"valid_go_stdout_sha256": sha(oracle.stdout), "diagnostic": diag}
            assert sha(data) == sha((src / name).read_bytes())
            emit(new, src, out, env)
            emit(new, src, base / "repeat", env)
            def tree(d):
                return {str(p.relative_to(d)): sha(p.read_bytes()) for p in d.rglob("*") if p.is_file()}
            assert tree(out) == tree(base / "repeat"), slug
            manifest = json.loads((out / "go2rust-manifest.json").read_text())["files"]
            assert len(manifest) == 1 and manifest[0]["go"] == name and manifest[0]["sha256"] == sha(data), manifest
            assert manifest[0]["rust"] == "src/ported/" + str(Path(name).with_suffix(".rs")), manifest
            assert not any(out.rglob("*.go"))
            if slug in ("custom-errors", "error-scope", "error-nil-field"):
                err_source = (out / "src/go_error.rs").read_bytes()
                assert b"fn as_RecordError_" in err_source and b".same_scalar_slot(" in err_source, slug
            else:
                ledger = json.loads((out / "go2rust-scalar-interfaces.json").read_text())
                assert any(x.get("record_value_variants") for x in ledger), ledger
            shutil.rmtree(src)
            app.unlink()
            for profile, flags in (("debug", ()), ("release", ("--release",))):
                run("cargo", "build", "--offline", "--locked", "--quiet", *flags, cwd=out, env=rust_env, timeout=90)
                got = run(str(out / "target" / profile / "go2rust-output"), cwd=base, env={})
                assert (got.returncode, got.stdout, got.stderr) == (oracle.returncode, oracle.stdout, oracle.stderr), (slug, profile, got.stdout, oracle.stdout, got.stderr)
                shutil.rmtree(out / "target")
            (base / "stdout").write_bytes(oracle.stdout)
            return {"stdout_sha256": sha(oracle.stdout), "bytes": len(oracle.stdout), "rust": tree(out),
                    **({"baseline_refusal": pre} if baseline else {})}

        for slug, (blob, digest, line, text) in PINS.items():
            path = upstream / "examples" / slug / (slug + ".go")
            data = path.read_bytes()
            assert sha(data) == digest
            assert run("git", "hash-object", "--no-filters", str(path), env=env).stdout.strip().decode() == blob
            receipt["originals"][slug] = program(slug, path.name, data, baseline=(line, text.encode()))
        receipt["controls"]["scope"] = program("scope", "main.go", SCOPE)
        receipt["controls"]["error-scope"] = program("error-scope", "main.go", ERROR_SCOPE)
        receipt["controls"]["error-nil-field"] = program("error-nil-field", "main.go", NIL_ERROR_FIELD)
        for slug, (src, text) in DENIALS.items():
            receipt["controls"][slug] = program(slug, "main.go", src, good=False, expected=text)
        if dest:
            dest.mkdir()
            shutil.copytree(generated, dest / "generated")
            for slug in (*PINS, "scope", "error-scope", "error-nil-field"):
                shutil.copyfile(w / slug / "stdout", dest / (slug + ".stdout"))
            (dest / "receipt.json").write_text(json.dumps(receipt, indent=2, sort_keys=True) + "\n")
        print("PASS pinned Interfaces, Struct Embedding and Custom Errors; exact default Go and Go-free Rust debug/release; 3 positive and 9 atomic scope controls.")


if __name__ == "__main__":
    main()
