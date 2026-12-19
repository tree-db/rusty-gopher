#!/usr/bin/env python3
"""Replay the frozen paired pgio read benchmark with one Go build flag removed."""
import hashlib
import json
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

def main():
    packet = Path(__file__).resolve().parent
    root = packet.parents[2]
    declared = json.loads((packet / "driver.json").read_text())
    with tempfile.TemporaryDirectory(prefix="pgio-receiver-replay-") as private:
        stage = Path(private)
        files = declared["harness_inputs"]
        for name, digest in files.items():
            src = root / name
            data = src.read_bytes()
            if hashlib.sha256(data).hexdigest() != digest:
                raise SystemExit(f"unexpected replay input: {name}")
            dst = stage / name
            dst.parent.mkdir(parents=True, exist_ok=True)
            dst.write_bytes(data)
        source = "upstream/jackc-pgx-pgio-e2af963"
        shutil.copytree(root / source, stage / source)
        driver = stage / "benchmarks/tools/paired_generated.py"
        raw = driver.read_bytes()
        old = b"['go','build','-p','1','-trimpath','-buildvcs=false'"
        new = b"['go','build','-p','1','-buildvcs=false'"
        if raw.count(old) != 1 or hashlib.sha256(raw).hexdigest() != declared["frozen"]:
            raise SystemExit("frozen Go build command changed")
        amended = raw.replace(old, new)
        if hashlib.sha256(amended).hexdigest() != declared["matched_no_go_trimpath"]:
            raise SystemExit("derived driver bytes changed")
        driver.write_bytes(amended)
        script = stage / "benchmarks/pgio-reads/run.py"
        subprocess.run([sys.executable, "-I", str(script), *sys.argv[1:]], check=True)

if __name__ == "__main__":
    main()
