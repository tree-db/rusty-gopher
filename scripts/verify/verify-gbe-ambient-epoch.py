#!/usr/bin/env python3
"""Match pinned Go's ambient local Epoch output without substituting UTC."""
from pathlib import Path
import hashlib
import json
import os
import shutil
import subprocess
import sys
import tempfile
import time

PIN = "0383d41ee84bd75e07cd5603944af1613477f421"
LESSON = "examples/epoch/epoch.go"
ZONES = ("UTC", "", "Etc/UTC", "America/New_York", ":America/New_York",
         "America/Los_Angeles", "Pacific/Honolulu", "Asia/Kathmandu",
         "Europe/Amsterdam", "Australia/Lord_Howe")
ABS_NY = "/usr/share/zoneinfo/America/New_York"
BIND_PROBE = b'''#[path="src/go_utc_epoch.rs"] mod go_utc_epoch;
fn main() {
    go_utc_epoch::check_ambient_profile();
    println!("{}", std::env::var("TZ").unwrap_or_else(|_| "<unset>".to_owned()));
}
'''
SECONDS = (-1, 0, 1, 504901799, 504901800, 1710053999, 1710054000, 1730613599, 1730613600)
OUTSIDE = b'package main\nimport ("fmt";"time")\nfunc main() { fmt.Println(time.Unix(2145916800, 0)) }\n'
FIXED = ("package main\nimport(\"fmt\";\"time\")\nfunc main(){\n" +
         "".join(f"fmt.Println(time.Unix({s},999999999))\n" for s in SECONDS) + "}\n").encode()
ORACLE = b'''package main
import ("fmt"; "time"; "strconv"; "os")
func main() {
 ns, e := strconv.ParseInt(os.Args[1], 10, 64)
 if e != nil {panic(e)}
 t := time.Unix(0, ns)
 fmt.Println(t)
 fmt.Println(time.Unix(t.Unix(), 0))
}
'''


def run(argv, cwd, env, *, ok=True):
    p = subprocess.run([str(x) for x in argv], cwd=cwd, env=env, capture_output=True, timeout=100)
    if ok:
        assert p.returncode == 0, (argv, p.stderr.decode(errors="replace"))
    return p


def sha(data):
    return hashlib.sha256(data).hexdigest()


def main():
    assert __debug__
    compiler, repo, out = [Path(x).absolute() for x in sys.argv[1:]]
    env = {**os.environ, "GOENV": "off", "GOWORK": "off", "GOTOOLCHAIN": "local",
           "GOPROXY": "off", "GOSUMDB": "off", "GOFLAGS": "", "GOOS": "linux",
           "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0"}
    assert run(["go", "version"], repo, env).stdout.strip() == b"go version go1.26.3 linux/amd64"
    assert run(["rustc", "--version"], repo, env).stdout.split()[1] == b"1.93.1"
    src = run(["git", "--no-replace-objects", "show", f"{PIN}:{LESSON}"], repo,
              {**env, "GIT_NO_LAZY_FETCH":"1"}).stdout
    e = Path(__file__).resolve().parents[2] / "audits/go-by-example/source-index.json"
    desc = next(x for x in json.loads(e.read_text()) if x["path"] == LESSON)
    assert hashlib.sha1(b"blob " + str(len(src)).encode() + b"\0" + src).hexdigest() == desc["sha"]
    rust = Path(run(["rustc", "--print", "sysroot"], repo, env).stdout.decode().strip()) / "bin"
    out.mkdir()
    with tempfile.TemporaryDirectory(dir=out, prefix=".scratch-") as t:
        d = Path(t)
        tools = d / "tools"
        tools.mkdir()
        for n in ("cc", "gcc", "as", "ar", "ld"):
            (tools / n).symlink_to(Path(shutil.which(n)).resolve())
        assert not shutil.which("go", path=str(tools))
        nat = {"PATH": str(tools), "HOME": t, "TMPDIR": t, "LANG": "C"}
        refs, generated, bound = {}, {}, {}
        for name, code in (("original", src), ("transitions", FIXED), ("out-of-window", OUTSIDE), ("oracle", ORACLE)):
            g = d / name
            g.mkdir()
            f = "epoch.go" if name == "original" else "main.go"
            (g / f).write_bytes(code)
            (g / "go.mod").write_text(f"module example.invalid/ambient/{name}\n\ngo 1.26.3\n")
            ref = d / ("go-" + name)
            refs[name] = ref
            run(["go", "build", "-p", "1", "-buildvcs=false", "-o", ref, "."], g, env)
            if name == "oracle":
                continue
            rs = d / (name + "-rust")
            run([compiler, "translate", "--source", g, "--package", ".", "--tests", "omit",
                 "--postprocess", "none", "--out", rs], g, env)
            man = json.loads((rs / "go2rust-manifest.json").read_text())
            row, = man["files"]
            assert (row["go"], row["sha256"]) == (f, sha(code))
            assert (rs / "go2rust-ambient-epoch-profile.json").is_file()
            shutil.rmtree(g)  # Generated programs must stand on their own.
            generated[name] = {}
            for profile, opt in (("debug", 0), ("release", 3)):
                if name=="original":
                    (rs/"binding-probe.rs").write_bytes(BIND_PROBE)
                    bound[profile]=d/("binding-" + profile)
                    run([rust/"rustc","--edition=2021","-Awarnings","-C",f"opt-level={opt}",
                         rs/"binding-probe.rs","--crate-name","binding_probe","-o",bound[profile]],d,nat)
                bin = d / (name + "-" + profile)
                run([rust / "rustc", "--edition=2021", "-Awarnings", "-C", f"opt-level={opt}",
                     "--crate-name", "go2rust_output", rs / "src/main.rs", "-o", bin], d, nat)
                generated[name][profile] = bin

        records = {"compiler_sha256": sha(compiler.read_bytes()), "source_sha256": sha(src),
                   "upstream_commit": PIN, "live": {}, "transitions": {}, "absolute_binding": {}, "refused": {}}
        root = Path("/usr/share/zoneinfo")
        named = {str((root / z).resolve()) for z in ZONES if z and not z.startswith(":")}
        local = Path("/etc/localtime")
        zones = [*ZONES, ABS_NY, ":"+ABS_NY]
        if local.is_file() and str(local.resolve()) in named:
            zones.extend([None, "/etc/localtime"])
        else:
            records["unset_timezone_not_run"] = "system localtime is outside the checked asset set"
        for tz in zones:
            child = nat if tz is None else {**nat, "TZ": tz}
            label = "(unset)" if tz is None else (tz or "(empty)")
            vals = {}
            for who, bin in {"go": refs["original"], **generated["original"]}.items():
                a = time.time_ns()
                p = run([bin], d, child)
                b = time.time_ns()
                lines = p.stdout.splitlines()
                assert not p.stderr and len(lines)==6, (who, p.stdout, p.stderr)
                seconds, millis, nanos = map(int, lines[1:4])
                assert a <= nanos <= b, (who, tz, a, nanos, b)
                assert seconds == nanos//10**9 and millis == nanos//10**6
                expected, no_fraction = run([refs["oracle"], nanos], d, child).stdout.splitlines()
                wall, marker, monotonic = lines[0].partition(b" m=+")
                assert wall == expected == lines[5] and lines[4] == no_fraction
                assert marker and len(monotonic.split(b".")[1])==9
                vals[who] = {"reference_wall_matches":True,"unix_relationships_match":True}
            records["live"][label] = vals
            relative = None if tz is None else tz.removeprefix(":")
            if relative in ("", "UTC"):
                expected_binding = tz
            else:
                source_asset = (local if relative is None or relative=="/etc/localtime"
                                else root/relative)
                expected_binding = ":" + str(source_asset.resolve())
            for who, probe in bound.items():
                assert run([probe], d, child).stdout.decode()==expected_binding + "\n",(label,who)
            records["absolute_binding"][label] = "retained explicit UTC" if relative in ("","UTC") else "matched canonical absolute file"
            ref = run([refs["transitions"]], d, child).stdout
            for who, bin in generated["transitions"].items():
                p = run([bin], d, child)
                assert p.stdout==ref and not p.stderr,(who,tz,p.stdout,ref)
            records["transitions"][label] = ref.decode().splitlines()
        alternate = d/"alternate-zoneinfo"
        (alternate/"America").mkdir(parents=True)
        shutil.copyfile(root/"Etc/UTC", alternate/"America"/"New_York")
        real_zone = {**nat, "TZ":"America/New_York"}
        replaced = {**real_zone, "TZDIR":str(alternate)}
        # Go ignores this alternate libc asset; do not silently use it in Rust.
        assert run([refs["transitions"]], d, real_zone).stdout == run([refs["transitions"]], d, replaced).stdout
        for label, select in (
            ("posix", {"TZ":"EST5EDT,M3.2.0,M11.1.0"}),
            ("leap-seconds", {"TZ":"right/UTC"}),
            ("unknown", {"TZ":"Arbitrary/Zone"}),
            ("alternate-tzdir", {"TZ":"America/New_York","TZDIR":str(alternate)}),
            ("absolute-with-tzdir", {"TZ":ABS_NY,"TZDIR":str(alternate)}),
            ("absolute-outside-set", {"TZ":str(alternate/"America"/"New_York")}),
        ):
            for who, bin in generated["original"].items():
                p = run([bin], d, {**nat, **select}, ok=False)
                assert p.returncode==2 and not p.stdout and b"unsupported ambient Epoch timezone:" in p.stderr,(label,who,p)
            records["refused"][label] = {"debug":2, "release":2}
        for who, bin in generated["out-of-window"].items():
            p = run([bin], d, {**nat, "TZ":"America/New_York"}, ok=False)
            assert p.returncode==2 and not p.stdout and b"outside the certified 1969-2037 window" in p.stderr
            child = {**nat, "TZ":"UTC"}
            assert run([bin],d,child).stdout == run([refs["out-of-window"]],d,child).stdout
        records["refused"]["outside-local-window"] = {"debug":2, "release":2, "utc_control_passed":True}
        (out/"result.json").write_text(json.dumps(records,indent=2,sort_keys=True)+"\n")
        print(f"verified unchanged Epoch in {len(zones)} timezone environments; {len(zones)*len(SECONDS)} exact transition rows/profile and {len(records['refused'])} fenced timezone identities/profile")

if __name__ == "__main__":
    main()
