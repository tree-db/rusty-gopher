#!/usr/bin/env python3
"""Pin the real gojq app, run its original safe CLI suite, and capture Go2Rust's first result."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import signal
import stat
import subprocess
import sys
import tempfile
import time

DONOR = "f4c2cfe4c7ef54436cc791250bc66cf33dc44c7b"
TREE = "3b476c5550aa956cbf63fcdca58a849c01fa45bb"
CORE = "https://proxy.golang.org"
PKG = "github.com/itchyny/gojq"
QUERY = "{active: ([.events[] | select(.active)] | length), total: ([.events[] | select(.active) | .count] | add)}"
ROOTS = {"TestCliRun", "TestGetLineByOffset", "TestGetLineByLine"}
CLOSED_INIT_BRANCH = "coverage/gojq-integrated-closed-init"
PINS = {
    "LICENSE": "fe59004071d7bc2ad7bfc13e323d43206e3d0a59",
    "go.mod": "1f8fb609e8a5cdca6539f348b9ad6509df70f8e1",
    "go.sum": "011a7fd5d25d3852eb2170e66c2db8ed64faab0e",
    "cli/test.yaml": "e05fdc6159eb8ff28cb203e0ec2a72228fc2b6cc",
}
CAPTURE_LIMIT = 4 * 1024 * 1024

if not __debug__:
    raise SystemExit("baseline requires assertions")


def sha(data):
    return hashlib.sha256(data).hexdigest()


def blob(data):
    return hashlib.sha1(f"blob {len(data)}\0".encode() + data).hexdigest()


def put(evidence, path, raw):
    with (evidence / path).open("xb") as handle:
        handle.write(raw)


def record(evidence, path, obj):
    put(evidence, path, (json.dumps(obj, indent=2, sort_keys=True) + "\n").encode())


def digest(path):
    with path.open("rb") as handle:
        return hashlib.file_digest(handle, "sha256").hexdigest()


def command(label, argv, cwd, env, work, evidence, *, limit=CAPTURE_LIMIT,
            timeout=90, input_bytes=None, measure_rss=False):
    # All file handles belong to this private check, never to the source/module
    # tree. Publish bounded leading streams and the original status even on a
    # timeout or if an unexpectedly large build log requires rejection.
    out = work / (label + ".out")
    err = work / (label + ".err")
    rss = work / (label + ".time")
    args = [os.fspath(a) for a in argv]
    native_time = Path("/usr/bin/time")
    if measure_rss and native_time.is_file():
        args = [str(native_time), "-f", "%M", "-o", str(rss), *args]
    else:
        measure_rss = False
    start = time.monotonic_ns()
    with out.open("xb") as stdout, err.open("xb") as stderr:
        stdin = subprocess.DEVNULL if input_bytes is None else subprocess.PIPE
        with subprocess.Popen(args, cwd=cwd, env=env, stdin=stdin, stdout=stdout, stderr=stderr,
                              start_new_session=True) as result:
            try:
                result.communicate(input=input_bytes, timeout=timeout)
                status = result.returncode
            except subprocess.TimeoutExpired:
                # Includes the compiler/test behind Go or the timing wrapper.
                # Stop the group's writers before capturing the receipt.
                try:
                    os.killpg(result.pid, signal.SIGKILL)
                except ProcessLookupError:
                    pass  # The whole process group already exited.
                result.wait()
                status = 124
    elapsed = time.monotonic_ns() - start
    values, sizes = [], []
    for extension, path in (("stdout", out), ("stderr", err)):
        size = path.stat().st_size
        sizes.append(size)
        with path.open("rb") as fd:
            raw = fd.read(limit)
        put(evidence, label + "." + extension, raw)
        values.append(raw)
    rss_value = None
    if measure_rss and rss.is_file():
        with rss.open("rb") as handle:
            content = handle.read(256).splitlines()
        if content and content[-1].isdigit():
            rss_value = int(content[-1])
    record(evidence, label + ".receipt.json", {
        "exit_status": status, "stdout_bytes": sizes[0], "stderr_bytes": sizes[1],
        "elapsed_nanoseconds": elapsed, "peak_rss_kib": rss_value,
        "captured_stdout_sha256": sha(values[0]), "captured_stderr_sha256": sha(values[1]),
        "truncated": max(sizes) > limit,
    })
    assert max(sizes) <= limit, label + ": exceeds raw stream limit"
    return status, *values


def success(result, label):
    rc, out, err = result
    assert rc == 0, (label, rc)
    return out, err


def translation_result(label, result, output, *, closed_init_library=False):
    """Distinguish the compiler's source-backed refusal from broken input setup."""
    rc, stdout, stderr = result
    if rc == 0:
        assert output.is_dir() and not output.is_symlink(), label
        return {"exit_status": rc, "state": "emitted-not-Rust-qualified",
                "first_diagnostic": stderr.decode(errors="replace").splitlines()[:1]}
    if rc != 2 or stdout or os.path.lexists(output):
        raise ValueError(label + ": unexpected translator exit, output, or published tree")

    def unique_object(pairs):
        obj = dict(pairs)
        if len(pairs) != len(obj):
            raise ValueError("duplicate diagnostic key")
        return obj

    # Run() writes exactly one JSON Reject to stderr and exits 2. Other
    # commands can also exit 2, but their output is not a feature refusal.
    try:
        if stderr.count(b"\n") != 1 or not stderr.endswith(b"\n"):
            raise ValueError("expected one diagnostic line")
        row = json.loads(stderr.decode("utf-8"), object_pairs_hook=unique_object)
    except ValueError as cause:
        raise ValueError(label + ": expected a structured compiler diagnostic") from cause
    if (type(row) is not dict or set(row) != {"code", "path", "line", "column", "detail"} or
        any(type(row[k]) is not str for k in ("code", "path", "detail")) or
        not row["detail"].strip() or
        any(type(row[k]) is not int for k in ("line", "column"))):
        raise ValueError(label + ": invalid compiler diagnostic shape")

    if (row["code"] in {"unsupported", "closed-package-init"} and
        row["path"] and row["line"] > 0 and row["column"] > 0):
        state = "actual-compiler-refusal"
    elif (closed_init_library and row["code"] == "closed-package-init" and
          row["path"] == "" and row["line"] == row["column"] == 0 and
          row["detail"] == "requires a runnable command; library globals are not admitted"):
        # This intentional request checks the profile's library selection
        # boundary. It says nothing about ability to emit the selected code.
        state = "profile-selection-refusal"
    else:
        raise ValueError(label + ": non-translation diagnostic " + repr(row["code"]))
    return {"exit_status": rc, "state": state, "diagnostic": row,
            "first_diagnostic": stderr.decode("utf-8").splitlines()}


def git(root, env, *argv):
    p = subprocess.run(["git", "--no-replace-objects", *argv], cwd=root, env=env,
                       stdout=subprocess.PIPE, stderr=subprocess.PIPE, timeout=12, check=False)
    assert p.returncode == 0 and not p.stderr and len(p.stdout) < 256 * 1024, argv
    return p.stdout


def authentic_inputs(root, git_env):
    assert git(root, git_env, "rev-parse", "HEAD", "HEAD^{tree}").decode().splitlines() == [DONOR, TREE]
    assert git(root, git_env, "status", "--porcelain", "--untracked-files=all") == b""
    inputs = {}
    for row in git(root, git_env, "ls-tree", "-r", "-z", "HEAD").split(b"\0")[:-1]:
        meta, raw_name = row.split(b"\t", 1)
        mode, typ, oid = meta.decode().split()
        name = raw_name.decode()
        parts = name.split("/")
        assert mode == "100644" and typ == "blob" and all(p not in ("", ".", "..") for p in parts)
        leaf = root.joinpath(*parts)
        snap = leaf.lstat()
        assert leaf.resolve(strict=True) == leaf and stat.S_ISREG(snap.st_mode) and snap.st_size <= 1024 * 1024
        raw = leaf.read_bytes()
        assert len(raw) == snap.st_size and blob(raw) == oid and name not in inputs
        inputs[name] = {"git_blob": oid, "sha256": sha(raw), "bytes": len(raw)}
    assert len(inputs) == 101
    assert all(inputs[path]["git_blob"] == oid for path, oid in PINS.items())
    return inputs


def json_records(data):
    decoder = json.JSONDecoder()
    s = data.decode()
    white = re.compile(r"\s*")
    cursor = 0
    while (cursor := white.match(s, cursor).end()) < len(s):
        item, cursor = decoder.raw_decode(s, cursor)
        yield item


def infrastructure(opt):
    donor = opt.donor.resolve(strict=True)
    compiler = opt.compiler.resolve(strict=True)
    evidence = opt.evidence.absolute()
    evidence.mkdir(mode=0o700)
    evidence = evidence.resolve(strict=True)
    repo = Path(__file__).resolve().parents[2]
    assert donor != repo and not donor.is_relative_to(evidence) and not evidence.is_relative_to(donor)
    permitted = ("PATH", "SYSTEMROOT", "TMPDIR", "SSL_CERT_FILE", "SSL_CERT_DIR")
    proc_env = {key: os.environ[key] for key in permitted if key in os.environ}
    proc_env |= dict(GOENV="off", GOTOOLCHAIN="local", GOWORK="off", GOFLAGS="", GOEXPERIMENT="",
                     GOOS="linux", GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0", GOSUMDB="off",
                     GOPROXY="off", GOVCS="*:off", GOTELEMETRY="off", LC_ALL="C", TZ="UTC")
    if opt.compiler_sha256 is not None:
        assert digest(compiler) == opt.compiler_sha256, "compiler digest mismatch"
    rev, tree = git(repo, proc_env, "rev-parse", "HEAD", "HEAD^{tree}").decode().splitlines()
    if os.environ.get("GITHUB_ACTIONS") == "true":
        assert os.environ["GITHUB_SHA"] == rev and compiler == Path(os.environ["RUNNER_TEMP"]) / "gojq-baseline-compiler"
        assert opt.compiler_sha256
        event_name = os.environ["GITHUB_EVENT_NAME"]
        if event_name == "pull_request":
            event = json.loads(Path(os.environ["GITHUB_EVENT_PATH"]).read_bytes())["pull_request"]
            assert event["head"]["repo"]["full_name"] == os.environ["GITHUB_REPOSITORY"]
            assert event["head"]["ref"] in {
                "coverage/gojq-original-baseline", "coverage/gojq-raw-base64", CLOSED_INIT_BRANCH,
            }
            assert opt.closed_package_frontier == (event["head"]["ref"] == CLOSED_INIT_BRANCH)
            # Git's formatted traversal removes parents at a shallow
            # boundary; the verified commit's raw header retains both.
            header = git(repo, proc_env, "cat-file", "commit", rev).split(b"\n\n", 1)[0]
            parents = [p.decode("ascii") for p in re.findall(rb"(?m)^parent ([0-9a-f]{40})$", header)]
            assert parents == [event[k]["sha"] for k in ("base", "head")]
    return donor, compiler, evidence, repo, proc_env, rev, tree


def run_baseline(opt):
    donor, compiler, evidence, repo, env, rev, tree = infrastructure(opt)
    assert not opt.prove_native_process_binding or opt.closed_package_frontier
    if opt.closed_package_frontier:
        assert opt.rust_bin is not None
        closed = runpy.run_path(str(Path(__file__).with_name("verify-closed-init-frontier.py")))
        assert closed["BRANCH"] == CLOSED_INIT_BRANCH
    else:
        assert opt.rust_bin is None
        closed = None
    state = {"compiler_commit": rev, "compiler_tree": tree, "compiler_sha256": digest(compiler),
             "donor_commit": DONOR, "donor_tree": TREE, "milestone_runtime_qualified": False,
             "unsafe_evaluator_suite_executed": False, "phase": "provenance"}
    try:
        original = authentic_inputs(donor, env)
        record(evidence, "upstream-tracked.json", original)
        for label, name in (("upstream-LICENSE", "LICENSE"), ("upstream.go.mod", "go.mod"), ("upstream.go.sum", "go.sum")):
            raw = (donor / name).read_bytes()
            assert sha(raw) == original[name]["sha256"]
            put(evidence, label, raw)
        with tempfile.TemporaryDirectory(prefix="rg-gojq-baseline-") as temp:
            work = Path(temp).resolve()
            for folder in ("home", "tmp", "cache", "modcache", "empty-modules", "job"):
                (work / folder).mkdir(mode=0o700)
            direct = dict(PATH="", HOME=str(work / "home"), TMPDIR=str(work / "tmp"),
                          LC_ALL="C", TERM="dumb", TZ="UTC", NO_COLOR="1")

            def run(label, argv, *, cwd=donor, runner=None, **kwargs):
                return command(label, argv, cwd, go_env if runner is None else runner,
                               work, evidence, **kwargs)

            go_env = env | dict(HOME=str(work / "home"), TMPDIR=str(work / "tmp"),
                                GOTMPDIR=str(work / "tmp"), GOCACHE=str(work / "cache"),
                                GOMODCACHE=str(work / "modcache"), GOMAXPROCS="2")
            version, err = success(run("go-version", ["go", "version"], cwd=repo), "go-version")
            assert version.strip() == b"go version go1.26.3 linux/amd64" and not err
            success(run("compiler-build-info", ["go", "version", "-m", compiler], cwd=repo), "compiler-build-info")

            state["phase"] = "locked-module-acquisition"
            sums = {}
            for line in (donor / "go.sum").read_text().splitlines():
                module, version, h1 = line.split()
                sums[module, version] = h1
            pins = [(module, v) for module, v in sorted(sums) if not v.endswith("/go.mod")]
            assert len(pins) == 9
            acquisition = go_env | {"GOPROXY": CORE}
            found, err = success(run("module-download", ["go", "mod", "download", "-modcacherw", "-json",
                                *(module + "@" + v for module, v in pins)], runner=acquisition), "module-download")
            assert not err
            modules = list(json_records(found))
            assert sorted((m["Path"], m["Version"]) for m in modules) == pins
            for m in modules:
                key = (m["Path"], m["Version"])
                assert "Error" not in m and m["Sum"] == sums[key] and m["GoModSum"] == sums[key[0], key[1] + "/go.mod"]
                assert Path(m["Dir"]).resolve(strict=True).is_relative_to(work / "modcache")
            graph, err = success(run("module-graph", ["go", "list", "-m", "-mod=readonly", "-json", "all"],
                                    runner=acquisition), "module-graph")
            assert not err
            for m in json_records(graph):
                assert ((m.get("Main") and m["Path"] == PKG) or
                        ((m["Path"], m["Version"] + "/go.mod") in sums and not m.get("Replace")))
            assert authentic_inputs(donor, env) == original
            success(run("module-verify", ["go", "mod", "verify"]), "module-verify")

            state["phase"] = "offline-metadata"
            graph, err = success(run("go-deps", ["go", "list", "-deps", "-test", "-json", "-mod=readonly",
                                             ".", "./cli", "./cmd/gojq"], timeout=120), "go-deps")
            assert not err
            packages = list(json_records(graph))
            entries = {p["ImportPath"]: p for p in packages if not p.get("DepOnly") and not p.get("ForTest")}
            assert set(entries) >= {PKG, PKG + "/cli", PKG + "/cmd/gojq"}
            trace_rows = []
            synthetic_test_mains = []
            for package in packages:
                name = package["ImportPath"]
                if package.get("Name") == "main" and name in (PKG + ".test", PKG + "/cli.test", PKG + "/cmd/gojq.test"):
                    assert not package.get("ForTest") and not package.get("TestGoFiles") and not package.get("XTestGoFiles")
                    synthetic_test_mains.append(name)
                    continue
                mod = package.get("Module")
                if not mod:
                    continue
                assert (mod.get("Main") and mod["Path"] == PKG or
                        ((mod["Path"], mod["Version"] + "/go.mod") in sums and not mod.get("Replace")))
                row = {"package": package["ImportPath"], "module": mod["Path"],
                       "version": mod.get("Version"), "files": []}
                directory = Path(package["Dir"]).resolve(strict=True)
                assert directory.is_relative_to(donor) or directory.is_relative_to(work / "modcache")
                for name in sorted(set(package.get("GoFiles", []) + package.get("TestGoFiles", []) +
                                       package.get("XTestGoFiles", []) + package.get("CgoFiles", []) +
                                       package.get("SFiles", []))):
                    assert Path(name).name == name and name not in ("", "..")
                    leaf = directory / name
                    assert leaf.resolve(strict=True) == leaf and leaf.is_file()
                    row["files"].append({"filename": name, "sha256": digest(leaf)})
                trace_rows.append(row)
            record(evidence, "verified-nonstandard-package-files.json",
                   {"packages": trace_rows, "synthetic_test_mains_in_raw_go_list": synthetic_test_mains})

            state["phase"] = "native-original-cli"
            log, err = success(run("go-cli-tests", ["go", "test", "-mod=readonly", "-p=2", "-json", "-count=1", "./cli"],
                                   timeout=180), "go-cli-tests")
            assert not err
            rows = list(json_records(log))
            events = [r for r in rows if r.get("Package") == PKG + "/cli"]
            assert events and not any(x["Action"] in ("fail", "skip") for x in events)
            top_runs = [x["Test"] for x in events if x["Action"] == "run" and "/" not in x["Test"]]
            top_passes = [x["Test"] for x in events if x["Action"] == "pass" and "Test" in x and "/" not in x["Test"]]
            child_runs = [x["Test"] for x in events if x["Action"] == "run" and x["Test"].startswith("TestCliRun/")]
            child_passes = [x["Test"] for x in events if x["Action"] == "pass" and x.get("Test", "").startswith("TestCliRun/")]
            assert len(top_runs) == len(top_passes) == 3 and set(top_runs) == set(top_passes) == ROOTS
            assert len(child_runs) == 816 and len(set(child_runs)) == 816 and sorted(child_runs) == sorted(child_passes)
            record(evidence, "native-original-cli.json", {"complete_cli_suite": True, "roots": top_runs,
                   "authentic_children_run_and_pass": child_runs, "scope": "./cli only, no root evaluator tests"})

            state["phase"] = "native-operational-cli"
            native = work / "gojq-native"
            success(run("go-cli-build", ["go", "build", "-mod=readonly", "-p=2", "-trimpath", "-buildvcs=false",
                                         "-o", native, "./cmd/gojq"], timeout=150, measure_rss=True), "go-cli-build")
            assert native.is_file() and not native.is_symlink()
            file_data = b'{"events":[{"active":true,"count":4},{"active":false,"count":100},{"active":true,"count":5}]}\n'
            stdin_data = b'{"events":[{"active":false,"count":40},{"active":true,"count":7}]}\n'
            job = work / "job"
            local = job / "fresh-file.json"
            local.write_bytes(file_data)
            for key, input_bytes, extra, expected in (
                ("file", None, [local], b'{"active":2,"total":9}\n'),
                ("stdin", stdin_data, [], b'{"active":1,"total":7}\n'),
            ):
                out, err = success(run("go-cli-" + key, [native, "-c", "-L", work / "empty-modules", QUERY, *extra],
                                       cwd=job, runner=direct, input_bytes=input_bytes, timeout=15, limit=16 * 1024,
                                       measure_rss=True), "go-cli-" + key)
                assert not err and out == expected
            if closed is not None:
                closed["native_oracle"](run, native, work, direct, success)
            native.unlink()
            local.unlink()
            record(evidence, "native-jobs.json", {"query": QUERY, "file_input_sha256": sha(file_data),
                   "stdin_input_sha256": sha(stdin_data), "cli_inputs_will_be_new_in_rust_qualification": True,
                   "timing_is_native_baseline_only": True})

            state["phase"] = "actual-translator-results"
            attempts = {}
            state["translator"] = attempts
            for label, selector, selection in (("command", "./cmd/gojq", "omit"), ("cli-suite", "./cli", "unit-examples")):
                output = work / (label + "-rust")
                assert not os.path.lexists(output)
                step = "translate-" + label
                result = run(step, [
                    compiler, "translate", "--source", donor, "--package", selector, "--tests", selection,
                    "--rust-layout", "legacy", "--postprocess", "none", "--out", output,
                ], timeout=120, measure_rss=True)
                attempts[label] = {"selector": selector, "test_mode": selection,
                                   **translation_result(step, result, output)}
            if closed is not None:
                own_packages = (PKG, PKG + "/cli", PKG + "/cmd/gojq")
                expected = {(Path(entries[name]["Dir"]) / filename).resolve(strict=True).relative_to(donor).as_posix()
                            for name in own_packages for filename in entries[name]["GoFiles"]}
                assert "cmd/gojq/main.go" in expected and expected <= set(original)
                state["closed_package_init"] = closed["frontier"](run, compiler, donor, work, evidence,
                    direct, opt.rust_bin.resolve(strict=True), original, expected, globals())
            if opt.prove_native_process_binding:
                state["phase"] = "original-typed-process-binding"
                test = "TestClosedArgvOriginalGoJQRole"
                # Reuse this exact validated module cache, never re-fetch or
                # replace any GoJQ source. This is a compiler types/proof test, not
                # another app binary or a generated Rust execution.
                check_env = go_env | {
                    "RUSTY_GOPHER_EAGER_GOJQ_SOURCE": str(donor),
                    "GOPROXY": "off",
                    "GOSUMDB": "off",
                }
                log, err = success(run("original-typed-process-binding", [
                    "go", "test", "-mod=readonly", "-p=2", "-count=1", "-json",
                    "-tags=gojq_original_argv_qualification", "-timeout=70s",
                    "-run", "^" + test + "$", "./internal/compiler",
                ], cwd=repo, runner=check_env, timeout=130, limit=64 * 1024, measure_rss=True),
                    "original-typed-process-binding")
                assert not err
                test_events = [row for row in json_records(log)
                               if row.get("Package") == "example.invalid/go2rust/internal/compiler"]
                decisions = [(row.get("Test"), row.get("Action")) for row in test_events
                             if row.get("Action") in {"run", "pass", "fail", "skip"}]
                assert decisions == [(test, "run"), (test, "pass"), (None, "pass")]
                assert any(row.get("Test") == test and row.get("Action") == "output" and
                           "four exact os sites in one physical binding" in row.get("Output", "")
                           for row in test_events)
                summary = {
                    "status": "typed-original-process-binding-only",
                    "go_test": test,
                    "rust_application_qualified": False,
                    "original_argv_capacity_observed": False,
                    "borrowed_fields": ["inStream", "outStream", "errStream"],
                    "scope": "actual selected ./cmd/gojq, compiler-local typed ownership test",
                    "role_sources": {name: original[name] for name in
                                     ("cmd/gojq/main.go", "cli/run.go", "cli/cli.go", "cli/flags.go")},
                }
                record(evidence, "original-typed-process-binding.json", summary)
                state["typed_process_binding"] = summary
        assert authentic_inputs(donor, env) == original and digest(compiler) == state["compiler_sha256"]
        state["phase"] = "baseline-complete-not-Rust-qualified"
        print(json.dumps({"phase": state["phase"], "translator": attempts}, sort_keys=True))
    finally:
        record(evidence, "baseline.json", state)


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--donor", type=Path, required=True)
    p.add_argument("--compiler", type=Path, required=True)
    p.add_argument("--compiler-sha256")
    p.add_argument("--evidence", type=Path, required=True)
    p.add_argument("--closed-package-frontier", action="store_true")
    p.add_argument("--prove-native-process-binding", action="store_true")
    p.add_argument("--rust-bin", type=Path)
    run_baseline(p.parse_args())


if __name__ == "__main__":
    main()
