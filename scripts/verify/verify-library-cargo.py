#!/usr/bin/env python3
"""Consume two separate translations without modifying either generated crate."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parents[2]
JSON_INPUTS = (b"null", b'{"s":"a"}', br'"\uD834\uDD1E"', br'"\uD834"',
               br'"\uDD1E"', b"[1,]", b'"\xff"', b"")
NUMBERS = (0, 1, 127, 128, 16383, 16384, 2**63 - 1, 2**64 - 1)
LIBRARIES = {
    "strictjson": ("strictjson", "treedb.dev/internal/strictjson", 1),
    "varint": ("go-varint", "github.com/multiformats/go-varint", 7),
}


def require(condition, message):
    if not condition:
        raise RuntimeError(message)


def run(args, cwd, env):
    p = subprocess.run(args, cwd=cwd, env=env, capture_output=True, timeout=240)
    if p.returncode:
        raise RuntimeError(f"{args} failed in {cwd} ({p.returncode})\n"
                           + (p.stdout + p.stderr).decode(errors="replace"))
    return p.stdout


def rust_environment(work, env):
    tools = work / "tools"
    tools.mkdir()
    sysroot = Path(run(["rustc", "--print", "sysroot"], work, env).decode().strip())
    for tool in ("cargo", "rustc", "rustdoc"):
        (tools / tool).symlink_to(sysroot / "bin" / tool)
    for tool in ("cc", "gcc", "as", "ld", "ar"):
        if binary := shutil.which(tool):
            (tools / tool).symlink_to(binary)
    require(not shutil.which("go", path=str(tools)), "Go on Rust PATH")
    return dict(env, PATH=str(tools), RUSTC=str(tools / "rustc"),
                CARGO_TARGET_DIR=str(work / "target"), CARGO_NET_OFFLINE="true",
                CARGO_TERM_COLOR="never")


def check_regeneration(cli, work, env, rust, profiles):
    """Keep one Rust source against moved and revised same-basename libraries."""
    client = '''use first::go_package::g_Value as a;
use second::go_package::g_Value as b;
use first::go_package::{g_Count, _g_scalar_436f756e74_416464 as add};
fn main() {
    let count: g_Count = 3;
    println!("{} {} {}", a(), b(), add(count, a()));
}
'''
    identities = {}
    regenerated = {profile: [] for profile, _ in profiles}
    for version in (1, 2):
        base = work / f"revision-{version}"
        caller = base / "caller"
        (caller / "src").mkdir(parents=True)
        (caller / "src/main.rs").write_text(client)
        (base / "go.mod").write_text("module example.org/paired\n\ngo 1.23\n")
        (base / "main.go").write_text('''package main
import (
    "fmt"
    a "example.org/paired/first/shared"
    b "example.org/paired/second/shared"
)
func main() { fmt.Println(a.Value(), b.Value(), a.Count(3).Add(a.Value())) }
''')
        toml = '[package]\nname = "paired"\nversion = "0.1.0"\nedition = "2021"\n\n[dependencies]\n'
        for alias, value in (("first", version), ("second", 9)):
            pkg = base / alias / "shared"
            pkg.mkdir(parents=True)
            (pkg / "value.go").write_text(
                f"package shared\nconst hidden = {value}\nfunc private() int {{ return hidden }}\n"
                "func Value() int { return private() }\ntype Count int\n")
            (pkg / "method.go").write_text(
                "package shared\nfunc (c Count) Add(v int) int { return int(c) + v }\n"
                "func (c Count) hide() int { return int(c) }\n")
            (pkg / "value_test.go").write_text(
                "package shared\nfunc OnlyInTests() int { return Value() }\n")
            if version == 2:
                (pkg / "another.go").write_text("package shared\nfunc other() int { return 8 }\n")
            crate = base / ("generated-" + alias)
            run([cli, "translate", "--source", base, "--package", f"./{alias}/shared",
                 "--postprocess", "none", "--crate-name", "auto", "--out", crate], base, env)
            (name,) = re.findall(r'^name = "([^"]+)"$', (crate / "Cargo.toml").read_text(), re.M)
            require(identities.setdefault(alias, name) == name, f"unstable identity for {alias}")
            toml += f'{alias} = {{ package = "{name}", path = "../{crate.name}" }}\n'
        require(len(set(identities.values())) == 2, "same-basename collision")
        want = run(["go", "run", "-trimpath", "-buildvcs=false", "."], base, env)
        (caller / "Cargo.toml").write_text(toml)
        tools = dict(rust, CARGO_TARGET_DIR=str(base / "target"))
        run(["cargo", "generate-lockfile", "--offline"], caller, tools)
        for profile, flags in profiles:
            got = run(["cargo", "run", "--locked", "--offline", *flags], caller, tools)
            require(got == want, f"{profile}: revised library mismatch {got!r} != {want!r}")
            regenerated[profile].append(version)
    # Compile a separate negative caller. A dependency build failure or
    # unrelated compiler error is not evidence of a filtered import.
    symbols = ("g_private", "g_hidden", "g_OnlyInTests", "_g_scalar_436f756e74_68696465")
    for symbol in symbols:
        (caller / "src/main.rs").write_text(f"use first::go_package::{symbol};\nfn main() {{}}\n")
        p = subprocess.run(["cargo", "check", "--locked", "--offline", "--message-format=json"],
                           env=tools, cwd=caller, capture_output=True, timeout=120)
        errors = [r["message"] for r in map(json.loads, p.stdout.splitlines())
                  if r["reason"] == "compiler-message" and r["message"]["level"] == "error"]
        require(p.returncode != 0 and len(errors) == 1 and
                (errors[0].get("code") or {}).get("code") == "E0432" and
                f"first::go_package::{symbol}" in errors[0]["message"],
                f"expected unresolved import for {symbol}: {errors}")
    print("moved and revised same-basename libraries matched both profiles, private imports refused")
    return len(symbols), regenerated


def check_private_member(caller, target, rust, flags, code, member):
    p = subprocess.run(["cargo", "check", "--locked", "--offline", "--message-format=json", *flags],
                       env=rust, cwd=caller, capture_output=True, timeout=120)
    errors = [r for r in map(json.loads, p.stdout.splitlines())
              if r["reason"] == "compiler-message" and r["message"]["level"] == "error"]
    require(p.returncode != 0 and len(errors) == 1 and
            errors[0]["target"]["name"] == target and
            (errors[0]["message"].get("code") or {}).get("code") == code and
            f"`{member}`" in errors[0]["message"]["message"],
            (target, flags, code, member, p.returncode, errors, p.stderr.decode(errors="replace")))


def check_members(cli, work, env, rust, profiles):
    """An exported type must not expose unexported fields or inherent methods."""
    root = work / "members"
    caller = root / "caller"
    (caller / "src").mkdir(parents=True)
    box = root / "box"
    box.mkdir()
    (box / "go.mod").write_text("module example.org/box\n\ngo 1.23\n")
    (box / "value.go").write_text("""package box
type Box struct { Visible, size int }
func New(n int) Box { return Box{Visible:n+1, size:n} }
func (b Box) hidden() int { return b.size }
""")
    (box / "method.go").write_text("package box\nfunc (b Box) Read() int { return b.hidden() }\n")
    circle = root / "circle"
    shutil.copytree(ROOT / "upstream/go-circbuf", circle)
    for src in (box, circle):
        run([cli, "translate", "--source", src, "--package", ".", "--postprocess", "none",
             "--crate-name", src.name + "_lib", "--out", root / (src.name + "_lib")], root, env)
    (caller / "go.mod").write_text("""module example.org/client

go 1.23
require example.org/box v0.0.0
require github.com/armon/circbuf v0.0.0
replace example.org/box => ../box
replace github.com/armon/circbuf => ../circle
""")
    (caller / "main.go").write_text("""package main
import ("fmt"; "example.org/box"; "github.com/armon/circbuf")
func main() {
    b := box.New(7)
    b.Visible++
    c, err := circbuf.NewBuffer(7)
    if err != nil { panic(err) }
    fmt.Println(b.Visible, b.Read(), c.Size())
}
""")
    want = run(["go", "run", "-trimpath", "-buildvcs=false", "."], caller, env)
    require(want == b"9 7 7\n", want)
    (caller / "Cargo.toml").write_text("""[package]
name = "member-client"
version = "0.1.0"
edition = "2021"
[dependencies]
box_lib = {path = "../box_lib"}
circle_lib = {path = "../circle_lib"}
""")
    main = caller / "src/main.rs"
    main.write_text("""fn main() {
    let mut b = box_lib::go_package::g_New(7);
    b.g_Visible += 1;
    let (c, err) = circle_lib::go_package::g_NewBuffer(7);
    assert!(err.is_none());
    println!("{} {} {}", b.g_Visible, box_lib::go_package::g_Box::g_Read(b.clone()),
             circle_lib::go_package::g_Buffer::g_Size(c));
}
""")
    run(["cargo", "generate-lockfile", "--offline"], caller, rust)
    for profile, flags in profiles:
        got = run(["cargo", "run", "--locked", "--offline", *flags], caller, rust)
        require(got == want, f"{profile} public record members: {got!r}")
    member_refusals = {}
    for owner, code, member, body in (
        ("box_lib::g_Box", "E0616", "g_size", "box_lib::go_package::g_New(7).g_size = 0;"),
        ("box_lib::g_Box", "E0624", "g_hidden", "box_lib::go_package::g_Box::g_hidden(box_lib::go_package::g_New(7));"),
        ("circle_lib::g_Buffer", "E0616", "g_size", "circle_lib::go_package::g_NewBuffer(7).0.with_mut(|b| b.g_size = 0);"),
    ):
        main.write_text("fn main() { " + body + " }\n")
        check_private_member(caller, "member-client", rust, [], code, member)
        member_refusals[f"{owner}.{member}"] = code
    print("public record members matched Go, three private member accesses refused")
    return member_refusals


def check_interface_members(cli, work, env, rust, profiles):
    source = work / "mod"
    source.mkdir(parents=True)
    (source / "go.mod").write_text("module example.org/reader\n\ngo 1.23\n")
    (source / "reader.go").write_text("""package reader
type Reader interface { Read() int; hidden() int }
type Cell struct { N int }
func (p *Cell) Read() int { return p.N }
func (p *Cell) hidden() int { return p.N+1 }
func New() Reader { return &Cell{7} }
func Forward(r Reader) int { return r.hidden() }
""")
    native = work / "go-client"
    native.mkdir()
    (native / "go.mod").write_text("""module example.org/client

go 1.23
require example.org/reader v0.0.0
replace example.org/reader => ../mod
""")
    go_main = """package main
import ("fmt"; "example.org/reader")
func main() { r := reader.New(); fmt.Println(r.Read(), reader.Forward(r)) }
"""
    (native / "main.go").write_text(go_main)
    command = ["go", "run", "-trimpath", "-buildvcs=false", "."]
    want = run(command, native, env)
    require(want == b"7 8\n", want)
    (native / "main.go").write_text(go_main.replace("reader.Forward(r)", "r.hidden()"))
    rejected = subprocess.run(command, cwd=native, env=env, capture_output=True, timeout=120)
    require(rejected.returncode != 0 and b"cannot refer to unexported method hidden" in rejected.stderr,
            (rejected.returncode, rejected.stderr))

    for kind, crate_name in (("named", "reader_demo"), ("auto", "auto")):
        crate = work / kind / "reader"
        caller = work / kind / "client"
        (caller / "src").mkdir(parents=True)
        run([cli, "translate", "--source", source, "--backend", "legacy", "--package", ".",
             "--tests", "omit", "--crate-name", crate_name,
             "--append-profile", "go1.26.3-linux-amd64-v1-heap", "--postprocess", "none",
             "--out", crate], work, env)
        (name,) = re.findall(r'^name = "([^"]+)"$', (crate / "Cargo.toml").read_text(), re.M)
        manifest = json.loads((crate / "go2rust-manifest.json").read_text())
        (reader_file,) = (entry["rust"] for entry in manifest["files"] if entry["go"] == "reader.go")
        (interface,) = re.findall(r"^pub type g_Reader = crate::go_scalar_iface::([A-Za-z_]\w*);$",
                                  (crate / reader_file).read_text(), re.M)
        (caller / "Cargo.toml").write_text(f"""[package]
name = "interface-client"
version = "0.1.0"
edition = "2021"
[dependencies]
reader_demo = {{ package = "{name}", path = "../reader" }}
""")
        main = caller / "src/main.rs"
        client = """use reader_demo::go_package::{{g_New, g_Reader}};
fn main() {{
    let r: g_Reader = g_New();
    println!("{{}} {{}}", r.g_Read(), {call});
}}
"""
        positive = client.format(call="reader_demo::go_package::g_Forward(r.clone())")
        main.write_text(positive)
        run(["cargo", "generate-lockfile", "--offline"], caller, rust)
        lock = (caller / "Cargo.lock").read_bytes()
        for profile, flags in profiles:
            main.write_text(positive)
            got = run(["cargo", "run", "--locked", "--offline", *flags], caller, rust)
            require(got == want, f"{kind}/{profile} public interface members: {got!r} != {want!r}")
            for private_call in ("r.g_hidden()", f"reader_demo::go_scalar_iface::{interface}::g_hidden(&r)"):
                main.write_text(client.format(call=private_call))
                check_private_member(caller, "interface-client", rust, flags, "E0624", "g_hidden")
            require(lock == (caller / "Cargo.lock").read_bytes(), f"{kind}/{profile} interface client lock changed")
            print(f"{kind}/{profile}: public interface Read and Forward matched Go, both private slot accesses refused")


def check_specializations(cli, work, env, rust, profiles):
    """Use both public constructor and record variants from a separate crate."""
    source = work / "generic"
    shutil.copytree(ROOT / "upstream/zyedidia-stack-fa8e326", source)
    caller = work / "stack-client"
    (caller / "src").mkdir(parents=True)
    (caller / "go.mod").write_text("""module example.org/stackclient

go 1.26.0

require github.com/zyedidia/generic v0.0.0
replace github.com/zyedidia/generic => ../generic
""")
    (caller / "main.go").write_text("""package main
import (
    "fmt"
    "github.com/zyedidia/generic/stack"
)
func main() {
    i, s := stack.New[int](), stack.New[string]()
    i.Push(42)
    s.Push("hello")
    fmt.Println(i.Pop(), s.Pop())
}
""")
    native_argv = ["go", "run", "-trimpath", "-buildvcs=false",
                   "-gcflags=all=-d=variablemakethreshold=0", "."]
    append_profile = "go1.26.3-linux-amd64-v1-heap"
    want = run(native_argv, caller, env)
    require(want == b"42 hello\n", want)
    run([cli, "translate", "--source", source, "--package", "./stack",
         "--append-profile", append_profile, "--postprocess", "none",
         "--crate-name", "stack", "--out", work / "stack"], work, env)
    (caller / "Cargo.toml").write_text("""[package]
name = "stack-client"
version = "0.1.0"
edition = "2021"

[dependencies]
stack = { path = "../stack" }
""")
    (caller / "src/main.rs").write_text("""use stack::go_string::Str;
use stack::go_package::{__rg_ctor_g_New_int, __rg_ctor_g_New_string,
    __rg_record_g_Stack_int as Ints, __rg_record_g_Stack_string as Strings};
fn main() {
    let i = __rg_ctor_g_New_int();
    let s = __rg_ctor_g_New_string();
    Ints::g_Push(i.clone(), 42);
    Strings::g_Push(s.clone(), Str::new(b"hello"));
    let word = Strings::g_Pop(s);
    println!("{} {}", Ints::g_Pop(i), std::str::from_utf8(word.bytes()).unwrap());
}
""")
    run(["cargo", "generate-lockfile", "--offline"], caller, rust)
    matches = {}
    for profile, flags in profiles:
        got = run(["cargo", "run", "--locked", "--offline", *flags], caller, rust)
        require(got == want, f"{profile} generic client mismatch: {got!r} != {want!r}")
        matches[profile] = got.decode().split()
        print(f"{profile}: generic int and string clients matched Go")
    return matches, {"native_argv": native_argv, "append_profile": append_profile}


def verify(cli, work, *, env=None, rust=None, heap_stack=False, staged=None, inventory=None):
    env = dict(os.environ if env is None else env, GOWORK="off", GOTOOLCHAIN="local", GOENV="off",
               CGO_ENABLED="0", GOFLAGS="", GOPROXY="off", GOSUMDB="off")
    if rust is None:
        rust = rust_environment(work, env)
    rust = dict(rust, CARGO_TARGET_DIR=str(work / "target"))
    native = work / "native"
    native.mkdir()
    consumer = work / "consumer"
    (consumer / "src").mkdir(parents=True)
    gomod = "module treedb.dev/consumer\n\ngo 1.26.0\n"
    toml = '[package]\nname = "consumer"\nversion = "0.1.0"\nedition = "2021"\n\n[dependencies]\n'
    profiles = (("debug", []), ("release", ["--release"]))
    original_roots = {}
    sources = {}
    require((staged is None) == (inventory is None), "incomplete source custody")
    for alias, (folder, module, expected) in LIBRARIES.items():
        src = work / ("source-" + alias)
        original = ROOT / "upstream" / folder if staged is None else staged / folder / "source"
        shutil.copytree(original, src, symlinks=True)
        if inventory is not None:
            sources[folder] = inventory(src)[1]
        gomod += f"require {module} v0.0.0\nreplace {module} => ../{src.name}\n"
        events = run(["go", "test", "-json", "-count=1", "."], src, env)
        roots = sorted(e["Test"] for e in map(json.loads, events.splitlines())
                       if e["Action"] == "pass" and "Test" in e and "/" not in e["Test"])
        require(len(roots) == expected == len(set(roots)), f"{alias} native roots: {roots}")
        original_roots[folder] = roots
        crate = work / alias
        run([cli, "translate", "--source", src, "--package", ".", "--postprocess",
             "none", "--crate-name", "auto", "--out", crate], work, env)
        (name,) = re.findall(r'^name = "([^"]+)"$', (crate / "Cargo.toml").read_text(), re.M)
        toml += f'{alias} = {{ package = "{name}", path = "../{alias}" }}\n'
        for profile, flags in profiles:
            tests = run(["cargo", "test", "--locked", "--offline", *flags,
                         "--", "--test-threads=1"], crate, rust)
            got = sorted(re.findall(r"^test \S+::g_(Test\w+) \.\.\. ok$", tests.decode(), re.M))
            require(got == roots, f"{alias}/{profile}: {got} != {roots}")

    vectors = [", ".join(map(str, v)) for v in JSON_INPUTS]
    numbers = ", ".join(map(str, NUMBERS))
    data = ", ".join("{" + v + "}" for v in vectors)
    (native / "go.mod").write_text(gomod)
    (native / "main.go").write_text(f'''package main
import (
    "fmt"
    "treedb.dev/internal/strictjson"
    "github.com/multiformats/go-varint"
)
func main() {{
    for _, v := range [][]byte{{{data}}} {{ fmt.Println(strictjson.Valid(v)) }}
    for _, v := range []uint64{{{numbers}}} {{ fmt.Println(varint.UvarintSize(v)) }}
}}
''')
    want = run(["go", "run", "-trimpath", "-buildvcs=false", "."], native, env)
    require(len(want.splitlines()) == 16, "incomplete native client")
    (consumer / "Cargo.toml").write_text(toml)
    data = ", ".join("vec![" + v + "]" for v in vectors)
    (consumer / "src/main.rs").write_text(f'''use strictjson::{{go_slice::Slice, go_package::g_Valid}};
use varint::go_package::g_UvarintSize;
fn main() {{
    for v in [{data}] {{ println!("{{}}", g_Valid(Slice::literal(v))); }}
    for v in [{numbers}] {{ println!("{{}}", g_UvarintSize(v)); }}
}}
''')
    run(["cargo", "generate-lockfile", "--offline"], consumer, rust)
    lock = (consumer / "Cargo.lock").read_bytes()
    observed = {}
    for profile, flags in profiles:
        got = run(["cargo", "run", "--offline", "--locked", *flags], consumer, rust)
        require(got == want, f"{profile} consumer mismatch: {got!r} != {want!r}")
        require(lock == (consumer / "Cargo.lock").read_bytes(), "consumer lock changed")
        observed[profile] = {"matched": len(got.splitlines())}
        print(f"{profile}: 8 original tests, 16 matching results from two dependencies")
    refused, regenerated = check_regeneration(cli, work, env, rust, profiles)
    members = check_members(cli, work, env, rust, profiles)
    stack, stack_oracle = check_specializations(cli, work, env, rust, profiles) if heap_stack else ({}, None)
    if heap_stack:
        check_interface_members(cli, work / "interfaces", env, rust, profiles)
    if inventory is not None:
        for alias, (folder, _, _) in LIBRARIES.items():
            require(inventory(work / ("source-" + alias))[1] == sources[folder] ==
                    inventory(staged / folder / "source")[1], f"changed consumer sources: {folder}")
    return {"profiles": observed, "roots": original_roots,
            "source_sha256": sources, "regeneration": regenerated, "heap_stack": stack,
            "heap_stack_oracle": stack_oracle,
            "lock_sha256": hashlib.sha256(lock).hexdigest(), "private_imports_refused": refused,
            "private_members_refused": members}



if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("compiler", type=Path)
    parser.add_argument("--heap-stack", action="store_true",
                        help="also require the Go 1.26.3 linux/amd64 v1 heap profile for stack and interface clients")
    args = parser.parse_args()
    with tempfile.TemporaryDirectory(prefix="library-cargo-") as temp:
        verify(args.compiler.resolve(strict=True), Path(temp), heap_stack=args.heap_stack)
