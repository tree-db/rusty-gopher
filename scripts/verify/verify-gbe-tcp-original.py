#!/usr/bin/env python3
"""Qualify exact unchanged Go by Example TCP Server against its native Rust emission."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import runpy
import shutil
import subprocess
import tarfile
import tomllib

HERE = Path(__file__).resolve().parent
REPO = HERE.parents[1]
UPSTREAM = "0383d41ee84bd75e07cd5603944af1613477f421"
SOURCE = "examples/tcp-server/tcp-server.go"
BLOB = "486394ac76b897f292df0b5dd88929dfd77eeae8"
SOURCE_SHA = "07d7f4491bd29ae68fa991da93a406d9746cc3dbd91afb97c36b8aa8b6cfec6c"
GO_LICENSE_SHA = "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad"
ATTRIBUTION = (
    "Unchanged Go by Example: TCP Server (Mark McGranaghan), CC BY 3.0 Unported.\n"
    "Original source: https://github.com/mmcgrana/gobyexample/blob/"
    + UPSTREAM + "/" + SOURCE + "\n"
    "Source licensing: https://github.com/mmcgrana/gobyexample/blob/"
    + UPSTREAM + "/README.md#license\n"
    "CC BY 3.0 Unported: https://creativecommons.org/licenses/by/3.0/\n"
    "LICENSE-Go is the separate Go toolchain/runtime BSD license, not this lesson's license.\n"
)
ISO = runpy.run_path(str(HERE/"loopback_netns.py"))
PROBE = HERE/"tcp_original_probe.py"
require = ISO["require"]
CASES = {"ascii", "unicode", "malformed-utf8", "large-line", "first-line-only",
         "empty-line", "partial-eof", "independent-while-split-held", "split"}


def sha(p):
    return hashlib.sha256(p.read_bytes()).hexdigest()


def run(*argv, cwd=None, env=None, timeout=60):
    p = subprocess.run([os.fspath(x) for x in argv], cwd=cwd, env=env,
                       capture_output=True, timeout=timeout)
    require(p.returncode == 0, f"{argv[:2]} failed: {p.stderr[-1500:]!r}")
    return p.stdout


def git(root, *args):
    return run("git", "--no-replace-objects", "-C", root, *args).decode("ascii").strip()


def go_profile():
    return {**os.environ, "GOENV": "off", "GOWORK": "off", "GOFLAGS": "", "GOTOOLCHAIN": "local",
            "GOTELEMETRY": "off", "GOPROXY": "off", "GOSUMDB": "off", "GOEXPERIMENT": "",
            "GOCOMPILEDEBUG": "", "CGO_ENABLED": "0", "GOOS": "linux", "GOARCH": "amd64",
            "GOAMD64": "v1"}


def checkout_revision(repo):
    commit = git(repo, "rev-parse", "HEAD")
    return commit, git(repo, "rev-parse", f"{commit}^{{tree}}")


def prepare_compiler(repo, revision, external, expected_sha, build, env):
    compiler = build/"go2rust"
    if external is not None:
        external = external.resolve(strict=True)
        require(external.is_file() and os.access(external, os.X_OK), "not a compiler executable")
        # Run the private copy whose bytes we check, not the caller's mutable path.
        shutil.copy2(external, compiler)
        digest = sha(compiler)
        require(digest == expected_sha, "wrong exact compiler binary")
        return compiler, {"compiler_origin": "external-digest-only", "compiler_sha256": digest}

    commit, tree = revision
    require(git(repo, "rev-parse", f"{commit}^{{tree}}") == tree, "mismatched compiler commit/tree")
    archive = build/"compiler-source.tar"
    snapshot = build/"compiler-source"
    snapshot.mkdir()
    # Export by immutable object, not the surrounding worktree (even ignored local Go files).
    run("git", "--no-replace-objects", "-C", repo, "archive", "--format=tar",
        "--output", archive, tree, timeout=120)
    with tarfile.open(archive) as files:
        files.extractall(snapshot, filter="data")
    command = ["go", "build", "-p", "2", "-trimpath", "-buildvcs=false"]
    run(*command, "-o", compiler, ".", cwd=snapshot, env=env, timeout=300)
    digest = sha(compiler)
    shutil.rmtree(snapshot)
    archive.unlink()
    return compiler, {
        "compiler_origin": "built-from-git-snapshot",
        "compiler_commit": commit,
        "compiler_tree": tree,
        "compiler_sha256": digest,
        "compiler_build": {"command": command + ["-o", "go2rust", "."],
                           "go_version": run("go", "version", env=env).decode("ascii").strip()},
    }


def selected_rustc(*, env=None, cwd=None):
    launcher = shutil.which("rustc", path=None if env is None else env.get("PATH",""))
    require(launcher, "rustc is unavailable")
    # Query the selected rustc in the caller's normal environment and cwd.
    # This honors rustup's default and directory override, not just
    # RUSTUP_TOOLCHAIN. Resolve the real binary before removing HOME/PATH.
    sysroot = Path(os.fsdecode(run(launcher,"--print","sysroot",env=env,cwd=cwd).rstrip(b"\r\n")))
    require(sysroot.is_absolute(), "rustc returned a nonabsolute sysroot")
    executable = (sysroot/"bin/rustc").resolve(strict=True)
    require(executable.is_file() and os.access(executable,os.X_OK), "unsupported installed rustc layout")
    return executable


def shape(r):
    require(r["loopback_only"] is True and r["address"] == ["127.0.0.1", 8090] and
            r["shutdown_signal"] == "SIGTERM" and r["log_without_timestamp"] == "Read error: EOF",
            "wrong TCP scope/exit/diagnostic")
    rows = r["completed_rows"]
    require(set(rows) == CASES and all(x["server_eof"] for x in rows.values()), "incomplete TCP response ledger")
    require(all(row["client_half_closed"] is (name=="partial-eof") for name,row in rows.items()),
            "only the incomplete request may half-close before server EOF")
    require(rows["split"]["before_second_chunk"] == "independent-while-split-held",
            "missing concurrent receive before later delimiter")
    require(r["eof_diagnostic_checkpoint"] == {
        "case": "partial-eof", "empty_before_half_close": True,
        "present_when_server_eof_observed": True,
        "unchanged_after": ["independent-while-split-held", "split", "SIGTERM"],
    }, "missing causal partial-EOF diagnostic checkpoint")


def archive_inputs(res, source, license_go):
    require(hashlib.sha256(source).hexdigest() == SOURCE_SHA, "wrong input to source archive")
    require(hashlib.sha256(license_go).hexdigest() == GO_LICENSE_SHA, "unpinned Go BSD license")
    archive = res/"source"
    archive.mkdir()
    (archive/"tcp-server.go").write_bytes(source)
    (archive/"LICENSE-Go").write_bytes(license_go)
    (archive/"GO-BY-EXAMPLE-ATTRIBUTION.txt").write_bytes(ATTRIBUTION.encode("utf-8"))
    inventory = source_inventory(res)
    require(inventory["source/tcp-server.go"] == SOURCE_SHA, "archived Go source drift")
    require(inventory["source/LICENSE-Go"] == GO_LICENSE_SHA, "archived Go BSD license drift")
    return inventory


def source_inventory(res):
    return {str(x.relative_to(res)):sha(x) for x in sorted((res/"source").iterdir())}


def main():
    a = argparse.ArgumentParser(description=__doc__)
    a.add_argument("compiler", nargs="?", type=Path, help="external compiler executable (digest identity only)")
    a.add_argument("upstream", type=Path)
    a.add_argument("out", type=Path)
    a.add_argument("--expect-compiler-sha", help="required digest for an external compiler")
    a.add_argument("--build-compiler", action="store_true", help="build the committed verifier checkout")
    args = a.parse_args()
    if args.build_compiler:
        if args.compiler is not None or args.expect_compiler_sha is not None:
            a.error("--build-compiler cannot be combined with an external compiler or digest")
    elif args.compiler is None or args.expect_compiler_sha is None:
        a.error("supply an external compiler and --expect-compiler-sha, or use --build-compiler")
    revision = checkout_revision(REPO)
    up = args.upstream.resolve(strict=True)
    require(git(up, "rev-parse", "HEAD") == UPSTREAM and
            git(up, "rev-parse", f"{UPSTREAM}:{SOURCE}") == BLOB, "wrong original TCP source pin")
    source = run("git", "--no-replace-objects", "-C", up, "show", f"{UPSTREAM}:{SOURCE}")
    require(hashlib.sha256(source).hexdigest() == SOURCE_SHA, "wrong original TCP source bytes")
    require(b"go1.26.3 linux/amd64" in run("go", "version") and
            b"rustc 1.93.1 " in run("rustc", "-V"), "incorrect pinned Go/Rust toolchain")
    args.out.mkdir(mode=0o700)
    out = args.out.resolve(strict=True)
    build = out/"work"; build.mkdir()
    res = out/"result"; res.mkdir()
    src = build/"source"; src.mkdir()
    (src/"tcp-server.go").write_bytes(source)
    (src/"go.mod").write_text("module example.invalid/gbe-tcp-line\n\ngo 1.26.3\n")
    env = go_profile()
    compiler, compiler_provenance = prepare_compiler(REPO, revision, args.compiler,
                                                     args.expect_compiler_sha, build, env)
    go = build/"go-original"
    run("go", "build", "-p", "2", "-trimpath", "-buildvcs=false", "-o", go, ".", cwd=src, env=env)
    dest = res/"generated"
    run(compiler, "translate", "--source", src, "--package", ".", "--tests", "omit",
        "--postprocess", "none", "--out", dest, env=env)
    files = json.loads((dest/"go2rust-manifest.json").read_text())["files"]
    require(len(files) == 1 and files[0]["go"] == "tcp-server.go" and
            files[0]["sha256"] == SOURCE_SHA, "missing exact source counterpart")
    leaf = (dest/files[0]["rust"]).read_bytes()
    require(b'go_tcp_line::serve(":8090"' in leaf, "not the actual unchanged wildcard listener")
    manifest = tomllib.loads((dest/"Cargo.toml").read_text())
    require(not any(manifest.get(k) for k in ["dependencies", "build-dependencies",
            "dev-dependencies", "target"]), "no dependency acquisition in TCP runtime replay")
    require(not any(x.is_symlink() for x in dest.rglob("*")), "generated tree contains a symlink")
    inventory = {str(x.relative_to(dest)): sha(x) for x in sorted(dest.rglob("*")) if x.is_file()}
    bindir = build/"rust-only"; bindir.mkdir()
    (bindir/"rustc").symlink_to(selected_rustc())
    for name in ("cc", "gcc", "as", "ld", "ar"):
        which = shutil.which(name)
        if which:
            (bindir/name).symlink_to(which)
    native = {"PATH": str(bindir), "HOME": str(build), "LC_ALL": "C"}
    require(b"rustc 1.93.1 " in run(bindir/"rustc", "-V", env=native), "wrong isolated Rust compiler")
    require(not shutil.which("go", path=native["PATH"]), "Go visible in Rust compile environment")
    bins = {"go": go}
    for profile, flags in (("debug", ("0", "yes", "yes")), ("release", ("3", "no", "no"))):
        binary = build/profile
        run(bindir/"rustc", "--edition", "2021", "-C", f"opt-level={flags[0]}",
            "-C", f"debug-assertions={flags[1]}", "-C", f"overflow-checks={flags[2]}",
            dest/"src/main.rs", "-o", binary, env=native)
        bins[profile] = binary
    require((src/"tcp-server.go").read_bytes() == source, "original source changed")
    go_root = Path(os.fsdecode(run("go","env","GOROOT",env=env).strip()))
    input_inventory = archive_inputs(res,source,(go_root/"LICENSE").read_bytes())
    shutil.rmtree(src)
    probe = runpy.run_path(str(PROBE))
    controls = probe["test_delimiter_oracle"]()
    eof_controls = probe["test_eof_diagnostic_oracle"]()
    child = probe["child"]
    # A nonexistent executable means even a regressed guard cannot launch a host listener.
    refused = res/"outer-refusal"; refused.mkdir()
    try:
        child(refused/"not-a-command", ISO["network_identity"](), refused)
    except ValueError as err:
        require("caller's network namespace" in str(err) and not any(refused.iterdir()),
                "guard did not refuse before launch")
    else:
        raise ValueError("outer namespace accepted")
    receipts, binary_shas = {}, {profile: sha(x) for profile,x in bins.items()}
    for profile, binary in bins.items():
        receipts[profile] = ISO["execute"](binary, PROBE, res/profile, env)
        shape(receipts[profile])
        require(sha(binary) == binary_shas[profile], "program binary changed")
    require(receipts["go"] == receipts["debug"] == receipts["release"], "native TCP behavior differs")
    require(inventory == {str(x.relative_to(dest)): sha(x) for x in sorted(dest.rglob("*")) if x.is_file()},
            "generated source changed during verification")
    require(input_inventory == source_inventory(res),
            "archived input/license bytes changed during verification")
    require(sha(compiler) == compiler_provenance["compiler_sha256"], "compiler binary changed")
    (res/"receipt.json").write_text(json.dumps({
        "source": SOURCE, "upstream": UPSTREAM, "blob": BLOB, "source_sha256": SOURCE_SHA,
        "verifier_checkout_commit": revision[0], "verifier_checkout_tree": revision[1],
        **compiler_provenance, "generated_file_inventory": inventory,
        "archived_input_sha256": input_inventory, "delimiter_oracle_controls": controls,
        "eof_diagnostic_oracle_controls": eof_controls,
        "binary_sha256": binary_shas, "original_wildcard_main_executed": True,
        "go_free_rust_runtime": True, "completed_cases_per_profile": len(CASES), "profiles": receipts,
    }, indent=2, sort_keys=True)+"\n")
    print("TCP Server: unchanged Go and actual Rust debug/release matched 9 bounded loopback-only cases.")


if __name__ == "__main__":
    main()
