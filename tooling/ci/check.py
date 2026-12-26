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
        initialized_library_cli_smoke(cli, env, native, tools/"cargo", w)
        initialized_library_cli_smoke(cli, env, native, tools/"cargo", w, owned=True)
        initialized_library_resource_mixed_runtime_smoke(cli, env, native, tools/"cargo", w)
        native_join_tls_smoke(cli, env, native, tools/"rustc", w)


def native_join_tls_smoke(cli, go_env, rust_env, rustc, work):
    """Recurring current Linux runtime smoke, never the retained qualification."""
    check(os.uname().sysname == "Linux" and os.uname().machine == "x86_64",
          "current native Join TLS smoke requires the existing Linux qualification profile")
    original = ROOT / "tooling/ci/testdata/native-join-tls-smoke"

    def census(where):
        return {p.relative_to(where).as_posix(): hashlib.sha256(p.read_bytes()).hexdigest()
                for p in where.rglob("*") if p.is_file()}

    before = census(original)
    check(set(before) == {"go.mod", "main.go"}, "unexpected current Join TLS fixture roster")
    where = work / "native-join-tls-current-smoke"
    where.mkdir()
    source, emitted, harness, detached, clean = (where / n for n in
        ("go-source", "generated-current", "runtime-unit-source", "detached", "clean"))
    shutil.copytree(original, source)
    check(census(source) == before, "current Join TLS fixture copy changed")
    run(cli, "translate", "--source", source, "--package", ".", "--backend", "typed-ir",
        "--tests", "omit", "--postprocess", "none", "--out", emitted, env=go_env)
    current = census(emitted)
    runtime = ROOT / "internal/compiler/runtime"
    modules = ("go_interface.rs", "go_interface_std.rs", "go_memory.rs", "go_fmt_scalar.rs")
    raw_templates = {name: (runtime / name).read_bytes() for name in modules}
    harness.mkdir()
    for name in modules:
        actual = (emitted / "src" / name).read_bytes()
        template = raw_templates[name]
        if name == "go_fmt_scalar.rs":
            check(actual.startswith(template) and len(actual) > len(template)
                  and all(marker in actual[len(template):] for marker in
                          (b"GO_FMT_PRINT_RANGES", b"fn append_go_shortest_f32", b"fn append_go_shortest_f64")),
                  "current compiler did not materialize its genuine formatter continuation")
        else:
            check(actual == template, "current emitted runtime differs from tracked source: " + name)
        (harness / name).write_bytes(actual)
    (harness / "main.rs").write_text(
        "mod go_fmt_scalar;\nmod go_interface;\nmod go_memory;\nmod go_interface_std;\n", encoding="utf-8")
    linked = {str(harness / name) for name in (*modules, "main.rs")}
    harness_before = census(harness)
    check(not shutil.which("go", path=rust_env["PATH"]), "Go visible in current Rust smoke build")
    executable = where / "join-tls-unit"
    dep = where / "join-tls-unit.d"
    run(rustc, "--edition=2021", "--test", "--crate-name", "native_join_tls_current_smoke",
        "--emit=dep-info=" + str(dep) + ",link=" + str(executable),
        "-C", "opt-level=0", "-C", "debug-assertions=yes", "-C", "overflow-checks=yes",
        harness / "main.rs", cwd=where, env=rust_env)
    rules = [line for line in dep.read_text().splitlines() if line.startswith(str(executable) + ": ")]
    check(len(rules) == 1 and set(rules[0].split(": ", 1)[1].split()) == linked,
          "different current actual runtime smoke dependency roster")
    binary = executable.read_bytes()
    check(binary.startswith(b"\x7fELF"), "current Join TLS unit is not a Rust ELF")
    detached.mkdir()
    clean.mkdir()
    unit = detached / executable.name
    unit.write_bytes(binary)
    unit.chmod(0o500)
    home, tmp, cwd, empty = (clean / name for name in ("home", "tmp", "cwd", "path"))
    for path in (home, tmp, cwd, empty):
        path.mkdir()
    run_env = {"PATH": str(empty), "HOME": str(home), "TMPDIR": str(tmp), "LC_ALL": "C", "TZ": "UTC"}
    check(not shutil.which("go", path=run_env["PATH"]) and not shutil.which("cargo", path=run_env["PATH"]),
          "Go or Cargo visible in detached current runtime smoke")
    test = "go_interface_std::tests::native_join_recurring_late_alias_release_smoke"
    observed = subprocess.run([unit, test, "--exact", "--test-threads=1"], cwd=cwd, env=run_env,
                              capture_output=True, timeout=60)
    check(observed.returncode == 0 and observed.stderr == b"" and b"running 1 test" in observed.stdout
          and (b"test " + test.encode() + b" ... ok") in observed.stdout
          and b"test result: ok. 1 passed; 0 failed; 0 ignored;" in observed.stdout,
          "current distinct late TLS alias smoke failed: " + repr((observed.returncode, observed.stdout, observed.stderr)))
    check(unit.read_bytes() == binary and executable.read_bytes() == binary
          and census(original) == before and census(source) == before
          and census(emitted) == current and census(harness) == harness_before
          and all((runtime / name).read_bytes() == raw for name, raw in raw_templates.items()),
          "current Join TLS smoke changed source/runtime/binary inputs")
    print("Current native Join late TLS alias release: one exact Rust smoke passed; no Go application run", flush=True)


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


def initialized_library_cli_smoke(cli, go_env, rust_env, cargo, work, *, owned=False):
    """Recurring small production CLI + external Rust session smoke.

    This is a distinct authored local library, not the retained isolated
    CLI/native/poison qualification and not another native parity claim.
    """
    fixture = "initialized-library-owned-cli-smoke" if owned else "initialized-library-cli-smoke"
    original = ROOT / "tooling/ci/testdata" / fixture
    expected = {"go.mod", "library.go", "consumer.rs"}

    def census(where):
        return {p.relative_to(where).as_posix(): hashlib.sha256(p.read_bytes()).hexdigest()
                for p in where.rglob("*") if p.is_file()}

    before = census(original)
    check(set(before) == expected, "unexpected initialized library smoke fixture roster")
    where = work / fixture
    where.mkdir()
    source, library, consumer, target, clean = (where / name for name in
        ("go-source", "generated-library", "external-consumer", "target", "clean"))
    shutil.copytree(original, source)
    check(census(source) == before, "initialized library smoke source copy changed")
    command = [cli, "translate", "--source", source, "--package", ".",
               "--backend", "typed-ir", "--tests", "omit", "--postprocess", "none"]
    if owned:
        selected = ["--initialized-library-byte-snapshot-export", "Current",
                    "--initialized-library-byte-snapshot-export", "CurrentKey",
                    "--initialized-library-byte-input-export", "Remember",
                    "--initialized-library-byte-error-export", "Pair"]
        invalid = ["--initialized-library-byte-snapshot-export", "BadSnapshot"]
        invalid_detail = "explicit owned byte snapshot requires exactly one actual []byte result BadSnapshot"
    else:
        selected = ["--initialized-library-export", "Value"]
        invalid = ["--initialized-library-export", "Missing"]
        invalid_detail = "actual checked exported package function Missing"
    run(*command, *selected, "--out", library, env=go_env)
    refused = where / "invalid-output"
    bad = subprocess.run([str(x) for x in command + invalid + ["--out", refused]],
                        cwd=where, env=go_env, capture_output=True, timeout=90)
    check(bad.returncode == 2 and not bad.stdout and not refused.exists() and not refused.is_symlink(),
          "invalid initialized library export did not fail before output")
    failure = json.loads(bad.stderr)
    check(failure["code"] == "typed-ir-unsupported" and
          invalid_detail in failure["detail"],
          "wrong initialized library invalid export diagnostic")
    receipt = json.loads((library / "go2rust-initialized-library.json").read_text())
    check(receipt["Schema"] == "go2rust-ordinary-initialized-library/v1" and
          receipt["Package"] == "example.invalid/" + fixture and
          [row["Name"] for row in receipt["Exports"]] == (["Current", "CurrentKey", "Remember", "Pair"] if owned else ["Value"]) and
          receipt["PublicRawGeneratedFunctions"] is False and
          len(receipt["InitPackages"]) == 1 and
          not (library / "src/main.rs").exists(),
          "wrong actual selected initialized scalar library")
    rust_source = (library / "src/lib.rs").read_text()
    if owned:
        check("pub fn snapshot_Current(" in rust_source and "pub fn snapshot_CurrentKey(" in rust_source and
              "pub fn copy_in_snapshot_Remember(" in rust_source and
              "pub fn byte_error_Pair(" in rust_source and "pub fn call_BadSnapshot(" not in rust_source,
              "wrong actual public copied-input/owned-result API")
        snapshot = json.loads((library / "go2rust-initialized-library-byte-snapshots.json").read_text())
        incoming = json.loads((library / "go2rust-initialized-library-byte-input-copies.json").read_text())
        pair = json.loads((library / "go2rust-initialized-library-byte-error-results.json").read_text())
        check(snapshot["Schema"] == "go2rust-initialized-library-byte-snapshots/v1" and
              snapshot["Exports"] == ["Current", "CurrentKey", "Remember"] and snapshot["RustOwnedCopy"] is True and
              snapshot["PreservesNilEmpty"] is True and snapshot["GoMutationAliasPreserved"] is False,
              "wrong actual owned byte snapshot receipt")
        check(incoming["Schema"] == "go2rust-initialized-library-byte-input-copies/v2" and
              incoming["Exports"] == [{"Name":"Remember","Parameters":[0,1],"ByteSnapshotResult":True}] and
              incoming["DistinctGoInputCopies"] is True and incoming["GoCallerMutationAliasPreserved"] is False,
              "wrong actual independent input copies receipt")
        check(pair["Schema"] == "go2rust-initialized-library-byte-error-results/v1" and
              [row["Name"] for row in pair["Exports"]] == ["Pair"] and
              [(row["Package"],row["Variable"]) for row in pair["SingletonRoots"]] == [(receipt["Package"],"Missing")] and
              pair["PreservesSimultaneousValueAndError"] is True and pair["ActualErrorIdentity"] is True and
              pair["PublicRawGoErrors"] is False,"wrong actual owned byte/error result scope")
    else:
        check("pub fn call_Value(" in rust_source and "pub fn call_Unselected(" not in rust_source,
              "wrong actual selected scalar initialized library API")
    check(not re.search(r"^pub mod ", rust_source, re.MULTILINE),
          "initialized library exposed a raw package module")
    emitted = census(library)
    consumer.mkdir()
    (consumer / "src").mkdir()
    shutil.copyfile(source / "consumer.rs", consumer / "src/main.rs")
    (consumer / "Cargo.toml").write_text(
        f'[package]\nname = "{fixture}"\nversion = "0.0.0"\nedition = "2021"\n'
        '[dependencies]\ngo2rust-output = { path = "../generated-library" }\n')
    e = {**rust_env, "CARGO_TARGET_DIR": str(target)}
    check(not shutil.which("go", path=e["PATH"]), "Go visible in external initialized library smoke")
    run(cargo, "generate-lockfile", "--offline", cwd=consumer, env=e)
    meta = json.loads(run(cargo, "metadata", "--format-version=1", "--locked", "--offline",
                          cwd=consumer, env=e, capture=True))
    check({p["name"] for p in meta["packages"]} == {"go2rust-output", fixture} and
          all(p["source"] is None for p in meta["packages"]),
          "unexpected external Rust dependency in initialized library smoke")
    run(cargo, "build", "--locked", "--offline", cwd=consumer, env=e)
    clean.mkdir()
    binary = clean / "consumer"
    shutil.copyfile(target / "debug" / fixture, binary)
    binary.chmod(0o500)
    empty = where / "empty-path"
    empty.mkdir()
    result = subprocess.run([binary], cwd=clean, env={**e, "PATH": str(empty)},
                            capture_output=True, timeout=60)
    expected_output = b"owned byte/error smoke\n" if owned else b"initialized 23\n"
    check((result.returncode, result.stdout, result.stderr) == (0, expected_output, b""),
          f"external initialized library consumer failed: {result.returncode}, {result.stdout!r}, {result.stderr!r}")
    check(census(source) == before and census(original) == before and census(library) == emitted,
          "initialized library smoke changed original or generated source")
    kind = "owned byte/error copies" if owned else "scalar export"
    print(f"Initialized library production CLI: {kind} + invalid selection + external Rust session smoke passed",
          flush=True)


def initialized_library_resource_mixed_runtime_smoke(cli, go_env, rust_env, cargo, work):
    """Fresh small recurring production factory/error and mixed-proof smoke.

    Both cases use new authored local source, not a retained isolated
    runtime qualification. Only the valid native command has a Rust
    parity counterpart; the poison and borrow controls are Rust-only.
    """
    original = ROOT / "tooling/ci/testdata/initialized-library-resource-mixed-runtime-smoke"
    pins = {
        "go.mod": "f359dc9d645a890f679fcd925847e4d1b51417a77063ca494b1d5ab7f66473cb",
        "library.go": "9496d4017c51f2fe25fb5154fc76cae85f48b8c897cd7d4c1d021b12e38c81b5",
        "cmd/resource/main.go": "8613c4e048616370bec63204ccb471ce9040d76f233061a1ad2daea0e05ed7e4",
        "cmd/mixed/main.go": "e171ccb45229e0cbfd90654a10240c992013cdd62aea7bdae8b50c64ae1ff88c",
        "resource.rs": "33c76669d1ffab6e6378bc44ddd4a7f60fd53dea83b76d3404907736ec4efab4",
        "mixed.rs": "f3f242d83cd06fb1b61685abe8ec0beefe12e9ff9fa89182bfb981e86e7b63b2",
        "resource-poison.rs": "703f68e403b34ecb95b0f09f61cd14b6371ea31617f3e651a3a25ee5fd33ba6a",
        "resource-borrow.rs": "1a5c18a6edab34a58657cc29f048d9b6c1a398b71ee73b6aed2f3449a798f2fd",
    }

    def census(where):
        return {p.relative_to(where).as_posix(): hashlib.sha256(p.read_bytes()).hexdigest()
                for p in where.rglob("*") if p.is_file()}

    check(census(original) == pins, "different recurring factory/mixed smoke fixture")
    where = work / "initialized-library-resource-mixed-runtime-smoke"
    where.mkdir()
    source = where / "go-source"
    shutil.copytree(original, source)
    check(census(source) == pins, "different recurring factory/mixed source copy")
    empty = where / "empty-path"
    empty.mkdir()
    command = [cli, "translate", "--source", source, "--package", ".",
               "--backend", "typed-ir", "--tests", "omit", "--postprocess", "none"]
    cases = [
        ("resource", ["--initialized-library-resource-error-factory", "Open",
                      "--initialized-library-resource-method", "Read",
                      "--initialized-library-resource-method", "Divide",
                      "--initialized-library-resource-method", "Close"],
         b"open 0 true Missing\nopen 1 false Other\npartial 11 11\nclose true false\nopen 2 false nil\nsuccess 17\n"),
        ("mixed", ["--initialized-library-byte-error-export", "Direct",
                   "--initialized-library-byte-error-export", "Via"],
         b"direct false 0409 Missing\nflow false 040a Other\nloop false 060a Missing\nempty false  Other\nnil true  Missing\nheld false 0409 nil\nflow ok false 060b nil\n"),
    ]
    for kind, selected, expected in cases:
        library, consumer, target, clean = (where / (kind + "-" + name) for name in
                                           ("library", "consumer", "target", "clean"))
        run(*command, *selected, "--out", library, env=go_env)
        plan = json.loads((library / "go2rust-initialized-library.json").read_text())
        check(plan["Schema"] == "go2rust-ordinary-initialized-library/v1" and
              plan["Package"] == "example.invalid/initialized-library-resource-mixed-runtime-smoke" and
              plan["PublicRawGeneratedFunctions"] is False and len(plan["InitPackages"]) == 1 and
              not (library / "src/main.rs").exists(), "wrong recurring actual initialized library scope")
        emitted = census(library)
        rust_source = (library / "src/lib.rs").read_text()
        check(not re.search(r"^pub mod ", rust_source, re.MULTILINE),
              "recurring initialized library exposed raw modules")
        if kind == "resource":
            resource = json.loads((library / "go2rust-initialized-library-resource.json").read_text())
            pair = json.loads((library / "go2rust-initialized-library-resource-factory-error-result.json").read_text())
            check([r["Name"] for r in plan["Exports"]] == ["Open", "Read", "Divide", "Close"] and
                  resource["Schema"] == "go2rust-ordinary-initialized-library-resource/v3" and
                  resource["Factory"]["PointerErrorPair"] is True and resource["BorrowsInitializedSession"] is True and
                  resource["ImplicitCloseOnDrop"] is False and resource["PublicRawGoPointer"] is False and
                  pair["Schema"] == "go2rust-initialized-library-resource-factory-error-result/v1" and
                  pair["PreservesSimultaneousPointerAndError"] is True and "pub fn open_error_Open(" in rust_source,
                  "wrong recurring actual resource factory/error scope")
        else:
            pair = json.loads((library / "go2rust-initialized-library-byte-error-results.json").read_text())
            check([r["Name"] for r in plan["Exports"]] == ["Direct", "Via"] and
                  pair["Schema"] == "go2rust-initialized-library-byte-error-results/v3" and
                  [(r["Name"], r["Proof"]) for r in pair["Exports"]] ==
                     [("Direct", "direct"), ("Via", "compositional")] and
                  pair["RustOwnedByteCopy"] is True and pair["ActualErrorIdentity"] is True,
                  "wrong recurring actual mixed direct/compositional scope")
        consumer.mkdir()
        (consumer / "src/bin").mkdir(parents=True)
        shutil.copyfile(source / (kind + ".rs"), consumer / "src/bin/valid.rs")
        if kind == "resource":
            shutil.copyfile(source / "resource-poison.rs", consumer / "src/bin/poison.rs")
            shutil.copyfile(source / "resource-borrow.rs", consumer / "src/bin/borrow.rs")
        name = "initialized-runtime-smoke-" + kind
        relative = "../" + library.name
        (consumer / "Cargo.toml").write_text(
            f'[package]\nname = "{name}"\nversion = "0.0.0"\nedition = "2021"\n'
            f'[dependencies]\ngo2rust-output = {{ path = "{relative}" }}\n')
        e = {**rust_env, "CARGO_TARGET_DIR": str(target)}
        check(not shutil.which("go", path=e["PATH"]), "Go visible in recurring external resource/mixed build")
        run(cargo, "generate-lockfile", "--offline", cwd=consumer, env=e)
        meta = json.loads(run(cargo, "metadata", "--format-version=1", "--locked", "--offline",
                              cwd=consumer, env=e, capture=True))
        check({p["name"] for p in meta["packages"]} == {"go2rust-output", name} and
              all(p["source"] is None for p in meta["packages"]),
              "unexpected external dependency in recurring resource/mixed smoke")
        targets = {t["name"] for p in meta["packages"] if p["name"] == name for t in p["targets"]}
        check(targets == ({"valid", "poison", "borrow"} if kind == "resource" else {"valid"}),
              "wrong recurring external Rust consumer targets")
        frozen_consumer = census(consumer)
        run(cargo, "build", "--bin", "valid", "--locked", "--offline", cwd=consumer, env=e)
        if kind == "resource":
            run(cargo, "build", "--bin", "poison", "--locked", "--offline", cwd=consumer, env=e)
            refused = subprocess.run([str(cargo), "check", "--bin", "borrow", "--locked", "--offline"],
                                     cwd=consumer, env=e, capture_output=True, timeout=90)
            check(refused.returncode != 0 and b"error[E0499]" in refused.stderr and
                  b"more than once at a time" in refused.stderr and not (target / "debug/borrow").exists(),
                  "recurring factory overlapping session borrow did not fail with E0499")
        clean.mkdir()
        valid = clean / "valid"
        shutil.copyfile(target / "debug/valid", valid)
        valid.chmod(0o500)
        rust_run_env = {**e, "PATH": str(empty)}
        if kind == "resource":
            poison = clean / "poison"
            shutil.copyfile(target / "debug/poison", poison)
            poison.chmod(0o500)
            observed = subprocess.run([poison], cwd=clean, env=rust_run_env, capture_output=True, timeout=60)
            check((observed.returncode, observed.stdout, observed.stderr) ==
                  (0, b"receiver poison retained\n", b"receiver division body\n"),
                  "recurring actual receiver panic / next factory poison failed")
        native = where / (kind + "-native")
        run("go", "build", "-mod=readonly", "-buildvcs=false", "-o", native,
            "./cmd/" + kind, cwd=source, env=go_env)
        go_run = subprocess.run([native], cwd=clean, env={**go_env, "PATH": str(empty)},
                                capture_output=True, timeout=60)
        rust_run = subprocess.run([valid], cwd=clean, env=rust_run_env,
                                  capture_output=True, timeout=60)
        check((go_run.returncode, go_run.stdout, go_run.stderr) == (0, expected, b""),
              "different actual fresh recurring Go reference")
        check((rust_run.returncode, rust_run.stdout, rust_run.stderr) ==
              (go_run.returncode, go_run.stdout, go_run.stderr),
              "different actual recurring external Rust versus new Go reference")
        check(census(source) == pins and census(original) == pins and
              census(library) == emitted and census(consumer) == frozen_consumer,
              "recurring factory/mixed smoke changed original or generated source")
    print("Initialized library production CLI: fresh resource factory and mixed Go/Rust recurring smoke passed",
          flush=True)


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
