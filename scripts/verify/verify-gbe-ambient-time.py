#!/usr/bin/env python3
"""Check the unchanged Time lesson without treating explicit UTC stamps as local."""
from pathlib import Path
import datetime as dt
import hashlib
import json
import os
import runpy
import shutil
import sys
import tempfile
import time
from types import SimpleNamespace

HERE = Path(__file__).resolve().parent
UTC = runpy.run_path(str(HERE/"verify-gbe-utc-time.py"))
EPOCH = runpy.run_path(str(HERE/"verify-gbe-ambient-epoch.py"))
run, sha, oracle, pin = (EPOCH[k] for k in ("run", "sha", "ORACLE", "PIN"))
ZONES = ["UTC","", "America/New_York", "Pacific/Honolulu", "Asia/Kathmandu", "Australia/Lord_Howe"]
MIXED = b'''package main
import ("fmt";"time")
func main(){
    t := time.Unix(1710053999,999999999)
    u := time.Date(2024,3,10,6,59,59,999999999,time.UTC)
    step := time.Nanosecond
    fmt.Println(t)
    fmt.Println(u)
    fmt.Println(t.Equal(u))
    fmt.Println(t.Add(step))
    fmt.Println(u.Add(step))
    fmt.Println(u.Location())
    fold := time.Unix(1730613599,999999999)
    utc := time.Date(2024,11,3,5,59,59,999999999,time.UTC)
    fmt.Println(fold)
    fmt.Println(utc)
    fmt.Println(fold.Add(step))
    fmt.Println(utc.Add(step))
    fmt.Println(utc.Add(step).Hour())
}
'''
LOCAL_GETTER = b'''package main
import("fmt";"time")
func main(){fmt.Println(time.Now().Year())}
'''
LOCAL_LOCATION_AFTER_ADD = b'''package main
import("fmt";"time")
func main(){fmt.Println(time.Unix(1710053999,0).Add(time.Second).Location())}
'''


def main():
    assert __debug__ and len(sys.argv)==4
    compiler, upstream, out = [Path(x).absolute() for x in sys.argv[1:]]
    env = {**os.environ, "GOENV":"off","GOWORK":"off","GOTOOLCHAIN":"local","GOPROXY":"off",
           "GOSUMDB":"off","GOFLAGS":"","GOOS":"linux","GOARCH":"amd64","GOAMD64":"v1","CGO_ENABLED":"0"}
    assert run(["go","version"],upstream,env).stdout.strip()==b"go version go1.26.3 linux/amd64"
    rust=Path(run(["rustc","--print","sysroot"],upstream,env).stdout.decode().strip())/"bin"
    assert run([rust/"rustc","--version"],upstream,env).stdout.split()[1]==b"1.93.1"
    def upstream_file(name):
        return run(["git","--no-replace-objects","show",f"{pin}:examples/{name}/{name}.go"],upstream,
                   {**env,"GIT_NO_LAZY_FETCH":"1"}).stdout
    orig=upstream_file("time")
    assert sha(orig)==UTC["SHA"]
    assert hashlib.sha1(b"blob "+str(len(orig)).encode()+b"\0"+orig).hexdigest()==UTC["BLOB"]
    out.mkdir()
    with tempfile.TemporaryDirectory(dir=out,prefix=".scratch-") as s:
        d=Path(s)
        t=d/"tools"; t.mkdir()
        for name in ("cc","gcc","as","ar","ld"):
            (t/name).symlink_to(Path(shutil.which(name)).resolve())
        assert not shutil.which("go",path=str(t))
        nat={"PATH":str(t),"HOME":s,"TMPDIR":s,"LANG":"C"}
        refs, builds = {}, {}
        receipt={"upstream_commit":pin,"original_sha256":sha(orig),"compiler_sha256":sha(compiler.read_bytes()),
                 "live":{},"mixed":{},"utc_extremes":{},"compile_refusals":{},"runtime_refusals":{}}
        cases=(("original",orig),("mixed",MIXED),("utc-extremes",UTC["FIXED"]),("oracle",oracle),
               ("local-getter",LOCAL_GETTER),("local-location-after-add",LOCAL_LOCATION_AFTER_ADD),
               ("unsupported-layout", b'package main\nimport ("fmt";"time")\nfunc main(){fmt.Println(time.Now().Format(time.RFC822))}\n'))
        profiles=(("debug",0),("release",3))
        def native(rs, dest, opt):
            run([rust/"rustc","--edition=2021","-Awarnings","-C",f"opt-level={opt}",
                 "--crate-name","go2rust_output",rs/"src/main.rs","-o",dest],d,nat)
        for name, code in cases:
            g=d/name; g.mkdir()
            path="time.go" if name=="original" else "main.go"
            (g/path).write_bytes(code)
            (g/"go.mod").write_text(f"module example.invalid/ambient/time/{name}\n\ngo 1.26.3\n")
            ref=d/("go-"+name)
            run(["go","build","-p","1","-buildvcs=false","-o",ref,"."],g,env)
            refs[name]=ref
            if name=="oracle":
                continue
            rs=d/(name+"-rust")
            res=run([compiler,"translate","--source",g,"--package",".","--tests","omit",
                     "--postprocess","none","--out",rs],g,env,ok=False)
            if name in ("local-getter","local-location-after-add","unsupported-layout"):
                assert res.returncode==2 and not os.path.lexists(rs),(name,res)
                diag=json.loads(res.stderr)
                assert diag["code"]=="unsupported",diag
                want = "unsupported import time" if name=="unsupported-layout" else "requires explicit --utc-clock"
                assert want in diag["detail"],diag
                receipt["compile_refusals"][name]=diag["detail"]
                continue
            assert res.returncode==0,(name,res.stderr)
            row,=json.loads((rs/"go2rust-manifest.json").read_text())["files"]
            assert (row["go"],row["sha256"])==(path,sha(code))
            assert (rs/"go2rust-ambient-epoch-profile.json").is_file()
            shutil.rmtree(g)
            builds[name]={}
            for profile,opt in profiles:
                exe=d/(name+"-"+profile)
                native(rs,exe,opt)
                builds[name][profile]=exe
            if name=="mixed":
                runtime=rs/"src/go_utc_epoch.rs"
                before=runtime.read_bytes()
                token=b"Self { local: self.local, ..Self::checked(self.ns + i128::from(d), None) }"
                assert before.count(token)==1
                runtime.write_bytes(before.replace(token,b"Self::checked(self.ns + i128::from(d), None)"))
                try:
                    mutant=d/"lost-utc-add-zone"
                    native(rs,mutant,0)
                    ny={**nat,"TZ":"America/New_York"}
                    assert run([mutant],d,ny).stdout!=run([ref],d,ny).stdout
                    receipt["mutation"]="losing Add's per-stamp zone breaks the original Go comparison"
                finally:
                    runtime.write_bytes(before)

        def observe(binary, child):
            begin=time.monotonic_ns(); low=time.time_ns()
            p=run([binary],d,child)
            high=time.time_ns(); duration=time.monotonic_ns()-begin
            assert not p.stderr and len(p.stdout.splitlines())==21
            rows=p.stdout.splitlines()
            wall, sep, elapsed_suffix=rows[0].partition(b" m=+")
            assert sep
            ns=(UTC["THEN_NS"]+int(rows[18]))
            expected_local=run([refs["oracle"],ns],d,child).stdout.splitlines()[0]
            assert wall==expected_local,(wall,expected_local)
            # Only normalize the validated first line for the long-standing
            # complete UTC/arithmetic oracle; no UTC reference is imposed
            # on the actual Local sample. All remaining 20 rows stay raw.
            norm=SimpleNamespace(returncode=p.returncode,stderr=p.stderr,
                                 stdout=b"\n".join([UTC["fmt_ns"](ns)+sep+elapsed_suffix,*rows[1:]])+b"\n")
            obs=UTC["observe_time"](norm,low,high,duration)
            obs["local_wall"]=wall.decode()
            return obs

        for zone in ZONES:
            child={**nat,"TZ":zone}
            label=zone or "(empty)"
            receipt["live"][label]={}
            for who,exe in {"go":refs["original"],**builds["original"]}.items():
                receipt["live"][label][who]=observe(exe,child)
            mixed=run([refs["mixed"]],d,child).stdout
            for profile,exe in builds["mixed"].items():
                p=run([exe],d,child)
                assert not p.stderr and p.stdout==mixed,(label,profile,p.stdout,mixed)
            receipt["mixed"][label]=mixed.decode().splitlines()
        for tz in ("America/New_York","Unavailable/Zone"):
            child={**nat,"TZ":tz}
            expected=run([refs["utc-extremes"]],d,child).stdout
            for profile,exe in builds["utc-extremes"].items():
                p=run([exe],d,child)
                assert not p.stderr and p.stdout==expected,(tz,profile,p.stdout)
            receipt["utc_extremes"][tz]={"native_and_both_rust_pass":True,"rows":len(expected.splitlines())}
        for profile,exe in builds["original"].items():
            p=run([exe],d,{**nat,"TZ":"Unavailable/Zone"},ok=False)
            assert p.returncode==2 and not p.stdout and b"unsupported ambient Epoch timezone:" in p.stderr
            receipt["runtime_refusals"][profile]=2
        (out/"result.json").write_text(json.dumps(receipt,indent=2,sort_keys=True)+"\n")
    print(f"verified all 21 unchanged Time rows in {len(ZONES)} zones x Go/debug/release; "
          f"{sum(map(len,receipt['mixed'].values()))} exact mixed zone rows/profile, "
          "plus UTC extrema, three compile refusals and the zone-loss mutant")

if __name__=="__main__":
    main()
