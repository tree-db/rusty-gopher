"""Time the unchanged public TreeDB EncodedLen with the shared paired runner."""
import importlib.util
import json
from pathlib import Path

here = Path(__file__).resolve().parent
plan = json.loads((here / "verification-plan.json").read_text())
spec = importlib.util.spec_from_file_location("paired_generated", here.parent / "tools/paired_generated.py")
m = importlib.util.module_from_spec(spec)
spec.loader.exec_module(m)
m.benchmark(
    __file__, plan["app"], "upstream/treedb-mvcc", "oracle/mvcc-units/SHA256SUMS",
    plan["source_manifest"], plan["time_calls"], count_calls=plan["count_calls"],
    go_flags=("-gcflags=all=-d=variablemakethreshold=0",),
    translation_flags=("--append-profile", "go1.26.3-linux-amd64-v1-heap"),
    package="./internal/mvcckey",
)
