#!/usr/bin/env python3
"""Same-message, fresh-error negative control for the frozen original ReadAtLeast test."""

import argparse
import json
import os
from pathlib import Path
import re
import runpy
import subprocess

BASE = runpy.run_path(str(Path(__file__).resolve().with_name("verify-stock-io-copy-original-units.py")))
require, sha, capture, rust_env = (BASE[k] for k in ("require", "sha", "capture", "rust_env"))
read_project, archive_project, exact_linked_test, write_json = (
    BASE[k] for k in ("read_project", "archive_project", "exact_linked_test", "write_json")
)
directory, exact_read = BASE["directory"], BASE["exact_read"]
ROOT = "TestReadAtLeastWithDataAndError"
CASES = BASE["READ_DATA_ERROR_CASES"]
INPUT = BASE["INPUT"]
LEAF = ("src", "ported", "io", "io_test.rs")
EXPECTED = b"expected fake error, got fake error\n"
FINISH = b'assert!(!_g_failed.get(), "Go test reported one or more errors");'
GO_ROOT_SHA = "c3e2ac6b7e81275402b5adb9176d3209ae8d312afd49065a2e0ec30af5ca8385"
GO_HELPER_SHA = "70f23c9df7a0d957f81af104db02bd3647d3935cc9464a421b86046a616b619d"
GO_METHOD_SHA = "2f979854024a553c0aa49cc09a7af7657dbf86dbb4da90bc68b601bc9532063f"
GO_DERIVED_SHA = "2c1ca8adfdb31ef10e54a03016df501f9360740c1ec0df31128f5db9d1fabd52"
GO_PREFIX = b'package readidentity\n\nimport (\n\t"bytes"\n\t"fmt"\n\t. "io"\n\t"testing"\n)\n\n'
GO_OLD = b'\trb.Write([]byte("4"))\n\tn, err = ReadAtLeast(rb, buf, 2)\n\twant := ErrUnexpectedEOF\n'
GO_NEW = GO_OLD.replace(b"\twant :=",
                        b'\tif err != nil {\n\t\terr = fmt.Errorf("%s", err.Error())\n\t}\n\twant :=')
RUST_OLD = (b'g_n = _gr0;\ng_err = _gr1;\n'
            b'let mut g_want: Option<std::rc::Rc<crate::go_string::Str>> = crate::go_io::unexpected_eof();\n')
RUST_NEW = RUST_OLD.replace(
    b"g_err = _gr1;\n", b"g_err = _gr1.map(|status| std::rc::Rc::new(status.as_ref().clone()));\n"
)


def between(source, first, after, digest):
    require(source.count(first) == source.count(after) == 1, "physical Go source boundary changed")
    start = source.index(first)
    body = source[start:source.index(after, start)]
    require(sha(body) == digest, "not the exact unchanged original Go fragment")
    return body


def replace_one(source, old, new):
    require(old != new and source.count(old) == 1 and source.count(new) == 0, "exact authored input change lost")
    changed = source.replace(old, new, 1)
    require(changed.count(new) == 1 and changed.replace(new, old, 1) == source,
            "changed another original source byte")
    return changed


def derive_go(original):
    method = between(original, b"type dataAndErrorBuffer struct {",
                     b"func TestReadAtLeastWithDataAndEOF(", GO_METHOD_SHA)
    root = between(original, b"func TestReadAtLeastWithDataAndError(",
                   b"func testReadAtLeast(", GO_ROOT_SHA)
    helper = between(original, b"func testReadAtLeast(", b"func TestTeeReader(", GO_HELPER_SHA)
    changed = GO_PREFIX + method + root + replace_one(helper, GO_OLD, GO_NEW)
    require(sha(changed) == GO_DERIVED_SHA and
            [x for x in helper.splitlines() if x.lstrip().startswith(b"t.Errorf(")] ==
            [x for x in changed.splitlines() if x.lstrip().startswith(b"t.Errorf(")], "negative control changed a Go diagnostic")
    return changed


def derive_rust(original):
    require(original.startswith(BASE["HEADER"]) and original.count(b"#[test]") == original.count(FINISH) == 1
            and original.count(b"crate::go_io::read_at_least(") == 5
            and original.count(b"g_testReadAtLeast(") == 2   # definition and real original named call
            and original.count(b'if (g_n != (1i64)) {') == 1
            and original.count(b'g_want = g_rb.with(|s| s.g_err.clone());') == 1
            and original.count(
                b'let _g_err_l = (g_err).clone(); let _g_err_r = (g_want).clone(); '
                b'match (&_g_err_l,&_g_err_r) { (None,None)=>true, (Some(l),Some(r))=>std::rc::Rc::ptr_eq(l,r), _=>false }'
            ) == 1, "missing exact original final count, owner or pointer-identity predicates")
    return replace_one(original, RUST_OLD, RUST_NEW)


def positive_read(path):
    require(path.parent.resolve(strict=True) == path.parent, "nonphysical positive evidence ancestor")
    with directory(path.parent) as folder:
        return exact_read(folder, path.name)


def direct(argv, cwd, env, proof, label, status):
    def save(out, err, rc):
        for name, data in (("stdout", (out or b"")[:65536]), ("stderr", (err or b"")[:65536]),
                           ("exit-status", f"{rc}\n".encode("ascii"))):
            (proof / f"{label}.{name}").write_bytes(data)
    try:
        child = subprocess.run([str(a) for a in argv], cwd=cwd, env=env, capture_output=True, timeout=20)
    except subprocess.TimeoutExpired as problem:
        save(problem.stdout, problem.stderr, "timeout")
        raise
    save(child.stdout, child.stderr, child.returncode)
    require(len(child.stdout) < 65536 and len(child.stderr) < 65536 and child.returncode == status,
            f"{label}: not the exact bounded normal test status {status}")
    return child.stdout, child.stderr


def assert_rust_negative(stdout, stderr, listing, qualified, changed, crate, aliases):
    name = qualified.encode("ascii")
    require(listing.splitlines() == [name + b": test"]
            and b"test " + name + b" ... FAILED" in stdout.splitlines()
            and b"0 passed; 1 failed" in stdout
            and stderr.startswith(EXPECTED), "wrong original Rust diagnostic or exact test listing")
    paths = {"/".join(LEAF)} | {p for p, target in aliases.items() if target == LEAF}
    paths |= {str(crate) + "/" + p for p in paths}
    locations = b"|".join(re.escape(os.fsencode(p)) for p in sorted(paths))
    line = str(changed[:changed.index(FINISH)].count(b"\n") + 1).encode("ascii")
    pattern = (rb"\nthread '" + re.escape(name) + rb"' \([0-9]+\) panicked at (?:"
               + locations + rb"):" + line + rb":[1-9][0-9]*:\nGo test reported one or more errors\n"
               rb"(?:note: run with \x60RUST_BACKTRACE=1\x60 environment variable to display a backtrace\n)?")
    require(re.fullmatch(pattern, stderr[len(EXPECTED):]), "Rust failed outside the real original test accumulator")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for key in ("compiler", "positive", "work", "proof"):
        parser.add_argument(key, type=Path)
    parser.add_argument("--expected-compiler", required=True)
    a = parser.parse_args()
    cli, positive, work, proof = (getattr(a, key).absolute() for key in ("compiler", "positive", "work", "proof"))
    require(cli.resolve(strict=True) == cli and cli.is_file() and os.access(cli, os.X_OK)
            and sha(cli.read_bytes()) == a.expected_compiler and positive.resolve(strict=True) == positive
            and work.parent == proof.parent and work != proof, "wrong exact compiler or evidence boundary")
    work.mkdir(mode=0o700)
    proof.mkdir(mode=0o700)
    for name in ("tools", "empty-path", "tmp", "run", "cargo-home", "go-cache", "go-mod"):
        (work / name).mkdir()
    go = {"PATH": os.environ["PATH"], "HOME": str(work / "run"), "LANG": "C",
          "GOENV": "off", "GOTOOLCHAIN": "local", "GOWORK": "off", "GOTELEMETRY": "off", "GOMAXPROCS": "2",
          "GOEXPERIMENT": "", "GOFLAGS": "", "GOPROXY": "off", "GOSUMDB": "off", "GOVCS": "*:off",
          "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0",
          "GOTMPDIR": str(work / "tmp"), "GOCACHE": str(work / "go-cache"), "GOMODCACHE": str(work / "go-mod")}
    host = go | {"HOME": os.environ["HOME"], "RUSTUP_TOOLCHAIN": "1.93.1"}
    if actual := os.environ.get("RUSTUP_HOME"):
        host["RUSTUP_HOME"] = actual
    rust, runner = rust_env(work, host)

    def report(argv, env):
        return subprocess.run([str(a) for a in argv], cwd=work, env=env, check=True,
                              capture_output=True, timeout=10).stdout

    require(report(["go", "version"], go) == b"go version go1.26.3 linux/amd64\n"
            and report([work / "tools/rustc", "--version"], rust).startswith(b"rustc 1.93.1 ")
            and report([work / "tools/cargo", "--version"], rust).startswith(b"cargo 1.93.1 "),
            "wrong scoped comparison toolchain")
    goroot = Path(report(["go", "env", "GOROOT"], go).decode("ascii").strip())
    _, originals, notice = BASE["pinned_source_files"](goroot)
    retention = positive_read(positive / "RETENTION.json")
    require(json.loads(retention)["complete"] is True, "the original positive scope did not qualify")
    replay = positive / "proof/replay"
    prior = json.loads(positive_read(replay / "receipt.json"))
    require(prior["selected"] == {name: item[0] for name, item in CASES.items()}
            and prior["compiler_sha256"] == a.expected_compiler and prior["source_git_blob"] == BASE["BLOB"]
            and prior["source_pins"] == BASE["PINS"] and positive_read(replay / "io_test.go.source") == originals[INPUT]
            and positive_read(replay / "go-compile.exit-status") == b"0\n",
            "wrong exact paired positives or source provenance")
    case = replay / ROOT
    snapshot = case / "generated"
    case_receipt = json.loads(positive_read(case / "receipt.json"))
    require(case_receipt["original_root"] == ROOT and case_receipt["dispatch"] == "format-error"
            and case_receipt["compiler_sha256"] == a.expected_compiler and case_receipt["source_git_blob"] == BASE["BLOB"],
            "wrong exact frozen positive original test")
    frozen = read_project(snapshot)
    inv = BASE["snapshot_rows"](frozen)
    require(json.loads(positive_read(case / "generated.json")) == inv, "frozen original generated sources changed")
    chain, qualified, aliases = BASE["active_chain"](frozen, ROOT, CASES)
    BASE["assert_native"](positive_read(case / "go-direct.stdout"), ROOT, positive_read(case / "go-direct.stderr"))
    for profile in ("debug", "release"):
        dep = positive_read(case / f"{profile}.rustc-dep-info")
        require(case_receipt["rust"][profile] == {"root": qualified, "status": 0, "stderr_bytes": 0,
                "dep_info_sha256": sha(dep)}, "wrong existing linked positive original receipt")
        BASE["assert_rust"](positive_read(case / f"{profile}-direct.stdout"),
                            positive_read(case / f"{profile}-listing.stdout"),
                            positive_read(case / f"{profile}-direct.stderr"), qualified)
    (proof / "LICENSE-Go-Website").write_bytes(notice)
    (proof / "io_test.go.original").write_bytes(originals[INPUT])
    (proof / "expected-diagnostic.txt").write_bytes(EXPECTED)
    write_json(proof / "positive-source-custody.json", {"root": ROOT, "generated": inv,
               "compiler_sha256": a.expected_compiler, "retention_sha256": sha(retention), "qualifier": qualified})
    go_source = derive_go(originals[INPUT])
    control = dict(frozen)
    control[LEAF] = derive_rust(frozen[LEAF])
    (proof / "derived-diagnostic.go.source").write_bytes(go_source)
    (proof / "changed-generated.rs.source").write_bytes(control[LEAF])
    mod = work / "go-control"
    mod.mkdir(mode=0o700)
    (mod / "go.mod").write_text("module example.invalid/read-at-least-identity\n\ngo 1.26.3\n", encoding="ascii")
    (mod / "anchor.go").write_text("package readidentity\n", encoding="ascii")
    (mod / "identity_test.go").write_bytes(go_source)
    go_test = work / "run/negative.go-test"
    capture(["go", "test", "-c", "-p", "2", "-mod=readonly", "-o", go_test, "."], mod, go, proof, "go-compile")
    stdout, stderr = direct([go_test, "-test.count=1", f"-test.run=^{ROOT}$", "-test.v"],
                            work / "run", go, proof, "go-direct", 1)
    reports = re.findall(rb"(?m)^[ \t]+identity_test\.go:[0-9]+: (.*)$", stdout)
    name = ROOT.encode("ascii")
    require(not stderr and re.findall(rb"(?m)^=== RUN   (\S+)$", stdout) == [name]
            and re.findall(rb"(?m)^--- FAIL: (\S+) \(", stdout) == [name] and reports == [EXPECTED.rstrip(b"\n")]
            and stdout.endswith(b"FAIL\n"), "native Go did not take exactly the original error-identity failure")
    crate = work / "rust-control"
    archive_project(crate, control)
    require(read_project(crate) == control, "wrong exact cloned Rust control")
    rust_status, failures = {}, []
    for profile in ("debug", "release"):
        try:
            target = work / f"{profile}-target"
            require(not target.exists() and not target.is_symlink(), "nonfresh target")
            args = [work / "tools/cargo", "test", "--no-run", "--lib", "--offline", "--locked", "--message-format=json"]
            if profile == "release":
                args.append("--release")
            log = capture(args, crate, rust | {"CARGO_TARGET_DIR": str(target)}, proof, f"{profile}-compile")
            exe, deps = exact_linked_test(log, target, profile, crate, control, chain, aliases)
            (proof / f"{profile}.rustc-dep-info").write_bytes(deps)
            listing, err = direct([exe, "--list", "--format", "terse"], work / "run", runner, proof,
                                  f"{profile}-listing", 0)
            require(not err, "unexpected Rust listing stderr")
            stdout, stderr = direct([exe, "--exact", qualified, "--test-threads", "1", "--nocapture"],
                                    work / "run", runner | {"RUST_BACKTRACE": "0"}, proof, f"{profile}-direct", 101)
            assert_rust_negative(stdout, stderr, listing, qualified, control[LEAF], crate, aliases)
            rust_status[profile] = {"status": 101, "diagnostic_sha256": sha(EXPECTED), "stderr_sha256": sha(stderr),
                                    "dep_info_sha256": sha(deps)}
        except (OSError, ValueError, RuntimeError, subprocess.TimeoutExpired) as problem:
            failures.append(profile)
            print(f"{profile}: {problem}")
    require(not failures and len(rust_status) == 2, "missing exact normal failure in either Rust profile")
    require(read_project(crate) == control and read_project(snapshot) == frozen and
            positive_read(positive / "RETENTION.json") == retention and sha(cli.read_bytes()) == a.expected_compiler,
            "the exact original or isolated test input changed during proof")
    write_json(proof / "receipt.json", {"scope": "one authored error-identity negative; zero unchanged original runs",
               "compiler_sha256": a.expected_compiler, "original_root": ROOT, "go_status": 1,
               "go_source_sha256": sha(go_source), "unchanged_leaf_sha256": sha(frozen[LEAF]),
               "changed_leaf_sha256": sha(control[LEAF]), "diagnostic_sha256": sha(EXPECTED), "rust": rust_status})
    print("Expected same-message, different-error identity failure matched native Go and both Go-free Rust profiles.")


if __name__ == "__main__":
    main()
