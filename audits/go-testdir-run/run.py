#!/usr/bin/env python3
"""Replay a fixed cohort of unchanged official Go testdir plain run cases."""
import argparse
import collections
import concurrent.futures
import hashlib
import json
import os
from pathlib import Path
import re
import secrets
import shutil
import subprocess
import tempfile

def sha(b):
    return hashlib.sha256(b).hexdigest()

def canonical(data):
    # The pinned testdir checkExpectedOutput only normalizes CRLF in actual output.
    return data.replace(b"\r\n", b"\n")

def run(cmd, cwd, env, combine=False, timeout=90):
    cmd = [str(p) for p in cmd]
    return subprocess.run(cmd, cwd=cwd, env=env, stdout=subprocess.PIPE,
                          stderr=subprocess.STDOUT if combine else subprocess.PIPE,
                          timeout=timeout, check=False)

def checked(cmd, cwd, env, combine=False, timeout=90):
    p = run(cmd, cwd, env, combine, timeout)
    if p.returncode:
        raise RuntimeError(f"{cmd!r} -> {p.returncode}\n{p.stdout.decode(errors='replace')}\n"
                           + (p.stderr or b"").decode(errors="replace"))
    return p.stdout

def write_proc(d, label, p):
    (d / (label + ".stdout")).write_bytes(p.stdout)
    if p.stderr is not None:
        (d / (label + ".stderr")).write_bytes(p.stderr)
    (d / (label + ".status")).write_text(str(p.returncode) + "\n")

def run_recorded(d, label, *args, **kwargs):
    try:
        proc = run(*args, **kwargs)
    except subprocess.TimeoutExpired as exc:
        (d / (label + ".stdout")).write_bytes(exc.stdout or b"")
        (d / (label + ".stderr")).write_bytes(exc.stderr or b"")
        (d / (label + ".status")).write_text("timeout\n")
        return None
    write_proc(d, label, proc)
    return proc

def code_probe_message(proc, probe, mapped, nonce, line, bin_name):
    """One exact nonce diagnostic in the compiled mapped file and binary target."""
    if proc.returncode == 0:
        return False  # e.g. include_str! / include_bytes! instead of Rust code
    matches = []
    for raw in proc.stdout.splitlines():
        event = json.loads(raw)
        if event.get("reason") != "compiler-message":
            continue
        diag = event["message"]
        if (diag.get("level") == "error" and diag.get("message") == nonce
                and event.get("manifest_path") == str(probe / "Cargo.toml")
                and event["target"]["name"] == bin_name and "bin" in event["target"]["kind"]):
            matches.extend(span for span in diag["spans"] if span["is_primary"]
                           and (probe / span["file_name"]).resolve() == mapped
                           and span["line_start"] == line and span["line_end"] == line)
    return len(matches) == 1

def probe_compiled_rust_source(d, profile, gen, mapped, executable, w, rustenv, opt):
    # Keep original binary/source bytes for all runtime receipts. A nonce is
    # chosen only after the generated tree is frozen and validated.
    probe = Path(tempfile.mkdtemp(prefix=f"probe-src-{profile}-", dir=w))
    shutil.copytree(gen, probe, dirs_exist_ok=True)
    probe_leaf = probe / mapped.relative_to(gen)
    raw = probe_leaf.read_bytes()
    line = raw.count(b"\n") + 2
    nonce = "rg-compiled-leaf-" + secrets.token_hex(16)
    probe_leaf.write_bytes(raw + b'\ncompile_error!("' + nonce.encode() + b'");\n')
    target = Path(tempfile.mkdtemp(prefix=f"probe-target-{profile}-", dir=w))
    p = run_recorded(d, profile + "-code-probe",
                     ["cargo", "build", "--offline", "--locked", "--message-format=json",
                      "--target-dir", target, *opt], probe, rustenv)
    if p is None:
        return "timeout", None
    try:
        if code_probe_message(p, probe, probe_leaf.resolve(), nonce, line, executable.name):
            return "proved", sha(p.stdout)
    except (OSError, ValueError, KeyError, TypeError):
        pass
    return "unproven", None

COHORT_SIZES = {"cohort.json": (26, 5), "supplement.json": (6, 0)}
TESTDIR_PACKAGE = "cmd/internal/testdir"

def partition_manifest(manifest, filename):
    if (not isinstance(manifest, dict) or manifest.get("schema") != "rusty-gopher-go-testdir-cohort/v1"
            or not isinstance(manifest.get("cases"), list)):
        raise ValueError("malformed cohort manifest")
    groups = {"selected": [], "holdout": []}
    seen = set()
    for row in manifest["cases"]:
        if not isinstance(row, dict):
            raise ValueError("malformed cohort row")
        name, role = row.get("name"), row.get("role")
        if not isinstance(name, str) or not re.fullmatch(r"[a-zA-Z0-9_]+\.go", name):
            raise ValueError(f"not a top-level Go source: {name}")
        if role not in ("selected", "holdout"):
            raise ValueError(f"unknown cohort role: {name}: {role}")
        if name in seen:
            raise ValueError(f"duplicate cohort source: {name}")
        if row.get("directive") != "run":
            raise ValueError(f"non-plain-run cohort row: {name}")
        seen.add(name)
        groups[role].append(row)
    selected, holdout = groups["selected"], groups["holdout"]
    expected_sizes = COHORT_SIZES.get(filename)
    if not selected or expected_sizes is not None and (len(selected), len(holdout)) != expected_sizes:
        raise ValueError(f"unexpected cohort sizes: {len(selected)} selected, {len(holdout)} holdout")
    return selected, holdout

def assert_official_admission(logs, names):
    """Admit exactly one successful pinned testdir invocation, not a union of passes."""
    expected = {"Test", *("Test/" + name for name in names)}
    active, passed = set(), set()
    package_started = package_passed = False
    for line in logs.splitlines():
        event = json.loads(line)
        if not isinstance(event, dict) or event.get("Package") != TESTDIR_PACKAGE or package_passed:
            raise ValueError("unexpected testdir event or event after package pass")
        action, test = event.get("Action"), event.get("Test")
        if not isinstance(action, str) or test is not None and not isinstance(test, str):
            raise ValueError("malformed testdir event")
        if test is None and action == "start" and not package_started:
            package_started = True
            continue
        if not package_started:
            raise ValueError("missing testdir package start")
        if test is None and action == "pass":
            if active or passed != expected:
                raise ValueError("testdir package passed without exactly the selected successful tests")
            package_passed = True
        elif action == "output" and (test is None or test in active):
            continue
        elif action == "run" and test in expected and test not in active and test not in passed:
            if test != "Test" and "Test" not in active:
                raise ValueError("testdir subtest started outside the parent test")
            active.add(test)
        elif action in ("pause", "cont") and test in active:
            continue
        elif action == "pass" and test in active:
            if test == "Test" and (active != {"Test"} or passed != expected - {"Test"}):
                raise ValueError("testdir parent passed before all selected subtests")
            active.remove(test)
            passed.add(test)
        else:
            raise ValueError(f"unexpected or conflicting testdir event: {action!r}, {test!r}")
    if not package_passed:
        raise ValueError("missing terminal testdir package success")

def verify_source(root, row):
    name = row["name"]
    p = root / "test" / name
    q = p.with_suffix(".out")
    s = p.read_bytes()
    if not s.startswith(b"// run\n") or sha(s) != row["sha256"]:
        raise SystemExit(f"source pin or exact plain run directive mismatch: {name}")
    if re.search(rb"(?m)^//(?:go:build| \+build) ", s):
        raise SystemExit(f"build constraints unsupported by this cohort: {name}")
    b = q.read_bytes() if q.exists() else None
    if (sha(b) if b is not None else None) != row["output_sha256"]:
        raise SystemExit(f"output pin mismatch: {name}")
    return s, b or b""

def freshly_compiled_rust_binary(log, build_dir, profile, generated, mapped):
    """Tie a mapped source to the exact fresh Cargo binary's rustc dependency rule."""
    binaries = []
    for line in log:
        row = json.loads(line)
        if row.get("reason") == "compiler-artifact" and row.get("executable") and "bin" in row["target"]["kind"]:
            binaries.append(row)
    artifact, = binaries
    binary = Path(artifact["executable"])
    target = artifact["target"]
    if (artifact.get("fresh") is not False or binary.parent != build_dir / profile
            or binary.name != target["name"] or binary.is_symlink() or not binary.is_file()
            or artifact.get("manifest_path") != str(generated / "Cargo.toml")):
        raise ValueError("expected one fresh executable from this generated Cargo crate and profile")

    # Pinned Linux Cargo hardlinks the exact rustc executable from deps/ to
    # the top-level binary reported above. Use its inode, not a glob-selected
    # .d from a different Cargo target or old fingerprint.
    crate = target["name"].replace("-", "_")
    deps = binary.parent / "deps"
    if deps.is_symlink():
        raise ValueError("Rust dependency directory is a symlink")
    linked, = [p for p in deps.iterdir()
               if re.fullmatch(re.escape(crate) + r"-[0-9a-f]+", p.name)
               and not p.is_symlink() and p.is_file() and p.samefile(binary)]
    dep_info = linked.with_suffix(".d")
    if dep_info.is_symlink() or not dep_info.is_file():
        raise ValueError("missing rustc dep-info for the exact executable")
    raw = dep_info.read_bytes()
    target_rule = str(linked).replace("\\", "\\\\").replace(" ", "\\ ") + ": "
    sources = [line[len(target_rule):] for line in raw.decode().splitlines() if line.startswith(target_rule)]
    if len(sources) != 1:
        raise ValueError("missing unique rustc executable rule")
    # rustc emits make-escaped paths, typically relative to the Cargo root.
    # Resolve them before comparison: module paths often include ../..
    # because of the compiler's nested #[path] file layout.
    dependencies = set()
    for token in re.findall(r"(?:\\[^\r\n]|[^\\\s])+", sources[0]):
        path = Path(re.sub(r"\\(.)", r"\1", token))
        dependencies.add((generated / path).resolve())
    if mapped.resolve() not in dependencies:
        raise ValueError("mapped Rust source is absent from the exact executable's rustc dep-info")
    return binary, raw

def clean_refusal(proc, generated, name):
    """Only one complete CLI unsupported-language diagnostic is an audit refusal."""
    if proc.returncode != 2 or generated.exists() or generated.is_symlink() or proc.stdout:
        return None
    try:
        diagnostic = json.loads(proc.stderr)
    except (ValueError, TypeError):
        return None
    if (not isinstance(diagnostic, dict) or diagnostic.get("code") != "unsupported"
            or diagnostic.get("path") != name
            or not all(type(diagnostic.get(key)) is int and diagnostic[key] > 0
                       for key in ("line", "column"))
            or not isinstance(diagnostic.get("detail"), str) or not diagnostic["detail"].strip()):
        return None
    return diagnostic

def qualification_failed(results):
    return not results or any(row["status"] not in {"pass", "translator_refused"} for row in results)

def mapped_rust_source(generated, manifest, name, input_sha):
    if not isinstance(manifest, dict) or manifest.get("schema") != "go2rust-manifest/v1":
        return None
    rows = manifest.get("files")
    if (not isinstance(rows, list) or len(rows) != 1 or not isinstance(rows[0], dict)
            or rows[0].get("go") != name or rows[0].get("sha256") != input_sha
            or rows[0].get("package") != "example.invalid/official-go-run-case"
            or rows[0].get("role") != "production"):
        return None
    mapped = rows[0].get("rust")
    # The default layout emits the production counterpart under src/ported.
    # A different in-tree Rust file (e.g. the Cargo entrypoint) is not evidence.
    if mapped != (Path("src/ported") / Path(name).with_suffix(".rs")).as_posix():
        return None
    # Classification happens before Cargo: a symlink in any generated path
    # must not reintroduce the original source, oracle, or another tree.
    if generated.is_symlink() or any(p.is_symlink() or p.suffix == ".go" for p in generated.rglob("*")):
        return None
    source = generated / mapped
    return source if source.is_file() else None

def replay_case(row, source, reference, root, compiler, go, rustenv, out):
    name = row["name"]
    d = out / name.removesuffix(".go")
    d.mkdir()
    (d / "official.out").write_bytes(reference)
    result = {"name": name, "role": row["role"], "source_sha256": row["sha256"],
              "official_output_sha256": sha(reference), "official": "pass"}
    with tempfile.TemporaryDirectory(prefix="case-", dir=root) as temp:
        w = Path(temp).resolve()
        src = w / "source"
        src.mkdir()
        original = src / name
        original.write_bytes(source)
        (src / "go.mod").write_text("module example.invalid/official-go-run-case\n\ngo 1.26.3\n")
        g = w / "native-go"
        p = run_recorded(d, "go-build", ["go", "build", "-p", "1", "-trimpath", "-buildvcs=false", "-o", g, original], src, go)
        if p is None:
            return result | {"status": "timeout", "timed_out_stage": "go-build"}
        if p.returncode:
            return result | {"status": "native_go_build_failed"}
        p = run_recorded(d, "go-combined", [g], src, go, combine=True, timeout=15)
        if p is None:
            return result | {"status": "timeout", "timed_out_stage": "go-combined"}
        if p.returncode or canonical(p.stdout) != reference:
            return result | {"status": "native_go_direct_oracle_mismatch"}
        gp = run_recorded(d, "go-split", [g], src, go, timeout=15)
        if gp is None:
            return result | {"status": "timeout", "timed_out_stage": "go-split"}
        if gp.returncode:
            return result | {"status": "native_go_split_execution_failed"}
        g.unlink()  # PATH isolation does not prevent relative-path execution.
        gen = w / "rust"
        p = run_recorded(d, "translate", [compiler, "translate", "--source", src, "--package", ".", "--tests",
                 "omit", "--postprocess", "none", "--out", gen], src, go)
        if p is None:
            return result | {"status": "timeout", "timed_out_stage": "translate"}
        if p.returncode:
            diagnostic = clean_refusal(p, gen, name)
            if diagnostic is not None:
                return result | {"status": "translator_refused", "first_diagnostic": diagnostic}
            return result | {"status": "translator_failure",
                             "first_diagnostic": p.stderr.decode(errors="replace").strip()}
        receipt = gen / "go2rust-manifest.json"
        if gen.is_symlink() or receipt.is_symlink() or not receipt.is_file():
            return result | {"status": "source_mapping_or_purity_failed"}
        manifest_bytes = receipt.read_bytes()
        (d / "go2rust-manifest.json").write_bytes(manifest_bytes)
        mapped = mapped_rust_source(gen, json.loads(manifest_bytes), name, row["sha256"])
        if mapped is None or sha(original.read_bytes()) != row["sha256"]:
            return result | {"status": "source_mapping_or_purity_failed"}
        result["rust_source_sha256"] = sha(mapped.read_bytes())
        result["source_mapping"] = "pass"
        # The generated executable is not allowed access to the original source.
        shutil.rmtree(src)
        profiles = {}
        for profile in ("debug", "release"):
            opt = ["--release"] if profile == "release" else []
            evidence = profiles[profile] = {}
            # Never read dependency evidence copied into the generated crate,
            # an old target tree, or the other Rust profile's cache.
            build_dir = Path(tempfile.mkdtemp(prefix=f"target-{profile}-", dir=w))
            label = profile + "-build"
            p = run_recorded(d, label,
                             ["cargo", "build", "--offline", "--locked", "--message-format=json",
                              "--target-dir", build_dir, *opt], gen, rustenv)
            if p is None:
                evidence.update(status="timeout", timed_out_stage=label)
                continue
            evidence["build_returncode"] = p.returncode
            if p.returncode:
                evidence["status"] = "rust_build_failed"
                continue
            try:
                exe, dep_info = freshly_compiled_rust_binary(
                    p.stdout.decode().splitlines(), build_dir, profile, gen, mapped)
            except (OSError, ValueError, KeyError) as exc:
                evidence.update(status="rust_compiled_source_unproven", diagnostic=str(exc))
                continue
            (d / (profile + ".rustc-dep-info")).write_bytes(dep_info)
            evidence["rustc_dep_info_sha256"] = sha(dep_info)
            proof, proof_hash = probe_compiled_rust_source(d, profile, gen, mapped, exe, w, rustenv, opt)
            evidence["compiled_as_rust"] = proof
            if proof == "timeout":
                evidence.update(status="timeout", timed_out_stage=profile + "-code-probe")
                continue
            if proof != "proved":
                evidence.update(status="rust_compiled_source_unproven",
                                diagnostic="mapped dependency did not raise the exact Rust code probe")
                continue
            evidence["rustc_code_probe_sha256"] = proof_hash
            label = profile + "-combined"
            p = run_recorded(d, label, [exe], gen, rustenv, combine=True, timeout=15)
            if p is None:
                evidence.update(status="timeout", timed_out_stage=label)
                continue
            evidence["combined_returncode"] = p.returncode
            if p.returncode:
                evidence["status"] = "rust_execution_failed"
                continue
            evidence["combined_output_equal"] = canonical(p.stdout) == reference
            if not evidence["combined_output_equal"]:
                evidence["status"] = "rust_combined_output_mismatch"
                continue
            label = profile + "-split"
            p = run_recorded(d, label, [exe], gen, rustenv, timeout=15)
            if p is None:
                evidence.update(status="timeout", timed_out_stage=label)
                continue
            evidence["split_returncode"] = p.returncode
            same_streams = p.stdout == gp.stdout and p.stderr == gp.stderr
            status = ("rust_split_execution_failed" if p.returncode else
                      "pass" if same_streams else "rust_split_output_mismatch")
            evidence.update(status=status, streams_also_equal=same_streams)
        ok = all(p["status"] == "pass" for p in profiles.values())
        return result | {"profiles": profiles, "status": "pass" if ok else "rust_profile_failed"}

def main():
    if not __debug__:
        raise SystemExit("assertions must remain enabled")
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--manifest", type=Path, required=True)
    p.add_argument("--compiler", type=Path, required=True)
    p.add_argument("--compiler-revision", required=True, help="exact externally verified compiler source revision")
    p.add_argument("--out", type=Path, required=True)
    p.add_argument("--jobs", type=int, choices=range(1, 5), default=2)
    a = p.parse_args()
    out = a.out.resolve()
    out.mkdir()
    compiler = a.compiler.resolve(strict=True)
    env = dict(os.environ, GOENV="off", GOWORK="off", GOFLAGS="", GOEXPERIMENT="", GOOS="linux",
               GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0", GOPROXY="off", GOSUMDB="off",
               GOMAXPROCS=str(a.jobs), GOTOOLCHAIN="local")
    for key in ("GODEBUG", "GOCOMPILEDEBUG", "GOGC", "GOMEMLIMIT", "CARGO_TARGET_DIR",
                "CARGO_ENCODED_RUSTFLAGS", "RUSTFLAGS"):
        env.pop(key, None)
    here = Path.cwd()
    v = checked(["go", "version"], here, env).decode().split()
    r = checked(["rustc", "--version"], here, env).decode().split()
    if v[2:] != ["go1.26.3", "linux/amd64"] or r[1] != "1.93.1":
        raise SystemExit("expected Go1.26.3 Linux amd64 and Rust1.93.1")
    goroot = Path(checked(["go", "env", "GOROOT"], here, env).decode().strip()).resolve()
    manifest_bytes = a.manifest.read_bytes()
    m = json.loads(manifest_bytes)
    try:
        selected, holdout = partition_manifest(m, a.manifest.name)
    except ValueError as exc:
        raise SystemExit(str(exc)) from exc
    assert m["version"] == v[2] and m["target"] == v[3]
    assert sha((goroot / "LICENSE").read_bytes()) == m["goroot_license_sha256"]
    assert sha((goroot / "src/cmd/internal/testdir/testdir_test.go").read_bytes()) == m["testdir_harness_sha256"]
    cases = [(row, *verify_source(goroot, row)) for row in selected]
    for row in holdout:
        verify_source(goroot, row)
    (out / "cohort.json").write_bytes(manifest_bytes)
    regex = "^Test$/^(" + "|".join(re.escape(row["name"]) for row in selected) + ")$"
    logs = checked(["go", "test", "-p", "1", "-parallel", str(a.jobs), "-count=1",
                    "-json", "-run", regex, TESTDIR_PACKAGE],
                   goroot / "src", env, timeout=300)
    (out / "official.jsonl").write_bytes(logs)
    try:
        assert_official_admission(logs, [row["name"] for row in selected])
    except ValueError as exc:
        raise SystemExit(f"invalid official Go admission: {exc}") from exc
    sysroot = Path(checked(["rustc", "--print", "sysroot"], here, env).decode().strip()) / "bin"
    with tempfile.TemporaryDirectory(prefix="testdir-", dir=env.get("TMPDIR")) as temp:
        temp = Path(temp)
        tools, home = temp / "tools", temp / "home"
        tools.mkdir()
        home.mkdir()
        for name in ("cargo", "rustc", "rustdoc", "cc", "gcc", "as", "ar", "ld"):
            pth = sysroot / name if name in ("cargo", "rustc", "rustdoc") else shutil.which(name)
            if not pth:
                raise SystemExit(f"missing required tool: {name}")
            (tools / name).symlink_to(pth)
        rustenv = {"HOME": str(home), "PATH": str(tools), "CARGO_HOME": str(home / "cargo"),
                   "CARGO_INCREMENTAL": "0", "CARGO_BUILD_JOBS": "1", "CARGO_PROFILE_DEV_DEBUG": "0",
                   "RUSTFLAGS": "-Awarnings"}
        assert not shutil.which("go", path=rustenv["PATH"])
        def worker(case):
            row, src, expect = case
            try:
                return replay_case(row, src, expect, temp, compiler, env, rustenv, out)
            except subprocess.TimeoutExpired as exc:
                return {"name": row["name"], "official": "pass", "status": "timeout", "diagnostic": str(exc)}
            except (OSError, ValueError, KeyError, RuntimeError) as exc:
                return {"name": row["name"], "official": "pass", "status": "runner_failure", "diagnostic": str(exc)}
        with concurrent.futures.ThreadPoolExecutor(max_workers=a.jobs) as pool:
            results = list(pool.map(worker, cases))
    counts = dict(sorted(collections.Counter(row["status"] for row in results).items()))
    summary = {"go": " ".join(v), "rustc": " ".join(r), "compiler_source_revision": a.compiler_revision,
               "compiler_sha256": sha(compiler.read_bytes()), "official_regex": regex,
               "manifest_sha256": sha(manifest_bytes), "official_log_sha256": sha(logs),
               "top_level_go_files": len(list((goroot / "test").glob("*.go"))),
               "top_level_plain_run": sum(p.read_bytes().startswith(b"// run\n") for p in (goroot / "test").glob("*.go")),
               "selected": len(cases), "unexecuted_holdout": [row["name"] for row in holdout],
               "counts": counts, "results": results}
    (out / "summary.json").write_text(json.dumps(summary, indent=2) + "\n")
    print(json.dumps(counts, sort_keys=True))
    for row in results:
        print(row["name"], row["status"], row.get("first_diagnostic", ""))

    return 1 if qualification_failed(results) else 0

if __name__ == "__main__":
    raise SystemExit(main())
