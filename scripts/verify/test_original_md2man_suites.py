"""Fail-closed controls for the original command's two independent suites."""
import copy
import io
import json
import os
from pathlib import Path
from runpy import run_path
import signal
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import patch
import zipfile

m = run_path(str(Path(__file__).with_name("original_md2man_suites.py")))
probe = run_path(str(Path(__file__).with_name("verify-typed-ir-original-md2man.py")))
lib = m["LIB"]
render, dep, command = m["RENDERER"], m["DEP"], m["MODULE"]


def raw(events):
    return b"\n".join(json.dumps(e).encode() for e in events)


def event(action, test=None, package=render):
    row = {"Action": action, "Package": package}
    if test is not None:
        row["Test"] = test
    return row


def complete():
    rows = {}
    for key, pkg in (("renderer", render), ("blackfriday", dep)):
        roots = [{"package": pkg, "source": "x_test.go", "declaration": "TestX", "status": "pass"}]
        profile = {"built": True, "executed": True, "status": "passed", "full_suite": True,
                   "executable_sha256": "a" * 64, "receipt_sha256": "b" * 64, "roots": roots}
        product = {"emitted": True, "status": "passed",
                   "profiles": {k: copy.deepcopy(profile) for k in ("debug", "release")}}
        rows[key] = {"native": {"status": "passed", "roots": roots}, "selection": {"package": pkg},
                     "products": {"typed-ir": product}}
    rows["renderer"]["native"]["command"] = {"package": command, "status": "no-test-files", "roots": []}
    return rows


class OriginalSuites(unittest.TestCase):
    def test_absent_or_incomplete_result(self):
        self.assertFalse(m["accepted"]({}))
        self.assertTrue(m["accepted"](complete()))
        for key in complete():
            rows = complete()
            del rows[key]
            self.assertFalse(m["accepted"](rows))
            rows = complete()
            del rows[key]["products"]["typed-ir"]["profiles"]["release"]
            self.assertFalse(m["accepted"](rows))

    def test_each_profile_executes_the_same_declarations(self):
        for field, value in (("executed", False), ("built", False), ("full_suite", False),
                             ("executable_sha256", None), ("receipt_sha256", None), ("roots", [])):
            rows = complete()
            rows["renderer"]["products"]["typed-ir"]["profiles"]["release"][field] = value
            self.assertFalse(m["accepted"](rows), field)
        rows = complete()
        rows["blackfriday"]["products"]["typed-ir"]["profiles"]["debug"]["roots"][0]["source"] = "other.go"
        self.assertFalse(m["accepted"](rows))

    def test_testless_main_is_observed_only(self):
        seq = [event("start", package=command), dict(event("output", package=command), Output="[no test files]"),
               event("skip", package=command)]
        renderer = [event("start"), event("run", "TestA"), event("pass", "TestA"), event("pass")]
        self.assertEqual(m["package_events"](raw(seq + renderer), render), renderer)
        for wrong in ([], seq[:2], seq * 2, [*seq, event("run", "TestExtra", command)]):
            with self.assertRaises(RuntimeError):
                m["package_events"](raw(wrong + renderer), render)
        rows = complete()
        rows["renderer"]["native"]["command"]["status"] = "passed"
        self.assertFalse(m["accepted"](rows))

    def test_duplicate_moved_and_example(self):
        pin = (1, 0, m["digest"]([("a_test.go", "TestOne")]), "")
        with tempfile.TemporaryDirectory() as folder, patch.dict(m["PINS"], {render: pin}):
            source = Path(folder)
            code = "package p\nfunc TestOne(t *testing.T) {}\n"
            a, b = source / "a_test.go", source / "b_test.go"
            metadata = {"package": render, "files": {a.name: {}, b.name: {}}}
            a.write_text(code)
            b.write_text("package p\n")
            self.assertEqual(m["original_roots"](source, metadata)[a.name], ["TestOne"])
            b.write_text(code)
            with self.assertRaisesRegex(RuntimeError, "duplicate"):
                m["original_roots"](source, metadata)
            a.write_text("package p\n")
            with self.assertRaisesRegex(RuntimeError, "moved"):
                m["original_roots"](source, metadata)
            a.write_text("package p\nfunc Example() {\n// Output: hello\n}\n")
            with self.assertRaisesRegex(RuntimeError, "Example"):
                m["original_roots"](source, metadata)
        with self.assertRaisesRegex(RuntimeError, "Example"):
            m["native_comparison"]([event("run", "Example")], render)

    def test_skipped_child_is_not_a_pass(self):
        with tempfile.TemporaryDirectory() as folder:
            source = Path(folder)
            (source / "a_test.go").write_text("package p\nfunc TestOne(t *testing.T) {}\n")
            meta = {"package": render, "files": {"a_test.go": {"package": render + "_test"}}}
            entry = {"roots": {"a_test.go": ["TestOne"]}}
            events = [event("start"), event("run", "TestOne"), event("run", "TestOne/child"),
                      event("pass", "TestOne/child"), event("pass", "TestOne"), event("pass")]
            _, result = lib["collect_native"](raw(events), source, entry, meta)
            self.assertEqual(result, {(render + "_test", "a_test.go", "TestOne"): "pass"})
            events[3]["Action"] = "skip"
            with self.assertRaisesRegex(RuntimeError, "skipped"):
                lib["collect_native"](raw(events), source, entry, meta)

    def test_actual_parallel_outcomes(self):
        names = [f"Test{i}" for i in range(65)]
        events = [event("start", package=dep)]
        for name in names[:-1]:
            events.extend(event(a, name, dep) for a in ("run", "pause"))
        events.extend(event(a, names[-1], dep) for a in ("run", "pass"))
        for name in reversed(names[:-1]):
            events.extend(event(a, name, dep) for a in ("cont", "pass"))
        events.append(event("pass", package=dep))
        with patch.dict(m["PINS"], {dep: (65, 0, "", m["digest"](names))}):
            observed = m["native_comparison"](events, dep)
            self.assertEqual(m["TYPED"]["native_test_events"](raw(observed), dep)["roots"], names)
            for change in ("skip", "fail", "cont"):
                events[-2]["Action"] = change
                with self.assertRaisesRegex(RuntimeError, "incomplete"):
                    m["native_comparison"](events, dep)

    def test_stale_receipt_and_compiler(self):
        with tempfile.TemporaryDirectory() as folder:
            out = Path(folder).resolve()
            compiler = out / "compiler"
            compiler.write_bytes(b"first")
            compiler.chmod(0o700)
            identities = {"compiler": lib["tool_identity"](compiler)}
            compiler.write_bytes(b"second")
            with self.assertRaisesRegex(RuntimeError, "changed"):
                lib["verify_tools"](identities)
            rows = complete()
            for k, row in rows.items():
                td = out / k / "typed-ir"
                td.mkdir(parents=True)
                native = td.parent / "original.stdout"
                native.write_bytes(b"events")
                row["native"]["raw_sha256"] = lib["sha"](native)
                for mode, profile in row["products"]["typed-ir"]["profiles"].items():
                    receipt = td / f"{mode}-original-tests.json"
                    receipt.write_text(mode)
                    profile["receipt_sha256"] = lib["sha"](receipt)
            m["recheck_receipts"](out, rows)
            receipt.write_text("old")
            with self.assertRaisesRegex(RuntimeError, "receipt changed"):
                m["recheck_receipts"](out, rows)

    def test_recheck_refuses_nonregular_native_and_typed_receipts(self):
        def blocked(signum, frame):
            raise AssertionError("receipt check blocked opening a FIFO")

        for relative in ("original.stdout", "typed-ir/debug-original-tests.json"):
            for kind in ("symlink", "fifo"):
                with self.subTest(relative=relative, kind=kind), tempfile.TemporaryDirectory() as folder:
                    out = Path(folder).resolve()
                    rows = complete()
                    for key, row in rows.items():
                        td = out / key / "typed-ir"
                        td.mkdir(parents=True)
                        native = td.parent / "original.stdout"
                        native.write_bytes(b"original events")
                        row["native"]["raw_sha256"] = lib["sha"](native)
                        for mode, profile in row["products"]["typed-ir"]["profiles"].items():
                            receipt = td / f"{mode}-original-tests.json"
                            receipt.write_text(mode)
                            profile["receipt_sha256"] = lib["sha"](receipt)
                    target = out / "renderer" / relative
                    unchanged = target.with_suffix(".saved")
                    target.rename(unchanged)
                    if kind == "symlink":
                        target.symlink_to(unchanged)
                    else:
                        os.mkfifo(target)
                    old = signal.signal(signal.SIGALRM, blocked)
                    try:
                        signal.setitimer(signal.ITIMER_REAL, 0.25)
                        with self.assertRaisesRegex(RuntimeError, "receipt|events"):
                            m["recheck_receipts"](out, rows)
                    finally:
                        signal.setitimer(signal.ITIMER_REAL, 0)
                        signal.signal(signal.SIGALRM, old)

    def test_legacy_diagnostic_failure_stays_local(self):
        for diagnostic in (b"publish failed\n", b'{"code":"publish","detail":"failed"}\n', None):
            with self.subTest(diagnostic=diagnostic), tempfile.TemporaryDirectory() as folder:
                root = Path(folder).resolve()
                source = root / "source"
                source.mkdir()
                (source / "a_test.go").write_text("package p\nfunc TestOne(t *testing.T) {}\n")
                files, _ = lib["source_inventory"](source)
                events = [event("start", package=command),
                          dict(event("output", package=command), Output="[no test files]"),
                          event("skip", package=command), event("start"), event("run", "TestOne"),
                          event("pass", "TestOne"), event("pass")]
                metadata = {"package": render, "files": {"a_test.go": {"package": render, "role": "TestGoFiles"}}}
                pin = (1, 0, m["digest"]([("a_test.go", "TestOne")]), m["digest"](["TestOne"]))
                row = {"native": {"status": "failed", "steps": {}, "roots": []}, "products": {}}

                def native_run(argv, cwd, env, logs, label, steps):
                    if label != "original":
                        return b""
                    (logs / "original.stdout").write_bytes(b"different native evidence")
                    return raw(events)

                def product_run(cli, source, files, expected, metadata, events, env, rust_env, tools,
                                directory, rows, product):
                    directory.mkdir()
                    if product["backend"] == "typed-ir":
                        product.update(complete()["renderer"]["products"]["typed-ir"])
                        return
                    step = {"exit": 2, "timed_out": False}
                    product["steps"]["translate"] = step
                    if diagnostic is not None:
                        (directory / "translate.stderr").write_bytes(diagnostic)
                    lib["translation_refusal"](step, diagnostic or b"", directory / "crate", source, "legacy")

                with (patch.dict(m["PINS"], {render: pin}),
                      patch.dict(m["run_suite"].__globals__, {"selected_inputs": lambda *args: None}),
                      patch.dict(lib, {"successful": native_run}),
                      patch.dict(m["TYPED"], {"native_test_package": lambda *args: metadata}),
                      patch.dict(lib["collect_product"].__globals__, {"qualify_product": product_run})):
                    m["run_suite"](row, {"renderer": row}, root / "renderer", source, files,
                                   {}, {}, render, lambda raw: [], "compiler", "go", {}, {}, lib["RunTools"]({}))
                self.assertEqual(row["native"]["status"], "passed")
                self.assertEqual(row["native"]["raw_sha256"], probe["sha"](raw(events)))
                with self.assertRaisesRegex(RuntimeError, "native original events changed"):
                    m["recheck_receipts"](root, {"renderer": row})
                self.assertEqual(row["products"]["typed-ir"]["status"], "passed")
                legacy = row["products"]["legacy"]
                self.assertEqual(legacy["error"]["kind"], "child-failed")
                if diagnostic is None:
                    self.assertIn("translate.stderr", legacy["diagnostic_error"]["reason"])
                elif diagnostic.startswith(b"{"):
                    self.assertEqual(legacy["diagnostic"], json.loads(diagnostic))
                else:
                    self.assertEqual(legacy["diagnostic"], diagnostic.decode())

    def test_archived_dependency_ownership_and_digest(self):
        with tempfile.TemporaryDirectory() as folder:
            crate = Path(folder).resolve()
            name = "@modules/" + dep + "@v2.1.0/html.go"
            output = "src/go/" + name[:-3] + ".rs"
            (crate / output).parent.mkdir(parents=True)
            (crate / output).write_text("fn main() {}\n")
            (crate / "go2rust-typed-ir.json").write_text("{}")
            row = {"go": name, "rust": output, "package": dep, "sha256": "a" * 64, "role": "production"}
            manifest = {"schema": "go2rust-manifest/v1", "backend": "typed-ir", "files": [row]}
            files = {name: {"sha256": row["sha256"]}}
            metadata = {"package": render, "files": {}, "production_packages": {name: dep}}

            def check():
                (crate / "go2rust-manifest.json").write_text(json.dumps(manifest))
                return lib["read_manifest"](crate, files, metadata, "typed-ir")

            self.assertEqual(check(), {name: row})
            row["package"] = render
            with self.assertRaises(RuntimeError):
                check()
            row.update(package=dep, sha256="b" * 64)
            with self.assertRaises(RuntimeError):
                check()

    def run_command_probe(self, *, required=True, replace=False, aliased=False, cargo_failure=False,
                          suites_pass=True, cargo_pass=False, mutation=None, error=None):
        """Run the real verifier entrypoint against deterministic process replies."""
        with tempfile.TemporaryDirectory() as folder:
            root = Path(folder).resolve()
            compiler = root / "original-compiler"
            compiler.write_bytes(b"initial compiler")
            compiler.chmod(0o700)
            actual = root / "physical"
            actual.mkdir()
            alias = root / "alias"
            alias.symlink_to(actual, target_is_directory=True)
            evidence = (alias if aliased else actual) / "evidence"
            rustbin = root / "sdk"
            rustbin.mkdir()
            for name in ("cargo", "rustc", "rustdoc", "cc", "gcc", "as", "ar", "ld"):
                (rustbin / name).touch()
            initial_sum = (f"{dep} {probe['VERSION']} {probe['SUM']}\n"
                           f"{dep} {probe['VERSION']}/go.mod {probe['MODSUM']}\n").encode()
            git_hash = probe["git_hash"]
            originals = {"md2man.go": b"package main\n", "roff.go": b"package md2man\n", "go.sum": initial_sum}
            tree = b"synthetic tree"
            tree_id = git_hash("tree", tree)
            commit = f"tree {tree_id}\n".encode()
            commit_id = git_hash("commit", commit)
            inventory = b"".join(f"100644 blob {git_hash('blob', body)}\t{name}\0".encode()
                                 for name, body in originals.items())
            dep_files = {"go.mod": f"module {dep}\n".encode(), "html.go": b"package blackfriday\n"}
            command_inputs = {command: "md2man.go", render: "roff.go", dep: "html.go"}
            observed = {}

            def acquire(cwd, args):
                if args[0] == "checkout":
                    for name, body in originals.items():
                        (cwd / name).write_bytes(body)
                if args[0] == "rev-parse":
                    return (commit_id if args[1] == "HEAD" else tree_id).encode()
                if args[0] == "cat-file":
                    return commit if args[1] == "commit" else tree
                return inventory if args[0] == "ls-tree" else b""

            def generated(crate):
                crate.mkdir()
                (crate / "src/go").mkdir(parents=True)
                (crate / "src/main.rs").touch()
                (crate / "Cargo.toml").write_text('[package]\nname = "go2rust-output"\nversion = "0.0.0"\n'
                                                 'edition = "2021"\npublish = false\n')
                (crate / "Cargo.lock").write_text('# Generated by go2rust.\nversion = 4\n\n[[package]]\n'
                                                 'name = "go2rust-output"\nversion = "0.0.0"\n')
                files = []
                for owner, name in command_inputs.items():
                    if owner == dep:
                        logical = f"@modules/{dep}@{probe['VERSION']}/{name}"
                        body = dep_files[name]
                    else:
                        logical, body = name, originals[name]
                    rust = "src/go/" + logical.removesuffix(".go") + ".rs"
                    (crate / rust).parent.mkdir(parents=True, exist_ok=True)
                    (crate / rust).touch()
                    files.append(dict(go=logical, rust=rust, package=owner, sha256=probe["sha"](body),
                                      role="production"))
                (crate / "go2rust-manifest.json").write_bytes(json.dumps({"files": files}).encode())

            def run(argv, *, cwd, env, input, **kwargs):
                exe = Path(argv[0])
                args = argv[1:]
                status, stdout, stderr = 0, b"", b""
                if exe.name == "git":
                    stdout = acquire(cwd, args[3:])
                elif exe.name == "go":
                    if args[0] == "version":
                        stdout = b"go version go1.26.3 linux/amd64\n"
                    if args[:2] == ["mod", "download"]:
                        archive = io.BytesIO()
                        dependency = Path(env["GOMODCACHE"]) / "dependency"
                        dependency.mkdir()
                        with zipfile.ZipFile(archive, "w") as z:
                            for name, data in dep_files.items():
                                (dependency / name).write_bytes(data)
                                z.writestr(f"{dep}@{probe['VERSION']}/{name}", data)
                        blob = dependency.parent / "source.zip"
                        blob.write_bytes(archive.getvalue())
                        stdout = json.dumps(dict(Path=dep, Version=probe["VERSION"], Sum=probe["SUM"],
                                                 GoModSum=probe["MODSUM"], Dir=str(dependency), Zip=str(blob),
                                                 GoMod=str(dependency / "go.mod"))).encode()
                    if args[0] == "list":
                        dependency = Path(env["GOMODCACHE"]) / "dependency"
                        stdout = raw([
                            dict(ImportPath=owner, Dir=str(dependency if owner == dep else cwd), GoFiles=[name],
                                 Module={"Path": dep, "Version": probe["VERSION"], "Dir": str(dependency)}
                                 if owner == dep else {"Main": True, "Path": command})
                            for owner, name in command_inputs.items()
                        ])
                    if args[0] == "build":
                        Path(args[args.index("-o") + 1]).touch()
                elif exe.name in ("native-md2man", "app"):
                    if exe.name == "app" and exe.parent.name == "release" and args and mutation:
                        mutate(exe.parents[2])
                    if args:
                        mismatch = error == "parity" and exe.name == "app" and exe.parent.name == "release"
                        Path(args[-1]).write_bytes(b"different" if mismatch else b"file output")
                    else:
                        stdout = b"stdin output"
                elif args[:1] == ["translate"]:
                    observed["command"] = (exe, exe.read_bytes())
                    if cargo_failure or cargo_pass:
                        generated(Path(args[-1]))
                    else:
                        if mutation:
                            mutate(cwd)
                        if error == "timeout":
                            raise subprocess.TimeoutExpired(argv, 180)
                        status, stderr = 2, b'{"code":"typed-ir-unsupported","detail":"synthetic refusal"}\n'
                        if error == "malformed":
                            stderr = b"invalid"
                elif exe.name == "rustup":
                    stdout = str(rustbin / "rustc").encode()
                elif exe.name == "rustc":
                    stdout = b"release: 1.93.1\nhost: x86_64-unknown-linux-gnu\n"
                elif exe.name == "cargo":
                    if cargo_failure:
                        if mutation:
                            mutate(cwd.parent)
                        status, stderr = 101, b"synthetic Cargo failure\n"
                    else:
                        target = Path(args[args.index("--target-dir") + 1])
                        output = target / ("release" if "--release" in args else "debug")
                        (output / "deps").mkdir(parents=True)
                        info = output / "deps/go2rust_output-a.d"
                        sources = sorted(p.relative_to(cwd).as_posix() for p in cwd.rglob("*.rs"))
                        info.write_text(f"{info}: " + " ".join(sources))
                        stdout = json.dumps(dict(reason="compiler-artifact", executable=str(output / "app"))).encode()
                else:
                    self.fail(f"unexpected process {argv}")
                return subprocess.CompletedProcess(argv, status, stdout, stderr)

            def mutate(work):
                directory = evidence / "suites/renderer"
                path = {"source": directory / "source/x_test.go",
                        "generated": directory / "typed-ir/crate/lib.rs",
                        "native": directory / "original.stdout",
                        "receipt": directory / "typed-ir/debug-original-tests.json",
                        "dep": work / "detached-cache/dependency/html.go",
                        "tool": rustbin / "rustc"}[mutation]
                self.assertTrue(path.is_file())
                path.write_bytes(b"late drift")

            def qualify(cli, digest, out, *args):
                observed["suite"] = (cli, cli.read_bytes())
                self.assertEqual(digest, probe["sha"](cli.read_bytes()))
                out.mkdir()
                canonical = out.resolve() == out
                observed["canonical"] = canonical
                rows = complete()
                for key, row in rows.items():
                    folder = out / key
                    source = folder / "source"
                    source.mkdir(parents=True)
                    (source / "x_test.go").write_text("package original")
                    row["source"] = {"files": lib["source_inventory"](source)[0]}
                    (folder / "original.stdout").write_text("native")
                    row["native"]["raw_sha256"] = lib["sha"](folder / "original.stdout")
                    crate = folder / "typed-ir/crate"
                    crate.mkdir(parents=True)
                    (crate / "lib.rs").write_text("fn main() {}")
                    typed = row["products"]["typed-ir"]
                    typed.update(backend="typed-ir", input_copies=["crate"],
                                 generated_files=lib["generated_inventory"](crate)[0])
                    for mode, profile in typed["profiles"].items():
                        receipt = crate.parent / f"{mode}-original-tests.json"
                        receipt.write_text(mode)
                        profile["receipt_sha256"] = lib["sha"](receipt)
                (rustbin / "rustc").chmod(0o700)
                result = {"status": "passed" if canonical and suites_pass else "failed",
                          "rows": rows, "tools": {"rustc": lib["tool_identity"](rustbin / "rustc")}}
                (out / "result.json").write_text(json.dumps(result))
                if replace:
                    replacement = compiler.with_suffix(".next")
                    replacement.write_bytes(b"parallel rebuild")
                    replacement.chmod(0o700)
                    replacement.replace(compiler)
                return result

            argv = ["verify-typed-ir-original-md2man.py", str(compiler), str(evidence)]
            if required:
                argv.append("--require-suites")
            main = probe["main"]
            with (patch.object(sys, "argv", argv), patch("subprocess.run", side_effect=run),
                  patch("shutil.which", side_effect=lambda name: str(rustbin / name)),
                  patch.dict(main.__globals__, COMMIT=commit_id, TREE=tree_id, PINNED={},
                             run_path=lambda path: dict(m, qualify=qualify))):
                if error:
                    kind = {"timeout": subprocess.TimeoutExpired, "malformed": json.JSONDecodeError,
                            "parity": RuntimeError}[error]
                    with self.assertRaises(kind) as raised:
                        main()
                    status = raised.exception
                else:
                    status = main() or 0
            report = json.loads((evidence / "result.json").read_text())
            if required:
                self.assertEqual(report["suites"], json.loads((evidence / "suites/result.json").read_text()))
            return status, report, observed

    def test_required_rechecks_before_exception_unwinds_scratch(self):
        for error, mutation in (("timeout", "receipt"), ("malformed", "source"), ("parity", "native")):
            with self.subTest(error=error):
                exc, report, _ = self.run_command_probe(cargo_pass=error == "parity", mutation=mutation, error=error)
                if error == "parity":
                    self.assertIn("different actual native/Rust outcomes: release", str(exc))
                if error == "timeout":
                    self.assertEqual(report["processes"]["translate"]["status"], "timeout")
                self.assertEqual(report["suites"]["status"], "failed")
                product = report["suites"]["rows"]["renderer"]["products"]["typed-ir"]
                self.assertFalse(product["profiles"]["debug"]["full_suite"])
        _, clean, _ = self.run_command_probe(error="timeout")
        self.assertEqual(clean["suites"]["status"], "passed")

    def test_required_rechecks_all_three_terminal_paths(self):
        for outcome, stage, mutations in (
                ("refusal", "measured-explicit-translation-refusal", ("native", "source")),
                ("failure", "measured-rust-compile-failure", ("receipt", "generated")),
                ("success", "measured-native-rust-parity", ("dep", "tool", "receipt"))):
            for mutation in (None, *mutations):
                with self.subTest(outcome=outcome, mutation=mutation):
                    code, report, _ = self.run_command_probe(
                        cargo_failure=outcome == "failure", cargo_pass=outcome == "success",
                        mutation=mutation)
                    self.assertEqual(report["stage"], stage)
                    self.assertEqual(report["application_parity"], outcome == "success")
                    self.assertEqual(code, int(bool(mutation)))
                    self.assertEqual(report["suites"]["status"], "failed" if mutation else "passed")
                    if mutation:
                        row = report["suites"]["rows"]["renderer"]
                        stage_result = row["products"]["typed-ir"]["profiles"]["debug"]
                        self.assertTrue(stage_result["executed"])
                        self.assertFalse(stage_result["full_suite"])

    def test_suite_and_command_use_one_compiler_after_rebuild(self):
        status, report, observed = self.run_command_probe(replace=True)
        self.assertEqual(status, 0)
        self.assertEqual(observed["suite"], observed["command"])
        self.assertEqual(observed["command"][1], b"initial compiler")
        self.assertEqual(report["compiler_sha256"], probe["sha"](observed["command"][1]))
        self.assertFalse(report["application_parity"])

    def test_fresh_evidence_under_symlink_parent(self):
        status, report, observed = self.run_command_probe(aliased=True)
        self.assertTrue(observed["canonical"])
        self.assertEqual(report["suites"]["status"], "passed")
        self.assertEqual(status, 0)

    def test_cargo_failure_preserves_required_status(self):
        for required, suites_pass, expected in ((True, False, 1), (True, True, 0), (False, False, 0)):
            with self.subTest(required=required, suites_pass=suites_pass):
                status, report, observed = self.run_command_probe(
                    required=required, suites_pass=suites_pass, cargo_failure=True)
                self.assertEqual(report["stage"], "measured-rust-compile-failure")
                self.assertEqual(report["processes"]["debug-cargo"]["status"], 101)
                self.assertFalse(report["application_parity"])
                self.assertEqual("suite" in observed, required)
                self.assertEqual(status, expected)


if __name__ == "__main__":
    unittest.main()
