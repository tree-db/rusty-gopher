"""One fresh input, prior compiler translation only; never execute native Go."""
import hashlib,json,os,pathlib,subprocess,sys

compiler=pathlib.Path(sys.argv[1]).resolve(strict=True)
temp=pathlib.Path(sys.argv[2]);temp.mkdir()
case=json.loads(pathlib.Path(__file__).with_name("manifest.json").read_text())["cases"][0]
assert case["id"]=="parent-nonempty-membership-rebox" and not case.get("refuse")
src=temp/"source";src.mkdir()
body=case["source"].encode();(src/"main.go").write_bytes(body)
(src/"go.mod").write_text("module example.invalid/parent-membership-baseline\n\ngo 1.26.3\n")
out=temp/"generated";diag=temp/"diagnostics.json"
r=subprocess.run([str(compiler),"translate","--backend","typed-ir","--source",str(src),"--package",".","--out",str(out),"--tests","omit","--postprocess","none","--diagnostics",str(diag),"--diagnostic-scope","reachable"],cwd=src,capture_output=True,timeout=120)
assert r.returncode==2 and not out.exists() and diag.is_file(),(r.returncode,r.stderr)
assert b"unproved local storage carrier" in r.stderr or b"unproved evaluated value carrier" in r.stderr,r.stderr
print(json.dumps({"case":case["id"],"compiler_sha256":hashlib.sha256(compiler.read_bytes()).hexdigest(),"source_sha256":hashlib.sha256(body).hexdigest(),"translate_exit":r.returncode,"diagnostic":r.stderr.decode(),"native_execution":False},sort_keys=True))
