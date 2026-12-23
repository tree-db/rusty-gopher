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
ALPHA_INPUT = {
    "file": b'{"events":[{"active":true,"count":4},{"active":false,"count":100},{"active":true,"count":5}]}\n',
    "stdin": b'{"events":[{"active":false,"count":40},{"active":true,"count":7}]}\n',
}
ALPHA_OUTPUT = {
    "file": b'{"active":2,"total":9}\n',
    "stdin": b'{"active":1,"total":7}\n',
}
ROOTS = {"TestCliRun", "TestGetLineByOffset", "TestGetLineByLine"}
CLOSED_INIT_BRANCH = "coverage/gojq-integrated-closed-init"
NATIVE_READY = {
    "schema": "gojq-closed-native-owner-frontier/v1",
    "state": "all-owners-prepared",
    "scopes": ["closed-init", "argv-and-stdio", "native-big-int", "ordinary-data", "word-record",
               "retained-callback-packet", "iterator", "live-decoder-and-file", "encoder-writer-and-preview"],
}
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
        row["path"] and row["line"] > 0 and row["column"] >= 0):
        # A physical //line filename:line directive can leave the adjusted
        # column unspecified (zero) while retaining a real source position.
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


def default_translation_attempts(run, compiler, donor, work, *, archive=None):
    attempts = {}
    for label, selector, selection in (
        ("command", "./cmd/gojq", "omit"), ("cli-suite", "./cli", "unit-examples")
    ):
        output = work / (label + "-rust")
        assert not os.path.lexists(output)
        step = "translate-" + label
        result = run(step, [
            compiler, "translate", "--source", donor, "--package", selector, "--tests", selection,
            "--rust-layout", "legacy", "--postprocess", "none", "--out", output,
        ], timeout=120, measure_rss=True, archive=archive)
        attempts[label] = {"selector": selector, "test_mode": selection,
                           **translation_result(step, result, output)}
    return attempts



def explicit_cli_library_attempt(run, compiler, donor, work, evidence, identity):
    """Exercise the explicit library selection even when the owner gate holds."""
    label = "translate-closed-init-integrated-cli-suite"
    output = work / "explicit-integrated-cli-rust"
    assert not os.path.lexists(output)
    result = run(label, [
        compiler, "translate", "--source", donor, "--package", "./cli", "--tests", "unit-examples",
        "--rust-layout", "legacy", "--postprocess", "none", "--closed-package-init", "--out", output,
    ], timeout=120, limit=512 * 1024, measure_rss=True)
    row = translation_result(label, result, output, closed_init_library=True)
    report = dict(identity, profile="explicit-closed-init-library", selector="./cli",
                  test_mode="unit-examples", verified_flag="--closed-package-init",
                  runtime_qualified=False, **row)
    record(evidence, "explicit-closed-init-integrated-cli.json", report)
    return report


def verify_line_only_diagnostic(run, compiler, work, evidence):
    """Regression against the actual adjusted compiler token position."""
    root = work / "line-only-position-source"
    root.mkdir(mode=0o700)
    raw = (b'package main\n\n//line line-only-adjusted.go:37\n'
           b'import "reflect"\n\nfunc main() { _ = reflect.Int }\n')
    (root / "go.mod").write_bytes(b"module example.invalid/line-only-diagnostic\n\ngo 1.26.3\n")
    (root / "main.go").write_bytes(raw)
    put(evidence, "line-only-position.go.source", raw)
    label = "translate-line-only-position"
    output = work / "line-only-position-rust"
    result = run(label, [
        compiler, "translate", "--source", root, "--package", ".", "--tests", "omit",
        "--rust-layout", "legacy", "--postprocess", "none", "--out", output,
    ], cwd=root, timeout=45, limit=16 * 1024)
    row = translation_result(label, result, output)
    assert row["state"] == "actual-compiler-refusal"
    assert row["diagnostic"] == {"code": "unsupported", "path": "line-only-adjusted.go",
                                "line": 37, "column": 0, "detail": "unsupported import reflect"}
    assert (root / "main.go").read_bytes() == raw
    report = dict(row, probe_source_sha256=sha(raw), authored_proof_only=True, runtime_qualified=False)
    record(evidence, "line-only-position.json", report)
    return report



def replay_native_command_baseline(run, work, evidence, direct, repo, closed, *,
                                   exact_heap_command=False, signed_oracle=None):
    native = work / "gojq-native"
    profile_flags = [closed["HEAP_GO_FLAG"]] if exact_heap_command else []
    success(run("go-cli-build", ["go", "build", "-mod=readonly", "-p=2", "-trimpath", "-buildvcs=false",
                                 *profile_flags, "-o", native, "./cmd/gojq"],
                timeout=150, measure_rss=True), "go-cli-build")
    assert native.is_file() and not native.is_symlink()
    if exact_heap_command:
        info, err = success(run("go-heap-command-build-info", ["go", "version", "-m", native], cwd=repo),
                            "matched Go heap reference build")
        want = ("\tbuild\t" + closed["HEAP_GO_FLAG"]).encode()
        assert info.splitlines().count(want) == 1 and not err
    file_data, stdin_data = ALPHA_INPUT["file"], ALPHA_INPUT["stdin"]
    job = work / "job"
    local = job / "fresh-file.json"
    with local.open("xb") as f:
        assert f.write(file_data) == len(file_data)
    cases = {}
    for key, input_bytes, extra, expected in (
        ("file", None, [local], ALPHA_OUTPUT["file"]),
        ("stdin", stdin_data, [], ALPHA_OUTPUT["stdin"]),
    ):
        label = "go-cli-" + key
        out, err = success(run(label, [native, "-c", "-L", work / "empty-modules", QUERY, *extra],
                               cwd=job, runner=direct, input_bytes=input_bytes, timeout=15, limit=16 * 1024,
                               measure_rss=True), label)
        assert not err and out == expected
        cases[key] = {"exit_status": 0, "stdout_sha256": sha(out), "stderr_sha256": sha(err),
                      "raw_capture": label}
    if closed is not None:
        closed["native_oracle"](run, native, work, direct, success)
    signed = None
    if signed_oracle is not None:
        signed = signed_oracle(run, native, work, evidence, direct, globals())
    assert not local.is_symlink() and local.read_bytes() == file_data
    native.unlink()
    local.unlink()
    report = {"query": QUERY, "file_input_sha256": sha(file_data), "stdin_input_sha256": sha(stdin_data),
              "cli_inputs_will_be_new_in_rust_qualification": True, "native_build_flags": profile_flags,
              "timing_is_native_baseline_only": True, "cases": cases, "selector": "./cmd/gojq",
              "profile": closed["HEAP_PROFILE"] if exact_heap_command else "ordinary-native-go",
              "runtime_qualifies_rust": False}
    if signed is not None:
        report["authored_copysign_receipt_sha256"] = signed
    record(evidence, "native-jobs.json", report)
    return report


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
                "coverage/gojq-base64-and-closed-tables",
            }
            assert opt.closed_package_frontier == (event["head"]["ref"] == CLOSED_INIT_BRANCH)
            # Git's formatted traversal removes parents at a shallow
            # boundary; the verified commit's raw header retains both.
            header = git(repo, proc_env, "cat-file", "commit", rev).split(b"\n\n", 1)[0]
            parents = [p.decode("ascii") for p in re.findall(rb"(?m)^parent ([0-9a-f]{40})$", header)]
            assert parents == [event[k]["sha"] for k in ("base", "head")]
        elif event_name == "push":
            event = json.loads(Path(os.environ["GITHUB_EVENT_PATH"]).read_bytes())
            assert event["ref"] == os.environ["GITHUB_REF"] == "refs/heads/main"
            assert event["after"] == rev
        else:
            assert event_name == "workflow_dispatch"
    return donor, compiler, evidence, repo, proc_env, rev, tree


def read_bounded_receipt(path, want, limit):
    absolute = path.absolute()
    assert absolute.resolve(strict=True) == absolute and re.fullmatch(r"[a-f0-9]{64}", want)
    with os.fdopen(os.open(absolute, os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK), "rb") as stream:
        before = os.fstat(stream.fileno())
        assert stat.S_ISREG(before.st_mode) and before.st_nlink == 1 and before.st_size <= limit
        raw = stream.read(limit + 1)
        after = os.fstat(stream.fileno())
    def identity(st):
        return st.st_dev, st.st_ino, st.st_mode, st.st_nlink, st.st_size, st.st_mtime_ns, st.st_ctime_ns

    assert len(raw) == before.st_size and identity(before) == identity(after) and sha(raw) == want
    return json.loads(raw)


def read_native_owner_receipt(path, want, state):
    receipt = read_bounded_receipt(path, want, 64 * 1024)
    identities = ("compiler_commit", "compiler_tree", "compiler_sha256", "donor_commit", "donor_tree")
    for key in identities:
        assert receipt[key] == state[key]
    assert receipt["phase"] == "exact-heap-command-typed-owner-frontier"
    assert receipt["milestone_runtime_qualified"] is False and receipt["native_trial_ready"] is True
    original_cli = receipt["native_original_cli"]
    assert original_cli["complete_cli_suite"] is True and original_cli["children"] == 816
    assert set(original_cli["roots"]) == ROOTS and len(original_cli["roots"]) == 3
    suite = read_bounded_receipt(path.absolute().parent / "native-cli-suite" / "native-original-cli.json",
                                 original_cli["receipt_sha256"], 256 * 1024)
    assert all(suite[key] == state[key] for key in identities)
    assert suite["complete_cli_suite"] is True and sorted(suite["roots"]) == original_cli["roots"]
    assert len(set(suite["authentic_children_run_and_pass"])) == len(suite["authentic_children_run_and_pass"]) == 816
    default = receipt["default_translator"]
    ordinary = read_bounded_receipt(path.absolute().parent / "default-translations" / "default-translations.json",
                                    default["receipt_sha256"], 64 * 1024)
    assert all(ordinary[key] == state[key] for key in identities)
    assert ordinary["profile"] == "ordinary-default" and ordinary["runtime_qualified"] is False
    assert ordinary["attempts"] == default["attempts"]
    assert {key: (item["selector"], item["test_mode"]) for key, item in ordinary["attempts"].items()} == {
        "command": ("./cmd/gojq", "omit"), "cli-suite": ("./cli", "unit-examples")
    }
    binding = receipt["typed_process_binding"]
    assert binding["native_math_big_owned_frontier"]["state"] == "typed-owner-ledger"
    assert binding["native_phase_preflight"] == NATIVE_READY
    return binding


def run_baseline(opt):
    donor, compiler, evidence, repo, env, rev, tree = infrastructure(opt)
    assert not opt.prove_native_process_binding or opt.closed_package_frontier
    assert opt.rust_vendor_seed is None or opt.closed_package_frontier
    assert (opt.typed_owner_receipt is None) == (opt.typed_owner_receipt_sha256 is None)
    assert opt.typed_owner_receipt is None or opt.exact_heap_command
    assert not (opt.typed_owner_frontier and opt.exact_heap_command)
    assert not opt.try_whole_command_on_owner_hold or opt.typed_owner_frontier
    if opt.typed_owner_frontier:
        assert opt.closed_package_frontier and opt.prove_native_process_binding and opt.compiler_sha256
        assert opt.rust_bin is None and opt.rust_vendor_seed is None
    if opt.exact_heap_command:
        assert opt.closed_package_frontier and opt.prove_native_process_binding and opt.compiler_sha256
        assert opt.rust_vendor_seed is not None
    if opt.closed_package_frontier:
        if not opt.typed_owner_frontier:
            assert opt.rust_bin is not None
        closed = runpy.run_path(str(Path(__file__).with_name("verify-closed-init-frontier.py")))
        assert closed["BRANCH"] == CLOSED_INIT_BRANCH
    else:
        assert opt.rust_bin is None
        closed = None
    state = {"compiler_commit": rev, "compiler_tree": tree, "compiler_sha256": digest(compiler),
             "donor_commit": DONOR, "donor_tree": TREE, "milestone_runtime_qualified": False,
             "unsafe_evaluator_suite_executed": False, "phase": "provenance"}
    native_ready = None
    try:
        if opt.typed_owner_receipt is not None:
            native_ready = read_native_owner_receipt(opt.typed_owner_receipt, opt.typed_owner_receipt_sha256, state)
            state["typed_process_binding"] = native_ready
            state["reused_typed_owner_receipt_sha256"] = opt.typed_owner_receipt_sha256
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

            def run(label, argv, *, cwd=donor, runner=None, archive=None, **kwargs):
                return command(label, argv, cwd, go_env if runner is None else runner,
                               work, evidence if archive is None else archive, **kwargs)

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
            test_metadata = [] if opt.exact_heap_command else ["-test"]
            graph, err = success(run("go-deps", ["go", "list", "-deps", *test_metadata, "-json", "-mod=readonly",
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

            def check_original_process_binding():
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
                typed_outputs = [row.get("Output", "") for row in test_events
                                 if row.get("Test") == test and row.get("Action") == "output"]
                for marker in ("four exact os sites in one physical binding",
                               "ORIGINAL_GOJQ_MATH_BIG_TYPED_CENSUS=",
                               "ORIGINAL_GOJQ_MATH_BIG_APPEND_SCRATCH=",
                               "original GoJQ (*env).Next: live receiver cleanup line 25, loop label line 26, all nine typed restart sites",
                               "original GoJQ parseFlags: complete per-iteration owned block, actual line 78 to L and line 155 to S",
                               "checked original GoJQ heterogeneous callback inventory: seven call sites and 19 tail invocations",
                               "fixed-word boxes and six guarded reads, separate retained stack/callback/Iter sites",
                               "checked original GoJQ private [32]any callback window",
                               "checked unchanged GoJQ opcall: sixteen producers, actual immutable label capture",
                               "ORIGINAL_GOJQ_BORROWED_CONSOLE=seven physical parser Printf calls"):
                    assert sum(marker in output for output in typed_outputs) == 1, marker
                marker = "ORIGINAL_GOJQ_MATH_BIG_OWNED_FRONTIER="
                [owner_json] = [output.split(marker, 1)[1].strip() for output in typed_outputs if marker in output]
                owner_frontier = json.loads(owner_json)
                assert owner_frontier["runtime_installed"] is False
                if owner_frontier["state"] == "typed-owner-ledger":
                    assert owner_frontier["calls"] > 0 and owner_frontier["scratch_sinks"] == 2
                else:
                    assert owner_frontier["state"] == "unproved-typed-owner" and owner_frontier["detail"]
                    if "source" in owner_frontier:
                        assert owner_frontier["source"] in original and owner_frontier["line"] > 0 and owner_frontier["column"] > 0
                activation_marker = "ORIGINAL_GOJQ_EXPLICIT_NATIVE_OWNER_READINESS="
                phase_rows = [json.loads(output.split(activation_marker, 1)[1].strip())
                              for output in typed_outputs if activation_marker in output]
                # An owner-specific report is not a whole installed phase.
                # Genuinely complete future startup preparation must supply
                # a separate exact receipt from this same authenticated load.
                assert not phase_rows or phase_rows == [NATIVE_READY]
                phase_preflight = phase_rows[0] if phase_rows else {
                    "state": "blocked",
                    "detail": "complete actual data/VM, Reader/Decoder and Preview owners were not prepared",
                }
                summary = {
                    "status": "typed-original-process-binding-only",
                    "native_math_big_owned_frontier": owner_frontier,
                    "native_phase_preflight": phase_preflight,
                    "go_test": test,
                    "rust_application_qualified": False,
                    "original_argv_capacity_observed": False,
                    "borrowed_fields": ["inStream", "outStream", "errStream"],
                    "scope": "one authenticated actual ./cmd/gojq compiler-local type load; no Rust app was proved here",
                    "library_vm_control": {"original": "execute.go", "receiver_cleanup_line": 25,
                                           "loop_label_line": 26, "typed_restart_count": 9},
                    "stock_math_big_bindings_and_encoder_scratch": "typed only; no production activation",
                    "flag_loop_source_gotos": {"forward_to_L": 78, "backward_to_S": 155},
                    "role_sources": {name: original[name] for name in
                                     ("cmd/gojq/main.go", "cli/run.go", "cli/cli.go", "cli/flags.go", "execute.go")},
                }
                record(evidence, "original-typed-process-binding.json", summary)
                state["typed_process_binding"] = summary
                return summary

            # Keep the authentic original Go baseline before the owner
            # gate. Its separate evidence survives an owner failure or hold.
            if not opt.exact_heap_command:
                state["phase"] = "native-original-cli"
                suite = evidence
                if opt.typed_owner_frontier:
                    suite = evidence / "native-cli-suite"
                    suite.mkdir(mode=0o700)
                log, err = success(run("go-cli-tests", ["go", "test", "-mod=readonly", "-p=2", "-json", "-count=1", "./cli"],
                                       timeout=180, archive=suite), "go-cli-tests")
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
                report = {key: state[key] for key in
                          ("compiler_commit", "compiler_tree", "compiler_sha256", "donor_commit", "donor_tree")}
                report.update(complete_cli_suite=True, roots=top_runs, authentic_children_run_and_pass=child_runs,
                              scope="./cli only, no root evaluator tests",
                              stdout_sha256=sha(log), stderr_sha256=sha(err))
                record(suite, "native-original-cli.json", report)
                state["native_original_cli"] = {"complete_cli_suite": True, "roots": sorted(top_runs),
                                                "children": len(child_runs),
                                                "receipt_sha256": digest(suite / "native-original-cli.json")}
                assert authentic_inputs(donor, env) == original and digest(compiler) == state["compiler_sha256"]

            if opt.typed_owner_frontier:
                # Real ordinary Go main is independent of native-owner and
                # matched-heap Rust qualification, just like the 816 CLI tests.
                state["phase"] = "native-original-command"
                state["native_original_command"] = replay_native_command_baseline(
                    run, work, evidence, direct, repo, None,
                    signed_oracle=closed["native_signed_copysign"])
                assert authentic_inputs(donor, env) == original and digest(compiler) == state["compiler_sha256"]
                # These are ordinary compiler attempts, not explicit-profile
                # or runtime evidence, even if a default invocation emits.
                state["phase"] = "actual-default-translator-results"
                ordinary_archive = evidence / "default-translations"
                ordinary_archive.mkdir(mode=0o700)
                attempts = default_translation_attempts(run, compiler, donor, work, archive=ordinary_archive)
                report = {key: state[key] for key in
                          ("compiler_commit", "compiler_tree", "compiler_sha256", "donor_commit", "donor_tree")}
                report.update(profile="ordinary-default", runtime_qualified=False, attempts=attempts)
                record(ordinary_archive, "default-translations.json", report)
                state["default_translator"] = {
                    "attempts": attempts,
                    "receipt_sha256": digest(ordinary_archive / "default-translations.json"),
                }
                assert authentic_inputs(donor, env) == original and digest(compiler) == state["compiler_sha256"]
                state["phase"] = "actual-explicit-library-translator-result"
                identity = {key: state[key] for key in
                            ("compiler_commit", "compiler_tree", "compiler_sha256", "donor_commit", "donor_tree")}
                state["explicit_library_translation"] = explicit_cli_library_attempt(
                    run, compiler, donor, work, evidence, identity)
                state["line_only_diagnostic_regression"] = verify_line_only_diagnostic(run, compiler, work, evidence)
                assert authentic_inputs(donor, env) == original and digest(compiler) == state["compiler_sha256"]

            if opt.exact_heap_command or opt.typed_owner_frontier:
                binding = native_ready if native_ready is not None else check_original_process_binding()
                owner_frontier = binding["native_math_big_owned_frontier"]
                state["native_trial_ready"] = (owner_frontier["state"] == "typed-owner-ledger" and
                                               binding["native_phase_preflight"] == NATIVE_READY)
                if opt.try_whole_command_on_owner_hold and not state["native_trial_ready"]:
                    state["phase"] = "actual-whole-command-owner-frontier"
                    whole = closed["probe_whole_native_command"](run, compiler, donor, work, evidence, globals())
                    state["whole_native_translation"] = whole
                    if whole["exit_status"] == 0:
                        # The probe has already archived the raw translation
                        # and validated any generated tree. Publishing while
                        # the actual owner gate is false is still a failure.
                        state["phase"] = "whole-command-emitted-while-owner-hold"
                        raise ValueError("whole command unexpectedly emitted while native owners were unproved")
                if opt.typed_owner_frontier or not state["native_trial_ready"]:
                    assert authentic_inputs(donor, env) == original and digest(compiler) == state["compiler_sha256"]
                    state["phase"] = "exact-heap-command-typed-owner-frontier"
                    print(json.dumps({"phase": state["phase"], "owner": owner_frontier,
                                      "native_trial_ready": state["native_trial_ready"]}, sort_keys=True))
                    return

            state["phase"] = "native-operational-cli"
            native_report = replay_native_command_baseline(
                run, work, evidence, direct, repo, closed, exact_heap_command=opt.exact_heap_command)
            if opt.exact_heap_command:
                state["native_reference_heap_profile"] = native_report["profile"]

            state["phase"] = "actual-translator-results"
            attempts = {} if opt.exact_heap_command else default_translation_attempts(run, compiler, donor, work)
            state["translator"] = attempts
            if closed is not None:
                own_packages = (PKG, PKG + "/cli", PKG + "/cmd/gojq")
                expected = {(Path(entries[name]["Dir"]) / filename).resolve(strict=True).relative_to(donor).as_posix()
                            for name in own_packages for filename in entries[name]["GoFiles"]}
                assert "cmd/gojq/main.go" in expected and expected <= set(original)
                state["closed_package_init"] = closed["frontier"](run, compiler, donor, work, evidence,
                    direct, opt.rust_bin.resolve(strict=True), original, expected, globals(), opt.rust_vendor_seed,
                    exact_heap_command=opt.exact_heap_command)
            if not opt.exact_heap_command and opt.prove_native_process_binding:
                check_original_process_binding()
        assert authentic_inputs(donor, env) == original and digest(compiler) == state["compiler_sha256"]
        if opt.exact_heap_command:
            scoped = state["closed_package_init"]
            qualified = set(scoped.get("command_foo_debug_and_release", {})) == {"debug", "release"}
            state["milestone_runtime_qualified"] = qualified
            state["phase"] = "exact-heap-command-runtime-matched" if qualified else "exact-heap-command-translator-refusal"
            summary = {"phase": state["phase"], "translator": scoped["attempts"]}
        else:
            state["phase"] = "baseline-complete-not-Rust-qualified"
            summary = {"phase": state["phase"], "translator": attempts}
        print(json.dumps(summary, sort_keys=True))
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
    p.add_argument("--exact-heap-command", action="store_true",
                   help="run one actual original-CLI app frontier with a matching heap-built native reference")
    p.add_argument("--typed-owner-frontier", action="store_true",
                   help="record the ordinary attempts and one original owner load; stop before a Rust command runtime")
    p.add_argument("--try-whole-command-on-owner-hold", action="store_true")
    p.add_argument("--typed-owner-receipt", type=Path)
    p.add_argument("--typed-owner-receipt-sha256")
    p.add_argument("--rust-bin", type=Path)
    p.add_argument("--rust-vendor-seed", type=Path,
                   help="physical preseed of the exact pinned native Rust provider, used only if selected by the app output")
    run_baseline(p.parse_args())


if __name__ == "__main__":
    main()
