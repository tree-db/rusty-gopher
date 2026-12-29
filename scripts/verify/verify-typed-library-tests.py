#!/usr/bin/env python3
"""Exercise a pair of tested, independently initialized Rust dependencies."""
import argparse
import json
import os
from pathlib import Path
from runpy import run_path
import subprocess
import tempfile


HERE = Path(__file__).resolve().parent
CARGO = run_path(str(HERE / "verify-library-cargo.py"))
TEST = run_path(str(HERE / "verify-typed-ir.py"))
run, require = CARGO["run"], CARGO["require"]
PROFILES = (("debug", []), ("release", ["--release"]))


def write_module(source, label, initial):
    (source / "dep").mkdir(parents=True)
    module = f"example.org/{label}/numbers"
    (source / "go.mod").write_text(f"module {module}\n\ngo 1.26.3\n")
    (source / "dep/dep.go").write_text(f"""package dep
var Start = {initial}
func init() {{ Start++ }}
""")
    # Encoded task names sort a.b before a-b. A taskless dependency
    # sorting last must not delay the first initializer either.
    for name in ("a.b", "a-b", "shared", "z"):
        (source / name).mkdir()
    (source / "shared/state.go").write_text("package shared\nvar Order int\n")
    (source / "z/z.go").write_text("package z\nconst One = 1\n")
    (source / "a.b/init.go").write_text(f'''package first
import ("{module}/shared"; "{module}/z")
func init() {{ shared.Order = 10*shared.Order + z.One }}
''')
    (source / "a-b/init.go").write_text(f'''package second
import "{module}/shared"
func init() {{ shared.Order = 10*shared.Order + 2 }}
''')
    (source / "lib.go").write_text(f'''package numbers
import ("{module}/dep"; "{module}/shared"; _ "{module}/a.b"; _ "{module}/a-b")
var state = dep.Start + shared.Order - 12
func init() {{ state++ }}
func Read() int {{ return state }}
func local() int {{ return state }}
func First(v []byte) int {{
    first := v[0]
    v[0] = 0
    return int(first)
}}
''')
    (source / "lib_test.go").write_text(f'''package numbers
import "testing"
func init() {{ state += 100 }}
func ForTests() int {{ return local() }}
func TestFirst(t *testing.T) {{
    if ForTests() != {initial + 102} {{ t.Fatal("test init") }}
    state++
}}
''')
    (source / "other_test.go").write_text(f'''package numbers_test
import ("testing"; n "{module}")
func TestSecond(t *testing.T) {{
    if n.Read() != {initial + 103} || n.First([]byte("A")) != 65 {{ t.Fatal("test state") }}
}}
''')
    return module


def verify_library(cli, work, label, initial, env, rust):
    source, crate = work / f"go-{label}", work / label
    module = write_module(source, label, initial)
    listed = run(["go", "list", "-test", "-json", "-mod=readonly", "."], source, env)
    meta = TEST["native_test_package"](listed, source, source)
    raw = run(["go", "test", "-json", "-count=1", "-parallel=1", "."], source, env)
    events = TEST["native_test_events"](raw, module)
    require(events["roots"] == ["TestFirst", "TestSecond"], "incomplete native roots")
    args = [cli, "translate", "--source", source, "--backend", "typed-ir", "--package", ".",
            "--tests", "unit", "--postprocess", "none", "--initialized-library-export", "Read",
            "--initialized-library-byte-input-export", "First", "--crate-name", "auto"]
    run([*args, "--out", crate], work, env)
    replica = work / f"again-{label}"
    run([*args, "--out", replica], work, env)
    require(TEST["physical_source_manifest"](crate) == TEST["physical_source_manifest"](replica),
            "regeneration changed a crate")
    target = Path(rust["CARGO_TARGET_DIR"])
    raw = run(["cargo", "metadata", "--format-version=1", "--no-deps", "--locked", "--offline"],
              crate, rust)
    package, = json.loads(raw)["packages"]
    unit = crate / "unit"
    harness = TEST["original_test_harness"](crate)
    files = json.loads((unit / "go2rust-manifest.json").read_text())["files"]
    ir = json.loads((unit / "go2rust-typed-ir.json").read_text())
    roots = TEST["exact_test_roots"]((unit / "go2rust-original-test-roots.json").read_bytes(),
                                     files, ir["original_test_roots"], events, meta)
    for profile, flags in PROFILES:
        raw = run(["cargo", "test", "--no-run", "--locked", "--offline", "--test",
                   "original_go", "--message-format=json", *flags], crate, rust)
        exe = TEST["test_executable"](raw, target, profile, harness)
        deps = exe.with_suffix(".d")
        linked = TEST["direct_rustc_test_sources"](deps.read_bytes(), deps, exe, crate)
        for row in files:
            require(TEST["sha"](source / row["go"]) == row["sha256"] and
                    unit / row["rust"] in linked, "wrong or unlinked test counterpart")
        receipt = work / f"{label}-{profile}.json"
        run([exe], source, dict(rust, GO2RUST_TEST_RECEIPT=str(receipt)))
        require(TEST["rust_test_events"](receipt, roots) == events, "root events changed")
    return package["name"]


def verify(cli, work):
    env = dict(os.environ, GOWORK="off", GOTOOLCHAIN="local", GOENV="off",
               CGO_ENABLED="0", GOFLAGS="", GOPROXY="off", GOSUMDB="off")
    rust = CARGO["rust_environment"](work, env)
    names = {label: verify_library(cli, work, label, start, env, rust)
             for label, start in (("left", 10), ("right", 20))}
    require(len(set(names.values())) == 2, "same-basename package collision")
    native = work / "go-caller"
    native.mkdir()
    module = "module example.org/caller\n\ngo 1.26.3\n"
    toml = '[package]\nname="caller"\nversion="0.1.0"\nedition="2021"\n[dependencies]\n'
    for label, name in names.items():
        module += (f"require example.org/{label}/numbers v0.0.0\n"
                   f"replace example.org/{label}/numbers => ../go-{label}\n")
        toml += f'{label} = {{ package="{name}", path="../{label}" }}\n'
    (native / "go.mod").write_text(module)
    (native / "main.go").write_text('''package main
import ("fmt"; a "example.org/left/numbers"; b "example.org/right/numbers")
func main(){ fmt.Println(a.Read(), b.Read(), a.First([]byte{97}), b.First([]byte{98})) }
''')
    expected = run(["go", "run", "-trimpath", "-buildvcs=false", "."], native, env)
    client = work / "caller"
    (client / "src").mkdir(parents=True)
    (client / "Cargo.toml").write_text(toml)
    main = client / "src/main.rs"
    main.write_text('''use std::panic::{catch_unwind, AssertUnwindSafe};
fn main() {
    let mut a = left::GoLibrarySession::initialize().unwrap();
    let mut b = right::GoLibrarySession::initialize().unwrap();
    assert!(left::GoLibrarySession::initialize().is_none());
    let data = vec![97_u8];
    println!("{} {} {} {}", a.call_Read(), b.call_Read(),
        a.copy_in_First(Some(&data)), b.copy_in_First(Some(b"b")));
    assert_eq!(data, vec![97]);
    assert!(catch_unwind(AssertUnwindSafe(|| a.copy_in_First(None))).is_err());
    assert!(catch_unwind(AssertUnwindSafe(|| a.call_Read())).is_err());
    assert!(left::GoLibrarySession::initialize().is_none());
    assert_eq!(b.call_Read(), 22);
}
''')
    run(["cargo", "generate-lockfile", "--offline"], client, rust)
    lock = (client / "Cargo.lock").read_bytes()
    for profile, flags in PROFILES:
        actual = run(["cargo", "run", "--locked", "--offline", *flags], client, rust)
        require(actual == expected, "session output differs from native Go")
        require((client / "Cargo.lock").read_bytes() == lock, "changed consumer lock")
        print(f"{profile}: four original roots, two sessions, {actual.strip()!r}")
    for method in ("call_ForTests", "call_local"):
        main.write_text(f"fn main() {{ left::GoLibrarySession::initialize().unwrap().{method}(); }}\n")
        p = subprocess.run(["cargo", "check", "--locked", "--offline"], cwd=client, env=rust,
                           capture_output=True, timeout=180)
        require(p.returncode and b"E0599" in p.stderr and method.encode() in p.stderr,
                "private or test-only method accessible")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("compiler", type=Path)
    args = parser.parse_args()
    with tempfile.TemporaryDirectory(prefix="tested-library-") as temp:
        verify(args.compiler.resolve(strict=True), Path(temp).resolve())
