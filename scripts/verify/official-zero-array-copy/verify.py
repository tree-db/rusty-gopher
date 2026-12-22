#!/usr/bin/env python3
"""Require real Go+Rust zero-size array/slice copy parity on one unchanged fixedbugs root."""
from hashlib import sha256
import json
import os
from pathlib import Path
from runpy import run_path
import shutil
import sys
import tempfile

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[2]
A = run_path(str(ROOT / "audits/go-testdir-run/run.py"))
H = run_path(str(HERE.parent / "scanner" / "verify.py"))
run, require = H["run"], H["require"]
CASE = "fixedbugs/issue8620.go"
PIN = "c3f0d8389407ddfddc7794ef7673014b2c4ab7108e53a78fa958efb139ae9adb"
ORDERING = b"2 5 4 6 2\n0 0 6 6 0\n6 6 0 4 0\n"
NEGATIVE = {
    'raw_address': 'func observe(s []struct{}) int { return len(s) }; func main(){ var a [4]struct{}; println(observe(a[:])); _ = &a }',
    'dynamic_bound': 'func observe(s []struct{}) int { return len(s) }; func main(){ var a [4]struct{}; i:=1; println(observe(a[i:])) }',
    'identity_consumer': 'func equal(a,b []struct{}) bool {return &a[0]==&b[0]}; func main(){var x [2]struct{};println(equal(x[:],x[1:]))}',
    'capture': 'func observe(s []struct{}) int{return len(s)};func main(){var x [4]struct{};println(observe(x[:])); f:=func(){println(len(x))}; f()}',
    'raw_range': 'func observe(s []struct{}) int{return len(s)};func main(){var x [4]struct{};for i:=range x{x[i]=struct{}{}};println(observe(x[:]))}',
    'mixed_order': 'func observe(a,b []struct{})int{return copy(a,b)}; func work()[]struct{}{return nil};func main(){var x [4]struct{};_ = observe(x[1:],work())}',
    'effectful_bound': 'func low()int{return 1};func observe(s []struct{})int{return len(s)};func main(){var x [4]struct{};_ = observe(x[low():])}',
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
    regex = "^Test$/^fixedbugs$/^issue8620[.]go$"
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
    for name, content, expected, original in (("issue8620.go", src, b"", True),
                                              ("windows.go", (HERE / "windows.go.txt").read_bytes(), ORDERING, False)):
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
            receipt["controls"]["windows"] = case

    for label, snippet in NEGATIVE.items():
        module = H["module"](work / label, "probe-"+label)
        (module / "main.go").write_text("package main\n"+snippet+"\n")
        run(["go", "build", "-p", "1", "-o", work/("native-"+label), "."], module, host)
        dst = work / ("rust-"+label)
        p = H["translate"](cli, module, dst, host, "omit", status=2)
        why = A["clean_refusal"](p, dst, "main.go")
        require(why is not None, label + " was not cleanly refused")
        receipt["controls"][label] = why
    invalid = H["module"](work / "constant_bounds", "constant-bounds")
    (invalid / "main.go").write_text("package main\nfunc main(){var a [4]struct{};_ = a[:5]}\n")
    bad = run(["go", "build", "-o", work / "must-not-exist", "."], invalid, host, status=1)
    require(b"out of bounds" in bad.stderr and not (work/"must-not-exist").exists(), "unexpected invalid constant-bound result")
    (out / "go-invalid-constant-bound.stderr").write_bytes(bad.stderr)
    receipt["controls"]["constant_bounds"] = "rejected by Go type checker before translation"
    (out / "receipt.json").write_text(json.dumps(receipt, indent=2)+"\n")
    print("PASS: original issue8620, Go-free unequal-window lengths/capacities/copy counts, and separate refusal controls")


if __name__ == "__main__":
    cli, revision, out = Path(sys.argv[1]).resolve(strict=True), sys.argv[2], Path(sys.argv[3]).resolve()
    out.mkdir()
    with tempfile.TemporaryDirectory(prefix="rg-zero-array-") as w:
        verify(cli, revision, out, Path(w))
