#!/usr/bin/env python3
"""Proof-only execution of the entire TCP Server lesson in private loopback.

Args: GO2RUST PINNED_GOBYEXAMPLE FRESH_OUTPUT. No build occurs inside the
listener namespace and no wildcard command is ever executed directly on host.
"""
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import selectors
import shutil
import signal
import subprocess
import sys
import tempfile
import time
import tomllib

PIN = "0383d41ee84bd75e07cd5603944af1613477f421"
ORIGINAL = "examples/tcp-server/tcp-server.go"
ORIGINAL_BLOB = "486394ac76b897f292df0b5dd88929dfd77eeae8"
ORIGINAL_SHA256 = "07d7f4491bd29ae68fa991da93a406d9746cc3dbd91afb97c36b8aa8b6cfec6c"
NOTICE_SHA256 = "951d2f5d25baa1589afe03d91a989fc8662ca17508a2cec833483c36d7e01236"
MODULE = "example.invalid/gbe-tcp-line"
MOD = ("module " + MODULE + "\n\ngo 1.26.3\n").encode("ascii")
HERE = Path(__file__).resolve().parent
DRIVER = HERE / "tcp_line_private_wire.py"
REQUIRED = {"go_logging", "go_slice", "go_std", "go_string", "go_tcp_line"}
BUILD_LOG_LIMIT = 128 * 1024
CARGO_JSON_LIMIT = 2 * 1024 * 1024


def demand(ok, explanation):
    if not ok:
        raise SystemExit(explanation)


def sha(b):
    return hashlib.sha256(b).hexdigest()


def git(directory, *args):
    return subprocess.check_output(["git", "--no-replace-objects", "-C", str(directory), *args],
                                   timeout=10, env=dict(os.environ, GIT_NO_LAZY_FETCH="1"))


def save(path, datum):
    path.write_text(json.dumps(datum, sort_keys=True, indent=2) + "\n", encoding="ascii")


def run(name, args, directory, env, receipt, timeout, *, stdout_limit=BUILD_LOG_LIMIT):
    """Keep complete build logs or a bounded receipt for an aborted command."""
    limits = {"stdout": stdout_limit, "stderr": BUILD_LOG_LIMIT}
    raw = {stream: bytearray() for stream in limits}
    process = None
    status = "not-started"
    try:
        # This is an owned build command, not the private-loopback listener.
        process = subprocess.Popen(args, cwd=directory, env=env, stdin=subprocess.DEVNULL,
                                   stdout=subprocess.PIPE, stderr=subprocess.PIPE,
                                   start_new_session=True, bufsize=0)
        status = "capture-error"
        deadline = time.monotonic() + timeout
        with selectors.DefaultSelector() as selector:
            for stream in limits:
                pipe = getattr(process, stream)
                os.set_blocking(pipe.fileno(), False)
                selector.register(pipe, selectors.EVENT_READ, stream)
            while selector.get_map():
                left = deadline - time.monotonic()
                if left <= 0:
                    raise subprocess.TimeoutExpired(args, timeout)
                for key, _ in selector.select(left):
                    stream = key.data
                    remaining = limits[stream] - len(raw[stream])
                    try:
                        chunk = os.read(key.fd, min(64 * 1024, remaining + 1))
                    except BlockingIOError:
                        continue
                    if not chunk:
                        selector.unregister(key.fileobj)
                        continue
                    raw[stream].extend(chunk[:remaining])
                    if len(chunk) > remaining:
                        status = "overflow:" + stream
                        raise SystemExit(f"{name}: {stream} exceeded {limits[stream]} bytes "
                                         "(saved bounded stdout/stderr/status)")
        status = str(process.wait(timeout=max(0.0, deadline - time.monotonic())))
    except subprocess.TimeoutExpired as exc:
        status = "124"
        raise SystemExit(f"{name}: timed out after {timeout}s (saved bounded stdout/stderr/status)") from exc
    finally:
        try:
            if process is not None:
                try:
                    if process.returncode is None:
                        # Don't poll/reap before signalling the owned process group.
                        try:
                            os.killpg(process.pid, signal.SIGKILL)
                        except ProcessLookupError:
                            pass
                        try:
                            process.wait(timeout=3)
                        except subprocess.TimeoutExpired:
                            print(f"{name}: killed build group did not reap within 3s", file=sys.stderr)
                finally:
                    process.stdout.close()
                    process.stderr.close()
        finally:
            for stream, data in raw.items():
                (receipt / (name + "." + stream)).write_bytes(data)
            (receipt / (name + ".status")).write_text(status + "\n", encoding="ascii")
    demand(status == "0", f"{name} failed (saved bounded stdout/stderr/status)")
    return subprocess.CompletedProcess(args, process.returncode, bytes(raw["stdout"]), bytes(raw["stderr"]))


def chain(frozen):
    cargo = tomllib.loads(frozen[("Cargo.toml",)].decode("ascii"))
    package = {"name": "go2rust-output", "version": "0.0.0"}
    demand(cargo == {"package": dict(package, edition="2021", publish=False)} and
           tomllib.loads(frozen[("Cargo.lock",)].decode("ascii")) == {"version": 4, "package": [package]},
           "expected one exact dependency-free generated command")
    manifest = json.loads(frozen[("go2rust-manifest.json",)])
    demand(manifest["schema"] == "go2rust-manifest/v1" and not manifest.get("not_selected") and
           not manifest.get("test_only_packages") and manifest["files"] == [
               {"go": "tcp-server.go", "rust": "src/ported/tcp-server.rs", "package": MODULE,
                "role": "production", "sha256": ORIGINAL_SHA256}], "original mapping differs")
    group_name = "p_" + sha(MODULE.encode())[:16]
    leaf_name = "f_" + sha(b"tcp-server.go")[:16]
    top = Path("src/main.rs")
    group = Path("src/groups", group_name, "mod.rs")
    leaf = Path("src/ported/tcp-server.rs")
    group_lines = frozen[group.parts].decode("ascii").splitlines()
    demand(group_lines == ['#[path="../../ported/tcp-server.rs"] mod ' + leaf_name + ";",
                           "pub use " + leaf_name + "::{g_main};"], "inactive mapped original")
    root = frozen[top.parts].decode("ascii").splitlines()
    demand(root[:1] == ["#![allow(dead_code, unused_parens, unused_labels, non_snake_case, "
                        "non_upper_case_globals, unreachable_code)]"], "unexpected crate header")
    target = 'all(target_os="linux",target_arch="x86_64",target_pointer_width="64",target_env="gnu")'
    native = f"#[cfg({target})]"
    unsupported = f"#[cfg(not({target}))]"
    platform_error = 'compile_error!("TCP line server requires Linux x86_64 GNU LP64");'
    guarded = {
        native, unsupported, platform_error,
        '#[path="groups/' + group_name + '/mod.rs"] pub mod ' + group_name + ";",
        "fn main() { crate::" + group_name + "::g_main(); }",
    }
    lines = [s for s in root[1:] if s]
    demand(len(set(lines)) == len(lines) and guarded <= set(lines), "wrong root entry/target guard")
    adjacent = set(zip(root, root[1:]))
    demand((native, "mod go_logging;") in adjacent and (unsupported, platform_error) in adjacent,
           "TCP target cfg guards do not attach to the expected declarations")
    dependencies = set()
    for line in set(lines) - guarded:
        m = re.fullmatch(r"(?:pub(?:\(crate\))? )?mod (go_[a-z0-9_]+);", line)
        demand(m is not None and m[1] not in dependencies, "unexpected or duplicate generated root declaration")
        dependencies.add(m[1])
    demand(dependencies == REQUIRED, "unexpected generated runtime set")
    paths = (top, group, leaf, *(Path("src", name + ".rs") for name in sorted(dependencies)))
    required = {("Cargo.toml",), ("Cargo.lock",), ("go2rust-manifest.json",),
                ("go2rust-string-transforms.json",), *(v.parts for v in paths)}
    optional = {("go2rust-rust-layout.json",), ("go2rust-stdlib-adapters.json",), ("rustfmt.toml",),
                ("LICENSE-Go",), ("PATENTS-Go",)}
    demand(required <= frozen.keys() <= required | optional, "unexpected generated project metadata")
    demand(sha(frozen[("go2rust-string-transforms.json",)]) ==
           "fb253bb796b4b46bba964bba8c23da07465394ba48b5d03251d15c611267fdd2", "wrong pinned Unicode transform metadata")
    lowered = frozen[leaf.parts]
    demand(lowered.startswith(b"// Generated by go2rust. Do not edit.\n") and
           lowered.count(b'crate::go_tcp_line::serve(":8090",') == 1,
           "original wildcard listener was not preserved")
    return paths


def freeze(frozen):
    demand(0 < len(frozen) <= 24 and sum(len(x) for x in frozen.values()) <= 2 * 1024 * 1024,
           "generated project archive exceeds bounds")
    for parts, raw in frozen.items():
        demand(parts and len(raw) <= 1024 * 1024 and all(
            re.fullmatch(r"[A-Za-z0-9_-]+(?:\.[A-Za-z0-9_-]+)*", p) for p in parts),
            "invalid generated path or byte count")
        if len(parts) == 1:
            demand(parts[0] in {"Cargo.toml", "Cargo.lock", "rustfmt.toml", "LICENSE-Go", "PATENTS-Go"} or
                   re.fullmatch(r"go2rust-[a-z0-9-]+\.json", parts[0]), "unapproved generated metadata")
        else:
            demand(parts[0] == "src" and parts[-1].endswith(".rs"), "unapproved emitted source path")


def wire(binary, tmp, dest, isolated, wire_module, read_named):
    dest.mkdir(mode=0o700)
    env = {k: os.environ[k] for k in ("PATH", "HOME", "RG_ORIGINAL_NETNS_IMAGE") if k in os.environ}
    witness = None
    try:
        witness = isolated["execute"](binary, DRIVER, tmp, env, timeout=22, stream_limit=64 * 1024)
    finally:
        names = ["proof.stdout", "proof.stderr", "server.stdout", "server.stderr", "server.status"]
        names += [name + ".reply" for name, _, _ in wire_module["CASES"]]
        for name in names:
            try:
                payload = read_named(tmp, name, 64 * 1024)
            except FileNotFoundError:
                continue
            (dest / name).write_bytes(payload)
    expected = {
        "same_private_namespace": True, "loopback_only": True, "port": 8090, "argv": [],
        "listener_owned_before_sigterm": True,
        "go_on_path": False, "termination": "runner-SIGTERM", "server_status": -signal.SIGTERM,
        "cases": [{"case": n, "reply_hex": out.hex(), "server_closed": True} for n, _, out in wire_module["CASES"]],
    }
    demand(witness == expected, "actual network/exit receipt differs")
    demand(read_named(dest, "server.stdout", 64 * 1024) == read_named(dest, "server.stderr", 64 * 1024) == b"" and
           read_named(dest, "server.status", 16) == b"-15\n", "raw server stdout/stderr/status not qualified")
    for name, _, want in wire_module["CASES"]:
        demand(read_named(dest, name + ".reply", 256) == want, "raw response bytes differ")
    save(dest / "qualified.json", witness)
    return witness


def main():
    demand(len(sys.argv) == 4, "usage: verify-gbe-tcp-line-original.py GO2RUST PINNED_GOBYEXAMPLE FRESH_OUTPUT")
    cli, upstream, out = (Path(p).resolve() for p in sys.argv[1:])
    out.mkdir(mode=0o700)
    repo = HERE.parents[1]
    core = runpy.run_path(str(HERE / "verify-stock-slices-index.py"))
    command = runpy.run_path(str(HERE / "verify-json-v2-record-decode.py"))
    proof = runpy.run_path(str(HERE / "retain-json-v2-record-decode.py"))
    isolated = runpy.run_path(str(HERE / "loopback_netns.py"))
    wire_module = runpy.run_path(str(DRIVER))
    read_named = proof["read_named"]
    h, t = (git(repo, "rev-parse", revision).decode().strip() for revision in ("HEAD", "HEAD^{tree}"))
    demand(not os.environ.get("GITHUB_SHA") or os.environ["GITHUB_SHA"] == h, "compiler checkout differs")
    demand(git(upstream, "rev-parse", "HEAD").decode().strip() == PIN and
           git(upstream, "rev-parse", PIN + ":" + ORIGINAL).decode().strip() == ORIGINAL_BLOB, "wrong upstream")
    source, readme = git(upstream, "show", PIN + ":" + ORIGINAL), git(upstream, "show", PIN + ":README.md")
    demand(sha(source) == ORIGINAL_SHA256 and sha(readme) == NOTICE_SHA256, "original source or notice differs")
    binary_sha = sha(cli.read_bytes())
    (out / "tcp-server.go.source").write_bytes(source)
    (out / "gobyexample-upstream-README.md").write_bytes(readme)
    (out / "ATTRIBUTION.txt").write_text(
        "Unchanged TCP Server by Mark McGranaghan, Go by Example, CC BY 3.0 Unported.\n"
        "https://github.com/mmcgrana/gobyexample/blob/" + PIN + "/" + ORIGINAL + "\n"
        "https://creativecommons.org/licenses/by/3.0/\n", encoding="ascii")
    save(out / "provenance.json", {"scope": "whole unchanged TCP Server, isolated private loopback",
         "upstream": PIN, "upstream_path": ORIGINAL, "upstream_git_blob": ORIGINAL_BLOB,
         "source_sha256": ORIGINAL_SHA256, "notice_sha256": NOTICE_SHA256, "compiler_commit": h,
         "compiler_tree": t, "compiler_sha256": binary_sha,
         "isolation": "landed loopback_netns.py, no direct host listener or external address"})

    tools = {n: shutil.which(n) for n in ("go", "rustc", "cc", "gcc", "as", "ld")}
    demand(all(tools.values()), "missing pinned build tools")
    env_go = dict(os.environ, GOENV="off", GOFLAGS="", GOWORK="off", GOEXPERIMENT="", GOTOOLCHAIN="local",
                  GOOS="linux", GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0", GOPROXY="off",
                  GOSUMDB="off", GOTELEMETRY="off", GOMAXPROCS="2")
    for k in ("GOCACHEPROG", "GOCOMPILEDEBUG"):
        env_go.pop(k, None)
    demand(subprocess.check_output([tools["go"], "version"], env=env_go, timeout=10).strip() ==
           b"go version go1.26.3 linux/amd64", "unpinned Go")
    sysroot = Path(subprocess.check_output([tools["rustc"], "--print", "sysroot"], text=True, timeout=10).strip())
    rust, cargo = (sysroot / "bin" / name for name in ("rustc", "cargo"))
    demand(subprocess.check_output([rust, "--version"], timeout=10).startswith(b"rustc 1.93.1 ") and
           subprocess.check_output([cargo, "--version"], timeout=10).startswith(b"cargo 1.93.1 "), "unpinned Rust/Cargo")
    with tempfile.TemporaryDirectory(prefix="rg-original-tcp-loopback-") as tmp:
        base = Path(tmp).resolve(strict=True)
        original, linker = base / "source", base / "linker"
        original.mkdir(mode=0o700)
        linker.mkdir(mode=0o700)
        for n in ("cc", "gcc", "as", "ld"):
            (linker / n).symlink_to(tools[n])
        demand(shutil.which("go", path=str(linker)) is None, "Go visible for generated Rust build")
        filename = original / "tcp-server.go"
        filename.write_bytes(source)
        (original / "go.mod").write_bytes(MOD)
        native, live = base / "native-go", base / "live-generated"
        run("go-build", [tools["go"], "build", "-p", "2", "-trimpath", "-buildvcs=false", "-o", native, "."],
            original, env_go, out, 120)
        run("translate", [cli, "translate", "--source", original, "--package", ".", "--tests", "omit",
                          "--rust-layout", "legacy", "--postprocess", "none", "--out", live], base, env_go, out, 100)
        demand(filename.read_bytes() == source and sha(cli.read_bytes()) == binary_sha, "source or compiler changed")
        generated = core["read_project"](live)
        freeze(generated)
        archive = out / "snapshot"
        core["archive_project"](archive, generated)
        frozen = core["read_project"](archive)
        demand(generated == frozen, "archive differs from actual emitted bytes")
        save(out / "snapshot.json", {"files": core["snapshot_manifest"](frozen)})
        active = chain(frozen)
        save(out / "entry-chain.json", {"chain": [p.as_posix() for p in active]})
        shutil.rmtree(live)
        shutil.rmtree(original)
        actual = {"go": wire(native, base / "go-wire", out / "go-wire", isolated, wire_module, read_named)}
        native.unlink()
        demand(not any(os.path.lexists(p) for p in (live, original, native)), "live Go source or executable retained")
        for tag in ("debug", "release"):
            clone, target, cargo_home = (base / (tag + suffix) for suffix in ("-clone", "-target", "-cargo"))
            core["archive_project"](clone, frozen)
            rust_env = dict(PATH=str(linker), HOME=str(base), TMPDIR=str(base), LC_ALL="C.UTF-8",
                            RUSTC=str(rust), CARGO_HOME=str(cargo_home), CARGO_TARGET_DIR=str(target),
                            CARGO_BUILD_JOBS="1", CARGO_INCREMENTAL="0", CARGO_NET_OFFLINE="true")

            def recheck():
                demand(core["read_project"](clone) == core["read_project"](archive) == frozen, "sealed source changed")

            recheck()
            try:
                build = run(tag + "-build", [cargo, "build", "--locked", "--offline", "--message-format=json",
                                             "--bin", "go2rust-output", *(["--release"] if tag == "release" else [])],
                            clone, rust_env, out, 150, stdout_limit=CARGO_JSON_LIMIT)
            finally:
                recheck()
            preflight = command["preflight_link_inputs"](
                build.stdout, tag, target, clone, frozen, active, core["regular_dep_info"],
            )
            exe, dep = core["exact_binary"](build.stdout, tag, target, clone, frozen, active, False)
            demand((exe, dep) == preflight, "actual linked dependency evidence changed")
            (out / (tag + ".rustc-dep-info")).write_bytes(dep)
            binary_before = sha(exe.read_bytes())
            try:
                actual[tag] = wire(exe, base / (tag + "-wire"), out / (tag + "-wire"), isolated, wire_module, read_named)
                demand(sha(exe.read_bytes()) == binary_before and actual[tag] == actual["go"],
                       "Rust original differs from native Go or binary changed")
            finally:
                recheck()
        save(out / "acceptance.json", {
            "scope": "whole unchanged TCP Server, isolated loopback only",
            "profiles": actual, "natural_zero_exit": False, "bounded_exit": "runner-SIGTERM",
        })
    print("Unchanged TCP Server: 3 ordinary client exchanges in Go and Go-free Rust debug/release, private loopback only.")


if __name__ == "__main__":
    main()
