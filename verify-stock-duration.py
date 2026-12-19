#!/usr/bin/env python3
"""Run three pinned Go roots and compare the complete two-entry-point library."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import random
import re
import shutil
import subprocess
import tempfile

if not __debug__:
    raise SystemExit("verifier requires enabled assertions")

REV = "017325bfda0895fe02177e4ebb07962e58735bbf"
PINS = {
    "LICENSE": "ea5ea898692544921f259985e2fc4c2a916472c2",
    "go.mod": "c93d251fbe215e4d2a35d8ef770894875cde9cdf",
    "str2duration.go": "51631db5e79675cd3862c83bd1c300e7b7078665",
    "str2duration_test.go": "989e7940d901607fc6c2fcb788a55042ebb71c46",
}
TESTS = {"TestParseString", "TestParseDuration", "TestString"}
GO_DRIVER = r"""package main
import ("bufio"; "encoding/hex"; "fmt"; "os"; "strconv"; "time"; d "github.com/xhit/go-str2duration/v2")
func main() {
    sc := bufio.NewScanner(os.Stdin)
    for sc.Scan() {
        s := sc.Text()
        switch s[0] {
        case 'N':
            n, err := strconv.ParseInt(s[1:], 10, 64)
            if err != nil { panic(err) }
            v := time.Duration(n)
            out := d.String(v)
            w, parseErr := d.ParseDuration(out)
            if parseErr != nil { fmt.Printf("%x|%x|err|%x\n", v.String(), out, parseErr.Error()) }
            else { fmt.Printf("%x|%x|ok|%d\n", v.String(), out, int64(w)) }
        case 'P':
            b, err := hex.DecodeString(s[1:])
            if err != nil { panic(err) }
            v, e := d.ParseDuration(string(b))
            if e != nil { fmt.Printf("err|%d|%x\n", int64(v), e.Error()) }
            else { fmt.Printf("ok|%d\n", int64(v)) }
        default: panic("bad tape")
        }
    }
    if sc.Err() != nil { panic(sc.Err()) }
}
""".replace("}\n            else", "} else")
RUST_DRIVER = r"""
use std::io::{self, BufRead};
use std::fmt::Write;
use go2rust_output::go_string::Str;
use go2rust_output::@GROUP@::{g_ParseDuration, g_String, g_StockDurationText};
fn hex(x: &[u8]) -> String {
    let mut out = String::with_capacity(x.len() * 2);
    for n in x { write!(&mut out, "{n:02x}").unwrap(); }
    out
}
fn main() {
    for line in io::stdin().lock().lines() {
        let line = line.unwrap();
        let s = &line[1..];
        match line.as_bytes()[0] {
            b'N' => {
                let n: i64 = s.parse().unwrap();
                let stock = g_StockDurationText(n);
                let custom = g_String(n);
                let (again, error) = g_ParseDuration(custom.clone());
                match error {
                    Some(ref err) => println!("{}|{}|err|{}", hex(stock.bytes()),hex(custom.bytes()),hex(@ERR@)),
                    None => println!("{}|{}|ok|{again}", hex(stock.bytes()),hex(custom.bytes())),
                }
            }
            b'P' => {
                let bytes: Vec<_> = (0..s.len()).step_by(2).map(|i| u8::from_str_radix(&s[i..i+2], 16).unwrap()).collect();
                let (n, error) = g_ParseDuration(Str::new(&bytes));
                match error {
                    Some(ref err) => println!("err|{n}|{}", hex(@ERR@)),
                    None => println!("ok|{n}"),
                }
            }
            _ => panic!("bad tape"),
        }
    }
}
"""
EXTRA = '''package str2duration
import clock "time"
func StockDurationText(n int64) string { return clock.Duration(n).String() }
'''
DIAG = '''package str2duration
import ("testing"; clock "time")
func TestDurationDiagnostic(t *testing.T) {
    d := clock.Duration(-1001)
    t.Errorf("DURATION-DIAG|%s|%v|%q", d, d, d)
}
'''
MAP = '''package main
import "fmt"

var table = map[string]int64{"": -1, "zero": 0, "raw\\xff": -9223372036854775808, "µs": 1000}
func key() string { fmt.Println("key"); return "zero" }
func value(s string) (int64, bool) { v, ok := table[s]; return v, ok }
func main() {
    table := 7
    z, zok := value(key())
    m, mok := value("missing")
    a, aok := value("raw\\xff")
    b, bok := value("µs")
    fmt.Println(table)
    fmt.Println(z, zok, m, mok)
    fmt.Println(a, aok, b, bok)
    empty, present := value("")
    fmt.Println(empty, present)
}
'''
MAP_NEG = 'package control\nvar table = map[string]int64{"x": 2}\nfunc Read() int64 { return table["x"] }\n'
NEGS = {
    "clock": ('package control\nimport "time"\nfunc TestValue() int64 { _ = time.Now(); return int64(time.Second) }\n', "unsupported import time"),
    "higher-method": ('package control\nimport "time"\nfunc Value(d time.Duration) float64 { return d.Seconds() }\n', "only the direct stock Duration.String method is lowered"),
    "impostor": ('package control\ntype Duration int64\nfunc (d Duration) String() string { return "local" }\nfunc Value() string { return Duration(10).String() }\n', None),
    "grouped-builtin": ('package control\nimport "time"\nfunc Value(s []int) int { return int(time.Nanosecond) + (len)(s) }\n', "parenthesized builtin"),
    "map-nil-binding": (MAP_NEG.replace('map[string]int64{"x": 2}', 'map[string]int64(nil)'), "global maps require constant flat literals"),
    "map-index-write": (MAP_NEG + 'func Store() { table["x"] = 5 }\n', "static global maps support range only"),
    "map-alias": (MAP_NEG + 'func Escape() map[string]int64 { return table }\n', "static global maps support range only"),
    "map-delete": (MAP_NEG + 'func Erase() { delete(table, "x") }\n', "static global maps support range only"),
    "map-range": (MAP_NEG + 'func Iterate() { for k := range table { _ = k } }\n', "static global maps support range only"),
}


def sha(b):
    return hashlib.sha256(b).hexdigest()


def run(args, *, cwd, env, expected=None, data=None):
    p = subprocess.run([str(a) for a in args], cwd=cwd, env=env, input=data, capture_output=True, timeout=150)
    if expected is not None and p.returncode != expected:
        raise SystemExit(f"{Path(args[0]).name}: expected {expected}, got {p.returncode}\n"
                         + (p.stdout + p.stderr).decode("utf-8", "backslashreplace"))
    return p


def replay(o, w):
    compiler = o.compiler.resolve(strict=True)
    assert sha(compiler.read_bytes()) == o.compiler_sha
    go, rustc = [Path(shutil.which(x)).resolve() for x in ("go", "rustc")]
    env = os.environ.copy()
    for k in ("GOEXPERIMENT", "GOCOMPILEDEBUG", "GODEBUG", "GOCACHEPROG"):
        env.pop(k, None)
    if bridge := env.pop("RG_STOCK_DURATION_GOCACHEPROG", ""):
        env["GOCACHEPROG"] = bridge
    env.update(GOENV="off", GOWORK="off", GOFLAGS="", GOPROXY="off", GOSUMDB="off",
               GOTOOLCHAIN="local", GOOS="linux", GOARCH="amd64", GOAMD64="v1",
               GOTELEMETRY="off", CGO_ENABLED="0", GOMAXPROCS="1", LC_ALL="C")
    def g(*a, cwd=w, expected=0, data=None):
        return run([go, *a], cwd=cwd, env=env, expected=expected, data=data)
    assert g("env", "GOVERSION", "GOOS", "GOARCH", "GOAMD64", "GOEXPERIMENT").stdout.splitlines() == [
        b"go1.26.3", b"linux", b"amd64", b"v1", b""]
    assert g("version", "-m", compiler).stdout.splitlines()[0].endswith(b": go1.26.3")
    native = w / "native"
    native.mkdir()
    sys = Path(subprocess.check_output([rustc, "--print", "sysroot"], text=True).strip()) / "bin"
    for t in ("cargo", "rustc", "rustdoc"):
        (native / t).symlink_to(sys / t)
    for t in ("cc", "gcc", "ar", "as", "ld"):
        (native / t).symlink_to(Path(shutil.which(t)).resolve())
    home = w / "home"
    home.mkdir()
    rust_env = dict(PATH=str(native), HOME=str(home), CARGO_HOME=str(home), LC_ALL="C",
                    CARGO_BUILD_JOBS="1", CARGO_INCREMENTAL="0", CARGO_PROFILE_DEV_DEBUG="0", RUSTFLAGS="-Awarnings")
    assert shutil.which("go", path=str(native)) is None
    rust_profile = run([native / "rustc", "-vV"], cwd=w, env=rust_env, expected=0).stdout.decode()
    assert "release: 1.93.1\n" in rust_profile and "host: x86_64-unknown-linux-gnu\n" in rust_profile
    original = w / "original"
    original.mkdir()
    for n, expect in PINS.items():
        b = (o.upstream / n).read_bytes()
        assert hashlib.sha1(b"blob " + str(len(b)).encode() + b"\x00" + b, usedforsecurity=False).hexdigest() == expect, n
        (original / n).write_bytes(b)
    t = g("test", "-p=1", "-count=1", "-buildvcs=false", "-v", ".", cwd=original)
    assert {m.decode() for m in re.findall(rb"(?m)^--- PASS: (Test\w+)", t.stdout)} == TESTS
    def trans(src, out, tests, prior=None, expected=0):
        return run([prior or compiler, "translate", "--source", src, "--package", ".", "--tests", tests,
                    "--postprocess", "none", "--out", out], env=env, cwd=w, expected=expected)
    if o.baseline:
        out = w / "old-must-not-exist"
        prior = trans(original, out, "unit-examples", o.baseline.resolve(strict=True), 2)
        assert not out.exists() and b"unsupported import time" in prior.stderr
        (o.evidence / "old-refusal.json").write_bytes(prior.stderr)
    pristine = w / "pristine"
    trans(original, pristine, "unit-examples")
    man = json.loads((pristine / "go2rust-manifest.json").read_bytes())
    assert {f["go"] for f in man["files"]} == {"str2duration.go", "str2duration_test.go"}
    assert all((pristine / f["rust"]).stat().st_size for f in man["files"])
    chosen = json.loads((pristine / "go2rust-test-selection.json").read_bytes())["roots"]
    assert {x["name"] for x in chosen if x["selected"] and x["kind"] == "unit"} == TESTS and len(chosen) == 3
    held = w / "held"
    shutil.copytree(original, held)
    (held / "stock_text.go").write_text(EXTRA)
    paired = w / "paired"
    trans(held, paired, "omit")
    (held / "stock_diagnostic_test.go").write_text(DIAG)
    diagnostic = w / "diagnostic"
    trans(held, diagnostic, "unit-examples")
    gd = g("test", "-p=1", "-count=1", "-buildvcs=false", "-v", "-run", "^TestDurationDiagnostic$", ".",
           cwd=held, expected=1)
    def marker(p):
        values = re.findall(rb"(?m)DURATION-DIAG\|[^\r\n]*", p.stdout + p.stderr)
        assert len(values) == 1, values
        return values[0]
    gd_expected = 'DURATION-DIAG|-1.001µs|-1.001µs|"-1.001µs"'.encode()
    assert marker(gd) == gd_expected
    (o.evidence / "quoted-diagnostic.bin").write_bytes(gd_expected)
    group, = [x.name for x in (paired / "src/groups").iterdir()]
    assert re.fullmatch(r"p_[0-9a-f]{16}", group)
    # Exact current error ABI, simple Rc<Str> or tagged GoError.
    if (paired / "src/go_error.rs").is_file():
        err = "go2rust_output::go_error::error_text(&Some(err.clone())).bytes()"
    else:
        err = "err.bytes()"
    driver_dir = paired / "src/bin"
    driver_dir.mkdir()
    (driver_dir / "paired.rs").write_text(RUST_DRIVER.replace("@GROUP@", group).replace("@ERR@", err))
    (held / "cmd/pair").mkdir(parents=True)
    (held / "cmd/pair/main.go").write_text(GO_DRIVER)
    boundary = [0, 1, 10, 100, 1000, 1000000, 10**9, 10**9*60, 10**9*3600, 10**9*86400,
                10**9*604800, 2**63-1]
    nums = {max(-2**63,min(2**63-1, sign*(v+d))) for v in boundary for d in range(-5,6) for sign in (-1,1)}
    nums.add(-2**63)
    rng = random.Random(20261219)
    nums.update(rng.randrange(-2**63, 2**63) for _ in range(2048))
    badgood = [b"", b"+", b"-", b"0", b"-0", b"1", b"-.s", b"0.s", b".5ns", b"\xff",
               b"1ms\xff", b"1\x00s", b"1e999s", b"9223372036854775807ns", b"9223372036854775808ns",
               b"-9223372036854775808ns", b"9223372036854775807ns1ns", b"9.223372036854775807s",
               b"12h5m3.008000000000000000001s", b"1w2d", "1µs".encode(), "1μs".encode()]
    for _ in range(512):
        u = rng.choice([b"ns",b"us",b"ms",b"s",b"m",b"h",b"d",b"w",b"XX"])
        badgood.append(f"{rng.choice(['', '+','-'])}{rng.randrange(10**12)}.{rng.randrange(10**20):020d}".encode()+u)
    tape = ("".join(f"N{q}\n" for q in sorted(nums)) + "".join(f"P{x.hex()}\n" for x in badgood)).encode()
    check = g("run", "-p=1", "-buildvcs=false", "./cmd/pair", cwd=held, data=tape)
    assert check.stderr == b"" and check.stdout.count(b"\n") == tape.count(b"\n")
    (o.evidence / "tape.in").write_bytes(tape)
    (o.evidence / "go.rows").write_bytes(check.stdout)
    (o.evidence / "go.tests").write_bytes(t.stdout)
    original.rename(w / "hidden-original")
    held.rename(w / "hidden-held")
    for case in ("pristine", "paired", "diagnostic"):
        crate = w / case
        shutil.copytree(crate, o.evidence / case)
        for mode in ("debug", "release"):
            opts = [] if mode == "debug" else ["--release"]
            command = ["run", "--quiet", "--bin", "paired"] if case == "paired" else ["test", "--lib"]
            suffix = ["--", "TestDurationDiagnostic", "--nocapture"] if case == "diagnostic" else []
            result = run([native / "cargo", *command, "--offline", "--locked", *opts, *suffix],
                         cwd=crate, env=rust_env, expected=101 if case == "diagnostic" else 0,
                         data=tape if case == "paired" else None)
            if case == "pristine":
                assert {m.decode() for m in re.findall(rb"(?m)^test .*::g_(Test\w+) \.\.\. ok$", result.stdout)} == TESTS
            elif case == "paired":
                assert result.stdout == check.stdout and not result.stderr
            else:
                assert marker(result) == gd_expected
            (o.evidence / f"{case}.{mode}.stdout").write_bytes(result.stdout)
        shutil.rmtree(crate / "target")
    map_src = w / "map-source"
    map_src.mkdir()
    (map_src / "go.mod").write_bytes(b"module proof.invalid/readonly-map\ngo 1.26\n")
    (map_src / "map.go").write_text(MAP)
    got_map_go = g("run", "-p=1", "-buildvcs=false", ".", cwd=map_src)
    expected_map = b"key\n7\n0 true 0 false\n-9223372036854775808 true 1000 true\n-1 true\n"
    assert got_map_go.stdout == expected_map and not got_map_go.stderr
    map_crate = w / "map-crate"
    trans(map_src, map_crate, "omit")
    shutil.copytree(map_crate, o.evidence / "map-crate")
    map_src.rename(w / "hidden-map-source")
    for mode in ("debug", "release"):
        opts = [] if mode == "debug" else ["--release"]
        p_map = run([native / "cargo", "run", "--offline", "--locked", "--quiet", *opts],
                    cwd=map_crate, env=rust_env, expected=0)
        assert p_map.stdout == got_map_go.stdout and not p_map.stderr
    shutil.rmtree(map_crate / "target")
    (o.evidence / "readonly-map.stdout").write_bytes(expected_map)
    summary = {"compiler": o.compiler_sha, "upstream": REV, "rows_per_rust_profile": tape.count(b"\n"),
               "row_sha256": sha(check.stdout), "tests": sorted(TESTS), "rust": rust_profile,
               "diagnostic_sha256": sha(gd_expected), "readonly_map_sha256": sha(expected_map), "controls": {}}
    for name, (src, reason) in NEGS.items():
        p = w / name
        p.mkdir()
        (p / "go.mod").write_text("module proof.invalid/duration\ngo 1.26\n")
        (p / "source.go").write_text(src)
        g("build", "-p=1", "-buildvcs=false", ".", cwd=p)
        out = w / (name + "-rust")
        got = trans(p, out, "omit", expected=2 if reason else 0)
        if reason:
            assert not out.exists() and reason in json.loads(got.stderr)["detail"], got.stderr
        else:
            assert b"duration_text(" not in (out / "src/go_string.rs").read_bytes()
        summary["controls"][name] = "adapter not activated" if not reason else "refused"
    (o.evidence / "summary.json").write_text(json.dumps(summary, sort_keys=True, indent=2) + "\n")


p = argparse.ArgumentParser()
p.add_argument("compiler", type=Path)
p.add_argument("compiler_sha")
p.add_argument("upstream", type=Path)
p.add_argument("evidence", type=Path)
p.add_argument("--baseline", type=Path)
o = p.parse_args()
assert re.fullmatch(r"[a-f0-9]{64}", o.compiler_sha)
o.evidence = o.evidence.resolve()
o.evidence.mkdir()
with tempfile.TemporaryDirectory(prefix="stock-duration-verify-") as temp:
    replay(o, Path(temp))
