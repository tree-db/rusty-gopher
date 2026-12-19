#!/usr/bin/env python3
"""Qualify static keyed named-record vectors in active original-style Go tests."""
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import tempfile

PROD = br'''package records
type Cell struct { Tag int; Text []string; Raw []byte }
func computed() Cell { return Cell{Tag:99} }
'''
TEST = br'''package records
import("reflect"; "testing")
func TestRecordVector(t *testing.T) {
    cases := []struct{ name string; rows []Cell }{
        {name:"sparse", rows:[]Cell{
            3:{Tag:4, Text:[]string{}},
            0:{Tag:1, Text:[]string{"one"}, Raw:[]byte{0xff}},
            {Tag:2, Text:nil},
        }},
        {name:"empty",rows:[]Cell{}},
        {name:"nil"},
    }
    for _, row := range cases {
        t.Run(row.name, func(t *testing.T) {
            if row.name == "empty" {
                if row.rows == nil || len(row.rows) != 0 || cap(row.rows) != 0 { t.Fatal("bad empty vector") }
                return
            }
            if row.name == "nil" {
                if row.rows != nil { t.Fatal("bad nil vector") }
                return
            }
            if row.rows == nil || len(row.rows) != 4 || cap(row.rows) != 4 { t.Fatal("wrong sparse length/capacity") }
            a, b, missing, last := row.rows[0], row.rows[1], row.rows[2], row.rows[3]
            if a.Tag != 1 || b.Tag != 2 || missing.Tag != 0 || last.Tag != 4 { t.Fatal("wrong keyed or zero row") }
            if b.Text != nil || missing.Text != nil || last.Text == nil || len(last.Text) != 0 { t.Fatal("inner nil/empty distinction") }
            a.Text[0] = "shared"
            a.Tag = 5
            got := row.rows[0]
            if got.Tag != 1 || !reflect.DeepEqual(got.Text, []string{"shared"}) || got.Raw[0] != 0xff { t.Fatalf("copy or backing mismatch: %v", got.Text) }
        })
    }
}
'''
DENY = {
    "nonliteral-row": (b'3:{Tag:4, Text:[]string{}}', b'3:computed()'),
    "oversize-key": (b'3:{Tag:4, Text:[]string{}}', b'4096:{Tag:4, Text:[]string{}}'),
    "effectful-field": (b'3:{Tag:4, Text:[]string{}}', b'3:{Tag:computed().Tag, Text:[]string{}}'),
}

def run(args, env, cwd, check=True):
    p = subprocess.run(args, cwd=cwd, env=env, capture_output=True, timeout=100)
    if check and p.returncode:
        raise RuntimeError((args, p.returncode, p.stdout, p.stderr))
    return p


def main():
    if not __debug__ or len(sys.argv) != 3:
        raise SystemExit("run without -O: verify-test-record-vectors.py COMPILER NEW_EVIDENCE")
    compiler = Path(sys.argv[1]).resolve(strict=True)
    out = Path(sys.argv[2]).absolute()
    assert not os.path.lexists(out)
    env = {k: os.environ[k] for k in ("PATH", "HOME", "GOCACHE", "GOMODCACHE", "GOCACHEPROG", "LD_LIBRARY_PATH") if k in os.environ}
    env.update(GOENV="off", GOWORK="off", GOFLAGS="", GOEXPERIMENT="", GOTOOLCHAIN="local",
               GOPROXY="off", GOSUMDB="off", GOOS="linux", GOARCH="amd64", GOAMD64="v1",
               CGO_ENABLED="0", GOMAXPROCS="1", GOTELEMETRY="off")
    assert run(("go", "version"), env, Path.cwd()).stdout.strip() == b"go version go1.26.3 linux/amd64"
    rust = Path(os.fsdecode(run(("rustc", "--print", "sysroot"), env, Path.cwd()).stdout.strip())) / "bin"
    assert run((rust / "rustc", "--version"), env, Path.cwd()).stdout.split()[1] == b"1.93.1"
    out.mkdir()
    ledger = {"compiler_sha256": hashlib.sha256(compiler.read_bytes()).hexdigest(), "refusals": {}}
    with tempfile.TemporaryDirectory(prefix="test-record-vectors-") as td:
        root = Path(td)
        tools = root / "tools"
        tools.mkdir()
        for name in ("cargo", "rustc", "rustdoc"):
            (tools / name).symlink_to((rust / name).resolve(strict=True))
        for name in ("cc", "gcc", "as", "ar", "ld"):
            (tools / name).symlink_to(Path(shutil.which(name)).resolve(strict=True))
        assert not shutil.which("go", path=str(tools))
        nat = dict(PATH=str(tools), HOME=td, CARGO_HOME=td+"/cargo", CARGO_NET_OFFLINE="true",
                   CARGO_BUILD_JOBS="1", CARGO_INCREMENTAL="0", CARGO_PROFILE_DEV_DEBUG="0",
                   RUSTFLAGS="-Awarnings")
        cases = {"original-style": TEST}
        for name, (before, after) in DENY.items():
            assert TEST.count(before) == 1
            cases[name] = TEST.replace(before, after)
        for name, code in cases.items():
            src, gen = root / name / "go", root / name / "rust"
            src.mkdir(parents=True)
            (src / "go.mod").write_text("module example.invalid/recordvectors\n\ngo 1.26.3\n")
            (src / "records.go").write_bytes(PROD)
            (src / "records_test.go").write_bytes(code)
            if name in DENY:
                run(("go", "test", "-p", "1", "-run", "^$", "-buildvcs=false", "."), env, src)
            else:
                g = run(("go", "test", "-p", "1", "-v", "-run", "^TestRecordVector$", "-count=1", "-buildvcs=false", "."), env, src)
                for row in (b"sparse", b"empty", b"nil"):
                    assert b"--- PASS: TestRecordVector/" + row in g.stdout
                (out / "go.log").write_bytes(g.stdout)
            op = run((compiler, "translate", "--source", src, "--package", ".", "--tests", "unit-examples",
                      "--postprocess", "none", "--out", gen), env, src, check=False)
            if name in DENY:
                assert op.returncode == 2 and not os.path.lexists(gen), (name, op)
                diag = json.loads(op.stderr)
                assert (diag["code"],diag["path"],diag["detail"]) == (
                    "unsupported","records_test.go","keyed slice literal"), (name, diag)
                ledger["refusals"][name] = diag
                continue
            assert op.returncode == 0, op
            files = json.loads((gen / "go2rust-manifest.json").read_bytes())["files"]
            test = next(x for x in files if x["go"] == "records_test.go")
            assert test["sha256"] == hashlib.sha256(code).hexdigest()
            leaf = gen / test["rust"]
            clean = leaf.read_bytes()
            assert clean.count(b"_g_record_vector[3] =") == 1
            shutil.rmtree(src)
            for profile in ("debug", "release"):
                extra = ("--release",) if profile == "release" else ()
                p = run(("cargo", "test", "--offline", "--locked", "--lib", "--quiet", *extra), nat, gen)
                assert re.search(rb'(?m)^test result: ok\. 1 passed; 0 failed;', p.stdout), p
                (out / f"{profile}.log").write_bytes(p.stdout)
                shutil.rmtree(gen / "target")
            shutil.copytree(gen, out / "rust")
            leaf.write_bytes(clean.replace(b"_g_record_vector[3] =", b"_g_record_vector[2] =", 1))
            bad = run(("cargo", "test", "--offline", "--locked", "--lib", "--quiet"), nat, gen, check=False)
            assert bad.returncode == 101 and re.search(rb'(?m)^test result: FAILED\. 0 passed; 1 failed;', bad.stdout), bad
            assert re.search(rb'(?m)^---- .*TestRecordVector.* stdout ----$', bad.stdout), bad
            # The synchronous nested subtest is captured in the parent
            # libtest report. Require its intended reason and case name.
            assert b"wrong keyed or zero row" in bad.stdout, bad
            assert b"Go subtest failed: sparse" in bad.stdout, bad
            (out / "bad-hole.stdout").write_bytes(bad.stdout)
            (out / "bad-hole.stderr").write_bytes(bad.stderr)
            (out / "records.go.in").write_bytes(PROD)
            (out / "records_test.go.in").write_bytes(code)
    (out / "receipt.json").write_text(json.dumps(ledger, indent=2, sort_keys=True) + "\n")
    print("PASS: named record vectors in test rows, nil/empty/holes/live backing, one real native mutant, three Go-valid atomic refusals")

if __name__ == "__main__":
    main()
