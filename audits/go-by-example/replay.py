"""Use a local immutable Go by Example checkout; no cloning or network access."""
import argparse, hashlib, json, os, shutil, subprocess, sys
from pathlib import Path, PurePosixPath
HERE = Path(__file__).resolve().parent
P = json.loads((HERE / "provenance.json").read_text())
p = argparse.ArgumentParser(description=__doc__)
p.add_argument("upstream", type=Path, help="local Go by Example Git checkout")
p.add_argument("compiler", type=Path, help="existing go2rust executable")
p.add_argument("output", type=Path, help="new scratch directory only")
a = p.parse_args()
repo = a.upstream.resolve(strict=True)
cli = a.compiler.resolve(strict=True)
out = a.output.absolute()
if out.exists() or out.is_symlink():
    p.error("output already exists")
def git(*args):
    return subprocess.check_output(["git","--no-replace-objects","-C",str(repo),*args],env={**os.environ,"GIT_NO_LAZY_FETCH":"1"})
s = P["input"]["commit"]
assert git("rev-parse",s+"^{commit}").decode().strip() == s
assert git("rev-parse",s+"^{tree}").decode().strip() == P["input"]["tree"]
rows = json.loads((HERE/"source-index.json").read_text())
aux = json.loads((HERE/"auxiliary-index.json").read_text())
go_files = {
    f for f in git("ls-tree","-r","--name-only",s,"--","examples").decode().splitlines()
    if f.endswith(".go")
}
assert go_files == {row["path"] for row in rows} and len(rows) == 85
payload = {}
for row in rows + aux:
    name = row["path"]
    f = PurePosixPath(name)
    assert not f.is_absolute() and ".." not in f.parts and f.as_posix() == name
    blob = git("show",s+":"+name)
    oid = hashlib.sha1(b"blob "+str(len(blob)).encode()+b"\0"+blob).hexdigest()
    assert len(blob) == row["size"] and oid == row["sha"], name
    payload[name] = blob
assert len(payload["examples.txt"].decode().splitlines()) == 85
assert subprocess.check_output(["go","version"],text=True,env={**os.environ,"GOENV":"off","GOTOOLCHAIN":"local","GOPROXY":"off","GOSUMDB":"off"}).strip() == P["go"]
assert subprocess.check_output(["rustc","--version"],text=True,env={**os.environ,"RUSTUP_AUTO_INSTALL":"0"}).split()[1] == P["rust"]
actual = hashlib.sha256(cli.read_bytes()).hexdigest()
if actual != P["compiler"]["binary_sha256"]:
    print("Different compiler executable digest; this is a new run, not the archived binary.",file=sys.stderr)
out.mkdir()
for name,blob in payload.items():
    f = out/"upstream"/name
    f.parent.mkdir(parents=True,exist_ok=True)
    f.write_bytes(blob)
for name in ("audit.py","source-index.json","safe-run.txt"):
    shutil.copyfile(HERE/name,out/name)
p = out/"native-tools"
p.mkdir()
for tool in ("cc","gcc","as","ar","ld"):
    have = shutil.which(tool)
    if have:
        (p/tool).symlink_to(Path(have).resolve())
for mode in ("admit","verify"):
    subprocess.run([sys.executable,"-I",str(out/"audit.py"),mode,str(cli),"replay"],check=True)
