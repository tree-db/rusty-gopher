#!/usr/bin/env python3
"""Run one verified Go source against two generated Rust revisions."""
import importlib.util
from pathlib import Path
tools=Path(__file__).resolve().parent.parent / "tools"
spec=importlib.util.spec_from_file_location("paired_generated",tools/"paired_generated.py")
pair=importlib.util.module_from_spec(spec);spec.loader.exec_module(pair)
pair.benchmark(__file__,'pgio-reads','upstream/jackc-pgx-pgio-e2af963','upstream/jackc-pgx-pgio-e2af963/SHA256SUMS',
    '6b5e83a8a8c3341bfafe608d8499964ac24de31ac90f583188c97cccaf2717f3',{'u16-1': 700000, 'u32-1': 700000, 'u64-1': 700000, 'u64-16': 150000, 'u64-128': 16000, 'short': 160000},
    count_calls=4096, go_flags=("-gcflags=all=-d=variablemakethreshold=0",),
    translation_flags=("--append-profile","go1.26.3-linux-amd64-v1-heap"),package='./internal/pgio')
