"""Exercise the discovery boundary and negative controls for the native test counter."""
import copy
import hashlib
import importlib.util
import json
import os
from pathlib import Path
from runpy import run_path
import shutil
import tempfile
import subprocess
import sys
import unittest
from unittest import mock

p = Path(__file__).with_name("check.py")
spec = importlib.util.spec_from_file_location("rg_ci", p)
ci = importlib.util.module_from_spec(spec)
spec.loader.exec_module(ci)


class Harness(unittest.TestCase):
    def test_parity_uses_private_compiler_after_caller_rebuild(self):
        class ReachedCompiler(Exception):
            pass

        with tempfile.TemporaryDirectory() as temp:
            cli = Path(temp) / "compiler"
            cli.write_bytes(b"original compiler")
            cli.chmod(0o700)

            def step(*args, **kwargs):
                if args[:2] == ("cargo", "--version"):
                    replacement = cli.with_name("replacement")
                    replacement.write_bytes(b"replacement compiler")
                    replacement.chmod(0o700)
                    replacement.replace(cli)
                    return b"cargo 1.93.1"
                if args[:2] == ("rustc", "--version"):
                    return b"rustc 1.93.1"
                if args[:2] == ("rustfmt", "--version"):
                    return b"rustfmt version"
                if args[:2] == ("go", "test"):
                    return b'{"Test":"TestPrimes","Action":"pass"}\n{"Test":"TestComposite","Action":"pass"}'
                if args[:2] == ("go", "build"):
                    return b""
                if args[1] == "translate":
                    self.assertNotEqual(args[0], cli)
                    self.assertEqual(args[0].read_bytes(), b"original compiler")
                    raise ReachedCompiler
                self.fail(f"unexpected command {args}")

            # These fake tools stop at the first ordinary translator call.
            real_output = subprocess.check_output
            real_run = subprocess.run

            def toolchains(args, **kwargs):
                return "tool version\n" if args[0] in {"go", "cargo", "rustc"} else real_output(args, **kwargs)

            def native(args, **kwargs):
                if Path(args[0]).name == "go-bin":
                    return subprocess.CompletedProcess(args, 0, b"native 42\n", b"")
                return real_run(args, **kwargs)

            with mock.patch.dict(os.environ, {"GITHUB_ACTIONS": "false"}), \
                    mock.patch.object(ci, "run", side_effect=step), \
                    mock.patch.object(subprocess, "check_output", side_effect=toolchains), \
                    mock.patch.object(subprocess, "run", side_effect=native):
                with self.assertRaises(ReachedCompiler):
                    ci.parity(cli)

    def test_native_stack_compiler_argv_matches_translation_profile(self):
        verify = run_path(str(ci.ROOT / "scripts/verify/verify-library-cargo.py"))
        specialize = verify["check_specializations"]
        with tempfile.TemporaryDirectory() as temp, \
                mock.patch.dict(specialize.__globals__, {"run": mock.Mock(return_value=b"42 hello\n")}):
            calls = specialize.__globals__["run"]
            work = Path(temp)
            cli = work / "compiler"
            matches, oracle = specialize(cli, work, {}, {}, (("debug", []), ("release", ["--release"])))
            native, translated = (call.args[0] for call in calls.call_args_list[:2])
            self.assertEqual(native, ["go", "run", "-trimpath", "-buildvcs=false",
                                      "-gcflags=all=-d=variablemakethreshold=0", "."])
            self.assertEqual(translated[translated.index("--append-profile") + 1],
                             "go1.26.3-linux-amd64-v1-heap")
            self.assertEqual(oracle, {"native_argv": native, "append_profile": "go1.26.3-linux-amd64-v1-heap"})
            self.assertEqual(matches, {"debug": ["42", "hello"], "release": ["42", "hello"]})

    def test_hosted_build_receipt_checked_before_any_smoke(self):
        score = run_path(str(p.with_name("scorecard.py")))
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp).resolve()
            cli = root / "compiler"
            cli.write_bytes(b"old compiler")
            cli.chmod(0o700)
            source = score["checkout"]()
            env = {"GITHUB_ACTIONS": "true", "GITHUB_SHA": source["commit"], "GITHUB_RUN_ID": "42",
                   "GITHUB_RUN_ATTEMPT": "1", "GITHUB_REPOSITORY": "tree-db/rusty-gopher"}
            with mock.patch.dict(os.environ, env), \
                    mock.patch.dict(score["identity"].__globals__, {"toolchains": lambda _: {}}), \
                    mock.patch.object(ci, "run_path", return_value=score), \
                    mock.patch.object(ci, "run") as commands:
                with self.assertRaisesRegex(ValueError, "missing or stale Core compiler"):
                    ci.parity(cli, root / "missing")
                score["write_core_build"](cli, source, os.environ)
                cli.write_bytes(b"replacement compiler")
                with self.assertRaisesRegex(ValueError, "missing or stale Core compiler"):
                    ci.parity(cli, root / "stale")
                commands.assert_not_called()
                self.assertFalse((root / "missing").exists())
                self.assertFalse((root / "stale").exists())

    def test_core_refuses_replacement_during_copy(self):
        score = run_path(str(p.with_name("scorecard.py")))
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp).resolve()
            cli = root / "caller"
            cli.write_bytes(b"original compiler")
            cli.chmod(0o700)

            def changed_copy(source, dest):
                dest.write(b"different compiler")

            with mock.patch.dict(os.environ, {"GITHUB_ACTIONS": "false"}), \
                    mock.patch.dict(score["identity"].__globals__, {"toolchains": lambda _: {}}), \
                    mock.patch.object(shutil, "copyfileobj", side_effect=changed_copy):
                with self.assertRaisesRegex(ValueError, "private Core compiler snapshot changed"):
                    score["snapshot_core"](cli, os.environ, root, root / "report")
            self.assertFalse((root / "report").exists())

    def test_partial_core_artifact_on_success_and_failure(self):
        topology = run_path(str(p.with_name("check_core_shard_topology.py")))
        workflow = (ci.ROOT / topology["INSTALLED_WORKFLOW"]).read_bytes()
        step = topology["split_installed"](workflow)[1]["core_a"][1][6]
        shell = "\n".join(line[10:] for line in step.split("run: |\n")[1].splitlines())
        fake_replay = """
from pathlib import Path
import hashlib, json
import os, sys
out = Path(sys.argv[sys.argv.index('--scorecard-out') + 1])
library = out / 'library'
library.mkdir(parents=True)
(library / 'report.json').write_text('{}')
(out / 'consumer.json').write_text('{}')
for suffix in os.environ['CARDS'].split():
    if suffix == 'json':
        card = {'schema': 'rusty-gopher-scorecard/v1', 'lane': 'core',
                'evidence': {'identity': {'compiler_source': 'caller-supplied checkout', 'run': {'kind': 'local'}},
                             'files': {name: hashlib.sha256((out / name).read_bytes()).hexdigest()
                                       for name in ('library/report.json', 'consumer.json')}},
                'rows': []}
        (out / 'scorecard.json').write_text(json.dumps(card))
    else:
        (out / 'scorecard.md').write_text('verified')
for name in ('report.json.pending', 'compiler', 'sources.go', 'generated.rs'):
    (library / name).write_text('must stay in scratch')
tree = library / 'go-varint/legacy/debug-crate/src'
tree.mkdir(parents=True)
(tree / 'main.rs').write_text('must stay in scratch')
if os.environ.get('ALTERED_EVIDENCE') == '1':
    (library / 'cargo-version.stdout').symlink_to(library / 'compiler')
(library / 'rustc-version.stdout').write_bytes(b'raw\\x00\\xff')
print('observed replay log')
raise SystemExit(int(os.environ['REPLAY_STATUS']))
"""
        for replay, altered, cards, status in (
                (0, 0, "json md", 0), (0, 0, "json", 1), (0, 0, "md", 1), (0, 0, "", 1),
                (23, 0, "", 23), (23, 0, "json", 23), (0, 1, "json md", 1), (23, 1, "", 23)):
            with self.subTest(replay=replay, altered=altered, cards=cards), tempfile.TemporaryDirectory() as temp:
                root = Path(temp)
                tooling = root / "tooling/ci"
                tooling.mkdir(parents=True)
                (tooling / "check.py").write_text(fake_replay)
                for name in ("core_evidence.py", "library_parity_baseline.json"):
                    shutil.copyfile(p.with_name(name), tooling / name)
                tools = root / "bin"
                tools.mkdir()
                (tools / "python3").symlink_to(sys.executable)
                env = {**os.environ, "PATH": f"{tools}{os.pathsep}{os.environ['PATH']}",
                       "RUNNER_TEMP": str(root), "REPLAY_STATUS": str(replay), "ALTERED_EVIDENCE": str(altered),
                       "CARDS": cards}
                result = subprocess.run(["bash", "-c", shell], cwd=root, env=env, capture_output=True)
                self.assertEqual(result.returncode, status, result.stderr)
                artifact = root / "core-parity"
                self.assertEqual({str(f.relative_to(artifact)) for f in artifact.rglob("*") if f.is_file()},
                                 {"parity.log", "report/consumer.json", "report/library/report.json",
                                  "report/library/rustc-version.stdout"}
                                 | {"report/scorecard." + suffix for suffix in cards.split()})
                self.assertEqual((artifact / "parity.log").read_text(), "observed replay log\n")
                self.assertEqual((artifact / "report/library/rustc-version.stdout").read_bytes(), b"raw\x00\xff")
                self.assertEqual(list(root.glob("core-parity-work.*")), [])

    def test_relative_scorecard_from_another_directory(self):
        with tempfile.TemporaryDirectory() as work:
            result = subprocess.run([sys.executable, "-IB", "-c", """
import runpy, sys
from pathlib import Path
main = runpy.run_path(sys.argv[1])["main"]
def observe(cli, directory):
    assert cli == Path.cwd() / "compiler"
    assert directory == Path.cwd() / "outputs" / "proof"
    print("resolved")
main.__globals__["parity"] = observe
sys.argv = [sys.argv[1], "parity", "compiler", "--scorecard-out", "outputs/proof"]
main()
""", str(p.resolve())], cwd=work, check=True, text=True, capture_output=True)
            self.assertEqual(result.stdout.strip(), "resolved")

    def test_core_preserves_scorecard_and_failure_logs(self):
        top = run_path(str(p.with_name("check_core_shard_topology.py")))
        root = p.parents[2]
        raw = (root / top["INSTALLED_WORKFLOW"]).read_bytes()
        manifest = json.loads((root / top["PLAN_FILE"]).read_text())
        verify = top["verify_installed"]
        profile = dict(paired_custody=True, mirror_custody=True, scorecard_custody=True)
        verify(raw, manifest, **profile)
        steps = top["split_installed"](raw)[1]["core_a"][1]
        parity, archive = steps[6:8]
        self.assertIn('check.py parity "$RUNNER_TEMP/go2rust"', parity)
        self.assertIn('--scorecard-out "$scratch/report"', parity)
        self.assertIn('tee "$scratch/parity.log"', parity)
        self.assertIn('core_evidence.py "$scratch" "$evidence" --replay-exit "$parity_rc"', parity)
        self.assertIn("if: always() && (steps.core_parity.outcome", archive)
        for before, after in (
            (archive, ""),
            (archive, archive + archive),
            (archive, archive.replace("always()", "success()")),
            (parity, parity.replace('--scorecard-out "$scratch/report"', "")),
            (parity, parity.replace("pipefail", "noclobber")),
        ):
            with self.subTest(replacement=after):
                changed = raw.replace(before.encode(), after.encode(), 1)
                ledger = copy.deepcopy(manifest)
                ledger["workflow_sha256"] = hashlib.sha256(changed).hexdigest()
                altered = top["split_installed"](changed)[1]["core_a"][1]
                ledger["jobs_sha256"]["core_a"]["steps"] = [top["digest"](s) for s in altered]
                with self.assertRaisesRegex(ValueError, "scorecard"):
                    verify(changed, ledger, **profile)

    def test_packages(self):
        self.assertEqual(
            ci.packages(["cli.go", "internal/compiler/main.go",
                         "internal/compiler/test_byte_capacity_test.go", "licenses/go1263.go",
                         "lexer/tokens.go", "tooling/new/tool.go", "fixtures/invalid.go",
                         "oracle/no.go", "tooling/ci/testdata/private-main/main_test.go",
                         "x/vendor/mod/x.go", "README.md"]),
            [".", "./internal/compiler", "./lexer", "./licenses", "./tooling/new"],
        )

    def test_roots(self):
        self.assertEqual(ci.rust_names(b"test a::test_my_value ... ok\n"), {"testmyvalue"})
        self.assertEqual(ci.rust_names(b"test a::g_TestMyValue ... ok\n"), {"testmyvalue"})
        with self.assertRaises(RuntimeError):
            ci.rust_names(b"test a::test_my_value ... ok\ntest b::g_TestMyValue ... ok\n")
        with self.assertRaises(RuntimeError):
            ci.rust_names(b"test a ... ignored\n")


class Scorecard(unittest.TestCase):
    def setUp(self):
        self.score = run_path(str(p.with_name("scorecard.py")))
        self.library = run_path(str(p.with_name("library_parity.py")))
        self.identity = {
            "source": {"commit": "a" * 40, "tree": "b" * 40},
            "compiler_sha256": "c" * 64,
            "toolchains": {"go": "go version go1.26.3 linux/amd64", "rustc": "rustc 1.93.1"},
            "run": {"kind": "actions", "repository": "tree-db/rusty-gopher", "id": "123", "attempt": "2"},
        }
        baseline = self.library["load_baseline"]()
        # Keep the negative control meaningful as the real suites improve.
        # Qualify one refusal and three passing typed rows side by side.
        for name in self.library["LIBRARIES"]:
            baseline["rows"][name]["expect"]["typed-ir"] = None
        baseline["rows"]["go-varint"]["expect"]["typed-ir"] = {
            "stage": "translate", "code": "typed-ir-unsupported",
            "source_path": "varint.go", "reason": "synthetic refusal",
        }
        scratch = tempfile.TemporaryDirectory()
        self.addCleanup(scratch.cleanup)
        self.library["BASELINE"] = Path(scratch.name) / "baseline.json"
        self.library["BASELINE"].write_text(json.dumps(baseline))
        rows = {}
        for name, entry in baseline["rows"].items():
            roots = [{"package": entry["package"], "source": source, "declaration": declaration, "status": "pass"}
                     for source, declarations in entry["roots"].items() for declaration in declarations]
            products = {}
            for backend, refusal in entry["expect"].items():
                ran = refusal is None
                profiles = {}
                for profile in self.library["PROFILES"]:
                    profiles[profile] = {
                        "status": "passed" if ran else "unrun", "built": ran, "executed": ran,
                        "full_suite": ran, "roots": copy.deepcopy(roots) if ran else [],
                        "executable_sha256": "d" * 64 if ran else None,
                    }
                products[backend] = {
                    "backend": backend, "status": "passed" if ran else "refused", "emitted": ran,
                    "expect_refusal": refusal, "refusal": copy.deepcopy(refusal),
                    "profiles": profiles, "baseline_match": True,
                }
            rows[name] = {"native": {"status": "passed", "roots": roots},
                          "source": {"sha256": entry["source_sha256"]}, "products": products}
        self.report = {
            "schema": "rusty-gopher-library-parity/v1",
            "compiler_sha256": self.identity["compiler_sha256"],
            "compiler_ref_supplied": self.identity["source"]["commit"], "toolchains": self.identity["toolchains"],
            "baseline_sha256": self.score["digest"](self.library["BASELINE"]),
            "reviewed_compiler_source": baseline["reviewed_compiler_source"], "rows": rows, "baseline_match": True,
            "counts": self.library["report_counts"](rows[name] for name in self.library["LIBRARIES"]),
            "control_counts": self.library["report_counts"]([rows[self.library["CONTROL"]]]),
        }

    def validate(self):
        return self.score["library_rows"](self.report, self.identity, self.library)

    def test_core_publication_rechecks_same_snapshot_after_consumer(self):
        for mutate in ("", "compiler", "library"):
            with self.subTest(mutate=mutate), tempfile.TemporaryDirectory() as temp:
                root = Path(temp).resolve()
                cli = root / "caller"
                cli.write_bytes(b"original compiler")
                cli.chmod(0o700)
                directory = root / "report"
                consumer = root / "consumer"
                consumer.mkdir()

                def library(*args, **kwargs):
                    self.assertEqual(args[args.index("--compiler") + 1], snapshot)
                    self.assertEqual(snapshot.read_bytes(), b"original compiler")
                    (directory / "library").mkdir()
                    (directory / "library/report.json").write_text("{}")
                    # Rebuilding the caller during the library row must leave the consumer pinned.
                    replacement = root / "replacement"
                    replacement.write_bytes(b"replacement compiler")
                    replacement.chmod(0o700)
                    replacement.replace(cli)

                def client(compiler, work, **kwargs):
                    self.assertEqual(compiler, snapshot)
                    self.assertEqual(compiler.read_bytes(), b"original compiler")
                    if mutate == "compiler":
                        snapshot.chmod(0o700)
                        snapshot.write_bytes(b"tampered private copy")
                    return {"finished": True}

                def load(path):
                    if Path(path).name == "library_parity.py":
                        return {"PROFILES": {}, "source_inventory": None}
                    return {"verify": client}

                read = Path.read_bytes

                def read_and_replace(path):
                    raw = read(path)
                    if mutate == "library" and path == directory / "library/report.json":
                        replacement = root / "other-report"
                        replacement.write_text('{"different":true}')
                        replacement.replace(path)
                    return raw

                support = self.score["run_core"].__globals__
                with mock.patch.dict(os.environ, {"GITHUB_ACTIONS": "false", "GITHUB_STEP_SUMMARY": ""}), \
                        mock.patch.object(Path, "read_bytes", read_and_replace), \
                        mock.patch.dict(support, {"toolchains": lambda _: {}, "run_path": load,
                                                  "library_rows": lambda *_: [], "consumer_rows": lambda *_: []}):
                    snapshot, observed = self.score["snapshot_core"](cli, os.environ, root, directory)
                    args = (snapshot, os.environ, {"PATH": "", "RUSTC": "rustc"}, directory, consumer, library, observed)
                    if mutate:
                        error = "stale qualification artifact" if mutate == "library" else "private Core compiler snapshot changed"
                        with self.assertRaisesRegex(ValueError, error):
                            self.score["run_core"](*args)
                    else:
                        self.score["run_core"](*args)
                    self.assertTrue((directory / "consumer.json").is_file())
                    self.assertEqual((directory / "scorecard.json").exists(), not mutate)

    def test_core_export_refuses_fifo_symlink_and_byte_budget(self):
        export = run_path(str(p.with_name("core_evidence.py")))["collect"]
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            source = root / "scratch"
            library = source / "report/library"
            library.mkdir(parents=True)
            (source / "parity.log").write_bytes(b"logs")
            (library / "go-env.stdout").write_bytes(b"123456789")
            (library / "go-version.stdout").write_bytes(b"12345")
            os.mkfifo(library / "cargo-version.stdout")
            (library / "go-varint").symlink_to(root, target_is_directory=True)
            dest = root / "export"
            with mock.patch.dict(export.__globals__, {"FILE_BYTES": 8, "TOTAL_BYTES": 8}):
                with self.assertRaisesRegex(ValueError, "incomplete Core evidence export") as raised:
                    export(source, dest, replay_exit=23)
            for invalid in ("go-env.stdout", "go-version.stdout", "cargo-version.stdout", "go-varint/go/list.stdout"):
                self.assertIn(invalid, str(raised.exception))
            self.assertEqual(list(dest.iterdir()), [dest / "parity.log"])

    def test_core_export_requires_the_backing_bytes_on_success(self):
        export = run_path(str(p.with_name("core_evidence.py")))["collect"]
        files = {"library/report.json": b"library\n", "consumer.json": b"consumer\n",
                 "compiler-build.json": b"compiler\n"}
        digests = {name: hashlib.sha256(raw).hexdigest() for name, raw in files.items()}
        cases = [(name, change) for name in files for change in ("missing", "altered", "omitted digest")]
        for name, change in [(None, None), *cases]:
            with self.subTest(name=name, change=change), tempfile.TemporaryDirectory() as temp:
                root = Path(temp)
                source = root / "scratch"
                report = source / "report"
                (report / "library").mkdir(parents=True)
                (source / "parity.log").write_bytes(b"logs")
                (report / "scorecard.md").write_text("coverage\n")
                backing = digests.copy()
                if change == "omitted digest":
                    del backing[name]
                (report / "scorecard.json").write_text(json.dumps({
                    "schema": "rusty-gopher-scorecard/v1", "lane": "core",
                    "evidence": {"identity": {"compiler_source": "core-build", "run": {"kind": "actions"}},
                                 "files": backing}, "rows": [],
                }))
                for relative, raw in files.items():
                    if relative != name or change != "missing":
                        (report / relative).write_bytes(raw + (b"changed" if relative == name and change == "altered" else b""))
                if name is None:
                    export(source, root / "success", replay_exit=0)
                    for relative, raw in files.items():
                        self.assertEqual((root / "success/report" / relative).read_bytes(), raw)
                else:
                    with self.assertRaisesRegex(ValueError, str(name)):
                        export(source, root / "refused", replay_exit=0)
                    export(source, root / "failed", replay_exit=23)
                    self.assertEqual((root / "failed/parity.log").read_bytes(), b"logs")

    def test_extended_tracks_shared_scorecard_inputs(self):
        path = p.resolve().parents[2] / ".github/workflows/qualification.yml"
        text = path.read_text()
        pr, push = text.split("\n  push:\n")
        events = {"pull_request": pr.split("\n  pull_request:\n")[1],
                  "main push": push.split("\n  schedule:\n")[0]}
        for event, config in events.items():
            paths = config.split("    paths:\n")[1].splitlines()
            for module in ("scorecard.py", "compiler_tree_inputs.py", "cohort_report.py"):
                with self.subTest(event=event, module=module):
                    self.assertIn(f"      - 'tooling/ci/{module}'", paths)

    def test_consumer_separate_profiles_and_custody(self):
        profiles = self.library["PROFILES"]
        selected = {name: self.report["rows"][name] for name in ("strictjson", "go-varint")}
        proof = {
            "roots": {name: sorted(r["declaration"] for r in row["native"]["roots"])
                      for name, row in selected.items()},
            "source_sha256": {k: v["source"]["sha256"] for k, v in selected.items()},
            "lock_sha256": "1" * 64, "private_imports_refused": 4,
            "private_members_refused": {"box_lib::g_Box.g_size": "E0616",
                                        "box_lib::g_Box.g_hidden": "E0624",
                                        "circle_lib::g_Buffer.g_size": "E0616"},
            "profiles": {k: {"matched": 16} for k in profiles},
            "regeneration": {k: [1, 2] for k in profiles},
            "heap_stack": {k: ["42", "hello"] for k in profiles},
            "heap_stack_oracle": {
                "native_argv": ["go", "run", "-trimpath", "-buildvcs=false",
                                "-gcflags=all=-d=variablemakethreshold=0", "."],
                "append_profile": "go1.26.3-linux-amd64-v1-heap",
            },
        }
        rows = self.score["consumer_rows"](proof, self.report, profiles)
        self.assertEqual([(r["name"], r["profile"]) for r in rows if r["status"] == "executed"],
                         [(n, k) for k in sorted(profiles)
                          for n in ("strictjson + go-varint", "regeneration", "heap stack")])
        self.assertEqual([(row["name"], row["profile"], row["detail"]) for row in rows
                          if row["status"] == "refused"],
                         [("private imports", "debug", "4 expected unresolved imports")] +
                         [(name, "debug", code) for name, code in sorted(proof["private_members_refused"].items())])
        for key in ("private_members_refused", "private_imports_refused", "heap_stack_oracle"):
            changed = copy.deepcopy(proof)
            del changed[key]
            with self.subTest(missing=key), self.assertRaises(ValueError):
                self.score["consumer_rows"](changed, self.report, profiles)
        for key in proof["private_members_refused"]:
            changed = copy.deepcopy(proof)
            del changed["private_members_refused"][key]
            with self.subTest(missing=key), self.assertRaises(ValueError):
                self.score["consumer_rows"](changed, self.report, profiles)
        for kind, key, value in (("private_members_refused", "box_lib::g_Box.g_size", "E0624"),
                                 ("private_members_refused", "other::g_Box.g_size", "E0616"),
                                 ("regeneration", "debug", [1]), ("heap_stack", "release", ["42"]),
                                 ("source_sha256", "go-varint", "9" * 64),
                                 ("source_sha256", "strictjson", "9" * 64),
                                 ("heap_stack_oracle", "native_argv", ["go", "run", "-trimpath", "-buildvcs=false", "."]),
                                 ("heap_stack_oracle", "append_profile", "go1.26.3-linux-amd64-v1"),
                                 ("profiles", "debug", {"matched": 15})):
            changed = copy.deepcopy(proof)
            changed[kind][key] = value
            with self.subTest(kind=kind, key=key), self.assertRaises(ValueError):
                self.score["consumer_rows"](changed, self.report, profiles)
        for kind in ("regeneration", "heap_stack", "profiles"):
            changed = copy.deepcopy(proof)
            del changed[kind]["release"]
            with self.subTest(kind=kind), self.assertRaises(ValueError):
                self.score["consumer_rows"](changed, self.report, profiles)

    def test_preserves_original_roots_and_unrun_refusal_profiles(self):
        rows = self.validate()
        totals = {backend: sum(row["original_roots"] or 0 for row in rows
                               if row["group"] == "staged libraries" and row["backend"] == backend
                               and row["profile"] == "debug")
                  for backend in ("legacy", "typed-ir")}
        self.assertEqual(totals, {"legacy": 17, "typed-ir": 10})
        self.assertEqual(sum(row["status"] == "refused" for row in rows), 1)
        self.assertEqual(sum(row["status"] == "unrun" for row in rows), 2)
        self.assertEqual(sum(row["original_roots"] or 0 for row in rows
                             if row["group"] == "typed control" and row["profile"] == "release"), 2)

    def test_missing_or_stale_compiler_digest(self):
        del self.report["compiler_sha256"]
        with self.assertRaisesRegex(ValueError, "missing or stale library compiler digest"):
            self.validate()
        self.report["compiler_sha256"] = "1" * 64
        with self.assertRaisesRegex(ValueError, "missing or stale library compiler digest"):
            self.validate()

    def test_unexpected_typed_refusal(self):
        self.report["rows"]["go-varint"]["products"]["typed-ir"]["refusal"]["reason"] = "different reason"
        with self.assertRaisesRegex(ValueError, "unexpected compiler refusal"):
            self.validate()

    def test_missing_test_name_and_false_zero(self):
        row = self.report["rows"]["go-varint"]
        roots = row["products"]["legacy"]["profiles"]["debug"]["roots"]
        root = roots.pop()
        with self.assertRaisesRegex(ValueError, "missing or different original roots"):
            self.validate()
        roots.append(root)
        row["native"]["roots"] = []
        row["products"]["legacy"]["profiles"]["debug"]["roots"] = []
        row["products"]["legacy"]["profiles"]["release"]["roots"] = []
        with self.assertRaisesRegex(ValueError, "false zero"):
            self.validate()

    def test_incorrect_aggregate_count(self):
        self.report["counts"]["legacy"]["full_suite_roots"] += 1
        with self.assertRaisesRegex(ValueError, "incorrect library parity counts"):
            self.validate()

    def test_duplicate_profile_rejected_before_counting(self):
        with tempfile.TemporaryDirectory() as temp:
            path = Path(temp) / "report.json"
            path.write_text('{"profiles": {"debug": {}, "release": {}, "debug": {}}}')
            with self.assertRaisesRegex(ValueError, "duplicate receipt field or profile"):
                self.score["read_json"](path)

    def test_stale_artifact_and_different_run(self):
        with tempfile.TemporaryDirectory() as temp:
            directory = Path(temp)
            file = directory / "report.json"
            file.write_text(json.dumps(self.report))
            receipt = self.score["stamp"](directory, ("report.json",), self.identity)
            validate = self.score["verify_stamp"]
            validate(directory, receipt, ("report.json",), self.identity)
            for section, key, value in (("run", "attempt", "3"), ("source", "tree", "0" * 40),
                                        ("toolchains", "rustc", "rustc 1.93.2")):
                changed = copy.deepcopy(self.identity)
                changed[section][key] = value
                with self.assertRaisesRegex(ValueError, "stale qualification artifact"):
                    validate(directory, receipt, ("report.json",), changed)
            file.write_text("{}")
            with self.assertRaisesRegex(ValueError, "stale qualification artifact"):
                validate(directory, receipt, ("report.json",), self.identity)


if __name__ == "__main__":
    unittest.main()
