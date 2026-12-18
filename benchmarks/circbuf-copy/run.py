#!/usr/bin/env python3
"""Paired public Buffer.Write on retained ring views and distinct allocations."""
import importlib.util
from pathlib import Path
spec = importlib.util.spec_from_file_location("paired_generated", Path(__file__).resolve().parents[1]/"tools/paired_generated.py")
pair=importlib.util.module_from_spec(spec);spec.loader.exec_module(pair)
pair.benchmark(__file__,"circbuf-copy","upstream/go-circbuf","upstream/go-circbuf/SHA256SUMS","1287e500b57e53b7c2432065a5fc4db0c7e39299140b4eb527d696705fd9e868",
    {case: n for case,n in (("shared-32",250000),("separate-32",250000),("shared-1023",180000),("separate-1023",180000),("shared-3071",120000),("separate-3071",120000),("identity",200000),("empty",250000))})
