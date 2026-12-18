#!/usr/bin/env python3
"""Run one verified Go source against two generated Rust revisions."""
import importlib.util
from pathlib import Path
tools=Path(__file__).resolve().parent.parent / "tools"
spec=importlib.util.spec_from_file_location("paired_generated",tools/"paired_generated.py")
pair=importlib.util.module_from_spec(spec);spec.loader.exec_module(pair)
pair.benchmark(__file__,"jaro","upstream/smetrics-39c47d93","upstream/smetrics-39c47d93/SHA256SUMS",
    "61d32886fe08dff7c556f7b0b8bf3227a3c0db6ab980791c99e860467c1f69ac",
    {"16":120000,"128":4000,"no-matches":8000,"empty":500000,"raw":5000},
    count_calls=4096, go_flags=("-gcflags=all=-d=variablemakethreshold=0",),
    translation_flags=("--append-profile","go1.26.3-linux-amd64-v1-heap"))
