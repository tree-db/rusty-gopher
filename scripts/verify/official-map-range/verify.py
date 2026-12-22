#!/usr/bin/env python3
"""Require real Go+Rust map-destination parity on one unchanged fixedbugs root."""
from hashlib import sha256
import json
import os
from pathlib import Path
from runpy import run_path
import shutil
import subprocess
import sys
import tempfile

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[2]
A = run_path(str(ROOT / "audits/go-testdir-run/run.py"))
H = run_path(str(HERE.parent / "scanner" / "verify.py"))
run, require = H["run"], H["require"]
CASE = "fixedbugs/issue9691.go"
PIN = "c9d57d1490cc2b26534755d534d2ae804d755a775968f94205f2d3384d4338c9"
ORDERING = b"3 3 946 97 8364\n3 0 1 3\n7 0\n"
NIL = b'''package main
func main() {
 var m map[string]int
 key := "untouched"
 println("before-nil-store")
 for m[key] = range "a" { println("body-ran") }
 println("after-nil-store")
}
'''
NEG = {
    "effectful": b'package main\nfunc key() int{return 0}\nfunc main(){m:=make(map[int]int); for m[key()] = range "s" {}}\n',
    "two_maps": b'package main\nfunc main(){m:=make(map[int]int); n:=make(map[int]rune); for m[0], n[1] = range "s" {}}\n',
}


def verify(cli, revision, out, work):
    host = os.environ | dict(GOOS="linux", GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0", GOMAXPROCS="1",
                             GOENV="off", GOWORK="off", GOFLAGS="", GOEXPERIMENT="", GODEBUG="", GOTOOLCHAIN="local",
                             GOPROXY="off", GOSUMDB="off")
    require(run(["go", "version"], work, host).stdout.strip() == b"go version go1.26.3 linux/amd64", "bad Go host")
    require(run(["rustc", "--version"], work, host).stdout.startswith(b"rustc 1.93.1 "), "bad Rust version")
    goroot = Path(run(["go", "env", "GOROOT"], work, host).stdout.decode().strip())
    official = goroot / "test" / CASE
    src = official.read_bytes()
    require(sha256(src).hexdigest() == PIN and src.startswith(b"// run\n") and not official.with_suffix(".out").exists(),
            "upstream source, run directive or output pin changed")
    # Reuse the pinned harness/license from #391 but keep this nested case
    # separate: it is NOT a new row in either of the fixed manifests.
    meta = json.loads((ROOT / "audits/go-testdir-run/cohort.json").read_bytes())
    for rel, key in (("LICENSE", "goroot_license_sha256"), ("src/cmd/internal/testdir/testdir_test.go", "testdir_harness_sha256")):
        require(sha256((goroot / rel).read_bytes()).hexdigest() == meta[key], "mismatched GOROOT " + rel)
    regex = "^Test$/^fixedbugs$/^issue9691[.]go$"
    log = run(["go", "test", "-p", "1", "-parallel", "1", "-count=1", "-json", "-run", regex, "cmd/internal/testdir"],
              goroot / "src", host).stdout
    (out / "official.jsonl").write_bytes(log)
    A["assert_official_admission"](log, [CASE])
    bins, home, empty = [work / x for x in ("tools", "home", "empty")]
    for path in (bins, home, empty):
        path.mkdir()
    sysbin = Path(run(["rustc", "--print", "sysroot"], work, host).stdout.decode().strip()) / "bin"
    for name in ("cargo", "rustc", "rustdoc", "cc", "gcc", "as", "ar", "ld"):
        p = sysbin / name if name in ("cargo", "rustc", "rustdoc") else Path(shutil.which(name))
        (bins / name).symlink_to(p.resolve(strict=True))
    rust = dict(PATH=str(bins), HOME=str(home), CARGO_HOME=str(home / "cargo"), CARGO_NET_OFFLINE="true",
                CARGO_INCREMENTAL="0", CARGO_BUILD_JOBS="1", CARGO_PROFILE_DEV_DEBUG="0", RUSTFLAGS="-Awarnings")
    require(shutil.which("go", path=rust["PATH"]) is None, "Go present on Rust path")
    receipt = {"compiler_source_revision": revision, "compiler_sha256": sha256(cli.read_bytes()).hexdigest(),
               "upstream_commit": "2dc996f71b0ebafb77e64433e58333e049488a3c", "original_path": CASE,
               "upstream_sha256": PIN, "official_log_sha256": sha256(log).hexdigest(), "controls": {}}
    # Preserve exact basenames, source bytes and the mapped-leaf poison proof.
    for name, content, expected, original in (("issue9691.go", src, b"", True),
                                              ("ordering.go", (HERE / "ordering.go.txt").read_bytes(), ORDERING, False)):
        role = "selected" if original else "control"
        case = A["replay_case"]({"name": name, "role": role, "sha256": sha256(content).hexdigest()},
                                content, expected, work, cli, host, rust, out)
        require(case["status"] == case["source_mapping"] == "pass" and set(case["profiles"]) == {"debug", "release"}
                and all(p["status"] == "pass" and p["compiled_as_rust"] == "proved" and p["combined_output_equal"] is True
                        and p["streams_also_equal"] is True for p in case["profiles"].values()), str(case))
        for profile in ("go", "debug", "release"):
            d = out / Path(name).stem
            require((d / (profile+"-split.stdout")).read_bytes() == b"" and
                    (d / (profile+"-split.stderr")).read_bytes() == expected, "wrong split streams: "+name+"/"+profile)
        if original:
            receipt["original"] = case
        else:
            case.pop("official", None)
            receipt["controls"]["ordering"] = case

    # Distinct nil-map panic test: panic strings, not cross-runtime exit codes
    # or backtraces, are the observable under test. An empty loop must not panic.
    for label, body in {"nil": NIL, **NEG}.items():
        module = H["module"](work / label, "range-"+label)
        (module / "main.go").write_bytes(body)
        oracle = work / ("go-"+label)
        run(["go", "build", "-p", "1", "-o", oracle, "."], module, host)
        dst = work / ("rust-"+label)
        if label != "nil":
            q = H["translate"](cli, module, dst, host, "omit", status=2)
            diagnostic = A["clean_refusal"](q, dst, "main.go")
            require(diagnostic and diagnostic["detail"] == "range bindings must be local identifiers", label)
            receipt["controls"][label] = diagnostic
            continue
        def check_panic(path, env, tag):
            q = subprocess.run([path], cwd=empty, env=env, capture_output=True, timeout=20)
            (out / (tag+"-panic.stderr")).write_bytes(q.stderr)
            require(q.returncode != 0 and not q.stdout and q.stderr.startswith(b"before-nil-store\n")
                    and b"assignment to entry in nil map" in q.stderr and b"body-ran" not in q.stderr
                    and b"after-nil-store" not in q.stderr, tag+" did not stop at the nil write")
            return q.returncode
        receipt["controls"]["nil_store_panic"] = {"go": check_panic(oracle, host, "go")}
        oracle.unlink()
        H["translate"](cli, module, dst, host, "omit")
        H["counterpart"](dst, "main.go", sha256(body).hexdigest())
        shutil.rmtree(module)
        for profile, flags in (("debug", []), ("release", ["--release"])):
            exe = H["cargo_program"](bins/"cargo", ["build", "--offline", "--locked", *flags], dst,
                                     rust | {"CARGO_TARGET_DIR": str(work/("panic-target-"+profile))}, False)
            receipt["controls"]["nil_store_panic"][profile] = check_panic(exe, {"HOME":str(empty),"PATH":str(empty)}, profile)
    (out / "receipt.json").write_text(json.dumps(receipt, indent=2)+"\n")
    print("PASS: unchanged fixedbugs/issue9691 + separate Go-free ordering, nil-map panic and clean refusal controls")


if __name__ == "__main__":
    cli, revision, out = Path(sys.argv[1]).resolve(strict=True), sys.argv[2], Path(sys.argv[3]).resolve()
    out.mkdir()
    with tempfile.TemporaryDirectory(prefix="rg-map-range-") as w:
        verify(cli, revision, out, Path(w))
