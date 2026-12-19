#!/usr/bin/env python3
"""Run one verified Go source against two generated Rust revisions."""
import importlib.util
import json
from pathlib import Path
here=Path(__file__).resolve().parent
tools=here.parent / "tools"
plan=json.loads((here/"matched-plan.json").read_text())
base={k:v for k,v in plan["time_calls"].items() if not k.startswith("winkler-")}
extended={k:v for k,v in plan["time_calls"].items() if k.startswith("winkler-")}
spec=importlib.util.spec_from_file_location("paired_generated",tools/"paired_generated.py")
pair=importlib.util.module_from_spec(spec);spec.loader.exec_module(pair)
pair.benchmark(__file__,"jaro","upstream/smetrics-39c47d93","upstream/smetrics-39c47d93/SHA256SUMS",
    plan["source_manifest"], base, count_calls=plan["count_calls"],
    go_flags=("-gcflags=all=-d=variablemakethreshold=0",),
    translation_flags=("--append-profile","go1.26.3-linux-amd64-v1-heap"),
    baseline=True, extra_nominal=extended)
