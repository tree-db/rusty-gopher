#!/usr/bin/env python3
"""Emit-only activation, scope and golden-stability checks for closed suffix scans."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import subprocess

if not __debug__:
    raise SystemExit("verifier requires enabled assertions")

ALTERNATE = r'''package scan

var weights = map[string]int64{"a": 1, "\xff": 3}
func dress(s string) string { return "<" + s + ">" }
func peel(s string) (n int, rest string) {
    if len(s) < 1 { return 0, "" }
    return 1, s[1:]
}
func Score(s string) int64 {
    var count int
    var total int64
    for s != "" {
        k := s[:1]
        s = s[1:]
        if v, ok := weights[k]; ok { total += v + int64(len(dress(k))) }
        count, s = peel(s)
        total += int64(count)
    }
    return total
}
'''
CONTROLS = {
    "independent-view": ALTERNATE + "\nfunc Other(input string) string { return input[:1] }\n",
    "alternate-caller": ALTERNATE + "\nfunc Other(input string) int { n, _ := peel(input); return n }\n",
    "prefix-value-escape": ALTERNATE.replace("k := s[:1]", "k := s[:1]; _ = k"),
    "returns-prefix": ALTERNATE.replace("Score(s string) int64", "Score(s string) (int64, string)")
      .replace("var count int", "var count int; var last string")
      .replace("k := s[:1]", "k := s[:1]; last = k")
      .replace("return total", "return total, last"),
    "splitseq-retains": ALTERNATE.replace("package scan", 'package scan\nimport "strings"')
      + '\nfunc Retain(input string) string { for part := range strings.SplitSeq(input,",") { return part }; return "" }\n',
    "side-effectful-low": ALTERNATE.replace("package scan", 'package scan\nimport "fmt"')
      .replace("s = s[1:]", "s = s[step():]")
      + '\nfunc step() int { fmt.Println("step"); return 1 }\n',
}


def sha(b):
    return hashlib.sha256(b).hexdigest()


def files(root):
    return {str(p.relative_to(root)): p.read_bytes() for p in root.rglob("*") if p.is_file()}


p = argparse.ArgumentParser(description=__doc__)
p.add_argument("old", type=Path)
p.add_argument("old_sha")
p.add_argument("new", type=Path)
p.add_argument("new_sha")
p.add_argument("xhit", type=Path)
p.add_argument("out", type=Path)
a = p.parse_args()
old, new = a.old.resolve(strict=True), a.new.resolve(strict=True)
assert sha(old.read_bytes()) == a.old_sha and sha(new.read_bytes()) == a.new_sha
a.out = a.out.resolve()
a.out.mkdir()
env = os.environ.copy()
for k in ("GOEXPERIMENT", "GOCOMPILEDEBUG", "GODEBUG", "GOCACHEPROG"):
    env.pop(k, None)
if bridge := env.pop("RG_SUFFIX_SCAN_GOCACHEPROG", ""):
    env["GOCACHEPROG"] = bridge
env.update(GOENV="off", GOWORK="off", GOFLAGS="", GOPROXY="off", GOSUMDB="off", GOTELEMETRY="off",
           GOTOOLCHAIN="local", GOOS="linux", GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0")
seen = {}
for name in ["xhit", "renamed", *CONTROLS]:
    case = a.out / name
    case.mkdir()
    if name == "xhit":
        src = a.xhit.resolve(strict=True)
        b = (src / "str2duration.go").read_bytes()
        assert hashlib.sha1(b"blob " + str(len(b)).encode() + b"\0" + b, usedforsecurity=False).hexdigest() == "51631db5e79675cd3862c83bd1c300e7b7078665"
        mode = "unit-examples"
    else:
        src = case / "source"
        src.mkdir()
        (src / "go.mod").write_text("module proof.invalid/suffix-scan\ngo 1.26\n")
        (src / "scan.go").write_text(CONTROLS.get(name, ALTERNATE))
        mode = "omit"
    for path, label in ((old, "before"), (new, "after")):
        result = subprocess.run([str(path), "translate", "--source", str(src), "--package", ".",
                                 "--tests", mode, "--postprocess", "none", "--out", str(case / label)],
                                env=env, cwd=case, capture_output=True, timeout=75)
        assert result.returncode == 0, (name, label, result.stderr)
    bef, aft = [files(case / f) for f in ("before", "after")]
    assert set(bef) == set(aft)
    diff = sorted(n for n in bef if bef[n] != aft[n])
    if name in CONTROLS:
        assert diff == [], (name, diff)
    else:
        leaf = "src/ported/" + ("str2duration" if name == "xhit" else "scan") + ".rs"
        assert diff == sorted(["src/go_string.rs", leaf]), (name, diff)
        rt = aft["src/go_string.rs"]
        assert b"pub struct Str(Rc<Vec<u8>>, usize, usize)" in rt and b"Rc::make_mut" in rt
        assert b'f.debug_tuple("Str").field(&self.bytes()).finish()' in rt
        assert b"pub struct Str(Rc<Vec<u8>>);" in bef["src/go_string.rs"]
        assert b".len() != 0" in aft[leaf] and b").bytes().is_empty()" in bef[leaf]
    seen[name] = {"changed": diff, "runtime_before": sha(bef["src/go_string.rs"]),
                  "runtime_after": sha(aft["src/go_string.rs"])}
(a.out / "summary.json").write_text(json.dumps(seen, indent=2, sort_keys=True) + "\n")
