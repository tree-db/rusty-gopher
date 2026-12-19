#!/usr/bin/env python3
"""Verify the unchanged Epoch lesson against independent real time brackets."""
import datetime as dt
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import tempfile
import time

SHA = "cb0dda38d90a869183761e32fded472ea323dcfd5405486d37f12f3d836531bf"
BLOB = "f77ab3030c987e000ff477db24bfdd37bb333947"
PIN = "0383d41ee84bd75e07cd5603944af1613477f421"
B = 1_000_000_000
ZERO = dt.datetime(1970, 1, 1)
MONO = re.compile(rb"^(.*) m=\+([0-9]+)\.([0-9]{9})$")
FIXED = br"""package main
import ( clock "time"; show "fmt" )
func main(){
    a := clock.Unix(0, -1)
    show.Println(a)
    show.Println(a.Unix())
    show.Println(a.UnixMilli())
    show.Println(a.UnixNano())
    b := clock.Unix(-2, 1000000001)
    show.Println(b)
    show.Println(b.UnixMilli())
    c := clock.UnixMilli(-1001)
    show.Println(c)
    show.Println(c.UnixNano())
    d := clock.UnixMicro(-1)
    show.Println(d)
    show.Println(d.UnixMicro())
    leap := clock.Unix(951782400, 120000000)
    show.Println(leap)
    earliest := clock.Unix(-62135596800, 0)
    show.Println(earliest)
}
"""
WANT = b"""1969-12-31 23:59:59.999999999 +0000 UTC
-1
-1
-1
1969-12-31 23:59:59.000000001 +0000 UTC
-1000
1969-12-31 23:59:58.999 +0000 UTC
-1001000000
1969-12-31 23:59:59.999999 +0000 UTC
-1
2000-02-29 00:00:00.12 +0000 UTC
0001-01-01 00:00:00 +0000 UTC
"""
DENY = {
    "calendar-escape": br"""package main
import("time";"fmt")
func main(){ fmt.Println(time.Unix(253402300800,0)) }
""",
    "non-utc-zone": br"""package main
import("time";"fmt")
func main(){ t:=time.Now(); fmt.Println(t.In(time.FixedZone("east",3600))) }
""",
}

def run(args, env, cwd, check=True):
    p = subprocess.run(args, env=env, cwd=cwd, capture_output=True, timeout=70)
    if check and p.returncode:
        raise RuntimeError((args, p.returncode, p.stdout, p.stderr))
    return p


def fmt_ns(n):
    sec, sub = divmod(n, B)
    t = ZERO + dt.timedelta(seconds=sec)
    s = f"{t.year:04}-{t.month:02}-{t.day:02} {t.hour:02}:{t.minute:02}:{t.second:02}"
    if sub:
        s += f".{sub:09}".rstrip("0")
    return (s + " +0000 UTC").encode("ascii")


def observe_live(p, low, high, elapsed):
    assert p.returncode == 0 and not p.stderr, p
    lines = p.stdout.splitlines()
    assert len(lines) == 6, lines
    wall, seconds, millis, nanos, inv_seconds, inv_nanos = lines
    s, ms, ns = int(seconds), int(millis), int(nanos)
    assert low <= ns <= high, (low, ns, high)
    assert s == ns // B and ms == ns // 1_000_000, (s, ms, ns)
    m = MONO.fullmatch(wall)
    assert m and m[1] == fmt_ns(ns), (wall, ns)
    monotonic = int(m[2]) * B + int(m[3])
    assert 0 <= monotonic <= elapsed, (monotonic, elapsed)
    assert inv_seconds == fmt_ns(s * B) and inv_nanos == fmt_ns(ns), (inv_seconds, inv_nanos)
    return dict(before_ns=low, after_ns=high, observed_ns=ns, monotonic_ns=monotonic,
                process_elapsed_ns=elapsed, stdout_sha256=hashlib.sha256(p.stdout).hexdigest())


def main():
    if not __debug__ or len(sys.argv) != 4:
        raise SystemExit("run without -O: verify-gbe-utc-epoch.py COMPILER PINNED_GOBYEXAMPLE NEW_EVIDENCE")
    compiler, repo = (Path(x).resolve(strict=True) for x in sys.argv[1:3])
    out = Path(sys.argv[3]).absolute()
    assert not os.path.lexists(out)
    original = (repo / "examples" / "epoch" / "epoch.go").read_bytes()
    assert hashlib.sha256(original).hexdigest() == SHA
    assert hashlib.sha1(b"blob " + str(len(original)).encode() + b"\0" + original).hexdigest() == BLOB
    env = {k: os.environ[k] for k in ("PATH","HOME","GOCACHE","GOMODCACHE","GOCACHEPROG","LD_LIBRARY_PATH") if k in os.environ}
    env.update(GOENV="off", GOWORK="off", GOFLAGS="", GOEXPERIMENT="", GOTOOLCHAIN="local",
               GOPROXY="off", GOSUMDB="off", GOOS="linux", GOARCH="amd64", GOAMD64="v1",
               CGO_ENABLED="0", GOMAXPROCS="1", GOTELEMETRY="off")
    assert run(("go","version"), env, Path.cwd()).stdout.strip() == b"go version go1.26.3 linux/amd64"
    if (repo / ".git").exists():
        assert run(("git","rev-parse","HEAD"),env,repo).stdout.strip().decode() == PIN
    rust = Path(os.fsdecode(run(("rustc","--print","sysroot"),env,repo).stdout.strip())) / "bin"
    assert run((rust/"rustc","--version"),env,repo).stdout.split()[1] == b"1.93.1"
    out.mkdir()
    ledger = dict(upstream=PIN, input_sha256=SHA, input_blob=BLOB, go_reference_tz="UTC",
                  compiler_sha256=hashlib.sha256(compiler.read_bytes()).hexdigest(), live={}, refusals={})
    with tempfile.TemporaryDirectory(prefix="closed-utc-epoch-") as td:
        root = Path(td)
        tools = root/"tools"
        tools.mkdir()
        for n in ("cargo","rustc","rustdoc"):
            (tools/n).symlink_to((rust/n).resolve(strict=True))
        for n in ("cc","gcc","as","ar","ld"):
            (tools/n).symlink_to(Path(shutil.which(n)).resolve(strict=True))
        assert not shutil.which("go",path=str(tools))
        nat = dict(PATH=str(tools), HOME=td, CARGO_HOME=td+"/cargo", CARGO_NET_OFFLINE="true",
                   CARGO_BUILD_JOBS="1", CARGO_INCREMENTAL="0", CARGO_PROFILE_DEV_DEBUG="0",
                   RUSTFLAGS="-Awarnings")
        cases = {"original": original, "negative-and-leap": FIXED, **DENY}
        for case, code in cases.items():
            d = root/case
            src, gen, ref = d/"go", d/"rust", d/"reference"
            src.mkdir(parents=True)
            name = "epoch.go" if case == "original" else "main.go"
            (src/name).write_bytes(code)
            (src/"go.mod").write_text("module example.invalid/utcepoch\n\ngo 1.26.3\n")
            run(("go","build","-p","1","-buildvcs=false","-o",ref,"."),env,src)
            cmd = (compiler,"translate","--source",src,"--package",".","--tests","omit","--postprocess","none")
            def refusal(outdir, flags, reason):
                p = run((*cmd,*flags,"--out",outdir),env,d,False)
                assert p.returncode == 2 and not os.path.lexists(outdir), p
                diag = json.loads(p.stderr)
                assert (diag["code"],diag["path"],diag["detail"]) == ("unsupported",name,reason), diag
                return diag
            if case in DENY:
                ledger["refusals"][case] = refusal(gen,("--utc-clock",),"unsupported import time")
                continue
            if case == "original":
                default = d/"default"
                run((*cmd,"--out",default),env,d)
                assert (default/"go2rust-ambient-epoch-profile.json").is_file()
            run((*cmd,"--utc-clock","--out",gen),env,d)
            file, = json.loads((gen/"go2rust-manifest.json").read_bytes())["files"]
            assert file["sha256"] == hashlib.sha256(code).hexdigest()
            leaf = (gen/file["rust"]).read_bytes()
            assert leaf.count(b"Stamp::now(") == int(case == "original")
            assert b"SystemTime::now()" in (gen/"src/go_utc_epoch.rs").read_bytes()
            assert (gen/"go2rust-utc-clock-profile.json").is_file()
            dest = out/case
            dest.mkdir()
            (dest/"source.go.in").write_bytes(code)
            def observe(label, exe, child_env):
                mono = time.monotonic_ns()
                low = time.time_ns()
                p = run((exe,),child_env,d,False)
                high = time.time_ns()
                elapsed = time.monotonic_ns() - mono
                if case == "original":
                    ledger["live"][label] = observe_live(p,low,high,elapsed)
                else:
                    assert p.returncode == 0 and not p.stderr and p.stdout == WANT, p
                (dest/f"{label}.stdout").write_bytes(p.stdout)
                (dest/f"{label}.stderr").write_bytes(p.stderr)
            observe("go",ref,{"TZ":"UTC"})
            shutil.rmtree(src)
            ref.unlink()
            for profile in ("debug","release"):
                extra = ("--release",) if profile == "release" else ()
                run(("cargo","build","--offline","--locked","--quiet",*extra),nat,gen)
                observe(profile, gen/"target"/profile/"go2rust-output",{})
                shutil.rmtree(gen/"target")
            shutil.copytree(gen,dest/"rust")
    (out/"receipt.json").write_text(json.dumps(ledger,indent=2,sort_keys=True)+"\n")
    print("PASS: unchanged Epoch under three contemporary UTC clock brackets, negative and leap-date exact parity, three atomic refusals")

if __name__ == "__main__":
    main()
