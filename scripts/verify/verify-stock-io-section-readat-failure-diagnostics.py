#!/usr/bin/env python3
"""Run test-derived SectionReader diagnostics; neither control counts as an original test."""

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
ROOT = "TestSectionReader_ReadAt"
INPUT = BASE["INPUT"]
LEAF = ("src", "ported", "io", "io_test.rs")
GO_CASE = b"func TestSectionReader_ReadAt("
NEXT_GO_CASE = b"\nfunc TestSectionReader_Seek("
PREFIX = (
    b"// Authored negative control derived from the pinned SectionReader ReadAt test.\n"
    b"// The official Go source remains untouched; do not count this as an original root.\n"
    b"package sectiondiagnostics_test\n\nimport (\n\t. \"io\"\n\t\"strings\"\n\t\"testing\"\n)\n\n"
)
ROOT_SHA = "239f578a21799cc34030fdd7b5fb7f0f6654b63f30187abecf2ee5df3898bcd3"
CONTROLS = {
    "read-at": {
        "go_old": b"\t\t{data: dat, off: 3, n: len(dat) / 2, bufLen: len(dat)/2 + 2, at: 2, exp: dat[5 : 5+len(dat)/2-2], err: EOF},",
        "go_new": b"\t\t{data: dat, off: 3, n: len(dat) / 2, bufLen: len(dat)/2 + 2, at: 2, exp: \"# sample data\", err: EOF},",
        "go_sha": "215d5648a07790d313d3612e6951e9a331254ffb7481663ddc04a3a1d1ae67e6",
        "rust_old": b"crate::go_records::Anon_43defcc96d78fb616ffb3bdcf0b9e0a13bb3421502c41467105a2914a6b21a61 { g_data: (g_dat).clone(), g_off: (3i64), g_n: (((g_dat).clone()).len() as i64).wrapping_div((2i64)), g_bufLen: ((((g_dat).clone()).len() as i64).wrapping_div((2i64))).wrapping_add((2i64)), g_at: (2i64), g_exp: {let _g_view_host = &((g_dat).clone()); let _g_view_bound0 = (5i64); let _g_view_bound1 = (((5i64)).wrapping_add((((g_dat).clone()).len() as i64).wrapping_div((2i64)))).wrapping_sub((2i64)); _g_view_host.view(Some(usize::try_from(_g_view_bound0).expect(\"slice bound out of range\")), Some(usize::try_from(_g_view_bound1).expect(\"slice bound out of range\")))}, g_err: crate::go_io::eof() }",
        "rust_new": b"crate::go_records::Anon_43defcc96d78fb616ffb3bdcf0b9e0a13bb3421502c41467105a2914a6b21a61 { g_data: (g_dat).clone(), g_off: (3i64), g_n: (((g_dat).clone()).len() as i64).wrapping_div((2i64)), g_bufLen: ((((g_dat).clone()).len() as i64).wrapping_div((2i64))).wrapping_add((2i64)), g_at: (2i64), g_exp: crate::go_string::Str::new(b\"# sample data\"), g_err: crate::go_io::eof() }",
        "want": b"9: ReadAt(2) = \"g sample data\", EOF; expected \"# sample data\", EOF\n",
    },
    "outer": {
        "go_old": b"\t\ts := NewSectionReader(r, int64(tt.off), int64(tt.n))",
        "go_new": b"\t\ts := NewSectionReader(r, int64(tt.off), func() int64 {\n\t\t\tif i == 7 {\n\t\t\t\treturn int64(tt.n) + 1\n\t\t\t}\n\t\t\treturn int64(tt.n)\n\t\t}())",
        "go_sha": "f78788be35ed5e4165e11d95dc76a4b55cbd3778001c0a47be5f5fd7d60d78ad",
        "rust_old": b"crate::go_io::StockStringSectionOuter::new(g_r.clone(), (((g_tt).clone()).g_off as i64), (((g_tt).clone()).g_n as i64))",
        "rust_new": b"crate::go_io::StockStringSectionOuter::new(g_r.clone(), (((g_tt).clone()).g_off as i64), if g_i == 7 { (((g_tt).clone()).g_n as i64).wrapping_add(1) } else { (((g_tt).clone()).g_n as i64) })",
        "want": b"7: Outer() = &{a long sample data, 1234567890 0 -1}, 3, 31; expected &{a long sample data, 1234567890 0 -1}, 3, 30\n",
    },
    "outer-identity": {
        "go_old": b"\t\ts := NewSectionReader(r, int64(tt.off), int64(tt.n))",
        "go_new": b"\t\ts := NewSectionReader(strings.NewReader(tt.data), int64(tt.off), int64(tt.n))",
        "go_sha": "d8e8879c2054d3e4f8cc15f1fc296b95d9c529a2a61506fc5af6e5490eefe1a1",
        "rust_old": b"crate::go_io::StockStringSectionOuter::new(g_r.clone(), (((g_tt).clone()).g_off as i64), (((g_tt).clone()).g_n as i64))",
        "fresh_same_input_reader": True,
        "want": b"0: Outer() = &{ 0 -1}, 0, 10; expected &{ 0 -1}, 0, 10\n",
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
    require(sha(body) == ROOT_SHA, "wrong canonical original SectionReader ReadAt body")
    result = PREFIX + one(body, variant["go_old"], variant["go_new"], "derived stock Go")
    require(sha(result) == variant["go_sha"] and
            [x for x in body.splitlines() if b"t.Fatalf(" in x] ==
            [x for x in result.splitlines() if b"t.Fatalf(" in x],
            "the authored control must only change its expected value or constructor operand")
    return result


def derived_rust(original, variant):
    require(original.startswith(BASE["HEADER"]) and original.count(b"#[test]") == 1 and
            original.count(b"StockStringSectionOuter::new(") == 1 and
            original.count(b".read_at(") == original.count(b".outer()") == 1,
            "missing the physical original ReadAt test chain")
    old = variant["rust_old"]
    if variant.get("fresh_same_input_reader"):
        # Re-evaluate the original physical pure NewReader factory on the
        # same row, not Clone (which shares its pointer-bearing cursor).
        # The two lengths, both format arguments and the identity guard
        # are otherwise byte-for-byte those of the original translated test.
        factory = b"crate::go_io::new_string_reader((((g_tt).clone()).g_data).clone())"
        require(original.count(b"let g_r = " + factory + b";") == 1 and
                original.count(b"crate::go_io::new_string_reader(") == 1 and
                original.count(b".same_stock_section_reader(&g_r)") == 1,
                "expected the original same-row fresh reader factory and live identity predicate")
        new = one(old, b"(g_r.clone(),", b"(" + factory + b",", "reader operand only")
    else:
        new = variant["rust_new"]
    result = one(original, old, new, "test-only Rust clone")
    require(one(result, new, old, "test-only Rust inverse") == original,
            "derived Rust input changed another byte")
    return result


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
    (gomod / "anchor.go").write_text("package sectiondiagnostics\n", encoding="ascii")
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
                                            work / "run", runner, scope, f"{profile}-direct", 101)
            require(listing.splitlines() == [(qualified + ": test").encode()] and stderr == want and
                    (f"test {qualified} ... FAILED").encode("ascii") in stdout.splitlines() and
                    b"0 passed; 1 failed" in stdout,
                    f"{name}/{profile}: physically linked Go-free Rust did not emit the exact original diagnostic")
            rust_receipts[profile] = {"status": 101, "diagnostic_sha256": sha(stderr),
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
            prior["selected"] == {ROOT: "section-read-at"} and prior["source_pins"] == BASE["PINS"] and
            (replay / "io_test.go.source").read_bytes() == original[INPUT] and
            (replay / "go-compile.exit-status").read_bytes() == b"0\n",
            "wrong positive compiler, complete pinned source or sole original root")
    case = replay / ROOT
    receipt = json.loads((case / "receipt.json").read_bytes())
    require(receipt["original_root"] == ROOT and receipt["compiler_sha256"] == a.expected_compiler and
            receipt["source_git_blob"] == BASE["BLOB"] and receipt["dispatch"] == "section-read-at",
            "original linked run receipt changed")
    snapshot = case / "generated"
    frozen = read_project(snapshot)
    manifest = BASE["snapshot_rows"](frozen)
    require(json.loads((case / "generated.json").read_bytes()) == manifest,
            "archived original emitted source changed")
    chain, qualified, aliases = BASE["active_chain"](frozen, ROOT, BASE["SECTION_READ_AT_CASES"])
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
    print("All three separately authored SectionReader diagnostics matched physically linked Go-free Rust debug and release tests.")


if __name__ == "__main__":
    main()
