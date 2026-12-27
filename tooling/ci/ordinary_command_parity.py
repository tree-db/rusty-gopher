"""Pinned ordinary command parity; consume native reference only after both generated runs pass."""

import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess


def _dep_rules(raw):
    """Lex Make-style depfile rules, including escaped spaces and continuations."""
    text = raw.decode("utf-8").replace("\\\r\n", " ").replace("\\\n", " ")
    rules = []
    for line in text.splitlines():
        if not line.strip() or line.lstrip().startswith("#"):
            continue
        lhs, rhs, word = [], [], []
        split = False
        i = 0

        def flush():
            if word:
                (rhs if split else lhs).append("".join(word))
                word.clear()

        while i < len(line):
            char = line[i]
            if char == "\\":
                i += 1
                if i == len(line):
                    raise ValueError("trailing depfile escape")
                word.append(line[i])
            elif char == "$":
                i += 1
                if i == len(line) or line[i] != "$":
                    raise ValueError("unsupported depfile variable reference")
                word.append("$")
            elif char == ":" and not split:
                flush()
                split = True
            elif char == "#":
                break
            elif char.isspace():
                flush()
            else:
                word.append(char)
            i += 1
        flush()
        if not split or not lhs:
            raise ValueError("invalid depfile rule")
        rules.append((lhs, rhs))
    return rules


def run_ordinary_command_parity(
    root, cli, go_env, rust_env, cargo, work, check, *,
    fixture, expected_stderr, markers, linked_runtime, append_profile=None,
):
    """Build two complete generated profiles and compare with one new native command."""
    check(re.fullmatch(r"[a-z0-9-]+", fixture) is not None,
          "invalid ordinary command fixture name")
    # The optional explicit heap-capacity profile uses the existing
    # checked SDK receipt and matching native compiler oracle flag.
    # Default current callers retain exactly their former command.
    heap_mode = "go1.26.3-linux-amd64-v1-heap"
    heap_flag = "-gcflags=all=-d=variablemakethreshold=0"
    check(append_profile in (None, heap_mode), "unsupported ordinary parity append profile")
    work = work.resolve(strict=True)
    original = root / "tooling/ci/testdata" / fixture
    check(original.is_dir() and not original.is_symlink()
          and original.resolve(strict=True) == original,
          "missing ordinary command fixture")
    lexer_probe = b"out\\ file: src\\ file path\\#part a\\:b $$literal " + b"\\\n" + b" next\n"
    check(_dep_rules(lexer_probe) == [(["out file"], ["src file", "path#part", "a:b", "$literal", "next"])],
          "ordinary depfile lexer regression")

    def census(directory):
        paths = list(directory.rglob("*"))
        check(all(not p.is_symlink() and (p.is_dir() or p.is_file()) for p in paths),
              "nonregular or symlinked ordinary command input")
        return {p.relative_to(directory).as_posix(): hashlib.sha256(p.read_bytes()).hexdigest()
                for p in paths if p.is_file()}

    before = census(original)
    check(set(before) == {"go.mod", "main.go"} and len(list(original.iterdir())) == 2,
          "unexpected ordinary command source roster")
    where = work / ("ordinary-command-parity-" + fixture)
    where.mkdir()
    source, generated = where / "source", where / "generated"
    source.mkdir()
    for name in before:
        shutil.copyfile(original / name, source / name)
    check(census(source) == before, "ordinary command source copy changed")
    env = dict(go_env, GOPROXY="off", GOSUMDB="off", GOWORK="off",
               GOTOOLCHAIN="local", GOENV="off", GOFLAGS="")

    def invoke(args, cwd, process_env, timeout):
        result = subprocess.run(list(map(str, args)), cwd=cwd, env=process_env,
                                capture_output=True, timeout=timeout)
        check(result.returncode == 0,
              f"{fixture}: {args[0]} {args[1]} exit {result.returncode}: "
              f"{result.stderr[-2500:]!r} {result.stdout[-1500:]!r}")
        return result

    profile_args = [] if append_profile is None else ["--append-profile", append_profile]
    invoke([cli, "translate", "--backend", "typed-ir", "--source", source,
            "--package", ".", "--out", generated, "--tests", "omit",
            "--postprocess", "none", *profile_args], source, env, 120)
    check(generated.is_dir() and not generated.is_symlink()
          and generated.resolve(strict=True) == generated,
          "different actual ordinary generated crate")
    emitted = census(generated)
    check({"Cargo.toml", "Cargo.lock", "go2rust-manifest.json",
           "go2rust-typed-ir.json", "src/go/main.rs"} <= set(emitted),
          "incomplete actual ordinary generated crate")
    check(all(p.name not in {"build.rs", ".cargo"} for p in generated.rglob("*")),
          "unexpected generated build script or Cargo config")
    if append_profile is not None:
        receipt_path = generated / "go2rust-append-profile.json"
        check(receipt_path.is_file() and not receipt_path.is_symlink()
              and receipt_path.resolve(strict=True) == receipt_path,
              "missing actual explicit ordinary heap profile receipt")
        receipt = json.loads(receipt_path.read_bytes())
        required_sources = {
            "runtime/slice.go", "runtime/msize.go", "runtime/malloc.go",
            "internal/runtime/gc/sizeclasses.go", "internal/runtime/gc/malloc.go",
            "cmd/compile/internal/ssagen/ssa.go", "cmd/compile/internal/base/flag.go",
        }
        check(set(receipt) == {"profile", "oracle_go_flag", "go_source_sha256"}
              and receipt["profile"] == append_profile
              and receipt["oracle_go_flag"] == heap_flag
              and set(receipt["go_source_sha256"]) == required_sources,
              "different explicit ordinary heap profile source and oracle receipt")
        go_profile = json.loads(invoke(
            ["go", "env", "-json", "GOVERSION", "GOOS", "GOARCH", "GOAMD64",
             "GOEXPERIMENT", "GOFLAGS", "GOROOT"], source, env, 120).stdout)
        check({k: go_profile[k] for k in ("GOVERSION", "GOOS", "GOARCH",
                                         "GOAMD64", "GOEXPERIMENT", "GOFLAGS")}
              == {"GOVERSION": "go1.26.3", "GOOS": "linux", "GOARCH": "amd64",
                  "GOAMD64": "v1", "GOEXPERIMENT": "", "GOFLAGS": ""},
              "different actual native heap oracle environment")
        go_src = Path(go_profile["GOROOT"]) / "src"
        check(all(hashlib.sha256((go_src / rel).read_bytes()).hexdigest() == digest
                  for rel, digest in receipt["go_source_sha256"].items()),
              "actual Go SDK source differs from generated append-profile receipt")
    mapping = json.loads((generated / "go2rust-manifest.json").read_bytes())
    ir = json.loads((generated / "go2rust-typed-ir.json").read_bytes())
    rows = mapping["files"]
    check(mapping["backend"] == ir["backend"] == "typed-ir"
          and ir["legacy_fallback"] is False and len(rows) == 1,
          "different ordinary typed source inventory")
    row = rows[0]
    check(row["go"] == "main.go" and row["sha256"] == before["main.go"]
          and row["role"] == "production" and row["rust"] == "src/go/main.rs",
          "different actual ordinary source counterpart")
    program = (generated / row["rust"]).read_bytes()
    check(b"// Typed Go source counterpart: main.go" in program
          and all(marker.encode() in program for marker in markers),
          "actual direct callable or shared worker source markers missing")
    required_links = {row["rust"], *linked_runtime}
    check(required_links <= set(emitted), "missing required emitted runtime leaf")
    required_paths = {generated / name for name in required_links}
    check(all(p.is_file() and p.resolve(strict=True) == p for p in required_paths),
          "different physical emitted runtime leaves")

    home, cargo_home, scratch, metadata_target = (
        where / name for name in ("home", "cargo-home", "scratch", "metadata-target"))
    for directory in (home, cargo_home, scratch, metadata_target):
        directory.mkdir()
    def check_cargo_custody():
        for directory in (home, cargo_home, scratch, metadata_target):
            check(directory.is_dir() and not directory.is_symlink()
                  and directory.resolve(strict=True) == directory,
                  "different private Cargo work directory")
        for parent in (generated, *generated.parents, home):
            for config in (parent / ".cargo/config", parent / ".cargo/config.toml"):
                check(not config.exists() and not config.is_symlink(),
                      "unexpected ancestor/private Cargo config")
        for config in (cargo_home / "config", cargo_home / "config.toml"):
            check(not config.exists() and not config.is_symlink(),
                  "unexpected private CARGO_HOME config")

    check_cargo_custody()
    cargo_env = dict(HOME=str(home), CARGO_HOME=str(cargo_home), TMPDIR=str(scratch),
                     PATH=rust_env["PATH"], RUSTC=rust_env["RUSTC"],
                     CARGO_TARGET_DIR=str(metadata_target), CARGO_NET_OFFLINE="true", CARGO_INCREMENTAL="0",
                     CARGO_TERM_COLOR="never", LC_ALL="C")
    check(not shutil.which("go", path=cargo_env["PATH"]), "Go visible in generated Rust build path")
    manifest = generated / "Cargo.toml"
    metadata = json.loads(invoke([cargo, "metadata", "--format-version=1", "--no-deps",
                                  "--locked", "--offline", "--manifest-path", manifest],
                                 generated, cargo_env, 120).stdout)
    packages = metadata["packages"]
    check(len(packages) == 1 and Path(metadata["workspace_root"]).resolve(strict=True) == generated
          and Path(metadata["target_directory"]).resolve(strict=True) == metadata_target,
          "unexpected generated ordinary workspace or metadata target directory")
    check_cargo_custody()
    package = packages[0]
    check(not package["dependencies"] and package["source"] is None
          and Path(package["manifest_path"]).resolve(strict=True) == manifest
          and metadata["workspace_members"] == [package["id"]]
          and all("custom-build" not in target["kind"] for target in package["targets"]),
          "unexpected dependency, source, manifest or build target")
    bins = [target for target in package["targets"] if target["kind"] == ["bin"]]
    check(len(bins) == 1 and Path(bins[0]["src_path"]).resolve(strict=True).is_relative_to(generated)
          and Path(bins[0]["src_path"]).resolve(strict=True).relative_to(generated).as_posix() in emitted,
          "different generated command binary source")
    bin_name = bins[0]["name"]
    check(bin_name not in {"", ".", ".."} and Path(bin_name).name == bin_name,
          "different generated executable name")

    def physical_dep(word):
        path = Path(word)
        if not path.is_absolute():
            path = generated / path
        return Path(os.path.normpath(path))

    def app(executable, label):
        isolated = where / ("run-" + label)
        isolated.mkdir()
        run_temp = isolated / "tmp"
        run_temp.mkdir()
        run_env = dict(HOME=str(isolated), TMPDIR=str(run_temp), PATH="", LC_ALL="C", TZ="UTC")
        return subprocess.run([str(executable)], cwd=isolated, env=run_env,
                              capture_output=True, timeout=12)

    expected = (0, b"", expected_stderr)
    generated_results = []
    # There is deliberately no native build/run until both independent
    # Rust profiles have built and produced this fresh fixture's expected
    # output. That preserves the one native observation if Rust is held.
    for profile, flags in (("debug", []), ("release", ["--release"])):
        target_dir = where / ("target-" + profile)
        target_dir.mkdir()
        profile_env = dict(cargo_env, CARGO_TARGET_DIR=str(target_dir))
        build = invoke([cargo, "build", "--locked", "--offline", "--jobs", "1", "--bins",
                        "--message-format=json-render-diagnostics", "--manifest-path", manifest, *flags],
                       generated, profile_env, 180)
        artifacts = [entry for entry in (json.loads(line) for line in build.stdout.splitlines() if line)
                     if entry.get("reason") == "compiler-artifact" and entry.get("executable")
                     and entry.get("target", {}).get("kind") == ["bin"]]
        check(len(artifacts) == 1, "missing unique actual ordinary Rust executable")
        artifact = artifacts[0]
        exe = Path(artifact["executable"])
        check(not artifact["fresh"] and artifact["target"]["name"] == bin_name
              and Path(artifact["manifest_path"]).resolve(strict=True) == manifest
              and Path(artifact["target"]["src_path"]).resolve(strict=True)
                  == Path(bins[0]["src_path"]).resolve(strict=True)
              and exe.is_file() and not exe.is_symlink()
              and exe.resolve(strict=True) == exe == target_dir / profile / bin_name,
              "different actual fresh Rust executable")
        depfile = exe.with_name(exe.name + ".d")
        check(depfile.is_file() and not depfile.is_symlink(), "missing actual executable depfile")
        dependencies = [rhs for lhs, rhs in _dep_rules(depfile.read_bytes())
                        if exe in {physical_dep(word) for word in lhs}]
        check(len(dependencies) == 1, "missing unique actual executable depfile rule")
        physical_dependencies = {physical_dep(word) for word in dependencies[0]}
        check(required_paths <= physical_dependencies,
              "actual executable not linked to expected physical ordinary runtime/counterpart")
        for path in physical_dependencies:
            if path.is_relative_to(generated) or path.is_relative_to(target_dir):
                check(path.is_file() and not path.is_symlink() and path.resolve(strict=True) == path,
                      "different physical generated/target depfile leaf")
        check_cargo_custody()
        result = app(exe, profile)
        observed = (result.returncode, result.stdout, result.stderr)
        check(observed == expected, f"{fixture} {profile}: unexpected Rust output {observed!r}")
        generated_results.append(observed)
        check_cargo_custody()
        check(census(generated) == emitted, "generated crate changed during build/run")

    native = where / "native"
    native_profile_flags = [] if append_profile is None else [heap_flag]
    invoke(["go", "build", "-buildvcs=false", "-trimpath", *native_profile_flags, "-o", native, "."],
           source, env, 120)
    check(native.is_file() and not native.is_symlink() and native.resolve(strict=True) == native,
          "different actual native Go command")
    oracle = app(native, "go")
    want = (oracle.returncode, oracle.stdout, oracle.stderr)
    check(want == expected and all(observed == want for observed in generated_results),
          f"{fixture}: native and generated profiles differ: {want!r}")
    check_cargo_custody()
    check(census(original) == before and census(source) == before and census(generated) == emitted,
          "ordinary parity changed original, copied source or generated crate")
    if append_profile is not None:
        print(f"{fixture}: actual SDK receipt {emitted['go2rust-append-profile.json']} "
              f"explicit profile {append_profile}, native oracle flag {heap_flag}", flush=True)
    print(f"{fixture}: fresh source SHA256 {before['main.go']}; Rust counterpart SHA256 "
          f"{emitted[row['rust']]}; Go and Go-free Rust debug/release matched exact "
          f"status/stdout/stderr {expected!r} (native run once)", flush=True)
