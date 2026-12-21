"""Fail closed on fake or missing native and CLI evidence."""
import json
from pathlib import Path
import runpy
import tempfile
import unittest
from unittest import mock

m = runpy.run_path(str(Path(__file__).with_name("replay.py")))


class EvidenceControls(unittest.TestCase):
    def native(self, *actions):
        return b"".join(json.dumps(dict(Action=a,Package="go/types",**({"Test":t} if t else {}))).encode()+b"\n"
                        for a,t in actions)

    def test_manifest_keeps_diagnostics_separate_from_compile_only(self):
        inventory = json.loads(m["MANIFEST"].read_text())
        self.assertEqual(inventory["schema"], "rusty-gopher-official-go-checker-v2")
        self.assertEqual(len({r["path"] for r in inventory["cases"]}),13)
        self.assertEqual({Path(r["path"]).name for r in inventory["cases"]
                          if r["cli"]["mode"] == "compile-original"}, {"issue26390.go", "issue61486.go"})
        bounded = [r for r in inventory["cases"] if r["cli"]["mode"]=="reject-original"]
        self.assertEqual(len(bounded),7)
        for row in bounded:
            self.assertEqual(row["checker_flags"],[])
            self.assertEqual(row["go_build_directives"],[])
            self.assertEqual(row["go_checker_expect"],"diagnostics")

    def test_compile_only_requires_live_library_and_unedited_file_mapping(self):
        fixture = b"package p\n"
        gh = m["sha"](fixture)
        package, leaf = "example.invalid/probe", "alias.go"
        with tempfile.TemporaryDirectory() as d:
            root = Path(d)
            ported = root/"src/ported/alias.rs"
            ported.parent.mkdir(parents=True)
            lib = root/"src/lib.rs"
            lib.write_text("pub mod native;")
            ported.write_text("pub type g_A = g_T;\npub struct g_T;")
            manifest = root/"go2rust-manifest.json"
            info = dict(go=leaf,rust="src/ported/alias.rs",package=package,role="production",sha256=gh)
            def select(candidate):
                manifest.write_text(json.dumps({"files":[candidate]}))
                return m["compiled_leaf"](root,leaf,package,fixture,["pub type g_A"])
            self.assertEqual(select(info),(lib,ported))
            with self.assertRaisesRegex(ValueError,"original mapping"):
                select({**info,"sha256":"wrong"})
            (root/"src/main.rs").touch()
            with self.assertRaisesRegex(ValueError,"command entry point"):
                select(info)
            (root/"src/main.rs").unlink()
            ported.write_text("pub struct g_T;")
            with self.assertRaisesRegex(ValueError,"required declarations"):
                select(info)

    def test_compile_rust_selects_installed_nondefault_pin(self):
        with tempfile.TemporaryDirectory() as d:
            out = Path(d)
            home = out/"custom-rustup-home"
            rust = home/"toolchains/pinned/bin/rustc"
            rust.parent.mkdir(parents=True)
            rust.write_text("#!/bin/sh\n[ -z \"${RUSTUP_HOME+x}\" ] || exit 11\nprintf '%s\\n' 'rustc 1.93.1 (test)' 'host: x86_64-unknown-linux-gnu'\n")
            rust.chmod(0o755)
            proxy = out/"rustup"
            proxy.write_text("""#!/bin/sh
[ "${0##*/}" = rustc ] && [ "$*" = "--print sysroot" ] || exit 7
[ "$RUSTUP_TOOLCHAIN" = 1.93.1 ] && [ "$RUSTUP_AUTO_INSTALL" = 0 ] || exit 8
[ "$RUSTUP_HOME" = "${0%/*}/custom-rustup-home" ] || exit 9
printf '%s\\n' "$RUSTUP_HOME/toolchains/pinned"
""")
            proxy.chmod(0o755)
            wrapper = out/"rustc"
            wrapper.symlink_to(proxy)
            select = m["rust_toolchain"]
            with mock.patch.dict(select.__globals__["os"].environ, {"RUSTUP_HOME": str(home)}), \
                 mock.patch.object(m["shutil"], "which", return_value=str(wrapper)), \
                 mock.patch.dict(select.__globals__, {"RUSTC_SHA": m["sha"](rust.read_bytes())}):
                self.assertEqual(select(out, {"PATH": str(out), "RUSTUP_TOOLCHAIN": "other"}), rust)
            with mock.patch.dict(select.__globals__["os"].environ, {"RUSTUP_HOME": str(home)}), \
                 mock.patch.object(m["shutil"], "which", return_value=str(wrapper)):
                with self.assertRaisesRegex(ValueError, "unexpected Rust compiler"):
                    select(out, {"PATH": str(out)})

    def test_native_requires_real_selected_subtest_events(self):
        leaf="doubled_labels.go"
        root="TestCheck"
        name=root+"/"+leaf
        verify=m["verify_native_json"]
        ending=(("pass",root),("pass",None))
        full=(("run",name),("pass",name))+ending
        self.assertEqual(verify(self.native(*full),root,[leaf]),[name])
        for wrong in (ending,(("run",name),("skip",name))+ending,
                      (("pass",name),)+ending,full+(("pass",name),),
                      full+(("pass",root+"/other.go"),)):
            with self.subTest(wrong=wrong):
                with self.assertRaisesRegex(ValueError,"selected Go checker"):
                    verify(self.native(*wrong),root,[leaf])

    def test_wrong_error_file_location_diagnostic_and_publication_reject(self):
        file,package="doubled_labels.go","example.invalid/officialgocheck/case0"
        span=dict(line=22,column=12,contains="invalid continue label outer")
        inner=f"./{file}:22:12: {span['contains']}"
        def reply(detail=inner,code="go-build"):
            return json.dumps(dict(code=code,detail=f"# {package}\n"+detail)).encode()
        def verify(file,package,spans,rc,stdout,stderr,exists):
            stock=(json.loads(stderr)["detail"]+"\n").encode()
            return m["validate_boundary"](file,package,spans,rc,stdout,stderr,exists,stock)
        self.assertEqual(verify(file,package,[span],2,b"",reply(),False),
                         [dict(line=22,column=12,detail=span["contains"])])
        for stderr in (reply(code="unsupported"),reply("permission denied"),
                       reply(inner.replace(":22:",":23:")),reply(inner.replace(":12:",":13:")),
                       reply(inner.replace(file,"other.go")),reply(inner+"\nmissing package: net"),
                       reply(inner.replace("continue","break"))):
            with self.subTest(stderr=stderr):
                with self.assertRaises(ValueError):
                    verify(file,package,[span],2,b"",stderr,False)
        for rc,stdout,exists in ((0,b"",False),(2,b"x",False),(2,b"",True)):
            with self.assertRaisesRegex(ValueError,"not an atomic CLI refusal"):
                verify(file,package,[span],rc,stdout,reply(),exists)


    def test_related_position_and_entire_stock_stream_must_survive(self):
        leaf, package = "issue51503.go", "example.invalid/test"
        first = "./issue51503.go:14:7: r redeclared in this block"
        second = "\t./issue51503.go:14:38: other declaration of r"
        header = "# " + package + "\n"
        stock = (header + first + "\n" + second + "\n").encode()
        spans = [dict(line=14,column=7,contains="r redeclared"),
                 dict(line=14,column=38,contains="other declaration of r",related=True)]
        def verify(lines, oracle=stock):
            envelope=json.dumps(dict(code="go-build",detail=header+"\n".join(lines))).encode()
            return m["validate_boundary"](leaf,package,spans,2,b"",envelope,False,oracle)
        self.assertTrue(verify([first,second])[1]["related"])
        for lines in ([second,first], [first], [first,second,second], [first,second.lstrip()],
                      [first+" extra",second], [first,second.replace(":38:",":39:")]):
            with self.subTest(lines=lines), self.assertRaisesRegex(ValueError,"independent stock Go"):
                verify(lines)
        # Even an identical pair of wrong/orphan secondary lines has no
        # authority unless explicitly anchored to this original fixture.
        for lines in ([second,first], [first,second.replace(":38:",":39:")],
                      [first,second.replace(leaf,"other.go")]):
            with self.subTest(lines=lines), self.assertRaises(ValueError):
                verify(lines,(header+"\n".join(lines)+"\n").encode())


if __name__ == "__main__":
    unittest.main()
