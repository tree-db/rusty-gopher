#!/usr/bin/env python3
"""Frozen original go-md2man v2.0.6 ordinary CLI measurement.

No compiler/provider modifications. A fully captured explicit translation
refusal is a baseline observation, never a passing application. The original
Go 1.12 module, dependency and source are not rewritten.
"""
from __future__ import annotations
from contextlib import ExitStack
import hashlib
import io
import json
import os
from pathlib import Path
from runpy import run_path
import shutil
import stat
import subprocess
import sys
import tempfile
import time
import zipfile

COMMIT = "441631534462b74c098953dbd8d5f6210994b0bf"
TREE = "aeb579a09debc72a140260668864895c521aa0fc"
MODULE = "github.com/cpuguy83/go-md2man/v2"
DEP = "github.com/russross/blackfriday/v2"
VERSION = "v2.1.0"
SUM = "h1:JIOH55/0cWyOuilr9/qlrm0BSXldqnqwMsf35Ld67mk="
MODSUM = "h1:+Rmxgy9KzJVeS9/2gXHxylqXiyQDYRxCVz55jmeOWTM="
PINNED = {
    "md2man.go": "4ff873b8e7676988af2f0373df0a7cb275bf70ca",
    "md2man/debug.go": "0ec4b12c75d07021b534456c86566c9293af6576",
    "md2man/md2man.go": "62d91b77d5823d3bfa8118bb255e5d2a4c714fc8",
    "md2man/roff.go": "96a80c99b8a63897e15f9e8e99324d7e583731ca",
    "md2man/roff_test.go": "acde9948c3ba1cb005c3a41e14adb58da1d41358",
    "LICENSE.md": "1cade6cef6a1cb8efdf8549d709a99734c454630",
    "go.mod": "12e550d6ce514304d6990b307363106234a73328",
    "go.sum": "502a072c0ab7c14b338aad69a07f349b358f0fc9",
}
STDIN = b"# SAMPLE(1)\n\n## NAME\n\nsample - convert Markdown\n\n## DESCRIPTION\n\nA **bold** word and a [link](https://example.invalid).\n"
FILE = b"# SIMPLE(1)\n\n## OPTIONS\n\n* First\n* Second\n\n    code block\n"

def need(condition, detail):
    if not condition:
        raise RuntimeError(detail)

def sha(data):
    return hashlib.sha256(data).hexdigest()

def git_hash(kind, data):
    return hashlib.sha1(f"{kind} {len(data)}\0".encode("ascii") + data).hexdigest()

def save_json(path, value):
    path.write_text(json.dumps(value, sort_keys=True, indent=2) + "\n", encoding="utf-8")

def parse_stream(raw):
    text = raw.decode("utf-8")
    decoder = json.JSONDecoder()
    rows = []
    at = 0
    while at < len(text):
        while at < len(text) and text[at].isspace():
            at += 1
        if at == len(text):
            break
        row, at = decoder.raw_decode(text, at)
        rows.append(row)
    return rows

def read_regular(path, owner):
    path = Path(path)
    need(path.resolve(strict=True) == path and path.is_relative_to(owner), f"noncanonical source {path}")
    need(stat.S_ISREG(path.stat().st_mode), f"not regular source {path}")
    return path.read_bytes()

def main():
    required = sys.argv[3:] == ["--require-suites"]
    need(len(sys.argv) == 3 or required, "usage: verify ... <compiler> <fresh-evidence> [--require-suites]")
    compiler = Path(sys.argv[1]).resolve(strict=True)
    evidence = Path(sys.argv[2])
    need(evidence.is_absolute() and not evidence.exists(), "fresh absolute evidence path required")
    evidence.mkdir()
    evidence = evidence.resolve(strict=True)
    need(sha(STDIN) == "5682eef26860a99bb0f2ea98a7c1d32b1dfdf1de71b9545f56cf3e5a70d96783" and
         sha(FILE) == "69d907f5ce2e4981654af87134d3651ee05d039bad1ee14cd9894fcb69dd6927",
         "different frozen CLI inputs")
    state = {"schema": "rg-original-md2man-baseline/v1", "upstream_commit": COMMIT,
             "upstream_tree": TREE,
             "inputs": {"stdin_sha256": sha(STDIN), "file_sha256": sha(FILE)},
             "stage": "setup", "processes": {}}
    def stage(name):
        state["stage"] = name
        save_json(evidence / "result.json", state)
    def run(label, args, cwd, env, wanted=None, data=None, limit=90):
        started = time.monotonic()
        try:
            p = subprocess.run([str(x) for x in args], cwd=cwd, env=env,
                               input=data, stdout=subprocess.PIPE, stderr=subprocess.PIPE,
                               timeout=limit, check=False)
        except subprocess.TimeoutExpired as exc:
            (evidence / (label + ".stdout")).write_bytes(exc.stdout or b"")
            (evidence / (label + ".stderr")).write_bytes(exc.stderr or b"")
            state["processes"][label] = {"status": "timeout", "elapsed_seconds": time.monotonic() - started}
            save_json(evidence / "result.json", state)
            raise
        result = {"status": p.returncode, "elapsed_seconds": time.monotonic() - started,
                  "stdout_sha256": sha(p.stdout), "stderr_sha256": sha(p.stderr)}
        (evidence / (label + ".stdout")).write_bytes(p.stdout)
        (evidence / (label + ".stderr")).write_bytes(p.stderr)
        state["processes"][label] = result
        save_json(evidence / "result.json", state)
        if wanted is not None:
            need(p.returncode == wanted, f"{label} returned {p.returncode}, expected {wanted}")
        return p
    with tempfile.TemporaryDirectory(prefix="rg-md2man-") as tmp, ExitStack() as checks:
        root = Path(tmp).resolve()
        suites = run_path(str(Path(__file__).with_name("original_md2man_suites.py")))
        lib = suites["LIB"]
        cli = lib["stage_compiler"](compiler, root)
        identity = {"compiler": lib["tool_identity"](cli)}
        state["compiler_sha256"] = identity["compiler"]["sha256"]
        save_json(evidence / "result.json", state)
        upstream, cache, home, empty = (root / n for n in ("upstream", "modcache", "home", "empty"))
        for p in (upstream, cache, home, empty):
            p.mkdir()
        git = shutil.which("git")
        go = shutil.which("go")
        rustup = shutil.which("rustup")
        need(git and go and rustup, "required local tools unavailable")
        net_git = {"PATH": os.environ["PATH"], "HOME": str(home), "LC_ALL": "C",
                   "GIT_TERMINAL_PROMPT": "0", "GIT_CONFIG_NOSYSTEM": "1",
                   "GIT_CONFIG_GLOBAL": "/dev/null"}
        go_env = dict(os.environ)
        go_env.update({"GOTOOLCHAIN": "local", "GOENV": "off", "GOWORK": "off", "GOFLAGS": "",
                       "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0",
                       "GOMAXPROCS": "2", "GOEXPERIMENT": "", "GODEBUG": "", "GOFIPS140": "off",
                       "GOCACHEPROG": "", "GO111MODULE": "on", "GOMODCACHE": str(cache),
                       "GOPROXY": "off", "GONOPROXY": "none", "GOSUMDB": "off",
                       "GONOSUMDB": "none", "GOPRIVATE": "", "GOVCS": "*:off",
                       "GOTELEMETRY": "off"})
        bare_env = {"PATH": "", "HOME": str(home), "LANG": "C", "LC_ALL": "C"}
        version = run("go-version", [go, "version"], root, go_env, 0).stdout
        need(version == b"go version go1.26.3 linux/amd64\n", "wrong Go version")
        def g(label, *args, wanted=0):
            return run(label, [git, "--no-replace-objects", "-c", "credential.helper=", *args],
                       upstream, net_git, wanted).stdout
        stage("original-source")
        g("git-init", "init", "--quiet")
        g("git-fetch", "fetch", "--depth=1", "--no-tags", "https://github.com/cpuguy83/go-md2man.git", COMMIT)
        g("git-checkout", "checkout", "--detach", COMMIT)
        need(g("git-head", "rev-parse", "HEAD").decode().strip() == COMMIT, "wrong original Git commit")
        need(g("git-root-tree", "rev-parse", "HEAD^{tree}").decode().strip() == TREE, "wrong original tree")
        commit_raw = g("git-commit-object", "cat-file", "commit", COMMIT)
        need(git_hash("commit", commit_raw) == COMMIT and commit_raw.startswith(f"tree {TREE}\n".encode()),
             "wrong original commit object")
        tracked = g("git-inventory", "ls-tree", "-r", "-t", "-z", "HEAD")
        file_rows = {}
        tree_rows = {}
        for item in tracked.split(b"\0"):
            if not item:
                continue
            meta, name = item.split(b"\t", 1)
            mode, kind, oid = meta.decode().split()
            name = name.decode("utf-8")
            need(name and not name.startswith("/") and ".." not in Path(name).parts, "unexpected original tree path")
            if kind == "tree":
                tree_rows[name] = oid
                continue
            need(kind == "blob" and mode in {"100644", "100755"}, f"unsupported original tracked object {name}")
            raw = read_regular(upstream / name, upstream)
            need(git_hash("blob", raw) == oid, f"Git blob differs: {name}")
            file_rows[name] = {"git_blob": oid, "sha256": sha(raw), "bytes": len(raw), "mode": mode}
        for name, oid in PINNED.items():
            need(file_rows.get(name, {}).get("git_blob") == oid, f"frozen original source missing: {name}")
        tree_rows["."] = TREE
        for i, (name, oid) in enumerate(sorted(tree_rows.items())):
            raw = g(f"git-tree-{i:03d}", "cat-file", "tree", oid)
            need(git_hash("tree", raw) == oid, f"Git tree differs: {name}")
        save_json(evidence / "original-tracked.json", {"files": file_rows, "trees": tree_rows})
        # Retain actual original bytes and original MIT license, independently from worktree.
        g("git-archive", "archive", "--format=tar", COMMIT)
        need(g("git-clean-before", "status", "--porcelain", "--untracked-files=all") == b"", "dirty source")
        original_sum = (upstream / "go.sum").read_bytes()
        need(original_sum == (f"{DEP} {VERSION} {SUM}\n{DEP} {VERSION}/go.mod {MODSUM}\n").encode(),
             "unexpected dependency roster")
        stage("one-pinned-module")
        download_env = dict(go_env, GOPROXY="https://proxy.golang.org")
        dl = run("module-download", [go, "mod", "download", "-json", f"{DEP}@{VERSION}"],
                 upstream, download_env, 0, limit=120)
        dep = json.loads(dl.stdout)
        need(dep.get("Path") == DEP and dep.get("Version") == VERSION and
             dep.get("Sum") == SUM and dep.get("GoModSum") == MODSUM and not dep.get("Error"),
             "different downloaded dependency identity")
        zraw = read_regular(Path(dep["Zip"]), cache)
        mraw = read_regular(Path(dep["GoMod"]), cache)
        (evidence / "blackfriday-source.zip").write_bytes(zraw)
        (evidence / "blackfriday.go.mod").write_bytes(mraw)
        dep_root = Path(dep["Dir"])
        need(dep_root.resolve(strict=True) == dep_root and dep_root.is_relative_to(cache), "different dep cache directory")
        prefix = f"{DEP}@{VERSION}/"
        archive = {}
        with zipfile.ZipFile(io.BytesIO(zraw)) as z:
            for f in z.infolist():
                need(not f.is_dir() and f.filename.startswith(prefix), "unexpected archive member")
                name = f.filename[len(prefix):]
                need(name and not name.startswith("/") and ".." not in Path(name).parts and name not in archive,
                     "invalid archive path")
                body = z.read(f)
                need(read_regular(dep_root / name, dep_root) == body, f"dependency extract mismatch {name}")
                archive[name] = {"sha256": sha(body), "bytes": len(body)}
            need(z.read(prefix + "go.mod") == mraw, "different original module manifest")
        save_json(evidence / "dependency-members.json", archive)
        run("module-verify", [go, "mod", "verify"], upstream, go_env, 0)
        need((upstream / "go.sum").read_bytes() == original_sum, "go.sum changed during dependency acquisition")
        stage("actual-package-selection")
        run("go-env", [go, "env", "-json", "GOVERSION", "GOOS", "GOARCH", "GOAMD64", "CGO_ENABLED",
                       "GOENV", "GOMODCACHE", "GOPROXY", "GODEBUG"], upstream, go_env, 0)
        listed = run("go-list", [go, "list", "-mod=readonly", "-deps", "-export", "-compiled", "-json", "."],
                     upstream, go_env, 0, limit=180)
        rows = parse_stream(listed.stdout)
        need(rows and all(not r.get("Error") and not r.get("DepsErrors") and not r.get("Incomplete") for r in rows),
             "incomplete actual original Go package graph")
        selected = {}
        for row in rows:
            if row.get("Standard") and row.get("Goroot"):
                continue
            path = row["ImportPath"]
            owner = row.get("Module", {})
            need(path not in selected and not owner.get("Replace"), f"unexpected package identity {path}")
            if owner.get("Main"):
                need(owner["Path"] == MODULE, f"different actual main module {path}")
                source_root, roster = upstream, file_rows
            else:
                # Go-list fields can be absent for an older module. The exact downloaded
                # archive and original go.sum already authenticate these bytes independently.
                # Preserve the actual metadata as-is so any compiler-specific refusal is observed,
                # rather than imposing the compiler's narrower admission policy in the oracle.
                need(owner.get("Path") == DEP and owner.get("Version") == VERSION and
                     owner.get("Sum", "") in {"", SUM} and owner.get("GoModSum", "") in {"", MODSUM} and
                     owner.get("Dir") == str(dep_root), f"unapproved dependency {path}")
                source_root, roster = dep_root, archive
            current = []
            for file in row.get("GoFiles", []):
                physical = Path(row["Dir"]) / file
                raw = read_regular(physical, source_root)
                rel = physical.relative_to(source_root).as_posix()
                need(rel in roster and roster[rel]["sha256"] == sha(raw), f"unbound original selected file {path}/{rel}")
                current.append({"path": rel, "sha256": sha(raw)})
            need(current, f"missing actual source for {path}")
            selected[path] = {"owner": owner["Path"], "source": current, "GoVersion": owner.get("GoVersion"),
                              "DefaultGODEBUG": row.get("DefaultGODEBUG", ""), "Imports": row.get("Imports", []),
                              "Module": owner}
        need(set(selected) == {MODULE, MODULE + "/md2man", DEP}, "selected original command graph differed")
        save_json(evidence / "selected-original.json", selected)
        need(g("git-clean-selection", "status", "--porcelain", "--untracked-files=all") == b"", "source changed during selection")
        stage("native")
        native = root / "native-md2man"
        run("native-build", [go, "build", "-mod=readonly", "-trimpath", "-buildvcs=false", "-o", native, "."],
            upstream, go_env, 0, limit=180)
        (evidence / "sample-stdin.md").write_bytes(STDIN)
        (evidence / "sample-file.md").write_bytes(FILE)
        def jobs(kind, exe):
            stdin = run(kind + "-stdin", [exe], empty, bare_env, 0, data=STDIN)
            in_path, out_path = root / (kind + "-input.md"), root / (kind + "-output.roff")
            need(not in_path.exists() and not out_path.exists(), "expected fresh file workload")
            in_path.write_bytes(FILE)
            file = run(kind + "-file", [exe, "-in", in_path, "-out", out_path], empty, bare_env, 0)
            need(out_path.is_file(), f"{kind} missing actual output file")
            raw = out_path.read_bytes()
            need(stdin.stdout and raw, f"{kind} empty actual roff output")
            (evidence / (kind + "-file-output.roff")).write_bytes(raw)
            return stdin.stdout, stdin.stderr, file.stdout, file.stderr, raw
        oracle = jobs("native", native)
        need(not oracle[1] and not oracle[2] and not oracle[3], "native normal jobs unexpectedly wrote diagnostics/stdout")
        if required:
            stage("original-suites")
            state["suites"] = suites["qualify"](
                cli, state["compiler_sha256"], evidence / "suites", upstream, file_rows,
                dep_root, archive, cache, selected, go, parse_stream)
            # Run before the temporary compiler and dependency tree disappear,
            # including when the command times out or fails a parity assertion.
            def finalize_suites(exc_type, error, traceback):
                report = state["suites"]
                try:
                    suites["recheck"](report, evidence / "suites", dep_root, archive)
                    save_json(evidence / "suites/result.json", report)
                    save_json(evidence / "result.json", state)
                except Exception as failure:
                    if error is None:
                        raise
                    error.add_note(f"Suite revalidation failed: {failure}")

            checks.push(finalize_suites)
            save_json(evidence / "result.json", state)
        def finish(measurement):
            checks.close()
            if required:
                report = state["suites"]
                print("ORIGINAL_SUITES", report["status"])
            stage(measurement)
            return int(required and state["suites"]["status"] != "passed")

        stage("actual-translation")
        crate = root / "rust-crate"
        lib["verify_tools"](identity)
        tr = run("translate", [cli, "translate", "--backend", "typed-ir", "--source", upstream,
                               "--package", ".", "--tests", "omit", "--postprocess", "none", "--out", crate],
                 root, go_env, limit=180)
        lib["verify_tools"](identity)
        need(g("git-clean-after", "status", "--porcelain", "--untracked-files=all") == b"", "original source changed")
        if tr.returncode != 0:
            need(tr.returncode == 2 and not tr.stdout and not crate.exists(), "unexpected or non-atomic compiler failure")
            refusal = json.loads(tr.stderr)
            need(isinstance(refusal, dict) and refusal.get("code") and refusal.get("detail"),
                 "no explicit compiler diagnostic")
            state["translation_refusal"] = refusal
            state["application_parity"] = False
            print("MEASURED_TRANSLATION_REFUSAL", json.dumps(refusal, sort_keys=True))
            return finish("measured-explicit-translation-refusal")
        need(crate.is_dir() and not tr.stderr, "unexpected successful translator output")
        source_manifest = read_regular(crate / "go2rust-manifest.json", crate)
        (evidence / "generated-manifest.json").write_bytes(source_manifest)
        manifest = json.loads(source_manifest)
        expected_go = {}
        for path, owner in selected.items():
            for leaf in owner["source"]:
                logical = leaf["path"] if owner["owner"] == MODULE else f"@modules/{DEP}@{VERSION}/" + leaf["path"]
                expected_go[logical] = (path, leaf["sha256"])
        mapped = {}
        for f in manifest["files"]:
            logical = f["go"]
            need(logical in expected_go and logical not in mapped, "wrong generated original mapping")
            package, digest = expected_go[logical]
            rust = "src/go/" + logical.removesuffix(".go") + ".rs"
            need(f["rust"] == rust and f["package"] == package and f["sha256"] == digest and
                 f["role"] == "production", f"wrong physical Rust counterpart: {logical}")
            read_regular(crate / rust, crate)
            mapped[logical] = rust
        need(set(mapped) == set(expected_go), "missing compiled original counterparts")
        # Only current dependency-free ordinary typed-IR crates are qualified by
        # this isolated Cargo runner. Nothing is fetched for Rust.
        need((crate / "Cargo.toml").read_text() == '[package]\nname = "go2rust-output"\nversion = "0.0.0"\nedition = "2021"\npublish = false\n',
             "unexpected Rust dependency/build topology")
        need((crate / "Cargo.lock").read_text() == '# Generated by go2rust.\nversion = 4\n\n[[package]]\nname = "go2rust-output"\nversion = "0.0.0"\n',
             "unexpected Rust lock topology")
        for ancestor in [crate, *crate.parents]:
            need(not (ancestor / ".cargo").exists(), "unexpected Cargo ancestor config")
        retained = evidence / "translated-crate"
        retained.mkdir()
        generated = {}
        rust_leaves = []
        for p in sorted(crate.rglob("*")):
            rel = p.relative_to(crate).as_posix()
            need(not p.is_symlink() and p.resolve(strict=True) == p, f"noncanonical generated input {rel}")
            if p.is_dir():
                need(rel == "src" or rel.startswith("src/"), f"unexpected generated directory {rel}")
                continue
            body = read_regular(p, crate)
            if rel.startswith("src/"):
                need(rel.endswith(".rs") and not any(c in rel for c in " \t\r\n\\:"), f"unexpected Rust input {rel}")
                rust_leaves.append(rel)
            else:
                need("/" not in rel and (rel in {"Cargo.toml", "Cargo.lock", "LICENSE-Go", "PATENTS-Go"} or
                     rel.startswith("go2rust-") and rel.endswith(".json")), f"unexpected generated root input {rel}")
            target = retained / rel
            target.parent.mkdir(parents=True, exist_ok=True)
            target.write_bytes(body)
            generated[rel] = {"sha256": sha(body), "bytes": len(body)}
        rust_leaves.sort()
        need(set(mapped.values()).issubset(rust_leaves) and "src/main.rs" in rust_leaves, "missing Rust source leaf")
        save_json(evidence / "generated-inventory.json", generated)
        native.unlink()
        upstream.rename(root / "detached-source")
        cache.rename(root / "detached-cache")
        dep_root = root / "detached-cache" / dep_root.relative_to(cache)
        rustbin = Path(run("rustc-path", [rustup, "which", "rustc"], root, go_env, 0).stdout.decode().strip()).parent
        tools, cargo_home = root / "rust-tools", root / "cargo-home"
        tools.mkdir()
        cargo_home.mkdir()
        for name in ("cargo", "rustc", "rustdoc", "cc", "gcc", "as", "ar", "ld"):
            tool = rustbin / name if name in {"cargo", "rustc", "rustdoc"} else Path(shutil.which(name) or "")
            need(tool.is_absolute() and tool.is_file(), f"missing Rust build tool {name}")
            (tools / name).symlink_to(tool.resolve())
        need(not (tools / "go").exists(), "Go absent check failed")
        rust_env = {"PATH": str(tools), "HOME": str(home), "CARGO_HOME": str(cargo_home),
                    "LANG": "C", "CARGO_BUILD_JOBS": "1", "CARGO_NET_OFFLINE": "true", "CARGO_INCREMENTAL": "0"}
        rust_version = run("rustc-version", [tools / "rustc", "-vV"], root, rust_env, 0).stdout
        need(b"release: 1.93.1\n" in rust_version and b"host: x86_64-unknown-linux-gnu\n" in rust_version, "wrong Rust toolchain")
        stage("actual-rust-qualification")
        for profile in ("debug", "release"):
            target = root / ("target-" + profile)
            args = [tools / "cargo", "build", "--offline", "--locked", "--target-dir", target, "--message-format=json"]
            if profile == "release":
                args.append("--release")
            rust = run(profile + "-cargo", args, crate, rust_env, limit=180)
            if rust.returncode != 0:
                state["application_parity"] = False
                return finish("measured-rust-compile-failure")
            msgs = [json.loads(line) for line in rust.stdout.splitlines()]
            exes = [Path(m["executable"]) for m in msgs if m.get("reason") == "compiler-artifact" and m.get("executable")]
            need(len(exes) == 1 and exes[0].parent == target / profile, "unexpected actual Rust executable")
            got = jobs(profile, exes[0])
            need(got == oracle, f"different actual native/Rust outcomes: {profile}")
            deps = list((target / profile / "deps").glob("go2rust_output-*.d"))
            need(len(deps) == 1, "missing actual Rust dependency file")
            depraw = deps[0].read_bytes()
            (evidence / (profile + "-rustc-dep-info")).write_bytes(depraw)
            left, sep, right = depraw.splitlines()[0].partition(b": ")
            need(sep and Path(left.decode()) == deps[0], "unexpected first Rust dependency target")
            actual_leaves = []
            for n in right.decode().split():
                p = Path(n)
                actual_leaves.append(p.relative_to(crate).as_posix() if p.is_absolute() else n)
            need(sorted(actual_leaves) == rust_leaves, "different linked original counterpart inventory")
        state["application_parity"] = True
        print("MEASURED_NATIVE_RUST_PARITY")
        return finish("measured-native-rust-parity")

if __name__ == "__main__":
    sys.exit(main())
