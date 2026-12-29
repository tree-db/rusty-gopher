#!/usr/bin/env python3
"""Qualify the pinned staged Go library suites against the public CLI."""
import argparse
from collections import Counter
from contextlib import contextmanager
import hashlib
import json
import os
from pathlib import Path
import platform
from runpy import run_path
import re
import selectors
import shutil
import signal
import stat
import subprocess
import tempfile
import time
import tomllib

ROOT = Path(__file__).resolve().parents[2]
BASELINE = Path(__file__).with_name("library_parity_baseline.json")
PROFILE = {**run_path(str(Path(__file__).with_name("check.py")))["PROFILE"],
           "GO111MODULE": "on", "GONOPROXY": "none", "GOVCS": "*:off", "GOFIPS140": "off"}
TYPED = run_path(str(ROOT / "scripts/verify/verify-typed-ir.py"))
LIBRARIES = {"go-varint": 7, "go-wordwrap": 1, "go-circbuf": 8, "strictjson": 1}
CONTROL = "test_variants"
PROFILES = {"debug": [], "release": ["--release"]}
# Cargo permits manifest overrides that keep the same output paths.
ARTIFACT_PROFILES = {
    "debug": dict(test=True, opt_level="0", debuginfo=2, debug_assertions=True, overflow_checks=True),
    "release": dict(test=True, opt_level="3", debuginfo=0, debug_assertions=False, overflow_checks=False),
}
TIMEOUT = 180
STREAM_BYTES = 8 * 1024 * 1024
REAP_GRACE = 0.5
# The readers include shared native and Cargo verifiers. Malformed
# collections there can fail field, attribute or positional lookups.
EVIDENCE_ERRORS = (OSError, ValueError, LookupError, AttributeError, TypeError, RuntimeError, OverflowError)


class Failure(RuntimeError):
    def __init__(self, kind, message):
        super().__init__(message)
        self.kind = kind


def require(condition, kind, message):
    if not condition:
        raise Failure(kind, message)


def read_object(pairs):
    result = {}
    for key, value in pairs:
        require(key not in result, "invalid-evidence", f"duplicate JSON field {key}")
        result[key] = value
    return result


def decode(raw):
    data = json.loads(raw, object_pairs_hook=read_object)
    require(isinstance(data, dict), "invalid-evidence", "expected a JSON object")
    return data


def sha(path):
    with path.open("rb") as stream:
        return hashlib.file_digest(stream, "sha256").hexdigest()


@contextmanager
def retained_file(path, kind):
    """Read the same regular file observed on disk, including after a child exits."""
    def identity(entry):
        return (entry.st_dev, entry.st_ino, entry.st_mode, entry.st_size,
                entry.st_mtime_ns, entry.st_ctime_ns)

    try:
        before = path.lstat()
        require(stat.S_ISREG(before.st_mode) and path.resolve(strict=True) == path,
                kind, f"expected physical evidence file: {path}")
        fd = os.open(path, os.O_RDONLY | os.O_NONBLOCK | os.O_NOFOLLOW)
        with os.fdopen(fd, "rb") as stream:
            expected = identity(before)
            require(identity(os.fstat(fd)) == expected, kind, f"changed while opening: {path}")
            yield stream
            require(identity(os.fstat(fd)) == expected == identity(path.lstat()) and
                    path.resolve(strict=True) == path, kind, f"changed while reading: {path}")
    except Failure:
        raise
    except (OSError, RuntimeError) as exc:
        raise Failure(kind, f"cannot read evidence {path}: {exc}") from exc


def executable_sha(path):
    with retained_file(path, "invalid-test-executable") as stream:
        require(os.access(path, os.X_OK), "invalid-test-executable", "test artifact is not executable")
        return hashlib.file_digest(stream, "sha256").hexdigest()


def typed_receipt_bytes(path, kind):
    limit = 16 * 1024 * 1024  # Same bound as the pinned typed verifier.
    with retained_file(path, kind) as stream:
        raw = stream.read(limit + 1)
    require(len(raw) <= limit, kind, "original Test receipt exceeds fixed proof bound")
    return raw


def tool_identity(path):
    path = Path(path)
    resolved = path.resolve(strict=True)
    stat = resolved.stat()
    require(resolved.is_file() and os.access(resolved, os.X_OK),
            "tool-mutated", f"executable unavailable: {path}")
    return {"path": str(path), "resolved": str(resolved), "sha256": sha(resolved),
            "device": stat.st_dev, "inode": stat.st_ino, "mode": stat.st_mode,
            "ctime_ns": stat.st_ctime_ns}


def verify_tools(tools):
    if "cargo" in tools:
        verify_rust_path(str(Path(tools["cargo"]["path"]).parent))
    for name, saved in tools.items():
        try:
            observed = tool_identity(saved["path"])
        except (OSError, RuntimeError, ValueError) as exc:
            raise Failure("tool-mutated", f"{name} identity unavailable: {exc}") from exc
        require(observed == saved, "tool-mutated",
                f"{name} executable changed during qualification")


def verify_rust_path(path):
    require(not shutil.which("go", path=path), "invalid-environment", "Go visible in Rust PATH")


class RunTools:
    """Keep the first failed check even when a product records and handles it."""

    def __init__(self, identities):
        self.identities = identities
        self.error = None

    def verify(self, env=None):
        if self.error is not None:
            raise Failure(self.error["kind"], self.error["reason"])
        try:
            if env is not None:
                verify_rust_path(env["PATH"])
            verify_tools(self.identities)
        except Failure as exc:
            self.error = failure(exc)
            raise

    @contextmanager
    def rust_process(self, env):
        self.verify(env)
        try:
            yield
        finally:
            self.verify(env)


def bind_go_path(env, go):
    # No second SDK may silently take over if the selected go disappears.
    env["PATH"] = str(Path(go).parent)
    require(shutil.which("go", path=env["PATH"]) == go,
            "wrong-toolchain", "nested Go invocation would use another SDK")


def source_inventory(source):
    require(source.resolve(strict=True) == source and source.is_dir(),
            "invalid-source-inventory", f"expected a physical directory at {source}")
    files = TYPED["physical_source_manifest"](source)
    # Include provenance and module files alongside the Go sources.
    return files, hashlib.sha256(json.dumps(files, sort_keys=True).encode()).hexdigest()


def generated_inventory(crate):
    # Generated files are copied verbatim. Never apply the upstream Go
    # checkout's VCS exclusion to inputs consumed by Cargo or rustc.
    require(crate.resolve(strict=True) == crate and crate.is_dir(),
            "invalid-output", f"expected a physical crate at {crate}")
    files = {}
    pending = [crate]
    while pending:
        for path in sorted(pending.pop().iterdir()):
            entry = path.lstat()
            name = path.relative_to(crate).as_posix()
            require(path.name != ".git", "invalid-output", f"unexpected generated VCS entry: {name}")
            if stat.S_ISDIR(entry.st_mode):
                files[name + "/"] = {"directory": True}
                pending.append(path)
            else:
                require(stat.S_ISREG(entry.st_mode) and entry.st_nlink == 1,
                        "invalid-output", f"nonphysical or shared crate input: {name}")
                files[name] = {"sha256": sha(path), "bytes": entry.st_size}
    return files, hashlib.sha256(json.dumps(files, sort_keys=True).encode()).hexdigest()


def verify_tree(path, expected, kind, inventory=source_inventory):
    try:
        files, _ = inventory(path)
    except (OSError, RuntimeError, ValueError) as exc:
        raise Failure(kind, f"cannot recheck {path}: {exc}") from exc
    require(files == expected, kind, f"qualification inputs changed at {path}")


def check_generated(directory, result):
    for name in result["input_copies"]:
        verify_tree(directory / name, result["generated_files"], "generated-mutated", generated_inventory)
    if result.get("backend") == "typed-ir":
        for mode, stage in result["profiles"].items():
            if stage["full_suite"]:
                raw = typed_receipt_bytes(directory / f"{mode}-original-tests.json", "stale-receipt")
                require(hashlib.sha256(raw).hexdigest() == stage.get("receipt_sha256"),
                        "stale-receipt", f"typed execution receipt changed for {mode}")


def capture(child, outputs, deadline):
    # Drain both pipes fairly. A writer can fill either one, close both
    # before exiting or leave a descriptor with an escaped descendant.
    with selectors.DefaultSelector() as ready:
        for pipe, name in ((child.stdout, "stdout"), (child.stderr, "stderr")):
            ready.register(pipe, selectors.EVENT_READ, name)
        while ready.get_map():
            left = deadline - time.monotonic()
            if left <= 0:
                raise subprocess.TimeoutExpired(child.args, TIMEOUT)
            for key, _ in ready.select(left):
                data, log = outputs[key.data]
                available = STREAM_BYTES - len(data)
                chunk = os.read(key.fd, min(65536, available + 1))
                if not chunk:
                    ready.unregister(key.fd)
                    continue
                chunk_to_save = chunk[:available]
                data.extend(chunk_to_save)
                log.write(chunk_to_save)
                log.flush()
                if len(chunk) > available:
                    return key.data
    child.wait(timeout=max(0, deadline - time.monotonic()))
    return None


def run(argv, cwd, env, logs, label, steps):
    argv = [str(x) for x in argv]
    started = time.monotonic()
    timed_out = completed = False
    overflow = status = None
    stdout, stderr = bytearray(), bytearray()
    try:
        with (logs / f"{label}.stdout").open("wb") as out, (logs / f"{label}.stderr").open("wb") as err:
            try:
                child = subprocess.Popen(argv, cwd=cwd, env=env, stdin=subprocess.DEVNULL,
                                         stdout=subprocess.PIPE, stderr=subprocess.PIPE,
                                         start_new_session=True)
            except OSError as exc:
                stderr.extend(str(exc).encode()[:STREAM_BYTES])
                err.write(stderr)
            else:
                # Popen.__exit__ waits without a deadline. Kill the group even
                # if its leader exited while a descendant still holds the pipes.
                capture_failed = False
                try:
                    overflow = capture(child, {"stdout": (stdout, out), "stderr": (stderr, err)},
                                       started + TIMEOUT)
                    # Buffered output can cross the cap after the process
                    # finished. Sample before cleanup can supply a kill status.
                    completed = overflow is None or child.poll() is not None
                except subprocess.TimeoutExpired:
                    timed_out = True
                    completed = child.poll() is not None
                except OSError:
                    status = child.poll()
                    completed = status is not None
                    capture_failed = True
                    raise
                finally:
                    if capture_failed or timed_out or not completed or overflow:
                        try:
                            os.killpg(child.pid, signal.SIGKILL)
                        except ProcessLookupError:
                            pass
                        except PermissionError:
                            # Darwin can report EPERM for a group containing
                            # only the already exited, unreaped leader.
                            if child.poll() is None:
                                child.kill()
                    try:
                        with child.stdout, child.stderr:
                            pass
                    finally:
                        try:
                            status = child.wait(timeout=REAP_GRACE)
                        except subprocess.TimeoutExpired:
                            timed_out = True
    finally:
        step = {"argv": argv, "cwd": str(cwd), "exit": status, "timed_out": timed_out, "completed": completed,
                "seconds": round(time.monotonic() - started, 3)}
        steps[label] = step
    if overflow:
        step["output_limit"] = overflow
        raise Failure("output-limit", f"{label} {overflow} exceeded {STREAM_BYTES} bytes")
    return step, bytes(stdout), bytes(stderr)


def run_profile(stage, command, crate, env, directory, label, steps):
    try:
        return run(command, crate, env, directory, label, steps)
    finally:
        # Keep observed execution even when capture or a later input
        # checkpoint fails. Only successful comparisons earn suite credit.
        stage["executed"] = steps.get(label, {}).get("completed", False)


def require_success(step):
    require(not step["timed_out"], "timeout", "process exceeded the runner deadline")
    require(step["exit"] == 0, "child-failed", f"process exit was {step['exit']}")


def successful(argv, cwd, env, logs, label, steps):
    step, stdout, _ = run(argv, cwd, env, logs, label, steps)
    require_success(step)
    return stdout


def translation_refusal(step, stderr, crate, source, backend):
    if step["exit"] == 0 and not step["timed_out"]:
        return None
    require(not crate.exists() and not crate.is_symlink(), "partial-output",
            "failed translation left its output path behind")
    if backend == "typed-ir" and not step["timed_out"] and step["exit"] == 2:
        words = stderr.strip().splitlines()
        try:
            diag = decode(words[0]) if len(words) == 1 else {}
        except (ValueError, Failure):
            diag = {}
        if isinstance(diag, dict) and diag.get("code") == "typed-ir-unsupported":
            reason, path = diag.get("detail"), diag.get("path")
            require(isinstance(reason, str) and reason and isinstance(path, str),
                    "invalid-evidence", "compiler refusal lacks its reason or path field")
            if path:
                resolved = (source / path).resolve()
                require(resolved.is_relative_to(source), "invalid-evidence",
                        "compiler refusal path is outside the original source")
                path = resolved.relative_to(source).as_posix()
            return {"stage": "translate", "code": diag["code"], "source_path": path or None,
                    "reason": reason.replace(str(source) + "/", "")}
    require_success(step)


def collect_legacy(stdout, expected):
    names = {}
    pattern = rb"^test (\S+) \.\.\. (ok|FAILED|ignored(?:, [^\n]*)?)$"
    for raw_name, outcome in re.findall(pattern, stdout, re.M):
        name = raw_name.decode()
        require(name not in names, "duplicate-root", f"duplicate named libtest root {name}")
        names[name] = outcome
    summaries = re.findall(
        rb"^test result: (?:ok|FAILED)\. (\d+) passed; (\d+) failed; (\d+) ignored; "
        rb"(\d+) measured; (\d+) filtered out;", stdout, re.M)
    require(len(summaries) == 1 and tuple(map(int, summaries[0])) ==
            (sum(s == b"ok" for s in names.values()), sum(s == b"FAILED" for s in names.values()),
             sum(s.startswith(b"ignored") for s in names.values()), 0, 0),
            "incomplete-libtest", "libtest summary differs from named executions")
    require(bool(names), "zero-tests", "successful libtest ran zero roots")
    require(names.keys() == expected.keys(), "root-mismatch",
            f"libtest missing {sorted(expected.keys() - names.keys())}, "
            f"extra {sorted(names.keys() - expected.keys())}")
    require(all(outcome == b"ok" for outcome in names.values()), "test-not-passed",
            "a generated libtest root failed or was ignored")
    return {expected[name]: "pass" for name in names}


def package_owner(identity, native_package):
    return identity.removesuffix(f" [{native_package}.test]")


def read_manifest(crate, files, metadata, backend):
    data = decode((crate / "go2rust-manifest.json").read_bytes())
    declared = data.get("backend", "legacy")
    typed_receipt = crate / "go2rust-typed-ir.json"
    require(data["schema"] == "go2rust-manifest/v1" and declared == backend
            and typed_receipt.is_file() == (backend == "typed-ir"),
            "wrong-backend", f"wanted {backend}, generated manifest declares {declared}")
    require(isinstance(data.get("files"), list), "invalid-evidence", "expected a manifest file list")
    mapped = {}
    rust_paths = set()
    prefix = "src/go/" if backend == "typed-ir" else "src/ported/"
    for row in data["files"]:
        require(isinstance(row, dict) and
                all(isinstance(row.get(k), str) and row[k] for k in
                    ("go", "rust", "sha256", "role", "package")),
                "invalid-evidence", "invalid source counterpart fields")
        go_file, rust_file = row["go"], crate / row["rust"]
        production = metadata.get("production_packages")
        owner = (production.get(go_file) if production is not None else metadata["package"])
        require(row["role"] == "test" or
                (row["role"] == "production" and package_owner(row["package"], metadata["package"]) == owner),
                "invalid-source-map", f"invalid role or package for {go_file}")
        require(go_file not in mapped and rust_file not in rust_paths and go_file in files and
                go_file.endswith(".go") and row["rust"] == prefix + go_file[:-3] + ".rs" and
                row["sha256"] == files[go_file]["sha256"] and
                rust_file.resolve() == rust_file and rust_file.is_relative_to(crate) and
                rust_file.is_file(), "invalid-source-map", f"invalid source counterpart {row}")
        mapped[go_file] = row
        rust_paths.add(rust_file)
    require(mapped.keys() == {name for name in files if name.endswith(".go")},
            "invalid-source-map", "generated files differ from original Go file roster")
    actual_test_files = {name: package_owner(row["package"], metadata["package"])
                         for name, row in mapped.items() if row["role"] == "test"}
    require(actual_test_files == {name: file["package"] for name, file in metadata["files"].items()},
            "invalid-source-map", "generated test ownership differs from native same/external variants")
    return mapped


def key(root):
    return root["package"], root["go"], root["name"]


def record(outcomes):
    return [{"package": package, "source": source, "declaration": declaration, "status": status}
            for (package, source, declaration), status in sorted(outcomes.items())]


def collect_native(stdout, source, entry, metadata):
    by_name = {}
    for go_file, names in entry["roots"].items():
        owner = metadata["files"][go_file]["package"]
        code = (source / go_file).read_bytes()
        for name in names:
            require(name not in by_name and
                    re.search(rb"(?m)^func[ \t]+" + re.escape(name.encode()) + rb"[ \t]*\(", code),
                    "invalid-source-inventory", f"missing or ambiguous test declaration {go_file}/{name}")
            by_name[name] = owner, go_file, name
    events = TYPED["native_test_events"](stdout, metadata["package"])
    require(Counter(events["roots"]) == Counter(by_name.keys()), "root-mismatch",
            f"native roots {events['roots']} differ from the pinned census {list(by_name)}")
    require(all(status == "pass" for _, status in events["completions"]),
            "test-not-passed", "an original Go root or child failed or skipped")
    return events, {by_name[name]: "pass" for name in events["roots"]}


def legacy_roots(crate, mapped, native, package):
    expected = {}
    for owner, go_file, name in native:
        row = mapped[go_file]
        group = "p_" + hashlib.sha256(row["package"].encode()).hexdigest()[:16]
        module = "f_" + hashlib.sha256(go_file.encode()).hexdigest()[:16]
        symbol = f"g_{name}"
        group_file = crate / "src/groups" / group / "mod.rs"
        counterpart = crate / row["rust"]
        marker = f'#[path="{os.path.relpath(counterpart, group_file.parent)}"] mod {module};'
        require(owner == package_owner(row["package"], package) and
                marker in group_file.read_text() and
                re.search(r"(?m)^#\[test\]\nfn " + re.escape(symbol) + r"\(\)", counterpart.read_text()),
                "invalid-source-map", f"libtest wrapper is not mapped to {owner}/{go_file}/{name}")
        expected[f"{group}::{module}::{symbol}"] = owner, go_file, name
    require(len(expected) == len(native), "duplicate-root", "libtest wrappers are ambiguous")
    return expected


def typed_roots(crate, mapped, events, native, metadata):
    decl = decode((crate / "go2rust-original-test-roots.json").read_bytes())
    summary = decode((crate / "go2rust-typed-ir.json").read_bytes())
    require(decl["schema"] == "go2rust-original-test-roots/v1" and
            summary["schema"] == "go2rust-typed-ir/v1" and summary["backend"] == "typed-ir" and
            summary["legacy_fallback"] is False and type(summary["files"]) is int and
            summary["files"] == len(mapped) and type(summary["original_test_roots"]) is int,
            "wrong-backend", "invalid typed IR declaration receipt or fallback")
    roots = TYPED["exact_test_roots"](json.dumps(decl).encode(), list(mapped.values()),
                                     summary["original_test_roots"], events, metadata)
    require(Counter(map(key, roots)) == Counter(native.keys()), "root-mismatch",
            "typed declared roots do not bind the same source, package and declarations as Go")
    return roots


def collect_typed(receipt, declared, native_events, stage):
    raw = typed_receipt_bytes(receipt, "missing-receipt")
    try:
        # The pinned verifier accepts a physical path. Parse a private
        # snapshot of exactly the bytes used for the retained digest.
        with tempfile.TemporaryDirectory(dir=receipt.parent.resolve(strict=True)) as tmp:
            snapshot = Path(tmp) / "receipt.json"
            snapshot.write_bytes(raw)
            observed = TYPED["rust_test_events"](snapshot, declared)
    except (ValueError, RuntimeError) as exc:
        raise Failure("invalid-receipt", str(exc)) from exc
    require(all(status == "pass" for _, status in observed["completions"]),
            "test-not-passed", "a generated typed root or child failed or skipped")
    require(observed == native_events, "root-mismatch",
            "typed run or terminal root/child events differ from native Go")
    stage["receipt_sha256"] = hashlib.sha256(raw).hexdigest()
    return {key(root): "pass" for root in declared}


def test_executable(raw, crate, target, mode, package_id, harness):
    candidates, finished = [], []
    entry = harness if harness is not None else crate / "src/lib.rs"
    for line in raw.splitlines():
        event = decode(line)
        if event["reason"] == "build-finished":
            finished.append(event["success"])
        elif event["reason"] == "compiler-artifact" and event.get("executable"):
            spec = event["target"]
            profile = event.get("profile")
            require(mode in ARTIFACT_PROFILES and isinstance(profile, dict) and
                    all(type(profile.get(k)) is type(v) and profile[k] == v
                        for k, v in ARTIFACT_PROFILES[mode].items()),
                    "invalid-test-executable", f"Cargo artifact differs from ordinary {mode} settings")
            require(isinstance(spec, dict) and
                    spec.get("kind") == (["lib"] if harness is None else ["test"]) and
                    (harness is None or spec.get("name") == "original_go") and
                    spec.get("src_path") == str(entry) and
                    event.get("manifest_path") == str(crate / "Cargo.toml") and
                    event.get("package_id") == package_id and
                    isinstance(event["executable"], str), "invalid-test-executable",
                    "Cargo artifact is not the generated library test")
            candidates.append(Path(event["executable"]))
    require(len(finished) == 1 and finished[0] is True and len(candidates) == 1, "invalid-test-executable",
            "Cargo did not finish one generated test executable")
    path = candidates[0]
    require(path.parent == target / mode / "deps" and path.resolve() == path and
            path.is_file() and os.access(path, os.X_OK),
            "invalid-test-executable", "invalid profile-specific libtest executable")
    return path


def verify_test_links(crate, mapped, linked, harness):
    required = {crate / row["rust"] for row in mapped.values()}
    if harness is not None:
        required.update({harness, crate / "src/go_testing.rs", crate / "src/go_test_report.rs",
                         crate / "src/go_exit.rs"})
    else:
        required.add(crate / "src/lib.rs")
    missing = sorted(str(p.relative_to(crate)) for p in required - linked)
    require(not missing, "invalid-source-map", f"test executable missing required sources: {missing}")


def record_dependencies(executable, crate, mapped, harness, evidence):
    dep = executable.with_suffix(".d")
    require(dep.parent.resolve(strict=True) == dep.parent and stat.S_ISREG(dep.lstat().st_mode),
            "invalid-depfile", "expected a physical rustc dependency file")
    # Check the opened descriptor as well. A replaced FIFO must not block
    # evidence collection outside the Cargo deadline.
    fd = os.open(dep, os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK)
    with os.fdopen(fd, "rb") as stream:
        info = os.fstat(fd)
        require(stat.S_ISREG(info.st_mode) and os.path.samestat(info, dep.lstat()),
                "invalid-depfile", "rustc dependency file changed before reading")
        raw = stream.read()
    linked = TYPED["direct_rustc_test_sources"](raw, dep, executable, crate)
    verify_test_links(crate, mapped, linked, harness)
    evidence.write_bytes(raw)


def check_default_profiles(manifest, backend="legacy"):
    # Cargo's artifact profile omits settings such as strip. Neither emitter
    # needs custom profiles for this comparison of ordinary Cargo defaults.
    with manifest.open("rb") as stream:
        config = tomllib.load(stream)
    require("profile" not in config, "invalid-test-executable",
            "generated manifest overrides ordinary Cargo profiles")
    if backend == "legacy":
        # Cargo can mark a custom main as a test artifact too. Only the
        # standard libtest harness is evidence for the named wrappers.
        lib = config.get("lib", {})
        require(isinstance(lib, dict) and lib.get("harness", True) is True and lib.get("test", True) is True,
                "invalid-test-executable", "expected the standard library test harness")
    else:
        require(TYPED["original_test_harness"](manifest.parent) == manifest.parent / "src/go_test_main.rs",
                "invalid-test-executable", "expected the sequential original Go test harness")


def check_cargo_config(crate, env):
    home = Path(env["CARGO_HOME"])
    for base in [home, *(parent / ".cargo" for parent in (crate, *crate.parents))]:
        for name in ("config", "config.toml"):
            path = base / name
            require(not path.exists() and not path.is_symlink(),
                    "cargo-config", f"unexpected Cargo configuration at {path}")


def check_workspace(crate, metadata, entry, *, resolved=False):
    packages = metadata.get("packages")
    require(metadata.get("workspace_root") == str(crate) and isinstance(packages, list) and
            len(packages) == 1 and isinstance(packages[0], dict) and
            isinstance(packages[0].get("id"), str) and packages[0]["id"] and
            metadata.get("workspace_members") == [packages[0]["id"]] and
            packages[0].get("manifest_path") == str(crate / "Cargo.toml"),
            "cargo-workspace", "expected the generated crate to own its single-member workspace")
    # All pinned test crates have one target and no dependencies. Inspect
    # declarations too, including optional and inactive target-specific ones.
    package = packages[0]
    package_id = package["id"]
    targets = package.get("targets")
    target_kind = "lib" if entry.name == "lib.rs" else "test"
    require(package.get("dependencies") == [] and "source" in package and package["source"] is None and
            isinstance(targets, list) and len(targets) == 1 and isinstance(targets[0], dict) and
            targets[0].get("kind") == [target_kind] and targets[0].get("src_path") == str(entry) and
            entry.is_relative_to(crate) and entry.is_file() and entry.resolve(strict=True) == entry,
            "cargo-workspace", "expected one physical generated target and no Cargo dependencies")
    if resolved:
        graph = metadata.get("resolve")
        nodes = graph.get("nodes") if isinstance(graph, dict) else None
        require(isinstance(nodes, list) and len(nodes) == 1 and isinstance(nodes[0], dict) and
                graph.get("root") == nodes[0].get("id") == package_id and
                nodes[0].get("dependencies") == [] and nodes[0].get("deps") == [],
                "cargo-workspace", "unexpected or incomplete resolved Cargo graph")
    return package_id


def revoke_product(result):
    # Keep observed build, execution and root facts for diagnosis.
    result.update(status="failed", baseline_match=False)
    for stage in result.get("profiles", {}).values():
        if stage["full_suite"]:
            stage.update(status="failed", full_suite=False)


def collect_product(result, *args):
    try:
        qualify_product(*args, result)
    except EVIDENCE_ERRORS as exc:
        if isinstance(exc, Failure) and exc.kind == "source-mutated":
            raise  # The staged Go inputs are shared by the whole row.
        revoke_product(result)
        result["error"] = failure(exc)


def qualify_product(cli, source, files, native, metadata, events, env, rust_env, tools, directory, rows, result):
    backend, histories = result["backend"], result["steps"]
    expectation = result["expect_refusal"]
    directory.mkdir()
    crate, target = directory / "crate", directory / "target"
    verify_tree(source, files, "source-mutated")
    variant = ["--backend", "typed-ir", "--tests", "unit"] if backend == "typed-ir" else ["--tests", "include"]
    result["stage"] = "translate"
    with checkpoint(directory.parent, rows, result):
        step, _, stderr = run([cli, "translate", "--source", source, "--package", metadata.get("pattern", "."),
                               "--postprocess", "none", *variant, "--out", crate],
                              source, env, directory, "translate", histories)
    if refusal := translation_refusal(step, stderr, crate, source, backend):
        result.update(status="refused", refusal=refusal, baseline_match=refusal == expectation)
        return
    result["stage"] = "emission"
    result["generated_files"], result["generated_sha256"] = generated_inventory(crate)
    result["input_copies"] = ["crate"]
    mapped = read_manifest(crate, metadata.get("selected_files", files), metadata, backend)
    require((crate / "Cargo.lock").is_file() and not (crate / "Cargo.lock").is_symlink(),
            "invalid-output", "translation did not emit its physical Cargo lockfile")
    manifest = crate / "Cargo.toml"
    require(manifest.is_file() and not manifest.is_symlink(),
            "invalid-output", "missing physical generated manifest")
    result["emitted"] = True
    check_default_profiles(manifest, backend)

    if backend == "typed-ir":
        declarations = typed_roots(crate, mapped, events, native, metadata)
        cargo_target = ["--test", "original_go"]
    else:
        declarations = legacy_roots(crate, mapped, native, metadata["package"])
        cargo_target = ["--lib"]

    result["stage"] = "profiles"
    for mode, flags in PROFILES.items():
        check_generated(directory, result)
        crate = directory / f"{mode}-crate"
        shutil.copytree(directory / "crate", crate, symlinks=True)
        result["input_copies"].append(crate.name)
        check_generated(directory, result)
        manifest = crate / "Cargo.toml"
        stage = result["profiles"][mode]
        stage["stage"] = "build"
        try:
            pinned = ["--manifest-path", manifest, "--locked", "--offline"]
            harness = TYPED["original_test_harness"](crate) if backend == "typed-ir" else None
            entry = harness or crate / "src/lib.rs"
            package_id = None
            for label, extra in (("metadata", ["--no-deps"]), ("resolution", [])):
                check_cargo_config(crate, rust_env)
                with checkpoint(directory.parent, rows, result), tools.rust_process(rust_env):
                    workspace = successful([rust_env["CARGO"], "metadata", *pinned, "--format-version", "1", *extra],
                                           crate, rust_env, directory, f"{mode}-{label}", histories)
                observed = check_workspace(crate, decode(workspace), entry, resolved=not extra)
                require(package_id is None or package_id == observed,
                        "cargo-workspace", "resolved package does not match the declared crate")
                package_id = observed
            check_cargo_config(crate, rust_env)
            with checkpoint(directory.parent, rows, result), tools.rust_process(rust_env):
                raw = successful([rust_env["CARGO"], "test", "--no-run", *pinned, *flags,
                                  *cargo_target, "--message-format=json", "--target-dir", target],
                                 crate, rust_env, directory, f"{mode}-build", histories)
            tools.verify()
            check_cargo_config(crate, rust_env)
            check_generated(directory, result)
            executable = test_executable(raw, crate, target, mode, package_id, harness)
            record_dependencies(executable, crate, mapped, harness, directory / f"{mode}-sources.d")
            stage.update(built=True, executable_sha256=executable_sha(executable), stage="run")
            receipt = directory / f"{mode}-original-tests.json"
            require(not receipt.exists() and not receipt.is_symlink(), "stale-receipt",
                    "typed execution receipt path was already occupied")
            if backend == "typed-ir":
                command, child_env = [executable], {**rust_env, "GO2RUST_TEST_RECEIPT": str(receipt)}
            else:
                command, child_env = [executable, "--test-threads=1"], rust_env
            with checkpoint(directory.parent, rows, result), tools.rust_process(child_env):
                step, stdout, _ = run_profile(stage, command, crate, child_env, directory, f"{mode}-run", histories)
            require_success(step)
            require(executable_sha(executable) == stage["executable_sha256"],
                    "invalid-test-executable", "executed test binary changed during the run")
            if backend == "typed-ir":
                outcomes = collect_typed(receipt, declarations, events, stage)
            else:
                outcomes = collect_legacy(stdout, declarations)
            require(outcomes == native, "root-mismatch", "normalized Rust and Go outcomes differ")
            stage.update(full_suite=True, roots=record(outcomes), status="passed")
        except EVIDENCE_ERRORS as exc:
            stage.update(status="failed", error=failure(exc))
            if isinstance(exc, Failure) and exc.kind in ("source-mutated", "generated-mutated"):
                raise  # Both profiles share staged inputs.
        # A changed profile input invalidates both profiles, even on a failed run.
        check_generated(directory, result)
    result["status"] = "passed" if all(p["full_suite"] for p in result["profiles"].values()) else "failed"
    result["baseline_match"] = result["status"] == "passed" and expectation is None
    if target.is_dir():
        shutil.rmtree(target)


def failure(exc):
    return {"kind": exc.kind if isinstance(exc, Failure) else "invalid-evidence", "reason": str(exc)}


def load_baseline(raw=None):
    baseline = decode(BASELINE.read_bytes() if raw is None else raw)
    rows = baseline["rows"]
    require(baseline["schema"] == "rusty-gopher-library-parity-baseline/v1" and
            re.fullmatch(r"[0-9a-f]{40}", baseline["reviewed_compiler_source"]) and
            isinstance(rows, dict) and rows.keys() == LIBRARIES.keys() | {CONTROL},
            "invalid-baseline", "baseline is missing a required suite or positive control")
    for name, entry in rows.items():
        control = name == CONTROL
        path = f"testdata/typed_ir/{name}" if control else f"upstream/{name}"
        require(isinstance(entry, dict) and entry.get("path") == path and
                isinstance(entry.get("roots"), dict) and isinstance(entry.get("expect"), dict),
                "invalid-baseline", f"invalid entry for {name}")
        products, roots = entry["expect"], entry["roots"]
        require(all(isinstance(group, list) and group and
                    all(isinstance(test, str) and test for test in group) and len(group) == len(set(group))
                    for group in roots.values()) and
                sum(map(len, roots.values())) == (2 if control else LIBRARIES[name]) and
                products.keys() == ({"typed-ir"} if control else {"legacy", "typed-ir"}) and
                (products["typed-ir"] is None or isinstance(products["typed-ir"], dict)) and
                products.get("legacy") is None and (not control or products["typed-ir"] is None),
                "invalid-baseline", f"invalid expected source, product, or root roster for {name}")
    return baseline


def go_environment(tmp):
    # Keep tool and cache locations, not arbitrary build settings. Resolve PATH
    # entries here, before subprocesses change into different source directories.
    env = {**PROFILE, "TMPDIR": str(tmp), "GOTMPDIR": str(tmp), "LANG": "C"}
    env["XDG_CONFIG_HOME"] = str(tmp / "go-config")
    for name in ("HOME", "XDG_CACHE_HOME", "GOCACHE", "GOMODCACHE", "RUSTUP_HOME", "CARGO_HOME"):
        if value := os.environ.get(name):
            require(Path(value).is_absolute(), "invalid-environment", f"{name} must be absolute")
            env[name] = value
    for name in ("RUSTUP_TOOLCHAIN", "GOMAXPROCS"):
        if value := os.environ.get(name):
            env[name] = value
    env["PATH"] = os.pathsep.join(str(Path(p).absolute()) for p in os.get_exec_path() if p)
    return env


def select_go(env):
    path = shutil.which("go", path=env["PATH"])
    require(path, "wrong-toolchain", "go not found on the tool path")
    go = Path(path).resolve(strict=True)
    require(go.name == "go" and go.parent.name == "bin",
            "wrong-toolchain", "expected a Go SDK bin/go executable")
    env["PATH"] = str(go.parent) + os.pathsep + env["PATH"]
    return str(go)


def stage_compiler(original, out):
    # A parallel rebuild may replace the path passed to --compiler.
    cli = out / "compiler"
    with original.open("rb") as source, cli.open("xb") as dest:
        shutil.copyfileobj(source, dest)
    cli.chmod(0o500)
    return cli


def check_go_profile(effective, env, go):
    # Go reports an empty GOENV path for "off".
    require(effective["GOVERSION"] == "go1.26.3" and effective["GOROOT"] and
            Path(effective["GOROOT"]).resolve() == Path(go).parent.parent and
            not effective["GOCACHEPROG"] and not effective["GOENV"] and
            all(effective[k] == v for k, v in PROFILE.items()
                if (k.startswith("GO") or k == "CGO_ENABLED") and k != "GOENV"),
            "invalid-environment", "effective Go environment differs from the pinned profile")
    for key in ("GOCACHE", "GOMODCACHE"):
        require(Path(effective[key]).is_absolute() and env.get(key, effective[key]) == effective[key],
                "invalid-environment", f"unexpected effective {key}")
        env[key] = effective[key]


def native_tools(out, env, steps, go, identities):
    # Go reads telemetry mode from its config directory. Establish it in
    # this run's private directory before the first version or build probe.
    Path(env["XDG_CONFIG_HOME"]).mkdir(mode=0o700)
    successful([go, "telemetry", "off"], out, env, out, "go-telemetry", steps)
    version = successful([go, "version"], out, env, out, "go-version", steps).decode().strip()
    require(version == "go version go1.26.3 linux/amd64", "wrong-toolchain", f"version mismatch: {version}")
    rust = Path(successful(["rustc", "--print", "sysroot"], out, env, out,
                           "rust-sysroot", steps).decode().strip())
    tools, home = out / "rust-tools", out / "rust-home"
    tools.mkdir()
    home.mkdir()
    for name in ("cargo", "rustc", "rustdoc"):
        (tools / name).symlink_to(rust / "bin" / name)
    for name in ("cc", "gcc", "as", "ld", "ar"):
        if path := shutil.which(name, path=env["PATH"]):
            (tools / name).symlink_to(path)
    verify_rust_path(str(tools))
    rust_env = {"PATH": str(tools), "HOME": str(home), "CARGO_HOME": str(home),
                "TMPDIR": env["TMPDIR"], "RUSTC": str(tools / "rustc"),
                "CARGO": str(tools / "cargo"), "RUSTDOC": str(tools / "rustdoc"), "LANG": "C",
                **{name: value for name, value in PROFILE.items() if name.startswith("CARGO_")}}
    for name in ("cargo", "rustc"):
        identities[name] = tool_identity(rust_env[name.upper()])
        rust_env[name.upper()] = identities[name]["resolved"]
        with RunTools(identities).rust_process(rust_env):
            version = successful([rust_env[name.upper()], "--version"], out, rust_env, out,
                                 f"{name}-version", steps).decode().strip()
        require(version.startswith(f"{name} 1.93.1 "), "wrong-toolchain", f"version mismatch: {version}")
    verify_tools(identities)
    return rust_env


def fail_row(row, exc):
    row["error"] = failure(exc)
    row["native"]["status"] = "failed"
    for product in row["products"].values():
        revoke_product(product)


def recheck_inputs(out, rows):
    """A later consumer may have changed an earlier row's staging area."""
    for name, row in rows.items():
        if "error" in row:
            continue
        directory = out / name
        try:
            verify_tree(directory / "source", row["source"]["files"], "source-mutated")
        except Failure as exc:
            fail_row(row, exc)
            continue
        for backend, result in row["products"].items():
            if "input_copies" in result and "error" not in result:
                try:
                    check_generated(directory / backend, result)
                except Failure as exc:
                    revoke_product(result)
                    result["error"] = failure(exc)


@contextmanager
def checkpoint(directory, rows, product=None):
    """Record drift before a later process can restore an earlier input."""
    try:
        yield
    finally:
        recheck_inputs(directory.parent, rows)
        # Prior owners stay revoked. Stop this qualification only if its own
        # evidence was invalidated, preserving the child logs and exit facts.
        row = rows[directory.name]
        error = row.get("error") or (product and product.get("error"))
        if error:
            raise Failure(error["kind"], error["reason"])


def collect_row(row, *args):
    try:
        qualify_row(*args, row)
    except EVIDENCE_ERRORS as exc:
        fail_row(row, exc)


def qualify_row(cli, entry, env, rust_env, tools, directory, go, rows, row):
    directory.mkdir()
    source = directory / "source"
    original = ROOT / entry["path"]
    files, digest = source_inventory(original)
    row["source"] = {"path": entry["path"], "origin": entry["origin"], "sha256": digest, "files": files}
    require(digest == entry["source_sha256"], "source-pin-mismatch",
            f"dirty or different original source at {entry['path']}")
    shutil.copytree(original, source, ignore=shutil.ignore_patterns(".git"))
    require(source_inventory(source) == (files, digest), "source-pin-mismatch",
            "copied input differs from the pinned original")
    logs = directory / "go"
    logs.mkdir()
    commands = row["native"]["steps"]
    with checkpoint(directory, rows):
        listed = successful([go, "list", "-test", "-json", "-mod=readonly", "."],
                            source, env, logs, "list", commands)
    metadata = TYPED["native_test_package"](listed, source, source)
    require(metadata["package"] == entry["package"], "invalid-source-inventory",
            "native package does not match the original module pin")
    with checkpoint(directory, rows):
        raw = successful([go, "test", "-json", "-buildvcs=false", "-mod=readonly",
                          "-count=1", "-parallel=1", "-timeout=2m", "."],
                         source, env, logs, "test", commands)
    events, native = collect_native(raw, source, entry, metadata)
    row["native"].update(status="passed", roots=record(native), events=events)
    for backend, result in row["products"].items():
        collect_product(result, cli, source, files, native, metadata, events, env,
                        rust_env, tools, directory / backend, rows)
    verify_tree(source, files, "source-mutated")


def report_counts(rows):
    products = [p for row in rows for p in row["products"].values()]
    result = {}
    for backend in ("legacy", "typed-ir"):
        selected = [p for p in products if p["backend"] == backend]
        result[backend] = {
            "emitted": sum(p["emitted"] for p in selected),
            "refused": sum(p["status"] == "refused" for p in selected),
            "full_suite": sum(p["status"] == "passed" for p in selected),
            "full_suite_roots": sum(len(p["profiles"]["debug"]["roots"]) for p in selected
                                    if p["status"] == "passed"),
            "profiles": {mode: {k: sum(p["profiles"][mode][k] for p in selected)
                                for k in ("built", "executed", "full_suite")} for mode in PROFILES},
        }
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--compiler", type=Path, required=True)
    parser.add_argument("--out", type=Path, required=True, help="new directory for raw and normalized evidence")
    parser.add_argument("--compiler-ref", help="optional source SHA attested by the caller that built the CLI")
    args = parser.parse_args()
    cli = args.compiler.resolve()
    if not cli.is_file() or not os.access(cli, os.X_OK):
        parser.error("--compiler needs an existing executable")
    if args.compiler_ref and not re.fullmatch(r"[0-9a-f]{40}", args.compiler_ref):
        parser.error("--compiler-ref needs a full commit SHA")
    try:
        raw_baseline = BASELINE.read_bytes()
        baseline = load_baseline(raw_baseline)
    except EVIDENCE_ERRORS as exc:
        parser.error(f"invalid baseline: {exc}")
    out = args.out.absolute()
    if out.is_symlink() or any(out.resolve().is_relative_to(ROOT / entry["path"])
                               for entry in baseline["rows"].values()):
        parser.error("--out must be outside all staged input trees and may not be a symlink")
    out = out.resolve()
    try:
        out.mkdir(mode=0o700)
    except OSError as exc:
        parser.error(f"--out must be a new directory with an existing parent: {exc}")
    tmp = out / "tmp"
    tmp.mkdir()
    started = time.monotonic()
    rows = {}
    steps = {}
    report = {"schema": "rusty-gopher-library-parity/v1", "compiler": str(cli),
              "compiler_ref_supplied": args.compiler_ref,
              "baseline_sha256": hashlib.sha256(raw_baseline).hexdigest(),
              "reviewed_compiler_source": baseline["reviewed_compiler_source"],
              "steps": steps, "rows": rows, "scope": "default", "environment": PROFILE}
    tools = None
    try:
        env = go_environment(tmp)
        cli = stage_compiler(cli, out)
        go = select_go(env)
        pinned = {"compiler": tool_identity(cli), "go": tool_identity(go)}
        report.update(executed_compiler=str(cli), compiler_sha256=pinned["compiler"]["sha256"],
                      go_executable=go, go_sha256=pinned["go"]["sha256"], tool_identities=pinned)
        rust_env = native_tools(out, env, steps, go, pinned)
        tools = RunTools(pinned)
        # Direct probes and nested invocations by the translator use one SDK.
        bind_go_path(env, go)
        go_keys = [k for k in PROFILE if k.startswith("GO") or k == "CGO_ENABLED"]
        go_keys.extend(["GOROOT", "GOVERSION", "GOCACHE", "GOCACHEPROG", "GOMODCACHE"])
        effective = decode(successful([go, "env", "-json", *go_keys], out, env, out,
                                      "go-env", steps))
        report["go_environment"] = effective
        check_go_profile(effective, env, go)
        report["toolchains"] = {tool: (out / f"{tool}-version.stdout").read_text().strip()
                                for tool in ("go", "cargo", "rustc")}
        report["toolchains"]["python"] = platform.python_version()
        for name, entry in baseline["rows"].items():
            tools.verify()
            row = {"kind": "control" if name == CONTROL else "staged-library",
                   "native": {"status": "failed", "steps": {}, "roots": []}, "products": {}}
            rows[name] = row
            for backend, expectation in entry["expect"].items():
                row["products"][backend] = {
                    "backend": backend, "expect_refusal": expectation, "status": "unrun", "emitted": False,
                    "baseline_match": False, "steps": {},
                    "profiles": {mode: {"status": "unrun", "built": False, "executed": False,
                                        "full_suite": False, "roots": []} for mode in PROFILES},
                }
            collect_row(row, cli, entry, env, rust_env, tools, out / name, go, rows)
        recheck_inputs(out, rows)
        tools.verify()
    except EVIDENCE_ERRORS as exc:
        report["error"] = failure(exc)
    if tools is not None and tools.error is not None:
        report["error"] = tools.error
    if "error" in report:
        for row in rows.values():
            for product in row["products"].values():
                revoke_product(product)
    report["counts"] = report_counts(row for name, row in rows.items() if name in LIBRARIES)
    report["control_counts"] = report_counts(row for name, row in rows.items() if name == CONTROL)
    report["baseline_match"] = ("error" not in report and rows.keys() == baseline["rows"].keys() and
                                all("error" not in row and row["native"]["status"] == "passed" and
                                    all(item["baseline_match"] and item["status"] in ("passed", "refused")
                                        for item in row["products"].values())
                                    for row in rows.values()))
    report["seconds"] = round(time.monotonic() - started, 3)
    pending = out / "report.json.pending"
    pending.write_text(json.dumps(report, indent=2, sort_keys=True) + "\n")
    pending.rename(out / "report.json")
    for name, row in rows.items():
        for backend, item in row["products"].items():
            match = "matches baseline" if item["baseline_match"] else "differs from baseline"
            print(f"{name}/{backend}: {item['status']} ({match})")
    print(out / "report.json")
    return 0 if report["baseline_match"] else 1


if __name__ == "__main__":
    raise SystemExit(main())
