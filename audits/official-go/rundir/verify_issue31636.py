#!/usr/bin/env python3
"""Check the original fixedbugs/issue31636 graph and independent dependency-order controls."""
import argparse
from hashlib import sha256
import json
import re
import os
from pathlib import Path
import shutil
import subprocess
import tempfile


def run(cmd, **kwargs):
    return subprocess.run(cmd, timeout=180, check=True, **kwargs)


def go_rust_parity(cli, dest, w):
    go = Path(shutil.which("go")).resolve()
    ge = dict(os.environ, GOFLAGS="", GOENV="off", GOWORK="off", GOTOOLCHAIN="local",
              GOARCH="amd64", GOOS="linux", GOAMD64="v1", GOEXPERIMENT="", GOMAXPROCS="1", CGO_ENABLED="0", GOPROXY="off")
    check = dict(env=ge, cwd=w, capture_output=True)
    assert run([go, "version"], **check).stdout.strip() == b"go version go1.26.3 linux/amd64"
    root = Path(run([go, "env", "GOROOT"], **check).stdout.decode().strip())
    original = root/"test/fixedbugs"
    base = original/"issue31636.dir"
    h = run([go, "test", "-count=1", "-v", "-run", "^Test$/^fixedbugs$/^issue31636\\.go$", "cmd/internal/testdir"], **check)
    assert b"--- PASS: Test/fixedbugs/issue31636.go " in h.stdout
    (dest/"original-testdir.log").write_bytes(h.stdout)
    std = run([go, "list", "-export", "-f", "{{if .Export}}packagefile {{.ImportPath}}={{.Export}}{{end}}", "std"], **check).stdout
    cfg = w/"importcfg"
    cfg.write_bytes(std+b"".join(f"\npackagefile test/{n}={w}/{n}.a".encode() for n in "abc"))
    for n in ("a", "b", "c", "main"):
        run([go, "tool", "compile", "-D", "test", "-p", "main" if n=="main" else "test/"+n,
             "-importcfg", cfg, "-o", w/(n+".a"), base/(n+".go")], **check)
    run([go, "tool", "link", "-buildid=test", "-importcfg", cfg, "-o", w/"native", w/"main.a"], **check)
    observed = run([w/"native"], **check)
    expect = (original/"issue31636.out").read_bytes()
    assert observed.stdout == b"" and observed.stderr == expect == b"a\nb\nc\n"
    tools, home = w/"tools", w/"home"
    tools.mkdir(); home.mkdir()
    rb = Path(run(["rustc", "--print", "sysroot"], capture_output=True, text=True).stdout.strip())/"bin"
    assert run([rb/"rustc", "-V"], capture_output=True).stdout.startswith(b"rustc 1.93.1 ")
    for n in ("rustc", "cargo", "rustdoc"): (tools/n).symlink_to(rb/n)
    for n in ("cc", "gcc", "ld", "ar", "as"): (tools/n).symlink_to(shutil.which(n))
    rust_env = dict(PATH=str(tools), HOME=str(home), CARGO_HOME=str(home/"cargo"), CARGO_NET_OFFLINE="true", CARGO_BUILD_JOBS="1", RUSTFLAGS="-Awarnings")
    assert not shutil.which("go", path=rust_env["PATH"])
    receipt = []
    def verify(k, tree, expected):
        for profile in ("debug", "release"):
            run(["cargo", "build", "--locked", "--offline", "--quiet", "--target-dir", w/("target-"+k)] +
                (["--release"] if profile=="release" else []), cwd=tree, env=rust_env)
            exe = w/("target-"+k)/profile/"go2rust-output"
            r = run([exe], cwd=w, env={"PATH":str(w/"empty-path")}, capture_output=True)
            assert (r.stdout,r.stderr)==(b"",expected),(k,profile,r.stdout,r.stderr)
            receipt.append([k,profile,r.returncode,r.stdout.hex(),r.stderr.hex()])

    tree = dest/"original"
    run([cli,"translate","--source",original,"--official-rundir","issue31636","--postprocess","none","--out",tree],**check)
    rows = json.loads((tree/"go2rust-manifest.json").read_bytes())["files"]
    ids = {x+".go":"test/"+x for x in "abc"} | {"main.go":"main"}
    graph_evidence = {}
    for name, identity in ids.items():
        raw = (base/name).read_bytes()
        blank_deps = re.findall(rb'^\s*_ "\./([abc])"', raw, re.MULTILINE)
        graph_evidence[identity] = {"go": name, "sha256": sha256(raw).hexdigest(),
                                    "direct_imports": ["test/"+d.decode() for d in blank_deps]}
    assert graph_evidence["main"]["direct_imports"] == ["test/c", "test/b", "test/a"]
    assert all(not graph_evidence["test/"+x]["direct_imports"] for x in "abc")
    (dest/"original-graph.json").write_text(json.dumps(graph_evidence,indent=2)+"\n")
    assert len(rows)==len(ids)
    for row in rows:
        leaf = Path(row["go"]).name
        assert ids.pop(leaf)==row["package"] and (tree/row["rust"]).is_file()
        assert sha256((base/leaf).read_bytes()).hexdigest()==row["sha256"]
    verify("original",tree,expect)
    hostile_tree = dest/"original-ambient-profile"
    hostile_environment = ge | {"GOAMD64":"v3", "GOFLAGS":"-trimpath"}
    run([cli,"translate","--source",original,"--official-rundir","issue31636","--postprocess","none","--out",hostile_tree],
        **(check | {"env":hostile_environment}))
    def snapshot(folder):
        return {f.relative_to(folder):f.read_bytes() for f in folder.rglob("*") if f.is_file()}
    assert snapshot(tree) == snapshot(hostile_tree), "pinned original changed under ambient build flags"
    verify("original-ambient-profile",hostile_tree,expect)
    expected_controls = {
        "permute": b"a\nb\nc\n",
        "renamed-payloads": b"z\nx\ny\n",
        "diamond": b"c\nd\na\nb\n",
        "parenthesized": b"a\nready\nagain\nc\n",
        "inert-leaf": b"a\nb\n",
        "carrier-task": b"d\nb\na\n",
        "escaped-symbol-order": b"a.b\na\n",
    }
    for k in (*expected_controls, "effect", "second-init", "extra-source", "shadowed", "parenthesized-shadowed"):
        src = w/k; src.mkdir(); (src/"go.mod").write_text("module example.invalid/order\ngo 1.26.3\n")
        graph = {"main": ("a","b","c") if k=="permute" else ("c","b","a"),"a":(),"b":(),"c":()}
        if k=="diamond": graph.update(a=("d",), b=("d",), d=())
        silent = set()
        if k=="inert-leaf":
            graph = {"main": ("b","a"), "a": ("z",), "b": (), "z": ()}
            silent.add("z")
        if k=="carrier-task":
            # Skipping the bodyless z and flattening a -> d yields d,a,b
            # instead of stock d,b,a; z must schedule after b once d is ready.
            graph = {"main": ("a","b"), "a": ("z",), "b": ("d",), "z": ("d",), "d": ()}
            silent.add("z")
        if k=="escaped-symbol-order":
            # The last path-component dot is escaped in Go linker symbols.
            graph = {"main": ("a","a.b"), "a": (), "a.b": ()}
        payload = {n:n for n in graph}
        if k=="renamed-payloads": payload.update(a="z",b="x",c="y")
        for n,deps in graph.items():
            folder = src if n=="main" else src/n
            folder.mkdir(exist_ok=True)
            head = "package "+n.replace(".","_")+"\n"+"".join(f'import _ "example.invalid/order/{q}"\n' for q in deps)
            code = "func main(){}" if n=="main" else f'func init(){{println("{payload[n]}")}}'
            if n in silent: code=""
            if n=="b" and k=="effect": code='var count int; func init(){count++; println("b")}'
            if n=="b" and k=="second-init": code+='\nfunc init(){println("extra")}'
            if n=="b" and k=="extra-source": (folder/"second.go").write_text('package b;func init(){println("extra")}')
            if n=="b" and k in ("parenthesized","parenthesized-shadowed"):
                code='func init(){ ((println))(("ready")); (println)("again") }'
            if n=="b" and k in ("shadowed","parenthesized-shadowed"): code+='\nfunc println(s string){}'
            (folder/"main.go").write_text(head+code)
        native = src/"native"; run([go,"build","-o",native,"."],cwd=src,env=ge)
        native_out = run([native],**check); tree = w/("generated-"+k)
        cmd = [cli,"translate","--source",src,"--package",".","--tests","omit","--closed-package-init","--postprocess","none","--out",tree]
        r = subprocess.run(cmd,timeout=180,**check)
        if k not in expected_controls:
            assert r.returncode==2 and not tree.exists() and b"closed-package-init" in r.stderr,(k,r.stderr)
            continue
        wanted = expected_controls[k]
        assert native_out.stdout==b"" and native_out.stderr==wanted and r.returncode==0,(k,native_out.stderr,r.stderr)
        verify(k,tree,wanted)
    profile_output = w/"unsupported-profile"
    profile = subprocess.run([cli,"translate","--source",w/"inert-leaf","--package",".","--tests","omit",
                              "--closed-package-init","--postprocess","none","--out",profile_output],
                             timeout=180, **(check | {"env":ge | {"GOFLAGS":"-trimpath"}}))
    assert profile.returncode == 2 and not profile_output.exists(), profile.stderr
    profile_diag = json.loads(profile.stderr)
    assert profile_diag["code"] == "closed-package-init" and "literal init tasks require stock Go" in profile_diag["detail"], profile_diag
    # This canonical path collision is not a valid runnable stock Go command.
    # The scheduler's unit test checks the same collision directly so this
    # native import failure is not confused with the translator guard.
    collision = w/"main-collision"
    (collision/"cmd").mkdir(parents=True)
    (collision/"go.mod").write_text("module main\ngo 1.26.3\n")
    (collision/"root.go").write_text('package rootpkg\nfunc init(){println("library")}\n')
    (collision/"cmd/main.go").write_text('package main\nimport _ "main"\nfunc main(){}\n')
    native_collision = subprocess.run([go,"build","-o",collision/"executable","./cmd"],timeout=180,
                                      **(check | {"cwd":collision}))
    assert native_collision.returncode == 1 and b'cannot import "main"' in native_collision.stderr, native_collision.stderr
    (dest/"guards.json").write_text(json.dumps({
        "profile":profile_diag, "go_main_collision":{"status":native_collision.returncode,
                                                     "stderr":native_collision.stderr.decode()}},indent=2)+"\n")
    (dest/"parity.json").write_text(json.dumps(receipt,indent=2)+"\n")


if __name__=="__main__":
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("cli",type=Path);p.add_argument("new_report",type=Path)
    args=p.parse_args();args.new_report.mkdir()
    with tempfile.TemporaryDirectory(prefix="official-init-") as w:
        go_rust_parity(args.cli.resolve(),args.new_report.resolve(),Path(w))
