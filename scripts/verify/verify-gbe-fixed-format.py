#!/usr/bin/env python3
"""Check typed native fmt against unchanged pinned Go by Example String Formatting."""
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import tempfile

if not __debug__:
    raise SystemExit("verifier requires active assertions")
PIN = "0383d41ee84bd75e07cd5603944af1613477f421"
FILE = "string-formatting.go"
SHA = "08701c8c3f24d97dc32adcee28e99e994e85a9b386e3c379efafccbc55370b2a"
BLOB = "2e7e6ca882a3529fa54cec40ee79f72f79243a22"
SCOPE = r'''package main
import (f "fmt"; process "os")
type row struct { s string; n uint16; b bool; x int }
func main() {
    a := row{"\xff\x00é", 42, true, -4}
    b := a
    p := &a
    q := p
    var z *row
    f.Printf("p1: %p\n", p)
    f.Printf("p2: %p\n", q)
    f.Printf("distinct: %p\n", &b)
    f.Printf("nil: %p\n", z)
    f.Printf("plain: %v\n", b)
    f.Printf("fields: %+v\n", b)
    f.Printf("literal: %#v\n", b)
    f.Printf("type: %T\n", b)
    f.Printf("type-rune: %T\n", 'a')
    f.Printf("type-aliases: %T %T %T %T\n", byte(8), uint8(8), rune(65), int32(65))
    f.Printf("numbers: |%6d|%-6d|%b|%x|\n", 12, -34, -14, -456)
    f.Printf("extreme: %b %x\n", int64(-9223372036854775808), uint64(18446744073709551615))
    f.Printf("raw: |%6s|%-6s|%q|%x|\n", "é世", "\xe2\x82\x00", "\xff\x00", "\xff\x00")
    f.Printf("code points (%b): %c %c %c %c\n", 1, -1, 0x110000, 0x100000041, 0x1f600)
    f.Printf("float: |%6.2f|%-6.2f|%.0f|%.0f| %.3e %.6E %%\n", 1.125, 1.375, 2.5, 3.5, -0.0015, 1e199)
    zero := 0.0
    posInf := 1.0/zero
    negInf := -1.0/zero
    nan := zero/zero
    negZero := -zero
    f.Printf("special: |%6.2f|%-6.2f|%e|%E|\n", posInf, negInf, nan, negZero)
    processLine := "io\x00\xff"
    f.Fprintf(process.Stderr, "first: %s", processLine)
    f.Fprintf(process.Stderr, ":%6d\n", -9)
}
'''.encode("utf-8")
OS_SPELLINGS = {
    "stderr-escaped-import": SCOPE.replace(b'process "os"', br'process "\x6fs"', 1),
    "stderr-raw-import": SCOPE.replace(b'process "os"', b'process `os`', 1),
}
assert all(source != SCOPE for source in OS_SPELLINGS.values())
DENY = {
    "writer-alias": (b'package main\nimport("fmt";"os")\nfunc main(){w:=os.Stderr;fmt.Fprintf(w,"%6d",1)}\n',
                     "unsupported import os", b"", b"     1"),
    "writer-rebind": (b'package main\nimport("fmt";"os")\nfunc main(){os.Stderr=os.Stdout;fmt.Fprintf(os.Stderr,"%6d",1)}\n',
                      "unsupported import os", b"     1", b""),
    "writer-rebind-escaped": (br'''package main
import ("fmt"; redirect "\x6fs")
func main(){redirect.Stderr=redirect.Stdout;fmt.Fprintf(redirect.Stderr,"%6d",1)}
''', r"unsupported import \x6fs", b"     1", b""),
    "string-method": (b'package main\nimport "fmt"\ntype row struct{x int}\nfunc (row) String() string { return "same" }\nfunc main(){p:=row{1};fmt.Printf("%+v\n",p)}\n'.replace(b'%+v\n"', b'%+v\\n"'),
                      "requires an admitted typed operand for %v", b"same\n", b""),
    "grouped": (b'package main\nimport "fmt"\nfunc main(){s:="abc";fmt.Printf("%6d",(len)(s))}\n',
                "parenthesized builtin", b"     3", b""),
    "capacity": (br'''package main
import "fmt"
//go:noinline
func Spare(s string) byte {
    b := []byte(s)
    b[0] = 7
    return b[:4][3] + b[0]
}
func main() {
    fmt.Printf("%6d",1)
    v := Spare("a")
    fmt.Println(v)
}
''', "dynamic string-to-byte conversion may expose unmodeled slice capacity in a graph using typed native fixed-format stdout/stderr",
                 b"     17\n", b""),
    "named-type": (br'''package main
import "fmt"
type glyph int32
func main() { var g glyph; fmt.Printf("%T\n", g) }
''', "requires an admitted typed operand for %T", b"main.glyph\n", b""),
    "sibling": (br'''package main
import "fmt"
func f() int { fmt.Println("effect"); return 7 }
func main() { x:=3; fmt.Printf("%6d%6d",x,f()) }
''', "typed native fixed-format stdout/stderr mixes calls, mutable reads, or potential traps across evaluated operands", b"effect\n     3     7", b""),
}

def run(*args, cwd=None, env=None, check=True):
    p = subprocess.run(args, cwd=cwd, env=env, stdout=subprocess.PIPE, stderr=subprocess.PIPE, timeout=90)
    if check and p.returncode:
        raise AssertionError((args, p.returncode, p.stdout[-2500:], p.stderr[-2500:]))
    return p

def sha_bytes(bs):
    return hashlib.sha256(bs).hexdigest()

def sha(f):
    return sha_bytes(f.read_bytes())

def normalize(s, labels):
    pattern = re.compile(rb"^(pointer|p1|p2|distinct|nil): (0x[0-9a-f]+)$", re.M)
    rows = pattern.findall(s)
    assert [label for label, _ in rows] == labels, (rows, s)
    slots = {}
    def replace(m):
        label, address = m.groups()
        if label == b"nil":
            assert address == b"0x0"
            slot = b"<nil>"
        else:
            assert int(address, 16) > 0
            slot = slots.setdefault(address, ("slot%d" % (len(slots)+1)).encode())
        return label+b": "+slot
    out = pattern.sub(replace, s)
    if b"distinct" in labels:
        assert len(slots)==2 and out.startswith(b"p1: slot1\np2: slot1\ndistinct: slot2\nnil: <nil>\n")
    return out

def tree(root):
    return {str(p.relative_to(root)): sha(p) for p in root.rglob("*") if p.is_file()}

def main():
    assert len(sys.argv) in (4,5), "verify-gbe-fixed-format.py OLD NEW PINNED_UPSTREAM [EVIDENCE]"
    before, exe, upstream = (Path(p).resolve(strict=True) for p in sys.argv[1:4])
    evidence = Path(sys.argv[4]).absolute() if len(sys.argv)==5 else None
    assert evidence is None or not (evidence.exists() or evidence.is_symlink())
    original = upstream/"examples"/"string-formatting"/FILE
    assert sha(original) == SHA and run("git","hash-object","--no-filters",str(original)).stdout.strip().decode()==BLOB
    env = dict(os.environ)
    for k in ("GOROOT","GOCACHEPROG","GODEBUG","GOCOMPILEDEBUG","GOTMPDIR","GOTOOLDIR"):
        env.pop(k,None)
    env.update(GOENV="off",GOWORK="off",GOOS="linux",GOARCH="amd64",GOAMD64="v1",CGO_ENABLED="0",
               GOFLAGS="",GOEXPERIMENT="",GOTOOLCHAIN="local",GOSUMDB="off",GOPROXY="off",
               GOMAXPROCS="1",GOTELEMETRY="off",RUSTUP_AUTO_INSTALL="0")
    if selected:=env.get("RG_ADVANCED_FORMAT_GOCACHEPROG"):
        env["GOCACHEPROG"]=selected
    assert run("go","version",env=env).stdout.split()[2:4]==[b"go1.26.3",b"linux/amd64"]
    for compiler in (before,exe):
        assert run("go","version","-m",str(compiler),env=env).stdout.splitlines()[0].split()[-1]==b"go1.26.3"
    rust=Path(run("rustc","--print","sysroot",env=env).stdout.decode().strip())/"bin"
    assert run(str(rust/"rustc"),"--version",env=env).stdout.split()[1]==b"1.93.1"
    with tempfile.TemporaryDirectory(prefix="rg-gbe-fixed-format-") as td:
        t=Path(td); tools=t/"tools";tools.mkdir();home=t/"home";home.mkdir()
        for a in ("cargo","rustc","rustdoc"):
            (tools/a).symlink_to((rust/a).resolve(strict=True))
        for a in ("cc","gcc","as","ar","ld"):
            (tools/a).symlink_to(Path(shutil.which(a,path=env["PATH"])).resolve(strict=True))
        renv={"PATH":str(tools),"HOME":str(home),"CARGO_HOME":str(home/"cargo"),"CARGO_INCREMENTAL":"0",
              "CARGO_BUILD_JOBS":"1","CARGO_PROFILE_DEV_DEBUG":"0","RUSTFLAGS":"-Awarnings"}
        assert shutil.which("go",path=renv["PATH"]) is None
        ledger={"source":PIN,"old":sha(before),"new":sha(exe),"cases":{}}
        for slug,data in [("original",original.read_bytes()),("scope",SCOPE),*OS_SPELLINGS.items()]+[(k,v[0]) for k,v in DENY.items()]:
            w=t/slug;w.mkdir();src=w/"go";src.mkdir();fname=FILE if slug=="original" else "source.go"
            leaf=src/fname;leaf.write_bytes(data)
            (src/"go.mod").write_text(f"module example.invalid/fixedformat/{slug}\n\ngo 1.26.3\n")
            run("go","build","-p","1","-buildvcs=false","-o",str(w/"oracle"),".",cwd=src,env=env)
            oracle=run(str(w/"oracle"),cwd=w,env={})
            out=w/"rust"
            def emit(dst,check=True,compiler=exe):
                return run(str(compiler),"translate","--source",str(src),"--package",".","--tests","omit",
                           "--postprocess","none","--out",str(dst),env=env,check=check)
            if slug in DENY:
                _,msg,want_stdout,want_stderr=DENY[slug]
                assert want_stdout is None or oracle.stdout==want_stdout,(slug,oracle.stdout)
                assert oracle.stderr==want_stderr,(slug,oracle.stderr)
                p=emit(out,False)
                assert p.returncode==2 and not (out.exists() or out.is_symlink()),p
                diag=json.loads(p.stderr or p.stdout)
                assert diag["code"]=="unsupported" and diag["path"]==fname and msg in diag["detail"],diag
                if slug in {"capacity","sibling"}:
                    assert diag["line"]=={"capacity":5,"sibling":4}[slug],diag
                ledger["cases"][slug]=diag
                continue
            if slug=="original":
                old_output=w/"old"
                p=emit(old_output,False,before)
                assert p.returncode==2 and not (old_output.exists() or old_output.is_symlink()),p
                diag=json.loads(p.stderr or p.stdout)
                assert diag["code"]=="unsupported" and diag["path"]==fname and diag["line"]==9 and "unsupported import os" in diag["detail"],diag
                ledger["baseline"]=diag
                labels=[b"pointer"]
                assert oracle.stderr==b"io: an error\n" and oracle.stdout.count(b"\n")==22
                assert b"struct3: main.point{x:1, y:2}\n" in oracle.stdout
                assert b"float2: 1.234000e+08\nfloat3: 1.234000E+08\n" in oracle.stdout
            else:
                labels=[b"p1",b"p2",b"distinct",b"nil"]
                assert oracle.stderr==b"first: io\x00\xff:    -9\n"
                assert b"type-rune: int32\ntype-aliases: uint8 uint8 int32 int32\n" in oracle.stdout
                assert b'raw: |    '+bytes.fromhex("c3a9e4b896")+b'|\xe2\x82\x00   |"\\xff\\x00"|ff00|\n' in oracle.stdout
            normalized=normalize(oracle.stdout,labels)
            raw_stdout_sha256={"go.0":sha_bytes(oracle.stdout)}
            for observed in range(1,8):
                sample=run(str(w/"oracle"),cwd=w,env={})
                assert normalize(sample.stdout,labels)==normalized and sample.stderr==oracle.stderr, (slug, observed)
                raw_stdout_sha256[f"go.{observed}"]=sha_bytes(sample.stdout)
            emit(out); repeat=w/"repeat";emit(repeat); assert tree(out)==tree(repeat)
            profile=json.loads((out/"go2rust-float-profile.json").read_text())
            assert not profile.get("test_only") and "outside the explicitly listed adapters" in profile["exclusions"], profile
            advanced={x.split()[3] for x in profile["adapters"] if x.startswith("fmt native binary64 ")}
            assert advanced=={"%f","%e","%E"}, profile
            manifest=json.loads((out/"go2rust-manifest.json").read_text())["files"]
            assert len(manifest)==1 and manifest[0]["go"]==fname and manifest[0]["sha256"]==sha(leaf)
            rendered=b"\n".join(p.read_bytes() for p in out.rglob("*.rs"))
            for token in (b"append_fixed_format_address",b"slot.as_ptr()",b"std::io::stderr().lock()"):
                assert token in rendered,token
            assert not any(out.rglob("*.go"))
            shutil.rmtree(src);(w/"oracle").unlink()
            for flags, mode in (((),"debug"),(("--release",),"release")):
                run("cargo","build","--offline","--locked","--quiet",*flags,cwd=out,env=renv)
                p=run(str(out/"target"/mode/"go2rust-output"),cwd=w,env={})
                assert normalize(p.stdout,labels)==normalized and p.stderr==oracle.stderr,(slug,mode)
                raw_stdout_sha256[mode]=sha_bytes(p.stdout)
                shutil.rmtree(out/"target")
            ledger["cases"][slug]={"normalized_stdout_sha256":sha_bytes(normalized),"stderr_sha256":sha_bytes(oracle.stderr),
                                    "raw_stdout_sha256":raw_stdout_sha256, "native":tree(out)}
            if evidence:
                dest=evidence/slug;dest.mkdir(parents=True)
                shutil.copytree(out,dest/"rust")
                (dest/"stdout.normalized").write_bytes(normalized)
                (dest/"stderr").write_bytes(oracle.stderr)
        # Emission-only scope checks: touching one new verb does not
        # claim either of the other binary64 formatter flavors.
        for verb in "feE":
            src=t/("profile-"+verb);src.mkdir()
            (src/"go.mod").write_text("module example.invalid/fixedformat/profile\n\ngo 1.26.3\n")
            (src/"source.go").write_text(f'package main\nimport "fmt"\nfunc main(){{fmt.Printf("%.1{verb}",1.25)}}\n')
            out=t/("profile-"+verb+"-rust")
            run(str(exe),"translate","--source",str(src),"--package",".","--tests","omit",
                "--postprocess","none","--out",str(out),env=env)
            profile=json.loads((out/"go2rust-float-profile.json").read_text())
            advanced={x.split()[3] for x in profile["adapters"] if x.startswith("fmt native binary64 ")}
            assert advanced=={"%"+verb},profile
            ledger["cases"]["float-metadata-"+verb]=profile
        if evidence:
            (evidence/"receipt.json").write_text(json.dumps(ledger,indent=2,sort_keys=True)+"\n")
    print("PASS pinned unchanged String Formatting and scoped dynamic controls, native debug/release, live addresses normalized, two Go import spellings, eight atomic refusals.")

if __name__=="__main__":
    main()
