#!/usr/bin/env python3
"""Measure the unchanged public Camel/Snake conversions on fixed byte strings."""
import importlib.util
from pathlib import Path
tools=Path(__file__).resolve().parents[1]/"tools"
spec=importlib.util.spec_from_file_location("paired_generated",tools/"paired_generated.py")
pair=importlib.util.module_from_spec(spec);spec.loader.exec_module(pair)
pair.benchmark(__file__,"strcase","upstream/strcase-v010","upstream/strcase-v010/SHA256SUMS","381491be4db9fdf3479137d2e65f8229df0db63647fb00aa93020c98286d4a28",
    {case:n for case,n in (("camel12",140000),("snake12",120000),("camel128",50000),("snake128",35000),("camel4k",1700),("snake4k",1200),("raw",50000),("empty",240000))},count_calls=1024,translation_flags=("--append-profile","go1.26.3-linux-amd64-v1-heap"))
