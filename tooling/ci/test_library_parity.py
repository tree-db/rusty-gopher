"""Negative controls for staged library proof collection. Run with python3 -IB."""
import contextlib
import hashlib
import io
import json
import os
from pathlib import Path
import runpy
import sys
import tempfile
import unittest
from unittest import mock


m = runpy.run_path(str(Path(__file__).with_name("library_parity.py")))
Failure = m["Failure"]
ROOTS = {"p_package::f_file::g_TestOne": ("example.test/lib", "lib_test.go", "TestOne"),
         "p_package::f_file::g_TestTwo": ("example.test/lib", "lib_test.go", "TestTwo")}


def retained_profile(directory, mode):
    (directory / f"{mode}-sources.d").write_bytes(b"source")
    return dict(full_suite=True, executed=True, sources_sha256=hashlib.sha256(b"source").hexdigest())


def libtest(names):
    return (f"\nrunning {len(names)} tests\n" +
            "".join(f"test {name} ... ok\n" for name in names) +
            f"\ntest result: ok. {len(names)} passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.00s\n").encode()


class NegativeChecks(unittest.TestCase):
    def failure(self, kind, collect, *args):
        with self.assertRaises(Failure) as ctx:
            collect(*args)
        self.assertEqual(ctx.exception.kind, kind)


class BuildEvidence(NegativeChecks):
    def test_manifest_structure(self):
        with tempfile.TemporaryDirectory() as tmp:
            crate = Path(tmp).resolve()
            manifest = crate / "go2rust-manifest.json"
            header = {"schema": "go2rust-manifest/v1"}
            row = {"go": "x.go", "rust": "x.rs", "role": "production", "sha256": "hash", "package": None}
            for bad in (None, [], {**header, "files": {}}, {**header, "files": [None]},
                        {**header, "files": [row]}):
                manifest.write_text(json.dumps(bad))
                self.failure("invalid-evidence", m["read_manifest"], crate, {}, {}, "legacy")

    def test_emitter_counterpart_identity(self):
        with tempfile.TemporaryDirectory() as tmp:
            crate = Path(tmp).resolve()
            (crate / "go2rust-typed-ir.json").touch()
            files = {f"{stem}_test.go": {"sha256": stem} for stem in ("counter", "outer")}
            metadata = {"package": "example.test/p", "files": {
                name: {"package": "example.test/p"} for name in files}}
            rows = [dict(go=name, rust="src/go/" + name[:-3] + ".rs", role="test",
                         package="example.test/p", **info) for name, info in files.items()]
            manifest = crate / "go2rust-manifest.json"

            def write():
                manifest.write_text(json.dumps({"schema": "go2rust-manifest/v1",
                                               "backend": "typed-ir", "files": rows}))

            (crate / "src/go").mkdir(parents=True)
            for path in ("src/go_test_main.rs", "src/runtime.rs", *(row["rust"] for row in rows)):
                (crate / path).touch()
            write()
            args = crate, files, metadata, "typed-ir"
            self.assertEqual(set(m["read_manifest"](*args)), set(files))
            original = rows[1]["rust"]
            for path in ("src/go_test_main.rs", "src/runtime.rs", "src/go/../go/outer_test.rs"):
                with self.subTest(path=path):
                    rows[1]["rust"] = path
                    write()
                    self.failure("invalid-source-map", m["read_manifest"], *args)
            rows[0]["rust"], rows[1]["rust"] = original, rows[0]["rust"]
            write()
            self.failure("invalid-source-map", m["read_manifest"], *args)

    def test_legacy_requires_standard_libtest(self):
        with tempfile.TemporaryDirectory() as tmp:
            manifest = Path(tmp) / "Cargo.toml"
            for settings in ("", "[lib]", "[lib]\ntest = true\nharness = true"):
                manifest.write_text(settings)
                m["check_default_profiles"](manifest)
            for settings in ("harness = false", "harness = 1", 'harness = "true"', "test = false"):
                with self.subTest(settings=settings):
                    manifest.write_text("[lib]\n" + settings)
                    self.failure("invalid-test-executable", m["check_default_profiles"], manifest)

    def test_profile_overrides_outside_artifact_fields(self):
        with tempfile.TemporaryDirectory() as tmp:
            manifest = Path(tmp) / "Cargo.toml"
            manifest.write_text('[package.metadata.profile]\nname = "test"\n')
            m["check_default_profiles"](manifest)
            for override in ('[profile.test]\nstrip="debuginfo"', '[profile.release.build-override]\ndebug=true',
                             '"profile".dev.incremental = true'):
                manifest.write_text(override)
                self.failure("invalid-test-executable", m["check_default_profiles"], manifest)

    def test_product_error_is_local(self):
        def qualify(result):
            if "malformed" in result:
                raise AttributeError("invalid nested receipt")
            result["status"] = "passed"

        first, second = {"malformed": True}, {}
        collect = m["collect_product"]
        with mock.patch.dict(collect.__globals__, qualify_product=qualify):
            collect(first)
            collect(second)
        self.assertEqual(first["status"], "failed")
        self.assertFalse(first["baseline_match"])
        self.assertEqual(second["status"], "passed")

    def test_direct_links_include_test_entry_and_runtime(self):
        crate = Path("crate")
        harness = crate / "src/go_test_main.rs"
        mapped = {"test.go": {"rust": "src/test.rs"}}
        typed = {harness, crate / "src/go_testing.rs", crate / "src/go_test_report.rs",
                 crate / "src/go_exit.rs"}
        for entry, required in ((harness, typed), (None, {crate / "src/lib.rs"})):
            linked = required | {crate / "src/test.rs"}
            m["verify_test_links"](crate, mapped, linked, entry)
            for path in linked:
                self.failure("invalid-source-map", m["verify_test_links"],
                             crate, mapped, linked - {path}, entry)

    def test_artifact_owned_by_selected_test(self):
        with tempfile.TemporaryDirectory() as tmp:
            crate = Path(tmp).resolve()
            harness = crate / "src/go_test_main.rs"
            target = crate / "target"
            exe = target / "debug/deps/original_go-1"
            exe.parent.mkdir(parents=True)
            exe.touch(mode=0o700)
            spec = {"kind": ["test"], "name": "original_go", "src_path": str(harness)}
            debug = dict(test=True, opt_level="0", debuginfo=2, debug_assertions=True, overflow_checks=True)
            artifact = {"reason": "compiler-artifact", "target": spec, "profile": debug,
                        "manifest_path": str(crate / "Cargo.toml"), "package_id": "local",
                        "executable": str(exe)}

            def select(change, success=True):
                finished = {"reason": "build-finished", "success": success}
                raw = (json.dumps({**artifact, **change}) + "\n" + json.dumps(finished)).encode()
                return m["test_executable"](raw, crate, target, "debug", "local", harness)

            self.assertEqual(select({}), exe)
            for change in ({"package_id": "other"}, {"profile": {"test": 1}},
                           {"manifest_path": "other"}, {"target": {**spec, "kind": "test"}}):
                self.failure("invalid-test-executable", select, change)
            self.failure("invalid-test-executable", select, {}, 1)

    def test_effective_cargo_profile(self):
        with tempfile.TemporaryDirectory() as tmp:
            crate = Path(tmp).resolve()
            target = crate / "target"
            for mode, level, info, checks in (("debug", "0", 2, True), ("release", "3", 0, False)):
                exe = target / mode / "deps/library-1"
                exe.parent.mkdir(parents=True)
                exe.touch(mode=0o700)
                expected = dict(test=True, opt_level=level, debuginfo=info,
                                debug_assertions=checks, overflow_checks=checks)

                def select(profile):
                    artifact = {"reason": "compiler-artifact", "package_id": "local",
                                "manifest_path": str(crate / "Cargo.toml"), "profile": profile,
                                "target": {"kind": ["lib"], "src_path": str(crate / "src/lib.rs")},
                                "executable": str(exe)}
                    raw = (json.dumps(artifact) + '\n{"reason":"build-finished","success":true}').encode()
                    return m["test_executable"](raw, crate, target, mode, "local", None)

                self.assertEqual(select(expected), exe)
                for key, different in (("opt_level", "0" if mode == "release" else "3"),
                                       ("debug_assertions", not checks), ("overflow_checks", not checks),
                                       ("debuginfo", 2 - info), ("test", False)):
                    wrong_type = float(info) if key == "debuginfo" else int(expected[key])
                    for value in (different, wrong_type, None):
                        with self.subTest(mode=mode, key=key, value=value):
                            bad = expected.copy()
                            if value is None:
                                bad.pop(key)
                            else:
                                bad[key] = value
                            self.failure("invalid-test-executable", select, bad)

    def test_baseline_structure(self):
        base = m["load_baseline"]()
        entry = base["rows"]["go-wordwrap"]
        for bad in (None, {**entry, "roots": []}, {**entry, "expect": []},
                    {**entry, "roots": {"bad": "x"}}):
            base["rows"]["go-wordwrap"] = bad
            self.failure("invalid-baseline", m["load_baseline"], json.dumps(base).encode())

    def test_changes_between_profiles_and_rows(self):
        with tempfile.TemporaryDirectory() as tmp:
            out = Path(tmp).resolve()
            directory = out / "first"
            generated = directory / "legacy"
            source = directory / "source"
            source.mkdir(parents=True)
            (source / "a.go").write_text("package a")
            copies = ["crate", "debug-crate", "release-crate"]
            for name in copies:
                crate = generated / name
                crate.mkdir(parents=True)
                (crate / "lib.rs").write_text("fn main() {}")
            product = {"backend": "legacy", "status": "passed", "baseline_match": True, "input_copies": copies,
                       "generated_files": m["source_inventory"](generated / "crate")[0],
                       "profiles": {mode: retained_profile(generated, mode)
                                    for mode in m["PROFILES"]}}
            row = {"native": {"status": "passed"},
                   "source": {"files": m["source_inventory"](source)[0]},
                   "products": {"legacy": product, "typed-ir": {"baseline_match": True}}}
            rows = {"first": row}
            m["recheck_inputs"](out, rows)
            self.assertTrue(product["baseline_match"])
            (generated / "debug-crate/lib.rs").write_text("fn main() { panic!() }")
            self.failure("generated-mutated", m["check_generated"], generated, product)
            m["recheck_inputs"](out, rows)
            self.assertEqual(product["error"]["kind"], "generated-mutated")
            self.assertFalse(product["baseline_match"])
            self.assertTrue(row["products"]["typed-ir"]["baseline_match"])
            for stage in product["profiles"].values():
                self.assertTrue(stage["executed"])
                self.assertFalse(stage["full_suite"])
            (source / "a.go").unlink()
            m["recheck_inputs"](out, rows)
            self.assertEqual(row["error"]["kind"], "source-mutated")
            self.assertFalse(row["products"]["typed-ir"]["baseline_match"])
            source.rmdir()
            self.failure("source-mutated", m["verify_tree"], source, {}, "source-mutated")

    def test_checkpoint_revokes_restored_inputs_even_on_failure(self):
        with tempfile.TemporaryDirectory() as tmp:
            out = Path(tmp).resolve()
            rows = {}
            for name in ("prior", "current", "other"):
                source = out / name / "source"
                source.mkdir(parents=True)
                (source / "a.go").write_text("package a")
                crate = out / name / "legacy/crate"
                crate.mkdir(parents=True)
                (crate / "lib.rs").write_text("fn f() {}")
                product = dict(backend="legacy", status="passed", baseline_match=True, input_copies=["crate"],
                               generated_files=m["generated_inventory"](crate)[0],
                               profiles={mode: retained_profile(crate.parent, mode) for mode in m["PROFILES"]})
                rows[name] = dict(native={"status": "passed"}, products={"legacy": product},
                                  source={"files": m["source_inventory"](source)[0]})
            current = rows["current"]["products"]["legacy"]
            with self.assertRaises(Failure) as ctx:
                with m["checkpoint"](out / "current", rows, current):
                    (out / "prior/legacy/crate/lib.rs").write_text("fn g() {}")
                    (out / "current/source/a.go").write_text("package b")
                    raise Failure("child-failed", "exit 1")
            self.assertEqual(ctx.exception.kind, "source-mutated")
            (out / "current/source/a.go").write_text("package a")
            (out / "prior/legacy/crate/lib.rs").write_text("fn f() {}")
            m["recheck_inputs"](out, rows)
            self.assertEqual(rows["prior"]["products"]["legacy"]["error"]["kind"], "generated-mutated")
            self.assertEqual(rows["current"]["error"]["kind"], "source-mutated")
            for name in rows:
                product = rows[name]["products"]["legacy"]
                self.assertEqual(product["baseline_match"], name == "other")
                for stage in product["profiles"].values():
                    self.assertTrue(stage["executed"])
                    self.assertEqual(stage["full_suite"], name == "other")

    def test_source_change_revokes_all_suite_credit(self):
        product = {"backend": "legacy", "status": "passed", "baseline_match": True, "emitted": True,
                   "profiles": {mode: {"status": "passed", "full_suite": True, "built": True,
                                       "executed": True, "roots": ["observed"]}
                                for mode in m["PROFILES"]}}
        refusal = {"backend": "typed-ir", "status": "refused", "baseline_match": True, "emitted": False,
                   "profiles": {mode: {"status": "unrun", "full_suite": False, "built": False,
                                       "executed": False, "roots": []} for mode in m["PROFILES"]}}
        row = {"native": {"status": "passed"}, "products": {"legacy": product, "typed-ir": refusal}}
        # A transient failure inside the second translation crosses the
        # backend boundary, even if later checks would see clean inputs.
        failure = mock.Mock(side_effect=Failure("source-mutated", "changed"))
        with mock.patch.dict(m["collect_row"].__globals__, qualify_product=failure,
                             qualify_row=lambda row: m["collect_product"](row["products"]["typed-ir"])):
            m["collect_row"](row)
        self.assertEqual(row["error"]["kind"], "source-mutated")
        self.assertEqual(row["native"]["status"], "failed")
        self.assertFalse(product["baseline_match"] or refusal["baseline_match"])
        counts = m["report_counts"]([row])["legacy"]
        self.assertEqual((counts["full_suite"], counts["full_suite_roots"]), (0, 0))
        for mode in m["PROFILES"]:
            self.assertEqual(counts["profiles"][mode], {"built": 1, "executed": 1, "full_suite": 0})
            self.assertEqual(product["profiles"][mode]["roots"], ["observed"])

    def test_observed_generated_change_survives_restoration(self):
        with tempfile.TemporaryDirectory() as tmp:
            out = Path(tmp).resolve()
            source = out / "source"
            source.mkdir()
            (source / "a.go").write_text("package a")
            files, _ = m["source_inventory"](source)
            directory = out / "legacy"
            debug = dict(full_suite=True, built=True, executed=True, roots=["observed"])
            release = dict(full_suite=False)
            product = dict(backend="legacy", steps={}, expect_refusal=None,
                           profiles=dict(debug=debug, release=release))

            def emit(*args):
                crate = directory / "crate"
                debug.update(retained_profile(directory, "debug"))
                crate.mkdir()
                (crate / "Cargo.toml").write_text("[package]")
                (crate / "Cargo.lock").touch()
                return {}, b"", b""

            def metadata(*args):
                file = directory / "release-crate/Cargo.toml"
                try:
                    file.write_text("changed")
                    m["check_generated"](directory, product)
                finally:
                    file.write_text("[package]")

            collect = m["collect_product"]
            with mock.patch.dict(collect.__globals__, PROFILES={"release": []}, run=emit,
                                 translation_refusal=lambda *a: None, read_manifest=mock.Mock(),
                                 legacy_roots=mock.Mock(), check_cargo_config=mock.Mock(),
                                 successful=metadata):
                rows = {out.name: dict(native={}, source={"files": files}, products={"legacy": product})}
                collect(product, "cli", source, files, {}, {"package": "a"}, [], {},
                        {"CARGO": "cargo", "PATH": str(out)}, m["RunTools"]({}), directory, rows)
            m["check_generated"](directory, product)
            self.assertEqual(product["error"]["kind"], "generated-mutated")
            self.assertEqual(release["error"]["kind"], "generated-mutated")
            self.assertFalse(debug["full_suite"])
            self.assertTrue(debug["built"] and debug["executed"])
            self.assertEqual(debug["roots"], ["observed"])

    def test_physical_dependencies_before_evidence(self):
        with tempfile.TemporaryDirectory() as tmp:
            work = Path(tmp).resolve()
            crate, exe, dep = work / "crate", work / "lib", work / "lib.d"
            evidence = work / "sources.d"
            (crate / "src").mkdir(parents=True)
            (crate / "src/lib.rs").touch()
            exe.touch()
            args = (exe, crate, {}, None, evidence)
            record = m["record_dependencies"]
            for create in (lambda: dep.symlink_to(exe), lambda: os.mkfifo(dep)):
                create()
                with mock.patch("os.open", side_effect=AssertionError("opened nonregular file")):
                    self.failure("invalid-depfile", record, *args)
                dep.unlink()
                self.assertFalse(evidence.exists())
            (crate / "other.rs").touch()
            for body in ("invalid", f"{exe}: other.rs\n"):
                dep.write_text(body)
                with self.assertRaises(RuntimeError):
                    record(*args)
                self.assertFalse(evidence.exists())
            dep.write_text(f"{exe}: src/lib.rs\n")
            with self.subTest("occupied dependency file"):
                evidence.write_bytes(b"existing")
                with self.assertRaises(FileExistsError):
                    record(*args)
                self.assertEqual(evidence.read_bytes(), b"existing")
            evidence.unlink()
            digest = record(*args)
            self.assertEqual(evidence.read_bytes(), dep.read_bytes())
            self.assertEqual(digest, hashlib.sha256(dep.read_bytes()).hexdigest())

    def test_retained_sources_required_for_each_backend(self):
        for backend in ("legacy", "typed-ir"):
            for change in ("missing", "different", "fifo", "symlink", "during-run"):
                with self.subTest(backend=backend, change=change), tempfile.TemporaryDirectory() as tmp:
                    out = Path(tmp).resolve()
                    src = out / "earlier/source"
                    src.mkdir(parents=True)
                    (src / "a.go").write_text("package a")
                    directory = src.parent / backend
                    directory.mkdir()
                    path = directory / "release-sources.d"
                    (directory / "release-original-tests.json").write_bytes(b"receipt")
                    stage = dict(retained_profile(directory, "release"), built=True, roots=["done"],
                                 receipt_sha256=hashlib.sha256(b"receipt").hexdigest())
                    if change == "during-run":
                        stage["full_suite"] = False
                    product = dict(backend=backend, status="passed", baseline_match=True,
                                   input_copies=[], profiles={"release": stage})
                    rows = {"earlier": dict(source={"files": m["source_inventory"](src)[0]},
                                            products={backend: product})}
                    m["recheck_inputs"](out, rows)
                    self.assertTrue(product["baseline_match"])
                    with m["checkpoint"](src.parent, rows):
                        path.unlink()
                        if change == "fifo":
                            os.mkfifo(path)
                        elif change in ("different", "during-run"):
                            path.write_bytes(b"mutate")
                        elif change == "symlink":
                            (out / "copy").write_bytes(b"source")
                            path.symlink_to(out / "copy")
                    path.unlink(missing_ok=True)
                    path.write_bytes(b"source")
                    m["recheck_inputs"](out, rows)
                    self.assertFalse(product["baseline_match"])
                    self.assertEqual(product["error"]["kind"], "stale-depfile")
                    self.assertFalse(stage["full_suite"])
                    self.assertTrue(stage["built"] and stage["executed"])

    def test_first_go_command_is_private_and_mandatory(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp).resolve()
            ambient = root / "original"
            mode = ambient / "go/telemetry/mode"
            mode.parent.mkdir(parents=True)
            mode.write_text("on")
            with mock.patch.dict(os.environ, XDG_CONFIG_HOME=str(ambient)):
                env = m["go_environment"](root)
            self.assertEqual(env["XDG_CONFIG_HOME"], str(root / "go-config"))
            call = mock.Mock(side_effect=Failure("setup", "mode not changed"))
            native = m["native_tools"]
            with mock.patch.dict(native.__globals__, successful=call):
                self.failure("setup", native, root, env, {}, "go", {})
            call.assert_called_once_with(["go", "telemetry", "off"], root, env, root, "go-telemetry", {})
            self.assertEqual(mode.read_text(), "on")

    def test_isolated_go_profile(self):
        inherited = {"GOROOT": "/bad/root", "GOCACHEPROG": "unexpected",
                     "GOFLAGS": "-race", "GO111MODULE": "off", "GOCACHE": "/shared/cache",
                     "GOFIPS140": "latest", "GOMODCACHE": "/shared/modules",
                     "GOAUTH": "bad", "GODEBUG": "invalid", "OTHER_SETTING": "discard"}
        with mock.patch.dict(os.environ, inherited):
            env = m["go_environment"](Path("/tmp/runner"))
        for key in ("GOROOT", "GOCACHEPROG", "GOAUTH", "GODEBUG", "OTHER_SETTING"):
            self.assertNotIn(key, env)
        self.assertEqual(env["GOFLAGS"], "")
        self.assertEqual(env["GO111MODULE"], "on")
        self.assertEqual(env["GOFIPS140"], "off")
        self.assertEqual(env["GOCACHE"], "/shared/cache")
        self.assertEqual(env["GOMODCACHE"], "/shared/modules")

    def test_frozen_cli_and_go_paths(self):
        with tempfile.TemporaryDirectory() as tmp:
            out = Path(tmp).resolve()
            fixture = out / "fixture"
            sdk = out / "sdk/bin"
            for base, value in ((out, "selected"), (fixture, "other")):
                path = base / "sdk/bin/go"
                path.parent.mkdir(parents=True)
                path.write_text(f"#!/bin/sh\necho {value}\n")
                path.chmod(0o700)
            original = out / "cli"
            original.write_text("#!/bin/sh\necho original\ngo version\n")
            original.chmod(0o700)
            before = m["sha"](original)
            with mock.patch.dict(os.environ, PATH=":sdk/bin:"), contextlib.chdir(out):
                env = m["go_environment"](out)
            go = m["select_go"](env)
            self.assertEqual(go, str(sdk / "go"))
            cli = m["stage_compiler"](original, out)
            replacement = out / "rebuilt"
            replacement.write_text("#!/bin/sh\necho rebuilt\n")
            replacement.chmod(0o700)
            replacement.replace(original)
            self.assertEqual(m["sha"](cli), before)
            for cwd in (out, fixture):
                self.assertEqual(m["successful"]([go, "version"], cwd, env, cwd, "probe", {}),
                                 b"selected\n")
                self.assertEqual(m["successful"]([cli], cwd, env, cwd, "nested", {}),
                                 b"original\nselected\n")
            m["bind_go_path"](env, go)
            self.assertEqual(env["PATH"], str(sdk))
            sdk_go = sdk / "go"
            pinned = {"go": m["tool_identity"](sdk_go)}
            sdk_go.chmod(0o600)
            self.failure("tool-mutated", m["verify_tools"], pinned)
            self.failure("child-failed", m["successful"], [cli], fixture, env, fixture, "missing", {})

    def test_failed_identity_is_fatal_even_after_recovery(self):
        with tempfile.TemporaryDirectory() as tmp:
            tool = Path(tmp) / "rustc"
            tool.write_bytes(b"unchanged")
            tool.chmod(0o700)
            pinned = {"rustc": m["tool_identity"](tool)}
            check = m["RunTools"](pinned)
            check.verify()
            for error in (OSError("temporarily unavailable"), Failure("tool-mutated", "changed")):
                with self.subTest(error=error):
                    check = m["RunTools"](pinned)
                    with mock.patch.dict(m["verify_tools"].__globals__,
                                         tool_identity=mock.Mock(side_effect=error)):
                        self.failure("tool-mutated", check.verify)
                    m["verify_tools"](pinned)  # the file is readable again
                    self.failure("tool-mutated", check.verify)
                    self.assertIn(str(error), check.error["reason"])

    def test_baseline_digest_describes_checked_bytes(self):
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp) / "baseline.json"
            data = m["BASELINE"].read_bytes()
            path.write_bytes(data)
            out = Path(tmp) / "report"

            def refresh(*args, **kwargs):
                parsed = m["load_baseline"](*args, **kwargs)
                path.write_bytes(data + b"\n")
                return parsed

            with mock.patch.dict(m["main"].__globals__, BASELINE=path, load_baseline=refresh,
                                 go_environment=mock.Mock(side_effect=OSError("end of probe"))), \
                    mock.patch("sys.argv", ["runner", "--out", str(out), "--compiler", sys.executable]), \
                    contextlib.redirect_stdout(io.StringIO()):
                self.assertEqual(m["main"](), 1)
            report = json.loads((out / "report.json").read_bytes())
            self.assertEqual(report["baseline_sha256"], hashlib.sha256(data).hexdigest())
            self.assertNotEqual(report["baseline_sha256"], m["sha"](path))

    def test_executable_replacement(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp).resolve()
            tool = root / "rustc"
            tool.write_bytes(b"pinned")
            tool.chmod(0o700)
            link = root / "link"
            link.symlink_to(tool)
            pinned = {"rustc": m["tool_identity"](link)}
            m["verify_tools"](pinned)
            replacement = root / "next"
            replacement.write_bytes(b"pinned")
            replacement.chmod(0o700)
            replacement.replace(tool)
            self.failure("tool-mutated", m["verify_tools"], pinned)
            pinned = {"rustc": m["tool_identity"](link)}
            tool.write_bytes(b"drift!")
            self.failure("tool-mutated", m["verify_tools"], pinned)

    def test_crate_owns_its_workspace(self):
        with tempfile.TemporaryDirectory() as tmp:
            crate = Path(tmp).resolve() / "crate"
            crate.mkdir()
            manifest = crate / "Cargo.toml"
            manifest.touch()
            entry = crate / "lib.rs"
            entry.touch()
            package = {"id": "local", "manifest_path": str(manifest), "source": None,
                       "dependencies": [], "targets": [{"kind": ["lib"], "src_path": str(entry)}]}
            metadata = {"workspace_root": str(crate), "workspace_members": ["local"], "packages": [package]}
            m["check_workspace"](crate, metadata, entry)
            for change in ({"workspace_root": str(crate.parent)},
                           {"packages": [None]}, {"packages": {}},
                           {"workspace_members": [None],
                            "packages": [{"id": None, "manifest_path": str(manifest)}]},
                           {"workspace_members": ["local", "other"]},
                           {"packages": [{"id": "local", "manifest_path": str(crate.parent / "Cargo.toml")}]},
                           {"workspace_members": ["other"]}):
                self.failure("cargo-workspace", m["check_workspace"], crate, {**metadata, **change}, entry)
            for change in ({"dependencies": None}, {"source": "registry+extra"},
                           {"dependencies": [{"path": str(crate.parent), "optional": True}]},
                           {"dependencies": [{"kind": "dev", "target": "cfg(windows)"}]},
                           {"targets": [{"kind": ["lib"], "src_path": str(crate.parent / "lib.rs")}]},
                           {"targets": [*package["targets"], {"kind": ["custom-build"]}]}):
                bad = {**metadata, "packages": [{**package, **change}]}
                self.failure("cargo-workspace", m["check_workspace"], crate, bad, entry)
            node = {"id": "local", "dependencies": [], "deps": []}
            graph = {"root": "local", "nodes": [node]}
            def resolve(value):
                return m["check_workspace"](crate, {**metadata, "resolve": value}, entry, resolved=True)
            self.assertEqual(resolve(graph), "local")
            for change in ({"root": "other"}, {"nodes": None}, {"nodes": [node, node]},
                           {"nodes": [{**node, "deps": [{"pkg": "outside"}]}]},
                           {"nodes": [{**node, "dependencies": ["outside"]}]}):
                self.failure("cargo-workspace", resolve, {**graph, **change})

    def test_generated_roster_covers_hidden_and_nonphysical_entries(self):
        with tempfile.TemporaryDirectory() as tmp:
            directory = Path(tmp).resolve()
            crate = directory / "crate"
            hidden = crate / ".hidden"
            hidden.mkdir(parents=True)
            lib = hidden / "lib.rs"
            lib.write_text("fn main() {}")
            result = {"input_copies": ["crate"], "generated_files": m["generated_inventory"](crate)[0]}
            m["check_generated"](directory, result)
            lib.write_text("fn main() { panic!() }")
            self.failure("generated-mutated", m["check_generated"], directory, result)
            lib.write_text("fn main() {}")
            vcs = hidden / ".git"
            vcs.mkdir()
            self.failure("invalid-output", m["generated_inventory"], crate)
            self.failure("generated-mutated", m["check_generated"], directory, result)
            vcs.rmdir()
            vcs.touch()
            self.failure("invalid-output", m["generated_inventory"], crate)
            vcs.unlink()
            (crate / "alias").symlink_to(hidden, target_is_directory=True)
            self.failure("invalid-output", m["generated_inventory"], crate)

    def test_per_stream_output_limit(self):
        with tempfile.TemporaryDirectory() as tmp:
            logs = Path(tmp)
            limit = 16384
            with mock.patch.dict(m["run"].__globals__, STREAM_BYTES=limit, TIMEOUT=5):
                def invoke(label, script, steps):
                    return m["run"]([sys.executable, "-IB", "-c", "import os;" + script],
                                    logs, os.environ, logs, label, steps)

                step, out, err = invoke("full", f"os.write(1,b'x'*{limit});os.write(2,b'y'*{limit})", {})
                m["require_success"](step)
                self.assertEqual((out, err), (b"x" * limit, b"y" * limit))
                for fd, name in [(1, "stdout"), (2, "stderr")]:
                    steps = {}
                    self.failure("output-limit", invoke, name,
                                 f"os.write({fd},b'x'*{limit + 1});os._exit(2)", steps)
                    self.assertEqual(steps[name]["output_limit"], name)
                    self.assertFalse(steps[name]["timed_out"])
                    self.assertEqual((logs / f"{name}.{name}").read_bytes(), b"x" * limit)

    def test_occupied_command_logs_prevent_launch(self):
        for stream in ("stdout", "stderr"):
            with self.subTest(stream=stream), tempfile.TemporaryDirectory() as tmp:
                logs, steps = Path(tmp), {}
                path = logs / f"run.{stream}"
                os.mkfifo(path)
                # Hold a reader so a regression fails immediately instead of hanging the test.
                with os.fdopen(os.open(path, os.O_RDONLY | os.O_NONBLOCK), "rb"), \
                        mock.patch("subprocess.Popen", side_effect=AssertionError("launched child")), \
                        self.assertRaises(FileExistsError):
                    m["run"](["cmd"], logs, os.environ, logs, "run", steps)
                self.assertIsNone(steps["run"]["exit"])
                self.assertFalse(steps["run"]["completed"])

    def test_profile_capture_error_retains_completion(self):
        with tempfile.TemporaryDirectory() as tmp:
            for code in (0, 2, None):
                logs = Path(tmp) / str(code)
                logs.mkdir()
                def fail_capture(child, streams, deadline):
                    if code is not None:
                        child.wait(timeout=4)
                    _, log = streams["stdout"]
                    with mock.patch.object(log, "flush", side_effect=OSError("log unavailable")):
                        return m["capture"](child, streams, deadline)

                stage, steps = dict(full_suite=False), {}
                script = "import time; time.sleep(20)" if code is None else f"raise SystemExit({code})"
                cmd = [sys.executable, "-IB", "-c", "print('out', flush=True); " + script]
                with self.subTest(code=code), mock.patch.dict(m["run"].__globals__, capture=fail_capture):
                    with self.assertRaisesRegex(OSError, "log unavailable"):
                        m["run_profile"](stage, cmd, logs, os.environ, logs, "run", steps)
                    self.assertEqual(steps["run"]["argv"], cmd)
                    self.assertEqual(steps["run"]["exit"], code if code is not None else -9)
                    self.assertEqual(stage["executed"], code is not None)
                    self.assertFalse(stage["full_suite"])

            steps = {}
            with self.assertRaises(FileNotFoundError):
                m["run_profile"](stage, cmd, logs, os.environ, logs / "missing", "run", steps)
            self.assertFalse(stage["executed"])
            self.assertIsNone(steps["run"]["exit"])

    def test_profile_timeout_after_leader_exit(self):
        with tempfile.TemporaryDirectory() as tmp:
            script = ("import subprocess,sys; "
                      "subprocess.Popen([sys.executable,'-c','import time;time.sleep(5)']); "
                      "sys.exit(2)")

            def finished(child, streams, deadline):
                child.wait(timeout=4)
                return m["capture"](child, streams, deadline)

            stage = dict(built=True, executed=False, full_suite=False)
            for code in (0, 2):
                logs = Path(tmp) / str(code)
                logs.mkdir()
                with mock.patch.dict(m["run"].__globals__, TIMEOUT=0.4, capture=finished):
                    cmd = [sys.executable, "-IB", "-c", script.replace("exit(2)", f"exit({code})")]
                    step, _, _ = m["run_profile"](stage, cmd, logs, os.environ, logs, "debug-run", {})
                self.failure("timeout", m["require_success"], step)
                self.assertEqual(step["exit"], code)
                self.assertTrue(stage["executed"])
                self.assertFalse(stage["full_suite"])

    def test_profile_overflow_counts_only_already_finished_children(self):
        with tempfile.TemporaryDirectory() as tmp:
            logs = Path(tmp)

            def finished(child, streams, deadline):
                # The small write fits in the pipe. Make the natural exit
                # observable before reading it, independent of scheduling.
                child.wait(timeout=4)
                return m["capture"](child, streams, deadline)

            for code in (0, 2, None):
                with self.subTest(exit=code):
                    logs = Path(tmp) / str(code)
                    logs.mkdir()
                    steps = {}
                    stage = dict(built=True, executed=False, full_suite=False)
                    end = "time.sleep(20)" if code is None else f"os._exit({code})"
                    cmd = [sys.executable, "-IB", "-c", "import os,time; os.write(1,b'12345'); " + end]
                    with mock.patch.dict(m["run"].__globals__, STREAM_BYTES=4, TIMEOUT=5,
                                         capture=finished if code is not None else m["capture"]):
                        self.failure("output-limit", m["run_profile"], stage, cmd, logs, os.environ,
                                     logs, "debug-run", steps)
                    self.assertEqual(steps["debug-run"]["exit"], -9 if code is None else code)
                    self.assertEqual((logs / "debug-run.stdout").read_bytes(), b"1234")
                    product = dict(backend="legacy", status="failed", emitted=True,
                                   profiles={mode: stage for mode in m["PROFILES"]})
                    counts = m["report_counts"]([{"products": {"legacy": product}}])
                    self.assertEqual(counts["legacy"]["profiles"]["debug"],
                                     dict(built=1, executed=int(code is not None), full_suite=0))

    def test_noisy_child_preserves_failure_report(self):
        with tempfile.TemporaryDirectory() as tmp:
            out = Path(tmp) / "report"

            def probe(directory, env, steps, go, pinned):
                (directory / "report.json.pending").write_bytes(b"occupied")
                script = "import os,time;os.write(2,b'z'*65536);time.sleep(20)"
                m["successful"]([sys.executable, "-IB", "-c", script], directory, os.environ,
                                directory, "probe", steps)

            with mock.patch.dict(m["main"].__globals__, STREAM_BYTES=8192, TIMEOUT=4,
                                 select_go=lambda env: sys.executable, native_tools=probe), \
                    mock.patch("sys.argv", ["runner", "--out", str(out), "--compiler", sys.executable]), \
                    contextlib.redirect_stdout(io.StringIO()):
                self.assertEqual(m["main"](), 1)
            report = json.loads((out / "report.json").read_bytes())
            self.assertFalse(report["baseline_match"])
            self.assertEqual(report["error"]["kind"], "output-limit")
            self.assertEqual((out / "report.json.pending").read_bytes(), b"occupied")
            self.assertEqual(list(out.glob(".report-*.tmp")), [])
            step = report["steps"]["probe"]
            self.assertEqual(step["output_limit"], "stderr")
            self.assertEqual(step["exit"], -9)
            self.assertFalse(step["timed_out"])
            self.assertEqual((out / "probe.stderr").read_bytes(), b"z" * 8192)

    def test_deadline_preserves_partial_logs_with_open_descendant_pipes(self):
        with tempfile.TemporaryDirectory() as tmp:
            logs = Path(tmp)
            # The finite helper leaves the process group while inheriting
            # the pipes. No signal or polling beyond the runner is needed.
            script = ("import os,subprocess,sys,time; "
                      "subprocess.Popen([sys.executable,'-c','import time;time.sleep(4)'],"
                      "start_new_session=True); "
                      "os.write(1,b'partial'); os.write(2,b'error'); time.sleep(5)")
            with mock.patch.dict(m["run"].__globals__, TIMEOUT=0.75, REAP_GRACE=0.2):
                step, out, err = m["run"]([sys.executable, "-IB", "-c", script], logs, os.environ,
                                           logs, "child", {})
            self.failure("timeout", m["require_success"], step)
            self.assertFalse(step["completed"])
            self.assertLess(step["seconds"], 3)
            self.assertEqual((out, err), (b"partial", b"error"))
            self.assertEqual((logs / "child.stdout").read_bytes(), out)
            self.assertEqual((logs / "child.stderr").read_bytes(), err)

    def test_effective_profile_mismatch(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp).resolve()
            go = root / "bin" / "go"
            env = m["go_environment"](root)
            reported = {**env, "GOROOT": str(root), "GOVERSION": "go1.26.3",
                        "GOCACHEPROG": "", "GOENV": "", "GOCACHE": str(root / "build"),
                        "GOMODCACHE": str(root / "mod")}
            env.update(GOCACHE=reported["GOCACHE"], GOMODCACHE=reported["GOMODCACHE"])
            m["check_go_profile"](reported, env, str(go))
            for key, bad in (("GOTELEMETRY", "local"), ("GOTELEMETRY", "on"),
                             ("GOFIPS140", "latest"), ("GOCACHE", "/other"),
                             ("GOROOT", str(root / "other")), ("GOFLAGS", "-tags=other")):
                self.failure("invalid-environment", m["check_go_profile"],
                             {**reported, key: bad}, env, str(go))

    def test_inherited_config(self):
        with tempfile.TemporaryDirectory() as tmp:
            out = Path(tmp).resolve()
            crate, home = out / "row/crate", out / "home"
            crate.mkdir(parents=True)
            home.mkdir()
            env = {"CARGO_HOME": str(home)}
            m["check_cargo_config"](crate, env)
            for base in (crate / ".cargo", out / ".cargo", home):
                base.mkdir(exist_ok=True)
                for name in ("config", "config.toml"):
                    config = base / name
                    config.touch()
                    self.failure("cargo-config", m["check_cargo_config"], crate, env)
                    config.unlink()
                    config.symlink_to("missing")
                    self.failure("cargo-config", m["check_cargo_config"], crate, env)
                    config.unlink()

    def test_verified_sysroot_tools(self):
        with tempfile.TemporaryDirectory() as tmp:
            out = Path(tmp).resolve()
            (out / "bin").mkdir()
            for name in ("rustc", "cargo"):
                tool = out / "bin" / name
                tool.touch(mode=0o700)
            calls = []

            def probe(cmd, cwd, env, *_):
                calls.append((cmd, env))
                if cmd[0] == "/sdk/bin/go":
                    return b"go version go1.26.3 linux/amd64"
                if "--print" in cmd:
                    return str(out).encode()
                return (Path(cmd[0]).name + " 1.93.1 (test)").encode()

            with mock.patch.dict(m["native_tools"].__globals__, successful=probe):
                tools = {}
                isolated = {**m["go_environment"](out), "PATH": ""}
                rust, versions = m["native_tools"](out, isolated, {}, "/sdk/bin/go", tools)
                self.assertEqual(versions, {"go": "go version go1.26.3 linux/amd64",
                                            "cargo": "cargo 1.93.1 (test)", "rustc": "rustc 1.93.1 (test)"})
            m["verify_tools"](tools)
            self.assertEqual(set(tools), {"rustc", "cargo"})
            guard = m["RunTools"](tools)
            guard.verify()
            go = Path(rust["PATH"]) / "go"
            go.touch(mode=0o600)
            guard.verify()
            with self.assertRaisesRegex(Failure, "Go visible"):
                with guard.rust_process(rust):
                    go.chmod(0o700)
                    raise RuntimeError("failed child")
            self.failure("invalid-environment", m["verify_tools"], tools)
            go.unlink()
            m["verify_tools"](tools)
            self.failure("invalid-environment", guard.verify)
            self.assertEqual(len(calls), 5)
            self.assertEqual(calls[0], (["/sdk/bin/go", "telemetry", "off"], isolated))
            for (cmd, env), name in zip(calls[-2:], ("cargo", "rustc")):
                self.assertEqual(cmd, [str(out / "bin" / name), "--version"])
                self.assertEqual(env, rust)

    def test_cleanup_failure_revokes_success(self):
        result = {"baseline_match": False}

        def late_error(*args):
            result.update(status="passed", baseline_match=True)
            raise OSError("target cleanup failed")

        with mock.patch.dict(m["collect_product"].__globals__, qualify_product=late_error):
            m["collect_product"](result)
        self.assertEqual(result["status"], "failed")
        self.assertFalse(result["baseline_match"])


class Collectors(NegativeChecks):
    def test_zero_test_success(self):
        self.failure("zero-tests", m["collect_legacy"], libtest([]), ROOTS)

    def test_missing_original_root(self):
        self.failure("root-mismatch", m["collect_legacy"], libtest(list(ROOTS)[:1]), ROOTS)

    def test_duplicate_root(self):
        name = next(iter(ROOTS))
        self.failure("duplicate-root", m["collect_legacy"], libtest([name, name]), ROOTS)

    def test_exact_roots(self):
        self.assertEqual(m["collect_legacy"](libtest(list(ROOTS)), ROOTS),
                         {root: "pass" for root in ROOTS.values()})

    def test_ignored_libtest_root(self):
        original = libtest(list(ROOTS))
        ignored = original.replace(b"g_TestTwo ... ok", b"g_TestTwo ... ignored")
        ignored = ignored.replace(b"2 passed; 0 failed; 0 ignored", b"1 passed; 0 failed; 1 ignored")
        self.failure("test-not-passed", m["collect_legacy"], ignored, ROOTS)

    def test_failed_child_process(self):
        self.failure("child-failed", m["require_success"], {"exit": 1, "timed_out": False})

    def test_timeout(self):
        self.failure("timeout", m["require_success"], {"exit": None, "timed_out": True})

    def test_compiler_refusal_with_partial_output(self):
        with tempfile.TemporaryDirectory() as tmp:
            source = Path(tmp).resolve()
            crate = source / "crate"
            crate.mkdir()
            (crate / "Cargo.toml").touch()
            step = {"exit": 2, "timed_out": False}
            diagnostic = b'{"code":"typed-ir-unsupported","path":"x.go","detail":"unsupported original"}'
            collect = m["translation_refusal"]
            self.failure("partial-output", collect, step, diagnostic, crate, source, "typed-ir")
            baseline = collect(step, diagnostic, source / "fresh", source, "typed-ir")
            self.assertEqual(baseline, {"stage": "translate", "code": "typed-ir-unsupported",
                                       "source_path": "x.go", "reason": "unsupported original"})


class TypedReceipt(NegativeChecks):
    def test_retained_receipt_drift_stays_revoked_after_restore(self):
        for change in ("missing", "overwrite", "symlink", "fifo"):
            with self.subTest(change=change), tempfile.TemporaryDirectory() as tmp:
                out = Path(tmp).resolve()
                base = out / "earlier"
                src = base / "source"
                src.mkdir(parents=True)
                (src / "a.go").write_text("package a")
                crate = base / "typed-ir/crate"
                crate.mkdir(parents=True)
                (crate / "lib.rs").write_text("fn main() {}")
                path = crate.parent / "debug-original-tests.json"
                path.write_bytes(b"original")
                stage = dict(retained_profile(crate.parent, "debug"), built=True, roots=["done"],
                             receipt_sha256=hashlib.sha256(b"original").hexdigest())
                product = dict(backend="typed-ir", status="passed", baseline_match=True,
                               input_copies=["crate"], generated_files=m["generated_inventory"](crate)[0],
                               profiles={"debug": stage})
                rows = {"earlier": dict(native={"status": "passed"},
                                        source={"files": m["source_inventory"](src)[0]},
                                        products={"typed-ir": product, "legacy": {"baseline_match": True}})}
                m["recheck_inputs"](out, rows)
                self.assertTrue(product["baseline_match"])
                with m["checkpoint"](base, rows):
                    path.unlink()
                    if change == "symlink":
                        (base / "target").write_bytes(b"original")
                        path.symlink_to(base / "target")
                    elif change == "overwrite":
                        path.write_bytes(b"{}")
                    elif change == "fifo":
                        os.mkfifo(path)
                path.unlink(missing_ok=True)
                path.write_bytes(b"original")
                m["recheck_inputs"](out, rows)
                self.assertEqual(product["error"]["kind"], "stale-receipt")
                self.assertFalse(product["baseline_match"])
                self.assertFalse(stage["full_suite"])
                self.assertTrue(stage["built"] and stage["executed"])
                self.assertEqual(stage["roots"], ["done"])
                self.assertTrue(rows["earlier"]["products"]["legacy"]["baseline_match"])

    def test_post_run_executable_kind_and_open_race(self):
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp).resolve() / "binary"
            path.write_bytes(b"binary")
            path.chmod(0o700)
            self.assertEqual(m["executable_sha"](path), m["sha"](path))
            original_open = os.open

            def change_to_fifo(name, flags):
                self.assertTrue(flags & os.O_NONBLOCK and flags & os.O_NOFOLLOW)
                path.unlink()
                os.mkfifo(path)
                return original_open(name, flags)

            with mock.patch("os.open", side_effect=change_to_fifo):
                self.failure("invalid-test-executable", m["executable_sha"], path)
            self.failure("invalid-test-executable", m["executable_sha"], path)

    def test_missing_receipt(self):
        with tempfile.TemporaryDirectory() as tmp:
            self.failure("missing-receipt", m["collect_typed"],
                         Path(tmp).resolve() / "receipt.json", [], {}, {})

    def test_root_pass_requires_executed_children(self):
        for status, expected_kind in (("pass", None), ("fail", "test-not-passed"),
                                      ("skip", "test-not-passed"), ("missing", "invalid-receipt")):
            with self.subTest(status=status), tempfile.TemporaryDirectory() as tmp:
                self.check_receipt(Path(tmp).resolve() / "receipt.json", status, expected_kind)

    def check_receipt(self, path, status, error):
        root_name = "TestOne"
        child_name = "TestOne/child"
        package = "example.test/lib"
        source = "lib_test.go"
        root_status = "fail" if status == "fail" else "pass"
        declared = [{"name": root_name, "go": source, "package": package, "symbol": 1}]
        completions = [[child_name, "pass"], [root_name, "pass"]]
        native = {"runs": [root_name, child_name], "completions": completions,
                  "roots": [root_name],
                  "timeline": [[root_name, "run"], [child_name, "run"],
                               [child_name, "pass"], [root_name, "pass"]]}

        def report(name, result, children):
            return {"name_hex": name.encode().hex(), "failed": result == "fail",
                    "skipped": result == "skip", "finished": True,
                    "logs": [], "children": children}

        roots = [{"declared_name_hex": root_name.encode().hex(), "package_hex": package.encode().hex(),
                  "source_hex": source.encode().hex(), "symbol": 1,
                  "report": report(root_name, root_status, [report(child_name, status, [])])}]
        events = [[root_name, "run"], [child_name, "run"], [child_name, status], [root_name, root_status]]
        if status == "missing":
            events.pop(2)
        path.write_text(json.dumps({"schema": "go2rust-generic-tests/v1", "roots": roots,
                                    "events": [{"name_hex": name.encode().hex(), "action": action}
                                               for name, action in events]}))
        if error:
            self.failure(error, m["collect_typed"], path, declared, native, {})
        else:
            stage = {}
            expected = hashlib.sha256(path.read_bytes()).hexdigest()
            parse = m["TYPED"]["rust_test_events"]

            def replace_before_validation(snapshot, declarations):
                self.assertNotEqual(snapshot, path)
                path.write_bytes(b"{}")
                return parse(snapshot, declarations)

            with mock.patch.dict(m["TYPED"], rust_test_events=replace_before_validation):
                self.assertEqual(m["collect_typed"](path, declared, native, stage),
                                 {(package, source, root_name): "pass"})
            self.assertEqual(stage["receipt_sha256"], expected)
            self.assertNotEqual(stage["receipt_sha256"], m["sha"](path))


if __name__ == "__main__":
    unittest.main()
