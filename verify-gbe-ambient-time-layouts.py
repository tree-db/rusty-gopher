#!/usr/bin/env python3
"""Qualify unchanged scoped Time Formatting/Parsing in ambient zones."""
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

HERE = Path(__file__).resolve().parent
UTC = runpy.run_path(str(HERE/"verify-gbe-utc-time-layouts.py"))
AMB = runpy.run_path(str(HERE/"verify-gbe-ambient-epoch.py"))
run, sha, pin = (AMB[x] for x in ("run","sha","PIN"))
ZONES = ("UTC", "", "Europe/London", "America/New_York", "Pacific/Honolulu", "Asia/Kathmandu", "Australia/Lord_Howe")
# Replace just the sample point in an independent original Go program, so
# actual reference formatting covers the same microsecond as each child.
ORACLE_IMPORT = b'"fmt"'
ORACLE_SAMPLE = b't := time.Now()'
FIXED = b'''package main
import("fmt";"time")
func main(){
    p:=fmt.Println
    numeric, _:=time.Parse(time.RFC3339,"2024-03-31T00:59:59+00:00")
    z, _:=time.Parse(time.RFC3339,"2024-03-31T00:59:59Z")
    after, _:=time.Parse(time.RFC3339,"2024-03-31T01:00:00+00:00")
    negzero, _:=time.Parse(time.RFC3339,"2024-03-31T00:59:59-00:00")
    nozone, _:=time.Parse("3 04 PM","8 41 PM")
    p(numeric)
    p(numeric.Add(time.Second))
    p(z)
    p(z.Add(time.Second))
    p(after)
    p(after.Add(time.Second))
    p(negzero)
    p(nozone)
    p(numeric.Add(time.Second).Format(time.RFC3339))
    p(z.Add(time.Second).Format(time.RFC3339))
}
'''
ONLY_UTC = b'''package main
import("fmt";"time")
func main(){
    z, _:=time.Parse(time.RFC3339,"0000-02-29T23:59:58Z")
    p:=fmt.Println
    p(z)
    p(z.Format(time.RFC3339))
    p(z.Year())
    bad, e:=time.Parse("Mon Jan _2 15:04:05 2006","8:41PM")
    p(bad)
    p(e)
}
'''
DENY = {
    "nonzero-numeric": b'p,_:=time.Parse(time.RFC3339,"2012-11-01T22:08:41+05:30"); fmt.Println(p)',
    "outside-local-zero-lookup": b'p,_:=time.Parse(time.RFC3339,"0000-02-29T23:59:58+00:00"); fmt.Println(p)',
    "alternate-numeric-grammar": b'p,_:=time.Parse("2006-01-02T15:04:05.999999-07:00","2012-11-01T22:08:41+00:00"); fmt.Println(p)',
    "dynamic-parse": b'n:=time.Now(); p,_:=time.Parse(time.RFC3339,n.Format(time.RFC3339)); fmt.Println(p)',
    "outside-local-getters": b'n:=time.Now(); fmt.Println(n.Year())',
    "new-layout": b'fmt.Println(time.Now().Format(time.RFC822))',
}


def main():
    assert __debug__ and len(sys.argv)==4
    compiler, upstream, out = [Path(x).absolute() for x in sys.argv[1:]]
    env={**os.environ,"GOENV":"off","GOWORK":"off","GOTOOLCHAIN":"local","GOFLAGS":"","GOPROXY":"off",
         "GOSUMDB":"off","GOOS":"linux","GOARCH":"amd64","GOAMD64":"v1","CGO_ENABLED":"0"}
    assert run(["go","version"],upstream,env).stdout.strip()==b"go version go1.26.3 linux/amd64"
    rust=Path(run(["rustc","--print","sysroot"],upstream,env).stdout.decode().strip())/"bin"
    assert run([rust/"rustc","--version"],upstream,env).stdout.split()[1]==b"1.93.1"
    name="time-formatting-parsing.go"
    original=run(["git","--no-replace-objects","show",f"{pin}:examples/time-formatting-parsing/{name}"],upstream,
                 {**env,"GIT_NO_LAZY_FETCH":"1"}).stdout
    assert sha(original)==UTC["SHA"]
    assert hashlib.sha1(b"blob "+str(len(original)).encode()+b"\0"+original).hexdigest()==UTC["BLOB"]
    assert original.count(ORACLE_SAMPLE)==original.count(ORACLE_IMPORT)==1
    oracle=original.replace(ORACLE_IMPORT,ORACLE_IMPORT+b'\n"strconv"\n"os"').replace(ORACLE_SAMPLE,
        b'ns, sampleErr := strconv.ParseInt(os.Args[1], 10, 64); if sampleErr != nil {panic(sampleErr)}; t := time.Unix(0, ns)')
    out.mkdir()
    with tempfile.TemporaryDirectory(dir=out,prefix=".scratch-") as tmp:
        d=Path(tmp); tools=d/"tools"; tools.mkdir()
        for n in ("cc","gcc","as","ar","ld"):
            (tools/n).symlink_to(Path(shutil.which(n)).resolve())
        assert not shutil.which("go",path=str(tools))
        nat={"PATH":str(tools),"HOME":tmp,"TMPDIR":tmp,"LANG":"C"}
        profiles=(("debug",0),("release",3))
        refs, generated = {}, {}
        cases={"original":original,"fixed":FIXED,"only-utc":ONLY_UTC,"oracle":oracle}
        cases.update({k:b'package main\nimport("fmt";"time")\nfunc main(){'+b+b"}\n" for k,b in DENY.items()})
        receipt={"upstream_commit":pin,"source_sha256":sha(original),"compiler_sha256":sha(compiler.read_bytes()),
                 "live":{}, "fixed":{},"refused":{}}
        def compile_native(rs, exe, opt):
            run([rust/"rustc","--edition=2021","-Awarnings","-C",f"opt-level={opt}",
                 "--crate-name","go2rust_output",rs/"src/main.rs","-o",exe],d,nat)
        for case, code in cases.items():
            g=d/case; g.mkdir()
            src=name if case=="original" else "main.go"
            (g/src).write_bytes(code)
            (g/"go.mod").write_text(f"module example.invalid/ambient/layout/{case}\n\ngo 1.26.3\n")
            refs[case]=d/("go-"+case)
            run(["go","build","-p","1","-buildvcs=false","-o",refs[case],"."],g,env)
            if case=="oracle":
                continue
            rs=d/(case+"-rust")
            p=run([compiler,"translate","--source",g,"--package",".","--tests","omit",
                   "--postprocess","none","--out",rs],g,env,ok=False)
            if case in DENY:
                assert p.returncode==2 and not os.path.lexists(rs),(case,p)
                diag=json.loads(p.stderr)
                assert diag["code"]=="unsupported",(case,diag)
                receipt["refused"][case]=diag["detail"]
                continue
            assert p.returncode==0,(p.stderr,p)
            row,=json.loads((rs/"go2rust-manifest.json").read_text())["files"]
            assert (row["go"],row["sha256"])==(src,sha(code))
            assert (rs/"go2rust-ambient-epoch-profile.json").is_file()
            shutil.rmtree(g)
            generated[case]={}
            for mode,opt in profiles:
                exe=d/(case+"-"+mode); compile_native(rs,exe,opt)
                generated[case][mode]=exe
            if case=="fixed":
                runtime=rs/"src/go_utc_epoch.rs"
                raw=runtime.read_bytes()
                token=b"Self { local, unnamed_zero: !local, ..Self::from_parse_utc(sec, nsec) }"
                assert raw.count(token)==1
                runtime.write_bytes(raw.replace(token,b"Self::from_parse_utc(sec, nsec)"))
                try:
                    mut=d/"force-utc"
                    compile_native(rs,mut,0)
                    child={**nat,"TZ":"Europe/London"}
                    assert run([mut],d,child).stdout!=run([refs["fixed"]],d,child).stdout
                    receipt["mutant"]="collapsing numeric-zero Parse into explicit UTC changes the Go comparison"
                finally:
                    runtime.write_bytes(raw)
        zero=dt.datetime(1970,1,1,tzinfo=dt.timezone.utc)
        for tz in ZONES:
            label=tz or "(empty)"
            child={**nat,"TZ":tz}
            receipt["live"][label]={}
            for mode, exe in {"go":refs["original"],**generated["original"]}.items():
                low=time.time_ns()
                p=run([exe],d,child)
                high=time.time_ns()
                lines=p.stdout.splitlines()
                assert len(lines)==8 and not p.stderr,(tz,mode,p)
                stamp=dt.datetime.fromisoformat(lines[4].decode())
                instant=stamp-zero
                ns=(instant.days*86400+instant.seconds)*10**9+instant.microseconds*1000
                assert low<=ns+999 and ns<=high,(tz,mode,ns,low,high)
                ref=run([refs["oracle"], ns],d,child)
                assert p.stdout==ref.stdout and not ref.stderr,(tz,mode,p.stdout,ref.stdout)
                assert lines[6].endswith(b"-00:00")  # a literal in the Go source, not a zone conversion
                receipt["live"][label][mode]={"sample_microsecond_floor_ns":ns,
                    "low_ns":low,"high_ns":high,"parsed_numeric_zero":lines[1].decode()}
            expected=run([refs["fixed"]],d,child).stdout
            for mode,exe in generated["fixed"].items():
                p=run([exe],d,child)
                assert p.stdout==expected and not p.stderr,(tz,mode,p.stdout,expected)
            receipt["fixed"][label]=expected.decode().splitlines()
        london=receipt["fixed"]["Europe/London"]
        new_york=receipt["fixed"]["America/New_York"]
        assert london[0].endswith(" +0000 GMT") and london[1].endswith(" +0100 BST")
        assert london[2].endswith(" +0000 UTC") and london[3].endswith(" +0000 UTC")
        assert london[4].endswith(" +0000 +0000") and london[5].endswith(" +0000 +0000")
        assert london[6]==london[0] and new_york[0].endswith(" +0000 +0000")
        child={**nat,"TZ":"Unsupported/Zone"}
        expected=run([refs["only-utc"]],d,child).stdout
        for mode in ("debug","release"):
            p=run([generated["only-utc"][mode]],d,child)
            assert p.stdout==expected and not p.stderr
            denied=run([generated["original"][mode]],d,child,ok=False)
            assert denied.returncode==2 and not denied.stdout and b"unsupported ambient Epoch timezone:" in denied.stderr
        receipt["only_utc_survives_unsupported_local"]=expected.decode().splitlines()
        (out/"result.json").write_text(json.dumps(receipt,indent=2,sort_keys=True)+"\n")
    print(f"verified unchanged 8-row lesson in {len(ZONES)} zones (Go + both Rust); "
          f"{sum(map(len,receipt['fixed'].values()))} deterministic rows/profile; "
          "explicit UTC, GMT-to-BST Local, unnamed zero and signed zero distinct; six atomic refusals")

if __name__=="__main__":
    main()
