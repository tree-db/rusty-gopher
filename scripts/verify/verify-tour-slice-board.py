#!/usr/bin/env python3
"""Verify an unchanged Go Tour program using a trusted prebuilt compiler; no Go/compiler rebuild."""
import argparse, hashlib, json, os, pathlib, re, shutil, subprocess, tempfile
P=pathlib.Path
def require(ok, why):
    if not ok: raise RuntimeError(why)
def digest(x): return hashlib.sha256(x).hexdigest()
def run(name, args, env, cwd, logs):
    p=subprocess.run(list(map(str,args)),cwd=cwd,env=env,capture_output=True,timeout=90)
    (logs/(name+".stdout")).write_bytes(p.stdout); (logs/(name+".stderr")).write_bytes(p.stderr)
    if p.returncode: raise RuntimeError(f"{name}: exit {p.returncode}: {p.stderr.decode(errors='replace')[-1200:]}")
    return p
ap=argparse.ArgumentParser(description=__doc__)
for k in ("tour-file","compiler","compiler-revision","compiler-sha256","go","rust-bin","go-cache"): ap.add_argument("--"+k,required=True)
ap.add_argument("--ci-checkout-tree")
a=ap.parse_args(); w=P(tempfile.mkdtemp(prefix="rg-tour-board-proof-")); print("evidence",w,flush=True)
src=w/"input"; src.mkdir(); crate=w/"crate"; logs=w/"logs"; logs.mkdir(); user=w/"home"; user.mkdir(); tmp=w/"tmp"; tmp.mkdir()
s=P(a.tour_file).read_bytes(); sh="545cde9f9bc3ec940adbdcac0a801f5e834b6ee3cd5bf1b780f6f81d556562b3"
require(len(s)==428 and digest(s)==sh,"source differs from golang/website@97c56edbf39ac4976aad3862fbd48c2aaa989a9a")
f=src/"slices-of-slice.go"; f.write_bytes(s); (src/"go.mod").write_text("module example.com/tourboard\n\ngo 1.26\n")
c=P(a.compiler).resolve(); go=P(a.go).resolve(); r=P(a.rust_bin).resolve(); want=b"X _ X\nO _ X\n_ _ O\n"
require(re.fullmatch("[0-9a-f]{40}",a.compiler_revision) and re.fullmatch("[0-9a-f]{64}",a.compiler_sha256),"expected independent full compiler identities")
require(digest(c.read_bytes())==a.compiler_sha256,"wrong compiler artifact")
env=dict(PATH=f"{go.parent}:/usr/bin:/bin",HOME=str(user),TMPDIR=str(tmp),LC_ALL="C",
         GOENV="off",GOTOOLCHAIN="local",GOWORK="off",GOPROXY="off",GOSUMDB="off",GOFLAGS="",GOEXPERIMENT="",GOCOMPILEDEBUG="",
         GOOS="linux",GOARCH="amd64",GOAMD64="v1",CGO_ENABLED="0",GOMAXPROCS="2",GOCACHE=str(P(a.go_cache).resolve()))
g=run("go-version",[go,"version"],env,w,logs); require(g.stdout==b"go version go1.26.3 linux/amd64\n","unexpected oracle")
v=run("compiler-version",[go,"version","-m",c],env,w,logs)
settings=dict(t.split("=",1) for line in v.stdout.decode().splitlines() if (t:=line.strip().removeprefix("build\t"))!=line.strip() and "=" in t)
require(v.stdout.splitlines()[0].endswith(b": go1.26.3") and all(settings.get(k)==v for k,v in dict(GOOS="linux",GOARCH="amd64",GOAMD64="v1",CGO_ENABLED="0").items()),"incorrect compiler metadata")
if a.ci_checkout_tree:
    require(re.fullmatch("[0-9a-f]{40}",a.ci_checkout_tree) and not any(k.startswith("vcs") for k in settings),"expected the CI -buildvcs=false artifact")
    git = shutil.which("git")
    require(git is not None,"git is required for the CI provenance mode")
    revtree = run("ci-checkout",[git,"show","-s","--format=%H%n%T","HEAD"],env,P.cwd(),logs).stdout.decode().splitlines()
    require(revtree==[a.compiler_revision,a.ci_checkout_tree],"incorrect exact CI checkout commit or tree")
else:
    require(settings.get("vcs")=="git" and settings.get("vcs.revision")==a.compiler_revision and settings.get("vcs.modified")=="false","incorrect compiler VCS metadata")
run("go-build",[go,"build","-p=1","-o",w/"original",f.name],env,src,logs)
native=run("go-run",[w/"original"],env,src,logs); require((native.stdout,native.stderr)==(want,b""),"unexpected native output")
run("translate",[c,"translate","--source",src,"--entry-file",f.name,"--tests","omit","--postprocess","none","--out",crate],env,src,logs)
m=json.loads((crate/"go2rust-manifest.json").read_bytes()); files=m["files"]
require(len(files)==1 and all(files[0].get(k)==v for k,v in {"go":f.name,"package":"command-line-arguments","role":"production","sha256":sh}.items()),"original not the unique mapped production source")
rs=(crate/files[0]["rust"]).resolve(); require(rs.is_relative_to(crate.resolve()) and rs.is_file(),"missing mapped Rust body")
require(not (crate/"go2rust-append-profile.json").exists() and not any(crate.rglob("*.go")),"unexpected named append profile or Go source")
f.unlink(); (src/"go.mod").unlink(); src.rmdir()  # Only this run's private copies.
path=w/"rust-only"; path.mkdir()
for n in ("cargo","rustc","rustdoc"): (path/n).symlink_to(r/n)
for n in ("cc","gcc","as","ld","ar"): (path/n).symlink_to(P("/usr/bin")/n)
renv=dict(PATH=str(path),HOME=str(user),TMPDIR=str(tmp),LC_ALL="C",CARGO_HOME=str(w/"cargo-home"),CARGO_TARGET_DIR=str(w/"target"),CARGO_NET_OFFLINE="true",CARGO_BUILD_JOBS="1",CARGO_INCREMENTAL="0")
require(shutil.which("go",path=str(path)) is None and not src.exists(),"build not isolated")
for n in ("cargo","rustc"): require(run(n+"-version",[path/n,"--version"],renv,w,logs).stdout.split()[:2]==[n.encode(),b"1.93.1"],"unexpected "+n)
common=["--manifest-path",crate/"Cargo.toml","--offline","--locked"]
meta=run("cargo-meta",[path/"cargo","metadata",*common,"--format-version=1","--no-deps"],renv,w,logs)
bins=[t["name"] for p in json.loads(meta.stdout)["packages"] for t in p["targets"] if "bin" in t["kind"]];require(len(bins)==1,"expected one output bin")
for mode in ("debug","release"):
    run(mode+"-build",[path/"cargo","build",*common,*(["--release"] if mode=="release" else [])],renv,w,logs)
    q=run(mode+"-run",[w/"target"/mode/bins[0]],renv,w,logs); require((q.stdout,q.stderr)==(native.stdout,native.stderr),"Rust output differs: "+mode)
require(digest(c.read_bytes())==a.compiler_sha256,"compiler changed during test")
rec=dict(tour="golang/website@97c56edbf39ac4976aad3862fbd48c2aaa989a9a:_content/tour/moretypes/slices-of-slice.go",
         upstream_git_blob="2dba854be3ff7bfb623199df8fae85d3b62f5d2f",upstream_sha256=sh,compiler_rev=a.compiler_revision,compiler_sha256=a.compiler_sha256,ci_checkout_tree=a.ci_checkout_tree,
         rust_sha256=digest(rs.read_bytes()),manifest_sha256=digest((crate/"go2rust-manifest.json").read_bytes()),append_profile="stock/default",
         stdout=native.stdout.decode(),stdout_sha256=digest(native.stdout),stderr_sha256=digest(native.stderr),zero_exits=["native Go 1.26.3","Go-free Rust 1.93.1 debug","Go-free Rust 1.93.1 release"])
(w/"receipt.json").write_text(json.dumps(rec,sort_keys=True,indent=2)+"\n"); print(json.dumps(rec,sort_keys=True))
