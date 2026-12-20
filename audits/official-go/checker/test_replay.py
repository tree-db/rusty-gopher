"""Fail closed on fake or missing native and CLI evidence."""
import json
from pathlib import Path
import runpy
import unittest

m = runpy.run_path(str(Path(__file__).with_name("replay.py")))


class EvidenceControls(unittest.TestCase):
    def native(self, *actions):
        return b"".join(json.dumps(dict(Action=a,Package="go/types",**({"Test":t} if t else {}))).encode()+b"\n"
                        for a,t in actions)

    def test_manifest_has_only_the_frozen_diagnostic_scope(self):
        inventory = json.loads(m["MANIFEST"].read_text())
        self.assertEqual(inventory["schema"], "rusty-gopher-official-go-checker-v1")
        self.assertEqual(len({r["path"] for r in inventory["cases"]}),9)
        bounded = [r for r in inventory["cases"] if r["cli"]["mode"]=="reject-original"]
        self.assertEqual(len(bounded),5)
        for row in bounded:
            self.assertEqual(row["checker_flags"],[])
            self.assertEqual(row["go_build_directives"],[])
            self.assertEqual(row["go_checker_expect"],"diagnostics")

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
        verify=m["validate_boundary"]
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


if __name__ == "__main__":
    unittest.main()
