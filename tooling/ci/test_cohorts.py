"""Validate real source cohorts and negative controls without executing the weekly workloads."""
import csv
import hashlib
import runpy
import importlib.util
import json
from pathlib import Path
import shutil
import sys
import tempfile
import unittest
from unittest import mock

p = Path(__file__).with_name("cohort_report.py")
s = importlib.util.spec_from_file_location("cohort_report", p)
m = importlib.util.module_from_spec(s)
s.loader.exec_module(m)


class Reports(unittest.TestCase):
    def test_fixed_frozen_rows_and_missing_root(self):
        base = m.ROOT/"audits/fixed-27/coverage-48c836e"
        with tempfile.TemporaryDirectory() as tmp:
            out = Path(tmp)
            for n in ("admission.tsv", "original-roots.tsv", "native.tsv"):
                shutil.copyfile(base/n, out/n)
            self.assertEqual(m.fixed(out), {
                "emitted": 15,
                "paired_original_roots": 34,
                "production_builds": 10,
                "complete_original_suites": 5,
                "unreviewed_emitted_suites": 0,
            })
            native = out/"native.tsv"
            good = native.read_text()
            native.write_text("\n".join(good.splitlines()[:-1]) + "\n")
            with self.assertRaisesRegex(ValueError, "incomplete native"):
                m.fixed(out)
            native.write_text(good)
            roots = out/"original-roots.tsv"
            roots.write_text("\n".join(roots.read_text().splitlines()[:-1]) + "\n")
            with self.assertRaisesRegex(ValueError, "lost matched"):
                m.fixed(out)


    @mock.patch.object(m, "stock_codec_go", return_value=("go", {}))
    def test_fixed_codec_focus_does_not_call_a_build_behavioral_parity(self, pinned_go):
        base = m.ROOT/"audits/fixed-27/coverage-48c836e"
        with tempfile.TemporaryDirectory() as tmp:
            out = Path(tmp)
            for name in ("admission.tsv", "native.tsv", "original-roots.tsv"):
                shutil.copyfile(base/name, out/name)
            meta = {"compiler_ref_supplied": "commit", "compiler_sha256": "digest",
                    "stock_go": "go version go1.26.3 linux/amd64", "rustc": "rustc 1.93.1 test"}
            (out/"metadata.json").write_text(json.dumps(meta))
            (out/"compiler-commit").write_text("commit\n")
            (out/"compiler-sha256").write_text("wrong\n")
            with self.assertRaisesRegex(ValueError, "identify the fixed replay compiler"):
                m.stock_codec_focus(out)
            pinned_go.assert_not_called()
            (out/"compiler-sha256").write_text("digest\n")
            with self.assertRaisesRegex(ValueError, "missing or duplicate native Go reference root"):
                m.stock_codec_focus(out, lambda package, roots, log: m.Counter(roots[1:]))
            (out/"stock-codecs").rmdir()
            m.stock_codec_focus(out, lambda package, roots, log: m.Counter(roots))
            summary = json.loads((out/"stock-codecs/summary.json").read_text())
            self.assertEqual(summary["append_profile"], "go1.26.3-linux-amd64-v1-heap")
            rows = {row["package"]: row for row in summary["packages"]}
            self.assertEqual(set(rows), set(m.STOCK_CODEC_ROOTS))
            for name in ("encoding/base32", "encoding/base64"):
                self.assertEqual(rows[name]["omit"]["admission"], "compiler-refusal")
                self.assertIn("Encoding", rows[name]["omit"]["first_blocker"]["first_detail"])
            utf16 = rows["unicode/utf16"]
            self.assertEqual(utf16["omit"]["native_profiles"], {"debug": "build-pass", "release": "build-pass"})
            self.assertEqual(utf16["unit-examples"]["admission"], "compiler-refusal")
            for row in rows.values():
                self.assertEqual(len(row["reviewed_go_pass_roots"]), 4)
                self.assertEqual(row["reviewed_roots_matched_in_go_and_both_rust_profiles"], [])

    def test_stock_focus_refuses_wrong_active_go_before_sidecar(self):
        metadata = {"compiler_ref_supplied": "commit", "compiler_sha256": "digest",
                    "stock_go": m.STOCK_CODEC_GO_VERSION, "rustc": "rustc 1.93.1 test",
                    "go_env": {key: m.STOCK_CODEC_GO_ENV[key] for key in m.STOCK_CODEC_REPLAY_ENV}}
        for override in ({"GOVERSION": "go1.25.0"}, {"GOAMD64": "v3"}):
            with self.subTest(override=override), tempfile.TemporaryDirectory() as tmp:
                out = Path(tmp)
                (out/"metadata.json").write_text(json.dumps(metadata))
                (out/"compiler-commit").write_text("commit\n")
                (out/"compiler-sha256").write_text("digest\n")
                active = {**m.STOCK_CODEC_EFFECTIVE_GO, **override}
                result = m.subprocess.CompletedProcess([], 0, stdout=json.dumps(active), stderr="")
                with mock.patch.object(m.shutil, "which", return_value="/fake/go"), \
                     mock.patch.object(m.subprocess, "run", return_value=result) as run:
                    with self.assertRaisesRegex(ValueError, "active Go toolchain or environment"):
                        m.stock_codec_focus(out)
                run.assert_called_once()
                self.assertEqual(run.call_args.args[0][:3], ["/fake/go", "env", "-json"])
                self.assertEqual(run.call_args.kwargs["env"]["GOTOOLCHAIN"], "local")
                self.assertFalse((out/"stock-codecs").exists())

    def test_stock_focus_refuses_same_version_source_drift(self):
        with tempfile.TemporaryDirectory() as tmp:
            work = Path(tmp)
            out = work/"reports"
            go_root = work/"go"
            inventory = work/"inventory"
            out.mkdir()
            inventory.mkdir()
            source = go_root/"src/encoding/base32/base32_test.go"
            source.parent.mkdir(parents=True)
            source.write_bytes(b"original test bytes\n")
            replay = m.load_fixed_stock_replay()
            source_sha = replay["sha"](source)
            table = inventory/"stock-files.tsv"
            table.write_text(f"go_relative_path\tsha256\nencoding/base32/base32_test.go\t{source_sha}\n")
            packages = inventory/"stock.tsv"
            packages.write_text("encoding/base32\tgo1.26.3\tdefault\n")
            pins = {
                "COHORTS": inventory,
                "PIN": {"stock": (1, replay["sha"](packages))},
                "STOCK_FILES_SHA": replay["sha"](table),
                "STOCK_DEPENDENCIES": {},
            }
            # Use the same verifier as the real full fixed replay. Substitute
            # only a small frozen inventory so this unit needs no installed Go.
            replay.update(pins)
            replay["verify_stock"].__globals__.update(pins)
            metadata = {
                "compiler_ref_supplied": "commit", "compiler_sha256": "digest",
                "stock_go": m.STOCK_CODEC_GO_VERSION, "rustc": "rustc 1.93.1 test",
                "go_env": {key: m.STOCK_CODEC_GO_ENV[key] for key in m.STOCK_CODEC_REPLAY_ENV},
                "stock_files_sha256": pins["STOCK_FILES_SHA"], "stock_files_verified": 1,
                "stock_manifest_sha256": pins["PIN"]["stock"][1],
            }
            (out/"metadata.json").write_text(json.dumps(metadata))
            (out/"compiler-commit").write_text("commit\n")
            (out/"compiler-sha256").write_text("digest\n")
            active = {"GOROOT": str(go_root), **m.STOCK_CODEC_EFFECTIVE_GO}
            result = m.subprocess.CompletedProcess([], 0, stdout=json.dumps(active), stderr="")
            with mock.patch.object(m, "load_fixed_stock_replay", return_value=replay), \
                 mock.patch.object(m.shutil, "which", return_value="/fake/go"), \
                 mock.patch.object(m.subprocess, "run", return_value=result) as run:
                binary, env = m.stock_codec_go(metadata)
                self.assertEqual((binary, env["GOROOT"]), ("/fake/go", str(go_root)))
                run.reset_mock()
                source.write_bytes(b"modified test bytes\n")
                with self.assertRaisesRegex(ValueError, "frozen stock source digest mismatch: encoding/base32/base32_test.go"):
                    m.stock_codec_focus(out)
                run.assert_called_once()
            self.assertFalse((out/"stock-codecs").exists())

    def test_tutorial_census_and_dropped_or_failed_program(self):
        # Exercise the live reader using actual historical source IDs and
        # dispositions, not a fabricated number of examples.
        baseline = m.tsv(m.ROOT/"audits/go-by-example/coverage-b728bb0/ledger.tsv")
        with tempfile.TemporaryDirectory() as tmp:
            out = Path(tmp)
            a = [{"id":r["lesson"],"status":"admitted" if r["admission"] == "admitted" else "refused"}
                 for r in baseline]
            archived = [json.loads(raw) for raw in (m.ROOT/"audits/go-by-example/results.jsonl").read_text().splitlines()]
            for row in a:
                if row["status"] == "refused":
                    row["diagnostic"] = {"code": "unsupported-language-feature"}
                    if row["id"] == "json":
                        row.update(next(r for r in archived if r["id"] == "json"))
                        row["git_blob"] = "157de3b8c4f29d964c8b0ac2a11458af187d7e93"
            n = [{"id":r["id"],"status":"both-build-not-run"} for r in a if r["status"] == "admitted"]
            def write(file, rows):
                (out/file).write_text("".join(json.dumps(r)+"\n" for r in rows))
            write("admission.jsonl", a)
            write("native.jsonl", n)
            self.assertEqual(m.tutorial(out)["admission"]["admitted"], 75)
            write("native.jsonl", n[1:])
            with self.assertRaisesRegex(ValueError, "missing native"):
                m.tutorial(out)
            write("native.jsonl", n)
            refused = next(r for r in a if r["status"] == "refused" and r["id"] != "json")
            refusal = refused["diagnostic"]
            refused["diagnostic"] = {"code": "go-build", "detail": "cannot load fmt"}
            write("admission.jsonl", a)
            with self.assertRaisesRegex(ValueError, "unexpected Go loader"):
                m.tutorial(out)
            refused["diagnostic"] = refusal
            special = next(r for r in a if r["id"] == "json")
            special["diagnostic"]["detail"] += "\nno Go files in fmt"
            write("admission.jsonl", a)
            with self.assertRaisesRegex(ValueError, "unexpected Go loader"):
                m.tutorial(out)
            a[0]["status"]="infrastructure"
            write("admission.jsonl", a)
            with self.assertRaisesRegex(ValueError, "non-compiler"):
                m.tutorial(out)

    def test_rustup_shim_selects_nondefault_pin_and_checks_real_compiler(self):
        select_input = runpy.run_path(str(m.ROOT/"audits/go-by-example/replay-inputs.py"))["pinned_rustc"]
        select_behavior = runpy.run_path(str(p.with_name("tutorial_behavior.py")))["pinned_rustc"]
        with tempfile.TemporaryDirectory() as d:
            tmp = Path(d)
            rustup_home = tmp/"custom rustup home"
            pinned, default = rustup_home/"pinned", tmp/"default"
            for sysroot in (pinned, default):
                (sysroot/"bin").mkdir(parents=True)

            def executable(path, source):
                path.write_text("#!/bin/sh\n"+source)
                path.chmod(0o755)

            def compiler(sysroot, release, host):
                path = sysroot/"bin/rustc"
                executable(path, '[ -z "${RUSTUP_HOME+x}" ] || exit 9\n'
                           f"printf '%s\\n' 'rustc {release} (test)' 'host: {host}'\n")
                return path

            good = compiler(pinned, "1.93.1", "x86_64-unknown-linux-gnu")
            other = compiler(default, "1.98.0", "x86_64-unknown-linux-gnu")
            shim = tmp/"rustup"
            executable(shim, """[ "${0##*/}" = rustc ] && [ "$*" = "--print sysroot" ] || exit 7
if [ "$RUSTUP_TOOLCHAIN" = 1.93.1 ] && [ "$RUSTUP_AUTO_INSTALL" = 0 ]; then
    [ -d "$RUSTUP_HOME/pinned" ] || exit 8
    printf '%s\\n' "$RUSTUP_HOME/pinned"
else
    printf '%s\\n' "${0%/*}/default"
fi
""")
            wrapper = tmp/"rustc"
            wrapper.symlink_to(shim)
            env = {"PATH": str(tmp), "RUSTUP_TOOLCHAIN": "other"}
            version = b"rustc 1.93.1 (test)\nhost: x86_64-unknown-linux-gnu\n"
            binary_sha = hashlib.sha256(good.read_bytes()).hexdigest()
            self.assertEqual(m.subprocess.check_output([wrapper, "--print", "sysroot"], env=env),
                             (str(other.parent.parent)+"\n").encode())
            with mock.patch.dict(m.os.environ, RUSTUP_HOME=str(rustup_home)):
                self.assertEqual(select_input(wrapper, tmp, env), (good, version.decode()))
                self.assertEqual(select_behavior(wrapper, tmp, env, version, binary_sha), good)
                with self.assertRaisesRegex(ValueError, "Rust toolchain mismatch"):
                    select_behavior(wrapper, tmp, env, version, "0"*64)
                compiler(pinned, "1.98.0", "x86_64-unknown-linux-gnu")
                with self.assertRaisesRegex(ValueError, "wrong Rust 1.93.1 Linux GNU"):
                    select_input(wrapper, tmp, env)
                compiler(pinned, "1.93.1", "aarch64-unknown-linux-gnu")
                with self.assertRaisesRegex(ValueError, "wrong Rust 1.93.1 Linux GNU"):
                    select_input(wrapper, tmp, env)
                with self.assertRaisesRegex(ValueError, "Rust toolchain mismatch"):
                    select_behavior(wrapper, tmp, env, version, binary_sha)
            self.assertNotIn("RUSTUP_HOME", env)

    def write_runtime_union_input_fixture(self, root, proof, originals, compiler):
        archive = root/"input-exact"
        workflows = proof["archive_stdin"](archive)
        h = proof["sha"]
        inputs, lessons = [], {}
        for slug, cases in proof["CASES"].items():
            expected_source = h(slug.encode())
            lessons[slug] = {"inputs": {proof["SOURCE"][slug]:
                                      dict(git_blob=originals[slug], sha256=expected_source)}}
            for case, stdin, (status, stdout, stderr) in cases:
                for profile in proof["PROFILES"]:
                    stem = archive/"transcripts"/slug/case/profile
                    Path(f"{stem}.stdout").write_bytes(stdout)
                    Path(f"{stem}.stderr").write_bytes(stderr)
                    inputs.append(dict(lesson=slug, case=case, profile=profile, status="verified",
                                       compiler_sha256=compiler, exit=status, source_sha256=expected_source,
                                       stdout_observed_before_stdin_eof=stdin is None, **workflows[slug][case],
                                       stdout_sha256=h(stdout), stderr_sha256=h(stderr)))
        (archive/"summary.json").write_text(json.dumps(dict(
            schema=proof["SCHEMA"], upstream_commit=proof["PIN"],
            compiler_sha256=compiler, profile="default", runtime_profiles=list(proof["PROFILES"]),
            lessons=lessons, stdin_workloads=workflows)))
        (archive/"results.jsonl").write_text("".join(json.dumps(row)+"\n" for row in inputs))

    def test_standalone_runtime_union_verifies_default_archive_before_counting(self):
        audit = m.ROOT/"audits/go-by-example"
        proof = runpy.run_path(str(audit/"replay-inputs.py"))
        pin, profiles = (proof[k] for k in ("PIN", "PROFILES"))
        originals = {Path(row["path"]).parent.name: row["sha"]
                     for row in json.loads((audit/"source-index.json").read_text())}
        selected = sorted(line.split()[1] for line in (audit/"batch-safe-run.txt").read_text().splitlines()
                          if line.startswith("default "))
        h = proof["sha"]
        compiler = h(b"test compiler")
        with tempfile.TemporaryDirectory() as d:
            root = Path(d)
            (root/"compiler-sha256").write_text(compiler+"\n")

            def archive(bucket, parts, stdout, stderr):
                stem = root/bucket/"transcripts"/Path(*parts)
                stem.parent.mkdir(parents=True, exist_ok=True)
                Path(f"{stem}.stdout").write_bytes(stdout)
                Path(f"{stem}.stderr").write_bytes(stderr)
                return dict(stdout_sha256=h(stdout), stderr_sha256=h(stderr))

            def write_report(bucket, metadata, rows):
                folder = root/bucket
                (folder/"summary.json").write_text(json.dumps(metadata))
                (folder/"results.jsonl").write_text("".join(json.dumps(row)+"\n" for row in rows))

            defaults = [
                dict(id=slug, profile="default", status="verified",
                     native=dict(git_blob=originals[slug], status="verified",
                                 outcomes={p:dict(exit=0, **archive("default", (slug, p), b"exact\n", b""))
                                           for p in profiles}))
                for slug in selected
            ]
            write_report("default", dict(upstream_commit=pin, compiler_sha256=compiler,
                                         compiler_unchanged=True, profile="default", selected=selected), defaults)
            self.write_runtime_union_input_fixture(root, proof, originals, compiler)

            def run():
                return m.subprocess.run([sys.executable, "-IB", audit/"runtime-union.py", root],
                                        capture_output=True, timeout=10)

            result = run()
            self.assertEqual(result.returncode, 0, result.stderr)
            result_path = root/"runtime-union.json"
            self.assertEqual(json.loads(result_path.read_text())["distinct_verified_lessons"],
                             len(set(selected) | proof["CASES"].keys()))
            result_path.unlink()
            missing = root/"default/transcripts"/selected[0]/"debug.stderr"
            missing.unlink()
            result = run()
            self.assertNotEqual(result.returncode, 0)
            self.assertIn(b"missing or unsafe archived transcript", result.stderr)
            self.assertFalse(result_path.exists())
            missing.write_bytes(b"")
            modified = root/"default/transcripts"/selected[0]/"release.stdout"
            modified.write_bytes(b"forged\n")
            result = run()
            self.assertNotEqual(result.returncode, 0)
            self.assertIn(b"transcript digest mismatch", result.stderr)
            self.assertFalse(result_path.exists())

    def test_input_archive_preserves_raw_bytes_and_fails_closed_on_mismatch(self):
        audit = m.ROOT/"audits/go-by-example"
        proof = runpy.run_path(str(audit/"replay-inputs.py"))
        validate = runpy.run_path(str(audit/"runtime-union.py"))["validate_stdin_archive"]
        with tempfile.TemporaryDirectory() as d:
            out = Path(d)
            manifest = proof["archive_stdin"](out)
            rows = list(proof["stdin_workloads"]())

            def check():
                validate(out, manifest, rows)

            self.assertEqual(len(rows), 5)
            self.assertEqual(len(list(out.rglob("stdin.bin"))), 5)
            check()
            embed = manifest["embed-directive"]["pinned-assets"]
            self.assertEqual((out/embed["stdin_file"]).read_bytes(), b"")
            streaming = manifest["line-filters"]["stdout-before-eof"]
            streamed = out/streaming["stdin_file"]
            self.assertEqual(streaming["stdin_chunk_lengths"], [7, 4])
            self.assertEqual(streamed.read_bytes(), b"first\r\ntail")
            invalid = manifest["line-filters"]["unicode-invalid-empty"]
            path = out/invalid["stdin_file"]
            raw = path.read_bytes()
            self.assertIn(b"\xff", raw)
            path.write_bytes(raw.replace(b"\xff", b"\xfe"))
            with self.assertRaisesRegex(ValueError, "missing or changed archived stdin"):
                check()
            path.write_bytes(raw)
            (out/embed["stdin_file"]).unlink()
            with self.assertRaisesRegex(ValueError, "missing or changed archived stdin"):
                check()
            (out/embed["stdin_file"]).write_bytes(b"")
            streaming["stdin_file"] = invalid["stdin_file"]
            with self.assertRaisesRegex(ValueError, "manifest does not match"):
                check()
            streaming["stdin_file"] = streamed.relative_to(out).as_posix()
            streaming["stdin_chunk_lengths"] = [4, 7]
            with self.assertRaisesRegex(ValueError, "manifest does not match"):
                check()

    def test_waitgroups_live_capture_refuses_one_late_immediate_worker(self):
        # A legal total delay and start/done ordering are both present.
        # Worker 2 starts *after* the other workers waited, then finishes at once.
        replay = runpy.run_path(str(p.with_name("tutorial_behavior.py")))
        timed = runpy.run_path(str(m.ROOT/"scripts/verify/verify-timed-workers.py"))
        child = """import time
for i in (1, 3, 4, 5):
    print(f"Worker {i} starting", flush=True)
time.sleep(1.04)
for i in (1, 3, 4, 5):
    print(f"Worker {i} done", flush=True)
print("Worker 2 starting", flush=True)
print("Worker 2 done", flush=True)
"""
        with tempfile.TemporaryDirectory() as d:
            run = replay["capture_timed_output"]
            status, out, err, elapsed, events = run((sys.executable, "-c", child), Path(d), {}, "waitgroups")
            timed["observe"]("waitgroups", (status, out, err), elapsed/1e9)
            late = out.splitlines().index(b"Worker 2 starting")
            self.assertGreater(events["stdout_line_observations_ns"][late][0], 980_000_000)
            with self.assertRaisesRegex(ValueError, "worker 2 completed too soon"):
                replay["validate_causal_timing"]("waitgroups", out, events, elapsed)
            with self.assertRaisesRegex(ValueError, "bounded transcript exceeded"):
                run((sys.executable, "-c", "print('x'*5000)"), Path(d), {}, "waitgroups")

    def test_worker_pool_delayed_launch_cannot_replace_five_job_delays(self):
        replay = runpy.run_path(str(p.with_name("tutorial_behavior.py")))
        pools = runpy.run_path(str(m.ROOT/"scripts/verify/verify-native-worker-pool.py"))
        child = """import time
time.sleep(2.04)
for job, worker in enumerate((1, 2, 3, 1, 2), 1):
    print(f"worker {worker} started  job {job}", flush=True)
    print(f"worker {worker} finished job {job}", flush=True)
"""
        with tempfile.TemporaryDirectory() as d:
            status, out, err, elapsed, events = replay["capture_timed_output"](
                (sys.executable, "-c", child), Path(d), {}, "worker-pools")
            self.assertEqual((status, err), (0, b""))
            pools["trace"](out, False, elapsed)
            self.assertGreater(events["stdout_line_observations_ns"][0][0], 1_980_000_000)
            with self.assertRaisesRegex(ValueError, "job 1 on worker 1 completed too soon"):
                replay["validate_causal_timing"]("worker-pools", out, events, elapsed)

    def test_channel_delayed_prefix_cannot_replace_the_following_wait(self):
        replay = runpy.run_path(str(p.with_name("tutorial_behavior.py")))
        timed = runpy.run_path(str(m.ROOT/"scripts/verify/verify-timed-workers.py"))
        child = """import time
time.sleep(1.04)
print("working...", end="", flush=True)
time.sleep(0.25)
print("done", flush=True)
"""
        with tempfile.TemporaryDirectory() as d:
            # Old live prefix proof accepts that it was visible, even though
            # nearly all elapsed time happened before the opening text.
            path = Path(d)/"child.py"
            path.write_text(f"#!{sys.executable}\n"+child)
            path.chmod(0o755)
            start = replay["time"].monotonic_ns()
            result = timed["observe_open_prefix"](path, Path(d), {})
            timed["observe"]("channel-synchronization", result, (replay["time"].monotonic_ns()-start)/1e9)
            status, out, err, elapsed, events = replay["capture_timed_output"](
                (path,), Path(d), {}, "channel-synchronization")
            self.assertEqual((status, out, err), result)
            prefix = events["stdout_prefix_observation_ns"][0]
            self.assertGreater(prefix, 980_000_000)
            self.assertGreater(events["stdout_line_observations_ns"][0][0], prefix)
            with self.assertRaisesRegex(ValueError, "opening prefix completed too soon"):
                replay["validate_causal_timing"]("channel-synchronization", out, events, elapsed)

    def test_channel_late_newline_cannot_hide_visible_completion_bytes(self):
        replay = runpy.run_path(str(p.with_name("tutorial_behavior.py")))
        timed = runpy.run_path(str(m.ROOT/"scripts/verify/verify-timed-workers.py"))
        cases = (
            ('print("working...done", end="", flush=True)\ntime.sleep(1.06)\nprint(flush=True)', True),
            ('print("working...", end="", flush=True)\ntime.sleep(0.25)\n'
             'print("d", end="", flush=True)\ntime.sleep(1.06)\nprint("one", flush=True)', False),
        )
        with tempfile.TemporaryDirectory() as d:
            for source, same_read in cases:
                with self.subTest(same_read=same_read):
                    status, out, err, elapsed, events = replay["capture_timed_output"](
                        (sys.executable, "-c", "import time\n"+source), Path(d), {}, "channel-synchronization")
                    timed["observe"]("channel-synchronization", (status, out, err), elapsed/1e9)
                    prefix = events["stdout_prefix_observation_ns"]
                    suffix = events["stdout_first_suffix_observation_ns"]
                    # The superseded complete-line delay would pass both cases.
                    replay["require_delay"]("channel-synchronization", "line control", prefix[0],
                                            events["stdout_line_observations_ns"][0])
                    self.assertEqual(suffix[0] == prefix[0], same_read)
                    with self.assertRaisesRegex(ValueError, "opening prefix completed too soon"):
                        replay["validate_causal_timing"]("channel-synchronization", out, events, elapsed)

    def test_workers_late_newline_cannot_hide_already_visible_completion(self):
        replay = runpy.run_path(str(p.with_name("tutorial_behavior.py")))
        timed = runpy.run_path(str(m.ROOT/"scripts/verify/verify-timed-workers.py"))
        pools = runpy.run_path(str(m.ROOT/"scripts/verify/verify-native-worker-pool.py"))
        children = {
            "waitgroups": """import time
for i in range(1, 6):
    print(f"Worker {i} starting", flush=True)
print("Worker 1 done", end="", flush=True)
time.sleep(1.06)
print(flush=True)
for i in range(2, 6):
    print(f"Worker {i} done", flush=True)
""",
            "worker-pools": """import time
for i in range(1, 4):
    print(f"worker {i} started  job {i}", flush=True)
print("worker 1 finished job 1", end="", flush=True)
time.sleep(1.06)
print(flush=True)
print("worker 2 finished job 2", flush=True)
print("worker 3 finished job 3", flush=True)
print("worker 1 started  job 4", flush=True)
print("worker 2 started  job 5", flush=True)
time.sleep(1.06)
print("worker 1 finished job 4", flush=True)
print("worker 2 finished job 5", flush=True)
""",
        }
        with tempfile.TemporaryDirectory() as d:
            for slug, child in children.items():
                with self.subTest(slug=slug):
                    status, out, err, elapsed, events = replay["capture_timed_output"](
                        (sys.executable, "-c", child), Path(d), {}, slug)
                    self.assertEqual((status, err), (0, b""))
                    if slug == "worker-pools":
                        pools["trace"](out, False, elapsed)
                    else:
                        timed["observe"](slug, (status, out, err), elapsed/1e9)
                    # The same receipt with its old complete-line boundaries
                    # satisfies all the timing and order checks.
                    newline_only = dict(events, stdout_line_first_byte_observations_ns=events["stdout_line_observations_ns"])
                    replay["validate_causal_timing"](slug, out, newline_only, elapsed)
                    with self.assertRaisesRegex(ValueError, "completed too soon"):
                        replay["validate_causal_timing"](slug, out, events, elapsed)

    def test_worker_pool_fifo_rejects_infeasible_assignment_and_allows_reordered_prints(self):
        replay = runpy.run_path(str(p.with_name("tutorial_behavior.py")))
        pools = runpy.run_path(str(m.ROOT/"scripts/verify/verify-native-worker-pool.py"))

        def observe(rows):
            raw = b"".join(f"worker {worker} {event} {job}\n".encode() for _, worker, event, job in rows)
            timing = [[ms*1_000_000, (ms-10)*1_000_000] for ms, *_ in rows]
            pools["trace"](raw, False, 6_000_000_000)
            replay["validate_causal_timing"]("worker-pools", raw, {
                "stdout_line_observations_ns": timing, "stdout_line_first_byte_observations_ns": timing,
            }, 6_000_000_000)

        start, end = "started  job", "finished job"
        impossible = [(20+t*1100+offset, worker, event, job)
                      for t, (job, worker) in enumerate(((5, 1), (1, 2), (2, 3), (3, 2), (4, 3)))
                      for offset, event in ((0, start), (1030, end))]
        with self.assertRaisesRegex(ValueError, "job 5 on worker 1 exceeds shared FIFO capacity"):
            observe(impossible)
        # Total capacity passes every start, but worker 2 would have to
        # receive both jobs 1 and 2 before job 3, despite not yet finishing 1.
        impossible_assignment = [(20+t*1100+offset, worker, event, job)
                                 for t, (job, worker) in enumerate(((3, 1), (1, 2), (2, 2), (4, 1), (5, 3)))
                                 for offset, event in ((0, start), (1030, end))]
        with self.assertRaisesRegex(ValueError, "no shared FIFO receive schedule for job 3 on worker 1"):
            observe(impossible_assignment)
        observe([
            (20, 3, start, 3), (21, 1, start, 1), (22, 2, start, 2),
            (1040, 1, end, 1), (1041, 1, start, 4), (1042, 2, end, 2),
            (1043, 2, start, 5), (1044, 3, end, 3), (2080, 1, end, 4), (2081, 2, end, 5),
        ])

    def test_causal_rows_require_each_profile_and_preserve_order_checks(self):
        # Drive the current report reader with a real frozen identity set.
        # Outputs here are schema/edge controls, not qualifications of a compiler.
        behavior = runpy.run_path(str(m.ROOT/"tooling/ci/tutorial_behavior.py"))
        allowed = {line.split()[1] for line in
                   (m.ROOT/"audits/go-by-example/batch-safe-run.txt").read_text().splitlines()
                   if line.startswith("default ")}
        ids = allowed | set(behavior["CASES"])
        pinned = {r["id"]: r for r in m.tsv(m.ROOT/"audits/go-by-example/coverage-0821554/ledger.tsv")}
        h = lambda b: hashlib.sha256(b).hexdigest()
        compiler = h(b"test compiler")
        admitted = {k: dict(git_blob=pinned[k]["upstream_blob"], go_sha256=pinned[k]["go_source_sha256"])
                    for k in ids}
        with tempfile.TemporaryDirectory() as t:
            out = Path(t)
            (out/"compiler-sha256").write_text(compiler+"\n")
            (out/"default").mkdir()
            (out/"default/summary.json").write_text(json.dumps(dict(
                compiler_sha256=compiler, compiler_unchanged=True, profile="default",
                upstream_commit=behavior["PIN"], selected=sorted(allowed))))

            def write_streams(bucket, slug, stem, stdout):
                fold = out/bucket/"transcripts"/slug
                fold.mkdir(parents=True, exist_ok=True)
                (fold/f"{stem}.stdout").write_bytes(stdout)
                (fold/f"{stem}.stderr").write_bytes(b"")
                return dict(exit=0, stdout_sha256=h(stdout), stderr_sha256=h(b""))

            results = [dict(id=k, status="verified", profile="default",
                            admission=dict(**admitted[k], status="admitted"),
                            native=dict(**admitted[k], status="verified", outcomes={
                                p:write_streams("default", k, p, b"exact\n")
                                for p in behavior["PROFILES"]})) for k in sorted(allowed)]
            (out/"default/results.jsonl").write_text("".join(json.dumps(r)+"\n" for r in results))
            native = {
                "waitgroups": b"".join(f"Worker {i} {event}\n".encode()
                                       for event in ("starting", "done") for i in range(1,6)),
                "worker-pools": b"".join(f"worker 1 started  job {i}\nworker 1 finished job {i}\n".encode()
                                         for i in range(1,6)),
                "channel-synchronization": b"working...done\n",
            }
            behavior_rows = [dict(id=k, oracle=oracle, profile=p, trial=i, upstream=behavior["PIN"],
                                  source_sha256=admitted[k]["go_sha256"], git_blob=admitted[k]["git_blob"],
                                  elapsed_ns=6_000_000_000, compiler_sha256=compiler, outcome="verified",
                                  **write_streams("behavior", k, f"{p}.{i}", native[k]))
                             for k, oracle in behavior["CASES"].items() for p in behavior["PROFILES"]
                             for i in range(behavior["TRIALS"])]
            good_times = [[1_000_000, 0]]*5 + [[1_004_000_000, 998_000_000]]*5
            for row in behavior_rows:
                if row["id"] == "waitgroups":
                    row["stdout_line_observations_ns"] = good_times
                elif row["id"] == "channel-synchronization":
                    row["stdout_prefix_observation_ns"] = [1_000_000, 0]
                    row["stdout_first_suffix_observation_ns"] = [1_004_000_000, 998_000_000]
                    row["stdout_line_observations_ns"] = [[1_004_000_000, 998_000_000]]
                else:
                    row["stdout_line_observations_ns"] = [
                        [i*1_100_000_000+seen, i*1_100_000_000+quiet]
                        for i in range(5)
                        for seen, quiet in ((1_000_000, 0), (1_004_000_000, 998_000_000))]
                if row["id"] != "channel-synchronization":
                    row["stdout_line_first_byte_observations_ns"] = row["stdout_line_observations_ns"]

            def write_rows(rows):
                (out/"behavior/behavior.jsonl").write_text("".join(json.dumps(r)+"\n" for r in rows))

            write_rows(behavior_rows)
            admitted["line-filters"] = dict(git_blob=pinned["line-filters"]["upstream_blob"],
                                            go_sha256=pinned["line-filters"]["go_source_sha256"])
            result = m.tutorial_behavior(out, admitted, {"hello-world"})
            self.assertEqual(result["default_admitted_without_no_input_or_causal_proof"], ["line-filters"])
            self.assertEqual(result["default_three_way_verified"], len(allowed)+3)
            self.assertEqual(set(result["default_three_way_causal"]), set(behavior["CASES"]))
            self.assertEqual(set(result["default_three_way_exact"]), allowed)

            # Reuse the successfully validated cohort report, then mutate
            # archived causal streams without touching either upstream validation receipt.
            audit = m.ROOT/"audits/go-by-example"
            proof = runpy.run_path(str(audit/"replay-inputs.py"))
            self.write_runtime_union_input_fixture(
                out, proof, {k: v["upstream_blob"] for k, v in pinned.items()}, compiler)
            counts = out/"counts.json"
            counts_bytes = json.dumps({"runtime": result}).encode()
            counts.write_bytes(counts_bytes)
            receipt = out/"behavior/behavior.jsonl"
            original_receipt = receipt.read_bytes()
            cmd = [sys.executable, "-IB", audit/"runtime-union.py", out, "--causal-counts", counts]
            good = m.subprocess.run(cmd, capture_output=True, timeout=10)
            self.assertEqual(good.returncode, 0, good.stderr)
            summary = out/"runtime-union.json"
            self.assertEqual(json.loads(summary.read_text())["distinct_verified_lessons"],
                             len(allowed | set(behavior["CASES"]) | proof["CASES"].keys()))
            summary.unlink()
            causal = out/"behavior/transcripts/waitgroups"
            for stream, missing, expected in (
                (causal/"debug.0.stdout", True, b"missing or unsafe archived transcript"),
                (causal/"release.1.stderr", False, b"transcript digest mismatch"),
            ):
                original = stream.read_bytes()
                if missing:
                    stream.unlink()
                else:
                    stream.write_bytes(b"forged\n")
                bad = m.subprocess.run(cmd, capture_output=True, timeout=10)
                self.assertNotEqual(bad.returncode, 0)
                self.assertIn(expected, bad.stderr)
                self.assertFalse(summary.exists())
                self.assertEqual(counts.read_bytes(), counts_bytes)
                self.assertEqual(receipt.read_bytes(), original_receipt)
                stream.write_bytes(original)

            pool_row = next(r for r in behavior_rows if r["id"] == "worker-pools")
            stem = f"{pool_row['profile']}.{pool_row['trial']}"
            infeasible = b"".join(f"worker {w} started  job {j}\nworker {w} finished job {j}\n".encode()
                                  for j, w in ((3, 1), (1, 2), (2, 2), (4, 1), (5, 3)))
            pool_row.update(write_streams("behavior", "worker-pools", stem, infeasible))
            write_rows(behavior_rows)
            with self.assertRaisesRegex(ValueError, "no shared FIFO receive schedule for job 3 on worker 1"):
                m.tutorial_behavior(out, admitted, {"hello-world"})
            pool_row.update(write_streams("behavior", "worker-pools", stem, native["worker-pools"]))
            write_rows(behavior_rows[:-1])
            with self.assertRaisesRegex(ValueError, "missing causal"):
                m.tutorial_behavior(out, admitted, {"hello-world"})
            changed = next(r for r in behavior_rows if r["id"] == "waitgroups")
            changed["compiler_sha256"] = h(b"stale compiler")
            write_rows(behavior_rows)
            with self.assertRaisesRegex(ValueError, "did not verify at this compiler"):
                m.tutorial_behavior(out, admitted, {"hello-world"})
            changed["compiler_sha256"] = compiler
            del changed["stdout_line_observations_ns"]
            write_rows(behavior_rows)
            with self.assertRaisesRegex(ValueError, "missing or incomplete per-line timing"):
                m.tutorial_behavior(out, admitted, {"hello-world"})
            altered = ([45_000_000, 30_000_000], [1_004_000_000, 30_000_000])
            for sample in altered:
                changed["stdout_line_observations_ns"] = [*good_times[:5], sample, *good_times[6:]]
                changed["stdout_line_first_byte_observations_ns"] = changed["stdout_line_observations_ns"]
                write_rows(behavior_rows)
                with self.assertRaisesRegex(ValueError, "worker 1 completed too soon"):
                    m.tutorial_behavior(out, admitted, {"hello-world"})
            changed["stdout_line_observations_ns"] = good_times
            del changed["stdout_line_first_byte_observations_ns"]
            write_rows(behavior_rows)
            with self.assertRaisesRegex(ValueError, "missing or incomplete first-byte line timing"):
                m.tutorial_behavior(out, admitted, {"hello-world"})
            changed["stdout_line_first_byte_observations_ns"] = good_times
            channel = next(r for r in behavior_rows if r["id"] == "channel-synchronization")
            prior = channel.pop("stdout_prefix_observation_ns")
            write_rows(behavior_rows)
            with self.assertRaisesRegex(ValueError, "missing opening prefix timing"):
                m.tutorial_behavior(out, admitted, {"hello-world"})
            channel["stdout_prefix_observation_ns"] = prior
            suffix = channel.pop("stdout_first_suffix_observation_ns")
            write_rows(behavior_rows)
            with self.assertRaisesRegex(ValueError, "missing first suffix byte timing"):
                m.tutorial_behavior(out, admitted, {"hello-world"})
            channel["stdout_first_suffix_observation_ns"] = [2_000_000, 1_500_000]
            write_rows(behavior_rows)
            with self.assertRaisesRegex(ValueError, "opening prefix completed too soon"):
                m.tutorial_behavior(out, admitted, {"hello-world"})
            channel["stdout_first_suffix_observation_ns"] = suffix
            pool = next(r for r in behavior_rows if r["id"] == "worker-pools")
            prior = pool["stdout_line_first_byte_observations_ns"]
            pool["stdout_line_first_byte_observations_ns"] = [prior[0], [45_000_000, 30_000_000], *prior[2:]]
            write_rows(behavior_rows)
            with self.assertRaisesRegex(ValueError, "job 1 on worker 1 completed too soon"):
                m.tutorial_behavior(out, admitted, {"hello-world"})
            pool["stdout_line_first_byte_observations_ns"] = prior
            stdout = native["waitgroups"].splitlines(keepends=True)
            stdout[0], stdout[5] = stdout[5], stdout[0]
            changed.update(write_streams("behavior", "waitgroups", f"{changed['profile']}.{changed['trial']}",
                                         b"".join(stdout)))
            write_rows(behavior_rows)
            with self.assertRaisesRegex(ValueError, "completion not causal"):
                m.tutorial_behavior(out, admitted, {"hello-world"})

    def test_partial_failure_artifacts_and_cache_exclusion(self):
        collect = runpy.run_path(str(p.with_name("collect_tutorial.py")))["collect"]
        with tempfile.TemporaryDirectory() as t:
            source, dest = Path(t)/"run", Path(t)/"reports"
            broad = source/"replay-default"
            broad.mkdir(parents=True)
            (broad/"admission.jsonl").write_bytes(b"partial")
            with self.assertRaisesRegex(ValueError, "incomplete"):
                collect("all", source, dest)
            self.assertEqual((dest/"admission.jsonl").read_bytes(), b"partial")
            for rel, value in (("results.jsonl", b"refused"), ("summary.json", b"{}"),
                               ("transcripts/generics/go.stdout", b"raw\x00\xff"),
                               ("transcripts/generics/not-a-stream", b"no"),
                               ("generated/generics/main.rs", b"no")):
                f = source/rel
                f.parent.mkdir(exist_ok=True, parents=True)
                f.write_bytes(value)
            (source/"transcripts/generics/debug.stderr").symlink_to(source/"results.jsonl")
            collect("heap", source, dest/"heap")
            files = {f.relative_to(dest/"heap").as_posix() for f in (dest/"heap").rglob("*") if f.is_file()}
            self.assertEqual(files, {"results.jsonl","summary.json","transcripts/generics/go.stdout"})
            self.assertEqual((dest/"heap/transcripts/generics/go.stdout").read_bytes(), b"raw\x00\xff")


    def test_causal_collector_preserves_partial_receipts_without_runtime_artifacts(self):
        collect = runpy.run_path(str(p.with_name("collect_tutorial.py")))["collect"]
        with tempfile.TemporaryDirectory() as t:
            source, dest = Path(t)/"work", Path(t)/"reports"
            for name,value in (
                ("transcripts/waitgroups/go.0.stdout",b"raw\xff"),
                ("transcripts/waitgroups/release.1.stderr",b""),
                ("transcripts/waitgroups/go.2.stdout",b"unexpected trial"),
                ("transcripts/waitgroups/target",b"never archive"),
                ("native-tools/go",b"unwanted"),
            ):
                f = source/name
                f.parent.mkdir(parents=True,exist_ok=True)
                f.write_bytes(value)
            (source/"transcripts/waitgroups/debug.0.stdout").symlink_to(source/"native-tools/go")
            with self.assertRaisesRegex(ValueError,"incomplete"):
                collect("behavior",source,dest)
            good = {"transcripts/waitgroups/go.0.stdout","transcripts/waitgroups/release.1.stderr"}
            self.assertEqual({f.relative_to(dest).as_posix() for f in dest.rglob("*") if f.is_file()},good)
            (source/"behavior.jsonl").write_bytes(b"row\n")
            collect("behavior",source,dest)
            self.assertEqual({f.relative_to(dest).as_posix() for f in dest.rglob("*") if f.is_file()},
                             good|{"behavior.jsonl"})
            self.assertEqual((dest/"transcripts/waitgroups/go.0.stdout").read_bytes(),b"raw\xff")


if __name__ == "__main__":
    unittest.main()
