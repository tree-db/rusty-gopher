#!/usr/bin/env python3
"""Run one verified Go source against two generated Rust revisions."""
import importlib.util
from pathlib import Path
tools=Path(__file__).resolve().parent.parent / "tools"
spec=importlib.util.spec_from_file_location("paired_generated",tools/"paired_generated.py")
pair=importlib.util.module_from_spec(spec);spec.loader.exec_module(pair)
pair.benchmark(__file__,'spooky-endian','upstream/go-spooky-ed3d087','upstream/go-spooky-ed3d087/SHA256SUMS',
    'b82d615edeb89d8ed723871cd1829a5adb00b3393ed6596307b2a4dbcc85a759',{'8': 300000, '32': 220000, '128': 130000, '256': 50000, '2048': 8500},
    count_calls=4096, go_flags=("-gcflags=all=-d=variablemakethreshold=0",),
    translation_flags=("--append-profile","go1.26.3-linux-amd64-v1-heap"),package='.')
