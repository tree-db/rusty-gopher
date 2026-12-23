#!/usr/bin/env python3
"""Generic typed-IR differential replay for an ordinary command module (#802).

The source directory and package selector are parameters, not compiler
admission keys. Each successful run compares real process outputs and
exit codes, and records the physical generated sources.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import stat
import subprocess


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def run(label, args, directory, env, proof, timeout=180):
    p = subprocess.run([str(x) for x in args], cwd=directory, env=env,
                       stdin=subprocess.DEVNULL, stdout=subprocess.PIPE,
                       stderr=subprocess.PIPE, timeout=timeout, check=False)
    (proof / (label + ".stdout")).write_bytes(p.stdout)
    (proof / (label + ".stderr")).write_bytes(p.stderr)
    (proof / (label + ".status")).write_text(str(p.returncode) + "\n")
    return p


def successful(label, args, directory, env, proof):
    result = run(label, args, directory, env, proof)
    if result.returncode != 0:
        raise RuntimeError(f"{label}: exit {result.returncode}; see captured stderr")
    return result


def cargo_dependency_words(text):
    """Cargo 1.93.1 output_depinfo escapes ASCII spaces, and only spaces."""
    words, current = [], []
    pos = 0
    while pos < len(text):
        ch = text[pos]
        pos += 1
        if ch == "\\" and pos < len(text) and text[pos] == " ":
            current.append(" ")
            pos += 1
        elif ch == " ":
            if current:
                words.append("".join(current))
                current = []
        else:
            current.append(ch)
    if current:
        words.append("".join(current))
    return words


def bound_dependency_sources(raw, dependency, executable, directory):
    # Cargo's root executable .d file is one actual rule. Its pinned
    # writer escapes ASCII spaces only. Preserve all other path bytes;
    # do not interpret comments, variables or general Make escaping.
    text = raw.decode("utf-8")
    if not text.endswith("\n"):
        raise RuntimeError("Cargo dependency receipt lacks its complete rule")
    line = text[:-1]
    if any(ch in line for ch in ("\n", "\r", "\t", "\0")):
        raise RuntimeError("unsupported path spelling in Cargo dependency receipt")
    lhs, sep, rhs = line.partition(": ")
    def lexical(word):
        path = Path(word)
        return Path(os.path.normpath(path if path.is_absolute() else directory / path))
    targets = cargo_dependency_words(lhs)
    if not sep or len(targets) != 1 or lexical(targets[0]) != lexical(executable):
        raise RuntimeError("Cargo dependency receipt lacks exact executable target")
    result = {lexical(word) for word in cargo_dependency_words(rhs)}
    if not result:
        raise RuntimeError("Cargo executable dependency rule has no prerequisites")
    return result


def physical_source_manifest(root):
    """One ordinary local module, regular files only, no VCS internals."""
    manifest = {}
    def walk_error(error):
        raise error
    for directory, subdirs, files in os.walk(root, topdown=True, followlinks=False,
                                             onerror=walk_error):
        subdirs[:] = sorted(name for name in subdirs if name != ".git")
        for name in subdirs:
            item = Path(directory) / name
            if item.is_symlink() or not stat.S_ISDIR(item.lstat().st_mode):
                raise RuntimeError("noncanonical directory in ordinary source snapshot")
        for name in sorted(files):
            if name == ".git":
                continue
            item = Path(directory) / name
            info = item.lstat()
            if not stat.S_ISREG(info.st_mode):
                raise RuntimeError("nonregular file in ordinary source snapshot")
            relative = item.relative_to(root).as_posix()
            manifest[relative] = {"sha256": sha(item), "bytes": info.st_size}
    return manifest


def snapshot_source(original, proof):
    if proof.is_relative_to(original):
        raise RuntimeError("evidence directory must be outside the selected source module")
    expected = physical_source_manifest(original)
    snapshot = proof / "source"
    snapshot.mkdir()
    for relative in sorted(expected):
        from_path = original / relative
        to_path = snapshot / relative
        to_path.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(from_path, to_path)
        # Retain ordinary executable mode where applicable while excluding
        # unrelated owner/group permissions from the copied source.
        to_path.chmod(0o755 if from_path.stat().st_mode & 0o111 else 0o644)
    if physical_source_manifest(snapshot) != expected or physical_source_manifest(original) != expected:
        raise RuntimeError("local source changed while taking the physical replay snapshot")
    (proof / "SOURCE-SNAPSHOT.json").write_text(json.dumps(expected, indent=2, sort_keys=True) + "\n")
    return snapshot, expected


def require_source_snapshot(source, expected):
    if physical_source_manifest(source) != expected:
        raise RuntimeError("physical module snapshot changed during replay")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--binary", type=Path, required=True)
    parser.add_argument("--source", type=Path, required=True)
    parser.add_argument("--package", default=".")
    parser.add_argument("--append-profile", choices=["go1.26.3-linux-amd64-v1-heap"])
    parser.add_argument("--evidence", type=Path, required=True)
    args = parser.parse_args()
    binary, source, proof = (args.binary.resolve(), args.source.resolve(),
                             args.evidence.resolve())
    if proof.is_relative_to(source):
        raise RuntimeError("evidence directory must be outside the selected source module")
    proof.mkdir(parents=True, exist_ok=False)
    source, expected_source = snapshot_source(source, proof)
    env = os.environ.copy()
    env.update(GOWORK="off", GOPROXY="off", GOSUMDB="off", GOTOOLCHAIN="local",
               GOENV="off", GOFLAGS="", GOOS="linux", GOARCH="amd64",
               GOAMD64="v1", CGO_ENABLED="0", RUSTUP_TOOLCHAIN="1.93.1")
    go = Path(shutil.which("go") or "").resolve()
    if not go.is_file():
        raise RuntimeError("missing pinned Go toolchain")
    version = successful("go-version", [go, "version"], source, env, proof).stdout
    if version.strip() != b"go version go1.26.3 linux/amd64":
        raise RuntimeError("unexpected Go toolchain")
    rust = Path(successful("rustc-path", ["rustup", "which", "rustc"],
                           source, env, proof).stdout.decode().strip()).resolve()
    cargo = Path(successful("cargo-path", ["rustup", "which", "cargo"],
                            source, env, proof).stdout.decode().strip()).resolve()
    # Direct pinned Rust executables and an allowlist of the ordinary
    # linker tools, as in the repository's existing Go-free proof drivers.
    # The hosted image may also have Go installed under /usr/bin.
    rust_tools, empty_path = proof / "rust-tools", proof / "empty-path"
    rust_tools.mkdir()
    empty_path.mkdir()
    selected_tools = {}
    for name in ("cargo", "rustc", "rustdoc", "cc", "gcc", "ar", "as", "ld"):
        candidate = rust.parent / name if name in ("cargo", "rustc", "rustdoc") else shutil.which(name)
        if not candidate:
            raise RuntimeError(f"missing Rust build tool: {name}")
        real = Path(candidate).resolve(strict=True)
        if not real.is_file() or not os.access(real, os.X_OK):
            raise RuntimeError(f"invalid Rust build tool: {name}")
        (rust_tools / name).symlink_to(real)
        selected_tools[name] = str(real)
    clean = env.copy()
    clean.update(PATH=str(rust_tools), RUSTC=str(rust),
                 CARGO_NET_OFFLINE="true")
    clean_run = clean | {"PATH": str(empty_path)}
    if shutil.which("go", path=clean["PATH"]) or shutil.which("go", path=clean_run["PATH"]):
        raise RuntimeError("Go must not be on the Rust build/run PATH")
    check = successful("rustc-version", [rust, "--version"], source, clean, proof)
    if not check.stdout.startswith(b"rustc 1.93.1 "):
        raise RuntimeError("unexpected Rust toolchain")
    successful("cargo-version", [cargo, "--version"], source, clean, proof)
    (proof / "tool-custody.json").write_text(json.dumps({
        "compiler_sha256": sha(binary), "go": str(go), "rustc": str(rust),
        "cargo": str(cargo), "rust_path": clean["PATH"], "rust_run_path": clean_run["PATH"],
        "rust_tools": selected_tools, "go_on_rust_path": False,
        "commit": os.environ.get("GITHUB_SHA", ""),
        "run": os.environ.get("GITHUB_RUN_ID", "")
    }, indent=2) + "\n")
    require_source_snapshot(source, expected_source)
    native = proof / "native"
    oracle = (["-gcflags=all=-d=variablemakethreshold=0"]
              if args.append_profile else [])
    successful("native-build", [go, "build", "-mod=readonly", *oracle,
                                "-trimpath", "-buildvcs=false", "-o", native,
                                args.package], source, env, proof)
    original = run("native-run", [native], source, env, proof)
    if original.returncode != 0:
        raise RuntimeError("ordinary reference command did not succeed")
    require_source_snapshot(source, expected_source)
    generated = proof / "generated"
    successful("translate", [binary, "translate", "--backend", "typed-ir",
                             "--source", source, "--package", args.package,
                             "--tests", "omit", "--postprocess", "none",
                             "--out", generated,
                             *(["--append-profile", args.append_profile] if args.append_profile else [])], source, env, proof)
    if args.append_profile:
        heap = json.loads((generated / "go2rust-append-profile.json").read_text())
        if heap["profile"] != args.append_profile or heap["oracle_go_flag"] != oracle[0]:
            raise RuntimeError("heap profile and actual native oracle disagree")
    require_source_snapshot(source, expected_source)
    receipt = json.loads((generated / "go2rust-typed-ir.json").read_text())
    manifest = json.loads((generated / "go2rust-manifest.json").read_text())
    if (receipt["backend"] != "typed-ir" or receipt["legacy_fallback"] is not False
            or any(type(receipt[k]) is not int or receipt[k] < 1 for k in ("packages", "files", "functions", "blocks"))
            or type(receipt["operations"]) is not int or receipt["operations"] < 0
            or receipt["files"] != len(manifest["files"])):
        raise RuntimeError("invalid or empty common IR receipt")
    rust_paths = set()
    go_paths = set()
    for item in manifest["files"]:
        go_path, rust_path = item["go"], item["rust"]
        if go_path in go_paths or rust_path in rust_paths:
            raise RuntimeError("source counterparts must be one-to-one")
        go_paths.add(go_path)
        rust_paths.add(rust_path)
        counterpart = (generated / rust_path).resolve()
        if not counterpart.is_relative_to(generated) or not counterpart.is_file():
            raise RuntimeError("missing physical Rust source counterpart")
        # Local modules have an exact parser-byte source hash. External
        # module-cache origins are reported separately by the translator.
        physical = (source / go_path).resolve()
        if physical.is_relative_to(source) and physical.is_file():
            if sha(physical) != item["sha256"]:
                raise RuntimeError("Go source snapshot hash mismatch")
        else:
            raise RuntimeError("this local-module replay cannot independently locate all source counterparts")
    target = proof / "target"
    binaries = {"native": sha(native)}
    for mode in ("debug", "release"):
        build = [cargo, "build", "--locked", "--offline", "--target-dir", target]
        if mode == "release":
            build.append("--release")
        successful(mode + "-build", build, generated, clean, proof)
        exe = target / mode / "go2rust-output"
        binaries[mode] = sha(exe)
        dependency = target / mode / "go2rust-output.d"
        if not dependency.is_file():
            raise RuntimeError(f"missing {mode} rustc source dependency receipt")
        dep = dependency.read_bytes()
        (proof / (mode + "-sources.d")).write_bytes(dep)
        linked = bound_dependency_sources(dep, dependency, exe, generated)
        for relative in rust_paths:
            counterpart = Path(os.path.normpath(generated / relative))
            if counterpart not in linked:
                raise RuntimeError(f"{mode}: source counterpart not linked: {relative}")
        require_source_snapshot(source, expected_source)
        result = run(mode + "-run", [exe], source, clean_run, proof)
        require_source_snapshot(source, expected_source)
        if (result.returncode, result.stdout, result.stderr) != (
                original.returncode, original.stdout, original.stderr):
            raise RuntimeError(f"{mode}: native and Rust process results differ")
    # Keep raw process/compiler outputs and all generated source, not the
    # large ephemeral Cargo target directories.
    shutil.rmtree(target)
    native.unlink()
    (proof / "RESULT.json").write_text(json.dumps({
        "status": "PASS", "scope": "ordinary-command-differential",
        "native": original.returncode, "debug": 0, "release": 0,
        "stdout_sha256": hashlib.sha256(original.stdout).hexdigest(),
        "stderr_sha256": hashlib.sha256(original.stderr).hexdigest(),
        "file_counterparts": len(rust_paths), "binaries_sha256": binaries,
        "append_profile": args.append_profile, "oracle_go_flags": oracle
    }, indent=2) + "\n")


if __name__ == "__main__":
    main()
