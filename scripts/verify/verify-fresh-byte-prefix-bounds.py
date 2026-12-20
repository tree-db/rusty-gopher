#!/usr/bin/env python3
"""Compare fresh typed-nil []byte prefix append with pinned native Go."""
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

if not __debug__:
    raise SystemExit("requires Python assertions")
compiler = Path(sys.argv[1]).resolve()
env = dict(os.environ, GOENV="off", GOWORK="off", GOFLAGS="", GOEXPERIMENT="",
           GOTOOLCHAIN="local", GOPROXY="off", GOSUMDB="off", CGO_ENABLED="0",
           GOOS="linux", GOARCH="amd64", GOAMD64="v1", GOTRACEBACK="none")
for name in ("GODEBUG", "GOCOMPILEDEBUG", "CARGO_TARGET_DIR", "RUSTFLAGS", "CARGO_ENCODED_RUSTFLAGS"):
    env.pop(name, None)

def run(args, cwd=None, scope=env, status=0):
    p = subprocess.run([str(a) for a in args], cwd=cwd, env=scope, capture_output=True, timeout=90)
    if status is not None:
        assert p.returncode == status, (args, p.returncode, p.stdout[-1200:], p.stderr[-600:])
    return p

assert run(["go", "version"]).stdout == b"go version go1.26.3 linux/amd64\n"
assert run(["rustc", "--version"]).stdout.startswith(b"rustc 1.93.1 ")
prefix = "func Prefix(raw []byte,n int)[]byte { x:=append([]byte(nil),raw[:n]...); return x }\n"
bounds = b"panic: runtime error: slice bounds out of range "
cases = {
    "cap-and-alias": (
        "raw:=make([]byte,9); raw[0]=240; raw[8]=153; n:=9; q:=Prefix(raw[:1],n); "
        "q[0]=2; raw[8]=167; println(len(q),cap(q),raw[0],q[8]); "
        "q=Prefix(raw[:1],0); println(q==nil,len(q),cap(q))",
        0, b"9 16 240 153\ntrue 0 0\n"),
    "constant": (
        "s:=[]byte{1,2,3}; x:=append([]byte(nil),s[:2]...); println(len(x),x[1])",
        0, b"2 2\n"),
    "offset": (
        "s:=make([]byte,4,6); s=s[:6]; s[5]=9; t:=s[2:3]; n:=4; x:=Prefix(t,n); "
        "println(len(x),cap(x),x[3]); x[3]=8; println(s[5])",
        0, b"4 8 9\n9\n"),
    "oversize": (
        "s:=[]byte{1,2,3}; n:=4; println(17); x:=append([]byte(nil),s[:n]...); println(len(x),cap(x))",
        2, b"17\n" + bounds + b"[:4] with capacity 3\n"),
    "negative": (
        "s:=[]byte{1,2,3}; n:=-1; x:=Prefix(s,n); println(len(x),cap(x))",
        2, bounds + b"[:-1]\n"),
    "nil-oversize": (
        "var s []byte; n:=1; x:=Prefix(s,n); println(len(x))",
        2, bounds + b"[:1] with capacity 0\n"),
    "unsigned": (
        "var s []byte; n:=uint64(18446744073709551615); x:=append([]byte(nil),s[:n]...); println(len(x))",
        2, bounds + b"[:18446744073709551615] with capacity 0\n"),
    "recover": (
        'defer func(){ if recover()!=nil { println("caught") } }(); var s []byte; _=Prefix(s,1)',
        0, b"caught\n"),
}

with tempfile.TemporaryDirectory() as d:
    root = Path(d)
    tools, home, empty = (root / x for x in ("tools","home","empty"))
    for dir_name in (tools, home, empty):
        dir_name.mkdir()
    sysbin = Path(run(["rustc", "--print", "sysroot"]).stdout.decode().strip()) / "bin"
    for tool in ("cargo", "rustc", "rustdoc"):
        (tools/tool).symlink_to(sysbin/tool)
    for tool in ("cc", "gcc", "as", "ar", "ld"):
        (tools/tool).symlink_to(shutil.which(tool))
    assert not shutil.which("go",path=str(tools))
    rust = dict(PATH=str(tools), HOME=str(home), CARGO_INCREMENTAL="0",
                RUSTFLAGS="-Awarnings", CARGO_PROFILE_DEV_DEBUG="0")
    isolated = {"PATH": str(empty), "GOTRACEBACK": "none"}
    def source_case(name, code):
        source = root/(name+"-go")
        source.mkdir()
        (source/"go.mod").write_text("module example.invalid/fresh-byte-prefix\n\ngo 1.26.3\n")
        (source/"main.go").write_text(code)
        return source
    def translate(src, out, status=0):
        return run([compiler,"translate","--source",src,"--package",".","--tests","omit",
                    "--postprocess","none","--out",out], status=status)
    def native_exe(cmd, crate, profile):
        if profile == "release":
            cmd = cmd+["--release"]
        cmd = cmd+["--locked","--offline","--message-format=json"]
        events = list(map(json.loads, run(cmd, cwd=crate, scope=rust).stdout.splitlines()))
        exe, = [event["executable"] for event in events if event.get("executable")]
        return exe
    for name,(body,status,stderr) in cases.items():
        source = source_case(name,"package main\n"+prefix+"func main(){"+body+"}\n")
        crate = root/(name+"-rust")
        go_exe = root/"reference"
        run(["go","build","-p","1","-o",go_exe,"."],cwd=source)
        native = run([go_exe],cwd=empty,scope=isolated,status=status)
        go_exe.unlink()
        assert (native.stdout,native.stderr) == (b"",stderr),(name,native)
        if name == "recover":
            result = translate(source,crate,status=2)
            assert not os.path.lexists(crate) and not result.stdout
            assert json.loads(result.stderr)["detail"] == "fresh byte prefix bounds with Go recover are not lowered"
            print(name, "native recovered and translation refused atomically")
            continue
        translate(source,crate)
        shutil.rmtree(source)
        assert (crate/"go2rust-default-byte-spread.json").is_file()
        assert not (crate/"go2rust-append-profile.json").exists()
        for profile in ("debug","release"):
            exe = native_exe(["cargo","build"],crate,profile)
            got = run([exe],cwd=empty,scope=isolated,status=status)
            assert (got.stdout,got.stderr) == (native.stdout,native.stderr),(name,profile,got)
            print(name,profile,"matches native Go status and split streams")

    # An unhandled command exits with Go's status; a Rust library call
    # instead provides a structured payload without killing the caller.
    source = source_case("lib","package byteprefix\n"+prefix)
    crate = root/"lib-rust"
    translate(source,crate)
    shutil.rmtree(source)
    manifest = (crate/"Cargo.toml").read_text()
    assert "go2rust-output" in manifest
    lib = (crate/"src/lib.rs").read_text()
    package = "p_"+lib.split("pub mod p_")[1].split(";")[0]
    tests = crate/"tests"
    tests.mkdir()
    (tests/"prefix_bounds.rs").write_text(
        f"use go2rust_output::{package}::g_Prefix;\n"+r'''
use go2rust_output::{go_slice::Slice,go_byte_prefix_bounds::BytePrefixBounds};
#[test]
fn typed_bounds_leave_library_caller_alive(){
    let s = Slice::literal(vec![1u8,2,3]);
    let got = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| g_Prefix(s.clone(),4)));
    let error = got.unwrap_err().downcast::<BytePrefixBounds>().unwrap();
    assert_eq!((error.high,error.capacity),(4,3));
    assert_eq!(error.to_string(),"runtime error: slice bounds out of range [:4] with capacity 3");
    assert_eq!(g_Prefix(s,2).to_vec(),vec![1,2]);
}
''')
    for profile in ("debug","release"):
        exe = native_exe(["cargo","test","--no-run","--test","prefix_bounds"],crate,profile)
        got = run([exe,"--exact","typed_bounds_leave_library_caller_alive"],cwd=empty,scope=isolated)
        assert b"1 passed; 0 failed" in got.stdout and not got.stderr,(profile,got)
        print("library typed payload",profile,"caught without terminating caller")
