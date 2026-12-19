#!/usr/bin/env python3
"""Exact raw checks for only the closed scalar classifier within Switch."""
import hashlib
import json
import os
from pathlib import Path
import runpy
import shutil
import sys
import tempfile

if not __debug__:
    raise SystemExit("verifier assertions must be enabled")
COMMON=runpy.run_path(str(Path(__file__).with_name("verify-gbe-utc-epoch.py")))
run,PIN=(COMMON[x] for x in ("run","PIN"))
UPSTREAM_SHA="b2699eb16c0b0bc8a5b7388077e374252c932e8fcf4708352d1a257058815d41"
UPSTREAM_BLOB="42f8eed284f7cb35d70e617428b855914eb4828a"
ORIGINAL_EXPECT=b"I'm a bool\nI'm an int\nDon't know type string\n"
CONTROL=br'''package main
import out "fmt"

func main() {
    describe := func(input interface{}) {
        switch sample := input.(type) {
        default:
            out.Printf("default\xff: <%T>\n", sample)
        case nil:
            out.Printf("nil is %T\n", sample)
        case byte, rune:
            out.Printf("multi: %T\n", sample)
        case bool:
            out.Println("boolean\x00")
        case string:
            out.Printf("single: %T\n", sample)
        case uint32:
            out.Printf("%T", sample)
            out.Println("")
        case uint64:
            out.Printf("%T!\n", sample)
        case int16:
            out.Printf("tag=%T", sample)
            out.Println("")
        }
    }
    describe(byte(21)); describe(rune('a')); describe('\U0001f600')
    describe(nil); describe(false)
    describe("path"); describe(uint16(7)); describe(float32(1.5)); describe(2.5)
    describe(uint32(0)); describe(uint64(0)); describe(int16(0))
    number := int64(-9)
    describe(number)
    test := func(other any) {
        switch other.(type) {
        case int:
            out.Printf("binding-free %T\n", other)
        }
    }
    test(6); test("ignored")
}
'''
CONTROL_EXPECT=(
    b"multi: uint8\nmulti: int32\nmulti: int32\nnil is <nil>\nboolean\x00\nsingle: string\n"
    b"default\xff: <uint16>\ndefault\xff: <float32>\ndefault\xff: <float64>\n"
    b"uint32\nuint64!\ntag=int16\ndefault\xff: <int64>\nbinding-free int\n"
)


def once(code,before,after):
    assert code.count(before)==1,before
    return code.replace(before,after)


def original_classifier(source):
    anchor=b"\twhatAmI := func(i any) {"
    assert source.count(anchor)==1 and source.endswith(b"}\n")
    return b'package main\n\nimport "fmt"\n\nfunc main() {\n'+source[source.index(anchor):]


def refusals(base):
    old=b'whatAmI("hey")'
    return {
        "escaped-alias":once(base,old,b'alias := whatAmI; alias("hey")'),
        "eager-call":once(base,old,b'whatAmI(sideEffect())')+
            b'\nfunc sideEffect() int { fmt.Println("effect"); return 5 }\n',
        "nonbuiltin-nominal":once(base,old,b'whatAmI(MyInt(1))')+b'\ntype MyInt int\n',
        "complex-outside-profile":once(base,old,b'whatAmI(1+2i)'),
        "any-boxing":once(base,old,b'whatAmI(any("hey"))'),
        "wrong-formatter-value":once(base,br'type %T\n", t)',br'type %T\n", i); fmt.Printf("%T", t)'),
        "escaped-binding":once(base,b'fmt.Printf("Don\'t know type %T\\n", t)',b'fmt.Println(t)'),
        "noop-deferred-invocation":once(base,old,b'defer whatAmI("hey")'),
    }


def main():
    if len(sys.argv)!=4:
        raise SystemExit("verify-gbe-scalar-type-switch.py COMPILER PINNED_GOBYEXAMPLE NEW_EVIDENCE")
    compiler,root=(Path(x).resolve(strict=True) for x in sys.argv[1:3])
    out=Path(sys.argv[3]).absolute()
    assert not os.path.lexists(out)
    upstream=(root/"examples/switch/switch.go").read_bytes()
    assert hashlib.sha256(upstream).hexdigest()==UPSTREAM_SHA
    assert hashlib.sha1(b"blob "+str(len(upstream)).encode()+b"\0"+upstream).hexdigest()==UPSTREAM_BLOB
    old=original_classifier(upstream)
    env={k:os.environ[k] for k in ("PATH","HOME","GOCACHE","GOMODCACHE","GOCACHEPROG","LD_LIBRARY_PATH") if k in os.environ}
    env.update(GOENV="off",GOWORK="off",GOFLAGS="",GOEXPERIMENT="",GOTOOLCHAIN="local",GOPROXY="off",GOSUMDB="off",
               GOOS="linux",GOARCH="amd64",GOAMD64="v1",CGO_ENABLED="0",GOMAXPROCS="1",GOTELEMETRY="off")
    if (root/".git").exists():
        assert run(("git","rev-parse","HEAD"),env,root).stdout.strip().decode()==PIN
    assert run(("go","version"),env,root).stdout.strip()==b"go version go1.26.3 linux/amd64"
    assert run(("go","version","-m",compiler),env,root).stdout.splitlines()[0].split()[-1]==b"go1.26.3"
    rust=Path(os.fsdecode(run(("rustc","--print","sysroot"),env,root).stdout.strip()))/"bin"
    assert run((rust/"rustc","--version"),env,root).stdout.split()[1]==b"1.93.1"
    out.mkdir()
    receipt=dict(upstream=PIN,source=UPSTREAM_SHA,blob=UPSTREAM_BLOB,
                 compiler_sha256=hashlib.sha256(compiler.read_bytes()).hexdigest(),results={},refusals={})
    with tempfile.TemporaryDirectory(prefix="closed-scalar-type-switch-") as temp:
        temp=Path(temp); tools=temp/"tools"; tools.mkdir()
        for n in ("cargo","rustc","rustdoc"):
            (tools/n).symlink_to((rust/n).resolve(strict=True))
        for n in ("gcc","cc","as","ar","ld"):
            (tools/n).symlink_to(Path(shutil.which(n)).resolve(strict=True))
        assert not shutil.which("go",path=str(tools))
        nat=dict(PATH=str(tools),HOME=str(temp),CARGO_HOME=str(temp/"cargo"),
                 CARGO_NET_OFFLINE="true",CARGO_BUILD_JOBS="1",CARGO_INCREMENTAL="0",
                 CARGO_PROFILE_DEV_DEBUG="0",RUSTFLAGS="-Awarnings")
        def stage(label,code):
            d=temp/label; src=d/"go"; src.mkdir(parents=True)
            gen=d/"rust"; ref=d/"reference"
            (src/"go.mod").write_text("module example.invalid/scalartypeswitch\n\ngo 1.26.3\n")
            (src/"switch.go").write_bytes(code)
            run(("go","build","-p","1","-buildvcs=false","-o",ref,"."),env,src)
            cmd=(compiler,"translate","--source",src,"--package",".","--tests","omit","--postprocess","none","--out",gen)
            return d,src,gen,ref,cmd
        for label,code,expected in (("upstream-classifier-only",old,ORIGINAL_EXPECT),
                                    ("heldout-multiple-tags",CONTROL,CONTROL_EXPECT)):
            d,src,gen,ref,cmd=stage(label,code)
            run(cmd,env,d)
            f,=json.loads((gen/"go2rust-manifest.json").read_bytes())["files"]
            assert f["sha256"]==hashlib.sha256(code).hexdigest()
            generated=(gen/f["rust"]).read_bytes()
            assert b"match _g_scalar_kind {" in generated
            assert b"_g_scalar_type" in generated
            format_packs=[line for line in generated.splitlines() if b"_g_parts:" in line]
            assert format_packs and all(b"let _g_parts: [&[u8]; 3]" in line and
                                        b" as &[u8]" not in line for line in format_packs)
            assert any(b"_g_scalar_type, &[10,]]" in line for line in format_packs)
            if label=="heldout-multiple-tags":
                assert b" | " in generated
                assert any(b"[&[], _g_scalar_type, &[]]" in line for line in format_packs)
                assert any(b"[&[], _g_scalar_type, &[33,10,]]" in line for line in format_packs)
                assert any(b"[&[116,97,103,61,], _g_scalar_type, &[]]" in line for line in format_packs)
            dst=out/label; dst.mkdir(); (dst/"source.go.in").write_bytes(code)
            obs=run((ref,),{},d)
            assert (obs.stdout,obs.stderr,obs.returncode)==(expected,b"",0),obs
            (dst/"go.stdout").write_bytes(obs.stdout)
            shutil.rmtree(src); ref.unlink()
            for mode in ("debug","release"):
                extra=("--release",) if mode=="release" else ()
                run(("cargo","build","--offline","--locked","--quiet",*extra),nat,gen)
                p=run((gen/"target"/mode/"go2rust-output",),{"PATH":str(tools)},d)
                assert (p.stdout,p.stderr,p.returncode)==(obs.stdout,obs.stderr,obs.returncode),p
                (dst/(mode+".stdout")).write_bytes(p.stdout)
                shutil.rmtree(gen/"target")
            shutil.copytree(gen,dst/"rust")
            receipt["results"][label]={"status":0,"stdout_sha256":hashlib.sha256(obs.stdout).hexdigest()}
        for label,code in refusals(old).items():
            d,_,gen,_,cmd=stage(label,code)
            p=run(cmd,env,d,False)
            assert p.returncode==2 and not os.path.lexists(gen),p
            diag=json.loads(p.stderr)
            assert diag["code"]=="unsupported" and diag["path"]=="switch.go",diag
            receipt["refusals"][label]=diag
            shutil.rmtree(d)
    (out/"receipt.json").write_text(json.dumps(receipt,indent=2,sort_keys=True)+"\n")
    print("PASS: scalar TypeSwitch seam from Go by Example, canonical Go %T and eight atomic refusals; not full Switch")


if __name__=="__main__":
    main()
