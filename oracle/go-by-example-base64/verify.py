#!/usr/bin/env python3
"""Verify the pinned Go by Example Base64 lesson and the actual emitted adapter."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import random
import shutil
import subprocess
import tempfile

PIN = "0383d41ee84bd75e07cd5603944af1613477f421"
UPSTREAM = "examples/base64-encoding/base64-encoding.go"
BLOB = "d5a0b9b1f21a574f2d42f8d6642bbe96bfae5a3e"
SHA = "d7829f6e593ead8c7290f4c136ba4a2a4bcd21c689c75b154fdc0f5bd9fdb9c0"
ORIGINAL = b"YWJjMTIzIT8kKiYoKSctPUB+\nabc123!?$*&()'-=@~\n\nYWJjMTIzIT8kKiYoKSctPUB-\nabc123!?$*&()'-=@~\n"


def invoke(args, where, env, status=0):
    p = subprocess.run(args, cwd=where, env=env, capture_output=True, timeout=90)
    assert p.returncode == status, (args, p.returncode, p.stdout[-2000:], p.stderr)
    return p


def pinned_source(upstream, env, snapshot):
    if snapshot:
        path = upstream / UPSTREAM
        if not path.is_file():
            raise ValueError(f"missing pinned snapshot file: {UPSTREAM}")
        original = path.read_bytes()
        mode = "snapshot bytes (no Git revision traversal)"
    else:
        original = invoke(["git","--no-replace-objects","show",f"{PIN}:{UPSTREAM}"], upstream, env).stdout
        mode = "pinned Git commit"
    if hashlib.sha256(original).hexdigest() != SHA:
        raise ValueError(f"{mode}: {UPSTREAM} SHA-256 differs from pinned source")
    blob = b"blob " + str(len(original)).encode("ascii") + b"\0" + original
    if hashlib.sha1(blob).hexdigest() != BLOB:
        raise ValueError(f"{mode}: {UPSTREAM} Git blob differs from pinned source")
    return original, mode


def q(x):
    return '"' + ''.join(f"\\x{b:02x}" for b in x) + '"'


def tape():
    fixed = [
        b"", b"\r", b"\r\n\r\n", b"A", b"AA", b"AAA", b"AAAA",
        b"AA=", b"AA=\n", b"AA=X", b"AA=\nX", b"AAA=X", b"AA==X",
        b"AA==\r\nX", b"AAA=\r\nX", b"AAAA\r\nAA=X", b"A\r\nA",
        b"=AAA", b"A=AA", b"AA===", b"AA==\x00", b"!AAA", b"A\xffAA",
        b"AB==", b"AAB=", b"////", b"____", b"/+//", b"_-__", b"AAA ",
        b"AAAA" * 128 + b"AA==!", b"A\r" * 16, b"AAAA" * 16 + b"\xff",
    ]
    rng = random.Random(1982026)
    alphabet = b"ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/-_="
    raw = [bytes(rng.choice(alphabet + b"\n\r!\x00\xff") for _ in range(rng.randrange(84))) for _ in range(768)]
    edges = [b"qQ==".replace(b"Q", bytes([i])) for i in alphabet[:-1]]
    cases = fixed + raw + edges
    return ('''
package main
import (
    b64 "encoding/base64"
    "errors"
    "fmt"
)
func note(s string) string { fmt.Println("arg"); return s }
func inspect(x []byte, e error, again []byte, other error) {
    // Compare raw decoder offsets/text and dynamic value identity.
    text := ""
    differentType := true
    if e != nil {
        text = e.Error()
        sameText := errors.New(text)
        differentType = !errors.Is(e, sameText)
    }
    identical := e == other
    isSame := errors.Is(e, other)
    payload := b64.StdEncoding.EncodeToString(x)
    spare := b64.StdEncoding.EncodeToString(x[len(x):cap(x)])
    independent := true
    if len(x) != 0 {
        orig := again[0]
        x[0] = x[0] ^ 255
        independent = again[0] == orig && x[0] != orig
    }
    fmt.Println(x==nil,len(x),cap(x),payload,spare,e==nil,text,identical,isSame,differentType,independent)
}
func main() {
    fmt.Println(b64.StdEncoding.EncodeToString([]byte(note("x"))))
    pad, e := b64.StdEncoding.DecodeString("AB==\\r\\n!")
    fmt.Println(b64.StdEncoding.EncodeToString(pad),len(pad),cap(pad),e.Error())
    _, malformed := b64.StdEncoding.DecodeString("AA=\\nX")
    fmt.Println(malformed.Error())
    _, intervening := b64.StdEncoding.DecodeString("A\\r\\nA")
    fmt.Println(intervening.Error())
    empty, e := b64.StdEncoding.DecodeString("")
    fmt.Println(empty==nil,len(empty),cap(empty),e==nil)
    inputs := []string{
''' + ''.join(f'        {q(case)},\n' for case in cases) + '''    }
    for _, s := range inputs {
        x, e := b64.StdEncoding.DecodeString(s)
        a, b := b64.StdEncoding.DecodeString(s)
        inspect(x,e,a,b)
        x, e = b64.URLEncoding.DecodeString(s)
        a, b = b64.URLEncoding.DecodeString(s)
        inspect(x,e,a,b)
    }
}
''').encode()


def snippet(extra, main):
    return ('package main\nimport ("encoding/base64";"fmt")\n' + extra +
            '\nfunc main(){fmt.Println(base64.StdEncoding.EncodeToString([]byte("x")));' + main + '}\n').encode()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--snapshot", action="store_true",
                        help="use the pinned bytes from a stripped source tree (check SHA-256 and Git blob)")
    parser.add_argument("compiler", type=Path)
    parser.add_argument("upstream", type=Path)
    args = parser.parse_args()
    compiler, upstream = (x.resolve(strict=True) for x in (args.compiler, args.upstream))
    env = dict(os.environ, GOENV="off", GOWORK="off", GOOS="linux", GOARCH="amd64", GOAMD64="v1",
               CGO_ENABLED="0", GOFLAGS="", GOEXPERIMENT="", GOTOOLCHAIN="local", GOPROXY="off", GOSUMDB="off",
               GOMAXPROCS="1", GOTELEMETRY="off", CARGO_NET_OFFLINE="true")
    for name in ("GOCOMPILEDEBUG", "GODEBUG", "CARGO_TARGET_DIR", "CARGO_HOME", "RUSTC", "RUSTDOC", "RUSTFLAGS",
                 "RUSTUP_HOME", "RUSTC_WRAPPER", "RUSTC_WORKSPACE_WRAPPER", "CARGO_ENCODED_RUSTFLAGS", "CARGO_BUILD_TARGET"):
        env.pop(name, None)
    for name in tuple(env):
        if name.startswith("GIT_"):
            env.pop(name)
    assert invoke(["go","env","GOVERSION"], upstream, env).stdout.strip() == b"go1.26.3"
    assert invoke(["rustc","--version"], upstream, env).stdout.split()[1] == b"1.93.1"
    sysroot = Path(os.fsdecode(invoke(["rustc","--print","sysroot"], upstream, env).stdout.strip())) / "bin"
    original, mode = pinned_source(upstream, env, args.snapshot)
    print(f"Base64 lesson source: {mode}; {BLOB}; {SHA}", flush=True)
    scope = "stock padded base64 requires unchanged direct StdEncoding or URLEncoding method calls"
    denies = {
        "rebind": (snippet("", "base64.StdEncoding=base64.URLEncoding"), scope),
        "alias": (snippet("", 'e:=base64.StdEncoding;fmt.Println(e.EncodeToString([]byte("x")))'), scope),
        "bound": (snippet("", 'f:=base64.StdEncoding.EncodeToString;fmt.Println(f([]byte("x")))'), scope),
        "strict": (snippet("", 'fmt.Println(base64.StdEncoding.Strict().EncodeToString([]byte("x")))'), scope),
        "raw-encoding": (snippet("", 'fmt.Println(base64.RawStdEncoding.EncodeToString([]byte("x")))'), scope),
        "stream": (snippet('type sink struct{}\nfunc(sink) Write(b []byte)(int,error){return len(b),nil}',
                           'e:=base64.NewEncoder(base64.StdEncoding,sink{}); _=e.Close()'), scope),
        "grouped": (snippet('func earlier(s string) int {return (len)(s)}','fmt.Println(earlier("x"))'),
                    "parenthesized builtin is not lowered with stock padded base64: len"),
        "capacity": (snippet('func earlier(s string) int {return cap([]byte(s))}', 'fmt.Println(earlier("x"))'),
                     "dynamic string-to-byte conversion may expose unmodeled slice capacity"),
        "trap": (snippet('func poke(b []byte)int {b[0]=7;return 0}\nfunc run(n int,b []byte)int{return 10/n+poke(b)}',
                         "fmt.Println(run(1,[]byte{0}))"),
                 "stock padded base64 graph mixes calls with potentially trapping operands"),
    }
    assert not {"original", "raw"} & denies.keys(), "native and refusal fixture names must be disjoint"
    with tempfile.TemporaryDirectory(prefix="verify-go-base64-") as temp:
        root=Path(temp)
        rb,home=root/"tools",root/"home"
        rb.mkdir()
        home.mkdir()
        for tool in ["cargo","rustc","rustdoc"]:
            (rb/tool).symlink_to((sysroot/tool).resolve(strict=True))
        for tool in ["cc","gcc","as","ar","ld"]:
            (rb/tool).symlink_to(Path(shutil.which(tool)).resolve(strict=True))
        assert not shutil.which("go", path=str(rb))
        rust_env={"PATH":str(rb),"HOME":str(home),"CARGO_NET_OFFLINE":"true","RUSTFLAGS":"-Awarnings",
                  "CARGO_BUILD_JOBS":"1","CARGO_INCREMENTAL":"0","CARGO_PROFILE_DEV_DEBUG":"0"}
        for key, source in [("original",original),("raw",tape())]+[(key,s) for key,(s,_) in denies.items()]:
            stage=root/key
            src,dst=stage/"go",stage/"rust"
            src.mkdir(parents=True)
            filename="base64-encoding.go" if key=="original" else "main.go"
            (src/filename).write_bytes(source)
            name="example.invalid/gobyexample/base64-encoding" if key=="original" else f"example.invalid/base64/{key}"
            (src/"go.mod").write_text(f"module {name}\n\ngo 1.26.3\n")
            go_bin=stage/"go-probe"
            invoke(["go","build","-p","1","-buildvcs=false","-o",go_bin,"."],src,env)
            trans=[compiler,"translate","--source",src,"--package",".","--tests","omit","--postprocess","none","--out",dst]
            if key in denies:
                d=json.loads(invoke(trans,src,env,status=2).stderr)
                assert d["code"]=="unsupported" and denies[key][1] in d["detail"],d
                assert not os.path.lexists(dst)
                continue
            want=invoke([go_bin],stage,env)
            assert want.stderr == b""
            if key=="original":
                assert want.stdout == ORIGINAL
            else:
                assert want.stdout.startswith(b"arg\neA==\nAA== 1 3 illegal base64 data at input byte 6\nillegal base64 data at input byte 3\nillegal base64 data at input byte 2\nfalse 0 0 true\n"),want.stdout[:220]
            invoke(trans,src,env)
            files=json.loads((dst/"go2rust-manifest.json").read_bytes())["files"]
            assert len(files)==1 and files[0]["go"]==filename and files[0]["sha256"]==hashlib.sha256(source).hexdigest()
            assert (dst/files[0]["rust"]).is_file()
            assert all((dst/n).is_file() for n in ("LICENSE-Go","PATENTS-Go","go2rust-base64-profile.json"))
            shutil.rmtree(src)
            go_bin.unlink()
            for flags in ([],["--release"]):
                b=invoke(["cargo","build","--offline","--locked","--quiet",*flags],dst,rust_env)
                assert b.stdout == b.stderr == b""
                actual=invoke([dst/"target"/("release" if flags else "debug")/"go2rust-output"],dst,rust_env)
                assert (actual.stdout,actual.stderr)==(want.stdout,want.stderr), (key,flags)
            if key=="raw":
                generated=dst/"src/go_base64.rs"
                expected=generated.read_text()
                mutants=[
                    ("final_error = Some(si);", "final_error = Some(si - 1);",
                     b"AA== 1 3 illegal base64 data at input byte 5"),
                    ("Slice::literal(out).view(None, Some(n), None)", "Slice::literal(out[..n].to_vec())",
                     b"AA== 1 1 illegal base64 data at input byte 6"),
                ]
                for old, new, witness in mutants:
                    assert expected.count(old)==1
                    generated.write_text(expected.replace(old,new))
                    invoke(["cargo","build","--offline","--locked","--quiet"],dst,rust_env)
                    mutated=invoke([dst/"target/debug/go2rust-output"],dst,rust_env)
                    assert mutated.stdout != want.stdout and witness in mutated.stdout, witness
                generated.write_text(expected)
        print(f"Base64: pinned original and raw tape matched in Go-free debug/release; {len(denies)} Go-valid atomic refusals")


if __name__=="__main__":
    main()
