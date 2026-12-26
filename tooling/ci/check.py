"""Required Rusty Gopher checks. No network, downloads, mutations of inputs, or model calls."""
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
# These are specimens, archived results or intentionally incomplete Go programs,
# not first-party packages. Every other tracked Go source directory is admitted.
DATA = {"benchmarks", "branch-proof", "evidence", "fixtures", "generated",
        "mapped-branch-proof", "oracle", "upstream"}
PROFILE = dict(GOENV="off", GOWORK="off", GOFLAGS="", GOEXPERIMENT="", GOOS="linux",
               GOARCH="amd64", GOAMD64="v1", GOTOOLCHAIN="local", GOTELEMETRY="off",
               CGO_ENABLED="0", GOPROXY="off", GOSUMDB="off", CARGO_NET_OFFLINE="true",
               CARGO_INCREMENTAL="0", CARGO_TERM_COLOR="never")
TESTS = {"TestPrimes", "TestComposite"}


def check(ok, message):
    if not ok:
        raise RuntimeError(message)


def run(*args, cwd=ROOT, env=None, capture=False):
    args = [str(x) for x in args]
    env = env if env is not None else {**os.environ, **PROFILE}
    print("+", " ".join(args), flush=True)
    result = subprocess.run(args, cwd=cwd, env=env,
                            stdout=subprocess.PIPE if capture else None,
                            stderr=subprocess.PIPE if capture else None)
    if result.returncode:
        if capture:
            import sys
            sys.stderr.buffer.write(result.stdout + result.stderr)
        result.check_returncode()
    return result.stdout


def packages(paths):
    result = set()
    for filename in paths:
        p = Path(filename)
        if (p.suffix != ".go" or p.parts[0] in DATA or any(
                d == "testdata" or d == "vendor" or d.startswith((".", "_"))
                for d in p.parts[:-1])):
            continue
        result.add("." if p.parent == Path(".") else "./" + p.parent.as_posix())
    return sorted(result)


def go_checks(cli, race=False):
    tracked = run("git", "ls-files", "-z", capture=True).decode().split("\0")
    pkgs = packages(filter(None, tracked))
    check("." in pkgs, "root CLI disappeared from first-party packages")
    print("First-party Go packages:", " ".join(pkgs), flush=True)
    base = {**os.environ, **PROFILE}
    check(run("go", "version", env=base, capture=True).strip() ==
          b"go version go1.26.3 linux/amd64", "wrong qualification Go toolchain")
    if not race:
        run("go", "build", "-trimpath", "-buildvcs=false", "-o", cli, ".", env=base)
        run("go", "vet", *pkgs, env=base)
    if race:
        base["CGO_ENABLED"] = "1"
    args = ["go", "test", "-buildvcs=false", "-count=1", "-json"]
    rows = [json.loads(line) for line in run(*(args + (["-race"] if race else []) + pkgs),
                                            env=base, capture=True).splitlines()]
    skipped = [f"{r['Package']}/{r['Test']}" for r in rows
               if r["Action"] == "skip" and "Test" in r]
    passed = [r for r in rows if r["Action"] == "pass" and "Test" in r and "/" not in r["Test"]]
    check(any(r["Package"].endswith("/internal/compiler")
              and r["Test"] == "TestCompilerCapacityFactsFailClosed" for r in passed),
          "the moved compiler capacity fixture did not run")
    check(not skipped, "unexpected skipped Go tests: " + repr(skipped))
    print(f"{len(passed)} Go test roots passed; {len(skipped)} skipped", flush=True)


def rust_names(output):
    names = set()
    for name in re.findall(rb"^test (\S+) \.\.\. ok$", output, re.M):
        leaf = name.decode().split("::")[-1]
        name = leaf.removeprefix("g_").replace("_", "").lower()
        check(name not in names, "duplicate generated test name")
        names.add(name)
    check(not re.search(rb"\.\.\. ignored\b|\b[1-9][0-9]* ignored;", output),
          "skipped generated Rust tests")
    return names


def parity(cli):
    env = {**os.environ, **PROFILE}
    check(cli.is_file(), f"missing built CLI: {cli}")
    for exe in ("cargo", "rustc", "rustfmt"):
        v = run(exe, "--version", env=env, capture=True).decode().strip()
        print(v)
        if exe != "rustfmt":
            check(v.split()[1] == "1.93.1", f"wrong {exe} version: {v}")
    fixture = ROOT / "tooling/ci/testdata/private-main"
    with tempfile.TemporaryDirectory(prefix="rusty-gopher-parity-") as temp:
        w = Path(temp)
        src = w / "go-source"
        shutil.copytree(fixture, src)
        rows = [json.loads(l) for l in run("go", "test", "-json", "-count=1", ".",
                                           cwd=src, env=env, capture=True).splitlines()]
        got = [r["Test"] for r in rows if r["Action"] == "pass" and "Test" in r]
        check(sorted(got) == sorted(TESTS), f"incomplete original Go tests: {got}")
        run("go", "build", "-buildvcs=false", "-o", w/"go-bin", ".", cwd=src, env=env)
        original = subprocess.run([w/"go-bin"], cwd=w, env=env, capture_output=True)
        want = original.returncode, original.stdout, original.stderr
        check(want == (0, b"native 42\n", b""), f"unexpected reference output: {want!r}")
        for name, args in (("legacy", []), ("readable", ["--rust-layout", "readable"])):
            out = w/name
            # Omit --postprocess entirely: exercise the contributor's actual default.
            run(cli, "translate", "--source", src, "--package", ".", "--tests", "include",
                *args, "--out", out, env=env)
            receipt = json.loads((out/"go2rust-postprocess.json").read_text())
            check(receipt["mode"] == "fix" and receipt["cargo"].startswith("cargo 1.93.1 ")
                  and receipt["rustc"].startswith("rustc 1.93.1 ")
                  and receipt["rustfmt"].startswith("rustfmt "), "cargo-fix/format not proven")
            manifest = json.loads((out/"go2rust-manifest.json").read_text())
            check({r["go"] for r in manifest["files"]} == {"main.go","main_test.go"},
                  "missing production/test counterpart")
        shutil.rmtree(src)  # only the temporary copy
        tools = w/"native-tools"
        tools.mkdir()
        sysroot = Path(run("rustc", "--print", "sysroot", env=env, capture=True).decode().strip())
        for name in ("cargo", "rustc", "rustdoc"):
            (tools/name).symlink_to(sysroot/"bin"/name)
        for name in ("cc","gcc","as","ld","ar"):
            if location := shutil.which(name):
                (tools/name).symlink_to(location)
        native = {**env, "PATH":str(tools), "RUSTC":str(tools/"rustc")}
        check(not shutil.which("go", path=native["PATH"]), "Go visible in Rust test environment")
        for name in ("legacy", "readable"):
            out = w/name
            for profile, flags in (("debug", []), ("release", ["--release"])):
                e = {**native, "CARGO_TARGET_DIR": str(w/f"target-{name}")}
                stdout = run(tools/"cargo", "test", "--locked", "--offline", *flags, "--",
                             "--test-threads=1", cwd=out, env=e, capture=True)
                observed = rust_names(stdout)
                check(observed == {t.lower() for t in TESTS},
                      f"{name}/{profile}: wrong generated test names {observed}")
                run(tools/"cargo", "build", "--locked", "--offline", "--bins", *flags, cwd=out, env=e)
                meta = json.loads(run(tools/"cargo", "metadata", "--format-version=1", "--no-deps",
                                      "--locked", "--offline", cwd=out, env=e, capture=True))
                (binary,) = [t["name"] for p in meta["packages"] for t in p["targets"] if "bin" in t["kind"]]
                r = subprocess.run([w/f"target-{name}"/profile/binary], cwd=out, env=e, capture_output=True)
                check((r.returncode, r.stdout, r.stderr) == want, f"{name}/{profile}: Go/Rust differ")
                print(f"{name}/{profile}: matched Go program and both named Go tests", flush=True)

        recursive_list_capsule(cli, env, native, tools/"cargo", w)
        recursive_list_capsule(cli, env, native, tools/"cargo", w, outer=True)
        initialized_library_raw_string_runtime_smoke(cli, env, native, tools/"cargo", w)


def initialized_library_raw_string_runtime_smoke(cli, go_env, rust_env, cargo, work):
    """Fresh maintained external API check; strings are bytes, not UTF-8."""
    original = ROOT / "tooling/ci/testdata/initialized-library-raw-string-smoke"
    paths = {"go.mod", "library.go", "cmd/reference/main.go", "consumer.rs"}

    def census(where):
        return {p.relative_to(where).as_posix(): hashlib.sha256(p.read_bytes()).hexdigest()
                for p in where.rglob("*") if p.is_file()}

    initial = census(original)
    check(set(initial) == paths, "unexpected raw-string recurring fixture inventory")
    where = work / "initialized-library-raw-string-smoke"
    where.mkdir()
    source = where / "go-source"
    shutil.copytree(original, source)
    library, consumer, target, clean, empty = (where / name for name in
            ("library", "consumer", "target", "clean", "empty-path"))
    check(census(source) == initial, "different raw-string source copy")
    run(cli, "translate", "--source", source, "--package", ".",
        "--backend", "typed-ir", "--tests", "omit", "--postprocess", "none",
        "--initialized-library-resource-raw-string-input-error-factory", "NewToken",
        "--initialized-library-resource-method", "Contents",
        "--initialized-library-resource-method", "Close",
        "--out", library, env=go_env)
    plan = json.loads((library / "go2rust-initialized-library.json").read_text())
    resource = json.loads((library / "go2rust-initialized-library-resource.json").read_text())
    pair = json.loads((library / "go2rust-initialized-library-resource-factory-error-result.json").read_text())
    check(plan["Schema"] == "go2rust-ordinary-initialized-library/v1" and
          plan["Package"] == "example.invalid/initialized-library-raw-string-smoke" and
          [row["Name"] for row in plan["Exports"]] == ["NewToken", "Contents", "Close"] and
          [row.get("StringInputParameters", []) for row in plan["Exports"]] == [[0], [], []] and
          all(not row.get("ByteInputParameters") for row in plan["Exports"]) and
          plan["PublicRawGeneratedFunctions"] is False and not (library / "src/main.rs").exists(),
          "wrong raw-string recurring selected scope")
    check(resource["Schema"] == "go2rust-ordinary-initialized-library-resource/v5" and
          resource["Nominal"] == "Token" and resource["Factory"] == plan["Exports"][0] and
          resource["Methods"] == plan["Exports"][1:] and
          resource["IndependentFactoryRawStringInputCopies"] is True and
          resource["FactoryRawStringBytes"] is True and
          resource["PublicRawGoPointer"] is False and
          not resource.get("PreservesFactoryInputNilEmpty", False) and
          pair["Schema"] == "go2rust-initialized-library-resource-factory-error-result/v3" and
          pair["Factory"] == resource["Factory"] and pair["ActualErrorIdentity"] is True and
          [(r["Package"], r["Variable"]) for r in pair["SingletonRoots"]] ==
          [(plan["Package"], "Unavailable")],
          "wrong actual raw-string factory ownership/identity")
    emitted = census(library)
    (consumer / "src").mkdir(parents=True)
    shutil.copyfile(source / "consumer.rs", consumer / "src/main.rs")
    (consumer / "Cargo.toml").write_text(
        '[package]\nname = "raw-string-smoke"\nversion = "0.0.0"\nedition = "2021"\n'
        '[dependencies]\ngo2rust-output = { path = "../library" }\n')
    e = {**rust_env, "CARGO_TARGET_DIR": str(target)}
    check(not shutil.which("go", path=e["PATH"]), "Go visible in external raw-string build")
    run(cargo, "generate-lockfile", "--offline", cwd=consumer, env=e)
    meta = json.loads(run(cargo, "metadata", "--format-version=1", "--locked", "--offline",
                          cwd=consumer, env=e, capture=True))
    check({p["name"] for p in meta["packages"]} == {"go2rust-output", "raw-string-smoke"} and
          all(p["source"] is None for p in meta["packages"]), "unexpected external dependency")
    frozen_consumer = census(consumer)
    run(cargo, "build", "--locked", "--offline", cwd=consumer, env=e)
    clean.mkdir()
    empty.mkdir()
    executable = clean / "consumer"
    shutil.copyfile(target / "debug/raw-string-smoke", executable)
    executable.chmod(0o500)
    native = where / "native"
    run("go", "build", "-mod=readonly", "-buildvcs=false", "-o", native,
        "./cmd/reference", cwd=source, env=go_env)
    go_run = subprocess.run([native], cwd=clean, env={**go_env, "PATH": str(empty)},
                            capture_output=True, timeout=60)
    rust_run = subprocess.run([executable], cwd=clean, env={**e, "PATH": str(empty)},
                              capture_output=True, timeout=60)
    expected = (b"absent true true\nraw 8100f56d retained 8100f56d caller 2200f56d\n"
                b"empty false 0\nclose true true held 8100f56d\n")
    check((go_run.returncode, go_run.stdout, go_run.stderr) == (0, expected, b""),
          "different fresh raw-string Go reference")
    check((rust_run.returncode, rust_run.stdout, rust_run.stderr) ==
          (go_run.returncode, go_run.stdout, go_run.stderr),
          "different actual raw-string Rust consumer versus new Go input")
    check(census(original) == initial and census(source) == initial and
          census(library) == emitted and census(consumer) == frozen_consumer,
          "raw-string smoke modified original or generated sources")
    print("Initialized library production CLI: fresh raw Go string external consumer passed", flush=True)


def recursive_list_capsule(cli, go_env, rust_env, cargo, work, *, outer=False):
    # Authored dependency-free fixtures. One external List Example and
    # one same-package Queue-shaped Example cover the complete prepared
    # outer-owner/List linkage without fetching either upstream donor.
    # The separate optional jobs still own the authentic donor results.
    fixture = "recursive-queue-capsule" if outer else "recursive-list-capsule"
    module = "example.invalid/" + fixture
    selected = "bucket" if outer else "chain"
    package = module + "/" + selected
    external = package if outer else package + "_test [" + package + ".test]"
    test_go = selected + "/" + selected + "_test.go"
    original = ROOT / "tooling/ci/testdata" / fixture
    expected_map = {"chain/chain.go": (module + "/chain", "production"),
                    test_go: (external, "test")}
    if outer:
        expected_map["bucket/bucket.go"] = (package, "production")
    paths = {"go.mod"} | set(expected_map)
    display = "Queue" if outer else "List"
    roots = [(external, test_go, "example", "Example", True)]
    if not outer:
        roots.append((external, test_go, "example", "ExampleHolder_Add", False))

    def sources(where):
        found = {p.relative_to(where).as_posix() for p in where.rglob("*") if p.is_file()}
        check(found == paths, "unexpected recursive owner capsule source inventory")
        return {rel: (where / rel).read_bytes() for rel in sorted(found)}

    def captured(args, cwd, env):
        result = subprocess.run([str(x) for x in args], cwd=cwd, env=env,
                                capture_output=True, timeout=90)
        if result.returncode:
            raise RuntimeError(f"recursive owner capsule command failed: {args!r}: "
                               f"{result.stdout[-8192:]!r} {result.stderr[-8192:]!r}")
        return result

    where = work / fixture
    where.mkdir()
    source, crate, clean, target = (where / name for name in ("go-source", "crate", "clean", "target"))
    original_bytes = sources(original)
    shutil.copytree(original, source)
    check(sources(source) == original_bytes, "recursive owner capsule snapshot changed bytes")
    native = captured(["go", "test", "-mod=readonly", "-json", "-count=1", "-run", "^Example$", "./" + selected],
                      source, go_env)
    events = [json.loads(line) for line in native.stdout.splitlines()]
    for action in ("run", "pass"):
        check([(e["Package"], e["Test"]) for e in events if e["Action"] == action and "Test" in e]
              == [(package, "Example")], f"wrong native recursive owner capsule roots: {action}")
    check(not native.stderr and not any(e["Action"] == "skip" and "Test" in e for e in events),
          "unexpected native recursive owner capsule stderr or skipped root")

    captured([cli, "translate", "--source", source, "--package", "./" + selected, "--tests", "examples",
              "--example-root", "Example", "--rust-layout", "legacy", "--postprocess", "none", "--out", crate],
             source, go_env)
    check(sources(source) == original_bytes, "original authored capsule source changed during translation")
    manifest = json.loads((crate / "go2rust-manifest.json").read_text())
    selection = json.loads((crate / "go2rust-test-selection.json").read_text())
    expected_leaves = {}
    aliases = {}
    facades = set()
    check(manifest["schema"] == "go2rust-manifest/v1" and len(manifest["files"]) == len(expected_map) and
          (not manifest.get("test_only_packages") if outer else manifest["test_only_packages"] == [external]), "wrong recursive owner capsule manifest graph")
    for item in manifest["files"]:
        go = item["go"]
        path = Path("src/ported", go.removesuffix(".go") + ".rs")
        check(go in expected_map and go not in expected_leaves and
              (item["package"], item["role"]) == expected_map[go] and
              item["sha256"] == hashlib.sha256(original_bytes[go]).hexdigest() and item["rust"] == path.as_posix(),
              "wrong physical recursive owner capsule producer/test mapping")
        group = "p_" + hashlib.sha256(item["package"].encode()).hexdigest()[:16]
        facade = Path("src/groups", group, "mod.rs")
        alias = "../../" + path.relative_to("src").as_posix()
        leaf = "f_" + hashlib.sha256(go.encode()).hexdigest()[:16]
        attr = "#[cfg(test)] " if item["role"] == "test" else ""
        group_attr = attr if not outer else ""
        facades.add(facade)
        check((crate / "src/lib.rs").read_bytes().splitlines().count(
              f'{group_attr}#[path="groups/{group}/mod.rs"] pub mod {group};'.encode()) == 1 and
              (crate / facade).read_bytes().splitlines().count(
              f'{attr}#[path="{alias}"] mod {leaf};'.encode()) == 1,
              "wrong physical recursive owner capsule module and test facade")
        aliases[(facade.parent / alias).as_posix()] = path
        expected_leaves[go] = path
        if item["role"] == "test":
            test_symbol = f"{group}::{leaf}::g_Example"
            if outer:
                raw = (crate / path).read_bytes()
                check(all(("::g_" + op + "(").encode() in raw for op in ("Add", "Visit")) and
                      b"crate::go_example::run(" in raw, "the Queue capsule did not invoke the actual translated owner")
    check(selection["schema"] == "go2rust-test-selection/v1" and selection["mode"] == "examples" and
          selection["package"] == package and
          [(r["package"], r["go"], r["kind"], r["name"], r["selected"]) for r in selection["roots"]]
          == roots,
          "recursive owner capsule must preserve selection of the authored root")
    rust_sources = {p.relative_to(crate): p.read_bytes() for p in sorted((crate / "src").rglob("*.rs"))
                    if p.is_file() and not p.is_symlink()}
    required = set(expected_leaves.values()) | {Path("src", name + ".rs") for name in
                                                ("lib", "go_example", "go_recursive_record", "go_ptr", "go_string")}
    if outer:
        required |= facades | {Path("src", name + ".rs") for name in ("go_slice", "go_typed_panic")}
        raw = rust_sources[expected_leaves["bucket/bucket.go"]]
        check(raw.count(b"pub fn g_") == 14 and b"g_size: i64" in raw and
              b"::go_ptr::Ptr<crate::p_" in raw and
              b".wrapping_add(1)" in raw and b".wrapping_sub(1)" in raw,
              "the Queue capsule has no complete translated retained-owner/count producer")
    # The independent Optional donor replay still runs both profiles and
    # observes exact pretrim bytes. This small authored required smoke
    # runs one fresh debug binary under normal Example semantics.
    shutil.rmtree(source)
    clean.mkdir()
    cargo_home = where / "cargo-home"
    cargo_home.mkdir()
    rust = {**rust_env, "CARGO_TARGET_DIR": str(target), "CARGO_HOME": str(cargo_home)}
    for k in ("GO2RUST_EXAMPLE_PRETRIM_PATH", "RUSTFLAGS", "CARGO_ENCODED_RUSTFLAGS", "RUSTC_WRAPPER", "RUSTC_WORKSPACE_WRAPPER"):
        rust.pop(k, None)
    check(not shutil.which("go", path=rust["PATH"]), "Go is visible in recursive owner capsule Rust tool PATH")
    built = captured([cargo, "test", "--lib", "--no-run", "--locked", "--offline", "--message-format=json"],
                     crate, rust)
    records = [json.loads(line) for line in built.stdout.splitlines()]
    check([r["success"] for r in records if r["reason"] == "build-finished"] == [True],
          "recursive owner capsule built no fresh successful target")
    [artifact] = [r for r in records if r["reason"] == "compiler-artifact" and r.get("executable")
                  and r["profile"]["test"] and r["target"]["kind"] == ["lib"]]
    exe = Path(artifact["executable"])
    check(not artifact["fresh"] and Path(artifact["manifest_path"]) == crate / "Cargo.toml" and
          Path(artifact["target"]["src_path"]) == crate / "src/lib.rs" and exe.parent == target / "debug/deps" and
          exe.is_file() and not exe.is_symlink() and exe.resolve(strict=True) == exe,
          "wrong actual linked recursive owner capsule test executable")
    dep = exe.with_suffix(".d")
    check(dep.is_file() and not dep.is_symlink() and dep.stat().st_size < 65536, "bad recursive owner capsule dep-info")
    rule = str(exe).replace(chr(92), chr(92) * 2).replace(" ", chr(92) + " ") + ": "
    [words] = [line[len(rule):] for line in dep.read_text().splitlines() if line.startswith(rule)]
    spellings = {p.as_posix(): p for p in rust_sources} | aliases
    deps, end = set(), 0
    for match in re.finditer(r"(?:\\[ \\]|[^\\\s])+", words):
        gap = words[end:match.start()]
        check(not gap.strip(" \t") and (end == 0 or gap), "bad recursive owner capsule dep-info token")
        end = match.end()
        word = re.sub(r"\\([ \\])", r"\1", match.group()).removeprefix(crate.as_posix() + "/")
        check(word in spellings, "recursive owner capsule Rust binary depended on an unknown source")
        deps.add(spellings[word])
    check(not words[end:].strip(" \t") and required <= deps <= set(rust_sources),
          "recursive owner capsule physical producer and test are not both linked")
    no_go = {"HOME": str(clean), "PATH": "", "LC_ALL": "C", "TZ": "UTC"}
    listing = captured([exe, "--list", "--format", "terse"], clean, no_go)
    check(not listing.stderr and listing.stdout == (test_symbol + ": test\n").encode(),
          "unexpected recursive owner capsule Rust test roster")
    run = captured([exe, "--exact", test_symbol, "--test-threads", "1", "--nocapture"], clean, no_go)
    check(not run.stderr and rust_names(run.stdout) == {"example"} and
          b"1 passed; 0 failed; 0 ignored" in run.stdout, "original authored recursive owner capsule did not pass")
    check(sources(original) == original_bytes and not source.exists() and
          all((crate / p).read_bytes() == data for p, data in rust_sources.items()),
          "recursive owner capsule source custody changed")
    print(f"Authored recursive {display} capsule: native normalized + one linked Go-free Rust debug Example", flush=True)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("command", choices=("go","parity","race"))
    parser.add_argument("compiler", type=Path)
    a = parser.parse_args()
    cli = a.compiler.resolve()
    if a.command == "parity":
        parity(cli)
    else:
        go_checks(cli, race=a.command == "race")


if __name__ == "__main__":
    main()
