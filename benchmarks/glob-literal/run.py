#!/usr/bin/env python3
"""Run one verified Go source against two generated Rust revisions."""
import importlib.util
from pathlib import Path
tools=Path(__file__).resolve().parent.parent / "tools"
spec=importlib.util.spec_from_file_location("paired_generated",tools/"paired_generated.py")
pair=importlib.util.module_from_spec(spec);spec.loader.exec_module(pair)
pair.benchmark(__file__,"glob","upstream/go-glob-51a8f68","oracle/go-glob/sources.sha256",
    "481d5f02e5dc6a58565e3f32478b03e8ab079eccd6f2d64d3a9157f25342e83b",
    {case:20000 if case=="long" else 180000 for case in ("mixed","positive","long","literal","star","raw")},
    extra_nominal={case:6000 for case in ("long-late","long-absent","long-overlap","long-dense-interior","long-prefix-decoy","long-prefix-probe-collisions","early-sparse","early-dense","near-retry")})
