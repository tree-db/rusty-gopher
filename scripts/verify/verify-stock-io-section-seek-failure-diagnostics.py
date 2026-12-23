#!/usr/bin/env python3
"""Run three test-derived Seek diagnostics, each distinct from the unchanged original scope."""

import argparse
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import subprocess

HERE = Path(__file__).resolve().parent
BASE = runpy.run_path(str(HERE / "verify-stock-io-copy-original-units.py"))
require, run, sha, capture, rust_env, read_project, archive_project, exact_linked_test, write_json = (
    BASE[k] for k in ("require", "run", "sha", "capture", "rust_env", "read_project", "archive_project",
                      "exact_linked_test", "write_json")
)
ROOT = "TestSectionReader_Seek"
INPUT = BASE["INPUT"]
LEAF = ("src", "ported", "io", "io_test.rs")
GO_CASE = b"func TestSectionReader_Seek("
NEXT_GO_CASE = b"\nfunc TestSectionReader_Size("
PREFIX = b"// Authored diagnostic control derived from the pinned stock Seek test.\n// The complete original test is replayed separately and remains unchanged.\npackage seekdiagnostics_test\n\nimport (\n\t\"bytes\"\n\t. \"io\"\n\t\"testing\"\n)\n\n"
ROOT_SHA = "d37e9fd836f3a2432badd8c90c026840b0983154d93fd65c58da02267aabbf8e"
FINISH = b'assert!(!_g_failed, "Go test reported one or more errors");'
CONTROLS = {
    "seek-loop": {
        "go_old": b"\t\t\tsrOff, srErr := sr.Seek(offset, whence)",
        "go_new": b"\t\t\tsrOff, srErr := sr.Seek(func() int64 {\n\t\t\t\tif whence == SeekEnd && offset == 4 {\n\t\t\t\t\treturn offset + 1\n\t\t\t\t}\n\t\t\t\treturn offset\n\t\t\t}(), whence)",
        "go_sha": "cace7c6f873e1ab2defcbe661cb51b3cf211653d1983e9113b261154128f7e04",
        "rust_old": b"let (_gr0, _gr1) = ((g_sr).clone()).seek_stock(g_offset, g_whence);",
        "rust_new": b"let (_gr0, _gr1) = ((g_sr).clone()).seek_stock(if g_whence == 2 && g_offset == 4 { g_offset.wrapping_add(1) } else { g_offset }, g_whence);",
        "want": b"For whence 2, offset 4: bytes.Reader.Seek = (7, <nil>) != SectionReader.Seek = (<nil>, 8)\n",
    },
    "past-end-seek": {
        "go_old": b"\tgot, err := sr.Seek(100, SeekStart)",
        "go_new": b"\tgot, err := sr.Seek(101, SeekStart)",
        "go_sha": "cadeb21222ef7007974cc4aba11134a1eb4310c57390a23c1bba56c3c8bb76e9",
        "rust_old": b"let (_gr0, _gr1) = ((g_sr).clone()).seek_stock((100i64), (0i64));",
        "rust_new": b"let (_gr0, _gr1) = ((g_sr).clone()).seek_stock((101i64), (0i64));",
        "want": b"Seek = 101, <nil>; want 100, nil\n",
    },
    "past-end-read": {
        "go_old": b"\tn, err := sr.Read(make([]byte, 10))",
        "go_new": b"\tsr.Seek(0, SeekStart)\n\tn, err := sr.Read(make([]byte, 10))",
        "go_sha": "8b7c60102a5edb8929dd1c671eb0a18b6108afccd9796d526906125dee22fbf1",
        "rust_old": b"let (_gr0, _gr1) = ((g_sr).clone()).read(<crate::go_slice::Slice<u8>>::make(usize::try_from((10i64)).expect(\"slice bound out of range\"), None));",
        "rust_new": b"let _ = ((g_sr).clone()).seek_stock((0i64), (0i64));\nlet (_gr0, _gr1) = ((g_sr).clone()).read(<crate::go_slice::Slice<u8>>::make(usize::try_from((10i64)).expect(\"slice bound out of range\"), None));",
        "want": b"Read = 3, <nil>; want 0, EOF\n",
    },
}

def one(data, old, new, context):
    require(old != new and data.count(old) == 1, f"{context}: exact authorized mutation anchor changed")
    return data.replace(old, new, 1)


def derived_go(original, variant):
    require(original.count(GO_CASE) == original.count(NEXT_GO_CASE) == 1,
            "the exact original selected function or following root changed")
    begin = original.index(GO_CASE)
    end = original.index(NEXT_GO_CASE, begin)
    body = original[begin:end]
    require(sha(body) == ROOT_SHA, "wrong canonical original SectionReader Seek body")
    result = PREFIX + one(body, variant["go_old"], variant["go_new"], "derived stock Go")
    require(sha(result) == variant["go_sha"] and
            [x for x in body.splitlines() if b"t.Errorf(" in x] ==
            [x for x in result.splitlines() if b"t.Errorf(" in x],
            "the authored control must only change its exact selected input or setup operation")
    return result


def derived_rust(original, variant):
    require(original.startswith(BASE["HEADER"]) and original.count(b"#[test]") == 1 and
            original.count(b".seek_stock(") == 2 and original.count(b".seek(") ==
            original.count(b".read(") == original.count(FINISH) == 1,
            "missing the unchanged physical original Seek code and real test failure accumulator")
    old, new = variant["rust_old"], variant["rust_new"]
    result = one(original, old, new, "test-only Rust input")
    require(one(result, new, old, "test-only Rust inverse") == original,
            "derived Rust input changed another byte")
    return result


def exact_rust_diagnostic(stderr, wanted, changed, qualified, crate, aliases):
    # Errorf accumulates and the original harness asserts at the end.
    # Compare the raw diagnostic bytes, then allow only that exact Rust
    # panic at the real mapped statement and its fixed backtrace note.
    require(stderr.startswith(wanted) and changed.count(FINISH) == 1, "wrong rendered original diagnostic")
    line = changed[:changed.index(FINISH)].count(b"\n") + 1
    relative = {"/".join(LEAF)} | {name for name, dest in aliases.items() if dest == LEAF}
    locations = relative | {str(crate) + "/" + path for path in relative}
    paths = b"|".join(re.escape(os.fsencode(p)) for p in sorted(locations))
    panic = (rb"\nthread '" + re.escape(qualified.encode("ascii")) + rb"' \([0-9]+\) panicked at (?:" + paths +
             rb"):" + str(line).encode("ascii") + rb":[1-9][0-9]*:\nGo test reported one or more errors\n"
             rb"(?:note: run with `RUST_BACKTRACE=1` environment variable to display a backtrace\n)?")
    require(re.fullmatch(panic, stderr[len(wanted):]) is not None,
            "unexpected extra output or failure outside the original test accumulator")

def direct_capture(argv, cwd, env, scope, prefix, status):
    try:
        child = subprocess.run([str(a) for a in argv], cwd=cwd, env=env, capture_output=True, timeout=20)
    except subprocess.TimeoutExpired as exc:
        (scope / (prefix + ".stdout")).write_bytes((exc.stdout or b"")[:65536])
        (scope / (prefix + ".stderr")).write_bytes((exc.stderr or b"")[:65536])
        (scope / (prefix + ".exit-status")).write_text("timeout\n", encoding="ascii")
        raise
    (scope / (prefix + ".stdout")).write_bytes(child.stdout[:65536])
    (scope / (prefix + ".stderr")).write_bytes(child.stderr[:65536])
    (scope / (prefix + ".exit-status")).write_text(f"{child.returncode}\n", encoding="ascii")
    require(len(child.stdout) < 65536 and len(child.stderr) < 65536 and child.returncode == status,
            f"{prefix}: wanted the selected bounded test status {status}")
    return child.stdout, child.stderr


def run_variant(name, variant, input_go, frozen, chain, qualified, aliases, work, proof, go, rust, runner):
    scope, local = proof / name, work / name
    scope.mkdir(mode=0o700)
    local.mkdir(mode=0o700)
    want = variant["want"]
    (scope / "expected-diagnostic.txt").write_bytes(want)
    gomod = local / "go-module"
    gomod.mkdir(mode=0o700)
    (gomod / "go.mod").write_text("module example.invalid/section-diagnostics\n\ngo 1.26.3\n", encoding="ascii")
    (gomod / "anchor.go").write_text("package seekdiagnostics\n", encoding="ascii")
    go_source = derived_go(input_go, variant)
    (gomod / "diagnostic_test.go").write_bytes(go_source)
    (scope / "derived-diagnostic.go.source").write_bytes(go_source)
    native = local / "go-control.test"
    compile_args = ["go", "test", "-c", "-p", "2", "-mod=readonly", "-o", native, "."]
    capture(compile_args, gomod, go, scope, "go-compile")
    stdout, stderr = direct_capture([native, "-test.count=1", f"-test.run=^{ROOT}$", "-test.v"],
                                    work / "run", go, scope, "go-direct", 1)
    events = re.findall(rb"(?m)^=== RUN   (\S+)$", stdout)
    reports = re.findall(rb"(?m)^\s*diagnostic_test\.go:[0-9]+: (.*)$", stdout)
    require(not stderr and events == [ROOT.encode("ascii")] and reports == [want.rstrip(b"\n")] and
            re.search(rb"(?m)^--- FAIL: " + ROOT.encode("ascii") + rb" \(", stdout),
            f"{name}: Go did not take the intended, unmodified diagnostic")
    native.unlink()
    shutil.rmtree(gomod)

    control = dict(frozen)
    control[LEAF] = derived_rust(frozen[LEAF], variant)
    (scope / "changed-generated.rs.source").write_bytes(control[LEAF])
    crate = local / "rust-crate"
    archive_project(crate, control)
    require(read_project(crate) == control, "test control clone differs")
    rust_receipts, failed = {}, []
    for profile in ("debug", "release"):
        try:
            target = local / f"fresh-target-{profile}"
            compile_args = [work / "tools/cargo", "test", "--no-run", "--lib", "--offline", "--locked",
                            "--message-format=json"]
            if profile == "release":
                compile_args += ["--release"]
            build = capture(compile_args, crate, rust | {"CARGO_TARGET_DIR": str(target)},
                            scope, f"{profile}-compile")
            exe, dep = exact_linked_test(build, target, profile, crate, control, chain, aliases)
            (scope / f"{profile}.rustc-dep-info").write_bytes(dep)
            listing, list_error = direct_capture([exe, "--list", "--format", "terse"], work / "run", runner,
                                                 scope, f"{profile}-listing", 0)
            require(not list_error, f"{profile}: test executable did not list cleanly")
            stdout, stderr = direct_capture([exe, "--exact", qualified, "--test-threads", "1", "--nocapture"],
                                            work / "run", runner | {"RUST_BACKTRACE": "0"}, scope, f"{profile}-direct", 101)
            exact_rust_diagnostic(stderr, want, control[LEAF], qualified, crate, aliases)
            require(listing.splitlines() == [(qualified + ": test").encode()] and
                    (f"test {qualified} ... FAILED").encode("ascii") in stdout.splitlines() and
                    b"0 passed; 1 failed" in stdout,
                    f"{name}/{profile}: physically linked Go-free Rust did not emit the exact original diagnostic")
            rust_receipts[profile] = {"status": 101, "diagnostic_sha256": sha(want), "raw_stderr_sha256": sha(stderr),
                                      "rustc_dep_info_sha256": sha(dep)}
        except (OSError, ValueError, RuntimeError, subprocess.TimeoutExpired) as exc:
            failed.append(profile)
            print(f"{name}/{profile}: {exc}")
    require(not failed and set(rust_receipts) == {"debug", "release"},
            f"{name}: one or more Go-free Rust profile controls did not qualify")
    require(read_project(crate) == control, "diagnostic control changed while being compiled")
    write_json(scope / "receipt.json", {"scope": "bounded test-derived negative, not an unchanged original",
               "go_status": 1, "diagnostic_sha256": sha(want), "rust": rust_receipts,
               "go_source_sha256": sha(go_source), "frozen_base_leaf_sha256": sha(frozen[LEAF]),
               "changed_leaf_sha256": sha(control[LEAF])})


def main():
    p = argparse.ArgumentParser(description=__doc__)
    for n in ("compiler", "positive", "work", "proof"):
        p.add_argument(n, type=Path)
    p.add_argument("--expected-compiler", required=True)
    a = p.parse_args()
    cli, positive, work, proof = (getattr(a, k).absolute() for k in ("compiler", "positive", "work", "proof"))
    require(cli == cli.resolve(strict=True) and cli.is_file() and os.access(cli, os.X_OK) and
            a.expected_compiler == sha(cli.read_bytes()) and work.parent == proof.parent and work != proof,
            "unverified compiler or ambiguous private paths")
    work.mkdir(mode=0o700)
    proof.mkdir(mode=0o700)
    for name in ("tools", "empty-path", "tmp", "run", "cargo-home", "go-cache", "go-mod"):
        (work / name).mkdir()
    go = {"PATH": os.environ["PATH"], "HOME": str(work / "run"), "LANG": "C",
          "GOENV": "off", "GOTOOLCHAIN": "local", "GOWORK": "off", "GOTELEMETRY": "off", "GOMAXPROCS": "2",
          "GOEXPERIMENT": "", "GOFLAGS": "", "GOPROXY": "off", "GOSUMDB": "off", "GOVCS": "*:off",
          "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0",
          "GOTMPDIR": str(work / "tmp"), "GOCACHE": str(work / "go-cache"), "GOMODCACHE": str(work / "go-mod")}
    provider = go | {"HOME": os.environ.get("HOME", str(work / "run")), "RUSTUP_TOOLCHAIN": "1.93.1"}
    if home := os.environ.get("RUSTUP_HOME"):
        provider["RUSTUP_HOME"] = home
    require(run(["go", "version"], work, go).stdout == b"go version go1.26.3 linux/amd64\n" and
            run(["rustc", "--version"], work, provider).stdout.startswith(b"rustc 1.93.1 "), "wrong scoped providers")
    rust, runner = rust_env(work, provider)
    require(run([work / "tools/cargo", "--version"], work, rust).stdout.startswith(b"cargo 1.93.1 "), "wrong Cargo")
    goroot = Path(run(["go", "env", "GOROOT"], work, go).stdout.decode().strip())
    _, original, license = BASE["pinned_source_files"](goroot)
    (proof / "LICENSE-Go-Website").write_bytes(license)
    (proof / "io_test.go.original").write_bytes(original[INPUT])
    # The existing positive step has already authenticated and frozen the
    # same-event original; never rerun, replace, or modify that qualification.
    require(positive.resolve(strict=True) == positive and positive.is_dir(),
            "original scope evidence must be physical")
    retention = (positive / "RETENTION.json").read_bytes()
    require(json.loads(retention)["complete"] is True, "the original positive scope did not qualify")
    replay = positive / "proof/replay"
    prior = json.loads((replay / "receipt.json").read_bytes())
    require(prior["compiler_sha256"] == a.expected_compiler and prior["source_git_blob"] == BASE["BLOB"] and
            prior["selected"] == {ROOT: "section-seek", "TestSectionReader_Size": "section-size"} and
            prior["source_pins"] == BASE["PINS"] and
            (replay / "io_test.go.source").read_bytes() == original[INPUT] and
            (replay / "go-compile.exit-status").read_bytes() == b"0\n",
            "wrong positive compiler, complete pinned source or exactly two original roots")
    case = replay / ROOT
    receipt = json.loads((case / "receipt.json").read_bytes())
    require(receipt["original_root"] == ROOT and receipt["compiler_sha256"] == a.expected_compiler and
            receipt["source_git_blob"] == BASE["BLOB"] and receipt["dispatch"] == "section-seek",
            "original linked run receipt changed")
    snapshot = case / "generated"
    frozen = read_project(snapshot)
    manifest = BASE["snapshot_rows"](frozen)
    require(json.loads((case / "generated.json").read_bytes()) == manifest,
            "archived original emitted source changed")
    chain, qualified, aliases = BASE["active_chain"](frozen, ROOT, BASE["SECTION_SEEK_SIZE_CASES"])
    BASE["assert_native"]((case / "go-direct.stdout").read_bytes(), ROOT, (case / "go-direct.stderr").read_bytes())
    for profile in ("debug", "release"):
        dep = (case / f"{profile}.rustc-dep-info").read_bytes()
        require(receipt["rust"][profile] == {"root": qualified, "status": 0, "stderr_bytes": 0,
                "dep_info_sha256": sha(dep)}, "original linked proof no longer matches")
        BASE["assert_rust"]((case / f"{profile}-direct.stdout").read_bytes(),
                            (case / f"{profile}-listing.stdout").read_bytes(),
                            (case / f"{profile}-direct.stderr").read_bytes(), qualified)
    write_json(proof / "positive-source-custody.json",
               {"original_root": ROOT, "compiler_sha256": a.expected_compiler,
                "retention_sha256": sha(retention), "generated": manifest, "qualifier": qualified})
    failed = []
    for name, variant in CONTROLS.items():
        try:
            run_variant(name, variant, original[INPUT], frozen, chain, qualified, aliases,
                        work, proof, go, rust, runner)
        except (OSError, ValueError, RuntimeError, subprocess.TimeoutExpired) as exc:
            failed.append(name)
            print(f"{name}: {exc}")
    require(read_project(snapshot) == frozen and (positive / "RETENTION.json").read_bytes() == retention and
            sha(cli.read_bytes()) == a.expected_compiler and
            BASE["pinned_source_files"](goroot)[1:] == (original, license), "base original/code inputs changed")
    require(not failed, "one or more independently staged diagnostic controls did not qualify")
    write_json(proof / "receipt.json", {"scope": "three test-derived diagnostics, zero unchanged original runs",
               "controls": list(CONTROLS), "compiler_sha256": a.expected_compiler,
               "original_source_sha256": sha(original[INPUT]), "qualifier": qualified})
    print("All three separately authored Seek diagnostics matched actual Go-free debug and release tests.")


if __name__ == "__main__":
    main()
