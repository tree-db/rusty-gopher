#!/usr/bin/env python3
"""Check staged native artifacts against both freshly generated original lesson crates."""
from pathlib import Path
import hashlib
import json
import sys

if len(sys.argv) != 3:
    sys.exit("scripts/verify/verify-gbe-spawn-archive.py SPAWNING_REPLAY EXEC_REPLAY")
HERE = Path(__file__).resolve().parents[2] / "generated" / "gbe-spawn-processes"

def check(ok, reason):
    if not ok:
        raise ValueError(reason)

def inventory(root):
    check(root.is_dir() and not root.is_symlink(), ("invalid Cargo root",root))
    rows={}
    for path in sorted(root.rglob("*")):
        rel=path.relative_to(root).as_posix()
        check(not path.is_symlink() and all(part not in {"target",".git","__pycache__"} for part in path.relative_to(root).parts),("unexpected archive entry",rel))
        if path.is_file():
            data=path.read_bytes()
            check(not any(segment in data for segment in (b"/tmp/",b"/workspace/",b"/Users/")),("host path in archivable bytes",rel))
            rows[rel]=hashlib.sha256(data).hexdigest()
        else:
            check(path.is_dir(),("unsupported filesystem object",rel))
    check({"Cargo.toml","Cargo.lock","go2rust-manifest.json","src/main.rs"} <= rows.keys(), ("incomplete Cargo project",root))
    return rows

labels=("spawning-processes","execing-processes")
pins=("928e2a97150e9dfbcad8d906eaa02db655ff25b9a66b1f187e56ea8979da4c67",
      "bf68541d4768c22da37c06286f3bfdf6dc3bf38f6e1b5dd69e6d9c9da1209a6f")
ledger=json.loads((HERE/"sha256.json").read_text())
check(set(ledger)==set(labels),"archive ledger must contain exactly both lessons")
for kind,sha,location in zip(labels,pins,sys.argv[1:]):
    archived=HERE/kind
    replay=Path(location)/"generated-original"
    frozen,current=inventory(archived),inventory(replay)
    check(ledger[kind]==frozen==current,("generated file/digest mismatch",kind))
    m=json.loads((archived/"go2rust-manifest.json").read_text())
    mappings=m.get("files",[])
    check(len(mappings)==1 and mappings[0]["go"]==kind+".go" and mappings[0]["sha256"]==sha
          and mappings[0]["rust"]=="src/ported/"+kind+".rs",("wrong upstream manifest",kind))
    print(kind,len(frozen),"files byte-identical to fresh replay; upstream source pin verified")
