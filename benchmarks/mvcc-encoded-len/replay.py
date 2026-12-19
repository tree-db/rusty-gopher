"""Run the pinned phase only; use --no-go-trimpath for a documented warm Go build."""
import argparse
import hashlib
import json
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

here = Path(__file__).resolve().parent
root = here.parents[1]
parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("--before", type=Path)
parser.add_argument("--after", type=Path)
parser.add_argument("--out", type=Path)
parser.add_argument("--cpu", type=int)
parser.add_argument("--rounds", type=int, default=18)
parser.add_argument("--scale", type=float, default=1.0)
parser.add_argument("--no-go-trimpath", action="store_true")
parser.add_argument("--verify-inputs", action="store_true")
args = parser.parse_args()
manifest = json.loads((here / "input-pins.json").read_text())
def sha(data):
    return hashlib.sha256(data).hexdigest()
def check(name):
    p = root / name
    data = p.read_bytes()
    if sha(data) != manifest["files"][name]:
        raise SystemExit("unexpected replay input: " + name)
    return data
for name in sorted(manifest["files"]):
    check(name)
if args.verify_inputs:
    print("PASS pinned EncodedLen harness/tool/source bytes")
    sys.exit(0)
if None in (args.before, args.after, args.out, args.cpu):
    parser.error("--before, --after, --out and --cpu are required")
if args.rounds < 6 or args.rounds % 6:
    parser.error("timing rounds must be a multiple of six")
out = args.out.resolve()
opts = ["--before", str(args.before.resolve(strict=True)), "--after",
        str(args.after.resolve(strict=True)), "--out", str(out), "--cpu", str(args.cpu),
        "--rounds", str(args.rounds), "--scale", str(args.scale)]
script = "benchmarks/mvcc-encoded-len/run.py"
tool = "benchmarks/tools/paired_generated.py"
with tempfile.TemporaryDirectory(prefix="rg-encoded-len-run-") as d:
    stage = Path(d)
    for name in manifest["files"]:
        p = stage / name
        p.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(root / name, p)
    tool_bytes = (stage / tool).read_bytes()
    if args.no_go_trimpath:
        old = b"['go','build','-p','1','-trimpath','-buildvcs=false'"
        new = b"['go','build','-p','1','-buildvcs=false'"
        if tool_bytes.count(old) != 1:
            raise SystemExit("pinned Go build command changed")
        tool_bytes = tool_bytes.replace(old,new,1)
        if sha(tool_bytes) != manifest["no_go_trimpath_sha256"]:
            raise SystemExit("unexpected warm command bytes")
        (stage / tool).write_bytes(tool_bytes)
    subprocess.run([sys.executable,"-I","-B",str(stage / script),*opts],check=True)
(out / "runner-source.json").write_text(json.dumps({
    "no_go_trimpath": args.no_go_trimpath,
    "paired_generated_sha256": sha(tool_bytes),
    "input_pin_sha256": sha((here / "input-pins.json").read_bytes()),
},indent=2)+"\n")
subprocess.run([sys.executable,"-I","-B",str(here / "verify-raw.py"),str(out)],check=True)
