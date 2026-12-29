"""Validate real source cohorts and negative controls without executing the weekly workloads."""
import csv
import copy
import hashlib
import runpy
import importlib.util
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import unittest
from unittest import mock

p = Path(__file__).with_name("cohort_report.py")


def attempt_binding(attempt):
    run = {"kind": "actions", "id": "42", "attempt": str(attempt), "repository": "tree-db/rusty-gopher"}
    build = {"invocation": "a" * 32, "identity": {"run": run}}
    return {"build_sha256": hashlib.sha256(json.dumps(build).encode()).hexdigest()}


BUILD = attempt_binding(1)
s = importlib.util.spec_from_file_location("cohort_report", p)
m = importlib.util.module_from_spec(s)
s.loader.exec_module(m)


class Reports(unittest.TestCase):
    def test_fixed_replay_rejects_hidden_treedb_edits_before_and_after(self):
        replay = m.load_fixed_stock_replay()
        main = replay["main"]
        checked = replay["checked"]
        for mutation in ("clean", "tracked before", "ignored before", "tracked during"):
            with self.subTest(mutation=mutation), tempfile.TemporaryDirectory() as temp:
                root = Path(temp).resolve()
                tree = root / "upstream"
                tree.mkdir()

                def git(*args):
                    return subprocess.check_output(["git", *args], cwd=tree, text=True).strip()

                git("init", "-q")
                source = tree / "package.go"
                source.write_text("package original\n")
                (tree / ".gitignore").write_text("extra.go\n")
                git("add", "package.go", ".gitignore")
                git("-c", "user.email=fixture@example.test", "-c", "user.name=Fixture",
                    "-c", "commit.gpgsign=false", "commit", "-qm", "Fixture")
                commit = git("rev-parse", "HEAD")
                git("update-index", "--assume-unchanged", "package.go")

                def mutate():
                    if mutation == "ignored before":
                        (tree / "extra.go").write_text("package original\nconst Changed = 1\n")
                    else:
                        source.write_text("package changed!\n")
                    self.assertEqual(git("status", "--porcelain", "--untracked-files=all"), "")

                if mutation.endswith("before"):
                    mutate()
                compiler = root / "compiler"
                compiler.touch(mode=0o700)
                out = root / "out"

                def check_tool(args, *, env):
                    versions = {("go", "env", "GOROOT"): str(root),
                                ("go", "version"): "go version go1.26.3 linux/amd64",
                                ("rustc", "--version"): "rustc 1.93.1 (fixture)"}
                    return versions[tuple(args)] if tuple(args) in versions else checked(args, env=env)

                stock_checks = []

                def verify_stock(*_):
                    if mutation == "tracked during" and not stock_checks:
                        mutate()
                    stock_checks.append(True)
                    return 0

                argv = ["replay.py", "--compiler", str(compiler), "--expected-compiler-sha",
                        m.SCORE["digest"](compiler), "--compiler-ref", commit, "--build-sha256", BUILD["build_sha256"],
                        "--treedb", str(tree), "--out", str(out), "--go-cache", str(root)]
                with mock.patch.object(sys, "argv", argv), mock.patch.dict(os.environ, {"GOMODCACHE": str(root)}), \
                        mock.patch.dict(main.__globals__, {"SOURCE_PIN": commit, "checked": check_tool,
                                                          "verify_stock": verify_stock, "load_cohorts": lambda: {"stock": []}}):
                    if mutation == "clean":
                        self.assertEqual(main(), 0)
                    else:
                        with self.assertRaisesRegex(ValueError, r"TreeDB.*(package\.go|extra\.go)"):
                            main()
                if mutation == "clean":
                    self.assertEqual(json.loads((out / "completion.json").read_bytes()), {
                        **BUILD, "schema": "rusty-gopher-fixed-27-completion-v1",
                        "metadata_sha256": m.SCORE["digest"](out / "metadata.json"),
                        "ledgers": {name: m.SCORE["digest"](out / name)
                                    for name in ("admission.tsv", "native.tsv", "original-roots.tsv")},
                    })
                    continue
                self.assertEqual(out.exists(), mutation.endswith("during"))
                self.assertFalse((out / "completion.json").exists())

    def test_tutorial_batch_requires_agreed_runtime_outcomes(self):
        profile = "heap"
        pins = m.SCORE["read_json"](m.ROOT / "audits/go-by-example/provenance.json")["input"]
        identity = {**BUILD, "compiler_sha256": "a" * 64, "source": {"commit": "b" * 40, "tree": "c" * 40},
                    "toolchains": {"go": "test-go", "rustc": "test-rustc"}}
        receipts = {**BUILD, "compiler_sha256": identity["compiler_sha256"], "profile": profile,
                    "compiler_commit": "b" * 40, "compiler_tree": "c" * 40}
        lesson = {"id": "fixture", "profile": profile, "go_path": "examples/fixture/fixture.go",
                  "go_sha256": "b" * 64, "git_blob": "a" * 40}
        asset = {"path": "examples/fixture/folder/data", "git_blob": "e" * 40, "bytes": 4, "sha256": "d" * 64}
        row = {**receipts, "auxiliary_inputs": [asset], "id": lesson["id"], "status": "verified",
               "admission": {**lesson, "status": "admitted", "exit": 0},
               "native": {**lesson, "status": "verified", "stage": "runtime",
                          "outcomes": {name: {"exit": 0, "stdout_sha256": hashlib.sha256(b"ok").hexdigest(),
                                              "stderr_sha256": hashlib.sha256(b"").hexdigest()}
                                       for name in ("go", "debug", "release")}}}
        summary = {**receipts, "schema": "rusty-gopher-gbe-pure-batch-v1", "compiler_unchanged": True,
                   "upstream_commit": pins["commit"], "upstream_tree": pins["tree"],
                   "go": "test-go", "rust": "test-rustc", "selected": [lesson["id"]], "counts": {"verified": 1}}
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            audit = root / "audits/go-by-example"
            audit.mkdir(parents=True)
            (audit / "provenance.json").write_text(json.dumps({"input": pins}))
            (audit / "batch-safe-run.txt").write_text(f"{profile} {lesson['id']}\n")
            batch = root / profile
            (audit / "source-index.json").write_text(json.dumps([
                {"path": lesson["go_path"], "sha": lesson["git_blob"], "size": 10}]))
            (audit / "auxiliary-index.json").write_text(json.dumps([
                {"path": asset["path"], "sha": asset["git_blob"], "size": 4},
                {"path": "go.mod", "sha": "f" * 40, "size": 12}]))
            baseline = audit / "coverage-b728bb0/ledger.tsv"
            baseline.parent.mkdir()
            baseline.write_text("lesson\tupstream_blob\tgo_source_sha256\nfixture\t" +
                                lesson["git_blob"] + "\t" + lesson["go_sha256"] + "\n")
            streams = batch / "transcripts/fixture"
            streams.mkdir(parents=True)
            for mode in ("go", "debug", "release"):
                (streams / f"{mode}.stdout").write_bytes(b"ok")
                (streams / f"{mode}.stderr").write_bytes(b"")

            def write(result):
                raw = (json.dumps(result) + "\n").encode()
                (batch / "results.jsonl").write_bytes(raw)
                (batch / "summary.json").write_text(json.dumps(
                    {**summary, "results_sha256": hashlib.sha256(raw).hexdigest()}))

            with mock.patch.object(m, "ROOT", root):
                write(row)
                self.assertEqual([result["status"] for result in m.tutorial_batch_rows(root, profile, identity)],
                                 ["executed"])
                with self.assertRaisesRegex(ValueError, "stale tutorial batch"):
                    m.tutorial_batch_rows(root, profile, {**identity, **attempt_binding(2)})
                for stream in list(streams.iterdir()):
                    expected = stream.read_bytes()
                    stream.unlink()
                    with self.subTest(missing=stream.name), self.assertRaisesRegex(ValueError, "fixture"):
                        m.tutorial_batch_rows(root, profile, identity)
                    stream.write_bytes(b"changed")
                    with self.subTest(changed=stream.name), self.assertRaisesRegex(ValueError, "fixture"):
                        m.tutorial_batch_rows(root, profile, identity)
                    stream.write_bytes(expected)
                for field, value in (
                        (("build_sha256",), "2" * 64), (("admission", "go_path"), "other.go"),
                        (("native", "git_blob"), "f" * 40), (("native", "go_sha256"), "0" * 64),
                        (("auxiliary_inputs",), []), (("auxiliary_inputs",), [asset, asset]),
                        (("auxiliary_inputs", 0, "git_blob"), "f" * 40), (("auxiliary_inputs", 0, "bytes"), 8),
                        (("admission", "status"), "refused"), (("admission", "exit"), True),
                        (("native", "id"), "different"), (("native", "status"), "runtime-difference"),
                        (("native", "outcomes"), None),
                        (("native", "outcomes", "benchmark"), row["native"]["outcomes"]["debug"]),
                        (("native", "outcomes", "release"), None),
                        (("native", "outcomes", "debug", "exit"), False),
                        (("native", "outcomes", "go", "exit"), 1),
                        (("native", "outcomes", "release", "stdout_sha256"), "3" * 64),
                        (("native", "outcomes", "go", "stderr_sha256"), "not-a-digest")):
                    changed = copy.deepcopy(row)
                    target = changed
                    for key in field[:-1]:
                        target = target[key]
                    target[field[-1]] = value
                    write(changed)
                    with self.subTest(field=field, value=value), self.assertRaisesRegex(ValueError, "fixture"):
                        m.tutorial_batch_rows(root, profile, identity)

    def test_direct_publication_refuses_changed_tracked_checkout(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp).resolve()

            def git(*args):
                return subprocess.check_output(["git", *args], cwd=root, text=True).strip()

            git("init", "-q")
            tracked = root / "fixture.go"
            tracked.write_text("package original\n")
            git("add", "fixture.go")
            git("-c", "user.email=fixture@example.test", "-c", "user.name=Fixture",
                "-c", "commit.gpgsign=false", "commit", "-qm", "Fixture")
            source = {"commit": git("rev-parse", "HEAD"), "tree": git("rev-parse", "HEAD^{tree}")}
            compiler = root / "compiler"
            compiler.write_bytes(b"original compiler")
            reports = root / "reports"
            reports.mkdir()
            for name in ("admission.tsv", "native.tsv", "original-roots.tsv", "metadata.json", "completion.json", "counts.json",
                         "stock.tsv", "treedb.tsv", "stock-files.tsv"):
                (reports / name).write_text("{}")
            env = {"GITHUB_ACTIONS": "true", "GITHUB_SHA": source["commit"], "GITHUB_RUN_ID": "42",
                   "GITHUB_RUN_ATTEMPT": "1", "GITHUB_REPOSITORY": "tree-db/rusty-gopher"}
            identity_globals = m.SCORE["identity"].__globals__
            with mock.patch.dict(os.environ, env), \
                    mock.patch.dict(identity_globals, {"ROOT": root, "toolchains": lambda _: {}}), \
                    mock.patch.object(m, "ROOT", root), \
                    mock.patch.object(m, "fixed", return_value={}), \
                    mock.patch.object(m, "fixed_score_rows", return_value=[]), \
                    mock.patch.dict(m.SCORE, {"publish": mock.Mock()}):
                identity = m.SCORE["identity"](compiler, os.environ)
                for name, value in {"compiler-commit": source["commit"], "compiler-tree": source["tree"],
                                    "compiler-sha256": identity["compiler_sha256"]}.items():
                    (reports / name).write_text(value + "\n")
                receipt = reports / "compiler-build.json"
                build = {"lane": "fixed-27", "identity": identity, "invocation": "a" * 32}
                receipt.write_text(json.dumps(build))
                m.publish_extended("fixed-27", reports, compiler)
                m.SCORE["publish"].assert_called_once()
                m.SCORE["publish"].reset_mock()

                def replace_admission(snapshot, identity):
                    (reports / "admission.tsv").write_text("changed")
                    self.assertEqual((snapshot / "admission.tsv").read_text(), "{}")
                    return []

                with mock.patch.object(m, "fixed_score_rows", side_effect=replace_admission):
                    with self.assertRaisesRegex(ValueError, "stale qualification artifact"):
                        m.publish_extended("fixed-27", reports, compiler)
                (reports / "admission.tsv").write_text("{}")
                m.SCORE["publish"].assert_not_called()
                # Git metadata, raw reports and the compiler build receipt all remain valid.
                git("update-index", "--assume-unchanged", "fixture.go")
                tracked.write_text("package changed\n")
                self.assertEqual(git("rev-parse", "HEAD"), source["commit"])
                self.assertEqual(git("diff", "--name-only", "HEAD"), "")
                with self.assertRaisesRegex(ValueError, "tracked qualification.*fixture.go"):
                    m.publish_extended("fixed-27", reports, compiler)
                tracked.write_text("package original\n")
                tracked.chmod(0o755)
                with self.assertRaisesRegex(ValueError, "tracked qualification.*mode differs"):
                    m.publish_extended("fixed-27", reports, compiler)
                tracked.chmod(0o644)
                before = git("rev-parse", "HEAD")

                def changed_after_rows(*args):
                    tracked.write_text("package changed\n")
                    return []

                with mock.patch.object(m, "fixed_score_rows", side_effect=changed_after_rows):
                    with self.assertRaisesRegex(ValueError, "tracked qualification.*fixture.go"):
                        m.publish_extended("fixed-27", reports, compiler)
                self.assertEqual(git("rev-parse", "HEAD"), before)
                m.SCORE["publish"].assert_not_called()
                self.assertEqual((reports / "native.tsv").read_text(), "{}")

    def test_tutorial_census_requires_same_binary_and_both_ledgers(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            raw, dest = root / "raw", root / "reports"
            source = raw / "replay-default"
            source.mkdir(parents=True)
            pins = m.SCORE["read_json"](m.ROOT / "audits/go-by-example/provenance.json")["input"]
            identity = {**BUILD, "compiler_sha256": "1" * 64, "source": {"commit": "2" * 40, "tree": "3" * 40}}
            digests = {}
            for name in ("admission.jsonl", "native.jsonl"):
                (source / name).write_text(name)
                digests[name] = m.SCORE["digest"](source / name)
            proof = {**BUILD, "schema": "rusty-gopher-gbe-census-v1", "compiler_sha256": identity["compiler_sha256"],
                     "compiler_commit": "2" * 40, "compiler_tree": "3" * 40, "upstream_commit": pins["commit"],
                     "upstream_tree": pins["tree"], "ledgers": digests}
            (source / "census.json").write_text(json.dumps(proof))
            runpy.run_path(str(p.with_name("collect_tutorial.py")))["collect"]("all", raw, dest)
            m.verify_census(dest, identity)
            with self.assertRaisesRegex(ValueError, "stale tutorial census"):
                m.verify_census(dest, {**identity, **attempt_binding(2)})
            for key in ("compiler_tree", "compiler_sha256", "compiler_commit", "upstream_tree", "upstream_commit"):
                (dest / "census.json").write_text(json.dumps({**proof, key: "0" * len(proof[key])}))
                with self.subTest(key=key), self.assertRaisesRegex(ValueError, "stale tutorial census"):
                    m.verify_census(dest, identity)
            (dest / "census.json").write_text(json.dumps(proof))
            for name in digests:
                (dest / name).write_text("changed")
                with self.subTest(name=name), self.assertRaisesRegex(ValueError, "stale tutorial census"):
                    m.verify_census(dest, identity)
                (dest / name).write_text(name)

    def test_tutorial_compiler_tree_sidecar_requires_same_tracked_checkout(self):
        producer = p.with_name("extended.sh").read_text()
        functions = producer[producer.index("compiler_tree_candidate() {"):producer.index("\nsha=$(git --no-replace-objects rev-parse HEAD)")]
        # Run only the production helpers. The mocked Git calls never touch a
        # checkout; no toolchain, lesson, benchmark, output or compiler executes.
        probe = """\
set -euo pipefail
expected=1111111111111111111111111111111111111111
current=$expected
tree=2222222222222222222222222222222222222222
clean=1
inputs_clean=1
GIT_NO_REPLACE_OBJECTS=0
python3() {
  [[ $GIT_NO_REPLACE_OBJECTS == 1 ]] || return 2
  [[ "$*" == "-IB tooling/ci/compiler_tree_inputs.py $expected" && $inputs_clean == 1 ]]
}
git() {
  [[ $GIT_NO_REPLACE_OBJECTS == 1 ]] || return 2
  case "$*" in
    "rev-parse --verify HEAD^{commit}") printf '%s\\n' "$current" ;;
    "diff --quiet $expected --") [[ $clean == 1 ]] ;;
    "rev-parse --verify $expected^{tree}") printf '%s\\n' "$tree" ;;
    *) return 2 ;;
  esac
}
before=$(compiler_tree_candidate "$expected")
[[ $(confirmed_compiler_tree "$expected" "$before") == "$tree" ]]
clean=0
[[ -z $(confirmed_compiler_tree "$expected" "$before") ]]
! compiler_tree_candidate "$expected"
clean=1
inputs_clean=0
[[ -z $(confirmed_compiler_tree "$expected" "$before") ]]
! compiler_tree_candidate "$expected"
inputs_clean=1
[[ -z $(confirmed_compiler_tree "$expected" "") ]]
current=3333333333333333333333333333333333333333
[[ -z $(confirmed_compiler_tree "$expected" "$before") ]]
current=$expected
tree=4444444444444444444444444444444444444444
[[ -z $(confirmed_compiler_tree "$expected" "$before") ]]
"""
        run = subprocess.run(["bash", "-c", functions + "\n" + probe], capture_output=True, text=True)
        self.assertEqual(run.returncode, 0, run.stderr)
        self.assertEqual(run.stdout, "")
        self.assertLess(producer.index('compiler_tree_before=$(compiler_tree_candidate "$sha")'),
                        producer.index('go build -p 2 -trimpath -buildvcs=false'))
        self.assertLess(producer.index('go build -p 2 -trimpath -buildvcs=false'),
                        producer.index('>"$work/reports/compiler-tree"'))

    def test_tutorial_compiler_tree_inputs_are_exact_and_scoped(self):
        support = runpy.run_path(str(p.with_name("compiler_tree_inputs.py")))
        verify, blob = support["verify_inputs"], support["git_blob"]
        root, goroot = Path("/mock/repo"), Path("/mock/toolchain")
        env = support["BUILD_ENV"].copy()
        mod = {"Path": "example.invalid/go2rust", "Main": True, "Dir": str(root)}
        stock = {"Standard": True, "Goroot": True, "Dir": str(goroot/"src/strings")}
        main = {"Module": mod.copy(), "ImportPath": "example.invalid/go2rust", "Name": "main",
                "Dir": str(root), "GoFiles": ["main.go"], "IgnoredGoFiles": ["debug.go"]}
        dep = {"Module": mod.copy(), "ImportPath": "example.invalid/go2rust/internal/compiler",
               "Dir": str(root/"internal/compiler"), "DepOnly": True, "GoFiles": ["emit.go"],
               "EmbedFiles": ["runtime/emit.rs"]}
        files = {"go.mod": b"module descriptor", "main.go": b"main",
                 "internal/compiler/emit.go": b"emit", "internal/compiler/runtime/emit.rs": b"embed",
                 "go.work": b"ambient but disabled", "debug.go": b"not selected",
                 ".ci-inputs/fixture/main.go": b"independent checkout"}
        tracked = {n: blob(files[n]) for n in
                   ("go.mod", "main.go", "internal/compiler/emit.go", "internal/compiler/runtime/emit.rs")}

        def check():
            return verify(root, goroot, str(root/"go.mod"), env, [stock, dep, main],
                          tracked, files.__getitem__, files.__contains__)

        self.assertEqual(check(), tracked.keys())
        for name, field in (("generated.go", "GoFiles"), ("ignored-but-selected.go", "GoFiles"),
                            ("more.rs", "EmbedFiles"), ("wrapper.syso", "SysoFiles")):
            with self.subTest(name=name):
                main.setdefault(field, []).append(name)
                with self.assertRaisesRegex(ValueError, "not tracked"):
                    check()
                main[field].pop()
        files["default.pgo"] = b"auto-selected PGO"
        with self.assertRaisesRegex(ValueError, "default.pgo"):
            check()
        del files["default.pgo"]
        files["internal/compiler/runtime/emit.rs"] = b"changed"
        with self.assertRaisesRegex(ValueError, "bytes differ"):
            check()
        files["internal/compiler/runtime/emit.rs"] = b"embed"
        for key, value in (("GOFLAGS", "-overlay=elsewhere"), ("GOENV", "/mock/user-env"),
                           ("GOWORK", "/mock/go.work")):
            with self.subTest(key=key):
                old = env[key]
                env[key] = value
                try:
                    with self.assertRaisesRegex(ValueError, key):
                        check()
                finally:
                    env[key] = old
        dep["Module"]["Main"] = False
        with self.assertRaisesRegex(ValueError, "outside the compiler main module"):
            check()
        dep["Module"]["Main"] = True
        with self.assertRaisesRegex(ValueError, "unexpected active Go module"):
            verify(root, goroot, "/mock/other/go.mod", env, [stock, dep, main],
                   tracked, files.__getitem__, files.__contains__)

    def test_fixed_profile_and_replay_identity(self):
        replay = m.load_fixed_stock_replay()
        frozen = replay["COHORTS"]
        identity = {**BUILD, "source": {"commit": "a" * 40}, "compiler_sha256": "b" * 64,
                    "toolchains": {"go": "test-go", "rustc": "test-rustc"}}
        manifests = ("stock.tsv", "treedb.tsv", "stock-files.tsv")
        pins = {
            "stock_manifest_sha256": replay["PIN"]["stock"][1],
            "treedb_manifest_sha256": replay["PIN"]["treedb"][1],
            "treedb_source_pin": replay["SOURCE_PIN"],
            "stock_files_sha256": replay["STOCK_FILES_SHA"],
            "stock_original_distribution_sha256": replay["STOCK_ARCHIVE_SHA"],
            "stock_files_verified": len((frozen / "stock-files.tsv").read_bytes().splitlines()) - 1,
            "modes": ["omit", "unit-examples"],
        }
        metadata = {**pins, "compiler_ref_supplied": "a" * 40, "compiler_sha256": "b" * 64,
                    "stock_go": "test-go", "rustc": "test-rustc", "native_requested": True}
        with tempfile.TemporaryDirectory() as tmp:
            out = Path(tmp)
            for name in manifests:
                shutil.copyfile(frozen / name, out / name)
            for name in ("admission.tsv", "original-roots.tsv", "native.tsv"):
                shutil.copyfile(frozen / "coverage-48c836e" / name, out / name)
            receipt = out / "metadata.json"
            receipt.write_text(json.dumps(metadata))
            ledgers = ("admission.tsv", "native.tsv", "original-roots.tsv")
            completion = out / "completion.json"
            proof = {**BUILD, "schema": "rusty-gopher-fixed-27-completion-v1",
                     "metadata_sha256": m.SCORE["digest"](receipt),
                     "ledgers": {name: m.SCORE["digest"](out / name) for name in ledgers}}
            completion.write_text(json.dumps(proof))
            rows = m.fixed_score_rows(out, identity)
            with self.assertRaisesRegex(ValueError, "stale fixed-27 replay"):
                m.fixed_score_rows(out, {**identity, **attempt_binding(2)})
            self.assertTrue(any(row["profile"].startswith("heap-purego/") for row in rows))
            for key in pins:
                with self.subTest(key=key):
                    receipt.write_text(json.dumps({**metadata, key: None}))
                    with self.assertRaisesRegex(ValueError, "fixed-27 replay"):
                        m.fixed_score_rows(out, identity)
            receipt.write_text(json.dumps(metadata))
            for name in ("metadata.json", *ledgers, "completion.json"):
                with self.subTest(receipt_file=name):
                    path = out / name
                    original = path.read_bytes()
                    if name == "completion.json":
                        path.unlink()
                    else:
                        path.write_bytes(original.replace(b"\n", b"\r\n") + (b"\n" if b"\n" not in original else b""))
                    with self.assertRaisesRegex(ValueError, "fixed-27 replay completion"):
                        m.fixed_score_rows(out, identity)
                    path.write_bytes(original)
            for name in manifests:
                with self.subTest(manifest=name):
                    path = out / name
                    original = path.read_bytes()
                    path.write_bytes(original + b"\n")
                    with self.assertRaisesRegex(ValueError, "fixed-27 replay"):
                        m.fixed_score_rows(out, identity)
                    path.write_bytes(original)
            admission = out / "admission.tsv"
            good = admission.read_text()
            for mode in pins["modes"]:
                for wrong in ("default", "unknown"):
                    changed = good.replace(f"\tpurego\t{mode}\t", f"\t{wrong}\t{mode}\t", 1)
                    self.assertNotEqual(changed, good)
                    admission.write_text(changed)
                    proof["ledgers"]["admission.tsv"] = m.SCORE["digest"](admission)
                    completion.write_text(json.dumps(proof))
                    for validate in (m.fixed, lambda path: m.fixed_score_rows(path, identity)):
                        with self.subTest(mode=mode, wrong=wrong), self.assertRaisesRegex(ValueError, "profile"):
                            validate(out)

    def test_unreviewed_suite_cannot_be_promoted_by_matching_results(self):
        key = ("stock", "example", "unit-examples")
        rows = [{"cohort": key[0], "package": key[1], "mode": key[2], "rust_profile": profile,
                 "status": "original-roots-pass", "exit": "0", "original_roots_selected": "1",
                 "original_roots_omitted": ""} for profile in ("go", "debug", "release")]
        with self.assertRaisesRegex(ValueError, "unreviewed"):
            m.native_coverage({key}, rows, {("stock", "example", "TestOriginal")})
        unrun = {**rows[0], "rust_profile": "none", "status": "new-suite-awaiting-source-inspection"}
        self.assertEqual(m.native_coverage({key}, [unrun], set())["unreviewed_emitted_suites"], 1)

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
            native.write_text(good + good.splitlines()[1] + "\n")
            with self.assertRaisesRegex(ValueError, "duplicate native profile"):
                m.fixed(out)
            native.write_text(good)
            roots = out/"original-roots.tsv"
            good_roots = roots.read_text()
            roots.write_text(good_roots + good_roots.splitlines()[1] + "\n")
            with self.assertRaisesRegex(ValueError, "duplicate fixed original root"):
                m.fixed(out)
            roots.write_text("\n".join(good_roots.splitlines()[:-1]) + "\n")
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
            safe = set((m.ROOT / "audits/go-by-example/safe-run.txt").read_text().splitlines())
            n = [{"id": r["id"], "status": "verified" if r["id"] in safe else "both-build-not-run"}
                 for r in a if r["status"] == "admitted"]
            previously_admitted = next(row for row in a if row["status"] == "admitted")
            original = previously_admitted.copy()
            def write(file, rows):
                (out/file).write_text("".join(json.dumps(r)+"\n" for r in rows))
            write("admission.jsonl", a)
            write("native.jsonl", n)
            self.assertEqual(m.tutorial(out)["admission"]["admitted"], 75)
            for before, after in (("verified", "both-build-not-run"), ("both-build-not-run", "verified")):
                result = next(row for row in n if row["status"] == before)
                result["status"] = after
                write("native.jsonl", n)
                with self.subTest(status=after), self.assertRaisesRegex(ValueError, "allowlist"):
                    m.tutorial(out)
                result["status"] = before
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
            special_detail = special["diagnostic"]["detail"]
            special["diagnostic"]["detail"] += "\nno Go files in fmt"
            write("admission.jsonl", a)
            with self.assertRaisesRegex(ValueError, "unexpected Go loader"):
                m.tutorial(out)
            special["diagnostic"]["detail"] = special_detail
            previously_admitted.update(status="refused", diagnostic={"code": "unsupported-language-feature"})
            write("admission.jsonl", a)
            with self.assertRaisesRegex(ValueError, "lost previous admissions"):
                m.tutorial(out)
            previously_admitted.clear()
            previously_admitted.update(original)
            a[0]["status"]="infrastructure"
            write("admission.jsonl", a)
            with self.assertRaisesRegex(ValueError, "non-compiler"):
                m.tutorial(out)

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


if __name__ == "__main__":
    unittest.main()
