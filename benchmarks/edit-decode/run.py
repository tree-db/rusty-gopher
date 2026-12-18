#!/usr/bin/env python3
"""Run one verified Go source against two generated Rust revisions."""
import importlib.util
from pathlib import Path
tools=Path(__file__).resolve().parent.parent / "tools"
spec=importlib.util.spec_from_file_location("paired_generated",tools/"paired_generated.py")
pair=importlib.util.module_from_spec(spec);spec.loader.exec_module(pair)
pair.benchmark(__file__,"levenshtein-skew","upstream/levenshtein-v102","upstream/levenshtein-v102/SHA256SUMS",
    "6579544c9ee6fbf5c759cc05249a0c400686a940f9da7b122df830a35a375487",{"ascii32":60000,"ascii512":6000,"ascii4096":800,"three":8000,"four":8000,"raw":5000,"late-three":8000,"late-ascii":6000,"mid-three":8000,"equal":150000,"empty":60000},count_calls=256)
