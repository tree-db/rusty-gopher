#!/usr/bin/env python3
"""Run one verified Go source against two generated Rust revisions."""
import importlib.util
from pathlib import Path
tools=Path(__file__).resolve().parent.parent / "tools"
spec=importlib.util.spec_from_file_location("paired_generated",tools/"paired_generated.py")
pair=importlib.util.module_from_spec(spec);spec.loader.exec_module(pair)
pair.benchmark(__file__,"rendezvous",'upstream/dgryski-rendezvous-9f7001d','upstream/dgryski-rendezvous-9f7001d/SHA256SUMS',
    '5ad3d68d88dc27d12fb3743494bca748963556f2a07caa455c9d1b3e409abde3',
    {"hot-8":400000,"hot-128":80000,"build-8":28000,"build-128":4500,"build-1024":400,"dup-128":7000},
    count_calls=512, go_flags=("-gcflags=all=-d=variablemakethreshold=0",),
    translation_flags=("--append-profile","go1.26.3-linux-amd64-v1-heap"))
